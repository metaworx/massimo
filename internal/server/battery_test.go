// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/battery"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/view"
)

// A device's battery flag makes it weak (AP LegacyLogs v1.0, Block 11):
// its view says so, its log has the change as a battery event, and a
// runtime started anew over the same store rebuilds the level from the
// log's state rows.
func TestBatteryLevel(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored(), withOptions(Options{PollInterval: 100 * time.Millisecond}))
	fc, ts, s, st := r.fc, r.ts, r.s, r.st
	var d deviceDetail
	// 0a010d has no state in the fixture, and so no level.
	if getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/devices/0a010d", &d) != 200 || d.Battery != "" {
		t.Fatalf("before its report: %+v", d.Device)
	}
	on := true
	m := logMark(t, ts)
	if err := fc.SetState(0x0a010d, fakecube.State{Reported: &on, BatteryLow: &on}); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "the weak level", func() bool {
		return getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/devices/0a010d", &d) == 200 && d.Battery == "weak"
	})
	logAfter(t, m, "the battery event", logLine("battery", "0a010d"))
	var devs []deviceDetail
	if getJSON(t, ts, "", "/api/v1/cubes/KEQ0000100/devices", &devs) != 200 {
		t.Fatal("device list")
	}
	for _, dv := range devs {
		if dv.RFAddress == "0a010d" && dv.Battery != "weak" {
			t.Fatalf("the list's device %+v", dv.Device)
		}
	}

	if err := st.FlushEvents(context.Background()); err != nil {
		t.Fatal(err)
	}
	rt := s.runtimes()[0]
	again := s.newRuntime(rt.cfg, "")
	s.rebuildBattery(context.Background(), again)
	if l := again.battery.Level("0a010d"); l != battery.Weak {
		t.Fatalf("rebuilt from the log: %s", l)
	}
}

// rebuildSerial is the Cube whose log a rebuild test writes: a row of
// the store that no runtime serves, so that the test's rows are its log
// alone.
const rebuildSerial = "KEQ0000300"

// rebuildRig is a server over a store and the rows a test writes into
// the log of rebuildSerial for the rebuild of the battery levels.
type rebuildRig struct {
	t  *testing.T
	s  *Server
	st *store.Store
	id int64
}

// startRebuild starts a server over a store for a rebuild test.
func startRebuild(t *testing.T) *rebuildRig {
	t.Helper()
	r := startServer(t, stored())
	row, err := r.st.AddCube(t.Context(), store.Cube{Serial: rebuildSerial}, 0)
	if err != nil {
		t.Fatal(err)
	}
	return &rebuildRig{t: t, s: r.s, st: r.st, id: row.ID}
}

// state writes a state row of the radiator thermostat dev, reported, its
// valve closed, with its flag.
func (r *rebuildRig) state(dev string, at time.Time, flag bool) {
	zero := 0
	r.st.AddEvent(storedEvent(r.id, event{Kind: "state", Source: "device", Device: dev, Time: at,
		State: view.Device{RFAddress: dev, Type: cube.DeviceRadiatorThermostat, Reported: true, State: &view.State{BatteryLow: flag, ValvePct: &zero}}}))
}

// level writes a battery row of dev, the live tracker's change to level.
func (r *rebuildRig) level(dev string, at time.Time, from, to battery.Level) {
	r.st.AddEvent(storedEvent(r.id, event{Kind: "battery", Source: "device", Device: dev, Time: at,
		Summary: map[string]any{"level": string(to), "from": string(from)}}))
}

// connected writes the Cube's connected row with its cause, and the
// down_for_s of a loss where down is not 0.
func (r *rebuildRig) connected(at time.Time, cause string, down time.Duration) {
	sum := map[string]any{"cause": cause}
	if down > 0 {
		sum["down_for_s"] = int(down / time.Second)
	}
	r.st.AddEvent(storedEvent(r.id, event{Kind: "connected", Source: "cube", Time: at, Summary: sum}))
}

// row writes a row of the Cube of the kind given, a hello or a
// disconnected row.
func (r *rebuildRig) row(at time.Time, kind string) {
	r.st.AddEvent(storedEvent(r.id, event{Kind: kind, Source: "cube", Time: at}))
}

// rebuild flushes the rows and rebuilds a new runtime's levels from them,
// as the next start does.
func (r *rebuildRig) rebuild() *runtime {
	r.t.Helper()
	if err := r.st.FlushEvents(context.Background()); err != nil {
		r.t.Fatal(err)
	}
	again := r.s.newRuntime(CubeConfig{Serial: rebuildSerial, StoreID: r.id}, "")
	r.s.rebuildBattery(context.Background(), again)
	return again
}

// A low device whose flag went off before a restart is low after it (AP
// BatteryReplay v1.0, Block 2): the rebuild restores the log's level
// line, so that the flag's next episode of 15 minutes changes nothing
// and writes no battery line, where the rebuild had made it weak and
// the episode low again, with its notification.
func TestBatteryRebuildKeepsLow(t *testing.T) {
	t.Parallel()
	r := startRebuild(t)
	const dev = "0a0b01"
	now := time.Now()
	r.state(dev, now.Add(-40*time.Minute), true)
	r.level(dev, now.Add(-25*time.Minute), battery.Weak, battery.Low)
	r.state(dev, now.Add(-20*time.Minute), false)
	r.connected(now.Add(-10*time.Minute), cubelan.CauseStart, 0)
	again := r.rebuild()
	if l := again.battery.Level(dev); l != battery.Low {
		t.Fatalf("rebuilt: %s, want low", l)
	}
	zero := 0
	on := now.Add(time.Minute)
	c := again.battery.Report(dev, on, battery.Report{Flag: true, Valve: &zero})
	c = append(c, again.battery.Tick(on.Add(battery.HoldLow))...)
	c = append(c, again.battery.Report(dev, on.Add(battery.HoldLow+time.Minute), battery.Report{Valve: &zero})...)
	if len(c) != 0 {
		t.Fatalf("the next episode's changes, each a battery line: %+v", c)
	}
}

// A rebuild over a long loss, a start and a short loss (AP BatteryReplay
// v1.0, Block 3): the time the server did not see the Cube does not
// count, the short loss does, and the rebuild ends paused, so that its
// first connection resumes it. A's flag is on through all of it, B low
// with its flag off before it.
func TestBatteryRebuildOverGaps(t *testing.T) {
	t.Parallel()
	r := startRebuild(t)
	const a, b = "0a0b02", "0a0b03"
	now := time.Now()
	ago := func(d time.Duration) time.Time { return now.Add(-d) }
	r.state(b, ago(240*time.Minute), true)
	r.level(b, ago(225*time.Minute), battery.Weak, battery.Low)
	r.state(b, ago(220*time.Minute), false)
	r.state(a, ago(200*time.Minute), true)
	r.row(ago(195*time.Minute), "disconnected")
	r.connected(ago(75*time.Minute), cubelan.CauseLoss, 2*time.Hour)
	// The server stopped, and started again; its greeting's states come
	// before its connected row.
	r.row(ago(30*time.Minute), "hello")
	greet := ago(30*time.Minute - time.Second)
	r.state(a, greet, true)
	r.state(b, greet, false)
	r.connected(ago(30*time.Minute-2*time.Second), cubelan.CauseStart, 0)
	r.row(ago(25*time.Minute), "disconnected")
	last := ago(25*time.Minute - 20*time.Second)
	r.connected(last, cubelan.CauseLoss, 20*time.Second)
	again := r.rebuild()
	tr := again.battery
	if la, lb := tr.Level(a), tr.Level(b); la != battery.Weak || lb != battery.Low {
		t.Fatalf("rebuilt: A %s, B %s; want weak and low", la, lb)
	}
	if c := tr.Tick(now); len(c) != 0 {
		t.Fatalf("a Tick before the first connection: %+v", c)
	}
	tr.Resume(last.Add(30 * time.Second)) // within GapMin: seen
	if c := tr.Tick(greet.Add(battery.HoldLow - time.Second)); len(c) != 0 {
		t.Fatalf("A's flag 15 minutes since the start but a second: %+v", c)
	}
	if c := tr.Tick(greet.Add(battery.HoldLow)); len(c) != 1 || c[0].Device != a || c[0].To != battery.Low {
		t.Fatalf("A's flag 15 minutes since the start: %+v", c)
	}
	if c := tr.Tick(greet.Add(battery.ClearLow - time.Second)); len(c) != 0 {
		t.Fatalf("B's flag off an hour since the start but a second: %+v", c)
	}
	if c := tr.Tick(greet.Add(battery.ClearLow)); len(c) != 1 || c[0].Device != b || c[0].To != battery.OK {
		t.Fatalf("B's flag off an hour since the start: %+v", c)
	}
}

// A live loss and return of the Cube (AP BatteryReplay v1.0, Block 3):
// the pump pauses the levels' rules at the disconnected event and resumes
// them at the reconnection, so that a flag on through the loss holds from
// the return; a pause that finds the flag held makes the device low, its
// battery line in the log.
func TestBatteryLiveLoss(t *testing.T) {
	t.Parallel()
	// The events' times are the fake clock's, whole seconds, which the
	// log keeps exactly; the real minute's Tick comes at most seconds
	// after its start, and behind it once it moves, and changes nothing.
	clock := testkit.NewClock(time.Now().Truncate(time.Second))
	r := startServer(t, stored(), withOptions(Options{PollInterval: 100 * time.Millisecond, clock: kitClock{clock}}))
	fc, ts := r.fc, r.ts
	rt := r.s.runtimes()[0]
	on := true
	if err := fc.SetState(0x0a010d, fakecube.State{Reported: &on, BatteryLow: &on}); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "the weak level", func() bool { return rt.battery.Level("0a010d") == battery.Weak })

	clock.Add(5 * time.Minute)
	m := logMark(t, ts)
	fc.Pause()
	_, m = logAfter(t, m, "the loss", logLine("disconnected", ""))
	clock.Add(2 * time.Hour)
	if err := fc.Resume(); err != nil {
		t.Fatal(err)
	}
	_, m = logAfter(t, m, "the return", logLine("connected", ""))
	back := clock.Now()
	if c := rt.battery.Tick(back.Add(battery.HoldLow - time.Minute)); len(c) != 0 {
		t.Fatalf("14 minutes after the return: %+v", c)
	}

	clock.Add(battery.HoldLow)
	fc.Pause()
	ev, _ := logAfter(t, m, "the low line at the next loss", logLine("battery", "0a010d"))
	if ev.Summary["level"] != "low" || !ev.Time.Equal(back.Add(battery.HoldLow)) {
		t.Fatalf("the battery line: %+v", ev)
	}
}
