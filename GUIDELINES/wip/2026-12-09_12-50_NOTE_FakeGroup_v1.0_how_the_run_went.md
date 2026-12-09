# NOTE FakeGroup v1.0: how the run went

How Blocks 2, 3, 4 and 1 of v1.0 were built on `claude/fake-group`,
in that order, under the owner's `PLAN++`: a commit per block,
merged into `main` on 2026-11-27 as one pull request
("merge(FakeGroup/Blocks-1-4): Set group and the wakeups as the test Cube showed them").
Block 4's check on the test Cube ran on 2026-12-09, at its end.

## Block 2: FakeGroup

- The fake Cube takes 0x22 and 0x23 as design (c) with D13-A's flag:
  0x22 writes its group into the C line's room byte;
  0x23 of the room the byte names writes 0;
  0x23 of another room leaves the byte and sets the L entry's error flag
  with 0x23 as the failed radiogram.
  A 0x23 of group 0 to a device in no room changes nothing:
  the Cube was not seen to do anything else, and the comment says so.
- The L entry's offsets became named constants beside the C payload's room byte
  (`lFailed`, `lFlags1`, `lError`, `cRoom`), and `control.go`'s error flag takes them.
- `startNewcomer`'s hook went; the tests over it passed without it.
- New tests: three fakecube tests (set group; remove group of its room and of
  another room; the joined device, with a `t:` and a new join),
  and `TestMoveAndAddLeaveTheCLineInTheRoom` in `internal/server`.
  All four fakecube cases and both server cases failed against the fake of before
  (an overlay of the old `apply.go` and `control.go`), and passed after.
- **Deviation:** the server test asserts the end of the leave-out for the move
  alone. An add's re-read comes before its structure change ends,
  so its leave-out ends only at a later check; under the load of the package
  run the add's case timed out once in 5 s.
  The analysis named the leave-out for the move alone too.
- The fake does not model `r:` clearing the error flag:
  a flag a refused 0x23 set stays until `SetState`.
  Nothing of the server's own sends such a 0x23 since Block 4.

## Block 3: PairRoom

- `test_put_into_a_room_from_devices_without_a_room` sets the room's setpoint,
  manual 22.5 °C, after the put, waits up to 30 s for the device's state to show it,
  and puts the room's state back from its other thermostat's mode and setpoint,
  waiting for it too.
- Against the fake before Block 2 (an overlay through `GOFLAGS`),
  in 1100-de: failed in both passes, the device staying in auto at 21 °C.
- `test_pairing.py` in the four cases on Block 2's code (Block 4's files overlaid
  with their committed state): 20 passed.
  Again on Block 4's code: 20 passed.

## Block 4: ServerMove

- `engine.Command.WakeTarget` wakes the Target device after the room's wakeup
  (`z:1e,D,<rf>`, `cube.CmdWakeup` with `WakeupDevice`), and waits for the
  budget as a room's wakeup does.
- `cubeio.MoveCommands` reads the group from the device's C line in the snapshot:
  its 0x23 names it and is left out where the line names none;
  `WakeTarget` is set on the out half where the C line names another room than
  the one it leaves, and on the in half always.
  A move whose out half has no lines does not send it
  (`moveDevice`, the restore's `planMove`);
  `AddDevice` and `buildPlace` now take the out half by its lines.
- **Deviation:** the 0x23's room is read from the snapshot inside
  `MoveCommands`, not passed by the callers;
  every caller passes the snapshot its C line came from.
- **Deviation:** the repair preview counts the device's wakeup in `wakeups`,
  and its plan hash and the restore plan's hash carry it.
  The commands table's request of a command does not name it; the log does.
- **Deviation:** `docs/api-v1.md` (the move, the add and the preview's
  `wakeups`) was updated beside `docs/cube-protocol.md`, as the contract asks of
  a route's documents.
- New tests: `TestMoveNamesTheCLinesRoom` against Block 2's fake (the C line in
  another room, in none), `TestMoveCommandsNameTheCLinesRoom` (five cases),
  `TestQueueWakesTheTarget`.
  The two fake cases failed before the block (an overlay of the block's code files:
  the device flagged with 0x23, its C line in room 1) and passed after.
  The two unit tests use `WakeTarget`, which the code before does not have,
  so they cannot run against it.
- Existing tests that expect the device's wakeup: the add, copy, pairing and
  placement tests of `internal/server`, `TestMoveCommands`,
  `TestPlanMovesDeviceBetweenRooms`.
- The lines a move now sends, for a device alone in room A, its C line naming A,
  into an empty room B, `"copy": false`
  (read from the fake Cube, rooms 2 and 4 there):
  `z:1e,G,<A>`; `s:` 0x23 of A to the device; `z:1e,G,<B>`; `z:1e,D,<rf>`;
  `s:` 0x22 of B to the device; `m:00,…`; `c:<rf>`.
  With the copy, the device's 0x40 auto with temperature 0 follows the `c:`
  (no other thermostat in B).
  An `r:` for the device comes before a half where its error flag is set.

## Block 4's check on the test Cube

- **Deviation:** not one move through the proxy right after the block,
  as the plan said, but days of tests.
  The first move, on 2026-11-27 19:41 (the test Cube then at .211, firmware 1.1.3),
  failed: the RT held room 1 in its own memory while its C line named room 7,
  and refused the 0x23 of room 7.
  The tests that followed (D24-A to D35-A) found that;
  the owner re-paired the RT on 2026-11-28.
- On 2026-12-09, the Cube now at .7: three moves by hand through the proxy first
  (D36-A to D39-A: the 0x22 alone, then the 0x20s and the 0x21s),
  then Block 4 itself (D40-A): the owner moved the RT from room 8 into room 1
  in the service's UI (v0.17.0-alpha.1-671, with Block 4).
  It sent the 0x23 of room 8, the RT's own wakeup and the 0x22 of room 1:
  the C line named room 1 with no flag,
  and the service's read-back said done after 12 minutes.
- Found by it: the move's room list keeps every room's master,
  so room 1 got none and room 8 kept the RT that left (v1.1, Block 6).

## Block 1: HardwareDay

- `docs/cube-protocol.md`: the summary in "Verified on hardware";
  the reading of `z:1e` as 30 s corrected to the measured window,
  its unit left to AP ClockWakeup;
  set group and remove group beside the experiment of 2026-11-04;
  the failed move of 2026-11-16 pointing to a new entry in
  "Lessons from the hardware days", of 2026-11-26 and 27:
  the reach of a room's wakeup and of a device's, the window and its values,
  the wakeup's end with its LAN connection, the radio's costs,
  `r:` beside a pending radiogram, the duty cycle's hour, `r:`'s base64 address.
- The series of 2026-11-27 (one standing connection, `z:1e` and `z:05`,
  cheap to 60 s, expensive at 70 s) comes from the coordinator's message;
  no analysis is cited.

## Checks

- `make ui`, then `go test -count=1` over `internal/cubelan/...`,
  `internal/cubeio`, `internal/server`, `internal/proxy`, `internal/backup`,
  `internal/engine`, `cmd/massimo`: exit 0 after Block 2 (the server package
  run again after the test's change) and after Block 4.
- `make race RACEPKGS='./internal/cubelan/... ./internal/cubeio ./internal/engine'`:
  exit 0.
- `gofmt -l .` printed nothing; `go vet` for linux, windows and darwin: exit 0.
- `go test ./tools/identifiers`: exit 0.
- `reflow.sh --check` on README.md, docs/api-v1.md, docs/cube-protocol.md and
  both fragments: no error.
- `commit-msg.sh` and `changelog.sh check --staged`: exit 0 before each commit;
  `GUIDELINES/shared/tools/check` on the committed tree: exit 0.
