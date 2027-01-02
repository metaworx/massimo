// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The re-send of an unconfirmed room command (AP RadioHealth v1.3,
// Block 8; RadioHealth.D162-A's first tier, RadioHealth.D199-A). A room
// setpoint of the API's that a member of the room does not show at its
// confirmation's deadline (confirm.go) is sent once more, the same room
// command, through the queue at low priority and behind its duty and slot
// holds; the queue resets the room's flagged members before it (Block 2),
// as a member whose communication error is set may have been held back.
// The re-send's own write is confirmed as the first was: shown by every
// member by its deadline, an Info says so; else a Warn names the members
// that still do not show it and what each shows. Nothing more is sent
// for it.
//
// It is not sent where a newer setpoint to the room or to one of its
// devices has been asked for since (superseded); where a member shows
// something else when the queue's turn comes than at the deadline, and
// than the write (changed); where a member that
// showed it shows something else now, a person's change passed on in
// the room or its window open, which RadioHealth.D203-A leaves alone
// (changed; a temperature in auto that a switch point has ended is no
// one's change); while a command of Massimo's to the room waits or runs in
// the queue (busy); for a boost, which ends by itself; and where the room
// was sent a state once more within the day, by this or by the room checks
// (drift.go): one lost room command, one extra write (RadioHealth.D199-A).
// The first two are asked again once the queue's turn has come
// (engine.Command.Wanted), and a temperature in auto that a switch point
// has passed while it waited is dropped then: not sent where every member
// that did not show it is in auto (switched), else sent on the programme.
// A LAN proxy client's write is only reported, as its room-list writes are
// left to it (RadioHealth.D193-B), and so is a device's. Each outcome is a
// line of the unconfirmed kind.

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/roomorder"
)

// The outcomes of a re-send, beside the unconfirmed kind's
// not_confirmed and confirmed_late (confirm.go).
const (
	outcomeResent     = "resent"               // sent once more, at info
	outcomeNotResent  = "not_resent"           // not sent, its why, at info
	outcomeResendFail = "resend_failed"        // the queue's error, at warn
	outcomeResendOK   = "resend_confirmed"     // every member shows it, at info
	outcomeResendNot  = "resend_not_confirmed" // members still do not, at warn
)

// Why a room setpoint is not sent once more, the not_resent line's why.
const (
	whySuperseded = "superseded"
	whyChanged    = "changed"
	whyBusy       = "busy"
	whyBoost      = "boost"
	whySwitched   = "switched"
	whyToday      = "today" // as the room checks say it
)

// roomSetpoint is a room setpoint as the API sent it: the room command's
// target, the member its header names, and what it set.
type roomSetpoint struct {
	target cube.Target
	st     cube.SetTemperature
	// asked is who asked for it, which a re-send of it keeps (asked.go).
	asked any
}

// resendKey is the queue's key of a room's re-send.
func resendKey(room uint8) string { return fmt.Sprintf("resend:room:%d", room) }

// roomOf is the room a write to t is for: the room t names, or the one
// the device's C line names; 0 for none.
func (rt *runtime) roomOf(t cube.Target) uint8 {
	if t.Room {
		return t.RoomID
	}
	if c := rt.client.Snapshot().Config(t.RFAddress); c != nil {
		return c.RoomID
	}
	return 0
}

// setpointAsked notes a setpoint asked for to t's room, or to a device
// whose C line names a room, by the API or a client of the LAN proxy: a
// newer write than a room setpoint whose re-send is decided or waits, or
// a command of the room checks' that waits.
func (rt *runtime) setpointAsked(t cube.Target) {
	room := rt.roomOf(t)
	if room == 0 {
		return
	}
	c := &rt.confirms
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.setAt == nil {
		c.setAt = map[uint8]time.Time{}
	}
	c.setAt[room] = time.Now()
}

// askedSince reports whether a setpoint to room was asked for after at.
func (c *confirmations) askedSince(room uint8, at time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.setAt[room].After(at)
}

// roomSeen is what a command of the server's own found of its room when
// it was decided: the time, on the clock of confirmations.setAt, and the
// valid entry of each of the room's thermostats.
type roomSeen struct {
	at     time.Time
	states map[cube.RFAddress]cube.DeviceState
}

// seenOf is what snap shows of devices at at.
func seenOf(snap *cubelan.Snapshot, at time.Time, devices []cube.RFAddress) *roomSeen {
	seen := &roomSeen{at: at, states: map[cube.RFAddress]cube.DeviceState{}}
	for _, rf := range devices {
		if st, ok := snap.State(rf); ok && st.Valid {
			seen.states[rf] = st
		}
	}
	return seen
}

// turned reports whether a thermostat of seen shows something else now,
// its entry valid, than it did and than a command that sets want does, by
// someone's hand. No one's are: a member that comes to show want, as one
// that takes a write late (in auto without a temperature, at its
// programme's); and the programme's own change of a member in auto at a
// switch point passed since.
func (seen *roomSeen) turned(snap *cubelan.Snapshot, want map[string]any) bool {
	at := spanSince(snap, seen.at)
	for rf, was := range seen.states {
		st, ok := snap.State(rf)
		if !ok || !st.Valid || was.Mode == st.Mode && samePtr(was.Setpoint, st.Setpoint) && samePtr(was.Until, st.Until) {
			continue
		}
		// The Cube's clock has whole minutes and runs up to 59 s behind:
		// a member may have switched a minute before the clock says so.
		temp, has := programTemp(snap, rf, at.now)
		soon, hasSoon := programTemp(snap, rf, at.now.Add(time.Minute))
		onProgram := at.known && st.Mode == cube.ModeAuto && st.Setpoint != nil && (has && *st.Setpoint == temp || hasSoon && *st.Setpoint == soon)
		switch {
		case onProgram && was.Mode == cube.ModeAuto &&
			switchedSince([]roomMember{{program: roomorder.Program(snap.Config(rf))}}, at.then, at.now.Add(time.Minute)):
		case len(missing(st, ok, want)) == 0 && (onProgram || st.Mode != cube.ModeAuto || want[fieldSetpoint] != nil):
		default:
			return true
		}
	}
	return false
}

// samePtr reports whether a and b hold the same value, or both none.
func samePtr[T comparable](a, b *T) bool {
	return a == b || a != nil && b != nil && *a == *b
}

// changedSince reports whether a device of w's that showed it at its
// deadline, any but left, shows something else now, its entry valid, that
// a switch point of its programme does not explain (switchedBack).
func changedSince(snap *cubelan.Snapshot, w confirmWrite, left []cube.RFAddress) bool {
	at := spanSince(snap, w.at)
	for _, rf := range w.devices {
		if slices.Contains(left, rf) {
			continue
		}
		if st, ok := snap.State(rf); ok && st.Valid && len(missing(st, ok, w.want)) > 0 && !switchedBack(snap, w, rf, st, at) {
			return true
		}
	}
	return false
}

// switchedBack reports whether rf, whose entry is st, shows what its week
// programme has in place of w's temperature in auto: in auto at the
// programme's temperature now, a switch point having passed since w, more
// than the minute the Cube's clock may be behind after it.
func switchedBack(snap *cubelan.Snapshot, w confirmWrite, rf cube.RFAddress, st cube.DeviceState, at cubeSpan) bool {
	if !w.holdsTemp() || !at.known || st.Mode != cube.ModeAuto || st.Setpoint == nil {
		return false
	}
	temp, ok := programTemp(snap, rf, at.now)
	return ok && *st.Setpoint == temp &&
		switchedSince([]roomMember{{program: roomorder.Program(snap.Config(rf))}}, at.then.Add(time.Minute), at.now)
}

// roomBusy reports whether a command of Massimo's own to the room waits
// or runs in the queue: one toRoom matches (drift.go), or one with an r:
// line for a device of the room; a LAN proxy client's, a reconnect and
// the re-send's own (key) left out.
func roomBusy(rt *runtime, snap *cubelan.Snapshot, room uint8, key string) bool {
	devs := map[cube.RFAddress]bool{}
	for _, rf := range snap.Devices() {
		if c := snap.Config(rf); c != nil && c.RoomID == room {
			devs[rf] = true
		}
	}
	match := toRoom(room, devs)
	return rt.queue.Pending(func(c engine.Command) bool {
		if c.Passthrough || c.Key == key {
			return false
		}
		if match(c) {
			return true
		}
		for _, l := range c.Lines {
			if l.Type != 'r' {
				continue
			}
			addrs, _ := cube.ParseResetError(l.Data)
			for _, a := range addrs {
				if devs[a] {
					return true
				}
			}
		}
		return false
	})
}

// resendUnconfirmed decides, at the deadline of r's write, a room
// setpoint of the API's that members do not show, whether to send it
// once more, and logs why not where it does not; else it takes the
// room's re-send of the day and sends it in the background.
func (s *Server) resendUnconfirmed(ctx context.Context, rt *runtime, r confirmReport) {
	room, sent := r.w.room, *r.w.sent
	// confirmStep counted the re-send as under way: it ends here where
	// nothing is sent, else with sendOnceMore.
	going := false
	defer func() {
		if !going {
			rt.confirms.endUnderWay(room)
		}
	}()
	key := resendKey(room)
	decided := time.Now() // before the snapshot
	snap := rt.client.Snapshot()
	radiators, walls := roomThermostats(rt, room)
	seen := seenOf(snap, decided, append(radiators, walls...))
	now := s.roomNow()
	s.seedRoomChecks(ctx, rt, now)
	why := ""
	switch {
	case sent.st.Mode == cube.ModeBoost:
		why = whyBoost
	case rt.confirms.askedSince(room, r.w.at):
		why = whySuperseded
	case changedSince(snap, r.w, r.devices):
		why = whyChanged
	case roomBusy(rt, snap, room, key):
		why = whyBusy
	}
	d := &rt.drift
	var last time.Time
	var before bool
	if why == "" {
		d.mu.Lock()
		d.initLocked()
		last, before = d.resent[room]
		if before && now.Sub(last) < resendGap {
			why = whyToday
		} else {
			d.resent[room] = now
		}
		d.mu.Unlock()
	}
	if why != "" {
		ev := s.resendEvent(r.w, outcomeNotResent, "info")
		ev.Summary["why"] = why
		rt.emit(ev)
		return
	}
	st, program := s.resendState(rt, snap, r.w, sent.st)
	m, err := cube.CmdSetTemperature(sent.target, st.Setpoint, st.Mode, st.Until)
	if err != nil { // not for a write the Cube took once
		ev := s.resendEvent(r.w, outcomeResendFail, "warn")
		ev.setFailure(err)
		rt.emit(ev)
		return
	}
	giveBack := func() { // nothing was sent: the room's day is free again
		d.mu.Lock()
		defer d.mu.Unlock()
		if !d.resent[room].Equal(now) {
			return
		}
		if before {
			d.resent[room] = last
		} else {
			delete(d.resent, room)
		}
	}
	going = true
	go func() {
		defer rt.confirms.endUnderWay(room) // the re-send's own write is open by then, where one went
		s.sendOnceMore(ctx, rt, r, seen, m, st, program, giveBack)
	}()
}

// resendState is what a re-send of w sets: st as it went, but auto with
// a temperature, which lasts until the next switch point, as auto on the
// week programme where a switch point of a member's programme has passed
// since w, at the Cube's time (RadioHealth.D188's rule for the room
// checks), or may have, as that clock runs up to 59 s behind; program
// says so.
func (s *Server) resendState(rt *runtime, snap *cubelan.Snapshot, w confirmWrite, st cube.SetTemperature) (cube.SetTemperature, bool) {
	if st.Mode != cube.ModeAuto || st.Setpoint == 0 {
		return st, false
	}
	if !passedSwitch(rt, snap, w.room, w.at, time.Now()) {
		return st, false
	}
	st.Setpoint = 0
	return st, true
}

// passedSwitch reports whether a switch point of a member of room has
// passed between since and now, two times of one clock, or is due within
// the minute the Cube's time may be behind; false where the Cube's clock
// is not known.
func passedSwitch(rt *runtime, snap *cubelan.Snapshot, room uint8, since, now time.Time) bool {
	cubeNow, ok := snap.CubeClock(now)
	if !ok {
		return false
	}
	sc := scanRoom(snap, room, rt.hidden(), cubeNow, true)
	return switchedSince(sc.members, cubeNow.Add(since.Sub(now)), cubeNow.Add(time.Minute))
}

// sendOnceMore sends m, r's write once more, through the queue at low
// priority and behind its holds, and logs what became of it: dropped at
// its turn (superseded, changed or past a switch point by then),
// giveBack frees the room's day; sent, its own confirmation follows, st
// what the members are to show, on the programme where program says so.
// Past a switch point with a member not in auto, it goes once more
// through the queue, on the programme.
func (s *Server) sendOnceMore(ctx context.Context, rt *runtime, r confirmReport, seen *roomSeen, m cube.Message, st cube.SetTemperature, program bool, giveBack func()) {
	room := r.w.room
	why := ""
	wanted := func() bool {
		switch {
		case rt.confirms.askedSince(room, r.w.at):
			why = whySuperseded
		case changedSince(rt.client.Snapshot(), r.w, r.devices), seen.turned(rt.client.Snapshot(), r.w.want):
			why = whyChanged
		default:
			// st was built before the wait: sent after a switch point,
			// its temperature would undo the programme's. One on the
			// programme has none, which resendState leaves as it is.
			if _, passed := s.resendState(rt, rt.client.Snapshot(), r.w, st); passed {
				why = whySwitched
				return false
			}
			return true
		}
		return false
	}
	res := rt.queue.Enqueue(engine.Command{Key: resendKey(room), Priority: engine.PriorityLow, Lines: []cube.Message{m}, Wanted: wanted,
		Asked: r.w.sent.asked}).Wait(ctx)
	if ctx.Err() != nil {
		return
	}
	switch {
	case errors.Is(res.Err, engine.ErrUnwanted):
		// Past a switch point, a member in auto follows its programme by
		// itself, but one in another mode never took the write and would
		// be left there: the command goes on the programme instead, on
		// the same day's re-send.
		notAuto := func(rf cube.RFAddress) bool {
			st, ok := rt.client.Snapshot().State(rf)
			return !ok || st.Mode != cube.ModeAuto
		}
		if why == whySwitched && slices.ContainsFunc(r.devices, notAuto) {
			st.Setpoint = 0
			m, err := cube.CmdSetTemperature(r.w.sent.target, st.Setpoint, st.Mode, st.Until)
			if err == nil { // as it was for the temperature
				s.sendOnceMore(ctx, rt, r, seen, m, st, true, giveBack)
				return
			}
		}
		giveBack()
		ev := s.resendEvent(r.w, outcomeNotResent, "info")
		ev.Summary["why"] = why
		rt.emit(ev)
		return
	case res.Err != nil:
		ev := s.resendEvent(r.w, outcomeResendFail, "warn")
		ev.setFailure(res.Err)
		rt.emit(ev)
		return
	}
	rt.afterWrite()
	ev := s.resendEvent(r.w, outcomeResent, "info")
	ev.Summary["duty_pct"], ev.Summary["free_slots"] = res.Budget.DutyCyclePct, res.Budget.FreeMemorySlots
	if program {
		ev.Summary["program"] = true
	}
	rt.emit(ev)
	w := &confirmWrite{what: writeSetpoint, target: r.w.target, room: room, source: r.w.source, command: r.w.command, want: setpointWant(st), resend: true,
		onProgram: program}
	radiators, walls := roomThermostats(rt, room)
	if rt.beginConfirm(w, append(radiators, walls...)) == confirmConfirmed {
		rt.emit(s.resendConfirmed(report(w)))
	}
}

// resendEvent is a line of w's re-send with its outcome, at level.
func (s *Server) resendEvent(w confirmWrite, outcome, level string) event {
	summary := summaryOf(w)
	summary["outcome"] = outcome
	// A re-send is always a room's own write (resend.go), so it carries
	// its room for the log's room_id (B3).
	return event{Kind: "unconfirmed", Source: "device", Level: level, Time: time.Now(), Summary: summary,
		Command: s.commandRow(w.command), room: w.room}
}

// resendConfirmed is the line of a re-send every device of which shows
// it by its deadline: how many, and the seconds it took.
func (s *Server) resendConfirmed(r confirmReport) event {
	ev := s.resendEvent(r.w, outcomeResendOK, "info")
	ev.Summary["confirmed"], ev.Summary["seconds"] = r.w.shown, int(math.Round(time.Since(r.w.at).Seconds()))
	return ev
}
