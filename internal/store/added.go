// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// What was added or changed since a time (AP IncidentTools v1.0, Block 4;
// massimo user added), from the store's rows and the audit log, so that
// someone who got in can be undone by hand. It reads only.

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// Added is one row added or changed.
type Added struct {
	// What is "user", "key", "provider link", "integration link" or
	// "second factor".
	What string
	// User is the login name it belongs to.
	User string
	// Detail names it: a role, a key's label, a provider.
	Detail string
	// Time is when it was added or last changed; Change says which:
	// "added", "changed" or "new secret".
	Time   time.Time
	Change string
	// Removed says it is revoked or removed since.
	Removed bool
}

// auditedSince are the beginnings of the audit's actions that change who
// gets in.
var auditedSince = []string{"user.", "role.", "token.", "identity.", "second_factor.", "provider.", "integration.", "capability.", "maintenance.", "pairing."}

// AuditedActions are the further actions that AddedSince lists, by their
// whole names: by each an owner's session can leave a way in, widen one,
// or weaken what the audit keeps, and by a mailed link an account's address
// or password changes.
var AuditedActions = []string{
	"settings.update", "update.start", "password.forget", "push.subscribe", "session.handover",
	"cube.add", "cube.update", "restore.start",
	"serverbackup.restore", "serverbackup.newbox_restore", "serverbackup.push",
	"serverbackup.key_add", "serverbackup.key_confirm", "serverbackup.key_update",
	"serverbackup.target_add", "serverbackup.target_update",
	// who reaches which rooms, and from when to when (a stay's times
	// follow the apartment's time zone, which its update changes)
	"apartment.update", "apartment.room_add", "apartment.stay_add", "apartment.stay_update",
	// where account mail goes, and what a mailed link did to an account
	"mail.update", "mail.dismiss", "mail_link.redeem", "password_reset.redeem",
	// every user's address to be confirmed again: no notice reaches anybody
	// until then
	"auth.confirm_addresses",
}

// AddedSince lists what was added or changed at or after since: users, API
// keys, linked accounts and second factors, oldest first, and the audit
// rows of the changes of who gets in (auditedSince, AuditedActions),
// oldest first.
func (s *Store) AddedSince(ctx context.Context, since time.Time) ([]Added, []AuditEntry, error) {
	at := formatTime(since)
	var out []Added
	add := func(what, query string) error {
		rows, err := s.db.QueryContext(ctx, query, sql.Named("since", at))
		if err != nil {
			return fmt.Errorf("store: added since: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			a := Added{What: what}
			var t sql.NullString
			if err := rows.Scan(&a.User, &a.Detail, &t, &a.Change, &a.Removed); err != nil {
				return fmt.Errorf("store: added since: %w", err)
			}
			a.Time = parseTime(t)
			out = append(out, a)
		}
		return rows.Err()
	}
	for _, q := range []struct{ what, query string }{
		{"user", `SELECT u.name, r.key, CASE WHEN u.created_at >= :since THEN u.created_at ELSE u.updated_at END AS at,
				CASE WHEN u.created_at >= :since THEN 'added' ELSE 'changed' END, u.deleted_at IS NOT NULL
			FROM users u JOIN roles r ON r.id = u.role_id WHERE u.created_at >= :since OR u.updated_at >= :since ORDER BY at, u.id`},
		// the row a new secret leaves of the old one, made and revoked at
		// once, is no key
		{"key", `SELECT u.name, t.label, CASE WHEN t.created_at >= :since THEN t.created_at ELSE t.secret_at END AS at,
				CASE WHEN t.created_at >= :since THEN 'added' ELSE 'new secret' END, t.deleted_at IS NOT NULL
			FROM tokens t JOIN users u ON u.id = t.user_id
			WHERE t.kind = 'api' AND (t.created_at >= :since OR t.secret_at >= :since) AND t.created_at IS NOT t.deleted_at ORDER BY at, t.id`},
		{"provider link", `SELECT u.name, p.key, CASE WHEN i.created_at >= :since THEN i.created_at ELSE i.bound_at END AS at,
				CASE WHEN i.created_at >= :since THEN 'added' ELSE 'changed' END, i.deleted_at IS NOT NULL
			FROM user_identities i JOIN users u ON u.id = i.effective_user_id JOIN auth_providers p ON p.id = i.provider_id
			WHERE i.created_at >= :since OR i.bound_at >= :since ORDER BY at, i.id`},
		{"integration link", `SELECT u.name, g.name, CASE WHEN i.created_at >= :since THEN i.created_at ELSE i.bound_at END AS at,
				CASE WHEN i.created_at >= :since THEN 'added' ELSE 'changed' END, i.deleted_at IS NOT NULL
			FROM user_identities i JOIN users u ON u.id = i.effective_user_id JOIN integrations g ON g.id = i.integration_id
			WHERE i.created_at >= :since OR i.bound_at >= :since ORDER BY at, i.id`},
		{"second factor", `SELECT u.name, f.kind, f.created_at, 'added', 0
			FROM user_factors f JOIN users u ON u.id = f.user_id WHERE f.created_at >= :since ORDER BY f.created_at, f.id`},
	} {
		if err := add(q.what, q.query); err != nil {
			return nil, nil, err
		}
	}
	var audited []string
	for _, p := range auditedSince {
		audited = append(audited, `a.action LIKE '`+p+`%'`)
	}
	audited = append(audited, `a.action IN ('`+strings.Join(AuditedActions, `', '`)+`')`)
	rows, err := s.auditRows(ctx, `a.time >= ? AND (`+strings.Join(audited, " OR ")+`)`, `a.time, a.id`, at, -1)
	if err != nil {
		return nil, nil, err
	}
	return out, rows, nil
}
