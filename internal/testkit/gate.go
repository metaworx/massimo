// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"sync"
	"testing"
)

// A Gate holds what passes it while a test holds it, until the test lets
// it go: for a wait of the product's that only time would end, such as
// the command queue's hold for free memory slots, which a test has to
// act within. The product's hook for the tests calls Pass; the test
// holds the gate before the moment, waits until something waits at it
// (Held), acts, and lets it go. A Gate's zero value is open.
// docs/testing.md, "A write's deadline".
type Gate struct {
	mu      sync.Mutex
	shut    chan struct{} // closed as the gate opens; nil while it is open
	holds   int           // the holds not let go yet
	waiting int           // the callers of Pass that wait now
}

// Pass returns at once while the gate is open; while it is held, it
// waits until the gate opens.
func (g *Gate) Pass() {
	g.mu.Lock()
	shut := g.shut
	if shut == nil {
		g.mu.Unlock()
		return
	}
	g.waiting++
	g.mu.Unlock()
	<-shut
	g.mu.Lock()
	g.waiting--
	g.mu.Unlock()
}

// Hold holds the gate until release, which opens it and lets go what
// waits at it. Holds nest, and only the last release opens the gate; a
// second call of one release does nothing, as one after Open does, so
// t.Cleanup(release) beside the test's own call is safe.
func (g *Gate) Hold() (release func()) {
	g.mu.Lock()
	if g.shut == nil {
		g.shut = make(chan struct{})
	}
	g.holds++
	shut := g.shut
	g.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			g.mu.Lock()
			defer g.mu.Unlock()
			if g.shut != shut {
				return // opened already (Open)
			}
			if g.holds--; g.holds == 0 {
				g.openLocked()
			}
		})
	}
}

// Open opens the gate whatever holds it, and lets go what waits at it:
// for a stop, which what waits at the gate would otherwise hold up.
func (g *Gate) Open() {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.shut != nil {
		g.openLocked()
	}
}

// openLocked opens the held gate; g.mu is held.
func (g *Gate) openLocked() {
	close(g.shut)
	g.shut, g.holds = nil, 0
}

// Waiting reports how many callers of Pass wait at the gate now.
func (g *Gate) Waiting() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.waiting
}

// Held waits until something waits at the gate, what naming it as the
// failure will read, as Eventually does.
func (g *Gate) Held(t testing.TB, what string, opts ...Option) {
	t.Helper()
	Eventually(t, what, func() bool { return g.Waiting() > 0 }, opts...)
}
