// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// A one-time code for whoever makes a change of rights that makes themself
// need a second factor (docs/api-v1.md, "A change that asks for
// confirmation"; AP SecondFactor v1.12, Block 15, D97-A, D106-A): it is
// made in the transaction of the change, so that there is never one without
// the other.

import (
	"context"
	"database/sql"
	"fmt"
)

// OwnCode asks a change of rights to make a one-time code for the user
// UserID in its transaction, and to take the mark from every session of
// that user, so that each has the marked capabilities off until the code or
// a factor unlocks it. Code and Setup are what was made, once the change
// has returned without an error.
type OwnCode struct {
	UserID int64
	Code   string
	Setup  SetupCode
}

// giveOwnCode makes in tx the code each of own asks for, nil ones left out.
func (s *Store) giveOwnCode(ctx context.Context, tx *sql.Tx, own []*OwnCode) error {
	for _, o := range own {
		if o == nil {
			continue
		}
		code, c, err := s.makeSetupCode(ctx, tx, o.UserID, SetupCodeUse{})
		if err != nil {
			return err
		}
		if err := s.unmarkSessions(ctx, tx, o.UserID); err != nil {
			return err
		}
		o.Code, o.Setup = code, c
	}
	return nil
}

// changeWith runs change and the codes own asks for in one transaction.
func (s *Store) changeWith(ctx context.Context, own []*OwnCode, change func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: %w", err)
	}
	defer tx.Rollback()
	if err := change(tx); err != nil {
		return err
	}
	if err := s.giveOwnCode(ctx, tx, own); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: %w", err)
	}
	return nil
}
