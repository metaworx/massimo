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
// params. The causes a package manager gives for the update
// (UpdateOptions.Managed, AP ErrorCauses, D5-A) are such types too:
// ManagedError, BrewManagedError, AptSourceError and AptChannelError.

import (
	"errors"
	"fmt"
)

// The restart's causes, as cmd/massimo finds them (restartBy and, on
// Windows, the restart helper).
const (
	restartSwitchedOff      = "the restart is switched off (-restart off)"
	restartNoServiceManager = "no service manager would start this server again (in a terminal, or under one massimo does not know: -restart exit if it restarts serve)"
	restartJobObject        = "the server runs in a job object that would end massimo service restart with it; restart the service from an administrator prompt (massimo service restart)"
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
	updateJobObject   = "the server runs in a job object that would end the update helper with it; update from an administrator prompt (massimo service update -restart massimo)"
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

// why is the error that says why the address could not be read: the one
// Err wraps, as install.HealthURL's does, else Err itself; nil without
// Err.
func (e *HealthURLError) why() error {
	if r := errors.Unwrap(e.Err); r != nil {
		return r
	}
	return e.Err
}

// detail is why's text, as updateNoHealthURL names it; empty without
// one.
func (e *HealthURLError) detail() string {
	if r := e.why(); r != nil {
		return r.Error()
	}
	return ""
}

// The package manager's causes, as cmd/massimo finds them where one
// owns the binary (packagedUpdate, serveBrewUpdate): the manager and its
// command; brew's, with why the server starts no helper of its own; and
// apt's source missing, or following another channel than the variable
// names. Each text is one constant, its error's and, but for
// managedByNoCommand, its code's English (errcodes_update.go).
const (
	updateManagedBy    = "managed by %s: %s"
	updateManagedBrew  = "managed by brew: %s (%s)"
	updateAptSource    = "the update helper upgrades from the apt source %s, which is missing (docs/install/debian.md, \"The apt repository\")"
	updateAptChannel   = "apt follows the suite %s of %s; MASSIMO_UPDATE_CHANNEL=%s is not used on a box apt updates"
	managedByNoCommand = "managed by %s"
)

// ManagedError is the update's cause where a package manager owns the
// binary and the web UI installs nothing through it: Manager, apt, dnf
// or brew, and Command, what upgrades massimo there. Its text is the one
// install.Manager gives, "managed by apt: sudo apt update && …".
type ManagedError struct {
	Manager, Command string
}

// Error is "managed by <manager>: <command>", or "managed by <manager>"
// where there is no command.
func (e *ManagedError) Error() string {
	if e.Command == "" {
		return fmt.Sprintf(managedByNoCommand, e.Manager)
	}
	return fmt.Sprintf(updateManagedBy, e.Manager, e.Command)
}

// BrewManagedError is the update's cause where Homebrew owns massimo and
// the server cannot start brew's helper: Command upgrades massimo there,
// and Err says why, a *HealthURLError among them.
type BrewManagedError struct {
	Command string
	Err     error
}

// Error is the manager's text with Err's in brackets.
func (e *BrewManagedError) Error() string {
	return fmt.Sprintf("%s (%v)", &ManagedError{Manager: "brew", Command: e.Command}, e.Err)
}

// Unwrap is Err.
func (e *BrewManagedError) Unwrap() error { return e.Err }

// AptSourceError is the update's cause where apt owns massimo and the
// apt source the update helper upgrades from, Source, is missing or
// names no suite: Command upgrades massimo there by hand.
type AptSourceError struct {
	Command, Source string
}

// Error is the manager's text and that Source is missing.
func (e *AptSourceError) Error() string {
	return fmt.Sprintf("%s; "+updateAptSource, &ManagedError{Manager: "apt", Command: e.Command}, e.Source)
}

// AptChannelError is the update's cause where apt follows the suite
// Suite of the apt source Source, and MASSIMO_UPDATE_CHANNEL names
// another channel, Channel, which apt ignores.
type AptChannelError struct {
	Suite, Source, Channel string
}

// Error says which suite apt follows and which channel it ignores.
func (e *AptChannelError) Error() string {
	return fmt.Sprintf(updateAptChannel, e.Suite, e.Source, e.Channel)
}
