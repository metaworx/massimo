// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package view

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// silentDevice is the only device of room 6 in the fixture. The fixture
// was recorded right after a Cube restart: no device has reported yet.
const silentDevice cube.RFAddress = 0x0a010d

// reportedLine is an L line in which silentDevice reports: manual,
// 21 °C, valve 0 %.
var reportedLine = cube.Message{Type: 'L', Data: base64.StdEncoding.EncodeToString([]byte{0x0b, 0x0a, 0x01, 0x0d, 0x09, 0x12, 0x01, 0x00, 42, 0, 0, 0})}

func snapshot(t *testing.T, extra ...cube.Message) *cubelan.Snapshot {
	t.Helper()
	lines := cubewatch.Greeting(t)
	lines = append(lines, extra...)
	snap, err := cubelan.SnapshotFromLines(lines)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

func TestRoomsAndReady(t *testing.T) {
	snap := snapshot(t)
	rooms := Rooms(snap, nil, Staleness{})
	if len(rooms) != 6 {
		t.Fatalf("rooms %d", len(rooms))
	}
	for _, r := range rooms {
		if r.Ready || len(r.Devices) == 0 {
			t.Errorf("room %d ready %v with %d devices", r.ID, r.Ready, len(r.Devices))
		}
		for _, d := range r.Devices {
			if d.RoomID != r.ID || d.Unlisted || d.Reported != (d.State != nil) {
				t.Errorf("room %d device %+v", r.ID, d)
			}
		}
	}
	if s := Silent(snap, 6, nil); len(s) != 1 || s[0] != silentDevice {
		t.Fatalf("silent %v", s)
	}
	if s := Silent(snap, 6, Set([]cube.RFAddress{silentDevice})); len(s) != 0 {
		t.Fatalf("hidden device counted as silent: %v", s)
	}
	snap = snapshot(t, reportedLine)
	for _, r := range Rooms(snap, nil, Staleness{}) {
		if r.Ready != (r.ID == 6) {
			t.Errorf("after the report: room %d ready %v", r.ID, r.Ready)
		}
		if r.ID == 6 && (r.Devices[0].State == nil || r.Devices[0].State.Setpoint == nil || *r.Devices[0].State.Setpoint != 21) {
			t.Errorf("room 6 state %+v", r.Devices[0].State)
		}
	}
}

func TestHiddenRoomsAndDevices(t *testing.T) {
	snap := snapshot(t)
	md := snap.Metadata()
	h := NewHidden([]cube.RFAddress{silentDevice}, md, false)
	if !h.Rooms(md)[6] || len(h.Rooms(md)) != 1 {
		t.Fatalf("hidden rooms %v", h.Rooms(md))
	}
	if _, ok := h.Room(md, 6); ok {
		t.Fatal("room 6 visible")
	}
	if _, ok := h.Room(md, 1); !ok {
		t.Fatal("room 1 not visible")
	}
	rooms, devices := Counts(snap, h)
	allRooms, allDevices := Counts(snap, nil)
	if rooms != allRooms-1 || devices != allDevices-1 {
		t.Fatalf("counts %d/%d of %d/%d", rooms, devices, allRooms, allDevices)
	}
	for _, d := range Devices(snap, h, Staleness{}) {
		if d.RFAddress == silentDevice.String() {
			t.Fatal("hidden device listed")
		}
		if d.Type == cube.DeviceCube {
			t.Fatal("the cube itself listed")
		}
	}
	for _, r := range Rooms(snap, h, Staleness{}) {
		if r.ID == 6 {
			t.Fatal("hidden room listed")
		}
	}
}

func TestRoom255IsHidden(t *testing.T) {
	md := &cube.Metadata{
		Rooms:   []cube.RoomMeta{{ID: 1, Name: "a"}, {ID: cube.HiddenRoom, Name: "parked"}},
		Devices: []cube.DeviceMeta{{RFAddress: 0x000001, RoomID: 1}, {RFAddress: 0x000002, RoomID: cube.HiddenRoom}},
	}
	h := NewHidden(nil, md, false)
	if !h[0x000002] || h[0x000001] {
		t.Fatalf("hidden %v", h)
	}
	if v := h.VisibleRooms(md); len(v) != 1 || v[0].ID != 1 {
		t.Fatalf("visible %v", v)
	}
	if h := NewHidden([]cube.RFAddress{0x000001}, md, true); len(h) != 0 {
		t.Fatalf("show: hidden %v", h)
	}
}

func TestPending(t *testing.T) {
	snap := snapshot(t)
	if n := Pending(snap, cubelan.Budget{}); n != 0 {
		t.Fatalf("pending from the greeting %d", n)
	}
	b := cubelan.Budget{FreeMemorySlots: 47, MaxSlots: 50}
	b.UpdatedAt = b.UpdatedAt.AddDate(2026, 0, 0)
	if n := Pending(snap, b); n != 3 {
		t.Fatalf("pending %d", n)
	}
	// No slot free: all 50 are in use.
	b.FreeMemorySlots = 0
	if n := Pending(snap, b); n != 50 {
		t.Fatalf("pending with no slot free %d", n)
	}
}

func TestAgesAndStale(t *testing.T) {
	t0 := time.Date(2026, 11, 5, 8, 0, 0, 0, time.UTC)
	lines := cubewatch.Greeting(t)
	snap, err := cubelan.SnapshotFromLines(nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range append(lines, reportedLine) {
		snap.Apply(m, t0)
	}
	defer func() { now = time.Now }()
	now = func() time.Time { return t0.Add(time.Hour) }
	d := DeviceOf(snap, silentDevice, Staleness{})
	if d.LastSeen == nil || !d.LastSeen.Equal(t0) || d.Stale || !d.Received["setpoint"].Equal(t0) || !d.Received["valve_pct"].Equal(t0) {
		t.Fatalf("device %+v", d)
	}
	// Devices without state have no times.
	if d := DeviceOf(snap, 0x0a010a, Staleness{}); d.LastSeen != nil || d.Received != nil || d.Stale {
		t.Fatalf("unreported device %+v", d)
	}
	// A radiator thermostat goes stale only after 50 h, not after a wall
	// thermostat's 24 h: an idle one changes its entry once a day and not
	// on its decalcification day.
	now = func() time.Time { return t0.Add(StaleAfterWall + time.Hour) }
	if d := DeviceOf(snap, silentDevice, Staleness{}); d.Stale {
		t.Fatal("a radiator thermostat stale after the wall thermostats' threshold")
	}
	if d := DeviceOf(snap, silentDevice, Staleness{Radiator: StaleAfterWall}); !d.Stale {
		t.Fatal("the radiator thermostats' threshold given is not used")
	}
	now = func() time.Time { return t0.Add(StaleAfter + time.Minute) }
	if d := DeviceOf(snap, silentDevice, Staleness{}); !d.Stale {
		t.Fatal("not stale after StaleAfter")
	}
	for _, r := range Rooms(snap, nil, Staleness{}) {
		if r.Stale != (r.ID == 6) {
			t.Errorf("room %d stale %v", r.ID, r.Stale)
		}
	}
}

func TestChanges(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	b := func(v bool) *bool { return &v }
	before := &State{Mode: cube.ModeAuto, Setpoint: f(18), ActualTemp: f(19.9), WindowOpen: b(false)}
	after := &State{Mode: cube.ModeManual, Setpoint: f(21), WindowOpen: b(true)}
	c := Changes(before, after)
	want := map[string]Change{
		"mode":        {From: "auto", To: "manual"},
		"setpoint":    {From: 18.0, To: 21.0},
		"actual_temp": {From: 19.9, To: nil},
		"window_open": {From: false, To: true},
	}
	if len(c) != len(want) {
		t.Fatalf("changes %v", c)
	}
	for k, w := range want {
		if !sameValue(c[k], w) {
			t.Errorf("%s: %v, want %v", k, c[k], w)
		}
	}
	if c := Changes(after, after); c != nil {
		t.Fatalf("no change gave %v", c)
	}
	if c := Changes(nil, after); !sameValue(c["reported"], Change{From: false, To: true}) || !sameValue(c["mode"], Change{From: nil, To: "manual"}) {
		t.Fatalf("first report %v", c)
	}
	if c := Changes(after, nil); len(c) != 1+len(stateFields(after)) || !sameValue(c["reported"], Change{From: true, To: false}) {
		t.Fatalf("state lost %v", c)
	}
}

// A thermostat in a boost says the mode it had before it, where the
// server saw the boost begin; no device says one outside a boost, and no
// virtual wall thermostat at all (AP SetpointModes v1.0, Block 2).
func TestModeBeforeBoost(t *testing.T) {
	// reportedLine, silentDevice's manual report, with the boost's mode.
	raw, err := base64.StdEncoding.DecodeString(reportedLine.Data)
	if err != nil {
		t.Fatal(err)
	}
	raw[6] = byte(cube.ModeBoost)
	boost := cube.Message{Type: 'L', Data: base64.StdEncoding.EncodeToString(raw)}
	fields := func(d Device) map[string]any {
		t.Helper()
		out, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(out, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	for name, c := range map[string]struct {
		lines []cube.Message
		want  any
	}{
		"a boost from manual": {[]cube.Message{reportedLine, boost}, "manual"},
		"a boost seen first":  {[]cube.Message{boost}, nil},
		"after the boost":     {[]cube.Message{reportedLine, boost, reportedLine}, nil},
	} {
		snap := snapshot(t, c.lines...)
		d := DeviceOf(snap, silentDevice, Staleness{})
		if got := fields(d)["mode_before_boost"]; got != c.want {
			t.Errorf("%s: mode_before_boost %v, want %v", name, got, c.want)
		}
		v := RoomThermostat(cube.RoomMeta{ID: d.RoomID}, []Device{d}, RoomInfo{}, 1)
		if got, ok := fields(v)["mode_before_boost"]; ok || v.State == nil {
			t.Errorf("%s: the virtual wall thermostat %v, mode_before_boost %v", name, v.State, got)
		}
	}
}

// Each type has its threshold, the defaults where none is given.
func TestStalenessByType(t *testing.T) {
	var s Staleness
	if s.after(cube.DeviceRadiatorThermostat) != 50*time.Hour || s.after(cube.DeviceWallThermostat) != 24*time.Hour {
		t.Fatalf("defaults %v %v", s.after(cube.DeviceRadiatorThermostat), s.after(cube.DeviceWallThermostat))
	}
	s = Staleness{Radiator: time.Hour, Wall: 2 * time.Hour}
	if s.after(cube.DeviceRadiatorThermostatPlus) != time.Hour || s.after(cube.DeviceWallThermostat) != 2*time.Hour {
		t.Fatalf("given %v %v", s.after(cube.DeviceRadiatorThermostatPlus), s.after(cube.DeviceWallThermostat))
	}
}

// A thermostat's entry carries its comfort and eco temperatures from its
// C line, a radiator thermostat's and a wall thermostat's alike, by the
// API's names; another device and a device without a C line carry none
// (AP RoomMajority, D13-A).
func TestPresetTemperatures(t *testing.T) {
	// The fixture has radiator thermostats alone: silentDevice's C line,
	// made a wall thermostat's with comfort 19 °C and eco 16.5 °C.
	line, ok := snapshot(t).ConfigLine(silentDevice)
	if !ok {
		t.Fatal("no C line of the silent device")
	}
	raw, err := base64.StdEncoding.DecodeString(line.Data[strings.Index(line.Data, ",")+1:])
	if err != nil {
		t.Fatal(err)
	}
	raw[4], raw[0x12], raw[0x13] = byte(cube.DeviceWallThermostat), 38, 33
	wall := cube.Message{Type: 'C', Data: silentDevice.String() + "," + base64.StdEncoding.EncodeToString(raw)}
	snap := snapshot(t, reportedLine, wall)
	if c := snap.Config(silentDevice); c == nil || c.Wall == nil || c.Wall.ComfortTemp != 19 || c.Wall.EcoTemp != 16.5 {
		t.Fatalf("the wall thermostat's configuration %+v", c)
	}
	kinds := map[cube.DeviceType]int{}
	for _, d := range Devices(snap, nil, Staleness{}) {
		rf, err := cube.ParseRFAddress(d.RFAddress)
		if err != nil {
			t.Fatal(err)
		}
		c := snap.Config(rf)
		raw, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]any
		if err := json.Unmarshal(raw, &fields); err != nil {
			t.Fatal(err)
		}
		var comfort, eco float64
		switch {
		case c != nil && c.Thermostat != nil:
			comfort, eco = c.Thermostat.ComfortTemp, c.Thermostat.EcoTemp
		case c != nil && c.Wall != nil:
			comfort, eco = c.Wall.ComfortTemp, c.Wall.EcoTemp
		default:
			if _, ok := fields["comfort_temp"]; ok {
				t.Errorf("%s (%s): comfort_temp %v without a thermostat's configuration", d.RFAddress, d.Type, fields["comfort_temp"])
			}
			if _, ok := fields["eco_temp"]; ok {
				t.Errorf("%s (%s): eco_temp %v without a thermostat's configuration", d.RFAddress, d.Type, fields["eco_temp"])
			}
			continue
		}
		kinds[d.Type]++
		if comfort == 0 || eco == 0 {
			t.Fatalf("%s: the fixture's configuration has comfort %v, eco %v", d.RFAddress, comfort, eco)
		}
		if fields["comfort_temp"] != comfort || fields["eco_temp"] != eco {
			t.Errorf("%s (%s): comfort_temp %v, eco_temp %v, want %v and %v from its C line", d.RFAddress, d.Type, fields["comfort_temp"], fields["eco_temp"], comfort, eco)
		}
	}
	if kinds[cube.DeviceRadiatorThermostat]+kinds[cube.DeviceRadiatorThermostatPlus] == 0 || kinds[cube.DeviceWallThermostat] == 0 {
		t.Fatalf("the fixture's thermostats by type %v: a radiator and a wall thermostat wanted", kinds)
	}
	// The rooms' lists carry the same entries.
	for _, r := range Rooms(snap, nil, Staleness{}) {
		for _, d := range r.Devices {
			if d.Type.IsThermostat() && (d.ComfortTemp == nil || d.EcoTemp == nil) {
				t.Errorf("room %d: thermostat %s without its temperatures", r.ID, d.RFAddress)
			}
		}
	}
}

// Answers counts a device the Cube holds a valid state for as answering,
// and one with no state, out of date or with a link error as silent; a
// hidden device is in neither, and the virtual wall thermostats, which the
// server computes and the Cube does not list, are not counted (AP
// ClockWakeup v1.3, D19-D).
func TestAnswers(t *testing.T) {
	t.Parallel()
	entry := func(f1, f2 byte) cube.Message {
		return cube.Message{Type: 'L', Data: base64.StdEncoding.EncodeToString([]byte{0x0b, 0x0a, 0x01, 0x0d, 0x09, f1, f2, 0x00, 42, 0, 0, 0})}
	}
	base := snapshot(t)
	_, all := Counts(base, nil)
	for _, c := range []struct {
		name      string
		line      *cube.Message
		answering int
	}{
		{"none reported", nil, 0},
		{"reported", &reportedLine, 1},
		{"out of date", new(entry(0x02, 0x01)), 0},
		{"a link error", new(entry(0x12, 0x41)), 0},
		{"no state", new(entry(0x00, 0x00)), 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var snap *cubelan.Snapshot
			if c.line == nil {
				snap = snapshot(t)
			} else {
				snap = snapshot(t, *c.line)
			}
			answering, silent := Answers(snap, nil)
			if answering != c.answering || silent != all-c.answering {
				t.Fatalf("%d answering and %d silent, want %d and %d", answering, silent, c.answering, all-c.answering)
			}
		})
	}
	t.Run("hidden", func(t *testing.T) {
		t.Parallel()
		snap := snapshot(t, reportedLine)
		h := NewHidden([]cube.RFAddress{silentDevice}, snap.Metadata(), false)
		if answering, silent := Answers(snap, h); answering != 0 || silent != all-1 {
			t.Fatalf("%d answering and %d silent, want 0 and %d", answering, silent, all-1)
		}
	})
	t.Run("virtual wall thermostats", func(t *testing.T) {
		t.Parallel()
		snap := snapshot(t, reportedLine)
		answering, silent := Answers(snap, nil)
		listed := DevicesOf(snap, nil, Staleness{}, KindDefault, nil)
		virtual := 0
		for _, d := range listed {
			if d.Virtual {
				virtual++
			}
		}
		if virtual == 0 || answering+silent != all || len(listed) != all+virtual {
			t.Fatalf("%d answering and %d silent of %d listed devices with %d virtual: want %d", answering, silent, len(listed), virtual, all)
		}
	})
}
