// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/view"
)

// viewRig is a server with two connected fake Cubes, KEQ0000100 and
// KEQ0000300 (the rooms fixture on each, the second's devices 0a03nn),
// and the apartment "casa" holding room 1 of the first (hiddenRoom 3 too,
// which a test hides) and room 2 of the second; the apartment "other"
// holds room 2 of the first.
type viewRig struct {
	*rig
	rt2             *runtime
	fc2             *fakecube.Server
	keeper, manager string
	// the rooms' uuids by Cube serial and number
	room map[string]map[uint8]string
	// a device of the Cube that never connects, in the apartment "other"
	darkDevice store.Device
}

func startViewRig(t *testing.T) viewRig { return startViewRigAt(t, nil) }

// startViewRigAt is startViewRig with the clock of the store and of the
// server a clock the test moves (none: the real one).
func startViewRigAt(t *testing.T, clock *testkit.Clock) viewRig {
	return startViewRigWith(t, clock, nil)
}

// startViewRigWith is startViewRigAt with the server's options changed by
// tweak first (none for nil).
func startViewRigWith(t *testing.T, clock *testkit.Clock, tweak func(*Options), more ...startOpt) viewRig {
	t.Helper()
	g2, err := fakecube.RoomsFixtureOf("KEQ0000300", 3)
	if err != nil {
		t.Fatal(err)
	}
	fc2 := &fakecube.Server{Greeting: g2, Apply: true}
	addr2, err := fc2.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	testkit.Cleanup(t, func() { fc2.Close() })
	ctx := t.Context()
	now := time.Now
	if clock != nil {
		now = clock.Now
	}
	opts := storeOptionsAt(t, t.TempDir(), "secret", now)
	if clock != nil {
		opts.clock = kitClock{clock}
	}
	if tweak != nil {
		tweak(&opts)
	}
	st := opts.Store
	if _, err := st.AddCube(ctx, store.Cube{Serial: "KEQ0000300", Configured: true, Address: addr2, Source: store.SourceEnv}, 0); err != nil {
		t.Fatal(err)
	}
	// a third Cube that is served and never connects
	const dark = "127.0.0.1:9"
	darkRow, err := st.AddCube(ctx, store.Cube{Serial: "KEQ0000400", Configured: true, Address: dark, Source: store.SourceEnv}, 0)
	if err != nil {
		t.Fatal(err)
	}
	darkCfg, err := CubeFromRow(darkRow)
	if err != nil {
		t.Fatal(err)
	}
	r := startServer(t, append([]startOpt{withOptions(opts), rooms(), hiddenParked(0x0a0205), alsoCube(CubeConfig{Serial: "KEQ0000300", Addr: addr2}), alsoCube(darkCfg)}, more...)...)
	v := viewRig{rig: r, fc2: fc2, room: map[string]map[uint8]string{}}
	testkit.Eventually(t, "the second Cube's lives", func() bool {
		v.rt2 = r.s.runtimeOfSerial("KEQ0000300")
		if v.rt2 == nil || v.rt2.storeID.Load() == 0 || r.rt.storeID.Load() == 0 {
			return false
		}
		_, ok, _ := st.DeviceByRF(ctx, v.rt2.storeID.Load(), "0a0305")
		_, ok1, _ := st.DeviceByRF(ctx, r.rt.storeID.Load(), "0a0204")
		rows1, _ := st.Rooms(ctx, r.rt.storeID.Load())
		rows2, _ := st.Rooms(ctx, v.rt2.storeID.Load())
		return ok && ok1 && len(rows1) == 3 && len(rows2) == 3 && v.rt2.client.Snapshot().Metadata() != nil
	})
	for sn, id := range map[string]int64{"KEQ0000100": r.rt.storeID.Load(), "KEQ0000300": v.rt2.storeID.Load()} {
		rows, err := st.Rooms(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		v.room[sn] = map[uint8]string{}
		for _, rm := range rows {
			v.room[sn][rm.RoomID] = rm.UUID
		}
	}
	for _, a := range []struct {
		key, cube string
		room      uint8
	}{
		{"casa", "KEQ0000100", 1}, {"casa", "KEQ0000100", 3}, {"casa", "KEQ0000300", 2}, {"other", "KEQ0000100", 2},
	} {
		if _, err := st.AddApartment(ctx, store.Apartment{Key: a.key}, 0); err != nil && !strings.Contains(err.Error(), "exists") {
			t.Fatal(err)
		}
		if _, err := st.AddApartmentRoom(ctx, a.key, v.room[a.cube][a.room], 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.AddRole(ctx, store.Role{Key: "keeper", Capabilities: []string{"read", "apartments", "setpoint", "configure", "lock"}}, 0); err != nil {
		t.Fatal(err)
	}
	v.keeper = userToken(t, st, "kay", "keeper")
	v.manager = userToken(t, st, "manny", store.RoleManager)
	// its room 1, in "other", holds a device that has a life
	rt3 := r.s.runtimeOfSerial("KEQ0000400")
	if rt3 == nil || rt3.storeID.Load() == 0 {
		t.Fatal("the Cube that never connects is not served")
	}
	darkRooms, err := st.SyncRooms(ctx, rt3.storeID.Load(), []uint8{1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SyncDevices(ctx, rt3.storeID.Load(), "KEQ0000400", []store.DeviceInput{{Serial: "MEQ0000401", RFAddress: "0a0401", Type: "radiator_thermostat", Name: "Dark", RoomID: 1}}); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddApartmentRoom(ctx, "other", darkRooms[0].UUID, 0); err != nil {
		t.Fatal(err)
	}
	v.darkDevice, _, _ = st.DeviceByRF(ctx, rt3.storeID.Load(), "0a0401")
	keepStore(t, r.ts, st)
	return v
}

func (v viewRig) lifeOf(t *testing.T, rt *runtime, rf string) store.Device {
	t.Helper()
	d, ok, err := v.st.DeviceByRF(t.Context(), rt.storeID.Load(), rf)
	if err != nil || !ok {
		t.Fatalf("life of %s: %v %v", rf, ok, err)
	}
	return d
}

func (v viewRig) roomsOfCasa(t *testing.T, token, query string) []map[string]any {
	t.Helper()
	code, text := callAPI(t, v.ts, "GET", "/api/v1/apartments/casa/rooms"+query, token, "")
	if code != 200 {
		t.Fatalf("rooms: %d %s", code, text)
	}
	var out []map[string]any
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// GET …/rooms shows the apartment's rooms of every connected Cube as the
// Cubes' own views do, each with its Cube's keyed part and, on each
// device, its uid; a hidden room is not in it, nor a room the apartment
// does not hold, nor one of a Cube that is not connected.
func TestApartmentRooms(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	ctx := t.Context()
	key1, err1 := v.st.CubeKey("KEQ0000100")
	key2, err2 := v.st.CubeKey("KEQ0000300")
	if err1 != nil || err2 != nil || len(key1) != 12 || len(key2) != 12 || key1 == key2 {
		t.Fatalf("the Cubes' keys: %q %q %v %v", key1, key2, err1, err2)
	}
	// the key is bits 66..113 of the uuid of a life keyed under the current tenant
	for _, c := range []struct {
		rt      *runtime
		rf, key string
	}{{v.rt, "0a0204", key1}, {v.rt2, "0a0304", key2}} {
		hexuid := strings.ReplaceAll(v.lifeOf(t, c.rt, c.rf).UUID, "-", "")
		lo, err := strconv.ParseUint(hexuid[16:], 16, 64)
		if err != nil || fmt.Sprintf("%012x", lo>>14&(1<<48-1)) != c.key {
			t.Errorf("bits 66..113 of %s: %012x, want %s (%v)", hexuid, lo>>14&(1<<48-1), c.key, err)
		}
	}
	rooms := v.roomsOfCasa(t, v.keeper, "")
	if len(rooms) != 3 {
		t.Fatalf("rooms: %v", rooms)
	}
	for i, want := range []struct {
		cube, sn string
		id       float64
	}{{key1, "KEQ0000100", 1}, {key1, "KEQ0000100", 3}, {key2, "KEQ0000300", 2}} {
		rm := rooms[i]
		if rm["cube"] != want.cube || rm["id"] != want.id || rm["room_uid"] != v.room[want.sn][uint8(want.id)] {
			t.Errorf("room %d: %v", i, rm)
		}
		if _, has := rm["serial"]; has || strings.Contains(mustJSON(t, rm), want.sn) {
			t.Errorf("room %d names its Cube's serial: %v", i, rm)
		}
	}
	// the devices carry their uid, a life's uuid
	devs, _ := rooms[2]["devices"].([]any)
	if len(devs) == 0 {
		t.Fatalf("room 2 of the second Cube: %v", rooms[2])
	}
	for _, d := range devs {
		dm := d.(map[string]any)
		if dm["virtual"] == true {
			if _, has := dm["uid"]; has {
				t.Errorf("a virtual wall thermostat has a uid: %v", dm)
			}
			continue
		}
		if life := v.lifeOf(t, v.rt2, dm["rf_address"].(string)); dm["uid"] != life.UUID {
			t.Errorf("device %v: uid %v, want %s", dm["rf_address"], dm["uid"], life.UUID)
		}
	}
	// the Cube's own view carries the uid too
	var own []view.Room
	if code := getJSON(t, v.ts, "secret", "/api/v1/cubes/KEQ0000100/rooms", &own); code != 200 || len(own) == 0 || own[0].Devices[0].UID == "" {
		t.Fatalf("the Cube's rooms: %d %+v", code, own)
	}
	// a hidden room is left out, as the Cube's own view leaves it out
	setHiddenAs(t, v.rig, "secret", 0x0a0207)
	rooms = v.roomsOfCasa(t, v.keeper, "")
	if len(rooms) != 2 || rooms[0]["id"] != float64(1) || rooms[1]["id"] != float64(2) {
		t.Fatalf("rooms with room 3 hidden: %v", rooms)
	}
	// a Cube that is not served gives no rooms; the answer stays an array
	away, err := v.st.AddCube(ctx, store.Cube{Serial: "KEQ0000500", Configured: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	awayRooms, err := v.st.SyncRooms(ctx, away.ID, []uint8{1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.st.AddApartmentRoom(ctx, "casa", awayRooms[0].UUID, 0); err != nil {
		t.Fatal(err)
	}
	if rooms = v.roomsOfCasa(t, v.keeper, ""); len(rooms) != 2 {
		t.Fatalf("rooms with a Cube that is not served: %v", rooms)
	}
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/apartments/casa/rooms/"+awayRooms[0].UUID+"/setpoint", v.keeper, `{"mode":"auto"}`); code != 404 || answerCode(text) != "apartment_room_absent" {
		t.Fatalf("a room of a Cube that is not served: %d %s", code, text)
	}
	// the apartment's key or its uid
	a, _, _ := v.st.Apartment(ctx, "casa")
	if code, _ := callAPI(t, v.ts, "GET", "/api/v1/apartments/"+a.UUID+"/rooms", v.keeper, ""); code != 200 {
		t.Fatalf("by uid: %d", code)
	}
	for _, c := range []struct {
		path, token string
		status      int
		code        string
	}{
		{"/api/v1/apartments/casa/rooms", v.manager, 403, "capability_required"},
		{"/api/v1/apartments/nowhere/rooms", v.keeper, 404, "apartment_unknown"},
		{"/api/v1/apartments/casa/rooms?devices=wrong", v.keeper, 400, ""},
		{"/api/v1/apartments/casa/rooms", "", 401, ""},
	} {
		code, text := callAPI(t, v.ts, "GET", c.path, c.token, "")
		if code != c.status || c.code != "" && answerCode(text) != c.code {
			t.Errorf("GET %s: %d %s", c.path, code, text)
		}
	}
}

// Each write route of the apartment runs the Cube route it stands for, on
// the Cube that holds the room or the device, and its audit row and its
// command row name the room or the device and that Cube, with the action
// of the Cube's own route; one request is one row.
func TestApartmentRoutesResolve(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	room2 := "/api/v1/apartments/casa/rooms/" + v.room["KEQ0000300"][2]
	room1 := "/api/v1/apartments/casa/rooms/" + v.room["KEQ0000100"][1]
	dev := v.lifeOf(t, v.rt2, "0a0304") // a radiator thermostat of room 2
	devPath := "/api/v1/apartments/casa/devices/" + dev.UUID
	received2 := cubewatch.Lines(v.fc2)
	sent2 := received2.Mark()

	// a room's setpoint, with an Idempotency-Key, on the second Cube
	resp, text := callWith(t, v.ts, "PUT", room2+"/setpoint", v.keeper, `{"mode":"manual","temp":22}`, map[string]string{"Idempotency-Key": "k7"})
	if resp.StatusCode != 200 {
		t.Fatalf("room setpoint: %d %s", resp.StatusCode, text)
	}
	if got := received2.Since(sent2, cubewatch.Type('s')); len(got) == 0 {
		t.Fatal("the second Cube received no command")
	}
	rows := auditRows(t, v.ts, "secret", "?limit=1")
	if len(rows) != 1 || rows[0].Action != "setpoint" || rows[0].Target != "room:2" || rows[0].Cube != "KEQ0000300" || rows[0].Result != "ok" || rows[0].CommandID == 0 {
		t.Fatalf("the room setpoint's row: %+v", rows)
	}
	c := commandOfRow(t, v.ts, "secret", rows[0])
	if c.Action != "setpoint" || c.Target != "room:2" || c.Cube != "KEQ0000300" || c.State != store.StateAcknowledged {
		t.Fatalf("the room setpoint's command: %+v", c)
	}
	// its replay answers the same and sends nothing
	sent2 = received2.Mark()
	resp2, text2 := callWith(t, v.ts, "PUT", room2+"/setpoint", v.keeper, `{"mode":"manual","temp":22}`, map[string]string{"Idempotency-Key": "k7"})
	if resp2.StatusCode != 200 || resp2.Header.Get("Idempotent-Replayed") != "true" || text2 != text {
		t.Fatalf("replay: %d %q %q", resp2.StatusCode, resp2.Header.Get("Idempotent-Replayed"), text2)
	}
	if got := received2.Since(sent2, cubewatch.Type('s')); len(got) != 0 {
		t.Fatalf("the replay sent: %v", got)
	}
	if n := len(auditRows(t, v.ts, "secret", "?limit=50")); n != 1 {
		t.Fatalf("rows after the replay: %d", n)
	}

	// a device's setpoint and lock; the row names the device by its serial and its Cube
	if resp, text := callWith(t, v.ts, "PUT", devPath+"/setpoint", v.keeper, `{"mode":"manual","temp":19}`, nil); resp.StatusCode != 200 {
		t.Fatalf("device setpoint: %d %s", resp.StatusCode, text)
	}
	if resp, text := callWith(t, v.ts, "PUT", devPath+"/lock", v.keeper, `{"locked":true}`, nil); resp.StatusCode != 200 {
		t.Fatalf("device lock: %d %s", resp.StatusCode, text)
	}
	rows = auditRows(t, v.ts, "secret", "?limit=2")
	if len(rows) != 2 || rows[0].Action != "device.lock" || rows[1].Action != "setpoint" {
		t.Fatalf("the device rows: %+v", rows)
	}
	for _, row := range rows {
		if row.Target != "device:"+dev.Serial || row.Cube != "KEQ0000300" || row.Result != "ok" {
			t.Errorf("row %s: %+v", row.Action, row)
		}
		if c := commandOfRow(t, v.ts, "secret", row); c.Target != "device:"+dev.Serial || c.Cube != "KEQ0000300" || c.Action != row.Action {
			t.Errorf("command of %s: %+v", row.Action, c)
		}
	}

	// the room's configuration and programme, read and written, on the first Cube
	for _, tail := range []string{"/config", "/program"} {
		var any map[string]any
		if code := getJSON(t, v.ts, v.keeper, room1+tail, &any); code != 200 || any == nil {
			t.Errorf("GET %s: %d", room1+tail, code)
		}
	}
	if resp, text := callWith(t, v.ts, "PUT", room1+"/config", v.keeper, `{"comfort_temp": 22.5}`, nil); resp.StatusCode != 200 {
		t.Fatalf("room config: %d %s", resp.StatusCode, text)
	}
	rows = auditRows(t, v.ts, "secret", "?limit=1")
	if len(rows) != 1 || rows[0].Action != "room.config" || rows[0].Target != "room:1" || rows[0].Cube != "KEQ0000100" {
		t.Fatalf("the config row: %+v", rows)
	}
	var cfg struct {
		ComfortTemp *float64 `json:"comfort_temp"`
	}
	if code := getJSON(t, v.ts, "secret", "/api/v1/cubes/KEQ0000100/rooms/1/config", &cfg); code != 200 || cfg.ComfortTemp == nil || *cfg.ComfortTemp != 22.5 {
		t.Fatalf("the Cube's own room 1: %d %+v", code, cfg)
	}
	if resp, text := callWith(t, v.ts, "PUT", room1+"/program", v.keeper, `{"days": {}}`, nil); resp.StatusCode == 404 || resp.StatusCode == 403 {
		t.Fatalf("room program: %d %s", resp.StatusCode, text)
	}
	rows = auditRows(t, v.ts, "secret", "?limit=1")
	if len(rows) != 1 || rows[0].Action != "room.program" || rows[0].Target != "room:1" || rows[0].Cube != "KEQ0000100" {
		t.Fatalf("the program row: %+v", rows)
	}
}

// Without apartments beside the route's own capability a request is 403,
// a refused row of its own; the Cube's route needs the route's alone.
func TestApartmentRoutesNeedApartments(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	room := "/api/v1/apartments/casa/rooms/" + v.room["KEQ0000100"][1]
	dev := "/api/v1/apartments/casa/devices/" + v.lifeOf(t, v.rig.rt, "0a0204").UUID
	for _, r := range []struct{ method, path, body string }{
		{"GET", room + "/config", ""}, {"PUT", room + "/config", `{"comfort_temp": 22}`},
		{"GET", room + "/program", ""}, {"PUT", room + "/program", `{}`},
		{"PUT", room + "/setpoint", `{"mode":"auto"}`},
		{"PUT", dev + "/setpoint", `{"mode":"auto"}`}, {"PUT", dev + "/lock", `{"locked":false}`},
	} {
		code, text := callAPI(t, v.ts, r.method, r.path, v.manager, r.body)
		if code != 403 || answerCode(text) != "capability_required" {
			t.Errorf("a manager, %s %s: %d %s", r.method, r.path, code, text)
		}
		if code, _ := callAPI(t, v.ts, r.method, r.path, "", r.body); code != 401 {
			t.Errorf("no key, %s %s: %d", r.method, r.path, code)
		}
	}
	// the manager has setpoint on the Cube's own route
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/1/setpoint", v.manager, `{"mode":"auto"}`); code != 200 {
		t.Fatalf("the Cube's route: %d %s", code, text)
	}
	// a holder of apartments without the route's capability is refused by it
	if _, err := v.st.AddRole(t.Context(), store.Role{Key: "peeper", Capabilities: []string{"read", "apartments"}}, 0); err != nil {
		t.Fatal(err)
	}
	peeper := userToken(t, v.st, "vera", "peeper")
	if code, text := callAPI(t, v.ts, "PUT", room+"/setpoint", peeper, `{"mode":"auto"}`); code != 403 || answerCode(text) != "capability_required" {
		t.Errorf("a peeper's setpoint: %d %s", code, text)
	}
	if code, _ := callAPI(t, v.ts, "GET", room+"/config", peeper, ""); code != 200 {
		t.Errorf("a peeper's read: %d", code)
	}
	// the refused requests are rows of the request as typed: refused, no Cube
	refused := 0
	for _, row := range auditRows(t, v.ts, "secret", "?limit=500") {
		if row.Result != "refused" || !strings.HasPrefix(row.Target, "apartment:") {
			continue
		}
		refused++
		if row.Target != "apartment:casa" || row.Cube != "" || row.CommandID != 0 {
			t.Errorf("a refused row: %+v", row)
		}
	}
	// 5 writes of the manager, one of the peeper (the manager's reads are no rows)
	if refused != 5+1 {
		t.Errorf("refused rows: %d, want 6", refused)
	}
}

// A room or a device the caller may not reach is answered exactly as one
// that is not there: a room the apartment does not hold, a lost or hidden
// one, a device that is hidden, ended, merged, in no room, in another room
// than the apartment's, of another apartment or of a Cube not read yet
// answer what an unknown uid answers, in code and in text, naming the uid
// as sent and no room number or radio address.
func TestApartmentRoutesRefuse(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	ctx := t.Context()
	setHiddenAs(t, v.rig, "secret", 0x0a0207, 0x0a0203)
	apt := "/api/v1/apartments/casa"
	notHeld := v.room["KEQ0000100"][2]    // room 2 of the first Cube: in "other"
	hiddenRoom := v.room["KEQ0000100"][3] // held, hidden
	otherDev := v.lifeOf(t, v.rt, "0a0204").UUID
	noRoomDev := v.lifeOf(t, v.rt, "0a0205").UUID // parked in no room
	hiddenDev := v.lifeOf(t, v.rt, "0a0203").UUID // in a held room, hidden
	held := v.lifeOf(t, v.rt, "0a0202")
	// a lost room: its Cube is removed
	gone, err := v.st.AddCube(ctx, store.Cube{Serial: "KEQ0000500", Configured: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	goneRooms, err := v.st.SyncRooms(ctx, gone.ID, []uint8{1})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := v.st.AddApartmentRoom(ctx, "casa", goneRooms[0].UUID, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := v.st.RemoveCube(ctx, "KEQ0000500", 0); err != nil {
		t.Fatal(err)
	}
	// a device the store places in room 1 and the Cube holds in room 2
	md := v.rt.client.Snapshot().Metadata()
	movedUID := v.lifeOf(t, v.rt, "0a0204").UUID
	in := deviceInputs(md, nil)
	for i := range in {
		if in[i].RFAddress == "0a0204" {
			in[i].RoomID = 1
		}
	}
	v.rt.livesMu.Lock()
	_, err = v.st.SyncDevices(ctx, v.rt.storeID.Load(), "KEQ0000100", in)
	v.rt.livesMu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	// a life that ended, and one merged into another by a revival
	endedUID := v.lifeOf(t, v.rt, "0a0202").UUID
	rePair(t, v.rig, "0a0202")
	_, endedRef := callAPI(t, v.ts, "PUT", apt+"/devices/nothing/lock", v.keeper, `{"locked":true}`)
	if code, text := callAPI(t, v.ts, "PUT", apt+"/devices/"+endedUID+"/lock", v.keeper, `{"locked":true}`); code != 404 || strings.ReplaceAll(text, endedUID, "X") != strings.ReplaceAll(endedRef, "nothing", "X") {
		t.Errorf("an ended life: %d %s", code, text)
	}
	provisional := v.lifeOf(t, v.rt, "0a0202")
	if code, text := callAPI(t, v.ts, "POST", "/api/v1/cubes/KEQ0000100/devices/0a0202/life", "secret", `{"revive": 0}`); code != 200 {
		t.Fatalf("revive: %d %s", code, text)
	}
	mergedUID := provisional.UUID

	type probe struct {
		name, method, path, body string
		uid                      string // as sent, to compare the texts
		unknown                  string // the code of an unknown one
	}
	room := func(name, uid string) probe {
		return probe{name, "PUT", apt + "/rooms/" + uid + "/setpoint", `{"mode":"auto"}`, uid, "apartment_room_absent"}
	}
	roomCfg := func(name, uid string) probe {
		return probe{name, "GET", apt + "/rooms/" + uid + "/config", "", uid, "apartment_room_absent"}
	}
	dev := func(name, uid string) probe {
		return probe{name, "PUT", apt + "/devices/" + uid + "/lock", `{"locked":true}`, uid, "device_unknown"}
	}
	roomProbes := []probe{room("a room of another apartment", notHeld), room("a hidden room", hiddenRoom), room("a lost room", goneRooms[0].UUID), roomCfg("a hidden room's config", hiddenRoom)}
	devProbes := []probe{dev("a device of another apartment", otherDev), dev("a device in no room", noRoomDev), dev("a hidden device", hiddenDev),
		dev("a device the Cube holds in another room", movedUID), dev("a merged life", mergedUID)}
	// the same texts as a uid nothing holds
	_, roomRef := callAPI(t, v.ts, "PUT", apt+"/rooms/nothing/setpoint", v.keeper, `{"mode":"auto"}`)
	_, devRef := callAPI(t, v.ts, "PUT", apt+"/devices/nothing/lock", v.keeper, `{"locked":true}`)
	if answerCode(roomRef) != "apartment_room_absent" || answerCode(devRef) != "device_unknown" {
		t.Fatalf("the unknown ones: %s %s", roomRef, devRef)
	}
	for _, c := range append(roomProbes, devProbes...) {
		code, text := callAPI(t, v.ts, c.method, c.path, v.keeper, c.body)
		ref := roomRef
		if c.unknown == "device_unknown" {
			ref = devRef
		}
		if code != 404 || answerCode(text) != c.unknown || strings.ReplaceAll(text, c.uid, "X") != strings.ReplaceAll(ref, "nothing", "X") {
			t.Errorf("%s: %s %s: %d %s, want the answer of an unknown one: %s", c.name, c.method, c.path, code, text, ref)
		}
	}
	// a device of a Cube that is served and not read yet, in the apartment "other"
	darkPath := "/api/v1/apartments/other/devices/" + v.darkDevice.UUID + "/lock"
	if code, text := callAPI(t, v.ts, "PUT", darkPath, v.keeper, `{"locked":true}`); code != 404 || answerCode(text) != "device_unknown" || strings.ReplaceAll(text, v.darkDevice.UUID, "X") != strings.ReplaceAll(devRef, "nothing", "X") {
		t.Errorf("a device of a Cube not read yet: %d %s", code, text)
	}
	for _, c := range []struct {
		name, method, path, body string
		code                     string
	}{
		{"a room that is no uuid", "PUT", apt + "/rooms/nothing/setpoint", `{"mode":"auto"}`, "apartment_room_absent"},
		{"an unknown apartment", "PUT", "/api/v1/apartments/nowhere/rooms/" + notHeld + "/setpoint", `{"mode":"auto"}`, "apartment_unknown"},
		{"a device of an unknown apartment", "PUT", "/api/v1/apartments/nowhere/devices/" + held.UUID + "/lock", `{"locked":true}`, "apartment_unknown"},
	} {
		code, text := callAPI(t, v.ts, c.method, c.path, v.keeper, c.body)
		if code != 404 || answerCode(text) != c.code {
			t.Errorf("%s: %d %s", c.name, code, text)
		}
	}
	// a hidden room and a hidden device are not in the room list either
	for _, rm := range v.roomsOfCasa(t, v.keeper, "") {
		for _, d := range rm["devices"].([]any) {
			if d.(map[string]any)["rf_address"] == "0a0203" {
				t.Errorf("a hidden device is in the list: %v", d)
			}
		}
	}
	// the revived life goes through, on its Cube
	if code, text := callAPI(t, v.ts, "PUT", apt+"/devices/"+held.UUID+"/lock", v.keeper, `{"locked":true}`); code != 200 {
		t.Errorf("a held device: %d %s", code, text)
	}
	// each refusal is a row of the request as typed, and a held device's a row of its device and Cube
	var ok, refused int
	for _, row := range auditRows(t, v.ts, "secret", "?limit=500") {
		if row.Action != "setpoint" && row.Action != "device.lock" {
			continue
		}
		switch {
		case row.Result == "ok":
			ok++
			if row.Target != "device:"+held.Serial || row.Cube != "KEQ0000100" {
				t.Errorf("the row of a held device: %+v", row)
			}
		case row.Target == "apartment:casa" || row.Target == "apartment:other" || row.Target == "apartment:nowhere":
			refused++
			if row.Cube != "" || row.Result != "failed" {
				t.Errorf("the row of a refused request: %+v", row)
			}
		default:
			t.Errorf("a row of no documented target: %+v", row)
		}
	}
	if ok == 0 || refused < len(roomProbes)+len(devProbes) {
		t.Errorf("rows: %d ok, %d refused", ok, refused)
	}
}
