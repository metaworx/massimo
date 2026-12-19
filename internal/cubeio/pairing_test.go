// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cubeio

import (
	"context"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// A pairing whose n: is still queued when its caller gives up is taken
// out of the queue: the n: is never sent, so no inclusion runs on the
// Cube that the client counts as ended.
func TestTimedOutPairingIsWithdrawn(t *testing.T) {
	srv, addr := cubewatch.Start(t, func(fc *fakecube.Server) { fc.Duty = 100 })
	lines := cubewatch.Lines(srv)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// The duty cycle "resets" as a command waits for it: the queue reads
	// the budget again, from the greeting. The test holds that hold at
	// its start until the pairing has given up (testkit.Gate): a hold of
	// its own length would end, on a loaded host, before the pairing.
	var gate testkit.Gate
	c := cubelan.New(cubelan.Options{Addr: addr})
	q := engine.NewQueue(c, engine.Options{Gap: time.Millisecond, DutyWait: time.Millisecond, OnHold: func(engine.Hold) { gate.Pass() }})
	go c.Run(ctx)
	go q.Run(ctx)
	testkit.Ready(t, c)
	w := Writer{Client: c, Queue: q}
	radio := cube.Message{Type: 's', Data: "AARAAAAACgENBms="}
	// The first radio command reports the duty cycle exhausted; the
	// second waits for the reset and holds the queue.
	if res := w.Do(ctx, engine.Command{Lines: []cube.Message{radio}}); res.Err != nil {
		t.Fatal(res.Err)
	}
	release := gate.Hold()
	defer release() // before the cancel, so that the queue's goroutine ends
	held := q.Enqueue(engine.Command{Lines: []cube.Message{radio}})
	gate.Held(t, "the second command's hold")
	// Built by hand, not through Scale: the caller gives up behind the held
	// command, a context the product waits out, so a slower run gives the same
	// result.
	pctx, stop := context.WithTimeout(ctx, 200*time.Millisecond)
	defer stop()
	if _, _, err := w.StartPairing(pctx, time.Minute); err == nil {
		t.Fatal("a pairing behind a held queue started")
	}
	if c.Inclusion().Active {
		t.Fatal("the client counts a withdrawn pairing as running")
	}
	// The queue moves on once the held command is sent.
	release()
	if res := held.Wait(ctx); res.Err != nil {
		t.Fatal(res.Err)
	}
	// The n: was queued high: a command queued low after it goes after
	// it, and its line is the end.
	next := lines.Mark()
	q.Enqueue(engine.Command{Priority: engine.PriorityLow, Lines: []cube.Message{cube.CmdGetNTP}})
	lines.Never(t, 0, "the n: of the pairing given up at the Cube", cubewatch.Type('n'), lines.Seen(next, cubewatch.Type('f')))
}

// StartPairing refuses a time under a second, or longer than a Cube
// keeps the mode (cube.MaxInclusion), before it marks anything.
func TestStartPairingRange(t *testing.T) {
	for _, d := range []time.Duration{0, 999 * time.Millisecond, MaxPairingTime + time.Second, 300 * time.Second} {
		if _, _, err := (Writer{}).StartPairing(context.Background(), d); err == nil {
			t.Errorf("%s: no error", d)
		}
	}
}
