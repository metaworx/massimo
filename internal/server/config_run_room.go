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
	name       string
	old, new   any
	state, why string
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
}

func (s *Server) newRoomUnit(rt *runtime, run *configRun, p plannedRoom) *roomUnit {
	u := &roomUnit{s: s, rt: rt, run: run, room: p.id, silent: map[cube.RFAddress]bool{}}
	for _, rf := range view.Silent(rt.client.Snapshot(), p.id, nil) {
		u.silent[rf] = true
	}
	for _, d := range p.devices {
		rd := &runDevice{rf: d.rf}
		for _, f := range d.fields {
			rd.fields = append(rd.fields, &runField{name: f.name, old: f.old, new: f.new, state: unitWaiting})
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

func (u *roomUnit) any(state string) bool {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	for _, f := range u.fields {
		if f.state == state {
			return true
		}
	}
	return false
}

func (u *roomUnit) pending() bool    { return u.any(unitWaiting) }
func (u *roomUnit) confirming() bool { return u.any(unitSent) }

func (u *roomUnit) wait(why string) {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	u.waitWhy = why
}

func (u *roomUnit) stop() {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	for _, f := range u.fields {
		if f.state == unitWaiting {
			f.state = unitUnsent
		}
	}
}

// shownByDevice reports whether rf shows value as field's: its C line, for
// the key lock and the display mode its L entry.
func (rt *runtime) shownByDevice(rf cube.RFAddress, field string, value any) bool {
	snap := rt.client.Snapshot()
	if field == fieldLocked || field == fieldDisplay {
		st, ok := snap.State(rf)
		return ok && st.Valid && shows(st, field, value)
	}
	v, ok := configValue(snap.Config(rf), field)
	return ok && sameValue(v, value)
}

// todo are the fields still to be sent, as the Cube is now: their
// thermostats in the unit's order and their new values. With settle, a
// field that is not to be sent any more takes its state.
func (u *roomUnit) todo(settle bool) ([]cube.RFAddress, map[cube.RFAddress]map[string]any) {
	radiators, walls := roomThermostats(u.rt, u.room)
	here := append(radiators, walls...)
	var order []cube.RFAddress
	want := map[cube.RFAddress]map[string]any{}
	type verdict struct {
		f          *runField
		state, why string
	}
	var verdicts []verdict
	u.run.mu.Lock()
	var open []struct {
		rf cube.RFAddress
		f  *runField
	}
	for rf, f := range u.fields {
		if f.state == unitWaiting {
			open = append(open, struct {
				rf cube.RFAddress
				f  *runField
			}{rf, f})
		}
	}
	u.run.mu.Unlock()
	for _, o := range open {
		cur, holds := u.rt.currentValue(o.rf, o.f.name)
		switch {
		case !holds || !slices.Contains(here, o.rf):
			verdicts = append(verdicts, verdict{o.f, unitSkipped, skipGone})
		case sameValue(cur, o.f.new):
			state := unitSent // on its way by another write
			if u.rt.shownByDevice(o.rf, o.f.name, o.f.new) {
				state = unitConfirmed
			}
			verdicts = append(verdicts, verdict{o.f, state, ""})
		case cur != nil && o.f.old != nil && !sameValue(cur, o.f.old):
			verdicts = append(verdicts, verdict{o.f, unitSkipped, skipChanged})
		default:
			if want[o.rf] == nil {
				want[o.rf] = map[string]any{}
				order = append(order, o.rf)
			}
			want[o.rf][o.f.name] = o.f.new
		}
	}
	if settle {
		u.run.mu.Lock()
		for _, v := range verdicts {
			v.f.state, v.f.why = v.state, v.why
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
// silent after the run began, as after a restart of the Cube: up to the
// run's silent time, after which the room is sent to each thermostat.
func (u *roomUnit) waitsForSilent(now time.Time) bool {
	fell := u.newSilent()
	limit := u.s.opts.run.withDefaults().silent
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	switch {
	case len(fell) == 0:
		u.since = time.Time{}
		return false
	case u.since.IsZero():
		u.since = now
	}
	if now.Sub(u.since) < limit {
		return true
	}
	for _, rf := range fell {
		u.silent[rf] = true
	}
	u.since = time.Time{}
	return false
}

func (u *roomUnit) next(now time.Time) runNext {
	if u.waitsForSilent(now) {
		return runNext{silent: true}
	}
	order, want := u.todo(false)
	commands, err := u.s.roomCommands(u.rt, u.room, order, want)
	if err != nil || len(commands) == 0 {
		return runNext{} // nothing to send: send settles it
	}
	return runNext{cost: commands[0].cost(), slots: commands[0].slots}
}

func (u *roomUnit) send(ctx, after context.Context, gate func(float64, int) bool) runSent {
	order, want := u.todo(true)
	commands, err := u.s.roomCommands(u.rt, u.room, order, want)
	if err != nil {
		u.fail(want, asFailure(err).Code)
		return runSent{}
	}
	if len(commands) == 0 {
		u.fail(want, "") // a field no radiogram carries
		return runSent{}
	}
	c := commands[0]
	wanted := func() bool { return gate(c.cost(), c.slots) && len(u.newSilent()) == 0 }
	if !wanted() {
		return runSent{held: true}
	}
	snap := u.rt.client.Snapshot()
	before := map[cube.RFAddress]*cube.DeviceConfig{}
	for _, refs := range c.refs {
		for _, ref := range refs {
			before[ref.rf] = snap.Config(ref.rf)
		}
	}
	u.mark(c.refs, unitSending)
	held, cancel := context.WithTimeout(ctx, u.s.opts.run.withDefaults().held)
	defer cancel()
	res := u.rt.sendWrite(held, engine.Command{Priority: engine.PriorityLow, Target: c.target, RoomID: u.room, Wakeup: true, Lines: c.lines, Wanted: wanted})

	if res.Sent == 0 {
		if errors.Is(res.Err, engine.ErrUnwanted) || errors.Is(res.Err, context.Canceled) || errors.Is(res.Err, context.DeadlineExceeded) ||
			errors.Is(res.Err, cubelan.ErrNotConnected) || !u.rt.client.Connected() {
			u.mark(c.refs, unitWaiting)
			return runSent{held: true}
		}
		u.mark(c.refs, unitFailed)
		u.why(c.refs, asFailure(res.Err).Code)
		return runSent{}
	}

	// Each line's outcome: the replies follow the lines in order up to the
	// first failure; a line begun without a reply was cut off.
	lines := make([]string, len(c.lines))
	radiograms := 0
	for i := range c.lines {
		switch {
		case i < len(res.Replies):
			lines[i] = unitSent
			if sr, err := cube.ParseSendResult(res.Replies[i].Data); err == nil && sr.Discarded {
				lines[i] = unitFailed
			}
		case i < res.Sent && !errors.Is(res.Err, cubelan.ErrNotConnected):
			lines[i] = unitUnknown
		default:
			lines[i] = unitWaiting
		}
		if i < res.Sent {
			radiograms++
		}
	}
	cost := wakeupCostPct + radioCostPct*float64(radiograms)
	if res.Retried {
		cost += radioCostPct
	}
	u.follow(after, c, lines, before)
	// A field of several lines is as far as its worst one.
	state := map[fieldRef]string{}
	rank := map[string]int{unitSent: 1, unitWaiting: 2, unitUnknown: 3, unitFailed: 4}
	for i, refs := range c.refs {
		for _, ref := range refs {
			if rank[lines[i]] > rank[state[ref]] {
				state[ref] = lines[i]
			}
		}
	}
	u.run.mu.Lock()
	for rf, f := range u.fields {
		if v, ok := state[fieldRef{rf, f.name}]; ok {
			f.state = v
			if v == unitFailed {
				f.why = asFailure(res.Err).Code
			}
		}
	}
	u.run.mu.Unlock()
	u.judge()
	return runSent{cost: cost}
}

// follow follows up and starts to confirm what the Cube accepted of c, as
// the API does for a write: the written thermostats' C lines are read
// again, their programmes pending, and each confirmed by its C line or, for
// the key lock and the display, its L entry.
func (u *roomUnit) follow(ctx context.Context, c runCommand, lines []string, before map[cube.RFAddress]*cube.DeviceConfig) {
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
				configured[ref.rf] = true
				if d, ok := fieldDay(ref.field); ok && !slices.Contains(days[ref.rf], d) {
					days[ref.rf] = append(days[ref.rf], d)
				}
			}
		}
	}
	if !accepted {
		return
	}
	read := slices.DeleteFunc(slices.Clone(order), func(rf cube.RFAddress) bool { return !configured[rf] })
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

// judge turns a field sent, unconfirmed or cut off into confirmed once its
// device shows it, and one sent into unconfirmed once nothing brings it any
// more.
func (u *roomUnit) judge() {
	type open struct {
		rf cube.RFAddress
		f  *runField
	}
	var fields []open
	u.run.mu.Lock()
	for rf, f := range u.fields {
		if f.state == unitSent || f.state == unitUnconfirmed || f.state == unitUnknown {
			fields = append(fields, open{rf, f})
		}
	}
	u.run.mu.Unlock()
	for _, o := range fields {
		// What is pending first: a write that was confirmed meanwhile has
		// its value in the line read after.
		pending, _, _ := u.rt.onWay(o.rf)
		shown := u.rt.shownByDevice(o.rf, o.f.name, o.f.new)
		u.run.mu.Lock()
		switch {
		case shown:
			o.f.state, o.f.why = unitConfirmed, ""
		case o.f.state == unitSent && !slices.ContainsFunc(pending, func(p string) bool { return p == o.f.name || p == o.f.name+".2" }):
			o.f.state = unitUnconfirmed
		}
		u.run.mu.Unlock()
	}
}

// aggregate is the state of fields together, and why; waiting is the
// reason of those not sent yet.
func aggregate(fields []*runField, waiting string) (string, string) {
	n := map[string]int{}
	why := ""
	for _, f := range fields {
		n[f.state]++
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
		return unitUnsent, ""
	case all(unitFailed):
		return unitFailed, fields[0].why
	case all(unitConfirmed):
		return unitConfirmed, ""
	case n[unitFailed]+n[unitSkipped]+n[unitUnsent] > 0:
		return unitPartial, why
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
