// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// What a pull request's changed files reach (AP SteadyTests, D138-A and
// D139-A; GUIDELINES/project/CI.md, section 2): packaging/ci-reach.sh, which
// says whether the Debian package jobs and Race are needed (Race leaves the
// web UI's files that are no Go files out, the Debian jobs do not), the job
// reach that calls it, the path filters that leave markdown documents out,
// and What to test's use of them.

// reachBash returns bash, or skips where the platform has no bash or no Go,
// which ci-reach.sh asks for the packages a job builds: CI runs it on Linux.
func reachBash(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("CI runs ci-reach.sh on Linux")
	}
	for _, tool := range []string{"bash", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip("no " + tool)
		}
	}
	bash, _ := exec.LookPath("bash")
	return bash
}

// systemTool is the path of the tool as the system itself holds it, in
// /usr/bin or /bin, where a machine has it there; else where exec.LookPath
// finds it; else "". The first one on a PATH may be a wrapper that looks for
// the real one on the rest of the PATH, which a PATH cut down to one folder
// does not have.
func systemTool(tool string) string {
	for _, dir := range []string{"/usr/bin", "/bin"} {
		path := filepath.Join(dir, tool)
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0 {
			return path
		}
	}
	if path, err := exec.LookPath(tool); err == nil {
		return path
	}
	return ""
}

// reachSetup is a run of ci-reach.sh: the checkout it reads (CI_REACH_ROOT,
// the script's own where blank) and what it adds to the environment.
type reachSetup struct {
	root string
	env  []string
}

// reachAnswers is the two lines the script prints, and no others.
var reachAnswers = regexp.MustCompile(`^deb=(true|false)\nrace=(true|false)\n$`)

// run runs ci-reach.sh with the arguments, the text on its standard input.
func (s reachSetup) run(t *testing.T, stdin string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	script, err := filepath.Abs("ci-reach.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(reachBash(t), append([]string{script}, args...)...)
	cmd.Env = append(os.Environ(), s.env...)
	if s.root != "" {
		cmd.Env = append(cmd.Env, "CI_REACH_ROOT="+s.root)
	}
	cmd.Stdin = strings.NewReader(stdin)
	var o, e strings.Builder
	cmd.Stdout, cmd.Stderr = &o, &e
	err = cmd.Run()
	if exit, ok := err.(*exec.ExitError); ok {
		code = exit.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return o.String(), e.String(), code
}

// answer is the script's answer as "deb=<b> race=<b>", with its reasons: the
// whole run for the list given on its standard input, or, with a directory
// that prepare made, the half that decides. Whatever the list, it exits 0 and
// prints exactly the two answers.
func (s reachSetup) answer(t *testing.T, prepared, stdin string) (answer, reasons string) {
	t.Helper()
	args := []string{}
	if prepared != "" {
		args = append(args, "decide", prepared)
	}
	out, stderr, code := s.run(t, stdin, args...)
	m := reachAnswers.FindStringSubmatch(out)
	if code != 0 || m == nil {
		t.Fatalf("ci-reach.sh %v for %q = %q (exit %d, stderr %q), want exit 0 and the two answers", args, stdin, out, code, stderr)
	}
	return "deb=" + m[1] + " race=" + m[2], stderr
}

// prepare makes the closures once, for the lists that decide then reads.
func (s reachSetup) prepare(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if out, stderr, code := s.run(t, "", "prepare", dir); code != 0 || out != "" {
		t.Fatalf("ci-reach.sh prepare = %q (exit %d, stderr %q), want it to succeed and print nothing", out, code, stderr)
	}
	return dir
}

// reachCase is a list of changed files and the answers it must get: ""
// leaves the answer unchecked, where a test does not own it.
type reachCase struct {
	name      string
	files     []string
	deb, race string
}

// check asks for each case's answers of the closure that dir holds.
func (s reachSetup) check(t *testing.T, dir string, cases []reachCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, reasons := s.answer(t, dir, strings.Join(tc.files, "\n")+"\n")
			for k, want := range map[string]string{"deb": tc.deb, "race": tc.race} {
				if want != "" && !strings.Contains(got+" ", k+"="+want+" ") {
					t.Errorf("%v: %s, want %s=%s\n%s", tc.files, got, k, want, reasons)
				}
			}
		})
	}
}

// TestCIReachRealTree: against the project's own packages, a change of a
// tool no closure imports, of documents no Go file names and of the Android
// app reaches neither job, a change of a package, of an input of the jobs or
// of a file a Go test names reaches them, and a change of the web UI's files
// that are no Go files reaches the Debian package jobs alone (AP SteadyTests,
// D139-A). It needs the Go module cache, which go list reads the project's
// dependencies from: CI's is warm for it (the job reach runs setup-go, and go
// list fetches what is missing beside), a clean checkout offline cannot run
// it.
func TestCIReachRealTree(t *testing.T) {
	s := reachSetup{}
	dir := s.prepare(t)
	s.check(t, dir, []reachCase{
		{"a tool of the phone rig and its documents", []string{"app/README.md", "docs/testing.md", "tools/app-phone/README.md",
			"tools/app-phone/doc.go", "tools/app-phone/rig.sh", "tools/app-phone/rig_test.go"}, "false", "false"},
		{"the UI suite and its documents", []string{"tools/ui-test/README.md", "tools/ui-test/helpers.py", "tools/ui-test/test_x.py",
			"docs/ui-testing.md"}, "false", "false"},
		{"the Android app", []string{"app/android/x.kt"}, "false", "false"},
		{"another workflow", []string{".github/workflows/ui-soak.yml"}, "false", "false"},
		{"tools no closure imports", []string{"tools/helpers/x.go", "tools/identifiers/x.go"}, "false", "false"},
		{"a document nobody names", []string{"docs/roadmap.md", "CHANGELOG.d/Fixed/x.md"}, "false", "false"},
		{"the server", []string{"internal/server/x.go"}, "true", "true"},
		{"the store", []string{"internal/store/x.go"}, "true", "true"},
		{"the command", []string{"cmd/massimo/x.go"}, "true", ""},
		{"a package below a closure package, beside the unreached", []string{"tools/app-phone/x.go", "internal/update/mkmanifest/x.go"}, "true", "true"},
		{"a package of Race alone", []string{"internal/push/pushtest/x.go"}, "", "true"},
		{"the Go module", []string{"go.mod"}, "true", "true"},
		{"its sums", []string{"go.sum"}, "true", "true"},
		{"a workspace file, which GOWORK=off would hide from the lists", []string{"go.work"}, "true", "true"},
		{"the workspace's sums", []string{"go.work.sum"}, "true", "true"},
		{"a vendor directory at the root", []string{"vendor/modules.txt"}, "true", "true"},
		{"the Makefile", []string{"Makefile"}, "true", "true"},
		{"a file of packaging", []string{"packaging/x"}, "true", "true"},
		{"its document", []string{"packaging/README.md"}, "true", "true"},
		{"this workflow", []string{".github/workflows/ci.yml"}, "true", "true"},
		{"an action", []string{".github/actions/ui-bundle/action.yml"}, "true", "true"},
		// The web UI's files that are no Go files are no reason for Race
		// (AP SteadyTests, D139-A): the race detector watches Go code, and
		// Vet and test run the same Go tests without it. The Debian jobs
		// embed the web UI and count every file of it.
		{"the web UI's sources", []string{"internal/server/ui/src/x.tsx"}, "true", "false"},
		{"its scripts", []string{"internal/server/ui/components.js"}, "true", "false"},
		{"its style sheet", []string{"internal/server/ui/style.css"}, "true", "false"},
		{"its page", []string{"internal/server/ui/index.html"}, "true", "false"},
		{"a partial", []string{"internal/server/ui/partials/x.html"}, "true", "false"},
		{"its vendored script", []string{"internal/server/ui/vendor/x.js"}, "true", "false"},
		{"its vendored document", []string{"internal/server/ui/vendor/README.md"}, "true", "false"},
		{"its texts, images, manifest and word list", []string{"internal/server/ui/i18n/en.json", "internal/server/ui/brand/brand.svg",
			"internal/server/ui/brand/favicon.ico", "internal/server/ui/manifest.webmanifest", "internal/server/ui/words-en.txt"}, "true", "false"},
		{"a Go file of its directory", []string{"internal/server/ui/x.go"}, "true", "true"},
		{"a Go test file of its directory, beside its sources", []string{"internal/server/ui/src/x.tsx", "internal/server/ui/x_test.go"}, "true", "true"},
		{"its sources beside the server's Go files", []string{"internal/server/ui/src/x.tsx", "internal/server/foo.go"}, "true", "true"},
		{"the server's Go files alone", []string{"internal/server/foo.go"}, "true", "true"},
		{"its sources beside the Go module", []string{"internal/server/ui/src/x.tsx", "go.mod"}, "true", "true"},
		{"its sources beside a test of the UI suite", []string{"internal/server/ui/style.css", "tools/ui-test/test_x.py"}, "true", "false"},
		{"a file of the server that is no Go file", []string{"internal/server/private-suffixes.txt"}, "true", "true"},
		{"a file of the server whose name begins as the UI's directory", []string{"internal/server/ui-notes.txt"}, "true", "true"},
		{"a directory of the server that begins as the UI's", []string{"internal/server/uitools/x.js"}, "true", "true"},
		// Not part of that exclusion: the bundler and the vendored code.
		{"its bundler", []string{"tools/uibundle/main.go"}, "true", "true"},
		{"the vendored code", []string{"third_party/preact/x.js"}, "true", "true"},
		{"the vendored Go code", []string{"third_party/rsc-qr/coding/x.go"}, "true", "true"},
		{"the attributes of the checkout", []string{".gitattributes"}, "true", "true"},
		{"the ignore file, which only git reads", []string{".gitignore"}, "false", "false"},
		// Tests name README.md and LICENSE as words (a file name in a
		// comparison, the end of packaging/README.md, preact/LICENSE),
		// which no file at the root answers to.
		{"the root's documents and licence", []string{"README.md", "LICENSE", "CHANGELOG.md", "AGENTS.md"}, "false", "false"},
		{"a document a Go test names", []string{"docs/api-v1.md"}, "true", "true"},
		{"the OpenAPI file a Go test reads", []string{"docs/api-v1-openapi.yaml"}, "true", "true"},
		{"a file of the UI suite a Go test reads", []string{"tools/ui-test/greeting.txt"}, "true", "true"},
		{"one that reaches, among those that do not", []string{"tools/app-phone/rig.sh", "docs/testing.md", "internal/store/x.go"}, "true", "true"},
	})
	// What the script says of an answer is on its standard error.
	_, reasons := s.answer(t, dir, "tools/app-phone/rig.sh\ndocs/testing.md\n")
	wants(t, "reasons", reasons, "ci-reach: the Debian package jobs: none of the 2 changed files reaches what the job builds or tests.",
		"ci-reach: Race: none of the 2 changed files reaches what the job builds or tests.")
	_, reasons = s.answer(t, dir, "tools/app-phone/rig.sh\ninternal/store/x.go\n")
	wants(t, "reasons", reasons, "ci-reach: Race: internal/store/x.go lies below internal/store, a package the job builds or tests.")
	lacks(t, "reasons", reasons, "leaves out")
	// Race says which files it leaves out; the Debian jobs say what reaches them.
	_, reasons = s.answer(t, dir, "internal/server/ui/src/x.tsx\ninternal/server/ui/style.css\ntools/app-phone/rig.sh\n")
	wants(t, "reasons", reasons, "ci-reach: the Debian package jobs: internal/server/ui/src/x.tsx is an input of the job.",
		"ci-reach: Race: leaves out 2 of the 3 changed files, which lie below internal/server/ui/ and are no Go files.",
		"ci-reach: Race: none of the remaining 1 changed files reaches what the job builds or tests.")
	lacks(t, "reasons", reasons, "none of the 3 changed files")
	// Where all of them are left out, one line says so, with no "none of" after it.
	_, reasons = s.answer(t, dir, "internal/server/ui/src/x.tsx\ninternal/server/ui/style.css\n")
	wants(t, "reasons", reasons, "ci-reach: Race: leaves out all 2 changed files, which lie below internal/server/ui/ and are no Go files.\n")
	lacks(t, "reasons", reasons, "Race: none of", "Race: leaves out 2 of")
	_, reasons = s.answer(t, dir, "internal/server/ui/src/x.tsx\ninternal/server/foo.go\n")
	wants(t, "reasons", reasons, "ci-reach: Race: leaves out 1 of the 2 changed files, which lie below internal/server/ui/ and are no Go files.",
		"ci-reach: Race: internal/server/foo.go lies below internal/server, a package the job builds or tests.")
}

// reachFixtureFiles is a small module for ci-reach.sh to read, by path: the
// Makefile names its packages (the Debian package's cmd/app, Race's lib and
// extra; a note and a recipe that mention RACEPKGS assign nothing),
// cmd/app embeds a file no checkout holds (the web UI's bundle), lib imports
// a package of its own for the race detector alone and one each for arm and
// arm64, and lib's test imports a package of its own and reads files across
// the module, two of the web UI's among them (one by its path, the directory
// by its name).
func reachFixtureFiles() map[string]string {
	return map[string]string{
		"go.mod": "module fx\n\ngo 1.21\n",
		"Makefile": "PKG = ./cmd/app\n# RACEPKGS += ./tool is a note, no assignment\nRACEPKGS = ./lib ./extra\n" +
			"race:\n\tgo test -race $(RACEPKGS) # not an assignment either\n",
		"cmd/app/main.go": `package main

import (
	_ "embed"

	_ "fx/lib"
)

//go:embed ui/gen.js
var gen string

func main() { _ = gen }
`,
		"lib/lib.go":           "package lib\n\nimport _ \"fx/deep\"\n",
		"lib/racey.go":         "//go:build race\n\npackage lib\n\nimport _ \"fx/racedep\"\n",
		"lib/arm.go":           "//go:build arm\n\npackage lib\n\nimport _ \"fx/armdep\"\n",
		"lib/arm64.go":         "//go:build arm64\n\npackage lib\n\nimport _ \"fx/arm64dep\"\n",
		"lib/r_race_test.go":   "//go:build race\n\npackage lib\n\nimport _ \"fx/raceonly\"\n",
		"raceonly/raceonly.go": "package raceonly\n",
		"deep/deep.go":         "package deep\n",
		"racedep/racedep.go":   "package racedep\n",
		"armdep/armdep.go":     "package armdep\n",
		"arm64dep/dep.go":      "package arm64dep\n",
		"lib/inner/inner.go":   "package inner\n",
		"extra/extra.go":       "package extra\n",
		"tool/tool.go":         "package tool\n",
		"testonly/t.go":        "package testonly\n",
		"lib/lib_test.go": `package lib

import (
	"os"
	"testing"

	_ "fx/testonly"
)

// notes/commented.txt is named in a comment alone.
func TestReads(t *testing.T) {
	for _, p := range []string{"../data/spec.txt", "../data/a+b.txt", "../assets/sub", "../docs/named.md", "../README.md", "/ROOTFILE.cfg",
		"../internal/server/ui/named.html", "../internal/server/ui"} {
		_, _ = os.ReadFile(p)
	}
	// Words that are no path to a file of the root: a name in a comparison,
	// the end of another path.
	for _, w := range []string{"LICENSE", "preact/LICENSE", "NOTICE.txt"} {
		_ = w
	}
}
`,
	}
}

// reachFixture writes the module, its files changed as edits say (a blank
// text removes one), and returns its directory, with the setup that reads it
// without the network or another Go.
func reachFixture(t *testing.T, edits map[string]string) reachSetup {
	t.Helper()
	root := t.TempDir()
	files := reachFixtureFiles()
	for name, text := range edits {
		files[name] = text
	}
	for name, text := range files {
		if text == "" {
			continue
		}
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return reachSetup{root: root, env: []string{"GOFLAGS=", "GOTOOLCHAIN=local", "GOPROXY=off", "GOWORK=off"}}
}

// TestCIReachRules: the rules of the script on a module of its own: the
// packages are the Makefile's, a test's imports count, any file below a
// closure package reaches, so does one that a Go file names in code but not
// in a comment, by its path or, but for a document, by a directory of it;
// the web UI's files that are no Go files reach the Debian jobs and not Race;
// the bundle that git does not hold is no error.
func TestCIReachRules(t *testing.T) {
	s := reachFixture(t, nil)
	s.check(t, s.prepare(t), []reachCase{
		{"the command: Debian alone", []string{"cmd/app/x.go"}, "true", "false"},
		{"a package it imports", []string{"deep/x.go"}, "true", "true"},
		{"a package that a test of Race's imports", []string{"testonly/x.go"}, "false", "true"},
		{"Race's own", []string{"extra/x.go"}, "false", "true"},
		{"a package that nothing imports", []string{"tool/x.go"}, "false", "false"},
		{"a package below a closure package", []string{"lib/inner/x.go"}, "true", "true"},
		{"a testdata file there", []string{"lib/testdata/x.json"}, "true", "true"},
		{"a file named by its path", []string{"data/spec.txt"}, "true", "true"},
		{"one named, its dot no pattern", []string{"data/specXtxt"}, "false", "false"},
		{"one named, its plus no pattern", []string{"data/a+b.txt", "data/aab.txt"}, "true", "true"},
		{"another only", []string{"data/aab.txt"}, "false", "false"},
		{"a longer name", []string{"data/spec.txts"}, "false", "false"},
		{"a name ending the first's", []string{"xdata/spec.txt"}, "false", "false"},
		{"a directory named as a whole", []string{"assets/sub/x.bin"}, "true", "true"},
		{"one that is not", []string{"assets/subx/x.bin", "assets/other/x.bin"}, "false", "false"},
		{"a document named by its path", []string{"docs/named.md"}, "true", "true"},
		{"a document in the directory of another", []string{"docs/other.md"}, "false", "false"},
		{"a document in a directory a Go file names", []string{"assets/sub/note.md"}, "false", "false"},
		{"a file a comment names", []string{"notes/commented.txt"}, "false", "false"},
		{"a package for the race detector alone", []string{"racedep/x.go"}, "false", "true"},
		{"a package that a test for the race detector alone imports", []string{"raceonly/x.go"}, "false", "true"},
		{"a package for arm alone", []string{"armdep/x.go"}, "true", "false"},
		{"a package for arm64 alone", []string{"arm64dep/x.go"}, "true", "false"},
		{"a root file, named as a path that climbs to it", []string{"README.md"}, "true", "true"},
		{"a root file as the tail of a join (dir + \"/ROOTFILE.cfg\")", []string{"ROOTFILE.cfg"}, "false", "false"},
		{"root files named as bare words", []string{"LICENSE", "NOTICE.txt"}, "false", "false"},
		{"the Go module", []string{"go.mod"}, "true", "true"},
		{"its sums", []string{"go.sum"}, "true", "true"},
		{"a workspace file", []string{"go.work"}, "true", "true"},
		{"the workspace's sums", []string{"go.work.sum"}, "true", "true"},
		{"a vendor directory at the root", []string{"vendor/modules.txt"}, "true", "true"},
		{"the Makefile", []string{"Makefile"}, "true", "true"},
		{"the attributes of the checkout", []string{".gitattributes"}, "true", "true"},
		{"the ignore file", []string{".gitignore"}, "false", "false"},
		{"packaging", []string{"packaging/x"}, "true", "true"},
		{"this workflow", []string{".github/workflows/ci.yml"}, "true", "true"},
		{"another", []string{".github/workflows/other.yml"}, "false", "false"},
		{"an action", []string{".github/actions/a/action.yml"}, "true", "true"},
		// The web UI's files that are no Go files reach the Debian jobs alone
		// (AP SteadyTests, D139-A), named by a Go file of the closure or not:
		// they are left out of Race's list before any of its rules.
		{"the web UI: the Debian jobs alone", []string{"internal/server/ui/x.html"}, "true", "false"},
		{"a file of the web UI that a Go file names by its path", []string{"internal/server/ui/named.html"}, "true", "false"},
		{"a file of the web UI that a Go file names, beside one that reaches neither", []string{"internal/server/ui/named.html", "tool/x.go"}, "true", "false"},
		{"a file of the web UI in the directory a Go file names", []string{"internal/server/ui/src/other.tsx"}, "true", "false"},
		{"a Go file of the web UI's directory", []string{"internal/server/ui/x.go"}, "true", "true"},
		{"a Go test file of the web UI's directory", []string{"internal/server/ui/src/x_test.go"}, "true", "true"},
		// A Go file is one whose path ends in .go: no more, no less.
		{"a leftover of a Go file there", []string{"internal/server/ui/a.go.orig"}, "true", "false"},
		{"a file below a directory there named like a Go file", []string{"internal/server/ui/dir.go/x.tsx"}, "true", "false"},
		{"a file there that is only the extension", []string{"internal/server/ui/.go"}, "true", "true"},
		{"the web UI beside a Go file of Race's closure", []string{"internal/server/ui/x.html", "lib/x.go"}, "true", "true"},
		{"the web UI beside one that reaches neither", []string{"internal/server/ui/x.html", "tool/x.go"}, "true", "false"},
		{"the web UI beside the Go module", []string{"internal/server/ui/x.html", "go.mod"}, "true", "true"},
		{"the web UI beside the Makefile", []string{"internal/server/ui/x.html", "Makefile"}, "true", "true"},
		{"the web UI beside a file of packaging", []string{"internal/server/ui/x.html", "packaging/x"}, "true", "true"},
		{"a directory that only begins as the web UI's", []string{"internal/server/ui-x/x.html"}, "false", "false"},
		{"a web UI's directory below a package of the closure", []string{"lib/internal/server/ui/x.html"}, "true", "true"},
		{"its bundler", []string{"tools/uibundle/x.go"}, "true", "true"},
		{"the vendored code", []string{"third_party/x/y.go"}, "true", "true"},
		{"a rename: the old path and the new", []string{"tool/old.go", "cmd/app/new.go"}, "true", "false"},
	})
}

// TestCIReachRootPackage: a package at the module's root holds every file
// below it.
func TestCIReachRootPackage(t *testing.T) {
	s := reachFixture(t, map[string]string{"root.go": "package fx\n", "lib/lib.go": "package lib\n\nimport _ \"fx\"\n"})
	s.check(t, s.prepare(t), []reachCase{{"a file of a tool", []string{"tool/x.go"}, "true", "true"}})
}

// TestCIReachMakefileSimpleAssignment: a variable assigned exactly once with
// := is read like one assigned with =.
func TestCIReachMakefileSimpleAssignment(t *testing.T) {
	s := reachFixture(t, map[string]string{"Makefile": "PKG := ./cmd/app\nRACEPKGS := ./lib ./extra\n"})
	s.check(t, s.prepare(t), []reachCase{
		{"a package of neither", []string{"tool/x.go"}, "false", "false"},
		{"Race's own", []string{"extra/x.go"}, "false", "true"},
		{"the command", []string{"cmd/app/x.go"}, "true", "false"},
	})
}

// TestCIReachFailsSafe: where the script cannot tell, it answers true for
// both jobs, says why on its standard error and exits 0, and the step reads
// an answer that is not exactly false as true.
func TestCIReachFailsSafe(t *testing.T) {
	const both = "deb=true race=true"
	fakeGo := func(t *testing.T, script string) []string {
		bin := t.TempDir()
		if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
		return []string{"PATH=" + bin + string(os.PathListSeparator) + os.Getenv("PATH")}
	}
	// A PATH of one folder that holds the tools the script needs and no go.
	// The tools are the system's own: a wrapper that is first on the PATH of
	// the machine running the test (a Claude Code session puts one in front of
	// rm, which runs "the next rm on PATH") would be linked in rm's place, and
	// a wrapper that finds no other rm on this PATH fails with "rm: command
	// not found", exit 127, in every run of the script. Not every one does:
	// some fall back on /bin/rm.
	noGo := func(t *testing.T) []string {
		bin := t.TempDir()
		for _, tool := range []string{"bash", "sed", "awk", "grep", "sort", "head", "tail", "tr", "cat", "mktemp", "rm", "timeout", "dirname"} {
			if from := systemTool(tool); from != "" {
				if err := os.Symlink(from, filepath.Join(bin, tool)); err != nil {
					t.Fatal(err)
				}
			}
		}
		return []string{"PATH=" + bin}
	}
	good := reachFixture(t, nil)
	for _, tc := range []struct {
		name   string
		setup  reachSetup
		reason string
	}{
		{"an error of go list that is no missing embed", reachFixture(t, map[string]string{"lib/lib.go": "package lib\n\nimport _ \"fx/missing\"\n"}),
			"ci-reach: go list"},
		{"a root that is no checkout", reachSetup{root: t.TempDir(), env: good.env}, "is no checkout of the project"},
		{"no PKG in the Makefile", reachFixture(t, map[string]string{"Makefile": "RACEPKGS = ./lib\n"}), "the Makefile assigns PKG in 0 places"},
		{"a package list the script was not made to read", reachFixture(t, map[string]string{"Makefile": "PKG = $(shell echo ./cmd/app)\nRACEPKGS = ./lib\n"}),
			"the Makefile's PKG is not VAR = value at the start of a line, or is empty, or has a character"},
		{"an exported variable", reachFixture(t, map[string]string{"Makefile": "PKG = ./cmd/app\nexport RACEPKGS = ./lib\n"}),
			"the Makefile's RACEPKGS is not VAR = value at the start of a line"},
		// What a Makefile may add to a variable after its first line: Race
		// would test more than the script's closure holds.
		{"RACEPKGS added to later", reachFixture(t, map[string]string{"Makefile": "PKG = ./cmd/app\nRACEPKGS = ./lib\nRACEPKGS += ./tool\n"}),
			"the Makefile assigns RACEPKGS in 2 places"},
		{"RACEPKGS set again", reachFixture(t, map[string]string{"Makefile": "PKG = ./cmd/app\nRACEPKGS = ./lib\nRACEPKGS := ./tool\n"}),
			"the Makefile assigns RACEPKGS in 2 places"},
		{"RACEPKGS set if unset", reachFixture(t, map[string]string{"Makefile": "PKG = ./cmd/app\nRACEPKGS = ./lib\nRACEPKGS ?= ./tool\n"}),
			"the Makefile assigns RACEPKGS in 2 places"},
		{"RACEPKGS set for a target", reachFixture(t, map[string]string{"Makefile": "PKG = ./cmd/app\nRACEPKGS = ./lib\nrace: RACEPKGS = ./tool\n"}),
			"the Makefile assigns RACEPKGS in 2 places"},
		{"PKG set again", reachFixture(t, map[string]string{"Makefile": "PKG = ./cmd/app\nRACEPKGS = ./lib\nPKG += ./tool\n"}),
			"the Makefile assigns PKG in 2 places"},
		{"an included file", reachFixture(t, map[string]string{"Makefile": "PKG = ./cmd/app\nRACEPKGS = ./lib\n-include more.mk\n"}),
			"the Makefile includes another file"},
		{"a go that fails", reachSetup{root: good.root, env: append(slices.Clone(good.env), fakeGo(t, "#!/bin/sh\nexit 1\n")...)}, "go list failed"},
		{"a go that lists nothing", reachSetup{root: good.root, env: append(slices.Clone(good.env), fakeGo(t, "#!/bin/sh\nexit 0\n")...)},
			"go list gave no package of the repository"},
		{"no go", reachSetup{root: good.root, env: append(slices.Clone(good.env), noGo(t)...)}, "no go on the PATH"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, reasons := tc.setup.answer(t, "", "tool/x.go\n")
			if got != both {
				t.Errorf("answer = %s, want %s", got, both)
			}
			wants(t, "reasons", reasons, tc.reason, "the Debian package jobs and Race are needed")
		})
	}
	dir := good.prepare(t)
	for _, tc := range []struct{ name, list string }{
		{"no file", ""},
		{"no more than blank lines", "\n\n"},
		{"an absolute path", "/etc/passwd\n"},
		{"a path from above", "../x/y.go\n"},
		{"a path through above", "tool/../x.go\n"},
		{"a path from here", "./tool/x.go\n"},
		{"a quoted path", "\"tool/x y.go\"\n"},
		{"a backslash", "tool\\x.go\n"},
		{"a tab", "tool/x\ty.go\n"},
		{"one unexpected among the usual", "tool/x.go\n/abs\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, reasons := good.answer(t, dir, tc.list)
			if got != both {
				t.Errorf("answer = %s, want %s", got, both)
			}
			wants(t, "reasons", reasons, "the Debian package jobs and Race are needed")
		})
	}
	// A directory that holds no closure, as where prepare failed.
	if got, _ := good.answer(t, t.TempDir(), "tool/x.go\n"); got != both {
		t.Errorf("answer without a prepared closure = %s, want %s", got, both)
	}
}

// reachStep is one run of ci.yml's step "Reach of the change", with what it
// left.
type reachStep struct {
	log, summary, stdin string
	outputs             map[string]string
	ok                  bool
}

// runReachStep runs the step as the job reach runs it on a pull request, in
// a scratch repository: main, with the script given as packaging/ci-reach.sh
// (none where blank), which records its standard input in the file that
// RECORD stands for; a branch that changes the files given, one a line; and
// their merge checked out, as GitHub gives it. A repository of a single
// commit, with no first parent, where noParent is set.
func runReachStep(t *testing.T, script, changed string, noParent bool) reachStep {
	t.Helper()
	r := newScratchRepo(t)
	record := filepath.Join(t.TempDir(), "stdin")
	if script != "" {
		r.write(t, "packaging/ci-reach.sh", strings.ReplaceAll(script, "RECORD", strconv.Quote(record)))
	}
	r.write(t, "README", "base\n")
	r.commit(t, "base")
	if !noParent {
		r.git(t, "checkout", "-q", "-b", "feature")
		for _, file := range strings.Split(changed, "\n") {
			r.write(t, file, "changed\n")
		}
		r.commit(t, "head")
		r.git(t, "checkout", "-q", "main")
		r.git(t, "merge", "-q", "--no-ff", "-m", "merge", "feature")
	}
	temp := t.TempDir()
	summary, outputs := filepath.Join(temp, "summary.md"), filepath.Join(temp, "outputs")
	// As GitHub runs a step with an explicit bash: its flags, the script in -c.
	cmd := exec.Command(scriptShell(t), "--noprofile", "--norc", "-eo", "pipefail", "-c", stepScript(t, "ci.yml", "Reach of the change"))
	cmd.Dir = r.dir
	cmd.Env = append(slices.Clone(r.env), "GITHUB_STEP_SUMMARY="+summary, "GITHUB_OUTPUT="+outputs, "RUNNER_TEMP="+temp)
	out, err := cmd.CombinedOutput()
	if _, isExit := err.(*exec.ExitError); err != nil && !isExit {
		t.Fatal(err)
	}
	read := func(path string) string {
		b, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return string(b)
	}
	run := reachStep{log: string(out), summary: read(summary), stdin: read(record), outputs: map[string]string{}, ok: err == nil}
	for _, line := range strings.Split(read(outputs), "\n") {
		if k, v, found := strings.Cut(line, "="); found {
			run.outputs[k] = v
		}
	}
	return run
}

// fakeReach is ci-reach.sh as the step calls it: it records its standard
// input, prints the answers given, a reason on standard error, and exits with
// the status given.
func fakeReach(stdout string, status int) string {
	return "#!/usr/bin/env bash\ncat >RECORD\nprintf '%b' " + strconv.Quote(stdout) + "\necho 'ci-reach: the reason' >&2\nexit " + strconv.Itoa(status) + "\n"
}

// TestCIReachStep: the step of the job reach gives the Debian package jobs
// and Race the answers of packaging/ci-reach.sh, hands it every file of the
// change, documents among them, and takes an answer that is not exactly false
// for true, which its summary says in the words of What to test's table.
func TestCIReachStep(t *testing.T) {
	run := runReachStep(t, fakeReach("deb=false\nrace=true\n", 0), "tools/app-phone/rig.sh\napp/README.md", false)
	if !run.ok {
		t.Fatalf("the step failed:\n%s", run.log)
	}
	if run.outputs["deb"] != "false" || run.outputs["race"] != "true" || len(run.outputs) != 2 {
		t.Errorf("outputs = %v, want deb=false and race=true alone\n%s", run.outputs, run.log)
	}
	wants(t, "summary", run.summary, "### Debian package jobs and Race\n", "- the reason\n",
		"| deb | `false` | Debian package is not needed for this change: skipped |", "| race | `true` | Race runs |")
	if want := "app/README.md\ntools/app-phone/rig.sh\n"; run.stdin != want {
		t.Errorf("ci-reach.sh read %q, want every file of the change, documents too: %q", run.stdin, want)
	}
	run = runReachStep(t, fakeReach("deb=false\nrace=false\n", 0), "tools/app-phone/rig.sh", false)
	if run.outputs["deb"] != "false" || run.outputs["race"] != "false" {
		t.Errorf("outputs = %v, want both false\n%s", run.outputs, run.log)
	}
	for _, tc := range []struct{ name, script string }{
		{"a script that fails after its answer", fakeReach("deb=false\nrace=false\n", 1)},
		{"an answer that is no word of its own", fakeReach("deb=no\nrace=1\n", 0)},
		{"an answer with a blank after it", fakeReach("deb=false \nrace=false \n", 0)},
		{"an answer for another word", fakeReach("web=false\nrace=maybe\n", 0)},
		{"no answer", fakeReach("", 0)},
		{"a script that is none", "#!/usr/bin/env bash\nexit 127\n"},
		{"no script", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := runReachStep(t, tc.script, "tools/app-phone/rig.sh", false)
			if !run.ok {
				t.Fatalf("the step failed, which would fail the job:\n%s", run.log)
			}
			if run.outputs["deb"] != "true" || run.outputs["race"] != "true" {
				t.Errorf("outputs = %v, want both true\n%s", run.outputs, run.log)
			}
			wants(t, "summary", run.summary, "| deb | `true` | Debian package runs |", "| race | `true` | Race runs |")
		})
	}
	// A checkout that has no first parent gives the script no list, which
	// the real script answers true for (it fails safe on none).
	run = runReachStep(t, fakeReach("deb=false\nrace=false\n", 0), "", true)
	if run.stdin != "\n" {
		t.Errorf("ci-reach.sh read %q where the diff fails, want an empty list", run.stdin)
	}
	// The real script, in a repository that holds no module.
	script, err := os.ReadFile("ci-reach.sh")
	if err != nil {
		t.Fatal(err)
	}
	run = runReachStep(t, string(script), "tools/app-phone/rig.sh", false)
	if run.outputs["deb"] != "true" || run.outputs["race"] != "true" {
		t.Errorf("outputs = %v, want both true\n%s", run.outputs, run.log)
	}
	wants(t, "summary", run.summary, "no closure could be made", "the Debian package jobs and Race are needed")
}

// TestCIPathFiltersIgnoreDocuments: What to test does not match a markdown
// document against the path filters of the UI, LAN, macOS, Windows, Android,
// App core and Backup targets jobs, each document here one of a directory its filter
// takes whole, and still matches the files beside them; a document of the web
// UI's directory counts, as the app's bundle takes what the directory holds.
func TestCIPathFiltersIgnoreDocuments(t *testing.T) {
	all := func(v string) map[string]string {
		return map[string]string{"ui": v, "lan": v, "app": v, "core": v, "macos": v, "windows": v, "target": v}
	}
	for _, tc := range []struct {
		name, files string
		want        map[string]string
	}{
		{"documents of every filter's directory", "app/README.md\napp/core/NOTES.md\ntools/app-emulator/README.md\ntools/ui-test/README.md\ntools/lan-test/README.md\n" +
			"tools/target-test/README.md\ntools/workdir/README.md\ntools/uibundle/README.md\ntools/ui-test/notes/x.md\n" +
			"internal/install/NOTES.md\ninternal/cubelan/NOTES.md\ninternal/serverbackup/NOTES.md\ninternal/announce/NOTES.md\n" +
			"internal/server/NOTES.md\ndocs/testing.md\npackaging/README.md\nthird_party/preact/README.md", all("false")},
		{"the files beside them", "app/android/x.kt\ntools/ui-test/test_x.py\ninternal/install/x.go\ninternal/cubelan/x.go\ninternal/serverbackup/x.go", all("true")},
		{"a document of the web UI's directory", "internal/server/ui/notes.md",
			map[string]string{"ui": "true", "app": "true", "core": "false", "lan": "false", "macos": "false", "windows": "false", "target": "false"}},
		{"one of its vendored code, which the app leaves out", "internal/server/ui/vendor/README.md",
			map[string]string{"ui": "true", "app": "false"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run, _ := runWhatToTestOnPullRequest(t, "", tc.files)
			wantOutputs(t, run, tc.want)
		})
	}
	// A rename lists both its paths: the old one, a file of a filter's
	// directory, counts as changed.
	wants(t, "ci.yml", stepScript(t, "ci.yml", "What to test"), "git diff --no-renames --name-only HEAD^1 HEAD")
}

// TestCIReachJobWiring: the job reach asks the script on a pull request that
// tests code and no record holds, with its own Go (the version the other jobs
// pin, its setup allowed to fail: the script answers true without Go), and
// exports the two answers; Race and the Debian package jobs read them beside
// the words of a manual run, and All tests passed waits for the job, whose
// failure it does not take for a pass; What to test has neither the Go nor
// the answers; every answer a job's condition reads is an output of the job
// that gives it.
func TestCIReachJobWiring(t *testing.T) {
	ci := readWorkflow(t, "ci.yml")
	for _, tc := range []struct {
		job, step string
		reads     []string
	}{
		{"changes", "what", []string{"left", "tested", "target"}},
		{"reach", "reach", []string{"deb", "race"}},
	} {
		read := regexp.MustCompile(`needs\.` + tc.job + `\.outputs\.([a-z_]+)`)
		seen := map[string]bool{}
		for _, m := range read.FindAllStringSubmatch(ci, -1) {
			seen[m[1]] = true
		}
		for _, answer := range tc.reads {
			if !seen[answer] {
				t.Errorf("no job of ci.yml reads %s's answer %s: the guard read too little", tc.job, answer)
			}
		}
		for answer := range seen {
			if want := "\n      " + answer + ": ${{ steps." + tc.step + ".outputs." + answer + " }}\n"; !strings.Contains(workflowJob(t, ci, tc.job), want) {
				t.Errorf("ci.yml reads needs.%s.outputs.%s, which the job does not export: it lacks %q", tc.job, answer, want)
			}
		}
	}
	setupGo := regexp.MustCompile(`uses: (actions/setup-go@[0-9a-f]{40} # v[0-9.]+)\n`)
	pinned := setupGo.FindStringSubmatch(workflowJob(t, ci, "test"))
	if pinned == nil {
		t.Fatal("Vet and test has no pinned setup-go")
	}
	reach := workflowJob(t, ci, "reach")
	wants(t, "the job reach", reach, "\n    needs: changes\n",
		"- uses: "+pinned[1]+"\n        continue-on-error: true\n        with:\n          go-version: ${{ env.GO_VERSION }}\n          check-latest: true\n          cache: false\n")
	if strings.Index(reach, "actions/setup-go@") > strings.Index(reach, "- name: Reach of the change") {
		t.Error("the step of reach runs before the job has its Go")
	}
	cond := ciJobIf(t, "reach")
	wants(t, "reach's condition", cond, "!cancelled()", "github.event_name == 'pull_request'", "needs.changes.outputs.suite != 'false'",
		"needs.changes.outputs.code != 'false'", "needs.changes.outputs.tested != 'true'")
	changes := workflowJob(t, ci, "changes")
	lacks(t, "What to test's job", changes, "uses: actions/setup-go", "\n      deb:", "\n      race:", "ci-reach.sh <<<", "job_row deb", "job_row race")
	for id, word := range map[string]string{"race": "race", "deb": "deb"} {
		cond := ciJobIf(t, id)
		wants(t, id+"'s condition", cond, "!cancelled()", "needs.reach.outputs."+word+" != 'false'", "!contains(needs.changes.outputs.left, ',"+word+",')",
			"needs.changes.outputs.suite != 'false'", "needs.changes.outputs.code != 'false'", "needs.changes.outputs.tested != 'true'")
		lacks(t, id+"'s condition", cond, "needs.changes.outputs."+word)
		wants(t, id+"'s job", workflowJob(t, ci, id), "\n    needs: [ changes, reach ]\n")
	}
	// The verdict job waits for it, and its jq does not take a failure for a pass.
	tests := workflowJob(t, ci, "tests")
	wants(t, "All tests passed", tests, "\n    needs: [ changes, reach, test, ")
	wants(t, "All tests passed", tests, `.value.result == "success" or .value.result == "skipped"`)
}
