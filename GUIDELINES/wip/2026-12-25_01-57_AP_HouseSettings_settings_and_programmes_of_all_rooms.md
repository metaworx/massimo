# AP HouseSettings v1.0: Programmes and settings of all rooms

## TL;DR

Two pages show every room's week programme and settings, over all Cubes,
and send what was chosen in one run on the server per Cube.

- one room at a time → **Week programmes** and **Settings** pages
- choose → review with radio cost → send differences only
- Copy in the browser → a server run that waits for radio budget
- run: at most 70 % of the hour's budget (estimated), abort, retry, undo
- the Cube being sent to: its settings locked; temperature and mode free

Blocks 1 to 7 are for 0.21, after the all-Cubes page; Block 8 is for 0.22.
Radio figures are estimates; nothing has been tried on a real device.
Open: D9 (server restart), D10 (the Copy tab).

### Blocks

1. Read all rooms' values of a Cube; roadmap
2. The run: plan, ceiling, send, confirm, abort
3. Lock, retry, undo; hardware trial on the owner's go
4. Shared page parts, and the Copy tab on the run
5. Page Week programmes
6. Page Settings
7. Menu, Cube ⋯ links, app, documents, languages
8. Apartments (0.22)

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
- A run that has sent nothing for 2 hours ends as interrupted and unlocks;
  steady setpoints of others can cause this too.
- The LAN proxy refuses settings radiograms to a locked Cube, as D6-A asks;
  the original software reports "Command discarded".

### Open decisions

- **D9: A server restart during a run**
  - **A (recommended).**
    The run ends as *interrupted* and is logged with the rooms not sent (at a stop;
    after a crash, at the next start, from the run's start event).
    No table, no migration.
    **Retry and Undo are gone after a restart.**
    The way back is the backup: restoring it needs the capability `restore`
    and takes back later changes too.
    A server without a store has neither.
  - **B.**
    Stored and resumed by itself: a table and a migration,
    and the server writes to the house unattended after a reboot.
  - **C.**
    Stored, shown, resumed only at a press: B's migration,
    nothing sent unattended.
- **D10: The room page's Copy tab**
  - **A (recommended).**
    The tab stays as it is used;
    its button opens the shared review and starts a run.
    One implementation, with cost, waiting and undo; no habit changes.
  - **B.**
    The tab goes; the room links to the pages' "Copy to…".
    Less code;
    temperatures and radiator settings can then be copied one setting at a time,
    on the Settings page.

## Analysis

The evaluation and the radio figures are in
`2026-12-24_19-58_ANALYSIS_HouseSettings_programmes_and_settings_of_the_whole_house.md`.
The plan stands without the mockups, which are not committed.

### The code the run builds on (`internal/server`, `internal/engine`)

`lockStructure` then `lockConfig`; `sendWrite` (withdraws a command not begun
when its context ends); `written`, `configLines`, `programLines`;
`configConfirm`, `afterWrite`, `programs.note`; `takeBackup`;
`Command.Wanted`, `Command.Reconnect`, `Queue.Holding`.
Not there today: no read of a whole Cube's values,
no cross-check of minimum and maximum,
no lock against writes during a restore or a copy, no stream of all Cubes.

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
  the run goes on; anyone sees it and who started it,
  and may abort, retry, undo with `configure`.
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
- **Automatic update:**
  a run, waiting too, keeps the radio busy (`radioBusy`).
- **Automatic backup** may catch a half-written Cube.
- **Room checks** pause for a room with a write not confirmed, as today,
  until its C line shows the value or a newer write sets it.
  A followed room's mismatch warnings only clear (SetpointModes Block 4).

### Neighbouring plans

| Plan or work | State on 2026-12-25 | Dependency |
|--------------|---------------------|------------|
| All-Cubes page (no plan yet) | evaluated; D10-A: its ⋯ links here | **needed first**: its event stream of all Cubes, and its end of the Cube choice in the header. It assumes Apartments before it: reversed now |
| Setpoint history (no plan yet) | evaluated | shares `eventKinds` and the log; no order needed. Its Apartments-first assumption and migration number are reversed too |
| Apartments (`origin/feat/apartments`) | to Block 9 and 10; its text says v0.20 | 0.22 now; Block 8 here; `/cubes` routes are closed to a scoped user (D59-A) |
| SetpointModes | Block 4 merged; 1–3 go to maint/0.18, 5–6 to main | its Block 3 changes `Config.tsx` and `buildResend`: build Blocks 3 and 4 here after it is merged up |

## Implementation Plan

For every block:

- After the all-Cubes page's changes, and on main once it says 0.21;
  built earlier, it stays a draft and its fragment moves to `CHANGELOG.d/0.21/`.
- A branch and a pull request of its own.
- New texts in all six files of `internal/server/ui/i18n/`;
  FR, IT, NL, PL machine-translated.
- Tests and checks as `docs/testing.md` says; focused locally at `nice -n 10`,
  the suites on CI.
  Nothing goes to a real Cube, Block 3's trial excepted.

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
5. Device states: `waiting`, `sent`, `confirmed`, `unconfirmed`, `partial`,
   `failed`, `skipped` (`changed`, `gone`), `unsent`, `unknown`.
   Confirmation does not hold the next room; a failed room does not end the run.
6. `GET …/config/run` (`read`): the Cube's one run held, in memory:
   `{"id", "kind": "send|undo", "state": "none|running|waiting|done|aborted|interrupted", "why", "by", "started", "rooms": […], "budget", "ceiling_pct"}`.
7. **Abort:**
   `DELETE …/config/run` (`configure`): a room not begun is *not sent*,
   one being sent finishes, waiting ends at once;
   `404 config_run_none` without a run.
8. Events `config_run` and `config_run_room` (states, budget),
   each naming its room, in `eventKinds`, `kinds.ts` and the log's texts.
   The command row ends with the run.
9. D9 as decided; the 2-hour limit.

Tests: `config_plan_test.go`,
with `TestConfigPlanSilentContact` (a silent window contact makes the week go
per device) and `TestConfigPlanSilentMember`; `config_run_test.go`,
with `TestConfigRunStopsAtCeiling` (a reported duty that lags),
`TestConfigRunSplitsLargeRoom`, `TestConfigRunWantedRefuses`,
`TestConfigRunUnknownBudget`, `TestConfigRunHeldIsWithdrawn`,
`TestConfigRunAfterCubeRestart`, `TestConfigRunAndRestore`,
and abort while held and while sending.

**Verification:**
on the fake Cube three rooms go in order with only the differing days,
and with its duty at 65 a 7 % room waits.

### Block 3: Lock, retry, undo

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
   - Only Undo and a new Send replace the run held.
5. Neither touches a newer selection, which is the page's.

Tests: `config_lock_test.go`: a table of the locked routes (a virtual WT,
an integration's key), setpoint passing, the proxy;
retry, then undo of both; `TestConfigRunUndoUnconfirmed`,
`TestConfigRunUndoLeavesLaterChange`.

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

### Block 4: Shared page parts, and the Copy tab on the run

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

### Block 5: Page Week programmes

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

### Block 6: Page Settings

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

### Block 7: Menu, links, app, documents, languages

1. `shared/menupages.ts`:
   two ☰ entries with `configure`,
   `#programmes` ("Week programmes") and `#roomsettings` ("Settings");
   letters only, as `TestMenuPagesMatchTheApp` reads them.
2. `app/android/…/ServerStore.kt` `PAGES`, `tools/ui-test/fake_bridge.js`,
   and that test's count of six → eight.
   An older app's connect page offers its six and is unaffected;
   the server's own ☰ shows the new pages inside it.
   A newer app at an older server lands on its home page.
3. ⋯ of a Cube's card (all-Cubes page, D10-A): both pages, `?cube=<serial>`.
4. `docs/ui.md`, `docs/user-manual.md`, `docs/api-v1.md` (routes, codes, events,
   the lock), `docs/proxy.md`, screenshots, fragments.

Tests: `test_main_menu.py`, the address after a reload.

**Verification:**
`TestMenuPagesMatchTheApp` and the language tests pass.

### Block 8: Apartments (0.22)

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

    chore(aps): +HouseSettings v1.0, programmes and settings of all rooms

    Two pages show every room's week programme and settings, and send what was chosen in one run on the server per Cube, within 70 % of the radio budget.

    File-revision-v1: GUIDELINES/wip/2026-12-25_01-57_AP_HouseSettings_settings_and_programmes_of_all_rooms.md::v1.0::2026-12-25::All::Eight blocks, D1-A to D8-A taken, D9 and D10 open
    File-revision-v1: GUIDELINES/wip/2026-12-24_19-58_ANALYSIS_HouseSettings_programmes_and_settings_of_the_whole_house.md::v1::2026-12-25::All::The evaluation the plan rests on
    Assisted-by: claude-code:claude-sonnet-5-6

## Change History

- **v1.0** (2026-12-25): first revision,
  after the two evaluations, the mockups and a review.
