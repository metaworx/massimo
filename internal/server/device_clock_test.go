// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/battery"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/view"
)

// clockDay is a Tuesday in the rooms fixture's winter time, GMT: the
// server's clock is the Cube's zone's. The radiator thermostats'
// programme there says 12 °C until 18:20, 21 until 20:15, 17 until 22:10,
// 12 until midnight, the same on Wednesday.
var clockDay = time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)

// dayAt is a time of day days after clockDay.
func dayAt(days int, hhmm string) time.Time {
	t, err := time.Parse("15:04", hhmm)
	if err != nil {
		panic(err)
	}
	return clockDay.AddDate(0, 0, days).Add(time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute)
}

// clockRig is a driftRig whose server's clock, the state events' times,
// is the test's: the devices' clocks are estimated on it.
type clockRig struct {
	*driftRig
	now *testkit.Clock
}

// startClocks starts a clockRig with the server's clock at start, and the
// store's too (storeOn): the rows the server writes are dated by that
// clock, and the real day, more than log.keep_days past it, would find
// them too old and prune them as a restart's start begins. The options
// are startDrift's, with a store and the room checks on their own clock.
func startClocks(t *testing.T, start time.Time, opts ...startOpt) *clockRig {
	t.Helper()
	now := testkit.NewClock(start)
	edit := func(o *Options) { o.clock = kitClock{now} }
	clock := &checkClock{}
	all := append([]startOpt{rooms(), stored(), storeOn(now), withOptions(Options{PollInterval: 50 * time.Millisecond, driftClock: clock.now, driftEvery: -1}),
		editOptions(edit)}, opts...)
	return &clockRig{driftRig: &driftRig{rig: startServer(t, all...), clock: clock}, now: now}
}

// at moves the server's clock on to at, sets rf's mode and setpoint on
// the fake Cube, and waits until the pump has handled its state.
func (r *clockRig) at(at time.Time, rf cube.RFAddress, mode string, setpoint float64) {
	r.t.Helper()
	if d := at.Sub(r.now.Now()); d > 0 {
		r.now.Add(d)
	}
	r.set(rf, mode, setpoint)
	r.rt.pumpSync(r.t)
}

// deviceClock is rf's clock as GET …/devices/{rf} shows it.
func (r *clockRig) deviceClock(rf cube.RFAddress) view.Clock {
	r.t.Helper()
	var d view.Device
	if code := getJSON(r.t, r.ts, "", "/api/v1/cubes/KEQ0000100/devices/"+rf.String(), &d); code != 200 || d.Clock == nil {
		r.t.Fatalf("GET %s: %d, clock %v", rf, code, d.Clock)
	}
	return *d.Clock
}

// problems are the radio addresses of the Cube's problems (GET
// /api/v1/cubes).
func (r *clockRig) problems() []string {
	r.t.Helper()
	var cubes []struct {
		Serial   string        `json:"serial"`
		Problems []view.Device `json:"problems"`
	}
	getJSON(r.t, r.ts, "", "/api/v1/cubes", &cubes)
	var out []string
	for _, c := range cubes {
		for _, p := range c.Problems {
			out = append(out, p.RFAddress)
		}
	}
	return out
}

// behind makes each device's clock by behind: it shows the switch
// points of 20:15 and 22:10 that late (from 20 °C in auto, the
// fixture's).
func (r *clockRig) behind(by time.Duration, rfs ...cube.RFAddress) {
	r.t.Helper()
	for _, step := range []struct {
		at       time.Time
		setpoint float64
	}{{dayAt(0, "20:00"), 21}, {dayAt(0, "20:15").Add(by), 17}, {dayAt(0, "22:10").Add(by), 12}} {
		for _, rf := range rfs {
			r.at(step.at, rf, "auto", step.setpoint)
		}
	}
}

// wantClock checks a clock's level and offset.
func wantClock(t *testing.T, what string, c view.Clock, level string, offset time.Duration) {
	t.Helper()
	if c.Level != level || c.OffsetS == nil || *c.OffsetS != int(offset/time.Second) || c.Seen == nil {
		t.Errorf("%s: %+v (offset %v), want %s at %v", what, c, ptrOr(c.OffsetS), level, offset)
	}
}

// ptrOr is *p, or 0 for nil.
func ptrOr(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

// A device that shows two switch points of its programme in auto mode
// the same minutes early or late has its clock known that far ahead or
// behind (AP ClockWakeup v1.1, Block 5, D8-A): its view says so with the
// level by the settings, warn from 15 minutes, error from 30; its Cube
// lists it among its problems at either, and the log has a clock event
// at warn naming the level, an alert. One switch point alone says
// nothing yet.
func TestDeviceClockAheadAndBehind(t *testing.T) {
	t.Parallel()
	r := startClocks(t, dayAt(0, "17:00"))
	const ahead, behind = cube.RFAddress(0x0a0205), cube.RFAddress(0x0a0204)
	r.at(dayAt(0, "17:00"), ahead, "auto", 12)
	r.at(dayAt(0, "18:00"), ahead, "auto", 21) // 12 to 21 at 18:20
	if c := r.deviceClock(ahead); c.Level != clockUnknown || c.Why != "waiting" {
		t.Fatalf("one switch point: %+v, want unknown, waiting", c)
	}
	r.at(dayAt(0, "19:55"), ahead, "auto", 17) // 21 to 17 at 20:15
	wantClock(t, "20 minutes ahead", r.deviceClock(ahead), clockWarn, 20*time.Minute)

	r.behind(40*time.Minute, behind)
	wantClock(t, "40 minutes behind", r.deviceClock(behind), clockError, -40*time.Minute)
	if got := r.problems(); !slices.Equal(got, []string{"0a0204", "0a0205"}) {
		t.Fatalf("problems %v, want both devices", got)
	}

	evs := r.events("clock")
	if len(evs) != 2 || evs[0].Device != "0a0205" || evs[0].Level != "warn" || evs[0].Summary["level"] != clockWarn ||
		evs[0].Summary["offset_s"] != float64(1200) || evs[1].Device != "0a0204" || evs[1].Summary["level"] != clockError ||
		evs[1].Summary["offset_s"] != float64(-2400) || evs[1].Summary["switch_at"] != "2026-12-08 22:10" {
		t.Fatalf("clock events %+v", evs)
	}
	if got := alertKinds(t, r.ts); slices.Index(got, "clock") < 0 {
		t.Fatalf("alerts %v, want the clock's", got)
	}
	if c := r.deviceClock(0x0a0206); c.Level != clockUnknown || c.Why != "waiting" {
		t.Fatalf("a device that switched nothing: %+v", c)
	}
}

// A setpoint changed by hand in auto mode, to a temperature that is no
// change of the programme, says nothing of the clock; nor does a change
// in manual mode, whose device's clock says why it is not known.
func TestDeviceClockHandAndManual(t *testing.T) {
	t.Parallel()
	r := startClocks(t, dayAt(0, "20:00"))
	const hand, manual = cube.RFAddress(0x0a0204), cube.RFAddress(0x0a0205)
	r.at(dayAt(0, "20:00"), hand, "auto", 21)
	r.at(dayAt(0, "20:20"), hand, "auto", 23) // by hand, near 20:15
	r.at(dayAt(0, "22:12"), hand, "auto", 19) // by hand, near 22:10
	if c := r.deviceClock(hand); c.Level != clockUnknown || c.Why != "waiting" {
		t.Errorf("changes by hand: %+v, want unknown, waiting", c)
	}
	r.at(dayAt(0, "22:13"), manual, "manual", 17)
	r.at(dayAt(0, "22:20"), manual, "manual", 12)
	if c := r.deviceClock(manual); c.Level != clockUnknown || c.Why != "not_auto" {
		t.Errorf("manual mode: %+v, want unknown, not_auto", c)
	}
	if evs := r.events("clock"); len(evs) != 0 {
		t.Fatalf("clock events %+v", evs)
	}
}

// New batteries marked make the device's clock not known since then, and
// "Set the clocks" every device's; the clock event at warn stays an
// alert until the device's next clock event at ok, which two switch
// points on time give and which settles it (ClockWakeup.D10-A).
func TestDeviceClockResetsAndSettles(t *testing.T) {
	t.Parallel()
	r := startClocks(t, dayAt(0, "17:00"))
	const dev, other = cube.RFAddress(0x0a0204), cube.RFAddress(0x0a0205)
	r.behind(20*time.Minute, dev, other)
	wantClock(t, "behind", r.deviceClock(dev), clockWarn, -20*time.Minute)

	on, off := true, false
	if err := r.fc.SetState(other, fakecube.State{BatteryLow: &on}); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "the weak level", func() bool { return r.rt.battery.Level(other.String()) == battery.Weak })
	if err := r.fc.SetState(other, fakecube.State{BatteryLow: &off}); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "the flag gone", func() bool { st, _ := r.rt.client.Snapshot().State(other); return !st.BatteryLow })
	r.rt.pumpSync(t)
	r.now.Add(time.Minute)
	if code, out := do(t, r.ts, "POST", "/api/v1/cubes/KEQ0000100/devices/0a0205/battery", replacedBody); code != 200 || out["changed"] != true {
		t.Fatalf("new batteries: %d %v", code, out)
	}
	marked := r.now.Now()
	if c := r.deviceClock(other); c.Level != clockUnknown || c.Why != "batteries" || c.Since == nil || !c.Since.Equal(marked) {
		t.Errorf("after new batteries: %+v, want unknown since %v", c, marked)
	}
	wantClock(t, "the other device", r.deviceClock(dev), clockWarn, -20*time.Minute)

	r.now.Add(10 * time.Minute)
	code, out := do(t, r.ts, "POST", "/api/v1/cubes/KEQ0000100/clock", "")
	if code != 200 || out["accepted"] != true {
		t.Fatalf("set the clocks: %d %v", code, out)
	}
	set := r.now.Now()
	for _, rf := range []cube.RFAddress{dev, other} {
		if c := r.deviceClock(rf); c.Level != clockUnknown || c.Why != "clock_set" || c.Since == nil || !c.Since.Equal(set) {
			t.Errorf("%s after the clocks set: %+v, want unknown since %v", rf, c, set)
		}
	}
	if got := r.problems(); len(got) != 0 {
		t.Errorf("problems %v after the clocks set", got)
	}
	if got := alertKinds(t, r.ts); slices.Index(got, "clock") < 0 {
		t.Fatalf("alerts %v: the clock's settled by the reset", got)
	}

	r.at(dayAt(1, "18:21"), dev, "auto", 21) // Wednesday, 12 to 21 at 18:20
	r.at(dayAt(1, "20:16"), dev, "auto", 17)
	wantClock(t, "a minute behind", r.deviceClock(dev), clockOK, -time.Minute)
	evs := r.events("clock")
	if n := len(evs); n != 3 || evs[n-1].Device != "0a0204" || evs[n-1].Level != "info" || evs[n-1].Summary["level"] != clockOK || evs[n-1].Summary["from"] != clockWarn {
		t.Fatalf("clock events %+v", evs)
	}
	if got := alertKinds(t, r.ts); len(slices.DeleteFunc(slices.Clone(got), func(k string) bool { return k != "clock" })) != 1 {
		t.Fatalf("alerts %v, want the other device's clock alone", got)
	}
}

// A low level ok again by the battery rules says new batteries too, a
// weak one ok again does not: a flag that comes and goes is no change.
func TestDeviceClockLowLevelOK(t *testing.T) {
	t.Parallel()
	r := startClocks(t, dayAt(0, "17:00"))
	const dev = cube.RFAddress(0x0a0204)
	r.behind(20*time.Minute, dev)
	at := r.now.Now()
	r.s.emitBattery(r.rt, []battery.Change{{Device: dev.String(), From: battery.Weak, To: battery.OK, At: at}})
	wantClock(t, "weak to ok", r.deviceClock(dev), clockWarn, -20*time.Minute)
	r.s.emitBattery(r.rt, []battery.Change{{Device: dev.String(), From: battery.Low, To: battery.OK, At: at}})
	if c := r.deviceClock(dev); c.Level != clockUnknown || c.Why != "batteries" || c.Since == nil || !c.Since.Equal(at) {
		t.Fatalf("low to ok: %+v, want unknown since %v", c, at)
	}
	st, _ := r.newest("battery").State.(map[string]any)
	if c, _ := st["clock"].(map[string]any); c["why"] != "batteries" {
		t.Fatalf("the battery event's state %v, want the reset's clock", st)
	}
}

// The devices' clocks come back from the log at the server's start: the
// states and resets of the last week, and each device's level from its
// newest clock event, so that the start writes no clock event again.
func TestDeviceClockRebuild(t *testing.T) {
	t.Parallel()
	r := startClocks(t, dayAt(0, "17:00"))
	const dev = cube.RFAddress(0x0a0204)
	r.behind(20*time.Minute, dev)
	wantClock(t, "before the restart", r.deviceClock(dev), clockWarn, -20*time.Minute)
	if err := r.st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	r.stop()

	r2 := startClocks(t, dayAt(0, "23:30"), again(r.rig))
	wantClock(t, "after the restart", r2.deviceClock(dev), clockWarn, -20*time.Minute)
	if evs := r2.events("clock"); len(evs) != 1 {
		t.Fatalf("clock events %+v, want the first start's alone", evs)
	}
}

// The levels are the settings clock_warn and clock_error, which apply at
// once; the error must be above the warning (ClockWakeup.D9-A).
func TestDeviceClockLimits(t *testing.T) {
	t.Parallel()
	r := startClocks(t, dayAt(0, "17:00"))
	const dev = cube.RFAddress(0x0a0204)
	r.behind(20*time.Minute, dev)
	wantClock(t, "the defaults", r.deviceClock(dev), clockWarn, -20*time.Minute)
	if code, out := do(t, r.ts, "PUT", "/api/v1/settings", `{"clock_warn":"5m","clock_error":"10m"}`); code != 200 {
		t.Fatalf("PUT %d %v", code, out)
	}
	wantClock(t, "error from 10 minutes", r.deviceClock(dev), clockError, -20*time.Minute)
	if code, out := do(t, r.ts, "PUT", "/api/v1/settings", `{"clock_warn":"30m"}`); code != 400 || out["code"] != "setting_error_not_above_warning" {
		t.Fatalf("a warning above the error: %d %v", code, out)
	}
	if code, out := do(t, r.ts, "PUT", "/api/v1/settings", `{"clock_warn":"25m","clock_error":null}`); code != 200 {
		t.Fatalf("PUT %d %v", code, out)
	}
	if c := r.deviceClock(dev); c.Level != clockOK {
		t.Fatalf("under the warning: %+v", c)
	}
	for _, bad := range []string{`{"clock_warn":"4m"}`, `{"clock_error":"4h"}`} {
		if code, out := do(t, r.ts, "PUT", "/api/v1/settings", bad); code != 400 {
			t.Errorf("%s: %d %v", bad, code, out)
		}
	}
}
