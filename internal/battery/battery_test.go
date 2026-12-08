// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package battery

import (
	"testing"
	"time"
)

// Thursday 2026-11-12 10:00 UTC; the decalcification is Saturday at
// 12:00, two days and two hours later.
var t0 = time.Date(2026, 11, 12, 10, 0, 0, 0, time.UTC)

func valve(n int) *int { return &n }

func tracker() *Tracker {
	return &Tracker{Location: time.UTC, DecalcOf: func(string) *Decalc { return &Decalc{Day: time.Saturday, Hour: 12} }}
}

// want fails the test where the device "rad" is not at level l.
func want(t *testing.T, tr *Tracker, step string, l Level) {
	t.Helper()
	if got := tr.Level("rad"); got != l {
		t.Fatalf("%s: %s, want %s", step, got, l)
	}
}

// A flicker makes a radiator thermostat weak, not low; the flag held for
// 15 minutes makes it low; new batteries, the flag off for an hour, make
// it ok.
func TestFlickerAndHold(t *testing.T) {
	tr := tracker()
	if c := tr.Report("rad", t0, Report{Flag: true, Valve: valve(0)}); len(c) != 1 || c[0].From != OK || c[0].To != Weak {
		t.Fatalf("first flag: %+v", c)
	}
	tr.Report("rad", t0.Add(3*time.Minute), Report{Valve: valve(0)})
	tr.Tick(t0.Add(30 * time.Minute))
	want(t, tr, "a flicker of 3 minutes", Weak)

	at := t0.Add(time.Hour)
	tr.Report("rad", at, Report{Flag: true, Valve: valve(0)})
	tr.Tick(at.Add(14 * time.Minute))
	want(t, tr, "held 14 minutes", Weak)
	if c := tr.Tick(at.Add(HoldLow)); len(c) != 1 || c[0].From != Weak || c[0].To != Low {
		t.Fatalf("held 15 minutes: %+v", c)
	}
	tr.Report("rad", at.Add(2*time.Hour), Report{Valve: valve(0)})
	tr.Tick(at.Add(2*time.Hour + 59*time.Minute))
	want(t, tr, "off for 59 minutes", Low)
	if c := tr.Tick(at.Add(3 * time.Hour)); len(c) != 1 || c[0].To != OK {
		t.Fatalf("off for an hour: %+v", c)
	}
}

// A weak radiator thermostat is ok once its next decalcification has
// run without the flag; one that shows the flag in it stays weak until
// the next.
func TestDecalcification(t *testing.T) {
	tr := tracker()
	tr.Report("rad", t0, Report{Flag: true, Valve: valve(0)})
	tr.Report("rad", t0.Add(3*time.Minute), Report{Valve: valve(0)})
	sat := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	tr.Tick(sat.Add(14 * time.Minute))
	want(t, tr, "during the decalcification", Weak)
	if c := tr.Tick(sat.Add(DecalcRun)); len(c) != 1 || c[0].To != OK {
		t.Fatalf("after the decalcification: %+v", c)
	}

	tr.Report("rad", sat.Add(7*24*time.Hour+3*time.Minute), Report{Flag: true, Valve: valve(0)})
	tr.Report("rad", sat.Add(7*24*time.Hour+5*time.Minute), Report{Valve: valve(0)})
	tr.Tick(sat.Add(7*24*time.Hour + time.Hour))
	want(t, tr, "the flag in the decalcification", Weak)
	tr.Tick(sat.Add(14*24*time.Hour + DecalcRun))
	want(t, tr, "the next decalcification without it", OK)
}

// A valve move of 50 points without the flag for 10 minutes clears a
// weak radiator thermostat; a smaller one does not.
func TestValveMove(t *testing.T) {
	tr := tracker()
	tr.Report("rad", t0, Report{Flag: true, Valve: valve(10)})
	tr.Report("rad", t0.Add(2*time.Minute), Report{Valve: valve(10)})
	tr.Report("rad", t0.Add(time.Hour), Report{Valve: valve(40)})
	tr.Tick(t0.Add(2 * time.Hour))
	want(t, tr, "a move of 30 points", Weak)
	m := t0.Add(3 * time.Hour)
	tr.Report("rad", m, Report{Valve: valve(100)})
	tr.Tick(m.Add(9 * time.Minute))
	want(t, tr, "9 minutes after a long move", Weak)
	tr.Tick(m.Add(MoveQuiet))
	want(t, tr, "10 minutes after it", OK)
}

// A wall thermostat, without a valve, goes from clear to low through
// weak, and a weak one is ok after a day without the flag.
func TestWithoutValve(t *testing.T) {
	tr := tracker()
	if c := tr.Report("wall", t0, Report{Flag: true}); len(c) != 1 || c[0].To != Weak {
		t.Fatalf("first flag %+v", c)
	}
	tr.Report("wall", t0.Add(time.Minute), Report{})
	tr.Tick(t0.Add(23 * time.Hour))
	if tr.Level("wall") != Weak {
		t.Fatal("ok before a day")
	}
	if c := tr.Tick(t0.Add(ClearWall + time.Minute)); len(c) != 1 || c[0].Device != "wall" || c[0].To != OK {
		t.Fatalf("after a day %+v", c)
	}
	tr.Report("wall", t0.Add(48*time.Hour), Report{Flag: true})
	tr.Report("wall", t0.Add(48*time.Hour+3*time.Minute), Report{Flag: true})
	if c := tr.Tick(t0.Add(48*time.Hour + HoldLow)); len(c) != 1 || c[0].To != Low {
		t.Fatalf("held %+v", c)
	}
}

// An unknown device is ok; a forgotten one starts again.
func TestUnknownAndForgotten(t *testing.T) {
	tr := tracker()
	want(t, tr, "unknown", OK)
	tr.Report("rad", t0, Report{Flag: true})
	tr.Forget("rad")
	want(t, tr, "forgotten", OK)
	if c := tr.Tick(t0.Add(time.Hour)); len(c) != 0 {
		t.Fatalf("a forgotten device changed: %+v", c)
	}
}

// New batteries marked make a low or a weak device whose flag is off ok
// at once, its change returned; the rules of an ok device follow: the
// flag again makes it weak, held it makes it low, and the hour of the
// old flag gone makes no change of its own.
func TestReplaced(t *testing.T) {
	tr := tracker()
	tr.Report("rad", t0, Report{Flag: true, Valve: valve(0)})
	tr.Tick(t0.Add(HoldLow))
	off := t0.Add(time.Hour)
	tr.Report("rad", off, Report{Valve: valve(0)})
	want(t, tr, "the flag gone", Low)
	at := off.Add(5 * time.Minute)
	c := tr.Replaced("rad", at)
	if len(c) != 1 || c[0] != (Change{Device: "rad", From: Low, To: OK, At: at}) {
		t.Fatalf("a low device replaced: %+v", c)
	}
	want(t, tr, "replaced", OK)
	if c := tr.Tick(off.Add(ClearLow)); len(c) != 0 {
		t.Fatalf("the hour after the flag went: %+v", c)
	}
	if c := tr.Replaced("rad", at.Add(time.Minute)); len(c) != 0 {
		t.Fatalf("an ok device replaced: %+v", c)
	}

	again := off.Add(3 * time.Hour)
	if c := tr.Report("rad", again, Report{Flag: true, Valve: valve(0)}); len(c) != 1 || c[0].From != OK || c[0].To != Weak {
		t.Fatalf("the flag after the mark: %+v", c)
	}
	if c := tr.Replaced("rad", again.Add(time.Minute)); len(c) != 0 {
		t.Fatalf("a weak device with its flag on replaced: %+v", c)
	}
	want(t, tr, "the flag on", Weak)
	if c := tr.Tick(again.Add(HoldLow)); len(c) != 1 || c[0].To != Low {
		t.Fatalf("the flag held after the mark: %+v", c)
	}
	if c := tr.Replaced("rad", again.Add(HoldLow+time.Minute)); len(c) != 0 {
		t.Fatalf("a low device with its flag on replaced: %+v", c)
	}
	want(t, tr, "low with the flag on", Low)

	// A weak wall thermostat, its flag gone, is ok at once too, and
	// makes no change a day later, when its rule would have cleared it.
	tr.Report("wall", t0, Report{Flag: true})
	tr.Report("wall", t0.Add(time.Minute), Report{})
	if c := tr.Replaced("wall", t0.Add(2*time.Minute)); len(c) != 1 || c[0].Device != "wall" || c[0].From != Weak || c[0].To != OK {
		t.Fatalf("a weak device replaced: %+v", c)
	}
	if c := tr.Tick(t0.Add(ClearWall + time.Minute)); len(c) != 0 {
		t.Fatalf("a day after the mark: %+v", c)
	}

	// A device the tracker has not seen stays unseen.
	if c := tr.Replaced("new", t0); len(c) != 0 || tr.Level("new") != OK {
		t.Fatalf("an unknown device replaced: %+v", c)
	}
	tr.mu.Lock()
	_, seen := tr.devs["new"]
	tr.mu.Unlock()
	if seen {
		t.Fatal("an unknown device replaced is kept")
	}
}

// line is one reported state of the radiator thermostat "rad", its valve
// closed: when, and its flag.
type line struct {
	at   time.Time
	flag bool
}

// replay feeds lines to a new tracker, as the live server does with a
// Tick every minute between them where ticking, and as the rebuild at a
// start replays the log, with none, where not.
func replay(lines []line, ticking bool) *Tracker {
	tr := tracker()
	for i, l := range lines {
		if ticking && i > 0 {
			for at := lines[i-1].at.Add(time.Minute); at.Before(l.at); at = at.Add(time.Minute) {
				tr.Tick(at)
			}
		}
		tr.Report("rad", l.at, Report{Flag: l.flag, Valve: valve(0)})
	}
	return tr
}

// on18 is a time of Wednesday 2026-11-18, UTC.
func on18(h, m int) time.Time {
	return time.Date(2026, 11, 18, h, m, 0, 0, time.UTC)
}

// A battery's hourly flag on the owner's Cube (2026-11-18, AP
// BatteryReplay v1.0), replayed without a Tick, as the rebuild replays
// the log, is low, as live: the report that ended the flag held 20
// minutes applied the hold before it took the flag away.
func TestReplayedHoldIsLow(t *testing.T) {
	lines := []line{{on18(10, 2), true}, {on18(10, 14), false}, {on18(11, 2), true}, {on18(11, 22), false}, {on18(12, 2), true}}
	for _, ticking := range []bool{true, false} {
		if got := replay(lines, ticking).Level("rad"); got != Low {
			t.Fatalf("ticking %v: %s, want low", ticking, got)
		}
	}
}

// A low device whose flag stayed off over an hour, then came back,
// replayed without a Tick, is weak, as live: the report that brought the
// flag back applied the hour before it took the flag.
func TestReplayedClearIsWeak(t *testing.T) {
	lines := []line{{on18(10, 0), true}, {on18(10, 20), false}, {on18(11, 30), true}}
	for _, ticking := range []bool{true, false} {
		if got := replay(lines, ticking).Level("rad"); got != Weak {
			t.Fatalf("ticking %v: %s, want weak", ticking, got)
		}
	}
}

// A report applies the rules of time up to its time before it takes the
// flag, and returns every change in its order: the end of a flag held
// makes the device low, and the flag after a decalcification that
// passed without it makes a weak device ok, then weak again.
func TestReportAppliesTimeFirst(t *testing.T) {
	tr := tracker()
	tr.Report("rad", t0, Report{Flag: true, Valve: valve(0)})
	off := t0.Add(20 * time.Minute)
	if c := tr.Report("rad", off, Report{Valve: valve(0)}); len(c) != 1 || c[0] != (Change{Device: "rad", From: Weak, To: Low, At: off}) {
		t.Fatalf("the end of a flag held 20 minutes: %+v", c)
	}

	tr = tracker()
	tr.Report("rad", t0, Report{Flag: true, Valve: valve(0)})
	tr.Report("rad", t0.Add(3*time.Minute), Report{Valve: valve(0)})
	at := time.Date(2026, 11, 14, 13, 0, 0, 0, time.UTC) // after Saturday's decalcification
	c := tr.Report("rad", at, Report{Flag: true, Valve: valve(0)})
	if len(c) != 2 || c[0] != (Change{Device: "rad", From: Weak, To: OK, At: at}) || c[1] != (Change{Device: "rad", From: OK, To: Weak, At: at}) {
		t.Fatalf("the flag after the decalcification: %+v", c)
	}
}

// Restore sets the level the log recorded and returns nothing; a device
// it makes has no history until its first report, which starts its
// clocks; a level that is none of the three changes nothing.
func TestRestore(t *testing.T) {
	tr := tracker()
	tr.Report("rad", t0, Report{Flag: true, Valve: valve(0)})
	tr.Report("rad", t0.Add(5*time.Minute), Report{Valve: valve(0)})
	tr.Restore("rad", Low)
	want(t, tr, "restored low", Low)
	tr.Restore("rad", "empty")
	want(t, tr, "an unknown level", Low)

	tr = tracker()
	tr.Restore("new", "empty")
	if tr.Level("new") != OK || len(tr.devs) != 0 {
		t.Fatalf("an unknown level made a device: %+v", tr.devs)
	}
	tr.Restore("new", Low)
	if c := tr.Tick(t0.Add(48 * time.Hour)); len(c) != 0 || tr.Level("new") != Low {
		t.Fatalf("a restored device before its first report: %+v, %s", c, tr.Level("new"))
	}
	off := t0.Add(49 * time.Hour)
	if c := tr.Report("new", off, Report{Valve: valve(0)}); len(c) != 0 {
		t.Fatalf("its first report, the flag off: %+v", c)
	}
	if c := tr.Tick(off.Add(ClearLow - time.Minute)); len(c) != 0 {
		t.Fatalf("59 minutes after its first report: %+v", c)
	}
	if c := tr.Tick(off.Add(ClearLow)); len(c) != 1 || c[0].Device != "new" || c[0].To != OK {
		t.Fatalf("an hour after its first report: %+v", c)
	}
}

// A flag on through a gap of two hours makes the device low 15 minutes
// after the resumption, not at it (AP BatteryReplay v1.0, D4-A); Tick
// changes nothing while paused.
func TestGapHoldsFromResumption(t *testing.T) {
	tr := tracker()
	tr.Report("rad", t0, Report{Flag: true, Valve: valve(0)})
	if c := tr.Pause(t0.Add(5 * time.Minute)); len(c) != 0 {
		t.Fatalf("the pause after 5 minutes: %+v", c)
	}
	if c := tr.Tick(t0.Add(time.Hour)); len(c) != 0 {
		t.Fatalf("a Tick while paused: %+v", c)
	}
	back := t0.Add(2*time.Hour + 5*time.Minute)
	tr.Resume(back)
	if c := tr.Tick(back); len(c) != 0 {
		t.Fatalf("at the resumption: %+v", c)
	}
	if c := tr.Tick(back.Add(HoldLow - time.Minute)); len(c) != 0 {
		t.Fatalf("14 minutes after it: %+v", c)
	}
	if c := tr.Tick(back.Add(HoldLow)); len(c) != 1 || c[0].To != Low {
		t.Fatalf("15 minutes after it: %+v", c)
	}
}

// Pause applies the rules up to its time and returns the changes; a
// second Pause does nothing, the gap counting from the first.
func TestPauseEvaluates(t *testing.T) {
	tr := tracker()
	tr.Report("rad", t0, Report{Flag: true, Valve: valve(0)})
	at := t0.Add(20 * time.Minute)
	if c := tr.Pause(at); len(c) != 1 || c[0] != (Change{Device: "rad", From: Weak, To: Low, At: at}) {
		t.Fatalf("the pause of a flag held 20 minutes: %+v", c)
	}

	tr = tracker()
	tr.Report("rad", t0, Report{Flag: true, Valve: valve(0)})
	first := t0.Add(5 * time.Minute)
	tr.Pause(first)
	if c := tr.Pause(first.Add(50 * time.Second)); len(c) != 0 {
		t.Fatalf("a second pause: %+v", c)
	}
	back := first.Add(100 * time.Second) // GapMin and more after the first
	tr.Resume(back)
	if c := tr.Tick(t0.Add(HoldLow)); len(c) != 0 {
		t.Fatalf("15 minutes after the flag, through a gap of 100 s: %+v", c)
	}
	if c := tr.Tick(back.Add(HoldLow)); len(c) != 1 || c[0].To != Low {
		t.Fatalf("15 minutes after the gap: %+v", c)
	}
}

// A low device whose flag went off before a gap stays low until an hour
// after the gap; a report while paused resumes the tracker first.
func TestGapClearsFromResumption(t *testing.T) {
	tr := tracker()
	tr.Report("rad", t0, Report{Flag: true, Valve: valve(0)})
	tr.Tick(t0.Add(HoldLow))
	tr.Report("rad", t0.Add(20*time.Minute), Report{Valve: valve(0)})
	want(t, tr, "the flag gone", Low)
	tr.Pause(t0.Add(30 * time.Minute))
	back := t0.Add(3 * time.Hour)
	if c := tr.Report("rad", back, Report{Valve: valve(0)}); len(c) != 0 {
		t.Fatalf("the report that ends the gap: %+v", c)
	}
	if c := tr.Tick(back.Add(ClearLow - time.Minute)); len(c) != 0 {
		t.Fatalf("59 minutes after the gap: %+v", c)
	}
	if c := tr.Tick(back.Add(ClearLow)); len(c) != 1 || c[0].To != OK {
		t.Fatalf("an hour after the gap: %+v", c)
	}
}

// A weak device whose decalcification, or a long valve move, falls in a
// gap stays weak: only those after the gap count.
func TestGapHidesDecalcification(t *testing.T) {
	tr := tracker()
	tr.Report("rad", t0, Report{Flag: true, Valve: valve(0)})
	tr.Report("rad", t0.Add(3*time.Minute), Report{Valve: valve(0)})
	sat := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	tr.Pause(sat.Add(-time.Hour))
	back := sat.Add(time.Hour)
	if c := tr.Report("rad", back, Report{Valve: valve(100)}); len(c) != 0 {
		t.Fatalf("the report after the gap, the valve moved in it: %+v", c)
	}
	tr.Tick(back.Add(MoveQuiet))
	want(t, tr, "the decalcification and a valve move in the gap", Weak)
	tr.Tick(sat.Add(7*24*time.Hour + DecalcRun))
	want(t, tr, "the next decalcification", OK)
}

// A gap of GapMin or less counts as seen: no clock starts again, and a
// Resume without a Pause does nothing.
func TestShortGapCountsAsSeen(t *testing.T) {
	tr := tracker()
	tr.Report("rad", t0, Report{Flag: true, Valve: valve(0)})
	tr.Pause(t0.Add(10 * time.Minute))
	tr.Resume(t0.Add(10*time.Minute + 30*time.Second))
	tr.Resume(t0.Add(11 * time.Minute))
	if c := tr.Tick(t0.Add(HoldLow)); len(c) != 1 || c[0].To != Low {
		t.Fatalf("15 minutes after the flag, through 30 s unseen: %+v", c)
	}
}

// The next decalcification is after the time given, in its time zone.
func TestNextDecalc(t *testing.T) {
	sat := Decalc{Day: time.Saturday, Hour: 12}
	if got := nextDecalc(sat, t0, time.UTC); !got.Equal(time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)) {
		t.Fatalf("from Thursday %v", got)
	}
	at := time.Date(2026, 11, 14, 12, 0, 0, 0, time.UTC)
	if got := nextDecalc(sat, at, time.UTC); !got.Equal(at.AddDate(0, 0, 7)) {
		t.Fatalf("from the hour itself %v", got)
	}
}
