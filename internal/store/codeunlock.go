// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// A one-time code in a running session (docs/store.md section 6, "The
// second factor"; AP SecondFactor v1.12, Block 22): it unlocks the session,
// the next code made in its place, or it lets the factor being set up be
// stored. Either way it is spent by the uuid judged, in the transaction of
// what it served.

import (
	"context"
	"fmt"
)

// UnlockWithCode spends the one-time code of the uuid judged for the
// session tokenID of the user: in one transaction the code goes, the next
// one is made with its flags and the session is marked as having passed a
// second factor, so that one code unlocks one session however many requests
// bring it. ErrCodeSpent where the code no longer serves, ErrNoToken where
// the session has ended; nothing is changed then.
func (s *Store) UnlockWithCode(ctx context.Context, userID, tokenID int64, uuid string) (string, SetupCode, error) {
	if err := s.writable(); err != nil {
		return "", SetupCode{}, err
	}
	failed := func(err error) (string, SetupCode, error) {
		return "", SetupCode{}, fmt.Errorf("store: unlock of user %d: %w", userID, err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	old, had, err := setupCodeIn(ctx, tx, userID)
	if err != nil {
		return failed(err)
	}
	if !had || old.UUID != uuid || !old.Good(s.now()) {
		return "", SetupCode{}, ErrCodeSpent
	}
	code, next, err := s.makeSetupCode(ctx, tx, userID, old.SetupCodeUse)
	if err != nil {
		return "", SetupCode{}, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE tokens SET factor = 1, origin = ?, version = version + 1 WHERE id = ? AND user_id = ? AND kind = ? AND deleted_at IS NULL`,
		s.nodeID, tokenID, userID, TokenSession)
	if err != nil {
		return failed(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return "", SetupCode{}, fmt.Errorf("%w: %d", ErrNoToken, tokenID)
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return code, next, nil
}

// SetFactorWithCode is SetFactor of a user whose setup the one-time code of
// the uuid allowed: ErrCodeSpent, and nothing stored, where that code has
// been spent, replaced or has expired since. The code goes with the factor
// stored, but one in place of the password, which stays for that.
func (s *Store) SetFactorWithCode(ctx context.Context, userID int64, secret []byte, step int64, uuid string) ([]string, error) {
	if err := s.writable(); err != nil {
		return nil, err
	}
	failed := func(err error) ([]string, error) {
		return nil, fmt.Errorf("store: second factor of user %d: %w", userID, err)
	}
	factor, err := s.sealFactor(secret)
	if err != nil {
		return failed(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	c, had, err := setupCodeIn(ctx, tx, userID)
	if err != nil {
		return failed(err)
	}
	if !had || c.UUID != uuid || !c.Good(s.now()) {
		return nil, ErrCodeSpent
	}
	codes, err := s.storeFactor(ctx, tx, userID, factor, step)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return codes, nil
}
