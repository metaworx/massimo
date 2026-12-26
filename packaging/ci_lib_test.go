// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package packaging

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// The library CI's scripts share, packaging/ci-lib.sh (AP CILibrary): that
// it alone lists a run's jobs, that a sparse checkout of a script takes it
// along, wait-for-job.sh, which lists them through it, and ci.yml's What to
// test on a pull request, which reads the Tested status and the paths that
// are not code through it.

// ciLib is the library, as a path from the repository's root.
const ciLib = "packaging/ci-lib.sh"

// ciFiles returns CI's shell scripts and workflows, each file's text by its
// path from the repository's root.
func ciFiles(t *testing.T) map[string]string {
	t.Helper()
	files := map[string]string{}
	for _, path := range filesUnder(t, []string{".github", "packaging", "tools"}, ".sh", ".yml", ".yaml") {
		b, err := os.ReadFile(filepath.Join("..", filepath.FromSlash(path)))
		if err != nil {
			t.Fatal(err)
		}
		files[path] = string(b)
	}
	return files
}

// runCILib runs the bash commands given once they have sourced the library,
// under the shell options of CI's scripts, with the input on stdin and the
// variables of env besides the test's own; it returns the standard output,
// the standard error and the exit code.
func runCILib(t *testing.T, commands, input string, env ...string) (out, stderr string, code int) {
	t.Helper()
	bash := scriptShell(t)
	lib, err := filepath.Abs("ci-lib.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bash, "-euo", "pipefail", "-c", ". \"$1\"\n"+commands, "bash", lib)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stdin = strings.NewReader(input)
	var o, e strings.Builder
	cmd.Stdout, cmd.Stderr = &o, &e
	if err := cmd.Run(); err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("ci-lib.sh: %v\n%s", err, e.String())
		}
		code = ee.ExitCode()
	}
	return o.String(), e.String(), code
}

// TestCILastRan: of one job's runs, the library's last_ran gives how the
// last one that a runner took ended, by the attempts and not the order they
// are listed in; a skipped run and one no runner took say nothing, and
// where a runner took none, it gives null.
func TestCILastRan(t *testing.T) {
	const job = "Race"
	failed := ran(1, 1, job, "failure", 1)
	for _, tc := range []struct {
		name string
		runs []ciJob
		want string
	}{
		{"no run", []ciJob{}, "null"},
		{"skipped, and no runner", []ciJob{notRun(1, 1, job, "skipped"), notRun(2, 2, job, "cancelled")}, "null"},
		{"failed, then skipped and no runner", []ciJob{failed, notRun(2, 2, job, "skipped"), notRun(3, 3, job, "cancelled")}, `"failure"`},
		{"the later attempt listed first", []ciJob{ran(2, 2, job, "success", 2), failed}, `"success"`},
		{"cancelled once a runner had taken it", []ciJob{ran(1, 1, job, "cancelled", 1)}, `"cancelled"`},
		{"not ended", []ciJob{failed, {ID: 2, Name: job, RunAttempt: 2, Status: "in_progress"}}, `"in_progress"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runs, err := json.Marshal(tc.runs)
			if err != nil {
				t.Fatal(err)
			}
			out, stderr, code := runCILib(t, `jq -c "${CI_JQ_DEFS}last_ran"`, string(runs))
			if code != 0 || out != tc.want+"\n" {
				t.Errorf("last_ran = %q (exit %d, stderr %q), want %s", out, code, stderr, tc.want)
			}
		})
	}
}

// ciLibGH writes the fake gh with the routes given, and returns the
// directory of its answers and the variables with which runCILib calls it.
func ciLibGH(t *testing.T, routes fakeRoutes) (dir string, env []string) {
	t.Helper()
	dir = t.TempDir()
	writeFakeGH(t, dir, routes)
	return dir, []string{"PATH=" + dir + string(os.PathListSeparator) + os.Getenv("PATH"), "FAKE_GH=" + dir,
		"GITHUB_REPOSITORY=owner/repo"}
}

// statusRoutes is gh as ci_tested_status calls it (writeFakeGH): the
// statuses of the commit given answer from $FAKE_GH/statuses.json.
func statusRoutes(sha string) fakeRoutes {
	return fakeRoutes{
		paths: `"GET repos/owner/repo/commits/` + sha + `/statuses?per_page=100") answer "$FAKE_GH/statuses.json" ;;`,
	}
}

// commitStatus is a commit's status as the API lists it, its target the run
// that its context names.
func commitStatus(context, state, by string, description any) map[string]any {
	return map[string]any{"context": context, "state": state, "creator": map[string]string{"login": by},
		"description": description, "target_url": "https://example.invalid/runs/" + context}
}

// TestCITestedStatus: ci_tested_status gives the description and the run's
// URL of the newest Tested status where it is a success that
// github-actions[bot] wrote, and nothing otherwise, as where the statuses
// cannot be read: gh writes an HTTP error's body to stdout.
func TestCITestedStatus(t *testing.T) {
	const bot = "github-actions[bot]"
	green := commitStatus("Tested", "success", bot, "fp1:ab ui=true")
	for _, tc := range []struct {
		name     string
		statuses []any
		want     string
	}{
		{"green, after another context", []any{commitStatus("Other", "success", bot, "x"), green},
			"fp1:ab ui=true\thttps://example.invalid/runs/Tested\n"},
		{"without a description", []any{commitStatus("Tested", "success", bot, nil)}, "\thttps://example.invalid/runs/Tested\n"},
		{"the newest is not green", []any{commitStatus("Tested", "failure", bot, "fp1:cd"), green}, ""},
		{"someone else's", []any{commitStatus("Tested", "success", "someone", "fp1:ab")}, ""},
		{"none", []any{}, ""},
		{"cannot be read", nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, env := ciLibGH(t, statusRoutes("abc"))
			if tc.statuses != nil {
				writeJSON(t, filepath.Join(dir, "statuses.json"), tc.statuses)
			}
			out, stderr, code := runCILib(t, "ci_tested_status abc", "", env...)
			if code != 0 || out != tc.want {
				t.Errorf("ci_tested_status = %q (exit %d, stderr %q), want %q", out, code, stderr, tc.want)
			}
		})
	}
}

// pushRunsRoutes is gh as ci_push_runs calls it (writeFakeGH): the runs of
// ci.yml that a push started on commit abc answer from $FAKE_GH/runs.json.
var pushRunsRoutes = fakeRoutes{
	paths: `"GET repos/owner/repo/actions/workflows/ci.yml/runs?head_sha=abc&event=push&per_page=100") answer "$FAKE_GH/runs.json" ;;`,
}

// TestCIPushRuns: ci_push_runs gives the id and URL of each run of ci.yml
// that a push started on the commit, and where they cannot be listed it
// fails and prints nothing, though gh writes the error's body to stdout.
func TestCIPushRuns(t *testing.T) {
	run := func(id int) map[string]any {
		return map[string]any{"id": id, "html_url": "https://example.invalid/runs/" + strconv.Itoa(id)}
	}
	for _, tc := range []struct {
		name  string
		runs  []any
		fails bool
		want  string
	}{
		{"two", []any{run(2), run(1)}, false, "2\thttps://example.invalid/runs/2\n1\thttps://example.invalid/runs/1\n"},
		{"none", []any{}, false, ""},
		{"cannot be listed", nil, true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, env := ciLibGH(t, pushRunsRoutes)
			if tc.runs != nil {
				writeJSON(t, filepath.Join(dir, "runs.json"), map[string]any{"workflow_runs": tc.runs})
			}
			out, stderr, code := runCILib(t, "ci_push_runs abc", "", env...)
			if (code != 0) != tc.fails || out != tc.want {
				t.Errorf("ci_push_runs = %q (exit %d, stderr %q), want %q, failing %v", out, code, stderr, tc.want, tc.fails)
			}
		})
	}
}

// TestCINotCode: ci_not_code excludes the paths of [ci] untested and [ci]
// site, a blank value left out, as it would exclude every path; at a value
// with pathspec magic it fails and names it.
func TestCINotCode(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	const show = `if ci_not_code "$CONFIG"; then echo ok; else echo "magic: $CI_NOT_CODE_BAD"; exit; fi
for p in "${CI_NOT_CODE[@]}"; do echo "$p"; done`
	for _, tc := range []struct{ name, config, want string }{
		{"both lists", "[ci]\n\tsite = docs/**\n\tuntested = AGENTS.md\n\tuntested =\n\tsite = README.md\n",
			"ok\n:!AGENTS.md\n:!docs/**\n:!README.md\n"},
		{"neither", "[other]\n\tkey = value\n", "ok\n"},
		{"pathspec magic", "[ci]\n\tuntested = AGENTS.md\n\tsite = :(glob)docs/**\n", "magic: :(glob)docs/**\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := filepath.Join(t.TempDir(), "config.ini")
			if err := os.WriteFile(config, []byte(tc.config), 0o644); err != nil {
				t.Fatal(err)
			}
			out, stderr, code := runCILib(t, show, "", "CONFIG="+config)
			if code != 0 || out != tc.want {
				t.Errorf("ci_not_code = %q (exit %d, stderr %q), want %q", out, code, stderr, tc.want)
			}
		})
	}
}

// newChangeRepo makes the scratch repository What to test reads: main, whose
// GUIDELINES/config.ini is the one given, the commit kept as "base"; a branch
// with a commit tested before and a head that changes the files given, one a
// line; and their merge checked out. The code's fingerprint and what it
// ships are fakeFingerprint's. It returns the commit tested before and the
// head.
func newChangeRepo(t *testing.T, config, changed string) (r *nightlyRepo, before, head string) {
	t.Helper()
	r = newScratchRepo(t)
	r.write(t, "GUIDELINES/config.ini", config)
	r.write(t, fingerprintSh, fakeFingerprint)
	r.commit(t, "base")
	r.git(t, "checkout", "-q", "-b", "feature")
	before = r.commit(t, "before")
	for _, file := range strings.Split(changed, "\n") {
		r.write(t, file, "changed\n")
	}
	head = r.commit(t, "head")
	r.git(t, "checkout", "-q", "main")
	r.git(t, "merge", "-q", "--no-ff", "-m", "merge", "feature")
	return r, before, head
}

// runWhatToTestOnPullRequest runs ci.yml's What to test as a pull request's
// run on newChangeRepo's merge, as GitHub gives it, the commit tested before
// having the statuses given. It returns the run, which passed, and that
// commit.
func runWhatToTestOnPullRequest(t *testing.T, config, changed string, statuses ...any) (run whatToTestRun, before string) {
	t.Helper()
	r, before, head := newChangeRepo(t, config, changed)
	fake, env := ciLibGH(t, statusRoutes(before))
	writeJSON(t, filepath.Join(fake, "statuses.json"), append([]any{}, statuses...))
	env = append(env, "GITHUB_EVENT_NAME=pull_request", "GITHUB_REF=refs/pull/1/merge", "HEAD_SHA="+head)
	run = runWhatToTest(t, r.dir, append(slices.Clone(r.env), env...))
	if !run.ok {
		t.Fatalf("What to test failed:\n%s", run.log)
	}
	return run, before
}

// runWhatToTestOnPush runs ci.yml's What to test as the run of a push to
// main of newChangeRepo's merge, no commit having a status, with a
// packaging/code-result.sh of the test's that exits with answer. It returns
// the run, which passed, and a line of the script's CODE_CHECK for each of
// its calls.
func runWhatToTestOnPush(t *testing.T, config, changed string, answer int) (run whatToTestRun, calls string) {
	t.Helper()
	r, _, head := newChangeRepo(t, config, changed)
	log := filepath.Join(t.TempDir(), "calls")
	r.write(t, "packaging/code-result.sh", "#!/usr/bin/env bash\necho \"CODE_CHECK=${CODE_CHECK:-}\" >>\""+filepath.ToSlash(log)+
		"\"\necho 'the answer'\nexit "+strconv.Itoa(answer)+"\n")
	fake, env := ciLibGH(t, statusRoutes(head))
	writeJSON(t, filepath.Join(fake, "statuses.json"), []any{})
	env = append(env, "GITHUB_EVENT_NAME=push", "GITHUB_REF=refs/heads/main", "BEFORE="+r.commits["base"], "MESSAGE=merge")
	run = runWhatToTest(t, r.dir, append(slices.Clone(r.env), env...))
	if !run.ok {
		t.Fatalf("What to test failed:\n%s", run.log)
	}
	b, err := os.ReadFile(log)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return run, string(b)
}

// TestCIPushWhatToTest: on a push to main, What to test asks code-result.sh
// with CODE_CHECK=1 before it takes documents for documents alone: a known
// verdict keeps code=false, and code no run tested, or whose runs could not
// be read, is tested by this run. A change of code is not asked about.
func TestCIPushWhatToTest(t *testing.T) {
	const site = "[ci]\n\tsite = docs/**\n"
	for _, tc := range []struct {
		name, changed string
		answer        int
		code, alone   bool
		calls         string
	}{
		{"the site's documents, the verdict known", "docs/guide.md", 0, false, true, "CODE_CHECK=1\n"},
		{"the site's documents, the verdict unknown", "docs/guide.md", 1, true, false, "CODE_CHECK=1\n"},
		{"the site's documents, the verdict unreadable", "docs/guide.md", 2, true, false, "CODE_CHECK=1\n"},
		{"code", "internal/cube/cube.go", 1, true, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run, calls := runWhatToTestOnPush(t, site, tc.changed, tc.answer)
			wantOutputs(t, run, map[string]string{"code": strconv.FormatBool(tc.code), "site": strconv.FormatBool(tc.alone)})
			if calls != tc.calls {
				t.Errorf("code-result.sh's calls = %q, want %q\n%s", calls, tc.calls, run.log)
			}
			if tc.answer != 0 && tc.calls != "" {
				wants(t, "summary", run.summary, "no verdict on this code (the answer): this run tests it.")
			}
		})
	}
}

// TestCIPullRequestTestedRecord: What to test on a pull request reads the
// Tested status of the commit tested before, takes what its record says
// passed for passed, and says that a job no runner took runs now. The record
// it logs is the description alone: ci_tested_status gives the URL of the run
// that wrote it too, after a tab.
func TestCIPullRequestTestedRecord(t *testing.T) {
	const record = "fp1:test ui=true lan=false fuzz=true app=false mac=false win=true"
	run, before := runWhatToTestOnPullRequest(t, "", "internal/announce/announce.go",
		commitStatus("Tested", "success", "github-actions[bot]", record))
	wantOutputs(t, run, map[string]string{"code": "true", "tested": "true", "fp": "fp1:test",
		"ui_done": "true", "lan_done": "false", "fuzz_done": "true", "app_done": "false",
		"macos": "true", "macos_done": "false", "windows_done": "true"})
	wants(t, "summary", run.summary,
		"- fp1:test passed at "+before+": "+record+"\n",
		"- macOS LaunchDaemon did not run for this code before: it runs now.\n")
}

// TestCIPullRequestSiteAlone: What to test takes a pull request for the
// site's documents alone, and tests no code, only where every file it changes
// is one that config.ini says is not code. A value with pathspec magic cannot
// be negated, so no change counts then. A blank value names no file: as the
// pathspec ":!" it excluded every one, so that a change of code could skip
// the suite.
func TestCIPullRequestSiteAlone(t *testing.T) {
	const site = "[ci]\n\tsite = docs/**\n"
	for _, tc := range []struct {
		name, config, changed string
		alone                 bool
	}{
		{"the site's documents", site, "docs/guide.md", true},
		{"beside a value with pathspec magic", site + "\tsite = :(glob)pages/**\n", "docs/guide.md", false},
		{"code, beside a blank value", site + "\tuntested =\n", "internal/cube/cube_test.go", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run, _ := runWhatToTestOnPullRequest(t, tc.config, tc.changed)
			wantOutputs(t, run, map[string]string{
				"code": strconv.FormatBool(!tc.alone), "site": strconv.FormatBool(tc.alone), "tested": "false"})
		})
	}
}

// jobsListing matches a line that lists a run's jobs: the API's path, an
// attempt's among them, or gh run view's field.
var jobsListing = regexp.MustCompile(`actions/runs/.*/jobs\b|\brun view\b.*--json[ =]\S*\bjobs\b`)

// TestCIJobListingIsTheLibrarys: no script or workflow but the library
// lists a run's jobs. A listing of its own asks pages that GitHub answers
// with HTTP 502 on a run with many attempts, or reads the first page alone.
func TestCIJobListingIsTheLibrarys(t *testing.T) {
	files := ciFiles(t)
	if !jobsListing.MatchString(files[ciLib]) {
		t.Fatalf("%s lists no run's jobs, as the guard reads it", ciLib)
	}
	for path, text := range files {
		if path == ciLib {
			continue
		}
		for i, line := range strings.Split(text, "\n") {
			if !strings.HasPrefix(strings.TrimSpace(line), "#") && jobsListing.MatchString(line) {
				t.Errorf("%s:%d lists a run's jobs by itself; ci_run_jobs of %s does it:\n%s", path, i+1, ciLib, line)
			}
		}
	}
}

// sparseCheckouts returns the paths of each sparse-checkout in a workflow's
// text: the one on its line, or those of the | block under it.
func sparseCheckouts(workflow string) [][]string {
	indent := func(line string) int { return len(line) - len(strings.TrimLeft(line, " ")) }
	var all [][]string
	lines := strings.Split(workflow, "\n")
	for i, line := range lines {
		value, ok := strings.CutPrefix(strings.TrimSpace(line), "sparse-checkout:")
		if !ok {
			continue
		}
		value = strings.TrimSpace(value)
		if !strings.HasPrefix(value, "|") {
			all = append(all, []string{value})
			continue
		}
		var paths []string
		for _, next := range lines[i+1:] {
			if strings.TrimSpace(next) == "" {
				continue
			}
			if indent(next) <= indent(line) {
				break
			}
			paths = append(paths, strings.TrimSpace(next))
		}
		all = append(all, paths)
	}
	return all
}

// sourcesCILib matches the line with which a script sources the library,
// with or without a comment after it.
var sourcesCILib = regexp.MustCompile(`(?m)^[ \t]*(\.|source)[ \t].*/ci-lib\.sh"?([ \t]+#.*)?$`)

// TestCISparseCheckoutsTakeTheLibrary: a sparse checkout that takes a
// script which sources the library takes the library too. Without it the
// script fails at its first lines, and where its step may fail, as the
// report's, the run stays green with the work undone.
func TestCISparseCheckoutsTakeTheLibrary(t *testing.T) {
	forms := "        with:\n          sparse-checkout: one.sh\n          sparse-checkout-cone-mode: false\n" +
		"        with:\n          sparse-checkout: |\n            two.sh\n            three.sh\n          sparse-checkout-cone-mode: false\n"
	if got, want := sparseCheckouts(forms), [][]string{{"one.sh"}, {"two.sh", "three.sh"}}; !slices.EqualFunc(got, want, slices.Equal) {
		t.Fatalf("sparseCheckouts = %q, want %q", got, want)
	}
	// A line the guard does not take for sourcing hides its script from it.
	for line, want := range map[string]bool{
		`. "$(dirname "${BASH_SOURCE[0]}")/ci-lib.sh"`:                   true,
		`. "$(dirname "${BASH_SOURCE[0]}")/ci-lib.sh" # the job listing`: true,
		"\tsource packaging/ci-lib.sh\t# the job listing":                true,
		`# . packaging/ci-lib.sh`:                                        false,
		`. packaging/ci-lib.sh.orig`:                                     false,
	} {
		if got := sourcesCILib.MatchString(line); got != want {
			t.Errorf("sourcesCILib matches %q: %v, want %v", line, got, want)
		}
	}
	files := ciFiles(t)
	checked := 0
	for path, text := range files {
		if !strings.HasPrefix(path, ".github/") {
			continue
		}
		for _, paths := range sparseCheckouts(text) {
			for _, script := range paths {
				if !sourcesCILib.MatchString(files[script]) {
					continue
				}
				checked++
				if !slices.Contains(paths, ciLib) {
					t.Errorf("%s: a sparse checkout takes %s, which sources the library, without %s: %q", path, script, ciLib, paths)
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no sparse checkout of a script that sources the library: the guard read too little")
	}
}

// waitRoutes is gh as wait-for-job.sh calls it (writeFakeGH): the latest
// jobs of run 100 answer from $FAKE_GH/jobs.json, once the first
// $FAKE_GH_FAILURES listings have failed with HTTP 502. Every call is
// logged to $FAKE_GH/calls. It takes no write.
var waitRoutes = fakeRoutes{
	each: `logcall`,
	paths: `"GET repos/owner/repo/actions/runs/100/jobs?filter=latest&"*)
	[ "$(grep -c '^GET ' "$FAKE_GH/calls")" -gt "$FAKE_GH_FAILURES" ] || fail "gh: Bad Gateway (HTTP 502)"
	answer_pages .jobs "$FAKE_GH/jobs.json" ;;`,
}

// runWaitForJob runs packaging/wait-for-job.sh for "Sign and publish" in
// the second attempt of run 100, with the deadline given, in seconds. The
// run's first listings fail with HTTP 502, as many as failures says, and
// those after give the latest jobs given, nil for a listing that is a 404.
// A sleep that returns at once stands in for the wait between two polls. It
// returns the exit code, the output, and the calls of gh and of sleep.
func runWaitForJob(t *testing.T, deadline string, failures int, jobs []ciJob) (code int, out, calls string) {
	t.Helper()
	bash := scriptShell(t)
	dir := t.TempDir()
	writeFakeGH(t, dir, waitRoutes)
	sleep := "#!/usr/bin/env bash\necho \"sleep $*\" >>\"$FAKE_GH/calls\"\n"
	if err := os.WriteFile(filepath.Join(dir, "sleep"), []byte(sleep), 0o755); err != nil {
		t.Fatal(err)
	}
	if jobs != nil {
		writeJSON(t, filepath.Join(dir, "jobs.json"), map[string]any{"jobs": jobs})
	}
	cmd := exec.Command(bash, "wait-for-job.sh", "Sign and publish", deadline)
	cmd.Env = append(os.Environ(),
		"PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"FAKE_GH="+dir,
		"FAKE_GH_FAILURES="+strconv.Itoa(failures),
		"GITHUB_REPOSITORY=owner/repo",
		"GITHUB_RUN_ID=100",
		"GITHUB_RUN_ATTEMPT=2",
	)
	got, err := cmd.CombinedOutput()
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("wait-for-job.sh: %v\n%s", err, got)
		}
		code = ee.ExitCode()
	}
	b, err := os.ReadFile(filepath.Join(dir, "calls"))
	if err != nil {
		t.Fatalf("wait-for-job.sh asked gh nothing: %v\n%s", err, got)
	}
	return code, string(got), string(b)
}

// TestWaitForJob: wait-for-job.sh succeeds once the job it names has, in
// this attempt or an earlier one, and where a workflow calls it; it fails
// where the job ended otherwise in this attempt, and where the deadline
// passes, naming the status of a job that has not ended, or saying that the
// run's jobs cannot be listed. A listing that fails before the deadline is
// logged and asked for again at the next poll.
func TestWaitForJob(t *testing.T) {
	const job = "Sign and publish"
	const failed = "gh: Bad Gateway (HTTP 502)\nwait-for-job: the run's jobs could not be listed; trying again\n"
	const listing = "GET repos/owner/repo/actions/runs/100/jobs?filter=latest&per_page=41\n"
	other := ran(1, 2, "Vet and test", "success", 1)
	for _, tc := range []struct {
		name     string
		deadline string
		failures int // the listings that fail before one answers
		jobs     []ciJob
		code     int
		polls    int
		says     []string
	}{
		{"succeeded in an earlier attempt", "0", 0, []ciJob{other, ran(2, 1, job, "success", 2)}, 0, 1,
			[]string{"wait-for-job: Sign and publish succeeded (attempt 1)\n"}},
		{"ended otherwise in this attempt", "0", 0, []ciJob{other, ran(2, 2, job, "failure", 2)}, 1, 1,
			[]string{"::error::Sign and publish ended failure; nothing follows it.\n"}},
		{"a called workflow's", "0", 0, []ciJob{other, ran(2, 2, "Release / "+job, "success", 2)}, 0, 1,
			[]string{"wait-for-job: Release / Sign and publish succeeded (attempt 2)\n"}},
		{"the deadline passes", "0", 0, []ciJob{other}, 1, 1,
			[]string{"::error::Sign and publish did not succeed within 0 s (not seen in this run).\n"}},
		{"still queued at the deadline", "0", 0, []ciJob{other, pending(2, 2, job)}, 1, 1,
			[]string{"::error::Sign and publish did not succeed within 0 s (queued).\n"}},
		{"the listing still fails at the deadline", "0", 0, nil, 1, 1,
			[]string{"(HTTP 404)", "::error::Sign and publish did not succeed within 0 s (the run's jobs could not be listed).\n"}},
		{"succeeded once the listing answers again", "60", 2, []ciJob{other, ran(2, 2, job, "success", 2)}, 0, 3,
			[]string{failed + failed + "wait-for-job: Sign and publish succeeded (attempt 2)\n"}},
		{"ended otherwise once the listing answers again", "60", 1, []ciJob{other, ran(2, 2, job, "failure", 2)}, 1, 2,
			[]string{failed + "::error::Sign and publish ended failure; nothing follows it.\n"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, out, calls := runWaitForJob(t, tc.deadline, tc.failures, tc.jobs)
			if code != tc.code {
				t.Errorf("exit %d, want %d\n%s", code, tc.code, out)
			}
			wants(t, "output", out, tc.says...)
			if want := listing + strings.Repeat("sleep 15\n"+listing, tc.polls-1); calls != want {
				t.Errorf("calls = %q, want %q", calls, want)
			}
		})
	}
}
