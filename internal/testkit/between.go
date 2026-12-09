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

// DayBetween fails the test unless day, a date as YYYY-MM-DD that the
// product took from its clock, is the day of a moment from before to
// after, read around the action, in before's time zone: before.UTC() for a
// product that writes the date in UTC. A date compared with time.Now() at
// the check differs from the product's where midnight came between. Like
// t.Fatal, DayBetween is called from the test's own goroutine.
func DayBetween(t testing.TB, what, day string, before, after time.Time) {
	t.Helper()
	zone := before.Location()
	got, err := time.ParseInLocation(time.DateOnly, day, zone)
	if err != nil {
		t.Fatalf("%s: %v", what, err)
		return
	}
	y, m, d := before.Date()
	Between(t, what, got, time.Date(y, m, d, 0, 0, 0, 0, zone), after.In(zone), 0)
}
