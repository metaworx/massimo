// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// A room made with its first device (AP NewRoom, Block 1): PUT
// …/devices/{rf} with room_name. No test here waits before it reads the
// lines or the metadata: the request answers once the fake Cube answered
// every line of it, which the fake has received by then.

// metadataLine is the m: line that writes md.
func metadataLine(t *testing.T, md *cube.Metadata) string {
	t.Helper()
	lines, err := cube.WriteMetadataCommands(md)
	if err != nil || len(lines) != 1 {
		t.Fatalf("metadata %v %v", lines, err)
	}
	return lines[0].String()
}

// A listed radiator thermostat, room 2's master, moved into a new room 4
// of the rooms fixture: the move's lines, the in half's one being the
// 0x22, then the metadata with the new room, the device its master, and
// room 2's master settled; no copy, though the body does not say copy:
// false. What the room checks still keep for the id 4, as of a room
// deleted before, is dropped: a setpoint, a held state and the day's
// re-send.
func TestMoveIntoANewRoom(t *testing.T) {
	t.Parallel()
	const moved cube.RFAddress = 0x0a0204
	r := startServer(t, rooms())
	r.rt.intend(4, cube.ModeManual, 5, cube.Until{}, time.Now())
	r.rt.holdReference(4, resend{mode: cube.ModeManual, temp: 5}, time.Now().Add(time.Second))
	d := &r.rt.drift
	d.mu.Lock()
	d.initLocked()
	d.resent[4] = time.Now()
	d.mu.Unlock()
	md := *r.rt.client.Snapshot().Metadata()
	received := cubewatch.Lines(r.fc)
	before := received.Mark()
	code, out := do(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/0a0204", `{"room_name":" Bad "}`)
	if code != 200 || out["room_id"] != float64(4) || out["copied"] != nil {
		t.Fatalf("the move: %d %v", code, out)
	}
	md.Rooms = append(slices.Clone(md.Rooms), cube.RoomMeta{ID: 4, Name: "Bad", RFAddress: moved})
	md.Rooms[1].RFAddress = 0x0a0205
	md.Devices = slices.Clone(md.Devices)
	md.Devices[3].RoomID = 4
	unlink := func(to cube.Target, partner cube.RFAddress) string {
		return linkPartner(to, false, partner, cube.DeviceRadiatorThermostat)
	}
	sameLines(t, received, before, []string{
		"z:1e,G,02",
		cube.CmdSetGroup(moved, 2, true).String(),
		unlink(cube.Target{RFAddress: 0x0a0205, RoomID: 2, Room: true}, moved),
		unlink(direct(moved), 0x0a0205),
		unlink(direct(moved), 0x0a0206),
		"z:1e,G,04", "z:1e,D,0a0204",
		cube.CmdSetGroup(moved, 4, false).String(),
		metadataLine(t, &md),
		"c:0a0204",
	})
	if _, ok := r.rt.intentAfter(4, time.Time{}); ok {
		t.Error("a setpoint kept for the new room's id")
	}
	if held, ok := (&driftRig{rig: r}).heldIn(4); ok {
		t.Errorf("a state held for the new room's id: %+v", held)
	}
	if (&driftRig{rig: r}).dayTaken(4) {
		t.Error("the day's re-send kept as taken for the new room's id")
	}
}

// A wall thermostat that is a new room's first device is its master, and
// the room it leaves gets its first radiator thermostat.
func TestWallThermostatIntoANewRoom(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms())
	if code, out := do(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/0a0201", `{"room_name":"Bad"}`); code != 200 || out["room_id"] != float64(4) {
		t.Fatalf("the move: %d %v", code, out)
	}
	checkMasters(t, r, map[uint8]cube.RFAddress{1: 0x0a0202, 4: 0x0a0201})
}

// An earlier room's setpoint that a member did not show is not sent once
// more into a new room of its id: its re-send counts as superseded. The
// earlier room 4 is gone from the list, its write still open, which the
// test begins as the API's setpoint does (beginConfirm); the deadline is
// the test's (dueNow), and the decision's line ends the wait
// (waitOutcome).
func TestNoResendIntoANewRoom(t *testing.T) {
	t.Parallel()
	r := startDrift(t, nil, resendOptions(time.Hour, 0))
	st := cube.SetTemperature{Mode: cube.ModeManual, Setpoint: 22}
	to := cube.Target{RFAddress: 0x0a0205, RoomID: 4, Room: true}
	w := &confirmWrite{what: writeSetpoint, target: "room:4", room: 4, source: "api", want: setpointWant(st), sent: &roomSetpoint{target: to, st: st}}
	if got := r.rt.beginConfirm(w, []cube.RFAddress{0x0a0205}); got != confirmPending {
		t.Fatalf("the earlier room's write: %s", got)
	}
	if code, out := do(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/0a0204", `{"room_name":"Bad"}`); code != 200 || out["room_id"] != float64(4) {
		t.Fatalf("the move: %d %v", code, out)
	}
	sent := r.lines.Mark()
	r.dueNow(4)
	if ev := r.waitOutcome("not_resent", 1); ev.Summary["why"] != whySuperseded || ev.Summary["target"] != "room:4" {
		t.Fatalf("not re-sent: %+v", ev)
	}
	if got := r.radioSince(sent); len(got) != 0 {
		t.Fatalf("sent: %v", got)
	}
}

// A paired device in no room added into a new room 7 of the copy tests'
// Cube: the add's lines, the link half being the 0x22 alone, then the
// metadata with the new room and the device listed in it under the
// default name. A radiator thermostat is the room's master, a window
// contact leaves it at 000000; neither is copied anything.
func TestAddIntoANewRoom(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name   string
		rf     cube.RFAddress
		typ    cube.DeviceType
		serial string
		listed string
		master cube.RFAddress
	}{
		{"a radiator thermostat", copyNew, cube.DeviceRadiatorThermostat, "TEQ0000001", "Bad radiator thermostat 1", copyNew},
		{"a window contact", copyContact, cube.DeviceShutterContact, "IEQ0000003", "Bad window contact 1", 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, withGreeting(copyGreeting(t)))
			md := *r.rt.client.Snapshot().Metadata()
			received := cubewatch.Lines(r.fc)
			before := received.Mark()
			code, out := do(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/"+c.rf.String(), `{"room_name":"Bad"}`)
			if code != 200 || out["room_id"] != float64(7) || out["copied"] != nil {
				t.Fatalf("the add: %d %v", code, out)
			}
			md.Rooms = append(slices.Clone(md.Rooms), cube.RoomMeta{ID: 7, Name: "Bad", RFAddress: c.master})
			md.Devices = append(slices.Clone(md.Devices), cube.DeviceMeta{Type: c.typ, RFAddress: c.rf, Serial: c.serial, Name: c.listed, RoomID: 7})
			sameLines(t, received, before, []string{
				"z:1e,G,07", "z:1e,D," + c.rf.String(),
				cube.CmdSetGroup(c.rf, 7, false).String(),
				metadataLine(t, &md),
				"c:" + c.rf.String(),
			})
		})
	}
}

// roomsUpTo lists empty rooms from 4 to last beside the rooms fixture's
// three.
func roomsUpTo(last int) func(t *testing.T, greeting []cube.Message) {
	return func(t *testing.T, greeting []cube.Message) {
		withMetadata(t, greeting, func(md *cube.Metadata) {
			for id := 4; id <= last; id++ {
				md.Rooms = append(md.Rooms, cube.RoomMeta{ID: uint8(id), Name: "x"})
			}
		})
	}
}

// The new room's id is the lowest from 1 to 254 that no listed room, no
// device's entry and no C line names (D2-A, D5-A), over the rooms
// fixture: a listed room without a device takes its id by the room list
// alone; a room of hidden devices alone takes its id too, and the hidden
// device's entry stays as it is.
func TestNewRoomID(t *testing.T) {
	t.Parallel()
	const sensor cube.RFAddress = 0x0a0207 // room 3's only device
	for _, c := range []struct {
		name   string
		change func(t *testing.T, greeting []cube.Message)
		hidden []cube.RFAddress
		want   uint8
	}{
		{"a gap", func(t *testing.T, g []cube.Message) {
			withMetadata(t, g, func(md *cube.Metadata) {
				md.Rooms[2].ID = 5
				md.Devices[6].RoomID = 5
			})
			withConfigRoom(t, g, sensor, 5)
		}, nil, 3},
		{"a listed room without a device", roomsUpTo(4), nil, 5},
		{"a room of hidden devices alone", nil, []cube.RFAddress{sensor}, 4},
		{"the last id", roomsUpTo(253), nil, 254},
		{"a C line's room that the list lacks", func(t *testing.T, g []cube.Message) { withConfigRoom(t, g, 0x0a0205, 4) }, nil, 5},
		{"a device entry's room that the list lacks", func(t *testing.T, g []cube.Message) {
			listIn(t, g, 0x0a0205, cube.DeviceRadiatorThermostat, "MEQ0000205", 4)
		}, nil, 5},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, rooms(), withFake(func(fc *fakecube.Server) {
				if c.change != nil {
					c.change(t, fc.Greeting)
				}
			}))
			r.rt.setConfig(func(cfg *CubeConfig) { cfg.Hidden = c.hidden })
			code, out := do(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/0a0204", `{"room_name":"Bad"}`)
			if code != 200 || out["room_id"] != float64(c.want) {
				t.Fatalf("%d %v, want room %d", code, out, c.want)
			}
			md := r.rt.client.Snapshot().Metadata()
			for _, rf := range c.hidden {
				if !slices.ContainsFunc(md.Devices, func(d cube.DeviceMeta) bool { return d.RFAddress == rf && d.RoomID == 3 }) {
					t.Errorf("the hidden device %s left room 3: %+v", rf, md.Devices)
				}
			}
		})
	}
}

// What makes no room is refused before anything is sent: room_id beside
// room_name, a name that is empty or too long, a token without structure.
func TestNewRoomRefused(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), withOptions(storeOptions(t, t.TempDir(), "secret")))
	st := r.s.opts.Store
	st.AddRole(t.Context(), store.Role{Key: "namer", Capabilities: []string{"read", "rename"}}, 0)
	namer := userToken(t, st, "namer", "namer")
	received := cubewatch.Lines(r.fc)
	before := received.Mark()
	const path = "/api/v1/cubes/KEQ0000100/devices/0a0204"
	for _, c := range []struct {
		token, body  string
		status       int
		code, params string
		text         string
	}{
		{"secret", `{"room_id":1,"room_name":"Bad"}`, 400, "", "", `body must have "room_id" or "room_name", not both`},
		{"secret", `{"room_name":"  "}`, 400, "name_empty", "", "name must not be empty"},
		{"secret", `{"room_name":"` + strings.Repeat("x", maxNameBytes+1) + `"}`, 400, "name_too_long", `{"max":32}`, "name must be valid text of at most 32 bytes"},
		{namer, `{"room_name":"Bad"}`, 403, "capability_required", `{"capability":"structure"}`, `capability "structure" required`},
	} {
		if code, text := callAPI(t, r.ts, "PUT", path, c.token, c.body); !isRefusal(code, text, c.status, c.code, c.params, c.text) {
			t.Errorf("%s: %d %s", c.body, code, text)
		}
	}
	if got := received.Since(before, cubewatch.Except('l')); len(got) != 0 {
		t.Fatalf("sent for a refusal: %v", cubewatch.Strings(got))
	}
}

// A Cube whose list takes every id from 1 to 254 has none for a new
// room: room_ids_full, nothing sent.
func TestNewRoomNoFreeID(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), withFake(func(fc *fakecube.Server) { roomsUpTo(254)(t, fc.Greeting) }))
	received := cubewatch.Lines(r.fc)
	before := received.Mark()
	code, text := callAPI(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/0a0204", "", `{"room_name":"Bad"}`)
	if !isRefusal(code, text, 409, "room_ids_full", "", "no room id from 1 to 254 is free for a new room") {
		t.Errorf("%d %s", code, text)
	}
	if got := received.Since(before, cubewatch.Except('l')); len(got) != 0 {
		t.Fatalf("sent for a refusal: %v", cubewatch.Strings(got))
	}
}
