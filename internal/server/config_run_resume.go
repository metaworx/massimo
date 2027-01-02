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
// more; a room that is no longer in its starter's apartments is not sent;
// an automatic update gets its turn.

import (
	"context"
	"errors"
	"net/http"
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

// sinceAlive is how far the later of the server's and the Cube's clock is
// past alive, negative where both are before it.
func (rt *runtime) sinceAlive(alive, now time.Time) time.Duration {
	latest := now
	if c, ok := rt.cubeWall(now); ok && c.After(latest) {
		latest = c
	}
	return latest.Sub(alive)
}

// starterLimits are the scopes a starter limited to apartments is held to
// now, one for each principal its run rests on: a room is sent only where
// every one of them holds it. None for a starter that is not limited.
type starterLimits []*store.Scope

// reaches reports whether the room of the uuid may be sent.
func (l starterLimits) reaches(uuid string) bool {
	return !slices.ContainsFunc(l, func(sc *store.Scope) bool { return !sc.Reaches(uuid) })
}

// until is the earliest time at which one of the scopes changes by the
// clock, the zero time for none.
func (l starterLimits) until() time.Time {
	var first time.Time
	for _, sc := range l {
		if !sc.Until.IsZero() && (first.IsZero() || sc.Until.Before(first)) {
			first = sc.Until
		}
	}
	return first
}

// starterGone reports whether the user the run acts for, or the API key
// that started it, may not send any more (starterNow).
func (s *Server) starterGone(ctx context.Context, run *configRun) (bool, error) {
	gone, _, err := s.starterNow(ctx, run)
	return gone, err
}

// starterNow reports whether the starter may not send its values any more:
// gone, disabled, or without configure (lock for key locks); and, where it
// may, the limits its apartments set it now (AP HouseSettings, Block 10a):
// a room outside them is not sent, the others are. A run of an open server
// or of no user passes. The error is a store that could not be read, which
// says nothing about the starter.
func (s *Server) starterNow(ctx context.Context, run *configRun) (bool, starterLimits, error) {
	st := s.opts.Store
	if st == nil || run.userID == 0 {
		return false, nil, nil
	}
	s.reached("starter")
	var limits starterLimits
	may := func(tok store.Token) (bool, error) {
		p, err := s.principalFor(ctx, tok, s.now())
		var refused *forbiddenError
		switch {
		case errors.Is(err, errBadToken), errors.As(err, &refused):
			return false, nil
		case err != nil:
			return false, err
		}
		if p.scoped() {
			limits = append(limits, p.scope)
		}
		return p.has("configure") && (!run.locks || p.has("lock")), nil
	}
	if _, ok, err := st.LiveUser(ctx, run.userID); err != nil || !ok {
		return !ok && err == nil, nil, err
	}
	tok := store.Token{UserID: run.userID}
	if run.identityID != 0 {
		return s.actsForGone(ctx, run)
	}
	if run.tokenID != 0 {
		key, ok, err := st.LiveToken(ctx, run.tokenID)
		if err != nil || !ok {
			return !ok && err == nil, nil, err
		}
		if key.Kind != store.TokenAPI {
			return true, nil, nil // the id is not the key's any more
		}
		ok, err = may(key)
		if err != nil || !ok {
			return !ok && err == nil, nil, err
		}
		if key.UserID == run.userID {
			return false, limits, nil
		}
	}
	ok, err := may(tok)
	if err != nil || !ok {
		return !ok && err == nil, nil, err
	}
	return false, limits, nil
}

// actsForGone is starterNow for a run a call through an integration
// started for one of its users: the integration's key, the installation
// it was accepted for, its own user, the link and the chain at that call's
// level must still leave configure (lock for key locks).
func (s *Server) actsForGone(ctx context.Context, run *configRun) (bool, starterLimits, error) {
	st, now := s.opts.Store, s.now()
	key, ok, err := st.LiveToken(ctx, run.tokenID)
	if err != nil || !ok {
		return !ok && err == nil, nil, err
	}
	if key.Kind != store.TokenAPI {
		return true, nil, nil
	}
	p, err := s.principalFor(ctx, key, now)
	var refused *forbiddenError
	switch {
	case errors.Is(err, errBadToken), errors.As(err, &refused):
		return true, nil, nil
	case err != nil:
		return false, nil, err
	}
	integ, ok, err := st.IntegrationOfUser(ctx, p.user.ID)
	if err != nil || !ok || integ.State != store.IntegrationActive || integ.InstanceID != run.instance {
		return err == nil, nil, err
	}
	id, ok, err := st.IntegrationIdentityByID(ctx, run.identityID)
	if err != nil || !ok || id.IntegrationID != integ.ID || id.EffectiveUserID != run.userID {
		return err == nil, nil, err
	}
	q, no := s.actingFor(ctx, p, withinIntegration(p.caps, integ), &integ, &id, run.level, now)
	if no != nil {
		if no.status >= http.StatusInternalServerError {
			return false, nil, errors.New(no.msg)
		}
		return true, nil, nil
	}
	if !q.has("configure") || run.locks && !q.has("lock") {
		return true, nil, nil
	}
	if q.scoped() {
		return false, starterLimits{q.scope}, nil
	}
	return false, nil, nil
}

// roomUUIDs are the uuids of the Cube's rooms by their numbers, as the
// store has them.
func (rt *runtime) roomUUIDs(ctx context.Context) (map[uint8]string, error) {
	uuids := map[uint8]string{}
	if id := rt.storeID.Load(); id != 0 && rt.store != nil {
		rows, err := rt.store.Rooms(ctx, id)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			uuids[row.RoomID] = row.UUID
		}
	}
	return uuids, nil
}

// leaveOutside takes out of the run what is still to be sent of rooms the
// starter's limits do not hold, by the rooms' uuids; it reports whether it
// took any. A room the store has no row of is none of theirs.
func (s *Server) leaveOutside(ctx context.Context, rt *runtime, run *configRun, limits starterLimits) (bool, error) {
	if limits == nil {
		return false, nil
	}
	uuids, err := rt.roomUUIDs(ctx)
	if err != nil {
		return false, err
	}
	left := false
	for _, u := range run.units {
		ru, ok := u.(*roomUnit)
		if !ok || !ru.pending() {
			continue
		}
		if uuid := uuids[ru.room]; uuid == "" || !limits.reaches(uuid) {
			ru.leaveOut()
			left = true
		}
	}
	return left, nil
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
			run.hear(rt)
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
		if rt.client.Connected() && !rt.otherCube(run) {
			first = rt.client.Snapshot().HelloAt()
		}
		if first.IsZero() && !wait() {
			return
		}
	}
	if rt.sinceAlive(run.kept.alive, time.Now()) > times.away {
		return runInterrupted, whyAway, true
	}
	for run.restore == nil { // a restore goes on without its starter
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
	// The wait for the settle time is no idle time.
	for last := time.Now(); time.Since(first) < times.settle; {
		if !wait() {
			return
		}
		run.leaveOut(time.Since(last))
		last = time.Now()
	}
	s.reached("settled")
	var readAt time.Time
	for {
		readAt = time.Now()
		res := rt.queue.Enqueue(engine.Command{Key: "refresh", Priority: engine.PriorityLow, Reconnect: true}).Wait(abort)
		if res.Err == nil && !rt.otherCube(run) {
			break
		}
		if !wait() {
			return
		}
	}
	// Judged again by the greeting of that read: a box without a clock of
	// its own may have set it, and the Cube's, since the first one.
	if d := rt.sinceAlive(run.kept.alive, time.Now()); d > times.away || d < -times.ahead {
		return runInterrupted, whyAway, true
	}
	run.saveMu.Lock()
	run.kept.judged = true
	run.saveMu.Unlock()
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
	// Which members were silent when the run began is not stored: those
	// silent now are not waited for.
	u.noteSilent()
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
		now, known := u.rt.deviceShows(o.rf, o.f.name)
		u.run.mu.Lock()
		f := o.f
		cut := f.state == unitSending || f.state == unitSent || f.state == unitUnknown || f.state == unitWaiting && f.partial
		// A power cut may have lost the "sending" commit after the first
		// radiogram of a day: a day that is neither the old nor the new one
		// is judged half by half too.
		if isLongDay(f.new) && f.state == unitWaiting && known && !shows && !sameValue(now, f.old) {
			cut = true
			// Half of it shows: the run sent it, which its Undo asks for.
			if !f.partial && f.sentAt.IsZero() && !sameValue(now, f.was) && judgeRestart(f.old, f.was, f.new, now, false) == cutResend {
				f.sentAt = readAt
			}
		}
		// Of a forced value only one the Cube accepted counts by what is
		// read now.
		f.unproven = f.force && f.state != unitSent
		switch {
		case (cut || f.state == unitWaiting) && (!holds || !slices.Contains(here, o.rf)):
			f.state, f.why, f.cutAt = unitSkipped, skipGone, time.Time{}
		case cut:
			f.state, f.cutAt, f.askedAt, f.afterRestart = unitUnknown, readAt.Add(-times.answer), time.Time{}, true
		case f.state == unitWaiting && shows && !f.force:
			f.state = unitConfirmed
			// An Undo of the run covers it.
			if f.sentAt.IsZero() {
				f.sentAt = readAt
			}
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
		case len(before) > firstPoints && (cube.DayProgramPart{Points: before[:firstPoints]}).Shown(day) &&
			(len(day) == firstPoints || (cube.DayProgramPart{From: firstPoints, Points: next[firstPoints:], Last: true}).Shown(day)):
			// The first radiogram is missing: the rest is the new day's.
			return cutResend
		}
	}
	return cutChanged
}

// isLongDay reports whether v is a day of two radiograms.
func isLongDay(v any) bool {
	day, ok := v.(cube.DayProgram)
	return ok && len(day) > firstPoints
}

// firstPoints are the switch points of a day's first radiogram.
const firstPoints = 7
