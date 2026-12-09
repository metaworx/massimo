// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package devclock

import (
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// day is a day's programme: 17 °C until 06:00, 21 until 22:00, 17 until
// midnight.
var day = cube.DayProgram{{Temp: 17, Until: 6 * 60}, {Temp: 21, Until: 22 * 60}, {Temp: 17, Until: 24 * 60}}

// program is day on every day of the week but Sunday, which is 19 °C all
// day: the switch at Saturday's midnight is from 17 to 19, Sunday's from
// 19 to 17.
func program() *cube.WeekProgram {
	var w cube.WeekProgram
	for i := range w {
		w[i] = day
	}
	w[1] = cube.DayProgram{{Temp: 19, Until: 24 * 60}} // Sunday, the week starting on Saturday
	return &w
}

// local is a local time of the Cube's clock read as UTC, on Tuesday
// 2026-12-08.
func local(hhmm string) time.Time {
	t, err := time.Parse("2006-01-02 15:04", "2026-12-08 "+hhmm)
	if err != nil {
		panic(err)
	}
	return t
}

// tracker is a Tracker over program for every device, the Cube's zone UTC,
// no change of summer time, and a wall thermostat's return after 5
// minutes.
func tracker() *Tracker {
	w := program()
	return &Tracker{
		ProgramOf:   func(string) *cube.WeekProgram { return w },
		Local:       func(t time.Time) (time.Time, bool) { return t.UTC(), true },
		WallSilence: func() time.Duration { return 5 * time.Minute },
	}
}

// auto is a valid report in auto mode at setpoint.
func auto(setpoint float64) Report {
	return Report{Initialized: true, Valid: true, Auto: true, Setpoint: &setpoint, AutoDST: true}
}

// switched reports the device's change from 21 to 17 at Tuesday's switch
// point of 22:00 and from 17 to 21 at the next day's of 06:00, each seen
// lag after it: a clock lag behind gives two offsets that agree.
func switched(t *testing.T, tr *Tracker, dev string, lag time.Duration) {
	t.Helper()
	tr.Report(dev, local("21:00"), auto(21))
	if !tr.Report(dev, local("22:00").Add(lag), auto(17)) {
		t.Fatalf("%s: the switch at 22:00 seen %v later gave no offset", dev, lag)
	}
	if !tr.Report(dev, local("06:00").AddDate(0, 0, 1).Add(lag), auto(21)) {
		t.Fatalf("%s: the switch at 06:00 seen %v later gave no offset", dev, lag)
	}
}

// The switch points over midnight and within a day, those between two
// equal temperatures left out, and none at the midnight of a day that
// does not reach it.
func TestSwitches(t *testing.T) {
	t.Parallel()
	w := program()
	sat := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	got := Switches(w, sat.Add(-time.Hour), sat.Add(25*time.Hour))
	want := []Switch{
		{At: sat.Add(6 * time.Hour), From: 17, To: 21}, {At: sat.Add(22 * time.Hour), From: 21, To: 17},
		{At: sat.Add(24 * time.Hour), From: 17, To: 19}, // Saturday's midnight into Sunday
	}
	if len(got) != len(want) {
		t.Fatalf("Saturday: %+v, want %+v", got, want)
	}
	for i := range want {
		if !got[i].At.Equal(want[i].At) || got[i].From != want[i].From || got[i].To != want[i].To {
			t.Errorf("Saturday's switch %d: %+v, want %+v", i, got[i], want[i])
		}
	}
	short := program()
	short[3] = cube.DayProgram{{Temp: 17, Until: 6 * 60}, {Temp: 21, Until: 22 * 60}} // Tuesday ends at 22:00
	if got := Switches(short, local("21:00"), local("23:59")); len(got) != 0 {
		t.Errorf("a day that does not reach midnight: %+v", got)
	}
	if HasSwitch(&cube.WeekProgram{day, day, day, day, day, day, day}) != true {
		t.Error("a programme with switch points has none")
	}
	flat := cube.DayProgram{{Temp: 19, Until: 24 * 60}}
	if HasSwitch(&cube.WeekProgram{flat, flat, flat, flat, flat, flat, flat}) {
		t.Error("a programme of one temperature has a switch point")
	}
}

// A change matches the nearest switch point within 3 hours that goes
// from its old temperature to its new one: none further off, none of
// other temperatures.
func TestMatch(t *testing.T) {
	t.Parallel()
	w := program()
	for _, k := range []struct {
		name     string
		seen     string
		from, to float64
		want     string // "" for none
	}{
		{"20 minutes late", "22:20", 21, 17, "22:00"},
		{"20 minutes early", "21:40", 21, 17, "22:00"},
		{"2 h 59 min late", "00:59", 17, 21, ""}, // the next day's 06:00 is 5 h off, the switch at 22:00 the other way
		{"3 hours early", "19:00", 21, 17, "22:00"},
		{"more than 3 hours early", "18:59", 21, 17, ""},
		{"another temperature", "22:00", 21, 18, ""},
	} {
		s, ok := Match(w, local(k.seen), k.from, k.to)
		switch {
		case k.want == "" && ok:
			t.Errorf("%s: matched %s", k.name, s.At.Format("15:04"))
		case k.want != "" && (!ok || s.At.Format("15:04") != k.want):
			t.Errorf("%s: matched %s (%v), want %s", k.name, s.At.Format("15:04"), ok, k.want)
		}
	}
}

// A clock behind and a clock ahead: two switch points seen late, or
// early, by about the same give its offset, the newer one's; one alone
// gives none.
func TestClockBehindAndAhead(t *testing.T) {
	t.Parallel()
	tr := tracker()
	tr.Report("0a0101", local("21:00"), auto(21))
	tr.Report("0a0101", local("22:20"), auto(17))
	if c, _ := tr.Clock("0a0101", local("23:00")); c.Known || c.Why != "" {
		t.Fatalf("one switch point: %+v, want not known, no event", c)
	}
	switched(t, tr, "0a0102", 20*time.Minute)
	switched(t, tr, "0a0103", -20*time.Minute+30*time.Second)
	at := local("12:00").AddDate(0, 0, 1)
	if c, _ := tr.Clock("0a0102", at); !c.Known || c.By != -20*time.Minute || !c.Last.Switch.Equal(local("06:00").AddDate(0, 0, 1)) {
		t.Errorf("seen 20 minutes late: %+v, want 20 minutes behind", c)
	}
	if c, _ := tr.Clock("0a0103", at); !c.Known || c.By != 19*time.Minute+30*time.Second {
		t.Errorf("seen about 20 minutes early: %+v, want 19 min 30 s ahead", c)
	}
	if _, ok := tr.Clock("0a0199", at); ok {
		t.Error("a device not seen has a clock")
	}
}

// A change by hand that matches a switch point gives one offset, which
// makes no clock known, nor does a real switch point that disagrees with
// it: the next one that agrees with the real one does. A stray offset
// after that changes nothing shown.
func TestHandChangeDoesNotCount(t *testing.T) {
	t.Parallel()
	tr := tracker()
	dev := "0a0101"
	tr.Report(dev, local("20:00"), auto(21))
	tr.Report(dev, local("21:30"), auto(17)) // by hand, half an hour before the switch at 22:00
	if c, _ := tr.Clock(dev, local("21:31")); c.Known {
		t.Fatalf("a change by hand: %+v, want not known", c)
	}
	tr.Report(dev, local("05:00").AddDate(0, 0, 1), auto(17))
	tr.Report(dev, local("06:01").AddDate(0, 0, 1), auto(21)) // the real switch, a minute late
	if c, _ := tr.Clock(dev, local("07:00").AddDate(0, 0, 1)); c.Known {
		t.Fatalf("the change by hand and a real switch 29 minutes apart: %+v, want not known", c)
	}
	tr.Report(dev, local("22:02").AddDate(0, 0, 1), auto(17))
	c, _ := tr.Clock(dev, local("23:00").AddDate(0, 0, 1))
	if !c.Known || c.By != -2*time.Minute {
		t.Fatalf("two real switches a minute and two late: %+v, want 2 minutes behind", c)
	}
	tr.Report(dev, local("05:00").AddDate(0, 0, 2), auto(21)) // by hand, an hour before the switch at 06:00
	if c, _ := tr.Clock(dev, local("05:01").AddDate(0, 0, 2)); !c.Known || c.By != -2*time.Minute {
		t.Errorf("a stray offset: %+v, want still 2 minutes behind", c)
	}
}

// What gives no offset: a change in a greeting, in manual mode, from or
// to a state that is not valid, a change from manual to auto, and a
// device without a programme or the Cube's zone.
func TestNoOffset(t *testing.T) {
	t.Parallel()
	tr := tracker()
	manual := func(sp float64) Report { r := auto(sp); r.Auto = false; return r }
	greeting := auto(17)
	greeting.Greeting = true
	stale := auto(17)
	stale.Valid = false
	for _, k := range []struct {
		name   string
		before Report
		after  Report
	}{
		{"in a greeting", auto(21), greeting},
		{"in manual mode", manual(21), manual(17)},
		{"from manual to auto", manual(21), auto(17)},
		{"to a state out of date", auto(21), stale},
		{"from a state out of date", stale, auto(17)},
	} {
		dev := k.name
		tr.Report(dev, local("21:00"), k.before)
		if tr.Report(dev, local("22:00"), k.after) {
			t.Errorf("%s: an offset", k.name)
		}
	}
	none := &Tracker{ProgramOf: func(string) *cube.WeekProgram { return nil }, Local: func(t time.Time) (time.Time, bool) { return t, true }}
	none.Report("x", local("21:00"), auto(21))
	if none.Report("x", local("22:00"), auto(17)) {
		t.Error("without a programme: an offset")
	}
	nozone := tracker()
	nozone.Local = func(time.Time) (time.Time, bool) { return time.Time{}, false }
	nozone.Report("x", local("21:00"), auto(21))
	if nozone.Report("x", local("22:00"), auto(17)) {
		t.Error("without the Cube's zone: an offset")
	}
}

// The events that can change a clock make it not known from then, with
// their cause, and an offset seen before one counts no more, whichever
// the tracker is given first: new batteries, a v: with the time for every
// device, one not seen yet included, a Cube restart, a wall thermostat
// back after its silence, the Cube's change of summer time for a device
// that does not switch by itself.
func TestResets(t *testing.T) {
	t.Parallel()
	after := local("12:00").AddDate(0, 0, 1)

	tr := tracker()
	switched(t, tr, "0a0101", 20*time.Minute)
	tr.Reset("0a0101", local("23:00"), Batteries) // between the two offsets
	if c, _ := tr.Clock("0a0101", after); c.Known || c.Why != Batteries || !c.Since.Equal(local("23:00")) {
		t.Errorf("new batteries: %+v, want not known since 23:00", c)
	}

	tr = tracker()
	switched(t, tr, "0a0101", 20*time.Minute)
	tr.ResetAll(local("23:00"), ClockSet)
	tr.Report("0a0102", local("21:00"), auto(21))
	if tr.Report("0a0102", local("22:20"), auto(17)) {
		t.Error("a switch point seen before a v: with the time given first: an offset")
	}
	tr.Report("0a0102", local("06:20").AddDate(0, 0, 1), auto(21))
	for _, dev := range []string{"0a0101", "0a0102"} {
		if c, _ := tr.Clock(dev, after); c.Known || c.Why != ClockSet || !c.Since.Equal(local("23:00")) {
			t.Errorf("%s, a v: with the time: %+v, want not known since it", dev, c)
		}
	}

	tr = tracker()
	switched(t, tr, "0a0101", 3*time.Minute)
	tr.Report("0a0101", after, Report{}) // the entry without values
	if c, _ := tr.Clock("0a0101", after); c.Known || c.Why != CubeRestart || !c.Since.Equal(after) {
		t.Errorf("a Cube restart: %+v, want not known since it", c)
	}

	tr = tracker()
	wall := func(r Report) Report { r.Wall = true; return r }
	tr.Report("0a0101", local("21:00"), wall(auto(21)))
	tr.Report("0a0101", local("22:02"), wall(auto(17)))
	tr.Report("0a0101", local("05:00").AddDate(0, 0, 1), wall(auto(17)))
	tr.Report("0a0101", local("06:02").AddDate(0, 0, 1), wall(auto(21)))
	if c, _ := tr.Clock("0a0101", after); !c.Known {
		t.Fatalf("the wall thermostat before its silence: %+v, want known", c)
	}
	silent := wall(auto(21))
	silent.Valid = false
	tr.Report("0a0101", local("08:00").AddDate(0, 0, 1), silent)
	tr.Report("0a0101", local("08:04").AddDate(0, 0, 1), wall(auto(21)))
	if c, _ := tr.Clock("0a0101", after); !c.Known {
		t.Errorf("back after 4 minutes: %+v, want still known", c)
	}
	tr.Report("0a0101", local("09:00").AddDate(0, 0, 1), silent)
	back := local("09:10").AddDate(0, 0, 1)
	tr.Report("0a0101", back, wall(auto(21)))
	if c, _ := tr.Clock("0a0101", after); c.Known || c.Why != WallReturn || !c.Since.Equal(back) {
		t.Errorf("back after 10 minutes: %+v, want not known since then", c)
	}

	tr = tracker()
	summer := local("02:00").AddDate(0, 0, 1)
	tr.LastSwitch = func(now time.Time) (time.Time, bool) { return summer, !now.Before(summer) }
	switched(t, tr, "0a0101", 2*time.Minute)
	noDST := func(r Report) Report { r.AutoDST = false; return r }
	tr.Report("0a0102", local("21:00"), noDST(auto(21)))
	tr.Report("0a0102", local("22:02"), noDST(auto(17)))
	tr.Report("0a0102", local("06:02").AddDate(0, 0, 1), noDST(auto(21)))
	if c, _ := tr.Clock("0a0101", after); !c.Known {
		t.Errorf("a device that switches summer time itself: %+v, want known", c)
	}
	if c, _ := tr.Clock("0a0102", after); c.Known || c.Why != TimeChange || !c.Since.Equal(summer) {
		t.Errorf("a device that does not: %+v, want not known since the switch", c)
	}
}

// A reset given after the offsets it comes between, as a rebuild may
// give them, drops those before it alone; one older than the latest
// changes nothing.
func TestResetOrder(t *testing.T) {
	t.Parallel()
	tr := tracker()
	switched(t, tr, "0a0101", 10*time.Minute)
	tr.Report("0a0101", local("22:10").AddDate(0, 0, 1), auto(17))
	tr.Reset("0a0101", local("23:00"), Batteries)
	tr.Reset("0a0101", local("22:30"), ClockSet) // older: no effect on the cause
	c, _ := tr.Clock("0a0101", local("23:00").AddDate(0, 0, 1))
	if !c.Known || c.By != -10*time.Minute {
		t.Fatalf("the two offsets after the reset: %+v, want 10 minutes behind", c)
	}
	tr.Forget("0a0101")
	if _, ok := tr.Clock("0a0101", local("23:00")); ok {
		t.Error("a device forgotten has a clock")
	}
}
