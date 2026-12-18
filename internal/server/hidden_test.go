// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/view"
)

// In the fixture 0a010d is the only device of room 6.
func TestHiddenDevicesInvisible(t *testing.T) {
	t.Parallel()
	r := startServer(t, withCube(func(c *CubeConfig) { c.Hidden = []cube.RFAddress{0x0a010d} }))
	fc, ts := r.fc, r.ts
	var c cubeView
	testkit.Within(5*time.Second, func() bool {
		return getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100", &c) == 200 && c.Connected
	})
	if !c.Connected || c.Rooms != 5 || c.Devices != 5 || len(c.RoomList) != 5 {
		t.Fatalf("cube %+v", c)
	}
	var devs []view.Device
	getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/devices?devices=real", &devs)
	for _, d := range devs {
		if d.RFAddress == "0a010d" {
			t.Fatal("hidden device listed")
		}
	}
	if len(devs) != 5 {
		t.Fatalf("devices %d", len(devs))
	}
	var rooms []view.Room
	getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/rooms", &rooms)
	for _, r := range rooms {
		if r.ID == 6 {
			t.Fatal("hidden room listed")
		}
	}
	if getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/devices/0a010d", nil) != 404 {
		t.Fatal("hidden device not 404")
	}
	for _, c := range []struct{ path, body string }{
		{"/api/v1/cubes/KEQ0000100/devices/0a010d/setpoint", `{"mode":"auto"}`},
		{"/api/v1/cubes/KEQ0000100/devices/0a010d/lock", `{"locked":false}`},
		{"/api/v1/cubes/KEQ0000100/rooms/6/setpoint", `{"mode":"auto"}`},
	} {
		if code, _ := do(t, ts, "PUT", c.path, c.body); code != 404 {
			t.Fatalf("%s: %d, want 404", c.path, code)
		}
	}
	if got := cubewatch.Lines(fc).Since(0, cubewatch.Except('l')); len(got) != 0 {
		t.Fatalf("commands reached the cube: %v", got)
	}
	code, text := callAPI(t, ts, "GET", "/api/v1/cubes/KEQ0000100/backup?format=json", "", "")
	if code != 200 || strings.Contains(text, `"rf_address": "0a010d"`) {
		t.Fatalf("backup %d lists the hidden device", code)
	}
}

// With ShowHidden the listed devices are shown too.
func TestShowHiddenShowsListedDevices(t *testing.T) {
	t.Parallel()
	ts := startServer(t, withOptions(Options{ShowHidden: true}), withCube(func(c *CubeConfig) { c.Hidden = []cube.RFAddress{0x0a010d} })).ts
	if !testkit.Within(5*time.Second, func() bool {
		return getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/devices/0a010d", nil) == 200
	}) {
		t.Fatal("listed device hidden despite ShowHidden")
	}
}
