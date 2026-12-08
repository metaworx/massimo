# NOTE SteadyTests v1.16: how the run went

The run of 2026-12-08, after v1.15's completion gate,
from the owner's `PLAN++ D71-A`,
and then "#578 merged".

## Where it stands

As of 2026-12-08, 18:06.

| Work | Where | State |
|------|-------|-------|
| Block 64 | #583, into `maint/0.17` | open; CI run 48111187540 green |
| Fix of Block 63's test | #582, into `main` | merged by the owner; `main`'s CI run 48111571517 passed |

The session merged no pull request, and nothing is retired.
Five builders' worktrees are still there:
`agent-a67051678c66d6e2c`, `agent-a7e553fe054d66d01`,
`agent-a8d918d68fcec7dbe`, `agent-af5baa1f90afb09fd`
and `agent-aa0380a8bccda7589`.

## What was done

- The owner merged #578 while v1.16 was being written.
- `chore(aps): +SteadyTests v1.16` went onto `maint/0.17`,
  and `merge: maint/0.17 into main, with SteadyTests Block 63 (#578) and v1.16`
  onto `main`, with both sides kept in `docs/ui-testing.md`
  and in one import line of `test_log_updates.py`.
- That merge turned `main` red, and #582 fixed it (below).
- One Opus sub-agent built the block.

**Block 64:**
`fix(ui): The sign-in's card closes only once who is in is read`

- **Cause:**
  the sign-in closed its card and only then read who is in.
  The page's start and Log out, waiting for the card,
  sent their own read again only after it had closed.
- The sign-in now reads who is in, or takes a read it made already,
  applies it, and then closes the card;
  a start that waited takes that read
  (`internal/server/ui/login.js` and `app.js`).
- A read that fails closes the card as before, and who is in is read again.

**#582:**
`test(ui-test): The who choice's test takes the page's default timeout`

- `main`'s `TestOldIdioms` refused a literal timeout that came with Block 63.
  `maint/0.17` has no such guard,
  and the session had not run it on the merged tree.
- The session "MobileApp, Block 8: login by fingerprint" reported it.
- CI run 48104574894 on `main` failed in "Vet and test"
  and "Test (armv6, QEMU)", both only on that test.

`main`'s CI run 48096165458, on the merge of Blocks 61 and 62,
still running in the v1.15 NOTE,
showed as failed only because GitHub gave no runner to "macOS LaunchDaemon".

## What proved it

- The merge of #578:
  both tests of the who choice passed at 1100-en, and `make ui-check`.
- #582: `TestOldIdioms` passed,
  and the test passed in all four cases.
- Block 64, as its builder reports:
  the new test fails 3 of 3 on the old page at the page's start,
  with another user's password and with the owner's key,
  and passes 3 of 3 on the new, at 1100-en;
  seven sign-in test files passed in all four cases, 584 tests.
- Also the builder's: on a trial merge into `main`, resolved,
  the idiom guard and five sign-in test files passed, 101 tests.
  Nothing of it was pushed.
- The session read the changes to the page and found nothing to change.

### Not proven yet

- **The upward merge of #583 is not done.**
  It conflicts in `app.js`, `docs/ui-testing.md`
  and the two UI test files.
- **No soak has run with Blocks 59 to 64.**

## Where the run went otherwise than the plan

- **The first push of v1.16 was refused:**
  `maint/0.17` had moved with #578; redone on the new head.
- **Block 64 was wider than the plan's reading:**
  the page's start and Log out had the same gap.
- **Block 63's test became another test,**
  of a log that follows a change of who is in.
  "Nothing is read for nobody" is no longer tested,
  because no sign-in reaches that state.

## Found, for the completion gate

1. A block built for `maint/0.17` can turn `main` red at its upward merge,
   where `main` has a guard that `maint/0.17` lacks.
   From now on `main`'s tree guards run on the merged tree before the push:
   no decision.
2. The `after` argument of the kit's `hold()` has no user left since Block 64.
   It is kept and documented: no decision.

## Open decisions

For the completion gate; not answered yet.

- **D72,** how #583 reaches `main` once the owner has merged it:
  - **A (recommended),** a pull request into `main`, as #567 was:
    four files conflict, one of them the page's code,
    and CI runs before it lands;
  - **B,** merged and pushed straight, as the clean ones were,
    after the guard and the sign-in tests have run locally.
