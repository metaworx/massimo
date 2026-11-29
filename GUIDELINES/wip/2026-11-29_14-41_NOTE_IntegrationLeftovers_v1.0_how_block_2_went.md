# NOTE IntegrationLeftovers v1.0: how block 2 went

Where Block 2, Delivery, went differently from the plan,
the choices taken in the run, what the two readings changed,
among them every event stream's capabilities fixed at its opening
and a fail-closed path that no test held,
and what verified it.

## What it made

A push subscription made through an integration is sent to only while a call of
it would be let in now, by the check that ends its event stream at a keep-alive,
and only with what that call may read;
the integration lists and removes only its own,
as the owner decided at the completion gate of AP LinkedRemoval
(LinkedRemoval.D3-A) and at this plan's gate (D1-A to D4-A):

- **The delivery asks first** (`push.WebPush.Admit`, the server's `admitPush`):
  for each subscription, with the notification, before it is sent.
  One it refuses is passed over, a line at Debug naming the user,
  the subscription, the kind and the push service's host,
  neither counted a failure nor removed,
  and is sent to again once its call would be let in.
- **Which subscriptions it holds back:**
  one made with a session or key of a user who is no integration's is sent to
  as the store's rule has it.
  One whose key belongs to an integration's user is sent to only while
  `admittedNow` lets in a principal made from the row:
  its key as it is now (`TokenAlive`),
  and for a row naming an identity the row's user, that identity
  (`IntegrationIdentityByID`), the identity's integration and the row's
  installation id (D2-A), at the level of the identity's last call.
  So nothing goes to it while the integration is disabled or its maximum lacks `read`,
  while its own user, the integration's user or the linked user is disabled,
  past its end or of a disabled role,
  once another installation id is accepted,
  or where its identity is a tombstone or acts for another user,
  as a binary before migration 0104 can leave one.
- **One check, not two:**
  `admittedNow` is the keep-alive's check,
  which `stillAdmitted` (the stream's keep-alive,
  a ticket's redemption) now wraps; it gives the principal it lets in,
  `stillActsFor` too, so the delivery's own code only assembles the principal,
  and every decision is the stream's.
- **A row of before:**
  one whose user is not its key's user and that names no identity,
  as an older binary makes through an integration, is never sent to (D1-A).
  A store that cannot be read sends nothing,
  with one Error line from the push part's logger, none while the server stops.
- **The notifications for a capability's holders** (`notifyNeeds`,
  today `server_backup_failed` for `backup.retry`):
  a subscription through an integration gets one only where the principal
  `admittedNow` gives holds it;
  an event stream through an integration (`subscriber.bound`,
  `principal.throughIntegration`) keeps the set its chain holds (`heldNeeds`),
  taken when it opens and again at each keep-alive;
  every other stream gets what its user holds at each delivery, as before.
  The role `integration`'s ceiling holds neither `backup.retry` nor `backup.server`,
  so `server_backup_failed` never goes through an integration (D4-A).
- **The list and the removal** through an integration for one of its users:
  only the rows naming its identity (`pushIdentity`),
  `404` for the others of the user it acts as,
  her own browsers' among them;
  the removal in one statement (D3-A).
  The user's own list and removal are as before.
- **Documents:**
  `docs/api-v1.md` (the kinds' table, Delivery, The subscription,
  Acting for an integration's users),
  `docs/api-v1-openapi.yaml` (`GET` and `DELETE /api/v1/me/push`),
  `docs/store.md` (the table, 0104),
  the package comment of `internal/push`; a Security fragment.
- **One commit,** on `main`:
  "fix(security:server):
  A subscription through an integration is sent to while its chain holds".
  The builder built it on `main` with Block 1 merged;
  it was carried onto `main` with Block 3 by a three-way merge of trees without conflict,
  so its change is the builder's last,
  but for the line numbers that Block 3 moved in `docs/api-v1.md`
  (the drafter's comparison of the two changes).

## Different from the plan

Against the plan's block, item by item; each the owner's to change:

1. **Only a stream through an integration keeps a set of capabilities**
   (the plan: `streamNotification` gives a kind of `notifyNeeds` only to a
   stream whose principal holds its capability;
   from both readers' finding, the coordinating session's choice).
   The first tree fixed every stream's set at its opening,
   though each delivery already asks `userHolds`,
   so a plain user's stream needed the capability it held at its opening too:
   an operator made a manager got no `server_backup_failed` on the stream already open,
   where the base sent it (the server's reader's probe).
   Now only a stream through an integration keeps a set,
   and takes it again at each keep-alive from the principal `admittedNow` gives,
   so that a maximum narrowed while the stream runs takes effect there as at the
   subscription, the two held to the same check;
   every other stream decides at each delivery, as before.
   Tested: `TestCapabilityNotificationOnAStreamOfNoIntegration`,
   an operator made a manager getting the notice on the stream already open,
   which times out with the first tree's stream code;
   the refresh at a keep-alive by a probe alone (For the completion gate, 1).
2. **The store's removal takes the identity**
   (the plan named `listPush` and `deletePush` alone).
   `DeletePushSubscription` takes the identity,
   so a removal through an integration matches its row in one `DELETE`,
   with Block 1's rule of where an identity counts (`pushIdentityCounts`),
   where reading the row and then deleting it would race a new subscription of
   the same endpoint.
   Tested: `TestDeletePushSubscriptionThroughItsIdentity`;
   the two callers in `internal/store/push_test.go` take the new argument.
3. **`current` as on the base**
   (the plan: a row of the caller's key and identity;
   from both readers' mutants, which no test failed).
   After the list's filter, every row a call through an integration lists names
   its identity, so the clause could not be seen;
   the rework dropped it, `viewPush` is the base's again,
   and a comment in `listPush` says why.
4. **The chain for every key whose holder is an integration's user**
   (the plan: a row whose key is an integration's):
   `admitPush` asks it wherever the key's holder belongs to an integration,
   which also takes keys an earlier version gave an integration's users,
   bounded already by `principalFor`.
5. **`admittedNow`** (the plan: `stillAdmitted`):
   `stillAdmitted`'s body, giving the principal it lets in,
   with `stillActsFor` giving the chain's;
   `stillAdmitted` wraps it and behaves as before (the server's reader).
   D4-A asks that principal, the one `actingFor` computes, for the capability.
6. **The fragment reworded**
   (from the tests' reader, the coordinating session's choice):
   the plan's text, "without what they may not read", was not a user's words;
   now one clause: "A push subscription made through an integration gets nothing
   while the integration's calls for that user would be refused."
   It no longer names the integration seeing only its own subscriptions,
   nor the notifications its chain may not read.
7. **Tests beyond the plan's:**
   - `TestPushThroughIntegrationOfAnEndedIdentity`:
     the rows a binary before 0104 leaves, one it gave another user of the same
     integration and one naming a tombstone, never sent to;
   - in `TestPushThroughIntegrationWhileItsCallIsLetIn`,
     a row through an unlinked user of the integration
     and the integration's own user disabled directly (the server's reader's),
     and the linked user's own row expected with her role disabled,
     which a mutant running her own row through the check had survived
     (the tests' reader's);
   - `TestAdmitPushFailsClosed`:
     a store that cannot be read, nothing sent and one Error line;
     a cancelled context, nothing sent and no line (both readers');
   - `deliveredTo`, the helper the new tests use,
     now also in `TestPushSubscriptionEndsWithTheLink`,
     which had a copy of it, and its decode error checked (the tests' reader's).
8. **Documents beyond the plan's:**
   - `docs/store.md`:
     Block 1's "sent to until Block 2" no longer true,
     those rows now passed over at a delivery; the 0104 paragraph:
     a row a binary for 24 to 103 makes through an integration names no identity,
     and this binary never sends to it;
     the table's paragraph;
   - `docs/api-v1.md`:
     "a guest and an integration have no notifications", older than the block,
     now a guest has none and an integration has them where its maximum holds
     `preferences` (the tests' reader);
     Delivery names the key's own user enabled,
     not past its end and of a role not disabled,
     which `principalFor` checks (the server's reader).

## Choices the plan left open

- **The level of a row's principal:**
  the identity's last call's, as the row keeps none.
  Every level holds `read` and no kind of `notifyNeeds` lies inside the ceiling,
  so it decides nothing today (the server's reader).
  The other way: a column for the level.
- **A store that cannot be read** writes one Error line,
  from the push part's logger as every other line of a delivery
  (the tests' reader's should), none while the server stops.
  The other way: silent, as the keep-alive is.
- **`notifyUsers` unchanged:**
  a user whose only subscription is passed over still has the rules run for
  her and gets her own streams.
  The other way: the users filtered by `admitPush`.

## What the readings found

One builder built the block in an exported copy of `main` with Block 1 merged;
two readers read the first tree, one the server and security,
the other the tests, the documents and the message;
the server's reader read the reworked tree again.

Confirmed in the first reading:

- `admitPush` builds the stream's chain field by field:
  the key as it is now, the row's user,
  the identity read fresh (none for a tombstone or a removed user),
  the identity's integration the key's, the row's installation id;
- the split on the key's holder catches every row of another user that names no identity,
  those given another user included:
  `noWayIn` gives an integration's other users no key,
  and an identity counts only where the key is its integration's and the user
  not the key's;
- the rows that must be sent are sent:
  a user's own (session, key, a session made from a key, the settings key),
  and the integration's own while `principalFor` lets it in with `read`;
  only a store error passes them over;
- D1-A to D4-A carried out; on a stream through an integration,
  replay (`since`) uses the same `sees`,
  and a ticket's stream takes the ticket's principal;
- the list, `current` and the removal in one `DELETE` hold,
  and no other route reads the rows;
- the refactor is equivalent, `stillAdmitted` as before;
- Block 3 on `main` does not overlap and agrees with D2-A:
  an attach revokes the old keys, and their rows go with them;
- the Debug line names no endpoint's path and no key;
- every new server test fails on the base for its reason,
  `TestPushThroughIntegrationOfAnEndedIdentity` among them;
  every targeted mutant but three fails its test, and none sleeps;
- no old test weakened; the documents match the code,
  and the message's form matches Blocks 1 and 3.

One must, 1 above.
The shoulds:

- the check failing closed untested (both;
  the tests' reader's mutant letting every row through at a store error passed
  every test): `TestAdmitPushFailsClosed`;
- the Error line's source, the server's where the delivery's lines are the
  push part's (the tests' reader);
- the linked user's own row unchecked with her role disabled (the tests' reader;
  7 above);
- the integration's own user disabled directly,
  and a row through an unlinked identity, held by no test (the server's reader);
- `current`'s identity clause that no test could see (both; 3 above);
- the helper copied and a decode error ignored (the tests' reader);
- the documents' guest and integration, and the key's own user (8 above);
  and the comment of `admittedNow`, whose "one check" held for `read` alone
  while a stream's set was fixed at its opening (the server's reader),
  which 1 settles;
- the fragment (6 above), and the message naming 1 and the rest.

All done in one rework.

The second reading, of the server and security, found no must and two shoulds,
both of which may stay as they are:

- half of `principal.throughIntegration()` can never be true today (Seen and left);
- the keep-alive's refresh has no test in the tree (For the completion gate, 1).

No further round; the tests' reader did not read the rework.

Confirmed in the second reading:

- the must settled for every kind of stream:
  a plain user's or a key's stream is not bound,
  its `sees` the base's, each delivery's `userHolds` deciding;
  the integration's own stream without the header is bound,
  as `integrationPrincipal` sets its integration;
  a ticket's stream is bound exactly where the ticket's caller came through an
  integration;
  a resumed stream calls `since` with the same subscriber under `subsMu`;
- the refresh cannot race a delivery:
  `admittedNow` is read outside the lock,
  the set written under `rt.subsMu` by the stream's goroutine alone,
  and read under the same lock by `publishLocked` and `since`;
- `TestCapabilityNotificationOnAStreamOfNoIntegration` fails where every stream
  is bound and waits on the stream;
  where no stream is bound, the probe and
  `TestCapabilityNotificationNotThroughIntegration` fail;
- `TestAdmitPushFailsClosed` fails for each of three mutants:
  the store error letting the row through,
  the guard of the server's stop removed (two Error lines),
  and the line logged with the server's source;
- `viewPush` is the base's word for word, and `listPush`'s comment is right;
- the comments of `admittedNow`, `streamNotification`, `notifyNeeds`,
  `heldNeeds` and `subscriber.bound`,
  and the sentences of `docs/api-v1.md` the rework changed,
  say what the code does.

## Seen and left

- **Half of `principal.throughIntegration()`,** its user an integration's
  where the principal names no integration, can never be true today:
  every events request goes through `integrationPrincipal`,
  which sets the integration for its own user and a session made from its key,
  and `noWayIn` gives its other users no key; cutting it fails no test.
  It stays as a guard, the coordinating session's word (the server's second reading).
- **A user whose role is disabled still gets her own subscription's notices:**
  the store's rule reads no role; older than the block,
  and the test now holds it as it is; the coordinating session's word.
- **A link that ends between the check and the send**
  lets one notification through, within milliseconds; the builder's word.
- **A delivery just before a keep-alive's refresh** uses the stream's old set,
  for at most one keep-alive (30 s), the window in which a stream ends;
  a ticket's stream starts from the set of the ticket's own principal,
  which the first keep-alive replaces; no kind is affected today;
  the server's reader's word.
- **No push test sets the end of the integration's user or the linked user,**
  which the documents name:
  the tests' reader named it among what it did not check,
  and the rework did not take it up; the check is the stream's (`admittedNow`),
  where an end passed is refused as a disabling is (`actingFor`):
  left, the coordinating session's word.
- **The three `reflow.sh` warnings of `docs/api-v1.md`** are the base's.
  Nothing to do.
- **The builder's first UI run of the notifications' tests** selected none,
  its paths given from the repository's top where the runner reads them from
  `tools/ui-test/`, and was run again with the files' names.

## For the completion gate

1. **The refresh of an integration stream's set at a keep-alive** is shown by a
   probe alone:
   it writes the package's `notifyNeeds` map, which races the parallel tests,
   and no kind of today lies inside the ceiling.
   The probe put `update` behind `setpoint`,
   narrowed the integration's maximum while the stream ran,
   and the second `update` was held back on the tree
   and arrived with the refresh cut (the builder; the server's second reading,
   passing on the tree and failing with the refresh cut).
2. **A maximum with `read` but without `preferences`** keeps the deliveries,
   while the integration's `GET` and `DELETE` of `/api/v1/me/push` answer `403`:
   the plan's "holding `read`";
   the linked user can still remove the row (the server's reader).
3. **What a user notices:**
   a push subscription made through an integration gets nothing while the
   integration's calls for that user would be refused:
   the integration switched off, its maximum without `read`,
   its own user, the integration's user or the linked user disabled,
   past its end or of a disabled role, another installation accepted;
   it is not removed, and is sent to again once the cause is undone.
   One an earlier version made through an integration for one of its users,
   which names nobody, is never sent to.
   `server_backup_failed` reaches no subscription and no event stream through an
   integration.
   The integration lists and removes only the subscriptions made through it;
   the linked user still lists and removes every one of hers.

## What verified it

- **The builder, on the first tree:**
  the new server tests seen failing on the base for their reasons
  (`TestPushThroughIntegrationWhileItsCallIsLetIn` in each step and its undo,
  `TestCapabilityNotificationNotThroughIntegration` on the push and the stream,
  `TestPushThroughIntegrationSeesItsOwn`), the others by mutants:
  the delivery's check cut, `Admit` ignored, the store's removal by two,
  and the D1-A check, D4-A's push and stream checks,
  D3-A's filter and the removal without the identity, each cut; `make ui`,
  `gofmt -l .` printing nothing, `go vet` for linux, windows and darwin,
  each exit 0; `go test -count=1 ./...`, 41 packages,
  before the last edits of prose, and on the last tree `internal/server`,
  `internal/store`, `internal/push`, `internal/notify`, `internal/serve`,
  `internal/serverbackup`, `cmd/massimo` and `tools/identifiers`, each exit 0;
  the race run at `MASSIMO_TEST_SCALE=2`, alone, 454 s for `internal/server`,
  305 s for `internal/store`, 1 s for `internal/notify`; `make cross`,
  `dist/` removed after; `reflow.sh --check`,
  0 errors on both documents and the fragment;
  `commit-msg.sh` and `changelog.sh check --staged --strict` in a scratch clone
  at the base, 0; `GUIDELINES/shared/tools/check` there, eleven of twelve clean,
  the documents' check unable to run without the shared guidelines;
  the UI tests of `test_notifications.py` and `test_parts_guard.py` in all four cases,
  104 passed;
  the whole UI suite in 1100-en, 963 passed in 14:47.
- **The server's reader, on the first tree:**
  on the block applied to an export of `main`,
  the probe of an operator made a manager on an open stream,
  on the base and on the tree;
  probes of the integration's own user disabled directly and of the key's own
  user's checks; seven mutants, each failing the test named for it (D1-A, D2-A,
  the acts-as check, the push's needs, `heldNeeds`, the list's filter,
  the removal's identity); `make ui`, `gofmt`,
  `go vet` (linux) on the three packages, clean;
  `go test -count=1` of `internal/server`, `internal/store`, `internal/push`,
  `internal/notify`, `internal/serve` and `cmd/massimo`, passing;
  `-race -count=2` of the new, stream and attach tests.
- **The tests' reader, on the first tree:**
  the new server test file in an export of the base,
  all four of its tests failing for their reasons; mutants of the push (three),
  of the store (two) and of the server (twelve),
  each failing its test but three of the server's:
  the store error letting rows through,
  the linked user's own row through the check,
  and `current` without the identity clause;
  the new server and push tests under `-race -count=5`,
  the store's under `-count=3`; `make ui`;
  `go test -count=1` of `internal/server`, `internal/push`, `internal/notify`,
  `internal/serve`, `cmd/massimo` and `tools/identifiers`, each exit 0; `gofmt`,
  `go vet` for three platforms on the three packages and `git diff --check`,
  clean; `reflow.sh`: three warnings on `docs/api-v1.md` as on the base,
  none on `docs/store.md`, one on the fragment; `commit-msg.sh`,
  0 errors and 0 warnings,
  and `changelog.sh check --staged --strict` in a clone at the base, passing.
- **The builder, after the rework:**
  each new or changed test seen failing without its change:
  `TestCapabilityNotificationOnAStreamOfNoIntegration` timing out with the first
  tree's stream code;
  `TestAdmitPushFailsClosed` with the store error letting rows through,
  without the stop's guard and with the server's logger;
  the linked user's own row with the tests' reader's mutant;
  the two new steps with the delivery's check cut;
  the probe of the refresh (For the completion gate, 1); `make ui`,
  `gofmt -l .`, `go vet` for linux, windows and darwin,
  `go test -count=1 ./...` (41 packages) and `make cross`, each exit 0;
  the race run alone, 348 s for `internal/server`, 222 s for `internal/store`;
  `reflow.sh --check`, 0 errors,
  `docs/store.md` and the fragment without a warning;
  `commit-msg.sh` and `changelog.sh check --staged --strict` in a scratch clone
  at the base, 0; the UI tests of the two files in all four cases, 104 passed;
  the whole UI suite in 1100-en, 963 passed in 17:46.
- **The server's reader, on the reworked tree:**
  on the block applied to an export of `main` with Block 3,
  `make ui`,
  `gofmt` printing nothing and `go vet` of `internal/server` for linux,
  windows and darwin, clean; `go test -count=1` of `internal/server`,
  `internal/push`, `internal/store`, `internal/notify` and `internal/serve`,
  passing; `-race -count=3` of the stream, capability,
  fail-closed and integration push tests with the builder's probe;
  seven mutants of the reworked tree.
- **The coordinating session:**
  in a clone with the commit, `commit-msg.sh`, 0 errors and 0 warnings,
  `changelog.sh check --staged --strict`, the change carrying its bullet,
  and `GUIDELINES/shared/tools/check` over the range,
  twelve checks all well;
  on the combined tree, Blocks 1, 2 and 3,
  go test of `internal/store`, `internal/server`, `internal/serverbackup`,
  `internal/push`, `internal/notify` and `cmd/massimo`: each ok, exit 0;
  the whole UI suite in 1100-en: 964 passed, exit 0.
- **Not run:**
  the whole `go test ./...` on the committed tree,
  which is the pull request's CI;
  the race run of `internal/notify` on the reworked tree.
