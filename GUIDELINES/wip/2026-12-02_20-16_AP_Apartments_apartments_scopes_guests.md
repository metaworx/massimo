# AP Apartments v1.2: Apartments, scopes and guests

## TL;DR

Rooms from any Cube are gathered into apartments, whose users see and control those
rooms alone; guests are invited by a link that opens the app.

- Devices: → `devices` with lives; log rows + room and life (Blocks 1–2 done)
- Replacement: predecessor's life ends; active one → room 0 or off the Cube;
  new device → its name and room
- Replaced device back → new life + `device_returned`
- Names → labels per language
- Apartments: key, routes, merged stream
- Access: role → role ∩ scope, refused by default
- Made users: bounded by their maker
- Proxies: switches; alert while apartments have users
- Guests: `guest` roles; invitations by link and QR code
- Login names: e-mail addresses, a rule setting
- Membership `501` until Block 12

Blocks 1 to 8 change access only for owners.

### Blocks

1. Devices and their lives in the store; room and life on log rows (done)
2. Device lives in the API: move, revival, replacement (done)
2a. Replacement and returning devices
3. Device lives in the page: the dialogues, the replacement's question, the return alert
4. Apartments: tables, key, capability, management routes, the membership guard
5. Labels: four tables, the name resolver
6. Label languages setting and the shared `NameField`
7. The apartment view: routes, merged stream, picker
8. Proxy switches and the shared-LAN alert
9. The scope bound: principal, made users, integrations, `me`
10. Route scope modes and the route table test
11. Stream, push and commands for a scoped principal
12. The scoped log window; the membership guard lifted
13. Guest roles: the `guest` flag
14. Login names: e-mail addresses and `auth.user_names`
15. Invitations: server and page
16. The app host and joining from the app
17. Documents, roadmap and follow-ups

## Discussion

The owner's evaluation ran in five rounds (2026-11-28 to 2026-12-02), untracked.
A review of v1.0 followed (2026-12-02), untracked too.
What both settled is written out here, so this plan stands alone.
Every name below is a placeholder (`KEQ0000000`, `JEQ0000502`, `0a0101`, `anna`).

### Decisions taken by the owner

| # | Decision |
|---|---|
| D2-B | Labels on rooms, devices, apartments and roles; a room reads the same in every apartment |
| D3-B | The apartment is the access group; a user is in one apartment or more and gets the union of their rooms; a user in none is unscoped, as today |
| D4-A | A scoped principal keeps only `read` (filtered), `setpoint`, `lock`, `configure`, `preferences` and `guests`; every other capability is dropped while a scope applies |
| D5-A | A key carries its user's scope; a user made by a scoped user is bounded live by its maker's scope; only an unscoped holder of `users` widens or re-parents it |
| D6 | The filter of every surface is reviewed by an agent before it is built (Block 10, step 1) |
| D7-A, D22-A | A scoped user's log: rows of rooms in its scope, from its grant; `log.room_id` and `log.device_id` written with each row |
| D8-A | An integration's user linked to a scoped user takes its scope; a scope on the integration itself is deferred |
| D9-A, D11-A | Massimo enforces; guests live in Massimo and do not use Home Assistant |
| D10-A | The owner sends the invitation; the server sends no mail |
| D12-A | `apartments`, `apartment_rooms`, `apartment_users` |
| D14-C | Every app link on `app.massimo.metaworx.ch` |
| D21-A | Login names take `+` and `'`, up to 254 characters |
| 7.1, 7.2 | One Home Assistant installation; a scoped user sees nothing Cube-level |
| Q1 | When a maker stops being scoped, removed or out of its last apartment, its last effective scope is copied to the users it bounds |
| Q2 | The proxy's lack of sign-in is documented; plus a global and a per-Cube proxy switch, and an alert while a proxy listens and an apartment has a user, settled when either ends or by an owner |
| Q3 | A guest role may hold `guests`, so guests may invite guests; the built-in `guest` does not hold it |
| Q4-A | Each device row keeps the `tenant.id` its key was made with (`key_tenant`) |
| Q5-A | Membership answers `501 scope_not_enforced` until the last access-control block lands |

### Decisions this plan takes as recommended

| # | Taken | In short |
|---|---|---|
| D13 | A | One row per device life; uuid = UUIDv8 of keyed device part (60 bits), keyed Cube part (48), life (14); a new life offered on a move, an ended life on re-pairing, a predecessor by `replaces_id`; never automatic |
| D15 | A | `roles.guest`, set by holders of `roles` |
| D16 | A | An apartment's uuid in the API and a short `key` for people; no `APT` serial |
| D17 | A | A label lives as long as its target's row |
| D18 | A | One label table per target type, strict foreign keys |
| D19 | A | Role labels without seeding |
| D20 | A | `labels.languages`, empty by default; one shared `NameField` with a globe and a count |
| D23 | A | `auth.user_names`: `any` (default), `email`, `email_mx`; checked when a name is made |

### Decisions on Block 2's open questions (2026-12-03)

The NOTE on how Block 2 went asked six questions; the owner answered them on
2026-12-03. The orchestrator numbered its three questions D4 to D6; they are D24 to D26
here, since D4-A, D5-A and D6 above are other decisions. The owner's answer to D24
replaces the NOTE's recommended "no".

| # | Decision |
|---|---|
| D24.1 | Linking a predecessor with `replaces` **ends the predecessor's life** |
| D24.2 | **An active predecessor can be replaced.** Active: the device is in the Cube's device list and has an open, answered life. Before anything is sent the user chooses: **(a) out of its room**: unlinked from every device it is linked with, kept paired, put into room 0 and named `<serial> <type word>` (`KEQ0000000 thermostat`); or **(b) off the Cube**: unlinked from every device, then unpaired. Both are radio writes through the existing configuration and removal writes, bytes only from `internal/protocol/cube`, with the preview, the duty cost and a plan hash, as the restore of Block 2 |
| D24.3 | **The new device takes the predecessor's name and is put into the predecessor's room**; the run applies both, the room move a radio write in the same preview |
| D24.4 | **A re-paired original device starts a new life**; a replaced life is not offered for revival |
| D24.5 | **A replaced, hidden device that comes back** (lost, not dead) and reappears on the Cube **starts a new life**, and a warning alert `device_returned` is logged. It is settled automatically when the device leaves the predecessor's old room or is assigned to another room, or by hand through the log's existing settle |
| D24.6 | A predecessor with an open life that is not in the Cube's device list is **hidden**: it is replaced without asking, its life simply ended |
| D25 | Name, labels and room stay an **offer** in the preview; the confirmed run applies name and room (D24.3); labels come with Block 5 |
| D26 | The restore does not cover mode and setpoint |
| R10 | Without `backup`, the restore preview hides the source Cube's serial and `backup_id`; its routes are looked at again in Block 10's review (D6) |
| R11 | `replaces` across Cubes for the same `device_key` is refused with a code of its own, `replaces_other_cube_same_device` |
| R15 | A `replaces` link writes a `device_replaces` log row; a "new" answer writes none, the audit is enough |

How this plan reads them (taken here, 2026-12-03):

- **The Cube's device list** is the visible one (`view.Devices`): a device on the hidden
  list (`MASSIMO_CUBE_<SN>_IGNORE`) or in the hidden room is not in it.
  A device the Cube no longer names at all has no open life (Block 1's sync ends it).
- **The type word** of (a) is a fixed English word, written to the Cube's metadata:
  `thermostat` for both radiator thermostats, `wall thermostat`, `window contact`,
  `eco button`, the words of `i18n/en.json`'s `type.*` keys, the radiator's shortened as
  the owner's example has it.
  Not a key the page translates: the Cube's names are read by every client, the original
  software and Home Assistant's `maxcube` among them, which would show the key.
- **D24.3 with D25:** the preview's `offer` shows the name and the room the run will
  apply, and the steps that apply them; confirming the preview is accepting them.
  The user renames or moves the device afterwards as any device.
  Where the predecessor has no room on this Cube (the hidden room, another Cube),
  the offer has no room and nothing is moved.
- **D24.4 against Block 2's revival:** the sync offers no revival (no provisional life)
  where the last ended life has a successor; it starts an answered life.
- **D24.5's room** is the predecessor's room when its life ended, the one its successor
  took; where it had none, only an assignment to a room, or a person, settles the alert.
  A device removed from the Cube has left the room too.
- **An active predecessor on another Cube** is refused (`replaces_active_other_cube`):
  its writes would go to another Cube and its room cannot be taken; the user parks or
  removes it on its own Cube first.
  A provisional predecessor is refused (`replaces_unanswered`): answer it first.

### Decisions made in this plan

- **P1:** a capability `apartments` manages apartments, their rooms and their users.
  It is seeded for `owner` alone and is dropped from every scoped principal.
- **P2:** the merged stream's cursor is a list of
  `<keyed Cube part, 12 hex>:<epoch>-<seq>`, joined by `,`.
  An unknown or missing part gives `resync` for that Cube alone.
- **P3:** the Home Assistant integration's change (entities that answer `404`
  disappear) is a plan of its own in `metaworx/massimo-homeassistant`, after Block 12.
- **P4:** only a user made while its maker was scoped is bounded by its maker:
  `users.bound_by_maker`, set at creation.
  Putting a manager into an apartment later bounds nobody it made before.
- **P5:** where the command line's `-proxy` fixes the listeners,
  `proxy.enabled` shows `fixed_by` as every fixed setting does, and does not stop them.
  The alert of Block 8 counts them as listening.

## Analysis

### What exists (2026-12-02, `main` at `330108ca`)

- **Rooms** have rows (`rooms`, uuid = `room_uid`).
  Devices have none; the log names them by `device` and `serial` (`store.sql`).
- **The principal** (`internal/server/auth.go`) holds `caps`, `off`, `integration`
  and `actsFor`.
  It is built in `principalFor` and rebuilt in `actingFor` (`onbehalf.go:261`),
  `admittedNow` (`auth.go:965`), `stillActsFor` and `admitPush`.
  `meOf` recomputes capabilities from the role (`login_api.go:636`).
- **Routes** are registered with one capability (`server.go:1554` onward).
  Owner routes check `capOwner` by role (`auth.go:1035`).
- **Restore** places every table in a scope (`store/restore.go:184`),
  and `TestEveryTableInAScope` holds it.
- **The stream** is per Cube: tickets carry the Cube (`auth.go:751`),
  and `subscriber.sees` filters by user, audit, needs and view (`resume.go:61`).
  The log writer batches events (`store/events.go:364`).
- **Guests:** role `guest`, `users.expires_at`, `users.invited_by`.
  `invited_by` is set for every user that is made (`store/users.go:75`).
  `guestOf` compares `u.Role == store.RoleGuest`.
  `adminCapabilities` (`oidc.go:89`) is the list `auto_role` refuses, `guests` included.
- **Login names:** `^[a-z0-9][a-z0-9._@-]{0,63}$` (`store/users.go:59`),
  and `nameChars` (`oidc.go:687`).
- **Proxies:** one listener per Cube with a proxy address (`runtimes.go:291`),
  set by `MASSIMO_CUBE_<SERIAL>_PROXY`, the store or `-proxy`; no switch.
  docs/proxy.md says the proxy has no sign-in.
- **Alerts** a person settles exist (`open_setup`, `logalerts.go:114`).
- **The app** has a launcher intent filter only. **The site** is script-free.
- **Migrations** are at `0105`; the next is `0106`, with a `.down.sql`.

### What Blocks 1 and 2 built (2026-12-03)

- `devices` (migration `0106`), kept in step by `SyncDevices` (`store/devices.go`);
  the answers in `store/devicelives.go`: `ReviveLife`, `AnswerNewLife`, `SetReplaces`
  (the loop check is one recursive CTE, `replacesChain`), `NewLifeOnMove`.
- `POST …/devices/{rf}/life` (`revive`, `new`, `replaces`) and the restore's preview and
  run, `GET`/`POST …/devices/{rf}/life/restore?plan=`, through `s.repair`, in
  `server/devicelife_api.go` (609 lines).
- The Cube writes a replacement needs exist: `cubeio.MoveCommands` (its out half unlinks
  a device from its room's partners, the only links the Cube keeps), and
  `cubeio.Writer.RemoveDevice` (unlink, `t:` with the force flag, the metadata without it).
- Alerts and their settling: `settleRules` in `server/logalerts.go`, `hand` for a person's.
- The NOTEs `wip/2026-12-03_11-16_NOTE_Apartments_v1.1_how_block_1_went.md` and
  `wip/2026-12-03_22-36_NOTE_Apartments_v1.1_how_block_2_went.md` record both runs,
  their departures, and the findings left for later blocks.

### Design summary

- **Device uuid (D13, Q4-A):** a UUIDv8 holding 60 bits of HMAC-SHA-256(`tenant.id`,
  device serial), 48 bits of HMAC-SHA-256(`tenant.id`, Cube serial) and a 14-bit life,
  60 + 48 + 14 + 6 = 128 bits.
  The parts are columns too (`device_key`, `cube_id`, `life`), and searches use them.
  Each row keeps `key_tenant`, so a restore onto a box with another `tenant.id`
  still matches: a sighting looks under the current `tenant.id` first,
  then under each `key_tenant` the table holds.
  The key hides serials from scoped and API-only users,
  not from holders of `settings`, who can read `tenant.id`.
- **Lives:** a life starts at a first sighting, at a re-pairing answered "new",
  at a move answered "new", or at the sighting of a replaced device (D24.4, D24.5).
  It ends at a forget, at such a move, or when another device replaces it (D24.1).
  A re-pairing runs on a provisional life until answered.
  Revival marks the provisional row `merged_into` the ended life,
  and never rewrites the log: reads resolve `device_id` through `merged_into`, one step.
- **Scope:**
  - `own(u)`: the rooms of `u`'s apartments, or **none** where `u` is in no apartment.
  - `bound(u)`, where `u.bound_by_maker` (P4):
    - the maker's effective scope, where the maker is scoped now;
    - else the copy in `user_bounds` (Q1);
    - else the empty set.
  - A chain deeper than 8, or one that cannot be read, is the empty set with a Warn.
  - The effective scope is `own ∩ bound` where both apply, the one that applies
    otherwise. It is `nil`, unscoped, only where neither applies.
  - **An empty set grants no room.**
  - An integration's user takes its linked user's effective scope.
- **Enforcement:**
  - The scope and the D4-A capability drop are computed where the principal is built
    (`principalFor`, `actingFor`), and kept wherever it is rebuilt.
  - Every route is registered with a scope mode, `unscoped` by default,
    so a forgotten route refuses a scoped principal.
  - A scoped principal gets the same `404` for a target outside its scope as for an
    unknown one.

## Implementation Plan

Every block follows the project contract:
- SPDX headers, comments, `fmt.Errorf` wrapping, `slog` levels;
- every text in all six `ui/i18n/<lang>.json`;
- its documents in the same commit: `docs/api-v1.md` and the OpenAPI file,
  `docs/store.md` for a migration (section 5) and a capability or scope (section 6),
  `docs/ui.md` for a part or a card, `docs/user-manual.md` for what a user sees;
- a `CHANGELOG.d/` bullet: `Added` for Blocks 1–7 (2a among them) and 13–16,
  `Added` and `Security` for Block 8, `Security` for Blocks 9–12.

Each migration takes the next free number with its `.down.sql`, places its tables in
`scopeTables`, names every foreign key's `ON DELETE`, regenerates `store.sql`
(`go test ./internal/store -run TestStoreSQL -update`), and adds no release fixture,
which `make release` makes.
No block sends anything to a real Cube.

**The verification after every block**, beside the block's own checkpoint:

- `make ui`, then `MASSIMO_ENV_FILE=/dev/null go test ./...`;
- `make race`;
- `gofmt -l .` prints nothing;
- `go vet ./...` for linux, windows and darwin;
- `make cross-check`;
- for a change under `internal/server/ui/src/`, `make ui-check`;
- for a change under `internal/server/ui/`, `make ui-test`;
- for a migration, `TestEveryTableInAScope` among the tests;
- for a new route, `TestOpenAPICoversRoutes` among the tests.

`make target-test` applies to no block.
`make lan-test` applies to Block 8 alone.

### Block 1: Devices and their lives in the store; room and life on log rows

**Done** (AP Apartments v1.1, Block 1) in
"feat(store): Devices and their lives, room and life on log rows";
how it went is its NOTE.

1. A migration (`0106_devices.sql`, at the time of writing) adds `devices`:
   - `id`, `uuid`, `device_key` (8 bytes), `key_tenant`, `life`, `serial`,
     `rf_address`, `type`, `cube_name`, `started_at`, `ended_at`, `provisional`;
   - `cube_id REFERENCES cubes (id) ON DELETE CASCADE`;
   - `room_id`, `merged_into` and `replaces_id`, each `ON DELETE SET NULL`;
   - the replication columns;
   - unique `(cube_id, device_key, life)` and unique `replaces_id`;
   - an index on `device_key`;
   - a partial unique index on `(cube_id, rf_address)` for rows not ended and not merged.

   The same migration adds `log.room_id` and `log.device_id`, both `ON DELETE SET NULL`,
   with an index on `(room_id, time)`.
2. `devices` goes into restore scope `cubes`.
   The log's columns stay in `history`, which restores alone.
3. A uuid builder (`internal/store/deviceid.go`) with test vectors of placeholder
   serials. It refuses a second serial under one `device_key`, and matches across
   `key_tenant` values as the Analysis says.
4. The snapshot sync keeps `devices` as it keeps `rooms`:
   - a first sighting starts life 0;
   - a forget sets `ended_at`;
   - a name or a room change updates the row.
   The devices already known at the migration are filled at the first start from the
   running snapshot, because the migration has no serials.
5. `store.Event` gains `RoomID` and `DeviceID`.
   The runtime sets them when it emits the event, from its cache of device rows.
   A room's own event (a room setpoint, configuration, programme, rename or repair)
   takes the room itself.
6. `tools/store-fixture/make.sh` gains a request that moves a device,
   so that `columnFates` sees the new columns.

**Verification:**
- store tests: the uuid builder, the sync (first sighting, forget, re-sighting),
  the match under another `key_tenant`;
- a fake-Cube test: a move writes the new room on the next row, and a room setpoint
  writes its room;
- restore tests: `cubes` alone, and `history` alone;
- `tools/identifiers` passes.
### Block 2: Device lives in the API

**Done** (AP Apartments v1.1, Block 2) in
"feat(server): Device lives in the API: move, revival, replacement";
how it went, its departures and the
findings it left are its NOTE. Block 2a changes what it built for a replacement.


1. `PUT …/devices/{rf}` with `room_id` takes `"life": "keep" | "new"`, `keep` by default.
2. A re-paired device whose `device_key` has an ended life on this Cube gets a
   provisional life.
   Its row says `revivable`, with the ended life's name and end.
3. `POST …/devices/{rf}/life` takes one of:
   - `{"revive": <life>}`: the last ended life continues,
     the provisional row is marked `merged_into` it, and a `device_revived` row is
     written; the log is not changed;
   - `{"new": true}`: the provisional flag goes;
   - `{"replaces": "<uuid>"}`: the link, with the predecessor's name, labels and room
     offered. It needs `structure`, and refuses a loop, itself and its own `device_key`.
4. **Restore settings** for a revived or replacing device: the predecessor's comfort,
   eco, offset, valve settings and week programme.
   It is a radio write, with its cost shown before it is sent, through the existing
   configuration writes.

**Verification:**
- route tests against the fake Cube, with the exact lines sent for a restore;
- the rules of `replaces`;
- revival leaves every log row as it was.

### Block 2a: Replacement and returning devices

The owner's decisions D24 to D26, R10, R11 and R15 (2026-12-03), and the findings S1,
S4, S5 and S6 that Block 2 left. Nothing here is sent to a real Cube.

1. **First, the file split (S6):** the restore (`buildLifeRestore`, `settingsOf`,
   `deviceNotes`, `restoreNothing`) moves out of `devicelife_api.go` into
   `devicelife_restore.go`, unchanged, so that the steps below land in files under 500
   lines; the replacement's own code goes into `devicelife_replace.go`.
2. **The loop check (S4):** `replacesChain` matches `id`, `device_key` and `serial`.
3. **Across Cubes (R11):** `SetReplaces` refuses a predecessor of the same `device_key`
   on another Cube as `ErrReplacesOtherCube`, answered
   `409 replaces_other_cube_same_device`; `replaces_same_device` stays for the same Cube.
4. **The predecessor's state:** the answer to `replaces` sorts the predecessor into
   - **ended**: linked, as today;
   - **hidden** (D24.6): an open, answered life not in the Cube's visible device list
     (`view.Devices`), or on another Cube and not in that Cube's list;
   - **active** (D24.2): an open, answered life in its Cube's visible device list;
   - **provisional**: refused, `409 replaces_unanswered`;
   - **active on another Cube**: refused, `409 replaces_active_other_cube`.
5. **The replacement as a preview and a run**, beside the restore and as it is:
   `GET`/`POST /api/v1/cubes/{sn}/devices/{rf}/life/replace?replaces=<uuid>&predecessor=room0|remove&plan=`,
   registered under `structure`, through `s.repair`, with the steps, the duty cost and
   the plan hash; a changed Cube between preview and run is `409 repair_changed`.
   - `predecessor` is required for an active predecessor (`400 replaces_choice_needed`,
     its params the two choices) and refused for any other (`400 replaces_choice_unused`).
   - **(a) `room0`:** the predecessor's move to room 0: `cubeio.MoveCommands`' out half
     for its room (the `r:`s, the 0x23, the 0x21s on both sides), then the metadata
     with it in room 0 and named `<serial> <type word>` (the Decisions' word, a helper in
     `cubeio` beside the metadata writes, refusing a name over 255 bytes).
   - **(b) `remove`:** `cubeio.RemoveCommands` (the unlink, then `t:` with the force flag),
     then the metadata without it, as `DELETE …/devices/{rf}` does.
   - **The new device (D24.3):** where the predecessor had a room on this Cube, the
     metadata names the new device with the predecessor's name, and a move into that
     room (`cubeio.MoveCommands`, both halves) follows the predecessor's step, as
     `PUT …/devices/{rf}` does; a second wall thermostat in the room is refused before
     anything is sent (`room_wall_taken`), as there. The metadata is written once, with
     both devices, where the order of the lines allows.
   - **The store**, once the run's writes went through: the link and the end of the
     predecessor's life in one transaction (D24.1); the cache is reloaded under
     `livesMu`. A run that failed part-way writes no link and answers the failing step;
     the Cube's state is re-read as after any repair.
   - **The restore after it:** `settingsOf` reads the predecessor's settings from the
     Cube where it is still paired (a), its life ended or not, before the backups;
     after (b) they come from the newest backup, as for any ended life.
   - `POST …/life {"replaces": …}` keeps the link for an ended or hidden predecessor,
     and now ends a hidden one's life too (D24.6); for an active one it answers
     `409 replaces_needs_preview`, naming the route above. Both write the
     `device_replaces` row of step 8.
6. **D25:** the preview's `offer` keeps `name`, `labels` (`[]` until Block 5) and the
   room, and gains `applied: ["name", "room"]`, the parts the run applies; with no room
   on this Cube, `room` is `null` and only the name is applied.
7. **Re-pairing and return (D24.4, D24.5):**
   - the sync (`lastLife`) offers no revival where the device's last ended life has a
     successor (`replaces_id` of another live row names it): an answered life starts;
   - where that last life was ended by a replacement while the device was hidden or
     parked, the new life writes a `device_returned` row at warn, with `device`,
     `serial`, `room` (the predecessor's room at its end, `null` for none) and the
     successor's uuid;
   - `device_returned` joins `settleRules`: settled by a later `structure` or
     `device_*` row of the same device whose room is another than the alert's `room`
     (a move or a placement), by its removal from the Cube, and by hand (`hand: true`);
   - `log.kind.device_returned` and its text in all six i18n files.
8. **The log row (R15):** `device_replaces`, at info, with `device`, `serial`, the
   predecessor's uuid and serial, and `predecessor`: `ended`, `hidden`, `room0` or
   `remove`; its `log.kind` key in all six files. A "new" answer writes no row.
9. **R10:** the restore's preview and its run answer without `details.cube` (the source
   Cube's serial) and `details.backup_id` for a caller without `backup`; Block 10's
   review (D6) looks at the restore and replacement routes again.
10. **S1:** `life_error.params.reason` becomes a token, `stayed`, `ended` or `unanswered`
    or `store`, and the page shows `err.device_life_not_started.<token>`; the six i18n
    files gain the four texts.
11. **S5:** `restoreNothing` answers `life_restore_unread` only for the planner's note
    that the device's C line has no settings, and `life_restore_same` otherwise.
12. **The codes:** `replaces_other_cube_same_device`, `replaces_unanswered`,
    `replaces_active_other_cube`, `replaces_choice_needed`, `replaces_choice_unused`,
    `replaces_needs_preview`, each with its `errorCode`, its row in `docs/api-v1.md`'s
    table and its `err.*` text in all six i18n files (FR/IT/NL/PL machine-translated
    and marked).
13. **Documents:** `docs/api-v1.md` (the replacement route, the predecessor's states,
    the new rows and codes, the `offer`, R10), `docs/api-v1-openapi.yaml`,
    `docs/store.md` section 5 (a replacement ends the predecessor's life, a replaced
    life is not revived, the return), `internal/server/ui/src/api.d.ts` regenerated, and
    a `CHANGELOG.d/Added/` fragment.
14. **A migration only where one is needed.** None is expected: the predecessor's room
    is its row's `room_id`, kept when its life ends. Should one be needed: the next free
    number with its `.down.sql`, its tables in `scopeTables`, `store.sql` regenerated.

**Verification**, against the fake Cube only:
- (a): the exact lines sent, the `r:`s, the 0x23 and the 0x21s that unlink the
  predecessor from every partner, then the metadata with it in room 0 named
  `KEQ0000000 thermostat`, and it still paired;
- (b): the exact lines sent, the unlink, `t:` with the force flag, the metadata
  without it;
- the new device's move into the predecessor's room in the same run, its lines exact,
  and its name; the preview's steps and cost equal to what the run sends; a stale plan
  refused;
- a hidden predecessor: no question, no line sent, its life ended;
- an ended predecessor: the link alone;
- `device_returned`: raised when the replaced device is seen again with a new life,
  settled by its move to another room, settled by a person, and not settled by a row
  of the same room;
- a re-paired original device starts an answered life, with no revival offered;
- the refusals: the same `device_key` on another Cube, an active predecessor on another
  Cube, a provisional predecessor, the choice missing and unused;
- the loop check through a serial (S4);
- R10: the restore preview of a `configure` holder without `backup` has no source
  serial and no `backup_id`; with `backup` it has both;
- the `device_replaces` row for each `predecessor` value, and none for "new";
- S1's tokens and S5's message;
- `TestOpenAPICoversRoutes` and the i18n tests among the tests; `tools/identifiers` passes.

### Block 3: Device lives in the page

1. The move dialogue's life choice, "keep" preselected.
2. The pairing card's "This device was here before…" and "Does this device replace one?".
3. The device card's **Replaces…** and its life history: every life of its
   `device_key`, across Cubes.
4. **The replacement (Block 2a):** for an active predecessor the dialogue asks
   "out of its room" or "off the Cube", none preselected, then shows the preview
   (steps, cost, the name and room the new device takes) and runs it on confirmation.
5. **The return alert:** `device_returned` in the log and the alerts, with a way to the
   device's move dialogue and the log's settle.
6. **S2:** a way to start a new life after a `life_error`, without a second move:
   such as `POST …/life {"new": true}` allowed for an answered life whose room changed
   since it started (the server's part lands here, with its route test).
7. Roadmap item 18 (create a room, move a device into a new room):
   whichever lands first, the other adds to its move dialogue.
8. `docs/user-manual.md`: device lives, replacement and the return alert.

**Verification:**
- `make ui-check`;
- `make ui-test`, a test per dialogue at 1100 and 390 px, the replacement's question
  and the return alert among them.

### Block 4: Apartments

1. The capability `apartments` (P1) goes into:
   - `capabilities` (`auth.go`);
   - `adminCapabilities` (`oidc.go`);
   - the capability table of `docs/api-v1.md` and the page's copy.
   It does not go into `integrationCeiling`.
2. A migration adds:
   - `apartments`: id, uuid, `key` (unique among the live), `name`, the replication
     columns;
   - `apartment_rooms`: apartment, `room_uuid`, `created_at`;
   - `apartment_users`: apartment, `user_uuid`, `created_at`, `created_by`.

   The rooms and the users are held by uuid, not by a foreign key across restore
   scopes. The store checks them on write. A restore of `cubes` or `users` leaves the
   memberships, and one whose target is gone is ignored and shown as lost.
   All three tables go into a new restore scope, `apartments`, after `cubes` in
   `RestoreScopes`.
3. Routes, each needing `apartments` (`{id}` is the key or the uuid):
   - `GET`/`POST /api/v1/apartments`;
   - `GET`/`PUT`/`DELETE /api/v1/apartments/{id}`;
   - `PUT`/`DELETE …/{id}/rooms/{room_uid}`;
   - `PUT`/`DELETE …/{id}/users/{name}`.
4. **The guard (Q5-A):** `PUT …/users/{name}` answers
   `501 scope_not_enforced` and writes nothing, until Block 12 removes the guard.
   It also refuses an owner (`400 owner_unscoped`) and an integration's user (`400`,
   since it takes its linked user's scope).
5. An apartment with a lost room says so on its card until the owner acts.
6. System settings → Apartments: the list, a room picker across Cubes, and the users
   (shown as not yet available while the guard stands).
7. Audit lines for every change.

**Verification:**
- route tests: capability, key rules, the guard, the owner refused;
- restore tests: `cubes`, `users` and `apartments`, each alone;
- `TestCapabilityTableCoversRoutes` and `TestPageCapabilitiesAreTheServers`;
- `make ui-test`.

### Block 5: Labels

1. A migration adds `room_labels`, `device_labels`, `apartment_labels` and `role_labels`.
   Each has:
   - `target_id … REFERENCES <target> (id) ON DELETE CASCADE`, each in its target's
     restore scope (`cubes`, `cubes`, `apartments`, `users`);
   - `language`: one of the six UI languages, or `''`;
   - `label`;
   - unique `(target_id, language)`, and the replication columns.
2. A resolver used by every answer that holds a name: rooms, devices, the log's `data`,
   apartments, roles, `me`, and the stream's events.
   It falls back in this order:
   1. the label in the caller's language;
   2. the label in `''`;
   3. the stored name;
   4. for a built-in role, its i18n text.

   `cube_name` stays raw where the target is a Cube's.
3. `PUT`/`DELETE …/{target}/labels/{lang}`:
   - rooms and devices need `rename`;
   - apartments need `apartments`;
   - roles need `roles`.
4. A soft-deleted target keeps its labels (D17), and no route shows them.
5. The caller's language is its `ui` preference, else `Accept-Language`, else `''`.

**Verification:**
- store tests of the cascade;
- the resolver's order;
- a route test per target type;
- a stream test in which a label changes an event's `name`.

### Block 6: Label languages and the shared `NameField`

1. The setting `labels.languages`: a list of the six, empty by default,
   in GET/PUT /api/v1/settings and in System settings.
2. `NameField` in `internal/server/ui/src/shared/`, with its row in docs/ui.md:
   - the name input, holding a draft;
   - a button with a globe, labelled "Translations: n of m";
   - one row per listed language, with its code;
   - the button hidden while the list is empty.
3. The room, device, apartment and role name fields take it.

**Verification:**
- `make ui-check`;
- `make ui-test`: 390 and 1100 px, keyboard use, the empty list;
- `TestSharedPartsKnowNoRegion`.

### Block 7: The apartment view

1. Routes:
   - `GET /api/v1/apartments/{id}/rooms`;
   - `PUT …/{id}/rooms/{room_uid}/setpoint`, `…/config` and `…/program`;
   - `PUT …/{id}/devices/{device uuid}/setpoint` and `…/lock`.

   Each resolves to the Cube route it stands for, so the queue, the budget and the
   confirmations are unchanged.
   Until Block 9 they need `apartments` beside the room's capability.
2. The merged stream:
   - a ticket's target becomes `cube:<key>` or `apt:<uuid>`, and the redeem takes the
     target from the route pattern;
   - `subscriber` gains `rooms` (`nil` for unscoped), and `sees` and the replay drop an
     event of a room outside it;
   - `POST /api/v1/apartments/{id}/events/ticket` and `GET …/events` subscribe to each
     Cube's runtime under its `subsMu`;
   - Cube events are dropped;
   - the cursor is P2's.
3. The page: the Cube picker lists the apartments after the Cubes for a holder of
   `apartments`. An apartment shows its room tiles as a Cube does.

**Verification:**
- route tests with two fake Cubes;
- the merged stream's order, filter, cursor and `resync` for one Cube;
- `make ui-test`.

### Block 8: Proxy switches and the shared-LAN alert (Q2)

1. The setting `proxy.enabled` (on by default, in GET/PUT /api/v1/settings):
   - off stops every proxy listener and its discovery answers;
   - on starts the listeners again;
   - a listener fixed by `-proxy` reports `fixed_by` (P5).
2. A migration adds `cubes.proxy_enabled` (1 by default).
   `PUT /api/v1/cubes/{sn}` takes `proxy_enabled`, which stops or starts that Cube's
   listener and keeps its address and serial.
   The Cube card gets the switch.
   A listener runs only where both switches are on.
3. The alert `proxy_apartments`, at warn, while a proxy listens and an apartment has at
   least one user:
   - it is raised at the start, when a membership makes the first user of any
     apartment, and when a switch starts a listener;
   - the server settles it, with a `settled` line, when either condition ends;
   - an owner may settle it too, and it then stays quiet until the condition ends and
     forms again.
4. docs/proxy.md and the user manual: the proxy has no sign-in, so an apartment is not
   isolated on a shared LAN; the switches and the alert.
   Note that Home Assistant's `maxcube` reads through the proxy.

**Verification:**
- fake-Cube tests: listeners stop and start with each switch, and keep their address;
- the alert's raise, its settle by the server and by an owner, and its quiet after an
  owner's settle (memberships inserted in the store, since the guard stands);
- `make lan-test`, since the discovery answers change;
- `make ui-test` for both switches.

### Block 9: The scope bound

1. A migration:
   - adds `users.bound_by_maker`, set at creation where the maker's effective scope is
     not `nil` (P4);
   - adds `user_bounds` (user, `room_uuid`, `created_at`) in restore scope `users`.
2. The scope, as in the Analysis:
   - it is computed in `principalFor` and in `actingFor`, from the linked user for an
     integration's user;
   - it is kept by `admittedNow`, `stillActsFor` and `admitPush`;
   - the D4-A capability drop applies to `p.caps` in the same places.
3. **The copy (Q1):** when a maker stops being scoped (removed, or out of its last
   apartment), its effective scope at that moment is written into `user_bounds` for
   every user it bounds, in the same transaction.
   Only an unscoped holder of `users` clears `bound_by_maker` and the copy.
4. `meOf` uses `p.caps` where a scope applies. `GET /api/v1/me` lists `scope`: the
   apartments, with labels.
5. `users_api.go`:
   - a scoped holder of `guests` sees and manages only the users it made;
   - it assigns only apartments inside its scope;
   - it gives only roles the rank rule allows.
6. A stream ends at its next keep-alive when its scope has changed.
7. The Cube picker of a scoped user lists its apartments alone.

**Verification:**
- a table test over roles × scoped or not × maker chains × integration links, with
  rows for:
  - an empty intersection, an apartment without rooms, and the depth cap;
  - a removed maker, and a maker out of its last apartment (the copy);
  - a manager put into an apartment after making users (no bound);
- `admittedNow`, `stillActsFor` and `admitPush` keep the scope;
- `GET /me` of a scoped user;
- `make ui-test`.

### Block 10: Route scope modes and the route table test

1. **First, the review (D6):** an agent reviews this block's table against the plan and
   the code, and writes a NOTE beside the plan. What it changes goes into a revision
   before the rest of the block runs.
2. The route registration takes a scope mode:
   - `unscoped` (the default): a scoped principal gets `404`, as for an unknown target;
   - `room`: the wrapper resolves `{sn}` with `{id}` or `{rf}` to a room before the
     handler, and checks it;
   - `apartment`: the wrapper resolves `{id}` to an apartment in the scope;
   - `self`: `me`, the preferences, push, `push/vapid` and logout.
3. The modes, by surface:

   | Surface | Mode for a scoped principal |
   |---|---|
   | `/cubes`, `/cubes/{sn}`, `/system`, `/update`, the `GET`s of pairing and restore | `unscoped`: `404` |
   | Room and device routes under `/cubes/{sn}` | `room` |
   | `capOwner` routes, settings, providers, integrations, users, roles, backups | `unscoped` |
   | Apartment routes | `apartment` |
   | `GET /commands/{id}` | the caller's commands of rooms in scope, without `cube` |
   | Log, alerts, settle | filtered (Block 12) |

4. A scoped answer carries `Cache-Control: no-store`.
5. One table test runs every registered route as a scoped user, asserts its mode,
   and fails on a route it does not know.
   The `404` of an existing target outside the scope and of an unknown one have the
   same code and text.

**Verification:**
- the route table test;
- the `404` parity;
- `no-store` on scoped answers.

### Block 11: Stream, push and commands for a scoped principal

1. A scoped principal's `POST /cubes/{sn}/events/ticket` is `404`.
   The apartment stream is its stream, and its keep-alive checks the scope again.
2. Push filters by the scope at send time.
3. `GET /commands/{id}` as in Block 10's table.

**Verification:**
- stream tests: the ticket refused, the scope narrowed mid-stream;
- a push test;
- `make ui-test` as a scoped user: picker, tiles, no Cube cards.

### Block 12: The scoped log window; the membership guard lifted

1. A scoped principal's rows are those with `room_id` in its scope and `time` at or
   after its grant for that room:
   - the earliest `apartment_users.created_at` among its apartments that hold the room;
   - for a scope from a bound alone, its own creation.

   Rows with a `NULL` room are never shown to it.
2. `GET …/log`, `/log`, `/log/alerts` and `POST /log/alerts/{id}/settle` apply it.
   `cube_serial`, and `serial` where `source` is `cube`, are left out.
3. **The guard of Block 4 is removed in this commit.**
   Membership then works, and the alert of Block 8 can fire in practice.
4. **R4:** reads resolve `log.device_id` through `merged_into`, one step, as the
   Analysis says; Block 2 left it unbuilt.
5. **S3:** rows written between a move's radio writes and its new life carry the old
   life and the new room; scoping by device life uses the life's
   `[started_at, ended_at)` window, not the row's `room_id` alone.

**Verification:**
- a log test with a device moved between apartments, a grant that starts mid-log, and a
  room setpoint visible;
- settle refused outside the scope;
- Block 4's guard test now expects success;
- a revived device's rows found under its continued life (R4);
- a row written during a move scoped by its life's window (S3);
- `make ui-test`: the users of an apartment.

### Block 13: Guest roles

1. A migration adds `roles.guest`.
   The built-in `guest` is seeded with the flag and without `guests` (Q3).
   `owner` and `integration` refuse the flag.
2. `PUT /api/v1/roles/{key}` takes `guest`.
   A flagged role may hold `guests`, but no other capability of `adminCapabilities`
   and not `apartments`; else it is `400`.
   `auto_role` is unchanged and still refuses `guests`.
3. `guestOf` and `may.roles` read the flag.
   A holder of `guests` gives only flagged roles it outranks.
   A guest with `guests` invites within its own bound (Block 9).
4. The roles editor shows the flag, and the guest form offers the flagged roles.

**Verification:**
- the users matrix extended by a second guest role, and by a guest that invites;
- `make ui-test`.

### Block 14: Login names

1. `userName` becomes `^[a-z0-9][a-z0-9._@+'-]{0,253}$`, and `nameChars` in
   `oidc.go` changes with it.
   The page encodes `+` in the log's `user=` query.
2. The setting `auth.user_names` = `any` | `email` | `email_mx`, `any` by default:
   - it is checked at `POST /api/v1/users`, `massimo user add` and an invitation's user;
   - it is never checked at sign-in;
   - an integration's users and the bootstrap `owner` are exempt.
3. `email_mx`:
   - an MX is accepted, else an A or AAAA;
   - a null MX or NXDOMAIN is `400`;
   - DNS not answering within 3 s is `503` with `Retry-After`;
   - a refused domain is logged at Info;
   - the resolver is an interface, so that tests use a fake one;
   - `docs/api-v1.md` says the server looks up the domain the caller gives.
4. Under `email` or `email_mx`, a user a provider creates is named by its verified e-mail.
5. The users list marks a name the setting would refuse.

**Verification:**
- names of 1, 64, 254 and 255 characters, with `+` and `'`, through `/users/{name}`
  and `user=`;
- the three levels with the fake resolver;
- the naming of a user a provider creates;
- `make app-emulator-test`.

### Block 15: Invitations

1. A migration adds `invitations` (restore scope `users`):
   - id, uuid, `code_hash` (SHA-256 of 128 random bits), `user_id`, `created_by`,
     `expires_at`, `used_at`;
   - the replication columns.
2. `POST /api/v1/invitations` makes or names a guest and answers the code once,
   with `link` (the app host's, Block 16) and `direct` (`<server>/#invite=<code>`).
   It needs `guests`, and a scoped maker's bound applies.
3. `POST /api/v1/invitations/lookup` and `…/redeem` take the code in the body.
   The redeem takes an OPAQUE record or a provider link.
   - A code works once and until its end.
   - Each failure counts toward the address's lockout.
   - A redeem fails where the maker is no longer admitted, or no longer reaches the
     guest's apartments.
4. The page:
   - the invitation card: link, QR code, Copy, `mailto:`, and a warning for a private
     or plain-HTTP address;
   - the "Accept invitation" card, read from the fragment.
5. Audit lines.

**Verification:**
- route tests: once, expired, wrong code and lockout, the maker's bound;
- `make ui-test` for both cards;
- `make app-emulator-test`.

### Block 16: The app host and joining from the app

1. A repository for `app.massimo.metaworx.ch` on GitHub Pages.
   The owner creates the repository and the DNS record.
   - `/join` and `/open` read the fragment and show the server's host, an "Open in the
     browser" button, the QR code (a vendored MIT library) and the store links.
   - They accept `https`, or `http` to a private address only.
   - `/.well-known/assetlinks.json` holds the release key's and F-Droid's fingerprints.
   - It has a privacy page.
2. The app:
   - an App Link intent filter with `autoVerify` for the host;
   - **Scan QR code** (ZXing, Apache-2.0) and **Paste link** on the add-a-server card;
   - it adds the server with the fingerprint's trust, then opens the page at the
     fragment;
   - a bridge version for the new calls, in docs/app.md.
3. A `tools/app-emulator` test that opens a join link.

**Verification:**
- `make app-emulator-test`;
- the page in a browser without the app;
- `assetlinks.json` checked by the owner with Google's statement list tester.

### Block 17: Documents, roadmap and follow-ups

1. docs/design.md section 6: the Group, Membership and Share it foresaw, as built.
2. docs/roadmap.md:
   - the items this plan opened and closed;
   - item 4: the new tables join the export and import of design.md section 7 when it
     is written;
   - item 18: its order with Block 3;
   - the follow-up plan in `metaworx/massimo-homeassistant` (P3).
3. docs/homeassistant.md: a linked scoped user's calls are scoped.

**Verification:**
- `GUIDELINES/shared/tools/check` passes;
- the documents name no real identifiers.

## Proposed commit message

For this revision, when it is committed:

```
chore(aps): +Apartments v1.2

Takes in the owner's answers of 2026-12-03 to the questions Block 2 left, and adds Block 2a to carry them out.

Key changes:
- D24: a replacement ends its predecessor's life; an active predecessor goes to room 0 or off the Cube first
- D24: the new device takes the predecessor's name and room; a replaced device back starts a new life with an alert
- D25, D26, R10, R11 and R15: the offer applied, the restore's limits, its source hidden, two refusals, a log row
- Block 2a for these and Block 2's findings S1, S4, S5 and S6; Block 3 gains S2, Block 12 R4 and S3
- Blocks 1 and 2 marked done

File-revision-v1: GUIDELINES/wip/2026-12-02_20-16_AP_Apartments_apartments_scopes_guests.md::v1.2::2026-12-03::TL;DR, Discussion, Analysis, Implementation Plan, Proposed commit message, Change History::D24-D26, R10, R11, R15; Block 2a
Assisted-by: zoo-code:claude-opus-5-5
```

Each block then commits as one functional change, with its message at its own commit gate.

## Change History

- v1.0 (2026-12-02): first revision, from the owner's evaluation of 2026-11-28 to
  2026-12-02 and its decisions.
- v1.1 (2026-12-02): the review of v1.0 taken in, with the owner's answers Q1 to Q5:
  - scope `nil` only where nothing applies, and an empty set granting no room;
  - route scope modes, refusing by default;
  - the scope and the capability drop applied where the principal is built and kept
    where it is rebuilt;
  - restore scopes for every new table, and memberships held by uuid;
  - revival through `merged_into`, with the log unchanged;
  - `key_tenant`;
  - room and life set when the event is emitted;
  - stream tickets by target, and a room filter in `sees`;
  - the log window and settle filtered, and Cube fields left out;
  - the membership guard until Block 12;
  - `apartments` in the capability lists, owners never scoped;
  - `bound_by_maker` (P4) and the copy of the maker's last scope (Q1);
  - proxy switches and their alert (Q2, P5);
  - guest roles that may hold `guests` (Q3);
  - invitation codes posted in the body;
  - `nameChars`;
  - `no-store`, and `404` parity;
  - Blocks 2 and 8 split, giving 17 blocks;
  - the documents moved into each block.
- v1.2 (2026-12-03): the owner's answers to the questions of the NOTE on Block 2
  (not folded: it, and the NOTE on Block 1, record a run):
  - D24 (the orchestrator's D4, as the owner corrected the NOTE's "no"): a replacement
    ends the predecessor's life; an active predecessor is moved out of its room to
    room 0 or removed from the Cube first, as a radio write with a preview; the new
    device takes its name and room; a re-paired original starts a new life; a
    returning replaced device starts a new life with the alert `device_returned`;
    a hidden predecessor is replaced without asking;
  - D25 (the orchestrator's D5): name, labels and room an offer, name and room applied
    by the confirmed run;
  - D26 (the orchestrator's D6): the restore leaves mode and setpoint;
  - R10: the restore's source hidden without `backup`; R11: `replaces` across Cubes
    refused with its own code; R15: the `device_replaces` row;
  - Block 2a added: those decisions, and S1, S4, S5 and S6 of Block 2;
  - Block 3 gains the replacement's question, the return alert and S2;
    Block 12 gains R4 and S3;
  - Blocks 1 and 2 marked done, named by their commits' summaries; "What Blocks 1 and 2 built"
    added to the Analysis.
