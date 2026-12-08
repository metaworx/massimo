# NOTE SteadyTests v1.16: the way to main (D72-A)

The run of 2026-12-08, after v1.16's completion gate,
from the owner's "#583 merged. EXEC D72-A",
and then "Merged it".
This is the one NOTE for that decision, written after the run.

## Where it stands

As of 2026-12-08, 20:32.

| Work | Where | State |
|------|-------|-------|
| Block 64's upward merge | #585, into `main` | merged by the owner at 20:25 |

Block 64 is on both branches,
and nothing on `maint/0.17` is missing from `main`.
Nothing is retired.

## What was done

- **D72-A:** a pull request into `main`,
  `merge: maint/0.17 into main, with SteadyTests Block 64 (#583)`.
  Four files conflicted, one of them the page's `app.js`.
- Beyond the conflicts,
  `main`'s `api()` now passes `again` on to the retry
  after the password's proof.
- `docs/ui-testing.md` is v1.58.0.
- This NOTE waited for the merge:
  on `maint/0.17` before it,
  it could only have reached `main`
  by taking Block 64 around the pull request.
- Four of the five builders' worktrees
  and five of the seven local `claude/steady-*` branches
  were found gone, not removed by this session.
  Block 64's builder worktree and its two branches are left.

## What proved it

- CI run 48137305205 on #585 was green,
  and `main`'s run 48141798897 on its merge passed.
- The builder's: the idiom guard, `make ui`, `make ui-check`,
  eleven sign-in test files in all four cases (688 passed)
  and the tests of the who choice (8 passed).
- The session reviewed how `app.js` and the two test files were resolved.

## Found

1. `main`'s CI run 48136428666, before #585, failed in "UI test (1100-de)"
   on `test_limits.py::test_a_shorter_log_asks_first`
   with "Route is already handled";
   the test passed on its retry.
   From the log and the code, not reproduced:
   the kit's `hold()` lets a request of another method through
   with a plain `page.route` handler,
   which can run after the test's cleanup has removed the route;
   the kit's `safe_route` allows for that.
   **Proposed: fix,** in `hold()`.
   Open: it is put to the owner with the plan's open points.
