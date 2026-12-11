# NOTE FakeGroup v1.2: how the run went

How Block 7 of v1.2 was built, pushed, and merged up.
v1.2 was committed on `maint/0.18` on 2026-12-10 ("chore(aps): +FakeGroup v1.2,
-NOTE FakeGroup v1.0 how_the_run_went, -NOTE FakeGroup v1.1 how_the_run_went").
Block 7 went into `maint/0.18` as #632 on 2026-12-10,
and into `main` with the upward merge on 2026-12-10.

## The owner's signals

- "EXEC+ but only push the plan's commit once the whole work is committed
  and pushed in one go" (2026-12-10).
- D50-A, D51-A, D52-B (with the owner's question on it), D53-A.
- "EXEC" and "EXEC cleanup" (2026-12-11).

## Block 7: EmptyRoom

- Built: the check and the master repair of a room with no RT or WT,
  through `cubeio.RoomEmpty`.
- The review found a gap.
  A room holding only a window sensor or an eco button could now show
  the master warning while its ⋯ menu stayed hidden,
  so Repair… was unreachable in the page.
- **D50-A**, decided in the run: a third commit,
  "fix(ui): A room with only a window sensor shows its menu for a master warning",
  with a UI test (`test_repair.py`, 40 passed).

## The push

- `maint/0.18` had moved before the push.
  The three commits (the v1.2 revision, Block 7, the menu fix)
  were rebased onto it, cleanly.
- The checks ran again; `test_repair.py` passed again.
- All three went up in one push, as the owner asked.

## PR #632

- Into `maint/0.18`; the required checks passed.
- The owner merged it with GitHub's merge button on 2026-12-10.
- The button hard-wrapped the merge message's paragraphs,
  so that merge commit fails commit-msg's rule 3.2.
  It was left as it is: a rewrite needs a force push of the shared `maint/0.18`.
- CI was not affected:
  a PR's checks read only its own commits,
  and a push to `main` reads none.

## The upward merge

- The first attempt conflicted in twelve files.
  Ten were MobileApp D162's (#629, on `maint/0.18` before #632)
  against `main`'s D163 to D165.
  Two were Block 7's against AP ClockWakeup's Wake up on `main`:
  RoomMenu's comment in `Tile.tsx`, and the ⋯ line of `docs/ui.md`.
- **D51-A.** The session "MobileApp, Block 8" merged `maint/0.18` up
  as far as #629 first (through PR #636).
  Then "merge: maint/0.18 into main, with FakeGroup Block 7 (#632)" was pushed.
- **D52-B.** Wake up and Repair… both show in a room without an RT or WT
  while its master is warned of.
  `test_repair.py` asserts Wake up there.
- On the merged tree the whole `internal/server` and `internal/cubeio`
  packages passed; none of `main`'s own tests needed a change.
  `test_repair.py` passed (40), and `main`'s CI passed.

## The owner's question on D52-B

The owner asked whether Wake up without a master needs a per-device path.
No, from what is known:

- A room's Wake up sends `z:1e,G,<room>`: the room's id, no master in the line.
- On the test Cube (2026-11-26 and 27, one RT),
  a room's wakeup reached the devices whose C line names the room.
- A device's own Wake up (`z:1e,D,<rf>`) is in every device's box.
- Not confirmed on hardware:
  whether a window sensor or an eco button hears a wakeup at all,
  and a room's wakeup in a room whose master is 000000 with a device in it.

## D53-A: the plan's open points

1. The Cube's own 0x23 and the three 0x22s of 2026-11-28: dropped.
   Only a receiver could tell, and the state is gone since the re-pairing.
2. The memory slot held after Block 6's check: dropped.
   The test Cube's greeting, read again through the service's proxy
   on 2026-12-11 at 20:18 (LAN only, nothing sent over the radio),
   showed 50 free slots and duty cycle 0.
3. The fake Cube not modelling `r:` clearing the error flag: dropped.
   Nothing the server sends causes such a 0x23 since Block 4.
4. The wakeup points above: carried to `docs/roadmap.md` item 12.

## What follows

The retirement, in the same pull request.
