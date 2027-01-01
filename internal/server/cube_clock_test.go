// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The Cube's clock (AP ClockWakeup v1.1, Block 3): a greeting whose H line
// is more than 5 minutes off the server's clock in the Cube's zone warns
// once, whichever way the H line's lost seconds fall; one within settles
// the alert; a warning in the store stands after a restart. "Set the
// clocks" sends the v: with the server's time and the Cube's own rules,
// waits for the queue's normal holds alone, not for room for its estimate
// (AP ClockWakeup v1.2, D16-A), and needs the capability cubes; the
// Cube's view shows the estimate and the room left. The estimate is 1
// point per device the Cube holds a valid state for and 3 per other
// device (AP ClockWakeup v1.3, D19-D). The recorded
// greeting's H line says 2026-11-03
// 19:51, its C line the rules GMT and BST: in November the Cube's local
// time is UTC.

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// clockGreeting is the recorded greeting's Cube clock, in UTC.
var clockGreeting = time.Date(2026, 11, 3, 19, 51, 0, 0, time.UTC)

// clockLine is the v: of the fake's rules, GMT and BST, with the time at.
func clockLine(at time.Time) string {
	return "v:R01UAAAKAAMAAAAAQlNUAAADAAIAAA4Q," + cubeTimeHex(at)
}

// cubeTimeHex is at as v: carries it, written out here rather than with
// the builder: seconds since 2000-01-01 UTC, 8 hex digits.
func cubeTimeHex(at time.Time) string {
	const hex = "0123456789abcdef"
	n := uint32(at.Sub(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)) / time.Second)
	b := make([]byte, 8)
	for i := 7; i >= 0; i-- {
		b[i], n = hex[n&0xf], n>>4
	}
	return string(b)
}

// startClockCube starts a server with a store whose Cube's clock is
// checked against clock from at on, and waits for the first greeting's
// check. The store counts its own times on the same clock (storeOn): a
// row a test seeds is dated by it, and the real day, more than
// log.keep_days past it, would find that row too old and prune it.
func startClockCube(t *testing.T, at time.Time, opts ...startOpt) (*rig, *testkit.Clock) {
	t.Helper()
	clock := testkit.NewClock(at)
	r := startServer(t, append([]startOpt{stored(), storeOn(clock), clockChecked(clock.Now)}, opts...)...)
	waitClockChecks(t, r, 1)
	return r, clock
}

// clockChecks is how many greetings the server checked the clock of.
func clockChecks(r *rig) int { return r.rt.clockCheck.checks.n() }

// waitClockChecks waits until the server checked n greetings.
func waitClockChecks(t *testing.T, r *rig, n int) {
	t.Helper()
	waitSteps(t, "the check of the Cube's clock", &r.rt.clockCheck.checks, n)
}

// clockReconnect makes the server read a new greeting and waits until it
// checked its clock.
func clockReconnect(t *testing.T, r *rig) {
	t.Helper()
	n := clockChecks(r)
	if res := r.rt.queue.Enqueue(engine.Command{Key: "refresh", Reconnect: true}).Wait(context.Background()); res.Err != nil {
		t.Fatal(res.Err)
	}
	waitClockChecks(t, r, n+1)
}

// clockEvents are the Cube's log events of kind, oldest first.
func clockEvents(t *testing.T, r *rig, kind string) []event {
	t.Helper()
	var evs []event
	getJSON(t, r.ts, "", "/api/v1/cubes/KEQ0000100/log?level=debug&limit=500&kind="+kind, &evs)
	return evs
}

// clockOffOf is the Cube's view's clock_off and clock_estimate_pct.
func clockOffOf(t *testing.T, r *rig) (*clockOff, int) {
	t.Helper()
	v := clockView(t, r)
	return v.ClockOff, v.ClockEstimatePct
}

// clockView is the Cube's view.
func clockView(t *testing.T, r *rig) cubeView {
	t.Helper()
	var v cubeView
	getJSON(t, r.ts, "", "/api/v1/cubes/KEQ0000100", &v)
	return v
}

// clockAlerts are the levels of the cube_clock alerts.
func clockAlerts(t *testing.T, r *rig) []string {
	t.Helper()
	var v logAlertsView
	getJSON(t, r.ts, "", "/api/v1/log/alerts", &v)
	var out []string
	for _, a := range v.Alerts {
		if a.Kind == "cube_clock" {
			out = append(out, a.Level)
		}
	}
	return out
}

// clockDevicesSet applies st to the first n devices of the Cube's list, as
// their reports would, and has the server read the new greeting.
func clockDevicesSet(t *testing.T, r *rig, n int, st fakecube.State) {
	t.Helper()
	for _, d := range r.rt.client.Snapshot().Metadata().Devices[:n] {
		if err := r.fc.SetState(d.RFAddress, st); err != nil {
			t.Fatal(err)
		}
	}
	clockReconnect(t, r)
}

// A greeting more than 5 minutes off warns, ahead or behind, with the
// offset to the middle of the H line's minute; one within, the H line's
// minute allowed for, does not.
func TestCubeClockChecked(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name   string
		server time.Time // the server's clock at the greeting
		offset int       // the warning's offset_s; 0 for none
	}{
		{"ahead", clockGreeting.Add(-6 * time.Minute), 390},
		{"behind", clockGreeting.Add(6*time.Minute + 30*time.Second), -360},
		{"within", clockGreeting.Add(20 * time.Second), 0},
		{"within, its minute allowed for", clockGreeting.Add(5*time.Minute + 30*time.Second), 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r, _ := startClockCube(t, c.server)
			evs := clockEvents(t, r, "cube_clock")
			off, _ := clockOffOf(t, r)
			if c.offset == 0 {
				if len(evs) != 0 || off != nil {
					t.Fatalf("events %+v, clock_off %+v, want none", evs, off)
				}
				return
			}
			if len(evs) != 1 {
				t.Fatalf("events %+v, want one warning", evs)
			}
			e := evs[0]
			if e.Level != "warn" || e.Source != "cube" || e.Summary["state"] != clockStateOff || e.Summary["offset_s"] != float64(c.offset) ||
				e.Summary["cube_time"] != "2026-11-03 19:51" || e.Summary["server_time"] != c.server.Format(time.DateTime) {
				t.Fatalf("event %+v", e)
			}
			if off == nil || off.OffsetS != c.offset || off.CubeTime != "2026-11-03 19:51" || !off.Since.Equal(c.server) {
				t.Fatalf("clock_off %+v", off)
			}
			if a := clockAlerts(t, r); !slices.Equal(a, []string{"warn"}) {
				t.Fatalf("alerts %v", a)
			}
		})
	}
}

// The warning comes once in a run, the panel's figures following the
// newest greeting; a greeting within settles the alert, at info.
func TestCubeClockSettles(t *testing.T) {
	t.Parallel()
	t0 := clockGreeting.Add(-7 * time.Minute)
	r, clock := startClockCube(t, t0)
	clock.Add(time.Minute)
	clockReconnect(t, r)
	if evs := clockEvents(t, r, "cube_clock"); len(evs) != 1 || evs[0].Summary["offset_s"] != float64(450) {
		t.Fatalf("events %+v, the first greeting's warning alone", evs)
	}
	if off, _ := clockOffOf(t, r); off == nil || off.OffsetS != 390 || !off.Since.Equal(t0) {
		t.Fatalf("clock_off %+v, the newest greeting's offset since the first", off)
	}

	clock.Add(6*time.Minute + 20*time.Second)
	clockReconnect(t, r)
	evs := clockEvents(t, r, "cube_clock")
	if len(evs) != 2 || evs[1].Level != "info" || evs[1].Summary["state"] != clockStateOK || evs[1].Summary["offset_s"] != float64(10) ||
		evs[1].Summary["since"] != t0.Format(time.RFC3339) {
		t.Fatalf("events %+v", evs)
	}
	if off, _ := clockOffOf(t, r); off != nil {
		t.Fatalf("clock_off %+v after the clock agrees", off)
	}
	if a := clockAlerts(t, r); len(a) != 0 {
		t.Fatalf("alerts %v after the clock agrees", a)
	}
}

// A warning in the store stands after a restart, logged once; a first
// greeting within settles it.
func TestCubeClockSeededFromTheLog(t *testing.T) {
	t.Parallel()
	since := clockGreeting.Add(-24 * time.Hour)
	// The seed is dated more than log.keep_days before the real day, and
	// the store keeps it: it counts its times on the test's clock
	// (startClockCube gives it storeOn), so that the prune, which runs
	// once the alerts are settled, before the server's own lines are
	// written or after them, finds the seed within log.keep_days.
	seed := seedStore(func(st *store.Store, cubeID int64) {
		seedEvent(t, st, cubeID, event{Kind: "cube_clock", Source: "cube", Level: "warn", Time: since,
			Summary: map[string]any{"state": clockStateOff, "offset_s": 390, "cube_time": "2026-11-02 19:51", "server_time": "2026-11-02 19:45:00", "since": since.Format(time.RFC3339)}})
	})
	r, _ := startClockCube(t, clockGreeting.Add(-10*time.Minute), seed)
	if off, _ := clockOffOf(t, r); off == nil || !off.Since.Equal(since) {
		t.Fatalf("clock_off %+v, since the stored warning's", off)
	}
	if evs := clockEvents(t, r, "cube_clock"); len(evs) != 1 {
		t.Fatalf("events %+v, the stored one alone", evs)
	}

	r, _ = startClockCube(t, clockGreeting.Add(30*time.Second), seed)
	// The settling event waits in the store's queue for the writer, which
	// may not be up yet and does not answer a read until it is: the test
	// waits for it, as for any event the server emits after the start.
	var evs []event
	if !testkit.Within(testkit.Wait, func() bool { evs = clockEvents(t, r, "cube_clock"); return len(evs) >= 2 }) {
		t.Fatalf("events %+v, the stored warning not settled", evs)
	}
	if len(evs) != 2 || evs[1].Level != "info" || evs[1].Summary["since"] != since.Format(time.RFC3339) {
		t.Fatalf("events %+v, the stored warning settled", evs)
	}
}

// "Set the clocks" sends the v: with the server's time and the fake's
// rules, answers that the Cube accepted it with the estimate for the
// Cube's devices, logs the push, and reads the clock back.
func TestCubeClockSet(t *testing.T) {
	t.Parallel()
	at := clockGreeting.Add(20 * time.Second)
	r, _ := startClockCube(t, at)
	// 4 of the 6 devices answer, the other 2 are silent (the recorded
	// greeting has none that reports): 4 + 2 x 3 points
	clockDevicesSet(t, r, 4, fakecube.State{Reported: new(true)})
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	conns := r.fc.Connections()
	checks := clockChecks(r)
	_, estimate := clockOffOf(t, r)
	if v := clockView(t, r); v.ClockDevicesAnswering != 4 || v.ClockDevicesSilent != 2 {
		t.Fatalf("the view's clock_devices_answering %d and clock_devices_silent %d: want 4 and 2", v.ClockDevicesAnswering, v.ClockDevicesSilent)
	}
	code, out := do(t, r.ts, "POST", "/api/v1/cubes/KEQ0000100/clock", "")
	if code != http.StatusOK || out["accepted"] != true || out["line"] != clockLine(at) || out["time"] != at.Format(time.RFC3339) {
		t.Fatalf("answer %d %v", code, out)
	}
	devices, _ := out["devices"].(float64)
	if devices != 6 || out["devices_answering"] != float64(4) || out["devices_silent"] != float64(2) ||
		out["estimate_pct"] != float64(10) || estimate != 10 || out["budget"] == nil {
		t.Fatalf("answer %v, the view's estimate %d: want 4 devices answering at 1 point and 2 silent at 3", out, estimate)
	}
	if got := cubewatch.Strings(received.Since(sent, cubewatch.Except('l', 'q'))); !slices.Equal(got, []string{clockLine(at)}) {
		t.Fatalf("sent %v", got)
	}
	evs := clockEvents(t, r, "clock_set")
	if len(evs) != 1 || evs[0].Level != "info" || evs[0].Source != "cube" || evs[0].Summary["line"] != clockLine(at) ||
		evs[0].Summary["devices"] != float64(6) || evs[0].Summary["devices_answering"] != float64(4) ||
		evs[0].Summary["devices_silent"] != float64(2) || evs[0].Summary["estimate_pct"] != float64(10) {
		t.Fatalf("clock_set events %+v", evs)
	}
	// the read-back: a new greeting, its clock checked
	waitClockChecks(t, r, checks+1)
	if r.fc.Connections() <= conns {
		t.Fatal("no reconnect read the clock back")
	}
}

// The estimate is 1 point per device the Cube holds a valid state for and 3
// per device with no state or a link error, in the Cube's view and the
// clock route's answer alike (ClockWakeup.D19-D).
func TestCubeClockEstimateByAnswer(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name      string
		set       func(t *testing.T, r *rig)
		answering int
		estimate  int
	}{
		{"none answers", func(*testing.T, *rig) {}, 0, 18},
		{"all answer", func(t *testing.T, r *rig) { clockDevicesSet(t, r, 6, fakecube.State{Reported: new(true)}) }, 6, 6},
		{"one has a link error", func(t *testing.T, r *rig) {
			clockDevicesSet(t, r, 6, fakecube.State{Reported: new(true)})
			clockDevicesSet(t, r, 1, fakecube.State{LinkError: new(true)})
		}, 5, 8},
		{"one stops reporting", func(t *testing.T, r *rig) {
			clockDevicesSet(t, r, 6, fakecube.State{Reported: new(true)})
			clockDevicesSet(t, r, 1, fakecube.State{Reported: new(false)})
		}, 5, 8},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			at := clockGreeting.Add(20 * time.Second)
			r, _ := startClockCube(t, at)
			c.set(t, r)
			v := clockView(t, r)
			if v.ClockDevicesAnswering != c.answering || v.ClockDevicesSilent != 6-c.answering || v.ClockEstimatePct != c.estimate {
				t.Fatalf("the view: %d answering, %d silent, estimate %d; want %d, %d, %d", v.ClockDevicesAnswering, v.ClockDevicesSilent, v.ClockEstimatePct, c.answering, 6-c.answering, c.estimate)
			}
			code, out := do(t, r.ts, "POST", "/api/v1/cubes/KEQ0000100/clock", "")
			if code != http.StatusOK || out["devices"] != float64(6) || out["devices_answering"] != float64(c.answering) ||
				out["devices_silent"] != float64(6-c.answering) || out["estimate_pct"] != float64(c.estimate) {
				t.Fatalf("answer %d %v", code, out)
			}
		})
	}
}

// clockEstimate adds 1 point per device that answers and 3 per silent one.
func TestClockEstimate(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ answering, silent, want int }{
		{0, 0, 0}, {6, 0, 6}, {0, 6, 18}, {2, 5, 17}, {1, 0, 1}, {0, 1, 3},
	} {
		if got := clockEstimate(c.answering, c.silent); got != c.want {
			t.Errorf("clockEstimate(%d, %d) = %d, want %d", c.answering, c.silent, got, c.want)
		}
	}
}

// The v: goes at once at a duty cycle of 80 %, though its estimate, 18
// points with all 6 devices silent, is more than the 15 left below the
// queue's limit, which the Cube's view shows next to it; no hold comes
// (ClockWakeup.D16-A, ClockWakeup.D19-D).
func TestCubeClockGoesPastItsEstimate(t *testing.T) {
	t.Parallel()
	at := clockGreeting.Add(20 * time.Second)
	r, _ := startClockCube(t, at, withFake(func(fc *fakecube.Server) { fc.Duty = 0x50 })) // 80 %
	// A radiogram's answer reads the duty cycle.
	if code, out := do(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/6/setpoint", `{"mode":"auto"}`); code != 200 {
		t.Fatalf("setpoint: %d %v", code, out)
	}
	if v := clockView(t, r); v.ClockEstimatePct != 18 || v.ClockRoomPct != 15 {
		t.Fatalf("clock_estimate_pct %d, clock_room_pct %d: want 18 and 15", v.ClockEstimatePct, v.ClockRoomPct)
	}
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	code, out := do(t, r.ts, "POST", "/api/v1/cubes/KEQ0000100/clock", "")
	if code != http.StatusOK || out["accepted"] != true || out["line"] != clockLine(at) || out["estimate_pct"] != float64(18) {
		t.Fatalf("answer %d %v", code, out)
	}
	if got := cubewatch.Strings(received.Since(sent, cubewatch.Except('l', 'q'))); !slices.Equal(got, []string{clockLine(at)}) {
		t.Fatalf("sent %v", got)
	}
	if holds := clockEvents(t, r, "hold"); len(holds) != 0 {
		t.Fatalf("hold events %+v, want none", holds)
	}
}

// At a duty cycle of 95 % the v: waits as a radiogram does, the hold
// naming the duty cycle alone, and nothing goes within the hold; at its
// end, the budget read again, it carries the server's time as it goes.
func TestCubeClockWaitsForTheDutyCycle(t *testing.T) {
	t.Parallel()
	r, clock := startClockCube(t, clockGreeting.Add(20*time.Second),
		withFake(func(fc *fakecube.Server) { fc.Duty = 0x5f }), // 95 %
		editOptions(func(o *Options) { o.Queue.DutyWait = time.Millisecond }))
	// A radiogram's answer reads the duty cycle.
	if code, out := do(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/6/setpoint", `{"mode":"auto"}`); code != 200 {
		t.Fatalf("setpoint: %d %v", code, out)
	}
	if v := clockView(t, r); v.ClockRoomPct != 0 {
		t.Fatalf("clock_room_pct %d at the limit, want 0", v.ClockRoomPct)
	}
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	release := r.holdQueue()
	answered := make(chan reply, 1)
	go func() { answered <- tryDo(r.ts, "POST", "/api/v1/cubes/KEQ0000100/clock", "") }()
	r.queueHeld()
	if got := received.Since(sent, cubewatch.Except('l')); len(got) != 0 {
		t.Fatalf("sent within the hold: %v", cubewatch.Strings(got))
	}
	holds := clockEvents(t, r, "hold")
	if len(holds) != 1 || holds[0].Summary["duty_pct"] != float64(95) || holds[0].Summary["reason"] != engine.HoldDutyCycle || len(holds[0].Summary) != 3 {
		t.Fatalf("hold events %+v, want one at 95 %% with its reason, duty and end alone", holds)
	}
	clock.Add(2 * time.Minute)
	release()
	testkit.Eventually(t, "the clock's answer", func() bool { return len(answered) == 1 })
	a := <-answered
	if a.err != nil {
		t.Fatal(a.err)
	}
	at := clockGreeting.Add(2*time.Minute + 20*time.Second)
	if a.code != http.StatusOK || a.out["accepted"] != true || a.out["line"] != clockLine(at) {
		t.Fatalf("answer %d %v, want the line with the time at the hold's end", a.code, a.out)
	}
	if got := cubewatch.Strings(received.Since(sent, cubewatch.Except('l', 'q'))); !slices.Equal(got, []string{clockLine(at)}) {
		t.Fatalf("sent %v", got)
	}
}

// Setting the clocks needs the capability cubes (ClockWakeup.D2-A):
// without it 403, nothing sent; with it the v: goes.
func TestCubeClockNeedsCubes(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	st := r.s.opts.Store
	if _, err := st.AddRole(t.Context(), store.Role{Key: "keeper", Capabilities: []string{"read", "restart", "repair"}}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddRole(t.Context(), store.Role{Key: "admin", Capabilities: []string{"read", "cubes"}}, 0); err != nil {
		t.Fatal(err)
	}
	keeper, admin := userToken(t, st, "keeper", "keeper"), userToken(t, st, "admin", "admin")
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	code, text := callAPI(t, r.ts, "POST", "/api/v1/cubes/KEQ0000100/clock", keeper, "")
	if code != http.StatusForbidden || errorOf(text) != `capability "cubes" required` {
		t.Fatalf("keeper: %d %s", code, text)
	}
	if got := received.Since(sent, cubewatch.Except('l')); len(got) != 0 {
		t.Fatalf("keeper: sent %v", cubewatch.Strings(got))
	}
	if code, text = callAPI(t, r.ts, "POST", "/api/v1/cubes/KEQ0000100/clock", admin, ""); code != http.StatusOK {
		t.Fatalf("admin: %d %s", code, text)
	}
	if got := received.Since(sent, cubewatch.Except('l', 'q')); len(got) != 1 || got[0].Type != 'v' {
		t.Fatalf("admin: sent %v", cubewatch.Strings(got))
	}
}
