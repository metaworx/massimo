# NOTE CopiedDays v1.0: how block 1 went

How Block 1, Copy result, went under `EXEC++` (D1-A, D2-A, D3-A),
what differs from the plan, and what verified it.

## What it made

As the plan's Block 1 has it, steps 1 to 5:

- `copiedText` (`internal/server/ui/src/shared/put.tsx`)
  takes the programme's text from a new helper, `programmeText`:
  `put.copiedNone` for 0, `put.copiedAll` for 7,
  `tn("put.copiedDays", days)` between.
- The six i18n files: `put.copied` removed,
  `put.copiedNone`, `put.copiedDays.one`, `.other` and `put.copiedAll` in its place,
  PL with `.few` and `.many` too;
  the English as the plan words it (D2-A).
- `test_pair_put_into_a_room_and_remove` expects the text by the same three cases.
- `docs/ui.md` and `docs/api-v1.md` say what `days` counts;
  a `Fixed` fragment, `CHANGELOG.d/Fixed/claude-copied-days.md`.

## What differs from the plan

- **The OpenAPI file held back.**
  `docs/api-v1-openapi.yaml` describes `days` as "The days of the week programme
  sent (0x10)"; the run wrote it as `docs/api-v1.md` now says it,
  then took it out of the commit,
  since the plan does not name the file and `EXEC++` stops on a path it does not
  name.
  It is the completion gate's decision.
- **The upward merge built twice.**
  `main` moved between the merge's build and its push
  (`chore(aps): ServerLimits v1.1`);
  the merge was built again on the new `main` and pushed,
  `merge: maint/0.17 into main, with AP CopiedDays v1.0`.

## What verified it

- `make ui` and `make ui-check` exit 0.
- `make ui-test` for `test_pair_put_into_a_room_and_remove` alone:
  4 passed, on ports of its own.
  The run keeps no log on a pass,
  so which of the three cases the fake Cube reaches is not known from it.
- `GUIDELINES/shared/tools/check` over the commit: 12 checks, all well;
  `commit-msg.sh` and `changelog.sh check --staged` clean.
- The Go suite, `TestUI`'s key checks among it, is left to CI.
