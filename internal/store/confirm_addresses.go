// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// "Confirm your address again" (AP IncidentTools v1.3, Block 9; D13-A,
// D14-A; docs/server.md, "Confirm the addresses again"): every user's
// verified address is set back to one that waits for its verification, by
// massimo user confirm-addresses -all or an owner's button, and by a restore
// of the users from a backup older than that (restore_invalidated.go). It is
// no part of the three steps of invalidate.go and tells nobody by mail. The
// steps that remove passwords do the same to the addresses set or confirmed
// since their cut-off (reset_after_removal.go).

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// AddressesInvalidatedKey is the setting that holds when every address was
// last set back to be confirmed. No API takes it and no restore brings or
// removes it (scopeTables).
const AddressesInvalidatedKey = "auth.addresses_invalidated_at"

// StepAddresses names "confirm the addresses again" in an Invalidation and in
// the log. It is no step of InvalidationPlan.
const StepAddresses = "addresses"

// unconfirm sets a verified address back to one that waits, the state of an
// address just entered: false, and nothing changed, where none is verified.
// The verified one also becomes the address before, which receives the
// security notices (keepOld; Mail.D49-A), with no end: its seven days start
// when another address is confirmed or the address is removed (moved;
// Mail.D50-A). An older one that still lasts keeps its place and days
// (D28-D). Where another address waits already, that one stays; else the same
// address is both the one that waits and the one before, until its
// confirmation ends the latter (takeEffect). No mail with the link that drops
// it is due, as the step sends none.
//
// A provider's address that its user set again waits for its link alone, and
// still does: with the tie to the identity gone, Removed says it, as no
// provider fills or verifies an address then (ProviderEmail). Setting that
// address again keeps the mark (setEmail).
func (e *UserEmail) unconfirm(now time.Time) bool {
	if e.Verified() == "" {
		return false
	}
	e.expireOld(now)
	if e.Old == "" {
		e.keepOld(e.Email, now)
		e.OldUntil, e.ReleaseDue = time.Time{}, false
	}
	switch {
	case e.Pending == "":
		e.Pending = e.Email
	case e.Identity != 0 && strings.EqualFold(e.Pending, e.Email):
		e.Removed = true
	}
	e.Email, e.VerifiedAt, e.Identity = "", time.Time{}, 0
	return true
}

// unconfirmed is one user whose verified address unconfirmAddresses set back.
type unconfirmed struct {
	id int64
	// was is the address that was verified, is the addresses as written.
	was string
	is  UserEmail
	// waiting says that another address waited, so that was does not.
	waiting bool
	// removed says that the user is removed.
	removed bool
}

// unconfirmAddresses runs unconfirm, in tx, for every user that where, a
// condition on the users' columns, selects. Like a step for everybody
// (noPasswordSet) it is no change of one user's: updated_at and updated_by
// stay. An address that stays the one that waits was proved until now: the
// mails it got as the verified one do not count against the share of an
// unverified address (D31-D), which would hold back its new link
// (countAnew).
func (s *Store) unconfirmAddresses(ctx context.Context, tx *sql.Tx, where string, args ...any) ([]unconfirmed, error) {
	rows, err := tx.QueryContext(ctx, `SELECT `+emailColumns+`, id, deleted_at IS NOT NULL FROM users WHERE email_verified_at IS NOT NULL AND (`+where+`) ORDER BY id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []unconfirmed
	now := s.Now()
	for rows.Next() {
		var u unconfirmed
		e, err := scanEmail(rows, &u.id, &u.removed)
		if err != nil {
			return nil, err
		}
		u.was, u.waiting = e.Verified(), e.Pending != "" && !strings.EqualFold(e.Pending, e.Email)
		if e.unconfirm(now) {
			u.is = e
			out = append(out, u)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	for _, u := range out {
		if _, err := tx.ExecContext(ctx, `UPDATE users SET email = '', email_verified_at = NULL, email_identity = NULL, email_pending = ?, email_removed = ?,
			email_old = ?, email_old_until = ?, email_old_identity = ?, email_release_due = ?, origin = ?, version = version + 1 WHERE id = ?`,
			u.is.Pending, u.is.Removed, u.is.Old, nullTime(u.is.OldUntil), nullID(u.is.OldIdentity), u.is.ReleaseDue, s.nodeID, u.id); err != nil {
			return nil, err
		}
		if !u.waiting {
			if err := s.countAnew(ctx, tx, u.was, now); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// endMailToUnconfirmed ends in tx, of a user whose address unconfirm set
// back, the reset links and the mails that wait for the address that was
// verified; notices keeps the security notices among them. The link that
// waits for the address that waits rests on no verified address.
func (s *Store) endMailToUnconfirmed(ctx context.Context, tx *sql.Tx, u unconfirmed, notices bool) error {
	if err := s.dropResetLinks(ctx, tx, u.id); err != nil {
		return err
	}
	if err := s.cancelMailWhere(ctx, tx, u.id, func(m OutboxMail) bool {
		return strings.EqualFold(m.Recipient, u.was) && m.Kind != LinkVerify && !(notices && m.Class == MailNotice)
	}); err != nil {
		return err
	}
	return s.forgetRecipients(ctx, tx, u.id, u.is.mailed()...)
}

// ConfirmAddressesPlan is what ConfirmAddressesAgain would do, and changes
// nothing: Addresses and Waiting.
func (s *Store) ConfirmAddressesPlan(ctx context.Context) (Invalidation, error) {
	return s.confirmAddresses(ctx, true, nil)
}

// ConfirmAddressesAgain sets every user's verified address back to one that
// waits for its verification (unconfirm), removed users' too, in one
// transaction, which writes the time (AddressesInvalidatedKey), and removes
// the reset links and cancels the mails that wait for an address no longer
// verified, but those of a verification link and the security notices to one
// that is the address before. The links of the addresses that wait and of the
// addresses before stay. record writes the audit's row and the log's lines in the same
// transaction.
func (s *Store) ConfirmAddressesAgain(ctx context.Context, record ...StepRecord) (Invalidation, error) {
	return s.confirmAddresses(ctx, false, record)
}

func (s *Store) confirmAddresses(ctx context.Context, plan bool, record []StepRecord) (Invalidation, error) {
	r := Invalidation{Step: StepAddresses}
	if err := s.writable(); err != nil {
		return r, err
	}
	failed := func(err error) (Invalidation, error) {
		return Invalidation{Step: StepAddresses}, fmt.Errorf("store: confirm the addresses again: %w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(s.inUse(err))
	}
	defer tx.Rollback()
	users, err := s.unconfirmAddresses(ctx, tx, `1`)
	if err != nil {
		return failed(err)
	}
	for _, u := range users {
		if !u.removed {
			r.Addresses++
			if u.waiting {
				r.Waiting++
			}
		}
		if plan {
			continue
		}
		// the security notices go on to the address before (Mail.D49-A)
		receives := strings.EqualFold(u.was, u.is.OldAt(s.Now()))
		if err := s.endMailToUnconfirmed(ctx, tx, u, receives); err != nil {
			return failed(err)
		}
	}
	if plan {
		return r, nil
	}
	if _, err := s.putLatch(ctx, tx, AddressesInvalidatedKey); err != nil {
		return failed(err)
	}
	for _, rec := range record {
		row, events := rec(r)
		if _, err := s.writeAudit(ctx, tx, row); err != nil {
			return failed(err)
		}
		for _, e := range events {
			if err := s.writeEvent(ctx, tx, e); err != nil {
				return failed(err)
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return r, nil
}
