// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// apartmentRig is a server with a store whose clock the test moves, an
// unserved Cube KEQ0000200 with two rooms, a user holding apartments, a
// manager that does not, and guests to stay; the guard of the stay routes
// is lifted with open.
type apartmentRig struct {
	*rig
	clock           *testkit.Clock
	keeper, manager string
	rooms           []store.Room
}

func startApartments(t *testing.T) apartmentRig {
	t.Helper()
	// a summer day with no change of the clocks within days of it, in
	// Europe/Zurich, the zone every rig starts from (TestMain)
	clock := testkit.NewClock(time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC))
	opts := storeOptionsAt(t, t.TempDir(), "secret", clock.Now)
	r := startServer(t, withOptions(opts))
	st := r.s.opts.Store
	ctx := t.Context()
	a := apartmentRig{rig: r, clock: clock}
	cube, err := st.AddCube(ctx, store.Cube{Serial: "KEQ0000200", Configured: true, Name: "second"}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if a.rooms, err = st.SyncRooms(ctx, cube.ID, []uint8{1, 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddRole(ctx, store.Role{Key: "keeper", Capabilities: []string{"read", "apartments"}}, 0); err != nil {
		t.Fatal(err)
	}
	a.keeper = userToken(t, st, "kay", "keeper")
	a.manager = userToken(t, st, "manny", store.RoleManager)
	for _, n := range []string{"bob", "carol"} {
		userToken(t, st, n, store.RoleGuest)
	}
	return a
}

// zurich is the zone of the rig's server (TestMain's systemZoneName).
var zurich = mustZone("Europe/Zurich")

func mustZone(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// localIn is the local date-time h hours from the rig's clock in the zone,
// as the stay routes take it.
func (a apartmentRig) localIn(h int, zone *time.Location) string {
	return a.clock.Now().Add(time.Duration(h) * time.Hour).In(zone).Format(store.LocalLayout)
}

// local is localIn the server's zone.
func (a apartmentRig) local(h int) string { return a.localIn(h, zurich) }

// stays reads the stays of the apartment casa, by their start.
func (a apartmentRig) stays(t *testing.T) []stayView {
	t.Helper()
	var d apartmentDetail
	if code := getJSON(t, a.ts, "secret", "/api/v1/apartments/casa", &d); code != 200 {
		t.Fatalf("casa: %d", code)
	}
	return d.Stays
}

func stayURL(name, stay string) string {
	u := "/api/v1/apartments/casa/users/" + name + "/stays"
	if stay != "" {
		u += "/" + stay
	}
	return u
}

// The capability apartments is the owner's, held by no integration and
// given to none of the roles a provider creates users with; every route
// needs it.
func TestApartmentsNeedTheCapability(t *testing.T) {
	t.Parallel()
	a := startApartments(t)
	if slices.Contains(integrationCeiling, "apartments") || !slices.Contains(adminCapabilities, "apartments") || !validCapability("apartments") {
		t.Fatal("apartments is in the integrations' ceiling, or not among the administrative capabilities")
	}
	for _, r := range []struct{ method, path, body string }{
		{"GET", "/api/v1/apartments", ""},
		{"POST", "/api/v1/apartments", `{"key": "casa"}`},
		{"GET", "/api/v1/apartments/casa", ""},
		{"PUT", "/api/v1/apartments/casa", `{"name": "x"}`},
		{"DELETE", "/api/v1/apartments/casa", ""},
		{"PUT", "/api/v1/apartments/casa/rooms/" + a.rooms[0].UUID, ""},
		{"DELETE", "/api/v1/apartments/casa/rooms/" + a.rooms[0].UUID, ""},
		{"POST", "/api/v1/apartments/casa/users/bob/stays", `{}`},
		{"PUT", "/api/v1/apartments/casa/users/bob/stays/x", `{}`},
		{"DELETE", "/api/v1/apartments/casa/users/bob/stays/x", ""},
	} {
		code, text := callAPI(t, a.ts, r.method, r.path, a.manager, r.body)
		if code != 403 || answerCode(text) != "capability_required" {
			t.Errorf("a manager, %s %s: %d %s", r.method, r.path, code, text)
		}
		if code, _ := callAPI(t, a.ts, r.method, r.path, "", r.body); code != 401 {
			t.Errorf("no key, %s %s: %d", r.method, r.path, code)
		}
	}
	// the refused requests are audited as the apartment they named, never as a room
	for _, row := range auditRows(t, a.ts, "secret", "?limit=200") {
		if strings.HasPrefix(row.Action, "apartment.") && strings.HasPrefix(row.Target, "room:") {
			t.Errorf("%s audited as %s", row.Action, row.Target)
		}
	}
	if code, text := callAPI(t, a.ts, "POST", "/api/v1/apartments", a.keeper, `{"key": "casa"}`); code != 201 {
		t.Fatalf("a keeper: %d %s", code, text)
	}
	// an integration may not hold it, whatever its maximum names
	_, key := registerHA(t, a.s.opts.Store, integrationCeiling)
	if rec := sendFrom(a.s, "GET", "/api/v1/apartments", "192.168.1.20:5000", key, ""); rec.Code != 403 {
		t.Errorf("an integration's key: %d %s", rec.Code, rec.Body.String())
	}
}

// The apartments: the key's rule, unique among the live, a removed key
// free again, addressed by key or uid; the rooms put in by uid, one that is
// none refused, a lost one shown and taken out; each change an audit row
// and a line of the log.
func TestApartmentsAPI(t *testing.T) {
	t.Parallel()
	a := startApartments(t)
	ts := a.ts
	code, text := callAPI(t, ts, "POST", "/api/v1/apartments", a.keeper, `{"key": " Casa ", "name": "Casa Esempio"}`)
	var d apartmentDetail
	if json.Unmarshal([]byte(text), &d); code != 201 || d.Key != "casa" || d.Name != "Casa Esempio" || len(d.Rooms) != 0 || d.Stays == nil || len(d.Stays) != 0 || d.UID == "" {
		t.Fatalf("add: %d %s", code, text)
	}
	for _, c := range []struct {
		name, body string
		want       int
	}{
		{"taken", `{"key": "casa"}`, 409},
		{"taken in capitals", `{"key": "CASA"}`, 409},
		{"starts with a digit", `{"key": "1x"}`, 400},
		{"empty", `{"key": ""}`, 400},
		{"no key", `{"name": "no key"}`, 400},
		{"unknown field", `{"key": "x", "nope": 1}`, 400},
		{"key too long", `{"key": "` + strings.Repeat("k", 33) + `"}`, 400},
		{"name too long", `{"key": "x", "name": "` + strings.Repeat("n", 101) + `"}`, 400},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, text := callAPI(t, ts, "POST", "/api/v1/apartments", a.keeper, c.body)
			if code != c.want || c.want == 409 && (answerCode(text) != "apartment_key_taken" || string(answerRefusal(text).Params) != `{"key":"casa"}`) {
				t.Errorf("add %s: %d %s, want %d", c.body, code, text, c.want)
			}
		})
	}
	// by key and by uid
	for _, id := range []string{"casa", "CASA", d.UID} {
		var got apartmentDetail
		if code := getJSON(t, ts, a.keeper, "/api/v1/apartments/"+id, &got); code != 200 || got.UID != d.UID {
			t.Errorf("get %s: %d %+v", id, code, got)
		}
	}
	code, text = callAPI(t, ts, "GET", "/api/v1/apartments/nowhere", a.keeper, "")
	if code != 404 || answerCode(text) != "apartment_unknown" {
		t.Errorf("an apartment that is none: %d %s", code, text)
	}
	// rooms
	room := a.rooms[0].UUID
	code, text = callAPI(t, ts, "PUT", "/api/v1/apartments/casa/rooms/"+room, a.keeper, "")
	if json.Unmarshal([]byte(text), &d); code != 200 || len(d.Rooms) != 1 || d.Rooms[0].RoomUID != room || d.Rooms[0].Cube != "KEQ0000200" || d.Rooms[0].RoomID == nil || *d.Rooms[0].RoomID != 1 || d.Rooms[0].Lost || d.RoomsLost != 0 {
		t.Fatalf("a room put in: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "PUT", "/api/v1/apartments/casa/rooms/"+room, a.keeper, ""); code != 200 {
		t.Errorf("a room put in twice: %d %s", code, text)
	}
	code, text = callAPI(t, ts, "PUT", "/api/v1/apartments/casa/rooms/0196aaaa-0000-7000-8000-000000000000", a.keeper, "")
	if code != 404 || answerCode(text) != "apartment_room_unknown" {
		t.Errorf("a room that is none: %d %s", code, text)
	}
	code, text = callAPI(t, ts, "PUT", "/api/v1/apartments/nowhere/rooms/"+room, a.keeper, "")
	if code != 404 || answerCode(text) != "apartment_unknown" {
		t.Errorf("a room into an apartment that is none: %d %s", code, text)
	}
	// the second room leaves its Cube: lost, said in the list and in the detail
	callAPI(t, ts, "PUT", "/api/v1/apartments/casa/rooms/"+a.rooms[1].UUID, a.keeper, "")
	st := a.s.opts.Store
	cube, _, _ := st.Cube(t.Context(), "KEQ0000200")
	if _, err := st.SyncRooms(t.Context(), cube.ID, []uint8{1}); err != nil {
		t.Fatal(err)
	}
	var list []apartmentView
	if getJSON(t, ts, a.keeper, "/api/v1/apartments", &list); len(list) != 1 || list[0].RoomsLost != 1 || len(list[0].Rooms) != 2 || !list[0].Rooms[1].Lost || list[0].Rooms[1].Cube != "" || list[0].Rooms[1].RoomID != nil || list[0].Rooms[0].Lost {
		t.Fatalf("a lost room in the list: %+v", list)
	}
	code, text = callAPI(t, ts, "DELETE", "/api/v1/apartments/casa/rooms/"+a.rooms[1].UUID, a.keeper, "")
	if json.Unmarshal([]byte(text), &d); code != 200 || d.RoomsLost != 0 || len(d.Rooms) != 1 {
		t.Errorf("the lost room taken out: %d %s", code, text)
	}
	code, text = callAPI(t, ts, "DELETE", "/api/v1/apartments/casa/rooms/"+a.rooms[1].UUID, a.keeper, "")
	if code != 404 || answerCode(text) != "apartment_room_absent" {
		t.Errorf("a room taken out twice: %d %s", code, text)
	}
	// change, rename, remove, reuse
	callAPI(t, ts, "POST", "/api/v1/apartments", a.keeper, `{"key": "villa"}`)
	if code, text := callAPI(t, ts, "PUT", "/api/v1/apartments/villa", a.keeper, `{"key": "casa"}`); code != 409 || answerCode(text) != "apartment_key_taken" {
		t.Errorf("a key taken: %d %s", code, text)
	}
	code, text = callAPI(t, ts, "PUT", "/api/v1/apartments/"+d.UID, a.keeper, `{"name": "Changed"}`)
	if json.Unmarshal([]byte(text), &d); code != 200 || d.Name != "Changed" || d.Key != "casa" || len(d.Rooms) != 1 {
		t.Errorf("a name changed: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "PUT", "/api/v1/apartments/villa", a.keeper, `{"key": "torre"}`); code != 200 {
		t.Errorf("a key changed: %d %s", code, text)
	}
	if code, _ := callAPI(t, ts, "DELETE", "/api/v1/apartments/torre", a.keeper, ""); code != 200 {
		t.Fatalf("remove: %d", code)
	}
	if code, text := callAPI(t, ts, "DELETE", "/api/v1/apartments/torre", a.keeper, ""); code != 404 || answerCode(text) != "apartment_unknown" {
		t.Errorf("removed twice: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "POST", "/api/v1/apartments", a.keeper, `{"key": "torre"}`); code != 201 {
		t.Errorf("a removed key reused: %d %s", code, text)
	}
	// audit rows, and a change line for each
	byAction := map[string]int{}
	for _, row := range auditRows(t, ts, "secret", "?limit=200") {
		if strings.HasPrefix(row.Action, "apartment.") {
			byAction[row.Action]++
		}
	}
	for action, min := range map[string]int{"apartment.add": 3, "apartment.update": 3, "apartment.remove": 1, "apartment.room_add": 3, "apartment.room_remove": 2} {
		if byAction[action] < min {
			t.Errorf("audit rows of %s: %d, want %d: %v", action, byAction[action], min, byAction)
		}
	}
	if sums := changeSummaries(t, a.rig, "apartment.add", "apartment:casa"); len(sums) != 1 || fmt.Sprint(sums[0]["name"]) == "" && sums[0]["subject"] == nil {
		t.Errorf("the change line of the add: %+v", sums)
	}
	if sums := changeSummaries(t, a.rig, "apartment.update", "apartment:casa"); len(sums) != 1 {
		t.Errorf("the change line of the name changed: %+v", sums)
	}
}

// The guard of Block 4 (Q5-A) is lifted (AP Apartments v1.5, Block 12): the
// three stay routes answer as their rules say, not 501 scope_not_enforced,
// and a stay is written, audited and told on the log.
func TestStayRoutesAreOpen(t *testing.T) {
	t.Parallel()
	a := startApartments(t)
	callAPI(t, a.ts, "POST", "/api/v1/apartments", a.keeper, `{"key": "casa"}`)
	var added struct{ ID string }
	for _, r := range []struct {
		method, path, body string
		want               int
	}{
		{"POST", stayURL("bob", ""), `{"starts_local": "` + a.local(1) + `"}`, 201},
		{"POST", stayURL("bob", ""), `not even json`, 400},
		{"POST", stayURL("nobody", ""), `{}`, 404},
		{"PUT", stayURL("bob", "0196aaaa-0000-7000-8000-000000000000"), `{}`, 404},
		{"DELETE", stayURL("bob", "0196aaaa-0000-7000-8000-000000000000") + "?purge=true", "", 404},
	} {
		code, text := callAPI(t, a.ts, r.method, r.path, a.keeper, r.body)
		if code != r.want || code == 501 || answerCode(text) == "scope_not_enforced" {
			t.Errorf("%s %s: %d %s, want %d", r.method, r.path, code, text, r.want)
		}
		if r.method == "POST" && code == 201 {
			if err := json.Unmarshal([]byte(text), &added); err != nil {
				t.Fatal(err)
			}
		}
	}
	if n := len(a.stays(t)); n != 1 {
		t.Errorf("%d stays written, want 1", n)
	}
	if code, text := callAPI(t, a.ts, "PUT", stayURL("bob", added.ID), a.keeper, `{"starts_local": "`+a.local(2)+`"}`); code != 200 {
		t.Errorf("a stay changed: %d %s", code, text)
	}
	if code, text := callAPI(t, a.ts, "DELETE", stayURL("bob", added.ID), a.keeper, ""); code != 200 {
		t.Errorf("a stay ended: %d %s", code, text)
	}
	for _, action := range []string{"apartment.stay_add", "apartment.stay_update", "apartment.stay_end"} {
		if sums := changeSummaries(t, a.rig, action, "apartment:casa"); len(sums) != 1 {
			t.Errorf("the change lines of %s: %+v", action, sums)
		}
	}
	// each write left its audit row, result ok, on the apartment
	audited := map[string]int{}
	for _, row := range auditRows(t, a.ts, "secret", "?limit=200") {
		if strings.HasPrefix(row.Action, "apartment.stay_") && row.Result == store.ResultOK {
			if row.Target != "apartment:casa" {
				t.Errorf("the audit row of a stay write: %s target %q", row.Action, row.Target)
			}
			audited[row.Action]++
		}
	}
	for _, action := range []string{"apartment.stay_add", "apartment.stay_update", "apartment.stay_end"} {
		if audited[action] != 1 {
			t.Errorf("%d audit rows of %s, want 1: %v", audited[action], action, audited)
		}
	}
}

// The range of a stay, the overlap and its back-to-back
// exception, the instants kept in UTC whatever their offset, ending and
// purging; each change an audit row and a line of the log.
func TestStayRoutes(t *testing.T) {
	t.Parallel()
	a := startApartments(t)
	ts := a.ts
	callAPI(t, ts, "POST", "/api/v1/apartments", a.keeper, `{"key": "casa"}`)
	add := func(user, body string) (int, stayView, string) {
		code, text := callAPI(t, ts, "POST", stayURL(user, ""), a.keeper, body)
		var v stayView
		json.Unmarshal([]byte(text), &v)
		return code, v, text
	}
	// both left out is always; the instants come back in UTC
	code, always, text := add("bob", `{}`)
	if code != 201 || always.StartsLocal != "" || always.EndsLocal != "" || always.State != "current" || always.User != "bob" || always.Apartment != "casa" || always.ID == "" {
		t.Fatalf("always: %d %s", code, text)
	}
	if code, _, text := add("bob", `{"starts_local": "`+a.local(5)+`"}`); code != 409 || answerCode(text) != "stay_overlap" || string(answerRefusal(text).Params) != `{"user":"bob"}` {
		t.Errorf("an overlap: %d %s", code, text)
	}
	// carol: a coming stay in an offset, an end only, back to back, then an open end
	code, coming, text := add("carol", `{"starts_local": "`+a.local(10)+`", "ends_local": "`+a.local(20)+`"}`)
	if code != 201 || coming.State != "coming" || coming.StartsLocal != a.local(10) || coming.EndsLocal != a.local(20) {
		t.Fatalf("a coming stay: %d %s", code, text)
	}
	// the dates are local and carry no zone: 10 hours ahead of 10:00 UTC in
	// summer in Zurich is 22:00
	if !strings.Contains(text, `"starts_local": "2026-07-10T22:00"`) {
		t.Errorf("not the local time: %s", text)
	}
	if code, v, text := add("carol", `{"starts_local": "`+a.local(20)+`", "ends_local": "`+a.local(30)+`"}`); code != 201 || v.State != "coming" {
		t.Errorf("a stay that begins where the other ends: %d %s", code, text)
	}
	code, only, text := add("carol", `{"ends_local": "`+a.local(5)+`"}`)
	if code != 201 || only.StartsLocal != "" || only.State != "current" || only.EndsLocal == "" {
		t.Fatalf("an end only: %d %s", code, text)
	}
	for _, c := range []struct {
		body string
		want int
	}{
		{`{"starts_local": "` + a.local(40) + `"}`, 201}, // an open end after them all
		{`{"starts_local": "` + a.local(41) + `", "ends_local": "` + a.local(41) + `"}`, 400},
		{`{"starts_local": "` + a.local(42) + `", "ends_local": "` + a.local(41) + `"}`, 400},
		{`{"ends_local": "` + a.local(-3) + `"}`, 400},
		{`{"starts_local": "2026-12-24 15:00:00"}`, 400},
		{`{"starts_local": "2026-12-24T15:00:00"}`, 400}, // to the minute
		{`{"starts_local": "2026-12-24T15:00Z"}`, 400},   // no zone
		{`{"starts_local": "2026-12-24T15:00+01:00"}`, 400},
		{`{"starts_local": "tomorrow"}`, 400},
		{`{"starts": "` + a.local(50) + `"}`, 400},
		{`{"starts_local": "` + a.local(60) + `"}`, 409}, // inside the open end
	} {
		if code, _, text := add("carol", c.body); code != c.want {
			t.Errorf("%s: %d %s, want %d", c.body, code, text, c.want)
		}
	}
	// other users and apartments
	if code, _, text := add("nobody", `{}`); code != 404 || answerCode(text) != "user_not_found" {
		t.Errorf("a user that is none: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "POST", "/api/v1/apartments/nowhere/users/bob/stays", a.keeper, `{}`); code != 404 || answerCode(text) != "apartment_unknown" {
		t.Errorf("an apartment that is none: %d %s", code, text)
	}

	// the list says the states
	var d apartmentDetail
	getJSON(t, ts, a.keeper, "/api/v1/apartments/casa", &d)
	if len(d.Stays) != 5 || d.CurrentStays != 2 || d.ComingStays != 3 {
		t.Fatalf("the stays: %d, current %d, coming %d: %+v", len(d.Stays), d.CurrentStays, d.ComingStays, d.Stays)
	}

	// a change: both dates replaced; the overlap ignores the stay itself
	url := stayURL("carol", coming.ID)
	code, text = callAPI(t, ts, "PUT", url, a.keeper, `{"starts_local": "`+a.local(11)+`", "ends_local": "`+a.local(19)+`"}`)
	var v stayView
	if json.Unmarshal([]byte(text), &v); code != 200 || v.StartsLocal != a.local(11) || v.EndsLocal != a.local(19) {
		t.Fatalf("change: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "PUT", url, a.keeper, `{"starts_local": "`+a.local(11)+`", "ends_local": "`+a.local(21)+`"}`); code != 409 || answerCode(text) != "stay_overlap" {
		t.Errorf("into the next: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "PUT", stayURL("bob", coming.ID), a.keeper, `{}`); code != 404 || answerCode(text) != "stay_unknown" {
		t.Errorf("another user's stay: %d %s", code, text)
	}

	// ending: a current stay gets ends_local = the local now, a coming one goes; a stay
	// made at this very instant goes at once, as an end at its start would
	// leave no stay
	a.clock.Add(time.Hour)
	code, text = callAPI(t, ts, "DELETE", stayURL("bob", always.ID), a.keeper, "")
	var ended struct {
		OK      bool
		Deleted bool
		ID      string
		Stay    *stayView
	}
	if json.Unmarshal([]byte(text), &ended); code != 200 || ended.Deleted || ended.Stay == nil || ended.Stay.State != "past" || ended.Stay.EndsLocal != a.local(0) || ended.Stay.StartsLocal != "" {
		t.Fatalf("ending a current stay: %d %s", code, text)
	}
	code, text = callAPI(t, ts, "DELETE", url, a.keeper, "")
	ended.Stay = nil
	if json.Unmarshal([]byte(text), &ended); code != 200 || !ended.Deleted || ended.ID != coming.ID || ended.Stay != nil {
		t.Fatalf("ending a coming stay: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "PUT", url, a.keeper, `{}`); code != 404 || answerCode(text) != "stay_unknown" {
		t.Errorf("a stay that went: %d %s", code, text)
	}
	// the past one stays, listed, and is neither changed nor ended
	var found bool
	for _, st := range a.stays(t) {
		found = found || st.ID == always.ID && st.State == "past"
	}
	if !found {
		t.Fatal("the past stay is not listed")
	}
	if code, text := callAPI(t, ts, "PUT", stayURL("bob", always.ID), a.keeper, `{}`); code != 409 || answerCode(text) != "stay_past" {
		t.Errorf("a past stay changed: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "DELETE", stayURL("bob", always.ID), a.keeper, ""); code != 409 || answerCode(text) != "stay_past" {
		t.Errorf("a past stay ended: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "DELETE", stayURL("bob", always.ID)+"?purge=maybe", a.keeper, ""); code != 400 {
		t.Errorf("a bad purge: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "DELETE", stayURL("bob", always.ID)+"?purge=true", a.keeper, ""); code != 200 {
		t.Errorf("a purge: %d %s", code, text)
	}
	for _, st := range a.stays(t) {
		if st.ID == always.ID {
			t.Error("the purged stay is listed")
		}
	}
	// an "always" stay ended at the instant it was made is deleted, not left
	// as an empty past row
	code, made, text := add("bob", `{}`)
	if code != 201 {
		t.Fatalf("always, made now: %d %s", code, text)
	}
	code, text = callAPI(t, ts, "DELETE", stayURL("bob", made.ID), a.keeper, "")
	ended.Deleted = false
	if json.Unmarshal([]byte(text), &ended); code != 200 || !ended.Deleted || ended.Stay != nil {
		t.Errorf("ending a stay made now: %d %s", code, text)
	}
	for _, st := range a.stays(t) {
		if st.ID == made.ID {
			t.Error("the stay made and ended at once is listed")
		}
	}
	// the clock moves on: the end only runs out and is past
	a.clock.Add(6 * time.Hour)
	for _, st := range a.stays(t) {
		if st.ID == only.ID && st.State != "past" {
			t.Errorf("the end only after its end: %+v", st)
		}
	}

	// audit rows and the log's change lines
	byAction := map[string]int{}
	for _, row := range auditRows(t, ts, "secret", "?limit=200") {
		if strings.HasPrefix(row.Action, "apartment.stay") {
			byAction[row.Action]++
		}
	}
	for action, min := range map[string]int{"apartment.stay_add": 5, "apartment.stay_update": 2, "apartment.stay_end": 5} {
		if byAction[action] < min {
			t.Errorf("audit rows of %s: %d, want at least %d", action, byAction[action], min)
		}
	}
	sums := changeSummaries(t, a.rig, "apartment.stay_end", "apartment:casa")
	if len(sums) < 2 {
		t.Fatalf("the change lines of an ending: %+v", sums)
	}
	if subject, _ := sums[0]["subject"].(map[string]any); subject["user"] != "bob" || subject["apartment"] != "casa" {
		t.Errorf("the line names: %+v", sums[0])
	}
}

// A stay is refused for an owner, who is never scoped, and for an
// integration's user, which takes its linked user's scope.
func TestStayUsersRefused(t *testing.T) {
	t.Parallel()
	a := startApartments(t)
	st := a.s.opts.Store
	callAPI(t, a.ts, "POST", "/api/v1/apartments", a.keeper, `{"key": "casa"}`)
	userToken(t, st, "olga", store.RoleOwner)
	i, key := registerHA(t, st, integrationCeiling)
	meCaps(t, a.s, key, as(haAnna, LevelAdmin)) // the user of the header made
	asAnIntegrations(t, st, "kay", i)
	for name, code := range map[string]string{"olga": "owner_unscoped", "kay": "integration_user_unscoped"} {
		for _, r := range []struct{ method, path string }{
			{"POST", stayURL(name, "")}, {"PUT", stayURL(name, "0196aaaa-0000-7000-8000-000000000000")}, {"DELETE", stayURL(name, "0196aaaa-0000-7000-8000-000000000000")},
		} {
			if c, text := callAPI(t, a.ts, r.method, r.path, "secret", `{}`); c != 400 || answerCode(text) != code {
				t.Errorf("%s %s: %d %s, want 400 %s", r.method, r.path, c, text, code)
			}
		}
	}
	if n := len(a.stays(t)); n != 0 {
		t.Errorf("%d stays written for them", n)
	}
	// a guest is fine
	if c, text := callAPI(t, a.ts, "POST", stayURL("bob", ""), "secret", `{}`); c != 201 {
		t.Errorf("a guest: %d %s", c, text)
	}
}

// {name} of the stay routes is the user's name or its uid: a rename does not
// break a path made with the uid, and a removed user's stays, listed lost, are
// ended and purged through it, though no stay is added or changed for it.
func TestStayRoutesTakeTheUserByUID(t *testing.T) {
	t.Parallel()
	a := startApartments(t)
	st := a.s.opts.Store
	callAPI(t, a.ts, "POST", "/api/v1/apartments", a.keeper, `{"key": "casa"}`)
	code, text := callAPI(t, a.ts, "POST", stayURL("bob", ""), a.keeper, `{"ends_local": "`+a.local(2)+`"}`)
	var past stayView
	if json.Unmarshal([]byte(text), &past); code != 201 || past.UserUID == "" {
		t.Fatalf("a stay: %d %s", code, text)
	}
	uid := past.UserUID
	if _, err := st.RenameUser(t.Context(), "bob", "robert", "", 0); err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, a.ts, "POST", stayURL("bob", ""), a.keeper, `{}`); code != 404 || answerCode(text) != "user_not_found" {
		t.Errorf("the old name: %d %s", code, text)
	}
	if code, text := callAPI(t, a.ts, "PUT", stayURL(uid, past.ID), a.keeper, `{"ends_local": "`+a.local(3)+`"}`); code != 200 {
		t.Errorf("a change by uid after a rename: %d %s", code, text)
	}
	a.clock.Add(4 * time.Hour)
	if err := st.DeleteUser(t.Context(), "robert", 0); err != nil {
		t.Fatal(err)
	}
	if got := a.stays(t); len(got) != 1 || !got[0].UserLost || got[0].UserUID != uid {
		t.Fatalf("the stays of a removed user: %+v", got)
	}
	for _, r := range []struct{ method, path string }{{"POST", stayURL(uid, "")}, {"PUT", stayURL(uid, past.ID)}} {
		if code, text := callAPI(t, a.ts, r.method, r.path, a.keeper, `{}`); code != 404 || answerCode(text) != "user_not_found" {
			t.Errorf("%s for a removed user: %d %s", r.method, code, text)
		}
	}
	if code, text := callAPI(t, a.ts, "DELETE", stayURL(uid, past.ID), a.keeper, ""); code != 409 || answerCode(text) != "stay_past" {
		t.Errorf("a past stay without purge: %d %s", code, text)
	}
	if code, text := callAPI(t, a.ts, "DELETE", stayURL(uid, past.ID)+"?purge=true", a.keeper, ""); code != 200 {
		t.Fatalf("the purge by uid: %d %s", code, text)
	}
	if n := len(a.stays(t)); n != 0 {
		t.Errorf("%d stays left", n)
	}
	if code, text := callAPI(t, a.ts, "DELETE", stayURL("0196aaaa-0000-7000-8000-00000000abcd", past.ID)+"?purge=true", a.keeper, ""); code != 404 || answerCode(text) != "stay_unknown" {
		t.Errorf("a uid of nobody: %d %s", code, text)
	}
}

// The answers carry what a holder of apartments without read cannot ask
// elsewhere: the rooms' names and the zone the stays are read in.
func TestApartmentAnswersCarryNamesAndZone(t *testing.T) {
	t.Parallel()
	a := startApartments(t)
	callAPI(t, a.ts, "POST", "/api/v1/apartments", a.keeper, `{"key": "casa"}`)
	callAPI(t, a.ts, "PUT", "/api/v1/apartments/casa/rooms/"+a.rooms[0].UUID, a.keeper, "")
	var list []apartmentView
	if getJSON(t, a.ts, a.keeper, "/api/v1/apartments", &list); len(list) != 1 || len(list[0].Rooms) != 1 {
		t.Fatalf("the list: %+v", list)
	}
	if list[0].TimeZone != "Europe/Zurich" || list[0].TimeZoneSource != "server" || list[0].TimeZoneMismatch != nil {
		t.Errorf("the zone %q, from %q, mismatch %+v", list[0].TimeZone, list[0].TimeZoneSource, list[0].TimeZoneMismatch)
	}
	// a room of a Cube that is served has its name
	var rooms []struct {
		UID  string `json:"room_uid"`
		Name string `json:"name"`
	}
	if getJSON(t, a.ts, "secret", "/api/v1/cubes/KEQ0000100/rooms", &rooms); len(rooms) == 0 || rooms[0].UID == "" || rooms[0].Name == "" {
		t.Fatalf("the rooms of the served Cube: %+v", rooms)
	}
	callAPI(t, a.ts, "PUT", "/api/v1/apartments/casa/rooms/"+rooms[0].UID, a.keeper, "")
	var one apartmentDetail
	getJSON(t, a.ts, a.keeper, "/api/v1/apartments/casa", &one)
	named := false
	for _, r := range one.Rooms {
		if r.RoomUID == rooms[0].UID {
			named = r.Name == rooms[0].Name
		} else if r.Name != "" {
			t.Errorf("a room of an unserved Cube named %q", r.Name)
		}
	}
	if !named {
		t.Errorf("the served room's name %q is not in %+v", rooms[0].Name, one.Rooms)
	}
}

// massimo user added lists what widens what somebody reaches among the
// apartments: the action and the target, as the command prints them.
func TestAddedSinceListsTheApartmentsWrites(t *testing.T) {
	t.Parallel()
	a := startApartments(t)
	since := time.Now().Add(-time.Minute)
	call := func(method, url, body string, want int) string {
		t.Helper()
		code, text := callAPI(t, a.ts, method, url, a.keeper, body)
		if code != want {
			t.Fatalf("%s %s: %d %s, want %d", method, url, code, text, want)
		}
		return text
	}
	call("POST", "/api/v1/apartments", `{"key":"casa"}`, 201)
	call("PUT", "/api/v1/apartments/casa", `{"time_zone":"Europe/London"}`, 200)
	call("PUT", "/api/v1/apartments/casa/rooms/"+a.rooms[0].UUID, "", 200)
	var stay stayView
	if err := json.Unmarshal([]byte(call("POST", stayURL("bob", ""), `{"starts_local":"`+a.local(1)+`"}`, 201)), &stay); err != nil {
		t.Fatal(err)
	}
	call("PUT", stayURL("bob", stay.ID), `{"starts_local":"`+a.local(2)+`"}`, 200)
	_, audit, err := a.s.opts.Store.AddedSince(t.Context(), since)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range audit {
		if strings.HasPrefix(e.Action, "apartment.") {
			got = append(got, e.Action+" "+e.Target+" "+e.User+" "+e.Result)
		}
	}
	want := []string{
		"apartment.update apartment:casa kay ok",
		"apartment.room_add apartment:casa kay ok",
		"apartment.stay_add apartment:casa kay ok",
		"apartment.stay_update apartment:casa kay ok",
	}
	if !slices.Equal(got, want) {
		t.Errorf("listed:\n%q\nwant\n%q", got, want)
	}
}
