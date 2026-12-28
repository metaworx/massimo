// SPDX-License-Identifier: GPL-2.0-only

package server

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

const (
	cubeBase    = "/api/v1/cubes/KEQ0000100"
	otherSerial = "KEQ0000999"
)

// anotherCube has another Cube answer at the fake Cube's address.
func anotherCube(t *testing.T, r *rig) {
	t.Helper()
	g, err := fakecube.RoomsFixture()
	if err != nil {
		t.Fatal(err)
	}
	for i, m := range g {
		if m.Type == 'H' {
			g[i].Data = strings.Replace(m.Data, "KEQ0000100", otherSerial, 1)
		}
	}
	r.fc.SetGreeting(g)
	regreeted(t, r.fc, r.rt)
	if h := r.rt.client.Snapshot().Hello(); h == nil || h.Serial != otherSerial {
		t.Fatalf("greeted by %+v", h)
	}
}

func duty(pct int) startOpt {
	return withFake(func(fc *fakecube.Server) { fc.SetDuty(pct) })
}

// waitingRestore starts a restore of a swap of two rooms that waits for
// the radio budget, on a Cube started with duty(65).
func waitingRestore(t *testing.T, r *rig) string {
	t.Helper()
	id := restoreStarts(t, r, "", swapped(backupOf(t, r.ts)))
	restoreShows(t, r, "the wait", func(st map[string]any) bool { return st["waiting"] == "budget" })
	return id
}

// radioAndLists are the lines since from that change the Cube.
func radioAndLists(r *rig, from testkit.Cursor) []string {
	return cubewatch.Strings(r.lines.Since(from, cubewatch.Type('s', 'm', 't')))
}

func retry(t *testing.T, r *rig, id string) (int, map[string]any) {
	t.Helper()
	return do(t, r.ts, "POST", restoreBase+"?retry="+id, "")
}

// Cube A's restore, aborted, is not retried on a Cube B that answers at
// its address.
func TestRestoreRetryRefusesAnotherCube(t *testing.T) {
	t.Parallel()
	r := restoreRig(t, nil, duty(65))
	id := waitingRestore(t, r)
	do(t, r.ts, "DELETE", restoreBase, "")
	restoreOver(t, r, restoreFailed)
	anotherCube(t, r)
	r.fc.SetDuty(0)
	from := r.lines.Mark()
	// The runtime is the first Cube's: its routes are asked directly.
	if code, out := retry(t, r, id); code != 400 || out["code"] != "restore_backup_other_cube" {
		t.Errorf("retry: %d %v", code, out)
	}
	if got := radioAndLists(r, from); len(got) != 0 {
		t.Errorf("sent to another cube: %v", got)
	}
}

// Nothing of a run that is going is sent to another Cube: it waits for
// its own.
func TestRunWaitsBeforeAnotherCube(t *testing.T) {
	t.Parallel()
	wantsCube := func(t *testing.T, r *rig) {
		t.Helper()
		restoreShows(t, r, "the wait for the cube", func(st map[string]any) bool { return st["waiting"] == whyCube })
	}
	t.Run("a restore in the loop", func(t *testing.T) {
		t.Parallel()
		r := restoreRig(t, nil, duty(65))
		waitingRestore(t, r)
		anotherCube(t, r)
		from := r.lines.Mark()
		r.fc.SetDuty(0)
		wantsCube(t, r)
		if got := radioAndLists(r, from); len(got) != 0 {
			t.Errorf("sent to another cube: %v", got)
		}
	})
	t.Run("a restore right before the send", func(t *testing.T) {
		t.Parallel()
		times, release := held(t)
		r := restoreRig(t, times)
		restoreStarts(t, r, "", swapped(backupOf(t, r.ts)))
		unlock, err := r.rt.lockConfig(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		from := r.lines.Mark()
		release()
		testkit.Eventually(t, "the step about to be sent", func() bool { return r.rt.runs.current().sending() })
		anotherCube(t, r)
		unlock()
		wantsCube(t, r)
		if got := radioAndLists(r, from); len(got) != 0 {
			t.Errorf("sent to another cube: %v", got)
		}
	})
	t.Run("a names write right before the send", func(t *testing.T) {
		t.Parallel()
		times, release := held(t)
		r := restoreRig(t, times)
		f := backupOf(t, r.ts)
		for i := range f.Rooms {
			f.Rooms[i].Name += " new"
		}
		restoreStarts(t, r, "", f)
		unlock, err := r.rt.lockConfig(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		from := r.lines.Mark()
		release()
		testkit.Eventually(t, "the step about to be sent", func() bool { return r.rt.runs.current().sending() })
		anotherCube(t, r)
		unlock()
		wantsCube(t, r)
		if got := radioAndLists(r, from); len(got) != 0 {
			t.Errorf("sent to another cube: %v", got)
		}
	})
	t.Run("a restore resumed", func(t *testing.T) {
		t.Parallel()
		r := restoreRig(t, nil, duty(65), stored())
		waitingRestore(t, r)
		r.stop()
		g, err := fakecube.RoomsFixture()
		if err != nil {
			t.Fatal(err)
		}
		for i, m := range g {
			if m.Type == 'H' {
				g[i].Data = strings.Replace(m.Data, "KEQ0000100", otherSerial, 1)
			}
		}
		r.fc.SetGreeting(g)
		r.fc.SetDuty(0)
		from := r.lines.Mark()
		after := startedAgain(t, r, r.st, settled(nil))
		testkit.Eventually(t, "the other cube connected", after.rt.client.Connected)
		restoreShows(t, after, "the wait", func(st map[string]any) bool { return st["waiting"] != nil })
		settledLines(t, after)
		if got := radioAndLists(r, from); len(got) != 0 {
			t.Errorf("sent to another cube: %v", got)
		}
		if st := restoreShows(t, after, "still waiting", func(map[string]any) bool { return true }); st["state"] != "running" || st["sent"] != 0.0 {
			t.Errorf("%v", st)
		}
	})
	t.Run("a settings run", func(t *testing.T) {
		t.Parallel()
		r := startServer(t, rooms(), quick(nil), duty(69))
		r.startRun(oneEco)
		r.awaitRun(runWaiting, whyBudget, unitWaiting)
		anotherCube(t, r)
		from := r.lines.Mark()
		r.fc.SetDuty(0)
		r.awaitRun(runWaiting, whyCube, unitWaiting)
		if got := radioAndLists(r, from); len(got) != 0 {
			t.Errorf("sent to another cube: %v", got)
		}
	})
}

// settledLines gives a run that would send time to do so.
func settledLines(t *testing.T, r *rig) {
	t.Helper()
	n := r.fc.Connections()
	testkit.Within(testkit.Scale(time.Second), func() bool { return len(r.lines.Since(0, cubewatch.Type('s', 'm'))) > 0 || r.fc.Connections() > n+100 })
}

// A restore of the server's users leaves a Cube's restore going, nobody's.
func TestServerRestoreLeavesACubeRestore(t *testing.T) {
	t.Parallel()
	times, release := held(t)
	r := restoreRig(t, times)
	restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), 0x0a0202, 2))
	run := r.rt.runs.current()
	run.mu.Lock()
	run.userID, run.tokenID, run.identityID, run.by, run.asked = 5, 6, 7, "anna", &askedBy{by: setByUser, userID: 5, remote: "x"}
	run.mu.Unlock()
	r.s.endRuns()
	run.mu.Lock()
	if run.userID != 0 || run.tokenID != 0 || run.identityID != 0 || run.by != "" || run.asked.(*askedBy).userID != 0 || run.asked.(*askedBy).remote != "" || run.asked.(*askedBy).by != setByUser {
		t.Errorf("starter kept: %d %d %d %q %+v", run.userID, run.tokenID, run.identityID, run.by, run.asked)
	}
	run.mu.Unlock()
	release()
	restoreOver(t, r, restoreDone)
}

// The backup taken before the restore is offered while the store has it,
// and pruning leaves it while the restore is going.
func TestRestoreBackupBefore(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	t.Run("deleted", func(t *testing.T) {
		t.Parallel()
		r := restoreRig(t, nil, duty(65), stored())
		waitingRestore(t, r)
		id := r.rt.runs.current().restore.beforeBackup
		if _, st := do(t, r.ts, "GET", restoreBase, ""); id == 0 || st["before_backup_id"] != float64(id) {
			t.Fatalf("before the restore: %d %v", id, st)
		}
		if _, err := r.st.DeleteBackup(ctx, r.rt.storeID.Load(), id); err != nil {
			t.Fatal(err)
		}
		if _, st := do(t, r.ts, "GET", restoreBase, ""); st["before_backup_id"] != nil {
			t.Errorf("a deleted backup offered: %v", st["before_backup_id"])
		}
	})
	t.Run("pruned", func(t *testing.T) {
		t.Parallel()
		r := restoreRig(t, nil, duty(65), stored())
		if err := r.st.SetSetting(ctx, store.BackupsKeepNewestKey, 0); err != nil {
			t.Fatal(err)
		}
		waitingRestore(t, r)
		id := r.rt.runs.current().restore.beforeBackup
		has := func() bool {
			_, ok, err := r.st.StoredBackup(ctx, r.rt.storeID.Load(), id)
			if err != nil {
				t.Fatal(err)
			}
			return ok
		}
		years := time.Now().AddDate(10, 0, 0)
		if _, err := r.st.PruneBackups(ctx, years); err != nil || !has() {
			t.Fatalf("pruned while the restore goes: %v", err)
		}
		do(t, r.ts, "DELETE", restoreBase, "")
		restoreOver(t, r, restoreFailed)
		testkit.Eventually(t, "pruned once the restore is over", func() bool {
			_, err := r.st.PruneBackups(ctx, years)
			return err == nil && !has()
		})
	})
}

// Where only the store holds the run, the structure is locked while its
// restore still writes names or moves, and the refusal says whose.
func TestStructureRefusalFromTheStore(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		change string
		locked bool
	}{
		"names and moves open": {``, true},
		"they are done":        {`UPDATE config_run_steps SET state = 'confirmed' WHERE kind IN ('names', 'move')`, false},
		"the run is over":      {`UPDATE config_runs SET state = 'done'`, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := restoreRig(t, nil, duty(65), stored())
			id := waitingRestore(t, r)
			u, err := r.st.AddUser(context.Background(), store.User{Name: "anna", Role: store.RoleOwner}, "", 0)
			if err != nil {
				t.Fatal(err)
			}
			db := storekit.Raw(t, r.st)
			for _, q := range []string{`UPDATE config_runs SET user_id = ` + itoa(u.ID), c.change} {
				if q == "" {
					continue
				}
				if _, err := db.Exec(q); err != nil {
					t.Fatal(err)
				}
			}
			r.rt.runs.mu.Lock()
			r.rt.runs.run = nil
			r.rt.runs.mu.Unlock()
			// As for a Cube configured by its address, before its row is found.
			r.rt.storeID.Store(0)
			err = r.s.structureRefusal(context.Background(), r.rt)
			he, _ := err.(*httpError)
			switch {
			case !c.locked && err != nil:
				t.Errorf("locked: %v", err)
			case c.locked && (he == nil || he.params["by"] != "anna" || !strings.Contains(he.msg, id+", started by anna")):
				t.Errorf("%v", err)
			}
		})
	}
}

// A restore over is nothing the settings run's Retry and Undo name; one
// going is a restore.
func TestRunHeldAndARestore(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms())
	run := fakeRestore(r.rt, "abc")
	req := httptest.NewRequest("POST", cubeBase+"/config/run", nil)
	for state, code := range map[string]string{runRunning: "restore_running", runDone: "config_run_unknown"} {
		run.set(state, "")
		_, err := r.s.runHeld(req, r.rt, "abc")
		if he, ok := err.(*httpError); !ok || he.code.name != code {
			t.Errorf("%s: %v", state, err)
		}
	}
}

// Where a stored restore does not start, memory holds it as the store
// does.
func TestRestoreThatDoesNotStart(t *testing.T) {
	t.Parallel()
	r := restoreRig(t, nil, stored())
	f := movedTo(backupOf(t, r.ts), 0x0a0202, 2)
	p := plan(t, r.ts, "?skip=clock", f)
	r.rt.runs.mu.Lock()
	r.rt.runs.closed = true
	r.rt.runs.mu.Unlock()
	code, out := postBackup(t, r.ts, restoreBase+"?skip=clock&plan="+p["plan"].(string), "application/json", marshal(t, f))
	if code != 503 {
		t.Fatalf("restore: %d %v", code, out)
	}
	if code, st := do(t, r.ts, "GET", restoreBase, ""); code != 200 || st["state"] != restoreFailed || st["code"] != "restore_interrupted" {
		t.Errorf("%d %v", code, st)
	}
}

// A restore goes on when who started it is deleted, disabled or loses
// `restore`.
func TestRestoreGoesOnWithoutItsStarter(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(u *store.User) error{
		"disabled":      func(u *store.User) error { u.Disabled = true; return nil },
		"loses restore": func(u *store.User) error { u.Role = store.RoleViewer; return nil },
		"deleted":       nil,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			r := restoreRig(t, nil, duty(65), stored())
			waitingRestore(t, r)
			for _, n := range []string{"boss", "anna"} {
				if _, err := r.st.AddUser(ctx, store.User{Name: n, Role: store.RoleOwner}, "", 0); err != nil {
					t.Fatal(err)
				}
			}
			u, ok, err := r.st.User(ctx, "anna")
			if err != nil || !ok {
				t.Fatal(err)
			}
			run := r.rt.runs.current()
			run.mu.Lock()
			run.userID = u.ID
			run.mu.Unlock()
			if change == nil {
				_, err = storekit.Raw(t, r.st).Exec(`DELETE FROM users WHERE name = 'anna'`)
			} else {
				_, err = r.st.UpdateUser(ctx, "anna", change, 0)
			}
			if err != nil {
				t.Fatal(err)
			}
			r.fc.SetDuty(0)
			// With users the API wants a key: the run itself is asked.
			testkit.Eventually(t, "the restore over", func() bool { return !run.live() })
			if state, why, _ := run.restoreOutcome(); state != restoreDone {
				t.Errorf("ended %s: %+v", state, why)
			}
		})
	}
}

// Every change of names, rooms and links is refused while a restore writes
// names or moves, also where the restore registers after the first look.
func TestRestoreLocksEveryStructureChange(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		opts         []startOpt
		method, path string
		body         string
	}{
		"device name": {[]startOpt{rooms()}, "PUT", "/devices/0a0203", `{"name":"Other"}`},
		"removal":     {[]startOpt{rooms()}, "DELETE", "/devices/0a0203", ""},
		"room delete": {[]startOpt{rooms()}, "DELETE", "/rooms/3", ""},
		"pairing":     {[]startOpt{rooms()}, "POST", "/pairing", `{}`},
		"master": {[]startOpt{repairing(), withFake(func(fc *fakecube.Server) { withRoomMaster(t, fc.Greeting, 1, 0x0a010d) })},
			"POST", "/rooms/1/repair/master", ""},
		"relink": {[]startOpt{repairing()}, "POST", "/rooms/1/repair/relink", ""},
		"unlink and relink": {[]startOpt{repairing(), withFake(func(fc *fakecube.Server) { withContactInRoom1(t, fc.Greeting) })},
			"POST", "/rooms/1/repair/unlink-relink", ""},
		"place": {[]startOpt{repairing(), withFake(func(fc *fakecube.Server) {
			listIn(t, fc.Greeting, copyContact, cube.DeviceShutterContact, "IEQ0000003", 1)
		})}, "POST", "/devices/0d0e0f/repair/place", ""},
		"list": {[]startOpt{repairing(), withFake(func(fc *fakecube.Server) { withConfigRoom(t, fc.Greeting, copyWall, 6) })},
			"POST", "/devices/0c0d0e/repair/list", ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var r *rig
			armed := make(chan struct{}, 1)
			r = startServer(t, append(c.opts, runTimesFor(func(o *runTimes) {
				o.crash = func(at string) {
					if at != "unlocked" {
						return
					}
					select {
					case <-armed:
						run := fakeRestore(r.rt, "abc")
						run.units = []runUnit{&stepUnit{run: run, kind: backup.StepNames, state: unitWaiting}}
						run.by = "anna"
					default:
					}
				}
			}))...)
			path := cubeBase + c.path
			if strings.Contains(c.path, "/repair/") {
				_, p, body := previewOf(t, r.ts, path)
				if p.Plan == "" {
					t.Fatalf("preview: %s", body)
				}
				path += "?plan=" + p.Plan
			}
			from := r.lines.Mark()
			armed <- struct{}{}
			code, out := do(t, r.ts, c.method, path, c.body)
			if params, _ := out["params"].(map[string]any); code != 409 || out["code"] != "config_locked" || params["by"] != "anna" {
				t.Errorf("%d %v", code, out)
			}
			if got := radioAndLists(r, from); len(got) != 0 {
				t.Errorf("sent %v", got)
			}
		})
	}
}

// The structure is free while only device and state steps are left.
func TestStructureFreeBesideOtherSteps(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms())
	for kind, locked := range map[string]bool{backup.StepNames: true, backup.StepMove: true, "device": false, "state": false} {
		run := fakeRestore(r.rt, "abc")
		run.units = []runUnit{&stepUnit{run: run, kind: kind, state: unitWaiting}}
		if err := r.s.structureRefusal(context.Background(), r.rt); (err != nil) != locked {
			t.Errorf("%s: %v", kind, err)
		}
	}
}

// What changes no names, rooms or links stays free during a restore.
func TestRestoreLeavesTheRestFree(t *testing.T) {
	t.Parallel()
	r := restoreRig(t, nil, duty(65))
	waitingRestore(t, r)
	for name, c := range map[string][3]string{
		"mode":    {"PUT", "/rooms/2/setpoint", `{"mode":"manual","temp":19}`},
		"boost":   {"PUT", "/rooms/2/setpoint", `{"mode":"boost"}`},
		"holiday": {"PUT", "/devices/0a0204/setpoint", `{"mode":"vacation","temp":18,"until":"2099-01-10T12:00:00Z"}`},
		"reset":   {"POST", "/rooms/2/repair/reset?plan=x", ""},
		"wakeup":  {"POST", "/rooms/2/wakeup", `{}`},
		"battery": {"POST", "/devices/0a0204/battery", `{}`},
		"restart": {"POST", "/reboot", `{}`},
	} {
		code, out := do(t, r.ts, c[0], cubeBase+c[1], c[2])
		if out["code"] == "config_locked" || out["code"] == "restore_running" || code == 404 {
			t.Errorf("%s: %d %v", name, code, out)
		}
	}
}

// The settings run's Retry and Undo wait for the restore.
func TestRestoreRefusesRunRetryAndUndo(t *testing.T) {
	t.Parallel()
	r := restoreRig(t, nil, duty(65))
	id := waitingRestore(t, r)
	for _, action := range []string{actionRetry, actionUndo} {
		code, out := do(t, r.ts, "POST", cubeBase+"/config/run?plan=x", `{"of":"`+id+`","action":"`+action+`"}`)
		if code != 409 || out["code"] != "restore_running" {
			t.Errorf("%s: %d %v", action, code, out)
		}
	}
}

// Removing the Cube ends its restore.
func TestRestoreEndsWithItsCube(t *testing.T) {
	t.Parallel()
	r := restoreRig(t, nil, duty(65), stored())
	waitingRestore(t, r)
	run := r.rt.runs.current()
	if code, out := do(t, r.ts, "DELETE", cubeBase, ""); code != 200 {
		t.Fatalf("remove: %d %v", code, out)
	}
	testkit.Eventually(t, "the restore over", func() bool { return !run.live() })
}

// A restore ends after two hours without its Cube, and a server more than
// a day away takes none up.
func TestRestoreTimesOut(t *testing.T) {
	t.Parallel()
	t.Run("unreachable", func(t *testing.T) {
		t.Parallel()
		// No reading of the budget goes: a Cube paused under one would
		// hold the run for the reading's minute.
		r := restoreRig(t, func(o *runTimes) { o.idle, o.reread = testkit.Scale(500*time.Millisecond), time.Hour }, duty(65))
		waitingRestore(t, r)
		run := r.rt.runs.current()
		r.fc.Pause()
		if st := restoreOver(t, r, restoreFailed); st["code"] != "restore_interrupted" {
			t.Errorf("%v", st)
		}
		run.mu.Lock()
		defer run.mu.Unlock()
		if run.why != whyIdle {
			t.Errorf("why %s", run.why)
		}
	})
	t.Run("away a day", func(t *testing.T) {
		t.Parallel()
		r := restoreRig(t, nil, duty(65), stored())
		waitingRestore(t, r)
		r.stop()
		if _, err := storekit.Raw(t, r.st).Exec(`UPDATE config_runs SET alive = strftime('%Y-%m-%dT%H:%M:%fZ', 'now', '-25 hours')`); err != nil {
			t.Fatal(err)
		}
		r.fc.SetDuty(0)
		from := r.lines.Mark()
		after := startedAgain(t, r, r.st, settled(nil))
		if st := restoreOver(t, after, restoreFailed); st["code"] != "restore_interrupted" {
			t.Errorf("%v", st)
		}
		if got := radioAndLists(r, from); len(got) != 0 {
			t.Errorf("sent %v", got)
		}
	})
}

// The room checks leave every room alone while the restore writes names
// and moves, between its steps too.
func TestRestorePausesTheRoomChecks(t *testing.T) {
	t.Parallel()
	r := restoreRig(t, nil, duty(65))
	busy := func() (n, all int) {
		snap := r.rt.client.Snapshot()
		for _, c := range r.rt.scanRooms(snap, snap.Metadata(), time.Now(), true) {
			all++
			if c.why&leftOutStructure != 0 {
				n++
			}
		}
		return n, all
	}
	if n, _ := busy(); n != 0 {
		t.Fatalf("busy before: %d", n)
	}
	waitingRestore(t, r)
	if n, all := busy(); all == 0 || n != all {
		t.Errorf("busy %d of %d", n, all)
	}
}

// No automatic backup is taken during a restore, by the loop or at the
// stop, and one that waits holds no automatic update.
func TestRestoreAndTheBackgroundWork(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := restoreRig(t, nil, stored(), hours(false))
	windows(t, r.st, 3, 10)
	t0 := time.Now().Truncate(time.Second)
	r.s.backupCheck(ctx, r.rt, t0)
	g, err := fakecube.RoomsFixture()
	if err != nil {
		t.Fatal(err)
	}
	f := swapped(backupOf(t, r.ts))
	r.fc.SetGreeting(greetingWithRoomName(t, g, 1, "Renamed"))
	regreeted(t, r.fc, r.rt)
	r.rt.bk.touch()
	r.s.backupCheck(ctx, r.rt, t0.Add(time.Hour))
	if _, ok := pendingOf(t, r); !ok {
		t.Fatal("no change pending")
	}
	r.fc.SetDuty(65)
	restoreStarts(t, r, "", f)
	restoreShows(t, r, "the wait", func(st map[string]any) bool { return st["waiting"] == "budget" })
	if why := r.s.radioBusy(); why != "" {
		t.Errorf("an update held: %q", why)
	}
	count := func() int {
		list, err := r.st.Backups(ctx, r.rt.storeID.Load())
		if err != nil {
			t.Fatal(err)
		}
		return len(list)
	}
	n := count()
	// Another change, pending while the restore goes.
	r.fc.SetGreeting(greetingWithRoomName(t, g, 1, "Again"))
	regreeted(t, r.fc, r.rt)
	r.rt.bk.touch()
	r.s.backupCheck(ctx, r.rt, t0.Add(100*time.Hour))
	r.s.backupCheck(ctx, r.rt, t0.Add(200*time.Hour)) // due by then
	if got := count(); got != n {
		t.Fatalf("the loop took one: %d, then %d", n, got)
	}
	r.stop()
	if got := count(); got != n {
		t.Errorf("the stop took one: %d, then %d", n, got)
	}
}

// A Retry of an aborted restore locks the structure again and finishes it,
// also after the server's restart; with nothing left there is none.
func TestRestoreRetry(t *testing.T) {
	t.Parallel()
	for _, restart := range []bool{false, true} {
		t.Run(map[bool]string{false: "at once", true: "after a restart"}[restart], func(t *testing.T) {
			t.Parallel()
			r := restoreRig(t, nil, duty(65), stored())
			id := waitingRestore(t, r)
			do(t, r.ts, "DELETE", restoreBase, "")
			restoreOver(t, r, restoreFailed)
			if err := r.s.structureRefusal(context.Background(), r.rt); err != nil {
				t.Fatalf("locked after the abort: %v", err)
			}
			if restart {
				r.stop()
				r = startedAgain(t, r, r.st, settled(func(o *runTimes) { o.reread = 20 * time.Millisecond }))
				testkit.Eventually(t, "the cube", r.rt.client.Connected)
				r.rt.pumpSync(t)
			}
			if code, out := retry(t, r, id); code != 202 {
				t.Fatalf("retry: %d %v", code, out)
			}
			if code, out := do(t, r.ts, "PUT", cubeBase+"/rooms/3", `{"name":"Other"}`); code != 409 || out["code"] != "config_locked" {
				t.Errorf("not locked again: %d %v", code, out)
			}
			r.fc.SetDuty(0)
			restoreOver(t, r, restoreDone)
			wantRooms(t, r, map[cube.RFAddress]uint8{0x0a0202: 2, 0x0a0204: 1})
			if code, out := retry(t, r, id); code != 400 || out["code"] != "config_nothing_to_send" {
				t.Errorf("nothing left: %d %v", code, out)
			}
		})
	}
}

// The refusal of a locked write names a restore as well as a settings run.
func TestConfigLockedNamesARestoreToo(t *testing.T) {
	t.Parallel()
	he := codeConfigLocked.refusal(409, "abc")
	if he.msg != "the settings cannot be changed while the settings run or restore abc is going" {
		t.Errorf("%v", he)
	}
}
