// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"slices"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// startPause is a driftRig whose C lines are re-read after follow.
func startPause(t *testing.T, follow ...time.Duration) *driftRig {
	return startDrift(t, nil, func(o *Options) {
		o.FollowUpDelays, o.FollowUpReconnectGap, o.confirmWithin = follow, time.Hour, 400*time.Millisecond
	})
}

// differ has room 2 differ by hand, and runs check over 22 minutes.
func (r *driftRig) differ(check func()) {
	r.t.Helper()
	r.set(0x0a0204, "manual", 21)
	r.set(0x0a0205, "manual", 21)
	r.set(0x0a0206, "manual", 18)
	r.rt.pumpSync(r.t)
	check()
	r.clock.add(11 * time.Minute)
	check()
	r.clock.add(11 * time.Minute)
	check()
}

// A device that does not take a configuration write does not end the
// checks of its room's setpoint: once the write is reported as not
// confirmed they run again, and it stays reported.
func TestUnconfirmedConfigDoesNotPause(t *testing.T) {
	t.Parallel()
	for name, w := range map[string][2]string{
		"settings":  {"/devices/0a0205/config", `{"comfort_temp":23.5}`},
		"programme": {"/devices/0a0205/program", mondayBody},
		"key lock":  {"/devices/0a0205/lock", `{"locked":true}`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startPause(t, shortFollow...)
			r.fc.SetDeaf(0x0a0205, true)
			putOnTheWay(t, r.rig, w[0], w[1])
			waitUnconfirmed(t, r.ts, "not_confirmed")
			sent := r.lines.Mark()
			r.differ(r.check)
			if got := r.outcomes("disagree"); !slices.Equal(got, []string{"differ", "resent"}) {
				t.Errorf("the room's checks: %v", got)
			}
			want := cubewatch.SetTemperature(t, cube.Target{RFAddress: 0x0a0204, RoomID: 2, Room: true}, 21, cube.ModeManual, cube.Until{})
			if got := r.radioSince(sent); !slices.Equal(got, []string{want}) {
				t.Errorf("sent %v, want %s", got, want)
			}
			if c := r.rt.confirms.device(0x0a0205); c == nil || c.State != "unconfirmed" {
				t.Errorf("the write not confirmed: %+v", c)
			}
		})
	}
}

// reportsAndSendsNothing runs the room checks over 22 minutes while a
// setpoint to room 2 is past its deadline: the room's disagreement is
// reported, and no line goes to the radio.
func (r *driftRig) reportsAndSendsNothing() {
	r.t.Helper()
	sent := r.lines.Mark()
	r.disagreeAndResend()
	if got := r.outcomes("disagree"); !slices.Equal(got, []string{"differ"}) {
		r.t.Fatalf("the room checks: %v", got)
	}
	if got := r.radioSince(sent); len(got) != 0 {
		r.t.Fatalf("the room checks sent %v", got)
	}
	if !r.rt.setpointUnshown(2) {
		r.t.Fatal("no setpoint to room 2 past its deadline")
	}
}

// A state set after a room write that one member never shows is the
// newer wish: the room checks report the room and leave it, after a turn
// by hand and after a LAN proxy client's room write one member takes.
func TestRoomChecksLeaveANewerWish(t *testing.T) {
	t.Parallel()
	t.Run("a turn by hand", func(t *testing.T) {
		t.Parallel()
		r := startDrift(t, nil, resendOptions(time.Hour, 0))
		r.fc.SetDeaf(0x0a0205, true)
		r.setRoom2("22")
		r.waitSetting(0x0a0204, "manual", 22)
		r.set(0x0a0204, "manual", 23)
		r.rt.pumpSync(t)
		r.dueNow(2)
		if ev := r.waitOutcome("not_resent", 1); ev.Summary["why"] != whyChanged {
			t.Fatalf("not re-sent: %+v", ev)
		}
		r.reportsAndSendsNothing()
	})
	t.Run("a proxy client's room write", func(t *testing.T) {
		t.Parallel()
		r := startDrift(t, nil, resendOptions(time.Hour, 0))
		r.fc.SetDeaf(0x0a0205, true)
		r.fc.SetDeaf(0x0a0206, true)
		m, err := cube.CmdSetTemperature(cube.Target{RFAddress: 0x0a0204, RoomID: 2, Room: true}, 21, cube.ModeManual, cube.Until{})
		if err != nil {
			t.Fatal(err)
		}
		// as the proxy passes a client's line on: through the queue, then
		// followed up
		if res := r.rt.queue.Enqueue(engine.Command{Priority: engine.PriorityNormal, Passthrough: true, Lines: []cube.Message{m}}).Wait(t.Context()); res.Err != nil {
			t.Fatal(res.Err)
		}
		r.rt.proxyWrote(radioCommand(t, m))
		r.waitSetting(0x0a0204, "manual", 21)
		r.dueNow(2)
		r.waitOutcome("not_confirmed", 1)
		r.reportsAndSendsNothing()
	})
}

// Massimo's room setpoint from before a late one is no newer wish than
// what most members show once the silent one shows it, hours later: the
// room checks send that state, not the old setpoint again.
func TestRoomChecksOldSetpointAfterALateOne(t *testing.T) {
	t.Parallel()
	turned := func(r *driftRig) {
		r.set(0x0a0204, "manual", 23)
		r.set(0x0a0206, "manual", 23)
		r.rt.pumpSync(r.t)
	}
	for name, newer := range map[string]func(r *driftRig){ // up to the write's last deadline
		"a turn by hand": func(r *driftRig) {
			turned(r)
			r.dueNow(2)
			r.waitOutcome("not_resent", 1)
		},
		"after the re-send took the day": func(r *driftRig) {
			r.dueNow(2)
			r.waitOutcome("resent", 1)
			r.waitSetting(0x0a0206, "manual", 22)
			turned(r)
			r.dueNow(2)
			r.waitOutcome("resend_not_confirmed", 1)
		},
		// recorded as the room's setpoint itself, in place of the late one
		"a device setpoint to another member": func(r *driftRig) {
			if code, out := do(r.t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/0a0204/setpoint", `{"mode":"manual","temp":23}`); code != 200 {
				r.t.Fatalf("device setpoint: %d %v", code, out)
			}
			r.waitSetting(0x0a0206, "manual", 23)
			r.dueNow(2)
			r.waitOutcome("not_resent", 1)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startDrift(t, nil, resendOptions(time.Hour, 0))
			r.fc.SetDeaf(0x0a0205, true)
			r.setRoom2("22")
			r.waitSetting(0x0a0204, "manual", 22)
			r.waitSetting(0x0a0206, "manual", 22)
			newer(r)
			// the checks see the write late for hours, a day and more
			for _, d := range []time.Duration{time.Minute, 11 * time.Minute, time.Hour, 25 * time.Hour} {
				r.clock.add(d)
				r.check()
			}
			r.fc.SetDeaf(0x0a0205, false)
			r.set(0x0a0205, "manual", 22)
			r.confirmed(2)
			sent := r.lines.Mark()
			r.check()
			r.clock.add(11 * time.Minute)
			r.check()
			want := cubewatch.SetTemperature(t, cube.Target{RFAddress: 0x0a0204, RoomID: 2, Room: true}, 23, cube.ModeManual, cube.Until{})
			if got := r.radioSince(sent); !slices.Equal(got, []string{want}) {
				t.Fatalf("sent %v, want %s", got, want)
			}
			if ev := r.newest("disagree"); ev.Summary["outcome"] != "resent" || ev.Summary["from"] != fromMajority {
				t.Fatalf("the room checks: %+v", ev.Summary)
			}
		})
	}
}

// A boost one of the room's members never shows is newer than the state
// the other members are in: the checks send nothing past it, also a day
// later.
func TestRoomChecksSendNoOlderState(t *testing.T) {
	t.Parallel()
	r := startDrift(t, nil, resendOptions(time.Hour, 0))
	for _, rf := range []cube.RFAddress{0x0a0204, 0x0a0205, 0x0a0206} {
		r.fc.SetDeaf(rf, true)
	}
	r.set(0x0a0206, "manual", 18)
	if code, out := do(t, r.ts, "PUT", room2, `{"mode":"boost"}`); code != 200 || out["confirmation"] != "pending" {
		t.Fatalf("boost: %d %v", code, out)
	}
	r.dueNow(2)
	if ev := r.waitOutcome("not_resent", 1); ev.Summary["why"] != whyBoost {
		t.Fatalf("not re-sent: %+v", ev)
	}
	sent := r.lines.Mark()
	r.reportsAndSendsNothing()
	r.clock.add(25 * time.Hour)
	r.check()
	r.clock.add(11 * time.Minute)
	r.check()
	if got := r.radioSince(sent); len(got) != 0 {
		t.Fatalf("the room checks sent %v", got)
	}
}

// Once the member shows the setpoint it did not, the room checks send
// again, ten minutes later, the state most of its members show.
func TestRoomChecksSendOnceTheWriteShows(t *testing.T) {
	t.Parallel()
	r := startDrift(t, nil, resendOptions(400*time.Millisecond, 0))
	r.fc.SetDeaf(0x0a0205, true)
	// a device's setpoint goes to its room's members, all of which take it
	// but the deaf one; then a turn at another
	if code, out := do(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/0a0205/setpoint", `{"mode":"manual","temp":22}`); code != 200 {
		t.Fatalf("device setpoint: %d %v", code, out)
	}
	r.waitSetting(0x0a0206, "manual", 22)
	r.set(0x0a0206, "manual", 18)
	waitUnconfirmed(t, r.ts, "not_confirmed")
	r.reportsAndSendsNothing()
	r.fc.SetDeaf(0x0a0205, false)
	r.set(0x0a0205, "manual", 22)
	r.confirmed(2)
	sent := r.lines.Mark()
	r.check()
	if got := r.radioSince(sent); len(got) != 0 {
		t.Fatalf("sent at once: %v", got)
	}
	r.clock.add(11 * time.Minute)
	r.check()
	want := cubewatch.SetTemperature(t, cube.Target{RFAddress: 0x0a0204, RoomID: 2, Room: true}, 22, cube.ModeManual, cube.Until{})
	if got := r.radioSince(sent); !slices.Equal(got, []string{want}) {
		t.Fatalf("sent %v, want %s", got, want)
	}
}

// A disagreement reported before a write waits ten minutes again after
// it, so that the members have that long to show the write.
func TestRoomChecksWaitAgainAfterAPendingWrite(t *testing.T) {
	t.Parallel()
	r := startDrift(t, nil, resendOptions(time.Hour, 0))
	r.set(0x0a0206, "manual", 18)
	r.check()
	r.clock.add(11 * time.Minute)
	r.check()
	release := r.fc.HoldApply()
	t.Cleanup(release)
	r.fc.SetDeaf(0x0a0206, true) // so that the members still differ after the write
	if code, out := do(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/0a0205/setpoint", `{"mode":"manual","temp":22}`); code != 200 {
		t.Fatalf("device setpoint: %d %v", code, out)
	}
	r.clock.add(11 * time.Minute)
	r.checkWhile(2, leftOutConfirming)
	release()
	r.waitSetting(0x0a0205, "manual", 22)
	r.confirmed(2)
	sent := r.lines.Mark()
	r.check()
	if got := r.radioSince(sent); len(got) != 0 {
		t.Fatalf("sent at once: %v", got)
	}
	r.clock.add(11 * time.Minute)
	r.check()
	if got := r.radioSince(sent); len(got) != 1 {
		t.Fatalf("sent %v, want one command", got)
	}
}

// occupyQueue keeps the queue busy with a command that sends nothing,
// until release: what is enqueued meanwhile waits and then runs by its
// priority. The rig's gate holds a queue in a hold for the duty cycle or
// the memory slots alone, under which the room checks send nothing.
func (r *driftRig) occupyQueue() (release func()) {
	r.t.Helper()
	taken, done := make(chan struct{}), make(chan struct{})
	release = sync.OnceFunc(func() { close(done) })
	r.t.Cleanup(release)
	r.rt.queue.Enqueue(engine.Command{Priority: engine.PriorityHigh, Wanted: func() bool {
		close(taken)
		<-done
		return false
	}})
	testkit.Eventually(r.t, "the queue taken", func() bool {
		select {
		case <-taken:
			return true
		default:
			return false
		}
	})
	return release
}

// The room checks' own command, waiting in the queue at low priority,
// is dropped where a setpoint to the room is asked for meanwhile: the
// newer write alone reaches the radio. The room's day stays free, and a
// disagreement that lasts is sent for ten minutes later.
func TestRoomCheckResendSuperseded(t *testing.T) {
	t.Parallel()
	for name, newer := range map[string]struct {
		path, body string
		target     cube.Target
		temp       float64
		deaf       cube.RFAddress // a member that does not take it, so that they still differ after it
	}{
		"a room setpoint": {room2, `{"mode":"manual","temp":23}`, cube.Target{RFAddress: 0x0a0204, RoomID: 2, Room: true}, 23, 0},
		"a device setpoint": {"/api/v1/cubes/KEQ0000100/devices/0a0205/setpoint", `{"mode":"manual","temp":19}`,
			cube.Target{RFAddress: 0x0a0205, RoomID: 2, Room: true}, 19, 0x0a0206},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startDrift(t, nil, resendOptions(time.Hour, 0))
			r.set(0x0a0206, "manual", 18)
			r.check()
			r.clock.add(11 * time.Minute)
			r.check()
			r.clock.add(11 * time.Minute)
			release := r.occupyQueue()
			sent := r.lines.Mark()
			r.checkable(nil)
			checked := make(chan struct{})
			go func() {
				defer close(checked)
				r.s.roomChecks(t.Context(), r.rt)
			}()
			testkit.Eventually(t, "the room check's command in the queue", func() bool {
				return r.rt.queue.Pending(func(c engine.Command) bool { return c.Key == "roomcheck:room:2" })
			})
			if newer.deaf != 0 {
				r.fc.SetDeaf(newer.deaf, true)
			}
			asked := time.Now()
			answered := make(chan reply, 1)
			go func() { // it runs before the check's command, of the low priority
				answered <- tryDo(r.ts, "PUT", newer.path, newer.body)
			}()
			testkit.Eventually(t, "the newer write asked for", func() bool { return r.rt.confirms.askedSince(2, asked) })
			release()
			testkit.Eventually(t, "the newer write's answer and the check's end", func() bool {
				select {
				case <-checked:
					return len(answered) == 1
				default:
					return false
				}
			})
			if a := <-answered; a.err != nil {
				t.Fatal(a.err)
			} else if a.code != 200 {
				t.Fatalf("the newer write: %d %v", a.code, a.out)
			}
			last := r.newest("disagree")
			if got := r.outcomes("disagree"); !slices.Equal(got, []string{"differ", "not_resent"}) || summaryText(&last, "why") != whySuperseded {
				t.Fatalf("the room checks: %v, %+v", got, last)
			}
			want := cubewatch.SetTemperature(t, newer.target, newer.temp, cube.ModeManual, cube.Until{})
			if got := r.radioSince(sent); !slices.Equal(got, []string{want}) {
				t.Fatalf("sent %v, want the newer write alone, %s", got, want)
			}
			if r.dayTaken(2) {
				t.Fatal("the dropped command took the room's day")
			}
			if newer.deaf == 0 {
				return
			}
			r.waitSetting(0x0a0205, "manual", newer.temp)
			r.confirmed(2)
			after := r.lines.Mark()
			r.check()
			if got := r.radioSince(after); len(got) != 0 {
				t.Fatalf("sent at once: %v", got)
			}
			r.clock.add(11 * time.Minute)
			r.check()
			if got := r.radioSince(after); len(got) != 1 || !r.dayTaken(2) {
				t.Fatalf("sent %v ten minutes later, want one command", got)
			}
		})
	}
}

// While a re-send waits in the queue the room checks leave the room out
// for the queue and for the re-send.
func TestRoomChecksLeftOutWhileTheResendWaits(t *testing.T) {
	t.Parallel()
	r := startDrift(t, nil, resendOptions(400*time.Millisecond, time.Millisecond))
	r.fc.SetDeaf(0x0a0205, true)
	r.fc.SetFreeSlots(2)
	release := r.holdQueue()
	r.setRoom2("22")
	r.waitOutcome("not_confirmed", 1)
	r.queueHeld()
	r.checkWhile(2, leftOutQueued|leftOutConfirming)
	release()
}

// While a configuration write is on its way the checks still wait.
func TestPendingConfigPauses(t *testing.T) {
	t.Parallel()
	r := startPause(t, time.Hour)
	r.fc.SetDeaf(0x0a0205, true)
	putOnTheWay(t, r.rig, "/devices/0a0205/config", `{"comfort_temp":23.5}`)
	r.differ(func() { r.checkWhile(2, leftOutConfirming) })
	if got := r.outcomes("disagree"); len(got) != 0 {
		t.Errorf("the room's checks: %v", got)
	}
}
