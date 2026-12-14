// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build !linux && !darwin

package store

// chownLike does nothing where a file's owner is not a user and group
// number: Windows keeps it in the directory's protection.
func chownLike(path, ref string) {}
