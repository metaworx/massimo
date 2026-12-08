# AP BatteryReplay v1.0: Battery levels across restarts and gaps

## TL;DR

A server start rebuilds each device's battery level from the log, and gets
it wrong while a battery's flag comes and goes; time the server did not see
counts as if it had. Both are fixed, and what the owner's Cubes showed of a
battery's last days goes into the docs.

- Rebuild: a long episode that ended → never low → weak → a second
  `battery_low` notification and alert at the next one → the logged level
  lines restored, each report first ages the rules to its time (D1-A).
- Gaps: server down, Cube lost over a minute → time counted with the last
  flag → the rules pause and their clocks start again after it (D4-A).
- Docs: "no device seen going from flickering to steady" → two RTs did,
  hourly and longer each time in their last hours (D2-A).
- Ships in 0.17: plan and pull request on `maint/0.17`, merged up (D3-A).

### Blocks

1. The docs: a battery's last days in `docs/cube-protocol.md`
2. The rebuild: the logged levels restored, each report aging the rules first
3. The gaps: the rules paused while the server does not see the Cube

## Discussion

The owner, 2026-12-08, on the TL;DR gate of `PLAN BatteryReplay`:
"1-A (but also consider that the service might be down for some time and
this log-window needs to be considered one way or the other when
calculating time windows. 2-A what would that text say for the docs?
3-A"; then, on the gate that answered both with D4, `PLAN++ BatteryReplay`.

- **D1-A.** The fix is in the tracker (`internal/battery`): a report first
  applies the rules of time up to its own time, to the state before it;
  the rebuild needs no clock of its own.
- **D2-A.** Block 1 puts the battery finding of T133's second look into
  `docs/cube-protocol.md`, docs alone; the fix follows.
- **D3-A.** It ships in 0.17: the plan's commits go onto `maint/0.17` and
  are merged up into `main`; the pull request targets `maint/0.17`.
- **D4-A.** Time counts only while the server sees the Cube.
  A gap is the server down, or a lost Cube gone over a minute.
  At a gap's start the rules are applied up to then and stop;
  at its end a flag that is on needs 15 seen minutes to make a device low,
  one that is off a seen hour to make a low one ok,
  and a decalcification or long valve move inside the gap does not count.
  The level shown stays as it was.

Beyond the gate, from the owner's question about the downtime: the rebuild
also restores each logged level line as the level the live server had.
The live server decided it while it watched; a replay of the state lines
alone cannot see the quiet time between two lines, in which a flag held
on is still on, and so cannot tell a held flag from a gap.

## Analysis

From T133's second look at breno's store (2026-12-08, read-only,
`ssh pi@pi.breno.caleon.ch`), and the code on `maint/0.17`.

**The rebuild drops a low.**
`rebuildBattery` (`internal/server/battery.go`) replays the last 8 days'
state lines through `Tracker.Report` with no clock between them, then one
`Tick` at the start. A flag held 15 minutes makes a device low only through
`evaluate`, which live comes from the minute's `Tick`; at the replayed line
that clears the flag, `Report` turns the flag off before it evaluates.
So an episode of 15 minutes or more that has ended is never low in the
replay. Only the `battery` lines of new batteries marked are replayed.
A scratch test of today's tracker, through a build overlay, gives low live
and weak rebuilt for the lines below.

**On breno, 2026-11-18 (.21, room 1, RT b), UTC:**

| Time | Line |
|------|------|
| 11:02 | flag on |
| 11:17 | battery weak → low (live, the minute's tick) |
| 11:22 | flag off |
| 12:02 | flag on |
| 12:10 | server start (an update) |
| 12:17 | battery weak → low, again |
| 19:02–19:32 | flag on 30 min |
| 19:59 | server start |
| 20:17 | battery weak → low, again |

The restarts on 11-19 and 11-23, while flags were steady, brought no repeat:
the final `Tick` then found the flag on long enough.

**What each repeat costs:** `battery_low` is sent at once at every change to
low (`internal/notify/rules.go`, "once per change of level"), so a second
push notification; a second low alert in the log, which only an ok settles
(`logalerts.go`); and weak instead of low for up to 15 minutes.
breno started 62 times in a month.

**The mirror case:** a low device whose flag stayed off over an hour, live
ok, then on again, live weak, is rebuilt low: at the replayed flag `Report`
turns the flag on before it evaluates the hour.

**Gaps.** The connection line marks them (`connectedSummary`,
`internal/server/logdiff.go`): `cause` `start` after a server start, `loss`
with `down_for_s` after a lost Cube, `reconnect` for one the server asked for,
which is no gap. A held connection emits `EventDisconnected` at its start and
`EventConnected` with `held` at its end (`internal/cubelan/hold.go`).
On breno this month: 61 starts, 60 of them right after a `server_stopping`
line, the longest gaps 13 and 22 minutes; 50 lost Cubes, most for 2 s,
11 for over 15 minutes, up to 43 (the Cube lockout after a link drop);
about 1 100 asked reconnects per Cube.
Today a gap counts as seen with the last flag before it: a low device last
seen off is ok an hour into the gap, then weak and low again, another
notification; a weak one whose decalcification hour falls in the gap is ok
without it.

**A battery's last days**, the owner's Cubes, 2026-11-11 to 2026-12-08,
Cube firmware 1.1.3, the flag's episodes by start and length:

| Cube, device | Flag |
|--------------|------|
| .21 room 1, RT a | about once a day, 2–4 min, from 11-11; on 11-17 hourly at :03–:07 for 2, 2, 8, 14, 26 and 52 min; on from 11-17 14:03 for 6.1 days |
| .21 room 1, RT b | once on 11-14; hourly at :02–:04 from 11-17 11:04 for 40 hours, 2 min growing to 54; on from 11-19 02:02 for 4.6 days |
| .21 room 1, WT | on from 11-14 01:49 with no flicker before, 9.6 days |
| .25 room 4, RT | 26 times in 11 days, 1–4 min, at no fixed minute, valve mostly at 100 %; none since 11-22 |

The three devices of .21's room 1 cleared within 17 minutes on 11-23, as new
batteries do. Massimo's low came 2 and 15 hours before the two RTs' flags
stayed. In the hourly phase the valves stood at 0 to 7 %.

## Implementation Plan

Rules for the run, for whoever builds it:
no local tests (CI runs the suites); what compiles or lints runs here:
`make ui`, `gofmt -l .`, `go vet` for linux, windows and darwin,
`GUIDELINES/shared/tools/check`, `commit-msg.sh`, `changelog.sh check --staged`,
at `nice -n 10`. Every block brings its docs and, for shipped code, its
CHANGELOG fragment under `CHANGELOG.d/`.

### Block 1: The docs

1. `docs/cube-protocol.md`, the battery flag's bullets: in place of
   "No device was seen going from flickering to steady in those days; in
   February five devices had it steady for 4 to 7 days, until new batteries.":

   > - From flickering to steady, on the owner's Cubes from 2026-11-11 to
   >   2026-12-08 (Cube firmware 1.1.3): two radiator thermostats of one room
   >   flickered for a few minutes about once a day, then, for their last 7
   >   and 40 hours, every hour at the same minute (:02 to :07), each time
   >   longer, from 2 minutes to 52 and 54, their valves closed; the next one
   >   stayed on.
   >   That was at least 5.7 and 4.6 days after their first flicker; they
   >   stayed on 6.1 and 4.6 days, until new batteries.
   >   A third flickered 26 times in 11 days, never longer than 4 minutes and
   >   at no fixed minute, mostly with its valve open, and has not shown it
   >   since 2026-11-22.
   >   In February five devices had it steady for 4 to 7 days, until new
   >   batteries.

2. The bullet on Massimo's levels gains: "On those two, low came 2 and 15
   hours before the flag stayed."

- **Verification:** `GUIDELINES/shared/tools/check`; no CHANGELOG fragment
  (`docs/**` is not shipped).

### Block 2: The rebuild

1. `internal/battery`, `Tracker.Report`: first `evaluate` the device at the
   report's time against its state before the report, then take the report,
   then `evaluate` again; all changes returned in order.
   Live, the minute's `Tick` has mostly made the first a no-op.
2. `Tracker.Restore(dev, level)`: sets a device's level as the log recorded
   it, with no change returned; a device not seen yet is made.
3. `rebuildBattery`: each `battery` line restores its `level`
   (`Restore`), a line of new batteries marked (`cause` `replaced`) as now
   (`Replaced`).
4. The package comment: a battery's last days, the flag hourly and longer
   each time before it stays, besides the valve motor's load.
5. **Tests**, in `internal/battery`: the 11-18 lines replayed without a
   tick give low, as live; the mirror case gives weak; a report that ends
   a held flag makes the device low. In `internal/server`: a log with a low
   line, then the flag off, then a start: the device is low after the
   rebuild, and the next episode of 15 minutes writes no new battery line.
6. **Docs:** `docs/api-v1.md`, "The levels outlive a restart": the server
   reads back its level lines as they were, and the flag's history.
7. `CHANGELOG.d/Fixed/`: a restart keeps a low battery level while the
   flag comes and goes, instead of weak, which sent the low notification
   again.

- **Verification:** as the run's rules above.

### Block 3: The gaps

1. `internal/battery`: `Tracker.Pause(at) []Change` evaluates every device
   at `at` and stops the rules; `Tracker.Resume(at)` starts them again:
   a flag that is on starts its hold at `at`, one that is off its hour at
   `at`, and a weak device's long valve move or decalcification counts
   from `at` (its last flag taken as `at`). A gap of `GapMin`, a minute,
   or less counts as seen: no clock starts again. `Tick` changes nothing
   while paused; a `Report` while paused resumes first. Nothing of the
   level changes at `Resume`.
2. The server, live: the pump pauses the Cube's tracker at
   `EventDisconnected` (a held connection's start included) and resumes it
   at `EventConnected`; a change `Pause` returns is emitted as any other.
3. The rebuild: it reads the Cube's `connected` and `disconnected` lines too;
   a `disconnected` line pauses; a `connected` line with `cause` `start`
   pauses at the line replayed before it, where not paused, and resumes;
   `loss` resumes, a `down_for_s` of 60 or less counting as seen;
   `reconnect` resumes where paused. The rebuild ends paused at its last
   line, in place of the final `Tick`, so that the first connection resumes.
4. **Tests**, in `internal/battery`: a flag on through a gap of two hours is
   low 15 minutes after the resumption, not at it; a low device off before
   a gap stays low until an hour after it; a weak device whose
   decalcification falls in the gap stays weak; a gap of 30 s changes no
   clock; `Tick` while paused changes nothing. In `internal/server`: a
   rebuild over lines with a start and a long loss; a live loss and return
   with the fake Cube.
5. **Docs:** `docs/api-v1.md`, beside the levels: time the server did not
   see (it was down, or the Cube was lost over a minute) does not count;
   after it a flag needs 15 seen minutes to make a device low, an hour off
   to make a low one ok, and a weak one a long valve move or its
   decalcification after it.
6. `CHANGELOG.d/Changed/`: time the server did not see no longer counts
   towards a device's battery level.

- **Verification:** as the run's rules above.

## Proposed commit messages

- `chore(aps): +BatteryReplay v1.0`, onto `maint/0.17`, then
  `merge: maint/0.17 into main, with AP BatteryReplay's registration`.
- Block 1: `docs(protocol): A battery flag flickers hourly and longer before it stays`
- Block 2: `fix(battery): A restart keeps a low battery level as it was`
- Block 3: `feat(battery): Time the server did not see does not count`
- The pull request against `maint/0.17`:
  `merge(BatteryReplay/Blocks-1-3): Battery levels across restarts and gaps`

## Change History

- **v1.0** (2026-12-08): first version, on the owner's
  `PLAN++ BatteryReplay`, with D1-A, D2-A, D3-A and D4-A.
