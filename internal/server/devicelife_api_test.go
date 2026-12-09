// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// rePair ends the store's life of the device at rf and syncs it back from
// the Cube's metadata, as a re-pairing after a factory reset does: the
// device's next life, provisional where its last life ended answered.
func rePair(t *testing.T, r *rig, rf string) {
	t.Helper()
	ctx := context.Background()
	id := r.rt.storeID.Load()
	md := r.rt.client.Snapshot().Metadata()
	in := slices.DeleteFunc(deviceInputs(md, nil), func(d store.DeviceInput) bool { return d.RFAddress == rf })
	r.rt.livesMu.Lock()
	_, err := r.st.SyncDevices(ctx, id, "KEQ0000100", in)
	r.rt.livesMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	r.s.syncDevices(ctx, r.rt)
}

// lifeOfDevice is the life GET …/devices/{rf} shows.
func lifeOfDevice(t *testing.T, r *rig, rf string) map[string]any {
	t.Helper()
	code, out := do(t, r.ts, "GET", confirmBase+"/devices/"+rf, "")
	if code != 200 {
		t.Fatalf("GET device %s: %d %v", rf, code, out)
	}
	life, _ := out["life"].(map[string]any)
	if life == nil {
		t.Fatalf("device %s has no life: %v", rf, out)
	}
	return life
}

// storedLog is every stored log row of the Cube, by id.
func storedLog(t *testing.T, r *rig) map[int64]store.Event {
	t.Helper()
	ctx := context.Background()
	if err := r.st.FlushEvents(ctx); err != nil {
		t.Fatal(err)
	}
	rows, err := r.st.Events(ctx, store.EventQuery{CubeID: r.rt.storeID.Load(), Limit: store.MaxEventsPage})
	if err != nil {
		t.Fatal(err)
	}
	out := map[int64]store.Event{}
	for _, e := range rows {
		out[e.ID] = e
	}
	return out
}

// A re-paired device runs on a provisional life its row calls revivable,
// with the ended life's name and end; a device event during it is
// written with the provisional life's row; a revival continues the
// ended life, writes device_revived, and leaves every row of the log as
// it was, that event's included; a second answer is refused.
func TestDeviceLifeRevive(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	ctx := context.Background()
	first := lifeOfDevice(t, r, "0a0204")
	if first["provisional"] != nil || first["revivable"] != nil || first["life"] != float64(0) {
		t.Fatalf("the first life: %v", first)
	}
	rePair(t, r, "0a0204")
	prov := lifeOfDevice(t, r, "0a0204")
	rev, _ := prov["revivable"].(map[string]any)
	if prov["provisional"] != true || prov["life"] != float64(1) || rev == nil ||
		rev["uuid"] != first["uuid"] || rev["life"] != float64(0) || rev["name"] != "Heizung Schlafen 1" || rev["ended_at"] == "" {
		t.Fatalf("the provisional life: %v", prov)
	}
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0204/life", `{"revive": 3}`); code != 409 || out["code"] != "device_life_not_revivable" {
		t.Fatalf("revive of another life: %d %v", code, out)
	}
	provRow, ok, err := r.st.DeviceByUUID(ctx, prov["uuid"].(string))
	if err != nil || !ok {
		t.Fatalf("the provisional row: %v %v", ok, err)
	}
	// A device event during the provisional life: its row names that
	// life and the device's room.
	seenBefore := storedLog(t, r)
	if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0204/setpoint", `{"mode": "manual", "temp": 19}`); code != 200 {
		t.Fatalf("setpoint: %d %v", code, out)
	}
	var during []int64
	testkit.Eventually(t, "a log row of the provisional life", func() bool {
		during = during[:0]
		for id, e := range storedLog(t, r) {
			if _, old := seenBefore[id]; !old && e.Device == "0a0204" && e.DeviceID == provRow.ID {
				during = append(during, id)
			}
		}
		return len(during) > 0
	})
	before := storedLog(t, r)
	for _, id := range during {
		if e := before[id]; e.RoomID == 0 || e.RoomID != provRow.RoomID {
			t.Fatalf("the row of the provisional life names room %d, want %d: %+v", e.RoomID, provRow.RoomID, e)
		}
	}
	code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0204/life", `{"revive": 0}`)
	if code != 200 {
		t.Fatalf("revive: %d %v", code, out)
	}
	life, _ := out["life"].(map[string]any)
	if life["uuid"] != first["uuid"] || life["provisional"] != nil || life["revivable"] != nil {
		t.Fatalf("the revived life: %v", out)
	}
	if got := lifeOfDevice(t, r, "0a0204"); got["uuid"] != first["uuid"] {
		t.Fatalf("GET after the revival: %v", got)
	}
	after := storedLog(t, r)
	for id, was := range before {
		if now, ok := after[id]; !ok || !reflect.DeepEqual(now, was) {
			t.Errorf("log row %d changed: %+v, was %+v", id, now, was)
		}
	}
	for _, id := range during {
		if after[id].DeviceID != provRow.ID {
			t.Errorf("log row %d of the provisional life names life %d after the revival", id, after[id].DeviceID)
		}
	}
	revived := false
	for id, e := range after {
		if _, old := before[id]; !old && e.Kind == "device_revived" && e.Device == "0a0204" {
			revived = true
		}
	}
	if !revived {
		t.Error("no device_revived row")
	}
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0204/life", `{"revive": 0}`); code != 409 || out["code"] != "device_life_answered" {
		t.Fatalf("a second answer: %d %v", code, out)
	}
}

// {"new": true} keeps the provisional life as a new one; a body that is
// none of the three, has more after it, names a life beyond the uuid's
// bits or a predecessor that is no uuid is refused.
func TestDeviceLifeNew(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	for _, body := range []string{`{}`, `{"new": false}`, `{"new": true, "revive": 0}`, `{"other": 1}`,
		`{"new": true}{"new": true}`, `{"new": true} 1`, `{"revive": 16384}`, `{"revive": -1}`,
		`{"replaces": "not-a-uuid"}`, `{"replaces": ""}`, `{"replaces": "00000000-0000-8000-8000-00000000000g"}`} {
		if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0204/life", body); code != 400 {
			t.Errorf("%s: %d %v", body, code, out)
		}
	}
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0204/life", `{"new": true}`); code != 409 || out["code"] != "device_life_answered" {
		t.Fatalf("new for an answered life: %d %v", code, out)
	}
	rePair(t, r, "0a0204")
	code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0204/life", `{"new": true}`)
	life, _ := out["life"].(map[string]any)
	if code != 200 || life["life"] != float64(1) || life["provisional"] != nil || life["revivable"] != nil {
		t.Fatalf("new: %d %v", code, out)
	}
	// R15: a "new" answer writes no device_replaces line.
	if rows := linesOf(t, r, "device_replaces"); len(rows) != 0 {
		t.Fatalf("device_replaces after new: %+v", rows)
	}
}

// replaces links a hidden predecessor, ends its life and offers its name
// and room, none applied; it refuses an unknown uuid, the device itself,
// a life of its own key, a loop and a predecessor another device
// replaces already. The hidden device shown again is back with a new
// life, which may not replace its own successor.
func TestDeviceLifeReplaces(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	u4 := lifeOfDevice(t, r, "0a0204")["uuid"].(string)
	u5 := lifeOfDevice(t, r, "0a0205")["uuid"].(string)
	path := func(rf string) string { return confirmBase + "/devices/" + rf + "/life" }
	checkRefusals(t, r.ts, []refusalCase{
		{method: "POST", path: path("0a0205"), body: `{"replaces": "00000000-0000-8000-8000-000000000000"}`, status: 404,
			code: "replaces_unknown", params: `{"uuid": "00000000-0000-8000-8000-000000000000"}`},
		{method: "POST", path: path("0a0205"), body: `{"replaces": "` + u5 + `"}`, status: 409, code: "replaces_self", params: `{"device": "0a0205"}`},
	})
	setHidden(t, r, 0x0a0204)
	code, out := do(t, r.ts, "POST", path("0a0205"), `{"replaces": "`+u4+`"}`)
	if code != 200 {
		t.Fatalf("replaces: %d %v", code, out)
	}
	offer, _ := out["offer"].(map[string]any)
	room, _ := offer["room"].(map[string]any)
	if applied, _ := offer["applied"].([]any); offer["uuid"] != u4 || offer["name"] != "Heizung Schlafen 1" || room["cube"] != "KEQ0000100" ||
		room["room_id"] != float64(2) || room["room_uid"] == "" || applied == nil || len(applied) != 0 {
		t.Fatalf("the offer: %v", out)
	}
	if life, _ := out["life"].(map[string]any); life["replaces"] != u4 {
		t.Fatalf("the life: %v", out)
	}
	// 0a0206 cannot take 0a0204, which 0a0205 replaces.
	checkRefusals(t, r.ts, []refusalCase{
		{method: "POST", path: path("0a0206"), body: `{"replaces": "` + u4 + `"}`, status: 409, code: "replaces_taken", params: `{"uuid": "` + u4 + `"}`},
	})
	// 0a0204 shown again is back with a new life; it cannot replace
	// 0a0205, whose predecessor it was.
	setHidden(t, r)
	if back := lifeOfDevice(t, r, "0a0204"); back["uuid"] == u4 || back["provisional"] != nil || back["revivable"] != nil {
		t.Fatalf("the device back: %v", back)
	}
	checkRefusals(t, r.ts, []refusalCase{
		{method: "POST", path: path("0a0204"), body: `{"replaces": "` + u5 + `"}`, status: 409, code: "replaces_loop", params: `{"device": "0a0204", "uuid": "` + u5 + `"}`},
	})
	// A life of its own key: 0a0206 re-paired and answered new, then
	// naming its life 0.
	u6 := lifeOfDevice(t, r, "0a0206")["uuid"].(string)
	rePair(t, r, "0a0206")
	if code, out := do(t, r.ts, "POST", path("0a0206"), `{"new": true}`); code != 200 {
		t.Fatalf("new: %d %v", code, out)
	}
	checkRefusals(t, r.ts, []refusalCase{
		{method: "POST", path: path("0a0206"), body: `{"replaces": "` + u6 + `"}`, status: 409, code: "replaces_same_device", params: `{"device": "0a0206"}`},
	})
}

// replaces needs structure, revive and new need pair, whatever the
// body's spelling: an empty predecessor, null, a key in another case,
// a key twice, and two answers at once; the restore needs configure,
// its preview and its run alike.
func TestDeviceLifeCapabilities(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored(), editOptions(func(o *Options) { o.Token = "secret" }))
	st := r.st
	for key, caps := range map[string][]string{"pairer": {"read", "pair"}, "builder": {"read", "structure"}, "configurer": {"read", "configure"}} {
		if _, err := st.AddRole(t.Context(), store.Role{Key: key, Capabilities: caps}, 0); err != nil {
			t.Fatal(err)
		}
	}
	pairer := userToken(t, st, "pairer", "pairer")
	builder := userToken(t, st, "builder", "builder")
	configurer := userToken(t, st, "configurer", "configurer")
	const uuid = "00000000-0000-8000-8000-000000000000"
	path := confirmBase + "/devices/0a0204/life"
	for _, c := range []struct {
		token, who, body string
		status           int
		err              string
	}{
		{pairer, "pairer", `{"replaces": "` + uuid + `"}`, http.StatusForbidden, `capability "structure" required`},
		{pairer, "pairer", `{"replaces": ""}`, http.StatusForbidden, `capability "structure" required`},
		{pairer, "pairer", `{"replaces": null}`, http.StatusBadRequest, ""},
		{pairer, "pairer", `{"new": true, "Replaces": "` + uuid + `"}`, http.StatusBadRequest, ""},
		{pairer, "pairer", `{"REPLACES": "` + uuid + `"}`, http.StatusForbidden, `capability "structure" required`},
		{pairer, "pairer", `{"revive": 0, "replaces": "` + uuid + `"}`, http.StatusBadRequest, ""},
		{pairer, "pairer", `{"replaces": "` + uuid + `", "replaces": "` + uuid + `"}`, http.StatusForbidden, `capability "structure" required`},
		{builder, "builder", `{"new": true}`, http.StatusForbidden, `capability "pair" required`},
		{builder, "builder", `{"revive": 0}`, http.StatusForbidden, `capability "pair" required`},
		{builder, "builder", `{"replaces": "` + uuid + `", "replaces": null, "new": true}`, http.StatusForbidden, `capability "pair" required`},
		{configurer, "configurer", `{"new": true}`, http.StatusForbidden, `capability "pair" required`},
	} {
		code, text := callAPI(t, r.ts, "POST", path, c.token, c.body)
		if code != c.status || c.err != "" && errorOf(text) != c.err {
			t.Errorf("%s %s: %d %s, want %d %q", c.who, c.body, code, text, c.status, c.err)
		}
	}
	if code, text := callAPI(t, r.ts, "POST", path, builder, `{"replaces": "`+uuid+`"}`); code != http.StatusNotFound {
		t.Errorf("builder replaces: %d %s", code, text)
	}
	// A key twice, the last null: the body is new, which pair allows,
	// and no predecessor is linked.
	ctx := context.Background()
	rePair(t, r, "0a0204")
	d5, ok, err := st.DeviceByRF(ctx, r.rt.storeID.Load(), "0a0205")
	if err != nil || !ok {
		t.Fatalf("0a0205's life: %v %v", ok, err)
	}
	code, text := callAPI(t, r.ts, "POST", path, pairer, `{"replaces": "`+d5.UUID+`", "replaces": null, "new": true}`)
	if code != http.StatusOK {
		t.Fatalf("pairer, replaces then null, new: %d %s", code, text)
	}
	if d4, ok, err := st.DeviceByRF(ctx, r.rt.storeID.Load(), "0a0204"); err != nil || !ok || d4.ReplacesID != 0 || d4.Provisional {
		t.Fatalf("the life after new: %+v %v %v", d4, ok, err)
	}
	// The restore: configure alone previews and reaches the run, which
	// wants a plan; without configure, neither.
	restore := confirmBase + "/devices/0a0204/life/restore"
	for _, c := range []struct {
		token, who, method string
		status             int
		err                string
	}{
		{configurer, "configurer", "GET", http.StatusOK, ""},
		{configurer, "configurer", "POST", http.StatusBadRequest, ""},
		{pairer, "pairer", "GET", http.StatusForbidden, `capability "configure" required`},
		{pairer, "pairer", "POST", http.StatusForbidden, `capability "configure" required`},
		{builder, "builder", "GET", http.StatusForbidden, `capability "configure" required`},
		{builder, "builder", "POST", http.StatusForbidden, `capability "configure" required`},
	} {
		code, text := callAPI(t, r.ts, c.method, restore, c.token, "")
		if code != c.status || c.err != "" && errorOf(text) != c.err {
			t.Errorf("%s %s restore: %d %s, want %d %q", c.who, c.method, code, text, c.status, c.err)
		}
	}
}

// A move keeps the device's life by default and with "keep"; "new" ends
// it in the room it left and starts the next one in the new room.
func TestDeviceMoveLife(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	ctx := context.Background()
	id := r.rt.storeID.Load()
	put := func(body string) (int, map[string]any) {
		return do(t, r.ts, "PUT", confirmBase+"/devices/0a0204", body)
	}
	for _, body := range []string{`{"name": "X", "life": "new"}`, `{"room_id": 1, "life": "other"}`, `{"room_id": 0, "life": "new"}`, `{"room_id": 256, "life": "new"}`} {
		if code, out := put(body); code != 400 {
			t.Errorf("%s: %d %v", body, code, out)
		}
	}
	if code, out := put(`{"room_id": 2, "life": "new"}`); code != 409 || out["code"] != "device_life_new_needs_move" {
		t.Fatalf("new without a move: %d %v", code, out)
	}
	first := lifeOfDevice(t, r, "0a0204")["uuid"]
	if code, out := put(`{"room_id": 1, "life": "keep", "copy": false}`); code != 200 || out["life"] != nil {
		t.Fatalf("keep: %d %v", code, out)
	}
	if got := lifeOfDevice(t, r, "0a0204")["uuid"]; got != first {
		t.Fatalf("keep changed the life: %v, was %v", got, first)
	}
	rooms, err := r.st.Rooms(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	rowOf := map[uint8]int64{}
	for _, rm := range rooms {
		rowOf[rm.RoomID] = rm.ID
	}
	code, out := put(`{"room_id": 2, "life": "new", "copy": false}`)
	if code != 200 || out["life"] == nil || out["life"] == first {
		t.Fatalf("new: %d %v", code, out)
	}
	if got := lifeOfDevice(t, r, "0a0204"); got["uuid"] != out["life"] || got["life"] != float64(1) {
		t.Fatalf("the new life: %v", got)
	}
	old, ok, err := r.st.DeviceByUUID(ctx, first.(string))
	if err != nil || !ok || old.EndedAt == "" || old.RoomID != rowOf[1] {
		t.Fatalf("the old life: %+v %v %v", old, ok, err)
	}
	testkit.Eventually(t, "the new life in room 2", func() bool {
		d, ok, err := r.st.DeviceByRF(ctx, id, "0a0204")
		return err == nil && ok && d.UUID == out["life"] && d.RoomID == rowOf[2]
	})
}

// A move answered "new" of a re-pairing nobody has answered is refused
// before anything is sent, and the provisional life stays as it was,
// its revivable life the answered one (B10).
func TestDeviceMoveLifeUnanswered(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	first := lifeOfDevice(t, r, "0a0204")
	rePair(t, r, "0a0204")
	prov := lifeOfDevice(t, r, "0a0204")
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	checkRefusals(t, r.ts, []refusalCase{
		{method: "PUT", path: confirmBase + "/devices/0a0204", body: `{"room_id": 1, "life": "new", "copy": false}`, status: 409,
			code: "device_life_unanswered", params: `{"device": "0a0204"}`},
	})
	sameLines(t, received, sent, nil)
	got := lifeOfDevice(t, r, "0a0204")
	rev, _ := got["revivable"].(map[string]any)
	if got["uuid"] != prov["uuid"] || got["provisional"] != true || rev == nil || rev["uuid"] != first["uuid"] {
		t.Fatalf("the life after the refusal: %v", got)
	}
}

// A move answered "new" whose life ends meanwhile, by another request,
// goes through and answers 200 with life_error in place of life.
func TestDeviceMoveLifeNotStarted(t *testing.T) {
	t.Parallel()
	var armed atomic.Bool
	var end func() error
	ended := make(chan error, 1)
	r := startServer(t, rooms(), stored(), withFake(func(fc *fakecube.Server) {
		fc.OnReceive(func(m cube.Message) {
			if m.Type == 's' && armed.CompareAndSwap(true, false) {
				ended <- end()
			}
		})
	}))
	ctx := context.Background()
	id := r.rt.storeID.Load()
	rooms, err := r.st.Rooms(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	rowOf := map[uint8]int64{}
	for _, rm := range rooms {
		rowOf[rm.RoomID] = rm.ID
	}
	d, ok, err := r.st.DeviceByRF(ctx, id, "0a0204")
	if err != nil || !ok {
		t.Fatalf("the device's life: %v %v", ok, err)
	}
	// The other request: the life ends at the move's first radiogram.
	end = func() error {
		_, err := r.st.NewLifeOnMove(ctx, d.ID, rowOf[2], rowOf[1])
		return err
	}
	armed.Store(true)
	code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0204", `{"room_id": 1, "life": "new", "copy": false}`)
	select {
	case err := <-ended:
		if err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatal("the move sent no radiogram")
	}
	le, _ := out["life_error"].(map[string]any)
	params, _ := le["params"].(map[string]any)
	if code != 200 || out["life"] != nil || le["code"] != "device_life_not_started" || params["device"] != "0a0204" ||
		params["reason"] != "ended" || !strings.HasPrefix(le["error"].(string), "device 0a0204 moved, but its new life was not started") {
		t.Fatalf("the move: %d %v", code, out)
	}
}

// The restore of a replacing device's settings shows its lines and cost
// first and then sends exactly those: the predecessor's temperatures
// with its offset, after a wakeup of the room, then a re-read; a device
// with no predecessor, and a revived one without a stored backup, have
// nothing to restore.
func TestDeviceLifeRestore(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	ctx := context.Background()
	if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0204/config", `{"comfort_temp": 23.5, "temp_offset": 1.5}`); code != 200 {
		t.Fatalf("config: %d %v", code, out)
	}
	testkit.Eventually(t, "the predecessor's new settings", func() bool {
		c := r.rt.client.Snapshot().Config(0x0a0204)
		return c != nil && c.Thermostat != nil && c.Thermostat.ComfortTemp == 23.5 && c.Thermostat.TempOffset == 1.5
	})
	restore := confirmBase + "/devices/0a0205/life/restore"
	checkNothing(t, r.ts, restore, "life_restore_no_source", `{"device": "0a0205"}`)
	u4 := lifeOfDevice(t, r, "0a0204")["uuid"].(string)
	// The predecessor hidden, replaced without a question; its settings
	// are still its C line's.
	setHidden(t, r, 0x0a0204)
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0205/life", `{"replaces": "`+u4+`"}`); code != 200 {
		t.Fatalf("replaces: %d %v", code, out)
	}
	pred := r.rt.client.Snapshot().Config(0x0a0204).Thermostat
	temps, err := cube.CmdSetTemperatures(cube.Target{RFAddress: 0x0a0205, RoomID: 2}, cube.TemperatureSettings{Comfort: pred.ComfortTemp, Eco: pred.EcoTemp,
		Max: pred.MaxSetpoint, Min: pred.MinSetpoint, Offset: pred.TempOffset, WindowOpen: pred.WindowOpenTemp, WindowOpenMinutes: pred.WindowOpenMins})
	if err != nil {
		t.Fatal(err)
	}
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	p, code, out := runRepairOf(t, r.ts, restore, "")
	if p.Action != "life_restore" || p.Radiograms != 1 || p.DutyCostPct == 0 || p.Details["source"] != "cube" || p.Details["uuid"] != u4 || p.Details["revived"] != false {
		t.Fatalf("preview %+v", p)
	}
	if want := []string{"z:1e,G,02", temps.String()}; !slices.Equal(p.Steps[0].Lines, want[1:]) {
		t.Fatalf("the preview's lines %v, want %v", p.Steps[0].Lines, want[1:])
	}
	if code != 200 || out["ok"] != true {
		t.Fatalf("run: %d %v", code, out)
	}
	sameLines(t, received, sent, []string{"z:1e,G,02", temps.String(), "c:0a0205"})
	testkit.Eventually(t, "the restored settings", func() bool {
		c := r.rt.client.Snapshot().Config(0x0a0205)
		return c != nil && c.Thermostat != nil && c.Thermostat.ComfortTemp == 23.5 && c.Thermostat.TempOffset == 1.5
	})
	checkNothing(t, r.ts, restore, "life_restore_same", `{"device": "0a0205"}`)
	// A revived device whose Cube keeps no backup has nothing to restore
	// (the automatic backup waits for its first minute).
	if bs, err := r.st.Backups(ctx, r.rt.storeID.Load()); err != nil || len(bs) != 0 {
		t.Fatalf("backups before the test took one: %v %v", bs, err)
	}
	u6 := lifeOfDevice(t, r, "0a0206")["uuid"].(string)
	rePair(t, r, "0a0206")
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0206/life", `{"revive": 0}`); code != 200 {
		t.Fatalf("revive: %d %v", code, out)
	}
	checkNothing(t, r.ts, confirmBase+"/devices/0a0206/life/restore", "life_restore_no_settings", `{"uuid": "`+u6+`"}`)
}

// A run of the restore with a plan from before the predecessor's
// settings changed is refused with repair_changed and sends nothing; a
// run without a plan is refused with 400.
func TestDeviceLifeRestoreStale(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	setComfort := func(temp string) {
		t.Helper()
		if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0204/config", `{"comfort_temp": `+temp+`}`); code != 200 {
			t.Fatalf("config: %d %v", code, out)
		}
	}
	setComfort("23.5")
	testkit.Eventually(t, "the predecessor's settings", func() bool {
		c := r.rt.client.Snapshot().Config(0x0a0204)
		return c != nil && c.Thermostat != nil && c.Thermostat.ComfortTemp == 23.5
	})
	u4 := lifeOfDevice(t, r, "0a0204")["uuid"].(string)
	setHidden(t, r, 0x0a0204)
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0205/life", `{"replaces": "`+u4+`"}`); code != 200 {
		t.Fatalf("replaces: %d %v", code, out)
	}
	restore := confirmBase + "/devices/0a0205/life/restore"
	code, p, body := previewOf(t, r.ts, restore)
	if code != 200 || p.Plan == "" || p.Radiograms != 1 {
		t.Fatalf("preview: %d %s", code, body)
	}
	setHidden(t, r) // shown again, so that its settings may change
	setComfort("24")
	testkit.Eventually(t, "the predecessor's changed settings", func() bool {
		c := r.rt.client.Snapshot().Config(0x0a0204)
		return c != nil && c.Thermostat != nil && c.Thermostat.ComfortTemp == 24
	})
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	status, body := sendWith(t, r.ts, "POST", restore+"?plan="+p.Plan, "", nil)
	if got := refusalIn(t, body); status != http.StatusConflict || got.Code != "repair_changed" {
		t.Fatalf("a stale plan: %d %s", status, body)
	}
	if status, body := sendWith(t, r.ts, "POST", restore, "", nil); status != http.StatusBadRequest {
		t.Fatalf("no plan: %d %s", status, body)
	}
	// Nothing was sent, by either run.
	time.Sleep(testkit.Scale(100 * time.Millisecond))
	sameLines(t, received, sent, nil)
}

// A device the Cube has sent no C line for is never answered
// life_restore_same: its restore finds no device to compare (404).
func TestDeviceLifeRestoreNoCLine(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored(), changeGreeting(func(g []cube.Message) []cube.Message {
		return slices.DeleteFunc(slices.Clone(g), func(m cube.Message) bool { return m.Type == 'C' && strings.HasPrefix(m.Data, "0a0205,") })
	}))
	status, p, body := previewOf(t, r.ts, confirmBase+"/devices/0a0205/life/restore")
	if got := refusalIn(t, body); status != http.StatusNotFound || got.Code != "device_unknown" || p.Code == "life_restore_same" {
		t.Fatalf("the restore of a device without its C line: %d %s", status, body)
	}
}

// The restore never claims a device has its predecessor's settings
// where the restore planner could not compare them: its note of the
// device, a C line not read, makes the empty plan life_restore_unread;
// the planner's notes of other devices are not the restore's.
func TestDeviceLifeRestoreUnread(t *testing.T) {
	t.Parallel()
	g, err := fakecube.RoomsFixture()
	if err != nil {
		t.Fatal(err)
	}
	const rf = cube.RFAddress(0x0a0205)
	full, err := cubelan.SnapshotOf(g, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	want := *full.Config(rf)
	without := slices.DeleteFunc(slices.Clone(g), func(m cube.Message) bool { return m.Type == 'C' && strings.HasPrefix(m.Data, rf.String()+",") })
	snap, err := cubelan.SnapshotOf(without, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	md := snap.Metadata()
	f := &backup.File{Rooms: md.Rooms, Devices: []backup.Device{{RFAddress: rf, Type: want.Type, Serial: want.Serial, RoomID: want.RoomID, Thermostat: want.Thermostat}}}
	plan, err := backup.NewPlan(f, backup.Current{Snapshot: snap}, backup.PlanOptions{SkipNames: true, SkipClock: true})
	if err != nil {
		t.Fatal(err)
	}
	notes := deviceNotes(plan.Notes, rf)
	if !plan.Empty() || len(notes) == 0 {
		t.Fatalf("the plan without the C line: %+v", plan)
	}
	if code, _ := codeOf(restoreNothing(notes, rf)); code != "life_restore_unread" {
		t.Fatalf("an empty plan with a note of the device: %s", code)
	}
	if code, _ := codeOf(restoreNothing(deviceNotes([]string{"device 0a0206 \"x\": no configuration (C line) received yet; settings not compared"}, rf), rf)); code != "life_restore_same" {
		t.Fatalf("an empty plan with a note of another device: %s", code)
	}
	// S5: another note of the device is no unread C line.
	if code, _ := codeOf(restoreNothing([]string{"device 0a0205 \"x\": no live state from the cube yet; mode and setpoint not compared"}, rf)); code != "life_restore_same" {
		t.Fatalf("an empty plan with another note of the device: %s", code)
	}
}

// A revived device gets its settings from the newest stored backup from
// before its re-pairing: the settings it had then, not those it took
// since.
func TestDeviceLifeRestoreFromBackup(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	if code, out := do(t, r.ts, "POST", confirmBase+"/backups", ""); code != 201 {
		t.Fatalf("backup: %d %v", code, out)
	}
	was := *r.rt.client.Snapshot().Config(0x0a0203).Thermostat
	if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0203/config", `{"comfort_temp": 25}`); code != 200 {
		t.Fatalf("config: %d %v", code, out)
	}
	testkit.Eventually(t, "the device's new settings", func() bool {
		c := r.rt.client.Snapshot().Config(0x0a0203)
		return c != nil && c.Thermostat != nil && c.Thermostat.ComfortTemp == 25
	})
	rePair(t, r, "0a0203")
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0203/life", `{"revive": 0}`); code != 200 {
		t.Fatalf("revive: %d %v", code, out)
	}
	temps, err := cube.CmdSetTemperatures(cube.Target{RFAddress: 0x0a0203, RoomID: 1}, cube.TemperatureSettings{Comfort: was.ComfortTemp, Eco: was.EcoTemp,
		Max: was.MaxSetpoint, Min: was.MinSetpoint, Offset: was.TempOffset, WindowOpen: was.WindowOpenTemp, WindowOpenMinutes: was.WindowOpenMins})
	if err != nil {
		t.Fatal(err)
	}
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	p, code, out := runRepairOf(t, r.ts, confirmBase+"/devices/0a0203/life/restore", "")
	if p.Details["source"] != "backup" || p.Details["revived"] != true || p.Details["backup_id"] == nil || p.Radiograms != 1 {
		t.Fatalf("preview %+v", p)
	}
	if code != 200 || out["ok"] != true {
		t.Fatalf("run: %d %v", code, out)
	}
	sameLines(t, received, sent, []string{"z:1e,G,01", temps.String(), "c:0a0203"})
}
