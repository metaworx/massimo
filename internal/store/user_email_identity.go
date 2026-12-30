// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// An address a sign-in provider verified stands only as long as the
// identity it came through vouches for it (users.email_identity; AP Mail
// v1.0, Block 6).

import (
	"context"
	"database/sql"
	"errors"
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

// AddressFate is what becomes of an address that stands on an identity
// which stops vouching for it, as the action asked.
type AddressFate int

const (
	// AddressAuto is where nobody is asked, at the server's start and at a
	// restore: the address is removed as a removal does it, and one that is
	// removed already keeps its time.
	AddressAuto AddressFate = iota
	// AddressRemove removes it: the account's becomes the address before
	// (the oldest keeps its end) and gets security notices alone. No fate
	// removes the address before: it keeps its time (AddressKeep's doing).
	AddressRemove
	// AddressKeep keeps it: it counts as the user's own from then on, and
	// as confirmed from then (SettledAt).
	AddressKeep
)

// askedOf is the choice an action was given, else what it does unasked.
func askedOf(choice []AddressFate, unasked AddressFate) AddressFate {
	if len(choice) > 0 {
		return choice[0]
	}
	return unasked
}

// dropUnvouched unties, in tx, every address a provider verified whose
// identity no longer vouches for it, the account's and the one before:
// unlinked, its provider removed, or the provider's e-mail not counting any
// more. None vanishes without trace: it is removed as AddressAuto says. An
// address that waits stays, with its link. by is who did it, 0 for nobody.
func (s *Store) dropUnvouched(ctx context.Context, tx *sql.Tx, by int64) error {
	return s.settleDistrusted(ctx, tx, 0, nil, AddressAuto, by)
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

// settleDistrusted is dropUnvouched for an action that asked: the addresses
// of the identities asked meet fate, any other unvouched one AddressAuto.
// It takes the addresses verified through an identity at the provider of id
// distrusted too, 0 for none: a provider that is another than the one they
// were verified at.
func (s *Store) settleDistrusted(ctx context.Context, tx *sql.Tx, distrusted int64, asked []int64, fate AddressFate, by int64) error {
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
	of := func(identity int64) AddressFate {
		if slices.Contains(asked, identity) {
			return fate
		}
		return AddressAuto
	}
	for id, u := range gone {
		var current *AddressFate
		if u.current {
			f := of(u.e.Identity)
			current = &f
		}
		if err := s.settleAddresses(ctx, tx, id, u.e, current, u.older, by); err != nil {
			return failed(err)
		}
	}
	return nil
}

// settleAddresses unties, in tx, the account's address of a user (current,
// by its fate; nil leaves it as it is), the one before (older), or both.
// The one before only loses its tie: it keeps its seven days whatever the
// action asks, so that no one who holds the password can cut the oldest
// address off by unlinking an account.
func (s *Store) settleAddresses(ctx context.Context, tx *sql.Tx, id int64, e UserEmail, current *AddressFate, older bool, by int64) error {
	now := s.Now()
	e.expireOld(now)
	var removed string
	if older {
		e.OldIdentity = 0
	}
	if current != nil && e.Email != "" {
		if *current == AddressKeep {
			e.Identity = 0
			// no mailed link ever proved it: it stands as confirmed from now,
			// so that what waits after a change (SettledAt) waits anew. Its
			// change time stays: nothing changed.
			if !e.VerifiedAt.IsZero() {
				e.VerifiedAt = now
			}
		} else {
			removed = e.Email
			if !strings.EqualFold(e.Old, removed) {
				before := e.Old
				e.keepOld(removed, now)
				if before == "" {
					e.OldIdentity = 0
				}
			}
			e.Email, e.VerifiedAt, e.Identity = "", time.Time{}, 0
			e.Removed = e.Pending == ""
		}
	}
	if removed != "" {
		if err := s.moved(ctx, tx, id, &e, now); err != nil {
			return err
		}
		// the links mailed to it; the one of an address that waits stays
		if _, err := tx.ExecContext(ctx, `DELETE FROM mail_links WHERE user_id = ? AND kind != ?`, id, LinkVerify); err != nil {
			return err
		}
		if err := s.cancelMailTo(ctx, tx, id, removed, e.Email, e.Pending, e.Old); err != nil {
			return err
		}
	}
	// an untied address, kept or removed, is no ground for a reset mailed to
	// it: its links go and its mails that wait
	if err := s.dropResetLinks(ctx, tx, id); err != nil {
		return err
	}
	if err := s.writeEmail(ctx, tx, id, e, by); err != nil {
		return err
	}
	if err := s.forgetRecipients(ctx, tx, id, e.mailed()...); err != nil {
		return err
	}
	s.log.Info("address untied from its provider identity", "user", id, "removed", removed != "")
	return nil
}

// ProviderAddresses counts, by provider, the addresses that stand on an
// identity at it: the account's alone, the one an action can remove.
func (s *Store) ProviderAddresses(ctx context.Context) (map[int64]int, error) {
	failed := func(err error) (map[int64]int, error) {
		return nil, fmt.Errorf("store: provider addresses: %w", err)
	}
	identities, err := s.db.QueryContext(ctx, `SELECT id, provider_id FROM user_identities WHERE provider_id IS NOT NULL AND deleted_at IS NULL`)
	if err != nil {
		return failed(err)
	}
	defer identities.Close()
	at := map[int64]int64{}
	for identities.Next() {
		var id, provider int64
		if err := identities.Scan(&id, &provider); err != nil {
			return failed(err)
		}
		at[id] = provider
	}
	if err := errors.Join(identities.Err(), identities.Close()); err != nil {
		return failed(err)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+emailColumns+` FROM users WHERE email_identity IS NOT NULL AND deleted_at IS NULL`)
	if err != nil {
		return failed(err)
	}
	defer rows.Close()
	out := map[int64]int{}
	for rows.Next() {
		e, err := scanEmail(rows)
		if err != nil {
			return failed(err)
		}
		if p, ok := at[e.Identity]; ok && e.Email != "" {
			out[p]++
		}
	}
	if err := rows.Err(); err != nil {
		return failed(err)
	}
	return out, nil
}

// identitiesAt are the ids of the identities at a provider, the removed ones
// among them, in tx.
func identitiesAt(ctx context.Context, tx *sql.Tx, provider int64) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id FROM user_identities WHERE provider_id = ?`, provider)
	if err != nil {
		return nil, fmt.Errorf("store: provider addresses: %w", err)
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("store: provider addresses: %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// cancelMailTo cancels the mails of a user that wait for address, unless it
// is one of keep, in tx.
func (s *Store) cancelMailTo(ctx context.Context, tx *sql.Tx, userID int64, address string, keep ...string) error {
	if slices.ContainsFunc(keep, func(k string) bool { return strings.EqualFold(k, address) }) {
		return nil
	}
	return s.cancelMailWhere(ctx, tx, userID, func(m OutboxMail) bool { return strings.EqualFold(m.Recipient, address) })
}

// cancelMailWhere cancels the mails of a user that wait and that drop
// selects, in tx.
func (s *Store) cancelMailWhere(ctx context.Context, tx *sql.Tx, userID int64, drop func(OutboxMail) bool) error {
	waiting, err := s.outbox(ctx, tx, `user_id = ? AND state IN (?, ?)`, userID, MailQueued, MailSending)
	if err != nil {
		return err
	}
	for _, m := range waiting {
		if !drop(m) {
			continue
		}
		if _, err := tx.ExecContext(ctx, `UPDATE mail_outbox SET state = ?, body = '', held_since = NULL, updated_at = ? WHERE id = ?`,
			MailCancelled, s.nowText(), m.ID); err != nil {
			return err
		}
	}
	return nil
}
