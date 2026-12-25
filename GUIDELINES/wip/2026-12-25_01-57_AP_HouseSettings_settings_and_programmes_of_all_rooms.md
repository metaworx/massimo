# AP HouseSettings v1.1: Programmes and settings of all rooms

## TL;DR

Two pages show every room's week programme and settings, over all Cubes,
and send what was chosen in one run on the server per Cube.

- one room at a time → **Week programmes** and **Settings** pages
- choose → review with radio cost → send differences only
- Copy in the browser → a server run that waits for radio budget
- run: at most 70 % of the hour's budget (estimated), abort, retry, undo
- run stored: resumes after a restart; an update gets its turn
- a run ends by itself: 2 h without sending, over 24 h away, starter gone
- the Cube being sent to: its settings locked; temperature and mode free

Built on `feat/0.21`, after the all-Cubes page; Block 9 is for 0.22.
Radio figures are estimates; nothing has been tried on a real device.
No open decision.

### Blocks

1. Read all rooms' values of a Cube; roadmap
2. The run: plan, ceiling, send, confirm, abort
3. The run stored: table, resume, update, safety limits
4. Lock, retry, undo; hardware trial on the owner's go
5. Shared page parts, and the Copy tab on the run
6. Page Week programmes
7. Page Settings
8. Menu, Cube ⋯ links, app, documents, languages
9. Apartments (0.22)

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
| D8-A | Each Cube has its own run, side by side, with its own abort, retry, undo. |
| D9-B | A run is stored and resumes by itself after a restart: an automatic update might otherwise prevent a change run over night on purpose. So an update does not end a run, and a run does not hold up the update for a night. |
| D10-A | The Copy tab stays; its button opens the review and starts a run. |

Also taken: a run never takes its Cube above **70 %** of the hour's budget;
each Cube's budget stays in view, its values in columns;
the progress dialog closes and reopens;
aborting returns what was not sent to the selection.

Proposed, and not objected to: on a phone only Cubes with a selection or a run
stay stuck in view; a room without confirmation reads "not confirmed",
never "selected"; a finished result can be dismissed;
a run takes a list of rooms from the start,
and the server filters what a user may see.

Settled by default:

- The backup before a run has the reason `before_restore` and the note "settings run":
  no migration.
- A run that has sent nothing for 2 hours of server time ends as interrupted and unlocks;
  steady setpoints of others can cause this too.
- A run whose server was away for more than 24 hours does not resume:
  the values may no longer be wanted.
- A server restore leaves a run going;
  a copied data directory or snapshot cannot be recognised (`node.id` travels),
  so only the 24 hours and the C lines protect there.
- A run acts in its user's name: it ends as interrupted where that user,
  or the API key that started it, is gone, disabled or without `configure`
  (`lock` for key locks).
- Without a writable store, or for a Cube without a row in it,
  a run is held in memory and ends with the server.
- The LAN proxy refuses settings radiograms to a locked Cube, as D6-A asks;
  the original software reports "Command discarded".

## Analysis

The evaluation and the radio figures are in
`2026-12-24_19-58_ANALYSIS_HouseSettings_programmes_and_settings_of_the_whole_house.md`.

### The code the run builds on (`internal/server`, `internal/engine`)

`lockStructure`, `lockConfig`, `sendWrite`, `written`, `configLines`,
`programLines`, `configConfirm`, `afterWrite`, `programs.note`, `takeBackup`,
`Command.Wanted` and `.Reconnect`, `Queue.Holding`, `radioBusy`, `nightTick`.
AP ConfigWrites v1.2 (on `maint/0.17`:
a pending change ends once the device shows a repair's or copy's value) must be
merged up into `feat/0.21` before Block 2.
Missing today: a read of a whole Cube, the minimum-maximum check,
a lock against writes during a restore or copy, a stream of all Cubes.

### Cost, ceiling and slots

- Estimate per command: `3 × wakeups + 1.25 × radiograms` per cent.
  Measured single readings differ widely.
  A week for 10 rooms is about 118 %: more than one hour.
- The run's budget figure is `max(reported duty, duty of the latest H line
  + estimated cost of what the run sent since it)`,
  since the reply to a send can report the duty before its air time.
- A room is sent only where that figure + its cost ≤ 70.
  A room costing more than 70 is split into commands by device or day.
- It is an estimate: others' setpoints and the Cube's retries can add to it,
  and they use the budget above 70 too.
- Free slots must be at least the need + 5; a room-addressed radiogram counts
  one per member, as `repairPlan.Slots` does.
  A need above the Cube's slots splits the command.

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

- **Page closed, another user:**
  the run goes on; anyone with `configure` may abort, retry, undo,
  and sees who started it.
- **Cube gone:**
  the run waits; a room cut off in flight is *unknown*.
- **Cube restart:**
  a device that falls silent after the run began is waited for,
  within the 2-hour limit, before it is given up: its room waits,
  others go on, and it can then go as planned.
  Given up, its room is sent per device.
- **Device moved, removed, hidden:**
  skipped, named.
- **A line discarded after others:**
  room *partial*.
- **Undo aborted** before a room never confirmed: it stays *state unknown*.
- **Automatic backup** may catch a half-written Cube.
- **Room checks** pause for a room with a write not confirmed, as today,
  until its C line shows the value or a newer write sets it.
  A followed room's mismatch warnings only clear (SetpointModes Block 4).

### Neighbouring plans

| Plan or work | State on 2026-12-25 | Dependency |
|--------------|---------------------|------------|
| All-Cubes page (no plan yet) | evaluated; its own D10-A: its ⋯ links here | **needed first**: its event stream of all Cubes, and its end of the Cube choice in the header. It assumes Apartments before it: reversed now |
| Setpoint history (no plan yet) | evaluated | shares `eventKinds`, the log and the `04xx` migration numbers; no order needed. Its Apartments-first assumption and migration number are reversed too |
| Apartments (`origin/feat/apartments`) | to Block 9 and 10; its text says v0.20 | 0.22 now; Block 9 here; `/cubes` routes are closed to a scoped user (D59-A) |
| SetpointModes | Block 4 merged; 1–3 go to maint/0.18, 5–6 to main | its Block 3 changes `Config.tsx` and `buildResend`: build Blocks 4 and 5 here after it is merged up |

## Implementation Plan

For every block:

- After the all-Cubes page's changes, on `feat/0.21` (cut from main;
  main is merged into it; never rebased or force-pushed;
  into main after `maint/0.20` is cut).
  This file and its NOTEs are edited there.
- A sub-branch and a pull request into `feat/0.21`;
  CI runs for a draft pull request or a manual run, not for a push to it.
  Fragments in `CHANGELOG.d/0.21/`.
- New texts in all six files of `internal/server/ui/i18n/`;
  FR, IT, NL, PL machine-translated.
- Tests and checks as `docs/testing.md` says; focused locally at `nice -n 10`,
  the suites on CI.
  Nothing goes to a real Cube, Block 4's trial excepted.

### Block 1: Read all rooms' values; roadmap

Files: `config_overview.go` (new), `config_api.go`, `docs/api-v1.md`,
`docs/api-v1-openapi.yaml`, `make api-types`.

1. `GET /api/v1/cubes/{sn}/config` (`read`), one snapshot:

```json
{"budget": {…}, "rooms": [{"id": 1, "name": "…", "program_etag": "p…", "value": {…},
  "devices": [{"rf_address": "…", "name": "…", "type": "…", "silent": false, "out_of_date": false,
    "config": {…, "display_actual": false, "locked": false}, "program": {…},
    "pending": ["comfort_temp"], "unconfirmed": []}]}]}
```

2. `config` and `program` are `written` values.
   A display or lock without a valid state is left out: "unknown".
3. One function filters what the principal sees (today: hidden devices).
4. `docs/roadmap.md`, numbers never reused: new items for 0.20 (AppPages,
   MobileApp Block 1 Core), 0.21 (this plan, the setpoint history,
   all Cubes on one page) and 0.22 (Apartments);
   item 20 (file splits) moves to 0.22, since it waits for Apartments;
   item 18 stays in 0.20.

Tests: `config_overview_test.go`; the OpenAPI and capability tables.

**Verification:**
the answer agrees with `GET rooms/{id}/config` and `…/program` for every room.

### Block 2: The run

Files: `config_plan.go`, `config_run.go`, `errcodes_settings.go` (new),
`commands.go` (`laterRuns` gets `config.run`; `finishCommand`), `server.go`,
`log.go`, `ui/src/log/kinds.ts`, `audit.go`, `update_auto.go`,
`restore_api.go`, `internal/cubelan/fakecube` (`SetDuty`, on its control too),
documents.
The run is held in memory here; Block 3 stores it.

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
   nothing differs → `400 config_nothing_to_send`.
   The hash covers rooms, devices, fields, old and new.
3. `POST …/config/run?plan=<hash>`, same body → `202 {"id", "rooms"}`.
   Refusals: `409 config_run_running`, `409 restore_running`,
   `409 config_plan_changed`, `503 config_backup_not_stored`.
   It takes `lockStructure`, then `lockConfig`;
   under both it checks `restoring()`, builds the plan again,
   takes the backup (none without a store;
   the plan says so) and registers the run.
   `startRestore` checks for a run after `lockForRestore`.
4. One goroutine per Cube, tracked like the restore.
   Per room:
   - wait outside both locks while the Cube is gone, the queue is holding,
     or ceiling or slots do not allow: state `waiting`, `why` `cube`,
     `budget` or `silent`;
     the budget is read by a `Reconnect` command at most every 10 minutes;
   - a budget never reported (`UpdatedAt` zero) is `budget` too,
     with one `Reconnect` at once;
   - take `lockStructure`, `lockConfig`, only while the room is built and sent;
   - rebuild from `written`: a field equal to `new` is dropped,
     one no longer equal to `old` is skipped;
   - one command (or the split's parts): wakeup, lines, low priority, no key,
     sent by `sendWrite`; `Wanted` asks abort and ceiling again at its turn,
     and refusing sends nothing: the run waits;
   - a command still held in the queue after 30 s is withdrawn,
     and the run waits;
   - results per device from each line's reply; `afterWrite`, re-read,
     `programs.note`, `configConfirm`, lock and display confirmations.
5. Device states: `waiting`, `sending`, `sent`, `confirmed`, `unconfirmed`,
   `partial`, `failed`, `skipped` (`changed`, `gone`), `unsent`, `unknown`.
   Confirmation does not hold the next room; a failed room does not end the run.
6. `GET …/config/run` (`read`): the Cube's one run:
   `{"id", "kind": "send|undo", "state": "none|running|waiting|done|aborted|interrupted", "why", "by", "started", "rooms": […], "budget", "ceiling_pct"}`.
7. **Abort:**
   `DELETE …/config/run` (`configure`): a room not begun is *not sent*,
   one being sent finishes, waiting ends at once;
   `404 config_run_none` without a run.
8. Events `config_run` and `config_run_room` (states, budget),
   each naming its room, in `eventKinds`, `kinds.ts` and the log's texts.
   The command row ends with the run.
9. The 2-hour limit; `radioBusy` names any live run, waiting ones too
   (Block 3 narrows it).

Tests: `TestConfigPlanSilentContact`, `TestConfigPlanSilentMember`,
`TestConfigRunStopsAtCeiling` (a reported duty that lags),
`…SplitsLargeRoom`, `…WantedRefuses`, `…UnknownBudget`, `…HeldIsWithdrawn`,
`…AfterCubeRestart`, `…AndRestore`, abort while held and while sending.

**Verification:**
on the fake Cube three rooms go in order with only the differing days,
and with its duty at 65 a 7 % room waits.

### Block 3: The run stored: resume, update, limits

Files: `internal/store/config_runs.go`, `commands.go`, `restore.go`,
`migrations/04xx_config_runs.sql` with `.down.sql` (first free number;
`min_reader` unchanged), `store.sql`; `server.go`, `log.go`, `config_run.go`,
`update_auto.go`; `docs/store.md`, `docs/api-v1.md`.
The settings lock itself comes with Block 4.

1. **Tables**, listed in `scopeTables` as never restored:
   - `config_runs`:
     id, uuid, `cube_id` (cascade), kind, state, why, `command_id` (set null),
     `user_id` and `token_id` (plain, as in `commands`; API keys only), started,
     ended, alive, idle seconds;
   - `config_run_values`:
     run (cascade), room (the Cube's number), device, field, old, new, state,
     attempts.
   One run per Cube is kept, finished ones too;
   registering the next (Send or Undo) deletes it in the same transaction.
2. **Writes**, so that a crash leaves a truth:
   - run and values before the first radiogram;
   - a room's rows `sending`, attempts counted up,
     committed before its command is enqueued (back where nothing was sent);
   - the replies' result, then the confirmation's;
   - alive and idle every 10 minutes while live, idle at start and stop too.
   For ten rooms well under 1 MB on an SD card (an estimate).
   The store runs `synchronous=NORMAL`,
   so registration and abort call `Store.Checkpoint`
   before answering (a `Busy` one once more);
   an abort whose commit fails stops the run in memory and answers an error.
3. **Start:**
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
     A day of two parts is stored and compared per part;
     one new and one old sends the day again.
   - A `waiting` room whose value is already `new` is `confirmed`,
     so that Undo covers it.
   - **Crash loop** (systemd restarts a failing server):
     a room is sent again after a restart once at most,
     then `unconfirmed` and left to Retry.
   - The page says "Resumed after a restart";
     the log has `paused` and `resumed`.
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
     or over 10 minutes ahead of both, ends the run as interrupted;
     judged after the Cube's greeting, before the first new `alive`;
   - starter (whoever last started, retried or undid):
     checked at the start and before each room; `user_id` NULL passes;
   - the 2 hours are counted in idle seconds.
7. **Older releases:**
   the migration is additive: an older binary opens the store,
   neither resumes nor locks, and within 24 hours the run resumes on return.
   `massimo store downgrade` past it drops the tables and the run.

Tests: `TestConfigRunCrashWhileSending` (new, old, half a day), `…CrashLoop`,
`…RestartWhileWaiting`, `…UpdateDuringRun` (two rooms without a wait),
`…ResumeChangedValue`, `…AwayADay`,
`…StarterGone` (also after a server restore), `…NoStore`,
`TestDropUnfinishedKeepsLiveRun`, and the store's migration, downgrade,
schema and restore-scope tests.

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
   `POST devices/{rf}/repair/config`, `POST restore`,
   and `PUT devices/{rf}` where it would copy settings.
   Checked again under `lockConfig`, which `setDeviceLock` takes too now.
   One server check holds for the page, API keys and integrations.
2. **Free:**
   setpoint, mode, boost, holiday, other repairs; renames and pairing,
   which may wait for the room being sent.
   **Cannot be locked:** an RT's or WT's own dial and buttons,
   and any tool that reaches the Cube without this server.
3. The LAN proxy answers settings radiograms (week, temperatures, valve,
   display, lock) with a discard, as at a full duty cycle.
4. **Retry** and **Undo** go through the plan and run routes, with
   `{"of": "<run id>", "action": "retry", "room_id": 3}` or `"undo"`;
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
5. Neither touches a newer selection, which is the page's.

Tests: the locked routes as a table (a virtual WT, an integration's key,
a setpoint passing, the proxy, right after a restart),
`TestConfigRunUndoUnconfirmed`, `…UndoLeavesLaterChange`, `…UndoAfterRestart`.

**Verification:**
abort, then undo, restores the C lines;
every locked route answers 409 and a setpoint passes.

**Trial on hardware, only on the owner's go,** on the test Cube:
a room's week, a temperature, a valve value, with readings before and after;
whether one wakeup serves all members of a room-addressed day;
slots taken and time to confirmation;
a per-device write to a silent device, if one can be had;
what the original software shows at a proxy discard.
A report in `docs/reports/`; the estimate's figures change in one place,
the 70 % stays unless the owner says.

### Block 5: Shared page parts, and the Copy tab on the run

Files: `ui/src/house/` (new): `store.ts`, `selection.ts`, `cost.ts`,
`filterbar.tsx`, `budget.tsx`, `tray.tsx`, `review.tsx`, `progress.tsx`,
`lock.tsx`; `rooms/Config.tsx`, `rooms/configuration.ts` (`sendCopy` goes),
`style.css`, `shared/pages.ts`, `chrome/pages.ts`.
The pages read the all-Cubes stream, no second one.

- **Copy tab**
  (D10-A), the first user of review and progress:
  the same choices (temperatures, programme, radiator settings,
  rooms of this Cube), then review and run.
- **Head:**
  title, a counting subtitle, filters: All Cubes or one;
  Rooms (All, None, each, by Cube); **Only differences**.
- **Selection:**
  device + setting → value, kept while the page is open (`sessionStorage`);
  choosing the present value removes it; what is being sent cannot be changed.
  Marked "selected, not sent yet", dashed border and clock.
- **Budget strip**, sticky, a line per Cube in columns: name, bar (used, added,
  the 70 % mark), % used, % more, state ("waiting at the limit", "passes 70 %:
  would wait").
  Cubes shown, and any with a selection or run;
  on a phone only the latter stay stuck.
- **Foot:**
  a line for the runs (rooms done per Cube; Show progress or Result;
  Abort where just one runs, else in the dialog; Undo… after)
  and one for the selection (devices, rooms, share of the budget,
  how many are hidden by the filter; Reset; Review…).
  A phone has one line: Reset in Review, Abort and Undo in the dialog.
  A finished result has **Dismiss**, for this browser only.
- **Review**, per Cube: budget line;
  each device that loses its own value to a room write; equal changes grouped,
  "rooms: setting old → new"; a week as bars, now over new, with the days named;
  what is left out as equal; wakeups, radiograms, %;
  that past 70 % it waits and goes on by itself; silent and out-of-date devices;
  the backup and Undo's cost; a Cube with a run can be sent when it ends;
  minimum above maximum blocks Send.
  **Send** posts one run per Cube; a changed plan is shown again.
- **Progress** closes and reopens; per Cube the budget line and the count;
  per room its state ("✓ confirmed by the device",
  "⚠ not confirmed; it may still have taken it", "state unknown", "not sent",
  "skipped: changed meanwhile").
  **Abort** asks first and says what stays.
  **Retry** per room shows values and cost, and is replaced by "Changed since;
  send it with Review…" where the selection differs.
  **Undo** shows its cost; both say beforehand where they pass 70 %.
  What was not sent returns to the selection, never over a newer choice.
- **Lock:**
  a control that would change a locked Cube is `aria-disabled` with a lock;
  pressing it says which Cube is sent to or waits, offers **Show progress**,
  and that temperature and mode stay on the home page.
  Actions over several Cubes take the free ones and say so.
  Folding and filtering stay.
  The room's Configure tabs lock the same way.

Tests: the Copy tab's in `test_rooms.py` and `test_room_updates.py` changed;
`test_config_run.py`: waiting, reopening, abort, retry, undo,
lock from a second page.

**Verification:**
a week copied to two rooms sends only their differing days, with progress,
abort and undo.

### Block 6: Page Week programmes

Files: `ui/src/house/Programmes.tsx`; `ui/week-program.js` reused.

- **Table:**
  rooms by Monday to Sunday, grouped by Cube, each day a bar;
  a programme letter (A, B, …; **letters can change between page loads**),
  "same as …" or "no other room has this week", "out of date",
  the selection's old → new letter.
- A device that differs has its own row under the room, differing days marked,
  "also differs in: …", **Take the room's**, **Give it to the room**,
  **Take back**.
- Room name → the week editor; ⋯: **Edit week**, **Copy to…** (rooms by Cube,
  "All rooms of …", None, the days).
- **Set for all n rooms…** (rooms shown, free Cubes):
  a present programme or "Edit a week…".
- Phone: a card per room, "One day" with a day picker, or "Whole week".
- Arrow keys move among cells; one tab stop.

Tests: `test_programmes.py`.

**Verification:**
the page reads equal after a run and its follow-up.

### Block 7: Page Settings

Files: `ui/src/house/Settings.tsx`, `badges.tsx`.

- A card per setting, one open: week (links to Week programmes), comfort, eco,
  open-window temperature and minutes, maximum, minimum,
  boost duration and valve, descaling day and hour, maximum valve, valve offset,
  temperature offset, display (WTs only), key lock.
  "n WTs are left out" where a WT has no such setting.
- **Head:**
  a badge per value in use with the devices once sent and the difference,
  "12° 0 (−1)"; its menu: the counts in words, **Filter** / **Show all**,
  **Set all n rooms to …** (rooms shown, free Cubes; not for the offset;
  key lock needs `lock`).
  A pill counts not sent yet, being sent, hidden by the filter.
- **List:**
  per Cube its badge, then one room per line.
  Badge: kind icon (RT, WT, room, Cube), the value once sent or a mixed icon,
  both of fixed width, name, "(≠ old)", clock, "differs" warning.
  `>` opens the devices on the same line, wrapping;
  a room whose devices differ starts open; one device: no fold.
- **Entry menu**, in order: the values where mixed;
  **Reset to …** where selected; **Set others like this** (this room, this Cube,
  all Cubes; not where mixed, nor for the offset); values in use,
  the present one marked; another value (number in range and steps, list,
  or "Another programme…").
  A refusal (range, minimum above maximum) is said in the menu, at Reset too.
- **Filter:**
  matches get a tick and heavy border, partly matching a half mark,
  the rest grey: never colour alone.
  On a phone a line with the filter stays once the card's head has scrolled away.
- A legend explains the marks.
  Menus stay inside the window; arrows and Escape; targets 36 px on phones;
  no sideways scroll at 320 px with 30 rooms.

Tests: `test_settings_house.py`: mixed badges, "like this" at each level,
Set all with a filter, refusals, offset per device, WT display,
lock capability, axe.

**Verification:**
setting comfort for a Cube sends one command per room,
each device with its own offset.

### Block 8: Menu, links, app, documents, languages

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

### Block 9: Apartments (0.22)

After Apartments is in main; its own pull request.

1. Read, plan, run, abort, retry, undo under `/api/v1/apartments/{id}/config…`,
   over the apartment's rooms, a run per Cube shown as one.
2. Block 1's filter limits rooms in every answer and event;
   another apartment's rooms and counts are never named.
3. A guest sets the key lock on the room page as today;
   these pages are not shown to a guest.
4. The budget is the Cube's, shared:
   a waiting run says only that it is used.
5. An apartment filter on both pages;
   the apartment's stream passes the run's events of its rooms.

Tests: Apartments' scope table gains the routes;
a scoped run's answers and events.

**Verification:**
a scoped resident sends to its rooms and finds no other room anywhere.

## Proposed commit message

    chore(aps): HouseSettings v1.1, a run is stored and resumes

    AP HouseSettings v1.1, programmes and settings of all rooms: the owner took D9-B and D10-A, so a run is stored, resumes after a restart and gives an automatic update its turn; Block 3 is new and the later blocks move up one.

    File-revision-v1: GUIDELINES/wip/2026-12-25_01-57_AP_HouseSettings_settings_and_programmes_of_all_rooms.md::v1.1::2026-12-25::All::D9-B and D10-A; the stored run as Block 3; built on feat/0.21
    Assisted-by: claude-code:claude-sonnet-5-6

## Change History

- **v1.0** (2026-12-25): first revision,
  after the two evaluations, the mockups and a review.
- **v1.1** (2026-12-25): D9-B and D10-A taken;
  Block 3 stores and resumes the run, later blocks renumbered;
  built on `feat/0.21`; ConfigWrites v1.2 before Block 2.
