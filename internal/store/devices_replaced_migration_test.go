// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"testing"
)

// Migration 0107 is additive, and its down part drops devices.replaced_as,
// taking the file back to 106; a binary for 106 and older reads the file.
func TestAdditiveMigration0107DevicesReplaced(t *testing.T) {
	t.Parallel()
	at := formatTime(fixedClock()())
	additiveMigration(t, 106, 107, "0107_devices_replaced", func(ctx context.Context, db *sql.DB) {
		exec := func(q string, args ...any) {
			t.Helper()
			if _, err := db.ExecContext(ctx, q, args...); err != nil {
				t.Fatal(err)
			}
		}
		exec(`INSERT INTO cubes (uuid, serial, configured, created_at, updated_at, origin) VALUES (?, 'KEQ0000100', 1, ?, ?, '')`, newUUID(), at, at)
		exec(`INSERT INTO devices (uuid, device_key, key_tenant, life, serial, rf_address, type, cube_name, cube_id, started_at, ended_at, replaced_as, created_at, updated_at, origin)
			SELECT ?, x'0000000000000000', '', 0, 'JEQ0000502', '0a0102', 'radiator_thermostat', 'Bad', id, ?, ?, 'room0', ?, ?, '' FROM cubes WHERE serial = 'KEQ0000100'`,
			newUUID(), at, at, at, at)
	}, nil, 105, 26)
}
