// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A settings run against what goes wrong: a connection cut, a Cube that
// does not answer, its memory slots and its budget, a change made while
// it waits, its end with the server or its Cube (AP HouseSettings v1.5,
// Block 2).

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// quick are the run's waits cut short, so that no test waits them out.
func quick(f func(*runTimes)) startOpt {
	return runTimesFor(func(o *runTimes) {
		o.answer, o.pause, o.slots = 50*time.Millisecond, 20*time.Millisecond, 50*time.Millisecond
		if f != nil {
			f(o)
		}
	})
}

// cutAt drops the connection at the nth radio line, or, with n 0, at
// every one; taken says whether the Cube took it.
func cutAt(n int32, taken bool) startOpt {
	return withFake(func(fc *fakecube.Server) {
		var seen atomic.Int32
		fc.DiscardIf = func(m cube.Message) bool {
			if m.Type == 's' && (seen.Add(1) == n || n == 0) {
				fc.Drop()
				return !taken
			}
			return false
		}
	})
}

// discardTo makes the Cube discard what goes to rf, of the command byte
// command or, with 0, of any.
func discardTo(rf cube.RFAddress, command byte) startOpt {
	return withFake(func(fc *fakecube.Server) {
		fc.DiscardIf = func(m cube.Message) bool {
			c, err := cube.ParseRadioCommand(m.Data)
			return err == nil && c.Target.RFAddress == rf && (command == 0 || c.Command == command)
		}
	})
}

// A two-part day cut between its parts, and a line cut off, taken by the
// Cube or not.
func TestConfigRunCutOff(t *testing.T) {
	t.Parallel()
	day := `{"program":{"monday":` + longDay(18, 9) + `}}`
	eco := `{"eco_temp":17}`
	for name, c := range map[string]struct {
		set   string
		line  int32
		taken bool
		lines int // the radio lines sent in all
		state string
	}{
		"between the parts":   {day, 2, false, 4, unitConfirmed},
		"after it was taken":  {eco, 1, true, 1, unitConfirmed},
		"before it was taken": {eco, 1, false, 2, unitConfirmed},
		"each time":           {eco, 0, false, 2, unitUnknown},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, rooms(), quick(nil), cutAt(c.line, c.taken))
			from := r.lines.Mark()
			body := changes([3]string{"2", "0a0204", c.set})
			r.startRun(body)
			r.awaitRun(runDone, "", c.state)
			got := r.sentTo(from)
			if n := len(slices.DeleteFunc(slices.Clone(got), func(s string) bool { return s == "z" })); n != c.lines {
				t.Errorf("sent %v, want %d radio lines", got, c.lines)
			}
			if c.state != unitConfirmed {
				return
			}
			if code, text := callAPI(t, r.ts, "POST", confirmBase+"/config/plan", "", body); code != 400 {
				t.Errorf("the device has not all of it: %d %s", code, text)
			}
		})
	}
}

// A command cut off a second time is not sent a third time.
func TestJudgeCutOff(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		old, was, shown any
		partial, resent bool
		want            cutVerdict
	}{
		{1, 1, 2, false, false, cutConfirmed},
		{1, 1, 1, false, false, cutResend},
		{1, 1, 1, false, true, cutUnknown},
		{1, 1, 3, false, false, cutChanged},
		{1, 1, 3, true, false, cutResend},
		{1, 1, 3, true, true, cutUnknown},
		{1, 5, 5, false, false, cutResend},    // planned over a value on its way
		{1, nil, 3, false, false, cutChanged}, // the plan's value alone
		{nil, nil, 3, false, false, cutResend},
		{nil, 5, 3, false, false, cutChanged},
	} {
		if got := judgeCutOff(c.old, c.was, 2, c.shown, c.partial, c.resent); got != c.want {
			t.Errorf("%+v: %d", c, got)
		}
	}
}

// muteAt has the Cube fall silent once it gets a line of type typ, which
// it leaves unanswered until speak; after speak it falls silent no more.
// Silent before, it would leave a poll or the backup's read unanswered
// first, and the line behind it in the queue would come only after the
// 10 s a reply may take.
func (r *rig) muteAt(typ byte) (speak func()) {
	var once sync.Once
	r.fc.OnReceive(func(m cube.Message) {
		if m.Type == typ {
			once.Do(func() { r.fc.SetSilent(true) })
		}
	})
	return func() {
		once.Do(func() {}) // no silence after it
		r.fc.SetSilent(false)
	}
}

// A Cube that does not answer fails no room: the run waits, pauses before
// it wakes the room again, and goes on once it answers.
func TestConfigRunAndAMuteCube(t *testing.T) {
	t.Parallel()
	body := changes([3]string{"2", "", `{"eco_temp":17}`}, [3]string{"1", "", `{"eco_temp":17}`})
	for name, pause := range map[string]time.Duration{"waits": time.Hour, "goes on": 20 * time.Millisecond} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, rooms(), quick(func(o *runTimes) { o.pause = pause }),
				editOptions(func(o *Options) {
					o.cubeOptions = func(c *cubelan.Options) { c.ReplyTimeout = testkit.QuickReplyTimeout }
				}))
			r.fc.SetSilent(true)
			from := r.lines.Mark()
			r.startRun(body)
			r.awaitRun(runWaiting, whyCube, unitWaiting, unitWaiting)
			if pause < time.Hour {
				r.fc.SetSilent(false)
				r.awaitRun(runDone, "", unitConfirmed, unitConfirmed)
				return
			}
			if testkit.Within(300*time.Millisecond, func() bool { return len(r.sentTo(from)) > 1 }) {
				t.Errorf("sent again in the pause: %v", r.sentTo(from))
			}
			r.fc.SetSilent(false)
		})
	}
}

// commandRow waits for the run's command to be finished.
func (r *rig) commandRow(run *configRun) (string, string) {
	r.t.Helper()
	var state, result string
	testkit.Eventually(r.t, "the run's command finished", func() bool {
		c, ok, err := r.st.CommandByUUID(context.Background(), run.command)
		state, result = c.State, string(c.Result)
		return ok && err == nil && strings.Contains(result, `"counts"`)
	})
	return state, result
}

// endEvent is the summary of the run's last config_run line.
func (r *rig) endEvent() (string, map[string]any) {
	r.t.Helper()
	var level string
	var summary map[string]any
	testkit.Eventually(r.t, "the run's end in the log", func() bool {
		var lines []event
		getJSON(r.t, r.ts, "", confirmBase+"/log?level=debug&limit=500&kind=config_run", &lines)
		for _, e := range lines {
			switch e.Summary["state"] {
			case runDone, runAborted, runInterrupted:
				level, summary = e.Level, e.Summary
				return true
			}
		}
		return false
	})
	return level, summary
}

// The command and the last event of a run at each of its ends.
func TestConfigRunEnds(t *testing.T) {
	t.Parallel()
	body := changes([3]string{"2", "0a0204", `{"eco_temp":17}`}, [3]string{"1", "0a0202", `{"eco_temp":17}`})
	waits := withFake(func(fc *fakecube.Server) { fc.SetDuty(69) })
	abort := func(r *rig) {
		r.awaitRun(runWaiting, whyBudget)
		if code, _ := callAPI(r.t, r.ts, "DELETE", runPath, "", ""); code != 200 {
			r.t.Fatalf("abort: %d", code)
		}
	}
	for name, c := range map[string]struct {
		opt     startOpt
		then    func(*rig)
		state   string
		ok      bool
		level   string
		counts  string
		sent    float64
		failed  float64
		unsent  float64
		skipped float64
		unknown float64
	}{
		"done": {then: func(*rig) {}, state: runDone, ok: true, level: "info", counts: `"confirmed":2`, sent: 2},
		"failed": {opt: discardTo(0x0a0204, 0), then: func(*rig) {}, state: runDone, level: "warn",
			counts: `"confirmed":1,"failed":1`, sent: 1, failed: 1},
		"skipped": {opt: waits, then: func(r *rig) {
			r.awaitRun(runWaiting, whyBudget)
			if code, text := r.besideTheLock("PUT", "/devices/0a0204/config", `{"eco_temp":18}`); code != 200 {
				r.t.Fatalf("write: %d %s", code, text)
			}
			r.fc.SetDuty(0)
			r.fc.Drop()
		}, state: runDone, level: "info", counts: `"confirmed":1,"skipped":1`, sent: 1, skipped: 1},
		"unknown": {opt: cutAt(0, false), then: func(*rig) {}, state: runDone, level: "warn",
			counts: `"unknown":2`, unknown: 2},
		"aborted": {opt: waits, then: abort, state: runAborted, level: "info", counts: `"unsent":2`, unsent: 2},
		"stopped with its Cube": {opt: waits, then: func(r *rig) {
			r.awaitRun(runWaiting, whyBudget)
			r.s.removeCube(r.rt)
		}, state: runInterrupted, level: "info", counts: `"unsent":2`, unsent: 2},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			opts := []startOpt{rooms(), stored(), quick(nil)}
			if c.opt != nil {
				opts = append(opts, c.opt)
			}
			r := startServer(t, opts...)
			r.startRun(body)
			run := r.rt.runs.current()
			c.then(r)
			state, result := r.commandRow(run)
			want := store.StateFailed
			if c.ok {
				want = store.StateAcknowledged
			}
			if state != want || !strings.Contains(result, c.counts) || !strings.Contains(result, `"state":"`+c.state+`"`) {
				t.Errorf("command %s %s", state, result)
			}
			if name == "stopped with its Cube" {
				return // the Cube's log has gone with it
			}
			level, s := r.endEvent()
			if level != c.level || s["sent"] != c.sent || s["failed"] != c.failed || s["unsent"] != c.unsent || s["skipped"] != c.skipped || s["unknown"] != c.unknown {
				t.Errorf("end event %s %v", level, s)
			}
		})
	}
}

// The server's stop ends the goroutine of a run, waiting or with a command
// on its way: a run held in memory ends with it, one in the store stays
// live, its command unfinished (config_run_store_test.go).
func TestConfigRunAndTheServersStop(t *testing.T) {
	t.Parallel()
	for _, kept := range []bool{false, true} {
		for _, sending := range []bool{false, true} {
			opts := []startOpt{rooms(), quick(nil)}
			if kept {
				opts = append(opts, stored())
			}
			r := startServer(t, opts...)
			body := changes([3]string{"2", "0a0204", `{"eco_temp":17}`}, [3]string{"1", "0a0202", `{"eco_temp":17}`})
			from := r.lines.Mark()
			if sending {
				r.muteAt('z')
			} else {
				r.duty(69)
			}
			r.startRun(body)
			run := r.rt.runs.current()
			if sending {
				r.lines.Await(t, from, "the wakeup", cubewatch.Type('z'))
			} else {
				r.awaitRun(runWaiting, whyBudget)
			}
			r.stop()
			r.rt.runs.wg.Wait() // closed by the stop
			run.mu.Lock()
			state, why := run.state, run.why
			run.mu.Unlock()
			if !kept {
				if state != runInterrupted || why != whyStopped {
					t.Errorf("sending %v: %s %s", sending, state, why)
				}
				continue
			}
			if c, _, err := r.st.CommandByUUID(context.Background(), run.command); err != nil || c.State != store.StateSent {
				t.Errorf("sending %v: command %s %v", sending, c.State, err)
			}
			if got := r.keptRun(); !got.Live() {
				t.Errorf("sending %v: stored %s %s", sending, got.State, got.Why)
			}
		}
	}
}

// One discarded radiogram of a room leaves it partial, the others sent.
func TestConfigRunPartial(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), quick(nil), discardTo(0x0a0204, cube.RFSetValveConfig))
	r.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":17,"boost_minutes":10}`}, [3]string{"1", "0a0202", `{"eco_temp":17}`}))
	v := r.awaitRun(runDone, "", unitPartial, unitConfirmed)
	var got []string
	for _, c := range v.Rooms[0].Devices[0].Changes {
		got = append(got, c.Field+" "+c.State)
	}
	if !slices.Equal(got, []string{"eco_temp confirmed", "boost_minutes failed"}) {
		t.Errorf("changes %v", got)
	}
}

// contactInRoom2 puts the fixture's window contact into room 2.
func contactInRoom2(g []cube.Message) []cube.Message {
	out := slices.Clone(g)
	for i, m := range out {
		if m.Type == 'C' && strings.HasPrefix(m.Data, "0a0207,") {
			raw, _ := base64.StdEncoding.DecodeString(m.Data[7:])
			raw[5] = 2
			out[i].Data = "0a0207," + base64.StdEncoding.EncodeToString(raw)
		}
	}
	return out
}

// A radiogram to a room takes a memory slot for each member, a window
// contact too; a silent contact sends the day to each thermostat.
func TestConfigRunSlotsAndASilentContact(t *testing.T) {
	t.Parallel()
	body := changes([3]string{"2", "", `{"program":{"monday":` + longDay(18, 3) + `}}`})
	for name, c := range map[string]struct {
		silent bool
		free   int
		state  string
		sent   int // radio lines, wakeup included
	}{
		"four members, 8 slots": {false, 8, runWaiting, 0},
		"four members, 9 slots": {false, 9, runDone, 2},
		"silent contact":        {true, 8, runDone, 4},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, rooms(), changeGreeting(contactInRoom2), quick(func(o *runTimes) { o.slots = time.Hour }),
				withFake(func(fc *fakecube.Server) {
					fc.SetFreeSlots(c.free)
					if c.silent {
						no := false
						if err := fc.SetState(0x0a0207, fakecube.State{Reported: &no}); err != nil {
							t.Fatal(err)
						}
					}
				}))
			from := r.lines.Mark()
			r.startRun(body)
			testkit.Eventually(t, "the run "+c.state, func() bool { return r.ran().State == c.state })
			if got := r.sentTo(from); len(got) != c.sent {
				t.Errorf("sent %v", got)
			}
		})
	}
}

// Free slots that do not take a room whole send it in parts; where no part
// fits, the budget is read again soon.
func TestConfigRunAndFewSlots(t *testing.T) {
	t.Parallel()
	var days []string
	for d := cube.Saturday; d <= cube.Friday; d++ {
		days = append(days, `"`+d.String()+`":`+longDay(18, 3))
	}
	week := changes([3]string{"2", "", `{"program":{` + strings.Join(days, ",") + `}}`})

	// Seven radiograms to three members take 21 slots.
	// A duty cycle above 0 %: this Cube sends, so it is not stuck.
	r := startServer(t, rooms(), quick(nil), withFake(func(fc *fakecube.Server) { fc.SetDuty(1); fc.SetFreeSlots(25) }))
	from := r.lines.Mark()
	r.startRun(week)
	r.awaitRun(runDone, "", unitConfirmed)
	if got := r.sentTo(from); slices.Index(got[1:], "z") < 0 {
		t.Errorf("sent whole: %v", got)
	}

	// Slots in use for a moment after a send are read again, not split on:
	// each room takes one wakeup.
	r = startServer(t, rooms(), quick(func(o *runTimes) { o.slots = 500 * time.Millisecond }))
	// The fake itself, not r: r is another server's below, and the timer may
	// come only then.
	fc := r.fc
	fc.OnReceive(func(m cube.Message) {
		if m.Type == 's' {
			fc.SetFreeSlots(22)
			// Built by hand, not through Eventually: the fake Cube's slots come
			// back by themselves, a moment after the send, before the run's read.
			time.AfterFunc(20*time.Millisecond, func() { fc.SetFreeSlots(50) })
		}
	})
	from = r.lines.Mark()
	r.startRun(changes([3]string{"2", "", `{"program":{` + strings.Join(days, ",") + `}}`},
		[3]string{"1", "", `{"program":{` + strings.Join(days, ",") + `}}`}))
	r.awaitRun(runDone, "", unitConfirmed, unitConfirmed)
	got := r.sentTo(from)
	if n := len(slices.DeleteFunc(slices.Clone(got), func(s string) bool { return s != "z" })); n != 2 {
		t.Errorf("%d wakeups: %v", n, got)
	}

	r = startServer(t, rooms(), quick(nil), withFake(func(fc *fakecube.Server) { fc.SetDuty(1); fc.SetFreeSlots(7) }))
	r.startRun(week)
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	r.fc.SetFreeSlots(50)
	r.awaitRun(runDone, "", unitConfirmed)
}

// A room the ceiling holds for long goes in a part that fits under it.
func TestConfigRunSplitsAtTheCeiling(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), withFake(func(fc *fakecube.Server) { fc.SetDuty(60) }),
		quick(func(o *runTimes) { o.split = 50 * time.Millisecond }))
	from := r.lines.Mark()
	// Three radiograms to each of three thermostats: 14.25 % in one.
	r.startRun(changes([3]string{"2", "", `{"eco_temp":17,"boost_minutes":10,"locked":true}`}))
	r.lines.Await(t, from, "a part", cubewatch.Type('s'))
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	if got := r.sentTo(from); len(got) != 4 {
		t.Errorf("sent %v", got)
	}
}

// A room the estimate of the run's own sends holds goes once a fresh
// greeting shows that they cost less; while the Cube's own figure holds
// it, the budget is read ever less often.
func TestConfigRunReadsTheDutyAgainSoon(t *testing.T) {
	t.Parallel()
	// The run's first wait takes the scale as the window below does, so that
	// the same reads fall in the window at every scale: a window that grew
	// against a wait of 50 ms would let all six reads in.
	soon := quick(func(o *runTimes) {
		o.fresh, o.lag, o.reread = testkit.Scale(50*time.Millisecond), time.Millisecond, time.Hour
	})
	day := `{"program":{"monday":` + longDay(18, 3) + `}}`
	both := changes([3]string{"1", "", day}, [3]string{"2", "", day})

	r := startServer(t, rooms(), soon, withFake(func(fc *fakecube.Server) { fc.SetDuty(62) }))
	n := r.fc.Connections()
	r.startRun(both)
	r.awaitRun(runDone, "", unitConfirmed, unitConfirmed)
	if r.fc.Connections() == n {
		t.Error("the second room sent above the ceiling without a fresh greeting")
	}

	r = startServer(t, rooms(), soon, withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }))
	n = r.fc.Connections()
	r.startRun(both)
	r.awaitRun(runWaiting, whyBudget, unitWaiting, unitWaiting)
	testkit.Eventually(t, "a fresh greeting", func() bool { return r.fc.Connections() > n })
	// Reads after waits of 50, 100, 200 and 400 ms, not every 50 ms (the
	// scale multiplies the waits and the window alike).
	window := testkit.Scale(700 * time.Millisecond)
	if testkit.Within(700*time.Millisecond, func() bool { return r.fc.Connections() > n+5 }) {
		t.Errorf("%d reads of the budget in %v", r.fc.Connections()-n, window)
	}
}

// What a run sent shortly before a greeting counts beside the greeting's
// duty cycle, which may not show it yet.
func TestConfigRunCountsSendsBeforeAGreeting(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), quick(nil), withFake(func(fc *fakecube.Server) { fc.SetDuty(62) }))
	day := `{"program":{"monday":` + longDay(18, 3) + `}}`
	from := r.lines.Mark()
	r.startRun(changes([3]string{"1", "", day}, [3]string{"2", "", day}))
	r.awaitRun(runWaiting, whyBudget, unitConfirmed, unitWaiting)
	n := r.fc.Connections()
	at := r.rt.client.Snapshot().HelloAt()
	r.fc.Drop()
	testkit.Eventually(t, "a new greeting", func() bool { return r.fc.Connections() > n && r.rt.client.Snapshot().HelloAt().After(at) })
	if testkit.Within(200*time.Millisecond, func() bool { return len(r.sentTo(from)) > 2 }) {
		t.Errorf("the second room above the ceiling: %v", r.sentTo(from))
	}
}

// A device that shows the run's value already, which an earlier write on
// its way replaces, confirms it only once read again after it could answer.
func TestConfigRunAndAStaleCLine(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		answer time.Duration
		state  string
	}{"not read yet": {time.Hour, unitSent}, "read again": {50 * time.Millisecond, unitConfirmed}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, confirming(time.Minute, time.Hour), quick(func(o *runTimes) { o.answer = c.answer }))
			if code, text := callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0204/config", "", `{"eco_temp":18}`); code != 200 {
				t.Fatalf("write: %d %s", code, text)
			}
			r.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":15}`}))
			r.awaitRun(runDone, "", c.state)
		})
	}
}

// A field a later write replaced is skipped as changed, not unconfirmed.
func TestConfigRunAndALaterWrite(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Minute, time.Hour), quick(nil))
	r.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":17}`}))
	r.awaitRun(runDone, "", unitSent)
	if code, text := callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0204/config", "", `{"eco_temp":19}`); code != 200 {
		t.Fatalf("write: %d %s", code, text)
	}
	if v := r.awaitRun(runDone, "", unitSkipped); v.Rooms[0].Why != skipChanged {
		t.Errorf("why %q", v.Rooms[0].Why)
	}
}

// A minimum that a change made meanwhile would put above the maximum is
// not sent.
func TestConfigRunChecksMinAndMaxAtTheTurn(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), quick(nil), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }))
	r.startRun(changes([3]string{"1", "0a0202", `{"min_setpoint":18}`}))
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	if code, text := r.besideTheLock("PUT", "/devices/0a0202/config", `{"max_setpoint":16}`); code != 200 {
		t.Fatalf("write: %d %s", code, text)
	}
	from := r.lines.Mark()
	r.fc.SetDuty(0)
	r.fc.Drop()
	r.awaitRun(runDone, "", unitSkipped)
	r.lines.HasNot(t, from, "the minimum above the maximum", cubewatch.Type('s', 'z'))
}

// A change of a key lock needs the capability lock too.
func TestConfigRunNeedsLock(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), withOptions(storeOptions(t, "", "secret")), quick(nil))
	if _, err := r.st.AddRole(t.Context(), store.Role{Key: "conf", Capabilities: []string{"read", "configure"}}, 0); err != nil {
		t.Fatal(err)
	}
	token := userToken(t, r.st, "conny", "conf")
	for body, want := range map[string]int{
		changes([3]string{"2", "0a0204", `{"eco_temp":17}`}):                                               200,
		changes([3]string{"2", "0a0204", `{"eco_temp":17}`}, [3]string{"2", "0a0204", `{"locked":false}`}): 403,
	} {
		for _, path := range []string{"/config/plan", "/config/run?plan=x"} {
			code, text := callAPI(t, r.ts, "POST", confirmBase+path, token, body)
			if got := code; want == 403 && got != 403 || want == 200 && got == 403 {
				t.Errorf("%s %s: %d %s", path, body, code, text)
			}
		}
	}
}

// Three rooms go in the order asked for.
func TestConfigRunThreeRooms(t *testing.T) {
	t.Parallel()
	r := startServer(t, withFake(func(fc *fakecube.Server) { fc.Apply = true }), quick(nil))
	day := `{"program":{"monday":` + longDay(18, 3) + `}}`
	from := r.lines.Mark()
	r.startRun(changes([3]string{"3", "", day}, [3]string{"1", "", day}, [3]string{"2", "", day}))
	var v ran
	testkit.Eventually(t, "the run done", func() bool { v = r.ran(); return v.State == runDone })
	// Each room of the recorded greeting has one thermostat: rooms 3, 1
	// and 2 in that order.
	want := []string{"z", "10 0a0108", "z", "10 0a010a", "z", "10 0a0109"}
	if got := r.sentTo(from); !slices.Equal(got, want) {
		t.Errorf("sent %v", got)
	}
	text, _ := json.Marshal(v.Rooms)
	if len(v.Rooms) != 3 {
		t.Errorf("rooms %s", text)
	}
}

// old is the value written at the plan, which the device may never have
// shown: a device showing what it showed before the send changed nothing.
func TestConfigRunAndAValueNeverShown(t *testing.T) {
	t.Parallel()
	// The fake accepts and never applies.
	never := confirming(2*time.Second, time.Hour, 300*time.Millisecond, 300*time.Millisecond)
	for name, c := range map[string]struct {
		opt   startOpt
		lines int // the radio lines: the earlier write and the run's
	}{
		"planned over a value on its way":          {func(*startConfig) {}, 2},
		"planned over a value on its way, cut off": {cutAt(2, false), 3},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, never, quick(nil), c.opt)
			from := r.lines.Mark()
			if code, text := callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0204/config", "", `{"eco_temp":18}`); code != 200 {
				t.Fatalf("write: %d %s", code, text)
			}
			r.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":20}`}))
			r.awaitRun(runDone, "", unitUnconfirmed)
			got := r.sentTo(from)
			if n := len(slices.DeleteFunc(slices.Clone(got), func(s string) bool { return s == "z" })); n != c.lines {
				t.Errorf("sent %v, want %d radio lines", got, c.lines)
			}
		})
	}
	t.Run("a day in two parts, cut off", func(t *testing.T) {
		t.Parallel()
		r := startServer(t, confirming(2*time.Second, 0, 300*time.Millisecond, 300*time.Millisecond), quick(nil),
			withFake(func(fc *fakecube.Server) {
				n := 0
				fc.DiscardIf = func(m cube.Message) bool {
					if m.Type != 's' {
						return false
					}
					if n++; n != 2 {
						return false
					}
					fc.ApplyAfter = time.Hour
					fc.Drop()
					return true
				}
			}))
		r.startRun(changes([3]string{"2", "0a0204", `{"program":{"monday":` + longDay(18, 9) + `}}`}))
		r.awaitRun(runDone, "", unitUnconfirmed)
	})
	t.Run("a key lock of a silent device", func(t *testing.T) {
		t.Parallel()
		r := startServer(t, confirming(400*time.Millisecond, time.Hour), quick(nil))
		r.kill(0x0a0204)
		r.startRun(changes([3]string{"2", "0a0204", `{"locked":true}`}))
		r.awaitRun(runDone, "", unitUnconfirmed)
		on := true
		if err := r.fc.SetState(0x0a0204, fakecube.State{Reported: &on}); err != nil {
			t.Fatal(err)
		}
		testkit.Eventually(t, "the device heard again", func() bool {
			st, ok := r.rt.client.Snapshot().State(0x0a0204)
			return ok && st.Valid
		})
		looks := 0 // the run judges at every tick, several between two of these
		testkit.Never(t, "the lock judged anew", func() bool { return r.ran().Rooms[0].State != unitUnconfirmed },
			func() bool { looks++; return looks > 5 })
	})
}

func TestConfigRunReportsSendingBeforeTheReply(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), quick(nil))
	body := changes([3]string{"2", "0a0204", `{"eco_temp":17}`})
	speak := r.muteAt('z')
	r.startRun(body)
	testkit.Eventually(t, "the room reported as being sent", func() bool {
		var lines []event
		getJSON(t, r.ts, "", confirmBase+"/log?level=debug&limit=500&kind=config_run_room", &lines)
		return slices.ContainsFunc(lines, func(e event) bool { return e.Summary["state"] == unitSending })
	})
	speak()
	r.awaitRun(runDone, "", unitConfirmed)
}

// A member can fall silent between the run's look at a room (next) and the
// building of its command (send), as at a reconnect: its commands then go
// to each thermostat, and the room is waited for all the same.
func TestConfigRunAndASilenceBeforeTheSend(t *testing.T) {
	t.Parallel()
	// A tick of an hour: the run's goroutine sleeps once the ceiling holds
	// it, so that the test takes the send.
	r := startServer(t, rooms(), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }),
		runTimesFor(func(o *runTimes) { o.tick = time.Hour }))
	r.startRun(changes([3]string{"2", "", `{"program":{"monday":` + longDay(18, 3) + `}}`}))
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	r.kill(0x0a0204)
	from := r.lines.Mark()
	sent := r.rt.runs.current().units[0].send(t.Context(), t.Context(),
		func(runNext) bool { return true }, runHooks{sending: func() error { return nil }, replied: func() {}})
	if sent.held != whySilent || len(r.sentTo(from)) > 0 {
		t.Errorf("held %q, sent %v", sent.held, r.sentTo(from))
	}
}
