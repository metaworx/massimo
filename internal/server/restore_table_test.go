package server

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
)

// The faults at a line of a move: cut drops the connection once the Cube
// has taken the line, lost before it does; refused is discarded; mute gets
// no reply on a connection that stays; full is answered with the radio
// budget used up, for a while.
const (
	faultCut     = "cut"
	faultLost    = "lost"
	faultRefused = "refused"
	faultMute    = "mute"
	faultFull    = "full"
)

// What is done once the fault has struck.
const (
	thenNothing = "nothing"
	thenAbort   = "abort"
	thenRestart = "restart"
	thenRetry   = "retry"
)

// moveLines are the lines of the move of the rooms fixture's 0a0202 into
// room 2: the leave, the join and the list.
const moveLines = 10

// Whatever strikes a move at any of its lines, and whatever follows, the
// device ends in one room by its C line and the list, or the step says it
// is in none; and a Retry with a healthy Cube brings it whole into the
// planned room.
func TestRestoreMoveStruckAtEveryLine(t *testing.T) {
	t.Parallel()
	for _, fault := range []string{faultCut, faultLost, faultRefused, faultMute, faultFull} {
		for line := range moveLines {
			// The list, the last line, is no radiogram: nothing to refuse.
			if line == moveLines-1 && (fault == faultRefused || fault == faultLost) {
				continue
			}
			for _, then := range []string{thenNothing, thenAbort, thenRestart, thenRetry} {
				// A Retry after nothing is what every case ends with.
				if then == thenRetry && fault != faultRefused && fault != faultFull {
					continue
				}
				t.Run(fmt.Sprintf("%s/%d/%s", fault, line, then), func(t *testing.T) {
					t.Parallel()
					struckMove(t, fault, line, then)
				})
			}
		}
	}
}

func struckMove(t *testing.T, fault string, line int, then string) {
	var armed, struck atomic.Bool
	var seen atomic.Int32
	armed.Store(true)
	// hit is the struck line, once it came.
	var hit atomic.Value
	hit.Store(cube.Message{})
	times := func(o *runTimes) {
		short(o)
		o.held, o.finish = testkit.Scale(300*time.Millisecond), testkit.Scale(3*time.Second)
	}
	opts := []startOpt{rooms(), stored(), settled(times), replyWait(300 * time.Millisecond),
		editOptions(func(o *Options) { o.Queue.DutyWait = 100 * time.Millisecond }),
		muted(&armed, func(m cube.Message) bool {
			return fault == faultMute && m == hit.Load() && struck.CompareAndSwap(false, true)
		})}
	var r *rig
	opts = append(opts, withFake(func(fc *fakecube.Server) {
		fc.DiscardIf = func(m cube.Message) bool {
			// A refusal holds while the run goes, the queue's own second try
			// included; a line lost with the connection is lost once.
			switch {
			case m != hit.Load():
				return false
			case fault == faultRefused:
				return armed.Load()
			}
			return fault == faultLost && struck.CompareAndSwap(false, true)
		}
	}))
	r = startServer(t, opts...)
	fired := make(chan struct{})
	r.fc.OnReceive(func(m cube.Message) {
		if m.Type != 's' && m.Type != 'm' || int(seen.Add(1))-1 != line {
			return
		}
		hit.Store(m)
		if then == thenAbort {
			if run := r.rt.runs.current(); run != nil {
				run.abort()
			}
		}
		switch fault {
		case faultCut, faultLost:
			r.fc.Drop()
		case faultFull:
			r.fc.SetDuty(100)
			time.AfterFunc(testkit.Scale(500*time.Millisecond), func() { r.fc.SetDuty(0) })
		}
		close(fired)
	})
	id := restoreStarts(t, r, "", movedTo(backupOf(t, r.ts), moved, 2))
	select {
	case <-fired:
	case <-time.After(testkit.Scale(15 * time.Second)):
		t.Fatalf("line %d never sent", line)
	}
	if then == thenRestart {
		r.stop()
		r = startedAgain(t, r, r.st, settled(times))
	}
	ended := func() map[string]any {
		t.Helper()
		return restoreShows(t, r, "not over", func(st map[string]any) bool { return st["state"] != restoreRunning })
	}
	st := ended()
	armed.Store(false)
	// cubeAnew reads the Cube's C lines and list anew.
	cubeAnew := func() (uint8, uint8) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), testkit.Scale(10*time.Second))
		defer cancel()
		testkit.Eventually(t, "the Cube read anew", func() bool {
			return r.rt.queue.Enqueue(engine.Command{Reconnect: true}).Wait(ctx).Err == nil
		})
		snap := r.rt.client.Snapshot()
		return snap.Config(moved).RoomID, listedRoomOf(snap, moved)
	}
	step := func(st map[string]any) map[string]any { return stepsOf(st)[0] }
	c, list := cubeAnew()
	if (c != list || c == 0) && step(st)["no_room"] != true {
		t.Fatalf("C line room %d, list room %d, not said: %v", c, list, st)
	}
	if c == list && c != 0 && step(st)["no_room"] == true {
		t.Fatalf("said to be in no room, but C line and list name room %d: %v", c, st)
	}
	if c == 2 && list != 2 {
		t.Fatalf("the links went through, but the list was left behind at room %d: %v", list, st)
	}
	if st["state"] == restoreDone && step(st)["state"] == unitConfirmed && (c != 2 || list != 2) {
		t.Fatalf("done, but C line room %d, list room %d: %v", c, list, st)
	}
	code, out := retry(t, r, id)
	switch {
	case code == 202:
		st = ended()
	case code != 400:
		t.Fatalf("retry: %d %v", code, out)
	}
	if c, list = cubeAnew(); c != 2 || list != 2 {
		t.Fatalf("after the retry (%d), C line room %d, list room %d: %v", code, c, list, st)
	}
}
