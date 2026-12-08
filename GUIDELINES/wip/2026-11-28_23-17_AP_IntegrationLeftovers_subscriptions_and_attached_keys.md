# AP IntegrationLeftovers v1.4: Subscriptions, keys and notifications

## TL;DR

Subscriptions through an integration end with their link and follow its chain,
an attach revokes the old keys,
being notified is a capability of its own,
and what the completion gate of 2026-11-30 left is built:
all five blocks are merged into `main` (Blocks 1 to 4, then Block 5, #579),
and the downgrade run of D21-A was made on 2026-12-08.
Every NOTE on the plan is folded into this revision,
under each block's `How it went` and the run's;
at the completion gate of 2026-12-08 the owner took D42-C to D46-A as
recommended, nothing is carried over, and the plan retires in the next commit.

- a push subscription made through an integration → names its identity and
  installation id, ends with its link, and is sent to only while a call of it
  would be let in; the integration lists and removes only its own, and gets no
  notification its chain may not read (D1-A to D4-A)
- an attach → revokes the integration's old keys,
  and the new key is collected (D5-A);
  a `token.revoke` row for each key an attach or a revoke revokes (D29-A, D39,
  D40)
- being notified → the capability `notifications`, migration 0105 giving it
  wherever `preferences` was (D7-C, D9 to D16)
- a stream's set at a keep-alive → tested through `notifications` (D19-A, D35)
- push test → the integration's user and the linked user past their end (D20-A)
- an integration's user → told only where its chain, but key and level,
  lets it (D33, D36, D46-A); a user past their end → told nothing (D37)
- UI kit's `stub_me` → serves the personal page, `viewer1` made (D23, D38)
- `stillRefused` → the `403`'s code and text too (SubscriptionRemoval.D6)
- changelog → the update's removal of older subscriptions (D34)
- downgrade run → a rollback to `maint/0.17`'s binary and back loses nothing
  and needs no downgrade (D21, D41)
- left, not carried: a key an integration's user holds from an earlier version
  stays silent with the own user (D42-C),
  the audit's empty-heirs guard untested (D43-C),
  0.17 showing the integration the linked user's own subscription during a
  rollback (D44-C), two empty side files of 0.17's `store info` (D45-C)

### Blocks

1. Records: a subscription names its identity,
   and the link's end removes it (merged, #513)
2. Delivery: a subscription through an integration is sent to while its chain
   holds (merged, #518)
3. Attach: an attach revokes the old keys, and the new key is collected (merged,
   #514)
4. Notifications: a capability of their own,
   given wherever `preferences` was (merged, #530)
5. Leftovers: the gate's tests, who is told, the audit of revoked keys (merged,
   #579)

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

The run, as the owner's word at the gate set it:
Blocks 1 and 3 built at the same time,
each in a pull request against `main`; Block 2 on top of Block 1,
once that is merged.
No retirement, no release.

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
    As built, the check also asks `read`, and the user of an identity is
    bounded by the integration's own user's role too (D46-A).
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
    As built, the rows are also written where the request answers an error once
    its keys went, and the `detail` names the key beside the cause,
    the integration and the heirs.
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

### Decided at the completion gate of 2026-12-08

The owner, at the completion gate of Block 5 (merged,
#579) and of the downgrade run, "EXEC retire" as recommended:
each open point the two NOTEs on them left is taken below,
and nothing is carried over; the plan retires in the next commit.
Each block's account is under its How it went, the run's under After Block 5.

- **D42-C.
  A key an integration's user holds from an earlier version stays silent while
  the integration's own user may not be told**
  (D30-C; Block 5, Seen and left): left.
  Such keys are rare,
  and the own user bounds every call through the integration (D36-A).
- **D43-C.
  The audit's empty-heirs guard,** `[]` for none in `auditRevokedKeys`,
  **has no test** (Block 5, Seen and left):
  left, harmless:
  the store never returns heirs as nil.
- **D44-C.
  During a rollback 0.17 shows the integration the linked user's own
  subscription** (the downgrade run, Seen and left):
  left; `main` restores its rule (D3-A) at its next start.
- **D45-C.
  0.17's `store info` leaves two empty side files,** a `-wal` and a `-shm`
  (the downgrade run, Seen and left):
  left; `main` removes them at its next open.
- **D46-A.
  Two choices of Block 5's run beyond D36-A's list are kept**
  (Block 5, For the completion gate, 2):
  an identity's user is also bounded by the integration's own user's role,
  as `principalFor` bounds a call, and the check also asks `read`,
  as the event stream's and the push's check do.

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
- A key an integration's user holds from an earlier version, silent while the
  integration's own user may not be told (D42-C);
  the audit's empty-heirs guard without a test (D43-C);
  0.17 showing the integration the linked user's own subscription during a
  rollback (D44-C); 0.17's two empty side files (D45-C).
- A release.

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

Merged into `main` (#513); its account is under How it went, below.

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
     A row's identity counts only where its key is that identity's
     integration's,
     as a binary before 0104 leaves the columns of a row it gave another caller
     (as built: and only where the row's user is not the key's own).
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
     and changes it only where a restore test fails (as built:
     the restore's repair removes every such row whose identity no longer acts
     for its user,
     and a write is refused `403` `push_link_ended` where its link has ended).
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

#### How it went

Built in one commit on `main`, "fix(security:store):
A push subscription made through an integration ends with its link" (#513).
The builder built it in an exported copy of `main` with the plan's gate decisions;
it was carried onto `main`'s head, which had changed only plans since,
so outside `GUIDELINES/` the committed tree is the builder's last
(the drafter's comparison of the two trees).

**What it made.**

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

**Different from the plan,** item by item; each the owner's to change.

1. **Where an identity counts** also asks that the row's user is not the key's
   own (from the store's reader's must).
   As the plan wrote the rule,
   a row a binary before 0104 gave the integration's own key,
   its maker's columns left on it, still named the identity,
   and the same link kept,
   the integration user's removal or its next call's removal of the identity
   deleted the key's own subscription (the key's own subscription lost in a
   rollback window).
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
   the coordinating session's choice of the two ways the tests' reader offered.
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
   The route answers it `403` with a new code, `push_link_ended`:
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

**Choices the plan left open.**

- A plain index on `identity_id`, as the table's others are;
  the other way: a partial one, for the rows naming an identity.
- `DeleteIdentity` (a provider's identities only, reached from the API)
  removes no subscription, as a provider's identity never counts;
  the other way: a guard there.
- A new code, `push_link_ended`, for the refused write;
  the other way: `user_disabled`, whose words would mislead.
- The restore's sweep (within 2, the coordinating session's choice):
  once, after the repair of foreign keys,
  whenever users or the integrations are restored, in a dry run too,
  its rows reported as removed;
  the other way, the tests' reader's second:
  Block 2's delivery as the guard, named in a NOTE, and the test in Block 2.

**What the readings found.**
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
The shoulds: the write racing a link's end (3, from the store's reader);
the rule for an additive migration (6, from both);
what stays for Block 2, a row naming an identity that a binary before 0104
made a tombstone at a removal, which no next call takes,
now in `docs/store.md` beside the link's ends;
a restore of one scope alone, untested (2, from the store's reader);
the message ("for one of its users" after the rows of before,
and `pushService` named);
the comments (`removeLinkPush`'s in plain words, three paragraphs rewrapped).
All done in one rework.

The second reading, of the store and security, found no must and two shoulds:
the sweep's guard, the counting rule in its removal, failed no test when cut,
and with it cut a restore of users removed the integration's own key's row
with a stale identity,
and `docs/store.md` said that a row given to another user of the same
integration is sent to until Block 2, which a restore now removes too;
the route's `push_link_ended` had no test beyond the code's declaration,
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

**Seen and left.**

- Two kinds of row are sent to until Block 2, both left by a binary before 0104:
  one that another user of the same integration took,
  keeping its maker's identity,
  and one naming an identity that such a binary made a tombstone,
  which no next call takes.
  A restore of users or the integrations removes both;
  documented in `docs/store.md`; Block 2 then passed both over at a delivery.
- The sweep removes a row a binary before 0104 gave another user of the same
  integration: never sent to under D1-A anyway, so nothing is lost.
- Block 1 alone holds nothing back while a link stands (a disabled integration,
  user or role, a maximum without `read`, another installation accepted),
  as the plan has it: Block 2's.
- The fragment does not say that the update removes the older rows (the tests'
  reader): it is the plan's text, and D1-A's rows are few;
  the owner's to change (taken up by D34-A, Block 5's last commit).
- The fragment's one `reflow.sh` warning,
  the 90-column "would fit" of a 73-column wrap, as other fragments carry;
  the three warnings of `docs/api-v1.md` are the base's.
  Nothing to do.

**For the completion gate.**

1. What Block 2 can rely on, in the second reading's words:
   `IdentityID` and `InstanceID`, from every read,
   the delivery's `PushSubscriptions(ctx, 0)` among them,
   are set only where the row's key is its identity's integration's and its
   user is not the key's;
   every row this binary writes through an integration names an identity that
   is live and acts as its user at the commit;
   every end of a link this binary makes removes its rows in that transaction;
   `pushIdentityActs` is the condition, ready, of an identity live and acting
   as the row's user.
   What it must still refuse:
   the rows a binary before 0104 left (a user not the key's user with no
   identity, an identity acting for another user,
   an identity that is a tombstone) and everything that is no end of a link (a
   user or a role disabled, the integration off, a maximum without `read`,
   another installation id).
   It reads the key itself (`TokenAlive`, then `IntegrationOfUser`)
   and the identity's state, user and level (`IntegrationIdentityByID`);
   the row keeps no level of the call.
2. The `403` `push_link_ended` is tested in the store
   (`TestPushSubscriptionRefusedOnceItsLinkEnded`)
   and at the route by `TestPushLinkEndedRefusal` alone,
   which calls `addPush` with a principal made before the unlink:
   no test of the race through the API beyond it,
   since the routes cannot bring it about.
3. A downgrade through `massimo store downgrade` itself was not run:
   only the down part, which the kit's walk back to 103,
   `TestReleasedStoresDownAgain` and `internal/serverbackup`'s
   `TestRestoreSchemas` run (D21-A; run after Block 5).
4. What a user notices:
   a push subscription made through an integration for one of its users stops
   at once when that link ends,
   at the integration user's removal, an unlink or a link to someone else:
   the linked user's list no longer shows it, and it is no longer sent to.
   The update removes those made before it, which name nobody,
   and the integration's next subscription of its endpoint makes one again.
   A link that ends while a subscription is made answers `403` with
   `push_link_ended`.

**What verified it.**

- The builder, on the first tree:
  each new test seen failing for its reason by undoing the matching part of the
  change (the migration's without its removal,
  the additive one without the counting rule and with a down part that loses a
  row, the columns' without the write,
  the ends of a link without each removal and without the counting rule,
  the restore's without the foreign key,
  the server's without `addPush`'s identity and without the store's removals);
  `make ui`, `gofmt -l .` printing nothing, `go vet` for linux,
  windows and darwin,
  `MASSIMO_ENV_FILE=/dev/null go test -count=1` of `internal/store`,
  `internal/server`, `internal/push`, `internal/serve`, `internal/serverbackup`,
  `internal/testkit/storekit`, `cmd/massimo` and `tools/identifiers`,
  the race run of `internal/store` and `internal/server` at
  `MASSIMO_TEST_SCALE=2`, alone, and `make cross`, each exit 0;
  `reflow.sh --check`, 0 errors on the three documents;
  `commit-msg.sh` and `changelog.sh check --staged --strict` in a scratch clone
  at the base, 0; the guidelines check there, eleven of twelve clean,
  the documents' check unable to run in a clone without the shared guidelines;
  the whole UI suite in 1100-en, 963 passed in 18:20.
- The store's reader, on the first tree:
  probes of the key's own subscription lost in the rollback window,
  of a restore of each scope alone and of the write racing a link's end;
  mutations of the counting rule in the removals and in the reads,
  each failing two tests;
  `make ui`; `go test` of the whole of `internal/store` and of
  `internal/server` for the push, notifications, links, integrations,
  calls on behalf and streams, passing; `gofmt` and `go vet` clean.
- The tests' reader, on the first tree:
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
- The builder, after the rework:
  each new or changed test seen failing without its change (without the counting
  rule's new clause, the row reading an identity, without the sweep,
  all three restores, the row back and nothing reported removed,
  without the write's check); the same checks as on the first tree, each exit 0,
  the race run alone taking 259 s for `internal/store` and 343 s for
  `internal/server`; `reflow.sh --check`, 0 errors on the three documents;
  `commit-msg.sh` and `changelog.sh check --staged --strict` in a scratch clone
  at the base, 0; the whole UI suite in 1100-en, 963 passed in 17:34.
- The store's reader, on the reworked tree:
  probes of the sweep and of the write's callers;
  four mutations, among them the sweep's guard, which failed no test;
  `make ui`; `go test` of the whole of `internal/store`,
  of `internal/serverbackup`, and of `internal/server` for the push,
  notifications, links, integrations, calls on behalf, streams, codes,
  texts and the UI;
  `gofmt` and `go vet` (linux) on both packages; all passing.
- The builder, in the last round:
  the two tests and the sentence above, each test seen failing without its
  change (the restore test's three cases without the sweep's guard,
  the refusal with a `500` without the route's mapping); all its checks exit 0,
  the race run alone (190 s for `internal/store`, 334 s for `internal/server`)
  and `make cross` among them;
  no UI suite, no page having changed in that round.
- The coordinating session:
  in a clone with the commit, `commit-msg.sh`, 0 errors and 0 warnings,
  `changelog.sh check --staged --strict`, the change carrying its bullet,
  and the guidelines check over the range, twelve checks all well;
  on the committed tree, go test of `internal/store`, `internal/server`,
  `internal/serverbackup`, `internal/push` and `cmd/massimo`: each ok, exit 0.
- Not run: the whole `go test ./...` on the committed tree,
  which is the pull request's CI;
  `massimo store downgrade` itself (For the completion gate, 3).

### Block 2: Delivery

Merged into `main` (#518); its account is under How it went, below.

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
     a kind of `notifyNeeds` only to a stream whose principal holds its
     capability (D4-A) (as built:
     only a stream through an integration keeps a set,
     taken again at each keep-alive;
     every other stream decides at each delivery).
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

#### How it went

Built in one commit on `main`, "fix(security:server):
A subscription through an integration is sent to while its chain holds" (#518).
The builder built it on `main` with Block 1 merged;
it was carried onto `main` with Block 3 by a three-way merge of trees without conflict,
so its change is the builder's last,
but for the line numbers that Block 3 moved in `docs/api-v1.md`
(the drafter's comparison of the two changes).

**What it made.**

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
  then `server_backup_failed` for `backup.retry`):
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
  the linked user's own browsers' among them;
  the removal in one statement (D3-A).
  The user's own list and removal are as before.
- **Documents:**
  `docs/api-v1.md` (the kinds' table, Delivery, The subscription,
  Acting for an integration's users),
  `docs/api-v1-openapi.yaml` (`GET` and `DELETE /api/v1/me/push`),
  `docs/store.md` (the table, 0104),
  the package comment of `internal/push`; a Security fragment.

**Different from the plan,** item by item; each the owner's to change.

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
   the refresh at a keep-alive by a probe alone (For the completion gate, 1;
   tested in Block 5).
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
   `TestPushThroughIntegrationOfAnEndedIdentity` (the rows a binary before 0104
   leaves,
   one it gave another user of the same integration and one naming a tombstone,
   never sent to); in `TestPushThroughIntegrationWhileItsCallIsLetIn`,
   a row through an unlinked user of the integration and the integration's own
   user disabled directly (the server's reader's),
   and the linked user's own row expected with their role disabled,
   which a mutant running their own row through the check had survived (the
   tests' reader's); `TestAdmitPushFailsClosed` (a store that cannot be read,
   nothing sent and one Error line; a cancelled context,
   nothing sent and no line; both readers'); `deliveredTo`,
   the helper the new tests use,
   now also in `TestPushSubscriptionEndsWithTheLink`, which had a copy of it,
   and its decode error checked (the tests' reader's).
8. **Documents beyond the plan's:**
   `docs/store.md` (Block 1's "sent to until Block 2" no longer true,
   those rows now passed over at a delivery; the 0104 paragraph:
   a row a binary for 24 to 103 makes through an integration names no identity,
   and this binary never sends to it; the table's paragraph);
   `docs/api-v1.md` ("a guest and an integration have no notifications",
   older than the block, now a guest has none and an integration has them where
   its maximum holds `preferences`, the tests' reader;
   Delivery names the key's own user enabled,
   not past its end and of a role not disabled,
   which `principalFor` checks, the server's reader).

**Choices the plan left open.**

- The level of a row's principal: the identity's last call's,
  as the row keeps none.
  Every level holds `read` and no kind of `notifyNeeds` lies inside the ceiling,
  so it decides nothing today (the server's reader);
  the other way: a column for the level.
- A store that cannot be read writes one Error line,
  from the push part's logger as every other line of a delivery,
  none while the server stops; the other way: silent, as the keep-alive is.
- `notifyUsers` unchanged: a user whose only subscription is passed over still
  has the rules run for them and gets their own streams;
  the other way: the users filtered by `admitPush`.

**What the readings found.**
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
The shoulds: the check failing closed untested (both; the tests' reader's
mutant letting every row through at a store error passed every test, now
`TestAdmitPushFailsClosed`);
the Error line's source, the server's where the delivery's lines are the
push's (the tests' reader);
the linked user's own row unchecked with their role disabled (7 above);
the integration's own user disabled directly,
and a row through an unlinked identity, held by no test (7 above);
`current`'s identity clause that no test could see (3 above);
the helper copied and a decode error ignored (7 above);
the documents' guest and integration, and the key's own user (8 above);
the comment of `admittedNow`, whose "one check" held for `read`
alone while a stream's set was fixed at its opening, which 1 settles;
the fragment (6 above), and the message naming 1 and the rest.
All done in one rework.

The second reading, of the server and security, found no must and two shoulds,
both of which may stay as they are:
half of `principal.throughIntegration()` can never be true today,
and the keep-alive's refresh has no test in the tree (both under Seen and left,
For the completion gate, 1).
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

**Seen and left.**

- Half of `principal.throughIntegration()`, its user an integration's where the
  principal names no integration, can never be true today:
  every events request goes through `integrationPrincipal`,
  which sets the integration for its own user and a session made from its key,
  and `noWayIn` gives its other users no key; cutting it fails no test.
  It stays as a guard, the coordinating session's word (D30-C;
  Block 5 saw its effect, below).
- A user whose role is disabled still gets their own subscription's notices:
  the store's rule reads no role; older than the block,
  and the test now holds it as it is; the coordinating session's word
  (Block 4 made it no longer so).
- A link that ends between the check and the send lets one notification through,
  within milliseconds; the builder's word (D24-C).
- A delivery just before a keep-alive's refresh uses the stream's old set,
  for at most one keep-alive (30 s), the window in which a stream ends;
  a ticket's stream starts from the set of the ticket's own principal,
  which the first keep-alive replaces; no kind is affected today;
  the server's reader's word (D25-C).
- No push test sets the end of the integration's user or the linked user,
  which the documents name:
  the check is the stream's (`admittedNow`),
  where an end passed is refused as a disabling is (`actingFor`):
  left, the coordinating session's word (taken up by D20-A, Block 5).
- The three `reflow.sh` warnings of `docs/api-v1.md` are the base's.
  Nothing to do.
- The builder's first UI run of the notifications' tests selected none,
  its paths given from the repository's top where the runner reads them from
  `tools/ui-test/`, and was run again with the files' names.

**For the completion gate.**

1. The refresh of an integration stream's set at a keep-alive is shown by a
   probe alone: it writes the package's `notifyNeeds` map,
   which races the parallel tests, and no kind of today lies inside the ceiling.
   The probe put `update` behind `setpoint`,
   narrowed the integration's maximum while the stream ran,
   and the second `update` was held back on the tree
   and arrived with the refresh cut (the builder; the server's second reading,
   passing on the tree and failing with the refresh cut).
   D19-A, D35-A: tested in Block 5.
2. A maximum with `read` but without `preferences` keeps the deliveries,
   while the integration's `GET` and `DELETE` of `/api/v1/me/push` answer `403`:
   the plan's "holding `read`";
   the linked user can still remove the row (the server's reader).
   D7 took this up: Block 4 and AP SubscriptionRemoval.
3. What a user notices:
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
   the linked user still lists and removes every one of theirs.

**What verified it.**

- The builder, on the first tree:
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
  at the base, 0; the guidelines check there, eleven of twelve clean,
  the documents' check unable to run without the shared guidelines;
  the UI tests of `test_notifications.py` and `test_parts_guard.py` in all four cases,
  104 passed; the whole UI suite in 1100-en, 963 passed in 14:47.
- The server's reader, on the first tree:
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
- The tests' reader, on the first tree:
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
- The builder, after the rework:
  each new or changed test seen failing without its change
  (`TestCapabilityNotificationOnAStreamOfNoIntegration` timing out with the first
  tree's stream code;
  `TestAdmitPushFailsClosed` with the store error letting rows through,
  without the stop's guard and with the server's logger;
  the linked user's own row with the tests' reader's mutant;
  the two new steps with the delivery's check cut;
  the probe of the refresh); `make ui`, `gofmt -l .`,
  `go vet` for linux, windows and darwin,
  `go test -count=1 ./...` (41 packages) and `make cross`, each exit 0;
  the race run alone, 348 s for `internal/server`, 222 s for `internal/store`;
  `reflow.sh --check`, 0 errors,
  `docs/store.md` and the fragment without a warning;
  `commit-msg.sh` and `changelog.sh check --staged --strict` in a scratch clone
  at the base, 0; the UI tests of the two files in all four cases, 104 passed;
  the whole UI suite in 1100-en, 963 passed in 17:46.
- The server's reader, on the reworked tree:
  on the block applied to an export of `main` with Block 3,
  `make ui`,
  `gofmt` printing nothing and `go vet` of `internal/server` for linux,
  windows and darwin, clean; `go test -count=1` of `internal/server`,
  `internal/push`, `internal/store`, `internal/notify` and `internal/serve`,
  passing; `-race -count=3` of the stream, capability,
  fail-closed and integration push tests with the builder's probe;
  seven mutants of the reworked tree.
- The coordinating session:
  in a clone with the commit, `commit-msg.sh`, 0 errors and 0 warnings,
  `changelog.sh check --staged --strict`, the change carrying its bullet,
  and the guidelines check over the range, twelve checks all well;
  on the combined tree, Blocks 1, 2 and 3,
  go test of `internal/store`, `internal/server`, `internal/serverbackup`,
  `internal/push`, `internal/notify` and `cmd/massimo`: each ok, exit 0;
  the whole UI suite in 1100-en: 964 passed, exit 0.
- Not run: the whole `go test ./...` on the committed tree,
  which is the pull request's CI;
  the race run of `internal/notify` on the reworked tree.

### Block 3: Attach

Merged into `main` (#514); its account is under How it went, below.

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
     its comment says that the guard holds for the keys a request's collections
     make (as built: the collection's check,
     the revoke of an unused earlier key and the new key are one transaction,
     and `RevokeIntegration` revokes through the same `revokeTokensOf`).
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

#### How it went

Built in one commit on `main`, "fix(security:store):
Attaching a request revokes the integration's old keys" (#514).
The builder built it on `main` with the plan's gate decisions, before Block 1;
it was carried onto `main` with Block 1 by a three-way merge of trees without
conflict, so its change is the builder's last,
but for the line numbers that Block 1 moved in `docs/api-v1.md` and the i18n
files (the drafter's comparison of the two changes).

**What it made.**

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

**Different from the plan,** item by item; each the owner's to change.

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
   in `TestAttachRevokesTheOldKeys`, a key never used,
   revoked at the approval itself (`TokenAlive` false),
   which D5-A asks and no test held:
   a revoke of the used keys alone passed every test (the tests' reader's
   mutation); and the switched-off integration's key refused before the attach;
   `TestAttachUndoneWhenTheApprovalFails`, from the store's reader's probe:
   a trigger aborts the approval after the revoke, and the old key,
   its push subscription and the installation id stay;
   the next approval goes through; in `TestAttachCollectsWhereTheOldKeyWasUsed`,
   beside what the plan names: a stream ticket the old key took refused,
   the integration's user held by its id before and after where it existed,
   and the new key's user the integration's own; in `TestStreamEndsAtAnAttach`,
   beside the change D5-A makes true (both streams of the old key end,
   its calls `401` with and without the header,
   where one was `403` `instance_pending`): the owner's stream as the control,
   three keep-alives after those ends.
7. **Documents beyond the plan's:**
   `docs/ui.md` (3); and in `docs/api-v1.md`, step 2, that `max_caps`,
   where given, replaces the attached integration's maximum.

**Choices the plan left open.**

- Every token of the integration's own user revoked at the attach,
  sessions included, read in the transaction,
  one revoked already as an earlier one's session or heir passed over;
  the other way: its API keys alone,
  as the collection lists them (the same today,
  as an integration's own user can have no session).
- The race shown by a test,
  through the store's clock hook and the pool's wait count, with no sleep;
  the other way, the rework's second: saying why no test can show it.
- The failed approval made by a SQLite trigger that aborts the request's
  `merged_into` update, the store's reader's probe made a test;
  the other way: a hook in the store's code, which exists for a test alone.
- `insertToken` takes the rule read before,
  since the rule reads through the database,
  and a token without a maker the zero rule, which it never reads;
  the other way: the rule read in the transaction.
- The draft of the stored maximum, with Meanwhile,
  as the integration's own form has it; the other way,
  the tests' reader's second:
  the hint and the documents saying that the switches set the maximum.
- No test of the hint's text:
  a text alone cannot be seen failing first,
  and `test_parts_guard.py` draws the request panel with the hint;
  the other way: a check of its text in six languages.

**What the readings found.**
One builder built the block in an exported copy of `main` with the plan's gate
decisions; two readers read the first tree, one the store and security,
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
the collection racing the approval (1, from the store's reader);
the page widening the maximum (3, from the tests' reader);
a failed approval rolling the revoke back, untested (6, from the store's probe);
one revoke for an integration's keys (2, from both),
and the comment of `revokeTokensOf` naming a session revoked with its key
beside the heirs;
a key never used (6, from the tests' reader's mutation);
the tests' precision (6): the user's id, the key refused while switched off;
the words: the fragment (5), and the message,
which said the old key's own stream ends at the approval,
where the documents say at its next keep-alive.

The second reading, of the store and security, found no must and two shoulds:
the page copied the maximum when the panel was drawn or the choice changed
and sent it with every attach,
so a maximum another session changed meanwhile was written back,
which can widen it (3);
`addToken`'s comment still named the integration's own key,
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

**Seen and left.**

- An attach never collected leaves the integration without a key,
  until the owner approves another request: D5-A's cost, as the plan has it;
  the owner's (D27-C).
- The server's tests hold neither sessions nor heirs revoked at the attach:
  the code shared with the revoke covers them,
  and the store's test fails without the push subscriptions' removal;
  the tests' reader's word.
- A `410` found after an earlier unused key was revoked
  now rolls that revoke back with the rest: harmless,
  the store's reader's word.
- `addTokenHash` reads the rule before its kind check:
  only the order of its errors changes.
  Nothing to do.
- The fragment's one `reflow.sh` warning,
  the 90-column "would fit" of a 73-column wrap, as other fragments carry;
  the three warnings of `docs/api-v1.md` are the base's.
  Nothing to do.
- A UI run also holds its Cube port plus 100 to 103, for its fake Cubes:
  the builder's first whole suite met Block 1's builder's there and ran on
  another port; the coordinating session's, in the ports it gives.

**For the completion gate.**

1. What the owner notices: the old key stops at the approval:
   once a request from an integration's new installation is approved as it,
   the earlier installation's key answers `401`,
   also where the integration was switched off, where it worked again;
   its streams end at the next keep-alive,
   and its push subscriptions are removed;
   the new installation collects its key where it got `410`,
   the case of a lost key among them;
   on the page the switches show the maximum of the integration chosen under
   **Registered before as**,
   and the attach keeps that maximum as it is stored unless a switch is changed,
   where every capability was sent.
2. An integration attached under 0.17 whose old key still runs is left as it is
   until its next attach:
   that key may be the integration's only working one (the store's reader's
   word); **Revoke** ends it, as for any integration (D28-C).
3. The audit names no revoked key: the approval writes one line,
   `integration.approve` with the attach, and none for the keys it revoked,
   as `DELETE` writes none (D29-A, built in Block 5).

**What verified it.**

- The builder, on the first tree:
  each new test seen failing on the base for its reason (the store's "the old
  key alive after the approval", active and switched off;
  the server's collection `410`, the old key `200`, its ticket `200`;
  `TestStreamEndsAtAnAttach` timing out on the end of the own stream);
  `make ui`, `gofmt -l .` printing nothing, `go vet` for linux,
  windows and darwin, `go run ./tools/apitypes -check`,
  `go test -count=1` of `internal/store`, `internal/server`, `internal/push`,
  `internal/serve`, `internal/serverbackup`, `internal/testkit/storekit`,
  `cmd/massimo` and `tools/identifiers`,
  the race run of `internal/store` and `internal/server` at
  `MASSIMO_TEST_SCALE=2`, alone, and `make cross`, each exit 0;
  `reflow.sh --check` on `docs/api-v1.md`, 0 errors;
  `commit-msg.sh` and `changelog.sh check --staged --strict` in a scratch clone
  at the base, 0; the guidelines check there, eleven of twelve clean,
  the documents' check unable to run without the shared guidelines;
  the UI tests of `test_integrations.py` and `test_parts_guard.py` in all four
  cases, 112 passed; the whole UI suite in 1100-en, 963 passed.
- The store's reader, on the first tree:
  probes of a push subscription made through the integration for a linked user,
  of the old request's code, of a refused attach,
  and of an approval aborted by a trigger after the revoke;
  `go test -count=1` of the whole of `internal/store`,
  and of `internal/server`'s tests of integrations, attaches, streams, links,
  calls on behalf, push, tickets and revokes; all passing.
- The tests' reader, on the first tree:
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
- The builder, after the rework:
  each new or changed test seen failing without its change
  (`TestCollectionRacingAnAttach` with the collection of before,
  `TestAttachUndoneWhenTheApprovalFails` with the revoke committed apart,
  the key never used on the base,
  `test_an_attach_keeps_the_maximum` on the page of before;
  the precision's checks guard what the base already did);
  the same checks as on the first tree, each exit 0, with `make ui-check`,
  the race run alone (282 s for `internal/store`,
  463 s for `internal/server`) and `-race -count=15` of the new and changed
  tests; `reflow.sh --check`, 0 errors;
  the UI tests of the two files in all four cases, 116 passed;
  the whole UI suite in 1100-en, 964 passed in 15:05.
- The store's reader, on the reworked tree:
  the collection of before put into it,
  `TestCollectionRacingAnAttach` failing 5 of 5,
  and on the tree as it is passing 20 times under `-race`;
  the revoke committed apart, `TestAttachUndoneWhenTheApprovalFails` failing;
  `make ui`;
  `go test -count=1` of the whole of `internal/store` and of `cmd/massimo`;
  `internal/server`'s tests of integrations, attaches, streams, links,
  calls on behalf, push, tickets, revokes and keep-open under `-race`,
  three times; `gofmt` and `go vet` on both packages; all passing.
- The builder, in the last round:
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
- The coordinating session:
  in a clone with the commit, `commit-msg.sh`, 0 errors and 0 warnings,
  `changelog.sh check --staged --strict`, the change carrying its bullet,
  and the guidelines check over the range, twelve checks all well;
  on the combined tree, Blocks 1 and 3,
  go test of `internal/store`, `internal/server`, `internal/serverbackup`,
  `internal/push` and `cmd/massimo`: each ok, exit 0;
  the whole UI suite in 1100-en: 964 passed, exit 0.
- Not run: the whole `go test ./...` on the committed tree,
  which is the pull request's CI.

### Block 4: Notifications

Merged into `main` (#530), built there with AP SubscriptionRemoval in it (D7-E);
its account is under How it went, below.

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
       the rules run for a user with a subscription, and the deliveries decide;
     - as built, a stream of no integration that resumes is replayed the ring's
       notifications only of the kinds its user is told now.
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

#### How it went

Built in one commit on `main`,
"feat(server): Notifications need a capability of their own" (#530).
The builder built it on `main` with Blocks 1 to 3 and AP SubscriptionRemoval
merged up ("merge: maint/0.17 into main, with SubscriptionRemoval Block 1");
it was carried onto `main`'s head,
ServerLimits' Blocks 3 to 7 and ServerBackup's Blocks 12 to 14 merged since,
by a three-way merge of trees without conflict,
so its change is the builder's last but for line numbers
(the drafter's comparison of the two changes).

**What it made.**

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
  its subscriptions and streams held to the chain of its calls
  (Block 5 later held the log and the deliverers to the chain too).
  `admitPush` holds a user's own subscription to their role (`holds`,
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

**Different from the plan,** item by item; each the owner's to change.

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
   and `since()` replays a notification only of a kind they are told (`replays`);
   a stream through an integration keeps its own filter.
   So the documents' "an open page shows no toast" holds.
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
   and since the last round their role's capabilities not read.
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
   `docs/store.md` (the push table's notes; the migrations' rules,
   where an additive migration may also add rows, or entries to a list,
   that a reader in its range ignores, 0022, 0103, 0105;
   the server backups' alert line;
   0105's paragraph with the two losses at the update, For the completion gate,
   2 and 3, the server's reader); `docs/api-v1.md` (the events' `notification`;
   the backups' retry line;
   "Preferences" saying the role integration has `preferences`; "told nothing,
   neither in the log" scoped to a regular user, the replay included,
   and Delivery saying what an integration's own user is told,
   For the completion gate, 4, both readers);
   `tools/ui-test/README.md` (the operator's eight capabilities,
   and what `test_notifications.py` now holds, the tests' reader's must).

**Choices the plan left open.**

- The rules' routes take `{key}`'s handlers through `notifyPreference`,
  which sets the path's key; the other way: `prefKey` reading the path.
- The log's line and an embedding app's deliverers for an integration's user:
  the plan names them for a regular user and leaves an integration's user to its
  chain at the subscription and the stream;
  they take every kind outside `notifyNeeds`, as Block 2 left them;
  the other way:
  the log and the deliverers following the chain too (done in Block 5, D33-A).
- A store error in `holds` at a push writes `admitPush`'s Error line,
  as its other reads do; the other way: silent.
- `event.needs` a list, every capability a stream must hold;
  the other way: `notifications` implied for every notification,
  beside one capability.
- The down part keeps each list's order by its index;
  the other way: sorted by value, the same where the store wrote the list.
- The replay's kinds read as the stream opens, before the lock,
  so that no store read runs under it; the other way: read under the lock.
- Eight UI test files that stub a user of `read` and `preferences`
  left without `notifications`; they now draw the card's line,
  which none of them checks; the other way: `notifications` added to each.

**What the readings found.**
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
a holder of `backup.retry` without `notifications` held by no test (both; 4);
the replay ring (the server's reader; 1);
`notifiable`'s store error dropped without a line (3);
"every notification" read as a regular user's rule (both; 9);
two losses at the update unstated (the server's reader; 9);
the concrete path's `GET` undescribed (both; 2);
no test of a text for every capability (6); words:
a UI test's docstring naming the capability where the owner's session writes,
and the message's tests.
All done in one rework.

The second reading, of the server, found no must and two shoulds,
both missing tests, both done in the builder's last round:
the replay of `server_backup_failed`
(`toldKinds` asking `""` for the kinds of `notifyNeeds` passed every test)
and `TestNotifiableFailsClosed`, which reached only the user's read
(a bare `false` after `holds` passed it).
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

**Seen and left.**

- What the user is told is read a few milliseconds before the lock
  under which the ring is replayed,
  so a change of their role in between is not seen by that replay:
  acceptable; the server's reader's word (D26-C).
- 0105 gives `notifications` to a soft-deleted role too,
  where 0022 passed them over: harmless; the server's reader's word (D31-C).
- The down part sorting by value survived as an equivalent mutant,
  the store writing every list sorted; the builder's word.
- The classes `no-passwords` and `no-notifications`,
  which `CAPABILITIES` now sets, are used by no rule and no markup:
  nothing shows; the tests' reader's word (D32-C).
- The UI kit's `stub_me` cannot serve the personal page,
  its user not being in the store; the two new UI tests stub as their file does;
  the builder's word (D23-A, built in Block 5).
- A timing test failed once under load: `TestNewerWriteReplaces`,
  a wait of 10 s, in the first race run at load 28 beside another session's;
  it passed alone under `-race`, and the race run after the rework passed;
  not the block's; the builder's word (D22:
  sent to the session "Fix flaky tests").
- The `reflow.sh` warnings of `docs/api-v1.md` and `docs/ui.md` are the base's.
  Nothing to do.

**For the completion gate.**

1. D11-A gives `notifications` only where `preferences` is held today:
   a role or an integration's maximum with `read` but without `preferences`,
   D7's own case,
   now gets no notification until the owner switches `notifications` on for it,
   where at the restatement the coordinating session had said that nothing
   changes for anyone; its subscriptions are kept and passed over,
   and its users remove them (D7-E) (D17-A: left).
2. Where `preferences` is switched off for every role,
   0105 switches `notifications` off too (D12-A):
   every user but the owner, still sent to before,
   nothing asking `preferences` at a delivery, is told nothing.
3. An older binary run after 0105
   makes roles and approves integrations without `notifications`:
   once a binary of 105 runs again, their users are told nothing,
   an integration's subscriptions passed over,
   until the owner gives it.
4. An integration's own user,
   or one of its users linked to nobody,
   is still logged and handed to an embedding app's deliverers for every kind
   outside `notifyNeeds` (the plan's step 5);
   its subscriptions and event streams follow the chain (D33-A: Block 5).
5. What a user notices:
   being told needs `notifications`: Web Push, their own event streams
   and so the page's toasts, an embedding app's deliverers,
   the log's line `notification`;
   so do listing and making subscriptions, and the rules of what notifies;
   `preferences` keeps the settings alone.
   The update gives `notifications` wherever `preferences` is,
   so the default roles notice nothing and guests are as before.
   Each role and each maximum has one switch more, in six languages,
   and the card's line names `notifications`.
   A user of a disabled role no longer gets their own subscription's notices.
   An integration whose maximum lacks it:
   its subscriptions are passed over and kept, its streams get none,
   its list, subscribing and rules answer `403`;
   a call at `view` or at `control` holds it.

**What verified it.**

- The builder, on the first tree:
  the new and changed tests seen failing on an export of the base with them
  copied in (in the store `TestNotificationsMigration`, `TestSeededRoles`,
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
  `test_users_and_roles`, seven switches, not eight,
  `test_register_and_link`, no switch); mutants:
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
  0 warnings), each 0, and the guidelines check, twelve all well;
  the UI tests of the changed files and `test_parts_guard.py` in all four cases,
  308 passed;
  the whole UI suite in 1100-en with `test_notifications.py` in four cases,
  997 passed and 8 failed,
  all of them the two new tests moved onto the kit's `stub_me`;
  rewritten on their file's own stub, `test_notifications.py` in four cases,
  44 of 44; the scripts of `packaging/`, `tools/`,
  `app/` and `.github/` searched for a capability set.
- The server's reader, on the first tree:
  the eleven released stores migrated up, and odd `max_caps` lists up and down,
  by probes; escaped and unclean paths of the new routes;
  the mutant of `notifyCaps`, which passed `internal/server`;
  `go test -count=1 ./internal/server` and the store's migration, release,
  seed and role tests, passing; `-race -count=2` of the block's tests.
- The tests' reader, on the first tree:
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
- The builder, after the rework:
  each new or changed test seen failing without its change (the replay with the
  old `since()`, the fail-closed test without its Error line,
  `TestServerBackupNotifyNeeds` under the readers' mutant,
  `TestPageCapabilitiesAreTheServers` without `cap.notifications`,
  `TestOpenAPICoversRoutes` without the `GET` route); `make ui`,
  `make ui-check`, `go vet` for three platforms,
  `go run ./tools/apitypes -check`, each exit 0, `gofmt -l .` printing nothing;
  `go test -count=1` of the same ten packages, each ok;
  the race run alone at load 7, 368 s for `internal/server`,
  246 s for `internal/store`; `make cross`, `dist/` removed after;
  `reflow.sh --check`, 0 errors on the five changed Markdown files;
  in a scratch clone at the base, `commit-msg.sh` (0 errors, 0 warnings),
  `changelog.sh check --staged --strict` and `sync-docs.sh --check`, each 0,
  and the guidelines check, twelve all well;
  `test_notifications.py` and `test_parts_guard.py` in all four cases,
  112 passed; the whole UI suite in 1100-en, 972 passed, exit 0.
- The server's reader, on the reworked tree:
  two mutants, each passing every test (the two shoulds);
  `TestNotificationReplayedWhileTold` failing with the old `since()`;
  `make ui`, and `go test -count=1 ./internal/server`, ok;
  `-race -count=3` of the new tests and the resume's.
- The builder, the last round, tests alone:
  both new cases seen failing under the second reading's mutants;
  `gofmt -l .` printing nothing, `go vet ./internal/server`,
  `go test -count=1 ./internal/server`, each exit 0;
  `-race -count=3` of the two tests.
- The coordinating session:
  in a clone with the commit, `commit-msg.sh`, 0 errors and 0 warnings,
  `changelog.sh check --staged --strict`, the change carrying its bullet,
  and the guidelines check over the range, twelve checks all well;
  on the carried tree with the rework, before the last round,
  go test of `internal/store`, `internal/server`, `internal/serverbackup`,
  `internal/push`, `internal/notify` and `cmd/massimo`: each ok, exit 0;
  the whole UI suite in 1100-en: 1000 passed, exit 0;
  on the final commit, go test of `internal/server`: ok, exit 0.
- Not run: the whole `go test ./...` on the committed tree,
  which is the pull request's CI;
  the race run of `internal/notify` after the rework,
  and of the whole of `internal/server` after the last round,
  whose two tests ran alone under `-race -count=3`;
  `test_users.py` and `test_integrations.py` in the three cases but 1100-en
  after the rework, which touched neither;
  no emulator run, nothing of the app changing; no hardware.

### Block 5: Leftovers

Built on `main`, for the next version, from `main` as it was on 2026-12-07,
recorded again on `main` of 2026-12-08;
written for D35 to D41 as taken, their recommended options.
Merged into `main` (#579); its account is under How it went, below.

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
     - D20-A: `TestPushThroughIntegrationWhileItsCallIsLetIn` gains "the
       integration's user past its end" and "the linked user past its end",
       each set with `UpdateUser` and a time passed and undone,
       the rows as at the same user's disabling;
       its comment names the ends (as built:
       and a call for the linked user through the integration is refused
       `user_disabled` at either end).
     - SubscriptionRemoval.D6-A: `stillRefused` asks `isRefusal` too: `403`,
       `capability_required`,
       `{"capability":"notifications"}`
       and `capability "notifications" required`,
       as `TestNotificationsRoutes` does (as built:
       a call with an integration's key is refused `403` `forbidden`,
       the same text and no parameters,
       so the helper takes the expected refusal per step).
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
       a store error fails closed with `notifiable`'s Error line,
       as now (as built: the helper is `chainHolds`, with `holds`' signature;
       it also intersects the integration's own user's role for the user of an
       identity,
       and asks `read` beside `notifications` and the kind's own capability,
       D46-A).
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
       nothing where the password's ask or the store's call refused it (as
       built:
       also rows where the request is answered an error once its keys went,
       and the row's `detail` is
       `{"cause", "integration", "key": {"id", "uuid", "name"}, "heirs"}`).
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

#### How it went

Built as D35-A to D40-A have it, in the five commits of the plan on one branch,
one pull request (#579), merged as "merge(IntegrationLeftovers/Block-5):
Who is told, the audit of revoked keys, the gate's tests".
No migration; the store stays at 109.
D41-A's run followed the merge (After Block 5, below).

**What it made.**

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
   - `stillRefused` checks the `403`'s code,
     parameters and text through `isRefusal`,
     not its status alone (SubscriptionRemoval.D6-A; Different from the plan,
     1).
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
   revokes"**
   (D29-A, D39-A, D40-A):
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

**Different from the plan,** item by item; each the owner's to change.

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
   no test signs in as `viewer1`, so `helpers.py` has no constant for it;
   the other way: a constant beside the operator's and the guest's.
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
    which had changed only plans since,
    so each commit's change is the builder's last
    (the drafter's comparison of the changes).
12. **The Verification's local runs** follow the owner's rules for this run:
    the touched packages at `nice -n 10`; `make race`, `make cross-check`,
    the whole Go suite and the whole UI suite left to the pull request's CI
    (Seen and left, for the UI suite).

**Choices the plan left open.**

- `chainHolds` has `holds`' signature,
  so `notifiable` takes one of the two by the user's `IntegrationID`;
  the other way: one helper with a branch for an integration's user.
- The revoke's keys after a failed read:
  `setIntegration` says whether it committed; the other way:
  its read after the commit with a context that is never cancelled.
- The failed read after the commit is made by a trigger,
  which makes the integration's row unreadable at its change of state (its
  version set to text) and which the commit keeps:
  a cancelled context could not be timed to land just after the commit;
  the other way: a cancelled context, as the rework had suggested.
- The not-told checks read the log's line,
  written before any deliverer runs;
  an embedding app's deliverer, on a goroutine of its own,
  is waited for where it is told;
  the other way: a wait for the deliverer where it is not told.
- `stillRefused` takes the expected refusal per step (Different from the plan,
  1); the other way: a helper for each shape.

**What the readings found.**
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
  but the linked user's end (Different from the plan, 2);
- the tests wait on signals, not sleeps;
  the tidy of `TestNotificationsThroughIntegrationFollowItsChain` weakened
  nothing;
- the UI kit's `viewer1` clashes with no test:
  none uses or creates it, and the counts of users are read live;
- the documents and the fragments are true;
  D34-A's bullet is true of migration 0104.

No must.
The shoulds, between them:
keys revoked without a row where the read after the commit fails (Reader A; 6);
a chain without `read` still logged and handed on (Reader A's probe; 5);
the linked user's end held by no line of `actingFor` (Reader B; 2);
the audit's test missing the request's row, time, address and token (both; 8);
the OpenAPI file's long line (Reader B; 9);
an integration's user holding a key of its own from an earlier version,
now silenced with the own user (Reader A; Seen and left);
the whole UI suite not run (Reader B; Seen and left);
the heirs' guard without a test (Reader B; Seen and left);
the messages' opening, "AP IntegrationLeftovers v1.3, Block 5 (…)",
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

**Seen and left.**

- An integration's user holding a key of its own from an earlier version
  (D30-C) is now silenced while the integration's own user may not be told,
  that is, disabled, past its end or of a role without `notifications`,
  where before it was sent to:
  a call with that key is bounded by `principalFor` alone,
  which never reads the integration's own user,
  while `chainHolds` adds the own user, as D36-A names it.
  Found by Reader A; left, the coordinating session's word (D42-C, below).
- The heirs' guard, `[]` for none in `auditRevokedKeys`,
  has no test: the store never returns heirs as nil,
  so a mutant without it passes; harmless.
  Found by Reader B; left, the coordinating session's word (D43-C, below).
- The whole UI suite was not run locally:
  the builder's run in 1100-en was cut after 8 of 1036 tests by a session
  restart and not started again;
  `run.sh` makes a user more in every set, and Reader B found no test that its
  count or its name would disturb.
  The pull request's CI runs it in four cases; the coordinating session's word.
- The guidelines check over the five,
  with the worktree's older guidelines submodule, had two findings:
  `AGENTS.md` stale, and `docs/api-v1.md`'s heading of 117 characters,
  already on `main`; with the submodule `main` pins, both are gone,
  twelve checks all well.
  The coordinating session's word.
- Before the change, the not-told checks of an embedding app raced its
  deliverer's goroutine; the log's line is the deterministic check,
  and Reader B found that they could race only under a mutant.
  The builder's word.

**For the completion gate.**

1. D21-A's run follows this block's merge (D41-A): on a test store of `main`,
   `store downgrade -to 104`, `-to 103` and `-to 26`, each "nothing to do";
   then a binary of `maint/0.17` serves `main`'s store file on the loopback with
   the fake Cube, and `main`'s binary serves it again (After Block 5, below).
2. Two of the departures go beyond D36-A's list,
   as `principalFor` and `admittedNow` read a call:
   the own user's role bounds the identity's user (Different from the plan, 4),
   and `read` is asked beside `notifications` (5);
   so an integration's user is now told nothing anywhere while its maximum or a
   role in its chain holds `notifications` without `read`,
   and the user of an identity nothing while the own user's role lacks
   `notifications` (D46-A, below).
3. What a user notices:
   an integration's own user, and one of its users linked to nobody,
   no longer has a `notification` line in the log or a delivery to an app that
   embeds the server while its chain refuses it: the integration switched off,
   its maximum or a role in the chain without `read`,
   `notifications` or the kind's capability,
   the user or the own user disabled, past their end or of a disabled role;
   a regular user past their end date is told nothing:
   no line of the log, no toast on an open page, no embedding app's delivery,
   where until now the log, an open page until its stream's next keep-alive
   and an embedding app still had them;
   the audit has a row `token.revoke` for each key that approving a request
   attached to an integration, or revoking an integration, revokes,
   beside the request's own row, also where the request answered an error
   after its keys went;
   the changelog has three bullets more: Fixed, Added and Changed.
   Nothing changes on the page or in the store's schema.

**What verified it.**

- The builder, on the first trees (on "chore(aps): IntegrationLeftovers v1.3"):
  each new test seen failing without its change (the refresh's test with the
  refresh of `keepAlive` cut;
  the integration's user's end with it dropped from `actingFor`;
  `stillRefused` with the push routes on `preferences`;
  the three UI tests without `viewer1`, 3 of 3 on the guard's console `404`,
  passing with it; step 3's four tests on step 2's code,
  and its four mutants each caught;
  step 4's tests with the store returning no keys and the handler writing no
  rows); `make ui`, `gofmt -l .` printing nothing, `go vet` for linux,
  windows and darwin, `go run ./tools/apitypes -check`, each exit 0;
  `go test -count=1` at `nice -n 10` of `internal/store`, `internal/server`,
  `internal/push`, `internal/notify`, `internal/serve`, `internal/serverbackup`,
  `internal/testkit/storekit`, `cmd/massimo`,
  `tools/identifiers` and `tools/ui-test/idioms`, each ok; `reflow.sh --check`,
  the findings the base's; in a scratch clone, per step, `commit-msg.sh`,
  0 errors and 0 warnings, and `changelog.sh check --staged --strict`, each 0,
  and the guidelines check over the five, twelve all well;
  `test_notifications.py` and `test_parts_guard.py` in all four cases,
  114 passed; the whole UI suite in 1100-en cut after 8 tests (Seen and left).
- Reader A, on steps 3 and 4:
  the probe of a maximum without `read`;
  step 3's four tests on step 2's code, each failing for its reason;
  at `nice -n 10`, `make ui`, `go vet` and `gofmt` of the touched files,
  the store's integration tests and eleven server tests, each exit 0.
- Reader B, on every step:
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
- The builder, after the rework (on the same base):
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
- Reader A, on the reworked steps 3 and 4:
  three mutants of the rework, each caught;
  at `nice -n 10`, `make ui`, `go vet` and `gofmt` on `internal/server` and
  `internal/store`, `go test -count=1` of the whole of `internal/store`,
  and of `internal/server`'s audit, notification, integration and push tests,
  each exit 0.
- The builder, recorded again on "merge: maint/0.17 into main,
  with the SteadyTests v1.14 run NOTE":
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
- The coordinating session, on the five carried onto `main`'s head,
  each signed:
  in a clone, `commit-msg.sh` for each, 0 errors and 0 warnings;
  `changelog.sh check --staged --strict` for each,
  steps 3 and 4 carrying their bullet and the others owing none;
  the guidelines check over the five with the submodule `main` pins,
  twelve checks all well.
- Not run: the whole UI suite, `go test ./...`, `make race`,
  `make cross-check` and the Windows runs on the committed tree,
  which are the pull request's CI;
  no emulator run, nothing of the app changing; no hardware.

### After Block 5: the rollback run (D21-A, D41-A)

Not a block: a run once Block 5 is merged,
made on 2026-12-08 and recorded in a NOTE,
"NOTE IntegrationLeftovers v1.3: the downgrade run", folded in below.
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

#### How it went

Made on 2026-12-08 on test stores alone (the loopback, the fake Cube,
`MASSIMO_ENV_FILE=/dev/null`), with `main`'s binary at "merge:
maint/0.17 into main,
with SteadyTests v1.15" and `maint/0.17`'s binary (schema 26).

1. **The store, made by `main`'s binary:**
   a first owner, a user of a new role that holds `notifications`,
   that user's API key, an integration approved with a narrowed maximum,
   its user linked to the first user,
   one push subscription made through the integration and one of the user's own;
   then `notifications` switched off for every role.
   `store info`: schema 109, `min_reader` 24.
2. **`store downgrade`, the server stopped:**
   `-to 104`, `-to 103` and `-to 26` each answer that the file is at schema
   109 (`min_reader` 24), which a binary for that version opens,
   and that there is nothing to do; exit 0, the file's SHA-256 the same
   before and after each, no copy made.
3. **`maint/0.17`'s binary serves the file:**
   it logs that the store is at a newer schema and opens it as it is (schema
   109, binary 26), no warning and no error; the sign-ins,
   the user's key and the integration's key work;
   it shows `notifications` as a stored capability it does not know;
   it writes a user, a key and two subscriptions,
   the one made through the integration naming no identity (the D18-C case).
4. **`main`'s binary serves it again:**
   no migration runs, the schema stays 109; every user, key, link, role,
   maximum and subscription of steps 1 and 3 is there, and every call works;
   with `notifications` still switched off the subscription lists answer `403`;
   switched on again, the user lists all four, the integration only its own.

**What it shows.**
A rollback from a store at 0105 (and 0104) to 0.17 needs no downgrade and loses
nothing: 0.17 reads and writes the file,
and `main` serves it again as it left it.
D21-A's question, whether a rollback across 0104 and 0105 holds, is answered.

**Seen and left.**

- While 0.17 runs, the integration acting for the linked user lists the user's
  own subscription too, and under 0.17's rules could remove it;
  `main` lists only the one made through the integration (D3-A) again at its
  next start (D44-C, below).
- 0.17's `store info` leaves an empty `-wal` and a `-shm` beside the file;
  `main`'s next open removes them (D45-C, below).

## How the run went

The run followed the plan's gates: Blocks 1 and 3 were built at the same time,
each in a pull request against `main`,
and Block 2 on top of Block 1 once that was merged (#513, #518, #514);
Block 4 was built on `main` with AP SubscriptionRemoval merged up (#530);
Block 5 was built on `main` of 2026-12-07 and recorded again on `main` of
2026-12-08 (#579), and the downgrade run followed its merge the same day.
Each block was built by one builder in an exported copy of `main` and read by
two readers; the second reading, where one was made,
read the reworked tree again,
and a last round answering it was read by no one in Blocks 1 and 3 (the plan's
account under each block's How it went).
Nothing was released and nothing retired by the run itself;
the retirement follows this revision.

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
- v1.4 (2026-12-08): every NOTE folded in at the owner's word before the
  retirement: NOTE IntegrationLeftovers v1.0: gate decisions;
  NOTE IntegrationLeftovers v1.0: how block 1 went;
  NOTE IntegrationLeftovers v1.0: how block 3 went;
  NOTE IntegrationLeftovers v1.0: how block 2 went;
  NOTE IntegrationLeftovers v1.1: how block 4 went;
  NOTE IntegrationLeftovers v1.3: how block 5 went;
  NOTE IntegrationLeftovers v1.3: the downgrade run;
  with D42-C to D46-A of the completion gate of 2026-12-08,
  "EXEC retire" as recommended, nothing carried over;
  Blocks 1 to 5 marked merged (#513, #518, #514, #530, #579).
