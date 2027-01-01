# AP HomePage v1.2: A card per Cube and apartment

## TL;DR

The home page shows every Cube as a card in 0.21,
every apartment too in 0.22,
and no Cube has to be chosen first.

- room writes: Cube chosen now → Cube of the tapped tile (released lines)
- badges under ⋯, one shared head
- short choices → sliding switch
- search for Cubes → right `cubes`; "Search again" connects at once
- one stream per Cube → one stream of all Cubes
- a setting → one Cube loaded at a time, for weak machines
- page "Cubes": closed card = room lines, open card = summary, commands, tiles
- own order; row of entries
- Cube choice in the header → gone
- 0.22: apartment cards, Cubes / Apartments / Both

Open: nothing.

### Blocks

1. Room writes go to the Cube the tiles are of (`maint/0.17`)
2. The shared head: badges end under ⋯
3. The sliding switch
4. The right `discover`: part of `cubes`, "Search again" connects
5. One stream of all Cubes, measured
6. The page "Cubes" with a card per Cube
7. The row of entries and the own order
8. The end of the Cube selection in the header
9. Apartments' cards (0.22)

## Discussion

### Decided by the owner

| Id | Taken |
|----|-------|
| D1-A | One page shows all Cubes, once Apartments is in `main`. The release plan sets that order aside for all but the apartment parts. |
| D2-D | ☰ gets no Cube entries: the cards are the selection, on one stream of all Cubes, on every page. |
| D3-A | No Cube icon in the header: the problem list, ⌂ and ☰. |
| D4-B | The search for new Cubes is a button on System settings → Cubes. |
| D5-A | Falls away: there is no ☰ part to build before the page. |
| D6-A | The writes to the wrong Cube are fixed now, on the lowest line where the error is found: `maint/0.17`. |
| D7-A | The page is the owner's cards, with a card per Cube. |
| D8-A | Duty cycle, free slots and the like show in expert mode only. |
| D9-D | The order of the cards is set through ⋯ and in a list in My settings. |
| D10-A | A card's ⋯ links to the whole-house pages, once they exist. |
| D11-F | `discover` means "search again for a known Cube": "Search again" in ⋯ of a Cube that is not connected searches and connects at once; `cubes` includes the right. |
| D12-C | A row with the entries that fit, a section button with all of them, and the switch Cubes / Apartments / Both for who sees both. |
| D13-A | Small screens: the mode is a badge with a menu in the card's head. |
| D13-B | Wide screens: five buttons in the card's head. |
| D14-A | Guests' settings are stored on the server, from the release of Apartments, with a limit on their number. |
| D15-A | One shared head; the existing heads move to it, so badges end under ⋯ instead of left of it. |
| D16-A | The switch: Cubes / Apartments / Both, Light / Dark / System (the sign-in card too), reading speed, "Shown in full". |
| D17-C | Everything ships in 0.21 and nothing of this plan in 0.20, except Block 1, a fix for released lines. The release plan moves the apartment parts (Block 9) to 0.22. |
| D18-C | A server setting "Cubes loaded at once": All, One or Automatic, the preset. Automatic means One on an ARM machine with one processor core, such as the Raspberry Pi 1 or the first Pi Zero, and All elsewhere. No measurement on the Pi 1 before the release; a later one can only change what Automatic picks. |
| D19-A | ⌂, which leads to the home page, is called "Home". |
| D20-A | The disk of unsaved changes in a card's head is a small disk on the lower right corner of the Cube's icon: it takes no room, and every other sign stays where it is. Among the signs it took a line more on a German phone. Not taken: on the ⋯ button, in place of "connected", as it was. |
| Release plan (owner, 2026-12-25) | 0.20: AppPages and MobileApp Blocks 1 and 7. 0.21: this plan, HouseSettings and the setpoint history. 0.22: Apartments. It sets aside the "after Apartments" of D1-A and the "from the release of Apartments" order for all but the apartment parts. |

### Open decisions

None.

## Analysis

Read on `feat/0.21`, since merged into `main`, unless a branch is named;
`ui/` stands for `internal/server/ui/`.
Nothing was run, and nothing has been tried on a real device.

**Wrong Cube.**
`base()` (`ui/app.js`) gives the path of `state.serial`, the Cube chosen.
The tiles are those of `state.roomsOf`,
which follows only once the new Cube's rooms have been read (`readRooms`).
`selectCube` changes the first at once.
In between, and in every loop that crosses an `await`,
a write can name the other Cube.
Writers, all through `base()` or `devicePath`:

| File | Writers and reads |
|------|-------------------|
| `ui/rooms.js` | `setpointRequest`, `setLock` (also `lockRoom`'s loop), `deleteRoom`, `wakeRoom` (0.19 and up) |
| `ui/tiles.js`, `ui/app.js` | `sendPreset` and `presetTemps` through `deviceDetail` |
| `ui/src/rooms/House.tsx` | `houseRequests`, a loop over rooms |
| `ui/src/rooms/configuration.ts` | `openConfig`, `sendRoomName`, `sendRoomConfig`, `sendDevice`, `sendProgram`, `reloadProgram`, `sendCopy` (a loop) |
| `ui/src/rooms/Devices.tsx` | new batteries, the virtual WT's settings, lock, the device's repair path |
| `ui/src/rooms/send.ts` | `removeFromCube` |
| `ui/app.js`, `ui/src/rooms/Devices.tsx` | `deviceDetail`'s cache `state.details`, keyed by radio address; `useDetail`, `VirtualSettings` |

**Tile state.**
`selectCube` empties `state.ui` while the old tiles stay drawn,
and `loadCubes` changes `state.serial` without emptying anything.
`roomUI` (`ui/rooms.js`) is keyed by room number alone,
so a tile of the other Cube with that number takes over pending value, timer,
wait, running write, result, holiday form and configuration.
A stepped value still waiting is dropped at the switch:
its timer finds a fresh state with nothing to send.
An answer that arrives after the change marks and writes the other Cube's tile
(`awaitMembers`, `showTileResult`, `rooms.result`).

**Details.**
A virtual WT's radio address is given per Cube (`VirtualAddresses`,
`internal/view/vwt.go`), so it repeats across Cubes.
`state.details` can then show one Cube's values as the other's,
and Save sends them to the other.

The room repair and the put form of Devices without a room use `state.roomsOf`
already; the other actions of that list (Remove, New batteries, Lock,
repair) go through `devicePath`.
`maint/0.17`, `maint/0.18`, `maint/0.19` and `main` all have the writers.

**Heads.**
`.cube-pill` (`ui/src/cubes/Panel.tsx`),
`.device-badges` (`ui/src/rooms/Devices.tsx`) and `.panel-badges`
(`ui/src/shared/fold.tsx`, `ui/src/admin/Users.tsx`,
`Panel.tsx`) are three classes for badges that move to a line of their own,
and all end left of ⋯.
Card heads (`.section-badges`) put them at the left on a phone.

**Discover.**
`includes` (`internal/server/auth.go`) has a page copy,
`CAP_INCLUDES` (`ui/src/model/cap.ts`), which `TestIncludes` compares,
and the hint `cap.included` speaks of restarts alone.
`POST /api/v1/cubes/discover` only searches (`postDiscover`).
A client between two dials waits for a backoff that `wakeDial` ends
(`internal/cubelan/client.go`).
A held connection is not dialled anew (`hold.go`):
there a search helps only where it finds the Cube at another address.
Cube settings open for `cubes` or `pair` (`ui/src/shared/menupages.ts`),
so operators do not reach them.

**Stream.**
`main` has one stream per Cube (`GET /api/v1/cubes/{sn}/events`),
and the page holds the chosen Cube's (`connectEvents`).
Server events (`logServer`,
`cube_found` among them) and notifications (`streamNotification`) are copied
into every Cube's stream.
`origin/feat/apartments` merges streams (`internal/server/apartment_events.go`):
one subscriber per Cube, a cursor with a part per Cube, resync per Cube;
it carries the events of the held rooms only (`aptKinds`, `holdsRoom`).

**What AP HouseSettings expects** (read on `main`).
It reads this stream and no second one, needs the end of the Cube choice,
and links both its pages from a card's ⋯ with `?cube=<serial>`.
Its run sends the events `config_run` and `config_run_room`,
each naming its room.
Block 5 meets this by carrying every event of each Cube's ring,
with no list of kinds, so new kinds arrive without a change,
and by naming the Cube in each event and in each resync,
so that the page can read that Cube's run again.
Block 6 meets it with a ⋯ menu that takes further entries (D10-A).
HouseSettings adds the two links itself.
Under One (D18-C) its pages, which show all rooms of all Cubes,
either load every Cube while open or go one Cube at a time;
that plan decides.

**Page state.**
`state.rooms`, `state.unlisted` and `state.roomsOf` hold one Cube.
`state.ui` and `house.ticks` (`ui/src/rooms/store.ts`) are keyed by room number,
and numbers repeat across Cubes.
There is one House panel.
`rooms.result` finds a tile by `.room[data-id]`.
Forms, configurations and repairs are keyed by serial already.

**Settings on the server.**
`preferences` is held by manager, operator, viewer and `integration`.
A value holds 64 KiB at most;
the number of keys has no limit (`internal/store/preferences.go`).
On `origin/feat/apartments` a guest role may hold `preferences` (D60-B of AP
Apartments), and the default role `guest` does not.

**Valves.**
A virtual WT's `valve_pct` is the highest of its RTs,
those long silent included (`internal/view/vwt.go`).

## Implementation Plan

For every block:

- A worktree of its own; commits signed,
  naming `AP HomePage v1.0, Block <n>`.
- A pull request of its own, titled `merge(HomePage/Block-<n>): <headline>`;
  CI by a draft pull request or a manual run.
- Blocks 2 to 8: base and target `main`, which builds 0.21.
  Fragments under `CHANGELOG.d/0.21/`.
  No block of 2 to 8 has a store migration.
- New texts in all six files of `ui/i18n/`.
- Tests by the kit (`docs/testing.md`, "Which helper do I need?";
  `docs/ui-testing.md`, section 1).
- Before a push: `make ui`, `make ui-check`, `gofmt -l .`,
  `go vet` for linux, windows and darwin, the focused tests at `nice -n 10`
  with `MASSIMO_ENV_FILE=/dev/null`,
  `go test ./tools/helpers/... ./tools/ui-test/idioms` where the branch has them,
  and `GUIDELINES/shared/tools/check`.
  The touched UI test files run in all four cases, on ports of their own.
- Nothing is sent to a real Cube.

The plan is committed alone, first, on Block 1's branch,
since `commit-msg` refuses a message naming a plan the branch does not hold;
it reaches `main` with the upward merges, or is committed there alike.

### Block 1: Room writes go to the Cube the tiles are of

Branch `claude/homepage-b1-right-cube`, base and target `maint/0.17`.

1. `fetchRooms` stamps every room with its Cube's serial,
   `cubeSerial` (not `cube`:
   `inApartment` on `feat/apartments` tests `room.cube`).
   `roomPath(cube, id)`, `devicePath(cube, d)` and `deviceDetail(cube, d)` name
   the Cube.
   `base()` stays for what is of the chosen Cube (the log).
   The declarations in `ui/src/plain/` follow.
2. What is keyed by room number is keyed by Cube and room:
   `state.ui` (`roomUI`), `house.ticks` and `rooms.result`.
   - Room writers read the Cube from the room they were given, the stepper,
     `lockRoom`, `houseRequests` and `presetTemps`' read among them.
   - Device writers take `state.roomsOf` at the tap,
     before their first `await`, dialog or timer.
   - `sendCopy` takes the Cube and the names of its rooms before its loop.
3. What is open on the other Cube's tiles closes as the new rooms are drawn,
   and with it the House panel, whose filled-in values are dropped;
   kept are a pending value, its timer, a running write and a wait,
   under the Cube's key.
   A value stepped on one Cube is sent to that Cube.
   `dropPendingSetpoints` goes through every tile state with a value waiting,
   not the drawn rooms alone,
   or a hidden one would go out under the next sign-in.
4. `showTileResult` for another Cube than the one drawn writes no tile:
   the outcome goes to the page's message line as "<Cube>, <room>: <text>",
   with both names taken at the tap.
   It is shown as a result, never as a waiting state,
   so a later read leaves it (`takeBackStale` takes back states and "not sent"
   lines);
   a "not sent" outcome there must therefore not count as one of those lines.
   A failure stays until another message takes the line or a sign-out,
   the latest five a line each; a success fades and takes no failure away.
   The House panel, Copy, Delete room and the actions of a device without a room
   say their outcomes there too.
   The stream changes rooms only where they are its Cube's,
   and the poll reads the rooms while those drawn are not the chosen Cube's.
5. `state.details` is keyed by the device's path, which names the Cube:
   `deviceDetail`, `useDetail` with its `again()`,
   and the deletion in `send.ts`.
6. Docs: `docs/ui.md` "Rooms" (a write goes to the Cube of the tile it was made
   on), its `cubePath` row, its paragraph on `state.details`,
   and the header of `ui/src/shared/path.ts`.

Fragment: `CHANGELOG.d/0.17/Fixed/claude-homepage-b1-right-cube.md`.

Tests: a new `tools/ui-test/test_room_cube.py`.
The second Cube of `test_cube_page.py` never connects,
so its rooms are stubbed with the first Cube's room numbers,
the answer held where the old tiles are to stay.

- Room settings, week programme and the device form are opened before the second
  Cube is chosen; MANU, SET, lock, Delete room and each save name the first.
- The stepper, pressed before the choice and pressed after it while the old
  tiles stay: both name the first Cube.
- The House tile and Copy,
  their first write held while the second Cube is chosen,
  name the first Cube to the end.
- With the second Cube's tiles drawn: no tile takes over pending value,
  wait or result; a late answer shows on the message line.
- A virtual WT of each Cube with one radio address: each shows its own settings
  and saves them to its own Cube.

In `internal/server/ui_test.go`, beside `TestStateWrittenWhole`:
`rooms.js`, `tiles.js` and `ui/src/rooms/` call no `base()`.

**Verification:**
the new tests fail on `maint/0.17` without the change and pass with it.

**Upward merges,** each a pull request: `maint/0.17` → `maint/0.18`
→ `maint/0.19` → `maint/0.20` → `main`.
Each takes over the writers its line has added:

| Where | What to take over |
|-------|-------------------|
| `maint/0.18`, AP SetpointModes Blocks 1 and 2 | they rewrite `flushSetpoint`, `chooseSetpoint` and `awaitMembers`: conflicts; the captured Cube stays beside the new mode logic |
| `maint/0.18` and up | `deviceDetail` with `forgetDetails` and `detailReader`: the details and the forgetting by path |
| `maint/0.18`, AP SetpointModes Block 3 | `loadProgram` and `matchProgram` call `base()`: they merge without a conflict and must be changed by hand |
| `maint/0.19` | `wakeRoom`; the message line: `showMessage` has a third argument for a state that the next read takes back, `takeBackStale` takes "not sent" lines and `selectCube` empties the line, and none of the three may take a kept outcome; `dropPendingSetpoints` needs the label from the tap; New batteries is a hook |
| `main`, AP SetpointModes Blocks 5 and 6 | the House panel's "until auto"; `useNextSwitches` of `ui/src/rooms/Presets.tsx`, which calls `base()` twice, once as its key (read on its branch, not yet on `main`) |

Apartments takes this over at its next merge of a line that holds Block 1:
in `ui/src/rooms/route.ts`, `roomRoute` and `deviceRoute` take the captured Cube
for a Cube's room and ignore it for an apartment's;
its `configuration.ts` has one more device write (`/life`).

Whichever of Block 1 and a SetpointModes block reaches a line second
runs both test files there.
The guard in `ui_test.go` catches a `base()` a merge brought.

### Block 2: The shared head

Branch `claude/homepage-b2-shared-head`.

1. `ui/style.css`, one set of classes for a head row, no script measuring:
   - the row is a flow-root box; the name and the signs float left;
   - the end (badges or buttons) floats right,
     after a spacer that keeps ⋯'s place on the first line,
     so that an end that does not fit drops below the spacer to the box's right
     edge, which is ⋯'s;
   - ⋯ lies over the spacer at the top right and comes last in the markup,
     so that the Tab order is: what precedes the row, the end, ⋯;
   - line height and kept width follow ⋯'s own size, also at larger text;
     variables on an element around the row and its ⋯ set others
     (36 px for a card); the gap is smaller up to 480 px;
   - a head without ⋯ keeps no place for it.
2. The Cube's head in Cube settings (`.cube-pill`),
   the device rows (`.device-badges`,
   `ui/src/shared/listrow.tsx`) and the panels of users,
   roles and backups (`.panel-badges`) use them.
   This replaces "right-aligned, left of the ⋯" (D39-E of AP Dropdowns).
   A Cube's source badge and the card heads (`.section-badges`) stay at the
   left.
   The old class names stay on the elements as hooks beside the shared class.
3. Docs: `docs/ui.md` (the header levels and the three heads).

Fragment: `CHANGELOG.d/0.21/Changed/claude-homepage-b2-shared-head.md`.

Tests: `test_head_dots.py` (at 390 px a wrapped badge's right edge equals ⋯'s;
the Tab order), `test_cube_menu.py`, `test_cubes.py`, `test_rooms.py`,
`test_users.py`, `test_server_backups.py`,
and those that read the old classes: `test_unsaved.py`, `test_cube_updates.py`,
`test_battery_words.py`, `test_device_clock.py`, `test_backup.py`,
`test_parts_guard.py`, with `helpers.py`.

**Verification:**
at 320, 390 and 1100 px no badge overlaps ⋯, and wrapped badges end under it.

### Block 3: The sliding switch

Branch `claude/homepage-b3-slide-switch`.

1. `ui/src/shared/slide.tsx`, `SlideChoice`: two to five short options,
   a group of radio buttons with a name, so that arrows and screen readers
   work as for radios.
2. Look: a pill; columns as wide as their labels;
   a filled part behind the chosen one that glides to the next,
   without motion under `prefers-reduced-motion`; a focus ring.
   Options that do not fit in one row wrap; no label is cut.
   Its place and width are measured,
   again when the width or the language changes;
   until then the chosen label is filled itself.
   No dragging.
3. The labels are short, in texts of their own:
   Light, Dark, System; 25 %, 40 %, 60 % for "Shown in full".
   It replaces the lists of Light / Dark / System (`ui/src/shared/mode.tsx`,
   My settings and the sign-in card's ☰),
   reading speed and "Shown in full" (`ui/src/prefs/Settings.tsx`).
   Their help, "only on this device" and stored values stay.
   The list on the apps' connect page (`ui/src/connect/appcard.tsx`) stays.
4. Docs: `docs/ui.md` "Personal settings",
   and `SlideChoice`'s row in "How the page is built".

Fragment: `CHANGELOG.d/0.21/Changed/claude-homepage-b3-slide-switch.md`.

Tests: a helper that picks an option, in `tools/ui-test/helpers.py`
and its list in `docs/ui-testing.md`;
`test_appearance.py`, `test_preferences.py`, `test_login.py`,
`test_toasts.py`, `test_toast_column.py`, `test_dots.py`.

**Verification:**
by keyboard and by tap, in all six languages at 320 px, no label is cut.

### Block 4: The right `discover`

Branch `claude/homepage-b4-discover`.

1. `includes` (`internal/server/auth.go`): `cubes` includes `discover`;
   `CAP_INCLUDES` alike; `cap.included` reworded to fit both kinds.
   No migration: manager and operator keep the right.
2. `cubelan.Client`:
   an exported method that ends the wait before the next dial.
   `postDiscover` calls it, after its run,
   for every served Cube that is not connected.
   A held connection stays as it is.
   A wait ended that way does not double the backoff.
3. System settings → Cubes: the button **Search for new Cubes**, for `cubes`.
4. A Cube's ⋯ (`ui/src/cubes/Actions.tsx`): **Search again**,
   for `discover`, while the Cube is not connected.
   Operators get it with the cards (Block 6).
   The header's search entry stays until Block 8.
5. The right's name in Roles (`cap.discover`) says the new meaning.

Docs: `docs/api-v1.md` (capabilities, roles, the discover route),
`docs/api-v1-openapi.yaml`, `docs/store.md` section 6, `docs/ui.md`.
Fragment: `CHANGELOG.d/0.21/Changed/claude-homepage-b4-discover.md`.

Tests: `TestIncludes`, `capabilities_test.go`;
a discovery test in `internal/server` (a fake Cube paused and resumed,
a long backoff, connected after the POST); `test_discover.py`,
`test_cube_menu.py`.

**Verification:**
a role with `cubes` alone can search;
a fake Cube that is back is connected right after "Search again".

---

**Block 6 waits for AP SetpointModes Blocks 5 and 6** (they come through `main`).

---

### Block 5: One stream of all Cubes

Branch `claude/homepage-b5-all-stream`.

1. `GET /api/v1/events` and `POST /api/v1/events/ticket`, `read`;
   the per-Cube routes stay.
   The ticket is issued and redeemed as a Cube's (`issueTicket`,
   `ticketStore.redeem` in `auth.go`), bound to the all-Cubes stream;
   both routes get their entry in `audit.go`'s route map.
2. The merge of the streams, in `internal/server/merged_stream.go`,
   in the form of `apartment_events.go` on `feat/apartments`:
   - one channel, subscribed to each Cube's runtime by a subscriber of its own,
     under that runtime's lock,
     with one shared end for a client that falls behind;
   - a cursor "<part>:<epoch>-<seq>" joined by ",";
     a part that cannot resume is a "resync" for that Cube alone,
     followed by the state of its devices;
   - replayed events merged by time, each Cube's own order kept;
     keep-alive and nudge as on a Cube's stream.
3. The route gives the merge what differs: the Cubes,
   the part of each (here the serial), the field the part is written in,
   the subscriber's filter, whether it resumes,
   a change of each event and of its id before writing,
   the check at a keep-alive, and a further channel that ends the stream.
4. This route's stream carries:
   - every event of each Cube's ring, without a list of kinds:
     connection, hello, list changes, pairing, restore, slots, clocks, devices
     and rooms among them;
   - the Cube's serial in every event and resync, `cube_serial`
     (`serial` is the device's, `cube` a found Cube's);
     a Cube whose serial is not known yet has none and gets no resync;
   - what every Cube's ring holds a copy of (server events, `cube_found`,
     notifications) once, without a Cube:
     all copies carry one number, the cursor's item "*" the newest written,
     as the first Cube may be the one that cannot resume or is removed;
   - a Cube added or removed, or a serial learned, ends the stream,
     and the client opens a new one.
5. A server without a Cube has no stream, as today.
6. No change of the page yet.

At its next merge of `main`,
Apartments moves onto this merge and drops `aptCursor`, `parseAptCursor`,
`format`, `mergeByTime`, `aptCube` and the subscribe, replay,
resync and live loop of `apartmentEvents`,
and takes the subscriber fields `part` and `goneOnce` from here.
It keeps its members and their checks, its room filter,
its scope rules (`scopedEvent`, the scoped ids, the timer at the end of a stay),
and the field `cube` with the keyed part, so that its API does not change.

**Measurement,** before Block 6 builds on it:
five fake Cubes and three open clients, against today's one stream per client:
resident memory, processor time when idle and under events, delay of an event,
and the time of a page's first reads (each Cube's rooms and devices).

- Always: on the development machine, as a CI job would run it,
  one command, the server held to one core.
  Stop, and ask the owner, where the merged stream costs more than 20 MB of
  memory or twice the processor time (proposals).

The result is in `docs/reports/stream-of-all-cubes-2026-12-25.md`,
within both limits; `make stream-bench` repeats it.

Docs: `docs/api-v1.md` (events), `docs/api-v1-openapi.yaml`,
`docs/reverse-proxy.md` "The event stream".
Fragment: `CHANGELOG.d/0.21/Added/claude-homepage-b5-all-stream.md`.

Tests: `internal/server/all_events_test.go` (two fake Cubes: order per Cube,
resume, resync of one Cube alone,
the same events as the two per-Cube streams,
one copy of a server event and of a notification, a Cube removed,
a key revoked),
`TestOpenAPICoversRoutes` and the capability table's test.

**Verification:**
the tests pass, and the report is within the numbers.

### Block 6: The page "Cubes"

Branch `claude/homepage-b6-cards`, in two pull requests:
first the data per Cube with no visible change (a), then the page (b, with c).

a.
Data per Cube:
   - rooms, devices without a room and the loaded mark per Cube serial,
     in place of `state.rooms`, `state.unlisted` and `state.roomsOf`;
   - tile state, the House panel and its ticks per Cube;
   - a tile is found by Cube and room, never by the number alone;
     ids and radio names in the panel are unique per card;
   - the page reads every Cube and follows the stream of Block 5.

   Every reader of `state.rooms`, `state.unlisted` and `state.roomsOf` changes:
   `app.js` (`refusalParams`, `readRooms`, `clearCubeData`,
   `inRoom` and the structure events' handler in `connectEvents`),
   `rooms.js`, `model/device.ts` `rfLabel`, `rooms/index.tsx` (`forgetGone`),
   `rooms/store.ts` (`takeOpening`, `roomOf`, `planWindows`),
   `rooms/facts.ts`, `rooms/Tile.tsx`, `rooms/Config.tsx`,
   `rooms/ConfigDevices.tsx`, `rooms/configuration.ts`, `rooms/Devices.tsx`,
   `rooms/Unlisted.tsx`, `rooms/House.tsx`, `cubes/flow.ts`,
   `cubes/Pairing.tsx`, `log/text.ts`, `log/choices.ts` and `shared/data.ts`.

b.
The page:
   - Title "Cubes". ⌂ per D19.
     A card per Cube.
   - **Closed:**
     a line per room: flame, actual, set, name.
     The flame is filled where an RT that is not stale reports an open valve,
     an outline where none does, a dash where it is not known (not connected,
     every RT stale, or none).
   - **Open:**
     the temperature summary with the Cube's heating sign,
     the commands for the whole Cube below it,
     then the room tiles (with the flame), then devices without a room.
     On a phone the tiles run edge to edge.
   - A single card starts open, several start closed;
     the browser keeps what was left.
   - **Head,** on the shared head of Block 2: the mode in effect.
     Below 900 px a badge with a menu (AUTO, MANU, Holiday, or "Mixed");
     from 900 px five buttons (ECO, AUTO, COMFORT, MANU, Holiday).
     AUTO, MANU and Holiday fill when in effect,
     dashed where rooms differ; ECO and COMFORT never fill;
     a boost counts as MANU.
     Without `setpoint` a plain sign.
     A choice opens the House panel as a floating box;
     nothing is sent before Send.
   - **ECO and COMFORT** open the panel of AP SetpointModes Block 6,
     "Permanently", "Until" and "Until {time} (then Auto)",
     with rooms, ticks and next switch times of that card.
   - **⋯:**
     the last update, **Cube settings** (of this Cube),
     **Search again** while not connected,
     and links to the whole-house pages once they exist (D10-A):
     the menu takes further entries, which AP HouseSettings Block 9 adds.
     "Search again" can be the only entry an operator has:
     as the Cube connects and ⋯ goes, the focus goes to the card's head.
   - Duty cycle, free slots, pending and the like in expert mode only.
   - A Cube that is not connected shows its last values greyed,
     with the home notice inside its card.
     The note about pending writes moves into the card;
     "Cube read" leaves the pile for ⋯, "Server replied" stays.
   - Viewers see the summary without the commands.
   - Headings: the page `h2`, a card `h3`, its rooms `h4`.
   - Until Block 8 the header keeps its Cube choice:
     choosing opens that Cube's card and scrolls to it, sets the Cube seen last,
     and empties nothing.

c.
**Cubes loaded at once** (D18-C):

   1. Setting `page.cubes_loaded` (`internal/store/settings.go`): `all`,
      `one` and `auto`, the preset.
      It applies at once and needs no migration.
      `auto` is `one` where the build is `arm` or `arm64` and the machine has
      one processor core, else `all`.
   2. API: `GET` and `PUT /api/v1/settings` carry it, with the value in effect;
      another value is refused as a choice (`codeSettingChoiceBad`).
   3. The page learns the value in effect from `GET /healthz`,
      a field `cubes_loaded`,
      as it learns `password_reveal`: at its start and at each poll,
      on an open server and without the right `settings` too.
   4. System settings: a list "Cubes loaded at once" on the Maintenance card
      (`ui/src/maintenance/`), saying what Automatic is now.
   5. Under `one`, the same page and cards:
      - one card is open at a time; opening one closes the other;
      - only the open card reads its rooms and follows its Cube,
        over today's stream of one Cube;
        with every card closed, the stream of the Cube seen last stays,
        for server events and notifications;
      - a closed card shows name,
        connection and problems from `GET /api/v1/cubes`, without room lines,
        flame or mode.
   6. Docs: `docs/api-v1.md` (settings, `healthz`), `docs/api-v1-openapi.yaml`,
      `docs/store.md`, `docs/ui.md`, `docs/user-manual.md`.
   7. Tests: `internal/server/cubes_loaded_test.go` (the values, the refusal,
      `healthz`, a table of `auto` by architecture and cores);
      `test_home_cards.py` under `one` (one card open; rooms read and a stream
      opened for that Cube alone), `test_settings.py`.

   The server still reads every Cube.
   One saves the reads and the stream of the pages open.

Docs: `docs/ui.md` ("Header", "Rooms", header levels), `docs/user-manual.md`,
screenshots.
Fragments: `CHANGELOG.d/0.21/Changed/claude-homepage-b6-cards.md`.

Tests: `test_rooms.py`, `test_send.py`, `test_room_marks.py`,
`test_room_updates.py`, `test_room_cube.py`, `test_header.py`, `test_stream.py`,
a new `test_home_cards.py` (two Cubes with the same room numbers: ticks,
results, events and writes stay with their card), the heading levels and axe.

**Verification:**
with two fake Cubes with rooms, a write from either card reaches only its Cube,
one Cube alone looks and works as a card,
and under `one` a closed card's rooms are not read.

### Block 7: The row of entries and the order

Branch `claude/homepage-b7-order`.

1. The page's row, kept at the top as the settings pages' row
   (`ui/src/chrome/Bar.tsx`): the entries of the cards that fit,
   and the section button with **all** of them.
   An entry brings its card into view and opens it;
   the entry of the card in view is filled.
   On a phone: the title and the section button.
2. The order: **Move up** and **Move down** in a card's ⋯,
   and a list in My settings with the same two per card and "only on this
   device".
   One setting of the `ui` preference, a list of Cube serials;
   unknown ones are passed over, new cards come last.
3. Without `preferences`, and on an open server, it stays in the browser,
   as the other settings do.

The order is one value in the one key `ui`, within its 64 KiB,
so 0.21 needs no limit on the number of a user's keys and no migration.

Docs: `docs/ui.md`, `docs/user-manual.md`.
Fragment: `CHANGELOG.d/0.21/Added/claude-homepage-b7-order.md`.

Tests: `test_home_cards.py`, `test_preferences.py`.

**Verification:**
an order set on one browser shows on a second;
five Cubes' entries and the section list work at 320, 390 and 1100 px.

### Block 8: The end of the Cube selection

Branch `claude/homepage-b8-no-choice`.

1. The header keeps the problem list, ⌂ and ☰.
   `ui/src/header/Choice.tsx` goes,
   with the fold's "cube" step (`ui/src/header/fold.ts`),
   the `.cube-menu` rules and the focus fallbacks to `#cube-choice`
   (`ui/src/rooms/Devices.tsx`, `ui/src/cubes/Panel.tsx`).
2. Cube settings show one Cube: the one seen last
   (`massimo.serial` keeps that meaning only);
   with several Cubes its title row has a choice.
   A card's ⋯ opens it for its Cube.
3. The log's filter lists the Cubes by name instead of "this Cube".
4. The readers of `state.serial`, and what replaces them:

| File and function | Replaced by |
|-------------------|-------------|
| `app.js` `selectCube` | removed; a function that shows Cube settings of a Cube |
| `app.js` `base` | removed; `roomPath`, `devicePath`, `cubePath` |
| `app.js` `init`, `login.js` `afterLogin` | read and write only the Cube seen last |
| `app.js` `loadCubes` | no first Cube chosen; time zones for every Cube |
| `app.js` `loadRooms`, `readRooms`, `connectEvents` | per Cube and the one stream (Block 6) |
| `app.js` `applySettings`, `applyLanguage` | the cards draw their radio budget and clock texts |
| `app.js` `observedSince`, `refusalParams` | the Cube of the device or of the message |
| `home.js` `renderHomeNotice`, `header/HomeNotice.tsx` | a notice per card; "no Cube configured" stays on the page |
| `notify.js` `notifyTitle` | the Cube named wherever there are several |
| `model/cube.tsx` `chosenCube` | removed; the Cube is passed in |
| `header/Choice.tsx` | removed; found Cubes are in the problem list, **Select server** in ☰ |
| `header/clock.ts` `lastReads` | per card, in ⋯ |
| `rooms/House.tsx` `House` | its card's Cube |
| `rooms/store.ts` `openRoom`, `takeOpening` | open the card of that Cube |
| `cubes/index.tsx` `Page`, its `onView("cube")` handler; `cubes/Form.tsx` `openForm` | Cube settings' Cube |
| `cubes/Pairing.tsx` `Joined`, `cubes/flow.ts` `startTick` | that Cube's rooms; the one stream's state |
| `backups/index.tsx` `Page`, `showPage`, `backups/Backups.tsx` `CubeBackup` | Cube settings' Cube |
| `serverbackups/restoring.ts` `toCubeRestore` | Cube settings of that Cube |
| `log/store.ts` `logOfCube`, `loadLog`, `loadOlder`; `log/choices.ts` `settleChoices`; `log/text.ts` `logRoomsOf`, `logText` | the filter's Cube, or the line's |

   (Paths under `ui/` and `ui/src/`.)
5. First start and no Cube: the page shows the notice and, for `cubes`,
   the way to System settings.

Docs: `docs/ui.md` ("Header", "Log", "Cube settings", "In the apps"),
`docs/user-manual.md`, screenshots.
Fragment: `CHANGELOG.d/0.21/Removed/claude-homepage-b8-no-choice.md`.

Tests: `choose_cube` and `cube_item` of `tools/ui-test/helpers.py` go;
the files that use them or `#cube-choice` follow (`test_header.py`,
`test_header_updates.py`, `test_cubes.py`, `test_cube_page.py`,
`test_cube_menu.py`, `test_cube_problems.py`, `test_discover.py`,
`test_menu_fit.py`, `test_sign_out_late.py`, `test_unsaved.py`,
`test_to_top.py`, `test_parts_guard.py`, `screenshots.py`,
`test_connect.py`, `test_login.py`, `test_stream.py`, `test_data_updates.py`,
`test_room_updates.py`, `test_result_line.py`), `test_log.py`;
`docs/ui-testing.md` loses the two helpers.

**Verification:**
`grep -rn "state.serial" ui` names only the Cube seen last;
the header fits one row at 320 px.

### Block 9: Apartments' cards (0.22)

Branch `claude/homepage-b9-apartment-cards`, base and target `main`,
once Apartments is in `main`; a pull request of its own.
Apartments' merge after Block 8 meets a header without a Cube choice:
it keeps a choice for apartments alone until this block.

1. A card per apartment, beside the Cubes' cards, built as theirs,
   on Apartments' room routes.
   The title is "Apartments" for who sees apartments alone.
2. For who sees Cubes and apartments, the switch
   Cubes / Apartments / Both (Block 3) in the row, in the title's place,
   Both at first, the last choice kept in the browser;
   `SlideChoice` gets a form without a visible label for it.
3. The order (Block 7) takes apartment uids too;
   Cubes and apartments are ordered each among themselves.
4. A user limited to apartments gets one stream of all their apartments:
   `GET /api/v1/apartments/events` and its ticket route (proposal),
   on Block 5's merge with Apartments' room filter and scope rules.
   Who sees Cubes uses the all-Cubes stream for both.
5. Guests' settings (D14-A): a migration in 0.22's block (04xx),
   numbered after Apartments' own, gives the default role `guest` `preferences`,
   with its down part; a user may keep at most 32 preference keys (proposal;
   the page uses fewer than ten),
   a further one is refused with an error code of its own.
   `notifications` is a right of its own and is not part of this.
6. ECO and COMFORT for a user limited to apartments: "Until {time}" reads the
   next switch time through the apartment's programme route.
7. The events `config_run` and `config_run_room` pass the apartment's room
   filter (`aptKinds`), as AP HouseSettings Block 10 expects.
8. `GET /api/v1/events` and its ticket stay closed to a scoped user,
   which is Apartments' default for a route without a scope mode.
9. Apartments' own choice ends: `state.apt`, `massimo.apt`, `massimo.aptName`,
   the scoped user's two keys, its entries in the header
   and the apartment's own stream in the page.
   The route `GET /api/v1/apartments/{id}/events` stays.

Docs: `docs/ui.md`, `docs/user-manual.md`,
`docs/api-v1.md` (events, preferences, roles), `docs/api-v1-openapi.yaml`,
`docs/store.md` sections 6 and 9, screenshots.
Fragment: `CHANGELOG.d/0.22/Changed/claude-homepage-b9-apartment-cards.md`.

Tests: `test_home_cards.py` (apartment cards, the switch, the order),
`test_preferences.py`, `internal/store` (the migration and its down part,
the limit), `me_api_test.go`,
a stream test of two apartments for a scoped user (only their rooms,
the end of a stay),
a scoped user refused on the all-Cubes stream, `TestOpenAPICoversRoutes`.

**Verification:**
a guest with two apartments sees two cards that stay current,
and their order shows on a second browser.

## Proposed commit message

    fix(ui/rooms): The disk of unsaved changes lies on the Cube's icon (AP HomePage v1.2, D20-A)

    Among the signs of a Cube card's head the disk took a line more on a German phone, which moved everything below it; on the corner of the cube it takes no room.

    Key changes:
    - A small disk on the cube in the card's head, amber, red after a failed save, no longer among the signs.
    - Tests measure the head with and without it; the test of a press that leaves a form makes the head grow itself.
    - The rooms' page of the manual says where the disk is; plan v1.2 records D20-A.

    File-revision-v1: GUIDELINES/wip/2026-12-25_02-41_AP_HomePage_a_card_per_cube_and_apartment.md::v1.2::2027-01-01::Discussion, Proposed commit message, Change History::D20-A taken and built
    Assisted-by: claude-code:claude-sonnet-5-6

## Change History

- **v1.0** (2026-12-25): first revision,
  after the EVALs and gates of 2026-12-24 and 2026-12-25.
- **v1.1** (2026-12-25): D19-A taken, nothing open;
  Blocks 1 to 5 as built and reviewed;
  `maint/0.20` in the upward merges; the block numbers of AP HouseSettings v1.4;
  0.22's migrations are 04xx;
  base and target are `main`, as `feat/0.21` is retired.
- **v1.2** (2027-01-01): D20-A taken and built on `maint/0.21`:
  the disk of unsaved changes lies on the Cube's icon.
