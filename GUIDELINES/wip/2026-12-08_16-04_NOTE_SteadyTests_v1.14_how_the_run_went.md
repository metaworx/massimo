# NOTE SteadyTests v1.14: how the run went

The run of 2026-12-08, after v1.13's completion gate,
from the owner's `EXEC D68A directly onto main` and `PLAN D69A find the cause`,
and then `PLAN++ D67-A D69-A`.

## Where it stands

As of 2026-12-08, 16:02.

| Work | Where | State |
|------|-------|-------|
| Block 61 | #576, into `maint/0.17` | open; CI run 48086183654 green |
| Block 62 | #575, into `maint/0.17` | open; CI run 48084601978 green |

The session merged no pull request, and nothing is retired.
Three builders' worktrees are still there:
`agent-a67051678c66d6e2c` (v1.13),
`agent-a7e553fe054d66d01` and `agent-a8d918d68fcec7dbe`.

## What was done

### Before v1.14

- The owner merged #572 and #573.
- `merge: maint/0.17 into main, with SteadyTests Block 59 (#572)`
  and, for D68-A,
  `docs(ci): The CI conventions' line on the tests' scale is broken anew`
  went onto `main`; its CI runs 48076265005 and 48076548563 passed.
- D69's cause was found under `PLAN`,
  with a throwaway test, deleted afterwards.

### v1.14

- `chore(aps): +SteadyTests v1.14` went onto `maint/0.17` and was merged up.
- One Opus sub-agent built each block.

**Block 61:**
`test(ui-test): The who choice's test waits for the owner, not for a capability`

- **Cause: the test, not the page.**
  A sign-in of another user without a sign-out forgets the one before
  and closes its card before it reads who is in,
  and `hasCap` answers yes for nobody known.
  So the test's wait could pass early,
  and the log it then opened asked for no users.
- The test now waits for the owner by name.
- No other test has the pattern: no helper of the kit.

**Block 62:**
`fix(server): A structure change stays read back while it is checked`

- **Cause:**
  `structureStep` took a due watch off the list while it checked it,
  and the room checks read that list to know which rooms to leave out.
- A watch now stays on the list, takes its next time there,
  and leaves it before the change's line is logged.
- The sweep found no other place with the pattern.

## What proved it

- **Block 61,** at 390-en, with who is in answered 1.5 s late:
  the old test fails 3 of 3 with the CI run's message,
  the new one passes 3 of 3;
  without the delay it passes in all four cases.
- **Block 62,** `TestStructureKeptWhileChecked`:
  fails 3 of 3 on the old code,
  passes 3 of 3 on the new, and once with `-race`.
- A trial merge of each branch into `main` had no conflict.
  Nothing of them was pushed.

### Not proven yet

- **Block 62 ran against the fake Cube only.**
  No real Cube was written to.
- **The upward merges are not done:**
  they follow the owner's merges of #575 and #576.
- **No soak has run with Blocks 59, 61 and 62.**

## Where the run went otherwise than the plan

- **Block 61's first try at the fix** waited for the wrong sign-in and failed 3 of 3;
  it was not committed.

## Found, for the completion gate

1. A user who opens the log after the sign-in card has closed
   and before the read of who is in has answered
   gets no who choice until the log is opened again:
   `logLoadUsers` (`internal/server/ui/src/log/store.ts`)
   records the empty list as read for nobody,
   and nothing asks again when who is in arrives while the log is shown.
   The window is one read of `/me`,
   after another user signs in without a sign-out.
   **Proposed: carry** to the analysis of left-open items.

## Open decisions

For the completion gate; not answered yet.

- **D70,** finding 1:
  - **A (recommended),** carry it to the analysis of left-open items;
  - **B,** a block of this plan now, a fix of the page into `maint/0.17`;
  - **C,** drop it.
