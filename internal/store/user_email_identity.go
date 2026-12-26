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
// identity no longer vouches for it, the one in effect and the one before:
// unlinked, its provider removed, or the provider's e-mail not counting any
// more. It goes with its mails and links, is not kept as the address before
// (an older one that lasts stays) and leaves no mark against providers. An
// address that waits stays, with its link. by is who did it, 0 for nobody.
func (s *Store) dropUnvouched(ctx context.Context, tx *sql.Tx, by int64) error {
	return s.dropDistrusted(ctx, tx, 0, by)
}

// DropUnvouched is dropUnvouched in a transaction of its own, for the
// server's start: an older binary, which knows no such tie, may have
// unlinked an identity or removed a provider.
func (s *Store) DropUnvouched(ctx context.Context) error {
	if err := s.writable(); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: provider addresses: %w", err)
	}
	defer tx.Rollback()
	if err := s.dropUnvouched(ctx, tx, 0); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: provider addresses: %w", err)
	}
	return nil
}

// dropDistrusted is dropUnvouched, which takes the addresses verified
// through an identity at the provider of id distrusted too, 0 for none: a
// provider that is another than the one they were verified at.
func (s *Store) dropDistrusted(ctx context.Context, tx *sql.Tx, distrusted, by int64) error {
	failed := func(err error) error { return fmt.Errorf("store: provider addresses: %w", err) }
	rows, err := tx.QueryContext(ctx, `SELECT `+emailColumns+`, id,
		email_identity IS NOT NULL AND (NOT EXISTS (`+vouchingIdentity+`users.email_identity)
			OR email_identity IN (SELECT id FROM user_identities WHERE provider_id = ?1)),
		email_old_identity IS NOT NULL AND (NOT EXISTS (`+vouchingIdentity+`users.email_old_identity)
			OR email_old_identity IN (SELECT id FROM user_identities WHERE provider_id = ?1))
		FROM users WHERE (email_identity IS NOT NULL OR email_old_identity IS NOT NULL) AND deleted_at IS NULL`, distrusted)
	if err != nil {
		return failed(err)
	}
	defer rows.Close()
	type unvouched struct {
		e              UserEmail
		current, older bool
	}
	gone := map[int64]unvouched{}
	for rows.Next() {
		var id int64
		var u unvouched
		if u.e, err = scanEmail(rows, &id, &u.current, &u.older); err != nil {
			return failed(err)
		}
		if u.current || u.older {
			gone[id] = u
		}
	}
	if err := rows.Err(); err != nil {
		return failed(err)
	}
	for id, u := range gone {
		if err := s.dropAddresses(ctx, tx, id, u.e, u.current, u.older, by); err != nil {
			return failed(err)
		}
	}
	return nil
}

// dropAddresses takes, in tx, the address in effect of a user (current), the
// one before (older), or both, as ones no identity vouches for.
func (s *Store) dropAddresses(ctx context.Context, tx *sql.Tx, id int64, e UserEmail, current, older bool, by int64) error {
	now := s.Now()
	e.expireOld(now)
	var gone []string
	// whether an address that goes is the one in effect, which a change of
	// the time and every link mailed to it follow
	inEffect := current
	if current {
		was := e.Email
		e.Email, e.VerifiedAt, e.Identity = "", time.Time{}, 0
		if strings.EqualFold(e.Old, was) {
			e.dropOld()
		}
		gone = append(gone, was)
	}
	if older && e.Old != "" {
		inEffect = inEffect || e.Verified() == ""
		gone = append(gone, e.Old)
		e.dropOld()
	}
	if len(gone) == 0 {
		return nil // its time was over
	}
	if inEffect {
		if err := s.moved(ctx, tx, id, &e, now); err != nil {
			return err
		}
		// the links mailed to it; the one of an address that waits stays
		if _, err := tx.ExecContext(ctx, `DELETE FROM mail_links WHERE user_id = ? AND kind != ?`, id, LinkVerify); err != nil {
			return err
		}
	} else {
		// the one before, beside a verified one: its link, and the reset
		// links that may have been mailed to it
		e.ReleaseDue = false
		if _, err := tx.ExecContext(ctx, `DELETE FROM mail_links WHERE user_id = ? AND kind = ?`, id, LinkRelease); err != nil {
			return err
		}
		if err := s.cancelLinkMail(ctx, tx, id, LinkRelease); err != nil {
			return err
		}
		if err := dropResetLinks(ctx, tx, id); err != nil {
			return err
		}
	}
	for _, address := range gone {
		if err := s.cancelMailTo(ctx, tx, id, address, e.Email, e.Pending, e.Old); err != nil {
			return err
		}
	}
	if err := s.writeEmail(ctx, tx, id, e, by); err != nil {
		return err
	}
	if err := s.forgetRecipients(ctx, tx, id, e.mailed()...); err != nil {
		return err
	}
	s.log.Info("address dropped with its provider identity", "user", id)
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
