// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"testing"
	"time"
)

// Greeter is what Ready needs of a Cube client: cubelan's Client has it.
// It is an interface because the kit does not import the client, whose
// own tests use Ready too.
type Greeter interface {
	// Ready is closed after the first complete greeting.
	Ready() <-chan struct{}
	// Address is the Cube's address the client dials.
	Address() string
	// Connected says whether a greeted connection stands.
	Connected() bool
	// Lost says whether the client counts the Cube as lost.
	Lost() bool
}

// Ready waits for c's first complete greeting, Wait long, scaled, where
// no option says otherwise, and fails the test where it does not come:
// "timed out after 5s (…) waiting for the client's first greeting from
// <address>: connected false, lost false". It is the one wait for a
// client the test has just started; a later connection is waited for
// through the client's Changed. Like t.Fatal, it is called from the
// test's own goroutine.
func Ready(t testing.TB, c Greeter, opts ...Option) {
	t.Helper()
	w := newWait(opts)
	timer := time.NewTimer(w.d)
	defer timer.Stop()
	select {
	case <-c.Ready():
	case <-timer.C:
		t.Fatalf("%s waiting for the client's first greeting from %s: connected %v, lost %v",
			TimedOut(w.d), c.Address(), c.Connected(), c.Lost())
	}
}
