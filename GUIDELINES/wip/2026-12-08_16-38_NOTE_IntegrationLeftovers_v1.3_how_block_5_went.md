# NOTE IntegrationLeftovers v1.3: how block 5 went

Where Block 5, Leftovers, went differently from the plan,
the choices taken in the run, what the two readings changed,
among them the keys an attach or a revoke revoked without a row of the audit
where the store's read after its commit failed,
and a chain without `read` that was still logged and handed on,
how the block was recorded again on `main` of 2026-12-08,
what the completion gate needs to know,
and what verified it.

## What it made

What the completion gate of 2026-11-30 left for this plan,
D19-A, D20-A, D23-A, D29-A, D33-A, D34-A and SubscriptionRemoval.D6-A,
built as D35-A to D40-A have it, D41-A's run following it,
in five commits on one branch, one pull request:

1. **"test(server): The refresh at a keep-alive, the users' ends and a
   refusal's text tested"**, tests alone:
   - `TestStreamThroughIntegrationTakesItsChainAtAKeepAlive`
     (D19-A, D35-A): three streams open all along,
     one through the integration for its linked user at `view`,
     the integration's own and the linked user's own;
     the maximum narrowed to `read` and `preferences`,
     then each stream given its keep-alive,
     and the next update reaches neither stream through the integration while
     the linked user's own gets it; `notifications` back, a keep-alive,
     all three again.
     `notifyNeeds` stays a package map; no shipped code changed.
   - `TestPushThroughIntegrationWhileItsCallIsLetIn`
     (D20-A): the integration's user and the linked user past their end,
     each set with `UpdateUser` and a time passed and undone,
     the rows as at the same user's disabling,
     and a call for the linked user through the integration refused
     `user_disabled` at either end (Different from the plan, 2).
   - `stillRefused` checks the `403`'s code, parameters and text through
     `isRefusal`, not its status alone
     (SubscriptionRemoval.D6-A; Different from the plan, 1).
2. **"test(ui): The kit's stub_me serves the personal page"**
   (D23-A, D38-A): the UI suite's `run.sh` makes `viewer1`,
   the user `stub_me`'s answer names, a viewer with a password,
   in every set after the owner's password, beside `operator` and `guest1`;
   `VIEWER`'s comment and `stub_me`'s docstring say its user is in the store;
   the three tests of `test_notifications.py` that stub a capability set do so
   through `stub_me`, `GUEST` staying for the guest's own test;
   the kit's README names the users the runner adds,
   and `docs/testing.md`'s row of `stub_me` its user.
3. **"fix(server): A notification goes only to a user who may be told it"**
   (D33-A, D36-A, D37-A):
   - `chainHolds`, beside `holds`,
     answers for an integration's user what a call of it would hold but for its
     key and its level: the integration active; the user,
     and for the user of one of its identities the integration's own user,
     the holder of its key, enabled,
     not past their end and of a role not disabled;
     their roles' sets intersected,
     the capabilities switched off for every role joined,
     within the role `integration` and the maximum (`withinIntegration`),
     holding `read`, `notifications` and the kind's own capability.
     `notifiable` asks it for an integration's user,
     and `notifyNeeds`' own branch there is gone;
     `server_backup_failed` stays never, the ceiling holding no `backup.retry`;
     a store error fails closed with `notifiable`'s Error line, as before.
   - `holds` refuses a regular user past their end, as `principalFor` does.
   - `docs/api-v1.md`, "Notifications": the opening and Delivery;
     the plan's Fixed fragment.
4. **"feat(server): The audit has a row for each key an attach or a revoke
   revokes"** (D29-A, D39-A, D40-A):
   - The store: `revokeTokensOf` returns the keys it revoked, oldest first,
     each with its id, uuid, label and heirs,
     read in its transaction (`RevokedKey`);
     `ApproveIntegrationFrom` and `RevokeIntegration` return them,
     none for an approval without `attach`,
     none where the transaction rolls back,
     and with the error where only the read after the commit failed
     (Different from the plan, 6);
     `ApproveIntegration`, the tests' wrapper, keeps its signature.
   - The server: `auditRevokedKeys` (`audit.go`) writes one row `token.revoke`
     per key, its target `token:<id>`, with the request's time, principal,
     token and address, result `ok`, and the Info line `token revoked`;
     the approval and the revoke call it with what the store returned,
     before they answer.
   - Documents: `docs/api-v1.md` ("GET /api/v1/audit", "Integrations"),
     `docs/api-v1-openapi.yaml` (the audit, the approval, the revoke),
     `docs/store.md` (the audit); the plan's Added fragment.
5. **"docs(changelog): The update's removal of older subscriptions named"**
   (D34-A): the plan's Changed fragment, alone.

No migration; the store stays at 109.

## Different from the plan

Against the plan's block, item by item; each the owner's to change:

1. **`stillRefused` expects two shapes of refusal**
   (the plan: `403`, `capability_required`, `{"capability":"notifications"}`
   and its text at all four steps; the builder's departure).
   A regular user's refusal is that one;
   a call with an integration's key is refused `403` `forbidden`,
   with the same text and no parameters,
   as `authorize` answers every call through an integration
   and `docs/api-v1.md`'s table of errors has it;
   the Analysis had read `capability_required` for each.
   So the helper takes the expected refusal per step.
   Both readers checked it against `authorize`.
2. **The linked user's end is held through a call too** (the plan:
   each end's step seen failing with that user's end dropped from `actingFor`;
   Reader B's should, which the builder had disclosed).
   With the linked user's end dropped, every test still passed:
   the store's rule of Web Push passes over a user past their end on its own.
   So at either end a call for the linked user through the integration,
   `GET /api/v1/me` at `view`, is refused `403` `user_disabled`,
   and answered `200` once undone;
   seen failing (`200`) with the linked user's end dropped from `actingFor`,
   and with the integration's user's end dropped.
3. **`viewer1`'s password lives in `run.sh` alone**
   (the plan: "a password of its own"; the builder's choice):
   no test signs in as `viewer1`, so `helpers.py` has no constant for it.
   The other way: a constant beside the operator's and the guest's.
4. **`chainHolds` intersects the integration's own user's role too**
   (the plan's step 3 named the own user enabled, not past its end and of a role
   not disabled; the builder's departure).
   A call of the user of an identity is bounded by the own user's role,
   as `principalFor` bounds the key's principal,
   so where that role loses `notifications`,
   the identity's user is no longer logged or handed on.
   The other way, the literal list: the identity's user still logged and handed
   to an embedding app while every call of it is refused.
   Reader A: exactly what `principalFor` does; tested
   ("its own user of a role without notifications").
5. **`chainHolds` asks `read` as well**
   (D36-A's list: `notifications` and the kind's own capability;
   from Reader A's probe, a should of the first reading).
   A maximum of `["notifications"]` is accepted (`200`);
   with it the log's line was written and an embedding app took the
   notification, while `admittedNow`, which needs `read`,
   lets in no event stream and no push of it.
   Now `read` is asked beside them, as its event stream and its push need it;
   tested by the case "its maximum without read",
   which failed on the first `chainHolds` (the log's lines and the embedding app,
   for both users).
   The documents and comments first said that every call needs `read`,
   which is not so (`GET /api/v1/me/push` answered `200` without it):
   reworded in the re-recording (Reader A's second reading).
6. **The rows also where a request is answered with an error once its keys
   went** (the plan: none where the call failed and its transaction rolled back;
   Reader A's should).
   Where the store's read after its commit failed,
   as when a client hangs up and so cancels the request's context,
   the approval returned its keys with the error and the handler answered
   before writing a row,
   and the revoke dropped its keys on that error:
   an attach or a revoke that took effect left its keys gone without a trace,
   which D29-A meant to end.
   Now both handlers write the rows before they answer an error,
   the approval naming the integration by its request's `attach`,
   as the integration it returns is empty on that path;
   `setIntegration` says whether it committed,
   so `RevokeIntegration` returns its keys where only its read after the commit
   failed; that read keeps the request's context.
   `docs/api-v1.md` says so.
   Tested: `TestKeysRevokedReturnedWhereTheReadAfterTheCommitFails` (store) and
   `TestRevokedKeysAuditedWhereTheReadAfterTheCommitFails` (server),
   seen failing with the first store (the revoke's keys dropped) and the first
   handlers (no row).
7. **The row's `detail` names the key**
   (D39-A: the cause, the integration's uuid and the key's heirs, the key the
   row's target; the builder's choice):
   `{"cause", "integration", "key": {"id", "uuid", "name"}, "heirs"}`,
   the key's label as `name`, as `tokenSubject` names a key,
   `heirs` `[]` for none.
   The Info line carries the token, the cause, the integration, the address,
   and the heirs where there are some; no label, no secret.
   The other way: flat fields, or `heirs` only where there are some.
8. **The audit's test holds the request's own row**
   (the plan: the target, the approving user, the cause,
   the integration and the heirs, result `ok`; both readers' should):
   `TestRevokedKeysAudited` also checks that the request's own row is written,
   its result `ok`,
   and that each new row has that row's time, address and token, none of them
   zero (a helper, `wantRevokeRow`);
   seen failing with a mutant that writes the time of its own and no token.
9. **`docs/api-v1-openapi.yaml`** (beyond the plan's documents):
   the descriptions of the audit, the approval and `DELETE` name the rows;
   the approval's paragraph rewrapped at the file's width (Reader B:
   one line of about 113 characters).
10. **A failed attach returns no keys,** checked in
    `TestAttachUndoneWhenTheApprovalFails`,
    beside the new store test (the plan's "an attach that fails").
11. **Recorded again on `main` of 2026-12-08**
    (the plan: on `main` as it was on 2026-12-07).
    The block was built and read on "chore(aps): IntegrationLeftovers v1.3";
    after the rework, `main` had moved to "merge: maint/0.17 into main,
    with the SteadyTests v1.14 run NOTE",
    AP SteadyTests' Blocks 45 to 48 and 52 to 57 and AP ErrorCauses' Block 6
    merged since, among them changes to `test_notifications.py`, `helpers.py`,
    the kit's README, `docs/testing.md` and `docs/api-v1.md`.
    Each file a step changed took the step's version where `main` had
    not touched it, else a three-way merge; one conflict,
    the import line of `test_notifications.py`,
    resolved to SteadyTests' helpers with `stub_me` and without `safe_route`,
    which the file no longer uses;
    SteadyTests' `scaled_ms` timeout in `test_notifications_without_preferences`
    merged cleanly beside `stub_me`.
    Each step changed the same files, with the same line counts but the
    reworded step 3's two lines.
    The coordinating session then carried the five onto `main`'s head,
    "merge: maint/0.17 into main, with SteadyTests v1.15",
    which had changed only `GUIDELINES/wip/` since,
    so each commit's change is the builder's last
    (the drafter's comparison of the changes).
12. **The Verification's local runs** follow the owner's rules for this run:
    the touched packages at `nice -n 10`; `make race`, `make cross-check`,
    the whole Go suite and the whole UI suite left to the pull request's CI
    (Seen and left, for the UI suite).

## Choices the plan left open

- **`chainHolds` has `holds`' signature,**
  so `notifiable` takes one of the two by the user's `IntegrationID`.
  The other way: one helper with a branch for an integration's user.
- **The revoke's keys after a failed read:**
  `setIntegration` says whether it committed.
  The other way: its read after the commit with a context that is never
  cancelled.
- **The failed read after the commit is made by a trigger,**
  which makes the integration's row unreadable at its change of state (its
  version set to text) and which the commit keeps:
  a cancelled context could not be timed to land just after the commit.
  The other way: a cancelled context, as the rework had suggested.
- **The not-told checks read the log's line,**
  written before any deliverer runs;
  an embedding app's deliverer, on a goroutine of its own,
  is waited for where it is told.
  The other way: a wait for the deliverer where it is not told.
- **`stillRefused` takes the expected refusal per step**
  (Different from the plan, 1).
  The other way: a helper for each shape.

## What the readings found

One builder built the five steps in an exported copy of `main`,
each recorded as a tree on the one before; two readers read them,
Reader A the server, the store and security (steps 3 and 4), Reader B the tests,
the UI kit, the documents and the messages;
Reader A read the reworked steps 3 and 4 again.

Confirmed in the first reading:

- `chainHolds` gives the set `principalFor` and `actingFor` give a call:
  the identity's user's role, the own user's role, the ceiling and the maximum
  intersected, the switched-off sets joined, the integration active,
  both users enabled, not ended and of a role not disabled;
- who is told, against the base:
  a regular user as before and now not past their end,
  for the log, the streams, Web Push, the replay and the embedding app;
  the integration's own user by its chain alone,
  where the base told it every kind but `server_backup_failed`;
  an identity's user linked to nobody with the own user added;
  a linked user unchanged;
- the level loses nothing, as every level holds `notifications`;
  the own user removed fails closed; D37-A as `principalFor` has it,
  an owner with an end date silenced too, as `principalFor` refuses them;
- the store reads and revokes the keys in its transaction and returns nothing
  on a rollback; a key revoked already as an heir or a session is passed over,
  so it has no second row;
  `tokens.uuid` and `label` are `NOT NULL` since 0001, so older stores scan;
- one row per key, with the request's time, principal and address,
  written after the store succeeded, with a context that is not cancelled;
  none for a refused ask, a request no longer pending or an unknown address;
  the rows precede their request's own by id; two requests at once are ordered
  by the store's one connection;
- `stillRefused`'s two shapes match `authorize`;
- the steps keep their boundaries, and each builds and passes alone;
- every mutant of steps 1, 3 and 4 the readers tried was caught,
  but the linked user's end (below);
- the tests wait on signals, not sleeps;
  the tidy of `TestNotificationsThroughIntegrationFollowItsChain` weakened
  nothing;
- the UI kit's `viewer1` clashes with no test:
  none uses or creates it, and the counts of users are read live;
- the documents and the fragments are true;
  D34-A's bullet is true of migration 0104.

No must.
The shoulds, between them:

- keys revoked without a row where the read after the commit fails (Reader A;
  Different from the plan, 6);
- a chain without `read` still logged and handed on (Reader A's probe; 5);
- the linked user's end held by no line of `actingFor` (Reader B; 2);
- the audit's test missing the request's row, time, address and token (both;
  8);
- the OpenAPI file's long line (Reader B; 9);
- an integration's user holding a key of its own from an earlier version,
  now silenced with the own user (Reader A; Seen and left);
- the whole UI suite not run (Reader B; Seen and left);
- the heirs' guard without a test (Reader B; Seen and left);
- the messages' opening, "AP IntegrationLeftovers v1.3, Block 5 (…)",
  where most block commits on `main` open "For AP …" (Reader B):
  the messages keep the plan's form, as Block 4's commit has it.

The first five done in one rework, the next three left (Seen and left).

The second reading, of steps 3 and 4, found no must and one should:
the new words said that every call needs `read`,
where only the event stream and the push ask it (`admittedNow`);
reworded in step 3 when the block was recorded again.
Confirmed in it:

- `setIntegration`'s callers: `SetIntegration` still returns what it did,
  so `putIntegration` and the tests behave as before;
- no row for a key that was not revoked:
  the approval returns keys only after its commit,
  the revoke none unless it committed,
  and a failed or cancelled commit rolls back;
- the approval's `attach` equals the stored uuid wherever the attach succeeds,
  so a successful attach's `detail` is unchanged;
- the trigger is a faithful failure after the commit;
- the rework's mutants each caught: the approval's rows written only after its
  error check, the revoke dropping its keys on any error, `read` dropped from
  `chainHolds`; the rework's other shipped changes are comments, the store's
  doc comments and the OpenAPI rewrap.

## Seen and left

- **An integration's user holding a key of its own from an earlier version**
  (D30-C) is now silenced while the integration's own user may not be told,
  that is, disabled, past its end or of a role without `notifications`,
  where before it was sent to:
  a call with that key is bounded by `principalFor` alone,
  which never reads the integration's own user,
  while `chainHolds` adds the own user, as D36-A names it.
  Found by Reader A; left, the coordinating session's word.
- **The heirs' guard,** `[]` for none in `auditRevokedKeys`,
  has no test: the store never returns heirs as nil,
  so a mutant without it passes; harmless.
  Found by Reader B; left, the coordinating session's word.
- **The whole UI suite was not run locally:**
  the builder's run in 1100-en was cut after 8 of 1036 tests by a session
  restart and not started again;
  `run.sh` makes a user more in every set, and Reader B found no test that its
  count or its name would disturb.
  The pull request's CI runs it in four cases; the coordinating session's word.
- **The guidelines check over the five, with the worktree's older guidelines
  submodule,** had two findings: `AGENTS.md` stale,
  and `docs/api-v1.md`'s heading of 117 characters, already on `main`;
  with the submodule `main` pins, both are gone, twelve checks all well.
  The coordinating session's word.
- **Before the change, the not-told checks of an embedding app raced its
  deliverer's goroutine;** the log's line is the deterministic check,
  and Reader B found that they could race only under a mutant.
  The builder's word.

## For the completion gate

1. **D21-A's run follows this block's merge**
   (D41-A): on a test store of `main`, `store downgrade -to 104`,
   `-to 103` and `-to 26`, each "nothing to do";
   then a binary of `maint/0.17` serves `main`'s store file on the loopback with
   the fake Cube, and `main`'s binary serves it again; recorded in its own NOTE,
   "NOTE IntegrationLeftovers v1.3: store downgrade and a rollback to 0.17".
2. **Two of the departures go beyond D36-A's list,** as `principalFor`
   and `admittedNow` read a call:
   the own user's role bounds the identity's user (Different from the plan, 4),
   and `read` is asked beside `notifications` (5);
   so an integration's user is now told nothing anywhere while its maximum or a
   role in its chain holds `notifications` without `read`,
   and the user of an identity nothing while the own user's role lacks
   `notifications`.
3. **What a user notices:**
   - an integration's own user, and one of its users linked to nobody,
     no longer has a `notification` line in the log or a delivery to an app that
     embeds the server while its chain refuses it: the integration switched off,
     its maximum or a role in the chain without `read`,
     `notifications` or the kind's capability,
     the user or the own user disabled, past their end or of a disabled role;
   - a regular user past their end date is told nothing:
     no line of the log, no toast on an open page, no embedding app's delivery,
     where until now the log, an open page until its stream's next keep-alive
     and an embedding app still had them;
   - the audit has a row `token.revoke` for each key that approving a request
     attached to an integration, or revoking an integration, revokes,
     beside the request's own row, also where the request answered an error
     after its keys went;
   - the changelog has three bullets more: Fixed, Added and Changed.
   Nothing changes on the page or in the store's schema.

## What verified it

- **The builder, on the first trees** (on "chore(aps):
  IntegrationLeftovers v1.3"): each new test seen failing without its change:
  the refresh's test with the refresh of `keepAlive` cut;
  the integration's user's end with it dropped from `actingFor`;
  `stillRefused` with the push routes on `preferences`;
  the three UI tests without `viewer1`, 3 of 3 on the guard's console `404`,
  passing with it; step 3's four tests on step 2's code,
  and its four mutants each caught;
  step 4's tests with the store returning no keys and the handler writing no
  rows; `make ui`, `gofmt -l .` printing nothing, `go vet` for linux,
  windows and darwin, `go run ./tools/apitypes -check`, each exit 0;
  `go test -count=1` at `nice -n 10` of `internal/store`, `internal/server`,
  `internal/push`, `internal/notify`, `internal/serve`, `internal/serverbackup`,
  `internal/testkit/storekit`, `cmd/massimo`,
  `tools/identifiers` and `tools/ui-test/idioms`, each ok; `reflow.sh --check`,
  the findings the base's; in a scratch clone, per step,
  `commit-msg.sh`, 0 errors and 0 warnings,
  and `changelog.sh check --staged --strict`, each 0,
  and `GUIDELINES/shared/tools/check` over the five, twelve all well;
  `test_notifications.py` and `test_parts_guard.py` in all four cases,
  114 passed; the whole UI suite in 1100-en cut after 8 tests (Seen and left).
- **Reader A, on steps 3 and 4:**
  the probe of a maximum without `read`;
  step 3's four tests on step 2's code, each failing for its reason;
  at `nice -n 10`, `make ui`, `go vet` and `gofmt` of the touched files,
  the store's integration tests and eleven server tests, each exit 0.
- **Reader B, on every step:**
  `make ui`, `go build` and `go vet` on every tree, `gofmt -l` on trees 1,
  3 and 4, each clean;
  at `nice -n 10`, `go test -count=1` of `internal/server` on trees 1 and 3,
  and of `internal/server`, `internal/store` and `cmd/massimo` on tree 5,
  each ok;
  the new and changed tests under `-race -count=3`, no data race;
  mutants: four of step 1, three caught and the linked user's end passing,
  six of step 3 and three of step 4, each caught;
  `reflow.sh --check` on the four changed documents, the findings the base's;
  `changelog.sh check --staged --strict` and `commit-msg.sh` for each step,
  each 0.
- **The builder, after the rework** (on the same base):
  each new or changed test seen failing without its change,
  under the first step 4, the first `chainHolds`, the linked user's and the
  integration's user's end dropped from `actingFor`,
  and a mutant writing its own time and no token;
  steps 1 and 3 alone, each passing `make ui`, `go vet` and its own tests;
  on the last tree the same checks as before, each exit 0,
  `go test -count=1` at `nice -n 10` of nine of the ten packages, each ok;
  `reflow.sh --check`, the base's counts;
  per step `commit-msg.sh` and `changelog.sh check --staged --strict`, each 0,
  and the guidelines check over the five, twelve all well; no UI run,
  nothing of the page or the kit changing.
- **Reader A, on the reworked steps 3 and 4:**
  three mutants of the rework, each caught;
  at `nice -n 10`, `make ui`, `go vet` and `gofmt` on `internal/server` and
  `internal/store`, `go test -count=1` of the whole of `internal/store`,
  and of `internal/server`'s audit, notification, integration and push tests,
  each exit 0.
- **The builder, recorded again on "merge: maint/0.17 into main,
  with the SteadyTests v1.14 run NOTE":**
  `make ui`, `gofmt -l .` printing nothing, `go vet` for linux,
  windows and darwin, `go run ./tools/apitypes -check`, each exit 0;
  `go test -count=1` at `nice -n 10` of the ten packages, each ok,
  and after the rewording `go vet` and the reworded test again;
  `reflow.sh --check`, the new base's counts; in a scratch clone at that base,
  per step, `commit-msg.sh`, 0 errors and 0 warnings,
  and `changelog.sh check --staged --strict`, each 0,
  and the guidelines check over the five, twelve all well;
  `test_notifications.py` and `test_parts_guard.py` in all four cases on ports
  of their own, 114 passed.
- **The coordinating session,** on the five carried onto `main`'s head,
  each signed:
  in a clone, `commit-msg.sh` for each, 0 errors and 0 warnings;
  `changelog.sh check --staged --strict` for each,
  steps 3 and 4 carrying their bullet and the others owing none;
  `GUIDELINES/shared/tools/check` over the five with the submodule `main` pins,
  twelve checks all well.
- **Not run:**
  the whole UI suite, `go test ./...`, `make race`, `make cross-check`
  and the Windows runs on the committed tree, which are the pull request's CI;
  no emulator run, nothing of the app changing; no hardware.
