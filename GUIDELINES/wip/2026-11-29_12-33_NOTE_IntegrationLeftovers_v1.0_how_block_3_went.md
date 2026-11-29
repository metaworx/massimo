# NOTE IntegrationLeftovers v1.0: how block 3 went

Where Block 3, Attach, went differently from the plan,
the choices taken in the run, what the two readings changed,
among them a collection racing the approval and a page that widened the
maximum at an attach, and what verified it.

## What it made

Approving a request attached to an integration revokes the integration's keys
in the approval's transaction, before the integration is active again,
as the owner decided at the completion gate of AP LinkedRemoval
(LinkedRemoval.D5-A) and at this plan's gate (D5-A):

- **The approval** (`ApproveIntegration` with `attach`):
  after the target's check, `revokeTokensOf` revokes every token of the
  integration's own user not revoked yet, each through `revokeToken`,
  with the sessions made from it, the keys it made and its push subscriptions;
  one revoked already with an earlier one is passed over.
  The ids are read in the transaction (`liveTokensOf`),
  as the store's one connection is the transaction's.
  An approval that fails undoes the revoke with the rest,
  and a refused attach, its target pending or merged, revokes nothing.
- **The collection** after an attach answers a key as for a new integration:
  again while it is unused, the first revoked, `410` once it is used,
  where it answered `410` once the old key had been used,
  the documented case of a lost key among them.
  Its guard is unchanged; its comment says that it holds for the keys a
  request's collections make.
- **The old key** answers `401` from the approval on,
  with the installation's header and without,
  from the old installation and the new;
  a stream ticket it took before is refused;
  its streams end at the next keep-alive, its own without the header too,
  where that one went on;
  and a switched-off integration's old key no longer works again once a request
  is attached to it.
- **The collection in one transaction,** its code checked and its key made,
  and **`RevokeIntegration`** revoking in the transaction that disables the
  integration (Different from the plan, 1 and 2).
- **The page** (`Integrations.tsx`): the maximum's switches show the maximum of
  the integration a request is registered as,
  and are sent with an attach only where they were changed (3).
- **The attach's hint** in all six `ui/i18n/<lang>.json` now ends "its old key
  stops working" (FR/IT/NL/PL machine-translated,
  marked by the file's note as before).
- **Documents:**
  `docs/api-v1.md` (Integrations, steps 2 and 3,
  the old installation's streams),
  `docs/api-v1-openapi.yaml` (`POST …/approve`),
  `docs/ui.md` (the request's panel); two Security fragments (4).
- **One commit,** on `main`:
  "fix(security:store): Attaching a request revokes the integration's old keys".
  The builder built it on `main` with the plan's gate-decisions NOTE,
  before Block 1;
  it was carried onto `main` with Block 1 by a three-way merge of trees without
  conflict, so its change is the builder's last,
  but for the line numbers that Block 1 moved in `docs/api-v1.md` and the i18n
  files (the drafter's comparison of the two changes).

## Different from the plan

Against the plan's block, item by item; each the owner's to change:

1. **The collection in one transaction**
   (the plan: `CollectIntegrationKey` unchanged;
   from the store's reader's should, the coordinating session's choice).
   The code's check, the keys' listing and the insert were separate statements:
   the old installation collecting again at the moment of the approval could
   read its code before the approval committed and insert a live key after the
   revoke, keeping a working key,
   and once that key was used the new installation's collection answered `410`
   again.
   Now the check, the revoke of an unused earlier key and the new key are one
   transaction, which the store's one connection orders against the approval:
   an attach approved meanwhile comes before the check,
   which then refuses the code it replaced, or after the key,
   which it then revokes.
   For the insert, `addTokenHash`'s checks and insert are now `insertToken`
   (`internal/store/tokens.go`), which writes to the database or a transaction;
   `addTokenHash` calls it as before.
   Tested: `TestCollectionRacingAnAttach`,
   the approval started from the store's clock,
   which the collection reads after the check of the code.
2. **`RevokeIntegration` through the same revoke**
   (from both readers' shoulds, the coordinating session's choice;
   the plan did not name it).
   It disabled the integration in one transaction and then revoked its keys one
   by one, each in its own;
   now `setIntegration` runs `revokeTokensOf` in the transaction that disables
   it, so that a failed revoke undoes the state change too.
   Behaviour unchanged otherwise:
   it revokes every token of the user not revoked yet,
   where it revoked the live keys and alive sessions `Tokens` listed,
   and the only rows more are expired sessions, given their tombstone.
   `SetIntegration` is `setIntegration` without the callback;
   the existing tests hold both.
3. **The page's switches follow the attach target's maximum**
   (from the tests' reader's finding that the page widened the maximum,
   older than the block but against the hint the block extends,
   and from the store's reader's second reading;
   the coordinating session's choice).
   The switches started at the role's ceiling whatever was chosen,
   and Approve always sent them as `max_caps`, which replaces the maximum,
   so an attach from the page widened a restricted integration's maximum,
   to every capability by default.
   Now choosing what the request was registered as sets the switches to that
   integration's maximum, and a new integration sets them all on;
   the maximum is a draft of the chosen integration's stored maximum
   (`useDraft`),
   which follows it when the list is read again until a switch is changed,
   with **Meanwhile** shown as the integration's own form shows it;
   and Approve sends `max_caps` with an attach only where the switches were
   changed, for a new integration always.
   So the approval keeps the integration's maximum as it is stored then.
   The rework's first way, the switches copied at the choice and always sent,
   wrote back a maximum another session changed meanwhile (the second reading),
   which the draft settles.
   `docs/ui.md` says so.
   Tested: `test_an_attach_keeps_the_maximum` (`tools/ui-test/test_integrations.py`),
   against the stubs, so that nothing is registered:
   the switches showing the target's maximum, all on for a new integration;
   Approve with them untouched sending the attach alone,
   again after the stored maximum changed and the list was read;
   one switch changed, the switches sent.
   Seen failing on the page before (every switch on)
   and on the rework's page (a maximum sent untouched).
4. **A second Security fragment,**
   `CHANGELOG.d/Security/claude-integrationleftovers-attach-maximum.md`,
   for the page's maximum:
   "On the page, a request approved as an integration registered before keeps
   that integration's maximum instead of every capability."
   The builder's offer, kept by the coordinating session.
5. **The plan's fragment reworded** (from the tests' reader):
   the plan's text was three clauses,
   and the "it" of "where it answered 410", the collection, was never named;
   now one clause: "Attaching a new installation to an integration revokes the
   old installation's keys, so that the new one collects its key."
6. **Tests beyond the plan's:**
   - in `TestAttachRevokesTheOldKeys`, a key never used,
     revoked at the approval itself (`TokenAlive` false),
     which D5-A asks and no test held:
     a revoke of the used keys alone passed every test (the tests' reader's
     mutation);
     and the switched-off integration's key refused before the attach;
   - `TestAttachUndoneWhenTheApprovalFails`,
     from the store's reader's probe:
     a trigger aborts the approval after the revoke,
     and the old key, its push subscription and the installation id stay;
     the next approval goes through;
   - in `TestAttachCollectsWhereTheOldKeyWasUsed`,
     beside what the plan names: a stream ticket the old key took refused,
     the integration's user held by its id before and after where it existed,
     and the new key's user the integration's own;
   - in `TestStreamEndsAtAnAttach`,
     beside the change D5-A makes true (both streams of the old key end,
     its calls `401` with and without the header,
     where one was `403` `instance_pending`): the owner's stream as the control,
     three keep-alives after those ends.
7. **Documents beyond the plan's:**
   `docs/ui.md` (3); and in `docs/api-v1.md`, step 2, that `max_caps`,
   where given, replaces the attached integration's maximum.

## Choices the plan left open

- **Every token of the integration's own user** revoked at the attach,
  sessions included, read in the transaction,
  one revoked already as an earlier one's session or heir passed over.
  The other way: its API keys alone, as the collection lists them;
  the same today, as an integration's own user can have no session.
- **The race shown by a test,**
  through the store's clock hook and the pool's wait count, with no sleep.
  The other way, the rework's second: saying why no test can show it.
- **The failed approval made by a SQLite trigger** that aborts the request's
  `merged_into` update, the store's reader's probe made a test.
  The other way: a hook in the store's code, which exists for a test alone.
- **`insertToken` takes the rule read before,**
  since the rule reads through the database,
  and a token without a maker the zero rule, which it never reads.
  The other way: the rule read in the transaction.
- **The draft of the stored maximum, with Meanwhile,**
  as the integration's own form has it.
  The other way, the tests' reader's second: the hint and the documents saying
  that the switches set the maximum.
- **No test of the hint's text:**
  a text alone cannot be seen failing first,
  and `test_parts_guard.py` draws the request panel with the hint.
  The other way: a check of its text in six languages.

## What the readings found

One builder built the block in an exported copy of `main` with the plan's
gate-decisions NOTE; two readers read the first tree,
one the store and security,
the other the tests, the documents, the page's texts and the message;
the store's reader read the reworked tree again.

Confirmed in the first reading:

- after an approval with attach no key, ticket, stream or push subscription of
  the old installation lets anything in:
  the key `401` with and without the header and from the new installation,
  a ticket it took refused, its redemption asking `stillAdmitted`,
  its own stream ended at a keep-alive, and no token cache in the server;
  a subscription made through the integration for a linked user removed,
  that user's own kept and delivered;
- the old request's code collects nothing afterwards;
- the new installation collects as a new one does,
  and its key acts as the integration's kept user;
- a refused attach, its target pending or merged, revokes nothing,
  and an attach after a revoke finds no key, as before;
- `revokeTokensOf` runs in the approval's transaction,
  after the target's check and before the integration is active,
  through the transaction alone, so no deadlock on the one connection,
  its rows closed before the writes;
- the integration's users and its system user hold no tokens (`noWayIn`),
  so the revoke touches the own user's alone;
- who may attach: a holder of the capability `integrations`,
  as for `DELETE`, which already revokes;
  no integration can, `integrations` not being within its ceiling;
- the new tests fail on the base for the reasons they name,
  wait on signals, and pass under `-race -count=15`;
- `TestStreamEndsAtAnAttach` changed only as D5-A makes true;
- the hint means the same in six languages,
  and the documents and the OpenAPI description match the code.

No must.
The shoulds, all done in one rework:

- the collection racing the approval (1 above), from the store's reader;
- the page widening the maximum (3 above), from the tests' reader;
- a failed approval rolling the revoke back, untested (6 above),
  from the store's reader's probe;
- one revoke for an integration's keys (2 above), from both,
  and the comment of `revokeTokensOf` naming a session revoked with its key
  beside the heirs;
- a key never used (6 above), from the tests' reader's mutation;
- the tests' precision (6 above): the user's id,
  the key refused while switched off;
- the words: the fragment (5 above), and the message,
  which said the old key's own stream ends at the approval,
  where the documents say at its next keep-alive.

The second reading, of the store and security, found no must and two shoulds:

- the page copied the maximum when the panel was drawn or the choice changed
  and sent it with every attach,
  so a maximum another session changed meanwhile was written back,
  which can widen it (3 above);
- `addToken`'s comment still named the integration's own key,
  which only the tests make through it now.

The builder, in a last round, made the maximum a draft sent only where changed,
with the UI test's further checks, `docs/ui.md` to match, and the comment.
No reader read that round, and the tests' reader did not read the rework.

Confirmed in the second reading:

- every caller of `addTokenHash` behaves as before,
  only the order of its errors changed;
- inside the collection's transaction nothing uses the database beside it;
- the order the builder states: an approval runs before the code's check,
  which then refuses the replaced code, or after the insert, which it revokes;
- `TestCollectionRacingAnAttach` waits on conditions and its hook cannot fire
  early;
- `RevokeIntegration`:
  `SetIntegration` unchanged, its one caller the `DELETE` handler,
  what it revokes the tokens `Tokens` listed and expired sessions,
  and a failed revoke undoing the state change;
- the page sends `max_caps` and `attach` as the block says,
  and never changes a stored list in place.

## Seen and left

- **An attach never collected leaves the integration without a key,**
  until the owner approves another request: D5-A's cost, as the plan has it;
  the owner's.
- **The server's tests hold neither sessions nor heirs revoked at the attach:**
  the code shared with the revoke covers them,
  and the store's test fails without the push subscriptions' removal;
  the tests' reader's word.
- **A `410` found after an earlier unused key was revoked**
  now rolls that revoke back with the rest: harmless,
  the store's reader's word.
- **`addTokenHash` reads the rule before its kind check:**
  only the order of its errors changes.
  Nothing to do.
- **The fragment's one `reflow.sh` warning,**
  the 90-column "would fit" of a 73-column wrap, as other fragments carry;
  the three warnings of `docs/api-v1.md` are the base's.
  Nothing to do.
- **A UI run also holds its Cube port plus 100 to 103,** for its fake Cubes:
  the builder's first whole suite met Block 1's builder's there and ran on
  another port; the coordinating session's, in the ports it gives.

## For the completion gate

1. **What the owner notices:**
   - the old key stops at the approval:
     once a request from an integration's new installation is approved as it,
     the earlier installation's key answers `401`,
     also where the integration was switched off, where it worked again;
     its streams end at the next keep-alive,
     and its push subscriptions are removed;
   - the new installation collects its key where it got `410`,
     the case of a lost key among them;
   - on the page the switches show the maximum of the integration chosen under
     **Registered before as**,
     and the attach keeps that maximum as it is stored unless a switch is
     changed, where every capability was sent.
2. **An integration attached under 0.17 whose old key still runs** is left as it
   is until its next attach:
   that key may be the integration's only working one (the store's reader's
   word); **Revoke** ends it, as for any integration.
3. **The audit names no revoked key:**
   the approval writes one line, `integration.approve` with the attach,
   and none for the keys it revoked, as `DELETE` writes none.

## What verified it

- **The builder, on the first tree:**
  each new test seen failing on the base for its reason:
  the store's "the old key alive after the approval", active and switched off;
  the server's collection `410`, the old key `200`, its ticket `200`;
  `TestStreamEndsAtAnAttach` timing out on the end of the own stream; `make ui`,
  `gofmt -l .` printing nothing, `go vet` for linux, windows and darwin,
  `go run ./tools/apitypes -check`, `go test -count=1` of `internal/store`,
  `internal/server`, `internal/push`, `internal/serve`, `internal/serverbackup`,
  `internal/testkit/storekit`, `cmd/massimo` and `tools/identifiers`,
  the race run of `internal/store` and `internal/server` at
  `MASSIMO_TEST_SCALE=2`, alone, and `make cross`, each exit 0;
  `reflow.sh --check` on `docs/api-v1.md`, 0 errors;
  `commit-msg.sh` and `changelog.sh check --staged --strict` in a scratch clone
  at the base, 0; `GUIDELINES/shared/tools/check` there, eleven of twelve clean,
  the documents' check unable to run without the shared guidelines;
  the UI tests of `test_integrations.py` and `test_parts_guard.py` in all four
  cases, 112 passed; the whole UI suite in 1100-en, 963 passed.
- **The store's reader, on the first tree:**
  probes of a push subscription made through the integration for a linked user,
  of the old request's code, of a refused attach,
  and of an approval aborted by a trigger after the revoke;
  `go test -count=1` of the whole of `internal/store`,
  and of `internal/server`'s tests of integrations, attaches, streams, links,
  calls on behalf, push, tickets and revokes; all passing.
- **The tests' reader, on the first tree:**
  the new tests in an export of the base, each failing for its reason;
  two mutations: the revoke of used keys alone, which no test failed,
  and the revoke without sessions, push subscriptions or heirs,
  which the store's test failed on the push subscription;
  the new tests under `-race -count=15`;
  `go test -count=1` of `internal/store`, `internal/server`, `cmd/massimo` and
  `tools/identifiers`, exit 0;
  `gofmt`, `go vet` (linux) and `git diff --check`, clean;
  `reflow.sh`: 0 errors, three warnings on `docs/api-v1.md` as on the base;
  `commit-msg.sh` and `changelog.sh check --staged --strict` in a scratch clone
  at the base, passing.
- **The builder, after the rework:**
  each new or changed test seen failing without its change:
  `TestCollectionRacingAnAttach` with the collection of before,
  `TestAttachUndoneWhenTheApprovalFails` with the revoke committed apart,
  the key never used on the base,
  `test_an_attach_keeps_the_maximum` on the page of before;
  the precision's checks guard what the base already did;
  the same checks as on the first tree, each exit 0, with `make ui-check`,
  the race run alone (282 s for `internal/store`,
  463 s for `internal/server`) and `-race -count=15` of the new and changed
  tests; `reflow.sh --check`, 0 errors;
  the UI tests of the two files in all four cases, 116 passed;
  the whole UI suite in 1100-en, 964 passed in 15:05.
- **The store's reader, on the reworked tree:**
  the collection of before put into it,
  `TestCollectionRacingAnAttach` failing 5 of 5,
  and on the tree as it is passing 20 times under `-race`;
  the revoke committed apart, `TestAttachUndoneWhenTheApprovalFails` failing;
  `make ui`;
  `go test -count=1` of the whole of `internal/store` and of `cmd/massimo`;
  `internal/server`'s tests of integrations, attaches, streams, links,
  calls on behalf, push, tickets, revokes and keep-open under `-race`,
  three times; `gofmt` and `go vet` on both packages; all passing.
- **The builder, in the last round:**
  `test_an_attach_keeps_the_maximum` seen failing on the rework's page,
  a maximum sent with the switches untouched; `make ui`, `make ui-check`,
  `gofmt -l .`, `go vet` for linux, windows and darwin,
  `go test -count=1` of `internal/store` and `internal/server`,
  and `make cross`, each exit 0; `reflow.sh --check` on `docs/api-v1.md`,
  `docs/ui.md` and both fragments, 0 errors;
  `commit-msg.sh` and `changelog.sh check --staged --strict` in a scratch clone
  at the base; the UI tests of the two files in all four cases, 116 passed;
  no race run, the round's Go change being a comment, and no whole UI suite,
  as asked.
- **The coordinating session:**
  in a clone with the commit, `commit-msg.sh`, 0 errors and 0 warnings,
  `changelog.sh check --staged --strict`, the change carrying its bullet,
  and `GUIDELINES/shared/tools/check` over the range,
  twelve checks all well;
  on the combined tree, Blocks 1 and 3,
  go test of `internal/store`, `internal/server`, `internal/serverbackup`,
  `internal/push` and `cmd/massimo`: each ok, exit 0;
  the whole UI suite in 1100-en: 964 passed, exit 0.
- **Not run:**
  the whole `go test ./...` on the committed tree,
  which is the pull request's CI.
