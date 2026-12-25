// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Migration 0305 raises min_reader to 305 (D57-A): the file is copied first,
// a binary for 304 refuses it naming the downgrade, and the down part takes it
// back to the schema of 304, so that a rollback fails closed (below).
func TestScopeBoundMigrationRaises(t *testing.T) {
	t.Parallel()
	clock := fixedClock()
	at304 := t.TempDir()
	migrateOnly(t, at304, migrationsUpTo(t, 304), clock)
	dir := copyStore(t, at304)
	up := Options{Logger: quiet(), Now: clock, migrations: migrationsUpTo(t, 305)}
	s, err := Open(dir, up)
	if err != nil {
		t.Fatal(err)
	}
	if v, mr := s.SchemaVersion(); v != 305 || mr != 305 {
		t.Fatalf("schema %d min_reader %d", v, mr)
	}
	if _, err := os.Stat(Path(dir) + ".before-305"); err != nil {
		t.Fatalf("no copy before 0305: %v", err)
	}
	s.Close()
	for _, reader := range []int{304, 202} {
		old := Options{Logger: quiet(), migrations: migrationsUpTo(t, reader), readerVersion: reader}
		if _, err := Open(dir, old); !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), fmt.Sprintf("store downgrade -to %d", reader)) {
			t.Fatalf("a binary for %d: %v", reader, err)
		}
	}
	d, err := Downgrade(dir, 304, up)
	if err != nil || d.To != 304 || d.MinReader != 202 {
		t.Fatalf("downgrade %+v %v", d, err)
	}
	if want, got := fileSchema(t, rawDB(t, at304)), fileSchema(t, rawDB(t, dir)); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("after the down part:\n%v\nwant the schema of 304:\n%v", got, want)
	}
	// and a binary for 304 opens it
	old, err := Open(dir, Options{Logger: quiet(), migrations: migrationsUpTo(t, 304), readerVersion: 304})
	if err != nil {
		t.Fatalf("a binary for 304 after the downgrade: %v", err)
	}
	old.Close()
}

// The down part of 0305 disables every user that 305 scopes (D57-A), as the
// store's ScopeOf decides before it: a user that is not removed, not an
// owner and not disabled already, with a scope that is not nil. The test
// asks ScopeOf of each user, so that a later change to 9a's rules fails it.
// Sessions and keys are not touched, since a disabled user is refused
// whatever token it holds (the server's principalFor).
func TestScopeBoundDownDisablesTheScopedUsers(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	clock := fixedClock()
	at304 := t.TempDir()
	migrateOnly(t, at304, migrationsUpTo(t, 304), clock)
	dir := copyStore(t, at304)
	up := Options{Logger: quiet(), Now: clock, migrations: migrationsUpTo(t, 305)}
	s, err := Open(dir, up)
	if err != nil {
		t.Fatal(err)
	}
	at := formatTime(clock())
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := s.db.ExecContext(ctx, q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO roles (uuid, key, builtin, guest, created_at, updated_at, origin) VALUES (?, 'visitor', 0, 1, ?, ?, '')`, newUUID(), at, at)
	// name -> role key
	users := []struct{ name, role string }{
		{"builtin", RoleGuest},
		{"custom", "visitor"},
		{"flagged", RoleViewer},
		{"bound", RoleViewer},
		{"staying", RoleViewer},
		{"liver", RoleManager},   // a live row of a removed apartment
		{"ended", RoleManager},   // its only row deleted, its flag cleared: no scope
		{"ownerstay", RoleOwner}, // scoped by a restore's anomaly, never disabled
		{"owner", RoleOwner},
		{"manager", RoleManager},
		{"integ", RoleIntegration},
		{"off", RoleGuest},     // disabled already: its row is not written
		{"gone", RoleGuest},    // removed: no binary lets it in, it is left as it is
		{"maker", RoleManager}, // removed, the maker of orphan
		{"orphan", RoleViewer}, // bound to a removed maker
	}
	for _, u := range users {
		exec(`INSERT INTO users (uuid, name, display_name, role_id, created_at, updated_at, origin) SELECT ?, ?, ?, id, ?, ?, '' FROM roles WHERE key = ?`,
			"u-"+u.name, u.name, u.name, at, at, u.role)
	}
	exec(`UPDATE users SET scoped = 1 WHERE name = 'flagged'`)
	exec(`UPDATE users SET bound_by_maker = 1 WHERE name = 'bound'`)
	exec(`UPDATE users SET disabled = 1 WHERE name = 'off'`)
	exec(`UPDATE users SET deleted_at = ? WHERE name IN ('gone', 'maker')`, at)
	exec(`UPDATE users SET bound_by_maker = 1, invited_by = (SELECT id FROM users WHERE name = 'maker') WHERE name = 'orphan'`)
	// the apartment is removed: its rows scope all the same
	exec(`INSERT INTO apartments (uuid, key, name, time_zone, created_at, updated_at, deleted_at, origin) VALUES ('a-1', 'a1', 'First', '', ?, ?, ?, '')`, at, at, at)
	exec(`INSERT INTO apartment_users (uuid, apartment_id, user_uuid, starts_local, created_at, updated_at, origin) SELECT 's-2', id, 'u-liver', '2026-01-01T15:00', ?, ?, '' FROM apartments`, at, at)
	exec(`INSERT INTO apartment_users (uuid, apartment_id, user_uuid, starts_local, created_at, updated_at, origin) SELECT 's-3', id, 'u-ownerstay', '2026-01-01T15:00', ?, ?, '' FROM apartments`, at, at)
	exec(`UPDATE users SET scoped = 1 WHERE name = 'ownerstay'`)
	// a deleted row (a coming stay ended, or a purge), and the flag cleared:
	// unscoped in 0.22
	exec(`INSERT INTO apartment_users (uuid, apartment_id, user_uuid, starts_local, created_at, updated_at, deleted_at, origin) SELECT 's-4', id, 'u-ended', '2026-01-01T15:00', ?, ?, ?, '' FROM apartments`, at, at, at)
	// a live row, the flag cleared by hand
	exec(`INSERT INTO apartment_users (uuid, apartment_id, user_uuid, starts_local, created_at, updated_at, origin) SELECT 's-1', id, 'u-staying', '2026-01-01T15:00', ?, ?, '' FROM apartments`, at, at)
	exec(`UPDATE users SET scoped = 0 WHERE name = 'staying'`)
	// every user holds a session and a key
	secrets := map[string][]string{}
	for _, u := range users {
		var id int64
		if err := s.db.QueryRowContext(ctx, `SELECT id FROM users WHERE name = ?`, u.name).Scan(&id); err != nil {
			t.Fatal(err)
		}
		_, sess, err := s.AddSession(ctx, id, "browser", clock().Add(time.Hour), false)
		if err != nil {
			t.Fatal(err)
		}
		_, key, err := s.AddKey(ctx, id, KeyOptions{Label: "key"})
		if err != nil {
			t.Fatal(err)
		}
		secrets[u.name] = []string{sess, key}
	}
	// what 305 decides, by ScopeOf, for each user, and what the rows hold
	type was struct {
		id               int64
		scoped, disabled bool
		removed          bool
		version          int
	}
	before := map[string]was{}
	for _, u := range users {
		var w was
		var removed sql.NullString
		var dis int
		if err := s.db.QueryRowContext(ctx, `SELECT id, disabled, version, deleted_at FROM users WHERE name = ?`, u.name).Scan(&w.id, &dis, &w.version, &removed); err != nil {
			t.Fatal(err)
		}
		w.disabled, w.removed = dis == 1, removed.Valid
		sc, err := s.ScopeOf(ctx, User{ID: w.id}, clock())
		if err != nil {
			t.Fatalf("%s: %v", u.name, err)
		}
		w.scoped = sc != nil
		before[u.name] = w
	}
	for name, want := range map[string]bool{"builtin": true, "custom": true, "flagged": true, "bound": true, "staying": true, "liver": true,
		"ended": false, "owner": false, "manager": false, "integ": false, "orphan": true} {
		if before[name].scoped != want {
			t.Fatalf("ScopeOf %s: scoped %v, the fixture means %v", name, before[name].scoped, want)
		}
	}
	s.Close()

	if d, err := Downgrade(dir, 304, up); err != nil || d.To != 304 {
		t.Fatalf("downgrade %+v %v", d, err)
	}
	// read by SQL: this binary's queries name the columns 305 added
	db := rawDB(t, dir)
	for _, u := range users {
		var disabled, version, live int
		if err := db.QueryRow(`SELECT disabled, version, (SELECT count(*) FROM tokens WHERE user_id = users.id AND deleted_at IS NULL) FROM users WHERE name = ?`, u.name).Scan(&disabled, &version, &live); err != nil {
			t.Fatalf("%s: %v", u.name, err)
		}
		w := before[u.name]
		// the owner, the removed and the disabled are left as they are
		now := w.disabled || w.scoped && u.role != RoleOwner && !w.removed
		if (disabled == 1) != now {
			t.Errorf("%s (%s): disabled %d after the down part, want %v", u.name, u.role, disabled, now)
		}
		if bumped := version > w.version; bumped != (now && !w.disabled) {
			t.Errorf("%s: version %d after the down part, was %d", u.name, version, w.version)
		}
		// the tokens stay: the server refuses a disabled user whatever it holds
		if live != len(secrets[u.name]) {
			t.Errorf("%s: %d live tokens after the down part, want %d", u.name, live, len(secrets[u.name]))
		}
	}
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
