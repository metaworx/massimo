# AP MoveSplit v1.0: One move path

## TL;DR

A device's move is planned before it is run:
a plan half that sends nothing and writes nothing,
and a run half that sends and writes what the plan built.
PUT …/devices/{rf}, the repair "place", and later the replacement on
feat/apartments take the one move path.
Decided: D1-A.

- `moveDevice` → its checks, then plan, then run;
  PUT …/devices/{rf} behaves exactly as before
- plan half `planDeviceMove` → a second wall thermostat refused,
  `MoveCommands`' two halves, the rooms, the room to hold,
  the caller's metadata copy edited (name, room, an entry made,
  `SettleMasters`)
- the room's range and existence → the callers' (departs from the brief)
- snapshot and hidden set in, not the runtime → its test needs no fake Cube
- run half `runDeviceMove` → what `moveDevice` does with the plan today
- `buildPlace` → the plan half and its step helper (D1-A)
- the replacement → onto it after the merge, by "AP Apartments"

### Blocks

1. The plan half and the run half
2. The repair "place" on the plan half

## Discussion

### What the owner asked for

On 2026-12-10 the owner asked, through session "AP Apartments":
split the server's move path into a plan half and a run half,
and merge it into `main`.
`moveDevice` in `internal/server/config_api.go` checks, sends, waits,
edits a copy of the metadata and writes it, all as it goes.
The replacement of AP Apartments (branch feat/apartments, v0.20) runs
as a previewed repair: its preview builds every step without sending,
and its run does what the preview showed.
It cannot call `moveDevice`, so it copied the move's logic,
and its copy got the room master wrong (`placeReplacing`, `masterOf`).
The owner wants one move path that both use.

The brief's rules:
PUT …/devices/{rf} behaves exactly as before;
the existing move tests pass unchanged;
a test of the plan half alone, with no fake Cube, a kit helper where one
fits;
no replacement code on `main`;
no hardware;
the owner merges the pull request.

### What is decided

The owner, 2026-12-10, at the TL;DR gate:
"D1-A", "write code with sonnet subagents and review with opus",
"PLAN++ after an subagent reviewing the plan",
and, for every run from now on,
"run focused local tests [eg. when tests are (re)written or on
significant functional change]. the whole suite still runs on CI".

- **D1-A. `buildPlace`, the other copy of the move in `internal/server`,
  takes the plan half too**, its metadata edit not written,
  since that repair writes none:
  one move path, as CODE_STYLE.md §3 asks
  ("the general form replaces the copies in the same change"),
  and the step helper has a caller on `main` before the replacement.
  (B was `moveDevice` alone, `buildPlace` left a copy.)

### Where the plan departs from the brief

The brief puts three refusals into the plan half:
`room_id` outside 1..255, an unknown room (`rt.hidden().Room`),
and a second wall thermostat.
The plan half refuses only the third.
The range and the room's existence stay with the callers:

- the replacement places a device on purpose into a room whose devices
  are all hidden (`roomOnCube` on feat/apartments: "the new device,
  shown, takes a hidden predecessor's place there"),
  and `view.Hidden.Room` calls such a room unknown;
- the range belongs to the parsing of a request's `room_id`;
  `buildPlace` and the replacement hold a room as a `uint8`.

`moveDevice` and `buildPlace` keep their own checks before the call,
so the order of their refusals stays as it is.

### What is still open

Nothing.

## Analysis

### What `moveDevice` does today

`updateDevice` holds the structure lock, reads the snapshot's metadata
`md` and finds the device's entry, the last one with its address;
a listed device goes to `moveDevice`, an unlisted one to `addDevice`.
`moveDevice(ctx, r, rt, md, idx, c, name, roomID, withCopy)`:

1. Where `roomID` is given:
   - `room_id must be 1..255` (400) outside that range;
   - `room_unknown` (404) where `rt.hidden().Room(md, to)` has no room;
   - `room_wall_thermostat_taken` (409) for a wall thermostat moved into
     a room that has another (`secondWall`), where the room changes.
2. Where the room changes:
   - the capability configure where the copy follows (`withCopy`);
   - members: `md`'s devices in the new room;
   - a thermostat's new room's state read (`roomBefore`), into the
     placement;
   - `beginStructure("move", rf, from, to)`;
   - `MoveCommands(snap, rf, typ, from, to, members, hidden)`;
   - out, then in, each enqueued and waited on, an out without lines
     skipped; after in, the hold where it reached the room
     (`was.hold(rt, cubeio.Reached(cmd, res))`); each result through
     `commandError`;
   - `watchStructure`, into the placement's pending.
3. A copy of `md` with its own device list: the name trimmed where given,
   the room set, and `SettleMasters` of the two rooms where it changed.
4. `writeMetadata`; where the room stayed, an empty placement;
   else `Reread`, `afterWrite`, and the placement's room.

The commands are built after `roomBefore` and `beginStructure` today.
`beginStructure` reads the snapshot and marks the rooms' mismatches as
settling; `roomBefore` reads it and the room's drift state.
Neither changes what `MoveCommands` reads, so building the commands
first sends the same lines; the repairs' run builds before both already.

### The other callers of `MoveCommands`

- `buildPlace` (`internal/server/repair_api.go`): a copy of steps 1 and 2's
  checks, members and commands, with no metadata edit; it takes the
  plan half (D1-A).
- `cubeio.Writer.AddDevice`: the add of an unlisted device, which sends
  and writes inside the writer, with refusals of its own; it stays.
- `backup.(*Plan).planMove`: a restore's move, its members from the
  backup file, in a package that cannot import `internal/server`;
  it stays.

### The replacement's needs

`placeReplacing` on feat/apartments (read, not changed):

- **Its metadata copy is changed already**: the predecessor's entry moved
  to room 0 or removed.
  The plan half checks against the copy, takes the new room's members
  from it and edits it, and never copies again from the snapshot or `md`.
- **Its device may be unlisted**: it then makes an entry,
  `{Type, RFAddress, Serial, Name, RoomID}`, named
  `defaultDeviceName("", c.Type, roomDeviceNames(cp, to))` where no name
  is given.
  The plan half makes that entry itself, so that the replacement needs
  no edit of its own.
- **The caller names the room the device leaves**:
  the listed entry's room, else its C line's.
- **Its steps**: "unlink %s from room %d" where out has lines,
  "link %s into room %d", both rooms into `a.rooms`,
  and `a.hold` the new room for a thermostat.
  `buildPlace` builds the same three things the same way.
- **Its room 0** means "stays where it is": it passes `to = from`.

### The design

In a new file, `internal/server/devicemove.go`
(`config_api.go` is over 1300 lines):

```go
// deviceMove is a device's move as planDeviceMove plans it.
type deviceMove struct {
	rf       cube.RFAddress
	typ      cube.DeviceType
	from, to uint8          // the rooms left and entered; equal where the room stays
	out, in  engine.Command // MoveCommands' halves; none where the room stays
}

func (m deviceMove) moves() bool   // to != from
func (m deviceMove) hold() uint8   // to for a thermostat that moves, else 0
func (m deviceMove) addSteps(a *repairAction) // the repair's steps, rooms and hold

func planDeviceMove(snap *cubelan.Snapshot, hidden view.Hidden, cp *cube.Metadata,
	c *cube.DeviceConfig, from, to uint8, name *string) (deviceMove, error)

func (s *Server) runDeviceMove(ctx context.Context, r *http.Request, rt *runtime,
	m deviceMove, cp *cube.Metadata, withCopy bool) (placement, error)
```

`planDeviceMove`:

- `room_wall_thermostat_taken` (409, the room and the other wall
  thermostat as params) for a wall thermostat where `to != from` and
  `secondWall(cp, rf, to)` finds another, before `cp` is touched;
- members: `cp`'s devices in `to`, the device itself left out;
  out and in from `MoveCommands` where `to != from`;
- the edit of `cp`: the device's entry, the last with its address,
  its name trimmed where given and its room set;
  or, where `cp` lists none, an entry made in `to`, named by `name`
  trimmed, else by `defaultDeviceName("", c.Type, roomDeviceNames(cp, to))`;
- the masters: `SettleMasters(cp, prev, to)` where the entry's room
  changed from `prev`, its room before the edit;
  `SettleMasters(cp, to)` where the entry was made;
  none where the entry's room stayed.
  For PUT, `prev` is the caller's `from`, so nothing changes.
- `cp.Devices` is the caller's own copy; `SettleMasters` copies
  `cp.Rooms` itself.

`deviceMove.addSteps` adds nothing where the room stays;
else the "unlink …" step where out has lines, the "link …" step,
`from` and `to` appended to `a.rooms`, and `a.hold` set where `hold()`
gives a room.

`runDeviceMove` is steps 2 and 4 of `moveDevice`, without the
commands' building: the configure check first, then the sends,
then `cp` written.
`moveDevice` keeps its signature (feat/apartments' `updateDevice`
calls it): step 1's range and room checks, a copy of `md` with its
own device list, `planDeviceMove(rt.client.Snapshot(), rt.hidden(), &cp,
c, cur.RoomID, to, name)`, then `runDeviceMove`.

`buildPlace` (D1-A): its refusals as they are, `room_unknown`
included, its own `secondWall` check gone into the plan half;
a copy of `md` with its own device list, checked and edited but never
written;
`planDeviceMove(…, &cp, c, c.RoomID, listed.RoomID, nil)` and
`m.addSteps(a)`;
the action's literal without `rooms`, and no `a.hold = to` of its own,
so that `a.rooms` stays `[from, to]` in its log lines.
Its members today include the device itself, which `MoveCommands`
leaves out anyway (`linkIntoRoom`), so its lines, steps, rooms and
preview hash stay as they are.

### The test

A test of the plan half alone, in `internal/server/devicemove_test.go`:
the rooms fixture (`fakecube.RoomsFixture`), shaped where a case needs
it with the server tests' `withDeviceIn` and `withRoomMaster`,
through `cubelan.SnapshotOf` or `SnapshotFromLines`, no fake Cube,
no server;
`fakecube.PairingFrom` for a second wall thermostat, its C line before
the L line, as `TestSecondWallThermostatRefused` does.
No local "rooms snapshot" helper: it would copy `cubeio`'s
`roomsSnapshot`, which the guard `tools/helpers` refuses.
Its cases:

- a wall thermostat moved into room 1, whose wall thermostat is
  listed: 409 with the room and the other as params, `cp` untouched;
- a wall thermostat whose `to` is its own room, another listed there:
  not refused;
- a radiator thermostat moved into room 1: not refused;
- a move of a radiator thermostat: its wire lines pinned for one case,
  the rooms, the hold, the entry and both masters;
  the snapshot's metadata unchanged;
- the room kept: no commands, no hold, the name trimmed,
  no master settled;
- an unlisted device: its entry made, named by default or by `name`,
  the room entered settled;
- a copy the caller changed first: room 1's wall thermostat taken out of
  `cp`, then a second one placed there, which `cp` allows and the
  snapshot's metadata would refuse; the in half names no partner taken
  out of `cp`, and room 1's master in `cp` is the new wall thermostat.

No new helper is expected; one that a case needs says why no helper of
the kit could be extended (contract §3, CODE_STYLE.md §3).

### The hand-over to the replacement

For session "AP Apartments", when `placeReplacing` takes the plan half;
the pull request's text says the same:

- **The room's checks are the caller's**: `roomOnCube` as now;
  the plan half refuses only a second wall thermostat.
- **The room the predecessor leaves**: the plan half settles only the
  rooms the moving device's entry leaves and enters.
  `predecessorSteps` settles the room it takes the predecessor out of
  (`cubeio.SettleMasters(cp, room)`), as `removeDevice` settles the room
  a removed device leaves; `masterOf` goes.
- **The snapshot and the copy**: `MoveCommands` reads the old room's
  members and the rooms' masters from the snapshot; only the new room's
  members come from `cp`.
- **The default name** of an unlisted device is the replacement's own
  "<type> <n>"; `addDevice` and the repair "list" name one
  "<room name> <type> <n>" (D200-A).
- **Duplicate entries**: `repairDevice` returns the first entry with an
  address, the plan half edits the last, and settles the room that
  entry leaves.

## Implementation Plan

The plan's v1.0 is committed and pushed alone to `main`.
The code goes on a branch from `origin/main`, `claude/move-split`,
with signed commits, into one pull request into `main`,
which the owner merges.
Each block is written by a Sonnet sub-agent and read by an Opus
sub-agent before its commit (owner, 2026-12-10);
the session checks the diff and the proof.
No hardware, no write to another worktree, nothing on feat/apartments.

Verification, for each block:
`gofmt -l .`; `go vet ./...` for linux, windows and darwin;
focused tests at `nice -n 10`, `MASSIMO_ENV_FILE=/dev/null`,
`-count=1`, in `internal/server`: the new test and the tests of what
moves into the halves
(`-run 'DeviceMove|Move|Place|SecondWall|Settles|RoomRefusalCodes|RepairRefusalCodes|CopyNeedsConfigure|HoldOnlyOnce|StructureNotConfirmed|ConfigEndpoints|RoomCommandAddress|CommandsOfWrites'`),
and `go test ./tools/helpers/`, the guard of copied helpers;
`GUIDELINES/shared/tools/check`.
The whole suite is CI's.
No CHANGELOG bullet: nothing a user sees changes;
the Key changes list says so.

### Block 1: The plan half and the run half

- `internal/server/devicemove.go`: `deviceMove`, `planDeviceMove`,
  `runDeviceMove`, as "The design" says, each with its comment;
  `moves` and `hold`.
- `internal/server/config_api.go`: `moveDevice` checks, copies, plans,
  runs; its signature kept; its comment names the two halves.
- `internal/server/devicemove_test.go`: the test of the plan half.
- `docs/testing.md` only where the test adds a kit helper.

**Verification:** as above; the existing move tests unchanged.

### Block 2: The repair "place" on the plan half

- `deviceMove.addSteps`, with its comment.
- `buildPlace` takes `planDeviceMove` and `addSteps`,
  as "The design" says.

**Verification:** as above, `TestRepairPlace` and
`TestRepairPlaceHoldsTheRoomsState` among the focused tests, unchanged.

### After the blocks

Push, the pull request into `main`, its text with the hand-over,
CI watched with `gh run watch`,
the session's own failures fixed on the branch, a foreign one sent to
its owner.
The plan retires as the branch's separate last commit,
where nothing is left open, so that it retires with the merge.

## Proposed commit messages

- The plan: `chore(aps): +MoveSplit v1.0`
- Block 1: `refactor(server): A device's move is planned, then run`
- Block 2: `refactor(server): The repair "place" plans its move as PUT does`
- The retirement: `chore(aps): -MoveSplit`
- The pull request:
  `merge(MoveSplit/Blocks-1-2): One move path, planned before it is run`

## Change History

- v1.0 (2026-12-10): first revision, from the owner's request through
  session "AP Apartments"; D1-A at the TL;DR gate; read by an Opus
  sub-agent before its commit, at the owner's word, its findings in:
  the room checks the callers', the masters by the entry's own room,
  `buildPlace`'s rooms and hold, the focused tests, the hand-over.
