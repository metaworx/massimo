# AP StoreRaise v1.3: The store's first min_reader raise

## TL;DR

One migration raises the store's `min_reader` from 1 to 24 (built as 0024;
planned as 0023).
It drops what was kept only for older binaries, tidies the schema,
and gives an integration's users names and columns that need no fixed key.
A raising migration has a down part, which the store also keeps,
so that a store can go back to a binary that is too old for it.
Blocks 1 to 4 were built, each on a pull request; Block 5 had its decision
(D20-B) and no report of its build is recorded.

- **Downgrade:**
  older binary refuses the raised store → `massimo store downgrade -to <N>`,
  run by the rollback, or by hand with the newer binary (D1-D);
  every migration from the first raise on has a down part (D12-A);
  root never opens the store (D13-A).
- **Gone:**
  the `events` view, `fillSources`, `cube_options` (→ `cubes.proxy_virtual`),
  `integrations.key`, `user_id`, `system_user_id`, `tokens.deleted_at`,
  `commands.deleted_at`, two unused indexes.
- **Backups:**
  the bodies → `backup_data (id, data)`.
- **Users:**
  an integration's are `<uuid>:`, `<uuid>:system` and `<uuid>:<subject>`,
  with `users.integration_id`.
- **Who did it:**
  `effective_user_id` and `real_user_id` in `user_identities`,
  `log` and `audit`; the log's backfilled; in the API objects (D19-A).
- **Removed rows:**
  one rule, a UNIQUE that ignores them; no more `-del-…` names;
  a removed Cube found again → "Add as new" or "Restore <date>" (D11-A);
  "Remove" tombstones the row (D20-B).
- **One serial, several rows:**
  nothing lost on the way down,
  the serial of the others becomes `<serial>~<id>` (D15-C).
- **Replicated:**
  `user_identities` gets the owned columns, `roles` a uuid.
- **Shown:**
  "Home › Anna, as anna".

### Blocks

1. Down parts and `massimo store downgrade`: built, #321
2. Queries that use their indexes, writers that fill `updated_by`: built, #323
3. Migration 0024 (planned 0023) and the store: built, #335
4. An integration's users under its name: API, UI, command line: built, #339
5. A removed Cube found again: add as new, or restore: decided (D20-B),
   build not recorded

The pull requests were reported "not merged" when each NOTE was written;
what merged since is not in them.

## Discussion

The owner, 2026-11-15,
in an evaluation of the tables an integration and its users fill (AP
IntegrationUsers' follow-ups), then `PLAN+ StoreRaise`, two EVALs of v1.0,
`PLAN+ v1.1 as recommended`,
an EVAL of v1.1's Cube exception and `PLAN+ v1.2 D11-A`.
The analysis it rests on,
with a sub-agent's reading of the whole schema against the code:
[ANALYSIS
StoreRaise](2026-11-15_21-50_ANALYSIS_StoreRaise_store_schema_min_reader_raise.md)
(its D189 to D198 were working labels; v1.0's Discussion maps them).

**Settled before v1.0:**
a plan of its own, which AP IntegrationUsers v1.1 builds on;
`users.integration_id`; `log.real_user_id` always filled and backfilled;
an integration's editable name is its own user's `display_name`,
`integrations.name` the reported one, `integrations.key` gone;
a reported name is copied on only while the `display_name` still equals the one
reported before; `:` in an integration user's name; the `events` view goes;
`cube_options` merges into `cubes`; the backup bodies in a table of their own.

**Decisions:**

- **D1-D:**
  a raising migration has a down part of plain SQL,
  which the binary embeds and writes into the store (`schema_version.down_sql`).
  `massimo store downgrade -to <N>` runs them.
  The update's rollback runs the newer binary's downgrade (the kept `.failed`
  one), else the store's own down parts.
  `massimo.db.before-<N>` stays as the last resort.
  - Only `down_sql`: the binary keeps its up migrations, and no older
    binary runs a newer one.
  - No guard on the SQL: whoever can write the file can already change it
    with any SQLite client.
  - No release first: an update need not pass through every release,
    so a v0.14 binary cannot be counted on to know the mechanism.
    The newer binary downgrades for it.
- **D2-A:**
  `effective_user_id` (whose rights) and `real_user_id` (who did it),
  also for an admin acting as another user;
  "connecting" would be the key's holder, which the token already names.
  The JSON gets `effective_user` and `real_user`; the old keys stay,
  sent and accepted, no longer documented.
- **D3-A:**
  `<integrations.uuid>:<subject>`: a uuid, as decision 7 asks.
- **D4-A:**
  one raising migration.
- **D5-B:**
  `backup_data (id, data)`, `id` the backup's.
- **D6-B:**
  replication settled in 0023: `user_identities` gets `updated_at`, `version`,
  `origin`, `deleted_at`, and its hard deletes become tombstones;
  `roles` gets a uuid.
- **D7 (the owner's):**
  `tokens.deleted_at` dropped, `revoked_at` renamed `deleted_at`,
  so that every table's tombstone is `deleted_at`.
- **D8-C:**
  `integrations.user_id` and `system_user_id` dropped:
  a user's integration is `users.integration_id`,
  and the key's holder and the system user are `<uuid>:` and `<uuid>:system` in
  it.
- **D9-A:**
  also `commands.deleted_at` and `commands_cube_time` dropped (both unused),
  `audit_user` replaced by an index the filter uses,
  `auth_providers.auto_domains` a JSON array,
  `integrations.request_expires` → `request_expires_at`,
  a CHECK on `user_identities.last_level`.
- **D10-A:**
  one rule for a removed row's unique name:
  a partial UNIQUE `WHERE deleted_at IS NULL`, for `users`, `roles`,
  `auth_providers`, `integrations` and `rooms`;
  the users' `-del-…` suffixes stripped.
- **D11-A:**
  `cubes` too: a partial UNIQUE on `serial`.
  A removed Cube found again offers "Add as new" (a new row) or "Restore
  <date>", one per removed row of that serial; restoring revives that row,
  so its log, backups, rooms, commands and audit stay with it.
  A corrupt row is left behind by adding the Cube as new.
  (Not a copy of the old row: the history would stay on the old one.)

- **D12-A** (2026-11-16, on the gate after Blocks 1 and 2):
  every migration from the first raise on has a down part,
  the additive ones included, as `TestRaisingMigrationsHaveDownParts` holds.
- **D13-A:**
  root never opens the store:
  the rollback runs the downgrade in the set-aside binary as the owner of
  `massimo.db`, and the store's own down parts only in the binary put back,
  after a failed health check.
- **D14-A** (the owner's question,
  "should the test also compare each step with the dumped releases?"): yes,
  in Block 3, where 0024 brings the first down part that changes the schema.
  For each dump in `internal/store/testdata/releases/`:
  the dump migrated up to the newest version and downgraded for the dump's own
  release must equal the dump migrated only as far as that downgrade stops,
  `sqlite_master` and the rows alike,
  but for what the note on 0024's losses names.
  Until 0024 no dump lies above a raise, so the test would compare nothing yet.
- **D15-C** (2026-11-16, `EXEC D15-C D16-A D17-A`, on the gate after Block 3):
  one serial with several Cube rows loses nothing on the way down.
  The live row, or else the newest removed one, keeps the serial;
  each other row keeps all its rows and its own `cubes.serial` becomes
  `<serial>~<id>`,
  which schema 23 never reads (it reads `deleted_at IS NULL` only). 0024's up
  part strips the suffix.
  Only `cubes.serial` changes:
  `log.serial` and the serials in JSON are history and stay as written,
  the lines tied to their row by `cube_id`.
  L7 keeps only the option's time.
  Applied on #335.
- **D16-A:**
  until Block 4 the API's integration `key` fields carry the integration's uuid;
  no release is cut between #335 and Block 4.
- **D17-A:**
  the downgraded file is compared with schema 23 to the byte,
  `sqlite_master` and every row, `sqlite_sequence` included;
  that stands in for the v23 binary's tests on it.
- **D18-A** (2026-11-16, `EXEC D18-A D19-A`, on the gate after Block 4):
  a user's `integration` in the API is an object: `uuid`, and `id`, `name`,
  `linked_to` for one of its users, as AP IntegrationUsers' mark has it.
  As #339 does it.
- **D19-A:**
  a log or audit row's `effective_user` and `real_user` in the API are objects
  (`name`, `display_name`, `integration`, `display`).
  The tables keep `effective_user_id` and `real_user_id`, ids into `users`;
  only the JSON carries the objects.
  As #339 does it.
- **D20-B** (2026-11-17, `EXEC D20-B`,
  after Block 5's sub-agent stopped before any code because nothing tombstoned a
  Cube, so D11-A's restore had nothing to restore):
  "Remove" tombstones the Cube's row (`configured = 0`, `deleted_at` set).
  Discovery makes no found-only row for a serial with removed rows:
  its found entry lives in memory only, as the page's found list always does,
  and comes back with the first discovery run after a restart.
  "Add as new" makes a row; "Restore <date>" revives the removed row it names,
  with nothing to clear.
  The remove confirmation's text no longer says that adding brings the history
  back, but that it can be restored.
  Weighed against **D20-A** (a found-only row as for every other Cube,
  cleared by the restore with the audit and commands moved):
  the user sees the same, since the found list never came from the store.

**Not in this plan:**
the other `*_at` names, `enabled` beside `disabled`, `log.device`;
the backups' other columns.

## Analysis

### The downgrade

- **Why:**
  after a failed health check,
  `massimo update` puts the previous binary back (`cmd/massimo/update.go:257`,
  `internal/update/install.go:116`), as `-rollback` does.
  Once the newer binary migrated the store,
  that binary refuses it (`internal/store/migrate.go:150`). apt,
  brew and the Windows installer never downgrade.
- **The down parts:**
  `NNNN_<name>.down.sql` beside a migration whose `min_reader` rises;
  a test requires one for each.
  A migration that keeps `min_reader` needs none: an older binary reads it.
- **In the store:**
  `schema_version.down_sql`, added by migration 0022 (additive).
  A binary writes the down part of each version it knows where the row has none,
  at every start.
- **`massimo store downgrade -to <N>`:**
  with the service stopped,
  runs the down parts from the newest version to the one after `N`,
  in one transaction, foreign keys off and checked before the commit,
  the `schema_version` rows above `N` deleted.
  The SQL comes from the binary, else from the store.
  A copy `massimo.db.before-downgrade-<version>` first, as `copyBefore` does.
- **The rollback:**
  where the store is too new for the binary being put back,
  it runs `<.failed binary> store downgrade -to <its schema>`;
  where that binary is gone or fails, the store's down parts;
  the result in the update status.
- **A binary up to v0.16** has no such rollback:
  its update then leaves the service down,
  and `packaging/README.md` says to run the `.failed` binary's
  `store downgrade`.
- **Lossy** only in what the newer schema added: for 0023,
  the new columns' values, the soft-deleted identities,
  the stripped name suffixes.

### The down part of 0023

Back to the schema of `store.sql` at version 21 (from git), the tests
comparing `sqlite_master`:

- `integrations.key` from the name as `integrationKey` makes it, with `-2`,
  `-3` where taken;
  `user_id` and `system_user_id` from `users.integration_id` and the names;
  the users' names back to `<key>`, `<key>.system` and `<key>.<8 hex>`;
- `backups.body` from `backup_data`; `cube_options` from `cubes`; the view
  and its triggers made again;
- the renames reversed; `real_user_id` and the replication columns dropped;
  soft-deleted identities removed;
- the removed users renamed `-del-<time>` again; `users.name` UNIQUE;
- `cubes.serial`
  UNIQUE again: of several rows of one serial, the live one is kept,
  else the newest removed;
  the others' rows go with what references them (lossy).

### The migration's parts

- **Kept only for older binaries:**
  the `events` view and its three INSTEAD OF triggers (0014;
  only tests use them); `fillSources` (`events.go:300`, 543–565),
  whose UPDATE runs once;
  `cube_options` (0018) → `cubes.proxy_virtual INTEGER NOT NULL DEFAULT 0`.
- **`backup_data (id INTEGER PRIMARY KEY REFERENCES backups (id) ON DELETE CASCADE, data BLOB NOT NULL)`**, filled where a backup is not a tombstone, then `ALTER TABLE backups DROP COLUMN body` (SQLite 3.35+, which modernc.org/sqlite 1.62 is past), keeping the AUTOINCREMENT sequence.
  A deleted backup's data row goes.
- **The log and the audit:**
  `user_id` → `effective_user_id`; `real_user_id` added and backfilled from it,
  an audit row whose detail has `via` and `for.id` taking that identity's own
  user; a partial index on each.
  Done before `integrations.key` goes, since `via` names it.
  `log` is altered, never rebuilt: the UPDATE touches only the rows with a user,
  which `log_user` finds.
- **An integration's users:**
  `users.integration_id` from `integrations.user_id`,
  `system_user_id` and `user_identities.own_user_id`; the names `<uuid>:`,
  `<uuid>:system`, `<uuid>:<subject>`; the own user's `display_name` as it is.
- **`integrations`** made again, without `key`, `user_id`,
  `system_user_id`, with `request_expires_at`.
- **`user_identities`** made again: `effective_user_id`, `real_user_id`,
  `updated_at`, `version`, `origin`, `deleted_at`, the `last_level` CHECK;
  its partial uniques ignore removed rows.
- **`users`** made again: `UNIQUE` → `CREATE UNIQUE INDEX users_name ON
  users (name) WHERE deleted_at IS NULL`; the suffixes
  `-del-YYYYMMDD-HHNN` and `-del-YYYYMMDD-HHNN-<id>` stripped.
- **`roles`:**
  a uuid, written by an `afterMigration` step (SQL makes no UUIDv7),
  and the partial unique on `key`;
  `AddRole` adds a row instead of taking a removed one over (`roles.go:172`).
- **`cubes`** made again:
  `UNIQUE (serial)` → a partial unique index `WHERE deleted_at IS NULL` (D11-A).
  `rowOf` (`cubes.go:137`) no longer takes a removed row over:
  adding a serial makes a new row,
  unless the call names a removed row to restore.
  Discovery's found Cubes list the removed rows of their serial.
- **`tokens`:**
  `deleted_at` dropped, `revoked_at` → `deleted_at`; the API keeps `revoked_at`.
- **The rest of D9.**
- The whole migration runs with `-- foreign_keys: off` (0014, 0021);
  a table is made again as `_new`, copied, dropped and renamed, never
  renamed aside first (SQLite 3.26+ rewrites the children's references).
- **Names inside old rows' JSON** (`log.data`, the audit's `via`) are history,
  kept as written.

### The name rule

- Regular names: `^[a-z0-9][a-z0-9._@-]{0,63}$` (`users.go:33`), unchanged.
- An integration's: `^<uuid>:([a-z0-9]{1,64}|system)?$`, set by the store.
  A Home Assistant user id outside it is refused at the first call with a 400.
- `/api/v1/users/{name}` takes `:` unescaped.

### The display

- **The chain:**
  "<own user's display_name> › <the user's display_name>", and ",
  as <name>" where the identity is linked, wherever a user is shown: the page,
  the command line, the server's own log lines.
  It comes from `users.integration_id`; nothing parses the name.
- **The API:**
  - a user carries `integration` (its uuid) and `display`;
  - an integration carries `name` (the own user's `display_name`, set by
    `PUT /api/v1/integrations/{uuid}`) and `reported_name`; `key` and
    `user` leave its view;
  - log and audit rows carry `effective_user` and `real_user`,
    with `user` kept as before; the filter by user matches either.
- **The Home Assistant integration** titles its entry `Massimo (<user.name>)`
  (massimo-homeassistant, `config_flow.py:48`), which would become a uuid:
  it takes `display_name`.
  That repository's session is told.

## Implementation Plan

**As built (numbers):**
0022 was taken on main (`0022_repair_capability.sql`),
so Block 1's additive migration is `0023_down_parts.sql` and the raise is
**0024** (`-- min_reader: 24`, `0024_raise.sql`, `0024_raise.down.sql`).
Where this plan reads 0023 for the raise, "version 21" for the schema before
it and "a binary for 22", the build has 0024, version 23 and a binary for 23.
The Analysis and the blocks below keep the planned numbers.

### Block 1: Down parts and `massimo store downgrade`

1. **Migration 0022** (`-- min_reader: 1`): `schema_version.down_sql TEXT`.
2. **The runner** (`migrate.go`): embeds `*.down.sql`, writes each into
   its `schema_version` row at every start where empty; a raising
   migration without a down part fails the tests.
3. **`massimo store downgrade -to <N>`** (`cmd/massimo`), with the store
   function behind it; refuses a running `serve` (the store's lock).
4. **The rollback** (`internal/update`, `cmd/massimo/update.go`):
   the store's version against the binary put back;
   the downgrade as in the Analysis.
5. **Tests:**
   - a test-only raising migration with its down part: up, down,
     the schema as before, the rows kept;
   - the down part taken from the store where the binary has none;
   - the rollback with a store too new (Linux, and the Windows test
     binary through interop).
6. **Docs:**
   `docs/store.md` ("Migrations"), `packaging/README.md` (rollback,
   no longer "none so far"; v0.16 and earlier), `README.md` for the command,
   `docs/update-windows.md`.
7. CHANGELOG fragment `Added`.

- **Verification:**
  the Go gate, `make race`, `make cross`, the lint commands,
  `GUIDELINES/shared/tools/check`.

#### How it went

Run by a sub-agent on the owner's `EXEC AP StoreRaise v1.2`, 2026-11-15/16:
#321, not merged when reported (NOTE StoreRaise v1.2,
"how blocks 1 and 2 went").

- **Numbers:**
  see "As built" above: the additive migration is 0023.
- **Where a downgrade stops:**
  before the first migration whose `min_reader` exceeds the target binary's
  version, not at "the one after N":
  the additive migrations in between need no down part,
  and that binary reads them.
- **Down parts from the first raise on:**
  a later additive migration is built on the raised schema,
  so every migration with `min_reader` above 1 needs a down part
  (`TestRaisingMigrationsHaveDownParts`), not only the raising one.
  Confirmed as D12-A.
- **Root never opens the store:**
  the update helper runs as root,
  and the store's `down_sql` is writable by the service's user.
  The rollback asks the binary it put back whether it opens the store
  (`store info`),
  and runs the downgrade in the set-aside binary as the owner of `massimo.db`.
  The store's own down parts run in the binary put back,
  after a failed health check only; `-rollback` names the command instead.
  Confirmed as D13-A.
- **The service is stopped first:**
  systemd `stop`, and new `install.StopService` (Windows)
  and `install.StopLaunchd` (macOS);
  `RestartLaunchd` also starts a job not loaded. macOS not tried on a Mac.
- **armv6:**
  CI's first run of #321 failed under QEMU,
  where a copy of the test binary cannot be started;
  those tests skip with `-short`.
- **Verified:**
  `go test ./...` 1102 tests; `-race` over RACEPKGS;
  Windows test binaries through interop (`internal/update`, `cmd/massimo` pass;
  `internal/store`'s `TestMigration12` leaves a store open and fails the
  temp-dir cleanup on Windows, untouched here); as root in Docker,
  nothing in the data directory ends up root's.

### Block 2: Queries that use their indexes, writers that fill `updated_by`

1. `commands.go:314`, `:338`: the states written literally,
   `state IN ('queued', 'sent')`, so that `commands_pending` serves them.
2. `audit.go:158`:
   the user filter resolves the name to an id and filters `a.user_id = ?`.
3. `UpdateCube`, `SetSetting` and the rooms' writers take who changed it
   and fill `updated_by`; `rooms.origin` and `tokens.origin` on every write.
4. **Tests:**
   `EXPLAIN QUERY PLAN` names the index for both; the columns filled.
5. CHANGELOG fragment `Fixed`.

- **Verification:**
  as Block 1.

#### How it went

Run by a sub-agent with Block 1, 2026-11-15/16: #323,
not merged when reported (NOTE StoreRaise v1.2, "how blocks 1 and 2 went").

- **`Pending`** needed a unary `+` on `parent_id IS NULL` as well as the literal
  states, or the planner kept `commands_parent`.
- **`SetSettingBy`, `DeleteSettingBy`** are new; `SetSetting` and
  `DeleteSetting` keep their signatures and mean the server's own write.
  `UpdateCube` gains `by`.
  `AddCube` has none (Block 5 reworks it), and `TouchToken` writes no `origin`,
  since it does not bump `version`.
- **Seen, not ours:**
  `TestWallReset` is flaky under `-race` on main too (10 of 20 runs there,
  1 of 20 on the branch).

### Block 3: Migration 0023 and the store

1. **`0023_raise.sql`** (`-- min_reader: 23`, `-- foreign_keys: off`),
   in this order: the view; `fillSources`' UPDATE; `cube_options`;
   `backup_data`; the log and the audit; the integration's users;
   `integrations`; `user_identities`; `users`;
   `roles` (and its `afterMigration` step); `cubes`; `tokens`; the rest of D9.
2. **`0023_raise.down.sql`:**
   as "The down part of 0023".
3. **The store's code:**
   - the new column names (`EffectiveUserID`, `RealUserID`,
     tokens' `DeletedAt`);
   - `cube_options.go` removed, `scanCube` reads `proxy_virtual`;
   - `AddBackup` writes both rows in one transaction,
     the data read from `backup_data`;
   - `freeIntegrationKey` and the 8-hex names removed;
     `IntegrationUser` names a new user `<uuid>:<subject>`;
     `IntegrationOfUser` by `users.integration_id`;
   - the copy rule for reported names;
   - the log's and the audit's writers fill `real_user_id`;
   - `DeleteUser` no longer renames; `AddRole` adds a row; the identities'
     deletes become tombstones, their reads skip them;
   - adding a Cube makes a new row, or revives the removed row it names;
     `RemovedCubes(serial)` lists them;
   - `fillSources` removed.
4. **`store.sql`** regenerated ("min_reader 23").
5. **Tests:**
   - the v0.16.0-alpha.1 store migrated: no table loses rows; names,
     `integration_id`, the backfill's counts, the suffixes stripped, the
     foreign-key check;
   - up then down: the schema equal to version 21's `store.sql` from git,
     and the v21 binary's store tests passing on it;
   - a binary for 22 refused, with the downgrade named;
   - the view's tests and `TestOlderReaderOnNine` removed;
   - a store with 500 000 log rows migrated and downgraded,
     the times in the NOTE.
6. **Docs:**
   `docs/store.md` (section 5, section 6 on removed names, "Migrations",
   the identifiers, the backups and `cube_options` notes).
7. CHANGELOG fragment `Changed`: earlier releases cannot open a migrated
   store without `massimo store downgrade`.

- **Verification:**
  as Block 1, `make race` with `-count=1`.

#### How it went

Run by a sub-agent on the owner's `EXEC block 3`, 2026-11-16: #335,
not merged when reported (NOTE StoreRaise v1.2, "how block 3 went").
Local testing covered only the touched packages; the whole suite, race, cross,
Windows and armv6 were left to CI, at the owner's word during the run.

- **Numbers:**
  the plan's 0023, "version 21" and "a binary for 22" are 0024
  (`-- min_reader: 24`), version 23 and a binary for 23.
- **The losses** are listed once, L1 to L8,
  in the header of `0024_raise.down.sql`;
  `losses0024` in `raise_test.go` and `docs/store.md` cite them by number.
- **D14-A's test** (`TestReleasedStoresDownAgain`) migrates each dump to the
  stop once, copies the file and then goes up to 24:
  migrating twice writes different times (0021's `strftime('now')`).
- **L7, one serial with several rows:**
  first built as: the extra row's log, backups and rooms deleted,
  its commands and audit rows kept with `cube_id` NULL,
  as those keys have no ON DELETE action.
  The owner replaced it with D15-C, applied on #335.
- **Until Block 4** the API's integration `key` fields (the integration's view,
  the users' integration marks and links, `/me`) carry the integration's uuid,
  and the page shows the uuid where it showed the key.
  Confirmed as D16-A.
- **A finding:**
  nothing tombstones a Cube today, since DELETE keeps the row as found.
  D11-A's restore is reachable only through `AddCube` with `UUID` set;
  Block 5 adds its API.
  This stopped Block 5's first run and led to D20-B.
- **The audit's backfill** reads `detail` in the SET and in a JOIN,
  never in a WHERE, to satisfy the content-column rule of `rule_test.go`.
- **Not run:**
  the v23 binary's store tests on a downgraded file.
  The byte-equal `sqlite_master` and row comparisons stand in for it.
  Confirmed as D17-A.
- **The server** also changed:
  the audit and the change events carry the real user of a call made through an
  integration, `via` names the integration's uuid,
  and `proxy_virtual` is read from and written to the Cube's row.
- **Measured:**
  500 000 log rows (149 MB, a tenth with a user),
  a 16-core desktop at a load of 3 to 7:
  the raise 1.96 s with its `massimo.db.before-24` copy,
  the down part 2.19 s with its copy; filling the store took 5.3 s.
  `MASSIMO_STORE_RAISE_ROWS=500000 go test -run TestRaiseTimes ./internal/store`.
  Not measured on a Raspberry Pi.
- **Verified:**
  `TestReleasedStoresDownAgain` over all 11 release dumps;
  locally `go test` of `internal/store`, `internal/update`,
  `cmd/massimo` and `internal/server`, `gofmt`, `go vet` on three platforms,
  `GUIDELINES/shared/tools/check`, all 12; CI on #335: every job passed, Race,
  armv6, Windows service, macOS LaunchDaemon and LAN included; no flake seen.

### Block 4: An integration's users under its name

1. **The API** as "The display": users, integrations (`PUT` sets the name),
   log and audit rows, the filter.
2. **The UI:**
   users, log and audit show the chain;
   the integration's panel edits its name and shows the reported one where they
   differ; the texts in the six languages.
3. **The command line:**
   `massimo user list` and the log's printout show the chain.
4. **The server's own log lines** name an integration's user by the chain.
5. **Tests:**
   Go for the API, the old JSON keys included;
   `test_integrations.py` and the users' and log's UI tests at 1100 and 390 px.
6. **Docs:**
   `docs/api-v1.md`, the OpenAPI file (`TestOpenAPICoversRoutes`), `docs/ui.md`,
   `README.md`.
7. CHANGELOG fragment `Changed`.
8. **The Home Assistant integration's session** is told: the entry's
   title from `display_name`.

- **Verification:**
  as Block 1, plus the touched UI test files (`make ui-test` with `-k`).

#### How it went

Run by a sub-agent on the owner's `EXEC block 4`, 2026-11-16: #339,
not merged when reported (NOTE StoreRaise v1.2, "how block 4 went").
Tested locally in the touched packages and UI test files only;
the rest was CI's.

- **A user's `integration`** stays an object (`uuid`, and `id`, `name`,
  `linked_to` for one of its users), not the bare uuid of "The display": AP
  IntegrationUsers' mark already uses the key and the page reads it.
  Confirmed as D18-A.
- **`effective_user` and `real_user`** are objects (`name`, `display_name`,
  `integration`, `display`), not login names; `real_user.display` carries ",
  as <effective user>".
  Confirmed as D19-A.
- **No log printout:**
  the command line has no log command;
  the server's event lines carry the chain instead.
- **More log lines** than the plan's: the users routes' own lines (a user
  changed or removed, a key made, a token revoked) name an integration's
  user by the chain too.
- **No login name** in the users list for an integration's user:
  `<uuid>:<id>` overflowed at 390 px and is never typed.
- **Two Block 3 tests** adjusted:
  the downgrade's L4 test sets the reported name directly,
  since `PUT` no longer sets it; the audit's index test expects both indexes.
- **The copy rule** was already Block 3's; a store test now covers a `PUT`
  followed by a new reported name.
- **`display_name`** keeps its key and meaning, `/me` included,
  at the Home Assistant integration's word: it reads it,
  and needs no new key (its session, 2026-11-16;
  its title no longer names a user since its SetupPolish).
- **Verified:**
  `go test` of `internal/store`, `internal/server`, `cmd/massimo`; `make ui`,
  `make ui-check`, `make api-types`; `gofmt`; `go vet` on three platforms;
  `check`, all 12; `test_integrations.py`, `test_users.py`,
  `test_log.py` in all four cases: 184 passed (the first run's 9 failures:
  two wrong assertions, and the new name row scrolling sideways at 390 px);
  CI on #339: 24 passed, 5 skipped, the UI jobs, Race, armv6,
  Windows and macOS included.

### Block 5: A removed Cube found again: add as new, or restore

1. **The API:**
   a found Cube carries `removed: [{uuid, name, removed_at}]` for the removed
   rows of its serial; adding a Cube takes `restore: <uuid>`,
   else makes a new row.
2. **The UI:**
   the found Cube's entry offers "Add as new" and one "Restore <date>" per
   removed row; the texts in the six languages.
3. **The command line:**
   the Cube command's add takes `-restore <uuid>`,
   and its list shows the removed rows of a found serial.
4. **Tests:**
   Go: add as new beside a removed row, restore one of two,
   the history kept by the restored one;
   the UI's discovery tests at 1100 and 390 px.
5. **Docs:**
   `docs/api-v1.md`, the OpenAPI file, `docs/ui.md`, `README.md`.
6. CHANGELOG fragment `Added`.

- **Verification:**
  as Block 4.

#### How it went

No report of the build is recorded.
Its first run, a sub-agent's,
stopped before any code because nothing tombstoned a Cube (Block 3's finding);
the owner decided D20-B (see the Discussion): "Remove" tombstones the row,
discovery's found entry stays in memory,
and the remove confirmation says the Cube can be restored.

## Proposed commit messages

- `chore(aps): StoreRaise v1.2`:
  this revision.
- Block 1:
  `feat(store): A store goes back to an older binary with massimo store downgrade`
- Block 2:
  `perf(store): The pending commands and the audit's user filter use their indexes`
  and `fix(store): Changes to Cubes, settings and rooms say who made them`
- Block 3: `feat(store)!: Schema 23, the first a release before it cannot read`,
  with a `BREAKING CHANGE:` trailer
- Block 4: `feat(server): An integration's users are shown under its name`
- Block 5: `feat(server): A removed Cube found again is added as new or restored`

## Change History

- **v1.0** (2026-11-15): first version, on the owner's `PLAN+ StoreRaise`,
  after the evaluation of an integration's tables and a sub-agent's reading of
  the schema; D1 to D9 open.
- **v1.1** (2026-11-15): the owner's `PLAN+ v1.1 as recommended`,
  after two EVALs: D1-D (down parts in the binary and the store,
  `massimo store downgrade`, no release first; Block 1 rewritten,
  the raise becomes 0023 after the additive 0022),
  D2-A with the JSON's old keys kept, D3-A, D4-A, D5-B (`backup_data`),
  D6-B (`user_identities` and `roles` replicated), D7 (the owner's:
  `tokens.revoked_at` → `deleted_at`),
  D8-C (`integrations.user_id` dropped too), D9-A, and D10-A,
  new (one rule for removed rows).
- **v1.2** (2026-11-15): the owner's `PLAN+ v1.2 D11-A`:
  cubes follow D10's rule too,
  a removed Cube found again is added as new or restored (Block 5, new);
  v1.1's exception for cubes is gone.
- **v1.3** (2026-11-29):
  every NOTE folded in at the owner's word before the retirement:
  - NOTE StoreRaise v1.2: how blocks 1 and 2 went
  - NOTE StoreRaise v1.2: decisions on the downgrade
  - NOTE StoreRaise v1.2: how block 3 went
  - NOTE StoreRaise v1.2: decisions on block 3
  - NOTE StoreRaise v1.2: how block 4 went
  - NOTE StoreRaise v1.2: decisions on block 4
  - NOTE StoreRaise v1.2: decisions on block 5
