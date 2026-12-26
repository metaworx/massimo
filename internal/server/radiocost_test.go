// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import "testing"

// A wakeup costs 3 points of the duty cycle beside 1.25 a radiogram.
func TestRadioCostEstimate(t *testing.T) {
	t.Parallel()
	if got := radioCostEstimate(3, 14); got != 26.5 {
		t.Fatalf("3 wakeups and 14 radiograms: %v", got)
	}
}
