# NOTE SteadyTests v1.13: how the run went

The run of 2026-12-08,
from the owner's answers to v1.12's completion gate:
"62b", "63a", "64b", "65 should have run by now. check.",
"66a both branches and worktrees" and `EXEC`.

## Where it stands

As of 2026-12-08, 14:15.

| Work | Where | State |
|------|-------|-------|
| Block 59 | #572, into `maint/0.17` | open; CI run 48064129182 green on the failed job's second attempt |
| Block 60 | #573, against `main` | open; CI run 48065170595 green |

The session merged no pull request, and nothing is retired.
The builder's worktree, `agent-a67051678c66d6e2c`, is still there,
with the trial merge's files under its `GUIDELINES/temp/`.

## What was done

- **D65:**
  the nightly soak 48045404659 had run and passed,
  on `main` with #568, #570 and #571.
- **D66-A:**
  the two builder worktrees were removed,
  with `claude/steady-second`, `claude/steady-unchanged-write`
  and their two `worktree-agent-*` branches, all four in `main`.
  Both worktrees were still locked, by a process that no longer ran.
  The tips are in `GUIDELINES/temp/steady/archive/deleted-branches-2026-12-08.txt`.
- **D63-A:**
  recorded, nothing changed.
- `chore(aps): +SteadyTests v1.13` went onto `maint/0.17` and was merged up.
- One Opus sub-agent built both blocks.

**Block 59:**
`fix(server): A re-read counts only for the write it was due for`

- A re-read now counts only for the entry that was due for it:
  one that a newer write replaced, or a deleted device's,
  is neither counted nor ended.
- The entry is looked up,
  the open writes judged and the re-read counted under one lock,
  the follow-up's, taken before the confirmations'.
- `structureStep` and `confirmStep` have not the same pattern;
  finding 3 is what the look at them gave.

**Block 60:**
`docs: The lines the guidelines check warned of are broken anew`

- The seven lines of v1.12's findings 3 and 4,
  in `docs/testing.md`, `docs/ui-testing.md`,
  `docs/api-v1.md` and `docs/proxy.md`.

## What proved it

- `TestFollowUpOfAWriteDuringAReread`, with one re-read and with two:
  fails 3 of 3 on the old code,
  passes 3 of 3 on the new, and once with `-race`.
- A trial merge of Block 59's branch into `main` had no conflict;
  there the new test and Block 58's three passed 3 of 3,
  and once with `-race`.
  Nothing of it was pushed.
- Block 60 changes no word,
  and the guidelines check warns of seven lines fewer and of none new.

### Not proven yet

- **Block 59 ran against the fake Cube only.**
  No real Cube was written to.
- **The upward merge is not done:**
  it follows the owner's merge of #572.
- **No soak has run with Block 59.**

## Where the run went otherwise than the plan

- **#572's first CI attempt was red,** by one UI test that it does not touch (finding 1);
  only that job was run again.
- **The first warned line of `docs/testing.md`** is broken in a smaller step
  than the reflow tool proposed.

## Found, for the completion gate

1. `test_log_updates.py::test_the_who_choice_follows_another_user_without_a_sign_out`
   failed once at 390-en, in #572's first CI attempt:
   its wait of 5 s for the answer of `GET /api/v1/users` ran out.
   It passed on the job's own second try.
   No earlier sighting was found, and the cause is not known.
   The builder's guess, that the page asks before the test listens,
   does not fit:
   the users are read only when the log page is opened,
   which the test does inside its wait.
   **Proposed: fix** in this plan.
2. The guidelines check warns of one more line that a block of this plan added,
   in `GUIDELINES/project/CI.md` (Block 33), which D64's list did not have.
   **Proposed: fix.**
3. `structureStep` (`internal/server/structure.go`) takes a due watch of a
   structure change off the list while it handles it,
   at its last check for as long as a reconnect takes.
   `structureRooms` (`drift.go`) does not see its rooms then,
   so the room checks take them early,
   and the drift tests' `settled()` (`config_api_test.go`) can return early.
   By reading, not run.
   **Proposed: fix.**

Recorded without a decision:
a newer write whose first re-read came before its expectation was registered
would still be judged without it.
That needs 15 s between two calls of one goroutine, and is left as it is.

## Open decisions

For the completion gate; none is answered yet.

- **D67,** finding 1:
  - **A (recommended),** a block of this plan, the cause found first;
  - **B,** carry it to the analysis of left-open items until the soak shows it;
  - **C,** drop it.
- **D68,** finding 2:
  - **A (recommended),** break it anew with #573 before its merge,
    or with the next pull request if #573 is merged by then;
  - **B,** drop it.
- **D69,** finding 3:
  - **A (recommended),** a block of this plan, a fix into `maint/0.17`;
  - **B,** carry it to the analysis of left-open items;
  - **C,** drop it.
