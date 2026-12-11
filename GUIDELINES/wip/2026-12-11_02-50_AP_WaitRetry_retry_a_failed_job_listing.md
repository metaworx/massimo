# AP WaitRetry v1.0: Retry failed job listings

## TL;DR

A release's wait for a job no longer gives up at the first job listing that
fails: it asks again at the next poll, until its deadline.

- listing fails: script ends → logged, asked again 15 s later
- deadline passed, listing still failing → exit 1, saying so
- job ended otherwise → exit 1, as before
- branch: `maint/0.18`, then upward into `main`

### Blocks

1. A failed listing is tried again until the deadline

## Discussion

The owner asked for it on 2026-12-11: a failed listing is tried again at the
next poll until the deadline, and the log says so; exit 1 stays where the job
ended otherwise or the deadline passed; tests go in `packaging/`.
`PLAN++` on the TL;DR gate, to run once CI's shared library was merged.

## Analysis

`packaging/wait-for-job.sh` runs under `set -euo pipefail` and assigns the
listing with `jobs="$(ci_run_jobs … | jq …)"`, so a listing that fails ends
the script: one HTTP 502 or rate limit fails the jobs of a release that wait
for "Sign and publish", long before the deadline of 1800 s.
Reproduced on 2026-12-11 with a `gh` that answers 502: exit 1 after one call.

Every failure is tried again, a lasting one too, such as a missing
permission: it then fails at the deadline, not at once, with `gh`'s message
in the log at every poll.
Telling the two apart would mean reading `gh`'s messages.

What a failed listing printed is dropped whole, as `gh` writes an error's
body to stdout, after the pages it had read (`ci_run_jobs`).

## Implementation Plan

The branch is `claude/wait-retry`, from `maint/0.18`.

### Block 1: A failed listing is tried again until the deadline

- `packaging/wait-for-job.sh`: a listing that fails is logged and its output
  dropped; the loop goes on to the deadline's check, whose message then says
  that the jobs could not be listed.
- `packaging/ci_lib_test.go`: `runWaitForJob` takes a deadline and a number
  of listings that fail with HTTP 502 first, and puts before the real `sleep`
  one that returns at once and logs itself among `gh`'s calls.
  Cases: the job succeeded after two failed listings; it ended otherwise
  after one; the listing fails at the deadline.
- `GUIDELINES/project/CI.md`: the retry, where it describes the wait.

**Verification:** the new cases fail on the script as it was, and pass with
the change, as do the other tests of `packaging/`; shellcheck;
`make actionlint`; `gofmt` and `go vet`; `GUIDELINES/shared/tools/check`.

### After the block

The plan retires as the branch's last commit.
The pull request goes into `maint/0.18` and the owner merges it;
`maint/0.18` is then merged upward into `main`.

## Proposed commit message

- The plan: `chore(aps): +WaitRetry v1.0`
- Block 1: `fix(packaging): The wait for a job asks again where the job listing fails`
- The retirement: `chore(aps): -WaitRetry`
- The pull request: `merge(WaitRetry/Block-1): A release's wait tries a failed
  job listing again until its deadline`

## Change History

- v1.0 (2026-12-11): first revision, by `PLAN++` on the TL;DR gate.
