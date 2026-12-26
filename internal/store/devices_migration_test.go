// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"testing"
)

// Migration 0400 is additive, and its down part drops the devices table
// and the log's device_id column, taking the file back to 300, whose
// room_id and index stay (0300_log_setpoints). The down part leaves the devices table out of the row comparison
// through dropped; the log row it names keeps its room reference cleared.
func TestAdditiveMigration0400Devices(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	clock := fixedClock()
	at := formatTime(clock())
	dir := additiveMigration(t, 300, 400, "0400_devices", func(ctx context.Context, db *sql.DB) {
		exec := func(q string, args ...any) {
			t.Helper()
			if _, err := db.ExecContext(ctx, q, args...); err != nil {
				t.Fatal(err)
			}
		}
		exec(`INSERT INTO cubes (uuid, serial, configured, created_at, updated_at, origin) VALUES (?, 'KEQ0000100', 1, ?, ?, '')`, newUUID(), at, at)
		exec(`INSERT INTO rooms (uuid, cube_id, room_id, created_at, updated_at, origin) SELECT ?, id, 1, ?, ?, '' FROM cubes WHERE serial = 'KEQ0000100'`, newUUID(), at, at)
		exec(`INSERT INTO devices (uuid, device_key, key_tenant, life, serial, rf_address, type, cube_name, cube_id, room_id, started_at, created_at, updated_at, origin)
			SELECT ?, x'0000000000000000', '', 0, 'JEQ0000502', '0a0102', 'radiator_thermostat', 'Bad', c.id, r.id, ?, ?, ?, ''
			FROM cubes c JOIN rooms r ON r.cube_id = c.id AND r.room_id = 1 WHERE c.serial = 'KEQ0000100'`, newUUID(), at, at, at)
		exec(`INSERT INTO log (uuid, cube_id, time, kind, source, device, serial, data, room_id, device_id)
			SELECT ?, c.id, ?, 'state', 'device', '0a0102', 'JEQ0000502', '{}', r.id, d.id
			FROM cubes c JOIN rooms r ON r.cube_id = c.id AND r.room_id = 1
			JOIN devices d ON d.cube_id = c.id AND d.rf_address = '0a0102'
			WHERE c.serial = 'KEQ0000100'`, newUUID(), at)
	}, []string{"devices"})

	// A binary at the newest version reads the device and its room.
	s, err := Open(dir, Options{Logger: quiet(), Now: clock})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	cube, ok, err := s.Cube(ctx, "KEQ0000100")
	if err != nil || !ok {
		t.Fatalf("the cube: %v %v", ok, err)
	}
	rooms, err := s.Rooms(ctx, cube.ID)
	if err != nil || len(rooms) != 1 {
		t.Fatalf("the rooms: %+v %v", rooms, err)
	}
	devs, err := s.Devices(ctx, cube.ID)
	if err != nil || len(devs) != 1 || devs[0].RoomID != rooms[0].ID || devs[0].Serial != "JEQ0000502" {
		t.Fatalf("the devices: %+v %v", devs, err)
	}
}
