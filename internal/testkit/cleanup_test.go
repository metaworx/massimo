// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"runtime"
	"slices"
	"testing"
	"weak"
)

// Cleanup runs its function once at the end of the test, among the test's
// cleanups in the order t.Cleanup keeps: the last registered runs first.
func TestCleanupKeepsTheOrderOfCleanups(t *testing.T) {
	t.Parallel()
	var ran []string
	t.Run("inner", func(t *testing.T) {
		t.Cleanup(func() { ran = append(ran, "first, t.Cleanup") })
		Cleanup(t, func() { ran = append(ran, "second, Cleanup") })
		t.Cleanup(func() { ran = append(ran, "third, t.Cleanup") })
		Cleanup(t, func() { ran = append(ran, "fourth, Cleanup") })
		if len(ran) != 0 {
			t.Errorf("a cleanup ran before the test's end: %q", ran)
		}
	})
	want := []string{"fourth, Cleanup", "third, t.Cleanup", "second, Cleanup", "first, t.Cleanup"}
	if !slices.Equal(ran, want) {
		t.Errorf("the cleanups ran as %q, want %q", ran, want)
	}
}

// What the function captured is what it gets: the cell hands it over
// whole.
func TestCleanupGetsWhatItCaptured(t *testing.T) {
	t.Parallel()
	var got string
	t.Run("inner", func(t *testing.T) {
		v := "the store"
		Cleanup(t, func() { got = v })
		v += ", opened"
	})
	if want := "the store, opened"; got != want {
		t.Errorf("the cleanup got %q, want %q", got, want)
	}
}

// The cell is empty before the function runs, so that a panic in it, or
// the Goexit of a t.Fatal, which ends the goroutine, leaves nothing in
// it, and the function is called once.
func TestCleanupEmptiesItsCellBeforeTheFunctionRuns(t *testing.T) {
	t.Parallel()
	t.Run("returns", func(t *testing.T) {
		c := &cleanup{}
		calls := 0
		c.f = func() {
			calls++
			if c.f != nil {
				t.Error("the cell still holds the function while it runs")
			}
		}
		c.run()
		if calls != 1 || c.f != nil {
			t.Errorf("after the run: %d calls, the cell empty %t; want 1 and true", calls, c.f == nil)
		}
	})
	t.Run("panics", func(t *testing.T) {
		c := &cleanup{f: func() { panic("the store did not close") }}
		func() {
			defer func() {
				if recover() == nil {
					t.Error("the panic did not reach the caller")
				}
			}()
			c.run()
		}()
		if c.f != nil {
			t.Error("the cell holds the function after a panic in it")
		}
	})
	t.Run("ends the goroutine", func(t *testing.T) {
		c := &cleanup{f: func() { runtime.Goexit() }} // what t.Fatal does
		done := make(chan struct{})
		go func() {
			defer close(done)
			c.run()
			t.Error("run returned after a Goexit in the function")
		}()
		<-done
		if c.f != nil {
			t.Error("the cell holds the function after a Goexit in it")
		}
	})
}

// heavy is what a test's cleanup holds that the test binary must not keep
// once the test has finished: its backing array is a page of memory.
type heavy struct{ page [1 << 16]byte }

// retained runs a test whose cleanup, registered by register, captures a
// heavy value, and reports whether that value is still alive once the test
// and its cleanups are over, with the finished test still held, as the root
// test holds a parallel one until the binary ends.
func retained(t *testing.T, register func(tb testing.TB, v *heavy)) bool {
	t.Helper()
	var finished *testing.T
	var w weak.Pointer[heavy]
	t.Run("inner", func(t *testing.T) {
		finished = t
		v := new(heavy)
		w = weak.Make(v)
		register(t, v)
	})
	runtime.GC()
	runtime.GC()
	runtime.KeepAlive(finished)
	return w.Value() != nil
}

// A finished test still held does not hold what a Cleanup's function
// captured. The test of t.Cleanup beside it says why the helper is there:
// the testing package pops a cleanup off the test's list without clearing
// its place, so that the finished test keeps the closure. Where a later
// Go release clears it, t.Cleanup holds nothing either, and Cleanup stays
// a safeguard.
func TestCleanupLetsGoOfWhatItCaptured(t *testing.T) {
	t.Parallel()
	if retained(t, func(tb testing.TB, v *heavy) {
		Cleanup(tb, func() { _ = v.page[0] })
	}) {
		t.Error("a finished test still holds what its Cleanup's function captured")
	}
	if !retained(t, func(tb testing.TB, v *heavy) {
		tb.Cleanup(func() { _ = v.page[0] })
	}) {
		t.Log("this Go release clears the cleanups of a finished test: t.Cleanup holds nothing, and Cleanup is a safeguard only")
	}
}
