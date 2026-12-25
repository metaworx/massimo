# AP HeatSource v1.3: The heating unit, bridged

## TL;DR

A registered integration (Home Assistant first) sends Massimo a generic "unit": a heat source with its fields,
options and actions. Massimo shows it on a card and in the header, and sends commands back to the integration.

- Massimo: Cube only → + units, provided by an integration
- Model: typed fields with `role` and `group`, actions with parameters
- Names: source labels per language, under the owner's labels (`rename`)
- Commands: the `commands` table, confirmed by the source; author or `audit` reads
- Log: unit rows carry their unit, filtered by its visibility
- Rights: + `units.read` (with `read`), `units.control` (with `setpoint`, guests excepted)
- Visibility: never back to its source; to other integrations by a flag; to scoped users by apartment
- Stream: a units stream of its own, opened only where there are units
- Release 0.23, on `feat/heatsource`, cut from `feat/apartments`; no Apartments block to wait for

### Blocks

1. Units in the store: model, table, commands' unit, the integration's flag
2. Capabilities `units.read` and `units.control`
3. Units in the API: description, state, reads, visibility, source labels
4. The units stream
5. Commands: round trip, timeout, idempotency, log
6. The page: the heating card and the header summary
7. The owner's labels
8. The heat-demand summary
9. Units in apartments
10. Documents

## Discussion

The owner's evaluation ran from 2026-12-02 to 2026-12-03 in six rounds (untracked).
A second agent reviewed v1.0 (NOTE HeatSource v1.0 "review findings",
added by "chore(aps): +NOTE HeatSource v1.0" and folded in here).
What both settled is written out here, so this plan stands alone.
Values that name hardware are placeholders or HeatNexus entity *kinds*, never serials.

### Decisions taken by the owner

| # | Decision |
|---|---|
| 1-B | Home Assistant sends the unit to Massimo through the registered integration; Massimo knows no HA vocabulary |
| C1 | The rooms steer the heat source through HeatNexus's Automatik in HA, fed by Massimo's room `climate` entities; no control rule in Massimo. A Massimo rule (C2) stays possible and is not built |
| Tasks | The card offers (a) the operating mode, (b) a one-off hot-water charge, (e) a holiday programme until a date, (f) a timed target (temperature and duration). Fixed setpoints (c) stay installer work |
| Rights | New capabilities `units.read` and `units.control` |
| Log | Mode changes and commands go into Massimo's log |
| L1-A | Two layers of names: the source's labels per language, under the owner's labels |
| L2-A | One `unit_labels` table, its FK on the unit, the item checked when written |
| L3-A | A label of an item that leaves the description stays until the unit goes |
| L4-A | This plan reuses AP Apartments' resolver, `labels.languages` and `NameField`, which its Blocks 5 and 6 have built |
| L5-A | Labels are for display only: commands carry raw values; the summary's headings are Massimo's i18n; no source vocabulary in Massimo's i18n |
| R2 | The review's finding 2: unit commands are rows of the existing `commands` table |
| D2 | A user an integration acts for gets `units.read` at level `view` and `units.control` at level `control` |
| Self | A unit is never offered back to its source: not to the source integration's key, not to the users it acts for, not to an integration with the same installation id |
| D3-A | `integrations.units_to_integrations`, off by default: whether other integrations see a source's units |
| D4-A | Units are assigned to apartments; a scoped principal sees a unit only in one of its apartments. The page warns when a unit goes into a second apartment; the log gets no warning. The check is built so that a per-apartment filter of single controls can be added later |
| Order | Units stay hidden from scoped principals until Block 9; AP Apartments' Block 12, which it waited for, is built |
| Amend | AP Apartments' D4-A kept set gains `units.read` and `units.control`: its text holds it, and Block 2 changes the code |
| Review | A second agent reviews each plan once final, before its first block |
| D5-A | Block 1 runs before AP Apartments' Blocks 5, 6 and 10. History: those blocks are built, and no block waits for them |
| D6-A | A restore of `integrations` alone may leave units of a removed integration: accepted and documented, no repair code |
| D6-C (proposed 2026-12-25, the owner to confirm at Block 1's gate) | v1.2's reason was wrong: rule 2 hides a unit only from its source. The store's reads leave out a unit whose integration is removed; still no repair code in the restore |

### Decisions of 2026-12-25

| # | Decision |
|---|---|
| D7-A | HeatSource ships in release 0.23, after AP Apartments' 0.22, since it builds on what that brings |
| D8-A | A log row of a unit carries `log.unit_id` and is shown only to who sees the unit, because a row of no Cube otherwise reaches every unscoped `read` holder and every Cube's stream |
| D9-A | At the upgrade, `units.read` goes wherever a role holds `read`, and `units.control` wherever it holds `setpoint`, guest roles excepted; the same for integrations' `max_caps`, so that custom roles are covered and the built-in ones get what H8 says |
| D10-A | A unit's labels are edited with `rename` on a unit the caller sees, as other names are, not with `units.control` |
| D11-A | A unit command is read by its author or an `audit` holder, as a Cube's is; a scoped author only while the unit is visible, so that unit commands follow the rule users already know and scope still holds |
| D12-A | The units stream stays one of its own; the page opens it only where `GET /api/v1/units` is not empty, and not in an apartment view once units join its stream, since a browser allows six connections to a host over HTTP/1.1 |
| D13-A | A user bounded by its maker sees a unit only through a live apartment that also shares a room with the maker, since the bound copies rooms only; documented, with no table of its own |
| D14-A | The header summary stays (H4): a header item that a new fold step hides first, with a fault also in the header's pile, so that a phone still shows it |

### Decisions made in this plan

- **H1:** a unit belongs to the integration that sent it, keyed `(integration, source key)`.
  Revoking, deleting or disabling the integration marks its units unavailable. They are not deleted.
- **H2:** until Block 9, unit routes keep the scope mode `unscoped`, so a scoped principal gets `404`.
  It is the mode of a plain `api(...)` route, so this takes no code.
  Block 9 replaces it with the apartment filter.
- **H3:** a command the source has not confirmed within 60 s is `failed` with `timeout`.
  A confirmation that comes later is logged and changes nothing.
  The timeout is for a running server: a restart turns a sent unit command `dropped`, as every unfinished command
  (`DropUnfinished`), and that is accepted.
- **H4:** the header shows the first `heat_source` the caller may see. Any others appear on the card.
- **H5:** `features.units = "1.0"` in `/healthz`, so the integration knows it may export.
- **H6:** the source's labels arrive in a `labels` map per item. The description names its own language, `lang`.
  Languages outside the six UI languages are dropped when it is stored.
- **H7:** every visibility and control decision goes through two functions:
  - `unitVisible(principal, unit)`;
  - `unitItemAllowed(principal, unit, item)`.
  No route checks on its own. The later per-apartment filter of controls (D4-A) is a change to the second function
  and a table beside `apartment_units`. The assignment row has its own id for that table to reference.
- **H8:** `manager` gets both new capabilities, `operator` both, `viewer` and `guest` `units.read` alone.

## Analysis

### What exists (2026-12-25, `feat/apartments`)

- **Integrations** register with an approval, carry `instance_id`, and act for their users (`X-MassimoHA-On-Behalf-Of`).
  - The header's levels map to capabilities in `levelCaps` (`internal/server/onbehalf.go`): `view` gets `read`,
    `preferences`, `notifications`; `control` gets those plus `setpoint`, `lock`, `configure`.
  - Every call through an integration is bounded by `integrationCeiling` (`internal/server/auth.go`)
    and the integration's `max_caps`.
  - `IntegrationOfUser` matches only the integration's own user, `<uuid>:`. A user the integration made has
    `users.integration_id` set, and its key carries no `principal.integration`;
    `principal.instance` is set only on behalf.
  - `DELETE /api/v1/integrations/{uuid}` revokes the key and disables the integration;
    `PUT` with `state: disabled` disables it too.
- **Capabilities** are listed by `capabilities` (`internal/server/auth.go`). A guest role holds only
  `guestCapabilities` (`internal/store/roles.go`), and a scoped principal keeps `scopeKept`
  (`internal/server/scope.go`), that set and `configure`.
- **Route modes** (`internal/server/route_modes.go`): `public`, `self`, `maker`, `apartment`, `filtered`, `unscoped`.
  A plain `api(...)` route is `unscoped`. `TestRouteModesTable` holds every route to a hand-written `modeTable`.
- **Commands** (`internal/store/migrations`) have `cube_id` nullable, `user_id`, `token_id`, `idempotency_key`,
  `action`, `target`, `request`, `result`, `state` (`queued`, `sent`, `acknowledged`, `failed`, `dropped`)
  and `finished_at`.
  - An audited route writes the row. `actions` (`internal/server/audit.go`) names the action of every non-GET route,
    `""` for none; `noCommand` names the audited actions that write no command.
  - A `202` is stored `acknowledged` unless its action is in `laterRuns` (`internal/server/commands.go`);
    `finishCommand` ends such a row.
  - `getCommand` admits the author or an `audit` holder; `commandInScope` refuses a scoped caller
    any command of no Cube.
  - Commands of no Cube are in the `history` restore scope.
- **The log** holds the server's rows with no Cube. `logServer` puts them on every Cube's stream, and `storedLog`
  returns them to every unscoped reader. A scoped principal's log holds rows of its rooms alone.
  Rows carry `room_id` and `device_id`, nullable, `ON DELETE SET NULL` (`0300_devices.sql`).
- **The stream** belongs to the Cube runtime, and an apartment's stream merges its Cubes'
  (`internal/server/apartment_events.go`).
  - Ticket targets are `cube:<serial, lower case>` and `apt:<uuid>`; `streamTarget` knows the routes' `{sn}` and `{id}`.
  - The ring, epoch, ids and replay live on the runtime (`since`, `internal/server/resume.go`).
  - `admittedNow` requires `read` at each keep-alive.
- **Restore scopes**, in order (`RestoreScopes`, `internal/store/restore.go`): `settings`, `users`, `integrations`,
  `cubes`, `apartments`, `history`, `identity`. The restore reads the references from the schema.
- **Labels:** `room_labels`, `device_labels` and `apartment_labels`, read by `LabelTable`, keyed by target;
  `MaxLabel` is 64 bytes. The resolver is `labelSet` with `pick` (`internal/server/labels.go`).
  `labels.languages` and `NameField` (`shared/names.tsx`) are built.
- **Scope:** `store.Scope` holds rooms and apartments, no units. `apartment_rooms` has no id of its own.
- **Features** are listed by `featuresOf` (`internal/server/features.go`).
- **Migrations:** the newest is `0305_scope_bound`, `min_reader` 305. A later one may not declare a lower one
  (`loadMigrations`, `internal/store/migrate.go`).
- **The page's regions** live under `internal/server/ui/src/`. There is none for units.
  `shared/field.tsx` has no field of a date alone.
- **AP Apartments** has built here what this plan uses: labels and `NameField`, ticket targets, route modes,
  the scoped capability set, the apartment stream and the memberships. Further work of that plan, not yet pushed,
  changes `auth.go`, `audit.go` and `commands.go`: expect conflicts in Blocks 3 to 5.

### What breno has (read-only, 2026-12-02)

- HeatNexus 1.16.0 has 321 entities, 166 of them enabled, on the circuit, the buffer, the boiler and the gateway.
- What the model must carry, by entity kind:
  - the mode is a `select` with 7 options, and the activity a `sensor` with 21 options given as German text;
  - the system state and the connection are `sensor`s whose options are keys;
  - the fault is a `binary_sensor` with a text `sensor`;
  - the one-off hot-water charge is a `switch` with a `number`;
  - the holiday programme is a `date`;
  - the timed target is the service `heatnexus.set_vorgabe` (temperature, minutes up to 400);
  - refresh is a `button`.
- The HA entry that exports is "Massimo (martin)". The Massimo entry is the only one set up; another was dismissed.

### Design

**The description** (`PUT /api/v1/units/{source key}`, sent whole by the source):

```json
{"kind": "heat_source", "lang": "de", "labels": {"de": "Pelletsheizung"},
 "groups": [{"key": "circuit", "labels": {"de": "Heizkreis"}}],
 "fields": [
   {"key": "mode", "role": "mode", "group": "circuit", "type": "enum", "writable": true,
    "labels": {"de": "Betriebswahl"},
    "options": [{"value": "Standby", "labels": {"de": "Standby"}}, {"value": "Heizbetrieb"}]},
   {"key": "activity", "role": "activity", "group": "circuit", "type": "enum", "options": [{"value": "Standby"}]},
   {"key": "fault", "role": "fault", "type": "bool"},
   {"key": "holiday_until", "group": "circuit", "type": "date", "writable": true}],
 "actions": [
   {"key": "dhw_once", "labels": {"de": "Warmwasser einmal laden"}, "confirm": true,
    "params": [{"key": "temperature", "type": "number", "unit": "°C", "min": 10, "max": 75, "step": 0.5}]},
   {"key": "timed_target", "params": [
     {"key": "temperature", "type": "number", "unit": "°C", "min": 10, "max": 30, "step": 0.5},
     {"key": "minutes", "type": "number", "min": 0, "max": 400, "step": 5}]}]}
```

- **Roles:** `mode`, `activity`, `state`, `fault`, `fault_text`, `connection`, `outside_temp`, `room_temp`,
  `room_target`, `dhw_temp`. Each appears at most once.
- **Types:** `enum`, `number`, `bool`, `text`, `date`, for fields and for action parameters alike.
- **Bounds**, refused with `400` beyond them:
  - the request body is read through `http.MaxBytesReader`, 64 KiB, so a larger one is never decoded;
  - the source key is 1–128 bytes of `[a-z0-9_.:-]`, and so is every key inside the description;
  - 200 fields, 50 options per field, 20 actions, 10 parameters per action;
  - 256 bytes per source label, and for a `text` value; an owner's label keeps `MaxLabel`, 64 bytes (Block 7);
  - a state patch names only fields of the description.
- **State** (`PATCH …/state`): `{"values": {"mode": "Standby", …}, "available": true}`, changed values only.
  A value outside its field's type or options is refused.

**Who sees a unit** (H7, `unitVisible`), in this order:

1. **Capability:** the caller holds `units.read`.
2. **Not its own source:** the caller's integration is resolved from the principal's `integration`,
   or else from its user's `integration_id`. Where it is the unit's, or has the same `InstanceID` as the unit's,
   the caller does not see the unit. This covers the integration's own key, every user it acts for
   and the keys of the users it made. `principal.instance` is not used.
   The source still writes its units and receives their commands through the provider routes and events.
3. **Other integrations:** a caller through another integration, resolved the same way, sees the unit only where the
   source's `units_to_integrations` is on.
4. **Scope:** an unscoped caller sees every unit. A scoped caller sees none until Block 9, and from Block 9 on,
   the units of the apartments of its scope. A user bounded by its maker has there only the apartments that share a
   room with the maker (D13-A).

A unit whose integration is removed (`deleted_at`) is in no answer: the store's reads leave it out (D6-C).

A unit a caller does not see answers `404`, as an unknown one does.
**Controlling** a field or action needs `units.control` and `unitItemAllowed`. Until a per-control filter exists,
that is `unitVisible` plus the item being writable.

**The source's own key**, for the provider routes and the confirmation: `p.integration != nil && p.actsFor == nil`,
and for an existing unit `p.integration.ID` is the unit's `integration_id`. A key of a user the integration made
has no `p.integration`, so it is refused.

**Labels.** A source label is at most 256 bytes, an owner's at most 64 (`MaxLabel`). The owner's are edited with
`rename` by a caller who sees the unit (D10-A). The resolver composes `pick` (`internal/server/labels.go`):
`pick(owner, lang, pick(source, lang, source[lang of the description]))`, the raw key or value where all are empty.
So the order is:

1. the owner's label in the caller's language;
2. the owner's `''`;
3. the source label in the caller's language;
4. the source label in `lang`;
5. the raw key or value.

**A command** (`POST /api/v1/units/{id}/set` or `…/actions/{key}`):

1. it is a `commands` row, the one the audit writes for the route: `beginCommand`
   (`internal/server/commands.go`) inserts it before the handler runs, its `request` holding method, path, query
   and hash. The handler then sets on it:
   - `unit_id`, `cube_id` being NULL;
   - in `request`, beside what it holds, the item and the value or the parameters.
   Its `action` is `unit.set` or `unit.action`, both in `laterRuns`, its `target` `unit:<uuid>`,
   and `Idempotency-Key` works as on every write;
2. a `unit_command` event goes to the source alone, on the units stream of its own key, and the row is `sent`;
3. the source answers `POST /api/v1/units/{id}/commands/{cmd}` with `{"ok": true}` or `{"ok": false, "error": "…"}`.
   The server checks the chain: the command's `unit_id` is the unit in the path, the unit's integration is the caller's,
   and the caller is the source's own key;
4. `finishCommand` makes the row `acknowledged` or `failed`. H3 covers the timeout and a restart.

`GET /api/v1/commands/{id}` reads it as any command: its author, or a caller with `audit` (D11-A).
A scoped author reads it while the unit is visible to them.

**The log** (D8-A): a unit's rows carry `log.unit_id`. Every read of the log and every stream that carries a row
with a unit shows it only to who passes `unitVisible`, so `units.read`, Self and D3-A hold there too.

**The units stream** (`GET /api/v1/units/events`):

- A server-wide ring, like a Cube runtime's, with its own epoch and sequence.
  Ids are `u<epoch>-<seq>`, so they can't be taken for a Cube's.
- A ticket whose target is `units`, beside `cube:<serial>` and `apt:<uuid>`; `streamTarget` learns the case.
- Resume after the last id; `resync` where the ring no longer holds it.
- A caller keeps the stream while it holds `units.read`: `admittedNow`'s demand for `read` is not this stream's.
- Each event is filtered per subscriber by `unitVisible`, and `unit_command` reaches only its source's own key.
- The page opens it only where `GET /api/v1/units` is not empty (D12-A).
- Events:
  - `unit`: the description changed, or a label;
  - `unit_state`: values;
  - `unit_gone`: unavailable;
  - `unit_command`;
  - `command`: a unit command's result, as Cube commands report theirs.

**Demand** (`GET /api/v1/demand`): for each room that calls (a valve open, or actual below target),
its Cube, `room_uid`, actual and target; then the count and the highest and lowest target among them.
It is filtered by the caller's scope.

## Implementation Plan

Every block follows the project contract:

- SPDX headers, comments, `fmt.Errorf` wrapping, `slog` levels;
- every text in all six `ui/i18n/<lang>.json`;
- its documents in the same commit:
  - `docs/api-v1.md` and the OpenAPI file;
  - `docs/store.md` for a migration (section 5) and a capability (section 6);
  - `docs/ui.md` for a part, a card or a field of the data;
  - `docs/user-manual.md` for what a user sees;
- a changelog bullet, `CHANGELOG.d/0.23/<Heading>/<slug>.md`: `Added` for every block, and `Security` beside it
  for Blocks 2, 3 and 9.

Each migration:

- takes the next free number on the branch (`0306` at the time of writing), renumbered at the merge into its
  release's block;
- declares `-- min_reader: 305`, or what the newest migration then declares, since the loader refuses a lower one;
- comes with its `.down.sql`;
- places its tables in `scopeTables` and names every foreign key's `ON DELETE`;
- regenerates `store.sql` with `go test ./internal/store -run TestStoreSQL -update`;
- adds no release fixture, which `make release` makes.

No block sends anything to a real Cube, and none writes to breno.

**Before Block 1:** `packaging/line` on `feat/heatsource` is `0.23`, set in a commit of its own, which is no block's.

Each block is a draft pull request into `feat/heatsource`, which is kept current with `feat/apartments`
by `merge:` commits. No block waits for a block of AP Apartments.

**The verification after every block**, beside the block's own checkpoint:

- focused local tests of the packages touched, at `nice -n 10` with `MASSIMO_ENV_FILE=/dev/null`;
- `gofmt -l .` prints nothing;
- `go vet` for linux, windows and darwin;
- where the UI changed, `make ui-check` and the touched UI test files only;
- where tests changed, `tools/helpers` and `tools/ui-test/idioms`;
- `GUIDELINES/shared/tools/check`;
- then the whole suite on CI, through the block's draft pull request.

For a migration, `TestEveryTableInAScope` is among the tests; for a new route, `TestOpenAPICoversRoutes`
and `TestRouteModesTable`, whose `modeTable` gains a row per route.

`make lan-test`, `make target-test` and `make app-emulator-test` apply to no block.

### Block 1: Units in the store

1. `internal/units`: the description's model, validation and bounds (Design), with no HTTP in it.
2. A migration, the next free number:
   - `units`: id, uuid, `integration_id` (FK to `integrations`, `ON DELETE RESTRICT`), `source_key`, `kind`,
     `description` (JSON, as validated, source labels included), `state` (JSON), `available`, and the columns the
     newest tables have (`0302_apartments.sql`, `0303_labels.sql`): `created_at`, `updated_at`, `updated_by`
     (`ON DELETE SET NULL`, so that a restore of `units` is not refused for a missing user), `version`, `deleted_at`,
     `origin`;
   - a unique index on `(integration_id, source_key)` `WHERE deleted_at IS NULL`;
   - `commands.unit_id`, nullable, FK to `units`, `ON DELETE SET NULL`;
   - `log.unit_id`, nullable, FK to `units`, `ON DELETE SET NULL` (D8-A), added as `0300_devices.sql` adds
     `log.room_id`: `ALTER TABLE`, a partial index on the rows that have one, and the down part drops both;
   - `integrations.units_to_integrations`, `INTEGER NOT NULL DEFAULT 0`.
3. A restore scope `units`, placed **after `integrations`** and before `cubes`, holding `units`:
   - `internal/store/restore.go`: its constant, `RestoreScopes` and the `scopeTables` entry. The entry has no `match`:
     `buildMap` joins each `match` column on its own, so `source_key` would match a unit of another integration.
     Units are joined by uuid;
   - `internal/serverbackup/scopes.go`: its constant, `Scopes`, the table in the package comment and the comment of
     `ParseScopes`;
   - the usage texts of `cmd/massimo/store.go`, and the list of scopes in `README.md`;
   - the page: `SCOPES_BEFORE_CUBES` (`ui/src/serverbackups/restoring.ts`) and `serverbackup.restore.scope.units`
     in six languages;
   - the scope lists of `docs/api-v1.md` and the OpenAPI file, then `make api-types`;
   - `docs/store.md`, "Restore by scope" (section 7).

   Unit commands and unit log rows stay in `history`, as those of no Cube do; `history` comes after `units`.
   The restore reads both new references from the schema: it maps them by uuid and clears them where the unit is
   missing.
4. Store functions:
   - put a description, upserting by `(integration, source_key)` among the rows not removed;
   - patch a state;
   - list and read units, leaving out a unit whose integration has `deleted_at` (D6-C);
   - `Command.UnitID`, in `commandColumns`, `scanCommand` and `AddCommand`;
   - set `unit_id`, and the item and value in `request`, on a command row the audit wrote; `SetCommandState`
     closes it;
   - an event of the log carries its unit.
5. The integration's flag and state (`internal/store/integrations.go`):
   - `Integration.UnitsToIntegrations`, in `integrationColumns`, `scanIntegration` and the `UPDATE` of
     `setIntegration`;
   - `setIntegration` marks the integration's units unavailable in its transaction where the state becomes
     `disabled` (H1); `RevokeIntegration` goes through it.
6. A restore of `integrations` alone keeps the row of an integration it removes, marked removed (`keepRemoved`),
   since its units name it. Those units stay in the table and are left out of every list and read (D6-C),
   with no repair code in the restore. The migration's header and `docs/store.md` say so.

Open for the gate of this block: the owner's confirmation of D6-C.

**Verification:**
- validation tests: each type, each bound, a duplicate role, unknown languages dropped (H6);
- the migration up and down with `additiveMigration`; `units` in `TestSyncColumns`; `description` and `state` in
  `contentColumns` (`internal/store/rule_test.go`);
- store tests: the upsert, a state patch refused against the description, `commands.unit_id` and `log.unit_id`
  set null when a unit goes, a command and a log row read back with their unit;
- integration tests: the flag written and read; disabling and revoking leave the units unavailable;
- restore tests: `units` alone, `integrations` with `units`, and `units` without `integrations` (refused as missing);
  `integrations` alone keeps the units of an integration it removes, and no list or read shows them;
  `history` with and without `units` keeps or clears the unit of a command and of a log row;
- the scope count goes from 6 to 7 in `internal/server/serverrestore_test.go` and, twice, in `newbox_test.go`;
- `make api-types` leaves no difference, `make ui-check`, and the UI test files `test_server_restore.py` and
  `test_new_box.py` with the new scope in its order.

### Block 2: Capabilities

1. `units.read` and `units.control` join `capabilities`, `integrationCeiling` and `guestCapabilities`;
   `scopeKept` follows the last. A guest role may hold both.
2. A data migration (D9-A), for new and upgraded stores alike, with its down part:
   - `units.read` for every role that holds `read`;
   - `units.control` for every role that holds `setpoint` and is not a guest role (`roles.guest`);
   - the same two rules for every integration's `max_caps`, none of which is a guest's.

   It gives the built-in roles what H8 says. It does not copy `0105_notifications_capability`'s pattern,
   which follows `preferences`: the viewer holds that.
3. `levelCaps`: `units.read` at `view`, both at `control` (D2).
4. The fixtures:
   - `capabilities` (`internal/server/auth.go`) and `allCaps` (`internal/store/roles_test.go`);
   - `roleSets` (`internal/server/capabilities_test.go`);
   - the seed expectations (`internal/store/store_test.go`);
   - `TestIntegrationRoleIsTheCeiling` (`internal/server/integrations_test.go`);
   - `TestScopeKeptIncludesNothingDropped` (`internal/server/scope_test.go`), which asserts that `units.*`
     do not exist: that assertion goes, and its wanted set gains both;
   - `internal/store/guest_capability_test.go`;
   - `INTEGRATION_CEILING` of `ui/src/integrations/store.ts`, and the page's capability texts.
5. The capability table of `docs/api-v1.md`, `docs/fragments/_capability-rules.md`, `docs/store.md` section 6.
   They say too that `units.control` can be marked for a second factor, and that calls through an integration
   are never limited by one.

**Verification:**
- `TestPageCapabilitiesAreTheServers`;
- the seed and migration tests per role, a custom role and a custom guest role among them, and an integration's
  `max_caps`;
- an on-behalf call at `view` and at `control` gets the matching capabilities.

### Block 3: Units in the API

1. Provider routes, registered with `capAny` and admitting the source's own key alone (Design: a key of a made user
   has no `p.integration`):
   - `PUT /api/v1/units/{source key}`;
   - `PATCH /api/v1/units/{source key}/state`.
2. Consumer routes, needing `units.read` and passing `unitVisible`:
   - `GET /api/v1/units`;
   - `GET /api/v1/units/{id}`, where `{id}` is the uuid.
3. `unitVisible` and `unitItemAllowed` (H7), the only place either decision is made.
4. The resolver's source layer. Answers carry resolved `label`s alongside the raw values, in the caller's language.
5. `units_to_integrations` in `GET`/`PUT /api/v1/integrations/{uuid}`, needing `integrations`, with an audit line;
   and its switch on the integration's panel.
6. `features.units = "1.0"` (H5). Revoking, deleting or disabling an integration (`PUT` with `state: disabled`)
   marks its units unavailable, by Block 1's store (H1).
7. Every unit route is a plain `api(...)` route, so `unscoped` (H2), with its row in `modeTable`.
8. The audit: every non-GET route has its entry in `actions`. The description `PUT` has an action of its own.
   Until Block 5 it is `""` in `changeLines` and is in `noCommand`: a change line would go through `logChange` to
   `logServer`, and so to every `read` holder, before the log is filtered (D8-A). The state `PATCH` has `""` in
   `actions`, else every state change would write an audit row and a command row. It is the server's first `PATCH`
   route: confirm that the route registration and the route tests take the method.

**Verification:**
- route tests against a fake source:
  - put, patch, the bounds, a body over 64 KiB;
  - another integration's key refused on a foreign source key, and a made user's key and an on-behalf call
    on every provider route;
  - a patch writes no audit and no command row, and a description put no command row and no log line;
- visibility tests, one per rule:
  - the source's own key, its users and a key of a user it made see nothing;
  - a second integration with the same `instance_id` sees nothing;
  - another integration sees the units only with the flag;
  - a scoped principal gets `404`;
  - a viewer sees them and cannot control them;
- a revoked, a deleted and a disabled integration leave their units unavailable;
- `TestOpenAPICoversRoutes`, `TestRouteModesTable`.

### Block 4: The units stream

1. The server-wide ring, epoch, sequence and replay (Design), in a type of its own beside the Cube runtime's.
   The resume code is a method of `runtime` (`since`, `resume.go`): extract what is generic and share it,
   do not copy it.
2. Tickets with the target `units` (a case of its own in `streamTarget`), `POST /api/v1/units/events/ticket`
   (`""` in `actions`), and `GET /api/v1/units/events`.
3. The keep-alive check of this stream asks for `units.read`, not `read` (`admittedNow`),
   so that a caller who holds `units.read` alone keeps it.
4. Events `unit`, `unit_state`, `unit_gone`, each filtered per subscriber by `unitVisible` and resolved
   in the subscriber's language.

**Verification:**
- stream tests: resume after an id, `resync` beyond the ring, a patch reaching a subscriber in its language;
- a caller with `units.read` and no `read` keeps the stream past a keep-alive, and loses it with `units.read`;
- a test that neither the source's own key nor a hidden integration receives the events;
- the Cube and apartment stream tests, unchanged;
- the stream's package under `-race`.

### Block 5: Commands

1. `POST /api/v1/units/{id}/set` `{"key": "...", "value": ...}` and `POST /api/v1/units/{id}/actions/{key}`
   `{"params": {...}}`, needing `units.control` and `unitItemAllowed`. Each:
   - answers `202` with the command;
   - refuses a value outside the field or its parameters (`400`);
   - refuses an unavailable unit (`409 unit_unavailable`).
2. The command row: the actions `unit.set` and `unit.action` in `actions` and `laterRuns`, with their lines in
   `changeLines`; the handler sets its `unit_id`, item and value (Block 1) and its `target`. The `unit_command`
   event goes to the source's own key alone.
   From here on every change line about a unit carries `unit_id`; the description `PUT` gets its line and leaves
   `noCommand`.
3. `POST /api/v1/units/{id}/commands/{cmd}` with the chain check (Design), `""` in `actions`;
   it ends the row with `finishCommand`.
4. The timeout of H3 and `Idempotency-Key`. A restart drops a sent row (`DropUnfinished`), as H3 says.
5. `GET /api/v1/commands/{id}` (D11-A): `getCommand`'s rule for author and `audit` stands;
   `commandInScope`, which refuses a command of no Cube, admits a scoped author while `unitVisible` passes.
6. The log, each row with its `unit_id`:
   - one row per command at its end: unit, item, value, user, result;
   - one row per change of the `mode` role's value, whoever made it.
7. The log's filter (D8-A), in the same commit as the first rows: a row with a unit is shown only to who passes
   `unitVisible`, by every reader of the log:
   - the log's route, its stored rows on a Cube's log among them;
   - every stream that carries such a row; `logServer` sends to every Cube's, so the filter acts per subscriber;
   - the ring's replay (`since`, `replays`);
   - `logAlerts`, `openAlertLines` and the settle route (`settleLogAlert`).

Open decisions, each a decision before Block 5:

- A restore that removes a unit, or takes `history` without it, clears `unit_id`, and the row is then an ordinary
  server row that every unscoped `read` holder sees; a binary before this plan would show it so after a rollback.
  Proposed: write unit log rows with `visibility = 'audit'` besides `unit_id`, and admit them by `unitVisible`,
  so that a row without its unit, or read by an older binary, goes to `audit` holders alone.
- `audit` is in `integrationCeiling`, so another integration with the flag off could read unit commands through
  `getCommand` under D11-A. Proposed: a caller through an integration also needs `unitVisible`.
  The `command` event of the units stream has D11-A's audience too, not `unitVisible` alone.

**Verification:**
- the round trip against a fake source: acknowledged, failed, timeout, a late confirmation, a restart;
- a repeat with the same `Idempotency-Key`;
- a confirmation from another integration, from the source's key with the on-behalf header, from a made user's key
  and for a command of another unit: each refused;
- the command read by its author, by an `audit` holder, and not by another user;
- a stream test: no other subscriber sees `unit_command`;
- the log rows, and their absence in the log and on the streams of a caller without `units.read`,
  of the source and of an integration without the flag.

### Block 6: The page

1. A region `internal/server/ui/src/units/`, mounted with `mounter` into a slot of the skeleton:
   one part per unit, in a "Heating" card (`section.tile` with an `h3`). The card is hidden while the caller sees
   no unit or lacks `units.read`.
2. The data:
   - `units` becomes a field of `state`, and `state.units` joins `wholeFields` (`internal/server/ui_test.go`);
   - it is written whole by the load of `app.js` and by the part's stream handler, through `shared/data.ts`;
   - the table of `docs/ui.md` "The data" names both.

   The page opens the units stream only where the load finds a unit (D12-A).
3. Each field is built from its type with `shared/` elements:
   - an `enum`: `Select` where writable, text where not;
   - a `number`: `NumberField` with its unit;
   - a `bool`: `Switch`;
   - a `date`: a new field of a date alone in `shared/field.tsx`, with its row in `docs/ui.md`;
     `DateTime` is `datetime-local`;
   - an action: a button, asking first where `confirm` is set (`Question`, `useAsk`), with its parameters in a small
     form.

   A writable field keeps a draft (`useDraft`, `FormFooter`). Controls appear only where `unitItemAllowed` would
   pass, as the answer says per item.
4. Groups appear as sections (`GroupTitle`). A running command shows "pending", and a failure shows as a toast
   (`createToast`). An unavailable unit is shown greyed, with the time of its last state.
5. The header summary (H4, D14-A): the first `heat_source` of `state.units`, which is already filtered by
   `unitVisible`, so there is no check of its own: mode · activity, and a warning mark while `fault` is true.
   A click opens the card. A new step of `header/fold.ts` hides the summary before anything else folds,
   and a fault shows in the header's pile too (`header/Pile.tsx`), so that a phone shows it.
6. API text appears only as text. The roles' headings are i18n keys in all six languages (L5).

Open for the gate of this block: where the heating card belongs once the home page with Cube cards,
a plan of its own, has landed. Unchecked here.

**Verification:**
- `make ui-check`;
- the UI test files of this block:
  - at 390 and 1100 px, light and dark, against a fake source set up by the test kit;
  - a writable enum, a date, a confirmed action, the pending state, an unavailable unit;
  - the header at both widths, and a fault at 390 px;
  - keyboard use, and a viewer without controls;
- `TestSharedPartsKnowNoRegion`, `TestUINoHTMLInjection`, `TestStateWrittenWhole` and `TestUITranslations`.

### Block 7: The owner's labels

1. A migration adds `unit_labels` in the `units` scope, unique `(unit_id, item, language)`, with:
   - `unit_id` (`ON DELETE CASCADE`);
   - `item`: `''`, `group:<key>`, `field:<key>`, `option:<field>:<value>` or `action:<key>`;
   - `language` (one of the six, or `''`);
   - `label`, at most `MaxLabel` (64 bytes), cleaned as `CleanLabel` does;
   - the replication columns.
2. Routes with a path per item, as `NameField` needs one target per path:
   `GET /api/v1/units/{id}/items/{item}/labels` and `PUT`/`DELETE …/labels/{lang}`, needing `rename` and the unit
   visible (D10-A), each with its entry in `actions` and `modeTable`.
   The unit's own name, item `''`, has a path of its own without a segment for it, `/api/v1/units/{id}/labels`.
   Their change lines carry `unit_id`.
   An item not in the current description is refused (`400 unknown_item`) when written.
   One that leaves the description later keeps its labels (L3).
   Confirm that an option's value, which is the source's text, survives as part of a path, encoded.
3. The resolver's owner layer, in front of the source layer. `LabelTable` is keyed by target alone, so
   `unit_labels` has its own reader. A changed label calls `labelsChanged` and sends `unit`.
4. On the card's settings, a "Labels" list: one row per group, field, option and action, each a `NameField`
   whose main input edits the default (`''`) label, with the source's text as its placeholder.
   Confirm in `shared/names.tsx` how the main input saves, and extend the shared element where it cannot do this.

**Verification:**
- store tests: the cascade, an item that leaves and comes back;
- the resolver's five steps;
- route tests: a caller with `rename` and no `units.control` writes; one with `units.control` and no `rename`
  is refused;
- a stream test for a changed label;
- the UI test file of the list.

### Block 8: The heat-demand summary

1. `GET /api/v1/demand` (Design), needing `read`, of route mode `filtered`. For a scoped caller it holds only the
   rooms of its scope and omits the Cube, as `scopedCommandView` does.
2. A line on the heating card: "n rooms call for heat, targets x–y °C".

**Verification:**
- tests with the fake Cube: valves open and closed, actual above and below target;
- a scoped caller sees only its rooms, and no Cube;
- `TestOpenAPICoversRoutes`, `TestRouteModesTable`.

### Block 9: Units in apartments

1. A migration adds `apartment_units` in the `apartments` scope: id, uuid, apartment, `unit_uuid`, `created_at`,
   `created_by`. The unit is held by uuid, as `apartment_rooms` holds rooms: checked on write, and shown as lost
   where it is gone. Unlike `apartment_rooms` the row has an id of its own, as `apartment_users` has (H7).
2. `PUT`/`DELETE /api/v1/apartments/{id}/units/{unit uuid}`, needing `apartments`, with an audit line;
   its change line carries `unit_id`.
3. `store.Scope` learns the units of its apartments, those left after a bound by a maker (D13-A).
   `unitVisible`'s scope rule reads them. The unit routes move from `unscoped` to `filtered`, their rows of
   `modeTable` with them.
4. The apartment view (AP Apartments Block 7) shows the heating card with the apartment's units, fed through the
   view and its stream: a scoped user's page reads no Cube route (`cubeless`, `app.js`). The page opens no units
   stream there (D12-A).
5. The apartment's stream carries the units' events. It merges per Cube (`apartment_events.go`), so the units are
   one more member of it:
   - a reserved part of 12 characters, without `:`, `,` or `-`, since `parseAptCursor` drops any other,
     that no Cube's keyed part (hex) can be;
   - live events reach it through `byPart`, and the unit kinds join `aptKinds`;
   - `aptKinds` alone is not enough: `holdsRoom` also drops the server's events and those of no held room,
     so it takes the units' events by their own rule;
   - each event is filtered per subscriber by `unitVisible`, not by the room;
   - a scoped stream resyncs instead of resuming, as now; an unscoped one resumes the units by their own part.
6. The page: a unit picker on the apartment's settings.
   When a unit goes into a second apartment, it warns that either apartment can then switch it for both.
   The warning is on the page only; the log gets nothing beyond the assignment's audit line.

**Verification:**
- visibility tests: in, out, in two apartments, a lost unit, a user bounded by its maker with and without a room
  shared;
- a scoped author reads its command while the unit is visible, and not after;
- the stream filter and the cursor of a scoped and an unscoped subscriber;
- `TestRouteModesTable` with the new routes;
- the UI test file of the picker and the warning.

### Block 10: Documents

1. `docs/homeassistant.md`:
   - units: what the integration sends, how commands come back, what it does not get back (Self), and the flag (D3);
   - the owner's steps in HA for C1: HeatNexus's Automatik on the circuit, up to 10 `climate.massimo_*` rooms,
     `raum_art` `minimum` or `mittel`, the "recommend" mode first.
2. `docs/design.md` section 4: units, the open lease for a rule of Massimo's own (C2), and what a user bounded by
   its maker sees (D13-A).
3. `docs/roadmap.md`:
   - AP UnitExport in `metaworx/massimo-homeassistant`;
   - the per-apartment filter of controls (H7);
   - the routing of the room sensor through Loxone, as a hardware note: a resistance emulator for a passive sensor,
     failing cold, only if C1 does not suffice.
4. `GUIDELINES/wip/HANDOVER.md`, by the coordinating session at its end.

**Verification:** `GUIDELINES/shared/tools/check-citations.sh`; links checked.

### After this plan: AP UnitExport (massimo-homeassistant)

A plan of its own, written once Block 5 is merged, and reviewed as this one is.

- An options step "Show in Massimo":
  - HA devices picked;
  - entities suggested (those with no `entity_category`, plus the fault diagnostics);
  - roles and groups suggested and confirmed.
- The export:
  - the description, with source labels from HA's translations;
  - state changes throttled to about one per second.
- Commands as HA services (`select.select_option`, `switch.turn_on`, `number.set_value`, `date.set_value`,
  `button.press`, `heatnexus.set_vorgabe`), each confirmed.
- No import of its own units (Self): the integration's Massimo entities leave out units that came from it.
- `sensor.massimo_heat_demand`.
- A trial on breno with "Massimo (martin)", on the owner's word.

## Proposed commit message

This revision:

```
chore(aps): +HeatSource v1.3

AP HeatSource v1.3 takes the owner's decisions of 2026-12-25 and brings the plan up to the built Apartments blocks.

Key changes:
- release 0.23; unit log rows filtered by visibility; upgrade grants
- the two NOTEs folded in, and the review's findings settled
- every block's steps and verification corrected

File-revision-v1: GUIDELINES/wip/2026-12-03_12-10_AP_HeatSource_external_heating_unit.md::v1.3::2026-12-25::All::Decisions D7-A to D14-A taken and the two notes folded in.
Assisted-by: claude-code:claude-fable-5-2
```

Per block, for example Block 1:

```
feat(units): Keep units an integration provides

Massimo learns of heating units through registered integrations: a unit's description, with fields, options, actions and the source's labels, and its state, are kept in the store under the integration that sent them.

Key changes:
- internal/units: the description's model, validation and bounds
- migration: units, the unit of a command and of a log row, the flag
- restore: a units scope after integrations, also on the command line and the page

AP HeatSource v1.3, Block 1

Assisted-by: claude-code:claude-sonnet-5-6
```

## Change History

- **v1.0** (2026-12-03): First revision, from the owner's evaluation of 2026-12-02 and 2026-12-03:
  B, C1, tasks a+b+e+f, the two capabilities, logging, L1–L5 A, review before Block 1.
- **v1.1** (2026-12-03): Folds in NOTE HeatSource v1.0 "review findings" (blockers 1–2, should 3–9, notes 10–13)
  and the owner's answers:
  - commands in `commands` (R2);
  - the units scope after `integrations`;
  - a units stream of its own (now Block 4);
  - the capabilities with the routes (now Block 2), with `manager`, the fixtures, the seed migration and `levelCaps` (D2);
  - the command chain check;
  - the page's tests and data writes;
  - the request and key bounds;
  - Self, never back to the source, by integration and installation id;
  - D3-A, `units_to_integrations`;
  - D4-A, units in apartments (new Block 9), a page warning only, and H7's single check for a later filter of controls;
  - the AP Apartments amendment.
  Blocks renumbered: 2→3, 3→5, 4→2, 5→6, 6→7, 7→8, 8→10.
- **v1.2** (2026-12-03): Folds in NOTE HeatSource v1.1 "block 1 before apartments", the owner's decisions at the gate before Block 1,
  numbered D5 and D6 here, the NOTE's D1 and D2, since this plan's D1–D4 are taken:
  D5-A, Block 1 before AP Apartments' Blocks 5, 6 and 10, the gate moved to Block 2, migration `0107`;
  D6-A, finding 9 of the v1.1 review accepted and documented in Block 1, with a restore test.
  The v1.0 review is named by its commit, its file being gone (`check-citations.sh`).
  Findings 1-5, 7 and 8 of the v1.1 review stay open for the blocks they concern.
- **v1.3** (2026-12-25): The owner's decisions D7-A to D14-A: release 0.23, unit log rows with their unit and
  filtered by its visibility, the grants at the upgrade, labels with `rename`, who reads a unit command, when the
  page opens the units stream, what a user bounded by its maker sees, and the header summary.
  Folds in "NOTE HeatSource v1.1: review findings" and "NOTE HeatSource v1.1: block 1 before apartments".
  Findings 1-8 of the review are settled: 1 by D11-A, 3 by D9-A, 2, 4, 7 and 8 in Design and the blocks,
  6 by a step of Block 9, and 5 moot, only a `streamTarget` case being left to build; 9 was settled by D6-A.
  The prerequisites are met: the AP Apartments blocks the plan waited for are built, and its gates are gone.
  Stale facts corrected against `feat/apartments`: route modes, restore scopes, ticket targets, the audit's and the
  commands' paths, the resolver, the fixtures, the migration numbers and `min_reader`, and the verification rule.
  A review before presenting corrected Block 1's restore scope, command row, columns and tests, proposes D6-C,
  and adds the log readers, the provider routes' predicate and two open decisions before Block 5.
