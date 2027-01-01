// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"slices"
	"testing"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
)

// The masters of a replacement's rooms (AP Apartments v1.2, Block 2a, T5):
// every room the one metadata write changes gets its master by the
// owner's rule (cubeio.SettleMasters): a valid RT or WT master stays,
// else the room's WT, else its first RT, else 000000, never a window
// sensor or eco button. The tests read the preview's metadata line, the
// last line of its steps; the rooms fixture is that of
// devicelife_replace_test.go, whose rooms 1 to 3 are the first three of
// the metadata.

// lastLine is the last line of a preview's steps, the metadata's.
func lastLine(t *testing.T, p repairPlan) string {
	t.Helper()
	lines := stepLines(p)
	if len(lines) == 0 {
		t.Fatal("the preview has no lines")
	}
	return lines[len(lines)-1]
}

// replaceMetadata is the metadata line of the removal of 0a0204 from room
// 2 for the device rf, which takes its place and its name, with masters
// of the rooms the write changes, by the index of the room.
func replaceMetadata(t *testing.T, md *cube.Metadata, rf cube.RFAddress, masters map[int]cube.RFAddress) string {
	t.Helper()
	return metadataWith(t, md, func(m *cube.Metadata) {
		m.Devices = slices.DeleteFunc(m.Devices, func(d cube.DeviceMeta) bool { return d.RFAddress == 0x0a0204 })
		for i := range m.Devices {
			if m.Devices[i].RFAddress == rf {
				m.Devices[i].RoomID, m.Devices[i].Name = 2, "Heizung Schlafen 1"
			}
		}
		for i, master := range masters {
			m.Rooms[i].RFAddress = master
		}
	})
}

// (a), (d) The new device was the master of the room it leaves: that room
// gets its WT, else its first RT, else 000000, a window sensor never; the
// room it enters, whose master the predecessor was, gets its own. A
// device replaces one of its own type family only (D48-A), so the device
// is a radiator thermostat, as the predecessor 0a0204 is.
func TestReplaceSettlesTheRoomTheDeviceLeaves(t *testing.T) {
	t.Parallel()
	alone := func(t *testing.T, g []cube.Message) {
		listIn(t, g, 0x0a0201, 0, "", 0)
		listIn(t, g, 0x0a0203, 0, "", 0)
	}
	cases := []struct {
		name    string
		change  func(t *testing.T, g []cube.Message)
		fresh   cube.RFAddress
		masters map[int]cube.RFAddress // by room 1, 2: index 0, 1
	}{
		{"RT leaves, WT", func(t *testing.T, g []cube.Message) { withRoomMaster(t, g, 1, 0x0a0202) }, 0x0a0202, map[int]cube.RFAddress{0: 0x0a0201, 1: 0x0a0202}},
		// the room has no WT but two RTs, the first of which, 0a0202, is its master and leaves: 0a0203 is the first RT left
		{"RT leaves, first RT", func(t *testing.T, g []cube.Message) {
			withRoomMaster(t, g, 1, 0x0a0202)
			listIn(t, g, 0x0a0201, 0, "", 0)
		}, 0x0a0202,
			map[int]cube.RFAddress{0: 0x0a0203, 1: 0x0a0202}},
		{"RT alone leaves, 000000", alone, 0x0a0202, map[int]cube.RFAddress{0: 0, 1: 0x0a0202}},
		{"only a window sensor left, 000000", func(t *testing.T, g []cube.Message) { alone(t, g); listIn(t, g, 0x0a0207, 0, "", 1) }, 0x0a0202,
			map[int]cube.RFAddress{0: 0, 1: 0x0a0202}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, rooms(), stored(), changeGreeting(func(g []cube.Message) []cube.Message { tc.change(t, g); return g }))
			pred := lifeRow(t, r, "0a0204")
			md := r.rt.client.Snapshot().Metadata()
			code, p, body := previewOf(t, r.ts, replacePath(tc.fresh.String(), pred.UUID, "remove"))
			if code != 200 {
				t.Fatalf("preview: %d %s", code, body)
			}
			if got, want := lastLine(t, p), replaceMetadata(t, md, tc.fresh, tc.masters); got != want {
				t.Fatalf("the metadata line %s\nwant %s", got, want)
			}
		})
	}
}

// (b) A wall thermostat that replaces the room's wall thermostat master
// is the room's master: the room is settled as the write leaves it, not
// before the new device is placed.
func TestReplaceWallThermostatTakesOver(t *testing.T) {
	t.Parallel()
	r := freshRigOf(t, 0x0a0209, 0x0a0201, cube.DeviceWallThermostat, "NEQ0000209")
	pred := lifeRow(t, r, "0a0201")
	md := r.rt.client.Snapshot().Metadata()
	code, p, body := previewOf(t, r.ts, replacePath("0a0209", pred.UUID, "remove"))
	if code != 200 {
		t.Fatalf("preview: %d %s", code, body)
	}
	want := metadataWith(t, md, func(m *cube.Metadata) {
		m.Devices = slices.DeleteFunc(m.Devices, func(d cube.DeviceMeta) bool { return d.RFAddress == 0x0a0201 })
		for i := range m.Devices {
			if m.Devices[i].RFAddress == 0x0a0209 {
				m.Devices[i].RoomID, m.Devices[i].Name = 1, "Wandthermostat Wohnen"
			}
		}
		m.Rooms[0].RFAddress = 0x0a0209
	})
	if got := lastLine(t, p); got != want {
		t.Fatalf("the metadata line %s\nwant %s", got, want)
	}
}

// (c) The new device is in the predecessor's room already, and moves
// nowhere, so that no move settles the room: it no longer names the
// predecessor, parked in room 0, as its master.
func TestReplaceInTheSameRoomSettlesIt(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	pred := lifeRow(t, r, "0a0204")
	code, p, body := previewOf(t, r.ts, replacePath("0a0205", pred.UUID, "room0"))
	if code != 200 || !p.Metadata {
		t.Fatalf("preview: %d %s", code, body)
	}
	want := metadataWith(t, r.rt.client.Snapshot().Metadata(), func(m *cube.Metadata) {
		for i := range m.Devices {
			switch m.Devices[i].RFAddress {
			case 0x0a0204:
				m.Devices[i].RoomID, m.Devices[i].Name = 0, "MEQ0000204 thermostat"
			case 0x0a0205:
				m.Devices[i].Name = "Heizung Schlafen 1"
			}
		}
		m.Rooms[1].RFAddress = 0x0a0205
	})
	if got := lastLine(t, p); got != want {
		t.Fatalf("the metadata line %s\nwant %s", got, want)
	}
}

// The hidden room: a predecessor, active where the hidden devices are
// shown, that was the master of room 255 leaves it, removed, and the room
// gets its first RT; the new device, in no room, stays in none.
func TestReplaceSettlesTheHiddenRoom(t *testing.T) {
	t.Parallel()
	r := freshRig(t, withOptions(Options{ShowHidden: true}), changeGreeting(func(g []cube.Message) []cube.Message {
		withMetadata(t, g, func(md *cube.Metadata) {
			md.Rooms = append(md.Rooms, cube.RoomMeta{ID: cube.HiddenRoom, Name: "Versteckt", RFAddress: 0x0a0204})
		})
		listIn(t, g, 0x0a0204, 0, "", cube.HiddenRoom)
		listIn(t, g, 0x0a0205, 0, "", cube.HiddenRoom)
		return g
	}))
	pred := lifeRow(t, r, "0a0204")
	md := r.rt.client.Snapshot().Metadata()
	code, p, body := previewOf(t, r.ts, replacePath("0a0208", pred.UUID, "remove"))
	if code != 200 {
		t.Fatalf("preview: %d %s", code, body)
	}
	want := metadataWith(t, md, func(m *cube.Metadata) {
		m.Devices = slices.DeleteFunc(m.Devices, func(d cube.DeviceMeta) bool { return d.RFAddress == 0x0a0204 })
		for i := range m.Devices {
			if m.Devices[i].RFAddress == 0x0a0208 {
				m.Devices[i].Name = "Heizung Schlafen 1"
			}
		}
		m.Rooms[len(m.Rooms)-1].RFAddress = 0x0a0205
	})
	if got := lastLine(t, p); got != want {
		t.Fatalf("the metadata line %s\nwant %s", got, want)
	}
}

// (e) The bind holds each master the write changes, beside the master of
// the device's own room: it differs where one of them differs, and not
// where none does.
func TestReplaceBindHoldsTheChangedMasters(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	rf := cube.RFAddress(0x0a0205)
	d, pred := lifeRow(t, r, "0a0205"), lifeRow(t, r, "0a0204")
	md := r.rt.client.Snapshot().Metadata()
	bind := func(masters map[int]cube.RFAddress) []string {
		cp := *md
		cp.Rooms = slices.Clone(md.Rooms)
		cp.Devices = slices.Clone(md.Devices)
		for i, m := range masters {
			cp.Rooms[i].RFAddress = m
		}
		return replaceBind(r.rt, rf, d, pred, predActive, "remove", store.ReplaceEnd{As: store.ReplacedRemove}, md, &cp)
	}
	none := bind(nil)
	if own := none[len(none)-1]; own != md.Rooms[1].RFAddress.String() {
		t.Fatalf("the own room's master is not bound: %v", none)
	}
	one := bind(map[int]cube.RFAddress{1: 0x0a0205})
	other := bind(map[int]cube.RFAddress{1: 0x0a0206})
	two := bind(map[int]cube.RFAddress{0: 0x0a0202, 1: 0x0a0205})
	if slices.Equal(none, one) || slices.Equal(one, other) || slices.Equal(one, two) {
		t.Fatalf("the binds do not differ:\n%v\n%v\n%v\n%v", none, one, other, two)
	}
	if !slices.Equal(one[len(none):], []string{"2", "0a0205"}) || !slices.Equal(two[len(none):], []string{"1", "0a0202", "2", "0a0205"}) {
		t.Fatalf("the masters bound: %v, %v", one[len(none):], two[len(none):])
	}
}
