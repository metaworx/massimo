// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"reflect"
	"slices"
	"testing"
)

// roleCaps returns the capabilities of the role key, sorted.
func roleCaps(t *testing.T, s *Store, key string) []string {
	t.Helper()
	rows, err := s.db.Query(`SELECT c.capability FROM role_capabilities c JOIN roles r ON r.id = c.role_id
		WHERE r.key = ? AND r.deleted_at IS NULL ORDER BY c.capability`, key)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var caps []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			t.Fatal(err)
		}
		caps = append(caps, c)
	}
	return caps
}

// Migration 0012 gives the role integration configure where it still
// holds exactly its seeded capabilities, and leaves a role the owner
// narrowed or widened as it is (AP HomeAssistant v1.0, Block 2).
func TestMigration12(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for name, tc := range map[string]struct {
		change string
		want   []string
	}{
		"seeded":   {"", []string{"configure", "lock", "read", "setpoint"}},
		"narrowed": {`DELETE FROM role_capabilities WHERE capability = 'lock' AND role_id = (SELECT id FROM roles WHERE key = 'integration')`, []string{"read", "setpoint"}},
		"widened":  {`INSERT INTO role_capabilities (role_id, capability) SELECT id, 'backup' FROM roles WHERE key = 'integration'`, []string{"backup", "lock", "read", "setpoint"}},
		"swapped": {`UPDATE role_capabilities SET capability = 'rename' WHERE capability = 'lock' AND role_id = (SELECT id FROM roles WHERE key = 'integration')`,
			[]string{"read", "rename", "setpoint"}},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			s11 := openAt(t, dir, 11)
			if tc.change != "" {
				if _, err := s11.db.ExecContext(ctx, tc.change); err != nil {
					t.Fatal(err)
				}
			}
			s11.Close()
			s := openAt(t, dir, 12) // 0021 sets the role at the ceiling

			if got := roleCaps(t, s, RoleIntegration); !slices.Equal(got, tc.want) {
				t.Fatalf("integration has %v, want %v", got, tc.want)
			}
		})
	}
}

// Migration 0302 takes configure from the role guest where it still holds
// exactly its seeded capabilities, and leaves a role the owner narrowed or
// widened as it is; no other role changes. A binary for 202 or later reads
// the file, and the down part gives nothing back.
func TestGuestWithoutConfigureMigration(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	const guest = `(SELECT id FROM roles WHERE key = 'guest')`
	for name, tc := range map[string]struct {
		change string
		want   []string
	}{
		"seeded":   {"", []string{"read", "setpoint"}},
		"narrowed": {`DELETE FROM role_capabilities WHERE capability = 'setpoint' AND role_id = ` + guest, []string{"configure", "read"}},
		"widened":  {`INSERT INTO role_capabilities (role_id, capability) VALUES (` + guest + `, 'lock')`, []string{"configure", "lock", "read", "setpoint"}},
		"swapped":  {`UPDATE role_capabilities SET capability = 'lock' WHERE capability = 'setpoint' AND role_id = ` + guest, []string{"configure", "lock", "read"}},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			before := openAt(t, dir, 301)
			if tc.change != "" {
				if _, err := before.db.ExecContext(ctx, tc.change); err != nil {
					t.Fatal(err)
				}
			}
			others := roleSetsIn(t, before.db)
			before.Close()
			s := openAt(t, dir, 302)
			if got := roleCaps(t, s, RoleGuest); !slices.Equal(got, tc.want) {
				t.Fatalf("guest has %v, want %v", got, tc.want)
			}
			sets := roleSetsIn(t, s.db)
			delete(others, RoleGuest)
			delete(sets, RoleGuest)
			if !reflect.DeepEqual(sets, others) {
				t.Errorf("the other roles: %v, before %v", sets, others)
			}
		})
	}
	open(t, additiveMigration(t, 301, 302, "0302_guest_without_configure", nil, nil, 202))
}
