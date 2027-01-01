// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"
)

// The scope of a user (scope.go; AP Apartments v1.4, Block 9, part 9a),
// read with the store's clock, which the tests move. The box is the
// apartments' (apartments_test.go): bob and carol are guests, anna the
// owner, "casa" holds room 1 of the Cube, and the box's clock stands at
// hour(0).

// scopeBox is an apartmentBox with the manager mia, a second apartment
// "villa" that holds room 2, and a log the store's Warn lines go to.
type scopeBox struct {
	apartmentBox
	log *bytes.Buffer
}

func newScopeBox(t *testing.T) scopeBox { return newScopeBoxAt(t, apartmentDay) }

// newScopeBoxAt is newScopeBox with the clock at day.
func newScopeBoxAt(t *testing.T, day time.Time) scopeBox {
	t.Helper()
	ctx := context.Background()
	b := scopeBox{apartmentBox: newApartmentBoxAt(t, day), log: &bytes.Buffer{}}
	b.s.log = slog.New(slog.NewTextHandler(b.log, nil))
	if _, err := b.s.AddUser(ctx, User{Name: "mia", Role: RoleManager}, "", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.AddApartment(ctx, Apartment{Key: "villa", Name: "Villa"}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.AddApartmentRoom(ctx, "villa", b.rooms[1].UUID, 0); err != nil {
		t.Fatal(err)
	}
	return b
}

func (b scopeBox) user(t *testing.T, name string) User {
	t.Helper()
	u, ok, err := b.s.User(context.Background(), name)
	if err != nil || !ok {
		t.Fatalf("user %s: %v %v", name, ok, err)
	}
	return u
}

// scope is the effective scope of the user now, at the store's clock.
func (b scopeBox) scope(t *testing.T, name string) *Scope {
	t.Helper()
	sc, err := b.s.ScopeOf(context.Background(), b.user(t, name), b.s.Now())
	if err != nil {
		t.Fatalf("scope of %s: %v", name, err)
	}
	return sc
}

// make adds a user made by the user maker, as the server's handler does.
func (b scopeBox) make(t *testing.T, name, role, maker string) User {
	t.Helper()
	u, err := b.s.AddUser(context.Background(), User{Name: name, Role: role}, "", b.user(t, maker).ID)
	if err != nil {
		t.Fatalf("make %s: %v", name, err)
	}
	return u
}

func (b scopeBox) stay(t *testing.T, apt, user, starts, ends string) Stay {
	t.Helper()
	st, err := b.s.AddStay(context.Background(), apt, user, starts, ends, 0)
	if err != nil {
		t.Fatalf("stay of %s in %s: %v", user, apt, err)
	}
	return st
}

func (b scopeBox) bounds(t *testing.T, name string) []string {
	t.Helper()
	rows, err := b.s.db.Query(`SELECT room_uuid FROM user_bounds WHERE user_id = ? ORDER BY room_uuid`, b.user(t, name).ID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

// names are a scope's rooms as "1" and "2", the Cube's room numbers.
func (b scopeBox) names(sc *Scope) string {
	if sc == nil {
		return "nil"
	}
	var parts []string
	for _, r := range sc.Rooms {
		switch r {
		case b.rooms[0].UUID:
			parts = append(parts, "1")
		case b.rooms[1].UUID:
			parts = append(parts, "2")
		default:
			parts = append(parts, "?"+r)
		}
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func wantRooms(t *testing.T, b scopeBox, who string, sc *Scope, want string) {
	t.Helper()
	if got := b.names(sc); got != want {
		t.Errorf("%s: rooms %s, want %s", who, got, want)
	}
}

// The clock rows of the plan's table: what the own scope holds at each
// kind of stay, with its next start or end, and where it applies at all.
func TestScopeOwnByTheClock(t *testing.T) {
	t.Parallel()
	type stay struct{ starts, ends string }
	cases := []struct {
		name    string
		role    string
		stays   []stay
		advance time.Duration
		want    string // the rooms, "nil" for no scope
		has     bool
		until   int // the hour of the next start or end; -1 for none
	}{
		{"a guest role with no row", RoleGuest, nil, 0, "{}", false, -1},
		{"another role with no row", RoleManager, nil, 0, "nil", false, -1},
		{"a past stay only", RoleManager, []stay{{lh(-1), lh(2)}}, 3 * time.Hour, "{}", true, -1},
		{"a past stay only, a guest", RoleGuest, []stay{{lh(-1), lh(2)}}, 3 * time.Hour, "{}", true, -1},
		{"a future stay only", RoleManager, []stay{{lh(5), lh(8)}}, 0, "{}", true, 5},
		{"a gap between two stays", RoleManager, []stay{{lh(-1), lh(2)}, {lh(5), lh(8)}}, 3 * time.Hour, "{}", true, 5},
		{"a stay and the next stay joined", RoleManager, []stay{{lh(-1), lh(2)}, {lh(2), lh(8)}}, 0, "{1}", true, 2},
		{"an open end", RoleManager, []stay{{lh(-1), ""}}, 0, "{1}", true, -1},
		{"a stay ending exactly now", RoleManager, []stay{{lh(-1), lh(2)}}, 2 * time.Hour, "{}", true, -1},
		{"a stay ending a minute from now", RoleManager, []stay{{lh(-1), lh(2)}}, 2*time.Hour - time.Minute, "{1}", true, 2},
		{"a stay starting exactly now", RoleManager, []stay{{lh(2), lh(5)}}, 2 * time.Hour, "{1}", true, 5},
		{"always", RoleManager, []stay{{"", ""}}, 0, "{1}", true, -1},
		{"an end only", RoleManager, []stay{{"", lh(5)}}, 0, "{1}", true, 5},
		{"a current stay with its end", RoleManager, []stay{{lh(-1), lh(4)}}, 0, "{1}", true, 4},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			b := newScopeBox(t)
			if _, err := b.s.AddUser(context.Background(), User{Name: "zed", Role: c.role}, "", 0); err != nil {
				t.Fatal(err)
			}
			for _, st := range c.stays {
				b.stay(t, "casa", "zed", st.starts, st.ends)
			}
			b.clock.Add(c.advance)
			sc := b.scope(t, "zed")
			wantRooms(t, b, c.name, sc, c.want)
			if c.want == "nil" {
				return
			}
			if sc.HasStays != c.has {
				t.Errorf("HasStays %v, want %v", sc.HasStays, c.has)
			}
			switch {
			case c.until < 0 && !sc.Until.IsZero():
				t.Errorf("Until %v, want none", sc.Until)
			case c.until >= 0 && !sc.Until.Equal(hour(c.until)):
				t.Errorf("Until %v, want %v", sc.Until, hour(c.until))
			}
		})
	}
}

// What the apartments contribute: one without rooms, one removed, a room
// that is lost, a room two apartments hold, and an apartment's own zone.
func TestScopeApartmentsAndRooms(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	if _, err := b.s.AddApartment(ctx, Apartment{Key: "empty", Name: "Empty"}, 0); err != nil {
		t.Fatal(err)
	}
	b.stay(t, "empty", "bob", lh(-1), "")
	sc := b.scope(t, "bob")
	if sc == nil || len(sc.Rooms) != 0 || len(sc.Apartments) != 1 || sc.Apartments[0].Key != "empty" || len(sc.Apartments[0].Rooms) != 0 {
		t.Fatalf("an apartment without rooms: %+v", sc)
	}

	// two apartments at once, a room in both once
	b.stay(t, "casa", "bob", lh(-1), "")
	b.stay(t, "villa", "bob", lh(-1), "")
	if _, err := b.s.AddApartmentRoom(ctx, "villa", b.rooms[0].UUID, 0); err != nil {
		t.Fatal(err)
	}
	sc = b.scope(t, "bob")
	wantRooms(t, b, "two apartments", sc, "{1,2}")
	var keys []string
	for _, a := range sc.Apartments {
		keys = append(keys, fmt.Sprintf("%s:%d", a.Key, len(a.Rooms)))
	}
	if got := strings.Join(keys, " "); got != "casa:1 empty:0 villa:2" {
		t.Errorf("the apartments with their rooms: %s", got)
	}

	// a lost room is no room of the scope
	if _, err := b.s.db.ExecContext(ctx, `UPDATE rooms SET deleted_at = ? WHERE uuid = ?`, formatTime(b.s.Now()), b.rooms[1].UUID); err != nil {
		t.Fatal(err)
	}
	wantRooms(t, b, "a lost room", b.scope(t, "bob"), "{1}")

	// a removed apartment's stay row scopes the user, with nothing in it
	if _, err := b.s.AddUser(ctx, User{Name: "ned", Role: RoleManager}, "", 0); err != nil {
		t.Fatal(err)
	}
	b.stay(t, "villa", "ned", lh(-1), "")
	if _, err := b.s.DeleteApartment(ctx, "villa", 0); err != nil {
		t.Fatal(err)
	}
	if sc := b.scope(t, "ned"); sc == nil || len(sc.Rooms) != 0 || len(sc.Apartments) != 0 || !sc.HasStays {
		t.Errorf("a removed apartment: %+v", sc)
	}
	wantRooms(t, b, "bob after villa went", b.scope(t, "bob"), "{1}")
}

// A stay's local times are read in the apartment's zone, not the server's
// (D51-E): the same texts are a stay now in one zone and a coming one in
// another.
func TestScopeReadsTheApartmentsZone(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	// the box's clock is 12:00 UTC, 21:00 in Tokyo
	if _, err := b.s.UpdateApartment(ctx, "casa", func(a *Apartment) error { a.TimeZone = "Asia/Tokyo"; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	b.stay(t, "casa", "bob", "2026-12-01T20:00", "2026-12-01T22:00")
	b.stay(t, "villa", "carol", "2026-12-01T20:00", "2026-12-01T22:00") // UTC: begins in 8 hours
	sc := b.scope(t, "bob")
	wantRooms(t, b, "bob in Tokyo", sc, "{1}")
	if want := time.Date(2026, 12, 1, 13, 0, 0, 0, time.UTC); !sc.Until.Equal(want) {
		t.Errorf("Until %v, want %v", sc.Until, want)
	}
	if a := sc.Apartments[0]; a.TimeZone != "Asia/Tokyo" || a.Zone == nil {
		t.Errorf("the apartment's zone: %+v", a)
	}
	sc = b.scope(t, "carol")
	wantRooms(t, b, "carol in UTC", sc, "{}")
	if !sc.Until.Equal(hour(8)) {
		t.Errorf("carol's Until %v, want %v", sc.Until, hour(8))
	}
}

// The bound: a user made by a scoped user is limited to the maker's scope
// (P4), by the intersection with its own.
func TestScopeBound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	b.stay(t, "casa", "bob", lh(-1), "")
	dave := b.make(t, "dave", RoleManager, "bob")
	if !dave.BoundByMaker || dave.InvitedBy != b.user(t, "bob").ID {
		t.Fatalf("dave: %+v", dave)
	}
	// no stay of its own: the maker's rooms, and the apartment that holds them
	sc := b.scope(t, "dave")
	wantRooms(t, b, "dave bound alone", sc, "{1}")
	if len(sc.Apartments) != 1 || sc.Apartments[0].Key != "casa" || sc.HasStays {
		t.Errorf("dave's apartments: %+v", sc)
	}

	// an own stay somewhere else: the intersection is empty, and still a scope
	b.stay(t, "villa", "dave", lh(-1), "")
	sc = b.scope(t, "dave")
	wantRooms(t, b, "an empty intersection", sc, "{}")
	if len(sc.Apartments) != 0 || !sc.HasStays {
		t.Errorf("an empty intersection: %+v", sc)
	}
	// an own stay where the maker is: the room of both
	b.stay(t, "casa", "dave", lh(-1), "")
	wantRooms(t, b, "an own stay in the maker's apartment", b.scope(t, "dave"), "{1}")

	// the maker's stay ends: the users it made have none, and nothing is copied
	bobStay := b.stayRows(t, "bob")[0]
	if _, deleted, err := b.s.EndStay(ctx, "casa", "bob", bobStay, false, 0); err != nil || deleted {
		t.Fatalf("end bob's stay: %v %v", err, deleted)
	}
	b.clock.Add(time.Hour)
	wantRooms(t, b, "bob out of its stay", b.scope(t, "bob"), "{}")
	wantRooms(t, b, "dave, the maker out of its stay", b.scope(t, "dave"), "{}")
	if got := b.bounds(t, "dave"); len(got) != 0 {
		t.Errorf("a copy written by time: %v", got)
	}
	// and back: a maker put into an apartment again widens its users' bound
	b.stay(t, "villa", "bob", lh(1), "")
	wantRooms(t, b, "bob put into villa", b.scope(t, "bob"), "{2}")
	wantRooms(t, b, "dave follows the maker's new scope", b.scope(t, "dave"), "{2}")
}

// stayRows are the uuids of the user's stays that are not deleted.
func (b scopeBox) stayRows(t *testing.T, name string) []string {
	t.Helper()
	rows, err := b.s.db.Query(`SELECT uuid FROM apartment_users WHERE user_uuid = ? AND deleted_at IS NULL ORDER BY created_at, uuid`, b.user(t, name).UUID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		out = append(out, id)
	}
	return out
}

// A manager that was unscoped when it made users bounds none of them
// (P4), and a stay put to it afterwards bounds none either.
func TestScopeNoBoundForAnUnscopedMaker(t *testing.T) {
	t.Parallel()
	b := newScopeBox(t)
	erik := b.make(t, "erik", RoleManager, "mia")
	if erik.BoundByMaker {
		t.Fatalf("made by an unscoped maker: %+v", erik)
	}
	if sc := b.scope(t, "erik"); sc != nil {
		t.Fatalf("erik: %+v", sc)
	}
	b.stay(t, "casa", "mia", lh(-1), "")
	if sc := b.scope(t, "mia"); sc == nil {
		t.Fatal("mia, put into an apartment, is unscoped")
	}
	if sc := b.scope(t, "erik"); sc != nil {
		t.Errorf("a manager put into an apartment after making users bounds them: %+v", sc)
	}
	// a user made by it now is bound
	if fay := b.make(t, "fay", RoleManager, "mia"); !fay.BoundByMaker {
		t.Errorf("fay: %+v", fay)
	}
	// by nobody (the command line): not bound
	if u, err := b.s.AddUser(context.Background(), User{Name: "gus", Role: RoleManager}, "", 0); err != nil || u.BoundByMaker {
		t.Errorf("by the command line: %+v %v", u, err)
	}
}

// The copy (Q1): a maker removed in a stay writes its scope at that moment
// into user_bounds for the users it bounds, in the same transaction.
func TestScopeCopyWhenTheMakerIsRemoved(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	b.stay(t, "casa", "bob", lh(-1), lh(30))
	b.make(t, "dave", RoleManager, "bob")
	b.make(t, "ella", RoleManager, "dave") // made by a bound user: its chain is two links
	wantRooms(t, b, "ella while bob is in casa", b.scope(t, "ella"), "{1}")
	if err := b.s.DeleteUser(ctx, "bob", 0); err != nil {
		t.Fatal(err)
	}
	// the copy of dave's scope only: ella's follows dave's, which reads its copy
	if got := b.bounds(t, "dave"); len(got) != 1 || got[0] != b.rooms[0].UUID {
		t.Errorf("dave's copy: %v", got)
	}
	if got := b.bounds(t, "ella"); len(got) != 0 {
		t.Errorf("ella's copy: %v", got)
	}
	wantRooms(t, b, "dave after bob went", b.scope(t, "dave"), "{1}")
	wantRooms(t, b, "ella after bob went", b.scope(t, "ella"), "{1}")
	// time does not change a copy
	b.clock.Add(100 * time.Hour)
	wantRooms(t, b, "dave, much later", b.scope(t, "dave"), "{1}")
	// a room gone since is ignored
	if _, err := b.s.db.ExecContext(ctx, `UPDATE rooms SET deleted_at = ? WHERE uuid = ?`, formatTime(b.s.Now()), b.rooms[0].UUID); err != nil {
		t.Fatal(err)
	}
	wantRooms(t, b, "dave, the room gone", b.scope(t, "dave"), "{}")

	// a maker removed in a gap, between two stays: the copy is the empty set
	c := newScopeBox(t)
	c.stay(t, "casa", "carol", lh(-1), lh(2))
	c.stay(t, "casa", "carol", lh(5), lh(8))
	c.make(t, "dave", RoleManager, "carol")
	c.clock.Add(3 * time.Hour)
	if err := c.s.DeleteUser(ctx, "carol", 0); err != nil {
		t.Fatal(err)
	}
	if got := c.bounds(t, "dave"); len(got) != 0 {
		t.Errorf("a copy made in a gap: %v", got)
	}
	c.clock.Add(3 * time.Hour) // carol's second stay would hold now
	wantRooms(t, c, "dave, the maker removed in a gap", c.scope(t, "dave"), "{}")

	// a maker that was never scoped has nothing to copy
	d := newScopeBox(t)
	d.make(t, "dave", RoleManager, "mia")
	if err := d.s.DeleteUser(ctx, "mia", 0); err != nil {
		t.Fatal(err)
	}
	if sc := d.scope(t, "dave"); sc != nil {
		t.Errorf("dave, bound by nobody: %+v", sc)
	}
}

// The last stay row of a maker goes, which is D56-A's case: the maker stays
// scoped through its sticky flag, so no copy is written and the users it
// bounds follow it to the empty set; the copy is written when the flag is
// cleared and the maker has no scope left. A maker without the flag, as a
// file that was written before it, copies at the last row, as Q1 says.
func TestScopeCopyWhenTheLastRowGoes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// with the flag
	b := newScopeBox(t)
	b.stay(t, "casa", "mia", lh(0), "") // current, begun this minute: ending it deletes it
	b.make(t, "dave", RoleManager, "mia")
	wantRooms(t, b, "dave", b.scope(t, "dave"), "{1}")
	if _, deleted, err := b.s.EndStay(ctx, "casa", "mia", b.stayRows(t, "mia")[0], false, 0); err != nil || !deleted {
		t.Fatalf("end: %v %v", err, deleted)
	}
	if n := len(b.stayRows(t, "mia")); n != 0 {
		t.Fatalf("mia has %d rows", n)
	}
	if sc := b.scope(t, "mia"); sc == nil || len(sc.Rooms) != 0 {
		t.Fatalf("mia out of her last row stays scoped, with the empty set: %+v", sc)
	}
	if got := b.bounds(t, "dave"); len(got) != 0 {
		t.Errorf("a copy while the maker is still scoped: %v", got)
	}
	wantRooms(t, b, "dave follows mia to the empty set", b.scope(t, "dave"), "{}")
	// the flag cleared: mia is unscoped, and dave has the copy of her last scope, the empty set
	mia, err := b.s.ClearScoped(ctx, "mia", 0, nil)
	if err != nil || mia.Scoped {
		t.Fatalf("clear: %+v %v", mia, err)
	}
	if sc := b.scope(t, "mia"); sc != nil {
		t.Errorf("mia, the flag cleared: %+v", sc)
	}
	wantRooms(t, b, "dave after the flag is cleared", b.scope(t, "dave"), "{}")

	// a maker without the flag (a file from before it, a row the flag missed)
	c := newScopeBox(t)
	c.stay(t, "casa", "mia", lh(0), "")
	c.make(t, "dave", RoleManager, "mia")
	if _, err := c.s.db.ExecContext(ctx, `UPDATE users SET scoped = 0 WHERE name = 'mia'`); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.s.EndStay(ctx, "casa", "mia", c.stayRows(t, "mia")[0], false, 0); err != nil {
		t.Fatal(err)
	}
	if sc := c.scope(t, "mia"); sc != nil {
		t.Fatalf("mia without the flag and without a row: %+v", sc)
	}
	if got := c.bounds(t, "dave"); len(got) != 1 || got[0] != c.rooms[0].UUID {
		t.Errorf("the copy at the last row: %v", got)
	}
	wantRooms(t, c, "dave keeps mia's last scope", c.scope(t, "dave"), "{1}")
	// mia back in an apartment: dave follows her again, the copy lies unused
	c.stay(t, "villa", "mia", lh(0), "")
	wantRooms(t, c, "dave follows mia's new scope", c.scope(t, "dave"), "{2}")

	// a stay that ends, as time passes, writes nothing; a row that is not the
	// last writes nothing
	d := newScopeBox(t)
	d.stay(t, "casa", "mia", lh(-1), lh(2))
	coming := d.stay(t, "villa", "mia", lh(5), lh(8))
	d.make(t, "dave", RoleManager, "mia")
	if _, err := d.s.db.ExecContext(ctx, `UPDATE users SET scoped = 0 WHERE name = 'mia'`); err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.s.EndStay(ctx, "villa", "mia", coming.ID, false, 0); err != nil {
		t.Fatal(err)
	}
	if got := d.bounds(t, "dave"); len(got) != 0 {
		t.Errorf("a copy written with a row left: %v", got)
	}
}

// D56-A: the first stay row sets the flag; no purge of rows takes it; only
// ClearScoped does, and it does not unscope a user a row or a guest role
// still scopes.
func TestScopeSticky(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	if b.user(t, "mia").Scoped {
		t.Fatal("flagged before any stay")
	}
	st := b.stay(t, "casa", "mia", lh(-1), lh(2))
	if !b.user(t, "mia").Scoped {
		t.Fatal("the first row does not set the flag")
	}
	// a row that goes by a purge, one that a restore of the apartments removes
	b.clock.Add(3 * time.Hour)
	if _, deleted, err := b.s.EndStay(ctx, "casa", "mia", st.ID, true, 0); err != nil || !deleted {
		t.Fatalf("purge: %v %v", err, deleted)
	}
	sc := b.scope(t, "mia")
	if sc == nil || len(sc.Rooms) != 0 || sc.HasStays {
		t.Fatalf("a purged last row: %+v", sc)
	}
	if _, err := b.s.db.ExecContext(ctx, `DELETE FROM apartment_users`); err != nil {
		t.Fatal(err)
	}
	if b.scope(t, "mia") == nil {
		t.Fatal("rows gone by SQL: unscoped")
	}
	// cleared by the call alone
	if u, err := b.s.ClearScoped(ctx, "mia", 0, nil); err != nil || u.Scoped {
		t.Fatalf("clear: %+v %v", u, err)
	}
	if sc := b.scope(t, "mia"); sc != nil {
		t.Errorf("cleared: %+v", sc)
	}
	// where a row or the guest flag scopes the user, the call clears the flag and no more
	b.stay(t, "casa", "mia", lh(-1), "")
	if _, err := b.s.ClearScoped(ctx, "mia", 0, nil); err != nil || b.scope(t, "mia") == nil {
		t.Errorf("a row scopes mia still: %v", err)
	}
	if _, err := b.s.ClearScoped(ctx, "bob", 0, nil); err != nil || b.scope(t, "bob") == nil {
		t.Errorf("a guest role scopes bob still: %v", err)
	}
	if _, err := b.s.ClearScoped(ctx, "nobody", 0, nil); !errors.Is(err, ErrNoUser) {
		t.Errorf("clear nobody: %v", err)
	}
}

// The chain is cut at MaxScopeDepth links: a user is refused beyond it where
// it is made, and found beyond it (a restore can build one, and a cycle) it
// has the empty set, with a Warn.
func TestScopeChainDepth(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	b.stay(t, "casa", "bob", lh(-1), "")
	prev := "bob"
	for i := 1; i <= MaxScopeDepth; i++ {
		name := fmt.Sprintf("u%d", i)
		b.make(t, name, RoleManager, prev)
		prev = name
	}
	wantRooms(t, b, "the 8th link", b.scope(t, prev), "{1}")
	_, err := b.s.AddUser(ctx, User{Name: "u9", Role: RoleManager}, "", b.user(t, prev).ID)
	if !errors.Is(err, ErrScopeChainTooDeep) {
		t.Fatalf("a 9th link: %v", err)
	}
	if _, ok, _ := b.s.User(ctx, "u9"); ok {
		t.Error("the refused user was written")
	}

	// found beyond the cap: the 9th link by SQL, as a restore could leave it
	if _, err := b.s.AddUser(ctx, User{Name: "u9", Role: RoleManager}, "", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.db.ExecContext(ctx, `UPDATE users SET invited_by = ?, bound_by_maker = 1 WHERE name = 'u9'`, b.user(t, prev).ID); err != nil {
		t.Fatal(err)
	}
	wantRooms(t, b, "the 9th link", b.scope(t, "u9"), "{}")
	if !strings.Contains(b.log.String(), "level=WARN") || !strings.Contains(b.log.String(), "deeper than the cap") {
		t.Errorf("no Warn for the depth cap: %q", b.log.String())
	}

	// the longest chain a scope follows: u9 under u7 is 8 links
	if _, err := b.s.db.ExecContext(ctx, `UPDATE users SET invited_by = (SELECT id FROM users WHERE name = 'u7') WHERE name = 'u9'`); err != nil {
		t.Fatal(err)
	}
	wantRooms(t, b, "u9 under u7: 8 links", b.scope(t, "u9"), "{1}")

	// a cycle
	b.log.Reset()
	if _, err := b.s.db.ExecContext(ctx, `UPDATE users SET invited_by = (SELECT id FROM users WHERE name = 'u2'), bound_by_maker = 1 WHERE name = 'u1'`); err != nil {
		t.Fatal(err)
	}
	wantRooms(t, b, "a cycle", b.scope(t, "u2"), "{}")
	if !strings.Contains(b.log.String(), "cycle") {
		t.Errorf("no Warn for a cycle: %q", b.log.String())
	}
	// a maker that is not recorded
	b.log.Reset()
	if _, err := b.s.db.ExecContext(ctx, `UPDATE users SET invited_by = NULL, bound_by_maker = 1 WHERE name = 'u9'`); err != nil {
		t.Fatal(err)
	}
	wantRooms(t, b, "no maker", b.scope(t, "u9"), "{}")
	if !strings.Contains(b.log.String(), "level=WARN") {
		t.Errorf("no Warn for a missing maker: %q", b.log.String())
	}
}

// A maker that is disabled or expired still bounds the users it made: the
// bound follows rows, not the account's state.
func TestScopeBoundIgnoresTheMakersAccount(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	b.stay(t, "casa", "bob", lh(-1), "")
	b.make(t, "dave", RoleManager, "bob")
	if _, err := b.s.UpdateUser(ctx, "bob", func(u *User) error { u.Disabled = true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	wantRooms(t, b, "dave, the maker disabled", b.scope(t, "dave"), "{1}")
	if _, err := b.s.UpdateUser(ctx, "bob", func(u *User) error { u.Disabled = false; u.ExpiresAt = hour(-1); return nil }, 0); err != nil {
		t.Fatal(err)
	}
	if !b.user(t, "bob").Expired(b.s.Now()) {
		t.Fatal("bob is not expired")
	}
	wantRooms(t, b, "dave, the maker expired", b.scope(t, "dave"), "{1}")
}

// A removed user has the empty set, never none; one that is not in the file
// is an error.
func TestScopeOfARemovedUser(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	mia := b.user(t, "mia")
	if err := b.s.DeleteUser(ctx, "mia", 0); err != nil {
		t.Fatal(err)
	}
	sc, err := b.s.ScopeOf(ctx, mia, b.s.Now())
	if err != nil || sc == nil || len(sc.Rooms) != 0 {
		t.Errorf("a removed user: %+v %v", sc, err)
	}
	if _, err := b.s.ScopeOf(ctx, User{ID: 99999}, b.s.Now()); !errors.Is(err, ErrNoUser) {
		t.Errorf("an unknown user: %v", err)
	}
	var nilScope *Scope
	if !nilScope.Reaches(b.rooms[0].UUID) {
		t.Error("an unscoped user reaches no room")
	}
	if (&Scope{}).Reaches(b.rooms[0].UUID) {
		t.Error("an empty scope reaches a room")
	}
}

// The guest flag is stored on the role: the built-in guest has it, without
// the capability guests (Q3); owner and integration refuse it, in the
// store's writes and in the schema.
func TestRoleGuestFlag(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	roles, err := s.Roles(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range roles {
		if want := r.Key == RoleGuest; r.Guest != want {
			t.Errorf("role %s: guest %v", r.Key, r.Guest)
		}
		if r.Key == RoleGuest {
			for _, c := range r.Capabilities {
				if c == "guests" {
					t.Error("the built-in guest holds guests")
				}
			}
		}
	}
	if _, err := s.AddRole(ctx, Role{Key: "owner", Guest: true}, 0); !errors.Is(err, ErrGuestFlag) {
		t.Errorf("a guest owner: %v", err)
	}
	if _, err := s.AddRole(ctx, Role{Key: "integration", Guest: true}, 0); !errors.Is(err, ErrGuestFlag) {
		t.Errorf("a guest integration: %v", err)
	}
	for _, key := range []string{RoleOwner, RoleIntegration} {
		if _, err := s.db.ExecContext(ctx, `UPDATE roles SET guest = 1 WHERE key = ?`, key); err == nil {
			t.Errorf("the schema lets %s be a guest role", key)
		}
	}
	// a created role may carry it, and UpdateRole keeps and changes it
	r, err := s.AddRole(ctx, Role{Key: "visitor", Guest: true, Capabilities: []string{"read"}}, 0)
	if err != nil || !r.Guest {
		t.Fatalf("visitor: %+v %v", r, err)
	}
	if r, err = s.UpdateRole(ctx, "visitor", func(r *Role) error { r.Name = "Visitor"; return nil }, 0); err != nil || !r.Guest {
		t.Errorf("a rename keeps the flag: %+v %v", r, err)
	}
	if r, err = s.UpdateRole(ctx, "visitor", func(r *Role) error { r.Guest = false; return nil }, 0); err != nil || r.Guest {
		t.Errorf("the flag cleared: %+v %v", r, err)
	}
	// a user of a guest role is scoped, the empty set, with no row
	if _, err := s.AddRole(ctx, Role{Key: "visiting", Guest: true}, 0); err != nil {
		t.Fatal(err)
	}
	u, err := s.AddUser(ctx, User{Name: "vera", Role: "visiting"}, "", 0)
	if err != nil || !u.GuestRole {
		t.Fatalf("vera: %+v %v", u, err)
	}
	if sc, err := s.ScopeOf(ctx, u, s.Now()); err != nil || sc == nil || len(sc.Rooms) != 0 {
		t.Errorf("a guest role with no row: %+v %v", sc, err)
	}
}

// A user made by a removed maker is refused: a removed maker makes no one,
// and writes nothing.
func TestScopeNoUserMadeByARemovedMaker(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	b.stay(t, "casa", "mia", lh(-1), "")
	mia := b.user(t, "mia")
	if err := b.s.DeleteUser(ctx, "mia", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.AddUser(ctx, User{Name: "zed", Role: RoleManager}, "", mia.ID); !errors.Is(err, ErrNoUser) {
		t.Errorf("made by a removed maker: %v", err)
	}
	if _, ok, _ := b.s.User(ctx, "zed"); ok {
		t.Error("the refused user was written")
	}
}

// The chain is counted as the scope reads it: a link to a removed maker is
// the last, since the read goes on with its copy.
func TestScopeChainStopsAtARemovedMaker(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	b.stay(t, "casa", "bob", lh(-1), "")
	prev := "bob"
	for i := 1; i <= MaxScopeDepth; i++ {
		name := fmt.Sprintf("u%d", i)
		b.make(t, name, RoleManager, prev)
		prev = name
	}
	if _, err := b.s.AddUser(ctx, User{Name: "late", Role: RoleManager}, "", b.user(t, prev).ID); !errors.Is(err, ErrScopeChainTooDeep) {
		t.Fatalf("a 9th link: %v", err)
	}
	if err := b.s.DeleteUser(ctx, "u4", 0); err != nil {
		t.Fatal(err)
	}
	z := b.make(t, "z", RoleManager, prev)
	if !z.BoundByMaker {
		t.Fatalf("z: %+v", z)
	}
	wantRooms(t, b, "z behind a removed maker", b.scope(t, "z"), "{1}")
}

// What ClearScoped writes is load-bearing: a maker's copy from its flagless
// last row goes stale once it is put into an apartment again, and clearing
// its flag replaces it with its scope then, the empty set.
func TestScopeClearScopedReplacesTheCopy(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	b.stay(t, "casa", "mia", lh(0), "")
	b.make(t, "dave", RoleManager, "mia")
	if _, err := b.s.db.ExecContext(ctx, `UPDATE users SET scoped = 0 WHERE name = 'mia'`); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.s.EndStay(ctx, "casa", "mia", b.stayRows(t, "mia")[0], false, 0); err != nil {
		t.Fatal(err)
	}
	if got := b.bounds(t, "dave"); len(got) != 1 {
		t.Fatalf("the copy of the last row: %v", got)
	}
	b.stay(t, "villa", "mia", lh(0), "")
	if _, deleted, err := b.s.EndStay(ctx, "villa", "mia", b.stayRows(t, "mia")[0], false, 0); err != nil || !deleted {
		t.Fatal(err, deleted)
	}
	wantRooms(t, b, "dave, mia flagged and empty", b.scope(t, "dave"), "{}")
	if _, err := b.s.ClearScoped(ctx, "mia", 0, nil); err != nil {
		t.Fatal(err)
	}
	if got := b.bounds(t, "dave"); len(got) != 0 {
		t.Errorf("the stale copy stays: %v", got)
	}
	wantRooms(t, b, "dave after ClearScoped", b.scope(t, "dave"), "{}")
}

// An error is never unscoped: a scope that cannot be read is an error and
// no scope, whatever the cause.
func TestScopeErrorsAreErrors(t *testing.T) {
	t.Parallel()
	b := newScopeBox(t)
	b.stay(t, "casa", "bob", lh(-1), "")
	bob := b.user(t, "bob")
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if sc, err := b.s.ScopeOf(cancelled, bob, b.s.Now()); err == nil || sc != nil {
		t.Errorf("a cancelled context: %+v %v", sc, err)
	}
	if sc, err := b.s.ScopeOf(context.Background(), User{ID: 99999}, b.s.Now()); !errors.Is(err, ErrNoUser) || sc != nil {
		t.Errorf("an unknown user: %+v %v", sc, err)
	}
	if err := b.s.db.Close(); err != nil {
		t.Fatal(err)
	}
	if sc, err := b.s.ScopeOf(context.Background(), bob, b.s.Now()); err == nil || sc != nil {
		t.Errorf("a closed store: %+v %v", sc, err)
	}
}

// The next change of a bound user is the maker's too, and the Warn of a cut
// chain comes once per user and cause.
func TestScopeUntilAcrossTheChainAndWarnOnce(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	b.stay(t, "casa", "bob", lh(-1), lh(4))
	b.make(t, "dave", RoleManager, "bob")
	if sc := b.scope(t, "dave"); !sc.Until.Equal(hour(4)) {
		t.Errorf("dave's Until %v, want the maker's end %v", sc.Until, hour(4))
	}
	b.stay(t, "casa", "dave", lh(-1), lh(2)) // its own end comes first
	if sc := b.scope(t, "dave"); !sc.Until.Equal(hour(2)) {
		t.Errorf("dave's Until %v, want its own end %v", sc.Until, hour(2))
	}
	if _, err := b.s.db.ExecContext(ctx, `UPDATE users SET invited_by = NULL WHERE name = 'dave'`); err != nil {
		t.Fatal(err)
	}
	b.scope(t, "dave")
	b.scope(t, "dave")
	if n := strings.Count(b.log.String(), "level=WARN"); n != 1 {
		t.Errorf("%d Warn lines for one user and cause: %q", n, b.log.String())
	}
}

// A changeover of the apartment's zone: the stay's end is read in the zone's
// rule of that day, not as an offset of the day before (survey item 26).
func TestScopeAcrossADaylightSavingChange(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	// 2026-03-29 00:30 UTC is 01:30 in Zurich, an hour before the clocks go forward
	b := newScopeBoxAt(t, time.Date(2026, 3, 29, 0, 30, 0, 0, time.UTC))
	if _, err := b.s.UpdateApartment(ctx, "casa", func(a *Apartment) error { a.TimeZone = "Europe/Zurich"; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	b.stay(t, "casa", "bob", "2026-03-29T01:00", "2026-03-29T04:00")
	sc := b.scope(t, "bob")
	wantRooms(t, b, "bob over the change", sc, "{1}")
	if want := time.Date(2026, 3, 29, 2, 0, 0, 0, time.UTC); !sc.Until.Equal(want) {
		t.Errorf("Until %v, want %v (04:00 CEST)", sc.Until, want)
	}
	b.clock.Add(90 * time.Minute) // 02:00 UTC: the end
	wantRooms(t, b, "bob at the end", b.scope(t, "bob"), "{}")
}

// ClearBound frees a user of its maker's bound: the flag and the copy go in
// one write, and no copy is made in its place (AP Apartments v1.4, Block 9,
// part 9e).
func TestScopeClearBoundFreesTheUser(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	b.stay(t, "casa", "mia", lh(0), "")
	b.make(t, "dave", RoleManager, "mia")
	wantRooms(t, b, "dave bound", b.scope(t, "dave"), "{1}")
	if !b.user(t, "dave").BoundByMaker {
		t.Fatal("dave was made by a scoped maker and is not bound")
	}
	// the maker goes: dave holds a copy of its scope
	if err := b.s.DeleteUser(ctx, "mia", 0); err != nil {
		t.Fatal(err)
	}
	if got := b.bounds(t, "dave"); len(got) != 1 {
		t.Fatalf("copy: %v", got)
	}
	u, err := b.s.ClearBound(ctx, "dave", 0, nil)
	if err != nil || u.BoundByMaker {
		t.Fatalf("clear: %+v %v", u, err)
	}
	if got := b.bounds(t, "dave"); len(got) != 0 {
		t.Errorf("the copy stays after the bound is cleared: %v", got)
	}
	if sc := b.scope(t, "dave"); sc != nil {
		t.Errorf("dave, freed: %+v", sc)
	}
	// again is no change, and an unknown user is ErrNoUser
	if _, err := b.s.ClearBound(ctx, "dave", 0, nil); err != nil {
		t.Errorf("again: %v", err)
	}
	if _, err := b.s.ClearBound(ctx, "nobody", 0, nil); !errors.Is(err, ErrNoUser) {
		t.Errorf("unknown: %v", err)
	}
}

// ClearBound that ends a maker's scope writes the copy of its last scope for
// the users it bounds, as ClearScoped does (Q1): xman, made by a scoped
// maker and with no stay, is unscoped when freed, and yman, made by xman,
// keeps the rooms xman had.
func TestScopeClearBoundCopiesForTheUsersItBounds(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	b.stay(t, "casa", "mia", lh(0), "")
	b.make(t, "xman", RoleManager, "mia")
	b.make(t, "yman", RoleManager, "xman")
	wantRooms(t, b, "yman bound twice", b.scope(t, "yman"), "{1}")
	if _, err := b.s.ClearBound(ctx, "xman", 0, nil); err != nil {
		t.Fatal(err)
	}
	if sc := b.scope(t, "xman"); sc != nil {
		t.Errorf("xman, freed: %+v", sc)
	}
	if got := b.bounds(t, "yman"); len(got) != 1 || got[0] != b.rooms[0].UUID {
		t.Errorf("yman's copy: %v", got)
	}
	wantRooms(t, b, "yman after the copy", b.scope(t, "yman"), "{1}")
}
