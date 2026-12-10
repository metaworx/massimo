// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"strings"
	"testing"
	"time"
)

// Between holds a time from before+d to after+d, ends included, however
// far apart before and after lie, and fails one outside them with both
// bounds and the moments they came from.
func TestBetween(t *testing.T) {
	t.Parallel()
	before := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	after := before.Add(10 * time.Second) // a runner that paused 10 s
	for _, got := range []time.Time{before.Add(time.Minute), before.Add(65 * time.Second), after.Add(time.Minute)} {
		if failed := FailureOf(t, func(tb testing.TB) { Between(tb, "the hold's end", got, before, after, time.Minute) }); failed != "" {
			t.Errorf("%v: failure %q", got, failed)
		}
	}
	for _, got := range []time.Time{before.Add(time.Minute - time.Nanosecond), after.Add(time.Minute + time.Nanosecond)} {
		failed := FailureOf(t, func(tb testing.TB) { Between(tb, "the hold's end", got, before, after, time.Minute) })
		if !strings.HasPrefix(failed, "the hold's end at ") || !strings.Contains(failed, "want from 2026-12-04 12:01:00 +0000 UTC to 2026-12-04 12:01:10 +0000 UTC: 1m0s after a moment from") {
			t.Errorf("%v: failure %q", got, failed)
		}
	}
	if failed := FailureOf(t, func(tb testing.TB) { Between(tb, "the loss", before, before, before, 0) }); failed != "" {
		t.Errorf("the moment itself: failure %q", failed)
	}
}

// DayBetween takes the day of before and that of after, and each between
// them, in before's time zone, and no other.
func TestDayBetween(t *testing.T) {
	t.Parallel()
	zone := time.FixedZone("east", 3600)
	before := time.Date(2026, 12, 31, 23, 59, 59, 0, zone) // midnight a second on
	after := before.Add(10 * time.Second).UTC()            // still the 31st there
	for _, day := range []string{"2026-12-31", "2027-01-01"} {
		if failed := FailureOf(t, func(tb testing.TB) { DayBetween(tb, "the date", day, before, after) }); failed != "" {
			t.Errorf("%s: failure %q", day, failed)
		}
	}
	for _, day := range []string{"2026-12-30", "2027-01-02", "today"} {
		failed := FailureOf(t, func(tb testing.TB) { DayBetween(tb, "the date", day, before, after) })
		if !strings.HasPrefix(failed, "the date") {
			t.Errorf("%s: failure %q", day, failed)
		}
	}
}
