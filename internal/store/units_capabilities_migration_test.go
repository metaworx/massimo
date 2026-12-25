// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"testing"
)

// Migration 0307 gives units.read wherever read is and units.control
// wherever setpoint is, a guest role excepted (AP HeatSource v1.3, Block 2,
// D9-A): to the default roles and roles of the owner's alike, a custom
// guest role among them, and to every integration's maximum, the list
// sorted as the store writes it. A switch-off and a second-factor mark of
// read come to units.read and of setpoint to units.control, with their time
// and user, another capability's to neither (D17-A). No version or
// updated_at changes, a binary for 305 opens the file, and the down part
// takes every set, maximum, switch-off and mark back.
func TestUnitsCapabilitiesMigration(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	clock := fixedClock()
	at306 := t.TempDir()
	migrateOnly(t, at306, migrationsUpTo(t, 306), clock)
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(Path(at306)))
	if err != nil {
		t.Fatal(err)
	}
	at := formatTime(clock())
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.ExecContext(ctx, q, args...); err != nil {
			t.Fatalf("%v: %s", err, q)
		}
	}
	for key, caps := range map[string][]string{
		"night":   {"read", "setpoint"},
		"watch":   {"read"},
		"blind":   {"setpoint"},
		"silent":  {"preferences"},
		"visitor": {"read", "setpoint"},
	} {
		exec(`INSERT INTO roles (uuid, key, guest, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`, newUUID(), key, key == "visitor", at, at)
		for _, c := range caps {
			exec(`INSERT INTO role_capabilities (role_id, capability) SELECT id, ? FROM roles WHERE key = ?`, c, key)
		}
	}
	for name, caps := range map[string]string{
		"sets":    `["read","setpoint"]`,
		"reads":   `["preferences","read"]`,
		"blind":   `["setpoint"]`,
		"pending": `[]`,
	} {
		exec(`INSERT INTO integrations (uuid, kind, name, max_caps, state, created_at, updated_at) VALUES (?, 'homeassistant', ?, ?, 'active', ?, ?)`, newUUID(), name, caps, at, at)
	}
	exec(`INSERT INTO users (uuid, name, role_id, created_at, updated_at) SELECT ?, 'olga', id, ?, ? FROM roles WHERE key = ?`, newUUID(), at, at, RoleOwner)
	for _, c := range []string{"read", "setpoint", "pair"} {
		exec(`INSERT INTO capabilities_disabled (capability, disabled_at, disabled_by) SELECT ?, ?, id FROM users WHERE name = 'olga'`, c, at)
	}
	for _, c := range []string{"read", "setpoint", "lock"} {
		exec(`INSERT INTO capabilities_second_factor (capability, set_at, set_by) SELECT ?, ?, id FROM users WHERE name = 'olga'`, c, at)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	dir := copyStore(t, at306)
	migrateOnly(t, dir, migrationsUpTo(t, 307), clock)
	before, after := rawDB(t, at306), rawDB(t, dir)
	sets, was := roleSetsIn(t, after), roleSetsIn(t, before)
	both, seen, controlled := []string{"units.control", "units.read"}, []string{"units.read"}, []string{"units.control"}
	for key, gains := range map[string][]string{
		RoleOwner: nil, RoleManager: both, RoleOperator: both, RoleGuest: seen, RoleViewer: seen, RoleIntegration: both,
		"night": both, "watch": seen, "blind": controlled, "silent": nil, "visitor": seen,
	} {
		want := append(slices.Clone(was[key]), gains...)
		slices.Sort(want)
		if !slices.Equal(sets[key], want) {
			t.Errorf("role %s: %v, want %v", key, sets[key], want)
		}
	}
	if len(sets) != len(was) {
		t.Errorf("the roles: %v", sets)
	}
	maxima := textsIn(t, after, `SELECT name, max_caps FROM integrations`)
	for name, want := range map[string]string{
		"sets":    `["read","setpoint","units.control","units.read"]`,
		"reads":   `["preferences","read","units.read"]`,
		"blind":   `["setpoint","units.control"]`,
		"pending": `[]`,
	} {
		if maxima[name] != want {
			t.Errorf("the maximum of %s: %s, want %s", name, maxima[name], want)
		}
	}
	for _, q := range []string{
		`SELECT key, version || ' ' || updated_at FROM roles`,
		`SELECT name, version || ' ' || updated_at FROM integrations`,
	} {
		if got, want := textsIn(t, after, q), textsIn(t, before, q); fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s: %v, at 306 %v", q, got, want)
		}
	}

	for q, sources := range map[string][]string{
		`SELECT capability, disabled_at || ' ' || disabled_by FROM capabilities_disabled`: {"read", "setpoint", "pair"},
		`SELECT capability, set_at || ' ' || set_by FROM capabilities_second_factor`:      {"read", "setpoint", "lock"},
	} {
		got := textsIn(t, after, q)
		if len(got) != 5 || got["units.read"] == "" || got["units.read"] != got[sources[0]] || got["units.control"] != got[sources[1]] || got[sources[2]] == "" {
			t.Errorf("%s: %v", q, got)
		}
	}

	old, err := Open(copyStore(t, dir), Options{Logger: quiet(), migrations: migrationsUpTo(t, 305), readerVersion: 305})
	if err != nil {
		t.Fatalf("a binary for 305: %v", err)
	}
	if v, mr := old.SchemaVersion(); v != 307 || mr != 305 {
		t.Errorf("a binary for 305 reads version %d, min_reader %d", v, mr)
	}
	old.Close()

	sqlDown, err := fs.ReadFile(embeddedMigrations(), "0307_units_capabilities.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	db, err = sql.Open("sqlite", "file:"+filepath.ToSlash(Path(dir)))
	if err != nil {
		t.Fatal(err)
	}
	exec(string(sqlDown))
	// Block 1's down part follows, as a downgrade runs them: newest first.
	unitsDown, err := fs.ReadFile(embeddedMigrations(), "0306_units.down.sql")
	if err != nil {
		t.Fatal(err)
	}
	exec(string(unitsDown))
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	down := rawDB(t, dir)
	if got := roleSetsIn(t, down); fmt.Sprint(got) != fmt.Sprint(was) {
		t.Errorf("the roles after the down part: %v, at 306 %v", got, was)
	}
	for _, q := range []string{
		`SELECT name, max_caps FROM integrations`,
		`SELECT capability, disabled_at FROM capabilities_disabled`,
		`SELECT capability, set_at FROM capabilities_second_factor`,
	} {
		if got, want := textsIn(t, down, q), textsIn(t, before, q); fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s after the down part: %v, at 306 %v", q, got, want)
		}
	}
}
