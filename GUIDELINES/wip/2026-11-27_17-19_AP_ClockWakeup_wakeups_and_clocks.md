# AP ClockWakeup v1.3: Wakeups and clocks

## TL;DR

Wakeups on demand, the Cube's clock checked and set, and every device's clock
estimated from what it reports, with a warning and an error when it is off.
Blocks 2, 3 and 5 are merged (#602, #608, #615, #646); a follow-up changes
Block 3's estimate (D19).

- a room's or a device's wakeup → only before the queue's configuration
  writes → a button: room menu, device's Repair…, every type (D15)
- the Cube's clock → shown, never compared or set
  → a warning when 5 minutes off; "Set the clocks": `v:` with the server's
  time, which the Cube pushes to its devices (Block 1)
- "Set the clocks" → held until its cost fits, from 12 devices never
  → normal holds alone, the estimate against the room left (D16)
- its estimate → 8 points per device, 3 to 8 times the cost measured
  → 1 per device that answers, 3 per silent one (D19)
- a device's clock → never known (no line carries it)
  → estimated at its switch points in auto mode; warning from 15 min,
  error from 30 min (D8, D9); shown as a battery level is (D10);
  real data waits for devices in auto mode (D14)
- the time to one device (0x03) → the Cube passes none on → dropped (D12)

### Blocks

1. Test on the test Cube: done, `docs/cube-protocol.md` (#594)
2. Wakeups on demand: merged (#602), the room menu and the device's Repair…
3. The Cube's clock: merged (#602, #615, #646); its estimate changes by
   D19-D, a follow-up
4. Time to a device: dropped (D12-A)
5. A device's clock: merged (#602, #608); real data waits (D14-A)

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
- **D13-A. The push's cost (its hold replaced by D16-A, its 8 points per
  device by D19-D):** "Set the clocks"
  shows an estimate of about 8 points of the duty cycle per device of the
  Cube, the one measurement so far, and the queue holds it until the duty
  cycle leaves room for it; its first use on one of the owner's Cubes gives
  the cost per device, recorded in `docs/cube-protocol.md`.

The owner, 2026-12-10, `All A`:

- **D14-A. Block 5 without data in auto mode:** built as planned, tested
  with the fake Cube and recorded states only; its check on real data waits
  for a Cube with devices in auto mode. The week read before Block 5 gave
  no switch point to estimate from, and a device without an estimate shows
  nothing alarming, only that its clock is not known.
- **D15-A. "Wake up" for every device type:** kept for every device; checks
  on hardware of a wall thermostat, a window contact and an eco button come
  later, on the owner's word. The `z:` line is the same for every type, so
  what it does on these three is for the checks to find, not for a limit
  set before anything is known.
- **D16-A. "Set the clocks" and its cost:** the command waits only for the
  queue's normal holds, a duty cycle at 95 % or more and too few memory
  slots, no longer for room for its cost; its confirmation shows the
  estimate next to the room left below 95 %, and the person decides.
  The estimate, 8 points per device, is capped at 95 points, so from 12
  devices on it fitted only at a duty cycle of 0 %; meanwhile the hold kept
  the whole queue waiting for the request's 2 minutes, and then the request
  failed. This replaces the hold part of D13-A.
- **D17-A. #608's CHANGELOG entry:** it stays under Fixed, since the bug is
  in released versions, 0.17 and 0.18.

The owner, 2026-12-10, by clicking "Set the clocks" on the Cube's page:

- **D18-A. Who sends Block 3's first use:** the owner, signed in as an
  owner-role user. The token in the test Cube's service settings is a
  manager's, without `cubes`, and widening a token kept in a file was not
  wanted (D18-B).

The owner, 2026-12-17, `D19-D`, then `PLAN++`:

- **D19-D. What the estimate counts:** 1 point of the duty cycle per device
  the Cube holds a valid state for, 3 per device it does not (no valid state,
  out of date, or a link error); the confirmation names both counts. Seven
  readings on the test Cube (below) put a device that answers at about
  1 point and a silent one at about 2½ to 3; 8 per device (D13-A) was 3 to
  8 times the cost, and from the room test the cost does not grow with the
  devices alone. D19-D comes within 1 point below and 6 above every reading.
  It replaces D13-A's 8 per device. Not taken: A, 8 per device that reports;
  B, 8 per known device; C, 15, or 2 per known device from 8 devices on.

### What is still open

- Block 3's estimate by D19-D, the follow-up pull request against `main`,
  with the readings in `docs/cube-protocol.md`.
- Waiting, on the owner's word (2026-12-17):
  - D14-A's check of Block 5 on a Cube with devices in auto mode.
  - D15-A's checks on hardware: "Wake up" on a wall thermostat, a window
    contact and an eco button.
  - The open question in `docs/cube-protocol.md`: whether the radiator
    thermostats in a room with a wall thermostat follow its time or switch
    by their own clocks.
  - A silent device's cost while the Cube still holds its state: the
    batteries out of one radiator thermostat, no restart, "Set the clocks".
- The room test's second reading in three rooms, +0, is not explained.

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

### "Set the clocks" on the test Cube, as measured

Block 3's first uses, 2026-12-10 and 11, on the test Cube (firmware 1.1.3)
through the test service's API, the owner clicking (D18-A); a watcher read
the duty cycle before, 20 s after, and 1 to 10 minutes after each click.
With Block 1's reading:

| when | devices known | answering | rooms they are in | cost |
|---|---|---|---|---|
| 11-27, Block 1 | 6 to 7 | 2 | 1 | +15 |
| 12-10, 02:06 | 7 | 2 | not recorded | +14 |
| 12-10, 22:54 | 6 | 6 | 6 | +6 |
| 12-11, 00:41 and 01:28 | 6 | 6 | 6 | +6, +6 |
| 12-11, 02:42 and 03:17 | 6 | 6 | 3 (4, 1, 1) | +4, +0 |

- The cost rose within 20 s and then held; nothing came later.
- A device that answers costs about 1 point; each silent device known to the
  Cube about 2½ to 3, close to a wakeup's 3. The owner's model, 2026-12-10.
- The room test (the owner's, 2026-12-11): with the same 6 devices in 3 rooms
  instead of 6, the cost fell to +4 and then +0, so it does not grow with the
  devices alone; per room it would have been 3 both times. Two readings do
  not settle a rule, and the +0 is not explained.
- A Cube's restart costs the same on its own: +6 within 5 minutes with all
  6 devices answering, in both layouts, and +38 within 8 minutes on 12-10,
  when several devices had been silent. Massimo already counts a restart as
  an event that can change a device's clock (Block 5).
- The duty cycle fell by itself: 49 to 3 % within 45 minutes on 12-10, and
  by the restart's 6 points about an hour after the restart on 12-11.
- What went over the air is not known without a receiver; these are the
  Cube's own duty-cycle figures.

The estimate therefore counts what the Cube knows of each device (D19-D):
1 point per device it holds a valid state for, 3 per other device.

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
  The read before Block 5 could not settle it, no device being in auto
  mode; it stays an open question in `docs/cube-protocol.md`.

### Where things are

- Routes as the other repairs (`internal/server/repair_api.go`) and device
  actions; the queue's wakeup (`internal/engine/queue.go`, `Wakeup` with
  `RoomID`) and its duty hold (`MaxDutyPct`, `waitForBudget`, and
  `DutyCost`, whose hold D16-A takes from "Set the clocks").
- "Set the clocks" and its estimate (`internal/server/cube_clock.go`,
  `clockEstimate`, `clockPointsPerDevice`, `clockTimeout`); a device's
  `reported`, `out_of_date` and link error in its view.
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
session, and committed signed; Blocks 2, 3 and 5 were one pull request
against `main` (#602), and Block 3's changes by D16-A (#615) and D19-D are
follow-up pull requests against `main`, the latter with this revision and
built by a Sonnet sub-agent, which commits signed and opens the pull
request. Verification is local for what a block touches; the whole suites
are CI's.

### Block 1: Test on the test Cube

Done: run by session "AP FakeGroup" on 2026-11-27 (D6-A, D7-A), reported
on 2026-12-09, recorded in `docs/cube-protocol.md` by
`docs(cube-protocol): A Cube's clock is set over the LAN, a device's time is not`
(pull request #594).

**Verification:** the findings in the document; the test Cube's clock right
again by NTP, the wall thermostat's by the Cube's next push.

### Block 2: Wakeups on demand

Merged in #602.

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

Merged in #602, with the hold D13-A had; its change by D16-A merged in #615;
the follow-up by D19-D below changes its estimate.

- At each greeting the server compares the H line's time with its own clock
  in the Cube's time zone and warns in the log where they differ by more than
  5 minutes, the Cube's settings showing it; the warning settles when they
  agree again.
- `POST /api/v1/cubes/{sn}/clock`, capability `cubes` (D2-A): `v:` with the
  server's time and the Cube's own time-zone rules, through the queue,
  which holds it only for its normal holds, a duty cycle at 95 % or more
  and too few memory slots (D16-A); the answer is the Cube's acceptance,
  the estimate, 1 point per device the Cube holds a valid state for and
  3 per other device (D19-D), and the budget, and a refresh reads the clock
  back. The log records the push to the devices, which Block 5 counts as an
  event that can change their clocks.
- "Set the clocks" on the Cube page beside Refresh, for `cubes`: its
  confirmation says that the Cube and its devices take the server's time,
  and shows the estimate next to the room left below 95 %; the person
  decides (D16-A).
- `CmdSetTime`'s comment says it is verified (2026-11-27).
- Its first uses, 2026-12-10 and 11, on the test Cube (D18-A): the readings
  in the Analysis, "Set the clocks" on the test Cube.
- Tests: the exact line against the fake Cube, the hold, `403` without
  `cubes`; docs (`docs/api-v1.md`, OpenAPI, `docs/store.md`, `docs/ui.md`);
  an `Added` CHANGELOG fragment.
- The follow-up by D16-A, merged in #615: the `v:` no longer waits for room
  for its estimate, which `waitForBudget` capped at 95 points, so that from
  12 devices on it held the whole queue for the request's 2 minutes and then
  failed; the confirmation shows the estimate against the room left.
- A flaky test of the clock check, fixed in #646: a count the tests wait for
  counts a step once its events are out (`stepCount`, `docs/testing.md`).
- The follow-up by D19-D, a pull request against `main` with this revision:
  - `clockEstimate` counts from the Cube's devices, virtual wall thermostats
    left out: 1 point per device the Cube holds a valid state for, 3 per
    device it does not, out of date or with a link error included; the
    flat 8 per device and its cap go.
  - The Cube's view carries both counts beside `clock_estimate_pct`, and the
    clock route's answer and its log line name them.
  - The confirmation names both counts, "6 devices answer (1 point each),
    0 don't (3 points each)", and the room left; six languages.
  - Tests: the estimate for devices that answer, have no state, are out of
    date or have a link error, a virtual wall thermostat not counted; the
    view's counts; the UI test of the confirmation.
  - Docs: `docs/api-v1.md` and OpenAPI for the new fields, `docs/ui.md`,
    the unreleased CHANGELOG fragment where it says 8 per device;
    `docs/cube-protocol.md`: the readings and the room test, a restart's own
    cost, the duty cycle falling by itself, and the removal of a radiator
    thermostat in installation mode (2026-12-10: the Cube answered `A:` to
    `t:` and `m:`, the next greeting no longer listed it, and the device
    came out unpaired).

**Verification:** as Block 2, and `go test ./internal/protocol/cube`.

### Block 4: Time to a device

Dropped (D12-A): the Cube passes no client's radiogram 0x03 on;
"Set the clocks" (Block 3) sets every device's clock instead.

### Block 5: A device's clock

Merged in #602; what its test found is fixed in #608.

- Before it was built: five of the owner's household Cubes read over the
  API, read only, for 2026-12-02 to 12-09: 15,283 state events, every
  radiator and wall thermostat in manual mode at its frost setting all
  week, so no switch point to estimate a clock from
  (`docs/cube-protocol.md`). Built as planned all the same, tested with the
  fake Cube and recorded states only; its check on real data waits for a
  Cube with devices in auto mode (D14-A).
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
- Its test found a bug already in 0.17 and 0.18, fixed in #608:
  `settlingLines` read the settling lines from the first alert's time while
  `unsettled` decides "later" by id, so an alert stayed where the server's
  clock was set back in between; the read is now bounded by id, and its
  CHANGELOG entry stays under Fixed (D17-A).

**Verification:** as Block 2, and the touched UI test files for the row, the
tile and the Cube's problems in the four cases.

## Proposed commit messages

- The plan: `chore(aps): +ClockWakeup v1.3`
- Block 1 (#594):
  `docs(cube-protocol): A Cube's clock is set over the LAN, a device's time is not`
- Block 2 (#602): `feat(api): A room or a device can be woken up on demand`
- Block 3 (#602):
  `feat(api): The Cube's clock is checked, and set with its devices'`
- Block 3's follow-up (D16-A, #615):
  `fix(api): "Set the clocks" waits for the queue's holds alone, its cost shown`
- Block 3's flaky test (#646):
  `fix(api): A count the tests wait for counts a step once its events are out`
- Block 3's follow-up (D19-D):
  `fix(api): "Set the clocks" estimates a point per device that answers, three per silent one`
- Block 5 (#602):
  `feat(api): A device's clock is estimated at its switch points`
- Block 5's finding (#608):
  `fix(api): An alert is settled by a line logged after it, whatever their times`

## Change History

- v1.0 (2026-11-27): first revision, by `PLAN++ as recommended`,
  with D1-A to D5-A and AP FakeGroup's measurements of the wakeup.
- v1.1 (2026-12-09): by `PLAN+ as recommended`, after Block 1's results
  (D6-A, D7-A): D8-A to D13-A; Block 1 done; Block 3 sets the devices'
  clocks through the Cube's push, with its cost; Block 4 dropped;
  Block 5, a device's clock, added; the code for 0.19.
- v1.2 (2026-12-10): by `All A`: D14-A to D17-A; Blocks 2, 3 and 5 merged
  (#602), and #608, the fix of what Block 5's test found; Block 3's hold
  changed by D16-A, in a follow-up pull request against `main`; what is
  still open listed.
- v1.3 (2026-12-17): by `D19-D` and `PLAN++`: D18-A recorded, D19-D;
  Block 3's follow-up by D16-A merged (#615) and its flaky test fixed
  (#646); Block 3's first uses and the owner's room test measured on the
  test Cube; Block 3's estimate changed by D19-D, a follow-up pull request
  against `main`; the checks on hardware wait (the owner, 2026-12-17).
