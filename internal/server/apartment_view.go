// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The apartment's view (AP Apartments v1.4, Block 7a): the routes of an
// apartment that stand for the Cube routes of its rooms and devices. A
// route is resolved, before its audit row and its command row are made, to
// the Cube route it stands for: the path's values sn and id (a room) or rf
// (a device) are set to the Cube's, so that the handler of that route runs
// as it is, with its queue, its budget, its confirmations, its
// Idempotency-Key and If-Match and its 404s of a hidden room or device,
// and the rows name the room or the device and its Cube, as the Cube's own
// route's do.

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/view"
)

// aptResolver resolves a request of an apartment's route, after its
// principal is known and before its audit row. It returns what the route
// stands for, or an error, which the route's own answer is (audited as the
// request is); a nil result with a nil error is a route that needs no
// binding of path values (the apartment's own read).
type aptResolver func(r *http.Request, p *principal) (*aptResolved, error)

// aptResolved is the Cube route an apartment's route stands for.
type aptResolved struct {
	sn     string           // the Cube's serial
	id     string           // the room's number, for a room's route
	rf     string           // the device's radio address, for a device's route
	target string           // the audit row's target: room:<n> or device:<serial>
	apt    *store.Apartment // the apartment read, for the handler
	rooms  cubeRooms        // the rooms of a Cube's settings route
}

// apartmentKey is the context key of the apartment a resolver read.
const apartmentKey ctxKey = iota + 100

// bind sets the request's path values to those of the Cube route; id
// replaces the apartment's, which the audit's target keeps as typed
// (pathTarget) except for the target set by the resolver.
func (a *aptResolved) bind(r *http.Request) {
	if a.sn != "" {
		r.SetPathValue("sn", a.sn)
	}
	if a.id != "" {
		r.SetPathValue("id", a.id)
	}
	if a.rf != "" {
		r.SetPathValue("rf", a.rf)
	}
}

// apartmentScoped says whether the principal may see the apartment: an
// unscoped one, which the register wrapper has asked for apartments, sees
// every apartment; a scoped one (Block 9, part 9c) only an apartment of its
// scope that holds one of its rooms. Where the apartment is outside the
// scope the caller answers as for an apartment that does not exist.
func apartmentScoped(p *principal, a store.Apartment) bool {
	if !p.scoped() {
		return true
	}
	return slices.ContainsFunc(p.scope.Apartments, func(sa store.ScopeApartment) bool { return sa.UUID == a.UUID }) &&
		slices.ContainsFunc(a.Rooms, func(ar store.ApartmentRoom) bool { return !ar.Lost && p.scope.Reaches(ar.RoomUUID) })
}

// roomScoped says whether the principal may reach the room by its uuid: an
// unscoped one every room, a scoped one the rooms of its scope. The rooms
// decide, not the apartments: a copy of a maker's scope may hold rooms no
// live apartment holds.
func roomScoped(p *principal, roomUUID string) bool {
	return !p.scoped() || p.scope.Reaches(roomUUID)
}

// refuseApartments answers a request that lacks the capability apartments
// beside the route's own, as authorize answers a missing capability.
func (s *Server) refuseApartments(w http.ResponseWriter, p *principal) {
	if p.integration != nil {
		writeJSON(w, http.StatusForbidden, map[string]any{"error": capabilityRequired("apartments"), "code": codeForbidden.name})
		return
	}
	writeRefusal(w, refuseCapability(p, "apartments", refuse(http.StatusForbidden, codeCapabilityRequired, "apartments")))
}

// apartmentFor reads the apartment ref names, a key or a uid; one unknown,
// or outside the principal's scope, is 404 apartment_unknown.
func (s *Server) apartmentFor(ctx context.Context, p *principal, ref string) (store.Apartment, error) {
	st, err := s.userStore()
	if err != nil {
		return store.Apartment{}, err
	}
	a, ok, err := st.Apartment(ctx, ref)
	if err != nil {
		return store.Apartment{}, userFail(err)
	}
	if !ok || !apartmentScoped(p, a) {
		return store.Apartment{}, refuse(http.StatusNotFound, codeApartmentUnknown, ref)
	}
	return a, nil
}

// runtimeOfSerial is the runtime of the Cube with the serial, nil for none.
func (s *Server) runtimeOfSerial(serial string) *runtime {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cubes[strings.ToLower(serial)]
}

// resolveRoom resolves a route of …/{id}/rooms/{room_uid}/… to its Cube's
// route of the room: a room the apartment does not hold, one lost, and one
// of a Cube the server does not serve are 404 apartment_room_absent. A
// hidden room is the Cube route's own 404.
func (s *Server) resolveRoom(r *http.Request, p *principal) (*aptResolved, error) {
	ref, uid := r.PathValue("id"), strings.ToLower(r.PathValue("room_uid"))
	a, err := s.apartmentFor(r.Context(), p, ref)
	if err != nil {
		return nil, err
	}
	absent := refuse(http.StatusNotFound, codeApartmentRoomAbsent, r.PathValue("room_uid"))
	for _, ar := range a.Rooms {
		if ar.RoomUUID != uid || ar.Lost || !roomScoped(p, ar.RoomUUID) {
			continue
		}
		rt := s.runtimeOfSerial(ar.Cube)
		if rt == nil {
			break
		}
		// A hidden room, or one of a Cube not read yet, is as absent as one
		// the apartment does not hold: the same code and text, and no number.
		if md := rt.client.Snapshot().Metadata(); md == nil {
			break
		} else if _, ok := rt.hidden().Room(md, ar.RoomID); !ok {
			break
		}
		n := strconv.Itoa(int(ar.RoomID))
		return &aptResolved{sn: ar.Cube, id: n, target: "room:" + n}, nil
	}
	return nil, absent
}

// resolveDevice resolves a route of …/{id}/devices/{device_uid}/… to its
// Cube's route of the device: the uuid of a live life of a device that is
// in a room of the apartment; any other, a device of another apartment or
// in no room among them, is 404 device_unknown.
func (s *Server) resolveDevice(r *http.Request, p *principal) (*aptResolved, error) {
	ref, uid := r.PathValue("id"), r.PathValue("device_uid")
	a, err := s.apartmentFor(r.Context(), p, ref)
	if err != nil {
		return nil, err
	}
	unknown := refuse(http.StatusNotFound, codeDeviceUnknown, uid)
	st := s.opts.Store
	d, ok, err := st.DeviceByUUID(r.Context(), uid)
	if err != nil {
		return nil, userFail(err)
	}
	if !ok || d.EndedAt != "" || d.MergedInto != 0 || d.RoomID == 0 {
		return nil, unknown
	}
	room, ok, err := st.RoomByRowID(r.Context(), d.RoomID)
	if err != nil {
		return nil, userFail(err)
	}
	if !ok {
		return nil, unknown
	}
	for _, ar := range a.Rooms {
		if ar.RoomUUID != room.UUID || ar.Lost || !roomScoped(p, ar.RoomUUID) {
			continue
		}
		rt := s.runtimeOfSerial(ar.Cube)
		if rt == nil || rt.storeID.Load() != d.CubeID {
			break
		}
		// A device the Cube does not hold, holds in another room, or hides
		// is as unknown as a uid no life has (and so is one of a Cube not
		// read yet): the same code and text, and no radio address.
		rf, err := cube.ParseRFAddress(d.RFAddress)
		if err != nil {
			break
		}
		if c := rt.client.Snapshot().Config(rf); c == nil || rt.hidden()[rf] || c.RoomID != ar.RoomID {
			break
		}
		return &aptResolved{sn: ar.Cube, rf: d.RFAddress, target: s.deviceTarget(ar.Cube, d.RFAddress)}, nil
	}
	return nil, unknown
}

// resolveApartment is the resolver of the routes that bind nothing: the
// apartment is read, and a missing one refused, before the audit row.
func (s *Server) resolveApartment(r *http.Request, p *principal) (*aptResolved, error) {
	a, err := s.apartmentFor(r.Context(), p, r.PathValue("id"))
	if err != nil {
		return nil, err
	}
	return &aptResolved{apt: &a}, nil
}

// apartmentViewRoom is a room of the apartment's view: the Cube's own view
// of the room, with the Cube's keyed part, which names the Cube without
// its serial or name (D13, P2), and whether the connection to that Cube
// is lost.
type apartmentViewRoom struct {
	view.Room
	// Cube is the keyed part of the room's Cube: 12 hexadecimal digits.
	Cube string `json:"cube"`
	// Connected is false while the connection to the room's Cube is lost; a
	// reconnect on purpose does not show.
	Connected bool `json:"connected"`
}

// getApartmentRooms handles GET /apartments/{id}/rooms: the rooms the
// apartment holds, as GET /cubes/{sn}/rooms shows them, in the
// apartment's order (Cube, room number), each with its Cube's key. A room
// lost or hidden, or of a Cube not read since the server's start, is not
// in the answer; one of a Cube lost since is, not connected. The names
// are resolved to the caller's language as the Cube's own view does.
func (s *Server) getApartmentRooms(w http.ResponseWriter, r *http.Request) error {
	a, _ := r.Context().Value(apartmentKey).(*store.Apartment)
	if a == nil {
		return fail(http.StatusInternalServerError, "the apartment was not resolved")
	}
	kind, err := kindOf(r)
	if err != nil {
		return err
	}
	ls := labelsOf(r.Context())
	out := []apartmentViewRoom{}
	var rt *runtime
	var rooms []view.Room
	var key, cur string
	p := principalOf(r)
	for _, ar := range a.Rooms {
		if ar.Lost || !roomScoped(p, ar.RoomUUID) {
			continue
		}
		if ar.Cube != cur {
			cur, rt, rooms, key = ar.Cube, s.runtimeOfSerial(ar.Cube), nil, ""
			if rt != nil {
				rooms = s.roomsOf(rt, kind)
				ls.labelRooms(rt, rooms)
				if key, err = s.opts.Store.CubeKey(ar.Cube); err != nil {
					return fail(http.StatusInternalServerError, "a Cube's key part not made: %v", err)
				}
			}
		}
		for _, room := range rooms {
			if room.UID == ar.RoomUUID {
				if p.scoped() {
					room = scopedRoom(room)
				}
				out = append(out, apartmentViewRoom{Room: room, Cube: key, Connected: !rt.client.Lost()})
				break
			}
		}
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}
