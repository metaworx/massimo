// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The apartment's view for a scoped principal (AP Apartments v1.4, Block 9,
// part 9c; Design summary "Scope", D4-A, D53-B): what a user of a stay sees
// of its apartment, and what is left out of it.
//
//   - It reaches an apartment's routes only for an apartment of its scope,
//     and the rooms of the scope in it (apartmentScoped, roomScoped); an
//     apartment or a room outside is answered as one that does not exist.
//   - What names a Cube, a device's serial, the name the Cube holds for a
//     room or a device, and who started a command, is left out of what it
//     reads and of its stream's events: it shows the guest nothing of the
//     house beyond its rooms. Anything these functions do not know to be
//     harmless is left out (fail closed).
//   - Its stream is a forced resync, never a replay, so that a cursor from an
//     earlier stay replays nothing of the gap between stays; it ends at the
//     scope's until and carries the user's own notifications of its rooms
//     (AP Apartments v1.5, Block 11; apartmentEvents).
//
// No route of the Cubes is narrowed here: their mode is unscoped, which
// authorize answers as a path no route serves (route_modes.go; AP Apartments
// v1.5, Block 10, part 10e).

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"slices"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/view"
)

// scopedDevice is a device as a scoped principal sees it: without the
// serial of a device the Cube holds, which names it to the house, and
// without the name the Cube holds beside the label. A virtual wall
// thermostat's serial is the server's own and stays, the page's key.
func scopedDevice(d view.Device) view.Device {
	d.StoredName = ""
	// the findings name other rooms and devices of the Cube (congruence.go)
	d.Mismatches = nil
	if !d.Virtual {
		d.Serial = ""
	}
	return d
}

// scopedRoom is a room as a scoped principal sees it (scopedDevice).
func scopedRoom(r view.Room) view.Room {
	r.StoredName = ""
	r.Mismatches = nil
	devs := make([]view.Device, len(r.Devices))
	for i, d := range r.Devices {
		devs[i] = scopedDevice(d)
	}
	r.Devices = devs
	return r
}

// scopedEvent is the event as a scoped principal's apartment stream writes
// it: without the serial of the device or the Cube it is of, without its
// summary (a battery's level excepted) and its error text, and without who
// started it (by, effective_user, real_user: other people's names; nor that
// a restore removed that user, user_lost) or what changed a setpoint
// (set_by: it goes with those names, and says of the house that a proxy or
// a user did it; D64-A). The names and set_by a reader may be told are put
// back by nameRule.told, for the log and the stream alike.
// The state of a device is a scoped one; a state of another shape is left
// out. The event is the ring's, shared by every subscriber: it is copied
// where it changes.
func scopedEvent(ev event) event {
	ev.Serial, ev.CubeSerial = "", ""
	// What an event's summary and error say is free: a change's target is a
	// device's serial, an unconfirmed's devices are listed by serial, a
	// rename's set holds the Cube's names, a socket failure's text the
	// Cube's address. Only a battery's level is kept, which the page reads;
	// the code of a failure stays, and of its params those of paramsKept.
	ev.Error = ""
	ev.Params = keptParams(ev.Params)
	if lvl, ok := ev.Summary["level"]; ok && ev.Kind == "battery" {
		ev.Summary = map[string]any{"level": lvl}
	} else {
		ev.Summary = nil
	}
	ev.By, ev.EffectiveUser, ev.RealUser = nil, nil, nil
	ev.UserLost = false
	ev.SetBy = ""
	if runKinds[ev.Kind] {
		// A run's level says that a room of it failed, maybe another's.
		ev.Level, ev.Command, ev.Code, ev.Params = "info", 0, "", nil
	}
	// A metadata line lists the Cube's rooms and devices by serial, a
	// pairing, a found Cube and a restore name the Cube's own: none of them
	// is a room's line a guest reads (AP Apartments v1.5, Block 12).
	ev.ListChanges, ev.Paired, ev.Cube, ev.Restore = nil, nil, nil, nil
	ev.Changes = scopedChanges(ev.Changes)
	if n := ev.Notification; n != nil {
		// the Cube's serial and the device's: the room's own are kept
		cp := *n
		cp.Cube, cp.Serial = "", ""
		ev.Notification = &cp
	}
	switch st := ev.State.(type) {
	case nil:
	case view.Device:
		ev.State = scopedDevice(st)
	case *view.Device:
		if st != nil {
			cp := scopedDevice(*st)
			ev.State = &cp
		}
	case map[string]any:
		// the state of a line read from the log (storedLog): the same
		// device, as the JSON it was written in
		ev.State = scopedStateMap(st)
	default:
		ev.State = nil
	}
	return ev
}

// runKinds are the events of a settings run.
var runKinds = map[string]bool{"config_run": true, "config_run_room": true}

// scopedStateMap is scopedDevice for a device's state as the log keeps it:
// the map is copied, without the name the Cube holds, the findings, and the
// serial of a device the Cube holds (a virtual one's is the server's own).
func scopedStateMap(st map[string]any) map[string]any {
	out := make(map[string]any, len(st))
	for k, v := range st {
		out[k] = v
	}
	delete(out, "stored_name")
	delete(out, "mismatches")
	if virtual, _ := out["virtual"].(bool); !virtual {
		delete(out, "serial")
	}
	return out
}

// scopedChanges are a state's changes without those of the values
// scopedDevice leaves out of a state: the name the Cube holds, the
// findings and the serial.
func scopedChanges(ch map[string]view.Change) map[string]view.Change {
	if ch == nil {
		return nil
	}
	out := make(map[string]view.Change, len(ch))
	for k, v := range ch {
		if k == "stored_name" || k == "mismatches" || k == "serial" {
			continue
		}
		out[k] = v
	}
	return out
}

// nameRule is who a scoped reader of the log is told by name (AP Apartments
// v1.5, Block 12, D64-A): itself and the users it made, never another guest,
// its maker, an owner or an integration. The one place of the rule: every
// field of a row or an alert line of the log that names a user goes through
// it. It goes by user id, never by login name: a removed user's rows keep
// its id, and a name taken again by a user the reader makes is another user.
//
// "Made" here is the owner's rule for names, "created by the guest
// themselves" (D64-A): users.invited_by is the reader, as access.made says it,
// whatever the made user's role. It is not the sign-in rights' (signInRightsOf,
// rights.manages), which D62-A decided for the made users' failed sign-ins and
// which also needs `guests`, the guest role and the reader's integration: both
// stay, each for its own question (docs/api-v1.md, "A scoped user").
//
// The fields found are: by, effective_user and real_user of a row, checked by
// the ids the row keeps (userID for by and effective_user, realUserID, the
// effective user's where it has none, for real_user) and kept with the name
// and display name alone (an integration's name and the chain "as <effective
// user>" name other users, and go); a failure's params, none of which names
// a user that may be told (the stay, the address, the host and the like name
// a house or another user, and go: paramsKept); a summary's user and a
// sign-in line's name, which a row of a room never has (scopedEvent drops its
// summary) and which the lines of the reader's own account and of the users it
// made are, by what scopedAlerts reads, bounded by the made user's creation
// (ownLine's guard). An alert has no name of its own.
type nameRule struct {
	ids map[int64]bool // the users it may be told by name: itself and those it made
	// partner reports whether a radio address is a device of the room of a
	// Cube (partnerInRoom); a rule without one tells no partner.
	partner func(cubeRow, roomRow int64, rf string) bool
}

// partnerInRoom reports whether rf is a device of the room roomRow on the
// Cube cubeRow as the store has it now, read from the rows the runtime
// keeps (devices.go), so that no line costs a query; false for a Cube that
// is not served and for no room.
func (s *Server) partnerInRoom(cubeRow, roomRow int64, rf string) bool {
	if cubeRow == 0 || roomRow == 0 {
		return false
	}
	rt := s.runtimeOfRow(cubeRow)
	if rt == nil {
		return false
	}
	d, ok := rt.deviceOf(rf)
	return ok && d.RoomID == roomRow
}

// scopedNames is the nameRule of a scoped principal.
func (s *Server) scopedNames(ctx context.Context, st *store.Store, p *principal) (nameRule, error) {
	r := nameRule{ids: map[int64]bool{}, partner: s.partnerInRoom}
	if !p.named() || p.integration != nil || p.user.IntegrationID != 0 {
		return r, nil // no name at all: an integration's call has none to be told
	}
	r.ids[p.user.ID] = true
	users, err := st.Users(ctx)
	if err != nil {
		return r, fail(http.StatusInternalServerError, "%v", err)
	}
	for _, u := range users {
		if u.InvitedBy != 0 && u.InvitedBy == p.user.ID {
			r.ids[u.ID] = true
		}
	}
	return r, nil
}

// allowed are the ids the reader is told by name.
func (r nameRule) allowed() []int64 {
	return slices.Sorted(maps.Keys(r.ids))
}

// user is an event's user as the reader is told it: with its name and
// display name where the id is allowed, none otherwise.
func (r nameRule) user(u *eventUser, id int64) *eventUser {
	if u == nil || id == 0 || !r.ids[id] {
		return nil
	}
	return &eventUser{Name: u.Name, DisplayName: u.DisplayName}
}

// users are an event's by, effective_user and real_user as the reader is
// told them, by the ids the event keeps.
func (r nameRule) users(ev event) (by, eff, real *eventUser) {
	realID := ev.realUserID
	if realID == 0 {
		realID = ev.userID
	}
	return r.user(ev.By, ev.userID), r.user(ev.EffectiveUser, ev.userID), r.user(ev.RealUser, realID)
}

// paramsKept are the params of a coded failure a scoped reader keeps: the
// numbers, the room and the device's radio address (device is the address),
// never what names a house (an address, a host, a serial, a stay, a Cube) or a
// user.
var paramsKept = map[string]bool{"room": true, "device": true, "min": true, "max": true, "limit": true, "minutes": true,
	"steps": true, "step": true, "tries": true, "duty": true, "free": true, "held": true, "cost": true, "dead": true, "day": true,
	"command": true, "status": true, "size": true, "line": true, "kind": true, "window": true, "after": true}

// keptParams are the params of a coded failure that paramsKept names, nil
// for none.
func keptParams(in map[string]any) map[string]any {
	var out map[string]any
	for k, v := range in {
		if paramsKept[k] {
			if out == nil {
				out = map[string]any{}
			}
			out[k] = v
		}
	}
	return out
}

// setByOther is set_by for a scoped reader alone: a user it may not be told,
// or a proxy (AP Apartments v1.6, Block 19 item 2, D7-A, D64-A).
const setByOther = "other"

// told is an event of a room as a scoped reader is told it, on its stream and
// in the log: stripped (scopedEvent), with the names allowed and what changed
// a setpoint. The one function of set_by: a user's change is "user" only for a
// user the rule allows; any other user's, no user's and a proxy's are
// "other", with nothing on the line that tells them apart (no name, no
// command id, no params or code). What nobody sent, and the server, name the
// source as they are.
func (r nameRule) told(ev event) event {
	by, eff, real := r.users(ev)
	setBy, userID, partner := ev.SetBy, ev.userID, ev.Summary["partner"]
	ev = scopedEvent(ev)
	if runKinds[ev.Kind] {
		return ev // nor who started it
	}
	ev.By, ev.EffectiveUser, ev.RealUser, ev.SetBy = by, eff, real, setBy
	if setBy == setByProxy || setBy == setByUser && !r.ids[userID] {
		ev.SetBy = setByOther
		ev.By, ev.EffectiveUser, ev.RealUser = nil, nil, nil
		ev.Command, ev.Params, ev.Code = 0, nil, ""
	}
	// A linked change names another device by radio address
	// (summary.partner), which the reader reads only where that is a device
	// of the line's own room: setby.go compares the rooms of the C lines, a
	// line's room is the metadata's, and the two differ for a while after a
	// move and while a room's members disagree; a device moves later too. A
	// row of a move is read by the room the device left, while its partner
	// is of the room it went to: neither it nor "linked" is told then. So is
	// the window of such a row: setby.go takes a contact of the room the
	// device went to alone.
	switch {
	case ev.moved && (setBy == setByLinked || setBy == setByWindow):
		ev.SetBy = setByOther
	case setBy == setByLinked && r.partner != nil && r.partner(ev.cubeRow, ev.roomRow, fmt.Sprint(partner)):
		ev.Summary = map[string]any{"partner": partner}
	}
	return ev
}

// row is an event of a room as the reader of the log is told it (told), with
// the params and the summary the page needs.
func (r nameRule) row(ev event) event {
	moved, summary := ev.moved, ev.Summary
	ev = r.told(ev)
	if ev.Summary == nil {
		ev.Summary = loggedSummary(ev.Kind, summary)
	}
	if moved {
		// A row of a move is read by the room the device left (S3): what it
		// says of the room it went to is another apartment's.
		ev.State, ev.Changes = withoutRoom(ev.State), withoutRoomChanges(ev.Changes)
	}
	return ev
}

// loggedSummary is what of a summary the page needs to word a guest's own
// failed command and unconfirmed write, which have no code to word them by:
// the command's state, with the Cube's radio budget where it failed alone (AP
// HouseSettings, D28-C: to keep the log simple, not to hide it), and of an
// unconfirmed write what it was, in which room, how it ended and what each
// device showed, by the device's radio address; never the target (a serial),
// the key or a device's serial. Any other kind has none (scopedEvent drops a summary).
func loggedSummary(kind string, in map[string]any) map[string]any {
	keep := map[string][]string{
		"command":     {"state", "duty_pct", "free_slots"},
		"unconfirmed": {"write", "room", "outcome", "minutes", "seconds", "why", "program"},
	}[kind]
	if in == nil || keep == nil {
		return nil
	}
	failed := in["state"] == store.StateDropped || in["state"] == store.StateFailed
	out := map[string]any{}
	for _, k := range keep {
		if (k == "duty_pct" || k == "free_slots") && !failed {
			continue
		}
		if v, ok := in[k]; ok {
			out[k] = v
		}
	}
	if devs, ok := in["devices"].([]any); ok && kind == "unconfirmed" {
		list := make([]any, 0, len(devs))
		for _, d := range devs {
			if m, ok := d.(map[string]any); ok {
				one := map[string]any{"rf_address": m["rf_address"]}
				if sh, ok := m["shows"]; ok {
					one["shows"] = sh
				}
				list = append(list, one)
			}
		}
		out["devices"] = list
	}
	return out
}

// withoutRoom is a state without the room's id and uid.
func withoutRoom(st any) any {
	switch d := st.(type) {
	case map[string]any:
		out := make(map[string]any, len(d))
		for k, v := range d {
			if k != "room_id" && k != "room_uid" {
				out[k] = v
			}
		}
		return out
	case view.Device:
		d.RoomID, d.RoomUID = 0, ""
		return d
	case *view.Device:
		if d != nil {
			cp := *d
			cp.RoomID, cp.RoomUID = 0, ""
			return &cp
		}
	}
	return st
}

func withoutRoomChanges(ch map[string]view.Change) map[string]view.Change {
	if ch == nil {
		return nil
	}
	out := make(map[string]view.Change, len(ch))
	for k, v := range ch {
		if k != "room_id" && k != "room_uid" {
			out[k] = v
		}
	}
	return out
}

// own is a line of the reader's own account or of a user it made (a failed
// sign-in), told as it is but for the Cube and the names not allowed.
func (r nameRule) own(ev event) event {
	by, eff, real := r.users(ev)
	ev.CubeSerial, ev.SetBy = "", ""
	ev.By, ev.EffectiveUser, ev.RealUser = by, eff, real
	ev.UserLost = false // nor of a removed user (AP Apartments v1.5, D68-B)
	return ev
}

// checkParams refuses the parameters of a scoped reader's call to the log
// that would tell what it may not be told: user other than itself or a
// user it made, whatever the name (one answer for a name that exists and one
// that does not; the name is read by the user it names now), and a serial,
// as serial or as a device given by its S/N (AP Apartments v1.5, Block 12,
// D64-A). A radio address names a device the page shows, and stays.
func (r nameRule) checkParams(q map[string][]string, lq logQuery) error {
	if _, has := q["serial"]; has {
		return fail(http.StatusBadRequest, "bad serial: a scoped reader names a device by its radio address")
	}
	if lq.serial != "" {
		return fail(http.StatusBadRequest, "bad device %q: a scoped reader names a device by its radio address", lq.serial)
	}
	return nil
}

// checkUser refuses a user filter that names someone but the reader or a user
// it made, by id, with one answer for every other name, one that exists or not.
func (s *Server) checkUser(ctx context.Context, st *store.Store, r nameRule, lq logQuery) error {
	if lq.user == "" {
		return nil
	}
	id, ok, err := st.UserIDByName(ctx, lq.user)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok || !r.ids[id] {
		return fail(http.StatusBadRequest, "bad user %q: a scoped reader reads itself and the users it made", lq.user)
	}
	return nil
}
