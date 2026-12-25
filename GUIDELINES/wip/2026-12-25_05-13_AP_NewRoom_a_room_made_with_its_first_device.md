# AP NewRoom v1.1: A room made with its first device

## TL;DR

The page and `PUT …/devices/{rf}` make a new room from a name,
together with the device moved or added into it (roadmap item 18, 0.20).

- new room: impossible → name in the move form and the put form
- request: `room_id` → `room_name`; never both
- id: the server's, lowest from 1 to 254 that nothing names;
  answered as `room_id`
- empty room: never made
- copy of settings: skipped, nothing to copy from
- lines to the Cube: today's move and add; `m:` lists the new room
- Cube with no rooms: dead end → first room offered
- hardware: one confirming run after the build, at the owner's go

### Blocks

1. The API: `room_name` in a device's move or add.
2. The page: "New room…" in the move form and the put form.

## Discussion

Taken by the owner, 2026-12-25 (D5-A through the coordinating session):

- **D1-A:**
  a room is made only together with a device moved or added into it,
  never empty.
  `docs/cube-protocol.md` "Moves on the test Cube" (2026-12-09, fw 1.1.3), T1,
  moved an RT into a new room 8: the device's wakeup, the 0x22 of room 8,
  then one `m:` that added room 8 with the RT as master.
  A list written with a new empty room and no device moved was never tried on hardware.
- **D2-A:**
  the server picks the new room's id:
  the lowest from 1 to 254 that `md.Rooms` does not have,
  as the original software does (the comment on `HiddenRoom`,
  `internal/protocol/cube/metadata.go`).
  Hidden rooms count as taken; 255 is `cube.HiddenRoom`.
  The request gives `room_name` alone; with `room_id` it is refused (400).
- **D3-A:**
  both forms of the page offer it:
  a device's move form in the room's configuration (`DeviceForm`,
  `ui/src/rooms/ConfigDevices.tsx`) and the form that puts a paired or unlisted
  device into a room (`PutForm`, `ui/src/shared/put.tsx`,
  used by `cubes/Pairing.tsx` and `rooms/Unlisted.tsx`).
  Today a Cube with no rooms cannot place its first device (`put.noRooms`).
- **D4-A:**
  one confirming run on the test Cube after the build, at the owner's own go,
  not part of the blocks: the test RT into a new room and back.
  It leaves one empty room in the test Cube's list.
  Its finding goes into `docs/cube-protocol.md` the day it is made.

- **D5-A:**
  the free id also passes over every id that a device's C line or a device's
  list entry names, so that a new room takes over no device that names its id
  already (what the `list` repair mends).

## Analysis

Found on `main`; `ui/` is `internal/server/ui/`.

The request:

- `PUT …/devices/{rf}` is `updateDevice` (`internal/server/config_api.go`), body
  `{name, room_id, copy}`; `room_id` needs `structure`.
  A listed device goes to `moveDevice` (`planDeviceMove`,
  `runDeviceMove` in `devicemove.go`),
  an unlisted one to `addDevice` (`cubeio.Writer.AddDevice`,
  `internal/cubeio/pairing.go`).
- Both refuse a room the visible room list lacks, `codeRoomUnknown` (404).
  A room without devices counts as visible (`view.Hidden.Rooms`).
- A virtual wall thermostat's address branches off before the body is read and is refused.
- `checkName`:
  trimmed, not empty, valid UTF-8, at most `maxNameBytes` (32).

The new room in the move and the add:

- `cubeio.SettleMasters` (`cubeio/rooms.go`) settles only rooms that `md.Rooms` lists.
  So the room (`cube.RoomMeta{ID, Name}`) is appended to a copy of the metadata **before**
  `moveDevice` or `addDevice` run.
  An RT or WT then becomes its master; a window contact leaves 000000 (owner,
  2026-12-08).
- `cubeio.MoveCommands` (`cubeio/move.go`) with no members in the new room:
  the in half's one line is the 0x22; the out half is unchanged.
  The queue (`engine/queue.go`) sends before it the wakeup of the **new room**
  (`z:1e,G,<room>`,
  which no device's C line names yet) and then the device's own (`z:1e,D,<rf>`).
  T1 records the device's wakeup alone;
  T4, Massimo's own move into the then empty room 1, sent both.
  So the lines are today's move and add lines, and only the `m:` differs.
- The copy of settings has nothing to copy from a room without members:
  it is skipped (`withCopy` false: no `configure` needed,
  no `copied` in the answer).
  `holdCopy(uint8(*req.RoomID))` must not be reached with a nil `room_id`.
  The builder checks that `roomBefore` and `before.hold` stay harmless for a room without
  members.
- The `list` repair (`buildList`,
  `repair_api.go`) already makes a room from `room_name` (query parameter) with
  `checkName` and `cubeio.MasterCandidate`;
  its id is the one the device's C line names.
  It stays as it is.
- A room a move leaves empty stays in the list at 000000;
  `DELETE …/rooms/{id}` removes an empty room.
  An id so freed is given again:
  what the room checks keep for the id is dropped when a room is made.
- Not verified: whether a Cube that never held a list sends an `M:` at all.
  Without one the metadata is nil and `updateDevice` answers 503.

The page:

- `sendDevice` (`ui/src/rooms/configuration.ts`) calls `loadRooms()`,
  and so does the stream's `metadata` event (`ui/app.js`):
  the new room appears without new wiring.
- Code that reads `meta.room_id` to mean "a move" must read `room_name` too:
  the question in `DeviceForm`'s submit,
  and `copy` and the "moved" text in `sendDevice`.
- `PutForm` returns on `!room`, its button is off without rooms,
  and an effect resets a chosen room that is not among `rooms`:
  each must let the new room through.
  Its offered device name comes from the chosen room's name.

Docs and neighbours:

- `docs/api-v1.md`
  "Not in version 1" names "creating rooms" (and "Removing devices",
  which exists already).
- AP Apartments (0.22, `feat/apartments`: `config_api.go`,
  `ConfigDevices.tsx`) and AP HouseSettings (0.21, `feat/0.21`:
  `config_api.go`) touch the same files.
  Edits stay few and local:
  a small helper of its own (in `devicemove.go` or a new small file),
  `updateDevice` not restructured.
- No store migration.
  No new route: `docs/api-v1-openapi.yaml` changes only in the body's schema.

## Implementation Plan

Each block is a pull request of its own into `main`.

### Block 1: the API

Branch `claude/newroom-block-1`.

1. `updateDevice` takes `room_name` (`*string`); alone it is a valid body.
   - needs `structure`; with `room_id` → 400 (a new error code only if the
     codes' table and its tests need one: `errcodes.go`'s conventions,
     `err.*` in all six `ui/i18n` files);
   - `checkName`;
   - under the structure lock: pick the id (D2-A; none free → 409),
     append the room to a copy of the metadata,
     run the existing move or add on that copy with the new id;
   - skip the copy of settings; answer with `room_id`.
2. Tests in `internal/server` (`docs/testing.md` as far as "The kit by pattern"
   first; helpers looked up by behaviour, never copied;
   requests through `testkit.Request` or a helper on it;
   `cubewatch` for the lines):
   - a listed RT moved into a new room, and an unlisted device added into one:
     the exact lines to the fake Cube byte for byte, wakeups included,
     and the `m:` line's content (the room, its name, its master);
   - a window contact into a new room: master 000000;
   - the lowest free id with a gap and with a hidden room;
   - refusals: `room_name` with `room_id`, an empty and a too long name,
     no `structure`.
3. Docs: `docs/api-v1.md` (the `PUT …/devices/{rf}` section,
   the masters passage, the error tables if a code is added,
   "Not in version 1") and `docs/api-v1-openapi.yaml` (`make api-types` if a
   component schema changes).
4. `CHANGELOG.d/0.20/Added/claude-newroom-block-1.md`, at most 3 lines.

**Verification:**
`make ui`; `gofmt -l .` prints nothing; `go vet ./...` for linux,
windows and darwin;
`nice -n 10 env MASSIMO_ENV_FILE=/dev/null go test -count=1 -run '<new and touched>' ./internal/server/ ./internal/cubeio/`, with `TestOpenAPICoversRoutes` and the error-code table tests; `go test -count=1 ./tools/helpers ./tools/identifiers`; `GUIDELINES/shared/tools/check`.
The whole suite is CI's.

### Block 2: the page

Branch `claude/newroom-block-2`, stacked on Block 1's; into `main` after it.

1. One shared element under `ui/src/shared/`: a room choice,
   the `Select` of `shared/field` with a last entry "New room…" that shows a
   name `TextField` limited by `NAME_BYTES` (`shared/name.ts`).
   The field takes no focus by itself:
   a closed select moved by the keys would lose it.
   It knows no region (`TestSharedPartsKnowNoRegion`); its row in `docs/ui.md`
   ("How the page is built").
2. `DeviceForm` and `PutForm` use it;
   `sendDevice` and `PutForm` send `room_name` in place of `room_id`;
   the move's question names the new room;
   with no rooms `PutForm` offers the new room at once in place of
   `put.noRooms`' dead end, but only after a read that gave none:
   rooms not read, or a read that failed, offer nothing;
   the control needs `structure` as the room select does (`needs-structure`).
3. Texts in all six `ui/i18n/<lang>.json` (FR, IT,
   NL and PL machine-translated and marked as the files do it);
   `help.deviceRoom` extended.
4. UI tests (`docs/ui-testing.md` first; helpers of `tools/ui-test/helpers.py`,
   none copied; no `wait_for_timeout`),
   at 1100 and 390 px as the suite's cases do:
   - a move into a new room from the move form: the request's body,
     and the new room appears;
   - an add into a new room from the put form.
5. `docs/ui.md`; `CHANGELOG.d/0.20/Added/claude-newroom-block-2.md`.

**Verification:**
`make ui`, `make ui-check`;
the touched UI test files in all four cases with own ports and `UI_TEST_PYTHON`
of the main checkout's venv; `go test -count=1 ./tools/ui-test/idioms`;
in `internal/server` `TestUIPage`, `TestUIFileHeaders`,
`TestSharedPartsKnowNoRegion`, `TestStateWrittenWhole` and the i18n key test;
`GUIDELINES/shared/tools/check`.
The whole matrix is CI's.

### After the blocks

- The D4-A run, at the owner's go (its empty room removed afterwards by
  `DELETE …/rooms/{id}`): two moves, each with its wakeups, a 0x23,
  a 0x22 and one `m:` (with partners in the room left or entered,
  their 0x21s or 0x20s too).
- Retirement at the owner's word; it removes item 18 from `docs/roadmap.md`,
  without renumbering.

## Proposed commit message

For Block 1:

```
feat(api): A device's move or add makes a new room from room_name

For AP NewRoom v1.0, Block 1. PUT …/devices/{rf} with room_name makes a room and puts the device into it in one step, under the lowest free id.

Key changes:
- room_name in place of room_id, needing structure; both together are refused
- the new room is in the list before the move or add, so its master is settled as any room's
- no copy of settings into a room without members; the answer names room_id

Assisted-by: claude-code:claude-sonnet-5-6
```

For Block 2:

```
feat(ui): A new room in the page, made with the device put into it

For AP NewRoom v1.1, Block 2. The move form and the put form offer "New room…" with a name, so a Cube with no rooms can place its first device.

Key changes:
- one shared room choice with a name field for a new room
- the move's question names the new room
- texts in all six languages

Assisted-by: claude-code:claude-sonnet-5-6
```

## Change History

- v1.0 (2026-12-25): first revision: D1-A to D4-A, two blocks; D5 open,
  built as D5-A.
- v1.1 (2026-12-25): D5-A taken; an empty room can be deleted, so an id returns;
  for Block 2: no focus by itself, and rooms not read offer nothing.
