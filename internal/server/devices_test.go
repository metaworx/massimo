// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// A device moved to another room writes the new room on its next log row
// (AP Apartments v1.1, Block 1).
func TestDeviceMoveWritesItsRoom(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	ts, st := r.ts, r.st
	ctx := context.Background()
	cubeID := r.rt.storeID.Load()
	rooms, err := st.Rooms(ctx, cubeID)
	if err != nil {
		t.Fatal(err)
	}
	var room1 int64
	for _, rm := range rooms {
		if rm.RoomID == 1 {
			room1 = rm.ID
		}
	}
	if room1 == 0 {
		t.Fatal("no room 1")
	}
	code, out := do(t, ts, "PUT", confirmBase+"/devices/0a0204", `{"room_id":1}`)
	if code != 200 {
		t.Fatalf("move: %d %v", code, out)
	}
	// The store's device row names the new room once the pump synced.
	testkit.Eventually(t, "the device's new room", func() bool {
		devs, err := st.Devices(ctx, cubeID)
		if err != nil {
			return false
		}
		for _, d := range devs {
			if d.RFAddress == "0a0204" {
				return d.RoomID == room1
			}
		}
		return false
	})
	if err := st.FlushEvents(ctx); err != nil {
		t.Fatal(err)
	}
	rows, err := st.Events(ctx, store.EventQuery{CubeID: cubeID, Device: "0a0204", Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) == 0 || rows[0].RoomID != room1 {
		t.Fatalf("the device's next log row: %+v", rows)
	}
}

// A room setpoint writes a log row with that room's room_id, through the
// unconfirmed line of a member that does not show the write (B3, B5).
func TestRoomSetpointWritesItsRoom(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), confirming(time.Hour, 0))
	fc, ts, st := r.fc, r.ts, r.st
	ctx := context.Background()
	cubeID := r.rt.storeID.Load()
	rooms, err := st.Rooms(ctx, cubeID)
	if err != nil {
		t.Fatal(err)
	}
	var room2 int64
	for _, rm := range rooms {
		if rm.RoomID == 2 {
			room2 = rm.ID
		}
	}
	if room2 == 0 {
		t.Fatal("no room 2")
	}
	fc.SetDeaf(0x0a0205, true)
	on := true
	if err := fc.SetState(0x0a0205, fakecube.State{Error: &on}); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "the error flag", func() bool {
		d := confirmDevice(t, ts, "0a0205")
		return d.State != nil && d.State.Error
	})
	code, out := do(t, ts, "PUT", confirmBase+"/rooms/2/setpoint", `{"mode":"manual","temp":22}`)
	if code != 200 || out["confirmation"] != "pending" {
		t.Fatalf("setpoint: %d %v", code, out)
	}
	r.dueNow(2)
	ev := waitUnconfirmed(t, ts, "not_confirmed")
	if err := st.FlushEvents(ctx); err != nil {
		t.Fatal(err)
	}
	rows, err := st.Events(ctx, store.EventQuery{CubeID: cubeID, Kind: "unconfirmed", Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row.ID == ev.ID {
			if row.RoomID != room2 {
				t.Fatalf("the room setpoint's log row: room %d, want %d", row.RoomID, room2)
			}
			break
		}
	}
	// The setpoint's change row carries the room (C4).
	changes, err := st.Events(ctx, store.EventQuery{CubeID: cubeID, Kind: "change", Limit: 200})
	if err != nil {
		t.Fatal(err)
	}
	foundChange := false
	for _, row := range changes {
		if dataSummary(t, row)["action"] == "setpoint" && row.RoomID == room2 {
			foundChange = true
		}
	}
	if !foundChange {
		t.Fatal("the setpoint's change row has no room")
	}
	// The setpoint's command rows carry the room (C4).
	cmds, err := st.Events(ctx, store.EventQuery{CubeID: cubeID, Kind: "command", Limit: 200})
	if err != nil {
		t.Fatal(err)
	}
	foundCmd := false
	for _, row := range cmds {
		if dataSummary(t, row)["key"] == "setpoint:room:2" && row.RoomID == room2 {
			foundCmd = true
		}
	}
	if !foundCmd {
		t.Fatal("the setpoint's command rows have no room")
	}
}

// dataSummary is the summary of a stored log row, as the event kept it.
func dataSummary(t *testing.T, row store.Event) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(row.Data, &m); err != nil {
		t.Fatal(err)
	}
	s, _ := m["summary"].(map[string]any)
	return s
}
