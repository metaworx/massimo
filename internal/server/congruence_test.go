// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The Cube's C lines against its metadata (AP RadioHealth v1.2, Block 7):
// each finding warned of once, marked on its device and its rooms and
// cleared when the two agree again; a room master's warned again once
// read; the members of a room whose programme or temperatures differ, and
// their warnings while a write to the room is on its way; the hidden, the
// parked and the device of Massimo's own structure change left out; the
// log's findings taken at the start.

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/roomorder"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/view"
)

// fixtureLines is the fixture's greeting with its metadata and its C
// lines decoded, for a test to change before it greets with them.
type fixtureLines struct {
	t      *testing.T
	lines  []cube.Message // the fixture's, in order
	md     *cube.Metadata
	raws   map[cube.RFAddress][]byte
	order  []cube.RFAddress
	states map[cube.RFAddress]float64 // valid states given (live)
}

func loadFixtureLines(t *testing.T) *fixtureLines {
	t.Helper()
	lines := recorded(t)
	f := &fixtureLines{t: t, lines: lines, raws: map[cube.RFAddress][]byte{}}
	for _, g := range lines {
		switch g.Type {
		case 'M':
			p, err := cube.ParseMetadataPart(g.Data)
			if err != nil {
				t.Fatal(err)
			}
			if f.md, err = cube.ParseMetadata([]cube.MetadataPart{p}); err != nil {
				t.Fatal(err)
			}
		case 'C':
			rf, err := cube.ParseRFAddress(g.Data[:6])
			if err != nil {
				t.Fatal(err)
			}
			f.raws[rf] = rawConfig(t, lines, rf)
			f.order = append(f.order, rf)
		}
	}
	return f
}

// setRoom puts a device's C line into room.
func (f *fixtureLines) setRoom(rf cube.RFAddress, room uint8) { f.raws[rf][5] = room }

// addConfig adds a C line for rf, a copy of from's, in room.
func (f *fixtureLines) addConfig(rf, from cube.RFAddress, room uint8, serial string) {
	raw := append([]byte(nil), f.raws[from]...)
	b := rf.Bytes()
	copy(raw[1:4], b[:])
	raw[5] = room
	copy(raw[8:18], serial)
	f.raws[rf] = raw
	f.order = append(f.order, rf)
}

// dropConfig takes a device's C line out of the greeting; its L entry
// stays.
func (f *fixtureLines) dropConfig(rf cube.RFAddress) {
	f.order = slices.DeleteFunc(f.order, func(x cube.RFAddress) bool { return x == rf })
}

// list adds a device to the metadata.
func (f *fixtureLines) list(rf cube.RFAddress, typ cube.DeviceType, room uint8, serial, name string) {
	f.md.Devices = append(f.md.Devices, cube.DeviceMeta{Type: typ, RFAddress: rf, Serial: serial, Name: name, RoomID: room})
}

// listed is a device's metadata entry.
func (f *fixtureLines) listed(rf cube.RFAddress) *cube.DeviceMeta {
	for i := range f.md.Devices {
		if f.md.Devices[i].RFAddress == rf {
			return &f.md.Devices[i]
		}
	}
	f.t.Fatalf("%s not listed", rf)
	return nil
}

// master names a room's master in the metadata.
func (f *fixtureLines) master(room uint8, rf cube.RFAddress) {
	for i := range f.md.Rooms {
		if f.md.Rooms[i].ID == room {
			f.md.Rooms[i].RFAddress = rf
			return
		}
	}
	f.t.Fatalf("no room %d", room)
}

// live gives devices a valid state, in auto at 21 °C: the recorded
// fixture's devices hold none, as after a restart of the Cube, and a
// room's configuration is decided over those that hold one
// (RoomMajority.D9).
func (f *fixtureLines) live(rfs ...cube.RFAddress) {
	if f.states == nil {
		f.states = map[cube.RFAddress]float64{}
	}
	for _, rf := range rfs {
		f.states[rf] = 21
	}
}

// greeting is the greeting with the changes.
func (f *fixtureLines) greeting() []cube.Message {
	var out []cube.Message
	cs := false
	for _, g := range f.lines {
		switch g.Type {
		case 'M':
			enc, err := f.md.Encode()
			if err != nil {
				f.t.Fatal(err)
			}
			out = append(out, cube.Message{Type: 'M', Data: "00,01," + base64.StdEncoding.EncodeToString(enc)})
		case 'C':
			if !cs {
				cs = true
				for _, rf := range f.order {
					out = append(out, cube.Message{Type: 'C', Data: rf.String() + "," + base64.StdEncoding.EncodeToString(f.raws[rf])})
				}
			}
		default:
			out = append(out, g)
		}
	}
	if len(f.states) > 0 {
		out = withValidStates(f.t, out, f.states)
	}
	return out
}

// The fixture's rooms and devices: room 1 Wohnzimmer (0a010a), 2 Büro
// (0a0109), 3 Küche (0a0108), 4 Kind 2 (0a010b), 5 Kind 1 (0a010c),
// 6 Schlafzimmer (0a010d), each its radiator thermostat its master.

// mismatchCube is a server with a store and the owner's token over a
// fake Cube, its checks on a clock the test moves.
type mismatchCube struct {
	*rig
	clock *testkit.Clock
}

const mismatchToken = "secret"

func startMismatchCube(t *testing.T, greeting []cube.Message, cfg func(*CubeConfig), seed func(st *store.Store, cubeID int64), more ...startOpt) *mismatchCube {
	t.Helper()
	clock := testkit.NewClock(time.Date(2026, 11, 15, 8, 0, 0, 0, time.UTC))
	opts := []startOpt{withGreeting(greeting), stored(), withOptions(Options{Token: mismatchToken, checkClock: clock.Now})}
	if cfg != nil {
		opts = append(opts, withCube(cfg))
	}
	if seed != nil {
		opts = append(opts, seedStore(seed))
	}
	c := &mismatchCube{rig: startServer(t, append(opts, more...)...), clock: clock}
	c.waitChecks(t, 1) // the first greeting's
	return c
}

// checks is how many checks the server ran.
func (c *mismatchCube) checks() int {
	cg := &c.rt.cong
	cg.mu.Lock()
	defer cg.mu.Unlock()
	return cg.checks
}

func (c *mismatchCube) waitChecks(t *testing.T, n int) {
	t.Helper()
	testkit.Eventually(t, fmt.Sprintf("check %d", n), func() bool { return c.checks() >= n })
}

// greet makes the server read greeting and waits until the pump has
// handled its lines and the check they run, so that what the test reads
// next is what that check made of the greeting. A greeting can run two
// checks, one at a state that gained or lost its report and one at the
// connected line; the pump runs them after the client has read the whole
// greeting, and a check of the greeting before may still be running while
// this one is read. The count n is taken once the pump has handled what
// came before, so that a check of the greeting before, which judged the
// snapshot as it was then, is not taken for this greeting's, and the wait
// for the pump is the one that tells the greeting's checks are over
// (docs/testing.md, "The pump").
func (c *mismatchCube) greet(t *testing.T, greeting []cube.Message) {
	t.Helper()
	c.rt.pumpSync(t)
	n := c.checks()
	c.fc.SetGreeting(greeting)
	if res := c.rt.queue.Enqueue(engine.Command{Key: "refresh", Reconnect: true}).Wait(context.Background()); res.Err != nil {
		t.Fatal(res.Err)
	}
	c.rt.pumpSync(t)
	c.waitChecks(t, n+1)
}

// events are the Cube's mismatch events, oldest first.
func (c *mismatchCube) events(t *testing.T) []event {
	t.Helper()
	var evs []event
	getJSON(t, c.ts, mismatchToken, "/api/v1/cubes/KEQ0000100/log?level=debug&limit=500&kind=mismatch", &evs)
	return evs
}

// event is the newest mismatch event of finding and device in state;
// nil for none.
func (c *mismatchCube) event(t *testing.T, finding, device, state string) *event {
	t.Helper()
	evs := c.events(t)
	for i := len(evs) - 1; i >= 0; i-- {
		if s := evs[i].Summary; s["finding"] == finding && evs[i].Device == device && s["state"] == state {
			return &evs[i]
		}
	}
	return nil
}

// device is a device's view in GET …/devices/{rf}, and the same in GET
// …/devices, where a device the metadata alone lists is.
func (c *mismatchCube) device(t *testing.T, rf string) view.Device {
	t.Helper()
	var devs []view.Device
	getJSON(t, c.ts, mismatchToken, "/api/v1/cubes/KEQ0000100/devices?devices=real", &devs)
	i := slices.IndexFunc(devs, func(d view.Device) bool { return d.RFAddress == rf })
	if i < 0 {
		t.Fatalf("no device %s in %+v", rf, devs)
	}
	var d view.Device
	if code := getJSON(t, c.ts, mismatchToken, "/api/v1/cubes/KEQ0000100/devices/"+rf, &d); code == 200 && !slices.Equal(keys(d.Mismatches), keys(devs[i].Mismatches)) {
		t.Fatalf("device %s: %+v, in the list %+v", rf, d.Mismatches, devs[i].Mismatches)
	}
	return devs[i]
}

// keys are the keys of a list of mismatches.
func keys(ms []view.Mismatch) []string {
	var out []string
	for _, m := range ms {
		out = append(out, m.Key())
	}
	return out
}

// room is a room's view in GET …/rooms.
func (c *mismatchCube) room(t *testing.T, id uint8) view.Room {
	t.Helper()
	var rooms []view.Room
	getJSON(t, c.ts, mismatchToken, "/api/v1/cubes/KEQ0000100/rooms", &rooms)
	for _, r := range rooms {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("no room %d in %+v", id, rooms)
	return view.Room{}
}

// has reports whether a list holds a finding of a device.
func has(ms []view.Mismatch, finding, device string) bool {
	return slices.ContainsFunc(ms, func(m view.Mismatch) bool { return m.Finding == finding && m.Device == device })
}

// alerted reports whether GET /api/v1/log/alerts has a mismatch alert of
// the device.
func (c *mismatchCube) alerted(t *testing.T, device string) bool {
	t.Helper()
	var v logAlertsView
	getJSON(t, c.ts, mismatchToken, "/api/v1/log/alerts", &v)
	return slices.ContainsFunc(v.Alerts, func(a logAlert) bool { return a.Kind == "mismatch" && a.Device == device })
}

// A device whose C line names room 2 and the metadata room 1: one
// warning naming both rooms, the device marked and both rooms; the same
// greeting again warns no more; once the C line names room 1 again, the
// finding clears at info, the marks go and the alert is settled.
func TestMismatchRoomAndClear(t *testing.T) {
	t.Parallel()
	f := loadFixtureLines(t)
	f.setRoom(0x0a010a, 2)
	c := startMismatchCube(t, f.greeting(), nil, nil)
	ev := c.event(t, view.MismatchRoom, "0a010a", "found")
	if ev == nil || ev.Level != "warn" || ev.Source != "cube" || ev.Serial != "MEQ0000101" {
		t.Fatalf("warning %+v of %+v", ev, c.events(t))
	}
	s := ev.Summary
	if s["room"] != float64(1) || s["cube_room"] != float64(2) || s["list_room"] != float64(1) || s["cube_room_name"] != "Büro" ||
		s["list_room_name"] != "Wohnzimmer" || s["name"] != "Radiator Wohnzimmer" {
		t.Fatalf("summary %v", s)
	}
	if d := c.device(t, "0a010a"); !has(d.Mismatches, view.MismatchRoom, "0a010a") {
		t.Fatalf("device's mismatches %+v", d.Mismatches)
	}
	for _, id := range []uint8{1, 2} {
		if r := c.room(t, id); !has(r.Mismatches, view.MismatchRoom, "0a010a") {
			t.Fatalf("room %d's mismatches %+v", id, r.Mismatches)
		}
	}
	if !c.alerted(t, "0a010a") {
		t.Fatal("no alert")
	}
	c.greet(t, f.greeting())
	count := 0
	for _, e := range c.events(t) {
		if e.Summary["finding"] == view.MismatchRoom {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("%d room events after the same greeting again", count)
	}

	f.setRoom(0x0a010a, 1)
	c.greet(t, f.greeting())
	cleared := c.event(t, view.MismatchRoom, "0a010a", "cleared")
	if cleared == nil || cleared.Level != "info" || cleared.Summary["cube_room"] != float64(2) {
		t.Fatalf("cleared %+v", cleared)
	}
	if d := c.device(t, "0a010a"); len(d.Mismatches) != 0 {
		t.Fatalf("device's mismatches %+v after the clear", d.Mismatches)
	}
	if r := c.room(t, 2); len(r.Mismatches) != 0 {
		t.Fatalf("room 2's mismatches %+v after the clear", r.Mismatches)
	}
	if c.alerted(t, "0a010a") {
		t.Fatal("the alert is not settled")
	}
}

// The C line cases: a C line in room 4 for a device the metadata does not
// list; a device the metadata lists in room 3 without a C line, and one
// in room 6 without a C line though it has an L entry; a type that
// differs; each warned of with its rooms, and marked.
func TestMismatchLineCases(t *testing.T) {
	t.Parallel()
	f := loadFixtureLines(t)
	f.addConfig(0x0a0a01, 0x0a010b, 4, "MEQ0000201")
	f.list(0x0a0a02, cube.DeviceRadiatorThermostat, 3, "MEQ0000202", "Listed only")
	f.listed(0x0a010c).Type = cube.DeviceWallThermostat
	f.dropConfig(0x0a010d) // listed, in the device list, without a C line (D194-A)
	c := startMismatchCube(t, f.greeting(), nil, nil)

	if nc := c.event(t, view.MismatchNoConfig, "0a010d", "found"); nc == nil || nc.Summary["list_room"] != float64(6) {
		t.Fatalf("no C line, an L entry %+v", nc)
	}
	un := c.event(t, view.MismatchUnlisted, "0a0a01", "found")
	if un == nil || un.Summary["room"] != float64(4) || un.Summary["cube_room"] != float64(4) || un.Summary["cube_room_name"] != "Kind 2" {
		t.Fatalf("unlisted %+v", un)
	}
	if r := c.room(t, 4); !has(r.Mismatches, view.MismatchUnlisted, "0a0a01") {
		t.Fatalf("room 4's mismatches %+v", r.Mismatches)
	}
	nc := c.event(t, view.MismatchNoConfig, "0a0a02", "found")
	if nc == nil || nc.Summary["list_room"] != float64(3) || nc.Summary["list_room_name"] != "Küche" || nc.Summary["name"] != "Listed only" {
		t.Fatalf("no C line %+v", nc)
	}
	if d := c.device(t, "0a0a02"); !has(d.Mismatches, view.MismatchNoConfig, "0a0a02") {
		t.Fatalf("device's mismatches %+v", d.Mismatches)
	}
	ty := c.event(t, view.MismatchType, "0a010c", "found")
	if ty == nil || ty.Summary["cube_type"] != "radiator_thermostat" || ty.Summary["list_type"] != "wall_thermostat" || ty.Summary["room"] != float64(5) {
		t.Fatalf("type %+v", ty)
	}
	if r := c.room(t, 5); !has(r.Mismatches, view.MismatchType, "0a010c") {
		t.Fatalf("room 5's mismatches %+v", r.Mismatches)
	}
	for _, e := range c.events(t) {
		if e.Summary["finding"] == view.MismatchProgramme || e.Summary["finding"] == view.MismatchTemperatures {
			t.Errorf("a member finding %v: room 4's two members agree", e.Summary)
		}
	}
}

// A room master in the metadata that is a device of another room, no
// device of the Cube, or no thermostat, and a room whose metadata names
// none (address 000000). A room with no RT or WT by its C lines and the
// metadata alike is held to 000000 (AP FakeGroup v1.2, Block 7): room 7,
// whose master is no device, is warned of, room 8 at 000000 is not. Room
// 9, whose metadata holds the RT 0a0a06 that its C line places in no
// room, is not looked at for its master: the RT's own finding covers it.
func TestMismatchRoomMaster(t *testing.T) {
	t.Parallel()
	f := loadFixtureLines(t)
	contact := append([]byte{0x11, 0, 0, 0, byte(cube.DeviceShutterContact), 0, 0x10, 0xa0}, make([]byte, 10)...)
	f.raws[0x0a0a03] = contact
	f.addConfig(0x0a0a03, 0x0a0a03, 6, "MEQ0000203")
	f.list(0x0a0a03, cube.DeviceShutterContact, 6, "MEQ0000203", "Window")
	f.master(3, 0x0a0109) // room 2's radiator thermostat
	f.master(4, 0)        // none named
	f.master(5, 0x0a0a04) // no device
	f.master(6, 0x0a0a03) // the window contact
	f.addConfig(0x0a0a06, 0x0a010a, 0, "MEQ0000206")
	f.list(0x0a0a06, cube.DeviceRadiatorThermostat, 9, "MEQ0000206", "Stray")
	f.md.Rooms = append(f.md.Rooms, cube.RoomMeta{ID: 7, Name: "Empty", RFAddress: 0x0a0a05},
		cube.RoomMeta{ID: 8, Name: "Empty too"}, cube.RoomMeta{ID: 9, Name: "Hall", RFAddress: 0x0a0a06})
	c := startMismatchCube(t, f.greeting(), nil, nil)
	for _, want := range []struct {
		device, why string
		room        float64
	}{{"0a0109", "other_room", 3}, {"", "none", 4}, {"0a0a04", "no_device", 5}, {"0a0a03", "not_thermostat", 6}, {"0a0a05", "no_device", 7}} {
		ev := c.event(t, view.MismatchMaster, want.device, "found")
		if ev == nil || ev.Level != "warn" || ev.Summary["why"] != want.why || ev.Summary["room"] != want.room {
			t.Fatalf("master %s: %+v", want.device, ev)
		}
	}
	if ev := c.event(t, view.MismatchMaster, "0a0109", "found"); ev.Summary["cube_room"] != float64(2) || ev.Summary["cube_room_name"] != "Büro" {
		t.Fatalf("the other room %v", ev.Summary)
	}
	for _, r := range []struct {
		id     uint8
		device string
	}{{3, "0a0109"}, {7, "0a0a05"}} {
		if got := c.room(t, r.id); !has(got.Mismatches, view.MismatchMaster, r.device) {
			t.Fatalf("room %d's mismatches %+v", r.id, got.Mismatches)
		}
	}
	for _, e := range c.events(t) {
		if room := e.Summary["room"]; e.Summary["finding"] == view.MismatchMaster && (room == float64(8) || room == float64(9)) {
			t.Fatalf("room %v's master warned of: %+v", room, e)
		}
	}
	if ev := c.event(t, view.MismatchRoom, "0a0a06", "found"); ev == nil || ev.Summary["list_room"] != float64(9) || ev.Summary["cube_room"] != float64(0) {
		t.Fatalf("the RT in no room by its C line: %+v", ev)
	}
}

// A room master's warning is given again while it holds once someone
// marked it seen, and not while it is unread.
func TestMismatchMasterWarnedAgainOnceRead(t *testing.T) {
	t.Parallel()
	f := loadFixtureLines(t)
	f.master(3, 0x0a0109)
	c := startMismatchCube(t, f.greeting(), nil, nil)
	first := c.event(t, view.MismatchMaster, "0a0109", "found")
	if first == nil {
		t.Fatal("no master warning")
	}
	warnings := func() int {
		n := 0
		for _, e := range c.events(t) {
			if e.Summary["finding"] == view.MismatchMaster && e.Summary["state"] == "found" {
				n++
			}
		}
		return n
	}
	c.clock.Add(2 * time.Minute)
	c.greet(t, f.greeting())
	if n := warnings(); n != 1 {
		t.Fatalf("%d warnings while the first is unread", n)
	}
	ctx := context.Background()
	anna, err := c.st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleOperator}, "pw", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.st.SetPreference(ctx, anna.ID, seenPrefKey, json.RawMessage(fmt.Sprintf(`{"all": 0, "lines": [%d]}`, first.ID))); err != nil {
		t.Fatal(err)
	}
	c.clock.Add(2 * time.Minute)
	c.greet(t, f.greeting())
	if n := warnings(); n != 2 {
		t.Fatalf("%d warnings once the first was read", n)
	}
	c.clock.Add(2 * time.Minute)
	c.greet(t, f.greeting())
	if n := warnings(); n != 2 {
		t.Fatalf("%d warnings while the second is unread", n)
	}
}

// Within a room the members whose programme or temperatures differ from
// those most of them share; of two that differ, the one the room's master
// is not.
func TestMismatchMembers(t *testing.T) {
	t.Parallel()
	f := loadFixtureLines(t)
	f.addConfig(0x0a0a01, 0x0a010a, 1, "MEQ0000201")
	f.addConfig(0x0a0a02, 0x0a010a, 1, "MEQ0000202")
	f.list(0x0a0a01, cube.DeviceRadiatorThermostat, 1, "MEQ0000201", "Second")
	f.list(0x0a0a02, cube.DeviceRadiatorThermostat, 1, "MEQ0000202", "Third")
	f.raws[0x0a0a01][0x1d] ^= 0x02 // the first switch point half a degree off
	f.raws[0x0a0a02][0x12] = 40    // comfort 20
	f.addConfig(0x0a0a04, 0x0a010b, 4, "MEQ0000204")
	f.list(0x0a0a04, cube.DeviceRadiatorThermostat, 4, "MEQ0000204", "Other")
	f.raws[0x0a0a04][0x13] = 34 // eco 17
	f.live(0x0a010a, 0x0a0a01, 0x0a0a02, 0x0a010b, 0x0a0a04)
	c := startMismatchCube(t, f.greeting(), nil, nil)
	for _, want := range []struct{ finding, device string }{
		{view.MismatchProgramme, "0a0a01"}, {view.MismatchTemperatures, "0a0a02"}, {view.MismatchTemperatures, "0a0a04"},
	} {
		if ev := c.event(t, want.finding, want.device, "found"); ev == nil || ev.Level != "warn" {
			t.Fatalf("%s of %s: %+v", want.finding, want.device, c.events(t))
		}
		if d := c.device(t, want.device); !has(d.Mismatches, want.finding, want.device) {
			t.Fatalf("%s's mismatches %+v", want.device, d.Mismatches)
		}
	}
	if n := len(c.events(t)); n != 3 {
		t.Fatalf("%d events, want 3: %+v", n, c.events(t))
	}
	if r := c.room(t, 1); !has(r.Mismatches, view.MismatchProgramme, "0a0a01") || !has(r.Mismatches, view.MismatchTemperatures, "0a0a02") {
		t.Fatalf("room 1's mismatches %+v", r.Mismatches)
	}
}

// threeInRoom1 is the fixture with two more radiator thermostats in room
// 1, 0a0a01 and 0a0a02, beside its 0a010a, all with a valid state and the
// same configuration, and the comfort temperature each is given by
// comfort: the fixture's own is kept, or x, another.
type threeInRoom1 struct{ *fixtureLines }

var room1Three = []cube.RFAddress{0x0a0a01, 0x0a010a, 0x0a0a02}

func loadThreeInRoom1(t *testing.T) threeInRoom1 {
	t.Helper()
	f := loadFixtureLines(t)
	f.addConfig(0x0a0a01, 0x0a010a, 1, "MEQ0000201")
	f.addConfig(0x0a0a02, 0x0a010a, 1, "MEQ0000202")
	f.list(0x0a0a01, cube.DeviceRadiatorThermostat, 1, "MEQ0000201", "Second")
	f.list(0x0a0a02, cube.DeviceRadiatorThermostat, 1, "MEQ0000202", "Third")
	f.live(room1Three...)
	return threeInRoom1{f}
}

// comfort gives 0a0a01, 0a010a and 0a0a02, in this order, the fixture's
// comfort temperature (false) or another (true), and is the greeting.
func (f threeInRoom1) comfort(x ...bool) []cube.Message {
	f.t.Helper()
	own := rawConfig(f.t, f.lines, 0x0a010a)[0x12]
	for i, rf := range room1Three {
		f.raws[rf][0x12] = own
		if x[i] {
			f.raws[rf][0x12] = own - 2 // a degree less
		}
	}
	return f.greeting()
}

// counted fails unless the Cube's mismatch events are found that many
// times and cleared that many times.
func (c *mismatchCube) counted(t *testing.T, step string, found, cleared int) {
	t.Helper()
	if f, cl := c.mismatchCounts(t); f != found || cl != cleared {
		t.Fatalf("%s: %d found, %d cleared, want %d and %d: %+v", step, f, cl, found, cleared, c.events(t))
	}
}

// A room whose members a write is still followed to keeps its warning
// while one of them differs, or is not judged, and gets no new one; the
// warning goes once all of them agree (AP SetpointModes v1.0, Block 4).
// The write of another temperature reaches the members one by one: of
// three, 0a0a01 has it and is warned of, the others not. Once 0a010a has
// taken it too, 0a0a01 agrees with most of them and 0a0a02 differs: the
// room is half written, and the warning stays.
func TestMismatchMembersFollowed(t *testing.T) {
	t.Parallel()
	f := loadThreeInRoom1(t)
	c := startMismatchCube(t, f.comfort(true, false, false), nil, nil)
	c.counted(t, "one differs", 1, 0)
	c.rt.afterWrite(room1Three...) // the re-reads an hour out: followed to the test's end

	c.greet(t, f.greeting())
	c.counted(t, "followed, unchanged", 1, 0)
	c.greet(t, f.comfort(true, true, false))
	c.counted(t, "half written", 1, 0)
	if d := c.device(t, "0a0a01"); !has(d.Mismatches, view.MismatchTemperatures, "0a0a01") {
		t.Fatalf("half written: 0a0a01's finding gone: %+v", d.Mismatches)
	}
	// 0a0a02 falls silent: the two others agree, the room is not judged
	// as a whole.
	f.comfort(true, true, false)
	c.greet(t, outOfDate(t, f.greeting(), 0x0a0a02))
	c.counted(t, "one member silent", 1, 0)
	c.greet(t, f.comfort(true, true, true))
	c.counted(t, "all have it", 1, 1)
	if r := c.room(t, 1); len(r.Mismatches) != 0 {
		t.Fatalf("room 1's mismatches %+v once all agree", r.Mismatches)
	}
	c.greet(t, f.comfort(true, true, false))
	c.counted(t, "nothing new while followed", 1, 1)
}

// A structure change's rooms, their members' warnings: nothing is raised
// or cleared while its lines are being sent; once they are answered, the
// warning of a room that agrees goes at once, within the hold, and that
// of a room that still differs, or is half written, stays (AP
// SetpointModes v1.0, Block 4).
func TestMismatchLeftOutMembers(t *testing.T) {
	t.Parallel()
	f := loadThreeInRoom1(t)
	c := startMismatchCube(t, f.comfort(true, false, false), nil, nil)
	c.counted(t, "one differs", 1, 0)

	w := c.rt.beginStructure("config", 0x0a0a01, 1)
	c.greet(t, f.comfort(false, false, false))
	c.counted(t, "agreeing while the lines are sent", 1, 0)
	c.rt.watchStructure(w) // answered: checked at once
	c.counted(t, "the lines answered", 1, 1)

	c.clock.Add(mismatchSettle + time.Second)
	c.greet(t, f.comfort(true, false, false))
	c.counted(t, "differing again", 2, 1)
	w = c.rt.beginStructure("config", 0x0a0a01, 1)
	c.rt.watchStructure(w)
	c.counted(t, "answered, still differing", 2, 1)
	c.greet(t, f.comfort(true, true, false))
	c.counted(t, "half written within the hold", 2, 1)
	c.greet(t, f.comfort(true, true, true))
	c.counted(t, "all have it within the hold", 2, 2)
	c.greet(t, f.comfort(true, true, false))
	c.counted(t, "nothing new within the hold", 2, 2)
}

// Each re-read of a written device is followed by a check of its own,
// once the device is followed no more: the event pump's check of the line
// read may run before that, while the room is still followed, and warns of
// nothing new then (AP SetpointModes v1.0, Block 4). 0a0a01 takes another
// comfort temperature, and its C line is read while the room is followed;
// the three re-reads of the follow-up then run six checks, the pump's and
// their own, and 0a0a01 is warned of.
func TestMismatchCheckedAfterTheFollowUp(t *testing.T) {
	t.Parallel()
	f := loadThreeInRoom1(t)
	c := startMismatchCube(t, f.greeting(), nil, nil, withFake(func(fc *fakecube.Server) { fc.Apply = true }))
	c.counted(t, "agreeing", 0, 0)
	own := c.rt.client.Snapshot().Config(0x0a0a01).Thermostat
	set, err := cube.CmdSetTemperatures(cube.Target{RFAddress: 0x0a0a01}, cube.TemperatureSettings{Comfort: own.ComfortTemp - 1,
		Eco: own.EcoTemp, Max: own.MaxSetpoint, Min: own.MinSetpoint, Offset: own.TempOffset,
		WindowOpen: own.WindowOpenTemp, WindowOpenMinutes: own.WindowOpenMins})
	if err != nil {
		t.Fatal(err)
	}
	if res := c.rt.writer().Do(t.Context(), engine.Command{Lines: []cube.Message{set}}); res.Err != nil {
		t.Fatal(res.Err)
	}
	c.rt.afterWrite(room1Three...)
	c.rt.writer().Reread(t.Context(), 0x0a0a01)
	c.rt.pumpSync(t)
	c.counted(t, "followed", 0, 0)
	n := c.checks()
	c.followUpNow()
	c.waitChecks(t, n+2*len(room1Three))
	c.counted(t, "the follow-up over", 1, 0)
}

// followUpNow makes the follow-up's next re-reads due now, not an hour on.
func (c *mismatchCube) followUpNow() {
	f := c.rt.follow
	f.mu.Lock()
	for _, d := range f.devices {
		d.next = time.Now()
	}
	f.mu.Unlock()
	f.rouse()
}

// unfollowed waits until the follow-up follows no device and the pump has
// handled what the re-reads brought.
func (c *mismatchCube) unfollowed(t *testing.T) {
	t.Helper()
	testkit.Eventually(t, "no device followed", func() bool {
		f := c.rt.follow
		f.mu.Lock()
		defer f.mu.Unlock()
		return len(f.devices) == 0
	})
	c.rt.pumpSync(t)
}

// A week programme written to a room that one member does not take stays
// pending after the follow-up has ended, and the room on its way; no event
// tells of the pending programme running out, so the follow-up wakes for it
// and checks: the member that did not take the write is warned of then, and
// the one that differed before it, which took it, no longer (AP
// SetpointModes v1.0, Block 4).
func TestMismatchCheckedWhenAPendingProgrammeLapses(t *testing.T) {
	t.Parallel()
	f := loadThreeInRoom1(t)
	f.raws[0x0a0a01][0x1d+2*2*cube.DaySlots+1] ^= 0x02 // Monday's first switch point
	c := startMismatchCube(t, f.greeting(), nil, nil, withFake(func(fc *fakecube.Server) { fc.Apply = true }))
	c.counted(t, "one differs", 1, 0)
	c.fc.SetDeaf(0x0a0a02, true)
	code, body := callAPI(t, c.ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/1/program", mismatchToken,
		`{"monday": [{"until": "06:00", "temp": 17}, {"until": "24:00", "temp": 20}]}`)
	if code != 200 {
		t.Fatalf("the programme's write: %d %s", code, body)
	}
	c.followUpNow()
	c.unfollowed(t)
	c.counted(t, "the follow-up over, the programme pending", 1, 0)
	// its time is up
	p := &c.rt.programs
	p.mu.Lock()
	for rf, w := range p.set {
		w.until = time.Now()
		p.set[rf] = w
	}
	p.mu.Unlock()
	c.rt.follow.rouse()
	testkit.Eventually(t, "the check at the lapse", func() bool {
		return c.event(t, view.MismatchProgramme, "0a0a02", "found") != nil && c.event(t, view.MismatchProgramme, "0a0a01", "cleared") != nil
	})
	c.counted(t, "lapsed", 2, 1)
}

// The hold of a structure change runs out by time alone, and the follow-up
// wakes for it: what differs in the room is warned of then (AP
// SetpointModes v1.0, Block 4).
func TestMismatchCheckedWhenAHoldLapses(t *testing.T) {
	t.Parallel()
	f := loadThreeInRoom1(t)
	c := startMismatchCube(t, f.greeting(), nil, nil)
	c.rt.watchStructure(c.rt.beginStructure("config", 0x0a0a01, 1))
	c.greet(t, f.comfort(true, false, false))
	c.counted(t, "held", 0, 0)
	c.clock.Add(mismatchSettle + time.Second)
	c.rt.follow.rouse() // the loop's timer is the real time's, the hold's the test's clock's
	testkit.Eventually(t, "the check at the hold's end", func() bool {
		return c.event(t, view.MismatchTemperatures, "0a0a01", "found") != nil
	})
}

// A write to a room reads its members' C lines back one by one, each check
// between them seeing a room half read: the members are followed from
// before the first, so that none of them warns (AP SetpointModes v1.0,
// Block 4). The queue's gap leaves the event pump time to check between two
// re-reads.
func TestMismatchNoneWhileARoomWriteIsReadBack(t *testing.T) {
	t.Parallel()
	for name, write := range map[string]struct{ path, body string }{
		"configuration": {"/api/v1/cubes/KEQ0000100/rooms/1/config", `{"comfort_temp": 19}`},
		"programme":     {"/api/v1/cubes/KEQ0000100/rooms/1/program", `{"monday": [{"until": "24:00", "temp": 20}]}`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := loadThreeInRoom1(t)
			c := startMismatchCube(t, f.greeting(), nil, nil, withFake(func(fc *fakecube.Server) { fc.Apply = true }),
				editOptions(func(o *Options) { o.Queue.Gap = 100 * time.Millisecond }))
			c.counted(t, "agreeing", 0, 0)
			if code, body := callAPI(t, c.ts, "PUT", write.path, mismatchToken, write.body); code != 200 {
				t.Fatalf("the write: %d %s", code, body)
			}
			c.rt.pumpSync(t)
			c.counted(t, "read back", 0, 0)
		})
	}
}

// A device put into a room is given its settings command by command, while
// the follow-up reads its C line, which names the new room by then: the
// room's members are on their way until the copy is sent, and the newcomer
// is not warned of (AP SetpointModes v1.0, Block 4). The follow-up's re-read
// comes between the copy's commands, the queue's gap apart.
func TestMismatchNoneWhileACopyIsSent(t *testing.T) {
	t.Parallel()
	c := startMismatchCube(t, copyGreeting(t), nil, nil, withFake(func(fc *fakecube.Server) { fc.Apply = true }),
		editOptions(func(o *Options) {
			o.Queue.Gap, o.FollowUpDelays = 100*time.Millisecond, []time.Duration{time.Millisecond}
		}))
	code, body := callAPI(t, c.ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/"+copyNew.String(), mismatchToken, `{"room_id": 1}`)
	if code != 200 || !strings.Contains(body, `"days": 5`) {
		t.Fatalf("the add: %d %s", code, body)
	}
	c.unfollowed(t)
	for _, finding := range []string{view.MismatchProgramme, view.MismatchTemperatures} {
		if ev := c.event(t, finding, copyNew.String(), "found"); ev != nil {
			t.Fatalf("the newcomer warned of while it was given the settings: %+v", ev.Summary)
		}
	}
}

// restarted is the greeting of a Cube just restarted: every entry of its
// L line without values, neither its valid bit (0x10) nor its
// initialized bit (0x02) set, as the Cube holds no state for any device
// until it reports.
func restarted(t *testing.T, lines []cube.Message) []cube.Message {
	t.Helper()
	out := append([]cube.Message(nil), lines...)
	for i, m := range out {
		if m.Type != 'L' {
			continue
		}
		raw, err := base64.StdEncoding.DecodeString(m.Data)
		if err != nil {
			t.Fatal(err)
		}
		for j := 0; j < len(raw); j += int(raw[j]) + 1 {
			raw[j+5] &^= 0x12
		}
		out[i].Data = base64.StdEncoding.EncodeToString(raw)
	}
	return out
}

// reportAgain makes rfs report to the Cube, their entries valid in the
// device list (fakecube.State.Reported), which the server then reads,
// and waits until the pump has handled what that changed, the checks
// the states gained run.
func (c *mismatchCube) reportAgain(t *testing.T, rfs ...cube.RFAddress) {
	t.Helper()
	reported := true
	for _, rf := range rfs {
		if err := c.fc.SetState(rf, fakecube.State{Reported: &reported}); err != nil {
			t.Fatal(err)
		}
	}
	if res := c.rt.writer().Do(t.Context(), engine.Command{Lines: []cube.Message{cube.CmdList}}); res.Err != nil {
		t.Fatal(res.Err)
	}
	testkit.Eventually(t, "the members' states", func() bool {
		snap := c.rt.client.Snapshot()
		return !slices.ContainsFunc(rfs, func(rf cube.RFAddress) bool { return roomorder.Dead(snap, rf) })
	})
	c.rt.pumpSync(t)
}

// mismatchCounts are how many of the Cube's mismatch events say found
// and how many cleared.
func (c *mismatchCube) mismatchCounts(t *testing.T) (found, cleared int) {
	t.Helper()
	for _, e := range c.events(t) {
		switch e.Summary["state"] {
		case "found":
			found++
		case "cleared":
			cleared++
		}
	}
	return found, cleared
}

// A room of three whose comfort temperatures all differ, the master
// 0a010a's deciding the tie: 0a0a01 and 0a0a02 are found. The Cube
// restarts, and its members report one by one, the master last: while
// one of them has not reported since the restart nothing is judged, so
// that the first two to report are not judged against each other by the
// order without the master; once all have, the room's findings are as
// before. Nothing is cleared and nothing warned of again.
func TestMismatchMembersReportOneByOne(t *testing.T) {
	t.Parallel()
	f := loadFixtureLines(t)
	f.addConfig(0x0a0a01, 0x0a010a, 1, "MEQ0000201")
	f.addConfig(0x0a0a02, 0x0a010a, 1, "MEQ0000202")
	f.list(0x0a0a01, cube.DeviceRadiatorThermostat, 1, "MEQ0000201", "Second")
	f.list(0x0a0a02, cube.DeviceRadiatorThermostat, 1, "MEQ0000202", "Third")
	f.raws[0x0a0a01][0x12] = 40 // comfort 20
	f.raws[0x0a0a02][0x12] = 38 // comfort 19
	f.live(0x0a010a, 0x0a0a01, 0x0a0a02)
	c := startMismatchCube(t, f.greeting(), nil, nil)
	same := func(step string) {
		t.Helper()
		if found, cleared := c.mismatchCounts(t); found != 2 || cleared != 0 ||
			c.event(t, view.MismatchTemperatures, "0a0a01", "found") == nil || c.event(t, view.MismatchTemperatures, "0a0a02", "found") == nil {
			t.Fatalf("%s: %d found, %d cleared: %+v", step, found, cleared, c.events(t))
		}
		for _, rf := range []string{"0a0a01", "0a0a02"} {
			if !has(c.device(t, rf).Mismatches, view.MismatchTemperatures, rf) {
				t.Fatalf("%s: %s's finding gone", step, rf)
			}
		}
	}
	same("before the restart")
	c.greet(t, restarted(t, f.greeting()))
	same("after the restart")
	c.reportAgain(t, 0x0a0a01, 0x0a0a02)
	same("the two others reported")
	c.reportAgain(t, 0x0a010a)
	same("the master reported")
}

// A restart of the Cube clears no finding of a room's members and warns
// of none again (RoomMajority.D9, the dead passed over): room 1's
// 0a0a01 has another Saturday, 0a0a02 another comfort temperature; the
// Cube restarts, every entry without a state, while 0a0a01's programme
// was put right: both findings stay, a dead member and a room without a
// reference being judged by nothing. Once the members report, 0a0a02,
// which still differs, keeps its finding and is not warned of again,
// and 0a0a01's finding clears.
func TestMismatchMembersThroughARestart(t *testing.T) {
	t.Parallel()
	f := loadFixtureLines(t)
	f.addConfig(0x0a0a01, 0x0a010a, 1, "MEQ0000201")
	f.addConfig(0x0a0a02, 0x0a010a, 1, "MEQ0000202")
	f.list(0x0a0a01, cube.DeviceRadiatorThermostat, 1, "MEQ0000201", "Second")
	f.list(0x0a0a02, cube.DeviceRadiatorThermostat, 1, "MEQ0000202", "Third")
	f.raws[0x0a0a01][0x1d] ^= 0x02 // the first switch point half a degree off
	f.raws[0x0a0a02][0x12] = 40    // comfort 20
	f.live(0x0a010a, 0x0a0a01, 0x0a0a02)
	c := startMismatchCube(t, f.greeting(), nil, nil)
	findings := func() (programme, temperatures bool) {
		return has(c.device(t, "0a0a01").Mismatches, view.MismatchProgramme, "0a0a01"),
			has(c.device(t, "0a0a02").Mismatches, view.MismatchTemperatures, "0a0a02")
	}
	if found, cleared := c.mismatchCounts(t); found != 2 || cleared != 0 {
		t.Fatalf("before the restart %d found, %d cleared: %+v", found, cleared, c.events(t))
	}

	f.raws[0x0a0a01][0x1d] ^= 0x02 // put right while the Cube restarted
	c.greet(t, restarted(t, f.greeting()))
	if programme, temperatures := findings(); !programme || !temperatures {
		t.Fatalf("after the restart the findings %v %v, want both kept", programme, temperatures)
	}
	if found, cleared := c.mismatchCounts(t); found != 2 || cleared != 0 {
		t.Fatalf("after the restart %d found, %d cleared: %+v", found, cleared, c.events(t))
	}

	c.reportAgain(t, 0x0a010a, 0x0a0a01, 0x0a0a02)
	if programme, temperatures := findings(); programme || !temperatures {
		t.Fatalf("once they reported the findings %v %v, want 0a0a02's alone", programme, temperatures)
	}
	if found, cleared := c.mismatchCounts(t); found != 2 || cleared != 1 || c.event(t, view.MismatchProgramme, "0a0a01", "cleared") == nil {
		t.Fatalf("once they reported %d found, %d cleared: %+v", found, cleared, c.events(t))
	}
}

// Left out: a hidden device and one parked in room 255; the device of
// Massimo's own structure change and its rooms, until its C line follows
// or the time is up.
func TestMismatchLeftOut(t *testing.T) {
	t.Parallel()
	f := loadFixtureLines(t)
	f.setRoom(0x0a010c, 2) // hidden by the list
	f.listed(0x0a010b).RoomID = cube.HiddenRoom
	c := startMismatchCube(t, f.greeting(), func(cc *CubeConfig) { cc.Hidden = []cube.RFAddress{0x0a010c} }, nil)
	if evs := c.events(t); len(evs) != 0 {
		t.Fatalf("events %+v for hidden and parked devices", evs)
	}

	// a move of 0a010d from room 6 to room 1: the metadata first
	rt := c.rt
	rt.beginStructure("move", 0x0a010d, 6, 1)
	rt.settledMismatches(0x0a010d, c.clock.Now())
	f.listed(0x0a010d).RoomID = 1
	c.greet(t, f.greeting())
	if evs := c.events(t); len(evs) != 0 {
		t.Fatalf("events %+v while the moved device's C line has not followed", evs)
	}
	c.clock.Add(mismatchSettle + time.Second)
	c.greet(t, f.greeting())
	if ev := c.event(t, view.MismatchRoom, "0a010d", "found"); ev == nil {
		t.Fatalf("no warning after the time is up: %+v", c.events(t))
	}

	// another move, whose C line follows: then the device is checked again
	f.listed(0x0a010d).RoomID = 6
	c.greet(t, f.greeting())
	if c.event(t, view.MismatchRoom, "0a010d", "cleared") == nil {
		t.Fatalf("not cleared: %+v", c.events(t))
	}
	rt.beginStructure("move", 0x0a010d, 6, 1)
	rt.settledMismatches(0x0a010d, c.clock.Now())
	f.listed(0x0a010d).RoomID = 1
	f.setRoom(0x0a010d, 1)
	c.greet(t, f.greeting())
	f.setRoom(0x0a010d, 6) // the C line back in room 6, the metadata in room 1
	c.greet(t, f.greeting())
	warned := 0
	for _, e := range c.events(t) {
		if e.Summary["finding"] == view.MismatchRoom && e.Summary["state"] == "found" {
			warned++
		}
	}
	if warned != 2 {
		t.Fatalf("%d warnings, want the second once the C line had followed: %+v", warned, c.events(t))
	}
}

// At the start the server takes the findings its log holds unsettled: one
// that still holds is not warned of again, one that no longer does is
// cleared.
func TestMismatchSeededFromTheLog(t *testing.T) {
	t.Parallel()
	f := loadFixtureLines(t)
	f.setRoom(0x0a010a, 2)
	two, one := uint8(2), uint8(1)
	holds := view.Mismatch{Finding: view.MismatchRoom, Device: "0a010a", Room: 1, CubeRoom: &two, ListRoom: &one}
	gone := view.Mismatch{Finding: view.MismatchType, Device: "0a0109", Room: 2, CubeType: "radiator_thermostat", ListType: "wall_thermostat"}
	c := startMismatchCube(t, f.greeting(), nil, func(st *store.Store, cubeID int64) {
		for _, m := range []view.Mismatch{holds, gone} {
			seedEvent(t, st, cubeID, mismatchEvent(nil, m, "found"))
		}
	})
	// The first greeting's check, in the pump's turn, which the start
	// and its wait for the check have passed. Its events are queued for
	// the store's writer, which a read of the log writes first, and the
	// test waits for the one it needs before it reads the rest.
	if !testkit.Within(testkit.Wait, func() bool { return c.event(t, view.MismatchType, "0a0109", "cleared") != nil }) {
		t.Fatalf("the finding that no longer holds is not cleared: %+v", c.events(t))
	}
	n := 0
	for _, e := range c.events(t) {
		if e.Summary["finding"] == view.MismatchRoom {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d room events, want the stored one alone: %+v", n, c.events(t))
	}
	if d := c.device(t, "0a010a"); !has(d.Mismatches, view.MismatchRoom, "0a010a") {
		t.Fatalf("device's mismatches %+v", d.Mismatches)
	}
}

// The log's line of a finding names it.
func TestMismatchEventLine(t *testing.T) {
	t.Parallel()
	m := view.Mismatch{Finding: view.MismatchMaster, Device: "0a0109", Room: 3, Why: "other_room"}
	if got := eventMessage(mismatchEvent(nil, m, "found")); !strings.Contains(got, "master (other_room)") || !strings.Contains(got, "differ") {
		t.Fatalf("line %q", got)
	}
	if got := eventMessage(mismatchEvent(nil, m, "cleared")); !strings.Contains(got, "agree again") {
		t.Fatalf("line %q", got)
	}
}

// outOfDate gives rf's entry in the greeting's L line the state of one
// the Cube marks out of date, of a device that fell silent: initialized
// (0x02) and not valid (0x10).
func outOfDate(t *testing.T, lines []cube.Message, rf cube.RFAddress) []cube.Message {
	t.Helper()
	return cubewatch.WithFlags(t, lines, rf, func(b byte) byte { return b&^0x10 | 0x02 })
}

// The report's tie of a room's thermostats takes the first of the
// room's order (RoomMajority.D9), the dead passed over: in room 1 of the
// rooms fixture, its wall thermostat 0a0201, the master, and the radiator
// thermostat 0a0202 with another comfort temperature tie, and the
// radiator thermostat is found to differ; with the radiator thermostat
// the master, the wall thermostat is. With the master out of date,
// 0a0202 and 0a0203, whose comfort temperatures differ from each other
// too, tie and the first radiator thermostat's decides: 0a0203 differs,
// and the master is not judged, its finding left as it was. A room with
// one member that is not dead has no reference, and one with a member
// that has not reported since the Cube's restart judges none: nothing is
// judged.
func TestMemberMismatchesTieByTheOrder(t *testing.T) {
	t.Parallel()
	greeting, err := fakecube.RoomsFixture()
	if err != nil {
		t.Fatal(err)
	}
	all := []cube.RFAddress{0x0a0201, 0x0a0202, 0x0a0203}
	for _, c := range []struct {
		name     string
		master   cube.RFAddress
		rfs      []cube.RFAddress
		state    func(t *testing.T, lines []cube.Message, rf cube.RFAddress) []cube.Message // 0a0201's, nil for valid
		want     []string
		unjudged []cube.RFAddress
	}{
		{"the master alive", 0x0a0201, all[:2], nil, []string{"0a0202"}, nil},
		{"a radiator thermostat the master", 0x0a0202, all[:2], nil, []string{"0a0201"}, nil},
		{"the master out of date", 0x0a0201, all, outOfDate, []string{"0a0203"}, all[:1]},
		{"one member alive", 0x0a0201, all[:2], outOfDate, nil, all[:2]},
		{"the master not reported since the restart", 0x0a0201, all, withoutValues, nil, all},
	} {
		lines := greeting
		if c.state != nil {
			lines = c.state(t, greeting, 0x0a0201)
		}
		snap, err := cubelan.SnapshotOf(lines, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		cfgs := map[cube.RFAddress]*cube.DeviceConfig{0x0a0201: snap.Config(0x0a0201)}
		for i, rf := range []cube.RFAddress{0x0a0202, 0x0a0203} {
			radiator := *snap.Config(rf)
			th := *radiator.Thermostat
			th.ComfortTemp += float64(i + 1)
			radiator.Thermostat = &th
			cfgs[rf] = &radiator
		}
		room := cube.RoomMeta{ID: 1, Name: "Wohnen", RFAddress: c.master}
		found, unjudged := memberMismatches(snap, cfgs, room, c.rfs, nil, nil)
		var got []string
		for _, m := range found {
			if m.Finding == view.MismatchTemperatures {
				got = append(got, m.Device)
			}
		}
		if !slices.Equal(got, c.want) || !slices.Equal(unjudged, c.unjudged) {
			t.Errorf("%s: the temperatures differ at %v, unjudged %v; want %v and %v", c.name, got, unjudged, c.want, c.unjudged)
		}
	}
}
