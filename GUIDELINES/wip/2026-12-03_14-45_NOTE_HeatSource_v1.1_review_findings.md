# NOTE HeatSource v1.1: review findings

Second-agent review of [`AP HeatSource v1.1`](GUIDELINES/wip/2026-12-03_12-10_AP_HeatSource_external_heating_unit.md), before its Block 1, against the code, the plan's Change History and the [`Apartments NOTE`](GUIDELINES/wip/2026-12-03_14-30_NOTE_Apartments_v1.1_units_in_the_scoped_set.md). Nothing was changed: no code, no plan, no commits, no host contact.

## The two former blockers are resolved

1. **The `units` restore scope** is placed after `integrations`, as required. [`internal/store/restore.go`](internal/store/restore.go:73) orders `RestoreScopes` `settings, users, integrations, cubes, history, identity`; Block 1 step 3 inserts `units` between `integrations` and `cubes`, which is the order the restore's reference following needs (`units.integration_id` resolves when `integrations` is restored too). `units` must also get its [`scopeTables`](internal/store/restore.go:187) entry, which the plan's "places its tables in `scopeTables`" and `TestEveryTableInAScope` cover.
2. **Unit commands in `history`** is consistent. The existing `history` selection ([`scopeTables`](internal/store/restore.go:215)) already takes every command with `cube_id IS NULL`; a unit command (`cube_id` NULL, `unit_id` set) falls there with no new entry. [`commands.unit_id`](internal/store/migrations/0014_log.sql:41) with `ON DELETE SET NULL` fits the table's free-form `action`/`target` columns and its `state` CHECK, and the restore clears it through [`missing`](internal/store/restore.go:1026) and [`repair`](internal/store/restore.go:1351).

## Findings

### 1. should — `GET /api/v1/commands/{id}` does not read a unit command by its unit's visibility (Block 5, Design)

- **Evidence:** the Design says "`GET /api/v1/commands/{id}` reads it as any command, its visibility that of its unit" ([plan](GUIDELINES/wip/2026-12-03_12-10_AP_HeatSource_external_heating_unit.md:199)), but [`getCommand`](internal/server/commands.go:525) admits a command only to a caller with `audit`, or to its own `user_id`. There is no `unitVisible` in that path, and Block 5 step 4 names the route without describing any change to it. A holder of `units.read` who is not the command's author and lacks `audit` gets `404`.
- **Proposed change:** in v1.2, either route a unit command's visibility through `unitVisible` in `getCommand` (with the scoped case per AP Apartments Block 10/11's `GET /commands/{id}` row), or amend the Design to say unit commands follow the existing audit/ownership rule and drop the "visibility that of its unit" claim.

### 2. should — "the source's own key" is under-specified on the provider routes and the command chain check (Blocks 3, 5)

- **Evidence:** [`IntegrationOfUser`](internal/store/integrations.go:208) matches any user whose `users.integration_id` is set, and [`integrationPrincipal`](internal/server/onbehalf.go:182) gives a made integration user's key (no header) the same shape as the integration's own key: `p.integration != nil`, `p.actsFor == nil`. "The integration's own key" therefore has to be checked as `p.user.ID == unit.integration.UserID` (the `integrations.user_id` holder) with the `X-MassimoHA-On-Behalf-Of` header refused, not merely `p.integration != nil`.
- **Proposed change:** state the exact principal predicate for `PUT/PATCH /units/...` and `POST /units/{id}/commands/{cmd}`: the caller is the unit's integration's own user (`integrations.user_id`), no on-behalf header, and no key of a made integration user.

### 3. should — the seed migration's per-role grants are not specified (Block 2)

- **Evidence:** H8 grants differ by role (manager and operator both; viewer and guest `units.read` alone; integration both via the ceiling and `max_caps`), but Block 2 step 1 says only "as `0105_notifications_capability` did", and [`0105`](internal/store/migrations/0105_notifications_capability.sql:33) copies one capability wherever `preferences` holds — a pattern that cannot express H8 (guest and viewer hold neither `preferences` nor `units.control`).
- **Proposed change:** write out the migration's rows: `units.read`+`units.control` for manager, operator and the role integration; `units.read` for viewer and guest; and the `integrations.max_caps` extension for the ceiling, with the `capabilities_disabled` handling (none to copy here).

### 4. should — the canonical `capabilities` list is missing from Block 2's fixtures (Block 2)

- **Evidence:** [`internal/server/auth.go`](internal/server/auth.go:73) `capabilities` is the list [`validCapability`](internal/server/auth.go:107) and `TestCapabilityTableCoversRoutes` (`openapi_test.go`) hold the new names to; without `units.read`/`units.control` there, the routes of Block 3 fail. Block 2 step 3 lists `roleSets`, the seed expectations, `TestIntegrationRoleIsTheCeiling`, `INTEGRATION_CEILING` and the page's texts, but not `capabilities`; [`allCaps`](internal/store/roles_test.go:14) in the store tests is likewise stale. [`adminCapabilities`](internal/server/oidc.go:89) needs no change (the new capabilities are not admin).
- **Proposed change:** add `internal/server/auth.go`'s `capabilities` and `internal/store/roles_test.go`'s `allCaps` to Block 2 step 3.

### 5. should — Block 4's dependency on AP Apartments Block 7 is not gated (Order)

- **Evidence:** the units stream's ticket target `units` rests on AP Apartments Block 7 turning ticket targets into `cube:<key>`/`apt:<uuid>` ([plan](GUIDELINES/wip/2026-12-03_12-10_AP_HeatSource_external_heating_unit.md:205)); the plan gates only Blocks 5, 6 and 10 before Block 1 and Block 12 before Block 9 ([plan](GUIDELINES/wip/2026-12-03_12-10_AP_HeatSource_external_heating_unit.md:242)). The current ticket is bound to a single Cube string ([`ticket`](internal/server/auth.go:751)), so Block 4 cannot run until Block 7 lands.
- **Proposed change:** add "Before Block 4: AP Apartments Block 7 (ticket targets) is merged."

### 6. note — the apartment stream's unit events are filtered by H7 but their join is unstated (Block 9)

- **Evidence:** Block 9 step 4 says the apartment stream "carries their events"; the per-subscriber filter is covered by H7's "no other check", but the apartment stream is otherwise a Cube-runtime stream, and the plan does not say how the server-wide units ring feeds it.
- **Proposed change:** state in Block 9 that unit events enter the merged apartment stream filtered per subscriber by `unitVisible`, and how the units ring is joined to the Cube runtimes' merge.

### 7. note — "same `instance_id`" comparison must use the integration's InstanceID (unitVisible)

- **Evidence:** `principal.instance` is set only for on-behalf calls ([`onbehalf.go`](internal/server/onbehalf.go:205)); for the integration's own key it is empty ([`onbehalf.go`](internal/server/onbehalf.go:183)). The "another integration with the same installation id" rule therefore has to compare `principal.integration.InstanceID` against the unit's source `instance_id`, which is present for both the key-only and on-behalf cases.
- **Proposed change:** say `unitVisible` compares the caller's `integration.InstanceID` to the unit's source `instance_id`, not `principal.instance`.

### 8. note — the header summary's source of "first visible heat_source" (Block 6)

- **Evidence:** H4's header is drawn from the `units` field of `state` (Block 6 step 2), which the unitVisible-filtered `GET /units` and units stream fill; there is no separate server summary route, so the header inherits the filter. The plan does not say this.
- **Proposed change:** one sentence in Block 6 step 5 that the header takes the first unit of the unitVisible-filtered `state.units`, so no separate check exists.

### 9. note — restoring `integrations` alone leaves live units referencing a removed integration (Block 1)

- **Evidence:** `integrations` keeps removed rows ([`0021_integrations.sql`](internal/store/migrations/0021_integrations.sql:49) `deleted_at`), so a restore of `integrations` alone keeps the integration row marked removed through [`keepRemoved`](internal/store/restore.go:1392), without H1's "mark its units unavailable" running; the unit then names a removed integration.
- **Proposed change:** either accept and document this (the unit's source integration is gone, so rule 2 still hides it), or have the restore repair path mark such units unavailable.

## Form

The TL;DR is within budget and its `### Blocks` match the Implementation Plan 1–10; every block has a `Verification`; the proposed commit message and Change History are present (AGENTS.md §5.1–5.2). The [`Apartments NOTE`](GUIDELINES/wip/2026-12-03_14-30_NOTE_Apartments_v1.1_units_in_the_scoped_set.md) is well-formed per §5.4 (name, title, one decision, fold-in note), and its guest default (`units.read`, not `units.control`) agrees with H8.

## Verdict

Ready for Block 1: the two former blockers are resolved in the code, and the remaining findings are `should`/`note` items for v1.2, none blocking Block 1.
