// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"path/filepath"
	"testing"
)

// A store of v0.20 (schema 204), one of main's with 0300_log_setpoints, one
// with 0301_config_runs and one with 0304_config_run_steps each go up to 0611
// and back to where they were, with a log row that has a room, and from 301
// a settings run: 0400 does not add the column and index 0300 has, and its
// down part leaves them (AP Apartments v1.6, Block 19).
func TestRenumberedMigrationsFromEarlierStores(t *testing.T) {
	t.Parallel()
	for _, from := range []int{204, 300, 301, 304} {
		t.Run(fmt.Sprint(from), func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			clock := fixedClock()
			at := formatTime(clock())
			atStart := t.TempDir()
			migrateOnly(t, atStart, migrationsUpTo(t, from), clock)
			dir := copyStore(t, atStart)
			exec := func(dir string, qs ...string) {
				t.Helper()
				db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(Path(dir)))
				if err != nil {
					t.Fatal(err)
				}
				defer db.Close()
				for _, q := range qs {
					if _, err := db.ExecContext(ctx, q); err != nil {
						t.Fatal(err)
					}
				}
			}
			// The room's row, and from 300 on the log's row with it, before
			// the upgrade; a file of 204 gets the room on the row after it.
			exec(dir,
				`INSERT INTO cubes (uuid, serial, configured, created_at, updated_at, origin) VALUES ('c', 'KEQ0000100', 1, '`+at+`', '`+at+`', '')`,
				`INSERT INTO rooms (uuid, cube_id, room_id, created_at, updated_at, origin) SELECT 'r', id, 1, '`+at+`', '`+at+`', '' FROM cubes`,
				`INSERT INTO log (uuid, cube_id, time, kind, data) SELECT 'l', id, '`+at+`', 'state', '{}' FROM cubes`)
			if from >= 301 {
				exec(dir,
					`INSERT INTO config_runs (uuid, cube_id, kind, state, started, alive) SELECT 'run', id, 'settings', 'done', '`+at+`', '`+at+`' FROM cubes`,
					`INSERT INTO config_run_values (run_id, pos, room, device, field, old, new, state) SELECT id, 0, 1, '0a0101', 'comfort', '20', '21', 'confirmed' FROM config_runs`)
			}
			const inRoom = `UPDATE log SET room_id = (SELECT id FROM rooms)`
			if from >= 300 {
				exec(dir, inRoom+`, set_by = 'user'`)
			}
			up := Options{Logger: quiet(), Now: clock}
			s, err := Open(dir, up)
			if err != nil {
				t.Fatal(err)
			}
			if v, mr := s.SchemaVersion(); v != 611 || mr != 405 {
				t.Fatalf("schema %d min_reader %d", v, mr)
			}
			if from >= 301 {
				var runs int
				if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM config_run_values`).Scan(&runs); err != nil || runs != 1 {
					t.Fatalf("the settings run at 611: %d %v", runs, err)
				}
			}
			if from == 204 {
				if _, err := s.db.ExecContext(ctx, inRoom); err != nil {
					t.Fatal(err)
				}
			}
			rows, err := s.Events(ctx, EventQuery{CubeIDs: []int64{1}})
			if err != nil || len(rows) != 1 || rows[0].RoomID == 0 || (from >= 300) != (rows[0].SetBy == "user") {
				t.Fatalf("the row at 611: %+v %v", rows, err)
			}
			s.Close()

			// Back: mail's, the units' and the raise by the store's downgrade, the
			// additive ones by their down parts, newest first.
			if _, err := Downgrade(dir, 404, up); err != nil {
				t.Fatal(err)
			}
			downs := []string{"0404_cubes_proxy_enabled", "0403_labels", "0402_apartments", "0401_devices_replaced", "0400_devices"}
			if from < 304 {
				downs = append(downs, "0304_config_run_steps", "0303_log_settled")
			}
			if from < 301 {
				downs = append(downs, "0301_config_runs")
			}
			if from == 204 {
				downs = append(downs, "0300_log_setpoints")
			}
			for _, name := range downs {
				b, err := fs.ReadFile(embeddedMigrations(), name+".down.sql")
				if err != nil {
					t.Fatal(err)
				}
				exec(dir, string(b))
			}
			db := rawDB(t, dir)
			if want, got := fileSchema(t, rawDB(t, atStart)), fileSchema(t, db); fmt.Sprint(got) != fmt.Sprint(want) {
				t.Fatalf("back:\n%v\nwant the schema of %d:\n%v", got, from, want)
			}
			var n int
			if from >= 301 {
				if err := db.QueryRowContext(ctx, `SELECT count(*) FROM config_run_values`).Scan(&n); err != nil || n != 1 {
					t.Fatalf("the settings run after the way back: %d %v", n, err)
				}
			}
			q := `SELECT count(*) FROM log`
			if from >= 300 {
				q += ` WHERE room_id = (SELECT id FROM rooms) AND set_by = 'user'`
			}
			if err := db.QueryRowContext(ctx, q).Scan(&n); err != nil || n != 1 {
				t.Fatalf("the log's row after the way back: %d %v", n, err)
			}
		})
	}
}
