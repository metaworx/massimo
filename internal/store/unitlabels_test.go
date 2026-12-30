// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"errors"
	"maps"
	"strings"
	"testing"
)

// unitLabels are the labels of an item of a unit.
func unitLabels(t *testing.T, s *Store, unit int64, item string) map[string]string {
	t.Helper()
	l, err := s.UnitLabels(context.Background(), unit, item)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// setUnitLabel sets a label that is taken.
func setUnitLabel(t *testing.T, s *Store, unit int64, item, lang, label string) {
	t.Helper()
	if _, _, err := s.SetUnitLabel(context.Background(), unit, item, lang, label, 0); err != nil {
		t.Fatalf("label %q %q: %v", item, lang, err)
	}
}

// A label is set for the unit and for the items of its description, trimmed
// and checked, changed in place and removed; the table holds it by unit,
// item and language.
func TestSetUnitLabel(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, u := unitBox(t)
	for _, item := range []string{"", "field:mode", "option:mode:Standby", "field:fault"} {
		setUnitLabel(t, s, u.ID, item, "", "x "+item)
	}
	stored, before, err := s.SetUnitLabel(ctx, u.ID, "field:mode", "de", "  Betrieb ", i.UserID)
	if err != nil || stored != "Betrieb" || before != "" {
		t.Fatalf("set: %q %q %v", stored, before, err)
	}
	for _, again := range []string{"Betrieb", "Art"} {
		if _, before, err = s.SetUnitLabel(ctx, u.ID, "field:mode", "de", again, i.UserID); err != nil || before != "Betrieb" {
			t.Fatalf("set %q: %q %v", again, before, err)
		}
	}
	if n := rows(t, s, "unit_labels WHERE language = 'de' AND version = 2"); n != 1 {
		t.Errorf("%d rows of version 2: the same text changes nothing", n)
	}
	tab, err := s.UnitLabelTable(ctx)
	if err != nil || len(tab) != 1 || !maps.Equal(tab[u.ID]["field:mode"], map[string]string{"": "x field:mode", "de": "Art"}) {
		t.Errorf("the table: %v %v", tab, err)
	}

	for _, c := range []struct {
		unit              int64
		item, lang, label string
		want              error
	}{
		{u.ID, "field:none", "", "x", ErrNoUnitItem},
		{u.ID, "mode", "", "x", ErrNoUnitItem},
		{u.ID, "option:mode:Aus", "", "x", ErrNoUnitItem},
		{u.ID, "action:mode", "", "x", ErrNoUnitItem},
		{u.ID, "", "rm", "x", ErrBadLabelLanguage},
		{u.ID, "", "", " ", ErrBadLabel},
		{u.ID, "", "", strings.Repeat("x", MaxLabel+1), ErrBadLabel},
		{u.ID, "", "", "a\nb", ErrBadLabel},
		{u.ID, "", "", "a\u202eb", ErrBadLabel},
		{u.ID + 100, "", "", "x", ErrNoUnit},
	} {
		if _, _, err := s.SetUnitLabel(ctx, c.unit, c.item, c.lang, c.label, 0); !errors.Is(err, c.want) {
			t.Errorf("%d %q %q %q: %v, want %v", c.unit, c.item, c.lang, c.label, err, c.want)
		}
	}
	// the zero-width joiner and the longest label pass
	setUnitLabel(t, s, u.ID, "", "de", "👩\u200d🔧")
	setUnitLabel(t, s, u.ID, "", "de", strings.Repeat("x", MaxLabel))

	if before, err := s.DeleteUnitLabel(ctx, u.ID, "field:mode", "de", 0); err != nil || before != "Art" {
		t.Errorf("delete: %q %v", before, err)
	}
	if before, err := s.DeleteUnitLabel(ctx, u.ID, "field:mode", "de", 0); err != nil || before != "" {
		t.Errorf("delete again: %q %v", before, err)
	}
	setUnitLabel(t, s, u.ID, "field:mode", "de", "Neu")
	if got := unitLabels(t, s, u.ID, "field:mode"); got["de"] != "Neu" {
		t.Errorf("set after a delete: %v", got)
	}
}

// Two options that make one item ("a:b" with "c", "a" with "b:c") take no
// label.
func TestUnitLabelOfAnItemTwoOptionsShare(t *testing.T) {
	t.Parallel()
	s, i, _ := unitBox(t)
	u, _, err := s.PutUnit(context.Background(), i.ID, "twin", []byte(`{"kind":"heat_source","lang":"de","fields":[
		{"key":"a","type":"enum","options":[{"value":"b:c"},{"value":"d"}]},
		{"key":"a:b","type":"enum","options":[{"value":"c"}]}]}`), 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.SetUnitLabel(context.Background(), u.ID, "option:a:b:c", "", "x", 0); !errors.Is(err, ErrNoUnitItem) {
		t.Errorf("a shared item: %v", err)
	}
	setUnitLabel(t, s, u.ID, "option:a:d", "", "x")
}

// An item that leaves the description keeps its labels, which can be read
// and removed but not set, and are its labels again when it comes back.
func TestUnitLabelsOfAnItemThatLeaves(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, u := unitBox(t)
	setUnitLabel(t, s, u.ID, "field:mode", "de", "Betrieb")
	setUnitLabel(t, s, u.ID, "field:mode", "it", "Modo")
	put := func(d string) {
		t.Helper()
		if _, _, err := s.PutUnit(ctx, i.ID, "boiler", []byte(d), 0); err != nil {
			t.Fatal(err)
		}
	}
	put(`{"kind":"heat_source","lang":"de"}`)
	if got := unitLabels(t, s, u.ID, "field:mode"); len(got) != 2 {
		t.Errorf("the labels of an item that left: %v", got)
	}
	if _, _, err := s.SetUnitLabel(ctx, u.ID, "field:mode", "de", "x", 0); !errors.Is(err, ErrNoUnitItem) {
		t.Errorf("set of an item that left: %v", err)
	}
	if before, err := s.DeleteUnitLabel(ctx, u.ID, "field:mode", "it", 0); err != nil || before != "Modo" {
		t.Errorf("delete of an item that left: %q %v", before, err)
	}
	put(boilerDescription)
	if got := unitLabels(t, s, u.ID, "field:mode"); !maps.Equal(got, map[string]string{"de": "Betrieb"}) {
		t.Errorf("after it came back: %v", got)
	}
}

// A deleted unit takes no label and keeps those it has while history names
// it; the prune that removes its row removes them.
func TestUnitLabelsGoWithTheUnitsRow(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, u := unitBox(t)
	setUnitLabel(t, s, u.ID, "", "", "Kessel")
	if _, err := s.db.ExecContext(ctx, `INSERT INTO log (uuid, time, kind, source, level, data, unit_id) VALUES ('x', ?, 'change', 'server', 20, '{}', ?)`,
		s.nowText(), u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteUnit(ctx, i.ID, "boiler", 0, nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.SetUnitLabel(ctx, u.ID, "", "", "x", 0); !errors.Is(err, ErrNoUnit) {
		t.Errorf("set on a deleted unit: %v", err)
	}
	if _, err := s.DeleteUnitLabel(ctx, u.ID, "", "", 0); !errors.Is(err, ErrNoUnit) {
		t.Errorf("delete on a deleted unit: %v", err)
	}
	if tab, err := s.UnitLabelTable(ctx); err != nil || tab[u.ID][""][""] != "Kessel" {
		t.Errorf("the labels of a deleted unit that history names: %v %v", tab, err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM log WHERE uuid = 'x'`); err != nil {
		t.Fatal(err)
	}
	if n, err := s.PruneUnits(ctx); err != nil || n != 1 || rows(t, s, "unit_labels") != 0 {
		t.Errorf("the prune: %d %v, %d labels", n, err, rows(t, s, "unit_labels"))
	}
}

// A restore of the units carries their labels, into the box they are of and
// into another, and takes away those set since.
func TestRestoreUnitLabels(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _, u := unitBox(t)
	setUnitLabel(t, s, u.ID, "field:mode", "de", "Betrieb")
	from := backupDir(t, s)
	setUnitLabel(t, s, u.ID, "field:mode", "de", "Geändert")
	setUnitLabel(t, s, u.ID, "field:mode", "it", "Nuovo")
	want := map[string]string{"de": "Betrieb"}
	restore(t, s, from, ScopeUnits)
	if got := unitLabels(t, s, u.ID, "field:mode"); !maps.Equal(got, want) {
		t.Errorf("into its box: %v", got)
	}
	other := open(t, t.TempDir())
	restore(t, other, from, ScopeIntegrations, ScopeUnits)
	got, err := other.Units(ctx)
	if err != nil || len(got) != 1 {
		t.Fatalf("%+v %v", got, err)
	}
	if l := unitLabels(t, other, got[0].ID, "field:mode"); !maps.Equal(l, want) {
		t.Errorf("into another box: %v", l)
	}
}

// Migration 0502 is additive, and its down part drops the labels' table,
// taking the file back to 501.
func TestAdditiveMigration0502UnitLabels(t *testing.T) {
	t.Parallel()
	at := formatTime(fixedClock()())
	additiveMigration(t, 501, 502, "0502_unit_labels", func(ctx context.Context, db *sql.DB) {
		for _, q := range []string{
			`INSERT INTO integrations (uuid, kind, created_at, updated_at) VALUES ('i-1', 'homeassistant', '` + at + `', '` + at + `')`,
			`INSERT INTO units (uuid, integration_id, source_key, kind, description, created_at, updated_at)
				SELECT 'u-1', id, 'boiler', 'heat_source', '{}', '` + at + `', '` + at + `' FROM integrations`,
			`INSERT INTO unit_labels (uuid, unit_id, item, language, label, created_at, updated_at)
				SELECT 'l-1', id, '', 'de', 'Kessel', '` + at + `', '` + at + `' FROM units`,
		} {
			if _, err := db.ExecContext(ctx, q); err != nil {
				t.Fatal(err)
			}
		}
	}, []string{"unit_labels"})
}
