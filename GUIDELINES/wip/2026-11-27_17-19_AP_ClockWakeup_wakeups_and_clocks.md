# AP ClockWakeup v1.1: Wakeups and clocks

## TL;DR

Wakeups on demand, the Cube's clock checked and set, and every device's clock
estimated from what it reports, with a warning and an error when it is off.
Block 1's test on the test Cube settled what the radio allows.

- a room's or a device's wakeup → only before the queue's configuration
  writes → a button: room menu, device's Repair…
- the Cube's clock → shown, never compared or set
  → a warning when 5 minutes off; "Set the clocks": `v:` with the server's
  time, which the Cube pushes to its devices (Block 1), its cost shown (D13)
- a device's clock → never known (no line carries it)
  → estimated at its switch points in auto mode; warning from 15 min,
  error from 30 min (D8, D9); shown as a battery level is (D10)
- the time to one device (0x03) → the Cube passes none on → dropped (D12)

Blocks 2, 3 and 5 are one pull request against `main`, for 0.19.

### Blocks

1. Test on the test Cube: done, `docs/cube-protocol.md` (#594)
2. Wakeups on demand: two routes, the room menu and the device's Repair…
3. The Cube's clock: a check at each greeting, and "Set the clocks"
4. Time to a device: dropped (D12-A)
5. A device's clock: estimated at its switch points, warned when off

## Discussion

### What the owner asked for

On 2026-11-23 the owner asked whether a command sets a device's time from
the Cube; there is none. Then: `PLAN` the two things - setting the Cube's
own clock and the time sent to one device - "and also sending a wakeup call
to both the room and an individual device, if that's possible and not
already implemented". The TL;DR gate followed; on 2026-11-26 the owner had
session "AP FakeGroup" measure the wakeup's unit (D3) during its hardware
checks, and on 2026-11-27 sent `PLAN++ ClockWakeup as recommended` (v1.0).

On 2026-11-27, through session "AP FakeGroup", the owner added:
"we would certainly need to find a way to show the devices' times and set a
warning label if they're off by threshold 1 (default 15 mins off) or an error
if they're above. similar state and warning (log and cube) as with #479"
(a Cube's problems by the battery level).

### What is decided

The owner, 2026-11-27, `PLAN++ as recommended`:

- **D1-A. Who may wake:** `repair`, managers and owners:
  a wakeup costs radio time and serves a diagnosis.
- **D2-A. Who may set the clocks:** `cubes`, owners by default:
  a wrong Cube clock shifts every programme of that Cube.
- **D3-A. The wakeup's duration:** always `1e`, the queue's and the original
  software's value. Measured since (below): the value does not set the window.
- **D4-A. Where Block 1 runs:** the test Cube, nothing on the owner's
  household Cubes.
- **D5-A. A wakeup of every device (`z:…,A`):** not now.

The owner, 2026-11-27, `EXEC D6-A D7-A`:

- **D6-A. Who runs Block 1:** session "AP FakeGroup", with its path to the
  test Cube; it reported back on 2026-12-09.
- **D7-A. How the device's clock is read:** the owner reads a wall
  thermostat's display after each step.

The owner, 2026-12-09, `PLAN+ as recommended`:

- **D8-A. What a device's clock shows:** the offset the server works out at
  the device's switch points in auto mode, such as "about 20 min behind";
  "not known" after an event that can change it, until two switch points
  agree again. No radio time.
- **D9-A. Thresholds:** a warning from 15 minutes off, an error from 30,
  both server settings; a missed change of summer or winter time
  (60 minutes) is an error with room to spare.
- **D10-A. Where it shows:** as a battery level since #479: a sign on the
  device's row and tile, the device among its Cube's problems, a log alert
  settled when the clock is next seen right, and "Set the clocks" named as
  the remedy.
- **D11-A. Where it goes:** Block 5 of this plan.
- **D12-A. Block 4, the time to one device:** dropped. The Cube passes no
  client's 0x03 on, and its own push after a `v:` reaches the devices;
  "Set the clocks" (Block 3) is the remedy for every device's clock.
- **D13-A. The push's cost:** "Set the clocks" shows an estimate of about
  8 points of the duty cycle per device of the Cube, the one measurement so
  far, and the queue holds it until the duty cycle leaves room for it;
  its first use on one of the owner's Cubes gives the cost per device,
  recorded in `docs/cube-protocol.md`.

## Analysis

### Wakeups, as measured

Session "AP FakeGroup" measured on the owner's test Cube (firmware 1.1.3),
2026-11-26 and 27, one radiator thermostat alone in its room;
`docs/cube-protocol.md` holds the findings:

- A room wakeup `z:1e,G,<room>` keeps the device listening about one
  minute, ending between 60 and 70 s; `z:05` gave the same window,
  so the value does not set it (from 5 to 30 at least).
- Radiograms in the window do not prolong it.
- The wakeup lasts only while the LAN connection that sent it stays:
  sent on a new connection, it was over 12 s later.
  `serve` holds one connection, so its wakeups hold;
  its periodic refresh or Refresh now, a reconnect, would end one.
- A device wakeup `z:1e,D,<rf>` (built as `cube.CmdWakeup`, never sent by
  Massimo before) is answered `A:`, costs 2-3 % of the duty cycle,
  holds a slot a minute or more, and reaches a device in no room.
- A device that missed a room wakeup was flagged with the radiogram it then
  missed, not with 0xF1 WakeUp: a wakeup alone is no reachability test.
- Costs: a room wakeup about 3 %, a device wakeup 2-3 %,
  a radiogram to a sleeping device 9-11 %, to an awake one under 1 %.
  The duty cycle counts the last hour's air time.

So a wakeup on demand makes a device take what follows within a minute
cheaply; its answer can say what the Cube accepted and the budget, not who
heard it.

### The Cube's clock, as Block 1 found it

The test Cube, 2026-11-27, firmware 1.1.3, a radiator thermostat and a wall
thermostat linked in one room, straight to the Cube with serve stopped
(`docs/cube-protocol.md`, beside the original software's `setCubeTime`):

- The H line carries the Cube's date and time to the minute; the API shows
  them as `cube_time` with `cube_time_at`, and nothing compares them with
  the server's clock.
- `cube.CmdSetTime` (`v:<rules>,<seconds since 2000-01-01 UTC, 8 hex>`)
  works: answered `A:`, the H line 7 minutes ahead 11 s later.
- The Cube then pushed the new time to the wall thermostat by radio on its
  own: 15 points of the duty cycle within a minute for two devices, about
  5 s of air time. Whether it reached the radiator thermostat, which shows
  no clock, was not seen.
- NTP pulled the Cube's clock back 6 to 8 minutes later, without a push:
  a device given a wrong time keeps it until the Cube's next push.
  The next morning the wall thermostat was right again, most likely after a
  Cube restart in the night (byte 4 at 0x09), not confirmed.

So a Cube that reaches NTP corrects itself within minutes; a lasting
difference at a greeting says it does not. A `v:` with the server's time sets
the Cube and, through its push, its devices.

### The time sent to one device

- Radiogram 0x03 TimeInformation is the Cube's own push after its restart;
  FHEM's `14_CUL_MAX.pm` sends it from its own radio stick.
- Sent by a LAN client as an `s:` after a device wakeup, with flags 0x04 and
  with 0x00, it got no `S:` within 6 and 12 s, where every other `s:` got one
  at once; only the wakeups cost duty cycle, and the display did not change.
  The Cube passes it on to no device (D12-A).

### A device's clock

- No line of the Cube carries a device's clock: an L entry has the mode,
  setpoint, valve, measured temperature and flags, the C line the
  configuration and the week programme.
- A device in auto mode changes its setpoint at its programme's switch
  points by its own clock. A radiator thermostat in auto reports at its
  switch points, a wall thermostat about every 3 minutes
  (`docs/cube-protocol.md`, "How devices report"), and serve polls the
  device list every 10 s by default. So the time serve sees the setpoint
  change from one period's temperature to the next, against the switch
  point, is the device's offset, to a few minutes for a wall thermostat and
  better for a radiator thermostat: seen at 21:40 for a switch at 22:00,
  the clock is 20 minutes ahead.
- The server's log already holds the device states with their times
  (events of kind `state`, which the battery levels are rebuilt from), so
  the estimate is rebuilt from the log at a start as the battery levels are.
- What can change a clock: new batteries (`battery.Tracker.Replaced`, and a
  wall thermostat's return on its programme, `wall_reset`); a change of
  summer or winter time for a device without automatic switching
  (`auto_dst` false); a restart of the Cube, whose push carries its time;
  a `v:` with the time. A command that came through serve's proxy is in the
  server's log as a queue command, a `v:` included; only a client talking to
  the Cube directly, past a stopped service, is unseen.
- What can mislead: a change by hand in auto mode that happens to equal the
  next period's temperature near a switch point. Two switch points that agree
  within 5 minutes before a warning (D8-A) rule that out.
- What gives no estimate: a device in manual or vacation mode, a programme
  with one temperature all day, a device that does not report.
- In a room with a wall thermostat the radiator thermostats may take its
  setpoint rather than run their own programme; then their changes show the
  wall thermostat's clock, and the room's warning names that one device.
  Block 5 settles it from a household Cube's stored log before it is built.

### Where things are

- Routes as the other repairs (`internal/server/repair_api.go`) and device
  actions; the queue's wakeup (`internal/engine/queue.go`, `Wakeup` with
  `RoomID`) and its duty hold (`MaxDutyPct`, `waitForBudget`).
- The Cube page's actions (`internal/server/ui/src/cubes/`); a device's
  Repair… menu, rows and tiles, and the room menu
  (`internal/server/ui/src/rooms/`).
- A Cube's problems (`internal/server/problems.go`, `batteryProblem`),
  the battery levels (`internal/battery`, `rt.withBattery`),
  the log's alerts (`internal/server/logalerts.go`, `settleRules`),
  the settings (`internal/server/settings_api.go`, `durationSettings`).
- The drift warning naming a device's clock (`internal/server/drift.go`,
  `hour_off`); the programme's temperature at a time
  (`internal/roomorder`, `ProgramTemp`, `FollowsAround`).
- The code goes to `main`, for 0.19: 0.18 was frozen on 2026-12-09.
  Nothing needs a store migration.

## Implementation Plan

Each block is built by an Opus sub-agent without a commit, read by the
session, and committed signed; Blocks 2, 3 and 5 are one pull request
against `main`. Verification is local for what a block touches;
the whole suites are CI's.

### Block 1: Test on the test Cube

Done: run by session "AP FakeGroup" on 2026-11-27 (D6-A, D7-A), reported
on 2026-12-09, recorded in `docs/cube-protocol.md` by
`docs(cube-protocol): A Cube's clock is set over the LAN, a device's time is not`
(pull request #594).

**Verification:** the findings in the document; the test Cube's clock right
again by NTP, the wall thermostat's by the Cube's next push.

### Block 2: Wakeups on demand

- `POST /api/v1/cubes/{sn}/rooms/{id}/wakeup` and
  `POST /api/v1/cubes/{sn}/devices/{rf}/wakeup`, capability `repair` (D1-A):
  `z:1e,G,<room>` or `z:1e,D,<rf>` through the queue, held by its duty and
  slot holds; the answer is the Cube's acceptance and the budget.
- The UI: "Wake up" in the room's menu and in the device's Repair… menu,
  for `repair`; the result says the room or device listens about a minute.
- Tests against the fake Cube: the exact line, `403` without `repair`,
  `TestOpenAPICoversRoutes`.
- Docs: `docs/api-v1.md` (both routes, the `repair` row), the OpenAPI file,
  `docs/store.md`'s `repair` row, `docs/ui.md`; an `Added` CHANGELOG fragment.

**Verification:** `go test ./internal/server ./internal/engine`; `gofmt`;
`go vet` for linux, windows and darwin; `make ui-check`; the touched UI test
files in the four cases.

### Block 3: The Cube's clock

- At each greeting the server compares the H line's time with its own clock
  in the Cube's time zone and warns in the log where they differ by more than
  5 minutes, the Cube's settings showing it; the warning settles when they
  agree again.
- `POST /api/v1/cubes/{sn}/clock`, capability `cubes` (D2-A): `v:` with the
  server's time and the Cube's own time-zone rules, through the queue,
  which holds it until the duty cycle leaves room for the estimate:
  about 8 points per visible device of the Cube (D13-A);
  the answer is the Cube's acceptance, the estimate and the budget,
  and a refresh reads the clock back. The log records the push to the
  devices, which Block 5 counts as an event that can change their clocks.
- "Set the clocks" on the Cube page beside Refresh, for `cubes`: its
  confirmation says that the Cube and its devices take the server's time and
  what it costs of the radio budget.
- `CmdSetTime`'s comment says it is verified (2026-11-27).
- Its first use on one of the owner's Cubes, on the owner's word:
  the duty cycle before and after, per device, into `docs/cube-protocol.md`.
- Tests: the exact line against the fake Cube, the hold, `403` without
  `cubes`; docs (`docs/api-v1.md`, OpenAPI, `docs/store.md`, `docs/ui.md`);
  an `Added` CHANGELOG fragment.

**Verification:** as Block 2, and `go test ./internal/protocol/cube`.

### Block 4: Time to a device

Dropped (D12-A): the Cube passes no client's radiogram 0x03 on;
"Set the clocks" (Block 3) sets every device's clock instead.

### Block 5: A device's clock

- Before it is built: a week of one household Cube's stored device states,
  read through the API on the owner's word, nothing sent, run through the
  estimator in a scratch tool; it says which devices give an estimate,
  their offsets, and whether a room's radiator thermostats follow its wall
  thermostat.
  The findings go into the block's design and `docs/cube-protocol.md`.
- The estimate (D8-A): for a device in auto mode, a change of its setpoint
  from one programme period's temperature to the next's, seen by the server
  within 3 hours of that switch point by the server's clock in the Cube's
  time zone, gives the offset; two such offsets within 5 minutes of each
  other make the device's clock known, until an event that can change it
  (new batteries, a wall thermostat's return, a change of summer or winter
  time for a device without automatic switching, a Cube restart the server
  sees, a `v:` with the time through Massimo) makes it "not known" again.
  Kept per device in memory, rebuilt from the log at a start.
- The levels (D9-A): ok, a warning from `clock_warn` (15 min), an error from
  `clock_error` (30 min); both in `durationSettings`, the error above the
  warning.
- Where it shows (D10-A): a device's view carries `clock` (the offset, when
  it was seen, the level, or not known since what); the device row and tile
  show a sign at warning and error; `problemsOf` lists the device; a `clock`
  event at warn, its summary naming the level, is an alert, settled by the
  same device's next `clock` event at ok; the remedy named is
  "Set the clocks".
- Tests with the drift checks' clock (`Options.driftClock`) and recorded
  states: ahead, behind, a change by hand, a reset by new batteries,
  `TestSettleRulesKnowTheirKinds`; docs (`docs/api-v1.md`, OpenAPI,
  `docs/store.md` for the settings, `docs/ui.md`); an `Added` CHANGELOG
  fragment.

**Verification:** as Block 2, and the touched UI test files for the row, the
tile and the Cube's problems in the four cases.

## Proposed commit messages

- The plan: `chore(aps): +ClockWakeup v1.1`
- Block 1 (#594):
  `docs(cube-protocol): A Cube's clock is set over the LAN, a device's time is not`
- Block 2: `feat(api): A room or a device can be woken up on demand`
- Block 3: `feat(api): The Cube's clock is checked, and set with its devices'`
- Block 5: `feat(api): A device's clock is estimated at its switch points`

## Change History

- v1.0 (2026-11-27): first revision, by `PLAN++ as recommended`,
  with D1-A to D5-A and AP FakeGroup's measurements of the wakeup.
- v1.1 (2026-12-09): by `PLAN+ as recommended`, after Block 1's results
  (D6-A, D7-A): D8-A to D13-A; Block 1 done; Block 3 sets the devices'
  clocks through the Cube's push, with its cost; Block 4 dropped;
  Block 5, a device's clock, added; the code for 0.19.
