# NOTE SteadyTests v1.10: how the run went

The owner's `EXEC D49-A D50-A`, `EXEC clear` and `PLAN++` of 2026-12-06
on v1.9's completion gate,
for v1.10: Block 49's pull request and Blocks 51 to 53.
D51 and D52 were not named and are taken as recommended (D51-A, D52-A).

## Where it stands

As of 2026-12-06, 01:48.

| Work | Where | State |
|------|-------|-------|
| Blocks 33 to 44 | #544, against `main` | CI run 47571812600 green on its head; soak 47571812688 red; previewed, merges with `main` without a conflict; not merged |
| Block 50 | #557, against `maint/0.17` | CI run 47561729833 green; not merged |
| Blocks 49 and 51 | #566, against `main`, branch `claude/steady-restore` | CI run 47587723516 green; mergeable and clean; no soak; not merged |
| Blocks 45, 47, 48 | local branch `claude/steady-v19` | built, not pushed, no CI |
| Block 46 | local branch `claude/steady-v19-waits` | built, not pushed, no CI |
| Block 52 | local branch `claude/steady-v110-vwt`, on #544's head | built, not pushed, no CI |
| Block 53 | local branch `claude/steady-v110-guard`, on `claude/steady-v19` | built, not pushed, no CI |

This run merged no pull request, and nothing is retired.

#544's CI run is older than what `main` has merged since:
AP ErrorCauses' #552 and #554, AP KeyLife's #553, #555, #556 and #558,
and AP MobileApp's #563 to #565.

## What was done

- v1.10 was committed on `maint/0.17`, `chore(aps): +SteadyTests v1.10`,
  and merged up into `main`:
  `merge: maint/0.17 into main, with SteadyTests v1.10`.
- `EXEC clear`:
  seven builder worktrees were removed,
  their local branches kept and their scratch saved.
- The six points D52-A carries went into the fifth revision
  of the analysis of left-open items, `chore(aps): +ANALYSIS LeftOpen`,
  merged up:
  `merge: maint/0.17 into main, with the analysis of left-open items v5`.

### The second merge of main into #544

The NOTE on v1.9's run was written before it had a result.

- Its commits:
  `merge: main into the SteadyTests v1.6 branch, with #559 and #561`,
  `docs(app-emulator): The CI run times and the CPU runs name the image they were taken on`
  and `merge: main into the SteadyTests v1.6 branch, with #560`.
- One textual conflict,
  in the title's version of `GUIDELINES/project/CI.md`, now v1.80.1.
- The emulator's `run.sh` and README merged by themselves,
  the lines of both sides intact.

### The soak of that head

Run 47571812688 failed in all four cases.

| Test | Cases | First pass | Retry |
|------|-------|------------|-------|
| `test_server_restore.py::test_dialog_plans_the_restore` | all four | 3 of 3: one `TimeoutError: timed out`, two HTTP 502 | passed in 390-de only |
| `test_unsaved.py::test_vwt_settings_kept_and_the_disk_opens_them` | 1100-en | 1 of 3 | passed |

- The head holds neither of #566's blocks.
  The restore dialog's failure has the signature of the one Block 49 fixes;
  it was not run again locally.
- The virtual WT settings test is one Block 32 fixed.
  This time an event of the server's stream came during its count (Block 52).
- The integrations test and the log's names test,
  which earlier soaks failed, did not fail in this order.

### Blocks 49 and 51, #566

The commits were taken from the local branches onto `main`,
and nothing of #544 came along.
`docs/ui-testing.md` is v1.51.0 there,
and a space lost in `test_sign_in_resend.py` is back.

- `fix(store): A restore's plan grows with the history, not with its square`
- `fix(store): A restore given up leaves the store's connection as it found it`
- `test(ui-test): The restore dialog's counts wait for the settings the page's start sends`
- `test(ui-test): The log's names test holds its own state line, not the server's newest`
  (finding 14 of the v1.9 run's NOTE)
- `test(ui-test): The log's filters test takes the device's lines the server answers, of whatever kind`
  (finding 15)
- `test(ui-test): The log's filters test waits for the device's own answer`
- `merge: main into claude/steady-restore, for AP SteadyTests v1.10, Blocks 49 and 51`

CI:

- Run 47585815590 failed `test_log_filters` in 390-en and 390-de,
  by a bug of the finding-15 commit's own;
  the retry passed.
  The sixth commit above is its fix.
- `main` then moved, with AP KeyLife's #558 and AP MobileApp's #563 and #564,
  and the pull request conflicted in a helper import of `test_server_restore.py`.
  `main` was merged in, both imports kept.
- Run 47587723516 then passed every job it ran.
  It skipped, among others, the Android, platform, LAN and backup-target jobs.
- No soak ran.
  `ui-soak.yml` starts on a pull request only where it changes that workflow
  or `tools/ui-test/soak_summary.py`; #544 does, #566 does not.

### Block 52

`test(ui-test): The counts of what the page draws or reads hold the server's events`

- **Cause,** from a server log of soak 47571812688:
  `test_pairing.py::test_pair_put_into_a_room_and_remove`
  copies a room's settings into the device it pairs.
  The copy writes the presets of the room's RT too, unchanged.
  The server's follow-up reads that RT's C line again 15, 45, 105,
  225 and 345 s later (`internal/server/followup.go`),
  each time with a config event, changed or not.
  The last of them, 345 s after the write,
  fell into the second in which `test_unsaved.py` expects nothing to be drawn.
  The virtual WT is in the same room, so the event drew its form.
- The kit's `known_cube` resets the fake Cube between test files,
  but ends no follow-up.
- The page does right, and keeps the draft.
  No product code changes in this block.
  #544 has no part: `main` has the same test and the same cause.
- **Fix:**
  the kit's helper `held_stream(page)`: during a count,
  the server's events wait at the page's listeners,
  and go on in order afterwards.
- **Sweep:**
  it is used in `test_unsaved.py` (the virtual WT test,
  the only count of drawings),
  in `test_data_updates.py::test_each_source_reads_what_it_read`,
  and in four tests of `test_shell_updates.py`.
  Left out: `test_the_start_reads_the_rooms_once`,
  whose window is a reload of the page, which one hold cannot span,
  and `test_log_updates.py`, which is isolated already.
- Documents: `docs/ui-testing.md` v1.52.0, `docs/testing.md`
  and `tools/ui-test/README.md`.

### Block 53

Three commits:

- `test(testkit): The guard of the kit's imports holds the fake push receiver too`
- `test(cubelan): A hold that a test's wait must see is scaled, and checked as the wait saw it`:
  `TestAStaleCubeAfterTheHold`, and `TestAHoldEndsAtItsTime`,
  whose 300 ms hold the sweep found unscaled.
- `test(server): A context within which the product must act is scaled, a fake's delay after it alike`:
  `TestReachedAfterTheContextEnds`,
  and `TestRetryWaitEndsWithTheContext` of `internal/update`,
  whose 200 ms context the sweep found unscaled.
  Five other unscaled contexts are waited out in full and stay.

## What proved it

### The merged head of #544

Locally, the guidelines check passed 12 of 12,
and `bash -n` and `shellcheck` passed on the emulator's scripts.
CI run 47571812600 is green.
The soak is red, above.

### Blocks 49 and 51

Local, on `main`, old against new, three runs each.
The plants that the NOTE on v1.9's run describes were built anew from it:
the original plant files were not kept.

| Test | Plant | Old | New |
|------|-------|-----|-----|
| `TestRestoreSearchesNoPairs` | the old query form | fails 3 of 3, naming 21 statements | passes 3 of 3, and with `-race` |
| `TestRestoreEndedKeepsTheConnection` | the old `restore.go` | fails 3 of 3, and 3 of 3 with `-race`: the backup left attached, foreign keys off | passes both |
| `test_dialog_plans_the_restore`, 1100-en | the start's push put off to 2.5 s, 3 s waited | fails 3 of 3, "54 of this server's go" where 53 were planned | passes 3 of 3 |
| the log's names test, 390-de, one worker | none: the order of soak 47560522937, with `test_pairing.py` | `main`'s test fails 3 of 3, and in the retry | 18 of 18 pass |
| `test_log_filters` | a battery line in the answer for the device | fails 3 of 3 | passes 3 of 3 |
| `test_log_filters`, after CI | the log's reads held, the reload of all kinds let go first | the commit before fails 3 of 3 with CI's line | passes 3 of 3 |

After `main` was merged into the branch, these ran once and passed:
`go vet` of the store and the server, `gofmt`, the idioms guard,
the two store tests above,
and in 1100-en `test_dialog_plans_the_restore`
with AP KeyLife's `test_restore_asks_for_the_password`.

### Block 52

Local, in 1100-en.

- The virtual WT test, with the RT's week programme written back unchanged,
  and its second without a drawing lengthened to 20 s:
  the old fails 3 of 3 with the soak's message, the new passes 3 of 3.
- A reconnect of the server's planted in `test_rooms_shown_again_reads_nothing`:
  the old fails 3 of 3, the new passes 3 of 3.
- The virtual WT test and the swept tests, once each without a plant:
  7 passed.
- The idioms guard and the guidelines check pass.

### Block 53

Local, with plants, three runs each.

- A file that is no test and imports `internal/push/pushtest`
  passes the old guard and fails the new one.
- Under planted sleeps, the two tests of `internal/cubelan`
  and the two with the contexts fail as they were, and pass as they are now.
- Without plants, all pass.
- `gofmt`, `go vet` for linux, windows and darwin,
  and the guidelines check, 12 of 12.

### Not proven yet

- **No soak has run #566.**
  Whether the restore dialog's test passes in the soak with these fixes is not known.
- **#544 has not been tested with what `main` merged after its CI run.**
  A preview without a textual conflict says nothing of how the two behave.
- **#566's CI ran no platform job,** the ones on Windows and macOS runners,
  though its description leaves Windows and macOS to CI.
  Its last run is also from before #565.
- **Blocks 45 to 48, 52 and 53 have had no CI run.**
  The full Go suites, race, the emulator, and the whole UI suite and its soak
  are still to come, once they are pushed.
- **Block 52's plants ran in 1100-en only,** on its branch.
  That `main` has the same cause was not shown by a run on `main`.

## Where the run went otherwise than the plan

- **Block 51** needed a further commit after CI,
  and its pull request a merge of `main`.
- **Block 52** changes the kit, the tests and their documents only,
  and leaves one test of the kind out (finding 2).
- **Block 53** scales two windows beyond the two the plan names,
  found by the sweep the plan asks for; it is three commits,
  one for each of the findings 1 to 3 of the v1.9 run's NOTE.
- **A correction to the NOTE on v1.9's run,** finding 8:
  it holds only for the page with Block 50.
  By the reading of `main` in the fifth revision of the analysis,
  the three switches are enabled while unread there,
  and a failing list read does show its own error on the card,
  though it says nothing of the switches;
  a failing read of the settings themselves says nothing.
  The earlier NOTE stays as it was written.

## The branches before the second pull request

Previewed with `git merge-tree`;
nothing was built or run on a merged tree.
The files without a path are under `tools/ui-test/`;
`CI.md` is `GUIDELINES/project/CI.md`.

| Pair | Conflicts |
|------|-----------|
| `claude/steady-v19-waits` with `claude/steady-v110-vwt` | `test_data_updates.py`, `test_shell_updates.py`, `test_unsaved.py` |
| `claude/steady-restore`, before it took `main`, with `claude/steady-v19-waits` | `CI.md`, `docs/ui-testing.md`, `test_log.py`, `test_server_restore.py`, `test_sign_in_resend.py` |
| `claude/steady-restore` with `claude/steady-v110-vwt` | `docs/ui-testing.md`, `helpers.py` |
| `claude/steady-restore` with `claude/steady-v110-guard` | `CI.md` |
| `main` with `claude/steady-v110-guard` | `CI.md` |
| `main` with `claude/steady-v19` | `CI.md` |
| `main` with `claude/steady-v110-vwt` | none |
| `main` with `claude/steady-v19-waits` | `CI.md`, `conftest.py`, `helpers.py`, `test_integrations.py`, `test_oidc.py`, `test_opaque.py`, `test_server_restore.py`, `test_users.py` |
| `claude/steady-restore`, as pushed, with `claude/steady-v19-waits` | those eight, `docs/ui-testing.md`, `test_log.py`, `test_sign_in_resend.py` |
| #544 with #566 | none |

- **Block 46's branch now conflicts with `main` in eight files.**
  Just before
  `merge(KeyLife/Block-12): A key held to addresses may manage other users without the password (#558)`
  it conflicted in `CI.md` alone.
- #544 and #566 both raise `docs/ui-testing.md` from v1.50.0 to v1.51.0,
  so that git gives one version to two changes.
  Whichever merges second needs `main` merged in and a higher version.
- Blocks 46 and 52 both took v1.52.0 of the same document:
  settled when the commits are gathered.
- The upward merge of #557, with finding 11 of the v1.9 run's NOTE (D52-A),
  waits for #557's merge.

## From AP MobileApp

- By their message of 2026-12-06,
  the SIGSEGV of `ForgetAllTest`,
  which the NOTE on v1.9's run left open with MobileApp.D128,
  is fixed on `main`:
  `merge(MobileApp/D128-A): The app's channel is added once for each WebView, for every origin (#565)`.
  Their NOTE on `main`, on how D127 to D129 went,
  tells of a new case that crashed the app on `main`'s old code and passed with the fix.
  It says that the match with that crash rests on the case,
  the fault address and that turn from red to green,
  the backtrace having a single native frame.
- Their #564 changes the emulator suite:
  the app's test kit (`Rig.quiet()`, `activity()`, `anew()`)
  and `tools/app-emulator/README.md`.
  Block 43, on #544, and Block 45, on `claude/steady-v19`,
  change the emulator's scripts and that README, not the app's tests.
  The previews show no conflict there;
  no run has tried #564 together with either block.

## Found, for the completion gate

1. The follow-up of a configuration write whose values do not change
   runs all five re-reads, about 6 min,
   and sends a config event at each (`internal/server/followup.go`).
   Seen from Block 52, after the copy of a room's settings,
   which starts no confirmation.
   By reading, not run,
   a write whose confirmation is still open at the first re-read,
   and whose values the C line then shows, ends its follow-up there.
   Whether the others should end sooner is a product choice.
   **Proposed: carry** to the analysis of left-open items.
2. `test_shell_updates.py::test_the_start_reads_the_rooms_once` can still be hit
   by a metadata or connected event of the server's during its reload.
   **Proposed: carry:** a block once the soak shows it.
3. Two texts about the emulator's image are stale on #544's head:
   under "The results" of `tools/app-emulator/README.md`,
   the "about 1.2 GB" that `KEEP=1` keeps is not labelled as the Google APIs image's;
   and the Android emulator job's comment in `.github/workflows/ci.yml` (63 runs,
   7 to 18 min) was measured on the old image.
   **Proposed: fix,** a docs commit in the second pull request.
4. `feat/apartments` numbers its migration 0106,
   which `main` has since given to `0106_token_secret_at.sql`
   (found for the analysis' fifth revision).
   **Proposed: tell** AP Apartments' session.
5. `docs/ui-testing.md` has the same new version on #544 and #566.
   **Proposed: fix** on whichever merges second.

## Open decisions

Asked at the gate and not yet answered.

- **D53,** a soak for #566:
  - **A (recommended),** dispatch the UI soak by hand on `claude/steady-restore` now;
  - **B,** wait for the nightly soak after the merge.
- **D54,** #544's base:
  - **A (recommended),** merge #544 as it is:
    its required checks are green,
    and the preview of its merge with `main` is clean;
    `main`'s own CI tests the combination;
  - **B,** merge `main` into it and push first:
    the combination is tested before the merge,
    but #544's CI starts over, and `main` may move again.
- **D55,** the findings above:
  - **A (recommended),** as proposed there;
  - **B,** change any by number.
