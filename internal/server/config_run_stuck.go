// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A Cube that sends nothing on (AP HouseSettings v1.27, D22-A): it accepts
// every command and keeps its radiograms in its memory slots, its duty cycle
// at 0 %, until it is rebooted. Held slots alone do not prove it, as a
// radiogram for a device that does not answer holds one too. So a plan says
// that the Cube may be stuck where many slots are held and it has sent
// nothing for an hour, and a run finds out: it sends its first room, and
// where a greeting read late enough still says 0 % with slots held, it sends
// no more until the Cube is free again.

import (
	"time"
)

const (
	// stuckSlots are the held slots from which a Cube at 0 % may be stuck.
	stuckSlots = 10
	// stuckCostPct is the estimated cost of what a Cube accepted that must
	// show in its duty cycle, a wakeup and a radiogram.
	stuckCostPct = wakeupCostPct + radioCostPct
	// stuckWindow is how long a send counts: a little less than the hour
	// of the duty cycle.
	stuckWindow = 55 * time.Minute
)

// stuckView is a Cube that may send nothing on, as a plan says it.
type stuckView struct {
	HeldSlots int `json:"held_slots,omitzero"` // never 0 but where left out
	MaxSlots  int `json:"max_slots,omitzero"`
}

// mayBeStuck is the Cube's held slots where it may send nothing on: a run
// of it found so, or it holds many, at 0 %, with nothing sent to it lately;
// nil otherwise.
func (s *Server) mayBeStuck(rt *runtime) *stuckView {
	b := rt.client.Budget()
	held := b.Pending()
	if !rt.client.Connected() || held == 0 || b.DutyCyclePct != 0 {
		return nil
	}
	v := &stuckView{HeldSlots: held, MaxSlots: slotCapacity(b)}
	if run := rt.runs.current(); run != nil {
		if stuck, _ := rt.runStuck(run, s.opts.run.withDefaults().lag); stuck {
			return v
		}
	}
	rt.slots.mu.Lock()
	last := rt.slots.lastRadio
	rt.slots.mu.Unlock()
	if held < stuckSlots || !last.IsZero() && b.UpdatedAt.Sub(last) < slotsQuiet {
		return nil
	}
	return v
}

// runStuck reports whether the Cube sends nothing on of what the run sent:
// its latest greeting, read lag after a send or later, says 0 % with slots
// held. open says that no such greeting came yet for a Cube that may have
// been stuck when the run began.
func (rt *runtime) runStuck(run *configRun, lag time.Duration) (stuck, open bool) {
	snap := rt.client.Snapshot()
	h, at := snap.Hello(), snap.HelloAt()
	if h == nil || len(h.Fields) <= 6 { // the portal's short line says no slots
		return false, false
	}
	b := rt.client.Budget()
	held := slotCapacity(b) - h.FreeMemorySlots
	run.mu.Lock()
	defer run.mu.Unlock()
	if h.DutyCycle == 0 && held <= 0 && at.After(run.freedAt) {
		run.freedAt = at // rebooted, or nothing sent yet: what went before says nothing
	}
	if h.DutyCycle > 0 || b.DutyCyclePct > 0 {
		run.suspect = false
		return false, false
	}
	shown := 0.0
	for _, send := range run.sends {
		switch {
		case !send.at.After(run.freedAt):
		case send.at.After(at.Add(-lag)):
			open = run.suspect
		case send.at.After(at.Add(-stuckWindow)):
			shown += send.cost
		}
	}
	if shown >= stuckCostPct && held > 0 {
		return true, false
	}
	return false, open
}
