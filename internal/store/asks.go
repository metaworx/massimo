// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The requests to a manager in the outbox (AP Mail v1.0, Block 8; the
// server's second_ask.go). A request's row holds the uuid of the factor
// whose reset it asks for: a factor reset, turned off or set up anew has
// another one or none, so that the request is seen to be moot.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// QueueAsk is NewMail for a request to a manager about the factor of uuid
// factor.
func (s *Store) QueueAsk(ctx context.Context, factor string, m OutboxMail, body string, since time.Time, admit func([]OutboxMail) error) (string, error) {
	failed := func(err error) (string, error) { return "", fmt.Errorf("store: request to a manager: %w", err) }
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
	recent, err := s.recentMail(ctx, tx, since)
	if err != nil {
		return "", err
	}
	if err := admit(recent); err != nil {
		return "", err
	}
	if err := insertMail(ctx, tx, uuid, sealed, m); err != nil {
		return failed(err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE mail_outbox SET asked_factor = ? WHERE uuid = ?`, factor, uuid); err != nil {
		return failed(err)
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return uuid, nil
}

// AskedBy returns the user whose factor the request of the mail id asks to
// reset; false where that factor is gone.
func (s *Store) AskedBy(ctx context.Context, id int64) (int64, bool, error) {
	var user int64
	err := s.db.QueryRowContext(ctx, `SELECT f.user_id FROM mail_outbox m JOIN user_factors f ON f.uuid = m.asked_factor
		JOIN users u ON u.id = f.user_id WHERE m.id = ? AND u.deleted_at IS NULL`, id).Scan(&user)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return 0, false, nil
	case err != nil:
		return 0, false, fmt.Errorf("store: request to a manager: %w", err)
	}
	return user, true, nil
}

// CancelAsks cancels the waiting requests about the factor of uuid factor,
// one being sent among them (a try that fails then leaves it cancelled),
// their bodies erased: whoever asked has given that factor since.
func (s *Store) CancelAsks(ctx context.Context, factor string) error {
	_, err := s.execMail(ctx, `UPDATE mail_outbox SET state = ?, body = '', held_since = NULL, updated_at = ? WHERE asked_factor = ? AND state IN (?, ?)`,
		MailCancelled, s.nowText(), factor, MailQueued, MailSending)
	return err
}

// ReleaseFactorAsk takes back the ClaimFactorAsk of the user id made at at,
// where nothing was queued for it.
func (s *Store) ReleaseFactorAsk(ctx context.Context, id int64, at time.Time) error {
	if err := s.writable(); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE users SET factor_asked_at = NULL WHERE id = ? AND factor_asked_at = ?`, id, formatTime(at)); err != nil {
		return fmt.Errorf("store: ask of user %d: %w", id, err)
	}
	return nil
}

// AsksSince counts, for each user, the requests of kind queued for it since
// since, the cancelled ones left out.
func (s *Store) AsksSince(ctx context.Context, kind string, since time.Time) (map[int64]int, error) {
	rows, err := s.outbox(ctx, s.db, `kind = ? AND created_at > ? AND state != ?`, kind, formatTime(since), MailCancelled)
	if err != nil {
		return nil, fmt.Errorf("store: requests to managers: %w", err)
	}
	out := map[int64]int{}
	for _, m := range rows {
		out[m.UserID]++
	}
	return out, nil
}
