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

// labelBox is an apartment box with two devices on its Cube, a custom
// role, and a label of every kind in two languages.
type labelBox struct {
	apartmentBox
	apartment Apartment
	role      Role
	in        []DeviceInput
	dev       Device
}

func newLabelBox(t *testing.T) labelBox {
	t.Helper()
	ctx := context.Background()
	b := labelBox{apartmentBox: newApartmentBox(t)}
	b.in = []DeviceInput{
		{Serial: "JEQ0000502", RFAddress: "0a0102", Type: "radiator_thermostat", Name: "Bad", RoomID: 1},
		{Serial: "JEQ0000503", RFAddress: "0a0103", Type: "radiator_thermostat", Name: "Flur", RoomID: 1},
	}
	if _, err := b.s.SyncDevices(ctx, b.cube.ID, "KEQ0000000", b.in); err != nil {
		t.Fatal(err)
	}
	b.dev = liveAt(t, b.s, b.cube.ID, "0a0102")
	var ok bool
	var err error
	if b.apartment, ok, err = b.s.Apartment(ctx, "casa"); err != nil || !ok {
		t.Fatalf("apartment: %v %v", ok, err)
	}
	if b.role, err = b.s.AddRole(ctx, Role{Key: "cleaner", Capabilities: []string{"read"}}, 0); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		kind LabelKind
		id   int64
	}{{LabelRoom, b.rooms[0].ID}, {LabelDevice, b.dev.ID}, {LabelApartment, b.apartment.ID}, {LabelRole, b.role.ID}} {
		for lang, label := range map[string]string{"": "Plain", "de": "Deutsch"} {
			if _, _, err := b.s.SetLabel(ctx, c.kind, c.id, lang, label, 0); err != nil {
				t.Fatalf("%s %s: %v", c.kind, lang, err)
			}
		}
	}
	return b
}

// A label is trimmed and checked, set again it changes in place, and
// deleted it is gone, also where it was never set.
func TestSetLabel(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newLabelBox(t)
	got, before, err := b.s.SetLabel(ctx, LabelRoom, b.rooms[0].ID, "fr", "  Salle  ", 0)
	if err != nil || got != "Salle" || before != "" {
		t.Fatalf("set: %q %q %v", got, before, err)
	}
	if got, before, err = b.s.SetLabel(ctx, LabelRoom, b.rooms[0].ID, "fr", "Chambre", 0); err != nil || got != "Chambre" || before != "Salle" {
		t.Fatalf("again: %q %q %v", got, before, err)
	}
	labels, err := b.s.Labels(ctx, LabelRoom, b.rooms[0].ID)
	if err != nil || len(labels) != 3 || labels["fr"] != "Chambre" || labels[""] != "Plain" {
		t.Fatalf("labels %v %v", labels, err)
	}
	for _, bad := range []string{"", "   ", strings.Repeat("a", MaxLabel+1), "a\nb", "a\x00b", "\xff"} {
		if _, _, err := b.s.SetLabel(ctx, LabelRoom, b.rooms[0].ID, "de", bad, 0); !errors.Is(err, ErrBadLabel) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if _, _, err := b.s.SetLabel(ctx, LabelRoom, b.rooms[0].ID, strings.Repeat("a", MaxLabel), "x", 0); !errors.Is(err, ErrBadLabelLanguage) {
		t.Errorf("a language: %v", err)
	}
	if _, _, err := b.s.SetLabel(ctx, LabelRoom, b.rooms[0].ID, "de", strings.Repeat("ä", MaxLabel/2), 0); err != nil {
		t.Errorf("64 bytes: %v", err)
	}
	if _, _, err := b.s.SetLabel(ctx, LabelRoom, 9999, "de", "x", 0); !errors.Is(err, ErrNoLabelTarget) {
		t.Errorf("no target: %v", err)
	}
	if was, err := b.s.DeleteLabel(ctx, LabelRoom, b.rooms[0].ID, "fr", 0); err != nil || was != "Chambre" {
		t.Fatalf("delete: %q %v", was, err)
	}
	if was, err := b.s.DeleteLabel(ctx, LabelRoom, b.rooms[0].ID, "fr", 0); err != nil || was != "" {
		t.Fatalf("delete again: %q %v", was, err)
	}
	// set again after a delete: a row of its own
	if _, _, err := b.s.SetLabel(ctx, LabelRoom, b.rooms[0].ID, "fr", "Neu", 0); err != nil {
		t.Fatal(err)
	}
	if labels, _ = b.s.Labels(ctx, LabelRoom, b.rooms[0].ID); labels["fr"] != "Neu" {
		t.Fatalf("after a delete %v", labels)
	}
}

// The language is unique per target: no two live rows hold it.
func TestLabelUnique(t *testing.T) {
	t.Parallel()
	b := newLabelBox(t)
	_, err := b.s.db.Exec(`INSERT INTO room_labels (uuid, target_id, language, label, created_at, updated_at) VALUES ('x', ?, 'de', 'twice', '', '')`, b.rooms[0].ID)
	if err == nil || !strings.Contains(err.Error(), "UNIQUE") {
		t.Fatalf("a second de label: %v", err)
	}
	_, err = b.s.db.Exec(`INSERT INTO room_labels (uuid, target_id, language, label, created_at, updated_at) VALUES ('y', ?, 'xx', 'no', '', '')`, b.rooms[0].ID)
	if err == nil {
		t.Fatal("a language outside the six was stored")
	}
}

// A label goes with its target's row, and stays while the target is
// marked removed, which no read shows.
func TestLabelCascadeAndRemoved(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newLabelBox(t)
	count := func(table string) int { return rows(t, b.s, table) }
	for _, tb := range []string{"room_labels", "device_labels", "apartment_labels", "role_labels"} {
		if count(tb) != 2 {
			t.Fatalf("%s: %d rows", tb, count(tb))
		}
	}
	// a target marked removed keeps its labels, and no read shows them
	if _, err := b.s.DeleteApartment(ctx, "casa", 0); err != nil {
		t.Fatal(err)
	}
	if count("apartment_labels") != 2 {
		t.Fatal("a removed apartment lost its labels")
	}
	if l, err := b.s.Labels(ctx, LabelApartment, b.apartment.ID); err != nil || len(l) != 0 {
		t.Fatalf("a removed apartment's labels: %v %v", l, err)
	}
	if tab, err := b.s.LabelTable(ctx, LabelApartment); err != nil || len(tab.ByKey) != 0 {
		t.Fatalf("the table: %v %v", tab, err)
	}
	if _, _, err := b.s.SetLabel(ctx, LabelApartment, b.apartment.ID, "de", "x", 0); !errors.Is(err, ErrNoLabelTarget) {
		t.Fatalf("a removed apartment takes a label: %v", err)
	}
	// a hard delete of the row takes the labels with it (a restore's way)
	for table, target := range map[string]string{"room_labels": "rooms", "device_labels": "devices", "apartment_labels": "apartments", "role_labels": "roles"} {
		if _, err := b.s.db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
			t.Fatal(err)
		}
		if _, err := b.s.db.Exec(`DELETE FROM ` + target + ` WHERE id IN (SELECT target_id FROM ` + table + `)`); err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		if n := count(table); n != 0 {
			t.Errorf("%s: %d rows are left after their target's delete", table, n)
		}
	}
}

// LabelTable keys a room by its uuid, a device by its life's, an apartment
// by its uuid and a role by its key.
func TestLabelTable(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newLabelBox(t)
	for kind, key := range map[LabelKind]string{LabelRoom: b.rooms[0].UUID, LabelDevice: b.dev.UUID, LabelApartment: b.apartment.UUID, LabelRole: "cleaner"} {
		tab, err := b.s.LabelTable(ctx, kind)
		if err != nil || len(tab.ByKey) != 1 || len(tab.ByID) != 1 || tab.ByKey[key][""] != "Plain" || tab.ByKey[key]["de"] != "Deutsch" {
			t.Errorf("%s: %v %v", kind, tab, err)
		}
	}
}

// A new life of a device starts with its last life's labels, by a move
// answered new, by a re-pairing answered new, and by the return of a
// replaced device; a revival reads the revived life's through merged_into.
func TestDeviceLabelsFollowTheLife(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newLabelBox(t)
	want := map[string]string{"": "Plain", "de": "Deutsch"}
	// a move answered new
	nd, err := b.s.NewLifeOnMove(ctx, b.dev.ID, b.rooms[0].ID, b.rooms[1].ID)
	if err != nil {
		t.Fatal(err)
	}
	if l, _ := b.s.Labels(ctx, LabelDevice, nd.ID); !maps.Equal(l, want) {
		t.Fatalf("after a move: %v", l)
	}
	// the new life's label is its own: the ended life's stays
	if _, _, err := b.s.SetLabel(ctx, LabelDevice, nd.ID, "de", "Anders", 0); err != nil {
		t.Fatal(err)
	}
	if l, _ := b.s.Labels(ctx, LabelDevice, b.dev.ID); l["de"] != "Deutsch" {
		t.Fatalf("the old life: %v", l)
	}
	// a re-pairing: forgotten and seen again, a provisional life answered new
	prov := repaired(t, b.s, b.cube.ID, b.in, 0)
	if l, _ := b.s.Labels(ctx, LabelDevice, prov.ID); l["de"] != "Anders" || l[""] != "Plain" {
		t.Fatalf("after a re-pairing: %v", l)
	}
	if _, err := b.s.AnswerNewLife(ctx, prov.ID); err != nil {
		t.Fatal(err)
	}
	if l, _ := b.s.Labels(ctx, LabelDevice, prov.ID); l["de"] != "Anders" {
		t.Fatalf("answered new: %v", l)
	}
}

// A revival: the provisional life's uuid reads the revived life's labels,
// the revived life's own after the merge.
func TestDeviceLabelsOfARevival(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newLabelBox(t)
	prov := repaired(t, b.s, b.cube.ID, b.in, 0)
	// the copy is on the provisional row; change the old life's label
	// meanwhile, as a client of another box would
	if _, _, err := b.s.SetLabel(ctx, LabelDevice, b.dev.ID, "it", "Alt", 0); err != nil {
		t.Fatal(err)
	}
	// a label set on the provisional life meanwhile goes with the revival
	if _, _, err := b.s.SetLabel(ctx, LabelDevice, prov.ID, "fr", "Provisoire", 0); err != nil {
		t.Fatal(err)
	}
	revived, err := b.s.ReviveLife(ctx, prov.ID, b.dev.Life)
	if err != nil {
		t.Fatal(err)
	}
	if l, _ := b.s.Labels(ctx, LabelDevice, revived.ID); l["fr"] != "Provisoire" {
		t.Fatalf("the revived life's labels: %v", l)
	}
	tab, err := b.s.LabelTable(ctx, LabelDevice)
	if err != nil {
		t.Fatal(err)
	}
	if tab.ByKey[revived.UUID]["it"] != "Alt" || tab.ByKey[prov.UUID]["it"] != "Alt" || tab.ByID[prov.ID]["it"] != "Alt" {
		t.Fatalf("the revived life and its merged row: %v", tab)
	}
	if revived.UUID == prov.UUID {
		t.Fatal("the merged row has the revived life's uuid")
	}
}

// A replacement copies the predecessor's labels onto the successor, over
// its own, where the link asks for it; a plain link copies none.
func TestSetReplacesCopiesLabels(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newLabelBox(t)
	succ := liveAt(t, b.s, b.cube.ID, "0a0103")
	if _, _, err := b.s.SetLabel(ctx, LabelDevice, succ.ID, "de", "Eigen", 0); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.s.SetLabel(ctx, LabelDevice, succ.ID, "fr", "Mien", 0); err != nil {
		t.Fatal(err)
	}
	// a link without the copy
	if _, err := b.s.CheckReplaces(ctx, succ.ID, b.dev.UUID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.s.SetReplaces(ctx, succ.ID, b.dev.UUID, ReplaceEnd{As: ReplacedRoom0, KeepRoom: true}); err != nil {
		t.Fatal(err)
	}
	if l, _ := b.s.Labels(ctx, LabelDevice, succ.ID); l["de"] != "Eigen" || l[""] != "" {
		t.Fatalf("a link without the copy: %v", l)
	}
	// the run's link: a second successor
	b2 := newLabelBox(t)
	succ2 := liveAt(t, b2.s, b2.cube.ID, "0a0103")
	if _, _, err := b2.s.SetLabel(ctx, LabelDevice, succ2.ID, "de", "Eigen", 0); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b2.s.SetLabel(ctx, LabelDevice, succ2.ID, "fr", "Mien", 0); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b2.s.SetReplaces(ctx, succ2.ID, b2.dev.UUID, ReplaceEnd{As: ReplacedRoom0, KeepRoom: true, Labels: true}); err != nil {
		t.Fatal(err)
	}
	l, _ := b2.s.Labels(ctx, LabelDevice, succ2.ID)
	// the successor takes the predecessor's whole set: its own, in a
	// language the predecessor lacks, goes
	if !maps.Equal(l, map[string]string{"": "Plain", "de": "Deutsch"}) {
		t.Fatalf("the run's link: %v", l)
	}
}

// A replaced device that returns starts a life with none of the labels
// the replacement gave away (D24.5).
func TestReplacedDeviceReturnsWithoutLabels(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newLabelBox(t)
	succ := liveAt(t, b.s, b.cube.ID, "0a0103")
	if _, _, err := b.s.SetReplaces(ctx, succ.ID, b.dev.UUID, ReplaceEnd{As: ReplacedRemove, Labels: true}); err != nil {
		t.Fatal(err)
	}
	if l, _ := b.s.Labels(ctx, LabelDevice, succ.ID); !maps.Equal(l, map[string]string{"": "Plain", "de": "Deutsch"}) {
		t.Fatalf("the successor: %v", l)
	}
	if _, err := b.s.SyncDevices(ctx, b.cube.ID, "KEQ0000000", b.in[1:]); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.SyncDevices(ctx, b.cube.ID, "KEQ0000000", b.in); err != nil {
		t.Fatal(err)
	}
	back := liveAt(t, b.s, b.cube.ID, "0a0102")
	if back.ID == b.dev.ID {
		t.Fatalf("the replaced life was revived: %+v", back)
	}
	if l, _ := b.s.Labels(ctx, LabelDevice, back.ID); len(l) != 0 {
		t.Fatalf("the returned device's labels: %v", l)
	}
}

// A restore of each scope takes its labels back, and takes away those the
// backup lacks.
func TestRestoreLabels(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newLabelBox(t)
	from := backupDir(t, b.s)
	// changed since the backup, in every kind
	for _, c := range []struct {
		kind LabelKind
		id   int64
	}{{LabelRoom, b.rooms[0].ID}, {LabelDevice, b.dev.ID}, {LabelApartment, b.apartment.ID}, {LabelRole, b.role.ID}} {
		if _, _, err := b.s.SetLabel(ctx, c.kind, c.id, "de", "Geändert", 0); err != nil {
			t.Fatal(err)
		}
		if _, _, err := b.s.SetLabel(ctx, c.kind, c.id, "it", "Nuovo", 0); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		scope string
		kinds []LabelKind
		ids   []int64
	}{
		{ScopeCubes, []LabelKind{LabelRoom, LabelDevice}, []int64{b.rooms[0].ID, b.dev.ID}},
		{ScopeApartments, []LabelKind{LabelApartment}, []int64{b.apartment.ID}},
		{ScopeUsers, []LabelKind{LabelRole}, []int64{b.role.ID}},
	} {
		rep, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{c.scope}, Source: from, TakeKey: c.scope == ScopeUsers})
		if err != nil {
			t.Fatalf("%s: %v %+v", c.scope, err, rep.Missing)
		}
		for i, kind := range c.kinds {
			tab, err := b.s.LabelTable(ctx, kind)
			if err != nil {
				t.Fatal(err)
			}
			if len(tab.ByKey) != 1 {
				t.Fatalf("%s after %s: %v", kind, c.scope, tab)
			}
			for key, l := range tab.ByKey {
				if !maps.Equal(l, map[string]string{"": "Plain", "de": "Deutsch"}) {
					t.Errorf("%s %s after a restore of %s: %v", kind, key, c.scope, l)
				}
			}
			_ = c.ids[i]
		}
	}
	var fk int
	if err := b.s.db.QueryRow(`SELECT count(*) FROM pragma_foreign_key_check`).Scan(&fk); err != nil || fk != 0 {
		t.Errorf("%d references to missing rows %v", fk, err)
	}
}

// Migration 0303 is additive, and its down part drops the four tables,
// taking the file back to 302; a binary for 202 to 302 reads the file.
func TestAdditiveMigration0303Labels(t *testing.T) {
	t.Parallel()
	at := formatTime(fixedClock()())
	additiveMigration(t, 302, 303, "0303_labels", func(ctx context.Context, db *sql.DB) {
		exec := func(q string, args ...any) {
			t.Helper()
			if _, err := db.ExecContext(ctx, q, args...); err != nil {
				t.Fatal(err)
			}
		}
		exec(`INSERT INTO apartments (uuid, key, name, time_zone, created_at, updated_at, origin) VALUES (?, 'a1', 'First', '', ?, ?, '')`, newUUID(), at, at)
		exec(`INSERT INTO apartment_labels (uuid, target_id, language, label, created_at, updated_at) SELECT ?, id, 'de', 'Erste', ?, ? FROM apartments`, newUUID(), at, at)
	}, []string{"room_labels", "device_labels", "apartment_labels", "role_labels"}, 202)
}
