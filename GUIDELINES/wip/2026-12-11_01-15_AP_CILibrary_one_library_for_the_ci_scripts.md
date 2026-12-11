# AP CILibrary v1.0: One library for CI scripts

## TL;DR

CI's shell scripts take their copied logic from one sourced file,
`packaging/ci-lib.sh`, and its job listing asks GitHub for 41 jobs a page,
so that a run with many attempts can be read again.

- job listing: five copies at `per_page=100` → one, 41 a page, paginated
- no-runner rule, `Tested` status, earlier failure, a commit's runs,
  not-code paths: copied → one each
- the tests' fakes of `gh`: five → one
- what CI decides: unchanged
- branch: `maint/0.18`, then upward into `main`

### Blocks

1. One fake `gh` for the CI scripts' tests
2. The library, with the job listing (the 502 fix)
3. The other copied rules move into the library

## Discussion

### What the owner asked for

On 2026-12-11 the owner asked for CI's job listings to survive GitHub's 502
pages. On the gates that followed, the owner asked for a common helper, and
then for every other copy to be merged by the principle the tests follow:
a helper is generalized, never copied (`GUIDELINES/shared/CODE_STYLE.md` §3).

### What is decided

The owner, 2026-12-11, `PLAN++ D1-C` on the TL;DR gate, with D2-A, D3-A and
D4-B given on the gates before:

- **D1-C. 41 jobs a page.** The owner's value, between the 30 (A) and the
  50 (B) the gate offered.
- **D2-A. A shared helper**, in `packaging/ci-lib.sh`.
- **D3-A. All six copied pieces** move into it.
- **D4-B. The tests' fakes of `gh` are merged in the same pull request**,
  in commits of their own.

This plan is reviewed by an Opus sub-agent, built by Sonnet sub-agents, and
the code reviewed by Opus sub-agents (the owner, 2026-12-11). It retires as
the pull request's last commit.

## Analysis

### The 502

Run 48332053039, a tag's run, holds 252 jobs over 7 attempts. Listed with
`filter=all` on 2026-12-11, one sample a page:

| `per_page` | Result                                                      |
|------------|-------------------------------------------------------------|
| 100        | page 2: HTTP 502, 3 of 3, after about 10 s; page 1 10.2 s   |
| 50         | every page answered, the slowest in 7.4 s                   |
| 41         | every page answered, the slowest in 8.3 s                   |
| 30         | every page answered, the slowest in 5.0 s                   |

It looks like a time limit of GitHub's, about 10 s, though nothing says so.
At 41 the margin is thin; the number is one constant of the library.
A retry would not help, since the same page fails every time.
`wait-for-job.sh` met this 502 before, and was given `filter=latest`.

A push to `main` listed 43 jobs in its latest attempt on 2026-12-11, so even
a `filter=latest` listing takes two pages: every listing must paginate.
`nightly-pick.sh`'s does not today.

### The copies

| Piece                         | Copies                                        |
|-------------------------------|-----------------------------------------------|
| list a run's jobs             | `code-result.sh` (`jobs_of`), `ci-report.sh` (`api_jobs`), `ci-retry.sh` (`jobs`), `wait-for-job.sh`, `nightly-pick.sh` (`passed`) |
| no runner took a job: cancelled, no runner, no step | `code-result.sh`, `ci-report.sh` twice, `ci-retry.sh` |
| a commit's `Tested` status, success and by `github-actions[bot]` | `code-result.sh` (`tested_by`), `nightly-pick.sh` (`record`), `ci.yml` (What to test) |
| a re-run no runner took hides no earlier failure (AP TestSpeed, D16-A) | `code-result.sh` (`jobs_of`'s `$ran`), `ci-report.sh` (`$earlier`) |
| `ci.yml`'s push runs on a commit | `code-result.sh`, `nightly-pick.sh` (`per_page=20`) |
| the paths that are not code (`[ci] untested` and `site`, pathspec magic refused) | `code-result.sh`, `ci.yml` (What to test) |

Left as they are: the message helpers (`note`, `fail`, `warn`, `say`) and
the waiting loops. They look alike, and each does something different.

### What the move touches besides the scripts

- Two checkouts take single files: `ci.yml`'s All tests passed
  (`ci-report.sh`, `tested-record.sh`) and `retry.yml` (`ci-retry.sh`).
  Each must list `packaging/ci-lib.sh` too. No test would notice, and the
  report step is `continue-on-error`: without the library the pull request
  would stay green, with no report.
- `runWhatToTestManually` (`packaging/ci_manual_test.go`) runs What to
  test's script in a directory holding `packaging/ci-words.sh` alone; it
  needs the library there once the step sources it.
- `retry.yml` runs on `workflow_run`, so it runs `main`'s copy, and takes
  the change with the upward merge.
- A pull request's CI runs neither `ci-retry.sh`, `wait-for-job.sh` nor
  `nightly-pick.sh` for real: Retry follows tags and nightly runs, Release
  runs on a push, and the pick is the nightly build's. Their tests, and a
  read-only run against GitHub, are what checks them before a release.

### The tests' fakes

Five bash programs stand in for `gh`: `fakeGH` (`ci_scripts_test.go`),
`fakeRetryGH`, `fakeCodeResultGH` and `fakeNightlyGH` (`ci_retry_test.go`),
and `fakeCacheGH` (`ci_cache_test.go`). They parse the same arguments, and
differ in what a path answers, in what a write does, and in how a call is
logged. `wait-for-job.sh` has no test.

## Implementation Plan

The branch is `claude/ci-library`, from `maint/0.18`, with this plan's
commit its base. A Sonnet sub-agent builds each block, one after another,
in the session's worktree. Commits are signed, cite `AP CILibrary v1.0,
Block <n>`, say `No CHANGELOG bullet: CI only.` in Key changes, and end with
`Assisted-by:` alone. Local tests are focused, at nice 10:
`MASSIMO_ENV_FILE=/dev/null nice -n 10 go test ./packaging/ -count=1`;
the suites are CI's.

### Block 1: One fake gh for the CI scripts' tests

- A new `packaging/fakegh_test.go` holds the one fake. It takes `api`, `-X`,
  `--jq`, `--paginate` and `-F`, refuses any other flag, applies `--jq` with
  raw output, as `gh` does (`jq -rc`), and answers what it does not have as
  a 404. A test gives only its routes.
- A route decides what a path answers, what a write does, and how and when a
  call is logged, since the tests read the logs: `fakeGH` logs a write before
  its failure, with the body; `fakeCacheGH` logs a delete only once it
  succeeded; `fakeRetryGH` adds the stage, and its read of the jobs moves
  the stage on.
- The five fakes become routes of it. No assertion of a test changes, and
  no script changes.
- A route's list can be split into pages by the path's `per_page`; a call
  without `--paginate` gets the first page alone, and a call with it is one
  logged call. Block 2 uses this to test a listing's paging.

**Verification:** the tests of `packaging/` pass with the scripts
untouched; `go test ./tools/helpers/`; `gofmt` and `go vet`.

### Block 2: The library, with the job listing

- A new `packaging/ci-lib.sh`, sourced and never run, so with
  `# shellcheck shell=bash` and no shebang. It stays passive: no `set`, no
  check and no command at its top level; its globals are its constants and
  what its functions fill, all `CI_`-prefixed; its functions read
  `${GITHUB_REPOSITORY}` themselves, as `wait-for-job.sh` has no `repo`.
- `CI_JOBS_PER_PAGE=41` with the reason, and `ci_run_jobs <run id>
  <latest|all>`, which prints the run's jobs, one JSON object a line. It is
  one `gh api --paginate … --jq '.jobs[]'` command, so that its exit status
  is the function's: `set -e` does not reach into `$(…)` or `… ||`, and
  each caller keeps its own handler.
- `code-result.sh`, `ci-report.sh`, `ci-retry.sh`, `wait-for-job.sh` and
  `nightly-pick.sh` source it from their own directory
  (`. "$(dirname "${BASH_SOURCE[0]}")/ci-lib.sh"`, under
  `# shellcheck source=packaging/ci-lib.sh`) and list jobs through it
  alone.
- `ci.yml`'s All tests passed and `retry.yml` list `packaging/ci-lib.sh` in
  their sparse checkouts.
- Tests: the exact calls in `ci_scripts_test.go` ask 41 a page;
  `wait-for-job.sh` gets its first tests (the job succeeded, it ended
  otherwise in this attempt, it is a called workflow's, the deadline
  passes); the pick finds All tests passed on a second page; a guard that no
  script or workflow but the library lists a run's jobs; a guard that every
  sparse checkout of a script that sources the library lists the library,
  reading both its forms, one line and a `|` block.
- `GUIDELINES/project/CI.md`: the library, the page size and its reason;
  v1.88.0 with its `File-revision-v1`.

**Verification:** the tests of `packaging/`; `make actionlint`; shellcheck
on the changed scripts; read-only against GitHub, `ci_run_jobs 48332053039
all` gives 252 jobs, timed, with a `latest` listing beside it: both must fit
well within the report step's 3 minutes.

### Block 3: The other copied rules

One commit each. Behaviour does not change, and no assertion of an existing
test changes.

1. No runner took a job: a jq definition `not_taken`, in a variable of the
   library's jq definitions that a script puts before its program.
   `code-result.sh`, `ci-report.sh` (both places) and `ci-retry.sh` use it.
2. The earlier failure: a jq definition that maps one job's runs to how the
   last one a runner took ended, skipped runs left out, or null.
   `code-result.sh` and `ci-report.sh` use it, and each keeps its own filter
   and default: `code-result.sh` takes every attempt and reads null as
   success; `ci-report.sh` takes the completed runs of earlier attempts that
   have a string name (`TestCIReportEarlierAttemptsUnreadable` guards that),
   and a job without an entry as fine.
3. The `Tested` status: `ci_tested_status <sha>` prints
   `<description><TAB><URL>` where the status is a success by
   `github-actions[bot]`, else nothing, errors silenced as today.
   `code-result.sh`, `nightly-pick.sh` and `ci.yml`'s What to test use it;
   the latter two cut the URL off, so that their logs stay as they are, and
   `code-result.sh` keeps its check that there is a fingerprint.
4. A commit's runs: `ci_push_runs <sha>` prints `<id><TAB><URL>` a line, 100
   a page, and fails where the listing fails. `code-result.sh` keeps its
   `unreadable`; `nightly-pick.sh` takes the ids alone and keeps its
   `|| true`. That it now asks 100 instead of 20 is accepted.
5. The not-code paths: `ci_not_code <config.ini>` fills `CI_NOT_CODE` with
   the exclusions, blanks skipped, and fails on a value with pathspec magic,
   left in `CI_NOT_CODE_BAD`; it is never called inside `$(…)`.
   `code-result.sh` names that value in its message, as today. What to test
   calls it as `ci_not_code "$cfg" || plain=false`, since its step runs
   under `-e`, and still reads `ci.site` itself to see that it names
   something.

What to test sources `packaging/ci-lib.sh` after the manual run's arm, and
`runWhatToTestManually` copies it. Where no existing test runs a moved path,
a test of the library's function is added. Where `CI.md` describes what a
commit changes, the commit updates it, with its `File-revision-v1`.

**Verification:** after each commit, the tests of `packaging/`;
`make actionlint`; at the end, the old and the new scripts side by side,
read-only against GitHub, giving the same answers: `code-result.sh` with
`CODE_CHECK=1` on the head of `maint/0.18`, `nightly-pick.sh` in a scratch
clone, `wait-for-job.sh` on a finished release run.

### After the blocks

Opus sub-agents review the diff against `maint/0.18`, and their findings are
fixed. The plan retires as the branch's last commit. The pull request goes
into `maint/0.18`, its title and body a merge commit's message, and its CI
is watched with `gh run watch`. A green run is not enough: its step "Report
each job's result" must have succeeded. The owner merges it; this session
then merges `maint/0.18` upward into `main`.

## Proposed commit messages

- The plan: `chore(aps): +CILibrary v1.0`
- Block 1: `test(packaging): One fake gh serves every CI script's test`
- Block 2: `ci(packaging): Job listings come from one library at 41 a page,
  so a run with many attempts is read`
- Block 3, one each: `ci(packaging): <the piece> has one definition, in the
  library`
- The retirement: `chore(aps): -CILibrary`
- The pull request: `merge(CILibrary/Block-1-3): CI's scripts share one
  library, and list a run's jobs 41 a page`

## Change History

- v1.0 (2026-12-11): first revision, by `PLAN++ D1-C` on the TL;DR gate,
  with an Opus review's findings taken in before its commit.
