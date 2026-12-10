// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import "golang.org/x/sys/unix"

// clockSynced says whether the kernel's clock is synchronised: whether a
// time service, such as NTP, keeps it, as the second factor's codes need
// (AP SecondFactor, D24-A). It asks adjtimex, changing nothing, and is nil
// where the system refuses the call, as a container may.
func clockSynced() *bool {
	var state unix.Timex // no mode set: a read alone, which needs no right
	if _, err := unix.Adjtimex(&state); err != nil {
		return nil
	}
	synced := state.Status&unix.STA_UNSYNC == 0
	return &synced
}
