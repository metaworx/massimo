// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The owner's labels of the heating units (AP HeatSource v1.3, Block 7;
// docs/store.md section 5, migration 0308): a name in each of the UI's
// languages for a unit and for its items (units.Description.Items). They
// have a table and a reader of their own, since LabelTable is keyed by its
// target alone. A label of an item that left the description stays (L3),
// and goes with the unit's row. Who may see or name a unit is the server's
// to decide; nothing here asks it.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"go.metaworx.ch/massimo/internal/units"
)

// ErrNoUnitItem is an item that the unit's description does not have, or has
// twice.
var ErrNoUnitItem = errors.New("store: no such item of the unit")

// UnitLabelTable is every owner's label of the units: by the unit's row id,
// the item and the language.
type UnitLabelTable map[int64]map[string]map[string]string

// CleanUnitLabel is CleanLabel, and refuses what a source's label must not
// hold either: a format character, but the zero-width joiner.
func CleanUnitLabel(label string) (string, error) {
	label, err := CleanLabel(label)
	if err == nil && strings.ContainsFunc(label, units.RefusedInLabel) {
		err = ErrBadLabel
	}
	if err != nil {
		return "", err
	}
	return label, nil
}

// UnitLabelTable reads every label of the units, those of deleted units
// among them, which history may name.
func (s *Store) UnitLabelTable(ctx context.Context) (UnitLabelTable, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT unit_id, item, language, label FROM unit_labels WHERE deleted_at IS NULL`)
	if err != nil {
		return nil, fmt.Errorf("store: unit labels: %w", err)
	}
	defer rows.Close()
	out := UnitLabelTable{}
	for rows.Next() {
		var unit int64
		var item, lang, label string
		if err := rows.Scan(&unit, &item, &lang, &label); err != nil {
			return nil, fmt.Errorf("store: unit labels: %w", err)
		}
		if out[unit] == nil {
			out[unit] = map[string]map[string]string{}
		}
		if out[unit][item] == nil {
			out[unit][item] = map[string]string{}
		}
		out[unit][item][lang] = label
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: unit labels: %w", err)
	}
	return out, nil
}

// UnitLabels returns the labels of an item of a unit by language, the empty
// one the default; empty for none, also for an item the description does
// not have.
func (s *Store) UnitLabels(ctx context.Context, unitID int64, item string) (map[string]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT language, label FROM unit_labels WHERE unit_id = ? AND item = ? AND deleted_at IS NULL`, unitID, item)
	if err != nil {
		return nil, fmt.Errorf("store: unit labels: %w", err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var lang, label string
		if err := rows.Scan(&lang, &label); err != nil {
			return nil, fmt.Errorf("store: unit labels: %w", err)
		}
		out[lang] = label
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: unit labels: %w", err)
	}
	return out, nil
}

// SetUnitLabel sets the owner's label of an item of a unit in a language, by
// the user by: a new row, or the one there, whose version rises where the
// text changed; the same text again changes nothing. The label is cleaned
// (CleanUnitLabel). A unit that Units would not list is ErrNoUnit; an item
// that its description does not have once, ErrNoUnitItem. It returns the
// label as stored, and the one it had ("" for none).
func (s *Store) SetUnitLabel(ctx context.Context, unitID int64, item, lang, label string, by int64) (stored, before string, err error) {
	if err := s.writable(); err != nil {
		return "", "", err
	}
	if !ValidLabelLanguage(lang) {
		return "", "", ErrBadLabelLanguage
	}
	stored, err = CleanUnitLabel(label)
	if err != nil {
		return "", "", err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", "", fmt.Errorf("store: unit label: %w", err)
	}
	defer tx.Rollback()
	u, err := unitByID(ctx, tx, unitID)
	if err != nil {
		return "", "", err
	}
	if u.Description.Items()[item] != 1 {
		return "", "", ErrNoUnitItem
	}
	var id int64
	now := s.nowText()
	err = tx.QueryRowContext(ctx, `SELECT id, label FROM unit_labels WHERE unit_id = ? AND item = ? AND language = ? AND deleted_at IS NULL`,
		unitID, item, lang).Scan(&id, &before)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		_, err = tx.ExecContext(ctx, `INSERT INTO unit_labels (uuid, unit_id, item, language, label, created_at, updated_at, updated_by, origin)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, newUUID(), unitID, item, lang, stored, now, now, nullID(by), s.nodeID)
	case err != nil:
	case before == stored:
		return stored, before, nil
	default:
		_, err = tx.ExecContext(ctx, `UPDATE unit_labels SET label = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`,
			stored, now, nullID(by), s.nodeID, id)
	}
	if err != nil {
		return "", "", fmt.Errorf("store: unit label: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", "", fmt.Errorf("store: unit label: %w", err)
	}
	return stored, before, nil
}

// DeleteUnitLabel removes the label of an item of a unit in a language, a
// tombstone, also of an item that has left the description; it returns the
// text it had, and "" where there was none, which is no error. A unit that
// Units would not list is ErrNoUnit.
func (s *Store) DeleteUnitLabel(ctx context.Context, unitID int64, item, lang string, by int64) (before string, err error) {
	if err := s.writable(); err != nil {
		return "", err
	}
	if !ValidLabelLanguage(lang) {
		return "", ErrBadLabelLanguage
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("store: unit label: %w", err)
	}
	defer tx.Rollback()
	if _, err := unitByID(ctx, tx, unitID); err != nil {
		return "", err
	}
	var id int64
	err = tx.QueryRowContext(ctx, `SELECT id, label FROM unit_labels WHERE unit_id = ? AND item = ? AND language = ? AND deleted_at IS NULL`,
		unitID, item, lang).Scan(&id, &before)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("store: unit label: %w", err)
	}
	now := s.nowText()
	if _, err := tx.ExecContext(ctx, `UPDATE unit_labels SET deleted_at = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`,
		now, now, nullID(by), s.nodeID, id); err != nil {
		return "", fmt.Errorf("store: unit label: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("store: unit label: %w", err)
	}
	return before, nil
}

// unitByID is the unit of a row's id, ErrNoUnit where Units would not list
// it.
func unitByID(ctx context.Context, q queryer, id int64) (Unit, error) {
	u, err := scanUnit(q.QueryRowContext(ctx, unitsShown+` AND n.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Unit{}, ErrNoUnit
	}
	if err != nil {
		return Unit{}, fmt.Errorf("store: unit %d: %w", id, err)
	}
	return u, nil
}
