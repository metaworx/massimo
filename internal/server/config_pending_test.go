// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// Configuration writes while an earlier one is on its way (AP
// ConfigWrites v1.0, Block 2).

// sentConfig is what the s: lines set, by device and field, the last
// line of each counting, as the devices are left once they took them.
func sentConfig(t *testing.T, lines []cube.Message) map[cube.RFAddress]map[string]any {
	t.Helper()
	out := map[cube.RFAddress]map[string]any{}
	for _, m := range lines {
		c, err := cube.ParseRadioCommand(m.Data)
		if err != nil {
			t.Fatal(err)
		}
		_, want, ok := configWant(c)
		if !ok {
			t.Fatalf("no configuration line: %s", m)
		}
		if out[c.Target.RFAddress] == nil {
			out[c.Target.RFAddress] = map[string]any{}
		}
		for f, v := range want {
			out[c.Target.RFAddress][f] = v
		}
	}
	return out
}

// A configuration write made while an earlier one of the same radiogram
// is on its way keeps what the earlier one set.
func TestConfigWriteKeepsThePendingOne(t *testing.T) {
	t.Parallel()
	const dev = 0x0a0204 // a radiator thermostat of room 2
	for _, c := range []struct {
		name, path1, body1, path2, body2 string
		want                             map[string]any
	}{
		{"room 0x11", "/rooms/2/config", `{"comfort_temp":23.5}`, "/rooms/2/config", `{"eco_temp":15.5}`, map[string]any{cfgComfort: 23.5, cfgEco: 15.5}},
		{"room 0x12", "/rooms/2/config", `{"boost_minutes":10}`, "/rooms/2/config", `{"max_valve_pct":80}`, map[string]any{cfgBoostMins: 10, cfgMaxValve: 80}},
		{"device 0x11", "/devices/0a0204/config", `{"temp_offset":1.5}`, "/devices/0a0204/config", `{"eco_temp":15.5}`, map[string]any{cfgOffset: 1.5, cfgEco: 15.5}},
		{"device then room", "/devices/0a0204/config", `{"temp_offset":1.5}`, "/rooms/2/config", `{"comfort_temp":23.5}`, map[string]any{cfgOffset: 1.5, cfgComfort: 23.5}},
		{"room then device", "/rooms/2/config", `{"comfort_temp":23.5}`, "/devices/0a0204/config", `{"temp_offset":1.5}`, map[string]any{cfgOffset: 1.5, cfgComfort: 23.5}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, confirming(time.Hour, 0, time.Hour))
			release := r.fc.HoldApply() // the devices asleep: the first write stays on its way
			t.Cleanup(release)
			from := r.lines.Mark()
			for _, w := range [][2]string{{c.path1, c.body1}, {c.path2, c.body2}} {
				if code, out := do(t, r.ts, "PUT", confirmBase+w[0], w[1]); code != 200 || out["confirmation"] != "pending" {
					t.Fatalf("PUT %s %s: %d %v", w[0], w[1], code, out)
				}
			}
			got := sentConfig(t, r.lines.Since(from, cubewatch.Type('s')))[dev]
			for f, v := range c.want {
				if got[f] != v {
					t.Errorf("%s: the device is left with %v, want %v", f, got[f], v)
				}
			}
		})
	}
}

// The same of two writes that both wait in the queue: the second is built
// before the Cube has the first.
func TestConfigWriteKeepsTheWaitingOne(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Hour, 0, time.Hour),
		withFake(func(fc *fakecube.Server) { fc.SetFreeSlots(2) }),
		editOptions(func(o *Options) { o.Queue.SlotWait = testkit.Scale(500 * time.Millisecond) }))
	release := r.fc.HoldApply()
	t.Cleanup(release)
	// The first radio command learns the budget: 2 slots free.
	r.rt.queue.Enqueue(engine.Command{Lines: []cube.Message{setpointLine2(t)}}).Wait(t.Context())
	from := r.lines.Mark()
	first := make(chan int, 1)
	go func() {
		rec := putUntil(t, r, testkit.Scale(10*time.Second), confirmBase+"/rooms/2/config", `{"comfort_temp":23.5}`)
		first <- rec.Code
	}()
	testkit.Eventually(t, "the first write in the queue", func() bool {
		return r.rt.queue.Pending(func(c engine.Command) bool { return c.Key == "config:room:2" })
	})
	if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0204/config", `{"eco_temp":15.5}`); code != 200 {
		t.Fatalf("the second write: %d %v", code, out)
	}
	if code := <-first; code != 200 {
		t.Fatalf("the first write: %d", code)
	}
	got := sentConfig(t, r.lines.Since(from, cubewatch.Type('s')))[0x0a0204]
	if got[cfgComfort] != 23.5 || got[cfgEco] != 15.5 {
		t.Fatalf("the device is left with comfort %v and eco %v, want 23.5 and 15.5", got[cfgComfort], got[cfgEco])
	}
}

// A configuration write that was reported not confirmed is no longer on
// its way: the next write starts from what the device shows (D3-A).
func TestConfigWriteLeavesTheUnconfirmedOne(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Hour, 0, shortFollow...))
	r.fc.SetDeaf(0x0a0204, true)
	shows := r.rt.client.Snapshot().Config(0x0a0204).Thermostat.ComfortTemp
	if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0204/config", `{"comfort_temp":23.5}`); code != 200 || shows == 23.5 {
		t.Fatalf("the first write, over %v: %d %v", shows, code, out)
	}
	waitUnconfirmed(t, r.ts, "not_confirmed")
	from := r.lines.Mark()
	if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0204/config", `{"eco_temp":15.5}`); code != 200 {
		t.Fatalf("the second write: %d %v", code, out)
	}
	got := sentConfig(t, r.lines.Since(from, cubewatch.Type('s')))[0x0a0204]
	if got[cfgComfort] != shows || got[cfgEco] != 15.5 {
		t.Fatalf("sent comfort %v and eco %v, want %v and 15.5", got[cfgComfort], got[cfgEco], shows)
	}
}
