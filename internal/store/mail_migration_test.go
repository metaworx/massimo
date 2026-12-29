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

// mailMigrations are mail's migrations, each with the table it creates.
var mailMigrations = []struct {
	version       int
	name, creates string
}{
	{309, "0309_mail_outbox", "mail_outbox"},
	{310, "0310_users_lang_seen", ""},
	{311, "0311_mail_links", "mail_links"},
	{312, "0312_users_email", ""},
	{313, "0313_users_email_removed", ""},
	{314, "0314_users_email_changed", ""},
	{315, "0315_users_email_identity", ""},
	{316, "0316_mail_address_resets", "mail_address_resets"},
	{317, "0317_users_email_release", ""},
	{318, "0318_users_email_old_identity", ""},
	{319, "0319_users_factor_asked", ""},
	{320, "0320_users_password_mail_from", ""},
}

// Each of mail's migrations is additive: a binary for 305 reads the file,
// and the down part takes it back to the schema before.
func TestAdditiveMigrationsOfMail(t *testing.T) {
	t.Parallel()
	for _, m := range mailMigrations {
		t.Run(m.name, func(t *testing.T) {
			t.Parallel()
			var dropped []string
			if m.creates != "" {
				dropped = []string{m.creates}
			}
			additiveMigration(t, m.version-1, m.version, m.name, nil, dropped, 305)
		})
	}
}

// All of mail's down parts, the last first, leave no setting and no
// capability row of mail, and every other one.
func TestMigrationsOfMailDownLeaveNoMailData(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	migrateOnly(t, dir, migrationsUpTo(t, 320), fixedClock())
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(Path(dir)))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	at := formatTime(fixedClock()())
	for _, q := range []string{
		`INSERT INTO settings (key, value, updated_at) VALUES ('mail', '{}', '` + at + `'), ('mail.password', '""', '` + at + `'),
			('mail.off_by_restore', '{}', '` + at + `'), ('other', '1', '` + at + `')`,
		`INSERT INTO roles (uuid, key, builtin, created_at, updated_at) VALUES ('` + newUUID() + `', 'keeper', 0, '` + at + `', '` + at + `')`,
		`INSERT INTO role_capabilities (role_id, capability) SELECT id, 'mail' FROM roles WHERE key = 'keeper'`,
		`INSERT INTO role_capabilities (role_id, capability) SELECT id, 'read' FROM roles WHERE key = 'keeper'`,
		`INSERT INTO capabilities_disabled (capability, disabled_at) VALUES ('mail', '` + at + `'), ('lock', '` + at + `')`,
		`INSERT INTO capabilities_second_factor (capability, set_at) VALUES ('mail', '` + at + `'), ('restart', '` + at + `')`,
	} {
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	for i := len(mailMigrations) - 1; i >= 0; i-- {
		down, err := fs.ReadFile(embeddedMigrations(), mailMigrations[i].name+".down.sql")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.ExecContext(ctx, string(down)); err != nil {
			t.Fatal(mailMigrations[i].name, err)
		}
	}
	for table, where := range map[string]string{
		"settings":                   `key = 'mail' OR key LIKE 'mail.%'`,
		"role_capabilities":          `capability = 'mail'`,
		"capabilities_disabled":      `capability = 'mail'`,
		"capabilities_second_factor": `capability = 'mail'`,
	} {
		var held, others int
		if err := db.QueryRowContext(ctx, `SELECT count(*) FILTER (WHERE `+where+`), count(*) FILTER (WHERE NOT (`+where+`)) FROM `+table).Scan(&held, &others); err != nil {
			t.Fatal(table, err)
		}
		if held != 0 || others == 0 {
			t.Errorf("%s after the down parts: %d rows of mail, %d others", table, held, others)
		}
	}
}
