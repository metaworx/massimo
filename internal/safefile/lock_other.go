// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build !unix && !windows

package safefile

import "os"

// tryLock takes no lock on a system without one; what one process does
// it still has to order itself.
func tryLock(*os.File) (bool, error) { return true, nil }

// unlock releases nothing.
func unlock(*os.File) {}
