// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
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
		for _, k := range []string{"source", "etag", "pending", "program_consistent"} {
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
	rg := startServer(t, rooms(), withCube(func(c *CubeConfig) { c.Hidden = []cube.RFAddress{0x0a0203} }))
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

// A value written and not yet in the C line shows as written and pending
// until the write's deadline, then unconfirmed; the room's value stays
// what the room's configuration route says.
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
			// Past its deadline a configuration write counts no more, as
			// the writes that follow build on the C line again (written);
			// a programme counts as written for longer (programOf).
			eco, offset := 15.5, 1.0
			if c.state == "unconfirmed" {
				eco, offset = 15, 0
			}
			if values["eco_temp"] != eco || values["temp_offset"] != offset {
				t.Errorf("written values: %v", values)
			}
			monday := d["program"].(map[string]any)["monday"].([]any)
			if len(monday) != 1 || monday[0].(map[string]any)["temp"] != float64(19) {
				t.Errorf("written day: %v", monday)
			}
			// A setpoint on its way is none of the answer's values.
			if other := overviewOf(t, byID[1], "0a0203"); len(other["pending"].([]any))+len(other["unconfirmed"].([]any)) != 0 {
				t.Errorf("setpoint: %v", other)
			}
			var room map[string]any
			getJSON(t, ts, "", confirmBase+"/rooms/1/config", &room)
			if got := byID[1]["value"].(map[string]any)["eco_temp"]; got != room["eco_temp"] || got == 15.5 {
				t.Errorf("room's eco %v, its configuration %v", got, room["eco_temp"])
			}
			var program map[string]any
			getJSON(t, ts, "", confirmBase+"/rooms/1/program", &program)
			if byID[1]["program_etag"] != program["etag"] {
				t.Errorf("tag %v, the programme's %v", byID[1]["program_etag"], program["etag"])
			}
		})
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
