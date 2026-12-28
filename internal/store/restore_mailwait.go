// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// What a restore does to the accounts' wait for the sensitive mail settings
// (AP Mail v1.0, Block 11; docs/api-v1.md, "Mail", "The wait"). Each account
// after the restore is judged against the live one it replaces, and against
// nothing a backup says of itself: who signed it, or from when its passwords
// count.

import (
	"context"
	"database/sql"
)

// keepMailStanding notes, before the restore replaces anything, what each
// account has that the wait rests on: its stored password, whether it is an
// owner, and the wait that runs.
func (r *restorer) keepMailStanding(ctx context.Context) error {
	_, err := r.exec(ctx, `CREATE TABLE temp.mail_standing AS
		SELECT u.uuid AS uuid, u.password_hash AS hash, u.opaque_record AS record, u.opaque_ksf AS ksf,
			coalesce(r.key = '`+RoleOwner+`', 0) AS owner, u.password_mail_from AS counts
		FROM main.users u LEFT JOIN main.roles r ON r.id = u.role_id WHERE u.deleted_at IS NULL`)
	return err
}

// readableMailWaits writes every time the restore brought as the store
// writes one, since the waits are compared as text. One that cannot be read,
// or lies further out than a wait that starts now ends, becomes a wait from
// the restore: either would refuse its account until the box writes its
// password. The live waits, noted before, are not touched by it.
func (r *restorer) readableMailWaits(ctx context.Context) error {
	rows, err := r.tx.QueryContext(ctx, `SELECT id, password_mail_from FROM main.users WHERE password_mail_from IS NOT NULL`)
	if err != nil {
		return err
	}
	defer rows.Close()
	other := map[int64]string{}
	for rows.Next() {
		var id int64
		var at sql.NullString
		if err := rows.Scan(&id, &at); err != nil {
			return err
		}
		end := r.s.now().Add(MailPasswordHold)
		want := formatTime(end)
		if t := parseTime(at); !t.IsZero() && !t.After(end) {
			want = formatTime(t)
		}
		if want != at.String {
			other[id] = want
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	for id, at := range other {
		if _, err := r.exec(ctx, `UPDATE main.users SET password_mail_from = ? WHERE id = ?`, at, id); err != nil {
			return err
		}
	}
	return nil
}

// noteMailWaits writes every account's wait as the restore leaves it. The
// account is the live one of the same uuid, not of the same name, which
// whoever makes a backup chooses as they like. With the stored password it
// had, byte for byte, and no new role owner, it keeps the later of the wait
// that ran and the backup's. Every other one that has a password, or is an
// owner, waits from the restore. An exempt restore starts no wait: every
// account keeps the later of the two.
func (r *restorer) noteMailWaits(ctx context.Context, exempt bool) error {
	if err := r.readableMailWaits(ctx); err != nil {
		return err
	}
	const owner = `EXISTS (SELECT 1 FROM main.roles o WHERE o.id = users.role_id AND o.key = '` + RoleOwner + `')`
	const live = `(SELECT counts FROM temp.mail_standing w WHERE w.uuid = users.uuid)`
	// later is the later of two waits, either of them none
	later := func(other string) string {
		return `CASE WHEN ` + live + ` IS NULL THEN ` + other + ` WHEN ` + other + ` IS NULL THEN ` + live +
			` ELSE max(` + live + `, ` + other + `) END`
	}
	set, args := later("password_mail_from"), []any(nil)
	if !exempt {
		set, args = `CASE
		WHEN EXISTS (SELECT 1 FROM temp.mail_standing w WHERE w.uuid = users.uuid AND w.hash = users.password_hash
			AND w.record IS users.opaque_record AND w.ksf = users.opaque_ksf AND (w.owner OR NOT `+owner+`))
			THEN `+later("password_mail_from")+`
		WHEN password_hash <> '' OR opaque_record IS NOT NULL OR `+owner+`
			THEN max(coalesce(`+live+`, ''), ?)
		ELSE `+live+`
		END`, []any{r.s.mailWaitEnd()}
	}
	if _, err := r.exec(ctx, `UPDATE main.users SET password_mail_from = `+set+` WHERE deleted_at IS NULL`, args...); err != nil {
		return err
	}
	_, err := r.exec(ctx, `DROP TABLE temp.mail_standing`)
	return err
}
