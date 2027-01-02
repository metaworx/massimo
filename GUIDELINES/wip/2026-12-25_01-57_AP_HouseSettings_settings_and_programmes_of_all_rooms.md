# AP HouseSettings v1.30: Programmes and settings of all rooms

## TL;DR

Two pages show every room's week programme and settings, over all Cubes,
and send what was chosen in one run on the server per Cube.

- one room at a time → **Week programmes** and **Room settings** pages
- choose → review with radio cost → send differences only
- Copy in the browser → a server run that waits for radio budget
- run: at most 70 % of the hour's budget (estimated), abort, retry, undo
- all Cubes: one room at a time over all of them (D21-A)
- run stored: resumes after a restart; an update gets its turn
- settings run ends by itself: 2 h idle, over 24 h away, starter gone
- the Cube being sent to: its settings locked; temperature and mode free
- a Cube's restore is a run too: names, moves one by one, settings, states

Blocks 1 to 9 are in main, for 0.21: the server part, Copy
and the two pages, in ☰ and in a Cube card's ⋯.
Block 10 is for 0.22.
Radio figures are estimates.
On real Cubes the owner tried runs on 2026-12-30 (one Cube, all confirmed)
and 2026-12-31 (five Cubes at once, most rooms not confirmed).
Since then the Cubes take turns (D21-A), single settings writes too (D23-A),
and a Cube that sends nothing on is told (D22-A);
none of it tried on real Cubes yet.
Block 10's server part (10a) is built, D24-A to D27-A taken;
its pages (10b) follow AP HomePage's Block 9.

### Blocks

1. Read all rooms' values of a Cube
2. The run: plan, ceiling, send, confirm, abort
3. The run stored: table, resume, update, safety limits
4. Lock, retry, undo; hardware trial on the owner's go
5. Shared page parts, and the Copy tab on the run
6. Page Week programmes
7. Page Settings
8. A Cube's restore on the run
9. Menu, Cube ⋯ links, app, documents, languages
10. Apartments (0.22)

## Discussion

### Decided by the owner

| Id | Taken |
|----|-------|
| D1-A | Two pages: **Settings** (mockup D) and **Week programmes** (mockup A); old/new pairs (mockup C) review "Copy to…". One selection, one review, one kind of run. |
| D2-A | Choosing collects; a review with the radio cost sends all together. |
| D3-A | A room write evens out a device that differs; the review names it. |
| D4-A | The late send and the lost update first: done, by AP ConfigWrites. |
| D5-A | By release: AppPages and MobileApp Block 1 (Core) in 0.20; this plan, the setpoint history and the all-Cubes page in 0.21; Apartments in 0.22. This plan builds after the all-Cubes page's changes. |
| D6-A | A run locks the settings of the Cubes it is still sending to, for everyone, on the server too. |
| D7-A | Temperature and mode stay usable during a run. |
| D8-A | Each Cube has its own run, with its own abort, retry, undo; in turn since D21-A. |
| D9-B | A run is stored and resumes by itself after a restart: an automatic update might otherwise prevent a change run over night on purpose. So an update does not end a run, and a run does not hold up the update for a night. |
| D10-A | The Copy tab stays; its button opens the review and starts a run. |
| D11-A | A Cube's restore uses the run, as a block of its own in 0.21, after the two pages and before Apartments. Temperature and mode stay immediate (D7-A); repairs and the move of one device stay as they are. |
| D12-C | A restore's failed names step ends the run; a failed move is named and only that device's later steps are skipped; everything else goes on. Today the first failure ends it. |
| D13-A | A restore never ends for waiting on budget or because its starter is gone, since one that stops half-way leaves a mixed Cube; a Cube not reachable for 2 hours, or the server away for over 24 hours, ends it as interrupted, and Retry continues it. |
| D14-A | The server part, Blocks 1 to 4, is built now (taken 2026-12-25). The all-Cubes page is needed from Block 5 on. It narrows D5-A's order. |
| D15-A | Where the page loads one Cube at a time (AP HomePage's Block 6c), **Week programmes** and **Settings** show one Cube, chosen in the head; the selection is kept for every Cube, and Review sends to all of them. The other Cubes' runs are read by `GET` every 10 s, while one is going (taken 2026-12-28). |
| D16-B | `massimo restore` is refused where no server of this computer runs; only `-direct` goes straight to the Cube. The same holds for a Cube the running server does not manage. `-dry-run` sends nothing and is allowed in both cases without `-direct` (taken 2026-12-28). |
| D17-A | `massimo restore` shows the server `MASSIMO_API_TOKEN` of the settings file or the environment, as `massimo store restore` does; none on an open server. Without a key, or with one that may not `restore`, the command ends, says what is missing and names `-direct` (taken 2026-12-28). |
| D18-A | Where the ceiling holds a run, the Cube's budget is read again 2 minutes after the last send, not 10, the wait doubling up to 10 minutes; the cost estimate stays until a second run can be compared (taken 2026-12-30). |
| D19-A | The page Settings is called **Room settings** in ☰, in its heading and in the app, as ☰ also has Cube settings, System settings and Personal settings; its address stays `#roomsettings` (taken 2026-12-31). Where this plan says page Settings, it is that page. |
| D20-C | On Week programmes the filter keeps its rule, rooms with a thermostat that differs from its room, and says so: **Only rooms with a differing thermostat**, and "No thermostat differs from its room."; on Room settings it stays **Only differences** (taken 2026-12-31). |

### Residents (Block 10)

D24-A, D25-A, D26-A and D27-A, the owner, 2027-01-01.

**D24: What does a resident see of the Cube's radio budget?**

- D24-A (taken): the cost of its own change,
  and whether it goes now or waits because the budget is used;
  no figure of the Cube, which would show the neighbours' use.
- D24-B: the duty cycle and the free slots too, as everyone with Cubes.

**D25: Which runs may a resident see, stop, retry and undo?**

- D25-A (taken): it sees the progress of its own rooms, whoever sends;
  it stops, retries and undoes only what it started itself.
- D25-B: also what another resident of the same apartment started.
- D25-C: of others' runs it learns only that its settings are locked.

**D26: What is locked while a resident's run goes on a Cube shared with others?**

- D26-A (taken): the whole Cube's settings, as for any run (D6-A).
  A run of one apartment takes minutes;
  where it waits for budget, neighbours wait too, up to two hours,
  unless who has the Cube stops it.
- D26-B: only the rooms being sent to; a second run still has to wait.
  The lock, the proxy's check and the run's plan all change for it.

**D27: May a resident set a single thermostat's own values there,
the temperature offset and the display among them?**

- D27-A (taken): yes, all that the page has;
  Apartments' plan recommends the same.
- D27-B: a room's values alone.

**D28: What of the radio budget does a resident's or guest's log show?**

D28-C, the owner, 2027-01-02:
D24-A is there to keep it simple, not because they must not know.

- D28-A: no figures; a failure for want of budget is said in words.
- D28-B: duty cycle and free slots on every command, as before.
- D28-C (taken): duty cycle and free slots on failed commands alone.
  Built ahead of the pages (`loggedSummary`, `apartment_scope.go`);
  a command that the Cube first discarded and then took has none.

### Runs on several Cubes at once (2026-12-31)

The owner sent to five Cubes in the same second.

- Three Cubes: ten thermostats were reported with a transmit error
  within 30 seconds, and none of them took the change.
  The five of them on one Cube had all confirmed the day before,
  when that Cube sent alone.
  All Cubes use the same frequency, so the owner takes interference
  as very likely; the log cannot prove it.
- One Cube accepted every command and sent none on:
  32 of its 50 memory slots stayed held at 0 % duty cycle since the evening before.
  After **Reboot the Cube** and a Retry its three rooms confirmed
  within 40 seconds.
- The ceiling of 70 % did not hold: one Cube reached 89 %.
  The run gave it all rooms within 11 seconds,
  before the Cube reported what they cost.

**D21: Do the Cubes send in turn?** D21-A, the owner, 2027-01-01.
It changes D8-A in part: each run keeps its own abort, retry and undo.

- D21-A (taken): one room at a time over all Cubes;
  the next once the last is confirmed, has failed, or after 60 seconds.
- D21-B: one Cube after the other, its rooms as fast as today.
- D21-C: side by side as today; what is not confirmed is retried once,
  alone, after the other Cubes are done.

As built: the turn is the server's (`config_run_turn.go`), not a Cube's.
Runs stand in line by who asked first and ask again for each room,
so the Cubes alternate.
A run that waits for budget, its Cube or an update steps out of the line,
and what it has on the air still counts for the 60 seconds.
The wait is no idle time; `why` is `turn` while another Cube's room is sent.
Restores and single writes: D23.

**D22: What does a run do with a Cube that sends nothing on?**
D22-A, the owner, 2027-01-01.

- D22-A (taken): the review says so and offers **Reboot the Cube**;
  a run that meets it waits and says why.
- D22-B: the review says so; the run sends all the same.

As built: held slots do not prove it,
since a radiogram for a device that does not answer holds one as well.
So the review says "may be stuck" from 10 held slots
at 0 % duty cycle with nothing sent for 15 minutes.
The run sends its first room all the same:
where a greeting at least two minutes later still says 0 % with slots held,
it sends no more (`why` `stuck`) until the slots are free.

**D23: Do the API's other writes take turns too?** D23-A, 2027-01-01;
the owner asked on 2027-01-01 whether D21-A can be a general rule.
A write of the API is answered once the Cube took it, within 2 to 5 minutes.

- D23-A (taken): settings, week programmes and restores take the turn,
  a single write before the runs in line;
  temperature, mode, boost and key lock go at once,
  and the next room waits a few seconds after them.
- D23-B: every write takes the turn, a temperature too.
- D23-C: the runs alone.

As built: a single write waits for other Cubes only, not for its own,
and gives up when its time limit ends, with nothing sent.
A restore takes the turn for each step;
where nobody else waits it goes on as fast as before.
The pause after a temperature on another Cube is 5 seconds.
Moving, pairing and removing devices take no turn.

Also taken: a result says **Finished** only once every room is confirmed,
**Sent** while one is not yet, **Ended** where one failed or was left out;
a **Finished** result leaves the foot by itself after 10 minutes,
the time left on its **Dismiss**, any other stays until dismissed;
the results stand in columns, each with its start (2026-12-31);
a run never takes its Cube above **70 %** of the hour's budget;
each Cube's budget stays in view, its values in columns;
the progress dialog closes and reopens;
aborting returns what was not sent to the selection.

Proposed, and not objected to: on a phone only Cubes with a selection or a run
stay stuck in view; a room without confirmation reads "not confirmed",
never "selected"; a finished result can be dismissed;
a run takes a list of rooms from the start,
and the server filters what a user may see.

### Chosen while building Block 4 (the builder's, for the owner to see)

- A virtual wall thermostat's `temp_method` and `rf_address` stay free:
  the server alone holds them.
- Where the stored run cannot be read, a settings write answers the store's
  error, not `config_locked`: there is no run id to name.
- Retry takes `room_id` or all rooms; Undo takes the whole run.
- `force` now means: sent although the device shows the value, or the Cube
  holds it as written, already.
  It does not pass a later change: a third value is left alone.
  `partial` ends with `confirmed`; what the device showed before the send
  counts only for a value never seen to arrive.
- What the device showed before a send does not count for a value
  that was skipped or discarded; a Retry of a discarded one keeps it,
  as the device may still hold it.
- Limits of the Undo, each shown in its plan before it starts:
  an `unconfirmed` value whose device shows what it showed before the send
  is taken for not arrived;
  a day left in part whose first seven points were kept
  while a later one was changed is taken for the half;
  a value a resume finds confirmed before it was sent is covered,
  also where somebody else set it.
- A Retry of one room marks the other rooms' open values as sent again
  already, so that a restart does not send them.
- A forced value the Cube was not seen to accept is not confirmed by what
  the device shows already: after a cut and after a restart it is sent
  once more.
- A retry sets `restarted`, `resent` and `attempts` back;
  `sent_at` keeps that the run has sent the value, for its Undo.
- Undo sets `force` for a field that was `sending`, `sent`, `unconfirmed`,
  `partial` or `unknown`.
- A field cut off or not yet seen is `unknown` in the new run until its
  device has been read; it is counted in the plan's cost.
- The plan of a Retry or an Undo lists in `changed` what it leaves alone;
  an Undo keeps those fields in its run as `skipped`, so that it says so.
- The sends of the last hour carry over to the Cube's next run,
  a new Send too, for the ceiling.
- After a split for the ceiling, the rest waits its 10 minutes again,
  as before.
- A run that is over is held after a restart, so `GET` shows it.
- The LAN proxy asks for the lock without holding it: a client's line
  passed on at the very moment a run registers goes before the run's first
  command, which then judges by what the device shows.

### Chosen while building Block 5 (the builder's, for the owner to see)

- Days with the same old and the same new week stand as one line ("Mon–Fr"),
  and the present and the new week each on a line of its own.
- **Send** and **Cancel** stay in view over a long review.
- The Copy tab opens the progress, later the result, again
  while the server holds the run; closing the dialog loses nothing.
- **Undo** is asked for every ended run: a room "not sent" after an aborted
  Retry may have got the first send. Where nothing can have arrived
  the server plans nothing, and no button shows.
- A thermostat's key lock and **Re-send the configuration** are held as well
  while the Cube is being sent to.
- Wall thermostats take the boost settings of a Copy, as the server allows;
  a room is left out only where nothing chosen applies to it.
- A value chosen alike for every thermostat of a room is written once,
  for the room.
- What is chosen and not sent belongs to the login name:
  another user in the same tab, or a sign-out, forgets it.
- A chosen device that has left its room is named, left out,
  and can be removed from the choices alone.
- The selection, the head, the budget strip and the foot are built;
  the first page to show them, and their lasting tests, come with Block 6.
- The texts in French, Italian, Dutch and Polish are machine translations.

### Chosen while building Block 6 (the builder's, for the owner to see)

- A day changed in the week editor is chosen for every thermostat of the room;
  only the days that were changed are chosen.
- Each thermostat that loses a week of its own is named in the review;
  **Copy to…** and **Set for all…** say how many.
  Only **Take the room's** is not announced: it was chosen for that one device.
- **Take back** on a thermostat's row drops its own choices,
  on the room's row those of the whole room.
- **Copy to…** copies the week the room will have after sending.
- **Set for all…** sets all seven days for the rooms shown,
  and names the Cubes left out as locked or not read.
  A new week that was not edited needs a second press.
- A choice the thermostat already has is dropped after a read that shows it.
- After a run, its rooms are marked "not read again since the send"
  until a read has answered.
- In windows below 900 px a card per room; the present day is shown first,
  and a finished result is one line while something is chosen.
- The page counts as open work: no automatic reload after an update.
- Left out of the mockup, as the plan does not ask for them:
  "also differs in: comfort 22°", the filters by room and apartment.

### Chosen while building Block 7 (the builder's, for the owner to see)

- The two pages share what is chosen; each has its own filter
  (Cube, Only differences).
- No card is open at first.
- **Only differences** hides the cards with one value,
  unless something is chosen there.
- A room is unfolded where values differ, one is unknown or one is chosen.
- A choice at a device in a room of several is for that device alone.
- Display and key lock have two values;
  the one not in use stands under "Other value".
- "differs" marks the devices without the room's most common value,
  by the values once sent; without a most common value it marks them all.
  An unknown value is called unknown, never different.
- The filter marks who has the value once sent, not who has it now.
- A value on its way, not confirmed or not read again
  is marked on the closed card's badge too.
- A Cube not read yet is named wherever "all" would leave it out.
- Comfort and eco are not held within minimum and maximum,
  as the server does not ask for it.
- Both pages and the review write a value the same way:
  OFF, "measured temperature", the offset with its sign.
- The Cubes stand on both pages in the user's own order of Home's cards.
- A key lock chosen before the right `lock` went is not sent, says so,
  and can only be taken back.
- Left out of the mockup: the line that explains the marks,
  and the filter bar that stays in view on the phone.

### Chosen while building Block 8 (the builder's, for the owner to see)

- An abort does not part a move: where the Cube is gone or its queue holds,
  the restore waits up to 5 minutes to finish it, over a server stop too.
  Then it ends, and the step names the device as in no room (`no_room`).
- A move cut off every time fails after 3 full tries; a Retry starts anew.
- After a cut, a C line that names the new room means the links went through:
  only the list is sent.
- A run never sends to another Cube than its own, also at the same address;
  it waits, and a Retry is refused.
  A Cube configured under another serial is refused at the plan.
- In a room a move touches, only the device moved in may show another state
  than planned; a member's own change keeps the room.
- The clock step fails after 3 unanswered reads, and the restore goes on.
- A later settings run takes the place of a restore's result and its Retry;
  the backup from before stays in the list.
- An accepted step not seen on the device after 10 minutes is `unconfirmed`.
- A restore of the server's users or integrations leaves a Cube's restore going.
- A server of schema 303 ends a stored restore in place of resuming it;
  the newer one then shows it as interrupted, with Retry.
- `counted_pct` says what the run counts with while it waits for budget:
  the Cube's figure and what was sent since its last one.

Settled by default:

- The backup before a run has the reason `before_restore` and the note "settings run":
  no migration.
- A settings run that has sent nothing for 2 hours of server time ends as
  interrupted and unlocks; steady setpoints of others can cause this too.
- A settings run whose server was away for more than 24 hours does not resume:
  the values may no longer be wanted.
- A server restore leaves a run going;
  a copied data directory or snapshot cannot be recognised (`node.id` travels),
  so only the 24 hours and the C lines protect there.
- A settings run acts in its user's name:
  it ends as interrupted where that user, or the API key that started it,
  is gone, disabled or without `configure` (`lock` for key locks).
- Without a writable store, or for a Cube without a row in it,
  a run is held in memory and ends with the server.

### Chosen while building Block 9 (the builder's, for the owner to see)

- In ☰ both pages stand right after the log, above the settings pages.
- In a Cube card's ⋯ they stand after Cube settings and Search again,
  above Move up and Move down.
- Opened from a card, a page shows that Cube's rooms alone,
  and an earlier filter that could hide them is off;
  what was chosen stays.
- A Cube in the address that nobody has is dropped: all Cubes are shown.
  A Cube without a serial number yet is waited for,
  unless another Cube is chosen meanwhile.

### Failed and not confirmed

In a restore, a lost Cube, the budget and the slots mean **wait**.
A step is **failed** when the Cube discards it after the queue's error reset and retry.
A step the Cube accepts and the device does not show is **not confirmed**:
it never ends a run, and counts for the backup reference,
as an accepted command does today (the next backup check reads what was taken).

## Analysis

The evaluation and the radio figures are in
`2026-12-24_19-58_ANALYSIS_HouseSettings_programmes_and_settings_of_the_whole_house.md`.

### The code the run builds on (`internal/server`, `internal/engine`)

`lockStructure`, `lockConfig`, `sendWrite`, `written`, `configLines`,
`programLines`, `configConfirm`, `afterWrite`, `programs.note`, `takeBackup`,
`Command.Wanted` and `.Reconnect`, `Queue.Holding`, `radioBusy`, `nightTick`.
AP ConfigWrites' fixes are in main
(a pending change ends once the device shows a repair's or copy's value).
Today a restore holds `lockStructure` from plan to end,
refuses over 80 % duty, stops at the first failure and lives in memory.

Missing before Blocks 1 to 4 and HomePage's Block 5, and in main since:
a read of a whole Cube, the minimum-maximum check,
a lock against writes during a run, a stream of all Cubes
(`GET /api/v1/events`, each Cube's event with its `cube_serial`).

### Cost, ceiling and slots

- Estimate per command: `3 × wakeups + 1.25 × radiograms` per cent.
  Measured single readings differ widely.
  A week for 10 rooms is about 118 %: more than one hour.
- The run's budget figure is `max(reported duty, duty of the latest H line
  + estimated cost of what the run sent since it)`,
  since the reply to a send can report the duty before its air time.
  On a real Cube (2026-12-30, five rooms' weeks sent) the replies said 28 %,
  the next H line, 9 minutes later, 46 %;
  the estimate had counted about 59 points where the H lines showed about 39.
- Where the ceiling holds the run, a reconnect reads the H line
  2 minutes after the last send, so that no send counts beside it (D18-A);
  the wait doubles up to 10 minutes while the ceiling goes on holding.
- A room is sent only where that figure + its cost ≤ 70.
  A room costing more than 70 is split into commands by device or day.
- It is an estimate: others' setpoints and the Cube's retries can add to it,
  and they use the budget above 70 too.
- Free slots must be at least the need + 5; a room-addressed radiogram counts
  one per member, as `repairPlan.Slots` does.
  Where the slots alone are in the way,
  the budget is read again after 45 s,
  the wait doubling up to 10 minutes while they stay too few.
  A need still above them after that read, or above the Cube's,
  splits the command, once every part fits them.
- A room the ceiling has held for 10 minutes is split
  into what fits under it.
- After a reconnect, sends of the last 2 minutes before the H line
  count too, since it may not show them yet.

### What is sent

- Only what differs from the device's `written` values.
- A week day goes **room-addressed** only where no member of the room is silent
  and every RT and WT ends the run with that day; else to each device.
  Silent is `view.Silent` asked without the hidden filter,
  window contacts included: the Cube discards a room command
  while any member has no state.
- **Per-device settings, week days among them,
  are sent to a silent device too:**
  the Cube's rule is about room commands,
  the analysis (section 5) says they can, and today's room write sends them.
  Untried on hardware; it may end *not confirmed* and holds a slot.
- Temperatures, valve settings, display, key lock: per device.
  A WT takes no window minutes, descaling, maximum valve or valve offset,
  and no radiogram for those alone.
- The offset is per device only.
  Virtual WTs and hidden devices are no targets.
- A room's value is the server's (`roomConfig`, by majority),
  not the mockup's first device.

### Hard cases

- **Cube gone:**
  the run waits; a line cut off in flight is *unknown*,
  whether the Cube took it or not, and judged once its device is read again,
  30 s later at the earliest (the C line; for lock and display the L entry):
  new = confirmed;
  old, or what the device showed right before the send = sent again, once;
  else skipped as changed.
  A later write is assumed only on proof: another value on its way,
  or one shown that is none of new, old and shown before the send.
  A day of two radiograms of which some arrived is sent again whole,
  and is noted as pending only once all its parts were accepted.
- **Mute Cube:**
  only a discard or a value that cannot be encoded fails a room.
  An unanswered command leaves the run waiting, `why` `cube`,
  and pauses it for a minute; a wakeup that may have gone counts.
- **Cube restart:**
  a device that falls silent after the run began is waited for,
  within the 2-hour limit, before it is given up: its room waits,
  others go on, and it can then go as planned.
  Given up, after an hour or before the run would end idle,
  its room is sent per device.
  It is waited for only where a room-addressed line would result.
- **Undo aborted** before a room never confirmed: it stays *state unknown*.
- **Automatic backup** may catch a half-written Cube (not during a restore).
- **Room checks** pause for a room with a write not confirmed, as today,
  until its C line shows the value or a newer write sets it.
  A followed room's mismatch warnings only clear (SetpointModes Block 4).

### Neighbouring plans

| Plan or work | State on 2026-12-26 | Dependency |
|--------------|---------------------|------------|
| AP HomePage v1.1 | Blocks 1 to 5 in main; 6 to 8 wait for SetpointModes Block 6 | **Block 5 here starts after its Block 6a** (rooms per Cube; it changes `rooms/Config.tsx` and `rooms/configuration.ts` too); D15 rests on its 6c; Block 9 here adds to its cards' ⋯ (6b) |
| SetpointModes | Blocks 1 to 5 in main, Block 6 open | none of its own; it holds up HomePage's Block 6 |
| AP SetpointHistory | Blocks 1 to 6 in main | shares `eventKinds` and the log; has migration 0300, the run's table 0301 |
| AP ConfigWrites | all blocks in main | its restore over the running server is Block 8, item 13, here |
| Apartments v1.6 | in main since 2027-01-01 | Block 10 here; `/cubes` routes are closed to a scoped user (D59-A) |

## Implementation Plan

For every block:

- A branch from main and a pull request into main;
  CI runs for a draft pull request or a manual run.
  This file and its NOTEs are edited there.
  Blocks 1 to 4 and 8 are in main (the owner had Block 8 built first, 2026-12-28);
  Blocks 5 to 7 and 9 follow in their order, for 0.21.
  Fragments in `CHANGELOG.d/0.21/`.
- New texts in all six files of `internal/server/ui/i18n/`;
  FR, IT, NL, PL machine-translated.
- Tests and checks as `docs/testing.md` says; focused locally at `nice -n 10`,
  the suites on CI.
  Nothing goes to a real Cube, Block 4's trial excepted.

### Block 1: Read all rooms' values

Files: `config_overview.go` (new), `config_api.go`, `docs/api-v1.md`,
`docs/api-v1-openapi.yaml`, `make api-types`.

1. `GET /api/v1/cubes/{sn}/config` (`read`), one snapshot:

```json
{"budget": {…}, "rooms": [{"id": 1, "name": "…", "program_etag": "p…", "value": {…},
  "devices": [{"rf_address": "…", "name": "…", "type": "…", "silent": false, "out_of_date": false,
    "config": {…, "display_actual": false, "locked": false}, "program": {…},
    "pending": ["comfort_temp"], "unconfirmed": []}]}]}
```

2. One rule for every value, a room's and a device's:
   one on its way shows the new value and is named in `pending`;
   an unconfirmed one shows what the device shows,
   and is named in `unconfirmed`.
   A device's `config` and `program` are `written` values,
   a room's `value` is decided over them.
   A display or lock without a valid state and no write on its way
   is left out: "unknown".
3. One function filters what the principal sees (today: hidden devices).
4. **Done** on `feat/0.21`: the roadmap (items 25 to 27; item 20 moves to 0.22;
   commit "docs(roadmap): v0.20, v0.21 and v0.22 have their contents").

Tests: `config_overview_test.go`; the OpenAPI and capability tables.

**Verification:**
the answer agrees with `GET rooms/{id}/config` and `…/program` for every room
where nothing is on its way.

### Block 2: The run

Files: `config_plan.go`, `config_run.go`, `errcodes_settings.go` (new),
`commands.go` (`laterRuns` gets `config.run`; `finishCommand`), `server.go`,
`log.go`, `ui/src/log/kinds.ts`, `audit.go`, `update_auto.go`,
`restore_api.go`, `internal/cubelan/fakecube` (`SetDuty`, on its control too),
documents.
The run is held in memory here; Block 3 stores it.
Until Block 8 a restore runs as today.

The run is an **ordered list of units** of one kind: here a room's changes,
in Block 8 a restore step.
A unit has its radio cost, sends its commands,
reports a state and can be judged.
Waiting, abort, events, progress and the yield to an update are the run's,
whatever the kind.

1. `POST /api/v1/cubes/{sn}/config/plan` (`configure`;
   `locked` needs `lock` too).
   `{"changes": [{"room_id": 3, "rf_address": "…", "set": {…}}]}`;
   without `rf_address` every RT and WT of the room; `set` holds the fields
   of `configRequest`, `program`, `locked`.
   Answer:

```json
{"plan": "<hash>", "cost_pct": 43, "duty_cycle_pct": 12, "ceiling_pct": 70, "rooms_now": 8,
 "rooms": [{"room_id": 3, "wakeups": 1, "radiograms": 3, "cost_pct": 7, "warnings": ["silent"],
   "devices": [{"rf_address": "…", "changes": [{"field": "comfort_temp", "old": 21, "new": 22}]}]}],
 "equal": [{"rf_address": "…", "field": "comfort_temp"}]}
```

2. Checks: each value's range;
   a resulting minimum above the maximum → `400 config_min_above_max`;
   nothing differs → `400 config_nothing_to_send`;
   a setting the named device's type lacks, or no thermostat of the room has
   (`temp_offset` for a room too) → `400 config_field_not_for_device`
   or `…_for_room`; an unknown field → `400`.
   The hash covers rooms, devices, fields, old and new.
3. `POST …/config/run?plan=<hash>`, same body → `202 {"id", "rooms"}`.
   Refusals: `409 config_run_running`, `409 restore_running`,
   `409 config_plan_changed`, `503 config_backup_not_stored`.
   It takes `lockStructure`, then `lockConfig`;
   under both it checks `restoring()`, builds the plan again,
   takes the backup (none without a store;
   the plan says so) and registers the run.
   `startRestore` checks for any live run under its lock,
   before it stores a backup: `409 config_run_running`.
   `PUT devices/{rf}` with a copy of settings takes `lockConfig`
   before it releases the structure, so no run registers in between.
4. One goroutine per Cube, tracked like the restore.
   Per room:
   - wait outside both locks while the Cube is gone, the queue is holding,
     or ceiling or slots do not allow: state `waiting`, `why` `cube`,
     `budget`, `queue`, `reading` or `silent`;
     the budget is read by a `Reconnect` command
     (when: "Cost, ceiling and slots");
   - a budget never reported (`UpdatedAt` zero) is `budget` too,
     with one `Reconnect` at once;
   - take `lockStructure`, `lockConfig`, only while the room is built and sent;
   - rebuild from `written`: a field equal to `new` is dropped,
     one no longer equal to `old` is skipped,
     as a minimum or maximum that would now cross the other;
   - one command (or the split's parts): wakeup, lines, low priority, no key,
     sent by `sendWrite`; `Wanted` asks abort and ceiling again at its turn,
     and refusing sends nothing: the run waits;
   - a command still held in the queue after 30 s is withdrawn,
     and the run waits, `why` `queue`;
   - results per device from each line's reply; `afterWrite`, re-read,
     `programs.note`, `configConfirm`, lock and display confirmations.
5. Device states: `waiting`, `sending`, `sent`, `confirmed`, `unconfirmed`,
   `partial`, `failed`, `skipped` (`changed`, `gone`), `unsent`, `unknown`.
   Confirmation does not hold the next room; a failed room does not end the run.
   A device that showed the new value before the send confirms it
   only from a later read; a value a later write replaced is `skipped`
   `changed`.
6. `GET …/config/run` (`read`): the Cube's one run:
   `{"id", "kind": "send|undo|restore", "state": "none|running|waiting|done|aborted|interrupted", "why", "by", "started", "rooms": […], "budget", "ceiling_pct"}`
   (a restore has `steps` in place of `rooms`).
7. **Abort:**
   `DELETE …/config/run` (`configure`): a room not begun is *not sent*,
   one being sent finishes, waiting ends at once;
   `404 config_run_none` without a run.
8. Events `config_run` and `config_run_room` (states, budget),
   each naming its room, in `eventKinds`, `kinds.ts` and the log's texts.
   The command row ends with the run, with counts per state,
   acknowledged only where the run is `done`
   and no room failed, was skipped, partial or unknown.
   The last event counts rooms sent, failed, skipped, unsent and unknown,
   at warn with a failure, raising no alert.
9. The 2-hour limit; `radioBusy` names any live run, waiting ones too
   (Block 3 narrows it).

Tests: plan with a silent member or contact; a reported duty that lags;
a split room; `Wanted` refusing; an unknown budget; a held command withdrawn;
a Cube restart; against a restore; abort while held and while sending;
a cut between a day's parts and after and before a line was taken;
a mute Cube; few slots; the command row at each end.

**Verification:**
on the fake Cube three rooms go in order with only the differing days,
and with its duty at 65 a 7 % room waits.

### Block 3: The run stored: resume, update, limits

Files: `internal/store/config_runs.go`, `commands.go`, `restore.go`,
`migrations/03xx_config_runs.sql` with `.down.sql` (the first free number
when it lands; `min_reader` unchanged), `store.sql`; `server.go`,
`log.go`, `config_run.go`, `update_auto.go`, `cubes_api.go`; `docs/store.md`,
`docs/api-v1.md`.
The settings lock itself comes with Block 4.
Its pull request goes into main (`feat/0.21` is retired into it with #934).

1. **Tables**, listed in `scopeTables` as never restored:
   - `config_runs`:
     id, uuid, `cube_id` (cascade), kind, state, why, `command_id` (set null),
     `user_id` and `token_id` (plain, as in `commands`; API keys only), for a call through
     an integration its user's identity, level and installation id,
     started, ended, alive, idle seconds;
   - `config_run_values`:
     run (cascade), position, room (the Cube's number), device, field,
     old, new, `was` (what the device showed before the send), state, why,
     attempts, and what a judgement needs after a restart:
     partial, resent, sent again after a restart, the cut and accepted times,
     and that the device showed the new value already,
     and `force` for a value sent whatever the device shows.
     One run per Cube is kept, finished ones too; registering the next (Send,
     Undo or restore) deletes it in the same transaction.
2. **Writes**, so that a crash leaves a truth:
   - run and units before the first radiogram;
   - a unit's rows `sending`, attempts counted up,
     committed before its command is enqueued (back where nothing was sent);
   - the replies' result, then the confirmation's;
   - alive and idle every 10 minutes while live, idle at start and stop too;
   - where the rows cannot be committed, nothing is sent, `why` `store`.
   For ten rooms well under 1 MB on an SD card (an estimate).
   The store runs `synchronous=NORMAL`,
   so registration and abort commit with `synchronous=FULL`,
   which waits for no reader, as a checkpoint would.
   An end the store does not take is written again until it does,
   and a second abort writes it too;
   an abort whose commit fails stops the run in memory and answers an error.
3. **Start:**
   - The starter's real user is kept (`real_user_id`), so a resumed run's
     setpoint changes are still said to be theirs.
   - A restore of users or integrations ends the live runs (`interrupted`,
     `starter`), as the starter's ids may be another's after it.
   - A day the device shows the first radiogram of is on its way, not changed.
   - Accepted: where the old day has 7 points or fewer, somebody's newer day
     that shares the run's first 7 points cannot be told from the run's own
     half, and is sent again after a restart.
   - The store is looked at until read once per Cube, so no new run is taken up;
     `GET` and `DELETE` look too and answer its error.
   - A row's `id` is `AUTOINCREMENT`: a run set live again keeps its uuid,
     and a late write of the row before must not reach it.
   - `New` loads live runs; a Cube configured by address gets its store id
     only at its connection (`learnStoreID`), and its run is loaded there.
   - `DropUnfinished` leaves out the commands a live run names.
   - The run is `waiting`, why `restart`, until **7 minutes after the Cube's
     first greeting**, then reads the Cube again:
     values on their way before the restart live only in memory
     until their follow-up ends (about 6 minutes),
     and a 0x11 or 0x12 carries all of them.
   - Rooms left `sending`, `sent` or `unknown` are judged then by the C line:
     new: `confirmed`; old: sent again; else skipped, changed.
     Key lock and display need a **valid** L entry, and wait for it.
     A day of two parts is compared per part, told by the day's length;
     one new and one old sends the day again, also where the rows
     still say `waiting` (a power cut lost the `sending` commit).
     A day sent in part yields to another value on its way or set,
     not to the plan's own old day still on its way.
     The first radiogram is the missing one only where the rest is the run's,
     and a single value is never half sent.
   - Which members of a room were silent when the run began is not stored;
     the resumed run waits for none that is silent after the read.
   - A `waiting` room whose value is already `new` is `confirmed`,
     so that Undo covers it.
   - **Crash loop** (systemd restarts a failing server):
     a room is sent again after a restart once at most,
     then `unconfirmed` and left to Retry.
   - The page says "Resumed after a restart";
     the log has `paused` and `resumed`.
   - While a run waits for the same reason, the log gets no line
     for a further try, the `command` lines included: runs last overnight.
4. **Stop**, by hand, system or update: no room is begun;
   the one being sent finishes, or stays `sending`; the run stays live.
5. **Automatic update:**
   - `radioBusy` names a run only while a room is being sent.
     The run's configuration writes do not hold it (`confirms.nextDue` skips `byConfig`);
     its key lock and display writes do, up to 5 minutes;
     a waiting run leaves the radio quiet.
     The check runs once a minute and would miss the gap between two rooms.
   - So a `nightTick` with an update due and untried sets
     `yieldUntil = now + 2 min` **before** asking `radioBusy`,
     and no room begins until then, also during `beginUpdate`.
     It lapses by itself, counts at most 15 minutes per window,
     and is not idle time.
   - No room begins while an update, manual too, is starting or running.
     Others' setpoints can still keep an update out, as today.
6. **Limits:**
   - away: `alive` over 24 hours behind the later of the server's and the Cube's clock,
     judged after the Cube's greeting, or over 10 minutes ahead of both,
     judged after the 7-minute wait (a box without a clock may have set it),
     ends the run as interrupted, before the first new `alive`;
     both are judged again by the greeting of the read after the wait;
   - starter (whoever last started, retried or undid):
     checked at the start and before each room; `user_id` NULL passes;
   - the 2 hours are counted in idle seconds, the 7-minute wait left out;
   - for an integration's call, its user, the link, the installation
     and the chain at that level must still allow it;
   - removing the Cube ends its run: the row is only marked removed,
     so no cascade does it.
7. **Older releases:**
   the migration is additive: an older binary opens the store,
   neither resumes nor locks, and within 24 hours the run resumes on return.
   `massimo store downgrade` past it drops the tables and the run.

Tests: a crash while sending (new, old, half a day) and a crash loop;
a restart while waiting; an update between two rooms; a changed value;
away a day; the starter gone; no store; a removed Cube; `DropUnfinished`;
the store's migration, downgrade, schema and restore-scope tests.

**Verification:**
a server killed mid-run on the fake Cube and started again finishes it,
sending no value the device already shows.

### Block 4: Lock, retry, undo

Files: `config_lock.go` (new), `config_api.go`, `vwt.go`, `server.go`,
`repair_api.go`, `restore_api.go`, `internal/proxy/proxy.go`, `config_run.go`,
documents.

1. **Lock:**
   while a Cube's run is `running` or `waiting`, `409 config_locked` (params:
   the run) from `PUT rooms/{id}/config` and `/program`,
   `PUT devices/{rf}/config`, `/program`, `/lock` (a virtual WT's included),
   `POST devices/{rf}/repair/config`,
   and `PUT devices/{rf}` where it would copy settings
   (`POST restore` answers `409 config_run_running`).
   Checked again under `lockConfig`, which `setDeviceLock` takes too now.
   One server check holds for the page, API keys and integrations.
2. **Free:**
   setpoint, mode, boost, holiday, other repairs; renames and pairing,
   which may wait for the room being sent.
   **Cannot be locked:** an RT's or WT's own dial and buttons,
   and any tool that reaches the Cube without this server.
3. The LAN proxy answers settings radiograms (week, temperatures, valve,
   display, lock) with a discard, as at a full duty cycle.
4. Block 4 needs no migration: **Retry** loads the run's rows,
   finished ones too, and writes them as a live run again
   (`ReplaceConfigRun`, the same id), with its command and starter;
   **Undo** is a new run of the old values, `force` where it must send;
   the lock needs no table.
5. **Retry** and **Undo** of a settings run go through the plan and run routes,
   with `{"of": "<run id>", "action": "retry", "room_id": 3}` or `"undo"`;
   refused while a run is going; a run that changed key locks needs `lock` too.
   - Retry **continues the same run**: same id, the room goes back to waiting,
     the record of old and new values stays.
     It sends what is not `confirmed`, judged by the C line,
     not by pending values.
   - Undo covers all the run sent, retries included,
     only where the device still has the run's value;
     an `unconfirmed`, `partial` or `unknown` device gets the old value
     even where its C line still shows it.
   - Only Undo and a new Send replace the run held; both work after a restart.
6. Neither touches a newer selection, which is the page's.

Tests: the locked routes as a table (a virtual WT, an integration's key,
a setpoint passing, the proxy, right after a restart),
`TestConfigRunUndoUnconfirmed`, `…UndoLeavesLaterChange`, `…UndoAfterRestart`.

**Verification:**
abort, then undo, restores the C lines;
every locked route answers 409 and a setpoint passes.

**Built** (not merged): the lock, Retry and Undo, against the fake Cube.
The hardware trial below is open.

**Trial on hardware, only on the owner's go,** on the test Cube:
a room's week, a temperature, a valve value, with readings before and after;
whether one wakeup serves all members of a room-addressed day;
slots taken and time to confirmation;
a per-device write to a silent device, if one can be had;
what the original software shows at a proxy discard.
A report in `docs/reports/`; the estimate's figures change in one place,
the 70 % stays unless the owner says.

### Block 5: Shared page parts, and the Copy tab on the run

Files: `ui/src/house/` (new): `filterbar.tsx`, `budget.tsx`, `tray.tsx`,
`review.tsx`, `progress.tsx`; `ui/src/shared/` (used by other regions too):
`runs.ts`, `runselection.ts`, `runcost.ts`, `runlock.tsx`, `ownid.ts`;
`rooms/Config.tsx`, `rooms/configuration.ts` (`sendCopy` goes),
`style.css`, `shared/pages.ts`, `chrome/pages.ts`.

Starts once HomePage's Block 6a is in main:
its rooms per Cube replace `state.rooms`,
and this block is built on them, not on the Cube chosen in the header.
The pages read the one stream of all Cubes (`GET /api/v1/events`), no second one,
and tell the Cubes apart by `cube_serial`.

- **Copy tab**
  (D10-A), the first user of review and progress: today's choices,
  then review and run.
  - The target is the Cube of the room the tab belongs to, never the chosen one;
    the rooms offered are that Cube's.
  - A run goes on when another Cube is chosen or the tab is closed;
    its failure is still said then, naming the Cube.
  - What the room's stored settings lack is left out, as today,
    and a week programme that could not be read cannot be copied.
- **One Cube at a time** (D15-A):
  where `GET /healthz` says `cubes_loaded` `one`,
  the head has no **All Cubes**, one Cube is read and followed,
  and the budget strip, the foot and the lock take the other Cubes' runs
  from `GET /api/v1/cubes/{sn}/config/run`,
  at the page's start, after a Send and every 10 s while one is going.
  Review plans every Cube with a selection, on the server.
  Without the field all Cubes are loaded.
- **Head:**
  filters: All Cubes or one; rooms by Cube; **Only differences**.
- **Selection:**
  device + setting → value, kept in `sessionStorage`;
  choosing the present value removes it; what is being sent cannot be changed.
  It is marked "not sent yet", never by colour alone.
- **Budget strip**, sticky: per Cube the used and added share, the 70 % mark
  and whether it would wait; Cubes shown, and any with a selection or run.
- **Foot:**
  the runs (progress or result; Abort; Undo after) and the selection (devices,
  rooms, share of the budget, how many the filter hides; Reset; Review).
  A finished result can be dismissed, for this browser only.
- **Review**, per Cube: budget, cost, each device that loses its own value
  to a room write, changes old → new, what is left out as equal,
  silent and out-of-date devices, the backup and Undo's cost,
  that past 70 % it waits.
  A minimum above the maximum blocks Send.
  **Send** posts one run per Cube; a changed plan is shown again.
- **Progress** closes and reopens; per Cube budget and count,
  per room its state; an unconfirmed room may still have taken it.
  **Abort** asks first and says what stays.
  **Retry** per room shows values and cost,
  and points to Review where the selection has changed since.
  **Undo** shows its cost.
  What was not sent returns to the selection, never over a newer choice.
- **Lock:**
  a control that would change a locked Cube is `aria-disabled`;
  pressing it says which Cube is sent to, offers **Show progress**,
  and that temperature and mode stay free.
  Actions over several Cubes take the free ones and say so.
  The room's Configure tabs lock the same way.

Tests: the Copy tab's in `test_rooms.py` and `test_room_updates.py` changed;
`test_config_run.py`: waiting, reopening, abort, retry, undo,
lock from a second page;
two Cubes with the same room numbers: a copy, its failure and its lock stay
with their Cube after another is chosen;
under `one`, one Cube read, another's run shown and ended.

**Verification:**
a week copied to two rooms sends only their differing days, with progress,
abort and undo.

### Block 6: Page Week programmes

Files: `ui/src/house/`: `Programmes.tsx`, `Room.tsx`, `editor.tsx`,
`sheets.tsx`, `weekbar.tsx`, `weeks.ts`, `overview.ts`, `grid.ts`, `view.ts`;
`ui/week-program.js` reused; `docs/use/web-programmes.md`.

- **Table:**
  rooms by day, grouped by Cube;
  a letter names equal weeks (letters can change between page loads);
  out-of-date weeks and the selection's old → new are marked.
- A device that differs has its own row, with **Take the room's**,
  **Give it to the room** and **Take back**.
- Room name → the week editor; ⋯: **Edit week**, **Copy to…** (rooms, days).
- **Set for all n rooms…** (rooms shown, free Cubes):
  a present programme or a new week.
- Phone: a card per room, one day or the whole week.
  Arrow keys move among cells; one tab stop.

Tests: `test_programmes.py`.

**Verification:**
the page reads equal after a run and its follow-up.

### Block 7: Page Settings

Files: `ui/src/house/`: `Settings.tsx`, `badges.tsx`, `menubox.tsx`,
`values.ts`; `ui/src/shared/configrules.ts` (the ranges, shared with a room's
Configuration); `docs/use/web-roomsettings.md`.

- A card per setting, one open: week (a link), comfort, eco, open-window
  temperature and minutes, maximum, minimum, boost duration and valve,
  descaling day and hour, maximum valve, valve offset, temperature offset,
  display (WTs only), key lock.
  Where a WT has no such setting, the card says how many are left out.
- **Head:**
  a badge per value in use, with its count once sent and the change; its menu:
  **Filter** / **Show all**, **Set all n rooms to …** (rooms shown, free Cubes;
  not for the offset; key lock needs `lock`).
  A count of what is not sent yet, being sent and hidden by the filter.
- **List:**
  per Cube, one room per line with its value once sent, or mixed;
  it opens to the devices, and starts open where they differ,
  one is unknown or one is chosen.
- **Entry menu:**
  the values where mixed; **Reset to …** where selected;
  **Set others like this** (room, Cube, all Cubes; not where mixed,
  nor for the offset); values in use; another value.
  A refusal (range, minimum above maximum) is said in the menu, at Reset too.
- **Filter:**
  matches and partial matches are marked, the rest grey, never by colour alone.
  Menus stay inside the window; keyboard use;
  no sideways scroll at 320 px with 30 rooms.

Tests: `test_settings_house.py`: mixed badges, "like this" at each level,
Set all with a filter, refusals, offset per device, WT display,
lock capability, axe.

**Verification:**
setting comfort for a Cube sends one command per room,
each device with its own offset.

### Block 8: A Cube's restore on the run

Files: `config_run.go`, `config_lock.go`, `restore_api.go`, `server.go`,
`config_api.go`, `repair_api.go`, `pairing_api.go`, `update_auto.go`,
`drift.go`, `congruence.go`, `errcodes_cubes.go`, `internal/proxy/proxy.go`,
`internal/backup/plan.go`, `internal/store/config_runs.go`,
`migrations/0304_config_run_steps.sql` with `.down.sql`, `ui/src/backups/`,
`cmd/massimo/backup.go`, `cmd/massimo/serverbackups.go`,
the language files, documents.

1. **Stored:**
   with the run, the backup's body and the options,
   the backup's `hash` and `before_backup_id`; per step (`config_run_steps`,
   never restored): position, kind, device or room, text, state,
   attempts and what the plan saw.
   No command lines.
   At a step's turn, on a resume and on a retry,
   `NewPlan` runs again for that part: nothing left is done,
   else what it gives is sent.
   A step already `sent` is not planned again
   until it is confirmed or its confirmation has run out:
   the comparison also lists a value on its way that the C line lacks.
   A step is sent again after a restart once at most.
2. **Order**, fixed at the start:
   clock and portal; names; moves; a step per device (settings and week);
   states (opt-in).
3. **Names and moves.**
   First names and new rooms, each device to be moved still in its **old** room.
   Then per move: leave, join, and the list with the device in its new room
   and the masters settled (also where names are skipped: a change from today);
   the C line is read again after it, as `runDeviceMove` does.
   - A move waits for its own cost only (about 15 % and 2.5 % per partner,
     an estimate).
   - A move is one unit: abort does not part it,
     and the join is exempt from the ceiling, `Wanted` and the 30 s withdrawal.
     The queue may still hold it at 95 % duty,
     and once for under 5 free slots.
   - A move that alone exceeds the ceiling starts once the figure is at most 5 %,
     and the review says so.
     One needing more slots than the Cube ever reports free fails before its leave.
   - A cut-off move cannot be judged, as links cannot be read:
     with the stored device, old and new room, `MoveCommands` is called afresh
     and both halves are sent.
   - A names step left `sending` is always written again
     (its list may take several `m:` lines).
4. **States:**
   one per room (a room setpoint reaches every member);
   a device in no room has its own.
   Where the backup's members differ, the majority, on a tie the master's.
   Built at its turn with the present room.
   Already as planned is done; a holiday that has ended is skipped, saying so.
   Skipped as changed by a user only where the mode differs from what the plan saw, or,
   outside auto, the setpoint or end does, or a change is on its way (D7-A).
   The run's own writes never count.
5. **Waits and failures:**
   a silent device is sent to as today; failed and not confirmed as under
   "Failed and not confirmed",
   with D12-C: a failed names step ends the run;
   a failed move is named and that device's later steps are skipped.
   A failed move may leave the device in no room's links,
   still listed in its old room: the result says so.
6. **Ending by itself**
   (D13-A): never for budget or a starter gone;
   a Cube not reachable for 2 hours, or the server away over 24 hours.
   Removing the Cube ends it.
7. **Locks.**
   Until the last names or move step is done the structure is locked:
   `409 config_locked`, naming who runs the restore, for renames,
   `PUT devices/{rf}`, device removal, room delete,
   `POST pairing` and every repair that takes `lockStructure`;
   the LAN proxy answers names, deletions, links and pairing without writing.
   A retry with names or moves left locks it again.
   After that only the settings are locked (Block 4):
   a device removed or moved meanwhile has its step skipped, saying which;
   one paired meanwhile has no step.
   Free throughout: setpoint, mode, boost, holiday, reset, wakeup, battery,
   restart,
   and the proxy's clock and portal lines (the run sends its own at the start).
8. **Between steps** no lock is held, so:
   `scanRooms` pauses on `restoring()` too;
   every `lockStructure` holder asks for a live run again once it has the lock.
9. **While live:**
   no automatic backup, mismatch warnings paused;
   `radioBusy` holds an update only while a step is sent.
   The backup restored becomes the reference once every step is accepted.
10. **Abort, retry, undo** (capability `restore`):
    abort finishes the step being sent, the rest is *not sent*.
    After an abort, a failure or an interruption the result names the devices
    not in their planned room and the settings not sent,
    and offers **Retry** (the steps not done) and **Restore the backup from before**,
    the only undo: a plan like any restore,
    missing without a store or once pruned, removing no room the restore made.
11. **API:**
    routes and events kept.
    - plan: adds `ceiling_pct`, `waits`; `duty_cost_pct` counts wakeups too;
    - start: `restore_duty_cycle` (80 %) is gone;
      `409 config_run_running` during a settings run;
    - `GET …/restore`:
      `state` stays `running|done|failed`; waiting is `running` with `waiting`;
      aborted and interrupted are `failed` with `restore_aborted`
      or `restore_interrupted`; steps gain `state`;
      after a server restart no longer `none`;
    - `restore_started` (also at a retry), `restore_step` per result,
      `restore_done` at any end; waiting comes as `config_run`;
    - new: `DELETE …/restore`, `POST …/restore?retry=<id>`;
      the `config/run` abort, retry and undo answer `409 restore_running`.
12. **Page:**
    cost and question say that it may wait and go on by itself and what is locked;
    then its own progress view in the backup card (`backups/RestoreRun.tsx`),
    with the steps, for other users who see backups and after a reload too.
    Block 5 may put its shared progress and foot in its place.
13. **Command line:**
    `massimo restore` restores through this computer's running server
    (the owner's decision of 2026-12-25), and so has its waits, locks and result.
    - **Why:** the command reads the Cube, through the LAN proxy too,
      and knows no write the server still has on its way.
      Reproduced: with a change pending it planned no step,
      where the server's own restore planned one.
      Under Block 4's lock it would also write the names through the proxy
      and then fail at the first setting.
    - **When:** where this computer's server answers (`findServe`)
      and serves the Cube meant:
      by its serial with `-sn` or none given, by its address with `-addr`
      (the Cube's or its proxy's in `GET /api/v1/cubes`).
      Only `-direct` goes straight to the Cube, as today.
    - **A Cube the server does not manage:**
      the command ends, says so and names `-direct` (D16-B).
    - **How:** `POST …/restore/plan` with the file, the plan printed as today,
      the question, `POST …/restore?plan=`,
      then `GET …/restore` every 2 s until its end, a line per step,
      and a line when it waits and for what.
      `-dry-run` ends after the plan;
      `-portal`, `-state` and `-skip` go along; `-yes` as today.
      `-gap` has no effect there, and the command says so:
      the server paces its commands itself.
      A plan changed meanwhile is shown and asked again, with `-yes` once.
      Ctrl-C ends the watching, not the restore;
      the command says so and where to abort it.
    - **Never straight to the Cube by itself** once the server has answered:
      a refusal, a Cube not connected or a lost server ends the command.
    - A backup of another Cube is refused, as the API does;
      with `-direct` it is a note, as today.
    - **No server running** on this computer, one on another included:
      the command ends without a line to the Cube and names `-direct` (D16-B).
    - **`-dry-run` in these two cases** needs no `-direct`:
      it reads the Cube itself, prints the plan with the warning below
      and says that the restore itself needs `-direct`.
    - **Key:** `MASSIMO_API_TOKEN` (D17-A).
    - **The warning** (`lateChangeNote`) goes where the server restores,
      and stays where the command goes straight to the Cube;
      `TestRestorePlanSaysWhatItMayMiss` then tests that path alone.

Tests: waiting over the ceiling; two devices swapping rooms;
a move over the ceiling; a join not withdrawn; a failed names step and move;
a state keeping a later change; a resume of each kind;
structure locked, then free; a run registering against a rename or copy;
a removed Cube; capability; `GET …/restore`'s states;
today's restore and UI tests adapted.
The command: through the server by serial, by `-addr` and by the proxy's address;
a pending change planned as the server plans it;
no key, a key without `restore`, a Cube not connected: no line to the Cube;
no server, and a Cube the server does not manage:
refused, with `-dry-run` the plan and nothing sent,
with `-direct` straight to the Cube; Ctrl-C;
the warning on the straight path alone.

Documents: `docs/api-v1.md` (routes, codes, the structure lock),
the OpenAPI file, `docs/store.md`, `docs/user-manual.md`, `docs/ui.md`,
`README.md` ("Command line"), roadmap item 26 gains the restore, a fragment.

**Verification:**
on the fake Cube at 65 % a restore with two devices swapping rooms waits,
survives a server restart, sends no step twice while its value is on the way,
and ends with an empty plan;
a rename during the moves is `409` and after them passes;
a setpoint passes and stays;
`massimo restore` with a change pending on the server plans what the page plans.
A trial on hardware only on the owner's go.

### Block 9: Menu, links, app, documents, languages

1. `shared/menupages.ts`:
   two ☰ entries with `configure`,
   `#programmes` ("Week programmes") and `#roomsettings` ("Settings");
   letters only, as `TestMenuPagesMatchTheApp` reads them.
2. `app/android/…/ServerStore.kt` `PAGES`, `tools/ui-test/fake_bridge.js`,
   and that test's count of six → eight.
   An older app's connect page offers its six and is unaffected;
   the server's own ☰ shows the new pages inside it.
   A newer app at an older server lands on its home page.
3. ⋯ of a Cube's card (all-Cubes page, its D10-A): both pages, `?cube=<serial>`.
4. `docs/ui.md`, `docs/user-manual.md`, `docs/api-v1.md` (routes, codes, events,
   the lock), `docs/proxy.md`, screenshots, fragments.

Tests: `test_main_menu.py`, the address after a reload.

**Verification:**
`TestMenuPagesMatchTheApp` and the language tests pass.

### Block 10: Apartments (0.22)

Apartments is in main (v1.6, and its NOTE on what differs).
A **resident** here is a user limited to apartments
whose role holds `configure`; a guest role never does (Apartments D60-B).
Two pull requests: 10a the server, 10b the pages,
the latter after AP HomePage Block 9, which ends the chosen apartment
(`state.apt`) that the pages would otherwise build on.

**10a, the server**

1. Twins of the Cube's routes, per Cube of the apartment:
   `GET …/config`, `POST …/config/plan`, `GET`, `POST`, `DELETE …/config/run`
   under `/api/v1/apartments/{id}/cubes/{cube}`;
   `{cube}` is the keyed part that the apartment's rooms already name,
   never a serial number.
   The same handlers serve both, so a run stays one per Cube.
2. One filter, the rooms of the caller's scope in that apartment,
   holds for every answer: the overview, the plan, the run.
   A room outside is refused as one that does not exist.
   `shownRooms` is its place for the overview;
   `planChanges`, `planAgain` and `view` take the same one.
3. Left out for a resident: names the Cube holds, who started a run,
   held slots, the budget as D24 says, the serial number in any refusal.
4. A limited starter that still holds `configure` is not gone.
   A room that is not in its scope when its turn comes is not sent
   (`unsent`, `why` `scope`), the others go on;
   so too for a user limited after it started a run of the whole Cube,
   which ended the run before. Nothing new is stored.
5. Who sees, stops, retries and undoes which run: D25.
   The lock during a resident's run: D26. Device values: D27.
6. The events `config_run` and `config_run_room` pass the apartment's filter
   (`aptKinds`) for a run that holds a room of the scope,
   without figures, counts or names:
   they say that something changed, and the page reads the run.
   `GET /api/v1/apartments/events` of HomePage's Block 9 uses the same filter.
7. A restore is never shown to a resident;
   it reads that the settings cannot be changed at the moment.

As built (`apartment_config.go`), beyond the list:

- The scope is asked before the locks, under them, and in the Cube's queue
  once a stay or an apartment changed.
- A limited caller's own run is one its user started.
  A call through an integration has one more condition:
  the run was started through the same link,
  or holds nothing outside the caller's apartments,
  so that an integration limited to one does not stop an owner's run.
- A limited caller's Retry keeps the rooms it may see alone;
  the others can then not be retried from that run any more.
- A guest reads the progress of its rooms, as it reads their settings,
  and can change nothing.
- A run over with rooms left out as `scope` records its command as failed.

**10b, the pages**

8. **Week programmes** and **Room settings** in ☰ for a resident,
   on the twins; a guest gets neither, and sets the key lock on the room page.
   The parts of an apartment on several Cubes are one review and one result.
9. An apartment filter on both pages, for who reads Cubes too.
10. Words without a Cube: a wait for the turn or the budget reads
    that others are sending; a stuck Cube that the house has to look at it,
    with no reboot offered (the plan's `stuck` has no numbers for it).

Limits that stay: the Cube keeps its last run alone,
so a resident's **Retry** and **Undo** end once anyone starts the next one;
and two apartments on one Cube cannot be sent to at the same time.

Tests: Apartments' scope table gains the routes;
a resident's overview, plan, run, refusals and events name nothing
of another apartment (every answer searched for the other rooms);
a room that leaves the scope during a run; the pages for a resident, a guest
and an owner.

**Verification:**
a resident sends to its rooms and finds no other room anywhere.

## Proposed commit message

    fix(server): show a resident the radio budget on failed commands alone (HouseSettings D28-C)

    D28-C, built ahead of the pages of Block 10.

    Assisted-by: claude-code:claude-opus-5-6

## Change History

- **v1.0** (2026-12-25): first revision,
  after the two evaluations, the mockups and a review.
- **v1.1** (2026-12-25): D9-B and D10-A taken;
  Block 3 stores and resumes the run, later blocks renumbered;
  built on `feat/0.21`; ConfigWrites v1.2 before Block 2.
- **v1.2** (2026-12-25): D11-A, D12-C and D13-A taken;
  Block 8 puts a Cube's restore on the run,
  later blocks renumbered; roadmap done.
- **v1.3** (2026-12-25): D14-A taken;
  Blocks 1 to 4 are built now,
  the all-Cubes page is needed from Block 5 on.
- **v1.4** (2026-12-25): Block 1 has one rule for values on their way,
  so it agrees with the two room routes where nothing is.
- **v1.5** (2026-12-25): Block 2's run as built after its review:
  unknown lines and their judging, splitting by free slots and the ceiling,
  the mute Cube, further `why` values.
- **v1.6** (2026-12-25): Block 2 after the second look:
  `changed` needs proof of a later write,
  and a room is split for slots only after they were read again.
- **v1.7** (2026-12-25): Block 3 as built: the stored columns,
  `why` `store`, no silent members after a resume,
  and a quiet log while a run's state does not change.
- **v1.8** (2026-12-25): Block 3 after its review: durable commits in place
  of the checkpoint, the end written until stored, a clock ahead judged
  after the wait, the integration's user, `force`, and what Block 4 uses.
- **v1.9** (2026-12-25): from Block 3 on into main.
- **v1.10** (2026-12-25): Block 3 after its second review.
- **v1.11** (2026-12-25): a stored run keeps who asked for it.
- **v1.12** (2026-12-25): Block 3 after its third review.
- **v1.13** (2026-12-25): Block 4 as built: the lock, Retry and Undo,
  and the choices made while building it.
- **v1.14** (2026-12-26): Block 5 after HomePage's Block 6a,
  with the Copy tab's Cube and one Cube at a time;
  Block 8: `massimo restore` through the running server, in place of straight to the Cube;
  D15, D16 and D17 opened; neighbours and branches brought up to date.
- **v1.15** (2026-12-28): D15-A, D16-B and D17-A taken;
  Block 8: `massimo restore` is refused without a running server, except with `-direct`.
- **v1.16** (2026-12-28): D16-B made exact by the owner:
  `-dry-run` works without a server,
  and a Cube the server does not manage needs `-direct` too.
- **v1.17** (2026-12-28): Block 8 as built, before Blocks 5 to 7 by the owner's order:
  migration 0304, a progress view of its own in the backup card,
  and the choices made while building it.
- **v1.18** (2026-12-30): Block 5 as built: the review, the progress,
  the lock and the Copy tab, and the choices made while building it.
- **v1.19** (2026-12-30): Block 6 as built: the page Week programmes,
  and the choices made while building it.
- **v1.20** (2026-12-30): D18-A taken and built, after the first run
  on a real Cube: the budget is read again after 2 minutes.
- **v1.21** (2026-12-30): Block 7 as built: the page Settings,
  and the choices made while building it.
- **v1.22** (2026-12-31): Block 9 as built: both pages in ☰,
  in a Cube card's ⋯ and in the app; D19, the page's name, opened.
- **v1.23** (2026-12-31): D19-A taken: the page Settings is called
  Room settings.
- **v1.24** (2026-12-31): D20-C taken: the filter of Week programmes
  says what it leaves; a result's first word follows its rooms;
  the budget strip and the results in columns;
  a finished result leaves after 10 minutes.
- **v1.25** (2026-12-31): the runs on five Cubes at once, with D21 and D22 opened;
  **Retry** for all rooms of a Cube not confirmed;
  the page behind a dialog does not scroll.
- **v1.26** (2027-01-01): D21-A taken and built:
  one room at a time over all Cubes; D23 opened.
- **v1.27** (2027-01-01): D22-A and D23-A taken and built.
- **v1.28** (2027-01-01): Block 10 revised for Apartments as built,
  in two pull requests; D24 to D27 opened.
- **v1.29** (2027-01-02): D24-A, D25-A, D26-A and D27-A taken;
  Block 10a as built.
- **v1.30** (2027-01-02): D28-C taken and built.
