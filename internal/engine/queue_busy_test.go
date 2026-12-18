// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package engine

import (
	"context"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// A queue command sent while the connection's poll waits for a slow
// reply waits for it and is sent then, instead of failing with
// cubelan.ErrBusy (AP SendTurn).
func TestQueueCommandWaitsForAPollInFlight(t *testing.T) {
	greeting, err := fakecube.LoadGreeting(fixture)
	if err != nil {
		t.Fatal(err)
	}
	srv := &fakecube.Server{Greeting: greeting}
	addr, err := srv.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := cubelan.New(cubelan.Options{Addr: addr, PollInterval: 50 * time.Millisecond, ReplyTimeout: testkit.Scale(5 * time.Second)})
	go c.Run(ctx)
	select {
	case <-c.Ready():
	case <-time.After(testkit.Scale(5 * time.Second)):
		t.Fatal("client not ready")
	}
	q := NewQueue(c, Options{Gap: time.Millisecond})
	go q.Run(ctx)

	lines := cubewatch.Lines(srv)
	polls := lines.Mark()
	srv.SetSilent(true)
	lines.Await(t, polls, "a poll while the Cube is silent", cubewatch.Type('l'))

	// A setpoint, as a user's write: the poll's l: holds the line.
	m, err := cube.CmdSetTemperature(cube.Target{RFAddress: 0x0a010d, RoomID: 6, Room: true}, 19, cube.ModeManual, cube.Until{})
	if err != nil {
		t.Fatal(err)
	}
	ticket := q.Enqueue(Command{Lines: []cube.Message{m}})
	// No end to wait for: a command waiting for the line's turn writes
	// nothing, and the polls that find the line busy write nothing.
	select {
	case res := <-ticket.Done():
		t.Fatalf("the command ended while the poll waited for its reply: %v", res.Err)
	case <-time.After(150 * time.Millisecond):
	}
	if n := lines.Count(0, cubewatch.Type('s')); n != 0 {
		t.Fatalf("%d s: lines written while the poll waited for its reply", n)
	}

	srv.SetSilent(false)
	wctx, wcancel := context.WithTimeout(ctx, testkit.Scale(5*time.Second))
	defer wcancel()
	res := ticket.Wait(wctx)
	if res.Err != nil || len(res.Replies) != 1 || res.Replies[0].Type != 'S' {
		t.Fatalf("the command after the poll: %v %v", res.Replies, res.Err)
	}
	if n := lines.Count(0, cubewatch.Type('s')); n != 1 {
		t.Errorf("%d s: lines, want 1", n)
	}
}
