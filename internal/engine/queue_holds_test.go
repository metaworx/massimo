// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package engine

import (
	"context"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// The budget's holds and the commands of r: lines alone (AP RadioHealth
// v1.2, D183-B): an r: takes no memory slot and no air time.

// holdRecorder keeps the holds the queue reports.
type holdRecorder struct {
	mu    sync.Mutex
	holds []Hold
}

func (h *holdRecorder) note(x Hold) { h.mu.Lock(); h.holds = append(h.holds, x); h.mu.Unlock() }

func (h *holdRecorder) list() []Hold {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]Hold(nil), h.holds...)
}

// A command of r: lines alone, as the server's automatic reset, goes at
// once while the duty cycle is used up and few slots are free, and no
// hold is reported for it.
func TestQueueResetsPassTheHolds(t *testing.T) {
	var rec holdRecorder
	srv, q, _ := setup(t, Options{DutyWait: time.Minute, SlotWait: time.Minute, OnHold: rec.note})
	lines := cubewatch.Lines(srv)
	srv.Duty = 0x64 // 100 %
	srv.SetFreeSlots(2)
	m := roomSetpoint(t)
	// The first radio command learns the budget: 100 %, 2 slots free.
	q.Enqueue(Command{Lines: []cube.Message{m}}).Wait(context.Background())
	reset := cube.CmdResetError(0x0a010d)
	ctx, stop := context.WithTimeout(context.Background(), testkit.Scale(5*time.Second))
	defer stop()
	res := q.Enqueue(Command{Key: "error-reset:0a010d", Priority: PriorityLow, Lines: []cube.Message{reset}}).Wait(ctx)
	if res.Err != nil || res.Discarded {
		t.Fatalf("result %+v", res)
	}
	if h := rec.list(); len(h) != 0 {
		t.Fatalf("holds %+v, want none for r: lines alone", h)
	}
	sameSent(t, lines, []string{m.String(), reset.String()})
}

// A command with an s: line waits for free slots as before, also where
// it holds an r: too.
func TestQueueHoldsAResetWithARadiogram(t *testing.T) {
	var rec holdRecorder
	srv, q, _ := setup(t, Options{SlotWait: 200 * time.Millisecond, OnHold: rec.note})
	lines := cubewatch.Lines(srv)
	srv.SetFreeSlots(2)
	m := roomSetpoint(t)
	// The first radio command learns the budget: 2 slots free.
	q.Enqueue(Command{Lines: []cube.Message{m}}).Wait(context.Background())
	reset := cube.CmdResetError(0x0a010d)
	start := time.Now()
	if res := q.Enqueue(Command{Lines: []cube.Message{reset, m}}).Wait(context.Background()); res.Err != nil {
		t.Fatal(res.Err)
	}
	// Built by hand, not through Scale: a lower bound against the SlotWait of
	// 200 ms that the test gives the queue, so a slow runner can only make d
	// longer.
	if d := time.Since(start); d < 190*time.Millisecond {
		t.Fatalf("did not hold: %s", d)
	}
	if h := rec.list(); len(h) != 1 || h[0].Reason != HoldMemorySlots || h[0].FreeSlots != 2 {
		t.Fatalf("holds %+v, want one for the memory slots", h)
	}
	sameSent(t, lines, []string{m.String(), reset.String(), m.String()})
}

// A command of a z: line, a wakeup on demand, waits for the holds as a
// radiogram does (AP ClockWakeup v1.1, Block 2): at a full duty cycle
// until the budget is read again, and while few memory slots are free;
// the Cube's A: is its reply.
func TestQueueHoldsAWakeupLine(t *testing.T) {
	wake := cube.CmdWakeup(0x1e, cube.WakeupDevice, "0a010d")
	cases := []struct {
		name   string
		opts   Options
		limit  func(srv *fakecube.Server)
		freed  func(srv *fakecube.Server)
		reason string
		least  time.Duration
	}{
		{"duty cycle", Options{DutyWait: 100 * time.Millisecond}, func(srv *fakecube.Server) { srv.Duty = 0x64 }, func(srv *fakecube.Server) { srv.Duty = 0 },
			HoldDutyCycle, 90 * time.Millisecond},
		{"memory slots", Options{SlotWait: 200 * time.Millisecond}, func(srv *fakecube.Server) { srv.SetFreeSlots(2) }, func(*fakecube.Server) {},
			HoldMemorySlots, 190 * time.Millisecond},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var rec holdRecorder
			tc.opts.OnHold = rec.note
			srv, q, _ := setup(t, tc.opts)
			lines := cubewatch.Lines(srv)
			tc.limit(srv)
			m := roomSetpoint(t)
			// The first radio command learns the budget the limit set.
			q.Enqueue(Command{Lines: []cube.Message{m}}).Wait(context.Background())
			tc.freed(srv)
			start := time.Now()
			res := q.Enqueue(Command{Lines: []cube.Message{wake}}).Wait(context.Background())
			if res.Err != nil || len(res.Replies) != 1 || res.Replies[0].Type != 'A' {
				t.Fatalf("result %+v", res)
			}
			if d := time.Since(start); d < tc.least {
				t.Fatalf("did not hold: %s", d)
			}
			if h := rec.list(); len(h) != 1 || h[0].Reason != tc.reason {
				t.Fatalf("holds %+v, want one for the %s", h, tc.name)
			}
			// the duty cycle's reconnect, which reads the budget again, its q: left out
			if got := cubewatch.Strings(lines.Since(0, cubewatch.Except('l', 'q'))); strings.Join(got, " ") != m.String()+" "+wake.String() {
				t.Fatalf("sent %v, want %v and %v", got, m, wake)
			}
		})
	}
}

// A command with radio traffic of its own, a v: that sets the Cube's
// clock and makes it push the time to its devices (AP ClockWakeup v1.1,
// Block 3), waits for the budget's holds as a radiogram does and for
// nothing more (v1.2, ClockWakeup.D16-A): at a duty cycle of 80 % it goes at
// once, however much its push may cost; at 95 % or more it waits until the
// budget read again has fallen, and while few memory slots are free. Its
// lines are stamped once the holds have let it pass, so the line sent is
// the stamp's; one no longer wanted after a wait of the hold is dropped,
// nothing sent.
func TestQueueHoldsARadioCommandAsARadiogram(t *testing.T) {
	zone := []cube.TimeZoneRule{{Name: "CET", Month: 10, Hour: 3, OffsetSeconds: 3600}, {Name: "CEST", Month: 3, Hour: 2, OffsetSeconds: 7200}}
	clock := func(t *testing.T, at time.Time) cube.Message {
		t.Helper()
		m, err := cube.CmdSetTime(zone[0], zone[1], at)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	enqueued, stamped := clock(t, time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)), clock(t, time.Date(2026, 11, 27, 10, 5, 0, 0, time.UTC))
	cases := []struct {
		name   string
		duty   int    // the duty cycle the first command's answer reports
		free   int    // the free slots it reports, 0 for the fake's own
		wanted bool   // what Wanted says once a hold came
		held   string // the hold's reason, "" for none
		sent   bool   // the stamped line goes
	}{
		{"at 80 % at once", 0x50, 0, true, "", true},
		{"held at 95 %", 0x5f, 0, true, HoldDutyCycle, true},
		{"held at 100 %", 0x64, 0, true, HoldDutyCycle, true},
		{"held for memory slots", 0, 2, true, HoldMemorySlots, true},
		{"no longer wanted", 0x5f, 0, false, HoldDutyCycle, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var rec holdRecorder
			var wanted atomic.Bool
			wanted.Store(true)
			srv, q, _ := setup(t, Options{DutyWait: 100 * time.Millisecond, SlotWait: 100 * time.Millisecond, OnHold: func(h Hold) {
				rec.note(h)
				wanted.Store(tc.wanted)
			}})
			lines := cubewatch.Lines(srv)
			srv.Duty = tc.duty
			if tc.free > 0 {
				srv.SetFreeSlots(tc.free)
			}
			m := roomSetpoint(t)
			// The first radio command learns the budget. The duty cycle's
			// reconnect then reads the greeting's, 0 %.
			q.Enqueue(Command{Lines: []cube.Message{m}}).Wait(context.Background())
			start := time.Now()
			res := q.Enqueue(Command{Key: "clock", Lines: []cube.Message{enqueued}, Radio: true, Wanted: wanted.Load,
				Stamp: func() ([]cube.Message, error) { return []cube.Message{stamped}, nil }}).Wait(context.Background())
			want := []string{m.String()}
			switch {
			case !tc.sent:
				if !errors.Is(res.Err, ErrUnwanted) {
					t.Fatalf("result %+v, want it dropped", res)
				}
			case res.Err != nil || len(res.Replies) != 1 || res.Replies[0].Type != 'A':
				t.Fatalf("result %+v", res)
			default:
				want = append(want, stamped.String())
			}
			h := rec.list()
			switch tc.held {
			case "":
				if len(h) != 0 {
					t.Fatalf("holds %+v, want none", h)
				}
			case HoldDutyCycle:
				if len(h) != 1 || h[0].Reason != HoldDutyCycle || h[0].DutyPct != tc.duty {
					t.Fatalf("holds %+v, want one for the duty cycle at %d %%", h, tc.duty)
				}
			default:
				if len(h) != 1 || h[0].Reason != HoldMemorySlots || h[0].FreeSlots != tc.free {
					t.Fatalf("holds %+v, want one for %d free slots", h, tc.free)
				}
			}
			// Built by hand, not through Scale: a lower bound against the
			// SlotWait and DutyWait of 100 ms that the table gives the queue,
			// so a slow runner can only make d longer.
			if d := time.Since(start); tc.held != "" && d < 90*time.Millisecond {
				t.Fatalf("did not hold: %s", d)
			}
			// the duty cycle's reconnect, which reads the budget again, its q: left out
			if got := cubewatch.Strings(lines.Since(0, cubewatch.Except('l', 'q'))); strings.Join(got, " ") != strings.Join(want, " ") {
				t.Fatalf("sent %v, want %v", got, want)
			}
		})
	}
}

// A command whose Wanted says no once the hold has let it pass is
// dropped with ErrUnwanted, nothing sent: Wanted is asked after the
// hold, as for an automatic correction that a newer command made moot
// while it waited (AP RadioHealth v1.3, Block 8). One it wants goes.
func TestQueueDropsAnUnwantedCommand(t *testing.T) {
	var wanted atomic.Bool
	var asked atomic.Int32
	var once sync.Once
	srv, q, _ := setup(t, Options{SlotWait: 100 * time.Millisecond, OnHold: func(Hold) { once.Do(func() { wanted.Store(false) }) }})
	lines := cubewatch.Lines(srv)
	srv.SetFreeSlots(2)
	m := roomSetpoint(t)
	// The first radio command learns the budget: 2 slots free.
	q.Enqueue(Command{Lines: []cube.Message{m}}).Wait(context.Background())
	wanted.Store(true)
	still := func() bool { asked.Add(1); return wanted.Load() }
	res := q.Enqueue(Command{Priority: PriorityLow, Lines: []cube.Message{m}, Wanted: still}).Wait(context.Background())
	if !errors.Is(res.Err, ErrUnwanted) || asked.Load() != 1 {
		t.Fatalf("result %+v, asked %d times", res, asked.Load())
	}
	sameSent(t, lines, []string{m.String()})

	wanted.Store(true)
	if res := q.Enqueue(Command{Priority: PriorityLow, Lines: []cube.Message{m}, Wanted: still}).Wait(context.Background()); res.Err != nil {
		t.Fatalf("a wanted command: %+v", res)
	}
	sameSent(t, lines, []string{m.String(), m.String()})
}
