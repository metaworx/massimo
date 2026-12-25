// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The manual run of ci.yml (AP BranchCI; GUIDELINES/project/CI.md, section
// 2): the trigger, the jobs it leaves out, the names of its two required
// checks, and the base its Guidelines job reads commits from
// (packaging/ci-base.sh).

// ciJobBlock returns the lines of the job of ci.yml with the id given,
// after its id's line (workflowJob).
func ciJobBlock(t *testing.T, id string) string {
	t.Helper()
	return workflowJob(t, readWorkflow(t, "ci.yml"), id)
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
		if cond := ciJobIf(t, id); !strings.Contains(cond, "!cancelled() && github.event_name == 'push' && ") {
			t.Errorf("ci.yml's %s does not AND in github.event_name == 'push': a manual run might take it\n%s", id, cond)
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
		"say \"a manual run has no base: it tests everything",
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
		if !strings.HasPrefix(ciJobBlock(t, id), "    name: "+name+"\n") {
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
	r := newScratchRepo(t)
	r.commit(t, "A")
	r.git(t, "checkout", "-q", "-b", "maint/0.18")
	r.commit(t, "M")
	r.git(t, "checkout", "-q", "main")
	r.commit(t, "B")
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

// ciWordsOutput runs packaging/ci-words.sh with ONLY and SKIP as given and
// returns its standard output without the newline, its standard error and
// whether it succeeded.
func ciWordsOutput(t *testing.T, only, skip string) (out, stderr string, ok bool) {
	t.Helper()
	script, err := filepath.Abs("ci-words.sh")
	if err != nil {
		t.Fatal(err)
	}
	// In a directory of files named as a word could be, which a pattern
	// word would match if the script let the shell expand it.
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(scriptShell(t), script)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "ONLY="+only, "SKIP="+skip)
	var o, e strings.Builder
	cmd.Stdout, cmd.Stderr = &o, &e
	err = cmd.Run()
	if _, isExit := err.(*exec.ExitError); err != nil && !isExit {
		t.Fatal(err)
	}
	return strings.TrimSuffix(o.String(), "\n"), e.String(), err == nil
}

// TestCIWords: ci-words.sh names the words a manual run leaves out, in the
// order of its words, and fails on an unknown word and on both inputs set.
func TestCIWords(t *testing.T) {
	const all = "go race armv6 ui lan targets android core macos windows vuln deb actionlint uitypes site"
	for _, tc := range []struct {
		name, only, skip string
		want             string // the words left out
		wantErr          string // a part of the error, where it fails
	}{
		{name: "neither", want: ""},
		{name: "blanks alone", only: " \t\n", skip: "  ", want: ""},
		{name: "only one word", only: "go", want: "race armv6 ui lan targets android core macos windows vuln deb actionlint uitypes site"},
		{name: "only, repeated spaces and a newline", only: "  go   ui\n\tsite ", want: "race armv6 lan targets android core macos windows vuln deb actionlint uitypes"},
		{name: "only, a word twice", only: "go go", want: "race armv6 ui lan targets android core macos windows vuln deb actionlint uitypes site"},
		{name: "only every word", only: all, want: ""},
		{name: "skip one word", skip: "race", want: "race"},
		{name: "skip, in another order, repeated spaces", skip: "  site   go  ", want: "go site"},
		{name: "skip every word", skip: all, want: all},
		{name: "unknown word in only", only: "go nonsense", wantErr: "unknown word 'nonsense'"},
		{name: "unknown word in skip", skip: "fuzz", wantErr: "unknown word 'fuzz'"},
		{name: "guidelines is no word", only: "guidelines", wantErr: "unknown word 'guidelines'"},
		{name: "a pattern is no word", skip: "*", wantErr: "unknown word '*'"},
		{name: "-n is no option of echo", only: "-n", wantErr: "unknown word '-n'"},
		{name: "-e is a word", skip: "go -e", wantErr: "unknown word '-e'"},
		{name: "a comma is no blank", only: "go,ui", wantErr: "unknown word 'go,ui'"},
		{name: "both set", only: "go", skip: "ui", wantErr: "only and skip are both set"},
		{name: "both set, one unknown", only: "x", skip: "ui", wantErr: "only and skip are both set"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, stderr, ok := ciWordsOutput(t, tc.only, tc.skip)
			if tc.wantErr != "" {
				if ok || out != "" || !strings.Contains(stderr, tc.wantErr) {
					t.Errorf("ci-words.sh = %q (ok %v, stderr %q), want a failure with %q", out, ok, stderr, tc.wantErr)
				}
				return
			}
			if !ok || out != tc.want || stderr != "" {
				t.Errorf("ci-words.sh = %q (ok %v, stderr %q), want %q", out, ok, stderr, tc.want)
			}
		})
	}
}

// whatToTestRun is one run of ci.yml's What to test, with what it left: its
// log, its summary, its outputs and whether it passed.
type whatToTestRun struct {
	log, summary string
	outputs      map[string]string
	ok           bool
}

// wantOutputs fails the test for each of the outputs that the run of What to
// test did not give as wanted.
func wantOutputs(t *testing.T, run whatToTestRun, want map[string]string) {
	t.Helper()
	for k, v := range want {
		if run.outputs[k] != v {
			t.Errorf("output %s = %q, want %q\n%s", k, run.outputs[k], v, run.log)
		}
	}
}

// runWhatToTestManually runs the step as a manual run of a branch, in a
// directory that holds no more than runWhatToTest puts there: its arm for
// workflow_dispatch reads no repository.
func runWhatToTestManually(t *testing.T, only, skip string) whatToTestRun {
	t.Helper()
	return runWhatToTest(t, t.TempDir(), append(os.Environ(),
		"GITHUB_EVENT_NAME=workflow_dispatch", "GITHUB_REF=refs/heads/feature", "ONLY="+only, "SKIP="+skip))
}

// runWhatToTest runs the step's script in dir, once packaging/ci-words.sh
// and the library the step sources are there, with the environment given,
// which names the event.
func runWhatToTest(t *testing.T, dir string, env []string) whatToTestRun {
	t.Helper()
	bash := scriptShell(t)
	if err := os.MkdirAll(filepath.Join(dir, "packaging"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"ci-words.sh", filepath.Base(ciLib)} {
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "packaging", name), b, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	temp := t.TempDir()
	summary, outputs := filepath.Join(temp, "summary.md"), filepath.Join(temp, "outputs")
	cmd := exec.Command(bash, "-e", "-c", stepScript(t, "ci.yml", "What to test"))
	cmd.Dir = dir
	cmd.Env = append(slices.Clone(env), "GITHUB_STEP_SUMMARY="+summary, "GITHUB_OUTPUT="+outputs, "RUNNER_TEMP="+temp)
	out, err := cmd.CombinedOutput()
	if _, isExit := err.(*exec.ExitError); err != nil && !isExit {
		t.Fatal(err)
	}
	run := whatToTestRun{log: string(out), outputs: map[string]string{}, ok: err == nil}
	read := func(path string) string {
		b, err := os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return string(b)
	}
	run.summary = read(summary)
	for _, line := range strings.Split(read(outputs), "\n") {
		if k, v, found := strings.Cut(line, "="); found {
			run.outputs[k] = v
		}
	}
	return run
}

// TestCIManualRunWords: What to test on a manual run turns the seven
// answers it has false for the words left out, carries the others in left,
// comma-padded, and says so in the summary; with no word it leaves
// nothing out.
func TestCIManualRunWords(t *testing.T) {
	answers := func(ui, lan, app, core, macos, windows, target string) map[string]string {
		return map[string]string{"ui": ui, "lan": lan, "app": app, "core": core, "macos": macos, "windows": windows, "target": target}
	}
	for _, tc := range []struct {
		name, only, skip, left string
		want                   map[string]string
		summary                []string
	}{
		{"no words", "", "", "", answers("true", "true", "true", "true", "true", "true", "true"),
			[]string{"a manual run has no base: it tests everything, less the words only and skip leave out.", "| ui | `true` | UI test runs |"}},
		{"only go", "go", "", ",race,armv6,ui,lan,targets,android,core,macos,windows,vuln,deb,actionlint,uitypes,site,",
			answers("false", "false", "false", "false", "false", "false", "false"),
			[]string{"the manual run leaves out: race armv6 ui", "| ui | `false` | UI test is left out by the manual run: skipped |",
				"| app | `false` | Android app and Android emulator is left out by the manual run: skipped |",
				"| core | `false` | App core is left out by the manual run: skipped |",
				"| target | `false` | Backup targets is left out by the manual run: skipped |"}},
		{"skip the platforms and a plain one", "", "macos windows android deb", ",android,macos,windows,deb,",
			answers("true", "true", "false", "true", "false", "false", "true"),
			[]string{"| macos | `false` | macOS LaunchDaemon is left out by the manual run: skipped |", "| ui | `true` | UI test runs |"}},
		{"skip targets", "", "targets", ",targets,", answers("true", "true", "true", "true", "true", "true", "false"), nil},
		{"skip core", "", "core", ",core,", answers("true", "true", "true", "false", "true", "true", "true"),
			[]string{"| core | `false` | App core is left out by the manual run: skipped |", "| app | `true` | Android app and Android emulator runs |"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := runWhatToTestManually(t, tc.only, tc.skip)
			if !run.ok {
				t.Fatalf("What to test failed:\n%s", run.log)
			}
			if run.outputs["left"] != tc.left || run.outputs["suite"] != "true" || run.outputs["code"] != "true" || run.outputs["tested"] != "false" {
				t.Errorf("outputs = %v, want left %q, suite and code true", run.outputs, tc.left)
			}
			wantOutputs(t, run, tc.want)
			wants(t, "summary", run.summary, tc.summary...)
			want := "none"
			if tc.left != "" {
				want = strings.ReplaceAll(strings.Trim(tc.left, ","), ",", " ")
			}
			wants(t, "summary", run.summary, "| left | `"+want+"` |")
		})
	}
}

// TestCIManualRunWrongWords: an unknown word, or both inputs set, fails
// What to test after it has written suite=false and every other answer
// false to its outputs, so that no job runs and the run is red.
func TestCIManualRunWrongWords(t *testing.T) {
	for _, tc := range []struct{ name, only, skip, why string }{
		{"unknown word", "go nonsense", "", "unknown word 'nonsense'"},
		{"both", "go", "ui", "only and skip are both set"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := runWhatToTestManually(t, tc.only, tc.skip)
			if run.ok {
				t.Fatalf("What to test passed:\n%s", run.log)
			}
			wants(t, "log", run.log, "::error::"+tc.why)
			wants(t, "summary", run.summary, "no job runs: "+tc.why)
			for _, k := range []string{"suite", "code", "site", "tested", "ui", "lan", "app", "core", "macos", "windows", "target"} {
				if run.outputs[k] != "false" {
					t.Errorf("output %s = %q, want false", k, run.outputs[k])
				}
			}
		})
	}
}

// TestCIManualRunWordsGateTheirJobs: each word's jobs read its answer: the
// seven answers by their own conditions, the eight others through left, which
// every one of their conditions names by the word, and no job reads a word
// that ci-words.sh does not know.
func TestCIManualRunWordsGateTheirJobs(t *testing.T) {
	ci := readWorkflow(t, "ci.yml")
	for _, want := range []string{
		"\n      left: ${{ steps.what.outputs.left }}\n",
		"\n          ONLY: ${{ inputs.only }}\n          SKIP: ${{ inputs.skip }}\n",
		"\n      only:\n", "\n      skip:\n",
	} {
		if !strings.Contains(ci, want) {
			t.Errorf("ci.yml lacks %q", want)
		}
	}
	for id, word := range map[string]string{"test": "go", "race": "race", "armv6": "armv6", "govulncheck": "vuln", "deb": "deb",
		"actionlint": "actionlint", "ui-types": "uitypes", "site": "site"} {
		if cond := ciJobIf(t, id); !strings.Contains(cond, "!contains(needs.changes.outputs.left, ',"+word+",')") {
			t.Errorf("ci.yml's %s does not leave out the word %s:\n%s", id, word, cond)
		}
	}
	for id, answer := range map[string]string{"screenshots": "ui", "lan": "lan", "android": "app", "emulator": "app", "appcore": "core", "targets": "target"} {
		if cond := ciJobIf(t, id); !strings.Contains(cond, "needs.changes.outputs."+answer+" != 'false'") {
			t.Errorf("ci.yml's %s does not read the answer %s:\n%s", id, answer, cond)
		}
	}
	if cond := ciJobIf(t, "platforms"); !strings.Contains(cond, "outputs.windows != 'false'") || !strings.Contains(cond, "outputs.macos != 'false'") {
		t.Errorf("ci.yml's platforms does not read the answers macos and windows:\n%s", cond)
	}
	for _, id := range []string{"guidelines", "tests"} {
		if strings.Contains(ciJobIf(t, id), "outputs.left") {
			t.Errorf("ci.yml's %s reads a word: Guidelines always runs, and All tests passed follows the suite", id)
		}
	}
	// The words of ci.yml, the seven answers' and the left ones, are the
	// script's WORDS, no more and no fewer.
	script, err := os.ReadFile("ci-words.sh")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^WORDS=\(([^)]*)\)$`).FindSubmatch(script)
	if m == nil {
		t.Fatal("ci-words.sh has no WORDS=(...) line")
	}
	want := strings.Fields(string(m[1]))
	got := append(regexpWords(ci), "ui", "lan", "targets", "android", "core", "macos", "windows")
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(want, got) {
		t.Errorf("ci-words.sh's WORDS %v, the words ci.yml's jobs read %v", want, got)
	}
}

// regexpWords returns the words ci.yml's conditions test in left.
func regexpWords(ci string) []string {
	var words []string
	for _, m := range ciLeftWord.FindAllStringSubmatch(ci, -1) {
		words = append(words, m[1])
	}
	return words
}

var ciLeftWord = regexp.MustCompile(`contains\(needs\.changes\.outputs\.left, ',([a-z0-9]+),'\)`)
