# NOTE FakeGroup v1.1: how the run went

How Blocks 5 and 6 of v1.1 were built.
v1.1 was committed on `main` on 2026-12-09 ("chore(aps): +FakeGroup v1.1,
+NOTE FakeGroup v1.0, -NOTE FakeGroup v1.0 decisions_d18_and_d19").
The blocks, a commit each, were merged into `main` on 2026-12-09
after every CI check had passed, as #593
("merge(FakeGroup/Blocks-5-6): The moves in the protocol notes, and the rooms' masters").
Both blocks shipped in v0.18.0-alpha.1; `maint/0.18` was cut after the merge.
Block 6's check on the test Cube ran on 2026-12-10.

## Decisions

- **D44-A.** Blocks 5 and 6 in 0.18.
- **D45-A.** The masters are settled by moves, adds and removals,
  not by moves alone.
- **D30-C.** The report to session "AP ClockWakeup" was sent.
  The gate had first opened it as a new decision, D46;
  the owner's signal "D30-C=D46-A" put it back as a new option of D30,
  since a revised decision keeps its number,
  and a new option takes the next free letter.
  There is no D46 of its own.
- **D47-A.** Session "AP Apartments" was told of the helper at once,
  after #593 merged:
  `cubeio.SettleMasters`, its rule, its call sites,
  and the swap of its own `masterOf` for it after merging `main`.
  The plan's "At the retirement" had it told at the retirement;
  that step is done.
- **D48-A.** Block 6's check on the test Cube (below).

## Block 5: MoveDays

- **Deviation:** the builder dropped or hedged the claims of the plan's
  Analysis that the analyses do not back;
  the notes are stricter than the plan there:
  - "setpoints worked" with master 000000 on 2026-11-28:
    replaced by the move of 2026-12-09 (T4),
    where the RT took room 1's setpoints while room 1's master was 000000;
  - the consistency check's `no_device` finding of 2026-11-28: dropped,
    as it is code, not radio;
    T4 showed the check flag room 1 as "master (none)";
  - "40 to 50 minutes" for the 15 duty points of a held radiogram:
    a records error of the plan; the analyses have about 13 minutes;
  - the Cube's own 0x23 at 13:33 on 2026-11-28: now "most likely",
    as only a receiver could confirm it;
  - whether the RT refused the three failed 0x22s of 2026-11-28,
    or the Cube failed them: left open, for the same reason;
    the state is gone since the re-pairing.
- **Deviation:** the plan put the original software's move of 2026-11-28
  "beside the one of 2026-11-16";
  that entry is Massimo's own move,
  so the builder placed it beside the original software's earlier move.
  It was kept.
- The owner asked whether to plan hardware tests for the dropped statements.
  None are needed for working commands:
  the statements are backed already, facts of the code or the logs,
  or a records error.
  The two of the radio's internals need a receiver,
  and a state that cannot be made on purpose.
  D48-B, the tests with a receiver, was not chosen.

## Block 6: RoomMaster

- `cubeio.SettleMasters(md, rooms...)` copies the room list,
  then for each room it touches:
  a master still an RT or WT of the room stays;
  else the room's WT; else its first RT;
  never a window sensor or eco button;
  000000 where no RT or WT is left,
  by the owner's room-master rule of 2026-12-08 (Apartments.D2-A),
  through `roomorder.Of`.
- It is called by the move, only where the room changes;
  by the metadata-only removal in the server;
  and by `Writer.AddDevice` and `Writer.RemoveDevice`.
- **Deviation:** the commit names the adds and removals beside the move,
  by D45-A: "fix(cubeio): Moves, adds and removals set the masters of the rooms
  they touch",
  where the plan had "A move sets the masters of the rooms it leaves and enters".
- Tests: a table in `internal/cubeio/rooms_test.go`,
  and three server tests against the fake Cube
  in `internal/server/room_masters_test.go` (the move, the add, the removal),
  each asserting the masters and no master finding.
- Documents: `docs/api-v1.md` ("The rooms' masters"),
  `docs/api-v1-openapi.yaml`.
- A CHANGELOG fragment, which the release session gathered into 0.18's "Fixed".
  It rightly stays under Fixed by the net-sum rule (COMMIT.md §5.2):
  moves and removals had shipped in 0.17 without settling the masters.

## Block 6's check on the test Cube

- The owner's Windows service ran a `main` build of 2026-12-10
  that includes #593 (`v0.18.0-alpha.2-120`), restarted at 13:24.
- Read through the service's Cube proxy, on the LAN only:
  the greeting (the H, M, C and L lines), closed with `q:`.
  The session sent no radio command.
- Before, at 13:25:
  room 1's master was the RT, with the RT in it (the room list and the C line);
  room 7's master was the WT, with the WT;
  room 8 held no RT or WT, and its master was still the RT,
  left from the move of 2026-12-09, made before Block 6.
  The consistency check skips a room with no RT or WT,
  so it never showed that.
- The owner moved the RT from room 1 into room 8 in the service's UI
  at 13:30:03 (the service's log, its `change` of the device's room).
  The service's queue took the move's four commands within 4 s,
  each `acknowledged`: the move out, the move in, the room list,
  and a mode command to the RT (`copy-mode`).
  The owner's room setpoint of 13:31 for room 8 is not part of the move.
- At 13:31:
  room 1's master was 000000; room 8's master was the RT;
  the RT was in room 8 in the room list and in its C line, its error flag off;
  the WT and room 7 were unchanged.
  The read of 13:30:02, a second before the move, still had the RT in room 1;
  the read of 13:31 had the move.
  The duty cycle went from 0 to 4 %.
- The service's findings (`GET …/rooms`, with the owner's token, at 13:43):
  none in any of the eight rooms.
  So by the check's rule (`masterMismatch` in `internal/server/congruence.go`):
  room 1 is not looked at, as it has no RT or WT,
  and room 8's master is its own RT.
- Before Block 6, room 1 would have kept the RT as its master;
  that reading tells the old code from the new.
- Free slots: 50 before the move; 48 at 13:32, 49 from 13:36,
  still 49 at 13:44, read through the proxy every minute.

## Checks

- `gofmt -l .` printed nothing; `go vet` for linux, windows and darwin: exit 0.
- `GUIDELINES/shared/tools/check` passed 12 of 12;
  `reflow.sh --check` found no error.
- No local tests, by the owner's rule since 2026-11-28; CI ran them.
- The commit messages and the pull request's text passed `commit-msg.sh`.

## Open points for the retirement

- Roadmap item 12 is pruned at the retirement (the plan's "At the retirement").
- A room whose master went stale before Block 6, as room 8 here,
  keeps it until a move, an add or a removal touches the room:
  the check does not look at a room with no RT or WT,
  and the master repair refuses one (`repair_master_none`).
  The owner asked whether an empty room should be checked for 000000 too;
  that is D49, open at this NOTE's commit.
- The retirement goes onto `maint/0.18`, where all six blocks shipped:
  a plan open at the freeze is retired on `maint/<x.y>`.
