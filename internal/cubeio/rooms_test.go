// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cubeio

import (
	"encoding/base64"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/roomorder"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

const (
	rad1    cube.RFAddress = 0x0a0101
	rad2    cube.RFAddress = 0x0a0102
	wall    cube.RFAddress = 0x0a0103
	contact cube.RFAddress = 0x0a0104
	other   cube.RFAddress = 0x0a0105
)

func meta(rf cube.RFAddress, typ cube.DeviceType) cube.DeviceMeta {
	return cube.DeviceMeta{Type: typ, RFAddress: rf, RoomID: 1}
}

// The addressee in the owner's order (RoomMajority.D9), none dead: the
// master where it is a thermostat of the room, else the wall
// thermostat, else the first radiator thermostat; never the device that
// leaves or joins.
func TestAddressee(t *testing.T) {
	room := []cube.DeviceMeta{meta(rad1, cube.DeviceRadiatorThermostat), meta(contact, cube.DeviceShutterContact),
		meta(rad2, cube.DeviceRadiatorThermostat), meta(wall, cube.DeviceWallThermostat)}
	for _, c := range []struct {
		name          string
		master, leave cube.RFAddress
		members       []cube.DeviceMeta
		want          cube.RFAddress
		ok            bool
	}{
		{"the master, a radiator thermostat of the room", rad2, 0, room, rad2, true},
		{"a master in another room: the wall thermostat", other, 0, room, wall, true},
		{"the master leaving: the wall thermostat", rad2, rad2, room, wall, true},
		{"the wall thermostat leaving: the first radiator thermostat", wall, wall, room, rad1, true},
		{"a contact as master is no thermostat", contact, 0, room, wall, true},
		{"no master in the metadata", 0, 0, room, wall, true},
		{"no wall thermostat: the first radiator thermostat", other, 0, room[:2], rad1, true},
		{"contacts only", 0, 0, []cube.DeviceMeta{meta(contact, cube.DeviceShutterContact)}, 0, false},
		{"the only thermostat leaving", rad1, rad1, room[:2], 0, false},
	} {
		if got, ok := Addressee(nil, c.master, c.members, c.leave); got != c.want || ok != c.ok {
			t.Errorf("%s: %s %v, want %s %v", c.name, got, ok, c.want, c.ok)
		}
	}
}

// One radiogram with the room flag to the addressee names the device;
// a room of window contacts without another thermostat gets them one by
// one; a move or a placement adds the contacts' own and the device's
// own; a device without partners gets nothing.
func TestLinkLines(t *testing.T) {
	room := []cube.DeviceMeta{meta(rad1, cube.DeviceRadiatorThermostat), meta(wall, cube.DeviceWallThermostat),
		meta(contact, cube.DeviceShutterContact)}
	got := linkLines(nil, rad1, rad2, cube.DeviceRadiatorThermostat, 1, room, false, false)
	want := cube.CmdLinkPartner(cube.Target{RFAddress: rad1, RoomID: 1, Room: true}, false, rad2, cube.DeviceRadiatorThermostat)
	if len(got) != 1 || got[0].String() != want.String() {
		t.Fatalf("unlink from a room of three: %v, want %s", got, want)
	}
	got = linkLines(nil, 0, rad1, cube.DeviceRadiatorThermostat, 1, []cube.DeviceMeta{meta(contact, cube.DeviceShutterContact),
		meta(other, cube.DeviceShutterContact), meta(rad1, cube.DeviceRadiatorThermostat)}, true, false)
	if len(got) != 2 || got[0].String() != cube.CmdLinkPartner(cube.Target{RFAddress: contact}, true, rad1, cube.DeviceRadiatorThermostat).String() ||
		got[1].String() != cube.CmdLinkPartner(cube.Target{RFAddress: other}, true, rad1, cube.DeviceRadiatorThermostat).String() {
		t.Fatalf("link with two contacts, no other thermostat: %v", got)
	}
	// A move or a placement (both): the room's radiogram, the contact's
	// own, then the device's own for each partner, as the original's
	// captures of 2026-11-04.
	got = linkLines(nil, rad1, rad2, cube.DeviceRadiatorThermostat, 1, room, true, true)
	wantBoth := []cube.Message{
		cube.CmdLinkPartner(cube.Target{RFAddress: rad1, RoomID: 1, Room: true}, true, rad2, cube.DeviceRadiatorThermostat),
		cube.CmdLinkPartner(cube.Target{RFAddress: contact}, true, rad2, cube.DeviceRadiatorThermostat),
		cube.CmdLinkPartner(cube.Target{RFAddress: rad2}, true, rad1, cube.DeviceRadiatorThermostat),
		cube.CmdLinkPartner(cube.Target{RFAddress: rad2}, true, wall, cube.DeviceWallThermostat),
		cube.CmdLinkPartner(cube.Target{RFAddress: rad2}, true, contact, cube.DeviceShutterContact),
	}
	if len(got) != len(wantBoth) {
		t.Fatalf("link into a room of three, both sides: %v", got)
	}
	for i := range got {
		if got[i].String() != wantBoth[i].String() {
			t.Fatalf("line %d: %s, want %s", i, got[i], wantBoth[i])
		}
	}
	if got := linkLines(nil, 0, contact, cube.DeviceShutterContact, 1, []cube.DeviceMeta{meta(other, cube.DeviceShutterContact)}, false, true); got != nil {
		t.Fatalf("two contacts are no partners: %v", got)
	}
	if got := linkLines(nil, rad1, rad1, cube.DeviceRadiatorThermostat, 1, room[:1], false, true); got != nil {
		t.Fatalf("a device alone in its room: %v", got)
	}
}

// roomsSnapshot is the snapshot of the rooms fixture
// (fakecube.RoomsFixture: room 1 its wall thermostat 0a0201, the room's
// master, and the radiator thermostats 0a0202 and 0a0203; room 2 the
// radiator thermostats 0a0204 to 0a0206; room 3 the window contact
// 0a0207), the devices in dead without valid state: their L entries'
// valid bit (0x10 of the first flags byte) clear, as for a device not
// heard since the Cube's restart.
func roomsSnapshot(t *testing.T, dead ...cube.RFAddress) *cubelan.Snapshot {
	t.Helper()
	greeting, err := fakecube.RoomsFixture()
	if err != nil {
		t.Fatal(err)
	}
	for i, m := range greeting {
		if m.Type != 'L' {
			continue
		}
		raw, err := base64.StdEncoding.DecodeString(m.Data)
		if err != nil {
			t.Fatal(err)
		}
		for j := 0; j < len(raw); j += int(raw[j]) + 1 {
			if slices.Contains(dead, cube.RFAddressFromBytes(raw[j+1:j+4])) {
				raw[j+5] &^= 0x10
			}
		}
		greeting[i].Data = base64.StdEncoding.EncodeToString(raw)
	}
	snap, err := cubelan.SnapshotOf(greeting, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, rf := range dead {
		if !roomorder.Dead(snap, rf) {
			t.Fatalf("%s not dead in the snapshot", rf)
		}
	}
	return snap
}

// The one order of a room (RoomMajority.D9): the master where it is a
// thermostat of the room, the wall thermostat, the radiator thermostats
// in the Cube's order, a dead one passed over at every step and the
// device that leaves never listed; the addressee is its first, and
// where every thermostat but the one leaving is dead, the first of the
// same order with the dead in it. A window contact as the master is no
// thermostat.
func TestRoomOrder(t *testing.T) {
	const (
		wallT cube.RFAddress = 0x0a0201
		radA  cube.RFAddress = 0x0a0202
		radB  cube.RFAddress = 0x0a0203
		win   cube.RFAddress = 0x0a0207
	)
	// The room's members as the Cube may list them: a window contact
	// among them, or the wall thermostat after the radiator thermostats.
	withContact := func(snap *cubelan.Snapshot) []cube.DeviceMeta {
		return append(ConfigMembers(snap, 1, nil), cube.DeviceMeta{Type: cube.DeviceShutterContact, RFAddress: win, RoomID: 1})
	}
	wallLast := func(snap *cubelan.Snapshot) []cube.DeviceMeta {
		ms := ConfigMembers(snap, 1, nil)
		return append(ms[1:], ms[0])
	}
	for _, c := range []struct {
		name          string
		dead          []cube.RFAddress
		master, leave cube.RFAddress
		members       func(*cubelan.Snapshot) []cube.DeviceMeta // nil for room 1's by their C lines
		order         []cube.RFAddress
		addressee     cube.RFAddress
	}{
		{"the wall thermostat as master", nil, wallT, 0, nil, []cube.RFAddress{wallT, radA, radB}, wallT},
		{"a radiator thermostat as master", nil, radB, 0, nil, []cube.RFAddress{radB, wallT, radA}, radB},
		{"no master, the wall thermostat listed last", nil, 0, 0, wallLast, []cube.RFAddress{wallT, radA, radB}, wallT},
		{"a dead master", []cube.RFAddress{radB}, radB, 0, nil, []cube.RFAddress{wallT, radA}, wallT},
		{"a dead wall thermostat, no master", []cube.RFAddress{wallT}, 0, 0, nil, []cube.RFAddress{radA, radB}, radA},
		{"a dead wall thermostat as master", []cube.RFAddress{wallT}, wallT, 0, nil, []cube.RFAddress{radA, radB}, radA},
		{"a dead first radiator thermostat", []cube.RFAddress{wallT, radA}, wallT, 0, nil, []cube.RFAddress{radB}, radB},
		{"every thermostat dead: the order with the dead", []cube.RFAddress{wallT, radA, radB}, radB, 0, nil, nil, radB},
		{"every one but the leaving dead", []cube.RFAddress{wallT, radA}, radB, radB, nil, nil, wallT},
		{"the master leaving", nil, radB, radB, nil, []cube.RFAddress{wallT, radA}, wallT},
		{"a window contact as master", nil, win, 0, withContact, []cube.RFAddress{wallT, radA, radB}, wallT},
		{"a window contact as master, the wall thermostat dead", []cube.RFAddress{wallT}, win, 0, withContact, []cube.RFAddress{radA, radB}, radA},
	} {
		snap := roomsSnapshot(t, c.dead...)
		members := ConfigMembers(snap, 1, nil)
		if c.members != nil {
			members = c.members(snap)
		}
		if got := roomorder.Of(snap, c.master, members, c.leave); !slices.Equal(got, c.order) {
			t.Errorf("%s: the order %v, want %v", c.name, got, c.order)
		}
		if got, ok := Addressee(snap, c.master, members, c.leave); got != c.addressee || !ok {
			t.Errorf("%s: the addressee %s %v, want %s", c.name, got, ok, c.addressee)
		}
	}

	// The room as the Cube has it: its master the metadata's, 0a0201.
	snap := roomsSnapshot(t, wallT)
	if got, ok := RoomAddressee(snap, 1, nil); got != radA || !ok {
		t.Errorf("RoomAddressee with the master dead: %s %v, want %s", got, ok, radA)
	}
	if got, ok := MasterCandidate(snap, 1, nil); got != radA || !ok {
		t.Errorf("MasterCandidate with the wall thermostat dead: %s %v, want %s", got, ok, radA)
	}
	if got, ok := MasterCandidate(roomsSnapshot(t), 1, nil); got != wallT || !ok {
		t.Errorf("MasterCandidate: %s %v, want %s", got, ok, wallT)
	}
	if got, ok := RoomAddressee(snap, 3, nil); ok {
		t.Errorf("a room of a window contact has an addressee: %s", got)
	}
}

// A room is empty where neither its C lines nor the room list place an
// RT or WT in it (AP FakeGroup v1.2, Block 7): room 3 of the rooms
// fixture, its window contact alone, and room 2 once its RTs are in no
// room by both sides; not room 2 while one side still has them there,
// nor room 3 while one side has an RT of room 2 there.
func TestRoomEmpty(t *testing.T) {
	snap := roomsSnapshot(t)
	md := snap.Metadata()
	// configIn gives the devices of moved C lines naming their rooms there.
	configIn := func(moved map[cube.RFAddress]uint8) func(cube.RFAddress) *cube.DeviceConfig {
		return func(rf cube.RFAddress) *cube.DeviceConfig {
			c := snap.Config(rf)
			if room, ok := moved[rf]; ok && c != nil {
				cp := *c
				cp.RoomID = room
				return &cp
			}
			return c
		}
	}
	// listedIn is the room list with the devices of moved in their rooms there.
	listedIn := func(moved map[cube.RFAddress]uint8) *cube.Metadata {
		cp := *md
		cp.Devices = slices.Clone(md.Devices)
		for i, d := range cp.Devices {
			if room, ok := moved[d.RFAddress]; ok {
				cp.Devices[i].RoomID = room
			}
		}
		return &cp
	}
	out := map[cube.RFAddress]uint8{0x0a0204: 0, 0x0a0205: 0, 0x0a0206: 0}
	in3 := map[cube.RFAddress]uint8{0x0a0204: 3}
	for _, c := range []struct {
		name   string
		md     *cube.Metadata
		config func(cube.RFAddress) *cube.DeviceConfig
		room   uint8
		want   bool
	}{
		{"a window contact alone", md, nil, 3, true},
		{"a WT and two RTs", md, nil, 1, false},
		{"its RTs in no room by both sides", listedIn(out), configIn(out), 2, true},
		{"its RTs in no room by their C lines, listed in it", md, configIn(out), 2, false},
		{"its RTs listed in no room, in it by their C lines", listedIn(out), nil, 2, false},
		{"an RT in it by its C line alone", md, configIn(in3), 3, false},
		{"an RT listed in it alone", listedIn(in3), nil, 3, false},
	} {
		if got := RoomEmpty(snap, c.md, c.room, c.config); got != c.want {
			t.Errorf("%s: room %d empty %v, want %v", c.name, c.room, got, c.want)
		}
	}
}

// A move's link half into a room whose wall thermostat, its master, is
// dead names the room's first radiator thermostat in its radiogram with
// the room flag (RoomMajority.D9): a dead addressee would not pass it on.
func TestMoveIntoARoomWithADeadWallThermostat(t *testing.T) {
	const moved cube.RFAddress = 0x0a0204
	snap := roomsSnapshot(t, 0x0a0201)
	_, in := MoveCommands(snap, moved, cube.DeviceRadiatorThermostat, 2, 1, RoomMembers(snap, 1, nil), nil)
	want := []string{
		cube.CmdLinkPartner(cube.Target{RFAddress: 0x0a0202, RoomID: 1, Room: true}, true, moved, cube.DeviceRadiatorThermostat).String(),
		cube.CmdLinkPartner(cube.Target{RFAddress: moved}, true, 0x0a0201, cube.DeviceWallThermostat).String(),
		cube.CmdLinkPartner(cube.Target{RFAddress: moved}, true, 0x0a0202, cube.DeviceRadiatorThermostat).String(),
		cube.CmdLinkPartner(cube.Target{RFAddress: moved}, true, 0x0a0203, cube.DeviceRadiatorThermostat).String(),
		cube.CmdSetGroup(moved, 1, false).String(),
	}
	var got []string
	for _, l := range in.Lines {
		got = append(got, l.String())
	}
	if !slices.Equal(got, want) {
		t.Fatalf("the link half:\n%v\nwant\n%v", got, want)
	}
}

// A removal's unlink, a re-link and "unlink all and re-link" pass over
// a dead addressee too (RoomMajority.D9): room 1's wall thermostat, its
// master, is dead, so the radiogram with the room flag of the removal
// of 0a0202 names 0a0203, and each member's unlink and re-link the
// first other one alive.
func TestUnlinkAndRelinkPassOverTheDead(t *testing.T) {
	const (
		wallT cube.RFAddress = 0x0a0201
		radA  cube.RFAddress = 0x0a0202
		radB  cube.RFAddress = 0x0a0203
	)
	snap := roomsSnapshot(t, wallT)
	room := func(to, rf cube.RFAddress, typ cube.DeviceType, add bool) string {
		return cube.CmdLinkPartner(cube.Target{RFAddress: to, RoomID: 1, Room: true}, add, rf, typ).String()
	}
	unlink, _, ok := RemoveCommands(snap, radA, cube.DeviceRadiatorThermostat, nil)
	if want := []string{room(radB, radA, cube.DeviceRadiatorThermostat, false)}; !ok || !slices.Equal(cubewatch.Strings(unlink.Lines), want) {
		t.Fatalf("the removal's unlink: %v %v, want %v", cubewatch.Strings(unlink.Lines), ok, want)
	}
	cmds := RelinkCommands(snap, 1, nil)
	if len(cmds) != 3 {
		t.Fatalf("the re-link: %d commands", len(cmds))
	}
	for i, c := range []struct {
		rf  cube.RFAddress
		typ cube.DeviceType
		to  cube.RFAddress
	}{{wallT, cube.DeviceWallThermostat, radA}, {radA, cube.DeviceRadiatorThermostat, radB}, {radB, cube.DeviceRadiatorThermostat, radA}} {
		if got := cubewatch.Strings(cmds[i].Lines); len(got) == 0 || got[0] != room(c.to, c.rf, c.typ, true) {
			t.Errorf("the re-link of %s: %v, want first %s", c.rf, got, room(c.to, c.rf, c.typ, true))
		}
	}
	want := []string{room(radB, radA, cube.DeviceRadiatorThermostat, true),
		cube.CmdLinkPartner(cube.Target{RFAddress: radA}, true, wallT, cube.DeviceWallThermostat).String(),
		cube.CmdLinkPartner(cube.Target{RFAddress: radA}, true, radB, cube.DeviceRadiatorThermostat).String(),
		cube.CmdSetGroup(radA, 1, false).String()}
	if got := cubewatch.Strings(cmds[1].Lines); !slices.Equal(got, want) {
		t.Fatalf("the re-link of %s:\n%v\nwant\n%v", radA, got, want)
	}
	// Unlink all and re-link: each member's unlink first, then the
	// re-link, each radiogram with the room flag to the first other
	// member alive.
	cmds = UnlinkRelinkCommands(snap, 1, nil)
	if len(cmds) != 6 {
		t.Fatalf("unlink all and re-link: %d commands", len(cmds))
	}
	for i, c := range []struct {
		rf  cube.RFAddress
		typ cube.DeviceType
		to  cube.RFAddress
	}{{wallT, cube.DeviceWallThermostat, radA}, {radA, cube.DeviceRadiatorThermostat, radB}, {radB, cube.DeviceRadiatorThermostat, radA}} {
		if got := cubewatch.Strings(cmds[i].Lines); len(got) == 0 || got[0] != room(c.to, c.rf, c.typ, false) {
			t.Errorf("the unlink of %s: %v, want first %s", c.rf, got, room(c.to, c.rf, c.typ, false))
		}
		if got := cubewatch.Strings(cmds[3+i].Lines); len(got) == 0 || got[0] != room(c.to, c.rf, c.typ, true) {
			t.Errorf("the re-link of %s after the unlinks: %v, want first %s", c.rf, got, room(c.to, c.rf, c.typ, true))
		}
	}
}

// inRoom is the rooms fixture's snapshot with rf's C line in room, the
// metadata as it is.
func inRoom(t *testing.T, rf cube.RFAddress, room uint8) *cubelan.Snapshot {
	t.Helper()
	greeting, err := fakecube.RoomsFixture()
	if err != nil {
		t.Fatal(err)
	}
	for i, m := range greeting {
		if m.Type != 'C' || !strings.HasPrefix(m.Data, rf.String()+",") {
			continue
		}
		raw, err := base64.StdEncoding.DecodeString(m.Data[len(rf.String())+1:])
		if err != nil {
			t.Fatal(err)
		}
		raw[5] = room
		greeting[i].Data = rf.String() + "," + base64.StdEncoding.EncodeToString(raw)
	}
	snap, err := cubelan.SnapshotOf(greeting, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if c := snap.Config(rf); c == nil || c.RoomID != room {
		t.Fatalf("%s's C line %+v, want room %d", rf, c, room)
	}
	return snap
}

// A move's 0x23 names the room the device's C line names, as the test
// Cube takes one only for the device's own group (AP FakeGroup, Block 4),
// and none where the line names no room; the device is woken itself
// before a half whose room's wakeup misses it: the out half where its C
// line names another room than the one left, the in half always. 0a0204
// is listed in room 2 and moves into room 1.
func TestMoveCommandsNameTheCLinesRoom(t *testing.T) {
	const moved cube.RFAddress = 0x0a0204
	unlink := func(snap *cubelan.Snapshot) []string {
		return cubewatch.Strings(linkLines(snap, RoomMaster(snap, 2), moved, cube.DeviceRadiatorThermostat, 2, RoomMembers(snap, 2, nil), false, true))
	}
	for _, c := range []struct {
		name          string
		cLine, from   uint8
		group         uint8 // the 0x23's, 0 for none
		wakeRoom, own bool  // out's wakeups: room from's, the device's
	}{
		{"its C line in the room it leaves", 2, 2, 2, true, false},
		{"its C line in another room", 3, 2, 3, true, true},
		{"its C line in no room", 0, 2, 0, true, true},
		{"listed in no room, its C line in a room", 2, 0, 2, false, true},
		{"in no room at all", 0, 0, 0, false, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			snap := inRoom(t, moved, c.cLine)
			out, in := MoveCommands(snap, moved, cube.DeviceRadiatorThermostat, c.from, 1, RoomMembers(snap, 1, nil), nil)
			var want []string
			if c.group != 0 {
				want = append(want, cube.CmdSetGroup(moved, c.group, true).String())
			}
			if c.from != 0 {
				want = append(want, unlink(snap)...)
			}
			if got := cubewatch.Strings(out.Lines); !slices.Equal(got, want) {
				t.Fatalf("out:\n%v\nwant\n%v", got, want)
			}
			if len(out.Lines) > 0 && (out.Wakeup != c.wakeRoom || out.WakeTarget != c.own || out.RoomID != c.from) {
				t.Fatalf("out's wakeups: room %d %v, the device %v; want room %d %v, the device %v", out.RoomID, out.Wakeup, out.WakeTarget, c.from, c.wakeRoom, c.own)
			}
			if !in.Wakeup || in.RoomID != 1 || !in.WakeTarget {
				t.Fatalf("in: %+v, want room 1's wakeup and the device's own", in)
			}
			if last := in.Lines[len(in.Lines)-1].String(); last != cube.CmdSetGroup(moved, 1, false).String() {
				t.Fatalf("in ends with %s, not the 0x22 of room 1", last)
			}
		})
	}
}

// The masters a write that changes rooms' members leaves (the owner,
// 2026-12-08; Apartments.D2-A; FakeGroup v1.1, Block 6), room 1 settled:
// a master still an RT or WT of the room stays; else the room's WT, else
// its first RT in the list's order; 000000 where neither is left; never a
// window sensor or eco button.
func TestSettleMasters(t *testing.T) {
	const eco cube.RFAddress = 0x0a0106
	in := func(rf cube.RFAddress, typ cube.DeviceType, room uint8) cube.DeviceMeta {
		return cube.DeviceMeta{Type: typ, RFAddress: rf, RoomID: room}
	}
	rt, wt := cube.DeviceRadiatorThermostat, cube.DeviceWallThermostat
	sc, es := cube.DeviceShutterContact, cube.DeviceEcoSwitch
	for _, c := range []struct {
		name    string
		master  cube.RFAddress
		devices []cube.DeviceMeta
		want    cube.RFAddress
	}{
		{"an RT master still in the room stays", rad2, []cube.DeviceMeta{in(rad1, rt, 1), in(wall, wt, 1), in(rad2, rt, 1)}, rad2},
		{"a WT master still in the room stays", wall, []cube.DeviceMeta{in(rad1, rt, 1), in(wall, wt, 1)}, wall},
		{"the master left: the WT", rad1, []cube.DeviceMeta{in(rad1, rt, 2), in(rad2, rt, 1), in(wall, wt, 1)}, wall},
		{"the master left, no WT: the first RT", wall, []cube.DeviceMeta{in(wall, wt, 2), in(rad2, rt, 1), in(rad1, rt, 1)}, rad2},
		{"the master left, the WT alone left: the WT, not 000000", rad1, []cube.DeviceMeta{in(rad1, rt, 2), in(wall, wt, 1)}, wall},
		{"no RT or WT left: 000000", rad1, []cube.DeviceMeta{in(rad1, rt, 2), in(contact, sc, 1), in(eco, es, 1)}, 0},
		{"a window sensor as master: the RT", contact, []cube.DeviceMeta{in(contact, sc, 1), in(rad1, rt, 1)}, rad1},
		{"an eco button as master: the RT", eco, []cube.DeviceMeta{in(eco, es, 1), in(rad1, rt, 1)}, rad1},
		{"an RT into a room at 000000", 0, []cube.DeviceMeta{in(contact, sc, 1), in(rad1, rt, 1)}, rad1},
		{"a WT into a room at 000000", 0, []cube.DeviceMeta{in(eco, es, 1), in(wall, wt, 1)}, wall},
		{"a master the list does not have: the WT", other, []cube.DeviceMeta{in(rad1, rt, 1), in(wall, wt, 1)}, wall},
		{"a room of no device at 000000 stays", 0, nil, 0},
	} {
		md := &cube.Metadata{Rooms: []cube.RoomMeta{{ID: 1, Name: "One", RFAddress: c.master}}, Devices: c.devices}
		SettleMasters(md, 1)
		if got := md.Rooms[0].RFAddress; got != c.want {
			t.Errorf("%s: the master %s, want %s", c.name, got, c.want)
		}
	}
}

// A move settles the room it leaves and the room it enters in one call;
// a room it does not name keeps its master, a window sensor here; and
// the Rooms of the list md was copied from, which md shares, keep theirs.
func TestSettleMastersOfAMove(t *testing.T) {
	orig := &cube.Metadata{
		Rooms: []cube.RoomMeta{{ID: 1, RFAddress: rad1}, {ID: 2, RFAddress: 0}, {ID: 3, RFAddress: contact}},
		Devices: []cube.DeviceMeta{
			{Type: cube.DeviceRadiatorThermostat, RFAddress: rad1, RoomID: 1},
			{Type: cube.DeviceWallThermostat, RFAddress: wall, RoomID: 1},
			{Type: cube.DeviceShutterContact, RFAddress: contact, RoomID: 3},
			{Type: cube.DeviceRadiatorThermostat, RFAddress: rad2, RoomID: 3},
		},
	}
	cp := *orig
	cp.Devices = slices.Clone(orig.Devices)
	cp.Devices[0].RoomID = 2 // rad1 from room 1 into room 2
	SettleMasters(&cp, 1, 2)
	var got []cube.RFAddress
	for _, r := range cp.Rooms {
		got = append(got, r.RFAddress)
	}
	if want := []cube.RFAddress{wall, rad1, contact}; !slices.Equal(got, want) {
		t.Errorf("the masters %v, want %v", got, want)
	}
	got = got[:0]
	for _, r := range orig.Rooms {
		got = append(got, r.RFAddress)
	}
	if want := []cube.RFAddress{rad1, 0, contact}; !slices.Equal(got, want) {
		t.Errorf("the original's masters %v, want %v as they were", got, want)
	}
}
