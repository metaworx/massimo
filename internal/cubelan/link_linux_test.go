// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cubelan

import (
	"context"
	"log/slog"
	"net"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/testkit"
)

// The fake's refusal is the kernel's (Linux): a refused client's dial
// times out, as against a Cube. These tests dial with a short timeout.

// singleFake starts a fake Cube that serves one client at a time.
func singleFake(t *testing.T) (*fakecube.Server, string) {
	t.Helper()
	g, err := fakecube.LoadGreeting(fixture)
	if err != nil {
		t.Fatal(err)
	}
	srv := &fakecube.Server{Greeting: g, SingleClient: true, HoldDead: time.Hour}
	addr, err := srv.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { srv.Close() })
	return srv, addr
}

// quickDial dials with a timeout short enough for a test.
func quickDial(ctx context.Context, addr string) (net.Conn, error) {
	d := net.Dialer{Timeout: 150 * time.Millisecond}
	return d.DialContext(ctx, "tcp", addr)
}

// After an outage longer than the hold, the Cube still holds serve's
// old connection: dials time out while discovery hears the Cube, which
// is stale, logged once; once the Cube lets go the client connects and
// the link is connected again.
func TestAStaleCubeAfterTheHold(t *testing.T) {
	t.Parallel()
	srv, addr := singleFake(t)
	logger, logs := testkit.LogWatch(slog.LevelDebug)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, PollInterval: testkit.QuickPollInterval, ReplyTimeout: testkit.QuickReplyTimeout, Backoff: 10 * time.Millisecond,
		Hold: testkit.Scale(200 * time.Millisecond), Logger: logger, Dialer: quickDial})
	go c.Run(ctx)
	testkit.Eventually(t, "first greeting", c.Connected)
	if l := c.Link(); l.State != LinkConnected {
		t.Fatalf("link %+v, want connected", l)
	}

	// The hold is a window the wait must catch, scaled; its link is
	// checked as the wait saw it, since a read after it may come once
	// the hold is over.
	srv.SetSilent(true)
	var held Link
	testkit.Eventually(t, "the hold", func() bool { held = c.Link(); return held.State == LinkHeld })
	if held.Since.IsZero() || !held.Until.After(held.Since) {
		t.Errorf("held link %+v: want since and until", held)
	}
	testkit.Eventually(t, "the dead session", srv.HeldDead)
	srv.SetSilent(false) // the network is back, the Cube still holds the session
	logs.AwaitN(t, 0, "two dials timed out", 2, attemptFailed)
	if l := c.Link(); l.State != LinkOffline {
		t.Errorf("link %+v before discovery heard the Cube, want offline", l)
	}
	c.Heard()
	if l := c.Link(); l.State != LinkStale || l.Since.IsZero() {
		t.Fatalf("link %+v, want stale", l)
	}
	c.Heard()
	if n := logs.Count(0, testkit.MsgAt(slog.LevelWarn, "cube holds serve's old connection")); n != 1 {
		t.Errorf("%d stale lines, want 1", n)
	}

	srv.Release()
	testkit.Eventually(t, "the connection after the release", func() bool { return c.Link().State == LinkConnected })
	// The line follows the state, written right after the greeting.
	logs.Await(t, 0, "the line of the refusal's end", testkit.MsgAt(slog.LevelInfo, "cube no longer refuses"))
}

// A Cube that another client holds, with no connection of serve's left
// behind, is busy.
func TestABusyCube(t *testing.T) {
	t.Parallel()
	srv, addr := singleFake(t)
	other, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	testkit.Eventually(t, "the other client served", func() bool { return srv.Connections() == 1 })

	logger, logs := testkit.LogWatch(slog.LevelDebug)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, PollInterval: time.Minute, Backoff: 10 * time.Millisecond, Logger: logger, Dialer: quickDial})
	go c.Run(ctx)
	// The first timeout is the loss, the second an attempt: a refusal
	// takes two (refusedAfter), and the third is 170 ms and more away.
	logs.Await(t, 0, "the first dial timed out", connLost)
	logs.Await(t, 0, "the second dial timed out", attemptFailed)
	if l := c.Link(); l.State != LinkOffline {
		t.Errorf("link %+v before discovery heard the Cube, want offline", l)
	}
	c.Heard()
	if l := c.Link(); l.State != LinkBusy || l.Since.IsZero() {
		t.Fatalf("link %+v after two timed out dials, want busy", l)
	}
	c.Heard()
	if n := logs.Count(0, testkit.MsgAt(slog.LevelWarn, "cube busy with another client")); n != 1 {
		t.Errorf("%d busy lines, want 1", n)
	}

	other.Close()
	testkit.Eventually(t, "the connection once the other left", func() bool { return c.Link().State == LinkConnected })
}
