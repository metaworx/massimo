# AP FakeGroup v1.2: Set group as the Cube does

## TL;DR

v1.1's two blocks are on `main` and in 0.18 (#593),
and Block 6 passed its check on the test Cube (D48-A).
v1.2 adds Block 7: the consistency check and the master repair hold a room
with no RT or WT at master 000000, as a move, an add and a removal do since
Block 6 (D49-A). One pull request into `maint/0.18`, merged upward into `main`.

- a move out of a room → the room left with no RT or WT gets 000000,
  on the test Cube too (2026-12-10)
- a master such a room kept from a move before Block 6 → the check does not
  look at the room, the repair refuses it → Block 7
- a room whose list still holds an RT or WT that its C line places elsewhere
  → the device's own finding and the place repair, as now
- the Cube's own 0x23 and the refused 0x22s of 2026-11-28 → open;
  only a receiver tells (D48-B not chosen)

### Blocks

1. HardwareDay: `docs/cube-protocol.md`, the findings of 2026-11-26 (done)
2. FakeGroup: the fake Cube takes 0x22 and 0x23 as the Cube did (done)
3. PairRoom: a room setpoint reaches a device `test_pairing.py` put into the room (done)
4. ServerMove: a move's 0x23 names the C line's room, the device woken itself (done)
5. MoveDays: `docs/cube-protocol.md`, the moves of 2026-11-27, 28 and 2026-12-09 (done)
6. RoomMaster: moves, adds and removals set the masters of the rooms they touch (done)
7. EmptyRoom: the check and the master repair hold a room with no RT or WT at 000000

## Discussion

### What is decided

The owner, on the gates of v1.0 (2026-11-25 to 27):

- **D1-B.** The design waited for a check on the test Cube.
  It ran on 2026-11-26 and showed design (c).
- **D3-A.** Block 3 checks in the UI that a room setpoint reaches a placed device.
- **D4-A.** One pull request, a commit per block, each fix proven against
  the code before it.
- **D13-A.** The fake's 0x23 naming another room leaves the byte and sets
  the device's error flag with failed radiogram 0x23, as the Cube did.
- **D14-B.** The server's own move is a block of this plan (Block 4).
- **D15-A.** A second device in a room, to see whether a room command reaches
  a member its address does not name, is a check of its own, later.
- **D16-A.** The plan goes to `main`, not `maint/0.17`.
- **D17-A.** The `z:` series measured the window of `z:1e`.
- **D18-A.** The wakeup and `r:` runs were repeated straight to the test Cube:
  a wakeup seemed to end with its LAN connection; `r:` beside a pending
  radiogram added nothing to its cost; the duty count is the last hour's
  air time.
- **D19-A.** Before Block 1, one series on one standing connection measured
  whether the wakeup's value sets its window; Block 1 recorded every run.
- **D20-A, D21-A.** Block 4's check through the proxy of the owner's service;
  the clock check first.
- **D22-A.** Block 4 on `main` only, no backport to 0.17.
- **D23-A.** The owner's clock warning went to "Massimo Fixer 1" for AP ClockWakeup.

On the hardware tests (2026-11-27, 28 and 2026-12-09):

- **D24-A to D35-A.** The tests of the failed move, by hand, with the stop at
  80 % of the duty cycle (D27-A); "Massimo Fixer 1"'s morning report held (D30-B),
  sent to session "AP ClockWakeup" on 2026-12-09 (D30-C).
- **D36-A to D40-A.** T1 to T4: the 0x22 alone (D36-A),
  into the new room 8 (D37-A), into the WT's room 7 with the links (D38-A),
  out of it again with the 0x21s (D39-A), Block 4's own move in the UI (D40-A).

On the gates of 2026-12-09 and 10:

- **D41-A.** v1.1 was written from these findings.
- **D42-A.** AP Apartments was told what T4 showed of the masters.
- **D43-A.** Roadmap item 18 ("Rooms in the page") moved to v0.19;
  this plan only recorded it, and no plan builds it yet.
- **D44-A.** Blocks 5 and 6 went to `main` for v0.18, beside Blocks 1 to 4;
  after the freeze, fixes go onto `maint/0.18`, merged upward.
- **D45-A.** Block 6's helper serves every write that changes a room's members:
  the move, the placement of a new device and the removals.
- **D30-C.** The report held by D30-B went to "AP ClockWakeup".
- **D47-A.** AP Apartments was told the helper, `cubeio.SettleMasters`,
  as soon as #593 was merged, not at the retirement:
  its rule, its call sites, and the swap of its own `masterOf` for it.
- **D48-A.** Block 6's check on the test Cube (.7), 2026-12-10:
  the owner's service, on a `main` build with #593,
  moved the RT from room 1 into room 8 in the UI.
  Room 1 got 000000 and room 8 the RT; the RT's C line named room 8,
  with no error flag; the service found nothing in any room.
  Before it, room 8 had held no RT or WT since the move of 2026-12-09,
  yet still named the RT as its master.
- **D49-A.** A room with no RT or WT is held to master 000000 by the check
  and the master repair too (Block 7), on `maint/0.18`, merged upward.
- **Apartments.D1-A.** The room-master fix for the plain move is a block of
  this plan (Block 6), with the finding of masters of 000000 in the notes.
- **Apartments.D2-A.** A room left with only a WT gets the WT as master,
  not 000000 as the original software does, so that the consistency check
  and the master repair stay as they are.
  Block 7 changes them only for a room with neither an RT nor a WT.

### Decided in the writing

- **Block 4's order stays:** T4 showed the explicit 0x23 before the 0x22
  working from a clean state, and T1 to T3 the 0x22 alone.
- **The fake Cube stays:** a device's own memory of its room, apart from its
  C line, is not modelled. It was seen once, re-pairing cleared it,
  and nothing of the server's could avoid it.
- **One helper, metadata only:** Block 6's rule works on the room list about
  to be written, its members by the list, so that AP Apartments' replacement
  (its T5) uses the same helper.
- **Empty by both sides:** Block 7 takes a room as without an RT or WT
  where its C lines place none in it and the room list names none in it either,
  hidden devices counted.
  A room whose list still holds an RT or WT that its C line places elsewhere,
  or in no room, has the device's own finding and the place repair;
  clearing its master there would undo the state the place repair restores.
- **The existing reasons:** such a room's master is found by the reasons the
  finding has (`no_device`, `other_room`, `not_thermostat`); no new one.
- **No hardware check for Block 7:** it reads and writes the room list alone,
  which the Cube served back as written in Block 6's check;
  the fake Cube's tests show it.
- **The branch** is `claude/fake-group-v1.2`, from `maint/0.18`.

### Left open

- The Cube's own 0x23 before a 0x22 to another room (2026-11-28 13:33),
  "most likely" in the notes, and whether the RT refused the three 0x22s of
  2026-11-28 or the Cube failed them: only a receiver tells,
  and the state that caused them is gone since the re-pairing.
- After Block 6's check one of the test Cube's 50 slots stayed taken,
  49 free from 13:36 to 13:53 at least, the move's commands acknowledged
  at 13:30 and the owner's room setpoint at 13:31; what held it is not known.
- The fake Cube does not model `r:` clearing a device's error flag:
  a flag a refused 0x23 set stays until `SetState`.
  Nothing of the server's own sends such a 0x23 since Block 4.

## Analysis

### For Block 7: a room with no RT or WT

- `findMismatches` (`internal/server/congruence.go`) gathers each room's
  members by the C lines, thermostats with their configuration, and passes
  over a room with none (`len(members[r.ID]) == 0`):
  `masterMismatch` never runs for it.
  `docs/api-v1.md` says so: "a room without a thermostat is not looked at".
- `buildMaster` (`internal/server/repair_api.go`): where `cubeio.MasterValid`
  is false and `cubeio.MasterCandidate` finds no thermostat by the C lines,
  it refuses with `repair_master_none`.
- So a master such a room keeps is neither reported nor repaired;
  only `cubeio.SettleMasters` changes it, at the room's next move, add or
  removal. Room 8 kept the RT that way from 2026-12-09 to 2026-12-10.
- The owner's rule of 2026-12-08: 000000 where no RT or WT is left.
- `masterMismatch`'s reasons fit such a room as they are:
  a device of another room (`other_room`, room 8's case),
  no device of the Cube (`no_device`),
  a window sensor or eco button (`not_thermostat`).
  000000 is no finding there; `none` stays a finding of a room with members.
- `TestMismatchRoomMaster` (`internal/server/congruence_test.go`) asserts
  that its room 7, "Empty", with a master that is no device, is not warned of;
  that turns into a `no_device` finding.
  The error test's case "room 2's thermostat in no room"
  (`internal/server/errcodes_rooms_test.go`) keeps `repair_master_none`:
  the list still holds the RT in room 2.
- A move's structure change leaves both its rooms out of the check until the
  C lines follow (`settleMismatches`), so the room a move empties raises
  nothing in between; Block 6 writes it 000000.
- After the update, a room an earlier version left so shows a master finding,
  a warning; the repair clears it, the room list alone, no radio.
- The UI keeps the repair's button, "Name the room's master",
  and the finding's texts (`mismatch.master.*`);
  the repair's help (`repair.masterHelp`) names the empty room,
  in the six languages.

## Implementation Plan

Blocks 1 to 4 were merged into `main` on 2026-11-27 as one pull request,
Blocks 5 and 6 on 2026-12-09 as #593; all six shipped in v0.18.0-alpha.1.
v1.0 and v1.1 have their steps.

### Block 1: HardwareDay

Done: `docs(protocol): The test Cube's set group, remove group and wakeups`.

### Block 2: FakeGroup

Done: `feat(fakecube): The fake Cube takes set group and remove group as the Cube does`.

### Block 3: PairRoom

Done: `test(ui-test): A device put into a room takes the room's setpoint`.

### Block 4: ServerMove

Done: `fix(cubeio): A move names the room the device is in and wakes the device itself`;
its check on the test Cube on 2026-12-09 (D40-A, T4).

### Block 5: MoveDays

Done: `docs(protocol): Moves on the test Cube, a device's own room, masters of 000000`.

### Block 6: RoomMaster

Done: `fix(cubeio): Moves, adds and removals set the masters of the rooms they touch`;
its check on the test Cube on 2026-12-10 (D48-A).

Block 7 is a commit on `claude/fake-group-v1.2`, from `maint/0.18`;
one pull request into `maint/0.18`, then merged upward into `main`
(AP MaintBranch, D1-A).
Every run takes `MASSIMO_ENV_FILE=/dev/null`.
No tests run locally (the owner, 2026-11-28): `make ui`, `gofmt`, `go vet`
for three platforms and the guidelines checks do; CI runs the tests.
Nothing is sent to a real Cube.

### Block 7: EmptyRoom

- **Goal:** a room with no RT or WT, by its C lines and by the room list,
  is held to master 000000 by the check and the master repair.
- **Changes:**
  1. `internal/server/congruence.go`: `findMismatches` looks at a room with no
     members where the room list names no RT or WT in it either,
     hidden devices counted: a master other than 000000 is a `master` finding
     by `masterMismatch`'s reasons; 000000 is none.
  2. `internal/server/repair_api.go`: `buildMaster`, where
     `cubeio.MasterCandidate` finds none and the list names no RT or WT in the
     room, sets 000000 (`new_master` "000000"), the room list alone;
     where the master is 000000 already, or the list still names an RT or WT
     in the room, `repair_master_none` as now.
  3. The check and the repair take one definition of such a room,
     a helper beside `MasterCandidate` in `internal/cubeio` or in
     `internal/server`, as the code names it best.
  4. `internal/server/ui/i18n/*.json`: `repair.masterHelp`, in the six
     languages, names the empty room's 000000.
- **Tests:** `internal/server`, against the fake Cube:
  `TestMismatchRoomMaster`, its room 7 now a `no_device` finding,
  with a room of no RT or WT at 000000 that is none,
  and a room whose list holds an RT its C line places in no room,
  whose master is not looked at;
  `TestRepairMaster` or a test beside it: an empty room's stale master,
  the preview's `new_master` 000000, no radiogram, the run, then
  `repair_master_none`. The recorded greeting has no such room
  (each of its six rooms holds an RT or WT);
  a test that adds one and expects no finding gives it 000000.
  Their failure before the block is not run locally.
- **Documents:** `docs/api-v1.md` (the `master` finding's row, the master
  repair's row, `repair_master_none`'s row) and `docs/api-v1-openapi.yaml`
  where it describes the master repair.
- **CHANGELOG:** a fragment under `CHANGELOG.d/Fixed/`, on `maint/0.18`.
- **Commit:** `fix(server): An empty room's master is checked and repaired to 000000`
- **Verification:** `make ui`; `gofmt -l .`; `go vet` for linux, windows and
  darwin; `GUIDELINES/shared/tools/check`; CI's run of the pull request;
  after the merge, the upward merge into `main` with its own checks.

### At the retirement

`docs/roadmap.md`, item 12: the entry on the fake Cube's 0x22 and 0x23 is pruned.
The retirement goes onto `maint/0.18`, where the blocks shipped.

## Proposed commit message

The plan, with both run NOTEs folded in:

```
chore(aps): +FakeGroup v1.2, -NOTE FakeGroup v1.0 how_the_run_went, -NOTE FakeGroup v1.1 how_the_run_went

AP FakeGroup v1.2 adds Block 7 (D49-A): the consistency check and the master repair hold a room with no RT or WT at master 000000, as moves, adds and removals do since Block 6, whose check on the test Cube passed (D48-A). The NOTEs of v1.0's and v1.1's runs are folded in.

Key changes:
- GUIDELINES/wip/: v1.2 of the plan; the two run NOTEs removed.

File-revision-v1: GUIDELINES/wip/2026-11-26_21-21_AP_FakeGroup_set_group_as_the_cube_does.md::v1.2::2026-12-10::All::Block 7 for rooms with no RT or WT
Assisted-by: claude-code:claude-opus-5-5
```

Block 7:

```
fix(server): An empty room's master is checked and repaired to 000000

For AP FakeGroup v1.2, Block 7 (D49-A): the consistency check passed over a room with no radiator or wall thermostat, and the master repair refused one, so a master such a room kept from an earlier move was neither reported nor cleared. By the owner's rule of 2026-12-08 such a room has master 000000; a room is empty where neither its C lines nor the room list place a radiator or wall thermostat in it.

Key changes:
- internal/server: the check finds such a room's master other than 000000; the master repair sets 000000 there.
- internal/server/ui/i18n: the repair's help, in the six languages.
- docs/api-v1.md, the OpenAPI file: the finding and the repair.
- CHANGELOG.d/Fixed: the bullet.

Assisted-by: claude-code:claude-opus-5-5
```

## Change History

- v1.0 (2026-11-26): first revision, from the owner's `PLAN+ FakeGroup`
  after the TL;DR gates and the hardware check: D1-B, D3-A, D4-A,
  D13-A, D14-B, D15-A, D16-A, D17-A.
- v1.1 (2026-12-09): from the owner's `PLAN+ D41-A` after the hardware tests
  of 2026-11-27, 28 and 2026-12-09 (D20-A to D40-A); Blocks 1 to 4 done;
  Block 5 (the notes of the moves) and Block 6 (the masters, Apartments.D1-A)
  added; D41-A to D45-A, D30-C; folds in "NOTE FakeGroup v1.0: decisions d18 and d19".
- v1.2 (2026-12-10): from the owner's `PLAN+ D49-A` after Block 6's check on
  the test Cube (D48-A); Blocks 5 and 6 done; Block 7 (empty rooms at 000000)
  added; D47-A to D49-A; folds in "NOTE FakeGroup v1.0: how the run went"
  and "NOTE FakeGroup v1.1: how the run went".
