// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// What an Undo leaves alone, and what a Retry sends (AP HouseSettings v2.0,
// Block 4, after its review).

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// monday is the Monday 0a0204's C line shows.
func (r *rig) monday() cube.DayProgram {
	r.t.Helper()
	v, ok := r.rt.deviceShows(0x0a0204, "program.monday")
	day, isDay := v.(cube.DayProgram)
	if !ok || !isDay {
		r.t.Fatal("no Monday of 0a0204")
	}
	return day
}

// setMonday writes 0a0204's Monday past the lock and waits until it is
// shown and no longer on its way.
func (r *rig) setMonday(day string, points int) cube.DayProgram {
	r.t.Helper()
	if code, text := r.besideTheLock("PUT", "/devices/0a0204/program", `{"monday":`+day+`}`); code != 200 {
		r.t.Fatalf("the user's write: %d %s", code, text)
	}
	testkit.Eventually(r.t, "the user's day", func() bool {
		_, on := r.rt.valueOnWay(0x0a0204, "program.monday")
		return !on && len(r.monday()) == points
	})
	return r.monday()
}

// duty has the fake Cube say n percent and waits until the server knows.
func (r *rig) duty(n int) {
	r.t.Helper()
	r.fc.SetDuty(n)
	r.fc.Drop() // the next greeting says it
	testkit.Eventually(r.t, "the budget read", func() bool {
		return r.rt.client.Connected() && r.rt.client.Budget().DutyCyclePct == n
	})
}

// nothingToUndo checks that the Undo of the run held has nothing to send.
func (r *rig) nothingToUndo() {
	r.t.Helper()
	code, text := callAPI(r.t, r.ts, "POST", planPath, "", redo(r.runID(), actionUndo))
	if code != 400 || !strings.Contains(text, "config_nothing_to_send") {
		r.t.Errorf("undo plan: %d %s", code, text)
	}
}

var longMonday = changes([3]string{"2", "0a0204", `{"program":{"monday":` + longDay(18, 9) + `}}`})

// A day confirmed, also one cut between its halves and sent again whole, is
// left alone where something else set it since.
func TestConfigRunUndoLeavesALaterDay(t *testing.T) {
	t.Parallel()
	for _, cut := range []bool{false, true} {
		t.Run(fmt.Sprint("cut=", cut), func(t *testing.T) {
			t.Parallel()
			opts := []startOpt{rooms(), quick(nil)}
			if cut {
				opts = append(opts, cutAt(2, false))
			}
			r := startServer(t, opts...)
			r.startRun(longMonday)
			r.awaitRun(runDone, "", unitConfirmed)
			r.setMonday(longDay(23, 4), 4)
			r.nothingToUndo()
		})
	}
}

// halfDay is a fake Cube that discards a day's second radiogram.
func halfDay(on *atomic.Bool) startOpt {
	return withFake(func(fc *fakecube.Server) {
		fc.DiscardIf = func(m cube.Message) bool {
			c, err := cube.ParseRadioCommand(m.Data)
			if m.Type != 's' || err != nil {
				return false
			}
			part, err := c.DayProgram()
			return err == nil && part.From != 0 && on.Load()
		}
	})
}

// A day left in part gets its old value again, unless something else set a
// third one, before the plan or while the Undo waits.
func TestConfigRunUndoHalfADay(t *testing.T) {
	t.Parallel()
	for _, third := range []string{"", "before the plan", "while waiting"} {
		t.Run(cmp.Or(third, "nobody"), func(t *testing.T) {
			t.Parallel()
			var on atomic.Bool
			on.Store(true)
			r := startServer(t, rooms(), quick(nil), halfDay(&on))
			old := r.monday()
			r.startRun(longMonday)
			testkit.Eventually(t, "the run over", func() bool { return r.ran().State == runDone })
			on.Store(false)
			if sameValue(r.monday(), old) {
				t.Fatal("no half of the day arrived")
			}
			switch third {
			case "before the plan":
				users := r.setMonday(longDay(23, 4), 4)
				body := redo(r.runID(), actionUndo)
				if v := r.planned(body); len(v.Rooms) != 0 || len(v.Changed) != 1 {
					t.Errorf("undo plan %+v", v)
				}
				from := r.lines.Mark()
				r.startRun(body) // the device is read again before it is left
				r.awaitRun(runDone, "", unitSkipped)
				r.lines.HasNot(t, from, "the old day over the user's", cubewatch.Type('s'))
				if !sameValue(r.monday(), users) {
					t.Errorf("the user's day is gone: %v", r.monday())
				}
			case "while waiting":
				r.duty(69)
				r.startRun(redo(r.runID(), actionUndo))
				r.awaitRun(runWaiting, whyBudget, unitWaiting)
				users := r.setMonday(longDay(23, 4), 4)
				from := r.lines.Mark()
				r.duty(0)
				r.awaitRun(runDone, "", unitSkipped)
				r.lines.HasNot(t, from, "the old day over the user's", cubewatch.Type('s'))
				if !sameValue(r.monday(), users) {
					t.Errorf("the user's day is gone: %v", r.monday())
				}
			default:
				r.startRun(redo(r.runID(), actionUndo))
				r.awaitRun(runDone, "", unitConfirmed)
				if !sameValue(r.monday(), old) {
					t.Errorf("Monday %v, was %v", r.monday(), old)
				}
			}
		})
	}
}

// What the device showed before a send that was confirmed is a later value
// like any other.
func TestConfigRunUndoWasIsALaterValue(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), quick(nil))
	orig := r.eco(0x0a0204)
	release := r.fc.HoldApply()
	defer release()
	if code, text := callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0204/config", "", `{"eco_temp":18.5}`); code != 200 {
		t.Fatalf("the user's write: %d %s", code, text)
	}
	r.startRun(oneEco) // planned from 18.5 on its way, sent where the C line shows orig
	testkit.Eventually(t, "the run over", func() bool { return r.ran().State == runDone })
	release()
	r.fc.Drop()
	r.awaitRun(runDone, "", unitConfirmed)
	r.awaitEco(0x0a0204, 17)
	if code, text := callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0204/config", "", fmt.Sprintf(`{"eco_temp":%v}`, orig)); code != 200 {
		t.Fatalf("the user's write: %d %s", code, text)
	}
	r.awaitEco(0x0a0204, orig)
	testkit.Eventually(t, "no longer on its way", func() bool { _, on := r.rt.valueOnWay(0x0a0204, cfgEco); return !on })
	r.nothingToUndo()
}

// A Retry of one room sends none of another's, also after a restart, where
// the other was left unknown by the run or by its abort.
func TestConfigRunRetryOneRoomAfterRestart(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ restart, abort bool }{
		"no restart": {}, "restart": {restart: true}, "aborted, restart": {restart: true, abort: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var on atomic.Bool
			on.Store(true)
			var fake *fakecube.Server
			r := startServer(t, rooms(), stored(), settled(nil), quick(func(o *runTimes) {
				if c.abort {
					o.answer = time.Hour
				}
			}), withFake(func(fc *fakecube.Server) {
				fake = fc
				fc.DiscardIf = func(m cube.Message) bool {
					cmd, err := cube.ParseRadioCommand(m.Data)
					if m.Type != 's' || err != nil || !on.Load() {
						return false
					}
					if cmd.Target.RFAddress == 0x0a0202 {
						fake.Drop()
						return true
					}
					return !c.abort
				}
			}))
			r.startRun(changes([3]string{"1", "0a0202", ecoOne}, [3]string{"2", "0a0204", ecoOne}))
			if c.abort {
				testkit.Eventually(t, "the first room cut", func() bool {
					rooms := r.ran().Rooms
					return len(rooms) == 2 && rooms[0].State == unitUnknown
				})
				if code, text := callAPI(t, r.ts, "DELETE", runPath, "", ""); code != 200 {
					t.Fatalf("abort: %d %s", code, text)
				}
				testkit.Eventually(t, "the run over", func() bool { return r.rt.runs.live() == nil })
			} else {
				r.awaitRun(runDone, "", unitUnknown, unitFailed)
			}
			on.Store(false)
			r.duty(69)
			from := r.lines.Mark()
			r.startRun(`{"of":"` + r.runID() + `","action":"retry","room_id":2}`)
			testkit.Eventually(t, "the retry waiting", func() bool { v := r.ran(); return v.State == runWaiting && v.Why == whyBudget })
			after := r
			if c.restart {
				r.stop()
				r.fc.SetDuty(0)
				after = startedAgain(t, r, r.st, settled(nil))
			} else {
				r.duty(0)
			}
			testkit.Eventually(t, "the run over", func() bool { return after.ran().State == runDone })
			if got := after.radio(from); !slices.Equal(got, []string{"11 0a0204"}) {
				t.Errorf("sent %v", got)
			}
		})
	}
}

// A value a resume finds where the run wanted it is undone too.
func TestConfigRunUndoCoversResumedConfirmed(t *testing.T) {
	t.Parallel()
	r, st := killedRun(t, "replied", oneEco, `UPDATE config_run_values SET state = 'waiting', attempts = 0, was = 'null', sent_at = NULL`)
	after := startedAgain(t, r, st, settled(nil))
	after.awaitRun(runDone, "", unitConfirmed)
	after.startRun(redo(after.runID(), actionUndo))
	after.awaitRun(runDone, "", unitConfirmed)
}

// A field whose old value the Cube did not say is named, not dropped.
func TestConfigRunUndoNamesAnUnknownOldValue(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored(), settled(nil))
	r.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":17,"comfort_temp":23}`}))
	r.awaitRun(runDone, "", unitConfirmed)
	r.awaitStored(runDone)
	r.stop()
	if _, err := storekit.Raw(t, r.st).Exec(`UPDATE config_run_values SET old = 'null' WHERE field = 'eco_temp'`); err != nil {
		t.Fatal(err)
	}
	after := startedAgain(t, r, r.st, settled(nil))
	v := after.planned(redo(after.runID(), actionUndo))
	if !slices.Equal(v.Changed, []equalField{{RFAddress: "0a0204", Field: cfgEco}}) {
		t.Errorf("changed %+v", v.Changed)
	}
}

// Before the Cube is read, neither a Retry nor an Undo says that there is
// nothing to send.
func TestConfigRunAgainBeforeTheCubeIsRead(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored(), settled(nil))
	r.startRun(oneEco)
	r.awaitRun(runDone, "", unitConfirmed)
	id := r.runID()
	r.awaitStored(runDone)
	r.stop()
	row, _, err := r.st.Cube(context.Background(), "KEQ0000100")
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := CubeFromRow(row)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Addr = "127.0.0.1:1"
	after := startServer(t, withCubes(cfg), settled(nil), editOptions(func(o *Options) { o.Store = r.st }))
	for _, action := range []string{actionRetry, actionUndo} {
		code, text := callAPI(t, after.ts, "POST", planPath, "", redo(id, action))
		if code != 503 || !strings.Contains(text, "cube_not_connected") {
			t.Errorf("%s: %d %s", action, code, text)
		}
	}
}

// Where the store's row alone names the run yet, the abort finds it as the
// lock does.
func TestConfigRunAbortBeforeTheRow(t *testing.T) {
	t.Parallel()
	r, st := killedRun(t, "kept", oneEco, "")
	after := startedAgain(t, r, st, settled(func(o *runTimes) { o.settle = time.Hour }))
	rt := after.rt
	after.awaitRun(runWaiting, whyRestart, unitWaiting)
	rt.storeID.Store(0)
	rt.runs.mu.Lock()
	old := rt.runs.run
	rt.runs.run, rt.runs.loaded = nil, false
	rt.runs.mu.Unlock()
	defer old.abort()
	if code, text := callAPI(t, after.ts, "DELETE", runPath, "", ""); code != 200 {
		t.Errorf("abort: %d %s", code, text)
	}
}

// Of two Retries of a run at once one starts, and sends once.
func TestConfigRunTwoRetriesAtOnce(t *testing.T) {
	t.Parallel()
	var discard atomic.Bool
	discard.Store(true)
	r := startServer(t, rooms(), stored(), settled(nil), withFake(func(fc *fakecube.Server) {
		fc.DiscardIf = func(m cube.Message) bool { return m.Type == 's' && discard.Load() }
	}))
	r.startRun(oneEco)
	r.awaitRun(runDone, "", unitFailed)
	discard.Store(false)
	body := redo(r.runID(), actionRetry)
	var plan configPlanView
	code, text := callAPI(t, r.ts, "POST", planPath, "", body)
	if code != 200 || json.Unmarshal([]byte(text), &plan) != nil {
		t.Fatalf("plan: %d %s", code, text)
	}
	from := r.lines.Mark()
	var wg sync.WaitGroup
	var got [2]reply
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i] = tryDo(r.ts, "POST", runPath+"?plan="+plan.Plan, body)
		}()
	}
	wg.Wait()
	if got[0].err != nil || got[1].err != nil || (got[0].code == 202) == (got[1].code == 202) {
		t.Errorf("answers %+v", got)
	}
	r.awaitRun(runDone, "", unitConfirmed)
	if got := r.radio(from); !slices.Equal(got, []string{"11 0a0204"}) {
		t.Errorf("sent %v", got)
	}
}

// An Undo takes a key lock back. The device list says whether it holds, and
// a run asks for no list of its own: the poll brings it.
func TestConfigRunUndoKeyLock(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), quick(nil), withOptions(Options{PollInterval: 50 * time.Millisecond}))
	locked := func() any { v, _ := r.rt.deviceShows(0x0a0204, fieldLocked); return v }
	was := locked()
	r.startRun(changes([3]string{"2", "0a0204", `{"locked":true}`}))
	r.awaitRun(runDone, "", unitConfirmed)
	r.startRun(redo(r.runID(), actionUndo))
	r.awaitRun(runDone, "", unitConfirmed)
	testkit.Eventually(t, "the key lock as before", func() bool { return locked() == was })
}

// An Undo's judgement of a field, over what the run sent (from old to new,
// was shown before its send), how far it got and what the device shows now.
func TestUndoJudgement(t *testing.T) {
	t.Parallel()
	day := func(temp float64, points int) cube.DayProgram {
		v, err := decodeRunValue("program.monday", []byte(longDay(temp, points)))
		if err != nil {
			t.Fatal(err)
		}
		return v.(cube.DayProgram)
	}
	// join is the first radiogram of a over the rest of b.
	join := func(a, b cube.DayProgram) cube.DayProgram {
		return append(slices.Clone(a[:firstPoints]), b[firstPoints:]...)
	}
	short, shortNew, third := day(18, 4), day(20, 5), day(23, 3)
	old, sent, later := day(17, 10), day(19, 10), day(22, 10)
	for name, c := range map[string]struct {
		state         string
		partial       bool
		old, was, new any
		shown         any
		want          cutVerdict
	}{
		"confirmed, still there":        {unitConfirmed, false, 18.0, 18.0, 17.0, 17.0, cutResend},
		"confirmed, taken back":         {unitConfirmed, false, 18.0, 18.0, 17.0, 18.0, cutConfirmed},
		"confirmed, a third value":      {unitConfirmed, false, 18.0, 18.0, 17.0, 21.0, cutChanged},
		"confirmed, set to was":         {unitConfirmed, false, 18.5, 16.0, 17.0, 16.0, cutChanged},
		"skipped, set to was":           {unitSkipped, false, 18.5, 16.0, 17.0, 16.0, cutChanged},
		"failed, set to was":            {unitFailed, false, 18.5, 16.0, 17.0, 16.0, cutChanged},
		"unconfirmed, still was":        {unitUnconfirmed, false, 18.5, 16.0, 17.0, 16.0, cutResend},
		"unconfirmed, a third value":    {unitUnconfirmed, false, 18.0, 18.0, 17.0, 21.0, cutChanged},
		"unknown, arrived":              {unitUnknown, false, 18.0, 18.0, 17.0, 17.0, cutResend},
		"unknown, not arrived":          {unitUnknown, false, 18.0, 18.0, 17.0, 18.0, cutConfirmed},
		"short day confirmed, third":    {unitConfirmed, false, short, short, shortNew, third, cutChanged},
		"short day unconfirmed, third":  {unitUnconfirmed, false, short, short, shortNew, third, cutChanged},
		"day once partial, third":       {unitConfirmed, true, short, short, sent, third, cutChanged},
		"long day confirmed, third":     {unitConfirmed, false, old, old, sent, later, cutChanged},
		"long day confirmed, there":     {unitConfirmed, true, old, old, sent, sent, cutResend},
		"half over short, short target": {unitPartial, true, short, short, sent, sent[:firstPoints], cutResend},
		"first half over a long one":    {unitPartial, true, old, old, sent, join(sent, old), cutResend},
		"second half over a long one":   {unitPartial, true, old, old, sent, join(old, sent), cutResend},
		"partial, a third short day":    {unitPartial, true, short, short, sent, third, cutChanged},
		"partial, a third long day":     {unitPartial, true, old, old, sent, later, cutChanged},
		"partial, back at old":          {unitPartial, true, short, short, sent, short, cutConfirmed},
		"partial, all arrived":          {unitUnknown, true, short, short, sent, sent, cutResend},
		"partial, short over short":     {unitUnknown, true, short, short, sent, shortNew, cutChanged},
	} {
		partial, was := leftBy(c.state, c.partial, c.was)
		// The Undo goes from new back to old.
		if got := judgeHalves(c.new, was, c.old, c.shown, partial); got != c.want {
			t.Errorf("%s: %d, want %d", name, got, c.want)
		}
	}
}

// An Undo's own send of a day left in part, cut off, leaves a day something
// else set before the device is read.
func TestConfigRunUndoCutLeavesALaterDay(t *testing.T) {
	t.Parallel()
	var half, cut atomic.Bool
	half.Store(true)
	dropped := make(chan struct{})
	r := startServer(t, rooms(), quick(func(o *runTimes) { o.answer = testkit.Scale(3 * time.Second) }),
		withFake(func(fc *fakecube.Server) {
			fc.DiscardIf = func(m cube.Message) bool {
				c, err := cube.ParseRadioCommand(m.Data)
				if m.Type != 's' || err != nil {
					return false
				}
				if cut.CompareAndSwap(true, false) {
					fc.Drop()
					close(dropped)
					return true
				}
				part, err := c.DayProgram()
				return err == nil && part.From != 0 && half.Load()
			}
		}))
	r.startRun(longMonday)
	testkit.Eventually(t, "the run over", func() bool { return r.ran().State == runDone })
	half.Store(false)
	cut.Store(true)
	r.startRun(redo(r.runID(), actionUndo))
	select {
	case <-dropped:
	case <-time.After(testkit.Scale(20 * time.Second)):
		t.Fatal("the undo sent nothing")
	}
	// The connection is back a moment after the drop.
	testkit.Eventually(t, "the user's write", func() bool {
		code, _ := r.besideTheLock("PUT", "/devices/0a0204/program", `{"monday":`+longDay(23, 4)+`}`)
		return code == 200
	})
	users := r.setMonday(longDay(23, 4), 4)
	r.awaitRun(runDone, "", unitSkipped)
	if !sameValue(r.monday(), users) {
		t.Errorf("the user's day is gone: %v", r.monday())
	}
}

// A restore is refused for a run the store alone holds yet.
func TestConfigRunRestoreBesideAStoredRun(t *testing.T) {
	t.Parallel()
	r, st := killedRun(t, "kept", oneEco, "")
	after := startedAgain(t, r, st, settled(func(o *runTimes) { o.settle = time.Hour }))
	after.awaitRun(runWaiting, whyRestart, unitWaiting)
	code, text := callAPI(t, after.ts, "POST", confirmBase+"/restore/plan?backup=1", "", "")
	var v struct{ Plan string }
	if code != 200 || json.Unmarshal([]byte(text), &v) != nil {
		t.Fatalf("restore plan: %d %s", code, text)
	}
	rt := after.rt
	rt.runs.mu.Lock()
	old := rt.runs.run
	rt.runs.run, rt.runs.loaded = nil, false
	rt.runs.mu.Unlock()
	defer old.abort()
	code, text = callAPI(t, after.ts, "POST", confirmBase+"/restore?backup=1&plan="+v.Plan, "", "")
	if code != 409 || !strings.Contains(text, "config_run_running") {
		t.Errorf("restore: %d %s", code, text)
	}
}

// wasSkipped is a run of 0a0204's eco temperature planned while another
// value is on its way, ended as something else set a third one; the device
// then gets back what it showed before the send.
func wasSkipped(t *testing.T) (r *rig, orig float64) {
	t.Helper()
	r = startServer(t, rooms(), quick(nil))
	orig = r.eco(0x0a0204)
	release := r.fc.HoldApply()
	t.Cleanup(release)
	r.putEco(18.5)
	r.startRun(oneEco)
	testkit.Eventually(t, "the run over", func() bool { return r.ran().State == runDone })
	r.putEco(20)
	release()
	r.fc.Drop()
	r.awaitSettledEco(20)
	r.awaitRun(runDone, "", unitSkipped)
	r.putEco(orig)
	r.awaitSettledEco(orig)
	return r, orig
}

// wasFailed is one whose line the Cube discarded; release then applies the
// value that was on its way.
func wasFailed(t *testing.T) (r *rig, orig float64, release func()) {
	t.Helper()
	var discard atomic.Bool
	r = startServer(t, rooms(), quick(nil), withFake(func(fc *fakecube.Server) {
		fc.DiscardIf = func(m cube.Message) bool { return m.Type == 's' && discard.Load() }
	}))
	orig = r.eco(0x0a0204)
	release = r.fc.HoldApply()
	t.Cleanup(release)
	r.putEco(18.5)
	discard.Store(true)
	r.startRun(oneEco)
	r.awaitRun(runDone, "", unitFailed)
	discard.Store(false)
	return r, orig, release
}

// putEco writes 0a0204's eco temperature as a user does.
func (r *rig) putEco(v float64) {
	r.t.Helper()
	testkit.Eventually(r.t, "the user's write", func() bool {
		code, _ := callAPI(r.t, r.ts, "PUT", confirmBase+"/devices/0a0204/config", "", fmt.Sprintf(`{"eco_temp":%v}`, v))
		return code == 200
	})
}

func (r *rig) awaitSettledEco(want float64) {
	r.t.Helper()
	r.awaitEco(0x0a0204, want)
	testkit.Eventually(r.t, "no longer on its way", func() bool { _, on := r.rt.valueOnWay(0x0a0204, cfgEco); return !on })
}

// nothingAgain checks that the action on the run held has nothing to send.
func (r *rig) nothingAgain(action string) {
	r.t.Helper()
	code, text := callAPI(r.t, r.ts, "POST", planPath, "", redo(r.runID(), action))
	if code != 400 || !strings.Contains(text, "config_nothing_to_send") {
		r.t.Errorf("%s plan: %d %s", action, code, text)
	}
}

// What the device showed before a send that was replaced or discarded is a
// later value where somebody sets it: neither an Undo nor the Retry of a
// replaced one writes over it.
func TestConfigRunLaterWasAfterSkippedOrFailed(t *testing.T) {
	t.Parallel()
	for _, action := range []string{actionUndo, actionRetry} {
		t.Run("skipped, "+action, func(t *testing.T) {
			t.Parallel()
			r, _ := wasSkipped(t)
			r.nothingAgain(action)
		})
	}
	t.Run("failed, undo", func(t *testing.T) {
		t.Parallel()
		r, orig, release := wasFailed(t)
		release()
		r.fc.Drop()
		r.awaitSettledEco(18.5)
		r.putEco(orig)
		r.awaitSettledEco(orig)
		r.nothingAgain(actionUndo)
	})
}

// A Retry after a discarded send sends where the device holds what it held
// before.
func TestConfigRunRetryFailedStillHeld(t *testing.T) {
	t.Parallel()
	r, _, release := wasFailed(t)
	r.startRun(redo(r.runID(), actionRetry))
	testkit.Eventually(t, "the value sent", func() bool { v := r.ran(); return v.State == runDone && v.Rooms[0].State != unitFailed })
	release()
	r.fc.Drop()
	r.awaitRun(runDone, "", unitConfirmed)
}

// An Undo of an Undo that sent nothing has nothing to send, though half a
// day shows: also where the Undo was held over a restart or retried.
func TestConfigRunUndoOfAnUndoThatSentNothing(t *testing.T) {
	t.Parallel()
	for _, how := range []string{"aborted", "restarted", "retried"} {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			var on atomic.Bool
			on.Store(true)
			r := startServer(t, rooms(), stored(), settled(nil), halfDay(&on))
			r.startRun(longMonday)
			testkit.Eventually(t, "the run over", func() bool { return r.ran().State == runDone })
			on.Store(false)
			r.duty(69)
			r.startRun(redo(r.runID(), actionUndo))
			testkit.Eventually(t, "the undo waiting", func() bool { v := r.ran(); return v.State == runWaiting && v.Why == whyBudget })
			if how == "restarted" {
				r.awaitStored(runWaiting)
				r.stop()
				r = startedAgain(t, r, r.st, settled(nil))
				testkit.Eventually(t, "the undo waiting again", func() bool { v := r.ran(); return v.State == runWaiting && v.Why == whyBudget })
			}
			abort := func() {
				if code, text := callAPI(t, r.ts, "DELETE", runPath, "", ""); code != 200 {
					t.Fatalf("abort: %d %s", code, text)
				}
				testkit.Eventually(t, "the run over", func() bool { return r.rt.runs.live() == nil })
			}
			abort()
			if how == "retried" {
				r.startRun(redo(r.runID(), actionRetry))
				testkit.Eventually(t, "the retry waiting", func() bool { v := r.ran(); return v.State == runWaiting && v.Why == whyBudget })
				abort()
			}
			r.nothingToUndo()
		})
	}
}

// Half a day whose "sending" commit a power cut lost was sent by the run:
// its Undo covers it, though it was not sent again.
func TestConfigRunUndoCoversHalfADayNotNoted(t *testing.T) {
	t.Parallel()
	var cut atomic.Bool
	day := changes([3]string{"2", "0a0204", `{"program":{"monday":` + longDay(18, 9) + `}}`})
	r, st := killedRun(t, "replied", day, `UPDATE config_run_values SET state = 'waiting', partial = 0, attempts = 0, was = 'null', sent_at = NULL`, halfTaken(&cut))
	cut.Store(false)
	r.fc.SetDuty(69)
	after := startedAgain(t, r, st, settled(nil))
	testkit.Eventually(t, "the run waiting for the budget", func() bool { v := after.ran(); return v.State == runWaiting && v.Why == whyBudget })
	if code, text := callAPI(t, after.ts, "DELETE", runPath, "", ""); code != 200 {
		t.Fatalf("abort: %d %s", code, text)
	}
	testkit.Eventually(t, "the run over", func() bool { return after.rt.runs.live() == nil })
	after.planned(redo(after.runID(), actionUndo))
}

// A forced value of another room, cut off, that a restart may not send
// again stays unknown: the device showing the old value proves nothing.
func TestConfigRunUnprovenWithoutResend(t *testing.T) {
	t.Parallel()
	k, crash := killAt(t, "")
	r := startServer(t, rooms(), neverApplied(), stored(), settled(crash))
	k.st = r.st
	r.startRun(oneEco)
	r.awaitUnconfirmed()
	k.mu.Lock()
	k.point = "kept"
	k.mu.Unlock()
	r.startRun(redo(r.runID(), actionUndo))
	st := k.kill(r)
	if _, err := storekit.Raw(t, st).Exec(`UPDATE config_run_values SET restarted = 1`); err != nil {
		t.Fatal(err)
	}
	from := r.lines.Mark()
	after := startedAgain(t, r, st, neverApplied(), settled(nil))
	testkit.Eventually(t, "the undo over", func() bool { return after.ran().State == runDone })
	after.awaitRun(runDone, "", unitUnknown)
	after.lines.HasNot(t, from, "a second resend", cubewatch.Type('s'))
}
