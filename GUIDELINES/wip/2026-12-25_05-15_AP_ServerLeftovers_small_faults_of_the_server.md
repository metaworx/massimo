# AP ServerLeftovers v1.5: Small faults of the server

## TL;DR

Six small faults of the server that retired plans left open,
fixed on `maint/0.19` and merged up through `maint/0.20` into `main`.

- added or restored Cube: nobody named → the user who did it
- unreadable store at a stream or ticket: silent refusal → logged, still refused
- unknown log level: stored as info in silence → said
- ring ids on a box without a clock: small → never below a floor
- first report after an automatic reset: judged late and forgotten at a restart
  → judged by its own entry, no claim after a restart
- repair and restore preview: wakeups free → 3 points each;
  what a run is refused for stays as it is
- a setpoint no device ever shows: room checks off until a restart
  → warnings back past the deadline, nothing sent
- `maint/0.17` and `maint/0.18` have all six, and are left

### Blocks

1. Who added a Cube
2. Store errors and unknown levels are said
3. A floor for the ring ids
4. The first report after a reset
5. Wakeups in the previews
6. The room checks return after a deadline
7. A queued room command is dropped for what came since

## Discussion

### Decisions

- **D1-A** (the owner, 2026-12-25).
  The fixes go to `maint/0.19` and upward,
  through `maint/0.20` into `main`;
  `maint/0.17` and `maint/0.18` are left,
  since none of them is a security fix or loses data.
- **D2-A.** `store.AddCube` takes `by` as `UpdateCube` and `RemoveCube` do,
  rather than a field of `store.Cube`:
  one shape for the three writers, and a caller cannot forget it.
  Its cost is one argument at each test's call.
- **D3-A.** The seed of the ring ids has a floor in code
  (the owner, 2026-12-25; no change of the systemd unit).
  The floor is `1 << 50`, about 1.13 × 10^15, microseconds of the year 2005
  (below it, the start's milliseconds are added, Block 3):
  far above any id the store gives (it counts rows from 1),
  below what a set clock seeds (1.77 × 10^15 in 2026),
  so a box with a clock behaves as before,
  and well under 2^53, which JavaScript reads exactly.
- **D5-A** (the owner, 2026-12-25).
  A preview counts 3 points of the duty cycle for a wakeup
  and 1.25 for a radiogram,
  the figure AP HouseSettings uses for its own run,
  in one function both use.
- **D7-A** (the owner, 2026-12-25).
  The room checks leave a room out only while a write to it is pending
  or its re-send runs;
  a write past its deadline no longer holds them off.
  **D8-D narrows this for setpoint writes:**
  the checks look and warn again, but send nothing to the room.
  As first decided, they could send an older setpoint over a newer wish
  to real heating devices (D8, and the Analysis).
  For every other write it is done: AP ConfigWrites v1.4 (#933).

### Decided at the plan gate

The owner, 2026-12-25, PLAN++: the run goes with D4-A, D6-B and D8-D.
The other options are not taken; their cost stays here.

**D4. A first report after a reset that an earlier run sent.**
The log line says "at the device's next report"
only where `next_report` is true.

- **A (taken).** `next_report` is false
  for a reset this run did not send.
  The server cannot know what the device reported while it was stopped,
  and false gives the neutral wording,
  "back N min after the automatic reset", which claims nothing.
- **B** (not taken). Seed the fact from the log's state lines since the reset.
  Cost: a second read of the log at the start, and still a guess,
  since no line exists for a report made while the server was stopped.
- **C** (not taken). Leave it.
  Cost: the line may claim a next report that was not one.

**D6. The new estimate in the previews, and a repair's refusal.**
The 1.25 a radiogram is an average over configuration writes
that each had a wakeup before them (Analysis),
so a sum with 3 a wakeup counts part of the wakeup twice.

- **B (taken).** The preview shows the new figure (D5-A);
  the refusal keeps today's figure, 1.25 a radiogram, and its threshold,
  so no repair that runs today is refused.
  The sum errs high, which suits a preview, and the documents say so.
  Cost: two figures; the refusal's text names the smaller one.
- **A** (not taken). One figure for both.
  Cost: unlinking and re-linking a room of five RTs and WTs
  (55 radiograms, 10 wakeups: 68.75 → 98.75 %) is never run again,
  and a re-link of seven (56 and 7: 70 → 91 %) only up to 3 % duty cycle,
  today up to 24 %; a room of three: unlink and re-link up to 45 %,
  today 63 %. The refusal stands at 95 %.
- **C** (not taken). The preview keeps today's figure in `duty_cost_pct`
  and names beside it the wakeups and a range,
  from that figure to that figure plus 3 a wakeup.
  Cost: a new field and new texts in every language on a released line,
  not the one sum D5-A asked for, and a range that reads as bounds
  while it is none: a radiogram to a sleeping RT was read at 8 to 11.
  B was preferred for that reason:
  no reading bounds the cost, so one figure, called high and unmeasured,
  claims less.

**D8. What the room checks may send past an unconfirmed setpoint.**
A write past its deadline may still be on its way or be the newest wish,
and the room checks' idea of the room may be older (Analysis).

- **D (taken).** While a setpoint write to an RT or WT of the room
  is open past its deadline, the checks report (`disagree`, `drift`)
  and send nothing; no other late write holds them (so since #933).
  No older state goes over a newer wish, and the warnings come back.
  Cost: a room with an RT or WT that never shows a setpoint
  is warned of, not healed, until that write is shown or replaced by one
  that is; today nothing at all is said.
  A state held for a newcomer may run out in that time.
- **A** (not taken). Send past it only what the newest unshown write asked for,
  for a day, with a disagreement's wait started again.
  Cost: a newer write one device showed, or a turn of the wheel,
  is overruled; a proxy client's room write is undone a day later;
  more code, a comparison and a clock.
- **B** (not taken). D7-A alone. Cost: the same, without the day,
  and also an older state sent over a write still queued in the Cube.
- **C** (not taken). Keep today's pause for a setpoint.
  Cost: the fault stays;
  one silent device keeps its room without any warning until a restart.

### Decided after v1.1

The owner, 2026-12-25, "ServerLeftovers.D9: A": Block 6 is built as decided.
The room checks report a room whose setpoint write is open
past its deadline and send nothing to it,
and the room may carry the checks' warning beside the `unconfirmed` one.
The other options are not taken; their cost stays here.

**D9. A late setpoint's room after AP ConfigWrites v1.4.**
Its D8-A, merged after this plan's facts were first read (#933),
lets the checks run past every late write but a setpoint,
and keeps that one holding them off:
"since it has a re-send and a report of its own,
and the checks would report the room a second time".
D7-A with D8-D says the opposite for the report.

- **A (taken).** Block 6 as decided: report and send nothing.
  The second line says another thing, that the room's RTs and WTs differ,
  or that one does not follow its programme.
  Cost: a room may get the `disagree` warning beside the `unconfirmed` one.
- **B** (not taken). Report drift alone while a setpoint is late, no disagreement.
  Cost: a disagreement from another cause is not reported meanwhile.
- **C** (not taken). Keep the setpoint's pause as #933 has it, and build from Block 6
  only the dropped older send (`Wanted`).
  Cost: a room with a deaf RT or WT keeps having no warning of either kind
  until a restart.

### Decided after v1.2

The owner, 2026-12-25, "ServerLeftovers.D10 A" and "ServerLeftovers.D11 A".
The independent review of Block 6's pull request (#967) found orderings
in which a room command of the server's goes to the radio
after something newer.

**D10. The orderings that stay open
while the checks' command waits in the queue.**

- **A (taken).** A block of their own, Block 7, on `maint/0.19`,
  with its own independent review; kept out of #967.
- **B** (not taken). Into #967.
  Cost: a second review of #967,
  with the proxy package changed in the same step.
- **C** (not taken). Leave them and let the documents say so.
  Cost: an older state can follow a newer wish to real heating devices.

**D11. Late setpoints the server forgets**,
at a restart and past the cap of remembered writes.

- **A (taken).** A plan of its own, not this run:
  it needs a rule for writes replaced without a log line.
- **B** (not taken). Leave it under "Not in this plan"
  with a roadmap item.
  Cost: the fault has no plan.

### Decided after v1.3

The owner, 2026-12-25, "EXEC ServerLeftovers.D12-A".

**D12. A check that decides between a proxy client's note
and its confirmation.**
Noting the setpoint before it is sent leaves a gap:
a check that decides after the note,
once the write has left the queue
but before its confirmation is registered, still sends.
It lasts as long as the command row's write, up to 2 s.

- **A (taken).** Block 7 counts the room as written to
  from the early note until the confirmation is registered,
  as Block 6 counts a re-send under way.
- **B** (not taken). Leave the gap, and name it in the plan
  and `docs/api-v1.md`.
  Cost: an older state can go over a proxy client's newer setpoint.

### Decided after v1.4

The owner, 2026-12-26.

**D13. A proxy client's setpoint that the Cube refuses or never gets,
while a re-send waits.**

- **A (taken).** It still drops the waiting re-send,
  as Block 7 built and merged it (#979).
- **B** (not taken, not built). Take the note back
  where the Cube certainly did not take the write.

### Not in this plan

- `maint/0.17` and `maint/0.18` (D1-A).
- Late configuration, lock and display writes: AP ConfigWrites v1.4 (#933)
  already lets the room checks run past them, from 0.17 on.
- An automatic re-link, a repair of one device,
  and a repair to the room's state.
- A measurement of what a repair really costs:
  the figure of D5-A stays an estimate.
- What a restart forgets: the open writes and the last setpoint,
  so that the checks may then send a majority older than the last write.
  It is so today.
- AP HouseSettings' run: it calls Block 5's function in its own plan.
- The order of the systemd unit against `time-sync.target`,
  and ids that grow across two boots that both start without a clock:
  that needs a number kept on disk.
- The wording and the data of the room's and device's `confirmation`:
  an unconfirmed write is reported as before.
- Late setpoints are forgotten at a restart,
  and the oldest past the cap of remembered writes:
  the room checks may then send to such a room again (D11-A).
  A follow-up plan takes it,
  listed by the next revision of the LeftOpen analysis,
  which the coordinating session writes.

## Analysis

`path:line` is on `maint/0.19` as read again on 2026-12-25.
`maint/0.20` and `main` hold the same code at every place named here;
their differences to `maint/0.19` are in `config_api.go`,
`docs/api-v1.md`, the OpenAPI file, `docs/testing.md` and one comment.
`feat/0.21` was not in `main` yet (#934); it changes some of these files.
Everything here was read, nothing was run.

### Open plans

The plans in `GUIDELINES/wip/` on `main` and on `feat/0.21` were searched
for the names of the code changed here.

- AP Apartments names `admittedNow` and `stillActsFor`
  and will carry a scope through them:
  Block 2 adds log lines only, and its merge is by hand but small.
- AP HouseSettings changes `restore_api.go` and `repair_api.go`
  and needs Block 5's estimate, in a new file, so no file is added twice.
  Its Block 1 (#926) is on `feat/0.21` and estimates no radio cost.
- AP SetpointHistory's Block 2 (#912) is on `feat/0.21`:
  it changes `log.go`, `server.go`, `confirm.go`, `drift.go`, `resend.go`
  and two `AddCube` test calls (`internal/store/setpoints_test.go`).
  Its later blocks edit `resendRoom`, `sendOnceMore` and
  `cubelan/times.go`.
- AP ConfigWrites v1.4 changed Block 6's ground (#933), see there.
- AP NewRoom, AP ServerTrust, AP HeatSource and AP SetpointModes
  change nothing that collides.

### A Cube added or restored

`AddCube` (`internal/store/cubes.go:150-207`) writes `updated_by`
neither in its `INSERT` nor in the `UPDATE` that restores a removed row,
while `UpdateCube` (`:276`) and `RemoveCube` (`:314`) take `by`.
A new row names nobody;
a restored row keeps the user who removed it,
who did not make the last change.
`POST /api/v1/cubes` calls it at `internal/server/cubes_api.go:203` and `:214`,
with the caller at hand (`principalOf(r).userID()`);
the seed of the store (`internal/store/seed.go:96`) is the server itself, 0.
`docs/store.md` already says that a row a user can edit
carries `updated_by`: no document changes.
Lines: `maint/0.17` and `maint/0.18` have the fault.

### An unreadable store at the admission check

`admittedNow` (`internal/server/auth.go:1421-1449`)
answers "not let in" for an error of `TokenAliveAs` or `principalFor`
and writes no line of its own;
`stillActsFor` (`internal/server/onbehalf.go:276-300`) does the same
for `IntegrationOfUser`, `IntegrationIdentityByID`
and the refusal of status 500 that `actingFor` (`:216`) makes of a store error.
An event stream ends with an Info line that does not name the store,
a ticket is refused as an ended token (`auth.go:1596`),
and a push delivery through an integration (`push_api.go:603`) is passed over
with no line.
Refusing is right (fail closed) and stays.
A refusal for a reason of the caller's own
(`errBadToken`, a `forbiddenError`, a row that is not there)
is no error and stays without a line.
`logFailed` (`auth.go:301`) already puts a cancelled request at debug.
With the store down, `admittedNow`'s first step, `authMode`,
logs "api: users not counted" at Error already;
it names the mode, not the refusal.
The new lines do not flood: a stream ends at its first refusal
(`server.go:2748`), so a store that is down gives one line per open stream,
not one per keep-alive; a new ticket needs a request that fails
and is logged today; `admitPush` reads the token first
and returns with its own line. No limiter is needed.
Lines: `maint/0.17` and `maint/0.18` have the fault
(0.17 has `stillAdmitted` in another form).

### An unknown level name

`store.ParseLevel` answers `0, false` for a name it does not know,
and 0 is info.
`eventLine` (`internal/server/eventline.go:197`),
`storedEvent` (`log.go:62`), `filterEvents` (`log.go:452`)
and `belowWarn` (`logalerts.go:348`) drop the `false`.
Levels are literals of the server's own code,
so only a misspelt one meets this: it would be kept as info,
left out of the alerts, and nobody would know.
Every live event passes `eventLine` before it is stored or kept in the ring
(`server.go:983-985`, `:1006-1012`, `:1450-1452`, `backups_api.go:158`),
so one check there covers the four;
`belowWarn` reads names made by `LevelName` from the store's number.
Lines: `maint/0.17` and `maint/0.18` have the fault.

### Ring ids without a clock

The ids of the lines kept in memory start at
`s.started.UnixMicro()` (`internal/server/server.go:1072`),
"far above the store's" (`logRing`, `log.go`; `docs/api-v1.md:7564`).
A box without a clock chip that starts before its clock is set
starts near 1970: after 40 seconds the seed is 4 × 10^7,
a number the store's ids reach.
A client's cursor from such a ring is then not beyond the store's newest id
once the Cube has its row: it gets no `409`
and skips lines in silence.
With the floor the cursor is beyond, and the client reads again, as documented.
The fix must keep: ids grow within a run;
a set clock's seed is unchanged;
and a restart of `serve` within one boot, the clock still unset,
seeds higher than the run before, as it does today.
A fixed floor alone would lose that: both runs would start at the same id,
and an old cursor inside the new run would skip lines.
So the start's milliseconds since 1970 are added to the floor,
at most 1.13 × 10^12 (the floor's own year, 2005),
which stays far below a set clock's seed (1.77 × 10^15 µs).
Within a boot the next run's seed is higher
as long as a run takes fewer than one line a millisecond.
Only two boots that both start without a clock may still overlap.
Lines: `maint/0.17` and `maint/0.18` have the fault.

### The first report after an automatic reset

`watchErrors` (`internal/server/errorwatch.go:223-308`) is called for a state
event, but reads the entry, its flags and its time of change
from the snapshot as it is now (`:228-238`),
and its "was the device heard" from changes the pump built from that snapshot
too (`server.go:1417-1424`).
When the pump lags, an event raised by a report from before the Cube's answer
to the `r:` is judged with a newer entry:
it passes the test `times.Changed.After(a.entry)`,
is noted as the first report after the reset (`:293-296`),
and the real first report is not.
A second case: after a restart, `reported` (`:106`, memory alone) is empty,
while the reset itself is read back from the log (`seedResets`,
`autoreset.go`),
so the first report handled counts as the first after the reset,
though the device may have reported before the restart.

The entry's own data also stays right where the client drops
the oldest event from a full channel (`cubelan/client.go`, `emit`).

The effect in both is one field of one line, `next_report`,
and so the wording in the log; the warning, its alert and the hold are right.

The fix: the state event carries the entry that raised it
(the entry before, the entry, and when it changed),
and the watch judges flags, report and time from that,
in the order the entries came.
Two things it must not break:

- The seed takes the snapshot, which may be newer than events still queued;
  the watch therefore keeps, per device, the time of the newest entry it read,
  and passes over an older one.
- A reset this run sent has its answer in `errWatch.answers`,
  set before `resets.done` (`autoreset.go:165-167`);
  a reset without one is from an earlier run.
  That is the test D4-A needs: nothing has to be seeded.

`autoReset` and the stream's `changes` are not touched.
Lines: `maint/0.17` and `maint/0.18` have the fault.

### Wakeups in a preview's cost

`radioCostPct = 1.25` (`internal/server/restore_api.go:46-48`)
is multiplied by the radiograms alone:
in `planView` (`restore_api.go:450`) and in `repairView`
(`repair_api.go:297`), which counts the wakeups (`:276-281`)
and shows them but gives them no cost.
The same figure decides a repair's refusal (`repairRefused`, `:331`).
A wakeup is radio time.

What the figure is and is not.
The 1.25 comes from `docs/reports/write-test-2026-11-05.md`, "Duty cycle":
4 % before and 14 % after eight configuration writes to one RT,
in whole percent, repeated in `docs/cube-protocol.md`
("about 1.25 % duty cycle per radio configuration write").
The server of that test sent a room wakeup before each configuration write
(tag `v0.2.0-alpha.1`, `config_api.go`, `Wakeup`;
`docs/cube-protocol.md`, "each after a `z:` room wakeup"),
so the average has the wakeup in it.
Other readings in `docs/cube-protocol.md`: a wakeup about 3 points
and a radiogram to a sleeping device 8 to 11 (one series);
a wakeup 0 to 3 points and a radiogram sent plain 0 (later moves);
+3 % for a 0x11 or 0x12 write and +8 % for a day of 0x10 (2026-11-04).
So `3 × wakeups + 1.25 × radiograms` counts a wakeup twice against the series
the 1.25 comes from, and may still be far too low for sleeping devices.
It is a deliberately high estimate to judge a preview by,
not a measurement of a repair or a restore; no such cost is recorded.

What the refusal would do with it (`repairRefused`: the present duty cycle
plus the cost must stay below 95):

| Repair | Cost today → new | Runs today up to | With the new figure up to |
|---|---|---|---|
| re-link, the documented room of 3 | 17.5 → 26.5 | 77 % | 68 % |
| unlink and re-link, that room | 31.25 → 49.25 | 63 % | 45 % |
| unlink and re-link, 5 RTs and WTs | 68.75 → 98.75 | 26 % | never |
| re-link, 7 RTs and WTs | 70 → 91 | 24 % | 3 % |

A restore's own refusal reads the present duty cycle alone, not the estimate.
The documented "about 8 % for a move" is a measured figure and stays,
though a placement's preview shows another number.

Lines: `maint/0.17` and `maint/0.18` have the fault.
AP HouseSettings is on `main` and `feat/0.21`, not on `maint/0.19`;
its planned `3 × wakeups + 1.25 × radiograms` is the same formula.

### The room checks behind a write nobody shows

`roomLeftOut` (`internal/server/drift.go:748-766`) adds `leftOutConfirming`
while `rt.roomConfirming(room)` is true (`:762`; `confirm.go:682-697`):
a write to a visible RT or WT of the room is open,
and it is pending, or it is a setpoint.
A setpoint past its deadline stays open, marked `late`,
until its devices show it, a newer setpoint replaces it,
the device is deleted or `serve` restarts.
So one deaf device still keeps its room out of the checks:
no disagreement and no programme drift is reported or healed.
The other writes were mended by AP ConfigWrites v1.4, Block 6 (#933),
which kept the setpoint on purpose (its D8-A, quoted in D9).

**Checked against AP ConfigWrites.**

- Its D3-A: a write reported not confirmed no longer counts as on its way
  for the next configuration write.
- Its D5-A: what a copy or a repair sent is not reported.
  That stays; those writes are no confirmation writes.
  The comment of `sentNote` (`confirm_config.go:205`) still says
  that any write not confirmed pauses the room checks.
- Its D8-A: kept for the settings, programmes, locks and displays;
  its tests (`drift_pause_test.go`) stay green.
  For the setpoint D7-A and D8-D change it (D9).

**Which state ends the pause.**
Not the confirmation's `state`: `mergeConfirmation` answers `unconfirmed`
as soon as one write is late, also while a second one is pending.
The pause ends when no open write to a visible RT or WT of the room
has `late == false`, and no re-send of the room is under way.

**The re-send's gaps.**
A room setpoint is marked late in `confirmStep`, and its re-send's own write
is registered only after `resendUnconfirmed` (`resend.go`) has read the log,
queued the command and got the Cube's answer.
While it waits or runs in the queue `leftOutQueued` holds;
before and after, nothing does.
So the confirmations note a re-send under way,
from the moment the write is marked late until its own write is registered
or the re-send is given up.

**Why the checks must not send past a late setpoint.**
Only one thing sends: a room's state, one `0x40` room command,
for a disagreement. It carries no configuration, lock or display mode,
so a late write of those is never undone, and holds nothing back.
A setpoint can be undone. RTs and WTs A, B and C, B deaf:

- **A newer device write already shown.** A room write of 22 is taken by A
  and C, then 19 is sent to A and shown; the re-send is rightly dropped
  as `superseded`. Massimo's intended state is still 22, as a device write
  records none, so the check would send 22 over the 19.
  Under D8-D, B's late write is open: the check warns and sends nothing.
- **A change by hand.** As before, but A is turned to 23 at the wheel,
  and the re-send is dropped as `changed`. The check would overrule
  the person some 20 minutes later.
  Under D8-D it sends nothing while B's write is open.
- **A proxy client's room write taken by one member.** 21 is sent and only A
  takes it; no intent is kept for a proxy client, so the majority, 19,
  is the room's state, and sending it undoes the one RT that obeyed.
  B's and C's writes are late setpoint writes: under D8-D nothing is sent.
- **The check's own send waits without a test.** `resendRoom`
  (`drift.go:1036`) queues at low priority with no `Wanted`,
  so a person's write asked for meanwhile runs first and the older state
  follows it. D8-D alone does not close this:
  `Wanted` asks `askedSince` for a setpoint asked for since the check
  looked, and the command is then dropped.

Once every late setpoint is shown or replaced, the room is judged as today.

**Tests that hold the old behaviour** and change with it:
`TestUnconfirmedRoomCommandResent` (`resend_test.go`)
and `TestAutoTemperatureEndsAtSwitchPoint` (`confirm_test.go`),
their comments, and the comment of `confirmWrite.ended` (`confirm.go`).
`TestUnconfirmedRoomCommandResentBehindTheHold`,
`TestUnconfirmedConfigDoesNotPause`, `TestPendingConfigPauses`,
`TestDisagreeStartsAgainOnceTheWriteConfirms`
and `TestRoomChecksWaitForAPendingWrite` stay green.

Lines: `maint/0.17` and `maint/0.18` have the fault.

### What stays open while a room command waits

Read in the code of Block 6's branch,
from the findings of the review of #967.

- **A LAN proxy client's setpoint is noted late.**
  `passthrough` (`internal/proxy/proxy.go`) takes the queue's result,
  then finishes the command row and only then calls `OnWrite`,
  which notes the setpoint.
  With a store, the row is finished after the queue's steps are written,
  for up to 2 s (`proxyCommand`, `internal/server/proxylog.go`),
  so the queue's pause of 200 ms between two commands
  does not reliably cover it.
  The API notes a setpoint before it queues it.
  The re-send in `resend.go` has the same dependency, and has shipped.
- **A turn by hand** made while the checks' command waits
  is not looked at: its `Wanted` asks `askedSince` alone.
  The re-send's `changedSince` looks
  at the members that had shown the write, not at the others.
- **A switch point** that passes while the checks' command waits:
  `sendOnceMore` asks for it at its turn, `resendRoom` does not.

### Not verified

- How long the Cube keeps an unacknowledged room setpoint, and whether
  it sends two queued ones in order: not known from the notes.
  D8-D does not rely on either.
- That no other open write is left pending for ever:
  a configuration write becomes late at the follow-up's last re-read,
  which was read, not run.
- That `Queue.Pending` sees the re-send's command for its whole run:
  it reads the command in flight and those waiting (`engine/pending.go`).

## Implementation Plan

### How the plan runs

The coordinating session runs the plan with one building sub-agent,
one pull request per block from a branch of its own into the block's line,
`maint/0.19` for all seven (the branch never named `maint/*`).
It merges each once it is green and merges upward,
`maint/0.19` into `maint/0.20`, then `maint/0.20` into `main`,
each with a `merge:` commit (the owner, 2026-12-25);
what a merge needs by hand is under each block, "Upward".
Focused tests run locally at `nice -n 10`, the suites on CI.
The commit of this revision rides with Block 1's pull request.
The coordinating session decides the line of each fix,
and asks the session "RELEASES" where it is unsure.
0.17 and 0.18 were checked and are left (D1-A);
each pull request says which lines were checked.
Reviewers are Opus sub-agents, the builder a Sonnet sub-agent.
Every commit cites `AP ServerLeftovers v1.1, Block <n>`, is signed,
and ends with `Assisted-by: claude-code:<model-id>` and no `Co-Authored-By`.
Nothing is sent to a real Cube; tests use the fake Cube.
The blocks do not depend on each other.
No route is added, so `TestOpenAPICoversRoutes` needs nothing new.

### Block 1: Who added a Cube

**Line:** `maint/0.19`; `maint/0.20` and `main` have the fault
and get the fix by the merges; 0.17 and 0.18 have it and are left.

**Change.**

- `internal/store/cubes.go`:
  `AddCube(ctx context.Context, c Cube, by int64)`.
  The restore `UPDATE` sets `updated_by = ?`,
  the `INSERT` names the column `updated_by`, both with `nullID(by)`.
  The doc comment says `by` as `RemoveCube`'s does.
- `internal/server/cubes_api.go`: both calls pass `principalOf(r).userID()`.
- `internal/store/seed.go`: passes 0.
- Every test's call passes 0
  (`git grep 'AddCube('`: in `cmd/`, `internal/serve`, `internal/server`,
  `internal/serverbackup`, `internal/store`, `internal/testkit/storekit`).

**Tests.**

- `TestWritersFillUpdatedBy` (`internal/store/updated_by_test.go`), extended,
  with its `rowOrigin` check:
  a Cube added by anna names anna;
  removed by anna and restored by a second user names the second;
  removed by anna and restored by the server (0) names nobody.
  Without the fix the first two fail.

**Documents:** none (`docs/store.md` already says it).

**CHANGELOG:** `CHANGELOG.d/0.19/Fixed/cube-added-names-who.md`:

    - A Cube added or restored is recorded as changed by the user who did
      it, not by nobody or by whoever removed it.

**Upward:** 0.19 into 0.20 and 0.20 into `main`: nothing by hand,
the callers are the same three.
Once `feat/0.21` is in `main`, its two calls in
`internal/store/setpoints_test.go` get the argument (`go vet` finds them),
in that merge or in #934's, whichever comes second.

**Verification:**

    MASSIMO_ENV_FILE=/dev/null nice -n 10 go test ./internal/store/ \
        -run 'TestWritersFillUpdatedBy|AddCube|Removed' -count=1
    MASSIMO_ENV_FILE=/dev/null nice -n 10 go test ./internal/server/ \
        -run 'AddCube|DeleteAndAdd' -count=1

Then `go test ./tools/helpers/ ./tools/identifiers/`;
`gofmt -l .`; `go vet ./...` for linux, windows and darwin
(which also finds a caller left behind).
The whole suite is CI's.

### Block 2: Store errors and unknown levels are said

**Line:** `maint/0.19`; `maint/0.20` and `main` have the fault
and get the fix by the merges; 0.17 and 0.18 have it and are left.

**Change.**

- `internal/server/auth.go`, `admittedNow`:
  an error of `TokenAliveAs`, and one of `principalFor` that is neither
  `errBadToken` (`errors.Is`) nor a `*forbiddenError` (`errors.As`),
  is logged before the refusal, with
  `logFailed(ctx, s.log, slog.LevelError,
  "api: the caller of a stream or a push not read; it is refused",
  err, "token", <the token's id>)`.
  One small helper writes this line for this block's two functions.
- `internal/server/onbehalf.go`: the struct `onBehalfRefusal` stays,
  so that its 15 literals, all positional, need no change.
  A small helper logs a store error, called in `actingFor`
  before the four refusals of status 500 that follow a read of a user
  (`UserByID`, two) or of a role (`Effective`, two),
  with the refusal's message and the read's `err`
  (none where the row is missing).
  `stillActsFor` logs the errors of `IntegrationOfUser`
  and `IntegrationIdentityByID` with the same helper.
- The push delivery, the ticket's redemption and the keep-alive call these
  two, so they need no line of their own.
- `internal/server/eventline.go`, `eventLine`:
  `level, ok := store.ParseLevel(ev.Level)`;
  where `!ok` and `log != nil`,
  `log.Error("log: an event of an unknown level, kept as info",
  "level", ev.Level, "kind", ev.Kind)`, before the `Enabled` test.
  A comment at `storedEvent`, `filterEvents` and `belowWarn`
  says that an unknown name was said there.

**Tests** (`internal/server`, with `startServer`, `withLog` and `r.log`'s
watch, `docs/testing.md`, "The watcher"):

- `TestAdmissionSaysTheStoreNotRead`:
  a server with users, a principal of one of its tokens,
  the store closed (as the tests of `capabilities_test.go` close it);
  `admittedNow` refuses, and the log gets the new line, matched by its text
  (`authMode`'s own Error comes before it).
  Without the fix the line is missing.
- `TestIntegrationAdmissionSaysTheStoreNotRead`:
  `stillActsFor` on a closed store refuses and says so.
- `TestAdmissionRefusesWithoutALine`:
  a revoked token is refused with no such line.
- `TestUnknownEventLevelIsSaid`:
  an event with level `loud` emitted by the runtime gets the line.
  Without the fix it is missing.

**Documents:** none; no answer and no name changes.

**CHANGELOG:** `CHANGELOG.d/0.19/Fixed/store-not-read-is-logged.md`:

    - A stream, ticket or push refused because the store cannot be read is
      now logged as an error, as is a log line of an unknown level.

**Upward:** nothing by hand; `auth.go`, `onbehalf.go` and `eventline.go`
are the same on all these lines and on `feat/0.21`.

**Verification:**

    MASSIMO_ENV_FILE=/dev/null nice -n 10 go test ./internal/server/ \
        -run 'Admission|UnknownEventLevel|Ticket|StreamAdmit|Push' -count=1

Then the guards; `gofmt -l .`; `go vet` for the three.
The whole suite is CI's.

### Block 3: A floor for the ring ids

**Line:** `maint/0.19`; `maint/0.20` and `main` have the fault
and get the fix by the merges; 0.17 and 0.18 have it and are left.

**Change.**

- `internal/server/log.go`, beside `logRing`:
  `const ringIDFloor int64 = 1 << 50`
  and `func ringSeed(started time.Time) int64`:
  `started.UnixMicro()` where it is at least the floor,
  else `ringIDFloor + max(0, started.UnixMilli())`.
  The comment says why: a box whose clock starts at 1970
  would seed among the store's ids,
  and the milliseconds keep two starts of one boot apart.
  The comment of `logRing` says the same in one clause.
- `internal/server/server.go`: `s.ring.next = ringSeed(s.started)`.

**Tests.**

- `TestRingSeedHasAFloor` (`internal/server`, a new small test file or
  `log_api_test.go`):
  a start 40 s after 1970 seeds the floor plus 40000,
  and a later start a larger seed;
  a start before 1970 seeds the floor;
  a start in 2026 seeds its own microseconds;
  a seed counted from the floor stays under a 2026 start's.
- `TestLogWithoutStore` and the tests of `logafter_test.go` stay green.

**Documents:** `docs/api-v1.md`, the ring's paragraph at
`GET …/log`: the counter "starts at the server's start in microseconds,
and never below 2^50, from which a box whose clock is not set yet counts".

**CHANGELOG:** `CHANGELOG.d/0.19/Fixed/ring-ids-floor.md`:

    - On a box that starts before its clock is set, the ids of the log lines
      kept in memory no longer overlap the stored ones.

**Upward:** nothing by hand expected; `feat/0.21` changes `log.go`
and `server.go` at other places, and not the ring's paragraph.

**Verification:**

    MASSIMO_ENV_FILE=/dev/null nice -n 10 go test ./internal/server/ \
        -run 'RingSeed|LogWithoutStore|LogAfter' -count=1

Then the guards; `gofmt -l .`; `go vet` for the three.
The whole suite is CI's.

### Block 4: The first report after a reset

**Line:** `maint/0.19`; `maint/0.20` and `main` have the fault
and get the fix by the merges; 0.17 and 0.18 have it and are left.

**Change.**

- `internal/cubelan/snapshot.go`:
  `Event` gets `Entry *StateEntry`, set for `EventState` alone:
  `StateEntry{Was *cube.DeviceState; Is cube.DeviceState; At time.Time}`,
  `Was` nil for a device's first entry,
  `Is` the entry as the snapshot keeps it (after `keepTempLocked`),
  `At` the `Changed` that `noteTimesLocked` gave it.
  Each with a doc comment.
- `internal/server/server.go`, the pump: `watchErrors` is handed `e.Entry`
  in place of `ev.Changes`.
- `internal/server/errorwatch.go`:
  - `deviceWatch` gets `at time.Time`, the change of the newest entry read.
  - `watchErrors(ctx, rt, rf, entry *cubelan.StateEntry)`:
    return for a nil entry; flags from `flagsOf(entry.Is)`, not the snapshot;
    an entry with `At` before `d.at` is passed over, else `d.at = entry.At`;
    `report` is `entry.Was != nil` and
    `reported(view.Changes(view.StateOf(*entry.Was), view.StateOf(entry.Is)))`;
    the aftermath test is `!entry.At.After(a.entry)`;
    `next` is true only where an answer for this reset is known (D4-A),
    `report` holds and `d.reported` is not this reset.
  - `seedErrorWatch` sets `d.at` from `snap.Times(rf)`.
  - The head comment says that each entry is judged in its order,
    and that after a restart no report is called the next one.

**Tests** (`internal/server/errorwatch_test.go`, with `startServer`,
`resetsOn`, `testkit.NewClock`, `settleState`, `waitWatch`):

- `TestErrorWatchBack`: the direct call takes a `StateEntry`
  whose `At` is the answer's entry time.
- `TestErrorWatchLateReportLeavesTheNext`:
  after the reset, the fake clears the flag (the snapshot is now newer
  than the answer's entry, and nothing the device reports changed);
  then the test calls `watchErrors` with an entry as old as the answer's
  whose values changed; then the fake sets the flag with a new valve value.
  The warning has `next_report` true.
  Judged by the snapshot, as before the fix, the old call takes the report
  and the field is false.
- `TestErrorWatchNextReportAfterARestart`:
  reset, flag cleared, the store flushed, the server started again
  (`again(r)`), the flag set at a report:
  the warning has `next_report` false. Without the fix it is true.
- `internal/cubelan`: `TestStateEventCarriesItsEntry`:
  two `L` lines give two events, each with its own `Was`, `Is` and `At`.

**Documents:** `docs/api-v1.md`, the log's `error_watch`:
`next_report` "where it was the device's first report after it;
`false` where the server cannot tell, as for a reset sent before a restart".

**CHANGELOG:** `CHANGELOG.d/0.19/Fixed/next-report-after-reset.md`:

    - The log says an error came back "at the device's next report" only
      where it was that report, also with a busy server or after a restart.

**Upward:** nothing by hand expected. `feat/0.21` changes the pump
in `server.go` near the call of `watchErrors`:
keep its lines and pass `e.Entry`.

**Verification:**

    MASSIMO_ENV_FILE=/dev/null nice -n 10 go test ./internal/server/ \
        -run 'ErrorWatch|AutoReset' -count=1
    MASSIMO_ENV_FILE=/dev/null nice -n 10 go test ./internal/cubelan/ \
        -run 'StateEvent|Snapshot|EventCounts' -count=1

Then the guards; `gofmt -l .`; `go vet` for the three.
The whole suite is CI's.

### Block 5: Wakeups in the previews

**Line:** `maint/0.19`; `maint/0.20` and `main` have the fault
and get the fix by the merges; 0.17 and 0.18 have it and are left.

**Change.**

- New `internal/server/radiocost.go`:
  `radioCostPct = 1.25` (moved from `restore_api.go`),
  `wakeupCostPct = 3.0`,
  `radioCostEstimate(wakeups, radiograms int) float64`
  and `wakeupsOf(cmd engine.Command) int`
  (one for `Wakeup`, one for `WakeTarget`).
  The comment says what the figures are and are not (the Analysis),
  and names `docs/cube-protocol.md`.
  Every estimate of radio cost takes these, AP HouseSettings' run too.
- `internal/server/repair_api.go`, `repairView`:
  counts wakeups with `wakeupsOf`,
  and `v.DutyCostPct = radioCostEstimate(v.Wakeups, v.Radiograms)`.
  The field's comment follows.
- `internal/server/repair_api.go`, `repairRefused` (D6-B):
  judges and names `float64(v.Radiograms) * radioCostPct`, as today,
  not `v.DutyCostPct`; the threshold stays. A comment says why.
- `internal/server/restore_api.go`, `planView`:
  sums `wakeupsOf` over the steps and estimates with it.
  No new field. The field's comment follows.

**Tests.**

- `TestRadioCostEstimate`: 3 wakeups and 14 radiograms give 26.5.
- `TestRestorePlan`: one step after a wakeup shows 4.25 (was 1.25).
- `TestRepairRelink` and the other cost checks of `repair_api_test.go`:
  the figure from `radioCostEstimate`; `TestRepairRelink` also as the
  number 26.5. All fail without the fix.
- `TestRepairRefusalLeavesWakeupsOut`: a duty cycle of 70 %,
  the re-link of 14 radiograms and 3 wakeups shows 26.5 and is not refused;
  at 78 % it is refused, and the refusal names 17.5.

**Documents:**

- `docs/api-v1.md`:
  - the restore plan's paragraph: "1.25 % each as measured on hardware"
    becomes 1.25 a radiogram and 3 a wakeup, an estimate that errs high
    and is not measured; its example `1.25` → `4.25`;
  - the repair preview's paragraph, the same, its example `17.5` → `26.5`;
  - its `refused` sentence: the refusal counts 1.25 a radiogram alone;
  - the repair table: a re-link's "about 17.5 %" → about 26.5 %,
    unlink and re-link's "about 31 %" → about 49 % (6 wakeups);
    "about 8 % for a move" is measured and stays.
- `docs/api-v1-openapi.yaml`: the restore plan route's description
  ("(1.25 % each)") and the two `duty_cost_pct` descriptions;
  then `make api-types` writes `internal/server/ui/src/api.d.ts` again.
- `docs/ui.md` and the page's texts need no change.

**CHANGELOG:** `CHANGELOG.d/0.19/Fixed/preview-counts-wakeups.md`:

    - A repair's and a restore's preview count 3 % of the radio budget for
      each wakeup, beside 1.25 % a radiogram.

**Upward:** `docs/api-v1.md` and the OpenAPI file differ on 0.20
at other places; run `make api-types` in each merge and commit
what it writes (`TestGeneratedFileCurrent` holds it).

**Verification:**

    MASSIMO_ENV_FILE=/dev/null nice -n 10 go test ./internal/server/ \
        -run 'RadioCost|Repair|Restore|OpenAPI' -count=1
    go test ./tools/apitypes/

Then the guards; `gofmt -l .`; `go vet` for the three; `make ui-check`.
The whole suite is CI's.

### Block 6: The room checks return after a deadline

**Line:** `maint/0.19`; `maint/0.20` and `main` have the fault
and get the fix by the merges; 0.17 and 0.18 have it and are left.

**Change** (as D7-A, narrowed by D8-D).

- `internal/server/confirm.go`:
  - `confirmations` gets a count of re-sends under way per room.
  - `confirmStep` raises it where it marks a write late that has
    `sent != nil` and is no re-send, under the same lock.
  - `rt.roomConfirming(room)` (#933): no late write counts any more,
    a setpoint neither; a re-send under way counts.
    Its comment follows.
  - `rt.setpointUnshown(room)`, new beside it: true for an open `late`
    `writeSetpoint` on a visible RT or WT of the room,
    a re-send's own included.
  - The comment of `ended` follows.
- `internal/server/resend.go`:
  every path of `resendUnconfirmed` that sends nothing lowers the count;
  the sending path lowers it when `sendOnceMore` returns
  (a `defer` around the goroutine, which covers its own recursion).
- `internal/server/drift.go`:
  - `roomLeftOut` stays as it is, on `rt.roomConfirming`;
    the constant's comment: "a write to it is pending, or its re-send runs".
  - `pause` takes the reasons and the time:
    for `leftOutConfirming`, a disagreement reported and not yet re-sent
    gets `reported = now`.
  - `checkedRoom` carries `rt.setpointUnshown`, and `checkRoom` takes it.
    Where it is true, a reported disagreement gets `reported = now`
    and nothing is sent; `ep.resent` and `d.resent` stay as they are,
    so that ten minutes pass again after the write is shown or replaced.
    The reports and the drift Warns are as before.
  - `resend` carries `decided`, `time.Now()` read before the check's
    snapshot (the clock of `setAt`, not the room checks').
  - `resendRoom` gives its command
    `Wanted: func() bool { return !rt.confirms.askedSince(r.room, decided) }`.
    On `engine.ErrUnwanted` it logs `not_resent`, `superseded`, at info,
    gives the room's day back (and a hold's `resent`), as `giveBack`
    in `resend.go` does, and leaves the disagreement to ask again
    ten minutes later.
  - The head comment and `pause`'s say the new rule.
- `internal/server/confirm_config.go`: `sentNote`'s comment says
  that the checks pause while a write is pending.
- `roomConfirmation` and what the API shows stay as they are.

**Tests** (with `startDrift`, `resendOptions`, `r.check`, `r.checkWhile`,
`r.dueNow`, `r.clock.add`, `r.holdQueue`, `r.queueHeld`,
`SetDeaf` of the fake Cube; `docs/testing.md`, "A write's deadline"):

- `TestUnconfirmedConfigDoesNotPause` and `TestPendingConfigPauses`
  stay green.
- `TestUnconfirmedRoomCommandNotResent/superseded`, extended:
  after `not_resent`, checks ten minutes apart report `differ`
  and send nothing (two radiograms in all, as before).
- `TestRoomChecksLeaveANewerWish`: the same with a turn by hand,
  and a proxy client's room write one member takes:
  reported, nothing sent.
- `TestRoomChecksSendNoOlderState`: room 2's members deaf, one set
  to differ by hand, a `boost` write to the room, its deadline come:
  reported, and nothing sent, also after 25 hours.
- `TestRoomChecksSendOnceTheWriteShows`: the deaf member hears again
  and shows the setpoint; ten minutes later the re-send goes.
- `TestRoomCheckResendSuperseded`: the check's command held by the rig's
  gate, a newer room PUT behind it: only the newer one is sent,
  `not_resent`, `superseded`. Without `Wanted` both go.
- `TestRoomChecksLeftOutWhileTheResendWaits`:
  the re-send held by the gate:
  `checkWhile(2, leftOutQueued|leftOutConfirming)`.
  Without the count the reason is `queued` alone.
- `TestUnconfirmedRoomCommandResent`, changed:
  after `resend_not_confirmed` the checks take the room and report
  `differ` alone. Fails without the fix.
- `TestAutoTemperatureEndsAtSwitchPoint`, changed:
  left out while the write is pending, taken back once it is late;
  that the switch point ends the write is shown by the open writes.

**Documents:** `docs/api-v1.md`:

- "The room checks": "while a write to it is open and while a setpoint
  to it is not confirmed" becomes: while a write to it is pending
  or its re-send is on its way; the sentences on a write not confirmed
  take in the setpoint: while one to an RT or WT of the room is not
  confirmed, the checks report and send nothing.
  A setpoint asked for before the check's own command is sent drops it.
- "Writes confirmed by the devices": past its deadline a write stays
  reported and no longer stops the room checks' reports.

**CHANGELOG:** `CHANGELOG.d/0.19/Fixed/room-checks-after-deadline.md`:

    - The room checks report a room again once a setpoint is past its
      deadline, and never send an older setpoint over a newer one.

**Correction, from the review of #967.**
A disagreement begun while a setpoint was late kept its start,
and `intended` takes a room setpoint of Massimo's
sent at most 15 minutes before that start,
so one from before the late write counted without limit:
with the room set to 22, two members turned to 23 by hand
and the silent one showing 22 hours later,
the checks sent 22 over the 23 two of three showed.
`disagreement` now notes the last check
that found a setpoint late (`unshown`),
and `intended` takes the later of that and the start (`drift.go`).
Test: `TestRoomChecksOldSetpointAfterALateOne`,
which fails without it for the turn by hand
and for the room whose re-send took the day.

**Upward:** 0.19 into 0.20: nothing by hand but `docs/api-v1.md`'s
line numbers. Into `main` with `feat/0.21` in it, by hand:
`resendRoom`'s event lines carry `room: r.room` there,
the new `not_resent` line too, and AP SetpointHistory's later blocks
may have edited `resendRoom` and `sendOnceMore` by then.

**Verification:**

    MASSIMO_ENV_FILE=/dev/null nice -n 10 go test ./internal/server/ \
        -run 'RoomCheck|Disagree|Drift|Unconfirmed|Confirm|SwitchPoint|Resen' \
        -count=1

Then the guards; `gofmt -l .`; `go vet` for the three.
The whole suite is CI's.

### Block 7: A queued room command is dropped for what came since

**Line:** `maint/0.19`, after Block 6 is settled;
`maint/0.20` and `main` get it by the merges.
An independent review of its own (D10-A).

**Change.**

- `internal/proxy/proxy.go`: `Options` gets a call
  made before a client's radio write is queued, with its header,
  beside `OnWrite`.
  The function it returns is called once the write has ended,
  however it ends, after `OnWrite` where that is called.
- `internal/server`: for a `0x40` setpoint the runtime
  counts the room as written to (D12-A), then calls `setpointAsked`,
  as the API does before it queues;
  the function returned ends the count.
  The count is the one of Block 6's re-sends:
  `roomConfirming` holds the checks off while it is raised.
  A write the Cube then refuses only drops a re-send
  or a command of the checks, the safe side.
  `OnWrite` and the confirmation stay as they are.
- `internal/server/drift.go` and `resend.go`:
  a command notes what each member of the room showed
  when it was decided (mode, setpoint, until),
  and its `Wanted` reads what the server has of the room by then:
  a member that shows something else than it did,
  and than what the command sets, drops it (`changed`),
  the check's command (`resendRoom`) as the re-send (`sendOnceMore`,
  also for the members that had not shown the write).
  A member that comes to show what the command sets,
  as one that takes the write late, is no turn against it:
  dropping for it would leave the other members without the wish.
  `resendRoom`'s also drops a temperature in auto
  once a switch point has passed since the decision (`switched`),
  and the next check decides anew.
  It is not rebuilt on the programme as `sendOnceMore` does:
  the check's state is a judgement over the members,
  which the switch point has changed, so the next check judges again,
  and nothing a person asked for is lost by waiting.
  The change the switch point itself brings is no turn by hand.
  A dropped command gives the room's day back, as `notSent` does.
  The checks' own command leaves the next decision 10 minutes later.
  A dropped re-send leaves its late write open:
  the room is then reported and not sent to
  until that write is shown, replaced by a newer setpoint
  or, for a temperature sent in auto, ended by a switch point.
- `docs/api-v1.md`: the sentences of "The room checks" and the log's
  `not_resent` reasons say what holds after this block,
  the proxy clients' writes counting from before they are sent.

**Not closed by this block, and why.**

- A turn by hand the server has not read from the Cube yet.
- A proxy client's write the proxy stopped waiting for
  while the queue was running it: it is not followed up,
  as before this block.
- A window opened, or a structure change's room state,
  while a command waits: the command's `Wanted` does not ask them.
- The microsecond gap between an API write leaving the queue
  and its confirmation being registered.
- The check loop waits for the queue inside one room's send,
  so a later room's command is queued when the one before it has run,
  its decision that much older.
  Its `Wanted` bounds what it can send; the loop stays.
- A proxy client's write that the Cube refused or never got
  still drops a waiting re-send for good (D13-A).
- A vacation or a boost ending, or an older write taking late,
  at the silent member while the re-send waits behind a hold
  drops the re-send.
- An API setpoint sent while a proxy client's command row is written
  loses its confirmation to the proxy client's, registered after it.
- A proxy client's setpoint to room 0 is neither noted nor counted.

**Tests** (the fake Cube's command log;
each shown failing without its part):

- A proxy client's room setpoint through the proxy listener
  while the checks' command waits: noted and counted while it waits,
  and the client's command alone reaches the fake, `superseded`.
- A check run between a proxy client's write and its follow-up
  leaves the room out.
- The same while the re-send waits.
- The count of writes under way is empty after a write taken,
  refused, failed, and ended with its context;
  a client gone mid-write changes nothing: taken and followed up.
- A turn by hand while the checks' command waits: nothing sent, `changed`.
- A turn by hand at a member that had not shown the write,
  while the re-send waits: nothing sent, `changed`.
- A switch point passed while the checks' command waits:
  nothing sent, `switched`, and the room's day free.

**Documents:** `docs/api-v1.md`, as above.

**CHANGELOG:** `CHANGELOG.d/0.19/Fixed/queued-room-command.md`:

    - A room command of the server's that waits in the queue is dropped
      for a newer setpoint, a turn by hand or a switch point.

**Upward:** 0.19 into 0.20: nothing by hand expected.
Into `main` with `feat/0.21` in it, by hand: the new event lines carry
`room: r.room` there.

**Verification:**

    MASSIMO_ENV_FILE=/dev/null nice -n 10 go test -race -count=1 \
        ./internal/proxy/ ./internal/server/ -run '<the block'\''s tests>'

Then the guards; `gofmt -l .`; `go vet` for the three.
The whole suite is CI's.

## Proposed commit message

This revision (it rides with Block 1's pull request):

    chore(aps): ServerLeftovers v1.1, the gate's decisions and 0.20

    The open decisions are taken, the upward path runs through maint/0.20,
    and the room checks' block follows AP ConfigWrites v1.4.

One summary per block:

- `fix(store): A Cube added or restored names who did it`
- `fix(server): A store that cannot be read and an unknown level are said`
- `fix(server/log): A box without a clock numbers its ring above the store`
- `fix(server/errorwatch): Only a reset's first report is called the next one`
- `fix(api): A repair's and a restore's preview count their wakeups`
- `fix(server): A room with a setpoint not confirmed is warned of again`
- `fix(server): A queued room command is dropped for what came since`

## Change History

- v1.5 (2026-12-26): D13-A taken by the owner:
  a proxy client's refused or lost setpoint still drops a waiting re-send,
  as built (#979).
- v1.4 (2026-12-25): D12-A taken by the owner;
  Block 7 counts a proxy client's write under way,
  and states its rules for a turn by hand and a switch point.
  Corrected after the block's review: what it does not close,
  and what follows a dropped re-send.
- v1.3 (2026-12-25): D10-A and D11-A taken by the owner; Block 7 added;
  Block 6 corrected for the old setpoint after a late one,
  found by the review of #967.
- v1.2 (2026-12-25): D9-A taken by the owner; D9-B and D9-C not taken.
- v1.1 (2026-12-25): the gate's D4-A, D6-B and D8-D taken (PLAN++);
  upward through `maint/0.20`, with each block's merge notes;
  Block 6 narrowed to the setpoint after AP ConfigWrites v1.4 (#933),
  and D9 asked.
- v1.0 (2026-12-25): first revision.
  From small items that retired plans left open, checked against the code.
