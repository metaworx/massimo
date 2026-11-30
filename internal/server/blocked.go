// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The causes cmd/massimo names for what the server cannot start from
// the API, the restart's (RestartOptions.Blocked) and the reboot's
// (RebootOptions.Blocked): one sentinel per cause, which the state
// function tells apart by errors.Is and refuses with a code of its own
// (AP BlockedCauses, D4-A). Each text is one constant, the sentinel's
// and its code's English (errcodes_cubes.go), so that the two cannot
// drift apart.

import "errors"

// The restart's causes, as cmd/massimo finds them (restartBy and, on
// Windows, the restart helper).
const (
	restartSwitchedOff      = "the restart is switched off (-restart off)"
	restartNoServiceManager = "no service manager would start this server again (in a terminal, or under one massimo does not know: -restart exit if it restarts serve)"
	restartJobObject        = "the server runs in a job object that would end massimo restart with it; restart the service from an administrator prompt (massimo restart)"
)

var (
	// ErrRestartSwitchedOff is the restart's cause where -restart off or
	// MASSIMO_RESTART=off switches it off.
	ErrRestartSwitchedOff = errors.New(restartSwitchedOff)
	// ErrRestartNoServiceManager is the restart's cause where no service
	// manager would start the server again: it runs in a terminal, or
	// under one massimo does not know.
	ErrRestartNoServiceManager = errors.New(restartNoServiceManager)
	// ErrRestartJobObject is the restart's cause where the Windows
	// service runs in a job object that would end massimo restart with
	// it.
	ErrRestartJobObject = errors.New(restartJobObject)
)

// The reboot's causes, as cmd/massimo finds them (rebootBy).
const (
	rebootUserService = "Homebrew's service runs as a user, who cannot reboot the computer"
	rebootNoService   = "only a server the system runs as a service reboots its computer: systemd's, launchd's or the Windows service"
)

var (
	// ErrRebootUserService is the reboot's cause where the server runs
	// as Homebrew's service, as a user, who cannot reboot the computer.
	ErrRebootUserService = errors.New(rebootUserService)
	// ErrRebootNoService is the reboot's cause where the system does not
	// run the server as a service that reboots: it runs in a terminal,
	// in a container, or on Linux without systemd.
	ErrRebootNoService = errors.New(rebootNoService)
)
