// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build linux || darwin

package store

import (
	"os"
	"syscall"
)

// chownLike gives the file at path the owner and group of the file at
// ref, where the process runs as another user: a command run as root
// right after an upgrade makes a key file the service, which runs as
// its own user, can read (docs/store.md, "The key file"). It does
// nothing where ref is not there or the owner is the same, and it is
// best effort: a process that may not change an owner leaves the file
// its own. A link at path is not followed: whoever writes the directory
// could put one there to have another file given away.
func chownLike(path, ref string) {
	fi, err := os.Stat(ref)
	if err != nil {
		return
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok || (int(st.Uid) == os.Getuid() && int(st.Gid) == os.Getgid()) {
		return
	}
	_ = os.Lchown(path, int(st.Uid), int(st.Gid))
}
