# AP Apartments v1.0: Apartments, scopes and guests

## TL;DR

Rooms from any Cube are gathered into apartments.
Users assigned to apartments see and control those rooms alone.
Guests are invited by a link that opens the app.

- Devices: no rows → `devices` with lives, a derived uuid, revival and replacement
- Log: Cube and device → plus the row's room and the device's life
- Names: the Cube's only → labels per language on rooms, devices, apartments and roles
- Apartments: none → a store entity spanning Cubes, a key, their own routes and stream
- Access: role only → role ∩ scope (the user's apartments), live down the `invited_by` chain
- Guests: role `guest` only → any role flagged `guest`; invitations by link and QR code
- Login names: 64 characters, no `+` → e-mail addresses, with a rule setting
- App: no links → `app.massimo.metaworx.ch` opens the app; a QR scanner

Blocks 1 to 6 carry no access-control risk and are useful alone.
Blocks 7 to 9 are the access control, reviewed by an agent before they run.

### Blocks

1. Devices and their lives in the store; room and life on log rows
2. Device lives in the API and the page: move, revival, replacement
3. Apartments: tables, key, management routes, capability `apartments`
4. Labels: four tables, the name resolver, role labels
5. Label languages setting and the shared `NameField`
6. The apartment view: routes, merged stream, picker
7. The scope bound: principal, roles, `invited_by`, integrations
8. Filtering every surface for a scoped principal
9. The scoped log window
10. Guest roles: the `guest` flag
11. Login names: e-mail addresses and `auth.user_names`
12. Invitations: server and page
13. The app host and joining from the app
14. Documents, roadmap and the Home Assistant follow-up

## Discussion

The owner's evaluation ran in five rounds (2026-11-28 to 2026-12-02), untracked.
What it settled is written out here, so this plan stands alone.
Every name below is a placeholder (`KEQ0000000`, `JEQ0000502`, `0a0101`, `anna`).

### Decisions taken by the owner

| # | Decision |
|---|---|
| D2-B | Labels on rooms, devices, apartments and roles; a room reads the same in every apartment |
| D3-B | The apartment is the access group; a user is in one apartment or more, and gets the union of their rooms; a user in none is unscoped, as today |
| D4-A | A scoped principal keeps only room-level capabilities: `read` (filtered), `setpoint`, `lock`, `configure`, `preferences`, `guests`; every other capability is dropped while a scope applies |
| D5-A | A key carries its user's scope; a user made by a scoped user is bounded live by its maker's scope along `invited_by`; only an unscoped holder of `users` widens or re-parents it |
| D6 | The filter of every surface is reviewed by an agent once this plan stands (Block 8's first step) |
| D7-A | A scoped user's log starts at its grant |
| D8-A | An integration's user linked to a scoped user takes its scope; a scope on the integration itself is deferred (one Home Assistant installation) |
| D9-A | Massimo enforces; Home Assistant only presents; guests do not use Home Assistant |
| D10-A | The owner sends the invitation; the server sends no mail |
| D11-A | Guests live in Massimo only |
| D12-A | `apartments`, `apartment_rooms`, `apartment_users` |
| D14-C | Every app link on `app.massimo.metaworx.ch` |
| D21-A | Login names take `+` and `'`, up to 254 characters |
| D22-A | `log.room_id` and `log.device_id` written with each row |
| 7.1 | One Home Assistant installation |
| 7.2 | A scoped user sees nothing Cube-level |
| 7.3 | A narrower guest is a second role (D15) |

### Decisions this plan takes as recommended (open at the gate)

| # | Taken | In short |
|---|---|---|
| D13 | A | One row per device life; uuid = UUIDv8 of keyed device part, keyed Cube part, life; a new life is offered on a room move, an ended life on re-pairing, a predecessor by `replaces_id`; never automatic |
| D15 | A | `roles.guest`, set by holders of `roles`; a flagged role holds no administrative capability |
| D16 | A | An apartment's uuid in the API, and a short `key` for people; no `APT` serial |
| D17 | A | A label lives as long as its target's row; a purge cascades |
| D18 | A | One label table per target type, with strict foreign keys |
| D19 | A | Role labels without seeding; built-in roles keep the UI's translations |
| D20 | A | `labels.languages`, empty by default; one shared `NameField`, a globe and a count |
| D23 | A | `auth.user_names`: `any` (default), `email`, `email_mx`; checked when a name is made |

### Decisions made in this plan

- **P1: a capability `apartments`** manages apartments, their rooms and their users.
  It is seeded for `owner` alone, and is dropped from every scoped principal (D4-A).
  It is administrative: `auto_role` and a guest role (D15) may not hold it.
- **P2: the merged stream's cursor** is `<Cube serial hash>:<id>` per Cube, in a list.
  Block 6 writes the form, and the review in Block 8 checks it.
- **P3: the Home Assistant integration's change** (D9-A, entities that answer `404`
  disappear) is a plan of its own in `metaworx/massimo-homeassistant`, after Block 8.
  Block 14 records it.

## Analysis

### What exists (2026-12-02, `main`)

- **Rooms** have rows (`rooms`, uuid = `room_uid`).
  Devices have none: they live in the Cube's metadata, and the log names them by
  `device` and `serial` (`store.sql`).
- **The principal** (`internal/server/auth.go`) holds `caps`, `off`, `integration`
  and `actsFor`. `has()` is the one check, and the route table fails closed.
  `onbehalf.go` builds an integration call's chain.
- **Guests:** role `guest`, `users.expires_at`, `users.invited_by`.
  `users_api.go` `guestOf` compares `u.Role == store.RoleGuest`. There is no
  invitation flow.
- **Login names:** `^[a-z0-9][a-z0-9._@-]{0,63}$` (`internal/store/users.go`).
- **The stream** is per Cube, with a ticket and resume ids. The log has
  `cube_id`, `device`, `serial`, `effective_user_id` and `real_user_id`, and no room.
- **The app:** a launcher intent filter only, no scanner (`AndroidManifest.xml`).
  Its connect page adds a server by address (docs/app.md).
- **The site:** `massimo.metaworx.ch` on GitHub Pages, script-free
  (`packaging/site/privacy.html`).
- **`tools/identifiers`** takes `[A-Z]{3}[0-9]{7}` for a serial and accepts only
  `XXX0000nnn`, which rules out a serial-like apartment id (D16).

### Design summary

- **The device uuid (D13):** a UUIDv8 holding 60 bits of HMAC-SHA-256(`tenant.id`,
  device serial), 48 bits of HMAC-SHA-256(`tenant.id`, Cube serial), and a 14-bit life.
  The same parts are columns (`device_key`, `cube_id`, `life`). Searches use
  `device_key` on an index, never a `LIKE` on the uuid.
  The key is `tenant.id`: a plain hash of a 10-character serial can be reversed
  by trying them all, and this key is the same on every node.
  An import keeps stored uuids.
- **A life** starts at a device's first sighting on a Cube, at a re-pairing answered
  "new", or at a move answered "new". It ends when the Cube forgets the device, or at
  such a move. A re-pairing runs on a provisional life until answered. Revival merges
  it into the last ended life. `replaces_id` links a successor with another serial.
  It is unique and loop-free, and needs `structure`.
- **The scope:** the union of the rooms of the user's apartments. It is empty for a
  user in none, which means unscoped.
  - For a user made by a scoped user, its own ∩ its maker's effective scope, along
    `invited_by`, with a depth cap.
  - For an integration's user, its linked user's.
  - Applied in `has()` (capability drop) and in a `scope.allows(room)` that every handler
    with a room or device asks. A room outside the scope answers `404`.
- **Names:** `name` resolves as follows:
  1. the label in the user's language;
  2. the label in `''`;
  3. the stored name: the Cube's for rooms and devices, `apartments.name`, `roles.name`;
  4. for a built-in role, its i18n text.
  `cube_name` is given raw where the target is a Cube's.

## Implementation Plan

Every block follows the project contract: SPDX headers, comments,
`fmt.Errorf` wrapping, `slog` levels, every text in all six `ui/i18n/<lang>.json`,
the documents that move with the code (api-v1.md, the OpenAPI file, store.md, ui.md),
and a `CHANGELOG.d/` bullet where shipped paths change.
No block sends anything to a real Cube.

**The verification after every block**, beside the block's own checkpoint:

- `make ui`, then `MASSIMO_ENV_FILE=/dev/null go test ./...`;
- `make race`;
- `gofmt -l .` prints nothing;
- `go vet ./...` for linux, windows and darwin;
- `make cross-check`;
- for a change under `internal/server/ui/src/`, `make ui-check`;
- for a change under `internal/server/ui/`, `make ui-test`.

### Block 1: Devices and their lives in the store; room and life on log rows

1. A migration adds `devices`:
   - `id`, `uuid` (D13 layout), `device_key` (BLOB, 8 bytes), `cube_id`, `life`,
     `serial`, `rf_address`, `type`, `cube_name`;
   - `room_id` (the room now), `started_at`, `ended_at`, `provisional`,
     `replaces_id REFERENCES devices (id)`;
   - the replication columns;
   - unique `(cube_id, device_key, life)`, unique `replaces_id`,
     index `device_key`, and a partial unique index on `(cube_id, rf_address)`
     `WHERE ended_at IS NULL`.
2. A uuid builder (`internal/store/deviceid.go`), with test vectors that use
   placeholder serials, and a refusal of a second serial under one `device_key`.
3. The snapshot sync keeps `devices` as it keeps `rooms`:
   - a first sighting starts life 0;
   - a forget (`device_forgotten`) sets `ended_at`;
   - a name or room change updates the row.
   The rows already known at the migration are filled from the running snapshot at the
   first start, not in SQL, because the migration has no serials.
4. The same migration adds `log.room_id` and `log.device_id`, both nullable, with an
   index on `(room_id, time)`. The log's writer fills them from the device's row at the
   moment of writing. Older rows stay `NULL`.
5. `down_sql` for both. A release fixture under `internal/store/testdata/releases/`
   as the store's migration tests ask.

**Verification:**
- the store tests of the uuid builder, the sync (first sighting, forget, re-sighting),
  and the log columns;
- a fake-Cube test that a move writes the new room on the next row;
- `tools/identifiers` passes.

### Block 2: Device lives in the API and the page

1. `PUT …/devices/{rf}` with `room_id` takes `"life": "keep" | "new"`, `keep` by default.
2. A re-paired device whose `device_key` has an ended life on this Cube gets a
   provisional life, and its row says `revivable` with the ended life's name and end.
3. `POST …/devices/{rf}/life` takes one of:
   - `{"revive": <life>}`: merges the provisional life into the last ended one, moves its
     log rows, writes a `device_revived` row;
   - `{"new": true}`: drops the provisional flag;
   - `{"replaces": "<uuid>"}`: links and offers the predecessor's name, labels and room.
     It needs `structure`, and refuses a loop, itself and its own `device_key`.
4. **Restore settings** for a revived or replacing device: the predecessor's comfort,
   eco, offset, valve settings and week programme. A radio write, with its cost shown
   before it is sent. It goes through the existing configuration writes.
5. The page:
   - the move dialogue's life choice;
   - the pairing card's "This device was here before…" and "Does this device replace
     one?";
   - the device card's **Replaces…** and its life history (all lives of the
     `device_key`, across Cubes).
6. api-v1.md, "Pairing" and the devices routes; the OpenAPI file.

**Verification:**
- route tests against the fake Cube with the exact lines sent (restore);
- the rules of `replaces`;
- the provisional merge;
- `make ui-test` with a test per dialogue at 1100 and 390 px.

### Block 3: Apartments

1. The capability `apartments` (P1), in the route table, the capability table of
   api-v1.md, store.md section 6, and the administrative list of `auto_role`.
2. A migration adds:
   - `apartments` (id, uuid, `key` unique among the live, `name`, replication columns);
   - `apartment_rooms` (apartment, room, `created_at`, unique pair);
   - `apartment_users` (apartment, user, `created_at`, `created_by`, unique pair).
   The foreign keys cascade on a purge.
3. Routes, each needing `apartments`:
   - `GET`/`POST /api/v1/apartments`;
   - `GET`/`PUT`/`DELETE /api/v1/apartments/{id}`, where `{id}` is the key or the uuid;
   - `PUT`/`DELETE …/{id}/rooms/{room_uid}`;
   - `PUT`/`DELETE …/{id}/users/{name}`.
   An integration's user is refused here (`400`), since it takes its scope from its
   linked user (D8-A).
4. A room soft-deleted on the Cube leaves its memberships. The apartment's card says
   "lost a room" until the owner acts.
5. System settings → Apartments: the list, a room picker across Cubes, and the users.
6. Audit lines for every change.

**Verification:**
- route tests (capability, key rules, cascade);
- `TestOpenAPICoversRoutes`;
- `make ui-test`.

### Block 4: Labels

1. A migration adds `room_labels`, `device_labels`, `apartment_labels` and `role_labels`:
   - `target_id … REFERENCES <target> (id) ON DELETE CASCADE`, `language`, `label`;
   - unique `(target_id, language)`, the replication columns.
   `language` is one of the six UI languages or `''`.
2. A resolver used by every handler that returns a name: rooms, devices, the log's
   `data`, apartments, roles, `me`, and the stream's events. It falls back as in the
   Analysis. `cube_name` is given raw where the target is a Cube's.
3. `PUT`/`DELETE …/{target}/labels/{lang}`:
   - rooms and devices need `rename`;
   - apartments need `apartments`;
   - roles need `roles`.
   A scoped principal writes none (Block 7).
4. A soft-deleted target keeps its labels (D17), and no route shows them.
5. The caller's language: the `ui` preference, else `Accept-Language`, else `''`.

**Verification:**
- store tests of the cascade;
- the resolver's order;
- a route test per target type;
- a stream test that a label changes an event's `name`.

### Block 5: Label languages and the shared `NameField`

1. The setting `labels.languages` (a list of the six, empty by default) in
   GET/PUT /api/v1/settings and System settings.
2. `NameField` in `internal/server/ui/src/shared/`, with its row in docs/ui.md:
   - the name input, a draft as every field of stored data;
   - a button labelled "Translations: n of m" with a globe;
   - rows per listed language with their codes;
   - the button hidden while the list is empty.
3. Every name field takes it: room, device, apartment, role.

**Verification:**
- `make ui-check`;
- `make ui-test`: the control at 390 and 1100 px, keyboard use, the empty list;
- `TestSharedPartsKnowNoRegion`.

### Block 6: The apartment view

1. Routes:
   - `GET /api/v1/apartments/{id}/rooms` (the rooms across Cubes, by `room_uid`);
   - `PUT …/{id}/rooms/{room_uid}/setpoint`, `…/config` and `…/program`;
   - `PUT …/{id}/devices/{device uuid}/setpoint` and `…/lock`.
   Each resolves to the Cube route it stands for, so the queue, the budget and the
   confirmations are unchanged. They need the room's capability and, until Block 7,
   `apartments` too.
2. `POST /api/v1/apartments/{id}/events/ticket` and `GET …/events`:
   - the Cubes' streams merged and filtered to the apartment's devices;
   - Cube events dropped;
   - a composite cursor (P2), and `resync` as today.
3. The page:
   - the Cube picker lists apartments after the Cubes, for a holder of `apartments`;
   - an apartment shows its room tiles as a Cube does.

**Verification:**
- route tests with two fake Cubes;
- the merged stream's order, filter and resume;
- `make ui-test`.

### Block 7: The scope bound

1. The principal gains `scope`: the set of room ids, or none for unscoped.
   - It is computed at authorization from `apartment_users`.
   - For a user with a maker in `invited_by`, it is bounded by the maker's effective
     scope (D5-A), with a depth cap of 8.
   - For an integration's user, it is taken from the linked user (D8-A).
2. `has()` drops every capability but those of D4-A while a scope applies.
   `GET /api/v1/me` lists `scope` (apartments, with labels).
3. `users_api.go`:
   - a scoped holder of `guests` sees and manages only the users it made;
   - it assigns only apartments inside its own scope;
   - widening or re-parenting needs an unscoped holder of `users`.
4. A scope change ends the user's streams at their next keep-alive, as a removal does.
5. The Cube picker of a scoped user lists its apartments alone.

**Verification:**
- a table test over roles × scoped/unscoped × maker chain × integration link;
- the stream ending on a scope change.

### Block 8: Filtering every surface

1. **First, the review (D6):** an agent reviews the filter table below against this
   plan and the code, and writes its findings as a NOTE beside the plan. Changes go
   into a revision before the rest of the block runs.
2. The filters:

   | Surface | For a scoped principal |
   |---|---|
   | `GET /api/v1/cubes`, `/cubes/{sn}` | Not reachable (7.2); the apartment routes replace them |
   | Room and device routes under `/cubes/{sn}` | `404` outside the scope |
   | `GET /commands/{id}` | Only commands of rooms in scope |
   | Stream | The apartment stream only; a Cube's stream `404` |
   | Log, `/log/alerts` | Rows of rooms in scope (Block 9); no server rows |
   | Push | As the alerts, at send time |
   | `/system`, `/update`, `/settings`, `/store`, `/config`, `/audit`, providers, integrations | Not reachable (capabilities dropped) |
   | LAN proxy | Unchanged, unscoped, owner's |

3. One table-driven test runs every registered route as a scoped user and holds it to
   this table, failing on a route it does not know, as `TestOpenAPICoversRoutes` does.

**Verification:**
- the table test;
- `make ui-test` as a scoped user (the picker, tiles, log, no Cube cards).

### Block 9: The scoped log window

1. A scoped principal's log rows are those with `room_id` in its scope and `time` at or
   after its grant: the `apartment_users.created_at` of the apartment holding that
   room, the latest where several do. Rows with a `NULL` room are never shown to it.
2. `GET …/log` and `/log/alerts` apply it; `user=` and `command=` act within it.

**Verification:**
- a log test with a device moved between apartments, and a grant that starts mid-log.

### Block 10: Guest roles

1. `roles.guest` (migration; the built-in `guest` seeded with it; `owner` and
   `integration` refuse it).
2. `PUT /api/v1/roles/{key}` takes `guest`. A flagged role holding an administrative
   capability (the `auto_role` list plus `apartments`) is `400`.
3. `guestOf` and `may.roles` read the flag. A holder of `guests` gives only flagged
   roles it outranks.
4. The roles editor shows the flag. The guest form offers the flagged roles.

**Verification:**
- the users matrix tests extended by a second guest role;
- `make ui-test`.

### Block 11: Login names

1. `userName` becomes `^[a-z0-9][a-z0-9._@+'-]{0,253}$`.
2. The setting `auth.user_names` = `any` | `email` | `email_mx`, `any` by default:
   - checked at `POST /api/v1/users`, `massimo user add` and an invitation's user;
   - never at sign-in;
   - an integration's users and the bootstrap `owner` are exempt.
3. `email_mx`:
   - accepts an MX, else an A or AAAA;
   - a null MX or NXDOMAIN is `400`;
   - DNS that cannot be reached within 3 s is `503` with `Retry-After`;
   - Go's resolver behind an interface, so that tests use a fake one.
4. Under `email` or `email_mx`, a user a provider creates is named by its verified e-mail.
5. The users list marks names the setting would refuse. The password rule's text names
   the domain's run of letters.

**Verification:**
- name tests at 1, 64, 254 and 255 characters, with `+` and `'`;
- the three levels with the fake resolver;
- the OIDC auto-create naming.

### Block 12: Invitations

1. A migration adds `invitations`:
   - id, uuid, `code_hash`, `user_id`, `created_by`, `expires_at`, `used_at`;
   - the replication columns.
2. `POST /api/v1/invitations` makes or names a guest and answers the code once, with:
   - `link`: the app host's link (Block 13);
   - `direct`: `<server>/#invite=<code>`.
   It needs `guests`; a scoped maker's bound applies (D5-A).
3. `GET /api/v1/invitations/{code}` shows whom it is for. `POST` redeems it with an
   OPAQUE record or a provider link. It is single-use, has an end, and failed codes
   count toward the lockout.
4. The page:
   - the invitation card: link, QR code, Copy, `mailto:`, a warning for a private or
     plain-HTTP address;
   - the "Accept invitation" card read from the fragment.
5. Audit lines; api-v1.md "Invitations".

**Verification:**
- route tests (once, expired, wrong code and lockout, scope bound);
- `make ui-test` for both cards.

### Block 13: The app host and joining from the app

1. A repository for `app.massimo.metaworx.ch` (GitHub Pages, the owner creates it and the
   DNS record):
   - `/join` and `/open` read the fragment, show the server's host, an "Open in the
     browser" button, the QR code (a vendored MIT library) and the store links;
   - accepts `https`, or `http` to a private address only;
   - `/.well-known/assetlinks.json` with the release key's (and F-Droid's) fingerprints;
   - a privacy page.
2. The app:
   - an App Link intent filter with `autoVerify` for the host;
   - **Scan QR code** (ZXing, Apache-2.0, not ML Kit) and **Paste link** on the
     add-a-server card;
   - adds the server with the fingerprint's trust, then opens the page at the fragment;
   - a bridge version for the new calls, in docs/app.md.
3. `tools/app-emulator`: a test that opens a join link.

**Verification:**
- `make app-emulator-test`;
- a check of the page in a browser without the app;
- `assetlinks.json` validated with Google's statement list tester by the owner.

### Block 14: Documents, roadmap and follow-ups

1. docs/user-manual.md: apartments, labels, guests, invitations.
2. docs/design.md section 6: the Group, Membership and Share it foresaw, as built.
3. docs/roadmap.md: the items this plan opened and closed. The follow-up plan in
   `metaworx/massimo-homeassistant` (P3).
4. docs/homeassistant.md: a linked scoped user's calls are scoped.

**Verification:**
- `GUIDELINES/shared/tools/check` passes;
- the documents name no real identifiers.

## Proposed commit message

The plan's own registration, before the first block runs:

```
chore(aps): +Apartments v1.0

Apartments of rooms across Cubes, scoped users and guests,
invitations by link, device lives and labels per language.

Assisted-by: zoo-code:claude-opus-5-5
```

Each block then commits as one functional change, for example:
- `feat(store): Devices and their lives, room and life on log rows`;
- `feat(api): Apartments`.

Each gets its message at its own commit gate.

## Change History

- v1.0 (2026-12-02): first revision, from the owner's evaluation of 2026-11-28 to
  2026-12-02 and its decisions.
