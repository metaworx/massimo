// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// Migration 0305 is additive, and its down part drops the table user_bounds
// and the columns it added, taking the file back to 304; a binary for 202 to
// 304 reads the file (min_reader stays 202).
func TestAdditiveMigration0305ScopeBound(t *testing.T) {
	t.Parallel()
	at := formatTime(fixedClock()())
	additiveMigration(t, 304, 305, "0305_scope_bound", func(ctx context.Context, db *sql.DB) {
		exec := func(q string, args ...any) {
			t.Helper()
			if _, err := db.ExecContext(ctx, q, args...); err != nil {
				t.Fatal(err)
			}
		}
		exec(`INSERT INTO users (uuid, name, display_name, role_id, created_at, updated_at, origin, bound_by_maker, scoped)
			SELECT ?, 'bob', 'Bob', id, ?, ?, '', 1, 1 FROM roles WHERE key = 'guest'`, newUUID(), at, at)
		exec(`INSERT INTO user_bounds (user_id, room_uuid, created_at) SELECT id, ?, ? FROM users WHERE name = 'bob'`, newUUID(), at)
		exec(`INSERT INTO roles (uuid, key, builtin, guest, created_at, updated_at, origin) VALUES (?, 'visitor', 0, 1, ?, ?, '')`, newUUID(), at, at)
	}, []string{"user_bounds"}, 202)
}

// The migration flags the built-in guest role, and every user that holds a
// stay row, and no other; the rows it finds keep what they had.
func TestMigration0305FindsTheRows(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	clock := fixedClock()
	migrateOnly(t, dir, migrationsUpTo(t, 304), clock)
	at := formatTime(clock())
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(Path(dir)))
	if err != nil {
		t.Fatal(err)
	}
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	for _, n := range []string{"anna", "bob", "carl", "dora"} {
		exec(`INSERT INTO users (uuid, name, display_name, role_id, created_at, updated_at, origin) SELECT ?, ?, ?, id, ?, ?, '' FROM roles WHERE key = 'manager'`, "u-"+n, n, n, at, at)
	}
	exec(`INSERT INTO apartments (uuid, key, name, time_zone, created_at, updated_at, origin) VALUES ('a-1', 'a1', 'First', '', ?, ?, '')`, at, at)
	// bob holds a live row, carl a deleted one, dora's row names a removed apartment
	exec(`INSERT INTO apartment_users (uuid, apartment_id, user_uuid, starts_local, created_at, updated_at, origin) SELECT 's-1', id, 'u-bob', '2026-01-01T15:00', ?, ?, '' FROM apartments`, at, at)
	exec(`INSERT INTO apartment_users (uuid, apartment_id, user_uuid, starts_local, created_at, updated_at, deleted_at, origin) SELECT 's-2', id, 'u-carl', '2026-01-01T15:00', ?, ?, ?, '' FROM apartments`, at, at, at)
	exec(`UPDATE apartments SET deleted_at = ?`, at)
	exec(`INSERT INTO apartment_users (uuid, apartment_id, user_uuid, starts_local, created_at, updated_at, origin) SELECT 's-3', id, 'u-dora', '2026-01-01T15:00', ?, ?, '' FROM apartments`, at, at)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	migrateOnly(t, dir, migrationsUpTo(t, 305), clock)

	s := open(t, dir)
	roles, err := s.Roles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range roles {
		if want := r.Key == RoleGuest; r.Guest != want {
			t.Errorf("role %s: guest %v, want %v", r.Key, r.Guest, want)
		}
	}
	for name, want := range map[string]bool{"anna": false, "bob": true, "carl": false, "dora": true} {
		u, ok, err := s.User(ctx, name)
		if err != nil || !ok || u.Scoped != want || u.BoundByMaker {
			t.Errorf("%s: scoped %v bound %v (%v %v), want scoped %v", name, u.Scoped, u.BoundByMaker, ok, err, want)
		}
	}
}
