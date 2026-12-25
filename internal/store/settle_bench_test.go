// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"
)

// fillSettling writes n rows of a Cube as a schema before 0300 has them:
// a third are holds that ended, one in 100 a failed backup and one in 100
// one that worked, one in 1000 a failed command nothing settles, the
// rest states.
func fillSettling(t testing.TB, db *sql.DB, cube int64, n int, start time.Time, step time.Duration) {
	t.Helper()
	if _, err := db.Exec(`WITH RECURSIVE n(i) AS (SELECT 0 UNION ALL SELECT i + 1 FROM n WHERE i < ? - 1),
			k(i, kind, level) AS (SELECT i, CASE WHEN i % 3 = 1 THEN 'hold' WHEN i % 100 IN (0, 50) THEN 'backup' WHEN i % 1000 = 6 THEN 'command' ELSE 'state' END,
				CASE WHEN i % 3 = 1 OR i % 100 = 0 OR i % 1000 = 6 THEN 4 ELSE 0 END FROM n)
		INSERT INTO log (uuid, cube_id, time, kind, source, level, device, serial, data)
		SELECT printf('settling-%d', i), ?, strftime('%Y-%m-%dT%H:%M:%fZ', ? + i * ?, 'unixepoch'), kind, 'device', level,
			printf('0abc%02d', i % 30), printf('MEQ00000%02d', i % 30),
			CASE kind WHEN 'state' THEN ? ELSE '{"kind":"' || kind || '","key":"k","ends":"2026-01-01T00:00:00Z"}' END FROM k`,
		n, cube, float64(start.UnixMilli())/1000, step.Seconds(), stateData); err != nil {
		t.Fatal(err)
	}
}

// What migration 0300 and what follows it cost on a log of
// MASSIMO_STORE_BENCH_ROWS rows (90,000), a third of them warnings: the
// migration's statements alone, the open that takes them, its copy of the
// file included, the backfill, and the downgrade, its copy included
// (docs/store.md section 5, "Migrations").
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
	up, err := fs.ReadFile(embeddedMigrations(), "0300_log_settled.sql")
	if err != nil {
		b.Fatal(err)
	}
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
		took("statements", func() {
			tx, err := db.Begin()
			if err != nil {
				b.Fatal(err)
			}
			defer tx.Rollback()
			if _, err := tx.Exec(string(up)); err != nil {
				b.Fatal(err)
			}
		})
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
