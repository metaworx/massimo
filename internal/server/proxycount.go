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
//
// The failed steps of the commands these clients pass on are counted the
// same way, by a counter of their own (AP AlertsStored v1.17, Block 4,
// D14-A): two are equal where their device, their key and their room are,
// whatever the client's address, the error and the state, which a client
// can vary at will. The room keeps one room's failures out of another's
// line: a passed-on room command has no device.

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

// countRules say what a proxyCounter counts together, and as what.
type countRules struct {
	// equal is what makes two lines equal, and the line that counts those
	// like ev, without its more and its like.
	equal func(ev event) (key string, count event)
	// ends, where set, reports whether ev also ends the counting of count,
	// a line not equal to it (ended).
	ends func(count, ev event) bool
	// rest is the line that counts those beyond proxyDiffering.
	rest func(ev event) event
	// counted, where set, is told of each line counted, to take from its
	// count line what the lines do not share.
	counted func(count *event, ev event)
	// related, where set, reports whether a line of one kind settles one
	// of the other: the pending counts of a kind are then written before a
	// line of a related one (before). Unset, a line ends the counting of
	// the lines equal to it alone (ended).
	related func(a, b string) bool
}

// proxyLineRules count the proxy's own lines.
var proxyLineRules = countRules{
	equal: func(ev event) (string, event) {
		key, summary := proxyKey(ev)
		return key, event{Kind: ev.Kind, Source: "proxy", Level: ev.Level, Summary: summary}
	},
	rest:    func(ev event) event { return event{Kind: ev.Kind, Source: "proxy", Level: ev.Level} },
	related: proxyRelated,
}

// commandLineRules count the lines at warn of the commands that a proxy's
// clients pass on, marked by markProxyCommand, by device, key and room.
// The line that counts the further ones, of other devices and rooms, has
// rest and neither.
var commandLineRules = countRules{
	equal: func(ev event) (string, event) {
		summary := map[string]any{}
		for _, k := range []string{"asked", "remote", "key", "state", "room"} {
			if v, ok := ev.Summary[k]; ok {
				summary[k] = v
			}
		}
		key, _ := json.Marshal([]any{ev.Device, summaryText(&ev, "key"), ev.room})
		return string(key), event{Kind: ev.Kind, Source: ev.Source, Level: ev.Level, Device: ev.Device, Serial: ev.Serial, room: ev.room, Summary: summary}
	},
	// A device's command ends its counting in every room it was in.
	ends: func(count, ev event) bool {
		return ev.Device != "" && count.Device == ev.Device && summaryText(&count, "key") == summaryText(&ev, "key")
	},
	rest: func(ev event) event {
		return event{Kind: ev.Kind, Source: ev.Source, Level: ev.Level, Summary: map[string]any{"asked": setByProxy, "rest": true}}
	},
	counted: func(count *event, ev event) {
		if count.Summary["remote"] != ev.Summary["remote"] {
			delete(count.Summary, "remote")
		}
	},
}

// markProxyCommand marks a line of a command as a proxy client's, whose
// failures are counted, with the client's address without its port.
func markProxyCommand(ev *event, remote string) {
	ev.Summary["asked"] = setByProxy
	if remote != "" {
		ev.Summary["remote"] = peerIP(remote)
	}
}

// proxyCounter counts a Cube's lines of the proxy's clients, by rules.
// write writes a line into the log, the stream and the server's own log;
// it is called under mu, so that the lines keep their order, and must
// not come back to the counter.
type proxyCounter struct {
	rules countRules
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
	last  time.Time     // of the last line counted
	count event         // the line that counts them, but for its more, its like and its time
	like  *store.LogRef // the written line's place in the log
}

// newProxyCounter counts the proxy's own lines.
func newProxyCounter(write func(event), after afterFunc) *proxyCounter {
	return newLineCounter(proxyLineRules, write, after)
}

// newLineCounter counts lines by rules.
func newLineCounter(rules countRules, write func(event), after afterFunc) *proxyCounter {
	if after == nil {
		after = timerAfter
	}
	return &proxyCounter{rules: rules, write: write, after: after, windows: map[string]*proxyCountWindow{}}
}

// add takes a line the counter is for: it writes it or counts it.
func (c *proxyCounter) add(ev event) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		c.write(ev)
		return
	}
	key, count := c.rules.equal(ev)
	if w := c.windows[ev.Kind]; w != nil {
		if t := w.lines[key]; t != nil {
			t.n, t.last = t.n+1, ev.Time
			if c.rules.counted != nil {
				c.rules.counted(&t.count, ev)
			}
			return
		}
		if len(w.lines) >= proxyDiffering {
			w.rest.n, w.rest.last, w.rest.count.Level = w.rest.n+1, ev.Time, ev.Level
			return
		}
	}
	// A line to write: what it settles or is settled by is written first.
	c.beforeLocked(ev.Kind)
	ref := &store.LogRef{}
	ev.ref = ref
	w := c.windows[ev.Kind]
	if w == nil {
		w = &proxyCountWindow{lines: map[string]*proxyTally{}, rest: proxyTally{count: c.rules.rest(ev), like: ref}}
		kind, win := ev.Kind, w
		w.stop = c.after(proxyWindow, func() { c.expire(kind, win) })
		c.windows[kind] = w
	}
	w.lines[key] = &proxyTally{count: count, like: ref}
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

// ended ends the counting of the lines equal to a line that settles
// them, writing what is pending of them, so that the line comes after it
// and the next one like them is written at once; called before the line
// is written.
func (c *proxyCounter) ended(ev event) {
	if c == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	w := c.windows[ev.Kind]
	if w == nil {
		return
	}
	key, _ := c.rules.equal(ev)
	var keys []string
	var due []*proxyTally
	for _, k := range slices.Sorted(maps.Keys(w.lines)) {
		t := w.lines[k]
		if k != key && (c.rules.ends == nil || !c.rules.ends(t.count, ev)) {
			continue
		}
		keys = append(keys, k)
		if t.n > 0 {
			due = append(due, t)
		}
	}
	if len(keys) == 0 {
		return
	}
	c.writeLocked(due)
	for _, k := range keys {
		delete(w.lines, k)
	}
	if len(w.lines) == 0 && w.rest.n == 0 {
		w.stop()
		delete(c.windows, ev.Kind)
	}
}

func (c *proxyCounter) beforeLocked(kind string) {
	if c.rules.related == nil {
		return
	}
	var due []*proxyTally
	var settled []string
	for _, k := range slices.Sorted(maps.Keys(c.windows)) {
		if !c.rules.related(k, kind) {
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
	for i := 0; i < len(due) && c.rules.related != nil; i++ {
		for _, k := range slices.Sorted(maps.Keys(c.windows)) {
			if !c.rules.related(k, due[i].count.Kind) {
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
		ev := t.count
		summary := maps.Clone(ev.Summary)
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
		ev.Time, ev.Summary, ev.like = time.Now(), summary, t.like
		c.write(ev)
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
