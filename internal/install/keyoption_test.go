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

// The option that puts the key file into the server's backups (AP
// ServerTrust v1.1, Block 2, D20-D): -key-in-backups sets
// MASSIMO_KEY_IN_BACKUPS=on in the settings file, later installs keep it
// and say nothing, -no-key-in-backups takes the line out and the warning
// is said again; an install that leaves the option off says what that
// means, on every path: a hand install, the Debian package's, macOS; a dry
// run writes nothing.
func TestInstallKeyInBackups(t *testing.T) {
	for _, k := range []struct {
		what             string
		packaged, darwin bool
	}{{"a hand install", false, false}, {"a packaged box", true, false}, {"macOS", false, true}} {
		root, bin := setup(t)
		if k.packaged {
			root = packagedRoot(t)
		}
		run := func(change func(*Options)) string {
			var out bytes.Buffer
			rec := &recorder{}
			o, install := Options{Root: root, Binary: bin, Out: &out, Run: rec.run}, Install
			if k.darwin {
				o, install = darwinOpts(root, bin, rec, &out), InstallDarwin
			}
			change(&o)
			if err := install(o); err != nil {
				t.Fatalf("%s: %v\n%s", k.what, err, out.String())
			}
			return out.String()
		}
		env := filepath.Join(root, EnvPath)
		// without the option: the warning, and no line
		if out := run(func(*Options) {}); strings.Count(out, keyOptionWarning) != 1 {
			t.Errorf("%s, without the option: the warning said %d times\n%s", k.what, strings.Count(out, keyOptionWarning), out)
		}
		if b, _ := os.ReadFile(env); strings.Contains(string(b), "MASSIMO_KEY_IN_BACKUPS") {
			t.Errorf("%s: a line without the option: %q", k.what, b)
		}
		// a dry run with the option writes nothing and says what it would do
		before, _ := os.ReadFile(env)
		if out := run(func(o *Options) { o.KeyInBackups, o.DryRun = true, true }); !strings.Contains(out, "set MASSIMO_KEY_IN_BACKUPS=on in "+EnvPath) || strings.Contains(out, keyOptionWarning) {
			t.Errorf("%s, a dry run: %s", k.what, out)
		}
		if after, _ := os.ReadFile(env); !bytes.Equal(before, after) {
			t.Errorf("%s: a dry run wrote the settings", k.what)
		}
		// with the option: the line, no warning
		if out := run(func(o *Options) { o.KeyInBackups = true }); strings.Contains(out, keyOptionWarning) || !strings.Contains(out, "set MASSIMO_KEY_IN_BACKUPS=on in "+EnvPath) {
			t.Errorf("%s, with the option: %s", k.what, out)
		}
		if b, _ := os.ReadFile(env); strings.Count(string(b), "MASSIMO_KEY_IN_BACKUPS=on\n") != 1 {
			t.Errorf("%s: the settings %q", k.what, b)
		}
		// a later install keeps it, and says nothing
		if out := run(func(*Options) {}); strings.Contains(out, keyOptionWarning) {
			t.Errorf("%s, a later install: the warning said\n%s", k.what, out)
		}
		if b, _ := os.ReadFile(env); strings.Count(string(b), "MASSIMO_KEY_IN_BACKUPS=on\n") != 1 {
			t.Errorf("%s: a later install changed the settings: %q", k.what, b)
		}
		// taken out: the line is gone and the warning comes back
		if out := run(func(o *Options) { o.NoKeyInBackups = true }); strings.Count(out, keyOptionWarning) != 1 {
			t.Errorf("%s, taken out: %s", k.what, out)
		}
		if b, _ := os.ReadFile(env); strings.Contains(string(b), "MASSIMO_KEY_IN_BACKUPS") {
			t.Errorf("%s: the line stays: %q", k.what, b)
		}
	}
}

// The option's line goes where the settings file's other variables are
// set, whatever else the file holds: a line already there, written by
// hand in another form (an export prefix, off), is replaced in place.
func TestInstallKeyInBackupsReplacesALine(t *testing.T) {
	root, bin := setup(t)
	env := filepath.Join(root, EnvPath)
	os.MkdirAll(filepath.Dir(env), 0o750)
	if err := os.WriteFile(env, []byte("MASSIMO_LISTEN=:8099\nexport MASSIMO_KEY_IN_BACKUPS=off\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Install(Options{Root: root, Binary: bin, Out: &out, Run: (&recorder{}).run, KeyInBackups: true}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(env)
	if string(b) != "MASSIMO_LISTEN=:8099\nMASSIMO_KEY_IN_BACKUPS=on\n" {
		t.Errorf("the settings %q", b)
	}
	// a line off by hand is no option: the warning is said
	if err := os.WriteFile(env, []byte("MASSIMO_KEY_IN_BACKUPS=off\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := Install(Options{Root: root, Binary: bin, Out: &out, Run: (&recorder{}).run}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), keyOptionWarning) {
		t.Errorf("a line that says off: %s", out.String())
	}
}
