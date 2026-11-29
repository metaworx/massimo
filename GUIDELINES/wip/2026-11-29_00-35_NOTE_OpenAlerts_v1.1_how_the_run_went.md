# NOTE OpenAlerts v1.1: how the run went

The run from the owner's answer at v1.0's completion gate, 2026-11-28:
"merge main into the branch, note the update on error messages on API refusals,
maybe need to reflow the local documents before the merge
if the documents have merge conflicts", then `PLAN++ as recommended`.
No gate had stated a push for it:
main's merges, v1.1 and Block 4 are committed on the local branch
`claude/open-alerts`, nothing pushed.

## The run

- Main was merged into the branch twice:
  once with fifteen files in conflict, resolved by a builder and committed here,
  then once more without a conflict, since main had moved on meanwhile.
- v1.1 was written and committed on the branch after the merges.
- Block 4 was built by a builder and committed here,
  after the whole Go suite and the whole UI suite in 1100-en passed on its tree
  (960 passed), and its files in the four cases (212 passed).

## Where it went differently from the plan

- **The reflow before the merge was tried and dropped.**
  Reflowing the branch's documents with `reflow.sh --fix --unwrap`
  raised their conflicts from 13 hunks to 67:
  main had broken only the lines its check reported, from older text,
  so a whole reflow of the branch's text broke other lines than main's.
  The merge kept main's lines, and only the branch's own lines were broken again.
- **Main's error codes.**
  The settle's codes moved to `errcodes_cubes.go`, beside the log's,
  and their rows into main's table under the log's;
  a malformed id's 400 stays without a code, as main's rule for a bad `after` has it.
  The page's settle failure already showed the translated refusal; it is unchanged.
- **`wall_reset`.**
  Main settles it by its room's agreement (`wallAgreed`),
  so it left the kinds a person settles;
  `TestSettledSettles` takes `structure` as its person-only kind instead.
- **The UI tests' kit** gained `alerts_after`:
  the fixture page's reads of the alerts leave out those an earlier test left,
  up to the floor `clear_preferences` returns.
  Main's soak fix had marked them seen before each page,
  which kept ☰'s mark off; under D2-B a seen alert keeps it,
  and a header test failed by 4 px without the filter.
  Documented in `docs/ui-testing.md` §1 (v1.48.0), `docs/testing.md`
  and `tools/ui-test/README.md`.
- **Block 4** also rewrote the `unconfirmed` kind's description in `docs/api-v1.md`
  and the OpenAPI file's `settle` field; `api.d.ts` followed.

## Open for the owner

- **A `wall_reset` that never settles.**
  One whose room was put right within ten minutes, or that has no room,
  has no counterpart since main's rule, and no Settle (not in D15-A's scope).
- **`alerts_after`** is the merge's own fix of the UI tests' kit;
  another approach can replace it.
