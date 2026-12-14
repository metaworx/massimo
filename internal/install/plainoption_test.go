// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package install

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The option for the callers of plain HTTP (AP ServerTrust v1.1, Block 5,
// D8-B): -plain-http sets MASSIMO_PLAIN_HTTP in the settings file, a later
// install keeps it, -plain-http off takes the line out, and a dry run
// writes nothing.
func TestInstallPlainHTTP(t *testing.T) {
	root, bin := setup(t)
	file := filepath.Join(root, EnvPath)
	run := func(value string, dryRun bool) string {
		t.Helper()
		var out bytes.Buffer
		if err := Install(Options{Root: root, Binary: bin, Out: &out, Run: (&recorder{}).run, PlainHTTP: value, DryRun: dryRun}); err != nil {
			t.Fatalf("%q: %v\n%s", value, err, out.String())
		}
		return out.String()
	}
	line := func() string {
		b, _ := os.ReadFile(file)
		for _, l := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(l, "MASSIMO_PLAIN_HTTP=") {
				return l
			}
		}
		return ""
	}
	run("", false)
	if got := line(); got != "" {
		t.Fatalf("a line without the option: %q", got)
	}
	const want = "MASSIMO_PLAIN_HTTP=192.0.2.7,192.0.2.0/28"
	if out := run("192.0.2.7, 192.0.2.0/28", true); !strings.Contains(out, "set "+want+" in "+EnvPath) || line() != "" {
		t.Fatalf("a dry run: %q, the line %q", out, line())
	}
	run("192.0.2.7, 192.0.2.0/28", false)
	if got := line(); got != want {
		t.Fatalf("with the option: %q", got)
	}
	run("", false)
	if got := line(); got != want {
		t.Fatalf("a later install: %q", got)
	}
	run("off", false)
	if got := line(); got != "" {
		t.Fatalf("taken out: %q", got)
	}
}
