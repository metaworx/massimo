// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build !android

package server

import (
	"testing"

	"golang.org/x/sys/unix"
)

// GET /api/v1/system says on Linux whether the clock is synchronised, true
// or false as this computer's is. Where the system refuses adjtimex, as
// gVisor or a seccomp filter may, it says nothing of it.
func TestGetSystemClockSynced(t *testing.T) {
	t.Parallel()
	ts := startServer(t, withOptions(Options{Token: "secret"})).ts
	got := said(t, ts, "/api/v1/system", "clock_synced")
	var state unix.Timex
	if _, err := unix.Adjtimex(&state); err != nil {
		if got != nil {
			t.Errorf("clock_synced %v where adjtimex fails (%v), want it absent", got, err)
		}
		return
	}
	if _, ok := got.(bool); !ok {
		t.Errorf("clock_synced %v, want true or false", got)
	}
}
