# NOTE ChangeRaces v1.3: the answers on block 6

The owner's answers, 2026-12-05, on what Block 6's NOTE "how block 6 went"
left open and on the block itself (D14 to D17).

## The answers

At the completion gate of Block 6, first without a signal, so an `EVAL`:
"What is only required on 0.17 we do not need to fix.
only what remains open on main."
Then "EXEC+ as recommended".

- **D14, by that rule.** Dropped, read on `main` that day as handled there:
  the `503` refusals before anything is sent, a repair's answer, the refresh,
  a room configuration's "not sent" results, the copy of a room's settings,
  and a metadata write superseded or timed out.
  Open on `main` too are D15's and D16's.
- **D15-A.** `docs/api-v1.md`, Pairing, names the `502`: one sentence, on #541.
  The OpenAPI file lists it already.
  Rejected: B, dropped.
- **D16-A.** A restore plan's note that the Cube's time servers were not read is
  English only, as the plan's other notes are:
  carried to ANALYSIS LeftOpen, its fourth revision.
  Rejected: B, fixed in a block; C, dropped.
- **D17-A.** Block 6 stays on #541, though the rule would not have asked for it:
  it is built and passed CI.
  The merge into `main` takes `main`'s `errcodes_passed.go` and
  `errcodes_passed_test.go`.
  Rejected: B, reverted before the merge.

`EXEC+` also retires the plan as the last commit on #541 once its CI is green
again; where #541 is merged first, on `maint/0.17` and upward.
