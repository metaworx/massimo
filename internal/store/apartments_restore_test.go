// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"testing"

	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// restoreApartments puts an apartment with a room and three stays into a
// box and takes its backup: bob's coming, carol's current with an open
// end, and one with both dates that is over once the clock has moved on.
func restoreApartments(t *testing.T) (apartmentBox, string, []Stay) {
	t.Helper()
	ctx := context.Background()
	b := newApartmentBox(t)
	var stays []Stay
	// the apartment has a zone of its own, which a restore carries as it
	// carries the dates
	if _, err := b.s.UpdateApartment(ctx, "casa", func(a *Apartment) error { a.TimeZone = "Europe/Zurich"; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	for _, sp := range []struct {
		user         string
		starts, ends string
	}{{"bob", lh(48), lh(72)}, {"carol", lh(-24), ""}, {"anna", lh(1), lh(5)}} {
		st, err := b.s.AddStay(ctx, "casa", sp.user, sp.starts, sp.ends, 0)
		if err != nil {
			t.Fatal(err)
		}
		stays = append(stays, st)
	}
	return b, backupDir(t, b.s), stays
}

// staysByID are the stays of an apartment, by uuid: what a stay keeps through a restore.
func staysByID(t *testing.T, s *Store, ref string) map[string]Stay {
	t.Helper()
	a, ok, err := s.Apartment(context.Background(), ref)
	if err != nil || !ok {
		t.Fatalf("apartment %s: %v %v", ref, ok, err)
	}
	out := map[string]Stay{}
	for _, st := range a.Stays {
		out[st.ID] = st
	}
	return out
}

// A restore of apartments alone takes the apartments, their rooms and
// their stays with their dates back, and takes away what the backup lacks.
func TestRestoreApartmentsKeepsTheDates(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b, from, stays := restoreApartments(t)
	// changed since: the dates, a room, the apartment's name, a new apartment, a removed one
	if _, err := b.s.SetStay(ctx, "casa", "bob", stays[0].ID, lh(50), lh(60), 0); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.s.EndStay(ctx, "casa", "carol", stays[1].ID, false, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.RemoveApartmentRoom(ctx, "casa", b.rooms[0].UUID, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.UpdateApartment(ctx, "casa", func(a *Apartment) error { a.Name, a.TimeZone = "Changed", "Asia/Tokyo"; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.AddApartment(ctx, Apartment{Key: "villa"}, 0); err != nil {
		t.Fatal(err)
	}
	rep, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeApartments}, Source: from})
	if err != nil {
		t.Fatalf("restore: %v %+v", err, rep)
	}
	casa, ok, _ := b.s.Apartment(ctx, "casa")
	if !ok || casa.Name != "Casa" || casa.TimeZone != "Europe/Zurich" || casa.ZoneSource != ZoneSourceApartment || len(casa.Rooms) != 1 || casa.Rooms[0].RoomUUID != b.rooms[0].UUID || casa.Rooms[0].Lost {
		t.Fatalf("casa: %+v", casa)
	}
	got := staysByID(t, b.s, "casa")
	if len(got) != 3 {
		t.Fatalf("stays %+v", got)
	}
	for _, want := range stays {
		st, ok := got[want.ID]
		if !ok || st.StartsLocal != want.StartsLocal || st.EndsLocal != want.EndsLocal || st.User != want.User || st.UserUUID != want.UserUUID {
			t.Errorf("stay %s: %+v, want %+v", want.User, st, want)
		}
	}
	if _, ok, _ := b.s.Apartment(ctx, "villa"); ok {
		t.Error("an apartment the backup lacks came through")
	}
	var fk int
	if err := b.s.db.QueryRow(`SELECT count(*) FROM pragma_foreign_key_check`).Scan(&fk); err != nil || fk != 0 {
		t.Errorf("%d references to missing rows %v", fk, err)
	}
}

// A restore of the Cubes leaves the memberships: a room it takes away
// stays held and is shown lost, and the dates stay.
func TestRestoreCubesLeavesTheRooms(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b, from, stays := restoreApartments(t)
	// the Cube's last rules travel with its row, a discovery column's way
	was := ZoneRules{Winter: cube.TimeZoneRule{Name: "CET", Month: 10, Weekday: 0, Hour: 3, OffsetSeconds: 3600}, Summer: cube.TimeZoneRule{Name: "CEST", Month: 3, Weekday: 0, Hour: 2, OffsetSeconds: 7200}}
	if _, err := b.s.NoteCubeZone(ctx, b.cube.Serial, was); err != nil {
		t.Fatal(err)
	}
	from = backupDir(t, b.s)
	if _, err := b.s.NoteCubeZone(ctx, b.cube.Serial, ZoneRules{}); err != nil {
		t.Fatal(err)
	}
	rooms, err := b.s.SyncRooms(ctx, b.cube.ID, []uint8{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.AddApartmentRoom(ctx, "casa", rooms[2].UUID, 0); err != nil {
		t.Fatal(err)
	}
	if rep, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeCubes}, Source: from}); err != nil {
		t.Fatalf("restore: %v %+v", err, rep)
	}
	if got, ok, err := b.s.CubeZoneRules(ctx, b.cube.Serial); err != nil || !ok || got != was {
		t.Errorf("the Cube's rules after a restore of the Cubes: %+v %v %v", got, ok, err)
	}
	casa, _, _ := b.s.Apartment(ctx, "casa")
	if len(casa.Rooms) != 2 || casa.Rooms[0].Lost || casa.Rooms[0].RoomUUID != b.rooms[0].UUID || !casa.Rooms[1].Lost || casa.Rooms[1].RoomUUID != rooms[2].UUID || casa.LostRooms() != 1 {
		t.Fatalf("the rooms after a restore of the Cubes: %+v", casa.Rooms)
	}
	got := staysByID(t, b.s, "casa")
	for _, want := range stays {
		if st := got[want.ID]; st.StartsLocal != want.StartsLocal || st.EndsLocal != want.EndsLocal || st.UserLost {
			t.Errorf("stay %s: %+v", want.User, st)
		}
	}
}

// A restore of the users leaves the memberships: a user it takes away
// leaves a stay that is shown lost, with its dates.
func TestRestoreUsersLeavesTheStays(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b, from, stays := restoreApartments(t)
	if _, err := b.s.AddUser(ctx, User{Name: "dave", Role: RoleGuest}, "dave's secret", 0); err != nil {
		t.Fatal(err)
	}
	dave, err := b.s.AddStay(ctx, "casa", "dave", lh(10), lh(20), 0)
	if err != nil {
		t.Fatal(err)
	}
	if rep, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: from}); err != nil {
		t.Fatalf("restore: %v %+v", err, rep)
	}
	got := staysByID(t, b.s, "casa")
	if len(got) != 4 {
		t.Fatalf("stays %+v", got)
	}
	if st := got[dave.ID]; !st.UserLost || st.User != "" || st.UserUUID != dave.UserUUID || st.StartsLocal != lh(10) || st.EndsLocal != lh(20) {
		t.Errorf("the stay of the user that went: %+v", st)
	}
	for _, want := range stays {
		if st := got[want.ID]; st.UserLost || st.User != want.User || st.StartsLocal != want.StartsLocal {
			t.Errorf("stay %s: %+v", want.User, st)
		}
	}
}
