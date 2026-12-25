// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The room of the log's lines (AP SetpointHistory v1.1, Block 2): a
// device's line carries the room the Cube's metadata has the device in, a
// room's own event that room, in the store's room_id.

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// roomRow is the store's row of a room of the rig's Cube, by its number.
func roomRow(t *testing.T, st *store.Store, cubeID int64, room uint8) int64 {
	t.Helper()
	rooms, err := st.Rooms(t.Context(), cubeID)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rooms {
		if r.RoomID == room {
			return r.ID
		}
	}
	t.Fatalf("no room %d in %+v", room, rooms)
	return 0
}

// waitRoomRow waits for a stored log row of kind that match holds for,
// and fails unless it carries want.
func waitRoomRow(t *testing.T, st *store.Store, cubeID int64, kind, what string, want int64, match func(store.Event, map[string]any) bool) {
	t.Helper()
	var got store.Event
	testkit.Eventually(t, what, func() bool {
		if err := st.FlushEvents(t.Context()); err != nil {
			return false
		}
		rows, err := st.Events(t.Context(), store.EventQuery{CubeID: cubeID, Kind: kind})
		if err != nil {
			return false
		}
		for _, row := range rows {
			var data map[string]any
			if json.Unmarshal(row.Data, &data) == nil && match(row, data) {
				got = row
				return true
			}
		}
		return false
	})
	if got.RoomID != want {
		t.Errorf("%s: room %d, want %d: %s", what, got.RoomID, want, got.Data)
	}
}

// summaryIs matches a row by a value of its summary.
func summaryIs(key string, value any) func(store.Event, map[string]any) bool {
	return func(_ store.Event, data map[string]any) bool {
		s, _ := data["summary"].(map[string]any)
		return s[key] == value
	}
}

// ofDevice matches a row of a device by its radio address.
func ofDevice(rf string) func(store.Event, map[string]any) bool {
	return func(e store.Event, _ map[string]any) bool { return e.Device == rf }
}

// A device setpoint's change line carries the device's room.
func TestLogRoomOfADevicesChange(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), confirming(time.Hour, 0))
	cubeID := r.rt.storeID.Load()
	two := roomRow(t, r.st, cubeID, 2)
	if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0204/setpoint", `{"mode":"manual","temp":22}`); code != 200 {
		t.Fatalf("setpoint: %d %v", code, out)
	}
	waitRoomRow(t, r.st, cubeID, "change", "the device's change line", two, summaryIs("action", "setpoint"))
}

// A deleted room's change line and list line carry its room, whichever of
// the request and the Cube's new list comes first.
func TestLogRoomOfADeletion(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), confirming(time.Hour, 0))
	cubeID := r.rt.storeID.Load()
	two := roomRow(t, r.st, cubeID, 2)
	for _, rf := range []string{"0a0204", "0a0205", "0a0206"} {
		if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/"+rf, `{"room_id":1}`); code != 200 {
			t.Fatalf("move %s: %d %v", rf, code, out)
		}
	}
	if code, out := do(t, r.ts, "DELETE", confirmBase+"/rooms/2", ""); code != 200 {
		t.Fatalf("delete: %d %v", code, out)
	}
	waitRoomRow(t, r.st, cubeID, "change", "the deletion's change line", two, summaryIs("action", "room.delete"))
	waitRoomRow(t, r.st, cubeID, "metadata", "the deletion's list line", two, func(e store.Event, data map[string]any) bool {
		list, _ := data["list_changes"].([]any)
		if len(list) != 1 {
			return false
		}
		c, _ := list[0].(map[string]any)
		return c["what"] == "room_deleted"
	})
}

// The lines of a device that has left carry the room it was in: the step
// of a command for it, and the list's line.
func TestLogRoomOfADeviceThatLeft(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), confirming(time.Hour, 0))
	cubeID := r.rt.storeID.Load()
	two := roomRow(t, r.st, cubeID, 2)
	o := r.s.newObserver(r.rt).(*stepObserver)
	o.stepEvent(engine.Command{Key: "of-a-room", RoomID: 2}, 0, 0, "acknowledged", "info", nil)
	o.stepEvent(engine.Command{Key: "of-a-gone-device", Target: 0x0b0b0b, RoomID: 2}, 0, 0, "acknowledged", "info", nil)
	for _, key := range []string{"of-a-room", "of-a-gone-device"} {
		waitRoomRow(t, r.st, cubeID, "command", key, two, summaryIs("key", key))
	}
	if code, out := do(t, r.ts, "DELETE", confirmBase+"/devices/0a0204", ""); code != 200 {
		t.Fatalf("remove: %d %v", code, out)
	}
	left := func(e store.Event, data map[string]any) bool {
		return e.Device == "0a0204" && data["list_changes"] != nil
	}
	waitRoomRow(t, r.st, cubeID, "metadata", "the list line of the device that left", two, left)
	waitRoomRow(t, r.st, cubeID, "device_forgotten", "the forgotten device's line", two, ofDevice("0a0204"))
}

// A change found at a reconnect carries the room.
func TestLogRoomOfAChangeWhileDisconnected(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	firstConnected(t, r.ts)
	cubeID := r.rt.storeID.Load()
	six := roomRow(t, r.st, cubeID, 6)
	r.fc.SetGreeting(greetingWithRoomName(t, recorded(t), 6, "Renamed elsewhere"))
	regreeted(t, r.fc, r.rt)
	waitRoomRow(t, r.st, cubeID, "metadata", "the change after the reconnect", six, func(_ store.Event, data map[string]any) bool {
		return data["while_disconnected"] == true && data["list_changes"] != nil
	})
}

// A re-send that fails carries the room; a store that does not answer
// leaves the rooms known.
func TestLogRoomOfAFailedResend(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), rooms(), quiet())
	firstConnected(t, r.ts)
	cubeID := r.rt.storeID.Load()
	// Room 3 has no thermostat to address.
	three := roomRow(t, r.st, cubeID, 3)
	r.s.resendRoom(t.Context(), r.rt, resend{room: 3})
	waitRoomRow(t, r.st, cubeID, "disagree", "the failed re-send", three, summaryIs("outcome", "resend_failed"))

	gone, cancel := context.WithCancel(t.Context())
	cancel()
	r.s.syncRooms(gone, r.rt)
	if got := r.rt.roomRowID(3); got != three {
		t.Errorf("room 3 after a failed sync: row %d, want %d", got, three)
	}
	// After a restore without a restart the rows are read again.
	r.rt.vwt.mu.Lock()
	r.rt.vwt.roomIDs = map[uint8]int64{3: three + 1000, 200: 1}
	r.rt.vwt.mu.Unlock()
	r.s.refreshRooms(t.Context())
	if got, none := r.rt.roomRowID(3), r.rt.roomRowID(200); got != three || none != 0 {
		t.Errorf("after the refresh: rows %d and %d, want %d and none", got, none, three)
	}
}

// A room setpoint's change and command lines and its not confirmed line
// carry the room, a member's state line the member's room, a renamed
// room's lines the room, and a moved device's lines its new room.
func TestLogRoomOfAWrite(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), confirming(time.Hour, 0))
	cubeID := r.rt.storeID.Load()
	one, two := roomRow(t, r.st, cubeID, 1), roomRow(t, r.st, cubeID, 2)

	r.fc.SetDeaf(0x0a0205, true)
	if code, out := do(t, r.ts, "PUT", confirmBase+"/rooms/2/setpoint", `{"mode":"manual","temp":22}`); code != 200 {
		t.Fatalf("setpoint: %d %v", code, out)
	}
	r.dueNow(2)
	waitRoomRow(t, r.st, cubeID, "unconfirmed", "the not confirmed line", two, summaryIs("outcome", "not_confirmed"))
	waitRoomRow(t, r.st, cubeID, "unconfirmed", "the line of the re-send", two, summaryIs("outcome", "resent"))
	waitRoomRow(t, r.st, cubeID, "change", "the room setpoint's change line", two, summaryIs("action", "setpoint"))
	waitRoomRow(t, r.st, cubeID, "command", "the room setpoint's command line", two, summaryIs("key", "setpoint:room:2"))
	waitRoomRow(t, r.st, cubeID, "state", "a member's state line", two, ofDevice("0a0204"))

	if code, out := do(t, r.ts, "PUT", confirmBase+"/rooms/2", `{"name":"Parlour"}`); code != 200 {
		t.Fatalf("rename: %d %v", code, out)
	}
	waitRoomRow(t, r.st, cubeID, "change", "the rename's change line", two, summaryIs("action", "room.rename"))
	waitRoomRow(t, r.st, cubeID, "metadata", "the rename's list line", two, func(e store.Event, data map[string]any) bool {
		return e.Device == "" && data["list_changes"] != nil
	})

	if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0204", `{"room_id":1}`); code != 200 {
		t.Fatalf("move: %d %v", code, out)
	}
	waitRoomRow(t, r.st, cubeID, "metadata", "the moved device's list line", one, ofDevice("0a0204"))
}

// The lines of a disagreement, reported, sent again, agreed and not sent
// a second time, carry the room.
func TestLogRoomOfADisagreement(t *testing.T) {
	t.Parallel()
	r := startDrift(t, nil)
	cubeID := r.rt.storeID.Load()
	two := roomRow(t, r.st, cubeID, 2)
	if code, out := do(t, r.ts, "PUT", confirmBase+"/rooms/2/setpoint", `{"mode":"manual","temp":21}`); code != 200 {
		t.Fatalf("room setpoint: %d %v", code, out)
	}
	r.waitSetting(0x0a0205, "manual", 21)
	r.confirmed(2)
	r.set(0x0a0205, "manual", 18)
	r.check()
	for range 2 {
		r.clock.add(11 * time.Minute)
		r.check()
	}
	r.waitSetting(0x0a0205, "manual", 21)
	r.confirmed(2)
	r.clock.add(time.Minute)
	r.check()
	r.set(0x0a0206, "manual", 19)
	r.check()
	for range 2 {
		r.clock.add(11 * time.Minute)
		r.check()
	}
	for _, outcome := range []string{"differ", "resent", "agree", "not_resent"} {
		waitRoomRow(t, r.st, cubeID, "disagree", "the disagreement's line "+outcome, two, summaryIs("outcome", outcome))
	}
}
