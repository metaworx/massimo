# NOTE ErrorCodes v1.1: how Block 7 went

The run from the owner's "EXEC++ D10-A D9-A implement block 7 and merge
both PRs" of 2026-11-28, with "no local tests. run them in CI".

## The run

- AP ServerLimits' session brought #505 and #508 up to main (D10-A);
  once their CI was green, #505 and then #508 were merged here,
  each with its title and body as the merge message.
- Block 5 (#502) got the list of the 45 refusals that came uncoded,
  `internal/server/testdata/uncoded.txt` (D9-A), after a merge of main
  that brought the plan's v1.1; the owner merged #502 before #505 and #508.
- Block 7 (#510) codes the 45 and takes the list out again;
  its CI was green on main before ServerLimits' merges,
  and it merges with today's main without a conflict.
- No test ran locally after the owner's word: go vet, gofmt, `make ui`,
  `make ui-check` and the guidelines check only; CI ran the tests.

## Where it went differently from the plan

- **Three codes renamed.**
  ServerBackup's routes gave `mixed_kinds`, `missing` and `no_owner` without
  declaring them; Block 7 declares them as `server_backup_key_mixed_kinds`,
  `server_restore_missing` and `server_restore_no_owner`,
  the page's check, the documents and the UI test's stub with them.
  None was ever released; the owner decides at the completion gate.
- **Block 5's list counted by reading the sources,**
  not by running the test, after the owner's word.
- **The ServerLimits pull requests went in after #502,**
  not before it: the owner merged #502 first.
  They brought no refusal without a code, so the list stayed at 45.
- **Left as text:** GET update's `start_error` and `backup.error`,
  a restore plan's `refused`, a job's steps' `error` and a target test's
  `error`, which hold an error's text rather than a refusal's.

## Open

- Block 7's tests have run in CI only.
- The three renamed codes, at the owner's word.
- The plan's retirement once #510 is merged.
