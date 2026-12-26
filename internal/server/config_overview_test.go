// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"maps"
	"net/http/httptest"
	"reflect"
	"slices"
	"strconv"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

const overviewPath = confirmBase + "/config"

// overview is GET /config as a client reads it, its rooms by id.
func overview(t *testing.T, ts *httptest.Server) (map[string]any, map[int]map[string]any) {
	t.Helper()
	var out map[string]any
	if code := getJSON(t, ts, "", overviewPath, &out); code != 200 {
		t.Fatalf("GET config: %d", code)
	}
	rooms := map[int]map[string]any{}
	for _, r := range out["rooms"].([]any) {
		room := r.(map[string]any)
		rooms[int(room["id"].(float64))] = room
	}
	return out, rooms
}

// overviewOf is a thermostat of the overview's room.
func overviewOf(t *testing.T, room map[string]any, rf string) map[string]any {
	t.Helper()
	for _, d := range room["devices"].([]any) {
		if d := d.(map[string]any); d["rf_address"] == rf {
			return d
		}
	}
	t.Fatalf("no device %s in %v", rf, room)
	return nil
}

// agrees checks every room of the overview against GET
// rooms/{id}/config and …/program.
func agrees(t *testing.T, ts *httptest.Server) {
	t.Helper()
	_, rooms := overview(t, ts)
	var listed []map[string]any
	getJSON(t, ts, "", confirmBase+"/rooms", &listed)
	if len(rooms) != len(listed) {
		t.Fatalf("%d rooms, the room list has %d", len(rooms), len(listed))
	}
	for id, room := range rooms {
		base := confirmBase + "/rooms/" + strconv.Itoa(id)
		var config map[string]any
		if code := getJSON(t, ts, "", base+"/config", &config); code != 200 {
			t.Fatalf("room %d's configuration: %d", id, code)
		}
		if room["name"] != config["name"] {
			t.Errorf("room %d: name %v, its configuration %v", id, room["name"], config["name"])
		}
		devices, shown := config["devices"].([]any), room["devices"].([]any)
		if len(devices) != len(shown) {
			t.Fatalf("room %d: %d thermostats, its configuration %d", id, len(shown), len(devices))
		}
		for i, d := range devices {
			want, got := d.(map[string]any), shown[i].(map[string]any)
			values := got["config"].(map[string]any)
			for field, v := range want {
				at := got
				if field == "temp_offset" || field == "display_actual" {
					at = values
				}
				if at[field] != v {
					t.Errorf("room %d, device %v: %s %v, its configuration %v", id, want["rf_address"], field, at[field], v)
				}
			}
		}
		var program map[string]any
		code := getJSON(t, ts, "", base+"/program", &program)
		value, has := room["value"].(map[string]any)
		if len(devices) == 0 {
			if has || room["program_etag"] != nil || code != 404 {
				t.Errorf("room %d without a thermostat: %v, its programme %d", id, room, code)
			}
			continue
		}
		if code != 200 || !has {
			t.Fatalf("room %d: value %v, programme %d", id, room["value"], code)
		}
		if room["program_etag"] != program["etag"] {
			t.Errorf("room %d: tag %v, its programme %v", id, room["program_etag"], program["etag"])
		}
		for _, k := range []string{"source", "etag", "pending", "program_consistent", "differing_days", "next_switch", "cube_now"} {
			delete(program, k)
		}
		if !reflect.DeepEqual(value["program"], program) {
			t.Errorf("room %d: programme %v, its programme %v", id, value["program"], program)
		}
		got := maps.Clone(value)
		delete(got, "program")
		for _, k := range []string{"id", "name", "devices"} {
			delete(config, k)
		}
		if !reflect.DeepEqual(got, config) {
			t.Errorf("room %d: value %v, its configuration %v", id, got, config)
		}
	}
}

// Every room's value and programme are those of the room's own routes:
// in a house with a wall thermostat, members that differ and a room
// without a thermostat, and in one whose devices have not reported.
func TestConfigOverviewAgreesWithTheRooms(t *testing.T) {
	t.Parallel()
	t.Run("rooms", func(t *testing.T) {
		t.Parallel()
		ts := startServer(t, rooms()).ts
		agrees(t, ts)
		out, byID := overview(t, ts)
		if b, ok := out["budget"].(map[string]any); !ok || b["duty_cycle_pct"] == nil || b["free_memory_slots"] == nil || b["updated_at"] == nil {
			t.Errorf("budget %v", out["budget"])
		}
		if d := byID[3]["devices"].([]any); len(d) != 0 { // a shutter contact alone
			t.Errorf("room 3: %v", d)
		}
		// A wall thermostat has a display and no valve; a radiator the reverse.
		wall := overviewOf(t, byID[1], "0a0201")["config"].(map[string]any)
		radiator := overviewOf(t, byID[1], "0a0202")["config"].(map[string]any)
		for _, f := range []string{"window_open_minutes", "decalc_day", "decalc_hour", "max_valve_pct", "valve_offset_pct"} {
			if _, ok := wall[f]; ok {
				t.Errorf("wall thermostat with %s", f)
			}
			if _, ok := radiator[f]; !ok {
				t.Errorf("radiator thermostat without %s", f)
			}
		}
		if wall["display_actual"] != false || wall["locked"] != false || radiator["locked"] != false {
			t.Errorf("display and lock: %v, %v", wall, radiator)
		}
		if _, ok := radiator["display_actual"]; ok {
			t.Error("radiator thermostat with a display")
		}
		d := overviewOf(t, byID[1], "0a0201")
		if d["name"] != "Wandthermostat Wohnen" || d["type"] != "wall_thermostat" || d["silent"] != false || d["out_of_date"] != false ||
			len(d["pending"].([]any)) != 0 || len(d["unconfirmed"].([]any)) != 0 || d["program"].(map[string]any)["monday"] == nil {
			t.Errorf("wall thermostat: %v", d)
		}
	})
	t.Run("not reported", func(t *testing.T) {
		t.Parallel()
		ts := startServer(t).ts
		agrees(t, ts)
		_, byID := overview(t, ts)
		d := overviewOf(t, byID[6], "0a010d")
		values := d["config"].(map[string]any)
		if _, ok := values["locked"]; ok || d["silent"] != true {
			t.Errorf("a silent device's lock is unknown: %v", d)
		}
	})
}

// A device without a valid state has neither display nor lock; a hidden
// one is left out, as the room's own routes leave it.
func TestConfigOverviewUnknownAndHidden(t *testing.T) {
	t.Parallel()
	// The fake Cube pushes no L entry for a state that ends (kill), so the
	// next poll has to come soon.
	rg := startServer(t, rooms(), withCube(func(c *CubeConfig) { c.Hidden = []cube.RFAddress{0x0a0203} }),
		withOptions(Options{PollInterval: 50 * time.Millisecond}))
	rg.kill(0x0a0201)
	_, byID := overview(t, rg.ts)
	d := overviewOf(t, byID[1], "0a0201")
	values := d["config"].(map[string]any)
	_, display := values["display_actual"]
	_, locked := values["locked"]
	if display || locked || d["silent"] != true {
		t.Errorf("without a valid state: %v", d)
	}
	for _, x := range byID[1]["devices"].([]any) {
		if x.(map[string]any)["rf_address"] == "0a0203" {
			t.Errorf("a hidden device: %v", x)
		}
	}
	agrees(t, rg.ts)
}

// A value written and not shown yet is the new one and pending until the
// write's deadline, then what the device shows and unconfirmed: a
// setting, a day, the display and the key lock alike.
func TestConfigOverviewValueOnItsWay(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		within time.Duration
		follow []time.Duration // the re-reads of a written C line, the last its deadline
		state  string
	}{"pending": {time.Hour, nil, "pending"}, "unconfirmed": {100 * time.Millisecond, shortFollow, "unconfirmed"}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ts := startServer(t, confirming(c.within, time.Hour, c.follow...)).ts
			day := `[{"temp":19,"until":"24:00"}]`
			for _, w := range []struct{ path, body string }{
				{"/devices/0a0202/config", `{"eco_temp":15.5,"temp_offset":1}`},
				{"/devices/0a0202/program", `{"monday":` + day + `}`},
				{"/devices/0a0201/config", `{"display_actual":true}`},
				{"/devices/0a0201/lock", `{"locked":true}`},
				{"/devices/0a0203/setpoint", `{"mode":"manual","temp":18}`},
			} {
				if code, out := do(t, ts, "PUT", confirmBase+w.path, w.body); code != 200 {
					t.Fatalf("PUT %s: %d %v", w.path, code, out)
				}
			}
			fields := func(d map[string]any) []string {
				var out []string
				for _, f := range d[c.state].([]any) {
					out = append(out, f.(string))
				}
				return out
			}
			var byID map[int]map[string]any
			testkit.Eventually(t, "the writes "+c.state, func() bool {
				_, byID = overview(t, ts)
				return slices.Equal(fields(overviewOf(t, byID[1], "0a0202")), []string{"eco_temp", "program.monday", "temp_offset"}) &&
					slices.Equal(fields(overviewOf(t, byID[1], "0a0201")), []string{"display_actual", "locked"})
			})
			d := overviewOf(t, byID[1], "0a0202")
			values := d["config"].(map[string]any)
			// Past its deadline a write counts no more, as the writes that
			// follow build on what the device shows again (written).
			eco, offset, set, points := 15.5, 1.0, true, 1
			if c.state == "unconfirmed" {
				eco, offset, set = 15, 0, false
				points = len(overviewOf(t, byID[1], "0a0203")["program"].(map[string]any)["monday"].([]any))
			}
			if values["eco_temp"] != eco || values["temp_offset"] != offset {
				t.Errorf("values: %v", values)
			}
			wall := overviewOf(t, byID[1], "0a0201")["config"].(map[string]any)
			if wall["display_actual"] != set || wall["locked"] != set {
				t.Errorf("display and lock: %v", wall)
			}
			monday := d["program"].(map[string]any)["monday"].([]any)
			if len(monday) != points || (monday[0].(map[string]any)["temp"] == float64(19)) != set {
				t.Errorf("day: %v", monday)
			}
			// A setpoint on its way is none of the answer's values.
			if other := overviewOf(t, byID[1], "0a0203"); len(other["pending"].([]any))+len(other["unconfirmed"].([]any)) != 0 {
				t.Errorf("setpoint: %v", other)
			}
			var program map[string]any
			getJSON(t, ts, "", confirmBase+"/rooms/1/program", &program)
			if byID[1]["program_etag"] != program["etag"] {
				t.Errorf("tag %v, the programme's %v", byID[1]["program_etag"], program["etag"])
			}
		})
	}
}

// A write to a whole room is on its way in the room's value and in every
// device's, while the room's own route still says what the devices store.
func TestConfigOverviewRoomWriteOnItsWay(t *testing.T) {
	t.Parallel()
	rg := startServer(t, confirming(time.Hour, 0, rereading...))
	release := rg.fc.HoldApply()
	t.Cleanup(release)
	putOnTheWay(t, rg, "/rooms/1/config", `{"comfort_temp":23.5}`)
	putOnTheWay(t, rg, "/rooms/1/program", mondayBody)
	_, byID := overview(t, rg.ts)
	value := byID[1]["value"].(map[string]any)
	check := func(where string, comfort any, monday any) {
		t.Helper()
		if comfort != 23.5 || len(monday.([]any)) != 2 || monday.([]any)[0].(map[string]any)["temp"] != 17.5 {
			t.Errorf("%s: comfort %v, Monday %v", where, comfort, monday)
		}
	}
	check("room", value["comfort_temp"], value["program"].(map[string]any)["monday"])
	for _, rf := range []string{"0a0201", "0a0202", "0a0203"} {
		d := overviewOf(t, byID[1], rf)
		check(rf, d["config"].(map[string]any)["comfort_temp"], d["program"].(map[string]any)["monday"])
		if p := d["pending"].([]any); !slices.Contains(p, any("comfort_temp")) || !slices.Contains(p, any("program.monday")) {
			t.Errorf("%s: pending %v", rf, p)
		}
	}
	var room map[string]any
	getJSON(t, rg.ts, "", confirmBase+"/rooms/1/config", &room)
	if room["comfort_temp"] == 23.5 {
		t.Errorf("the room's route counts the write: %v", room)
	}
	release()
	testkit.Eventually(t, "the writes shown", func() bool {
		_, byID = overview(t, rg.ts)
		return !slices.ContainsFunc(byID[1]["devices"].([]any), func(d any) bool { return len(d.(map[string]any)["pending"].([]any)) > 0 })
	})
	agrees(t, rg.ts)
}

// What a repair's re-sent configuration set is on its way as a write is,
// its days too.
func TestConfigOverviewResentOnItsWay(t *testing.T) {
	t.Parallel()
	r := startResend(t)
	t.Cleanup(r.fc.HoldApply())
	_, before := overview(t, r.ts)
	week := func(room map[string]any) any {
		return overviewOf(t, room, copyNew.String())["program"].(map[string]any)["monday"]
	}
	held := week(before[1])
	from := r.lines.Mark()
	if _, code, out := runRepairOf(t, r.ts, confirmBase+resendPath, ""); code != 200 {
		t.Fatalf("the repair: %d %v", code, out)
	}
	sent := sentConfig(t, configLinesSince(r.lines, from))[copyNew]
	_, byID := overview(t, r.ts)
	d := overviewOf(t, byID[1], copyNew.String())
	pending := d["pending"].([]any)
	if !slices.Contains(pending, any("program.monday")) || !slices.Contains(pending, any(cfgComfort)) || len(d["unconfirmed"].([]any)) != 0 {
		t.Errorf("pending %v, unconfirmed %v", pending, d["unconfirmed"])
	}
	if got := d["config"].(map[string]any)[cfgComfort]; got != sent[cfgComfort] {
		t.Errorf("comfort %v, sent %v", got, sent[cfgComfort])
	}
	if reflect.DeepEqual(week(byID[1]), held) {
		t.Errorf("Monday as before the repair: %v", held)
	}
}

// rereading re-reads a written C line for a minute, so that a write held
// back is seen once it is applied and is not judged before.
var rereading = slices.Repeat([]time.Duration{100 * time.Millisecond}, 600)

// ownValues gives each of a C line's settings a value of its own: for a
// radiator thermostat all of them, for a wall thermostat those it holds,
// its offset, window-open temperature and boost after the programme.
func ownValues(raw []byte) {
	copy(raw[rawComfort:], []byte{45, 33, 55, 11}) // 22.5, 16.5, 27.5, 5.5
	if cube.DeviceType(raw[4]) == cube.DeviceWallThermostat {
		// offset 1.5, window 6.5, boost 10 minutes and 70 %
		copy(raw[0x16+cube.WeekProgramSize:], []byte{10, 13, 2<<5 | 14})
		return
	}
	// offset 1.5, window 6.5 for 20 minutes, boost 10 minutes and 70 %,
	// descaling Tuesday 7:00, valve maximum 90 % and offset 25 %
	copy(raw[0x16:], []byte{10, 13, 4, 2<<5 | 14, 3<<5 | 7, 230, 64})
}

// Each thermostat's whole configuration is its C line's, value by value,
// and the display and the key lock are the state's.
func TestConfigOverviewEveryValue(t *testing.T) {
	t.Parallel()
	rg := startServer(t, confirming(time.Hour, 0, rereading...), changeGreeting(func(lines []cube.Message) []cube.Message {
		withConfig(t, lines, 0x0a0201, ownValues)
		withConfig(t, lines, 0x0a0202, ownValues)
		return lines
	}))
	release := rg.fc.HoldApply()
	t.Cleanup(release)
	putOnTheWay(t, rg, "/devices/0a0201/config", `{"display_actual":true}`)
	putOnTheWay(t, rg, "/devices/0a0201/lock", `{"locked":true}`)
	putOnTheWay(t, rg, "/devices/0a0202/lock", `{"locked":true}`)
	snap := rg.s.cubes["keq0000100"].client.Snapshot()
	check := func(when string) {
		t.Helper()
		_, byID := overview(t, rg.ts)
		for rf, c := range map[cube.RFAddress]any{0x0a0201: snap.Config(0x0a0201).Wall, 0x0a0202: snap.Config(0x0a0202).Thermostat} {
			raw, err := json.Marshal(c)
			if err != nil {
				t.Fatal(err)
			}
			var want map[string]any
			json.Unmarshal(raw, &want)
			delete(want, "week_program")
			delete(want, "extra")
			values := map[any]bool{}
			for _, v := range want {
				values[v] = true
			}
			if len(values) != len(want) {
				t.Fatalf("%s: not every value is its own: %v", rf, want)
			}
			want["locked"] = true
			if rf == 0x0a0201 {
				want["display_actual"] = true
			}
			if got := overviewOf(t, byID[1], rf.String())["config"]; !reflect.DeepEqual(got, want) {
				t.Errorf("%s %s: config %v, want %v", rf, when, got, want)
			}
		}
	}
	check("pending")
	release()
	testkit.Eventually(t, "the writes shown", func() bool {
		_, byID := overview(t, rg.ts)
		return len(overviewOf(t, byID[1], "0a0201")["pending"].([]any)) == 0 && len(overviewOf(t, byID[1], "0a0202")["pending"].([]any)) == 0
	})
	check("shown")
}

// A thermostat the Cube marks out of date is silent and out of date.
func TestConfigOverviewOutOfDate(t *testing.T) {
	t.Parallel()
	ts := startServer(t, rooms(), changeGreeting(func(lines []cube.Message) []cube.Message {
		return outOfDate(t, lines, 0x0a0202)
	})).ts
	_, byID := overview(t, ts)
	d := overviewOf(t, byID[1], "0a0202")
	if _, locked := d["config"].(map[string]any)["locked"]; locked || d["silent"] != true || d["out_of_date"] != true {
		t.Errorf("out of date: %v", d)
	}
}

// A room of wall thermostats alone has no value of what only radiator
// thermostats hold, and a room of hidden devices is left out. A device
// that is gone when its turn comes is skipped.
func TestConfigOverviewRoomsLeftOut(t *testing.T) {
	t.Parallel()
	rg := startServer(t, rooms(), withCube(func(c *CubeConfig) {
		c.Hidden = []cube.RFAddress{0x0a0202, 0x0a0203, 0x0a0204, 0x0a0205, 0x0a0206}
	}))
	_, byID := overview(t, rg.ts)
	if _, ok := byID[2]; ok {
		t.Errorf("a room of hidden devices: %v", byID[2])
	}
	value := byID[1]["value"].(map[string]any)
	for _, f := range []string{"window_open_minutes", "decalc_day", "decalc_hour", "max_valve_pct", "valve_offset_pct"} {
		if _, ok := value[f]; ok {
			t.Errorf("a room of a wall thermostat with %s", f)
		}
	}
	if value["boost_minutes"] == nil || value["comfort_temp"] == nil {
		t.Errorf("value: %v", value)
	}
	if d, ok := rg.s.cubes["keq0000100"].overviewDevice(0x0a0999); ok {
		t.Errorf("a device the Cube does not hold: %+v", d)
	}
}

// The overview needs the capability read, and answers as the room's routes
// do for a Cube that has not connected yet.
func TestConfigOverviewRefusals(t *testing.T) {
	t.Parallel()
	t.Run("capability", func(t *testing.T) {
		t.Parallel()
		rg := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
		if code, _ := callAPI(t, rg.ts, "GET", overviewPath, "", ""); code != 401 {
			t.Errorf("without a token: %d", code)
		}
		if code, text := callAPI(t, rg.ts, "GET", overviewPath, userToken(t, rg.s.opts.Store, "viewer", store.RoleViewer), ""); code != 200 {
			t.Errorf("a viewer: %d %s", code, text)
		}
	})
	t.Run("not connected", func(t *testing.T) {
		t.Parallel()
		ts := startServer(t, withCubes(CubeConfig{Serial: "KEQ0000100", Addr: testkit.FreeAddr(t)})).ts
		for _, path := range []string{overviewPath, confirmBase + "/rooms/1/config"} {
			if code, out := do(t, ts, "GET", path, ""); code != 503 || out["code"] != "cube_not_connected_yet" {
				t.Errorf("GET %s: %d %v", path, code, out)
			}
		}
		if code, _ := do(t, ts, "GET", "/api/v1/cubes/KEQ0000999/config", ""); code != 404 {
			t.Errorf("unknown Cube: %d", code)
		}
	})
}
