# AP BranchCI v1.0: CI on a feature branch

## TL;DR

CI runs on a feature branch by hand, without a pull request:
`gh workflow run ci.yml --ref <branch>`, optionally `-f only='go ui'` or
`-f skip='android macos windows'`. A manual run builds, releases, deploys
and records nothing, and its two required checks carry names of their own.

- feature branch → a draft PR into a helper branch (#596)
  → `workflow_dispatch` in ci.yml, for any branch whose ci.yml has it
- Fuzz, Build, Release, Deploy site → already `event_name == 'push'`
  → skipped on a manual run, now held by a test
- What to test → no base → every job, less the words `only`/`skip` leave
  out (D1-F); an unknown word fails the run with every job skipped
- Guidelines → `HEAD..HEAD` → the commits since the closest of
  `origin/main` and `origin/maint/*`, as a pull request into it
- required checks → "All tests passed (manual run)",
  "Guidelines (manual run)" (D2-A)
- concurrency → a group of its own; a newer manual run of a branch cancels
  the older
- Tested status → pull requests and pushes only
- a macOS or Windows job no runner took → not run, as on a pull request
- the branch → `maint/0.18`, then upward into `main` (D3-A)

### Blocks

1. The manual run: the trigger, its gates, its names
2. The words: `only` and `skip`
3. Documents: CI.md, docs/testing.md, ci.yml's head
4. Proof and pull request

## Discussion

### What the owner asked for

On 2026-12-10, from session "AP Apartments": make CI runnable on a feature
branch without opening a pull request. A branch not ready for `main` got CI
only through a draft pull request into a helper branch; AP Apartments did
so with #596, closed afterwards and its helper branch deleted.
The owner's option was the Go and UI tests on every push to a feature
branch, put as D1.

### What is decided

The owner, 2026-12-10, `PLAN++ D1-F` on the TL;DR gate, the others as
recommended:

- **D1-F. Pushes to a feature branch:** no push trigger. The manual run
  takes two inputs, `only` and `skip`, words naming job groups; this was
  the owner's D1-E (a `ci/**` tag whose message lists the tests, deleted
  by its run) without the tag, whose costs are under Analysis.
  D1-B (a `scope=go` input) is folded into F.
- **D2-A. A manual run's required checks:** named apart,
  "All tests passed (manual run)" and "Guidelines (manual run)".
- **D3-A. The branch:** a pull request into `maint/0.18`, then the upward
  merge into `main` by this session once the owner has merged it,
  so that branches of both lines can be run by hand.

Builders run in Sonnet sub-agents, reviews in Opus sub-agents (the owner,
2026-12-10).

## Analysis

### What a manual run meets in ci.yml

- **The push-only jobs.** Fuzz (`github.event_name == 'push'`), Build and
  Release (`push`, not `maint/`) and Deploy site (`push` to `main`) leave a
  manual run out as they stand. Site, which builds the pages and deploys
  nothing, runs.
- **What to test.** Its `case` knows `pull_request:*` and a push to `main`
  or `maint/*`; a manual run matches neither, so `base` and `prev` are
  empty: no fingerprint comparison, no Tested record read, every answer
  true. That is right for a run with no base: it tests everything. It runs
  more than the branch's pull request would, whose paths narrow the UI,
  LAN, Android, macOS, Windows and target jobs.
- **Guidelines.** The first step (`event_name != 'pull_request'`) would take
  a manual run, with `--commit-range HEAD..HEAD`: no commit message read.
  The useful range is the branch's own commits: those not on its base,
  `main` or a `maint/<x.y>`. Against `origin/main` alone, a branch of
  `maint/0.18` would bring the maintenance commits not yet merged upward.
  The checkout has the whole history (`fetch-depth: 0`) and so every
  `origin/*` branch.
- **All tests passed.** Its report takes `SHA` as
  `pull_request.head.sha || github.sha`, the branch's head on a manual run,
  and with no `PR` writes no comment. Its verdict spares a macOS or Windows
  job no runner took on a pull request and a push to `main` only
  (`ci-report.sh`'s `spare`, ci.yml's `UNRUN`); a manual run would fail on
  it, although the branch's pull request runs the job later.
- **The Tested status** is written where the ref is `main` or `maint/*`
  whatever the event: a manual run of `main` would write one. Its record
  would say Fuzz did not run, so nothing wrong follows, but a manual run
  is not meant to change what a later run skips.
- **Concurrency.** The group is `CI-<ref>`, cancelled only for a pull
  request. A manual run of `main` would share `main`'s group, where a new
  waiting run replaces the waiting one even without cancel-in-progress:
  it could push out a push run of a merge (the case of AP SiteOnly, D81-A).
- **The required checks.** The rulesets of `main` and `maint/*` require
  "All tests passed" and "Guidelines" from GitHub Actions on the head
  commit, by name. A manual run of a pull request's head commit would put
  a second result of each name there, which could stand in for the pull
  request's own, green or red; with D1-F a partial run's green above all.
- **Already safe.** Caches are saved on a push to `main` only
  (`go-cache.sh`, the Gradle cache's key); Retry follows a tag's run and
  the nightly build; `nightly-pick.sh` and `code-result.sh` read runs with
  `event=push` only.
- **When GitHub offers it.** Its Run button needs the trigger in the
  default branch's ci.yml. A run uses the ref's own ci.yml, so a branch has
  the trigger once it holds this change, by a merge of `main` or of
  `maint/0.18`. Whether the API accepts a branch's own trigger before
  `main` has it is what Block 4 tries first.

### The words of D1-F

A word names a group of jobs: `go` (Vet and test), `race`, `armv6`, `ui`
(the UI tests and the screenshots), `lan`, `targets`, `android` (Android
app and Android emulator), `macos`, `windows`, `vuln` (govulncheck), `deb`,
`actionlint`, `uitypes`, `site`. Guidelines always runs, and Fuzz never on
a manual run. `only` runs the groups it names; `skip` all but those; both
empty run everything; both set, or an unknown word, is an error.

What to test answers already for six of them (`ui`, `lan`, `app`, `macos`,
`windows`, `target`): those answers turn false. The other eight have no
answer of their own; one new answer carries the words left out, which their
conditions read.

### The tag of D1-E, weighed

A `ci/**` tag would be a push event: Fuzz, Build and Release would run for
it unless each, and Deploy site, named `main`, `maint/*` and the version
tags; `nightly-pick.sh` and `code-result.sh` would count its run on a
commit of `main` as `main`'s. Deleting it needs a job with
`contents: write` that runs on a cancel too and deletes only a tag that
still points at its commit, and a sweep for a tag that started no run.
Every `git fetch` meanwhile keeps the tag in the clone after the remote
drops it (fetch prunes tags only with `--prune-tags`); versions are safe,
as `git describe` and `changelog.sh` match `v…` alone. Its gain over the
manual run, a plain `git push` pinning the commit, costs that machinery;
its message's list is kept, as the inputs.

## Implementation Plan

Each block is built by a Sonnet sub-agent on the branch `claude/branch-ci`,
from `origin/maint/0.18` once this plan is there; an Opus sub-agent reviews
the diff before the push. Commits are signed, cite
`AP BranchCI v1.0, Block <n>` and end with `Assisted-by:` alone; no
CHANGELOG bullet (CI only), said in Key changes. Local tests: the new and
changed tests of `packaging/` alone (`MASSIMO_ENV_FILE=/dev/null nice -n 10
go test ./packaging/ -run …`); the suites are CI's.

### Block 1: The manual run

- `on:` takes `workflow_dispatch:`; the head comment says what a manual
  run does.
- `concurrency`: a manual run in a group of its own
  (`CI-manual-<ref>`), cancelled by a newer one.
- What to test: a case for `workflow_dispatch`, which says in the log and
  the summary that a manual run has no base and tests everything.
- Guidelines: the first step for a push and a Dependabot pull request
  only; a third for a manual run, whose range runs from the closest of
  `origin/main` and `origin/maint/*` (the fewest commits to `HEAD`, `main`
  on a tie) to `HEAD`, chosen by a script of its own under `packaging/`
  with a test on a scratch repository.
- Names: the jobs `guidelines` and `tests` carry
  "Guidelines (manual run)" and "All tests passed (manual run)" on a
  manual run, and the report's `SELF` follows; every test or script that
  reads these names is checked (`ci_retry_test.go`, `ci_scripts_test.go`,
  `retry.yml`).
- Tested status: written for a pull request and a push to `main` or
  `maint/*` only.
- A macOS or Windows job no runner took: not run on a manual run, in
  `ci-report.sh`'s `spare` and ci.yml's `UNRUN`, with a test beside
  `TestCIReportUnrunOnAPullRequest`.
- A test holds that Fuzz, Build, Release and Deploy site name
  `github.event_name == 'push'`.

**Verification:** `make actionlint`; the changed tests of `packaging/`;
`GUIDELINES/shared/tools/check`.

### Block 2: The words

- `workflow_dispatch` takes the inputs `only` and `skip`
  (strings, empty by default).
- A script under `packaging/` reads them and prints What to test's
  answers, or fails on an unknown word or both set; its test takes it
  through each case.
- What to test sets the six answers it has and the new one for the other
  eight; their jobs' conditions read it. On an error the step writes
  `suite=false` before it fails, so that no job runs and the run is red.
- The summary's table says "left out by the manual run" for a group a
  word left out.

**Verification:** as Block 1.

### Block 3: Documents

- `GUIDELINES/project/CI.md`, section 2: the flowchart's start, a row of
  the table, and a paragraph on the manual run: the command, the words,
  `gh run watch`, the names apart, the Guidelines range, the group, and
  when GitHub offers it. Its version rises, with its `File-revision-v1`.
- `docs/testing.md`: CI on a branch, the two commands.

**Verification:** `GUIDELINES/shared/tools/check`.

### Block 4: Proof and pull request

- The branch pushed; `gh workflow run ci.yml --ref claude/branch-ci
  -f only=go`, then `gh run watch`: Vet and test and Guidelines run under
  their names, nothing else but What to test and All tests passed; Build,
  Release and Fuzz skipped.
- `-f only=nonsense`: What to test red, every other job skipped.
- Where GitHub refuses a manual run before `main` has the trigger, the
  proof follows the upward merge, and the pull request says so.
- The pull request into `maint/0.18`, its title and body a merge commit's
  message; its CI watched with `gh run watch`. The owner merges it; this
  session then merges `maint/0.18` upward into `main`.

**Verification:** both runs as above; the pull request's run green.

## Proposed commit messages

- The plan: `chore(aps): +BranchCI v1.0`
- Block 1: `ci(manual-run): CI runs on any branch by hand, building and
  releasing nothing`
- Block 2: `ci(manual-run): A manual run takes the jobs to run or to skip`
- Block 3: `docs(ci): The manual run, its words and its names`
- The pull request: `merge(BranchCI/Block-1-3): CI runs on a feature
  branch by hand, without a pull request`

## Change History

- v1.0 (2026-12-10): first revision, by `PLAN++ D1-F` on the TL;DR gate,
  with D2-A and D3-A.
