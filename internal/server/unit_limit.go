// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The bound on the lines of a unit's log that its source alone can cause
// (AP HeatSource v1.3, Block 5): a change of its mode, a description put,
// the first one included, and its delete. A source that flaps, or that
// deletes and makes its units again, is to push nothing else out of the
// streams' rings, and the last state is to reach the log all the same.
//
// One source key writes at most unitLineBurst such lines within
// unitLineWindow, and all keys of one integration at most unitLineTotal, so
// that a source that changes its keys gains nothing. What is over is left
// out; the newest of it, one of the unit (described or removed) and one of
// its mode, is written when the window ends, unless a later line of the
// same was written first. The line says in left_out how many went before
// it unwritten. The counts are kept by the source's key, not by the unit's
// row, which a delete and a new put change, and end with the server.

import (
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
)

const (
	unitLineBurst  = 5
	unitLineTotal  = 64 // room for 32 units' first description and mode
	unitLineWindow = 10 * time.Minute
)

// What of a unit a line left out says: the unit as described or removed, or
// its mode.
const (
	slotUnit = iota
	slotMode
)

// unitLineKey is a source's unit: its integration and the source's own key.
type unitLineKey struct {
	integration int64
	source      string
}

// lineWindow counts the lines written since from.
type lineWindow struct {
	from    time.Time
	written int
}

// roll begins a new window where this one is over, or the clock went back.
func (w *lineWindow) roll(now time.Time) {
	if now.Sub(w.from) >= unitLineWindow || now.Before(w.from) {
		w.from, w.written = now, 0
	}
}

// heldLine is what was left out of one slot: how many lines, and the write
// of the newest.
type heldLine struct {
	leftOut int
	write   func(leftOut int)
}

// keyLines is one source key's window, with what waits for its end.
type keyLines struct {
	lineWindow
	held  [2]heldLine // by slotUnit and slotMode
	timer notify.Timer
}

// unitBound bounds the lines. The zero value is ready. Nothing is written
// under its lock: the store may be waiting for it in a transaction.
type unitBound struct {
	mu     sync.Mutex
	keys   map[unitLineKey]*keyLines
	totals map[int64]*lineWindow // by integration id
	closed bool
}

// windows are the key's and its integration's windows at now. mu must be
// held.
func (l *unitBound) windows(key unitLineKey, now time.Time) (*keyLines, *lineWindow) {
	if l.keys == nil {
		l.keys, l.totals = map[unitLineKey]*keyLines{}, map[int64]*lineWindow{}
	}
	total := l.totals[key.integration]
	if total == nil {
		total = &lineWindow{from: now}
		l.totals[key.integration] = total
	}
	total.roll(now)
	k := l.keys[key]
	if k == nil {
		if len(l.keys) >= maxTracked {
			l.forget()
		}
		k = &keyLines{lineWindow: lineWindow{from: now}}
		l.keys[key] = k
	}
	k.roll(now)
	return k, total
}

// forget drops the keys that hold nothing, and every one where all do:
// the integration's window bounds them all the same. mu must be held.
func (l *unitBound) forget() {
	for key, k := range l.keys {
		if k.timer == nil {
			delete(l.keys, key)
		}
	}
	if len(l.keys) >= maxTracked {
		for _, k := range l.keys {
			k.timer.Stop()
		}
		clear(l.keys)
	}
}

// take reports whether a line of the slot is due at now, which the caller
// then writes, with leftOut the lines of the slot left out before it. Where
// it is not due it counts as left out, and the caller hands its write to
// hold. A gone unit's mode is waited for no more.
func (l *unitBound) take(key unitLineKey, slot int, gone bool, now time.Time) (leftOut int, due bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	k, total := l.windows(key, now)
	if gone {
		k.held[slotMode] = heldLine{}
	}
	h := &k.held[slot]
	if k.written >= unitLineBurst || total.written >= unitLineTotal {
		h.leftOut++
		return 0, false
	}
	k.written++
	total.written++
	leftOut = h.leftOut
	*h = heldLine{}
	return leftOut, true
}

// hold keeps the write of the line take left out, for the end of the window.
func (l *unitBound) hold(key unitLineKey, slot int, clock notify.Clock, write func(leftOut int), flush func(unitLineKey)) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed {
		return
	}
	now := clock.Now()
	k, total := l.windows(key, now)
	k.held[slot].write = write
	l.arm(key, k, total, now, clock, flush)
}

// arm sets the key's timer, where none runs, to the end of the window that
// holds its line back. mu must be held.
func (l *unitBound) arm(key unitLineKey, k *keyLines, total *lineWindow, now time.Time, clock notify.Clock, flush func(unitLineKey)) {
	if k.timer != nil {
		return
	}
	var end time.Time
	if k.written >= unitLineBurst {
		end = k.from.Add(unitLineWindow)
	}
	if e := total.from.Add(unitLineWindow); total.written >= unitLineTotal && e.After(end) {
		end = e
	}
	k.timer = clock.AfterFunc(max(end.Sub(now), 0), func() { flush(key) })
}

// due are the writes of the key's held lines that have room now, the unit's
// before its mode; what has none waits on.
func (l *unitBound) due(key unitLineKey, clock notify.Clock, flush func(unitLineKey)) (writes []func()) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.closed || l.keys[key] == nil {
		return nil
	}
	now := clock.Now()
	k, total := l.windows(key, now)
	k.timer = nil
	waits := false
	for slot := range k.held {
		h := &k.held[slot]
		if h.write == nil {
			continue
		}
		if k.written >= unitLineBurst || total.written >= unitLineTotal {
			waits = true
			continue
		}
		k.written++
		total.written++
		write, before := h.write, h.leftOut-1
		writes = append(writes, func() { write(before) })
		*h = heldLine{}
	}
	if waits {
		l.arm(key, k, total, now, clock, flush)
	}
	return writes
}

// close stops every timer: what waits is not written.
func (l *unitBound) close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closed = true
	for _, k := range l.keys {
		if k.timer != nil {
			k.timer.Stop()
		}
	}
	l.keys, l.totals = nil, nil
}

// boundUnitLine writes a line of the unit that its source caused, by write,
// or leaves it for the window's end where the source's lines are spent.
func (s *Server) boundUnitLine(key unitLineKey, slot int, write func(leftOut int)) {
	if leftOut, due := s.unitBound.take(key, slot, false, s.now()); due {
		write(leftOut)
		return
	}
	s.holdUnitLine(key, slot, write)
}

// holdUnitLine keeps a line left out for the end of the window.
func (s *Server) holdUnitLine(key unitLineKey, slot int, write func(leftOut int)) {
	s.unitBound.hold(key, slot, s.clock(), write, s.flushUnitLines)
}

// flushUnitLines writes, at a window's end, what was left out of it.
func (s *Server) flushUnitLines(key unitLineKey) {
	if s.track() == nil {
		return
	}
	defer s.wg.Done()
	for _, write := range s.unitBound.due(key, s.clock(), s.flushUnitLines) {
		write()
	}
}
