// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build !windows

package cause

// The errors of the system a cause is beyond the ones cause.go names:
// none but on Windows (cause_windows.go).
var platformRefused, platformUnreachable, platformInUse, platformNotAvailable, platformNoSpace, platformTimeout, platformPermission, platformBlocked []error
