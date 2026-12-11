# AP LatestAttempt v1.0: Code result counts the latest attempt

## TL;DR

Code result counts the jobs a run's latest attempt lists, and reads its
earlier attempts only for a failure no later run passed. A push run of
`main` cancelled before What to test ended and then re-run green no longer
leaves a raw-named matrix job "not taken", which turned Code result red for
every later push of documents alone that rested on that run.

- a job skipped, or cancelled before it started → its raw name, as
  `govulncheck (${{ matrix.goos }})`; run → its evaluated names
- `jobs_of` groups every attempt's jobs by name → a raw name of attempt 1
  only is a group of its own, "not taken" → red
- the fix → only names the latest attempt lists count (D1-A); an earlier
  attempt still gives "earlier <conclusion>" for a name it shares
- the branch → `maint/0.18`, then upward into `main` (D2-A)

### Blocks

1. Code result counts the latest attempt, with its test and documents

## Discussion

### What the owner asked for

On 2026-12-10 the owner asked this session to take on the task "Fix Code
result's raw-name grouping for matrix jobs": AP BranchCI's Opus review had
found that the matrix jobs (UI test, govulncheck, Debian package) share the
raw-name hazard its S1 fixed for the verdict job and Guidelines, and that
it is older than that plan.

### What is decided

The owner, 2026-12-10, `PLAN++ D1-A D2-A` on the TL;DR gate:

- **D1-A. What Code result counts of a re-run run:** the jobs its latest
  attempt lists; the earlier attempts only for an earlier failure of a job
  of the same name. D1-B, leaving out a job whose name still holds a raw
  expression, matches on text: the verdict job's raw text has no `${{`,
  so each case would need a pattern of its own, as S1 did.
- **D2-A. The branch:** a pull request into `maint/0.18`, then the upward
  merge into `main` by this session once the owner has merged it;
  `code-result.sh` is the same on both, and 0.18's pushes run it.

Builders run in Sonnet sub-agents, reviews in Opus sub-agents (the owner,
2026-12-10).

## Analysis

### What a real run showed

Run 48666084189, a manual run of `main` with `only=vuln`, cancelled while
What to test ran, then "Re-run failed jobs":

- **Attempt 1.** Every code job was cancelled with no runner and no step,
  the three matrix jobs under their raw names:
  `UI test (${{ matrix.case }}…)`, `govulncheck (${{ matrix.goos }})`,
  `Debian package (${{ matrix.image }})`. The verdict job and Guidelines
  showed the text of their name expressions; Build, Platforms, Release and
  Deploy site were skipped.
- **Attempt 2.** `govulncheck (linux)` and `govulncheck (windows)` ran; the
  matrix jobs left out by the word were skipped under their raw names.
- **Code result's grouping** of that run gives `not taken` for
  `govulncheck (${{ matrix.goos }})`, a group of attempt 1 alone. It is a
  code job and no job of UNRUN_JOBS, so a push run in its place, green in
  attempt 2, would read red: "cancelled before a runner took it".

Run 48597564545, a push run of `main` re-run by "Re-run failed jobs", lists
every job in attempt 2: the jobs that passed in attempt 1 again, with their
first start times. The latest attempt therefore holds the whole run, and an
earlier attempt adds only what a name it shares did before.

### Where it can happen

A run of `main` is cancelled by hand while What to test runs, or a runner
fault cancels it there, and is then re-run. Main's concurrency group
replaces only a run that has not started, so it never leaves such a run.
A run cancelled and not re-run gives no verdict as it stands.

## Implementation Plan

The block is built by a Sonnet sub-agent on the branch
`claude/latest-attempt`, from `origin/maint/0.18`, this plan its first
commit; an Opus sub-agent reviews the diff before the push. Commits are
signed, cite `AP LatestAttempt v1.0, Block 1` and end with `Assisted-by:`
alone; no CHANGELOG bullet (CI only), said in Key changes. Local tests:
the Code result tests of `packaging/` alone (`MASSIMO_ENV_FILE=/dev/null
nice -n 10 go test ./packaging/ -run CodeResult -count=1`); the suites are
CI's.

### Block 1: Code result counts the latest attempt

- `packaging/code-result.sh`: `jobs_of` takes the run's latest attempt as
  the highest `run_attempt` among its jobs, and leaves out every name no
  job of that attempt carries. The rest stays: the state of a name is its
  latest attempt's, and "earlier <conclusion>" where that attempt's job no
  runner took and an earlier run of the same name, by a runner, did not
  pass. The header says what is counted.
- `packaging/ci_retry_test.go`: a case of `TestCodeResultUnrun` in the
  shape of run 48666084189: attempt 1 every code job not taken, a matrix
  job under its raw name; attempt 2 the same jobs run green under their
  evaluated names; the verdict green. It fails before the change. The
  existing cases pass; the case of the raw verdict and Guidelines names
  becomes a single attempt, since its second attempt, without Vet and
  test, is a shape GitHub never lists (a re-run lists every job), and it
  still guards `is_code_job`'s raw names.
- `GUIDELINES/project/CI.md`, section 2, the paragraph on Code result:
  the jobs of the latest attempt, an earlier attempt read only for a
  failure; its version rises, with its `File-revision-v1`.

**Verification:** the Code result tests of `packaging/`;
`GUIDELINES/shared/tools/check`; the pull request into `maint/0.18`, its
title and body a merge commit's message, its CI watched with
`gh run watch`. The owner merges it; this session then merges
`maint/0.18` upward into `main`.

## Proposed commit messages

- The plan: `chore(aps): +LatestAttempt v1.0`
- Block 1: `ci(code-result): Code result counts the jobs of a run's latest
  attempt`
- The pull request: `merge(LatestAttempt/Block-1): Code result counts the
  jobs of a run's latest attempt`

## Change History

- v1.0 (2026-12-10): first revision, by `PLAN++ D1-A D2-A` on the TL;DR
  gate.
