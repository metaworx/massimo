# AP KeyLife v1.3: The life of API keys

## TL;DR

API keys have a life of their own:
an idle limit, an optional end date, New secret.
From v1.3 every change that gives access asks for the password,
a key may be held to a list of addresses,
and such a key may manage other users.
Blocks 1 to 5 are merged, 6 to 8 built; 9 to 12 are v1.3's.

- D17-A, D19-A → a session is asked once 5 minutes have passed
  since a password was last entered on it; a pasted key at every change
- D22-A → giving access asks, taking it away never;
  a key used directly makes keys, and users without a way in, freely
- D18-C, D21-A → Change… and New secret on any key ask;
  Create key in a session asks
- D20-A, D23-A → no password: the provider;
  none ever: the first password or account free
- D25-A → an address list per key, inherited
- D26-A → a switch on a listed key: other users managed without the password
- D24-A, D27-A → no app change; no second factor for keys
- D28-A to D47-A → decided in the writing

### Blocks

1. Copy: the key shown once, drawn with the shared copy part (#477, merged)
2. Gap: a key's sessions end with its end; keys made by keys (#481, merged)
3. Idle limit: the setting, a key's exclusion, the check (#482, merged)
4. End date: set and moved per key, shown on its row (#484, merged)
5. Re-key: the route and "New secret" (#490, merged)
6. Docs: Turn off after a new secret elsewhere (D13-A, built)
7. Who changes a key's life: its holder and its user (D9-A, D10-A, D15-A, built)
8. A new secret counts as a use (D12-A, D16-A, built)
9. Ask: the password asked for keys and one's own sign-in, the page's dialog
10. Give: every other change that gives access asks (D22-A)
11. From: an address list per key (D25-A)
12. Switch: a listed key manages other users (D26-A)

## Discussion

### What the owner decided

**In AP MobileApp v1.4** (2026-11-21), on My profile's keys,
recorded there as "AP KeyLife, a plan of its own to come":

- **MobileApp.D75**, the expiry, in the owner's words:
  "BA+B, where a key can be excluded from A. but not integration keys,
  they should also be subject to A, and have an optional B".
  So (A) an idle limit for API keys, a server setting,
  from which a key may be excluded, but an integration's key never;
  and (B) an optional end date per key, an integration's key included.
  The evaluation behind it weighed what an ended key breaks, quietly:
  the app forgets its kept login at the `401`,
  Home Assistant has to register again,
  and the settings file's key, which the bootstrap adds back only where its
  hash is unknown, would no longer let the owner in (D3-A below).
  It also found that a session's use should count as its key's use for the idle limit.
- **MobileApp.D76-A**, the re-key: "New secret" on a key's row;
  the id and the label kept, the new secret shown once,
  the key's sessions ended but the caller's own.
- **MobileApp.D77-A, D78-A**:
  the last use and its address are on every row: built, nothing to do.
- **MobileApp.D79-A**, the renewal: none,
  since use renews a key under the idle limit; weighed again here,
  with the end date, as D4-A.
- **MobileApp.D80-B**:
  `DELETE /api/v1/me/token` is built; as a revoke,
  it takes the key's heirs with D5-A.
- **MobileApp.D81-A**:
  a key is never shown again, the store keeping only its hash,
  and the re-key is the way back: nothing to build.
- Two gaps, for this plan to close first:
  a session made from a key checks only the key's revoke, not its end;
  and any key can make more keys,
  so revoking a leaked key leaves the keys it made.

**At this plan's TL;DR gate** (2026-11-27):

- **D1-A**:
  the copy fix is Block 1, its own small pull request, first:
  the key just made is drawn with the shared `Copy` part and its icon;
  the re-key's new secret (Block 5) is shown in the same box.
- **D2-A**:
  the idle limit is off until the owner sets a number of days,
  so that no key ends because of an update.
- **D3-A**:
  the settings file's key (`MASSIMO_API_TOKEN`,
  `from_settings` in the list) is exempt from the idle limit and takes no end date,
  since an ended one would lock the owner out.
- **D4-A**:
  a key cannot move its own end date;
  the key's user (signed in) or an admin moves it.
  An end date that renews itself would just be the idle limit again.
  "Itself" means that the bearer of the request is that very key;
  a session is not the key.
  D9-A, below, narrows this: a session made from the key counts as the key.
- **D5-A**, narrowed by the owner:
  revoking a key also revokes the keys it made, recursively,
  on a revoke alone, not when a key ends by its end date or the idle limit.
  In the owner's words: "if I use a key from the app to sign in and then in
  the interface create a new key, this should not be a heir of the phone's key
  that created the session. only if the key itself was used directly."
  So a key is an heir only where the bearer of its making was an API key;
  one made by a session, any session,
  one made from a key by `POST /api/v1/login/key` included,
  is no key's heir.
  One column records the maker, with its migration.

### The owner's, taken as recommended under PLAN++

PLAN++ cleared this plan's gate, so the run takes each A;
the owner may name another before the block that needs it:
D8 before Block 2, D6 and D7 before Block 3.

- **D6.
  What an ended key is.**
  - **A (recommended).**
    A state read at each check, from the key's end date,
    its last use and the limit: nothing is written when a key ends.
    It stays listed, marked Ended with the reason, with Revoke;
    it lives again where its end date is moved later,
    the limit raised or turned off, or the key excluded,
    and its session with it while the session's own 30 days last.
    Its use never brings it back:
    an ended key is refused before its use is written.
  - **B.**
    Final: the first check that finds a key ended writes so (a column `ended_at`),
    and nothing brings it back; it is listed as ended until it is revoked,
    and a date moved, an exclusion or a limit raised counts for live keys alone.
- **D7.
  Who excludes a key from the idle limit.**
  - **A (recommended).**
    Who manages the key's user (`users`, or `guests` for a guest it reaches,
    within the rank rule: the server's `may.manage`),
    at Create key and on the key's row.
    The limit stays the policy of whoever sets it:
    an owner or an administrator excludes their own keys as anyone's,
    and a user who manages nobody keeps the limit on their keys.
  - **B.**
    Also the key's own user, signed in, as D4-A lets them move its end date.
- **D8.
  The keys the settings file's key made, when the file's token changes.**
  - **A (recommended).**
    Revoked with it: the bootstrap revokes the old key when the file's token changes,
    and that is a revoke;
    the file is how the owner ends a token that may have leaked,
    and the log line says how many keys went with it.
  - **B.**
    Kept: the bootstrap's revoke is a rotation, not a leak;
    only a revoke under a user's tokens, `DELETE /api/v1/me/token`
    and a user's removal take heirs.

### At the completion gate and after

The run's completion gate (2026-11-28) raised D9 to D13 from the second readers' findings;
their options are in the run's NOTE
(`2026-11-28_00-16_NOTE_KeyLife_v1.0_how_the_run_went.md`).

- **D9-A, what a key's own holder may do to its life** (2026-11-28):
  a session made from a key counts as the key for its life:
  its end date, exclusion and new secret are refused from it, as from the key;
  and `POST …/tokens` with an API key as bearer takes no `idle_exempt`.
  A leaked key can then neither sign in and lift its own end
  nor mint a key that never idles out.
- **D10-A, what the key's user may undo of a manager's choice** (2026-11-28):
  lifting or removing an end date,
  and a new secret for a key kept from the idle limit,
  need who manages the user, as the exclusion does (D7-A);
  the key's user may still set or shorten an end.
- **D11-A, a new secret and the key's heirs**,
  as recommended with `PLAN+` (2026-12-04):
  heirs stay, as built;
  Revoke ends a key and its heirs,
  and New secret's question says how many it made.
- **D12-A, a new secret and the idle clock**, the same:
  a new secret counts as a use, since it is handed to whoever will use the key.
- **D13-A, the app after a browser's new secret for the phone's key**, the same:
  the app's Turn off says revoked while the key lives with its new secret;
  the code stays, AP MobileApp's session takes the app's words,
  and `docs/app.md` says it.
- **D14-A, what comes next**, the same:
  this revision builds the above, and the plan stays open.
- **D15-A, keeping a key from the limit by `PUT`**,
  the owner's at v1.1's plan gate (2026-12-04),
  "with a warning on the button in the UI if not logged in with password/provider",
  and "if the app does need to do that, a new login by password is required":
  `PUT …/tokens/{id}` refuses `idle_exempt: true` too,
  where the bearer is an API key or a session made from one,
  whatever key it names.
  Not taken: `PUT` as built, D9-A binding the key's own life and `POST` alone,
  by which a key could make a plain key and then keep that one from the limit.
- **D16-A, how a new secret counts as a use**, which D12-A decided,
  the owner's, the same:
  the time the secret was made is a column of its own, `tokens.secret_at`,
  and the idle clock counts from the latest of the key's last use,
  its making and that time;
  "Last used" and its address stay what the key's uses were.
  Not taken: the new secret written as a use, which would show a use
  nobody made with the key and lose its real last use and address.

### At v1.2's completion gate

The second reading of v1.2's run found that a key, or a session made from it,
reaches a password sign-in, and that another key of the same user changes a key
(the run's NOTE, "The second reading").
The owner answered on 2026-12-04 and 2026-12-05,
D17-A to D21-A in words and D22-A to D27-A as recommended,
and cleared the plan gate of this revision with `PLAN++`.

- **D17-A, an in-page dialog that asks for the password**, in the owner's words:
  "implement an in-page ask-password dialog.
  this can be used to ask for the password here and also in the place where we
  had used a warning before.
  so every change can still be done from the UI by passing the password.
  a session (not a key) could me marked by the last time a password was entered
  (if ever) and the dialog would only come again after 5 minutes
  (or the phone sends a clear request when locked)".
  Taken with it: the mark is kept in the server's memory,
  so a restart forgets it; a page signed in with a pasted key,
  which has no session, is asked at every change,
  the proof going with the request; for the phone,
  the page sends "forget" when the app leaves the screen,
  so no app release is needed (unverified on a phone).
  It covers one's own password and the provider link, and turns D9-A and D15-A,
  and Block 7's warning lines, from refusing into asking.
- **D18-C, other keys of the same user**:
  "C ask for the password?":
  Change… and New secret on any key ask for the password; Revoke never asks.
- **D19-A, every session alike**:
  every session is asked once 5 minutes have passed since a password was last
  entered on it, however it signed in;
  a password sign-in counts as an entry.
- **D20-A, users without a password**:
  they pass by a provider sign-in, a fresh one counting as an entry;
  a key's sign-in (`POST /api/v1/login/key`) of such a user is told to sign in
  with the provider;
  a user with keys alone gets its first password from a manager,
  or by `massimo user passwd` on the box.
- **D21-A, Create key**:
  in a session, any session, it asks (D19-A);
  a key used directly creates keys without being asked.
- **D22-A, giving access asks for the password; taking it away never does**:

  | Action | Session | Key used directly |
  |---|---|---|
  | Set or change a password (one's own, another's, a new user's) | asks | asks |
  | Link a provider account (the own link and an admin's identity routes); add or change a sign-in provider | asks | asks |
  | Give rights: roles to a user, enabling a user, approving an integration | asks | asks |
  | Restore a server backup (it can replace users and passwords) | asks | asks |
  | Change a key's life, New secret, the idle limit setting | asks | asks |
  | Create a key; add a user with no way to sign in | asks | free |
  | Revoke, delete, disable, remove rights | never | never |

  A session is asked unless a password was entered on it in the last 5 minutes;
  a key used directly sends the password's proof with the request.
  What a key makes freely are its heirs and go with its revoke,
  not with a mere end (D5-A).
  An integration's calls are never asked: read in the code on 2026-12-05,
  not tested, such a call can add no user and give nobody a password,
  key or provider link (`noWayIn`, `mayAdd`, `internal/server/users_api.go`).
  A server without regular users (open mode) and the command line on the box are
  not affected.
  "Give rights" is the principle's wording:
  any other route that gives access belongs to it,
  such as a role's capabilities widened, a disabled role or capability enabled,
  a guest's end moved later,
  an integration's maximum raised or a new instance accepted,
  and an upload that later gives access.
- **D23-A, the first password**:
  while the server has never had a password or a provider account,
  a key may set the first one,
  as the `MASSIMO_API_TOKEN` bootstrap makes `owner` without a password;
  deleting them later does not reopen this.
- **D24-A, no app change in v1.3**:
  the app's Store login makes its key natively with the page's session
  (`Bridge.kt`, `keep()`; `ServerApi.createKey`);
  with a session older than 5 minutes the server refuses, and signing out,
  in again and storing works; a clearer flow comes with the next app release.
  The owner's reading was that the app then says "Not signed in:
  sign in with your password first."; the Analysis finds otherwise (D30-A).
- **D25-A, an address list per key**:
  each key gets a list of addresses or CIDR ranges, empty for anywhere,
  as today; its sessions and the keys it makes inherit the list.
  It is checked against `Server.clientIP`;
  a limited key's request forwarded by a proxy the server does not trust is refused,
  as the open server's local-network check refuses such a request.
  Integration approval offers "accept this integration's key only from this address",
  off by default, the request's address being shown already.
  The documents name its limits:
  a compromised host at an allowed address;
  a reverse proxy must be in `-trusted-proxies` (`MASSIMO_TRUSTED_PROXIES`,
  none by default);
  an address that DHCP changes locks a key out;
  an IPv6 host often needs its /64;
  it is not meant for the phone app's key.
- **D26-A, a per-key switch for managing other users**:
  set with the password, only on a key with an address list.
  A switched key may, without the password,
  add users, set other users' passwords and give them roles,
  its user's rights and the rank rule still bounding it.
  Everything else stays the password's:
  its own user's sign-in (password, provider link),
  any key's list, switch, secret and life,
  sign-in providers, role definitions, integration approval, backup restore.
  Keys it makes do not inherit the switch.
  The documents say plainly that whoever controls the allowed host can make with it
  a sign-in that works from anywhere,
  and advise a script's own user with a narrow role
  (with `guests` alone it manages nothing but guests).
- **D27-A, no second factor for keys**:
  TOTP stays for people, AP SecondFactor v1.0, planned and not built;
  once it is built, the password dialog asks the code too of a user who has one.

### Decided in the writing

- **A session's use is its key's,** as MobileApp's evaluation found:
  where `touch` writes a session's last use, at most once an hour,
  it writes its key's too, with that use's address.
  A phone in use so keeps its key,
  and the key's row says when and from where it, or its session,
  was last used.
- **The idle clock** is the key's last use,
  or its making where it was never used, in whole days, at most an hour late.
  The limit applies at once:
  a key unused for longer ends at its next check,
  which the setting's line says before it is saved.
- **A key changes nothing of its own life**, as D4-A says of its end date:
  where the bearer is that very key,
  its end date, its exclusion and its secret are refused (`403`).
  It still revokes itself (MobileApp.D80-B),
  and a session made from it is not the key (until D9-A: v1.1, below).
- **An heir is made by** a `POST …/tokens` whose bearer is an API key (D5-A),
  for whichever user;
  never by a session's, nor by the command line, the bootstrap,
  or an integration's collection of its key.
  A revoke follows the makers from key to key in any state,
  so a key ended in between passes its maker's revoke on to its own heirs.
  A user's removal revokes its tokens, so their heirs go too;
  a password set by someone else ends sessions alone, which make no heirs.
  An heir lives past its maker's end, as D5-A narrows it:
  a key with an end date may make one without, and only a revoke reaches it.
  The revoke's answer and its log line name the heirs.
- **The settings file's key is known by its hash**, not by a mark on its row,
  as `from_settings` is (MobileApp.D86-A):
  the store keeps in memory the hash the bootstrap last applied,
  at the start and at each reading of the file,
  and the idle rule passes over that key.
  Its row takes no change (`409`), as it takes no Revoke.
- **An integration's key** takes its end date on its row,
  in its own user's panel under System settings → Users,
  from a holder of `users` or `integrations`; not at the approval.
  It takes no exclusion (`400`, MobileApp.D75) and no New secret (`403`):
  the integration learns its key by its approval's code alone,
  and an ended or revoked one registers again.
- **The re-key** is an API key's alone, live (an ended one `409`),
  never the settings file's (`409`).
  Its end date, exclusion, maker and heirs stay.
  The old secret's hash is kept in a revoked row of its own,
  so that a client still sending it is answered as an ended token
  and not counted as a guess (MobileApp.D64-A).
  A key has one live session at a time (`AddKeySession`),
  so "the key's sessions" is at most one,
  ended unless it is the caller's (until D9-A, which leaves no such caller:
  v1.1, below).
- **In the app**, the row of this device's key offers no New secret:
  the phone keeps the old secret, and its kept login would fail at its next use.
  A re-key from a browser makes the app forget that login at the `401`,
  as any ended key does.
- **Where the setting is drawn**:
  System settings → Users, under the password sign-in's switches,
  for a holder of `settings`; whole days, 0 for off, at most 3650,
  saved when the field is left.
  It needs `settings`, as the sign-in's switches do,
  so an integration whose maximum holds `settings` may change it,
  as it may change them today (`auth.go:84-87`): left as it is.
- **Builders and pull requests**:
  five pull requests, stacked in the blocks' order, each on the one before;
  Opus sub-agents build a block each;
  the coordinating session reviews, commits signed and opens the pull requests;
  each block's run goes into a NOTE.

**In v1.1:**

- **A session made from a key is the key, for that key's life**
  (D9-A): the bearer that is the key,
  or a session whose key it is (`parent_id`), is refused the key's end date,
  exclusion and new secret (`403`).
  It still revokes the key (MobileApp.D80-B).
- **A new key from the limit**
  (D9-A, D15-A): `idle_exempt: true` is refused to an API key's bearer and to a
  session made from one, at `POST …/tokens` and at `PUT …/tokens/{id}` (`403`).
  D9-A names the key; its session is taken with it,
  being the same key's holder.
- **No caller is a session of the key given a new secret** then,
  so MobileApp.D76-A's "but the caller's own" has no case left:
  every session of the key ends, and `RekeyToken` loses its `keep`.
- **Loosening**
  (D10-A) is judged against the key's end as it stands: a later end,
  or none where it has one, needs who manages the user (`403`), whoever set it,
  so that nothing keeps who did.
  Setting an end on a key without one, or an earlier one,
  stays the key's user's, as making a key with any end does.
- **New secret on a key kept from the idle limit** needs who manages the user (`403`).
- **Against whoever holds a leaked key** none of this is a wall:
  where its user manages its own user,
  a session from the key can still make a fresh key, no heir (D5-A),
  and change what it likes with that.
  Revoke and the audit answer a leak.
- **The page, where it does not manage the user:**
  Change… offers no No end on a key with an end and no later date,
  and New secret is not offered on a kept key.
  The server decides; a refusal is said in the message line.

**In v1.2,** the warning of D15-A,
as read from the owner's words (built in Block 7;
v1.3's D17-A replaces it with the dialog, Block 9):

- **Where it is drawn:**
  the page is signed in neither by a password nor by a provider:
  a session made from a key, as the app's fingerprint makes, or a pasted key.
- **Keep while unused**, at Create key and in Change…,
  for who manages the user (D7-A), is drawn and cannot be turned on;
  under it, in the warn tone:
  "Sign in with your password or provider to turn this on."
  Where it is on, it can be turned off, which loosens nothing.
- **Change… on the key the page is signed in with, or was made from**,
  is drawn, and in place of its form stands, in the same tone:
  "Sign in with your password or provider to change this key."
- **A line, not a tooltip:**
  a touch screen has nothing to hover with.
- **No warning on New secret:**
  on the key the page or the phone holds it is not offered,
  as built (Block 5), however the page signed in.
- **In the app** the way there is the server's row in the app's list,
  "Sign in with password or key", with the password; `docs/app.md` says it.

**In v1.3,** taken as recommended under the owner's `PLAN++`,
each the owner's to change before the block that builds it
(the Analysis gives the code behind each):

- **D28-A, how the password's proof travels.**
  A request that is asked carries the proof in the header
  `X-Massimo-Password-Proof`, on any route and method;
  the proof is the one `POST /api/v1/login/start` with `"purpose": "proof"`
  already gives (`issueProof`), good once, for its user alone, for 5 minutes.
  Not taken: a body field, which the routes' bodies (and `DELETE`, uploads)
  could not all carry; a route that marks the bearer, which a key used directly
  could not use, since it has no session to mark.
- **D29-A, the mark.**
  The server keeps in memory, per session,
  when a password was last entered on it;
  a session is not asked for 5 minutes after it.
  A sign-in by a password, OPAQUE included,
  or by a provider marks the session it makes;
  a proof sent with a session's request marks that session;
  a session made from a key (`POST /api/v1/login/key`) starts unmarked.
  `DELETE /api/v1/me/password-mark` forgets the caller's mark,
  a sign-out and a revoke end it, a restart forgets all;
  `GET /api/v1/me` says until when it stands (`password_until`).
  Keys carry no mark (D17-A).
- **D30-A, the refusal.**
  `403` with the code `password_needed` and its params `user` and `way`
  (`password`, `provider`, `first` or `none`: how that user can answer),
  never `401`: the page drops its token at a `401` (`dropToken`,
  `ui/app.js`) and asks for a sign-in, and a `401` would sign it out.
  So the app's Store login,
  which reads only a `401` as "Not signed in" (`ServerApi.kt`, `Refused`),
  says "The server did not answer as expected:" with the refusal's English text
  after it, not D24-A's sentence; the text is written to read well there.
- **D31-A, users still of version 1.**
  `POST /api/v1/login` takes `"purpose": "proof"` as the OPAQUE start does,
  and answers a proof in place of a session, while `auth.password_login` is on;
  the dialog and the UI suite use it.
  Not taken: `current_password` in every asking request, a password in plain.
- **D32-A, where a handler asks.**
  After the request is read and the caller's rights and the target are checked,
  before anything is written:
  a request refused for its body or its rights is refused as before,
  and a request that is asked writes nothing.
  A proof is spent at the ask, even where the write then fails.
- **D33-A, a route that gives and takes.**
  Judged on the request against what is stored,
  as the table in the Analysis says:
  a role given asks unless its capabilities lie within the old role's;
  `disabled: false` asks only of a disabled user;
  an end moved later or removed asks, an earlier one never;
  a provider's `PUT` asks unless it only disables it;
  a role's `PUT` asks where it adds a capability;
  an integration's `PUT` where it widens the maximum or makes it active;
  `auth.key_idle_days` at any change (D22-A's row),
  `auth.password_login` when turned on.
  `PUT …/tokens/{id}` asks always, a shorter end included (D18-C).
- **D34-A, an integration's calls and the settings.**
  An integration whose maximum holds `settings` reaches `auth.key_idle_days`
  and `auth.password_login` (`integrationCeiling`, `auth.go`),
  which give access, and it cannot be asked:
  a call through an integration that changes either is refused (`403`,
  `setting_not_integrations`);
  every other call through an integration stays unasked, as D22-A says.
  Not taken: letting them through, which leaves a gap D22-A did not mean.
- **D35-A, one's own password.**
  Where `PUT /api/v1/users/{own}` carries the body's `proof` or a right
  `current_password`, as the page's form sends today (`currentPassword`,
  `ui/login.js`), that is the ask's proof as well: one entry, not two.
- **D36-A, the first way in (D23-A).**
  "Never had" is a stored latch, the setting `auth.way_in`, written by the API's
  first password or identity, and found at a check by a query of `users`,
  removed ones included, with a password or an OPAQUE record, and of identities.
  While it is unset, a password set asks nothing, one's own,
  another's or a new user's,
  and neither does a sign-in provider added or changed, an identity assigned,
  or one's own link confirmed, so that a server of providers alone starts so;
  the first password or identity closes it for good.
  Every other ask still asks: the dialog then offers to set the first password.
- **D37-A, the dialog for a user without a password.**
  `way: provider`:
  the dialog offers that user's providers, whose sign-in comes back as a new,
  marked session, and says that the change is to be made again;
  no proof by a provider (`POST /api/v1/login/oidc/finish` keeps making sessions).
  `way: none`:
  it says that a manager sets the password, or `massimo user passwd` on the box.
  `way: first`:
  it offers to set the user's first password, then takes its proof.
- **D38-A, "forget" from the phone.**
  The page sends `DELETE /api/v1/me/password-mark` when the app leaves the screen
  (`visibilitychange` to hidden, in the app alone, with `keepalive`);
  a browser's tab switch forgets nothing.
- **D39-A, Block 7's refusals.**
  With D17-A they ask: the key itself, or a session made from it,
  changes its own life and keeps a key from the idle limit with the password,
  so D4-A's "a key cannot move its own end date" holds without it alone.
  The codes `key_keep_by_key`, `key_life_own_key` and `new_secret_own_key`,
  never released, go with their texts, and so do Block 7's two lines;
  D10-A's rule, who manages the user, stays.
  The page still offers no New secret on its own key or the phone's (Block 5):
  their holder would lose its login.
- **D40-A, the Go tests.**
  An unexported option, `Options.asksOff`, which `storeOptions` sets,
  keeps the asks off for the tests that predate them;
  the tests of the asks, and every server built otherwise, run with them on.
  No flag, setting or variable reaches it:
  nothing outside the package can set it.
  Not taken: a proof in each of the many existing calls,
  which no local run could check (the owner's rule) and CI would find one at a time.
- **D41-A, the UI suite.**
  At its start, the suite gives `owner` a password with its key,
  free under D23-A on the fresh store;
  `api_call` answers `password_needed` with a proof by `POST /api/v1/login`
  and sends the request once more;
  a test marked `fresh_session` gets a page signed in by that password,
  which no dialog stops for 5 minutes;
  the dialog's own tests keep the pasted key.
- **D42-A, the settings file's key.**
  A key like any other under D22-A:
  used directly it sends the owner's proof;
  D23-A's window is its bootstrap case;
  it takes no address list and no switch, its life being the file's (D3-A).
  So the documented recovery, "put a token into it, log in with it,
  set a password" (`docs/api-v1.md`, `docs/store.md`),
  ends once the server has had a password:
  `massimo user passwd` on the box takes its place (D20-A names it).
  Not taken: the file's key exempt from the asks,
  which a key copied into scripts and Home Assistant would make a password
  sign-in for anyone holding it.
- **D43-A, the command line.**
  No flags for an address list or the switch on `massimo user token`:
  the page sets both with the password;
  the command line's own flags stay a later plan, as v1.2 left them.
- **D44-A, the address list (D25-A).**
  `allowed_from`, a list of addresses and CIDR ranges, at most 32,
  stored in `tokens.allowed_from`; a key made by a limited bearer,
  a key or a session made from one, takes the bearer's list where it names none,
  and one within it where it does (`403` else);
  a session follows its key's list at each request,
  so a list narrowed holds at once;
  a key's heirs keep the list they were made with.
  It is checked before the token's use is written; a refusal is `403`,
  `key_address_refused`, and no guess;
  a stream ticket is checked again where it is redeemed.
  The integration's address is the one its request came from, kept at approval
  in `integrations.key_from`, given to the key it collects.
- **D45-A, the switch (D26-A).**
  `manages_users` on the key's row;
  only a key used directly passes by it, a session made from it is asked as any;
  setting it asks, at Create key as in Change…;
  a list removed while it is on is `400`;
  enabling a user, a later end and identities are not in it, and ask.
- **D46-A, an `Idempotency-Key` asked.**
  The command row keeps the `403`,
  and a retry with the same key replays it (`beginCommand`):
  the documents tell a client to send the proof with a new key.
  Not built: freeing the key.
- **D47-A, the migrations and the branches.**
  `0108_token_from` (Block 11) and `0109_token_manages` (Block 12):
  KeyLife holds `0106_token_secret_at`, AP Apartments' branch `0106_devices`,
  AP HeatSource plans `0107`; whoever lands later renumbers, the order kept.
  D23-A's latch is a setting, without a migration.
  Four blocks, one stacked pull request each,
  Block 9 on `claude/keylife-secret-use`.

**Names chosen here**, routine and not decisions of the owner's:
the column `tokens.made_by` and its migration `0101_token_maker`,
the column `tokens.idle_exempt` and its migration `0102_token_idle`,
each with its down part (main's next numbers: see the Analysis);
the setting `auth.key_idle_days` (`store.KeyIdleDaysKey`);
the routes `PUT /api/v1/users/{name}/tokens/{id}`
and `POST /api/v1/users/{name}/tokens/{id}/rekey`,
audited as `token.update` and `token.rekey`; a token's fields `made_by`,
`idle_exempt`, `idle_ends_at` and `ended`,
the bodies' `idle_exempt` and `expires_at`, the revokes' answer `heirs`;
in the store `AddKey` with `KeyOptions`, `TokenAlive`,
`SetTokenLife` with `TokenLife`, `RekeyToken`,
and a token's `EndsAt` and `Ended`; in the page `setKeyIdleDays`,
`setTokenLife` and `rekeyToken`; the branches `claude/keylife-copy`,
`claude/keylife-gap`, `claude/keylife-idle`,
`claude/keylife-end` and `claude/keylife-rekey`, one per block.
With v1.1: the codes `key_keep_by_key`, `key_end_later` and `new_secret_kept`;
the column `tokens.secret_at` and its migration `<next>_token_secret_at`;
with v1.2 the texts `users.keepNeedsSignIn` and `users.keyNeedsSignIn`;
the branches `claude/keylife-turnoff-docs`, `claude/keylife-holder`
and `claude/keylife-secret-use`.
With v1.3: the file `internal/server/asks.go` with `passwordMarks`,
`askKind` (`askGive`, `askMake`, and Block 12's `askManage`), `Server.asks`,
`Server.asksWayIn` and `askRoutes`;
the header `X-Massimo-Password-Proof` (`ProofHeader`);
the route `DELETE /api/v1/me/password-mark` (`forgetPasswordMark`),
audited as `password.forget`;
`GET /api/v1/me`'s `password_until` and `first_password`;
`POST /api/v1/login`'s `purpose`; the setting `auth.way_in` (`store.WayInKey`,
`WayInEver`, `NoteWayIn`); the codes `password_needed`,
`setting_not_integrations`, `key_address_refused`, `key_from_bad`,
`key_from_wider` and `key_switch_needs_from`; the fields `allowed_from`,
`manages_users` and the approval's `key_from_request`,
the columns `tokens.allowed_from`,
`integrations.key_from` and `tokens.manages_users`;
the options `Options.asksOff` and `Options.askClock` (tests alone);
the page's `askPassword` (`src/shared/passwordask.tsx`) and its texts
`passwordAsk.*`; the UI suite's mark `fresh_session` and `OWNER_PASSWORD`;
the branches `claude/keylife-ask`, `claude/keylife-give`,
`claude/keylife-from` and `claude/keylife-switch`.

### Not in this plan

- the command line's own flags:
  `massimo user token` makes a key with no end date, no exclusion,
  no address list and no switch (D43-A),
  and `massimo user tokens` prints its `EXPIRES` as today;
  a later plan, where wanted;
- a renewal (MobileApp.D79-A, D4-A);
- the app: nothing to build (Analysis, "For Block 5"; D24-A);
  its words for Turn off after a new secret elsewhere are AP MobileApp's (D13-A),
  and so is a clearer Store login once a session is older than 5 minutes;
- a count of the keys a new limit ends, before it is saved:
  the setting's line says that such keys end at once;
- a second factor for keys (D27-A);
- a provider's proof without a new session (D37-A);
- the audit's keep days lowered by a holder of `settings` and `audit`,
  which erases traces but gives no access: outside D22-A, the owner's to raise.

### Beside other plans

- **AP MobileApp v1.6**:
  its Blocks 19 to 21 merged.
  Block 21's revoke code and `POST /api/v1/tokens/revoke` landed before Blocks 2 to 5,
  which adapted to them: a revoke by code takes the heirs,
  and a new secret moves the old code.
  D13-A leaves the app's words after a new secret elsewhere to its session.
- **AP ErrorCodes v1.0**:
  Blocks 2 to 5 got their codes in one step on Block 5's branch;
  Block 7 gives each refusal it adds its code and six texts.
- **Migrations:**
  AP MobileApp took 0100, AP ServerBackup 0103, and `main` holds up to 0105;
  AP Apartments' branch holds 0106 and AP HeatSource plans 0107.
  Block 8 takes the next free on `main`, 0106 on 2026-12-04,
  and whoever lands second renumbers.
  Blocks 11 and 12 take 0108 and 0109 (D47-A).
- **AP FailedSignIns v1.0** (pull request 543, `claude/failed-sign-ins`):
  it changes `internal/server/login_api.go`, `me_api.go`,
  `tools/ui-test/conftest.py` and the page's sign-in,
  as Block 9 does; whichever lands later merges the other,
  the conftest's fixtures side by side.
- **AP SteadyTests** (pull request 544, `claude/steady-v16`):
  the UI suite's kit; Block 9's conftest changes merge beside it.
- **AP SecondFactor v1.0** (planned, "in the next version"):
  once built, the password dialog asks the code too (D27-A);
  that plan's next revision takes it, not this one.
- **AP MobileApp**:
  D24-A leaves a clearer Store login to the next app release,
  which may read `password_needed` (D30-A).

## Analysis

Read on main at `merge: maint/0.17 into main, with SteadyTests v1.1`,
2026-11-27, in the code alone;
main has since gained plans alone (`merge: maint/0.17 into main, with +ErrorCodes v1.0`),
its code the same.
The lines are those of that commit.

### For Block 1: the key shown

- **Today:**
  `Tokens` (`internal/server/ui/src/shared/tokens.tsx:100`) keeps the key just
  made in its own state (`shown`, `:118`,
  set by the read that follows `createKey`,
  `src/shared/account.ts:56`) and draws it as
  `<p class="mono user-key">{shown}</p>` in `.user-key-box` (`:171-174`),
  under `users.keyShown`;
  `.user-key` is `word-break: break-all; user-select: all` (`ui/style.css:2244`).
  No click, key or icon copies it.
- **The part:**
  `Copy` (`src/shared/copy.tsx:77`) is a text that copies itself on a click,
  Enter or Space, with `icon` its copy icon after it (`CopyPair`, `:46`).
  Without `name` it names itself "Copy <its text>" (`copy.what`),
  in its `aria-label` and its `title`:
  the key would be read out and shown as a tooltip.
  With `name` that name alone is said (`CopyProps`, `:59`);
  the suggested password does so, quiet as well (`src/shared/password.tsx:676`).
  The key is shown on purpose, so it takes a name and is not quiet.
- **Its other users**, as models:
  the server's facts (`src/signin/Server.tsx:56`),
  the address of the kept-open card (`src/signin/KeepOpen.tsx:87`),
  a provider's callback (`src/admin/Providers.tsx:216`).
- **The tests that read the box:**
  `test_users.py`, `test_new_key_shown_once` (`:381`, the key read at `:410`);
  `test_admin_updates.py`,
  `:186` and `test_a_key_made_is_gone_at_the_next_read` (`:761`, `:775`);
  `test_settings.py`, `test_my_profile_lists_and_creates_own_keys` (`:112`,
  `:123`).
  `.user-key` stays on the copy's span, so their reads hold.
  `test_copy.py:29` shows how a copy is checked:
  the clipboard granted, a click, the icon and Enter.

### For Block 2: how a token is let in, and the two gaps

- **The row:**
  `tokens` (`internal/store/migrations/store.sql:312-326`;
  `docs/store.md:406-420`): the hash, SHA-256 of the secret
  (`internal/store/tokens.go:57`), unique;
  `expires_at`, `NULL` for every key today; `deleted_at`, the revoke, a
  tombstone that keeps its row and its hash (`tokens.go:9-11`);
  `parent_id`, the key a session was made from (migration 0025).
- **The admission** (`internal/server/auth.go:817`, `resolve`):
  `TokenByHash` (`tokens.go:155`) finds a token not revoked,
  its user not removed, and a session made from a key only while the key is
  not revoked (`liveKey`, `:77`); then `tok.Expired` (`auth.go:833`),
  the token's own end; then `principalFor` (`:869`).
  A refused hash goes to `unknownToken` (`:851`) and `TokenEnded` (`tokens.go:176`),
  so that a token issued and ended is not counted toward the lockout (`errEndedToken`,
  `auth.go:795`; MobileApp.D64-A).
- **The first gap, everywhere a token is let in or counted as live:**
  - `TokenByHash`:
    a session whose key is past its end is let in;
  - `TokenEnded`:
    so it is not "ended" either (`:179`, `liveKey` again);
  - `stillAdmitted` (`auth.go:915`, `:930-939`), the event stream's check at
    each keep-alive: the key's revoke alone;
  - `Tokens` (`tokens.go:189`): such a session is listed;
  - `PushSubscriptions` (`internal/store/push.go:102`, `:126`):
    the token's own revoke and end and its user's, nothing of a key,
    so such a session's devices are still sent to;
  - `AddKeySession` (`tokens.go:256`, `:270`):
    makes a session from a key past its end;
    reached only by `loginKey` (`internal/server/login_api.go:393`),
    whose bearer is that key, so after `resolve` has refused it,
    but held to the same rule.
  Nothing sets an end on a key today:
  `postToken` passes none (`internal/server/users_api.go:1022`),
  nor `massimo user token` (`cmd/massimo/user.go:593`),
  nor the integration's collection (`internal/store/integrations.go:425`),
  and the bootstrap clears one (`internal/store/bootstrap.go:186`).
  So the gap is closed before Blocks 3 and 4 make keys end.
- **The second gap:**
  `POST /api/v1/users/{name}/tokens` (`users_api.go:1000`) takes any bearer
  with the rights:
  `targetUser` (`:702`) lets in the user's own name (`selfOf`, `:273`),
  so every key of a user makes keys for that user,
  and a key whose user manages others (`mayManage`, `:311`) makes theirs.
  Nothing records who made a key.
  The bearer is an API key where `p.token.Kind == store.TokenAPI`;
  a session made from a key is of kind `session`, with its `ParentID`.
  The app's key is made by the page's session (`login.keep()`,
  `docs/app.md:242`; Store login the same,
  MobileApp's NOTE of the decisions after the phone check), so it is no heir.
  An integration's key makes none:
  the role's ceiling has no `users` (`auth.go:84`),
  and `noWayIn` (`users_api.go:129`) refuses its users a key.
- **The revokes:**
  `RevokeToken` (`tokens.go:210`) revokes a token and a key's live sessions
  (`revokeSessionsOf`, `:242`) with what they subscribed to push.
  Its callers: `deleteToken` (`users_api.go:1037`),
  `deleteMyToken` (`login_api.go:474`), `logout` (`:418`, a session),
  the bootstrap's revoke of a key that is no longer the file's (`bootstrap.go:107`),
  `RevokeIntegration` (`integrations.go:514`),
  `CollectIntegrationKey` (`:420`) and `massimo user revoke` (`user.go:691`).
  `DeleteUser` (`internal/store/users.go:679`) revokes by its own statement (`:706`);
  `RevokeSessions` (`tokens.go:299`) ends sessions alone.
- **The answers** keep no secret:
  a command row keeps the answer without `token` (`secretFields`,
  `internal/server/audit.go:163`; `withoutSecrets`,
  `internal/server/commands.go:383`); the audit's kinds are mapped by route
  (`audit.go:58`, `:102`, `:104`) and given their lines (`changeLines`,
  `:149`; `TestEveryActionHasALine`).
- **The migration's number:**
  main's last is `0026_backup_pending.sql`; since the freeze of 0.17,
  with `maint/0.17` live, main starts its block at 0100 (`docs/store.md`,
  "Two lines of releases"; `nextBlock`, `internal/store/migrate.go:173`),
  so Block 2's was to be `0100` and Block 3's `0101`;
  AP MobileApp's `0100_token_revoke` landed first,
  and they are built as `0101_token_maker` and `0102_token_idle`.
  The model is `0025_token_parent.sql` and its down part: additive,
  `min_reader` 24, no foreign key, so that the down part can drop the column.
  Held by `TestMigrationFilesNamed` (`migrate_test.go:155`),
  `TestStoreSQL` (`:114`, `-update` writes `store.sql` again),
  `TestMigratesReleasedStores` (`releases_test.go:37`) and
  `TestDowngradeFromTheStoresDownParts` (`downgrade_test.go:160`).

### For Block 3: use, the setting and the exclusion

- **A token's use** (`auth.go:946`, `touch`):
  written at most once an hour (`touchEvery`, `:57`),
  for the token presented alone,
  with a session's end moved 30 days on (`SessionLifetime`, `:52`).
  The app's key is used at each login by fingerprint (`POST /api/v1/login/key`,
  whose bearer is the key), then its session for as long as the phone uses it:
  without the key touched by its session,
  a phone in daily use would see its key end under a limit shorter than that.
- **The server's settings:**
  whole numbers in `intSettings` (`internal/server/settings_api.go:57`),
  applied at once, `log.keep_days` 0 to 3650 the model;
  read by `SettingInt` (`internal/store/settings.go:242`),
  written by `PUT /api/v1/settings` (`settings_api.go:265`) with `settings`,
  every key alike.
  The sign-in's switches,
  `auth.password_login` (`settings.go:271`) and `auth.password_reveal`,
  are drawn in System settings → Users (`PasswordLogin`,
  `src/admin/Users.tsx:318`, `needs-settings`),
  read by `loadPasswordLogin` (`src/admin/sendUsers.ts:193`) and saved at once
  (`setPasswordLogin`, `:248`);
  a number field is `NumberField` (`src/shared/field.tsx:267`),
  as for the reboot's delay (`src/maintenance/Maintenance.tsx:217`).
- **Who manages a user** (`users_api.go:190`, `access`): `mayManage` (`:311`),
  with `users`, or `guests` for a guest it reaches, within the rank rule;
  with `integrations`, an integration's user (`integrationsOf`, `:294`).
  The tokens' routes are registered with `users` (`server.go:1535-1537`),
  `allowed` (`auth.go:965`) letting in the holders of `guests`, `passwords`
  and `integrations` and the own name, and `targetUser` narrowing.
  The page draws a user's tokens where it manages the user or is that user
  (`Users.tsx:231`),
  and lists an integration's user's without Create key (`listOnly`, `:232`;
  `src/profile/Profile.tsx:213-214`).
- **The settings file's key** is found by the hash of the token the server
  holds from the file (`settingsKey`, `login_api.go:451`).
  The change that made it so weighed a mark on the bootstrap's row,
  "which would need a migration and a rule to move it when the file changes"
  (`fix(api): The settings file's key is not revoked under a user's tokens either`),
  and kept the hash.
  `Bootstrap` (`bootstrap.go:43`) runs at serve's start (`server.go:875`) and
  at each reading of the file (`SetToken`, `auth.go:321`);
  the command line never calls it.
- **An integration's key:**
  collected once by its approval's code (`CollectIntegrationKey`,
  `integrations.go:385`), a used one never again (`:417-419`);
  held by the integration's own user, `<uuid>:` (`:112`),
  listed with Revoke in that user's panel;
  `liveIntegrationKey` (`internal/store/opensetup.go:122`) counts a key live
  by `!t.Expired`, which the idle limit joins.
- **What the page has of a token:**
  `Token` (`src/api.d.ts:684`, generated from the OpenAPI file's schema,
  `docs/api-v1-openapi.yaml:4852`, by `tools/apitypes`);
  `TokenRow` (`tokens.tsx:53`) draws the kind, the id, a badge,
  the label, the key a session came from, the last use and Revoke.
- **The tokens' routes** in the OpenAPI file:
  `/api/v1/users/{name}/tokens` (`:864`) and `…/{id}` (`:918`);
  `TestOpenAPICoversRoutes` (`openapi_test.go:61`) and
  `TestCapabilityTableCoversRoutes` (`:248`), whose `users` row of
  `docs/api-v1.md` (`:266`) names each route.

### For Block 4: the end date

- `expires_at` is a column (`store.sql:320`, "NULL: never (API keys)"),
  checked for the token itself (`Token.Expired`, `tokens.go:54`;
  `TokenEnded`, `:179`; `PushSubscriptions`, `push.go:126`),
  shown by the API (`viewToken`, `login_api.go:145`) and in
  `massimo user tokens` (`user.go:639`), and not drawn by `TokenRow`.
- A user's own end is set in the user's panel with `DateTime` (`field.tsx:366`;
  `Users.tsx:122`, `:134`): the model for a key's.
- `docs/api-v1.md` (`:888`) says that a key "never expires",
  and the package comment of `tokens.go` (`:6-7`) the same.

### For Block 5: the re-key and the app

- The hash is unique (`store.sql:317`), and a revoked row keeps its hash,
  which is how `TokenEnded` knows an ended token:
  a re-key that replaced the hash alone would make the old secret a guess.
- A command row keeps the answer without `token` (`commands.go:383`),
  held by `TestTokenCreationKeepsNoSecret` (`commands_test.go:253`).
- A question before an act is `Question` (`src/shared/question.tsx:118`),
  as the reboot asks (`Maintenance.tsx:229`).
- **The app** keeps an API key for its login by fingerprint;
  a refused `POST /api/v1/login/key` (`401`, `ServerApi.Refused`,
  `app/android/app/src/main/kotlin/ch/metaworx/massimo/ServerApi.kt:172`)
  makes it forget the kept login (`Bridge.kt:454-459`),
  and a session the server refuses is forgotten too (`Sessions.kt:142-145`).
  An ended or re-keyed key so ends the login quietly, as MobileApp.D75 weighed;
  nothing to build in the app.
  The page knows the phone's key (`appKeyId`, `tokens.tsx:114`).
- **Scripts that make or use keys:**
  none under `packaging/` or `.github/`;
  `tools/store-fixture/make.sh:146` runs released binaries' `user token`;
  the UI suite makes and revokes the operator's keys through the API with the
  suite's key (`test_users.py:376-378`), whose shapes stay;
  the app calls `DELETE …/tokens/{id}` (`ServerApi.kt:109`),
  `POST /api/v1/login/key` and `DELETE /api/v1/me/token`,
  whose answers only gain fields.

### For Block 6: what Turn off reports

- `docs/app.md`, the idle limit's paragraphs under the login by fingerprint,
  says that a key given a new secret elsewhere refuses the next login
  and that the key's session ends with the new secret.
- It says nothing of Turn off before that login:
  the app posts the revoke code of the secret it holds (`POST /api/v1/tokens/revoke`,
  AP MobileApp, Block 21),
  which matches only the revoked row `RekeyToken` keeps for the old secret,
  so the server answers `204` and the app says revoked,
  while the key lives with its new secret.
  With a password session held, the app revokes the key by its id.

### For Block 7: who changes a key's life

- `putToken` (`internal/server/users_api.go`) refuses the bearer that is
  the very key (`key_life_own_key`);
  a session whose `ParentID` is the key passes,
  as `TestPutToken` and `TestKeyEndWho` assert.
- `rekeyToken` refuses the bearer that is the very key (`new_secret_own_key`)
  and keeps the caller's session made from the key (`keep`).
- Only `idle_exempt` asks `mayManage` (`keptFail`);
  a move of `expires_at` is left to `targetUser`,
  and `rekeyToken` asks no `mayManage`.
  `postToken` asks `mayManage` for `idle_exempt`, of any bearer.
- A page signed in by `POST /api/v1/login/key` is a session whose `key_id` names the key;
  a page signed in with a pasted token is an `api` token.
  So `GET /api/v1/me`'s `token` tells the page how it signed in:
  by a password or a provider where it is a session without a `key_id`.
- The page (`src/shared/tokens.tsx`):
  `changeable` leaves out the page's own key alone, `renewable` its own,
  the phone's and the session's key;
  `keeps` (who manages the user) shows Keep while unused at Create key and in Change…,
  which offers the end date to the user and to who manages it (`profile/Profile.tsx`,
  `admin/Users.tsx`).
- The UI suite signs in with the settings file's key, an `api` token:
  under D15-A a test that keeps a key signs in with a password.

### For Block 8: the idle clock

- The rule `alive` counts the idle limit from
  `coalesce(last_used_at, created_at)` (`idleAliveT`, `idleAliveK`,
  `internal/store/tokens.go`), and `lifeRule.apply` the same in Go,
  held to each other by `TestKeyEndRule`.
- `RekeyToken` replaces the hash and keeps the key's last use and making,
  so a key near its idle end stays near it.
- `main`'s last migration is `0105_notifications_capability`;
  the next is 0106, additive as 0101 and 0102 (`min_reader` 24).
  AP Apartments' branch holds `0106_devices` (read 2026-12-04).

### For Blocks 9 to 12: where they stand

Read on `claude/keylife-secret-use`, at
`fix(auth): The idle rule in SQL counts from the making too, as in Go`,
2026-12-05, in the code alone; the lines are that commit's.
No test was run.

### For Blocks 9 and 10: the password's proof today

- **The proof** (`internal/server/opaque_api.go`):
  `POST /api/v1/login/start` with `"purpose": "proof"` (`purposeProof`, `:42`)
  and its finish (`loginFinish`, `:252`) answer `{"proof", "expires_at"}`
  in place of a session (`:288-300`);
  `issueProof` (`:133`) keeps it in memory for `proofTTL`, 5 minutes (`:39`),
  `redeemProof` (`:153`) spends it once, for its user alone.
  A start counts against the address and the name as a sign-in does, and a
  finish that proves the password clears that (`cleared`, `:63`).
- **Its one user today** is `putUser` (`internal/server/users_api.go:808`):
  one's own password change takes the body's `proof` or `current_password`
  (`:869-884`),
  but only where the user `HasPassword` and the caller lacks `users`
  (`a.self && !a.all`): a user with keys alone, or one holding `users`,
  sets its own password without either.
  That is the hole of v1.2's second reading.
- **Version 1** (a password the server hashes, `AuthVersion` 1):
  the OPAQUE start of such a user is answered from a fake record,
  so the page's `signIn` (`ui/login.js:567`) falls back to `POST /api/v1/login`
  with the start's `login` (`:578-585`), which answers a session and an
  `upgrade` proof (`login`, `internal/server/login_api.go:262`, `:329-332`);
  with `purpose` it ends with a KE3 that fails (`NO_KE3`).
  A user made through the API with `password` is of version 1 (`store.AddUser`,
  `internal/store/users.go:262`), and `CheckPassword` (`:616`) checks it;
  `POST /api/v1/login` needs `auth.password_login`,
  on by default (`store.PasswordLogin`, `internal/store/settings.go:275`).
  So D31-A gives a script, the UI suite among them,
  a proof by a plain JSON request.
- **The page** proves one's own password with `currentPassword`
  (`ui/login.js:628`): a proof for version 2, the password for version 1.

### For Blocks 9 and 10: how a request is let in

- **`authorize`** (`internal/server/auth.go:1056`):
  open mode and a server without a store and token let every local request in
  (`:1059-1066`); the sign-ins are `capNone` (`:1067`);
  else the bearer goes to `resolve` (`:845`),
  which finds a live token by its hash (`store.TokenByHash`),
  makes the principal (`principalFor`, `:896`), and writes its use (`touch`,
  `:1005`); a stream may come with a ticket instead (`:1105-1129`),
  whose principal is asked again (`stillAdmitted`, `:949`).
- **The principal** (`:194`) holds the user, the token as let in,
  the capabilities;
  `p.token.Kind` is `api` for a key used directly and `session` otherwise,
  `p.token.ParentID` the key a session was made from (`POST /api/v1/login/key`,
  `loginKey`, `login_api.go:426`).
  `throughIntegration` (`:248`) marks a call through an integration and a key an
  integration's user holds from before.
- **Sessions are made** in one place, `openSessionFrom` (`login_api.go:354`):
  by the password sign-in,
  the OPAQUE finish and the provider's finish (`oidcFinish`,
  `internal/server/oidc.go:1012`) with no key, and by `loginKey` with its key.
  That is where D29-A marks a session,
  and where it leaves a key's session unmarked.
  `logout` (`:451`) and `deleteMyToken` (`:499`) end a session.
- **What the page holds**:
  `GET /api/v1/me`'s `token` (`meOf`,
  `login_api.go:619`) is a session with or without `key_id`,
  or an `api` key for a pasted one: the page knows how it signed in.
- **Where the page meets a refusal**:
  every request of the page goes through `api` (`ui/app.js:543`), or `apiRaw`
  (`:562`) for a file;
  a `401` drops the token and opens the sign-in (`dropToken`, `:457`),
  so the ask is a `403` (D30-A), which `api` can answer by itself:
  the dialog, then the same request once more with the proof,
  for every part of the page at once.
- **The app**:
  `ServerApi.request` (`app/android/.../ServerApi.kt:211`) throws `Refused` for
  a `401` alone; the Store login (`Bridge.kt`, `keep`,
  `:570-586`) says `err_no_session` ("Not signed in:
  sign in with your password first.") for `Refused`,
  and `err_server` ("The server did not answer as expected:
  %1$s") for any other answer.
  The Store login of the connect page (`ui/connect.js`, `storeLogin`) is part of
  the app's assets, so changing it would be an app release (D24-A).
- **Commands**:
  a write with `Idempotency-Key` keeps its first answer,
  a `403` too (`beginCommand`, `internal/server/commands.go:317`),
  and the request's fingerprint holds no header: D46-A.

### For Blocks 9 and 10: every route that gives access

Each write route of the capabilities that touch people,
sign-ins and the server's backups, with what asks (D22-A, D33-A);
"key free" is a key used directly passing unasked (D21-A); GET routes never ask.
Block 9 builds the rows marked 9, Block 10 the others;
Block 12 lets a switched key pass the rows marked S.

| Route | Handler | Asks | Never |
|---|---|---|---|
| `POST /api/v1/users` | `postUser` (`users_api.go:635`) | with `password` or `record` (10, S); without: a session, key free (10) | – |
| `PUT /api/v1/users/{name}` | `putUser` (`:808`) | `password` or `record`, one's own (9) or another's (10, S); a role beyond the old one's set (10, S); `disabled: false` of a disabled user, an end later or removed (10) | the display name; `disabled: true`; an earlier end; a narrower role |
| `DELETE /api/v1/users/{name}` | `deleteUser` | – | always |
| `POST …/users/{name}/register` | `registerOpaque` (`opaque_api.go:313`) | – | stores nothing |
| `POST …/users/{name}/tokens` | `postToken` (`:1071`) | a session (9); `idle_exempt: true` any bearer (9); `manages_users: true` (12) | a key used directly otherwise |
| `PUT …/tokens/{id}` | `putToken` (`:1197`) | always (9, D18-C) | – |
| `POST …/tokens/{id}/rekey` | `rekeyToken` (`:1321`) | always (9) | – |
| `DELETE …/tokens/{id}`, `DELETE /api/v1/me/token`, `POST /api/v1/logout`, `POST /api/v1/tokens/revoke` | | – | always |
| `POST …/identities`, `PUT …/identities/{id}` | `postIdentity`, `putIdentity` (`providers_api.go:364`, `:404`) | always, D36-A's window excepted (10) | – |
| `DELETE …/identities/{id}`, `DELETE …/link/pending/{code}` | | – | always |
| `POST …/identities/link/{key}` | `oidcStartLink` (`oidc.go:968`) | – | stores nothing; the confirm asks |
| `POST …/identities/link/pending/{code}` | `confirmPendingLink` (`:934`) | always, D36-A's window excepted (9) | – |
| `POST /api/v1/providers` | `postProvider` (`providers_api.go:182`) | always, D36-A's window excepted (10) | – |
| `PUT /api/v1/providers/{key}` | `putProvider` (`:215`) | unless its one field is `enabled: false`, D36-A's window excepted (10) | disabling |
| `DELETE /api/v1/providers/{key}` | | – | always |
| `POST /api/v1/roles` | `postRole` (`roles_api.go:116`) | always (10) | – |
| `PUT /api/v1/roles/{key}` | `putRole` (`:144`) | a capability added (10) | a name; capabilities removed |
| `DELETE /api/v1/roles/{key}` | | – | always |
| `PUT /api/v1/roles/{key}/disabled` | `putRoleDisabled` (`:192`) | `false` (10) | `true` |
| `PUT /api/v1/capabilities/{key}` | `putCapability` (`:257`) | enabling (10) | disabling |
| `POST …/integrations/{uuid}/approve` | `approveIntegration` (`integrations_api.go:238`) | always (10) | – |
| `POST …/integrations/{uuid}/accept-instance` | `acceptInstance` (`:284`) | always (10) | – |
| `PUT /api/v1/integrations/{uuid}` | `putIntegration` (`:300`) | a capability added to `max_caps`; `state: active` from disabled (10) | the name; a narrower maximum; disabling |
| `PUT …/integrations/{uuid}/users/{id}` | `putIntegrationUser` (`:448`) | a user linked (10) | `null` |
| `POST …/integrations/{uuid}/refuse`, `DELETE /api/v1/integrations/{uuid}` | | – | always |
| `PUT /api/v1/settings` | `putSettings` (`settings_api.go:285`) | `auth.key_idle_days` changed (9); `auth.password_login` turned on (10) | every other key |
| `POST /api/v1/server-backups/upload` | `uploadServerBackup` (`serverbackups.go:729`) | always (10) | – |
| `POST …/server-backups/{id}/copies/{target}/pull` | `pullServerBackup` (`:929`) | always (10) | – |
| `POST …/server-backups/{id}/restore` | `restoreServerBackup` (`serverrestore.go:208`) | always (10) | the plan, the key's check |
| `POST /api/v1/server-backup-keys` | `addServerBackupKey` (`serverbackups.go:1366`) | always (10) | the confirm, a label, a removal |
| `POST /api/v1/setup/backup…` | `newbox.go:155-159` | – | open mode alone (`newBoxOpen`) |

- **Why the backup keys ask**:
  a key added, or one the server makes and shows once, reads every later backup,
  which holds the whole store, every password record among it,
  for a guess offline.
  The confirm only proves the copy of a key the asked `POST` gave.
- **Why an upload and a pull ask**:
  each brings a backup whose restore would bring its users;
  the restore asks too (D22-A's "uploading something that later gives access").
- **An integration's link** (`putIntegrationUser`):
  a call for a linked integration user acts with the Massimo user's role
  (`onbehalf.go`), within the integration's maximum: rights given.

### For Blocks 9 to 12: ways round the rule

Searched in the routes above, the sign-ins, the stream, the settings,
the server's backups, the update and the open mode.
Each way, and what closes or accepts it:

1. **One's own password without the current one**
   (a user with keys alone, or one holding `users`: `putUser`, `:869`):
   closed by Block 9, D36-A's window the one exception.
2. **A user added with a password**, or another's password set,
   then signed in as: closed by Block 10;
   D26-A's switch opens it again on purpose (Block 12).
3. **The own provider link** (`oidcStartLink`, `confirmPendingLink`,
   no password today): closed by Block 9 at the confirm,
   D36-A's window excepted.
4. **An admin's identity**:
   an e-mail assigned and bound at its first provider sign-in,
   or a subject bound at once (`postIdentity`; `BindIdentity` in `oidcUser`,
   `oidc.go:705`): closed by Block 10, D36-A's window excepted.
5. **A provider** added or changed: an issuer the caller runs,
   or `auto_create` with an `auto_role` for a domain (`oidcUser`, `:732-750`):
   closed by Block 10, D36-A's window excepted.
6. **Rights widened without touching a user**:
   a role's capabilities, a capability or a role enabled again:
   closed by Block 10.
7. **A user enabled, a guest's end moved later**:
   closed by Block 10.
8. **An integration**:
   approved, a new instance accepted, its maximum raised, made active,
   or its user linked to a Massimo user: closed by Block 10.
9. **The settings**:
   the idle limit raised keeps a leaked key alive (Block 9);
   `auth.password_login` turned on opens the plain password sign-in (Block 10);
   an integration holding `settings` reaches both, and is refused (D34-A).
10. **A server backup**:
    restored, it replaces users, passwords and keys; uploaded or pulled,
    it waits to be restored;
    a backup key reads every later backup with its password records:
    closed by Block 10.
11. **A key's own life, and keeping a key from the limit,
    by a key or its session** (refused since Block 7):
    asked from Block 9 (D39-A).
12. **A key used directly makes keys and users without a way in**
    (D22-A's free cells): accepted.
    Bounded by its user's rights and the rank rule (`mayManage`, `mayAssign`);
    such a key is an heir and goes with the key's revoke (D5-A);
    a user so made stays, with no way in but a key, which goes too.
13. **A key's session makes keys that are no heirs**
    (D5-A): closed by Block 9, a session being asked at Create key (D21-A),
    which a key's holder without the password cannot answer.
14. **A session's token copied** (from the browser's storage):
    it shares the mark for 5 minutes after its user entered the password on it.
    Accepted: a bearer token is the session;
    the phone forgets on leaving the screen (D38-A), and Revoke ends it.
15. **A proof is bound to its user, not to the request**:
    whoever holds it within 5 minutes spends it once.
    Accepted: only the password gets one, as a sign-in would.
16. **A stream ticket** taken at an allowed address and redeemed elsewhere:
    closed by Block 11 (D44-A).
17. **A transparent proxy or a port forward on an allowed host**,
    which adds no forwarding header: its address is the key's.
    Accepted and documented with D25-A's limits.
18. **The server turned open by taking access away** (open mode asks nothing):
    not possible;
    the store keeps an enabled owner without an end date (`ErrLastOwner`,
    `internal/store/users.go:28`), and removals stop there.
19. **An older release installed**, whose code asks nothing:
    not through the API;
    `POST /api/v1/update` installs only a newer release (`olderTag`,
    `internal/server/update_api.go:285`),
    and `update.channel` is one of the build's flavours
    (`store.UpdateChannelKey`).
    Not read: how a release is verified.
20. **A switched key sets another user's password**,
    another owner's for an owner's key, and so has a sign-in from anywhere:
    accepted by D26-A, said plainly in the documents.
21. **The settings file's key** as a way back for a lost password:
    it ends (D42-A); the command line on the box takes its place.
22. **A retry with the same `Idempotency-Key`** replays the `403`: D46-A.
23. **A new box from a backup** (`/api/v1/setup/backup…`):
    open mode alone (`newBoxOpen`), not affected.

### For Blocks 9 to 12: where the owner's decisions meet the code

- **D24-A**:
  the app says "The server did not answer as expected:" and the refusal's text
  for a `403`, not "Not signed in: …", which it says for a `401` alone;
  a `401` would sign the page out (D30-A).
  No app change can make it say otherwise in v1.3.
- **D22-A, an integration's calls**:
  true of users, passwords, keys and links, not of the settings (D34-A).
- **D18-C and D22-A's last row**:
  Change… asks even where it only shortens a key's life or holds it to the idle
  limit again, which take; D18-C is the narrower rule, and is followed.
- **D17-A and D4-A**:
  the key itself changes its own life with the password (D39-A).
- **The documented recovery** by the settings file (`docs/api-v1.md:247`,
  `docs/store.md:1703`) ends with D22-A and D23-A (D42-A).
- **D17-A's phone**:
  the server's page in the app's WebView sends "forget"; the connect page,
  the app's own, sends nothing; unverified on a phone.

### For Block 11: addresses

- `clientIP` (`auth.go:415`): the peer,
  or behind a trusted proxy the client the proxy names;
  `openAllowed` (`:510`) refuses a request that `forwarded` (`:519`) names a
  client through a peer that is no trusted proxy: the model for D25-A.
- `resolve` gets the address (`:845`) and writes the use with it (`touch`,
  `last_used_from`): the list is checked there, before `touch`.
  A ticket's principal is let in at `:1108-1119` without `resolve`:
  checked there too.
- `ParseTrustedProxies` (`:471`) reads addresses and CIDRs: the parser to share.
- A key is made by `store.AddKey` with `KeyOptions`
  (`internal/store/tokens.go:382`),
  its maker held to its secret (`KeyOptions.Maker`);
  a session by `addKeySession` (`:909`);
  `TokenByHash` (`:492`) joins a session's key for its life already (`:206`),
  where the key's list can be read the same way.
- An integration's request keeps its address (`Remote`,
  `postIntegrationRequest`, `integrations_api.go:177`), shown at approval;
  `ApproveIntegration` and `CollectIntegrationKey`
  (`internal/store/integrations.go:447`,
  the key made at `:492`) are where the approval's choice is kept and given to
  the key.

### For Block 12: the switch

- The rights a switched key keeps are `access`'s (`users_api.go:250-417`):
  `mayAdd`, `maySetPassword`, `mayAssign` and the rank rule;
  the switch only lets the asks of the table's rows marked S pass.
- `selfOf` (`:334`) tells one's own user,
  whose sign-in the switch never reaches.

### For Blocks 9 to 12: the tests

- **Go**:
  `storeOptions` and `storeOptionsAt`
  (`internal/server/capabilities_test.go:38`,
  `:46`) build 51 test files' servers;
  `userToken` (`:61`) makes a user without a password and an API key,
  `signedIn` (`:78`) a password's session made in the store,
  `keySession` (`:94`) a key's; `callAPI` (`:115`) sends a request.
  Calls to the asking routes are in about 25 test files (`POST /api/v1/users` in
  11, `PUT /api/v1/users/{name}` in 12, `…/tokens` in 13, roles in 6,
  identities in 5,
  approvals in 4). 25 constructions build `Options{Store: …}` without
  `storeOptions` (`auth_test.go`, `login_key_test.go`, `capabilities_test.go`,
  `notifications_capability_test.go`, `errcodes_cubes_test.go`,
  `proxied_test.go`, `store_test.go`, `push_integration_test.go`,
  `newbox_test.go` and the update tests):
  D40-A turns the asks off in `storeOptions` alone,
  so each block greps these for its rows' paths.
  Unexported options for the tests are the package's way (`pushClient`,
  `checkClock`, `hostNets`, `server.go:308-345`).
- **UI suite**:
  `run.sh` starts each set's server on an empty directory with the suite's key
  as `MASSIMO_API_TOKEN`, so `owner` has no password and the store none;
  the page gets the key in `localStorage` (`page`,
  `tools/ui-test/conftest.py:717`), a pasted key,
  which D17-A asks at every change; `api_call` (`:367`) sends the key.
  Eight test files call `POST` or `PUT …/api/v1/users` through `api_call`,
  and many drive the page's forms of the table above (`test_users.py`,
  `test_settings.py`, `test_integrations.py`, `test_oidc.py`, `test_opaque.py`,
  `test_password_*.py`, `test_server_restore.py`, `test_server_backups.py`,
  `test_server_backup_keys.py`, `test_admin_updates.py`,
  `test_personal_updates.py`).
- **The app's emulator suite** (`tools/app-emulator/run.sh`) makes its user with
  `massimo user add … -password-stdin` and signs in with the password,
  so its Store login comes within 5 minutes of a password sign-in; not run here.

### For Blocks 9 to 12: the settings file's key

Under D22-A it is a key like any other (D42-A):
used directly, it sends `owner`'s proof;
D23-A is its bootstrap, `owner` without a password;
it takes no address list and no switch, `putToken` answering it `409` already
(`settingsKey`, `login_api.go:479`);
and it no longer recovers a lost password once the server has had one.
The UI suite and every script that sends it to a route that asks needs `owner`'s
password from then on.

## Implementation Plan

Each block is a pull request of its own, stacked in the blocks' order,
each branch on the one before; its documents come with it,
and a `CHANGELOG.d/` fragment, its paths being shipped;
its run goes into a NOTE (AGENTS.md §5.4).
Every test is seen failing on its base first.

Blocks 1 to 5 are merged, as built in the run's NOTE.
Blocks 6 to 8 are v1.1's and v1.2's, each a pull request on the one before;
where they change what Blocks 2 to 5 built, they hold.
They run no local `go test` or `make ui-test` (the owner's rule of 2026-11-28):
CI runs both.
The run of v1.2 (`PLAN++`) built them as local branches;
they are pushed and opened as stacked pull requests on the owner's word,
and CI's tests run then.

Blocks 9 to 12 are v1.3's, each a pull request stacked on the one before,
Block 9 on `claude/keylife-secret-use`;
each passes CI by itself: Go tests, the UI suite and the guidelines' check.
So a block's server refusal comes with the page that answers it,
and with the tests that answer it or keep it off (D40-A, D41-A).
No block runs `go test` or `make ui-test` locally (the owner's rule);
the builder's checks are each block's Verification, and CI's run the tests.
Every new or changed text goes into the six `ui/i18n/*.json`, FR, IT,
NL and PL machine-translated and marked as Block 1's are;
every error code has its six texts and its row in `docs/api-v1.md` ("Error
codes"), which `TestErrorCodes` holds.

### Block 1: Copy

- **Built:**
  merged (metaworx/massimo#477).
- **Goal:**
  the key just made, shown once, copies as every copyable text does (D1-A);
  Block 5's new secret is shown in the same box.
- **Changes:**
  1. `src/shared/tokens.tsx`:
     the box draws the key as
     `<Copy text={shown} name={t("users.keyCopy")} icon cls="mono user-key" />`
     inside its paragraph:
     a click, Enter or Space on the key, or its icon, copies it;
     it is named "Copy the key",
     so that neither its name nor its tooltip repeats the key;
     the file's header says so.
  2. `ui/style.css`:
     `.user-key` keeps `word-break: break-all` and `user-select: all`;
     the icon follows the key's last line at 390 px.
  3. `ui/i18n/*.json`, FR, IT, NL and PL machine-translated and marked:
     `users.keyCopy`, "Copy the key" / "Den Schlüssel kopieren".
- **Documents:**
  `docs/ui.md`: My profile's Sessions and keys, a user's panel,
  and the `Tokens` row of "How the page is built".
- **Tests:**
  - `test_users.py`, `test_new_key_shown_once`:
    the key is a button to the keyboard, named "Copy the key" without the key,
    with its icon; a click, Enter and the icon each copy it,
    the clipboard granted as in `test_copy.py`.
  - `test_settings.py`, `test_my_profile_lists_and_creates_own_keys`:
    the same in My profile.
  - `test_admin_updates.py`:
    its reads of `.user-key` unchanged.
- **CHANGELOG:**
  `CHANGELOG.d/Fixed/claude-keylife-copy.md`:
  "- The API key shown once after Create key copies with a click,
  Enter or its copy icon, as every copyable text of the page does."
- **Branch:**
  `claude/keylife-copy`, from `main`.
- **Commit:**
  `fix(ui): The key just made copies with the page's copy part and its icon`
- **Verification,** each by its exit code:
  `make ui-check`;
  `make ui`, then `MASSIMO_ENV_FILE=/dev/null go test ./internal/server`;
  `PYTEST_ADDOPTS='test_users.py test_settings.py test_admin_updates.py test_copy.py' make ui-test`
  in the four cases;
  `GUIDELINES/shared/tools/changelog.sh check --staged --strict`;
  `GUIDELINES/shared/tools/check`.

### Block 2: Gap

- **Built:**
  merged (metaworx/massimo#481).
- **Goal:**
  a session made from a key ends when the key ends,
  wherever a token is let in;
  revoking a key revokes the keys it made, recursively,
  on a revoke alone (D5-A, D8-A).
- **Changes:**
  1. `internal/store/migrations/0101_token_maker.sql`, main's next number:
     `tokens.made_by INTEGER`, the API key that made it,
     `NULL` for every other token;
     `CREATE INDEX tokens_made_by ON tokens (made_by) WHERE made_by IS NOT NULL`;
     no foreign key; `min_reader` 24, additive.
     `0101_token_maker.down.sql` drops both and loses which key made a key,
     and only that; `store.sql` written again.
  2. `internal/store/tokens.go`:
     - `Token.MadeBy`;
       `AddKey(ctx, userID, KeyOptions{Label, MadeBy})` makes an API key,
       `AddToken` staying for sessions and for keys of no maker;
     - the rule `alive` in place of `liveKey`:
       a token not revoked and not past its own end,
       and a session made from a key only while the key is neither;
       `TokenByHash`, `TokenEnded` and `Tokens` hold to it,
       `TokenAlive(ctx, id)` gives a token by id under it,
       and `AddKeySession` refuses a key past its end (`ErrNoToken`);
     - `RevokeToken` revokes, in its transaction, the live heirs,
       followed through `made_by` from key to key in any state,
       with their sessions and what those subscribed to push,
       and returns the heirs' ids; its callers take them.
  3. `internal/store/users.go`, `DeleteUser`:
     the heirs of the user's keys, in its transaction.
  4. `internal/store/push.go`, `PushSubscriptions`:
     a session made from a key is sent to only while the key is alive.
  5. `internal/store/bootstrap.go`:
     the revoke of a key that is no longer the file's takes its heirs (D8-A),
     its log line saying how many.
  6. `internal/server/auth.go`:
     `resolve` takes `TokenByHash`'s answer,
     the token's own end being in the rule;
     `stillAdmitted` asks `TokenAlive` in place of its two reads.
  7. `internal/server/users_api.go`:
     `postToken` makes the key with `AddKey`,
     `MadeBy` the bearer's id where the bearer is an API key,
     none for a session of any kind;
     `deleteToken` answers `{"ok", "id", "heirs"}`,
     the heirs revoked with the key, as `deleteMyToken` does (`login_api.go`);
     both log lines and the change line name them.
  8. `login_api.go`, `tokenView`: `made_by`, absent for none.
  9. `cmd/massimo/user.go`, `revoke`: its count says the heirs.
  10. The page:
      `src/shared/tokens.tsx`, a key made by a key says
      "made by the API key {label}" (`users.madeBy`),
      the label from the list, else `#<id>`;
      `src/shared/account.ts`, `revokeToken`'s message names the heirs
      (`users.revokedWithHeirs`, "Token {id} revoked, with the keys it made:
      {ids}."); `src/api.d.ts` by `make api-types`;
      the six `ui/i18n/*.json`, marked as in Block 1.
- **Documents:**
  `docs/api-v1.md`: "Tokens" (`made_by`, `heirs`, D5-A's rule,
  a key's end ending its session), "POST /api/v1/login, …,
  DELETE /api/v1/me/token" (the heirs), "Users" (a removal's);
  the OpenAPI file (`Token.made_by`, the revokes' answers);
  `docs/store.md`: `tokens.made_by` in the schema, `0101` among the migrations,
  section 6's "A session from a key" with the key's end,
  and a paragraph "Keys made by keys";
  `docs/ui.md`: the row and the message;
  `README.md`: `massimo user revoke`'s count.
- **Tests:**
  - `internal/store`:
    `TestKeySessions`, a session of a key past its end:
    refused by `TokenByHash`, ended for `TokenEnded`, not listed,
    not sent to by `PushSubscriptions`, not made by `AddKeySession`;
    `TestTokenAlive`;
    `TestKeyHeirs`: `made_by` kept, a revoke through three generations,
    a key past its end in between passing it on,
    an heir of another user, a key past its end leaving its heirs live,
    `DeleteUser` and the bootstrap's revoke taking them;
    the migration's tests of the Analysis.
  - `internal/server`:
    `TestLoginKey`, a session of a key past its end `401`, not counted;
    `TestStreamEndsWhenItsCallerIsNotLetIn`,
    its stream ended at the next keep-alive; `TestKeyHeirs`:
    a key made with a key as the bearer names it,
    one made by a password's session and one by a key's session name none,
    `DELETE …/tokens/{id}` and `DELETE /api/v1/me/token` answer the heirs,
    a user's removal takes them;
    `TestEndedTokensAreNotCounted` with such a session.
  - `cmd/massimo`:
    `user revoke`'s count.
  - `tools/ui-test/test_users.py`:
    a stubbed list with an heir draws its line;
    the revoke's message names the heirs.
- **CHANGELOG:**
  `CHANGELOG.d/Security/claude-keylife-gap.md`:
  "- A session made from an API key ends when the key ends, and revoking a key
  also revokes the keys it made, and theirs."
- **Branch:**
  `claude/keylife-gap`, on `claude/keylife-copy`.
- **Commit:**
  `fix(security:auth): A key's session ends with it, and its revoke takes the keys it made`
- **Verification,** each by its exit code:
  `make ui`, then `MASSIMO_ENV_FILE=/dev/null go test ./...`;
  `MASSIMO_ENV_FILE=/dev/null go test -race -count=1 -timeout 30m ./internal/server ./internal/store`;
  `gofmt -l .` prints nothing;
  `go vet ./... && GOOS=windows go vet ./... && GOOS=darwin go vet ./...`;
  `make cross-check`; `go run ./tools/apitypes -check`; `make ui-check`;
  `PYTEST_ADDOPTS='test_users.py test_settings.py' make ui-test` in the four cases;
  `make app-emulator-test` where KVM is open, CI's job in any case;
  `GUIDELINES/shared/tools/changelog.sh check --staged --strict`;
  `GUIDELINES/shared/tools/check`.

### Block 3: Idle limit

- **Built:**
  merged (metaworx/massimo#482).
- **Goal:**
  an API key unused for the days the owner sets ends (MobileApp.D75's A;
  D2-A, D3-A, D6-A, D7-A), and a session's use counts as its key's.
- **Changes:**
  1. `internal/store/migrations/0102_token_idle.sql`:
     `tokens.idle_exempt INTEGER NOT NULL DEFAULT 0`, additive, `min_reader` 24;
     `0102_token_idle.down.sql` drops it, and the exclusions with it;
     `store.sql` written again.
  2. `internal/store/settings.go`:
     `KeyIdleDaysKey = "auth.key_idle_days"`; `internal/server/settings_api.go`,
     `intSettings`: default 0, the limit off (D2-A), 0 to 3650, applied at once.
  3. `internal/store/tokens.go`:
     - the idle part of `alive`: an API key not excluded,
       and not the settings file's, whose last use,
       or its making where it was never used,
       lies the limit's days before now or more, has ended;
       the cutoff read from the setting at each check, none for 0;
       the file's hash the one `Bootstrap` last applied, kept in memory;
     - `Token.IdleExempt`; `KeyOptions.IdleExempt`;
       `SetTokenLife(ctx, id, TokenLife{IdleExempt})`;
     - `Tokens` gives each key `EndsAt`,
       the earlier of its end date and its idle end, and `Ended`,
       by the same rule in Go,
       which a test holds to the SQL on one table of cases.
  4. `internal/store/bootstrap.go`:
     keeps the file's hash for the rule.
  5. `internal/store/opensetup.go`, `liveIntegrationKey`: `Ended` for `Expired`.
  6. `internal/server/auth.go`, `touch`:
     a session made from a key writes its key's last use and address too.
  7. `internal/server/users_api.go`:
     - `POST …/tokens` takes `idle_exempt`;
     - `PUT /api/v1/users/{name}/tokens/{id}` (`putToken`, `server.go`,
       with `users`) takes `{"idle_exempt": true|false}` and answers the token's view;
       a session `400`; an integration's key `400`; the settings file's `409`;
       the bearer that very key `403`;
       a caller that does not manage the user `403` (D7-A);
       another user's token `404`;
     - audited as `token.update` (`audit.go`, its change line from and to).
  8. `login_api.go`, `tokenView`:
     `idle_exempt` (true for the settings file's key),
     `idle_ends_at` (absent where the limit is off or the key excluded),
     `ended`.
  9. The page:
     - `src/admin/Users.tsx`, under the password sign-in's switches:
       "API keys end unused after", a `NumberField` in days, 0 for never,
       saved when left (`setKeyIdleDays` in `src/admin/sendUsers.ts`,
       read with `loadPasswordLogin`), and its line `users.keyIdleHint`:
       a key unused for longer ends at once,
       an integration's key is always held to it, the settings file's never;
     - `src/shared/tokens.tsx`, a key's line:
       "ends {date} unless used", "kept while unused",
       or the badge Ended with "unused since {date}";
       for a caller who manages the user,
       Create key's switch "Keep while unused",
       and on a key's row "Change…", a small form with that switch,
       Save and Cancel; neither on an integration's key,
       the settings file's, nor the key the page is signed in with;
       `setTokenLife` in `src/shared/account.ts`;
     - the six `ui/i18n/*.json`; `help.profileTokens` gains a sentence.
- **Documents:**
  `docs/api-v1.md`: "Tokens" (the limit, `PUT`, the new fields),
  "GET and PUT /api/v1/settings" (`auth.key_idle_days`),
  the capability table's `users` row (`PUT …/users/{name}/tokens/{id}`);
  the OpenAPI file;
  `docs/store.md`: the settings' keys, `tokens.idle_exempt`, `0102`,
  and section 6's "The life of a key";
  `docs/ui.md`: System settings → Users, My profile, the `Tokens` row;
  `docs/app.md`: the app's key kept alive by its logins and its session.
- **Tests:**
  - `internal/store`, `TestKeyIdle`: with the limit off nothing ends; on,
    a key unused past it is refused by `TokenByHash`, ended for `TokenEnded`,
    listed `Ended`, its session with it;
    an excluded key and the settings file's stay; an integration's ends;
    one never used counts from its making;
    the limit raised brings it back (D6-A); `TestKeyEndRule`,
    the SQL and Go forms on one table; the migration's tests.
  - `internal/server`:
    `auth.key_idle_days` taken from 0 to 3650, refused beyond,
    `null` the default; a session's use writes its key's (`touch`);
    `TestPutToken`, each refusal and the change line; `TestOpenAPICoversRoutes`,
    `TestCapabilityTableCoversRoutes`, `TestEveryActionHasALine`;
    `TestEndedTokensAreNotCounted` with an idle key;
    an integration's idle key no longer counts as live for the open setup.
  - `tools/ui-test/test_users.py`:
    the setting saved, read again and put back at the end, its line;
    under a limit, a key's line (the list stubbed);
    Change… and Create key's switch for a manager,
    none in My profile of a user who manages nobody,
    none on an integration's key or the settings file's;
    the switch sends `idle_exempt`.
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-keylife-idle.md`:
  "- An API key ends when unused for the days the owner sets under
  System settings → Users, off by default;
  a key may be kept from it, an integration's never."
- **Branch:**
  `claude/keylife-idle`, on `claude/keylife-gap`.
- **Commit:**
  `feat(auth): API keys unused for the days the owner sets end`
- **Verification:**
  as Block 2's, with
  `PYTEST_ADDOPTS='test_users.py test_settings.py test_personal_updates.py' make ui-test`.

### Block 4: End date

- **Built:**
  merged (metaworx/massimo#484).
- **Goal:**
  a key takes an optional end date at Create key and on its row,
  an integration's key included (MobileApp.D75's B; D3-A, D4-A, D6-A).
- **Changes:**
  1. `internal/store/tokens.go`:
     `KeyOptions.Expires`; `TokenLife.Expires`, a time or none;
     the package comment no longer says that a key never expires.
  2. `internal/server/users_api.go`:
     - `POST …/tokens` takes `expires_at`, RFC 3339, in the future,
       else `400`;
     - `PUT …/tokens/{id}` takes `expires_at`, a time or `null` for none:
       a session `400`; the settings file's `409` (D3-A);
       the bearer that very key `403` (D4-A);
       else the key's user or who manages it, as `targetUser` lets in;
       an integration's key by a holder of `users` or `integrations`.
  3. The page, `src/shared/tokens.tsx`:
     Create key's field "Ends" (`DateTime`, empty for never);
     a key's line "ends {date}", or the badge Ended with "ended {date}";
     Change… gains the end date and "No end",
     for the key's user and who manages it,
     never on the settings file's key nor the key the page is signed in with;
     the six `ui/i18n/*.json`; `help.profileTokens`.
- **Documents:**
  `docs/api-v1.md`: "Authentication" and "Tokens" (no longer "never expires";
  `expires_at` in `POST` and `PUT`); the OpenAPI file; `docs/store.md`:
  `expires_at`'s comment and section 6; `docs/ui.md`; `docs/app.md`:
  an ended key ends the login by fingerprint.
- **Tests:**
  - `internal/store`:
    a key ends at its date, its session with it, its heirs not (D5-A);
    moved later, it lives again (D6-A).
  - `internal/server`:
    `POST` with `expires_at`, one in the past `400`;
    `PUT` moves it and `null` removes it;
    each refusal;
    an integration's key's date set by a holder of `integrations`;
    `TestLoginKey`, a key past its end `401`, not counted.
  - `tools/ui-test/test_users.py`:
    a key made with an end date shows it; Change… moves it and removes it;
    none on the settings file's key or the page's own.
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-keylife-end.md`:
  "- An API key may take an end date, at Create key or later on its row,
  an integration's key too; the key itself cannot move it."
- **Branch:**
  `claude/keylife-end`, on `claude/keylife-idle`.
- **Commit:**
  `feat(auth): An API key takes an end date, set at Create key and moved on its row`
- **Verification:**
  as Block 3's.

### Block 5: Re-key

- **Built:**
  merged (metaworx/massimo#490).
- **Goal:**
  "New secret" on a key's row gives the key a new secret,
  shown once, its id and label kept (MobileApp.D76-A, D81-A).
- **Changes:**
  1. `internal/store/tokens.go`,
     `RekeyToken(ctx, id, keep int64) (Token, string, error)`:
     a live API key's hash replaced in one transaction;
     the old hash kept in a revoked row of its own (kind `api`,
     its user and label, made and revoked now);
     the key's session revoked unless it is `keep`,
     with what it subscribed to push;
     `ErrNoToken` where the key is not a live API key.
  2. `internal/server/users_api.go`, `rekeyToken`:
     `POST /api/v1/users/{name}/tokens/{id}/rekey` (`server.go`, `users`);
     a session `400`; an ended key `409`; the settings file's `409`;
     an integration's key `403`; the bearer that very key `403`;
     another user's token `404`;
     the caller's own session kept where it was made from that key;
     `200` with `{"token", "id", "kind", "label", "created_at"}` as `POST` answers,
     the command keeping it without `token`; audited as `token.rekey`,
     with a change line and an Info line.
  3. The page, `src/shared/tokens.tsx`:
     "New secret" on a live API key's row;
     not on the settings file's key, an integration's,
     the key the page is signed in with, nor, in the app, this device's key;
     it asks first (`Question`, `users.newSecretAsk`: "A new secret for {label}:
     whatever holds the key now is refused.
     The new secret is shown once."),
     then shows the secret in Block 1's box, under "The new secret of key {id},
     shown once" (`users.newSecretShown`);
     `rekeyToken` in `src/shared/account.ts`;
     the six `ui/i18n/*.json`; `help.profileTokens`.
- **Documents:**
  `docs/api-v1.md`: "Tokens" (the re-key) and the capability table's `users` row;
  the OpenAPI file; `docs/store.md`, section 6:
  the re-key and the old hash's row; `docs/ui.md`; `docs/app.md`:
  a key given a new secret elsewhere is refused at the next login by fingerprint,
  and the app forgets the kept login.
- **Tests:**
  - `internal/store`, `TestRekey`:
    the same id, label, end date, exclusion and maker;
    the old secret ended for `TokenEnded`, the new one alive;
    the key's session revoked, `keep`'s kept; its heirs stay.
  - `internal/server`, `TestRekey`:
    the new secret works, the old one is `401` and not counted;
    the caller's session stays, the key's other ends;
    each refusal;
    `TestTokenCreationKeepsNoSecret` for the re-key;
    the OpenAPI, capability and audit tests.
  - `tools/ui-test/test_users.py`:
    New secret asks, sends one `POST`, shows the secret in the copy box,
    and the row keeps its id;
    none on a session, the settings file's key or an integration's;
    none on this device's key with the fake bridge (`fake_bridge.js`).
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-keylife-rekey.md`:
  "- New secret on an API key's row gives the key a new secret, shown once,
  its id and label kept; what held the old one is refused."
- **Branch:**
  `claude/keylife-rekey`, on `claude/keylife-end`.
- **Commit:**
  `feat(auth): New secret gives an API key a new secret, its id and label kept`
- **Verification:**
  as Block 3's.

### Block 6: Docs, Turn off after a new secret

- **Built:**
  on its branch, as v1.2's run NOTE says.
- **Goal:**
  `docs/app.md` says what the app's Turn off reports after a new secret elsewhere (D13-A).
- **Changes:**
  1. `docs/app.md`, beside "So does a key given a new secret elsewhere":
     Turn off before the next login says revoked,
     since the code of the secret the phone holds ends only the old secret;
     the key lives with its new secret and is revoked where it is listed;
     with a password session held, Turn off revokes the key by its id.
- **Documents:**
  `docs/app.md` alone.
- **Tests:**
  none, a document.
- **CHANGELOG:**
  none, no shipped path.
- **Branch:**
  `claude/keylife-turnoff-docs`, from `main`.
- **Commit:**
  `docs(app): Turn off after a new secret elsewhere says revoked while the key lives`
- **Verification:**
  `GUIDELINES/shared/tools/check`.

### Block 7: Who changes a key's life

- **Built:**
  on its branch, as v1.2's run NOTE says.
  Block 9 turns its refusals of the key's own life and of keeping by a key,
  and its two lines in the page, into the password's ask (D17-A, D39-A);
  D10-A's rule stays.
- **Goal:**
  a key and a session made from it change nothing of that key's life
  and keep no new key from the idle limit (D9-A, D15-A),
  which the page says where it is signed in so;
  only who manages the user moves a key's end later or removes it,
  or gives a new secret to a key kept from the idle limit (D10-A).
- **Changes:**
  1. `internal/server/users_api.go`:
     one test of the caller, "this key or a session made from it",
     for `PUT …/tokens/{id}` and `…/rekey`;
     `idle_exempt: true` refused to an API key's bearer and to a session made from one,
     at `POST` and, under D15-A, at `PUT`; in `putToken`,
     an end moved later or removed asks `mayManage`; in `rekeyToken`,
     a key kept from the idle limit asks `mayManage`; the doc comments say so.
  2. `internal/server/errcodes_keys.go`:
     `key_keep_by_key`, `key_end_later` and `new_secret_kept`;
     the texts of `key_life_own_key` and `new_secret_own_key`
     name the session made from the key.
  3. `internal/store/tokens.go`:
     `RekeyToken` loses `keep` and ends every session of the key.
  4. The page: `src/shared/tokens.tsx`, `profile/Profile.tsx`,
     `admin/Users.tsx` as under "In v1.1" and "In v1.2",
     the warning's two lines among them;
     every new or changed text in the six `ui/i18n/*.json`,
     FR, IT, NL and PL machine-translated.
- **Documents:**
  `docs/api-v1.md` (Tokens, "Error codes"), the OpenAPI file,
  `docs/ui.md`, `docs/store.md`,
  `docs/app.md` (the app's page after a login by fingerprint).
- **Tests:**
  server: `TestPutToken` and `TestKeyEndWho` refuse the session made from the key;
  each refusal of D9-A, D10-A and D15-A with its code,
  in `TestKeyLifeCodes` and `TestRekeyWho`;
  store: `TestRekey`, every session of the key ended;
  UI (`test_users.py`, `test_settings.py`):
  for a key's sign-in, Change… on its key with the line and no form,
  Keep while unused off and not to be turned on, with its line,
  and to be turned off where on;
  no line for a password's sign-in;
  no No end and no New secret on a kept key for who manages nobody;
  the tests that keep a key signed in by password.
  `packaging/`, `tools/` and `.github/` searched for a script that keeps a key.
- **CHANGELOG:**
  the bullets of `CHANGELOG.d/Added/claude-keylife-end.md`
  and `claude-keylife-rekey.md` amended (COMMIT.md §5.2: not yet released).
- **Branch:**
  `claude/keylife-holder`, on Block 6's.
- **Commit:**
  `fix(security:auth): A key's session changes nothing of its life, and its user cannot loosen it`
- **Verification,** each by its exit code:
  `make ui`; `gofmt -l .` prints nothing;
  `go vet` for linux, windows and darwin;
  `make ui-check`; `go run ./tools/apitypes -check`;
  `GUIDELINES/shared/tools/changelog.sh check --staged`;
  `GUIDELINES/shared/tools/check`.

### Block 8: A new secret counts as a use

- **Built:**
  on its branch, as v1.2's run NOTE says.
- **Goal:**
  New secret restarts the key's idle clock (D12-A, D16-A).
- **Changes:**
  1. `internal/store/migrations/<next>_token_secret_at.sql`,
     0106 on 2026-12-04:
     `tokens.secret_at TEXT`, `NULL` until a new secret;
     additive, `min_reader` 24; its down part drops it;
     `store.sql` written again.
  2. `internal/store/tokens.go`:
     `idleAliveT`, `idleAliveK` and `lifeRule.apply` count from the latest
     of the last use, the making and `secret_at`
     (SQLite's `max` of several values is `NULL` where one is,
     so each is `coalesce`d);
     `RekeyToken` writes it with the new hash;
     `TestKeyEndRule` holds the two forms to each other.
  3. The page: nothing; a key's line says when it ends unused already.
- **Documents:**
  `docs/store.md` (the schema, the migration, "The life of a key"),
  `docs/api-v1.md` (New secret restarts the idle clock),
  the OpenAPI text of `…/rekey`, `docs/ui.md`.
- **Tests:**
  store: a key near its idle end, its session too,
  lives a whole limit after a new secret;
  the migration test (`additiveMigration`, from the number before);
  server: `idle_ends_at` after the re-key.
- **CHANGELOG:**
  the bullet of `CHANGELOG.d/Added/claude-keylife-rekey.md` amended.
- **Branch:**
  `claude/keylife-secret-use`, on Block 7's.
- **Commit:**
  `fix(auth): A new secret counts as a use of the key for the idle limit`
- **Verification:**
  as Block 7's.

### Block 9: Ask

- **Goal:**
  a change to an API key, to the idle limit,
  or to one's own password or provider link asks for the password,
  once 5 minutes have passed since it was last entered on the session,
  and at every change for a key used directly (D17-A, D18-C, D19-A, D20-A,
  D21-A, D23-A, D28-A to D42-A);
  the page asks in a dialog and sends the change again;
  the mechanism Block 10 applies to every other row.
- **Changes:**
  1. `internal/server/asks.go`, new:
     - `ProofHeader = "X-Massimo-Password-Proof"`;
       `passwordFresh = 5 * time.Minute`, `proofTTL`'s value.
     - `passwordMarks`, on `Server` as `marks`:
       a session's id to the time a password was last entered on it, in memory,
       at most `maxTracked`, those older than 5 minutes dropped first;
       `mark(id, now)`, `until(id, now) (time.Time, bool)`, `forget(id)`;
       its clock `Options.askClock`, unexported, nil for the real one,
       which `issueProof` and `redeemProof` take too in this file's calls.
     - `askKind`:
       `askGive`, asked of every bearer, and `askMake`,
       of a session alone (D21-A, D22-A's free cells).
     - `func (s *Server) asks(r *http.Request, k askKind) error`, in this order:
       nil for `Options.asksOff` (D40-A), a principal outside users mode,
       and a call through an integration (`throughIntegration`, D22-A);
       nil for a session marked within 5 minutes;
       nil for `askMake` and an API key as the bearer;
       with the header, `redeemProof` for the principal's user,
       a session then marked, nil, and a proof that does not stand
       `403 password_proof_wrong`;
       else `403 password_needed` (D30-A).
     - `func (s *Server) asksWayIn(r *http.Request, k askKind) error`,
       for a request that sets a way in, a password,
       an identity or a sign-in provider:
       nil while `store.WayInEver` is false (D23-A, D36-A), else `asks`;
       a store error fails closed, as asked.
     - `way`, the refusal's param: `first` while `WayInEver` is false,
       `password` for a user with one, `provider` for one with an identity
       (`store.Identities`), `none` else.
     - `Options.asksOff`, unexported,
       its comment saying it is for the tests that predate the asks and that
       nothing outside the package sets it.
  2. `internal/server/login_api.go`:
     - `openSessionFrom` marks the session it makes where it is made from no key
       (password, OPAQUE and provider sign-ins), never a key's (D29-A);
       `logout` and `deleteMyToken` forget the caller's mark.
     - `loginRequest.Purpose`:
       `"proof"` answers `{"proof", "expires_at"}` from `issueProof` in place of
       a session, with or without `login`,
       the failures counted and cleared as a sign-in's;
       any other value `400` (D31-A).
     - `meView`:
       `password_until`, the caller's session's mark's end,
       absent for none and for a key; `first_password`,
       true while `WayInEver` is false.
     - `forgetPasswordMark`, `DELETE /api/v1/me/password-mark` (`server.go`,
       `capAny`): the caller's session's mark forgotten, `204`,
       a key `204` with nothing to forget;
       audited as `password.forget` beside `logout` (`audit.go`, its line).
  3. `internal/server/users_api.go`:
     - `postToken`:
       `asks(askMake)`, and `asks(askGive)` for `idle_exempt: true`,
       after its checks and before `AddKey`;
       the refusal `key_keep_by_key` goes (D39-A).
     - `putToken`:
       `asks(askGive)` after its checks, before `SetTokenLife` (D18-C);
       the refusals `key_life_own_key` and `key_keep_by_key` go; `keptFail`,
       `key_end_later` and `NoLater` stay (D7-A, D10-A).
     - `rekeyToken`:
       `asks(askGive)` before `RekeyToken`; `new_secret_own_key` goes;
       `new_secret_kept` stays.
     - `heldByKey` and `holdsKey` go,
       with their comments' sentences in `docs/api-v1.md`.
     - `putUser`, one's own password or record:
       the body's `proof` or a right `current_password`, where given,
       is the ask's proof (D35-A); else `asksWayIn(askGive)`,
       whatever the caller holds, `users` included;
       another's stays Block 10's.
       After a password set through any of its paths, `store.NoteWayIn`.
  4. `internal/server/oidc.go`, `confirmPendingLink`:
     `asksWayIn(askGive)` before `LinkIdentity`, `NoteWayIn` after;
     `oidcStartLink` stores nothing and does not ask.
  5. `internal/server/settings_api.go`, `putSettings`:
     `auth.key_idle_days` with a value other than the stored one asks
     (`askGive`); through an integration `403 setting_not_integrations` (D34-A).
  6. `internal/store/settings.go`:
     `WayInKey = "auth.way_in"`,
     no API's setting (`putSettings` does not take it);
     `WayInEver(ctx) (bool, error)`: the setting, else a query of `users`,
     removed rows too, with `password_hash <> ''` or an `opaque_record`,
     and of the identities, which writes the setting where it finds one;
     `NoteWayIn(ctx) error` writes it.
     `serve` calls `WayInEver` once at its start,
     so an existing store is latched.
  7. Error codes, `internal/server/errcodes_users.go`:
     `password_needed`, `403`,
     "this needs a fresh sign-in of user %s: sign out and sign in again,
     or send a password's proof in X-Massimo-Password-Proof (way: %s)",
     params `user`, `way`;
     `setting_not_integrations`, `403`,
     "%s is not an integration's to change: it keeps or gives access,
     and an integration cannot be asked for a password", param `setting`.
     `internal/server/errcodes_keys.go`: `key_keep_by_key`, `key_life_own_key`
     and `new_secret_own_key` removed, never released (D39-A).
  8. The page:
     - `ui/app.js`, `api` and `apiRaw`:
       a `403` with `password_needed` calls `MassimoParts.askPassword(params)`;
       a proof sends the same request once more with `X-Massimo-Password-Proof`;
       Cancel throws the refusal, said in the page's language.
     - `src/shared/passwordask.tsx`, new,
       exported as `MassimoParts.askPassword`:
       a dialog (`shared/dialog.tsx`) by `way` (D37-A): `password`,
       the user's name, the password field of `shared/password.tsx`,
       Send and Cancel, a wrong password said in the dialog (`login.wrong`);
       `provider`, the user's providers (`loadIdentities`, `shared/account.ts`),
       whose sign-in comes back as a new session,
       and the line that the change is to be made again then; `first`,
       the own new password (`shared/password.tsx`'s new-password field with its
       suggestion), set with `PUT …/users/{own}`, then its proof; `none`,
       who gives a password: a manager, or `massimo user passwd` on the box.
       One dialog at a time; a second ask waits for the first.
     - `ui/login.js`, `signIn` with `purpose` for a user of version 1:
       `POST /api/v1/login` with `{user, password, login, purpose}` (D31-A).
     - In the app alone (`appBridge()`), with a session held:
       `visibilitychange` to hidden sends `DELETE api/v1/me/password-mark`
       with `keepalive` (D38-A).
     - `src/shared/tokens.tsx`, `profile/Profile.tsx`, `admin/Users.tsx`:
       Block 7's `SignInLine`s and `users.keepNeedsSignIn`,
       `users.keyNeedsSignIn` go; Keep while unused can be turned on,
       and Change… on the page's own key opens its form;
       New secret stays off the page's and the phone's key.
     - `src/api.d.ts` by `make api-types`;
       the six `ui/i18n/*.json`: `passwordAsk.*`,
       `err.password_needed`, `err.setting_not_integrations`,
       the removed codes' and lines' texts gone.
- **Documents:**
  - `docs/api-v1.md`:
    "Authentication", a part "The password asked again" (D22-A's rule and D29-A
    to D38-A, the header, the mark, the `403` and its `way`, `purpose: "proof"`,
    the route that forgets, open mode and the command line unaffected,
    an integration's calls, the `Idempotency-Key` of D46-A),
    and its last paragraph's recovery replaced by `massimo user passwd` (D42-A);
    "POST /api/v1/login, …, GET /api/v1/me" (`purpose`, `password_until`,
    `first_password`, the new route); "Users" (one's own password asks),
    "Identities" (the confirm asks), "Tokens" (D18-C, D21-A, D39-A;
    "What binding a key and its sessions covers" loses the own password and the
    link, the rest staying for Block 10);
    "GET and PUT /api/v1/settings" (`auth.key_idle_days`); "Error codes".
  - The OpenAPI file: the header as a parameter of the asking operations,
    `purpose`, `password_until`, `first_password`, the new route, the codes.
  - `docs/store.md`:
    section 6, the mark (in memory, not stored), `auth.way_in`,
    and the recovery paragraph (D42-A).
  - `docs/ui.md`:
    the dialog, My profile and a user's panel without Block 7's lines.
  - `docs/app.md`:
    Store login after 5 minutes, and what the app then says (D30-A);
    the page forgets the mark when the app leaves the screen.
  - `README.md`:
    the recovery of a lost password by `massimo user passwd`.
- **Tests,** each failing without the change:
  - `internal/server/asks_test.go`,
    with `askingOptions` (asks on) and `askClock`: `TestPasswordMark`:
    a password sign-in's session changes a key unasked,
    and is asked 5 minutes later;
    a provider's session alike (the test's provider of `oidc_test.go`);
    a session made by `POST /api/v1/login/key` is asked at once;
    a proof in the header passes and marks the session; a used proof,
    another user's and a made-up one `403 password_proof_wrong`;
    `DELETE /api/v1/me/password-mark` forgets;
    a new `Server` on the same store forgets;
    `GET /api/v1/me`'s `password_until`.
    `TestKeyAsks`: a key used directly creates a key unasked and is asked at
    `PUT`, `…/rekey` and `idle_exempt: true`, and passes each with a proof;
    a session is asked at Create key;
    the key itself changes its own life with a proof (D39-A);
    D10-A's refusals stand with a proof.
    `TestOwnPasswordAsks`: a holder of `users` and a user with keys alone are
    asked for their own password; the body's `proof` passes unasked;
    `way` is `password`, `provider`, `first` and `none` in turn.
    `TestFirstPassword`: the settings file's key sets `owner`'s first password
    unasked, the second is asked; a user removed with its password,
    and a store latched at the start, keep it closed.
    `TestLinkConfirmAsks`; `TestIdleSettingAsks`, an integration's call
    `403 setting_not_integrations`; open mode is never asked.
  - `login_test.go`:
    `purpose: "proof"` answers a proof and makes no session;
    off `auth.password_login` `403`; a wrong password counted.
  - `internal/store`:
    `TestWayIn`.
  - `key_codes_test.go`, `key_end_test.go`, `key_rekey_test.go`,
    `key_idle_test.go`: their cases of the three removed codes become
    "asked without a proof, done with one", under `askingOptions`.
  - `tools/ui-test/test_password_ask.py`, new, with the pasted key:
    Change… on a key opens the dialog; a wrong password is said in it;
    the right one saves with one `PUT` carrying the header;
    the next change asks again; a page marked `fresh_session` changes unasked;
    in the app (`fake_bridge.js`) a hidden page sends
    `DELETE api/v1/me/password-mark`; a user with keys alone,
    after `owner`'s password, sees `way: none`'s words.
  - `test_users.py`:
    Block 7's tests of the two lines become the dialog's.
- **How the existing tests keep passing:**
  - Go: `storeOptions` and `storeOptionsAt` set `asksOff`;
    the constructions of `Options{Store: …}` listed in the Analysis that call
    this block's rows (`…/tokens…`,
    one's own `PUT /api/v1/users/{name}` with a password,
    `…/link/pending/{code}`, `auth.key_idle_days`) set it too,
    or send `proofFor(t, s, userID)`, which calls `s.logins.issueProof`;
    found by grep for those paths.
  - UI suite, `tools/ui-test/conftest.py`: `OWNER_PASSWORD`,
    a fixed test password the rule takes;
    a session-scoped autouse fixture gives `owner` that password with the
    suite's key, on each set's server and on the second server,
    where `GET api/v1/me` says it has none: free on the fresh store (D23-A,
    D41-A); `api_call` takes `password=`,
    and on `403 password_needed` asks `POST api/v1/login` with
    `"purpose": "proof"`, for the suite's key with `OWNER_PASSWORD`,
    and sends the request once more with the header;
    the mark `fresh_session` (`pytest.ini`):
    the page fixture signs `owner` in with `POST api/v1/login` and puts that
    session in `localStorage` in place of the key,
    `ended_sessions` ending it after the test.
    The tests that change a key, the idle limit, or their own password in the
    page take `fresh_session` (in `test_users.py`, `test_settings.py`,
    `test_opaque.py`, `test_password_*.py`, `test_personal_updates.py`,
    `test_oidc.py`): found by grep for those forms' controls,
    and for `has_password` of `owner`, which is now true.
    `tools/ui-test/README.md` says both.
- **CHANGELOG:**
  `CHANGELOG.d/Security/claude-keylife-ask.md`:
  "- A change to an API key, to the idle limit, or to one's own password or
  provider link asks for the password 5 minutes after it was last entered,
  and at each change made with a pasted key."
  `CHANGELOG.d/Added/claude-keylife-idle.md` and `claude-keylife-end.md`
  amended:
  "with the password" for "by a sign-in with a password or provider alone",
  and the key itself with the password.
- **Branch:**
  `claude/keylife-ask`, on `claude/keylife-secret-use`.
- **Commit:**
  `feat(security:auth): Changes of keys and one's own sign-in ask for the password`
- **Verification,** each by its exit code:
  `make ui`; `gofmt -l .` prints nothing;
  `go vet ./...` for linux, windows and darwin;
  `make ui-check`; `go run ./tools/apitypes -check`;
  `GUIDELINES/shared/tools/changelog.sh check --staged`;
  `GUIDELINES/shared/tools/commit-msg.sh` on the message;
  `GUIDELINES/shared/tools/check`.
  Go and UI tests: CI, on the pull request.

### Block 10: Give

- **Goal:**
  every other change that gives access asks for the password,
  as the Analysis's table says (D22-A, D33-A, D34-A);
  taking it away never asks.
- **Changes:**
  1. `internal/server/asks.go`:
     `askRoutes`, the table as data,
     a route's pattern to the words of what asks,
     for the documents and the tests.
  2. The handlers, each after its checks and before its write (D32-A):
     - `postUser`:
       with `password` or `record`, `asksWayIn(askGive)`; without,
       `asks(askMake)`; `NoteWayIn` after a password.
     - `putUser`, another's password or record: `asksWayIn(askGive)`;
       a role whose capabilities do not lie within the stored role's,
       or `owner`: `asks(askGive)`;
       `disabled: false` for a disabled user; an end later than the stored one,
       or `null` where it has one: `asks(askGive)`.
     - `postIdentity`, `putIdentity`: `asksWayIn(askGive)`, `NoteWayIn` after.
     - `postProvider`; `putProvider` unless its body is `{"enabled": false}` alone:
       `asksWayIn(askGive)`.
     - `postRole`; `putRole` where it adds a capability;
       `putRoleDisabled` with `false`; `putCapability` enabling.
     - `approveIntegration`, `acceptInstance`;
       `putIntegration` with a capability added to `max_caps`,
       or `state: active` from disabled; `putIntegrationUser` with a user.
     - `putSettings`:
       `auth.password_login` turned on asks,
       and through an integration `403 setting_not_integrations`.
     - `uploadServerBackup`, `pullServerBackup`, `restoreServerBackup`,
       `addServerBackupKey`.
     - `oidcUser`'s binding and the user it creates (`BindIdentity`,
       `AddIdentityUser`): `NoteWayIn`, no ask, being a sign-in.
  3. The page: nothing beyond Block 9's dialog, which `api` and `apiRaw` open
     for every row.
- **Documents:**
  `docs/api-v1.md`: "Authentication", the table of what asks,
  which a test holds to `askRoutes`; a line in "Users", "Identities",
  "Providers", "Roles", "Integrations",
  "GET and PUT /api/v1/settings" and "Server backups";
  "Tokens"'s "What binding a key and its sessions covers" rewritten:
  what stays open is D22-A's free cells, and Block 12's switch;
  the OpenAPI file, the header on each asking operation;
  `docs/oidc.md` (a provider's change asks),
  `docs/homeassistant.md` (an approval asks),
  `docs/ui.md` (where the dialog comes).
- **Tests,** each failing without the change:
  - `internal/server/asks_routes_test.go`:
    `TestGivingRoutesAsk`,
    a table of each row's asking case and its taking case:
    a session past 5 minutes `403 password_needed`, a marked session passes,
    a key used directly passes with a proof, and the taking case passes unasked;
    the free cells pass for a key used directly;
    a call through an integration on its own guests passes unasked.
    `TestFirstProvider`: on a store with keys alone a provider is added and an
    identity assigned unasked, and both are asked once that identity is there.
    `TestAskTableCoversRoutes`:
    every write route the server registers with `users`, `passwords`, `guests`,
    `roles`, `roles.disable`, `capabilities`, `auth`, `integrations`,
    `settings`, `backup.server` or `owner`,
    and the users' and identities' routes, has a row in `askRoutes`,
    asking or never, and `docs/api-v1.md`'s table names the same,
    as `TestCapabilityTableCoversRoutes` reads the routes.
  - UI: with the pasted key, one dialog each where the form is drawn:
    a user added with a password (`test_users.py`), an integration approved
    (`test_integrations.py`), a provider added (`test_oidc.py`),
    a server backup restored (`test_server_restore.py`).
- **How the existing tests keep passing:**
  Go as Block 9's, the files that call this block's rows found by grep;
  UI: `api_call` answers already; the page tests of this block's forms take
  `fresh_session` (`test_users.py`, `test_integrations.py`, `test_oidc.py`,
  `test_server_restore.py`, `test_server_backups.py`,
  `test_server_backup_keys.py`, `test_admin_updates.py`, `test_ways.py`,
  and what the grep of the table's forms finds).
- **CHANGELOG:**
  `CHANGELOG.d/Security/claude-keylife-give.md`:
  "- Every change that gives access asks for the password: users, their
  passwords and roles, roles and capabilities, sign-in providers and accounts,
  integrations, a server backup's restore or upload; taking it away never asks."
- **Branch:**
  `claude/keylife-give`, on `claude/keylife-ask`.
- **Commit:**
  `feat(security:auth): Every change that gives access asks for the password`
- **Verification:**
  as Block 9's.

### Block 11: From

- **Goal:**
  an API key may be held to a list of addresses and CIDR ranges,
  which its sessions and the keys it makes keep;
  an integration's key to its request's address where its approval says so
  (D25-A, D44-A).
- **Changes:**
  1. `internal/store/migrations/0108_token_from.sql`
     (D47-A): `tokens.allowed_from TEXT`, `NULL` for anywhere,
     the prefixes as `netip.Prefix.String` writes them, joined by commas;
     `integrations.key_from TEXT`, the same; additive, `min_reader` 24;
     its down part drops both;
     `store.sql` written again (by hand to `TestStoreSQL`'s form, as Block 8's).
  2. `internal/store/tokens.go`:
     `Token.AllowedFrom []netip.Prefix`,
     and for a session made from a key its key's,
     read in `TokenByHash`'s and `liveToken`'s join; `KeyOptions.AllowedFrom`;
     `TokenLife.AllowedFrom *[]netip.Prefix`;
     the settings file's key refused (`ErrSettingsKey`), as its life is.
     `internal/store/integrations.go`:
     `ApproveIntegration` takes the key's list and keeps it in `key_from`;
     `CollectIntegrationKey` gives it to the key.
  3. `internal/server/auth.go`:
     `ParseAllowedFrom`, sharing `ParseTrustedProxies`' reading,
     at most 32 entries, `/0` refused;
     `resolve` takes the request's address and whether it was forwarded through
     a peer that is no trusted proxy (`forwarded`, `trustedProxy`),
     and refuses a token held to a list, its own or its key's,
     where the request was so forwarded or its address (`clientIP`) lies in none,
     before `principalFor` and `touch`:
     `403 key_address_refused`, no guess, nothing written,
     a Warn line with the token and the address;
     `authorize` checks a redeemed ticket's principal the same way.
  4. `internal/server/users_api.go`:
     `postToken` takes `allowed_from`, a list of strings;
     where the bearer is held to a list, its own or its session's key's,
     a key without one takes it, and one with one must lie within it
     (`403 key_from_wider`);
     `putToken` takes `allowed_from`, `[]` for anywhere, asked as every `PUT`;
     `tokenView.AllowedFrom`, `allowed_from`, absent for none.
  5. `internal/server/integrations_api.go`, `approveIntegration`:
     `key_from_request: true` holds the key to the request's address (`Remote`),
     `400` where none is known; the view shows `key_from`.
  6. Error codes, `internal/server/errcodes_keys.go`: `key_address_refused`,
     `403`, "this key is held to its own addresses, and %s is not one of them",
     param `address`; `key_from_bad`, `400`, "allowed_from:
     %s is neither an address nor a CIDR range", param `entry`;
     `key_from_wider`, `403`, "allowed_from:
     a key made by a key held to addresses lies within that key's,
     and %s does not", param `entry`.
  7. The page: `src/shared/tokens.tsx`,
     Create key's field "Only from" (addresses or ranges,
     separated by commas or spaces, empty for anywhere),
     a key's line "only from {list}", Change…'s field;
     `setTokenLife` and `createKey` in `src/shared/account.ts` send it;
     `src/integrations/Integrations.tsx`,
     the approval's switch "Take its key only from {address}", off by default,
     where the request has an address; `src/api.d.ts`; the six `ui/i18n/*.json`.
- **Documents:**
  `docs/api-v1.md`: "Tokens" (`allowed_from`, what inherits it, the refusals,
  and D25-A's limits: a compromised host at an allowed address;
  a reverse proxy in `-trusted-proxies`, none by default;
  a proxy or port forward that adds no header is its own address;
  DHCP; an IPv6 host's /64; not for the app's key),
  "Authentication" (the `403`), "Integrations" (the approval's choice),
  "Error codes"; the OpenAPI file;
  `docs/store.md` (the columns and `0108`);
  `docs/reverse-proxy.md` (a key held to addresses behind a proxy);
  `docs/homeassistant.md`; `docs/ui.md`; `docs/app.md` (not for the app's key).
  Examples use the documentation ranges (192.0.2.0/24, 2001:db8::/32).
- **Tests,** each failing without the change:
  - `internal/store`:
    `TestKeyFrom`: the list kept, a session reading its key's,
    a list narrowed holding for the session at once, an heir keeping its own;
    the migration's tests (`additiveMigration` from the number before).
  - `internal/server`, `TestKeyFromAddress`: a key from an allowed peer passes;
    from another `403 key_address_refused`, not counted, its use not written;
    through a trusted proxy the forwarded client decides;
    a request forwarded through a peer not trusted is refused,
    its peer allowed or not; its session from elsewhere refused;
    a key it makes takes its list, a wider one `403 key_from_wider`;
    a ticket taken at an allowed address and redeemed elsewhere refused;
    an approval with `key_from_request` gives the collected key the request's
    address; `key_from_bad`; the OpenAPI and capability tests.
  - UI, `fresh_session`: Create key with "Only from" shows its line, and
    Change… sets and clears it (`test_users.py`);
    the approval's switch sends `key_from_request` (`test_integrations.py`).
- **How the existing tests keep passing:**
  a key without a list is let in as before; nothing else changes.
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-keylife-from.md`:
  "- An API key may be held to a list of addresses or ranges, which its sessions
  and the keys it makes keep; an integration's key to its request's address,
  where its approval says so."
- **Branch:**
  `claude/keylife-from`, on `claude/keylife-give`.
- **Commit:**
  `feat(auth): An API key may be held to the addresses it is used from`
- **Verification:**
  as Block 9's.

### Block 12: Switch

- **Goal:**
  a key held to addresses may carry a switch by which, used directly,
  it adds users, sets other users' passwords and gives them roles without the
  password (D26-A, D45-A).
- **Changes:**
  1. `internal/store/migrations/0109_token_manages.sql`
     (D47-A): `tokens.manages_users INTEGER NOT NULL DEFAULT 0`, additive,
     `min_reader` 24; its down part drops it; `store.sql`.
  2. `internal/store/tokens.go`:
     `Token.ManagesUsers`; `KeyOptions.ManagesUsers`, never taken from a maker;
     `TokenLife.ManagesUsers *bool`;
     `SetTokenLife` refuses the switch on a row without a list,
     and a list removed while it is on (`ErrSwitchNeedsFrom`),
     judged on the row it writes.
  3. `internal/server/asks.go`:
     `askManage`, asked as `askGive` but passing an API key used directly whose
     switch is on and whose list is not empty;
     Block 10's rows marked S take it in place of `askGive`:
     `postUser` with a password or a role,
     `putUser` with another user's password or record or a wider role.
     One's own user, enabling, a later end and identities stay `askGive`.
  4. `internal/server/users_api.go`:
     `postToken` and `putToken` take `manages_users`;
     `true` asks (`askGive`) at both, a key without a list `400`;
     `tokenView.ManagesUsers`, `manages_users`, absent for false.
  5. Error code, `internal/server/errcodes_keys.go`:
     `key_switch_needs_from`, `400`, "manages_users needs allowed_from: only a
     key held to addresses manages other users without the password".
  6. The page, `src/shared/tokens.tsx`: in Create key and Change…,
     where "Only from" is filled,
     the switch "Manages other users without the password",
     under it in the warn tone `users.keyManagesHint`:
     "Whoever controls an allowed address can make with this key a sign-in that
     works from anywhere.
     Give a script its own user with a narrow role.";
     a key's badge "manages users"; `src/api.d.ts`; the six `ui/i18n/*.json`.
- **Documents:**
  `docs/api-v1.md`: "Tokens" (`manages_users`, what it lets pass and what not,
  and D26-A's warning in plain words, with a script's own user with `guests`
  as the example), "Authentication"'s table (the rows marked S), "Error codes";
  the OpenAPI file; `docs/store.md` (the column and `0109`); `docs/ui.md`.
- **Tests,** each failing without the change:
  - `internal/server`, `TestKeySwitch`:
    a switched key adds a user with a password,
    sets another's password and gives a role, unasked; its own user's password,
    a user enabled, an identity, a provider and a key's list are asked;
    its session is asked; a key it makes has no switch;
    the rank rule still refuses (`role_beyond_yours`);
    the switch without a list, and a list removed while it is on, `400`;
    `manages_users: true` asked at `POST` and `PUT`.
  - `internal/store`:
    the column and the refusal on the row written; the migration's tests.
  - UI, `fresh_session`: the switch drawn only with "Only from" filled,
    its line, and sent (`test_users.py`).
- **How the existing tests keep passing:**
  no key has the switch until it is set; nothing else changes.
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-keylife-switch.md`:
  "- A key held to addresses may manage other users without the password:
  add them, set their passwords and give them roles."
- **Branch:**
  `claude/keylife-switch`, on `claude/keylife-from`.
- **Commit:**
  `feat(auth): A key held to addresses may manage other users without the password`
- **Verification:**
  as Block 9's.

### Before each pull request

The branch merges the one it stands on, Block 6's `origin/main`;
`GUIDELINES/shared/tools/check` passes;
the pull request's text in commit form (summary, `Key changes:`, then the rest).
Blocks 9 to 12 open as pull requests stacked on Block 8's,
each its base the branch before;
each passes CI by itself before the next is opened for review.

## Proposed commit message

The revision:

```
chore(aps): KeyLife v1.3

AP KeyLife v1.3 makes every change that gives access ask for the password, in a dialog of the page, and adds an address list per API key and a switch by which such a key manages other users.

Key changes:
- GUIDELINES/wip/2026-11-27_16-53_AP_KeyLife_the_life_of_api_keys.md: v1.3, the owner's D17-A to D27-A, D28-A to D47-A decided in the writing, the routes that give access and the ways round the rule, Blocks 9 to 12.

It records the owner's answers of 2026-12-04 and 2026-12-05 to v1.2's completion gate, and the plan gate cleared with PLAN++.

File-revision-v1: GUIDELINES/wip/2026-11-27_16-53_AP_KeyLife_the_life_of_api_keys.md::v1.3::2026-12-05::TL;DR, Discussion, Analysis, Implementation Plan::the password asked for every change that gives access, an address list and a switch per key
Assisted-by: claude-code:claude-opus-5-5
```

The blocks' summaries are in the Implementation Plan;
each block's body cites `AP KeyLife v1.3, Block <n>` and ends with its `Assisted-by` line.

## Change History

- v1.0 (2026-11-27): first revision;
  from AP MobileApp v1.4's decisions on My profile's keys (MobileApp.D75 to D81)
  and this plan's TL;DR gate (D1-A to D5-A, D5-A narrowed by the owner);
  D6-A to D8-A taken as recommended under PLAN++, the owner's to change.
- v1.1 (2026-12-04): D9-A and D10-A, the owner's after the completion gate,
  and D11-A to D14-A, as recommended with `PLAN+`;
  Blocks 6 to 8 added, Blocks 1 to 5 marked built;
  the migration numbers corrected to `0101_token_maker` and `0102_token_idle`;
  D15 and D16 open.
- v1.2 (2026-12-04): D15-A and D16-A, the owner's at v1.1's plan gate;
  D15-A with a warning in the page where it is signed in
  neither by a password nor by a provider;
  Block 8's migration takes the next free number;
  no decision open.
- v1.3 (2026-12-05): D17-A to D27-A, the owner's at v1.2's completion gate,
  D18-C among them; D28-A to D47-A decided in the writing under `PLAN++`;
  Blocks 6 to 8 marked built;
  Block 7's refusals of a key's own life become asks;
  the analysis of every route that gives access and of the ways round the rule;
  Blocks 9 to 12 added, migrations `0108` and `0109`; no decision open.
