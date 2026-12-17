// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build unix

package store

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"go.metaworx.ch/massimo/internal/certs"
)

// notRoots is the first of the data directory, the store's file and tls/
// that a user other than root owns, or, for a directory, may write to.
func notRoots(dir string) (string, bool) {
	for _, c := range []struct {
		path string
		stat func(string) (fs.FileInfo, error)
	}{{dir, os.Stat}, {Path(dir), os.Lstat}, {filepath.Join(dir, certs.SelfSignedDir), os.Lstat}} {
		fi, err := c.stat(c.path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return c.path, true
		}
		st, ok := fi.Sys().(*syscall.Stat_t)
		if ok && (st.Uid != 0 || fi.IsDir() && (fi.Mode()&0o002 != 0 || fi.Mode()&0o020 != 0 && st.Gid != 0)) {
			return c.path, true
		}
	}
	return "", false
}
