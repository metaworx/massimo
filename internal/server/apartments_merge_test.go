// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// What main's stream of all Cubes, settings runs and log filters mean for a
// user limited to apartments (AP Apartments v1.6, Block 19).

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// The stream of all Cubes and its ticket are refused to a scoped user; a
// stream and a ticket taken before the user was limited end with the limit.
func TestScopedAllCubesStream(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.keepAliveByTest()
	v.scopeWorld(t)
	gina, key := v.guest(t, "gina", lodger, 0)
	all := openAll(t, v.ts, "", key)
	all.AwaitN(t, 0, "the state", 1, testkit.Kind("state"))
	code, text := callAPI(t, v.ts, "POST", "/api/v1/events/ticket", key, "")
	if code != 200 {
		t.Fatalf("the ticket before the limit: %d %s", code, text)
	}
	ticket := testkit.DecodeJSON[map[string]any](t, text)["ticket"].(string)

	v.stayNow(t, time.Now(), "casa", gina.Name)

	v.keepAlive("after the limit", nil, []eventStream{all})
	if code, text := callAPI(t, v.ts, "GET", "/api/v1/events?ticket="+ticket, "", ""); !muxNotFound(code, text) {
		t.Errorf("the ticket taken before: %d %s", code, text)
	}
	for _, c := range [][2]string{{"GET", "/api/v1/events"}, {"POST", "/api/v1/events/ticket"}, {"POST", "/api/v1/cubes/discover"}} {
		if code, text := callAPI(t, v.ts, c[0], c[1], key, ""); !muxNotFound(code, text) {
			t.Errorf("%s %s: %d %s", c[0], c[1], code, text)
		}
	}
}

// While a settings run goes on, every write of settings through an
// apartment is refused as through the Cube, in words that name no run; a
// starter limited to apartments goes on, held to its apartments' rooms.
func TestScopedSettingsLock(t *testing.T) {
	t.Parallel()
	r := startServer(t, storedRooms(), quick(nil), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }))
	ctx, st := t.Context(), r.st
	room := roomUIDs(t, r.ts)[2]
	dev, ok, err := st.DeviceByRF(ctx, r.rt.storeID.Load(), "0a0204")
	if err != nil || !ok {
		t.Fatalf("the device: %v %v", ok, err)
	}
	r.startRun(oneEco)
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	id := r.runID()

	if _, err := st.AddRole(ctx, store.Role{Key: "lodger", Capabilities: []string{"read", "setpoint", "lock", "configure"}}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddApartment(ctx, store.Apartment{Key: "casa"}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddApartmentRoom(ctx, "casa", room, 0); err != nil {
		t.Fatal(err)
	}
	boss := userToken(t, st, "boss", store.RoleOwner)
	gina, err := st.AddUser(ctx, store.User{Name: "gina", Role: "lodger"}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	tok, key, err := st.AddToken(ctx, gina.ID, store.TokenAPI, "test", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	run := &configRun{userID: gina.ID, tokenID: tok.ID}
	if gone, err := r.s.starterGone(ctx, run); err != nil || gone {
		t.Fatalf("before the limit: gone %v %v", gone, err)
	}
	at := func(d time.Duration) string { return time.Now().Add(d).In(zurich).Format(store.LocalLayout) }
	if _, err := st.AddStay(ctx, "casa", gina.Name, at(-48*time.Hour), at(48*time.Hour), 0); err != nil {
		t.Fatal(err)
	}
	// HouseSettings, Block 10a: the run is not ended for the limit
	if gone, limits, err := r.s.starterNow(ctx, run); err != nil || gone || len(limits) == 0 {
		t.Errorf("a starter limited to apartments: gone %v, %d limits, %v", gone, len(limits), err)
	}

	base := "/api/v1/apartments/casa"
	writes := [][2]string{
		{base + "/rooms/" + room + "/config", `{"eco_temp":18}`},
		{base + "/rooms/" + room + "/program", `{"monday":` + longDay(18, 3) + `}`},
		{base + "/devices/" + dev.UUID + "/lock", `{"locked":true}`},
	}
	for _, w := range writes {
		code, text := callAPI(t, r.ts, "PUT", w[0], key, w[1])
		if code != 409 || !strings.Contains(text, `"config_locked"`) {
			t.Errorf("%s: %d %s", w[0], code, text)
		}
		if strings.Contains(text, id) || strings.Contains(text, "params") || strings.Contains(text, "boss") {
			t.Errorf("%s tells of the run: %s", w[0], text)
		}
	}
	// the house is told which run it is
	if code, text := callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0204/lock", boss, `{"locked":true}`); code != 409 || !strings.Contains(text, id) {
		t.Errorf("the owner's write: %d %s", code, text)
	}
}

// A scoped reader's setpoints= and room= are taken as anyone's: a bad value is
// 400, setpoints= keeps the changes alone, and a room outside its scope or a
// uid the server does not know answers an empty page (AP Apartments v1.6, Block
// 19 item 2).
func TestScopedLogTakesSetpointFilters(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.scopeWorld(t)
	gina, key := v.guest(t, "gina", lodger, 0)
	v.stayNow(t, time.Now(), "casa", gina.Name)
	for n, setBy := range []string{setByProxy, setByProgram, ""} {
		ev := nEvent("state", 1, "", n+1, time.Now())
		ev.SetBy = setBy
		v.rt.emit(ev)
	}
	read := func(query string) (int, string) {
		return callAPI(t, v.ts, "GET", "/api/v1/log"+query, key, "")
	}
	sources := func(query string) (got []string) {
		code, text := read(query)
		var lines []map[string]any
		if code != 200 || json.Unmarshal([]byte(text), &lines) != nil {
			t.Fatalf("%q: %d %s", query, code, text)
		}
		for _, l := range lines {
			if l["kind"] == "state" {
				s, _ := l["set_by"].(string)
				got = append(got, s)
			}
		}
		return got
	}
	testkit.Eventually(t, "the lines", func() bool { return len(sources("")) >= 3 })
	for query, want := range map[string][]string{
		"?setpoints=all":        {setByOther, setByProgram},
		"?setpoints=no_program": {setByOther},
		"?room=" + v.room["KEQ0000100"][1] + "&setpoints=all": {setByOther, setByProgram},
		"?room=" + v.room["KEQ0000100"][2]:                    nil,
		"?setpoints=all&room=none":                            nil,
	} {
		if got := sources(query); !slices.Equal(got, want) {
			t.Errorf("%q: %v, want %v", query, got, want)
		}
	}
	if code, text := read("?setpoints=bogus"); code != 400 {
		t.Errorf("a bad setpoints: %d %s", code, text)
	}
}
