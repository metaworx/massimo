// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// A resident's settings runs (apartment_config.go): "casa" holds rooms 1
// and 3 of the first Cube, "other" its room 2, and one run per Cube serves
// both.

// aptCube is the settings routes of an apartment on the first Cube.
func aptCube(t *testing.T, v viewRig, apt string) string {
	t.Helper()
	return "/api/v1/apartments/" + apt + "/cubes/" + mustPart(t, v, "KEQ0000100") + "/config"
}

// houseOnly are what no answer to casa's resident holds: the other room, its
// thermostats, every serial, the other users and the Cube's figures.
var houseOnly = []string{
	"Schlafen", "0a0204", "0a0206", `"room_id":2`, `"id":2,`, "KEQ00", "MEQ00", "NEQ00", "OEQ00",
	"boss", "otto", `"budget":`, "duty_cycle", "free_memory_slots", "free_slots", "ceiling_pct", "held_slots", "max_slots", `"by":`,
}

// compacted is an answer without the indent, so that a search meets
// "key":value as it is written here.
func compacted(text string) string {
	var out bytes.Buffer
	if json.Compact(&out, []byte(text)) != nil {
		return text
	}
	return out.String()
}

func tellsNothing(t *testing.T, what, text string) {
	t.Helper()
	text = compacted(text)
	for _, s := range houseOnly {
		if strings.Contains(text, s) {
			t.Errorf("%s tells of the house (%q): %s", what, s, text)
		}
	}
}

// residents is the view rig with the run's waits cut short, casa's resident
// rita, the other apartment's otto and the owner boss.
func residents(t *testing.T, more ...startOpt) (v viewRig, rita, otto, boss string) {
	t.Helper()
	v = startViewRigWith(t, nil, nil, append([]startOpt{runTimesFor(nil)}, more...)...)
	v.scopeWorld(t)
	r, rita := v.guest(t, "rita", lodger, 0)
	v.stayNow(t, time.Now(), "casa", r.Name)
	o, otto := v.guest(t, "otto", lodger, 0)
	v.stayNow(t, time.Now(), "other", o.Name)
	return v, rita, otto, userToken(t, v.st, "boss", store.RoleOwner)
}

func dutyHeld() startOpt { return withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }) }

// planRun plans body on the routes of base and starts it; the answers are
// the plan's and the start's.
func planRun(t *testing.T, v viewRig, base, key, body string) (plan, started string) {
	t.Helper()
	code, plan := callAPI(t, v.ts, "POST", base+"/plan", key, body)
	var p struct{ Plan string }
	if code != 200 || json.Unmarshal([]byte(plan), &p) != nil {
		t.Fatalf("plan: %d %s", code, plan)
	}
	code, started = callAPI(t, v.ts, "POST", base+"/run?plan="+p.Plan, key, body)
	if code != 202 {
		t.Fatalf("run: %d %s", code, started)
	}
	return plan, started
}

type aptRan struct {
	ID, State, Why string
	Own, Locked    bool
	Rooms          []runRoomView
}

// ranAt is GET …/run, its text too.
func ranAt(t *testing.T, v viewRig, base, key string) (aptRan, string) {
	t.Helper()
	code, text := callAPI(t, v.ts, "GET", base+"/run", key, "")
	var out aptRan
	if code != 200 || json.Unmarshal([]byte(text), &out) != nil {
		t.Fatalf("GET run: %d %s", code, text)
	}
	return out, text
}

// awaitRan waits until the run of base is in state.
func awaitRan(t *testing.T, v viewRig, base, key, state string) (aptRan, string) {
	t.Helper()
	var out aptRan
	var text string
	testkit.Eventually(t, "the run "+state, func() bool {
		out, text = ranAt(t, v, base, key)
		return out.State == state
	})
	return out, text
}

func roomsOfRun(r aptRan) []uint8 {
	var out []uint8
	for _, room := range r.Rooms {
		out = append(out, room.RoomID)
	}
	return out
}

const (
	eco1  = `{"changes":[{"room_id":1,"set":{"eco_temp":16}}]}`
	eco2  = `{"changes":[{"room_id":2,"set":{"eco_temp":16}}]}`
	eco12 = `{"changes":[{"room_id":1,"set":{"eco_temp":16}},{"room_id":2,"set":{"eco_temp":16}}]}`
)

// A resident reads, plans, sends and undoes its own rooms' settings, and no
// answer holds anything of the house.
func TestApartmentConfigResident(t *testing.T) {
	t.Parallel()
	v, rita, _, boss := residents(t)
	base := aptCube(t, v, "casa")

	code, text := callAPI(t, v.ts, "GET", base, rita, "")
	var over struct {
		Rooms []struct {
			ID      uint8
			Devices []struct {
				RFAddress string `json:"rf_address"`
			}
		}
	}
	if code != 200 || json.Unmarshal([]byte(text), &over) != nil || len(over.Rooms) != 2 || over.Rooms[0].ID != 1 || over.Rooms[1].ID != 3 {
		t.Fatalf("overview: %d %s", code, text)
	}
	tellsNothing(t, "the overview", text)
	// names as the apartment's rooms have them: the label, not the Cube's
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/1/labels/default", boss, `{"label":"Lounge"}`); code != 200 {
		t.Fatalf("label: %d %s", code, text)
	}
	if _, text := callAPI(t, v.ts, "GET", base, rita, ""); !strings.Contains(compacted(text), `"Lounge"`) || strings.Contains(compacted(text), `"name":"Wohnen"`) {
		t.Errorf("the overview's names: %s", text)
	}

	// one thermostat's own values, the offset and the display too (D27-A)
	own := `{"changes":[{"room_id":1,"rf_address":"0a0201","set":{"temp_offset":1,"display_actual":true,"locked":true}}]}`
	code, text = callAPI(t, v.ts, "POST", base+"/plan", rita, own)
	if code != 200 || !strings.Contains(compacted(text), `"cost_pct"`) || !strings.Contains(compacted(text), `"rooms_now"`) {
		t.Fatalf("plan of a thermostat: %d %s", code, text)
	}
	tellsNothing(t, "the plan", text)

	plan, started := planRun(t, v, base, rita, eco1)
	tellsNothing(t, "the plan", plan)
	if !strings.Contains(compacted(started), `"rooms":1`) {
		t.Errorf("started: %s", started)
	}
	done, text := awaitRan(t, v, base, rita, runDone)
	if !done.Own || !slices.Equal(roomsOfRun(done), []uint8{1}) {
		t.Errorf("the run: %s", text)
	}
	tellsNothing(t, "the run", text)
	var acted []string
	for _, row := range auditRows(t, v.ts, boss, "") {
		if strings.HasPrefix(row.Action, "config.") && row.User == "rita" {
			if row.Cube != "KEQ0000100" || row.Result != "ok" || row.CommandID == 0 {
				t.Errorf("a row of the resident: %s %s %s %d", row.Action, row.Cube, row.Result, row.CommandID)
			}
			acted = append(acted, row.Action)
		}
	}
	if !slices.Contains(acted, "config.plan") || !slices.Contains(acted, "config.run") {
		t.Errorf("the resident's rows: %v", acted)
	}

	// an undo is a run of its own, and a retry has nothing left
	if code, text := callAPI(t, v.ts, "POST", base+"/plan", rita, `{"of":"`+done.ID+`","action":"retry"}`); code != 400 || answerCode(text) != "config_nothing_to_send" {
		t.Errorf("retry: %d %s", code, text)
	}
	plan, _ = planRun(t, v, base, rita, `{"of":"`+done.ID+`","action":"undo"}`)
	tellsNothing(t, "the undo's plan", plan)
	undone, text := awaitRan(t, v, base, rita, runDone)
	if !undone.Own || undone.ID == done.ID {
		t.Errorf("the undo: %s", text)
	}
}

// A room, a thermostat or a Cube outside the apartment is refused as one
// that does not exist.
func TestApartmentConfigRefusesWhatIsOutside(t *testing.T) {
	t.Parallel()
	v, rita, _, _ := residents(t)
	base := aptCube(t, v, "casa")
	plan := func(body string) (int, string) { return callAPI(t, v.ts, "POST", base+"/plan", rita, body) }
	change := func(room, device string) string {
		return changes([3]string{room, device, `{"eco_temp":16}`})
	}
	for _, c := range []struct{ name, there, thereBody, none, noneBody string }{
		{"room", "2", change("2", ""), "9", change("9", "")},
		{"thermostat", "0a0204", change("1", "0a0204"), "0a0999", change("1", "0a0999")},
		{"serial", "MEQ0000204", change("1", "MEQ0000204"), "MEQ0000999", change("1", "MEQ0000999")},
	} {
		code, text := plan(c.thereBody)
		noneCode, none := plan(c.noneBody)
		text = strings.ReplaceAll(compacted(text), `"room":`+c.there, `"room":X`)
		none = strings.ReplaceAll(compacted(none), `"room":`+c.none, `"room":X`)
		text = strings.ReplaceAll(strings.ReplaceAll(text, "room "+c.there, "room X"), c.there, "X")
		none = strings.ReplaceAll(strings.ReplaceAll(none, "room "+c.none, "room X"), c.none, "X")
		if code != 404 || noneCode != 404 || text != none {
			t.Errorf("%s: %d %s, one that is none: %d %s", c.name, code, text, noneCode, none)
		}
		tellsNothing(t, c.name, strings.ReplaceAll(text, c.there, "X"))
	}

	// a key no Cube has, and the key of a Cube that holds none of the rooms
	dark := mustPart(t, v, "KEQ0000400")
	for _, path := range []string{"", "/run"} {
		code, text := callAPI(t, v.ts, "GET", "/api/v1/apartments/casa/cubes/"+dark+"/config"+path, rita, "")
		noneCode, none := callAPI(t, v.ts, "GET", "/api/v1/apartments/casa/cubes/000000000000/config"+path, rita, "")
		if code != 404 || noneCode != 404 || strings.ReplaceAll(text, dark, "000000000000") != none {
			t.Errorf("another's Cube%s: %d %s, no Cube: %d %s", path, code, text, noneCode, none)
		}
	}
	// the serial names no Cube here, and another apartment is none
	if code, text := callAPI(t, v.ts, "GET", "/api/v1/apartments/casa/cubes/KEQ0000100/config", rita, ""); code != 404 || answerCode(text) != "cube_unknown" {
		t.Errorf("the serial: %d %s", code, text)
	}
	if code, text := callAPI(t, v.ts, "GET", aptCube(t, v, "other"), rita, ""); code != 404 || answerCode(text) != "apartment_unknown" {
		t.Errorf("another apartment: %d %s", code, text)
	}
}

// Another's run shows a resident its own rooms of it, and is not its to
// abort, retry or undo; a run without them is none, the settings locked.
func TestApartmentConfigAnothersRun(t *testing.T) {
	t.Parallel()
	v, rita, otto, boss := residents(t, dutyHeld())
	base := aptCube(t, v, "casa")

	planRun(t, v, aptCube(t, v, "other"), otto, eco2)
	theirs, _ := ranAt(t, v, aptCube(t, v, "other"), otto)
	if !theirs.Own {
		t.Fatal("otto's run is not its own")
	}
	_, text := ranAt(t, v, base, rita)
	if compacted(text) != `{"state":"none","locked":true}` {
		t.Errorf("a run without its rooms: %s", text)
	}
	// nothing of it names the run, its starter or the Cube
	code, plan := callAPI(t, v.ts, "POST", base+"/plan", rita, eco1)
	var p struct{ Plan string }
	if code != 200 || json.Unmarshal([]byte(plan), &p) != nil {
		t.Fatalf("plan: %d %s", code, plan)
	}
	for _, c := range []struct{ method, path, body string }{
		{"POST", base + "/run?plan=" + p.Plan, eco1},
		{"PUT", "/api/v1/apartments/casa/rooms/" + v.room["KEQ0000100"][1] + "/config", `{"eco_temp":18}`},
	} {
		code, text := callAPI(t, v.ts, c.method, c.path, rita, c.body)
		if code != 409 || answerCode(text) != "config_locked" || strings.Contains(text, "params") || strings.Contains(text, theirs.ID) {
			t.Errorf("%s %s: %d %s", c.method, c.path, code, text)
		}
		tellsNothing(t, c.path, text)
	}
	// its run and an id nobody has are refused alike
	refused := func(id string) {
		t.Helper()
		for _, action := range []string{"retry", "undo"} {
			body := `{"of":"` + id + `","action":"` + action + `"}`
			// a start meets the lock first, whatever the id
			for _, c := range []struct {
				path, code string
				status     int
			}{{"/plan", "config_run_none", 404}, {"/run?plan=x", "config_locked", 409}} {
				code, text := callAPI(t, v.ts, "POST", base+c.path, rita, body)
				if code != c.status || answerCode(text) != c.code || strings.Contains(text, id) {
					t.Errorf("%s of %s at %s: %d %s", action, id, c.path, code, text)
				}
			}
		}
		if code, text := callAPI(t, v.ts, "DELETE", base+"/run", rita, ""); code != 404 || answerCode(text) != "config_run_none" {
			t.Errorf("abort: %d %s", code, text)
		}
	}
	refused(theirs.ID)
	refused("nobody")
	if code, text := callAPI(t, v.ts, "DELETE", "/api/v1/cubes/KEQ0000100/config/run", boss, ""); code != 200 {
		t.Fatalf("the owner's abort: %d %s", code, text)
	}
	awaitRan(t, v, "/api/v1/cubes/KEQ0000100/config", boss, runAborted)
	// over, it holds no lock: another's id at the start too
	for _, id := range []string{theirs.ID, "nobody"} {
		code, text := callAPI(t, v.ts, "POST", base+"/run?plan=x", rita, `{"of":"`+id+`","action":"retry"}`)
		if code != 404 || answerCode(text) != "config_run_none" {
			t.Errorf("retry of %s once it is over: %d %s", id, code, text)
		}
	}

	// the owner's run of both rooms: its room alone, no name and no figure
	planRun(t, v, "/api/v1/cubes/KEQ0000100/config", boss, eco12)
	seen, text := awaitRan(t, v, base, rita, runWaiting)
	if seen.Own || !slices.Equal(roomsOfRun(seen), []uint8{1}) {
		t.Errorf("the owner's run: %s", text)
	}
	tellsNothing(t, "the owner's run", text)
	refused(seen.ID)

	// an unscoped caller on the apartment's route: the same rooms, all else
	if code, text := callAPI(t, v.ts, "GET", base+"/run", v.keeper, ""); code != 200 || !strings.Contains(compacted(text), `"by":"boss"`) ||
		!strings.Contains(compacted(text), `"budget"`) || strings.Contains(compacted(text), `"room_id":2`) {
		t.Errorf("the keeper's view: %d %s", code, text)
	}
	if code, text := callAPI(t, v.ts, "GET", base, v.keeper, ""); code != 200 || !strings.Contains(compacted(text), `"budget"`) || strings.Contains(text, "Schlafen") {
		t.Errorf("the keeper's overview: %d %s", code, text)
	}
	if code, text := callAPI(t, v.ts, "POST", base+"/plan", v.keeper, eco2); code != 404 || answerCode(text) != "room_unknown" {
		t.Errorf("the keeper's plan of a room outside: %d %s", code, text)
	}
	if code, text := callAPI(t, v.ts, "GET", base, v.manager, ""); code != 403 {
		t.Errorf("without apartments: %d %s", code, text)
	}
}

// A resident aborts and retries its own run.
func TestApartmentConfigAbortsAndRetriesItsOwn(t *testing.T) {
	t.Parallel()
	v, rita, _, _ := residents(t, dutyHeld())
	base := aptCube(t, v, "casa")
	planRun(t, v, base, rita, eco1)
	waiting, _ := awaitRan(t, v, base, rita, runWaiting)
	code, text := callAPI(t, v.ts, "DELETE", base+"/run", rita, "")
	if code != 200 || !strings.Contains(compacted(text), `"own":true`) {
		t.Fatalf("abort: %d %s", code, text)
	}
	tellsNothing(t, "the abort", text)
	awaitRan(t, v, base, rita, runAborted)
	_, started := planRun(t, v, base, rita, `{"of":"`+waiting.ID+`","action":"retry"}`)
	if !strings.Contains(started, waiting.ID) || !strings.Contains(compacted(started), `"rooms":1`) {
		t.Errorf("retry: %s", started)
	}
	awaitRan(t, v, base, rita, runWaiting)
}

// A role that does not configure reads the run alone; without a stay there
// is no apartment.
func TestApartmentConfigForAGuest(t *testing.T) {
	t.Parallel()
	v, _, _, _ := residents(t)
	base := aptCube(t, v, "casa")
	g, guest := v.guest(t, "gina", store.RoleGuest, 0)
	if code, text := callAPI(t, v.ts, "GET", base+"/run", guest, ""); code != 404 || answerCode(text) != "apartment_unknown" {
		t.Errorf("without a stay: %d %s", code, text)
	}
	v.stayNow(t, time.Now(), "casa", g.Name)
	for _, c := range []struct{ method, path, body string }{
		{"GET", base, ""}, {"POST", base + "/plan", eco1}, {"POST", base + "/run?plan=x", eco1}, {"DELETE", base + "/run", ""},
	} {
		if code, text := callAPI(t, v.ts, c.method, c.path, guest, c.body); code != 403 || answerCode(text) != "capability_required" {
			t.Errorf("%s %s: %d %s", c.method, c.path, code, text)
		}
	}
	if _, text := ranAt(t, v, base, guest); compacted(text) != `{"state":"none"}` {
		t.Errorf("the guest's run: %s", text)
	}
}

// pair gives pat an apartment of the first Cube's rooms 1 and 2.
func pair(t *testing.T, st *store.Store, rooms ...string) (key string) {
	t.Helper()
	ctx := t.Context()
	if _, err := st.AddRole(ctx, store.Role{Key: lodger, Capabilities: []string{"read", "setpoint", "lock", "configure"}}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddApartment(ctx, store.Apartment{Key: "pair"}, 0); err != nil {
		t.Fatal(err)
	}
	for _, room := range rooms {
		if _, err := st.AddApartmentRoom(ctx, "pair", room, 0); err != nil {
			t.Fatal(err)
		}
	}
	pat, err := st.AddUser(ctx, store.User{Name: "pat", Role: lodger}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	_, key, err = st.AddToken(ctx, pat.ID, store.TokenAPI, "test", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddStay(ctx, "pair", "pat", "", "", 0); err != nil {
		t.Fatal(err)
	}
	return key
}

// onlyRoom1 asserts that the run sent room 1 and left room 2, whose
// thermostats got nothing, unsent for the scope.
func onlyRoom1(t *testing.T, r *rig, from testkit.Cursor, boss string) {
	t.Helper()
	var v ran
	testkit.Eventually(t, "the run done", func() bool {
		return getJSON(t, r.ts, boss, runPath, &v) == 200 && v.State == runDone
	})
	if len(v.Rooms) != 2 || v.Rooms[1].State != unitUnsent || v.Rooms[1].Why != whyScope ||
		v.Rooms[0].State != unitConfirmed && v.Rooms[0].State != unitSent {
		t.Errorf("the run: %+v", v.Rooms)
	}
	sent := r.sentTo(from)
	if len(sent) == 0 {
		t.Error("room 1 got nothing")
	}
	for _, s := range sent {
		if strings.Contains(s, "0a0204") || strings.Contains(s, "0a0206") || strings.Contains(s, "room 2") {
			t.Errorf("sent outside the scope: %v", sent)
		}
	}
}

// A room that leaves the apartment while its resident's run waits is not
// sent; the others are.
func TestApartmentConfigRoomLeavesDuringARun(t *testing.T) {
	t.Parallel()
	r := startServer(t, storedRooms(), quick(nil), dutyHeld())
	uids := roomUIDs(t, r.ts)
	key := pair(t, r.st, uids[1], uids[2])
	boss := userToken(t, r.st, "boss", store.RoleOwner)
	part, err := r.st.CubeKey("KEQ0000100")
	if err != nil {
		t.Fatal(err)
	}
	base := "/api/v1/apartments/pair/cubes/" + part + "/config"
	from := r.lines.Mark()
	planRun(t, viewRig{rig: r}, base, key, eco12)
	awaitRan(t, viewRig{rig: r}, base, key, runWaiting)
	if _, err := r.st.RemoveApartmentRoom(t.Context(), "pair", uids[2], 0); err != nil {
		t.Fatal(err)
	}
	r.fc.SetDuty(0)
	r.fc.Drop()
	onlyRoom1(t, r, from, boss)
	done, text := awaitRan(t, viewRig{rig: r}, base, key, runDone)
	if !slices.Equal(roomsOfRun(done), []uint8{1}) {
		t.Errorf("the resident's view: %s", text)
	}
}

// A restart takes up a resident's run, and sends the rooms its apartments
// hold then; with none left the run is done.
func TestApartmentConfigRoomLeavesAcrossARestart(t *testing.T) {
	t.Parallel()
	for name, left := range map[string][]int{"one room": {2}, "every room": {1, 2}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k, crash := killAt(t, "kept")
			r := startServer(t, storedRooms(), settled(crash))
			uids := roomUIDs(t, r.ts)
			key := pair(t, r.st, uids[1], uids[2])
			boss := userToken(t, r.st, "boss", store.RoleOwner)
			part, err := r.st.CubeKey("KEQ0000100")
			if err != nil {
				t.Fatal(err)
			}
			k.st = r.st
			planRun(t, viewRig{rig: r}, "/api/v1/apartments/pair/cubes/"+part+"/config", key, eco12)
			st := k.kill(r)
			for _, n := range left {
				if _, err := st.RemoveApartmentRoom(t.Context(), "pair", uids[n], 0); err != nil {
					t.Fatal(err)
				}
			}
			from := r.lines.Mark()
			after := startedAgain(t, r, st, settled(nil))
			if len(left) == 1 {
				onlyRoom1(t, after, from, boss)
				return
			}
			var v ran
			testkit.Eventually(t, "the run done", func() bool {
				return getJSON(t, after.ts, boss, runPath, &v) == 200 && v.State == runDone
			})
			for _, room := range v.Rooms {
				if room.State != unitUnsent || room.Why != whyScope {
					t.Errorf("room %d: %s %s", room.RoomID, room.State, room.Why)
				}
			}
			after.lines.HasNot(t, from, "a radio command", cubewatch.Type('s', 'z'))
		})
	}
}

// A resident's stream says that a run of one of its rooms changed, and
// nothing more; a run without them is silence, and its log holds no line.
func TestApartmentConfigEvents(t *testing.T) {
	t.Parallel()
	v, rita, _, boss := residents(t)
	v.keepAliveByTest()
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
	g := v.openApt(t, rita, "", "")
	_, _, from := aptBurst(t, g, 0, p1, p2)
	cube := "/api/v1/cubes/KEQ0000100/config"

	planRun(t, v, cube, boss, eco2)
	awaitRan(t, v, cube, boss, runDone)
	v.rt.send(cEvent("change", 1, "", 99, time.Now()))
	_, mark := g.Await(t, from, "the marker", func(e testkit.Event) bool { return numOf(t, e) == 99 })
	for _, e := range g.Since(from, nil)[:mark-from] {
		if strings.HasPrefix(e.Kind, "config_run") {
			t.Errorf("a run without its rooms: %s %s", e.Kind, e.Data)
		}
	}

	planRun(t, v, cube, boss, `{"changes":[{"room_id":1,"set":{"eco_temp":15}},{"room_id":2,"set":{"eco_temp":15}}]}`)
	g.Await(t, mark, "the room's event", func(e testkit.Event) bool { return e.Kind == "config_run_room" })
	g.Await(t, mark, "the run's event", func(e testkit.Event) bool { return e.Kind == "config_run" })
	awaitRan(t, v, cube, boss, runDone)
	v.rt.send(cEvent("change", 1, "", 98, time.Now()))
	g.Await(t, mark, "the second marker", func(e testkit.Event) bool { return numOf(t, e) == 98 })
	for _, e := range g.Since(mark, nil) {
		if !strings.HasPrefix(e.Kind, "config_run") {
			continue
		}
		for key := range dataOf(t, e) {
			if !slices.Contains([]string{"id", "kind", "source", "level", "time", "cube"}, key) {
				t.Errorf("%s carries %s: %s", e.Kind, key, e.Data)
			}
		}
		if dataOf(t, e)["level"] != "info" {
			t.Errorf("%s: %s", e.Kind, e.Data)
		}
		tellsNothing(t, e.Kind, strings.ReplaceAll(e.Data, mustPart(t, v, "KEQ0000100"), ""))
	}
	code, text := callAPI(t, v.ts, "GET", "/api/v1/log", rita, "")
	if code != 200 || strings.Contains(text, "config_run") {
		t.Errorf("the log: %d %s", code, text)
	}
}

// commandOfRun is the state of the command of the latest request that
// started a run.
func commandOfRun(t *testing.T, v viewRig, boss string) (state string) {
	t.Helper()
	var id int64
	for _, row := range auditRows(t, v.ts, boss, "") { // the newest first
		if row.Action == "config.run" {
			id = row.CommandID
			break
		}
	}
	testkit.Eventually(t, "the run's command over", func() bool {
		var c struct{ State string }
		code := getJSON(t, v.ts, boss, "/api/v1/commands/"+strconv.FormatInt(id, 10), &c)
		state = c.State
		return code == 200 && state != "queued" && state != "sent"
	})
	return state
}

// A Retry of one room after an abort carries the other rooms unsent; its
// command did what it was asked.
func TestApartmentConfigRetryOfOneRoomSucceeds(t *testing.T) {
	t.Parallel()
	v, _, _, boss := residents(t, dutyHeld())
	const cube = "/api/v1/cubes/KEQ0000100/config"
	planRun(t, v, cube, boss, eco12)
	first, _ := awaitRan(t, v, cube, boss, runWaiting)
	if code, text := callAPI(t, v.ts, "DELETE", cube+"/run", boss, ""); code != 200 {
		t.Fatalf("abort: %d %s", code, text)
	}
	awaitRan(t, v, cube, boss, runAborted)
	v.fc.SetDuty(0)
	v.fc.Drop()
	testkit.Eventually(t, "the Cube read again", func() bool { return v.rt.client.Connected() && v.rt.client.Budget().DutyCyclePct == 0 })
	planRun(t, v, cube, boss, `{"of":"`+first.ID+`","action":"retry","room_id":1}`)
	awaitRan(t, v, cube, boss, runDone)
	if state := commandOfRun(t, v, boss); state != "acknowledged" {
		t.Errorf("the retry's command: %s", state)
	}
}

// The room about to be sent leaves the apartment between the check before
// the send and the Cube's locks: it is not sent.
func TestApartmentConfigRoomLeavesAtTheLocks(t *testing.T) {
	t.Parallel()
	at, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	r := startServer(t, storedRooms(), quick(func(o *runTimes) {
		o.crash = func(point string) {
			if point == "locking" {
				once.Do(func() { close(at); <-release })
			}
		}
	}))
	free := sync.OnceFunc(func() { close(release) })
	t.Cleanup(free)
	uids := roomUIDs(t, r.ts)
	key := pair(t, r.st, uids[1], uids[2])
	boss := userToken(t, r.st, "boss", store.RoleOwner)
	part, err := r.st.CubeKey("KEQ0000100")
	if err != nil {
		t.Fatal(err)
	}
	v := viewRig{rig: r}
	from := r.lines.Mark()
	planRun(t, v, "/api/v1/apartments/pair/cubes/"+part+"/config", key, eco12)
	select {
	case <-at:
	case <-time.After(testkit.Scale(10 * time.Second)):
		t.Fatal("the run never came to the locks")
	}
	if _, err := r.st.RemoveApartmentRoom(t.Context(), "pair", uids[1], 0); err != nil {
		t.Fatal(err)
	}
	free()
	done, text := awaitRan(t, v, "/api/v1/cubes/KEQ0000100/config", boss, runDone)
	if len(done.Rooms) != 2 || done.Rooms[0].State != unitUnsent || done.Rooms[0].Why != whyScope || done.Rooms[1].State == unitUnsent {
		t.Errorf("the run: %s", text)
	}
	for _, sent := range r.sentTo(from) {
		if strings.Contains(sent, "0a0201") || strings.Contains(sent, "0a0202") || strings.Contains(sent, "0a0203") {
			t.Errorf("sent to the room that left: %s", sent)
		}
	}
}

// A room that leaves while the start waits for the Cube's structure is no
// longer what was planned.
func TestApartmentConfigRoomLeavesBeforeTheStart(t *testing.T) {
	t.Parallel()
	r := startServer(t, storedRooms(), quick(nil), withLog(nil))
	uids := roomUIDs(t, r.ts)
	key := pair(t, r.st, uids[1], uids[2])
	part, err := r.st.CubeKey("KEQ0000100")
	if err != nil {
		t.Fatal(err)
	}
	base := "/api/v1/apartments/pair/cubes/" + part + "/config"
	code, text := callAPI(t, r.ts, "POST", base+"/plan", key, eco12)
	var p struct{ Plan string }
	if code != 200 || json.Unmarshal([]byte(text), &p) != nil {
		t.Fatalf("plan: %d %s", code, text)
	}
	unlock, err := r.rt.lockStructure(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	free := sync.OnceFunc(unlock)
	t.Cleanup(free)
	from := r.log.Mark()
	type answer struct {
		code int
		text string
		err  error
	}
	got := make(chan answer, 1)
	go func() {
		resp, text, err := testkit.TryRequest(r.ts.URL, "POST", base+"/run?plan="+p.Plan, key, eco12)
		a := answer{text: text, err: err}
		if resp != nil {
			a.code = resp.StatusCode
		}
		got <- a
	}()
	r.log.Await(t, from, "the start's wait for the lock", testkit.Msg("settings run waits for the structure lock"))
	if _, err := r.st.RemoveApartmentRoom(t.Context(), "pair", uids[2], 0); err != nil {
		t.Fatal(err)
	}
	free()
	if a := <-got; a.err != nil || a.code != 409 || answerCode(a.text) != "config_plan_changed" {
		t.Errorf("the start: %d %s %v", a.code, a.text, a.err)
	}
}

// A resident's stay ends while its run's command waits in the queue: the
// command is withdrawn, and another resident is not told that it was the
// starter's scope.
func TestApartmentConfigStayEndedInTheQueue(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"by the maker", "by the clock"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			clock := testkit.NewClock(time.Now())
			// the run is held before its locks, so that the command in front
			// is in the queue first, after whatever the start reads
			locking, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			v := startViewRigWith(t, clock, nil, runTimesFor(func(o *runTimes) {
				o.crash = func(point string) {
					if point == "locking" {
						once.Do(func() { close(locking); <-release })
					}
				}
			}))
			free := sync.OnceFunc(func() { close(release) })
			t.Cleanup(free)
			v.scopeWorld(t)
			boss := userToken(t, v.st, "boss", store.RoleOwner)
			rita, ritaKey := v.guest(t, "rita", lodger, 0)
			sam, samKey := v.guest(t, "sam", lodger, 0)
			stay := v.stayNow(t, clock.Now(), "casa", rita.Name)
			at := func(d time.Duration) string { return clock.Now().Add(d).In(zurich).Format(store.LocalLayout) }
			if _, err := v.st.AddStay(t.Context(), "casa", sam.Name, at(-time.Hour), at(100*time.Hour), 0); err != nil {
				t.Fatal(err)
			}
			base := aptCube(t, v, "casa")

			planRun(t, v, base, ritaKey, eco1)
			select {
			case <-locking:
			case <-time.After(testkit.Scale(10 * time.Second)):
				t.Fatal("the run never came to the locks")
			}
			speak := v.muteAt('s')
			first := v.lines.Mark()
			v.rt.queue.Enqueue(engine.Command{Priority: engine.PriorityHigh, Lines: []cube.Message{cube.CmdLockControls(cube.Target{RFAddress: 0x0a0204}, true)}})
			v.lines.Await(t, first, "the command in front", cubewatch.Type('s'))
			from := v.lines.Mark()
			free()
			testkit.Eventually(t, "the run's command queued", func() bool {
				return v.rt.queue.Pending(func(c engine.Command) bool { return c.Wakeup })
			})
			if how == "by the maker" {
				if code, text := callAPI(t, v.ts, "DELETE", "/api/v1/apartments/casa/users/rita/stays/"+stay.ID, boss, ""); code >= 300 {
					t.Fatalf("the stay's end: %d %s", code, text)
				}
			} else {
				clock.Add(2 * time.Hour)
			}
			speak()
			const cube = "/api/v1/cubes/KEQ0000100/config"
			done, text := awaitRan(t, v, cube, boss, runDone)
			if len(done.Rooms) != 1 || done.Rooms[0].State != unitUnsent || done.Rooms[0].Why != whyScope {
				t.Errorf("the run: %s", text)
			}
			v.lines.HasNot(t, from, "the run's wakeup", cubewatch.Type('z'))
			seen, text := ranAt(t, v, base, samKey)
			if seen.Own || len(seen.Rooms) != 1 || strings.Contains(compacted(text), `"why":"scope"`) {
				t.Errorf("another resident's view: %s", text)
			}
		})
	}
}

// A call through an integration is not given a run of more than its
// apartments hold now, which its user started without it; one started
// through the same identity is its own.
func TestApartmentConfigOwnRunOfMoreThanTheScope(t *testing.T) {
	t.Parallel()
	const cube = "/api/v1/cubes/KEQ0000100/config"
	for _, c := range []struct {
		name      string
		over, via bool // the run is over; started through the integration
	}{
		{"going on", false, false},
		{"over, sent beyond the scope", true, false},
		{"going on, started through the identity", false, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var more []startOpt
			if !c.over {
				more = append(more, dutyHeld())
			}
			v, _, _, _ := residents(t, more...)
			mona := userToken(t, v.st, "mona", store.RoleManager)
			call := viaIntegration(t, v, "mona")
			body := eco12
			code, text := call("GET", "/api/v1/me", "")
			if code != 200 {
				t.Fatalf("me: %d %s", code, text)
			}
			if c.via {
				code, text = call("POST", cube+"/plan", body)
				var p struct{ Plan string }
				if code != 200 || json.Unmarshal([]byte(text), &p) != nil {
					t.Fatalf("plan: %d %s", code, text)
				}
				if code, text = call("POST", cube+"/run?plan="+p.Plan, body); code != 202 {
					t.Fatalf("run: %d %s", code, text)
				}
			} else {
				planRun(t, v, cube, mona, body)
			}
			want := runWaiting
			if c.over {
				want = runDone
			}
			done, _ := awaitRan(t, v, cube, mona, want)
			limitIntegrationUser(t, v, "casa")
			base := aptCube(t, v, "casa")
			code, text = call("GET", base+"/run", "")
			if code != 200 || strings.Contains(compacted(text), `"own":true`) != c.via || strings.Contains(compacted(text), `"room_id":2`) {
				t.Errorf("the run: %d %s", code, text)
			}
			switch {
			case c.over:
				for _, action := range []string{"retry", "undo"} {
					code, text := call("POST", base+"/plan", `{"of":"`+done.ID+`","action":"`+action+`"}`)
					if code != 404 || answerCode(text) != "config_run_none" {
						t.Errorf("%s: %d %s", action, code, text)
					}
				}
			case c.via:
				if code, text := call("DELETE", base+"/run", ""); code != 200 {
					t.Errorf("abort: %d %s", code, text)
				}
			default:
				if code, text := call("DELETE", base+"/run", ""); code != 404 || answerCode(text) != "config_run_none" {
					t.Errorf("abort: %d %s", code, text)
				}
			}
		})
	}
	// Both apartments are the user's: the run is its own, and each route
	// takes its rooms alone.
	t.Run("over, within the scope", func(t *testing.T) {
		t.Parallel()
		v, _, _, boss := residents(t)
		mona := userToken(t, v.st, "mona", store.RoleManager)
		planRun(t, v, cube, mona, eco12)
		done, _ := awaitRan(t, v, cube, mona, runDone)
		v.stayNow(t, time.Now(), "casa", "mona")
		v.stayNow(t, time.Now(), "other", "mona")
		base := aptCube(t, v, "casa")
		code, text := callAPI(t, v.ts, "POST", base+"/plan", mona, `{"of":"`+done.ID+`","action":"retry","room_id":2}`)
		if code != 404 || answerCode(text) != "room_unknown" {
			t.Errorf("retry of a room outside the route's: %d %s", code, text)
		}
		plan, _ := planRun(t, v, base, mona, `{"of":"`+done.ID+`","action":"undo"}`)
		if strings.Contains(compacted(plan), `"room_id":2`) || strings.Contains(plan, "0a0204") {
			t.Errorf("the undo's plan: %s", plan)
		}
		undone, text := awaitRan(t, v, cube, boss, runDone)
		if !slices.Equal(roomsOfRun(undone), []uint8{1}) {
			t.Errorf("the undo: %s", text)
		}
	})
}

// viaIntegration is a call through an integration for its user Anna, who
// is linked to the user name.
func viaIntegration(t *testing.T, v viewRig, name string) func(method, path, body string) (int, string) {
	t.Helper()
	i, key := registerHA(t, v.st, []string{"read", "setpoint", "lock", "configure"})
	call := func(method, path, body string) (int, string) {
		t.Helper()
		resp, text := callWith(t, v.ts, method, path, key, body, as(haAnna, LevelAdmin))
		return resp.StatusCode, text
	}
	if code, text := call("GET", "/api/v1/me", ""); code != 200 {
		t.Fatalf("me: %d %s", code, text)
	}
	u, ok, err := v.st.User(t.Context(), name)
	if err != nil || !ok {
		t.Fatalf("user %s: %v %v", name, ok, err)
	}
	if _, err := v.st.UpdateUser(t.Context(), i.UUID+":"+haAnna, func(u *store.User) error { u.Role = store.RoleManager; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := v.st.LinkIntegrationUser(t.Context(), i.ID, haAnna, u.ID, 0); err != nil {
		t.Fatal(err)
	}
	return call
}

// limitIntegrationUser limits the integration's user, and with it every
// call for it, to the apartment.
func limitIntegrationUser(t *testing.T, v viewRig, apt string) {
	t.Helper()
	list, err := v.st.Integrations(t.Context())
	if err != nil || len(list) != 1 {
		t.Fatalf("integrations: %d %v", len(list), err)
	}
	if _, err := v.st.AddStay(t.Context(), apt, list[0].UUID+":"+haAnna, "", "", 0); err != nil {
		t.Fatal(err)
	}
}

// A resident keeps its run when one of its rooms leaves the apartment: it
// aborts it, and its undo leaves that room out.
func TestApartmentConfigOwnRunAfterARoomLeaves(t *testing.T) {
	t.Parallel()
	for _, over := range []bool{false, true} {
		t.Run(fmt.Sprint("over ", over), func(t *testing.T) {
			t.Parallel()
			opts := []startOpt{storedRooms(), quick(nil)}
			if !over {
				opts = append(opts, dutyHeld())
			}
			r := startServer(t, opts...)
			uids := roomUIDs(t, r.ts)
			key := pair(t, r.st, uids[1], uids[2])
			boss := userToken(t, r.st, "boss", store.RoleOwner)
			part, err := r.st.CubeKey("KEQ0000100")
			if err != nil {
				t.Fatal(err)
			}
			v, base := viewRig{rig: r}, "/api/v1/apartments/pair/cubes/"+part+"/config"
			planRun(t, v, base, key, eco12)
			want := runWaiting
			if over {
				want = runDone
			}
			first, _ := awaitRan(t, v, base, key, want)
			if _, err := r.st.RemoveApartmentRoom(t.Context(), "pair", uids[2], 0); err != nil {
				t.Fatal(err)
			}
			if seen, text := ranAt(t, v, base, key); !seen.Own {
				t.Errorf("the run: %s", text)
			}
			if !over {
				if code, text := callAPI(t, r.ts, "DELETE", base+"/run", key, ""); code != 200 {
					t.Errorf("abort: %d %s", code, text)
				}
				return
			}
			from := r.lines.Mark()
			planRun(t, v, base, key, `{"of":"`+first.ID+`","action":"undo"}`)
			undone, text := awaitRan(t, v, "/api/v1/cubes/KEQ0000100/config", boss, runDone)
			if !slices.Equal(roomsOfRun(undone), []uint8{1}) {
				t.Errorf("the undo: %s", text)
			}
			for _, sent := range r.sentTo(from) {
				if strings.Contains(sent, "0a0204") || strings.Contains(sent, "0a0206") {
					t.Errorf("sent to the room that left: %s", sent)
				}
			}
		})
	}
}

// A write that nudges withdraws no command of a starter that is not
// limited, and a limited one's is sent all the same, with no word of the
// budget.
func TestApartmentConfigNudgeInTheQueue(t *testing.T) {
	t.Parallel()
	for _, limited := range []bool{false, true} {
		t.Run(fmt.Sprint("limited ", limited), func(t *testing.T) {
			t.Parallel()
			at, release := make(chan struct{}), make(chan struct{})
			var once sync.Once
			v := startViewRigWith(t, nil, nil, withLog(nil), runTimesFor(func(o *runTimes) {
				o.crash = func(point string) {
					if point == "locking" {
						once.Do(func() { close(at); <-release })
					}
				}
			}))
			free := sync.OnceFunc(func() { close(release) })
			t.Cleanup(free)
			v.scopeWorld(t)
			boss := userToken(t, v.st, "boss", store.RoleOwner)
			const onCube = "/api/v1/cubes/KEQ0000100/config"
			base, key := onCube, boss
			if limited {
				rita, ritaKey := v.guest(t, "rita", lodger, 0)
				v.stayNow(t, time.Now(), "casa", rita.Name)
				base, key = aptCube(t, v, "casa"), ritaKey
			}
			planRun(t, v, base, key, eco1)
			select {
			case <-at:
			case <-time.After(testkit.Scale(10 * time.Second)):
				t.Fatal("the run never came to the locks")
			}
			speak := v.muteAt('s')
			first := v.lines.Mark()
			v.rt.queue.Enqueue(engine.Command{Priority: engine.PriorityHigh, Lines: []cube.Message{cube.CmdLockControls(cube.Target{RFAddress: 0x0a0204}, true)}})
			v.lines.Await(t, first, "the command in front", cubewatch.Type('s'))
			logged := v.log.Mark()
			free()
			testkit.Eventually(t, "the run's command queued", func() bool {
				return v.rt.queue.Pending(func(c engine.Command) bool { return c.Wakeup })
			})
			v.s.streamNudge.nudge()
			speak()
			awaitRan(t, v, onCube, boss, runDone)
			if !limited {
				v.log.HasNot(t, logged, "a withdrawn command", testkit.Msg("command failed"))
			}
			for _, msg := range []string{"settings run", "settings run of a room"} {
				v.log.HasNot(t, logged, "a line that says the budget holds the run", testkit.Msg(msg, "why", "budget"))
			}
		})
	}
}

// A Retry of one room did what it was asked, though the run holds another
// room left out before.
func TestApartmentConfigRetryBesideARoomLeftOut(t *testing.T) {
	t.Parallel()
	r := startServer(t, storedRooms(), dutyHeld(), quick(func(o *runTimes) { o.starter = 20 * time.Millisecond }))
	uids := roomUIDs(t, r.ts)
	key := pair(t, r.st, uids[1], uids[2])
	boss := userToken(t, r.st, "boss", store.RoleOwner)
	part, err := r.st.CubeKey("KEQ0000100")
	if err != nil {
		t.Fatal(err)
	}
	const cube = "/api/v1/cubes/KEQ0000100/config"
	v := viewRig{rig: r}
	planRun(t, v, "/api/v1/apartments/pair/cubes/"+part+"/config", key, eco12)
	first, _ := awaitRan(t, v, cube, boss, runWaiting)
	if _, err := r.st.RemoveApartmentRoom(t.Context(), "pair", uids[1], 0); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "room 1 left out", func() bool {
		seen, _ := ranAt(t, v, cube, boss)
		return len(seen.Rooms) == 2 && seen.Rooms[0].State == unitUnsent
	})
	if code, text := callAPI(t, r.ts, "DELETE", cube+"/run", boss, ""); code != 200 {
		t.Fatalf("abort: %d %s", code, text)
	}
	awaitRan(t, v, cube, boss, runAborted)
	r.fc.SetDuty(0)
	r.fc.Drop()
	testkit.Eventually(t, "the Cube read again", func() bool { return r.rt.client.Connected() && r.rt.client.Budget().DutyCyclePct == 0 })
	planRun(t, v, cube, boss, `{"of":"`+first.ID+`","action":"retry","room_id":2}`)
	awaitRan(t, v, cube, boss, runDone)
	if state := commandOfRun(t, v, boss); state != "acknowledged" {
		t.Errorf("the retry's command: %s", state)
	}
}

// A limited caller is shown the thermostats that are in its rooms now, and a
// room as those make it: not one moved away since, nor one the Cube holds
// no more.
func TestApartmentConfigViewAfterThermostatsLeave(t *testing.T) {
	t.Parallel()
	v, rita, _, boss := residents(t)
	base := aptCube(t, v, "casa")
	planRun(t, v, base, rita, eco1)
	awaitRan(t, v, base, rita, runDone)
	// as if the two that leave had not taken theirs
	run := v.rt.runs.current()
	run.mu.Lock()
	for _, d := range run.units[0].(*roomUnit).devices {
		if d.rf != 0x0a0201 {
			d.fields[0].state = unitFailed
		}
	}
	run.mu.Unlock()
	if seen, text := ranAt(t, v, base, rita); seen.Rooms[0].State != unitPartial {
		t.Fatalf("before: %s", text)
	}
	const cube = "/api/v1/cubes/KEQ0000100"
	if code, text := callAPI(t, v.ts, "PUT", cube+"/devices/0a0202", boss, `{"room_id":2}`); code != 200 {
		t.Fatalf("move: %d %s", code, text)
	}
	if code, text := callAPI(t, v.ts, "DELETE", cube+"/devices/0a0203", boss, ""); code != 200 {
		t.Fatalf("remove: %d %s", code, text)
	}
	testkit.Eventually(t, "the two gone from the room", func() bool {
		return v.rt.deviceRoom("0a0202") == 2 && v.rt.deviceRoom("0a0203") == 0
	})
	seen, text := ranAt(t, v, base, rita)
	if len(seen.Rooms) != 1 || len(seen.Rooms[0].Devices) != 1 || seen.Rooms[0].Devices[0].RFAddress != "0a0201" ||
		seen.Rooms[0].State == unitPartial || seen.Rooms[0].State == unitFailed {
		t.Errorf("the view: %s", text)
	}
}

// A run that only waits reads the store again for a starter limited to
// apartments alone, and now and then: so it sees a room leave.
func TestApartmentConfigStarterReadsWhileWaiting(t *testing.T) {
	t.Parallel()
	for _, limited := range []bool{false, true} {
		t.Run(fmt.Sprint("limited ", limited), func(t *testing.T) {
			t.Parallel()
			var reads atomic.Int32
			r := startServer(t, storedRooms(), dutyHeld(), quick(func(o *runTimes) {
				if limited {
					o.starter = 20 * time.Millisecond
				}
				o.crash = func(at string) {
					if at == "starter" {
						reads.Add(1)
					}
				}
			}))
			uids := roomUIDs(t, r.ts)
			key := pair(t, r.st, uids[1], uids[2])
			boss := userToken(t, r.st, "boss", store.RoleOwner)
			part, err := r.st.CubeKey("KEQ0000100")
			if err != nil {
				t.Fatal(err)
			}
			v, base := viewRig{rig: r}, "/api/v1/apartments/pair/cubes/"+part+"/config"
			if !limited {
				base, key = "/api/v1/cubes/KEQ0000100/config", boss
			}
			planRun(t, v, base, key, eco12)
			awaitRan(t, v, base, key, runWaiting)
			before := reads.Load()
			more := testkit.Within(500*time.Millisecond, func() bool { return reads.Load() > before+1 })
			if more != limited {
				t.Errorf("%d more reads of the starter while it waits", reads.Load()-before)
			}
			if !limited {
				return
			}
			if _, err := r.st.RemoveApartmentRoom(t.Context(), "pair", uids[2], 0); err != nil {
				t.Fatal(err)
			}
			testkit.Eventually(t, "the room left out while the run waits", func() bool {
				seen, _ := ranAt(t, v, "/api/v1/cubes/KEQ0000100/config", boss)
				return len(seen.Rooms) == 2 && seen.Rooms[1].State == unitUnsent
			})
		})
	}
}

// A key lock needs lock on the apartment's route as on the Cube's.
func TestApartmentConfigKeyLockNeedsLock(t *testing.T) {
	t.Parallel()
	v, _, _, _ := residents(t)
	if _, err := v.st.AddRole(t.Context(), store.Role{Key: "nolock", Capabilities: []string{"read", "configure"}}, 0); err != nil {
		t.Fatal(err)
	}
	nan, key := v.guest(t, "nan", "nolock", 0)
	v.stayNow(t, time.Now(), "casa", nan.Name)
	base := aptCube(t, v, "casa")
	code, text := callAPI(t, v.ts, "POST", base+"/plan", key, `{"changes":[{"room_id":1,"set":{"locked":true}}]}`)
	if code != 403 || answerCode(text) != "capability_required" {
		t.Errorf("a key lock without lock: %d %s", code, text)
	}
	if code, text := callAPI(t, v.ts, "POST", base+"/plan", key, eco1); code != 200 {
		t.Errorf("without a key lock: %d %s", code, text)
	}
}

// No refusal to a limited caller carries a serial, a run, a user or a
// store's text.
func TestApartmentConfigLimitedRefusals(t *testing.T) {
	t.Parallel()
	s := startServer(t).s
	req := httptest.NewRequest("GET", "/x", nil)
	for _, c := range []struct {
		in     error
		status int
		code   string
	}{
		{refuse(http.StatusConflict, codeCubeOtherSerial, "KEQ0000900", "KEQ0000100"), 503, "cube_not_connected_yet"},
		{refuse(http.StatusConflict, codeRestoreRunning), 409, "config_locked"},
		{refuse(http.StatusConflict, codeConfigRunRunning), 409, "config_locked"},
		{structureLocked("abc", "boss"), 409, "config_locked"},
		{refuseSaying(http.StatusServiceUnavailable, "the backup of KEQ0000100 was not stored", codeConfigBackupNotStored, nil), 503, "config_backup_not_stored"},
		// what is no refusal of the request's own has no code and no text
		{refuse(http.StatusConflict, codeCubeNotServed, "KEQ0000100"), 409, ""},
		{refuse(http.StatusNotFound, codeCubeNotServed, "KEQ0000100"), 404, ""},
		{fail(http.StatusConflict, "boss holds KEQ0000100"), 409, ""},
		// a lock waited for too long, without the context's words
		{refuseSaying(http.StatusBadGateway, "the table of boss: context deadline exceeded", codeCommandTimedOut), 502, "command_timed_out"},
		{refuse(http.StatusBadRequest, codeConfigNothingToSend), 400, "config_nothing_to_send"},
		{passed(http.StatusBadRequest, errors.New("temperature 99"), codeConfigNotEncodable), 400, "config_not_encodable"},
		{fail(http.StatusBadRequest, "bad body: unexpected end"), 400, ""},
		{fail(http.StatusInternalServerError, "table of boss in KEQ0000100"), 500, ""},
		{errors.New("boss, KEQ0000100"), 500, ""},
	} {
		var he *httpError
		if !errors.As(s.limitedRefusal(req, c.in), &he) {
			t.Fatalf("%v: no refusal", c.in)
		}
		body, err := json.Marshal(he.body())
		if err != nil {
			t.Fatal(err)
		}
		if he.status != c.status || answerCode(string(body)) != c.code {
			t.Errorf("%v: %d %s", c.in, he.status, body)
		}
		for _, secret := range []string{"KEQ", "boss", "abc", "table", "deadline", "params"} {
			// the one own refusal here that names what is wrong
			if secret == "params" && c.code == "config_not_encodable" {
				continue
			}
			if strings.Contains(string(body), secret) {
				t.Errorf("%v tells %q: %s", c.in, secret, body)
			}
		}
	}
}
