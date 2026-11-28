# AP IntegrationLeftovers v1.0: Subscriptions and attached keys

## TL;DR

A push subscription made through an integration names the integration's user it
was made for and ends with that link (LinkedRemoval.D3-A),
and the key of a request attached to an integration can be collected where the
old key was used (LinkedRemoval.D5-A); for the next version, on `main`.

- subscription through an integration → its identity and installation id kept
  (D2), migration 0104
- removal, unlink, new link → its row removed, where it was still sent to
- disabled, integration off, maximum without `read`,
  another installation → held back, as its stream ends
- older rows naming no identity → removed by the migration (D1)
- the integration → sees and removes only its own rows (D3)
- `server_backup_failed` → never through an integration (D4)
- attach → the old keys revoked at the approval (D5):
  collection `200` where `410`;
  a switched-off integration's old key no longer back
- Block 3 → `main`, as decided (D6)

### Blocks

1. Records: a subscription names its identity, and the link's end removes it
2. Delivery: a subscription through an integration is sent to while its chain holds
3. Attach: an attach revokes the old keys, and the new key is collected

## Discussion

### What is decided

The owner, 2026-11-28, at the completion gate of AP LinkedRemoval,
retired the same day:
"PLAN+ D3-A (push subscriptions made through an integration) and D5-A in the
same commit": one plan holding both, for the next version, on `main`,
registered in one commit.
This plan restates what it takes over.

- **LinkedRemoval.D3-A.
  A push subscription made through an integration for the Massimo user one of
  its users is linked to still gets messages after the link ends**:
  after the integration user's removal, an unlink, a new link, a disabling.
  The linked user sees it in their own list and can delete it.
  Taken: the subscription records the integration's user (the identity) it was made for,
  so that the end of that link takes it;
  it needs a store migration, kept out of 0.17.
- **LinkedRemoval.D5-A.
  Collecting an integration's key after a request approved with `attach` answers
  `410` where the old key was ever used.**
  Older than LinkedRemoval, not judged there.
  Taken: the next version looks into it (Analysis, "For Block 3": a defect).

### Open decisions

Each the owner's; the recommended option first.
The blocks are written for the recommended options;
another choice changes the block it names.

- **D1.
  Older rows, which name no identity:**
  those made through an integration before the migration,
  and any that a binary before it makes after it (it keeps `min_reader` 24).
  - **A (recommended).**
    The migration removes every row made through an integration for one of its users
    (a row whose user is not its key's user);
    one that an older binary makes later is never sent to (Block 2),
    and the integration's next subscription of its endpoint makes it whole.
    No row can outlive a link it no longer has, and nothing is guessed;
    Massimo's own integration is not published yet (`docs/homeassistant.md`,
    "Coming"), so such rows are few, in test installations.
  - **B.**
    The migration fills in the identity where exactly one live identity of the
    key's integration acts as the row's user, and removes the rest.
    Costs a guess written in SQL and tested against every released store,
    for rows that are few;
    two of the integration's users linked to one Massimo user still lose theirs.
  - **C.**
    No write: a row naming no identity is sent to while some live identity of
    its key's integration acts as its user.
    Costs a second rule, kept for as long as an older binary can write such a row,
    and wrong where two of the integration's users are linked to one Massimo user.
  - **D.**
    Left as today.
    Costs the leak, for those rows.
- **D2.
  The installation id.**
  A call through an integration for one of its users comes with its installation id,
  and its stream ends once another is accepted (LinkedRemoval.D4-A).
  - **A (recommended).**
    The row also keeps the installation id it was made with,
    and is held back once another is accepted (an attach gives another too,
    and with D5-A revokes the key and the row with it);
    the new installation's subscription of the same endpoint takes it over.
    The same check as the stream's,
    at the cost of a second column in the same migration.
  - **B.**
    No installation id.
    Costs an old installation that still runs getting the linked user's
    notifications until the key is revoked or the link ends.
- **D3.
  What the integration sees of the linked user's subscriptions.**
  Today a call through it lists every row of the linked user,
  the endpoints of the user's own browsers included, and removes any of them
  (the drafter's probe: `DELETE` of the user's own browser's row, `200`).
  - **A (recommended).**
    Only the rows of the identity it acts through: the list, `current`,
    and the removal, `404` for the others, as for another user's.
    An endpoint's path is the subscriber's capability:
    the server's log names its host alone (`internal/push/push.go`).
  - **B.**
    As today, as the user's preferences are shared with the integration.
    Costs the endpoints of the user's own browsers going to the integration.
- **D4.
  A notification for holders of a capability alone,** `server_backup_failed` for
  `backup.retry`, which the role `integration` does not hold,
  nor any capability that includes it.
  The probe: a row made through the integration for a linked manager,
  and a stream through the integration,
  each with a chain of `read` and `preferences`, get it.
  - **A (recommended).**
    Neither a subscription made through an integration nor a stream through one
    gets a kind whose capability the chain does not hold:
    so through an integration, never.
    What the call may not read, its subscription and its stream do not carry.
  - **B.**
    The subscription alone (Block 2's check), the stream left.
    Costs the stream's half of the same leak.
  - **C.**
    Left, a roadmap item.
    Costs both halves until then.
- **D5.
  The attach and the integration's old keys**
  (LinkedRemoval.D5-A).
  - **A (recommended).**
    The approval of an attach revokes the integration's keys in its transaction,
    as `DELETE` does, before the integration is active again;
    the new installation collects as a new one does,
    again while the key is unused, `410` once it is used.
    It is the documented "as after a key lost or revoked",
    and closes the side effect that brings a switched-off integration's old key
    back.
    Costs: the old key's own stream ends at the approval,
    where `TestStreamEndsAtAnAttach` holds that it goes on;
    and an attach never collected leaves the integration without a key,
    until the owner approves another request.
  - **B.**
    The collection tells the keys apart:
    a key made before the approval is the old installation's,
    revoked at the first collection whether used or not;
    the guard holds for the keys it made.
    Costs the old key working from the approval to the collection,
    also where the integration was switched off,
    and on where no collection comes.
  - **C.**
    A guard by design, moved forward: the approval refuses an attach (`409`,
    a code of its own naming `DELETE`) to an integration with a used key
    not revoked; the page offers the attach only to a revoked one.
    Costs the owner a step for the documented lost key,
    and the page's preselection, texts in six languages.
  - **D.**
    Documents only: attach after a revoke; the `410` stays.
    Costs the trap the page's preselection sets.
- **D6.
  The line of Block 3.**
  The drafter's probe found more than LinkedRemoval.D5-A named:
  an attach to an integration switched off brings its old key back.
  - **A (recommended).**
    `main`, as decided, with the rest of the plan:
    the side effect needs the owner's own attach to an integration switched off
    but not revoked,
    and in 0.17 the way around it is the revoke the documents name.
  - **B.**
    `maint/0.17`, as a fix of 0.17 without a migration, merged upward.
    Costs a plan across two lines:
    its own commits go onto `maint/0.17` while one of its blocks ships in 0.17
    (MaintBranch.D5-A), its other blocks onto `main`.

### What stays as it is

- A subscription made with a user's own session or key: sent to,
  listed and removed as today, by the store's rule (its token alive,
  its user neither disabled nor past its end).
- The linked Massimo user's removal removes their rows,
  and a key's revoke the rows made with it, as today.
- The linked user's own list shows every row of theirs,
  one made through an integration by the label the integration gave it,
  and they can remove each.
- What a notification says, and when, is the linked user's preference `notify`,
  shared with the integration as today.
- The collection's guard for a key a request's collection made:
  again while unused, `410` once used.
- An approval without `attach`, a revoke, an acceptance (D2 aside).
- Any retirement, a release.

## Analysis

### For Blocks 1 and 2: a subscription made through an integration

Read on `main` at "merge(ErrorCodes/Block-5):
Codes for the errors passed through and those stored (#502)", 2026-11-28;
the probes are the drafter's, run in an export of it, and are not in the tree.

- **Made** (`internal/server/push_api.go`, `addPush`, 218):
  the row's user is the principal's, the user the call acts as:
  the linked Massimo user,
  or unlinked the integration's user `<uuid>:<subject>`,
  or `<uuid>:` for the integration's own key without the header;
  its key is the integration's key (`p.token`).
  The identity and the installation id are in the principal (`actsFor`,
  `instance`; `internal/server/onbehalf.go`, `integrationPrincipal`,
  199 to 203) and go nowhere.
  The probe: a row made through the integration for the linked anna has anna's
  id and the integration's key, whose own user is `<uuid>:`.
  A row whose user is not its key's user is one made through an integration for
  one of its users, and only such a row is:
  every other principal is its key's user (`principalFor`,
  `internal/server/auth.go` 886).
- **Listed** (`listPush`, 139; `store.PushSubscriptions` with the user):
  by the user alone.
  Through the integration acting as anna it lists every row of anna's,
  her own browser's endpoint included, and `DELETE` removes hers (the probe,
  `200`); `current` marks every row of the integration's key,
  of any of its users (`viewPush`, 130).
- **Delivered** (`internal/push/push.go`, `WebPush.Deliver`, 74;
  `store.PushSubscriptions(ctx, 0)`, `internal/store/push.go` 104):
  a row whose key is alive and whose user is neither disabled nor past its end.
  Nothing of the integration, the identity,
  its own user or the installation is read,
  and the rule `alive` reads the row's user there, not the key's.
  `deliverNotification` (385) checks a kind of `notifyNeeds` against the row's
  user's own role (`userHolds`, `internal/server/serverbackups.go` 1441),
  not the chain.
- **Removed:**
  by its user (`DELETE`); at a push service's `404` or `410`,
  or after seven days failing;
  with its token revoked (`removePushSubscriptions`, by `token_id`);
  with its user removed (`DeleteUser`, `internal/store/users.go` 721,
  by `user_id`).
  Nothing removes it at the removal of the identity it was made through
  (users.go 727, a tombstone), at a link or an unlink (`LinkIntegrationUser`,
  `internal/store/integrations.go` 804),
  at an identity's removal by its next call (`IntegrationUser`, 645),
  at an acceptance or a disabling.
- **The probe of LinkedRemoval.D3-A:**
  a row made through the integration for the linked anna,
  a delivery to anna after each step,
  by Web Push to a push service on the loopback.
  Delivered with the integration's user disabled (its calls `403`),
  with the integration disabled (`403`), unlinked, linked to another user,
  with the integration's user removed, and with another installation accepted;
  only the integration's revoke ended it, its key's rows going with the key.
- **What ends a stream** through the integration (`stillActsFor`,
  onbehalf.go 273; `stillAdmitted`, auth.go 939):
  the integration still the key's and active,
  the installation id still the accepted one,
  the identity live and acting as the same user, of the same own user,
  both users enabled and not past their end, their roles enabled,
  and the chain at the identity's level holding `read`.
  A row that keeps its identity and its installation id gives the principal that
  check reads, so the same check can serve the delivery (Block 2).
- **A notification for holders of a capability** (`notifyNeeds`,
  serverbackups.go 1459): `server_backup_failed`, for `backup.retry`.
  The role `integration`'s ceiling (auth.go 85) holds neither it
  nor `backup.server`, which includes it.
  The probe: for a linked manager,
  a row made through the integration whose chain holds `read` and `preferences`
  gets it,
  and so does a stream through the integration (`internal/server/resume.go` 46,
  `sees`, by the user alone).
- **The table** (migration 0010): not replicated,
  its rows deleted rather than marked, no column for the identity.
  The restore by scope places its rows by their user
  (`internal/store/restore.go` 200, 207 and 225),
  and follows a reference by the schema's foreign keys,
  as it follows `token_id`'s, so a column that names an identity needs one,
  or a restore copies it as it stands.
  The drafter's probe of the store's SQLite:
  a column carrying its own `REFERENCES` is added to a table with rows,
  and dropped again once its index is: the down part needs no table made again.
  `main`'s block holds 0100 to 0103 (0103 the server backups'):
  the next number is 0104.
- **A binary before the migration,** for schema 24 to 103,
  opens the file (`min_reader` 24): it writes its rows without the columns,
  and its update of a known endpoint for another caller keeps the columns of the
  row's maker before; it sends to every row by its own rule, as it did,
  which is its code's and not the file's.
  A raise of `min_reader` would make every rollback to 0.17 a downgrade,
  and would keep no leak out that a rollback does not already have.

### For Block 3: the key's collection after an attach

Read on `main` as above; the probe in the same export.

- **The approval with `attach`** (`ApproveIntegration`, integrations.go 240,
  the attach at 259 to 294): the target takes the request's installation id,
  address, version and code, `state` `active`,
  `request_expires_at` ten minutes on and `key_issued_at` cleared (267);
  its own user and its system user are enabled (`enableUsers`, 291).
  Its keys are not touched.
- **The collection** (`CollectIntegrationKey`, 385):
  the request is found by its uuid and its code,
  and followed to the target it was merged into;
  then for every API key of the target's own user that is not revoked:
  one ever used is `ErrRequestGone` (417),
  `410` with `integration_request_gone`; one unused is revoked;
  then a new key is made.
- **What the guard is for,** in its own comment:
  "an answer lost on the way does not spend the approval":
  the same code collects again while the key it gave is unused,
  and gives no second key once the integration uses the first.
  For an approval without `attach` the own user is new,
  so its only keys are those this request's collections made.
  For an attach, the old installation's keys belong to the same own user,
  and the loop takes them for this request's.
- **So the collection answers `410`** after an attach to every integration that
  ever made a call, active or switched off, unless it was revoked first.
  Yet `docs/api-v1.md` says of `attach` "as after a key lost or revoked",
  since the attach was written,
  and the page preselects an earlier integration of the same installation,
  active ones included (`internal/server/ui/src/integrations/Integrations.tsx`,
  123).
  The tests attach after a revoke (`internal/store/integrations_test.go`,
  `TestIntegrationRegistration`) or with a key never used
  (`internal/server/users_api_test.go`, `TestIntegrationsOwnUsersStay`);
  `TestStreamEndsAtAnAttach` collects nothing.
  None attaches after the old key's use.
- **The probe,** five integrations,
  each attached by a new request from its installation:

  | The old key before the attach | The collection | The old key after it |
  |---|---|---|
  | never used | `200` | revoked by the collection |
  | used, the integration active | `410` | works (`200`) |
  | used, the integration switched off (`PUT` `disabled`), the key refused `403` | `410` | works again (`200`) |
  | used, the integration revoked (`DELETE`) | `200` | revoked before |
  | used for one of its users | `410` | works |

  After a `410` the integration stays approved with no key collected until the
  ten minutes pass, the page then offers **Register**,
  and the same attach fails again.
- **A defect, not a guard by design:**
  the guard was written for the keys a request's collections make,
  and reaches the old installation's by their sharing its user;
  the documented case fails, and the integration can do nothing about it:
  it registers again, and the same happens.
  Its side effect brings a switched-off integration's old key back,
  active for that key alone, while the new installation gets none.
- **In 0.17** the owner revokes the integration (`DELETE`,
  the page's **Revoke**) before approving the attach: its users,
  links and maximum stay, and the collection answers the key.
- **What D5-A changes beside it:**
  the revoke ends the old key's sessions,
  the keys it made and its push subscriptions (`revokeToken`,
  `internal/store/tokens.go` 594), and its own stream at the next keep-alive,
  where `TestStreamEndsAtAnAttach` holds that it goes on
  (`internal/server/linked_removal_test.go`, 330).
  The integration's users' streams of the old installation end as they do now.

## Implementation Plan

### Block 1: Records

- **Goal:**
  a push subscription made through an integration for one of its users names the
  identity it was made through,
  and the end of that link removes it (LinkedRemoval.D3-A; D1-A, D2-A).
- **Changes:**
  1. `internal/store/migrations/0104_push_identity.sql`,
     the next number of `main`'s block when the block is built (0104 at the
     writing, after 0103), `min_reader` 24:
     - `push_subscriptions.identity_id`,
       `INTEGER REFERENCES user_identities (id) ON DELETE CASCADE`:
       the identity a row was made through, NULL for every other row;
     - `push_subscriptions.instance_id`, `TEXT NOT NULL DEFAULT ''`:
       the installation id the call came with (D2-A);
     - an index on `identity_id`;
     - the rows whose user is not their key's user removed (D1-A).

     Its down part, `0104_push_identity.down.sql`,
     drops the index and both columns, taking the file back to 103;
     it loses which identity and installation made a row, and only that.
     `store.sql` made again (`TestStoreSQL`).
  2. `internal/store/push.go`:
     `PushSubscription` gains `IdentityID` and `InstanceID`;
     `AddPushSubscription` writes both on a new row and on the row of a known endpoint,
     the caller's, empty for a caller that comes through no integration.
     A row's identity counts only where its key is that identity's integration's,
     as a binary before 0104 leaves the columns of a row it gave another caller.
  3. The end of a link removes its rows, each in the transaction that ends it:
     `DeleteUser` (`internal/store/users.go`) the rows naming an identity it
     removes;
     `LinkIntegrationUser` (`internal/store/integrations.go`) the rows of the
     identity whose user is not the one it acts as now,
     so an unlink and a link anew, the same link keeping them;
     `IntegrationUser` the rows of an identity it removes at its user's next
     call.
  4. `internal/server/push_api.go`, `addPush`:
     the row takes the principal's identity (`actsFor`) and installation id (`instance`).
  5. The restore by scope follows `identity_id` by its foreign key,
     as `token_id`; the block says what reading `restore.go` showed,
     and changes it only where a restore test fails.
- **Tests:**
  `internal/store`: the migration over a file at 103 with four rows (the kit's
  `migrationsUpTo`), a user's own, the integration's own,
  one made through it for a linked user and one for an unlinked one:
  the first two stay, naming no identity, the other two are removed;
  the kit's `additiveMigration` (`internal/store/additive_test.go`),
  as 0102's test uses it: binaries for 103, 26 and 100 open the file,
  and its down part takes it back to 103 with every row kept;
  `TestMigratesReleasedStores` as it is;
  `AddPushSubscription` keeping both columns,
  and the same endpoint again from a plain caller clearing them;
  the rows of an identity removed with the integration's user, unlinked,
  linked anew, kept at the same link,
  and removed with an identity its next call removes;
  the linked user's own rows and another identity's staying through each;
  a restore of both scopes carrying a row's identity to the identity's id in
  this store.
  `internal/server`: through the API,
  a subscription made for a linked user keeps its identity and installation id;
  after the integration user's removal, an unlink and a link anew,
  the linked user's list no longer shows it,
  and a delivery reaches the user's own row alone (`pushtest`).
  Each seen failing before the change.
- **Documents:**
  `docs/store.md` (section 5, the table's columns, its paragraph,
  and the paragraph of 0104 in "Migrations" beside 0100 to 0103's);
  `docs/api-v1.md` ("The subscription":
  one made through an integration for one of its users names it,
  and ends with that link; "Acting for an integration's users", where removing,
  unlinking and linking anew say what ends).
- **CHANGELOG:**
  `CHANGELOG.d/Security/claude-integrationleftovers-subscription-link.md`:
  "- A push subscription made through an integration for a Massimo user
  ends with that link, where it was still sent to after an unlink,
  a new link or the integration user's removal."
- **Commit:**
  `fix(security:store): A push subscription made through an integration ends with its link`
- **Verification,** each by its exit code:
  - `make ui`; `gofmt -l .` printing nothing;
    `go vet ./...` for linux, windows and darwin;
  - `MASSIMO_ENV_FILE=/dev/null go test -count=1` of `internal/store`,
    `internal/server`, `internal/push`, `cmd/massimo` and `tools/identifiers`;
  - `MASSIMO_TEST_SCALE=2 go test -race -count=1 -timeout 30m ./internal/store ./internal/server`;
  - `make cross-check`; `reflow.sh --check` on both documents;
    `changelog.sh check --staged --strict`.

  No page changes, so no UI test is the block's; CI runs the suite.

### Block 2: Delivery

- **Goal:**
  a subscription made with an integration's key is sent to only while a call of
  its principal would be let in now, as its stream at a keep-alive,
  and only what that call's chain may read;
  the integration sees and removes only its own rows (LinkedRemoval.D3-A; D1-A,
  D2-A, D3-A, D4-A).
- **Changes:**
  1. `internal/push`:
     `WebPush.Admit`, asked for each row with the notification before it is
     sent; a row it refuses is passed over, not counted as a failure,
     not removed, and logged at Debug.
  2. `internal/server/push_api.go`, `newWebPush`, the `Admit` it gives:
     a row whose key is no integration's is sent to as today;
     one whose key is an integration's only while `stillAdmitted` lets in its
     principal, made of the row's user, its key as it is now, the integration,
     the identity it names and its installation id: the integration active,
     the identity live and acting as the row's user,
     both users and their roles enabled and not past their end,
     the chain holding `read`,
     the installation id still the accepted one (D2-A);
     one whose user is not its key's user and that names no identity,
     never (D1-A);
     and a kind of `notifyNeeds` only where the chain holds its capability
     (D4-A).
     It fails closed where the store cannot be read, as the keep-alive does.
  3. `streamNotification`:
     a kind of `notifyNeeds` only to a stream whose principal holds its capability (D4-A).
  4. `listPush` and `deletePush` through an integration for one of its users:
     only the rows naming its identity, `404` for another (D3-A);
     `current` is a row of the caller's key and identity.
- **Tests:**
  `internal/push`: a row `Admit` refuses gets nothing,
  counts no failure and stays.
  `internal/server`, a row made through the integration for a linked user
  and one of the user's own, a delivery after each step (`pushtest`):
  none to the first with the integration's user disabled, its role disabled,
  the integration disabled, the maximum without `read`,
  the linked user disabled, and another installation accepted;
  again once each is undone; the user's own row all along;
  the integration's own row without the header held back while the integration
  is disabled; a row whose user is not its key's user naming no identity, never;
  `server_backup_failed` to the user's own row and not to the one made through
  the integration, nor on a stream through the integration,
  while the user's own stream gets it;
  the list through the integration showing its own row alone, `current`,
  and its `DELETE` of the user's own row `404`, the user's own list as before.
  Each seen failing before the change.
- **Documents:**
  `docs/api-v1.md` ("Notifications", "Delivery" and "The subscription":
  one made through an integration is sent to while a call of it would be let in,
  without the notifications its chain may not read,
  and the integration lists and removes only its own;
  "Acting for an integration's users", where it says what ends with a link);
  `docs/api-v1-openapi.yaml` (`GET` and `DELETE /api/v1/me/push`);
  the package comment of `internal/push`.
- **CHANGELOG:**
  `CHANGELOG.d/Security/claude-integrationleftovers-subscription-chain.md`:
  "- A push subscription made through an integration is sent to only while
  the integration's calls would be let in, without what they may not read,
  and the integration sees only its own."
- **Commit:**
  `fix(security:server): A subscription through an integration is sent to while its chain holds`
- **Verification,** each by its exit code:
  - `make ui`; `gofmt -l .` printing nothing;
    `go vet ./...` for linux, windows and darwin;
  - `MASSIMO_ENV_FILE=/dev/null go test -count=1` of `internal/server`,
    `internal/push`, `internal/notify`, `internal/serve` and `cmd/massimo`;
  - `MASSIMO_TEST_SCALE=2 go test -race -count=1 -timeout 30m ./internal/server ./internal/notify`;
  - `make cross-check`; `reflow.sh --check` on `docs/api-v1.md`;
    `changelog.sh check --staged --strict`;
  - the UI suite's notifications tests (`tools/ui-test/test_notifications.py`)
    at 1100 and 390 px, the page's own list being the API's.

### Block 3: Attach

- **Goal:**
  a request attached to an integration collects its key where the integration's
  old key was used,
  and the old key no longer works from the approval on (LinkedRemoval.D5-A;
  D5-A).
- **Changes:**
  1. `internal/store/integrations.go`, `ApproveIntegration` with `attach`:
     in its transaction,
     the target's keys revoked as `RevokeIntegration` revokes them
     (`revokeToken`: their sessions, the keys they made,
     their push subscriptions), before the integration is active again.
     `CollectIntegrationKey` unchanged;
     its comment says that the guard holds for the keys a request's collections make.
  2. `internal/server/ui/i18n/<lang>.json`, `integrations.attachHint`:
     "…, as after a lost key; its old key stops working", in all six
     (FR/IT/NL/PL machine-translated and marked).
- **Tests:**
  `internal/store`: an attach to an active integration whose key was used:
  the approval revokes it, the collection answers a key,
  again while it is unused, `ErrRequestGone` once it is used;
  the same for one switched off, the old key refused from the approval on;
  an attach after a revoke as before.
  `internal/server`: through the API,
  the collection `200` after the attach with the old key used,
  the old key `401` from the approval; `TestStreamEndsAtAnAttach`:
  the integration's own stream of the old key ends at the approval,
  as at a revoke, its comment and its check changed;
  `TestIntegrationsOwnUsersStay` as it is.
  Each seen failing before the change.
- **Documents:**
  `docs/api-v1.md` ("Integrations", step 2:
  an attach revokes the integration's keys, as `DELETE` does; step 3:
  the collection after an attach;
  the paragraph on the old installation's streams:
  the old key's own stream ends at an attach);
  `docs/api-v1-openapi.yaml` (`POST …/approve`, `attach`).
- **CHANGELOG:**
  `CHANGELOG.d/Security/claude-integrationleftovers-attach-old-key.md`:
  "- Attaching a request to an integration revokes its old key,
  which came back where the integration was switched off,
  so that the new key is collected, where it answered 410."
- **Commit:**
  `fix(security:store): Attaching a request revokes the integration's old keys`
- **Verification,** each by its exit code:
  - `make ui`; `gofmt -l .` printing nothing;
    `go vet ./...` for linux, windows and darwin;
  - `MASSIMO_ENV_FILE=/dev/null go test -count=1` of `internal/store`,
    `internal/server` and `cmd/massimo`;
  - `MASSIMO_TEST_SCALE=2 go test -race -count=1 -timeout 30m ./internal/store ./internal/server`;
  - `make cross-check`; `reflow.sh --check` on `docs/api-v1.md`;
    `changelog.sh check --staged --strict`;
  - the UI suite's integrations tests (`tools/ui-test/test_integrations.py`)
    at 1100 and 390 px, for the hint.

## Proposed commit message

The plan: `chore(aps): +IntegrationLeftovers v1.0`

Block 1:

```
fix(security:store): A push subscription made through an integration ends with its link

AP IntegrationLeftovers v1.0, Block 1 (LinkedRemoval.D3-A, D1-A, D2-A): a push subscription made through an integration for one of its users names the identity it was made through and the installation id of its call, and removing the integration's user, unlinking it or linking it anew removes it, where it was still sent to the Massimo user the link had ended for. Migration 0104 adds the two columns additively, keeping min_reader 24, and removes the rows of before it that were made through an integration, which name no identity.

Key changes:
- internal/store: migration 0104 and its down part; AddPushSubscription keeps the identity and the installation id; DeleteUser, LinkIntegrationUser and IntegrationUser remove the rows of a link they end
- internal/server/push_api.go: a subscription takes the call's identity and installation id
- Tests: the migration, its down part, the rows at each end of a link, the restore; through the API, the list and a delivery after each end
- Docs: docs/store.md, docs/api-v1.md; a Security fragment

Assisted-by: claude-code:claude-opus-5-5
```

Block 2:

```
fix(security:server): A subscription through an integration is sent to while its chain holds

AP IntegrationLeftovers v1.0, Block 2 (LinkedRemoval.D3-A, D1-A, D2-A, D3-A, D4-A): a subscription made with an integration's key is sent to only while a call of it would be let in now, as its event stream at a keep-alive: the integration active, its user and the linked user enabled, the chain holding read, the installation still the accepted one. A notification only holders of a capability get reaches no subscription and no stream through an integration whose chain lacks it, and the integration lists and removes only its own subscriptions, where it saw the endpoints of the linked user's own browsers.

Key changes:
- internal/push: WebPush.Admit passes over a row it refuses, without counting a failure
- internal/server/push_api.go: the delivery asks stillAdmitted for a row made with an integration's key; the stream and the push hold a capability's notifications to the chain; the list and the removal through an integration keep to its own rows
- Tests: a delivery after each disabling, end and acceptance and after each is undone; the backup notification; the list and the removal through the integration
- Docs: docs/api-v1.md, docs/api-v1-openapi.yaml; a Security fragment

Assisted-by: claude-code:claude-opus-5-5
```

Block 3:

```
fix(security:store): Attaching a request revokes the integration's old keys

AP IntegrationLeftovers v1.0, Block 3 (LinkedRemoval.D5-A, D5-A): approving a request attached to an integration revokes the integration's keys, as a revoke does, so that the new installation collects its key where the collection answered 410 once the old key had been used, the documented case of a lost key among them; and a switched-off integration's old key no longer works again once a request is attached to it.

Key changes:
- internal/store/integrations.go: ApproveIntegration with attach revokes the target's keys in its transaction
- internal/server/ui/i18n: the attach's hint says the old key stops working, in six languages
- Tests: the collection after an attach with the old key used, active and switched off; the old key and its own stream end at the approval
- Docs: docs/api-v1.md, docs/api-v1-openapi.yaml; a Security fragment

Assisted-by: claude-code:claude-opus-5-5
```

## Change History

- v1.0 (2026-11-28): first revision,
  from the owner's "PLAN+ D3-A (push subscriptions made through an integration)
  and D5-A in the same commit" at the completion gate of AP LinkedRemoval,
  retired the same day; LinkedRemoval.D3-A and D5-A taken over; D1 to D6 open.
