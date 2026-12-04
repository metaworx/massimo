// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"testing"
	"time"
)

// Between fails the test unless got, a time the product set d after a
// moment of its own, lies from before+d to after+d: before and after are
// the times the test read around that moment, before the action that
// leads to it and after it has seen it happen. A d of 0 checks the moment
// itself. Unlike a margin around time.Now() at the check, the bounds hold
// however long the runner pauses between the action and the check.
//
// A time that went through the store or a format loses its finer part,
// and the test truncates before to it: before.Truncate(time.Millisecond)
// for a time the store wrote. Like
// t.Fatal, Between is called from the test's own goroutine.
func Between(t testing.TB, what string, got, before, after time.Time, d time.Duration) {
	t.Helper()
	from, to := before.Add(d), after.Add(d)
	if got.Before(from) || got.After(to) {
		t.Fatalf("%s at %v, want from %v to %v: %v after a moment from %v to %v",
			what, got, from, to, d, before, after)
	}
}
