# AP IntegrationLeftovers v1.3: Subscriptions, keys and notifications

## TL;DR

Subscriptions through an integration end with their link and follow its chain,
an attach revokes the old keys,
being notified is a capability of its own (Blocks 1 to 4, merged);
Block 5, on `main` of 2026-12-07, takes what the gate of 2026-11-30 left,
D35 to D41 as recommended.

- a stream's set at a keep-alive → tested through `notifications` (D19, D35)
- push test → integration's user, linked user past their end (D20)
- an integration's user → told only where its chain, but key and level,
  lets it (D33, D36); a user past their end → told nothing (D37)
- each key an attach or a revoke revokes → a `token.revoke` row (D29, D39,
  D40)
- UI kit's `stub_me` → serves the personal page, `viewer1` made (D23, D38)
- `stillRefused` → the `403`'s code and text too (SubscriptionRemoval.D6)
- changelog → the update's removal of older subscriptions (D34)
- downgrade run → a rollback to `maint/0.17`'s binary and back, a NOTE (D21,
  D41)

### Blocks

1. Records: a subscription names its identity,
   and the link's end removes it (merged, #513)
2. Delivery: a subscription through an integration is sent to while its chain
   holds (merged, #518)
3. Attach: an attach revokes the old keys, and the new key is collected (merged,
   #514)
4. Notifications: a capability of their own,
   given wherever `preferences` was (merged, #530)
5. Leftovers: the gate's tests, who is told, the audit of revoked keys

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

### Decided at the completion gate of 2026-11-30

The owner, at the completion gate of Block 4 (merged, #530) and after it,
took each decision below,
from what the four NOTEs ("how block 1 went" to "how block 4 went") left
under "Seen and left" and "For the completion gate";
then, 2026-12-04, "PLAN+ as recommended":
Block 5 on `main` holds D19, D20, D23, D29, D33, D34 and SubscriptionRemoval.D6,
and D21 is a run after it, recorded in a NOTE, not a block.

- **D17-A.
  A role or an integration's maximum with `read` but without `preferences` is
  told nothing since Block 4** (the NOTE "how block 4 went",
  For the completion gate, 1): left;
  the owner switches `notifications` on where it is wanted,
  and its subscriptions, kept and passed over, are sent to again.
- **D18-C.
  Subscriptions without an identity that an older binary leaves in a store at
  0104 or later** (the NOTE "how block 1 went", Seen and left;
  SubscriptionRemoval's NOTE, For the completion gate, 2): dropped;
  none is sent to (Block 2), the linked user can remove them,
  and the integration's next subscription of the endpoint makes one whole.
- **D19-A.
  The keep-alive's refresh of an integration stream's capability set**
  (the NOTE "how block 2 went", For the completion gate, 1):
  made testable, and tested;
  it was shown by a probe alone, as `notifyNeeds` is a package map a parallel
  test cannot change.
  Block 5; how, D35.
- **D20-A.
  A push test where the integration's user, and the linked user,
  are past their end date** (the NOTE "how block 2 went", Seen and left):
  the documents name the end, and no push test set it.
  Block 5.
- **D21-A.
  `massimo store downgrade` across 0105 and 0104, run once on a test store**
  (the NOTE "how block 1 went", For the completion gate, 3):
  the tests ran the down parts alone, never the command;
  a run after Block 5, recorded in a NOTE; how, D41.
- **D22.
  The flaky `TestNewerWriteReplaces`** (the NOTE "how block 4 went",
  Seen and left): sent to the session "Fix flaky tests"; done,
  and not this plan's.
- **D23-A.
  The UI kit's `stub_me` serves the personal page** (the NOTE "how block 4
  went", Seen and left): its user is not in the store,
  so My profile's read answers `404`, which the guard fails.
  Block 5; how, D38.
- **D24-C.
  A link that ends between the check and the send** lets one notification
  through, within milliseconds (the NOTE "how block 2 went", Seen and left):
  dropped.
- **D25-C.
  A delivery just before a keep-alive's refresh** uses the stream's old set,
  for at most one keep-alive (30 s),
  the window in which a stream ends (the NOTE "how block 2 went",
  Seen and left): dropped.
- **D26-C.
  The replay's set of kinds, read a few milliseconds before its lock,**
  so that no store read runs under it;
  a change of the role in between is not seen by that one replay
  (the NOTE "how block 4 went", Seen and left): dropped.
- **D27-C.
  An attach never collected leaves the integration without a key** until the
  owner approves another request,
  D5-A's cost as the plan has it (the NOTE "how block 3 went", Seen and left):
  dropped.
- **D28-C.
  An integration attached under 0.17 keeps its old key until its next attach**:
  that key may be its only working one, and **Revoke** ends it,
  as for any integration (the NOTE "how block 3 went", For the completion gate,
  2): dropped.
- **D29-A.
  An audit row `token.revoke` per key revoked by an attach and by an
  integration's revoke, naming the key and the cause,
  on both paths** (the NOTE "how block 3 went", For the completion gate, 3):
  today the approval writes `integration.approve` alone,
  and `DELETE` `integration.revoke` alone.
  Block 5; how, D39.
- **D30-C.
  The second half of `principal.throughIntegration()`,**
  its user an integration's where the principal names no integration,
  stays: it guards a key an integration's user holds from an earlier version
  (the NOTE "how block 2 went", Seen and left).
- **D31-C. 0105 gives `notifications` to a soft-deleted role too,** which is
  harmless (the NOTE "how block 4 went", Seen and left): dropped.
- **D32-C.
  The classes `no-passwords` and `no-notifications`,** which `CAPABILITIES` sets
  and no rule or markup uses,
  so that nothing shows (the NOTE "how block 4 went", Seen and left): dropped.
- **D33-A.
  For an integration's own user, or one of its users linked to nobody,
  `notifiable` also asks what needs no key or level** (the NOTE "how block 4
  went", For the completion gate, 4): the integration active,
  its maximum holding `notifications` and the kind's own capability,
  the user enabled and not past its end;
  so that nothing is logged or handed to a deliverer for a notification nobody
  gets.
  Block 5; how far, D36.
- **D34-A.
  A second changelog bullet:
  the update removes the push subscriptions an integration made for its users
  before,
  and the integration's next subscription makes them anew** (the NOTE "how block
  1 went", Seen and left): Block 1's fragment does not say so.
  Block 5.
- **SubscriptionRemoval.D5-C.
  Two integration users linked to one Massimo user remove each other's
  subscriptions on 0.17** (that plan's NOTE, For the completion gate, 1):
  dropped; D1-A's cost there,
  and `main` tells them apart by the identity a row names.
- **SubscriptionRemoval.D6-A.
  Its test's `stillRefused` checks the `403`'s text too,
  not its status alone** (that plan's NOTE, Seen and left):
  the test file is on `main` as well,
  so the line is built in this plan's Block 5 on `main`;
  the NOTE beside that plan which records D5-C and D6-A names this block.

### Taken with PLAN++ for Block 5

The owner, 2026-12-07, at the plan's gate of v1.2:
"PLAN++ as recommended but based on the updated main".
D35 to D39, what the code of 2026-12-04 left open beside the decisions above,
took their recommended options;
D40 and D41 are what `main` of 2026-12-07 shows beside them,
each taken as its recommended option (Analysis, "For Block 5").

- **D35.
  How the refresh is tested (D19-A).**
  - **A (recommended, taken).**
    Through `notifications`:
    since Block 4 the set a bound stream takes (`heldNeeds`) holds it,
    and it lies inside the ceiling,
    so a test narrows the integration's maximum while the stream runs and has it
    ask (`keepAlive`); the refresh replaces the whole set,
    so no kind of `notifyNeeds` is needed for it.
    `notifyNeeds` stays a package map, and no shipped code changes.
  - **B.**
    A, and `notifyNeeds` a field of the server,
    so that a test can put a kind behind a capability inside the ceiling,
    as the probe of Block 2 put `update` behind `setpoint`.
    Costs `notifyCaps`, `heldNeeds`, `toldKinds` and `subscriber.replays` each
    taking the server's map,
    for a kind that no notification of today is.
  - **C.**
    B alone.
    Costs B's change, and leaves `notifications`,
    the one capability of the set a maximum can take away today,
    untested at the refresh.
- **D36.
  How far `notifiable` reads the chain for an integration's user (D33-A).**
  - **A (recommended, taken).**
    Everything a call of it needs but the key and the level:
    beside D33's list, the user's role not disabled,
    and its set within the role `integration` and the maximum
    (`withinIntegration`) holding `notifications` and the kind's own capability,
    as `principalFor` and `actingFor` narrow a call;
    for the user of one of its identities,
    the integration's own user, the key's holder, enabled,
    not past its end and of a role not disabled, as `principalFor` reads it.
    So it is logged and handed on exactly where some call of it could be told;
    `server_backup_failed` stays never, the ceiling holding no `backup.retry`.
  - **B.**
    D33's list alone: the integration, its maximum, the user.
    Costs a user of a disabled role,
    or of a role narrowed without `notifications`,
    or of an integration whose own user is disabled,
    still logged and handed to an embedding app's deliverers,
    while every subscription and stream of it is refused.
- **D37.
  A regular user past their end date.**
  `holds` asks whether they are disabled and of a role not disabled,
  not whether they are past their end, which `principalFor` refuses too;
  Web Push sends them nothing by the store's rule,
  but their rules run on until a subscription or the rules change,
  and `notifiable` lets the log's line,
  their open streams until their next keep-alive,
  and an embedding app's deliverers have what they decide (Analysis,
  "For Block 5").
  - **A (recommended, taken).**
    `holds` refuses a user past their end, as `principalFor` does:
    D33-A's "not past its end" for every user,
    and the documents' "told nothing" for them too.
  - **B.**
    Left.
    Costs a guest past their end date still in the log's `notification` lines and
    handed to an app that embeds the server.
- **D38.
  How `stub_me` serves the personal page (D23-A).**
  - **A (recommended, taken).**
    `run.sh` creates `viewer1`, the user `VIEWER` names,
    with the role viewer and a password,
    in every set beside `operator` and `guest1`:
    My profile's reads of the stubbed user answer as for a real one,
    and `stub_me` stubs `/me` alone, as now.
    Costs a user more in every set, which the whole suite's run shows.
  - **B.**
    `stub_me` also answers My profile's reads of its user (`…/tokens` and
    `…/identities` under `/api/v1/users/viewer1`) with empty lists.
    Costs a stub for each read the personal page adds,
    and a profile drawn from stubs.
  - **C.**
    `VIEWER` names `guest1`, the runner's guest.
    Costs a stub that says viewer for a user the store holds as a guest,
    so that a write through My profile is a guest's.
- **D39.
  Where the rows of D29-A come from, and what they name.**
  - **A (recommended, taken).**
    `ApproveIntegration` with `attach`,
    since AP KeyLife the store's `ApproveIntegrationFrom` (D40),
    and `RevokeIntegration` return the keys they revoked,
    read in their transaction (`revokeTokensOf`): each key's id, uuid,
    label and heirs.
    The handler writes, beside the request's own row,
    one row `token.revoke` per key, its target `token:<id>`,
    with the request's principal, address and time, result `ok`,
    and in `detail` the cause, `integration.approve` or `integration.revoke`,
    the integration's uuid and the key's heirs,
    as the API's revoke names them (`revoked`);
    and the Info line `token revoked` for each.
    None where the call failed and its transaction rolled back.
    Costs the calls' signatures, which D40 names.
  - **B.**
    The store writes the rows in the transaction.
    One write with the revoke,
    but the store writes no row of a request today,
    and knows neither its address nor its principal.
  - **C.**
    The request's own row names the revoked keys in its `detail`,
    no row of their own.
    Costs D29-A's row per key:
    a search of the audit by `token:<id>` misses them.
- **D40.
  Which of the approval's calls return the keys (D39-A).**
  Since AP KeyLife (its D25-A, D44-A) the approval is `ApproveIntegrationFrom`,
  which the handler calls with `key_from_request`,
  and `ApproveIntegration` is its wrapper without it,
  which the tests alone call, 33 times, and nothing shipped.
  - **A (recommended, taken).**
    `ApproveIntegrationFrom` and `RevokeIntegration` return the keys;
    `ApproveIntegration` keeps its signature and leaves them out.
    Costs the two calls' callers, the two handlers, the wrapper and 9 tests,
    and a wrapper that drops a value:
    a test of the keys an attach revokes calls `ApproveIntegrationFrom`.
  - **B.**
    All three return them, as D39-A had it for two.
    Costs 33 calls of the tests more, in `internal/store`, `internal/server` and
    `cmd/massimo`, for a value none of them reads.
- **D41.
  The run of D21-A.**
  `massimo store downgrade -to <N>` undoes only the migrations from the first
  whose `min_reader` is above N, and leaves the additive ones before it,
  which N's binary reads (`store.Downgrade`; `docs/store.md` section 5,
  "Migrations"); every migration from 0024 to 0109 has `min_reader` 24,
  so on a file of `main` it answers "nothing to do" for every N from 24 on,
  and `-to 104` and `-to 103` cross nothing (`TestDowngradeNothingToDo`).
  A binary for 103 or 104, and one of `maint/0.17` (schema 26),
  opens the file as it is, a newer additive file;
  the down parts of 0105 and 0104 run in the tests alone (Analysis,
  "For Block 5").
  - **A (recommended, taken).**
    The run is the rollback as a box has it: on the test store at 109,
    `store downgrade -to 104`, `-to 103` and `-to 26`, each "nothing to do",
    no copy made;
    then a binary of `maint/0.17` serves the file on the loopback with the fake
    Cube, and `main`'s binary serves it again; each step's `store info`,
    and what each binary reads, in the NOTE.
    So D21-A's question, whether a rollback across 0104 and 0105 holds,
    is answered by what a rollback runs.
  - **B.**
    No run: the NOTE records that the command leaves a file of additive
    migrations as it is, by its rule and its test,
    and that the down parts are the tests'.
    Costs D21-A's run on a store:
    no binary of 0.17 opens a file of `main` before a box's rollback does.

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
- A role or a maximum without `notifications`,
  whatever it holds besides (D17-A).
- A subscription naming no identity that an older binary wrote (D18-C).
- The windows of a delivery:
  a link that ends between the check and the send (D24-C),
  a delivery before a keep-alive's refresh (D25-C),
  the replay's kinds read before its lock (D26-C).
- An attach never collected (D27-C), the old key of an integration attached
  under 0.17 (D28-C).
- The second half of the principal's `throughIntegration` (D30-C),
  0105's rows for a soft-deleted role (D31-C), the classes no rule uses (D32-C).
- `notifyNeeds`, a package map (D35-A).
- The collection's revoke of a key its request's collection made and nobody
  used, again after a lost answer: no row of its own,
  D29-A naming the attach and the revoke.
- `ApproveIntegration`'s signature, the tests' wrapper (D40-A).
- `massimo store downgrade`,
  which leaves a file of additive migrations as it is (D41-A).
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
  their own browser's endpoint included, and `DELETE` removes theirs (the probe,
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
    on their streams neither;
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
  and a user of a disabled role still gets every kind of no capability on their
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
  where their own subscription got every kind of no capability.
- A call through an integration at `view` or `control`: as today (D13-A).
- The page: a switch more per role and per maximum,
  the notifications card asking `notifications`.

### For Block 5: what the gate left, in today's code

Read on `main` at "style(docs): main's documents' lines break", 2026-12-04,
Blocks 1 to 4 and AP SubscriptionRemoval in it;
read again on `main` at "merge: maint/0.17 into main,
with NOTE SubscriptionRemoval v1.0, gate decisions", 2026-12-07,
with AP KeyLife's Blocks 6 to 12, AP SteadyTests' Blocks 33 to 44 and 49 to 51,
AP ErrorCauses' Blocks 1 to 5 and AP FailedSignIns' Blocks 1 to 3 in it;
read, not probed.
The paths are under `internal/server/` unless named in full.

- **The refresh at a keep-alive (D19, D35):**
  `events` (`server.go` 2345) gives a stream through an integration its set as
  it opens, `holds: heldNeeds(p)`,
  and its `keepAlive` (2423) asks `admittedNow`,
  since AP KeyLife the key's list of addresses too (`keyFromRefused`),
  and takes `heldNeeds(q)` again under `subsMu`;
  `heldNeeds` (`serverbackups.go` 1634) holds `notifications` since Block 4,
  and each capability of `notifyNeeds` the principal has;
  `sees` (`resume.go` 61) gives a bound stream a notification only where
  `holdsAll(ev.needs)`.
  So a maximum narrowed to drop `notifications` while it keeps `read` keeps the
  stream and holds its notifications back from the next keep-alive on.
  The kit has what a test needs: `keepAliveByTest` and `keepAlive`
  (`stream_admit_test.go` 84, 98) have every stream ask at once and wait for
  each one's answer.
  `TestNotificationsThroughIntegrationFollowItsChain`
  (`notifications_capability_test.go` 261) opens its streams again after each
  change of the maximum, so it holds the set taken at the opening;
  no test fails with the refresh cut.
  A maximum widened again asks for the password since AP KeyLife
  (`putIntegration`, `asks`),
  which the tests' servers leave off (`storeOptions`, `asksOff`).
- **The ends of the users at a push (D20):**
  `admitPush` (`push_api.go` 429) hands a row made with an integration's key to
  `admittedNow` (`auth.go` 1112),
  where `principalFor` (1043) refuses the key's holder past its end,
  and `actingFor` (`onbehalf.go` 216) the integration's user and the linked user
  past theirs, as a disabling.
  `TestPushThroughIntegrationWhileItsCallIsLetIn`,
  `push_integration_test.go` 200, disables each in turn, and sets no end;
  a test sets one with `UpdateUser` and a time passed,
  which the API refuses (`capabilities_test.go` 424).
- **`notifiable` and an integration's user (D33, D36):**
  `deliverNotification` (`push_api.go` 518) asks `notifiable` (557) before the
  log's line (`logNotification`, 623), the user's streams,
  Web Push and `opts.Deliverers`.
  For a user with an `IntegrationID` it answers every kind outside
  `notifyNeeds`, and reads nothing more.
  Such a user gets a delivery where the store's rule lets one of its
  subscriptions through (`notifyUsers`, 365):
  the integration's own user, by one made with its key without the header,
  and the user of an identity linked to nobody;
  a linked identity's subscriptions are its linked user's.
  So with the integration disabled, its maximum without `notifications`,
  or the user disabled,
  the log keeps its `notification` line and an embedding app's deliverers take
  it, while `admitPush` and the bound streams refuse it.
  What a call needs beside its key, the key's addresses among it,
  and its level:
  the user enabled, not past its end, of a role not disabled,
  its role's set within `withinIntegration` (`onbehalf.go` 147);
  the integration active (`principalFor`; `stillActsFor`, 276);
  and for an identity's user the key's holder, the integration's own user,
  as `principalFor` reads it.
  One test hands an integration's own user a notification:
  `TestNotificationsThroughIntegrationFollowItsChain` (313),
  which expects its own subscription passed over, a line of the push's log,
  while the maximum lacks `notifications`.
- **`holds` and the end (D37):**
  `holds` (`serverbackups.go` 1594) refuses a disabled user and an
  integration's, reads the role by `Effective`, and asks nothing of `ExpiresAt`;
  `principalFor` refuses `Expired(now)`,
  and the store's rule of Web Push passes over a user past their end
  (`PushSubscriptions`, `internal/store/push.go`).
  Nothing of `main` since refuses them elsewhere:
  `Expired` is read by the sign-in, `principalFor`, `actingFor` and the
  provider's sign-in alone.
  The rules read their users by that rule (`notifyUsers`) only when a
  subscription or the rules change (`refreshNotify`), not when an end passes,
  so a user whose end passed keeps their rules,
  and `deliverNotification` hands them what `notifiable` lets through:
  the log's line, an embedding app's deliverers,
  and their streams until their next keep-alive ends them.
  `docs/api-v1.md` ("Notifications") says a regular user "who is disabled or of
  a disabled role" is told nothing.
- **The keys an attach and a revoke revoke (D29, D39, D40):**
  since AP KeyLife the approval is `ApproveIntegrationFrom`
  (`internal/store/integrations.go` 262), which holds the integration's key to
  the request's address where asked (`key_from_request`,
  `ErrRequestFromUnknown` before anything is revoked);
  `ApproveIntegration` (251) is its wrapper without it,
  called by the tests alone.
  With `attach` it and `RevokeIntegration` (627) call `revokeTokensOf` (367),
  which revokes every live token of the integration's own user by `revokeToken`
  (`internal/store/tokens.go`), with its sessions,
  its heirs and its push subscriptions, and returns nothing;
  `liveTokensOf` lists each by its id alone.
  The handlers (`integrations_api.go`, `approveIntegration` 248,
  `deleteIntegration` 402) write nothing of them;
  the approval asks for the password before the store's call (`asks`,
  `askGive`), the revoke never.
  The audit is one row per request (`endAudit`, `audit.go` 480),
  `integration.approve` or `integration.revoke` (118, 123).
  The API's revoke of one token (`deleteToken`,
  `users_api.go` 1301) is `token.revoke`, target `token:<id>` (`pathTarget`),
  its heirs named in its change line's subject (`tokenSubject`: id, uuid,
  label, user) and in the Info line `token revoked` (`revoked`, 1616).
  A row of no request has its precedent in the command line's
  (`cmd/massimo/user.go`, `audit`, the remote `cli`).
  `TestAuditOfEveryWrite` holds the routes to names, not rows a handler adds,
  and no test reads a row `integration.approve` or `integration.revoke`.
  The tests call `ApproveIntegration` 33 times,
  in `internal/store`, `internal/server` and `cmd/massimo`,
  `ApproveIntegrationFrom` twice (`internal/store/key_from_test.go`)
  and `RevokeIntegration` 7 times.
- **The UI kit (D23, D38):**
  `stub_me` (`tools/ui-test/helpers.py` 1716) answers `/me` with `VIEWER`
  (1712), the user `viewer1`, which no set holds:
  `run.sh` creates `operator` and `guest1` in each (360 to 372),
  by `massimo user add`,
  after the owner's password set through the API (`owner_password`, AP KeyLife,
  its D41-A).
  My profile reads the user and its sessions and identities by its name
  (`userPath`, `ui/src/shared/account.ts`, `ui/src/profile/send.ts`),
  `404` for `viewer1`, and the guard fails a console error (`conftest.py`).
  So the three tests of `test_notifications.py` that stub a capability set
  (358 to 415) stub `/me` with their file's `GUEST`, `guest1`;
  Block 4's builder saw them fail on `stub_me`.
  The tests' front page lists `stub_me` as "the page signed in with given
  capabilities, without a user made on the server" (`docs/testing.md`),
  and the kit's README says the runner adds "the operator and the guest".
- **`stillRefused` (SubscriptionRemoval.D6):**
  `push_removal_test.go` 75 asks only the status of `GET`
  and `POST /api/v1/me/push`, at four steps:
  a guest with the session made from their key,
  through the integration for a user made a guest,
  and with the maximum narrowed, through it and without the header.
  Since Block 4 each is `403` `capability "notifications" required`
  (`codeCapabilityRequired`, the code `capability_required`),
  which `TestNotificationsRoutes` checks by `isRefusal`
  (`errcodes_users_test.go`): the status, the code, its parameter and the text.
- **`CHANGELOG.d/` (D34):**
  the plan's five fragments are unreleased,
  four under Security (the link, the chain, the attach's old key,
  the attach's maximum) and one under Changed (the capability);
  none says that the update removes the older subscriptions (D1-A).
- **The store's schema:**
  0109 is the newest migration (AP KeyLife's 0106, 0108 and 0109,
  AP ErrorCauses' 0107), and Block 5 needs none.
- **The downgrade (D21, D41):**
  `massimo store downgrade -to <N>` (`cmd/massimo/store.go`,
  `store.Downgrade`) undoes, newest first,
  the migrations from the first whose `min_reader` is above N up to the file's
  version, and keeps the file as it was as `massimo.db.before-downgrade-<N>`;
  where the file's `min_reader` is N or below it answers "nothing to do",
  makes no copy and changes nothing (`TestDowngradeNothingToDo`).
  Every migration from 0024 to 0109 has `min_reader` 24,
  0104 and 0105 as D1 and D16-A have it,
  so `-to 104` and `-to 103` cross nothing.
  A binary whose schema is below the file's opens a newer additive file as it
  is ("store is at a newer schema version, opened as it is"):
  one of `maint/0.17`, whose newest migration is 0026, opens a file of `main`.
  The down parts of 0104 and 0105 run in the tests alone: the kit's walk back,
  `TestReleasedStoresDownAgain` (`internal/store/raise_test.go`)
  and `internal/serverbackup`'s `TestRestoreSchemas`,
  as the NOTE "how block 1 went" has it.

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

Merged into `main` (#530), built there with AP SubscriptionRemoval in it (D7-E);
its account is the NOTE "how block 4 went".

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
  a viewer's own row sent to, then not once their role loses `notifications`,
  again once they have it back;
  nothing for anyone but the owner while `notifications` is switched off for
  every role; their stream:
  its next notification the one sent after the capability came back
  (`TestCapabilityNotificationOnAStreamOfNoIntegration`'s way);
  through the integration,
  a maximum without `notifications` (`read` and `preferences`):
  its rows passed over, its stream for the linked user without the notification,
  its `GET` and `POST` `403`; a call at `view` with it;
  in `TestPushThroughIntegrationWhileItsCallIsLetIn`,
  "the linked user's role disabled" now leaves their own row nothing too,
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
  by push and on their streams, through an integration where the chain holds it,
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

### Block 5: Leftovers

Built on `main`, for the next version, from `main` as it is on 2026-12-07;
written for D35 to D41 as taken, their recommended options.

- **Goal:**
  what the completion gate of 2026-11-30 left for this plan:
  the keep-alive's refresh of an integration stream's set and the users' ends
  at a push tested (D19-A, D20-A), SubscriptionRemoval's `stillRefused` checking
  the `403`'s code and text (its D6-A),
  the UI kit's `stub_me` serving the personal page (D23-A),
  a notification logged and handed on only for a user who may be told it,
  an integration's by what its chain needs beside the key and the level (D33-A),
  and a row of the audit for each key an attach or a revoke revokes (D29-A);
  and the update's removal of older subscriptions in the changelog (D34-A).
- **Changes,** one commit each, in this order,
  on one branch and in one pull request (COMMIT.md §2,
  one functional change a commit):
  1. **The gate's tests (`internal/server`, tests alone):**
     - D19-A, D35-A:
       a test of its own in `notifications_capability_test.go`,
       `keepAliveByTest`, on `storeOptions`, whose asks are off,
       so that widening the maximum again asks no password:
       a stream through the integration for its linked user at `view`,
       the integration's own and the linked user's own,
       each open all along and each given to `keepAlive`;
       an update to both users reaches all three;
       the maximum narrowed to `read` and `preferences`, then `keepAlive`,
       all three staying;
       the next update on neither bound stream, a test event (`mark`) after it
       ending the wait, while the linked user's own stream gets it;
       `notifications` back, `keepAlive`, all three again.
     - D20-A:
       `TestPushThroughIntegrationWhileItsCallIsLetIn` gains
       "the integration's user past its end" and "the linked user past its end",
       each set with `UpdateUser` and a time passed and undone,
       the rows as at the same user's disabling;
       its comment names the ends.
     - SubscriptionRemoval.D6-A:
       `stillRefused` asks `isRefusal` too:
       `403`, `capability_required`, `{"capability":"notifications"}` and
       `capability "notifications" required`, as `TestNotificationsRoutes` does.
  2. **The UI kit (D23-A, D38-A; `tools/ui-test/`):**
     `run.sh` creates `viewer1` with the role viewer and a password of its own,
     by `-password-stdin` beside `operator` and `guest1` in every set,
     after the owner's password as they are,
     its comment naming `stub_me`;
     `stub_me`'s docstring says its user is in the store,
     so the personal page reads it;
     the three tests of `test_notifications.py` that stub a capability set stub
     through `stub_me`, `GUEST` staying for the guest's own test.
  3. **Who is told (D33-A, D36-A, D37-A; `internal/server`):**
     - `notifiable`, for a user of an integration:
       a helper beside `holds` asks what a call needs but its key and level:
       the user enabled and not past its end, of a role not disabled,
       and the role's set within `withinIntegration` holding every capability of
       `notifyCaps(kind)`;
       the integration (`IntegrationByID`) active;
       for the user of one of its identities,
       its own user enabled, not past its end and of a role not disabled.
       `server_backup_failed` stays never by that check,
       and `notifyNeeds`' own branch in `notifiable` goes;
       a store error fails closed with `notifiable`'s Error line, as now.
     - `holds` refuses a user past their end (`Expired`),
       as `principalFor` does.
     - The comments of `notifiable`, `holds` and `deliverNotification`.
  4. **The audit of revoked keys (D29-A, D39-A, D40-A; `internal/store`,
     `internal/server`):**
     - `revokeTokensOf` returns the keys it revoked, oldest first,
       each with its id, uuid, label and heirs (`revokeToken`'s),
       the uuid and the label read in its transaction,
       as `liveTokensOf` lists the ids alone;
       `ApproveIntegrationFrom` and `RevokeIntegration` return them beside what
       they return now, none for an approval without `attach`;
       `ApproveIntegration` keeps its signature and leaves them out;
       the calls of the two in the tests take the new value.
     - `approveIntegration` and `deleteIntegration` write,
       through a helper in `audit.go`,
       one row `token.revoke` per key as D39-A has it,
       and its Info line `token revoked` with the cause;
       nothing where the password's ask or the store's call refused it.
  5. **The changelog (D34-A):**
     the fragment below, alone.
- **Tests,** each seen failing first:
  1. the refresh's test with the refresh of `keepAlive` cut,
     the update after the narrowing reaching the stream through the integration
     for the linked user;
     each end's step with that user's end dropped from `actingFor`;
     `stillRefused` with `GET` and `POST /api/v1/me/push` registered with
     `preferences`, which the status alone passes for the guest's steps.
  2. In `tools/ui-test/`, the three tests on `stub_me` before `run.sh` makes its
     user, My profile's `404` failing the guard, as Block 4's builder saw.
  3. `internal/server`, a test of its own in `notifications_capability_test.go`,
     with an embedding app's deliverer that records (`push.Local`) and the log
     watched:
     an update for the integration's own user and for the user of an identity
     linked to nobody, logged and handed on while everything holds;
     neither with the integration disabled, its maximum without `notifications`,
     the user disabled, past its end, its role disabled,
     its role without `notifications`,
     and for the identity's user the integration's own user disabled;
     each undone, told again; `server_backup_failed` never;
     in `TestNotificationsNeedTheCapability`,
     a viewer past their end told nothing by any way, told again without it;
     `TestNotifiableFailsClosed`,
     an integration's user whose integration cannot be read,
     false with the Error line;
     `TestNotificationsThroughIntegrationFollowItsChain`,
     with the maximum without `notifications` the integration's own subscription
     no longer handed to Web Push, so no line of the push's log,
     the one through the integration for the linked user still passed over;
     `TestServerBackupNotifyNeeds` as it is.
  4. `internal/store`:
     an attach (`ApproveIntegrationFrom`) and a revoke return each key they
     revoked with its uuid, label and heirs; an approval without `attach`,
     an attach that fails,
     its request no longer pending or its address unknown with
     `key_from_request`, and a revoke of an integration with no live key, none.
     `internal/server`, through the API:
     an attach after the old key's use and a `DELETE` each leave one row
     `token.revoke` per key beside their own,
     its target, the approving user, the cause, the integration and the heirs,
     result `ok`;
     a refused approval none, the password's ask on a server that asks
     (`askingOptions`) among them;
     `TestAuditOfEveryWrite` as it is.
- **Documents:**
  commit 3: `docs/api-v1.md` ("Notifications":
  the opening, a regular user past their end told nothing;
  Delivery, an integration's own user and one linked to nobody logged and
  handed to an embedding app only while its chain could tell it, but for the key
  and the level);
  commit 4: `docs/api-v1.md` ("GET /api/v1/audit", the rows of no request,
  `token.revoke` per key revoked, with its `detail`;
  "Integrations", the attach and `DELETE`),
  `docs/store.md` (section 5, the `audit` paragraph: a row for each key an
  attach or a revoke revokes);
  commit 2: `tools/ui-test/README.md` (the users the runner creates,
  beside the owner's password),
  `docs/testing.md` (the kit's row of `stub_me`: its user, `viewer1`,
  made by the runner).
  Commits 1 and 5 change no document.
- **CHANGELOG,** commits 1 and 2 touching no shipped path:
  - commit 3,
    `CHANGELOG.d/Fixed/claude-integrationleftovers-told-only-where-told.md`:
    "- A notification for a user who may not be told it,
    an integration's user whose integration or maximum refuses it or a user past
    their end date,
    is no longer logged or handed to an app that embeds the server."
  - commit 4,
    `CHANGELOG.d/Added/claude-integrationleftovers-revoked-keys-audited.md`:
    "- The audit names each key that attaching a new installation to an
    integration, or revoking the integration, revokes, in a row of its own."
  - commit 5 (D34-A),
    `CHANGELOG.d/Changed/claude-integrationleftovers-subscriptions-made-anew.md`:
    "- The update removes the push subscriptions an integration made for its
    users before it, and the integration's next subscription makes them anew."
- **Commits:**
  1. `test(server): The refresh at a keep-alive, the users' ends and a refusal's text tested`
  2. `test(ui): The kit's stub_me serves the personal page`
  3. `fix(server): A notification goes only to a user who may be told it`
  4. `feat(server): The audit has a row for each key an attach or a revoke revokes`
  5. `docs(changelog): The update's removal of older subscriptions named`
- **Verification,** each by its exit code, on the branch's last tree,
  the local tests at `nice -n 10` (the contract, "Tests"):
  - `make ui`; `gofmt -l .` printing nothing;
    `go vet ./...` for linux, windows and darwin;
  - `MASSIMO_ENV_FILE=/dev/null nice -n 10 go test -count=1` of `internal/server`,
    `internal/store`, `internal/push`, `internal/notify`, `cmd/massimo`
    and `tools/identifiers`;
  - `make race RACEPKGS='./internal/store ./internal/server'`,
    which runs them at `TEST_NICE`'s 10 with `MASSIMO_TEST_SCALE=2`,
    `-timeout 30m` and its `-gcflags`;
    and the new tests under `-race -count=3` at `nice -n 10`, none sleeping;
  - `make cross-check`; `reflow.sh --check` on `docs/api-v1.md`,
    `docs/store.md`, `docs/testing.md` and `tools/ui-test/README.md`;
    `changelog.sh check --staged --strict` and `commit-msg.sh` for each commit;
  - the UI suite's `test_notifications.py` in all four cases,
    1100 and 390 px in both languages, and the whole suite once in `1100-en`,
    as `run.sh` makes a user more in every set,
    through `make ui-test`, whose `run.sh` runs at its niceness of 10;
  - CI's run of the pull request: Vet and test (the whole Go suite), Race,
    armv6, the Windows and macOS jobs, and the UI suite in its four cases,
    under the checks All tests passed and Guidelines.

  Nothing under `ui/src/` changes, so no `make ui-check`;
  nothing of the app, so no emulator run; no hardware.

### After Block 5: the rollback run (D21-A, D41-A)

Not a block: a run once Block 5 is merged,
recorded in a NOTE beside the plan,
"NOTE IntegrationLeftovers v1.3: store downgrade and a rollback to 0.17".
The down parts of 0104 and 0105 stay the tests' (Analysis, "For Block 5").

- **The store:**
  a test store in a scratch directory, never a box's,
  made by a binary of `main` with `MASSIMO_ENV_FILE=/dev/null` and a `serve` on
  the loopback with the fake Cube (`massimo fakecube`):
  a user, a role of the owner's with `preferences`,
  an integration approved with a narrowed maximum,
  a push subscription made through the integration for a linked user and one of
  the user's own, then `notifications` switched off for every role;
  `massimo store info`, schema 109, `min_reader` 24.
- **The command:**
  the `serve` stopped,
  `massimo store downgrade -to 104`, then `-to 103` and `-to 26`,
  the schema of `maint/0.17`:
  each "nothing to do", no copy `massimo.db.before-downgrade-<N>` made,
  `store info` and the counts as before.
- **Back to 0.17:**
  a binary built from `maint/0.17` serves the file on the loopback with the fake
  Cube: its line "store is at a newer schema version, opened as it is",
  `store info`; the user's key let in, the subscriptions it lists for the user,
  and the role and the maximum as it shows them,
  `notifications` a capability it does not know (D16-A).
- **Forward again:**
  `main`'s binary serves the file again:
  schema 109, no migration run,
  `notifications` and both subscriptions as before the rollback,
  and whatever 0.17's `serve` wrote in between as it reads it.
- **The NOTE** records the commands, each step's `store info` and counts,
  and anything that differed from the above;
  no key, no token, no real name.

## Proposed commit message

The plan: `chore(aps): +IntegrationLeftovers v1.0`,
then `chore(aps): IntegrationLeftovers v1.1`,
then `chore(aps): IntegrationLeftovers v1.2`,
then `chore(aps): IntegrationLeftovers v1.3`:

```
chore(aps): IntegrationLeftovers v1.3

AP IntegrationLeftovers v1.3 brings Block 5 to main as it is on 2026-12-07, on the owner's "PLAN++ as recommended but based on the updated main" at the plan's gate of v1.2: D35 to D39 taken as recommended, and D40 and D41, which today's main leaves beside them, taken as recommended too. Since AP KeyLife the approval is ApproveIntegrationFrom, which returns the keys an attach revokes while the tests' ApproveIntegration keeps its signature (D40-A); store downgrade leaves a file of additive migrations as it is, every migration from 0024 on having min_reader 24, so the run after Block 5 serves a file of main with a binary of maint/0.17 and then main's again, where v1.2 downgraded it to 104 and 103 (D41-A). stillRefused checks the refusal's code and text by isRefusal, as TestNotificationsRoutes does; the kit's row of stub_me in docs/testing.md joins the UI kit's commit; the Verification runs the local tests at nice -n 10, as the contract has them since AP SteadyTests' Block 44.

Key changes:
- GUIDELINES/wip/2026-11-28_23-17_AP_IntegrationLeftovers_subscriptions_and_attached_keys.md: D35 to D39 taken, D40 and D41 taken; the Analysis for Block 5 read again on main of 2026-12-07; Block 5's audit step, stillRefused, documents and Verification; the run after Block 5

File-revision-v1: GUIDELINES/wip/2026-11-28_23-17_AP_IntegrationLeftovers_subscriptions_and_attached_keys.md::v1.3::2026-12-07::TL;DR, Discussion, Analysis, Implementation Plan, Proposed commit message, Change History::Block 5 on the updated main, D40 and D41, by PLAN++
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

Block 5, its five commits in their order:

```
test(server): The refresh at a keep-alive, the users' ends and a refusal's text tested

AP IntegrationLeftovers v1.3, Block 5 (D19-A, D20-A, D35-A; SubscriptionRemoval.D6-A): a stream through an integration takes its set again at a keep-alive, tested through notifications, which a maximum narrowed while the stream runs takes away, where a probe alone had shown it; a push through an integration gets nothing while the integration's user or the linked user is past its end, as while disabled; and the refusals of listing and subscribing without notifications are checked by their code and text too, not by their status alone. Tests alone.

Key changes:
- internal/server: a test of the refresh at a keep-alive; the ends of both users in the push's test through an integration; stillRefused checks the 403's text

Assisted-by: claude-code:claude-opus-5-5
```

```
test(ui): The kit's stub_me serves the personal page

AP IntegrationLeftovers v1.3, Block 5 (D23-A, D38-A): the UI suite's runner creates the user that stub_me's answer names, viewer1, in every set beside the operator and the guest, so that a test stubbing a capability set can open the personal page, whose profile reads the user by name and answered 404; the notifications tests that stub a capability set use stub_me.

Key changes:
- tools/ui-test: run.sh creates viewer1; stub_me's docstring; test_notifications.py on stub_me; the README's users
- docs/testing.md: the kit's row of stub_me names its user

Assisted-by: claude-code:claude-opus-5-5
```

```
fix(server): A notification goes only to a user who may be told it

AP IntegrationLeftovers v1.3, Block 5 (D33-A, D36-A, D37-A): a notification for an integration's own user, or for one of its users linked to nobody, is logged, streamed and handed to Web Push and an app that embeds the server only while its integration is active, its maximum and the user's role hold notifications and the kind's own capability, and it and the integration's own user are enabled and not past their end, where every kind outside the backups' went to the log and the embedding app whatever the chain said; and a regular user past their end date is told nothing, as one disabled is, where their rules ran on until the next change of a subscription.

Key changes:
- internal/server: notifiable reads what an integration's call needs but its key and level; holds refuses a user past their end
- Tests: an integration's own user and an unlinked one told and not after each change and its undoing; a viewer past their end; the store error; the integration's own subscription no longer handed on without notifications
- Docs: docs/api-v1.md; a Fixed fragment

Assisted-by: claude-code:claude-opus-5-5
```

```
feat(server): The audit has a row for each key an attach or a revoke revokes

AP IntegrationLeftovers v1.3, Block 5 (D29-A, D39-A, D40-A): approving a request attached to an integration, and revoking the integration, write beside their own row of the audit a row token.revoke for each key they revoked, naming the key, its heirs, the cause and the integration, by the user who asked, where the keys went without a trace in the audit; the store's approval and revoke, ApproveIntegrationFrom and RevokeIntegration, return the keys they revoked in their transaction, and ApproveIntegration, the tests' wrapper, keeps its signature.

Key changes:
- internal/store: revokeTokensOf, ApproveIntegrationFrom and RevokeIntegration return the keys revoked
- internal/server: the approval and the revoke write a row and an Info line per key
- Tests: the keys returned; the rows through the API, none for a refused approval
- Docs: docs/api-v1.md, docs/store.md; an Added fragment

Assisted-by: claude-code:claude-opus-5-5
```

```
docs(changelog): The update's removal of older subscriptions named

AP IntegrationLeftovers v1.3, Block 5 (D34-A): the update removes the push subscriptions an integration made for its users before it, which name none of them (Block 1, D1-A), and the integration's next subscription makes them anew; Block 1's fragment did not say so.

Key changes:
- CHANGELOG.d: a Changed fragment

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
- v1.2 (2026-12-04): Block 5, the leftovers: D19-A, D20-A, D23-A, D29-A, D33-A,
  D34-A and SubscriptionRemoval.D6-A, with D21-A as a run after it,
  recorded in a NOTE; D17-A, D18-C, D22, D24-C to D28-C,
  D30-C to D32-C and SubscriptionRemoval.D5-C recorded; D35 to D39,
  how Block 5 does its parts, open;
  from the owner's decisions at the completion gate of Block 4, merged (#530),
  2026-11-30, and after it, and "PLAN+ as recommended" of 2026-12-04;
  Block 4 marked merged.
- v1.3 (2026-12-07): Block 5 based on the updated main,
  from the owner's "PLAN++ as recommended but based on the updated main"
  at the plan's gate of v1.2:
  D35 to D39 marked taken as recommended;
  D40-A, which of the approval's calls return the keys,
  since AP KeyLife made the approval `ApproveIntegrationFrom`
  and left `ApproveIntegration` the tests' wrapper;
  D41-A, the run of D21-A as a rollback to a binary of `maint/0.17` and back,
  since `store downgrade` leaves a file of additive migrations as it is,
  every migration from 0024 on having `min_reader` 24,
  so that `-to 104` and `-to 103` cross nothing;
  `stillRefused` by `isRefusal`, which `TestNotificationsRoutes` uses;
  the approval's refusals by the password's ask and `key_from_request` in the
  audit's tests; `docs/testing.md`'s row of `stub_me` in the UI kit's commit;
  the Verification's local tests at `nice -n 10`, by the contract's "Tests",
  and `make race` for the race run;
  the Analysis for Block 5 read again on `main` of 2026-12-07,
  its lines and functions brought to it; the plan's pronouns for users neutral.
