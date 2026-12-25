# AP ConfigWrites v1.2: Lost and late configuration writes

## TL;DR

A write answered as timed out is never sent afterwards,
and a second configuration write no longer puts the first one's values back,
nor does the copy of a room's settings or the repair of a configuration.

- late send: withdrawn at its time limit, held commands too (D1-A)
- closed page: the write still goes, within its time, and is confirmed (D2-A)
- lost change: one configuration write at a time per Cube,
  merged over the values still on their way (D3-A)
- copy and repair: built over the values on their way,
  what they send remembered, not reported (D4-A, D5-A);
  an older write ends once the device shows theirs
- line: `maint/0.17`, then merged upward;
  Blocks 1 to 3 are on 0.17, 0.18, 0.19 and `main`, which all need Block 4

### Blocks

1. The late send (merged)
2. The lost change (merged)
3. The copy and the repair (merged)
4. The write a copy or a repair replaces

## Analysis

- **Lost change.**
  `configLines` merges a request into the snapshot's configuration,
  which shows a write only once the device acknowledged it, minutes later.
  A 0x11 carries every temperature and a 0x12 every valve setting,
  so a second write within that time carried the old values of the first.
  A write to a device and one to its room do it to each other,
  and so do two writes that both wait in the queue.
- **Late send.**
  The queue holds radio commands for 5 minutes under 5 free memory slots
  and for 10 at a full duty cycle.
  A setpoint, a key lock and a device's configuration wait 2 minutes,
  a room's configuration and a week programme 5:
  the answer was `command_timed_out`, and the command went out after it,
  followed by no confirmation.
  `Queue.Withdraw` took only a command still waiting for its turn,
  not the one held.
- The open writes of `confirms` hold the values on their way,
  with those of the LAN proxy's clients.

### Decisions (owner, 2026-12-24 and 2026-12-25)

- **D1-A.** A write not begun by its time limit is withdrawn,
  and the budget is read again after the hold it was in.
  While slots stay short, a write is refused rather than sent late.
- **D2-A.** A client that goes away does not end its write.
- **D3-A.** A write reported not confirmed no longer counts as on its way:
  the next one starts from what the device shows.
- **D4-A.** The copy of a room's settings and the repair that re-sends
  a configuration are looked into here, as Block 3.
- **D5-A.** What a copy or that repair sent is remembered for the next write
  and not reported as a write:
  the room checks pause while a room has a write not confirmed,
  so that one silent new device would end the protection of its room's setpoint.

### The copy and the repair (Block 3)

Both read the configurations as the Cube shows them,
and what they sent was not recorded as on its way:

- a device brought into a room got the settings from before a pending change,
  and the copy's 0x11 put them back on the room's other thermostats;
- the re-sent configuration did so to its device;
- a write made soon after either put back part of what it had sent.

### The write a copy or a repair replaces (Block 4)

Block 3 remembered what a copy or a repair sent
beside the older writes to the device, and ended none of them
(found by the session of AP SetpointModes):

- a pending change of another value came back with the next write
  once the device showed the repair's;
- a change not confirmed stayed reported after a repair the device took,
  and the room checks stayed paused;
- the second part of a long day stayed open after a shorter day replaced it,
  by any write.

An older write ends when the device **shows** the value that replaced it,
not when that is sent:
where the device takes neither, "not confirmed" stays true,
and a copy that only repeats a pending change leaves it reported.

### Not in this plan

- A restore compares its backup with what the Cube shows,
  and may leave out a value that a pending write is about to change:
  read in the code, not tested.
- The room checks pause for a configuration write not confirmed
  until a later write clears it, as before this plan.

## Implementation Plan

### Block 1: The late send

- `engine.Queue.Withdraw` takes the command held for the budget too
- `sendWrite` and `writeContext` in `internal/server/commands.go`,
  for the setpoints, the key lock, the configurations, the week programmes
  and a move's links
- `docs/api-v1.md`: `command_timed_out` and a write's time
- **Verification:** `TestTimedOutWriteIsNotSentLater`,
  `TestWriteBeingSentIsAnsweredWithItsResult`, `TestWriteOutlivesItsClient`,
  `TestQueueWithdrawsAHeldCommand`, `TestQueueKeepsACommandBeingSent`

### Block 2: The lost change

- `lockConfig`, and `writtenConfig` over the open writes, for `merged`
- `docs/api-v1.md`: what a configuration write is merged into
- **Verification:** `TestConfigWriteKeepsThePendingOne`,
  `TestConfigWriteKeepsTheWaitingOne`, `TestConfigWriteLeavesTheUnconfirmedOne`

### Block 3: The copy and the repair

- `cubeio.CopyCommands`, `ResendCommands` and `RoomAgreement`
  take the configurations from the server: `written`,
  the C line with the values on their way, the week programme's days too
- `noteSent` holds what a copy or a repair sent until the C line shows it,
  for `pendingTimeout` at most; a newer write replaces it
- the copy, the repair and the week programmes take `lockConfig`;
  a programme's `If-Match` is checked once it has it
- `docs/api-v1.md`: the copy, the repair and the writes' order
- **Verification:** `TestCopyKeepsThePendingConfig`,
  `TestConfigWriteKeepsTheCopy`, `TestResendKeepsThePendingConfig`,
  `TestConfigWriteKeepsTheResent`, `TestConfigWriteReplacesTheResent`,
  `TestProgramWaitsItsTurn`; `TestCopyKeepsTheRoomsManualSetpoint` stays green

### Block 4: The write a copy or a repair replaces

- `settleLocked`, before a C line is judged (`judgeConfig`)
  and before a write is merged (`writtenConfig`)
- `sets`: a day's first part replaces its second too
- `docs/api-v1.md`, "Writes confirmed by the devices"
- **Verification:** `TestRepairReplacesThePendingConfig`,
  `TestRepairEndsTheUnconfirmedOnceTaken`,
  `TestCopyLeavesTheSameChangeReported`, `TestShortDayReplacesALongOne`

A pull request into `maint/0.17` for Blocks 1 and 2,
and one each for Blocks 3 and 4;
the full suite is CI's.

## Proposed commit messages

- `fix(api): A write answered as timed out is not sent afterwards`
- `fix(api): A configuration write keeps the one still on its way`
- `fix(api): A copy or repair of settings keeps the changes still on their way`
- `fix(api): A repair or copy the device took ends the older write it replaced`

## Change History

- v1.2 (2026-12-25): Block 4 added; Block 3 merged.
- v1.1 (2026-12-24): Block 3 added with D4-A and D5-A;
  Blocks 1 and 2 merged.
- v1.0 (2026-12-24): first revision.
