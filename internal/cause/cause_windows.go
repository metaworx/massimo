// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cause

import "syscall"

// The codes Windows' sockets and files answer with that a cause is,
// beyond those of a permission and of a missing file, which
// syscall.Errno.Is matches to fs.ErrPermission and fs.ErrNotExist
// (ERROR_ACCESS_DENIED, ERROR_FILE_NOT_FOUND). Package syscall names
// none of them, and its ECONNREFUSED, EHOSTUNREACH, ENETUNREACH,
// EADDRINUSE, EADDRNOTAVAIL, ENOSPC and ETIMEDOUT are numbers of Go's
// own there, which errors.Is matches to no code of Windows. A
// connection's error can be the socket's (WSAE…) or the system's
// (ERROR_…), so both are listed, beside syscall.WSAEACCES, a socket
// refused the permission, and of a listen an address blocked.
const (
	errorHandleDiskFull     = syscall.Errno(39)
	errorDiskFull           = syscall.Errno(112)
	errorSemTimeout         = syscall.Errno(121)
	errorConnectionRefused  = syscall.Errno(1225)
	errorNetworkUnreachable = syscall.Errno(1231)
	errorHostUnreachable    = syscall.Errno(1232)
	wsaeAddrInUse           = syscall.Errno(10048)
	wsaeAddrNotAvail        = syscall.Errno(10049)
	wsaeNetUnreach          = syscall.Errno(10051)
	wsaeTimedOut            = syscall.Errno(10060)
	wsaeConnRefused         = syscall.Errno(10061)
	wsaeHostDown            = syscall.Errno(10064)
	wsaeHostUnreach         = syscall.Errno(10065)
)

// The errors of Windows a cause is beyond the ones cause.go names.
var (
	platformRefused      = []error{wsaeConnRefused, errorConnectionRefused}
	platformUnreachable  = []error{wsaeHostUnreach, wsaeNetUnreach, wsaeHostDown, errorHostUnreachable, errorNetworkUnreachable}
	platformInUse        = []error{wsaeAddrInUse}
	platformNotAvailable = []error{wsaeAddrNotAvail}
	platformNoSpace      = []error{errorDiskFull, errorHandleDiskFull}
	platformTimeout      = []error{wsaeTimedOut, errorSemTimeout}
	platformPermission   = []error{syscall.WSAEACCES}
	platformBlocked      = []error{syscall.WSAEACCES}
)
