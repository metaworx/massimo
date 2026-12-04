// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cubelan

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// pollEndReply is the reply timeout of the tests of a connection that
// ends while a poll waits for its reply: the client's default, which a
// poll the end did not cut short waits out before the client dials
// again. The tests check that each step takes less than half of it
// from the end, since the poll began before the end.
const pollEndReply = 10 * time.Second

// pollEndBound is how long a step after the end may take: half the
// reply timeout, which a poll that waited out its reply timeout, begun
// before the end, could not keep to.
const pollEndBound = pollEndReply / 2

// pollWaitingFake starts a fake Cube and a client of it that polls
// often, and returns once the fake is silent and the client's poll waits
// for its L reply: the session loop is in the poll as the connection
// ends.
func pollWaitingFake(t *testing.T, ctx context.Context) (*fakecube.Server, *Client) {
	t.Helper()
	srv, addr := startFake(t)
	c := New(Options{Addr: addr, PollInterval: 50 * time.Millisecond, ReplyTimeout: pollEndReply, Backoff: 10 * time.Millisecond})
	go c.Run(ctx)
	testkit.Ready(t, c)
	srv.SetSilent(true)
	testkit.Eventually(t, "a poll waiting for its reply", func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.pending != nil && c.pending.want == 'L'
	})
	return srv, c
}

// redialed waits until the client has made a connection to srv after
// its n-th, and makes srv speak again then, so that its greeting comes
// on the new connection alone, the old one closed before it was made.
func redialed(t *testing.T, srv *fakecube.Server, n int, start time.Time) {
	t.Helper()
	testkit.Eventually(t, "the next connection", func() bool { return srv.Connections() > n })
	if d := time.Since(start); d >= pollEndBound {
		t.Errorf("the client dialled again %s after the end, not within %s: the poll's reply timeout of %s waited out", d.Round(time.Millisecond), pollEndBound, pollEndReply)
	}
	srv.SetSilent(false)
}

// A Cube that closes the connection while a poll waits for its reply is
// dialled again at once: the end of the connection ends the poll, which
// waits out its reply timeout no more (AP SteadyTests, Block 42).
func TestACloseDuringAPollRedialsAtOnce(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv, c := pollWaitingFake(t, ctx)
	n := srv.Connections()
	start := time.Now()
	srv.Drop()
	redialed(t, srv, n, start)
	changedUntil(t, c, "the greeting after the close", c.Connected)
}

// A Reconnect while a poll waits for its reply returns once the new
// connection's greeting is read, and waits for no reply timeout.
func TestAReconnectDuringAPollRedialsAtOnce(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv, c := pollWaitingFake(t, ctx)
	n := srv.Connections()
	start := time.Now()
	done := make(chan error, 1)
	go func() { done <- c.Reconnect(ctx) }()
	redialed(t, srv, n, start)
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Reconnect: %v", err)
		}
	case <-time.After(testkit.Scale(testkit.Wait)):
		t.Fatalf("%s waiting for Reconnect to return", testkit.TimedOut(testkit.Scale(testkit.Wait)))
	}
	if !c.Connected() {
		t.Error("not connected after the Reconnect returned")
	}
}

// A command waiting for its turn behind a poll as the connection ends
// fails with ErrNotConnected at once, and is written nowhere.
func TestASendBehindAPollFailsAtTheEnd(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	srv, c := pollWaitingFake(t, ctx)
	lines := cubewatch.Lines(srv)
	second := sendAsync(ctx, c, cube.CmdGetNTP)
	// The Send waits for the turn the poll holds; a moment for it to get
	// there, which the test cannot see, and which the check below does
	// not need: a Send that comes after the end fails the same way.
	time.Sleep(20 * time.Millisecond)
	start := time.Now()
	srv.Drop()
	if s := outcome(t, "the Send behind the poll", second); !errors.Is(s.err, ErrNotConnected) {
		t.Errorf("Send: %v %v, want ErrNotConnected", s.reply, s.err)
	}
	if d := time.Since(start); d >= pollEndBound {
		t.Errorf("Send failed %s after the end, not within %s: the poll's reply timeout of %s waited out", d.Round(time.Millisecond), pollEndBound, pollEndReply)
	}
	lines.HasNot(t, 0, "an f: of the Send behind the poll", cubewatch.Type('f'))
}
