# AP SetpointHistory v1.4: Who changed the setpoint

## TL;DR

The log already keeps nearly every setpoint change of an RT or WT.
It gets the source and the room, and a short list reads them.

- log row: time, from, to → also **who or what**
- source: user, proxy, server, boost or holiday end, window,
  week programme, a linked device, at the device, not seen
- ⋯ of room and device: last 3 changes, at least 1 hour, **More …**
- More …: the log, setpoint changes alone, a week programme switch
- release 0.21, before Apartments

A hand change is found by elimination; RT or WT often cannot be told.
Blocks 2 to 7 are built, Block 1 is measured (its NOTE of 2026-12-28).
Block 8 is new: a device that follows another one's week programme.

### Blocks

1. Measure at real devices, last, before the release of 0.21
2. Store: migration 0300, room and source on log rows
3. Who sent it: the record of requests
4. What nobody sent: end, window, programme, device, not seen
5. API: two filters and the source on both log routes
6. Web UI: the special view of the log
7. Web UI: the list in the dropdown
8. A device that follows a linked one says so

## Discussion

Decisions of the owner, 2026-12-24 and 2026-12-25:

| Id | Taken |
|----|-------|
| D1-A | The log, with a source column. No table of its own. |
| D2-D | Dropdown: last 3, at least 1 hour. "More …": the log's view. |
| D3-D | Week programme changes shown; a switch hides them. |
| D4-A | "At the device", with the device seen first and a help text. |
| D5-A | "Changed while the server was not watching". |
| D6-A | Names, proxy address for all with `read`; guests as below. |
| D7-A | Guests: own rooms and stays. Comes with Apartments. |
| D8-D | 0.21, based on `feat/0.21`, before Apartments. |
| D9-B | Every change counts towards the 3, after folding. |
| D10-A | Borrow the room part of Apartments' commit by hand. |
| D11-D | Migration 0300; Apartments takes 04xx. No change of the numbering rule. |
| D12-A | `packaging/line` on `feat/0.21` says 0.21, by a pull request of its own. |

The special view keeps the log's own reach dropdown (D2-D).

**"After folding" (D9-B)** means: the rows of one room with the same source
and the same new value within the fold window are one entry, whatever the source
(a 22:00 switch in a room of four is one); so are devices that follow a hand
change, and the setpoint row and mode row of one device.
Entries are counted, never rows.

**Guests (D6-A, D7-A)**, as in Apartments' log: their own rooms' rows during
their own stays, and no name but their own and those of users they made;
anyone else, a proxy included, reads "someone else".
A guest through an integration gets no room rows, so no list.
On 0.21 there are no stays: everyone with `read` sees the list.
It shows nothing the log hides today, but one tap on a room now says
who was at home and when.

### D11-D: the migration is 0300

`nextVersion` (`internal/store/migrate.go`) takes only the last number plus 1
or the next hundred. `feat/0.21` ends at 0204, as `main`.

- **D11-D (taken).** 0300, which today's rule accepts. No code.
  0.21 has the 03xx block, HouseSettings the next free number in it;
  Apartments moves its 0300 to 0305 to 0400 to 0405.
  A migration that 0.20 still gets before its cut takes no 03xx number.
- **D11-A.** 0400, and any later multiple of 100 starts a block.
  Taken in v1.1 and replaced: it changed the rule only to fit numbers
  that can be moved, and a mistyped hundred would no longer be caught.
- **D11-B.** Wait for a 03xx in 0.20. None exists and none may come.
- **D11-C.** A migration in 0.20 that changes nothing.

### D12-A: the changelog line on `feat/0.21`

`packaging/line` there says 0.20, as on `main`, and `check --staged` wants
a fragment on the branch's line (`GUIDELINES/shared/COMMIT.md` §5.6).

- **D12-A (taken).** `packaging/line` → 0.21 on `feat/0.21`,
  in a small pull request of its own before Block 2's, since it affects every
  branch aimed there, agreed with the release session.
  Apartments' newest branch does so with 0.22.
  Test builds then sort above every 0.20 release,
  so a box on one is not offered 0.20.
- **D12-B.** Fragments under `0.20/`, pull requests stay drafts
  until `main` says 0.21, then they move: no block merges before the cut.

### Measuring comes last

The owner cannot measure now (2026-12-25), and no block needs the results:
the rules are built with constants, in one place each, and measured before the
release of 0.21. Until then only test boxes hold rows named by them.

| Constant | Starts at | Block |
|---|---|---|
| a request is kept after its send | 5 minutes, as `defaultConfirmWithin` | 3 |
| distance to a switch point | 5 minutes, `roomorder.Grace` | 4 |
| a contact's change counts for the setpoint | 5 minutes | 4 |
| the mode's row completes an unseen setpoint's | 2 minutes | 4 |
| rows fold into one entry | 5 minutes; a WT reports about every 3 | 6, 7 |

A fold time changed later holds for old rows too, since the page folds;
a source is stored, so the others hold for new rows only.

## Analysis

### What is recorded today

The log (30 days, `log.keep_days`) has a `state` row per changed device
with from and to, but no source, and a `change` row per request.
A state row names its command only where it went to that one device
(`stateCommands`, `proxylog.go`): a room setpoint links no member's row.
The audit holds requests alone, for owners; `commands` has no temperature.
**Misses:** the first state after a start has no `changes`; hidden devices;
rows a full write queue drops; a Cube without a store row keeps 500 events.

### The source

The server decides when it sees the change, and stores the answer.
It takes the first that fits, but after a gap `unseen` comes before
`end`, `window` and `program`: when the change happened is not known then.

| # | `set_by` | Recognised by | How sure |
|---|----------|---------------|----------|
| 1 | `user` | a recorded request | who asked: sure |
| 2 | `proxy` | a recorded `s:` of a client | the address only |
| 3 | `server` | the room check's own write | sure |
| 4 | `end` | a boost or holiday ran out | good |
| 5 | `window` | a contact opened or closed | good with a contact |
| 6 | `program` | auto, the value at a switch point | good |
| 7 | `linked` | another device's programme passed on (Block 8) | good |
| 8 | `device` | none of these, while watching | by elimination |
| 9 | `unseen` | differs after a gap | not known |

A hand change to the same value in the same minutes looks like 1, 2 or 6.

**The record of requests** is new, per device: who, what, when.
It is made where the line is sent: a new hook `OnRadio` of the queue's options,
called around each `SendRadio` in `Queue.execute` (`engine/queue.go`).
Every `s:` line of a Cube passes there (API, proxy, re-sends, room check,
restore, placement), after the holds, however long they were.
The hook decodes it (`cube.ParseRadioCommand`).
It does not know who asked (`ctx` is the queue's, the Observer sees only
commands with an ID and is told before the holds), so `engine.Command` gets an
opaque field `Asked`, set where the command is built:

- from the request: `rt.enqueue`, and `cubeio.Writer` beside its `ID`
  (restore and placement included, marked so);
- the proxy: `Passthrough`, with the client's address;
- `sendOnceMore` (`resend.go`) copies the first request's;
  `resendRoom` (`drift.go`) says `server`, as does a line without `Asked`.

**Fit.** A request fits a row when **every value that changed in the row is one
it asked for**; values not yet shown do not block it.
The setpoint shows at the acknowledgement, the mode with the next report,
about 45 s later (`docs/cube-protocol.md`, 0x40):
auto at 17 given manual 21 first reads auto at 21.
`auto` without a temperature also fits the programme's temperature now;
a holiday's end is a value too; boost asks for the mode.
A request to one device also fits the room's other RTs and WTs,
since linked devices pass a setpoint on.

**Spent.** A request is spent per device once that device has shown all of it,
and at once for a device that shows it already.
It cannot then claim a later switch point, boost end or window return.

**Configuration writes,** seen by the same hook:

- A week programme or preset edit (0x10, 0x11): a new setpoint equal to the new
  programme's or preset's value is `user`, `via` "programme" or "preset".
  The rule stands whatever Block 1 finds; if it never happens, it is dropped.
- A link (0x20): placing a device sends no 0x40 where `AddDevice` alone runs,
  and a member may take its partner's state. A member that takes a value a
  partner shows is `user`, `via` "link".

**Two traps.** While the Cube holds no valid state, the log records
setpoint → none and later none → setpoint: compare with the **last known** value.
Setpoint and mode of one change arrive apart: they are one entry.
After a start `rt.last` is empty: the baseline is the last stored state.

### What cannot be told

- RT or WT: linked devices pass the setpoint on, a WT reports about every
  3 minutes, the poll is every 10 seconds. The device seen first is a hint.
- Who stood at the device, or what sat behind a proxy address;
  browser or app; the exact moment of a hand change.
- A client connected to the Cube while `serve` was away: `unseen`.
- A device's own doing, seen at an RT after a battery change
  (manual 20 °C, then its WT's setpoint 30 seconds later).
- A window an RT detects by itself, without a contact, and an opening
  that the RT reports before its contact does: `device`.
- A switch point that a linked partner passes on: `device` until Block 8.
- A turn up by hand from the window-open temperature within 5 minutes
  after a window closed: `window`.
- A hand that ends a boost on the programme's temperature: `end`.
- A contact's change during a connection loss of under 5 minutes counts as
  recent from when the server sees it.

### Not measured or not known

- How an RT and a WT show a turn of the wheel in L, and in which order.
- Whether a programme or preset edit moves the setpoint at once,
  away from a switch point; what the eco switch does.
- Every time window of the rules; they start as constants ("Measuring comes last").
- The writer's cost with one more index on a Pi 1, and the web UI's conflicts
  when Apartments merges.

Size, estimated, for 10 rooms and 25 devices: about 150 setpoint changes a day,
two thirds the programme's, under 1 MB at 30 days. The rules can be tried
on a copy of a real store's log, if the owner gives one.

### The borrow

Apartments' commit "feat(store): Devices and their lives,
room and life on log rows" holds the room part.
Its names and wording are kept, so that most of it merges by itself.

- Taken: `LineRoom` (`engine/queue.go`);
  `event.room` and its setting in `audit.go`, `commands.go`,
  `confirm.go`, `drift.go`, `resend.go`, `server.go` (`metadataRoom`);
  `roomIDs` and `roomRowID` (`vwt.go`); `Room.ID` (`store/rooms.go`);
  `Event.RoomID` and its column (`store/events.go`).
- Left out: `devices`, lives, `device_id`, `syncDevices`, `deviceOf`.
  A device's room comes from the Cube's metadata, in `remember`.
- On today's `feat/0.21` all of it applies but `store/events.go`,
  whose insert is now in `insertEvents`: that call is changed by hand.
  Nothing was compiled or tested.

### Neighbouring work

**AP SetpointModes:** its Blocks 1 to 3 (#899, #901, #898) are merged into
`maint/0.18`, Block 4 is on `main` too. 1 to 3 change `confirm.go`, `resend.go`
and `rooms.js` and reach `feat/0.21` through the upward merges; after them a
confirmed `auto` write wants the setpoint too, and the stepper keeps auto.
Its Block 5 (0.20) touches the room tile.
The all-Cubes page and AP HouseSettings are for 0.21 too and touch the room tile
and the log; whoever adds a migration second takes the next number.

## Implementation Plan

For every block:

- A worktree and branch of its own, one pull request into `main`, which took
  `feat/0.21` in (Block 2 went there); `main` is merged in, never a rebase.
- Commits signed, naming `AP SetpointHistory v<x.y>, Block <n>`,
  `Assisted-by:` last, no `Co-Authored-By`.
- Its docs, tests and fragment `CHANGELOG.d/0.21/<Heading>/<slug>.md` (D12).
- Tests by the kit (`docs/testing.md`), against the fake Cube. Focused ones run
  here at `nice -n 10` with `MASSIMO_ENV_FILE=/dev/null`, with `gofmt -l .`,
  `go vet`, `./tools/helpers/...` and `GUIDELINES/shared/tools/check`.
- Whole suites run in CI, by a manual run or a draft pull request.
- Nothing is written to a real Cube without the owner's go.

Order: 1 last, before 0.21 is released; D12-A's pull request before 2; 2 → 3 → 4 → 5;
6 and 7 after 5, 7 after 6.
In the base before Block 3: AP SetpointModes' Blocks 1 to 3;
before Block 7: its Block 5.

### Block 1: Measure

The owner acts at real devices; the agent only reads the log.

1. Turn an RT, then a linked WT: what changes first, how much later,
   and how long after the turn.
2. Open and close a window, with a contact and, if at hand,
   at an RT without one.
3. Press an eco switch.
4. Let a boost end by itself; restart nothing.
5. In a room with linked devices, watch a switch point: does a partner
   pass the new temperature on before the other device's own switch?
   And restart the Cube: what do the devices show first?
6. **Radio writes, only with the owner's separate go:**
   one edit of a week programme and one of a preset, away from a switch point.
7. From the results, correct the constants:
   how long a request is kept, how soon a contact's change counts,
   the distance to a switch point (`roomorder.Grace` is 5 minutes),
   how long a mode's row completes an unseen setpoint's,
   how long devices and rows fold.

Result: a NOTE of this plan with the values,
and the findings in `docs/cube-protocol.md`, with placeholders only.
A corrected constant is a commit of its own, with its test; the rule for a
programme or preset edit goes where it never happens.

**Verification:** each of items 1 to 6 has a result in the NOTE,
or says "not measured" and what the rules then assume;
no release of 0.21 before that.

### Block 2: Store

1. D11-D: 0300, the first number of the next block; the rule stays.
2. `migrations/0300_log_setpoints.sql` and `.down.sql`,
   `min_reader` unchanged at 202:
   - `log.room_id` and `log_room_time`, word for word as in Apartments'
     `0300_devices.sql` (0400 once it moves). That index is for Apartments alone: the list is
     ordered by id, and with it SQLite still walks the whole Cube;
   - `log.set_by TEXT`, NULL but on setpoint changes (`source` is taken);
   - `log_set_room ON log (cube_id, room_id) WHERE set_by IS NOT NULL`,
     for a room's list, and `log_set ON log (cube_id) WHERE set_by IS NOT NULL`,
     for the list without a room;
   - the down part drops the indexes, then the columns.
3. `store/events.go`: `Event.RoomID`, `Event.SetBy`; `EventQuery` gets the room
   and the setpoint filter. `eventsQuery` writes the literal
   `set_by IS NOT NULL`, or SQLite cannot use the partial indexes.
4. The borrow (see "The borrow"): room rows are written from here on.
5. `storedEvent` (`log.go`) carries both.
   A line whose room row a restore removed is written without its room
   (`clearGone`, borrowed from Apartments for the room alone),
   and the rooms are read again after a restore without a restart.
6. `go test ./internal/store -run TestStoreSQL -update`;
   `tools/store-fixture/make.sh` sends what gives a later release's dump
   a value in the new columns.

Docs: `docs/store.md` section 5 (columns), and in section 7 what a
restore of the history without the Cubes does with a line's room.
Fragment: `Changed/`, the log keeps each line's room.

Tests: `migrate_test.go` (`TestStoreSQL`,
`TestMigrationFilesNamed`), `releases_test.go`, `downgrade_test.go`;
an additive-migration test as `TestSessionHandoverMigration`
(`handover_test.go`); `restore_test.go`: history without the Cubes leaves
`room_id` NULL where the room is missing;
`TestEventsPageQuery` names the expected index of a room's list
(`log_set_room`), the list without a room (`log_set`)
and a device's (`log_cube_serial`);
`internal/server` for the borrowed rooms, one test per kind of room event.

    go test -count=1 ./internal/store
    go test -count=1 ./internal/server -run 'Log|Confirm|Resend|Drift'
    go test ./internal/store -run '^$' -bench 'WriteEvents|EventsPage'

The benchmarks run before and after.
On a Pi 1 (`make store-bench`) only with the owner's go.

**Verification:** a store of each release migrates and goes down again;
each of the three lists reads its named index;
the writer's time is in the pull request.

### Block 3: Who sent it

Sources 1 to 3.

1. `engine/queue.go`: `Command.Asked` and `Options.OnRadio`, which is called
   before a radio line is sent and told its result, a resend after `r:` too.
   `cubeio.Writer.Asked`; `runtimes.go` sets the hook.
2. New `internal/server/asked.go`: the record, in memory under its own mutex,
   per device: user ids or proxy address, what was asked, `via`, the command,
   the time of the send, spent or not; dropped after its time.
   It is taken back only where `cubeio.Reached` would be false: the Cube
   discarded the line, or it was never written. A line sent but not answered
   may have reached the devices and stays.
3. `Asked` is set by the writers named in Analysis;
   `proxyCommand` returns the client's also for a Cube without a store row,
   and its row gets the decoded temperature, mode and room.
4. New `internal/server/setby.go`: the state row's source, asked from the pump
   before `rt.remember`. The record's command becomes the row's `Command`.
   A row that completes a change of the same device takes the earlier source.
5. Names go **only** into fields Apartments already blanks: `By`,
   `EffectiveUser`, `RealUser` (from the row's user ids); the proxy's address
   into `Summary["remote"]`, "restore", "placement", "link", "programme" or
   "preset" into `Summary["via"]`. The one new field is `set_by`.
6. The stream's copy of the event names its user too (`nameUser`).

Docs: `docs/api-v1.md`, the log's event; `user=<name>` now also returns the
device rows that user caused.
Fragment: `Added/`, a setpoint change in the log says who asked, and the log's
user choice finds it.

Tests: new `internal/server/setby_test.go`, with `fc.SetState` giving the
setpoint first and the mode later, for manual and for auto (the fake sets both
at once): API device and room setpoints; a preset in auto; a boost; a proxy
`s:` to a room; a re-send keeps its user; the room check says `server`;
restore, placement, link; a programme and a preset edit; linked partners;
two users, the newer wins; a discarded line leaves no source;
a sent, unanswered line keeps it.
`internal/engine` for the hook (a held command is told at its send).

    go test -count=1 ./internal/engine ./internal/cubeio
    go test -count=1 ./internal/server -run 'SetBy|Confirm|Resend|Drift'

**Verification:** on the fake Cube, a room setpoint of a named user
gives each member's row `set_by` `user`, that name and the command.

### Block 4: What nobody sent

Sources 4 to 8, with the constants of "Measuring comes last".

1. The last known setpoint, mode and end per device, beside `rt.last`, filled
   at a start from the newest stored state with a valid value (a new read in
   `store/events.go`). A row is a setpoint change only where one of them
   differs; its `changes` then go from the last known value.
2. `end`: `noOnes` (`cubelan/times.go`) is unexported; `StateTimes` gets a way
   to say that a value ended by itself. A boost that ran over a switch point
   ends at the programme's new temperature, which is `end` too.
3. `window`: a contact of the room changed just before, by the snapshot's
   `Times(rf).Fields["window_open"]`, not by the pump's order.
   On opening the setpoint goes to the device's window-open temperature;
   on closing back to the one before, or away from the window-open temperature,
   or to the programme's temperature now.
4. `program`: mode stays auto and `devclock.Switches(w, from, to)` lists a real
   switch point near now whose `To` is the new setpoint, by the Cube's time
   (`CubeClock`) and the device's offset (`internal/devclock`).
   `roomorder.Following` only compares temperatures, and `devclock.Match` also
   wants `From` to equal the old setpoint, within 3 hours.
   It holds in a boost that began in auto too, and a switch point explains one
   change of a device: a turn back to its temperature is not the programme's.
5. `device`: what remains while the server was watching.
6. `unseen`: only a difference in a device's **first** valid state after a gap;
   from its second the normal rules. A gap begins at `EventDisconnected` (on a
   resumed held connection the state line comes before `EventConnected`,
   `resumeHold`), at a server start, and where a device had no valid state.
   The routine reconnect (`refresh`) reports no disconnect. A restart of the Cube
   that a user asked for is a gap. A mode's row within 2 minutes completes an
   unseen setpoint's; no other source needs that.

Docs: `docs/api-v1.md`, the values of `set_by` and how sure each is.
Fragment: `Added/`, the log says what else changed a setpoint.

Tests: `setby_test.go`, one case per row 4 to 8 of the table, with
`fc.SetState`, `fc.SetClock`, `reported` false; and:
Auto pressed in auto just before a switch → `program`;
manual 21, then a boost that ends → `end`;
manual 21, a window opens and closes → `window`;
setpoint → none → the same value: no change;
a changed value after a restart is `unseen`, the next one is not;
`cubelan/times_test.go`.

    go test -count=1 ./internal/server -run 'SetBy|WallReset|AutoReset'
    go test -count=1 ./internal/cubelan

**Verification:** on the fake Cube each source appears once,
and a server restart adds no entry for unchanged devices.

### Block 5: API

No new route. `GET /api/v1/log` and `GET /api/v1/cubes/{sn}/log`,
capability `read` as today:

- `setpoints=all` — setpoint changes alone;
  `setpoints=no_program` — without the week programme's (D3-D).
- `room=<room_uid>` — a room's lines. A number would not be unique
  over several Cubes, and a Cube uses a deleted room's number again.
- Each such line carries `set_by`.

An unknown uid answers an empty page, as an unknown user does;
a deleted room's uid stays valid.

1. `parseLogQuery`, `storedLog`, `filterEvents` (`log.go`), the uid looked up
   among deleted rooms too (`store/rooms.go`). Both filters hold on the
   memory's ring, so that no Cube answers with everything; there a device's
   event needs its room too.
2. `docs/api-v1-openapi.yaml`, `make api-types`, `docs/api-v1.md`.

Fragment: `Added/`, the log's filters for setpoints and a room.

Tests: `log_api_test.go` (both routes, with and without a store,
`since`, `before`, `limit`, `after`, bad values, an unknown uid, a deleted
room and a new one with its number), `openapi_test.go`.

    go test -count=1 ./internal/server -run 'Log|OpenAPI'
    go test -count=1 ./tools/apitypes

**Verification:** `setpoints=all&room=<uid>` answers that room's
setpoint changes alone, on both routes.

### Block 6: Web UI, the special view of the log

1. New `src/shared/setpoints.ts`: the fold, the words of an entry, and the
   paging. New `src/log/Setpoints.tsx`: the view inside the log's page.
2. An entry: time · from → to, the mode where it changed · source.
   For example "19:42 · 19.0 → 21.0 °C · Anna",
   "17:30 · 17.0 → 22.5 °C · At the device (RT Window)".
   "At the device" has a help text (D4-A). A request without a name, as in a
   house without users, reads "By Massimo"; a proxy "Proxy" with its address.
   "Someone else" is for Apartments' scoped reader only.
3. It shows the room or device of its address, with the log's reach dropdown,
   unchanged (newest 20, 10 minutes, 1 hour, today, week, month, all), "Older",
   and the switch "Week programme", on by default.
   Kind, source and level are not offered there.
4. The API's limit counts rows, the view counts entries: "newest 20" is 20
   entries, asked on with `before=` until they are complete or the log ends.
   An entry is complete once a row older than it by the fold window is read.
5. Its address holds `setpoints`, `room`, `device` and `range` (`address.ts`),
   so that reload and back work. `store.ts`: its query and its live lines take
   the two filters, in as few lines as the view's own file allows.
6. Texts in all six languages of `internal/server/ui/i18n/`.

Docs: `docs/ui.md`, the log.
Fragment: `Added/`, the log's view of setpoint changes.

Tests: new `tools/ui-test/test_setpoints.py` (by its address: folding of a room
command, of a programme switch, of partners, of setpoint and mode; 20 entries
over more rows; reload, back, the switch, Older, a live line),
`test_log.py`, `test_log_updates.py`.

    make ui ui-check
    go test -count=1 ./tools/helpers/... ./tools/ui-test/idioms

and those UI test files in all four cases.

**Verification:** a reload shows the same view; one room command to two devices
is one entry; the switch removes the programme's entries and keeps the others.

### Block 7: Web UI, dropdown

1. New `src/rooms/SetpointList.tsx`, with Block 6's fold and entry.
2. "Setpoint changes" in the ⋯ of the room tile (`Tile.tsx`) and of an RT's or
   WT's row (`Devices.tsx`); a virtual WT's row has none, since the log holds no
   rows of it. It opens in place (`MenuItem` with `keepOpen`,
   `src/shared/menu.tsx`, not changed); one line each to hang it in.
3. It asks with `setpoints=all` and the room or device, and on with `before=`
   until 3 complete entries and the last hour are covered, or the log ends.
4. **More …** opens Block 6's view.

Docs: `docs/ui.md` "Rooms". Fragment: `Added/`, the list of setpoint changes.

Tests: `test_setpoints.py` (3 entries over more rows; more within an hour;
More …; keys; no entry at all; a viewer; no item on a virtual WT),
`test_room_more.py`; all four cases.

    make ui ui-check
    go test -count=1 ./tools/helpers/... ./tools/ui-test/idioms

and the two UI test files (`docs/ui-testing.md`).

**Verification:** in a room's ⋯ a command of the user shows with their name,
and More … opens that room's view.

### Block 8: A device that follows a linked one

Decision D13-A (owner, 2026-12-28): the log names the linked device.
Seen on a real Cube: where the devices of a room hold different week programmes,
an RT goes to its own programme's temperature and is set back by the WT
50 s to 2½ minutes later, or takes the WT's switch up to 3 minutes after it.
Both read `device`, a hand nobody had there.

1. A new source `linked`, judged in `setpointSource` after all the others and
   just before `device`, never after a gap, only for a row whose setpoint
   changed and whose mode did not. Another RT or WT of the same room, watched
   (no gap), is known to hold the new setpoint, both are in auto,
   and one of these holds:
   - **it follows:** that device came to this setpoint by its own `program`,
     or by following another one's, whose switch is at most 5 minutes ago,
     nobody turned this device away since, and its own programme
     has no switch to this setpoint about then;
   - **it is set back:** this device's own last setpoint change was `program`,
     at most 5 minutes before, away from the setpoint it returns to,
     which the other device held all the time and its own programme
     says too, at that switch point and still 5 minutes from now.
     Devices with one programme switch minutes apart: one that is only late
     sets nothing back, and the hand that turns another back stays `device`.
2. "Known to hold" is the pump's own record (`rt.known`), not the snapshot,
   which can be ahead. Where both devices' rows come from one reading,
   the follower's may be handled first: the other's state in the snapshot counts
   too where its own programme explains it.
3. A turn by hand is **not** `linked`, but for the case below: it shows at both
   devices, and each row stays `device`, which the page folds into one entry.
   Nor is a change that follows a request, a window or an end: they have rules.
4. The row names the other device: `summary.partner`, its radio address,
   the WT first where more than one fits.
5. `setpoints=no_program` leaves `linked` out too:
   it is always the work of a week programme.
6. Page: "Follows {device}", the device by its kind and name as in
   "At the device (…)", "Follows a linked device" where it is not known.
   Six languages. An entry of several rows names what its first row follows.

Cannot be told: a turn by hand to exactly the setpoint of a device
with another programme within those 5 minutes reads `linked`; and one at both devices, in one reading,
to exactly what one of them switches to then reads `linked` and `program`.
A device that followed and is then set back reads `device`,
as does one set back after an edit of its programme.
A device that moved to another room begins anew, as all do after a server's start.
After a loss of the connection a device is not known to have held its setpoint
all the time, so "set back" waits for its next switch.
A hidden device is never named.

Docs: `docs/api-v1.md` (the table, the filter, `summary.partner`),
the OpenAPI file, `docs/ui.md`; the sentence of Block 1 that such a change
reads `device` goes. Fragment: the text of Block 4's gains the linked device.

Tests: in `setby_unasked_test.go`, two devices of a room with different
programmes: follows; set back; the partner's row second in one reading;
later than 5 minutes → `device`; a hand turn at both → `device` twice,
also with one programme for all and one device late; in manual → `device`;
another room's device → `device`; after a gap → `unseen`; the filter.
UI: one case in `test_setpoints.py`, the name and the fallback.

**Verification:** the rule over the store's six weeks on the owner's host
(read only) names the changes of that room and no turn by hand.

### When Apartments merges

Apartments' own work, noted here for it:

1. Renumber 0300 → 0305 to 0400 → 0405, in documents and tests too.
2. Take `room_id` and `log_room_time` out of its first migration and down part.
   **Git does not report this**: the store would not start (duplicate column).
3. Resolve the conflicts: keep both columns, take its own way to a device's room.
   With Block 2 as built: 8 files, 21 places; `store/events.go` has 7.
   A device's change line: keep its `ev.Device` and our `ev.room`.
4. Guests (D7-A): its scoped log drops `by`, the users and the summary, keeps
   `set_by` and gives back the allowed names. Its stream (`scopedEvent`) drops
   every name, so a guest's own change reads "someone else" live and their name
   after a reload: the stream needs the log's name rule.
   Test that no proxy address and no other name reaches a guest.

### Risks

- A wrong source is worse than none: "At the device" is by elimination.
- A source is decided once; a late report stays wrong in the stored row.
- The record is in memory: a change asked before a restart reads `unseen`.
- `from` as the last known value changes what a log row says today.
- Rows from before the update have no room and no source.
- A line that names a user or command a restore removed while it waited is dropped whole
  (`refusedRow`, `store/events.go`); state rows can now be such lines.

## Proposed commit message

    feat(server): A setpoint that follows a linked device's week programme says so

    The log called it "at the device", though nobody was there.

    File-revision-v1: GUIDELINES/wip/2026-12-25_02-57_AP_SetpointHistory_who_changed_the_setpoint.md::v1.4::2026-12-28::8::Block 8, a device that follows a linked one; Block 1 is measured
    Assisted-by: claude-code:claude-opus-5-6

## Change History

- **v1.4** (2026-12-28): Block 8, a device that follows a linked one (D13-A);
  Block 1 is measured.
- **v1.3** (2026-12-26): Block 4's rules as built, the readings they get wrong,
  two more things to measure; blocks go into `main`.
- **v1.2** (2026-12-25): migration 0300, D11-D replaces D11-A;
  Block 2 keeps a line whose room is gone; the merge with Apartments counted.
- **v1.1** (2026-12-25): measuring moves to before the release, the rules
  start with constants; D11-A and D12-A taken.
- **v1.0** (2026-12-25): first revision, after the evaluation
  and the owner's decisions.
