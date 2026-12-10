// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/view"
)

// The masters a move, an add and a removal leave in the room list, by
// the owner's rule (the owner, 2026-12-08; Apartments.D2-A; AP FakeGroup
// v1.1, Block 6): a master still an RT or WT of the room stays, else the
// room's WT, else its first RT, else 000000 (cubeio.SettleMasters). The
// tests run over the rooms fixture: room 1 with the WT 0a0201, its
// master, and the RTs 0a0202 and 0a0203; room 2 with the RTs 0a0204, its
// master, 0a0205 and 0a0206; room 3 with the window sensor 0a0207, its
// master, which the consistency check finds, room 3 having no RT or WT
// (AP FakeGroup v1.2, Block 7): a test that finds no master finding and
// moves no RT into room 3 gives it 000000 (roomThreeAtNone).

// roomThreeAtNone gives room 3, its window sensor alone, master 000000,
// as the consistency check holds a room with no RT or WT.
func roomThreeAtNone(t *testing.T) startOpt {
	return changeGreeting(func(lines []cube.Message) []cube.Message {
		withRoomMaster(t, lines, 3, 0)
		return lines
	})
}

// checkMasters fails the test where the metadata the server holds names
// another master for a room of want's than want does. A metadata write
// is mirrored into it before the request's answer.
func checkMasters(t *testing.T, r *rig, want map[uint8]cube.RFAddress) {
	t.Helper()
	checkMastersOf(t, r.rt.client.Snapshot().Metadata(), want)
}

// checkMastersOf fails the test where md names another master for a room
// of want's than want does, or lacks one of the rooms.
func checkMastersOf(t *testing.T, md *cube.Metadata, want map[uint8]cube.RFAddress) {
	t.Helper()
	seen := 0
	for _, room := range md.Rooms {
		w, ok := want[room.ID]
		if !ok {
			continue
		}
		seen++
		if room.RFAddress != w {
			t.Errorf("room %d's master %s, want %s", room.ID, room.RFAddress, w)
		}
	}
	if seen != len(want) {
		t.Errorf("%d of the rooms %v in the metadata", seen, want)
	}
}

// masterFindings are the consistency check's findings of rooms' masters
// (findMismatches) in the server's snapshot.
func masterFindings(r *rig) []view.Mismatch {
	snap := r.rt.client.Snapshot()
	found, _ := findMismatches(snap, snap.Metadata(), view.Hidden{}, nil)
	return slices.DeleteFunc(found, func(m view.Mismatch) bool { return m.Finding != view.MismatchMaster })
}

// cLineIn waits until rf's C line in the server's snapshot names room,
// which the write's re-read brings.
func cLineIn(t *testing.T, r *rig, rf cube.RFAddress, room uint8) {
	t.Helper()
	testkit.Eventually(t, fmt.Sprintf("%s's C line in room %d", rf, room), func() bool {
		c := r.rt.client.Snapshot().Config(rf)
		return c != nil && c.RoomID == room
	})
}

// A move settles the masters of the room it leaves and of the room it
// enters: a room left gets its WT, else its first RT, else 000000; a room
// entered whose master is 000000 or a window sensor gets the device. The
// consistency check then finds no master. Before Block 6 the room list
// kept both masters, as on the test Cube on 2026-12-09 (T4).
func TestMoveSettlesTheMasters(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name   string
		change func(t *testing.T, lines []cube.Message) []cube.Message
		moved  cube.RFAddress
		to     uint8
		want   map[uint8]cube.RFAddress
	}{
		{"out of a room of RTs into a room whose master is a window sensor", nil, 0x0a0204, 3,
			map[uint8]cube.RFAddress{1: 0x0a0201, 2: 0x0a0205, 3: 0x0a0204}},
		{"out of a room left with its WT into a room at 000000", func(t *testing.T, lines []cube.Message) []cube.Message {
			lines = withDeviceIn(t, lines, 0x0a0203, 0)
			withRoomMaster(t, lines, 1, 0x0a0202)
			withRoomMaster(t, lines, 3, 0)
			return lines
		}, 0x0a0202, 3, map[uint8]cube.RFAddress{1: 0x0a0201, 3: 0x0a0202}},
		{"out of a room left with no RT or WT into a room at 000000", func(t *testing.T, lines []cube.Message) []cube.Message {
			lines = withDeviceIn(t, lines, 0x0a0205, 0)
			lines = withDeviceIn(t, lines, 0x0a0206, 0)
			withRoomMaster(t, lines, 3, 0)
			return lines
		}, 0x0a0204, 3, map[uint8]cube.RFAddress{2: 0, 3: 0x0a0204}},
		{"into a room whose WT is its master", func(t *testing.T, lines []cube.Message) []cube.Message {
			withRoomMaster(t, lines, 3, 0) // room 3 left alone, at 000000 (roomThreeAtNone)
			return lines
		}, 0x0a0204, 1, map[uint8]cube.RFAddress{1: 0x0a0201, 2: 0x0a0205}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			opts := []startOpt{rooms()}
			if c.change != nil {
				opts = append(opts, changeGreeting(func(lines []cube.Message) []cube.Message { return c.change(t, lines) }))
			}
			r := startServer(t, opts...)
			path := fmt.Sprintf("/api/v1/cubes/KEQ0000100/devices/%s", c.moved)
			if code, out := do(t, r.ts, "PUT", path, fmt.Sprintf(`{"room_id":%d,"copy":false}`, c.to)); code != 200 {
				t.Fatalf("the move into room %d: %d %v", c.to, code, out)
			}
			checkMasters(t, r, c.want)
			cLineIn(t, r, c.moved, c.to)
			if found := masterFindings(r); len(found) > 0 {
				t.Fatalf("master findings after the move: %+v", found)
			}
		})
	}
}

// An add into a room whose master is 000000 makes the device its
// master, not the room's window sensor: the WT 0a0201, in no room and
// not listed (startNewcomer), into room 3.
func TestAddSettlesTheMaster(t *testing.T) {
	t.Parallel()
	r := startNewcomer(t, 0, func(lines []cube.Message) []cube.Message {
		withRoomMaster(t, lines, 3, 0)
		return lines
	}, nil)
	if code, out := do(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/0a0201", `{"room_id":3,"copy":false}`); code != 200 {
		t.Fatalf("the add into room 3: %d %v", code, out)
	}
	checkMasters(t, r.rig, map[uint8]cube.RFAddress{1: 0x0a0202, 3: newcomer})
	cLineIn(t, r.rig, newcomer, 3)
	if found := masterFindings(r.rig); len(found) > 0 {
		t.Fatalf("master findings after the add: %+v", found)
	}
}

// A removal of a room's master hands the room to its WT, else its first
// RT, else 000000, the removal of a device only the metadata lists, with
// no C line, as well.
func TestRemoveSettlesTheMaster(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name    string
		change  func(t *testing.T, lines []cube.Message) []cube.Message
		removed cube.RFAddress
		want    map[uint8]cube.RFAddress
	}{
		{"the next RT", nil, 0x0a0204, map[uint8]cube.RFAddress{2: 0x0a0205}},
		{"the WT", func(t *testing.T, lines []cube.Message) []cube.Message {
			withRoomMaster(t, lines, 1, 0x0a0202)
			return lines
		}, 0x0a0202, map[uint8]cube.RFAddress{1: 0x0a0201}},
		{"no RT or WT left", func(t *testing.T, lines []cube.Message) []cube.Message {
			lines = withDeviceIn(t, lines, 0x0a0205, 0)
			return withDeviceIn(t, lines, 0x0a0206, 0)
		}, 0x0a0204, map[uint8]cube.RFAddress{2: 0}},
		{"listed only, without a C line", func(t *testing.T, lines []cube.Message) []cube.Message {
			return slices.DeleteFunc(lines, func(m cube.Message) bool { return m.Type == 'C' && strings.HasPrefix(m.Data, "0a0204,") })
		}, 0x0a0204, map[uint8]cube.RFAddress{2: 0x0a0205}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			opts := []startOpt{rooms(), roomThreeAtNone(t)}
			if c.change != nil {
				opts = append(opts, changeGreeting(func(lines []cube.Message) []cube.Message { return c.change(t, lines) }))
			}
			r := startServer(t, opts...)
			if code, out := do(t, r.ts, "DELETE", fmt.Sprintf("/api/v1/cubes/KEQ0000100/devices/%s", c.removed), ""); code != 200 {
				t.Fatalf("the removal of %s: %d %v", c.removed, code, out)
			}
			checkMasters(t, r, c.want)
			if found := masterFindings(r); len(found) > 0 {
				t.Fatalf("master findings after the removal: %+v", found)
			}
		})
	}
}
