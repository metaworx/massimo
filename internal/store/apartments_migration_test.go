// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"
)

// Migration 0302 is additive, and its down part drops the three tables of
// the apartments, the Cubes' column tz_rules and the capability, taking the
// file back to 301; a binary for 202 to 301 reads the file. The check on
// the stay's dates is the schema's.
func TestAdditiveMigration0302Apartments(t *testing.T) {
	t.Parallel()
	at := formatTime(fixedClock()())
	additiveMigration(t, 301, 302, "0302_apartments", func(ctx context.Context, db *sql.DB) {
		exec := func(q string, args ...any) {
			t.Helper()
			if _, err := db.ExecContext(ctx, q, args...); err != nil {
				t.Fatal(err)
			}
		}
		exec(`INSERT INTO apartments (uuid, key, name, time_zone, created_at, updated_at, origin) VALUES (?, 'a1', 'First', 'Europe/Zurich', ?, ?, '')`, newUUID(), at, at)
		exec(`INSERT INTO cubes (uuid, serial, configured, created_at, updated_at, origin, tz_rules) VALUES (?, 'KEQ0000000', 0, ?, ?, '', '{"winter":{},"summer":{}}')`, newUUID(), at, at)
		exec(`INSERT INTO apartment_rooms (apartment_id, room_uuid, created_at) SELECT id, ?, ? FROM apartments`, newUUID(), at)
		exec(`INSERT INTO apartment_users (uuid, apartment_id, user_uuid, starts_local, ends_local, created_at, updated_at, origin)
			SELECT ?, id, ?, '2026-01-01T15:00', '2026-01-02T11:00', ?, ?, '' FROM apartments`, newUUID(), newUUID(), at, at)
		_, err := db.ExecContext(ctx, `INSERT INTO apartment_users (uuid, apartment_id, user_uuid, starts_local, ends_local, created_at, updated_at, origin)
			SELECT ?, id, ?, '2026-01-02T11:00', '2026-01-02T11:00', ?, ?, '' FROM apartments`, newUUID(), newUUID(), at, at)
		if err == nil {
			t.Error("a stay whose start is not before its end was written")
		}
	}, []string{"apartments", "apartment_rooms", "apartment_users"}, 202)
}

// The down part of 0302 takes the capability apartments out of every
// table that holds capabilities, as 0105's takes notifications out, and
// leaves the other capabilities where they are.
func TestMigration0302DownRemovesTheCapability(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	migrateOnly(t, dir, migrationsUpTo(t, 302), fixedClock())
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(Path(dir)))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	at := formatTime(fixedClock()())
	for _, q := range []string{
		`INSERT INTO roles (uuid, key, builtin, created_at, updated_at) VALUES ('` + newUUID() + `', 'keeper', 0, '` + at + `', '` + at + `')`,
		`INSERT INTO role_capabilities (role_id, capability) SELECT id, 'apartments' FROM roles WHERE key = 'keeper'`,
		`INSERT INTO role_capabilities (role_id, capability) SELECT id, 'read' FROM roles WHERE key = 'keeper'`,
		`INSERT INTO capabilities_disabled (capability, disabled_at) VALUES ('apartments', '` + at + `'), ('lock', '` + at + `')`,
		`INSERT INTO capabilities_second_factor (capability, set_at) VALUES ('apartments', '` + at + `'), ('restart', '` + at + `')`,
	} {
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	down, err := fs.ReadFile(embeddedMigrations(), "0302_apartments.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, string(down)); err != nil {
		t.Fatal(err)
	}
	for _, tb := range []string{"role_capabilities", "capabilities_disabled", "capabilities_second_factor"} {
		var held, others int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FILTER (WHERE capability = 'apartments'), COUNT(*) FILTER (WHERE capability <> 'apartments') FROM `+tb).Scan(&held, &others); err != nil {
			t.Fatal(err)
		}
		if held != 0 || others == 0 {
			t.Errorf("%s after the down part: %d rows of apartments, %d of the others", tb, held, others)
		}
	}
}
