// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Who or what changed a setpoint (AP SetpointHistory v1.4, Blocks 3, 4
// and 8): the source of an RT's or WT's state event whose mode, setpoint or
// holiday end differs from the last known one, decided by the pump when
// it sees the change, and stored with the row (set_by). In this order:
//
//  1. a request the record holds (asked.go): "user", "proxy" or "server";
//  2. "unseen", for a difference in a device's first valid state after a
//     time it was not watched;
//  3. "end", a boost or a holiday that ran out;
//  4. "unseen" again, for the mode's row that completes an unseen
//     change's;
//  5. "window", a contact of the room opened or closed just before;
//  6. "program", a switch point of the device's week programme, and in
//     auto midnight, where a temporary temperature ends;
//  7. "linked", the work of another RT's or WT's week programme in the
//     room: the setpoint follows that device's, or is set back by it;
//  8. "device": none of these, so by elimination someone or something at
//     the device.
//
// Every setpoint change of an RT or WT therefore has a source. 3 to 8
// name nobody: no user, no address and no command. 7 names the other
// device (the summary's partner).

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/devclock"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/roomorder"
	"go.metaworx.ch/massimo/internal/view"
)

// The rules' times, measured at real devices where they say so
// (docs/cube-protocol.md, "How devices report"; AP SetpointHistory,
// Block 1).
const (
	// askedKept is how long a request is kept after its send (asked.go).
	// It is defaultConfirmWithin; a sent setpoint mostly showed within
	// seconds.
	askedKept = 5 * time.Minute
	// switchWithin is how far from a switch point of its week programme a
	// setpoint change still counts as the programme's. The devices of a
	// room switched up to 3 minutes apart.
	switchWithin = roomorder.Grace
	// contactWithin is how long after a contact opened or closed a
	// setpoint change still counts as the window's. Not measured.
	contactWithin = 5 * time.Minute
	// linkedWithin is how long after a week programme's switch another
	// device's change to the same setpoint, or the switching device's
	// change back, still counts as the programme's passed on. Measured at a
	// real Cube: the other device showed it up to 3 minutes after.
	linkedWithin = 5 * time.Minute
	// unseenSecondRowWithin is how long after a device's unseen change a
	// row of its mode alone still completes it. A Cube that restarted
	// shows a WT in manual as auto first, and its mode 140 to 290 s later:
	// nobody touched it. The other sources need no such rule: a mode's row
	// that nothing else explains reads "device", which is right after a
	// window's or a programme's, neither of which changes the mode.
	unseenSecondRowWithin = 6 * time.Minute
)

// knownRetry is how soon a failed read of the last known states is tried
// again without a new connection.
const knownRetry = time.Minute

// lastKnown is what is known of an RT or WT from its last valid state.
// It is the pump's alone, and dropped with the device. A restore of the
// server's store leaves it: it is what the server itself saw.
type lastKnown struct {
	// state holds the last valid mode, setpoint and holiday end.
	state view.State
	// gap says that the next valid state is the first after a time the
	// server did not watch the device: its disconnect, the server's
	// start, a time without a valid state, or one hidden.
	gap bool
	// unseenAt is when an unseen change's row came, for the row of the
	// mode alone that completes it; zero where none came, or a row changed
	// the mode since. A setpoint's row in between and another gap leave it.
	// A request's needs none: the record keeps it (asked.go).
	unseenAt time.Time
	// switched is the switch point of the week programme, in the device's
	// time, whose temperature a change arrived at already: it explains no
	// other, so that a turn back to it by hand is not the programme's.
	switched time.Time
	// beforeWindow is the setpoint from before the window that is open,
	// nil for none, or where the opening was not seen.
	beforeWindow *float64
	// by, at and left are the last setpoint change's source, its time by
	// the server's clock, and the setpoint it left, nil where not known.
	by   string
	at   time.Time
	left *float64
	// switchedAt is when the week programme's switch that this change is
	// the work of was seen: its own, or for a device that follows another
	// one that one's; zero for every other change, a set-back one too.
	switchedAt time.Time
	// point is the switch point of the device's own programme that this
	// change arrived at, in its time; zero where there is none, or it was
	// still ahead (switched).
	point time.Time
	// room is the room that by to since are of.
	room uint8
	// since is from when on the server has watched the device hold its
	// setpoint: its last change, its first sight or the end of a gap.
	since time.Time
}

// changed keeps a setpoint change from left, made by by at at; switchedAt
// as in lastKnown.
func (k *lastKnown) changed(by string, at time.Time, left *float64, switchedAt time.Time) {
	k.by, k.at, k.left, k.since, k.switchedAt, k.point = by, at, left, at, switchedAt, time.Time{}
}

// placed forgets the last setpoint change of a device that is in another
// room now: it says nothing of that room's devices.
func (k *lastKnown) placed(room uint8, at time.Time) {
	if k.room != room {
		k.changed("", time.Time{}, nil, time.Time{})
		k.room, k.since = room, at
	}
}

// settingOf is the part of st that a setpoint change is about.
func settingOf(st *view.State) view.State {
	return view.State{Mode: st.Mode, Setpoint: st.Setpoint, Until: st.Until}
}

// readKnown fills rt.known from the store's log, once per Cube: each
// RT's and WT's newest stored state with a valid value, one indexed read
// per device (store.LastStates), each the first of a gap. A device known
// already keeps what it has. A Cube without a row in the store yet has
// its row looked up by the greeting's serial number. Where there is none,
// or the read fails, it is tried again at a connection, or knownRetry
// later. A device without a stored state has nothing its first state
// could differ from.
func (s *Server) readKnown(ctx context.Context, rt *runtime) {
	if rt.knownRead || rt.store == nil || !rt.knownTried.IsZero() && s.now().Sub(rt.knownTried) < knownRetry {
		return
	}
	rt.knownTried = s.now()
	snap := rt.client.Snapshot()
	id := rt.storeID.Load()
	if id == 0 {
		// The runtime learns its row at the connection (learnStoreID), after
		// the greeting's states.
		h := snap.Hello()
		if h == nil {
			return
		}
		row, ok, err := rt.store.Cube(ctx, h.Serial)
		if err != nil || !ok {
			return
		}
		id = row.ID
	}
	serials := map[string]cube.RFAddress{}
	for _, rf := range snap.Devices() {
		if c := snap.Config(rf); c != nil && c.Type.IsThermostat() && snap.Serial(rf) != "" {
			serials[snap.Serial(rf)] = rf
		}
	}
	rows, err := rt.store.LastStates(ctx, id, slices.Sorted(maps.Keys(serials)))
	if err != nil {
		s.log.Warn("last states not read from the log", "cube", rt.cubeSerial(), "error", err)
		return
	}
	rt.knownRead = true
	for serial, data := range rows {
		var row struct {
			State view.Device `json:"state"`
		}
		rf := serials[serial]
		if rt.known[rf] != nil || json.Unmarshal(data, &row) != nil || row.State.State == nil {
			continue
		}
		rt.knownAs(rf, &lastKnown{state: settingOf(row.State.State), gap: true})
	}
}

func (rt *runtime) knownAs(rf cube.RFAddress, k *lastKnown) {
	if rt.known == nil {
		rt.known = map[cube.RFAddress]*lastKnown{}
	}
	rt.known[rf] = k
}

// unwatched begins a gap for every device: the Cube is disconnected, or
// restarts because a user asked for it, which reports no disconnect. A
// held connection's state lines come before its EventConnected, so they
// are each a first one.
func (rt *runtime) unwatched(at time.Time) {
	if !rt.lost {
		rt.lost, rt.lostAt = true, at
	}
	for _, k := range rt.known {
		k.gap = true
	}
}

func (rt *runtime) unwatchedDevice(rf cube.RFAddress) {
	if k := rt.known[rf]; k != nil {
		k.gap = true
	}
}

// watched ends, at a connection, the gap of the devices the Cube holds
// the last known mode, setpoint and holiday end for: their first valid
// state after it has been seen, those that did not change having sent no
// event. at is the server's time. One that differs was not handled, a
// hidden device's, and stays unseen. After a gap longer than
// contactWithin, when a contact that shows another state changed is not
// known, so no change from before the connection is a recent one
// (windows); after a shorter one every change is within its own length of
// its time, one seen before it too. A routine reconnect (the refresh)
// reports no disconnect and is no gap.
func (rt *runtime) watched(at time.Time) {
	if rt.lost && at.Sub(rt.lostAt) > contactWithin {
		// The contacts' times are the snapshot's, by this host's clock.
		rt.blind = time.Now()
	}
	rt.lost = false
	snap := rt.client.Snapshot()
	for rf, k := range rt.known {
		if st, ok := snap.State(rf); ok && st.Valid {
			now := settingOf(view.StateOf(st))
			if len(view.Changes(&k.state, &now)) == 0 {
				if k.gap {
					k.since = at
				}
				k.gap = false
				if c := snap.Config(rf); c != nil {
					k.placed(c.RoomID, at)
				}
			}
		}
	}
}

// setpointSource is who or what made the setpoint change that the state
// event ev of e shows; false where ev shows none. It makes ev's changes
// of the mode, the setpoint and the holiday's end those from the last
// known state, and keeps ev's state as that.
func (s *Server) setpointSource(ctx context.Context, rt *runtime, e cubelan.Event, ev *event) (askedBy, bool) {
	dv, ok := ev.State.(view.Device)
	if !ok || e.Kind != cubelan.EventState {
		return askedBy{}, false
	}
	snap := rt.client.Snapshot()
	c := snap.Config(e.Device)
	if c == nil || !c.Type.IsThermostat() {
		return askedBy{}, false
	}
	s.readKnown(ctx, rt)
	if dv.State == nil {
		rt.unwatchedDevice(e.Device)
		return askedBy{}, false
	}
	now := settingOf(dv.State)
	k := rt.known[e.Device]
	if k == nil {
		// Nothing to differ from: a new device, or none in the log.
		rt.knownAs(e.Device, &lastKnown{state: now, since: s.now(), room: c.RoomID})
		return askedBy{}, false
	}
	before, gap := k.state, k.gap
	k.state, k.gap = now, false
	if gap {
		k.since = s.now()
	}
	k.placed(c.RoomID, s.now())
	rebase(ev, before, now)
	// The values that changed and are there now: an end that left with the
	// holiday's mode asks nothing.
	var changed []string
	for _, f := range askedFields {
		if c, ok := ev.Changes[f]; ok && c.To != nil {
			changed = append(changed, f)
		}
	}
	st := askedState{mode: now.Mode, setpoint: now.Setpoint, until: now.Until}
	open, recent := rt.windows(snap, e.Device, c.RoomID, time.Now())
	if !open && !recent {
		k.beforeWindow = nil
	}
	if len(changed) == 0 {
		if _, back := ev.Changes["reported"]; back {
			rt.asked.seen(e.Device, st)
		}
		return askedBy{}, false
	}
	setpoint := slices.Contains(changed, fieldSetpoint)
	mode := slices.Contains(changed, fieldMode)
	unseenAt := k.unseenAt
	if mode {
		k.unseenAt = time.Time{}
	}
	// The switch point a setpoint arrives at is used by this change,
	// whatever its source: a turn back to its temperature later is not the
	// programme's.
	var point time.Time
	var switching bool
	if setpoint && autoRules(snap, e.Device, now) {
		if point, switching = s.switched(rt, snap, e.Device, c, now.Mode, *now.Setpoint, k.switched); switching {
			if !point.IsZero() {
				k.switched = point
			}
		}
	}
	if who, ok := rt.asked.claim(e.Device, changed, st); ok {
		if setpoint {
			k.changed(who.by, s.now(), before.Setpoint, time.Time{})
		}
		return who, true
	}
	var by, partner string
	var switchedAt time.Time
	switch {
	case gap:
		// When it happened is not known, so what the time would say of it
		// is not either.
		by = setByUnseen
	case rt.ended(snap, e.Device, changed, before, now):
		by = setByEnd
	case mode && len(changed) == 1 && now.Mode != cube.ModeBoost && !unseenAt.IsZero() && s.now().Sub(unseenAt) <= unseenSecondRowWithin:
		return askedBy{by: setByUnseen}, true
	case setpoint && !mode && recent && windowMoved(c, k, before, now, open, rt.programNow(snap, e.Device)):
		by = setByWindow
	case !mode && switching:
		by, switchedAt = setByProgram, s.now()
	default:
		// What is left while the server watched: a turn of the wheel or a
		// press at this device or a linked one, a window an RT saw by
		// itself, without a contact, which nothing here tells apart, or
		// something the rules missed.
		by = setByDevice
		if setpoint && !mode {
			if other, at, ok := s.linkedTo(rt, snap, e.Device, k, *now.Setpoint); ok {
				by, partner, switchedAt = setByLinked, other.String(), at
			}
		}
	}
	if by == setByUnseen {
		k.unseenAt = s.now()
	}
	if setpoint {
		k.changed(by, s.now(), before.Setpoint, switchedAt)
		if by == setByProgram {
			k.point = point
		}
	}
	return askedBy{by: by, partner: partner}, true
}

// linkedTo is the RT or WT of rf's room whose week programme rf's change
// to the setpoint to is the work of, the WT first where more than one
// is, with the time of the switch that rf follows (lastKnown.switchedAt),
// and whether there is one; k is what is known of rf, from before the
// change. Both are in auto, and the other is watched and holds to:
//
//   - rf follows it: it came to to by its own programme, or by following
//     another one's, whose switch is at most linkedWithin ago, nobody
//     turned rf away since, and rf's own programme did not switch to to
//     about now: that switch is used (lastKnown.switched), so that the
//     change is a hand's turn back to it;
//   - rf is set back: rf's own programme switched it away from to at most
//     linkedWithin ago, the other held to all the time, and its own
//     programme says to, at that switch point too. One that holds to only because it has not
//     switched yet does not count: the devices of a room with one
//     programme switch minutes apart, and a hand turns one back.
//
// Where both rows come from one reading, rf's may be handled first: a
// device that the snapshot shows at to by its own programme counts too.
//
// Two devices are linked only where the C line and the metadata name
// k.room for both of them. The C line names the old room after a move
// until it is read again, and the two can stay different. The log files
// the row under the metadata's room, so the other could be a device of
// another room. No source is better than a wrong one.
func (s *Server) linkedTo(rt *runtime, snap *cubelan.Snapshot, rf cube.RFAddress, k *lastKnown, to float64) (cube.RFAddress, time.Time, bool) {
	md := snap.Metadata()
	if k.room == 0 || !autoRules(snap, rf, k.state) || !listedIn(md, rf, k.room) {
		return 0, time.Time{}, false
	}
	now := s.now()
	back := k.by == setByProgram && now.Sub(k.at) <= linkedWithin && k.left != nil && *k.left == to
	_, own := s.switched(rt, snap, rf, snap.Config(rf), k.state.Mode, to, time.Time{})
	hidden := rt.hidden()
	var first cube.RFAddress
	var firstAt time.Time
	var found bool
	for _, other := range snap.Devices() {
		c, o := snap.Config(other), rt.known[other]
		if other == rf || c == nil || !c.Type.IsThermostat() || c.RoomID != k.room || o == nil || o.gap || hidden[other] {
			continue
		}
		st, ok := snap.State(other)
		if !ok || !st.Valid || st.Setpoint == nil || *st.Setpoint != to || !autoRules(snap, other, settingOf(view.StateOf(st))) || !listedIn(md, other, k.room) {
			continue
		}
		var at time.Time
		var fits bool
		switch {
		case o.state.Setpoint == nil || *o.state.Setpoint != to:
			at, fits = now, !own && s.programBrings(rt, snap, other, c, o, to)
		case o.room != k.room:
		case !own && !o.switchedAt.IsZero() && now.Sub(o.switchedAt) <= linkedWithin && (!k.switchedAt.IsZero() || k.at.Before(o.at)):
			at, fits = o.switchedAt, true
		default:
			fits = back && o.since.Before(k.at) && programStays(snap, other, k.point, to)
		}
		switch {
		case !fits:
		case c.Type == cube.DeviceWallThermostat:
			return other, at, true
		case !found:
			first, firstAt, found = other, at, true
		}
	}
	return first, firstAt, found
}

// listedIn reports whether the metadata md names room for rf. A caller
// that found rf in room by its C line counts it only where both agree.
func listedIn(md *cube.Metadata, rf cube.RFAddress, room uint8) bool {
	return md != nil && slices.ContainsFunc(md.Devices, func(d cube.DeviceMeta) bool {
		return d.RFAddress == rf && d.RoomID == room
	})
}

// programStays reports whether rf's week programme says to still
// switchWithin from now, by when a device whose clock is ahead of the
// Cube's, or that is late, has switched, and at point, another device's
// switch point, which its clock may have reached long before; zero for
// none.
func programStays(snap *cubelan.Snapshot, rf cube.RFAddress, point time.Time, to float64) bool {
	if !point.IsZero() {
		if temp, ok := programTemp(snap, rf, point); !ok || temp != to {
			return false
		}
	}
	at, ok := snap.CubeClock(time.Now().Add(switchWithin))
	if !ok {
		return false
	}
	temp, ok := programTemp(snap, rf, at)
	return ok && temp == to
}

// programBrings reports whether rf, which the snapshot shows in auto at
// the setpoint to ahead of what is known of it, came there by its own
// week programme: the change whose event is still to come is then the
// programme's.
func (s *Server) programBrings(rt *runtime, snap *cubelan.Snapshot, rf cube.RFAddress, c *cube.DeviceConfig, k *lastKnown, to float64) bool {
	if st, ok := snap.State(rf); !ok || st.Mode != k.state.Mode {
		return false
	}
	_, switching := s.switched(rt, snap, rf, c, k.state.Mode, to, k.switched)
	return switching
}

// autoRules reports whether rf's week programme rules its setpoint: in
// auto, and in a boost that may have begun in auto (BoostBeganIn). Where
// a mode sent was not shown before the boost, auto on either side counts:
// a setpoint that moves to a switch point's temperature at its time, while
// the boost goes on, is the programme's doing, since a hand ends a boost.
func autoRules(snap *cubelan.Snapshot, rf cube.RFAddress, now view.State) bool {
	if now.Mode == cube.ModeBoost {
		t, ok := snap.Times(rf)
		return ok && t.BoostBeganIn(cube.ModeAuto.String())
	}
	return now.Mode == cube.ModeAuto
}

// rebase makes ev's changes of the mode, the setpoint and the holiday's
// end those from before to now, so that a state that comes back after a
// time without one, or after the server's start, says what differs from
// the last known one and no more.
func rebase(ev *event, before, now view.State) {
	changes := maps.Clone(ev.Changes)
	for _, f := range askedFields {
		delete(changes, f)
	}
	for _, f := range askedFields {
		if c, ok := view.Changes(&before, &now)[f]; ok {
			if changes == nil {
				changes = map[string]view.Change{}
			}
			changes[f] = c
		}
	}
	ev.Changes = changes
}

// ended reports whether the change of rf's fields changed, after which
// it shows now, is a boost's or a holiday's end: one of them the device
// set by itself (cubelan.StateTimes.Ended), the setpoint too where it
// changed, since one other than before the boost was set by a hand. But
// in auto a boost that ran over a switch point ends at the programme's
// new temperature, which is not the one from before: that is the end's
// too, where the mode ended by itself. A boost returns to the mode it
// began in: another one, where that is known, was set by a hand (Auto
// pressed during a boost that began in manual). Where a mode sent was not
// shown before the boost, it began in that one or in the one shown.
func (rt *runtime) ended(snap *cubelan.Snapshot, rf cube.RFAddress, changed []string, before, now view.State) bool {
	t, ok := snap.Times(rf)
	if !ok {
		return false
	}
	if before.Mode == cube.ModeBoost && t.ReportedBeforeBoost != "" && now.Mode != cube.ModeBoost && !t.BoostBeganIn(now.Mode.String()) {
		return false
	}
	if slices.Contains(changed, fieldSetpoint) && !t.Ended[fieldSetpoint] {
		// Ended says something of a value only as it appears: the mode's
		// has to have changed now.
		program := rt.programNow(snap, rf)
		return slices.Contains(changed, fieldMode) && t.Ended[fieldMode] && now.Mode == cube.ModeAuto &&
			program != nil && *now.Setpoint == *program
	}
	return slices.ContainsFunc(changed, func(f string) bool { return t.Ended[f] })
}

// windows reports of the window contacts of the room of the RT or WT rf,
// at now, whether one shows open, and whether one opened or closed within
// contactWithin, by the snapshot's times and not by the pump's order of
// events. A contact without a valid state says nothing, and a change from
// before the last connection that ended a long gap is not a recent one
// (watched).
//
// room is that of rf's C line. A contact counts only where the C line and
// the metadata name room for both rf and the contact. The C line names the
// old room after a move until it is read again, and the two can stay
// different. The log files rf's row under the metadata's room, so the
// contact could be one of another room. No source is better than a wrong
// one.
func (rt *runtime) windows(snap *cubelan.Snapshot, rf cube.RFAddress, room uint8, now time.Time) (open, recent bool) {
	md := snap.Metadata()
	if room == 0 || !listedIn(md, rf, room) {
		return false, false
	}
	for _, contact := range snap.Devices() {
		c := snap.Config(contact)
		if c == nil || c.Type != cube.DeviceShutterContact || c.RoomID != room {
			continue
		}
		st, ok := snap.State(contact)
		if !ok || !st.Valid || st.WindowOpen == nil || !listedIn(md, contact, room) {
			continue
		}
		open = open || *st.WindowOpen
		if t, ok := snap.Times(contact); ok && contactRecent(t, rt.blind, now) {
			recent = true
		}
	}
	return open, recent
}

// contactRecent reports whether a contact's window state changed, not
// appeared, within contactWithin before now and after blind.
func contactRecent(t cubelan.StateTimes, blind, now time.Time) bool {
	at := t.Fields["window_open"]
	return t.Changes["window_open"] && at.After(blind) && now.Sub(at) <= contactWithin
}

// windowMoved reports whether an RT's or WT's setpoint change from before
// to now is that of a window of its room, a contact of which changed just
// before. With one open: to the device's window-open temperature, the
// setpoint from before kept in k. With all closed: back to that one, away
// from the window-open temperature, or in auto to the programme's
// temperature now. The second covers a return whose opening was not seen
// or not told apart; it also claims a turn up by hand from the
// window-open temperature, set by hand or left there, within
// contactWithin after a contact closed. Any other setpoint while the
// window is open is a hand's.
func windowMoved(c *cube.DeviceConfig, k *lastKnown, before, now view.State, open bool, program *float64) bool {
	if now.Setpoint == nil || before.Setpoint == nil {
		return false
	}
	var temp float64
	switch {
	case c.Thermostat != nil:
		temp = c.Thermostat.WindowOpenTemp
	case c.Wall != nil:
		temp = c.Wall.WindowOpenTemp
	}
	to := *now.Setpoint
	if open {
		if to != temp {
			return false
		}
		k.beforeWindow = before.Setpoint
		return true
	}
	back := k.beforeWindow != nil && to == *k.beforeWindow || *before.Setpoint == temp ||
		now.Mode == cube.ModeAuto && program != nil && to == *program
	if back {
		k.beforeWindow = nil
	}
	return back
}

// programNow is the temperature of rf's week programme at the Cube's
// time, nil where that is not known.
func (rt *runtime) programNow(snap *cubelan.Snapshot, rf cube.RFAddress) *float64 {
	now, ok := snap.CubeClock(time.Now())
	if !ok {
		return nil
	}
	temp, ok := programTemp(snap, rf, now)
	if !ok {
		return nil
	}
	return &temp
}

// switched reports whether a switch point of rf's own week programme to
// temp lies within switchWithin of now, by the Cube's clock and the
// device's offset from it where that is known (devclock), one other than
// used; in auto, by the mode rf is in, midnight is one too (switchNear).
// It returns that point for the caller to keep as used, once it has passed
// by the device's clock; zero while it is still ahead, since it is yet to
// switch.
func (s *Server) switched(rt *runtime, snap *cubelan.Snapshot, rf cube.RFAddress, c *cube.DeviceConfig, mode cube.Mode, temp float64, used time.Time) (time.Time, bool) {
	at := time.Now()
	before, ok1 := snap.CubeClock(at.Add(-switchWithin))
	now, ok2 := snap.CubeClock(at)
	after, ok3 := snap.CubeClock(at.Add(switchWithin))
	if !ok1 || !ok2 || !ok3 {
		return time.Time{}, false
	}
	var ahead time.Duration
	if clock, ok := rt.devClocks.Clock(rf.String(), s.now()); ok && clock.Known {
		ahead = clock.By
	}
	point, ok := switchNear(roomorder.Program(c), before, now, after, ahead, temp, used, mode == cube.ModeAuto)
	if point.After(now.Add(ahead)) {
		point = time.Time{}
	}
	return point, ok
}

// switchNear is a switch point of w to temp, from another one, near now,
// other than used, and whether there is one: before and after are the
// Cube's local times switchWithin before and after now, ahead how far the
// device's clock is ahead of the Cube's. With midnights, a midnight near
// now at which w holds temp is one too, whether the temperature changes
// there or not, since a temporary temperature ends there (docs/
// cube-protocol.md, "How devices report").
// Where summer time begins between them, the span from the one to the
// other holds the hour that is skipped; where it ends, the minutes before
// and after the hour that runs twice are looked at too.
func switchNear(w *cube.WeekProgram, before, now, after time.Time, ahead time.Duration, temp float64, used time.Time, midnights bool) (time.Time, bool) {
	from, to := now.Add(-switchWithin), now.Add(switchWithin)
	if before.Before(from) {
		from = before
	}
	if after.After(to) {
		to = after
	}
	spans := [][2]time.Time{{from, to}}
	if before.After(now) {
		spans = append(spans, [2]time.Time{before, before.Add(switchWithin)})
	}
	if after.Before(now) {
		spans = append(spans, [2]time.Time{after.Add(-switchWithin), after})
	}
	for _, span := range spans {
		first, last := span[0].Add(ahead), span[1].Add(ahead)
		for _, s := range devclock.Switches(w, first, last) {
			if s.To == temp && !s.At.Equal(used) {
				return s.At, true
			}
		}
		if !midnights || w == nil {
			continue
		}
		// A span is shorter than a day: it holds one midnight at most.
		midnight := time.Date(last.Year(), last.Month(), last.Day(), 0, 0, 0, 0, time.UTC)
		if held, ok := roomorder.ProgramTemp(w, midnight); ok && held == temp && !midnight.Before(first) && !midnight.Equal(used) {
			return midnight, true
		}
	}
	return time.Time{}, false
}

// setBy puts a setpoint change's source on its event: the users as By,
// EffectiveUser and RealUser; a proxy client's address, how it was asked
// and a linked change's other device in the summary.
func (s *Server) setBy(ctx context.Context, source askedBy, ev *event) {
	ev.SetBy = source.by
	ev.userID, ev.realUserID = source.userID, source.realUserID
	for key, v := range map[string]string{"remote": source.remote, "via": source.via, "partner": source.partner} {
		if v == "" {
			continue
		}
		if ev.Summary == nil {
			ev.Summary = map[string]any{}
		}
		ev.Summary[key] = v
	}
	s.nameUser(ctx, ev)
}
