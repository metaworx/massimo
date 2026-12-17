// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Labels (AP Apartments v1.4, Block 5; docs/store.md section 5, migration
// 0303): a name for a room, a device, an apartment or a role in each of
// the UI's languages, kept in one table per target type (D18-A), each row
// bound to its target's row and gone with it (D17-A). The empty language
// stands where no language is asked for or none has a label; the API
// spells it default. A label of a target marked removed stays, and no
// route reads it (the reads here leave such a target out). A device's
// labels belong to its life (D13-A): a new life of the same device is
// started with a copy of the last life's labels, in the transaction that
// starts it, and a replacement copies the predecessor's onto its
// successor. The resolver that puts a label in place of a name is the
// server's (internal/server/labels.go); this file keeps the rows.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// LabelKind is the type of a label's target.
type LabelKind string

// The label targets.
const (
	LabelRoom      LabelKind = "room"
	LabelDevice    LabelKind = "device"
	LabelApartment LabelKind = "apartment"
	LabelRole      LabelKind = "role"
)

// MaxLabel is the longest label, in bytes.
const MaxLabel = 64

// LabelLanguages are the languages a label may be in, beside the empty one.
var LabelLanguages = []string{"de", "en", "fr", "it", "nl", "pl"}

// LabelLanguagesKey is the setting that lists the languages the page offers
// a label in (AP Apartments v1.4, Block 6, D20-A): a comma-separated list of
// LabelLanguages in their fixed order, empty by default. A narrowing never
// deletes a label; it only shows no row for the language.
const LabelLanguagesKey = "labels.languages"

// ErrBadLabel is a label the store refuses: empty after its trim, over
// MaxLabel bytes, not UTF-8, or holding a control character.
var ErrBadLabel = errors.New("store: bad label")

// ErrBadLabelLanguage is a language that is none of LabelLanguages and
// not the empty one.
var ErrBadLabelLanguage = errors.New("store: bad label language")

// ErrNoLabelTarget is a target with no live row.
var ErrNoLabelTarget = errors.New("store: no such label target")

// labelTables names the table of a kind's labels, and its targets'.
var labelTables = map[LabelKind]struct{ labels, target string }{
	LabelRoom:      {"room_labels", "rooms"},
	LabelDevice:    {"device_labels", "devices"},
	LabelApartment: {"apartment_labels", "apartments"},
	LabelRole:      {"role_labels", "roles"},
}

// ValidLabelLanguage reports whether lang is one of LabelLanguages or empty.
func ValidLabelLanguage(lang string) bool {
	return lang == "" || slices.Contains(LabelLanguages, lang)
}

// CleanLabel trims a label and checks it: 1 to MaxLabel bytes of UTF-8,
// no control character.
func CleanLabel(label string) (string, error) {
	label = strings.TrimSpace(label)
	if label == "" || len(label) > MaxLabel || !utf8.ValidString(label) {
		return "", ErrBadLabel
	}
	for _, r := range label {
		if unicode.IsControl(r) {
			return "", ErrBadLabel
		}
	}
	return label, nil
}

// Labels returns the labels of a target by language, the empty one the default;
// empty for none, and for a target marked removed.
func (s *Store) Labels(ctx context.Context, kind LabelKind, targetID int64) (map[string]string, error) {
	t, ok := labelTables[kind]
	if !ok {
		return nil, fmt.Errorf("store: labels: no kind %q", kind)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT l.language, l.label FROM `+t.labels+` l JOIN `+t.target+` t ON t.id = l.target_id
		WHERE l.target_id = ? AND l.deleted_at IS NULL AND t.deleted_at IS NULL`, targetID)
	if err != nil {
		return nil, fmt.Errorf("store: labels: %w", err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var lang, label string
		if err := rows.Scan(&lang, &label); err != nil {
			return nil, fmt.Errorf("store: labels: %w", err)
		}
		out[lang] = label
	}
	return out, rows.Err()
}

// LabelTable is every label of a kind, by language, read by the key of
// the target and by its row: a room's, a device life's or an apartment's
// uuid, a role's key; and the rows' ids, which a log row names.
type LabelTable struct {
	ByKey map[string]map[string]string
	ByID  map[int64]map[string]string
}

// LabelTable reads every label of a kind. A device life that was merged
// into another (a revival) is read through the one it was merged into,
// one step (merged_into), so that both name the labels of the life that
// continues; the labels of the merged row itself are not read. A target
// marked removed has none here.
func (s *Store) LabelTable(ctx context.Context, kind LabelKind) (LabelTable, error) {
	t, ok := labelTables[kind]
	if !ok {
		return LabelTable{}, fmt.Errorf("store: labels: no kind %q", kind)
	}
	var query string
	switch kind {
	case LabelDevice:
		query = `SELECT d.id, d.uuid, l.language, l.label FROM device_labels l
			JOIN devices m ON m.id = l.target_id AND m.deleted_at IS NULL AND m.merged_into IS NULL
			JOIN devices d ON d.id = m.id OR d.merged_into = m.id
			WHERE l.deleted_at IS NULL`
	case LabelRole:
		query = `SELECT t.id, t.key, l.language, l.label FROM role_labels l JOIN roles t ON t.id = l.target_id
			WHERE l.deleted_at IS NULL AND t.deleted_at IS NULL`
	default:
		query = `SELECT t.id, t.uuid, l.language, l.label FROM ` + t.labels + ` l JOIN ` + t.target + ` t ON t.id = l.target_id
			WHERE l.deleted_at IS NULL AND t.deleted_at IS NULL`
	}
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return LabelTable{}, fmt.Errorf("store: labels: %w", err)
	}
	defer rows.Close()
	out := LabelTable{ByKey: map[string]map[string]string{}, ByID: map[int64]map[string]string{}}
	for rows.Next() {
		var id int64
		var key, lang, label string
		if err := rows.Scan(&id, &key, &lang, &label); err != nil {
			return LabelTable{}, fmt.Errorf("store: labels: %w", err)
		}
		if out.ByKey[key] == nil {
			out.ByKey[key] = map[string]string{}
			out.ByID[id] = out.ByKey[key]
		}
		out.ByKey[key][lang] = label
	}
	return out, rows.Err()
}

// SetLabel sets the label of a target in a language, by the user by: a
// new row, or the one there, whose version rises where the text changed;
// the same text again changes nothing. The label is trimmed and checked
// (CleanLabel); a target with no live row is ErrNoLabelTarget. It returns
// the label as stored, and the one it had ("" for none).
func (s *Store) SetLabel(ctx context.Context, kind LabelKind, targetID int64, lang, label string, by int64) (stored, before string, err error) {
	if err := s.writable(); err != nil {
		return "", "", err
	}
	if !ValidLabelLanguage(lang) {
		return "", "", ErrBadLabelLanguage
	}
	stored, err = CleanLabel(label)
	if err != nil {
		return "", "", err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", "", fmt.Errorf("store: label: %w", err)
	}
	defer tx.Rollback()
	if err := s.labelTargetLive(ctx, tx, kind, targetID); err != nil {
		return "", "", err
	}
	before, err = s.upsertLabel(ctx, tx, kind, targetID, lang, stored, by)
	if err != nil {
		return "", "", err
	}
	if err := tx.Commit(); err != nil {
		return "", "", fmt.Errorf("store: label: %w", err)
	}
	return stored, before, nil
}

// labelTargetLive checks that the target of a kind has a live row.
func (s *Store) labelTargetLive(ctx context.Context, tx *sql.Tx, kind LabelKind, targetID int64) error {
	t, ok := labelTables[kind]
	if !ok {
		return fmt.Errorf("store: label: no kind %q", kind)
	}
	var one int
	err := tx.QueryRowContext(ctx, `SELECT 1 FROM `+t.target+` WHERE id = ? AND deleted_at IS NULL`, targetID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNoLabelTarget
	}
	if err != nil {
		return fmt.Errorf("store: label: %w", err)
	}
	return nil
}

// upsertLabel writes a label that is checked already, and returns the
// text it had.
func (s *Store) upsertLabel(ctx context.Context, tx *sql.Tx, kind LabelKind, targetID int64, lang, label string, by int64) (before string, err error) {
	t := labelTables[kind]
	var id int64
	err = tx.QueryRowContext(ctx, `SELECT id, label FROM `+t.labels+` WHERE target_id = ? AND language = ? AND deleted_at IS NULL`, targetID, lang).Scan(&id, &before)
	now := s.nowText()
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if _, err := tx.ExecContext(ctx, `INSERT INTO `+t.labels+` (uuid, target_id, language, label, created_at, updated_at, updated_by, origin)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, newUUID(), targetID, lang, label, now, now, nullID(by), s.nodeID); err != nil {
			return "", fmt.Errorf("store: label: %w", err)
		}
		return "", nil
	case err != nil:
		return "", fmt.Errorf("store: label: %w", err)
	case before == label:
		return before, nil
	}
	if _, err := tx.ExecContext(ctx, `UPDATE `+t.labels+` SET label = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`,
		label, now, nullID(by), s.nodeID, id); err != nil {
		return "", fmt.Errorf("store: label: %w", err)
	}
	return before, nil
}

// DeleteLabel removes the label of a target in a language, a tombstone;
// it returns the text it had, and "" where there was none, which is no
// error. A target with no live row is ErrNoLabelTarget.
func (s *Store) DeleteLabel(ctx context.Context, kind LabelKind, targetID int64, lang string, by int64) (before string, err error) {
	if err := s.writable(); err != nil {
		return "", err
	}
	if !ValidLabelLanguage(lang) {
		return "", ErrBadLabelLanguage
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("store: label: %w", err)
	}
	defer tx.Rollback()
	if err := s.labelTargetLive(ctx, tx, kind, targetID); err != nil {
		return "", err
	}
	t := labelTables[kind]
	var id int64
	err = tx.QueryRowContext(ctx, `SELECT id, label FROM `+t.labels+` WHERE target_id = ? AND language = ? AND deleted_at IS NULL`, targetID, lang).Scan(&id, &before)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("store: label: %w", err)
	}
	now := s.nowText()
	if _, err := tx.ExecContext(ctx, `UPDATE `+t.labels+` SET deleted_at = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`,
		now, now, nullID(by), s.nodeID, id); err != nil {
		return "", fmt.Errorf("store: label: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("store: label: %w", err)
	}
	return before, nil
}

// copyDeviceLabels copies the labels of the device life from onto the life
// to, in tx (D13-A, AP Apartments v1.4, Block 5): a language that to has
// already keeps its text unless overwrite is set, as a replacement sets it
// (D24.3). With whole set, the life to takes the whole set: its own labels
// are removed first, in tx, as a replacement does. It returns the languages copied.
func (s *Store) copyDeviceLabels(ctx context.Context, tx *sql.Tx, from, to int64, overwrite, whole bool) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT language, label FROM device_labels WHERE target_id = ? AND deleted_at IS NULL ORDER BY language`, from)
	if err != nil {
		return nil, fmt.Errorf("store: labels: %w", err)
	}
	type pair struct{ lang, label string }
	var list []pair
	for rows.Next() {
		var p pair
		if err := rows.Scan(&p.lang, &p.label); err != nil {
			rows.Close()
			return nil, fmt.Errorf("store: labels: %w", err)
		}
		list = append(list, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: labels: %w", err)
	}
	var done []string
	if whole {
		if _, err := tx.ExecContext(ctx, `UPDATE device_labels SET deleted_at = ?, updated_at = ?, updated_by = NULL, origin = ?, version = version + 1
			WHERE target_id = ? AND deleted_at IS NULL`, s.nowText(), s.nowText(), s.nodeID, to); err != nil {
			return nil, fmt.Errorf("store: labels: %w", err)
		}
	}
	for _, p := range list {
		if !overwrite {
			var one int
			err := tx.QueryRowContext(ctx, `SELECT 1 FROM device_labels WHERE target_id = ? AND language = ? AND deleted_at IS NULL`, to, p.lang).Scan(&one)
			if err == nil {
				continue
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return nil, fmt.Errorf("store: labels: %w", err)
			}
		}
		if _, err := s.upsertLabel(ctx, tx, LabelDevice, to, p.lang, p.label, 0); err != nil {
			return nil, err
		}
		done = append(done, p.lang)
	}
	return done, nil
}
