// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/view"
)

// asking sends a request with an Accept-Language header (lang, "" for
// none) and the token ("" for an open server), and returns the status and
// the body.
func asking(t *testing.T, r *rig, method, path, token, lang, body string) (int, string) {
	t.Helper()
	var rd io.Reader
	if body != "" {
		rd = strings.NewReader(body)
	}
	req, _ := http.NewRequest(method, r.ts.URL+path, rd)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if lang != "" {
		req.Header.Set("Accept-Language", lang)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// nameOf reads the name of the room or the device with id (a room's id, a
// device's radio address) from a list answer.
func nameOf(t *testing.T, text string, rooms bool, id any) string {
	t.Helper()
	var list []map[string]any
	if err := json.Unmarshal([]byte(text), &list); err != nil {
		t.Fatalf("not a list: %v: %s", err, text)
	}
	key := "rf_address"
	if rooms {
		key = "id"
	}
	for _, e := range list {
		if e[key] == id {
			return e["name"].(string)
		}
	}
	t.Fatalf("no entry %v in %s", id, text)
	return ""
}

// The Accept-Language header: the first range by q whose primary subtag
// is one of the six; a range with q=0 is none; ties keep their order.
func TestAcceptedLanguage(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"":                          "",
		"de":                        "de",
		"de-CH,de;q=0.9,en;q=0.8":   "de",
		"fr;q=0.5, it;q=0.9":        "it",
		"es, pt;q=0.9, pl;q=0.1":    "pl",
		"es, pt":                    "",
		"*":                         "",
		"en;q=0, nl;q=0.2":          "nl",
		"EN-us , de;q=0.5":          "en",
		"de;q=bad, fr":              "fr",
		"nl;q=0.5, fr;q=0.5":        "nl",
		"xx-de, de-AT;q=0.1":        "de",
		"it ;q=0.3 ; foo=bar, fr":   "fr",
		"zh-Hant, ja;q=0.8, en;q=0": "",
	} {
		if got := acceptedLanguage(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

// The resolver's order: the label in the caller's language, the label for
// no language, the stored name, and for a built-in role its text in the
// caller's language, English where that has none.
func TestResolverOrder(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	// step 4: the text of the key in the UI's files, in the caller's
	// language, English for none
	for _, lang := range []string{"de", "en", "", "fr", "es"} {
		_, text := asking(t, r, "GET", "/api/v1/roles", "", lang, "")
		var out struct{ Roles []roleView }
		if err := json.Unmarshal([]byte(text), &out); err != nil {
			t.Fatal(err)
		}
		var got string
		for _, ro := range out.Roles {
			if ro.Key == "manager" {
				got = ro.Name
			}
		}
		if want := builtinRoleText(lang, "manager"); got != want || got == "" {
			t.Errorf("step 4, %q: %q, want %q", lang, got, want)
		}
	}
	if builtinRoleText("de", "manager") == builtinRoleText("en", "manager") || builtinRoleText("es", "manager") != builtinRoleText("en", "manager") {
		t.Errorf("the texts: de %q, en %q, es %q", builtinRoleText("de", "manager"), builtinRoleText("en", "manager"), builtinRoleText("es", "manager"))
	}
	// step 3: a stored name beats the built-in text
	if code, text := asking(t, r, "PUT", "/api/v1/roles/manager", "", "", `{"name": "Boss"}`); code != 200 {
		t.Fatalf("rename: %d %s", code, text)
	}
	roleName := func(lang string) string {
		_, text := asking(t, r, "GET", "/api/v1/roles", "", lang, "")
		var out struct{ Roles []roleView }
		if err := json.Unmarshal([]byte(text), &out); err != nil {
			t.Fatal(err)
		}
		for _, ro := range out.Roles {
			if ro.Key == "manager" {
				if ro.StoredName != "Boss" {
					t.Errorf("stored_name %q", ro.StoredName)
				}
				return ro.Name
			}
		}
		t.Fatal("no manager")
		return ""
	}
	if got := roleName("de"); got != "Boss" {
		t.Errorf("step 3: %q", got)
	}
	// step 2: the label for no language beats the stored name
	if code, text := asking(t, r, "PUT", "/api/v1/roles/manager/labels/default", "", "", `{"label": "Chef"}`); code != 200 {
		t.Fatalf("default label: %d %s", code, text)
	}
	if got := roleName("de"); got != "Chef" {
		t.Errorf("step 2: %q", got)
	}
	// step 1: the label in the caller's language beats both
	if code, text := asking(t, r, "PUT", "/api/v1/roles/manager/labels/de", "", "", `{"label": "Leiter"}`); code != 200 {
		t.Fatalf("de label: %d %s", code, text)
	}
	for lang, want := range map[string]string{"de": "Leiter", "de-CH, en;q=0.5": "Leiter", "en": "Chef", "": "Chef", "es": "Chef"} {
		if got := roleName(lang); got != want {
			t.Errorf("step 1, %q: %q, want %q", lang, got, want)
		}
	}
	// the label gone, the order falls back
	if code, _ := asking(t, r, "DELETE", "/api/v1/roles/manager/labels/de", "", "", ""); code != 200 {
		t.Fatalf("delete: %d", code)
	}
	if got := roleName("de"); got != "Chef" {
		t.Errorf("after the delete: %q", got)
	}
}

// A room's label route: set, read, resolved in the views by the caller's
// language, removed; the codes of a bad language and a bad label; a room
// the Cube lacks.
func TestRoomLabels(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	const base = confirmBase + "/rooms/1"
	if code, text := asking(t, r, "GET", base+"/labels", "", "", ""); code != 200 || strings.TrimSpace(strings.Join(strings.Fields(text), "")) != `{"labels":{}}` {
		t.Fatalf("no labels: %d %s", code, text)
	}
	_, text := asking(t, r, "GET", confirmBase+"/rooms", "", "de", "")
	if got := nameOf(t, text, true, float64(1)); got != "Wohnen" {
		t.Fatalf("the Cube's name: %q", got)
	}
	code, text := asking(t, r, "PUT", base+"/labels/de", "", "", `{"label": "  Wohnzimmer  "}`)
	if code != 200 || !strings.Contains(text, `"language": "de"`) || !strings.Contains(text, `"label": "Wohnzimmer"`) {
		t.Fatalf("put: %d %s", code, text)
	}
	if code, _ := asking(t, r, "PUT", base+"/labels/default", "", "", `{"label": "Salon"}`); code != 200 {
		t.Fatalf("put default: %d", code)
	}
	if code, _ := asking(t, r, "PUT", base+"/labels/FR", "", "", `{"label": "Salle"}`); code != 200 {
		t.Fatalf("put fr, in capitals: %d", code)
	}
	_, text = asking(t, r, "GET", base+"/labels", "", "", "")
	var got struct{ Labels map[string]string }
	if err := json.Unmarshal([]byte(text), &got); err != nil || len(got.Labels) != 3 || got.Labels["default"] != "Salon" || got.Labels["de"] != "Wohnzimmer" || got.Labels["fr"] != "Salle" {
		t.Fatalf("labels %s %v", text, err)
	}
	// in the views, in the caller's language, the room's devices' too
	for lang, want := range map[string]string{"de": "Wohnzimmer", "fr-CH": "Salle", "en": "Salon", "": "Salon"} {
		_, text := asking(t, r, "GET", confirmBase+"/rooms", "", lang, "")
		if got := nameOf(t, text, true, float64(1)); got != want {
			t.Errorf("rooms, %q: %q, want %q", lang, got, want)
		}
	}
	var cubeView struct {
		Rooms []view.Room `json:"room_list"`
	}
	_, text = asking(t, r, "GET", confirmBase, "", "de", "")
	if err := json.Unmarshal([]byte(text), &cubeView); err != nil {
		t.Fatal(err)
	}
	if len(cubeView.Rooms) == 0 || cubeView.Rooms[0].Name != "Wohnzimmer" {
		t.Errorf("the Cube's view: %s", text)
	}
	// the virtual wall thermostat of a room without a wall thermostat is the room's name
	// refused languages and labels
	for _, c := range []struct {
		lang, body, code string
	}{{"xx", `{"label": "x"}`, "label_language_bad"}, {"", `{"label": "x"}`, "label_language_bad"}, {"de", `{"label": " "}`, "label_bad"},
		{"de", `{"label": "` + strings.Repeat("x", 65) + `"}`, "label_bad"}, {"de", `{"label": "a` + "\\n" + `b"}`, "label_bad"}} {
		path := base + "/labels/" + c.lang
		if c.lang == "" {
			path = base + "/labels/%20"
		}
		if code, text := asking(t, r, "PUT", path, "", "", c.body); code != 400 || answerCode(text) != c.code {
			t.Errorf("PUT %s %s: %d %s", path, c.body, code, text)
		}
	}
	if code, text := asking(t, r, "PUT", base+"/labels/de", "", "", `{}`); code != 400 {
		t.Errorf("no label: %d %s", code, text)
	}
	if code, text := asking(t, r, "PUT", confirmBase+"/rooms/99/labels/de", "", "", `{"label": "x"}`); code != 404 || answerCode(text) != "room_unknown" {
		t.Errorf("no room: %d %s", code, text)
	}
	if code, text := asking(t, r, "GET", "/api/v1/cubes/KEQ0000999/rooms/1/labels", "", "", ""); code != 404 {
		t.Errorf("no Cube: %d %s", code, text)
	}
	// removed; a label that was not set is no error
	for range 2 {
		if code, text := asking(t, r, "DELETE", base+"/labels/de", "", "", ""); code != 200 || !strings.Contains(text, `"ok": true`) {
			t.Errorf("delete: %d %s", code, text)
		}
	}
	_, text = asking(t, r, "GET", confirmBase+"/rooms", "", "de", "")
	if got := nameOf(t, text, true, float64(1)); got != "Salon" {
		t.Errorf("after the delete: %q", got)
	}
	// the audit's row, a change per language
	rows := auditRows(t, r.ts, "", "?limit=1000")
	found := false
	for _, row := range rows {
		if row.Action == "room.label" {
			found = true
		}
	}
	if !found {
		t.Errorf("no room.label row among %d", len(rows))
	}
}

// A device's label route: the live life's, resolved in the device views;
// a room's virtual wall thermostat has none, and shows its room's name.
func TestDeviceLabels(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	const rf = "0a0202"
	base := confirmBase + "/devices/" + rf
	if code, text := asking(t, r, "PUT", base+"/labels/de", "", "", `{"label": "Fensterheizung"}`); code != 200 {
		t.Fatalf("put: %d %s", code, text)
	}
	if code, text := asking(t, r, "PUT", confirmBase+"/devices/"+strings.ToLower("MEQ0000202")+"/labels/en", "", "", `{"label": "Window radiator"}`); code != 200 {
		t.Fatalf("put by serial: %d %s", code, text)
	}
	if _, text := asking(t, r, "GET", base+"/labels", "", "", ""); !strings.Contains(text, "Fensterheizung") || !strings.Contains(text, "Window radiator") {
		t.Fatalf("labels: %s", text)
	}
	for lang, want := range map[string]string{"de": "Fensterheizung", "en-GB": "Window radiator", "it": "Heizung Wohnen Fenster"} {
		_, text := asking(t, r, "GET", confirmBase+"/devices", "", lang, "")
		if got := nameOf(t, text, false, rf); got != want {
			t.Errorf("devices, %q: %q, want %q", lang, got, want)
		}
		_, text = asking(t, r, "GET", base, "", lang, "")
		var one struct{ Name string }
		if err := json.Unmarshal([]byte(text), &one); err != nil || one.Name != want {
			t.Errorf("device, %q: %q, want %q (%v)", lang, one.Name, want, err)
		}
		// the room list carries the device too
		_, text = asking(t, r, "GET", confirmBase+"/rooms", "", lang, "")
		var list []view.Room
		if err := json.Unmarshal([]byte(text), &list); err != nil {
			t.Fatal(err)
		}
		seen := false
		for _, ro := range list {
			for _, d := range ro.Devices {
				if d.RFAddress == rf {
					seen = d.Name == want
				}
			}
		}
		if !seen {
			t.Errorf("rooms' devices, %q: not %q", lang, want)
		}
	}
	// a virtual wall thermostat: no labels of its own; its name is its room's
	for _, rfs := range []string{"room-2", "room-002"} {
		for _, m := range []string{"GET", "PUT", "DELETE"} {
			path := confirmBase + "/devices/" + rfs + "/labels"
			if m != "GET" {
				path += "/de"
			}
			if code, text := asking(t, r, m, path, "", "", `{"label": "x"}`); code != 404 {
				t.Errorf("%s %s: %d %s", m, path, code, text)
			}
		}
	}
	if code, text := asking(t, r, "PUT", confirmBase+"/devices/0a0fff/labels/de", "", "", `{"label": "x"}`); code != 404 || answerCode(text) != "device_unknown" {
		t.Errorf("no device: %d %s", code, text)
	}
	if code, text := asking(t, r, "PUT", confirmBase+"/rooms/2/labels/de", "", "", `{"label": "Schlafzimmer"}`); code != 200 {
		t.Fatalf("room label: %d %s", code, text)
	}
	_, text := asking(t, r, "GET", confirmBase+"/devices/room-2", "", "de", "")
	var vd struct {
		Name    string
		Virtual bool
	}
	if err := json.Unmarshal([]byte(text), &vd); err != nil || !vd.Virtual || vd.Name != "Schlafzimmer" {
		t.Errorf("the virtual wall thermostat: %s", text)
	}
	if code, _ := asking(t, r, "DELETE", base+"/labels/de", "", "", ""); code != 200 {
		t.Errorf("delete")
	}
}

// An apartment's and a role's label routes: resolved in the apartment
// (its rooms' names too, by the room's own label), the roles, and in me.
func TestApartmentAndRoleLabels(t *testing.T) {
	t.Parallel()
	a := startApartments(t, true)
	owner := "secret"
	if code, text := callAPI(t, a.ts, "POST", "/api/v1/apartments", owner, `{"key": "casa", "name": "Casa"}`); code != 201 {
		t.Fatalf("apartment: %d %s", code, text)
	}
	if code, text := callAPI(t, a.ts, "PUT", "/api/v1/apartments/casa/labels/de", owner, `{"label": "Wohnung Casa"}`); code != 200 {
		t.Fatalf("label: %d %s", code, text)
	}
	nameIn := func(lang string) string {
		req, _ := http.NewRequest("GET", a.ts.URL+"/api/v1/apartments/casa", nil)
		req.Header.Set("Authorization", "Bearer "+owner)
		req.Header.Set("Accept-Language", lang)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var v apartmentView
		if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
			t.Fatal(err)
		}
		return v.Name
	}
	if got := nameIn("de"); got != "Wohnung Casa" {
		t.Errorf("de: %q", got)
	}
	if got := nameIn("en"); got != "Casa" {
		t.Errorf("en: %q", got)
	}
	// by key or by uid, the same row
	_, text := callAPI(t, a.ts, "GET", "/api/v1/apartments/casa", owner, "")
	var v apartmentView
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, a.ts, "GET", "/api/v1/apartments/"+v.UID+"/labels", owner, ""); code != 200 || !strings.Contains(text, "Wohnung Casa") {
		t.Errorf("by uid: %d %s", code, text)
	}
	if code, text := callAPI(t, a.ts, "PUT", "/api/v1/apartments/nowhere/labels/de", owner, `{"label": "x"}`); code != 404 || answerCode(text) != "apartment_unknown" {
		t.Errorf("no apartment: %d %s", code, text)
	}
	// the capability: apartments for an apartment's label, none of rename
	for _, who := range []string{a.manager} {
		if code, text := callAPI(t, a.ts, "PUT", "/api/v1/apartments/casa/labels/de", who, `{"label": "x"}`); code != 403 {
			t.Errorf("a manager: %d %s", code, text)
		}
	}
	if code, text := callAPI(t, a.ts, "PUT", "/api/v1/apartments/casa/labels/it", a.keeper, `{"label": "Casa mia"}`); code != 200 {
		t.Errorf("the keeper: %d %s", code, text)
	}
	// a removed apartment keeps its labels, which no route shows
	if code, _ := callAPI(t, a.ts, "DELETE", "/api/v1/apartments/casa", owner, ""); code != 200 {
		t.Fatal("remove")
	}
	if code, text := callAPI(t, a.ts, "GET", "/api/v1/apartments/casa/labels", owner, ""); code != 404 {
		t.Errorf("a removed apartment's labels: %d %s", code, text)
	}
	// roles: owner and integration have labels too; an unknown role is 404
	for _, key := range []string{"owner", "integration", "keeper", "guest"} {
		if code, text := callAPI(t, a.ts, "PUT", "/api/v1/roles/"+key+"/labels/de", owner, `{"label": "Rolle `+key+`"}`); code != 200 {
			t.Errorf("role %s: %d %s", key, code, text)
		}
	}
	if code, text := callAPI(t, a.ts, "PUT", "/api/v1/roles/nope/labels/de", owner, `{"label": "x"}`); code != 404 || answerCode(text) != "role_not_found" {
		t.Errorf("no role: %d %s", code, text)
	}
	if code, text := callAPI(t, a.ts, "PUT", "/api/v1/roles/keeper/labels/de", a.manager, `{"label": "x"}`); code != 403 {
		t.Errorf("a manager: %d %s", code, text)
	}
	// me names the role in the caller's language
	req, _ := http.NewRequest("GET", a.ts.URL+"/api/v1/me", nil)
	req.Header.Set("Authorization", "Bearer "+a.keeper)
	req.Header.Set("Accept-Language", "de")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var me struct{ Role roleRef }
	if err := json.NewDecoder(resp.Body).Decode(&me); err != nil || me.Role.Name != "Rolle keeper" {
		t.Errorf("me: %+v %v", me, err)
	}
}

// The caller's language: the ui preference's lang where it is one of the
// six, else the Accept-Language header, else none.
func TestCallerLanguage(t *testing.T) {
	t.Parallel()
	a := startApartments(t, true)
	st := a.s.opts.Store
	for lang, label := range map[string]string{"default": "Keeper", "de": "Hüter", "fr": "Gardien"} {
		if code, text := callAPI(t, a.ts, "PUT", "/api/v1/roles/keeper/labels/"+lang, "secret", `{"label": "`+label+`"}`); code != 200 {
			t.Fatalf("%s: %d %s", lang, code, text)
		}
	}
	uid, ok, err := st.UserIDByName(t.Context(), "kay")
	if err != nil || !ok {
		t.Fatal(err)
	}
	roleIn := func(header string) string {
		req, _ := http.NewRequest("GET", a.ts.URL+"/api/v1/me", nil)
		req.Header.Set("Authorization", "Bearer "+a.keeper)
		if header != "" {
			req.Header.Set("Accept-Language", header)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var me struct{ Role roleRef }
		if err := json.NewDecoder(resp.Body).Decode(&me); err != nil {
			t.Fatal(err)
		}
		return me.Role.Name
	}
	setUI := func(v string) {
		t.Helper()
		if _, err := st.SetPreference(t.Context(), uid, "ui", json.RawMessage(v)); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct{ pref, header, want string }{
		{"", "", "Keeper"},
		{"", "de", "Hüter"},
		{"", "es, fr;q=0.4", "Gardien"},
		{`{"lang": "fr"}`, "de", "Gardien"},
		{`{"lang": "auto"}`, "de", "Hüter"},
		{`{"lang": "es"}`, "fr", "Gardien"},
		{`{"theme": "dark"}`, "de", "Hüter"},
		{`{"lang": "en"}`, "de", "Keeper"},
		{`not json`, "de", "Hüter"},
	} {
		if c.pref != "" {
			if c.pref == "not json" {
				// a value the store takes as text only where it is JSON
				c.pref = `"not json"`
			}
			setUI(c.pref)
		}
		if got := roleIn(c.header); got != c.want {
			t.Errorf("ui %s, header %q: %q, want %q", c.pref, c.header, got, c.want)
		}
	}
}

// A label changes the name of a stream's events as each is written: for a
// stream's own language, on a copy, so that another stream of the same
// ring still reads the Cube's name; the burst of a new stream too.
func TestStreamResolvesNames(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	const rf = "0a0202"
	de := openStreamAt(t, r.ts, "?lang=de", "", nil)
	plain := openStreamAt(t, r.ts, "", "", nil)
	_, afterDe := burstOf(t, de, 0, 9)
	_, afterPlain := burstOf(t, plain, 0, 9)
	// a label set after the streams opened, then the device's next event
	if code, text := asking(t, r, "PUT", confirmBase+"/devices/"+rf+"/labels/de", "", "", `{"label": "Fensterheizung"}`); code != 200 {
		t.Fatalf("label: %d %s", code, text)
	}
	devs := r.s.devicesOf(r.rt, view.KindAll)
	var dev view.Device
	for _, d := range devs {
		if d.RFAddress == rf {
			dev = d
		}
	}
	if dev.Name != "Heizung Wohnen Fenster" {
		t.Fatalf("the server's own view names the device %q", dev.Name)
	}
	r.rt.send(event{Kind: "state", Device: rf, State: dev, Time: time.Now()})
	nameIn := func(w *testkit.Watch[testkit.Event], from testkit.Cursor) string {
		e, _ := w.Await(t, from, "the state event of "+rf, func(e testkit.Event) bool { return e.Kind == "state" && strings.Contains(e.Data, `"device":"`+rf+`"`) })
		var ev struct{ State struct{ Name string } }
		if err := json.Unmarshal([]byte(e.Data), &ev); err != nil {
			t.Fatal(err)
		}
		return ev.State.Name
	}
	if got := nameIn(de, afterDe); got != "Fensterheizung" {
		t.Errorf("the stream of de: %q", got)
	}
	if got := nameIn(plain, afterPlain); got != "Heizung Wohnen Fenster" {
		t.Errorf("the stream of no language, same ring: %q", got)
	}
	// a stream opened now: the label is in its burst
	fresh := openStreamAt(t, r.ts, "?lang=de-CH", "", nil)
	got, _ := burstOf(t, fresh, 0, 9)
	seen := false
	for _, e := range got {
		if strings.Contains(e.Data, `"device":"`+rf+`"`) {
			seen = strings.Contains(e.Data, `"name":"Fensterheizung"`)
		}
	}
	if !seen {
		t.Errorf("the burst of a new stream does not name the device by its label")
	}
	// the ring was not written to: it keeps the Cube's name
	rings, _ := r.s.ringRead(r.rt)
	for _, ev := range rings[0] {
		if d, ok := ev.State.(view.Device); ok && d.RFAddress == rf && d.Name != "Heizung Wohnen Fenster" {
			t.Errorf("the ring holds the name %q", d.Name)
		}
	}
}

// The log's data is read from the store with its names resolved for the
// caller: a device's state by the life the row names, a metadata line's
// list changes but a rename's; the lines of the alerts (lines=true) are
// read the same way. The stored text stays as written.
func TestLogDataResolvesNames(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	const rf = "0a0202"
	if code, text := asking(t, r, "PUT", confirmBase+"/devices/"+rf+"/labels/de", "", "", `{"label": "Fensterheizung"}`); code != 200 {
		t.Fatalf("label: %d %s", code, text)
	}
	if code, text := asking(t, r, "PUT", confirmBase+"/rooms/1/labels/de", "", "", `{"label": "Wohnzimmer"}`); code != 200 {
		t.Fatalf("label: %d %s", code, text)
	}
	var dev view.Device
	for _, d := range r.s.devicesOf(r.rt, view.KindAll) {
		if d.RFAddress == rf {
			dev = d
		}
	}
	r.rt.emit(event{Kind: "state", Device: rf, Serial: dev.Serial, Source: "device", Level: "info", State: dev, Time: time.Now()})
	r.rt.emit(event{Kind: "metadata", Source: "cube", Level: "info", Device: rf, Time: time.Now(), ListChanges: []listChange{
		{What: "device_added", Device: rf, Name: dev.Name, To: "Wohnen", Room: 1},
		{What: "device_renamed", Device: rf, Name: "New name", From: "Old name"},
		{What: "room_added", Room: 1, Name: "Wohnen"},
	}})
	if err := r.st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	read := func(lang, query string) []map[string]any {
		_, text := asking(t, r, "GET", confirmBase+"/log?limit=100&"+query, "", lang, "")
		var rows []map[string]any
		if err := json.Unmarshal([]byte(text), &rows); err != nil {
			t.Fatalf("%v: %s", err, text)
		}
		return rows
	}
	for lang, want := range map[string]string{"de": "Fensterheizung", "en": "Heizung Wohnen Fenster", "": "Heizung Wohnen Fenster"} {
		rows := read(lang, "kind=state&device="+rf)
		if len(rows) == 0 {
			t.Fatalf("no state row for %s", rf)
		}
		st, _ := rows[len(rows)-1]["state"].(map[string]any)
		if st["name"] != want {
			t.Errorf("the state's name, %q: %v, want %q", lang, st["name"], want)
		}
	}
	rows := read("de", "kind=metadata")
	if len(rows) == 0 {
		t.Fatal("no metadata row")
	}
	changes, _ := rows[len(rows)-1]["list_changes"].([]any)
	if len(changes) != 3 {
		t.Fatalf("list changes %v", changes)
	}
	names := map[string]string{}
	for _, c := range changes {
		m := c.(map[string]any)
		names[m["what"].(string)], _ = m["name"].(string)
	}
	if names["device_added"] != "Fensterheizung" || names["room_added"] != "Wohnzimmer" || names["device_renamed"] != "New name" {
		t.Errorf("the list changes' names: %v", names)
	}
}

// A server without a store has no labels: the routes say so, the views
// show the Cube's names.
func TestLabelsNeedTheStore(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms())
	for _, m := range []string{"GET", "PUT", "DELETE"} {
		path := confirmBase + "/rooms/1/labels"
		if m != "GET" {
			path += "/de"
		}
		if code, text := asking(t, r, m, path, "", "de", `{"label": "x"}`); code != 503 || answerCode(text) != "labels_no_store" {
			t.Errorf("%s: %d %s", m, code, text)
		}
	}
	_, text := asking(t, r, "GET", confirmBase+"/rooms", "", "de", "")
	if got := nameOf(t, text, true, float64(1)); got != "Wohnen" {
		t.Errorf("the Cube's name: %q", got)
	}
}

// The views of rooms, devices and apartments give the stored name beside
// the resolved one, which a form edits.
func TestStoredNames(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	if code, text := asking(t, r, "PUT", confirmBase+"/rooms/1/labels/de", "", "", `{"label": "Wohnzimmer"}`); code != 200 {
		t.Fatalf("%d %s", code, text)
	}
	if code, text := asking(t, r, "PUT", confirmBase+"/devices/0a0202/labels/de", "", "", `{"label": "Fensterheizung"}`); code != 200 {
		t.Fatalf("%d %s", code, text)
	}
	_, text := asking(t, r, "GET", confirmBase+"/rooms", "", "de", "")
	var list []view.Room
	if err := json.Unmarshal([]byte(text), &list); err != nil {
		t.Fatal(err)
	}
	if list[0].Name != "Wohnzimmer" || list[0].StoredName != "Wohnen" {
		t.Errorf("room: %q, %q", list[0].Name, list[0].StoredName)
	}
	for _, d := range list[0].Devices {
		if d.RFAddress == "0a0202" && (d.Name != "Fensterheizung" || d.StoredName != "Heizung Wohnen Fenster") {
			t.Errorf("device in a room: %q, %q", d.Name, d.StoredName)
		}
		if d.Virtual && (d.Name != "Wohnzimmer" || d.StoredName != "Wohnen") {
			t.Errorf("virtual wall thermostat: %q, %q", d.Name, d.StoredName)
		}
	}
	_, text = asking(t, r, "GET", confirmBase+"/devices/0a0202", "", "de", "")
	var d view.Device
	if err := json.Unmarshal([]byte(text), &d); err != nil || d.Name != "Fensterheizung" || d.StoredName != "Heizung Wohnen Fenster" {
		t.Errorf("device: %+v %v", d, err)
	}
	a := startApartments(t, true)
	callAPI(t, a.ts, "POST", "/api/v1/apartments", "secret", `{"key": "casa", "name": "Casa"}`)
	callAPI(t, a.ts, "PUT", "/api/v1/apartments/casa/labels/default", "secret", `{"label": "Haus"}`)
	_, text = callAPI(t, a.ts, "GET", "/api/v1/apartments/casa", "secret", "")
	var v apartmentView
	if err := json.Unmarshal([]byte(text), &v); err != nil || v.Name != "Haus" || v.StoredName != "Casa" {
		t.Errorf("apartment: %+v %v", v, err)
	}
}

// A label removed that was not set still leaves its audit row with the
// target.
func TestDeleteUnsetLabelAudits(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	if code, text := asking(t, r, "DELETE", confirmBase+"/rooms/1/labels/fr", "", "", ""); code != 200 {
		t.Fatalf("%d %s", code, text)
	}
	for _, row := range auditRows(t, r.ts, "", "?limit=1000") {
		if row.Action == "room.label_remove" {
			if row.Target == "" {
				t.Errorf("the row names no target: %+v", row)
			}
			return
		}
	}
	t.Error("no room.label_remove row")
}

// The login's answer names the role in the signed-in user's language: the
// ui preference's, not the request's header.
func TestLoginRoleInUsersLanguage(t *testing.T) {
	t.Parallel()
	a := startApartments(t, true)
	if code, text := callAPI(t, a.ts, "POST", "/api/v1/users", "secret", `{"name": "lena", "role": "guest", "password": "bolted-gate-1"}`); code != 201 {
		t.Fatalf("user: %d %s", code, text)
	}
	for lang, label := range map[string]string{"de": "Gast (de)", "en": "Guest (en)"} {
		if code, text := callAPI(t, a.ts, "PUT", "/api/v1/roles/guest/labels/"+lang, "secret", `{"label": "`+label+`"}`); code != 200 {
			t.Fatalf("%d %s", code, text)
		}
	}
	st := a.s.opts.Store
	uid, ok, err := st.UserIDByName(t.Context(), "lena")
	if err != nil || !ok {
		t.Fatal(err)
	}
	if _, err := st.SetPreference(t.Context(), uid, "ui", json.RawMessage(`{"lang": "de"}`)); err != nil {
		t.Fatal(err)
	}
	req, _ := http.NewRequest("POST", a.ts.URL+"/api/v1/login", strings.NewReader(`{"user": "lena", "password": "bolted-gate-1"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept-Language", "en")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out struct{ Role roleRef }
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || out.Role.Name != "Gast (de)" {
		t.Errorf("the login's role: %+v %v", out, err)
	}
}
