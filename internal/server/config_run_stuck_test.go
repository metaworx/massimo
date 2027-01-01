// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// twoRooms changes a value in two rooms.
func twoRooms() string {
	return changes([3]string{"2", "", `{"eco_temp":17}`}, [3]string{"1", "0a0202", `{"eco_temp":17}`})
}

// holding makes the fake Cube say n free slots at 0 % duty cycle.
func holding(n int) startOpt {
	return withFake(func(fc *fakecube.Server) { fc.SetDuty(0); fc.SetFreeSlots(n) })
}

func TestConfigRunAndAStuckCube(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), holding(18), runTimesFor(func(o *runTimes) { o.fresh, o.lag = 60*time.Millisecond, 50*time.Millisecond }))
	v := r.planned(twoRooms())
	if v.Stuck == nil || v.Stuck.HeldSlots != 32 || v.Stuck.MaxSlots != 50 {
		t.Fatalf("plan's stuck: %+v", v.Stuck)
	}
	from := r.lines.Mark()
	r.startRun(twoRooms())
	// The first room shows that nothing is sent on; the second stays.
	testkit.Eventually(t, "the run to wait for the stuck Cube", func() bool {
		v := r.ran()
		return v.State == runWaiting && v.Why == whyStuck && v.Rooms[1].State == unitWaiting
	})
	r.lines.Mark()
	n := len(r.sentTo(from))
	testkit.Within(testkit.Scale(300*time.Millisecond), func() bool { return false })
	if got := r.sentTo(from); len(got) != n {
		t.Errorf("sent to a stuck Cube: %v", got[n:])
	}
	// Rebooted, its slots are free: the run goes on by itself.
	r.fc.SetFreeSlots(50)
	testkit.Eventually(t, "the run done after the reboot", func() bool { return r.ran().State == runDone })
	if v := r.planned(changes([3]string{"2", "", `{"eco_temp":18}`})); v.Stuck != nil {
		t.Errorf("still stuck: %+v", v.Stuck)
	}
}

// Slots held for devices that do not answer are no stuck Cube: what the
// run sends shows in the duty cycle, and it goes on.
func TestConfigRunAndHeldSlots(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), holding(30), runTimesFor(func(o *runTimes) { o.fresh, o.lag = 60*time.Millisecond, 50*time.Millisecond }))
	if v := r.planned(twoRooms()); v.Stuck == nil {
		t.Error("not said that it may be stuck")
	}
	fc := r.fc
	from := r.lines.Mark()
	r.startRun(twoRooms())
	r.lines.Await(t, from, "the first room", cubewatch.Type('s'))
	fc.SetDuty(5)
	testkit.Eventually(t, "the run done", func() bool { return r.ran().State == runDone })

	// Few held slots, or a duty cycle, say nothing.
	for name, opt := range map[string]startOpt{
		"few held": holding(45),
		"sending":  withFake(func(fc *fakecube.Server) { fc.SetDuty(3); fc.SetFreeSlots(18) }),
	} {
		if v := startServer(t, rooms(), opt, runTimesFor(nil)).planned(twoRooms()); v.Stuck != nil {
			t.Errorf("%s: %+v", name, v.Stuck)
		}
	}
}
