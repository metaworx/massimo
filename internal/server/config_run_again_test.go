// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Retry and Undo of a settings run (AP HouseSettings v1.13, Block 4).

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

const planPath = confirmBase + "/config/plan"

// runID is the id of the Cube's run.
func (r *rig) runID() string {
	r.t.Helper()
	var v struct{ ID string }
	if code := getJSON(r.t, r.ts, "", runPath, &v); code != 200 || v.ID == "" {
		r.t.Fatalf("GET run: %d %q", code, v.ID)
	}
	return v.ID
}

// redo is the body of a Retry or an Undo of the run id.
func redo(id, action string) string { return `{"of":"` + id + `","action":"` + action + `"}` }

// eco is a thermostat's eco temperature as its C line holds it.
func (r *rig) eco(rf cube.RFAddress) float64 {
	r.t.Helper()
	v, ok := r.rt.deviceShows(rf, cfgEco)
	if !ok {
		r.t.Fatalf("no C line of %s", rf)
	}
	return v.(float64)
}

// awaitEco waits until rf's C line shows want.
func (r *rig) awaitEco(rf cube.RFAddress, want float64) {
	r.t.Helper()
	testkit.Eventually(r.t, "the eco temperature of "+rf.String(), func() bool { return r.eco(rf) == want })
}

// radio are the radio commands but the wakeups that were sent since from.
func (r *rig) radio(from testkit.Cursor) []string {
	r.t.Helper()
	return slices.DeleteFunc(r.sentTo(from), func(s string) bool { return s == "z" })
}

const ecoOne = `{"eco_temp":17}`

var oneEco = changes([3]string{"2", "0a0204", ecoOne})

// An aborted run is undone: what was sent gets its old value again, what
// was not sent is left out, and what the run before sent still counts for
// the ceiling.
func TestConfigRunUndoAborted(t *testing.T) {
	t.Parallel()
	// The H line says 60 % used, the S replies 0: the first room, a wakeup
	// and a radiogram, goes (64.25); the second, three thermostats, does
	// not.
	r := startServer(t, rooms(), quick(nil), withFake(func(fc *fakecube.Server) { fc.SetDuty(60); fc.Duty = 0 }))
	old := r.eco(0x0a0202)
	r.startRun(changes([3]string{"1", "0a0202", ecoOne}, [3]string{"2", "", ecoOne}))
	r.awaitRun(runWaiting, whyBudget, unitConfirmed, unitWaiting)
	id := r.runID()
	if code, text := callAPI(t, r.ts, "DELETE", runPath, "", ""); code != 200 {
		t.Fatalf("abort: %d %s", code, text)
	}
	r.awaitRun(runAborted, "", unitConfirmed, unitUnsent)
	body := redo(id, actionUndo)
	v := r.planned(body)
	if len(v.Rooms) != 1 || v.Rooms[0].RoomID != 1 || len(v.Rooms[0].Devices) != 1 {
		t.Fatalf("undo plan %+v", v)
	}
	if c := v.Rooms[0].Devices[0].Changes[0]; c.Old != 17.0 || c.New != old {
		t.Errorf("undo changes %+v", c)
	}
	r.startRun(body)
	// 64.25 and 4.25 more: below the ceiling.
	r.awaitRun(runDone, "", unitConfirmed)
	r.awaitEco(0x0a0202, old)
	if r.runID() == id {
		t.Errorf("the undo has the run's id")
	}
	var kind struct{ Kind string }
	getJSON(t, r.ts, "", runPath, &kind)
	if kind.Kind != runKindUndo {
		t.Errorf("kind %q", kind.Kind)
	}
}

// The sends of the run before count for the ceiling of the undo.
func TestConfigRunUndoCountsTheRunBefore(t *testing.T) {
	t.Parallel()
	// 62 % and 4.25 sent: the undo's 4.25 would be 70.5.
	r := startServer(t, rooms(), quick(nil), withFake(func(fc *fakecube.Server) { fc.SetDuty(62); fc.Duty = 0 }))
	r.startRun(oneEco)
	r.awaitRun(runDone, "", unitConfirmed)
	from := r.lines.Mark()
	r.startRun(redo(r.runID(), actionUndo))
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	r.lines.HasNot(t, from, "a radio command above the ceiling", cubewatch.Type('s', 'z'))
}

// A device that never showed the value the run sent gets the old one,
// although its C line still shows that.
func TestConfigRunUndoUnconfirmed(t *testing.T) {
	t.Parallel()
	never := confirming(300*time.Millisecond, time.Hour, 50*time.Millisecond, 50*time.Millisecond)
	r := startServer(t, never, quick(nil))
	r.startRun(oneEco)
	testkit.Eventually(t, "the value given up", func() bool {
		v := r.ran()
		return v.State == runDone && v.Rooms[0].State == unitUnconfirmed
	})
	from := r.lines.Mark()
	r.startRun(redo(r.runID(), actionUndo))
	testkit.Eventually(t, "the undo over", func() bool { return r.ran().State == runDone && len(r.radio(from)) > 0 })
	if got := r.radio(from); !slices.Equal(got, []string{"11 0a0204"}) {
		t.Errorf("sent %v", got)
	}
}

// A value something else set since the run is left alone.
func TestConfigRunUndoLeavesLaterChange(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), quick(nil))
	old := r.eco(0x0a0204)
	r.startRun(changes([3]string{"2", "0a0204", ecoOne}, [3]string{"1", "0a0202", ecoOne}))
	r.awaitRun(runDone, "", unitConfirmed, unitConfirmed)
	id := r.runID()
	if code, text := callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0202/config", "", `{"eco_temp":19}`); code != 200 {
		t.Fatalf("write: %d %s", code, text)
	}
	r.awaitEco(0x0a0202, 19)
	body := redo(id, actionUndo)
	v := r.planned(body)
	if len(v.Rooms) != 1 || v.Rooms[0].RoomID != 2 || !slices.Equal(v.Changed, []equalField{{RFAddress: "0a0202", Field: cfgEco}}) {
		t.Fatalf("undo plan %+v", v)
	}
	from := r.lines.Mark()
	r.startRun(body)
	r.awaitRun(runDone, "", unitConfirmed, unitSkipped)
	r.awaitEco(0x0a0204, old)
	if got := r.radio(from); !slices.Equal(got, []string{"11 0a0204"}) || r.eco(0x0a0202) != 19 {
		t.Errorf("sent %v", got)
	}
}

// A run that is over is held again after a restart, and can be undone.
func TestConfigRunUndoAfterRestart(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored(), settled(nil))
	old := r.eco(0x0a0204)
	r.startRun(oneEco)
	r.awaitRun(runDone, "", unitConfirmed)
	id := r.runID()
	r.stop()
	after := startedAgain(t, r, r.st, settled(nil))
	after.awaitRun(runDone, "", unitConfirmed)
	if got := after.runID(); got != id {
		t.Errorf("the run held is %s, not %s", got, id)
	}
	after.startRun(redo(id, actionUndo))
	after.awaitRun(runDone, "", unitConfirmed)
	after.awaitEco(0x0a0204, old)
	if got := after.awaitStored(runDone); got.Kind != runKindUndo || got.State != runDone {
		t.Errorf("stored %s %s", got.Kind, got.State)
	}
}

// Retry goes on with the same run: it sends what failed, and nothing that
// was confirmed.
func TestConfigRunRetry(t *testing.T) {
	t.Parallel()
	var discard atomic.Bool
	discard.Store(true)
	r := startServer(t, rooms(), stored(), settled(nil), withFake(func(fc *fakecube.Server) {
		fc.DiscardIf = func(m cube.Message) bool {
			c, err := cube.ParseRadioCommand(m.Data)
			return discard.Load() && err == nil && c.Target.RFAddress == 0x0a0204
		}
	}))
	body := changes([3]string{"2", "0a0204", ecoOne}, [3]string{"1", "0a0202", ecoOne})
	r.startRun(body)
	r.awaitRun(runDone, "", unitFailed, unitConfirmed)
	id := r.runID()
	discard.Store(false)
	// A retry of the room that is done has nothing to send.
	code, text := callAPI(t, r.ts, "POST", planPath, "", `{"of":"`+id+`","action":"retry","room_id":1}`)
	if code != 400 || !strings.Contains(text, "config_nothing_to_send") {
		t.Errorf("retry of the confirmed room: %d %s", code, text)
	}
	from := r.lines.Mark()
	r.startRun(`{"of":"` + id + `","action":"retry","room_id":2}`)
	r.awaitRun(runDone, "", unitConfirmed, unitConfirmed)
	if got := r.radio(from); !slices.Equal(got, []string{"11 0a0204"}) {
		t.Errorf("sent %v", got)
	}
	if r.runID() != id {
		t.Errorf("the retry has another id")
	}
	kept := r.awaitStored(runDone)
	// What was sent again counts anew.
	for _, v := range kept.Values {
		if v.Attempts != 1 {
			t.Errorf("%s: %d attempts", v.Device, v.Attempts)
		}
	}
	if kept.UUID != id || kept.Kind != runKindSend || kept.State != runDone || len(kept.Values) != 2 {
		t.Errorf("stored %+v", kept)
	}
	run := r.rt.runs.current()
	r.awaitAcknowledged(run)
}

// An aborted run is retried after a restart, one whose rows the server
// left as being sent too.
func TestConfigRunRetryAfterRestart(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		point string
		sent  []string
	}{
		"not sent":           {"kept", []string{"11 0a0204"}},
		"left as being sent": {"sending", []string{"11 0a0204"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r, st := killedRun(t, c.point, oneEco, `UPDATE config_runs SET state = 'aborted', ended = alive`)
			from := r.lines.Mark()
			after := startedAgain(t, r, st, settled(nil))
			var v ran
			testkit.Eventually(t, "the run held", func() bool { v = after.ran(); return v.State == runAborted })
			if s := v.Rooms[0].State; s != unitUnsent && s != unitUnknown {
				t.Errorf("room %s", s)
			}
			after.startRun(redo(after.runID(), actionRetry))
			after.awaitRun(runDone, "", unitConfirmed)
			if got := after.radio(from); !slices.Equal(got, c.sent) {
				t.Errorf("sent %v", got)
			}
		})
	}
}

// A run that ended and was stored, its command not finished when the
// server was killed, has it finished at the next start.
func TestConfigRunKilledBeforeTheCommandEnded(t *testing.T) {
	t.Parallel()
	k, crash := killAt(t, "ended")
	r := startServer(t, rooms(), stored(), settled(crash))
	k.st = r.st
	r.startRun(oneEco)
	run := r.rt.runs.current()
	st := k.kill(r)
	after := startedAgain(t, r, st, settled(nil))
	after.awaitAcknowledged(run)
}

// A value only just sent is judged once its device has been read: nothing
// goes before, and an undo sends the old value although the C line still
// shows it.
func TestConfigRunUndoJustSent(t *testing.T) {
	t.Parallel()
	answer := testkit.Scale(time.Second)
	r := startServer(t, rooms(), quick(func(o *runTimes) { o.answer = answer }))
	old := r.eco(0x0a0204)
	release := r.fc.HoldApply()
	defer release()
	r.startRun(oneEco)
	testkit.Eventually(t, "the value sent", func() bool { v := r.ran(); return v.State == runDone && v.Rooms[0].State == unitSent })
	from := r.lines.Mark()
	began := time.Now()
	r.startRun(redo(r.runID(), actionUndo))
	r.awaitRun(runWaiting, whyReading, unitUnknown)
	r.lines.Await(t, from, "the old value", cubewatch.Type('s'))
	// Built by hand, not through testkit.Scale: a lower bound, the run's own
	// wait for the device's answer, less what the first send took.
	if d := time.Since(began); d < answer/2 {
		t.Errorf("sent %s after the undo, before the device was read", d)
	}
	release()
	r.awaitRun(runDone, "", unitConfirmed)
	r.awaitEco(0x0a0204, old)
}

// A retry judges by the C line, not by the value on its way: a device that
// has not the value once it has been read is sent it again.
func TestConfigRunRetryJustSent(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), quick(nil))
	release := r.fc.HoldApply()
	defer release()
	r.startRun(oneEco)
	testkit.Eventually(t, "the value sent", func() bool { v := r.ran(); return v.State == runDone && v.Rooms[0].State == unitSent })
	from := r.lines.Mark()
	r.startRun(redo(r.runID(), actionRetry))
	r.lines.Await(t, from, "the value again", cubewatch.Type('s'))
	release()
	r.awaitRun(runDone, "", unitConfirmed)
	r.awaitEco(0x0a0204, 17)
}

// A retry of a field that was cut off twice sends it, and once more where
// that is cut off too: what the retry sends first is no resend of a cut.
func TestConfigRunRetryCutOff(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), quick(nil), cutAt(0, false))
	r.startRun(oneEco)
	r.awaitRun(runDone, "", unitUnknown)
	from := r.lines.Mark()
	r.startRun(redo(r.runID(), actionRetry))
	r.awaitRun(runDone, "", unitUnknown)
	if got := r.radio(from); len(got) != 2 {
		t.Errorf("sent %v", got)
	}
}

// What a Retry or an Undo is refused for.
func TestConfigRunAgainRefused(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), quick(nil), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }))
	refused := func(body string, status int, code string) {
		t.Helper()
		got, text := callAPI(t, r.ts, "POST", planPath, "", body)
		var e failure
		_ = json.Unmarshal([]byte(text), &e)
		if got != status || code != "" && e.Code != code {
			t.Errorf("%s: %d %s, want %d %s", body, got, text, status, code)
		}
		if got2, text := callAPI(t, r.ts, "POST", runPath+"?plan=x", "", body); got2 != status {
			t.Errorf("run of %s: %d %s", body, got2, text)
		}
	}
	refused(redo("none", actionUndo), 404, "config_run_unknown")
	r.startRun(oneEco)
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	id := r.runID()
	refused(redo(id, actionRetry), 409, "config_run_running")
	if code, text := callAPI(t, r.ts, "DELETE", runPath, "", ""); code != 200 {
		t.Fatalf("abort: %d %s", code, text)
	}
	r.awaitRun(runAborted, "", unitUnsent)
	refused(redo(id, "redo"), 400, "")
	refused(`{"of":"`+id+`"}`, 400, "")
	refused(`{"of":"`+id+`","action":"undo","room_id":2}`, 400, "")
	refused(`{"of":"`+id+`","action":"retry","room_id":1}`, 404, "room_unknown")
	refused(`{"of":"`+id+`","action":"retry","changes":[{"room_id":2,"set":{}}]}`, 400, "")
	refused(`{"changes":[],"room_id":2}`, 400, "")
	// Nothing was sent: there is nothing to undo.
	refused(redo(id, actionUndo), 400, "config_nothing_to_send")
}

// A run that changed key locks needs the capability lock for its retry and
// its undo too.
func TestConfigRunAgainNeedsLock(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), withOptions(storeOptions(t, "", "secret")), quick(nil))
	if _, err := r.st.AddRole(context.Background(), store.Role{Key: "conf", Capabilities: []string{"read", "configure"}}, 0); err != nil {
		t.Fatal(err)
	}
	token := userToken(t, r.st, "conny", "conf")
	boss := userToken(t, r.st, "boss", store.RoleOwner)
	body := changes([3]string{"2", "0a0204", `{"locked":true}`})
	code, text := callAPI(t, r.ts, "POST", planPath, boss, body)
	var v configPlanView
	if code != 200 || json.Unmarshal([]byte(text), &v) != nil {
		t.Fatalf("plan: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "POST", runPath+"?plan="+v.Plan, boss, body); code != 202 {
		t.Fatalf("run: %d %s", code, text)
	}
	var run struct{ ID, State string }
	testkit.Eventually(t, "the run done", func() bool {
		getJSON(t, r.ts, boss, runPath, &run)
		return run.State == runDone
	})
	for _, action := range []string{actionRetry, actionUndo} {
		for _, path := range []string{planPath, runPath + "?plan=x"} {
			if code, text := callAPI(t, r.ts, "POST", path, token, redo(run.ID, action)); code != 403 {
				t.Errorf("%s %s: %d %s", action, path, code, text)
			}
		}
	}
}

// neverApplied is a fake Cube that accepts the writes and never applies
// them, the value given up after a moment.
func neverApplied() startOpt {
	return confirming(300*time.Millisecond, time.Hour, 50*time.Millisecond, 50*time.Millisecond)
}

// awaitUnconfirmed waits until the run is done and its one room given up.
func (r *rig) awaitUnconfirmed() {
	r.t.Helper()
	testkit.Eventually(r.t, "the value given up", func() bool {
		v := r.ran()
		return v.State == runDone && len(v.Rooms) == 1 && v.Rooms[0].State == unitUnconfirmed
	})
}

// An undo of a value never shown, cut off, is sent again although the C
// line shows the old value all along.
func TestConfigRunUndoUnconfirmedCutOff(t *testing.T) {
	t.Parallel()
	r := startServer(t, neverApplied(), quick(nil), cutAt(2, false))
	r.startRun(oneEco)
	r.awaitUnconfirmed()
	from := r.lines.Mark()
	r.startRun(redo(r.runID(), actionUndo))
	testkit.Eventually(t, "the undo over", func() bool { return r.ran().State == runDone && len(r.radio(from)) > 1 })
	if got := r.radio(from); !slices.Equal(got, []string{"11 0a0204", "11 0a0204"}) {
		t.Errorf("sent %v", got)
	}
}

// An undo of a value never shown, killed before the Cube accepted it,
// still sends the old value after the restart, and once.
func TestConfigRunUndoUnconfirmedKilled(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ point, change string }{
		"before its device was read": {"kept", ""},
		"while sending":              {"sending", ""},
		"waiting to be sent":         {"kept", `UPDATE config_run_values SET state = 'waiting', cut_at = NULL`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k, crash := killAt(t, "")
			r := startServer(t, rooms(), neverApplied(), stored(), settled(crash))
			k.st = r.st
			r.startRun(oneEco)
			r.awaitUnconfirmed()
			k.mu.Lock()
			k.point = c.point
			k.mu.Unlock()
			r.startRun(redo(r.runID(), actionUndo))
			st := k.kill(r)
			if c.change != "" {
				if _, err := storekit.Raw(t, st).Exec(c.change); err != nil {
					t.Fatal(err)
				}
			}
			from := r.lines.Mark()
			after := startedAgain(t, r, st, neverApplied(), settled(nil))
			testkit.Eventually(t, "the undo over", func() bool { return after.ran().State == runDone })
			after.awaitRun(runDone, "", unitConfirmed)
			if got := after.radio(from); !slices.Equal(got, []string{"11 0a0204"}) {
				t.Errorf("sent %v", got)
			}
		})
	}
}

// A forced value waiting to be sent is left alone where something else set
// another one meanwhile.
func TestConfigRunUndoUnconfirmedThenChanged(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), confirming(2*time.Second, time.Hour, 50*time.Millisecond, 50*time.Millisecond), quick(nil))
	r.startRun(oneEco)
	r.awaitUnconfirmed()
	r.fc.SetDuty(69)
	r.fc.Drop()
	testkit.Eventually(t, "the budget read", func() bool { return r.rt.client.Budget().DutyCyclePct == 69 })
	from := r.lines.Mark()
	r.startRun(redo(r.runID(), actionUndo))
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	if code, text := r.besideTheLock("PUT", "/devices/0a0204/config", `{"eco_temp":19}`); code != 200 {
		t.Fatalf("write: %d %s", code, text)
	}
	r.awaitRun(runDone, "", unitSkipped)
	if got := r.radio(from); !slices.Equal(got, []string{"11 0a0204"}) {
		t.Errorf("sent beside the one write: %v", got)
	}
}

// A retried run is under the id of the run before, whose goroutine may
// still judge what it sent: a late write of it leaves the retried run
// live, and a restart takes it up.
func TestConfigRunRetryBesideTheOldRunsWrite(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored(), settled(nil), quick(func(o *runTimes) { o.answer = time.Hour }))
	release := r.fc.HoldApply()
	defer release()
	r.startRun(oneEco)
	testkit.Eventually(t, "the value sent", func() bool { v := r.ran(); return v.State == runDone && v.Rooms[0].State == unitSent })
	old := r.rt.runs.current()
	r.startRun(redo(r.runID(), actionRetry))
	r.awaitRun(runWaiting, whyReading, unitUnknown)
	if err := r.s.saveRun(r.rt, old, true); err != nil {
		t.Fatal(err)
	}
	if got := r.keptRun(); !got.Live() {
		t.Fatalf("the retried run is stored as %s", got.State)
	}
	r.stop()
	release()
	after := startedAgain(t, r, r.st, settled(nil), quick(nil))
	after.awaitRun(runDone, "", unitConfirmed)
}

// An undo after a retry that was aborted still knows that the run sent the
// value, and sends the old one although the C line shows it.
func TestConfigRunUndoAfterAbortedRetry(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), neverApplied(), quick(nil))
	r.startRun(oneEco)
	r.awaitUnconfirmed()
	r.fc.SetDuty(69)
	r.fc.Drop()
	testkit.Eventually(t, "the budget read", func() bool { return r.rt.client.Budget().DutyCyclePct == 69 })
	id := r.runID()
	r.startRun(redo(id, actionRetry))
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	if code, text := callAPI(t, r.ts, "DELETE", runPath, "", ""); code != 200 {
		t.Fatalf("abort: %d %s", code, text)
	}
	r.awaitRun(runAborted, "", unitUnsent)
	r.fc.SetDuty(0)
	r.fc.Drop()
	testkit.Eventually(t, "the budget read", func() bool { return r.rt.client.Budget().DutyCyclePct == 0 })
	from := r.lines.Mark()
	r.startRun(redo(id, actionUndo))
	testkit.Eventually(t, "the undo over", func() bool { return r.ran().State == runDone && len(r.radio(from)) > 0 })
	if got := r.radio(from); !slices.Equal(got, []string{"11 0a0204"}) {
		t.Errorf("sent %v", got)
	}
}

// awaitStored waits until the run is stored in state: the store is written
// after the run shows it.
func (r *rig) awaitStored(state string) store.ConfigRun {
	r.t.Helper()
	var got store.ConfigRun
	testkit.Eventually(r.t, "the run stored as "+state, func() bool {
		got = r.keptRun()
		return got.State == state
	})
	return got
}

// awaitAcknowledged waits until the run's command is finished, which comes
// after the run's end.
func (r *rig) awaitAcknowledged(run *configRun) {
	r.t.Helper()
	testkit.Eventually(r.t, "the run's command acknowledged", func() bool {
		got, _ := r.commandRow(run)
		return got == store.StateAcknowledged
	})
}

// A setpoint a retried run moves is said to be the retrier's, not the first
// starter's.
func TestSetByARetriedSettingsRun(t *testing.T) {
	t.Parallel()
	// The ceiling holds the run until the test frees the budget.
	r := byRig(t, sbDevices, radiatorDay(t, evening...), quick(nil), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }))
	anna, bert := userToken(t, r.st, "anna", "owner"), userToken(t, r.st, "bert", "owner")
	autoAt(t, r, 0x0a0204, 21)
	run := func(token, body string) {
		t.Helper()
		code, text := callAPI(t, r.ts, "POST", confirmBase+"/config/plan", token, body)
		var v configPlanView
		if code != 200 || json.Unmarshal([]byte(text), &v) != nil {
			t.Fatalf("plan: %d %s", code, text)
		}
		if code, text := callAPI(t, r.ts, "POST", runPath+"?plan="+v.Plan, token, body); code != 202 {
			t.Fatalf("run: %d %s", code, text)
		}
	}
	run(anna, changes([3]string{"2", "", `{"program":` + weekAt(23.5) + `}`}))
	id := r.rt.runs.current().id
	if code, text := callAPI(t, r.ts, "DELETE", runPath, anna, ""); code != 200 {
		t.Fatalf("abort: %d %s", code, text)
	}
	testkit.Eventually(t, "the run over", func() bool { return !r.rt.runs.current().live() })
	from := r.lines.Mark()
	run(bert, `{"of":"`+id+`","action":"retry"}`)
	r.fc.SetDuty(0)
	r.fc.Drop() // the next greeting reports the free budget
	r.lines.AwaitN(t, from, "the week to the room", 7, cubewatch.Type('s'))
	isBy(t, stateOf(t, r, anna, 0x0a0204, "", 23.5), setByUser, "bert")
}
