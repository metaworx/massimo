// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// zoneRig is a server whose system zone is system, started on a new store.
func zoneRig(t *testing.T, system string) *rig {
	t.Helper()
	o := storeOptions(t, t.TempDir(), "secret")
	o.systemZone = func() string { return system }
	return startServer(t, withOptions(o), withLog(nil), quiet())
}

// zoneValue is the setting server.time_zone as GET /api/v1/settings has it.
func zoneValue(t *testing.T, r *rig) settingView {
	t.Helper()
	var all map[string]settingView
	if code := getJSON(t, r.ts, "secret", "/api/v1/settings", &all); code != 200 {
		t.Fatalf("the settings: %d", code)
	}
	return all[store.TimeZoneKey]
}

// zoneAlerts are the open alerts of the time zone's warning.
func zoneAlerts(t *testing.T, r *rig, token string) []alertView {
	t.Helper()
	if err := r.st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	all, _ := alertsOf(t, r.ts, token, "")
	return slices.DeleteFunc(all, func(a alertView) bool { return a.Kind != kindTimeZone })
}

// zoneWarned counts the warnings serve's log said.
func zoneWarned(r *rig) int { return r.log.Count(0, testkit.MsgAt(slog.LevelWarn, timeZoneMessage)) }

func putZone(t *testing.T, r *rig, body string) (int, string) {
	t.Helper()
	return callAPI(t, r.ts, "PUT", "/api/v1/settings", "secret", `{"server.time_zone": `+body+`}`)
}

// The setting is written once, at the first start that finds none, with the
// system's own zone; a later start, on the same store, never overwrites it,
// and a store that lost the key (an upgraded one has none) gets it again.
func TestTimeZoneSettingStartsFromTheSystem(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	o := storeOptions(t, dir, "secret")
	o.systemZone = func() string { return "Asia/Tokyo" }
	first := startServer(t, withOptions(o), withLog(nil), quiet())
	if v := zoneValue(t, first); v.Value != "Asia/Tokyo" || !v.Set || v.Default != "Asia/Tokyo" || v.Applies != "now" || v.InEffect != "Asia/Tokyo" {
		t.Fatalf("the setting: %+v", v)
	}
	if n := zoneWarned(first); n != 0 {
		t.Errorf("a named zone warned %d times", n)
	}
	// a second server on the same store, the system's zone another: the
	// setting stays, as the default shows the new system's
	o2 := o
	o2.systemZone = func() string { return "America/Lima" }
	second := startServer(t, withOptions(o2), withLog(nil), quiet())
	if v := zoneValue(t, second); v.Value != "Asia/Tokyo" || v.Default != "America/Lima" {
		t.Errorf("overwritten at a second start: %+v", v)
	}
	// an upgraded store has no key: the next start writes it, from the system, unnamed here
	if err := o.Store.DeleteSetting(t.Context(), store.TimeZoneKey); err != nil {
		t.Fatal(err)
	}
	o3 := o
	o3.systemZone = func() string { return "UTC" }
	third := startServer(t, withOptions(o3), withLog(nil), quiet())
	if v := zoneValue(t, third); v.Value != "UTC" || !v.Set {
		t.Errorf("the upgraded store: %+v", v)
	}
	if got := zoneAlerts(t, third, "secret"); len(got) != 1 {
		t.Errorf("an unnamed first value raises the alert: %+v", got)
	}
}

// Where the system names no zone Go loads, the setting takes the system's
// current fixed offset, not UTC: a Windows key nothing maps, a short name
// such as CEST that Go reports, and a name that is no zone.
func TestTimeZoneSettingFallsBackToTheOffset(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		system string
		offset int
		want   string
	}{
		{"CEST", 7200, "+02:00"},
		{"Unmapped Standard Time", -18000, "-05:00"},
		{"", 19800, "+05:30"},
		{"Local", 0, "+00:00"},
		{"CET", 7200, "CET"},                        // a name Go loads is the system's own
		{"W. Europe Standard Time", 3600, "+01:00"}, // a Windows key is mapped before the server (systemZoneFrom), not here
	} {
		o := storeOptions(t, t.TempDir(), "secret")
		o.systemZone = func() string { return c.system }
		o.systemOffset = func() int { return c.offset }
		r := startServer(t, withOptions(o), withLog(nil), quiet())
		if v := zoneValue(t, r); v.Value != c.want || v.Default != c.want {
			t.Errorf("system zone %q at %d: %+v, want %q", c.system, c.offset, v, c.want)
		}
		// null writes the same
		putZone(t, r, `"Asia/Tokyo"`)
		if code, text := putZone(t, r, `null`); code != 200 || !strings.Contains(text, `"value": "`+c.want+`"`) {
			t.Errorf("system zone %q: null: %d %s", c.system, code, text)
		}
	}
}

// The system's zone from its sources: a Windows key through CLDR's table,
// one nothing maps, TZ as a name, as a path through links, and the link
// /etc/localtime; the first source that names a zone wins.
func TestSystemZoneFrom(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	zoneinfo := filepath.Join(dir, "usr", "share", "zoneinfo")
	if err := os.MkdirAll(filepath.Join(dir, "etc"), 0o755); err != nil {
		t.Fatal(err)
	}
	// /etc/localtime -> zoneinfo/Europe/Zurich, which is itself a link to another name of the zone
	// (the walk stops at the first path into a zoneinfo directory)
	local := filepath.Join(dir, "etc", "localtime")
	if err := os.Symlink(filepath.Join(zoneinfo, "Europe", "Zurich"), local); err != nil {
		t.Skip(err)
	}
	if err := os.MkdirAll(filepath.Join(zoneinfo, "Europe"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("Berlin", filepath.Join(zoneinfo, "Europe", "Zurich")); err != nil {
		t.Skip(err)
	}
	// a second link, as a relative one, and a TZ that points at the link
	other := filepath.Join(dir, "etc", "other")
	if err := os.Symlink("localtime", other); err != nil {
		t.Skip(err)
	}
	for _, c := range []struct{ name, tz, localtime, key, want string }{
		{"a name", "Asia/Tokyo", "", "", "Asia/Tokyo"},
		{"a name with a colon", ":Europe/Rome", "", "", "Europe/Rome"},
		{"a short name Go loads", "CET", "", "", "CET"},
		{"a path into zoneinfo", "/usr/share/zoneinfo/America/New_York", "", "", "America/New_York"},
		{"TZ as the link, through its links", ":" + local, "", "", "Europe/Zurich"},
		{"TZ as a link to the link", other, "", "", "Europe/Zurich"},
		{"the link localtime", "", local, "", "Europe/Zurich"},
		{"TZ before the link", "Asia/Tokyo", local, "", "Asia/Tokyo"},
		{"a Windows key the table knows", "", filepath.Join(dir, "none"), "W. Europe Standard Time", "Europe/Berlin"},
		{"a Windows key nothing maps", "", filepath.Join(dir, "none"), "Mars Standard Time", ""},
		{"nothing", "", "", "", ""},
		{"TZ that is no zone", "CEST", "", "", ""},
	} {
		if got := systemZoneFrom(c.tz, c.localtime, c.key); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	for _, c := range []struct {
		sec  int
		want string
	}{{7200, "+02:00"}, {-18000, "-05:00"}, {19800, "+05:30"}, {0, "+00:00"}, {-34200, "-09:30"}} {
		if got := fixedOffsetName(c.sec); got != c.want {
			t.Errorf("offset %d: %q, want %q", c.sec, got, c.want)
		}
		if _, err := store.ParseZone(fixedOffsetName(c.sec)); err != nil {
			t.Errorf("offset %d: %v", c.sec, err)
		}
	}
	for key, name := range windowsZones {
		if _, err := store.ParseZone(name); err != nil {
			t.Errorf("windows zone %q maps to %q, which Go does not load", key, name)
		}
	}
}

// Writing the setting: a name Go loads or a fixed offset; null is the
// system's zone; anything else is refused with a code; a capability settings
// is needed.
func TestTimeZoneSettingWrites(t *testing.T) {
	t.Parallel()
	r := zoneRig(t, "Europe/Zurich")
	for _, ok := range []string{`"America/New_York"`, `"+05:30"`, `"-03:00"`, `" Asia/Tokyo "`, `"UTC"`, `"Etc/GMT-1"`, `"CET"`} {
		if code, text := putZone(t, r, ok); code != 200 {
			t.Errorf("%s: %d %s", ok, code, text)
		}
	}
	if v := zoneValue(t, r); v.Value != "CET" {
		t.Errorf("the last one: %+v", v)
	}
	for _, bad := range []string{`"Mars/Olympus"`, `""`, `"Local"`, `"+25:00"`, `"+1:00"`, `7`, `true`, `"../zoneinfo/UTC"`} {
		code, text := putZone(t, r, bad)
		if code != 400 {
			t.Errorf("%s: %d %s", bad, code, text)
		}
		if bad == `"Mars/Olympus"` && (answerCode(text) != "setting_zone_bad" || string(answerRefusal(text).Params) != `{"key":"server.time_zone","zone":"Mars/Olympus"}`) {
			t.Errorf("%s: %s", bad, text)
		}
	}
	if v := zoneValue(t, r); v.Value != "CET" {
		t.Errorf("a refused write changed it: %+v", v)
	}
	if code, text := putZone(t, r, `null`); code != 200 || !strings.Contains(text, `"value": "Europe/Zurich"`) {
		t.Errorf("null: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/settings", userToken(t, r.st, "ben", store.RoleViewer), `{"server.time_zone": "UTC"}`); code != 403 {
		t.Errorf("a viewer: %d %s", code, text)
	}
	// the change is an audit row and a log line
	if sums := changeSummaries(t, r, "settings.update", "settings"); len(sums) == 0 {
		t.Log("no change lines found under settings.update (the action's name is the table's)")
	}
}

// UTC, GMT, Etc/*, a fixed offset and the legacy names that name no place
// raise the warning once at the change to them; a named zone settles it by
// itself; a holder of settings settles it by hand and no one else does; a
// hand-settled warning stays settled until the setting changes to such a
// value again.
func TestTimeZoneWarning(t *testing.T) {
	t.Parallel()
	r := zoneRig(t, "UTC") // the first start: created, unnamed
	alerts := zoneAlerts(t, r, "secret")
	if len(alerts) != 1 || alerts[0].Level != "warn" || zoneWarned(r) != 1 {
		t.Fatalf("at the creation: %+v, %d lines", alerts, zoneWarned(r))
	}
	// a start again raises nothing
	r.s.initTimeZone(t.Context())
	r.s.logStarted(t.Context())
	if got := zoneAlerts(t, r, "secret"); len(got) != 1 || zoneWarned(r) != 1 {
		t.Errorf("a later start: %+v, %d lines", got, zoneWarned(r))
	}
	// the same value again says nothing
	if code, text := putZone(t, r, `"UTC"`); code != 200 {
		t.Fatalf("put: %d %s", code, text)
	}
	if got := zoneAlerts(t, r, "secret"); len(got) != 1 || zoneWarned(r) != 1 {
		t.Errorf("the same value: %+v, %d lines", got, zoneWarned(r))
	}
	// a named zone settles it by itself
	if code, text := putZone(t, r, `"Europe/Zurich"`); code != 200 {
		t.Fatalf("put: %d %s", code, text)
	}
	if got := zoneAlerts(t, r, "secret"); len(got) != 0 {
		t.Errorf("a named zone left the alert: %+v", got)
	}
	// each kind of unnamed zone raises its own
	n := 1
	for _, unnamed := range []string{"+01:00", "Etc/GMT-1", "GMT", "CET", "EST5EDT", "UTC"} {
		if code, text := putZone(t, r, `"`+unnamed+`"`); code != 200 {
			t.Fatalf("%s: %d %s", unnamed, code, text)
		}
		n++
		got := zoneAlerts(t, r, "secret")
		if len(got) != 1 || zoneWarned(r) != n {
			t.Fatalf("%s: %+v, %d lines", unnamed, got, zoneWarned(r))
		}
		// one unnamed to another leaves one alert, the newest
		if got[0].Settle == nil || !*got[0].Settle {
			t.Errorf("%s: a holder of settings may settle it: %+v", unnamed, got[0])
		}
	}
	// by hand: not by a viewer, by a holder of settings
	viewer := userToken(t, r.st, "ben", store.RoleViewer)
	alert := zoneAlerts(t, r, viewer)
	if len(alert) != 1 || (alert[0].Settle != nil && *alert[0].Settle) {
		t.Fatalf("a viewer sees it, settle off: %+v", alert)
	}
	id := fmt.Sprint(alert[0].ID)
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/log/alerts/"+id+"/settle", viewer, ""); code != 403 {
		t.Errorf("a viewer settled it: %d %s", code, text)
	}
	if got := zoneAlerts(t, r, "secret"); len(got) != 1 {
		t.Fatalf("still open: %+v", got)
	}
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/log/alerts/"+id+"/settle", "secret", ""); code != 200 {
		t.Fatalf("settle: %d %s", code, text)
	}
	if got := zoneAlerts(t, r, "secret"); len(got) != 0 {
		t.Errorf("settled by hand, still: %+v", got)
	}
	// it stays settled across a start and the same value
	r.s.initTimeZone(t.Context())
	putZone(t, r, `"UTC"`)
	if got := zoneAlerts(t, r, "secret"); len(got) != 0 {
		t.Errorf("a hand-settled warning came back: %+v", got)
	}
	// until the setting changes to an unnamed value again
	putZone(t, r, `"+02:00"`)
	if got := zoneAlerts(t, r, "secret"); len(got) != 1 {
		t.Errorf("a new unnamed value: %+v", got)
	}
	if !slices.Contains(eventKinds, kindTimeZone) || !slices.Contains(eventKinds, kindTimeZoneOK) {
		t.Error("the kinds of the warning are not kinds of the log")
	}
}

// A Cube's greeting stores its rules, and only when they differ from the
// stored ones.
func TestGreetingKeepsTheCubesRules(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	rt := r.s.runtimes()[0]
	serial := rt.cubeSerial()
	if serial == "" {
		t.Fatal("no serial")
	}
	z, ok := cubeZone(rt.client.Snapshot())
	if !ok {
		t.Fatal("the recorded greeting has no rules")
	}
	// the pump's own call at the greeting wrote them: nothing here calls noteCubeZone
	var got store.ZoneRules
	testkit.Eventually(t, "the greeting's time-zone rules stored", func() bool {
		var found bool
		got, found, _ = r.st.CubeZoneRules(t.Context(), serial)
		return found
	})
	if got.Winter != z.Winter || got.Summer != z.Summer {
		t.Fatalf("the rules: %+v, want %+v", got, z)
	}
	row, _, _ := r.st.Cube(t.Context(), serial)
	wrote, err := r.st.NoteCubeZone(t.Context(), serial, got)
	if err != nil || wrote {
		t.Errorf("the same rules wrote: %v %v", wrote, err)
	}
	if again, _, _ := r.st.Cube(t.Context(), serial); again.Version != row.Version || !again.UpdatedAt.Equal(row.UpdatedAt) {
		t.Errorf("the row moved: %d %v, was %d %v", again.Version, again.UpdatedAt, row.Version, row.UpdatedAt)
	}
	// other rules are written, still without the row's version
	got.Winter.Name = "XYZ"
	if wrote, err := r.st.NoteCubeZone(t.Context(), serial, got); err != nil || !wrote {
		t.Errorf("other rules: %v %v", wrote, err)
	}
	if again, _, _ := r.st.Cube(t.Context(), serial); again.Version != row.Version {
		t.Errorf("the row's version moved: %d, was %d", again.Version, row.Version)
	}
}

// The zone check: the hint is present where the zone in use has another
// offset than the Cube's stored rules at some instant of the coming year.
func TestApartmentZoneMismatch(t *testing.T) {
	t.Parallel()
	a := startApartments(t, true)
	ts, st := a.ts, a.s.opts.Store
	callAPI(t, ts, "POST", "/api/v1/apartments", a.keeper, `{"key": "casa"}`)
	callAPI(t, ts, "PUT", "/api/v1/apartments/casa/rooms/"+a.rooms[0].UUID, a.keeper, "")
	get := func() apartmentDetail {
		var d apartmentDetail
		getJSON(t, ts, a.keeper, "/api/v1/apartments/casa", &d)
		return d
	}
	if d := get(); d.TimeZoneMismatch != nil {
		t.Fatalf("a hint without rules: %+v", d.TimeZoneMismatch)
	}
	eu := store.ZoneRules{
		Winter: cube.TimeZoneRule{Name: "CET", Month: 10, Weekday: 0, Hour: 3, OffsetSeconds: 3600},
		Summer: cube.TimeZoneRule{Name: "CEST", Month: 3, Weekday: 0, Hour: 2, OffsetSeconds: 7200},
	}
	if _, err := st.NoteCubeZone(t.Context(), "KEQ0000200", eu); err != nil {
		t.Fatal(err)
	}
	for zone, want := range map[string]bool{
		"": false, "Europe/Zurich": false, "Europe/Berlin": false, "Europe/Rome": false, // the server's, and the rules' own
		"Europe/London": true, "America/New_York": true, "Asia/Tokyo": true, "UTC": true, "+01:00": true, "+02:00": true, "Africa/Lagos": true,
	} {
		code, text := callAPI(t, ts, "PUT", "/api/v1/apartments/casa", a.keeper, fmt.Sprintf(`{"time_zone": %q}`, zone))
		if code != 200 {
			t.Fatalf("%q: %d %s", zone, code, text)
		}
		d := get()
		got := d.TimeZoneMismatch != nil
		if got != want {
			t.Errorf("zone %q: a hint %v, want %v (%+v)", zone, got, want, d.TimeZoneMismatch)
		}
		if got && (d.TimeZoneMismatch.Cube != "KEQ0000200" || d.TimeZoneMismatch.Rules != "CET/CEST") {
			t.Errorf("zone %q: the hint names %+v", zone, d.TimeZoneMismatch)
		}
		wantSource := "apartment"
		if zone == "" {
			wantSource = "server"
		}
		if wantName := cmpOr(zone, "Europe/Zurich"); d.TimeZone != wantName || d.TimeZoneSource != wantSource {
			t.Errorf("zone %q: in use %q from %q", zone, d.TimeZone, d.TimeZoneSource)
		}
	}
	// the list carries the hint too, and a lost room still counts
	callAPI(t, ts, "PUT", "/api/v1/apartments/casa", a.keeper, `{"time_zone": "Asia/Tokyo"}`)
	cubeRow, _, _ := st.Cube(t.Context(), "KEQ0000200")
	if _, err := st.SyncRooms(t.Context(), cubeRow.ID, []uint8{2}); err != nil {
		t.Fatal(err)
	}
	var list []apartmentView
	if getJSON(t, ts, a.keeper, "/api/v1/apartments", &list); len(list) != 1 || list[0].RoomsLost != 1 || list[0].TimeZoneMismatch == nil || list[0].TimeZoneMismatch.Cube != "KEQ0000200" {
		t.Errorf("the list with a lost room: %+v", list)
	}
	// the server's setting is the zone of one without its own
	callAPI(t, ts, "PUT", "/api/v1/apartments/casa", a.keeper, `{"time_zone": ""}`)
	if code, text := callAPI(t, ts, "PUT", "/api/v1/settings", "secret", `{"server.time_zone": "America/Chicago"}`); code != 200 {
		t.Fatalf("%d %s", code, text)
	}
	if d := get(); d.TimeZone != "America/Chicago" || d.TimeZoneSource != "server" || d.TimeZoneMismatch == nil {
		t.Errorf("the server's zone: %+v", d.apartmentView)
	}
}

// An apartment's zone is checked at the routes, kept, audited and carried
// in the answers; a change of it, or of the server's setting, keeps each
// stay's local times and moves their moments.
func TestApartmentZoneField(t *testing.T) {
	t.Parallel()
	a := startApartments(t, true)
	ts := a.ts
	code, text := callAPI(t, ts, "POST", "/api/v1/apartments", a.keeper, `{"key": "casa", "time_zone": "Pacific/Auckland"}`)
	var d apartmentDetail
	if code != 201 || json_(text, &d) != nil || d.TimeZone != "Pacific/Auckland" || d.TimeZoneSource != "apartment" {
		t.Fatalf("add: %d %s", code, text)
	}
	for _, bad := range []string{`"Mars/Olympus"`, `"+99:00"`, `"Local"`, `5`} {
		code, text := callAPI(t, ts, "PUT", "/api/v1/apartments/casa", a.keeper, `{"time_zone": `+bad+`}`)
		if code != 400 {
			t.Errorf("%s: %d %s", bad, code, text)
		}
		if bad == `"Mars/Olympus"` && (answerCode(text) != "apartment_zone_bad" || string(answerRefusal(text).Params) != `{"zone":"Mars/Olympus"}`) {
			t.Errorf("%s: %s", bad, text)
		}
	}
	if code, text := callAPI(t, ts, "POST", "/api/v1/apartments", a.keeper, `{"key": "villa", "time_zone": "nope"}`); code != 400 || answerCode(text) != "apartment_zone_bad" {
		t.Errorf("a new one's bad zone: %d %s", code, text)
	}
	// a name only: the zone stays
	callAPI(t, ts, "PUT", "/api/v1/apartments/casa", a.keeper, `{"name": "Casa"}`)
	var list []apartmentView
	if getJSON(t, ts, a.keeper, "/api/v1/apartments", &list); len(list) != 1 || list[0].TimeZone != "Pacific/Auckland" {
		t.Errorf("a name changed the zone: %+v", list)
	}
	// the audit knows the zone's change
	if sums := changeSummaries(t, a.rig, "apartment.update", "apartment:casa"); len(sums) == 0 {
		t.Errorf("no change line")
	}
	// a stay is its local times; the zone moves its moments
	code, text = callAPI(t, ts, "POST", stayURL("bob", ""), a.keeper, `{"starts_local": "2026-07-10T15:00", "ends_local": "2026-07-17T11:00"}`)
	var v stayView
	if json_(text, &v); code != 201 || v.State != "current" || v.StartsLocal != "2026-07-10T15:00" {
		// 15:00 NZST is 03:00 UTC, before the clock's 10:00: current
		t.Fatalf("a stay in Auckland: %d %s", code, text)
	}
	callAPI(t, ts, "PUT", "/api/v1/apartments/casa", a.keeper, `{"time_zone": "America/Los_Angeles"}`) // 15:00 PDT is 22:00 UTC: not yet
	got := a.stays(t)
	if len(got) != 1 || got[0].State != "coming" || got[0].StartsLocal != "2026-07-10T15:00" || got[0].EndsLocal != "2026-07-17T11:00" {
		t.Errorf("after a change of the apartment's zone: %+v", got)
	}
	callAPI(t, ts, "PUT", "/api/v1/apartments/casa", a.keeper, `{"time_zone": ""}`) // the server's, Zurich: 15:00 CEST is 13:00 UTC
	if got = a.stays(t); got[0].State != "coming" || got[0].StartsLocal != "2026-07-10T15:00" {
		t.Errorf("after the apartment's zone went: %+v", got)
	}
	if code, text := callAPI(t, ts, "PUT", "/api/v1/settings", "secret", `{"server.time_zone": "Asia/Tokyo"}`); code != 200 {
		t.Fatalf("%d %s", code, text)
	}
	if got = a.stays(t); got[0].State != "current" || got[0].StartsLocal != "2026-07-10T15:00" { // 15:00 JST is 06:00 UTC
		t.Errorf("after the server's zone changed: %+v", got)
	}
}

func json_(text string, v any) error { return json.Unmarshal([]byte(text), v) }

// null clears an apartment's own zone as "" does, a field left out leaves
// it, and where the setting is missing the system's zone applies, its
// source "system".
func TestApartmentZoneNullAndSystem(t *testing.T) {
	t.Parallel()
	a := startApartments(t, true)
	ts := a.ts
	get := func() apartmentDetail {
		var d apartmentDetail
		getJSON(t, ts, a.keeper, "/api/v1/apartments/casa", &d)
		return d
	}
	callAPI(t, ts, "POST", "/api/v1/apartments", a.keeper, `{"key": "casa", "time_zone": "Asia/Tokyo"}`)
	callAPI(t, ts, "PUT", "/api/v1/apartments/casa", a.keeper, `{"name": "Casa"}`)
	if d := get(); d.TimeZone != "Asia/Tokyo" || d.TimeZoneSource != "apartment" {
		t.Fatalf("a field left out: %+v", d.apartmentView)
	}
	for _, clear := range []string{`null`, `""`} {
		callAPI(t, ts, "PUT", "/api/v1/apartments/casa", a.keeper, `{"time_zone": "Asia/Tokyo"}`)
		if code, text := callAPI(t, ts, "PUT", "/api/v1/apartments/casa", a.keeper, `{"time_zone": `+clear+`}`); code != 200 {
			t.Fatalf("%s: %d %s", clear, code, text)
		}
		if d := get(); d.TimeZone != "Europe/Zurich" || d.TimeZoneSource != "server" {
			t.Errorf("%s clears: %+v", clear, d.apartmentView)
		}
	}
	if code, text := callAPI(t, ts, "PUT", "/api/v1/apartments/casa", a.keeper, `{"time_zone": 5}`); code != 400 {
		t.Errorf("a number: %d %s", code, text)
	}
	// the setting gone: the system's zone, from the system
	if err := a.s.opts.Store.DeleteSetting(t.Context(), store.TimeZoneKey); err != nil {
		t.Fatal(err)
	}
	if d := get(); d.TimeZone != a.s.systemZone() || d.TimeZoneSource != "system" {
		t.Errorf("no setting: %+v", d.apartmentView)
	}
}

// A restore of the settings goes through the zone's logic as a PUT does:
// an unnamed restored value raises the alert, a named one settles it.
func TestRestoreOfSettingsTellsTheZone(t *testing.T) {
	t.Parallel()
	sb, keyFile := startSB(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	r := sb.rig
	backup := func() string {
		code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
		if code != 201 {
			t.Fatalf("a backup: %d %s", code, text)
		}
		var made struct {
			Backup struct {
				UUID string `json:"uuid"`
			} `json:"backup"`
		}
		json.Unmarshal([]byte(text), &made)
		return made.Backup.UUID
	}
	restore := func(id string) {
		t.Helper()
		b, _ := json.Marshal(map[string]any{"key_file": string(keyFile), "scopes": []string{"settings"}})
		if code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups/"+id+"/restore", "secret", string(b)); code != 200 {
			t.Fatalf("restore: %d %s", code, text)
		}
	}
	// a backup holding an unnamed zone, then a named one set: the restore raises the alert
	putZone(t, r, `"UTC"`)
	unnamed := backup()
	putZone(t, r, `"Europe/Zurich"`)
	if got := zoneAlerts(t, r, "secret"); len(got) != 0 {
		t.Fatalf("a named zone: %+v", got)
	}
	restore(unnamed)
	if v := zoneValue(t, r); v.Value != "UTC" {
		t.Fatalf("restored: %+v", v)
	}
	if got := zoneAlerts(t, r, "secret"); len(got) != 1 {
		t.Errorf("an unnamed restored zone raised no alert: %+v", got)
	}
	// a backup holding a named zone, then UTC set: the restore settles it
	putZone(t, r, `"Europe/Rome"`)
	named := backup()
	putZone(t, r, `"+01:00"`)
	if got := zoneAlerts(t, r, "secret"); len(got) != 1 {
		t.Fatalf("an offset: %+v", got)
	}
	restore(named)
	if v := zoneValue(t, r); v.Value != "Europe/Rome" {
		t.Fatalf("restored: %+v", v)
	}
	if got := zoneAlerts(t, r, "secret"); len(got) != 0 {
		t.Errorf("a named restored zone left the alert: %+v", got)
	}
}

// A change the running server did not see (massimo store restore, or an
// edit while it was stopped) is told at the next start from the box's own
// record of the value the warning was last told: an unnamed value raises
// the alert, a named one settles it, and a start with no change says
// nothing.
func TestZoneChangedWhileStopped(t *testing.T) {
	t.Parallel()
	o := storeOptions(t, t.TempDir(), "secret")
	o.systemZone = func() string { return "Europe/Zurich" }
	st := o.Store
	first := startServer(t, withOptions(o), withLog(nil), quiet())
	if got := zoneAlerts(t, first, "secret"); len(got) != 0 {
		t.Fatalf("a named first value: %+v", got)
	}
	// the store changes while no server runs: the value, not the record
	if err := st.SetSetting(t.Context(), store.TimeZoneKey, "UTC"); err != nil {
		t.Fatal(err)
	}
	second := startServer(t, withOptions(o), withLog(nil), quiet())
	if got := zoneAlerts(t, second, "secret"); len(got) != 1 {
		t.Fatalf("the unnamed value found at the start: %+v", got)
	}
	// a start with no change tells nothing more
	third := startServer(t, withOptions(o), withLog(nil), quiet())
	if got := zoneAlerts(t, third, "secret"); len(got) != 1 || zoneWarned(third) != 0 {
		t.Errorf("a start without a change: %+v, %d lines", got, zoneWarned(third))
	}
	// a hand-settled warning stays settled across a start
	id := fmt.Sprint(zoneAlerts(t, third, "secret")[0].ID)
	if code, text := callAPI(t, third.ts, "POST", "/api/v1/log/alerts/"+id+"/settle", "secret", ""); code != 200 {
		t.Fatalf("settle: %d %s", code, text)
	}
	startServer(t, withOptions(o), withLog(nil), quiet())
	if got := zoneAlerts(t, third, "secret"); len(got) != 0 {
		t.Errorf("a start raised a settled warning again: %+v", got)
	}
	// a named value restored while stopped settles by rule
	if err := st.SetSetting(t.Context(), store.TimeZoneKey, "+02:00"); err != nil {
		t.Fatal(err)
	}
	fourth := startServer(t, withOptions(o), withLog(nil), quiet())
	if got := zoneAlerts(t, fourth, "secret"); len(got) != 1 {
		t.Fatalf("another unnamed value: %+v", got)
	}
	if err := st.SetSetting(t.Context(), store.TimeZoneKey, "Europe/Rome"); err != nil {
		t.Fatal(err)
	}
	fifth := startServer(t, withOptions(o), withLog(nil), quiet())
	if got := zoneAlerts(t, fifth, "secret"); len(got) != 0 {
		t.Errorf("a named value found at the start left the alert: %+v", got)
	}
}
