// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"context"
	"crypto/fips140"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// fipsChildVar names, in the process UnderFIPSOnly starts, the test it
// runs there.
const fipsChildVar = "MASSIMO_TEST_FIPS_ONLY"

// UnderFIPSOnly reports whether the calling test, a top-level one, runs
// under GODEBUG=fips140=only. Where it does not, it runs the test again,
// alone, in a process of its own under that setting, fails the test
// where that run does not pass, and returns false: the caller then
// returns. With -short it skips the test.
func UnderFIPSOnly(t *testing.T) bool {
	t.Helper()
	if os.Getenv(fipsChildVar) == t.Name() {
		if !fips140.Enforced() {
			t.Fatal("fips140=only is not enforced")
		}
		return true
	}
	// The armv6 job runs the test binary under QEMU, which cannot start a
	// copy of it by itself.
	if testing.Short() {
		t.Skip("runs the test binary")
	}
	ctx, cancel := context.WithTimeout(t.Context(), Scale(time.Minute))
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^"+t.Name()+"$", "-test.v")
	godebug := "fips140=only"
	if set := os.Getenv("GODEBUG"); set != "" {
		godebug = set + "," + godebug // the run's own settings stay; the last one of a name wins
	}
	cmd.Env = append(os.Environ(), fipsChildVar+"="+t.Name(), "GODEBUG="+godebug)
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "--- PASS: "+t.Name()) {
		t.Fatalf("under fips140=only: %v\n%s", err, out)
	}
	return false
}
