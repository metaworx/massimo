// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The open commands of heating units (AP HeatSource v1.3, Block 5): the
// parents that are queued or sent and name a unit (commands.unit_id). The
// server caps them per unit, writes those not yet delivered to a source
// that connects, and ends them where the unit or its integration goes.

import (
	"context"
	"encoding/json"
	"fmt"
)

// openUnitCommands selects the open commands of units; the + keeps SQLite
// to the few rows of commands_pending, as pendingQuery, in place of
// commands_unit, which has every command a unit ever got.
const openUnitCommands = pendingWhere + ` AND +c.parent_id IS NULL AND +c.unit_id IS NOT NULL`

// The open commands of a unit, of every unit, and of an integration's
// units, the deleted ones among them; the oldest first.
const (
	openOfUnit        = `SELECT ` + commandColumns + ` FROM commands c WHERE ` + openUnitCommands + ` AND +c.unit_id = ? ORDER BY c.id`
	openOfEveryUnit   = `SELECT ` + commandColumns + ` FROM commands c WHERE ` + openUnitCommands + ` ORDER BY c.id`
	openOfIntegration = `SELECT ` + commandColumns + ` FROM commands c WHERE ` + openUnitCommands + `
		AND +c.unit_id IN (SELECT id FROM units WHERE integration_id = ?) ORDER BY c.id`
	countOpenOfUnit = `SELECT count(*) FROM commands c WHERE ` + openUnitCommands + ` AND +c.unit_id = ?`
)

// UnitItemConfirmedAfter reports whether a command of the unit's item made
// after the command id was acknowledged.
func (s *Store) UnitItemConfirmedAfter(ctx context.Context, unitID int64, item string, id int64) (bool, error) {
	var yes bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM commands WHERE unit_id = ? AND id > ? AND parent_id IS NULL
		AND state = ? AND json_extract(request, '$.item') = ?)`, unitID, id, StateAcknowledged, item).Scan(&yes)
	if err != nil {
		return false, fmt.Errorf("store: unit commands: %w", err)
	}
	return yes, nil
}

// OpenUnitCommands lists the unit's commands that are queued or sent, of
// every unit for 0, the oldest first, so that two writes of one field keep
// their order.
func (s *Store) OpenUnitCommands(ctx context.Context, unitID int64) ([]Command, error) {
	query, args := openOfEveryUnit, []any(nil)
	if unitID != 0 {
		query, args = openOfUnit, []any{unitID}
	}
	out, err := readCommands(ctx, s.db, query, args...)
	if err != nil {
		return nil, fmt.Errorf("store: unit commands: %w", err)
	}
	return out, nil
}

// CountOpenUnitCommands counts the unit's commands that are queued or sent.
// The count and a later insert are two steps: a caller that caps by it
// keeps them together itself.
func (s *Store) CountOpenUnitCommands(ctx context.Context, unitID int64) (int, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, countOpenOfUnit, unitID).Scan(&n); err != nil {
		return 0, fmt.Errorf("store: unit commands: %w", err)
	}
	return n, nil
}

// EndUnitCommands gives every open command of the unit the final state,
// status and result, as FinishCommand, in one transaction, and returns the
// commands it ended, as they are now, the oldest first: those that are its
// caller's to write a line for.
func (s *Store) EndUnitCommands(ctx context.Context, unitID int64, state string, status int, result json.RawMessage) ([]Command, error) {
	return s.endCommands(ctx, openOfUnit, unitID, state, status, result)
}

// EndIntegrationUnitCommands is EndUnitCommands for every unit of the
// integration.
func (s *Store) EndIntegrationUnitCommands(ctx context.Context, integrationID int64, state string, status int, result json.RawMessage) ([]Command, error) {
	return s.endCommands(ctx, openOfIntegration, integrationID, state, status, result)
}

func (s *Store) endCommands(ctx context.Context, query string, arg int64, state string, status int, result json.RawMessage) ([]Command, error) {
	if err := s.writable(); err != nil {
		return nil, err
	}
	if !Final(state) {
		return nil, fmt.Errorf("store: command state %q is no final one", state)
	}
	text, err := jsonText(result)
	if err != nil {
		return nil, fmt.Errorf("store: command result: %w", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("store: end unit commands: %w", err)
	}
	defer tx.Rollback()
	open, err := readCommands(ctx, tx, query, arg)
	if err != nil {
		return nil, fmt.Errorf("store: end unit commands: %w", err)
	}
	out := []Command{}
	for _, c := range open {
		n, err := s.finishCommand(ctx, tx, c.ID, state, status, text)
		if err != nil {
			return nil, fmt.Errorf("store: command %d: %w", c.ID, err)
		}
		if n == 0 {
			continue
		}
		ended, err := scanCommand(tx.QueryRowContext(ctx, `SELECT `+commandColumns+` FROM commands c WHERE c.id = ?`, c.ID))
		if err != nil {
			return nil, fmt.Errorf("store: command %d: %w", c.ID, err)
		}
		out = append(out, ended)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("store: end unit commands: %w", err)
	}
	return out, nil
}

// readCommands reads the rows of a SELECT of commandColumns, without their
// steps.
func readCommands(ctx context.Context, db rowsQueryer, query string, args ...any) ([]Command, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Command{}
	for rows.Next() {
		c, err := scanCommand(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
