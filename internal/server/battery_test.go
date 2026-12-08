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

// rebuildRig is a server over a store and the rows a test writes into
// its Cube's log for the rebuild of the battery levels.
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
	rt := r.s.runtimes()[0]
	return &rebuildRig{t: t, s: r.s, st: r.st, id: rt.storeID.Load()}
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

// rebuild flushes the rows and rebuilds a new runtime's levels from them,
// as the next start does.
func (r *rebuildRig) rebuild() *runtime {
	r.t.Helper()
	if err := r.st.FlushEvents(context.Background()); err != nil {
		r.t.Fatal(err)
	}
	again := r.s.newRuntime(r.s.runtimes()[0].config(), "")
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
