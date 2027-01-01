// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// TestHomebrewRenderVersions: packaging/homebrew/render.sh takes the version
// of a rolling build as packaging/version.sh names it, git describe's name
// of a build after a tag or the name of a build for a line without a tag,
// 0.dev, and nothing else; a release it takes by its tag alone. The formula
// carries the version without its v.
func TestHomebrewRenderVersions(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("the formula is rendered on Linux or macOS")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("no bash")
	}
	script, err := filepath.Abs(filepath.Join("homebrew", "render.sh"))
	if err != nil {
		t.Fatal(err)
	}
	const commit = "0123456789abcdef0123456789abcdef01234567"
	// render runs the script with args, which end with an --out of its own,
	// and returns what it printed and the formula it wrote ("" for none).
	render := func(t *testing.T, args ...string) (out, formula string, err error) {
		t.Helper()
		file := filepath.Join(t.TempDir(), "formula.rb")
		cmd := exec.Command(bash, append([]string{script}, append(args, "--out", file,
			"--url", "https://example.invalid/source.tar.gz", "--sha256", strings.Repeat("0", 64))...)...)
		b, err := cmd.CombinedOutput()
		f, _ := os.ReadFile(file)
		return strings.TrimSpace(string(b)), string(f), err
	}

	for _, version := range []string{
		"v0.19.0-0.dev-4242-g1a2b3c4d",
		"v0.19.0-0.dev-1-g1a2b3c4",
		"v10.2.0-0.dev-12-gabcdef0123456789abcdef0123456789abcdef01",
		"v0.18.0-alpha.2-3-gabc1234", // describe's, as before
		"v0.18.0-3-gabc1234",
		"v1.0.0-rc.1-12-g1a2b3c4d",
	} {
		for _, channel := range []string{"devel", "nightly"} {
			out, formula, err := render(t, "--commit", commit, "--version", version, "--channel", channel)
			if want := "massimo-" + channel; err != nil || out != want {
				t.Errorf("--version %s --channel %s: %q, %v; want %q", version, channel, out, err, want)
			}
			if want := `version "` + strings.TrimPrefix(version, "v") + `"`; !strings.Contains(formula, want) {
				t.Errorf("--version %s: the formula lacks %s:\n%s", version, want, formula)
			}
		}
	}

	for _, version := range []string{
		"v0.19.0-0.dev-4242",                        // no commit
		"v0.19.0-0.dev-g1a2b3c4d",                   // no count
		"v0.19.0-0.dev-4242-g1a2b3c4d-dirty",        // a tree is no release's
		"v0.19.0-0.dev.1-4242-g1a2b3c4d",            // 0.dev has no number
		"v0.19.0-1.dev-4242-g1a2b3c4d",              // 0.dev alone
		"v0.19.0-0.devel-4242-g1a2b3c4d",            // 0.dev alone
		"v0.19.0-dev-4242-g1a2b3c4d",                // a label has a number
		"v0.19.0-alpha-4242-g1a2b3c4d",              // a label has a number
		"v0.19-0.dev-4242-g1a2b3c4d",                // a version has three numbers
		"0.19.0-0.dev-4242-g1a2b3c4d",               // and its v
		"v0.19.0-0.dev-4242-g1a2b3c4d-0.dev-1-gabc", // one name
		"v0.19.0", // a tag is no build between tags
		"v0.19.0-alpha.1",
		"v0.0.0-dev+1a2b3c4d5e6f",
		"",
	} {
		out, formula, err := render(t, "--commit", commit, "--version", version, "--channel", "devel")
		if err == nil || formula != "" {
			t.Errorf("--version %q: accepted: %q, %v", version, out, err)
			continue
		}
		if version != "" && !strings.Contains(out, "is not a version of a build between tags") {
			t.Errorf("--version %q: %q, want the refusal of the version", version, out)
		}
	}

	// The rest of a rolling build's arguments are as they were.
	if out, _, err := render(t, "--commit", "1a2b3c4", "--version", "v0.19.0-0.dev-4242-g1a2b3c4d", "--channel", "devel"); err == nil || !strings.Contains(out, "not a full commit hash") {
		t.Errorf("a short commit: %q, %v", out, err)
	}
	if out, _, err := render(t, "--commit", commit, "--version", "v0.19.0-0.dev-4242-g1a2b3c4d", "--channel", "alpha"); err == nil || !strings.Contains(out, "devel or nightly") {
		t.Errorf("a numbered channel: %q, %v", out, err)
	}

	// A release is its tag, and a build's name is no tag.
	if out, formula, err := render(t, "--tag", "v0.18.0-alpha.2"); err != nil || out != "massimo-alpha" || !strings.Contains(formula, `version "0.18.0-alpha.2"`) {
		t.Errorf("a tag: %q, %v, %s", out, err, formula)
	}
	if out, _, err := render(t, "--tag", "v0.19.0-0.dev-4242-g1a2b3c4d"); err == nil || !strings.Contains(out, "is not a version tag") {
		t.Errorf("a build's name as a tag: %q, %v", out, err)
	}
}

// TestHomebrewTemplateLines: what the formula changes in the settings
// template it installs still stands in env.template, and no line naming
// massimo install, massimo service install or the service user is left for a Mac with Homebrew.
func TestHomebrewTemplateLines(t *testing.T) {
	t.Parallel()
	read := func(path string) string {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		// A checkout on Windows may have CRLF line ends.
		return strings.ReplaceAll(string(b), "\r\n", "\n")
	}
	formula := read(filepath.Join("homebrew", "massimo.rb.in"))
	template := read("env.template")
	// The pairs of the formula's list: a string to replace, a comma, and
	// what takes its place.
	pairs := regexp.MustCompile(`\[("(?:[^"\\]|\\.)*"),\s*("(?:[^"\\]|\\.)*")\]`).FindAllStringSubmatch(formula, -1)
	if len(pairs) == 0 {
		t.Fatal("the formula replaces nothing in env.template")
	}
	for _, p := range pairs {
		from, err1 := strconv.Unquote(p[1])
		to, err2 := strconv.Unquote(p[2])
		if err1 != nil || err2 != nil {
			t.Fatalf("%s: %v %v", p[0], err1, err2)
		}
		if !strings.Contains(template, from) {
			t.Errorf("env.template lacks %q, which the formula replaces", from)
		}
		template = strings.Replace(template, from, to, 1)
	}
	for _, wrong := range []string{"user _massimo", "massimo install -", "massimo service install", "with massimo user"} {
		// Comment lines joined, so that a name broken over two is found.
		if strings.Contains(strings.ReplaceAll(template, "\n# ", " "), wrong) {
			t.Errorf("Homebrew's settings template still says %q", wrong)
		}
	}
}
