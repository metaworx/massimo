// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// What a release of an older line, 0.18, takes from main's side (AP
// OlderLine): it calls main's site.yml, and runs the scripts of the newest
// release, which are main's line's. A change that breaks one of these fails
// no run of that line until its next release, so it fails here; it is made
// once the line no longer releases. The line's jobs set up JDK 17, the
// SDK's build-tools 36.0.0, apt-ftparchive, Go and the imported gpg key.
var olderLine = struct {
	siteInputs      []string            // site.yml's inputs the line passes
	sitePermissions []string            // what the line's call grants
	options         map[string][]string // the options the line passes to each script
	env             map[string]string   // each variable the line sets, and the script that reads it
	outputs         map[string]string   // where the line takes each script's files from
	files           []string            // the files the line takes from the newer tree
}{
	siteInputs:      []string{"ref", "apt-artifact", "fdroid-artifact"},
	sitePermissions: []string{"contents: read", "pages: write", "id-token: write"},
	options: map[string][]string{
		"apt/publish.sh":    {"--out", "--key", "--index-asset"},
		"fdroid/publish.sh": {"--out", "--cert", "--repo"},
		"fdroid/sign.sh":    {"--in", "--out", "--keystore", "--cert", "--repo", "--index-asset"},
	},
	env: map[string]string{
		"FDROID":             "fdroid/publish.sh",
		"FDROID_KS_PASS":     "fdroid/sign.sh",
		"APT_KEY_PASSPHRASE": "apt/publish.sh",
		"ANDROID_HOME":       "fdroid/lib.sh",
		"GH_TOKEN":           "", // gh's own
	},
	outputs: map[string]string{
		"apt/publish.sh":    "apt=$out/apt",                 // site/apt
		"fdroid/publish.sh": `cp -R "$fd/repo" "$out/repo"`, // fdroid-out
		"fdroid/sign.sh":    `"$out/fdroid`,                 // fdroid-signed/fdroid/repo
	},
	files: []string{"packaging/fdroid/requirements.txt", "app/android/signing/fdroid-cert.pem"},
}

// TestOlderLineSite: site.yml keeps the inputs an older line passes, requires
// none that it does not, and asks no more permissions than its call grants:
// GitHub refuses the whole run otherwise.
func TestOlderLineSite(t *testing.T) {
	wf := readWorkflow(t, "site.yml")
	_, on, ok := strings.Cut(wf, "\n  workflow_call:\n    inputs:\n")
	if !ok {
		t.Fatal("site.yml is not called with inputs")
	}
	on, _, _ = strings.Cut(on, "\npermissions:")
	var inputs []string
	for _, m := range regexp.MustCompile(`(?m)^      ([A-Za-z0-9_-]+):\n((?:        .*\n?)*)`).FindAllStringSubmatch(on+"\n", -1) {
		inputs = append(inputs, m[1])
		if strings.Contains(m[2], "required: true") && !slices.Contains(olderLine.siteInputs, m[1]) {
			t.Errorf("site.yml requires the input %s, which an older line does not pass", m[1])
		}
	}
	for _, name := range olderLine.siteInputs {
		if !slices.Contains(inputs, name) {
			t.Errorf("site.yml has no input %s (it has %v)", name, inputs)
		}
	}
	grants := permissionGrants(wf)
	for _, grant := range grants {
		if !slices.Contains(olderLine.sitePermissions, grant) && !strings.HasSuffix(grant, ": none") {
			t.Errorf("site.yml asks for %q, which an older line's call does not grant", grant)
		}
	}
	if len(grants) == 0 {
		t.Error("no permissions read from site.yml")
	}
}

// permissionGrants returns every grant of every permissions: of a workflow,
// "<scope>: <access>", comments and blank lines passed over; a permissions:
// that grants at once, as write-all does, is its own grant.
func permissionGrants(wf string) []string {
	var grants []string
	depth := -1 // of the permissions: whose block is read
	for _, line := range strings.Split(wf, "\n") {
		text, _, _ := strings.Cut(line, "#")
		text = strings.TrimRight(text, " ")
		if text == "" {
			continue
		}
		indent := len(text) - len(strings.TrimLeft(text, " "))
		if depth >= 0 && indent > depth {
			grants = append(grants, strings.TrimSpace(text))
			continue
		}
		depth = -1
		if rest, ok := strings.CutPrefix(strings.TrimSpace(text), "permissions:"); ok {
			if rest = strings.TrimSpace(rest); rest != "" && rest != "{}" {
				grants = append(grants, rest)
			}
			depth = indent
		}
	}
	return grants
}

// TestPermissionGrants: a comment does not end a block of permissions.
func TestPermissionGrants(t *testing.T) {
	got := permissionGrants("permissions: # all of them\n  contents: read\n# a comment\n\n  actions: write # why\njobs:\n  a:\n" +
		"    permissions: write-all\n    steps:\n")
	if want := []string{"contents: read", "actions: write", "write-all"}; !slices.Equal(got, want) {
		t.Errorf("grants %q, want %q", got, want)
	}
}

// TestOlderLineScripts: the scripts an older line runs keep the options it
// passes and read what it sets, require no variable it does not set, and
// write where it takes their files from.
func TestOlderLineScripts(t *testing.T) {
	read := func(file string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.FromSlash(file))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	required := regexp.MustCompile(`\$\{([A-Z][A-Z0-9_]*):\?`)
	for script, options := range olderLine.options {
		text := read(script)
		for _, o := range options {
			if !regexp.MustCompile(`(?m)^\t` + o + `\)`).MatchString(text) {
				t.Errorf("%s takes no %s", script, o)
			}
		}
	}
	// The scripts and the library the F-Droid ones source.
	for _, script := range append(slices.Sorted(maps.Keys(olderLine.options)), "fdroid/lib.sh") {
		for _, m := range required.FindAllStringSubmatch(read(script), -1) {
			if _, ok := olderLine.env[m[1]]; !ok {
				t.Errorf("%s requires %s, which an older line does not set", script, m[1])
			}
		}
	}
	for name, script := range olderLine.env {
		if script != "" && !strings.Contains(read(script), name) {
			t.Errorf("%s no longer reads %s", script, name)
		}
	}
	for script, out := range olderLine.outputs {
		wants(t, script, read(script), out)
	}
	wants(t, "fdroid/lib.sh", read("fdroid/lib.sh"), "build-tools/36.0.0")
	for _, f := range olderLine.files {
		read("../" + f)
	}
}

// TestOlderLineReleases: what an older line finds on a newer release: the
// signed manifest with its full commit, and the two index assets.
func TestOlderLineReleases(t *testing.T) {
	wants(t, "release.yml", readWorkflow(t, "release.yml"),
		"massimo-release.json", `"${f}.sig"`, "massimo-apt-index.tar.gz", "massimo-fdroid-index.tar.gz")
	b, err := os.ReadFile("../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	wants(t, "the Makefile", string(b), "-commit $$(git rev-parse HEAD)")
}
