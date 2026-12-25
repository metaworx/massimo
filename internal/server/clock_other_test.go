// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build !linux || android

package server

import "testing"

// GET /api/v1/system says nothing of the clock's synchronisation off Linux
// and on Android.
func TestGetSystemClockNotSaid(t *testing.T) {
	t.Parallel()
	ts := startServer(t, withOptions(Options{Token: "secret"})).ts
	if got := said(t, ts, "/api/v1/system", "clock_synced"); got != nil {
		t.Errorf("clock_synced %v, want it absent", got)
	}
}
