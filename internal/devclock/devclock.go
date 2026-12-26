// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package devclock estimates each thermostat's clock from what it
// reports (AP ClockWakeup v1.1, Block 5, D8-A).
//
// No line of the Cube carries a device's clock. A thermostat in auto mode
// changes its setpoint at its week programme's switch points by its own
// clock, so the time the server sees its setpoint change from one
// period's temperature to the next's, against that switch point read by
// the server's clock in the Cube's time zone, is how far the device's
// clock is off: seen at 21:40 for a switch at 22:00, it is 20 minutes
// ahead. A change seen within Window of a matching switch point counts,
// the nearest one where several match. The time seen is the server's
// poll's, every 10 s by default, plus however long the device's report of
// its change takes to reach the Cube: a wall thermostat reports about
// every 3 minutes (docs/cube-protocol.md, "How devices report"), so its
// offset may read up to 3 minutes behind; how soon a radiator thermostat
// reports a change of its own was not measured. An offset is therefore
// said in whole minutes, and one under a few minutes says nothing.
//
// A change by hand in auto mode that happens to equal the next period's
// temperature near a switch point gives an offset too, so one offset
// says nothing: two that agree within Agree make the clock known, the
// newer one's offset its value, and a stray one that agrees with none
// changes nothing shown. An event that can change a device's clock makes
// it not known again, and only offsets seen after it count: new batteries
// and a wall thermostat back after a silence, a Cube restart, which the
// device's entry shows by losing its values, a v: with the time through
// Massimo, which the Cube pushes to its devices, and, for a device that
// does not switch summer time by itself, the Cube's last change of
// summer or winter time. A device in manual or vacation mode, one whose
// programme has one temperature throughout, and one that does not report
// give no offset.
//
// The tracker keeps its offsets in memory; the server rebuilds them at
// its start from its log's device states, which Report takes as it takes
// them live (internal/server, device_clock.go). An offset or a reset
// whose time lies before the device's latest reset is dropped, so that a
// reset counts whichever of them the tracker is given first.
package devclock

import (
	"slices"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/roomorder"
)

// The rules' times and how many offsets are kept.
const (
	// Window is how far from a switch point of its programme a change of
	// a device's setpoint may be seen to count as that switch point's: a
	// clock off by more is not estimated.
	Window = 3 * time.Hour
	// Agree is how far apart two offsets may lie to agree: wider than a
	// wall thermostat's 3 minutes between its reports.
	Agree = 5 * time.Minute
	// Keep is how many offsets are kept per device since its last reset.
	Keep = 8
)

// The levels' defaults (ClockWakeup.D9-A): a warning from 15 minutes off,
// an error from 30, so that a missed change of summer or winter time is an
// error with room to spare.
const (
	DefaultWarn  = 15 * time.Minute
	DefaultError = 30 * time.Minute
)

// Why says why a device's clock is not known: an event that can change
// it, or what gives no estimate.
type Why string

// The events that can change a device's clock, since which it is not
// known.
const (
	Batteries   Why = "batteries"    // new batteries marked, or a low level ok again by the server's rules
	WallReturn  Why = "wall_return"  // a wall thermostat back after a silence, as after new batteries
	TimeChange  Why = "time_change"  // the Cube's change of summer or winter time, for a device that does not switch by itself
	CubeRestart Why = "cube_restart" // the Cube restarted: the device's entry lost its values
	ClockSet    Why = "clock_set"    // the Cube's time set through Massimo, which it pushes to its devices
)

// What gives no estimate, where no such event did.
const (
	NoReport Why = "no_report" // the Cube holds no current report of the device
	NotAuto  Why = "not_auto"  // the device is not in auto mode
	NoSwitch Why = "no_switch" // its programme has one temperature throughout
	Waiting  Why = "waiting"   // no two switch points seen that agree yet
)

// Switch is a switch point of a week programme: at At, a local time of
// the Cube's clock read as UTC, its temperature goes from From to To.
type Switch struct {
	At       time.Time
	From, To float64
}

// Switches lists w's switch points from from to to, both local times of
// the Cube's clock read as UTC, in their order: where a period's
// temperature differs from the next one's, at midnight too. A day whose
// programme does not reach midnight has no switch there.
func Switches(w *cube.WeekProgram, from, to time.Time) []Switch {
	if w == nil {
		return nil
	}
	var out []Switch
	first := time.Date(from.Year(), from.Month(), from.Day(), 0, 0, 0, 0, time.UTC)
	for day := first.AddDate(0, 0, -1); !day.After(to); day = day.AddDate(0, 0, 1) {
		points := roomorder.ProgramDay(w, day)
		for i, p := range points {
			at := day.Add(time.Duration(p.Until) * time.Minute)
			next := 0.0
			switch {
			case i+1 < len(points):
				next = points[i+1].Temp
			case p.Until >= 24*60:
				tomorrow := roomorder.ProgramDay(w, day.AddDate(0, 0, 1))
				if len(tomorrow) == 0 {
					continue
				}
				next = tomorrow[0].Temp
			default:
				continue
			}
			if next != p.Temp && !at.Before(from) && !at.After(to) {
				out = append(out, Switch{At: at, From: p.Temp, To: next})
			}
		}
	}
	return out
}

// Match is the switch point of w that a change of the setpoint from from
// to to, seen at local, a time of the server's clock in the Cube's zone
// read as UTC, is: of those within Window that go from from to to, the
// nearest; false for none.
func Match(w *cube.WeekProgram, local time.Time, from, to float64) (Switch, bool) {
	var best Switch
	found := false
	for _, s := range Switches(w, local.Add(-Window), local.Add(Window)) {
		if s.From != from || s.To != to {
			continue
		}
		if !found || abs(local.Sub(s.At)) < abs(local.Sub(best.At)) {
			best, found = s, true
		}
	}
	return best, found
}

// HasSwitch reports whether w has a switch point in its week: a
// programme of one temperature throughout gives no estimate.
func HasSwitch(w *cube.WeekProgram) bool {
	start := time.Date(2026, 1, 3, 0, 0, 0, 0, time.UTC) // a Saturday, the devices' first day
	return len(Switches(w, start, start.AddDate(0, 0, 7))) > 0
}

// Report is what the tracker reads of one state of a thermostat.
type Report struct {
	// Wall says the device is a wall thermostat.
	Wall bool
	// Initialized says the Cube holds values for the device: its entry
	// valid, or out of date with its last report's; an entry without
	// them is one the Cube restarted without hearing the device since.
	Initialized bool
	// Valid says the Cube heard the device lately (its entry's valid
	// bit); the values below are read only then.
	Valid    bool
	Auto     bool
	Setpoint *float64
	AutoDST  bool // the device switches summer time by itself
	// Greeting says the state was read in a connection's greeting: a
	// change in it may have come any time since the last connection.
	Greeting bool
}

// Offset is one switch point seen: At when the server saw it, by its own
// clock; Switch the switch point, a local time of the Cube's clock read as
// UTC; By how far the device's clock is ahead, negative behind: the switch
// point minus the server's time in the Cube's zone when it saw it.
type Offset struct {
	At     time.Time
	Switch time.Time
	By     time.Duration
}

// Clock is a device's clock as the tracker estimates it: known, with
// how far it is ahead (By, negative behind, to the second as seen) and
// the offset that made it so (Last); else not known, Since the event
// that can have changed it, which Why names, or with neither where none
// has come.
type Clock struct {
	Known bool
	By    time.Duration
	Last  Offset
	Since time.Time
	Why   Why
}

// Tracker keeps the clocks of one Cube's devices. It is safe for
// concurrent use.
type Tracker struct {
	// ProgramOf returns a device's week programme, nil where it has none
	// or it is unknown; Local the server's time t in the Cube's zone,
	// read as UTC, false where the Cube's time-zone rules are not known;
	// LastSwitch the Cube's last change of summer or winter time at or
	// before t, false for none; WallSilence how long a wall thermostat
	// is without a valid state before its return counts. Each is asked
	// when it is needed, so that it reads the configuration as it is
	// then.
	ProgramOf   func(dev string) *cube.WeekProgram
	Local       func(t time.Time) (time.Time, bool)
	LastSwitch  func(t time.Time) (time.Time, bool)
	WallSilence func() time.Duration

	mu   sync.Mutex
	devs map[string]*device
	all  reset // the latest reset of every device: a v: with the time
}

// reset is an event that can change a device's clock, and when.
type reset struct {
	at  time.Time
	why Why
}

// device is one device's offsets since its latest reset, and what its
// last report said, for the next one.
type device struct {
	reset   reset
	offsets []Offset // oldest first, at most Keep

	seen        bool // a report taken
	initialized bool
	valid       bool
	auto        bool
	setpoint    *float64
	autoDST     bool
	silent      time.Time // a wall thermostat without a valid state since; zero while it has one
}

// Report takes one state of a device seen at the time at and returns
// whether it gave an offset: a change of its setpoint in auto mode, both
// it and the state before it valid, outside a greeting, that matches a
// switch point of its programme (Match). A state whose entry lost its
// values after one with them says the Cube restarted, and a wall
// thermostat valid again after WallSilence without that it came back,
// as after new batteries: each makes the clock not known from at.
func (t *Tracker) Report(dev string, at time.Time, r Report) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	d := t.device(dev)
	if d.seen && d.initialized && !r.Initialized {
		d.resetAt(at, CubeRestart)
	}
	if r.Wall {
		switch {
		case !r.Valid && d.valid && d.silent.IsZero():
			d.silent = at
		case r.Valid && !d.silent.IsZero():
			if t.WallSilence != nil && at.Sub(d.silent) >= t.WallSilence() {
				d.resetAt(at, WallReturn)
			}
			d.silent = time.Time{}
		}
	}
	took := false
	if !r.Greeting && d.valid && r.Valid && d.auto && r.Auto && d.setpoint != nil && r.Setpoint != nil && *d.setpoint != *r.Setpoint {
		took = t.offset(dev, d, at, *d.setpoint, *r.Setpoint)
	}
	d.seen, d.initialized, d.valid = true, r.Initialized, r.Valid
	if r.Valid {
		d.auto, d.autoDST = r.Auto, r.AutoDST
		d.setpoint = nil
		if r.Setpoint != nil {
			d.setpoint = new(*r.Setpoint)
		}
	}
	return took
}

// offset matches a change from from to to, seen at at, to a switch point
// of dev's programme and keeps its offset; t.mu is held.
func (t *Tracker) offset(dev string, d *device, at time.Time, from, to float64) bool {
	if t.ProgramOf == nil || t.Local == nil || at.Before(t.resetOf(d).at) {
		return false
	}
	w := t.ProgramOf(dev)
	local, ok := t.Local(at)
	if w == nil || !ok {
		return false
	}
	s, ok := Match(w, local, from, to)
	if !ok {
		return false
	}
	d.offsets = append(d.offsets, Offset{At: at, Switch: s.At, By: s.At.Sub(local)})
	slices.SortStableFunc(d.offsets, func(a, b Offset) int { return a.At.Compare(b.At) })
	if n := len(d.offsets); n > Keep {
		d.offsets = slices.Delete(d.offsets, 0, n-Keep)
	}
	return true
}

// Reset makes dev's clock not known from at, for why: the offsets seen
// before it no longer count. A reset older than the device's latest
// changes nothing.
func (t *Tracker) Reset(dev string, at time.Time, why Why) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.device(dev).resetAt(at, why)
}

// ResetAll makes every device's clock not known from at, for why, those
// the tracker has not seen yet included: a v: with the time, which the
// Cube pushes to all its devices.
func (t *Tracker) ResetAll(at time.Time, why Why) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if at.After(t.all.at) {
		t.all = reset{at: at, why: why}
	}
	for _, d := range t.devs {
		d.drop(at)
	}
}

// Clock returns dev's clock at now: known where two offsets since its
// latest reset agree within Agree, the newest such its value; else not
// known since that reset. For a device that does not switch summer time
// by itself, the Cube's last change of it is a reset too. False for a
// device the tracker has not seen.
func (t *Tracker) Clock(dev string, now time.Time) (Clock, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	d, ok := t.devs[dev]
	if !ok {
		return Clock{}, false
	}
	r := t.resetOf(d)
	if !d.autoDST && t.LastSwitch != nil {
		if at, ok := t.LastSwitch(now); ok && at.After(r.at) {
			r = reset{at: at, why: TimeChange}
		}
	}
	var since []Offset
	for _, o := range d.offsets {
		if !o.At.Before(r.at) {
			since = append(since, o)
		}
	}
	for k := len(since) - 1; k > 0; k-- {
		for j := k - 1; j >= 0; j-- {
			if abs(since[k].By-since[j].By) <= Agree {
				return Clock{Known: true, By: since[k].By, Last: since[k]}, true
			}
		}
	}
	return Clock{Since: r.at, Why: r.why}, true
}

// Forget drops a device, one removed from the Cube.
func (t *Tracker) Forget(dev string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.devs, dev)
}

// resetOf is d's latest reset, its own or every device's; t.mu is held.
func (t *Tracker) resetOf(d *device) reset {
	if t.all.at.After(d.reset.at) {
		return t.all
	}
	return d.reset
}

func (t *Tracker) device(dev string) *device {
	if t.devs == nil {
		t.devs = map[string]*device{}
	}
	d, ok := t.devs[dev]
	if !ok {
		d = &device{}
		t.devs[dev] = d
	}
	return d
}

// resetAt takes a reset of the device at at, where it is its latest.
func (d *device) resetAt(at time.Time, why Why) {
	if at.After(d.reset.at) {
		d.reset = reset{at: at, why: why}
	}
	d.drop(at)
}

// drop leaves out the offsets seen before at.
func (d *device) drop(at time.Time) {
	d.offsets = slices.DeleteFunc(d.offsets, func(o Offset) bool { return o.At.Before(at) })
}

func abs(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}
