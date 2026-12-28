// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import "testing"

// Cleanup registers f to run at the end of t, as t.Cleanup does, in the
// same order among the test's cleanups, and lets go of f as it runs: what
// f captured is the garbage collector's once f has returned.
//
// It is for a cleanup that holds something big, a store or a server. The
// testing package pops a cleanup off the test's list by cutting the list
// short, and does not clear the entry: a finished test keeps the closure
// of every cleanup it ran, and so what each closure captured, and the
// test binary's root test keeps every finished parallel test until the
// binary ends. A store's event buffer of half a megabyte per test is what
// the armv6 job held, 1500 times over, in a package of 1500 tests, until
// it ran out of memory. With Cleanup the closure the test keeps is a cell
// that f has left empty.
//
// f is taken out of its cell before it runs, so that a panic or a
// t.Fatal in f, which ends the goroutine, leaves nothing in it.
func Cleanup(t testing.TB, f func()) {
	t.Helper()
	c := &cleanup{f: f}
	t.Cleanup(c.run)
}

// cleanup is the cell of a Cleanup: the closure the test's list holds
// reaches f through it, and run empties it.
type cleanup struct {
	f func()
}

// run takes f out of the cell and calls it. The cleanups of a test run
// one after the other, in the test's goroutine, so the cell needs no lock.
func (c *cleanup) run() {
	f := c.f
	c.f = nil
	f()
}
