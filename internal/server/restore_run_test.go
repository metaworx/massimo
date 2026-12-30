// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// fakeRestore makes a restore without steps the Cube's, running: what the
// rest of the server does while one goes.
func fakeRestore(rt *runtime, id string) *configRun {
	run := &configRun{id: id, kind: runKindRestore, state: runRunning, restore: &restoreData{}, cancel: func() {}}
	rt.runs.mu.Lock()
	defer rt.runs.mu.Unlock()
	rt.runs.run = run
	return run
}

// restoreRig is a server over the rooms fixture, its run's waits cut short.
func restoreRig(t *testing.T, times func(*runTimes), opts ...startOpt) *rig {
	t.Helper()
	return startServer(t, append([]startOpt{rooms(), runTimesFor(func(o *runTimes) {
		o.reread, o.slots, o.pause = 20*time.Millisecond, 20*time.Millisecond, 20*time.Millisecond
		if times != nil {
			times(o)
		}
	})}, opts...)...)
}

// held holds a run at its start, before its first step, until release.
func held(t *testing.T) (times func(*runTimes), release func()) {
	gate := &testkit.Gate{}
	release = gate.Hold()
	t.Cleanup(release)
	return func(o *runTimes) {
		o.crash = func(at string) {
			if at == "kept" {
				gate.Pass()
			}
		}
	}, release
}

// swapped is f with 0a0202 in the room of 0a0204 and the other way round.
func swapped(f *backup.File) *backup.File {
	return movedTo(movedTo(f, 0x0a0202, 2), 0x0a0204, 1)
}

func movedTo(f *backup.File, rf cube.RFAddress, room uint8) *backup.File {
	for i := range f.Devices {
		if f.Devices[i].RFAddress == rf {
			f.Devices[i].RoomID = room
		}
	}
	return f
}

func withEcoOf(f *backup.File, rf cube.RFAddress, eco float64) *backup.File {
	for i := range f.Devices {
		if f.Devices[i].RFAddress == rf {
			f.Devices[i].Thermostat.EcoTemp = eco
		}
	}
	return f
}

// restoreStarts plans and starts the restore of f.
func restoreStarts(t *testing.T, r *rig, query string, f *backup.File) string {
	t.Helper()
	q := "?skip=clock"
	if query != "" {
		q += "&" + query
	}
	p := plan(t, r.ts, q, f)
	code, out := postBackup(t, r.ts, restoreBase+q+"&plan="+p["plan"].(string), "application/json", marshal(t, f))
	if code != 202 {
		t.Fatalf("restore: %d %v", code, out)
	}
	return out["id"].(string)
}

// restoreShows waits until the restore's answer fits.
func restoreShows(t *testing.T, r *rig, what string, fits func(map[string]any) bool) map[string]any {
	t.Helper()
	var st map[string]any
	if !testkit.Within(testkit.Scale(15*time.Second), func() bool {
		_, st = do(t, r.ts, "GET", restoreBase, "")
		return fits(st)
	}) {
		t.Fatalf("%s: %v", what, st)
	}
	return st
}

func restoreOver(t *testing.T, r *rig, state string) map[string]any {
	t.Helper()
	st := restoreShows(t, r, "the restore's end", func(st map[string]any) bool { return st["state"] != "running" })
	if st["state"] != state {
		t.Fatalf("the restore ended %v: %v", state, st)
	}
	return st
}

// stepStates are the steps' states, with why where there is one.
func stepStates(st map[string]any) []string {
	var out []string
	for _, x := range st["steps"].([]any) {
		s := x.(map[string]any)
		text := s["state"].(string)
		if w, ok := s["why"].(string); ok {
			text += "/" + w
		}
		out = append(out, text)
	}
	return out
}

func roomOf(r *rig, rf cube.RFAddress) (config, listed uint8) {
	snap := r.rt.client.Snapshot()
	if c := snap.Config(rf); c != nil {
		config = c.RoomID
	}
	return config, listedRoomOf(snap, rf)
}

func wantRooms(t *testing.T, r *rig, want map[cube.RFAddress]uint8) {
	t.Helper()
	for rf, room := range want {
		testkit.Eventually(t, rf.String()+" in its room", func() bool {
			c, l := roomOf(r, rf)
			return c == room && l == room
		})
	}
}

// radioSent are the radio commands among the lines since from, each as the
// line's text.
func radioSent(r *rig, from testkit.Cursor) []string {
	return cubewatch.Strings(r.lines.Since(from, cubewatch.Type('s')))
}

func wantOnce(t *testing.T, lines []string) {
	t.Helper()
	seen := map[string]bool{}
	for _, l := range lines {
		if seen[l] {
			t.Errorf("sent twice: %s", l)
		}
		seen[l] = true
	}
}

// Two devices that swap rooms: the names first, each move as one step,
// and at the end nothing is left to restore.
func TestRestoreSwapsTwoRooms(t *testing.T) {
	t.Parallel()
	r := restoreRig(t, nil)
	f := swapped(backupOf(t, r.ts))
	p := plan(t, r.ts, "?skip=clock", f)
	if n := len(p["steps"].([]any)); n != 2 || p["ceiling_pct"] != 70.0 {
		t.Fatalf("plan %v", p)
	}
	from := r.lines.Mark()
	restoreStarts(t, r, "", f)
	st := restoreOver(t, r, restoreDone)
	wantRooms(t, r, map[cube.RFAddress]uint8{0x0a0202: 2, 0x0a0204: 1})
	wantOnce(t, radioSent(r, from))
	if st["sent"] != 2.0 {
		t.Errorf("steps %v", stepStates(st))
	}
	if p := plan(t, r.ts, "?skip=clock", f); len(p["steps"].([]any)) != 0 {
		t.Errorf("left to restore: %v", p["steps"])
	}
}

// A restore above the ceiling waits, says so, and goes on once the budget
// lets it.
func TestRestoreWaitsForTheBudget(t *testing.T) {
	t.Parallel()
	r := restoreRig(t, nil, withFake(func(fc *fakecube.Server) { fc.SetDuty(69) }))
	f := withEcoOf(backupOf(t, r.ts), 0x0a0202, 17)
	if p := plan(t, r.ts, "?skip=clock", f); p["waits"] != true {
		t.Fatalf("plan %v", p)
	}
	from := r.lines.Mark()
	restoreStarts(t, r, "", f)
	st := restoreShows(t, r, "the wait", func(st map[string]any) bool { return st["waiting"] == "budget" })
	if st["state"] != restoreRunning || st["ceiling_pct"] != 70.0 || len(radioSent(r, from)) != 0 {
		t.Fatalf("while it waits: %v, sent %v", st, radioSent(r, from))
	}
	r.fc.SetDuty(0)
	restoreOver(t, r, restoreDone)
	if got := radioSent(r, from); len(got) != 1 {
		t.Errorf("sent %v", got)
	}
}

// A move that alone is above the ceiling starts once the figure is at most
// 5 %.
func TestRestoreStepCeiling(t *testing.T) {
	t.Parallel()
	for cost, want := range map[float64]float64{20: 70, 70: 70, 90: 95} {
		if got := stepCeiling(cost); got != want {
			t.Errorf("cost %v: ceiling %v, want %v", cost, got, want)
		}
	}
}

// An abort between a move's leave and its join does not part the move.
func TestRestoreAbortDoesNotPartAMove(t *testing.T) {
	t.Parallel()
	var r *rig
	var once sync.Once
	r = restoreRig(t, func(o *runTimes) {
		o.crash = func(at string) {
			if at == "left" {
				once.Do(func() { r.rt.runs.current().abort() })
			}
		}
	})
	f := swapped(backupOf(t, r.ts))
	restoreStarts(t, r, "", f)
	st := restoreOver(t, r, restoreFailed)
	if st["code"] != "restore_aborted" || !slices.Equal(stepStates(st), []string{"confirmed", "unsent"}) {
		t.Fatalf("%v %v", st["code"], stepStates(st))
	}
	first := cube.RFAddress(0x0a0202)
	if st["steps"].([]any)[0].(map[string]any)["device"] != first.String() {
		first = 0x0a0204
	}
	want := map[cube.RFAddress]uint8{0x0a0202: 1, 0x0a0204: 2}
	want[first] = 3 - want[first]
	wantRooms(t, r, want)
}

// A move cut off between its halves by a server's end is sent again, both
// halves, and the restore runs to its end.
func TestRestoreKilledBetweenTheHalves(t *testing.T) {
	t.Parallel()
	k, crash := killAt(t, "left")
	r := startServer(t, rooms(), stored(), settled(crash))
	k.st = r.st
	f := movedTo(backupOf(t, r.ts), 0x0a0202, 2)
	restoreStarts(t, r, "", f)
	st := k.kill(r)
	from := r.lines.Mark()
	after := startedAgain(t, r, st, settled(func(o *runTimes) { o.answer = 50 * time.Millisecond }))
	restoreOver(t, after, restoreDone)
	wantRooms(t, after, map[cube.RFAddress]uint8{0x0a0202: 2})
	if got := radioSent(after, from); len(got) == 0 {
		t.Error("nothing sent again after the restart")
	}
}

// A step the Cube accepted before a server's end is not sent again where
// the device shows it, and the steps after it are sent once.
func TestRestoreResumesWithoutSendingTwice(t *testing.T) {
	t.Parallel()
	for _, point := range []string{"kept", "replied", "saved"} {
		t.Run(point, func(t *testing.T) {
			t.Parallel()
			k, crash := killAt(t, point)
			r := startServer(t, rooms(), stored(), settled(crash))
			k.st = r.st
			f := withEcoOf(withEcoOf(backupOf(t, r.ts), 0x0a0202, 17), 0x0a0204, 17)
			from := r.lines.Mark()
			restoreStarts(t, r, "", f)
			st := k.kill(r)
			after := startedAgain(t, r, st, settled(func(o *runTimes) { o.answer = 50 * time.Millisecond }))
			restoreOver(t, after, restoreDone)
			got := append(radioSent(r, from), radioSent(after, from)...)
			slices.Sort(got)
			if got = slices.Compact(got); len(got) != 2 {
				t.Errorf("sent %v", got)
			}
			if n := len(radioSent(after, from)); n > 2 {
				t.Errorf("%d radio commands, want each step once", n)
			}
			if p := plan(t, after.ts, "?skip=clock", f); len(p["steps"].([]any)) != 0 {
				t.Errorf("left to restore: %v", p["steps"])
			}
		})
	}
}

// A move the Cube discards fails: that device's settings are skipped, the
// other steps go on, and a retry sends what is not done.
func TestRestoreFailedMoveAndRetry(t *testing.T) {
	t.Parallel()
	var refusing atomic.Bool
	refusing.Store(true)
	r := restoreRig(t, nil, withFake(func(fc *fakecube.Server) { fc.DiscardIf = func(cube.Message) bool { return refusing.Load() } }), stored())
	f := withEcoOf(withEcoOf(movedTo(backupOf(t, r.ts), 0x0a0202, 2), 0x0a0202, 17), 0x0a0204, 17)
	id := restoreStarts(t, r, "", f)
	st := restoreOver(t, r, restoreFailed)
	if got := stepStates(st); !slices.Equal(got, []string{"failed", "skipped/move_failed", "failed"}) || st["code"] != "restore_move_failed" || st["before_backup_id"] == nil {
		t.Fatalf("%v %v", got, st)
	}
	refusing.Store(false)
	if code, out := do(t, r.ts, "POST", restoreBase+"?retry=nothing", ""); code != 404 || !refusalHas(t, out, "restore_none", "null") {
		t.Fatalf("retry of another: %d %v", code, out)
	}
	if code, out := do(t, r.ts, "POST", restoreBase+"?retry="+id, ""); code != 202 || out["id"] != id {
		t.Fatalf("retry: %d %v", code, out)
	}
	restoreOver(t, r, restoreDone)
	wantRooms(t, r, map[cube.RFAddress]uint8{0x0a0202: 2})
}

// While the names and moves of a restore are to be sent the Cube's
// structure is locked, setpoints stay free, and after them it is free.
func TestRestoreLocksTheStructure(t *testing.T) {
	t.Parallel()
	times, release := held(t)
	r := restoreRig(t, times)
	f := movedTo(backupOf(t, r.ts), 0x0a0202, 2)
	restoreStarts(t, r, "", f)
	const base = "/api/v1/cubes/KEQ0000100"
	for _, c := range [][3]string{
		{"PUT", "/rooms/1", `{"name":"Other"}`}, {"PUT", "/devices/0a0203", `{"name":"Other"}`},
		{"DELETE", "/devices/0a0203", ""}, {"DELETE", "/rooms/3", ""}, {"POST", "/pairing", `{}`},
	} {
		if code, out := do(t, r.ts, c[0], base+c[1], c[2]); code != 409 || out["code"] != "config_locked" {
			t.Errorf("%s %s: %d %v", c[0], c[1], code, out)
		}
	}
	if code, out := do(t, r.ts, "PUT", base+"/rooms/2/setpoint", `{"mode":"manual","temp":19}`); code != 200 {
		t.Errorf("a setpoint: %d %v", code, out)
	}
	if code, out := do(t, r.ts, "DELETE", base+"/config/run", ""); code != 409 || out["code"] != "restore_running" {
		t.Errorf("the settings run's abort: %d %v", code, out)
	}
	release()
	restoreOver(t, r, restoreDone)
	if code, out := do(t, r.ts, "PUT", base+"/rooms/1", `{"name":"Other"}`); code != 200 {
		t.Errorf("a rename after it: %d %v", code, out)
	}
}

// A rename that asked before the restore registered asks again under the
// structure lock.
func TestRestoreRegisteredBeforeARenameTakesTheLock(t *testing.T) {
	t.Parallel()
	var r *rig
	var f *backup.File
	var hash string
	var once sync.Once
	var on atomic.Bool
	gate := &testkit.Gate{}
	release := gate.Hold()
	t.Cleanup(release)
	r = restoreRig(t, func(o *runTimes) {
		o.crash = func(at string) {
			switch {
			case at == "kept":
				gate.Pass()
			case at == "unlocked" && on.Load():
				once.Do(func() {
					if code, out := postBackup(t, r.ts, restoreBase+"?skip=clock&plan="+hash, "application/json", marshal(t, f)); code != 202 {
						t.Errorf("restore: %d %v", code, out)
					}
				})
			}
		}
	})
	f = movedTo(backupOf(t, r.ts), 0x0a0202, 2)
	hash = plan(t, r.ts, "?skip=clock", f)["plan"].(string)
	on.Store(true)
	if code, out := do(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/rooms/1", `{"name":"Other"}`); code != 409 || out["code"] != "config_locked" {
		t.Errorf("the rename: %d %v", code, out)
	}
	release()
	restoreOver(t, r, restoreDone)
}

// A state somebody changed since the plan is left as it is; the rooms
// nobody touched get the backup's.
func TestRestoreKeepsALaterState(t *testing.T) {
	t.Parallel()
	times, release := held(t)
	r := restoreRig(t, times)
	f := backupOf(t, r.ts)
	manual, temp := cube.ModeManual, 22.0
	for i := range f.Devices {
		if s := f.Devices[i].State; s != nil {
			s.Mode, s.Setpoint = manual, &temp
		}
	}
	restoreStarts(t, r, "state", f)
	mode, set := "manual", 17.0
	if err := r.fc.SetState(0x0a0204, fakecube.State{Mode: &mode, Setpoint: &set}); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "the change seen", func() bool {
		if _, err := r.rt.client.Send(t.Context(), cube.CmdList); err != nil {
			return false
		}
		st, ok := r.rt.client.Snapshot().State(0x0a0204)
		return ok && st.Mode == cube.ModeManual
	})
	release()
	st := restoreOver(t, r, restoreDone)
	if got := stepStates(st); got[0] != "confirmed" && got[0] != "sent" || got[1] != "skipped/changed" {
		t.Errorf("steps %v", got)
	}
}

// A restore whose Cube is removed ends as interrupted, and an abort where
// none runs is 404.
func TestRestoreEndsAndNone(t *testing.T) {
	t.Parallel()
	times, release := held(t)
	r := restoreRig(t, times)
	if code, out := do(t, r.ts, "DELETE", restoreBase, ""); code != 404 || out["code"] != "restore_none" {
		t.Fatalf("abort of none: %d %v", code, out)
	}
	restoreStarts(t, r, "", withEcoOf(backupOf(t, r.ts), 0x0a0202, 17))
	r.rt.runs.current().end(whyStopped)
	release()
	if st := restoreOver(t, r, restoreFailed); st["code"] != "restore_interrupted" {
		t.Errorf("%v", st)
	}
	if code, out := do(t, r.ts, "DELETE", restoreBase, ""); code != 404 || out["code"] != "restore_none" {
		t.Errorf("abort of one over: %d %v", code, out)
	}
}

// A client of the LAN proxy changes no names, rooms or links while a
// restore writes them: its command is answered and not sent.
func TestRestoreLocksTheProxy(t *testing.T) {
	t.Parallel()
	times, release := held(t)
	r := restoreRig(t, times)
	restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), 0x0a0202, 2))
	if !r.s.proxyStructureLocked(r.rt) || !r.s.proxyLocked(r.rt) {
		t.Error("not locked while the names and the move are to be sent")
	}
	release()
	restoreOver(t, r, restoreDone)
	if r.s.proxyStructureLocked(r.rt) || r.s.proxyLocked(r.rt) {
		t.Error("locked after the restore")
	}
}

// The plan's verification: at 65 % a restore with two devices swapping
// rooms waits, goes on after the server's restart, sends nothing twice and
// ends with nothing left.
func TestRestoreWaitsOverARestart(t *testing.T) {
	t.Parallel()
	quicker := settled(func(o *runTimes) { o.reread = 20 * time.Millisecond })
	r := startServer(t, rooms(), stored(), quicker, withFake(func(fc *fakecube.Server) { fc.SetDuty(65) }))
	f := swapped(backupOf(t, r.ts))
	from := r.lines.Mark()
	restoreStarts(t, r, "", f)
	restoreShows(t, r, "the wait", func(st map[string]any) bool { return st["waiting"] == "budget" })
	r.stop()
	after := startedAgain(t, r, r.st, quicker)
	restoreShows(t, after, "the wait after the restart", func(st map[string]any) bool { return st["waiting"] == "budget" })
	if got := radioSent(r, from); len(got) != 0 {
		t.Fatalf("sent above the ceiling: %v", got)
	}
	from = after.lines.Mark()
	r.fc.SetDuty(0)
	restoreOver(t, after, restoreDone)
	wantOnce(t, radioSent(after, from))
	wantRooms(t, after, map[cube.RFAddress]uint8{0x0a0202: 2, 0x0a0204: 1})
	if p := plan(t, after.ts, "?skip=clock", f); len(p["steps"].([]any)) != 0 {
		t.Errorf("left to restore: %v", p["steps"])
	}
}
