// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"net/http"
	"slices"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
)

// The tests of the device's lives and of the lives it may replace (AP
// Apartments v1.4, Block 3, D48-A) run on the rooms fixture, as the
// replacement's do (devicelife_replace_test.go).

// moveNew moves the rig's device rf into room 1 as a move answered new:
// its life ends and the next one starts there.
func moveNew(t *testing.T, r *rig, rf string) {
	t.Helper()
	if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/"+rf, `{"room_id": 1, "life": "new", "copy": false}`); code != 200 || out["life"] == nil {
		t.Fatalf("move %s: %d %v", rf, code, out)
	}
}

// listOf is the list the GET of path answers under key, as maps.
func listOf(t *testing.T, r *rig, path, key string) []map[string]any {
	t.Helper()
	code, out := do(t, r.ts, "GET", path, "")
	if code != http.StatusOK {
		t.Fatalf("GET %s: %d %v", path, code, out)
	}
	raw, ok := out[key].([]any)
	if !ok {
		t.Fatalf("GET %s: no %s list: %v", path, key, out)
	}
	list := make([]map[string]any, 0, len(raw))
	for _, e := range raw {
		list = append(list, e.(map[string]any))
	}
	return list
}

// byUUID indexes a list of lives by uuid.
func byUUID(list []map[string]any) map[string]map[string]any {
	out := map[string]map[string]any{}
	for _, e := range list {
		out[e["uuid"].(string)] = e
	}
	return out
}

// GET …/lives lists every life of the device, oldest first, across the
// Cubes the store keeps: 0a0204's two on its Cube (a move answered new
// ended the first) and the one of the second Cube that holds its serial;
// each with its Cube, room and the links of a replacement.
func TestDeviceLives(t *testing.T) {
	t.Parallel()
	r, rt2 := startWithSecondCube(t)
	first := lifeRow(t, r, "0a0204")
	moveNew(t, r, "0a0204")
	next := lifeRow(t, r, "0a0204")
	other, _, _ := r.st.DeviceByRF(t.Context(), rt2.storeID.Load(), "0a0306")
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0205/life", `{"replaces": "`+first.UUID+`"}`); code != 200 {
		t.Fatalf("replaces: %d %v", code, out)
	}
	replacer := lifeRow(t, r, "0a0205")

	lives := listOf(t, r, confirmBase+"/devices/0a0204/lives", "lives")
	if len(lives) != 3 {
		t.Fatalf("the lives: %v", lives)
	}
	if !slices.IsSortedFunc(lives, func(a, b map[string]any) int { return compareText(a["started_at"], b["started_at"]) }) {
		t.Errorf("not oldest first: %v", lives)
	}
	got := byUUID(lives)
	if l := got[first.UUID]; l["cube"] != "KEQ0000100" || l["life"] != float64(0) || l["ended_at"] == nil || l["replaced_by"] != replacer.UUID || l["replaced_as"] != "ended" {
		t.Errorf("the ended life: %v", l)
	}
	if l := got[next.UUID]; l["cube"] != "KEQ0000100" || l["life"] != float64(1) || l["ended_at"] != nil || l["replaced_by"] != nil {
		t.Errorf("the live life: %v", l)
	} else if room, _ := l["room"].(map[string]any); room["cube"] != "KEQ0000100" || room["room_id"] != float64(1) || room["room_uid"] == "" {
		t.Errorf("the live life's room: %v", l)
	}
	if l := got[other.UUID]; l["cube"] != "KEQ0000300" || l["ended_at"] != nil {
		t.Errorf("the life on the second Cube: %v", l)
	} else if room, _ := l["room"].(map[string]any); room["cube"] != "KEQ0000300" {
		t.Errorf("the second Cube's life's room: %v", l)
	}
	// The replacing device's one life links back.
	own := listOf(t, r, confirmBase+"/devices/0a0205/lives", "lives")
	if len(own) != 1 || own[0]["uuid"] != replacer.UUID || own[0]["replaces"] != first.UUID {
		t.Errorf("the replacing device's lives: %v", own)
	}
}

// compareText orders two JSON strings.
func compareText(a, b any) int {
	x, y := a.(string), b.(string)
	switch {
	case x < y:
		return -1
	case x > y:
		return 1
	}
	return 0
}

// GET …/predecessors lists the lives that a link accepts, across the Cubes
// the store keeps (R11, Block 2a), each with its Cube and its state: an
// active one, a hidden one, an ended one with its end; of the second Cube
// an ended and a hidden life of other devices. Left out: a wall thermostat
// and a window contact (another type family), the device itself, a life
// another device replaces already, the life of the same device on the other
// Cube, a life active on the other Cube, and, once linked, the life the
// device replaces.
func TestDevicePredecessors(t *testing.T) {
	t.Parallel()
	r, rt2 := startWithSecondCube(t, hiddenParked(0x0a0202, 0x0a0203))
	ctx := t.Context()
	first := lifeRow(t, r, "0a0204")
	taken := lifeRow(t, r, "0a0203")
	setHidden(t, r, 0x0a0202, 0x0a0203)
	moveNew(t, r, "0a0204")
	next := lifeRow(t, r, "0a0204")
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0206/life", `{"replaces": "`+taken.UUID+`"}`); code != 200 {
		t.Fatalf("replaces: %d %v", code, out)
	}
	hidden := lifeRow(t, r, "0a0202")
	active := lifeRow(t, r, "0a0206")
	// the second Cube: a hidden life of another device, an ended one, an active one, the same device
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000300", "", `{"hidden": ["0a0304"]}`); code != 200 {
		t.Fatalf("hidden on the second Cube: %d %s", code, text)
	}
	farHidden, farEnded := rowAt(t, r, rt2, "0a0304"), rowAt(t, r, rt2, "0a0305")
	farActive, same := rowAt(t, r, rt2, "0a0303"), rowAt(t, r, rt2, "0a0306")
	md := rt2.client.Snapshot().Metadata()
	if _, err := r.st.SyncDevices(ctx, rt2.storeID.Load(), "KEQ0000300", slices.DeleteFunc(deviceInputs(md, nil), func(d store.DeviceInput) bool { return d.RFAddress == "0a0305" })); err != nil {
		t.Fatal(err)
	}
	farEnded = rowOf(t, r, farEnded.UUID)
	if farEnded.EndedAt == "" {
		t.Fatalf("the second Cube's life did not end: %+v", farEnded)
	}

	got := listOf(t, r, confirmBase+"/devices/0a0205/predecessors", "predecessors")
	states := map[string]string{}
	for _, p := range got {
		states[p["uuid"].(string)] = p["state"].(string)
	}
	want := map[string]string{hidden.UUID: "hidden", next.UUID: "active", first.UUID: "ended", active.UUID: "active", farHidden.UUID: "hidden", farEnded.UUID: "ended"}
	if len(got) != len(want) {
		t.Fatalf("the candidates: %v", got)
	}
	for uuid, state := range want {
		if states[uuid] != state {
			t.Errorf("candidate %s: state %q, want %q (%v)", uuid, states[uuid], state, got)
		}
	}
	// Active first, then hidden, then ended.
	if got[len(got)-1]["state"] != "ended" || got[len(got)-3]["state"] != "hidden" {
		t.Errorf("the order: %v", got)
	}
	by := byUUID(got)
	if p := by[first.UUID]; p["ended_at"] == nil || p["name"] != first.CubeName || p["type"] != "radiator_thermostat" || p["cube"] != "KEQ0000100" {
		t.Errorf("the ended candidate: %v", p)
	}
	if p := by[next.UUID]; p["ended_at"] != nil {
		t.Errorf("the active candidate has an end: %v", p)
	} else if room, _ := p["room"].(map[string]any); room["room_id"] != float64(1) {
		t.Errorf("the active candidate's room: %v", p)
	}
	for _, d := range []store.Device{farHidden, farEnded} {
		if p := by[d.UUID]; p["cube"] != "KEQ0000300" || p["name"] != d.CubeName {
			t.Errorf("a candidate of the second Cube: %v", p)
		}
	}
	for _, d := range []store.Device{farActive, same} {
		if _, in := by[d.UUID]; in {
			t.Errorf("a life that would be refused is a candidate: %v", by[d.UUID])
		}
	}
	// The wall thermostat and the window contact have no other of their
	// family on the Cube: an empty list, not null.
	for _, rf := range []string{"0a0201", "0a0207"} {
		if list := listOf(t, r, confirmBase+"/devices/"+rf+"/predecessors", "predecessors"); len(list) != 0 {
			t.Errorf("%s: candidates %v", rf, list)
		}
	}
	// What a link accepts is what is listed: each candidate links, the one the
	// device replaces already is no candidate any more.
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0205/life", `{"replaces": "`+farEnded.UUID+`"}`); code != 200 {
		t.Fatalf("a link to an ended life of the second Cube: %d %v", code, out)
	}
	if _, in := byUUID(listOf(t, r, confirmBase+"/devices/0a0205/predecessors", "predecessors"))[farEnded.UUID]; in {
		t.Errorf("the life the device replaces is offered again")
	}
}

// rowAt is the live life of rf on the Cube of rt.
func rowAt(t *testing.T, r *rig, rt *runtime, rf string) store.Device {
	t.Helper()
	d, ok, err := r.st.DeviceByRF(t.Context(), rt.storeID.Load(), rf)
	if err != nil || !ok {
		t.Fatalf("no live life at %s on %s: %v", rf, rt.cubeSerial(), err)
	}
	return d
}

// A re-pairing nobody has answered is no candidate; the life it follows,
// ended, is.
func TestDevicePredecessorsUnanswered(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	ended := lifeRow(t, r, "0a0206").UUID
	rePair(t, r, "0a0206")
	provisional := lifeOfDevice(t, r, "0a0206")["uuid"].(string)
	got := byUUID(listOf(t, r, confirmBase+"/devices/0a0205/predecessors", "predecessors"))
	if got[ended]["state"] != "ended" {
		t.Errorf("the ended life: %v", got[ended])
	}
	if _, in := got[provisional]; in {
		t.Errorf("an unanswered re-pairing is a candidate: %v", got[provisional])
	}
}

// restorable on the life view says whether a restore has a source: no for
// a device that replaces none, yes once it does.
func TestLifeRestorable(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), hiddenParked(0x0a0204), stored())
	if got := lifeOfDevice(t, r, "0a0205")["restorable"]; got != false {
		t.Fatalf("restorable before: %v", got)
	}
	pred := lifeRow(t, r, "0a0204")
	setHidden(t, r, 0x0a0204)
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0205/life", `{"replaces": "`+pred.UUID+`"}`); code != 200 {
		t.Fatalf("replaces: %d %v", code, out)
	} else if life, _ := out["life"].(map[string]any); life["restorable"] != true {
		t.Errorf("the answer's life: %v", life)
	}
	if got := lifeOfDevice(t, r, "0a0205")["restorable"]; got != true {
		t.Errorf("restorable after: %v", got)
	}
}

// A device replaces only a device of its own type family: a radiator
// thermostat no wall thermostat, a wall thermostat no radiator thermostat,
// by both routes, whatever the state of the predecessor.
func TestReplaceOtherType(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	wall := lifeRow(t, r, "0a0201")
	radiator := lifeRow(t, r, "0a0202")
	rt, wt := `{"device": "0a0205", "type": "radiator_thermostat", "predecessor_type": "wall_thermostat"}`,
		`{"device": "0a0201", "type": "wall_thermostat", "predecessor_type": "radiator_thermostat"}`
	checkRefusals(t, r.ts, []refusalCase{
		{method: "POST", path: confirmBase + "/devices/0a0205/life", body: `{"replaces": "` + wall.UUID + `"}`, status: 409, code: "replaces_other_type", params: rt},
		{method: "POST", path: confirmBase + "/devices/0a0201/life", body: `{"replaces": "` + radiator.UUID + `"}`, status: 409, code: "replaces_other_type", params: wt},
	})
	// The preview of the replacement's route says so too, and its run is refused.
	checkNothing(t, r.ts, replacePath("0a0205", wall.UUID, "room0"), "replaces_other_type", rt)
	checkNothing(t, r.ts, replacePath("0a0201", radiator.UUID, "room0"), "replaces_other_type", wt)
}

// The lives need read, the candidates structure.
func TestDeviceLivesCapability(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored(), editOptions(func(o *Options) { o.Token = "secret" }))
	for key, caps := range map[string][]string{"reader": {"read"}, "structurer": {"read", "structure"}} {
		if _, err := r.st.AddRole(t.Context(), store.Role{Key: key, Capabilities: caps}, 0); err != nil {
			t.Fatal(err)
		}
	}
	reader, structurer := userToken(t, r.st, "reader", "reader"), userToken(t, r.st, "structurer", "structurer")
	if code, text := callAPI(t, r.ts, "GET", confirmBase+"/devices/0a0205/lives", reader, ""); code != http.StatusOK {
		t.Errorf("lives for a reader: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "GET", confirmBase+"/devices/0a0205/predecessors", reader, ""); code != http.StatusForbidden || errorOf(text) != `capability "structure" required` {
		t.Errorf("predecessors for a reader: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "GET", confirmBase+"/devices/0a0205/predecessors", structurer, ""); code != http.StatusOK {
		t.Errorf("predecessors for a holder of structure: %d %s", code, text)
	}
}
