// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build !unix

package store

// notRoots finds nothing where files have no Unix owner: on Windows the
// server and the commands write as an administrator's or LocalSystem.
func notRoots(dir string) (string, bool) { return "", false }
