// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"
)

// The log a scoped user reads (logscope.go; AP Apartments v1.5, Block 12):
// the windows of its stays, applied by the events query, and the device
// lives (R4, S3). The box is the apartments' (apartments_test.go): bob and
// carol are guests, "casa" holds room 1, "villa" room 2; the clock stands
// at hour(0) and is moved to hours with at.

// logBox is a scopeBox with a device in room 1.
type logBox struct {
	scopeBox
	dev Device
}

func newLogBox(t *testing.T) logBox {
	t.Helper()
	b := logBox{scopeBox: newScopeBox(t)}
	in := []DeviceInput{{Serial: "JEQ0000502", RFAddress: "0a0102", Type: "radiator_thermostat", Name: "Bad", RoomID: 1}}
	if _, err := b.s.SyncDevices(context.Background(), b.cube.ID, b.cube.Serial, in); err != nil {
		t.Fatal(err)
	}
	d, ok, err := b.s.DeviceByRF(context.Background(), b.cube.ID, "0a0102")
	if err != nil || !ok {
		t.Fatalf("the device: %v %v", ok, err)
	}
	b.dev = d
	return b
}

// at moves the box's clock to hour(h).
func (b scopeBox) at(h int) { b.clock.Add(hour(h).Sub(b.clock.Now())) }

// row writes a row of the log at time at, of room (a rooms.id, 0 for none)
// and device (a devices.id, 0 for none), named by its message.
func (b scopeBox) row(t *testing.T, at time.Time, room, device int64, message string) {
	t.Helper()
	e := Event{CubeID: b.cube.ID, Time: at, Kind: "state", Source: "device", Level: LevelInfo, Device: "0a0102", Serial: "JEQ0000502",
		RoomID: room, DeviceID: device, Data: []byte(fmt.Sprintf(`{"message": %q}`, message))}
	if err := b.s.InsertEvent(context.Background(), e); err != nil {
		t.Fatal(err)
	}
}

// read is the messages of the rows the user reads, in id order, from the
// windows of the user over the rooms of its scope now.
func (b scopeBox) read(t *testing.T, name string) []string {
	t.Helper()
	ctx := context.Background()
	u := b.user(t, name)
	sc, err := b.s.ScopeOf(ctx, u, b.s.Now())
	if err != nil || sc == nil {
		t.Fatalf("scope of %s: %v %v", name, sc, err)
	}
	ws, err := b.s.LogWindows(ctx, u, b.s.Now(), sc.Rooms)
	if err != nil {
		t.Fatal(err)
	}
	return b.messages(t, EventQuery{CubeIDs: LogWindowsCubes(ws), Windows: ws, Forward: true, Limit: 100})
}

func (b scopeBox) messages(t *testing.T, q EventQuery) []string {
	t.Helper()
	evs, err := b.s.Events(context.Background(), q)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range evs {
		out = append(out, string(e.Data)[len(`{"message": "`):len(e.Data)-2])
	}
	return out
}

func want(t *testing.T, what string, got []string, wants ...string) {
	t.Helper()
	if !slices.Equal(got, wants) && !(len(got) == 0 && len(wants) == 0) {
		t.Errorf("%s: read %q, want %q", what, got, wants)
	}
}

// Two stays with a gap: the guest reads its first stay's rows during the
// second, none of the gap, none before the first or after the end of the
// second; a row's time at an end is outside, at a start inside.
func TestLogWindowsTwoStaysWithAGap(t *testing.T) {
	t.Parallel()
	b := newLogBox(t)
	room := b.rooms[0].ID
	b.stay(t, "casa", "bob", lh(2), lh(4))
	b.stay(t, "casa", "bob", lh(8), lh(10))
	for h := 1; h <= 11; h++ {
		b.row(t, hour(h), room, 0, fmt.Sprintf("h%d", h))
	}
	b.row(t, hour(4).Add(-time.Second), room, 0, "before-end-1")
	b.row(t, hour(8).Add(-time.Second), room, 0, "before-start-2") // the gap's last second
	b.at(9)
	want(t, "during the second stay", b.read(t, "bob"), "h2", "h3", "h8", "h9", "before-end-1")
	b.at(5)
	if sc := b.scope(t, "bob"); sc == nil || len(sc.Rooms) != 0 {
		t.Fatalf("a gap's scope: %+v", sc)
	}
	// no room in scope: no window, no row
	ws, err := b.s.LogWindows(context.Background(), b.user(t, "bob"), b.s.Now(), nil)
	if err != nil || len(ws) != 0 {
		t.Errorf("windows over no room: %v %v", ws, err)
	}
}

// A membership made in advance reads none of the previous guest's log:
// bob's rows before carol's stay stay hidden from carol, though the
// membership was made earlier.
func TestLogWindowsMembershipInAdvance(t *testing.T) {
	t.Parallel()
	b := newLogBox(t)
	room := b.rooms[0].ID
	b.stay(t, "casa", "bob", lh(1), lh(5))
	b.stay(t, "casa", "carol", lh(5), lh(9)) // made at hour 0, 5 hours ahead
	for _, h := range []int{2, 4, 5, 6, 8} {
		b.row(t, hour(h), room, 0, fmt.Sprintf("h%d", h))
	}
	b.at(7)
	want(t, "carol", b.read(t, "carol"), "h5", "h6", "h8")
	b.at(3)
	want(t, "bob", b.read(t, "bob"), "h2", "h4")
}

// A room that two apartments hold: the windows are the union of the user's
// stays in both, and a stay in one apartment opens the room's rows of the
// user's earlier stay in the other.
func TestLogWindowsOneRoomInTwoApartments(t *testing.T) {
	t.Parallel()
	b := newLogBox(t)
	if _, err := b.s.AddApartmentRoom(context.Background(), "villa", b.rooms[0].UUID, 0); err != nil {
		t.Fatal(err)
	}
	room := b.rooms[0].ID
	b.stay(t, "casa", "bob", lh(2), lh(4))
	b.stay(t, "villa", "bob", lh(6), lh(8))
	b.stay(t, "villa", "carol", lh(3), lh(5))
	for h := 1; h <= 9; h++ {
		b.row(t, hour(h), room, 0, fmt.Sprintf("h%d", h))
	}
	b.at(7)
	want(t, "bob in villa", b.read(t, "bob"), "h2", "h3", "h6", "h7")
	b.at(4)
	want(t, "carol in villa", b.read(t, "carol"), "h3", "h4")
}

// A stay with an end and no start starts at its row's creation; one with a
// start and no end runs on; a stay with neither starts at its row's creation
// and runs on, as the guests before it are not its own (the review of Block
// 12, item 2): "always" is from the moment it was made.
func TestLogWindowsNullStartAndEnd(t *testing.T) {
	t.Parallel()
	b := newLogBox(t)
	room := b.rooms[0].ID
	b.at(2)
	b.stay(t, "casa", "bob", "", lh(6)) // created at hour 2
	b.stay(t, "villa", "carol", lh(3), "")
	b.stay(t, "villa", "bob", "", "") // no start and no end, of the room 2: from hour 2
	for h := 0; h <= 8; h++ {
		b.row(t, hour(h), room, 0, fmt.Sprintf("h%d", h))
		b.row(t, hour(h), b.rooms[1].ID, 0, fmt.Sprintf("v%d", h))
	}
	b.at(4)
	got := b.read(t, "bob")
	for _, w := range []string{"h2", "h3", "h5", "v2", "v8"} {
		if !slices.Contains(got, w) {
			t.Errorf("bob misses %s: %q", w, got)
		}
	}
	for _, w := range []string{"h0", "h1", "h6", "h7", "v0", "v1"} {
		if slices.Contains(got, w) {
			t.Errorf("bob reads %s, outside its stay: %q", w, got)
		}
	}
	want(t, "carol, a start and no end", b.read(t, "carol"), "v3", "v4", "v5", "v6", "v7", "v8")
}

// A stay's window is read in the apartment's zone as it is at the check:
// a skipped local time starts at the instant after the gap, a repeated one
// at its first occurrence, and the zone moved moves the window.
func TestLogWindowsDaylightSaving(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		what         string
		day          time.Time
		starts, ends string
		in, out      []string
	}{
		{"a skipped start", time.Date(2026, 3, 28, 12, 0, 0, 0, time.UTC), "2026-03-29T02:30", "2026-03-29T04:00",
			[]string{"2026-03-29T01:00:00Z", "2026-03-29T01:59:59Z"}, []string{"2026-03-29T00:59:59Z", "2026-03-29T02:00:00Z"}},
		{"a repeated start", time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC), "2026-10-25T02:30", "2026-10-25T03:00",
			[]string{"2026-10-25T00:30:00Z", "2026-10-25T01:45:00Z"}, []string{"2026-10-25T00:29:59Z", "2026-10-25T02:00:00Z"}},
		// a repeated end is its first occurrence: 02:30 is 00:30Z, not 01:30Z
		{"a repeated end", time.Date(2026, 10, 24, 12, 0, 0, 0, time.UTC), "2026-10-25T01:00", "2026-10-25T02:30",
			[]string{"2026-10-24T23:00:00Z", "2026-10-25T00:29:59Z"}, []string{"2026-10-24T22:59:59Z", "2026-10-25T00:30:00Z", "2026-10-25T01:15:00Z"}},
	} {
		t.Run(c.what, func(t *testing.T) {
			t.Parallel()
			b := zoneBoxLog(t, c.day)
			b.stay(t, "casa", "bob", c.starts, c.ends)
			for _, at := range append(slices.Clone(c.in), c.out...) {
				ts, err := time.Parse(time.RFC3339, at)
				if err != nil {
					t.Fatal(err)
				}
				b.row(t, ts, b.rooms[0].ID, 0, at)
			}
			// the stay is current at some instant inside it: read its windows
			// whatever the clock, as the scope is by it
			ws, err := b.s.LogWindows(context.Background(), b.user(t, "bob"), b.s.Now(), []string{b.rooms[0].UUID})
			if err != nil || len(ws) != 1 {
				t.Fatalf("windows: %v %v", ws, err)
			}
			got := b.messages(t, EventQuery{CubeIDs: LogWindowsCubes(ws), Windows: ws, Forward: true, Limit: 100})
			slices.Sort(got)
			wantIn := slices.Clone(c.in)
			slices.Sort(wantIn)
			if !slices.Equal(got, wantIn) {
				t.Errorf("read %q, want %q (outside: %q)", got, wantIn, c.out)
			}
		})
	}
}

// zoneBoxLog is a scope box whose zone is Europe/Zurich, with the clock at day.
func zoneBoxLog(t *testing.T, day time.Time) scopeBox {
	t.Helper()
	b := newScopeBoxAt(t, day)
	if err := b.s.SetSetting(context.Background(), TimeZoneKey, "Europe/Zurich"); err != nil {
		t.Fatal(err)
	}
	return b
}

// A user bound by its maker alone reads from its own creation, cut by the
// maker's windows of the room.
func TestLogWindowsBoundByMaker(t *testing.T) {
	t.Parallel()
	b := newLogBox(t)
	room := b.rooms[0].ID
	b.stay(t, "casa", "mia", lh(2), lh(6))
	b.stay(t, "casa", "mia", lh(8), lh(12))
	b.at(3)
	b.make(t, "kid", RoleManager, "mia") // created at hour 3, no stay of its own
	for h := 1; h <= 11; h++ {
		b.row(t, hour(h), room, 0, fmt.Sprintf("h%d", h))
	}
	b.at(9)
	if sc := b.scope(t, "kid"); sc == nil || len(sc.Rooms) != 1 {
		t.Fatalf("kid's scope: %+v", sc)
	}
	want(t, "kid", b.read(t, "kid"), "h3", "h4", "h5", "h8", "h9", "h10", "h11")
	// the maker's own windows are those of its stays
	want(t, "mia", b.read(t, "mia"), "h2", "h3", "h4", "h5", "h8", "h9", "h10", "h11")
	// the maker removed: its copy of the scope holds no window, no row
	if err := b.s.DeleteUser(context.Background(), "mia", 0); err != nil {
		t.Fatal(err)
	}
	if sc := b.scope(t, "kid"); sc == nil || len(sc.Rooms) != 1 {
		t.Fatalf("kid's scope after the maker went: %+v", sc)
	}
	want(t, "kid, maker gone", b.read(t, "kid"))
}

// A row of no room is never read, whatever else it holds, and a row of a
// room outside the scope is not either.
func TestLogWindowsNoRoomNoRow(t *testing.T) {
	t.Parallel()
	b := newLogBox(t)
	b.stay(t, "casa", "bob", lh(1), lh(5))
	b.row(t, hour(2), 0, 0, "no-room")
	b.row(t, hour(2), 0, b.dev.ID, "no-room-device")
	b.row(t, hour(2), b.rooms[1].ID, 0, "other-room")
	b.row(t, hour(2), b.rooms[0].ID, 0, "room")
	b.at(3)
	want(t, "bob", b.read(t, "bob"), "room")
	// without windows the query is not limited; with an empty list it holds nothing
	if got := b.messages(t, EventQuery{CubeID: b.cube.ID, Forward: true, Limit: 100}); len(got) != 4 {
		t.Errorf("unwindowed: %q", got)
	}
	if got := b.messages(t, EventQuery{CubeID: b.cube.ID, Windows: []LogWindow{}, Forward: true, Limit: 100}); len(got) != 0 {
		t.Errorf("an empty list of windows: %q", got)
	}
}

// A device moved between apartments with a new life: each room's guest
// reads the rows of its own room, and a room's own event (a setpoint) is
// its row too; a row written during the move, which carries the old life
// and the new room, belongs to the old life and so to the room it left
// (S3): the old room's guest reads it, the new room's guest does not.
func TestLogWindowsDeviceMovedBetweenApartments(t *testing.T) {
	t.Parallel()
	b := newLogBox(t)
	ctx := context.Background()
	r1, r2 := b.rooms[0].ID, b.rooms[1].ID
	b.stay(t, "casa", "bob", lh(1), lh(20))
	b.stay(t, "villa", "carol", lh(1), lh(20))
	b.row(t, hour(2), r1, b.dev.ID, "old-life-in-room-1")
	b.row(t, hour(2), r1, 0, "room-1-setpoint")
	b.at(5)
	// the move's radio writes are done; rows follow with the new room and
	// the old life, then the new life starts
	b.row(t, hour(5).Add(-time.Minute), r2, b.dev.ID, "move-window")
	nl, err := b.s.NewLifeOnMove(ctx, b.dev.ID, r1, r2)
	if err != nil {
		t.Fatal(err)
	}
	if nl.StartedAt != formatTime(hour(5)) {
		t.Fatalf("the new life started at %s", nl.StartedAt)
	}
	b.row(t, hour(6), r2, nl.ID, "new-life-in-room-2")
	b.row(t, hour(6), r2, 0, "room-2-setpoint")
	b.at(7)
	want(t, "bob, room 1", b.read(t, "bob"), "old-life-in-room-1", "room-1-setpoint", "move-window")
	want(t, "carol, room 2", b.read(t, "carol"), "new-life-in-room-2", "room-2-setpoint")
	// a row of the old life in the old room is no S3 row: its room is the life's
	b.row(t, hour(6), r1, b.dev.ID, "old-life-late")
	want(t, "bob reads a late row of its room", b.read(t, "bob"), "old-life-in-room-1", "room-1-setpoint", "move-window", "old-life-late")
}

// A device moved inside one apartment (two rooms of it): the row of the
// move belongs to the room it left, which the guest of the apartment
// reads as it does the new room's: nothing is hidden.
func TestLogWindowsDeviceMovedInsideOneApartment(t *testing.T) {
	t.Parallel()
	b := newLogBox(t)
	ctx := context.Background()
	r1, r2 := b.rooms[0].ID, b.rooms[1].ID
	if _, err := b.s.AddApartmentRoom(ctx, "casa", b.rooms[1].UUID, 0); err != nil {
		t.Fatal(err)
	}
	b.stay(t, "casa", "bob", lh(1), lh(20))
	b.at(5)
	b.row(t, hour(5).Add(-time.Minute), r2, b.dev.ID, "move-window")
	nl, err := b.s.NewLifeOnMove(ctx, b.dev.ID, r1, r2)
	if err != nil {
		t.Fatal(err)
	}
	b.row(t, hour(6), r2, nl.ID, "new-life")
	b.at(7)
	// the room of the move: bob reads it in room 1 (the room the row belongs
	// to), and its window of room 2 does not repeat it
	want(t, "bob", b.read(t, "bob"), "move-window", "new-life")
}

// A scoped reader is told "other" for a linked row of a move (effectiveRoom
// is not the row's room), so NoProgram keeps it, as it keeps a moved
// window's and a proxy's; else its absence would tell that it was linked.
// A linked row of a device still there goes, and a moved row of the
// programme. The page's limit counts after the filter.
func TestLogWindowsNoProgramAndAMovedRow(t *testing.T) {
	t.Parallel()
	b := newLogBox(t)
	ctx := context.Background()
	r1, r2 := b.rooms[0].ID, b.rooms[1].ID
	b.stay(t, "casa", "bob", lh(1), lh(20))
	row := func(at time.Time, room, device int64, setBy string) {
		t.Helper()
		e := Event{CubeID: b.cube.ID, Time: at, Kind: "state", Source: "device", Level: LevelInfo, Device: "0a0102", Serial: "JEQ0000502",
			RoomID: room, DeviceID: device, SetBy: setBy, Data: []byte(fmt.Sprintf(`{"message": %q}`, setBy))}
		if room == r1 {
			e.Data = []byte(fmt.Sprintf(`{"message": "stayed-%s"}`, setBy))
		}
		if err := b.s.InsertEvent(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	row(hour(2), r1, b.dev.ID, "window")
	row(hour(3), r1, b.dev.ID, "linked")
	b.at(5)
	for _, setBy := range []string{"linked", "window", "proxy", "program"} {
		row(hour(5).Add(-time.Minute), r2, b.dev.ID, setBy)
	}
	if _, err := b.s.NewLifeOnMove(ctx, b.dev.ID, r1, r2); err != nil {
		t.Fatal(err)
	}
	b.at(7)
	sc, err := b.s.ScopeOf(ctx, b.user(t, "bob"), b.s.Now())
	if err != nil || sc == nil {
		t.Fatalf("bob's scope: %v %v", sc, err)
	}
	ws, err := b.s.LogWindows(ctx, b.user(t, "bob"), b.s.Now(), sc.Rooms)
	if err != nil {
		t.Fatal(err)
	}
	q := EventQuery{CubeIDs: LogWindowsCubes(ws), Windows: ws, Forward: true, Limit: 100, NoProgram: true}
	want(t, "bob", b.messages(t, q), "stayed-window", "linked", "window", "proxy")
	inRoom := q
	inRoom.CubeIDs, inRoom.CubeID, inRoom.RoomID = []int64{b.cube.ID}, b.cube.ID, r1
	want(t, "bob, room 1", b.messages(t, inRoom), "stayed-window", "linked", "window", "proxy")
	newest := q
	newest.Forward, newest.Limit = false, 4
	want(t, "bob, the newest four", b.messages(t, newest), "proxy", "window", "linked", "stayed-window")
	// without windows the stored value alone says
	want(t, "the house", b.messages(t, EventQuery{CubeID: b.cube.ID, Forward: true, Limit: 100, NoProgram: true}), "stayed-window", "window", "proxy")
}

// The row of a move that goes to no room belongs to the room it left.
func TestLogWindowsDeviceMovedToNoRoom(t *testing.T) {
	t.Parallel()
	b := newLogBox(t)
	ctx := context.Background()
	r1 := b.rooms[0].ID
	b.stay(t, "casa", "bob", lh(1), lh(20))
	b.at(5)
	b.row(t, hour(5).Add(-time.Minute), 0, b.dev.ID, "move-window")
	if _, err := b.s.NewLifeOnMove(ctx, b.dev.ID, r1, 0); err != nil {
		t.Fatal(err)
	}
	b.at(7)
	want(t, "bob", b.read(t, "bob"), "move-window")
}

// A revived device's rows are found under its continued life (R4): the
// rows of the provisional life, merged into it, are its rows, and a page
// names the continued life.
func TestEventsResolveARevivedDeviceThroughMergedInto(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, cubeID, in := livesCube(t)
	life0 := liveAt(t, s, cubeID, "0a0102")
	other := liveAt(t, s, cubeID, "0a0103")
	prov := repaired(t, s, cubeID, in, 0)
	put := func(device int64, msg string) {
		t.Helper()
		e := Event{CubeID: cubeID, Time: time.Now(), Kind: "state", Source: "device", Level: LevelInfo, DeviceID: device, Data: []byte(fmt.Sprintf(`{"message": %q}`, msg))}
		if err := s.InsertEvent(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	put(life0.ID, "before")
	put(prov.ID, "provisional")
	put(other.ID, "other")
	if _, err := s.ReviveLife(ctx, prov.ID, 0); err != nil {
		t.Fatal(err)
	}
	put(life0.ID, "after")
	all, err := s.Events(ctx, EventQuery{CubeID: cubeID, Forward: true, Limit: 10})
	if err != nil || len(all) != 4 {
		t.Fatalf("the page: %+v %v", all, err)
	}
	// the provisional life's row is named by the continued life; the other
	// device's is its own
	if all[0].DeviceID != life0.ID || all[1].DeviceID != life0.ID || all[2].DeviceID != other.ID || all[3].DeviceID != life0.ID {
		t.Errorf("the page: %+v %v", all, err)
	}
}

// A stay with no start and no end, and one with a start in the past, read
// from the moment they were made: the rows of the guest before them are not
// theirs (the review of Block 12, item 2).
func TestLogWindowsAStayMadeLaterReadsNoEarlierGuest(t *testing.T) {
	t.Parallel()
	b := newLogBox(t)
	room := b.rooms[0].ID
	b.stay(t, "casa", "carol", lh(1), lh(3))
	b.row(t, hour(2), room, 0, "carols-row")
	b.make(t, "dan", RoleGuest, "mia")
	b.at(5)
	b.stay(t, "casa", "bob", "", "")        // made at hour 5, always
	b.stay(t, "casa", "dan", lh(0), lh(10)) // made at hour 5, started at hour 0
	b.row(t, hour(6), room, 0, "after")
	b.at(7)
	want(t, "bob, no start and no end", b.read(t, "bob"), "after")
	want(t, "dan, a start in the past", b.read(t, "dan"), "after")
	b.at(2)
	want(t, "carol still reads her own", b.read(t, "carol"), "carols-row")
}

// A room an apartment took in later: its rows of before are another
// apartment's guests', whatever the stay says; a room moved out and back in
// reads from its return.
func TestLogWindowsARoomAddedLater(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newLogBox(t)
	villa := b.rooms[1].ID
	b.stay(t, "villa", "carol", lh(1), lh(3))
	b.stay(t, "casa", "bob", lh(1), lh(3))
	b.stay(t, "casa", "bob", lh(4), lh(10))
	b.row(t, hour(2), villa, 0, "carols-villa-row")
	b.row(t, hour(4).Add(-time.Minute), villa, 0, "before-the-move-in")
	b.at(4)
	if _, err := b.s.AddApartmentRoom(ctx, "casa", b.rooms[1].UUID, 0); err != nil {
		t.Fatal(err)
	}
	b.row(t, hour(5), villa, 0, "after-the-move-in")
	b.at(6)
	want(t, "bob, a room moved in after a stay ended", b.read(t, "bob"), "after-the-move-in")
	// the room goes back to villa and comes again: it reads from the return
	if _, err := b.s.RemoveApartmentRoom(ctx, "casa", b.rooms[1].UUID, 0); err != nil {
		t.Fatal(err)
	}
	b.row(t, hour(7), villa, 0, "while-out")
	b.at(8)
	if _, err := b.s.AddApartmentRoom(ctx, "casa", b.rooms[1].UUID, 0); err != nil {
		t.Fatal(err)
	}
	b.row(t, hour(9), villa, 0, "back")
	b.at(9)
	want(t, "bob, a room moved out and back in", b.read(t, "bob"), "back")
}

// More windows than SQLite's expression depth: the page is read, and only
// the rows of the windows.
func TestEventsReadMoreThanAThousandWindows(t *testing.T) {
	t.Parallel()
	b := newLogBox(t)
	room := b.rooms[0].ID
	var ws []LogWindow
	for i := 0; i < 1500; i++ {
		ws = append(ws, LogWindow{RoomID: room, CubeID: b.cube.ID, From: hour(-4*i - 2), To: hour(-4*i - 1)})
	}
	b.row(t, hour(-1), room, 0, "gap-newest")
	b.row(t, hour(-2), room, 0, "in-first")
	b.row(t, hour(-3), room, 0, "gap")
	b.row(t, hour(-4*1499-2), room, 0, "in-last")
	b.row(t, hour(-4*1499-4), room, 0, "gap-oldest")
	got := b.messages(t, EventQuery{CubeIDs: LogWindowsCubes(ws), Windows: ws, Forward: true, Limit: 100})
	want(t, "1500 windows", got, "in-first", "in-last")
	ids, err := b.s.EventsInWindows(context.Background(), []int64{1, 2, 3, 4, 5}, ws)
	if err != nil || len(ids) != 2 {
		t.Errorf("EventsInWindows: %v %v", ids, err)
	}
}

// What the log no longer keeps is no window: a guest of very many stays
// has few windows, those within log.keep_days.
func TestLogWindowsAreClippedToTheRetention(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newLogBox(t)
	// a stay of two hours each day for 1200 days, from the clock's day on
	for i := 0; i < 1200; i++ {
		start := time.Duration(24*i) * time.Hour
		if _, err := b.s.db.Exec(`INSERT INTO apartment_users (uuid, apartment_id, user_uuid, starts_local, ends_local, created_at, updated_at)
			SELECT ?, a.id, u.uuid, ?, ?, ?, ? FROM apartments a, users u WHERE a.key = 'casa' AND u.name = 'bob'`,
			newUUID(), hour(0).Add(start).Format(LocalLayout), hour(0).Add(start+2*time.Hour).Format(LocalLayout),
			formatTime(hour(-1)), formatTime(hour(-1))); err != nil {
			t.Fatal(err)
		}
	}
	rooms := []string{b.rooms[0].UUID}
	windows := func() int {
		t.Helper()
		ws, err := b.s.LogWindows(ctx, b.user(t, "bob"), b.s.Now(), rooms)
		if err != nil {
			t.Fatal(err)
		}
		return len(ws)
	}
	// day 1190: the stays of the last 31 days, and the ten still to come
	b.clock.Add(1190 * 24 * time.Hour)
	if n := windows(); n < 30 || n > 45 {
		t.Errorf("windows within the retention: %d", n)
	}
	if err := b.s.SetSetting(ctx, LogKeepDaysKey, 0); err != nil {
		t.Fatal(err)
	}
	if n := windows(); n != 1200 {
		t.Errorf("windows with the log kept for ever: %d", n)
	}
	if err := b.s.SetSetting(ctx, LogKeepDaysKey, 30); err != nil {
		t.Fatal(err)
	}
	b.clock.Add(100 * 24 * time.Hour)
	if n := windows(); n != 0 {
		t.Errorf("windows that ended before the retention: %d", n)
	}
}

// The zone moved moves the window: a stay's local times are instants by the
// zone as it is at the check, so the same rows are read after the change of
// the server's zone as were not before.
func TestLogWindowsFollowAMovedZone(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newLogBox(t)
	room := b.rooms[0].ID
	b.stay(t, "casa", "bob", lh(2), lh(4)) // local times, UTC at first
	for h := -2; h <= 6; h++ {
		b.row(t, hour(h), room, 0, fmt.Sprintf("h%d", h))
	}
	windows := func() []string {
		t.Helper()
		ws, err := b.s.LogWindows(ctx, b.user(t, "bob"), b.s.Now(), []string{b.rooms[0].UUID})
		if err != nil {
			t.Fatal(err)
		}
		return b.messages(t, EventQuery{CubeIDs: LogWindowsCubes(ws), Windows: ws, Forward: true, Limit: 100})
	}
	want(t, "in UTC", windows(), "h2", "h3")
	if err := b.s.SetSetting(ctx, TimeZoneKey, "Asia/Tokyo"); err != nil { // +9, no daylight saving
		t.Fatal(err)
	}
	// 02:00-04:00 in Tokyo is 17:00-19:00 UTC of the day before: hours -7 and -5
	// from hour(0) are the window, and the rows lie in none of it: they are
	// hours after the stay was made
	if got := windows(); len(got) != 0 {
		t.Errorf("in Tokyo: %q", got)
	}
	if err := b.s.SetSetting(ctx, TimeZoneKey, "America/Sao_Paulo"); err != nil { // -3, no daylight saving
		t.Fatal(err)
	}
	// 02:00-04:00 in São Paulo is 05:00-07:00 UTC: hours 5 and 6
	want(t, "in São Paulo", windows(), "h5", "h6")
}

// A revival beside a move: the old life's row of the move is the old room's
// (S3), and the rows of the provisional life, merged into the life the move
// began (R4), are read by that life's room; neither undoes the other.
func TestLogWindowsARevivalAfterAMove(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newLogBox(t)
	r1, r2 := b.rooms[0].ID, b.rooms[1].ID
	b.stay(t, "casa", "bob", lh(1), lh(20))
	b.stay(t, "villa", "carol", lh(1), lh(20))
	b.row(t, hour(2), r1, b.dev.ID, "a-in-room-1")
	b.at(5)
	b.row(t, hour(5).Add(-time.Minute), r2, b.dev.ID, "move-window")
	nl, err := b.s.NewLifeOnMove(ctx, b.dev.ID, r1, r2)
	if err != nil {
		t.Fatal(err)
	}
	in := []DeviceInput{{Serial: "JEQ0000502", RFAddress: "0a0102", Type: "radiator_thermostat", Name: "Bad", RoomID: 2}}
	b.at(6)
	if _, err := b.s.SyncDevices(ctx, b.cube.ID, b.cube.Serial, nil); err != nil { // forgotten
		t.Fatal(err)
	}
	b.at(7)
	if _, err := b.s.SyncDevices(ctx, b.cube.ID, b.cube.Serial, in); err != nil { // paired again
		t.Fatal(err)
	}
	prov, ok, err := b.s.DeviceByRF(ctx, b.cube.ID, "0a0102")
	if err != nil || !ok || !prov.Provisional {
		t.Fatalf("the provisional life: %+v %v %v", prov, ok, err)
	}
	b.row(t, hour(7), r2, prov.ID, "provisional-in-room-2")
	if _, err := b.s.ReviveLife(ctx, prov.ID, uint16(nl.Life)); err != nil {
		t.Fatal(err)
	}
	b.row(t, hour(8), r2, nl.ID, "b-after-the-revival")
	b.at(9)
	want(t, "bob, room 1", b.read(t, "bob"), "a-in-room-1", "move-window")
	want(t, "carol, room 2", b.read(t, "carol"), "provisional-in-room-2", "b-after-the-revival")
}

// A creation time that does not read opens nothing: a user bound by its
// maker alone, whose own creation cuts the maker's windows, reads no row
// (fail closed).
func TestLogWindowsAnUnreadableCreationTimeOpensNothing(t *testing.T) {
	t.Parallel()
	b := newLogBox(t)
	b.stay(t, "casa", "mia", lh(1), lh(8))
	b.at(2)
	b.make(t, "kid", RoleManager, "mia")
	b.row(t, hour(3), b.rooms[0].ID, 0, "h3")
	b.at(4)
	want(t, "kid", b.read(t, "kid"), "h3")
	if _, err := b.s.db.Exec(`UPDATE users SET created_at = 'yesterday' WHERE name = 'kid'`); err != nil {
		t.Fatal(err)
	}
	want(t, "kid, a creation time that does not read", b.read(t, "kid"))
}

// A stay row whose creation time does not read opens nothing, as a user's or a
// room's does not: not the rows before it, which are another guest's (the
// re-review's item 3).
func TestLogWindowsAStayWithAnUnreadableCreationOpensNothing(t *testing.T) {
	t.Parallel()
	b := newLogBox(t)
	b.stay(t, "casa", "carol", lh(1), lh(3))
	b.row(t, hour(2), b.rooms[0].ID, 0, "carols-row")
	b.at(5)
	b.stay(t, "casa", "bob", "", "") // made at hour 5, with no start and no end
	b.row(t, hour(6), b.rooms[0].ID, 0, "after")
	b.at(7)
	want(t, "bob, a readable creation", b.read(t, "bob"), "after")
	if _, err := b.s.db.Exec(`UPDATE apartment_users SET created_at = 'yesterday' WHERE user_uuid = (SELECT uuid FROM users WHERE name = 'bob')`); err != nil {
		t.Fatal(err)
	}
	want(t, "bob, an unreadable creation", b.read(t, "bob"))
}
