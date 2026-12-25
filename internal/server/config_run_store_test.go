// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A settings run kept in the store (AP HouseSettings v1.5, Block 3): what
// it goes on with after the server was killed or stopped, and when it must
// not go on.

import (
	"context"
	"io"
	"os"
	"path/filepath"
	goruntime "runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// keptRun is the Cube's run as the store holds it.
func (r *rig) keptRun() store.ConfigRun {
	r.t.Helper()
	got, ok, err := r.st.ConfigRunOf(context.Background(), r.rt.storeID.Load())
	if err != nil || !ok {
		r.t.Fatalf("stored run: %v %v", ok, err)
	}
	return got
}

// copyStore is a copy of st and its keys in a new directory: with the
// database, what a killed server would leave.
func copyStore(t *testing.T, st *store.Store) string {
	dir := t.TempDir()
	files, err := os.ReadDir(st.Dir())
	if err != nil {
		t.Error(err)
		return dir
	}
	for _, f := range files {
		if f.IsDir() || strings.HasPrefix(f.Name(), store.FileName) {
			continue
		}
		in, err := os.Open(filepath.Join(st.Dir(), f.Name()))
		if err != nil {
			t.Error(err)
			continue
		}
		out, err := os.OpenFile(filepath.Join(dir, f.Name()), os.O_CREATE|os.O_WRONLY, 0o600)
		if err == nil {
			_, err = io.Copy(out, in)
			out.Close()
		}
		in.Close()
		if err != nil {
			t.Error(err)
		}
	}
	if err := st.Backup(context.Background(), store.Path(dir)); err != nil {
		t.Error(err)
	}
	return dir
}

// killed starts the run of body on r, started with crash, and ends the
// server as a kill at its nth arrival at point would: the store is the
// copy made there.
type killer struct {
	mu    sync.Mutex
	point string
	st    *store.Store
	dir   string
	done  chan struct{}
}

func killAt(t *testing.T, point string) (*killer, func(*runTimes)) {
	k := &killer{point: point, done: make(chan struct{})}
	return k, func(o *runTimes) {
		o.crash = func(at string) {
			k.mu.Lock()
			if at != k.point || k.dir != "" {
				k.mu.Unlock()
				return
			}
			k.dir = copyStore(t, k.st)
			k.mu.Unlock()
			close(k.done)
			goruntime.Goexit()
		}
	}
}

// kill waits for the point, ends r and opens the store as it was there.
func (k *killer) kill(r *rig) *store.Store {
	r.t.Helper()
	select {
	case <-k.done:
	case <-time.After(testkit.Scale(10 * time.Second)):
		r.t.Fatalf("the run never reached %q", k.point)
	}
	r.stop()
	return storekit.Open(r.t, k.dir)
}

// startedAgain is a server over st and the fake Cube of r.
func startedAgain(t *testing.T, r *rig, st *store.Store, opts ...startOpt) *rig {
	t.Helper()
	return startServer(t, append([]startOpt{onStore(st), overFake(r.fc, r.addr)}, opts...)...)
}

// settled are the run's waits after a restart, cut short.
func settled(f func(*runTimes)) startOpt {
	return quick(func(o *runTimes) {
		o.settle = 30 * time.Millisecond
		if f != nil {
			f(o)
		}
	})
}

// states are the stored run's values, each its field and state.
func (r *rig) states() []string {
	var out []string
	for _, v := range r.keptRun().Values {
		out = append(out, v.Device+" "+v.Field+" "+v.State)
	}
	return out
}

// A server killed at each point between two writes goes on: what the
// devices show is confirmed, what they do not is sent once more, and the
// run's command is finished.
func TestConfigRunKilledAndStarted(t *testing.T) {
	t.Parallel()
	body := changes([3]string{"2", "0a0204", `{"eco_temp":17}`}, [3]string{"1", "0a0202", `{"eco_temp":17}`})
	for point, want := range map[string]int{
		// the radiograms sent after the restart
		"kept":    2,
		"sending": 2,
		"replied": 1,
		"saved":   1,
	} {
		t.Run(point, func(t *testing.T) {
			t.Parallel()
			k, crash := killAt(t, point)
			r := startServer(t, rooms(), stored(), settled(crash))
			k.st = r.st
			r.startRun(body)
			run := r.rt.runs.current()
			st := k.kill(r)
			from := r.lines.Mark()
			after := startedAgain(t, r, st, settled(nil))
			after.awaitRun(runDone, "", unitConfirmed, unitConfirmed)
			var radio []string
			for _, s := range after.sentTo(from) {
				if s != "z" {
					radio = append(radio, s)
				}
			}
			if len(radio) != want {
				t.Errorf("sent after the restart %v", radio)
			}
			if got, result := after.commandRow(run); got != store.StateAcknowledged {
				t.Errorf("command %s %s", got, result)
			}
			if got := after.keptRun(); got.State != runDone {
				t.Errorf("stored %s %s", got.State, got.Why)
			}
		})
	}
}

// What a device shows after the restart judges what was on its way: a
// value somebody else set meanwhile is not put back.
func TestConfigRunKilledValueChanged(t *testing.T) {
	t.Parallel()
	k, crash := killAt(t, "sending")
	r := startServer(t, rooms(), stored(), settled(crash))
	k.st = r.st
	r.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":17}`}))
	st := k.kill(r)
	// Somebody sets another eco temperature while the server is away.
	other := startServer(t, overFake(r.fc, r.addr), stored(), settled(nil))
	other.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":19}`}))
	other.awaitRun(runDone, "", unitConfirmed)
	other.stop()
	from := r.lines.Mark()
	after := startedAgain(t, r, st, settled(nil))
	after.awaitRun(runDone, "", unitSkipped)
	after.lines.HasNot(t, from, "a value put back", cubewatch.Type('s', 'z'))
}

// A day of two radiograms: with none of it, or the first of it, on the
// device the day is sent again whole; with all of it none is.
func TestConfigRunKilledHalfADay(t *testing.T) {
	t.Parallel()
	day := `{"program":{"monday":` + longDay(18, 9) + `}}`
	for name, c := range map[string]struct {
		taken int // the radiograms the Cube passes on before the kill
		sent  int // and after the restart
	}{"nothing": {0, 2}, "half": {1, 2}, "all": {2, 0}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k, crash := killAt(t, "replied")
			var mu sync.Mutex
			seen, cut := 0, true
			discard := withFake(func(fc *fakecube.Server) {
				fc.DiscardIf = func(m cube.Message) bool {
					mu.Lock()
					defer mu.Unlock()
					if m.Type != 's' || !cut {
						return false
					}
					seen++
					return seen > c.taken
				}
			})
			r := startServer(t, rooms(), stored(), discard, settled(crash))
			k.st = r.st
			r.startRun(changes([3]string{"2", "0a0204", day}))
			st := k.kill(r)
			mu.Lock()
			cut = false
			mu.Unlock()
			from := r.lines.Mark()
			after := startedAgain(t, r, st, settled(nil))
			after.awaitRun(runDone, "", unitConfirmed)
			got := slices.DeleteFunc(after.sentTo(from), func(s string) bool { return s == "z" })
			if len(got) != c.sent {
				t.Errorf("sent after the restart %v", got)
			}
		})
	}
}

// A server killed while sending, started, and killed there again sends
// the room after that start no more: a room is sent again after a restart
// once at most.
func TestConfigRunCrashLoop(t *testing.T) {
	t.Parallel()
	k, crash := killAt(t, "sending")
	r := startServer(t, rooms(), stored(), settled(crash))
	k.st = r.st
	r.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":17}`}))
	st := k.kill(r)
	k2, crash2 := killAt(t, "sending")
	k2.st = st
	second := startedAgain(t, r, st, settled(crash2))
	st = k2.kill(second)
	from := r.lines.Mark()
	third := startedAgain(t, r, st, settled(nil))
	third.awaitRun(runDone, "", unitUnconfirmed)
	third.lines.HasNot(t, from, "a third try", cubewatch.Type('s', 'z'))
}

// An orderly stop leaves the run live, paused; the next start goes on,
// after the Cube's first greeting and runTimes.settle, not before.
func TestConfigRunPausedAndResumed(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored(), settled(nil))
	r.fc.SetDuty(69)
	r.fc.Drop()
	testkit.Eventually(t, "the budget read", func() bool { return r.rt.client.Budget().DutyCyclePct == 69 })
	r.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":17}`}))
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	r.stop()
	r.fc.SetDuty(0)
	from := r.lines.Mark()
	held := startedAgain(t, r, r.st, settled(func(o *runTimes) { o.settle = time.Hour }))
	held.awaitRun(runWaiting, whyRestart, unitWaiting)
	// The start left the run's command unfinished.
	run := held.rt.runs.current()
	if c, _, err := held.st.CommandByUUID(context.Background(), run.command); err != nil || c.State != store.StateSent {
		t.Errorf("command %s %v", c.State, err)
	}
	held.lines.HasNot(t, from, "a radio command before the settle time", cubewatch.Type('s', 'z'))
	held.stop()
	began := time.Now()
	const settle = 500 * time.Millisecond
	after := startedAgain(t, held, r.st, settled(func(o *runTimes) { o.settle = settle }))
	after.lines.Await(t, from, "the radio command", cubewatch.Type('s'))
	if d := time.Since(began); d < settle {
		t.Errorf("sent %s after the start", d)
	}
	after.awaitRun(runDone, "", unitConfirmed)
	var lines []event
	getJSON(t, after.ts, "", confirmBase+"/log?limit=500&kind=config_run", &lines)
	var states []string
	for _, e := range lines {
		states = append(states, e.Summary["state"].(string))
	}
	for _, want := range []string{runPaused, runResumed} {
		if !slices.Contains(states, want) {
			t.Errorf("no %s in %v", want, states)
		}
	}
}

// A run the server was away from too long, or whose starter is gone, ends
// without a radio command; an aborted one stays aborted.
func TestConfigRunNotResumed(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		change string // in the store, before the next start
		why    string
	}{
		"away a day":             {`UPDATE config_runs SET alive = strftime('%Y-%m-%dT%H:%M:%fZ', 'now', '-25 hours')`, whyAway},
		"a clock that was ahead": {`UPDATE config_runs SET alive = strftime('%Y-%m-%dT%H:%M:%fZ', 'now', '+1 hour')`, whyAway},
		"starter gone":           {`UPDATE config_runs SET user_id = 999`, whyStarter},
		"idle two hours":         {`UPDATE config_runs SET idle = 7200`, whyIdle},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			k, crash := killAt(t, "kept")
			r := startServer(t, rooms(), stored(), settled(crash))
			k.st = r.st
			r.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":17}`}))
			run := r.rt.runs.current()
			st := k.kill(r)
			if _, err := storekit.Raw(t, st).Exec(c.change); err != nil {
				t.Fatal(err)
			}
			from := r.lines.Mark()
			after := startedAgain(t, r, st, settled(nil))
			after.awaitRun(runInterrupted, c.why, unitUnsent)
			after.lines.HasNot(t, from, "a radio command", cubewatch.Type('s', 'z'))
			if got, result := after.commandRow(run); got != store.StateFailed {
				t.Errorf("command %s %s", got, result)
			}
			testkit.Eventually(t, "the end stored", func() bool {
				got := after.keptRun()
				return got.State == runInterrupted && got.Why == c.why
			})
		})
	}
}

// An aborted run is not taken up again, and the next run takes its place.
func TestConfigRunAbortedStaysAborted(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored(), settled(nil), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }))
	body := changes([3]string{"2", "0a0204", `{"eco_temp":17}`})
	r.startRun(body)
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	if code, text := callAPI(t, r.ts, "DELETE", runPath, "", ""); code != 200 {
		t.Fatalf("abort: %d %s", code, text)
	}
	if got := r.keptRun(); got.State != runAborted {
		t.Errorf("stored at the answer: %s", got.State)
	}
	first := r.keptRun().UUID
	r.awaitRun(runAborted, "", unitUnsent)
	r.stop()
	after := startedAgain(t, r, r.st, settled(nil))
	if v := after.ran(); v.State != runNone {
		t.Errorf("run after the restart %s", v.State)
	}
	after.startRun(body)
	if got := after.keptRun(); got.UUID == first {
		t.Errorf("the run before is still stored")
	}
}

// Removing the Cube ends its run in the store.
func TestConfigRunCubeRemoved(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored(), settled(nil), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }))
	r.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":17}`}))
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	id := r.rt.storeID.Load()
	if _, err := r.st.RemoveCube(context.Background(), "KEQ0000100", 0); err != nil {
		t.Fatal(err)
	}
	var state, why string
	if err := storekit.Raw(t, r.st).QueryRow(`SELECT state, why FROM config_runs WHERE cube_id = ?`, id).Scan(&state, &why); err != nil {
		t.Fatal(err)
	}
	if state != runInterrupted || why != whyStopped {
		t.Errorf("run %s %s", state, why)
	}
	if _, ok, err := r.st.ConfigRunOf(context.Background(), id); ok || err != nil {
		t.Errorf("a removed Cube's run: %v %v", ok, err)
	}
}

// Who may not send any more: gone, disabled, without configure, without
// lock for key locks, an API key revoked.
func TestConfigRunStarterGone(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	ctx := context.Background()
	add := func(name, role string) store.User {
		u, err := r.st.AddUser(ctx, store.User{Name: name, Role: role}, "", 0)
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	admin, viewer, user := add("anna", store.RoleOwner), add("vera", store.RoleViewer), add("uwe", store.RoleOperator)
	key, _, err := r.st.AddToken(ctx, user.ID, store.TokenAPI, "script", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	gone := func(run *configRun) bool {
		t.Helper()
		g, err := r.s.starterGone(ctx, run)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	for name, c := range map[string]struct {
		run  *configRun
		gone bool
	}{
		"nobody":    {&configRun{}, false},
		"admin":     {&configRun{userID: admin.ID, locks: true}, false},
		"viewer":    {&configRun{userID: viewer.ID}, true},
		"unknown":   {&configRun{userID: 999}, true},
		"their key": {&configRun{userID: user.ID, tokenID: key.ID}, false},
		"no key":    {&configRun{userID: user.ID, tokenID: 999}, true},
	} {
		if got := gone(c.run); got != c.gone {
			t.Errorf("%s: gone %v", name, got)
		}
	}
	if _, err := r.st.RevokeToken(ctx, key.ID); err != nil {
		t.Fatal(err)
	}
	if !gone(&configRun{userID: user.ID, tokenID: key.ID}) {
		t.Error("a revoked key passes")
	}
	if _, err := r.st.UpdateUser(ctx, "uwe", func(u *store.User) error { u.Disabled = true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	if !gone(&configRun{userID: user.ID}) {
		t.Error("a disabled user passes")
	}
}

// An update that is due holds the next room, and the run goes on once the
// hold lapses, at most yieldMax in a window.
func TestConfigRunYieldsToAnUpdate(t *testing.T) {
	t.Parallel()
	// The hold is longer than a run may be idle, and is not idle time.
	r := startServer(t, rooms(), quick(func(o *runTimes) {
		o.yield, o.yieldMax, o.idle = 2500*time.Millisecond, time.Hour, 2*time.Second
	}))
	now := time.Now()
	r.s.yieldRuns(now)
	from := r.lines.Mark()
	r.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":17}`}))
	r.awaitRun(runWaiting, whyUpdate, unitWaiting)
	r.lines.HasNot(t, from, "a radio command during the hold", cubewatch.Type('s', 'z'))
	if why := r.s.radioBusy(); why != "" {
		t.Errorf("radio busy %q", why)
	}
	r.awaitRun(runDone, "", unitConfirmed)
	// Past yieldMax nothing is held any more.
	r.s.yieldUntil.Store(0)
	r.s.yieldRuns(now.Add(2 * time.Hour))
	if r.s.holdsRuns() {
		t.Error("held past the limit of the window")
	}
}

// While a run waits for a Cube that does not answer, the log gets no line
// a round.
func TestConfigRunQuietWhileMute(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored(), quick(nil), editOptions(func(o *Options) {
		o.cubeOptions = func(c *cubelan.Options) { c.ReplyTimeout = testkit.QuickReplyTimeout }
	}))
	r.fc.SetSilent(true)
	from := r.lines.Mark()
	r.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":17}`}))
	r.awaitRun(runWaiting, whyCube, unitWaiting)
	lines := func() int {
		var out []event
		getJSON(t, r.ts, "", confirmBase+"/log?level=debug&limit=500&kind=config_run,config_run_room,command", &out)
		return len(out)
	}
	wakeups := func() int { return len(r.lines.Since(from, cubewatch.Type('z'))) }
	testkit.Eventually(t, "a second try", func() bool { return wakeups() >= 2 })
	n, w := lines(), wakeups()
	testkit.Eventually(t, "three more tries", func() bool { return wakeups() >= w+3 })
	if got := lines(); got != n {
		t.Errorf("%d log lines, then %d", n, got)
	}
}

// What was on its way at a restart is judged by what the device showed
// before the send too, a day of two radiograms half by half.
func TestJudgeRestart(t *testing.T) {
	t.Parallel()
	day := func(temp float64, points int) cube.DayProgram {
		var d cube.DayProgram
		for i := 1; i < points; i++ {
			d = append(d, cube.SwitchPoint{Temp: temp + float64(i%2), Until: i * 60})
		}
		return append(d, cube.SwitchPoint{Temp: 16, Until: 24 * 60})
	}
	old, was, new := day(18, 9), day(12, 9), day(21, 9)
	half := func(before cube.DayProgram) cube.DayProgram {
		return append(slices.Clone(new[:firstPoints]), before[firstPoints:]...)
	}
	for name, c := range map[string]struct {
		old, was, new, shown any
		want                 cutVerdict
	}{
		"new":                       {old, was, new, new, cutConfirmed},
		"old":                       {old, was, new, old, cutResend},
		"what it showed":            {old, was, new, was, cutResend},
		"something else":            {old, was, new, day(5, 9), cutChanged},
		"the first radiogram of it": {old, was, new, half(was), cutResend},
		"nothing known before":      {nil, nil, new, day(5, 9), cutResend},
		"a value, as before":        {17.0, 18.0, 19.0, 18.0, cutResend},
		"a value, changed":          {17.0, 18.0, 19.0, 15.0, cutChanged},
	} {
		if got := judgeRestart(c.old, c.was, c.new, c.shown, false); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// An update that is due refuses a command already in the queue at its
// turn: nothing goes, and the run says it is the update.
func TestConfigRunQueuedCommandYields(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), runTimesFor(nil))
	r.fc.SetSilent(true)
	first := r.lines.Mark()
	r.rt.queue.Enqueue(engine.Command{Priority: engine.PriorityHigh, Lines: []cube.Message{cube.CmdLockControls(cube.Target{RFAddress: 0x0a0203}, true)}})
	r.lines.Await(t, first, "the command in front", cubewatch.Type('s'))
	from := r.lines.Mark()
	r.startRun(changes([3]string{"1", "0a0202", `{"eco_temp":17}`}))
	testkit.Eventually(t, "the run's command queued", func() bool { return r.rt.queue.Pending(func(c engine.Command) bool { return c.Wakeup }) })
	r.s.yieldUntil.Store(time.Now().Add(time.Hour).UnixNano())
	r.fc.SetSilent(false)
	r.awaitRun(runWaiting, whyUpdate, unitWaiting)
	r.lines.HasNot(t, from, "the refused command's wakeup", cubewatch.Type('z'))
	r.s.yieldUntil.Store(0)
	r.awaitRun(runDone, "", unitConfirmed)
}

// The night's due update holds the runs before it asks whether the radio
// is quiet, and starts once no room is being sent: between two rooms.
func TestConfigRunAndTheNightUpdate(t *testing.T) {
	t.Parallel()
	b := newNightBox(t, storekit.Open(t, ""), &fakeFinder{tag: "v0.1.0-alpha.10"}, nil)
	run := &configRun{state: runRunning, busy: true}
	for _, rt := range b.s.runtimes() {
		rt.runs.run = run
	}
	if n := b.tick(t, nightAt(3, 0)); n != 0 || !b.s.holdsRuns() {
		t.Fatalf("while a room is sent: %d starts, held %v", n, b.s.holdsRuns())
	}
	run.setSending(false)
	if n := b.tick(t, nightAt(3, 1)); n != 1 {
		t.Fatalf("between two rooms: %d starts", n)
	}
}
