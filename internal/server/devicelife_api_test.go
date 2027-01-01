// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strconv"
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
	"go.metaworx.ch/massimo/internal/testkit/storekit"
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
	// The log is not rewritten, but a read follows merged_into, one step (AP
	// Apartments v1.5, Block 12, R4): a row of the provisional life names the
	// continued life, and the table still holds the provisional life's id.
	firstRow, ok, err := r.st.DeviceByUUID(ctx, first["uuid"].(string))
	if err != nil || !ok {
		t.Fatalf("the continued life: %v %v", ok, err)
	}
	for id, was := range before {
		now, ok := after[id]
		if !ok {
			t.Errorf("log row %d is gone", id)
			continue
		}
		if slices.Contains(during, id) {
			if now.DeviceID != firstRow.ID {
				t.Errorf("log row %d of the provisional life names life %d after the revival, want the continued %d", id, now.DeviceID, firstRow.ID)
			}
			now.DeviceID = was.DeviceID
		}
		if !reflect.DeepEqual(now, was) {
			t.Errorf("log row %d changed: %+v, was %+v", id, now, was)
		}
	}
	for _, id := range during {
		var onDisk int64
		if err := storekit.Raw(t, r.st).QueryRowContext(ctx, `SELECT device_id FROM log WHERE id = ?`, id).Scan(&onDisk); err != nil || onDisk != provRow.ID {
			t.Errorf("log row %d on disk names life %d (%v), want the provisional %d: the log is not rewritten", id, onDisk, err, provRow.ID)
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
	r := startServer(t, rooms(), hiddenParked(0x0a0204), stored())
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
	if applied, _ := offer["applied"].([]any); offer["uuid"] != u4 || offer["name"] != "Heizung Schlafen 1" || offer["room"] != nil || applied == nil || len(applied) != 0 {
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

// replaces needs structure, revive and new for a re-pairing need pair, whatever the
// body's spelling; new of an answered life is refused as answered for a
// caller with pair or structure, 403 for one with neither: an empty predecessor, null, a key in another case,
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
		{builder, "builder", `{"new": true}`, http.StatusConflict, ""}, // an answered life, nothing remembered: structure alone gets the answer too (S2, D49-A)
		{builder, "builder", `{"revive": 0}`, http.StatusForbidden, `capability "pair" required`},
		{builder, "builder", `{"replaces": "` + uuid + `", "replaces": null, "new": true}`, http.StatusConflict, ""},
		{configurer, "configurer", `{"new": true}`, http.StatusForbidden, `capability "pair" required`},
		{pairer, "pairer", `{"new": true}`, http.StatusConflict, ""}, // an answered life, no failed move remembered: answered (S2, D49-A; structure only where one is)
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

// moveRig is the rig of the S2 tests (AP Apartments v1.4, Block 3,
// D49-A): the rooms fixture, 0a0204 moved from room 2 into room 1 with its
// life kept, then into room 3 answered "new" while the store refuses the
// insert of its new life.
type moveRig struct {
	r     *rig
	rowOf map[uint8]int64 // the rooms' rows by number
	path  string          // the route of the device's life
	// the owner's token, and a role's of pair alone and of structure alone
	owner, pairer, builder string
}

// refuseNewLife makes the store refuse exactly the insert of a device
// life after the first, which NewLifeOnMove writes, until the returned
// function lets it through again. storekit.Raw writes what the store
// never writes: a trigger.
func refuseNewLife(t *testing.T, st *store.Store) (allow func()) {
	t.Helper()
	db := storekit.Raw(t, st)
	if _, err := db.Exec(`CREATE TRIGGER no_new_life BEFORE INSERT ON devices WHEN NEW.life > 0 BEGIN SELECT RAISE(ABORT, 'refused in this test'); END`); err != nil {
		t.Fatal(err)
	}
	return func() {
		if _, err := db.Exec(`DROP TRIGGER no_new_life`); err != nil {
			t.Fatal(err)
		}
	}
}

// holdRoomRows makes the store refuse the sync's change of a live life's
// room: its row keeps the room it had while the Cube lists the device in
// another (the end of a life, which the retry writes, is not refused).
func holdRoomRows(t *testing.T, st *store.Store) {
	t.Helper()
	if _, err := storekit.Raw(t, st).Exec(`CREATE TRIGGER lagging_room BEFORE UPDATE OF room_id ON devices WHEN NEW.ended_at IS NULL BEGIN SELECT RAISE(ABORT, 'refused in this test'); END`); err != nil {
		t.Fatal(err)
	}
}

// listRoomOfRF is the room the Cube lists the device rf in, 0 for none.
func listRoomOfRF(r *rig, rf string) uint8 {
	md := r.rt.client.Snapshot().Metadata()
	if md == nil {
		return 0
	}
	for _, d := range md.Devices {
		if d.RFAddress.String() == rf {
			return d.RoomID
		}
	}
	return 0
}

// movesLeft is how many failed moves the runtime remembers.
func movesLeft(r *rig) int {
	r.rt.livesMu.Lock()
	defer r.rt.livesMu.Unlock()
	return len(r.rt.failedMoves)
}

// startFailedMove starts the rig. With lag the store also refuses the
// sync's change of the life's room, so that its row stays in room 1 while
// the Cube lists the device in room 3 (the same store failure that
// refused the new life).
func startFailedMove(t *testing.T, lag bool) *moveRig {
	t.Helper()
	return startFailedMoveFrom(t, lag, false)
}

// startFailedMoveFrom is startFailedMove; with stale the store also refuses
// the sync's change of the life's room before the move into room 1, so that
// its row says room 2 while the Cube has the device in room 1 when the
// failed move leaves it.
func startFailedMoveFrom(t *testing.T, lag, stale bool) *moveRig {
	t.Helper()
	r := startServer(t, rooms(), stored(), editOptions(func(o *Options) { o.Token = "secret" }))
	ctx := context.Background()
	id := r.rt.storeID.Load()
	rows, err := r.st.Rooms(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	f := &moveRig{r: r, rowOf: map[uint8]int64{}, path: confirmBase + "/devices/0a0204/life", owner: "secret"}
	for _, rm := range rows {
		f.rowOf[rm.RoomID] = rm.ID
	}
	for key, caps := range map[string][]string{"pairer": {"read", "pair"}, "builder": {"read", "structure"}} {
		if _, err := r.st.AddRole(ctx, store.Role{Key: key, Capabilities: caps}, 0); err != nil {
			t.Fatal(err)
		}
	}
	f.pairer, f.builder = userToken(t, r.st, "pairer", "pairer"), userToken(t, r.st, "builder", "builder")
	in := func(room uint8) {
		testkit.Eventually(t, "the life in the room", func() bool {
			d, ok, err := r.st.DeviceByRF(ctx, id, "0a0204")
			return err == nil && ok && d.RoomID == f.rowOf[room]
		})
	}
	in(2)
	if stale {
		holdRoomRows(t, r.st)
	}
	if code, text := callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0204", f.owner, `{"room_id": 1, "life": "keep", "copy": false}`); code != 200 {
		t.Fatalf("move: %d %s", code, text)
	}
	if stale {
		testkit.Eventually(t, "the Cube lists the device in room 1", func() bool { return listRoomOfRF(r, "0a0204") == 1 })
	} else {
		in(1)
	}
	allow := refuseNewLife(t, r.st)
	if lag && !stale {
		holdRoomRows(t, r.st)
	}
	code, text := callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0204", f.owner, `{"room_id": 3, "life": "new", "copy": false}`)
	allow()
	var out struct {
		LifeError struct {
			Code   string         `json:"code"`
			Params map[string]any `json:"params"`
		} `json:"life_error"`
	}
	if err := json.Unmarshal([]byte(text), &out); err != nil || code != 200 || out.LifeError.Code != "device_life_not_started" || out.LifeError.Params["reason"] != "store" {
		t.Fatalf("the move: %d %s", code, text)
	}
	if lag || stale {
		testkit.Eventually(t, "the Cube lists the device in room 3", func() bool { return listRoomOfRF(r, "0a0204") == 3 })
		if d := lifeRow(t, r, "0a0204"); d.RoomID != f.rowOf[1] && !stale || d.RoomID != f.rowOf[2] && stale {
			t.Fatalf("the row should lag in room 1: %+v", d)
		}
	} else {
		in(3)
	}
	if movesLeft(r) != 1 {
		t.Fatalf("the failed move is not remembered: %d", movesLeft(r))
	}
	return f
}

// answered checks that a retry is refused as answered, by each token (every role's where none is given).
func (f *moveRig) answered(t *testing.T, what string, tokens ...string) {
	t.Helper()
	if len(tokens) == 0 {
		tokens = []string{f.owner, f.pairer, f.builder}
	}
	for _, tok := range tokens {
		if code, text := callAPI(t, f.r.ts, "POST", f.path, tok, `{"new": true}`); code != 409 || !strings.Contains(text, `"device_life_answered"`) {
			t.Errorf("%s: %d %s", what, code, text)
		}
	}
}

// S2, D49-A: a move answered "new" that went through and did not start its
// new life for the reason store is remembered by the server, in memory, for
// that life: POST …/life {"new": true} then needs structure, which a role
// with structure alone holds, ends the life in the room the move left (B,
// not the room it began in), and starts the next in the room the move put
// it into (C). A second answer is refused as answered, and a caller with
// pair alone is refused structure only where a move is remembered.
func TestDeviceLifeNewAfterMove(t *testing.T) {
	t.Parallel()
	f := startFailedMove(t, false)
	r, ctx := f.r, context.Background()
	id := r.rt.storeID.Load()
	first := lifeRow(t, r, "0a0204").UUID
	if code, text := callAPI(t, r.ts, "POST", f.path, f.pairer, `{"new": true}`); code != http.StatusForbidden || errorOf(text) != `capability "structure" required` {
		t.Fatalf("a caller with pair alone, a move remembered: %d %s", code, text)
	}
	code, text := callAPI(t, r.ts, "POST", f.path, f.builder, `{"new": true}`)
	var out struct {
		Life struct {
			UUID        string `json:"uuid"`
			Life        int    `json:"life"`
			Provisional bool   `json:"provisional"`
		} `json:"life"`
	}
	if err := json.Unmarshal([]byte(text), &out); err != nil || code != 200 || out.Life.Life != 1 || out.Life.UUID == first || out.Life.Provisional {
		t.Fatalf("new after a move, structure alone: %d %s", code, text)
	}
	old, ok, err := r.st.DeviceByUUID(ctx, first)
	if err != nil || !ok || old.EndedAt == "" || old.RoomID != f.rowOf[1] {
		t.Fatalf("the old life ends in room 1, where the move left it: %+v %v %v", old, ok, err)
	}
	cur, ok, err := r.st.DeviceByRF(ctx, id, "0a0204")
	if err != nil || !ok || cur.UUID != out.Life.UUID || cur.RoomID != f.rowOf[3] || cur.Provisional {
		t.Fatalf("the new life in room 3: %+v %v %v", cur, ok, err)
	}
	// forgotten on success: a second answer, whatever the caller holds
	f.answered(t, "a second new")
	if movesLeft(r) != 0 {
		t.Errorf("the move is still remembered")
	}
}

// The store's row of the life lags where the same store failure stopped
// the sync (its room_id is still room 1): the retry judges by the Cube's
// list, which has the device in room 3, and goes through.
func TestDeviceLifeNewAfterMoveWhileTheRowLags(t *testing.T) {
	t.Parallel()
	f := startFailedMove(t, true)
	r, ctx := f.r, context.Background()
	first := lifeRow(t, r, "0a0204").UUID
	code, text := callAPI(t, r.ts, "POST", f.path, f.owner, `{"new": true}`)
	if code != 200 {
		t.Fatalf("new after a move, the row lagging: %d %s", code, text)
	}
	old, ok, err := r.st.DeviceByUUID(ctx, first)
	if err != nil || !ok || old.EndedAt == "" || old.RoomID != f.rowOf[1] {
		t.Fatalf("the old life ends in room 1: %+v %v %v", old, ok, err)
	}
	if cur := lifeRow(t, r, "0a0204"); cur.UUID == first || cur.RoomID != f.rowOf[3] || cur.Life != 1 {
		t.Fatalf("the new life in room 3: %+v", cur)
	}
}

// Where no move is remembered the answer is 409 device_life_answered for
// every caller that holds pair or structure, as it was before the retry
// existed, and 403 for one with neither. A move in between forgets the one
// remembered, also one that goes back into the room the failed move went
// into: the Cube lists the device in the target room again then, so only
// the forgetting, not the room check, can refuse the retry.
func TestDeviceLifeNewWithoutAMove(t *testing.T) {
	t.Parallel()
	f := startFailedMove(t, false)
	r := f.r
	for _, room := range []int{1, 3} {
		body := `{"room_id": ` + strconv.Itoa(room) + `, "life": "keep", "copy": false}`
		if code, out := callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0204", f.owner, body); code != 200 {
			t.Fatalf("a move in between: %d %s", code, out)
		}
		testkit.Eventually(t, "the life in the room", func() bool {
			d, ok, err := r.st.DeviceByRF(context.Background(), r.rt.storeID.Load(), "0a0204")
			return err == nil && ok && d.RoomID == f.rowOf[uint8(room)]
		})
	}
	if listRoomOfRF(r, "0a0204") != 3 || movesLeft(r) != 0 {
		t.Fatalf("the device is listed in room %d, %d moves remembered", listRoomOfRF(r, "0a0204"), movesLeft(r))
	}
	f.answered(t, "new after a move in between and back")
	if _, err := r.st.AddRole(context.Background(), store.Role{Key: "reader", Capabilities: []string{"read"}}, 0); err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, r.ts, "POST", f.path, userToken(t, r.st, "reader", "reader"), `{"new": true}`); code != http.StatusForbidden || errorOf(text) != `capability "pair" required` {
		t.Errorf("a caller with neither: %d %s", code, text)
	}
}

// A restart loses what the server remembered (D49-A): a new server over the
// same store answers device_life_answered.
func TestDeviceLifeNewAfterARestart(t *testing.T) {
	t.Parallel()
	f := startFailedMove(t, false)
	again := startServer(t, onStore(f.r.st), editOptions(func(o *Options) { o.Token = "secret" }), withCubes(CubeConfig{Serial: "KEQ0000100", Addr: f.r.addr}))
	testkit.Eventually(t, "the new server's Cube", func() bool {
		rt := again.s.runtimeBySerial("KEQ0000100")
		return rt != nil && rt.storeID.Load() != 0 && greeted(rt)
	})
	if code, text := callAPI(t, again.ts, "POST", f.path, "secret", `{"new": true}`); code != 409 || !strings.Contains(text, `"device_life_answered"`) {
		t.Fatalf("new after a restart: %d %s", code, text)
	}
}

// What the server remembers of a move goes with the life: a removal that
// ends it, a replacement of the device (the replacing one's too, not only
// the predecessor's), the replacement of the device by another, and a
// revival that brings the row's id and uuid back, which only the forgetting
// at the end keeps from starting a life the move no longer asks for.
func TestDeviceLifeNewForgotten(t *testing.T) {
	t.Parallel()
	t.Run("a removal", func(t *testing.T) {
		t.Parallel()
		f := startFailedMove(t, false)
		if code, out := callAPI(t, f.r.ts, "DELETE", confirmBase+"/devices/0a0204", f.owner, ""); code != 200 {
			t.Fatalf("remove: %d %s", code, out)
		}
		testkit.Eventually(t, "the move forgotten with the life", func() bool { return movesLeft(f.r) == 0 })
	})
	t.Run("the device replaces another", func(t *testing.T) {
		t.Parallel()
		f := startFailedMove(t, false)
		pred := lifeRow(t, f.r, "0a0202")
		setHiddenAs(t, f.r, f.owner, 0x0a0202)
		replaceAs(t, f.r, f.owner, "0a0204", pred.UUID, "room0") // hidden in its room: by the route and a choice
		if movesLeft(f.r) != 0 {
			t.Error("the replacing device's move is still remembered")
		}
		f.answered(t, "new after the device replaced another")
	})
	t.Run("another replaces the device", func(t *testing.T) {
		t.Parallel()
		f := startFailedMove(t, false)
		setHiddenAs(t, f.r, f.owner, 0x0a0204)
		replaceAs(t, f.r, f.owner, "0a0205", lifeRow(t, f.r, "0a0204").UUID, "room0")
		if movesLeft(f.r) != 0 {
			t.Error("the replaced device's move is still remembered")
		}
	})
	t.Run("a revival", func(t *testing.T) {
		t.Parallel()
		f := startFailedMove(t, false)
		rePair(t, f.r, "0a0204")
		if movesLeft(f.r) != 0 {
			t.Fatal("the move is remembered of a life the sync ended")
		}
		if code, out := callAPI(t, f.r.ts, "POST", f.path, f.owner, `{"revive": 0}`); code != 200 {
			t.Fatalf("revive: %d %s", code, out)
		}
		f.answered(t, "new after a revival that brought the row back")
		if cur := lifeRow(t, f.r, "0a0204"); cur.Life != 0 || cur.EndedAt != "" {
			t.Errorf("the revived life: %+v", cur)
		}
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
	r := startServer(t, rooms(), hiddenParked(0x0a0204), stored())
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

// A change made while the restored settings are on their way starts from
// them, as from a re-sent configuration, not from what the device shows
// (AP ConfigWrites v1.1, Block 3).
func TestConfigWriteKeepsTheRestoredLife(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), hiddenParked(0x0a0204), stored())
	putOnTheWay(t, r, "/devices/0a0204/config", `{"comfort_temp":23.5}`)
	testkit.Eventually(t, "the predecessor's settings", func() bool {
		c := r.rt.client.Snapshot().Config(0x0a0204)
		return c != nil && c.Thermostat != nil && c.Thermostat.ComfortTemp == 23.5
	})
	u4 := lifeOfDevice(t, r, "0a0204")["uuid"].(string)
	setHidden(t, r, 0x0a0204)
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0205/life", `{"replaces": "`+u4+`"}`); code != 200 {
		t.Fatalf("replaces: %d %v", code, out)
	}
	t.Cleanup(r.fc.HoldApply())
	received := cubewatch.Lines(r.fc)
	if _, code, out := runRepairOf(t, r.ts, confirmBase+"/devices/0a0205/life/restore", ""); code != 200 {
		t.Fatalf("the restore: %d %v", code, out)
	}
	if shows := r.rt.client.Snapshot().Config(0x0a0205).Thermostat; shows.ComfortTemp == 23.5 {
		t.Fatal("the device shows the restored temperature already: the test shows nothing")
	}
	from := received.Mark()
	putOnTheWay(t, r, "/devices/0a0205/config", `{"temp_offset":1.5}`)
	wantSent(t, sentConfig(t, configLinesSince(received, from)), 0x0a0205, map[string]any{cfgComfort: 23.5, cfgOffset: 1.5})
}

// A run of the restore with a plan from before the predecessor's
// settings changed is refused with repair_changed and sends nothing; a
// run without a plan is refused with 400.
func TestDeviceLifeRestoreStale(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), hiddenParked(0x0a0204), stored())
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

// The room the failed move left is the Cube's before it, not the store's
// row, which is stale during the store failure the retry exists for: the
// old life ends in room 1, where the device was, not in room 2 where its row
// still is.
func TestDeviceLifeNewAfterMoveFromAStaleRow(t *testing.T) {
	t.Parallel()
	f := startFailedMoveFrom(t, true, true)
	r, ctx := f.r, context.Background()
	first := lifeRow(t, r, "0a0204").UUID
	if code, text := callAPI(t, r.ts, "POST", f.path, f.builder, `{"new": true}`); code != 200 {
		t.Fatalf("new after a move, the row stale: %d %s", code, text)
	}
	old, ok, err := r.st.DeviceByUUID(ctx, first)
	if err != nil || !ok || old.EndedAt == "" || old.RoomID != f.rowOf[1] {
		t.Fatalf("the old life ends in room 1, where the Cube had the device: %+v %v %v", old, ok, err)
	}
	if cur := lifeRow(t, r, "0a0204"); cur.UUID == first || cur.RoomID != f.rowOf[3] || cur.Life != 1 {
		t.Fatalf("the new life in room 3: %+v", cur)
	}
}

// A room whose row the server does not know (yet) when the retry comes is
// tried again, cube_not_connected_yet, the move kept; once the row is known
// the new life starts in that room.
func TestDeviceLifeNewAfterMoveRoomRowUnknown(t *testing.T) {
	t.Parallel()
	f := startFailedMove(t, false)
	r := f.r
	r.rt.vwt.mu.Lock()
	row := r.rt.vwt.roomIDs[3]
	delete(r.rt.vwt.roomIDs, 3)
	r.rt.vwt.mu.Unlock()
	code, text := callAPI(t, r.ts, "POST", f.path, f.builder, `{"new": true}`)
	if code != http.StatusServiceUnavailable || !strings.Contains(text, "cube_not_connected_yet") || movesLeft(r) != 1 {
		t.Fatalf("the room's row unknown: %d %s, %d moves remembered", code, text, movesLeft(r))
	}
	r.rt.vwt.mu.Lock()
	r.rt.vwt.roomIDs[3] = row
	r.rt.vwt.mu.Unlock()
	if code, text := callAPI(t, r.ts, "POST", f.path, f.builder, `{"new": true}`); code != 200 {
		t.Fatalf("the row known again: %d %s", code, text)
	}
	if cur := lifeRow(t, r, "0a0204"); cur.RoomID != f.rowOf[3] || cur.Life != 1 {
		t.Fatalf("the new life in room 3: %+v", cur)
	}
}

// A PUT that keeps the device in its room is no move: the one remembered
// stays.
func TestDeviceLifeNewAfterAStayingPut(t *testing.T) {
	t.Parallel()
	f := startFailedMove(t, false)
	r := f.r
	if code, out := callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0204", f.owner, `{"room_id": 3, "life": "keep", "copy": false}`); code != 200 {
		t.Fatalf("a put that stays: %d %s", code, out)
	}
	if movesLeft(r) != 1 {
		t.Fatalf("the move is forgotten by a put that stays: %d", movesLeft(r))
	}
	if code, text := callAPI(t, r.ts, "POST", f.path, f.builder, `{"new": true}`); code != 200 {
		t.Fatalf("new after the staying put: %d %s", code, text)
	}
}

// Where no move is remembered the answer does not wait for the structure
// lock, which a restore or a long repair holds: 409, at once.
func TestDeviceLifeAnsweredWhileTheStructureIsLocked(t *testing.T) {
	t.Parallel()
	f := startFailedMove(t, false)
	r := f.r
	d := lifeRow(t, r, "0a0204")
	r.rt.forgetMove(d.ID)
	unlock, err := r.rt.lockStructure(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	done := make(chan error, 1)
	ts, path, tokens := r.ts, f.path, []string{f.owner, f.pairer, f.builder}
	go func() {
		for _, tok := range tokens {
			resp, text, err := testkit.TryRequest(ts.URL, "POST", path, tok, `{"new": true}`)
			if err == nil && (resp.StatusCode != 409 || !strings.Contains(text, `"device_life_answered"`)) {
				err = fmt.Errorf("%d %s", resp.StatusCode, text)
			}
			if err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("no move remembered, the structure locked: %v", err)
		}
	case <-time.After(testkit.Scale(20 * time.Second)):
		t.Fatal("the answer waits for the structure lock")
	}
}

// replaceAs runs the replacement of the life uuid by the device rf through
// the replacement's route, by the choice, as a caller with token: the
// preview and then the run with its plan.
func replaceAs(t *testing.T, r *rig, token, rf, uuid, choice string) {
	t.Helper()
	path := replacePath(rf, uuid, choice)
	code, text := callAPI(t, r.ts, "GET", path, token, "")
	var p repairPlan
	if err := json.Unmarshal([]byte(text), &p); code != 200 || err != nil {
		t.Fatalf("preview of %s: %d %s", path, code, text)
	}
	if code, text := callAPI(t, r.ts, "POST", path+"&plan="+p.Plan, token, ""); code != 200 {
		t.Fatalf("run of %s: %d %s", path, code, text)
	}
}
