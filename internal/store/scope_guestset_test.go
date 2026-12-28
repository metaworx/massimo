// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A store of main's 0302 and one of 0.20 migrate up to 405 and back to
// what those binaries read. 0302 takes configure from a built-in guest
// whose set nobody changed; 0405 takes it, and every other capability no
// guest role may hold, from a set an owner changed too. Neither down part
// gives it back, and the guest's user is disabled on the way down.
func TestGuestSetUpTo405AndBack(t *testing.T) {
	t.Parallel()
	const guest = `(SELECT id FROM roles WHERE key = 'guest')`
	owners := []string{
		`INSERT OR IGNORE INTO role_capabilities (role_id, capability) VALUES (` + guest + `, 'configure')`,
		`INSERT INTO role_capabilities (role_id, capability) VALUES (` + guest + `, 'lock')`,
		`INSERT INTO role_capabilities (role_id, capability) VALUES (` + guest + `, 'cubes.reboot')`,
	}
	dump := filepath.Join("testdata", "releases", "v0.20.0-alpha.2.sql")
	for _, tc := range []struct {
		name   string
		from   string // a release's dump, "" a fresh store of 302
		change []string
		want   []string
	}{
		{"main's 0302, the guest untouched", "", nil, []string{"read", "setpoint"}},
		{"main's 0302, an owner's own set", "", owners, []string{"lock", "read", "setpoint"}},
		{"0.20, the guest untouched", dump, nil, []string{"read", "setpoint"}},
		{"0.20, an owner's own set", dump, owners, []string{"lock", "read", "setpoint"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			clock := fixedClock()
			dir := t.TempDir()
			if tc.from == "" {
				migrateOnly(t, dir, migrationsUpTo(t, 302), clock)
			} else {
				loadDump(t, tc.from, Path(dir))
				// as TestMigratesReleasedStores: a dump holds no key file
				dropRecord(t, dir)
				putKey(t, dir)
			}
			db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(Path(dir)))
			if err != nil {
				t.Fatal(err)
			}
			for _, q := range append(slices.Clone(tc.change), `INSERT INTO users (uuid, name, role_id, created_at, updated_at)
				VALUES ('u-gast', 'gast', `+guest+`, '2026-12-28T00:00:00.000Z', '2026-12-28T00:00:00.000Z')`) {
				if _, err := db.ExecContext(ctx, q); err != nil {
					t.Fatalf("%s: %v", q, err)
				}
			}
			db.Close()
			// up to 405 alone: a later migration may add to a guest's set,
			// as 0501 adds units.read
			migrateOnly(t, dir, migrationsUpTo(t, 405), clock)
			if v, mr, _ := FileVersion(dir); v != 405 || mr != 405 {
				t.Fatalf("schema %d, min_reader %d", v, mr)
			}
			check := func(when string) {
				t.Helper()
				db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(Path(dir)))
				if err != nil {
					t.Fatal(err)
				}
				defer db.Close()
				var got string
				if err := db.QueryRow(`SELECT coalesce(group_concat(capability, ' ' ORDER BY capability), '')
					FROM role_capabilities WHERE role_id = ` + guest).Scan(&got); err != nil {
					t.Fatal(err)
				}
				if got != strings.Join(tc.want, " ") {
					t.Errorf("%s: guest has %q, want %q", when, got, tc.want)
				}
			}
			check("at 405")
			d, err := Downgrade(dir, 303, Options{Logger: quiet(), Now: clock})
			if err != nil || d.To != 404 {
				t.Fatalf("downgrade: %+v %v", d, err)
			}
			check("downgraded")
			db, err = sql.Open("sqlite", "file:"+filepath.ToSlash(Path(dir)))
			if err != nil {
				t.Fatal(err)
			}
			var disabled int
			err = db.QueryRow(`SELECT disabled FROM users WHERE name = 'gast'`).Scan(&disabled)
			db.Close()
			if err != nil || disabled != 1 {
				t.Errorf("the guest's user: disabled %d, %v", disabled, err)
			}
			// this build's record of the keys is the box's own, which an
			// older build ignores
			dropRecord(t, dir)
			old, err := Open(dir, Options{Logger: quiet(), migrations: migrationsUpTo(t, 303), readerVersion: 303})
			if err != nil {
				t.Fatalf("main's binary after the downgrade: %v", err)
			}
			old.Close()
		})
	}
}
