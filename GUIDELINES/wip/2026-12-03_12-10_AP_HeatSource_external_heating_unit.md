# AP HeatSource v1.0: The heating unit, bridged

## TL;DR

A registered integration (Home Assistant first) sends Massimo a generic "unit": a heat source with its fields, options and actions.
Massimo shows it on a card and in the header, and sends commands back to the integration over the event stream.

- Massimo: Cube only → + units, provided by an integration
- Model: fields `enum`/`number`/`bool`/`text`/`date`, `role` and `group`, actions
- Names: source labels per language, under the owner's labels (`unit_labels`)
- Commands: queued → sent → done/failed, confirmed by the source, logged
- Rights: + `units.read`, `units.control`; scoped principals `404`
- Page: a "Heating" card, mode · activity · fault in the header
- Demand: the rooms calling for heat, with their targets
- Runs after AP Apartments' Blocks 5, 6 and 10
- A second agent reviews this plan before Block 1

### Blocks

1. Units in the store: model, tables, source labels
2. Units in the API: description, state, events, the resolver's source layer
3. Commands: round trip, timeout, idempotency, log
4. Capabilities `units.read` and `units.control`
5. The page: the heating card and the header summary
6. The owner's labels: `unit_labels`, routes, the card's label list
7. The heat-demand summary
8. Documents: Home Assistant, the owner's Automatik steps, roadmap

## Discussion

The owner's evaluation ran from 2026-12-02 to 2026-12-03 in five rounds (untracked).
What it settled is written out here, so this plan stands alone.
Every value below that names hardware is a placeholder or a HeatNexus entity *kind*, never a serial.

### Decisions taken by the owner

| # | Decision |
|---|---|
| 1-B | Home Assistant sends the unit to Massimo through the registered integration; Massimo knows no HA vocabulary |
| C1 | The coupling of rooms to the heat source is HeatNexus's Automatik in HA, fed by Massimo's room `climate` entities; no control rule in Massimo. A Massimo rule (C2) stays possible and is not built |
| Tasks | The card offers (a) the operating mode, (b) a one-off hot-water charge, (e) a holiday programme until a date, (f) a timed target (temperature and duration). Fixed setpoints (c) stay installer work |
| Rights | New capabilities `units.read` and `units.control` |
| Log | Mode changes and commands go into Massimo's log |
| L1-A | Two layers of names: the source's labels per language, under the owner's labels |
| L2-A | One `unit_labels` table, its FK on the unit, the item checked when written |
| L3-A | A label of an item that leaves the description stays until the unit goes |
| L4-A | This plan follows AP Apartments' Blocks 5 and 6, and reuses its resolver, `labels.languages` and `NameField` |
| L5-A | Labels are for display only: commands carry raw values; the summary's headings are Massimo's i18n; no source vocabulary in Massimo's i18n |
| Review | A second agent reviews each plan once final, before its first block |

### Decisions made in this plan

- **H1:** a unit belongs to the integration that sent it.
  Its key is `<integration uuid>:<source key>`, so two integrations cannot overwrite each other's units.
  Revoking or deleting the integration marks its units unavailable. They are not deleted.
- **H2:** unit routes are registered with AP Apartments' scope mode `unscoped`.
  A scoped principal, such as a guest, gets `404`, as for an unknown target.
  A guest does not switch the heating.
- **H3:** a command that the source has not confirmed within 60 s is `failed` with `timeout`.
  A confirmation that comes later is logged and changes nothing.
- **H4:** the header summary shows the first unit with `kind: heat_source` alone.
  More units appear on the card.
- **H5:** `features.units = "1.0"` in `/healthz`, so the integration knows it may export.
- **H6:** the source's labels arrive in a `labels` map per item, `{"de": "…", "en": "…"}`, and the description names its own language, `lang`.
  Languages outside the six UI languages are dropped when the description is stored.

## Analysis

### What exists (2026-12-03, `main` at `49ffd14b`)

- **Integrations** register with an approval and act for their users (`X-MassimoHA-On-Behalf-Of`, `internal/server/onbehalf.go`).
  Their calls are bounded by `integrationCeiling` (`internal/server/auth.go:88`) and the integration's `max_caps`.
- **The event stream** is per Cube (`resume.go`), with ids, resume and `resync`.
  The event kinds include `state`, `command`, `config`, `structure` and `notification`.
- **Commands** have ids and `GET /api/v1/commands/{id}`, and `Idempotency-Key` is kept with the command (`features.go`).
- **Features** are listed by `featuresOf` (`internal/server/features.go:17`).
- **Migrations** reach `0106_devices.sql` (AP Apartments, Block 1).
  This plan takes the next free numbers when its blocks run.
- **The page's regions** live under `internal/server/ui/src/`. There is none for units yet.
- **AP Apartments** defines, in blocks still to run:
  - the label tables and the name resolver (Block 5);
  - `labels.languages` and the shared `NameField` (Block 6);
  - route scope modes (Block 10).

### What breno has (read-only, 2026-12-02)

- HeatNexus 1.16.0 has 321 entities, 166 of them enabled, across the circuit (`BRENO`), the buffer (`BPLM`), the boiler (`BioWIN`) and the gateway.
- What the generic model must carry, by entity kind:
  - the mode is a `select` with 7 options;
  - the activity is a `sensor` with 21 options, which are German text, not keys;
  - the system state and the connection are `sensor`s whose options are keys;
  - the fault is a `binary_sensor` plus a text `sensor`;
  - the one-off hot-water charge is a `switch` plus a `number`;
  - the holiday programme is a `date`;
  - the timed target is the `heatnexus.set_vorgabe` service (temperature, duration in minutes, at most 400);
  - refresh is a `button`.
- No entity acknowledges a fault without a list entry, so the card shows faults read-only.
- The HA entry exporting the unit is "Massimo (martin)", at `https://massimo.breno.caleon.ch`.

### Design

**The description** (`PUT /api/v1/units/{source key}`, sent whole by the integration):

```json
{"kind": "heat_source", "lang": "de", "labels": {"de": "Pelletsheizung"},
 "groups": [{"key": "circuit", "labels": {"de": "Heizkreis"}}],
 "fields": [
   {"key": "mode", "role": "mode", "group": "circuit", "type": "enum", "writable": true,
    "labels": {"de": "Betriebswahl"},
    "options": [{"value": "Standby", "labels": {"de": "Standby"}}, {"value": "Heizbetrieb", "labels": {"de": "Heizbetrieb"}}]},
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

- **Roles:** `mode`, `activity`, `state`, `fault`, `fault_text`, `connection`, `outside_temp`, `room_temp`, `room_target`, `dhw_temp`.
  Each appears at most once.
- **Field types:** `enum`, `number`, `bool`, `text`, `date`.
- **Actions** take typed parameters from the same set.
- **Size bounds** (refused with `400` beyond them): 200 fields, 50 options per field, 20 actions, 64 KiB for a description,
  128 bytes per key, 256 per label.
- **State** (`PATCH …/state`): `{"values": {"mode": "Standby", …}, "available": true}`, changed values only.
  A value outside its field's type or options is refused.
- **The resolver** (AP Apartments Block 5), extended by a source layer:
  1. the owner's label in the caller's language;
  2. the owner's `''`;
  3. the source label in the caller's language;
  4. the source label in `lang`;
  5. the raw key or value.
- **A command**, from `POST /api/v1/units/{id}/set` or `…/actions/{key}`:
  1. it becomes a command row (`queued`), and a `unit_command` event goes only to the stream of the source integration's own key;
  2. it is `sent` once the event is written there;
  3. the source answers with `POST /api/v1/units/{id}/commands/{cmd}`, `{"ok": true}` or `{"ok": false, "error": "…"}`;
  4. the result is `done` or `failed`; H3 covers the timeout.
- **The integration's stream:** `unit_command` events reach the integration on the stream it already holds for a Cube.
  Units are not a Cube's, so this needs a stream of its own: `GET /api/v1/units/events`, ids and resume as the Cube streams have.
  Every holder of `units.read` follows the units there.
- **Demand** (`GET /api/v1/demand`): for each room that calls (a valve open, or actual below target):
  its Cube, `room_uid`, actual and target; then the count and the highest and lowest target among them.
  Rooms the caller may not see are left out (AP Apartments' scope).

## Implementation Plan

Every block follows the project contract:

- SPDX headers, comments, `fmt.Errorf` wrapping, `slog` levels;
- every text in all six `ui/i18n/<lang>.json`;
- its documents in the same commit: `docs/api-v1.md` and the OpenAPI file, `docs/store.md` for a migration (section 5)
  and a capability (section 6), `docs/ui.md` for a part or a card, `docs/user-manual.md` for what a user sees;
- a `CHANGELOG.d/` bullet, `Added` for every block.

Each migration takes the next free number with its `.down.sql`, places its tables in `scopeTables`,
names every foreign key's `ON DELETE`, and regenerates `store.sql`.
No block sends anything to a real Cube.
None writes to breno.

**Before Block 1:** AP Apartments' Blocks 5, 6 and 10 are merged.
This plan is reviewed by a second agent (a fresh session that reads only this plan and the code).
Its findings come back as a NOTE, and a revision folds them in where needed.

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

`make lan-test`, `make target-test` and `make app-emulator-test` apply to no block.

### Block 1: Units in the store

1. `internal/units`: the model of the description (Design), its validation and its size bounds, with no HTTP in it.
2. A migration adds:
   - `units`: id, uuid, `integration_id` (FK to `integrations`, `ON DELETE RESTRICT`), `source_key`,
     unique `(integration_id, source_key)`, `kind`, `description` (JSON, as validated, the source labels in it),
     `state` (JSON), `available`, `updated_at`, and the replication columns;
   - `unit_commands`: id, uuid, `unit_id` (`ON DELETE CASCADE`), `item`, `value` (JSON), `status`, `error`,
     `idempotency_key`, `user_id`, `created_at`, `finished_at`.
   - Both go into a new restore scope, `units`, after `users`.
3. Store functions: put a description, patch a state, list and read units, mark an integration's units unavailable.

**Verification:**
- validation tests: each type, each bound, a duplicate role, unknown languages dropped (H6);
- store tests: the upsert by `(integration, source_key)`, a state patch refused against the description,
  and the restore of `units` alone.

### Block 2: Units in the API

1. Routes, the writes needing a registered integration's own key, without the on-behalf header:
   - `PUT /api/v1/units/{source key}`;
   - `PATCH /api/v1/units/{source key}/state`.
2. Routes needing `units.read` (`units.read` arrives in Block 4; until then, `read`):
   - `GET /api/v1/units`;
   - `GET /api/v1/units/{id}`, where `{id}` is the uuid.
3. The stream `GET /api/v1/units/events`, with a ticket as the Cube streams have, ids, resume and `resync`.
   Events: `unit` (the description changed), `unit_state` (values), `unit_gone` (unavailable).
4. The resolver's source layer (Design). Answers and events carry resolved `label`s alongside the raw values,
   per subscriber's language, as AP Apartments' stream test does.
5. `features.units = "1.0"` (H5).
6. Revoking or deleting an integration marks its units unavailable (H1).
7. Every route takes the scope mode `unscoped` (H2).

**Verification:**
- route tests against a fake source: put, patch, refusals, another integration refused on a foreign key;
- a stream test: a patch reaches a subscriber with its language's labels;
- `TestOpenAPICoversRoutes`;
- the Apartments route table test with the new routes.

### Block 3: Commands

1. Routes:
   - `POST /api/v1/units/{id}/set` `{"key": "...", "value": ...}` for a writable field;
   - `POST /api/v1/units/{id}/actions/{key}` `{"params": {...}}`.
   Each answers `202` with the command, refuses a value outside the field or its parameters (`400`),
   and refuses an unavailable unit (`409 unit_unavailable`).
2. The `unit_command` event, on the units stream, reaches only the stream of the source integration's own key.
3. `POST /api/v1/units/{id}/commands/{cmd}`, from that key alone, closes the command.
4. The timeout of H3. `Idempotency-Key` as on the Cube's commands. `GET /api/v1/commands/{id}` covers unit commands too.
5. The log: one row per command, at its end: unit, item, value, user, result.
   Plus one row per change of the `mode` role's value, whoever made it.

**Verification:**
- the round trip against a fake source: done, failed, timeout, a late confirmation;
- a repeat with the same `Idempotency-Key`;
- a stream test: no other subscriber sees `unit_command`;
- the log rows.

### Block 4: Capabilities

1. `units.read` and `units.control`:
   - seeded for `owner` and `operator`;
   - `units.read` alone for `viewer`;
   - both in `integrationCeiling`.
   - The writes of Block 2 stay bound to the integration's own key, not to a capability.
2. The routes of Blocks 2 and 3 take them in place of `read`.
3. The capability table of `docs/api-v1.md`, `docs/fragments/_capability-rules.md` and the page's capability texts.

**Verification:**
- `TestCapabilityTableCoversRoutes`;
- `TestPageCapabilitiesAreTheServers`;
- a route test per role;
- a call through an integration bounded by its chain.

### Block 5: The page

1. A region `internal/server/ui/src/units/` with one part per unit, drawn into a "Heating" card in the skeleton,
   hidden while no unit exists or the caller lacks `units.read`.
2. The card draws from the units' signals, follows the units stream, and builds each field from its type,
   with `shared/` elements:
   - an `enum` writable as a menu, read-only as text;
   - a `number` writable as a number field with its unit;
   - a `bool` writable as a switch;
   - a `date` writable as a date field;
   - an action as a button, asking first where `confirm` is set, with its parameters in a small form.
3. Groups as sections. While a command runs, its control shows "pending", then the result as a toast on failure.
   Unavailable units are shown greyed, with the time of their last state.
4. The header shows the first `heat_source` (H4): mode · activity, and a warning mark while `fault` is true.
   A click opens the card.
5. API text only as text. The roles' headings are i18n keys in all six languages (L5).

**Verification:**
- `make ui-check`;
- `make ui-test`:
  - at 390 and 1100 px, light and dark, against a fake source the test kit sets up;
  - a writable enum, a confirmed action, the pending state, an unavailable unit;
  - keyboard use;
- `TestSharedPartsKnowNoRegion`;
- `TestUINoHTMLInjection`.

### Block 6: The owner's labels

1. A migration adds `unit_labels`, unique `(unit_id, item, language)`, with:
   - `unit_id` (`ON DELETE CASCADE`);
   - `item`: `''`, `group:<key>`, `field:<key>`, `option:<field>:<value>` or `action:<key>`;
   - `language` (one of the six, or `''`);
   - `label`;
   - the replication columns.
   It goes in the `units` scope.
2. `PUT`/`DELETE /api/v1/units/{id}/labels/{lang}` with `{"item": "...", "label": "..."}`, needing `units.control`.
   An item not in the current description is refused (`400 unknown_item`) when written.
   One that leaves the description later keeps its labels (L3).
3. The resolver's owner layer, in front of the source layer.
4. On the card's settings, a "Labels" list: one row per group, field, option and action, each a `NameField`,
   with the source's text as its placeholder.

**Verification:**
- store tests: the cascade, an item that leaves and comes back;
- the resolver's five steps;
- a stream test: a changed label sends `unit`;
- `make ui-test` for the list.

### Block 7: The heat-demand summary

1. `GET /api/v1/demand` (Design), needing `read`, filtered by the caller's scope.
2. A line on the heating card: "n rooms call for heat, targets x–y °C".

**Verification:**
- tests with the fake Cube: valves open and closed, actual above and below target;
- a scoped caller sees only its rooms.

### Block 8: Documents

1. `docs/homeassistant.md`:
   - units: what the integration sends and how commands come back;
   - the owner's steps in HA for C1: HeatNexus's Automatik on the circuit, up to 10 `climate.massimo_*` rooms,
     `raum_art` set to `minimum` or `mittel`, the "recommend" mode at first.
2. `docs/design.md` section 4: units, and the open lease for a rule of Massimo's own (C2).
3. `docs/roadmap.md`: AP UnitExport in `metaworx/massimo-homeassistant`; the routing of the room sensor through Loxone,
   as a hardware note (a resistance emulator for a passive sensor, failing cold, only if C1 does not suffice).
4. `GUIDELINES/wip/HANDOVER.md`, at the end of the session, by the coordinating session.

**Verification:** `GUIDELINES/shared/tools/check-citations.sh`; links checked.

### After this plan: AP UnitExport (massimo-homeassistant)

A plan of its own, written once Block 3 is merged, and reviewed as this one is.

- An options step "Show in Massimo": HA devices picked, entities suggested (no `entity_category`, plus the fault diagnostics),
  roles and groups suggested and confirmed.
- The export: the description with source labels from HA's translations, and state changes throttled to about one per second.
- Commands as HA services (`select.select_option`, `switch.turn_on`, `number.set_value`, `date.set_value`, `button.press`,
  `heatnexus.set_vorgabe`), each confirmed.
- `sensor.massimo_heat_demand`.
- A trial on breno with "Massimo (martin)", on the owner's word.

## Proposed commit message

Per block, for example Block 1:

```
feat(units): Keep units an integration provides

Massimo learns of heating units through registered integrations: a
unit's description, with fields, options, actions and the source's
labels, and its state, are kept in the store under the integration
that sent them.

Key changes:
- internal/units: the description's model, validation and bounds
- migration: units and unit_commands, in a restore scope of their own

AP HeatSource v1.0, Block 1

Assisted-by: zoo-code:claude-opus-5-5
```

## Change History

- **v1.0** (2026-12-03): First revision, from the owner's evaluation of 2026-12-02 and 2026-12-03:
  B, C1, tasks a+b+e+f, the two capabilities, logging, L1–L5 A, review before Block 1.
