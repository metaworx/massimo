// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Retry and Undo of a Cube's settings run (AP HouseSettings v1.13, Block 4),
// planned and started through the plan and run routes with
// {"of": "<run id>", "action": "retry"|"undo"}. Retry continues the run
// under its id and sends what is not confirmed; Undo is a new run of the
// old values of what the run sent. Both judge by what the devices show, the
// C line and for the key lock and the display the L entry, not by values on
// their way. A field cut off, or sent and not yet seen, is not decided at
// the plan: the new run has the device read first and judges it then
// (resolve, runField.afresh).

import (
	"net/http"
	"slices"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
)

// runKindUndo is the kind of a run that sends the old values of another.
const runKindUndo = "undo"

// The actions of a request about the run held.
const (
	actionRetry = "retry"
	actionUndo  = "undo"
)

// againVerdict is what a field of the run held comes to, by what its
// device shows.
type againVerdict int

const (
	againSend    againVerdict = iota // it is to be sent
	againEqual                       // the device has the value already
	againChanged                     // something else changed it since
	againGone                        // the thermostat left the room or the Cube
)

// judgeAgain judges a field for Retry or Undo: from and was are what the
// device had before the run's send, to what it is to hold now, partial that
// some of a day's radiograms may have arrived. A value on its way that is
// neither from nor to is a later write. With force, a device that shows to
// is sent it all the same. shown is what the device shows, nil where it
// says nothing.
func (rt *runtime) judgeAgain(room uint8, rf cube.RFAddress, field string, from, was, to any, partial, force bool) (v againVerdict, shown any) {
	radiators, walls := roomThermostats(rt, room)
	if _, holds := rt.currentValue(rf, field); !holds || !slices.Contains(append(radiators, walls...), rf) {
		return againGone, nil
	}
	coming, onWay := rt.valueOnWay(rf, field)
	shown, known := rt.deviceShows(rf, field)
	if !known {
		shown = nil
	}
	if onWay && coming != nil && !sameValue(coming, from) && !sameValue(coming, to) {
		return againChanged, shown
	}
	if !known {
		return againSend, nil
	}
	switch judgeHalves(from, was, to, shown, partial) {
	case cutConfirmed:
		if force || onWay && sameValue(coming, from) {
			return againSend, shown
		}
		return againEqual, shown
	case cutResend:
		return againSend, shown
	}
	return againChanged, shown
}

// judgeHalves judges a day as judgeRestart does, and one left in part of
// the long day old also by the halves of that day: what is neither old, new,
// was nor such a mix of two days was changed. partial alone allows nothing.
func judgeHalves(old, was, new, shown any, partial bool) cutVerdict {
	v := judgeRestart(old, was, new, shown, false)
	if v == cutChanged && partial && isLongDay(old) && judgeRestart(new, was, old, shown, false) != cutChanged {
		return cutResend
	}
	return v
}

// leftBy is what counts for an Undo of how a field in state was sent. One
// confirmed arrived whole, so that neither a part of it nor what the device
// showed before it says anything about a later value. One skipped or
// discarded did not arrive, or was replaced, but may have in part: what the
// device showed before it is a later value too.
func leftBy(state string, partial bool, was any) (bool, any) {
	switch state {
	case unitConfirmed:
		return false, nil
	case unitSkipped, unitFailed:
		return partial, nil
	}
	return partial, was
}

// againPlan is the plan of a Retry or an Undo of old, and the values of
// the run it starts; afresh names, by their place, those the new run judges
// once their device has been read.
type againPlan struct {
	runPlan
	changed []equalField
	values  []store.ConfigRunValue
	afresh  map[int]bool
}

// planAgain plans action on the run old, for Retry of one room alone where
// room is not 0. It refuses where nothing of it is left to send or to
// judge. A room outside set is as one the run does not have; with drop, for
// a limited caller, its values are no part of the run that follows, else
// they stay with it as they are.
func (s *Server) planAgain(rt *runtime, old *configRun, action string, room uint8, set cubeRooms, drop bool) (againPlan, error) {
	p := againPlan{runPlan: runPlan{equal: []equalField{}}, afresh: map[int]bool{}}
	// Of a Cube not read in full, every field would seem gone.
	select {
	case <-rt.client.Ready():
	default:
		return p, refuse(http.StatusServiceUnavailable, codeCubeNotConnectedYet)
	}
	for _, u := range old.units {
		u.judge()
	}
	values := old.keptValues()
	if drop {
		values = slices.DeleteFunc(values, func(v store.ConfigRunValue) bool { return !set.has(v.Room) })
	}
	if room != 0 && (!set.has(room) || !slices.ContainsFunc(values, func(v store.ConfigRunValue) bool { return v.Room == room })) {
		return p, refuse(http.StatusNotFound, codeRoomUnknown, room)
	}
	hidden := rt.hidden()
	going := false
	now := time.Now()
	for _, v := range values {
		rf, err := cube.ParseRFAddress(v.Device)
		if err != nil {
			return p, err
		}
		var decoded [3]any
		for i, raw := range [][]byte{v.Old, v.New, v.Was} {
			if decoded[i], err = decodeRunValue(v.Field, raw); err != nil {
				return p, err
			}
		}
		from, to, was := decoded[0], decoded[1], decoded[2]
		if v.State == unitConfirmed {
			v.Partial = false
		}
		// Accepted and not seen, or cut off: decided once the device is read.
		unseen := v.State == unitSending || v.State == unitSent || v.State == unitUnconfirmed || v.State == unitUnknown ||
			!v.CutAt.IsZero() || v.Partial && v.State != unitConfirmed
		if action == actionUndo {
			if !set.has(v.Room) {
				continue
			}
			// What was never sent, or had no value to go back to, is no part
			// of it.
			// A day in part says nothing by itself: an Undo that sent
			// nothing inherits it.
			if v.Attempts == 0 && v.SentAt.IsZero() {
				continue
			}
			// The Cube did not say what it had: named, not dropped.
			if from == nil {
				if !hidden[rf] {
					p.changed = append(p.changed, equalField{RFAddress: v.Device, Field: v.Field})
				}
				continue
			}
			if v.Partial, was = leftBy(v.State, v.Partial, was); was == nil {
				v.Was = encodeRunValue(nil)
			}
			// Accepted before a retry that did not get through counts too.
			v.Force = v.Partial || v.State == unitSending || v.State == unitSent || v.State == unitUnconfirmed || v.State == unitUnknown ||
				!v.SentAt.IsZero() && (v.State == unitUnsent || v.State == unitFailed)
			from, to = to, from
			v.Old, v.New = v.New, v.Old
		} else {
			if !set.has(v.Room) || room != 0 && v.Room != room || v.State == unitConfirmed {
				// Outside this retry: a restart sends none of it again.
				v.Restarted = v.Restarted || v.State != unitConfirmed
				v.Pos = len(p.values)
				p.values = append(p.values, v)
				continue
			}
			v.Force = v.Force && old.kind == runKindUndo
			// Something else changed it: what the device showed before the
			// send is its doing too, not the value untouched.
			if v.State == unitSkipped && v.Why == skipChanged {
				was, v.Was = nil, encodeRunValue(nil)
			}
		}
		verdict, shown := rt.judgeAgain(v.Room, rf, v.Field, from, was, to, v.Partial, v.Force)
		v.Why, v.Resent, v.Restarted, v.Stale = "", false, false, false
		cutAt := v.CutAt
		if cutAt.Before(v.SentAt) {
			cutAt = v.SentAt
		}
		if cutAt.IsZero() {
			cutAt = now
		}
		v.CutAt = time.Time{}
		// Its counts and limits start anew. A retry keeps in SentAt that the
		// run has sent the value, which its undo asks for.
		switch {
		case action == actionUndo:
			v.SentAt = time.Time{}
		case v.SentAt.IsZero() && v.Attempts > 0:
			v.SentAt = cutAt
		}
		v.Attempts = 0
		switch {
		case verdict == againGone:
			v.State, v.Why = unitSkipped, skipGone
		case unseen:
			v.State, v.CutAt = unitUnknown, cutAt
		case verdict == againSend:
			v.State = unitWaiting
		case verdict == againChanged:
			v.State, v.Why = unitSkipped, skipChanged
		case action == actionUndo:
			continue // the device has the old value
		default:
			v.State = unitConfirmed
		}
		v.Pos = len(p.values)
		p.values = append(p.values, v)
		if v.State == unitUnknown {
			p.afresh[v.Pos], going = true, true
		}
		going = going || v.State == unitWaiting
		if hidden[rf] {
			continue
		}
		switch verdict {
		case againSend:
			p.add(v.Room, rf, plannedField{name: v.Field, old: shown, new: to})
		case againEqual:
			p.equal = append(p.equal, equalField{RFAddress: v.Device, Field: v.Field})
		case againChanged:
			p.changed = append(p.changed, equalField{RFAddress: v.Device, Field: v.Field})
		}
	}
	if !going {
		return p, refuse(http.StatusBadRequest, codeConfigNothingToSend)
	}
	p.hash = p.sum()
	return p, nil
}

// add puts a field to send into the plan's room and thermostat.
func (p *runPlan) add(room uint8, rf cube.RFAddress, f plannedField) {
	i := slices.IndexFunc(p.rooms, func(r plannedRoom) bool { return r.id == room })
	if i < 0 {
		i, p.rooms = len(p.rooms), append(p.rooms, plannedRoom{id: room})
	}
	r := &p.rooms[i]
	j := slices.IndexFunc(r.devices, func(d plannedDevice) bool { return d.rf == rf })
	if j < 0 {
		j, r.devices = len(r.devices), append(r.devices, plannedDevice{rf: rf})
	}
	r.devices[j].fields = append(r.devices[j].fields, f)
}

// runHeld is the run a Retry or an Undo names: the Cube's one, over.
func (s *Server) runHeld(r *http.Request, rt *runtime, id string) (*configRun, error) {
	old, err := s.keptOrCurrent(r.Context(), rt)
	if err != nil {
		return nil, err
	}
	set := cubeRoomsOf(r.Context())
	switch {
	case limitedCaller(r):
		// One answer for a run that is not its own, and for an id nobody
		// has (D25-A).
		if old == nil || old.id != id || !old.mine(r, rt) {
			return nil, refuse(http.StatusNotFound, codeConfigRunNone)
		}
		if old.live() {
			return nil, refuse(http.StatusConflict, codeConfigRunRunning)
		}
	case set != nil && (old == nil || old.restore == nil && len(old.roomViews(rt, set, false)) == 0):
		return nil, refuse(http.StatusNotFound, codeConfigRunUnknown, id)
	}
	switch {
	case old == nil || old.id != id:
		return nil, refuse(http.StatusNotFound, codeConfigRunUnknown, id)
	case old.restore != nil && old.live():
		return nil, refuse(http.StatusConflict, codeRestoreRunning)
	case old.restore != nil: // a restore is retried by its own route
		return nil, refuse(http.StatusNotFound, codeConfigRunUnknown, id)
	case old.live():
		return nil, refuse(http.StatusConflict, codeConfigRunRunning)
	}
	// A run that changed key locks changes them again.
	if old.locks {
		if err := s.require(r, "lock"); err != nil {
			return nil, err
		}
	}
	return old, nil
}

// recentSends are the sends the budget figure of a run that follows this
// one still counts.
func (run *configRun) recentSends(now time.Time) []runSend {
	run.mu.Lock()
	defer run.mu.Unlock()
	return slices.DeleteFunc(slices.Clone(run.sends), func(x runSend) bool { return now.Sub(x.at) > time.Hour })
}

// unitsAgain makes the units of a Retry or an Undo.
func (s *Server) unitsAgain(rt *runtime, run *configRun, p againPlan) error {
	if err := s.loadUnits(rt, run, p.values); err != nil {
		return err
	}
	for _, u := range run.units {
		if room, ok := u.(*roomUnit); ok {
			room.noteSilent()
			for _, f := range room.fields {
				f.afresh = p.afresh[f.pos]
			}
			room.carried = !room.pending()
		}
	}
	return nil
}
