# NOTE SteadyTests v1.15: how the run went

The run of 2026-12-08, after v1.14's completion gate,
from the owner's `PLAN++ D70-B`,
and then "both merged. should be merged up onto main".

## Where it stands

As of 2026-12-08, 17:06.

| Work | Where | State |
|------|-------|-------|
| Block 63 | #578, into `maint/0.17` | open; CI run 48096752518 green |

The session merged no pull request, and nothing is retired.
Four builders' worktrees are still there:
`agent-a67051678c66d6e2c`, `agent-a7e553fe054d66d01`,
`agent-a8d918d68fcec7dbe` and `agent-af5baa1f90afb09fd`.

## What was done

- The owner merged #575 and #576:
  `merge: maint/0.17 into main, with SteadyTests Blocks 61 and 62 (#576, #575)`
  went onto `main`, and the structure tests passed on it, run by name.
  Its CI run 48096165458 was still running;
  later runs on `main` were cancelled or pending behind newer pushes.
- `chore(aps): +SteadyTests v1.15` went onto `maint/0.17` and was merged up.
- One Opus sub-agent built the block.

**Block 63:**
`fix(ui): The log shown before who is in is known gets its who choice`

- **Cause:**
  a log opened while nobody was known recorded an empty list of users as read,
  and nothing asked again when who is in arrived.
- Nothing is read or recorded for nobody,
  and the users are asked for when who is in changes while the log is shown
  (`internal/server/ui/src/log/store.ts` and `index.tsx`).
- The kit's `hold()` takes `after=n`, which lets the first requests through
  (`docs/ui-testing.md` v1.46.0).

## What proved it

- The new test fails 3 of 3 on the old page,
  and passes 3 of 3 on the new, in all four cases.
- `test_log_updates.py` passed once in all four cases, 136 tests.
- A trial merge into `main` conflicts in `docs/ui-testing.md`
  and in one import line of `test_log_updates.py`;
  resolved there, both tests of the who choice passed at 1100-en.
  Nothing of it was pushed.
- Of the analysis of left-open items' entry on the who choice
  the test covers the path of a pasted key,
  not that of the first owner made on an open server.

### Not proven yet

- **The upward merge of #578 is not done,**
  and follows the owner's merge.
- **No soak has run with Blocks 59 to 63.**

## Found, for the completion gate

From Block 63's sweep and a reading of `login.js`, not run.
All three are in the same window:
the sign-in card has closed, and who is in is not yet read.

1. A "Mark seen" of the log's problems is saved to the browser
   instead of the user's record (`loadLogSeen`, `log/alerts.ts`).
2. My profile and Notifications, shown then, stay unread until shown again.
3. Pages gated by `can()` read as if it were allowed.
   They read at every showing and record nothing:
   harmless, no decision.

Their shared root: `finishSignIn` closes the card and only then reads who is in
(`afterLogin`), except for the first owner, where it reads first.

**Proposed for 1 and 2: fix** at the root, in this plan.

## Open decisions

For the completion gate; not answered yet.

- **D71,** findings 1 and 2:
  - **A (recommended),** a block of this plan at the root:
    the card closes only once who is in is read,
    a fix of the page into `maint/0.17` that adapts Block 63's test;
  - **B,** carry them to the analysis of left-open items;
  - **C,** drop them.
