// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import "go.metaworx.ch/massimo/internal/engine"

// The estimate of what radio commands cost of the hourly radio budget,
// for a preview. radioCostPct is about what one radio configuration write
// cost in a write test on hardware, each sent after a wakeup of its room,
// and wakeupCostPct about what a wakeup alone was read to cost
// (docs/cube-protocol.md). The sum of both counts part of a wakeup twice
// against that test, so it errs high, and may still be far too low for
// sleeping devices: a figure to judge a preview by, not a measurement of
// a repair or a restore. Every estimate of radio cost takes these.
const (
	radioCostPct  = 1.25
	wakeupCostPct = 3.0
)

// radioCostEstimate is the estimate for wakeups and radiograms, in percent
// of the hourly budget.
func radioCostEstimate(wakeups, radiograms int) float64 {
	return wakeupCostPct*float64(wakeups) + radioCostPct*float64(radiograms)
}

// wakeupsOf is the wakeups sent before cmd's lines: a room's and the
// Target's own.
func wakeupsOf(cmd engine.Command) int {
	n := 0
	if cmd.Wakeup {
		n++
	}
	if cmd.WakeTarget {
		n++
	}
	return n
}
