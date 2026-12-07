// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cause_test

import (
	"io/fs"
	"net"
	"syscall"
	"testing"

	"go.metaworx.ch/massimo/internal/cause"
)

// The codes Windows' sockets and files answer with, which package
// syscall does not name, or names as numbers no call returns.
func TestOfWindowsCodes(t *testing.T) {
	t.Parallel()
	remote := &net.TCPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 80}
	const file = `C:\ProgramData\massimo\backup`
	onFile := func(errno syscall.Errno) error { return &fs.PathError{Op: "write", Path: file, Err: errno} }
	address := map[string]any{"address": "192.0.2.1:80"}
	for _, tc := range []struct {
		err    error
		code   string
		params map[string]any
	}{
		{dialError(remote, 10061), cause.ConnectionRefused, address},
		{dialError(remote, 1225), cause.ConnectionRefused, address},
		{dialError(remote, 10065), cause.HostUnreachable, address},
		{dialError(remote, 10051), cause.HostUnreachable, address},
		{dialError(remote, 1232), cause.HostUnreachable, address},
		{dialError(remote, 1231), cause.HostUnreachable, address},
		{dialError(remote, 10048), cause.AddressInUse, address},
		{dialError(remote, 10049), cause.AddressNotAvailable, address},
		{dialError(remote, syscall.WSAEACCES), cause.AddressNotPermitted, address},
		{dialError(remote, 10060), cause.TimedOut, nil},
		{dialError(remote, 121), cause.TimedOut, nil},
		{onFile(112), cause.NoSpace, nil},
		{onFile(39), cause.NoSpace, nil},
		{onFile(syscall.ERROR_ACCESS_DENIED), cause.PermissionDenied, map[string]any{"path": file}},
		{onFile(syscall.ERROR_PATH_NOT_FOUND), cause.FileMissing, map[string]any{"path": file}},
	} {
		check(t, tc.err, tc.code, tc.params)
	}
}
