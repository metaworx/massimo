# ANALYSIS HouseSettings: programmes and settings of the whole house

Date: 2026-12-24 19:58.
Read from the source of the worktree at `origin/main`,
and from the Apartments plan on `origin/feat/apartments`.
No code changed, no server started, no hardware touched.

**Read this first: AP HouseSettings decided differently.**
The plan holds where they differ.
The page is D, the settings page with dropdown badges, which replaces B.
A run stops at 70 %, and locks the settings of the Cube it sends to,
also on the server; each Cube has its own run.
It is built for 0.21, after the all-Cubes page; Apartments follows in 0.22.
The two findings of section 5, the late send and the lost update,
are fixed by AP ConfigWrites.
A silent member's room is not skipped whole:
its week goes device by device, to the silent one too.
Whether a restart keeps a run is the plan's D9, not section 5's "store the run".
The room checks of section 2 have changed since:
a room with a write under way is compared, and its findings only clear.

**Summary**

- The overview costs no radio time:
  the server already holds every device's configuration.
- Writing a whole house is new:
  today only the restore is a server-side bulk write.
- Copy and the House tile loop in the browser and stop when the page closes.
- A whole week for 10 rooms is about 118 % duty at a cautious planning figure,
  about 88 % at the measured average (estimates):
  it must be spread over more than an hour, or cut down to the days that differ.
- Today's configuration write can take back a change sent minutes before (section 5).
- The queue does not protect the user:
  at 95 % it sleeps and everything behind it waits.
- No device has an undo;
  undo is a second run back to the values kept before the first.
- Recommended: one server-side run per Cube, its target a list of rooms,
  built on the restore's plan / hash / run / events shape.

## 1 What exists

### Reading and storing

| File | What |
|------|------|
| `internal/protocol/cube/config.go` (`DecodeConfig`) | decodes the C line, one per device: `ThermostatConfig`, `WallConfig`, `WeekProgram` |
| `internal/cubelan` (snapshot) | the server's copy of the C lines and L entries, in memory |
| `internal/store` | backups, log, server settings; no table of device settings |
| `internal/cubeio/pairing.go` (`RoomConfig`) | the room's value: what more than half share, else the first in the room's order |
| `internal/roomorder` (`Of`, `Dead`) | that order; a device without a valid state is passed over |
| `internal/server/etag.go` (`programOf`, `programOfRoom`) | the programme with writes still pending, and its tag |
| `internal/server/config_api.go` (`getRoomConfig`, `getRoomProgram`, `getDeviceProgram`) | the room and device reads of the API |
| `internal/server/server.go` (`getDevice`) | `GET devices/{rf}`: the device's whole configuration as its C line has it |

- A device's own programme can be read today:
  `GET devices/{rf}/program` answers that device's days (`programOfDevice`),
  under its room's tag (the tag only, not the room's programme).
- The key lock and the display mode of a WT are not in the C line.
  They are in the L entry (`PanelLocked`, `DisplayActual`).
- A WT's C line has no window-open minutes, descaling,
  max valve or valve offset.

### Comparing

| File | What |
|------|------|
| `internal/server/congruence.go` (`findMismatches`, `memberMismatches`) | findings `programme` and `temperatures` per device, logged as `mismatch` |
| `internal/view/mismatch.go` (`Mismatch`) | names the device and the kind, not the day or the values |
| `internal/server/ui/src/rooms/facts.ts`, `Devices.tsx` | the badges |
| `internal/server/repair_api.go` (`buildResend`), `internal/cubeio/repair.go` (`ResendCommands`) | re-sends the room's temperatures and differing days to one device |

- Compared: the programme, comfort, eco, max, min and window-open temperature.
- Not compared: window-open minutes, boost, descaling, valve limits,
  offset, display mode, key lock.
- Not judged: a room with a write under way,
  with fewer than two live RTs and WTs,
  or with a member that has not reported since the Cube's restart.
- Also not judged: rooms in a structure change, hidden devices,
  and the whole Cube during a restore.

### Writing

| Route | Radio |
|-------|-------|
| `PUT rooms/{id}/config` (`setRoomConfig`) | one room wakeup; per RT and WT one temperature radiogram if a temperature field is sent, one valve radiogram if a valve or boost field is sent |
| `PUT rooms/{id}/program` (`setRoomProgram`) | one wakeup, one room-addressed radiogram per day sent, two for a day over 7 switch points |
| `PUT devices/{rf}/config`, `/program` | the same for one device |
| `PUT devices/{rf}/lock` (`setDeviceLock`) | one, at high priority |

- One field costs the same radiogram as all fields of its group.
- WTs take no descaling and no valve limits; they take boost.
- `If-Match` guards programmes only (`checkIfMatch`).
  Configuration writes have no such guard.
- Confirmation (`confirm_config.go`, `followup.go`):
  the C line is re-read after 15 s, 45 s, 1 min 45 s, 3 min 45 s and 5 min 45 s.
  Confirmed only when it shows every field; else `unconfirmed`.

### The page

| File | What |
|------|------|
| `internal/server/ui/src/rooms/Config.tsx` | the room's tabs: Room, Temperatures, Devices, Week programme, Copy |
| `internal/server/ui/src/rooms/configuration.ts` (`sendCopy`) | the writes of the tabs, the copy among them |
| `internal/server/ui/week-program.js` (`<massimo-week-program>`) | the week editor; owns no state, so another page can use it |
| `internal/server/ui/src/rooms/House.tsx` | modes for all or ticked rooms, one request after the other |

### Copy, as it is (`sendCopy`, `CopyTab`)

It copies from this room to ticked rooms of the same Cube, in three groups:
temperatures, week programme, radiator settings.

Its limits for a whole house:

- It runs in the browser, room after room, and stops when the page closes.
- It sends every field of a ticked group and all 7 days,
  also where the target has them.
- It shows no cost before sending.
- It sends no `If-Match` for the target's programme.
- It goes on to the next room after a failure, and reports it.
- It stays on one Cube and has no undo.

### The restore, the nearest thing to a bulk run

`internal/backup/plan.go` (`NewPlan`,
`Plan.Run`) and `internal/server/restore_api.go`.

- It has: a plan of only what differs, a hash of that plan,
  a `before_restore` backup, step events, low priority,
  and a refusal above 80 % current duty (`maxRestoreDutyPct`;
  it does not add the plan's cost, as the repair's `repairRefused` does).
- It counts 1.25 % per radio line (`radioCostPct`),
  an average that includes the wakeup.
- It stops at the first failure,
  writes programmes per device instead of per room,
  keeps its run in memory only, and needs the capability `restore`.

### The queue (`internal/engine/queue.go`)

- One goroutine per Cube.
- At 95 % duty (default) `waitForBudget` sleeps 10 minutes (default) inside `execute`.
  Everything behind it waits, a user's high-priority setpoint too.
- The budget is checked before a command, not between its lines.
- Under 5 free slots the queue waits 5 minutes once, then sends anyway.
- A discarded line ends its command,
  so a room can end with part of its week written.
- Setpoint and lock writes run at high priority.
  Configuration and programme writes run at the same low priority as restore steps.
- A waiting command is replaced by a newer one with the same key (`Enqueue`);
  its caller gets 409 `command_superseded`.
  A room's configuration and programme writes are keyed by room.

## 2 The settings

"Room" means every RT and WT of the room should hold the same value.
Temperatures are 4.5 to 30.5 °C in steps of 0.5 (`EncodeTemp`).

| Setting (field) | On | Belongs to | Range (`validate`) | Written by | Compared today | Bulk |
|---|---|---|---|---|---|---|
| Week programme | RT, WT | room | 1 to 13 points a day, 5 min grid, ends 24:00 | programme, per day | yes | yes: room-addressed, only differing days |
| `comfort_temp` | RT, WT | room | temperature | temperatures | yes | yes |
| `eco_temp` | RT, WT | room | temperature | temperatures | yes | yes |
| `max_setpoint` | RT, WT | room | temperature | temperatures | yes | yes, with a check against min |
| `min_setpoint` | RT, WT | room | temperature | temperatures | yes | yes, with a check against max |
| `window_open_temp` | RT, WT | room | temperature | temperatures | yes | yes |
| `window_open_minutes` | RT | room | 0 to 60, step 5 | temperatures | no | yes; 60 is easy to push everywhere |
| `boost_minutes` | RT, WT | room | 0 to 30 step 5, or 60 | valve | no | yes |
| `boost_valve_pct` | RT, WT | room | 0 to 100, step 5 | valve | no | yes |
| `decalc_day` | RT | room | weekday | valve | no | yes |
| `decalc_hour` | RT | room | 0 to 23 | valve | no | yes |
| `max_valve_pct` | RT | room | 0 to 100 | valve | no | with care: it limits heating |
| `valve_offset_pct` | RT | room | 0 to 100 | valve | no | with care |
| `temp_offset` | RT, WT | device | -3.5 to 3.5, step 0.5 | temperatures | no | no: it corrects one sensor's place |
| `display_actual` | WT | device | setpoint or measured | display mode | no | yes: harmless, WTs only |
| `locked` | RT, WT | device | on or off | lock route, capability `lock` | no | yes: harmless, per device |

- `validate` has no cross-field check: a minimum above the maximum is accepted.
- A temperature write to one device carries all its temperature fields,
  its offset included.
  A bulk write must take each device's own offset (`configLines` does).

Not settings for such a page:

- mode, setpoint and holiday (live state; the House tile sets them);
- names, room membership, links, the room's master, "new batteries";
- the Cube's clock, NTP, time zone and portal,
  and the server's options per Cube.

## 3 What is missing

| Wish | There | Missing |
|------|-------|---------|
| 1 week programme for a whole Cube | room write, Copy | a server-side run, cost shown first, a budget reserve |
| 2 all programmes at once, with divergences | per room and device reads, `mismatch` findings | the page; which day and value diverge |
| 3 copy a room's programme | Copy tab | the same run behind it (above: its limits) |
| 4 settings overview with click-to-set | all values are held | the page; a bulk read; a run; lock for several devices |

A bulk read is a convenience, not a condition.
A page can read `GET devices/{rf}` once per device today,
but that gives the C line without pending writes, and N requests.
One route per Cube would give room values, each device's own values, lock,
display, pending marks and programme tags from one snapshot.

"Green where they agree" needs no room value for single devices:
it compares each device with the listed value.
A room or Cube row is green when all its devices hold that value;
a mixed row needs a third look (half filled, or a count).

## 4 Radio cost

All figures below are estimates, not verified on hardware for a whole-house run.

What was measured, and where it is written:

| Measure | Source |
|---------|--------|
| 100 % duty = about 36 s of air time in the last 60 minutes | `docs/cube-protocol.md` |
| about 1.25 % per write with its wakeup, average of 8 writes (2026-11-05) | `docs/reports/write-test-2026-11-05.md` |
| wakeup 0 to 3 points; a radiogram inside its window of about a minute 0 to 1 | `docs/cube-protocol.md` |
| a radiogram to a sleeping device 8 to 11 points | `docs/cube-protocol.md` |
| +3 % for one temperature or valve write, +8 % for one programme day (2026-11-04) | `docs/cube-protocol.md` |
| 50 memory slots, one held per radiogram until it is acknowledged | `docs/cube-protocol.md` |
| a room-addressed setpoint costs the same however many members | `docs/cube-protocol.md` |

Under 5 free slots the queue waits 5 minutes once, then sends anyway.

Slots for a room-addressed programme day with several members are not measured.
Link radiograms with the room flag took about one slot per member
(`docs/cube-protocol.md`).
At that rate seven days to 4 members could take 28 of the 50.

Formulas, per case with W wakeups and R radiograms:

| Column | Formula | Meaning |
|--------|---------|---------|
| low | W + 0.5 R | every device hears the wakeup, cheap radiograms |
| planning | 3 W + 1.25 R | the figure to show before a run |
| poor | 3 W + 8 R | devices miss the wakeup; 11 per radiogram would be worse still |

The planning figure is deliberately high: the 1.25 % already contains a wakeup.
At the measured average the whole week for 10 rooms is about 88 %.
Another reading, two wakeups and three programme telegrams for 3 % (2026-11-15),
is far below it;
single readings of 8, 17 and 59 points for one radiogram are far above it.

The planning figure may be low for programme days:
the single +8 % reading is near "poor".

One room:

| Case | W | R | low | planning | poor |
|------|---|---|-----|----------|------|
| whole week | 1 | 7 | 4.5 | 12 | 59 |
| one day | 1 | 1 | 1.5 | 4 | 11 |
| one temperature, 2 RTs and 1 WT | 1 | 3 | 2.5 | 7 | 27 |

Example house: 10 rooms, 12 RTs and 2 WTs, no day over 7 switch points,
one command per room.

| Case | W | R | low | planning | poor |
|------|---|---|-----|----------|------|
| whole week everywhere | 10 | 70 | 45 | 118 | 590 |
| one changed day everywhere | 10 | 10 | 15 | 43 | 110 |
| one temperature everywhere | 10 | 14 | 17 | 48 | 142 |
| one boost value everywhere | 10 | 14 | 17 | 48 | 142 |
| one valve limit everywhere (RTs only) | 10 | 12 | 16 | 45 | 126 |
| everything (week, temperatures, valve) | 10 | 98 | 59 | 153 | 814 |
| key lock on every device | 14 | 14 | 21 | 60 | 154 |

- With three commands per room, as the API does today,
  "everything" has 30 wakeups: 79 / 213 / 874.
- A day over 7 switch points adds one radiogram per such day and room.

Consequences:

- The whole week for 10 rooms does not fit into one hour's budget with a reserve.
  With a ceiling of 70 %,
  about 5 rooms go in the first hour at the planning figure,
  but only when the hour starts near 0 % duty.
  The rest follow once that air time is older than 60 minutes.
  At the poor figure it is about one room an hour.
- Sending only the days that differ is the largest saving.
- Duration while budget lasts:
  sending is assumed to take under a minute per room.
  Confirmation takes 15 s to about 6 minutes, and rooms overlap.
- Past the ceiling, budget returns only as older air time leaves the last 60 minutes.
  There is no reset on the hour.
- The Cube spends budget on its own retries to devices that do not answer,
  so the run must read the budget, not count it.
- Each Cube has its own budget and queue: two Cubes run side by side.
- Every wakeup and radiogram also costs device battery.
  Not measured.

## 5 Risks of a bulk write, and the answer to each

| Risk | What happens | Answer |
|------|--------------|--------|
| Silent member in a room | the Cube discards room commands (`codeCommandDiscardedNoState`) | name it in the plan; skip the room's programme (room-addressed); temperatures and valve settings go per device and can still be sent |
| Lost update: two configuration changes within minutes | the second radiogram carries the old value and takes the first back (below) | keep pending configuration values as `programOf` does; collect the presses into one write per device |
| Communication error | the queue resets it and retries once | report it if it stays |
| Out-of-date or weak-battery device | the write may never be confirmed | warn in the plan; show `unconfirmed` per device |
| Discarded line | the command ends; a week can be half written | mark the room "partial"; retry only the days missing |
| One room fails | the restore would stop there | continue; list failures; offer "retry failed" |
| Page closed | a browser loop stops | the run is on the server; the page only watches |
| Server restarted | an in-memory run is lost | store the run; compare with the C lines before sending again |
| Someone writes meanwhile | the run overwrites a newer value | recompute each room before sending; compare values and programme tag with the plan's; skip and report a changed room |
| Same key as a user's write | the newer replaces the waiting one, whose caller gets 409 `command_superseded` | the run's commands have keys of their own, or none |
| User's setpoints blocked | the queue sleeps at 95 % | the run waits outside the queue and stops at its own ceiling; one command in the queue at a time |
| Wrong value in every room | 60 min window-open, max valve 0, minimum above maximum | plan lists old and new per room; confirm; cross-field check; typed confirmation for a whole Cube |
| Offset copied by mistake | each room's sensor correction is lost | never bulk-copy offsets |
| WT and RT fields differ | a WT has no valve limits or window-open minutes | skip per field, and say so in the plan |
| `unconfirmed` read as failed | a needless retry costs budget | show it as its own state; a later C line can confirm it |
| Battery | every write wakes devices | send differences only |

### Two findings in today's code

Read from the source, not reproduced.

**Late send.**
`setRoomConfig` does not withdraw its command when its 5 minutes end or the client leaves.
The client gets 502 `command_timed_out`, and the command can still go out later,
without re-read or confirmation.
Setpoint and lock writes wait the same way (2 minutes).
`Writer.Do` (programmes,
one device's configuration) withdraws a waiting command,
but not the one the queue is holding.
`maint/0.17` and `maint/0.18` have the same code.

**Lost update.**
`configLines` merges the changed fields into the snapshot's C line,
which changes only once the device acknowledged (1 to 4 minutes).
Comfort, then eco sent within that time:
the second radiogram carries the old comfort and takes the first change back.
`programOf` counts pending programmes only; configurations have nothing like it.
This is the main risk of click-to-set.
`maint/0.17` and `maint/0.18` have the same `configLines`.

### Undo

There is no undo on a device.

- Before a run, keep the Cube's configuration as a backup, as the restore does.
- A reason of its own (`before_bulk`) needs a migration:
  `backups.reason` has a CHECK constraint.
  Reusing `before_restore` with a note needs none.
- Without a store there is no backup, and so no undo.
- Undo is a new run back to those values.
  It touches only what the run changed and what still holds the run's value,
  so the run has to record both.
  It writes unconfirmed devices back too: they may have taken the value.
- It is not the restore, which needs `restore` and writes the whole difference.
- Automatic backups fire 60 minutes after the last change,
  120 at the latest (defaults).
  A long run gets a backup of a half-written Cube,
  so the run's own backup must be marked as the one to go back to.
- It costs the radio about the same again.

## 6 A run on the server

Proposed, per Cube:

1. **Target**:
   a list of rooms (and devices for per-device settings), never "the Cube".
2. **Source**:
   values typed on the page, or a source room (the copy).
3. **Plan**:
   differences only, from the snapshot with pending writes counted,
   with old and new values, the cost, the current budget, warnings, and a hash.
   `programOf` does this for programmes; for configuration it must be built.
4. **Start**:
   refused when the plan has changed; takes the backup first.
5. **Order**:
   one command per room, programmes room-addressed, one in the queue at a time,
   so that a user's write gets in between.
6. **Budget**:
   before each room, current duty plus that room's cost must stay under a
   ceiling well below 95 %, for example 70 %, and enough slots must be free.
   Else the run waits and reads the budget through a reconnect (`Command.Reconnect`):
   the figure changes only with a reply or a new greeting.
7. **Failures**:
   continue; per room and device: sent, confirmed, unconfirmed, failed, skipped.
8. **Control**:
   cancel, retry failed, undo.
   The run's commands set `Wanted`, so that a cancel drops one that is held.
9. **Events**:
   a step event per room, naming the room,
   so that a filtered stream can pass it.
10. **Right**:
    `configure`; `lock` for locks.
    Not `restore`.

- The restore holds the structure lock and pauses the mismatch checks
  and automatic backups.
  A run that may last an hour or more must not do that for the whole Cube:
  it takes the lock per room only, and builds that room's lines again under it.
- A run and a restore refuse each other.
- The automatic update must see a waiting run as busy (`radioBusy`).
- A room write of `window_open_minutes` also sends a radiogram to each WT,
  which does not store it: the run skips WTs there.
- Copy moves onto the same run, so there is one implementation,
  and it gains cost, plan, continuation and undo.
- Recommendation: build this rather than extend the browser loop.
  A browser loop cannot wait an hour for budget,
  and cannot survive a closed page.

## 7 Apartments

As the plan on `origin/feat/apartments` has it
(`GUIDELINES/wip/2026-12-02_20-16_AP_Apartments_apartments_scopes_guests.md`):

- An apartment gathers rooms from any Cube, and is the access group (D3-B).
- A room may be in two apartments:
  `apartment_rooms` is unique per pair only, and Block 12 tests that case.
- A scoped user reaches rooms only through `/api/v1/apartments/{id}/…`;
  every `/cubes` route is closed to it (D59-A).
- There, a room has `config` and `program`;
  a device has `setpoint` and `lock` only.
  The room's `config` route does show each device's offset and a WT's display;
  no route writes a device's own configuration or programme.
- A guest role never holds `configure` (D60-B);
  a scoped resident with another role keeps it (D4-A).
- Cube events are dropped from an apartment's stream (Block 7).

What follows:

- An apartment's run splits by Cube, one run each, shown as one.
- A scoped user sees values, counts and lists of its own rooms only.
  "The whole Cube" does not exist for it,
  and the read route must be filtered the same way.
- A device row is read-only for it, the lock excepted,
  until a device route exists.
- The budget is the Cube's, shared by all apartments on it.
  One apartment's run can exhaust it for all;
  the ceiling must protect the others too.
  Its progress must not name other apartments' rooms.
- A room in two apartments can be written from either;
  the plan shows current values, and the change check of section 5 applies.

Nothing of Apartments reaches `main` before 0.19 is cut.
A run whose target is a list of rooms fits apartments later without a change of shape.

## 8 What to build, in which order

1. **Read**:
   one route with every room's and device's values of a Cube;
   the overview and the programmes page on it, read only.
   No radio, no risk; it also settles the layout on real data.
2. **Run**:
   the server-side plan and run for rooms and programmes; Copy moves onto it.
3. **Write from the page**:
   click-to-set for room settings, then per device (lock, display,
   and a diverging device's repair); undo.
4. **Apartments**:
   the filtered read, a run split by Cube, device routes if wanted,
   once Apartments is on `main`.

## 9 Not verified

- No hardware, no server, no test run: all behaviour is read from the source.
- Every radio figure for more than one room;
  the cost of a room-addressed programme day with several members;
  whether all members of a room take it after one wakeup.
- The memory slots such a day takes with several members.
- How long a whole-house run takes on a real Cube.
- Whether a room-addressed temperature or valve write works;
  today's code writes these per device, and this EVAL assumes that stays.
- Battery cost.
- Reading a WT's week programme: the comment at `wallWeekProgram` in
  `internal/protocol/cube/config.go` says the offset is not verified on hardware.
- What the Apartments branch's code does beyond its plan and migration `0302`.

## 10 The three mockups

Static pages with one set of sample data: 2 Cubes, 9 rooms, 14 RTs and WTs,
one RT that differs from its room on Wednesday and in its comfort temperature.
They were not committed; nothing is sent by them.
All three collect the presses,
show a review with old and new values and the radio cost,
then a simulated run with one device that does not confirm, Retry and Undo.

| | A Week matrix | B Settings by value | C Compare and copy |
|---|---|---|---|
| Shows | rooms by weekday, a differing device under its room | per setting each value, who has it and who not | one room against all others |
| Wish 1, whole house | yes | yes, a press on a Cube | yes, "All rooms" |
| Wish 2, all programmes | best | weak: a tree per programme | only against the source |
| Wish 3, copy | yes, chosen days too | by pressing a room | best: old and new side by side |
| Wish 4, other settings | no | best: every setting | reads and copies them, sets none |
| Worst at | everything but programmes | many rooms: values times rooms chips | a deliberately different room reads as "5 differences" |
| On a phone | one day at a time, or a long week | one setting open at a time | long |

What the mockups taught:

- Presses must be collected, not sent one by one:
  a press on a Cube changes many devices,
  and two quick writes meet the lost update of section 5.
- A room write evens out a device that differs.
  The review must name it.
- The matrix needs arrow-key movement; one tab stop per bar is too many.
- In B, a list of 30 rooms per value will not work as chips;
  it needs only the holders shown, and a picker for the others.

Recommended: B as the page "Settings", A as the page "Week programmes",
C's old and new pairs as the review of "Copy to…",
and one collecting line, one review and one run for both pages.
In B the card "Week programme" then leads to A.

The mockups stop at a reserve of 60 %, section 6 names 70 % as an example:
the figure is to be settled with a trial on hardware.
