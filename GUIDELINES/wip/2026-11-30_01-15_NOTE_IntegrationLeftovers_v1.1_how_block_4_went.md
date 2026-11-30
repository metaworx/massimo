# NOTE IntegrationLeftovers v1.1: how block 4 went

Where Block 4, Notifications, went differently from the plan,
the choices taken in the run, what the two readings changed,
among them the ring's replay to a stream that resumes
and a holder of `backup.retry` without `notifications` that no test held,
what the completion gate needs to know of the update,
and what verified it.

## What it made

Being notified is a capability of its own, `notifications`,
as the owner decided at the completion gate of 2026-11-29 (D7-C,
D7-D folded into it) and the coordinating session took with PLAN++ (D9-A to
D16-A); `preferences` keeps the user's settings alone:

- **The routes:**
  `GET` and `POST /api/v1/me/push` need `notifications` (D7-D);
  the rules of what notifies, the preference `notify`,
  have routes of their own, `PUT` and `DELETE /api/v1/me/preferences/notify`,
  with `notifications` and the handlers of `…/{key}` (`notifyPreference`),
  their `GET` any signed-in user's, as reading every key is (D14-A);
  every other key stays `preferences`'s;
  `DELETE /api/v1/me/push/{id}` keeps AP SubscriptionRemoval's rule,
  `notifications` in the place of `preferences`;
  `GET /api/v1/push/vapid` stays `read`'s (D15-A).
  The audit names the new write routes `preference.set` and `preference.delete`,
  their target `preference:notify`.
- **The deliveries, one rule (D9-A):**
  `deliverNotification` asks `notifiable` first:
  a regular user who lacks `notifications`,
  or for a kind of `notifyNeeds` its own capability,
  is handed nothing, no line of the log, no event stream, no Web Push,
  no embedding app's deliverer;
  an integration's user is told every kind outside `notifyNeeds`,
  its subscriptions and streams held to the chain of its calls.
  `admitPush` holds a user's own subscription to her role (`holds`,
  which `userHolds` became),
  and one made through an integration to the principal `admittedNow` gives.
  A stream through an integration takes `notifications` beside the
  capabilities of `notifyNeeds` (`notifyCaps`, `heldNeeds`,
  `event.needs` now a list, `subscriber.holdsAll`).
  A stream of no integration that resumes is replayed the ring's notifications
  only of the kinds its user is told now (`subscriber.told`, `toldKinds`,
  `replays`).
  A store that cannot be read tells nobody,
  with one Error line of the push's log, none while the server stops.
- **Migration 0105** (`min_reader` 24, D16-A):
  `notifications` beside every row `preferences` of `role_capabilities` (D11-A),
  in every `integrations.max_caps` that holds `preferences`,
  the list sorted as the store writes it,
  and a row of `capabilities_disabled` beside that of `preferences`,
  with its time and its user (D12-A);
  no row's `version` or `updated_at` changed.
  Its down part removes it from the three,
  each list's other entries in their order; `store.sql` at 105.
- **The levels** `view` and `control` hold it (D13-A),
  as the ceiling does; `admin` stays unbounded.
- **The page:**
  `notifications` after `preferences` in `CAPABILITIES` (`login.js`)
  and in `INTEGRATION_CEILING`,
  so a role and a maximum each show a switch for it;
  the notifications card asks `notifications`;
  `cap.notifications` and `notify.noCapability` naming it,
  in all six languages, FR/IT/NL/PL machine-translated and marked;
  My settings stay with `preferences`; the toasts unchanged.
- **Documents:**
  `docs/api-v1.md` (the capabilities' table, the default roles, the level,
  "Preferences", "Notifications": its opening, the kinds' table,
  Delivery, The subscription; the events; the server backups' schedule),
  `docs/api-v1-openapi.yaml` (the push routes' `x-capability`,
  the path `/api/v1/me/preferences/notify` with `GET`, `PUT` and `DELETE`,
  `…/{key}`'s descriptions),
  `docs/store.md` (the push table's notes, 0105's paragraph,
  the migrations' rules, section 6, the server backups' alert),
  `docs/ui.md` ("Notifications"), the capability rules' fragment,
  `tools/ui-test/README.md`; a Changed fragment, the plan's bullet.
- **One commit,** on `main`:
  "feat(server): Notifications need a capability of their own".
  The builder built it on `main` with Blocks 1 to 3 and AP SubscriptionRemoval
  merged up ("merge: maint/0.17 into main, with SubscriptionRemoval Block 1");
  it was carried onto `main`'s head,
  ServerLimits' Blocks 3 to 7 and ServerBackup's Blocks 12 to 14 merged since,
  by a three-way merge of trees without conflict,
  so its change is the builder's last but for line numbers
  (the drafter's comparison of the two changes).

## Different from the plan

Against the plan's block, item by item; each the owner's to change:

1. **The ring's replay asks what the user is told now**
   (the plan's step 5 named the delivery, Web Push,
   a stream through an integration and `notifyUsers`, not the replay;
   from the server's reader's finding, the coordinating session's choice).
   `since()` filtered through `sees`,
   which asks no capability of a stream of no integration,
   so a page that reconnected with its last id after its role lost
   `notifications` was replayed the ring's notifications published before.
   Now such a stream, as it opens with a last id,
   reads through `notifiable` the kinds its user is told now (`toldKinds`:
   `""` for every kind outside `notifyNeeds`, and each kind of `notifyNeeds`),
   before the runtime's lock,
   and `since()` replays a notification only of a kind she is told (`replays`);
   a stream through an integration keeps its own filter.
   So the documents' "an open page shows her no toast" holds.
   Tested: `TestNotificationReplayedWhileTold`,
   which got the notification with the old `since()`,
   and, since the last round, a viewer who lost `backup.retry` alone
   replayed no `server_backup_failed`, and replayed it once it was back.
2. **`GET /api/v1/me/preferences/notify` a route of its own**
   (the plan: `PUT` and `DELETE`, reading staying `…/{key}`'s;
   from both readers' should on the OpenAPI file,
   the builder taking the route over a line of description).
   A concrete path matches before `{key}`,
   so the OpenAPI file left the `GET` it serves undescribed;
   now it is registered `any` with `{key}`'s handler through `notifyPreference`,
   and documented in both documents; who reads it is as before.
   Tested: `TestNotificationsRoutes`, a viewer without `notifications`,
   a role with it alone and a guest reading it (`404` while unset);
   `TestOpenAPICoversRoutes`, failing with the route removed.
3. **`notifiable` logs a store it cannot read**
   (the plan: nothing; from the server's reader's should):
   one Error line through the push's logger,
   as `admitPush`'s, none while the server stops;
   it now holds for every notification,
   where `userHolds` dropped the error for the backup's kind alone.
   Tested: `TestNotifiableFailsClosed`, the user not read,
   and since the last round her role's capabilities not read.
4. **`holds` and `notifiable` where the plan named `userHolds`:**
   `holds(u, caps...)` takes a user and every capability,
   and gives the store's error;
   `notifiable(userID, kind)` reads the user and decides for
   `deliverNotification` and `toldKinds`.
   `TestServerBackupNotifyNeeds` asks `notifiable`,
   its role's backer given `notifications`,
   and since the rework a role with `read` and `backup.retry` without
   `notifications`, expected false (both readers' mutant,
   `notifyCaps` giving only the kind's own capability, had passed every test).
5. **`pathTarget` names `preference:notify`** for the rules' own routes
   (the plan named the audit's names alone):
   without it a refused write's audit row had no target.
6. **`passwords` in `login.js`'s `CAPABILITIES`** (beyond the plan):
   the new `TestPageCapabilitiesAreTheServers` found it missing;
   it sets a class no rule or markup uses, so nothing shows.
   Since the rework the test also asks a text `cap.<capability>` in `en.json`
   for every capability,
   as `t()` gives the key where one is missing (the tests' reader).
7. **A test renamed:**
   `TestOwnPushSubscriptionRemovedWithoutPreferences` is
   `TestOwnPushSubscriptionRemovedWithoutNotifications`;
   its narrowed maximum keeps `preferences`, so `notifications` decides.
8. **Fixtures:**
   in the six test files the plan names,
   every fixture of `read` and `preferences` gained `notifications`,
   not only those that fail without it;
   also `roles_test.go` (`allCaps`, `TestRoles`, `TestEffective`)
   and the session's capabilities in `login_test.go` and `login_key_test.go`,
   seven to eight.
9. **Documents beyond the plan's:**
   - `docs/store.md`:
     the push table's notes; the migrations' rules,
     where an additive migration may also add rows, or entries to a list,
     that a reader in its range ignores (0022, 0103, 0105);
     the server backups' alert line;
     0105's paragraph with the two losses at the update (For the completion
     gate, 2 and 3; the server's reader);
   - `docs/api-v1.md`:
     the events' `notification`; the backups' retry line;
     "Preferences" saying the role integration has `preferences`; "told nothing,
     neither in the log" scoped to a regular user, the replay included,
     and Delivery saying what an integration's own user is told (For the
     completion gate, 4; both readers);
   - `tools/ui-test/README.md`:
     the operator's eight capabilities,
     and what `test_notifications.py` now holds (the tests' reader's must).

## Choices the plan left open

- **The rules' routes take `{key}`'s handlers** through `notifyPreference`,
  which sets the path's key.
  The other way: `prefKey` reading the path.
- **The log's line and an embedding app's deliverers for an integration's user:**
  the plan names them for a regular user and leaves an integration's user to
  its chain at the subscription and the stream;
  they take every kind outside `notifyNeeds`, as Block 2 left them.
  The other way: the log and the deliverers following the chain too.
- **A store error in `holds` at a push** writes `admitPush`'s Error line,
  as its other reads do.
  The other way: silent.
- **`event.needs` a list,** every capability a stream must hold.
  The other way: `notifications` implied for every notification,
  beside one capability.
- **The down part keeps each list's order by its index.**
  The other way: sorted by value, the same where the store wrote the list.
- **The replay's kinds read as the stream opens,** before the lock,
  so that no store read runs under it.
  The other way: read under the lock.
- **Eight UI test files that stub a user of `read` and `preferences`**
  left without `notifications`; they now draw the card's line,
  which none of them checks.
  The other way: `notifications` added to each.

## What the readings found

One builder built the block in an exported copy of `main`;
two readers read the first tree, the server's reader the server,
the store and security,
the tests' reader the page, the tests, the documents and the message;
the server's reader read the reworked tree again,
and the builder answered that reading with tests alone.

Confirmed in the first reading:

- changes 1 to 6 of the plan are there:
  the routes, the audit's names, the ceiling, the levels,
  and the deliveries as step 5 has them;
  the departures are named in the message;
- 0105 up: `notifications` beside every row `preferences`,
  a role of the owner's included, a soft-deleted role too, which is harmless;
  every maximum whatever its state; the switch-off with its time and user;
  no `version` or `updated_at`;
  the eleven released stores each migrate with as many rows `notifications` as
  rows `preferences`, no role without one;
  odd `max_caps` lists (`null`, duplicates, unsorted, `[]`) sane up and down;
- 0105 down: removes from the three, each list's order kept,
  `["notifications"]` to `[]`; the file at 104 again;
- `min_reader` 24: binaries for 104, 26 and 100 open the file;
  an older binary ignores the key in `Effective`,
  `withinIntegration` and `capabilityViews`,
  and refuses it in `checkCapabilities` and `checkMaxCaps`, the cost D16 names;
- `modernc.org/sqlite` carries SQLite 3.54 on every shipped target,
  so `json_group_array` with `ORDER BY`, which needs 3.44, holds;
  no system `sqlite3` runs a migration;
- who is told: the owner always, by code,
  also while `notifications` is switched off for every role;
  nobody gains; the losses are the plan's and two at the update;
- the new routes refuse escaped and unclean paths to a holder of `preferences`
  alone (`notif%79` and `%6eotify` `403`,
  `./notify` and `//preferences/notify` redirected onto the route and refused
  there), and `notify` is never written so;
- the rank rule, "within a maximum" and `admin` unchanged;
  no route opens to anyone new, no secret is shown or logged;
- the page: `unavailable` asks `notifications`,
  the rules are not loaded without it, the settings' pushes carry only `ui`,
  `schemes` and `log.seen`, a `403` at the sign-out's send is swallowed,
  the toasts follow the server; the texts are in all six languages;
- the new tests fail on the base for the reasons they name,
  pass under `-race -count=8` and do not sleep;
  no fixture weakened; the documents match the code;
  `packaging/`, `app/` and `.github/` name no capability set.

The tests' reader's one must: the UI tests' README.
The shoulds, between them:

- a holder of `backup.retry` without `notifications` held by no test (both;
  4 above);
- the replay ring (the server's reader; 1 above);
- `notifiable`'s store error dropped without a line (the server's reader;
  3 above);
- "every notification" read as a regular user's rule (both; 9 above);
- two losses at the update unstated (the server's reader; 9 above);
- the concrete path's `GET` undescribed (both; 2 above);
- no test of a text for every capability (the tests' reader; 6 above);
- words: a UI test's docstring naming the capability where the owner's session
  writes, and the message's tests (the tests' reader).

All done in one rework.

The second reading, of the server, found no must and two shoulds,
both missing tests, both done in the builder's last round:

- the replay of `server_backup_failed`:
  `toldKinds` asking `""` for the kinds of `notifyNeeds` passed every test (1
  above);
- `TestNotifiableFailsClosed` reached only the user's read:
  a bare `false` after `holds` passed it (3 above).

Confirmed in the second reading:

- the replay for every kind of stream:
  a user's, a key's and a ticket's stream of no integration ask `notifiable`
  with the request's context before the lock,
  a ticket carrying its principal;
  a stream through an integration, its own key's included,
  keeps its own filter;
- `told` is written before the stream is subscribed and read under the lock:
  no race;
- it hides nothing the user is told now but at a store error,
  where it fails closed with the Error line;
  a stream of user 0 (an open server, the API token without a user)
  computes nothing that is published for it, and logs nothing;
- the Error line: one, from the push's logger, none at a cancelled context;
  a user not found is false without one;
- `GET …/me/preferences/notify`:
  `any`, `409` without a signed-in user, `503` without a store,
  the value or `404`, no audit row,
  through an integration the rules of the user it acts as;
  `TestOpenAPICoversRoutes`,
  `TestCapabilityTableCoversRoutes` and `TestAuditOfEveryWrite` pass;
- the rework's shipped code is `push_api.go`, `resume.go` and `server.go` alone,
  and the documents' new sentences match it.

The tests' reader did not read the rework.

## Seen and left

- **What the user is told is read a few milliseconds before the lock**
  under which the ring is replayed,
  so a change of her role in between is not seen by that replay:
  acceptable; the server's reader's word.
- **0105 gives `notifications` to a soft-deleted role** too,
  where 0022 passed them over: harmless; the server's reader's word.
- **The down part sorting by value** survived as an equivalent mutant,
  the store writing every list sorted; the builder's word.
- **The classes `no-passwords` and `no-notifications`,**
  which `CAPABILITIES` now sets, are used by no rule and no markup:
  nothing shows; the tests' reader's word.
- **The UI kit's `stub_me`** cannot serve the personal page,
  its user not being in the store;
  the two new UI tests stub as their file does; the builder's word.
- **A timing test failed once under load:**
  `TestNewerWriteReplaces`, a wait of 10 s, in the first race run at load 28
  beside another session's;
  it passed alone under `-race`, and the race run after the rework passed;
  not the block's; the builder's word.
- **The `reflow.sh` warnings** of `docs/api-v1.md` and `docs/ui.md` are the
  base's.
  Nothing to do.

## For the completion gate

1. **D11-A gives `notifications` only where `preferences` is held today:**
   a role or an integration's maximum with `read` but without `preferences`,
   D7's own case, now gets no notification until the owner switches
   `notifications` on for it,
   where at the restatement the coordinating session had said that nothing
   changes for anyone;
   its subscriptions are kept and passed over, and its users remove them (D7-E).
2. **Where `preferences` is switched off for every role,**
   0105 switches `notifications` off too (D12-A):
   every user but the owner, still sent to before,
   nothing asking `preferences` at a delivery, is told nothing.
3. **An older binary run after 0105**
   makes roles and approves integrations without `notifications`:
   once a binary of 105 runs again, their users are told nothing,
   an integration's subscriptions passed over,
   until the owner gives it.
4. **An integration's own user,**
   or one of its users linked to nobody,
   is still logged and handed to an embedding app's deliverers for every kind
   outside `notifyNeeds` (the plan's step 5);
   its subscriptions and event streams follow the chain.
5. **What a user notices:**
   being told needs `notifications`: Web Push, her own event streams
   and so the page's toasts, an embedding app's deliverers,
   the log's line `notification`;
   so do listing and making subscriptions, and the rules of what notifies;
   `preferences` keeps the settings alone.
   The update gives `notifications` wherever `preferences` is,
   so the default roles notice nothing and guests are as before.
   Each role and each maximum has one switch more, in six languages,
   and the card's line names `notifications`.
   A user of a disabled role no longer gets her own subscription's notices.
   An integration whose maximum lacks it:
   its subscriptions are passed over and kept, its streams get none,
   its list, subscribing and rules answer `403`;
   a call at `view` or at `control` holds it.

## What verified it

- **The builder, on the first tree:**
  the new and changed tests seen failing on an export of the base with them
  copied in: in the store `TestNotificationsMigration`, `TestSeededRoles`,
  `TestRoles`, `TestEffective`; in the server `TestNotificationsRoutes`,
  `TestNotificationsNeedTheCapability`,
  `TestNotificationsThroughIntegrationFollowItsChain`,
  `TestPageCapabilitiesAreTheServers`,
  `TestPushThroughIntegrationWhileItsCallIsLetIn`,
  `TestOwnPushSubscriptionRemovedWithoutNotifications`,
  `TestPushSubscriptionRoutes`; in the UI, 1100-en, `test_guest_has_none`,
  `test_preferences_without_notifications`,
  `test_notifications_without_preferences`,
  `test_server_backup_failed_for_backup_retry_alone`,
  `test_users_and_roles` (seven switches, not eight),
  `test_register_and_link` (no switch); mutants:
  all 11 of the server's change caught, 4 of 5 of the migration's,
  the down part sorting by value an equivalent; `make ui`, `make ui-check`,
  `gofmt -l .` printing nothing, `go vet` for linux, windows and darwin,
  `go run ./tools/apitypes -check`, each exit 0;
  `go test -count=1` of `internal/server`, `internal/store`, `internal/push`,
  `internal/notify`, `internal/serve`, `internal/serverbackup`,
  `internal/testkit/storekit`, `cmd/massimo`,
  `tools/identifiers` and `tools/ui-test/idioms`, each exit 0;
  the race run at `MASSIMO_TEST_SCALE=2`:
  `internal/store` in 326 s and `internal/notify` passing,
  `internal/server` failing once under load (Seen and left),
  not repeated after the last edits of a comment and a test's names,
  the block's tests passing alone under `-race -count=2`; `make cross`,
  `dist/` removed after; `reflow.sh --check`, 0 errors;
  in a scratch clone at the base, `sync-docs.sh --check`,
  `changelog.sh check --staged --strict` and `commit-msg.sh` (0 errors,
  0 warnings), each 0, and `GUIDELINES/shared/tools/check`, twelve all well;
  the UI tests of the changed files and `test_parts_guard.py` in all four cases,
  308 passed;
  the whole UI suite in 1100-en with `test_notifications.py` in four cases,
  997 passed and 8 failed,
  all of them the two new tests moved onto the kit's `stub_me`;
  rewritten on their file's own stub, `test_notifications.py` in four cases,
  44 of 44; the scripts of `packaging/`, `tools/`,
  `app/` and `.github/` searched for a capability set.
- **The server's reader, on the first tree:**
  the eleven released stores migrated up, and odd `max_caps` lists up and down,
  by probes; escaped and unclean paths of the new routes;
  the mutant of `notifyCaps`, which passed `internal/server`;
  `go test -count=1 ./internal/server` and the store's migration, release,
  seed and role tests, passing; `-race -count=2` of the block's tests.
- **The tests' reader, on the first tree:**
  the new server tests and the migration's test in an export of the base,
  each failing for the reason it names,
  and the six UI tests failing for theirs in the builder's run on the base;
  every changed Go test passing,
  the five new or changed server tests under `-race -count=8`; `gofmt` clean;
  the same mutant of `notifyCaps`, the whole of `internal/server` passing;
  a viewer holding `preferences` alone writing `notify` by three spellings of
  its path, `403` each, nothing stored;
  `test_notifications.py` in all four cases on ports of its own, 44 passed;
  `reflow.sh`, 0 errors, the warnings the base's;
  `commit-msg.sh` in a scratch clone at the base, 0 errors and 0 warnings.
- **The builder, after the rework:**
  each new or changed test seen failing without its change:
  the replay with the old `since()`,
  the fail-closed test without its Error line,
  `TestServerBackupNotifyNeeds` under the readers' mutant,
  `TestPageCapabilitiesAreTheServers` without `cap.notifications`,
  `TestOpenAPICoversRoutes` without the `GET` route; `make ui`, `make ui-check`,
  `go vet` for three platforms, `go run ./tools/apitypes -check`, each exit 0,
  `gofmt -l .` printing nothing; `go test -count=1` of the same ten packages,
  each ok; the race run alone at load 7, 368 s for `internal/server`,
  246 s for `internal/store`; `make cross`, `dist/` removed after;
  `reflow.sh --check`, 0 errors on the five changed Markdown files;
  in a scratch clone at the base, `commit-msg.sh` (0 errors, 0 warnings),
  `changelog.sh check --staged --strict` and `sync-docs.sh --check`, each 0,
  and `GUIDELINES/shared/tools/check`, twelve all well;
  `test_notifications.py` and `test_parts_guard.py` in all four cases,
  112 passed; the whole UI suite in 1100-en, 972 passed, exit 0.
- **The server's reader, on the reworked tree:**
  two mutants, each passing every test (the two shoulds);
  `TestNotificationReplayedWhileTold` failing with the old `since()`;
  `make ui`, and `go test -count=1 ./internal/server`, ok;
  `-race -count=3` of the new tests and the resume's.
- **The builder, the last round, tests alone:**
  both new cases seen failing under the second reading's mutants;
  `gofmt -l .` printing nothing, `go vet ./internal/server`,
  `go test -count=1 ./internal/server`, each exit 0;
  `-race -count=3` of the two tests.
- **The coordinating session:**
  in a clone with the commit, `commit-msg.sh`, 0 errors and 0 warnings,
  `changelog.sh check --staged --strict`, the change carrying its bullet,
  and `GUIDELINES/shared/tools/check` over the range, twelve checks all well;
  on the carried tree with the rework, before the last round,
  go test of `internal/store`, `internal/server`, `internal/serverbackup`,
  `internal/push`, `internal/notify` and `cmd/massimo`: each ok, exit 0;
  the whole UI suite in 1100-en: 1000 passed, exit 0;
  on the final commit, go test of `internal/server`: ok, exit 0.
- **Not run:**
  the whole `go test ./...` on the committed tree,
  which is the pull request's CI;
  the race run of `internal/notify` after the rework,
  and of the whole of `internal/server` after the last round,
  whose two tests ran alone under `-race -count=3`;
  `test_users.py` and `test_integrations.py` in the three cases but 1100-en
  after the rework, which touched neither;
  no emulator run, nothing of the app changing; no hardware.
