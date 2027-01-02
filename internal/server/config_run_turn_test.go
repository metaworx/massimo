// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// fakeUnit is a unit by its two answers.
type fakeUnit struct{ open, air bool }

func (u *fakeUnit) pending() bool { return u.open }
func (u *fakeUnit) onAir() bool   { return u.air }

func TestRunTurn(t *testing.T) {
	t.Parallel()
	var turn runTurn
	a, b, c := &configRun{id: "a"}, &configRun{id: "b"}, &configRun{id: "c"}
	now := time.Now()
	take := func(what string, run *configRun, u turnUnit, ok, own bool) {
		t.Helper()
		if gotOK, gotOwn := turn.take(turnAsk{owner: run, unit: u, limit: time.Minute}, now); gotOK != ok || gotOwn != own {
			t.Errorf("%s: %v %v, want %v %v", what, gotOK, gotOwn, ok, own)
		}
	}
	a1, a2, b1, c1 := &fakeUnit{open: true}, &fakeUnit{open: true}, &fakeUnit{open: true}, &fakeUnit{open: true}
	take("the first", a, a1, true, false)
	take("its next command", a, a1, true, false)
	take("another Cube", b, b1, false, false)
	take("a third", c, c1, false, false)
	a1.open, a1.air = false, true
	take("its own next room, the last on the air", a, a2, false, true)
	take("the first in line, still on the air", b, b1, false, false)
	a1.air = false
	take("not the first in line", c, c1, false, false)
	take("the first in line", b, b1, true, false)
	if turn.keeps(a, a1, now) || !turn.keeps(b, b1, now) {
		t.Error("the turn is not b's alone")
	}

	// A run that waits for something else gives its turn on, once nothing
	// of it is on the air any more.
	b1.air = true
	turn.leave(b)
	take("after a run that left, on the air", c, c1, false, false)
	b1.air = false
	take("after a run that left", c, c1, true, false)
	// One that steps out of the line holds nobody up.
	take("in line", a, a2, false, false)
	take("in line after it", b, b1, false, false)
	turn.leave(a)
	c1.open = false
	take("after one stepped out", b, b1, true, false)

	// A room that is never confirmed keeps the turn for the limit alone.
	b1.open, b1.air = false, true
	now = now.Add(59 * time.Second)
	take("within the limit", a, a2, false, false)
	now = now.Add(time.Second)
	take("after the limit", a, a2, true, false)
}

// A second Cube's room waits for the first's to be confirmed, or for the
// limit.
func TestConfigRunsTakeTurns(t *testing.T) {
	t.Parallel()
	for name, x := range map[string]struct {
		apply time.Duration // when the first Cube's devices show a change
		limit time.Duration
		holds bool
	}{
		"confirmed":           {apply: 0, limit: time.Hour},
		"not confirmed":       {apply: time.Hour, limit: time.Hour, holds: true},
		"limit after no sign": {apply: time.Hour, limit: 200 * time.Millisecond},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			g, err := fakecube.RoomsFixture()
			if err != nil {
				t.Fatal(err)
			}
			for i := range g {
				if g[i].Type == 'H' {
					g[i].Data = strings.Replace(g[i].Data, firstSN, otherSN, 1)
				}
			}
			fc, addr := cubewatch.Start(t, cubewatch.WithGreeting(g), func(fc *fakecube.Server) { fc.Apply = true })
			lines := cubewatch.Lines(fc)
			r := startServer(t, confirming(time.Hour, x.apply), alsoCube(CubeConfig{Serial: otherSN, Addr: addr}),
				runTimesFor(func(o *runTimes) { o.turn = x.limit }))
			testkit.Ready(t, runtimeOf(t, r.s, otherSN).client)
			runtimeOf(t, r.s, otherSN).pumpSync(t)
			other := strings.Replace(confirmBase, firstSN, otherSN, 1) + "/config/run"
			if other == runPath {
				t.Fatal("one Cube only")
			}
			start := func(path, body string) {
				t.Helper()
				var v configPlanView
				code, text := callAPI(t, r.ts, "POST", strings.TrimSuffix(path, "run")+"plan", "", body)
				if code != 200 {
					t.Fatalf("plan: %d %s", code, text)
				}
				v = testkit.DecodeJSON[configPlanView](t, text)
				if code, text := callAPI(t, r.ts, "POST", path+"?plan="+v.Plan, "", body); code != 202 {
					t.Fatalf("run: %d %s", code, text)
				}
			}
			body := changes([3]string{"2", "", `{"eco_temp":17}`})
			mine, from := r.lines.Mark(), lines.Mark()
			start(runPath, body)
			r.lines.Await(t, mine, "the first Cube's room", cubewatch.Type('s'))
			start(other, body)
			of := func() (v ran) {
				getJSON(t, r.ts, "", other, &v)
				return v
			}
			if x.holds {
				testkit.Eventually(t, "the second Cube's run to wait for its turn", func() bool {
					v := of()
					return v.State == runWaiting && v.Why == whyTurn
				})
				// An abort of the first keeps what it has on the air.
				callAPI(t, r.ts, "DELETE", runPath, "", "")
				testkit.Within(testkit.Scale(300*time.Millisecond), func() bool { return false })
				lines.HasNot(t, from, "a radio command out of turn", cubewatch.Type('s', 'z'))
				return
			}
			testkit.Eventually(t, "the second Cube's run done", func() bool { return of().State == runDone })
		})
	}
}

// The rooms of one Cube wait for each other as well, the run still
// running.
func TestConfigRunWaitsForItsLastRoom(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Hour, time.Hour), runTimesFor(func(o *runTimes) { o.turn = time.Hour }))
	from := r.lines.Mark()
	r.startRun(changes([3]string{"2", "", `{"eco_temp":17}`}, [3]string{"1", "0a0202", `{"eco_temp":17}`}))
	r.awaitRun(runRunning, "", unitSent, unitWaiting)
	testkit.Within(testkit.Scale(300*time.Millisecond), func() bool { return false })
	r.awaitRun(runRunning, "", unitSent, unitWaiting)
	for _, to := range r.sentTo(from) {
		if strings.HasSuffix(to, "0a0202") {
			t.Errorf("the second room was sent: %s", to)
		}
	}
}

// A single write waits for another Cube's room, before the runs in line,
// and not for its own Cube's; one that took no turn holds the next back for
// the gap.
func TestTurnOfAWrite(t *testing.T) {
	t.Parallel()
	var turn runTurn
	one, two := &runtime{}, &runtime{}
	now := time.Now()
	take := func(what string, a turnAsk, want bool) {
		t.Helper()
		a.limit, a.gap = time.Minute, 5*time.Second
		if ok, _ := turn.take(a, now); ok != want {
			t.Errorf("%s: %v, want %v", what, ok, want)
		}
	}
	room, later := &fakeUnit{open: true}, &fakeUnit{open: true}
	run := turnAsk{owner: &configRun{id: "a"}, rt: one, unit: room}
	other := turnAsk{owner: &configRun{id: "b"}, rt: two, unit: later}
	w := &fakeUnit{open: true}
	write := turnAsk{owner: w, rt: two, unit: w, first: true, ownFree: true}
	next := &fakeUnit{open: true}
	again := turnAsk{owner: next, rt: two, unit: next, first: true, ownFree: true}
	take("a run's room", run, true)
	take("another run", other, false)
	take("a write", write, false)
	room.open = false
	take("the run, a write before it in line", other, false)
	take("the write", write, true)
	w.open, w.air = false, true
	take("the run, the write on the air", other, false)
	turn.leave(other.owner)
	take("a write of the same Cube", again, true)

	next.open = false
	turn.heard(one, now)
	take("within the gap", other, false)
	now = now.Add(5 * time.Second)
	take("after the gap", other, true)
}

// A write of settings waits until a room of another Cube is confirmed, a
// temperature does not.
func TestConfigWriteTakesTheTurn(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Hour, 0), runTimesFor(func(o *runTimes) { o.turn = time.Hour }))
	elsewhere, unit := &runtime{}, &fakeUnit{open: true}
	r.s.turn.take(turnAsk{owner: unit, rt: elsewhere, unit: unit, limit: time.Hour}, time.Now())
	from := r.lines.Mark()
	done := make(chan int, 1)
	go func() {
		resp, _, err := testkit.TryRequest(r.ts.URL, "PUT", confirmBase+"/rooms/2/config", "", `{"eco_temp":17}`)
		if err != nil {
			done <- 0
			return
		}
		done <- resp.StatusCode
	}()
	testkit.Eventually(t, "the write in line", func() bool {
		r.s.turn.mu.Lock()
		defer r.s.turn.mu.Unlock()
		return len(r.s.turn.line) == 1
	})
	if code, text := callAPI(t, r.ts, "PUT", confirmBase+"/rooms/1/setpoint", "", `{"temp":21,"mode":"manual"}`); code != 200 {
		t.Errorf("a temperature: %d %s", code, text)
	}
	if got := r.sentTo(from); len(got) != 1 {
		t.Errorf("sent while the write waits: %v", got)
	}
	r.s.turn.leave(unit)
	select {
	case code := <-done:
		if code != 200 {
			t.Errorf("the write: %d", code)
		}
	case <-time.After(testkit.Scale(10 * time.Second)):
		t.Error("the write has no answer")
	}
}
