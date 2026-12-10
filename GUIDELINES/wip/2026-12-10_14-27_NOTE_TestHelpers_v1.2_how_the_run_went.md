# NOTE TestHelpers v1.2: how the run went

Blocks 1 to 7 of v1.2 were done on 2026-12-10.
This NOTE holds where the run went differently from the plan,
the decisions, and what stays open.

## Decisions

- **D1-C, D2-A, D3-A, D4-A** (v1.1) were carried out as taken.
- **D5-A** (v1.2): a pull request into `maint/0.18` for each of
  Blocks 4 to 7 (#620, #619, #622, #623), four where v1.1 said three.
  Into `main`, Blocks 3 and 2 went up by pushed upward merges;
  Blocks 4 and 7 went as #621, and Blocks 5 and 6 as #624.
- **D6.** How #624 lands while the armv6 job fails:
  A wait for the fix, or B merge over it.
  It became moot:
  session "SteadyTests" merged its armv6 fix (#625),
  and #624 carried it to `main` with #626.

## Where it went differently from the plan

- The upward merges after Blocks 4 to 7 are pull requests into `main`
  that carry `main`'s own fixes (#621, #624).
  A plain merge would have broken `main`'s own tests,
  which call the helpers that Blocks 4 to 6 renamed or moved.
- The kit has helpers beyond the plan's list:
  `request_taken`, `cube_problem_icons`, `bridge_calls`, `cubes_restored`,
  `testkit.DecodeBase64URL` and `DecodeInto`.
  `ROOMS_ANY` and `AUTO_TILE` are public on `main`,
  and a pull request into `maint/0.18` makes them so there too.
- Block 1's commit in the shared guidelines (v4.63.0)
  carries that repository's own `Co-Authored-By` trailer.
  This repository's commits have none.
- A builder's push to GitLab was refused by the permission check.
  The session pushed at the owner's "Yes, push it".
- Each block had an Opus review before its pull request.
  Blocks 5 and 6 had two rounds,
  and the second caught a call that would have failed before the merge.
- #624's first CI run caught calls in `main`'s own tests of a helper that had moved,
  which a name scan had missed.
  The scan is fixed.

## What stays

- `tools/helpers/allowed.txt` keeps two Go pairs, each with its reason:
  two packages' own `Event` types that the kit cannot name without importing them,
  and the store's own test, which cannot import `storekit`.
- `tools/ui-test/idioms/copies.txt` keeps one pair,
  `toast_gone` and `log_shown`, with its reason: only alike.
- `cross_imports.txt` is empty on both branches.
- The inline page starters that `own_page` cannot replace stay in their tests,
  each with a comment that says what `own_page` lacks.

## Open points before a retirement

- Session "CommonPasswords" has #616 open into `main`.
  It must take the moved helpers.
  The session was told, with the exact changes.
- Session "AP Apartments" has `feat/apartments`.
  It must take them too, and was told.
- A worktree on `feat/integration-heating-units` has uncommitted test edits.
  Its session is not known, so it was not told.
- The plan's retirement itself.
