// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// An address a sign-in provider verified stands only as long as the
// identity it came through vouches for it (users.email_identity; AP Mail
// v1.0, Block 6).

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"time"
)

// vouchingIdentity selects the live identity of the row of users that
// vouches for addresses: at a provider that is not removed and whose
// e-mail counts.
const vouchingIdentity = `SELECT 1 FROM user_identities i JOIN auth_providers p ON p.id = i.provider_id
	WHERE i.effective_user_id = users.id AND i.deleted_at IS NULL AND p.deleted_at IS NULL AND p.email_counts = 1 AND i.id = `

// vouches reports whether the user's identity vouches for addresses.
func vouches(ctx context.Context, tx *sql.Tx, userID, identity int64) (bool, error) {
	var n int
	err := tx.QueryRowContext(ctx, `SELECT count(*) FROM users WHERE id = ? AND EXISTS (`+vouchingIdentity+`?)`, userID, identity).Scan(&n)
	return n == 1, err
}

// dropUnvouched takes away, in tx, every address a provider verified whose
// identity no longer vouches for it: unlinked, its provider removed, or the
// provider's e-mail not counting any more. It goes as a removed one does,
// with its mails and links, but is not kept as the address before (an older
// one that lasts stays) and leaves no mark against providers. An address
// that waits stays, with its link. by is who did it, 0 for nobody.
func (s *Store) dropUnvouched(ctx context.Context, tx *sql.Tx, by int64) error {
	failed := func(err error) error { return fmt.Errorf("store: provider addresses: %w", err) }
	rows, err := tx.QueryContext(ctx, `SELECT `+emailColumns+`, id FROM users
		WHERE email_identity IS NOT NULL AND deleted_at IS NULL AND NOT EXISTS (`+vouchingIdentity+`users.email_identity)`)
	if err != nil {
		return failed(err)
	}
	defer rows.Close()
	gone := map[int64]UserEmail{}
	for rows.Next() {
		var id int64
		e, err := scanEmail(rows, &id)
		if err != nil {
			return failed(err)
		}
		gone[id] = e
	}
	if err := rows.Err(); err != nil {
		return failed(err)
	}
	now := s.Now()
	for id, e := range gone {
		was := e.Email
		e.Email, e.VerifiedAt, e.Identity = "", time.Time{}, 0
		e.expireOld(now)
		if strings.EqualFold(e.Old, was) {
			e.Old, e.OldUntil = "", time.Time{}
		}
		if err := s.moved(ctx, tx, id, &e, now); err != nil {
			return failed(err)
		}
		// the links mailed to it; the one of an address that waits stays
		if _, err := tx.ExecContext(ctx, `DELETE FROM mail_links WHERE user_id = ? AND kind != ?`, id, LinkVerify); err != nil {
			return failed(err)
		}
		if err := s.cancelMailTo(ctx, tx, id, was, e.Pending, e.Old); err != nil {
			return failed(err)
		}
		if err := s.writeEmail(ctx, tx, id, e, by); err != nil {
			return failed(err)
		}
		if err := s.forgetRecipients(ctx, tx, id, e.mailed()...); err != nil {
			return failed(err)
		}
		s.log.Info("address dropped with its provider identity", "user", id)
	}
	return nil
}

// cancelMailTo cancels the mails of a user that wait for address, unless it
// is one of keep, in tx.
func (s *Store) cancelMailTo(ctx context.Context, tx *sql.Tx, userID int64, address string, keep ...string) error {
	if slices.ContainsFunc(keep, func(k string) bool { return strings.EqualFold(k, address) }) {
		return nil
	}
	waiting, err := s.outbox(ctx, tx, `user_id = ? AND state IN (?, ?)`, userID, MailQueued, MailSending)
	if err != nil {
		return err
	}
	for _, m := range waiting {
		if !strings.EqualFold(m.Recipient, address) {
			continue
		}
		if _, err := tx.ExecContext(ctx, `UPDATE mail_outbox SET state = ?, body = '', held_since = NULL, updated_at = ? WHERE id = ?`,
			MailCancelled, s.nowText(), m.ID); err != nil {
			return err
		}
	}
	return nil
}
