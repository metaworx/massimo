# NOTE SteadyTests v1.9: how the run went

The owner's `PLAN++ as recommended` with D44-A to D47-A ("#541 is on main now")
and `EXEC clear` of 2026-12-05, for v1.8 and v1.9 (Blocks 45 to 50),
and `EXEC D48-A` later that day.

## Where it stands

| Work | Where | State |
|------|-------|-------|
| Blocks 33 to 44 | #544, against `main` | CI was green before `main` moved; the soak red; it conflicts again, and a builder is merging `main` into it |
| Block 50 | #557, against `maint/0.17` | CI green; not merged, the owner merges |
| Blocks 45, 47, 48 | local branch `claude/steady-v19` | built, not pushed |
| Block 46 | local branch `claude/steady-v19-waits` | built, not pushed |
| Block 49 | local branch `claude/steady-v19-restore` | built, not pushed |
| The log test's fix | local branch `claude/steady-v19-log` | built, not pushed; no block yet (D50) |
| The refused logout (D48-A) | AP MobileApp | built and merged there |

Neither #544 nor #557 is merged, and nothing is retired.
The pull request for Blocks 45 to 49 follows once #544 is merged (D44-A).

## What was done

- v1.8 and v1.9 were committed on `maint/0.17` and merged up into `main`.
- `EXEC clear`:
  the session's earlier builder worktrees and local `claude/steady-*` branches
  were removed, all but `claude/steady-v16`;
  one worktree's scratch was archived first.

### On #544

- `main`, with #541, was merged into its branch:
  `merge: main into the SteadyTests v1.6 branch, with #541`.
- **A log line was lost in that combination,**
  with no textual conflict:
  Block 42's case, together with AP ChangeRaces' change,
  silently swallowed the "poll failed" line of a failed poll write.
  Fixed: `fix(cubelan): A poll whose write fails is logged with its cause again`.
- **CI run 47560523240 then failed only on armv6** (`TestErrorWatchBack`),
  and with it the aggregate job.
  Fixed:
  `test(server): TestErrorWatchBack keeps its flag through the reset,
  so that its late report stays late`.
  CI run 47565011624 on that head was green.
- After `main` moved with #559 and #561, #544 conflicted again.
  As this is written, another builder is merging `main` into it;
  no result is recorded here.

### The soaks of #544

| Run | Head | Result |
|-----|------|--------|
| 47560522937 | before the armv6 fix | 390-de red: `test_integrations_may_ask_keeps_the_focus` (Block 50) 2 of 3 and `test_log.py::test_log_names_devices_once_the_rooms_come` 3 of 3; the other three cases passed |
| 47565011556 | with the armv6 fix | 1100-en and 390-de passed; 1100-de failed only the log names test, 3 of 3, the same assertion with an empty value (this run's file order was not checked); 390-en failed only the integrations test, 1 of 3 |

The integrations test's fix is Block 50's, in #557;
the log test's fix is local.
Neither is on #544.

## What proved it

### The two fixes on #544

- **The poll's log line,** `TestAFailedPollWriteIsLogged`, three runs each:
  it fails with the silent case taking every `ErrNotConnected` again,
  fails with that case taken out,
  and passes with the fix, also with `-race`.
- **armv6,** cause reproduced:
  the fake's `r:` clears the flag,
  a poll changes the entry before the test's own call of `watchErrors`,
  or between the pump's `autoReset` and `watchErrors`,
  and that counts as the first report after the reset.
  With 300 ms planted at either place, the old test fails 3 of 3
  (`next_report` false) and the new one passes 3 of 3, and 3 of 3 with `-race`.
  Of 22 server tests with error flags or the resets' clock, run by name,
  only this one hands the server a report of its own.

### Blocks 45, 47 and 48

- **45,** `test(app-emulator): A lost fingerprint enrollment fails every run`:
  with the loss planted, without an emulator,
  the old `run.sh` went on 3 of 3 and the new one stopped 3 of 3
  (`TestEnrollmentFailsEveryRunWithoutIt`).
- **47,** in the commit
  `chore(config): The fake push receiver under internal/push/pushtest/ is not shipped`,
  takes the contract from v1.29.0 to v1.30.0;
  the changelog check proved it 3 of 3 each way.
- **48,** in the commit
  `test(cubelan): A test connection that must stay up waits a second, scaled, for a reply`, puts `testkit.LiveReplyTimeout()` in the places AP ChangeRaces named and, by the sweep, in `TestProxyKeepsClientsThroughAResumedHold` and `TestAHeldCubeIsListedAsHeld`.
  With replies planted 150 ms and 300 ms late,
  the old tests fail 3 of 3 and the new ones pass 3 of 3.
- For the three: the guidelines check 12 of 12, `check-versions` clean,
  `gofmt`, `go vet` for three platforms, `shellcheck`
  and `go test ./tools/app-emulator/...`.

### Block 46

`test(ui-test): The UI suite's waits follow UI_TEST_SCALE`
(66 files, `docs/ui-testing.md` v1.52.0).

- Cause: a number given to a Playwright timeout, to `set_default_timeout`
  or to `urlopen` took no `UI_TEST_SCALE`.
- Recounted: 162 `timeout=10000` lines in 36 files;
  the new guard counted 306 literals of 1000 ms or more in 44 files
  and 12 deadlines in 8 files.
  Both allowance lists are now empty;
  the `wait_for_timeout` list is down to 83 pauses in 28 files.
- Kit: `page_defaults`, `scaled_ms`, `look_ms`, `open_details`, `wait_rooms`,
  `QUIET_JS`; `api_open` and `api_call` scaled.
- Proofs at 1100-en: a compare request answered 12 s late at scale 2 fails
  the old test 3 of 3 and passes the new one 3 of 3;
  an `api_call` answered 7 s late likewise;
  the guard fails on a planted literal.
- 118 items through the rewritten code ran locally: 117 passed,
  one failed by the rewrite's own bug (a shadowed `ok`), fixed, then 6 of 6.
  The 118 were not run again after that fix.
  The screenshots run took all 59.

### Block 49

The soak's two failures have two causes.

- **2026-12-04** (a timeout, then HTTP 502), shipped code:
  four queries in `restore.go` searched an index by two `IN` lists (at n=1000,
  7.5 to 10.7 s, where the test waits 5 s);
  and a restore whose request ended midway left the backup attached and foreign
  keys off, by a rollback that ran asynchronously,
  so that every later restore answered 502 until a restart.
  `fix(store): A restore's plan grows with the history, not with its square` and
  `fix(store): A restore given up leaves the store's connection as it found it`,
  each with a CHANGELOG fragment under Fixed.
  `TestRestoreSearchesNoPairs` and `TestRestoreEndedKeepsTheConnection`:
  the old code fails 3 of 3, the new passes 3 of 3, also with `-race`.
- **2026-12-01** (54 rows, 53 wanted), a defect of the test:
  the page's start sends its settings about a second after the load.
  `test(ui-test): The restore dialog's counts wait for the settings
  the page's start sends` (kit `start_pushed`).
  Planted, the old test fails 3 of 3 with the soak's line,
  and the new one passes 3 of 3.

### Block 50

`fix(ui): A setting saved at once waits until its value is read`, #557.

- Cause confirmed: "Integrations may ask" was drawn off and enabled
  before `integrations.requests`, stored on, was read;
  `page.unroute` then let the held PUT through,
  and it stored false on the test's server.
- The page: `useSetOnceRead` (`shared/question.tsx`);
  the connect page's appearance select is fixed in its own script.
- The kit: `unhold`, which aborts a held write at cleanup,
  in 43 cleanups in 13 files.
- Three runs each at 1100-en and 390-de:
  the old failed every time, the new passed every time.
  CI run 47561729833 is green, 21 passing and 7 skipped.

### The log test

The commit
`test(ui-test): The log's names test holds its own state line, not the server's newest`
changes `tools/ui-test/test_log.py` alone.

- Cause: the test took the newest state line of the server's shared log;
  `test_pairing.py::test_put_into_a_room_from_devices_without_a_room` (AP
  FakeGroup, Block 3) leaves one that names a device it then removes.
  It depends on the order of the files; `main` fails the same;
  no change of #544 and no product defect.
- With the seed of soak 47560522937, one worker, 390-de, each test three times:
  #544's head and `main`, as they then stood, fail 3 of 3, the retry too;
  the fixed test passes 3 of 3.
  With the page's room lookup removed, the fixed test fails.

### Not proven yet

No whole suite ran locally.
Blocks 45 to 49 and the log test's fix have had no CI run: the Go suite, race,
armv6, Windows, macOS, the whole UI suite and the emulator are CI's,
once they are pushed.

## Where the run went otherwise than the plan

- **Blocks 40 and 42** each needed a further fix on #544, above.
- **Block 45** moved the tally and the enrollment into a new
  `tools/app-emulator/judge.sh`.
- **Block 46** changes how some tests behave:
  the waits for room tiles after a load are now 30 s, scaled;
  four pages without a default timeout (the server page of `test_connect.py`,
  three probe pages of `test_opaque.py`) go from 30 s to 5 s, scaled;
  a Playwright error in a settled look is retried;
  two asserts of `test_room_more.py` are merged.
- **Block 48** makes a loss that these tests wait for take about 2 s now.
- **Block 49** is for `main` only: `restore.go` is not on `maint/0.17`,
  and `downgrade` and `migrate` there run with `context.Background`.
  On `main`, they take the same `beginHeld` and `commitHeld`, for consistency.
  The store's restore and downgrade tests ran once by name pattern,
  beyond the touched ones.

## The local branches before their pull request

Previewed with `git merge-tree` against `main` with #559, #560 and #561 on it;
nothing was built or run on a merged tree.

| Branch | With `main` |
|--------|-------------|
| `claude/steady-v19` | conflicts in `GUIDELINES/project/CI.md` only |
| `claude/steady-v19-waits` | conflicts in `GUIDELINES/project/CI.md` only |
| `claude/steady-v19-restore` | conflicts in `GUIDELINES/project/CI.md` only |
| `claude/steady-v19-log` | conflicts in `GUIDELINES/project/CI.md` only |

- That conflict comes from #544's work, which all four stand on:
  the head of #544 from before the builder's merge conflicts there alone too,
  in the title's version, v1.79.1 on `main` against v1.80.0 on the branch.
- #559 changed the emulator suite, which Blocks 43 and 45 change too.
  Git merges `tools/app-emulator/` without a conflict;
  whether the two work together only a run shows.
- Among themselves:
  Block 46's and Block 49's branches conflict in `test_server_restore.py`
  and `test_sign_in_resend.py` (helper import lines);
  Block 46's and the log fix's in `test_log.py`;
  the other four pairs of the four branches merge without a conflict.
- Block 49's two store fixes, and the log test's fix,
  each also apply to `main` without #544, with no textual conflict.

## The upward merge of #557

To do once the owner has merged #557; `main` then goes into #544's branch
where #544 is still open.

- Previewed conflicts: `docs/app.md`, `docs/ui.md`, `docs/ui-testing.md`
  (its title takes a version above `main`'s), `maintenance/Maintenance.tsx`,
  and under `tools/ui-test/`: `test_admin_updates.py`, `test_backup.py`,
  `test_cubes.py`, `test_maint_updates.py`, `test_new_batteries.py`,
  `test_refresh_now.py`, `test_room_more.py`, `test_settings.py`,
  `test_unsaved.py` and `test_users.py`.
- #544 shares `docs/ui-testing.md`, the UI tests' README,
  `test_admin_updates.py`, `test_password_eye.py`,
  `test_stream.py` and `test_unsaved.py`.
  In `switch_saved_at_once`, #544's body stays (it drops `then_refused`),
  and takes the wait for the switch enabled, and `unhold`.

## The refused logout (D48-A)

- Sent to the session "MobileApp, Block 8: login by fingerprint":
  `HeldTest.aSessionTheServerEndedIsNotLoggedOut`, CI run 47549918985.
  As read, not reproduced:
  the list's session check posts the revoke code a sign-out just noted,
  so the logout is refused;
  the refusal's log row is written up to a minute later,
  and so is blamed on a later step.
- It was built there as MobileApp.D126-A and is merged:
  `merge(MobileApp/D126-A): Post no revoke code while its session signs out (#560)`.
  It brings the kit helpers `Host.stamp()` and `Host.refusedSince()`,
  which judge refused rows by their time, and `HeldTest` uses them.
  Their NOTE on `main`, on how D122 to D126 went,
  says the race is the likely cause, not shown.

## A correction to the NOTE on v1.7

The NOTE of 2026-12-04 on how v1.7's run went, under "Found outside the plan",
first item,
says that `ForgetAllTest`'s SIGSEGV came 330 ms after the fingerprint's touch.
It came 327 ms after the test's **tap** on a server's row.
AP MobileApp's review, from the run's artifact and WebView 113's source,
traced it to the tap swapping the web message listener
while the list's page is live (WebView up to at least 147).
Their guard on stale channels (their D124-A) does not stop it, the review found,
and is held, not pushed;
the fix is open with the owner as MobileApp.D128.
The earlier NOTE stays as it was written.

## Found, for the completion gate

1. Nothing guards that only test files import `internal/push/pushtest`,
   which Block 47 takes out of the shipped paths;
   `TestOnlyTestsImportTheKit` covers `internal/testkit` only.
   **Proposed: fix,** the guard covers both.
2. `TestAStaleCubeAfterTheHold` (`internal/cubelan/link_linux_test.go`)
   uses an unscaled 200 ms hold,
   then waits for the held state and reads it again.
   **Proposed: fix,** the hold scaled,
   and the check made on the state the wait saw.
3. `TestReachedAfterTheContextEnds` (`internal/server/config_api_test.go`)
   gives the queue an unscaled 50 ms context,
   within which it must write the `0x22` line.
   **Proposed: fix,** that window and the fake's 300 ms delay scaled alike.
4. `docs/testing.md` was expected to conflict
   between Block 46's branch and that of Blocks 45, 47 and 48.
   **Proposed: drop:** previewed, they merge without a conflict.
5. Blocks 46 and 49 each raise `docs/ui-testing.md` to v1.52.0,
   which git merges without a word.
   **Proposed: fix** when the commits are gathered: the later takes v1.53.0,
   and the conflicts between the branches, above, are settled there.
6. `feat/apartments` also changes `restore.go`.
   **Proposed: carry** to that branch's work,
   which meets Block 49's fix when it merges `main`.
7. My settings show the browser's stored copy until the server's preferences
   come, and a change made in that window is overwritten by the answer;
   #557 leaves it so.
   **Proposed: carry** to the analysis of left-open items:
   what such a change should do is a choice of its own.
8. Where a read fails, the control stays disabled until the page is shown again;
   the Integrations and password switches are read after their cards' lists,
   so a failing list read leaves them disabled, with no message there.
   **Proposed: carry,** with 7: disabled is safe,
   and a message is a choice about the page.
9. The app's appearance select is enabled after a failed answer,
   as "as the system".
   **Proposed: drop:** it showed that before the fix too,
   and kept disabled it could not be set at all.
10. On a second local pass over used servers, with video and trace,
    `test_revoke_ends_after_the_limit` and
    `test_leaving_dialog_shows_a_failed_form_and_closes_itself`
    failed at clock-timed lines ahead of the changed cleanups;
    they passed in first passes, alone and in CI.
    Possibly flaky on slow runs.
    **Proposed: carry:** a block once the soak shows one.
11. `main` has Block 50's pattern in new forms:
    the announcement uses `useSetRow`,
    and the intervals and the Limits card use `StepSelect` (`shared/steps.tsx`),
    empty but enabled while the setting is null;
    and tests that are only on `main` need the `unhold` sweep again.
    **Proposed: fix** in the upward merge: disabled until read, and the sweep.
12. The pump judges an event against the snapshot at the time it handles it:
    a report from before the Cube's answer to `r:`,
    handled after a poll that changed the entry,
    counts as the first report after the reset.
    A user then reads "communication error back N min after the automatic reset"
    instead of "... at the device's next report ...", with `next_report` false;
    warning, alert and hold are unchanged.
    It needs the pump to lag by seconds.
    No product code was changed.
    **Proposed: carry** to AP RadioHealth, whose ground it is.
13. From reading only: "has reported since the reset" is not restored after a
    restart, so that `next_report` can then be true wrongly.
    **Proposed: carry** to AP RadioHealth, with 12.
14. `test_log_names_devices_once_the_rooms_come` fails by the order of the files.
    **Proposed: fix:** built; D50 says where it goes.
15. `test_log_filters` still expects only state or config lines
    for the first room's RT or WT, a weaker form of the same assumption.
    **Proposed: fix,** with 14, in the block D50-A would add.

## Open decisions

Asked and not yet answered.

- **D49,** where Block 49's two store fixes go:
  - **A (recommended),** a pull request of their own against `main` now;
  - **B,** with Blocks 45 to 48, after #544.
- **D50,** where the log test's fix goes:
  - **A (recommended),** into that same pull request,
    under a new Block 51 that plan v1.10 adds;
  - **B,** onto #544 now.
