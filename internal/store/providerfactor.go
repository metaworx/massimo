// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// A user's choice that a sign-in through a provider asks the second factor
// (users.provider_2fa; docs/store.md section 6, "The second factor"; AP
// SecondFactor v1.12, Block 24, D104-C). It is off at first, switched on
// only while the user has a factor, kept by a reset of it and gone where
// the user turns the factor off (DropFactor).

import (
	"context"
	"fmt"
)

// ProviderFactor reports whether the user chose that a sign-in through a
// provider asks the second factor.
func (s *Store) ProviderFactor(ctx context.Context, userID int64) (bool, error) {
	var on bool
	if err := s.db.QueryRowContext(ctx, `SELECT provider_2fa FROM users WHERE id = ?`, userID).Scan(&on); err != nil {
		return false, fmt.Errorf("store: second factor of user %d: %w", userID, err)
	}
	return on, nil
}

// SetProviderFactor switches that choice of the user: on with ErrNoFactor
// where the user has no factor, off always. The user's version is left as
// it is: nothing of the account that a pending step relies on changes.
func (s *Store) SetProviderFactor(ctx context.Context, userID int64, on bool) error {
	if err := s.writable(); err != nil {
		return err
	}
	q := `UPDATE users SET provider_2fa = ?, updated_at = ?, updated_by = ?, origin = ? WHERE id = ? AND deleted_at IS NULL`
	if on {
		q += ` AND EXISTS (SELECT 1 FROM user_factors f WHERE f.user_id = users.id)`
	}
	res, err := s.db.ExecContext(ctx, q, on, s.nowText(), userID, s.nodeID, userID)
	if err != nil {
		return fmt.Errorf("store: second factor of user %d: %w", userID, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		if on {
			return ErrNoFactor
		}
		return fmt.Errorf("%w: %d", ErrNoUser, userID)
	}
	return nil
}
