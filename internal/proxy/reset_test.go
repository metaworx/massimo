// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package proxy

import (
	"net"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
)

// A client's a: passes only where Reset lets it, which is told whether
// the Cube answered A:; a proxy without a Reset passes none.
func TestProxyPassesAFactoryResetOnlyWhereResetLetsIt(t *testing.T) {
	fc, p, _, ctx := setup(t)
	allow := make(chan bool, 1)
	accepted := make(chan bool, 1)
	allow <- false
	p.opts.Reset = func(string) (*Reset, string) {
		if !<-allow {
			return nil, ResetWaiting
		}
		return &Reset{Wanted: func() bool { return true },
			Done: func(res engine.Result) { accepted <- res.Err == nil && len(res.Replies) == 1 }}, ""
	}
	events := proxyEvents(p)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go p.ServeTCP(ctx, ln)
	conn, r := greetedClient(t, p, ln)
	got := resetsAt(fc)

	send(t, conn, cube.Message{Type: 'a'})
	passedOn(t, conn, r)
	events.Await(t, 0, "the refusal", func(e Event) bool { return e.Kind == EventResetRefused && e.Summary["why"] == ResetWaiting })
	if n := got(); n != 0 {
		t.Fatalf("a refused a: reached the Cube %d times", n)
	}

	allow <- true
	if m := sendLine(t, conn, r, cube.Message{Type: 'a'}); m.Type != 'A' {
		t.Fatalf("a: answered %s", m)
	}
	testkit.Eventually(t, "the outcome", func() bool { return len(accepted) == 1 })
	if !<-accepted {
		t.Error("the Cube's A: was not reported")
	}

	if n := got(); n != 1 {
		t.Fatalf("the Cube got %d a:, want the allowed one alone", n)
	}
}

// A proxy without a Reset passes no a: on.
func TestProxyWithoutResetPassesNoFactoryReset(t *testing.T) {
	fc, p, _, ctx := setup(t)
	got := resetsAt(fc)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go p.ServeTCP(ctx, ln)
	conn, r := greetedClient(t, p, ln)
	send(t, conn, cube.Message{Type: 'a'})
	passedOn(t, conn, r)
	if n := got(); n != 0 {
		t.Fatalf("the Cube got %d a:", n)
	}
}

// An a: that was sent is done with when the queue is, however long the
// client's reply timeout has been over: until then no second one may go.
func TestProxyResetDoneOnlyWithTheQueue(t *testing.T) {
	fc, p, _, ctx := setup(t)
	p.opts.ReplyTimeout = testkit.Scale(300 * time.Millisecond)
	got := resetsAt(fc)
	done := make(chan engine.Result, 1)
	p.opts.Reset = func(string) (*Reset, string) {
		return &Reset{Wanted: func() bool { return true }, Done: func(res engine.Result) { done <- res }}, ""
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go p.ServeTCP(ctx, ln)
	conn, r := greetedClient(t, p, ln)
	fc.SetSilent(true)
	t.Cleanup(func() { fc.SetSilent(false) })
	send(t, conn, cube.Message{Type: 'a'})
	testkit.Eventually(t, "the a: at the Cube", func() bool { return got() == 1 })
	select {
	case res := <-done:
		t.Fatalf("done while the Cube had not answered: %v", res.Err)
	case <-time.After(testkit.Scale(time.Second)):
	}
	fc.SetSilent(false)
	if res := <-done; res.Err != nil || len(res.Replies) != 1 {
		t.Fatalf("the late answer: %v %v", res.Err, res.Replies)
	}
	if m := readLine(t, r); m.Type != 'A' {
		t.Fatalf("the client read %s", m)
	}
}

// resetsAt counts the a: lines fc has received.
func resetsAt(fc *fakecube.Server) func() int {
	return func() int {
		n := 0
		for _, m := range fc.Received() {
			if m.Type == 'a' {
				n++
			}
		}
		return n
	}
}
