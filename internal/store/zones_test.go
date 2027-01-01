// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"
	_ "time/tzdata" // the zones of these tests, whatever the machine has

	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// A zone is a name Go loads or a fixed offset; named is an IANA area and
// location outside Etc/.
func TestParseZoneAndNamed(t *testing.T) {
	t.Parallel()
	for name, named := range map[string]bool{
		"Europe/Zurich": true, "America/Argentina/Buenos_Aires": true, "America/Port-au-Prince": true, "Asia/Kolkata": true, " Europe/Rome ": true,
		"UTC": false, "GMT": false, "Etc/UTC": false, "Etc/GMT+1": false, "CET": false, "EST5EDT": false, "+01:00": false, "-05:30": false, "+00:00": false,
	} {
		if _, err := ParseZone(name); err != nil {
			t.Errorf("%q: %v", name, err)
		}
		if got := ZoneNamed(name); got != named {
			t.Errorf("%q named: %v, want %v", name, got, named)
		}
	}
	for _, bad := range []string{"", " ", "Local", "local", "Nowhere/Land", "+1:00", "+24:00", "+01:60", "01:00", "../etc/passwd", "Europe/"} {
		if _, err := ParseZone(bad); !errors.Is(err, ErrBadZone) {
			t.Errorf("%q: %v", bad, err)
		}
	}
	loc, _ := ParseZone("-05:30")
	if _, off := time.Date(2026, 1, 1, 0, 0, 0, 0, loc).Zone(); off != -(5*3600 + 30*60) {
		t.Errorf("-05:30 is %d s", off)
	}
}

// A local time the zone skips counts as the moment after the gap, one it
// has twice at its first occurrence; every other time is its one instant.
func TestLocalInstantSkippedAndRepeated(t *testing.T) {
	t.Parallel()
	zurich, _ := time.LoadLocation("Europe/Zurich")
	at := func(local string) string { return LocalInstant(zurich, local).UTC().Format(time.RFC3339) }
	for local, want := range map[string]string{
		"2026-03-29T01:59": "2026-03-29T00:59:00Z", // before the gap, CET
		"2026-03-29T02:00": "2026-03-29T01:00:00Z", // skipped: the gap's end, 03:00 CEST
		"2026-03-29T02:30": "2026-03-29T01:00:00Z",
		"2026-03-29T03:00": "2026-03-29T01:00:00Z", // the first time after it
		"2026-10-25T01:59": "2026-10-24T23:59:00Z", // CEST
		"2026-10-25T02:00": "2026-10-25T00:00:00Z", // repeated: its first occurrence, CEST
		"2026-10-25T02:30": "2026-10-25T00:30:00Z",
		"2026-10-25T03:00": "2026-10-25T02:00:00Z", // CET
		"2026-07-10T15:00": "2026-07-10T13:00:00Z", // an ordinary summer time
		"2026-12-24T15:00": "2026-12-24T14:00:00Z", // and winter
	} {
		if got := at(local); got != want {
			t.Errorf("%s: %s, want %s", local, got, want)
		}
	}
	if got := FormatLocal(LocalInstant(zurich, "2026-07-10T15:00"), zurich); got != "2026-07-10T15:00" {
		t.Errorf("round trip: %s", got)
	}
}

// zoneBox is a box whose apartment casa has the zone own, the server's
// setting being server.
func zoneBox(t *testing.T, day time.Time, server, own string) apartmentBox {
	t.Helper()
	ctx := context.Background()
	b := newApartmentBoxAt(t, day)
	if err := b.s.SetSetting(ctx, TimeZoneKey, server); err != nil {
		t.Fatal(err)
	}
	if own != "" {
		if _, err := b.s.UpdateApartment(ctx, "casa", func(a *Apartment) error { a.TimeZone = own; return nil }, 0); err != nil {
			t.Fatal(err)
		}
	}
	return b
}

// An apartment's zone is its own field, else the server's setting, else
// the system's; a zone that does not load is refused.
func TestApartmentZoneResolution(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	day := time.Date(2026, 7, 12, 10, 0, 0, 0, time.UTC)
	b := zoneBox(t, day, "Europe/Zurich", "")
	a, _, _ := b.s.Apartment(ctx, "casa")
	if a.ZoneName != "Europe/Zurich" || a.ZoneSource != ZoneSourceServer || a.TimeZone != "" || a.Zone.String() != "Europe/Zurich" {
		t.Fatalf("the server's: %+v", a)
	}
	a, err := b.s.UpdateApartment(ctx, "casa", func(a *Apartment) error { a.TimeZone = " Asia/Tokyo "; return nil }, 0)
	if err != nil || a.ZoneName != "Asia/Tokyo" || a.ZoneSource != ZoneSourceApartment || a.TimeZone != "Asia/Tokyo" || a.Zone.String() != "Asia/Tokyo" {
		t.Fatalf("its own: %+v %v", a, err)
	}
	if a, err = b.s.UpdateApartment(ctx, "casa", func(a *Apartment) error { a.TimeZone = "+02:00"; return nil }, 0); err != nil || a.ZoneName != "+02:00" {
		t.Fatalf("an offset: %+v %v", a, err)
	}
	if _, err = b.s.UpdateApartment(ctx, "casa", func(a *Apartment) error { a.TimeZone = "Mars/Olympus"; return nil }, 0); !errors.Is(err, ErrBadZone) {
		t.Errorf("a zone that does not load: %v", err)
	}
	if _, err = b.s.AddApartment(ctx, Apartment{Key: "villa", TimeZone: "nope"}, 0); !errors.Is(err, ErrBadZone) {
		t.Errorf("a new apartment's bad zone: %v", err)
	}
	if a, err = b.s.UpdateApartment(ctx, "casa", func(a *Apartment) error { a.TimeZone = ""; return nil }, 0); err != nil || a.ZoneSource != ZoneSourceServer || a.ZoneName != "Europe/Zurich" {
		t.Fatalf("its own cleared: %+v %v", a, err)
	}
	// the setting gone: the system's zone, with no name of its own
	if err := b.s.DeleteSetting(ctx, TimeZoneKey); err != nil {
		t.Fatal(err)
	}
	if a, _, _ = b.s.Apartment(ctx, "casa"); a.ZoneName != "" || a.ZoneSource != ZoneSourceSystem || a.Zone != time.Local {
		t.Errorf("the setting missing: %+v", a)
	}
}

// A summer stay in Europe/Zurich is held as its local times: its state
// follows the instants of the zone as they are at each check, a change of
// the zone moves them and not the local times.
func TestStaysAreLocalTimes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	// Friday 2026-07-10, 12:30 CEST
	b := zoneBox(t, time.Date(2026, 7, 10, 10, 30, 0, 0, time.UTC), "Europe/Zurich", "")
	st, err := b.s.AddStay(ctx, "casa", "bob", "2026-07-10T15:00", "2026-07-17T11:00", 0)
	if err != nil || st.StartsLocal != "2026-07-10T15:00" || st.EndsLocal != "2026-07-17T11:00" || b.s.State(st) != StayComing {
		t.Fatalf("a stay from 15:00 CEST, at 12:30: %+v %v", st, err)
	}
	for at, want := range map[string]string{
		"2026-07-10T12:59:59Z": StayComing, "2026-07-10T13:00:00Z": StayCurrent, // 15:00 CEST is 13:00 UTC
		"2026-07-17T08:59:59Z": StayCurrent, "2026-07-17T09:00:00Z": StayPast, // 11:00 CEST is 09:00 UTC
	} {
		when, _ := time.Parse(time.RFC3339, at)
		if got := st.StateAt(when); got != want {
			t.Errorf("at %s: %s, want %s", at, got, want)
		}
	}
	// an end is judged by the apartment's zone: 12:00 local is 10:00 UTC,
	// before the clock's 10:30, and 12:31 is a minute ahead
	if _, err := b.s.AddStay(ctx, "casa", "carol", "", "2026-07-10T12:00", 0); !errors.Is(err, ErrBadStay) {
		t.Errorf("an end at 12:00 local, 10:00 UTC, at 12:30 local: %v", err)
	}
	if _, err := b.s.AddStay(ctx, "casa", "carol", "", "2026-07-10T12:31", 0); err != nil {
		t.Errorf("an end a minute ahead: %v", err)
	}
	// the zone of the apartment, then of the server, changes: the local
	// times stay, the moments move
	if _, err := b.s.UpdateApartment(ctx, "casa", func(a *Apartment) error { a.TimeZone = "America/New_York"; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	got := staysByID(t, b.s, "casa")[st.ID]
	if got.StartsLocal != "2026-07-10T15:00" || got.EndsLocal != "2026-07-17T11:00" || got.Version != st.Version {
		t.Errorf("after the apartment's zone changed: %+v", got)
	}
	if lo, _ := got.Window(); lo.UTC().Format(time.RFC3339) != "2026-07-10T19:00:00Z" || b.s.State(got) != StayComing {
		t.Errorf("15:00 New York is 19:00 UTC: %v, %s", lo, b.s.State(got))
	}
	if _, err := b.s.UpdateApartment(ctx, "casa", func(a *Apartment) error { a.TimeZone = ""; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	if err := b.s.SetSetting(ctx, TimeZoneKey, "Asia/Tokyo"); err != nil {
		t.Fatal(err)
	}
	got = staysByID(t, b.s, "casa")[st.ID]
	if lo, _ := got.Window(); lo.UTC().Format(time.RFC3339) != "2026-07-10T06:00:00Z" || b.s.State(got) != StayCurrent || got.StartsLocal != "2026-07-10T15:00" {
		t.Errorf("15:00 Tokyo is 06:00 UTC: %v, %s", lo, b.s.State(got))
	}
}

// Ending a stay writes the apartment's local now; a stay with no start
// begins at its creation as the apartment's local time; overlaps compare
// the local texts.
func TestStayEndsAtLocalNow(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := zoneBox(t, time.Date(2026, 7, 10, 10, 30, 45, 0, time.UTC), "Europe/Zurich", "")
	cur, err := b.s.AddStay(ctx, "casa", "bob", "2026-07-09T15:00", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	ended, deleted, err := b.s.EndStay(ctx, "casa", "bob", cur.ID, false, 0)
	if err != nil || deleted || ended.EndsLocal != "2026-07-10T12:30" || b.s.State(ended) != StayPast {
		t.Fatalf("ended: %+v %v %v", ended, deleted, err)
	}
	// an end only: its start is the creation, 12:30 local
	only, err := b.s.AddStay(ctx, "casa", "carol", "", "2026-07-10T18:00", 0)
	if err != nil {
		t.Fatal(err)
	}
	if lo, hi := only.Range(); lo != "2026-07-10T12:30" || hi != "2026-07-10T18:00" {
		t.Errorf("range %s %s", lo, hi)
	}
	// it covers from 12:30 local: one that begins where its end is does not overlap
	if _, err := b.s.AddStay(ctx, "casa", "carol", "2026-07-10T18:00", "", 0); err != nil {
		t.Errorf("back to back: %v", err)
	}
	if _, err := b.s.AddStay(ctx, "casa", "carol", "2026-07-10T11:00", "2026-07-10T12:31", 0); !errors.Is(err, ErrStayOverlap) {
		t.Errorf("across its creation: %v", err)
	}
}

// The Cube's rules are written when they differ, without a bump of the
// row's version, and read back.
func TestNoteCubeZoneWritesOnlyChanges(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newApartmentBox(t)
	cet := ZoneRules{Winter: cube.TimeZoneRule{Name: "CET", Month: 10, Weekday: 0, Hour: 3, OffsetSeconds: 3600}, Summer: cube.TimeZoneRule{Name: "CEST", Month: 3, Weekday: 0, Hour: 2, OffsetSeconds: 7200}}
	if _, ok, err := b.s.CubeZoneRules(ctx, b.cube.Serial); err != nil || ok {
		t.Fatalf("before: %v %v", ok, err)
	}
	before, _, _ := b.s.Cube(ctx, b.cube.Serial)
	if wrote, err := b.s.NoteCubeZone(ctx, b.cube.Serial, cet); err != nil || !wrote {
		t.Fatalf("first: %v %v", wrote, err)
	}
	if wrote, err := b.s.NoteCubeZone(ctx, b.cube.Serial, cet); err != nil || wrote {
		t.Errorf("the same again wrote: %v %v", wrote, err)
	}
	other := cet
	other.Summer.Name = "CEST2"
	if wrote, err := b.s.NoteCubeZone(ctx, b.cube.Serial, other); err != nil || !wrote {
		t.Errorf("a change did not write: %v %v", wrote, err)
	}
	if got, ok, _ := b.s.CubeZoneRules(ctx, b.cube.Serial); !ok || got != other || got.Names() != "CET/CEST2" {
		t.Errorf("read back %+v %v", got, ok)
	}
	after, _, _ := b.s.Cube(ctx, b.cube.Serial)
	if after.Version != before.Version || !after.UpdatedAt.Equal(before.UpdatedAt) || after.Origin != before.Origin {
		t.Errorf("the row changed: %+v, was %+v", after, before)
	}
	if wrote, err := b.s.NoteCubeZone(ctx, "NOSUCHCUBE", cet); err != nil || wrote {
		t.Errorf("a Cube with no row: %v %v", wrote, err)
	}
}

// An apartment's Cube is the one of its rooms with the lowest serial, a
// lost room counting while its Cube's row is there.
func TestApartmentCubeIsTheLowestSerial(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newApartmentBox(t)
	a, _, _ := b.s.Apartment(ctx, "casa")
	if a.CubeSerial != "KEQ0000000" || a.CubeRules != nil {
		t.Fatalf("a Cube with no rules: %+v", a)
	}
	rules := ZoneRules{Winter: cube.TimeZoneRule{Name: "CET", OffsetSeconds: 3600}}
	if _, err := b.s.NoteCubeZone(ctx, "KEQ0000000", rules); err != nil {
		t.Fatal(err)
	}
	second, err := b.s.AddCube(ctx, Cube{Serial: "KEQ0000001", Configured: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	other, err := b.s.SyncRooms(ctx, second.ID, []uint8{1})
	if err != nil {
		t.Fatal(err)
	}
	first, err := b.s.AddCube(ctx, Cube{Serial: "AEQ0000000", Configured: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	low, err := b.s.SyncRooms(ctx, first.ID, []uint8{1})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []Room{other[0], low[0]} {
		if _, err := b.s.AddApartmentRoom(ctx, "casa", r.UUID, 0); err != nil {
			t.Fatal(err)
		}
	}
	if a, _, _ = b.s.Apartment(ctx, "casa"); a.CubeSerial != "AEQ0000000" || a.CubeRules != nil {
		t.Errorf("the lowest serial, with no rules: %+v", a)
	}
	// its room is lost, its Cube's row is there: it counts still
	if _, err := b.s.SyncRooms(ctx, first.ID, nil); err != nil {
		t.Fatal(err)
	}
	if a, _, _ = b.s.Apartment(ctx, "casa"); a.CubeSerial != "AEQ0000000" || a.LostRooms() != 1 {
		t.Errorf("a lost room counts: %+v", a)
	}
	// the list says the same
	list, _ := b.s.Apartments(ctx)
	if list[0].CubeSerial != "AEQ0000000" {
		t.Errorf("the list: %+v", list[0])
	}
	if _, err := b.s.RemoveApartmentRoom(ctx, "casa", low[0].UUID, 0); err != nil {
		t.Fatal(err)
	}
	if a, _, _ = b.s.Apartment(ctx, "casa"); a.CubeSerial != "KEQ0000000" || a.CubeRules == nil || a.CubeRules.Names() != "CET" {
		t.Errorf("then the next one: %+v", a)
	}
}

// Across a change of the clock the checks go by instants: the end of a stay
// at a local time the spring skips is the moment after the gap, and the
// stay is past once that moment is; in the hour the autumn repeats, an end
// before the clock's local time is no end in the future, and ending a stay
// that began in the first pass writes an end a minute after its start, the
// local clock being before it, while a stay that began this very minute is
// deleted, the texts being equal in both passes.
func TestStaysAcrossAChangeOfTheClock(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	// 2026-03-29, Europe/Zurich: 02:00 CET (01:00Z) becomes 03:00 CEST
	spring := zoneBox(t, time.Date(2026, 3, 29, 0, 30, 0, 0, time.UTC), "Europe/Zurich", "")
	st, err := spring.s.AddStay(ctx, "casa", "bob", "2026-03-29T01:00", "2026-03-29T02:30", 0)
	if err != nil || spring.s.State(st) != StayCurrent {
		t.Fatalf("spring: %+v %v", st, err)
	}
	spring.clock.Add(31 * time.Minute) // 01:01Z, 03:01 local
	if got := spring.s.State(st); got != StayPast {
		t.Errorf("after the gap's end: %v", got)
	}
	if _, err := spring.s.AddStay(ctx, "casa", "carol", "", "2026-03-29T02:30", 0); !errors.Is(err, ErrBadStay) {
		t.Errorf("an end in the skipped hour, past: %v", err)
	}
	// 2026-10-25: 03:00 CEST (01:00Z) becomes 02:00 CET, 02:00 to 03:00 local twice
	autumn := zoneBox(t, time.Date(2026, 10, 25, 0, 40, 0, 0, time.UTC), "Europe/Zurich", "")
	cur, err := autumn.s.AddStay(ctx, "casa", "bob", "2026-10-25T02:30", "", 0)
	if err != nil || autumn.s.State(cur) != StayCurrent {
		t.Fatalf("autumn: %+v %v", cur, err)
	}
	autumn.clock.Add(30 * time.Minute) // 01:10Z, 02:10 local in the second pass
	if got := autumn.s.State(cur); got != StayCurrent {
		t.Errorf("in the repeated hour: %v", got)
	}
	if _, err := autumn.s.AddStay(ctx, "casa", "carol", "", "2026-10-25T02:20", 0); !errors.Is(err, ErrBadStay) {
		t.Errorf("an end at 02:20, whose first occurrence is past: %v", err)
	}
	ended, deleted, err := autumn.s.EndStay(ctx, "casa", "bob", cur.ID, false, 0)
	if err != nil || deleted || ended.EndsLocal != "2026-10-25T02:31" || autumn.s.State(ended) != StayPast {
		t.Fatalf("ended in the repeated hour: %+v %v %v", ended, deleted, err)
	}
	// began this minute, in the second pass of the hour: deleted
	again := zoneBox(t, time.Date(2026, 10, 25, 0, 30, 20, 0, time.UTC), "Europe/Zurich", "")
	young, err := again.s.AddStay(ctx, "casa", "bob", "2026-10-25T02:30", "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, deleted, err := again.s.EndStay(ctx, "casa", "bob", young.ID, false, 0); err != nil || !deleted {
		t.Errorf("began this minute: deleted %v %v", deleted, err)
	}
}

// A zone is loaded once and kept; a setting that does not load warns once
// per value, not at each read.
func TestZonesAreCachedAndWarnedOnce(t *testing.T) {
	t.Parallel()
	a, err := ParseZone("Europe/Zurich")
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := ParseZone(" Europe/Zurich "); a != b {
		t.Error("a zone was loaded twice")
	}
	var warned atomic.Int32
	b := newApartmentBox(t)
	b.s.log = slog.New(countingHandler{&warned})
	if err := b.s.SetSetting(context.Background(), TimeZoneKey, "Mars/Olympus"); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		if _, err := b.s.Apartments(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if n := warned.Load(); n != 1 {
		t.Errorf("warned %d times for one bad value", n)
	}
}

// countingHandler counts the warnings it is given.
type countingHandler struct{ n *atomic.Int32 }

func (h countingHandler) Enabled(context.Context, slog.Level) bool { return true }
func (h countingHandler) Handle(_ context.Context, r slog.Record) error {
	if r.Level >= slog.LevelWarn {
		h.n.Add(1)
	}
	return nil
}
func (h countingHandler) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h countingHandler) WithGroup(string) slog.Handler      { return h }
