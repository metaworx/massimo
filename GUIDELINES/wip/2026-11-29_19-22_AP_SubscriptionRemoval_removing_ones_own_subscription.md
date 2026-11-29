# AP SubscriptionRemoval v1.0: Removing one's own subscription

## TL;DR

A caller removes a push subscription of its own without the capability
`preferences`,
since removing takes away only what it is sent (IntegrationLeftovers.D7-E);
one block on `maint/0.17`, no migration.

- `DELETE /api/v1/me/push/{id}` → registered `any`
- with `preferences` → as today
- without → only a row made with the caller's session or key,
  or the other token of its key's line (D1); `404` for any other (D3)
- through an integration → its own rows for the user it acts as,
  never her own browsers'
- list and subscribe → still `preferences` (D2); the page unchanged
- with `preferences` through an integration → as today (D4)
- upward merge → main's identity rule kept for a call through an integration,
  the key's line for every other caller without the capability

### Blocks

1. Removal: one's own subscription removed without `preferences`

## Discussion

### What is decided

The owner, 2026-11-29, at the completion gate of AP IntegrationLeftovers
(all three of its blocks merged into `main`),
after an EVAL of its D7 (a maximum with `read` but without `preferences`
keeps the deliveries, while the integration's own list and removal of its
subscriptions answer `403`):
"EXEC D8-A / D7-E going onto `maint/0.17` / D7-C going onto `main` / PLAN++".
This plan restates what it takes over.

- **IntegrationLeftovers.D7-E.
  A subscription of one's own can always be removed:**
  removal only takes away what one receives,
  so no capability guards it, only that the subscription is the caller's own.
  Taken, for 0.17.
- **A plan of its own on `maint/0.17`:**
  AP IntegrationLeftovers lives on `main` alone,
  and its commits would follow a 0.17 block onto `maint/0.17`
  (MaintBranch.D5-A).
  The coordinating session's words at the restatement, taken with PLAN++.
- **IntegrationLeftovers.D7-C,** a capability `notifications` for receiving and
  managing one's own subscriptions, with D7-D folded into it,
  goes onto `main` in that plan's next revision: not this plan's.
  It meets this block at the upward merge, as the Analysis says.

### Taken with PLAN++

The owner's PLAN++ takes each at its recommended option;
the block is written for them.

- **D1.
  What one's own is,** on 0.17, where a subscription names no identity.
  - **A (taken; the coordinating session's reading).**
    A row of the caller's user made with the caller's token,
    or with the other token of its key's line:
    the key the caller's session was made from,
    or the session made from the caller's key.
    One rule for every caller, read from `token_id`, which every row has;
    it reaches what the caller's own session or key made,
    as `DELETE /api/v1/me/token` reaches the token that calls and the sessions
    made from it,
    and through an integration the rows made with its key for the user it acts
    as, never her own browsers'.
    Costs: a user without `preferences` removes from one browser only that
    browser's subscription;
    another browser's goes at its sign-out there, as today.
  - **B.**
    Every row of the caller's user for a caller through no integration,
    and through an integration the rows made with its key.
    Main's rule, the key standing for the identity:
    the resolution at the upward merge would be main's call as it stands.
    Costs: two rules by the kind of caller;
    a session of a user without `preferences` removes the user's other
    subscriptions,
    which it cannot list (D2-A) and knows only by an id seen before.
  - **C.**
    The caller's token alone.
    Costs: a session made from a key cannot remove what its key subscribed,
    nor the key its session's,
    though `DELETE /api/v1/me/token` with the key revokes both.
- **D2.
  The list and the subscription without `preferences`.**
  - **A (taken).**
    As today: `GET` and `POST /api/v1/me/push` need `preferences`.
    A caller knows its subscription's `id` from its `POST`'s answer;
    the page stays as it is,
    its card telling a user without `preferences` why there are none,
    and its sign-out removing the session's subscription.
    D7-E decides the removal alone;
    listing one's own follows the capability that delivers
    (IntegrationLeftovers.D7-D, folded into D7-C), a rule of `main`'s,
    and on 0.17 no capability delivers.
  - **B.**
    `GET` without `preferences` lists the caller's own, by D1's rule.
    Costs: a second capability-free rule on 0.17,
    which D7-C replaces on `main` at the upward merge.
  - **C.**
    B, and the page's card offers **Turn off** of this browser's own
    subscription to a user without `preferences`.
    Costs: B's, and a page change on 0.17 with texts in six languages.
- **D3.
  The answer for a row not the caller's own,** without `preferences`.
  - **A (taken).**
    `404` with `no subscription <id> of yours`, as for another user's,
    from one statement: nothing is read before the removal,
    which a `POST` of the same endpoint could change by giving the row to
    another caller, and the caller learns nothing of rows it may not list.
  - **B.**
    `403` with `capability "preferences" required` where the row is the user's.
    Tells the caller why;
    costs a read before the removal,
    and an integration learns which ids are its user's own.
- **D4.
  A call through an integration with `preferences`.**
  It lists and removes every row of the user it acts as,
  her own browsers' among them (Analysis): IntegrationLeftovers.D3-A,
  built on `main` with the identity a row names there.
  - **A (taken).**
    As today on 0.17: the owner decided D7-E for 0.17,
    and D3-A is the next version's;
    the reach needs a maximum with `preferences`, which the owner gives,
    and Massimo's own integration is not published yet (`docs/homeassistant.md`,
    "Coming").
  - **B.**
    The key's rule for such a call with `preferences` too,
    in the list and in the removal:
    the user's own browsers out of the integration's reach on 0.17,
    without a migration.
    Costs: a change of 0.17 the owner has not decided, the list's code with it,
    and two of the integration's users linked to one user seeing each other's
    rows, which `main` tells apart.

### What stays as it is

- With `preferences`, every caller lists, subscribes and removes as today
  (D4-A for a call through an integration).
- The delivery: on 0.17 every row the store's rule passes is sent to,
  a row of a caller that lost `preferences` until it is removed;
  `main` holds back what an integration's chain no longer allows,
  by AP IntegrationLeftovers' Block 2, and 0.17 does not.
- A disabled user, a user of a disabled role and a disabled integration:
  refused every route, the removal included, as today.
- The revoke of a session or a key, and a user's removal,
  each removing its subscriptions.
- The page, the capability rules' fragment, the roles, the capabilities,
  the migrations.
- Any retirement, a release;
  the upward merge is the merging session's (MaintBranch.D1-A).

## Analysis

### For Block 1: who is sent to and cannot remove

Read on `maint/0.17` at "chore(aps): -ErrorCodes", 2026-11-29,
and on `main` at "merge: maint/0.17 into main,
with the retirement of ErrorCodes"; the probes are the drafter's,
run in an export of each, and are not in the tree.

- **The routes** (`internal/server/server.go`, 1521 to 1523):
  `GET` and `POST /api/v1/me/push` and `DELETE /api/v1/me/push/{id}`,
  each registered with `preferences`.
  Their handlers (`internal/server/push_api.go`: `listPush` 139,
  `addPush` 186, `deletePush` 234) take the signed-in user from `prefUser`
  (`internal/server/me_api.go`, 36), `409` without one.
  A route registered `any` passes `allowed` (`internal/server/auth.go`, 978)
  for every principal `authorize` (997) lets in:
  its token alive, its user enabled and not past its end,
  its role enabled (`principalFor`, 876),
  and through an integration the integration active and every link of the
  chain (`integrationPrincipal`, `actingFor`; `internal/server/onbehalf.go`,
  154 and 214).
- **Where `preferences` is held:**
  the roles manager, operator and viewer (migration 0003), not guest;
  the role `integration`'s ceiling (`integrationCeiling`,
  auth.go 84) and an integration's maximum (`max_caps`, `withinIntegration`,
  onbehalf.go 145);
  a call's level keeps it at `view` and `control` (`levelCaps`, onbehalf.go 49),
  and `admin` bounds nothing;
  a role's set loses a capability disabled for every role (`store.Effective`,
  `internal/store/roles.go` 334).
- **The delivery reads no capability on 0.17:**
  `WebPush.Deliver` (`internal/push/push.go`, 74) sends to every row
  `PushSubscriptions(ctx, 0)` (`internal/store/push.go`, 102) passes,
  its token alive and its user neither removed, disabled nor past its end.
  Nothing of the role, the integration, its maximum or the chain is read:
  that check is AP IntegrationLeftovers' Block 2, on `main` alone,
  and `notifyNeeds` is not on 0.17.
- **So these callers are sent to and cannot remove** (the probe):
  - an integration whose maximum lacks `preferences`,
    approved so or narrowed later (`PUT /api/v1/integrations/{uuid}`):
    its `DELETE` and `GET` answer `403` with `forbidden`,
    for one of its users and without the header,
    and its rows are still sent to;
    so with a maximum without `read` too;
  - a call through an integration whose chain loses `preferences` at its first
    or third link: the integration user's role narrowed,
    or the linked user's role without it;
  - a user whose role no longer holds it:
    made a guest (the probe: `403`, the row still sent to),
    the role's set narrowed (`PUT /api/v1/roles/{key}`),
    or `preferences` disabled for every role (`PUT /api/v1/capabilities/{key}`).
- **What they have today:**
  the revoke of the session or key that subscribed removes its rows
  (`RevokeToken`, `internal/store/tokens.go` 210):
  the page's sign-out (the probe: a guest's sign-out took her row),
  a key's revoke, `DELETE /api/v1/me/token`,
  which for an integration's own key ends the integration's calls;
  a key's next session removes the earlier session's rows (`AddKeySession` 256,
  `revokeSessionsOf` 242; the probe).
  The linked user, with `preferences`, removes the rows made for her;
  an owner revokes a user's tokens.
- **Not this plan's:**
  a disabled user is not sent to;
  a user of a disabled role is refused every route and still sent to,
  the store's rule reading no role,
  as AP IntegrationLeftovers left it on `main`;
  a disabled integration's calls are refused before any route,
  and its rows are still sent to on 0.17 (the probe),
  until the owner's revoke (`DELETE /api/v1/integrations/{uuid}`) removes them
  with its key.

### For Block 1: what a call through an integration reaches

- **Its principal** (`actingFor`, onbehalf.go 214 to 261):
  the user it acts as, the linked Massimo user or the integration's user,
  with the integration's key as its token;
  without the header, the integration's own user `<uuid>:` with the same key.
- **A row it makes** (`addPush`, push_api.go 218):
  that user's, with the integration's key.
  An integration's users hold no key and make no session (`noWayIn`,
  `internal/store/users.go` 46, which `AddKeySession` asks;
  `POST /api/v1/login/key` with the integration's key answers `403`),
  so a row with the integration's key was made through the integration,
  and no row of the user's own browsers has it.
- **What it reaches today, with `preferences`:**
  every row of the user it acts as, by `user_id` alone (`listPush`;
  `DeletePushSubscription`, push.go 139):
  the probe listed the linked user's own browser's row beside its own,
  `current` `false`, and removed it, `200`;
  so also a row another of the integration's users linked to her made,
  and another integration's for her.
  That is IntegrationLeftovers.D3-A,
  built on `main` with the identity a row names there (migration 0104),
  which 0.17 has not.
- **So the removal without `preferences`** must not take a row by its user
  alone:
  on 0.17 the key that made a row is what tells the integration's rows from the
  user's own.

### For Block 1: the key's line

- **`push_subscriptions.token_id`** (migration 0010, `NOT NULL`):
  every row names the session or key that made it,
  or that subscribed its endpoint last,
  as `AddPushSubscription` (push.go 60) gives a known endpoint's row to the
  caller.
- **`tokens.parent_id`:**
  a session made from a key (`POST /api/v1/login/key`, `AddKeySession`).
  A key has one live session at a time:
  the earlier ones are revoked with their rows (`revokeSessionsOf`; the probe),
  and `DELETE /api/v1/me/token` with a key revokes it and its sessions with
  their rows.
  So a caller's line is its token,
  the key its session was made from, and the session made from its key.
- **The probe of a prototype** of the block (D1-A, D3-A),
  in the export, for a viewer made a guest after subscribing:
  the session made from a key removes the key's row, `200`,
  and not a second key's of the same user, `404`;
  the key removes its session's row, the second key its own;
  `POST` and `GET` stay `403`.
  For an integration whose maximum lacks `preferences`:
  through it, its row for the linked user `200`,
  her own browser's row `404` and kept;
  without the header, its own row `200`.
- **One statement:**
  a read of the row and then its removal could remove a row a `POST` of the
  same endpoint has just given to another caller;
  main's `DeletePushSubscription` removes in one `DELETE` for that reason
  (AP IntegrationLeftovers, Block 2).

### For Block 1: the tests and documents it meets

- **`TestPushSubscriptionRoutes`** (`internal/server/push_api_test.go`, 107):
  a guest's `DELETE` of the owner's row is `403`, and with the block `404`;
  its audit rows `push.unsubscribe` `refused` 1 and `failed` 2
  become `refused` 0 and `failed` 3,
  a `404` being `failed` (`resultOf`, `internal/server/audit.go` 334;
  the prototype's run).
- **`TestOpenAPICoversRoutes`** (`internal/server/openapi_test.go`, 61)
  holds `x-capability` to the registration: `any`.
- **`TestCapabilityTableCoversRoutes`** (248) passes over a route registered
  `any` and checks that a route a row names exists:
  the `preferences` row keeps `DELETE /api/v1/me/push/{id}`, with words.
  On `main` the `read` row above it differs from 0.17's,
  so the two rows conflict at the upward merge as neighbours.
- **`docs/api-v1.md`, "The subscription":**
  "a guest and an integration have no notifications" is wrong on 0.17 too,
  an integration having them where its maximum holds `preferences`;
  `main` says so since AP IntegrationLeftovers' Block 2.
- **The page** (`internal/server/ui/src/notify/send.ts`):
  its card draws nothing for a user without `preferences` (`unavailable`, 31),
  and takes this browser's row's id from `GET /api/v1/me/push` (`thisBrowser`
  72, `turnOff` 174, `removeDevice` 192): with D2-A it stays as it is.
- **The capability rules' fragment** (`docs/fragments/_capability-rules.md`)
  says what a capability includes and whom a user changes, nothing of push:
  unchanged.
  No capability, role, column or migration changes.

### For Block 1: the upward merge

`main` has AP IntegrationLeftovers' Blocks 1 to 3:
a row made through an integration for one of its users names the identity
(`identity_id`, migration 0104),
and a call through an integration lists and removes only its identity's rows,
`DeletePushSubscription(ctx, userID, identityID, id)` with `pushIdentity(p)`,
its `404` a refusal with `push_subscription_unknown`.

- **What merges by itself** (the drafter's three-way merge of the prototype onto
  `main`'s files, `maint/0.17` the base):
  `internal/server/server.go`, the route's line,
  which `main` has as 0.17;
  `internal/store/push.go`, `DeleteOwnPushSubscription` placed after
  `RemovePushSubscription`, which `main`'s blocks left as it was;
  `internal/server/push_api_test.go`;
  the block's new test file and fragment.
- **What conflicts:**
  `deletePush` in `internal/server/push_api.go`, its comment and its call;
  in `docs/api-v1.md` the capability table's `read` and `preferences` rows,
  neighbours changed on either side, and "The subscription";
  the removal's `x-capability`,
  description and `404` in `docs/api-v1-openapi.yaml`.
- **The resolution** keeps `main`'s identity rule for a call through an
  integration for one of its users, with or without the capability,
  and takes the removal of one's own for every other caller:

  ```go
  remove := func() error { return st.DeletePushSubscription(r.Context(), p.user.ID, pushIdentity(p), id) }
  if !p.has("preferences") && p.actsFor == nil {
  	remove = func() error { return st.DeleteOwnPushSubscription(r.Context(), p.user.ID, p.token.ID, id) }
  }
  switch err := remove(); {
  case errors.Is(err, store.ErrNoPushSubscription):
  	return refuse(http.StatusNotFound, codePushSubscriptionUnknown, id)
  ```

  The identity's rows are each made with the integration's key
  (`pushIdentityCounts`), so the rule lies within 0.17's key rule, and narrower:
  another of the integration's users linked to the same user is told apart.
  Every other caller removes by `main`'s rule with the capability,
  by 0.17's key line without it.
  The documents take `main`'s `read` row and the block's `preferences` row,
  `main`'s paragraph with the block's sentences,
  a call through an integration removing "one made through that user",
  and in the OpenAPI file `x-capability: any` with both descriptions.
- **The probe of the resolution,** in an export of `main` with it:
  through the integration without `preferences`,
  its row for the linked user `200` and her own `404`;
  the key's line as on 0.17;
  `main`'s push tests passing (`TestPushThroughIntegrationSeesItsOwn`,
  `TestPushThroughIntegrationWhileItsCallIsLetIn`,
  `TestPushThroughIntegrationOfAnEndedIdentity`,
  `TestDeletePushSubscriptionThroughItsIdentity` among them),
  and with the block's test change merged and the documents resolved so,
  `TestPushSubscriptionRoutes`, `TestOpenAPICoversRoutes` and
  `TestCapabilityTableCoversRoutes` too;
  `go test -count=1` of `internal/server`, `internal/store` and `internal/push`
  on that tree, each `ok`.
- **With D7-C:**
  its revision of AP IntegrationLeftovers gives the push routes `notifications`;
  the resolution's `preferences` is then `notifications`,
  whichever of the two reaches `main` second taking the other's,
  and the removal of one's own still needs none (D7-E).

## Implementation Plan

### Block 1: Removal

- **Goal:**
  a caller whose chain lacks `preferences` removes a push subscription of its
  own, made with its session or key (IntegrationLeftovers.D7-E; D1-A, D2-A,
  D3-A, D4-A).
- **Changes:**
  1. `internal/store/push.go`:
     `DeleteOwnPushSubscription(ctx, userID, tokenID, id)`,
     one `DELETE` of the row `id` of `userID` whose `token_id` is `tokenID`,
     the key `tokenID` was made from (`tokens.parent_id`),
     or a session made from `tokenID`;
     `ErrNoPushSubscription` where there is none.
     Placed after `RemovePushSubscription`, so that `main`'s file takes it
     without a conflict.
  2. `internal/server/push_api.go`, `deletePush`:
     with `preferences` (`p.has`), `DeletePushSubscription` as today;
     without it, `DeleteOwnPushSubscription` with the caller's token;
     `404` with `no subscription <id> of yours` for none (D3-A).
     Its comment says both.
  3. `internal/server/server.go`:
     `DELETE /api/v1/me/push/{id}` registered `any`;
     `GET` and `POST` keep `preferences` (D2-A).
  4. No page change, no capability, no migration.
- **Tests:**
  - `internal/store/push_test.go`, `TestDeleteOwnPushSubscription`:
    a user's rows made with a key, with the session made from it,
    with a second key and with a session of a password sign-in,
    and another user's row:
    the key removes its own and its session's,
    the session its own and its key's;
    neither removes the second key's, the other session's or another user's,
    `ErrNoPushSubscription` and the row kept.
  - `internal/server`, a new `push_removal_test.go`,
    `TestOwnPushSubscriptionRemovedWithoutPreferences`:
    - a viewer subscribes with a key,
      with the session made from it and with a second key, and is made a guest:
      the session removes the key's row, the key the session's,
      the second key its own;
      the session's `DELETE` of the second key's row `404`, the row kept;
      `GET` and `POST` still `403`;
    - an integration whose user is linked to anna,
      with a row through it for anna, one of anna's own made with her key,
      and its own without the header;
      its maximum without `preferences` (`PUT /api/v1/integrations/{uuid}`):
      through it, its row for anna `200`,
      anna's own `404` and still sent to (`pushtest`);
      without the header, its own `200`; `GET` and `POST` `403`;
    - anna, a manager, removes her rows as before;
    - each removal an audit row `push.unsubscribe` with its target.

    None asserts what a call through an integration with `preferences` reaches,
    nor a row another of the integration's users made for the same user:
    `main` changes both (IntegrationLeftovers.D3-A),
    so the tests hold on `main` after the merge as they are.
  - `TestPushSubscriptionRoutes`:
    the guest's `DELETE` of the owner's row `404`;
    the audit's `push.unsubscribe` `refused` 0, `failed` 3.
  - `TestOpenAPICoversRoutes` and `TestCapabilityTableCoversRoutes` with the
    documents.

  Each new or changed test seen failing before the change,
  `DeleteOwnPushSubscription`'s by a mutant of each clause of its statement.
- **Documents:**
  - `docs/api-v1.md`:
    the capability table's `preferences` row,
    its routes naming `DELETE /api/v1/me/push/{id}` "one's own without it";
    "The subscription":
    without `preferences` `DELETE` removes a subscription of the caller's own,
    made with its session or key, the key its session was made from,
    or the session made from its key,
    by the `id` its `POST` answered, `404` for any other,
    and through an integration only one made with the integration's key for the
    user it acts as;
    "a guest has no notifications,
    and an integration has them where its maximum holds `preferences`",
    where it says an integration has none.
  - `docs/api-v1-openapi.yaml`:
    `DELETE /api/v1/me/push/{id}`, `x-capability: any`,
    its description and its `404`.
  - `docs/ui.md` and `docs/store.md` unchanged:
    no page change (D2-A), no column.
- **CHANGELOG:**
  `CHANGELOG.d/Fixed/claude-subscriptionremoval-own-subscription.md`:
  "- The session or key that made a push subscription removes it without the
  capability preferences, where a role or an integration's maximum without it
  was refused while the subscription was still sent to."
- **Commit:**
  `fix(api): One's own push subscription is removed without preferences`
- **Verification,** each by its exit code:
  - `make ui`; `gofmt -l .` printing nothing;
    `go vet ./...` for linux, windows and darwin;
  - `MASSIMO_ENV_FILE=/dev/null go test -count=1` of `internal/store`,
    `internal/server`, `internal/push`, `cmd/massimo` and `tools/identifiers`;
  - `MASSIMO_TEST_SCALE=2 go test -race -count=1 -timeout 30m ./internal/server ./internal/store`;
  - `make cross-check`; `reflow.sh --check` on `docs/api-v1.md`;
    `changelog.sh check --staged --strict`;
  - the UI suite's notifications tests (`tools/ui-test/test_notifications.py`)
    at 1100 and 390 px, the page's removal going through the route changed.
  - At the upward merge, the merging session's:
    the resolution above, then `go test -count=1` of `internal/server` and
    `internal/store` on `main`'s tree with it.

## Proposed commit message

The plan: `chore(aps): +SubscriptionRemoval v1.0`

Block 1:

```
fix(api): One's own push subscription is removed without preferences

AP SubscriptionRemoval v1.0, Block 1 (IntegrationLeftovers.D7-E, D1-A to D4-A): a caller without the capability preferences removes a push subscription made with its own session or key, with the key its session was made from or with the session made from its key, where it was refused while the subscription was still sent to: an integration whose maximum lacks preferences, a call through it whose chain lacks it, a user whose role lost it. Removing takes away only what the caller is sent, so no capability guards it; through an integration it reaches only the subscriptions made with the integration's key, never those of the user's own browsers. With preferences every removal is as before, and listing and subscribing still need it.

Key changes:
- internal/store/push.go: DeleteOwnPushSubscription removes a row of the caller's key's line in one statement
- internal/server: DELETE /api/v1/me/push/{id} registered any; without preferences it removes the caller's own alone, 404 for another
- Tests: the key's line in the store; through the API a guest, a session made from a key, an integration without preferences; the guest's 404 and the audit in TestPushSubscriptionRoutes
- Docs: docs/api-v1.md, docs/api-v1-openapi.yaml; a Fixed fragment

Assisted-by: claude-code:claude-opus-5-5
```

## Change History

- v1.0 (2026-11-29): first revision,
  from the owner's "EXEC D8-A / D7-E going onto `maint/0.17` / D7-C going onto
  `main` / PLAN++" at the completion gate of AP IntegrationLeftovers;
  IntegrationLeftovers.D7-E taken over, for 0.17 on `maint/0.17`;
  D1-A to D4-A taken with PLAN++.
