// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// apartmentBox is a store whose clock the test moves, with a Cube of two
// rooms, two users and an apartment "casa" holding room 1.
type apartmentBox struct {
	s     *Store
	clock *testkit.Clock
	cube  Cube
	rooms []Room
}

var apartmentDay = time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)

func newApartmentBox(t *testing.T) apartmentBox { return newApartmentBoxAt(t, apartmentDay) }

// newApartmentBoxAt is newApartmentBox with the clock at day.
func newApartmentBoxAt(t *testing.T, day time.Time) apartmentBox {
	t.Helper()
	ctx := context.Background()
	clock := testkit.NewClock(day)
	s := openClockedAt(t, clock.Now)
	b := apartmentBox{s: s, clock: clock}
	var err error
	if _, err := s.AddUserOpaque(ctx, User{Name: "anna", Role: RoleOwner}, "anna's secret", 0); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"bob", "carol"} {
		if _, err := s.AddUser(ctx, User{Name: n, Role: RoleGuest}, n+"'s secret", 0); err != nil {
			t.Fatal(err)
		}
	}
	if b.cube, err = s.AddCube(ctx, Cube{Serial: "KEQ0000000", Configured: true, Name: "cube"}, 0); err != nil {
		t.Fatal(err)
	}
	if b.rooms, err = s.SyncRooms(ctx, b.cube.ID, []uint8{1, 2}); err != nil {
		t.Fatal(err)
	}
	// the box's zone is UTC, so that a local text is the hour's own (the
	// zones are tested in zones_test.go)
	if err := s.SetSetting(ctx, TimeZoneKey, "UTC"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddApartment(ctx, Apartment{Key: "casa", Name: "Casa"}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddApartmentRoom(ctx, "casa", b.rooms[0].UUID, 0); err != nil {
		t.Fatal(err)
	}
	return b
}

func hour(h int) time.Time { return apartmentDay.Add(time.Duration(h) * time.Hour) }

// lh is the local date-time of hour(h) in the box's zone, UTC: how a stay
// holds it.
func lh(h int) string { return hour(h).Format(LocalLayout) }

// The key is lower case letters, digits, _ and -, unique among the live
// apartments; a removed one's key is free again; the uuid names it too.
func TestApartmentKeys(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newApartmentBox(t)
	for _, bad := range []string{"", "1a", "a b", "A!", "this_key_is_much_longer_than_thirty_two_bytes"} {
		if _, err := b.s.AddApartment(ctx, Apartment{Key: bad}, 0); !errors.Is(err, ErrBadApartment) {
			t.Errorf("key %q: %v", bad, err)
		}
	}
	if _, err := b.s.AddApartment(ctx, Apartment{Key: " CASA "}, 0); !errors.Is(err, ErrApartmentExists) {
		t.Errorf("a second casa: %v", err)
	}
	casa, ok, err := b.s.Apartment(ctx, "casa")
	if err != nil || !ok || casa.Name != "Casa" {
		t.Fatalf("casa %+v %v %v", casa, ok, err)
	}
	if byUUID, ok, _ := b.s.Apartment(ctx, casa.UUID); !ok || byUUID.Key != "casa" {
		t.Errorf("by uuid: %+v %v", byUUID, ok)
	}
	if _, err := b.s.AddApartment(ctx, Apartment{Key: "villa"}, 0); err != nil {
		t.Fatal(err)
	}
	// a key moves only onto a free one
	if _, err := b.s.UpdateApartment(ctx, "villa", func(a *Apartment) error { a.Key = "casa"; return nil }, 0); !errors.Is(err, ErrApartmentExists) {
		t.Errorf("a key taken: %v", err)
	}
	up, err := b.s.UpdateApartment(ctx, "villa", func(a *Apartment) error { a.Key, a.Name = "torre", "Torre"; return nil }, 0)
	if err != nil || up.Key != "torre" || up.Name != "Torre" || up.Version != 2 {
		t.Fatalf("update %+v %v", up, err)
	}
	if _, err := b.s.DeleteApartment(ctx, "torre", 0); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := b.s.Apartment(ctx, "torre"); ok {
		t.Error("a removed apartment is read")
	}
	if _, err := b.s.DeleteApartment(ctx, "torre", 0); !errors.Is(err, ErrNoApartment) {
		t.Errorf("removed twice: %v", err)
	}
	if _, err := b.s.AddApartment(ctx, Apartment{Key: "torre", Name: "New"}, 0); err != nil {
		t.Errorf("a removed key reused: %v", err)
	}
	list, err := b.s.Apartments(ctx)
	if err != nil || len(list) != 2 || list[0].Key != "casa" || list[1].Key != "torre" {
		t.Errorf("list %+v %v", list, err)
	}
}

// A room is held by uuid and must exist when put; a room gone since is
// shown as lost, and taking it out works.
func TestApartmentRooms(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newApartmentBox(t)
	if _, err := b.s.AddApartmentRoom(ctx, "casa", newUUID(), 0); !errors.Is(err, ErrNoRoom) {
		t.Errorf("a room that is none: %v", err)
	}
	if _, err := b.s.AddApartmentRoom(ctx, "nowhere", b.rooms[1].UUID, 0); !errors.Is(err, ErrNoApartment) {
		t.Errorf("an apartment that is none: %v", err)
	}
	a, err := b.s.AddApartmentRoom(ctx, "casa", b.rooms[1].UUID, 0)
	if err != nil || len(a.Rooms) != 2 || a.Rooms[0].Cube != "KEQ0000000" || a.Rooms[0].RoomID != 1 || a.Rooms[1].RoomID != 2 || a.LostRooms() != 0 {
		t.Fatalf("two rooms: %+v %v", a.Rooms, err)
	}
	// putting it again is no change
	again, err := b.s.AddApartmentRoom(ctx, "casa", b.rooms[1].UUID, 0)
	if err != nil || len(again.Rooms) != 2 || again.Version != a.Version {
		t.Errorf("again: %+v %v", again, err)
	}
	// room 2 leaves the Cube: the apartment keeps its row, shown lost, last
	if _, err := b.s.SyncRooms(ctx, b.cube.ID, []uint8{1}); err != nil {
		t.Fatal(err)
	}
	a, _, _ = b.s.Apartment(ctx, "casa")
	if len(a.Rooms) != 2 || a.LostRooms() != 1 || !a.Rooms[1].Lost || a.Rooms[1].RoomUUID != b.rooms[1].UUID || a.Rooms[1].Cube != "" || a.Rooms[0].Lost {
		t.Fatalf("a lost room: %+v", a.Rooms)
	}
	if a, err = b.s.RemoveApartmentRoom(ctx, "casa", b.rooms[1].UUID, 0); err != nil || len(a.Rooms) != 1 || a.LostRooms() != 0 {
		t.Fatalf("taking the lost one out: %+v %v", a.Rooms, err)
	}
	if _, err := b.s.RemoveApartmentRoom(ctx, "casa", b.rooms[1].UUID, 0); !errors.Is(err, ErrApartmentRoomMissing) {
		t.Errorf("out twice: %v", err)
	}
}

// The range of a stay: both null is always, a start only an open end, an
// end only runs from the row's creation, both is the interval, half-open.
func TestStayRange(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newApartmentBox(t)
	cases := []struct {
		name         string
		user         string
		starts, ends string
		state        string
		at           map[int]string // hours from the day, the state then
	}{
		{"both null is always", "bob", "", "", StayCurrent, map[int]string{-1000: StayCurrent, 0: StayCurrent, 1000: StayCurrent}},
		{"a start only is an open end", "carol", lh(5), "", StayComing, map[int]string{4: StayComing, 5: StayCurrent, 1000: StayCurrent}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st, err := b.s.AddStay(ctx, "casa", tc.user, tc.starts, tc.ends, 0)
			if err != nil {
				t.Fatal(err)
			}
			if got := b.s.State(st); got != tc.state {
				t.Errorf("%s, want %s", got, tc.state)
			}
			for h, want := range tc.at {
				if got := st.StateAt(hour(h)); got != want {
					t.Errorf("at %dh %s, want %s", h, got, want)
				}
			}
		})
	}
	// an end only runs from the row's creation until then
	// (anna is an owner: the store does not mind, the server does)
	st, err := b.s.AddStay(ctx, "casa", "anna", "", lh(3), 0)
	if err != nil {
		t.Fatal(err)
	}
	if st.StartsLocal != "" || st.EndsLocal != lh(3) || !st.CreatedAt.Equal(hour(0)) {
		t.Fatalf("an end only: %+v", st)
	}
	for h, want := range map[int]string{-1: StayComing, 0: StayCurrent, 2: StayCurrent, 3: StayPast, 4: StayPast} {
		if got := st.StateAt(hour(h)); got != want {
			t.Errorf("an end only: at %dh %s, want %s", h, got, want)
		}
	}
	// both: the interval, and a start not before its end is refused
	for _, d := range [][2]string{{lh(8), lh(8)}, {lh(9), lh(8)}} {
		if _, err := b.s.AddStay(ctx, "casa", "bob", d[0], d[1], 0); !errors.Is(err, ErrBadStay) {
			t.Errorf("%v: %v", d, err)
		}
	}
	// a stay over when it is made is refused, a start in the past is not
	if _, err := b.s.AddStay(ctx, "casa", "bob", lh(-5), lh(-1), 0); !errors.Is(err, ErrBadStay) {
		t.Errorf("a past stay: %v", err)
	}
	if _, err := b.s.AddStay(ctx, "casa", "bob", lh(-5), "", 0); err == nil || !errors.Is(err, ErrStayOverlap) {
		t.Errorf("bob is always there already: %v", err)
	}
	if _, err := b.s.AddStay(ctx, "nowhere", "bob", "", "", 0); !errors.Is(err, ErrNoApartment) {
		t.Errorf("no apartment: %v", err)
	}
	if _, err := b.s.AddStay(ctx, "casa", "nobody", "", "", 0); !errors.Is(err, ErrNoUser) {
		t.Errorf("no user: %v", err)
	}
	// a local date-time is YYYY-MM-DDTHH:MM, to the minute and with no zone
	for _, bad := range []string{"2026-12-24 15:00", "2026-12-24T15:00:00", "2026-12-24T15:00Z", "2026-12-24T15:00+01:00", "2026-12-24", "2026-13-24T15:00", "tomorrow"} {
		if _, err := b.s.AddStay(ctx, "casa", "anna", bad, "", 0); !errors.Is(err, ErrBadStay) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	other, err := b.s.AddStay(ctx, "casa", "anna", "2026-12-24T15:00", " 2026-12-26T11:00 ", 0)
	if err != nil || other.StartsLocal != "2026-12-24T15:00" || other.EndsLocal != "2026-12-26T11:00" {
		t.Errorf("kept as %+v %v", other, err)
	}
}

// Stays of one user in one apartment may not overlap; one that begins
// where another ends does not; another user's, or another apartment's, do
// not count; a change of a stay is checked against the others, not itself.
func TestStayOverlap(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newApartmentBox(t)
	if _, err := b.s.AddApartment(ctx, Apartment{Key: "villa"}, 0); err != nil {
		t.Fatal(err)
	}
	first, err := b.s.AddStay(ctx, "casa", "bob", lh(10), lh(20), 0)
	if err != nil {
		t.Fatal(err)
	}
	for name, d := range map[string][2]string{
		"inside":           {lh(12), lh(14)},
		"across its end":   {lh(19), lh(30)},
		"across its start": {lh(5), lh(11)},
		"around it":        {lh(5), lh(30)},
		"an open end":      {lh(15), ""},
		"an end only":      {"", lh(30)},
		"always":           {"", ""},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := b.s.AddStay(ctx, "casa", "bob", d[0], d[1], 0); !errors.Is(err, ErrStayOverlap) {
				t.Errorf("%v", err)
			}
		})
	}
	// back to back, either way round, and past its end
	if _, err := b.s.AddStay(ctx, "casa", "bob", lh(20), lh(25), 0); err != nil {
		t.Errorf("begins where the first ends: %v", err)
	}
	if _, err := b.s.AddStay(ctx, "casa", "bob", lh(5), lh(10), 0); err != nil {
		t.Errorf("ends where the first begins: %v", err)
	}
	if _, err := b.s.AddStay(ctx, "casa", "bob", lh(26), "", 0); err != nil {
		t.Errorf("an open end after them all: %v", err)
	}
	if _, err := b.s.AddStay(ctx, "casa", "bob", lh(40), lh(41), 0); !errors.Is(err, ErrStayOverlap) {
		t.Errorf("inside the open end: %v", err)
	}
	// another user, another apartment
	if _, err := b.s.AddStay(ctx, "casa", "carol", lh(10), lh(20), 0); err != nil {
		t.Errorf("another user: %v", err)
	}
	if _, err := b.s.AddStay(ctx, "villa", "bob", lh(10), lh(20), 0); err != nil {
		t.Errorf("another apartment: %v", err)
	}
	// a stay changed is not its own overlap, and is checked against the rest
	if _, err := b.s.SetStay(ctx, "casa", "bob", first.ID, lh(11), lh(19), 0); err != nil {
		t.Errorf("shorter: %v", err)
	}
	if _, err := b.s.SetStay(ctx, "casa", "bob", first.ID, lh(10), lh(21), 0); !errors.Is(err, ErrStayOverlap) {
		t.Errorf("into the next: %v", err)
	}
	// a deleted stay overlaps nothing
	if _, deleted, err := b.s.EndStay(ctx, "casa", "bob", first.ID, false, 0); err != nil || !deleted {
		t.Fatalf("a coming stay: %v %v", deleted, err)
	}
	if _, err := b.s.AddStay(ctx, "casa", "bob", lh(12), lh(14), 0); err != nil {
		t.Errorf("where a deleted one was: %v", err)
	}
}

// A stay changes by PUT while it is not over: its dates are replaced, both.
func TestStaySet(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newApartmentBox(t)
	st, err := b.s.AddStay(ctx, "casa", "bob", lh(2), lh(6), 0)
	if err != nil {
		t.Fatal(err)
	}
	st, err = b.s.SetStay(ctx, "casa", "bob", st.ID, lh(3), "", 0)
	if err != nil || st.StartsLocal != lh(3) || st.EndsLocal != "" || st.Version != 2 {
		t.Fatalf("set: %+v %v", st, err)
	}
	if _, err := b.s.SetStay(ctx, "casa", "bob", st.ID, lh(8), lh(4), 0); !errors.Is(err, ErrBadStay) {
		t.Errorf("a start after its end: %v", err)
	}
	if _, err := b.s.SetStay(ctx, "casa", "bob", st.ID, lh(3), lh(-1), 0); !errors.Is(err, ErrBadStay) {
		t.Errorf("an end in the past: %v", err)
	}
	if _, err := b.s.SetStay(ctx, "casa", "carol", st.ID, lh(3), lh(6), 0); !errors.Is(err, ErrNoStay) {
		t.Errorf("another user's stay: %v", err)
	}
	if _, err := b.s.SetStay(ctx, "villa", "bob", st.ID, lh(3), lh(6), 0); !errors.Is(err, ErrNoApartment) {
		t.Errorf("another apartment: %v", err)
	}
	if _, err := b.s.SetStay(ctx, "casa", "bob", newUUID(), lh(3), lh(6), 0); !errors.Is(err, ErrNoStay) {
		t.Errorf("a stay that is none: %v", err)
	}
	// a stay that is over is not changed, and the clock makes it so
	if st, err = b.s.SetStay(ctx, "casa", "bob", st.ID, lh(3), lh(9), 0); err != nil {
		t.Fatal(err)
	}
	b.clock.Add(10 * time.Hour)
	if _, err := b.s.SetStay(ctx, "casa", "bob", st.ID, lh(3), lh(20), 0); !errors.Is(err, ErrStayPast) {
		t.Errorf("a past stay: %v", err)
	}
}

// Ending a stay: a current one gets its end at now, a coming one goes, a
// past one stays and only a purge deletes it.
func TestStayEnding(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newApartmentBox(t)
	current, err := b.s.AddStay(ctx, "casa", "bob", lh(-2), "", 0)
	if err != nil {
		t.Fatal(err)
	}
	coming, err := b.s.AddStay(ctx, "casa", "carol", lh(5), lh(9), 0)
	if err != nil {
		t.Fatal(err)
	}
	ended, deleted, err := b.s.EndStay(ctx, "casa", "bob", current.ID, false, 0)
	if err != nil || deleted || ended.EndsLocal != lh(0) || ended.StartsLocal != lh(-2) || b.s.State(ended) != StayPast {
		t.Fatalf("ending a current stay: %+v %v %v", ended, deleted, err)
	}
	if _, deleted, err := b.s.EndStay(ctx, "casa", "carol", coming.ID, false, 0); err != nil || !deleted {
		t.Fatalf("ending a coming stay: %v %v", deleted, err)
	}
	if _, err := b.s.SetStay(ctx, "casa", "carol", coming.ID, lh(5), lh(9), 0); !errors.Is(err, ErrNoStay) {
		t.Errorf("the coming stay is gone: %v", err)
	}
	// the past one stays, listed, with its dates, and is no overlap for a new one
	a, _, _ := b.s.Apartment(ctx, "casa")
	if len(a.Stays) != 1 || a.Stays[0].ID != current.ID || a.Stays[0].User != "bob" || b.s.State(a.Stays[0]) != StayPast {
		t.Fatalf("the stays: %+v", a.Stays)
	}
	if _, _, err := b.s.EndStay(ctx, "casa", "bob", current.ID, false, 0); !errors.Is(err, ErrStayPast) {
		t.Errorf("a past stay ended: %v", err)
	}
	if _, err := b.s.AddStay(ctx, "casa", "bob", lh(1), "", 0); err != nil {
		t.Errorf("a new stay after the past one: %v", err)
	}
	if _, deleted, err := b.s.EndStay(ctx, "casa", "bob", current.ID, true, 0); err != nil || !deleted {
		t.Fatalf("a purge: %v %v", deleted, err)
	}
	if a, _, _ = b.s.Apartment(ctx, "casa"); len(a.Stays) != 1 {
		t.Errorf("after the purge: %+v", a.Stays)
	}
	// a stay that begins at this instant is no stay once ended
	now, err := b.s.AddStay(ctx, "casa", "carol", lh(0), "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, deleted, err := b.s.EndStay(ctx, "casa", "carol", now.ID, false, 0); err != nil || !deleted {
		t.Errorf("ended where it began: %v %v", deleted, err)
	}
	// an "always" stay and an end only, made now: ended at once, each is
	// deleted too, as an end at its start would be no stay
	always, err := b.s.AddStay(ctx, "casa", "carol", "", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, deleted, err := b.s.EndStay(ctx, "casa", "carol", always.ID, false, 0); err != nil || !deleted {
		t.Errorf("an always stay, ended where it was made: %v %v", deleted, err)
	}
	only, err := b.s.AddStay(ctx, "casa", "carol", "", lh(4), 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, deleted, err := b.s.EndStay(ctx, "casa", "carol", only.ID, false, 0); err != nil || !deleted {
		t.Errorf("an end only, ended where it was made: %v %v", deleted, err)
	}
	// ended later, it keeps the stay it was until the end
	later, err := b.s.AddStay(ctx, "casa", "carol", "", lh(4), 0)
	if err != nil {
		t.Fatal(err)
	}
	b.clock.Add(time.Hour)
	if st, deleted, err := b.s.EndStay(ctx, "casa", "carol", later.ID, false, 0); err != nil || deleted || st.EndsLocal != lh(1) {
		t.Errorf("an end only, ended later: %+v %v %v", st, deleted, err)
	}
}

// A removed apartment's stays keep their dates; a removed user's stay is
// shown lost and counts for nobody.
func TestStaysOfRemovedThings(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newApartmentBox(t)
	st, err := b.s.AddStay(ctx, "casa", "bob", lh(-1), lh(5), 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.AddStay(ctx, "casa", "carol", lh(-1), lh(5), 0); err != nil {
		t.Fatal(err)
	}
	list, _ := b.s.Apartments(ctx)
	if len(list) != 1 || list[0].Current != 2 || list[0].Coming != 0 {
		t.Fatalf("counted: %+v", list)
	}
	if err := b.s.DeleteUser(ctx, "carol", 0); err != nil {
		t.Fatal(err)
	}
	a, _, _ := b.s.Apartment(ctx, "casa")
	lost := 0
	for _, s := range a.Stays {
		if s.UserLost {
			lost++
			if s.User != "" || s.UserUUID == "" || s.StartsLocal == "" || s.EndsLocal == "" {
				t.Errorf("a lost user's stay: %+v", s)
			}
		}
	}
	if lost != 1 || len(a.Stays) != 2 {
		t.Errorf("stays %+v", a.Stays)
	}
	if list, _ = b.s.Apartments(ctx); list[0].Current != 1 {
		t.Errorf("a lost user's stay counts: %+v", list[0])
	}
	if _, err := b.s.DeleteApartment(ctx, "casa", 0); err != nil {
		t.Fatal(err)
	}
	var starts, ends string
	var deletedAt *string
	if err := b.s.db.QueryRow(`SELECT starts_local, ends_local, deleted_at FROM apartment_users WHERE uuid = ?`, st.ID).Scan(&starts, &ends, &deletedAt); err != nil {
		t.Fatal(err)
	}
	if starts != lh(-1) || ends != lh(5) || deletedAt != nil {
		t.Errorf("the stay of a removed apartment: %s %s %v", starts, ends, deletedAt)
	}
}
