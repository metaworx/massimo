// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// me and me/stays of a scoped user (me_scope.go; AP Apartments v1.4, Block 9,
// part 9d): the scope with the apartments and rooms the apartment's view
// answers for, when it next changes, whether the user holds a stay at all,
// the server's zone, and the user's own stays by the zone of their
// apartment. The stays are made through the store, since the stay routes
// answer 501 until Block 12.

// meAnswer is GET /api/v1/me as the tests read it: the typed answer and the
// fields of the scope as sent, which tell null from absent.
type meAnswer struct {
	meView
	raw map[string]json.RawMessage
}

func (v viewRig) me(t *testing.T, key string) meAnswer {
	t.Helper()
	return meOfKey(t, v.rig.s, key, nil)
}

func meOfKey(t *testing.T, s *Server, key string, headers map[string]string) meAnswer {
	t.Helper()
	rec := sendFromWith(s, "GET", "/api/v1/me", lan, key, "", headers)
	if rec.Code != 200 {
		t.Fatalf("me: %d %s", rec.Code, rec.Body.String())
	}
	var a meAnswer
	if err := json.Unmarshal(rec.Body.Bytes(), &a.meView); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &a.raw); err != nil {
		t.Fatal(err)
	}
	return a
}

// scopeKeys are the keys of the apartments of a me's scope.
func (a meAnswer) scopeKeys() []string {
	keys := []string{}
	if a.Scope != nil {
		for _, ap := range a.Scope.Apartments {
			keys = append(keys, ap.Key)
		}
	}
	return keys
}

func (v viewRig) stays(t *testing.T, key string) []meStay {
	t.Helper()
	return staysOfKey(t, v.rig.s, key, nil)
}

func staysOfKey(t *testing.T, s *Server, key string, headers map[string]string) []meStay {
	t.Helper()
	rec := sendFromWith(s, "GET", "/api/v1/me/stays", lan, key, "", headers)
	if rec.Code != 200 {
		t.Fatalf("me/stays: %d %s", rec.Code, rec.Body.String())
	}
	if !strings.HasPrefix(rec.Body.String(), "[") {
		t.Fatalf("me/stays is no list: %s", rec.Body.String())
	}
	var out []meStay
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// stayBetween puts the user into the apartment from h1 to h2 hours from now,
// either side of now: a stay that ended is made to end ahead and moved back, as
// the store refuses one that ends in the past.
func (v viewRig) stayBetween(t *testing.T, clock *testkit.Clock, apt, who string, h1, h2 float64) store.Stay {
	t.Helper()
	zone := zurich
	if a, ok, _ := v.st.Apartment(t.Context(), apt); ok && a.Zone != nil {
		zone = a.Zone // local times of the apartment's own zone
	}
	at := func(h float64) string {
		return clock.Now().Add(time.Duration(h * float64(time.Hour))).In(zone).Format(store.LocalLayout)
	}
	starts, ends := at(h1), at(h2)
	if h2 <= 0 {
		starts, ends = at(1000), at(1001) // made far ahead, clear of any stay, and moved back
	}
	s, err := v.st.AddStay(t.Context(), apt, who, starts, ends, 0)
	if err != nil {
		t.Fatal(err)
	}
	if h2 <= 0 {
		if _, err := storekit.Raw(t, v.st).ExecContext(t.Context(), `UPDATE apartment_users SET starts_local = ?, ends_local = ? WHERE uuid = ?`, at(h1), at(h2), s.ID); err != nil {
			t.Fatal(err)
		}
	}
	if h1 < 0 {
		// A stay that began before now was made when it began, in an
		// apartment that held its rooms by then: the log window reads a
		// stay from the moment its row was made and a room from the moment
		// its apartment took it in (AP Apartments v1.5, Block 12). A test
		// of a stay made late adds it with the store's own AddStay.
		made := clock.Now().Add(time.Duration(h1 * float64(time.Hour))).UTC().Format("2006-01-02T15:04:05.000Z")
		raw := storekit.Raw(t, v.st)
		if _, err := raw.ExecContext(t.Context(), `UPDATE apartment_users SET created_at = ? WHERE uuid = ?`, made, s.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := raw.ExecContext(t.Context(), `UPDATE apartment_rooms SET created_at = ? WHERE created_at > ? AND apartment_id = (SELECT id FROM apartments WHERE key = ?)`, made, made, apt); err != nil {
			t.Fatal(err)
		}
	}
	return s
}

func rfc(t *testing.T, s string) time.Time {
	t.Helper()
	at, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

// me of a user in each state: a current stay, one that is coming, a gap
// between two, one that has ended, a guest role with no stay, a user its
// maker bounds, one whose apartment was removed, and an unscoped user, whose
// scope is null.
func TestMeScopeStates(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC))
	v := startViewRigAt(t, clock)
	v.scopeWorld(t)
	now := clock.Now()
	casa := sortedUIDs(v.room["KEQ0000100"][1], v.room["KEQ0000100"][3], v.room["KEQ0000300"][2])
	hours := func(h float64) time.Time { return now.Add(time.Duration(h * float64(time.Hour))) }

	gina, ginaKey := v.guest(t, "gina", lodger, 0)
	ginaStay := v.stayBetween(t, clock, "casa", gina.Name, -1, 1)
	_, futureKey := v.guest(t, "fay", lodger, 0)
	v.stayBetween(t, clock, "casa", "fay", 2, 4)
	_, gapKey := v.guest(t, "gap", lodger, 0)
	v.stayBetween(t, clock, "casa", "gap", -4, -2)
	v.stayBetween(t, clock, "casa", "gap", 3, 5)
	_, endedKey := v.guest(t, "eda", lodger, 0)
	v.stayBetween(t, clock, "casa", "eda", -5, -3)
	_, bareKey := v.guest(t, "bea", store.RoleGuest, 0)
	_, madeKey := v.guest(t, "mia", lodger, gina.ID)
	goneApt, err := v.st.AddApartment(t.Context(), store.Apartment{Key: "gone", Name: "Gone"}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.st.AddApartmentRoom(t.Context(), "gone", v.room["KEQ0000100"][2], 0); err != nil {
		t.Fatal(err)
	}
	_, goneKey := v.guest(t, "rem", lodger, 0)
	v.stayBetween(t, clock, "gone", "rem", -1, 1)
	if _, err := v.st.DeleteApartment(t.Context(), "gone", 0); err != nil {
		t.Fatal(err)
	}
	_, dualKey := v.guest(t, "dua", lodger, 0)
	v.stayBetween(t, clock, "other", "dua", -1, 1) // "other" holds a room of a Cube that never connects too
	_ = goneApt

	type want struct {
		apartments []string
		rooms      []string
		until      *time.Time
		hasStays   bool
		stays      []string // the states, by start
	}
	until := func(h float64) *time.Time { at := hours(h); return &at }
	for _, c := range []struct {
		name string
		key  string
		want want
	}{
		{"a current stay", ginaKey, want{[]string{"casa"}, casa, until(1), true, []string{"current"}}},
		{"a coming stay only", futureKey, want{[]string{}, nil, until(2), true, []string{"coming"}}},
		{"a gap", gapKey, want{[]string{}, nil, until(3), true, []string{"past", "coming"}}},
		{"an ended stay", endedKey, want{[]string{}, nil, nil, true, []string{"past"}}},
		{"a guest role without a stay", bareKey, want{[]string{}, nil, nil, false, []string{}}},
		{"a user its maker bounds", madeKey, want{[]string{"casa"}, casa, until(1), false, []string{}}},
		// its stays are no event of the scope: the apartment is not live
		{"a removed apartment", goneKey, want{[]string{}, nil, nil, true, []string{"current"}}},
		// the room of "other" that its view lists, and not the one of the Cube that is not read
		{"an apartment with a room that is not read", dualKey, want{[]string{"other"}, []string{v.room["KEQ0000100"][2]}, until(1), true, []string{"current"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			me := v.me(t, c.key)
			if string(me.raw["scope"]) == "null" || me.Scope == nil {
				t.Fatalf("a scoped user's scope is %s", me.raw["scope"])
			}
			if got := me.scopeKeys(); !slices.Equal(got, c.want.apartments) {
				t.Errorf("apartments %v, want %v", got, c.want.apartments)
			}
			var shape map[string]json.RawMessage
			if json.Unmarshal(me.raw["scope"], &shape); len(shape["apartments"]) == 0 || string(shape["apartments"]) == "null" {
				t.Errorf("the scope %s names its apartments as a list", me.raw["scope"])
			}
			var rooms []string
			for _, a := range me.Scope.Apartments {
				if a.Rooms == nil {
					t.Errorf("%s: its rooms are not a list", a.Key)
				}
				rooms = append(rooms, a.Rooms...)
			}
			slices.Sort(rooms)
			if !slices.Equal(rooms, c.want.rooms) {
				t.Errorf("rooms %v, want %v", rooms, c.want.rooms)
			}
			switch {
			case c.want.until == nil && me.ScopeUntil != nil, c.want.until != nil && (me.ScopeUntil == nil || !me.ScopeUntil.Equal(*c.want.until)):
				t.Errorf("scope_until %v, want %v", me.ScopeUntil, c.want.until)
			case c.want.until == nil && string(me.raw["scope_until"]) != "null":
				t.Errorf("scope_until is %s, not null", me.raw["scope_until"])
			}
			if me.HasStays != c.want.hasStays {
				t.Errorf("has_stays %v", me.HasStays)
			}
			if me.TimeZone != "Europe/Zurich" {
				t.Errorf("time_zone %q", me.TimeZone)
			}
			var states []string
			stays := v.stays(t, c.key)
			for _, s := range stays {
				states = append(states, s.State)
			}
			if len(states) == 0 {
				states = []string{}
			}
			if !slices.Equal(states, c.want.stays) {
				t.Errorf("stays %v, want %v", states, c.want.stays)
			}
		})
	}

	// a scoped user lacks every capability of the apartments, whatever its role holds
	if me := v.me(t, ginaKey); slices.Contains(me.Capabilities, "apartments") || !slices.Contains(me.Capabilities, "read") {
		t.Errorf("a scoped user's capabilities %v", me.Capabilities)
	}

	// the apartment as the view names it: the key, its name and the zone its stays are read in
	ap := v.me(t, ginaKey).Scope.Apartments[0]
	if full, _, _ := v.st.Apartment(t.Context(), "casa"); ap.UID != full.UUID || ap.TimeZone != "Europe/Zurich" || ap.Key != "casa" {
		t.Errorf("the apartment %+v", ap)
	}
	if strings.Contains(string(v.me(t, ginaKey).raw["scope"]), "KEQ0") {
		t.Errorf("the scope names a Cube: %s", v.me(t, ginaKey).raw["scope"])
	}

	// the stays of a gap: the past one first, the coming one last, each with the zone and its dates
	gap := v.stays(t, gapKey)
	if len(gap) != 2 || gap[0].Apartment == nil || gap[0].Apartment.Key != "casa" || gap[0].TimeZone != "Europe/Zurich" {
		t.Fatalf("the stays of a gap: %+v", gap)
	}
	if gap[0].StartsAt == nil || !gap[0].StartsAt.Equal(hours(-4)) || gap[0].EndsAt == nil || !gap[0].EndsAt.Equal(hours(-2)) ||
		gap[0].StartsLocal == nil || *gap[0].StartsLocal != hours(-4).In(zurich).Format(store.LocalLayout) {
		t.Errorf("the dates of a past stay: %+v", gap[0])
	}
	if ginaStays := v.stays(t, ginaKey); len(ginaStays) != 1 || ginaStays[0].ID != ginaStay.ID {
		t.Errorf("gina's stays %+v", ginaStays)
	}

	// the stay of a removed apartment is shown with its dates and no apartment
	gone := v.stays(t, goneKey)
	if len(gone) != 1 || gone[0].Apartment != nil || gone[0].State != "current" || gone[0].TimeZone != "Europe/Zurich" {
		t.Errorf("the stay of a removed apartment: %+v", gone)
	}
	if rec := sendFrom(v.s, "GET", "/api/v1/me/stays", lan, goneKey, ""); strings.Contains(rec.Body.String(), "gone") || strings.Contains(rec.Body.String(), "Gone") {
		t.Errorf("a removed apartment is named: %s", rec.Body.String())
	}

	// a user that was made by another reads its own stays alone
	if got := v.stays(t, madeKey); len(got) != 0 {
		t.Errorf("a made user's stays %+v", got)
	}
}

// An unscoped user: scope null (never a list), no scope_until, no stays, and
// the server's zone; an owner and a user of a role that is no guest's.
func TestMeOfAnUnscopedUser(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	for name, key := range map[string]string{"keeper": v.keeper, "manager": v.manager} {
		me := v.me(t, key)
		if string(me.raw["scope"]) != "null" || me.Scope != nil {
			t.Errorf("%s: scope %s", name, me.raw["scope"])
		}
		if string(me.raw["scope_until"]) != "null" || string(me.raw["has_stays"]) != "false" || me.TimeZone != "Europe/Zurich" {
			t.Errorf("%s: scope_until %s, has_stays %s, time_zone %q", name, me.raw["scope_until"], me.raw["has_stays"], me.TimeZone)
		}
		rec := sendFrom(v.s, "GET", "/api/v1/me/stays", lan, key, "")
		if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
			t.Errorf("%s: stays %d %s", name, rec.Code, rec.Body.String())
		}
	}
	// no token: nothing is told of a stay, and nothing needs a capability
	if rec := sendFrom(v.s, "GET", "/api/v1/me/stays", lan, "", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("without a token: %d %s", rec.Code, rec.Body.String())
	}
	// the server's zone is the setting's where it names one
	if err := v.st.SetSetting(t.Context(), store.TimeZoneKey, json.RawMessage(`"Asia/Tokyo"`)); err != nil {
		t.Fatal(err)
	}
	if me := v.me(t, v.keeper); me.TimeZone != "Asia/Tokyo" {
		t.Errorf("time_zone %q after the setting", me.TimeZone)
	}
}

// me/stays needs no capability beyond signing in: a guest role without read
// still lists its stays, and its me.
func TestMeStaysNeedsNoCapability(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC))
	v := startViewRigAt(t, clock)
	if _, err := v.st.AddRole(t.Context(), store.Role{Key: "bare", Capabilities: nil}, 0); err != nil {
		t.Fatal(err)
	}
	_, key := v.guest(t, "ben", "bare", 0)
	v.stayBetween(t, clock, "casa", "ben", 1, 2)
	if got := v.stays(t, key); len(got) != 1 || got[0].State != "coming" {
		t.Errorf("stays of a role with no capability: %+v", got)
	}
	if me := v.me(t, key); me.Scope == nil || len(me.Capabilities) != 0 || !me.HasStays {
		t.Errorf("me of a role with no capability: %+v", me.meView)
	}
}

// scope_until is the next start or end of a stay, strictly after now: at the
// start the stay holds and the end is next, at the end it is past and
// nothing is, an instant before either it is the one that comes.
func TestMeScopeUntilAtTheEdges(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC))
	v := startViewRigAt(t, clock)
	v.scopeWorld(t)
	_, key := v.guest(t, "edy", lodger, 0)
	start := clock.Now().Add(time.Hour)
	end := clock.Now().Add(3 * time.Hour)
	v.stayBetween(t, clock, "casa", "edy", 1, 3)
	if me := v.me(t, key); len(me.scopeKeys()) != 0 || me.ScopeUntil == nil || !me.ScopeUntil.Equal(start) {
		t.Fatalf("before the start: %v %v", me.scopeKeys(), me.ScopeUntil)
	}
	clock.Add(time.Hour - time.Nanosecond)
	if me := v.me(t, key); len(me.scopeKeys()) != 0 || me.ScopeUntil == nil || !me.ScopeUntil.Equal(start) {
		t.Errorf("an instant before the start: %v %v", me.scopeKeys(), me.ScopeUntil)
	}
	clock.Add(time.Nanosecond)
	if me := v.me(t, key); !slices.Equal(me.scopeKeys(), []string{"casa"}) || me.ScopeUntil == nil || !me.ScopeUntil.Equal(end) {
		t.Errorf("at the start: %v %v", me.scopeKeys(), me.ScopeUntil)
	}
	if got := v.stays(t, key); got[0].State != "current" {
		t.Errorf("at the start the stay is %s", got[0].State)
	}
	clock.Add(2*time.Hour - time.Nanosecond)
	if me := v.me(t, key); !slices.Equal(me.scopeKeys(), []string{"casa"}) || me.ScopeUntil == nil || !me.ScopeUntil.Equal(end) {
		t.Errorf("an instant before the end: %v %v", me.scopeKeys(), me.ScopeUntil)
	}
	clock.Add(time.Nanosecond)
	me := v.me(t, key)
	if len(me.scopeKeys()) != 0 || me.Scope == nil || me.ScopeUntil != nil || string(me.raw["scope_until"]) != "null" || !me.HasStays {
		t.Errorf("at the end: %v %v (%s) has_stays %v", me.scopeKeys(), me.ScopeUntil, me.raw["scope_until"], me.HasStays)
	}
	if got := v.stays(t, key); got[0].State != "past" {
		t.Errorf("at the end the stay is %s", got[0].State)
	}
}

// A stay is a local time of its apartment's zone: the entry names the zone and
// the instants follow the zone's rules, at the hour a change to summer time
// leaves out and at the one a change back repeats; an apartment of its own
// zone reads its dates there, and the server's zone is only the others'.
func TestMeStaysInTheApartmentsZone(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC))
	v := startViewRigAt(t, clock)
	for _, a := range []store.Apartment{{Key: "nyc", TimeZone: "America/New_York"}, {Key: "duo"}} {
		if _, err := v.st.AddApartment(t.Context(), a, 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := v.st.AddRole(t.Context(), store.Role{Key: "dst", Capabilities: []string{"read"}}, 0); err != nil {
		t.Fatal(err)
	}
	_, key := v.guest(t, "dan", "dst", 0)
	add := func(apt, from, to string) {
		t.Helper()
		if _, err := v.st.AddStay(t.Context(), apt, "dan", from, to, 0); err != nil {
			t.Fatal(err)
		}
	}
	add("casa", "2026-03-29T01:30", "2026-03-29T03:30") // across the change to summer time: one hour
	add("casa", "2026-03-29T04:00", "2026-03-29T05:00") // after it
	add("nyc", "2026-03-08T01:30", "2026-03-08T03:30")  // New York's: 06:30Z to 07:30Z
	add("casa", "2026-10-25T02:30", "2026-10-25T04:00") // starts in the hour a change back repeats: its first occurrence, 00:30Z
	add("duo", "2026-03-29T02:30", "2026-03-29T03:15")  // starts in the hour the change leaves out
	got := v.stays(t, key)
	type row struct{ apt, zone, from, to, atFrom, atTo string }
	var rows []row
	for _, s := range got {
		rows = append(rows, row{s.Apartment.Key, s.TimeZone, *s.StartsLocal, *s.EndsLocal, s.StartsAt.Format(time.RFC3339), s.EndsAt.Format(time.RFC3339)})
	}
	want := []row{
		{"nyc", "America/New_York", "2026-03-08T01:30", "2026-03-08T03:30", "2026-03-08T06:30:00Z", "2026-03-08T07:30:00Z"},
		{"casa", "Europe/Zurich", "2026-03-29T01:30", "2026-03-29T03:30", "2026-03-29T00:30:00Z", "2026-03-29T01:30:00Z"},
		// the skipped 02:30 is the moment the gap ends, 03:00 summer time
		{"duo", "Europe/Zurich", "2026-03-29T02:30", "2026-03-29T03:15", "2026-03-29T01:00:00Z", "2026-03-29T01:15:00Z"},
		{"casa", "Europe/Zurich", "2026-03-29T04:00", "2026-03-29T05:00", "2026-03-29T02:00:00Z", "2026-03-29T03:00:00Z"},
		{"casa", "Europe/Zurich", "2026-10-25T02:30", "2026-10-25T04:00", "2026-10-25T00:30:00Z", "2026-10-25T03:00:00Z"},
	}
	if len(rows) != len(want) {
		t.Fatalf("stays %+v", rows)
	}
	for i := range want {
		if rows[i] != want[i] {
			t.Errorf("stay %d: %+v, want %+v", i, rows[i], want[i])
		}
	}
	// a zone given to the server moves the instants of the apartments that name none
	if err := v.st.SetSetting(t.Context(), store.TimeZoneKey, json.RawMessage(`"Asia/Tokyo"`)); err != nil {
		t.Fatal(err)
	}
	moved := v.stays(t, key)
	if moved[1].TimeZone != "Asia/Tokyo" || !moved[1].StartsAt.Equal(rfc(t, "2026-03-28T16:30:00Z")) || moved[0].TimeZone != "America/New_York" {
		t.Errorf("after the setting: %+v %+v", moved[0], moved[1])
	}
	// an end alone: the stay starts at its creation, the start is told as such
	if _, err := v.st.AddStay(t.Context(), "nyc", "dan", "", "2026-03-05T12:00", 0); err != nil {
		t.Fatal(err)
	}
	var open *meStay
	for _, s := range v.stays(t, key) {
		if s.EndsLocal != nil && *s.EndsLocal == "2026-03-05T12:00" {
			open = &s
		}
	}
	if open == nil || open.StartsLocal == nil || open.StartsAt == nil || !open.StartsAt.Equal(clock.Now().Truncate(time.Minute)) {
		t.Errorf("a stay with an end alone: %+v", open)
	}
}

// The sign-in reads the scope once for its own answer, so that a scoped user
// is given what its scope keeps, and every request reads it once, however
// many fields tell of it.
func TestMeScopeIsReadOnce(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	scoped := r.user(t, "scoped", "wide", 0)
	r.stay(t, "casa", scoped.Name, -1, fh(1))
	key := r.key(t, scoped)
	r.mu.Lock()
	r.nows = nil
	r.mu.Unlock()
	me := meOfKey(t, r.s, key, nil)
	r.mu.Lock()
	reads := len(r.nows)
	r.mu.Unlock()
	if reads != 1 {
		t.Errorf("a request read the scope %d times", reads)
	}
	if got := me.scopeKeys(); !slices.Equal(got, []string{"casa"}) || me.ScopeUntil == nil || !me.ScopeUntil.Equal(r.clock.Now().Add(time.Hour).Truncate(time.Minute)) {
		t.Errorf("me: %v %v", got, me.ScopeUntil)
	}
	r.mu.Lock()
	r.nows = nil
	r.mu.Unlock()
	if got := staysOfKey(t, r.s, key, nil); len(got) != 1 || got[0].State != "current" {
		t.Errorf("stays %+v", got)
	}
	r.mu.Lock()
	reads = len(r.nows)
	r.mu.Unlock()
	if reads != 1 {
		t.Errorf("me/stays read the scope %d times", reads)
	}

	// the sign-in: a password, a scoped user, an answer with what the scope keeps
	if _, err := r.s.opts.Store.AddUser(t.Context(), store.User{Name: "pw", Role: "wide"}, "pw-pass-0042", 0); err != nil {
		t.Fatal(err)
	}
	pw, _, _ := r.s.opts.Store.User(t.Context(), "pw")
	r.stay(t, "casa", pw.Name, -1, fh(1))
	r.mu.Lock()
	r.nows = nil
	r.mu.Unlock()
	rec := sendFrom(r.s, "POST", "/api/v1/login", lan, "", `{"user":"pw","password":"pw-pass-0042"}`)
	if rec.Code != 200 {
		t.Fatalf("sign-in: %d %s", rec.Code, rec.Body.String())
	}
	var in struct {
		Capabilities []string `json:"capabilities"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &in); err != nil {
		t.Fatal(err)
	}
	if got, want := sorted(in.Capabilities...), kept(scopeWide); !slices.Equal(got, want) {
		t.Errorf("a scoped user's sign-in: %v, want %v", got, want)
	}
	r.mu.Lock()
	reads = len(r.nows)
	r.mu.Unlock()
	if reads != 1 {
		t.Errorf("a sign-in read the scope %d times", reads)
	}
	// the sign-in's answer is built from the scope it read and carries no scope field
	sp := &principal{mode: modeUsers, user: pw}
	sp.scope, _ = r.s.scopeOf(t.Context(), pw, r.s.now())
	req := httptest.NewRequest("GET", "/api/v1/me", nil)
	me2, err := r.s.meBase(req.WithContext(t.Context()), sp, false)
	if err != nil || me2.Scope != nil || me2.HasStays || me2.ScopeUntil != nil || me2.TimeZone != "" || slices.Contains(me2.Capabilities, "rename") {
		t.Errorf("a sign-in's me: %+v %v", me2, err)
	}
	// a key's sign-in reuses the request's scope: a read at the admission and
	// one as the caller is asked again once the body is read, none for the answer
	r.mu.Lock()
	r.nows = nil
	r.mu.Unlock()
	if rec := sendFrom(r.s, "POST", "/api/v1/login/key", lan, key, `{}`); rec.Code != 200 || strings.Contains(rec.Body.String(), `"scope"`) {
		t.Fatalf("login by key: %d %s", rec.Code, rec.Body.String())
	}
	r.mu.Lock()
	reads = len(r.nows)
	r.mu.Unlock()
	if reads != 2 {
		t.Errorf("a sign-in by key read the scope %d times", reads)
	}
	// a scope that cannot be read refuses me and me/stays
	r.failWith(http.ErrAbortHandler)
	defer r.failWith(nil)
	for _, path := range []string{"/api/v1/me", "/api/v1/me/stays"} {
		if rec := sendFrom(r.s, "GET", path, lan, key, ""); rec.Code != 500 {
			t.Errorf("%s with a scope that is not read: %d", path, rec.Code)
		}
	}
}

// A call through an integration shows the scope of the call: the linked
// user's, its stays too; the integration's own key and a linked user that is
// not scoped show none.
func TestMeThroughAnIntegration(t *testing.T) {
	t.Parallel()
	r := startScope(t)
	st := r.s.opts.Store
	scoped := r.user(t, "scoped", "wide", 0)
	r.stay(t, "casa", scoped.Name, -1, fh(1))
	r.stay(t, "villa", scoped.Name, 5, fh(6))
	plain := r.user(t, "plain", "wide", 0)
	i, key := registerHA(t, st, []string{"read", "setpoint"})
	for id, to := range map[string]store.User{haAnna: scoped, haBruno: plain} {
		actsAs(t, r.s, key, id, LevelAdmin)
		if rec := sendFrom(r.s, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+id, lan, "secret", `{"user":"`+to.Name+`"}`); rec.Code != 200 {
			t.Fatalf("the link: %d %s", rec.Code, rec.Body.String())
		}
	}
	via := meOfKey(t, r.s, key, as(haAnna, LevelAdmin))
	if got := via.scopeKeys(); !slices.Equal(got, []string{"casa"}) || via.ScopeUntil == nil || !via.ScopeUntil.Equal(r.clock.Now().Add(time.Hour).Truncate(time.Minute)) || via.HasStays {
		t.Errorf("a call for a scoped user: %v %v has_stays %v", got, via.ScopeUntil, via.HasStays)
	}
	// the linked user's stays are not the call's: the call is refused as an
	// own-account route is (/me/profile; /users/scoped is the mux's 404 to a
	// linked scoped user since the route modes, AP Apartments v1.5, Block 10, part 10e)
	for name, h := range map[string]map[string]string{"a linked scoped user": as(haAnna, LevelAdmin), "a linked user that is not scoped": as(haBruno, LevelAdmin), "the integration's own key": nil} {
		own := sendFromWith(r.s, "GET", "/api/v1/me/profile", lan, key, "", h)
		rec := sendFromWith(r.s, "GET", "/api/v1/me/stays", lan, key, "", h)
		if rec.Code != 403 || own.Code != 403 || rec.Body.String() != own.Body.String() {
			t.Errorf("%s: me/stays %d %s, an own-account route %d %s", name, rec.Code, rec.Body.String(), own.Code, own.Body.String())
		}
		if strings.Contains(rec.Body.String(), "villa") || strings.Contains(rec.Body.String(), "starts_") {
			t.Errorf("%s: stays leak: %s", name, rec.Body.String())
		}
		if me := meOfKey(t, r.s, key, h); me.HasStays {
			t.Errorf("%s: has_stays", name)
		}
	}
	if me := meOfKey(t, r.s, key, nil); string(me.raw["scope"]) != "null" {
		t.Errorf("the integration's own key: scope %s", me.raw["scope"])
	}
	// and the same user's own key lists them
	if got := staysOfKey(t, r.s, r.key(t, scoped), nil); len(got) != 2 {
		t.Errorf("the user's own stays: %+v", got)
	}
}

// What me lists of an apartment is what the apartment's own routes answer
// for: one that holds no room of the scope is left out as its view answers
// 404; a user made by another lists only the rooms its own stay and its
// maker's scope share; a room the Cube hides is not named; and an apartment
// names the zone it reads its stays in.
func TestMeScopeListsWhatTheViewAnswersFor(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC))
	v := startViewRigAt(t, clock)
	v.scopeWorld(t)
	ctx := t.Context()
	for _, a := range []store.Apartment{{Key: "empty"}, {Key: "mixed"}, {Key: "nyc", TimeZone: "America/New_York"}} {
		if _, err := v.st.AddApartment(ctx, a, 0); err != nil {
			t.Fatal(err)
		}
	}
	c1, c3 := v.room["KEQ0000100"], v.room["KEQ0000300"]
	for apt, room := range map[string]string{"mixed": c1[1], "nyc": c3[1]} {
		if _, err := v.st.AddApartmentRoom(ctx, apt, room, 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := v.st.AddApartmentRoom(ctx, "mixed", c1[2], 0); err != nil {
		t.Fatal(err)
	}

	// a current stay in an apartment without rooms: not listed, and its view is a 404
	_, emptyKey := v.guest(t, "emi", lodger, 0)
	v.stayBetween(t, clock, "empty", "emi", -1, 1)
	if me := v.me(t, emptyKey); me.Scope == nil || len(me.scopeKeys()) != 0 || !me.HasStays {
		t.Errorf("an empty apartment: %v", me.scopeKeys())
	}
	if code, _ := callAPI(t, v.ts, "GET", "/api/v1/apartments/empty/rooms", emptyKey, ""); code != 404 {
		t.Errorf("the empty apartment's view: %d", code)
	}

	// the intersection: gina holds casa; mia, made by gina, stays in mixed, which holds a room
	// of casa and one it does not
	gina, _ := v.guest(t, "gina", lodger, 0)
	v.stayBetween(t, clock, "casa", gina.Name, -1, 1)
	_, miaKey := v.guest(t, "mia", lodger, gina.ID)
	v.stayBetween(t, clock, "mixed", "mia", -1, 1)
	me := v.me(t, miaKey)
	if got := me.scopeKeys(); !slices.Equal(got, []string{"mixed"}) || !slices.Equal(me.Scope.Apartments[0].Rooms, []string{c1[1]}) {
		t.Errorf("a made user's scope: %+v", me.Scope)
	}
	code, text := callAPI(t, v.ts, "GET", "/api/v1/apartments/mixed/rooms", miaKey, "")
	var rooms []map[string]any
	json.Unmarshal([]byte(text), &rooms)
	if code != 200 || !slices.Equal(listedRoomUIDs(rooms), []string{c1[1]}) {
		t.Errorf("a made user's view: %d %s", code, text)
	}

	// a zone of the apartment's own is named, the server's for the others
	_, zoneKey := v.guest(t, "zed", lodger, 0)
	v.stayBetween(t, clock, "nyc", "zed", -1, 1)
	v.stayBetween(t, clock, "casa", "zed", 2, 3)
	zed := v.me(t, zoneKey)
	if len(zed.Scope.Apartments) != 1 || zed.Scope.Apartments[0].TimeZone != "America/New_York" || zed.TimeZone != "Europe/Zurich" {
		t.Errorf("an apartment's own zone: %+v, server %q", zed.Scope.Apartments, zed.TimeZone)
	}

	// a hidden room is not named, as the view does not list it
	_, ginaKey := v.guest(t, "gus", lodger, 0)
	v.stayBetween(t, clock, "casa", "gus", -1, 1)
	casa := sortedUIDs(c1[1], c1[3], c3[2])
	if got := sortedUIDs(v.me(t, ginaKey).Scope.Apartments[0].Rooms...); !slices.Equal(got, casa) {
		t.Fatalf("casa's rooms %v, want %v", got, casa)
	}
	setHiddenAs(t, v.rig, "secret", 0x0a0207)
	if got := sortedUIDs(v.me(t, ginaKey).Scope.Apartments[0].Rooms...); !slices.Equal(got, sortedUIDs(c1[1], c3[2])) {
		t.Errorf("with a room hidden: %v", got)
	}
}

// A coming stay that a write ends is deleted, and no list shows it.
func TestMeStaysLeaveOutAStayThatWasEnded(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC))
	v := startViewRigAt(t, clock)
	_, key := v.guest(t, "ena", lodger0(t, v), 0)
	coming := v.stayBetween(t, clock, "casa", "ena", 5, 6)
	if got := v.stays(t, key); len(got) != 1 || got[0].ID != coming.ID {
		t.Fatalf("before: %+v", got)
	}
	if _, deleted, err := v.st.EndStay(t.Context(), "casa", "ena", coming.ID, false, 0); err != nil || !deleted {
		t.Fatalf("EndStay: %v %v", deleted, err)
	}
	if got := v.stays(t, key); len(got) != 0 {
		t.Errorf("after: %+v", got)
	}
}

// lodger0 adds a role that holds read alone and returns its key.
func lodger0(t *testing.T, v viewRig) string {
	t.Helper()
	if _, err := v.st.AddRole(t.Context(), store.Role{Key: "plain-guest", Capabilities: []string{"read"}}, 0); err != nil {
		t.Fatal(err)
	}
	return "plain-guest"
}
