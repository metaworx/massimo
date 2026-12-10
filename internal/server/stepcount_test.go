// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"testing"

	"go.metaworx.ch/massimo/internal/testkit"
)

// waitSteps waits until c counts exactly n steps, the steps' events out
// (stepCount), so that a read of the log after it sees them.
func waitSteps(t *testing.T, what string, c *stepCount, n int) {
	t.Helper()
	testkit.Eventually(t, what, func() bool { return c.n() == n })
}

// waitStepsAtLeast is waitSteps for a test that holds no exact count.
func waitStepsAtLeast(t *testing.T, what string, c *stepCount, n int) {
	t.Helper()
	testkit.Eventually(t, what, func() bool { return c.n() >= n })
}

func TestStepCountCounts(t *testing.T) {
	t.Parallel()
	var c stepCount
	if c.n() != 0 {
		t.Fatalf("a new count is %d", c.n())
	}
	c.done()
	c.done()
	waitSteps(t, "two steps", &c, 2)
	waitStepsAtLeast(t, "one step at least", &c, 1)
}
