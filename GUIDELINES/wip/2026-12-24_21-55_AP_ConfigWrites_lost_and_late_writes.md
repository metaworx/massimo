# AP ConfigWrites v1.0: Lost and late configuration writes

## TL;DR

A write answered as timed out is never sent afterwards,
and a second configuration write no longer puts the first one's values back.

- late send: withdrawn at its time limit, held commands too (D1-A)
- closed page: the write still goes, within its time, and is confirmed (D2-A)
- lost change: one configuration write at a time per Cube,
  merged over the values still on their way (D3-A)
- line: `maint/0.17`, then merged upward; 0.18 and `main` have both faults

### Blocks

1. The late send
2. The lost change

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

### Decisions (owner, 2026-12-24)

- **D1-A.** A write not begun by its time limit is withdrawn,
  and the budget is read again after the hold it was in.
  While slots stay short, a write is refused rather than sent late.
- **D2-A.** A client that goes away does not end its write.
- **D3-A.** A write reported not confirmed no longer counts as on its way:
  the next one starts from what the device shows.

### Not in this plan

The copy of a room's settings to a device brought into it, and the repairs,
read the devices' configurations as the Cube shows them:
while a write is on its way they take the values from before it.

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

Then the pull request into `maint/0.17`; the full suite is CI's.

## Proposed commit messages

- `fix(api): A write answered as timed out is not sent afterwards`
- `fix(api): A configuration write keeps the one still on its way`

## Change History

- v1.0 (2026-12-24): first revision.
