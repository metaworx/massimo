// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// notificationsRowsSQL writes into db, in the plain SQL of a schema since
// 0024, what migration 0105 reads beside the default roles: the owner
// olga; a role of the owner's with preferences, night, one without,
// watch, and integration-v0, as 0021 made it; integrations whose maximum
// is the role integration's whole set, read and preferences, read and
// setpoint, and a pending request's empty list; and preferences and pair
// disabled for every role by olga.
func notificationsRowsSQL(t *testing.T, ctx context.Context, db *sql.DB, at string) {
	t.Helper()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("%v: %s", err, q)
		}
	}
	exec(`INSERT INTO users (uuid, name, role_id, created_at, updated_at) SELECT ?, 'olga', id, ?, ? FROM roles WHERE key = ?`, newUUID(), at, at, RoleOwner)
	for key, caps := range map[string][]string{
		"night":          {"read", "preferences", "setpoint"},
		"watch":          {"read", "setpoint"},
		"integration-v0": {"read", "setpoint", "lock", "configure"},
	} {
		exec(`INSERT INTO roles (uuid, key, created_at, updated_at) VALUES (?, ?, ?, ?)`, newUUID(), key, at, at)
		for _, c := range caps {
			exec(`INSERT INTO role_capabilities (role_id, capability) SELECT id, ? FROM roles WHERE key = ?`, c, key)
		}
	}
	whole := `(SELECT json_group_array(capability ORDER BY capability) FROM role_capabilities WHERE role_id = (SELECT id FROM roles WHERE key = 'integration'))`
	for _, g := range []struct{ name, caps, state string }{
		{"whole", whole, "active"},
		{"reads", `'["preferences","read"]'`, "active"},
		{"sets", `'["read","setpoint"]'`, "disabled"},
		{"pending", `'[]'`, "pending"},
	} {
		exec(`INSERT INTO integrations (uuid, kind, name, max_caps, state, created_at, updated_at) VALUES (?, 'homeassistant', ?, `+g.caps+`, ?, ?, ?)`, newUUID(), g.name, g.state, at, at)
	}
	for _, c := range []string{"preferences", "pair"} {
		exec(`INSERT INTO capabilities_disabled (capability, disabled_at, disabled_by) SELECT ?, ?, id FROM users WHERE name = 'olga'`, c, at)
	}
}

// roleSetsIn are the sets of db's roles by key, each sorted.
func roleSetsIn(t *testing.T, db *sql.DB) map[string][]string {
	t.Helper()
	rows, err := db.Query(`SELECT r.key, coalesce(group_concat(c.capability), '') FROM roles r LEFT JOIN role_capabilities c ON c.role_id = r.id GROUP BY r.id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string][]string{}
	for rows.Next() {
		var key, caps string
		if err := rows.Scan(&key, &caps); err != nil {
			t.Fatal(err)
		}
		list := []string{}
		if caps != "" {
			list = strings.Split(caps, ",")
		}
		slices.Sort(list)
		out[key] = list
	}
	return out
}

// textsIn are the rows of a query of two columns, a name and a text, as
// the text by name.
func textsIn(t *testing.T, db *sql.DB, q string) map[string]string {
	t.Helper()
	rows, err := db.Query(q)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var name, text string
		if err := rows.Scan(&name, &text); err != nil {
			t.Fatal(err)
		}
		out[name] = text
	}
	return out
}

// Migration 0105 gives notifications exactly where preferences is (AP
// IntegrationLeftovers v1.1, Block 4, D11-A, D12-A): to every role whose
// set holds it, a role of the owner's alike, and to no other, guest,
// integration-v0 and owner, which holds every capability by code, among
// them; to every integration's maximum that holds it, the list sorted as
// the store writes it, the whole ceiling staying the whole ceiling; and a
// switch-off of preferences becomes one of notifications too, with its
// time and its user. No role's or integration's version or updated_at
// changes. It is additive (D16-A): binaries for 104, 26 and 100 open the
// file, and its down part, which removes what it added, takes the file
// back to the one at 104, its schema and every row.
func TestNotificationsMigration(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	clock := fixedClock()
	at104 := t.TempDir()
	migrateOnly(t, at104, migrationsUpTo(t, 104), clock)
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(Path(at104)))
	if err != nil {
		t.Fatal(err)
	}
	notificationsRowsSQL(t, ctx, db, formatTime(clock()))
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	dir := copyStore(t, at104)
	migrateOnly(t, dir, migrationsUpTo(t, 105), clock)
	before, after := rawDB(t, at104), rawDB(t, dir)

	sets, was := roleSetsIn(t, after), roleSetsIn(t, before)
	for key, gains := range map[string]bool{
		RoleOwner: false, RoleManager: true, RoleOperator: true, RoleGuest: false, RoleViewer: true, RoleIntegration: true,
		"night": true, "watch": false, "integration-v0": false,
	} {
		want := slices.Clone(was[key])
		if gains {
			want = append(want, "notifications")
			slices.Sort(want)
		}
		if !slices.Equal(sets[key], want) {
			t.Errorf("role %s: %v, want %v", key, sets[key], want)
		}
		if gains != slices.Contains(was[key], "preferences") {
			t.Errorf("role %s holds preferences at 104: %v", key, was[key])
		}
	}
	if len(sets) != 9 {
		t.Errorf("the roles: %v", sets)
	}

	ceiling := append(slices.Clone(was[RoleIntegration]), "notifications")
	written := func(caps ...string) string {
		t.Helper()
		b, err := json.Marshal(normalCaps(caps))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	maxima := textsIn(t, after, `SELECT name, max_caps FROM integrations`)
	for name, want := range map[string]string{
		"whole":   written(ceiling...),
		"reads":   `["notifications","preferences","read"]`,
		"sets":    `["read","setpoint"]`,
		"pending": `[]`,
	} {
		if maxima[name] != want {
			t.Errorf("the maximum of %s: %s, want %s", name, maxima[name], want)
		}
	}
	if want := written(sets[RoleIntegration]...); maxima["whole"] != want {
		t.Errorf("the whole ceiling %s, the role integration's set %s", maxima["whole"], want)
	}

	off := textsIn(t, after, `SELECT capability, disabled_at || ' ' || disabled_by FROM capabilities_disabled`)
	if len(off) != 3 || off["notifications"] == "" || off["notifications"] != off["preferences"] || off["pair"] == "" {
		t.Errorf("the capabilities disabled: %v", off)
	}

	for _, q := range []string{
		`SELECT key, version || ' ' || updated_at FROM roles`,
		`SELECT name, version || ' ' || updated_at FROM integrations`,
	} {
		if got, want := textsIn(t, after, q), textsIn(t, before, q); fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s: %v, at 104 %v", q, got, want)
		}
	}

	for _, reader := range []int{104, 26, 100} {
		copied := copyStore(t, dir)
		old, err := Open(copied, Options{Logger: quiet(), migrations: migrationsUpTo(t, reader), readerVersion: reader})
		if err != nil {
			t.Fatalf("a binary for %d: %v", reader, err)
		}
		if v, mr := old.SchemaVersion(); v != 105 || mr != 24 {
			t.Errorf("a binary for %d reads version %d, min_reader %d", reader, v, mr)
		}
		// In SQL, since this binary's reads of a role need later columns.
		if caps := textsIn(t, old.db, `SELECT r.key, c.capability FROM roles r JOIN role_capabilities c ON c.role_id = r.id WHERE r.key = 'viewer' AND c.capability = 'preferences'`); len(caps) != 1 {
			t.Errorf("a binary for %d reads the viewer: %v", reader, caps)
		}
		old.Close()
	}

	down, err := fs.ReadFile(embeddedMigrations(), "0105_notifications_capability.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	w, err := sql.Open("sqlite", "file:"+filepath.ToSlash(Path(dir)))
	if err != nil {
		t.Fatal(err)
	}
	// As massimo store downgrade undoes a version: its down part, then its
	// row of schema_version.
	for _, q := range []string{string(down), `DELETE FROM schema_version WHERE version = 105`} {
		if _, err := w.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	sameFile(t, at104, dir, nil)
}
