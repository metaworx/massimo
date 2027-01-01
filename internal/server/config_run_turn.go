// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The turn on the air (AP HouseSettings v1.27, D21-A and D23-A): all Cubes
// send on one frequency, so settings are sent for one room at a time over
// all of them. The next begins once the last is confirmed or has failed, or
// after runTimes.turn without either. A settings run takes the turn for each
// room, a restore for each step, a single write of settings or of a week
// programme for itself, before the runs in line. Those that want it stand in
// line; a run that waits for anything else steps out. Temperatures, modes,
// the boost and the key lock go at once, and the next turn of another Cube
// waits runTimes.gap after them (heard).

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// turnUnit is a unit that takes the turn.
type turnUnit interface {
	pending() bool
	// onAir reports whether something of it was sent and is neither
	// confirmed nor given up.
	onAir() bool
}

// turnAsk is who wants the turn: a run or a write (owner), of a Cube, for a
// unit.
type turnAsk struct {
	owner any // *configRun or *writeUnit
	rt    *runtime
	unit  turnUnit
	// first has it stand before the runs in line, as a single write does.
	first bool
	// ownFree says that it waits for nothing of its own Cube on the air, as
	// one Cube's radiograms do not disturb each other.
	ownFree    bool
	limit, gap time.Duration
}

// runTurn is the server's turn: the unit that has it, and those in line for
// it. Its mutex is taken before a run's and the confirmations', never after.
type runTurn struct {
	mu   sync.Mutex
	has  turnAsk // who has or last had it, no owner before the first
	at   time.Time
	left bool // its run waits for something else: only what is on the air still counts
	line []turnAsk
	// air is when a Cube last took a radiogram, airOf which.
	air   time.Time
	airOf *runtime
}

// take gives a the turn where it is free and nobody was in line before, or
// where it has it already. Otherwise it is in line, and own says that it is
// the last of its own that is waited for.
func (t *runTurn) take(a turnAsk, now time.Time) (ok, own bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	same := t.has.owner == a.owner && t.has.unit == a.unit
	if same && !t.left {
		t.at = now
		return true, false
	}
	// A room in parts waits for no part of its own.
	busy := t.has.owner != nil && !same && !(a.ownFree && t.has.rt == a.rt) &&
		now.Sub(t.at) < a.limit && (!t.left && t.has.unit.pending() || t.has.unit.onAir())
	busyAir := t.airOf != nil && t.airOf != a.rt && now.Sub(t.air) < a.gap
	if busy || busyAir || len(t.line) > 0 && t.line[0].owner != a.owner {
		t.queue(a)
		return false, busy && t.has.owner == a.owner
	}
	t.drop(a.owner)
	t.has, t.at, t.left = a, now, false
	return true, false
}

// queue puts a in line, unless it is in it: a write before the runs.
func (t *runTurn) queue(a turnAsk) {
	if slices.ContainsFunc(t.line, func(x turnAsk) bool { return x.owner == a.owner }) {
		return
	}
	at := len(t.line)
	if a.first {
		if i := slices.IndexFunc(t.line, func(x turnAsk) bool { return !x.first }); i >= 0 {
			at = i
		}
	}
	t.line = slices.Insert(t.line, at, a)
}

func (t *runTurn) drop(owner any) {
	t.line = slices.DeleteFunc(t.line, func(x turnAsk) bool { return x.owner == owner })
}

// keeps reports whether unit of owner still has the turn, which counts from
// now again.
func (t *runTurn) keeps(owner any, unit turnUnit, now time.Time) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.has.owner != owner || t.has.unit != unit || t.left {
		return false
	}
	t.at = now
	return true
}

// leave takes owner out of the line and ends its turn but for what it has
// on the air.
func (t *runTurn) leave(owner any) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.drop(owner)
	if t.has.owner == owner {
		t.left = true
	}
}

// heard notes that rt's Cube took a radiogram, whoever asked for it.
func (t *runTurn) heard(rt *runtime, now time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.air, t.airOf = now, rt
}

// writeUnit is a single write of settings or of a week programme.
type writeUnit struct {
	rt   *runtime
	done chan struct{} // closed once the request is through
}

func (u *writeUnit) pending() bool {
	select {
	case <-u.done:
		return false
	default:
		return true
	}
}

// onAir reports whether a setting is on its way to a device of the Cube.
func (u *writeUnit) onAir() bool {
	return slices.ContainsFunc(u.rt.client.Snapshot().Devices(), func(rf cube.RFAddress) bool {
		pending, _, _ := u.rt.onWay(rf)
		return len(pending) > 0
	})
}

// turnPoll is how often a write in line asks again.
const turnPoll = 100 * time.Millisecond

// lockSettingsInTurn is lockSettings for a write that takes the turn: it
// waits for what another Cube has on the air, before it takes the Cube's
// lock, as long as ctx lets it. What it returns releases both.
func (s *Server) lockSettingsInTurn(ctx context.Context, rt *runtime) (func(), error) {
	if err := s.checkUnlocked(ctx, rt); err != nil {
		return nil, err
	}
	times := s.opts.run.withDefaults()
	u := &writeUnit{rt: rt, done: make(chan struct{})}
	ask := turnAsk{owner: u, rt: rt, unit: u, first: true, ownFree: true, limit: times.turn, gap: times.gap}
	for {
		if ok, _ := s.turn.take(ask, time.Now()); ok {
			break
		}
		select {
		case <-ctx.Done():
			s.turn.leave(u)
			return nil, refuseSaying(http.StatusBadGateway, ctx.Err().Error(), codeCommandTimedOut)
		case <-time.After(turnPoll):
		}
	}
	unlock, err := s.lockSettings(ctx, rt)
	if err != nil {
		close(u.done)
		s.turn.leave(u)
		return nil, err
	}
	return func() {
		unlock()
		s.turn.keeps(u, u, time.Now()) // counted from the end of the send
		close(u.done)
	}, nil
}

// onAir reports whether the Cube accepted something of the room that the
// devices do not show yet, or it is being sent.
func (u *roomUnit) onAir() bool {
	return u.any(func(f *runField) bool { return f.state == unitSending || f.state == unitSent })
}

// onAir reports whether the Cube accepted the step and the devices do not
// show it yet, or it is being sent.
func (u *stepUnit) onAir() bool {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	return u.state == unitSending || u.state == unitSent
}
