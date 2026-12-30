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
	// By is the user who ran it from the page, 0 for the command line. That
	// user is not told (the server's tellInvalidated).
	By int64 `json:"by,omitempty"`
}

// stepRank orders the steps, each with the one before; 0 for none.
func stepRank(step string) int {
	return slices.Index([]string{StepSessions, StepPasswords, StepKeys}, step) + 1
}

// putUntold records in tx that step, run by the user by, is to be told. A
// larger step that waits stays, with its time: it says all that this one
// ended. By is that of the step that stands: where a larger one stays, its
// runner is left out and this one's is told; else this one's.
func (s *Store) putUntold(ctx context.Context, tx *sql.Tx, step string, by int64) error {
	var raw string
	err := tx.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ? AND deleted_at IS NULL`, InvalidationUntoldKey).Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("setting %s: %w", InvalidationUntoldKey, err)
	}
	var held UntoldInvalidation
	// one that does not read is replaced
	if err == nil && json.Unmarshal([]byte(raw), &held) == nil && stepRank(held.Step) > stepRank(step) {
		return nil
	}
	return s.putSetting(ctx, tx, InvalidationUntoldKey, UntoldInvalidation{Step: step, At: s.now().UTC().Truncate(time.Second), By: by})
}

// InvalidationUntold is the step that is to be told, with the setting's
// value as ToldInvalidation takes it; ok is false where none waits. A value
// that does not read is a step "", which tells nothing.
func (s *Store) InvalidationUntold(ctx context.Context) (u UntoldInvalidation, value string, ok bool, err error) {
	raw, ok, err := s.Setting(ctx, InvalidationUntoldKey)
	if err != nil || !ok {
		return UntoldInvalidation{}, "", false, err
	}
	if json.Unmarshal(raw, &u) != nil || stepRank(u.Step) == 0 {
		u = UntoldInvalidation{}
	}
	return u, string(raw), true, nil
}

// QueuedMail is a mail of ToldInvalidation: what NewMail takes.
type QueuedMail struct {
	Mail  OutboxMail
	Body  string
	Since time.Time
	Admit func([]OutboxMail) error
}

// ToldInvalidation queues mails and clears the setting whose value is
// value, in one transaction. Where the setting is another by now, or gone,
// nothing is written and done is false. refused are the indexes of the
// mails their Admit refused, which are not queued.
func (s *Store) ToldInvalidation(ctx context.Context, value string, mails []QueuedMail) (refused []int, done bool, err error) {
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
		WHERE key = ? AND value = ? AND deleted_at IS NULL`, now, now, s.nodeID, InvalidationUntoldKey, value)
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
