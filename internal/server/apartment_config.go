// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A resident's settings runs (AP HouseSettings, Block 10a): the routes
// under /apartments/{id}/cubes/{cube}/config… run the handlers of the
// Cube's settings routes on the rooms of one apartment on one Cube. A run
// stays one per Cube and locks the whole of it (D6-A, D26-A).
//
// Two questions are kept apart. Which rooms a request is about is the
// route's set (cubeRooms, in the request's context; none on the Cube's own
// routes), for an unscoped caller too. What is left out of an answer is for
// a caller limited to apartments alone: everything that would tell it of
// other apartments' rooms, of other users, of the Cube's serial or of its
// radio budget. Where that is in doubt it is left out.

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/view"
)

// cubeRooms are the numbers of the rooms of one Cube that a request is
// about; nil for the whole Cube.
type cubeRooms map[uint8]bool

// has reports whether the room is one of them.
func (c cubeRooms) has(room uint8) bool { return c == nil || c[room] }

// cubeRoomsKey is the context key of the route's rooms.
const cubeRoomsKey ctxKey = iota + 200

// cubeRoomsOf are the rooms of the request's route, nil on a Cube's own.
func cubeRoomsOf(ctx context.Context) cubeRooms {
	c, _ := ctx.Value(cubeRoomsKey).(cubeRooms)
	return c
}

// limitedCaller reports whether the request's caller is limited to
// apartments, and so is not to be told what is the house's.
func limitedCaller(r *http.Request) bool { return principalOf(r).scoped() }

// apartmentCube finds the Cube the keyed part names among the apartment's
// rooms that the principal may see: not lost, of its scope, and shown by a
// Cube that is served and read. It returns no rooms where there is none.
func (s *Server) apartmentCube(p *principal, a store.Apartment, key string) (serial string, rooms cubeRooms, err error) {
	keys := map[string]string{}
	for _, ar := range a.Rooms {
		if ar.Lost || !roomScoped(p, ar.RoomUUID) {
			continue
		}
		k, ok := keys[ar.Cube]
		if !ok {
			if k, err = s.opts.Store.CubeKey(ar.Cube); err != nil {
				return "", nil, fail(http.StatusInternalServerError, "a Cube's key part not made")
			}
			keys[ar.Cube] = k
		}
		if !strings.EqualFold(k, key) {
			continue
		}
		rt := s.runtimeOfSerial(ar.Cube)
		if rt == nil {
			continue
		}
		md := rt.client.Snapshot().Metadata()
		if md == nil {
			continue
		}
		if _, ok := rt.hidden().Room(md, ar.RoomID); !ok {
			continue
		}
		if rooms == nil {
			serial, rooms = ar.Cube, cubeRooms{}
		}
		rooms[ar.RoomID] = true
	}
	return serial, rooms, nil
}

// resolveCube resolves a route of …/{id}/cubes/{cube}/… to its Cube's
// route, with the rooms the caller may see. A key no Cube has and a Cube
// that is none of the caller's answer alike.
func (s *Server) resolveCube(r *http.Request, p *principal) (*aptResolved, error) {
	a, err := s.apartmentFor(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	sn, rooms, err := s.apartmentCube(p, a, r.PathValue("cube"))
	if err != nil {
		return nil, err
	}
	if rooms == nil {
		return nil, noCube(r)
	}
	return &aptResolved{sn: sn, rooms: rooms, target: "cube:" + store.NormalSerial(sn)}, nil
}

// noCube is the refusal of a Cube that is none of the caller's, by the key
// it asked for.
func noCube(r *http.Request) error {
	return refuse(http.StatusNotFound, codeCubeUnknown, r.PathValue("cube"))
}

// runCube is the Cube of a settings route: by its serial on the Cube's own
// routes, where served asks for one that the server serves (servedCube);
// on an apartment's, the resolved one, whose serial no refusal names.
func (s *Server) runCube(r *http.Request, served bool) (*runtime, error) {
	if cubeRoomsOf(r.Context()) != nil {
		rt, err := s.cube(r)
		if err != nil {
			return nil, noCube(r)
		}
		return rt, nil
	}
	if served {
		return s.servedCube(r)
	}
	return s.cube(r)
}

// roomsStill asks again, under the locks a run starts with, that the rooms
// it will send to are still the route's: the route was resolved before the
// locks were waited for, and a stay may have ended since.
func (s *Server) roomsStill(r *http.Request, rooms []uint8) error {
	if cubeRoomsOf(r.Context()) == nil {
		return nil
	}
	changed := refuse(http.StatusConflict, codeConfigPlanChanged)
	p, ok := s.admittedNow(r.Context(), principalOf(r))
	if !ok || !p.has("configure") {
		return changed
	}
	a, err := s.apartmentFor(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return changed
	}
	_, now, err := s.apartmentCube(p, a, r.PathValue("cube"))
	if err != nil || now == nil || slices.ContainsFunc(rooms, func(n uint8) bool { return !now[n] }) {
		return changed
	}
	return nil
}

// limitedAnswers wraps a handler of the apartment's settings routes, so
// that no refusal tells a limited caller what is the house's.
func (s *Server) limitedAnswers(h func(http.ResponseWriter, *http.Request) error) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		err := h(w, r)
		if err == nil || !limitedCaller(r) {
			return err
		}
		return s.limitedRefusal(r, err)
	}
}

// limitedOwn are the refusals a limited caller is told as they are: those
// of its own request and of its own rooms. Beside them a capability it
// lacks (limitedRefusal), which only refuseCapability may refuse with.
var limitedOwn = []*errCode{
	codeRoomUnknown, codeDeviceUnknown, codeCubeUnknown,
	codeConfigNothingToSend, codeConfigRunNone, codeConfigPlanChanged,
	codeConfigFieldNotForRoom, codeConfigFieldNotForDevice, codeConfigMinAboveMax,
	codeTempInvalid, codeProgramDayInvalid, codeConfigOffsetInvalid, codeConfigWindowInvalid, codeConfigBoostInvalid,
	codeConfigValveInvalid, codeDecalcDayInvalid, codeConfigDecalcInvalid, codeConfigPercentInvalid,
	codeConfigNotEncodable,
	codeCubeNotConnectedYet, codeRoomNoThermostat, codeRoomThermostatUnplaced, codeStructureBusy,
}

// limitedRefusal is err as a limited caller is told it: a refusal of its
// own request as it is (limitedOwn, and a body that cannot be read, which
// has no code); a run or a restore that holds the Cube as the lock says it
// (checkUnlocked), naming nothing; whatever else, a store's error among
// them, as one refusal with its status and nothing of its text.
func (s *Server) limitedRefusal(r *http.Request, err error) error {
	status := http.StatusInternalServerError
	var he *httpError
	if errors.As(err, &he) {
		status = he.status
		var code errCode
		if he.code != nil {
			code = *he.code
		}
		switch code.name {
		case "capability_required", "capability_needs_2fa":
			return he
		case codeCubeOtherSerial.name:
			return refuse(http.StatusServiceUnavailable, codeCubeNotConnectedYet)
		case codeRestoreRunning.name, codeConfigRunRunning.name, codeConfigLocked.name:
			return lockedRefusal()
		case codeConfigBackupNotStored.name:
			out := codeConfigBackupNotStored.refusal(he.status)
			out.msg = "the backup before the settings run was not stored"
			return out
		case codeCommandTimedOut.name:
			out := codeCommandTimedOut.refusal(he.status)
			out.msg = "the request waited too long for the Cube"
			return out
		}
		if he.code == nil && status == http.StatusBadRequest ||
			slices.ContainsFunc(limitedOwn, func(c *errCode) bool { return c.name == code.name }) {
			return he
		}
	}
	s.log.Error("api: a settings request of an apartment failed", "path", r.URL.Path, "error", err)
	return &httpError{status: status, msg: "the request failed"}
}

// limitedOverview is GET …/config for a limited caller: no budget.
type limitedOverview struct {
	configOverview
	Budget *cubelan.Budget `json:"budget,omitempty"`
}

// limitedPlanView is POST …/config/plan for a limited caller: the cost of
// its change and how many rooms go now, no figure of the Cube (D24-A).
type limitedPlanView struct {
	configPlanView
	DutyCyclePct *int `json:"duty_cycle_pct,omitempty"`
	CeilingPct   *int `json:"ceiling_pct,omitempty"`
}

// limitedRunView is GET and DELETE …/config/run for a limited caller:
// nobody's name and no figure of the Cube; own says that its user started
// the run, which alone it may then abort, retry and undo (D25-A).
type limitedRunView struct {
	configRunView
	By         string          `json:"by,omitempty"`
	Budget     *cubelan.Budget `json:"budget,omitempty"`
	CeilingPct *int            `json:"ceiling_pct,omitempty"`
	Own        bool            `json:"own,omitempty"`
}

// noRunView is an apartment's answer where the Cube has no run of its
// rooms to show; locked says that a run holds the settings lock all the
// same.
type noRunView struct {
	State  string `json:"state"`
	Locked bool   `json:"locked,omitempty"`
}

// roomViews are the run's rooms of the set as GET …/config/run shows them:
// none of a restore, and no thermostat that is in a room outside the set
// now, as one moved since. A limited caller is shown only the thermostats
// that are in a room of the set, not one the Cube holds no more either, and
// a room as those alone make it.
func (run *configRun) roomViews(rt *runtime, set cubeRooms, limited bool) []any {
	out := []any{}
	if run.restore != nil {
		return out
	}
	hidden := rt.hidden()
	for _, u := range run.units {
		ru, ok := u.(*roomUnit)
		if !ok || !set.has(ru.room) {
			continue
		}
		x, ok := u.view(hidden)
		if !ok {
			continue
		}
		if v, ok := x.(runRoomView); ok && set != nil {
			v.Devices = slices.DeleteFunc(v.Devices, func(d runDeviceView) bool {
				now := rt.deviceRoom(d.RFAddress)
				return (limited || now != 0) && !set[now]
			})
			if len(v.Devices) == 0 {
				continue
			}
			if limited {
				v.State, v.Why = ru.stateOf(v.Devices)
			}
			x = v
		}
		out = append(out, x)
	}
	return out
}

// stateOf is the room's state and why as the thermostats shown make them.
func (u *roomUnit) stateOf(shown []runDeviceView) (string, string) {
	u.run.mu.Lock()
	defer u.run.mu.Unlock()
	var fields []*runField
	for _, d := range u.devices {
		if slices.ContainsFunc(shown, func(v runDeviceView) bool { return v.RFAddress == d.rf.String() }) {
			fields = append(fields, d.fields...)
		}
	}
	return aggregate(fields, u.waitWhy)
}

// withoutScopeWhy takes from the rooms of a run that is not the caller's
// that a room left its starter's apartments: it would tell of another user.
func withoutScopeWhy(rooms []any) {
	without := func(why *string) {
		if *why == whyScope {
			*why = ""
		}
	}
	for i, x := range rooms {
		v, ok := x.(runRoomView)
		if !ok {
			continue
		}
		without(&v.Why)
		for j := range v.Devices {
			without(&v.Devices[j].Why)
		}
		rooms[i] = v
	}
}

// startedBy reports whether the request's effective user started the run.
func (run *configRun) startedBy(r *http.Request) bool {
	id := run.user()
	return id != 0 && id == userIDOf(r)
}

// own reports whether a limited caller may treat the run as its own: its
// effective user started it, and the call comes through no integration, or
// through the identity that started the run, or nothing of the run lies
// outside the caller's whole scope (within). So a resident keeps its run
// when one of its rooms leaves; Retry and Undo leave that room out.
func (run *configRun) own(r *http.Request, rt *runtime) bool {
	if !run.startedBy(r) {
		return false
	}
	p := principalOf(r)
	if p.integration == nil && p.actsFor == nil {
		return true
	}
	if p.actsFor != nil && run.identityID != 0 && p.actsFor.ID == run.identityID {
		return true
	}
	return run.within(r, rt)
}

// within reports whether the run holds nothing of a room outside the
// caller's whole scope, all its apartments, that an abort would still stop
// (a run going on) or that it sent (a run over, for its retry and undo). It
// is asked of a call through an integration, which acts for a user who may
// have started a run of the whole Cube. A room left out of the run as
// outside its starter's apartments does not count.
func (run *configRun) within(r *http.Request, rt *runtime) bool {
	scope := principalOf(r).scope
	uuids, err := rt.roomUUIDs(r.Context())
	if scope == nil || err != nil {
		return false
	}
	live := run.live()
	counts := func(f *runField) bool {
		if live {
			return f.state == unitWaiting || !f.cutAt.IsZero()
		}
		return f.state != unitWaiting && f.state != unitUnsent && f.state != unitSkipped || !f.sentAt.IsZero() || f.partial
	}
	run.mu.Lock()
	defer run.mu.Unlock()
	for _, u := range run.units {
		ru, ok := u.(*roomUnit)
		if !ok {
			continue
		}
		if uuid := uuids[ru.room]; uuid != "" && scope.Reaches(uuid) {
			continue
		}
		counted, leftOut := false, false
		for _, f := range ru.fields {
			leftOut = leftOut || f.state == unitUnsent && f.why == whyScope
			counted = counted || counts(f)
		}
		if counted && !leftOut {
			return false
		}
	}
	return true
}

// mine reports whether a limited caller may abort, retry and undo the run:
// one of settings that is its own, with a room of the route in it.
func (run *configRun) mine(r *http.Request, rt *runtime) bool {
	return run != nil && run.restore == nil && len(run.roomViews(rt, cubeRoomsOf(r.Context()), false)) > 0 && run.own(r, rt)
}

// limitedWhy is why of a run as a limited caller is told it. A silent or
// unread device is said only where a room it is shown waits for one, and
// that the starter may not send only of its own run: else it would be
// another apartment's device, or another user.
func limitedWhy(why string, rooms []any, own bool) string {
	switch why {
	case whySilent, whyReading:
		if !slices.ContainsFunc(rooms, func(x any) bool { v, ok := x.(runRoomView); return ok && v.Why == why }) {
			return ""
		}
	case whyStarter:
		if !own {
			return ""
		}
	}
	return why
}

// labelledName is a room's or a device's name as GET …/apartments/{id}/rooms
// resolves it (labels), which a limited caller is shown instead of the one
// the Cube holds.
func labelledName(ctx context.Context, rt *runtime, room uint8, name string) string {
	r := view.Room{UID: rt.roomInfo()[room].UID, Name: name}
	labelsOf(ctx).labelRoom(rt, &r)
	return r.Name
}

func labelledDevice(ctx context.Context, rt *runtime, rf cube.RFAddress, name string) string {
	d := view.Device{RFAddress: rf.String(), Name: name}
	labelsOf(ctx).labelDevice(rt, &d)
	return d.Name
}

// deviceOfRooms is deviceOf on the rooms of a route: a serial number of a
// device outside them is as unknown as one no device has, so that it tells
// neither that the device is there nor its radio address.
func deviceOfRooms(rt *runtime, set cubeRooms, name string) (cube.RFAddress, error) {
	if set == nil || !deviceSerial.MatchString(name) {
		return deviceOf(rt, name)
	}
	unknown := refuse(http.StatusNotFound, codeDeviceUnknown, strings.ToUpper(name))
	rf, ok := rt.client.Snapshot().BySerial(name)
	if !ok || rt.hidden()[rf] {
		return 0, unknown
	}
	if room := rt.deviceRoom(rf.String()); room == 0 || !set[room] {
		return 0, unknown
	}
	return rf, nil
}
