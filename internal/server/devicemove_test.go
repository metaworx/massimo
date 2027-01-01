// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"net/http"
	"reflect"
	"slices"
	"testing"

	"go.metaworx.ch/massimo/internal/cubeio"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// planSnapshot is the snapshot of the lines of a rooms fixture that the
// test changed: no helper of the kit or the package builds a snapshot
// from lines a test changed, and cubeio's roomsSnapshot is in another
// package's test file and covers the unchanged fixture only.
func planSnapshot(t *testing.T, lines []cube.Message) *cubelan.Snapshot {
	t.Helper()
	snap, err := cubelan.SnapshotFromLines(lines)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

// planCopy is the caller's own copy of the snapshot's metadata, as
// moveDevice makes it: its own device list, the room list shared. No
// helper of the package makes a caller's copy so; frozenMetadata is the
// deep reference copy.
func planCopy(snap *cubelan.Snapshot) *cube.Metadata {
	cp := *snap.Metadata()
	cp.Devices = slices.Clone(cp.Devices)
	return &cp
}

// frozenMetadata is a deep copy of the snapshot's metadata, rooms
// included, to compare with after the plan: no helper of the package
// copies metadata, and planCopy shares the room list on purpose.
func frozenMetadata(snap *cubelan.Snapshot) *cube.Metadata {
	md := *snap.Metadata()
	md.Devices = slices.Clone(md.Devices)
	md.Rooms = slices.Clone(md.Rooms)
	return &md
}

// A wall thermostat that would be the second of the room it enters is
// refused with the room and the other as parameters, before the
// metadata copy is touched; one that stays in its own room is not, nor
// is a radiator thermostat entering a room that has a wall thermostat.
func TestPlanDeviceMoveSecondWall(t *testing.T) {
	t.Parallel()
	// the second wall thermostat, listed in room
	second := func(t *testing.T, room uint8) *cubelan.Snapshot {
		lines, err := fakecube.RoomsFixture()
		if err != nil {
			t.Fatal(err)
		}
		lines = withSecondWall(t, lines)
		listIn(t, lines, secondWallRF, cube.DeviceWallThermostat, secondWallSerial, room)
		return planSnapshot(t, lines)
	}
	t.Run("refused", func(t *testing.T) {
		t.Parallel()
		snap := second(t, 2)
		cp := planCopy(snap)
		want := frozenMetadata(snap)
		_, err := planDeviceMove(snap, nil, cp, snap.Config(secondWallRF), 2, 1, nil)
		status, body := refusalBody(t, err)
		if !isRefusal(status, body, http.StatusConflict, "room_wall_thermostat_taken", `{"device":"0a0201","room":1}`,
			"room 1 has a wall thermostat already (0a0201); a room takes one, as in the original software") {
			t.Fatalf("the refusal: %d %s", status, body)
		}
		if !reflect.DeepEqual(cp, want) {
			t.Fatalf("a refused move touched the copy: %+v", cp)
		}
	})
	t.Run("own room", func(t *testing.T) {
		t.Parallel()
		snap := second(t, 1)
		if _, err := planDeviceMove(snap, nil, planCopy(snap), snap.Config(secondWallRF), 1, 1, nil); err != nil {
			t.Fatalf("a wall thermostat staying in its room: %v", err)
		}
	})
	t.Run("radiator thermostat", func(t *testing.T) {
		t.Parallel()
		snap := second(t, 2)
		if _, err := planDeviceMove(snap, nil, planCopy(snap), snap.Config(0x0a0205), 2, 1, nil); err != nil {
			t.Fatalf("a radiator thermostat into room 1: %v", err)
		}
	})
}

// A radiator thermostat's move is planned: its wire lines are the
// MoveCommands of the room's members, the rooms and the room to hold
// are named, its entry is edited and the masters of both rooms settled,
// while the snapshot's own metadata stays as it was.
func TestPlanDeviceMoveRadiatorThermostat(t *testing.T) {
	t.Parallel()
	lines, err := fakecube.RoomsFixture()
	if err != nil {
		t.Fatal(err)
	}
	snap := planSnapshot(t, lines)
	orig := frozenMetadata(snap)
	cp := planCopy(snap)
	name := "  Neu  "
	m, err := planDeviceMove(snap, nil, cp, snap.Config(0x0a0204), 2, 3, &name) // room 2's master
	if err != nil {
		t.Fatal(err)
	}
	if !m.moves() || m.hold() != 3 || m.from != 2 || m.to != 3 || m.rf != 0x0a0204 || m.typ != cube.DeviceRadiatorThermostat {
		t.Fatalf("the move: %+v", m)
	}
	contact, _ := listedEntry(orig, 0x0a0207)
	out, in := cubeio.MoveCommands(snap, 0x0a0204, cube.DeviceRadiatorThermostat, 2, 3, []cube.DeviceMeta{contact}, nil)
	if !reflect.DeepEqual(m.out, out) || !reflect.DeepEqual(m.in, in) {
		t.Fatalf("the commands: out %q in %q", cubewatch.Strings(m.out.Lines), cubewatch.Strings(m.in.Lines))
	}
	// The lines of this one move, pinned as they are sent: out is the
	// 0x23 that removes the device from room 2's group and the 0x21s
	// that unlink it from its partners, in the 0x20 links with room 3's
	// window contact and the 0x22 that puts it into room 3's group.
	wantOut := []string{"s:AAAjAAAACgIEAAI=", "s:AAQhAAAACgIFAgoCBAE=", "s:AAAhAAAACgIEAAoCBQE=", "s:AAAhAAAACgIEAAoCBgE="}
	wantIn := []string{"s:AAAgAAAACgIHAAoCBAE=", "s:AAAgAAAACgIEAAoCBwQ=", "s:AAAiAAAACgIEAAM="}
	if got := cubewatch.Strings(m.out.Lines); !slices.Equal(got, wantOut) {
		t.Fatalf("out %q, want %q", got, wantOut)
	}
	if got := cubewatch.Strings(m.in.Lines); !slices.Equal(got, wantIn) {
		t.Fatalf("in %q, want %q", got, wantIn)
	}
	if e, _ := listedEntry(cp, 0x0a0204); e.RoomID != 3 || e.Name != "Neu" {
		t.Fatalf("the entry: %+v", e)
	}
	checkMastersOf(t, cp, map[uint8]cube.RFAddress{1: 0x0a0201, 2: 0x0a0205, 3: 0x0a0204}) // the contact gives way
	if !reflect.DeepEqual(snap.Metadata(), orig) {
		t.Fatalf("the snapshot's metadata changed: %+v", snap.Metadata())
	}
}

// A device whose room stays has no commands, no room to hold and no
// master settled, though room 2's master is no device of it; its name is
// trimmed.
func TestPlanDeviceMoveRoomKept(t *testing.T) {
	t.Parallel()
	lines, err := fakecube.RoomsFixture()
	if err != nil {
		t.Fatal(err)
	}
	withRoomMaster(t, lines, 2, 0x0a0207)
	snap := planSnapshot(t, lines)
	cp := planCopy(snap)
	name := " Kept "
	m, err := planDeviceMove(snap, nil, cp, snap.Config(0x0a0205), 2, 2, &name)
	if err != nil {
		t.Fatal(err)
	}
	if m.moves() || m.hold() != 0 || len(m.out.Lines) != 0 || len(m.in.Lines) != 0 {
		t.Fatalf("a room kept: %+v", m)
	}
	if e, _ := listedEntry(cp, 0x0a0205); e.Name != "Kept" || e.RoomID != 2 {
		t.Fatalf("the entry: %+v", e)
	}
	checkMastersOf(t, cp, map[uint8]cube.RFAddress{1: 0x0a0201, 2: 0x0a0207, 3: 0x0a0207})
}

// A device the copy lists none of is given an entry in the room, named
// as asked or by default, and the room entered is settled, the room it
// is said to leave not.
func TestPlanDeviceMoveUnlisted(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		give string // the name asked for, "" for none
		want string
	}{
		{"default name", "", "wall thermostat 1"},
		{"given name", " Flur WT ", "Flur WT"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			lines, err := fakecube.RoomsFixture()
			if err != nil {
				t.Fatal(err)
			}
			lines = withSecondWall(t, lines)
			withRoomMaster(t, lines, 2, 0x0a0207) // a master a settle of room 2 would change
			snap := planSnapshot(t, lines)
			c := snap.Config(secondWallRF)
			var name *string
			if tc.give != "" {
				name = &tc.give
			}
			cp := planCopy(snap)
			m, err := planDeviceMove(snap, nil, cp, c, 2, 3, name)
			if err != nil {
				t.Fatal(err)
			}
			if !m.moves() || m.hold() != 3 || len(m.in.Lines) == 0 {
				t.Fatalf("the move: %+v", m)
			}
			e, ok := listedEntry(cp, secondWallRF)
			if !ok || e.Name != tc.want || e.RoomID != 3 || e.Type != cube.DeviceWallThermostat || e.Serial != c.Serial {
				t.Fatalf("the entry: %+v, want name %q", e, tc.want)
			}
			checkMastersOf(t, cp, map[uint8]cube.RFAddress{1: 0x0a0201, 2: 0x0a0207, 3: secondWallRF})
		})
	}
}

// The plan reads the room entered from the caller's copy, not from the
// snapshot's metadata: where the copy has room 1's wall thermostat
// taken out, the second is allowed into room 1, which the snapshot's
// metadata refuses; the in half names no partner the copy lacks and the
// second is the room's master.
func TestPlanDeviceMoveReadsTheCopy(t *testing.T) {
	t.Parallel()
	lines, err := fakecube.RoomsFixture()
	if err != nil {
		t.Fatal(err)
	}
	lines = withSecondWall(t, lines)
	listIn(t, lines, secondWallRF, cube.DeviceWallThermostat, secondWallSerial, 2)
	snap := planSnapshot(t, lines)
	cp := planCopy(snap)
	cp.Devices = slices.DeleteFunc(cp.Devices, func(d cube.DeviceMeta) bool { return d.RFAddress == 0x0a0201 })
	if _, refused := secondWall(snap.Metadata(), secondWallRF, 1); !refused {
		t.Fatal("the snapshot's metadata would allow it")
	}
	m, err := planDeviceMove(snap, nil, cp, snap.Config(secondWallRF), 2, 1, nil)
	if err != nil {
		t.Fatalf("the copy allows it: %v", err)
	}
	wantIn := []string{"s:AAQgAAAACgICAQoCmQM=", "s:AAAgAAAACgKZAAoCAgE=", "s:AAAgAAAACgKZAAoCAwE=", "s:AAAiAAAACgKZAAE="}
	if got := cubewatch.Strings(m.in.Lines); !slices.Equal(got, wantIn) {
		t.Fatalf("in %q, want %q", got, wantIn)
	}
	checkMastersOf(t, cp, map[uint8]cube.RFAddress{1: secondWallRF, 2: 0x0a0204})
}

// The move's steps are the unlink of the room left, where out has lines,
// and the link into the room entered, with both rooms and, for a
// thermostat, the room to hold; a device with no room to leave gets the
// link alone; a room kept adds nothing.
func TestDeviceMoveAddSteps(t *testing.T) {
	t.Parallel()
	out := engine.Command{Key: "move-out:0a0204", Lines: []cube.Message{cube.CmdSetGroup(0x0a0204, 2, true)}}
	in := engine.Command{Key: "move-in:0a0204", Lines: []cube.Message{cube.CmdSetGroup(0x0a0204, 3, false)}}
	contactIn := engine.Command{Key: "move-in:0a0207", Lines: []cube.Message{cube.CmdSetGroup(0x0a0207, 3, false)}}
	move := deviceMove{rf: 0x0a0204, typ: cube.DeviceRadiatorThermostat, from: 2, to: 3, out: out, in: in}
	for _, tc := range []struct {
		name  string
		start repairAction // the action the steps are added to
		m     deviceMove
		want  repairAction
	}{
		{"leaves and enters", repairAction{}, move, repairAction{
			steps: []repairCmd{{what: "unlink 0a0204 from room 2", cmd: out}, {what: "link 0a0204 into room 3", cmd: in}}, rooms: []uint8{2, 3}, hold: 3}},
		{"no room to leave", repairAction{}, deviceMove{rf: 0x0a0207, typ: cube.DeviceShutterContact, from: 0, to: 3, in: contactIn}, repairAction{
			steps: []repairCmd{{what: "link 0a0207 into room 3", cmd: contactIn}}, rooms: []uint8{0, 3}}},
		{"after earlier steps", repairAction{steps: []repairCmd{{what: "x", cmd: out}}, rooms: []uint8{5}, hold: 5},
			deviceMove{rf: 0x0a0207, typ: cube.DeviceShutterContact, from: 0, to: 3, in: contactIn},
			repairAction{steps: []repairCmd{{what: "x", cmd: out}, {what: "link 0a0207 into room 3", cmd: contactIn}}, rooms: []uint8{5, 0, 3}, hold: 5}},
		{"room kept", repairAction{}, deviceMove{rf: 0x0a0204, typ: cube.DeviceRadiatorThermostat, from: 2, to: 2}, repairAction{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			a := tc.start
			tc.m.addSteps(&a)
			if !reflect.DeepEqual(a, tc.want) {
				t.Fatalf("steps %+v, want %+v", a, tc.want)
			}
		})
	}
}
