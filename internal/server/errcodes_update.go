// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The codes of the update's errors beyond the refusals errcodes_cubes.go
// declares (AP ErrorCauses, Block 2): the package manager's causes
// (UpdateOptions.Managed, blocked.go, D5-A), each with its code, where
// update_managed keeps one of another text; a listen address's bad port,
// the nested reason of update_no_health_url; and no local target for the
// backup an update takes first.

// A package manager owns the binary and the server installs no update:
// the manager and its command; brew's, with why the server starts no
// helper of its own; apt's source the update helper upgrades from, which
// is missing; and apt following another channel than the variable names.
var (
	codeUpdateManagedBy         = errorCode("update_managed_by", updateManagedBy, "manager", "command")
	codeUpdateManagedBrew       = errorCode("update_managed_brew", updateManagedBrew, "command", "reason")
	codeUpdateManagedAptSource  = errorCode("update_managed_apt_source", updateAptSource, "source")
	codeUpdateManagedAptChannel = errorCode("update_managed_apt_channel", updateAptChannel, "suite", "source", "channel")
)

// A listen address whose port the update helper cannot ask
// (install.ErrBadPort), and no local target switched on for the backup an
// update takes first.
var (
	codeListenPortBad       = errorCode("listen_port_bad", "bad port")
	codeUpdateNoLocalTarget = errorCode("update_no_local_target", "no local target is switched on")
)
