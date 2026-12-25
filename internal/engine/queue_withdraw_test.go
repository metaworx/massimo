// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// Commands withdrawn while the queue holds them (AP ConfigWrites v1.0,
// D1-A).

// A command withdrawn while it is held for free memory slots is never
// sent and counts as neither waiting nor running; the budget is read
// again after its hold, so that the next command is not held for the old
// numbers.
func TestQueueWithdrawsAHeldCommand(t *testing.T) {
	var rec holdRecorder
	srv, q, _ := setup(t, Options{SlotWait: 300 * time.Millisecond, OnHold: rec.note})
	lines := cubewatch.Lines(srv)
	srv.SetFreeSlots(2)
	m := roomSetpoint(t)
	// The first radio command learns the budget: 2 slots free.
	q.Enqueue(Command{Lines: []cube.Message{m}}).Wait(context.Background())
	held := q.Enqueue(Command{Key: "held", Lines: []cube.Message{m}})
	testkit.Eventually(t, "the hold", func() bool { return len(rec.list()) == 1 })
	srv.SetFreeSlots(40) // free again, which only a new greeting or an answer says
	why := errors.New("withdrawn")
	if !q.Withdraw(held, why) {
		t.Fatal("a held command was not withdrawn")
	}
	if q.Pending(func(c Command) bool { return c.Key == "held" }) {
		t.Fatal("the withdrawn command still counts as waiting or running")
	}
	if res := held.Wait(context.Background()); !errors.Is(res.Err, why) {
		t.Fatalf("its result: %+v", res)
	}
	if q.Withdraw(held, why) {
		t.Fatal("withdrawn twice")
	}
	if res := q.Enqueue(Command{Lines: []cube.Message{m}}).Wait(context.Background()); res.Err != nil {
		t.Fatalf("the next command: %+v", res)
	}
	if h := rec.list(); len(h) != 1 {
		t.Fatalf("holds %+v, want the withdrawn command's alone", h)
	}
	if n := lines.Count(0, cubewatch.Type('s')); n != 2 {
		t.Fatalf("%d radiograms sent, want the first and the last", n)
	}
}

// A command the queue has begun to send is not withdrawn, and its ticket
// gets the Cube's result.
func TestQueueKeepsACommandBeingSent(t *testing.T) {
	srv, q, _ := setup(t, Options{})
	lines := cubewatch.Lines(srv)
	srv.DiscardIf = func(m cube.Message) bool {
		if m.Type == 's' {
			time.Sleep(testkit.Scale(300 * time.Millisecond)) // the Cube answers late
		}
		return false
	}
	from := lines.Mark()
	sent := q.Enqueue(Command{Lines: []cube.Message{roomSetpoint(t)}})
	lines.Await(t, from, "the radiogram", cubewatch.Type('s'))
	if q.Withdraw(sent, errors.New("withdrawn")) {
		t.Fatal("a command being sent was withdrawn")
	}
	if res := sent.Wait(context.Background()); res.Err != nil {
		t.Fatalf("its result: %+v", res)
	}
}
