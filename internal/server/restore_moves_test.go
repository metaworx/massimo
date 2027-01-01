// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A restore's move never ends parted without its result saying so, by the
// device's address, and a Retry then repairs it.

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

const moved = cube.RFAddress(0x0a0202)

// short are the waits of a move's judgement, cut short.
func short(o *runTimes) {
	o.answer, o.confirm = 50*time.Millisecond, testkit.Scale(400*time.Millisecond)
	o.reread, o.slots, o.pause, o.lag = 20*time.Millisecond, 20*time.Millisecond, 20*time.Millisecond, time.Millisecond
}

// cutting drops the connection, while on, at each radio line of the
// command want.
func cutting(r *rig, want byte, on *atomic.Bool) {
	r.fc.OnReceive(func(m cube.Message) {
		if m.Type != 's' || !on.Load() {
			return
		}
		if rc, err := cube.ParseRadioCommand(m.Data); err == nil && rc.Command == want {
			r.fc.Drop()
		}
	})
}

// names reports whether the radio line names rf, as its target or partner.
func names(t *testing.T, line cube.Message, rf cube.RFAddress) bool {
	t.Helper()
	raw, err := base64.StdEncoding.DecodeString(line.Data)
	if err != nil {
		return false
	}
	a, err := hex.DecodeString(rf.String())
	if err != nil {
		t.Fatal(err)
	}
	return bytes.Contains(raw, a)
}

func firstStep(r *rig) *stepUnit { return r.rt.runs.current().units[0].(*stepUnit) }

// wantParted wants the restore's first step, its move, to have ended parted
// and to say so.
func wantParted(t *testing.T, st map[string]any) {
	t.Helper()
	step := st["steps"].([]any)[0].(map[string]any)
	res, _ := step["result"].(map[string]any)
	if st["code"] != "restore_move_failed" || res == nil || res["code"] != "restore_move_failed" || !strings.Contains(fmt.Sprint(res["error"]), moved.String()) || step["state"] != unitUnknown || step["kind"] != backup.StepMove || step["no_room"] != true || st["why"] == nil {
		t.Errorf("parted and not said: %v", st)
	}
}

// repairs retries the restore id and wants the move whole.
func repairs(t *testing.T, r *rig, id string) {
	t.Helper()
	if code, out := retry(t, r, id); code != 202 {
		t.Fatalf("retry: %d %v", code, out)
	}
	restoreOver(t, r, restoreDone)
	wantRooms(t, r, map[cube.RFAddress]uint8{moved: 2})
}

// A Retry of a move the Cube took and no C line showed sends its links
// again, not the list alone.
func TestRestoreRetryOfAnUnconfirmedMove(t *testing.T) {
	t.Parallel()
	r := restoreRig(t, short)
	release := r.fc.HoldApply()
	t.Cleanup(release)
	id := restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), moved, 2))
	restoreShows(t, r, "unconfirmed", func(st map[string]any) bool {
		return st["state"] == restoreDone && slices.Equal(stepStates(st), []string{unitUnconfirmed})
	})
	from := r.lines.Mark()
	if code, out := retry(t, r, id); code != 202 {
		t.Fatalf("retry: %d %v", code, out)
	}
	r.lines.Await(t, from, "the links sent again", cubewatch.Type('s'))
}

// An abort, and an end for the time away, during the wait after a restart
// that found a move parted.
func TestRestorePartedAcrossARestart(t *testing.T) {
	t.Parallel()
	start := func(t *testing.T, change string, o startOpt) (*rig, string) {
		t.Helper()
		k, crash := killAt(t, "left")
		r := startServer(t, rooms(), stored(), settled(crash))
		k.st = r.st
		id := restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), moved, 2))
		st := k.kill(r)
		if change != "" {
			if _, err := storekit.Raw(t, st).Exec(change); err != nil {
				t.Fatal(err)
			}
		}
		return startedAgain(t, r, st, o), id
	}
	t.Run("abort", func(t *testing.T) {
		t.Parallel()
		after, _ := start(t, "", settled(func(o *runTimes) { o.settle = time.Hour }))
		testkit.Eventually(t, "the cube", after.rt.client.Connected)
		from := after.lines.Mark()
		do(t, after.ts, "DELETE", restoreBase, "")
		st := restoreOver(t, after, restoreFailed)
		if got := stepStates(st); !slices.Equal(got, []string{unitConfirmed}) || st["code"] != "restore_aborted" {
			t.Errorf("%v %v", got, st)
		}
		if len(radioSent(after, from)) == 0 {
			t.Error("the join not sent")
		}
		wantRooms(t, after, map[cube.RFAddress]uint8{moved: 2})
	})
	t.Run("away", func(t *testing.T) {
		t.Parallel()
		after, id := start(t, `UPDATE config_runs SET alive = strftime('%Y-%m-%dT%H:%M:%fZ', 'now', '-25 hours')`, settled(short))
		wantParted(t, restoreOver(t, after, restoreFailed))
		repairs(t, after, id)
	})
}

// A parted move that only waits for budget is not given up at a second
// restart.
func TestRestoreSecondRestartKeepsWaiting(t *testing.T) {
	t.Parallel()
	k, crash := killAt(t, "left")
	r := startServer(t, rooms(), stored(), settled(crash))
	k.st = r.st
	restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), moved, 2))
	st := k.kill(r)
	r.fc.SetDuty(69)
	second := startedAgain(t, r, st, settled(short))
	restoreShows(t, second, "the wait", func(st map[string]any) bool { return st["waiting"] == "budget" })
	second.stop()
	third := startedAgain(t, r, st, settled(short))
	restoreShows(t, third, "the wait again", func(st map[string]any) bool { return st["waiting"] == "budget" })
	r.fc.SetDuty(0)
	restoreOver(t, third, restoreDone)
	wantRooms(t, third, map[cube.RFAddress]uint8{moved: 2})
}

// A leave cut off and then an abort: the move is finished, though it waits
// to be sent again by then.
func TestRestoreAbortAfterACutLeave(t *testing.T) {
	t.Parallel()
	var on atomic.Bool
	on.Store(true)
	r := restoreRig(t, short)
	cutting(r, cube.RFRemoveGroup, &on)
	r.fc.OnReceive(func(m cube.Message) {
		if rc, err := cube.ParseRadioCommand(m.Data); m.Type == 's' && err == nil && rc.Command == cube.RFRemoveGroup {
			r.fc.SetDuty(69)
		}
	})
	restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), moved, 2))
	restoreShows(t, r, "the wait to send again", func(st map[string]any) bool { return st["waiting"] == "budget" })
	on.Store(false)
	do(t, r.ts, "DELETE", restoreBase, "")
	st := restoreOver(t, r, restoreFailed)
	if got := stepStates(st); !slices.Equal(got, []string{unitConfirmed}) {
		t.Errorf("%v %v", got, st)
	}
	wantRooms(t, r, map[cube.RFAddress]uint8{moved: 2})
}

// An abort while the Cube is gone after the leave: the run waits for it,
// finishes the move when it comes, names the device when it does not, and
// goes on aborting after a server's restart.
func TestRestoreAbortWhileTheCubeIsGone(t *testing.T) {
	t.Parallel()
	gone := func(t *testing.T, times func(*runTimes), opts ...startOpt) (*rig, string) {
		t.Helper()
		var r *rig
		var once sync.Once
		r = restoreRig(t, func(o *runTimes) {
			short(o)
			times(o)
			o.crash = func(at string) {
				if at == "left" {
					once.Do(func() {
						r.fc.Pause()
						r.rt.runs.current().abort()
					})
				}
			}
		}, opts...)
		return r, restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), moved, 2))
	}
	// waits sees the run live and waiting for the Cube.
	waits := func(t *testing.T, r *rig) {
		t.Helper()
		restoreShows(t, r, "the wait for the cube", func(st map[string]any) bool { return st["waiting"] == whyCube })
	}
	resume := func(t *testing.T, r *rig) {
		t.Helper()
		if err := r.fc.Resume(); err != nil {
			t.Fatal(err)
		}
	}
	t.Run("it comes back", func(t *testing.T) {
		t.Parallel()
		r, _ := gone(t, func(*runTimes) {})
		waits(t, r)
		resume(t, r)
		if st := restoreOver(t, r, restoreFailed); st["code"] != "restore_aborted" {
			t.Errorf("%v", st)
		}
		wantRooms(t, r, map[cube.RFAddress]uint8{moved: 2})
	})
	t.Run("it does not", func(t *testing.T) {
		t.Parallel()
		r, id := gone(t, func(o *runTimes) { o.finish = testkit.Scale(300 * time.Millisecond) })
		wantParted(t, restoreOver(t, r, restoreFailed))
		resume(t, r)
		testkit.Eventually(t, "the cube", r.rt.client.Connected)
		repairs(t, r, id)
	})
	t.Run("the server restarts", func(t *testing.T) {
		t.Parallel()
		r, _ := gone(t, func(*runTimes) {}, stored())
		waits(t, r)
		r.stop()
		resume(t, r)
		from := r.lines.Mark()
		after := startedAgain(t, r, r.st, settled(short))
		if st := restoreOver(t, after, restoreFailed); st["code"] != "restore_aborted" {
			t.Errorf("%v", st)
		}
		if len(radioSent(after, from)) == 0 {
			t.Error("the join not sent")
		}
		wantRooms(t, after, map[cube.RFAddress]uint8{moved: 2})
	})
}

// The names are written again after every restart that cut them off, though
// the lists agree by then.
func TestRestoreNamesKilledTwice(t *testing.T) {
	t.Parallel()
	k, crash := killAt(t, "replied")
	r := startServer(t, rooms(), stored(), settled(crash))
	k.st = r.st
	f := backupOf(t, r.ts)
	for i := range f.Rooms {
		if f.Rooms[i].ID == 1 {
			f.Rooms[i].Name = "Renamed"
		}
	}
	restoreStarts(t, r, "", f)
	st := k.kill(r)
	k2, crash2 := killAt(t, "replied")
	k2.st = st
	second := startedAgain(t, r, st, settled(func(o *runTimes) { short(o); crash2(o) }))
	st2 := k2.kill(second)
	from := r.lines.Mark()
	third := startedAgain(t, r, st2, settled(short))
	got := restoreOver(t, third, restoreDone)
	if !slices.Equal(stepStates(got), []string{unitConfirmed}) {
		t.Errorf("%v", stepStates(got))
	}
	r.lines.Await(t, from, "the names again", cubewatch.Type('m'))
}

// A names step over in any state but done ends the run.
func TestRestoreNamesNotDoneIsFatal(t *testing.T) {
	t.Parallel()
	for state, fatal := range map[string]bool{unitWaiting: false, unitSending: false, unitSent: false, unitConfirmed: false,
		unitFailed: true, unitUnknown: true, unitSkipped: true, unitUnsent: true, unitUnconfirmed: true} {
		u := &stepUnit{run: &configRun{}, kind: backup.StepNames, state: state}
		if u.fatal() != fatal {
			t.Errorf("%s: fatal %v", state, !fatal)
		}
	}
}

// A state of a room that the run's own move changed is restored still.
func TestRestoreStateAfterItsOwnMove(t *testing.T) {
	t.Parallel()
	var once sync.Once
	var r *rig
	manual := "manual"
	low, want := 19.0, 22.0
	// The device takes its new room's state with its move, seen before the
	// room's state is due.
	r = restoreRig(t, func(o *runTimes) {
		short(o)
		o.crash = func(at string) {
			if at != "saved" {
				return
			}
			once.Do(func() {
				_ = r.fc.SetState(moved, fakecube.State{Mode: &manual, Setpoint: &low})
				_, _ = r.rt.client.Send(context.Background(), cube.CmdList)
			})
		}
	})
	for _, rf := range []cube.RFAddress{0x0a0204, 0x0a0205, 0x0a0206} {
		if err := r.fc.SetState(rf, fakecube.State{Mode: &manual, Setpoint: &low}); err != nil {
			t.Fatal(err)
		}
	}
	testkit.Eventually(t, "the room's state seen", func() bool {
		if _, err := r.rt.client.Send(t.Context(), cube.CmdList); err != nil {
			return false
		}
		s, ok := r.rt.client.Snapshot().State(0x0a0206)
		return ok && s.Setpoint != nil && *s.Setpoint == low
	})
	f := movedTo(backupOf(t, r.ts), moved, 2)
	for i := range f.Devices {
		if s := f.Devices[i].State; s != nil {
			s.Mode, s.Setpoint = cube.ModeManual, &want
		}
	}
	restoreStarts(t, r, "state", f)
	st := restoreOver(t, r, restoreDone)
	for _, s := range stepStates(st) {
		if strings.HasPrefix(s, unitSkipped) {
			t.Errorf("%v", stepStates(st))
		}
	}
}

// A Retry leaves the room the device's C line names now.
func TestRestoreRetryLeavesTheRoomTheDeviceIsIn(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms())
	for name, c := range map[string]struct{ from, to, want uint8 }{
		"moved by the user":  {from: 2, to: 3, want: 1}, // the fixture has 0a0202 in room 1
		"still where it was": {from: 1, to: 2, want: 1},
		"in the new room":    {from: 3, to: 1, want: 3},
	} {
		old := &configRun{id: "abc"}
		old.units = []runUnit{&stepUnit{run: old, kind: backup.StepMove, device: moved, room: c.to, state: unitFailed, attempts: 3, d: stepData{From: c.from, Begun: true}}}
		run := &configRun{}
		r.s.retryOf(r.rt, run, old)
		if u := run.units[0].(*stepUnit); u.d.From != c.want || u.attempts != 0 {
			t.Errorf("%s: from %d, %d tries", name, u.d.From, u.attempts)
		}
	}
}

// A device that joins a room is linked with those in it, not with those
// still to come, which link with it as they join.
func TestRestoreJoinsThoseInTheRoom(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms())
	f := movedTo(movedTo(backupOf(t, r.ts), 0x0a0202, 2), 0x0a0203, 2)
	for _, byStep := range []bool{true, false} {
		p, err := backup.NewPlan(f, backup.Current{Snapshot: r.rt.client.Snapshot()}, backup.PlanOptions{SkipClock: true, ByStep: byStep})
		if err != nil {
			t.Fatal(err)
		}
		var joins [][]cube.Message
		for _, s := range p.Steps {
			if strings.Contains(s.What, "join room") || s.Kind == backup.StepMove {
				joins = append(joins, s.Command.Lines)
			}
		}
		if len(joins) != 2 {
			t.Fatalf("by step %v: %d joins", byStep, len(joins))
		}
		second := []cube.RFAddress{0x0a0203, 0x0a0202}
		if names(t, joins[0][0], 0x0a0203) {
			second = []cube.RFAddress{0x0a0202, 0x0a0203}
		}
		for i, rf := range []cube.RFAddress{second[0], second[1]} {
			other := second[1-i]
			has := slices.ContainsFunc(joins[i], func(l cube.Message) bool { return l.Type == 's' && names(t, l, rf) && names(t, l, other) })
			if has != (i == 1) {
				t.Errorf("by step %v: join %d links %s with %s: %v", byStep, i, rf, other, has)
			}
		}
	}
}

// A move whose join is always cut off is sent three times, then
// failed; a Retry starts again.
func TestRestoreMoveCutThreeTimes(t *testing.T) {
	t.Parallel()
	var on atomic.Bool
	on.Store(true)
	r := restoreRig(t, short)
	cutting(r, cube.RFAddLinkPartner, &on)
	from := r.lines.Mark()
	id := restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), moved, 2))
	st := restoreOver(t, r, restoreFailed)
	if got := stepStates(st); !slices.Equal(got, []string{unitFailed}) || st["code"] != "restore_move_failed" {
		t.Errorf("%v %v", got, st)
	}
	joins := 0
	for _, m := range r.lines.Since(from, cubewatch.Type('s')) {
		if rc, err := cube.ParseRadioCommand(m.Data); err == nil && rc.Command == cube.RFAddLinkPartner {
			joins++
		}
	}
	if joins != stepTries {
		t.Errorf("joined %d times", joins)
	}
	on.Store(false)
	repairs(t, r, id)
}

// A move of which the list write alone is missing writes the list alone:
// after its join, and where the C line names the new room already.
func TestRestoreMoveListAlone(t *testing.T) {
	t.Parallel()
	for name, named := range map[string]bool{"after the join": false, "the C line names the room": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var on atomic.Bool
			on.Store(true)
			times, release := held(t)
			r := restoreRig(t, func(o *runTimes) { short(o); times(o) })
			r.fc.OnReceive(func(m cube.Message) {
				if m.Type == 'm' && on.CompareAndSwap(true, false) {
					r.fc.Drop()
				}
			})
			from := r.lines.Mark()
			restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), moved, 2))
			if named {
				// The device took the room after the plan was made.
				g, err := fakecube.RoomsFixture()
				if err != nil {
					t.Fatal(err)
				}
				withConfigRoom(t, g, moved, 2)
				for _, m := range g {
					if m.Type == 'C' && strings.HasPrefix(m.Data, moved.String()+",") {
						r.fc.SetConfig(m)
					}
				}
				testkit.Eventually(t, "the C line read", func() bool {
					_, err := r.rt.client.Send(t.Context(), cube.CmdConfig(moved))
					c := r.rt.client.Snapshot().Config(moved)
					return err == nil && c != nil && c.RoomID == 2
				})
			}
			release()
			restoreOver(t, r, restoreDone)
			wantOnce(t, radioSent(r, from))
			if got := radioSent(r, from); named && len(got) != 0 {
				t.Errorf("sent %v", got)
			}
			testkit.Eventually(t, "listed", func() bool { _, l := roomOf(r, moved); return l == 2 })
		})
	}
}

// A deadline on the line is a transport error: the Cube did not answer.
func TestRestoreTransportErrors(t *testing.T) {
	t.Parallel()
	for err, want := range map[error]bool{os.ErrDeadlineExceeded: true, context.DeadlineExceeded: true, fmt.Errorf("write: %w", os.ErrDeadlineExceeded): true,
		os.ErrPermission: false} {
		if transportError(err) != want {
			t.Errorf("%v: %v", err, !want)
		}
	}
}

// A device whose move is through counts as in its new room before the list
// and its C line say so.
func TestRestoreMovedIntoItsRoom(t *testing.T) {
	t.Parallel()
	run := &configRun{}
	for state, want := range map[string]bool{unitSent: true, unitConfirmed: true, unitUnconfirmed: true, unitFailed: false, unitWaiting: false} {
		run.units = []runUnit{&stepUnit{run: run, kind: backup.StepMove, device: moved, room: 2, state: state}}
		if got := (&stepUnit{run: run, kind: backup.StepDevice, device: moved, room: 2}).movedInto(moved); got != want {
			t.Errorf("%s: %v", state, got)
		}
	}
}

// A restore is refused, at the plan and the start, and a settings run too,
// where the Cube greets with another serial than the one configured; the
// letters' case does not count.
func TestRunRefusesAnotherSerial(t *testing.T) {
	t.Parallel()
	for serial, refused := range map[string]bool{"KEQ0000777": true, "keq0000100": false} {
		t.Run(serial, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, rooms())
			f := movedTo(backupOf(t, r.ts), moved, 2)
			r.rt.serialMu.Lock()
			r.rt.serial = serial
			r.rt.serialMu.Unlock()
			code, out := postBackup(t, r.ts, restoreBase+"/plan?skip=clock", "application/json", marshal(t, f))
			if refused && (code != 409 || out["code"] != "cube_other_serial" || !strings.Contains(fmt.Sprint(out["error"]), "KEQ0000100") || !strings.Contains(fmt.Sprint(out["error"]), serial)) || !refused && code != 200 {
				t.Errorf("plan: %d %v", code, out)
			}
			code, out = postBackup(t, r.ts, restoreBase+"?skip=clock&plan=x", "application/json", marshal(t, f))
			if refused != (out["code"] == "cube_other_serial") {
				t.Errorf("start: %d %v", code, out)
			}
			for _, path := range []string{"/config/plan", "/config/run?plan=x"} {
				code, out := do(t, r.ts, "POST", cubeBase+path, oneEco)
				if refused != (out["code"] == "cube_other_serial") {
					t.Errorf("%s: %d %v", path, code, out)
				}
			}
		})
	}
}

// A restore that waits for the budget says what it counts it at, which is
// more than the Cube's figure after what it sent.
func TestRestoreSaysWhatItCounts(t *testing.T) {
	t.Parallel()
	times, release := held(t)
	r := restoreRig(t, times)
	restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), moved, 2))
	run := r.rt.runs.current()
	run.mu.Lock()
	run.sends = []runSend{{at: time.Now(), cost: 80}}
	run.mu.Unlock()
	release()
	st := restoreShows(t, r, "the wait", func(st map[string]any) bool { return st["waiting"] == "budget" })
	if st["counted_pct"] != 80.0 || st["budget"].(map[string]any)["duty_cycle_pct"] != 0.0 {
		t.Errorf("%v", st)
	}
}

// A device step cut off twice is not sent a third time.
func TestRestoreDeviceCutTwice(t *testing.T) {
	t.Parallel()
	var on atomic.Bool
	on.Store(true)
	r := restoreRig(t, short)
	cutting(r, cube.RFSetTemperatures, &on)
	t.Cleanup(r.fc.HoldApply()) // the device never shows it
	from := r.lines.Mark()
	restoreStarts(t, r, "", withEcoOf(backupOf(t, r.ts), moved, 17))
	st := restoreOver(t, r, restoreFailed)
	if got := stepStates(st); !slices.Equal(got, []string{unitUnknown}) || len(radioSent(r, from)) != 2 {
		t.Errorf("%v, sent %v", got, radioSent(r, from))
	}
}

// A room's state is left alone where Massimo set the room since the plan,
// and where the backup's holiday has ended.
func TestRestoreStateLeftAlone(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		mode  cube.Mode
		until string
		set   bool
		want  string
	}{
		"set since the plan":  {mode: cube.ModeManual, set: true, want: unitSkipped + "/" + skipChanged},
		"the holiday is over": {mode: cube.ModeVacation, until: "2001-01-10T12:00:00Z", want: unitSkipped + "/" + skipEnded},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			times, release := held(t)
			r := restoreRig(t, times)
			f := backupOf(t, r.ts)
			temp := 22.0
			for i := range f.Devices {
				if s := f.Devices[i].State; s != nil && f.Devices[i].RoomID == 2 {
					s.Mode, s.Setpoint = c.mode, &temp
					if c.until != "" {
						at, err := time.Parse(time.RFC3339, c.until)
						if err != nil {
							t.Fatal(err)
						}
						s.Until = &cube.Until{Year: at.Year(), Month: int(at.Month()), Day: at.Day(), Minutes: at.Hour() * 60}
					}
				}
			}
			restoreStarts(t, r, "state", f)
			if c.set {
				r.rt.intend(2, cube.ModeManual, 18, cube.Until{}, r.s.roomNow().Add(time.Second))
			}
			release()
			if got := stepStates(restoreOver(t, r, restoreDone)); !slices.Equal(got, []string{c.want}) {
				t.Errorf("%v", got)
			}
		})
	}
}

// An aborted or interrupted restore says why at the top; a move refused at
// its leave is not marked as in no room.
func TestRestoreSaysWhyAndWhere(t *testing.T) {
	t.Parallel()
	times, release := held(t)
	r := restoreRig(t, times, withFake(func(fc *fakecube.Server) { fc.DiscardIf = func(cube.Message) bool { return true } }))
	restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), moved, 2))
	release()
	st := restoreOver(t, r, restoreFailed)
	step := st["steps"].([]any)[0].(map[string]any)
	if st["why"] != nil || step["no_room"] != nil || step["kind"] != backup.StepMove {
		t.Errorf("%v", st)
	}
	r.rt.runs.current().set(runInterrupted, whyIdle)
	if _, st = do(t, r.ts, "GET", restoreBase, ""); st["why"] != whyIdle {
		t.Errorf("interrupted: %v", st["why"])
	}
	r.rt.runs.current().set(runAborted, "")
	if _, st = do(t, r.ts, "GET", restoreBase, ""); st["why"] != runAborted {
		t.Errorf("aborted: %v", st["why"])
	}
}
