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

// The options that are lists (AP ServerTrust v1.1, Block 5, D8-B and
// D35-E): -plain-http sets MASSIMO_PLAIN_HTTP and -local-names
// MASSIMO_LOCAL_NAMES in the settings file, a later install keeps it,
// "off" takes the line out, and a dry run writes nothing.
func TestInstallListOptions(t *testing.T) {
	for _, c := range []struct {
		name, given, value string
		set                func(*Options, string)
	}{
		{"MASSIMO_PLAIN_HTTP", "192.0.2.7, 192.0.2.0/28", "192.0.2.7,192.0.2.0/28", func(o *Options, v string) { o.PlainHTTP = v }},
		{"MASSIMO_LOCAL_NAMES", "nas.lan box.example.com", "nas.lan,box.example.com", func(o *Options, v string) { o.LocalNames = v }},
	} {
		t.Run(c.name, func(t *testing.T) {
			root, bin := setup(t)
			file := filepath.Join(root, EnvPath)
			run := func(value string, dryRun bool) string {
				t.Helper()
				var out bytes.Buffer
				o := Options{Root: root, Binary: bin, Out: &out, Run: (&recorder{}).run, DryRun: dryRun}
				c.set(&o, value)
				if err := Install(o); err != nil {
					t.Fatalf("%q: %v\n%s", value, err, out.String())
				}
				return out.String()
			}
			line := func() string {
				b, _ := os.ReadFile(file)
				for _, l := range strings.Split(string(b), "\n") {
					if strings.HasPrefix(l, c.name+"=") {
						return l
					}
				}
				return ""
			}
			run("", false)
			if got := line(); got != "" {
				t.Fatalf("a line without the option: %q", got)
			}
			want := c.name + "=" + c.value
			if out := run(c.given, true); !strings.Contains(out, "set "+want+" in "+EnvPath) || line() != "" {
				t.Fatalf("a dry run: %q, the line %q", out, line())
			}
			run(c.given, false)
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
		})
	}
}
