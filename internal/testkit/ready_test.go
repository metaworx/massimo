// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"strings"
	"testing"
	"time"
)

// greeter is a client whose first greeting comes when ready is closed.
type greeter struct {
	ready chan struct{}
	lost  bool
}

func (g *greeter) Ready() <-chan struct{} { return g.ready }
func (g *greeter) Address() string        { return "127.0.0.1:62910" }
func (g *greeter) Connected() bool        { return false }
func (g *greeter) Lost() bool             { return g.lost }

// Ready returns at the first greeting, and fails as the four copies it
// replaced did - the time it waited, its scale, and the greeting it
// waited for - and says more: the Cube's address and where the client
// stood.
func TestReady(t *testing.T) {
	t.Parallel()
	g := &greeter{ready: make(chan struct{})}
	close(g.ready)
	if failed := FailureOf(t, func(tb testing.TB) { Ready(tb, g) }); failed != "" {
		t.Errorf("a greeted client: failure %q", failed)
	}
	never := &greeter{ready: make(chan struct{}), lost: true}
	failed := FailureOf(t, func(tb testing.TB) { Ready(tb, never, For(time.Millisecond)) })
	old := TimedOut(Scale(time.Millisecond)) + " waiting for the client's first greeting"
	if want := old + " from 127.0.0.1:62910: connected false, lost true"; failed != want {
		t.Errorf("failure %q, want %q", failed, want)
	}
	if !strings.HasPrefix(failed, "timed out after ") {
		t.Errorf("failure %q does not begin as TimedOut does", failed)
	}
}
