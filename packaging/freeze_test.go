// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestMakeFreeze: make freeze hands the cut of a line to the guidelines'
// changelog.sh freeze, in a repository of its own with a bare origin of its
// own, and never to this one's: the branch of the line and the next release
// line reach origin in one push, the recipe adds the checks the tool does not
// have and prints the migration number the line leaves to main.
func TestMakeFreeze(t *testing.T) {
	t.Parallel()
	makeCmd, err := exec.LookPath("make")
	if err != nil {
		t.Skip("no make")
	}
	tool, err := filepath.Abs(filepath.Join("..", "GUIDELINES", "shared", "tools", "changelog.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(tool); err != nil {
		t.Skip("GUIDELINES/shared has no tools/changelog.sh here: fill the submodule to run this")
	}
	makefile, err := filepath.Abs(filepath.Join("..", "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	r := newVersionRepo(t)
	files := map[string]string{
		"GUIDELINES/config.ini": "[guidelines]\n\troot = GUIDELINES\n\tshared = GUIDELINES/shared\n" +
			"[project]\n\tname = X\n\tshipped = cmd/**\n\tshipped = :!packaging/line\n\tchangelog = CHANGELOG.md\n" +
			"[changelog \"CHANGELOG.md\"]\n\tfragments = required\n\trelease-line-file = packaging/line\n" +
			"[commit]\n\tformat = conventional\n\tcomponent = required\n\tkeywords = conventional\n\tattribution = assisted-by\n",
		"CHANGELOG.md":   "# Changelog\n\n## [Unreleased]\n",
		"packaging/line": "0.19\n",
		"internal/store/migrations/0099_older.sql":    "-- older\n",
		"internal/store/migrations/0123_the_last.sql": "-- last\n",
		"internal/store/migrations/notamigration.txt": "x\n",
	}
	for name, content := range files {
		path := filepath.Join(r.dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r.git("add", "-A")
	r.git("commit", "-q", "-m", "first")
	r.tag("v0.18.0-alpha.2")
	r.commit(1)
	base := r.git("rev-parse", "HEAD")
	origin := filepath.Join(filepath.Dir(r.dir), "origin.git")
	r.git("init", "-q", "--bare", "-b", "main", origin)
	r.git("remote", "add", "origin", origin)
	r.git("push", "-q", "origin", "main", "--tags")

	// freeze runs the target here, with the guidelines' tool of this
	// checkout, and returns what it said.
	freeze := func(args ...string) (string, error) {
		t.Helper()
		return r.run("", makeCmd, append([]string{"-s", "--no-print-directory", "-f", makefile, "CHANGELOG_SH=" + tool}, args...)...)
	}
	// originHas is the commit origin has at a branch, "" for none.
	originHas := func(branch string) string {
		t.Helper()
		out := r.git("ls-remote", "origin", "refs/heads/"+branch)
		sha, _, _ := strings.Cut(out, "\t")
		return sha
	}
	refuses := func(what string, wantOut string, args ...string) {
		t.Helper()
		out, err := freeze(args...)
		if err == nil || !strings.Contains(out, wantOut) {
			t.Errorf("%s: make %s = %q, %v; want a refusal naming %q", what, strings.Join(args, " "), out, err, wantOut)
		}
	}

	// The word and the line: nothing is read from origin for these.
	refuses("no line", "make freeze <x.y> cuts maint/<x.y> at main", "freeze")
	refuses("two lines", "one line", "freeze", "0.19", "0.20")
	refuses("two spellings", "not both", "freeze", "0.20", "FREEZE=0.19")
	refuses("not a line", "is no line", "freeze", "019")
	refuses("not a line", "is no line", "freeze", "1")
	refuses("not a line", "is no line", "freeze", "FREEZE=0.19.1")
	if originHas("maint/0.19") != "" {
		t.Fatal("a refusal pushed the branch")
	}
	// The tool of the guidelines is the one thing it cannot do without.
	if out, err := r.run("", makeCmd, "-s", "--no-print-directory", "-f", makefile, "CHANGELOG_SH="+tool+".gone", "freeze", "0.19"); err == nil ||
		!strings.Contains(out, "is missing; git submodule update --init GUIDELINES/shared") {
		t.Errorf("without the tool: %q, %v", out, err)
	}

	// A line is cut at main, as the old target cut it at origin/main.
	r.git("checkout", "-q", "-b", "topic")
	refuses("not on main", "a line is cut at main", "freeze", "0.19")
	r.git("checkout", "-q", "--detach")
	refuses("detached", "a detached HEAD", "freeze", "0.19")
	r.git("checkout", "-q", "main")

	// The dry run reads origin and writes nothing, and still names what is
	// left to do after the freeze.
	out, err := freeze("freeze", "0.19", "DRY=1")
	if err != nil {
		t.Fatalf("make freeze 0.19 DRY=1: %v: %s", err, out)
	}
	for _, want := range []string{
		"main's next store migration is 0200, the last being 0123",
		"completions and fixes for 0.19 target maint/0.19",
		"main would build 0.20 from here on",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the dry run's output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "main builds") {
		t.Errorf("the dry run says what happened, not what would:\n%s", out)
	}
	if got := originHas("maint/0.19"); got != "" {
		t.Fatalf("the dry run pushed maint/0.19: %s", got)
	}
	if got := originHas("main"); got != base {
		t.Fatalf("the dry run moved origin's main to %s", got)
	}

	// The freeze: the branch at the base, and main moved on to the next
	// line by one commit that changes the line file alone, made as the
	// tool makes it; no local ref moves.
	out, err = freeze("freeze", "0.19", "ASSISTED_BY=claude-code:test-model")
	if err != nil {
		t.Fatalf("make freeze 0.19: %v: %s", err, out)
	}
	if !strings.Contains(out, "main builds 0.20 from here on") || strings.Contains(out, "would") {
		t.Errorf("the freeze's output does not say that main builds 0.20 now:\n%s", out)
	}
	if got := originHas("maint/0.19"); got != base {
		t.Errorf("origin's maint/0.19 is %q, want the base %s", got, base)
	}
	if got := r.git("rev-parse", "main"); got != base {
		t.Errorf("the local main moved to %s", got)
	}
	r.git("fetch", "-q", "origin")
	if got := r.git("log", "-1", "--format=%s", "origin/main"); got != "chore(packaging): The release line moves to 0.20" {
		t.Errorf("the commit's title: %q", got)
	}
	if got := r.git("rev-parse", "origin/main^"); got != base {
		t.Errorf("origin/main follows %s, want the base %s", got, base)
	}
	if got := r.git("diff", "--name-only", base, "origin/main"); got != "packaging/line" {
		t.Errorf("the commit changes %q, want the line file alone", got)
	}
	if got := r.git("show", "origin/main:packaging/line"); got != "0.20" {
		t.Errorf("main's line file says %q, want 0.20", got)
	}
	if got := r.git("show", "origin/maint/0.19:packaging/line"); got != "0.19" {
		t.Errorf("the branch's line file says %q, want 0.19", got)
	}
	if got := r.git("log", "-1", "--format=%B", "origin/main"); !strings.HasSuffix(strings.TrimSpace(got), "Assisted-by: claude-code:test-model") {
		t.Errorf("the commit does not end with the trailer: %q", got)
	}

	// A line is frozen once: main says the next one now, and a branch origin
	// has is no second line's. A bullet waiting in [Unreleased] belongs to
	// no line either; the tool says so and nothing is pushed.
	r.git("merge", "-q", "--ff-only", "origin/main")
	refuses("frozen twice", "says release line 0.20, and 0.19 is asked", "freeze", "0.19")
	// The tool's own message comes first, and the target does not word a
	// failure as a refusal: the tool stops for other reasons than refusing.
	refuses("the tool's exit", "changelog.sh stopped (exit 2), its message above; nothing was pushed", "freeze", "0.19")
	r.git("push", "-q", "origin", "main:refs/heads/maint/0.20")
	refuses("a branch origin has", "maint/0.20", "freeze", "0.20")
	r.git("push", "-q", "origin", ":refs/heads/maint/0.20")
	if err := os.WriteFile(filepath.Join(r.dir, "CHANGELOG.md"), []byte("# Changelog\n\n## [Unreleased]\n\n### Fixed\n\n- A fix.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r.git("add", "CHANGELOG.md")
	r.git("commit", "-q", "-m", "a bullet in the wrong place")
	r.git("push", "-q", "origin", "main")
	refuses("a bullet", "Unreleased", "freeze", "0.20")
	if got := originHas("maint/0.20"); got != "" {
		t.Errorf("a refusal pushed maint/0.20: %s", got)
	}
}
