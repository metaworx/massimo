// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package proxy

// What one client address may ask of one Cube through the proxy (AP
// ProxyLimits, Block 2; fixed values, D7-A). A radio command over its
// limit is answered as discarded and not sent; every other line over its
// limit is delayed, the proxy not reading further meanwhile; a connection
// over the cap is closed without a greeting.

import (
	"context"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/engine"
)

const (
	// DefaultDutyPct is the duty cycle from which the proxy answers
	// radio commands as discarded (D4-A); the queue's own limit is higher.
	DefaultDutyPct = 80
	// radioBurst radio commands, s: and r:, go at once, then one comes
	// back each radioEvery (D4-A): 30 a minute. Massimo's own senders keep
	// to the same rate.
	radioBurst = engine.RadioBurst
	radioEvery = engine.RadioEvery
	// writeBurst of the other lines go at once, then one each writeEvery
	// (D5-A).
	writeBurst = 20
	writeEvery = time.Second
	// readBurst reads, l: and c:, go at once, then one each readEvery
	// (D5-A): 60 covers a c: for every device of a full Cube.
	readBurst = 60
	readEvery = time.Second / 2
	// greetingReads is what a greeting counts among the reads.
	greetingReads = 10
	// maxConnections is how many connections an address may hold (D6-A).
	maxConnections = 8
)

// Limits holds what each client address has asked of one Cube. The
// proxies of a Cube share one, so that an address has its limits once,
// however many listeners the Cube has.
type Limits struct {
	mu    sync.Mutex
	hosts map[string]*hostLimits

	// refreshed is when a proxy last had the Cube's budget read again.
	refreshed time.Time

	// now and after are the clock, the system's but in the tests.
	now   func() time.Time
	after func(time.Duration) (<-chan time.Time, func())
}

// hostLimits is one address: its connections and its three buckets.
type hostLimits struct {
	conns               int
	radio, write, reads bucket
}

// bucket holds up to burst tokens and gets one back each every. A token
// taken before it is there leaves the bucket below nothing, so that the
// next one waits behind it, by debt tokens at most.
type bucket struct {
	burst, debt int
	every       time.Duration
	// full is when the bucket holds all its tokens again: what is missing
	// is the time until then.
	full time.Time
}

// wait is how long after now n tokens are there, 0 where they are.
func (b *bucket) wait(now time.Time, n int) time.Duration {
	missing := max(0, b.full.Sub(now))
	return max(0, missing+time.Duration(n)*b.every-time.Duration(b.burst)*b.every)
}

// take takes n tokens at now.
func (b *bucket) take(now time.Time, n int) {
	if b.full.Before(now) {
		b.full = now
	}
	b.full = b.full.Add(time.Duration(n) * b.every)
	if most := now.Add(time.Duration(b.burst+b.debt) * b.every); b.full.After(most) {
		b.full = most
	}
}

// giveBack returns n tokens that were taken and not used.
func (b *bucket) giveBack(n int) {
	b.full = b.full.Add(-time.Duration(n) * b.every)
}

// NewLimits creates the limits of one Cube.
func NewLimits() *Limits {
	return &Limits{hosts: map[string]*hostLimits{}, now: time.Now, after: func(d time.Duration) (<-chan time.Time, func()) {
		t := time.NewTimer(d)
		return t.C, func() { t.Stop() }
	}}
}

// host is addr's entry, a new one where it has none; the lock is held.
// A new entry drops the idle ones: with no connection and its buckets
// full, an entry is as good as a new one. A bucket is full again within
// (burst+debt)*every of its last line, 70 s at most, so that the map
// holds the addresses with a connection and those of about the last
// minute.
func (l *Limits) host(addr string) *hostLimits {
	h := l.hosts[addr]
	if h != nil {
		return h
	}
	now := l.now()
	for a, o := range l.hosts {
		if o.conns == 0 && !o.radio.full.After(now) && !o.write.full.After(now) && !o.reads.full.After(now) {
			delete(l.hosts, a)
		}
	}
	h = &hostLimits{
		// Each connection waits with one line at most, a greeting being
		// ten reads; a radio command never waits.
		radio: bucket{burst: radioBurst, every: radioEvery},
		write: bucket{burst: writeBurst, debt: maxConnections, every: writeEvery},
		reads: bucket{burst: readBurst, debt: maxConnections * greetingReads, every: readEvery},
	}
	l.hosts[addr] = h
	return h
}

// open counts a connection of addr and reports whether it may stay; close
// takes one that may away again.
func (l *Limits) open(addr string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	h := l.host(addr)
	if h.conns >= maxConnections {
		return false
	}
	h.conns++
	return true
}

func (l *Limits) close(addr string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.host(addr).conns--
}

// radio takes a radio command of addr and reports whether it is within
// the limit; one over it takes nothing.
func (l *Limits) radio(addr string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	b := &l.host(addr).radio
	now := l.now()
	if b.wait(now, 1) > 0 {
		return false
	}
	b.take(now, 1)
	return true
}

// delay waits until a line of addr with the letter kind, other than a
// radio command and q:, may be handled, n reads for the greeting; false
// where ctx ended first, the line's tokens given back then.
func (l *Limits) delay(ctx context.Context, addr string, kind byte, n int) bool {
	l.mu.Lock()
	h := l.host(addr)
	b := &h.write
	if kind == 'l' || kind == 'c' || kind == 'H' {
		b = &h.reads
	}
	now := l.now()
	d := min(b.wait(now, n), time.Duration(b.debt)*b.every)
	b.take(now, n)
	l.mu.Unlock()
	if d <= 0 {
		return true
	}
	due, stop := l.after(d)
	defer stop()
	select {
	case <-due:
		return true
	case <-ctx.Done():
		l.mu.Lock()
		b.giveBack(n)
		l.mu.Unlock()
		return false
	}
}

// refreshDue reports whether the Cube's budget is to be read again, once
// in every wait.
func (l *Limits) refreshDue(wait time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if !l.refreshed.IsZero() && now.Sub(l.refreshed) < wait {
		return false
	}
	l.refreshed = now
	return true
}
