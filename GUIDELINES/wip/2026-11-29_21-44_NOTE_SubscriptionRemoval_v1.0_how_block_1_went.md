# NOTE SubscriptionRemoval v1.0: how block 1 went

Where Block 1, Removal, went differently from the plan,
the choices taken in the run, what the two readings changed,
among them the plan's own words on a guest in `docs/api-v1.md`,
and what verified it.

## What it made

A caller without the capability `preferences` removes a push subscription of its
own, since removing takes away only what it is sent,
as the owner decided at the completion gate of AP IntegrationLeftovers
(IntegrationLeftovers.D7-E) and with this plan's PLAN++ (D1-A to D4-A):

- **The removal of one's own** (`DeleteOwnPushSubscription`,
  `internal/store/push.go`):
  one `DELETE` of the row of the caller's user made with the caller's token,
  with the key its session was made from,
  or with a session made from its key, an ended one among them;
  `ErrNoPushSubscription` where there is none.
- **The route** `DELETE /api/v1/me/push/{id}` registered `any`:
  `deletePush` takes that rule where the caller lacks `preferences`,
  and the old one, any row of the user, where it holds it;
  `404` `no subscription <id> of yours` for any other (D3-A).
  A guest, a user whose role lost `preferences`
  and an integration whose maximum or chain lacks it
  were answered `403` there while the subscription was still sent to.
- **Through an integration** without `preferences`:
  only a row made with the integration's key for the user it acts as,
  and without the header its own;
  never a row of the user's own browsers, which stays and is sent to.
- **As before:**
  `GET` and `POST /api/v1/me/push` need `preferences` (D2-A),
  the page is unchanged, and with `preferences` every removal is as before,
  a call through an integration's included (D4-A).
- **Documents:**
  `docs/api-v1.md` (the capability table's `preferences` row,
  "The subscription"), `docs/api-v1-openapi.yaml` (`x-capability: any`,
  the description, the `404`); a Fixed fragment.
- **One commit,** on `maint/0.17`:
  "fix(api): One's own push subscription is removed without preferences".
  Its tree is the builder's last, on the plan's own commit,
  "chore(aps): +SubscriptionRemoval v1.0", which is still `maint/0.17`'s head:
  the coordinating session's carry changed nothing.

## Different from the plan

Against the plan's block, item by item; each the owner's to change:

1. **"The subscription" in `docs/api-v1.md` worded anew**
   (both readers; the plan gave the words):
   - the plan's "a guest has no notifications" is not true on 0.17:
     a user made a guest keeps her subscriptions and is sent to,
     as the plan's Analysis found and the block's own test does;
     now "a guest cannot subscribe,
     and an integration can where its maximum holds `preferences`";
   - "The three need `preferences`", followed by its exception,
     is now "`GET` and `POST` need `preferences` …,
     and `DELETE` needs it for any subscription but the caller's own";
   - a user whose role lost `preferences` removes each subscription it made
     with the session or key that made it,
     another browser's going at that browser's sign-out (D1-A's cost),
     where the first tree said "the subscriptions it made";
   - the sentence on a call through an integration stands under "without it",
     since with `preferences` such a call still removes the user's own
     browsers' rows (D4-A).

   The capability table's row says "(one's own subscription without it)",
   the plan "one's own without it".
2. **An ended session made from a key** (from the security reader;
   not in the plan):
   the statement's clause of a key's sessions reads no end,
   so a key also removes the subscriptions of a session made from it that
   ended without a revoke.
   Kept so, and said in the comment of `DeleteOwnPushSubscription`,
   in `docs/api-v1.md` ("an ended one among them")
   and by a case of `TestDeleteOwnPushSubscription` (Choices).
3. **The fragment reworded** (from the tests' reader):
   the plan's "where a role or an integration's maximum without it was refused"
   made the role the one refused;
   now "where a caller whose role or integration's maximum lacked it was refused
   while the subscription was still sent to", in three lines.
4. **The comment of `ErrNoPushSubscription`** (the builder's;
   not in the plan): it names a row that is not the caller's own,
   where only that may be removed;
   `main`'s `push.go` still merges with it without a conflict
   (the builder's three-way merge).
5. **Tests beyond the plan's:**
   - `TestDeleteOwnPushSubscription`:
     two rows each of the key and of its session,
     so that a removal takes one at a time;
     another user's row made with the same key,
     as a call through an integration makes one for the user it acts as;
     and the ended session of 2;
   - `TestOwnPushSubscriptionRemovedWithoutPreferences`:
     the linked user made a guest with the integration's maximum unchanged,
     the chain's third link without `preferences` (from the tests' reader):
     the integration's row for her `200`, her own browser's `404`;
     then the maximum narrowed, as the plan has it;
   - the audit's removals compared in order, each target and result.
6. **The message's Tests bullet** names the ended session's case and the
   linked user made a guest, beyond the plan's proposed message;
   the rest is the plan's text.

## Choices the plan left open

- **The linked user, a manager, removing her rows as before:**
  the linked user removes with her key a subscription her second key made,
  which only `preferences` allows.
  The other way: removing the integration's subscription made for her,
  which `main`'s identity rule touches.
- **"Still sent to":**
  the Web Push delivery called directly against the test push service,
  which receives the notification at her own browser's subscription alone.
  The other way: reading the store's list of the subscriptions it may send to.
- **The audit's removals** compared in order, each target and result.
  The other way: counted by result, as `TestPushSubscriptionRoutes` does.
- **An ended session's subscriptions within its key's reach** (2 above):
  harmless, since such rows are not sent to and go at the key's next session,
  and a revoke already takes its session's;
  the security reader's two ways, a comment or a test, both taken in the rework.
  The other way: the statement reading the session's end,
  so that only a live session counts.

## What the readings found

One builder built the block in an exported copy of `maint/0.17` with the plan;
two readers read the first tree,
the security reader the store, the handler and the route,
the tests' reader the tests, the documents and the message.

Confirmed in the first reading:

- the block matches Block 1, and nothing else rides along;
- the `DELETE` is one statement that always compares the user;
  its token clause takes the caller's token,
  the key its session was made from,
  which must be live for the session to be let in,
  and the key's sessions, which are the same user's;
- no other user's row is in reach;
  through an integration no row of the user's own browsers,
  since the integration's key has no parent and its users make no session,
  nor a row made with the key for another, unlinked user of the integration;
  without the header only the integration's own user's rows;
- revoked, expired, disabled and pending callers are refused before the handler,
  as before;
  with `preferences` nothing changes, `p.has` being the old gate,
  and open and legacy mode still answer `409`;
  `any` lets in only an authenticated principal in users mode;
- the `404` reads the same whether the row is missing,
  another's or not of the line, so it reveals nothing;
  the integration's `code: forbidden` is gone, as 0.17's `404` has no code;
  the audit row turns from refused to failed, and nothing reads refused;
- no race: one statement against `AddPushSubscription`'s one `UPDATE`;
- each new test fails on the base for the reason it names:
  `403` `capability "preferences" required`,
  the audit `refused` 1 and `failed` 2;
  the integration half by the mutants `&& p.actsFor == nil`
  and `&& p.integration == nil`; the server mutants `if false`,
  `if true` and `p.has("read")` each caught;
  the store's test caught by a mutant of each clause,
  the parent swapped for the children among them; no test sleeps;
- `TestPushSubscriptionRoutes` not weakened:
  `403` became `404` with its exact text,
  and the owner's later removal of the same row proves the guest's left it;
- the OpenAPI file matches the code,
  its `403` kept as the other `any` routes keep it;
  the message has the form of `maint/0.17`'s `fix(api)` block commits and covers
  all nine files;
- the upward merge as the plan states it (For the completion gate, 3),
  and the identity rule no wider than the key's,
  an integration having one live key at a time.

One must, from the tests' reader, and six shoulds between the two,
the must and three of the shoulds on one paragraph;
all done in one rework of four points:

- **The must:**
  "a guest has no notifications", the plan's words, false on 0.17;
  the security reader raised it as a should,
  with the paragraph's "The three need `preferences`" and the integration's
  sentence, the tests' reader with what a user without it removes (1 above);
- the ended session (2 above; the security reader);
- the fragment's subject (3 above; the tests' reader);
- the chain's third link, held by no test (5 above; the tests' reader).

No second reading: neither reader read the rework,
which changed in the code a comment alone.

## Seen and left

- **`stillRefused`** in the new server test checks the `403` of `GET`
  and `POST`, not its text: the tests' reader's, minor and not raised; left.
- **The builder's first UI run of the two files** was cut by its 1700 s timeout
  at 94 of 98 tests, without a failure,
  at a load of about 44 from another session's UI run; the run again passed,
  its slowest the `test_parts_guard` tests, up to 69 s each.
  The builder's word; nothing to do.
- **`GUIDELINES/shared/tools/check` in the builder's scratch clone**
  found the generated documents stale,
  the clone lacking the shared guidelines' fragments;
  its eleven other checks passed,
  and the coordinating session's run over the range was all well.
  Nothing to do.
- **The two `reflow.sh` warnings of `docs/api-v1.md`** are the base's,
  moved by 13 lines.
  Nothing to do.

## For the completion gate

1. **Two integration users linked to one Massimo user**
   can remove each other's subscriptions without `preferences` on 0.17:
   both call with the integration's key for the same user,
   and the key is what tells a row apart on 0.17.
   D1-A's cost; `main` tells them apart by the identity a row names.
2. **A row a 0.17 binary writes through an integration into a store already at
   0104** names no identity,
   so no call through an integration on `main` removes it,
   with `preferences` or without:
   `main`'s rule, not the resolution's (the security reader).
3. **The upward merge** is the merging session's (MaintBranch.D1-A),
   with the resolution the plan states:
   `main`'s identity rule for a call through an integration for one of its
   users, with the capability or without,
   and this block's rule for every other caller without it.
   The security reader's per-file three-way merge of the block onto `main`,
   `maint/0.17`'s plan commit the base,
   conflicted only in `internal/server/push_api.go`,
   `docs/api-v1.md` and the OpenAPI file;
   with that resolution `main`'s push tests of `internal/store`
   and `internal/server`, the block's tests,
   `TestOpenAPICoversRoutes` and `TestCapabilityTableCoversRoutes` passed on
   `main`.
   With IntegrationLeftovers.D7-C,
   the resolution's `preferences` becomes `notifications`.
4. **What a user notices:**
   a user whose role lost `preferences`,
   or an integration whose maximum or chain lacks it,
   removes with `DELETE /api/v1/me/push/{id}` a subscription it made,
   with the session or key that made it,
   where it was answered `403` while still sent to;
   another browser's subscription goes at that browser's sign-out.
   Any other subscription answers `404` `no subscription <id> of yours`,
   through an integration without the code `forbidden`,
   and its audit row is failed where it was refused;
   through an integration,
   the user's own browsers' subscriptions answer `404` and are still sent to.
   Listing and subscribing still need `preferences`, and the page is unchanged.

## What verified it

- **The builder, on the first tree:**
  `TestOwnPushSubscriptionRemovedWithoutPreferences` seen failing on the
  unchanged code, `403` `capability "preferences" required`,
  and under three changes made to test it: the old rule for every caller,
  the own rule for every caller, and the old rule for integrations only;
  `TestDeleteOwnPushSubscription` under six: the old statement,
  and each of its five conditions dropped in turn;
  `TestPushSubscriptionRoutes` before its own edit;
  every new and changed test passing five times in a row.
  `make ui`, `gofmt -l .` printing nothing, `go vet` for linux,
  windows and darwin;
  `MASSIMO_ENV_FILE=/dev/null go test -count=1` of `internal/store`,
  `internal/server`, `internal/push`, `internal/serve`, `cmd/massimo`,
  `internal/testkit/storekit` and `tools/identifiers`;
  the race run of `internal/server` (640 s) and `internal/store` (420 s)
  at `MASSIMO_TEST_SCALE=2`, run alone;
  `make cross`, `dist/` removed after, and `make cross-check`;
  each exit 0.
  `reflow.sh --check` on `docs/api-v1.md`, 0 errors,
  its two warnings the base's;
  `commit-msg.sh` and `changelog.sh check --staged --strict` in a scratch clone
  at the base, 0;
  `GUIDELINES/shared/tools/check` there, eleven of twelve clean (Seen and left).
  UI, on ports of its own:
  `test_notifications.py` and `test_parts_guard.py` in all four cases,
  98 passed in 21 minutes;
  the whole suite in 1100-en, 884 passed in 18 minutes.
- **The security reader, on the first tree:**
  in an export, probes of a missing or bad token (`401`) and of each reach
  through and beside the integration, each as expected:
  another user's row through it, `404`;
  the linked user's rows by the integration without the header, `404`;
  the linked user's and the integration's rows by another user, `404`;
  the linked user made a guest,
  the integration's row for her `404` and her own `200`;
  the server's new tests failing on the base's handler and route;
  four store mutants (the user, the own token, the parent, the children),
  each failing `TestDeleteOwnPushSubscription`; `go test` of `internal/store`,
  `internal/server` and `internal/push`, passing;
  the per-file three-way merge onto `main` with the plan's resolution (For the
  completion gate, 3).
  Not run: `make race`, `make cross-check`, the UI suite.
- **The tests' reader, on the first tree:**
  the new and changed tests copied onto the base,
  each failing for the reason it names;
  the integration half under two mutants, three server mutants,
  and five store mutants, each caught;
  `go test -count=1` of `internal/server`, `internal/store`, `internal/push`
  and `tools/identifiers`, ok,
  `TestOpenAPICoversRoutes` and `TestCapabilityTableCoversRoutes` among them;
  `gofmt` clean and `go vet` for three platforms on the server and the store;
  `reflow.sh --check` on `docs/api-v1.md`, 0 errors and the base's two warnings;
  `commit-msg.sh`, 0 errors and 0 warnings,
  and `changelog.sh check --staged --strict`, the change carrying its bullet,
  in a scratch clone at the base.
  Not run: the UI suite, `make race`, `make cross-check`.
- **The builder, after the rework:**
  the linked user made a guest seen failing where an integration's call goes by
  the user alone,
  and the ended session where the statement leaves ended sessions out;
  `gofmt -l .` printing nothing, `go vet` for linux, windows and darwin,
  `go test -count=1` of `internal/store`, `internal/server` and `internal/push`,
  `reflow.sh --check` on `docs/api-v1.md` (0 errors),
  `commit-msg.sh` and `changelog.sh check --staged --strict` in a scratch clone
  at the base, each exit 0; no UI run.
- **The coordinating session:**
  in a clone with the commit, `commit-msg.sh`, 0 errors and 0 warnings,
  `changelog.sh check --staged --strict`, the change carrying its bullet,
  and `GUIDELINES/shared/tools/check` over the range, twelve checks all well;
  the carried tree is the builder's last, on the base unchanged.
- **Not run:**
  the whole `go test ./...` on the committed tree,
  which is the pull request's CI;
  after the rework, which changed tests, documents,
  the fragment and a comment, the race run, `make cross`,
  the other packages' tests and the UI suite.
