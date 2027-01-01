// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// unitApartments is the apartments' box with an integration and its units
// "boiler" and "pump", and a second apartment "villa" with room 2.
type unitApartments struct {
	apartmentBox
	integration  Integration
	boiler, pump Unit
}

func newUnitApartments(t *testing.T) unitApartments {
	t.Helper()
	ctx := context.Background()
	b := unitApartments{apartmentBox: newApartmentBox(t)}
	b.integration = integrationOnly(t, b.s)
	for key, u := range map[string]*Unit{"boiler": &b.boiler, "pump": &b.pump} {
		put, _, err := b.s.PutUnit(ctx, b.integration.ID, key, []byte(boilerDescription), b.integration.UserID)
		if err != nil {
			t.Fatal(err)
		}
		*u = put
	}
	if _, err := b.s.AddApartment(ctx, Apartment{Key: "villa", Name: "Villa"}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.AddApartmentRoom(ctx, "villa", b.rooms[1].UUID, 0); err != nil {
		t.Fatal(err)
	}
	return b
}

func (b unitApartments) put(t *testing.T, apt string, u Unit) {
	t.Helper()
	if _, _, err := b.s.AddApartmentUnit(context.Background(), apt, u.UUID, 0); err != nil {
		t.Fatalf("%s into %s: %v", u.SourceKey, apt, err)
	}
}

// held are the apartment's units as "boiler", "pump" or, for one that is
// lost, with "(lost)".
func (b unitApartments) held(t *testing.T, s *Store, apt string) string {
	t.Helper()
	list, err := s.ApartmentUnits(context.Background(), apt)
	if err != nil {
		t.Fatalf("units of %s: %v", apt, err)
	}
	var out []string
	for _, u := range list {
		name := map[string]string{b.boiler.UUID: "boiler", b.pump.UUID: "pump"}[u.UnitUUID]
		if u.Lost {
			name += "(lost)"
		}
		out = append(out, name)
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}

func (b unitApartments) holders(t *testing.T, u Unit) string {
	t.Helper()
	list, err := b.s.ApartmentsWithUnit(context.Background(), u.UUID)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, a := range list {
		out = append(out, a.Key)
	}
	return strings.Join(out, " ")
}

// A unit goes into an apartment once, only a unit and an apartment that are
// there, and comes out again as a tombstone.
func TestApartmentUnits(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newUnitApartments(t)
	b.put(t, "casa", b.boiler)
	first, err := b.s.ApartmentUnits(ctx, "casa")
	if err != nil || len(first) != 1 || first[0].ID == "" || first[0].CreatedAt.IsZero() || first[0].Lost {
		t.Fatalf("after the first put: %+v %v", first, err)
	}
	if _, changed, err := b.s.AddApartmentUnit(ctx, "CASA", " "+strings.ToUpper(b.boiler.UUID)+" ", 0); err != nil || changed {
		t.Fatalf("the second put: changed %v, %v", changed, err)
	}
	if again, err := b.s.ApartmentUnits(ctx, "casa"); err != nil || len(again) != 1 || again[0].ID != first[0].ID || rows(t, b.s, "apartment_units") != 1 {
		t.Errorf("the second put changed the row: %+v %v", again, err)
	}
	b.put(t, "villa", b.boiler)
	b.put(t, "casa", b.pump)
	if got := b.held(t, b.s, "casa"); got != "boiler pump" {
		t.Errorf("casa: %s", got)
	}
	if got := b.holders(t, b.boiler); got != "casa villa" {
		t.Errorf("who holds the boiler: %q", got)
	}

	if _, changed, err := b.s.AddApartmentUnit(ctx, "casa", newUUID(), 0); changed || !errors.Is(err, ErrNoUnit) {
		t.Errorf("an unknown unit: %v", err)
	}
	if _, _, err := b.s.AddApartmentUnit(ctx, "nowhere", b.boiler.UUID, 0); !errors.Is(err, ErrNoApartment) {
		t.Errorf("an unknown apartment: %v", err)
	}
	if _, err := b.s.ApartmentUnits(ctx, "nowhere"); !errors.Is(err, ErrNoApartment) {
		t.Errorf("the units of an unknown apartment: %v", err)
	}
	if _, err := b.s.RemoveApartmentUnit(ctx, "nowhere", b.boiler.UUID, 0); !errors.Is(err, ErrNoApartment) {
		t.Errorf("a removal from an unknown apartment: %v", err)
	}

	if _, err := b.s.RemoveApartmentUnit(ctx, "casa", b.pump.UUID, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.RemoveApartmentUnit(ctx, "casa", b.pump.UUID, 0); !errors.Is(err, ErrApartmentUnitMissing) {
		t.Errorf("a unit the apartment does not hold: %v", err)
	}
	if got := b.held(t, b.s, "casa"); got != "boiler" || rows(t, b.s, "apartment_units WHERE deleted_at IS NOT NULL AND version = 2") != 1 {
		t.Errorf("after the removal: %s", got)
	}
	if got := b.holders(t, b.pump); got != "" {
		t.Errorf("who holds the pump after its removal: %q", got)
	}

	anna, ok, err := b.s.User(ctx, "anna")
	if err != nil || !ok {
		t.Fatalf("anna: %v %v", ok, err)
	}
	by := func(column string) string {
		return fmt.Sprintf("apartment_units WHERE unit_uuid = '%s' AND %s = %d", b.pump.UUID, column, anna.ID)
	}
	if _, changed, err := b.s.AddApartmentUnit(ctx, "casa", b.pump.UUID, anna.ID); err != nil || !changed {
		t.Fatalf("put again: changed %v, %v", changed, err)
	}
	if got := b.held(t, b.s, "casa"); got != "boiler pump" {
		t.Errorf("put again: %s", got)
	}
	list, err := b.s.ApartmentUnits(ctx, "casa")
	if err != nil || len(list) != 2 || list[1].CreatedBy != anna.ID || rows(t, b.s, by("updated_by")) != 1 {
		t.Errorf("who put the pump there: %+v %v", list, err)
	}
	if _, err := b.s.RemoveApartmentUnit(ctx, "villa", b.boiler.UUID, anna.ID); err != nil {
		t.Fatal(err)
	}
	if n := rows(t, b.s, fmt.Sprintf("apartment_units WHERE deleted_at IS NOT NULL AND updated_by = %d", anna.ID)); n != 1 {
		t.Errorf("who took the boiler out: %d rows", n)
	}
}

// A unit that is deleted, and pruned, leaves the apartment's row, shown
// lost; it is not put in again, and it can be taken out.
func TestApartmentUnitLost(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newUnitApartments(t)
	b.put(t, "casa", b.boiler)
	b.put(t, "casa", b.pump)
	if _, err := b.s.DeleteUnit(ctx, b.integration.ID, "boiler", 0, nil); err != nil {
		t.Fatal(err)
	}
	if rows(t, b.s, "units") != 1 {
		t.Fatal("the unit nothing names was not pruned")
	}
	if got := b.held(t, b.s, "casa"); got != "boiler(lost) pump" {
		t.Errorf("casa: %s", got)
	}
	if _, _, err := b.s.AddApartmentUnit(ctx, "villa", b.boiler.UUID, 0); !errors.Is(err, ErrNoUnit) {
		t.Errorf("a deleted unit: %v", err)
	}
	// the units of a removed integration are in no answer (D6-C)
	if _, err := b.s.db.ExecContext(ctx, `UPDATE integrations SET deleted_at = ?`, b.s.nowText()); err != nil {
		t.Fatal(err)
	}
	if got := b.held(t, b.s, "casa"); got != "boiler(lost) pump(lost)" {
		t.Errorf("with the integration removed: %s", got)
	}
	if _, err := b.s.RemoveApartmentUnit(ctx, "casa", b.boiler.UUID, 0); err != nil {
		t.Errorf("a lost unit taken out: %v", err)
	}
}

// A deleted unit whose row stays, since history names it, is lost as a
// pruned one is; and a unit of a removed integration is not put in.
func TestApartmentUnitDeletedButNamed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newUnitApartments(t)
	b.put(t, "casa", b.boiler)
	unitCommand(t, b.s, b.boiler)
	if _, err := b.s.DeleteUnit(ctx, b.integration.ID, "boiler", 0, nil); err != nil {
		t.Fatal(err)
	}
	if rows(t, b.s, "units WHERE deleted_at IS NOT NULL") != 1 {
		t.Fatal("the named unit's row did not stay")
	}
	if got := b.held(t, b.s, "casa"); got != "boiler(lost)" {
		t.Errorf("casa: %s", got)
	}
	if _, _, err := b.s.AddApartmentUnit(ctx, "villa", b.boiler.UUID, 0); !errors.Is(err, ErrNoUnit) {
		t.Errorf("a deleted unit: %v", err)
	}
	if _, err := b.s.db.ExecContext(ctx, `UPDATE integrations SET deleted_at = ?`, b.s.nowText()); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.s.AddApartmentUnit(ctx, "villa", b.pump.UUID, 0); !errors.Is(err, ErrNoUnit) {
		t.Errorf("a unit of a removed integration: %v", err)
	}
}

// Removing an apartment removes its rows of units, and no other's.
func TestDeleteApartmentRemovesItsUnits(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newUnitApartments(t)
	b.put(t, "casa", b.boiler)
	b.put(t, "villa", b.boiler)
	if _, err := b.s.DeleteApartment(ctx, "casa", 0); err != nil {
		t.Fatal(err)
	}
	if live, gone := rows(t, b.s, "apartment_units WHERE deleted_at IS NULL"), rows(t, b.s, "apartment_units WHERE deleted_at IS NOT NULL"); live != 1 || gone != 1 {
		t.Errorf("after the removal: %d live, %d removed", live, gone)
	}
	if got := b.holders(t, b.boiler); got != "villa" {
		t.Errorf("who holds the boiler: %q", got)
	}
}

// Migration 0503 is additive, and its down part drops the table, taking the
// file back to 502; an apartment's row that goes takes its units' rows.
func TestAdditiveMigration0503ApartmentUnits(t *testing.T) {
	t.Parallel()
	at := formatTime(fixedClock()())
	filled := additiveMigration(t, 502, 503, "0503_apartment_units", func(ctx context.Context, db *sql.DB) {
		for _, q := range []string{
			`INSERT INTO apartments (uuid, key, created_at, updated_at) VALUES ('a-1', 'a1', '` + at + `', '` + at + `')`,
			`INSERT INTO apartment_units (uuid, apartment_id, unit_uuid, created_at, updated_at)
				SELECT 'au-1', id, 'u-1', '` + at + `', '` + at + `' FROM apartments`,
		} {
			if _, err := db.ExecContext(ctx, q); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := db.ExecContext(ctx, `INSERT INTO apartment_units (uuid, apartment_id, unit_uuid, created_at, updated_at)
			SELECT 'au-2', id, 'u-1', '`+at+`', '`+at+`' FROM apartments`); err == nil {
			t.Error("a unit was twice in one apartment")
		}
	}, []string{"apartment_units"}, 405)

	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(Path(filled)))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM apartments`); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM apartment_units`).Scan(&n); err != nil || n != 0 {
		t.Errorf("the units' rows after their apartment: %d %v", n, err)
	}
}

// A backup that holds no assignment, as one older than migration 0503 does
// once brought to this schema, takes every assignment away.
func TestRestoreApartmentUnitsFromNone(t *testing.T) {
	t.Parallel()
	b := newUnitApartments(t)
	from := backupDir(t, b.s)
	b.put(t, "casa", b.boiler)
	restore(t, b.s, from, ScopeApartments)
	if got := b.held(t, b.s, "casa"); got != "" {
		t.Errorf("casa after the restore: %s", got)
	}
}

// A restore of apartments takes the units of each back, by their uuid; where
// the units do not come with it and are not there, they are shown lost.
func TestRestoreApartmentUnits(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newUnitApartments(t)
	b.put(t, "casa", b.boiler)
	was, err := b.s.ApartmentUnits(ctx, "casa")
	if err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, b.s)

	b.put(t, "casa", b.pump)
	if _, err := b.s.RemoveApartmentUnit(ctx, "casa", b.boiler.UUID, 0); err != nil {
		t.Fatal(err)
	}
	rep := restore(t, b.s, from, ScopeApartments)
	if !slices.ContainsFunc(rep.Tables, func(r RestoreTable) bool {
		return r.Table == "apartment_units" && r.Scope == ScopeApartments && r.Restored == 1
	}) {
		t.Errorf("the report: %+v", rep.Tables)
	}
	got, err := b.s.ApartmentUnits(ctx, "casa")
	if err != nil || len(got) != 1 || got[0].ID != was[0].ID || got[0].UnitUUID != b.boiler.UUID || got[0].Lost {
		t.Errorf("casa after the restore: %+v %v, want %+v", got, err, was)
	}

	// into a box whose apartments have other ids, and none of the units
	other := open(t, t.TempDir())
	if _, err := other.AddApartment(ctx, Apartment{Key: "first"}, 0); err != nil {
		t.Fatal(err)
	}
	restore(t, other, from, ScopeApartments)
	if got := b.held(t, other, "casa"); got != "boiler(lost)" {
		t.Errorf("without the units: %s", got)
	}
	restore(t, other, from, ScopeIntegrations, ScopeUnits, ScopeApartments)
	if got := b.held(t, other, "casa"); got != "boiler" {
		t.Errorf("with the units: %s", got)
	}
}
