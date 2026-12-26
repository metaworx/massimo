// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The repeated lines of the LAN proxy's clients (AP ProxyLimits v1.0,
// Block 1). Anything on the LAN may connect to the proxy at any rate, so
// a line is not written once for each event: the first of its kind is
// written at once, the equal ones of the next five minutes are counted
// and written as one line, "{N} more events like #{id}", and differing
// ones are capped per kind, the rest in one such line. Two lines are
// equal where their kind, error, details and client address without the
// port are. A Cube counts for itself, and what is counted is kept from
// all three of the log, the stream and the server's own log.

import (
	"encoding/json"
	"maps"
	"net"
	"slices"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

const (
	// proxyWindow is how long equal lines are counted.
	proxyWindow = 5 * time.Minute
	// proxyDiffering is how many differing lines of a kind are written in
	// a window; the further ones are counted in one line.
	proxyDiffering = 10
)

// afterFunc runs f once d has passed and returns what stops that.
type afterFunc func(d time.Duration, f func()) (stop func())

// timerAfter is afterFunc by the real time.
func timerAfter(d time.Duration, f func()) func() {
	t := time.AfterFunc(d, f)
	return func() { t.Stop() }
}

// proxyCounter counts a Cube's proxy lines. write writes a line into the
// log, the stream and the server's own log; it is called under mu, so
// that the lines keep their order, and must not come back to the
// counter.
type proxyCounter struct {
	write func(event)
	after afterFunc

	mu      sync.Mutex
	windows map[string]*proxyCountWindow // by kind
	// closed, set at the server's stop and at the Cube's removal, lets
	// every later line through: nothing would write its count.
	closed bool
}

// proxyCountWindow is one kind's window.
type proxyCountWindow struct {
	lines map[string]*proxyTally // the differing lines written, by key
	rest  proxyTally             // the lines beyond proxyDiffering
	stop  func()
}

// proxyTally counts the lines like one that was written.
type proxyTally struct {
	n     int
	last  time.Time // of the last line counted
	kind  string
	level string
	// summary is the written line's, the address without the port; nil
	// for the rest, whose lines differ.
	summary map[string]any
	like    *store.LogRef // the written line's place in the log
}

func newProxyCounter(write func(event), after afterFunc) *proxyCounter {
	if after == nil {
		after = timerAfter
	}
	return &proxyCounter{write: write, after: after, windows: map[string]*proxyCountWindow{}}
}

// add takes a line of the proxy's: it writes it or counts it.
func (c *proxyCounter) add(ev event) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		c.write(ev)
		return
	}
	key, summary := proxyKey(ev)
	if w := c.windows[ev.Kind]; w != nil {
		if t := w.lines[key]; t != nil {
			t.n, t.last = t.n+1, ev.Time
			return
		}
		if len(w.lines) >= proxyDiffering {
			w.rest.n, w.rest.last, w.rest.level = w.rest.n+1, ev.Time, ev.Level
			return
		}
	}
	// A line to write: what it settles or is settled by is written first.
	c.beforeLocked(ev.Kind)
	ref := &store.LogRef{}
	ev.ref = ref
	w := c.windows[ev.Kind]
	if w == nil {
		w = &proxyCountWindow{lines: map[string]*proxyTally{}, rest: proxyTally{kind: ev.Kind, like: ref}}
		kind, win := ev.Kind, w
		w.stop = c.after(proxyWindow, func() { c.expire(kind, win) })
		c.windows[kind] = w
	}
	w.lines[key] = &proxyTally{kind: ev.Kind, level: ev.Level, summary: summary, like: ref}
	c.write(ev)
}

// proxyKey is what makes two lines equal, and the summary of the line
// that counts them: the details, with the client's address without its
// port.
func proxyKey(ev event) (string, map[string]any) {
	summary := maps.Clone(ev.Summary)
	if summary == nil {
		summary = map[string]any{}
	}
	if remote, ok := summary["remote"].(string); ok {
		if host, _, err := net.SplitHostPort(remote); err == nil {
			summary["remote"] = host
		}
	}
	key, _ := json.Marshal([]any{ev.Kind, ev.Error, summary})
	return string(key), summary
}

// proxyRelated reports whether a line of one kind settles one of the
// other (logalerts.go).
func proxyRelated(a, b string) bool {
	return slices.Contains(settleRules[a].by, b) || slices.Contains(settleRules[b].by, a)
}

// before writes what is pending of the kinds a line of kind settles or
// is settled by, so that the line comes after it; called before a line
// of the Cube's that is not the proxy's is written.
func (c *proxyCounter) before(kind string) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.beforeLocked(kind)
}

func (c *proxyCounter) beforeLocked(kind string) {
	var due []*proxyTally
	var settled []string
	for _, k := range slices.Sorted(maps.Keys(c.windows)) {
		if !proxyRelated(k, kind) {
			continue
		}
		due = append(due, c.windows[k].tallies()...)
		if slices.Contains(settleRules[k].by, kind) {
			settled = append(settled, k)
		}
	}
	c.writeLocked(due)
	// A condition that shows again after what settled it is a new one:
	// its window ends, so that its next line is written at once.
	for _, k := range settled {
		c.windows[k].stop()
		delete(c.windows, k)
	}
}

// tallies are the window's pending counts.
func (w *proxyCountWindow) tallies() []*proxyTally {
	var out []*proxyTally
	for _, k := range slices.Sorted(maps.Keys(w.lines)) {
		if t := w.lines[k]; t.n > 0 {
			out = append(out, t)
		}
	}
	if w.rest.n > 0 {
		out = append(out, &w.rest)
	}
	return out
}

// writeLocked writes the count lines of due, and of the kinds related to
// theirs, in the order of each one's last line counted, so that the
// line that settles another comes after it where its events did.
func (c *proxyCounter) writeLocked(due []*proxyTally) {
	seen := map[*proxyTally]bool{}
	for _, t := range due {
		seen[t] = true
	}
	for i := 0; i < len(due); i++ {
		for _, k := range slices.Sorted(maps.Keys(c.windows)) {
			if !proxyRelated(k, due[i].kind) {
				continue
			}
			for _, t := range c.windows[k].tallies() {
				if !seen[t] {
					seen[t], due = true, append(due, t)
				}
			}
		}
	}
	slices.SortStableFunc(due, func(a, b *proxyTally) int { return a.last.Compare(b.last) })
	for _, t := range due {
		summary := maps.Clone(t.summary)
		if summary == nil {
			summary = map[string]any{}
		}
		summary["more"] = t.n
		// Known where the written line has its row already; else the
		// store's writer adds it (store.LogRef).
		if id := t.like.ID(); id != 0 {
			summary["like"] = id
		}
		t.n = 0
		c.write(event{Kind: t.kind, Source: "proxy", Level: t.level, Time: time.Now(), Summary: summary, like: t.like})
	}
}

// expire ends a window: what it counted is written.
func (c *proxyCounter) expire(kind string, w *proxyCountWindow) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.windows[kind] != w {
		return
	}
	c.writeLocked(w.tallies())
	delete(c.windows, kind)
}

// close writes every pending count and ends the counting.
func (c *proxyCounter) close() {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	var due []*proxyTally
	for _, k := range slices.Sorted(maps.Keys(c.windows)) {
		due = append(due, c.windows[k].tallies()...)
		c.windows[k].stop()
	}
	c.writeLocked(due)
	c.windows, c.closed = map[string]*proxyCountWindow{}, true
}
