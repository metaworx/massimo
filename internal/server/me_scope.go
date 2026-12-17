// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// What a user is told of its own scope and stays (AP Apartments v1.4, Block
// 9, part 9d; D45-A, D51; docs/api-v1.md "A scoped user"): the fields
// scope, scope_until, has_stays and time_zone of GET /api/v1/me, and GET
// /api/v1/me/stays, the user's own stays of any date.
//
//   - The scope is the principal's (principal.scope), read once for the
//     request at the server's clock, or by the sign-in for its own answer;
//     a call through an integration shows the call's, the intersection of
//     the scopes it carries.
//   - An apartment is listed only where the apartment's own routes would
//     answer for it (apartmentScoped), with only the rooms they would list:
//     none lost, none hidden, none of a Cube that is not read; what they
//     strip is never named here (the rooms are uids, no serial, Cube or
//     number).
//   - A stay is shown in the zone of its apartment: its dates are local
//     times there (D51-E), so each entry names the zone. A stay of a removed
//     apartment has no apartment to name and is shown with its dates alone.

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/view"
)

// meScope is a scoped caller's scope in GET /api/v1/me.
type meScope struct {
	// Apartments are the apartments the caller's stays hold now, the
	// scope's apartments the view answers for, by key.
	Apartments []meScopeApartment `json:"apartments"`
}

// meScopeApartment is an apartment of a scope.
type meScopeApartment struct {
	UID string `json:"uid"`
	Key string `json:"key"`
	// Name is the apartment's name in the caller's language, as its view
	// gives it.
	Name string `json:"name"`
	// TimeZone is the zone its stays' dates are read in.
	TimeZone string `json:"time_zone"`
	// Rooms are the uids of the rooms of the scope that the apartment's
	// view lists.
	Rooms []string `json:"rooms"`
}

// serverZoneName is the server's time zone as the setting gives it, the
// system's where it names none.
func (s *Server) serverZoneName(ctx context.Context) string {
	if _, name := s.opts.Store.ServerZone(ctx); name != "" {
		return name
	}
	return s.systemZone()
}

// fillScope sets the scope fields of the answer of a named caller.
func (s *Server) fillScope(ctx context.Context, p *principal, me *meView) error {
	me.TimeZone = s.serverZoneName(ctx)
	if !p.scoped() {
		return nil
	}
	if !p.scope.Until.IsZero() {
		until := p.scope.Until
		me.ScopeUntil = &until
	}
	// a call through an integration lists no stays (meStays), so tells of none
	me.HasStays = p.scope.HasStays && p.integration == nil && p.user.IntegrationID == 0
	sc := &meScope{Apartments: []meScopeApartment{}}
	ls := labelsOf(ctx)
	listed := map[string]map[string]bool{} // by Cube serial
	for _, sa := range p.scope.Apartments {
		a, ok, err := s.opts.Store.Apartment(ctx, sa.UUID)
		if err != nil {
			return userFail(err)
		}
		// an apartment that is gone since the scope was read, or whose
		// view is none, is left out as the view's routes leave it out
		if !ok || !apartmentScoped(p, a) {
			continue
		}
		zone := a.ZoneName
		if zone == "" {
			zone = s.systemZone()
		}
		v := meScopeApartment{UID: a.UUID, Key: a.Key, Name: ls.apartment(a.UUID, a.Name), TimeZone: zone, Rooms: []string{}}
		for _, ar := range a.Rooms {
			if ar.Lost || !roomScoped(p, ar.RoomUUID) {
				continue
			}
			uids, ok := listed[ar.Cube]
			if !ok {
				uids = s.listedRoomUIDs(ar.Cube)
				listed[ar.Cube] = uids
			}
			if uids[ar.RoomUUID] {
				v.Rooms = append(v.Rooms, ar.RoomUUID)
			}
		}
		sc.Apartments = append(sc.Apartments, v)
	}
	me.Scope = sc
	return nil
}

// listedRoomUIDs are the uids of the rooms the Cube's view lists, which the
// apartment's rooms route matches its rooms by (listedRooms); none for a
// Cube that is not served or not read yet.
func (s *Server) listedRoomUIDs(serial string) map[string]bool {
	rt := s.runtimeOfSerial(serial)
	if rt == nil {
		return nil
	}
	uids := map[string]bool{}
	for _, r := range s.listedRooms(rt, view.KindReal) {
		if r.UID != "" {
			uids[r.UID] = true
		}
	}
	return uids
}

// meStay is a stay of the caller in GET /api/v1/me/stays.
type meStay struct {
	ID string `json:"id"`
	// Apartment is the stay's apartment, null where it was removed.
	Apartment *meStayApartment `json:"apartment"`
	// TimeZone is the zone the dates are local times of, the apartment's
	// own or else the server's.
	TimeZone string `json:"time_zone"`
	// StartsLocal and EndsLocal are the stay's dates as local date-times of
	// TimeZone, YYYY-MM-DDTHH:MM, null for an open end; a stay with an end
	// alone starts at its creation. StartsAt and EndsAt are the same as
	// instants.
	StartsLocal *string    `json:"starts_local"`
	EndsLocal   *string    `json:"ends_local"`
	StartsAt    *time.Time `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
	// State is current, coming or past at the server's clock.
	State string `json:"state"`
}

// meStayApartment names the apartment of a stay and nothing of its rooms.
type meStayApartment struct {
	Key  string `json:"key"`
	Name string `json:"name"`
}

// meStays handles GET /api/v1/me/stays: the caller's own stays, of any date
// and in any apartment, by their start. Nobody but the caller's own are
// listed, whatever the caller's scope; a caller without any is answered the
// empty list. A caller that selfOf refuses, one that is no user of the store
// and a call through an integration, is refused as an own-account route is.
func (s *Server) meStays(w http.ResponseWriter, r *http.Request) error {
	p := principalOf(r)
	// Only a user's own call lists them: a call through an integration
	// would list the linked user's stays outside the call's scope.
	if !selfOf(p, p.user.Name) {
		refuseSelf(w, p)
		return nil
	}
	out := []meStay{}
	st, err := s.userStore()
	if err != nil {
		return err
	}
	stays, err := st.StaysOf(r.Context(), p.user.UUID)
	if err != nil {
		return userFail(err)
	}
	now := s.now()
	ls := labelsOf(r.Context())
	for _, us := range stays {
		zone := us.ZoneName
		if zone == "" {
			zone = s.systemZone()
		}
		v := meStay{ID: us.ID, TimeZone: zone, State: us.StateAt(now)}
		if !us.ApartmentRemoved {
			v.Apartment = &meStayApartment{Key: us.ApartmentKey, Name: ls.apartment(us.ApartmentUUID, us.ApartmentName)}
		}
		lo, hi := us.LocalRange()
		v.StartsLocal, v.EndsLocal = textOrNil(lo), textOrNil(hi)
		from, to := us.Instants()
		v.StartsAt, v.EndsAt = instantOrNil(from), instantOrNil(to)
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

func textOrNil(t string) *string {
	if strings.TrimSpace(t) == "" {
		return nil
	}
	return &t
}

func instantOrNil(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	u := t.UTC()
	return &u
}
