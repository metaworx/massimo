# AP SecondFactor v1.8: TOTP as a second factor

## TL;DR

A password sign-in asks for a code from an authenticator app before it gives a session,
for a user who turned it on in My profile or whose role requires it.

- password right → pending step (5 min,
  held to the address) → code or recovery code → session
- covered: OPAQUE, version 1; exempt: providers, keys, the box,
  `MASSIMO_API_TOKEN`
- session marked as passed → only a marked token makes a key, `login.keep()` too;
  a key's new secret takes the mark of the token that asks for it
- enrolment in My profile after the password: QR (SVG), secret in fours, link,
  first code, ten recovery codes shown once
- role's flag → enrolment inside the sign-in;
  a running session without a factor → warning in the header's pill and an entry
  at the top of the page, which open the setup (D92-C)
- wrong code → lockout, as a wrong password; each code once, ±1 step;
  30 wrong in a row → recovery codes only
- `opaque.key` lost → no code and no recovery code: reset only (D83-A)
- a token keeps its mark over a reset and a new enrolment (D84-A)
- turning it on drops the proofs of the password given before (D86-A)
- turning one's own off, and new recovery codes: a session asked for the
  password as for any such change, no code field of their own (D90-C);
  a provider sign-in counts, so no code then
- turning it on also forgets the password entered on the other sessions
  (D87-A); "End my other sessions and keys" starts off (D91-A)
- reset: Users' panel, `massimo user totp <name> off`; log and push
- a reset, the box's too, writes a warning in the log that stays an open alert
  (D88-C, D93-A): the user is told at the top of every page until they dismiss
  it or set a new factor up (D94-C), as of a failed sign-in
- a missing required factor shows in the header's pill with an icon chosen
  under Appearance: two keys, a shield, a phone and a key (D95-A)
- clock: the card warns past 30 s; `/api/v1/system` says if synchronised
- migration 0201 raises `min_reader`: no older binary opens the store
- `GODEBUG=fips140=only` → SHA-1 allowed for the codes and the common-password
  lookup, said in System info, in the code and in the docs;
  one notice, the lookup named "(if enabled)" (D85-A)
- 9 and 1 to 8 merged, in that order; 10 to 12 open, one pull request

### Blocks

1. Store: the factor, the recovery codes, the role's flag, the session's mark
2. Codes: TOTP in Go, the QR code vendored and drawn, the clock's report
3. SecondStep: the pending step, `POST /api/v1/login/second`, the proof,
   the lockout
4. Enrolment: the routes to turn on, off, reset and renew; the command line
5. Keys: a key made only by a token that passed
6. CodeStep: the sign-in card's code step
7. Profile: enrolment in My profile, the reset in Users, the credits' row
8. RoleRequired: the role's flag, enrolment inside the sign-in,
   the roles' editor
9. FipsException (built first): the common-password check under
   `fips140=only`, and System info's notice of it
10. NoCodeAgain: turning one's own factor off, and new recovery codes,
    without a code of their own
11. ResetNotice: a reset is an open alert, which the user is told of
    as of a failed sign-in
12. MissingFactor: the header's warning, with the icon the user chose,
    and the entry that open the setup

## Discussion

### What is decided

The owner, 2026-11-24, on Part 2 of the evaluation
`wip/2026-11-24_19-00_ANALYSIS_SecondFactor_generator_and_second_factor.md`:

- **D20-A.
  TOTP first.**
  Go's standard library covers the codes (HMAC-SHA-1, base32).
  Not chosen: passkeys now (a domain name and a trusted certificate;
  a plan of their own, later), codes by e-mail, nothing.
- **D21-A.
  The QR code by a vendored `rsc.io/qr`**
  (BSD-3-Clause; its pure-Go `coding` and `gf256`,
  without the cgo part) under `third_party/`; the server draws it as an SVG,
  so the page gets no library.
  The secret as text in groups of four and an `otpauth://` link stand beside it
  in any case.
  Credits and licence of included libraries are listed under System info:
  AP PasswordRules' Block 5 makes that list, and this plan adds its row.
- **D22-A.
  A pending step in place of a session.**
  `openSessionFrom` answers a pending step for a password sign-in by a user with a factor;
  `POST /api/v1/login/second` with the pending token and a code or a recovery code answers
  the session.
  The pending token lasts five minutes, is used once and is held to the address.
  The card shows a code step (`autocomplete="one-time-code"`,
  `inputmode="numeric"`) with "Use a recovery code" and Back.
  A proof for one's own password change asks for the code too.
  Not chosen: the code in the same request as the password.
- **D23-A.
  What it covers.**
  Password sign-ins, by OPAQUE and of version 1.
  Exempt: OIDC (the provider's own factor), API keys and an integration's key,
  the command line, `MASSIMO_API_TOKEN`.
  Making a key (`POST …/tokens`,
  the app's `login.keep()`) needs a session that passed the second factor,
  for a user who has one.
  Enrolling offers to end the user's other sessions and keys.
- **D24-A.
  The clock.**
  One step either side; a code taken once (the last step used kept per user);
  enrolment needs a first correct code;
  the code step warns where `serverSkew` is over 30 s;
  `/api/v1/system` says on Linux whether the clock is synchronised (`adjtimex`).
- **D25-A.
  Failures, recovery, reset.**
  A wrong code counts in the lockout as a failed sign-in.
  Ten single-use recovery codes of about 50 bits, kept hashed, shown once.
  Reset by a user with `users` (or the owner) in the user's panel,
  which ends that user's sessions; on the box `massimo user totp <name> off`.
  The user is told in the log and by push where subscribed.
  Turning it off oneself needs a code
  (amended at v1.7, D90-C: the password, as for other changes).
- **D26-B.
  Each user's choice, and the owner may require it per role:**
  a flag of the role; a user of such a role who has none enrols at the next sign-in.
- **D27-A.
  No codes by e-mail:**
  Massimo sends no e-mail, and the guidance rules e-mail out as a factor.
- **D31-A.
  Planned now, built after AP LooseEnds and AP PasswordRules are merged,** which
  change the same sign-in card and forms.

### Decided in the writing

Each as recommended, and each the owner's to change:

- **D60-A.
  The sign-in says its kind.**
  `openSessionFrom` takes how the user signed in: password, provider or key.
  Only a password sign-in by a user with a factor, or whose role requires one,
  is answered a pending step.
  The provider's and the key's paths stay as they are.
- **D61-A.
  A session's row says that it passed** (`tokens.factor`):
  set for a session of the second step and for a provider's session;
  for a key made by a token that has it,
  and for a key made on the box (`massimo user token`, `MASSIMO_API_TOKEN`);
  a key's session takes its key's.
  A session from before the user enrolled has it unset.
- **D62-A.
  A right password clears no count while a second step waits.**
  Today a right password clears the name's and the address's failures
  (`openSession`'s keys, `cleared`).
  Kept so, each right password would wipe the count of the wrong codes before it,
  and the codes could be guessed without end.
  The start's count stays,
  and a right password of version 1 counts once as a start does;
  the second step's success clears them, as `cleared` does today.
- **D63-A.
  "Used once" is one session.**
  A pending token gives one session, or one proof.
  A mistyped code may be entered again within its five minutes,
  three tries in all; the third wrong one spends it.
  Each wrong code counts.
- **D64-A.
  Pending steps live in memory,** as the sign-ins started and the proofs do
  (`opaqueLogins`): a restart ends them, and the card says to sign in again.
  The last step used and the recovery codes are in the store,
  so that a restart replays no code.
- **D65-A.
  A wrong recovery code counts as a wrong code.**
  The codes are kept as HMAC-SHA-256 under a key derived from `opaque.key`,
  as the sealed secrets are:
  50 bits under a plain SHA-256 fall to an offline search of a copied `massimo.db`.
  The card and My profile say how many are left;
  at three or fewer My profile says to renew.
- **D66-A.
  A user of version 1 meets the same step,** through `POST /api/v1/login`;
  the proof to upgrade with (`upgrade`) comes with the session at the second
  step.
  One's own password change by `current_password` takes `code` beside it,
  as a proof is taken only after the code.
- **D67-A.
  Enrolment asks the current password first,** as one's own password change does
  (a proof, or `current_password` for version 1),
  so that someone at an unlocked browser cannot tie the account to another
  phone.
  The OWASP MFA cheat sheet asks to reauthenticate before a factor changes.
- **D68-A.
  The code's terms:**
  a secret of 160 bits (RFC 4226's recommendation), HMAC-SHA-1, six digits,
  30 s;
  the link
  `otpauth://totp/Massimo:<name>@<server's host name>?secret=…&issuer=Massimo`,
  so that two servers stand apart in the app.
  A factor whose secret does not open (`opaque.key` lost) is reset only
  (amended at v1.2, D83-A):
  it takes no code and no recovery code.
- **D69-A.
  The role's flag** is `roles.second_factor`,
  set by `PUT /api/v1/roles/{key}/second-factor` with `roles`; the owner's role,
  fixed otherwise, takes it from an owner alone;
  the integration's role refuses it, its users signing in by no password.
  It holds at the next password sign-in;
  the running sessions of the role's users stay,
  and Users and My profile say that a factor is required and missing.
- **D70-A.
  The key rule is the caller's:**
  a token makes a key only where it is marked (D61),
  if its user has a factor or its role requires one.
  A holder of `users` making a key for another user is held to the holder's own factor;
  it may reset the other's anyway.
- **D71-A.
  One's own reset is Turn off with a code**
  (amended at v1.7, D90-C: Turn off takes no code of its own).
  The reset route refuses one's own name;
  a lost phone is a recovery code, another holder of `users`, or the box.
- **D72-A.
  The user is told:**
  a log line at Info for a factor turned on, off, reset or renewed,
  and `login_failed` with `"step": "code"` at Warn;
  a notification kind `second_factor` to that user alone, on unless turned off,
  for the same and for a recovery code used.
  A right password with a wrong code tells the user the password is known (OWASP).

### Decided at v1.1

The owner, 2026-12-10, at the gate before Block 1, run by `EXEC++`.
AP SecondFactor waited for this version at the owner's word of 2026-11-26
("AP SecondFactor goes in the next version").
D31 is met: AP LooseEnds and AP PasswordRules are merged, retired and
released.


- **D73-A.
  A session of a factor lasts 30 days, as every session**
  (`SessionLifetime`, `auth.go`).
  The factor's job here is a stolen password,
  and a change that gives access asks for the password again (AP KeyLife).
  Not chosen: B, 24 hours from its last use, a code a day in every browser;
  C, a setting.
- **D74-A.
  The migration raises `min_reader`** to its own version,
  with its down part and the copy `massimo.db.before-201`,
  so that no binary from before it signs a user in with the password alone.
  A package manager's downgrade refuses to start until
  `massimo store downgrade`, which drops the factors;
  the rollback of `massimo update` runs that itself and says so in its status
  (`docs/store.md`, "Migrations").
  Not chosen: B, additive, a rollback turning the factor off without a word.
- **D75-C.
  At 30 wrong codes in a row** the factor takes recovery codes alone until a
  right one or a reset; a right code sets the count to 0; the user is told (D72).
  The lockout's window is fixed and nine failures in a minute never lock
  (`internal/store/lockout.go`), so with D62 and D63 someone who holds the
  password gets about 6.75 codes a minute, 9,700 a day,
  and half a chance of passing within about 24 days;
  30 codes give about 0.009 %.
  Not chosen: A, 100 in a row; B, the lockout alone; D, 50 in a row.
- **D76-A.
  SHA-1 for the codes under `GODEBUG=fips140=only`,**
  inside `crypto/fips140.WithoutEnforcement`,
  its closure holding the hash call and nothing else.
  Go refuses SHA-1 there, `hmac.New(sha1.New, …)` panicking,
  because its validated module holds SHA-2 and SHA-3 alone;
  authenticator apps compute HMAC-SHA-1.
  Not chosen: B, no second factor in that mode;
  C, HMAC-SHA-256, which many apps pass over without saying and show wrong codes.
- **D77-A.
  A new secret for a key needs the factor** as making a key does
  (`POST …/tokens/{id}/rekey`; D70).
  Not chosen: B, no, an unmarked session then getting a working secret.
- **D78-B.
  Turning the factor on asks for the password as other changes that give
  access do** (`asks.go`): a session is not asked within five minutes of a
  password entered on it.
  It takes the place of D67's asking every time.
  Not chosen: A, always.
- **D79-A.
  Another user's factor is reset by a signed-in user with `users` who gives
  their password, or on the box.**
  The route refuses an API key used directly, one switched to manage users
  too, and an integration; a session, the phone's app among them,
  is asked as `asks.go` asks.
  Not chosen: B, a key that manages users too.
- **D80-A.
  The common-password check runs under `fips140=only` too,**
  its SHA-1 inside `WithoutEnforcement` as D76's:
  a lookup in a public list, no security function.
  It takes the place of CommonPasswords.D11-A.
  Not chosen: B, off there, the browser alone checking.
- **D81-A.
  System info says it,** the owner's wish of 2026-12-10, for a security
  reviewer: where the server runs under `fips140=only`, a notice names each use
  of SHA-1 made all the same, the common-password lookup and the
  authenticator codes, and why.
  Shown in that mode alone, since only there is it an exception;
  each exception has its comment in the code, and the docs describe both.

### Amended at v1.1

Decided in the writing, from main as it stands,
and each the owner's to change:

- **D61:** `MASSIMO_API_TOKEN`'s key is made in `internal/store/bootstrap.go`;
  a key given a new secret by a marked token is marked.
- **D65-B.
  The recovery codes' MAC key is the factor's own:**
  32 random bytes in the factor's row, sealed as its secret is.
  A restore that keeps this server's `opaque.key` seals sealed columns again
  (`restore.go`, `sealedColumns`), which keeps the codes good;
  a MAC under a key derived from `opaque.key` could not be made again.
  Not chosen: D65-A's derived key.
- **D67:** the password is asked by `asks()` (D78-B).
- **The password dialog asks the code too** (KeyLife.D27-A, left to this plan):
  a proof is given only after the second step,
  by OPAQUE and by `POST /api/v1/login` with `purpose: proof`.
- **The role's requirement turned off asks for the password;**
  turned on, it does not (`askRoutes`).

### Amended at v1.2

From Block 1 as built and its review, 2026-12-10:

- **D61:** a key given a new secret takes the mark of the token that asks for it:
  marked by a marked one, unmarked by any other (D77-A),
  since the new secret is that caller's.
- **D68:** with `opaque.key` lost a factor takes no recovery code either.
  The recovery codes' MAC key is sealed under it (D65-B).
- **A code is judged against the factor that was read:**
  `UseStep`, `FactorFailed` and `UseRecovery` name it by its uuid,
  so that a factor reset and set again in between is neither passed by a code of
  the old one nor counted against.

### Decided at v1.2

In the writing of Block 1, built as recommended,
and confirmed by the owner (v1.3):

- **D83-A.
  A lost `opaque.key` is answered by a reset of the factor**
  (a holder of `users`, or the box).
  Not chosen: B, the recovery codes' MAC key kept unsealed,
  which keeps them good without `opaque.key`,
  but lets a copy of `massimo.db` alone be searched for codes of 50 bits.
- **D84-A.
  Tokens keep their mark after a reset and a new enrolment:**
  a mark says that its holder passed a factor of the user's then.
  A reset by someone else ends the sessions; the keys stay,
  and the enrolment offers to end them.
  Not chosen: B, `SetFactor` clears the marks of the user's tokens,
  so that every key kept from before can make no key until given a new secret.

### Decided at v1.3

On 2026-12-10, D83-A and D84-A confirmed by the owner, and:

- **D85-A.
  System info's notice of strict FIPS mode is one text,**
  whether the list of common passwords is on or off,
  and names its lookup with "(if enabled)", the owner's addition.
  Not chosen: B, a second text for the list turned off,
  naming the authenticator codes alone.
- **D86-A.
  Turning the factor on drops the proofs of the user's password given before**,
  which came without a code and would else be good for up to five minutes more.
  Built as recommended in Block 4.
  Not chosen: B, they run out by themselves.

### Decided at v1.4

From the security review of Blocks 4 and 5, built as recommended;
the owner has been asked and may change it:

- **D90-A** (replaced at v1.7 by D90-C).
  **Turning one's own factor off, and new recovery codes, take a signed-in
  session with the password,** as turning it on does (D78-B),
  asked before any code is judged or counted;
  an API key used directly is refused.
  Else a leaked key, without the password, could send wrong codes until the 30
  that close the user's codes.
  Cost: right after the password dialog, which takes a code itself,
  the user waits for the next one;
  the code the dialog took is answered `second_code_used` and counts nothing.
  The box's reset stays.
  Not chosen: B, wrong codes there count toward the lockout only, not the 30;
  cost: a leaked key can guess codes and turn the factor off.

### Decided at v1.5

D87 and D89 were asked with Block 4 and D90 with its security review.
All three went to main as built, as recommended,
with the owner's merge of #643 and #644:

- **D87-A.
  Turning the factor on also forgets that a password was entered on the user's
  other sessions**, so that none of them gives access on a password typed before
  the factor was there.
  Not chosen: B, only the proofs are dropped (D86-A);
  cost: another open session keeps that access for up to five minutes.
- **D89-A.
  A wrong code at turning off or at new recovery codes sends no push.**
  It counts toward the lockout, and the existing message would say
  that someone entered the password.
  Not chosen: B, a push with a text of its own.
- **D90-A** is as v1.4 records it.

Built as recommended in Block 7, answered at v1.7:

- **D88-A.
  A reset in Users is pushed to the user's sessions too.**
  The reset ends them, and with them what they subscribed to push,
  so their subscriptions are read before it and sent the notification once it
  has happened.
  Not chosen: B, the log line and the API keys' subscriptions only.
  The box's reset sends none either way.
- **D91-A.
  "End my other sessions and keys" starts switched off**,
  since switched on it ends API keys that are in use.
  Not chosen: B, it starts on, so that whoever has a session or a key already
  loses it unless the user says otherwise.

### Decided at v1.6

Built as recommended in Block 8, answered at v1.7:

- **D92-A.
  Only a password sign-in that makes a session asks a user to set the factor
  up.**
  The password asked again on a running session works as before,
  and a session that was running when the role started to require a factor
  stays, for up to 30 days; My profile and Users say that the factor is
  missing.
  Not chosen: B, the password's dialog makes the user set the factor up first,
  before it gives its proof;
  cost: the setup then interrupts whatever change asked for the password.

### Decided at v1.7

The owner, 2026-12-10 and 2026-12-11, on what was built:

- **D87-A** is confirmed.
  The owner: "B would have been good enough, but A is better and built,
  so keep it".
- **D88-C.
  A reset is pushed, as D88-A has it, and the user's next sign-in says that the
  second factor was reset, by whom and when** (Block 11;
  how it is told and when it goes is D94-C, v1.8).
  Not chosen: A, the push alone; B, the log line and the API keys'
  subscriptions only.
- **D89-A** is confirmed.
  With D90-C nothing asks for a code at turning off or at new recovery codes,
  so there is no wrong code there to push or to count.
- **D90-C.
  Turning one's own factor off, and new recovery codes, take what every other
  such change takes, and no code of their own** (Block 10).
  The owner: "why would we need the code again? nowhere else do we need the
  password or code within 5 minutes. so I'd suggest to use the same rule here."
  A signed-in session, asked for the password unless one was entered on it in
  the last five minutes (`asks.go`);
  the dialog that asks already takes the code, or a recovery code.
  An API key used directly still does neither.
  This replaces the code asked for by D25-A, D71-A and D90-A.
  A sign-in through a provider sets that five-minute mark too,
  and so does one made again from the dialog:
  such a session turns the factor off without any code,
  the provider's own factor standing in (D23-A).
  Not chosen: A, the password and then a code;
  B, no password, wrong codes counting toward the lockout only.
- **D91-A** is confirmed.
- **D92-C.
  The setup is forced at the next password sign-in, as D92-A has it,
  and a user already signed in is warned and led to it** (Block 12).
  The owner: "they should get a warning in the page's warning pill and an entry
  at the top of the page to ask and allow them to set up 2FA".
  Both show while the user's role requires a factor and the user has none,
  and go once the factor is on.
  The password asked again on a running session still sets none up.
  Not chosen: A, nothing but the notice in My profile and the badge in Users;
  B, the password's dialog makes the user set the factor up first.

### Decided at v1.8

The owner, 2026-12-11, on the questions of v1.7 and on Block 12's icon:

- **D93-A.
  A reset on the server's command line leaves the notice too**,
  saying "on the server's command line".
  Not chosen: B, a reset in Users alone leaves it.
- **D94-C.
  The notice stays until the user dismisses it, and is handled as a failed
  sign-in is** (Block 11).
  The owner: "once dismissed. Like the warning about the password attempt.
  It should use the same components and path, with a log entry that gets
  settled", and: "D94 also gets settled by adding a new 2FA".
  A reset writes a warning into the log that is an open alert
  (`logalerts.go`), listed to its user in `GET /api/v1/me` and in the notice at
  the top of every page, settled by the same route and by the same rights as a
  failed sign-in; setting a factor up settles it too.
  Who may settle it sees it among the open alerts until then.
  This takes the place of the table `factor_resets` and its migration 0202,
  which v1.7 planned: the log holds it already.
  Not chosen: A, a row of its own that stays until closed, replaced by a later
  reset; B, told once, in the first sign-in after the reset.
- **D95-A.
  The pill's icon for a missing factor is the user's choice under Appearance**,
  as the radio's is, with its preview (Block 12):
  two keys, parallel and diagonal (the default);
  a shield with a keyhole; a phone with a key beside it.
  Only one part of it blinks, the second key, the keyhole or the key,
  and nothing of it where the device asks for reduced motion,
  whatever "Blinking signs" says.

### What stays as it is

- The sign-in through a provider, `POST /api/v1/login/key`, the API keys,
  an integration's key and `MASSIMO_API_TOKEN` (D23).
- The lockout's limits, and its counts surviving a restart.
- The page's sign-in by key in the card, which is a key.
- The app's bridge: its login by fingerprint uses `login/key`.

## Analysis

Read against main on 2026-12-10.

- **Every session comes from `openSessionFrom`**
  (`internal/server/login_api.go`), through `openSession`:
  from `login` (version 1, and the takeover of an OPAQUE start),
  from `loginFinish` (`opaque_api.go`), from `oidcFinish` (`oidc.go`,
  with `provider` in `extra`) and from `loginKey`, which gives the key itself.
  It marks the session as having had a password entered where there is no key;
  with a second step that mark comes after the code.
- **The password asked again** (AP KeyLife; `asks.go`):
  a change that gives access asks a session for the password unless one was
  entered on it within five minutes, and an API key used directly for a proof
  in `X-Massimo-Password-Proof`.
  Every write route of the users and the roles has a row in `askRoutes` and in
  the table of `docs/api-v1.md` (`TestAskTableCoversRoutes`).
- **A proof comes from two places:** `loginFinish` with `purpose: proof`, and
  `POST /api/v1/login` with it, for a user of version 1.
  It lasts `proofTTL`, five minutes, is spent by its first use and is held to
  the user, not to the address.
  A sign-in started (`pendingLogin`) holds its name, address,
  lockout keys and purpose; the pending second step takes that shape.
- **The lockout** (`internal/store/lockout.go`): ten failures within a fixed
  minute lock a key for five minutes, per address and per name.
  `login` counts a wrong password and clears both on success;
  `loginStart` counts every start at once, and a success clears it (`cleared`).
  Hence D62.
- **Sign-ins started and proofs are in memory** (`opaqueLogins`):
  a restart ends them.
- **Sessions** last `SessionLifetime`, 30 days, moved on use at most hourly.
  A token's row holds nothing of how its holder signed in.
- **Keys.**
  `postToken` asks a session for the password and lets an API key used directly
  make keys freely (KeyLife.D21-A);
  `rekeyToken` asks every bearer.
  Tokens are written by `insertToken`, `addKeySession` and `RekeyToken`
  (`tokens.go`), and `MASSIMO_API_TOKEN`'s by `bootstrap.go`;
  the command line's by `AddToken` (`cmd/massimo/user.go`).
  Sessions are ended by `RevokeSessions`;
  nothing ends all but one, and revoking a key takes its heirs.
- **One's own password change** (`putUser`) takes a proof, in the body or in
  the header, or `current_password`; else it asks.
- **Roles:** `Fixed` (owner, integration) makes `UpdateRole` and
  `SetRoleDisabled` refuse;
  `PUT /api/v1/roles/{key}/disabled` is the model for a flag of its own.
- **Sealed secrets** (`internal/store/secret.go`): `sealSecret(aad, plain)`,
  AES-256-GCM under a key derived from `opaque.key`.
- **Restore by scope** (`internal/store/restore.go`): every table has its place
  in `scopeTables` (`TestEveryTableInAScope`), and every sealed column is in
  `sealedColumns`, with a column of its row as additional data.
  A scope is replaced whole, so a backup from before this plan, restored with
  the users' scope, leaves nobody with a factor.
- **The store** is at migration 0200, 0.19's first; **0201** is the next free.
  An additive migration keeps `min_reader`, 24 today
  (`docs/store.md`, "Migrations"); D74 raises it to 201,
  and every migration after it keeps that and brings a down part.
  The store tests' `additiveMigration` expects 24.
  AP Apartments' branch uses 03xx.
- **FIPS.**
  Under `GODEBUG=fips140=only` Go 1.26 panics in `hmac.New(sha1.New, …)` and in
  `sha1.Sum`; `fips140.WithoutEnforcement` lifts that for the goroutine,
  and goroutines it starts, while its function runs, and does nothing
  elsewhere; `fips140.Enforced` says whether the mode is on.
  The common-password check probes for it today (`internal/password/common.go`,
  `CommonUnavailable`) and is off there, with a field of `/api/v1/system`
  (`common_passwords_unavailable`), warnings of `serve` and `massimo user`
  and a notice of System info.
  No release has that: it came after 0.18.
- **The page:**
  `signIn` in `login.js` runs the OPAQUE start and finish, the version-1
  takeover and the proof; its callers are the card (`src/signin/Card.tsx`),
  the first owner's form (`Owner.tsx`), the password dialog
  (`src/shared/passwordask.tsx`, twice) and `currentPassword`, from
  `src/profile/send.ts` and `src/admin/sendUsers.ts`.
  The card checks after every answer that it is still the same opening,
  and ends a session that comes late.
- **Refusals carry codes** (`internal/server/errcodes*.go`, `TestErrorCodes`),
  each with the page's text in six languages.
- **No library is needed to show an SVG:** the page's policy has
  `img-src 'self' data:`.
- **`/api/v1/system`** gives nothing of the clock's sync;
  `golang.org/x/sys` is a dependency already.
- **`third_party/`** keeps a module with `LICENSE`, `MASSIMO.md` and its
  `go.mod`, replaced in the root's; `make credits` lists it.
- **Notifications** have no kind of sign-in; receiving one needs the
  `notifications` capability.
  A user sees their own `login_failed` lines in the log.
- **The app** makes its key with the page's session (`ServerApi.createKey`),
  which the code step marks, so `login.keep()` goes on working;
  a refusal reads as the server words it.
  `app/` needs no change.
- **AP Apartments** (its own branch) adds a flag to the roles, a way to set a
  password by invitation and names up to 254 characters, which the
  `otpauth://` label and the QR code must hold.

### For Blocks 10 to 12

Read against main on 2026-12-11, with Blocks 1 to 9 merged.

- **Turning off and renewing** (`internal/server/second_api.go`):
  `deleteSecondFactor` and `renewRecovery` read a `factorProof` from the body,
  call `ownChange` (a session, a factor that opens, `asks(r, askGive)`)
  and then `ownCode`, which judges and counts the code.
  `ownCode` alone answers `second_code_used` and alone calls `countWrongCode`
  besides `wrongCode`.
  `profile/Factor.tsx` has a code form for both (`CodeEntry`),
  with the hint to enter the next code after the dialog.
- **The mark:** `openSessionFrom` marks a session of a password sign-in, after
  its code, and of a provider's; a key's session starts unmarked.
  The dialog (`shared/passwordask.tsx`) asks a user with a password for it and
  then the code or a recovery code (`StepForm`), and a user with providers only
  to sign in through one again.
- **A reset** is `resetSecondFactor` and `massimo user totp <name> off`
  (`cmd/massimo/user.go`), both through `DropFactor(ctx, id, true)`;
  one's own turning off is `DropFactor(ctx, id, false)`.
  Each writes an audit row and its `change` line at `info`,
  neither of which is an alert.
- **A failed sign-in** is a line of the log at `warn`, of the audit's
  visibility, whose summary's `user` is the name.
  `logalerts.go` keeps it open until a `settled` line names it
  (`settleLogAlert`), says who may write one (`signInRights`: `users`,
  `guests` for a guest's name, the user of the name since the account was
  made), shows it to `users` and `guests` without `audit`,
  and lists one's own for `GET /api/v1/me` (`failed_sign_ins`),
  which a sign-in's answer repeats.
  The page's notice is `signin/FailedSignIns.tsx` with `failed.ts`.
  The command line writes lines of the log itself (`logChange`,
  `InsertEvent`).
- **A sign's mark** (`components.js`, `ICON_CHOICES`, `signEl`; the parts'
  `Sign`) is a `use` of its own, `.mark`, which is what blinks
  (`style.css`, `html.blink-on` and `blink-first`; "on" ignores the device's
  wish for reduced motion), its phase kept by `keepBlink`.
- **`/api/v1/me`** (`meView`, `meOf`) already carries `user.second_factor`,
  `user.second_factor_required` and `user.has_password`,
  and a sign-in's answer repeats what `me` has for `failed_sign_ins`.
- **The header's pill** (`header/Pile.tsx`) lists `cubeProblems()` through
  `Problems` (`shared/problems.tsx`): an entry's item with a `kind` shows an
  icon in the pill, its `action` makes it a button.
  The pill's words come from `problemsLabelOf` (`model/cube.tsx`, `KINDS`),
  said only where there is a Cube.
- **Notices at the top of every page** are parts of `signin/` in slots of
  `index.html` (`#failed-sign-ins-slot` first).
- **My profile** takes `#profile?password` through `readCardAddress`
  (`profile/index.tsx`); it shows the Second factor fold to a user with a
  password or a factor, and the notice of a missing one
  where `second_factor_required`, no factor and `has_password`,
  an integration's user left out.

## Implementation Plan

The order is Block 9, then 1 to 8, each block's pull request stacked on the one
before; the merges are the owner's.
Blocks 10 to 12 follow in that order, in one pull request into main.
Each block moves its documents with its code.
No release is cut between Block 3 and Block 7:
Blocks 3 to 5 ship routes the page uses from Block 6 on.

Every block's local gate: `make ui`; the new and touched tests, Go and UI,
under `nice -n 10`, with `MASSIMO_ENV_FILE=/dev/null`; `gofmt -l .` empty;
`go vet ./...` for linux, windows and darwin; `make ui-check` where
`internal/server/ui/src/` changed; `GUIDELINES/shared/tools/check`.
The whole suites, the race run and the cross builds are CI's.
Each new test is seen failing before its change.
A refusal added has its error code and its texts; a write route added has its
row in `askRoutes` and in the table of `docs/api-v1.md`.
A UI test uses the kit, imports nothing from another test file and copies no
helper; a new name of a kit is listed in its index.

### Block 9: FipsException

Built first.

- **Goal:**
  the common-password check runs under `GODEBUG=fips140=only`, and System info
  says that SHA-1 is used there, for what and why (D80, D81).
- **Changes:**
  - `internal/password/common.go`: `digest` hashes inside
    `fips140.WithoutEnforcement`, the closure holding the hash alone,
    under a comment for a security reviewer: a lookup in a public list,
    no security function.
    `CommonUnavailable`, `sha1Probe` and `CommonWanted` go;
    `CommonOn` says what the switch left.
  - `cmd/massimo/serve.go`, `user.go`: the warnings go.
  - `internal/server/system_api.go`: `common_passwords_unavailable` goes;
    `fips_only` (`fips140.Enforced()`), absent where false.
    `server.go`: `/healthz` takes `CommonOn`.
  - `src/sysinfo/SysInfo.tsx`: the notice of the unchecked list and its badge
    go; where `fips_only`, a notice naming the use and why.
    The texts in six languages.
- **Tests:**
  `password_test.go` and `users_api_test.go`, their child processes under
  `fips140=only`: a common password refused, `fips_only` true, absent
  otherwise; `test_system_info.py`: the notice, and none without the field.
- **Documents:**
  `README.md`, `docs/api-v1.md`, `docs/api-v1-openapi.yaml`, `api.d.ts`,
  `docs/ui.md`: "SHA-1 under `fips140=only`" said once in full, the rest
  pointing there.
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-fips-sha1-notice.md`:
  "- Under `GODEBUG=fips140=only`, System info says that SHA-1 is used all the
  same, to look passwords up in the list of common ones."
  The list's own bullet, not yet released, stays as it is.
- **Commit:**
  `feat(api): The common passwords are checked under fips140=only too`
- **Verification:**
  the local gate.

### Block 1: Store

- **Goal:**
  the store keeps a user's factor, its recovery codes,
  a role's flag and a token's mark, behind migration 0201.
- **Changes:**
  - `internal/store/migrations/0201_second_factor.sql` and its down part;
    `min_reader` 201 (D74-A); `store.sql` written again
    (`TestStoreSQL -update`).
    `user_factors` (uuid, `user_id` unique, cascade on delete, `kind` `'totp'`,
    `secret` and `recovery_key` sealed with the row's uuid as additional data,
    `last_step`, `failures`, `created_at`, `version`, `origin`);
    `recovery_codes` (`user_id`, `mac`, `used_at`); `roles.second_factor` and
    `tokens.factor`, integers defaulting to 0.
  - `internal/store/factors.go` (new): `Factor`,
    `SetFactor` (with ten new recovery codes, answered once, their MACs under
    the factor's own key, D65-B), `DropFactor` (with the user's sessions where
    asked), `UseStep` (true once per step, the step above `last_step`,
    in its transaction), `FactorFailed` and D75's count of 30,
    `UseRecovery`, `RenewRecovery`, `RecoveryLeft`.
    `UseStep`, `FactorFailed` and `UseRecovery` take the factor's uuid.
  - `restore.go`: the two tables in the users' scope (`scopeTables`), the two
    columns in `sealedColumns`.
  - `roles.go`: `Role.SecondFactor`, `SetRoleSecondFactor`,
    the owner's row allowed, the integration's refused.
  - `tokens.go`, `bootstrap.go`: `Token.Factor`, taken by every insert of a
    token; a key's session copies its key's;
    a way to end a user's sessions and keys but the calling one, for the
    enrolment's "end the others".
    `RekeyToken` takes the asking token's mark, which `rekeyToken` passes.
  - `users.go`: `User.HasFactor` read with the user.
- **Tests:**
  `factors_test.go`: a factor set and read, its secret sealed and lost with
  another `opaque.key`; a step used once and an older one refused;
  ten codes, each once, a wrong one counted, the thirtieth wrong in a row
  closing the factor to codes; renewed codes replace the old;
  the factor gone with the user.
  `roles_test.go`: the flag on owner, refused on integration.
  `tokens_test.go`: a key's session takes its mark.
  `restore_test.go`: a factor restored with the backup's key and with this
  server's, its recovery codes good both ways.
  The migration up and down; `additiveMigration` and
  `TestRaisingMigrationsHaveDownParts` for the new `min_reader`.
- **Documents:**
  `docs/store.md` (the schema, "Migrations", the restore's scopes,
  "The second factor").
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-second-factor-store.md`:
  "- The store keeps each user's second factor, its recovery codes,
  a role's requirement of one and which sessions passed it."
  `CHANGELOG.d/Changed/claude-second-factor-min-reader.md`:
  "- A binary from before this release opens the store only after
  `massimo store downgrade`, which drops the second factors."
- **Commit:**
  `feat(store): A user's second factor, its recovery codes and a role's flag`
- **Verification:**
  the local gate.

### Block 2: Codes

- **Goal:**
  TOTP codes in Go, the QR code drawn as an SVG, the clock's report.
- **Changes:**
  - `third_party/rsc-qr/`:
    `coding` and `gf256` of `rsc.io/qr`, its `LICENSE`,
    `MASSIMO.md` (what was taken and why), its `go.mod`;
    the `require` and `replace` in `go.mod`.
    Then `make credits`, so that `go run ./tools/credits -check` and its Go test pass.
  - `internal/totp` (new): `NewSecret` (160 bits), `Code(secret, step)`,
    `Check(secret, code, now, last)` (±1 step, the step it matched),
    `Groups` (the base32 secret in fours), `URI` (D68), `QR(uri)`,
    a `data:image/svg+xml` of `<rect>`s at level M and the smallest version that
    holds it.
    The HMAC of `Code` runs inside `fips140.WithoutEnforcement`, the closure
    holding it alone, under a comment for a security reviewer (D76-A).
  - `SysInfo.tsx`'s notice of `fips_only` (Block 9) names the codes beside the
    lookup, in six languages; `docs/ui.md` and Block 9's section of the docs.
  - `internal/server/clock_linux.go`, `clock_other.go`:
    `unix.Adjtimex` with no change, synchronised unless `STA_UNSYNC`;
    `system_api.go`: `clock_synced`, absent off Linux.
- **Tests:**
  `internal/totp/totp_test.go`:
  RFC 6238 Appendix B's SHA-1 rows (eight digits through the digits' parameter),
  six-digit codes, the window's edges, a step not taken twice; `qr_test.go`:
  a known link's module matrix and the SVG's size, and a name of 254
  characters held; a child process under `fips140=only` computes the RFC's
  codes; `system_api_test.go`: `clock_synced` on Linux.
- **Documents:**
  `docs/api-v1.md` and `docs/api-v1-openapi.yaml` (`/api/v1/system`),
  `internal/server/ui/src/api.d.ts` by `make api-types`.
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-second-factor-clock.md`:
  "- `/api/v1/system` says whether the server's clock is synchronised
  (`clock_synced`, Linux)."
- **Commits:**
  `build(third_party): rsc.io/qr's encoder, vendored`,
  `feat(api): The system's answer says whether the clock is synchronised`
- **Verification:**
  the local gate; `make cross-check` (the vendored code on every platform);
  `go run ./tools/apitypes -check`, `TestOpenAPICoversRoutes`.

### Block 3: SecondStep

- **Goal:**
  a password sign-in by a user with a factor ends in a pending step,
  and the code gives the session.
- **Changes:**
  - `login_api.go`:
    `openSessionFrom` takes the kind (D60);
    for a password with a factor it keeps a pending step and answers
    `{"second": "totp", "pending", "expires_at", "recovery_left"}`,
    the lockout's counts left standing (D62) and no password marked on a
    session yet (`asks.go`).
    `login` with `purpose: proof` answers the pending step too.
  - `opaque_api.go`:
    `pendingSecond` beside `pendingLogin` (user, address, its keys,
    the start's `locked`, purpose, `extra`, tries);
    `loginFinish` with purpose `proof` answers the pending step too.
  - `second_api.go` (new):
    `POST /api/v1/login/second` with `pending` and `code` or `recovery`:
    the address checked, the step used once,
    a wrong one counted against the name and the address and in D75's count,
    the session marked (D61), its password noted (`s.marks`) and the
    `upgrade` proof (D66), or the proof; then `cleared`.
    After D75's 30 wrong codes in a row it takes a recovery code alone.
    The code is judged against the factor read for it
    (`UseStep(ctx, factor.UUID, step)`, `UseRecovery(ctx, factor.UUID, code)`,
    `FactorFailed(ctx, factor.UUID)`);
    `ErrNoFactor` there, the factor reset meanwhile, ends the pending step.
    A lost secret (`Factor.SecretLost`) is "reset only" (D83-A):
    the sign-in is refused with that said, and takes no recovery code.
  - `users_api.go`:
    `current_password` takes `code` for a user with a factor;
    a proof, in the body or in `X-Massimo-Password-Proof`, had its code.
  - `oidc.go`:
    the provider's session marked.
  - `systemlog.go` and `internal/notify`: the lines and the kind of D72.
- **Tests:**
  `internal/server/second_test.go`: no step without a factor;
  the step for OPAQUE and for version 1; a right code, the session marked;
  a code taken twice; a step either side; three tries; another address;
  five minutes passed; a recovery code once; a lost secret refused;
  a wrong code counted,
  the password's success clearing nothing; the proof through the step;
  `current_password` without a code;
  a provider's and a key's session without a step; the notification sent;
  the proof by `login` with `purpose: proof`; an asked change refused until the
  second step; the thirtieth wrong code in a row.
- **Documents:**
  `docs/api-v1.md` ("Authentication", the sign-in routes, the lockout),
  the OpenAPI file, `api.d.ts`, `docs/store.md` ("The lockout").
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-second-factor-step.md`:
  "- A password sign-in by a user with a second factor asks for its code or a
  recovery code (`POST /api/v1/login/second`)."
- **Commit:**
  `feat(api): A password sign-in asks for the second factor's code`
- **Verification:**
  the local gate; `go run ./tools/apitypes -check`,
  `TestOpenAPICoversRoutes`.

### Block 4: Enrolment

- **Goal:**
  a user turns the factor on and off; a manager and the box reset it.
- **Changes:**
  - `second_api.go`, under `/api/v1/users/{name}/second-factor`: `GET` (kind,
    since, recovery codes left); `POST`,
    oneself, asked for the password by `asks()` (D78-B):
    a secret kept in memory for ten minutes, answered with its groups,
    the link and the QR; `PUT` with that and a first code: the factor stored,
    the ten codes answered once,
    `end_others` ending the user's other sessions and keys,
    the calling session marked; `DELETE`,
    oneself with a code or a recovery code, from a session asked for the
    password (D90-A; the code goes with Block 10),
    or by a holder of `users` who outranks the user, from a session alone,
    asked for the password, ending the user's sessions (D79-A),
    one's own refused (D71); `POST …/recovery` with a code, from a session
    asked for the password (D90-A; the code goes with Block 10): ten new codes.
  - `asks.go`: the routes' rows in `askRoutes`.
  - `users_api.go`, `login_api.go`:
    `second_factor` in a user's view and in `/me`.
  - `cmd/massimo/user.go`:
    `user totp <name> off`, its sessions ended; `user list` shows who has one.
- **Tests:**
  `second_api_test.go`: each route by self, manager, a lower role,
  the open server; enrolment without the password, with a wrong first code,
  after ten minutes; the codes once; the others ended;
  the reset's push and log line; a reset by an API key, one that manages users
  too, refused; a session asked and not asked within five minutes;
  one's own turning off and new codes by a key refused and by a stale session
  asked, nothing counted.
  `cmd/massimo/user_test.go`: `totp off` and `list`.
- **Documents:**
  `docs/api-v1.md` (Users, a section "The second factor"), the OpenAPI file,
  `api.d.ts`, `README.md` (the `user` command).
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-second-factor-enrol.md`:
  "- A user turns a second factor on and off through
  `/api/v1/users/{name}/second-factor`; `massimo user totp <name> off`."
- **Commits:**
  `feat(api): A user turns a second factor on and off`,
  `feat(cli): massimo user totp <name> off`
- **Verification:**
  the local gate; `go run ./tools/apitypes -check`,
  `TestOpenAPICoversRoutes`, `TestAskTableCoversRoutes`.

### Block 5: Keys

- **Goal:**
  a key is made, or given a new secret, only by a token that passed the
  second factor (D23, D70, D77-A).
- **Changes:**
  - `users_api.go`, `postToken`:
    `403` with "sign in with your second factor to make a key" for an unmarked
    token where its user has a factor or its role requires one;
    the key made marked.
    `rekeyToken`: the same refusal; the key's new mark is the caller's token's,
    which Block 1 passes already
    (`RekeyToken(ctx, id, kept, factor)`).
  - `cmd/massimo/user.go` and `MASSIMO_API_TOKEN`'s key
    (`internal/store/bootstrap.go`): their keys marked.
- **Tests:**
  `users_api_test.go`: a key by a marked session,
  by a session from before the enrolment, by a key,
  by a manager for another user, by a user without a factor;
  a rekey by each, a key rekeying itself among them.
  The app: none in `app/`; `docs/app.md` says the refusal.
- **Documents:**
  `docs/api-v1.md` (Tokens), the OpenAPI file, `docs/app.md` (`login.keep()`).
- **CHANGELOG:**
  `CHANGELOG.d/Security/claude-second-factor-keys.md`:
  "- A user with a second factor makes an API key only from a session that
  passed it, the app's login by fingerprint included."
- **Commit:**
  `feat(api): A key is made only by a session that passed the second factor`
- **Verification:**
  the local gate.

### Block 6: CodeStep

- **Goal:**
  the sign-in card asks for the code and gives the session.
- **Changes:**
  - `login.js`:
    `signIn` goes on with the pending step, for a session and for a proof;
    the upgrade after it.
  - `src/signin/store.ts`, `Card.tsx`, a part `Code.tsx`:
    the code field (`autocomplete="one-time-code"`, `inputmode="numeric"`,
    six digits), "Use a recovery code" (a text field), Back to the password,
    in the forms' one place; the server's refusals, the tries left,
    five minutes passed; the notice where `serverSkew` passes 30 s.
    For a lost secret the card says "reset only"
    and offers no code and no recovery code.
  - Every caller of `signIn` takes the step: the card, the first owner's form,
    the password dialog (`src/shared/passwordask.tsx`, KeyLife.D27-A) and
    `currentPassword` from My profile and Users.
    The card's checks of its opening hold for the step's answer too.
  - The texts in six languages, FR, IT, NL and PL machine-translated and marked.
- **Tests:**
  `tools/ui-test/test_second_factor.py` (new): the step after the password,
  a right code, a wrong one, a recovery code, Back, the skew notice,
  the step for a proof;
  the code computed by the test from the secret (Python's `hmac`, `base64`);
  the guard's region of the card;
  the card's measures at 390 px in six languages;
  the step in the password dialog.
- **Documents:**
  `docs/ui.md` (the sign-in).
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-second-factor-card.md`:
  "- The sign-in card asks for the second factor's code, or a recovery code."
- **Commit:**
  `feat(ui): The sign-in card asks for the second factor's code`
- **Verification:**
  the local gate, with the new file, `test_login.py`, `test_opaque.py`,
  `test_ways.py`, `test_parts_guard.py`, `test_password_ask.py`,
  `test_failed_sign_ins.py`, `test_sign_in_resend.py` and
  `test_key_proof.py`; screenshots at 390 and 1100 px.

### Block 7: Profile

- **Goal:**
  a user turns the factor on and off in My profile;
  a manager resets it in Users.
- **Changes:**
  - `src/profile/` (a part `Factor.tsx`, `send.ts`, `store.ts`): Turn on,
    the password asked where D78-B asks; the QR as an `<img>` with its alt
    text,
    the secret in fours copyable, the link; the first code;
    the ten codes shown once with Copy and "I have kept them";
    "End my other sessions and keys", off at first (D91-A);
    Turn off and New recovery codes, each with a code (until Block 10);
    the codes left.
  - `second_api.go`, `push_api.go`, `internal/push`:
    a reset pushed to the sessions it ends (D88-A).
  - `src/admin/Users.tsx`, `sendUsers.ts`: the factor's badge,
    Reset in the panel, which asks first and says the sessions end.
  - System info: `rsc.io/qr` shows among the credits (`make credits`).
  - The texts in six languages, marked as in Block 6.
- **Tests:**
  `test_second_factor.py`: enrolment end to end, a wrong first code,
  the codes once, off with a code, renewal, the others ended; `test_users.py`:
  the reset; `test_system_info.py`: the row; the guard's region of My profile.
- **Documents:**
  `docs/ui.md` (My profile, System settings → Users, System info).
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-second-factor-profile.md`:
  "- My profile turns a second factor on with a QR code, and Users resets it."
- **Commit:**
  `feat(ui): My profile turns a second factor on and off, Users resets it`
- **Verification:**
  the local gate, with `test_second_factor.py`, `test_users.py`,
  `test_system_info.py`, `test_personal_updates.py`;
  screenshots at 390 and 1100 px.

### Block 8: RoleRequired

- **Goal:**
  a role may require a factor, and its users without one enrol at the sign-in.
- **Changes:**
  - `roles_api.go`:
    `PUT /api/v1/roles/{key}/second-factor` (D69);
    the flag in the role's view and in `/me`'s role;
    its row in `askRoutes`: turned off asks, turned on does not.
  - `login_api.go`, `second_api.go`:
    a password sign-in by a user of such a role without a factor answers
    `{"second": "enrol", "pending", "secret", "uri", "qr"}`;
    `POST /api/v1/login/second` with the first code stores the factor
    and answers the session with the ten codes.
    No session with rights exists before.
    A provider's user is not asked (D23);
    a user with keys only has no password sign-in.
  - `src/signin/`:
    the enrolment step in the card, the QR, the secret, the link,
    the first code, then the codes and "I have kept them" before the page loads.
  - `src/admin/Roles.tsx`, `sendRoles.ts`: the switch "Requires a second factor"
    in each role's panel, saved at once, on the owner's only for an owner,
    with the role's users still without one.
  - `src/profile/`:
    a notice where the role requires a factor and the user has none;
    `src/admin/Users.tsx`: a badge for the same (D69).
  - The texts in six languages, marked as in Block 6.
- **Tests:**
  `internal/server/second_test.go`:
  the flag by each role, the owner's by an owner alone;
  the enrolment inside the sign-in, a wrong first code, five minutes passed;
  a provider's user; `test_second_factor.py`: the card's enrolment;
  `test_admin_updates.py`: the switch.
- **Documents:**
  `docs/api-v1.md` (Roles, the sign-in), the OpenAPI file, `api.d.ts`,
  `docs/ui.md` (the sign-in, Roles), `docs/store.md` ("The second factor").
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-second-factor-roles.md`:
  "- A role can require a second factor;
  its users without one set it up at their next sign-in."
- **Commits:**
  `feat(api): A role can require a second factor`,
  `feat(ui): A user whose role requires a second factor sets it up at the sign-in`
- **Verification:**
  the local gate, with `test_second_factor.py` and `test_admin_updates.py`;
  CI's whole run green on the last pull request.

### Block 10: NoCodeAgain

- **Goal:**
  a user turns their own factor off, and gets new recovery codes,
  with the password asked as for every such change, and no code field (D90-C).
- **API:**
  `DELETE /api/v1/users/{name}/second-factor` of one's own and
  `POST …/second-factor/recovery` take no body, and read none.
  Both stay a session's alone (`403 second_own_session` for an API key used
  directly), asked by `asks(r, askGive)`,
  and refused for no factor (`second_none`) or one that does not open
  (`second_factor_lost`, reset only, D83-A).
  The error code `second_code_used` goes.
  Nothing here is released, so no client has to be kept working.
- **Changes:**
  - `internal/server/second_api.go`: `ownCode` and `factorProof` go;
    `countWrongCode` folds back into `wrongCode`;
    `deleteSecondFactor` and `renewRecovery` go from `ownChange` to the write,
    under `factorMu`.
    The comments of the file's head and of `ownChange` say the new rule,
    and that a provider's sign-in satisfies it.
  - `errcodes_users.go`: `codeSecondCodeUsed` goes.
  - `asks.go`: the rows stay.
- **UI:**
  `profile/Factor.tsx`: Turn off and New recovery codes each open a short
  confirmation, its text and Cancel and the button, and send;
  the password dialog comes where the server asks.
  `CodeEntry` stays for the first code alone, without its recovery field.
  Both buttons show for a factor closed to codes too (D75-C),
  New recovery codes included.
  `profile/send.ts`: `Proof` goes; `turnOffFactor` and `renewCodes` send no
  body.
  The file's head comment follows.
- **Translations** (six languages):
  `factor.offText` ("Your account will be protected by the password alone.")
  and `factor.renewText` ("New codes replace the old ones, which stop
  working.") ask for no code;
  `factor.closed` no longer says that a recovery code turns it off;
  `factor.askedHint`, `factor.codeUsed` and `err.second_code_used` go.
- **Tests:**
  `second_api_test.go`: off and new codes by a session with the mark, without a
  body; a stale session asked, then passing with a proof;
  a provider's fresh session passing; an API key refused, with a proof too;
  a factor closed to codes turned off and renewed;
  nothing counted.
  `TestTurnSecondFactorOff`, `TestTurnSecondFactorOffClosedAndLockedOut`,
  `TestRenewRecoveryCodes` and `TestOwnSecondFactorNeedsPasswordSession` are
  rewritten.
  `test_second_factor.py`: `test_new_recovery_codes_and_off` without a code,
  once through the password dialog;
  `test_a_code_the_password_dialog_took_is_said_to_be_used` goes.
- **Documents:**
  `docs/api-v1.md` ("The second factor": the table of who may, "Turning it off,
  and new recovery codes", with the provider's sign-in said; the error table),
  the OpenAPI file, `api.d.ts` by `make api-types`,
  `docs/ui.md` (My profile),
  `docs/store.md` where it names a code for these two.
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-second-factor-enrol.md` amended:
  "- A user turns a second factor on and off, with the password, through
  `/api/v1/users/{name}/second-factor`; `massimo user totp <name> off`."
- **Commit:**
  `feat(api): A user turns their second factor off with the password alone`
- **Verification:**
  the local gate, with `test_second_factor.py`;
  `go run ./tools/apitypes -check`, `TestOpenAPICoversRoutes`,
  `TestAskTableCoversRoutes`, `TestErrorCodes`.

### Block 11: ResetNotice

- **Goal:**
  a user whose second factor was reset is told, by whom and when,
  until they dismiss it or set a new factor up;
  who may settle it sees it as an open alert until then
  (D88-C, D93-A, D94-C).
- **The log:**
  a new kind, `second_factor_reset`, at `warn`, of the server's,
  of the audit's visibility as `login_failed` is;
  its summary has `user`, the name reset, and `by`, the resetting user's name,
  or `via: "cli"` for the box.
  `second_api.go` (`resetSecondFactor`) writes it, and `cmd/massimo/user.go`
  (`totp`) writes it into the store, as `logChange` does.
  No table and no migration.
- **API:**
  - `logalerts.go`: what holds for `login_failed` holds for this kind, one
    function saying which kinds go by a name: settled by a person alone,
    by `signInRights`; shown to `users` and `guests` without `audit`;
    its `settled` line the audit's.
  - `GET /api/v1/me` has `factor_resets`, `[{"id", "time", "by"}]`, newest
    first, `by` absent for the box; for whom `failed_sign_ins` is given,
    absent where there is none.
    A sign-in's answer carries it too.
  - `POST /api/v1/log/alerts/{id}/settle` settles it; no new route.
  - Setting a factor up, in My profile or at the sign-in, settles the user's
    open ones, by a `settled` line naming the user.
- **UI:**
  `signin/FactorReset.tsx` (new), in a slot `#factor-reset-slot` of
  `index.html` above the failed sign-ins, built from the same notice as theirs:
  "Your second factor was reset", a line per reset,
  "By <name> on <time>" or "On the server's command line, <time>", each with
  **Dismiss**, which settles it; and the sentence "If you did not ask for it,
  tell whoever manages the users."
  The failed sign-ins' notice shares its line, its settle and its focus
  (`signin/failed.ts`).
  The log names the line (`log/kinds.ts`, `log/text.ts`).
- **Translations** (six languages):
  `factorReset.title`, `factorReset.by`, `factorReset.box`,
  `factorReset.hint`, `factorReset.dismiss`, `log.kind.second_factor_reset`,
  `log.sum.factorReset`.
- **Tests:**
  `internal/server`: after a reset the next sign-in and `/me` carry it;
  it is an open alert for `users` and `audit`, dismissed by the user once for
  everyone; another user without those rights neither sees nor settles it;
  a new factor settles it, set up in My profile and at the sign-in;
  `cmd/massimo/user_test.go`: the box's reset writes the line.
  `test_second_factor.py`: the notice after a reset, dismissed, gone after a
  reload; at 390 px in six languages.
- **Documents:**
  `docs/api-v1.md` (`/api/v1/me`, the log's kinds and alerts,
  "The second factor"), the OpenAPI file, `api.d.ts`,
  `docs/ui.md` (the notices at the top), `README.md` (the `user totp` command).
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-second-factor-profile.md` amended:
  "- My profile turns a second factor on with a QR code, and Users resets it,
  which the user is told by push and by a notice they dismiss."
- **Commit:**
  `feat(api): A user is told that their second factor was reset`
- **Verification:**
  the local gate, with `test_second_factor.py` and `test_failed_sign_ins.py`;
  `TestSettleRulesKnowTheirKinds`, `TestLogKinds`, `TestOpenAPICoversRoutes`;
  screenshots at 390 and 1100 px.

### Block 12: MissingFactor

- **Goal:**
  a signed-in user whose role requires a second factor and who has none sees a
  warning in the header's pill and an entry at the top of every page,
  each opening the setup; both go once the factor is on (D92-C).
- **API:**
  no change: `me.user` says it all.
- **UI:**
  - `shared/me.ts`: `factorMissingOf(me)`, the rule of My profile's notice
    (a regular user, `second_factor_required`, no `second_factor`,
    `has_password`), used by all three.
    A user with providers only is not asked: no password sign-in of theirs asks
    for a factor (D23-A).
  - `header/Pile.tsx`: an entry before the Cubes', the user's name its title,
    with one item, `kind: "factor"`, tone `warn`,
    "Set up your second factor", whose `action` opens the setup.
    The pill then shows its icon in amber, and not the green check;
    its words name it, with no Cube too (`KINDS` in `model/cube.tsx`).
    The Cube choice's icons stay the Cubes'.
  - The icon (D95-A): a sign `factor` of `ICON_CHOICES` (`components.js`),
    three drawings in `index.html`, each a still part and the part that blinks
    as its mark; the setting `iconFactor` (`keys`, `shield`, `phone`), kept as
    `iconRadio` is, chosen in `prefs/Appearance.tsx` beside its preview;
    `style.css` stops its blinking under `prefers-reduced-motion`.
  - `signin/FactorMissing.tsx` (new), in a slot `#factor-missing-slot` of
    `index.html` under the failed sign-ins:
    "Your role requires a second factor, and you have none." with the button
    **Set it up**. It has no Hide.
  - Opening the setup: `#profile?factor` (`profile/index.tsx`,
    `readCardAddress`; `profile/store.ts`, `askFactor`) shows My profile with
    the Second factor fold open and starts **Turn on**,
    the password asked where D78-B asks;
    cancelled there, the fold stays open with its button.
  - Both follow `me`, which is read again after the factor is turned on
    (`factorChanged`).
- **Translations** (six languages):
  `problem.factor`, `factor.setUp` (the pill's item), `factor.missing`,
  `factor.setUpNow`, `appearance.iconFactor`, `appearance.iconFactorKeys`,
  `appearance.iconFactorShield`, `appearance.iconFactorPhone`,
  `help.iconFactor`.
- **Tests:**
  `test_second_factor.py`: a session running when the role starts to require a
  factor shows the pill's item and the entry; each opens the setup;
  both gone once it is on, and back after it is turned off;
  neither for a user whose role requires none, for one with a factor or for one
  with providers only; the entry and the pill at 390 px in six languages;
  each of the three icons in the pill and its choice under Appearance,
  one part blinking, none under reduced motion;
  the guard's regions; `test_header.py` still green.
- **Documents:**
  `docs/ui.md` (Header, "The pile"; the notices at the top; My profile and its
  `#profile?factor`; Appearance; the sign-in's sentence that a running session
  stays).
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-second-factor-roles-page.md` amended:
  "- Roles has the switch that requires a second factor; whoever lacks a
  required one is warned and led to set it up, and Users says who lacks it."
- **Commit:**
  `feat(ui): A user who lacks a required second factor is led to set it up`
- **Verification:**
  the local gate, with `test_second_factor.py`, `test_header.py`,
  `test_header_updates.py` and `test_parts_guard.py`;
  screenshots at 390 and 1100 px;
  CI's whole run green on the pull request.

## Proposed commit message

The plan: `chore(aps): +SecondFactor v1.8`

Block 1:

```text
feat(store): A user's second factor, its recovery codes and a role's flag

AP SecondFactor v1.1, Block 1, SecondFactor D25, D61, D65-B, D74-A and
D75-C: the store had no place for a second factor. Migration 0201 adds a
user's factor, its secret and the key of its recovery codes sealed under
opaque.key with the row's uuid as additional data, the last step used
and the count of wrong codes; ten single-use recovery codes, kept as
HMAC-SHA-256; a role's flag that requires a factor; and a token's mark
that it passed one, which a key's session takes from its key. It raises
min_reader, so that no older binary signs a user in with the password
alone. Nothing reads them yet.

Key changes:
- internal/store/migrations/0201_second_factor.sql and its down part
- internal/store/factors.go (new): the factor, the step used once, the
  recovery codes
- internal/store/restore.go: the tables' scope and the sealed columns
- internal/store/roles.go, tokens.go, bootstrap.go, users.go: the
  role's flag, the token's mark
- docs/store.md: the schema, the migration, "The second factor"

Assisted-by: claude-code:claude-sonnet-5-5
```

## Change History

- v1.0 (2026-11-24): first revision.
- v1.1 (2026-12-10): the owner's D73-A, D74-A, D75-C (30 in a row, in place
  of A's 100), D76-A, D77-A, D78-B, D79-A, D80-A and D81-A, run by `EXEC++`;
  Block 9, the common-password check under `fips140=only`, built first;
  D65-B and the other amendments decided in the writing;
  the Analysis and the blocks brought to main as it stands
  (migration 0201, AP KeyLife's asks, restore by scope);
  folds in "NOTE SecondFactor v1.0: next version".
- v1.2 (2026-12-10): Block 1 as built and its review:
  D61 and D68 amended, D83-A and D84-A decided in the writing,
  the factor named by its uuid and `RekeyToken`'s mark in Blocks 1, 3 and 5,
  "reset only" for a lost secret in Blocks 3 and 6.
- v1.3 (2026-12-10): D83-A and D84-A confirmed by the owner;
  D85-A, with "(if enabled)" in the FIPS notice;
  D86-A, built as recommended in Block 4.
- v1.4 (2026-12-10): D90-A from the security review of Blocks 4 and 5,
  built as recommended in Block 4.
- v1.5 (2026-12-10): D87-A, D89-A and D90-A went to main as built with
  #643 and #644; D88-A and D91-A, built as recommended in Block 7,
  the owner's answer pending.
- v1.6 (2026-12-10): D92-A, built as recommended in Block 8,
  the owner's answer pending; Users' badge named in Block 8.
- v1.7 (2026-12-11): the owner's answers: D87-A, D89-A and D91-A confirmed;
  D88-C, a notice at the next sign-in after a reset; D90-C, no code of its own
  to turn the factor off or renew its recovery codes; D92-C, a warning and an
  entry that open the setup; Blocks 10 to 12 added, for one pull request;
  D93 and D94 asked.
- v1.8 (2026-12-11): the owner's answers: D93-A; D94-C, a reset is a warning of
  the log, an open alert handled as a failed sign-in is, settled by Dismiss or
  by a new factor, in place of v1.7's table and its migration 0202, Block 11
  rewritten; D95-A, the pill's icon for a missing factor, chosen under
  Appearance, in Block 12.
