# NOTE IntegrationLeftovers v1.0: how block 1 went

Where Block 1, Records, went differently from the plan,
the choices taken in the run, what the two readings changed,
among them a restore that brought back a subscription whose link had ended
and a key's own subscription lost in a rollback window,
and what verified it.

## What it made

A push subscription made through an integration for one of its users names the
identity it was made through and the installation id of its call,
and the end of that link removes it,
as the owner decided at the completion gate of AP LinkedRemoval
(LinkedRemoval.D3-A) and at this plan's gate (D1-A, D2-A):

- **Migration 0104,** still the next free number on `main`, `min_reader` 24:
  `push_subscriptions.identity_id`, with its own foreign key to
  `user_identities` (`ON DELETE CASCADE`) and a plain index,
  and `push_subscriptions.instance_id`, defaulted to `''`;
  it removes the rows of before whose user is not their key's user,
  those made through an integration for one of its users,
  which name no identity (D1-A).
  Its down part drops the index and both columns, taking the file back to 103,
  and SQLite drops the column's foreign key with it; `store.sql` made again.
- **The write:**
  `addPush` gives the store the principal's identity and installation id;
  `AddPushSubscription` writes both on a new row and on a known endpoint's row,
  none for a caller through no integration,
  in one transaction that first refuses an identity no longer acting as the
  row's user (`ErrPushLinkEnded`),
  which the route answers `403` with `push_link_ended`.
- **Where the identity counts** (`pushIdentityCounts`):
  only while the row's key is a key of the identity's integration and the row's
  user is not the key's own; elsewhere every read gives 0 and `""`,
  as for a row a binary before 0104 gave another caller,
  its maker's columns left on it.
- **The ends of a link,** each in the transaction that ends it:
  the integration user's removal (`DeleteUser`),
  an unlink or a link to another user (`LinkIntegrationUser`,
  the same link keeping its rows), an identity left acting for nobody,
  removed at its user's next call (`IntegrationUser`);
  and a restore of users and sign-in or of the integrations,
  which removes every such row whose identity no longer acts for its user,
  counted with the rows it removes.
- **What stays:**
  a user's own rows, the integration's own rows and another identity's rows.
  Nothing reads the installation id yet,
  and nothing holds a row back while its link stands: that is Block 2's.
- **One commit,** on `main`:
  "fix(security:store):
  A push subscription made through an integration ends with its link".
  The builder built it on `main` with the plan's gate-decisions NOTE;
  it was carried onto `main`'s head, which had changed only plans in
  `GUIDELINES/wip/` since,
  so outside `GUIDELINES/` the committed tree is the builder's last
  (the drafter's comparison of the two trees).

## Different from the plan

Against the plan's block, item by item; each the owner's to change:

1. **Where an identity counts** also asks that the row's user is not the key's
   own (from the store's reader's must).
   As the plan wrote the rule,
   a row a binary before 0104 gave the integration's own key,
   its maker's columns left on it, still named the identity,
   and the same link kept,
   the integration user's removal or its next call's removal of the identity
   deleted the key's own subscription.
   Every row made through an integration for one of its users differs from its
   key's user, and an integration's users hold no keys of their own.
   Tested: two such rows, one through each identity,
   read 0 and `""` and stay through each end.
   `docs/store.md` says what holds for a row so given to another user of the
   same integration: it keeps its maker's identity,
   and is sent to until Block 2's delivery reads the chain,
   or until a restore removes it.
2. **A restore removes the subscriptions whose link has ended**
   (from both readers' musts; the plan had the restore follow `identity_id` by
   its foreign key and change only where a restore test failed).
   A restore of users and sign-in alone,
   from a backup taken before the integration's user was removed or unlinked,
   gave the row back to the linked user naming that identity,
   and it was sent to again; a restore of the integrations alone,
   from a backup in which the identity was unlinked, left the row.
   The restore's repair now removes,
   where users or the integrations are restored,
   every such row whose identity is no longer live or no longer acts as the
   row's user (`removeEndedLinkPush`),
   counted with the rows removed from `push_subscriptions`;
   the coordinating session's choice of the two ways the tests' reader offered
   (Choices).
   The restore reads its references from `PRAGMA foreign_key_list`,
   so it carries the identity by the column's foreign key without code,
   as the plan expected.
   Tested for the three cases, with the rows that must stay:
   the user's own, another identity's,
   and the two of the integration's own key (from the second reading).
3. **The write in one transaction** (from the store's reader's should):
   `addPush` read the principal and then wrote,
   so a link that ended between the two left a row for the user it no longer
   acted as.
   `AddPushSubscription` now reads the identity in the transaction that writes
   the row and refuses one no longer live or acting as the row's user,
   writing nothing and leaving a known endpoint's row as it was.
   The route answers it `403` with a new code, `push_link_ended` (Choices):
   its declaration, its row in the table of codes of `docs/api-v1.md`,
   and `err.push_link_ended` in all six `ui/i18n/<lang>.json`
   (FR/IT/NL/PL machine-translated).
4. **D1-A tested on a released store** beside the plan's file at 103:
   the block's brief asked for a store as a released version left it,
   and the newest release's dump, of v0.16.0-alpha.1, is at schema 21 and holds
   no push subscription.
   The test writes that release's rows in schema 21's model (the users,
   the integration, its identities with their own user,
   the linked identity acting as the linked user,
   the subscriptions with the integration's key) and lets every migration run up
   to 104;
   the tests' reader checked them against what that release's code wrote.
5. **Tests not the block's own:**
   `TestServerBackupsMigration` migrated to the newest version and checked for
   103, so any later migration broke it:
   it migrates to 103 alone and checks what it did,
   the trap the kit's comment names for `TestTokenMakerMigration`;
   the kit's `additiveMigration` counted only the rows of `tokens` after the
   down part, and now compares every table's rows (`tableRows`),
   the plan's "every row kept", `docs/testing.md` to match,
   0101's and 0102's tests still passing; and `pushService`,
   taken verbatim out of `TestNotificationDelivered` into a helper of
   `push_api_test.go`, which the new server test uses too.
6. **Documents beyond the plan's:**
   in `docs/store.md`, the rule for an additive migration,
   which may also remove rows that no reader in its range needs,
   its paragraph saying why (from both readers),
   the note that `TestMigratesReleasedStores`' "no table loses a row" holds
   since no release's dump holds such a row,
   the restore's step in "Restore by scope",
   and what stays for Block 2 beside the link's ends;
   in `docs/api-v1.md`, the refusal and its code;
   `docs/testing.md` (5).

## Choices the plan left open

- **A plain index** on `identity_id`, as the table's others are.
  The other way: a partial one, for the rows naming an identity.
- **`DeleteIdentity`** (a provider's identities only, reached from the API)
  removes no subscription, as a provider's identity never counts.
  The other way: a guard there.
- **A new code, `push_link_ended`,** for the refused write.
  The other way: `user_disabled`, whose words would mislead.
- **The restore's sweep** (within 2, the coordinating session's choice): once,
  after the repair of foreign keys,
  whenever users or the integrations are restored, in a dry run too,
  its rows reported as removed.
  The other way, the tests' reader's second:
  Block 2's delivery as the guard, named in a NOTE, and the test in Block 2.

## What the readings found

One builder built the block in an exported copy of `main`;
two readers read the first tree, one the store, the migration and security,
the other the tests, the documents and the message;
the store's reader read the reworked tree again.

Confirmed in the first reading:

- the migration removes exactly the rows whose user is not their key's user,
  since every other principal is its key's user,
  and no row whose key is missing;
- `min_reader` 24 and its argument match the rules, and 0104 is the next number;
- the down part holds: the kit's walk back to 103, every table's rows kept,
  `TestReleasedStoresDownAgain`, which runs it on the way to 21,
  and `TestStoreSQL`;
- binaries for 26 and 100 open the file and leave NULL and `''`;
- a backup made before 0104 is migrated in the catalogue's copy first,
  so 0104's removal runs there;
- the counting rule is the same in the reads and in the removals,
  and a provider's identity never counts;
- the three removals run inside their transactions,
  in the right order against the identity's tombstone;
- the identity and the installation come from the principal,
  never from the body, and appear in no view and no log; no new route;
- every new test fails for its reason:
  the server test on the base, its identity check alone taken out,
  and the store's tests by eight mutants of the tree, one revert each;
- the hand-written schema-21 rows match what that release wrote;
- the changes to tests not the block's own are needed,
  and the kit's is stronger.

Two musts, 1 and 2 above.
The shoulds:

- the write racing a link's end (3 above), from the store's reader;
- the rule for an additive migration, from both (6 above);
- what stays for Block 2: a row naming an identity that a binary before 0104
  made a tombstone at a removal, which no next call takes,
  now in `docs/store.md` beside the link's ends;
- a restore of one scope alone, untested, from the store's reader (2 above);
- the message: "for one of its users" after the rows of before,
  and `pushService` named;
- the comments: `removeLinkPush`'s in plain words,
  three paragraphs rewrapped.

All done in one rework.

The second reading, of the store and security, found no must and two shoulds:

- the sweep's guard, the counting rule in its removal, failed no test when cut,
  and with it cut a restore of users removed the integration's own key's row
  with a stale identity;
  and `docs/store.md` said that a row given to another user of the same
  integration is sent to until Block 2, which a restore now removes too;
- the route's `push_link_ended` had no test beyond the code's declaration,
  its six texts and its row.

The builder, in a last round,
added the two rows of the integration's own key to those the restore test keeps,
`TestPushLinkEndedRefusal` (`addPush` with the principal of a call for the
linked user, the integration's user unlinked once it was made:
`403` `push_link_ended`, nothing written), and the sentence in `docs/store.md`.
No reader read that round, and the tests' reader did not read the rework.

Confirmed in the second reading:
the counting rule settled for every row made through an integration;
the sweep removing exactly what it should,
seven rows kept through a restore of each scope from an unchanged backup;
the write and its check atomic,
the store opening with an immediate lock on one connection;
and every caller it must let through let through:
a user's own, the key's own, an unlinked user's own user, the system identity,
and the same endpoint again through the same link.

## Seen and left

- **Two kinds of row are sent to until Block 2,** both left by a binary before
  0104: one that another user of the same integration took,
  keeping its maker's identity,
  and one naming an identity that such a binary made a tombstone,
  which no next call takes.
  A restore of users or the integrations removes both;
  documented in `docs/store.md`, Block 2's (For the completion gate, 1).
- **The sweep removes a row a binary before 0104 gave another user of the same
  integration:**
  never sent to under D1-A anyway, so nothing is lost;
  the store's reader's word.
- **Block 1 alone holds nothing back while a link stands:**
  a disabled integration, user or role, a maximum without `read`,
  another installation accepted, as the plan has it: Block 2's.
- **The fragment** does not say that the update removes the older rows
  (the tests' reader): it is the plan's text, and D1-A's rows are few;
  the owner's to change.
- **The fragment's one `reflow.sh` warning,**
  the 90-column "would fit" of a 73-column wrap, as other fragments carry;
  the three warnings of `docs/api-v1.md` are the base's.
  Nothing to do.

## For the completion gate

1. **What Block 2 can rely on,** in the second reading's words:
   - `IdentityID` and `InstanceID`, from every read,
     the delivery's `PushSubscriptions(ctx, 0)` among them,
     are set only where the row's key is its identity's integration's and its
     user is not the key's;
   - every row this binary writes through an integration names an identity that
     is live and acts as its user at the commit;
   - every end of a link this binary makes removes its rows in that transaction:
     `DeleteUser`, `LinkIntegrationUser`,
     `IntegrationUser`'s removal of an identity left acting for nobody,
     and a restore of users or the integrations;
   - `pushIdentityActs` is the condition, ready, of an identity live and acting
     as the row's user.

   **What it must still refuse:**
   - the rows a binary before 0104 left:
     a user not the key's user with no identity,
     an identity acting for another user, an identity that is a tombstone;
   - everything that is no end of a link: a user or a role disabled,
     the integration off, a maximum without `read`,
     another installation id (`instance_id`).

   It reads the key itself (`TokenAlive`, then `IntegrationOfUser`)
   and the identity's state, user and level (`IntegrationIdentityByID`);
   the row keeps no level of the call.
2. **The `403` `push_link_ended`** is tested in the store
   (`TestPushSubscriptionRefusedOnceItsLinkEnded`)
   and at the route by `TestPushLinkEndedRefusal` alone,
   which calls `addPush` with a principal made before the unlink:
   no test of the race through the API beyond it,
   since the routes cannot bring it about.
3. **A downgrade through `massimo store downgrade` itself** was not run:
   only the down part, which the kit's walk back to 103,
   `TestReleasedStoresDownAgain` and `internal/serverbackup`'s
   `TestRestoreSchemas` run.
4. **What a user notices:**
   a push subscription made through an integration for one of its users stops
   at once when that link ends,
   at the integration user's removal, an unlink or a link to someone else:
   the linked user's list no longer shows it, and it is no longer sent to.
   The update removes those made before it, which name nobody,
   and the integration's next subscription of its endpoint makes one again.
   A link that ends while a subscription is made answers `403` with
   `push_link_ended`.

## What verified it

- **The builder, on the first tree:**
  each new test seen failing for its reason by undoing the matching part of the
  change: the migration's without its removal,
  the additive one without the counting rule and with a down part that loses a
  row, the columns' without the write,
  the ends of a link without each removal and without the counting rule,
  the restore's without the foreign key,
  the server's without `addPush`'s identity and without the store's removals;
  `make ui`, `gofmt -l .` printing nothing, `go vet` for linux,
  windows and darwin,
  `MASSIMO_ENV_FILE=/dev/null go test -count=1` of `internal/store`,
  `internal/server`, `internal/push`, `internal/serve`, `internal/serverbackup`,
  `internal/testkit/storekit`, `cmd/massimo` and `tools/identifiers`,
  the race run of `internal/store` and `internal/server` at
  `MASSIMO_TEST_SCALE=2`, alone, and `make cross`, each exit 0;
  `reflow.sh --check`, 0 errors on the three documents;
  `commit-msg.sh` and `changelog.sh check --staged --strict` in a scratch clone
  at the base, 0; `GUIDELINES/shared/tools/check` there, eleven of twelve clean,
  the documents' check unable to run in a clone without the shared guidelines;
  the whole UI suite in 1100-en, 963 passed in 18:20.
- **The store's reader, on the first tree:**
  probes of the key's own subscription lost in the rollback window,
  of a restore of each scope alone and of the write racing a link's end;
  mutations of the counting rule in the removals and in the reads,
  each failing two tests;
  `make ui`; `go test` of the whole of `internal/store` and of
  `internal/server` for the push, notifications, links, integrations,
  calls on behalf and streams, passing;
  `gofmt` and `go vet` clean.
- **The tests' reader, on the first tree:**
  a probe of a restore of users alone after a removal and after an unlink;
  the server test on the base, failing in all three subtests for its reason;
  eight mutants, each failing where its comment says;
  the new tests under `-race -count=3`;
  `internal/store`, `internal/server`, `internal/push`, `internal/serverbackup`,
  `cmd/massimo` and `tools/identifiers` whole, passing;
  `gofmt` and `go vet` for three platforms and `git diff --check`, clean;
  `reflow.sh`: no warning on `docs/store.md` and `docs/testing.md`,
  three on `docs/api-v1.md` as on the base, one on the fragment;
  `commit-msg.sh` and `changelog.sh check --staged --strict` in a clone at the
  base with the tree staged, passing.
- **The builder, after the rework:**
  each new or changed test seen failing without its change:
  without the counting rule's new clause (the row reading an identity),
  without the sweep (all three restores,
  the row back and nothing reported removed), without the write's check;
  the same checks as on the first tree, each exit 0,
  the race run alone taking 259 s for `internal/store` and 343 s for
  `internal/server`; `reflow.sh --check`, 0 errors on the three documents;
  `commit-msg.sh` and `changelog.sh check --staged --strict` in a scratch clone
  at the base, 0; the whole UI suite in 1100-en, 963 passed in 17:34.
- **The store's reader, on the reworked tree:**
  probes of the sweep and of the write's callers;
  four mutations, among them the sweep's guard, which failed no test;
  `make ui`; `go test` of the whole of `internal/store`,
  of `internal/serverbackup`, and of `internal/server` for the push,
  notifications, links, integrations, calls on behalf, streams, codes,
  texts and the UI;
  `gofmt` and `go vet` (linux) on both packages; all passing.
- **The builder, in the last round:**
  the two tests and the sentence above, each test seen failing without its
  change (the restore test's three cases without the sweep's guard,
  the refusal with a `500` without the route's mapping); all its checks exit 0,
  the race run alone (190 s for `internal/store`, 334 s for `internal/server`)
  and `make cross` among them;
  no UI suite, no page having changed in that round.
- **The coordinating session:**
  in a clone with the commit, `commit-msg.sh`, 0 errors and 0 warnings,
  `changelog.sh check --staged --strict`, the change carrying its bullet,
  and `GUIDELINES/shared/tools/check` over the range,
  twelve checks all well;
  on the committed tree, go test of `internal/store`, `internal/server`,
  `internal/serverbackup`, `internal/push` and `cmd/massimo`: each ok, exit 0.
- **Not run:**
  the whole `go test ./...` on the committed tree,
  which is the pull request's CI;
  `massimo store downgrade` itself (For the completion gate, 3).
