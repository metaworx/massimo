// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The confirmation of an address starts its counting anew, for every
// account (mail_address_resets; AP Mail v1.0, Block 6).

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// mailResetLife is how long a reset is kept: the mails before it have left
// every day's window by then.
const mailResetLife = 24 * time.Hour

// countAnew records that address was confirmed at now, in tx.
func (s *Store) countAnew(ctx context.Context, tx *sql.Tx, address string, now time.Time) error {
	mark := s.recipientMark(address)
	if mark == "" {
		return nil
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO mail_address_resets (mark, reset_at) VALUES (?, ?)
		ON CONFLICT (mark) DO UPDATE SET reset_at = excluded.reset_at`, mark, formatTime(now)); err != nil {
		return fmt.Errorf("mail resets: %w", err)
	}
	return nil
}

// PruneMailResets removes the resets that change no count any more.
func (s *Store) PruneMailResets(ctx context.Context, now time.Time) error {
	_, err := s.execMail(ctx, `DELETE FROM mail_address_resets WHERE reset_at <= ?`, formatTime(now.Add(-mailResetLife)))
	return err
}

// markReset sets Reset on the rows queued before their recipient's last
// confirmation, in tx.
func (s *Store) markReset(ctx context.Context, tx *sql.Tx, mails []OutboxMail) error {
	rows, err := tx.QueryContext(ctx, `SELECT mark, reset_at FROM mail_address_resets`)
	if err != nil {
		return fmt.Errorf("store: mail resets: %w", err)
	}
	defer rows.Close()
	resets := map[string]time.Time{}
	for rows.Next() {
		var mark string
		var at sql.NullString
		if err := rows.Scan(&mark, &at); err != nil {
			return fmt.Errorf("store: mail resets: %w", err)
		}
		resets[mark] = parseTime(at)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("store: mail resets: %w", err)
	}
	if len(resets) == 0 {
		return nil
	}
	for i, m := range mails {
		mark := m.Recipient
		if !strings.HasPrefix(mark, forgottenPrefix) {
			mark = s.recipientMark(mark)
		}
		if at, ok := resets[mark]; ok && m.Created.Before(at) {
			mails[i].Reset = true
		}
	}
	return nil
}
