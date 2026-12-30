// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Commands (docs/server.md, "What version 1 prepares", item 7; NOTE
// StoreUsers v1.0: commands history): every write request is a row, the
// parent, and every engine.Command it enqueues is a row beneath it, a
// step, written by the queue's observer. A parent goes queued → sent
// with its first step and takes its final state from the HTTP outcome;
// a step takes its states from the engine. The client's Idempotency-Key
// is kept per user for 24 hours, so that a retried write answers what
// the first one did; finished rows stay for commands.keep_days, 0 for
// ever, pruned in chunks: by a write at most once an hour, one chunk,
// the rest handed to the events' writer, and by the writer within
// moments at a change of the setting (PruneCommandsSoon).

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// The states of a command, docs/design.md section 5.
const (
	StateQueued       = "queued"
	StateSent         = "sent"
	StateAcknowledged = "acknowledged"
	StateFailed       = "failed"
	StateDropped      = "dropped"
)

// ActionStep is the action of a step row.
const ActionStep = "step"

// CommandsKeepDaysKey is the setting that says how many days finished
// commands are kept; 0 or unset keeps them.
const CommandsKeepDaysKey = "commands.keep_days"

// keyKeep is how long an idempotency key answers a retry.
const keyKeep = 24 * time.Hour

// commandsPruneEvery is how often a write prunes the commands: the retention
// counts in days, and a prune on every write would scan the table each
// time. A write removes one chunk at most (pruneCommands).
const commandsPruneEvery = time.Hour

// commandByKey finds the parent a user's Idempotency-Key names within
// its keyKeep: user_id IS ? lets the index on (user_id,
// idempotency_key) serve it, NULL standing for no user; the arguments
// are the user id (nil for none), the key and the oldest created_at.
const commandByKey = `SELECT ` + commandColumns + ` FROM commands c
	WHERE c.user_id IS ? AND c.idempotency_key = ? AND c.parent_id IS NULL AND c.created_at >= ? ORDER BY c.id DESC LIMIT 1`

// Errors of the commands.
var (
	ErrNoCommand = errors.New("store: no such command")
	ErrKeyExists = errors.New("store: idempotency key in use")
)

// Command is one row of commands; a parent carries its Steps when read
// by Command or CommandByUUID.
type Command struct {
	ID         int64
	UUID       string
	ParentID   int64 // 0 for a parent
	CubeID     int64
	UnitID     int64 // the unit of a unit command, 0 for none
	UserID     int64
	TokenID    int64
	Key        string // the Idempotency-Key; "" for none or cleared
	Action     string
	Target     string
	Request    json.RawMessage
	State      string
	Status     int // the HTTP status answered; 0 while running, and for a step
	Result     json.RawMessage
	CreatedAt  time.Time
	UpdatedAt  time.Time
	FinishedAt time.Time
	Version    int64
	Origin     string
	Steps      []Command
}

// Final reports whether a state is one a command does not leave.
func Final(state string) bool {
	return state == StateAcknowledged || state == StateFailed || state == StateDropped
}

func validState(state string) bool {
	switch state {
	case StateQueued, StateSent, StateAcknowledged, StateFailed, StateDropped:
		return true
	}
	return false
}

// jsonText is a JSON document as the store writes it; empty is {}.
func jsonText(raw json.RawMessage) (string, error) {
	if len(raw) == 0 {
		return "{}", nil
	}
	if !json.Valid(raw) {
		return "", errors.New("store: not JSON")
	}
	return string(raw), nil
}

const commandColumns = `c.id, c.uuid, c.parent_id, c.cube_id, c.unit_id, c.user_id, c.token_id, c.idempotency_key, c.action, c.target, c.request, c.state, c.status, c.result,
	c.created_at, c.updated_at, c.finished_at, c.version, c.origin`

func scanCommand(row scanner) (Command, error) {
	var c Command
	var parent, cube, unit, user, token sql.NullInt64
	var request, result string
	var created, updated, finished sql.NullString
	if err := row.Scan(&c.ID, &c.UUID, &parent, &cube, &unit, &user, &token, &c.Key, &c.Action, &c.Target, &request, &c.State, &c.Status, &result,
		&created, &updated, &finished, &c.Version, &c.Origin); err != nil {
		return Command{}, err
	}
	c.ParentID, c.CubeID, c.UserID, c.TokenID = parent.Int64, cube.Int64, user.Int64, token.Int64
	c.UnitID = unit.Int64
	c.Request, c.Result = json.RawMessage(request), json.RawMessage(result)
	c.CreatedAt, c.UpdatedAt, c.FinishedAt = parseTime(created), parseTime(updated), parseTime(finished)
	return c, nil
}

// AddCommand inserts a parent row in state queued with c's CubeID,
// UnitID, UserID, TokenID, Key, Action, Target and Request. A Key the same user
// holds already answers that row with ErrKeyExists, so that a retried
// request is answered rather than run again.
func (s *Store) AddCommand(ctx context.Context, c Command) (Command, error) {
	if err := s.writable(); err != nil {
		return Command{}, err
	}
	request, err := jsonText(c.Request)
	if err != nil {
		return Command{}, fmt.Errorf("store: command request: %w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Command{}, fmt.Errorf("store: add command: %w", err)
	}
	defer tx.Rollback()
	now := s.now()
	if last := s.commandsPruned.Load(); last == 0 || now.Sub(time.Unix(0, last)) >= commandsPruneEvery {
		more, err := s.pruneCommands(ctx, tx, now)
		if err != nil {
			return Command{}, err
		}
		s.commandsPruned.Store(now.UnixNano())
		// A full chunk may leave more: the writer prunes the rest in
		// chunks, and without one the next write takes the next chunk.
		if more && !s.pruneCommandsSoon() {
			s.commandsPruned.Store(0)
		}
	}
	if c.Key != "" {
		have, err := scanCommand(tx.QueryRowContext(ctx, commandByKey, nullID(c.UserID), c.Key, formatTime(now.Add(-keyKeep))))
		if err == nil {
			tx.Rollback()
			out, _, err := s.Command(ctx, have.ID)
			if err != nil {
				return Command{}, err
			}
			return out, ErrKeyExists
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return Command{}, fmt.Errorf("store: add command: %w", err)
		}
	}
	at := formatTime(now)
	res, err := tx.ExecContext(ctx, `INSERT INTO commands (uuid, cube_id, unit_id, user_id, token_id, idempotency_key, action, target, request, state, created_at, updated_at, origin)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		newUUID(), nullID(c.CubeID), nullID(c.UnitID), nullID(c.UserID), nullID(c.TokenID), c.Key, c.Action, c.Target, request, StateQueued, at, at, s.nodeID)
	if err != nil {
		return Command{}, fmt.Errorf("store: add command: %w", err)
	}
	id, _ := res.LastInsertId()
	if err := tx.Commit(); err != nil {
		return Command{}, fmt.Errorf("store: add command: %w", err)
	}
	out, _, err := s.Command(ctx, id)
	return out, err
}

// AddStep inserts a step beneath a parent, in state queued, with the
// parent's Cube, user and token and c's Target and Request.
func (s *Store) AddStep(ctx context.Context, parentID int64, c Command) (Command, error) {
	if err := s.writable(); err != nil {
		return Command{}, err
	}
	request, err := jsonText(c.Request)
	if err != nil {
		return Command{}, fmt.Errorf("store: step request: %w", err)
	}
	at := s.nowText()
	res, err := s.db.ExecContext(ctx, `INSERT INTO commands (uuid, parent_id, cube_id, user_id, token_id, action, target, request, state, created_at, updated_at, origin)
		SELECT ?, id, cube_id, user_id, token_id, ?, ?, ?, ?, ?, ?, ? FROM commands WHERE id = ? AND parent_id IS NULL`,
		newUUID(), ActionStep, c.Target, request, StateQueued, at, at, s.nodeID, parentID)
	if err != nil {
		return Command{}, fmt.Errorf("store: add step: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Command{}, fmt.Errorf("%w: parent %d", ErrNoCommand, parentID)
	}
	id, _ := res.LastInsertId()
	out, _, err := s.Command(ctx, id)
	return out, err
}

// SetCommandState moves a command to a state with the status answered
// (0 for a step, below 0 to keep the one it has) and the result; a final
// state sets finished_at. A step going sent takes its parent from
// queued to sent. A row that is final stays so when sent comes late,
// as a restore's answer may after its run; it then takes the status
// only.
func (s *Store) SetCommandState(ctx context.Context, id int64, state string, status int, result json.RawMessage) error {
	if err := s.writable(); err != nil {
		return err
	}
	if !validState(state) {
		return fmt.Errorf("store: command state %q", state)
	}
	text, err := jsonText(result)
	if err != nil {
		return fmt.Errorf("store: command result: %w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: command %d: %w", id, err)
	}
	defer tx.Rollback()
	now := s.nowText()
	var cur string
	var curStatus int
	switch err := tx.QueryRowContext(ctx, `SELECT state, status FROM commands WHERE id = ?`, id).Scan(&cur, &curStatus); {
	case errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("%w: %d", ErrNoCommand, id)
	case err != nil:
		return fmt.Errorf("store: command %d: %w", id, err)
	}
	if status < 0 {
		status = curStatus
	}
	if state == StateSent && Final(cur) {
		if status != curStatus {
			if _, err := tx.ExecContext(ctx, `UPDATE commands SET status = ?, updated_at = ?, version = version + 1 WHERE id = ?`, status, now, id); err != nil {
				return fmt.Errorf("store: command %d: %w", id, err)
			}
		}
		return tx.Commit()
	}
	var finished any
	if Final(state) {
		finished = now
	}
	if _, err := tx.ExecContext(ctx, `UPDATE commands SET state = ?, status = ?, result = ?, updated_at = ?, finished_at = coalesce(?, finished_at), origin = ?, version = version + 1 WHERE id = ?`,
		state, status, text, now, finished, s.nodeID, id); err != nil {
		return fmt.Errorf("store: command %d: %w", id, err)
	}
	if state == StateSent {
		if _, err := tx.ExecContext(ctx, `UPDATE commands SET state = ?, updated_at = ?, version = version + 1 WHERE id = (SELECT parent_id FROM commands WHERE id = ?) AND state = ?`,
			StateSent, now, id, StateQueued); err != nil {
			return fmt.Errorf("store: command %d: %w", id, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: command %d: %w", id, err)
	}
	return nil
}

// FinishCommand gives a command that is queued or sent its final state,
// with the status (below 0 to keep the one it has) and the result, and
// reports whether this call did it: false, with nothing written, for a row
// that is final already, so that of two who end a command one wins (a
// source's confirmation and the timeout). A row that is none is
// ErrNoCommand. SetCommandState keeps its own rule, by which a later final
// state replaces an earlier one.
func (s *Store) FinishCommand(ctx context.Context, id int64, state string, status int, result json.RawMessage) (won bool, err error) {
	if err := s.writable(); err != nil {
		return false, err
	}
	if !Final(state) {
		return false, fmt.Errorf("store: command state %q is no final one", state)
	}
	text, err := jsonText(result)
	if err != nil {
		return false, fmt.Errorf("store: command result: %w", err)
	}
	n, err := s.finishCommand(ctx, s.db, id, state, status, text)
	if err != nil {
		return false, fmt.Errorf("store: command %d: %w", id, err)
	}
	if n > 0 {
		return true, nil
	}
	var one int
	switch err := s.db.QueryRowContext(ctx, `SELECT 1 FROM commands WHERE id = ?`, id).Scan(&one); {
	case errors.Is(err, sql.ErrNoRows):
		return false, fmt.Errorf("%w: %d", ErrNoCommand, id)
	case err != nil:
		return false, fmt.Errorf("store: command %d: %w", id, err)
	}
	return false, nil
}

// finishCommand is FinishCommand's compare-and-set by q, one statement: the
// rows it changed, 1 or 0.
func (s *Store) finishCommand(ctx context.Context, q execer, id int64, state string, status int, result string) (int64, error) {
	now := s.nowText()
	res, err := q.ExecContext(ctx, `UPDATE commands SET state = ?1, status = CASE WHEN ?2 < 0 THEN status ELSE ?2 END, result = ?3, updated_at = ?4, finished_at = ?5, origin = ?6,
		version = version + 1 WHERE id = ?7 AND `+pendingWhere, state, status, result, now, now, s.nodeID, id)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// Command returns a command by identifier, a parent with its steps.
func (s *Store) Command(ctx context.Context, id int64) (Command, bool, error) {
	return s.commandWhere(ctx, `c.id = ?`, id)
}

// CommandByUUID returns a command by its uuid, a parent with its steps.
func (s *Store) CommandByUUID(ctx context.Context, uuid string) (Command, bool, error) {
	return s.commandWhere(ctx, `c.uuid = ?`, uuid)
}

func (s *Store) commandWhere(ctx context.Context, where string, arg any) (Command, bool, error) {
	c, err := scanCommand(s.db.QueryRowContext(ctx, `SELECT `+commandColumns+` FROM commands c WHERE `+where, arg))
	if errors.Is(err, sql.ErrNoRows) {
		return Command{}, false, nil
	}
	if err != nil {
		return Command{}, false, fmt.Errorf("store: command: %w", err)
	}
	if c.ParentID == 0 {
		if c.Steps, err = s.steps(ctx, c.ID); err != nil {
			return Command{}, false, err
		}
	}
	return c, true, nil
}

// steps lists a parent's steps in order.
func (s *Store) steps(ctx context.Context, parentID int64) ([]Command, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+commandColumns+` FROM commands c WHERE c.parent_id = ? ORDER BY c.id`, parentID)
	if err != nil {
		return nil, fmt.Errorf("store: steps: %w", err)
	}
	defer rows.Close()
	out := []Command{}
	for rows.Next() {
		c, err := scanCommand(rows)
		if err != nil {
			return nil, fmt.Errorf("store: steps: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// pendingWhere selects the queued and sent commands (StateQueued,
// StateSent). The states are written out, as the partial index
// commands_pending names them in its WHERE: SQLite takes a partial index
// only for a query whose terms imply the index's, which bound parameters
// never do.
const pendingWhere = `state IN ('queued', 'sent')`

// pendingQuery is Pending's: the unary + keeps SQLite from taking
// commands_parent for parent_id IS NULL, which every parent, finished
// or not, matches.
const pendingQuery = `SELECT ` + commandColumns + ` FROM commands c WHERE ` + pendingWhere + ` AND +c.parent_id IS NULL ORDER BY c.id`

// Pending lists the parents that are queued or sent, oldest first.
func (s *Store) Pending(ctx context.Context) ([]Command, error) {
	rows, err := s.db.QueryContext(ctx, pendingQuery)
	if err != nil {
		return nil, fmt.Errorf("store: pending: %w", err)
	}
	defer rows.Close()
	out := []Command{}
	for rows.Next() {
		c, err := scanCommand(rows)
		if err != nil {
			return nil, fmt.Errorf("store: pending: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// DropUnfinished moves every queued or sent row to dropped with the
// reason as its error, and code as its code where it is not empty, at
// a start: the queue they were in is gone. The command a live settings
// run names is left out, the run going on. The result is an error
// answer, which a replay of the row answers.
func (s *Store) DropUnfinished(ctx context.Context, reason, code string) (int, error) {
	if err := s.writable(); err != nil {
		return 0, err
	}
	answer := map[string]string{"error": reason}
	if code != "" {
		answer["code"] = code
	}
	result, _ := json.Marshal(answer)
	now := s.nowText()
	res, err := s.db.ExecContext(ctx, `UPDATE commands SET state = ?, result = ?, updated_at = ?, finished_at = ?, origin = ?, version = version + 1 WHERE `+pendingWhere+
		` AND id NOT IN (SELECT command_id FROM config_runs r JOIN cubes q ON q.id = r.cube_id
			WHERE r.command_id IS NOT NULL AND q.deleted_at IS NULL AND r.`+configRunLive+`)`,
		StateDropped, string(result), now, now, s.nodeID)
	if err != nil {
		return 0, fmt.Errorf("store: commands: %w", err)
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

// CommandsKeepDays returns the retention of finished commands in days;
// 0 keeps them.
func (s *Store) CommandsKeepDays(ctx context.Context) (int, error) {
	return s.settingInt(ctx, s.db, CommandsKeepDaysKey)
}

// settingInt reads a setting that holds a JSON number, 0 when unset.
func (s *Store) settingInt(ctx context.Context, q queryer, key string) (int, error) {
	var v string
	err := q.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ? AND deleted_at IS NULL`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("store: setting %s: %w", key, err)
	}
	var n int
	if err := json.Unmarshal([]byte(v), &n); err != nil {
		return 0, fmt.Errorf("store: setting %s: %w", key, err)
	}
	return n, nil
}

// clearKeys forgets the Idempotency-Keys older than keyKeep; the
// argument is the oldest created_at whose key is kept.
const clearKeys = `UPDATE commands SET idempotency_key = '' WHERE idempotency_key <> '' AND created_at < ?`

// finishedBefore selects the finished parents older than a time, the
// argument.
const finishedBefore = `parent_id IS NULL AND finished_at IS NOT NULL AND finished_at < ?`

// commandsChunk is how many finished commands a prune removes per
// statement, each with its steps and the audit and log rows it unlinks,
// so some four times as many rows changed: a write waits for one chunk
// at most, which a larger chunk would lengthen more than it shortens the
// whole prune; a variable so that the tests may lower it.
var commandsChunk = 100

// deleteFinished removes a chunk of the finished parents older than a
// time, the oldest first; the arguments are the time and the chunk.
const deleteFinished = `DELETE FROM commands WHERE id IN (SELECT id FROM commands WHERE ` + finishedBefore + ` LIMIT ?)`

// PruneCommandsSoon asks the events' writer to prune the finished
// commands now, after a change of commands.keep_days, rather than at the
// next write up to an hour later (AP ServerLimits v1.1, Block 6): the
// writer prunes in chunks (PruneCommands), between which it goes on with
// its work and the store's one connection serves the others, and ends at
// its stop as its prune of the log does. The prune counts as the hour's
// of a write from now, so that no write prunes meanwhile. Without a
// writer the next write prunes, an hour after the last at the latest.
func (s *Store) PruneCommandsSoon() {
	s.pruneCommandsSoon()
}

// pruneCommandsSoon is PruneCommandsSoon, and reports whether a writer
// runs to take the prune.
func (s *Store) pruneCommandsSoon() bool {
	w := &s.ev
	w.mu.Lock()
	running := w.done != nil
	w.mu.Unlock()
	if !running {
		return false
	}
	s.commandsPruned.Store(s.now().UnixNano())
	select {
	case w.pruneCommands <- struct{}{}:
	default: // one is pending already
	}
	return true
}

// PruneCommands clears the Idempotency-Keys older than keyKeep and
// removes the finished commands older than commands.keep_days before
// now, their steps with them (ON DELETE CASCADE) and their audit and log
// rows unlinked (ON DELETE SET NULL), in chunks of commandsChunk, each a
// statement of its own, so that the store's one connection is never held
// for long; it returns how many commands it removed, their steps not
// counted. A prune that ends counts as the hour's of a write
// (AddCommand); one that fails or is stopped leaves the next write to
// prune.
func (s *Store) PruneCommands(ctx context.Context, now time.Time) (int, error) {
	return s.pruneCommandChunks(ctx, now, nil)
}

// pruneCommandChunks is PruneCommands with between, when given, run
// after each chunk that removed rows; the prune stops where it returns
// false. A chunk walks the parents from the oldest.
func (s *Store) pruneCommandChunks(ctx context.Context, now time.Time, between func() bool) (removed int, err error) {
	if err := s.writable(); err != nil {
		return 0, err
	}
	stopped := false
	defer func() {
		if err == nil {
			_, err = s.PruneUnits(ctx) // the deleted units the rows named last
		}
		if err != nil || stopped {
			s.commandsPruned.Store(0) // the next write prunes
		} else {
			s.commandsPruned.Store(now.UnixNano())
		}
	}()
	if _, err := s.db.ExecContext(ctx, clearKeys, formatTime(now.Add(-keyKeep))); err != nil {
		return 0, fmt.Errorf("store: prune commands: %w", err)
	}
	days, err := s.CommandsKeepDays(ctx)
	if err != nil || days <= 0 {
		return 0, err
	}
	cutoff := formatTime(now.Add(-time.Duration(days) * 24 * time.Hour))
	for {
		res, err := s.db.ExecContext(ctx, deleteFinished, cutoff, commandsChunk)
		if err != nil {
			return removed, fmt.Errorf("store: prune commands: %w", err)
		}
		n, _ := res.RowsAffected()
		removed += int(n)
		if pruneStep != nil {
			pruneStep()
		}
		if n == 0 {
			break
		}
		if between != nil && !between() {
			stopped = true
			break
		}
	}
	if removed > 0 || stopped {
		s.log.Info("commands pruned", "removed", removed, "keep_days", days, "stopped", stopped)
	}
	return removed, nil
}

// pruneCommands clears the keys older than keyKeep and, with a
// retention set, removes one chunk of the finished parents older than
// it, their steps with them (ON DELETE CASCADE) and their audit and log
// rows unlinked (ON DELETE SET NULL), in the write's transaction, so
// that a write holds the store's one connection no longer for a backlog:
// what a stopped or failed prune left, or a retention a restore or the
// command line shortened. It reports whether the chunk came back full,
// so that more may be left.
func (s *Store) pruneCommands(ctx context.Context, tx *sql.Tx, now time.Time) (more bool, err error) {
	if _, err := tx.ExecContext(ctx, clearKeys, formatTime(now.Add(-keyKeep))); err != nil {
		return false, fmt.Errorf("store: commands: %w", err)
	}
	days, err := s.settingInt(ctx, tx, CommandsKeepDaysKey)
	if err != nil {
		return false, err
	}
	if days <= 0 {
		return false, nil
	}
	res, err := tx.ExecContext(ctx, deleteFinished, formatTime(now.Add(-time.Duration(days)*24*time.Hour)), commandsChunk)
	if err != nil {
		return false, fmt.Errorf("store: commands: %w", err)
	}
	n, _ := res.RowsAffected()
	if n > 0 { // the deleted units those rows named last
		if _, err := pruneUnitRows(ctx, tx); err != nil {
			return false, fmt.Errorf("store: commands: units: %w", err)
		}
	}
	return n >= int64(commandsChunk), nil
}
