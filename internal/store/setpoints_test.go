// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"slices"
	"testing"
	"time"
)

// 0300 is additive: a binary for 204 or 202 reads the file, and its down
// part takes the columns and indexes away with every row kept.
func TestLogSetpointsMigration(t *testing.T) {
	t.Parallel()
	dir := additiveMigration(t, 204, 300, "0300_log_setpoints", func(ctx context.Context, db *sql.DB) {
		if _, err := db.ExecContext(ctx, `INSERT INTO log (uuid, time, kind, data, set_by) VALUES ('l', '2026-12-25T10:00:00.000Z', 'state', '{}', 'user')`); err != nil {
			t.Fatal(err)
		}
	}, nil, 202)
	s := open(t, dir)
	page, err := s.Events(t.Context(), EventQuery{Setpoints: true})
	if err != nil || len(page) != 1 || page[0].SetBy != "user" || page[0].RoomID != 0 {
		t.Fatalf("%+v %v", page, err)
	}
}

// A line keeps its room and who changed its setpoint; the room and the
// setpoint filters give what they name, alone and together.
func TestEventsRoomAndSetpoints(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ctx := context.Background()
	c, err := s.AddCube(ctx, Cube{Serial: "KEQ0000001", Configured: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	rooms, err := s.SyncRooms(ctx, c.ID, []uint8{1, 2})
	if err != nil || len(rooms) != 2 {
		t.Fatalf("%+v %v", rooms, err)
	}
	one, two := rooms[0].ID, rooms[1].ID
	// In the order written, so that a page is in reverse.
	rows := []struct {
		room  int64
		setBy string
	}{{one, ""}, {one, "user"}, {one, "program"}, {two, "device"}, {0, "program"}, {0, ""}, {one, "linked"}}
	for _, r := range rows {
		if err := s.InsertEvent(ctx, Event{CubeID: c.ID, Time: time.Now(), Kind: "state", Data: []byte(`{}`), RoomID: r.room, SetBy: r.setBy}); err != nil {
			t.Fatal(err)
		}
	}
	for name, q := range map[string]struct {
		q    EventQuery
		want []int // indexes of rows
	}{
		"all":                   {EventQuery{}, []int{6, 5, 4, 3, 2, 1, 0}},
		"a room":                {EventQuery{RoomID: one}, []int{6, 2, 1, 0}},
		"setpoints":             {EventQuery{Setpoints: true}, []int{6, 4, 3, 2, 1}},
		"a room's setpoints":    {EventQuery{RoomID: one, Setpoints: true}, []int{6, 2, 1}},
		"without the program":   {EventQuery{Setpoints: true, NoProgram: true}, []int{3, 1}},
		"no program alone":      {EventQuery{NoProgram: true}, []int{3, 1}},
		"a room, not by itself": {EventQuery{RoomID: one, NoProgram: true}, []int{1}},
	} {
		q.q.CubeID = c.ID
		page, err := s.Events(ctx, q.q)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var got []int
		for _, e := range page {
			i := int(e.ID) - 1
			if e.RoomID != rows[i].room || e.SetBy != rows[i].setBy {
				t.Errorf("%s: row %d is %d %q, want %d %q", name, i, e.RoomID, e.SetBy, rows[i].room, rows[i].setBy)
			}
			got = append(got, i)
		}
		if !slices.Equal(got, q.want) {
			t.Errorf("%s: rows %v, want %v", name, got, q.want)
		}
	}
}

// A line that names a room whose row is gone is written without it, alone
// and in a batch, and the lines beside it keep theirs.
func TestEventsKeptWithoutARemovedRoom(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ctx := context.Background()
	c, err := s.AddCube(ctx, Cube{Serial: "KEQ0000001", Configured: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	rooms, err := s.SyncRooms(ctx, c.ID, []uint8{1, 2})
	if err != nil || len(rooms) != 2 {
		t.Fatalf("%+v %v", rooms, err)
	}
	stays, gone := rooms[0].ID, rooms[1].ID
	if _, err := s.db.Exec(`DELETE FROM rooms WHERE id = ?`, gone); err != nil {
		t.Fatal(err)
	}
	line := func(room int64) Event {
		return Event{CubeID: c.ID, Kind: "state", Data: []byte(`{}`), RoomID: room, SetBy: "user"}
	}
	if err := s.InsertEvent(ctx, line(gone)); err != nil {
		t.Fatal(err)
	}
	if err := s.writeEvents(ctx, []Event{line(stays), line(gone), line(stays)}); err != nil {
		t.Fatal(err)
	}
	page, err := s.Events(ctx, EventQuery{CubeID: c.ID})
	if err != nil {
		t.Fatal(err)
	}
	var got []int64
	for _, e := range page {
		got = append(got, e.RoomID)
		if e.SetBy != "user" {
			t.Errorf("row %d: set_by %q", e.ID, e.SetBy)
		}
	}
	if want := []int64{stays, 0, stays, 0}; !slices.Equal(got, want) {
		t.Errorf("rooms %v, want %v", got, want)
	}
}

// pageShape is a page of TestEventsPageQuery.
type pageShape = struct {
	name string
	q    EventQuery
}

// setpointRows gives Cube a's rows rooms and sources, one row in 40 a
// setpoint change, half of them the week programme's, and returns the
// room the setpoint pages ask.
func setpointRows(t *testing.T, s *Store, cube int64) int64 {
	t.Helper()
	two, err := s.SyncRooms(t.Context(), cube, []uint8{1, 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE log SET room_id = CASE WHEN id % 3 = 0 THEN ? ELSE ? END WHERE cube_id = ?`, two[1].ID, two[0].ID, cube); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Exec(`UPDATE log SET set_by = CASE WHEN id % 80 = 0 THEN 'program' ELSE 'device' END WHERE cube_id = ? AND id % 40 = 0`, cube); err != nil {
		t.Fatal(err)
	}
	return two[0].ID
}

// setpointShapes are the pages of a room and of the setpoint changes, of
// Cube a (n rows) and b, and the index each walk of them reads.
func setpointShapes(a, b, room, command int64, n int, since, before time.Time) ([]pageShape, map[string]string) {
	shapes := []pageShape{
		{"a room", EventQuery{CubeID: a, RoomID: room}},
		{"a room's setpoints", EventQuery{CubeID: a, RoomID: room, Setpoints: true}},
		{"a room's setpoints, before", EventQuery{CubeID: a, RoomID: room, Setpoints: true, BeforeID: int64(n / 2)}},
		{"a room's setpoints, no program", EventQuery{CubeID: a, RoomID: room, Setpoints: true, NoProgram: true}},
		{"setpoints", EventQuery{CubeID: a, Setpoints: true}},
		{"setpoints, no program", EventQuery{CubeID: a, Setpoints: true, NoProgram: true}},
		{"a device's setpoints", EventQuery{CubeID: a, Serial: "MEQ0000009", Setpoints: true}},
		{"setpoints forward", EventQuery{CubeID: a, Forward: true, AfterID: int64(n / 2), Setpoints: true}},
		{"setpoints since and before", EventQuery{CubeID: a, Since: since, Before: before, Setpoints: true}},
		{"setpoints of several Cubes, with the server's", EventQuery{CubeIDs: []int64{a, b}, Server: true, Setpoints: true}},
		// What the log's routes add (AP SetpointHistory v1.2, Block 5): a
		// room's page forward, and the setpoint filter with a kind.
		{"a room's setpoints forward", EventQuery{CubeID: a, Forward: true, AfterID: int64(n / 2), RoomID: room, Setpoints: true}},
		{"setpoints of a kind", EventQuery{CubeID: a, Kind: "state", Setpoints: true}},
	}
	// A scoped reader's windows with a room, the setpoint filter and a
	// command (AP Apartments v1.6, Block 19 item 2).
	win := []LogWindow{{RoomID: room, CubeID: a, From: since, To: before}}
	in := func(q EventQuery) EventQuery {
		q.CubeIDs, q.Windows = []int64{a}, win
		return q
	}
	shapes = append(shapes,
		pageShape{"windows, a room", in(EventQuery{RoomID: room})},
		pageShape{"windows, a room forward", in(EventQuery{RoomID: room, Forward: true})},
		pageShape{"windows, a room of a kind", in(EventQuery{RoomID: room, Kind: "state"})},
		pageShape{"windows, a room's setpoints", in(EventQuery{RoomID: room, Setpoints: true})},
		pageShape{"windows, a room's setpoints forward", in(EventQuery{RoomID: room, Setpoints: true, Forward: true})},
		pageShape{"windows, setpoints", in(EventQuery{Setpoints: true})},
		pageShape{"windows, setpoints, no program", in(EventQuery{Setpoints: true, NoProgram: true})},
		pageShape{"windows, a room's setpoints, no program", in(EventQuery{RoomID: room, Setpoints: true, NoProgram: true})},
		pageShape{"windows, a command", in(EventQuery{CommandID: command})},
		pageShape{"windows, a room, a command", in(EventQuery{RoomID: room, CommandID: command})},
		pageShape{"windows, setpoints, a command", in(EventQuery{Setpoints: true, CommandID: command})},
	)
	return shapes, map[string]string{
		"a room's setpoints": "log_set_room", "a room's setpoints, before": "log_set_room", "a room's setpoints, no program": "log_set_room",
		"setpoints": "log_set", "setpoints, no program": "log_set", "a device's setpoints": "log_cube_serial",
		"setpoints forward": "log_set", "setpoints since and before": "log_set", "setpoints of several Cubes, with the server's": "log_set",
		"a room's setpoints forward": "log_set_room",
		"windows, a room":            "log_room_time", "windows, a room forward": "log_room_time", "windows, a room of a kind": "log_room_time",
		"windows, a room's setpoints": "log_set_room", "windows, a room's setpoints forward": "log_set_room",
		"windows, setpoints":             "log_set",
		"windows, setpoints, no program": "log_set", "windows, a room's setpoints, no program": "log_set_room",
		"windows, a command": "log_command", "windows, a room, a command": "log_command", "windows, setpoints, a command": "log_command",
	}
}
