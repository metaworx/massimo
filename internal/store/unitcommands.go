// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The open commands of heating units (AP HeatSource v1.3, Block 5): the
// parents that are queued or sent and name a unit (commands.unit_id). The
// server caps them per unit, and ends them where the unit or its
// integration goes, or at a start.

import (
	"context"
	"encoding/json"
	"fmt"
)

// openUnitCommands selects the open commands of units; the + keeps SQLite
// to the few rows of commands_pending, as pendingQuery, in place of
// commands_unit, which has every command a unit ever got.
const openUnitCommands = pendingWhere + ` AND +c.parent_id IS NULL AND +c.unit_id IS NOT NULL`

// The open commands of a unit and of every unit, the oldest first, and the
// count of a unit's.
const (
	openOfUnit      = `SELECT ` + commandColumns + ` FROM commands c WHERE ` + openUnitCommands + ` AND +c.unit_id = ? ORDER BY c.id`
	openOfEveryUnit = `SELECT ` + commandColumns + ` FROM commands c WHERE ` + openUnitCommands + ` ORDER BY c.id`
	countOpenOfUnit = `SELECT count(*) FROM commands c WHERE ` + openUnitCommands + ` AND +c.unit_id = ?`
)

// UnitItemConfirmedAfter reports whether a command of the unit's item made
// after the command id was acknowledged. The item is read off each
// request: no query filters on a content column.
func (s *Store) UnitItemConfirmedAfter(ctx context.Context, unitID int64, item string, id int64) (bool, error) {
	list, err := readCommands(ctx, s.db, `SELECT `+commandColumns+` FROM commands c
		WHERE c.unit_id = ? AND c.id > ? AND c.parent_id IS NULL AND c.state = ?`, unitID, id, StateAcknowledged)
	if err != nil {
		return false, fmt.Errorf("store: unit commands: %w", err)
	}
	for _, c := range list {
		var r UnitRequest
		if json.Unmarshal(c.Request, &r) == nil && r.Item == item {
			return true, nil
		}
	}
	return false, nil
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
