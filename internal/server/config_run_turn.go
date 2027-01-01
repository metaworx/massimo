// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The settings runs' turn on the air (AP HouseSettings v1.26, D21-A): all
// Cubes send on one frequency, so one room is sent at a time over all of
// them. The next begins once the last is confirmed or has failed, or after
// runTimes.turn without either. The runs that want it stand in line; one
// that waits for anything else steps out. A restore takes no turn.

import (
	"slices"
	"sync"
	"time"
)

// turnUnit is a unit that takes the turn.
type turnUnit interface {
	pending() bool
	// onAir reports whether something of it was sent and is neither
	// confirmed nor given up.
	onAir() bool
}

// runTurn is the server's turn: the unit that has it, and the runs in line
// for it. Its mutex is taken before a run's, never after.
type runTurn struct {
	mu   sync.Mutex
	run  *configRun // whose unit has or last had it, nil before the first
	unit turnUnit
	// at is when it last took the turn or sent; left that its run waits
	// for something else, so that only what is on the air still counts.
	at   time.Time
	left bool
	line []*configRun
}

// take gives unit of run the turn where it is free and no other run was in
// line before, or where it has it already. Otherwise run is in line, and
// own says that it is its own last room that is waited for.
func (t *runTurn) take(run *configRun, unit turnUnit, now time.Time, limit time.Duration) (ok, own bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	same := t.run == run && t.unit == unit
	if same && !t.left {
		t.at = now
		return true, false
	}
	// A room in parts waits for no part of its own.
	busy := t.run != nil && !same && now.Sub(t.at) < limit && (!t.left && t.unit.pending() || t.unit.onAir())
	if busy || len(t.line) > 0 && t.line[0] != run {
		if !slices.Contains(t.line, run) {
			t.line = append(t.line, run)
		}
		return false, busy && t.run == run
	}
	t.line = slices.DeleteFunc(t.line, func(r *configRun) bool { return r == run })
	t.run, t.unit, t.at, t.left = run, unit, now, false
	return true, false
}

// keeps reports whether unit of run still has the turn, which counts from
// now again.
func (t *runTurn) keeps(run *configRun, unit turnUnit, now time.Time) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.run != run || t.unit != unit || t.left {
		return false
	}
	t.at = now
	return true
}

// leave takes run out of the line and ends its turn but for what it has on
// the air.
func (t *runTurn) leave(run *configRun) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.line = slices.DeleteFunc(t.line, func(r *configRun) bool { return r == run })
	if t.run == run {
		t.left = true
	}
}

// onAir reports whether the Cube accepted something of the room that the
// devices do not show yet, or it is being sent.
func (u *roomUnit) onAir() bool {
	return u.any(func(f *runField) bool { return f.state == unitSending || f.state == unitSent })
}
