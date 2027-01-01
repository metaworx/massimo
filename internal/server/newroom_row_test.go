// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"slices"
	"testing"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// deletedRoomNotSynced gives room number 4, which the Cube's list does not
// hold, a live row in the apartment "casa", as of a room deleted before the
// store has read the list; it returns the row's uid.
func deletedRoomNotSynced(t *testing.T, r *rig) string {
	t.Helper()
	testkit.Eventually(t, "the rooms read", func() bool { return r.rt.roomRow(1) != 0 })
	rows, err := r.st.SyncRooms(t.Context(), r.rt.storeID.Load(), []uint8{1, 2, 3, 4})
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(rows, func(m store.Room) bool { return m.RoomID == 4 })
	a, err := r.st.AddApartment(t.Context(), store.Apartment{Key: "casa", Name: "Casa"}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.AddApartmentRoom(t.Context(), a.Key, rows[i].UUID, 0); err != nil {
		t.Fatal(err)
	}
	return rows[i].UUID
}

// uidOfRoom is the uid of the live row of a room number, "" for none.
func uidOfRoom(t *testing.T, r *rig, room uint8) string {
	t.Helper()
	rows, err := r.st.Rooms(t.Context(), r.rt.storeID.Load())
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range rows {
		if m.RoomID == room {
			return m.UUID
		}
	}
	return ""
}

// A room made with room_name takes the lowest free number, but not the row
// of the room that had it, and so none of its apartments, though the store
// had not yet read that the room is gone (AP Apartments v1.6, Block 19).
func TestNewRoomTakesOverNoDeletedRoomsRow(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	old := deletedRoomNotSynced(t, r)
	if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0204", `{"room_name":"Office"}`); code != 200 || out["room_id"] != float64(4) {
		t.Fatalf("the move: %d %v", code, out)
	}
	if got := uidOfRoom(t, r, 4); got == "" || got == old {
		t.Errorf("the new room's uid %q, the deleted room's %q", got, old)
	}
	var in int
	if err := storekit.Raw(t, r.st).QueryRowContext(t.Context(), `SELECT count(*) FROM apartment_rooms ar JOIN rooms r ON r.uuid = ar.room_uuid
		WHERE r.deleted_at IS NULL AND r.room_id = 4`).Scan(&in); err != nil || in != 0 {
		t.Errorf("the new room is in %d apartments (%v)", in, err)
	}
}

// Where the deleted room's row cannot be marked, no room is made and
// nothing is sent to the Cube.
func TestNoNewRoomWhereTheRoomsAreNotSynced(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	old := deletedRoomNotSynced(t, r)
	if _, err := storekit.Raw(t, r.st).ExecContext(t.Context(), `CREATE TRIGGER no_room_sync BEFORE UPDATE OF deleted_at ON rooms BEGIN SELECT RAISE(ABORT, 'refused in this test'); END`); err != nil {
		t.Fatal(err)
	}
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0204", `{"room_name":"Office"}`); code != 500 {
		t.Fatalf("the move: %d %v", code, out)
	}
	sameLines(t, received, sent, nil)
	if got := uidOfRoom(t, r, 4); got != old {
		t.Errorf("the row of room 4: %q, was %q", got, old)
	}
}

// Where the server has not learned the Cube's row at its connection, it
// looks it up before it makes a room; where that fails, no room is made
// and nothing is sent.
func TestNewRoomWhereTheCubesRowIsNotLearned(t *testing.T) {
	t.Parallel()
	for name, broken := range map[string]bool{"read": false, "not read": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, rooms(), stored())
			old, cubeID := deletedRoomNotSynced(t, r), r.rt.storeID.Load()
			r.rt.storeID.Store(0)
			if broken {
				if _, err := storekit.Raw(t, r.st).ExecContext(t.Context(), `ALTER TABLE cubes RENAME COLUMN serial TO serial_gone`); err != nil {
					t.Fatal(err)
				}
			}
			received := cubewatch.Lines(r.fc)
			sent := received.Mark()
			code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0204", `{"room_name":"Office"}`)
			if broken {
				if code != 500 {
					t.Errorf("the move: %d %v", code, out)
				}
				sameLines(t, received, sent, nil)
				return
			}
			if code != 200 || out["room_id"] != float64(4) || r.rt.storeID.Load() != cubeID {
				t.Fatalf("the move: %d %v, the Cube's row %d, want %d", code, out, r.rt.storeID.Load(), cubeID)
			}
			if got := uidOfRoom(t, r, 4); got == "" || got == old {
				t.Errorf("the new room's uid %q, the deleted room's %q", got, old)
			}
		})
	}
}

// A new room with a new life: the life begins in the new room's row, the
// lines of the old life stay in the room the device left.
func TestMoveIntoANewRoomWithANewLife(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	cubeID := r.rt.storeID.Load()
	testkit.Eventually(t, "the device's life", func() bool { _, ok := r.rt.deviceOf("0a0204"); return ok })
	two := roomRow(t, r.st, cubeID, 2)
	old, _ := r.rt.deviceOf("0a0204")
	r.rt.emit(event{Kind: "disagree", Source: "cube", Level: "info", Device: "0a0204", Summary: map[string]any{"outcome": "before"}})
	code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0204", `{"room_name":"Office","life":"new"}`)
	if code != 200 || out["room_id"] != float64(4) || out["life"] == nil || out["life_error"] != nil {
		t.Fatalf("the move: %d %v", code, out)
	}
	now, ok := r.rt.deviceOf("0a0204")
	if !ok || now.ID == old.ID || now.RoomID != roomRow(t, r.st, cubeID, 4) {
		t.Errorf("the new life %+v, the old %+v, the new room's row %d", now, old, roomRow(t, r.st, cubeID, 4))
	}
	waitRoomRow(t, r.st, cubeID, "disagree", "the old life's line", two, func(e store.Event, _ map[string]any) bool { return e.DeviceID == old.ID })
}

// A move's "move-in" step names the room it goes to; it is told where the
// device is, as its log line is filed.
func TestStepOfAMoveIsOfTheDevicesRoom(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms())
	for source, want := range map[string]uint8{"queue": 2, "api": 1} {
		ev := event{Kind: "command", Source: source, Device: "0a0204", room: 1}
		r.rt.markRoom(&ev)
		if ev.inRoom != want {
			t.Errorf("%s: of room %d, want %d", source, ev.inRoom, want)
		}
	}
}

// A repair that lists a room again that the list lost makes a room too: it
// takes over no deleted room's row either.
func TestRepairListsANewRoomWithoutADeletedRoomsRow(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), repairing(), withFake(func(fc *fakecube.Server) { withConfigRoom(t, fc.Greeting, copyNew, 7) }))
	testkit.Eventually(t, "the rooms read", func() bool { return r.rt.roomRow(1) != 0 })
	listed := []uint8{7}
	for _, m := range r.rt.client.Snapshot().Metadata().Rooms {
		listed = append(listed, m.ID)
	}
	if _, err := r.st.SyncRooms(t.Context(), r.rt.storeID.Load(), listed); err != nil {
		t.Fatal(err)
	}
	old := uidOfRoom(t, r, 7)
	const path = "/api/v1/cubes/KEQ0000100/devices/0a0b0c/repair/list"
	if _, code, out := runRepairOf(t, r.ts, path, "?room_name=Office"); code != 200 {
		t.Fatalf("the repair: %d %v", code, out)
	}
	if got := uidOfRoom(t, r, 7); old == "" || got == old {
		t.Errorf("the listed room's uid %q, the deleted room's %q", got, old)
	}
}
