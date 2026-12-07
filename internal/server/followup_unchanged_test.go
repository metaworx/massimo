// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"fmt"
	"slices"
	"strconv"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
)

// A write that changes nothing has its follow-up end at the first re-read
// (AP SteadyTests v1.12, Block 58, D59-B); every other write is followed
// as before.

// followFive re-reads a written C line five times, as the product does,
// 30 ms apart.
var followFive = slices.Repeat([]time.Duration{30 * time.Millisecond}, 5)

// The log's lines of a follow-up's end: a write that changes nothing at
// its first re-read, every other write without a change at its last.
const (
	endedEarly = "device configuration unchanged by the write, its follow-up ended"
	endedLast  = "device configuration unchanged after the follow-up"
)

// following reports whether the follow-up still follows rf's C line.
func following(rt *runtime, rf cube.RFAddress) bool {
	f := rt.follow
	f.mu.Lock()
	defer f.mu.Unlock()
	_, ok := f.devices[rf]
	return ok
}

// ecoOf is the eco temperature of a radiator thermostat's C line.
func ecoOf(t *testing.T, rt *runtime, rf cube.RFAddress) float64 {
	t.Helper()
	c := rt.client.Snapshot().Config(rf)
	if c == nil || c.Thermostat == nil {
		t.Fatalf("no radiator thermostat configuration for %s", rf)
	}
	return c.Thermostat.EcoTemp
}

// ecoBody is a configuration write's body setting the eco temperature.
func ecoBody(eco float64) string {
	return `{"eco_temp":` + strconv.FormatFloat(eco, 'f', -1, 64) + `}`
}

// presetsAsShown is a 0x11 to rf with the presets its C line holds, as a
// client of the LAN proxy sends it.
func presetsAsShown(t *testing.T, rt *runtime, rf cube.RFAddress) cube.RadioCommand {
	t.Helper()
	th := rt.client.Snapshot().Config(rf).Thermostat
	m, err := cube.CmdSetTemperatures(cube.Target{RFAddress: rf}, cube.TemperatureSettings{Comfort: th.ComfortTemp, Eco: th.EcoTemp,
		Max: th.MaxSetpoint, Min: th.MinSetpoint, Offset: th.TempOffset, WindowOpen: th.WindowOpenTemp, WindowOpenMinutes: th.WindowOpenMins})
	if err != nil {
		t.Fatal(err)
	}
	c, err := cube.ParseRadioCommand(m.Data)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// putConfig writes a device's configuration and checks the answer's
// confirmation, any for "".
func putConfig(t *testing.T, r *rig, rf cube.RFAddress, body, confirmation string) {
	t.Helper()
	code, out := do(t, r.ts, "PUT", confirmBase+"/devices/"+rf.String()+"/config", body)
	if code != 200 || confirmation != "" && out["confirmation"] != confirmation {
		t.Fatalf("config %s %s: %d %v, want the confirmation %s", rf, body, code, out, confirmation)
	}
}

// A write that changes nothing is re-read once, and then no more: the
// API's, and a LAN proxy client's.
func TestUnchangedWriteReadOnce(t *testing.T) {
	t.Parallel()
	const rf = cube.RFAddress(0x0a0204)
	for _, tc := range []struct {
		name  string
		write func(t *testing.T, r *rig)
		reads int // the C line's reads from the write on
	}{
		// The writer's re-read after the Cube's answer, then the
		// follow-up's first.
		{"api", func(t *testing.T, r *rig) { putConfig(t, r, rf, ecoBody(ecoOf(t, r.rt, rf)), "confirmed") }, 2},
		{"proxy", func(t *testing.T, r *rig) { r.rt.proxyWrote(presetsAsShown(t, r.rt, rf)) }, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, confirming(time.Hour, 0, followFive...), withLog(nil))
			lines, logs := r.lines.Mark(), r.log.Mark()
			tc.write(t, r)
			logs = awaitEnd(t, r, logs, rf, endedEarly)
			if following(r.rt, rf) {
				t.Fatal("still followed after the follow-up's end")
			}
			if n := r.lines.Count(lines, lineIs("c:"+rf.String())); n != tc.reads {
				t.Fatalf("%d reads of the C line, want %d", n, tc.reads)
			}
			r.log.HasNot(t, logs, "a later end of the follow-up", testkit.Msg(endedLast, "device", rf.String()))
		})
	}
}

// awaitEnd waits for the log's line of rf's follow-up's end, msg, and
// returns the cursor after it.
func awaitEnd(t *testing.T, r *rig, from testkit.Cursor, rf cube.RFAddress, msg string) testkit.Cursor {
	t.Helper()
	_, next := r.log.Await(t, from, "the end of the follow-up of "+rf.String(), testkit.Msg(msg, "device", rf.String()))
	return next
}

// Every write but one that changes nothing, as far as the server can
// tell, keeps all five re-reads; so does a write that changes nothing to
// a device that may still take an earlier write.
func TestUnchangedWriteFollowedAsBefore(t *testing.T) {
	t.Parallel()
	const rf, wall = cube.RFAddress(0x0a0204), cube.RFAddress(0x0a0201)
	// from are the cursors of the fake's lines and of the log from the
	// write followed on.
	from := func(r *rig) (testkit.Cursor, testkit.Cursor) { return r.lines.Mark(), r.log.Mark() }
	for _, tc := range []struct {
		name  string
		write func(t *testing.T, r *rig) (lines, logs testkit.Cursor)
		dev   cube.RFAddress
		// reads are the C line's reads from the write followed on, at
		// least: an earlier follow-up's may come before it replaces it.
		reads int

		end string // the log's line of the follow-up's end
	}{
		{"a value changed and changed back before the device took it", func(t *testing.T, r *rig) (testkit.Cursor, testkit.Cursor) {
			t.Cleanup(r.fc.HoldApply()) // the device asleep
			eco := ecoOf(t, r.rt, rf)
			lines, logs := from(r)
			putConfig(t, r, rf, ecoBody(eco+1), "pending")
			putConfig(t, r, rf, ecoBody(eco), "confirmed")
			return lines, logs
		}, rf, 2 + 5, endedLast},
		{"a radiogram that does not decode", func(t *testing.T, r *rig) (testkit.Cursor, testkit.Cursor) {
			lines, logs := from(r)
			r.rt.proxyWrote(cube.RadioCommand{Command: cube.RFSetTemperatures, Target: cube.Target{RFAddress: rf}, Payload: []byte{0x28}})
			return lines, logs
		}, rf, 5, endedLast},
		{"a room group, which decodes to no value", func(t *testing.T, r *rig) (testkit.Cursor, testkit.Cursor) {
			lines, logs := from(r)
			r.rt.proxyWrote(cube.RadioCommand{Command: cube.RFSetGroupAddress, Target: cube.Target{RFAddress: rf}, Payload: []byte{0x02}})
			return lines, logs
		}, rf, 5, endedLast},
		{"a value changed, which the device took at once", func(t *testing.T, r *rig) (testkit.Cursor, testkit.Cursor) {
			eco := ecoOf(t, r.rt, rf)
			lines, logs := from(r)
			putConfig(t, r, rf, ecoBody(eco+1), "confirmed")
			return lines, logs
		}, rf, 1 + 5, endedLast},
		{"a value changed, the device asleep", func(t *testing.T, r *rig) (testkit.Cursor, testkit.Cursor) {
			t.Cleanup(r.fc.HoldApply())
			eco := ecoOf(t, r.rt, rf)
			lines, logs := from(r)
			putConfig(t, r, rf, ecoBody(eco+1), "pending")
			return lines, logs
		}, rf, 1 + 5, "write not shown by its devices in time"},
		{"a value unchanged beside a display mode, which the C line does not hold", func(t *testing.T, r *rig) (testkit.Cursor, testkit.Cursor) {
			w := r.rt.client.Snapshot().Config(wall).Wall
			body := fmt.Sprintf(`{"eco_temp":%s,"display_actual":%t}`, strconv.FormatFloat(w.EcoTemp, 'f', -1, 64), w.DisplayActual != nil && *w.DisplayActual)
			lines, logs := from(r)
			putConfig(t, r, wall, body, "")
			return lines, logs
		}, wall, 1 + 5, endedLast},
		{"after a follow-up for another reason, as of a pairing", func(t *testing.T, r *rig) (testkit.Cursor, testkit.Cursor) {
			eco := ecoOf(t, r.rt, rf)
			lines, logs := from(r)
			r.rt.afterWrite(rf)
			putConfig(t, r, rf, ecoBody(eco), "confirmed")
			return lines, logs
		}, rf, 1 + 5, endedLast},
		{"after a write not shown in time", func(t *testing.T, r *rig) (testkit.Cursor, testkit.Cursor) {
			t.Cleanup(r.fc.HoldApply())
			eco := ecoOf(t, r.rt, rf)
			_, earlier := from(r)
			putConfig(t, r, rf, ecoBody(eco+1), "pending")
			r.log.Await(t, earlier, "the earlier write's end", testkit.Msg("write not shown by its devices in time", "device", rf.String()))
			lines, logs := from(r)
			putConfig(t, r, rf, ecoBody(eco), "confirmed")
			return lines, logs
		}, rf, 1 + 5, endedLast},
		{"after a follow-up that never saw the C line change", func(t *testing.T, r *rig) (testkit.Cursor, testkit.Cursor) {
			_, earlier := from(r)
			r.rt.afterWrite(rf)
			r.log.Await(t, earlier, "the earlier follow-up's end", testkit.Msg(endedLast, "device", rf.String()))
			eco := ecoOf(t, r.rt, rf)
			lines, logs := from(r)
			putConfig(t, r, rf, ecoBody(eco), "confirmed")
			return lines, logs
		}, rf, 1 + 5, endedLast},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, confirming(time.Hour, 0, followFive...), withLog(nil))
			lines, logs := tc.write(t, r)
			r.log.Await(t, logs, "the end of the follow-up", testkit.Msg(tc.end, "device", tc.dev.String()))
			testkit.Eventually(t, "the follow-up's end", func() bool { return !following(r.rt, tc.dev) })
			if n := r.lines.Count(lines, lineIs("c:"+tc.dev.String())); n < tc.reads {
				t.Fatalf("%d reads of the C line, want %d at least", n, tc.reads)
			}
			r.log.HasNot(t, logs, "the follow-up ended early", testkit.Msg(endedEarly, "device", tc.dev.String()))
		})
	}
}

// The budget's reconnect after a write that changes nothing waits, as
// before, for when the follow-up's last re-read would have been, though
// the budget's own wait is shorter, as the product's two minutes are
// against its six of re-reads.
func TestUnchangedWriteBudgetAsBefore(t *testing.T) {
	t.Parallel()
	const rf = cube.RFAddress(0x0a0204)
	const delay, n = 60 * time.Millisecond, 5
	total := n * delay
	r := startServer(t, rooms(), withLog(nil), withOptions(Options{RefreshInterval: time.Hour, FollowUpDelays: slices.Repeat([]time.Duration{delay}, n),
		FollowUpReconnectGap: time.Millisecond}))
	f := r.rt.follow
	f.mu.Lock()
	f.settle = time.Millisecond
	f.mu.Unlock()
	logs := r.log.Mark()
	start := time.Now()
	putConfig(t, r, rf, ecoBody(ecoOf(t, r.rt, rf)), "confirmed")
	// The fake's S reply left a radiogram pending.
	rec, _ := r.log.Await(t, logs, "the budget refresh", testkit.Msg("budget refreshed after writes"))
	if r.fc.Connections() != 2 {
		t.Fatalf("%d connections, want 2", r.fc.Connections())
	}
	// The log's times have milliseconds.
	if rec.Time.Add(time.Millisecond).Before(start.Add(total)) {
		t.Fatalf("the budget refreshed %v after the write, before the follow-up's %v", rec.Time.Sub(start), total)
	}
}
