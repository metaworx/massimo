# NOTE ServerBackup v1.1: how the run went

The owner's `PLAN++ as recommended` of 2026-11-29,
on the EVAL of the owner's first use of a Nextcloud target,
ran Blocks 12 to 14, with no retirement and no release.
Each block's proofs are in the pull request's text.
This NOTE records where the run went otherwise than the plan's v1.1,
and what is left for the owner.

## How it was run

- **Three builders side by side,** Opus sub-agents,
  each in a worktree and on a branch of its own from the plan's v1.1 on `main`,
  as v1.0's third wave was.
- **A second reader for each block,** an Opus sub-agent that had not built it;
  its findings went back to the block's builder as fix commits.
- **The assembler,** in the coordinating session's worktree,
  took the three blocks and their fixes by signed cherry-picks
  onto the one branch `claude/server-backup-v1-1` from `main`,
  and ran the checks; `main` had not moved since the plan's v1.1,
  so no merge was needed.
- **One pull request,** as the plan's v1.1 says; nothing is stacked.

## Block by block

- **Block 12, TargetForm.**
  The Nextcloud kind takes the folder `Massimo` where none is given (D25-A).
  Beyond the plan, a kind's `Valid` runs as a target is added,
  so that settings that make no URL are refused there
  with `backup_target_settings_bad` and an example of the whole address,
  where the owner met "is added, but reading it failed: the URL names no server".
  Each field says what it decides of where the secret goes (`Where`),
  and `Kind.SecretMovedBy` replaces v1.0's `sameConfig` (D26-A);
  `Register` refuses a secret field whose kind says nothing of it,
  and a host's case or a default port given counts as the same place.
  The folder URL's help became a hint per field of a kind,
  `serverbackup.hint.<kind>.<key>`;
  the new box's target form in the first-owner card shows none, left so.
  The reader found three faults, all low:
  an SMB user given as `user@domain` named another domain without the password,
  a Nextcloud user `.` or `..` or a server's path with such a part
  built a URL outside the user's folder,
  and a host the browser reads as the stored one but the server does not,
  `127.1` or an IDN and its punycode, kept the card from asking.
  "fix(security:server): A user@domain is an SMB domain,
  and a Nextcloud path stays the user's" fixes all three:
  the card now asks for the password once the server refuses the save without it.
- **Block 13, BackupRows.**
  A local copy's `full_path` comes in the list for a holder of `backup.server`
  alone (`Catalogue.LocalFile`),
  and the menus use the shared `Dropdown`, `MenuItem` and `Copy` (D28-A).
  The reader found five faults:
  a local copy's error showed its whole path to a holder of `backup.retry`,
  Verify said "Verified" for an answer without the copy's step,
  the dark scheme's red fell below AA on a hovered button,
  the server's made-up run of a missed night moved the UI tests' clicks,
  and the docs did not say which choices open the fold.
  Five commits fix them:
  "fix(server): A local copy's errors name no directory to others,
  and a check of no copy is refused", with the new code `backup_target_no_copy`;
  "fix(ui): Verify says a copy is whole only where the answer checked it",
  which names the fold's choices too;
  "fix(ui): A copy's button keeps its colour's contrast while hovered or open";
  and, at the flake's root,
  "feat(serve): -backup-catch-up=false leaves a missed night's server backup
  to the next night"
  with "test(ui-test): The test servers make up no missed backup,
  and a failed copy's state is checked whole".
  The flag goes beyond the plan:
  `tools/ui-test/run.sh` starts the test servers with it,
  beside v1.0's longer retention for the tests' targets, which stays.
- **Block 14, KeyLabels.**
  Its commits cite D17-C, the plan's block naming no decision of its own.
  Beyond the plan, a label too long or with a control character
  is refused with the new code `server_backup_key_label_bad`, by the add too,
  and a pending key's label may change as well;
  the server's backups now have 25 routes.
  The owner's question on `StepSelect` is answered as the plan says:
  the shared `Select` with `SelectOption`'s disabled flag, nothing extracted.
  The reader found four faults:
  the branch that strips a comment's control characters untested,
  and the label taken from a comment stored unchecked;
  emoji joined by the zero-width joiner refused;
  the label fields counting UTF-16 units where the server counts characters;
  and nowhere a word that a comment stands in plain in every backup's manifest.
  "fix(server): A key's label keeps out what a manifest refuses,
  and says where a comment goes" fixes them.

## Tests

- **Each builder:** `make ui`;
  `go test` with `MASSIMO_ENV_FILE=/dev/null` over the packages it touched;
  `gofmt -l .`; `go vet` for linux, windows and darwin; `make ui-check`;
  the UI test files it touched in the four cases, on ports of its own;
  `GUIDELINES/shared/tools/check` over its range.
- **The assembler,** on the finished branch:
  the same checks over the branch,
  the whole UI suite in 1100-en, 976 passed after one test's fix (below),
  and `make target-test` passed.

Left to CI: the whole `go test ./...`, `make race`, `make cross`,
armv6 under QEMU, the UI suite's four cases and Backup targets,
and Windows, macOS and the Android emulator where their paths change.

## Found outside the plan

- `test_log_marks.py`, a test of `main`'s, failed twice in the whole suite:
  our tests leave warnings open, the page's fixture marks them seen
  with `all` at the newest alert's id, and the test expected `all` to be 0.
  It fails on `main` as well when our tests run before it in one worker,
  so the order problem was there already.
  "test(ui-test): The log marks test keeps the mark of all its page
  started with" fixes it, citing Block 13.

## For the owner

- **D24. The analysis at the retirement**
  (`wip/2026-11-25_10-31_ANALYSIS_ServerBackup_roadmap_item_4.md`):
  no other open plan rests on it,
  and the parts of roadmap item 4 not built here stay on the roadmap.
  - **A (recommended).** Delete it in the retirement commit:
    git keeps it, and a later plan for the rest of item 4 copies it again.
  - **B.** Move it back to the untracked messages, where its original stays.
  - **C.** Keep it, where a plan for the rest of item 4 opens first.
