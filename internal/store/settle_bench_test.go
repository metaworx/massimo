// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"
)

// commandData is a command line's data, by its key, whether it is
// acknowledged and its state.
const commandData = `{"kind":"command","key":"%s","ok":%s,"source":"device","level":"info","device":"0abc01","serial":"MEQ0000001","summary":{"key":"%s","state":"%s","command":"s","room":"Room 1","setpoint":20.5,"mode":"manual","attempt":1,"duty_pct":12,"free_slots":50}}`

// fillSettling writes n rows of a Cube as a schema before 0300 has them,
// over thirty devices: a third are holds that ended, one in 100 a failed
// backup and one in 100 one that worked, one in 1000 a failed command
// nothing settles, one in 30 a command sent and one in 30 a command of
// another key acknowledged, the rest states.
func fillSettling(t testing.TB, db *sql.DB, cube int64, n int, start time.Time, step time.Duration) {
	t.Helper()
	command := func(key, ok, state string) string { return fmt.Sprintf(commandData, key, ok, key, state) }
	if _, err := db.Exec(`WITH RECURSIVE n(i) AS (SELECT 0 UNION ALL SELECT i + 1 FROM n WHERE i < ? - 1),
			k(i, kind, level) AS (SELECT i, CASE WHEN i % 3 = 1 THEN 'hold' WHEN i % 100 IN (0, 50) THEN 'backup' WHEN i % 1000 = 6 OR i % 20 IN (8, 16) THEN 'command' ELSE 'state' END,
				CASE WHEN i % 3 = 1 OR i % 100 = 0 OR i % 1000 = 6 THEN 4 ELSE 0 END FROM n)
		INSERT INTO log (uuid, cube_id, time, kind, source, level, device, serial, data)
		SELECT printf('settling-%d', i), ?, strftime('%Y-%m-%dT%H:%M:%fZ', ? + i * ?, 'unixepoch'), kind, 'device', level,
			printf('0abc%02d', i / 7 % 30), printf('MEQ00000%02d', i / 7 % 30),
			CASE WHEN kind = 'state' THEN ? WHEN kind != 'command' THEN '{"kind":"' || kind || '","key":"k","ends":"2026-01-01T00:00:00Z"}'
				WHEN level = 4 THEN ? WHEN i % 20 = 8 THEN ? ELSE ? END FROM k`,
		n, cube, float64(start.UnixMilli())/1000, step.Seconds(), stateData,
		command("lost", "false", "failed"), command("set", "false", "sent"), command("set", "true", "acknowledged")); err != nil {
		t.Fatal(err)
	}
}

// What migration 0301 and what follows it cost on a log of
// MASSIMO_STORE_BENCH_ROWS rows (90,000), a third of them warnings, at
// 204, the version before 0300: 0301's statements alone, the open that
// takes 0300 and 0301, its copy of the file included, the backfill, and
// the downgrade to 204, its copy included (docs/store.md section 5,
// "Migrations").
// MASSIMO_STORE_BENCH_COPY is not read: the rows are its own.
func BenchmarkLogSettled(b *testing.B) {
	rows := 90000
	if v := os.Getenv("MASSIMO_STORE_BENCH_ROWS"); v != "" {
		var err error
		if rows, err = strconv.Atoi(v); err != nil {
			b.Fatalf("MASSIMO_STORE_BENCH_ROWS: %v", err)
		}
	} else if testing.Short() {
		rows = 3000
	}
	ctx := context.Background()
	statements := func(name string) string {
		up, err := fs.ReadFile(embeddedMigrations(), name)
		if err != nil {
			b.Fatal(err)
		}
		return string(up)
	}
	before, up := statements("0300_log_setpoints.sql"), statements("0301_log_settled.sql")
	took := func(name string, f func()) {
		b.Helper()
		began := time.Now()
		f()
		b.ReportMetric(float64(time.Since(began).Milliseconds()), name+"-ms")
	}
	for b.Loop() {
		dir := b.TempDir()
		migrateOnly(b, dir, migrationsUpTo(b, 204), time.Now)
		db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(Path(dir)))
		if err != nil {
			b.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO cubes (uuid, serial, created_at, updated_at) VALUES ('c', 'KEQ0000001', '2026-01-01T00:00:00.000Z', '2026-01-01T00:00:00.000Z')`); err != nil {
			b.Fatal(err)
		}
		fillSettling(b, db, 1, rows, time.Now().UTC().Add(-29*24*time.Hour), 28*24*time.Hour/time.Duration(rows))
		if _, err := db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
			b.Fatal(err)
		}
		if fi, err := os.Stat(Path(dir)); err == nil {
			b.ReportMetric(float64(fi.Size())/1e6, "file-MB")
		}
		tx, err := db.Begin()
		if err != nil {
			b.Fatal(err)
		}
		if _, err := tx.Exec(before); err != nil {
			b.Fatal(err)
		}
		took("statements", func() {
			if _, err := tx.Exec(up); err != nil {
				b.Fatal(err)
			}
		})
		if err := tx.Rollback(); err != nil {
			b.Fatal(err)
		}
		db.Close()
		var s *Store
		took("open", func() {
			if s, err = Open(dir, Options{Version: "bench", Logger: quiet()}); err != nil {
				b.Fatal(err)
			}
		})
		if err := s.SetSettler(ctx, testSettler()); err != nil {
			b.Fatal(err)
		}
		took("backfill", func() {
			if err := s.BackfillSettled(ctx); err != nil {
				b.Fatal(err)
			}
		})
		open, err := s.Events(ctx, EventQuery{CubeID: 1, Open: true})
		if err != nil || slices.ContainsFunc(open, func(e Event) bool { return e.Kind == "hold" }) {
			b.Fatalf("the open rows after the backfill: %d, %v", len(open), err)
		}
		if err := s.Close(); err != nil {
			b.Fatal(err)
		}
		took("downgrade", func() {
			if _, err := Downgrade(dir, 204, Options{Version: "bench", Logger: quiet()}); err != nil {
				b.Fatal(err)
			}
		})
	}
}
