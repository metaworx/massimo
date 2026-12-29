// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Who asked for what (AP SetpointHistory v1.2, Block 3): as each radio
// line is sent, a record of what it asks of each device it may change,
// and who asked, so that a setpoint change of the Cube's state can be
// said to be a user's, a LAN proxy client's or the server's own
// (setby.go). The record is in memory and bounded: a change asked for
// before a restart has no source. A wrong source is worse than none, so
// a request claims only a change to a value it asked, once per value:
// every value a device shows is spent for each request that asked it,
// the source's or not.

import (
	"context"
	"slices"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/roomorder"
)

const (
	// askedPerDevice is how many requests are kept for a device at the
	// most, the newest.
	askedPerDevice = 8
)

// The sources of a setpoint change (the log's set_by): those of a
// request, and those of what nobody sent (setby.go).
const (
	setByUser    = "user"
	setByProxy   = "proxy"
	setByServer  = "server"
	setByEnd     = "end"
	setByWindow  = "window"
	setByProgram = "program"
	setByLinked  = "linked"
	setByDevice  = "device"
	setByUnseen  = "unseen"
)

// How a change was asked for, where not by a setpoint (the summary's via).
const (
	viaRestore   = "restore"
	viaPlacement = "placement"
	viaLink      = "link"
	viaProgramme = "programme"
	viaPreset    = "preset"
)

// askedBy says who or what asked for a command (engine.Command.Asked):
// the source, a user's rows in the store, a proxy client's address, how
// it was asked and the command's row. A line that says none is the
// server's own. partner is a linked change's other device, which no
// request has (setby.go).
type askedBy struct {
	by                 string
	userID, realUserID int64
	remote             string
	via                string
	partner            string
	commandID          int64
}

// askedOf is who asks in a request's context: its user, where the server
// knows users. nil, the server's own, outside a request.
func askedOf(ctx context.Context) any {
	a, _ := ctx.Value(auditKey).(*auditInfo)
	if a == nil {
		return nil
	}
	k := &askedBy{by: setByUser, commandID: a.commandID}
	if a.p.named() {
		k.userID, k.realUserID = a.p.user.ID, a.p.realUserID()
	}
	return k
}

// askedVia is asked, marked as asked by way of via; nil stays nil.
func askedVia(asked any, via string) any {
	k, ok := asked.(*askedBy)
	if !ok {
		return nil
	}
	c := *k
	c.via = via
	return &c
}

// The kinds of ask, in the order they are tried for a change: a
// setpoint's, a link's and a configuration write's, which moves a
// setpoint only as a consequence.
const (
	askSet = iota
	askLink
	askValues
)

// ask is what one line asks of one device.
type ask struct {
	askedBy
	at   time.Time
	kind int
	// A setpoint's: the mode; the temperature, for auto without one the
	// week programme's at the send, nil where that is not known; a
	// holiday's end.
	mode  *cube.Mode
	temp  *float64
	until *cube.Until
	// A configuration write's: the setpoint may move to one of these, the
	// new preset or programme values; in auto alone where auto is set.
	values []float64
	auto   bool
	// shown are the fields the device has shown, or showed before the
	// send: a later change of them is not this request's.
	shown map[string]bool
	// claimed says that the ask was the source of a change already.
	claimed bool
}

// The fields of a state that make a setpoint change.
var askedFields = []string{fieldMode, fieldSetpoint, fieldUntil}

// asks reports whether a asks for field.
func (a *ask) asks(field string) bool {
	switch field {
	case fieldMode:
		return a.mode != nil
	case fieldSetpoint:
		return a.temp != nil || len(a.values) > 0
	case fieldUntil:
		return a.until != nil
	}
	return false
}

// askedState is a device's state as an ask is held against it.
type askedState struct {
	mode     cube.Mode
	setpoint *float64
	until    *cube.Until
}

// matches reports whether st shows field as a asks it.
func (a *ask) matches(field string, st askedState) bool {
	if !a.asks(field) {
		return false
	}
	switch field {
	case fieldMode:
		return st.mode == *a.mode
	case fieldSetpoint:
		switch {
		case st.setpoint == nil:
			return false
		case a.temp != nil:
			return *st.setpoint == *a.temp
		}
		return (!a.auto || st.mode == cube.ModeAuto) && slices.Contains(a.values, *st.setpoint)
	default:
		return st.until != nil && *st.until == *a.until
	}
}

// fits reports whether every field of changed is one a asked for, shows
// as asked and has not been shown before.
func (a *ask) fits(changed []string, st askedState) bool {
	for _, f := range changed {
		if a.shown[f] || !a.matches(f, st) {
			return false
		}
	}
	return len(changed) > 0
}

// show marks what st shows of a, and reports whether that is all of it.
// A field an older ask of older still wants another value of is not
// marked: the device is on its way there, and back.
func (a *ask) show(st askedState, older []*ask) (all bool) {
	all = true
	for _, f := range askedFields {
		if !a.asks(f) || a.shown[f] {
			continue
		}
		if !a.matches(f, st) || slices.ContainsFunc(older, func(b *ask) bool {
			return b.asks(f) && !b.shown[f] && !b.matches(f, st)
		}) {
			all = false
			continue
		}
		if a.shown == nil {
			a.shown = map[string]bool{}
		}
		a.shown[f] = true
	}
	return all
}

// askedRecord is a Cube's record of the asks, by device, the older
// first, under its own mutex, which is held around nothing else.
type askedRecord struct {
	mu sync.Mutex
	by map[cube.RFAddress][]*ask
	// now is the clock the asks age by.
	now func() time.Time
}

func (r *askedRecord) clock() time.Time {
	if r.now == nil {
		return time.Now()
	}
	return r.now()
}

// liveLocked drops rf's asks past their time and returns the rest.
func (r *askedRecord) liveLocked(rf cube.RFAddress) []*ask {
	now := r.clock()
	live := slices.DeleteFunc(r.by[rf], func(a *ask) bool { return now.Sub(a.at) > askedKept })
	r.keepLocked(rf, live)
	return live
}

func (r *askedRecord) keepLocked(rf cube.RFAddress, asks []*ask) {
	if len(asks) == 0 {
		delete(r.by, rf)
		return
	}
	if r.by == nil {
		r.by = map[cube.RFAddress][]*ask{}
	}
	r.by[rf] = asks
}

// add keeps a, unless the device shows all it asks already by st, its
// state at the send where known: it can show no change for it then.
func (r *askedRecord) add(rf cube.RFAddress, a *ask, st *askedState) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	a.at = r.clock()
	live := r.liveLocked(rf)
	if st != nil && a.show(*st, live) {
		return false
	}
	asks := append(live, a)
	if n := len(asks) - askedPerDevice; n > 0 {
		asks = slices.Delete(asks, 0, n)
	}
	r.keepLocked(rf, asks)
	return true
}

// forgetAll drops the record: its rows' ids are of a store that is not
// the server's any more.
func (r *askedRecord) forgetAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.by = nil
}

// takeBack removes an ask of a line the Cube discarded.
func (r *askedRecord) takeBack(rf cube.RFAddress, a *ask) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.keepLocked(rf, slices.DeleteFunc(r.by[rf], func(b *ask) bool { return a == b }))
}

func (r *askedRecord) forget(rf cube.RFAddress) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.by, rf)
}

// claim says who asked for the change of rf's fields changed, after
// which it shows st. A change without a setpoint completes one an ask
// has claimed before (a mode is reported later than its setpoint), and
// keeps that source; else the newest ask that fits takes it, a
// setpoint's before a link's before a configuration write's. The asks
// older than the one that takes it can claim nothing any more. What st
// shows is then spent for every ask, and an ask is over once all it
// asked is shown, or the setpoint goes elsewhere after it showed it or
// claimed a change. The same value asked again after another one, all
// before the device answers, gives the first report to the newest
// request, and the ones between lose their source.
func (r *askedRecord) claim(rf cube.RFAddress, changed []string, st askedState) (askedBy, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	asks := r.liveLocked(rf)
	setpoint := slices.Contains(changed, fieldSetpoint)
	var got *ask
	if !setpoint {
		if i := slices.IndexFunc(asks, func(a *ask) bool { return a.claimed && a.fits(changed, st) }); i >= 0 {
			got = asks[i]
		}
	}
	for kind := askSet; kind <= askValues && got == nil; kind++ {
		for i := len(asks) - 1; i >= 0 && got == nil; i-- {
			if asks[i].kind == kind && asks[i].fits(changed, st) {
				got = asks[i]
			}
		}
	}
	if setpoint {
		asks = slices.DeleteFunc(asks, func(a *ask) bool {
			return a != got && (a.claimed && !a.fits(changed, st) || a.shown[fieldSetpoint] && !a.matches(fieldSetpoint, st))
		})
	}
	var who askedBy
	if got != nil {
		got.claimed = true
		who = got.askedBy
		i := slices.Index(asks, got)
		older := slices.DeleteFunc(slices.Clone(asks[:i]), func(a *ask) bool { return a.askedBy != who })
		asks = append(older, asks[i:]...)
	}
	// Every ask, so that none claims later what is shown now.
	r.spendLocked(rf, asks, st)
	return who, got != nil
}

// seen spends what st shows of rf's asks without claiming: a state that
// comes back after a time without one and changes no setpoint is nobody's
// change, and yet the device shows it.
func (r *askedRecord) seen(rf cube.RFAddress, st askedState) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.spendLocked(rf, r.liveLocked(rf), st)
}

// spendLocked keeps those of asks that st does not show all of.
func (r *askedRecord) spendLocked(rf cube.RFAddress, asks []*ask, st askedState) {
	kept := asks[:0]
	for _, a := range asks {
		if !a.show(st, kept) {
			kept = append(kept, a)
		}
	}
	r.keepLocked(rf, kept)
}

// stateNow is the state of rf as the Cube holds it, for an ask; false
// where it holds no current one.
func (rt *runtime) stateNow(rf cube.RFAddress) (askedState, bool) {
	snap := rt.client.Snapshot()
	st, ok := snap.State(rf)
	if !ok || !st.Valid {
		return askedState{}, false
	}
	return askedState{mode: st.Mode, setpoint: st.Setpoint, until: st.Until}, true
}

// onRadio records what a radio line asks, before it is sent
// (engine.Options.OnRadio), and takes it back where the line was not
// written (cubelan.Unsent) or the Cube discards it; a line sent and not
// answered may have reached its devices, and stays.
// It runs in the queue: it reads the snapshot and takes the record's
// mutex alone.
func (rt *runtime) onRadio(cmd engine.Command, l cube.Message) func(*cube.SendResult, error) {
	rc, err := cube.ParseRadioCommand(l.Data)
	if l.Type != 's' || err != nil {
		return nil
	}
	who := askedBy{by: setByServer}
	if k, ok := cmd.Asked.(*askedBy); ok {
		who = *k
	}
	type added struct {
		rf cube.RFAddress
		a  *ask
	}
	var all []added
	for _, rf := range rt.askedDevices(rc) {
		for _, a := range rt.asksOf(rc, rf, who) {
			var now *askedState
			if st, ok := rt.stateNow(rf); ok {
				now = &st
			}
			if rt.asked.add(rf, a, now) {
				all = append(all, added{rf, a})
			}
		}
	}
	if len(all) == 0 {
		return nil
	}
	return func(r *cube.SendResult, err error) {
		if cubelan.Unsent(err) || err == nil && r != nil && r.Discarded {
			for _, x := range all {
				rt.asked.takeBack(x.rf, x.a)
			}
		}
	}
}

// askedDevices are the RTs and WTs a line may change the setpoint of.
// A setpoint reaches the device it names and, linked devices passing it
// on, the RTs and WTs of its room; a configuration write and a link the
// device it names, or with the room flag its room's.
func (rt *runtime) askedDevices(rc cube.RadioCommand) []cube.RFAddress {
	snap := rt.client.Snapshot()
	room := uint8(0)
	switch {
	case rc.Target.Room:
		room = rc.Target.RoomID
	case rc.Command == cube.RFSetTemperature:
		if c := snap.Config(rc.Target.RFAddress); c != nil {
			room = c.RoomID
		}
	}
	var out []cube.RFAddress
	thermostat := func(rf cube.RFAddress) {
		if c := snap.Config(rf); c != nil && c.Type.IsThermostat() && !slices.Contains(out, rf) {
			out = append(out, rf)
		}
	}
	thermostat(rc.Target.RFAddress)
	if room != 0 {
		for _, rf := range snap.Devices() {
			if c := snap.Config(rf); c != nil && c.RoomID == room {
				thermostat(rf)
			}
		}
	}
	return out
}

// asksOf is what the line rc asks of rf, by who; none where it asks
// nothing of a setpoint.
func (rt *runtime) asksOf(rc cube.RadioCommand, rf cube.RFAddress, who askedBy) []*ask {
	snap := rt.client.Snapshot()
	switch rc.Command {
	case cube.RFSetTemperature:
		st, err := rc.SetTemperature()
		if err != nil {
			return nil
		}
		a := &ask{askedBy: who, mode: &st.Mode}
		switch {
		case st.Mode == cube.ModeBoost: // the devices keep their setpoint
		case st.Mode == cube.ModeAuto && st.Setpoint == 0:
			// The programme's temperature now: after a switch point it
			// is the programme's change, not this request's.
			if now, ok := snap.CubeClock(time.Now()); ok {
				if temp, ok := programTemp(snap, rf, now); ok {
					a.temp = &temp
				}
			}
		default:
			a.temp = &st.Setpoint
		}
		if st.Mode == cube.ModeVacation {
			a.until = &st.Until
		}
		return []*ask{a}
	case cube.RFAddLinkPartner:
		// A member may take its partner's state: what the partner shows at
		// the send.
		if len(rc.Payload) < 3 {
			return nil
		}
		partner := cube.RFAddressFromBytes(rc.Payload[:3])
		c := snap.Config(partner)
		st, ok := rt.stateNow(partner)
		if partner == rf || c == nil || !c.Type.IsThermostat() || !ok {
			return nil
		}
		who.via = cmpVia(who.via, viaLink)
		a := &ask{askedBy: who, kind: askLink, mode: &st.mode, temp: st.setpoint}
		if st.mode == cube.ModeVacation {
			a.until = st.until
		}
		return []*ask{a}
	case cube.RFSetTemperatures:
		t, err := rc.Temperatures()
		c := snap.Config(rf)
		if err != nil || c == nil {
			return nil
		}
		var comfort, eco float64
		switch {
		case c.Thermostat != nil:
			comfort, eco = c.Thermostat.ComfortTemp, c.Thermostat.EcoTemp
		case c.Wall != nil:
			comfort, eco = c.Wall.ComfortTemp, c.Wall.EcoTemp
		default:
			return nil
		}
		// The new value of a preset the device stands at, which the write
		// changes: it carries the others too.
		st, ok := rt.stateNow(rf)
		if !ok || st.setpoint == nil {
			return nil
		}
		var values []float64
		if *st.setpoint == comfort && t.Comfort != comfort {
			values = append(values, t.Comfort)
		}
		if *st.setpoint == eco && t.Eco != eco {
			values = append(values, t.Eco)
		}
		if len(values) == 0 {
			return nil
		}
		who.via = cmpVia(who.via, viaPreset)
		return []*ask{{askedBy: who, kind: askValues, values: values}}
	case cube.RFSetWeekProgram:
		temp, ok := rt.newProgramTemp(rc, rf)
		if !ok {
			return nil
		}
		who.via = cmpVia(who.via, viaProgramme)
		return []*ask{{askedBy: who, kind: askValues, values: []float64{temp}, auto: true}}
	}
	return nil
}

// cmpVia is via, or else other.
func cmpVia(via, other string) string {
	if via != "" {
		return via
	}
	return other
}

// newProgramTemp is the temperature the day programme of rc gives rf now,
// where it is another than the programme of rf's C line gives and rf
// stands at that one's; false for another day's, and for a part that
// does not reach the time.
func (rt *runtime) newProgramTemp(rc cube.RadioCommand, rf cube.RFAddress) (float64, bool) {
	part, err := rc.DayProgram()
	snap := rt.client.Snapshot()
	w := roomorder.Program(snap.Config(rf))
	now, ok := snap.CubeClock(time.Now())
	// The devices' week starts on Saturday (roomorder.ProgramDay).
	if err != nil || w == nil || !ok || int(part.Day) != (int(now.Weekday())+1)%7 || len(part.Points) == 0 {
		return 0, false
	}
	day := w[part.Day]
	end := part.From + len(part.Points)
	if part.From > len(day) || !part.Last && now.Hour()*60+now.Minute() >= part.Points[len(part.Points)-1].Until {
		return 0, false
	}
	next := append(slices.Clone(day[:part.From]), part.Points...)
	if !part.Last && end < len(day) {
		next = append(next, day[end:]...)
	}
	written := *w
	written[part.Day] = next
	was, ok1 := roomorder.ProgramTemp(w, now)
	is, ok2 := roomorder.ProgramTemp(&written, now)
	st, ok := rt.stateNow(rf)
	return is, ok1 && ok2 && is != was && ok && st.setpoint != nil && *st.setpoint == was
}
