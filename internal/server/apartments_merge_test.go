// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// What main's stream of all Cubes, settings runs and log filters mean for a
// user limited to apartments (AP Apartments v1.6, Block 19).

import (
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
// apartment is refused as through the Cube, in words that name no run; and
// a run whose starter is limited to apartments may not go on.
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
	if gone, err := r.s.starterGone(ctx, run); err != nil || !gone {
		t.Errorf("a starter limited to apartments: gone %v %v", gone, err)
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

// A scoped reader's log does not take setpoints and room yet: they are
// ignored, a bad value too, and the answer is the plain log's.
func TestScopedLogIgnoresSetpointFilters(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	v.scopeWorld(t)
	gina, key := v.guest(t, "gina", lodger, 0)
	v.stayNow(t, time.Now(), "casa", gina.Name)
	ev := nEvent("change", 1, "", 1, time.Now())
	ev.SetBy = setByProxy
	v.rt.emit(ev)
	read := func(query string) string {
		code, text := callAPI(t, v.ts, "GET", "/api/v1/log"+query, key, "")
		if code != 200 {
			t.Fatalf("%q: %d %s", query, code, text)
		}
		return text
	}
	testkit.Eventually(t, "the line", func() bool { return strings.Contains(read(""), `"change"`) })
	plain := read("")
	if strings.Contains(plain, "set_by") {
		t.Errorf("set_by on a scoped line: %s", plain)
	}
	for _, q := range []string{"?setpoints=no_program", "?setpoints=bogus", "?room=" + v.room["KEQ0000100"][2], "?setpoints=all&room=none"} {
		if got := read(q); got != plain {
			t.Errorf("%q: %s, want %s", q, got, plain)
		}
	}
}
