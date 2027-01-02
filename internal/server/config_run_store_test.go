// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A settings run kept in the store (AP HouseSettings v1.5, Block 3): what
// it goes on with after the server was killed or stopped, and when it must
// not go on.

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	goruntime "runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/serverbackup"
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
	r.duty(69)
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
	// Held again, over, for a retry or an undo.
	if v := after.ran(); v.State != runAborted {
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
	// Somebody's day that is the old one in its first radiogram's points
	// only.
	others := slices.Clone(old)
	others[firstPoints].Temp = 7
	tail := append(slices.Clone(old[:firstPoints]), new[firstPoints:]...)
	for name, c := range map[string]struct {
		old, was, new, shown any
		want                 cutVerdict
	}{
		"the second radiogram of it":    {old, was, new, tail, cutResend},
		"the old first part of another": {old, was, new, others, cutChanged},
		"new":                           {old, was, new, new, cutConfirmed},
		"old":                           {old, was, new, old, cutResend},
		"what it showed":                {old, was, new, was, cutResend},
		"something else":                {old, was, new, day(5, 9), cutChanged},
		"the first radiogram of it":     {old, was, new, half(was), cutResend},
		"nothing known before":          {nil, nil, new, day(5, 9), cutResend},
		"a value, as before":            {17.0, 18.0, 19.0, 18.0, cutResend},
		"a value, changed":              {17.0, 18.0, 19.0, 15.0, cutChanged},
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
	speak := r.muteAt('s')
	first := r.lines.Mark()
	r.rt.queue.Enqueue(engine.Command{Priority: engine.PriorityHigh, Lines: []cube.Message{cube.CmdLockControls(cube.Target{RFAddress: 0x0a0203}, true)}})
	r.lines.Await(t, first, "the command in front", cubewatch.Type('s'))
	from := r.lines.Mark()
	r.startRun(changes([3]string{"1", "0a0202", `{"eco_temp":17}`}))
	testkit.Eventually(t, "the run's command queued", func() bool { return r.rt.queue.Pending(func(c engine.Command) bool { return c.Wakeup }) })
	r.s.yieldUntil.Store(time.Now().Add(time.Hour).UnixNano())
	speak()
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

// The update check asks for the run once: a run that ends between two
// asks would take the server down.
func TestConfigRunEndsDuringTheUpdateCheck(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms())
	run := &configRun{state: runRunning}
	r.rt.runs.mu.Lock()
	r.rt.runs.run = run
	r.rt.runs.mu.Unlock()
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-stop:
				return
			default:
				run.set(runDone, "")
				run.set(runRunning, "")
			}
		}
	}()
	defer func() { close(stop); <-done }()
	for range 20000 {
		r.s.radioBusy()
	}
}

const refuseRuns = `CREATE TRIGGER no_run BEFORE UPDATE ON config_runs BEGIN SELECT RAISE(ABORT, 'disk full'); END`

// waitingRun starts a run that waits for the budget.
func waitingRun(t *testing.T, opts ...startOpt) *rig {
	t.Helper()
	r := startServer(t, append([]startOpt{rooms(), stored(), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) })}, opts...)...)
	r.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":17}`}))
	r.awaitRun(runWaiting, whyBudget, unitWaiting)
	return r
}

// An abort the store does not take is written again: by the run until the
// store takes it, or by a second abort.
func TestConfigRunAbortNotStored(t *testing.T) {
	t.Parallel()
	for name, tick := range map[string]time.Duration{"by itself": 10 * time.Millisecond, "by a second abort": time.Hour} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var ended, rounds atomic.Int32
			r := waitingRun(t, settled(func(o *runTimes) {
				o.tick = tick
				o.crash = func(at string) {
					switch at {
					case "ended":
						ended.Add(1)
					case "over":
						rounds.Add(1)
					}
				}
			}))
			raw := storekit.Raw(t, r.st)
			if _, err := raw.Exec(refuseRuns); err != nil {
				t.Fatal(err)
			}
			if code, text := callAPI(t, r.ts, "DELETE", runPath, "", ""); code < 500 {
				t.Fatalf("an abort not stored: %d %s", code, text)
			}
			r.awaitRun(runAborted, "", unitUnsent)
			// The run stores its end once itself, after it shows it.
			testkit.Eventually(t, "the run's own try to store its end", func() bool { return ended.Load() > 0 })
			if tick != time.Hour {
				testkit.Eventually(t, "the run at its end, still not stored", func() bool { return rounds.Load() >= 3 })
			}
			if _, err := raw.Exec(`DROP TRIGGER no_run`); err != nil {
				t.Fatal(err)
			}
			if tick == time.Hour {
				if code, text := callAPI(t, r.ts, "DELETE", runPath, "", ""); code != 200 {
					t.Fatalf("the second abort: %d %s", code, text)
				}
			}
			testkit.Eventually(t, "the abort stored", func() bool { return r.keptRun().State == runAborted })
		})
	}
}

// A store that refuses the run is said once, and once that it takes it
// again; nothing is sent meanwhile.
func TestConfigRunStoreRefuses(t *testing.T) {
	t.Parallel()
	var rounds atomic.Int32
	r := startServer(t, rooms(), stored(), withLog(slog.LevelWarn), settled(func(o *runTimes) {
		o.crash = func(at string) {
			if at == "saved" {
				rounds.Add(1)
			}
		}
	}))
	raw := storekit.Raw(t, r.st)
	if _, err := raw.Exec(refuseRuns); err != nil {
		t.Fatal(err)
	}
	from, mark := r.lines.Mark(), r.log.Mark()
	r.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":17}`}))
	r.awaitRun(runWaiting, whyStore, unitWaiting)
	testkit.Eventually(t, "ten rounds", func() bool { return rounds.Load() >= 10 })
	r.lines.HasNot(t, from, "a radio command of rows not stored", cubewatch.Type('s', 'z'))
	said := func(msg string) int {
		return len(r.log.Since(mark, func(rec testkit.Record) bool { return rec.Msg == msg }))
	}
	if n := said("settings run: not stored"); n != 1 {
		t.Errorf("%d warnings of the refusal", n)
	}
	if _, err := raw.Exec(`DROP TRIGGER no_run`); err != nil {
		t.Fatal(err)
	}
	r.awaitRun(runDone, "", unitConfirmed)
	if n := said("settings run: stored again"); n != 1 {
		t.Errorf("%d lines of the recovery", n)
	}
}

// Registration and abort wait for no reader of the store's file.
func TestConfigRunBesideAReader(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored(), settled(nil), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }))
	tx, err := storekit.Raw(t, r.st).Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRow(`SELECT count(*) FROM users`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	// A checkpoint would wait the store's busy timeout, 5 s, out.
	began := time.Now()
	r.startRun(changes([3]string{"2", "0a0204", `{"eco_temp":17}`}))
	if code, text := callAPI(t, r.ts, "DELETE", runPath, "", ""); code != 200 {
		t.Fatalf("abort: %d %s", code, text)
	}
	// Built by hand, not through testkit.Scale: the bound is the busy timeout of the store, which no scale stretches.
	if d := time.Since(began); d >= 5*time.Second {
		t.Errorf("the run and its abort took %s", d)
	}
}

// killedRun starts a run of body and ends the server as a kill at point
// would; change is then made in the store.
func killedRun(t *testing.T, point, body, change string, opts ...startOpt) (*rig, *store.Store) {
	t.Helper()
	k, crash := killAt(t, point)
	r := startServer(t, append([]startOpt{rooms(), stored(), settled(crash)}, opts...)...)
	k.st = r.st
	r.startRun(body)
	st := k.kill(r)
	if change != "" {
		if _, err := storekit.Raw(t, st).Exec(change); err != nil {
			t.Fatal(err)
		}
	}
	return r, st
}

// halfTaken lets the Cube take one radiogram while cut is set, and no
// further one.
func halfTaken(cut *atomic.Bool) startOpt {
	var seen atomic.Int32
	cut.Store(true)
	return withFake(func(fc *fakecube.Server) {
		fc.DiscardIf = func(m cube.Message) bool { return m.Type == 's' && cut.Load() && seen.Add(1) > 1 }
	})
}

// A power cut lost the "sending" commit: the rows say waiting and the
// device has half the day, which is sent again whole.
func TestConfigRunHalfADayNotNoted(t *testing.T) {
	t.Parallel()
	var cut atomic.Bool
	day := changes([3]string{"2", "0a0204", `{"program":{"monday":` + longDay(18, 9) + `}}`})
	r, st := killedRun(t, "replied", day, `UPDATE config_run_values SET state = 'waiting', partial = 0, attempts = 0, was = 'null'`, halfTaken(&cut))
	cut.Store(false)
	after := startedAgain(t, r, st, settled(nil))
	after.awaitRun(runDone, "", unitConfirmed)
}

// holdSettled holds a resumed run at the end of its wait until release.
func holdSettled(t *testing.T) (startOpt, func()) {
	gate := make(chan struct{})
	release := sync.OnceFunc(func() { close(gate) })
	t.Cleanup(release)
	return settled(func(o *runTimes) {
		o.crash = func(at string) {
			if at == "settled" {
				<-gate
			}
		}
	}), release
}

// A newer day set while the resumed run settles is not overwritten by the
// rest of its half day.
func TestConfigRunNewerDayWhileSettling(t *testing.T) {
	t.Parallel()
	var cut atomic.Bool
	day := changes([3]string{"2", "0a0204", `{"program":{"monday":` + longDay(18, 9) + `}}`})
	r, st := killedRun(t, "replied", day, "", halfTaken(&cut))
	cut.Store(false)
	held, settle := holdSettled(t)
	after := startedAgain(t, r, st, held)
	after.awaitRun(runWaiting, whyRestart)
	release := r.fc.HoldApply()
	defer release()
	if code, text := after.besideTheLock("PUT", "/devices/0a0204/program", `{"monday":`+longDay(10, 3)+`}`); code != 200 {
		t.Fatalf("the user's write: %d %s", code, text)
	}
	from := r.lines.Mark()
	settle()
	after.awaitRun(runDone, "", unitSkipped)
	after.lines.HasNot(t, from, "the run's day over the newer one", cubewatch.Type('s', 'z'))
}

// A greeting between the storing of a run and its start takes it not up
// as a resumed one.
func TestConfigRunGreetingBeforeStart(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored(), settled(nil))
	now := time.Now()
	run := &configRun{id: restoreID(), kind: runKindSend, started: now, state: runRunning, lastSend: now}
	if err := r.s.storeRun(context.Background(), r.rt, run); err != nil {
		t.Fatal(err)
	}
	if _, err := r.s.loadRun(r.rt); err != nil { // the pump's, at a greeting
		t.Fatal(err)
	}
	if err := r.rt.runs.start(run, func(context.Context, context.Context, int) {}); err != nil || r.rt.runs.current() != run {
		t.Errorf("start: %v, resumed %v", err, r.rt.runs.current().resumed)
	}
}

// A resumed run waits for no member that is silent all along.
func TestConfigRunResumedBesideASilentMember(t *testing.T) {
	t.Parallel()
	day := changes([3]string{"2", "", `{"program":{"monday":` + longDay(18, 3) + `}}`})
	silent := withFake(func(fc *fakecube.Server) {
		no := false
		if err := fc.SetState(0x0a0207, fakecube.State{Reported: &no}); err != nil {
			t.Error(err)
		}
	})
	r, st := killedRun(t, "kept", day, "", changeGreeting(contactInRoom2), silent)
	startedAgain(t, r, st, settled(nil)).awaitRun(runDone, "", unitConfirmed)
}

// The wait for the settle time is no idle time.
func TestConfigRunSettlingIsNotIdle(t *testing.T) {
	t.Parallel()
	idle := testkit.Scale(2 * time.Second)
	r, st := killedRun(t, "kept", changes([3]string{"2", "0a0204", `{"eco_temp":17}`}), "")
	after := startedAgain(t, r, st, settled(func(o *runTimes) { o.idle, o.settle = idle, idle+500*time.Millisecond }))
	testkit.Eventually(t, "the run over", func() bool { return !slices.Contains([]string{runRunning, runWaiting}, after.ran().State) })
	if v := after.ran(); v.State != runDone {
		t.Errorf("run %s %s", v.State, v.Why)
	}
}

// A clock behind at the start, as of a box without a clock of its own,
// does not end a run where it is set by the end of the settle time.
func TestConfigRunClockSetWhileSettling(t *testing.T) {
	t.Parallel()
	r, st := killedRun(t, "kept", changes([3]string{"2", "0a0204", `{"eco_temp":17}`}),
		`UPDATE config_runs SET alive = strftime('%Y-%m-%dT%H:%M:%fZ', 'now', '+1 hour')`)
	held, settle := holdSettled(t)
	after := startedAgain(t, r, st, held)
	after.awaitRun(runWaiting, whyRestart, unitWaiting)
	r.fc.SetClock(func() time.Time { return time.Now().Add(2 * time.Hour) })
	regreeted(t, r.fc, after.rt)
	settle()
	after.awaitRun(runDone, "", unitConfirmed)
}

// A Cube configured by its address alone takes its run up once its serial
// is known.
func TestConfigRunByAddress(t *testing.T) {
	t.Parallel()
	r, st := killedRun(t, "sending", changes([3]string{"2", "0a0204", `{"eco_temp":17}`}), "")
	after := startServer(t, withCubes(CubeConfig{Addr: r.addr}), settled(nil), editOptions(func(o *Options) { o.Store = st }))
	var v ran
	testkit.Eventually(t, "the run done", func() bool {
		getJSON(t, after.ts, "", runPath, &v)
		return v.State == runDone
	})
	if len(v.Rooms) != 1 || v.Rooms[0].State != unitConfirmed {
		t.Errorf("rooms %+v", v.Rooms)
	}
}

// A run a call through an integration started for one of its users ends
// where that user, its link, the installation or the integration's
// approval is gone, or the level does not allow it.
func TestConfigRunIntegrationUserGone(t *testing.T) {
	t.Parallel()
	r := startServer(t, storedRooms(), quiet(), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }), settled(nil))
	ctx := t.Context()
	i, key := registerHA(t, r.st, []string{"read", "setpoint", "lock", "configure"})
	userToken(t, r.st, "boss", store.RoleOwner) // a server with users
	me := func() {
		t.Helper()
		if resp, text := callWith(t, r.ts, "GET", "/api/v1/me", key, "", as(haAnna, LevelAdmin)); resp.StatusCode != 200 {
			t.Fatalf("me: %d %s", resp.StatusCode, text)
		}
	}
	me()
	own := i.UUID + ":" + haAnna
	role := func(name, to string, disabled bool) {
		t.Helper()
		if _, err := r.st.UpdateUser(ctx, name, func(u *store.User) error { u.Role, u.Disabled = to, disabled; return nil }, 0); err != nil {
			t.Fatal(err)
		}
	}
	role(own, store.RoleManager, false)
	// The run a call starts keeps who the call was for.
	body := changes([3]string{"2", "0a0204", `{"eco_temp":17}`})
	resp, text := callWith(t, r.ts, "POST", confirmBase+"/config/plan", key, body, as(haAnna, LevelAdmin))
	var plan configPlanView
	testkit.DecodeInto(t, text, &plan)
	if resp.StatusCode != 200 {
		t.Fatalf("plan: %d %s", resp.StatusCode, text)
	}
	if resp, text := callWith(t, r.ts, "POST", runPath+"?plan="+plan.Plan, key, body, as(haAnna, LevelAdmin)); resp.StatusCode != 202 {
		t.Fatalf("run: %d %s", resp.StatusCode, text)
	}
	kept := r.keptRun()
	if kept.IdentityID == 0 || kept.TokenID == 0 || kept.Level != LevelAdmin || kept.Instance != haInstance {
		t.Fatalf("kept %+v", kept)
	}
	gone := func(change func(*configRun)) bool {
		t.Helper()
		run := &configRun{userID: kept.UserID, tokenID: kept.TokenID, identityID: kept.IdentityID, level: kept.Level, instance: kept.Instance}
		if change != nil {
			change(run)
		}
		g, err := r.s.starterGone(ctx, run)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	if gone(nil) {
		t.Fatal("gone as it was started")
	}
	if !gone(func(run *configRun) { run.level = LevelView }) {
		t.Error("a level that only reads passes")
	}
	if !gone(func(run *configRun) { run.instance = "fedcba9876543210fedcba9876543210" }) {
		t.Error("another installation passes")
	}
	role(own, store.RoleManager, true)
	if !gone(nil) {
		t.Error("a disabled user of the integration passes")
	}
	role(own, store.RoleManager, false)
	anna, err := r.st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleOwner}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.LinkIntegrationUser(ctx, i.ID, haAnna, anna.ID, 0); err != nil {
		t.Fatal(err)
	}
	if !gone(nil) {
		t.Error("a link changed since passes")
	}
	if gone(func(run *configRun) { run.userID = anna.ID }) {
		t.Error("the linked user's own run does not pass")
	}
	// The integration's user limited to apartments limits the call, whoever
	// it is linked to (AP Apartments, D4-A), and with it the run, which goes
	// on in the apartment's rooms alone (HouseSettings, Block 10a).
	if _, err := r.st.AddApartment(ctx, store.Apartment{Key: "casa"}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.AddStay(ctx, "casa", own, "", "", 0); err != nil {
		t.Fatal(err)
	}
	limited := &configRun{userID: anna.ID, tokenID: kept.TokenID, identityID: kept.IdentityID, level: kept.Level, instance: kept.Instance}
	if got, limits, err := r.s.starterNow(ctx, limited); err != nil || got || len(limits) == 0 {
		t.Errorf("a user limited to apartments: gone %v, %d limits, %v", got, len(limits), err)
	}
	if _, err := r.st.SetIntegration(ctx, i.UUID, func(i *store.Integration) error { i.State = store.IntegrationDisabled; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	if !gone(func(run *configRun) { run.userID = anna.ID }) {
		t.Error("a disabled integration passes")
	}
}

// A single value set since is kept, also where the device showed before
// the send what the plan did not know.
func TestConfigRunValueAfterRestartNotOverwritten(t *testing.T) {
	t.Parallel()
	r, st := killedRun(t, "sending", changes([3]string{"2", "0a0204", `{"eco_temp":17}`}), `UPDATE config_run_values SET old = '15.5'`)
	r.fc.SetDuty(69)
	after := startedAgain(t, r, st, settled(nil))
	after.awaitRun(runWaiting, whyBudget, unitWaiting)
	if code, text := after.besideTheLock("PUT", "/devices/0a0204/config", `{"eco_temp":19}`); code != 200 {
		t.Fatalf("the user's write: %d %s", code, text)
	}
	testkit.Eventually(t, "the user's value shown", func() bool {
		_, on := after.rt.valueOnWay(0x0a0204, cfgEco)
		return !on && after.rt.shownByDevice(0x0a0204, cfgEco, 19.0)
	})
	from := r.lines.Mark()
	r.fc.SetDuty(0)
	r.fc.Drop()
	after.awaitRun(runDone, "", unitSkipped)
	after.lines.HasNot(t, from, "the run's value over the user's", cubewatch.Type('s', 'z'))
}

// The day the plan read may still be on its way where the run's day is cut
// between its radiograms: the run sends it again all the same.
func TestConfigRunCutBesideThePlansDayOnItsWay(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), quick(nil), cutAt(4, false)) // two lines of the user's, then the run's second
	release := r.fc.HoldApply()
	defer release()
	if code, text := callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0204/program", "", `{"monday":`+longDay(18, 9)+`}`); code != 200 {
		t.Fatalf("the user's write: %d %s", code, text)
	}
	r.startRun(changes([3]string{"2", "0a0204", `{"program":{"monday":` + longDay(21, 9) + `}}`}))
	testkit.Eventually(t, "the cut day judged", func() bool {
		rooms := r.ran().Rooms
		return len(rooms) == 1 && (rooms[0].State == unitSent || rooms[0].State == unitSkipped)
	})
	if room := r.ran().Rooms[0]; room.State != unitSent {
		t.Errorf("nobody changed the day, and the run left it half: %s %s", room.State, room.Why)
	}
}

// Away for days, which only the clocks set during the wait show.
func TestConfigRunAwaySeenAfterTheWait(t *testing.T) {
	t.Parallel()
	r, st := killedRun(t, "kept", changes([3]string{"2", "0a0204", `{"eco_temp":17}`}),
		`UPDATE config_runs SET alive = strftime('%Y-%m-%dT%H:%M:%fZ', 'now', '+1 hour')`)
	held, settle := holdSettled(t)
	after := startedAgain(t, r, st, held)
	after.awaitRun(runWaiting, whyRestart, unitWaiting)
	r.fc.SetClock(func() time.Time { return time.Now().Add(72 * time.Hour) })
	regreeted(t, r.fc, after.rt)
	from := r.lines.Mark()
	settle()
	testkit.Eventually(t, "the run over", func() bool { return after.ran().State != runWaiting })
	if v := after.ran(); v.State != runInterrupted || v.Why != whyAway {
		t.Errorf("run %s %s", v.State, v.Why)
	}
	after.lines.HasNot(t, from, "a radio command days later", cubewatch.Type('s', 'z'))
}

// A stored run that could not be read is neither "none" nor not there.
func TestConfigRunNotReadable(t *testing.T) {
	t.Parallel()
	r, st := killedRun(t, "sending", changes([3]string{"2", "0a0204", `{"eco_temp":17}`}), `ALTER TABLE config_run_values RENAME TO gone_values`)
	after := startedAgain(t, r, st, settled(nil))
	for _, method := range []string{"GET", "DELETE"} {
		if code, text := callAPI(t, after.ts, method, runPath, "", ""); code < 500 {
			t.Errorf("%s: %d %s", method, code, text)
		}
	}
	if _, err := storekit.Raw(t, st).Exec(`ALTER TABLE gone_values RENAME TO config_run_values`); err != nil {
		t.Fatal(err)
	}
	after.awaitRun(runDone, "", unitConfirmed)
}

// A day whose two radiograms the Cube took, and of which the device shows
// the first alone, is on its way: it is not said to be changed.
func TestConfigRunHalfADayShown(t *testing.T) {
	t.Parallel()
	for name, late := range map[string]time.Duration{"the second later": 1500 * time.Millisecond, "the second never": time.Hour} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var armed atomic.Bool
			r := startServer(t, confirming(3*time.Second, 0, 2*time.Second), quick(func(o *runTimes) { o.silent = time.Second }), withFake(func(fc *fakecube.Server) {
				var seen atomic.Int32
				fc.DiscardIf = func(m cube.Message) bool {
					if m.Type == 's' && armed.Load() && seen.Add(1) == 2 {
						fc.ApplyAfter = late
					}
					return false
				}
			}))
			if code, text := callAPI(t, r.ts, "PUT", confirmBase+"/devices/0a0204/program", "", `{"monday":`+longDay(18, 9)+`}`); code != 200 {
				t.Fatalf("the day before: %d %s", code, text)
			}
			testkit.Eventually(t, "the day before shown", func() bool {
				_, on := r.rt.valueOnWay(0x0a0204, "program.monday")
				return !on
			})
			armed.Store(true)
			r.startRun(changes([3]string{"2", "0a0204", `{"program":{"monday":` + longDay(21, 9) + `}}`}))
			want := unitConfirmed
			if late == time.Hour {
				want = unitUnconfirmed
			}
			dropped := time.Now()
			testkit.Eventually(t, "the room "+want, func() bool {
				// The C lines come with a greeting alone.
				// Built by hand, not through testkit.Eventually: this paces the reconnects within one.
				if time.Since(dropped) > time.Second {
					r.fc.Drop()
					dropped = time.Now()
				}
				rooms := r.ran().Rooms
				if len(rooms) == 1 && rooms[0].State == unitSkipped {
					t.Fatalf("nobody changed the day: skipped %s", rooms[0].Why)
				}
				return len(rooms) == 1 && rooms[0].State == want
			})
		})
	}
}

// A key's id that names a session since is not the key.
func TestConfigRunStarterKeyIsASession(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	ctx := t.Context()
	u, err := r.st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleOwner}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	for kind, gone := range map[string]bool{store.TokenAPI: false, store.TokenSession: true} {
		tok, _, err := r.st.AddToken(ctx, u.ID, kind, "k", time.Now().Add(time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		if got, err := r.s.starterGone(ctx, &configRun{userID: u.ID, tokenID: tok.ID}); err != nil || got != gone {
			t.Errorf("%s: gone %v %v", kind, got, err)
		}
	}
}

// A restore of the integrations goes on without a restart: the run ends,
// stored and in memory, and sends nothing more.
func TestConfigRunAndAnIntegrationsRestore(t *testing.T) {
	t.Parallel()
	o := storeOptions(t, t.TempDir(), "secret")
	k, err := serverbackup.GenerateKey(serverbackup.KindX25519)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := o.Store.AddServerBackupKey(t.Context(), store.ServerBackupKey{Label: "laptop", Recipient: k.Recipient.Line, Fingerprint: k.Recipient.Fingerprint, Kind: string(k.Recipient.Kind)}, "", 0); err != nil {
		t.Fatal(err)
	}
	at := time.Now()
	r := startServer(t, rooms(), withOptions(o), runTimesFor(nil), withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }))
	code, text := callAPI(t, r.ts, "POST", "/api/v1/server-backups", "secret", "")
	var made struct {
		Backup struct {
			UUID string `json:"uuid"`
		} `json:"backup"`
	}
	if code != 201 {
		t.Fatalf("a backup: %d %s", code, text)
	}
	testkit.DecodeInto(t, text, &made)
	body := changes([3]string{"2", "0a0204", `{"eco_temp":17}`})
	code, text = callAPI(t, r.ts, "POST", confirmBase+"/config/plan", "secret", body)
	var plan configPlanView
	if code != 200 {
		t.Fatalf("plan: %d %s", code, text)
	}
	testkit.DecodeInto(t, text, &plan)
	if code, text = callAPI(t, r.ts, "POST", runPath+"?plan="+plan.Plan, "secret", body); code != 202 {
		t.Fatalf("run: %d %s", code, text)
	}
	restore, _ := json.Marshal(map[string]any{"key_file": string(k.File(at)), "scopes": []string{"integrations"}})
	from := r.lines.Mark()
	code, text = callAPI(t, r.ts, "POST", "/api/v1/server-backups/"+made.Backup.UUID+"/restore", "secret", string(restore))
	if code != 200 || !strings.Contains(text, `"started": false`) {
		t.Fatalf("restore: %d %s", code, text)
	}
	var v ran
	testkit.Eventually(t, "the run over", func() bool {
		getJSON(t, r.ts, "secret", runPath, &v)
		return v.State != runWaiting && v.State != runRunning
	})
	if v.State != runInterrupted || v.Why != whyStarter {
		t.Errorf("run %s %s", v.State, v.Why)
	}
	testkit.Eventually(t, "the end stored", func() bool { return !r.rt.runs.current().unstored() })
	if kept := r.keptRun(); kept.State != runInterrupted || kept.Why != whyStarter {
		t.Errorf("stored %s %s", kept.State, kept.Why)
	}
	r.duty(0)
	r.lines.HasNot(t, from, "a radio command of the ended run", cubewatch.Type('s', 'z'))
}
