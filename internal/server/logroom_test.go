// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The room of the log's lines (AP SetpointHistory v1.1, Block 2): a
// device's line carries the room the Cube's metadata has the device in, a
// room's own event that room, in the store's room_id.

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/view"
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
	o.stepEvent(engine.Command{Key: "of-a-gone-device", Target: 0x0a0b0b, RoomID: 2}, 0, 0, "acknowledged", "info", nil)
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
	decided := time.Now() // before the snapshot, as the check takes it (roomChecks)
	seen := seenOf(r.rt.client.Snapshot(), decided, nil)
	r.s.resendRoom(t.Context(), r.rt, resend{room: 3, at: r.s.roomNow(), seen: seen})
	waitRoomRow(t, r.st, cubeID, "disagree", "the failed re-send", three, summaryIs("outcome", "resend_failed"))

	gone, cancel := context.WithCancel(t.Context())
	cancel()
	r.s.syncRooms(gone, r.rt)
	if got := r.rt.roomRowID(3, false); got != three {
		t.Errorf("room 3 after a failed sync: row %d, want %d", got, three)
	}
	// After a restore without a restart the rows are read again.
	r.rt.vwt.mu.Lock()
	r.rt.vwt.roomIDs = map[uint8]int64{3: three + 1000, 200: 1}
	r.rt.vwt.mu.Unlock()
	r.s.refreshRooms(gone) // the restore's client has left
	if got, none := r.rt.roomRowID(3, false), r.rt.roomRowID(200, true); got != three || none != 0 {
		t.Errorf("after the refresh: rows %d and %d, want %d and none", got, none, three)
	}
}

// A sync and a refresh wait for one that is under way, so that rows read
// before a restore are not written after it.
func TestLogRoomSyncsOneAtATime(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), quiet())
	firstConnected(t, r.ts)
	for name, f := range map[string]func(){
		"syncRooms":    func() { r.s.syncRooms(t.Context(), r.rt) },
		"refreshRooms": func() { r.s.refreshRooms(t.Context()) },
	} {
		r.rt.vwt.sync.Lock()
		done := make(chan struct{})
		go func() {
			defer close(done)
			f()
		}()
		select {
		case <-done:
			t.Errorf("%s did not wait", name)
		// Built by hand, not through testkit.Never: nothing marks the end of the window, a short one that a slow host only passes.
		case <-time.After(200 * time.Millisecond):
		}
		r.rt.vwt.sync.Unlock()
		<-done
	}
}

// A room the Cube's list does not hold is on the lines of its deletion
// and of the devices that left with it alone; a number in the list has
// its own row or none.
func TestLogRoomOfARoomNotListed(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), quiet())
	firstConnected(t, r.ts)
	// The recorded list holds room 6 and no room 9.
	for _, c := range []struct {
		name       string
		live, gone map[uint8]int64
		room       uint8
		deletion   bool
		want       int64
	}{
		{"listed", map[uint8]int64{6: 1}, map[uint8]int64{6: 2}, 6, true, 1},
		{"used again, not yet read", nil, map[uint8]int64{6: 2}, 6, true, 0},
		{"removed, a deletion's", nil, map[uint8]int64{9: 2}, 9, true, 2},
		{"removed, another line", nil, map[uint8]int64{9: 2}, 9, false, 0},
		{"removed and not yet read, a deletion's", map[uint8]int64{9: 1}, nil, 9, true, 1},
		{"removed and not yet read, another line", map[uint8]int64{9: 1}, nil, 9, false, 0},
	} {
		r.rt.vwt.mu.Lock()
		r.rt.vwt.roomIDs, r.rt.vwt.goneRooms = c.live, c.gone
		r.rt.vwt.mu.Unlock()
		if got := r.rt.roomRowID(c.room, c.deletion); got != c.want {
			t.Errorf("%s: row %d, want %d", c.name, got, c.want)
		}
	}
	// The request's change line of a deletion is marked as one.
	cubeID := r.rt.storeID.Load()
	six := roomRow(t, r.st, cubeID, 6)
	r.rt.vwt.mu.Lock()
	r.rt.vwt.roomIDs, r.rt.vwt.goneRooms = nil, map[uint8]int64{9: six}
	r.rt.vwt.mu.Unlock()
	r.s.logChange(&auditInfo{action: "room.delete", target: "room:9", sn: r.rt.cubeSerial(), started: time.Now(), p: &principal{}})
	waitRoomRow(t, r.st, cubeID, "change", "the deletion's change line", six, summaryIs("action", "room.delete"))

	listed := r.rt.client.Snapshot().Metadata().Devices[0]
	for _, c := range []struct {
		name string
		ev   event
		want bool
	}{
		{"the change line", event{deletion: true}, true},
		{"the list's line", event{ListChanges: []listChange{{What: "room_deleted", Room: 9}}}, true},
		{"another room's list line", event{ListChanges: []listChange{{What: "room_deleted", Room: 8}}}, false},
		{"a device that left", event{Device: "0a0b0b"}, true},
		{"its change line", event{Serial: "MEQ0000999"}, true},
		{"a device still listed", event{Device: listed.RFAddress.String()}, false},
		{"its change line, listed", event{Serial: listed.Serial}, false},
		{"a room's line", event{room: 9}, false},
	} {
		if got := r.rt.ofDeletion(c.ev, 9); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// A removed device's change line and the step of its deletion carry the
// room it was in.
func TestLogRoomOfARemoval(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), confirming(time.Hour, 0))
	cubeID := r.rt.storeID.Load()
	two := roomRow(t, r.st, cubeID, 2)
	if code, out := do(t, r.ts, "DELETE", confirmBase+"/devices/0a0204", ""); code != 200 {
		t.Fatalf("remove: %d %v", code, out)
	}
	waitRoomRow(t, r.st, cubeID, "change", "the removal's change line", two, summaryIs("action", "device.remove"))
	waitRoomRow(t, r.st, cubeID, "command", "the deletion's step", two, summaryIs("key", "delete:0a0204"))
}

// A restore through its route on a server that cannot restart reads the
// rooms again.
func TestLogRoomAfterARestore(t *testing.T) {
	t.Parallel()
	r, keyFile := startSB(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
	testkit.Eventually(t, "the rooms read", func() bool { return r.rt.roomRowID(2, false) != 0 })
	cubeID := r.rt.storeID.Load()
	code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
	if code != 201 {
		t.Fatalf("a backup: %d %s", code, text)
	}
	var made struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	json.Unmarshal([]byte(text), &made)
	two := roomRow(t, r.st, cubeID, 2)
	// Rows the server knows that the restored store may not hold.
	r.rt.vwt.mu.Lock()
	r.rt.vwt.roomIDs = map[uint8]int64{2: two + 1000}
	r.rt.vwt.mu.Unlock()
	body, _ := json.Marshal(map[string]any{"key_file": string(keyFile), "scopes": []string{"cubes"}})
	code, text = callAPI(t, r.ts, "POST", "/api/v1/server-backups/"+made.Backup.UUID+"/restore", "secret", string(body))
	if code != 200 || !strings.Contains(text, `"started": false`) {
		t.Fatalf("restore: %d %s", code, text)
	}
	two = roomRow(t, r.st, cubeID, 2)
	r.rt.emit(event{Kind: "disagree", Source: "cube", Level: "info", Time: time.Now(), room: 2, Summary: map[string]any{"outcome": "after"}})
	waitRoomRow(t, r.st, cubeID, "disagree", "a line after the restore", two, summaryIs("outcome", "after"))
}

// After such a restore a device's line has the life and the room the
// restored store has for it: also where the server knew other rows, and
// where the device's life began after the backup.
func TestLogDeviceAfterARestore(t *testing.T) {
	t.Parallel()
	for _, newLife := range []bool{false, true} {
		t.Run(fmt.Sprint("a life begun after the backup ", newLife), func(t *testing.T) {
			t.Parallel()
			r, keyFile := startSB(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC))
			testkit.Eventually(t, "the device's life", func() bool { d, ok := r.rt.deviceOf("0a0109"); return ok && d.RoomID != 0 })
			cubeID := r.rt.storeID.Load()
			code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
			if code != 201 {
				t.Fatalf("a backup: %d %s", code, text)
			}
			var made struct {
				Backup struct {
					UUID string `json:"uuid"`
				} `json:"backup"`
			}
			json.Unmarshal([]byte(text), &made)
			var failed store.Device // the life a move that failed waits for, which the restore leaves
			if newLife {
				if code, text = callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0109", "secret", `{"room_id":1,"life":"new"}`); code != 200 {
					t.Fatalf("a new life: %d %s", code, text)
				}
			} else {
				r.rt.devicesMu.Lock()
				d := r.rt.devices["0a0109"]
				failed = d
				d.ID, d.RoomID = d.ID+1000, d.RoomID+1000
				r.rt.devices["0a0109"] = d
				r.rt.devicesMu.Unlock()
				r.rt.livesMu.Lock()
				r.rt.failedMoves = map[int64]failedMove{failed.ID: {uuid: failed.UUID}}
				r.rt.livesMu.Unlock()
			}
			body, _ := json.Marshal(map[string]any{"key_file": string(keyFile), "scopes": []string{"cubes"}})
			code, text = callAPI(t, r.ts, "POST", "/api/v1/server-backups/"+made.Backup.UUID+"/restore", "secret", string(body))
			if code != 200 || !strings.Contains(text, `"started": false`) {
				t.Fatalf("restore: %d %s", code, text)
			}
			rows, err := r.st.Devices(t.Context(), cubeID)
			if err != nil {
				t.Fatal(err)
			}
			i := slices.IndexFunc(rows, func(d store.Device) bool { return d.RFAddress == "0a0109" })
			if i < 0 || rows[i].RoomID == 0 {
				t.Fatalf("the restored life: %+v", rows)
			}
			if failed.ID != 0 {
				r.rt.livesMu.Lock()
				_, kept := r.rt.failedMoves[failed.ID]
				r.rt.livesMu.Unlock()
				if !kept || rows[i].UUID != failed.UUID {
					t.Errorf("the failed move waits for its retry: %v; the life %s, was %s", kept, rows[i].UUID, failed.UUID)
				}
			}
			r.rt.emit(event{Kind: "disagree", Source: "cube", Level: "info", Time: time.Now(), Device: "0a0109", Summary: map[string]any{"outcome": "after"}})
			waitRoomRow(t, r.st, cubeID, "disagree", "a device's line after the restore", rows[i].RoomID,
				func(e store.Event, _ map[string]any) bool { return e.DeviceID == rows[i].ID })
		})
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

// A line of the ring has its room's uid by the same rules as a row of the
// store has its room.
func TestLogRoomUIDOfARingLine(t *testing.T) {
	t.Parallel()
	r := startServer(t, quiet())
	firstConnected(t, r.ts)
	// The recorded list holds room 6 and no room 9.
	for _, c := range []struct {
		name       string
		info, gone map[uint8]string
		room       uint8
		deletion   bool
		want       string
	}{
		{"listed", map[uint8]string{6: "a"}, map[uint8]string{6: "b"}, 6, true, "a"},
		{"removed, a deletion's", nil, map[uint8]string{9: "b"}, 9, true, "b"},
		{"removed, another line", nil, map[uint8]string{9: "b"}, 9, false, ""},
		{"removed and not yet synced, a deletion's", map[uint8]string{9: "a"}, nil, 9, true, "a"},
		{"removed and not yet synced, another line", map[uint8]string{9: "a"}, nil, 9, false, ""},
	} {
		info := map[uint8]view.RoomInfo{}
		for n, uid := range c.info {
			info[n] = view.RoomInfo{UID: uid}
		}
		r.rt.vwt.mu.Lock()
		r.rt.vwt.info, r.rt.vwt.goneUIDs = info, c.gone
		r.rt.vwt.mu.Unlock()
		if got := r.rt.roomUID(c.room, c.deletion); got != c.want {
			t.Errorf("%s: uid %q, want %q", c.name, got, c.want)
		}
	}
}
