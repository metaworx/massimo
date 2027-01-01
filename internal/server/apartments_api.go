// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The apartments (docs/api-v1.md, "Apartments: /api/v1/apartments"; AP
// Apartments v1.4, Block 4; docs/store.md, migration 0402): an apartment
// is a name and a short key, the rooms that belong to it and the users
// that stay in it, each stay a row with its dates, local date-times that
// are read in the apartment's zone (D51-E): its own, else the server's
// setting server.time_zone. Every route needs the
// capability apartments, which only the owner holds by default and no
// integration may; the three stay routes are registered with guests, which a
// scoped maker holds (stay_maker.go), and give an unscoped holder of
// apartments as before:
//
//	GET, POST    /api/v1/apartments
//	GET, PUT, DELETE  /api/v1/apartments/{id}                       {id}: the key or the uuid
//	PUT, DELETE  /api/v1/apartments/{id}/rooms/{room_uid}
//	PUT, DELETE  /api/v1/apartments/{id}/units/{unit_uid}       (apartment_units_api.go)
//	POST         /api/v1/apartments/{id}/users/{name}/stays
//	PUT, DELETE  /api/v1/apartments/{id}/users/{name}/stays/{stay}
//
// A stay gives a user a scope that every request enforces and a log window
// (AP Apartments v1.5, Block 12): the guard of Block 4 (Q5-A), which answered
// the three stay routes 501 scope_not_enforced, is lifted, and each write
// nudges the streams (streamNudge) so that a stream whose scope or whose
// until changed ends at once. A stay is refused for an owner, who is never scoped, and for an
// integration's user, who takes the scope of its linked user.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// apartmentRoomView is a room an apartment holds, by the room's uid. A
// room that no live room answers to is lost: it names no Cube and no
// number, and taking it out of the apartment is all that is left to do.
type apartmentRoomView struct {
	RoomUID string `json:"room_uid"`
	// Name is the room's name on its Cube, "" for a lost room and for a Cube
	// that is not connected: the page names the room by it, as a reader
	// without the capability read cannot ask the Cubes.
	Name      string    `json:"name"`
	Cube      string    `json:"cube,omitempty"`
	RoomID    *int      `json:"room_id,omitempty"`
	Lost      bool      `json:"lost"`
	CreatedAt time.Time `json:"created_at"`
}

// stayView is a stay as the API answers it: its id, the user (by name,
// and by uid, which stays where the user is gone and the stay is shown
// lost), the local date-times (absent for none; YYYY-MM-DDTHH:MM in the
// apartment's zone) and its state now: current, coming or past.
type stayView struct {
	ID           string    `json:"id"`
	Apartment    string    `json:"apartment"`
	ApartmentUID string    `json:"apartment_uid"`
	User         string    `json:"user,omitempty"`
	UserUID      string    `json:"user_uid"`
	UserLost     bool      `json:"user_lost"`
	StartsLocal  string    `json:"starts_local,omitempty"`
	EndsLocal    string    `json:"ends_local,omitempty"`
	State        string    `json:"state"`
	CreatedAt    time.Time `json:"created_at"`
}

// apartmentView is an apartment as the list answers it: the rooms, those
// lost counted and last, and the number of stays that are current and
// coming. The answer for one apartment adds its stays (apartmentDetail).
type apartmentView struct {
	UID  string `json:"uid"`
	Key  string `json:"key"`
	Name string `json:"name"`
	// StoredName is the name the apartment holds itself, where Name is
	// resolved to a label (AP Apartments v1.4, Block 5).
	StoredName string              `json:"stored_name"`
	Rooms      []apartmentRoomView `json:"rooms"`
	RoomsLost  int                 `json:"rooms_lost"`
	// Units are the apartment's heating units that the caller sees, and
	// those lost (apartment_units_api.go).
	Units        []apartmentUnitView `json:"units"`
	CurrentStays int                 `json:"current_stays"`
	ComingStays  int                 `json:"coming_stays"`
	CreatedAt    time.Time           `json:"created_at"`
	UpdatedAt    time.Time           `json:"updated_at"`
	// TimeZone is the zone the stays' dates are read in, and TimeZoneSource
	// whose it is: "apartment" (its own field), or "server" (the setting
	// server.time_zone, else the system's). The page shows both without
	// asking the settings.
	TimeZone       string `json:"time_zone"`
	TimeZoneSource string `json:"time_zone_source"`
	// TimeZoneMismatch is present where the zone in use disagrees with the
	// stored time-zone rules of the apartment's Cube.
	TimeZoneMismatch *zoneMismatch `json:"time_zone_mismatch,omitempty"`
}

// zoneMismatch is the hint that the apartment's zone disagrees with its
// Cube's last rules: the Cube, by its serial, and its rules' names.
type zoneMismatch struct {
	Cube  string `json:"cube"`
	Rules string `json:"rules"`
}

// apartmentDetail is apartmentView with the apartment's stays, those past
// too, by their start.
type apartmentDetail struct {
	apartmentView
	Stays []stayView `json:"stays"`
}

func viewStay(st store.Stay, now time.Time) stayView {
	return stayView{ID: st.ID, Apartment: st.ApartmentKey, ApartmentUID: st.ApartmentUUID, User: st.User, UserUID: st.UserUUID, UserLost: st.UserLost,
		StartsLocal: st.StartsLocal, EndsLocal: st.EndsLocal, State: st.StateAt(now), CreatedAt: st.CreatedAt}
}

// mismatchDays is how far ahead the zone check looks.
const mismatchDays = 366

// checkZone reports the first disagreement of the apartment's zone with the
// stored rules of its Cube over the coming 366 days, nil for none, and for
// an apartment without a Cube or rules: the rules are only a check. They
// disagree where the two have another offset from UTC at an instant: 00:00
// and 12:00 UTC of each day from now, and a second before and after each
// switch of the Cube's rules.
func checkZone(a store.Apartment, now time.Time) *zoneMismatch {
	if a.CubeRules == nil || a.Zone == nil {
		return nil
	}
	rules := a.CubeRules.Config()
	differ := func(t time.Time) bool {
		_, off := t.In(a.Zone).Zone()
		return time.Duration(off)*time.Second != rules.Offset(t)
	}
	hint := &zoneMismatch{Cube: a.CubeSerial, Rules: a.CubeRules.Names()}
	day := now.UTC().Truncate(24 * time.Hour)
	for d := range mismatchDays + 1 {
		for _, h := range []time.Duration{0, 12 * time.Hour} {
			if t := day.AddDate(0, 0, d).Add(h); !t.Before(now) && differ(t) {
				return hint
			}
		}
	}
	end := now.AddDate(0, 0, mismatchDays)
	for at, n := end, 0; n < 8; n++ {
		sw, ok := rules.LastSwitch(at)
		if !ok || sw.Before(now) {
			break
		}
		if differ(sw.Add(-time.Second)) || differ(sw.Add(time.Second)) {
			return hint
		}
		at = sw.Add(-time.Second)
	}
	return nil
}

// viewApartment is an apartment as the answers show it, its rooms by name
// from the Cubes that are connected.
func (s *Server) viewApartment(ctx context.Context, a store.Apartment, now time.Time) apartmentView {
	ls := labelsOf(ctx)
	zone := a.ZoneName
	if zone == "" {
		zone = s.systemZone() // the setting is missing: the system's, source "system"
	}
	v := apartmentView{UID: a.UUID, Key: a.Key, Name: ls.apartment(a.UUID, a.Name), StoredName: a.Name, Rooms: []apartmentRoomView{}, Units: []apartmentUnitView{}, RoomsLost: a.LostRooms(), CurrentStays: a.Current, ComingStays: a.Coming,
		CreatedAt: a.CreatedAt, UpdatedAt: a.UpdatedAt, TimeZone: zone, TimeZoneSource: a.ZoneSource, TimeZoneMismatch: checkZone(a, now)}
	for _, r := range a.Rooms {
		rv := apartmentRoomView{RoomUID: r.RoomUUID, Cube: r.Cube, Lost: r.Lost, CreatedAt: r.CreatedAt}
		if !r.Lost {
			n := int(r.RoomID)
			rv.RoomID = &n
			s.mu.RLock()
			rt := s.cubes[strings.ToLower(r.Cube)]
			s.mu.RUnlock()
			if rt != nil {
				rv.Name = ls.room(r.RoomUUID, roomName(rt, r.RoomID))
			}
		}
		v.Rooms = append(v.Rooms, rv)
	}
	return v
}

// writeApartment answers one apartment: apartmentDetailOf with the units the
// request's caller sees.
func (s *Server) writeApartment(w http.ResponseWriter, r *http.Request, status int, a store.Apartment, now time.Time) error {
	d := s.apartmentDetailOf(r.Context(), a, now)
	var err error
	if d.Units, err = s.apartmentUnitViews(r, s.newUnitViewer(principalOf(r)), a); err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	writeJSON(w, status, d)
	return nil
}

// apartmentDetailOf is an apartment with its stays, and counts the ones current
// and coming of a user that is not lost, as Apartments counts them.
func (s *Server) apartmentDetailOf(ctx context.Context, a store.Apartment, now time.Time) apartmentDetail {
	v := s.viewApartment(ctx, a, now)
	d := apartmentDetail{Stays: []stayView{}}
	v.CurrentStays, v.ComingStays = 0, 0
	for _, st := range a.Stays {
		d.Stays = append(d.Stays, viewStay(st, now))
		if st.UserLost {
			continue
		}
		switch st.StateAt(now) {
		case store.StayCurrent:
			v.CurrentStays++
		case store.StayComing:
			v.ComingStays++
		}
	}
	d.apartmentView = v
	return d
}

// apartmentSubject names an apartment in the audit's row, its own zone
// where it has one.
func apartmentSubject(a store.Apartment) map[string]any {
	m := map[string]any{"uuid": a.UUID, "key": a.Key, "name": a.Name}
	if a.TimeZone != "" {
		m["time_zone"] = a.TimeZone
	}
	return m
}

// staySubject names a stay in the audit's row: the apartment, the user and
// the dates as they are then, local date-times of the apartment's zone.
func staySubject(apartment, user string, st store.Stay) map[string]any {
	m := map[string]any{"apartment": apartment, "user": user, "stay": st.ID}
	if st.StartsLocal != "" {
		m["starts_local"] = st.StartsLocal
	}
	if st.EndsLocal != "" {
		m["ends_local"] = st.EndsLocal
	}
	return m
}

// reservedKey is the one apartment key that cannot be given: the path
// /api/v1/apartments/events is Block 19's (AP Apartments v1.6, Block 13).
const reservedKey = "events"

// reservedApartmentKey reports whether key is reservedKey as the store would
// normalise it.
func reservedApartmentKey(key string) bool {
	return strings.ToLower(strings.TrimSpace(key)) == reservedKey
}

// apartmentFail maps the store's errors of the apartments to a refusal.
func apartmentFail(err error, ref, user string) error {
	text := strings.TrimPrefix(err.Error(), "store: ")
	switch {
	case errors.Is(err, store.ErrNoApartment):
		return refuse(http.StatusNotFound, codeApartmentUnknown, ref)
	case errors.Is(err, store.ErrApartmentExists):
		return refuse(http.StatusConflict, codeApartmentKeyTaken, ref)
	case errors.Is(err, store.ErrBadApartment), errors.Is(err, store.ErrBadStay), errors.Is(err, store.ErrBadZone):
		return fail(http.StatusBadRequest, "%s", text)
	case errors.Is(err, store.ErrNoRoom):
		return refuse(http.StatusNotFound, codeApartmentRoomUnknown, ref)
	case errors.Is(err, store.ErrApartmentRoomMissing):
		return refuse(http.StatusNotFound, codeApartmentRoomAbsent, ref)
	case errors.Is(err, store.ErrNoStay):
		return refuse(http.StatusNotFound, codeStayUnknown, ref, user)
	case errors.Is(err, store.ErrStayOverlap):
		return refuse(http.StatusConflict, codeStayOverlap, user)
	case errors.Is(err, store.ErrStayPast):
		return refuse(http.StatusConflict, codeStayPast)
	}
	return userFail(err) // an unknown user among them
}

// apartmentRequest is the body of POST /api/v1/apartments and PUT
// /api/v1/apartments/{id}: in a PUT a field left out stays as it is, the
// key too, which may change. TimeZone is the apartment's own zone, a name
// Go loads or a fixed offset, "" or null for none: the server's applies.
type apartmentRequest struct {
	Key  *string `json:"key"`
	Name *string `json:"name"`
	// TimeZone is kept raw, so that null (none) and a field left out (as it
	// is) differ.
	TimeZone json.RawMessage `json:"time_zone"`
}

// zone reads the zone of a request: the zone trimmed, "" for none (null or
// ""), and whether the request gave the field at all; a zone that does not
// load or is no string is refused.
func (req apartmentRequest) zone() (value string, given bool, err error) {
	if len(req.TimeZone) == 0 {
		return "", false, nil
	}
	if string(req.TimeZone) == "null" {
		return "", true, nil
	}
	if json.Unmarshal(req.TimeZone, &value) != nil {
		return "", false, fail(http.StatusBadRequest, "time_zone: want a zone's name such as Europe/Zurich, or an offset such as +01:00, as a string, or null for none")
	}
	if value = strings.TrimSpace(value); value == "" {
		return "", true, nil
	}
	if _, err := store.ParseZone(value); err != nil {
		return "", false, refuse(http.StatusBadRequest, codeApartmentZoneBad, value)
	}
	return value, true, nil
}

// listApartments handles GET /api/v1/apartments: every apartment, by key.
func (s *Server) listApartments(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	list, err := st.Apartments(r.Context())
	if err != nil {
		return userFail(err)
	}
	out := []apartmentView{}
	now := st.Now()
	viewer := s.newUnitViewer(principalOf(r))
	for _, a := range list {
		v := s.viewApartment(r.Context(), a, now)
		if v.Units, err = s.apartmentUnitViews(r, viewer, a); err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// getApartment handles GET /api/v1/apartments/{id}: the apartment with its
// rooms and all its stays, those past too.
func (s *Server) getApartment(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	ref := r.PathValue("id")
	a, ok, err := st.Apartment(r.Context(), ref)
	if err != nil {
		return userFail(err)
	}
	if !ok {
		return refuse(http.StatusNotFound, codeApartmentUnknown, ref)
	}
	return s.writeApartment(w, r, http.StatusOK, a, st.Now())
}

// postApartment handles POST /api/v1/apartments: a new apartment, its key
// needed.
func (s *Server) postApartment(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	var req apartmentRequest
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	if req.Key == nil {
		return fail(http.StatusBadRequest, "a key is needed")
	}
	zone, _, err := req.zone()
	if err != nil {
		return err
	}
	if reservedApartmentKey(*req.Key) {
		return refuse(http.StatusBadRequest, codeApartmentKeyReserved, reservedKey)
	}
	want := store.Apartment{Key: *req.Key, TimeZone: zone}
	if req.Name != nil {
		want.Name = *req.Name
	}
	auditTarget(r, "apartment:"+strings.ToLower(strings.TrimSpace(want.Key)))
	a, err := st.AddApartment(r.Context(), want, principalOf(r).userID())
	if err != nil {
		return apartmentFail(err, strings.ToLower(strings.TrimSpace(want.Key)), "")
	}
	auditSubject(r, apartmentSubject(a))
	s.log.Info("apartment added", "apartment", a.Key, "time_zone", a.TimeZone, "remote", s.clientIP(r))
	return s.writeApartment(w, r, http.StatusCreated, a, st.Now())
}

// putApartment handles PUT /api/v1/apartments/{id}: the fields given
// changed.
func (s *Server) putApartment(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	ref := r.PathValue("id")
	var req apartmentRequest
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	zone, zoneGiven, err := req.zone()
	if err != nil {
		return err
	}
	var before store.Apartment
	a, err := st.UpdateApartment(r.Context(), ref, func(a *store.Apartment) error {
		before = *a
		if req.Key != nil {
			// one that has the key already keeps it
			if reservedApartmentKey(*req.Key) && a.Key != reservedKey {
				return refuse(http.StatusBadRequest, codeApartmentKeyReserved, reservedKey)
			}
			a.Key = *req.Key
		}
		if req.Name != nil {
			a.Name = *req.Name
		}
		if zoneGiven {
			a.TimeZone = zone
		}
		return nil
	}, principalOf(r).userID())
	if err != nil {
		key := ref
		if req.Key != nil {
			key = *req.Key
		}
		return apartmentFail(err, key, "")
	}
	if a.Key != before.Key {
		auditChange(r, "key", before.Key, a.Key)
	}
	if a.Name != before.Name {
		auditChange(r, "name", before.Name, a.Name)
	}
	if a.TimeZone != before.TimeZone {
		auditChange(r, "time_zone", before.TimeZone, a.TimeZone)
		s.proxyAlert(r.Context(), proxyAlertStay) // the zone moves the stays' dates: a past one may be current again
		s.streamNudge.nudge()                     // and the scope's until of the streams of its users
	}
	auditTarget(r, "apartment:"+a.Key)
	auditSubject(r, apartmentSubject(a))
	s.log.Info("apartment changed", "apartment", a.Key, "time_zone", a.TimeZone, "remote", s.clientIP(r))
	return s.writeApartment(w, r, http.StatusOK, a, st.Now())
}

// deleteApartment handles DELETE /api/v1/apartments/{id}: the apartment
// removed, its key free again; its stays keep their dates.
func (s *Server) deleteApartment(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	ref := r.PathValue("id")
	a, err := st.DeleteApartment(r.Context(), ref, principalOf(r).userID())
	if err != nil {
		return apartmentFail(err, ref, "")
	}
	auditTarget(r, "apartment:"+a.Key)
	auditSubject(r, apartmentSubject(a))
	s.log.Info("apartment removed", "apartment", a.Key, "remote", s.clientIP(r))
	s.streamNudge.nudge()                     // its streams end at once
	s.proxyAlert(r.Context(), proxyAlertStay) // its users went with it
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "key": a.Key, "uid": a.UUID})
	return nil
}

// putApartmentRoom handles PUT /api/v1/apartments/{id}/rooms/{room_uid}:
// the room put into the apartment; one in it is no change.
func (s *Server) putApartmentRoom(w http.ResponseWriter, r *http.Request) error {
	return s.apartmentRoom(w, r, true)
}

// deleteApartmentRoom handles DELETE /api/v1/apartments/{id}/rooms/{room_uid}:
// the room taken out, a lost one too.
func (s *Server) deleteApartmentRoom(w http.ResponseWriter, r *http.Request) error {
	return s.apartmentRoom(w, r, false)
}

func (s *Server) apartmentRoom(w http.ResponseWriter, r *http.Request, add bool) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	ref, room := r.PathValue("id"), strings.ToLower(r.PathValue("room_uid"))
	var a store.Apartment
	if add {
		a, err = st.AddApartmentRoom(r.Context(), ref, room, principalOf(r).userID())
	} else {
		a, err = st.RemoveApartmentRoom(r.Context(), ref, room, principalOf(r).userID())
	}
	if err != nil {
		if errors.Is(err, store.ErrNoApartment) {
			return apartmentFail(err, ref, "")
		}
		return apartmentFail(err, room, "")
	}
	auditTarget(r, "apartment:"+a.Key)
	subject := apartmentSubject(a)
	subject["room"] = room
	auditSubject(r, subject)
	s.log.Info("apartment rooms changed", "apartment", a.Key, "room", room, "added", add, "remote", s.clientIP(r))
	s.streamNudge.nudge() // its streams end at once
	return s.writeApartment(w, r, http.StatusOK, a, st.Now())
}

// stayUser reads the user a stay is for: {name} is the user's login name or
// its uid, which stays when the user is renamed, and is the only way to a
// removed user, whose stays are listed lost; a stay route that only takes
// stays away (ending) reaches a user that is no longer in the file at
// all, by its uid. It refuses an owner, who is never scoped, and an
// integration's user, who takes its linked user's scope. The store is
// given the user's UUID.
func (s *Server) stayUser(r *http.Request, st *store.Store, ending bool) (store.User, error) {
	name := r.PathValue("name")
	u, ok, err := st.User(r.Context(), name)
	if err == nil && !ok && uuidShape.MatchString(strings.ToLower(name)) {
		if u, ok, err = st.UserByUID(r.Context(), name); err == nil && !ok && ending {
			uid := strings.ToLower(name)
			return store.User{UUID: uid, Name: uid}, nil
		}
	}
	if err != nil {
		return store.User{}, userFail(err)
	}
	if !ok {
		return store.User{}, refuse(http.StatusNotFound, codeUserNotFound)
	}
	if err := stayRefused(u); err != nil {
		return store.User{}, err
	}
	return u, nil
}

// stayRefused is the refusal of a user that takes no stay: an integration's,
// which takes its linked user's scope, and an owner, who is never scoped.
func stayRefused(u store.User) error {
	switch {
	case u.IntegrationID != 0:
		return refuse(http.StatusBadRequest, codeIntegrationUserUnscoped)
	case u.Role == store.RoleOwner:
		return refuse(http.StatusBadRequest, codeOwnerUnscoped)
	}
	return nil
}

// uuidShape is the form of a uid in a path.
var uuidShape = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// stayRequest is the body of the stay routes: both dates, local date-times
// of the apartment's zone as 2026-12-24T15:00, to the minute and with no
// zone; a date left out, null or "" is none. A PUT replaces both.
type stayRequest struct {
	StartsLocal *string `json:"starts_local"`
	EndsLocal   *string `json:"ends_local"`
}

// locals reads the dates of a stay.
func (req stayRequest) locals() (starts, ends string, err error) {
	read := func(name string, v *string) (string, error) {
		if v == nil || strings.TrimSpace(*v) == "" {
			return "", nil
		}
		t, err := store.CheckLocal(*v)
		if err != nil {
			return "", refuse(http.StatusBadRequest, codeStayLocalBad, name)
		}
		return t, nil
	}
	if starts, err = read("starts_local", req.StartsLocal); err != nil {
		return
	}
	ends, err = read("ends_local", req.EndsLocal)
	return
}

// postStay handles POST /api/v1/apartments/{id}/users/{name}/stays: a stay
// added.
func (s *Server) postStay(w http.ResponseWriter, r *http.Request) error {
	return s.stayWrite(w, r, "")
}

// putStay handles PUT /api/v1/apartments/{id}/users/{name}/stays/{stay}:
// the stay's dates replaced; it asks for the password where it grows.
func (s *Server) putStay(w http.ResponseWriter, r *http.Request) error {
	return s.stayWrite(w, r, r.PathValue("stay"))
}

func (s *Server) stayWrite(w http.ResponseWriter, r *http.Request, id string) error {
	if err := stayCapability(principalOf(r)); err != nil {
		return err
	}
	st, err := s.userStore()
	if err != nil {
		return err
	}
	ref := r.PathValue("id")
	p := principalOf(r)
	mk, err := s.stayMaker(r, st, ref)
	if err != nil {
		return err
	}
	var u store.User
	if mk != nil {
		if u = mk.user; stayRefused(u) != nil {
			return stayRefused(u)
		}
	} else if u, err = s.stayUser(r, st, false); err != nil {
		return err
	}
	var req stayRequest
	if err := decodeBody(r, &req); err != nil {
		return err
	}
	starts, ends, err := req.locals()
	if err != nil {
		return err
	}
	// the row a change replaces, which an end-only stay's start and the ask
	// read; none for a new stay, and none that is not the user's in this
	// apartment (the store answers it)
	var old *store.Stay
	if id != "" {
		rows, err := st.StaysOf(r.Context(), u.UUID)
		if err != nil {
			return userFail(err)
		}
		for i, row := range rows {
			if row.ID == id && stayIn(row.Stay, ref, mk) {
				old = &rows[i].Stay
			}
		}
	}
	if mk != nil {
		// an end-only stay starts at its row's creation, which a change keeps
		created := st.Now()
		if old != nil {
			created = old.CreatedAt
		}
		if err := mk.within(r.Context(), st, p, starts, ends, created); err != nil {
			return err
		}
	}
	// A stay gives access, so it asks for the password (D58-A), after the
	// refusals above and before anything is written, as PUT /api/v1/users
	// asks after its own: a new stay always, a change only where it grows.
	if old == nil || stayGrows(*old, starts, ends) {
		if err := s.asks(r, askGive); err != nil {
			return err
		}
	}
	by := p.userID()
	var stay store.Stay
	if id == "" {
		stay, err = st.AddStay(r.Context(), ref, u.UUID, starts, ends, by)
	} else {
		stay, err = st.SetStay(r.Context(), ref, u.UUID, id, starts, ends, by)
	}
	if err != nil {
		if errors.Is(err, store.ErrNoApartment) {
			return apartmentFail(err, ref, u.Name)
		}
		return apartmentFail(err, id, u.Name)
	}
	auditTarget(r, "apartment:"+stay.ApartmentKey)
	auditSubject(r, staySubject(stay.ApartmentKey, u.Name, stay))
	s.proxyAlert(r.Context(), proxyAlertStay) // a stay may make the first user of an apartment
	s.streamNudge.nudge()                     // the user's streams look at their scope again at once
	s.log.Info("stay saved", "apartment", stay.ApartmentKey, "user", u.Name, "stay", stay.ID, "remote", s.clientIP(r))
	status := http.StatusOK
	if id == "" {
		status = http.StatusCreated
	}
	writeJSON(w, status, viewStay(stay, st.Now()))
	return nil
}

// stayIn reports whether row is a stay of the apartment ref, a key or a
// uid, which a scoped maker has resolved to its scope's apartment.
func stayIn(row store.Stay, ref string, mk *makerStay) bool {
	if mk != nil {
		return row.ApartmentUUID == mk.apt.UUID
	}
	ref = strings.ToLower(strings.TrimSpace(ref))
	return row.ApartmentUUID == ref || row.ApartmentKey == ref
}

// stayGrows reports whether replacing the dates of old with starts and
// ends, local texts, makes the stay cover an instant it did not: an
// earlier start, a later end, an end removed, or a start removed that
// leaves it starting earlier (AP Apartments v1.4, D58-A). The two windows
// are the stay's own (Stay.Window), by its zone, an end-only stay
// starting at its row's creation; a change that only shrinks or keeps
// asks nothing.
func stayGrows(old store.Stay, starts, ends string) bool {
	next := old
	next.StartsLocal, next.EndsLocal = starts, ends
	oldLo, oldHi := old.Window()
	newLo, newHi := next.Window()
	return newLo.Before(oldLo) || newHi.After(oldHi)
}

// deleteStay handles DELETE /api/v1/apartments/{id}/users/{name}/stays/{stay}:
// a current stay is ended at now, a coming one deleted, a past one refused
// (409 stay_past) unless purge=true, which deletes it.
func (s *Server) deleteStay(w http.ResponseWriter, r *http.Request) error {
	if err := stayCapability(principalOf(r)); err != nil {
		return err
	}
	st, err := s.userStore()
	if err != nil {
		return err
	}
	ref, id := r.PathValue("id"), r.PathValue("stay")
	p := principalOf(r)
	mk, err := s.stayMaker(r, st, ref)
	if err != nil {
		return err
	}
	var u store.User
	if mk != nil {
		if u = mk.user; stayRefused(u) != nil {
			return stayRefused(u)
		}
	} else if u, err = s.stayUser(r, st, true); err != nil {
		return err
	}
	purge := false
	switch v := r.URL.Query().Get("purge"); v {
	case "", "false":
	case "true":
		purge = true
	default:
		return fail(http.StatusBadRequest, "purge is true or false")
	}
	if purge && mk != nil {
		// a purge takes a past stay out of the record: apartments' alone
		return refuseCapability(p, "apartments", refuse(http.StatusForbidden, codeCapabilityRequired, "apartments"))
	}
	stay, deleted, err := st.EndStay(r.Context(), ref, u.UUID, id, purge, principalOf(r).userID())
	if err != nil {
		if errors.Is(err, store.ErrNoApartment) {
			return apartmentFail(err, ref, u.Name)
		}
		return apartmentFail(err, id, u.Name)
	}
	auditTarget(r, "apartment:"+stay.ApartmentKey)
	auditSubject(r, staySubject(stay.ApartmentKey, u.Name, stay))
	s.proxyAlert(r.Context(), proxyAlertStay) // the last stay may have ended
	s.streamNudge.nudge()                     // the user's streams look at their scope again at once
	s.log.Info("stay ended", "apartment", stay.ApartmentKey, "user", u.Name, "stay", stay.ID, "deleted", deleted, "remote", s.clientIP(r))
	out := map[string]any{"ok": true, "deleted": deleted, "id": stay.ID}
	if !deleted {
		out["stay"] = viewStay(stay, st.Now())
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}
