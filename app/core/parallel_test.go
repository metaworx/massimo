// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package core

// The core's tests run in parallel as internal/serve's do (AP TestSpeed,
// D11-A): every test calls t.Parallel() before anything else, but those
// on serialTests, which Go runs one after the other before the parallel
// ones begin; a test that swaps a package variable says so through
// testkit.Swapping. docs/testing.md, "Parallel tests".

import (
	"testing"

	"go.metaworx.ch/massimo/internal/testkit"
)

// serialTests are the tests that do not run in parallel, and why. The
// parallel ones start servers on hosts of their own (testHost), with no
// Cube; the exported functions work on the process's one host, std.
var serialTests = map[string]string{
	"TestStartServesTheFakeCube":        "serves the process's one server (std) and sets a Cube's address in the environment",
	"TestEntryPointsRecoverAPanic":      "swaps std, the process's one host",
	"TestMaintenanceWhileTheServerRuns": "sets a Cube's address in the environment",
	"TestNoGoroutineOutlivesTheEvents":  "counts the goroutines of the whole process, which a test beside it would change",
}

// Every test of the package calls t.Parallel() as its first statement,
// or is on serialTests with its reason and does not call it
// (testkit.ParallelOrListed).
func TestParallelOrListed(t *testing.T) {
	t.Parallel()
	testkit.ParallelOrListed(t, ".", serialTests)
}
