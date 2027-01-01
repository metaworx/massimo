// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The heating units of an apartment (AP HeatSource v1.3, Block 9;
// docs/store.md section 5, migration 0503). A unit is held by uuid, as a
// room is, since units are in a restore scope of their own: the store
// checks it on write, and one that no read shows any more, deleted or of a
// removed integration, is shown as lost where the apartment's units are
// read. A unit may be in several apartments. Who may put one there is the
// server's rule.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrApartmentUnitMissing is a unit the apartment does not hold.
var ErrApartmentUnitMissing = errors.New("store: the apartment holds no such unit")

// ApartmentUnit is one row of apartment_units: a unit held by an
// apartment. Lost says that no unit that is shown has the uuid now.
type ApartmentUnit struct {
	ID        string // the row's uuid
	UnitUUID  string
	Lost      bool
	CreatedAt time.Time
	CreatedBy int64 // 0: the command line, or a user gone since
}

// unitHeld joins apartment_units au to the unit it holds where a read
// shows that unit (unitsShown): g.id is NULL where the unit is lost.
const unitHeld = ` LEFT JOIN units n ON n.uuid = au.unit_uuid AND n.deleted_at IS NULL
	LEFT JOIN integrations g ON g.id = n.integration_id AND g.deleted_at IS NULL `

// AddApartmentUnit puts a unit, by its uuid, into an apartment: a unit that
// is in it is a no-op. changed reports whether it was put there by this call.
// A unit that Units would not list is ErrNoUnit.
func (s *Store) AddApartmentUnit(ctx context.Context, ref, unitUUID string, by int64) (apartment Apartment, changed bool, err error) {
	apartment, err = s.changeApartmentUnit(ctx, ref, unitUUID, func(tx *sql.Tx, a Apartment, uuid string) error {
		var one int
		err := tx.QueryRowContext(ctx, `SELECT 1 FROM units n JOIN integrations g ON g.id = n.integration_id AND g.deleted_at IS NULL
			WHERE n.uuid = ? AND n.deleted_at IS NULL`, uuid).Scan(&one)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("%w: %s", ErrNoUnit, uuid)
		}
		if err != nil {
			return fmt.Errorf("store: apartment %s: %w", ref, err)
		}
		now := s.nowText()
		res, err := tx.ExecContext(ctx, `INSERT INTO apartment_units (uuid, apartment_id, unit_uuid, created_at, created_by, updated_at, updated_by, origin)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT (apartment_id, unit_uuid) WHERE deleted_at IS NULL DO NOTHING`,
			newUUID(), a.ID, uuid, now, nullID(by), now, nullID(by), s.nodeID)
		if err != nil {
			return fmt.Errorf("store: apartment %s: %w", ref, err)
		}
		n, _ := res.RowsAffected()
		changed = n > 0
		return nil
	})
	return apartment, changed && err == nil, err
}

// RemoveApartmentUnit takes a unit, by its uuid, out of an apartment, a lost
// one too; a unit the apartment does not hold is ErrApartmentUnitMissing.
func (s *Store) RemoveApartmentUnit(ctx context.Context, ref, unitUUID string, by int64) (Apartment, error) {
	return s.changeApartmentUnit(ctx, ref, unitUUID, func(tx *sql.Tx, a Apartment, uuid string) error {
		now := s.nowText()
		res, err := tx.ExecContext(ctx, `UPDATE apartment_units SET deleted_at = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1
			WHERE apartment_id = ? AND unit_uuid = ? AND deleted_at IS NULL`, now, now, nullID(by), s.nodeID, a.ID, uuid)
		if err != nil {
			return fmt.Errorf("store: apartment %s: %w", ref, err)
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return fmt.Errorf("%w: %s", ErrApartmentUnitMissing, uuid)
		}
		return nil
	})
}

// changeApartmentUnit runs change on the live apartment ref and the unit's
// uuid in one transaction, and returns the apartment.
func (s *Store) changeApartmentUnit(ctx context.Context, ref, unitUUID string, change func(*sql.Tx, Apartment, string) error) (Apartment, error) {
	if err := s.writable(); err != nil {
		return Apartment{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Apartment{}, fmt.Errorf("store: apartment %s: %w", ref, err)
	}
	defer tx.Rollback()
	a, ok, err := s.apartment(ctx, tx, ref)
	if err != nil {
		return Apartment{}, err
	}
	if !ok {
		return Apartment{}, fmt.Errorf("%w: %s", ErrNoApartment, ref)
	}
	if err := change(tx, a, strings.ToLower(strings.TrimSpace(unitUUID))); err != nil {
		return Apartment{}, err
	}
	if err := tx.Commit(); err != nil {
		return Apartment{}, fmt.Errorf("store: apartment %s: %w", ref, err)
	}
	out, _, err := s.Apartment(ctx, a.UUID)
	return out, err
}

// ApartmentUnits lists the units of the apartment ref, a key or a uuid, in
// the order they were put there, the lost ones among them.
func (s *Store) ApartmentUnits(ctx context.Context, ref string) ([]ApartmentUnit, error) {
	a, ok, err := s.apartment(ctx, s.db, ref)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNoApartment, ref)
	}
	rows, err := s.db.QueryContext(ctx, `SELECT au.uuid, au.unit_uuid, g.id IS NULL, au.created_at, coalesce(au.created_by, 0)
		FROM apartment_units au`+unitHeld+`WHERE au.apartment_id = ? AND au.deleted_at IS NULL ORDER BY au.id`, a.ID)
	if err != nil {
		return nil, fmt.Errorf("store: apartment units: %w", err)
	}
	defer rows.Close()
	out := []ApartmentUnit{}
	for rows.Next() {
		var u ApartmentUnit
		var created sql.NullString
		if err := rows.Scan(&u.ID, &u.UnitUUID, &u.Lost, &created, &u.CreatedBy); err != nil {
			return nil, fmt.Errorf("store: apartment units: %w", err)
		}
		u.CreatedAt = parseTime(created)
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: apartment units: %w", err)
	}
	return out, nil
}

// ApartmentsWithUnit lists the live apartments that hold the unit, by key,
// without their rooms and stays; a lost unit's too.
func (s *Store) ApartmentsWithUnit(ctx context.Context, unitUUID string) ([]Apartment, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+apartmentColumns+` FROM apartments WHERE deleted_at IS NULL
		AND id IN (SELECT apartment_id FROM apartment_units WHERE unit_uuid = ? AND deleted_at IS NULL) ORDER BY key`,
		strings.ToLower(strings.TrimSpace(unitUUID)))
	if err != nil {
		return nil, fmt.Errorf("store: apartments: %w", err)
	}
	out := []Apartment{}
	for rows.Next() {
		a, err := scanApartment(rows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("store: apartments: %w", err)
		}
		out = append(out, a)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, fmt.Errorf("store: apartments: %w", err)
	}
	for i := range out {
		if err := s.fill(ctx, s.db, &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}
