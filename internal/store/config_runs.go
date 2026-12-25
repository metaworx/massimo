// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Settings runs (AP HouseSettings v1.5, Block 3; docs/store.md section 5):
// per Cube the one run the server holds, kept so that it goes on after a
// restart. The values are JSON as the server writes them; the store reads
// none of them.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// The states of a run that is not over; every other state is one a run
// does not leave.
const (
	ConfigRunRunning = "running"
	ConfigRunWaiting = "waiting"
)

// configRunLive selects the live runs; the states are written out, as in
// pendingWhere.
const configRunLive = `state IN ('running', 'waiting')`

// ConfigRun is a settings run.
type ConfigRun struct {
	ID              int64
	UUID            string
	CubeID          int64
	Kind            string
	State, Why      string
	Command         string // the uuid of the request's command; "" for none
	UserID, TokenID int64
	Started, Ended  time.Time
	Alive           time.Time
	Idle            time.Duration // kept to the second
	Values          []ConfigRunValue
}

// ConfigRunValue is one field of one thermostat of a run; Pos is its
// place among the run's.
type ConfigRunValue struct {
	Pos           int
	Room          uint8
	Device        string // the radio address
	Field         string
	Old, New, Was json.RawMessage
	State, Why    string
	Attempts      int
	Partial       bool
	Resent        bool
	Restarted     bool // sent again after a restart already
	CutAt, SentAt time.Time
	Stale         bool // the device showed the new value before the send
}

func optionalTime(t time.Time) any {
	if t.IsZero() {
		return nil
	}
	return formatTime(t)
}

func valueText(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "null"
	}
	return string(raw)
}

// ReplaceConfigRun keeps r as its Cube's run, the one before it removed
// with its values, and returns its row's identifier.
func (s *Store) ReplaceConfigRun(ctx context.Context, r ConfigRun) (int64, error) {
	if err := s.writable(); err != nil {
		return 0, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("store: settings run: %w", err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM config_runs WHERE cube_id = ?`, r.CubeID); err != nil {
		return 0, fmt.Errorf("store: settings run: %w", err)
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO config_runs (uuid, cube_id, kind, state, why, command_id, user_id, token_id, started, ended, alive, idle)
		VALUES (?, ?, ?, ?, ?, (SELECT id FROM commands WHERE uuid = ?), ?, ?, ?, ?, ?, ?)`,
		r.UUID, r.CubeID, r.Kind, r.State, r.Why, r.Command, nullID(r.UserID), nullID(r.TokenID),
		formatTime(r.Started), optionalTime(r.Ended), formatTime(r.Alive), int64(r.Idle/time.Second))
	if err != nil {
		return 0, fmt.Errorf("store: settings run: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("store: settings run: %w", err)
	}
	for _, v := range r.Values {
		if _, err := tx.ExecContext(ctx, `INSERT INTO config_run_values (run_id, pos, room, device, field, old, new, was, state, why, attempts, partial, resent, restarted, cut_at, sent_at, stale)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, id, v.Pos, v.Room, v.Device, v.Field, valueText(v.Old), valueText(v.New), valueText(v.Was),
			v.State, v.Why, v.Attempts, v.Partial, v.Resent, v.Restarted, optionalTime(v.CutAt), optionalTime(v.SentAt), v.Stale); err != nil {
			return 0, fmt.Errorf("store: settings run: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("store: settings run: %w", err)
	}
	return id, nil
}

// ConfigRunUpdate is what changed of the run UUID: its state and why, when it
// ended (zero: not), the time it was last alive (zero: kept as it is), its
// idle time, and the values that changed.
type ConfigRunUpdate struct {
	UUID         string // a row identifier is used again once its row is gone
	State, Why   string
	Ended, Alive time.Time
	Idle         time.Duration
	Values       []ConfigRunValue
}

// UpdateConfigRun writes u to the run id in one transaction. A run that
// is over stays over: its state is not set back to a live one. A run that
// has been replaced since is left alone.
func (s *Store) UpdateConfigRun(ctx context.Context, id int64, u ConfigRunUpdate) error {
	if err := s.writable(); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: settings run %d: %w", id, err)
	}
	defer tx.Rollback()
	var alive any
	if !u.Alive.IsZero() {
		alive = formatTime(u.Alive)
	}
	live := u.State == ConfigRunRunning || u.State == ConfigRunWaiting
	res, err := tx.ExecContext(ctx, `UPDATE config_runs SET
		state = CASE WHEN ? AND NOT `+configRunLive+` THEN state ELSE ? END,
		why = CASE WHEN ? AND NOT `+configRunLive+` THEN why ELSE ? END,
		ended = coalesce(ended, ?), alive = coalesce(?, alive), idle = ? WHERE id = ? AND uuid = ?`,
		live, u.State, live, u.Why, optionalTime(u.Ended), alive, int64(u.Idle/time.Second), id, u.UUID)
	if err != nil {
		return fmt.Errorf("store: settings run %d: %w", id, err)
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return err // replaced since
	}
	for _, v := range u.Values {
		if _, err := tx.ExecContext(ctx, `UPDATE config_run_values SET was = ?, state = ?, why = ?, attempts = ?, partial = ?, resent = ?, restarted = ?, cut_at = ?, sent_at = ?, stale = ?
			WHERE run_id = ? AND pos = ?`, valueText(v.Was), v.State, v.Why, v.Attempts, v.Partial, v.Resent, v.Restarted, optionalTime(v.CutAt), optionalTime(v.SentAt), v.Stale, id, v.Pos); err != nil {
			return fmt.Errorf("store: settings run %d: %w", id, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: settings run %d: %w", id, err)
	}
	return nil
}

const configRunColumns = `r.id, r.uuid, r.cube_id, r.kind, r.state, r.why, coalesce(c.uuid, ''), r.user_id, r.token_id, r.started, r.ended, r.alive, r.idle`

// ConfigRunOf is the run kept for a Cube, live or over, with its values in
// their order; false for none, and for a Cube that is removed.
func (s *Store) ConfigRunOf(ctx context.Context, cubeID int64) (ConfigRun, bool, error) {
	var r ConfigRun
	var user, token sql.NullInt64
	var started, ended, alive sql.NullString
	var idle int64
	err := s.db.QueryRowContext(ctx, `SELECT `+configRunColumns+` FROM config_runs r JOIN cubes q ON q.id = r.cube_id
		LEFT JOIN commands c ON c.id = r.command_id WHERE r.cube_id = ? AND q.deleted_at IS NULL`, cubeID).
		Scan(&r.ID, &r.UUID, &r.CubeID, &r.Kind, &r.State, &r.Why, &r.Command, &user, &token, &started, &ended, &alive, &idle)
	if errors.Is(err, sql.ErrNoRows) {
		return ConfigRun{}, false, nil
	}
	if err != nil {
		return ConfigRun{}, false, fmt.Errorf("store: settings run: %w", err)
	}
	r.UserID, r.TokenID = user.Int64, token.Int64
	r.Started, r.Ended, r.Alive = parseTime(started), parseTime(ended), parseTime(alive)
	r.Idle = time.Duration(idle) * time.Second
	rows, err := s.db.QueryContext(ctx, `SELECT pos, room, device, field, old, new, was, state, why, attempts, partial, resent, restarted, cut_at, sent_at, stale
		FROM config_run_values WHERE run_id = ? ORDER BY pos`, r.ID)
	if err != nil {
		return ConfigRun{}, false, fmt.Errorf("store: settings run: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var v ConfigRunValue
		var old, new_, was string
		var cut, sentAt sql.NullString
		if err := rows.Scan(&v.Pos, &v.Room, &v.Device, &v.Field, &old, &new_, &was, &v.State, &v.Why, &v.Attempts, &v.Partial, &v.Resent, &v.Restarted, &cut, &sentAt, &v.Stale); err != nil {
			return ConfigRun{}, false, fmt.Errorf("store: settings run: %w", err)
		}
		v.Old, v.New, v.Was = json.RawMessage(old), json.RawMessage(new_), json.RawMessage(was)
		v.CutAt, v.SentAt = parseTime(cut), parseTime(sentAt)
		r.Values = append(r.Values, v)
	}
	if err := rows.Err(); err != nil {
		return ConfigRun{}, false, fmt.Errorf("store: settings run: %w", err)
	}
	return r, true, nil
}

// Live reports whether the run is running or waiting.
func (r ConfigRun) Live() bool { return r.State == ConfigRunRunning || r.State == ConfigRunWaiting }

// endCubesRun ends a removed Cube's run, live ones only, in tx.
func (s *Store) endCubesRun(ctx context.Context, tx *sql.Tx, cubeID int64, why string) error {
	_, err := tx.ExecContext(ctx, `UPDATE config_runs SET state = 'interrupted', why = ?, ended = ? WHERE cube_id = ? AND `+configRunLive,
		why, s.nowText(), cubeID)
	return err
}
