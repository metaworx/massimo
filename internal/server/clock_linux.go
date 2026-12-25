// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build !android

package server

import "golang.org/x/sys/unix"

// clockSynced says whether the kernel's clock is synchronised: whether a
// time service, such as NTP, keeps it, as the second factor's codes need
// (AP SecondFactor, D24-A). It asks adjtimex, changing nothing, and is nil
// where the system refuses the call, as a container may.
//
// Not on Android (the constraint above; clock_other.go): the filter an
// Android app runs under blocks adjtimex from Android 9 on, whatever the
// mode, and a blocked call does not return an error, it ends the process
// with SIGSYS. The server in the app (docs/app.md, "The core") would be
// ended by the first GET /api/v1/system.
func clockSynced() *bool {
	var state unix.Timex // no mode set: a read alone, which needs no right
	if _, err := unix.Adjtimex(&state); err != nil {
		return nil
	}
	synced := state.Status&unix.STA_UNSYNC == 0
	return &synced
}
