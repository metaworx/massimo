// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"go.metaworx.ch/massimo/internal/units"
)

const boilerDescription = `{"kind":"heat_source","lang":"de","labels":{"de":"Pelletsheizung","rm":"x"},
	"fields":[{"key":"mode","role":"mode","type":"enum","writable":true,"options":[{"value":"Standby"},{"value":"Heizbetrieb"}]},
	{"key":"fault","role":"fault","type":"bool"}]}`

// unitBox is a store with an integration and its unit "boiler".
func unitBox(t *testing.T) (*Store, Integration, Unit) {
	t.Helper()
	s := open(t, t.TempDir())
	i := integrationOnly(t, s)
	u, _, err := s.PutUnit(context.Background(), i.ID, "boiler", []byte(boilerDescription), i.UserID)
	if err != nil {
		t.Fatal(err)
	}
	return s, i, u
}

// shown are the source keys Units lists.
func shown(t *testing.T, s *Store) []string {
	t.Helper()
	us, err := s.Units(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, u := range us {
		out = append(out, u.SourceKey)
	}
	return out
}

// A put makes a unit and then changes it in place: the same id, the values
// that still fit kept, the same description again no change.
func TestPutUnit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, u := unitBox(t)
	if u.UUID == "" || u.Kind != "heat_source" || !u.Available || len(u.State) != 0 || u.Version != 1 || len(u.Description.Labels) != 1 {
		t.Fatalf("put %+v", u)
	}
	same, _, err := s.PutUnit(ctx, i.ID, "boiler", []byte(boilerDescription), i.UserID)
	if err != nil || same.ID != u.ID || same.Version != 1 {
		t.Fatalf("the same again: %+v %v", same, err)
	}
	if _, _, err := s.PatchUnitState(ctx, i.ID, "boiler", map[string]any{"mode": "Standby", "fault": true}, nil, i.UserID); err != nil {
		t.Fatal(err)
	}
	less := `{"kind":"heat_source","lang":"de","fields":[{"key":"fault","role":"fault","type":"bool"}]}`
	got, _, err := s.PutUnit(ctx, i.ID, "boiler", []byte(less), i.UserID)
	if err != nil || got.ID != u.ID || got.Version != 3 || len(got.State) != 1 || got.State["fault"] != true {
		t.Fatalf("a changed description: %+v %v", got, err)
	}
	if _, _, err := s.PutUnit(ctx, i.ID, "Boiler", []byte(less), 0); !errors.Is(err, units.ErrInvalid) {
		t.Errorf("a source key that is none: %v", err)
	}
	if _, _, err := s.PutUnit(ctx, i.ID+100, "boiler", []byte(less), 0); !errors.Is(err, ErrNoIntegration) {
		t.Errorf("an integration that is none: %v", err)
	}
	if by, ok, err := s.UnitByUUID(ctx, u.UUID); err != nil || !ok || by.SourceKey != "boiler" {
		t.Errorf("by uuid: %+v %v %v", by, ok, err)
	}
	if got := shown(t, s); !slices.Equal(got, []string{"boiler"}) {
		t.Errorf("units %v", got)
	}
}

// A patch writes the changed values and the availability; one value refused
// against the description writes nothing.
func TestPatchUnitState(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, _ := unitBox(t)
	no := false
	got, _, err := s.PatchUnitState(ctx, i.ID, "boiler", map[string]any{"mode": "Standby"}, &no, i.UserID)
	if err != nil || got.State["mode"] != "Standby" || got.Available || got.Version != 2 {
		t.Fatalf("patch %+v %v", got, err)
	}
	if got, _, err = s.PatchUnitState(ctx, i.ID, "boiler", map[string]any{"mode": "Standby"}, &no, i.UserID); err != nil || got.Version != 2 {
		t.Fatalf("nothing changed: %+v %v", got, err)
	}
	for name, values := range map[string]map[string]any{
		"a field that is none":    {"mode": "Heizbetrieb", "other": 1.0},
		"an option that is none":  {"fault": true, "mode": "Aus"},
		"a value of another type": {"mode": "Heizbetrieb", "fault": "yes"},
	} {
		if _, _, err := s.PatchUnitState(ctx, i.ID, "boiler", values, nil, i.UserID); !errors.Is(err, units.ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, _, err := s.PatchUnitState(ctx, i.ID, "other", nil, nil, 0); !errors.Is(err, ErrNoUnit) {
		t.Errorf("a unit that is none: %v", err)
	}
	after, _ := s.Units(ctx)
	if len(after) != 1 || after[0].Version != 2 || len(after[0].State) != 1 {
		t.Errorf("after the refused patches: %+v", after)
	}
}

// A command and a log row are read back with their unit, and lose it, not
// themselves, when the unit goes.
func TestUnitOfCommandAndLog(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _, u := unitBox(t)
	made, err := s.AddCommand(ctx, Command{UnitID: u.ID, Action: "unit.set"})
	if err != nil || made.UnitID != u.ID {
		t.Fatalf("add %+v %v", made, err)
	}
	row, err := s.AddCommand(ctx, Command{Action: "unit.set", Request: json.RawMessage(`{"method":"POST"}`)})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetCommandUnit(ctx, row.ID, u.ID, UnitRequest{Item: "fault", Value: false}); err != nil {
		t.Fatal(err)
	}
	if err := s.SetCommandState(ctx, row.ID, StateAcknowledged, 200, nil); err != nil {
		t.Fatal(err)
	}
	got, _, err := s.Command(ctx, row.ID)
	if err != nil || got.UnitID != u.ID || got.Target != "unit:"+u.UUID || got.State != StateAcknowledged || got.CubeID != 0 ||
		string(got.Request) != `{"item":"fault","method":"POST","value":false}` {
		t.Fatalf("read back %+v %s %v", got, got.Request, err)
	}
	if err := s.SetCommandUnit(ctx, row.ID+100, u.ID, UnitRequest{}); !errors.Is(err, ErrNoCommand) {
		t.Errorf("a command that is none: %v", err)
	}
	if err := s.SetCommandUnit(ctx, row.ID, u.ID+100, UnitRequest{}); !errors.Is(err, ErrNoUnit) {
		t.Errorf("a unit that is none: %v", err)
	}
	if err := s.InsertEvent(ctx, Event{Kind: "unit_mode", Data: json.RawMessage(`{}`), UnitID: u.ID}); err != nil {
		t.Fatal(err)
	}
	if page, err := s.Events(ctx, EventQuery{}); err != nil || len(page) != 1 || page[0].UnitID != u.ID {
		t.Fatalf("the log row: %+v %v", page, err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM units WHERE id = ?`, u.ID); err != nil {
		t.Fatal(err)
	}
	if got, ok, err := s.Command(ctx, row.ID); err != nil || !ok || got.UnitID != 0 {
		t.Errorf("the command after its unit: %+v %v %v", got, ok, err)
	}
	if page, err := s.Events(ctx, EventQuery{}); err != nil || len(page) != 1 || page[0].UnitID != 0 {
		t.Errorf("the log row after its unit: %+v %v", page, err)
	}
}

// The integration's flag is written and read; disabling and revoking leave
// its units unavailable and refuse further writes.
func TestIntegrationAndItsUnits(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for name, end := range map[string]func(*Store, string) error{
		"disabled": func(s *Store, uuid string) error {
			_, err := s.SetIntegration(ctx, uuid, func(i *Integration) error { i.State = IntegrationDisabled; return nil }, 0)
			return err
		},
		"revoked": func(s *Store, uuid string) error {
			_, err := s.RevokeIntegration(ctx, uuid, 0)
			return err
		},
	} {
		s, i, _ := unitBox(t)
		if i.UnitsToIntegrations {
			t.Fatal("the flag is on for a new integration")
		}
		set, err := s.SetIntegration(ctx, i.UUID, func(i *Integration) error { i.UnitsToIntegrations = true; return nil }, 0)
		if err != nil || !set.UnitsToIntegrations {
			t.Fatalf("the flag: %+v %v", set, err)
		}
		if us, _ := s.Units(ctx); len(us) != 1 || !us[0].Available {
			t.Fatalf("an active integration's units: %+v", us)
		}
		if err := end(s, i.UUID); err != nil {
			t.Fatal(err)
		}
		if us, _ := s.Units(ctx); len(us) != 1 || us[0].Available {
			t.Errorf("%s: its units %+v", name, us)
		}
		if rows(t, s, "units WHERE available = 0") != 1 {
			t.Errorf("%s: the unit's row is not marked unavailable", name)
		}
		if _, _, err := s.PutUnit(ctx, i.ID, "boiler", []byte(boilerDescription), 0); !errors.Is(err, ErrNoIntegration) {
			t.Errorf("%s: a put: %v", name, err)
		}
		yes := true
		if _, _, err := s.PatchUnitState(ctx, i.ID, "boiler", nil, &yes, 0); !errors.Is(err, ErrNoIntegration) {
			t.Errorf("%s: a patch: %v", name, err)
		}
	}
}

// A unit reads as available only while its integration is active, whatever
// its row says.
func TestUnitAvailableOnlyWhileActive(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, u := unitBox(t)
	// past setIntegration, which marks the row
	if _, err := s.db.ExecContext(ctx, `UPDATE integrations SET state = ? WHERE id = ?`, IntegrationDisabled, i.ID); err != nil {
		t.Fatal(err)
	}
	us, err := s.Units(ctx)
	if err != nil || len(us) != 1 || us[0].Available {
		t.Errorf("listed %+v %v", us, err)
	}
	if got, ok, err := s.UnitByUUID(ctx, u.UUID); err != nil || !ok || got.Available {
		t.Errorf("read %+v %v %v", got, ok, err)
	}
	if rows(t, s, "units WHERE available = 1") != 1 {
		t.Error("the row changed")
	}
}

// A row whose stored text does not read is left out of the list, which
// still has the others, and a read of it returns its error.
func TestUnitsSkipsARowThatDoesNotRead(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, u := unitBox(t)
	if _, _, err := s.PutUnit(ctx, i.ID, "second", []byte(boilerDescription), 0); err != nil {
		t.Fatal(err)
	}
	for _, column := range []string{"description", "state"} {
		if _, err := s.db.ExecContext(ctx, `UPDATE units SET description = ?, state = '{}' WHERE id = ?`, boilerDescription, u.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE units SET `+column+` = '{' WHERE id = ?`, u.ID); err != nil {
			t.Fatal(err)
		}
		if got := shown(t, s); !slices.Equal(got, []string{"second"}) {
			t.Errorf("%s: listed %v", column, got)
		}
		if _, ok, err := s.UnitByUUID(ctx, u.UUID); ok || !errors.Is(err, errUnitText) {
			t.Errorf("%s: the read: %v %v", column, ok, err)
		}
	}
}

// A put repairs a row whose stored text does not read: the new description
// and an empty state.
func TestPutUnitRepairsARowThatDoesNotRead(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, u := unitBox(t)
	for _, column := range []string{"description", "state"} {
		if _, _, err := s.PatchUnitState(ctx, i.ID, "boiler", map[string]any{"fault": true}, nil, 0); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE units SET `+column+` = '{' WHERE id = ?`, u.ID); err != nil {
			t.Fatal(err)
		}
		if _, _, err := s.PutUnit(ctx, i.ID, "boiler", []byte(boilerDescription), 0); err != nil {
			t.Fatalf("%s: the put: %v", column, err)
		}
		got, ok, err := s.UnitByUUID(ctx, u.UUID)
		if err != nil || !ok || got.ID != u.ID || len(got.State) != 0 || len(got.Description.Fields) != 2 {
			t.Errorf("%s: read back %+v %v %v", column, got, ok, err)
		}
	}
}

// restoreUnits is a box with an integration, its unit, a unit command and a
// unit's log row, and its backup.
func restoreUnits(t *testing.T) (*Store, Integration, Unit, string) {
	t.Helper()
	ctx := context.Background()
	s, i, u := unitBox(t)
	if _, err := s.AddCommand(ctx, Command{UnitID: u.ID, Action: "unit.set"}); err != nil {
		t.Fatal(err)
	}
	if err := s.InsertEvent(ctx, Event{Kind: "unit_mode", Data: json.RawMessage(`{}`), UnitID: u.ID}); err != nil {
		t.Fatal(err)
	}
	return s, i, u, backupDir(t, s)
}

// restore runs a restore of scopes and checks that no reference is left
// without its row.
func restore(t *testing.T, s *Store, from string, scopes ...string) RestoreReport {
	t.Helper()
	rep, err := s.Restore(context.Background(), RestoreSelection{Scopes: scopes, Source: from})
	if err != nil {
		t.Fatalf("restore %v: %v %+v", scopes, err, rep.Missing)
	}
	var fk int
	if err := s.db.QueryRow(`SELECT count(*) FROM pragma_foreign_key_check`).Scan(&fk); err != nil || fk != 0 {
		t.Errorf("restore %v: %d references to missing rows %v", scopes, fk, err)
	}
	return rep
}

// The units alone replace those of the box they are of; into a box without
// their integration they are refused as missing, and with it they come.
func TestRestoreUnits(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, u, from := restoreUnits(t)
	if _, _, err := s.PatchUnitState(ctx, i.ID, "boiler", map[string]any{"fault": true}, nil, 0); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.PutUnit(ctx, i.ID, "added", []byte(boilerDescription), 0); err != nil {
		t.Fatal(err)
	}
	restore(t, s, from, ScopeUnits)
	got, _ := s.Units(ctx)
	if len(got) != 1 || got[0].UUID != u.UUID || got[0].ID != u.ID || len(got[0].State) != 0 {
		t.Errorf("units alone: %+v", got)
	}
	if rows(t, s, "commands WHERE unit_id IS NOT NULL") != 1 || rows(t, s, "log WHERE unit_id IS NOT NULL") != 1 {
		t.Error("the live command or log row lost its unit")
	}

	// The backup's row says available; the integration revoked since wins.
	if _, err := s.RevokeIntegration(ctx, i.UUID, 0); err != nil {
		t.Fatal(err)
	}
	restore(t, s, from, ScopeUnits)
	if got, _ = s.Units(ctx); len(got) != 1 || got[0].Available || rows(t, s, "units WHERE available = 1") != 1 {
		t.Errorf("units alone after a revoke: %+v", got)
	}

	other := open(t, t.TempDir())
	rep, err := other.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUnits}, Source: from})
	if !errors.Is(err, ErrRestoreMissing) || len(rep.Missing) != 1 || rep.Missing[0].Table != "integrations" || rep.Missing[0].By != "units" {
		t.Fatalf("units without integrations: %v %+v", err, rep.Missing)
	}
	restore(t, other, from, ScopeIntegrations, ScopeUnits)
	got, _ = other.Units(ctx)
	if len(got) != 1 || got[0].UUID != u.UUID {
		t.Fatalf("integrations with units: %+v", got)
	}
	back, ok, err := other.IntegrationByID(ctx, got[0].IntegrationID)
	if err != nil || !ok || back.UUID != i.UUID {
		t.Errorf("the unit's integration: %+v %v %v", back, ok, err)
	}
}

// The integrations alone keep the row of one they remove, marked removed,
// since its units name it: the units stay in the table and no read shows
// them (D6-C).
func TestRestoreIntegrationsKeepsTheUnitsOfARemovedOne(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	from := backupDir(t, s) // before the integration
	i := integrationOnly(t, s)
	u, _, err := s.PutUnit(ctx, i.ID, "boiler", []byte(boilerDescription), i.UserID)
	if err != nil {
		t.Fatal(err)
	}
	restore(t, s, from, ScopeIntegrations)
	if rows(t, s, "integrations WHERE deleted_at IS NOT NULL") != 1 || rows(t, s, "units WHERE deleted_at IS NULL") != 1 {
		t.Fatal("the integration's row or its unit went")
	}
	if got := shown(t, s); len(got) != 0 {
		t.Errorf("units listed: %v", got)
	}
	if _, ok, err := s.UnitByUUID(ctx, u.UUID); err != nil || ok {
		t.Errorf("the unit read: %v %v", ok, err)
	}
}

// The history keeps the unit of a command and of a log row where the units
// are restored or here already, and clears it where not.
func TestRestoreHistoryAndUnits(t *testing.T) {
	t.Parallel()
	same, _, _, from := restoreUnits(t)
	// the history alone on the box, where the units are already
	restore(t, same, from, ScopeHistory)
	for _, tb := range []string{"commands", "log"} {
		if kept := rows(t, same, tb+" WHERE unit_id IS NOT NULL"); kept != 1 {
			t.Errorf("here already: %s: %d rows with a unit, want 1", tb, kept)
		}
	}
	for name, c := range map[string]struct {
		scopes []string
		kept   int
	}{
		"without units": {[]string{ScopeIntegrations, ScopeHistory}, 0},
		"with units":    {[]string{ScopeIntegrations, ScopeUnits, ScopeHistory}, 1},
	} {
		s := open(t, t.TempDir())
		restore(t, s, from, c.scopes...)
		for _, tb := range []string{"commands", "log"} {
			if all, kept := rows(t, s, tb), rows(t, s, tb+" WHERE unit_id IS NOT NULL"); all == 0 || kept != c.kept {
				t.Errorf("%s: %s: %d rows, %d with a unit, want %d", name, tb, all, kept, c.kept)
			}
		}
	}
}

// A restricted restore takes no units, asked for or not: it succeeds
// where the units would have been refused as missing, the box's own stay
// as they are, and the restored commands and log rows of the backup's
// units name none (D15-A).
func TestRestrictedRestoreTakesNoUnits(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// the same installation, registered on the box under another uuid
	_, _, theirs, again := restoreUnits(t)
	// a backup that holds the units of an integration removed since
	gone := open(t, t.TempDir())
	before := backupDir(t, gone)
	i := integrationOnly(t, gone)
	u, _, err := gone.PutUnit(ctx, i.ID, "boiler", []byte(boilerDescription), i.UserID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := gone.AddCommand(ctx, Command{UnitID: u.ID, Action: "unit.set"}); err != nil {
		t.Fatal(err)
	}
	if err := gone.InsertEvent(ctx, Event{Kind: "unit_mode", Data: json.RawMessage(`{}`), UnitID: u.ID}); err != nil {
		t.Fatal(err)
	}
	restore(t, gone, before, ScopeIntegrations)
	removed := backupDir(t, gone)

	for name, c := range map[string]struct {
		from, unit string
		asked      bool
	}{
		"another uuid": {again, theirs.UUID, true},
		"removed":      {removed, u.UUID, true},
		"not asked":    {again, theirs.UUID, false},
	} {
		box, i, _ := unitBox(t)
		if _, err := box.SetIntegration(ctx, i.UUID, func(i *Integration) error { i.UnitsToIntegrations = true; return nil }, 0); err != nil {
			t.Fatal(err)
		}
		if _, _, err := box.PatchUnitState(ctx, i.ID, "boiler", map[string]any{"fault": true}, nil, 0); err != nil {
			t.Fatal(err)
		}
		was, err := box.Units(ctx)
		if err != nil || len(was) != 1 {
			t.Fatalf("%s: the box's units: %+v %v", name, was, err)
		}
		scopes, left := []string{ScopeIntegrations, ScopeHistory}, []string(nil)
		if c.asked {
			scopes, left = append(scopes, ScopeUnits), []string{ScopeUnits}
		}
		sel := RestoreSelection{Restricted: true, Scopes: scopes, Source: c.from, DryRun: true}
		rep, err := box.Restore(ctx, sel)
		if err != nil {
			t.Fatalf("%s: plan: %v %+v", name, err, rep.Missing)
		}
		sel.DryRun, sel.AccountsConfirm = false, rep.AccountsOnly.Hash
		if rep, err = box.Restore(ctx, sel); err != nil {
			t.Fatalf("%s: %v %+v", name, err, rep.Missing)
		}
		got, err := box.Units(ctx)
		if err != nil || !reflect.DeepEqual(got, was) || !got[0].Available || len(got[0].State) != 1 || rows(t, box, "units") != 1 {
			t.Errorf("%s: the box's units: %+v %v, want %+v", name, got, err, was)
		}
		if now, ok, err := box.IntegrationByUUID(ctx, i.UUID); err != nil || !ok || !now.UnitsToIntegrations {
			t.Errorf("%s: the integration's flag: %+v %v %v", name, now, ok, err)
		}
		if !slices.Equal(rep.LeftOut, left) {
			t.Errorf("%s: left out %v, want %v", name, rep.LeftOut, left)
		}
		if n := rows(t, box, "pragma_foreign_key_check"); n != 0 {
			t.Errorf("%s: %d references to missing rows", name, n)
		}
		if _, ok, err := box.UnitByUUID(ctx, c.unit); err != nil || ok {
			t.Errorf("%s: the backup's unit arrived: %v %v", name, ok, err)
		}
		for _, tb := range []string{"commands", "log"} {
			if all, kept := rows(t, box, tb), rows(t, box, tb+" WHERE unit_id IS NOT NULL"); all == 0 || kept != 0 {
				t.Errorf("%s: %s: %d rows, %d with a unit, want none", name, tb, all, kept)
			}
		}
		if !slices.ContainsFunc(rep.Cleared, func(cl RestoreCount) bool { return cl.Column == "unit_id" }) {
			t.Errorf("%s: cleared: %+v", name, rep.Cleared)
		}
	}

	// a unit that is on the box keeps its history's references
	box, _, _, own := restoreUnits(t)
	sel := RestoreSelection{Restricted: true, Scopes: []string{ScopeUnits, ScopeHistory}, Source: own}
	rep, err := box.Restore(ctx, sel)
	if err != nil {
		t.Fatalf("here: %v %+v", err, rep.Missing)
	}
	for _, tb := range []string{"commands", "log"} {
		if kept := rows(t, box, tb+" WHERE unit_id IS NOT NULL"); kept != 1 {
			t.Errorf("here: %s: %d rows with a unit, want 1", tb, kept)
		}
	}
}

// A removed integration's row that a restricted restore brings back has
// the units flag off, whatever it had when it was removed.
func TestRestrictedRestoreRevivesWithTheFlagOff(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	before := backupDir(t, s) // before the integration
	i := integrationOnly(t, s)
	if _, _, err := s.PutUnit(ctx, i.ID, "boiler", []byte(boilerDescription), i.UserID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetIntegration(ctx, i.UUID, func(i *Integration) error { i.UnitsToIntegrations = true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	with := backupDir(t, s)
	restore(t, s, before, ScopeIntegrations)
	if rows(t, s, "integrations WHERE deleted_at IS NOT NULL AND units_to_integrations = 1") != 1 {
		t.Fatal("no removed row with the flag on")
	}
	sel := RestoreSelection{Restricted: true, Scopes: []string{ScopeIntegrations}, Source: with, DryRun: true}
	rep, err := s.Restore(ctx, sel)
	if err != nil {
		t.Fatalf("plan: %v", err)
	}
	sel.DryRun, sel.AccountsConfirm = false, rep.AccountsOnly.Hash
	if _, err := s.Restore(ctx, sel); err != nil {
		t.Fatal(err)
	}
	back, ok, err := s.IntegrationByUUID(ctx, i.UUID)
	if err != nil || !ok || back.State != IntegrationDisabled || back.UnitsToIntegrations || rows(t, s, "integrations WHERE deleted_at IS NULL") != 1 {
		t.Errorf("revived: %+v %v %v", back, ok, err)
	}
}

// A line that waited for the writer while a restore removed the unit it
// names is kept without it, as for its other references.
func TestRestoreKeepsTheLineOfARemovedUnit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, _ := unitBox(t)
	from := backupDir(t, s)
	added, _, err := s.PutUnit(ctx, i.ID, "added", []byte(boilerDescription), i.UserID)
	if err != nil {
		t.Fatal(err)
	}
	s.AddEvent(Event{Kind: "unit_mode", Data: json.RawMessage(`{}`), UnitID: added.ID})
	restore(t, s, from, ScopeUnits)
	startWriter(t, s)
	flush(t, s)
	if all, kept := rows(t, s, "log WHERE kind = 'unit_mode'"), rows(t, s, "log WHERE kind = 'unit_mode' AND unit_id IS NOT NULL"); all != 1 || kept != 0 {
		t.Errorf("%d lines, %d with a unit, want 1 and 0", all, kept)
	}
}

// Migration 0500 is additive, and its down part drops the units table, the
// unit of a command and of a log row and the integrations' flag, taking the
// file back to 405.
func TestAdditiveMigration0500Units(t *testing.T) {
	t.Parallel()
	clock := fixedClock()
	at := formatTime(clock())
	additiveMigration(t, 405, 500, "0500_units", func(ctx context.Context, db *sql.DB) {
		for _, q := range []string{
			`INSERT INTO integrations (uuid, kind, created_at, updated_at) VALUES ('i-1', 'homeassistant', '` + at + `', '` + at + `')`,
			`INSERT INTO units (uuid, integration_id, source_key, kind, description, created_at, updated_at)
				SELECT 'u-1', id, 'boiler', 'heat_source', '{}', '` + at + `', '` + at + `' FROM integrations`,
			`INSERT INTO commands (uuid, unit_id, action, state, created_at, updated_at) SELECT 'c-1', id, 'unit.set', 'acknowledged', '` + at + `', '` + at + `' FROM units`,
			`INSERT INTO log (uuid, time, kind, data, unit_id) SELECT 'l-1', '` + at + `', 'unit_mode', '{}', id FROM units`,
		} {
			if _, err := db.ExecContext(ctx, q); err != nil {
				t.Fatal(err)
			}
		}
	}, []string{"units"})
}

// An integration has at most units.MaxUnits live units: of puts at once for
// the last place one passes; a put of a key it has passes at the cap;
// another integration cannot delete one; and a delete frees its place.
func TestUnitCapAndDelete(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, u := unitBox(t)
	put := func(key string) error {
		_, _, err := s.PutUnit(ctx, i.ID, key, []byte(boilerDescription), i.UserID)
		return err
	}
	for n := range units.MaxUnits - 2 {
		if err := put(fmt.Sprintf("u%d", n)); err != nil {
			t.Fatal(err)
		}
	}
	errs := make(chan error)
	for n := range 4 {
		go func() { errs <- put(fmt.Sprintf("last%d", n)) }()
	}
	took := 0
	for range 4 {
		switch err := <-errs; {
		case err == nil:
			took++
		case !errors.Is(err, ErrTooManyUnits):
			t.Error(err)
		}
	}
	if n := len(shown(t, s)); took != 1 || n != units.MaxUnits {
		t.Fatalf("%d puts took the last place, %d units", took, n)
	}
	if err := put("boiler"); err != nil {
		t.Errorf("a put of a key it has: %v", err)
	}
	if _, err := s.DeleteUnit(ctx, i.ID+1, "boiler", 0, nil); err == nil {
		t.Error("another integration removed the unit")
	}
	if id, err := s.DeleteUnit(ctx, i.ID, "boiler", i.UserID, nil); err != nil || id != u.UUID {
		t.Fatalf("delete: %s %v", id, err)
	}
	if _, err := s.DeleteUnit(ctx, i.ID, "boiler", i.UserID, nil); !errors.Is(err, ErrNoUnit) {
		t.Errorf("a second delete: %v", err)
	}
	if err := put("new"); err != nil {
		t.Errorf("the freed place: %v", err)
	}
}

// A deleted unit's id is not given again: a log row still waiting that
// names it can never land on a unit put after it.
func TestDeletedUnitIDNotReused(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, u := unitBox(t)
	if _, err := s.DeleteUnit(ctx, i.ID, "boiler", 0, nil); err != nil {
		t.Fatal(err)
	}
	next, _, err := s.PutUnit(ctx, i.ID, "other", []byte(boilerDescription), i.UserID)
	if err != nil || next.ID <= u.ID {
		t.Errorf("the unit after a delete has id %d, the deleted one had %d: %v", next.ID, u.ID, err)
	}
}

// A deleted unit that history names is kept, its description and no state,
// in no read but HistoryUnit, and goes once nothing names it; one that
// nothing names goes with its delete, so that puts and deletes of a key do
// not grow the table.
func TestDeletedUnitKeptWhileNamed(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, u := unitBox(t)
	rows := func() (n int) {
		t.Helper()
		if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM units`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if _, _, err := s.PatchUnitState(ctx, i.ID, "boiler", map[string]any{"mode": "Standby"}, nil, i.UserID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO log (uuid, time, kind, source, level, data, unit_id) VALUES ('x', ?, 'change', 'server', 20, '{}', ?)`,
		s.nowText(), u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteUnit(ctx, i.ID, "boiler", i.UserID, nil); err != nil {
		t.Fatal(err)
	}
	old, ok, err := s.HistoryUnit(ctx, u.ID)
	if err != nil || !ok || !old.Deleted || old.Available || len(old.State) != 0 || old.UUID != u.UUID || old.SourceKey != "boiler" || old.Description.Labels["de"] != "Pelletsheizung" {
		t.Fatalf("for history: %+v %v %v", old, ok, err)
	}
	if _, ok, err := s.UnitByUUID(ctx, u.UUID); err != nil || ok || len(shown(t, s)) != 0 {
		t.Errorf("a deleted unit is read: %v %v", ok, err)
	}
	again, _, err := s.PutUnit(ctx, i.ID, "boiler", []byte(boilerDescription), i.UserID)
	if err != nil || again.ID == u.ID || again.UUID == u.UUID || !again.Available {
		t.Fatalf("the key again: %+v %v", again, err)
	}
	for range 3 { // nothing names these: no row stays
		if _, err := s.DeleteUnit(ctx, i.ID, "boiler", 0, nil); err != nil {
			t.Fatal(err)
		}
		if _, _, err := s.PutUnit(ctx, i.ID, "boiler", []byte(boilerDescription), 0); err != nil {
			t.Fatal(err)
		}
	}
	if n := rows(); n != 2 {
		t.Errorf("%d rows: the live unit and the named one", n)
	}
	if n, err := s.PruneUnits(ctx); err != nil || n != 0 {
		t.Errorf("a named unit pruned: %d %v", n, err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM log WHERE uuid = 'x'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.PruneEvents(ctx, s.now()); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := s.HistoryUnit(ctx, u.ID); err != nil || ok || rows() != 1 {
		t.Errorf("an unnamed unit kept: %v %v, %d rows", ok, err, rows())
	}
}

// A backup carries a deleted unit as it is, and an integration the restore
// removes keeps its deleted units as its live ones (D6-C), in no read, its
// history's among them.
func TestRestoreAndRemovalWithADeletedUnit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	without := backupDir(t, s) // before the integration
	i := integrationOnly(t, s)
	u, _, err := s.PutUnit(ctx, i.ID, "boiler", []byte(boilerDescription), i.UserID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `INSERT INTO log (uuid, time, kind, source, level, data, unit_id) VALUES ('x', ?, 'change', 'server', 20, '{}', ?)`,
		s.nowText(), u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteUnit(ctx, i.ID, "boiler", i.UserID, nil); err != nil {
		t.Fatal(err)
	}
	other := open(t, t.TempDir())
	restore(t, other, backupDir(t, s), ScopeIntegrations, ScopeUnits)
	if rows(t, other, "units WHERE deleted_at IS NOT NULL") != 1 || len(shown(t, other)) != 0 {
		t.Error("the backup's deleted unit is not carried as it is")
	}
	restore(t, s, without, ScopeIntegrations)
	if rows(t, s, "integrations WHERE deleted_at IS NOT NULL") != 1 || rows(t, s, "units WHERE deleted_at IS NOT NULL") != 1 {
		t.Fatal("the integration's row or its deleted unit went")
	}
	if _, ok, err := s.HistoryUnit(ctx, u.ID); err != nil || ok {
		t.Errorf("a unit of a removed integration for history: %v %v", ok, err)
	}
}

// HistoryUnit returns a row whose description or state does not read without
// them and without an error; the command prune a write makes takes a deleted
// unit with the last command that named it.
func TestHistoryUnitBadRowAndPruneInAWrite(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, u := unitBox(t)
	for _, column := range []string{"description", "state"} {
		if _, err := s.db.ExecContext(ctx, `UPDATE units SET description = ?, state = '{}' WHERE id = ?`, boilerDescription, u.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.ExecContext(ctx, `UPDATE units SET `+column+` = '{' WHERE id = ?`, u.ID); err != nil {
			t.Fatal(err)
		}
		got, ok, err := s.HistoryUnit(ctx, u.ID)
		if err != nil || !ok || got.UUID != u.UUID || got.IntegrationID != i.ID || got.SourceKey != "boiler" || len(got.Description.Fields) != 0 || got.State != nil {
			t.Errorf("%s: %+v %v %v", column, got, ok, err)
		}
	}

	if err := s.SetSetting(ctx, CommandsKeepDaysKey, 1); err != nil {
		t.Fatal(err)
	}
	c, err := s.AddCommand(ctx, Command{Action: "setpoint"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetCommandState(ctx, c.ID, StateAcknowledged, 200, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE commands SET unit_id = ?, finished_at = '2020-01-01T00:00:00Z' WHERE id = ?`, u.ID, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DeleteUnit(ctx, i.ID, "boiler", 0, nil); err != nil {
		t.Fatal(err)
	}
	if n := rows(t, s, "units"); n != 1 {
		t.Fatalf("%d units while a command names it", n)
	}
	s.commandsPruned.Store(0) // the next write prunes
	if _, err := s.AddCommand(ctx, Command{Action: "setpoint"}); err != nil {
		t.Fatal(err)
	}
	if rows(t, s, "commands WHERE unit_id IS NOT NULL") != 0 || rows(t, s, "units") != 0 {
		t.Errorf("after the write's prune: %d commands of a unit, %d units", rows(t, s, "commands WHERE unit_id IS NOT NULL"), rows(t, s, "units"))
	}
}

// A put says whether it wrote anything: a new unit and a changed
// description, not the same description again.
func TestPutUnitReportsAChange(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, _ := unitBox(t)
	for _, c := range []struct {
		name, key, description string
		want                   bool
	}{
		{"the same again", "boiler", boilerDescription, false},
		{"another description", "boiler", `{"kind":"heat_source","lang":"de"}`, true},
		{"a new unit", "second", boilerDescription, true},
	} {
		if _, changed, err := s.PutUnit(ctx, i.ID, c.key, []byte(c.description), 0); err != nil || changed != c.want {
			t.Errorf("%s: %v %v, want %v", c.name, changed, err, c.want)
		}
	}
}

// A patch tells a change of the operating mode, with the value before, and
// nothing for another field, the same value or the availability.
func TestPatchUnitStateReportsTheMode(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, _ := unitBox(t)
	no := false
	for _, c := range []struct {
		name      string
		values    map[string]any
		available *bool
		want      *ModeChange
	}{
		{"the first value", map[string]any{"mode": "Standby", "fault": false}, nil, &ModeChange{Key: "mode", To: "Standby"}},
		{"the same value", map[string]any{"mode": "Standby", "fault": true}, nil, nil},
		{"another value", map[string]any{"mode": "Heizbetrieb"}, nil, &ModeChange{Key: "mode", From: "Standby", To: "Heizbetrieb"}},
		{"another field", map[string]any{"fault": false}, &no, nil},
	} {
		_, got, err := s.PatchUnitState(ctx, i.ID, "boiler", c.values, c.available, 0)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v %v, want %+v", c.name, got, err, c.want)
		}
	}
}

// A null takes a field's value back (HeatSource.D39-A): of the operating mode
// it is a change of the mode; a value that is not there changes nothing, and a
// null for no field refuses the patch.
func TestPatchUnitStateTakesAValueBack(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, _ := unitBox(t)
	u, _, err := s.PatchUnitState(ctx, i.ID, "boiler", map[string]any{"mode": "Standby", "fault": true}, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for name, values := range map[string]map[string]any{
		"no field":              {"mode": nil, "nothing": nil},
		"another value refused": {"fault": nil, "mode": "Aus"},
	} {
		if _, _, err := s.PatchUnitState(ctx, i.ID, "boiler", values, nil, 0); !errors.Is(err, units.ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
	got, mode, err := s.PatchUnitState(ctx, i.ID, "boiler", map[string]any{"fault": nil}, nil, 0)
	if err != nil || mode != nil || got.Version != u.Version+1 || !reflect.DeepEqual(got.State, map[string]any{"mode": "Standby"}) {
		t.Fatalf("a value taken back: %+v %+v %v", got, mode, err)
	}
	if got, mode, err = s.PatchUnitState(ctx, i.ID, "boiler", map[string]any{"fault": nil}, nil, 0); err != nil || mode != nil || got.Version != u.Version+1 {
		t.Errorf("a value that is not there: %+v %+v %v", got, mode, err)
	}
	got, mode, err = s.PatchUnitState(ctx, i.ID, "boiler", map[string]any{"mode": nil}, nil, 0)
	if err != nil || !reflect.DeepEqual(mode, &ModeChange{Key: "mode", From: "Standby"}) || len(got.State) != 0 {
		t.Errorf("the mode taken back: %+v %+v %v", got, mode, err)
	}
}

// A delete writes its line in its own transaction, so that the line names
// the unit and keeps a row nothing else named; a line that fails undoes the
// delete.
func TestDeleteUnitWritesItsLine(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, i, u := unitBox(t)
	failed := errors.New("no line")
	if _, err := s.DeleteUnit(ctx, i.ID, "boiler", 0, func(Unit) (Event, error) { return Event{}, failed }); !errors.Is(err, failed) {
		t.Fatalf("a failing line: %v", err)
	}
	if len(shown(t, s)) != 1 || rows(t, s, "log") != 0 {
		t.Fatal("the delete was not undone")
	}
	ref := &LogRef{}
	if _, err := s.DeleteUnit(ctx, i.ID, "boiler", 0, func(gone Unit) (Event, error) {
		if gone.ID != u.ID || gone.UUID != u.UUID || !gone.Deleted || gone.Description.Labels["de"] != "Pelletsheizung" {
			t.Errorf("the line's unit: %+v", gone)
		}
		return Event{Kind: "change", Data: json.RawMessage(`{}`), Visibility: VisibilityAudit, Ref: ref}, nil
	}); err != nil {
		t.Fatal(err)
	}
	page, err := s.Events(ctx, EventQuery{Audit: true})
	if err != nil || len(page) != 1 || page[0].UnitID != u.ID || page[0].ID != ref.ID() {
		t.Fatalf("the line: %+v %d %v", page, ref.ID(), err)
	}
	if _, ok, err := s.HistoryUnit(ctx, u.ID); err != nil || !ok {
		t.Errorf("the unit the line names: %v %v", ok, err)
	}
}

// At most units.MaxDeletedUnits deleted units of an integration are kept for
// their log lines alone, the oldest deleted going first, with the unit of
// their lines; one that a command or an open warning names stays beside the
// bound (D33-A).
func TestDeletedUnitsAreBounded(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	i := integrationOnly(t, s)
	var made []Unit
	gone := func(key string, level int, command bool) Unit {
		t.Helper()
		u, _, err := s.PutUnit(ctx, i.ID, key, []byte(boilerDescription), 0)
		if err != nil {
			t.Fatal(err)
		}
		if command {
			if _, err := s.AddCommand(ctx, Command{UnitID: u.ID, Action: "unit.set"}); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := s.DeleteUnit(ctx, i.ID, key, 0, func(Unit) (Event, error) {
			return Event{Kind: "unit_line", Level: level, Data: json.RawMessage(`{}`), Visibility: VisibilityAudit}, nil
		}); err != nil {
			t.Fatal(err)
		}
		return u
	}
	commanded := gone("commanded", LevelInfo, true)
	alerted := gone("alerted", LevelWarn, false)
	settled := gone("settled", LevelWarn, false)
	if _, err := s.db.ExecContext(ctx, `UPDATE log SET settled_by_id = id WHERE unit_id = ?`, settled.ID); err != nil {
		t.Fatal(err)
	}
	for n := range units.MaxDeletedUnits {
		made = append(made, gone(fmt.Sprintf("u%d", n), LevelInfo, false))
	}
	// 33 of the plain ones: the settled one, the oldest, has gone
	kept := func(u Unit) bool {
		t.Helper()
		_, ok, err := s.HistoryUnit(ctx, u.ID)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if kept(settled) || !kept(commanded) || !kept(alerted) || !kept(made[0]) || rows(t, s, "units") != units.MaxDeletedUnits+2 {
		t.Fatalf("settled %v, commanded %v, alerted %v, the first of the rest %v, %d rows", kept(settled), kept(commanded), kept(alerted), kept(made[0]), rows(t, s, "units"))
	}
	if n := rows(t, s, "log WHERE unit_id IS NULL"); n != 1 {
		t.Errorf("%d lines without a unit, want the pruned one's", n)
	}
	last := gone("last", LevelInfo, false)
	if kept(made[0]) || !kept(made[1]) || !kept(last) {
		t.Error("the oldest did not go first")
	}
	// the other integration's own bound
	all, err := s.HistoryUnits(ctx, i.ID)
	if err != nil || len(all) != units.MaxDeletedUnits+2 {
		t.Fatalf("history units: %d %v", len(all), err)
	}
	for _, u := range all {
		if !u.Deleted || u.UUID == "" || u.IntegrationID != i.ID || len(u.Description.Fields) != 0 {
			t.Fatalf("a history unit: %+v", u)
		}
	}
	if none, err := s.HistoryUnits(ctx, i.ID+1); err != nil || len(none) != 0 {
		t.Errorf("another integration's: %v %v", none, err)
	}
	if every, err := s.HistoryUnits(ctx, 0); err != nil || len(every) != len(all) {
		t.Errorf("every integration's: %d %v", len(every), err)
	}
	if n, err := s.PruneUnits(ctx); err != nil || n != 0 {
		t.Errorf("a prune within the bound: %d %v", n, err)
	}
	// once settled, the alerted unit counts too
	if _, err := s.db.ExecContext(ctx, `UPDATE log SET settled_by_id = id WHERE unit_id = ?`, alerted.ID); err != nil {
		t.Fatal(err)
	}
	if n, err := s.PruneUnits(ctx); err != nil || n != 1 || kept(alerted) {
		t.Errorf("the settled alert's unit: %d %v", n, err)
	}
}
