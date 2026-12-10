// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"fmt"
	"sync/atomic"
	"testing"
	"time"
)

// passing calls g.Pass in a goroutine of its own, and returns a flag set
// once it has returned.
func passing(g *Gate) *atomic.Bool {
	var done atomic.Bool
	go func() { g.Pass(); done.Store(true) }()
	return &done
}

// held reports whether g is held.
func held(g *Gate) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.shut != nil
}

// An open gate lets Pass through at once; a held one keeps it until the
// release, and Held waits until it waits there.
func TestGate(t *testing.T) {
	var g Gate
	g.Pass() // open: it returns at once, or the test hangs
	release := g.Hold()
	done := passing(&g)
	g.Held(t, "the pass at the gate")
	if done.Load() {
		t.Fatal("passed a held gate")
	}
	release()
	Eventually(t, "the pass let go", done.Load)
	Eventually(t, "nothing at the gate", func() bool { return g.Waiting() == 0 })
	g.Pass() // open again
}

// Holds nest, and the gate opens at the last release; a release called
// twice does nothing, and nor does one of a hold that Open ended.
func TestGateHoldsNest(t *testing.T) {
	var g Gate
	first, second := g.Hold(), g.Hold()
	done := passing(&g)
	g.Held(t, "the pass at the gate")
	first()
	first()
	if !held(&g) || done.Load() {
		t.Fatal("open after the first of two releases")
	}
	second()
	Eventually(t, "the pass let go", done.Load)
	if held(&g) {
		t.Fatal("held after the last release")
	}

	stale := g.Hold()
	g.Open()
	if held(&g) {
		t.Fatal("held after Open")
	}
	fresh := g.Hold()
	stale()
	if !held(&g) {
		t.Fatal("a release from before Open opened a later hold")
	}
	fresh()
	if held(&g) {
		t.Fatal("held after its release")
	}
}

// Open lets go of everything that waits at the gate, whatever holds it.
func TestGateOpen(t *testing.T) {
	var g Gate
	g.Hold()
	g.Hold()
	a, b := passing(&g), passing(&g)
	Eventually(t, "two at the gate", func() bool { return g.Waiting() == 2 })
	g.Open()
	Eventually(t, "both let go", func() bool { return a.Load() && b.Load() })
}

// Held fails as Eventually does where nothing comes to wait at the gate.
func TestGateHeldFails(t *testing.T) {
	var g Gate
	g.Hold()
	f := FailureOf(t, func(tb testing.TB) { g.Held(tb, "a hold", For(20*time.Millisecond), Every(time.Millisecond)) })
	if want := fmt.Sprintf("%s waiting for a hold", TimedOut(Scale(20*time.Millisecond))); f != want {
		t.Errorf("%q, want %q", f, want)
	}
}
