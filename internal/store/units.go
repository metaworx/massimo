// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The units an integration provides (AP HeatSource v1.3, Block 1;
// docs/store.md section 5, migration 0306): a source puts a description
// and patches a state, both checked by internal/units. A unit of a removed
// integration stays in the table, and no read here returns it (D6-C). A unit
// reads as available only while its integration is active (H1), whatever its
// row says: a restore can bring back a row that says so.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"time"

	"go.metaworx.ch/massimo/internal/units"
)

// ErrNoUnit is a unit the store does not show.
var ErrNoUnit = errors.New("store: no such unit")

// ErrTooManyUnits is a put of a new source key by an integration that has
// units.MaxUnits units.
var ErrTooManyUnits = errors.New("store: the integration has the most units")

// errUnitText is a row of units whose description or state is no JSON of it.
var errUnitText = errors.New("store: a unit's stored text does not read")

// Unit is one row of units.
type Unit struct {
	ID            int64
	UUID          string
	IntegrationID int64
	SourceKey     string
	Kind          string
	Description   units.Description
	State         map[string]any // field key to value, as encoding/json reads it
	Available     bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Version       int64
}

// unitColumns are the columns scanUnit reads, of units n and their
// integrations g.
const unitColumns = `n.id, n.uuid, n.integration_id, n.source_key, n.kind, n.description, n.state, (n.available AND g.state = '` + IntegrationActive + `'), n.created_at, n.updated_at, n.version`

// unitsShown selects the units a read returns: not removed, and their
// integration not removed either (D6-C).
const unitsShown = `SELECT ` + unitColumns + ` FROM units n JOIN integrations g ON g.id = n.integration_id AND g.deleted_at IS NULL
	WHERE n.deleted_at IS NULL`

func scanUnit(row scanner) (Unit, error) {
	var u Unit
	var description, state string
	var created, updated sql.NullString
	if err := row.Scan(&u.ID, &u.UUID, &u.IntegrationID, &u.SourceKey, &u.Kind, &description, &state, &u.Available, &created, &updated, &u.Version); err != nil {
		return Unit{}, err
	}
	// Not units.Parse: what is stored was checked when it was put.
	if err := json.Unmarshal([]byte(description), &u.Description); err != nil {
		return u, fmt.Errorf("%w: unit %s: description: %w", errUnitText, u.UUID, err)
	}
	if err := json.Unmarshal([]byte(state), &u.State); err != nil {
		return u, fmt.Errorf("%w: unit %s: state: %w", errUnitText, u.UUID, err)
	}
	u.CreatedAt, u.UpdatedAt = parseTime(created), parseTime(updated)
	return u, nil
}

// PutUnit keeps the description a source sends for its unit sourceKey,
// checked by units.Parse against LabelLanguages: a new row, or the change
// of the one the integration has under that key and that is not removed. A
// new unit is available with an empty state; a change keeps availability and
// the values that still fit the new description. The same description again
// changes nothing. A row whose stored text does not read is logged and takes
// the description with an empty state. A source key or a description refused is
// units.ErrInvalid; an integration that is not active ErrNoIntegration.
func (s *Store) PutUnit(ctx context.Context, integrationID int64, sourceKey string, description []byte, by int64) (Unit, error) {
	if err := s.writable(); err != nil {
		return Unit{}, err
	}
	if !units.ValidKey(sourceKey) {
		return Unit{}, fmt.Errorf("%w: source key %q", units.ErrInvalid, units.Cut(sourceKey, units.MaxEcho))
	}
	d, err := units.Parse(description, LabelLanguages)
	if err != nil {
		return Unit{}, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	text, err := json.Marshal(d)
	if err != nil {
		return Unit{}, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Unit{}, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	defer tx.Rollback()
	if err := integrationActive(ctx, tx, integrationID); err != nil {
		return Unit{}, err
	}
	now := s.nowText()
	have, err := unitByKey(ctx, tx, integrationID, sourceKey)
	switch {
	case errors.Is(err, ErrNoUnit):
		// Counted in the insert's own transaction, which holds the store's
		// write lock: two puts at once cannot both take the last place.
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM units WHERE integration_id = ? AND deleted_at IS NULL`, integrationID).Scan(&n); err != nil {
			return Unit{}, fmt.Errorf("store: unit %s: %w", sourceKey, err)
		}
		if n >= units.MaxUnits {
			return Unit{}, fmt.Errorf("%w: %d", ErrTooManyUnits, n)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO units (uuid, integration_id, source_key, kind, description, created_at, updated_at, updated_by, origin)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, newUUID(), integrationID, sourceKey, d.Kind, string(text), now, now, nullID(by), s.nodeID); err != nil {
			return Unit{}, fmt.Errorf("store: unit %s: %w", sourceKey, err)
		}
	case errors.Is(err, errUnitText):
		s.log.Error("store: unit's stored text replaced by a put", "unit", have.UUID, "error", err)
		if _, err := tx.ExecContext(ctx, `UPDATE units SET kind = ?, description = ?, state = '{}', updated_at = ?, updated_by = ?, origin = ?,
			version = version + 1 WHERE id = ?`, d.Kind, string(text), now, nullID(by), s.nodeID, have.ID); err != nil {
			return Unit{}, fmt.Errorf("store: unit %s: %w", sourceKey, err)
		}
	case err != nil:
		return Unit{}, err
	default:
		was, err := json.Marshal(have.Description)
		if err != nil {
			return Unit{}, fmt.Errorf("store: unit %s: %w", sourceKey, err)
		}
		if string(was) == string(text) {
			return have, nil
		}
		maps.DeleteFunc(have.State, func(key string, x any) bool { return d.CheckValues(map[string]any{key: x}) != nil })
		state, err := json.Marshal(have.State)
		if err != nil {
			return Unit{}, fmt.Errorf("store: unit %s: %w", sourceKey, err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE units SET kind = ?, description = ?, state = ?, updated_at = ?, updated_by = ?, origin = ?,
			version = version + 1 WHERE id = ?`, d.Kind, string(text), string(state), now, nullID(by), s.nodeID, have.ID); err != nil {
			return Unit{}, fmt.Errorf("store: unit %s: %w", sourceKey, err)
		}
	}
	out, err := unitByKey(ctx, tx, integrationID, sourceKey)
	if err != nil {
		return Unit{}, err
	}
	if err := tx.Commit(); err != nil {
		return Unit{}, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	return out, nil
}

// PatchUnitState writes the changed values of a unit's state and, where
// available is not nil, its availability. A value that names no field of the
// description, or that its field does not allow, is units.ErrInvalid and
// nothing is written. A unit the integration does not have is ErrNoUnit, an
// integration that is not active ErrNoIntegration. A patch that changes
// nothing writes nothing.
func (s *Store) PatchUnitState(ctx context.Context, integrationID int64, sourceKey string, values map[string]any, available *bool, by int64) (Unit, error) {
	if err := s.writable(); err != nil {
		return Unit{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Unit{}, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	defer tx.Rollback()
	if err := integrationActive(ctx, tx, integrationID); err != nil {
		return Unit{}, err
	}
	u, err := unitByKey(ctx, tx, integrationID, sourceKey)
	if err != nil {
		return Unit{}, err
	}
	if err := u.Description.CheckValues(values); err != nil {
		return Unit{}, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	changed := false
	if u.State == nil {
		u.State = map[string]any{}
	}
	for key, x := range values {
		// the values are scalars, which CheckValues saw
		if was, ok := u.State[key]; !ok || was != x {
			u.State[key], changed = x, true
		}
	}
	if available != nil && *available != u.Available {
		u.Available, changed = *available, true
	}
	if !changed {
		return u, nil
	}
	state, err := json.Marshal(u.State)
	if err != nil {
		return Unit{}, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE units SET state = ?, available = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`,
		string(state), u.Available, s.nowText(), nullID(by), s.nodeID, u.ID); err != nil {
		return Unit{}, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	out, err := unitByKey(ctx, tx, integrationID, sourceKey)
	if err != nil {
		return Unit{}, err
	}
	if err := tx.Commit(); err != nil {
		return Unit{}, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	return out, nil
}

// DeleteUnit removes the unit an integration has under sourceKey, ErrNoUnit
// for none, and returns its uuid. The row of units goes, and no other: the
// command and log rows that named it stay, their unit_id NULL (ON DELETE
// SET NULL), a log row still waiting to be written among them (clearGone).
func (s *Store) DeleteUnit(ctx context.Context, integrationID int64, sourceKey string) (string, error) {
	if err := s.writable(); err != nil {
		return "", err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	defer tx.Rollback()
	if err := integrationActive(ctx, tx, integrationID); err != nil {
		return "", err
	}
	var uuid string
	err = tx.QueryRowContext(ctx, `DELETE FROM units WHERE integration_id = ? AND source_key = ? AND deleted_at IS NULL RETURNING uuid`,
		integrationID, sourceKey).Scan(&uuid)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return "", ErrNoUnit
	case err != nil:
		return "", fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	return uuid, nil
}

// integrationActive checks that the integration may write its units.
func integrationActive(ctx context.Context, q queryer, id int64) error {
	var one int
	err := q.QueryRowContext(ctx, `SELECT 1 FROM integrations WHERE id = ? AND state = ? AND deleted_at IS NULL`, id, IntegrationActive).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%w: %d is not active", ErrNoIntegration, id)
	}
	if err != nil {
		return fmt.Errorf("store: integration %d: %w", id, err)
	}
	return nil
}

// unitByKey is the unit of an integration's source key, ErrNoUnit for none.
// With errUnitText it returns what of the row did read, its id among it.
func unitByKey(ctx context.Context, q queryer, integrationID int64, sourceKey string) (Unit, error) {
	u, err := scanUnit(q.QueryRowContext(ctx, unitsShown+` AND n.integration_id = ? AND n.source_key = ?`, integrationID, sourceKey))
	if errors.Is(err, sql.ErrNoRows) {
		return Unit{}, ErrNoUnit
	}
	if err != nil {
		return u, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	return u, nil
}

// Units lists the units, the oldest first. A row whose stored text does not
// read is logged and left out, so that it does not hide the others. It
// decides nothing about who may see them.
func (s *Store) Units(ctx context.Context) ([]Unit, error) {
	rows, err := s.db.QueryContext(ctx, unitsShown+` ORDER BY n.id`)
	if err != nil {
		return nil, fmt.Errorf("store: units: %w", err)
	}
	defer rows.Close()
	out := []Unit{}
	for rows.Next() {
		u, err := scanUnit(rows)
		if errors.Is(err, errUnitText) {
			s.log.Error("store: unit left out of the list", "unit", u.UUID, "error", err)
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("store: units: %w", err)
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: units: %w", err)
	}
	return out, nil
}

// UnitByUUID returns a unit, false where Units would not list it.
func (s *Store) UnitByUUID(ctx context.Context, uuid string) (Unit, bool, error) {
	u, err := scanUnit(s.db.QueryRowContext(ctx, unitsShown+` AND n.uuid = ?`, uuid))
	if errors.Is(err, sql.ErrNoRows) {
		return Unit{}, false, nil
	}
	if err != nil {
		return Unit{}, false, fmt.Errorf("store: unit: %w", err)
	}
	return u, true, nil
}

// UnitRequest is what a unit command asks: a field and its value, or an
// action and its parameters.
type UnitRequest struct {
	Item   string         `json:"item"`
	Value  any            `json:"value,omitempty"`
	Params map[string]any `json:"params,omitempty"`
}

// SetCommandUnit makes a command row, a parent the audit wrote, a unit's:
// its unit, the target unit:<uuid>, and in its request, beside what it
// holds, what r says. SetCommandState ends it as any command. A row that is
// none, or a step, is ErrNoCommand; a unit that Units would not list is
// ErrNoUnit.
func (s *Store) SetCommandUnit(ctx context.Context, id, unitID int64, r UnitRequest) error {
	if err := s.writable(); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: command %d: %w", id, err)
	}
	defer tx.Rollback()
	var request string
	switch err := tx.QueryRowContext(ctx, `SELECT request FROM commands WHERE id = ? AND parent_id IS NULL`, id).Scan(&request); {
	case errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("%w: %d", ErrNoCommand, id)
	case err != nil:
		return fmt.Errorf("store: command %d: %w", id, err)
	}
	u, err := scanUnit(tx.QueryRowContext(ctx, unitsShown+` AND n.id = ?`, unitID))
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return fmt.Errorf("%w: %d", ErrNoUnit, unitID)
	case err != nil:
		return fmt.Errorf("store: command %d: unit %d: %w", id, unitID, err)
	}
	all := map[string]any{}
	if err := json.Unmarshal([]byte(request), &all); err != nil {
		return fmt.Errorf("store: command %d: request: %w", id, err)
	}
	add, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("store: command %d: request: %w", id, err)
	}
	if err := json.Unmarshal(add, &all); err != nil {
		return fmt.Errorf("store: command %d: request: %w", id, err)
	}
	text, err := json.Marshal(all)
	if err != nil {
		return fmt.Errorf("store: command %d: request: %w", id, err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE commands SET unit_id = ?, target = ?, request = ?, updated_at = ?, version = version + 1 WHERE id = ?`,
		unitID, "unit:"+u.UUID, string(text), s.nowText(), id); err != nil {
		return fmt.Errorf("store: command %d: %w", id, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: command %d: %w", id, err)
	}
	return nil
}
