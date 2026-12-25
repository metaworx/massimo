// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// What a settings run does after a restart, and when it must not go on (AP
// HouseSettings v1.5, Block 3): no room begins until seven minutes after
// the Cube's first greeting, since values on their way before the restart
// live in memory alone until their follow-up ends; then the Cube is read
// again, and what was on its way is judged by the C line: new is
// confirmed, old is sent again, once, anything else was changed. A run
// ends where the server was away too long, or its starter may not any
// more; an automatic update gets its turn.

import (
	"context"
	"errors"
	"slices"
	"time"

	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
)

// cubeWall is the Cube's clock at now, read as this host's local time,
// false where the Cube said none.
func (rt *runtime) cubeWall(now time.Time) (time.Time, bool) {
	c, ok := rt.client.Snapshot().CubeClock(now)
	if !ok {
		return time.Time{}, false
	}
	return time.Date(c.Year(), c.Month(), c.Day(), c.Hour(), c.Minute(), c.Second(), 0, time.Local), true
}

// wasAway reports whether a run last alive at alive is not to go on: the
// later of the server's and the Cube's clock is more than a day past it,
// or both are more than ten minutes before it.
func (s *Server) wasAway(rt *runtime, alive, now time.Time) bool {
	latest := now
	if c, ok := rt.cubeWall(now); ok && c.After(latest) {
		latest = c
	}
	times := s.opts.run.withDefaults()
	since := latest.Sub(alive)
	return since > times.away || since < -times.ahead
}

// starterGone reports whether the user the run acts for, or the API key
// that started it, may not send its values any more: gone, disabled, or
// without configure (lock for key locks). A run of an open server or of
// no user passes. The error is a store that could not be read, which says
// nothing about the starter.
func (s *Server) starterGone(ctx context.Context, run *configRun) (bool, error) {
	st := s.opts.Store
	if st == nil || run.userID == 0 {
		return false, nil
	}
	may := func(tok store.Token) (bool, error) {
		p, err := s.principalFor(ctx, tok, time.Now())
		var refused *forbiddenError
		switch {
		case errors.Is(err, errBadToken), errors.As(err, &refused):
			return false, nil
		case err != nil:
			return false, err
		}
		return p.has("configure") && (!run.locks || p.has("lock")), nil
	}
	if _, ok, err := st.LiveUser(ctx, run.userID); err != nil || !ok {
		return !ok, err
	}
	tok := store.Token{UserID: run.userID}
	if run.tokenID != 0 {
		key, ok, err := st.LiveToken(ctx, run.tokenID)
		if err != nil || !ok {
			return !ok, err
		}
		ok, err = may(key)
		if err != nil || !ok {
			return !ok, err
		}
		if key.UserID == run.userID {
			return false, nil
		}
	}
	ok, err := may(tok)
	return !ok && err == nil, err
}

// holdsRuns reports whether no settings run is to begin a room now: an
// automatic update that is due has its turn (nightTick), or an update is
// being started or runs.
func (s *Server) holdsRuns() bool {
	return time.Now().UnixNano() < s.yieldUntil.Load() || s.startUnderWay() != nil || s.helperRunning() != nil
}

// noteRun writes a line of the run that is no state of it: paused at the
// server's stop, resumed after its start.
func (s *Server) noteRun(rt *runtime, run *configRun, note string) {
	s.emitBy(rt, s.runEvent(rt, run, note, ""))
}

// resumeRun is a loaded run's way back into the run's loop: it waits for
// the Cube's first greeting, judges how long the server was away, waits
// runTimes.settle from that greeting, has the Cube read again and judges
// what was on its way. over says that the run ended meanwhile, as state
// and why.
func (s *Server) resumeRun(abort context.Context, rt *runtime, run *configRun, waiting func(string)) (state, why string, over bool) {
	times := s.opts.run.withDefaults()
	s.noteRun(rt, run, runResumed)
	server := s.runContext()
	// wait waits a tick, unless the run is over meanwhile.
	wait := func() bool {
		switch {
		case abort.Err() != nil || server.Err() != nil:
			state, why, over = runInterrupted, whyStopped, true
		case run.idleFor(time.Now()) >= times.idle:
			state, why, over = runInterrupted, whyIdle, true
		default:
			waiting(whyRestart)
			_ = s.saveRun(rt, run, false)
			select {
			case <-abort.Done():
			case <-time.After(times.tick):
			}
		}
		return !over
	}
	var first time.Time
	for first.IsZero() {
		if rt.client.Connected() {
			first = rt.client.Snapshot().HelloAt()
		}
		if first.IsZero() && !wait() {
			return
		}
	}
	if s.wasAway(rt, run.kept.alive, time.Now()) {
		return runInterrupted, whyAway, true
	}
	run.saveMu.Lock()
	run.kept.judged = true
	run.saveMu.Unlock()
	_ = s.saveRun(rt, run, true)
	for {
		gone, err := s.starterGone(abort, run)
		if gone {
			return runInterrupted, whyStarter, true
		}
		if err == nil {
			break
		}
		if !wait() {
			return
		}
	}
	for time.Since(first) < times.settle {
		if !wait() {
			return
		}
	}
	var readAt time.Time
	for {
		readAt = time.Now()
		res := rt.queue.Enqueue(engine.Command{Key: "refresh", Priority: engine.PriorityLow, Reconnect: true}).Wait(abort)
		if res.Err == nil {
			break
		}
		if !wait() {
			return
		}
	}
	for _, u := range run.units {
		u.resume(readAt)
	}
	_ = s.saveRun(rt, run, true)
	return "", "", false
}

// resume judges, after a restart, what of the room was on its way, by the
// C lines and the device list read since readAt: it goes the way of a
// command the connection cut off (resolve), sent again after a restart
// once at most. A value still to be sent that the device shows is
// confirmed.
func (u *roomUnit) resume(readAt time.Time) {
	times := u.s.opts.run.withDefaults()
	radiators, walls := roomThermostats(u.rt, u.room)
	here := append(radiators, walls...)
	type open struct {
		rf cube.RFAddress
		f  *runField
	}
	var all []open
	u.run.mu.Lock()
	for rf, f := range u.fields {
		all = append(all, open{rf, f})
	}
	u.run.mu.Unlock()
	for _, o := range all {
		_, holds := u.rt.currentValue(o.rf, o.f.name)
		shows := u.rt.shownByDevice(o.rf, o.f.name, o.f.new)
		u.run.mu.Lock()
		f := o.f
		cut := f.state == unitSending || f.state == unitSent || f.state == unitUnknown || f.state == unitWaiting && f.partial
		switch {
		case (cut || f.state == unitWaiting) && (!holds || !slices.Contains(here, o.rf)):
			f.state, f.why, f.cutAt = unitSkipped, skipGone, time.Time{}
		case cut:
			f.state, f.cutAt, f.askedAt, f.afterRestart = unitUnknown, readAt.Add(-times.answer), time.Time{}, true
		case f.state == unitWaiting && shows:
			f.state = unitConfirmed
		}
		u.run.mu.Unlock()
	}
	u.resolve(time.Now())
}

// judgeRestart judges a field that was on its way at a restart, by what
// its device shows: a day of two radiograms half by half. old is the value
// written at the plan, was what the device showed before the send.
func judgeRestart(old, was, new, shown any, partial bool) cutVerdict {
	next, ok := new.(cube.DayProgram)
	if !ok || len(next) <= firstPoints {
		return judgeCutOff(old, was, new, shown, partial, false)
	}
	day, _ := shown.(cube.DayProgram)
	switch {
	case sameValue(shown, new):
		return cutConfirmed
	case sameValue(shown, old), sameValue(shown, was), old == nil && was == nil:
		return cutResend
	}
	for _, v := range []any{was, old} {
		before, ok := v.(cube.DayProgram)
		switch {
		case !ok:
		case (cube.DayProgramPart{Points: next[:firstPoints]}).Shown(day):
			// The second radiogram is missing. What the device held there
			// before shows only where that day was as long.
			if len(before) <= firstPoints || len(day) >= firstPoints && slices.Equal(day[firstPoints:], before[firstPoints:]) {
				return cutResend
			}
		case len(before) > firstPoints && (cube.DayProgramPart{Points: before[:firstPoints]}).Shown(day):
			// The first radiogram is missing.
			return cutResend
		}
	}
	return cutChanged
}

// firstPoints are the switch points of a day's first radiogram.
const firstPoints = 7
