// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The link that drops the address before at once (AP Mail v1.0, Block 6):
// due after every change that leaves one (users.email_release_due), mailed
// to it, and redeemed by the user signed in.

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"time"
)

// moved records, in tx, a change of the account's address of e at now: its
// time, the release link and mail of the change before void, and a fresh one
// due where an address before is left. An address before that had no end
// gets its days from now.
func (s *Store) moved(ctx context.Context, tx *sql.Tx, userID int64, e *UserEmail, now time.Time) error {
	if e.OldOpen() {
		e.OldUntil = now.Add(emailOldLife)
	}
	e.changed(now)
	e.ReleaseDue = e.OldAt(now) != ""
	if _, err := tx.ExecContext(ctx, `DELETE FROM mail_links WHERE user_id = ? AND kind = ?`, userID, LinkRelease); err != nil {
		return err
	}
	return s.cancelLinkMail(ctx, tx, userID, LinkRelease)
}

// ReleaseDue returns the addresses of every user whose release link is due,
// by the user's id.
func (s *Store) ReleaseDue(ctx context.Context) (map[int64]UserEmail, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+emailColumns+`, id FROM users WHERE email_release_due = 1 AND deleted_at IS NULL`)
	if err != nil {
		return nil, fmt.Errorf("store: addresses to release: %w", err)
	}
	defer rows.Close()
	out := map[int64]UserEmail{}
	for rows.Next() {
		var id int64
		e, err := scanEmail(rows, &id)
		if err != nil {
			return nil, fmt.Errorf("store: addresses to release: %w", err)
		}
		out[id] = e
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: addresses to release: %w", err)
	}
	return out, nil
}

// ReleaseHandled ends the due of the change at changed, mailed or not; a
// later change keeps its own.
func (s *Store) ReleaseHandled(ctx context.Context, userID int64, changed time.Time) error {
	_, err := s.execMail(ctx, `UPDATE users SET email_release_due = 0 WHERE id = ? AND email_changed_at = ?`, userID, formatTime(changed))
	return err
}

// QueueRelease queues the release mail m to the address before of m's user,
// with its link, in one transaction: ErrEmailChanged where that is another
// by now or its time is over, and admit refuses as NewMail's does.
func (s *Store) QueueRelease(ctx context.Context, linkHash string, linkExpires time.Time, m OutboxMail, body string, since time.Time,
	admit func([]OutboxMail) error) (string, error) {
	failed := func(err error) (string, error) { return "", fmt.Errorf("store: release mail: %w", err) }
	if err := s.writable(); err != nil {
		return "", err
	}
	uuid := newUUID()
	sealed, err := s.sealMail(uuid, body)
	if err != nil {
		return failed(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	e, err := emailOf(ctx, tx, m.UserID)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(e.OldAt(m.Created), m.Recipient) {
		return "", ErrEmailChanged
	}
	recent, err := s.recentMail(ctx, tx, since)
	if err != nil {
		return "", err
	}
	recent = slices.DeleteFunc(recent, func(r OutboxMail) bool {
		return r.UserID == m.UserID && r.Kind == LinkRelease && r.State == MailQueued
	})
	if err := admit(recent); err != nil {
		return "", err
	}
	if err := s.cancelLinkMail(ctx, tx, m.UserID, LinkRelease); err != nil {
		return failed(err)
	}
	if err := replaceMailLink(ctx, tx, linkHash, LinkRelease, m.UserID, m.Recipient, linkExpires, m.Created); err != nil {
		return failed(err)
	}
	if err := insertMail(ctx, tx, uuid, sealed, m); err != nil {
		return failed(err)
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return uuid, nil
}

// ReleaseOldAddress drops the address before of a release link's user, in
// tx, the transaction that consumes the link (RedeemMailLink), where it
// still is the link's: else ErrEmailChanged and nothing is written. It
// receives nothing more and counts no more; the outbox keeps its mark
// alone, a mail to it that waits still going. The time of the last change
// stays. The user's reset links, which may have been mailed to it, go.
func (s *Store) ReleaseOldAddress(ctx context.Context, tx *sql.Tx, l MailLink, now time.Time) error {
	if l.Kind != LinkRelease {
		return fmt.Errorf("store: release address: a link of kind %q", l.Kind)
	}
	e, err := emailOf(ctx, tx, l.UserID)
	if err != nil {
		return err
	}
	if old := e.OldAt(now); old == "" || !strings.EqualFold(old, l.Address) {
		return ErrEmailChanged
	}
	e.dropOld()
	e.ReleaseDue = false
	failed := func(err error) error { return fmt.Errorf("store: release address of user %d: %w", l.UserID, err) }
	if err := s.writeEmail(ctx, tx, l.UserID, e, l.UserID); err != nil {
		return failed(err)
	}
	if err := s.forgetRecipients(ctx, tx, l.UserID, e.mailed()...); err != nil {
		return failed(err)
	}
	if err := s.dropResetLinks(ctx, tx, l.UserID); err != nil {
		return failed(err)
	}
	return nil
}
