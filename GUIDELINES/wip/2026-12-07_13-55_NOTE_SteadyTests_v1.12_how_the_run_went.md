# NOTE SteadyTests v1.12: how the run went

Two runs of 2026-12-07 in one NOTE.

- **v1.11** made the second pull request's branch ready,
  from the owner's
  `EXEC get Blocks 45–48, 52 and 53 ready to create their PR after merging main`,
  "F3 as proposed", "F6 as proposed" and "D57A".
- **v1.12** built Blocks 56 to 58,
  from "D58A", "59B in a separate PR", "60A", "61A" and `PLAN++`.

## Where it stands

As of 2026-12-07, 13:55.

| Work | Where | State |
|------|-------|-------|
| Blocks 45 to 48 and 52 to 57 | #571, against `main` | merged by the owner at 13:33; CI run 47812837551 and soak 47812999230 green on its head |
| Block 58 | #570, against `main` | merged by the owner at 13:02; CI run 47810314774 green |
| `main` with both | CI run 47821341291, on #571's merge | green; two jobs skipped |

The session merged no pull request, and nothing is retired.
AP FailedSignIns' #568 merged at 13:01, a minute before #570.

## What was done

### Before v1.11: the upward merge, #567

No NOTE told of it yet.
On 2026-12-06, after #544 had merged, `maint/0.17` was merged up as #567,
with Block 50 (#557) and
`fix(ui): The announcement, the intervals and the Limits card wait until their value is read`
(finding 11 of the v1.9 run's NOTE, D52-A).

- CI run 47651736203 was green,
  and the 18 UI test files it touched passed locally, 1377 tests.
  The owner merged it that day.
- **It brought a race into the tests.**
  Since then those controls are disabled before the settings are read too,
  and two tests still took "disabled" for "read" (Block 56).

### v1.11: the second branch

- v1.11 was committed on `maint/0.17`, `chore(aps): +SteadyTests v1.11`,
  and merged up.
- An Opus sub-agent took Blocks 45 to 48 and 52 to 55 onto `main`,
  one by one, as eleven commits on `claude/steady-second`,
  and pushed the branch.
  No pull request was opened then.
- Block 46 conflicted with `main` in 18 files.
  `main`'s code stayed, AP KeyLife's password proof included,
  and the block's scaling was added to it.
- Blocks 46 and 52 conflicted with each other in three tests.
  `docs/ui-testing.md` took v1.52.0, v1.53.0,
  and for Block 55 v1.54.0.
- The sweeps of Blocks 46, 52 and 53 were repeated on the new tree.
  Block 46's found 13 literal waits in tests `main` had gained,
  scaled in a commit of their own:
  `test(ui-test): The UI tests main gained since Block 46 wait by the kit's scaled waits too`.
  The other two found nothing new.
- **Block 54:** the figures come from CI's list of runs,
  the 17 on the present emulator image of 2026-12-05 and 2026-12-06:
  the job took 10.7 to 14.4 min, median 12.4,
  the suite's step 10.2 to 13.6, median 11.7.
  The "about 1.2 GB" is now named as the Google APIs image's.
- **Block 55:** `test_update.py`'s test was the only one with that pattern.

### The nightly soak of `main`, and D58

Run 47781487804, after #567, failed two tests,
and each passed the second time:

- `test_announce_setting.py::test_announce_fixed`, at 1100-de and 390-de;
- `test_icon_choice.py::test_the_choice_in_my_settings`, at 390-de.

The owner chose D58-A: Blocks 56 and 57,
on the second branch before its pull request was opened.

The announcement test's race was in the thresholds' test too,
and that one was seen to fail the same day,
as the session "AP OpenAlerts" reported:
`test_limits.py::test_a_threshold_a_flag_fixes_is_read_only`
in the job "UI test (1100-de)" of #568's first CI run, 47794927413.
The pull request's next run, on a newer head, passed.
Block 56 covers it.

### v1.12: the plan

- `chore(aps): +SteadyTests v1.12` and `chore(aps): +ANALYSIS LeftOpen`
  (the sixth revision, with D60-A's point) went onto `maint/0.17`
  and were merged up.
- Finding 4 of the v1.10 run's NOTE had no session to be told to:
  the owner was given a briefing for AP Apartments in the chat.
- One Opus sub-agent built each pull request.

### Blocks 56 and 57, and D61-A, in #571

**Block 56:**
`test(ui-test): A control a flag decides is read when its line names the flag, not when it is disabled`

- The kit's new `fixed_read` waits until the control is disabled
  and its line names the flag or variable that decides it.
- Four tests take it: the announcement's, the thresholds',
  and the two of the intervals in `test_cube_intervals.py`,
  which held already and now read like the others.
- The sweep found no other test with the race.

**Block 57:**
`test(ui-test): The icon choice test waits for the read that Rooms shown starts, then puts its problems in`

- **Cause:** the test showed Rooms from My settings,
  which reads the rooms,
  and at once put an open window and a lost link into the page.
  The answer of that read, still on its way,
  drew the server's devices over them,
  and nothing read the rooms again.
  What the head then showed, the open window alone,
  is the server's own state of the room.
- **Fix:** the test waits with the kit's `answered` first.
  No other UI test has the pattern;
  the rule is in `docs/ui-testing.md`.

**D61-A:**
`docs(app-emulator): The size that KEEP=1 keeps breaks its lines where the guidelines check expects`

Then `merge: main into claude/steady-second, for AP SteadyTests v1.12`,
and the pull request was opened.

### Block 58, in #570

`fix(server): A write that changes nothing is re-read once`

- **Ends at the first re-read:**
  a write of presets, valve settings or a week programme,
  the API's, judged for each device,
  or a LAN proxy client's that decodes,
  where the device's C line held every value before the write
  and still shows them.
- **Followed as before, all five re-reads:**
  a value changed and changed back before the device took the first change;
  a radiogram that does not decode, a room group among them;
  a write that changes a value;
  presets sent with a display mode;
  a pairing, a settings copy, a restore and a repair;
  and an unchanged write while an earlier change may still arrive.
- The reconnect for the budget waits as long as before.
- **What a user sees:**
  one re-read and the log line
  "device configuration unchanged by the write, its follow-up ended";
  a room's warnings of unlike programmes or temperatures
  come back after about 15 s instead of about six minutes;
  a device whose last follow-up ended without a change seen
  keeps all five re-reads.

### Cleanup

At the owner's `EXEC cleanup (obsolete worktrees and branches)`:

- seven builder worktrees were removed,
  one of them still locked by a finished agent of this session;
- nine local `claude/steady-*` branches, 20 `worktree-agent-*` branches
  and four old remote branches (`steady-app-page`, `steady-load-found`,
  `steady-one-change`, `steady-page-timers`) were deleted,
  after a check that their work is in `main` or in `claude/steady-second`;
- their tips are recorded in
  `GUIDELINES/temp/steady/archive/deleted-branches-2026-12-07.txt`;
- 15 other agent worktrees belong to other work and were left alone.

## What proved it

### #571

CI run 47812837551 passed, "All tests passed" and "Guidelines" with it.
The soak 47812999230, on the same head, passed in all four cases:

| Case | Tests passed | Time |
|------|--------------|------|
| 1100-en | 3108 | 53:36 |
| 1100-de | 2994 | 37:44 |
| 390-de | 3111 | 49:26 |
| 390-en | 2994 | 33:59 |

Local plants, at 1100-en, three runs each:

| Test | Plant | Old | New |
|------|-------|-----|-----|
| `test_update_asks_in_the_page` (55) | a POST sent from the page after Cancel | the server answers it, 3 of 3 | aborted, 3 of 3 |
| the announcement's and the thresholds' tests (56) | the settings' read held back 1.5 s | fail 3 of 3 | pass 3 of 3 |
| the two intervals' tests (56) | the same | pass 3 of 3 | pass 3 of 3 |
| the icon choice's test (57) | the rooms' answer handed over just after the problems are put in | fails 3 of 3 with the soak's message | passes 3 of 3 |

For v1.11's branch also, locally:

- Block 52's two resolved tests, once each at 1100-en;
- the kit's `api_call` against an answer 7 s late:
  got it 3 of 3 at scale 2, and gave up after 5 s at scale 1;
- the fingerprint enrollment's test by name;
- `make ui`, `make ui-check`, `gofmt`, `go vet` for linux, windows and darwin,
  the idioms guard, the guard of the kit's imports, pyflakes, shellcheck
  and the guidelines check.

### #570

| Test | Old | New |
|------|-----|-----|
| `TestUnchangedWriteReadOnce`, the API's and a proxy client's | fails 3 of 3, also with `-race` | passes 3 of 3 |
| `TestUnchangedWriteFollowedAsBefore`, nine cases | passes | passes |
| `TestUnchangedWriteBudgetAsBefore` | passes | passes |

The last two are guards; planted faults were caught.
CI run 47810314774 passed.

### `main`

CI run 47821341291, on #571's merge, passed every job it ran.
It skipped "Code result" and "Build / Android app".

### Not proven yet

- **No soak has run `main` with #568, #570 and #571 together.**
  The soak's head had neither of the first two.
- **Block 58 ran against the fake Cube only.**
  No real Cube was written to.
- **The icon choice's failure was reproduced by a plant only.**
  One green soak does not show that a rare failure is gone.
- **The plants ran at 1100-en only,**
  the soak's failures were at 1100-de and 390-de.
- **The size of the virtual device on the present image**
  was not measured again (Block 54).

## Where the run went otherwise than the plan

- **#571 was merged before its soak had finished:**
  at 13:33, about five minutes early,
  when two of the four cases had passed.
  The other two passed after the merge, on the same head, by 13:39.
- **v1.11's builder was refused a rewrite of its history.**
  To remove a layout warning that its Block 54 commit left
  in `tools/app-emulator/README.md`,
  it tried `git reset --hard HEAD~1`;
  the permission check refused, it did not try again,
  and the warning stayed until D61-A.
- **Block 57's first plant,** the answer 1.5 s late, let the old test pass;
  the one above makes the order certain.
- **Block 58's guard** counts the re-reads as lower bounds.
- **Blocks 56 and 57** were checked with `py_compile`,
  pyflakes not being at hand,
  and added no rule to the idioms guard
  against a wait for "disabled" alone.
- **The SSH agent was unsteady** on 2026-12-07:
  fetches and pushes failed or hung now and then and went through later.

## Found, for the completion gate

1. A write that arrives while the follow-up re-reads its device
   can get one re-read fewer:
   `followUpStep` (`internal/server/followup.go`) lists the due devices first
   and counts the finished re-read for whatever entry is there afterwards.
   Older than Block 58; by reading, not run.
   **Proposed: carry** to the analysis of left-open items.
2. A device whose follow-up ended without a change seen
   has no unchanged write ended early until a change is seen.
   Block 58 is cautious there on purpose.
   **Proposed: recorded,** no action.
3. The guidelines check warns of the line layout
   in `docs/testing.md` (lines 40, 51 and 507)
   and `docs/ui-testing.md` (line 849), all older than these runs.
   **Proposed: drop.**
4. It warns likewise of three lines that Block 58 added,
   two in `docs/api-v1.md` and one in `docs/proxy.md`.
   **Proposed: drop:** warnings only,
   and no pull request of this plan is open to take them.
5. No soak has run `main` with #568, #570 and #571 together.
   **Proposed: wait** for the nightly soak.
6. Two builder worktrees remain,
   with the merged local branches `claude/steady-second`
   and `claude/steady-unchanged-write`.
   **Proposed: fix:** remove them.

## Open decisions

For the completion gate; none is answered yet.

- **D62,** finding 1:
  - **A (recommended),** carry it to the analysis of left-open items;
  - **B,** a block of this plan now;
  - **C,** drop it.
- **D63,** finding 2:
  - **A (recommended),** recorded, no action;
  - **B,** a block that lets such a device's mark lapse after a time.
- **D64,** findings 3 and 4:
  - **A (recommended),** drop the warnings;
  - **B,** break those lines anew in one documentation commit.
- **D65,** finding 5:
  - **A (recommended),** wait for the nightly soak;
  - **B,** start a soak on `main` now.
- **D66,** finding 6:
  - **A (recommended),** remove the two worktrees and branches;
  - **B,** keep them until the plan is retired.
