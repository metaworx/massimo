// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The causes cmd/massimo names for what the server cannot start from
// the API, the restart's (RestartOptions.Blocked), the reboot's
// (RebootOptions.Blocked) and the update's (UpdateOptions.Blocked): one
// sentinel per cause, which the state function tells apart by errors.Is
// and refuses with a code of its own (AP BlockedCauses, D4-A). Each text
// is one constant, the sentinel's and its code's English
// (errcodes_cubes.go), so that the two cannot drift apart; a cause with
// a variable part, the listen address the update helper cannot ask, is
// an error of its own type, HealthURLError, whose parts are its code's
// params.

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

// The update's causes, as cmd/massimo finds them (the Windows update
// helper, and serveUpdateHelper for a listen address install.HealthURL
// cannot read). updateNoHealthURL is HealthURL's text, the address and
// the reason it could not be read its verbs.
const (
	updateJobObject   = "the server runs in a job object that would end the update helper with it; update from an administrator prompt (massimo update -restart massimo)"
	updateNoHealthURL = "-listen or MASSIMO_LISTEN: the update helper cannot ask %q for /healthz: %s"
)

var (
	// ErrUpdateJobObject is the update's cause where the Windows service
	// runs in a job object that would end the update helper with it.
	ErrUpdateJobObject = errors.New(updateJobObject)
	// ErrUpdateNoHealthURL is the update's cause where the listen address
	// has no /healthz the update helper could ask, port 0 or a service
	// name among them; a *HealthURLError is it, with the address and the
	// reason.
	ErrUpdateNoHealthURL = errors.New("-listen or MASSIMO_LISTEN: the update helper cannot ask the listen address for /healthz")
)

// HealthURLError is the update's cause ErrUpdateNoHealthURL with its
// parts: Listen, the listen address, and Err, install.HealthURL's error
// for it, which wraps the reason the address could not be read
// (cmd/massimo, serveUpdateHelper). Its text is Err's.
type HealthURLError struct {
	Listen string
	Err    error
}

// Error is Err's text, unchanged.
func (e *HealthURLError) Error() string {
	if e.Err == nil {
		return ErrUpdateNoHealthURL.Error()
	}
	return e.Err.Error()
}

// Is reports whether target is ErrUpdateNoHealthURL, the cause e is.
func (e *HealthURLError) Is(target error) bool { return target == ErrUpdateNoHealthURL }

// Unwrap is Err.
func (e *HealthURLError) Unwrap() error { return e.Err }

// detail is the reason the address could not be read: the error Err
// wraps, as install.HealthURL's does, else Err's own text.
func (e *HealthURLError) detail() string {
	if e.Err == nil {
		return ""
	}
	if r := errors.Unwrap(e.Err); r != nil {
		return r.Error()
	}
	return e.Err.Error()
}
