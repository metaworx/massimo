// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The units an integration provides (AP HeatSource v1.3, Block 1;
// docs/store.md section 5, migration 0500): a source puts a description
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
	Deleted       bool // by its source; only HistoryUnit returns such a unit
}

// unitColumns are the columns scanUnit reads, of units n and their
// integrations g.
const unitColumns = `n.id, n.uuid, n.integration_id, n.source_key, n.kind, n.description, n.state, (n.available AND g.state = '` + IntegrationActive + `'), n.created_at, n.updated_at, n.version, n.deleted_at IS NOT NULL`

// unitRefColumns are the columns HistoryUnits reads.
const unitRefColumns = `n.id, n.uuid, n.integration_id, n.source_key, n.kind, n.deleted_at IS NOT NULL`

// unitsKept selects every unit kept of an integration that is not removed,
// the deleted ones among them: for history alone (HistoryUnit).
const unitsKept = `SELECT ` + unitColumns + ` FROM units n JOIN integrations g ON g.id = n.integration_id AND g.deleted_at IS NULL`

// overflowUnits removes, of each integration's deleted units that no
// command and no open warning or error names, all but the newest deleted
// (D33-A); the argument is how many stay. What is left to name those it
// removes is the log's other lines, whose unit_id the delete clears.
var overflowUnits = `DELETE FROM units WHERE id IN (SELECT id FROM (
	SELECT u.id, row_number() OVER (PARTITION BY u.integration_id ORDER BY u.deleted_at DESC, u.id DESC) AS n FROM units u
	WHERE u.deleted_at IS NOT NULL
		AND NOT EXISTS (SELECT 1 FROM commands c WHERE c.unit_id = u.id)
		AND NOT EXISTS (SELECT 1 FROM log WHERE log.unit_id = u.id AND ` + openTerm + `))
	WHERE n > ?)`

// pruneUnitRows removes the deleted units that nothing names and those
// beyond the bound (unnamedUnits, overflowUnits), and returns how many.
func pruneUnitRows(ctx context.Context, q execer) (int, error) {
	total := 0
	for _, del := range []struct {
		query string
		args  []any
	}{{unnamedUnits, nil}, {overflowUnits, []any{units.MaxDeletedUnits}}} {
		res, err := q.ExecContext(ctx, del.query, del.args...)
		if err != nil {
			return total, err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return total, err
		}
		total += int(n)
	}
	return total, nil
}

// unnamedUnits removes the deleted units that no command and no log row
// names any more.
const unnamedUnits = `DELETE FROM units WHERE deleted_at IS NOT NULL
	AND NOT EXISTS (SELECT 1 FROM commands c WHERE c.unit_id = units.id)
	AND NOT EXISTS (SELECT 1 FROM log l WHERE l.unit_id = units.id)`

// unitsShown selects the units a read returns: not removed, and their
// integration not removed either (D6-C).
const unitsShown = `SELECT ` + unitColumns + ` FROM units n JOIN integrations g ON g.id = n.integration_id AND g.deleted_at IS NULL
	WHERE n.deleted_at IS NULL`

func scanUnit(row scanner) (Unit, error) {
	var u Unit
	var description, state string
	var created, updated sql.NullString
	if err := row.Scan(&u.ID, &u.UUID, &u.IntegrationID, &u.SourceKey, &u.Kind, &description, &state, &u.Available, &created, &updated, &u.Version, &u.Deleted); err != nil {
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
// changed reports whether the put wrote anything, a new unit among them.
func (s *Store) PutUnit(ctx context.Context, integrationID int64, sourceKey string, description []byte, by int64) (out Unit, changed bool, err error) {
	if err := s.writable(); err != nil {
		return Unit{}, false, err
	}
	if !units.ValidKey(sourceKey) {
		return Unit{}, false, fmt.Errorf("%w: source key %q", units.ErrInvalid, units.Cut(sourceKey, units.MaxEcho))
	}
	d, err := units.Parse(description, LabelLanguages)
	if err != nil {
		return Unit{}, false, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	text, err := json.Marshal(d)
	if err != nil {
		return Unit{}, false, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Unit{}, false, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	defer tx.Rollback()
	if err := integrationActive(ctx, tx, integrationID); err != nil {
		return Unit{}, false, err
	}
	now := s.nowText()
	have, err := unitByKey(ctx, tx, integrationID, sourceKey)
	switch {
	case errors.Is(err, ErrNoUnit):
		// Counted in the insert's own transaction, which holds the store's
		// write lock: two puts at once cannot both take the last place.
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT count(*) FROM units WHERE integration_id = ? AND deleted_at IS NULL`, integrationID).Scan(&n); err != nil {
			return Unit{}, false, fmt.Errorf("store: unit %s: %w", sourceKey, err)
		}
		if n >= units.MaxUnits {
			return Unit{}, false, fmt.Errorf("%w: %d", ErrTooManyUnits, n)
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO units (uuid, integration_id, source_key, kind, description, created_at, updated_at, updated_by, origin)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, newUUID(), integrationID, sourceKey, d.Kind, string(text), now, now, nullID(by), s.nodeID); err != nil {
			return Unit{}, false, fmt.Errorf("store: unit %s: %w", sourceKey, err)
		}
	case errors.Is(err, errUnitText):
		s.log.Error("store: unit's stored text replaced by a put", "unit", have.UUID, "error", err)
		if _, err := tx.ExecContext(ctx, `UPDATE units SET kind = ?, description = ?, state = '{}', updated_at = ?, updated_by = ?, origin = ?,
			version = version + 1 WHERE id = ?`, d.Kind, string(text), now, nullID(by), s.nodeID, have.ID); err != nil {
			return Unit{}, false, fmt.Errorf("store: unit %s: %w", sourceKey, err)
		}
	case err != nil:
		return Unit{}, false, err
	default:
		was, err := json.Marshal(have.Description)
		if err != nil {
			return Unit{}, false, fmt.Errorf("store: unit %s: %w", sourceKey, err)
		}
		if string(was) == string(text) {
			return have, false, nil
		}
		maps.DeleteFunc(have.State, func(key string, x any) bool { return d.CheckValues(map[string]any{key: x}) != nil })
		state, err := json.Marshal(have.State)
		if err != nil {
			return Unit{}, false, fmt.Errorf("store: unit %s: %w", sourceKey, err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE units SET kind = ?, description = ?, state = ?, updated_at = ?, updated_by = ?, origin = ?,
			version = version + 1 WHERE id = ?`, d.Kind, string(text), string(state), now, nullID(by), s.nodeID, have.ID); err != nil {
			return Unit{}, false, fmt.Errorf("store: unit %s: %w", sourceKey, err)
		}
	}
	out, err = unitByKey(ctx, tx, integrationID, sourceKey)
	if err != nil {
		return Unit{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return Unit{}, false, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	return out, true, nil
}

// ModeChange is a patch's change of the unit's operating mode, the value of
// the field with units.RoleMode.
type ModeChange struct {
	Key  string // the field's
	From any    // nil where the state held none
	To   any
}

// PatchUnitState writes the changed values of a unit's state and, where
// available is not nil, its availability. A nil value of a field takes the
// stored one back (HeatSource.D39-A), so that the state holds none, as a new
// unit's. A value that names no field of the description, a nil one too, or
// that its field does not allow, is units.ErrInvalid and nothing is
// written. A unit the integration does not have is ErrNoUnit, an
// integration that is not active ErrNoIntegration. A patch that changes
// nothing writes nothing. mode is not nil where this patch changed the
// value of the unit's operating mode, the previous one read in the patch's
// own transaction.
func (s *Store) PatchUnitState(ctx context.Context, integrationID int64, sourceKey string, values map[string]any, available *bool, by int64) (out Unit, mode *ModeChange, err error) {
	if err := s.writable(); err != nil {
		return Unit{}, nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Unit{}, nil, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	defer tx.Rollback()
	if err := integrationActive(ctx, tx, integrationID); err != nil {
		return Unit{}, nil, err
	}
	u, err := unitByKey(ctx, tx, integrationID, sourceKey)
	if err != nil {
		return Unit{}, nil, err
	}
	// a nil of a field is no value to check; any other key is
	given := maps.Clone(values)
	maps.DeleteFunc(given, func(key string, x any) bool {
		_, ok := u.Description.Field(key)
		return ok && x == nil
	})
	if err := u.Description.CheckValues(given); err != nil {
		return Unit{}, nil, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	changed := false
	if u.State == nil {
		u.State = map[string]any{}
	}
	for key, x := range values {
		// the values are scalars or nil, which CheckValues and the filter
		// before it saw
		was, ok := u.State[key]
		switch {
		case x == nil && !ok, x != nil && ok && was == x:
			continue
		case x == nil:
			delete(u.State, key)
		default:
			u.State[key] = x
		}
		changed = true
		if f, _ := u.Description.Field(key); f.Role == units.RoleMode {
			mode = &ModeChange{Key: key, From: was, To: x}
		}
	}
	if available != nil && *available != u.Available {
		u.Available, changed = *available, true
	}
	if !changed {
		return u, nil, nil
	}
	state, err := json.Marshal(u.State)
	if err != nil {
		return Unit{}, nil, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE units SET state = ?, available = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`,
		string(state), u.Available, s.nowText(), nullID(by), s.nodeID, u.ID); err != nil {
		return Unit{}, nil, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	out, err = unitByKey(ctx, tx, integrationID, sourceKey)
	if err != nil {
		return Unit{}, nil, err
	}
	if err := tx.Commit(); err != nil {
		return Unit{}, nil, fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	return out, mode, nil
}

// DeleteUnit marks the unit an integration has under sourceKey deleted,
// ErrNoUnit for none, and returns its uuid. No read but HistoryUnit returns
// it then, and the same key put again is a new unit. The row is kept, its
// description with its labels, its state emptied and unavailable
// (HeatSource.D22-D): the command and log rows that name it go on naming it,
// so that who sees them is still decided by its source and they still have
// its name. The row is removed once no row names it (PruneUnits), at once
// where none does, and where more than units.MaxDeletedUnits of the
// integration are kept for log lines alone, the oldest (D33-A).
//
// line, where not nil, gives the delete's line of the log, written in the
// same transaction with the unit's id as its UnitID, so that it names the
// unit and keeps a row nothing else named; its Ref, where set, gets the
// line's id. line is given the unit as it is deleted, its state emptied,
// and must not call the Store, whose one connection the transaction holds.
// An error of it undoes the delete. The line is not handed to the events'
// writer and settles nothing.
func (s *Store) DeleteUnit(ctx context.Context, integrationID int64, sourceKey string, by int64, line func(Unit) (Event, error)) (string, error) {
	if err := s.writable(); err != nil {
		return "", err
	}
	// a log row still waiting that names the unit is written first, so that
	// it counts; one queued after this and finding the unit gone is kept
	// without it (clearGone)
	if err := s.FlushEvents(ctx); err != nil {
		s.log.Warn("store: events not written before a unit's delete", "error", err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	defer tx.Rollback()
	if err := integrationActive(ctx, tx, integrationID); err != nil {
		return "", err
	}
	now := s.nowText()
	var uuid string
	err = tx.QueryRowContext(ctx, `UPDATE units SET deleted_at = ?, available = 0, state = '{}', updated_at = ?, updated_by = ?, origin = ?,
		version = version + 1 WHERE integration_id = ? AND source_key = ? AND deleted_at IS NULL RETURNING uuid`,
		now, now, nullID(by), s.nodeID, integrationID, sourceKey).Scan(&uuid)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return "", ErrNoUnit
	case err != nil:
		return "", fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	var ref *LogRef
	var lineID int64
	if line != nil {
		u, err := scanUnit(tx.QueryRowContext(ctx, unitsKept+` WHERE n.uuid = ?`, uuid))
		if errors.Is(err, errUnitText) {
			u.Description, u.State = units.Description{}, nil
		} else if err != nil {
			return "", fmt.Errorf("store: unit %s: %w", sourceKey, err)
		}
		e, err := line(u)
		if err != nil {
			return "", fmt.Errorf("store: unit %s: its line: %w", sourceKey, err)
		}
		// an event of no kind is none: the delete writes no line
		if e.Kind != "" {
			ref, e.Ref, e.UnitID = e.Ref, &LogRef{}, u.ID
			if err := s.writeEvent(ctx, tx, e); err != nil {
				return "", fmt.Errorf("store: unit %s: %w", sourceKey, err)
			}
			lineID = e.Ref.ID()
		}
	}
	if _, err := pruneUnitRows(ctx, tx); err != nil {
		return "", fmt.Errorf("store: units: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("store: unit %s: %w", sourceKey, err)
	}
	if ref != nil {
		ref.Set(lineID)
	}
	return uuid, nil
}

// HistoryUnit returns a unit by its row's id, as a command or log row names
// it, a deleted one among them: for history alone, to decide who sees such a
// row and to name its unit. No route that reads units uses it. A unit of a
// removed integration is none (D6-C).
//
// A row whose description or state does not read is no error, so that one
// bad row does not fail a page of history: it is returned as found, with its
// id, uuid, integration and source key, by which it is still judged, and
// with an empty Description and no State, so that the raw keys are all a
// caller has to name it.
func (s *Store) HistoryUnit(ctx context.Context, id int64) (Unit, bool, error) {
	u, err := scanUnit(s.db.QueryRowContext(ctx, unitsKept+` WHERE n.id = ?`, id))
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return Unit{}, false, nil
	case errors.Is(err, errUnitText):
		s.log.Error("store: unit's stored text does not read, returned without it", "unit", u.UUID, "error", err)
		u.Description, u.State = units.Description{}, nil
	case err != nil:
		return Unit{}, false, fmt.Errorf("store: unit %d: %w", id, err)
	}
	return u, true, nil
}

// HistoryUnits are the units kept of the integration, of every one for 0,
// the deleted ones among them, the oldest first, as HistoryUnit returns
// them but with neither Description nor State: what decides who sees a
// unit's history lines (EventQuery.Units). A unit of a removed
// integration is none (D6-C).
func (s *Store) HistoryUnits(ctx context.Context, integrationID int64) ([]Unit, error) {
	// No description and no state is read: up to 64 KiB a unit, which a
	// page of the log would parse for nothing.
	rows, err := s.db.QueryContext(ctx, `SELECT `+unitRefColumns+` FROM units n JOIN integrations g ON g.id = n.integration_id AND g.deleted_at IS NULL
		WHERE ?1 = 0 OR n.integration_id = ?1 ORDER BY n.id`, integrationID)
	if err != nil {
		return nil, fmt.Errorf("store: units: %w", err)
	}
	defer rows.Close()
	out := []Unit{}
	for rows.Next() {
		var u Unit
		if err := rows.Scan(&u.ID, &u.UUID, &u.IntegrationID, &u.SourceKey, &u.Kind, &u.Deleted); err != nil {
			return nil, fmt.Errorf("store: units: %w", err)
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: units: %w", err)
	}
	return out, nil
}

// PruneUnits removes the deleted units that no command and no log row names,
// and those beyond units.MaxDeletedUnits (D33-A), and returns how many. A delete does it, and each prune of the log and of
// the commands, which are what take the names away.
func (s *Store) PruneUnits(ctx context.Context) (int, error) {
	if err := s.writable(); err != nil {
		return 0, err
	}
	n, err := pruneUnitRows(ctx, s.db)
	if err != nil {
		return n, fmt.Errorf("store: prune units: %w", err)
	}
	return n, nil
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
