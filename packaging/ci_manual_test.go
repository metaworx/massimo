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

// The manual run of ci.yml (AP BranchCI; GUIDELINES/project/CI.md, section
// 2): the trigger, the jobs it leaves out, the names of its two required
// checks, and the base its Guidelines job reads commits from
// (packaging/ci-base.sh).

// ciJobBlock returns the lines of the job of ci.yml with the id given, from
// its id's line to the next job's, comments before the next one included.
func ciJobBlock(t *testing.T, id string) string {
	t.Helper()
	lines := strings.Split(readWorkflow(t, "ci.yml"), "\n")
	start := -1
	for i, line := range lines {
		if line == "  "+id+":" {
			start = i
			break
		}
	}
	if start < 0 {
		t.Fatalf("ci.yml has no job %q", id)
	}
	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		l := lines[i]
		if strings.HasPrefix(l, "  ") && !strings.HasPrefix(l, "   ") && !strings.HasPrefix(l, "  #") && strings.HasSuffix(l, ":") {
			end = i
			break
		}
	}
	return strings.Join(lines[start:end], "\n")
}

// ciJobIf returns the if: line of a ci.yml job.
func ciJobIf(t *testing.T, id string) string {
	t.Helper()
	for _, line := range strings.Split(ciJobBlock(t, id), "\n") {
		if strings.HasPrefix(line, "    if: ") {
			return line
		}
	}
	t.Fatalf("ci.yml's job %q has no if:", id)
	return ""
}

// TestCIManualRunBuildsNothing: the jobs that fuzz, build, release and
// deploy are push-only, so a manual run never runs them.
func TestCIManualRunBuildsNothing(t *testing.T) {
	for _, id := range []string{"fuzz", "build", "release", "deploy-site"} {
		if cond := ciJobIf(t, id); !strings.Contains(cond, "github.event_name == 'push'") {
			t.Errorf("ci.yml's %s does not name github.event_name == 'push': a manual run would take it\n%s", id, cond)
		}
	}
}

// TestCIManualRunTrigger: ci.yml starts on workflow_dispatch, in a
// concurrency group of its own that a newer run cancels, and What to test
// says that a manual run has no base.
func TestCIManualRunTrigger(t *testing.T) {
	ci := readWorkflow(t, "ci.yml")
	for _, want := range []string{
		"\n  workflow_dispatch:\n",
		"\n  group: ${{ github.workflow }}-${{ github.event_name == 'workflow_dispatch' && 'manual-' || '' }}${{ github.ref }}\n" +
			"  cancel-in-progress: ${{ github.event_name == 'pull_request' || github.event_name == 'workflow_dispatch' }}\n",
		"\n          workflow_dispatch:*)\n",
		"say \"a manual run has no base: it tests everything.\"",
	} {
		if !strings.Contains(ci, want) {
			t.Errorf("ci.yml lacks %q", want)
		}
	}
	script := stepScript(t, "ci.yml", "What to test")
	// base and prev stay empty: the arm sets neither.
	arm := script[strings.Index(script, "workflow_dispatch:*)"):]
	arm = arm[:strings.Index(arm, ";;")]
	if strings.Contains(arm, "base=") || strings.Contains(arm, "prev=") {
		t.Errorf("What to test's manual run sets a base or a previous commit:\n%s", arm)
	}
}

// TestCIManualRunNamesApart: the two required checks carry names of their
// own on a manual run (D2-A), and the report leaves out the job it runs in
// under that name.
func TestCIManualRunNamesApart(t *testing.T) {
	for id, plain := range map[string]string{"guidelines": "Guidelines", "tests": "All tests passed"} {
		name := "${{ github.event_name == 'workflow_dispatch' && '" + plain + " (manual run)' || '" + plain + "' }}"
		if !strings.Contains(ciJobBlock(t, id), "\n    name: "+name+"\n") {
			t.Errorf("ci.yml's %s is not named %s", id, name)
		}
	}
	if !strings.Contains(ciJobBlock(t, "tests"),
		"\n          SELF: ${{ github.event_name == 'workflow_dispatch' && 'All tests passed (manual run)' || 'All tests passed' }}\n") {
		t.Error("the report's SELF does not follow the job's name")
	}
	names := workflowJobNames(t, "ci.yml")
	for _, n := range []string{"Guidelines", "Guidelines (manual run)", "All tests passed", "All tests passed (manual run)"} {
		if !names[n] {
			t.Errorf("workflowJobNames does not give %q", n)
		}
	}
}

// TestCIManualRunRecordsNothing: the Tested status is written for a pull
// request and a push to main or a maintenance branch alone.
func TestCIManualRunRecordsNothing(t *testing.T) {
	want := "if: needs.changes.outputs.fp != '' && (github.event_name == 'pull_request' || github.event_name == 'push' && " +
		"(github.ref == 'refs/heads/main' || startsWith(github.ref, 'refs/heads/maint/')))"
	if !strings.Contains(ciJobBlock(t, "tests"), want) {
		t.Errorf("the Tested status's step does not run for a pull request and a push alone:\n%s", want)
	}
}

// TestCIManualRunGuidelinesRange: Guidelines' first step reads no commit
// message on a push and a Dependabot pull request, and a step of its own
// reads the branch's commits from ci-base.sh's base on a manual run.
func TestCIManualRunGuidelinesRange(t *testing.T) {
	block := ciJobBlock(t, "guidelines")
	for _, want := range []string{
		"      - name: Checks\n        if: github.event_name == 'push' || github.event_name == 'pull_request' && github.event.pull_request.user.login == 'dependabot[bot]'\n",
		"        if: github.event_name == 'workflow_dispatch'\n",
		"base=\"$(packaging/ci-base.sh)\"",
		"GUIDELINES/shared/tools/check --commit-range \"${base}..HEAD\"",
		"fetch-depth: 0",
	} {
		if !strings.Contains(block, want) {
			t.Errorf("ci.yml's guidelines lacks %q", want)
		}
	}
}

// newCIBaseRepo makes a scratch repository for ci-base.sh: main at A and B,
// origin/main at B; maint/0.18 with a commit M of its own on A, maint/0.17
// at A; the remote-tracking branches are made by hand, as a clone of every
// branch (fetch-depth: 0) has them.
func newCIBaseRepo(t *testing.T) *nightlyRepo {
	t.Helper()
	scriptShell(t)
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	home := t.TempDir()
	r := &nightlyRepo{dir: filepath.Join(home, "repo"), env: scratchGitEnv(home), commits: map[string]string{}}
	if err := os.MkdirAll(r.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	commit := func(name string) {
		r.git(t, "commit", "-q", "--allow-empty", "-m", name)
		r.commits[name] = r.git(t, "rev-parse", "HEAD")
	}
	r.git(t, "init", "-q", "-b", "main")
	commit("A")
	r.git(t, "checkout", "-q", "-b", "maint/0.18")
	commit("M")
	r.git(t, "checkout", "-q", "main")
	commit("B")
	r.git(t, "update-ref", "refs/remotes/origin/main", r.commits["B"])
	r.git(t, "update-ref", "refs/remotes/origin/maint/0.18", r.commits["M"])
	r.git(t, "update-ref", "refs/remotes/origin/maint/0.17", r.commits["A"])
	r.git(t, "branch", "-D", "maint/0.18")
	return r
}

// base runs ci-base.sh with HEAD at the commit given and returns its
// standard output, its standard error and whether it succeeded.
func (r *nightlyRepo) base(t *testing.T, head string) (out, stderr string, ok bool) {
	t.Helper()
	script, err := filepath.Abs("ci-base.sh")
	if err != nil {
		t.Fatal(err)
	}
	r.git(t, "checkout", "-q", "--detach", head)
	cmd := exec.Command(scriptShell(t), script)
	cmd.Dir, cmd.Env = r.dir, r.env
	var o, e strings.Builder
	cmd.Stdout, cmd.Stderr = &o, &e
	err = cmd.Run()
	return strings.TrimSpace(o.String()), e.String(), err == nil
}

// TestCIBase: ci-base.sh names the closest of origin/main and
// origin/maint/*: the one with the fewest commits to HEAD, origin/main on a
// tie.
func TestCIBase(t *testing.T) {
	r := newCIBaseRepo(t)
	// A branch off main, one off maint/0.18, and one off the commit
	// both share, which maint/0.17 is at.
	r.git(t, "checkout", "-q", "--detach", r.commits["B"])
	r.git(t, "commit", "-q", "--allow-empty", "-m", "F1")
	r.git(t, "commit", "-q", "--allow-empty", "-m", "F2")
	offMain := r.git(t, "rev-parse", "HEAD")
	r.git(t, "checkout", "-q", "--detach", r.commits["M"])
	r.git(t, "commit", "-q", "--allow-empty", "-m", "G1")
	offMaint := r.git(t, "rev-parse", "HEAD")
	r.git(t, "checkout", "-q", "--detach", r.commits["A"])
	r.git(t, "commit", "-q", "--allow-empty", "-m", "H1")
	offOld := r.git(t, "rev-parse", "HEAD")
	for _, tc := range []struct {
		name, head, want string
	}{
		{"HEAD is main", r.commits["B"], "origin/main"},
		{"a branch of main", offMain, "origin/main"},
		{"a branch of maint/0.18", offMaint, "origin/maint/0.18"},
		{"HEAD is maint/0.18", r.commits["M"], "origin/maint/0.18"},
		// A is on all three: no commit to HEAD from any, so main.
		{"a tie at the common commit", r.commits["A"], "origin/main"},
		// H1 is a commit past A that none holds: one from each; main on the tie.
		{"a tie of every branch", offOld, "origin/main"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, stderr, ok := r.base(t, tc.head)
			if !ok || out != tc.want {
				t.Errorf("ci-base.sh = %q (ok %v, stderr %q), want %q", out, ok, stderr, tc.want)
			}
		})
	}
}

// TestCIBaseNoBranch: where the repository has no origin/main and no
// origin/maint/*, ci-base.sh fails and says why.
func TestCIBaseNoBranch(t *testing.T) {
	r := newCIBaseRepo(t)
	r.git(t, "update-ref", "-d", "refs/remotes/origin/main")
	r.git(t, "update-ref", "-d", "refs/remotes/origin/maint/0.18")
	r.git(t, "update-ref", "-d", "refs/remotes/origin/maint/0.17")
	out, stderr, ok := r.base(t, r.commits["B"])
	if ok || out != "" || !strings.Contains(stderr, "no origin/main and no origin/maint/*") {
		t.Errorf("ci-base.sh = %q (ok %v, stderr %q), want a failure naming the missing branches", out, ok, stderr)
	}
}
