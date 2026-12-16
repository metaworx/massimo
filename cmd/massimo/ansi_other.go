// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

//go:build !windows

package main

import "os"

// ansiColours reports whether the terminal f takes ANSI colours, which
// every one off Windows is taken to.
func ansiColours(*os.File) bool { return true }
