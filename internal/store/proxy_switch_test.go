// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"testing"
)

// Migration 0404 is additive, and its down part drops the Cubes' column
// proxy_enabled, taking the file back to 403; a binary for 202 to 403
// reads the file. Every row the migration finds has the switch on.
func TestAdditiveMigration0404ProxyEnabled(t *testing.T) {
	t.Parallel()
	at := formatTime(fixedClock()())
	filled := additiveMigration(t, 403, 404, "0404_cubes_proxy_enabled", func(ctx context.Context, db *sql.DB) {
		if _, err := db.ExecContext(ctx, `INSERT INTO cubes (uuid, serial, configured, created_at, updated_at, origin) VALUES (?, 'KEQ0000000', 0, ?, ?, '')`, newUUID(), at, at); err != nil {
			t.Fatal(err)
		}
	}, nil, 202)
	s := open(t, filled)
	c, ok, err := s.Cube(context.Background(), "KEQ0000000")
	if err != nil || !ok || c.ProxyOff {
		t.Fatalf("the row the migration found: %+v %v %v", c, ok, err)
	}
}

// The Cube's proxy switch is on for a new row, kept by UpdateCube, and
// kept when a removed row is restored.
func TestCubeProxyEnabled(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ctx := context.Background()
	c, err := s.AddCube(ctx, Cube{Serial: "KEQ0000001", Configured: true}, 0)
	if err != nil || c.ProxyOff {
		t.Fatalf("a new Cube's switch: %+v %v", c, err)
	}
	var col bool
	if err := s.db.QueryRow(`SELECT proxy_enabled FROM cubes WHERE id = ?`, c.ID).Scan(&col); err != nil || !col {
		t.Fatalf("the column: %v %v", col, err)
	}
	off, err := s.UpdateCube(ctx, "KEQ0000001", func(c *Cube) error { c.ProxyOff = true; return nil }, 0)
	if err != nil || !off.ProxyOff {
		t.Fatalf("switch off: %+v %v", off, err)
	}
	if err := s.db.QueryRow(`SELECT proxy_enabled FROM cubes WHERE id = ?`, c.ID).Scan(&col); err != nil || col {
		t.Fatalf("the column after off: %v %v", col, err)
	}
	if got, ok, err := s.CubeByID(ctx, c.ID); err != nil || !ok || !got.ProxyOff {
		t.Fatalf("by id: %+v %v %v", got, ok, err)
	}
	if _, err := s.RemoveCube(ctx, "KEQ0000001", 0); err != nil {
		t.Fatal(err)
	}
	back, err := s.AddCube(ctx, Cube{Serial: "KEQ0000001", Configured: true, ProxyOff: true, UUID: off.UUID}, 0)
	if err != nil || !back.ProxyOff {
		t.Fatalf("a restored row: %+v %v", back, err)
	}
}

// A file at 403, which has no column proxy_enabled, opened read-only (it
// is not migrated: massimo config before the next start) shows its Cubes,
// their proxy switch on.
func TestReadOnlyCubesOfAFileBeforeMigration0404(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	migrateOnly(t, dir, migrationsUpTo(t, 403), fixedClock())
	s := newStore(dir, Options{Logger: quiet(), Now: fixedClock()})
	if err := s.open(false); err != nil {
		t.Fatal(err)
	}
	id := oldCube(t, s, "KEQ0000001")
	s.Close()
	ro, err := OpenReadOnly(dir, Options{Logger: quiet()})
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	ctx := context.Background()
	rows, err := ro.Cubes(ctx)
	if err != nil || len(rows) != 1 || rows[0].Serial != "KEQ0000001" || rows[0].ProxyOff {
		t.Fatalf("the Cubes of a 403 file: %+v %v", rows, err)
	}
	if c, ok, err := ro.CubeByID(ctx, id); err != nil || !ok || c.ProxyOff {
		t.Fatalf("by id: %+v %v %v", c, ok, err)
	}
	if c, ok, err := ro.Cube(ctx, "KEQ0000001"); err != nil || !ok || c.ProxyOff {
		t.Fatalf("by serial: %+v %v %v", c, ok, err)
	}
}
