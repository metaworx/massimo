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
	ConfigRunRunning     = "running"
	ConfigRunWaiting     = "waiting"
	configRunInterrupted = "interrupted"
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
	// IdentityID is the integration's user a call that started it acted
	// for (user_identities), 0 for none, with that call's level and
	// installation id.
	IdentityID      int64
	Level, Instance string
	// RealUserID is the real user of the starting call, 0 for a run of no
	// user. CommandID is the command's row, set by ConfigRunOf alone.
	RealUserID, CommandID int64
	Values                []ConfigRunValue
	// Restore and Steps are a restore's, a run of that kind; nil for any
	// other.
	Restore *ConfigRunRestore
	Steps   []ConfigRunStep
}

// ConfigRunRestore is what a restore restores.
type ConfigRunRestore struct {
	Backup json.RawMessage // the backup file
	// Options are the plan's options, Hash the hash of the file's
	// configuration, Plan the plan's.
	Options        json.RawMessage
	Hash, Plan     string
	RadioCommands  int
	BeforeBackupID int64 // 0 for none
	// Aborting says that the restore was aborted and still has a move to
	// finish.
	Aborting bool
}

// ConfigRunStep is one step of a restore; Pos is its place among them.
type ConfigRunStep struct {
	Pos        int
	Kind       string
	Device     string // the radio address; "" for none
	Room       uint8
	Text       string
	State, Why string
	Attempts   int
	Data       json.RawMessage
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
	Force         bool // sent although the device has not the old value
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

// configRunTx runs f in one transaction. With durable the commit is
// synced to the disk (synchronous=FULL, which waits for no reader, as a
// checkpoint would), so that a power cut keeps it and every commit
// before it; else it is as every commit of the store (NORMAL).
func (s *Store) configRunTx(ctx context.Context, durable bool, f func(*sql.Tx) error) error {
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if durable {
		if _, err := conn.ExecContext(ctx, `PRAGMA synchronous = FULL`); err != nil {
			return err
		}
		defer conn.ExecContext(context.WithoutCancel(ctx), `PRAGMA synchronous = NORMAL`)
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// ReplaceConfigRun keeps r as its Cube's run, the one before it removed
// with its values, and returns its row's identifier. The commit is
// durable. It sets any run, a finished one too, as r says.
func (s *Store) ReplaceConfigRun(ctx context.Context, r ConfigRun) (int64, error) {
	if err := s.writable(); err != nil {
		return 0, err
	}
	var id int64
	err := s.configRunTx(ctx, true, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM config_runs WHERE cube_id = ?`, r.CubeID); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO config_runs (uuid, cube_id, kind, state, why, command_id, user_id, token_id, identity_id, level, instance, started, ended, alive, idle, real_user_id)
			VALUES (?, ?, ?, ?, ?, (SELECT id FROM commands WHERE uuid = ?), ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			r.UUID, r.CubeID, r.Kind, r.State, r.Why, r.Command, nullID(r.UserID), nullID(r.TokenID), nullID(r.IdentityID), r.Level, r.Instance,
			formatTime(r.Started), optionalTime(r.Ended), formatTime(r.Alive), int64(r.Idle/time.Second),
			nullID(r.RealUserID))
		if err != nil {
			return err
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
		if x := r.Restore; x != nil {
			if _, err := tx.ExecContext(ctx, `INSERT INTO config_run_restores (run_id, backup, options, hash, plan, radio_commands, before_backup_id)
				VALUES (?, ?, ?, ?, ?, ?, ?)`, id, string(x.Backup), string(x.Options), x.Hash, x.Plan, x.RadioCommands, nullID(x.BeforeBackupID)); err != nil {
				return err
			}
		}
		for _, v := range r.Steps {
			if _, err := tx.ExecContext(ctx, `INSERT INTO config_run_steps (run_id, pos, kind, device, room, text, state, why, attempts, data)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, id, v.Pos, v.Kind, v.Device, v.Room, v.Text, v.State, v.Why, v.Attempts, valueText(v.Data)); err != nil {
				return err
			}
		}
		for _, v := range r.Values {
			if _, err := tx.ExecContext(ctx, `INSERT INTO config_run_values (run_id, pos, room, device, field, old, new, was, state, why, attempts, partial, resent, restarted, cut_at, sent_at, stale, forced)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, id, v.Pos, v.Room, v.Device, v.Field, valueText(v.Old), valueText(v.New), valueText(v.Was),
				v.State, v.Why, v.Attempts, v.Partial, v.Resent, v.Restarted, optionalTime(v.CutAt), optionalTime(v.SentAt), v.Stale, v.Force); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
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
	Steps        []ConfigRunStep // of a restore, those that changed
	Durable      bool            // synced to the disk before it returns
	Aborting     bool            // of a restore: aborted
}

// UpdateConfigRun writes u to the run id in one transaction. A run that
// is over stays over: its state is not set back to a live one. A run that
// has been replaced since is left alone.
func (s *Store) UpdateConfigRun(ctx context.Context, id int64, u ConfigRunUpdate) error {
	if err := s.writable(); err != nil {
		return err
	}
	var alive any
	if !u.Alive.IsZero() {
		alive = formatTime(u.Alive)
	}
	live := u.State == ConfigRunRunning || u.State == ConfigRunWaiting
	err := s.configRunTx(ctx, u.Durable, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `UPDATE config_runs SET
			state = CASE WHEN ? AND NOT `+configRunLive+` THEN state ELSE ? END,
			why = CASE WHEN ? AND NOT `+configRunLive+` THEN why ELSE ? END,
			ended = coalesce(ended, ?), alive = coalesce(?, alive), idle = ? WHERE id = ? AND uuid = ?`,
			live, u.State, live, u.Why, optionalTime(u.Ended), alive, int64(u.Idle/time.Second), id, u.UUID)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			return err // replaced since
		}
		if u.Aborting {
			if _, err := tx.ExecContext(ctx, `UPDATE config_run_restores SET aborting = 1 WHERE run_id = ?`, id); err != nil {
				return err
			}
		}
		for _, v := range u.Steps {
			if _, err := tx.ExecContext(ctx, `UPDATE config_run_steps SET state = ?, why = ?, attempts = ?, data = ? WHERE run_id = ? AND pos = ?`,
				v.State, v.Why, v.Attempts, valueText(v.Data), id, v.Pos); err != nil {
				return err
			}
		}
		for _, v := range u.Values {
			if _, err := tx.ExecContext(ctx, `UPDATE config_run_values SET was = ?, state = ?, why = ?, attempts = ?, partial = ?, resent = ?, restarted = ?, cut_at = ?, sent_at = ?, stale = ?, forced = ?
				WHERE run_id = ? AND pos = ?`, valueText(v.Was), v.State, v.Why, v.Attempts, v.Partial, v.Resent, v.Restarted, optionalTime(v.CutAt), optionalTime(v.SentAt), v.Stale, v.Force, id, v.Pos); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("store: settings run %d: %w", id, err)
	}
	return nil
}

const configRunColumns = `r.id, r.uuid, r.cube_id, r.kind, r.state, r.why, coalesce(c.uuid, ''), r.user_id, r.token_id, r.identity_id, r.level, r.instance, r.started, r.ended, r.alive, r.idle`

// ConfigRunOf is the run kept for a Cube, live or over, with its values in
// their order; false for none, and for a Cube that is removed.
func (s *Store) ConfigRunOf(ctx context.Context, cubeID int64) (ConfigRun, bool, error) {
	var r ConfigRun
	var user, token, identity, real, command sql.NullInt64
	var started, ended, alive sql.NullString
	var idle int64
	err := s.db.QueryRowContext(ctx, `SELECT `+configRunColumns+`, r.real_user_id, r.command_id FROM config_runs r JOIN cubes q ON q.id = r.cube_id
		LEFT JOIN commands c ON c.id = r.command_id WHERE r.cube_id = ? AND q.deleted_at IS NULL`, cubeID).
		Scan(&r.ID, &r.UUID, &r.CubeID, &r.Kind, &r.State, &r.Why, &r.Command, &user, &token, &identity, &r.Level, &r.Instance, &started, &ended, &alive, &idle, &real, &command)
	if errors.Is(err, sql.ErrNoRows) {
		return ConfigRun{}, false, nil
	}
	if err != nil {
		return ConfigRun{}, false, fmt.Errorf("store: settings run: %w", err)
	}
	r.UserID, r.TokenID, r.IdentityID = user.Int64, token.Int64, identity.Int64
	r.RealUserID, r.CommandID = real.Int64, command.Int64
	r.Started, r.Ended, r.Alive = parseTime(started), parseTime(ended), parseTime(alive)
	r.Idle = time.Duration(idle) * time.Second
	rows, err := s.db.QueryContext(ctx, `SELECT pos, room, device, field, old, new, was, state, why, attempts, partial, resent, restarted, cut_at, sent_at, stale, forced
		FROM config_run_values WHERE run_id = ? ORDER BY pos`, r.ID)
	if err != nil {
		return ConfigRun{}, false, fmt.Errorf("store: settings run: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var v ConfigRunValue
		var old, new_, was string
		var cut, sentAt sql.NullString
		if err := rows.Scan(&v.Pos, &v.Room, &v.Device, &v.Field, &old, &new_, &was, &v.State, &v.Why, &v.Attempts, &v.Partial, &v.Resent, &v.Restarted, &cut, &sentAt, &v.Stale, &v.Force); err != nil {
			return ConfigRun{}, false, fmt.Errorf("store: settings run: %w", err)
		}
		v.Old, v.New, v.Was = json.RawMessage(old), json.RawMessage(new_), json.RawMessage(was)
		v.CutAt, v.SentAt = parseTime(cut), parseTime(sentAt)
		r.Values = append(r.Values, v)
	}
	if err := rows.Err(); err != nil {
		return ConfigRun{}, false, fmt.Errorf("store: settings run: %w", err)
	}
	rows.Close()
	if err := s.configRunRestore(ctx, &r); err != nil {
		return ConfigRun{}, false, fmt.Errorf("store: settings run: %w", err)
	}
	return r, true, nil
}

// configRunRestore reads what a restore restores and its steps into r.
func (s *Store) configRunRestore(ctx context.Context, r *ConfigRun) error {
	var x ConfigRunRestore
	var file, options string
	var before sql.NullInt64
	err := s.db.QueryRowContext(ctx, `SELECT backup, options, hash, plan, radio_commands, before_backup_id, aborting FROM config_run_restores WHERE run_id = ?`, r.ID).
		Scan(&file, &options, &x.Hash, &x.Plan, &x.RadioCommands, &before, &x.Aborting)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	x.Backup, x.Options, x.BeforeBackupID = json.RawMessage(file), json.RawMessage(options), before.Int64
	r.Restore = &x
	rows, err := s.db.QueryContext(ctx, `SELECT pos, kind, device, room, text, state, why, attempts, data FROM config_run_steps WHERE run_id = ? ORDER BY pos`, r.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var v ConfigRunStep
		var data string
		if err := rows.Scan(&v.Pos, &v.Kind, &v.Device, &v.Room, &v.Text, &v.State, &v.Why, &v.Attempts, &data); err != nil {
			return err
		}
		v.Data = json.RawMessage(data)
		r.Steps = append(r.Steps, v)
	}
	return rows.Err()
}

// Live reports whether the run is running or waiting.
func (r ConfigRun) Live() bool { return r.State == ConfigRunRunning || r.State == ConfigRunWaiting }

// endCubesRun ends a removed Cube's run, live ones only, in tx.
func (s *Store) endCubesRun(ctx context.Context, tx *sql.Tx, cubeID int64, why string) error {
	_, err := tx.ExecContext(ctx, `UPDATE config_runs SET state = 'interrupted', why = ?, ended = ? WHERE cube_id = ? AND `+configRunLive,
		why, s.nowText(), cubeID)
	return err
}
