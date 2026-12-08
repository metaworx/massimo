# NOTE BatteryReplay v1.0: how the run went

The owner's `PLAN++ BatteryReplay` of 2026-12-08 ran Blocks 1 to 3
on the branch `claude/battery-replay`, from `maint/0.17`.
This NOTE records where the run went otherwise than the plan's words.

## The builder

- A sub-agent on Opus 5.5 built it; the coordinating session reviewed it.
- Block 1: `docs(protocol): A battery flag flickers hourly and longer before it stays`.
- Block 2: `fix(battery): A restart keeps a low battery level as it was`.
- Block 3: `feat(battery): Time the server did not see does not count`.

## Departures from the plan

- **A start pauses before its greeting** (Block 3, `startGreetings`):
  its hello and state rows come before its connected row,
  and replayed with the old clocks they would count the downtime.
  So it pauses at the row before the first hello within a minute before
  the connected row, else before that minute's first row.
- **Restore's unseen mark** (Block 2): a device `Restore` makes has no clocks,
  which would apply the rules at its next report (a low one ok at once);
  the rules leave it alone until its first report starts them.
- **A short loss resumes at the pause's time** (Block 3):
  a `loss` row with `down_for_s` of 60 or less counts as seen whatever the
  rows' times; they agree with it, so `GapMin` alone gives the same.
- **No pause without rows** (Block 3): the rebuild ends paused only where it
  replayed a row; without one there is no device.

## The tests

- The rebuild tests write rows with `storedEvent` under an extra Cube row,
  `KEQ0000300`, that no runtime serves, so no row of the running server's
  own start comes between; a new runtime over it is rebuilt and driven.
- `TestBatteryLiveLoss` leans on the real minute ticker finding nothing
  to change beside its fake clock: the first place to look if CI shows a flake.

## Verification

- `make ui`, `gofmt -l .`, `go vet` for linux, windows and darwin,
  and `GUIDELINES/shared/tools/check` only; every test is left to CI.
