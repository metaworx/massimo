# AP FakeGroup v1.1: Set group as the Cube does

## TL;DR

v1.0's four blocks are on `main`. v1.1 adds two blocks.
Block 5 puts into the protocol notes what the test Cube showed of moves on
2026-11-27, 28 and 2026-12-09. Block 6 makes a move set the masters of the
rooms it touches, by the owner's rule of 2026-12-08, which AP Apartments
handed over (Apartments.D1-A). One pull request into `main`, for v0.18 (D44-A).

- a move on firmware 1.1.3 → works out of and into a room with a WT,
  and into a new room, with or without the explicit 0x23 (T1 to T4)
- a failed move → a device that holds a room in its own memory other than
  the one its C line names; re-pairing clears it
- a move's room list → keeps every master: a room entered can have none,
  a room left keeps the device that left → one cubeio helper sets them
- master 000000 → written by the original software, taken by the Cube,
  rooms and setpoints working
- roadmap item 18 (rooms in the page) → v0.19 (D43-A); not this plan's

### Blocks

1. HardwareDay: `docs/cube-protocol.md`, the findings of 2026-11-26 (done)
2. FakeGroup: the fake Cube takes 0x22 and 0x23 as the Cube did (done)
3. PairRoom: a room setpoint reaches a device `test_pairing.py` put into the room (done)
4. ServerMove: a move's 0x23 names the C line's room, the device woken itself (done)
5. MoveDays: `docs/cube-protocol.md`, the moves of 2026-11-27, 28 and 2026-12-09
6. RoomMaster: a move sets the masters of the rooms it leaves and enters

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
- **D36-A to D40-A.** T1 to T4 (Analysis): the 0x22 alone (D36-A),
  into the new room 8 (D37-A), into the WT's room 7 with the links (D38-A),
  out of it again with the 0x21s (D39-A), Block 4's own move in the UI (D40-A).

On the gates of 2026-12-09:

- **D41-A.** v1.1 is written now, from these findings.
- **D42-A.** AP Apartments was told what T4 showed of the masters.
- **D43-A.** Roadmap item 18 ("Rooms in the page") moves to v0.19;
  this plan only recorded it, and no plan builds it yet.
- **D44-A.** Blocks 5 and 6 go to `main` for v0.18, beside Blocks 1 to 4;
  after the freeze, onto `maint/0.18` as a fix, merged upward.
- **D45-A.** Block 6's helper serves every write that changes a room's members:
  the move, the placement of a new device and the removals.
- **D30-C.** The report held by D30-B went to "AP ClockWakeup".
- **Apartments.D1-A.** The room-master fix for the plain move is a block of
  this plan (Block 6), with the finding of masters of 000000 in the notes.
- **Apartments.D2-A.** A room left with only a WT gets the WT as master,
  not 000000 as the original software does, so that the consistency check
  and the master repair stay as they are.

### Decided in the writing

- **Block 4's order stays:** T4 showed the explicit 0x23 before the 0x22
  working from a clean state, and T1 to T3 the 0x22 alone.
  Nothing in the code changes for the radio side of a move.
- **The fake Cube stays:** a device's own memory of its room, apart from its
  C line, is not modelled. It was seen once, re-pairing cleared it,
  and nothing of the server's could avoid it.
- **One helper, metadata only:** Block 6's rule works on the room list about
  to be written, its members by the list, as AP Apartments asked, so that its
  replacement (its T5) uses the same helper after merging `main`.
- **The branch** is `claude/fake-group-v1.1`, from `main`.

## Analysis

### For Block 5: what the hardware showed

The test Cube, firmware 1.1.3: at .211 from 2026-11-26 to 11-30, at .7 since.
On 2026-11-27 and 28 it held the RT and, from 11-27 18:06, a WT the owner's
service paired into the RT's room 7, linked with it.

**The C line and the device.**

- The C line is the Cube's own record of a device's room: it writes the room
  byte when the device confirms a 0x22 or 0x23, and does not read it back.
- It can differ from the device: the RT held room 1 while its C line named
  room 7, at the latest from 11-27 19:41 to 11-28 14:24. How it came to hold
  room 1 is not known; the only event was the WT's placement at 18:06.
- Such a device refuses the 0x23 of the C line's room (four times,
  flag set, byte 4 0x23), and takes the 0x23 of the room it holds (11-28 14:24).
- Before a 0x22 naming another room than its C line's, the Cube sent the
  0x23 of the C line's room itself (11-28 13:33: only a wakeup and the 0x22
  went out, and byte 4 became 0x23). Refused, the 0x22 did not reach the
  device, whoever sent it: the server's at 11-27 19:41, the original
  software's at 11-28 10:45.
- After its 0x23 was taken at 14:24, the RT refused three 0x22s, each within
  seconds (14:24, 16:53, 17:10); the cause is not known.
  The owner's re-pairing at 17:46 cleared it.

**The links.**
0x21 removes a link partner and is sent to both sides: to the device without
the room flag, to the partner with the room flag and the room's group.
After both, RT and WT no longer set each other (11-28, and T3);
after the two 0x20s of the same form they do (T2).

**The original software's move** from room 7 (RT and WT) into the empty
room 1, logged 11-28 10:44, all queued at once, 12 duty points:
room 7's wakeup; the 0x23 of room 7; the 0x21 to the RT, then the 0x21 to the
WT; `m:` without the RT; room 1's wakeup; the 0x22 of room 1; `c:`;
room 1's temperatures (0x11), its week programme (7 × 0x10), the 0x11 again,
each after room 1's wakeup; `m:` with the RT.

**Masters of 000000.**
Its room list names a room's RT as master: room 1 got the RT, and room 7,
left with only the WT, got 000000. The Cube took it with `A:` and served it
back byte for byte; the rooms showed and their setpoints worked.
Massimo's consistency check flagged room 7 as master (no_device).

**The moves of 2026-12-09**, through the proxy of the owner's service
(v0.17.0-alpha.1-671); the C line read from the service's re-reads:

| Test | From → to | Lines | Result |
|---|---|---|---|
| T1 | room 1 → new room 8 | `z:1e,D,<RT>`, the 0x22 of room 8; `m:` with room 8 | C line 8 in 16 s, no flag |
| T2 | room 8 → room 7 (the WT) | `z:1e,D,<RT>`, the 0x22 of room 7; `m:`; `z:1e,G,07`, the 0x20 to the WT (room flag), the 0x20 to the RT | C line 7 in 15 s; RT and WT set each other |
| T3 | room 7 → room 8 | `z:1e,G,07`, the 0x21 to the RT, the 0x21 to the WT (room flag); `z:1e,D,<RT>`, the 0x22 of room 8; `m:` | C line 8 in 15 s; they no longer do |
| T4 | room 8 → room 1, the owner in the UI | Block 4: `z:1e,G,08`, the 0x23 of room 8; `z:1e,G,01`, `z:1e,D,<RT>`, the 0x22 of room 1; `m:`; the copied mode | C line 1, no flag; the read-back done in 12 minutes |

So from a clean state both orders work; what breaks a move is a device that
holds a room other than its C line names.

**Costs and byte 4.**
One duty point is about 0.36 s of air time; a wakeup cost 0 to 3 points,
a plain radiogram 0. A radiogram pending for a flagged device cost 15 points
before the queue drained, 40 to 50 minutes later; `r:` clears the flag, but a
pending radiogram sets it again. Byte 4 of the L entry, the failed
radiogram's type, showed 0x23, 0x21, 0xF1 (a wakeup not answered),
0x03 (a time push the WT without its battery did not take)
and 0x09 on every device after the Cube's restart of 11-27 18:16.
Between T2 and T3 the duty rose from 13 to 39 % with nothing sent by the
proxy's client or the service: the Cube's own radiograms, not identified.

### For Block 6: the masters

- `moveDevice` (`internal/server/config_api.go`) copies the metadata, sets the
  device's room and writes it; `cp.Rooms` stays `md.Rooms`, so no move changes
  a master. T4 showed both sides: room 1, at 000000, got none
  (the service flagged master (none), the owner repaired it),
  and room 8 still names the RT that left. The check skips a room with no RT
  or WT (`congruence.go`), so room 8 raises nothing.
- The rule (the owner, 2026-12-08; Apartments.D2-A), for each room a write
  that moves devices touches:
  - a master that is still an RT or WT in the room stays
    (the room's order, RoomMajority.D9);
  - otherwise the room's WT, else its first RT in the list's order,
    never a window sensor or eco button (D167);
  - with no RT or WT left, 000000;
  - so an RT or WT moved into a room at 000000, or whose master is no RT or
    WT, becomes its master.
- `MasterCandidate` and `MasterValid` (`internal/cubeio/repair.go`) judge by
  the snapshot's C lines for the repairs; the helper works on the room list
  about to be written, its members by the list, so that every writer can call
  it before the write.
- The other writers that change a room's members: `Writer.AddDevice`
  (a new device placed; on 2026-11-28 17:46 the re-paired RT left room 1 at
  000000), `Writer.RemoveDevice` and the metadata-only removal in
  `removeDevice` (a removed master stays named), the restore and the repairs.
  Block 6 takes the move, the placement and the removals (D45-A);
  the restore and the repairs keep their own master handling.
- A master is never a radio address: `Addressee` picks by the room's order.

## Implementation Plan

Blocks 1 to 4 are on `main`, merged on 2026-11-27 as one pull request;
how they went, Block 4's check on the test Cube included,
is the NOTE of v1.0, "how the run went".
v1.0 has their steps.

### Block 1: HardwareDay

Done: `docs(protocol): The test Cube's set group, remove group and wakeups`.

### Block 2: FakeGroup

Done: `feat(fakecube): The fake Cube takes set group and remove group as the Cube does`.

### Block 3: PairRoom

Done: `test(ui-test): A device put into a room takes the room's setpoint`.

### Block 4: ServerMove

Done: `fix(cubeio): A move names the room the device is in and wakes the device itself`;
its check on the test Cube on 2026-12-09 (D40-A, T4).

Blocks 5 and 6 are commits on `claude/fake-group-v1.1`, one pull request
into `main` (D44-A).
Every run takes `MASSIMO_ENV_FILE=/dev/null`.
No tests run locally (the owner, 2026-11-28): `make ui`, `gofmt`, `go vet`
for three platforms and the guidelines checks do; CI runs the tests.
Nothing is sent to a real Cube.

### Block 5: MoveDays

- **Goal:** the notes say what the test Cube showed of moves.
- **Changes:** `docs/cube-protocol.md`:
  1. "Lessons from the hardware days": an entry of 2026-11-27 and 28, and one
     of 2026-12-09, as the Analysis has them, dated, with the firmware and the
     Cube's address of the day.
  2. Set and remove group: the C line against the device's own room,
     the Cube's own 0x23 before a 0x22 to another room.
  3. The links: 0x21 on both sides, as 0x20.
  4. The room list (M): masters of 000000, and the original software's master.
  5. Massimo's move sequence: both orders confirmed; the original software's
     move of 11-28 beside the one of 2026-11-16.
  6. The costs, and byte 4's values.
  Radio addresses as placeholders (`0a0101`), lines by their parts.
- **Tests:** none: documents alone.
- **CHANGELOG:** none: `docs/` is not shipped.
- **Commit:** `docs(protocol): Moves on the test Cube, a device's own room, masters of 000000`
- **Verification:** `reflow.sh --check docs/cube-protocol.md`;
  `go vet ./tools/identifiers` (its test is CI's); `GUIDELINES/shared/tools/check`.

### Block 6: RoomMaster

- **Goal:** a move leaves each room it touches with a master by the owner's rule.
- **Changes:**
  1. `internal/cubeio`: one exported helper, `SettleMasters(md *cube.Metadata,
     rooms ...uint8)` or as the code names it best, that copies `md.Rooms`
     and sets the master of each room named by the rule above;
     its comment states the rule, and names the owner's and Apartments' decisions.
  2. `internal/server/config_api.go`: `moveDevice` calls it for the room left
     and the room entered before `writeMetadata`.
  3. By D45-A: `Writer.AddDevice` for the room entered;
     `Writer.RemoveDevice` and `removeDevice`'s metadata-only path for the room left.
- **Tests:** `internal/cubeio`: the rule's cases (a master that stays;
  one that left, replaced by the WT, by the first RT, by none; a window sensor
  never; an RT into a room at 000000); `internal/server`, against the fake
  Cube: a move leaves both rooms' masters by the rule, and the check reports
  no master finding; by D45-A, an add into a room at 000000 and the removal
  of a master. Their failure before the block is not run locally.
- **Documents:** `docs/api-v1.md` and `docs/api-v1-openapi.yaml`, where they
  say what a move, an add and a removal write into the room list.
- **CHANGELOG:** a fragment under `CHANGELOG.d/Fixed/`.
- **Commit:** `fix(cubeio): A move sets the masters of the rooms it leaves and enters`
- **Verification:** `make ui`; `gofmt -l .`; `go vet` for linux, windows and
  darwin; `GUIDELINES/shared/tools/check`; CI's run of the pull request.

### At the retirement

`docs/roadmap.md`, item 12: the entry on the fake Cube's 0x22 and 0x23 is pruned.
AP Apartments is told the helper's name once Block 6 is on its branch.

## Proposed commit message

The plan, with the NOTE of how v1.0's run went, the decision NOTE folded in,
and roadmap item 18 moved to v0.19 (D43-A):

```
chore(aps): +FakeGroup v1.1, +NOTE FakeGroup v1.0, -NOTE FakeGroup v1.0 decisions_d18_and_d19

AP FakeGroup v1.1 adds Block 5, the protocol notes of the moves on the test Cube, and Block 6, the masters a move leaves (Apartments.D1-A). The NOTE records how v1.0's run went, Block 4's check of 2026-12-09 included; the NOTE of D18-A and D19-A is folded into v1.1.

Key changes:
- GUIDELINES/wip/: v1.1 of the plan; the run's NOTE; the decision NOTE removed.
- docs/roadmap.md: item 18, rooms in the page, for v0.19 (D43-A).

File-revision-v1: GUIDELINES/wip/2026-11-26_21-21_AP_FakeGroup_set_group_as_the_cube_does.md::v1.1::2026-12-09::All::Blocks 5 and 6 from the hardware tests
File-revision-v1: GUIDELINES/wip/2026-12-09_12-50_NOTE_FakeGroup_v1.0_how_the_run_went.md::v1.0::2026-12-09::All::how the run went
Assisted-by: claude-code:claude-opus-5-5
```

Block 5:

```
docs(protocol): Moves on the test Cube, a device's own room, masters of 000000

For AP FakeGroup v1.1, Block 5 (D41-A): the test Cube, firmware 1.1.3, moved a device out of and into a room with a WT, and into a new room, with and without the explicit 0x23 (2026-12-09); a move failed while the device held a room other than its C line named (2026-11-27 and 28); the original software wrote masters of 000000, which the Cube took.

Key changes:
- docs/cube-protocol.md: the entries, dated, with the firmware.
- No CHANGELOG bullet: docs/ is not shipped.

Assisted-by: claude-code:claude-opus-5-5
```

Block 6:

```
fix(cubeio): A move sets the masters of the rooms it leaves and enters

For AP FakeGroup v1.1, Block 6 (Apartments.D1-A, Apartments.D2-A): a move kept every room's master, so a room it entered could have none and a room it left kept the device that left. One helper now sets them by the owner's rule of 2026-12-08.

Key changes:
- internal/cubeio: the helper and its tests.
- internal/server: the move calls it for both rooms.
- docs/api-v1.md, the OpenAPI file: what a move writes into the room list.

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
