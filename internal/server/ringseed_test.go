// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"testing"
	"time"
)

// The ring's ids never start among the store's: a box whose clock is not
// set counts from the floor, two starts of one boot seed apart, and a set
// clock seeds its own microseconds.
func TestRingSeedHasAFloor(t *testing.T) {
	t.Parallel()
	early := time.Unix(40, 0)
	for _, c := range []struct {
		what    string
		started time.Time
		want    int64
	}{
		{"40 s after 1970", early, 1<<50 + 40_000},
		{"a second later", early.Add(time.Second), 1<<50 + 41_000},
		{"before 1970", time.Unix(-3600, 0), 1 << 50},
		{"a set clock", time.Date(2026, 12, 25, 12, 0, 0, 123_456_000, time.UTC), 1_798_200_000_123_456},
	} {
		if got := ringSeed(c.started); got != c.want {
			t.Errorf("%s: seed %d, want %d", c.what, got, c.want)
		}
	}
	// The latest start counted from the floor stays under a set clock's.
	last := time.UnixMicro(1<<50 - 1)
	if got, set := ringSeed(last), ringSeed(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)); got >= set {
		t.Errorf("a seed from the floor %d, not below a 2026 start's %d", got, set)
	}
}
