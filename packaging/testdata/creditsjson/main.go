// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Command creditsjson is a program that serves the credits of its own
// build, which packaging's TestAppCoreCreditsShowVersions links with the
// flags the Makefile binds the core with: it says on standard error
// whether the binary has a build information, and writes the credits as
// the server serves them to standard output.
package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"go.metaworx.ch/massimo/internal/credits"
)

func main() {
	_, ok := debug.ReadBuildInfo()
	fmt.Fprintf(os.Stderr, "buildinfo=%v\n", ok)
	os.Stdout.Write(credits.JSON())
}
