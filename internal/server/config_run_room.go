// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The unit of a settings run that is a room's changes (AP HouseSettings
// v1.4, Block 2). At the room's turn its commands are built again from the
// values written (written): a field that has the new value by now is not
// sent, one that no longer has the old value is skipped, as one of a
// thermostat that is gone. One command goes at a time, a wakeup of the
// room and its radiograms; each thermostat's result comes from the replies
// to its lines. A command the Cube took is followed up and confirmed as a
// write of the API is. Sent means that the Cube accepted it; only a read
// of the C line, or of the L entry for the key lock and the display,
// confirms.

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"slices"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/view"
)

// The states of a field, a thermostat and a room of a run.
const (
	unitWaiting     = "waiting"
	unitSending     = "sending"
	unitSent        = "sent" // the Cube accepted it, the devices do not show it yet
	unitConfirmed   = "confirmed"
	unitUnconfirmed = "unconfirmed" // not shown within the write's time
	unitPartial     = "partial"
	unitFailed      = "failed" // the Cube discarded it
	unitSkipped     = "skipped"
	unitUnsent      = "unsent"
	unitUnknown     = "unknown" // cut off on its way
)

// Why a field was skipped.
const (
	skipChanged = "changed" // it no longer has the plan's old value
	skipGone    = "gone"    // the thermostat left the room or the Cube
)

// runField is a field of a thermostat that the run sends.
type runField struct {
	pos      int // its place among the run's, for the store
	name     string
	old, new any
	// was is what the device showed right before the last send, nil where
	// it showed nothing: old is the value written at the plan, which the
	// device may never have shown.
	was        any
	state, why string
	// force sends it although the device shows the new value, or the Cube
	// holds it as written, already.
	force bool
	// afresh says that a Retry or an Undo decides about it only once its
	// device has been read (cutAt).
	afresh bool
	// unproven says of a forced value that the Cube has not been seen to
	// accept it, cut off as it was: the new value read back does not tell
	// that it went, and it is sent once more.
	unproven bool
	// partial says that some of its radiograms reached the Cube and not
	// all were accepted: it is sent again whole. resent says that it was
	// sent again after a command cut off.
	partial, resent bool
	// cutAt is when the connection cut its command off, while the device is
	// still to be read; zero once judged.
	cutAt time.Time
	// sentAt is when the Cube accepted it; stale that the device showed the
	// new value already then, so that only a later read confirms it. askedAt
	// is when the run last asked for that read.
	sentAt  time.Time
	stale   bool
	askedAt time.Time
	// attempts counts the commands queued with it; restarted says that it
	// was sent again after a restart, afterRestart that what it was cut off
	// by was one.
	attempts                int
	restarted, afterRestart bool
}

type runDevice struct {
	rf     cube.RFAddress
	fields []*runField
}

// roomUnit is a room's changes. Its state, and its devices' fields, are
// guarded by the run's mutex.
type roomUnit struct {
	s       *Server
	rt      *runtime
	run     *configRun
	room    uint8
	devices []*runDevice
	// silent are the members the Cube held no state for when the run began,
	// and those the room has given up waiting for; since is when a further
	// one fell silent.
	silent  map[cube.RFAddress]bool
	since   time.Time
	waitWhy string
	// carried says that a Retry took the room along from the run before
	// with nothing of it to send.
	carried bool
	// full is since when the ceiling holds the room's next command.
	full time.Time
	// tight is since when the memory slots alone hold the room.
	tight time.Time
}

func (s *Server) newRoomUnit(rt *runtime, run *configRun, p plannedRoom) *roomUnit {
	u := &roomUnit{s: s, rt: rt, run: run, room: p.id, silent: map[cube.RFAddress]bool{}}
	for _, rf := range view.Silent(rt.client.Snapshot(), p.id, nil) {
		u.silent[rf] = true
	}
	for _, d := range p.devices {
		rd := &runDevice{rf: d.rf}
		for _, f := range d.fields {
			rd.fields = append(rd.fields, &runField{pos: run.nextPos, name: f.name, old: f.old, new: f.new, state: unitWaiting})
			run.nextPos++
			run.locks = run.locks || f.name == fieldLocked
		}
		u.devices = append(u.devices, rd)
	}
	return u
}

// fields are the unit's fields with their thermostats, under run.mu.
func (u *roomUnit) fields(yield func(cube.RFAddress, *runField) bool) {
	for _, d := range u.devices {
		for _, f := range d.fields {
			if !yield(d.rf, f) {
				return
			}
		}
	}
}

func (u *roomUnit) any(match func(*runField) bool) bool {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	for _, f := range u.fields {
		if match(f) {
			return true
		}
	}
	return false
}

func (u *roomUnit) pending() bool {
	return u.any(func(f *runField) bool { return f.state == unitWaiting || !f.cutAt.IsZero() })
}

func (u *roomUnit) confirming() bool {
	return u.any(func(f *runField) bool { return f.state == unitSent || f.state == unitUnconfirmed })
}

func (u *roomUnit) wait(why string) {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	u.waitWhy = why
}

func (u *roomUnit) crowded(now time.Time, slotsOnly bool) {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	since := &u.full
	if slotsOnly {
		since = &u.tight
	}
	if since.IsZero() {
		*since = now
	}
}

// splitSlots reports whether the room goes in parts that fit into the free
// memory slots: only once the budget was read again after the slots alone
// held it, the figure before being seconds old.
func (u *roomUnit) splitSlots() bool {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	return !u.tight.IsZero() && u.run.lastRead.After(u.tight)
}

// settle gives the fields of a run that is over, as read from the store,
// an end: what was being sent is cut off, what waited is not sent.
func (u *roomUnit) settle() {
	u.stop()
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	for _, f := range u.fields {
		if f.state == unitSending {
			f.state = unitUnknown
		}
	}
}

// noteSilent notes the members the Cube holds no state for now, which the
// room does not wait for.
func (u *roomUnit) noteSilent() {
	silent := view.Silent(u.rt.client.Snapshot(), u.room, nil)
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	for _, rf := range silent {
		u.silent[rf] = true
	}
}

func (u *roomUnit) stop() {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	for _, f := range u.fields {
		switch {
		case !f.cutAt.IsZero():
			f.state, f.cutAt = unitUnknown, time.Time{}
		case f.state == unitWaiting:
			f.state = unitUnsent
		}
	}
}

// leaveOut has the room sent no more, its starter's apartments not holding
// it now: what waits is not sent, why scope; what was cut off stays
// unknown.
func (u *roomUnit) leaveOut() {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	for _, f := range u.fields {
		switch {
		case !f.cutAt.IsZero():
			f.state, f.cutAt, f.askedAt = unitUnknown, time.Time{}, time.Time{}
		case f.state == unitWaiting:
			f.state, f.why = unitUnsent, whyScope
		}
	}
}

// deviceShows is what rf shows of field: its C line's value, for the key
// lock and the display mode its L entry's; false where it says none.
func (rt *runtime) deviceShows(rf cube.RFAddress, field string) (any, bool) {
	snap := rt.client.Snapshot()
	if field == fieldLocked || field == fieldDisplay {
		st, ok := snap.State(rf)
		switch {
		case !ok || !st.Valid:
			return nil, false
		case field == fieldLocked:
			return st.PanelLocked, true
		case st.DisplayActual != nil:
			return *st.DisplayActual, true
		}
		return nil, false
	}
	return configValue(snap.Config(rf), field)
}

// shownByDevice reports whether rf shows value as field's.
func (rt *runtime) shownByDevice(rf cube.RFAddress, field string, value any) bool {
	v, ok := rt.deviceShows(rf, field)
	return ok && sameValue(v, value)
}

// readSince reports whether what shows field of rf was read after at.
func (rt *runtime) readSince(rf cube.RFAddress, field string, at time.Time) bool {
	snap := rt.client.Snapshot()
	if field == fieldLocked || field == fieldDisplay {
		return snap.ListAt().After(at)
	}
	return snap.ConfigAt(rf).After(at)
}

// askRead has rf's C line read again, without waiting for it; the device
// list comes by itself.
func (rt *runtime) askRead(rf cube.RFAddress, field string) {
	if field != fieldLocked && field != fieldDisplay {
		rt.queue.Enqueue(engine.Command{Lines: []cube.Message{cube.CmdConfig(rf)}})
	}
}

// What becomes of a field whose command was cut off.
type cutVerdict int

const (
	cutConfirmed cutVerdict = iota // the device shows the new value
	cutResend                      // it is sent again, once
	cutUnknown                     // it was sent again already
	cutChanged                     // something else changed it
)

// judgeCutOff judges a field whose command the connection cut off, by
// what its device shows now: partial for one of several radiograms of
// which some arrived, resent for one sent again after a cut already.
func judgeCutOff(old, was, new, shown any, partial, resent bool) cutVerdict {
	switch {
	case sameValue(shown, new):
		return cutConfirmed
	case !partial && !sameValue(shown, old) && !sameValue(shown, was) && (old != nil || was != nil):
		return cutChanged
	case resent:
		return cutUnknown
	}
	return cutResend
}

// resolve judges the fields cut off once their devices were read late
// enough to have answered; it gives up after the run's time for a silent
// device.
func (u *roomUnit) resolve(now time.Time) {
	times := u.s.opts.run.withDefaults()
	if !u.rt.client.Connected() {
		return
	}
	for f, rf := range u.cut() {
		u.run.mu.Lock()
		cutAt, askedAt := f.cutAt, f.askedAt
		u.run.mu.Unlock()
		if cutAt.IsZero() || now.Sub(cutAt) < times.answer {
			continue
		}
		shown, ok := u.rt.deviceShows(rf, f.name)
		if !ok || !u.rt.readSince(rf, f.name, cutAt.Add(times.answer)) {
			switch {
			case now.Sub(cutAt) >= times.silent:
				u.run.mu.Lock()
				f.cutAt, f.askedAt = time.Time{}, time.Time{}
				u.run.mu.Unlock()
			case askedAt.IsZero() || now.Sub(askedAt) >= times.answer:
				u.rt.askRead(rf, f.name)
				u.run.mu.Lock()
				f.askedAt = now
				u.run.mu.Unlock()
			}
			continue
		}
		u.run.mu.Lock()
		if f.afresh {
			u.decideAfresh(f, shown)
			u.run.mu.Unlock()
			continue
		}
		var verdict cutVerdict
		if f.afterRestart {
			verdict = judgeRestart(f.old, f.was, f.new, shown, f.partial)
		} else {
			verdict = judgeCutOff(f.old, f.was, f.new, shown, f.partial, f.resent)
		}
		// A forced value that may not have gone is not confirmed by what
		// the device showed already: it is sent once more, and where no
		// resend is left it stays unknown.
		if verdict == cutConfirmed && f.unproven {
			verdict = cutResend
			if f.afterRestart && f.restarted || !f.afterRestart && f.resent {
				verdict = cutUnknown
			}
		}
		switch verdict {
		case cutConfirmed:
			f.state = unitConfirmed
		case cutResend:
			switch {
			case !f.afterRestart:
				f.state, f.resent = unitWaiting, true
			case f.restarted: // once after a restart at most
				f.state, f.sentAt, f.stale = unitUnconfirmed, now, false
			default:
				// Where nothing of the run has gone out, this is no
				// resend.
				f.state, f.restarted = unitWaiting, f.attempts > 0
				// Half a day is sent again whole.
				f.partial = f.partial || isLongDay(f.new) && !sameValue(shown, f.old)
			}
		case cutChanged:
			f.state, f.why = unitSkipped, skipChanged
		}
		f.cutAt, f.askedAt, f.afterRestart = time.Time{}, time.Time{}, false
		u.run.mu.Unlock()
	}
}

// decideAfresh decides, under run.mu, about a field of a Retry or an Undo
// whose device has been read now and shows shown. It is no resend after a
// cut: nothing of this run has gone out.
func (u *roomUnit) decideAfresh(f *runField, shown any) {
	switch judgeHalves(f.old, f.was, f.new, shown, f.partial) {
	case cutConfirmed:
		f.state = unitConfirmed
		if f.force {
			f.state = unitWaiting
		}
	case cutChanged:
		f.state, f.why = unitSkipped, skipChanged
	default:
		// Sent although the Cube may hold it as written: the C line says the
		// device has it not. Half a day is sent again whole.
		f.partial = f.partial || isLongDay(f.new) && !sameValue(shown, f.old) && !sameValue(shown, f.was)
		f.state, f.force = unitWaiting, true
	}
	f.cutAt, f.askedAt, f.afresh = time.Time{}, time.Time{}, false
}

// cut are the fields whose device is still to be read after a cut.
func (u *roomUnit) cut() map[*runField]cube.RFAddress {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	out := map[*runField]cube.RFAddress{}
	for rf, f := range u.fields {
		if !f.cutAt.IsZero() {
			out[f] = rf
		}
	}
	return out
}

// todo are the fields still to be sent, as the Cube is now: their
// thermostats in the unit's order and their new values. With settle, a
// field that is not to be sent any more takes its state.
func (u *roomUnit) todo(settle bool) ([]cube.RFAddress, map[cube.RFAddress]map[string]any) {
	radiators, walls := roomThermostats(u.rt, u.room)
	here := append(radiators, walls...)
	type open struct {
		rf             cube.RFAddress
		f              *runField
		partial, force bool
		state, why     string
	}
	var all []*open
	u.run.mu.Lock()
	for rf, f := range u.fields {
		if f.state == unitWaiting {
			all = append(all, &open{rf: rf, f: f, partial: f.partial, force: f.force})
		}
	}
	u.run.mu.Unlock()
	want := map[cube.RFAddress]map[string]any{}
	for _, o := range all {
		cur, holds := u.rt.currentValue(o.rf, o.f.name)
		coming, onWay := u.rt.valueOnWay(o.rf, o.f.name)
		switch {
		case !holds || !slices.Contains(here, o.rf):
			o.state, o.why = unitSkipped, skipGone
		// A forced value is sent where the device shows the new one already,
		// not where something else changed it since.
		case o.force && !sameValue(cur, o.f.new) && (onWay && coming != nil && !sameValue(coming, o.f.new) && !sameValue(coming, o.f.old) ||
			!o.partial && cur != nil && o.f.old != nil && !sameValue(cur, o.f.old) && !sameValue(cur, o.f.was) ||
			o.partial && cur != nil && judgeHalves(o.f.old, o.f.was, o.f.new, cur, true) == cutChanged):
			o.state, o.why = unitSkipped, skipChanged
		// A field sent in part may show neither value, but not another's.
		case o.partial && !o.force && !sameValue(cur, o.f.new) && (onWay && coming != nil && !sameValue(coming, o.f.new) && judgeHalves(o.f.old, o.f.was, o.f.new, coming, true) == cutChanged ||
			cur != nil && judgeHalves(o.f.old, o.f.was, o.f.new, cur, true) == cutChanged):
			o.state, o.why = unitSkipped, skipChanged
		case sameValue(cur, o.f.new) && !o.force:
			o.state = unitSent // on its way by another write
			if u.rt.shownByDevice(o.rf, o.f.name, o.f.new) {
				o.state = unitConfirmed
			}
		case !o.partial && !o.force && cur != nil && o.f.old != nil && !sameValue(cur, o.f.old) && !sameValue(cur, o.f.was):
			o.state, o.why = unitSkipped, skipChanged
		default:
			if want[o.rf] == nil {
				want[o.rf] = map[string]any{}
			}
			want[o.rf][o.f.name] = o.f.new
		}
	}
	// A minimum above the maximum, as a change since the plan can make it,
	// is not sent.
	for rf, fields := range want {
		low, _ := u.rt.currentValue(rf, cfgMin)
		high, _ := u.rt.currentValue(rf, cfgMax)
		if v, ok := fields[cfgMin]; ok {
			low = v
		}
		if v, ok := fields[cfgMax]; ok {
			high = v
		}
		l, lok := low.(float64)
		h, hok := high.(float64)
		if !lok || !hok || l <= h {
			continue
		}
		for _, o := range all {
			if o.rf == rf && (o.f.name == cfgMin || o.f.name == cfgMax) && o.state == "" {
				o.state, o.why = unitSkipped, skipChanged
				delete(fields, o.f.name)
			}
		}
		if len(fields) == 0 {
			delete(want, rf)
		}
	}
	var order []cube.RFAddress
	for _, d := range u.devices {
		if want[d.rf] != nil {
			order = append(order, d.rf)
		}
	}
	if settle {
		u.run.mu.Lock()
		for _, o := range all {
			if o.state != "" {
				o.f.state, o.f.why = o.state, o.why
			}
		}
		u.run.mu.Unlock()
	}
	return order, want
}

// newSilent are the members that fell silent after the run began.
func (u *roomUnit) newSilent() []cube.RFAddress {
	now := view.Silent(u.rt.client.Snapshot(), u.room, nil)
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	return slices.DeleteFunc(now, func(rf cube.RFAddress) bool { return u.silent[rf] })
}

// waitsForSilent reports whether the room waits for a member that fell
// silent after the run began, as after a restart of the Cube. It waits only
// where a radiogram to the room would go without that silence, up to the
// run's silent time and not so long that the run would end idle; then the
// room is sent to each thermostat.
func (u *roomUnit) waitsForSilent(now time.Time) bool {
	fell := u.newSilent()
	if len(fell) > 0 {
		order, want := u.todo(false)
		pieces, err := u.s.roomPieces(u.rt, u.room, order, want, len(fell) < len(view.Silent(u.rt.client.Snapshot(), u.room, nil)))
		if err != nil || !slices.ContainsFunc(pieces, func(p runPiece) bool { return p.target == 0 }) {
			fell = nil
		}
	}
	times := u.s.opts.run.withDefaults()
	idle := u.run.idleFor(now)
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	switch {
	case len(fell) == 0:
		u.since = time.Time{}
		return false
	case u.since.IsZero():
		u.since = now
	}
	if now.Sub(u.since) < times.silent && idle < times.idle*3/4 {
		return true
	}
	for _, rf := range fell {
		u.silent[rf] = true
	}
	u.since = time.Time{}
	return false
}

// limit is the most a command of the room is to cost: the ceiling, or,
// once the ceiling has held the room for the run's split time, what is left
// under it.
func (u *roomUnit) limit(now time.Time) float64 {
	times := u.s.opts.run.withDefaults()
	u.run.mu.Lock()
	full := u.full
	u.run.mu.Unlock()
	if full.IsZero() || now.Sub(full) < times.split {
		return runCeilingPct
	}
	return runCeilingPct - u.rt.runFigure(u.run, times.lag)
}

func (u *roomUnit) next(now time.Time) runNext {
	u.resolve(now)
	if u.any(func(f *runField) bool { return !f.cutAt.IsZero() }) {
		if !u.rt.client.Connected() {
			return runNext{blocked: whyCube}
		}
		return runNext{blocked: whyReading}
	}
	if u.waitsForSilent(now) {
		return runNext{blocked: whySilent}
	}
	n := runNext{ceiling: runCeilingPct, held: u.s.opts.run.withDefaults().held}
	order, want := u.todo(false)
	commands, err := u.s.roomCommands(u.rt, u.room, order, want, u.limit(now), u.splitSlots())
	if err != nil || len(commands) == 0 {
		return n // nothing to send: send settles it
	}
	n.cost, n.slots = commands[0].cost(), commands[0].slots
	return n
}

func (u *roomUnit) send(ctx, after context.Context, gate func(runNext) bool, hooks runHooks) runSent {
	order, want := u.todo(true)
	commands, err := u.s.roomCommands(u.rt, u.room, order, want, u.limit(time.Now()), u.splitSlots())
	if err != nil {
		u.fail(want, asFailure(err).Code)
		return runSent{}
	}
	if len(commands) == 0 {
		u.fail(want, "") // a field no radiogram carries
		return runSent{}
	}
	// The commands come from a later reading of the Cube than next's: a
	// member that fell silent between the two has them go to each
	// thermostat, and is to be waited for all the same.
	if u.waitsForSilent(time.Now()) {
		return runSent{held: whySilent}
	}
	c := commands[0]
	times := u.s.opts.run.withDefaults()
	next := runNext{cost: c.cost(), slots: c.slots, ceiling: runCeilingPct, held: times.held}
	silent := false
	wanted := func() bool {
		silent = c.roomWide && len(u.newSilent()) > 0
		return !silent && gate(next)
	}
	held := func() runSent {
		switch {
		case silent:
			return runSent{held: whySilent}
		case !u.rt.client.Connected():
			return runSent{held: whyCube}
		}
		return runSent{held: whyBudget}
	}
	if !wanted() {
		return held()
	}
	snap := u.rt.client.Snapshot()
	before := map[cube.RFAddress]*cube.DeviceConfig{}
	stale, was := map[fieldRef]bool{}, map[fieldRef]any{}
	values := u.values()
	for _, refs := range c.refs {
		for _, ref := range refs {
			before[ref.rf] = snap.Config(ref.rf)
			if v, ok := u.rt.deviceShows(ref.rf, ref.field); ok {
				was[ref], stale[ref] = v, sameValue(v, values[ref])
			}
		}
	}
	// What the devices showed is kept with the rows: after a restart it is
	// what tells a value nobody changed.
	u.run.mu.Lock()
	for rf, f := range u.fields {
		if v, ok := was[fieldRef{rf, f.name}]; ok {
			f.was = v
		}
	}
	u.run.mu.Unlock()
	u.mark(c.refs, unitSending)
	u.count(c.refs, 1)
	if err := hooks.sending(); err != nil {
		u.mark(c.refs, unitWaiting)
		u.count(c.refs, -1)
		return runSent{held: whyStore}
	}
	withdraw, cancel := context.WithTimeout(ctx, next.held)
	defer cancel()
	res := u.rt.sendWrite(withdraw, engine.Command{Asked: u.run.starter(), Priority: engine.PriorityLow, Target: c.target, RoomID: u.room, Wakeup: true, Lines: c.lines, Wanted: wanted, Quiet: hooks.quiet})
	hooks.replied()

	if res.Sent == 0 {
		// Only a refusal of the Cube fails the rooms: a Cube that does not
		// answer is waited for.
		switch {
		case errors.Is(res.Err, engine.ErrDiscarded):
			u.mark(c.refs, unitFailed)
			u.why(c.refs, asFailure(res.Err).Code)
			return runSent{cost: wakeupCostPct}
		case errors.Is(res.Err, engine.ErrUnwanted), errors.Is(res.Err, context.Canceled):
			u.mark(c.refs, unitWaiting)
			u.count(c.refs, -1)
			return held()
		case errors.Is(res.Err, context.DeadlineExceeded) && withdraw.Err() != nil:
			u.mark(c.refs, unitWaiting)
			u.count(c.refs, -1)
			return runSent{held: whyQueue}
		}
		u.mark(c.refs, unitWaiting)
		sent := runSent{held: whyCube, unanswered: true}
		if !errors.Is(res.Err, cubelan.ErrNotConnected) {
			sent.cost = wakeupCostPct // the wakeup may have gone
		}
		return sent
	}

	// Each line's outcome: the replies follow the lines in order up to the
	// first failure; a line begun without a reply was cut off, whether the
	// Cube took it or not.
	lines := make([]string, len(c.lines))
	radiograms, cut := 0, false
	for i := range c.lines {
		switch {
		case i < len(res.Replies):
			lines[i] = unitSent
			if sr, err := cube.ParseSendResult(res.Replies[i].Data); err == nil && sr.Discarded {
				lines[i] = unitFailed
			}
		case i < res.Sent:
			lines[i], cut = unitUnknown, true
		default:
			lines[i] = unitWaiting
		}
		if i < res.Sent {
			radiograms++
		}
	}
	sent := runSent{cost: wakeupCostPct + radioCostPct*float64(radiograms), unanswered: cut}
	if res.Retried {
		sent.cost += radioCostPct
	}
	// A field of several lines is as far as its worst one, and partial
	// where one of them arrived, or may have, and not all were accepted.
	state := map[fieldRef]string{}
	arrived := map[fieldRef]bool{}
	count := map[fieldRef]int{}
	rank := map[string]int{unitSent: 1, unitWaiting: 2, unitUnknown: 3, unitFailed: 4}
	for i, refs := range c.refs {
		for _, ref := range refs {
			count[ref]++
			arrived[ref] = arrived[ref] || lines[i] == unitSent || lines[i] == unitUnknown
			if rank[lines[i]] > rank[state[ref]] {
				state[ref] = lines[i]
			}
		}
	}
	u.follow(after, c, lines, state, before)
	now := time.Now()
	u.run.mu.Lock()
	u.full, u.tight = time.Time{}, time.Time{}
	for rf, f := range u.fields {
		ref := fieldRef{rf, f.name}
		v, ok := state[ref]
		if !ok {
			continue
		}
		f.state, f.was = v, was[ref]
		if count[ref] > 1 && v != unitSent && arrived[ref] {
			f.partial = true
		}
		switch v {
		case unitFailed:
			f.why = asFailure(res.Err).Code
		case unitUnknown:
			f.cutAt, f.askedAt, f.unproven = now, time.Time{}, f.force
		case unitSent:
			f.sentAt, f.stale, f.askedAt, f.unproven = now, stale[ref], time.Time{}, false
		}
	}
	u.run.mu.Unlock()
	u.judge()
	return sent
}

// values are the new values of the unit's fields.
func (u *roomUnit) values() map[fieldRef]any {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	out := map[fieldRef]any{}
	for rf, f := range u.fields {
		out[fieldRef{rf, f.name}] = f.new
	}
	return out
}

// follow follows up and starts to confirm what the Cube accepted of c, as
// the API does for a write: the written thermostats' C lines are read
// again, their programmes pending, and each confirmed by its C line or, for
// the key lock and the display, its L entry.
func (u *roomUnit) follow(ctx context.Context, c runCommand, lines []string, state map[fieldRef]string, before map[cube.RFAddress]*cube.DeviceConfig) {
	rt := u.rt
	own := map[cube.RFAddress][]cube.Message{}
	states := map[cube.RFAddress]map[string]any{}
	configured := map[cube.RFAddress]bool{}
	days := map[cube.RFAddress][]cube.Weekday{}
	var order []cube.RFAddress
	values := map[fieldRef]any{}
	u.run.mu.Lock()
	for rf, f := range u.fields {
		values[fieldRef{rf, f.name}] = f.new
	}
	u.run.mu.Unlock()
	accepted := false
	for i, refs := range c.refs {
		if lines[i] != unitSent {
			continue
		}
		accepted = true
		for _, ref := range refs {
			configured[ref.rf] = configured[ref.rf] || ref.field != fieldLocked && ref.field != fieldDisplay
			// A day some part of which is missing is not on its way: the run
			// sends it again whole.
			if state[ref] != unitSent {
				continue
			}
			if !slices.Contains(order, ref.rf) {
				order = append(order, ref.rf)
			}
			if !slices.ContainsFunc(own[ref.rf], func(m cube.Message) bool { return m == c.lines[i] }) {
				own[ref.rf] = append(own[ref.rf], c.lines[i])
			}
			switch ref.field {
			case fieldLocked, fieldDisplay:
				if states[ref.rf] == nil {
					states[ref.rf] = map[string]any{}
				}
				states[ref.rf][ref.field] = values[ref]
			default:
				if d, ok := fieldDay(ref.field); ok && !slices.Contains(days[ref.rf], d) {
					days[ref.rf] = append(days[ref.rf], d)
				}
			}
		}
	}
	if !accepted {
		return
	}
	var read []cube.RFAddress
	for _, rf := range slices.Sorted(maps.Keys(configured)) {
		if configured[rf] {
			read = append(read, rf)
		}
	}
	rt.afterWrite(read...)
	noted := false
	for _, rf := range read {
		if len(days[rf]) == 0 {
			continue
		}
		if prog, _, ok := rt.programOf(rf); ok {
			for _, d := range days[rf] {
				prog[d] = values[fieldRef{rf, cfgProgram + d.String()}].(cube.DayProgram)
			}
			rt.programs.note(rf, prog)
			noted = true
		}
	}
	if noted {
		rt.follow.rouse() // to wake when they run out (nextLapse)
	}
	reading, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	for _, rf := range read {
		rt.writerOf(reading).Reread(reading, rf)
	}
	for _, rf := range order {
		rt.configConfirm(ctx, rf, own[rf], roomTarget(u.room), u.room, before[rf])
		for _, field := range slices.Sorted(maps.Keys(states[rf])) {
			what := writeLock
			if field == fieldDisplay {
				what = writeDisplay
			}
			rt.beginConfirm(&confirmWrite{what: what, target: "device:" + rf.String(), source: "api", command: commandOf(ctx),
				want: map[string]any{field: states[rf][field]}}, []cube.RFAddress{rf})
		}
	}
}

// mark gives the fields of refs a state.
func (u *roomUnit) mark(refs [][]fieldRef, state string) {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	for rf, f := range u.fields {
		for _, line := range refs {
			if slices.Contains(line, fieldRef{rf, f.name}) {
				f.state = state
			}
		}
	}
}

// count adds n to the attempts of the fields of refs.
func (u *roomUnit) count(refs [][]fieldRef, n int) {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	for rf, f := range u.fields {
		if slices.ContainsFunc(refs, func(line []fieldRef) bool { return slices.Contains(line, fieldRef{rf, f.name}) }) {
			f.attempts += n
		}
	}
}

// why gives the fields of refs a reason.
func (u *roomUnit) why(refs [][]fieldRef, why string) {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	for rf, f := range u.fields {
		for _, line := range refs {
			if slices.Contains(line, fieldRef{rf, f.name}) {
				f.why = why
			}
		}
	}
}

// fail marks the fields of want as failed.
func (u *roomUnit) fail(want map[cube.RFAddress]map[string]any, why string) {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	for rf, f := range u.fields {
		if _, ok := want[rf][f.name]; ok {
			f.state, f.why = unitFailed, why
		}
	}
}

// judge turns a field sent or unconfirmed into confirmed once its device
// shows it, into skipped once a later write replaced it, and one sent into
// unconfirmed once nothing brings it any more. A device that showed the new
// value before it was sent proves nothing until it is read again, late
// enough to have answered.
func (u *roomUnit) judge() {
	type open struct {
		rf cube.RFAddress
		f  *runField
	}
	var fields []open
	u.run.mu.Lock()
	for rf, f := range u.fields {
		if f.state == unitSent || f.state == unitUnconfirmed {
			fields = append(fields, open{rf, f})
		}
	}
	u.run.mu.Unlock()
	times := u.s.opts.run.withDefaults()
	if u.rt.client.Snapshot().Hello() == nil {
		return // a run held again after a restart, before the Cube is read
	}
	for _, o := range fields {
		u.run.mu.Lock()
		sentAt, stale, askedAt := o.f.sentAt, o.f.stale, o.f.askedAt
		was, partial := o.f.was, o.f.partial
		u.run.mu.Unlock()
		// What is on its way first: a write that was confirmed meanwhile has
		// its value in the line read after.
		coming, onWay := u.rt.valueOnWay(o.rf, o.f.name)
		fresh := !stale || u.rt.readSince(o.rf, o.f.name, sentAt.Add(times.answer))
		if !fresh && time.Since(sentAt) >= times.answer && askedAt.IsZero() {
			u.rt.askRead(o.rf, o.f.name)
			u.run.mu.Lock()
			o.f.askedAt = time.Now()
			u.run.mu.Unlock()
		}
		now, known := u.rt.deviceShows(o.rf, o.f.name)
		shown := known && sameValue(now, o.f.new)
		// Only proof of a later write: another value on its way, or one the
		// device showed neither before the send nor at the plan.
		replaced := coming != nil && !sameValue(coming, o.f.new) ||
			known && !shown && !partial && was != nil && !sameValue(now, o.f.old) && !sameValue(now, was) &&
				// A day the device shows the first half of is on its way.
				(!isLongDay(o.f.new) || judgeRestart(o.f.old, was, o.f.new, now, false) == cutChanged)
		u.run.mu.Lock()
		switch {
		case replaced:
			o.f.state, o.f.why = unitSkipped, skipChanged
		case shown && fresh:
			o.f.state, o.f.why = unitConfirmed, ""
		case o.f.state == unitSent && !onWay && (fresh || time.Since(sentAt) >= times.silent):
			o.f.state = unitUnconfirmed
		}
		u.run.mu.Unlock()
	}
}

// aggregate is the state of fields together, and why; waiting is the
// reason of those not sent yet.
func aggregate(fields []*runField, waiting string) (string, string) {
	n := map[string]int{}
	why, out := "", ""
	for _, f := range fields {
		n[f.state]++
		if f.state == unitUnsent && f.why == whyScope {
			out = whyScope
		}
		if f.state == unitSkipped && why != skipChanged {
			why = f.why
		}
	}
	all := func(state string) bool { return n[state] == len(fields) }
	switch {
	case n[unitSending] > 0:
		return unitSending, ""
	case n[unitWaiting] > 0:
		return unitWaiting, waiting
	case n[unitUnknown] > 0:
		return unitUnknown, ""
	case all(unitSkipped):
		return unitSkipped, why
	case all(unitUnsent):
		return unitUnsent, out
	case all(unitFailed):
		return unitFailed, fields[0].why
	case all(unitConfirmed):
		return unitConfirmed, ""
	case n[unitFailed]+n[unitSkipped]+n[unitUnsent] > 0:
		return unitPartial, cmp.Or(why, out)
	case n[unitUnconfirmed] > 0:
		return unitUnconfirmed, ""
	}
	return unitSent, ""
}

func (u *roomUnit) status() unitStatus {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	var all []*runField
	for _, f := range u.fields {
		all = append(all, f)
	}
	state, why := aggregate(all, u.waitWhy)
	return unitStatus{room: u.room, state: state, why: why}
}

// The room of GET /config/run.
type runRoomView struct {
	RoomID  uint8           `json:"room_id"`
	State   string          `json:"state"`
	Why     string          `json:"why,omitempty"`
	Devices []runDeviceView `json:"devices"`
}

type runDeviceView struct {
	RFAddress string          `json:"rf_address"`
	State     string          `json:"state"`
	Why       string          `json:"why,omitempty"`
	Changes   []runChangeView `json:"changes"`
}

type runChangeView struct {
	Field string `json:"field"`
	Old   any    `json:"old"`
	New   any    `json:"new"`
	State string `json:"state"`
}

func (u *roomUnit) view(hidden view.Hidden) (any, bool) {
	st := u.status()
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	v := runRoomView{RoomID: u.room, State: st.state, Why: st.why, Devices: []runDeviceView{}}
	for _, d := range u.devices {
		if hidden[d.rf] {
			continue
		}
		state, why := aggregate(d.fields, u.waitWhy)
		dv := runDeviceView{RFAddress: d.rf.String(), State: state, Why: why, Changes: []runChangeView{}}
		for _, f := range d.fields {
			dv.Changes = append(dv.Changes, runChangeView{Field: f.name, Old: f.old, New: f.new, State: f.state})
		}
		v.Devices = append(v.Devices, dv)
	}
	return v, len(v.Devices) > 0
}
