// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The step of an invalidation that the users have not been told by mail yet
// (AP IncidentTools v1.3, Block 8): every step writes it in its own
// transaction, the running server queues the notices and clears it in the
// transaction that queues them, so that a step is told once also where the
// server ends in between. No API takes it and no restore brings it
// (scopeTables).

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
)

// InvalidationUntoldKey is the setting that holds an UntoldInvalidation.
const InvalidationUntoldKey = "auth.invalidation_untold"

// UntoldInvalidation is a step that is not told yet.
type UntoldInvalidation struct {
	Step string    `json:"step"`
	At   time.Time `json:"at"`
	// Reset says that no removal of passwords that waits to be told left
	// reset by mail off.
	Reset bool `json:"reset,omitempty"`
}

// stepRank orders the steps, each with the one before; 0 for none.
func stepRank(step string) int {
	return slices.Index([]string{StepSessions, StepPasswords, StepKeys}, step) + 1
}

// putUntold records in tx that step is to be told. A larger step that waits
// stays, with its time: it says all that this one ended. reset says that this
// step left reset by mail on; of two removals that wait, either leaving it off
// leaves it off.
func (s *Store) putUntold(ctx context.Context, tx *sql.Tx, step string, reset bool) error {
	var raw string
	err := tx.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ? AND deleted_at IS NULL`, InvalidationUntoldKey).Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("setting %s: %w", InvalidationUntoldKey, err)
	}
	var held UntoldInvalidation
	// one that does not read is replaced
	at := s.now().UTC().Truncate(time.Second)
	if err == nil && json.Unmarshal([]byte(raw), &held) == nil {
		if step != StepSessions && stepRank(held.Step) >= stepRank(StepPasswords) {
			reset = reset && held.Reset
		}
		if stepRank(held.Step) > stepRank(step) {
			// written again only where it says another thing
			if step == StepSessions || reset == held.Reset {
				return nil
			}
			step, at = held.Step, held.At
		}
	}
	return s.putSetting(ctx, tx, InvalidationUntoldKey, UntoldInvalidation{Step: step, At: at, Reset: reset})
}

// InvalidationUntold is the step that is to be told, with the version of
// its record as ToldInvalidation takes it; ok is false where none waits. A
// value that does not read is a step "", which tells nothing.
func (s *Store) InvalidationUntold(ctx context.Context) (u UntoldInvalidation, version int64, ok bool, err error) {
	var raw string
	err = s.db.QueryRowContext(ctx, `SELECT value, version FROM settings WHERE key = ? AND deleted_at IS NULL`, InvalidationUntoldKey).Scan(&raw, &version)
	if errors.Is(err, sql.ErrNoRows) {
		return UntoldInvalidation{}, 0, false, nil
	}
	if err != nil {
		return UntoldInvalidation{}, 0, false, fmt.Errorf("store: setting %s: %w", InvalidationUntoldKey, err)
	}
	if json.Unmarshal([]byte(raw), &u) != nil || stepRank(u.Step) == 0 {
		u = UntoldInvalidation{}
	}
	return u, version, true, nil
}

// QueuedMail is a mail of ToldInvalidation: what NewMail takes.
type QueuedMail struct {
	Mail  OutboxMail
	Body  string
	Since time.Time
	Admit func([]OutboxMail) error
}

// ToldInvalidation queues mails and clears the record of version, in one
// transaction. Where the record was written again since, or is gone,
// nothing is written and done is false. refused are the indexes of the
// mails their Admit refused, which are not queued.
func (s *Store) ToldInvalidation(ctx context.Context, version int64, mails []QueuedMail) (refused []int, done bool, err error) {
	failed := func(err error) ([]int, bool, error) {
		return nil, false, fmt.Errorf("store: setting %s: %w", InvalidationUntoldKey, err)
	}
	if err := s.writable(); err != nil {
		return failed(err)
	}
	uuids, sealed := make([]string, len(mails)), make([]string, len(mails))
	for i, m := range mails {
		uuids[i] = newUUID()
		if sealed[i], err = s.sealMail(uuids[i], m.Body); err != nil {
			return failed(err)
		}
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	// the write first: it holds other writers off until the commit
	now := s.nowText()
	res, err := tx.ExecContext(ctx, `UPDATE settings SET deleted_at = ?, updated_at = ?, updated_by = NULL, origin = ?, version = version + 1
		WHERE key = ? AND version = ? AND deleted_at IS NULL`, now, now, s.nodeID, InvalidationUntoldKey, version)
	if err != nil {
		return failed(err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return failed(err)
	} else if n == 0 {
		return nil, false, nil
	}
	for i, m := range mails {
		recent, err := s.recentMail(ctx, tx, m.Since)
		if err != nil {
			return failed(err)
		}
		if m.Admit(recent) != nil {
			refused = append(refused, i)
			continue
		}
		if err := insertMail(ctx, tx, uuids[i], sealed[i], m.Mail); err != nil {
			return failed(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return refused, true, nil
}
