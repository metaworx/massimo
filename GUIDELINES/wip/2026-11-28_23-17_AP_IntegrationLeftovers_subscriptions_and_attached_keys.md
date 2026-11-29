# AP IntegrationLeftovers v1.1: Subscriptions, keys and notifications

## TL;DR

A push subscription made through an integration names the integration's user it
was made for and ends with that link,
and an attach revokes the old keys (Blocks 1 to 3, merged);
being notified becomes a capability of its own, `notifications` (D7-C);
for the next version, on `main`.

- Web Push, every stream and so the page's toasts → `notifications` (D9),
  where nothing asked `preferences` again
- `GET`/`POST /api/v1/me/push`, the rules `notify` → `notifications` (D7-D,
  D14); `preferences` → the settings alone
- migration 0105 → `notifications` wherever `preferences` is,
  off where it is off (D11, D12); guests without (D10)
- a role or maximum without it → its subscriptions kept and passed over,
  removed by their user (D7-E)
- levels `view`, `control` → with it (D13)
- a switch per role and per maximum, six languages
- Block 4 → on `main` once AP SubscriptionRemoval (`maint/0.17`) has merged up

### Blocks

1. Records: a subscription names its identity,
   and the link's end removes it (merged, #513)
2. Delivery: a subscription through an integration is sent to while its chain
   holds (merged, #518)
3. Attach: an attach revokes the old keys, and the new key is collected (merged,
   #514)
4. Notifications: a capability of their own, given wherever `preferences` was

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

### Decided at the plan's gate of 2026-11-29

The owner: "PLAN++ as recommended" (the NOTE "gate decisions"):
every decision below took its recommended option,
and Blocks 1 to 3 were built as written for them.

- **D1.
  Older rows, which name no identity:**
  those made through an integration before the migration,
  and any that a binary before it makes after it (it keeps `min_reader` 24).
  - **A (recommended, taken).**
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
  - **A (recommended, taken).**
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
  - **A (recommended, taken).**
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
  - **A (recommended, taken).**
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
  - **A (recommended, taken).**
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
  - **A (recommended, taken).**
    `main`, as decided, with the rest of the plan:
    the side effect needs the owner's own attach to an integration switched off
    but not revoked,
    and in 0.17 the way around it is the revoke the documents name.
  - **B.**
    `maint/0.17`, as a fix of 0.17 without a migration, merged upward.
    Costs a plan across two lines:
    its own commits go onto `maint/0.17` while one of its blocks ships in 0.17
    (MaintBranch.D5-A), its other blocks onto `main`.

### Decided at the completion gate of 2026-11-29

The owner, at the completion gate of Blocks 1 to 3 (merged, #513, #518, #514),
after an EVAL of D7:
"EXEC D8-A / D7-E going onto `maint/0.17` / D7-C going onto `main` / PLAN++".
Each block's own account is its NOTE ("how block 1 went", "how block 2 went",
"how block 3 went").

- **D7.
  A maximum with `read` but without `preferences` keeps the deliveries,**
  while the integration's own list and removal of its subscriptions answer `403`
  (the NOTE "how block 2 went", For the completion gate, 2):
  `preferences` makes a subscription and guards its list and its removal,
  and nothing asks it again at a delivery (Analysis, "For Block 4").
  - **C (taken), D folded into it.**
    A new capability `notifications`: receiving notifications,
    by push and on the event stream, and managing one's own subscriptions;
    `preferences` goes back to the user's settings alone.
    One switch per integration's maximum and per role.
    D, managing with `read`, is folded into C:
    listing one's own subscriptions follows the capability that delivers,
    and making one stays narrower than `read`, so both need `notifications`.
    Block 4, on `main`, for the next version.
  - **E (taken).**
    A subscription of one's own can always be removed:
    removal only takes away what one receives, so no capability guards it,
    only that the subscription is the caller's own.
    A plan of its own on `maint/0.17`, AP SubscriptionRemoval:
    this plan lives on `main` alone,
    and its commits would follow a 0.17 block onto `maint/0.17`
    (MaintBranch.D5-A).
    It reaches `main` by the upward merge, and Block 4 builds on `main` with it:
    `DELETE /api/v1/me/push/{id}` stays as that plan leaves it.
- **D8-A.
  The analysis of open items keeps only its newest revision.**
  Done: "chore(aps): -ANALYSIS LeftOpen items_of_retired_plans",
  on `maint/0.17`, merged upward.

### Taken with PLAN++ for the fourth block

The coordinating session's words at the restatement,
taken as the recommended options:
the page's own toasts need `notifications` too, one rule for everyone (D9);
guests stay without it (D10);
the migration gives it to every role and every integration's maximum that
delivers today, so that nothing changes for anyone (D11).
D12 to D16 are what the code shows beside them,
each taken as its recommended option.

- **D9.
  The event stream's notifications, and with them the page's toasts.**
  - **A (recommended, taken).**
    Every notification needs `notifications` wherever it goes:
    Web Push, the user's own event streams,
    which the page shows as toasts, a stream through an integration,
    and for a regular user an embedding app's deliverers;
    an integration's calls and the page are held to one rule.
    The page adds no check of its own:
    its toasts show what its stream and its service worker hand it,
    so they follow the server's.
  - **B.**
    Web Push alone; the streams as today.
    Costs a user without the capability toasted on an open page from a
    subscription made before, and two rules where D7-C names one.
- **D10.
  Guests.**
  - **A (recommended, taken).**
    The role `guest` stays without `notifications`,
    as it is without `preferences`: a guest is told nothing,
    as the documents say, and the owner gives the role both where wanted,
    one switch each.
  - **B.**
    Guests get `notifications` at the update:
    they read the house, and being told is a read.
    Costs a change at the update for every guest, against D11,
    and a notifications card for each.
- **D11.
  What the migration grants.**
  - **A (recommended, taken).**
    `notifications` for every role whose set holds `preferences` and every
    integration's maximum that holds it:
    by default manager, operator, viewer and the role `integration`,
    the ceiling, and a role of the owner's alike.
    Whoever can subscribe today still can,
    and whoever the documents say is notified still is: nothing is widened.
    A subscription whose user's role, or whose integration's maximum,
    has lost `preferences` since it was made is still sent to today,
    the store's rule reading no role and Block 2's check `read` alone (D7);
    it stays, passed over until its role or maximum holds `notifications`,
    and its user removes it (D7-E).
  - **B.**
    A, and every role and maximum without `preferences` whose users or keys hold
    a subscription: every delivery of today kept.
    Costs a widening by whatever rows exist:
    those roles and maxima gain the list and the making of subscriptions,
    D7's own case, a maximum with `read` alone,
    gets the capability C makes it lack,
    and a guest moved from another role who kept a subscription gives it to the
    role guest, against D10.
  - **C.**
    No migration: `preferences` includes `notifications` (`includes`,
    `internal/server/auth.go`).
    Costs the separation D7-C asks:
    no role keeps its settings without being notified,
    and the switch of `notifications` never takes it from a holder of
    `preferences`.
  - **D.**
    Every role and maximum holding `read`.
    Costs guests and every maximum narrowed to `read` gaining it,
    against D10 and D7.
- **D12.
  A capability switched off for every role.**
  - **A (recommended, taken).**
    Where `preferences` is switched off,
    the migration switches `notifications` off too,
    with the same time and by the same user (`capabilities_disabled`):
    what the owner switched off stays off, both halves.
  - **B.**
    `notifications` left on.
    Costs the owner's switch-off undone at the update for the half that notifies.
- **D13.
  The levels of a call through an integration.**
  - **A (recommended, taken).**
    `view` and `control` hold `notifications` beside `preferences` (`levelCaps`,
    `internal/server/onbehalf.go`):
    a call at either level is told what it is told today;
    `admin` stays unbounded.
  - **B.**
    `control` alone.
    Costs every Home Assistant user at `view` losing their notifications at the update.
- **D14.
  The rules of what notifies, the preference `notify`.**
  Written today through `PUT …/me/preferences/{key}`, so with `preferences`.
  - **A (recommended, taken).**
    `PUT` and `DELETE /api/v1/me/preferences/notify`, routes of their own,
    more specific than `…/{key}`, registered with `notifications`,
    with the same handlers; every other key stays `preferences`'s,
    and reading stays any signed-in user's.
    What notifies one is part of being notified,
    the notifications card then needs one capability,
    and the route table still guards each route, failing closed.
  - **B.**
    `…/{key}` registered for any signed-in user,
    its handler asking the key's capability,
    as `PUT …/devices/{rf}` asks by its body.
    Costs a guard the route table no longer holds, for every key.
  - **C.**
    `notify` stays `preferences`'s.
    Costs a holder of `notifications` without `preferences` told by the defaults
    and unable to change them, a line on the card in six languages to say so.
- **D15.
  The server's VAPID key, `GET /api/v1/push/vapid`.**
  - **A (recommended, taken).**
    It stays `read`'s: a public key, which keeps nothing out.
  - **B.**
    `notifications`, one capability for every route of the feature.
    Costs a route's change and its test for nothing kept out.
- **D16.
  The `min_reader` of migration 0105.**
  - **A (recommended, taken).**
    24, additive: the migration adds rows and widens lists, and drops nothing.
    A binary for 24 to 104 ignores the capability it does not know and reads
    `preferences` as notifying, as before, which is its code's, not the file's.
    A raise would make every rollback to 0.17 or to 104 a downgrade and keep
    nothing out: the down part removes `notifications`,
    and that binary notifies by `preferences` either way.
    Costs, while a rollback runs an older binary:
    its page saves no role and no maximum that holds `notifications`,
    which its server does not know (Analysis, "For Block 4"),
    as a binary of 0.17 saves no manager holding `backup.retry` since 0103.
  - **B.**
    Raised to 105, with its copy `massimo.db.before-105`.
    Costs every rollback a downgrade.

### What stays as it is

- A subscription made with a user's own session or key: sent to
  by the store's rule (its token alive,
  its user neither disabled nor past its end),
  since Block 4 while its user holds `notifications` too;
  listed and removed by its user.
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
- My settings follow `preferences` (`ui`, `schemes`, `log.seen`),
  and reading one's own preferences needs a signed-in user alone.
- Removing one's own subscription, as AP SubscriptionRemoval leaves it (D7-E).
- `server_backup_failed` for holders of `backup.retry` alone,
  never through an integration (D4-A), now beside `notifications`.
- The rules run for every user with a push subscription,
  and the deliveries decide (Block 2 left `notifyUsers` so).
- `GET /api/v1/push/vapid` for `read` (D15-A).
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

### For Block 4: where a capability is declared, granted, checked and shown

Read on `main` at "merge: maint/0.17 into main,
with the first revision of ANALYSIS LeftOpen removed", 2026-11-29,
Blocks 1 to 3 in it; read, not probed.
The line numbers are those of that tree,
before AP SubscriptionRemoval merges up.

- **Declared** (`internal/server/auth.go`):
  `capabilities` (71) is every capability in the order of the table of
  `docs/api-v1.md` ("Authentication"),
  which `TestCapabilityTableCoversRoutes` (`openapi_test.go` 248) holds to it
  row by row and to the routes registered with each;
  `validCapability` refuses any other in a role's set or a switch-off;
  `includes` (121) holds none for `preferences`.
  The page keeps two copies:
  `CAPABILITIES` in `ui/login.js` (20), whose `no-<capability>` classes hide
  what a capability alone allows,
  and `INTEGRATION_CEILING` in `ui/src/integrations/store.ts` (122),
  the maximum's switches;
  no test holds either to the server's.
  Each capability's words are `cap.<key>` in the six `ui/i18n/<lang>.json`
  (`capLabel`, `ui/src/model/cap.ts`).
- **Granted.**
  A role's set is rows of `role_capabilities`;
  `Effective` (`internal/store/roles.go` 334) gives owner every capability of
  the list by code, a disabled role none,
  and every other role its rows less those of `capabilities_disabled`.
  `preferences` was seeded by 0003 for manager, operator and viewer,
  and is the role `integration`'s by 0021,
  whose set is fixed at `integrationCeiling` (auth.go 85;
  `TestIntegrationRoleIsTheCeiling` holds the stored set to it,
  and 0022 seeded `repair` for both);
  guest holds it not, nor `integration-v0` (0021: read, setpoint, lock,
  and configure where 0012 gave it).
  The tests' copies of the seeds are `roleSets` (`capabilities_test.go` 24)
  and the store's seeded sets (`store_test.go` 161).
  An integration's maximum is `integrations.max_caps`,
  a JSON list the store writes sorted (`normalCaps`, roles.go 76),
  held within the ceiling at the approval and at `PUT` (`checkMaxCaps`,
  `integrations_api.go` 226),
  the whole ceiling at an approval without `max_caps` and `attach` (259).
  A call through an integration is bounded by its level too (`levelCaps`,
  `onbehalf.go` 49): `view` `read` and `preferences`, `control` also `setpoint`,
  `lock` and `configure`, `admin` not bounded.
- **Checked at the routes** (`internal/server/server.go` 1563 to 1570):
  `GET /api/v1/me/preferences…` for any signed-in user,
  `PUT` and `DELETE …/{key}` with `preferences`,
  `GET /api/v1/push/vapid` with `read`,
  `GET` and `POST /api/v1/me/push` with `preferences`,
  and `DELETE /api/v1/me/push/{id}` with `preferences` too,
  which AP SubscriptionRemoval frees of any capability (D7-E).
  Each answers `409` without a signed-in user (`prefUser`, `me_api.go` 36).
  The rules of what notifies are the preference `notify`,
  written by `PUT …/me/preferences/notify` through `…/{key}` (`putPreference`,
  `me_api.go` 99, which parses it and refreshes the rules):
  so the notifications card needs `preferences` twice,
  for its rules and for its subscriptions.
  The audit names each write route by its pattern (`audit.go` 131 to 134),
  and `TestAuditOfEveryWrite` holds every write route to a name.
- **Checked at the deliveries,** after Block 2:
  - the rules run for every user with a push subscription (`notifyUsers`,
    `push_api.go` 355), and a user without one is told nothing,
    on her streams neither;
  - `deliverNotification` (493) asks only of a kind of `notifyNeeds`
    (`serverbackups.go` 1460: `server_backup_failed`,
    `backup.retry`) whether its user holds the kind's capability (`userHolds`,
    1439: enabled, no integration's, of a role not disabled);
    every other kind goes to the log,
    to the user's streams (`streamNotification`, 529),
    to Web Push and to an embedding app's deliverers;
  - Web Push (`admitPush`, 416) sends to a row of a key whose holder is no
    integration's as the store's rule has it (the key alive,
    the user enabled and not past its end), and reads no capability;
    to a row of an integration's key while `admittedNow` lets its principal in,
    which asks `read`, a kind of `notifyNeeds` only where that principal holds
    its capability;
  - a stream through an integration (`subscriber.bound`, `resume.go` 47;
    `sees`, 55) gets a kind of `notifyNeeds` only where its chain holds the
    kind's capability (`heldNeeds`, `serverbackups.go` 1466),
    taken at its opening and again at each keep-alive (`server.go` 2315, 2400);
    every other stream gets what `deliverNotification` passed;
    an event names one capability its stream must hold (`event.needs`,
    `server.go` 724);
  - `userHolds` never holds for an integration's user:
    a notification for the integration's own user,
    or for the own user of an identity not linked,
    reaches its subscriptions and streams through its chain alone,
    and an embedding app's deliverers with no chain asked, as Block 2 left them.

  So `preferences` makes a subscription and lists it,
  and nothing asks it again:
  a user whose role loses it, one moved from viewer to guest among them,
  is still told by push and on the page;
  a maximum with `read` and without `preferences` keeps its rows' deliveries,
  while its list answers `403` (D7);
  and a user of a disabled role still gets every kind of no capability on her
  own subscription (the NOTE "how block 2 went", Seen and left).
- **Shown.**
  `GET /api/v1/me` lists what the caller passes the checks of (`heldCaps`,
  auth.go 147), which the page asks with `can` and `hasCap`.
  The notifications card says why a user has none (`unavailable`,
  `ui/src/notify/send.ts` 31), `notify.noCapability` naming `preferences`;
  My settings follow `preferences` (`canSync`, `login.js` 714).
  The toasts (`notifyToast`,
  `ui/notify.js`) show what the stream (`app.js` 1227) and the service worker
  hand them, asking no capability.
  A role's switches (`ui/src/admin/Roles.tsx`) and Capabilities for every role
  come from `GET /api/v1/roles`, so from the server's list;
  the maximum's, of a request and of an integration
  (`ui/src/integrations/Integrations.tsx` 48 and 127),
  from `INTEGRATION_CEILING`.
  `tools/apitypes` writes `ui/src/api.d.ts` from the OpenAPI file's schemas,
  where a capability is a plain string (`Me.capabilities`, `Role.capabilities`,
  `Capability.key`) and no schema lists them:
  nothing to write again, which `-check` holds.
  The documents:
  `docs/api-v1.md`, the table's row of `preferences` (258,
  "and be notified"), the default roles (338),
  "Preferences" (2152, which says the role integration has not `preferences`,
  as before 0021), "Notifications" (Delivery; The subscription, 2341),
  and the level of a call ("Acting for an integration's users", 1953);
  `docs/store.md` section 6 (1481, the table at 1523, 1558 and 1577);
  the capability rules' fragment, `docs/fragments/_capability-rules.md`,
  in both, which names the includes and one that is not (`reboot` and `update`);
  `docs/ui.md`, "Notifications" (1905);
  the OpenAPI file's `x-capability` of the three push routes (627, 646, 690)
  and of `PUT` and `DELETE …/{key}` (557, 583).

### For Block 4: what the migration changes in stored rows

- **The next number** of `main`'s block: 0105,
  after 0100 to 0104 on `main` at the writing.
- **`role_capabilities`:**
  a row `notifications` beside every row `preferences`:
  by default manager, operator, viewer and the role `integration`,
  a role of the owner's alike;
  guest and `integration-v0` none;
  owner holds every capability by code, without rows.
- **`integrations.max_caps`:**
  `notifications` in every list that holds `preferences`,
  sorted as `normalCaps` writes it, whatever the row's state:
  the whole ceiling stays the whole ceiling,
  and a maximum narrowed without `preferences` stays without `notifications`.
- **`capabilities_disabled`:**
  a row `notifications` where `preferences` has one,
  its time and its user taken from it.
- **Nothing else:**
  no subscription, preference or user;
  no row's `version` or `updated_at`, as 0022 and 0103 changed none:
  `roleSetUp` (`internal/store/opensetup.go` 170) takes a default role past
  its first version for one set up since the store was made,
  so a raised version would name every default role in the first regular
  user's `open_setup`.
- **What it keeps:**
  the rank rule compares the stored sets (the fragment),
  and a role's set and a maximum gain `notifications` exactly where they hold
  `preferences`, so who outranks whom,
  and which roles lie within a maximum (`users_api.go` 417), stay as they are.
- **A binary for 24 to 104** opens the file at 105 with `min_reader` 24:
  `notifications` is a capability it does not know,
  which none of its routes asks and its ceiling drops from a maximum
  (`withinIntegration`), and it lets subscribe and notifies by `preferences`,
  as before, which is its code's and not the file's.
  Its page cannot save a role or a maximum that holds `notifications`:
  the draft starts from the stored set (`useDraft`, `ui/src/admin/Roles.tsx`),
  and its server refuses the key it does not know,
  `400` with `capability_unknown` (`checkCapabilities`, `roles_api.go` 50)
  or `integration_capability_beyond` (`checkMaxCaps`);
  a set sent without it through the API is taken.
  So does a binary of 0.17 with the manager's `backup.retry` since 0103.
- **Its down part** removes the rows and the entries of the three,
  which a downgrade to 104 loses, and only that.
- **The tests' kit:**
  `additiveMigration` (`internal/store/additive_test.go`) holds every table's
  count of rows through the down part (`tableRows`),
  which this down part does not keep,
  as it removes the rows its migration added;
  `TestServerBackupsMigration` checks 0103 so, apart from the kit.
- **A backup from before 0105** is migrated in the catalogue's copy first
  (the NOTE "how block 1 went"),
  so a restore of its users or its integrations takes `notifications` with them.

### For Block 4: what changes for whom

- A holder of `preferences` today: `notifications` too, so nothing changes;
  owner by code.
- A guest: nothing, as today;
  one moved from another role who kept a subscription, still told today,
  is told no more.
- A role or a maximum without `preferences`: without `notifications`;
  its subscriptions made before, still sent to today (D7),
  are kept and passed over, and their user removes them (D7-E).
- A user of a disabled role: nothing,
  where her own subscription got every kind of no capability.
- A call through an integration at `view` or `control`: as today (D13-A).
- The page: a switch more per role and per maximum,
  the notifications card asking `notifications`.

## Implementation Plan

### Block 1: Records

Merged into `main` (#513); its account is the NOTE "how block 1 went".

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

Merged into `main` (#518); its account is the NOTE "how block 2 went".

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

Merged into `main` (#514); its account is the NOTE "how block 3 went".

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

### Block 4: Notifications

Built on `main` with AP SubscriptionRemoval in it,
once that plan's work on `maint/0.17` has merged upward (D7-E):
`DELETE /api/v1/me/push/{id}` as it leaves it.
For the next version.

- **Goal:**
  being notified is a capability of its own, `notifications`: Web Push,
  the event streams and so the page's toasts, a stream through an integration,
  the list of one's own subscriptions and the making of one,
  and the rules of what notifies; `preferences` keeps the user's settings alone;
  and the update gives `notifications` wherever `preferences` was,
  so that whoever the documents say is notified still is (D7-C, D7-D;
  D9-A to D16-A).
- **Changes:**
  1. `internal/store/migrations/0105_notifications_capability.sql`,
     the next number of `main`'s block when the block is built (0105 at the
     writing, after 0104), `min_reader` 24 (D16-A), its comment saying why,
     as 0103's and 0104's do:
     - `role_capabilities`:
       `notifications` for every role whose set holds `preferences` (D11-A);
     - `integrations.max_caps`:
       `notifications` added to every list that holds `preferences`,
       sorted as `normalCaps` writes it (D11-A);
     - `capabilities_disabled`:
       `notifications` where `preferences` is,
       with its time and its user (D12-A);
     - no row's `version` or `updated_at` changed, as 0022 and 0103 changed none
       (`roleSetUp`, `open_setup`).

     Its down part, `0105_notifications_capability.down.sql`,
     removes `notifications` from the three,
     the other entries of each list in their order,
     taking the file back to 104;
     it loses which roles, maxima and switch-offs held it, and only that.
     `store.sql` made again (`TestStoreSQL`).
  2. `internal/server/auth.go`:
     `notifications` after `preferences` in `capabilities` and in
     `integrationCeiling`, their comments naming it; no include (D11-A).
  3. `internal/server/onbehalf.go`, `levelCaps`:
     `notifications` at `view` and at `control` (D13-A).
  4. The routes (`internal/server/server.go`):
     `GET` and `POST /api/v1/me/push` with `notifications` (D7-D);
     `DELETE /api/v1/me/push/{id}` as AP SubscriptionRemoval leaves it;
     `PUT` and `DELETE /api/v1/me/preferences/notify`,
     routes of their own with `notifications` and the handlers of `…/{key}`,
     which keeps `preferences` (D14-A);
     `GET /api/v1/push/vapid` with `read` (D15-A).
     `internal/server/audit.go` names the two new patterns
     `preference.set` and `preference.delete`, as `…/{key}`'s.
  5. The deliveries, one rule (D9-A):
     - `deliverNotification`:
       a regular user who does not hold `notifications` (`userHolds`) is handed
       nothing: no line of the log, no stream, no Web Push,
       no embedding app's deliverer;
       a kind of `notifyNeeds` needs its own capability beside it, as before;
       an integration's user, whom `userHolds` never takes,
       is left to its chain at the subscription and at the stream;
     - `admitPush`:
       a row of a key whose holder is no integration's while the row's user
       holds `notifications` (`userHolds`),
       so that Web Push holds every row to the same rule wherever it is called
       from;
       a row of an integration's key while the principal `admittedNow` gives
       holds `notifications`; a kind of `notifyNeeds` with its own beside it;
     - a stream through an integration:
       `heldNeeds` takes `notifications` beside the capabilities of `notifyNeeds`,
       an event names every capability its stream must hold (`event.needs`,
       `notifications` for every notification and a kind's own beside it),
       and `sees` gives a bound stream a notification only where it holds each;
     - `notifyUsers` unchanged:
       the rules run for a user with a subscription, and the deliveries decide.
  6. The page (`internal/server/ui/`):
     `notifications` after `preferences` in `CAPABILITIES` (`login.js`)
     and in `INTEGRATION_CEILING` (`src/integrations/store.ts`),
     so that a role's set and an integration's maximum show a switch for it;
     `src/notify/send.ts`, `unavailable`, asks `notifications`;
     `cap.notifications` (in English "be notified, by push and on the page")
     and `notify.noCapability` naming `notifications`,
     in all six `ui/i18n/<lang>.json` (FR/IT/NL/PL machine-translated and marked);
     `canSync` and My settings stay with `preferences`;
     the toasts unchanged, following what the server sends.
- **Tests:**
  `internal/store`: 0105 over a file at 104 (the kit's `migrationsUpTo`)
  holding the default roles, `integration-v0`,
  a role of the owner's with `preferences` and one without,
  integrations whose maximum is the whole ceiling, `read` and `preferences`,
  `read` and `setpoint`, and a pending request's empty list,
  and `preferences` switched off:
  `notifications` exactly beside `preferences` in each, the lists sorted,
  no version changed;
  binaries for 104, 26 and 100 open the file;
  its down part takes it back to the schema of 104 with every row of the file
  at 104 as it was, as `TestServerBackupsMigration` checks 0103
  (the kit's `additiveMigration` holds every row through a down part,
  which this one removes);
  `TestMigratesReleasedStores` and `TestReleasedStoresDownAgain` as they are;
  the seeded sets (`store_test.go`) with `notifications`.
  `internal/server`: `roleSets` and `TestIntegrationRoleIsTheCeiling` with it;
  the routes:
  a viewer whose role loses `notifications` refused `GET`
  and `POST /api/v1/me/push` and `PUT …/me/preferences/notify` (`403`,
  `capability_required` naming it), keeping `PUT …/me/preferences/ui`;
  a role with `notifications` and without `preferences` the other way round;
  the guest refused all three; Web Push (`deliveredTo`):
  a viewer's own row sent to, then not once her role loses `notifications`,
  again once she has it back;
  nothing for anyone but the owner while `notifications` is switched off for
  every role; her stream:
  its next notification the one sent after the capability came back
  (`TestCapabilityNotificationOnAStreamOfNoIntegration`'s way);
  through the integration,
  a maximum without `notifications` (`read` and `preferences`):
  its rows passed over, its stream for the linked user without the notification,
  its `GET` and `POST` `403`; a call at `view` with it;
  in `TestPushThroughIntegrationWhileItsCallIsLetIn`,
  "the linked user's role disabled" now leaves her own row nothing too,
  as D9-A makes true (the NOTE "how block 2 went", Seen and left);
  the tests that subscribe take `notifications` in their maxima and roles
  (`push_integration_test.go`, `push_api_test.go`, `linked_removal_test.go`,
  `integrations_test.go`, `errcodes_users_test.go`, `users_api_test.go`);
  `TestCapabilityTableCoversRoutes`,
  `TestOpenAPICoversRoutes` and `TestAuditOfEveryWrite` as they are;
  a test that holds `CAPABILITIES` and `INTEGRATION_CEILING` to `capabilities`
  and `integrationCeiling`, which no test held.
  `tools/ui-test/`: in `test_notifications.py`,
  a user with `preferences` and without `notifications` shown the line,
  one with `notifications` and without `preferences` shown the rules,
  a rule changed sent (`PUT …/me/preferences/notify`),
  the guest's line in its new words,
  and the backup rule's test with `notifications`;
  the stub of a viewer (`helpers.py`, `VIEWER`) and the operator's switches
  (`test_users.py`, eight) as the seeds now have them;
  in `test_integrations.py`, the maximum's switch for `notifications`.
  Each seen failing before the change.
- **Documents:**
  `docs/api-v1.md`: the table, a row `notifications` after `preferences`,
  `preferences`' row the settings alone;
  the default roles (`guest` without preferences and notifications,
  `viewer` reads and is notified); "Preferences": writing needs `preferences`,
  the key `notify` `notifications`, which the role integration has too,
  where the paragraph says it has not; "Notifications": its opening,
  Delivery and The subscription, a user told only while holding `notifications`,
  by push and on her streams, through an integration where the chain holds it,
  and the routes' capabilities,
  the sentence as AP SubscriptionRemoval leaves it;
  "Acting for an integration's users", the level: `view` reads,
  keeps its settings and is notified.
  `docs/api-v1-openapi.yaml`:
  `x-capability` of `GET` and `POST /api/v1/me/push`,
  `/api/v1/me/preferences/notify` with `PUT` and `DELETE`,
  `…/{key}`'s descriptions.
  `docs/store.md`: section 6, the table's row, `notifications` with 0105,
  the paragraph beside `preferences`' and `guest` without both;
  "Migrations", 0105's paragraph after 0104's.
  The capability rules' fragment (`docs/fragments/_capability-rules.md`):
  one sentence,
  that `preferences` and `notifications` include neither the other,
  synced into both documents (`sync-docs.sh`).
  `docs/ui.md`: "Notifications", for a role with `notifications`;
  the roles' and the maximum's switches are "a switch per capability" already.
- **CHANGELOG:**
  `CHANGELOG.d/Changed/claude-integrationleftovers-notifications-capability.md`:
  "- Notifications need a capability of their own, `notifications`,
  which the update gives every role and integration that had `preferences`."
- **Commit:**
  `feat(server): Notifications need a capability of their own`
- **Verification,** each by its exit code:
  - `make ui`; `make ui-check`; `gofmt -l .` printing nothing;
    `go vet ./...` for linux, windows and darwin;
    `go run ./tools/apitypes -check`;
  - `MASSIMO_ENV_FILE=/dev/null go test -count=1` of `internal/store`,
    `internal/server`, `internal/push`, `internal/notify`, `internal/serve`,
    `internal/serverbackup`, `internal/testkit/storekit`, `cmd/massimo`
    and `tools/identifiers`;
  - `MASSIMO_TEST_SCALE=2 go test -race -count=1 -timeout 30m ./internal/store ./internal/server ./internal/notify`;
  - `make cross-check`; `bash GUIDELINES/shared/tools/sync-docs.sh --check`;
    `reflow.sh --check` on `docs/api-v1.md`, `docs/store.md`, `docs/ui.md`
    and the fragment; `changelog.sh check --staged --strict`;
  - the UI suite's `test_notifications.py`, `test_integrations.py`,
    `test_users.py` and `test_parts_guard.py` in all four cases,
    1100 and 390 px in both languages,
    and the whole suite once in `1100-en`:
    the capability lists, the card's line and the switches are the page's.

  Nothing of the app changes, so no emulator run is the block's.

## Proposed commit message

The plan: `chore(aps): +IntegrationLeftovers v1.0`,
then `chore(aps): IntegrationLeftovers v1.1`:

```
chore(aps): IntegrationLeftovers v1.1

AP IntegrationLeftovers v1.1 takes the owner's decisions at the completion gate of 2026-11-29, Blocks 1 to 3 merged (#513, #518, #514), after an EVAL of D7, a maximum with read but without preferences that keeps its deliveries: "EXEC D8-A / D7-E going onto maint/0.17 / D7-C going onto main / PLAN++". Block 4 makes being notified a capability of its own, notifications, for Web Push, the event streams and the page's toasts, one's own subscriptions listed and made, and the rules of what notifies, preferences keeping the settings alone; migration 0105 gives it to every role and integration's maximum that holds preferences, so that whoever the documents say is notified still is (D7-C with D7-D, D9-A to D16-A by PLAN++). D7-E, a subscription of one's own always removable, is AP SubscriptionRemoval on maint/0.17, which Block 4 builds on once it has merged up; D8-A is done. On main, where its work goes.

Key changes:
- GUIDELINES/wip/2026-11-28_23-17_AP_IntegrationLeftovers_subscriptions_and_attached_keys.md: D7-C, D7-E and D8-A decided, D9 to D16, the Analysis for Block 4, Block 4; D1 to D6 marked taken, Blocks 1 to 3 marked merged

File-revision-v1: GUIDELINES/wip/2026-11-28_23-17_AP_IntegrationLeftovers_subscriptions_and_attached_keys.md::v1.1::2026-11-29::All::Block 4, the capability notifications, D7-C, D7-E, D8-A and D9 to D16, by PLAN++
Assisted-by: claude-code:claude-opus-5-5
```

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

Block 4:

```
feat(server): Notifications need a capability of their own

AP IntegrationLeftovers v1.1, Block 4 (D7-C, D7-D, D9-A to D16-A): being notified is a capability of its own, notifications: Web Push, a user's event streams and so the page's toasts, a stream through an integration, the list of one's own subscriptions, a new one, and the rules of what notifies, PUT and DELETE /api/v1/me/preferences/notify, where preferences made a subscription and nothing asked it again; preferences keeps the user's settings alone. Migration 0105 gives notifications to every role and every integration's maximum that holds preferences, switched off where preferences is, keeping min_reader 24, so that whoever the documents say is notified still is; a subscription whose role or maximum lacks it is kept and passed over, those of a maximum with read alone, whose deliveries went on, among them.

Key changes:
- internal/store: migration 0105 and its down part
- internal/server: the capability in the list, the ceiling and the levels view and control; the push routes and the notify rules' own routes with it; Web Push and the streams held to it
- internal/server/ui: the capability lists, the notifications card and the texts in six languages
- Tests: the migration and its down part; the routes, the deliveries and the streams with and without it, through an integration too; the page's lists held to the server's
- Docs: docs/api-v1.md, docs/api-v1-openapi.yaml, docs/store.md, docs/ui.md, the capability rules' fragment; a Changed fragment

Assisted-by: claude-code:claude-opus-5-5
```

## Change History

- v1.0 (2026-11-28): first revision,
  from the owner's "PLAN+ D3-A (push subscriptions made through an integration)
  and D5-A in the same commit" at the completion gate of AP LinkedRemoval,
  retired the same day; LinkedRemoval.D3-A and D5-A taken over; D1 to D6 open.
- v1.1 (2026-11-29): Block 4, the capability `notifications` (D7-C,
  D7-D folded into it), with D9 to D16 taken with PLAN++;
  D7-E as AP SubscriptionRemoval on `maint/0.17`, which Block 4 builds on;
  D8-A done; from the owner's "EXEC D8-A / D7-E going onto `maint/0.17` /
  D7-C going onto `main` / PLAN++" at the completion gate of Blocks 1 to 3,
  merged (#513, #518, #514);
  D1-A to D6-A of the plan's gate (the NOTE "gate decisions") marked taken.
