# AP HeatSource v1.2: The heating unit, bridged

## TL;DR

A registered integration (Home Assistant first) sends Massimo a generic "unit": a heat source with its fields,
options and actions. Massimo shows it on a card and in the header, and sends commands back to the integration.

- Massimo: Cube only → + units, provided by an integration
- Model: typed fields with `role` and `group`, actions with parameters
- Names: source labels per language, under the owner's labels
- Commands: the existing `commands` table, confirmed by the source, logged
- Rights: + `units.read`, `units.control`; also through Home Assistant's users
- Visibility: never back to its source; to other integrations by a flag; to scoped users by apartment
- Stream: a units stream of its own
- Runs after AP Apartments' Blocks 5, 6 and 10 - Block 1 before them; Block 9 after its Block 12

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
| L4-A | This plan follows AP Apartments' Blocks 5 and 6, and reuses its resolver, `labels.languages` and `NameField` |
| L5-A | Labels are for display only: commands carry raw values; the summary's headings are Massimo's i18n; no source vocabulary in Massimo's i18n |
| R2 | The review's finding 2: unit commands are rows of the existing `commands` table |
| D2 | A user an integration acts for gets `units.read` at level `view` and `units.control` at level `control` |
| Self | A unit is never offered back to its source: not to the source integration's key, not to the users it acts for, not to an integration with the same installation id |
| D3-A | `integrations.units_to_integrations`, off by default: whether other integrations see a source's units |
| D4-A | Units are assigned to apartments; a scoped principal sees a unit only in one of its apartments. The page warns when a unit goes into a second apartment; the log gets no warning. The check is built so that a per-apartment filter of single controls can be added later |
| Order | Units stay hidden from scoped principals until Block 9, which runs after AP Apartments' Block 12 |
| Amend | AP Apartments' D4-A kept set gains `units.read` and `units.control`, recorded in a NOTE on AP Apartments v1.1 |
| Review | A second agent reviews each plan once final, before its first block |

### Decisions made in this plan

- **H1:** a unit belongs to the integration that sent it, keyed `(integration, source key)`.
  Revoking or deleting the integration marks its units unavailable. They are not deleted.
- **H2:** until Block 9, unit routes take AP Apartments' scope mode `unscoped`, so a scoped principal gets `404`.
  Block 9 replaces that with the apartment filter.
- **H3:** a command the source has not confirmed within 60 s is `failed` with `timeout`.
  A confirmation that comes later is logged and changes nothing.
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

### What exists (2026-12-03, `main`)

- **Integrations** register with an approval, carry `instance_id`, and act for their users (`X-MassimoHA-On-Behalf-Of`).
  - The header's levels map to capabilities in `levelCaps` (`internal/server/onbehalf.go:51`): `view` gets `read`,
    `preferences`, `notifications`; `control` gets those plus `setpoint`, `lock`, `configure`.
  - Every call through an integration is bounded by `integrationCeiling` (`internal/server/auth.go:88`)
    and the integration's `max_caps`.
- **Roles** are seeded as `roleSets` holds them (`internal/server/capabilities_test.go:27`):
  `manager`, `operator`, `guest`, `viewer`, `integration`.
  The seed is checked in `internal/store/store_test.go`. A new capability reaches existing roles by a migration,
  as `0105_notifications_capability` did.
- **Commands** (`0002_commands_auth.sql:25`, rebuilt by `0014_log.sql`) have:
  - `cube_id` nullable;
  - `user_id`, `token_id`, `idempotency_key`;
  - `action`, `target`, `request`, `result`;
  - `state` in `queued`, `sent`, `acknowledged`, `failed`, `dropped`;
  - `finished_at`.
  `GET /api/v1/commands/{id}` reads them. Commands of no Cube are in the `history` restore scope.
- **The stream** belongs to the Cube runtime:
  - the ticket is bound to a Cube (`internal/server/auth.go:752`, checked on redeem at `:801`);
  - the ring, epoch, ids and replay live on the runtime (`internal/server/resume.go:120`, `:149`).
- **Restore scopes**, in order (`internal/store/restore.go:73`): `settings`, `users`, `integrations`, `cubes`,
  `history`, `identity`.
- **Features** are listed by `featuresOf` (`internal/server/features.go:17`).
- **Migrations:** this plan takes the next free numbers when its blocks run. AP Apartments' blocks take numbers first.
- **The page's regions** live under `internal/server/ui/src/`. There is none for units.
- **AP Apartments**, in blocks still to run, defines:
  - the label tables and the name resolver (Block 5);
  - `labels.languages` and `NameField` (Block 6);
  - route scope modes (Block 10);
  - the scoped capability set D4-A (Block 9);
  - the membership guard lifted (Block 12).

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
  - 256 bytes per label, and for a `text` value;
  - a state patch names only fields of the description.
- **State** (`PATCH …/state`): `{"values": {"mode": "Standby", …}, "available": true}`, changed values only.
  A value outside its field's type or options is refused.

**Who sees a unit** (H7, `unitVisible`), in this order:

1. **Capability:** the caller holds `units.read`.
2. **Not its own source:** a caller whose integration is the unit's, or has the same `instance_id`, does not see it.
   This covers the integration's own key and every user it acts for.
   The source still writes its units and receives their commands through the provider routes and events,
   which are bound to its own key.
3. **Other integrations:** a caller through another integration sees the unit only where the source's
   `units_to_integrations` is on.
4. **Scope:** an unscoped caller sees every unit. A scoped caller sees none until Block 9,
   and from Block 9 on, the units of its apartments.

A unit a caller does not see answers `404`, as an unknown one does.
**Controlling** a field or action needs `units.control` and `unitItemAllowed`. Until a per-control filter exists,
that is `unitVisible` plus the item being writable.

**The resolver** (AP Apartments Block 5), with the layers of L1:

1. the owner's label in the caller's language;
2. the owner's `''`;
3. the source label in the caller's language;
4. the source label in `lang`;
5. the raw key or value.

**A command** (`POST /api/v1/units/{id}/set` or `…/actions/{key}`):

1. it is a `commands` row:
   - `cube_id` NULL and `unit_id` set;
   - `action` `unit.set` or `unit.action`;
   - `target` `unit:<uuid>`;
   - `request` holds the item and the value or the parameters;
   - `state` `queued`, `Idempotency-Key` as on every write;
2. a `unit_command` event goes to the source alone, on the units stream of its own key, and the row becomes `sent`;
3. the source answers `POST /api/v1/units/{id}/commands/{cmd}` with `{"ok": true}` or `{"ok": false, "error": "…"}`.
   The server checks the chain: the command's `unit_id` is the unit in the path, the unit's integration is the caller's,
   and the caller is the integration's own key, without the on-behalf header;
4. the row becomes `acknowledged` or `failed`, with `finished_at`. H3 covers the timeout.

`GET /api/v1/commands/{id}` reads it as any command, its visibility that of its unit.

**The units stream** (`GET /api/v1/units/events`):

- A server-wide ring, like a Cube runtime's, with its own epoch and sequence.
  Ids are `u<epoch>-<seq>`, so they can't be taken for a Cube's.
- A ticket whose target is `units` rather than a Cube (AP Apartments Block 7 turns ticket targets into
  `cube:<key>`/`apt:<uuid>`; `units` joins them).
- Resume after the last id; `resync` where the ring no longer holds it.
- Each event is filtered per subscriber by `unitVisible`, and `unit_command` reaches only its source's own key.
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
- a `CHANGELOG.d/` bullet: `Added` for every block, and `Security` beside it for Blocks 2, 3 and 9.

Each migration:

- takes the next free number, with its `.down.sql`;
- places its tables in `scopeTables` and names every foreign key's `ON DELETE`;
- regenerates `store.sql` with `go test ./internal/store -run TestStoreSQL -update`;
- adds no release fixture, which `make release` makes.

No block sends anything to a real Cube, and none writes to breno.

**Before Block 2:** AP Apartments' Blocks 5, 6 and 10 are merged.
Block 1 is store-only and uses none of what they add,
so it runs before them (D5-A); AP Apartments' Block 1 is merged (`0106_devices`).
**Before Block 9:** AP Apartments' Block 12 is merged, and the NOTE amending its D4-A is folded in there.

**The verification after every block**, beside the block's own checkpoint:

- `make ui`, then `MASSIMO_ENV_FILE=/dev/null go test ./...`;
- `make race`;
- `gofmt -l .` prints nothing;
- `go vet ./...` for linux, windows and darwin;
- `make cross-check`;
- for a change under `internal/server/ui/src/`, `make ui-check`;
- for a change under `internal/server/ui/`, `make ui-test`;
- for a migration, `TestEveryTableInAScope` among the tests;
- for a new route, `TestOpenAPICoversRoutes` and AP Apartments' route table test among the tests.

`make lan-test`, `make target-test` and `make app-emulator-test` apply to no block.

### Block 1: Units in the store

1. `internal/units`: the description's model, validation and bounds (Design), with no HTTP in it.
2. A migration, `0107`, the next free number;
   AP Apartments takes the numbers after it, as its plan names them only "at the time of writing":
   - `units`: id, uuid, `integration_id` (FK to `integrations`, `ON DELETE RESTRICT`), `source_key`,
     unique `(integration_id, source_key)`, `kind`, `description` (JSON, as validated, source labels included),
     `state` (JSON), `available`, `updated_at`, and the replication columns;
   - `commands.unit_id`, nullable, FK to `units`, `ON DELETE SET NULL`;
   - `integrations.units_to_integrations`, `INTEGER NOT NULL DEFAULT 0`.
3. A restore scope `units`, placed **after `integrations`** and before `cubes` in `RestoreScopes`, holding `units`.
   Unit commands stay in `history`, as commands of no Cube do; `history` comes after `units`.
4. Store functions:
   - put a description, upserting by `(integration, source_key)`;
   - patch a state;
   - list and read units;
   - mark an integration's units unavailable;
   - write a unit command, and close one.

5. A restore of `integrations` alone leaves units whose integration is gone (finding 9 of
   [`NOTE HeatSource v1.1: review findings`](2026-12-03_14-45_NOTE_HeatSource_v1.1_review_findings.md)):
   accepted and documented, with no repair code (D6-A).
   Rule 2 of `unitVisible` hides such a unit, and H1 keeps units, never deletes them.
   The migration's header and `docs/store.md` say so.

**Verification:**
- validation tests: each type, each bound, a duplicate role, unknown languages dropped (H6);
- store tests: the upsert, a state patch refused against the description, `commands.unit_id` set null when a unit goes;
- restore tests: `units` alone, `integrations` with `units`, and `units` without `integrations` (refused as missing);
  `integrations` alone keeps the units of an integration it removes.

### Block 2: Capabilities

1. `units.read` and `units.control`:
   - seeded by H8 for new stores;
   - granted to the existing roles by a migration, as `0105_notifications_capability` did;
   - both in `integrationCeiling`.
2. `levelCaps`: `units.read` at `view`, both at `control` (D2).
3. The fixtures:
   - `roleSets` (`internal/server/capabilities_test.go:27`);
   - the seed expectations (`internal/store/store_test.go`);
   - `TestIntegrationRoleIsTheCeiling` (`internal/server/integrations_test.go`);
   - `INTEGRATION_CEILING` of `ui/src/integrations/store.ts`, and the page's capability texts.
4. The capability table of `docs/api-v1.md`, `docs/fragments/_capability-rules.md`, `docs/store.md` section 6.

**Verification:**
- `TestPageCapabilitiesAreTheServers`;
- the seed and migration tests per role;
- an on-behalf call at `view` and at `control` gets the matching capabilities.

### Block 3: Units in the API

1. Provider routes, from a registered integration's own key without the on-behalf header:
   - `PUT /api/v1/units/{source key}`;
   - `PATCH /api/v1/units/{source key}/state`.
2. Consumer routes, needing `units.read` and passing `unitVisible`:
   - `GET /api/v1/units`;
   - `GET /api/v1/units/{id}`, where `{id}` is the uuid.
3. `unitVisible` and `unitItemAllowed` (H7), the only place either decision is made.
4. The resolver's source layer. Answers carry resolved `label`s alongside the raw values, in the caller's language.
5. `units_to_integrations` in `GET`/`PUT /api/v1/integrations/{uuid}`, needing `integrations`, with an audit line;
   and its switch on the integration's panel.
6. `features.units = "1.0"` (H5). Revoking or deleting an integration marks its units unavailable (H1).
7. Every unit route takes the scope mode `unscoped` (H2).

**Verification:**
- route tests against a fake source:
  - put, patch, the bounds, a body over 64 KiB;
  - another integration's key refused on a foreign source key;
- visibility tests, one per rule:
  - the source's own key and its users see nothing;
  - a second integration with the same `instance_id` sees nothing;
  - another integration sees the units only with the flag;
  - a scoped principal gets `404`;
  - a viewer sees them and cannot control them;
- `TestOpenAPICoversRoutes`, and the Apartments route table test.

### Block 4: The units stream

1. The server-wide ring, epoch, sequence and replay (Design), in a type of its own beside the Cube runtime's,
   sharing the resume code where it is generic and not copying it.
2. Tickets with the target `units`, `POST /api/v1/units/events/ticket`, and `GET /api/v1/units/events`.
3. Events `unit`, `unit_state`, `unit_gone`, each filtered per subscriber by `unitVisible` and resolved
   in the subscriber's language.

**Verification:**
- stream tests: resume after an id, `resync` beyond the ring, a patch reaching a subscriber in its language;
- a test that neither the source's own key nor a hidden integration receives the events;
- `make race`.

### Block 5: Commands

1. `POST /api/v1/units/{id}/set` `{"key": "...", "value": ...}` and `POST /api/v1/units/{id}/actions/{key}`
   `{"params": {...}}`, needing `units.control` and `unitItemAllowed`. Each:
   - answers `202` with the command;
   - refuses a value outside the field or its parameters (`400`);
   - refuses an unavailable unit (`409 unit_unavailable`).
2. The `unit_command` event to the source's own key alone, and the row `sent`.
3. `POST /api/v1/units/{id}/commands/{cmd}` with the chain check (Design).
4. The timeout of H3, `Idempotency-Key`, and `GET /api/v1/commands/{id}`.
5. The log:
   - one row per command at its end: unit, item, value, user, result;
   - one row per change of the `mode` role's value, whoever made it.

**Verification:**
- the round trip against a fake source: acknowledged, failed, timeout, a late confirmation;
- a repeat with the same `Idempotency-Key`;
- a confirmation from another integration, from the source's key with the on-behalf header,
  and for a command of another unit: each refused;
- a stream test: no other subscriber sees `unit_command`;
- the log rows.

### Block 6: The page

1. A region `internal/server/ui/src/units/`, one part per unit, drawn into a "Heating" card in the skeleton.
   The card is hidden while the caller sees no unit or lacks `units.read`.
2. The data:
   - `units` becomes a field of `state`;
   - it is written whole by the load of `app.js` and by the part's stream handler, through `shared/data.ts`;
   - `docs/ui.md` ("The data") names both.
3. Each field is built from its type with `shared/` elements:
   - an `enum`: a menu where writable, text where not;
   - a `number`: a number field with its unit;
   - a `bool`: a switch;
   - a `date`: a date field;
   - an action: a button, asking first where `confirm` is set, with its parameters in a small form.
   A writable field keeps a draft. Controls appear only where `unitItemAllowed` would pass, as the answer says per item.
4. Groups appear as sections. A running command shows "pending", and a failure shows as a toast.
   An unavailable unit is shown greyed, with the time of its last state.
5. The header shows the first visible `heat_source` (H4): mode · activity, and a warning mark while `fault` is true.
   A click opens the card.
6. API text appears only as text. The roles' headings are i18n keys in all six languages (L5).

**Verification:**
- `make ui-check`;
- `make ui-test`:
  - at 390 and 1100 px, light and dark, against a fake source set up by the test kit;
  - a writable enum, a confirmed action, the pending state, an unavailable unit;
  - keyboard use, and a viewer without controls;
- `TestSharedPartsKnowNoRegion`, `TestUINoHTMLInjection`, `TestStateWrittenWhole` and `TestUITranslations`.

### Block 7: The owner's labels

1. A migration adds `unit_labels` in the `units` scope, unique `(unit_id, item, language)`, with:
   - `unit_id` (`ON DELETE CASCADE`);
   - `item`: `''`, `group:<key>`, `field:<key>`, `option:<field>:<value>` or `action:<key>`;
   - `language` (one of the six, or `''`);
   - `label`;
   - the replication columns.
2. `PUT`/`DELETE /api/v1/units/{id}/labels/{lang}` with `{"item": "...", "label": "..."}`, needing `units.control`.
   An item not in the current description is refused (`400 unknown_item`) when written.
   One that leaves the description later keeps its labels (L3).
3. The resolver's owner layer, in front of the source layer. A changed label sends `unit`.
4. On the card's settings, a "Labels" list: one row per group, field, option and action, each a `NameField`,
   with the source's text as its placeholder.

**Verification:**
- store tests: the cascade, an item that leaves and comes back;
- the resolver's five steps;
- a stream test for a changed label;
- `make ui-test` for the list.

### Block 8: The heat-demand summary

1. `GET /api/v1/demand` (Design), needing `read`, filtered by the caller's scope.
2. A line on the heating card: "n rooms call for heat, targets x–y °C".

**Verification:**
- tests with the fake Cube: valves open and closed, actual above and below target;
- a scoped caller sees only its rooms.

### Block 9: Units in apartments

Runs after AP Apartments' Block 12.

1. A migration adds `apartment_units` in the `apartments` scope: id, uuid, apartment, `unit_uuid`, `created_at`,
   `created_by`. The unit is held by uuid, as `apartment_rooms` holds rooms: checked on write, and shown as lost
   where it is gone.
2. `PUT`/`DELETE /api/v1/apartments/{id}/units/{unit uuid}`, needing `apartments`, with an audit line.
3. `unitVisible`'s scope rule: a scoped principal sees the units of its apartments.
   Unit routes move from `unscoped` to that filter.
4. The apartment view (AP Apartments Block 7) shows the heating card with the apartment's units,
   and the apartment's stream carries their events.
5. The page: a unit picker on the apartment's settings.
   When a unit goes into a second apartment, it warns that either apartment can then switch it for both.
   The warning is on the page only; the log gets nothing beyond the assignment's audit line.

**Verification:**
- visibility tests: in, out, in two apartments, a lost unit;
- the stream filter for a scoped subscriber;
- the Apartments route table test with the new routes;
- `make ui-test` for the picker and the warning.

### Block 10: Documents

1. `docs/homeassistant.md`:
   - units: what the integration sends, how commands come back, what it does not get back (Self), and the flag (D3);
   - the owner's steps in HA for C1: HeatNexus's Automatik on the circuit, up to 10 `climate.massimo_*` rooms,
     `raum_art` `minimum` or `mittel`, the "recommend" mode first.
2. `docs/design.md` section 4: units, and the open lease for a rule of Massimo's own (C2).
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
chore(aps): +HeatSource v1.1, -NOTE HeatSource v1.0, +NOTE Apartments v1.1

AP HeatSource v1.1 folds in the second agent's review and the owner's
answers: unit commands in the commands table, the units scope after
integrations, a units stream of its own, the capabilities with the
routes, units never offered back to their source, a flag for other
integrations, and units in apartments. A NOTE on AP Apartments records
that its scoped capability set gains the two unit capabilities.

File-revision-v1: GUIDELINES/wip/2026-12-03_12-10_AP_HeatSource_external_heating_unit.md::v1.1::2026-12-03::All::Review and owner's answers folded in.
File-revision-v1: GUIDELINES/wip/2026-12-03_14-30_NOTE_Apartments_v1.1_units_in_the_scoped_set.md::v1.1::2026-12-03::All::Units in the scoped set.
Assisted-by: zoo-code:claude-opus-5-5
```

Per block, for example Block 1:

```
feat(units): Keep units an integration provides

Massimo learns of heating units through registered integrations: a
unit's description, with fields, options, actions and the source's
labels, and its state, are kept in the store under the integration
that sent them.

Key changes:
- internal/units: the description's model, validation and bounds
- migration: units, commands.unit_id, integrations.units_to_integrations
- restore: a units scope after integrations

AP HeatSource v1.1, Block 1

Assisted-by: zoo-code:claude-opus-5-5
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
