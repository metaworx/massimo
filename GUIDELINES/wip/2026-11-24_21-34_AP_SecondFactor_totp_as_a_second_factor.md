# AP SecondFactor v1.24: TOTP as a second factor

## TL;DR

A password sign-in asks for a code from an authenticator app before it gives a
session, for a user who turned it on; which users need one now follows from
their capabilities, and a one-time code (OTP) secures setting one up and takes
the place of a password that a new user or a reset does not have.

- built (1 to 12): store, codes, second step, enrolment, recovery codes, key
  rule, reset and its notice, warning and icon
- requirement: per role → per capability; without a second factor in the
  session only the marked capabilities are off, with an error of its own
- OTP: one a user, once, 7 days, spent only when what it serves succeeds
- password sign-in goes through, except after a 2FA reset (password and OTP)
- new user, password reset: OTP instead of password, then create a password or
  take a new OTP; a manager may still set a password
- one field for the app's code, a recovery code and an OTP
- provider sign-in: through, unless the user switched "ask 2FA" on
- you can only add to a role the capabilities you currently have yourself;
  an unlocked session may make API keys
- error codes `second_…` → `2fa_…`
- build order: 13, 14, 21, 23, 22, 25, 24, 15 to 20
- no release from #660's merge until Block 20, which waits for AP Dropdowns
- sign-in with an OTP in place of a password: marked capabilities off until
  the new OTP is entered or 2FA set up (D113-C); an **OTP** tab on the sign-in
  card, and **Forgot password?** (D114-C)
- a user who signs in only through a provider, needs a factor and has none
  shows the red icon in Users (D120-A); a manager's panel keeps its button
  for a one-time code instead of a password (D121-A)
- the password asked again becomes a window that slides, 5 minutes idle,
  30 from the entry (Block 30); whoever may set a user's password may also
  reset and prepare their second factor (Block 31); only `audit` settles a
  reset's finding, never who made it unless an owner, and My profile keeps a
  line of the last reset (Block 32)
- the sign-in log says when a sign-in waits for its second step and how the
  factor passed (Block 33, D130-A taken: a new kind `login_pending`,
  and `second` on `login`)
- D124 to D129 and D130-A confirmed by the owner (v1.23); Block 33 ships in
  0.19, built once the owner says `EXEC`
- open: the sign-in card's request for a one-time code has no roadmap place
  yet (recommended: carry it to the roadmap); the plan retires once Block 33 is
  merged, on the owner's word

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
13. CapabilityMark: capabilities need a second factor, in place of the role's
    flag; a session without one has them off (store, API; migration 0202)
14. SetupCode: the one-time code (OTP), who makes it, the reset that gives one
    (store, API, command line)
15. AffectedUsers: a change that makes users need a factor names them first
    (API)
16. FreshCode: turning off and new recovery codes take a code of the last five
    minutes (API, My profile)
17. SharedParts: the badge's tooltip and icon form, the column of switches
18. SetupDialog: one dialog to set up or take a code, the sign-in's steps,
    the warning that unlocks
19. SecondBadges: the badges in Users, Roles and the lists of capabilities
20. ManageCodes (waits for AP Dropdowns, Block 3): the "needs 2FA" column,
    the confirmations naming who is affected, codes and resets in Users
21. CodeSignIn (built after 14): the sign-in's steps after a reset and at a
    first sign-in
22. CodeUnlock (built after 23): unlocking a session, and who needs a code to
    set a factor up
23. CodePassword (built after 21): a new user and a password reset get a code
    in place of a password
24. ProviderFactor (built after 25): a user can have the provider sign-in ask
    the second factor
25. GrantOwn (built after 22): you can only add to a role, or give an
    integration, the capabilities you currently have yourself
26. CodeLimited (after 20): after a sign-in with an OTP in place of a
    password, the marked capabilities are off until the new OTP or 2FA
27. CodeTab (after 26): the sign-in card's OTP tab and "Forgot password?"
28. ProviderBadge (after 19): the user list says who has an account at a
    provider, so that Users shows the red icon for such a user (D120-A)
29. Dropped at v1.19, before any of it was built; the number stays, empty
30. PasswordWindow (after 20): the password asked again slides, 5 minutes
    idle, at most 30 from its entry (Dropdowns.D49-A)
31. ResetRights (after 30): whoever may set a user's password may reset and
    prepare their second factor (Dropdowns.D57-C)
32. ResetSettle (after 31): only `audit` settles a reset's finding, not who
    made it unless an owner (a setting), the user's notice only hides, and My
    profile says when the last reset was (Dropdowns.D59-A, D122, D123)
33. SignInLog (after 32): a sign-in that waits for its second step is a line of
    the log,
    and the line of the sign-in that ends says how the factor passed (D130-A,
    ships in 0.19)

## Discussion

### Decided at v1.23

The owner, 2026-12-17 and 2026-12-20, nothing built by this revision.

- **D124-A, D125-A, D126-A, D127-A, D128-A and D129-A are confirmed**
  (2026-12-17).
  They were built in #766 as recommended; the wording "for the owner to
  confirm" below and in "Decided at v1.20" and "Asked at v1.21" is read as
  confirmed.
- **D130-A is taken** (2026-12-17): the new kind `login_pending`, and `second`
  on `login`.
  Block 33 is the plan's to build once the owner says `EXEC`.
- **Release** (the owner, 2026-12-20, "as recommended"): Block 33 ships in
  0.19.
  0.19 is the first release with the second factor, and a pending step that
  reads as a finished login is a gap in the audit trail from the first day;
  the block needs no migration and is small.
  AP AlertsStored, a plan of its own, ships in 0.20.
- **Still open, for the retirement:** the owner's idea to request a one-time
  code from the sign-in screen has no place on the roadmap yet (recommended:
  carry it to the roadmap).
  The plan retires once Block 33 is merged and the owner says so.
- No block is renumbered; the next free decision number is D131.

### Asked at v1.22

The owner, 2026-12-17, after the merge of #766 (Blocks 30 to 32), answered the
open points of the evaluation that followed it, and asked for a log fix.

- **Answered, nothing to build:**
  - the French, Italian, Dutch and Polish texts stay as the machines wrote them;
    "machine translations accepted" is no open point any more (the language note
    of each file stays, as `i18n.machineNote` says);
  - the TOTP was tried by the owner against a live machine; no run of the
    sign-in against a test machine is asked for;
  - a user who only ever signs in with a one-time code is fine by design: a
    code lasts 7 days and is spent once, a new one is made at each sign-in, so
    a user who signs in at least weekly keeps the chain going, and a lapse
    needs a manager's new code (D102-A).
- **D130.
  A sign-in that stops at a second step writes nothing,
  and the one that ends does not say how the factor passed.**
  The owner's words: "a login waiting for 2FA should say so and its 2FA success
  should be logged as well."
  What the code does (read on `origin/main` of 2026-12-17,
  "merge(UiCleanup/ Block-9):
  Every icon-only button shows its name in a tooltip (#778)"):
  `logSignIn` (`systemlog.go`) writes the audit-only line `login`,
  with `{user, remote}`,
  only in `openSessionFrom` (`login_api.go`) where a session is made,
  and that includes the end of a second step,
  since `loginSecond` ends in `openSessionFrom`.
  A password that is right but gets a pending step instead of a session
  (`askSecond`, `askSetup`, `askOneTimeCode`,
  all through `holdSecond`) writes no line of the log;
  the request's own audit row (`endAudit`, action `login`,
  result ok) is the only trace, and it reads like a finished sign-in.
  `givePasswordProof` writes no sign-in line either, which is right: a proof
  is not a sign-in.
  A wrong code is already a `login_failed` with its `step` (`logWrongCode`).
  - **A (recommended, taken at v1.23).**
    A new kind `login_pending`, at `info`, audit-only: `{user, remote, step}`,
    `step` being what is asked: `code`,
    `setup_code` (the one-time code after a reset),
    `setup` or `password` (a new password after a code in place of the old one);
    and the `login` line gains `second`, how the factor passed: `code`,
    `recovery`, `setup` or `skip`.
    A kind of its own can be found and filtered by itself in the log's kind
    choice,
    and a sign-in that never finishes is then a `login_pending` with no `login`
    after it for the same user, which the owner can read off the log.
  - B, not chosen: one kind `login` with `step` and `second` fields only.
    It adds no kind, but a sign-in that waits and one that ends are one kind in
    the filter,
    and the log page has to open every `login` line to tell them apart.
  - Common to both: no code, secret or password is in any line;
    a `login_pending` is no alert and counts nothing in the lockout;
    the owner's own reading is the log page's text,
    which says "signed in from {remote}, with the app's code" (Block 33).
- **Later, not part of Block 33:**
  the owner's idea to ask for a one-time code from the sign-in card (D114's
  note, v1.17) is still "later, not built",
  and where it goes on the roadmap is not decided.
  The alert list reads only the newest thousand warnings and errors and the
  newest thousand lines of each settling kind (`alertScan`, `settleScan` in
  `logalerts.go`), so that a flood of warnings can push an older open alert,
  such as a reset of a second factor, out of the list; that is taken up by the
  plan "AP AlertsStored" (the open or settled state kept on the log's row), not
  by this one.
- **D124 to D129 stay as v1.20 and v1.21 wrote them:**
  built as recommended;
  the owner confirmed them on 2026-12-17 (v1.23).

### Asked at v1.21

A review of Blocks 30 to 32 (Opus), 2026-12-15.

- **D129.**
  Does the line about the last reset (D123-A, `last_factor_reset`) stay until
  an auditor settles the finding?
  - **A, yes** (recommended, built): the line stays until a holder of `audit`
    settles the finding, not until the user's next factor.
    An impersonator who sets a factor up instead of skipping would else make
    the line go before the real user sees it.
    The notice at the top of the page (`factor_resets`) still ends with the
    user's next factor.
    After the settle the line goes: it is read from the log (D127-A).
  - B: as v1.20 built it, the line stops at the user's own factor.
  The owner confirmed A on 2026-12-17 (v1.23).
- **Found in the review and fixed in Block 32, no decision:** whoever made a
  reset could settle it by signing in as the user it names, or as any other
  holder of `audit` their role outranks, since the rule only compared the
  settler with the maker.
  Now the user the line names never settles it, and nor does a user whose role
  the maker's outranks (the rank rule, as for setting a password); an owner
  settles what a non-owner made, and an owner their own reset, but not one made
  on them.
  So a non-owner's finding is settled by an owner or by a holder of `audit`
  the maker cannot reach.
- **Smaller:** only a session that is not limited, or no user, is an owner for
  `auth.reset_settle_by_other`; `/me` reads the resets for a user signed in
  themself alone; a passed ask renews the password window even where its
  handler then fails, which is left as it is.

### Decided at v1.20

The owner, 2026-12-15, run by `PLAN++`, with the three decisions AP Dropdowns
handed over (cited as Dropdowns.D49-A, Dropdowns.D57-C and Dropdowns.D59-A),
his additions to them, and the two gates D122 and D123, taken as recommended.
Blocks 30 to 32 are one pull request into main, after #660.

- **Dropdowns.D49-A, inherited: the password asked again is a window that
  slides** (Block 30).
  It was 5 minutes fixed from the entry of a password (`asks.go`,
  `passwordMarks`: a passed ask did not renew it); it becomes 5 minutes idle,
  renewed by every ask that passed, and ends at the latest 30 minutes after the
  password was entered (D124-A).
  A one-time code's freshness stays fixed (`second_fresh.go`, `codeMarks`,
  D90-D's "a code entered in the last 5 minutes").
- **Dropdowns.D57-C, inherited: whoever may set a user's password may also
  Reset 2FA and Prepare 2FA for that user** (Block 31): `users`, `passwords`,
  or `guests` for a guest it reaches, each held to the rank rule
  (`maySetPassword`).
  `mayReset` was `users` alone (D79-A); what else D79-A asks stays: a signed-in
  session that is not limited, never an API key used directly, a key switched
  to manage users, the settings file's key, an integration's call or an open
  server (Dropdowns.D61-A).
  Key only stays `users`' alone (Dropdowns.D56-D): `mayKeyOnly` called
  `mayReset` for a user with a factor and would have widened with it, so it
  asks `users` first.
- **Dropdowns.D59-A, inherited, and what it replaces of D94-C: only a holder of
  `audit` settles a `second_factor_reset` finding** (Block 32).
  Not the user of that name, not `users`, not `guests`, and the user's own
  setting up of a new factor no longer settles it, which D94-C and D94's "also
  gets settled by adding a new 2FA" said: an impersonator who resets a factor
  receives the setup code, enrols a new factor, and the warning would settle
  itself.
  A failed sign-in's rules are not touched (AP FailedSignIns, D11-A).
- **The owner's additions to D59-A:**
  - whoever did the reset may not settle it, an owner excepted, who may settle
    their own; a reset from the command line (`via: cli`) is settled by any
    holder of `audit`; an owner can always settle, so there is no exception
    for "no other holder of `audit`";
  - that requirement is a system setting, on by default, which only owners may
    change, either way, each change audited (D125-A);
  - **D122-A.**
    With the setting off, does the person who did the reset still need
    `audit` to settle it?
    A, yes: off only lets people settle their own resets, `audit` is still
    required (recommended, built).
    Not chosen: B, no.
  - the user's own banner about a reset (D94-C, D94-E) stays a notice the user
    can dismiss, and dismissing it settles nothing (D126-A);
  - **D123-A.**
    Does My profile keep a permanent line about the last reset?
    A, yes: "2FA reset on <date> by <name>", or "by an administrator on the
    server" for the command line, which cannot be dismissed, so that the real
    user sees it even where an impersonator closed the banner; kept until the
    user next sets up a factor (D127-A) (recommended, built).
    Not chosen: B, no.
- **Key only writes the finding too** (Dropdowns #746, `logFactorReset` in
  `users_api.go`): it follows the same settle rule, one kind of line, one rule
  (a test holds it).
- **New in the writing, each built as recommended, confirmed by the owner on 2026-12-17 (v1.23):**
  - **D124-A.**
    The window's cap is 30 minutes from the entry of the password
    (Dropdowns.D49-A suggested it), the idle part the 5 minutes the proof has.
    Not chosen: B, no cap; C, 15 minutes.
  - **D125-A.**
    The setting is `auth.reset_settle_by_other`, a switch, on by default, with
    a refusal `setting_owner_only` (403) for anyone but an owner, and a switch
    in System settings that others see but cannot use.
    Not chosen: B, a capability of its own.
  - **D126-A.**
    The banner's Dismiss hides the line on the user's own page, kept as the
    failed sign-ins' Hide is (the preference `factor_resets.hidden`, or the
    browser's storage); the finding stays open for `audit`.
    `factor_resets` of `GET /api/v1/me` lists the resets since the user last
    set a factor up, settled or not.
    Not chosen: B, a table of dismissals, with a migration.
  - **D127-A.**
    The last reset's time and name (`last_factor_reset` of `GET /api/v1/me`)
    are read from the log, as the notice's are, newest first and only those
    after the user's current factor was made; no migration.
    A log that has rolled the line off no longer says it.
    Not chosen: B, a column of the user, with a migration.
  - **D128-A.**
    A holder of `users` or `guests` without `audit` no longer has the finding
    among the open alerts: they cannot settle it, and it is an audit line.
    Not chosen: B, listed to them without a Settle.

### Decided at v1.18

The owner, 2026-12-11, run by `PLAN++`.

- **D120-A. Users shows the red icon for a user who signs in only through a
  provider, needs a factor and has none** (Block 28), and the person's own
  page warns of it in the header's pill and the notice at the top, which it
  already does for a session that has capabilities off.
  The owner: "D120A, and in the page's warning pill".
  The user list gets a field that says the user has an account at a provider.
  Not chosen: B, no icon, since the list could not tell such a user from one
  with keys alone.
- **D121-A. A manager's panel for a user keeps its button, "One-time code
  instead of password", which asks first** (Block 20), as built.
  The owner first chose B, a choice in place of the password field, and then,
  told that A was built: "If D121 is already built as A, then keep it."
  Not chosen: B, the choice with **One-time code** chosen at first.

### Decided at v1.17

The owner, 2026-12-11, after Block 18, run by `PLAN++`.

- **D113-C. After a sign-in with a one-time code in place of the password, the
  marked capabilities stay off until the user enters the new code just shown,
  or sets up 2FA** (Block 26), in place of A as built.
  The owner: "B would require to re-enter the newly received OTP. It does not
  make it safer. But it nags the user and pushes them to actually set up 2FA
  instead."
  A sign-in with the password and a code after a reset of the factor keeps
  every capability.
- **D114-C. The sign-in card has an OTP tab beside API key, with the name and
  the code, and the password tab a button "Forgot password?" that opens it**
  (Block 27), in place of A's link.
  The tab takes only codes that stand for a password, and an unknown name and
  a wrong code are answered the same.
- **D115-A. Switching "ask my second factor at the provider sign-in" off takes
  what turning the factor off takes** (Block 24), as built.

Later, not part of these blocks and not built: the owner, on D114, "at a later
stage we could maybe add an option to request an OTP from that interface by
writing an audit event or something that is settled by creating an OTP for
that user. that would be an easy way to notify an admin."

### Decided at v1.16

The owner, 2026-12-11: "Take D117-A to D119-A".

- **D117-A. The mark of a session made from an API key does not let it set a
  factor up without the one-time code** (Block 22), as built: only a session
  of a sign-in does.
  A marked key and the password would else tie a phone to the account.
  Not chosen: B, as any marked session.
- **D118-A. The grant rule covers switching a disabled role or capability back
  on** (Block 25), as built.
  A role is switched on only by who has every capability it holds.
  A capability is switched on only by an owner, or by who holds it in their
  own role, and never by a limited session.
  An integration's user is enabled again only by who has what that gives it.
  Not chosen: B, enabling held by `roles.disable`, `capabilities`, `users` and
  `integrations` alone.
- **D119-A. A user who signs in only with OTPs answers the password question
  with their current one-time code, and is shown the next one**
  (Blocks 18 and 23).
  A user with a second factor gives its code too, as one with a password does.
  The refusal's `way` is `code`, and `POST /api/v1/me/second-factor` takes
  `proof` for it.
  Not chosen: B, they must set a password first.

### Decided at v1.13

The owner, 2026-12-11, while Block 22 was being built.

- **D108-C. You can only add capabilities to a role that you currently have
  yourself** (Block 25), in place of D108-B.
  The same where a role is created, an integration approved, its maximum
  raised, its other installation accepted, or the integration made active
  again.
  "Currently have" is what the session or key holds now: a limited session
  gives no marked capability, and API keys are judged by what they hold.
  Taking capabilities away, renaming, and leaving a role's capabilities as
  they are stays allowed; an owner who holds everything is not affected.
  The owner: "Yes, add it".
  Why: making users is held by the rank rule, but whoever had `roles` could
  add any capability, their own role included, and then give it to a user of
  their making.
  (The option C that was listed with D108 at v1.10 read: "Yes, with the
  password, as today; only what the session itself has off is refused".
  This is its wording as the owner chose it.)
- **D116-A. A user to whom a manager gave a typed password sets a factor up
  at the first sign-in without a code** (Block 21), as built.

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
- **D23-A** (providers and keys: changed at v1.9 by D100-C and D99-A).
  **What it covers.**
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
- **D26-B** (the flag per role: replaced at v1.9 by D98-C).
  **Each user's choice, and the owner may require it per role:**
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
- **D69-A** (replaced at v1.9 by D98-C).
  **The role's flag** is `roles.second_factor`,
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
- **D90-C** (replaced at v1.9 by D90-D).
  **Turning one's own factor off, and new recovery codes, take what every other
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
- **D92-C** (the setup at the sign-in: changed at v1.9 by D101-C).
  **The setup is forced at the next password sign-in, as D92-A has it,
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

### Decided at v1.9

The owner, 2026-12-11, after Blocks 10 to 12 were built:

- **D98-C.
  A capability is marked as needing a second factor, once for all roles**
  (Block 13).
  The owner: "setting the 2FA requirement on the capability, rather than the
  role would be much better".
  A user whose role holds a marked capability needs a factor, and until they
  have given one only the marked capabilities are off.
  This replaces the flag per role of D26-B, D69-A and Block 8.
- **D99-A.
  Existing API keys keep working in full**;
  an administrator can remove them or give them a new secret.
- **D100-C.
  A sign-in through a provider goes through, and the marked capabilities stay
  off until the user enters the authenticator app's code for that session**,
  led there by a warning.
  A user without a factor gets the warning to set one up.
  Not chosen: A, nothing asked; B, the code required at the sign-in.
- **D101-C.
  No code is asked at the sign-in; the session has the marked capabilities
  off.**
  The owner: "D101-A - but not at sign-in - they'll be logged in with limited
  capabilites though. the OTP can be used to either setup 2FA, or to enable
  all capabilities (in which case a new OTP will be generated and displayed)".
  The setup code either sets a factor up, or unlocks that session; used to
  unlock it is spent, and a new one is made and shown once.
  A reset is the exception (D96-B, below).
- **D102-A.
  The code made in a used one's place is valid for 7 days again.**
  Not chosen: B, it does not expire until used or replaced.
- **D96-B.
  After a reset the user needs a one-time setup code**, which whoever reset
  passes on, valid 7 days; a reset on the command line prints it.
  The owner: "Reset should behave differently, as a user might want to have
  their account secured anyway: the manager gets an OTP to pass on (the command
  line prints it). The user signs in with password and OTP and is then asked
  like a first-time user to set up 2FA straight away or generate a new OTP."
  So after a reset the password alone does not sign in, whether or not any
  capability needs a factor.
  The session signed in with the code has every capability of its role
  (read so, told to the owner, not objected to).
  Not chosen: A, an old recovery code; C, only the password.
- **D103-A.
  A user who takes a new code instead of setting a factor up after a reset
  signs in with the password and that code next time**, and so on until a
  factor is set up.
  Each use spends the code and shows the next;
  each is valid 7 days (D102-A);
  an expired or lost one is replaced by whoever manages the users.
- **A new user** (the owner's design; with a code in place of a password since
  v1.11):
  one whose capabilities need a factor sets it up at the first sign-in without
  a code, or skips by taking a code there, and then gets the warning and sets
  up later with it.
  Whoever manages the users can make a code for any user without a factor, new
  ones included.
  A code behaves the same whoever made it.
- **D97-A, as the owner amended it.
  When a requirement starts to apply to existing users, the confirmation lists
  who is affected**, and whoever manages them makes each one's code in Users
  when ready to hand it over, its 7 days starting then.
  A manager who is affected by their own change gets the same dialog as a new
  or a reset user, in the owner's words: "an affected manager could be shown
  the same dialog as a first-time user or a reset-2fa user: setup 2fa or
  generate OTP".
  The requirement takes effect only once they have picked one, cancel changing
  nothing, and switching a requirement on asks for the password under the five
  minutes' rule (both proposed, not objected to).
  In place of: the manager sets their own factor up first.
- **D90-D.
  Turning one's own factor off, and new recovery codes, also take a code
  entered on that session within the last five minutes.**
  The owner: "Disabling a 2FA also needs a code, unless a code was entered in
  the last 5 minutes".
  "Also": the password is still asked as for every such change (D78-B).
  A password alone or a provider's sign-in is no code.
  This replaces D90-C; D89-A (a wrong code there sends no push) holds again.
- **D94-E.
  The dialog that makes a user set a factor up after a reset shows the reset**:
  who reset, when, and to tell an administrator if they did not ask for it;
  finishing the setup settles it.
  It adds to D94-C, the notice staying.
- **Badges in Users** (the owner's words and the agreed icon):
  **2FA** in green for a user with a factor;
  **OTP** in amber for one with a code made;
  for one who needs a factor and has neither, the second factor's icon, the
  one chosen under Appearance, in red.
  An expired code counts as none.
  "'Each badge gets a tooltip.' -> build that into the badge-component with a
  nullable parameter".
- **Badges for what needs a factor** (the owner):
  "show the 2FA badge both in the role's header (where `default role` and
  `x users` is) AND in the capabilities list (after the capability label)",
  as the second factor's icon with a tooltip.
  A badge shows a state and is no control.
- **The mark is set in a column of "Capabilities for every role"**, headed
  **needs 2FA**, as **only on this device** is in My settings (confirmed with a
  screenshot of that column).
  "consider building a List component with the second column for setting a
  boolean. Or at least a component for the column itself?"
  Block 17 builds the column (the reason is in "For Blocks 13 to 24").
- **The UI builds on AP Dropdowns' confirmations** once its Block 3 is
  merged.

### Amended at v1.10

From a review of v1.9 before anything was built, each finding read against the
code; each the owner's to change:

- **Push and event streams** are judged by the token, not by the user's role
  (Block 13).
- **Turning one's factor off clears the mark of every session**, the calling
  one too; a new phone is set up on the strength of the code just entered
  (Blocks 13 and 16).
  v1.9 kept the calling session's mark.
- **A session has one of two marks**, of a factor or of a setup code
  (Block 13; D109).
- **The reset says which API keys the user has and offers to remove them**,
  never by itself (D99-A; Blocks 14 and 20).
- **Block 14 is split** into 14, 21 and 22.
- **The store's downgrade keeps a requirement**, as a flag of each role that
  held a marked capability (Block 13).

### Asked at v1.10

Answered at v1.11, below.

- **D104. Does a sign-in through a provider ask for the setup code after a
  reset?** (Block 21)
  - **A (recommended).** No: it goes through as D100-C has it, the marked
    capabilities off, and the code locks the password sign-in alone.
    The provider has its own sign-in, which the reset did not touch.
  - **B.** Yes: the session gets nothing until the code is given.
- **D105. A code made for a user who has never signed in: does the first
  sign-in still set a factor up without it?** (Block 21)
  - **A (recommended).** No: a code that exists is needed, as for anyone.
    The password signs in, and the warning takes the code.
    Someone who learns a new user's password alone cannot tie their phone to
    the account.
  - **B.** Yes: the first sign-in is free, the code being for later.
- **D106. A manager affected by their own change takes a code: what has the
  running session then?** (Block 20)
  - **A (recommended).** The marked capabilities off at once, as for a new
    user who takes a code; entering the code unlocks, and shows the next.
    One rule for everybody.
  - **B.** The session keeps everything until it ends.
- **D107. Who may switch a capability's requirement, which binds owners too?**
  (Block 13; the role's flag of the owner was an owner's alone, D69-A)
  - **C (recommended).** On as A. Off takes a session that passed a factor,
    of a user who holds that capability: whoever drops the protection of
    something has proved the factor and may do that thing.
  - **A.** Whoever holds `capabilities`, on and off, from a session that has
    nothing off; each asks the password and is logged.
  - **B.** On as A; off is an owner's alone.
- **D108. May a session that never passed a factor grant a marked
  capability?** (Block 13)
  Whatever it grants reaches API keys, which are never limited:
  a role's set, a role or capability switched on, a user's role, an
  integration's key.
  - **A (recommended).** No: every such grant needs a session that passed a
    factor. A setup code does not count, since what is granted outlasts it.
  - **B.** A session unlocked by a setup code may too.
  - **C.** Yes, with the password, as today; only what the session itself has
    off is refused.
- **D109. May a session unlocked by a setup code make API keys?** (Block 13)
  A key outlives the chain of codes, and a reset too.
  - **A (recommended).** No: the session's mark says whether it came from a
    factor or from a code, and where the user needs a factor, making a key
    takes a factor.
  - **B.** Yes: a code unlocks everything.
- **D110. A new user who signs in only through a provider: do they get the
  free first setup?** (Block 22)
  A provider's sign-in has no step before the session, so the setup comes in
  the session.
  - **A (recommended).** Yes: the first session of such a user is recorded as
    the first, and may set a factor up, or take a code, without one.
  - **B.** No: they always need a code from whoever manages the users.

### Decided at v1.11

The owner, 2026-12-11, while Block 13 was being built.

- **D104-C. A sign-in through a provider goes through, unless the user chose
  that it asks the second factor** (Block 24).
  The owner: "A, unless a user selects to enforce 2FA-login on their
  sign-in-provider (a new setting: `disabled`, while 2FA is off, `off`
  (default) / `on`)".
  On, a provider sign-in asks the second factor as a password sign-in does.
  The setting survives a reset, so that such a sign-in then needs the OTP
  (read so, told to the owner, not objected to).
- **D105-C. A code a manager made is needed only for the marked capabilities
  and to set a factor up**; the password alone signs in to the rest
  (Blocks 21 and 22).
  The owner: "if a user has not yet heard of or received the OTP created by the
  admin after requiring 2FA, they will not be able to use the entire system. so
  if the could still log in to an unpriviledged interface, that would help."
  Two cases need the code to sign in: after a reset of the factor, the password
  and the code; and a new user or a password reset, the code in place of the
  password.
- **A new user, and a password reset by a manager, get a code in place of a
  password** (Block 23).
  The owner: they "would automatically receive an OTP instead of a password for
  their first sign in. then they have to create a password at sign-in - or opt
  to generate a new OTP. if they're also required to set up 2FA, this will be
  asked after the password creation prompt (if the user chose OTP instead of
  creating a password, they can now skip 2FA-setup rather than creating a new
  OTP)".
- **There is only ever one valid code a user.**
  The owner: "there's only ever one valid OTP"; "every OTP is only ever usable
  once (as the name implies) and has max 7 days validity".
  It is spent only once the sign-in or action it serves succeeds, never by an
  attempt abandoned or failed (proposed, accepted with D112-A).
- **D106-A. A manager affected by their own change who takes a code loses the
  marked capabilities at once** (Block 14): "both their current session as well
  as ANY of their active sessions on ANY device".
- **D107-A. Whoever holds `capabilities` switches a requirement, on and off,
  from a session that has nothing off** (Block 13).
  C was recommended.
- **D108-B. Granting a marked capability needs no second factor** (Block 13).
  Nothing beyond the capability that the route asks for, and the password.
- **D109-B. A session unlocked by a code may make API keys** (Block 13).
  The owner: "the OTP's TTL is not the same as session validity. also the
  session outlives the OTP with 30 days".
- **D110-C. A new user who signs in only through a provider sets a factor up
  without a code, as long as none has been made for them** (Block 22).
- **D111-B. A manager can still set a password, or make a code** (Blocks 20
  and 23).
- **D112-A. A user with a factor who signs in with a code after a password
  reset is asked the app's code too**, a recovery code serving
  (Block 23).
  The code is not spent until the sign-in succeeds.
  Who has neither asks the manager to reset the factor too, and the one code
  then signs in alone.
- **Every check of a capability asks whether this session has given a second
  factor** (Block 13).
  The owner: "whenever a capability is checked/required, the test must check if
  the session has a 2FA provided this time otherwise the API must return a
  different error so the client knows to ask for 2FA."
- **One field** takes the app's code, a recovery code and a one-time code:
  asked "OTP and TOTP should use the same OTP-field, right?", yes.
  A one-time code looks as a recovery code does, and the server tells them
  apart (Blocks 21, 22, 16 and 18).
- **`capability_needs_second` is `capability_needs_2fa`**, "to avoid ambiguity
  with the time unit second", and every other error code `second_…` is
  `2fa_…`, those merged on main and in no release too (Block 13).

### Open at v1.11

Each is written into its block as recommended, and is the owner's to change.

- **D116. A user to whom a manager gave a typed password (D111-B), needing a
  factor: what does the first sign-in offer?** (Block 21)
  Not decided; built as A until the owner answers.
  A user created with a one-time code keeps the owner's rule either way.
  - **A.** The owner's stated rule, no code required: set a factor up there, or
    skip by taking a code.
    So the password alone reaches the marked capabilities, and with D108-B a
    limited session that holds `users` and `roles` can create a user with a
    password of its choosing, give its role a marked capability, sign in as it
    and set up its own phone.
  - **B (recommended by the review of v1.11).** No free setup: the session is
    limited, as D105-C has it, and setting up takes a code from a manager.

### Changed at v1.12

From a review of v1.11, each finding read against the code; each the owner's
to change:

- Switching the provider's setting on takes a code of the factor (Block 24).
- A provider's user without a code cannot make one: taking one would let the
  provider sign-in alone unlock everything (Blocks 14, 22 and 18).
- A user's own code is made only where the owner placed it: a skipped first
  sign-in, a code just used, a reset's step, and the change that makes the
  user need a factor (Blocks 14, 15 and 20); never by a route of its own, and
  never one that stands for the password.
- The sign-in with a code alone takes only a code made to stand for the
  password, and its failures never void a code (Blocks 14 and 23).
- A restore expires the codes it brings back (Block 14).

### What stays as it is

- `POST /api/v1/login/key`, the API keys, an integration's key and
  `MASSIMO_API_TOKEN` (D23, D99-A).
  A sign-in through a provider goes through as before (D100-C), unless the
  user chose otherwise (D104-C).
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

### For Blocks 13 to 24

Read on 2026-12-11 on the branch of #660 (Blocks 10 to 12), not yet merged.

- **A capability is checked in one place, but not everything is a capability.**
  `principalFor` (`auth.go`) builds a token's set from `store.Effective`,
  and `principal.has` asks it, includes added (`update` and `reboot` include
  `restart`); `off` keeps a disabled capability from being included.
  Taking the marked ones out there covers the routes and the check at an
  event stream's keep-alive that its caller is still let in (`admittedNow`).
  It does not cover what the stream is sent, nor push:
  `admitPush` (`push_api.go`) asks `principalFor` only for an integration's
  user, and judges anyone else's subscription by the user's role (`holds`),
  not by its token;
  a stream takes `audit` once, as it opens (`events`, `server.go`),
  and its keep-alive reads `holds` again only through an integration
  (`subscriber.bound`, `resume.go`);
  `notifiable` asks the user's role.
  Two checks go by the role's name instead:
  `capOwner` (`allowed`) and the rank rule (`accessOf`, where an owner
  outranks every role, and others compare the roles' stored sets).
  Left as they are, an owner's password alone could still set another owner's
  password and make that user a setup code.
- **Granting is not holding.**
  `postRole` and `putRole` ask the password and never whether the caller
  holds what they add, so that `roles` alone adds any capability to any role,
  one's own too, and the keys of its users have it.
  `approveIntegration`, `acceptInstance` and `putIntegration` (a wider
  maximum, active again) ask the password too, and `checkMaxCaps` only holds
  a maximum within the role `integration`;
  whoever sent the request collects the key (`getIntegrationRequest`).
  `putRoleDisabled`, `putCapability`, a user's role and a user enabled again
  give the same.
- **Which tokens.**
  A session made by a password or a provider has no parent;
  a key's session has `parent_id`; an API key is its own kind.
  D99-A leaves the last two as they are, the app's sign-in by fingerprint
  included.
  `tokens.factor` is already "this token passed a factor";
  `openSessionFrom` sets it after the second step and, today, for a provider's
  session, which D100-C ends.
  `mayGiveKey` reads it, so that a provider's session then makes no key until
  the app's code is entered.
- **Capability refusals are made in several places**, not only at the route:
  `require` (`auth.go`), `authorize`, `rankFail`, `assignFail` and the user
  routes (`users_api.go`), a setting's own capability (`settings_api.go`),
  and the second factor's routes (`second_api.go`).
  Each answers `capability_required` or a sibling of it.
- **An error code may hold no digit today:** `TestErrorCodes` wants
  `^[a-z]+(_[a-z]+)*$` (`codeName`, `errcodes_test.go`), which `2fa_wrong`
  fails.
  Nothing else minds: a Go constant is `code2FAWrong`, a translation key
  `err.2fa_wrong` is a JSON string, the page compares codes as strings, and
  the OpenAPI file names them in text.
- **The integration's role.**
  An integration's user gets no session (`mayOpen`, `noWayIn`) and calls by
  key, also for a linked Massimo user (`actingFor`, which reads
  `store.Effective`, not a session).
  So a mark never touches an integration, and the role `integration` needs no
  refusal of its own: the rule is about sessions.
  Integration users are left out of every list and badge here.
- **What a user holds without a mark** is every capability for an owner, else
  the role's set less those disabled for every role; a disabled role holds
  none.
  "Needs a factor" is: that set, with its includes, has a marked capability.
  It is the server's to compute (`includes` is), so `User.RoleRequiresFactor`
  and `Role.SecondFactor`, read by SQL from `roles.second_factor`, go.
- **Migration 0201 is on main and in no release.**
  A development store may be at 201, so it is not edited:
  0202, 0.19's third, drops `roles.second_factor`, adds two tables and a
  column of `users`.
  It raises `min_reader` to 202, with a down part:
  a binary for 201 would read neither the marks nor a reset's lock on the
  password, and so ask less than this one (D74-A's reason);
  its queries also name the dropped column.
  The switches set per role are not carried over: they exist in no release,
  and turning one into marks would require the factor of other roles too.
  `origin/main` has no 0202.
- **"Never signed in"** is `users.last_login_at` unset, written by every
  session made (`NoteLogin`).
- **A user removed keeps its row** (`DeleteUser` sets `deleted_at`, and
  drops the factor itself), so nothing cascades.
- **A reset** (`DropFactor`) ends sessions and leaves the API keys, and
  neither its answer nor `user totp off` says that there are any.
- **The log and the audit** keep request bodies without `secretFields`
  (`audit.go`), and a list there names the actions whose answers no command row
  keeps; both need the setup code.
- **Lockout:** `wrongCode` counts against name and address, logs
  `login_failed` and pushes; the pending step takes three tries.
- **The badge** (`shared/badge.tsx`) has an optional `title` already;
  a badge of a sign alone has no accessible name.
- **My settings' column** is a grid of two (`.dev-head`, `.dev-row`,
  `.dev-group`, `.dev-cell`, `.dev-colhead`, `.dev-last` in `style.css`),
  drawn by `prefs/rows.tsx` (`DevRow`) and the heads in `Settings.tsx` and
  `Appearance.tsx`.
  Its rows differ: number fields, switches, selects with previews, a group's
  title, a row of buttons.
  "Capabilities for every role" is a grid of switches (`CapsCard`,
  `admin/Roles.tsx`).
- **A column component, not a list component.**
  What the two pages share is the column: its width, its tint, its head with a
  tooltip, its rounded foot, and rows that put anything on the left.
  A list component would have to take every kind of row of My settings as a
  property or a render function, and would still only lay out the column.
  So Block 17 builds the column's parts, and each page draws its own rows.
- **Confirmations** are `Question` and `useAsk` (`shared/question.tsx`).
  AP Dropdowns, Block 3, makes `Question` float from its button;
  that session was told that a read-only list of users goes between its text
  and its buttons.
  `origin/main` has its Block 1 alone (#659) on 2026-12-11,
  so Block 3 is not there yet.

## Implementation Plan

The order is Block 9, then 1 to 8, each block's pull request stacked on the one
before; the merges are the owner's.
Blocks 10 to 12 follow in that order, in one pull request into main.

Blocks 13 to 24 are stacked on #660, built in this order:
13, 14, 21, 23, 22, 25, 24, 15, 16, then 17, 18, 19 and 20.

| Pull request | Blocks | Base | When |
|---|---|---|---|
| 1 | the plan, 13, 14, 21, 23, 22, 25, 24, 15, 16 | #660's branch, main once it is merged | built now |
| 2 | 17 to 19 | pull request 1 | built now |
| 3 | 20 | pull request 2 | built once AP Dropdowns, Block 3, is on main |
| 4 | 30 to 32 | main, after #660 | built at v1.20 |
| 5 | 33 | main, after #766 | built after the owner's EXEC |

Blocks 30 to 32 are pull request 4, built in that order.
Block 33 is pull request 5, alone: it needs Block 32 on main, which #766 merged.

The three are merged together:
after pull request 1 the server asks for a setup code that the page can
neither take nor hand out.
**No release is cut from the merge of #660 until they are merged**:
#660 and what is on main carry the switch per role, which is not to ship.
So the next release waits for AP Dropdowns, Block 3, another session's work,
which pull request 3 needs: for the owner to weigh.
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

### Block 13: CapabilityMark

- [x] **Goal:**
  capabilities are marked as needing a second factor, a session that has given
  none has the marked ones off and is told so by an error of its own, and the
  second factor's error codes begin with `2fa_` (D98-C, D99-A, D100-C,
  D101-C, D107-A, D108-B, D109-B).
- **Words used from here on:**
  - A user **needs** a factor where what their role holds, includes counted,
    has a marked capability.
  - A session is **marked** (`tokens.factor` 1) once it has given a second
    factor: the second step, a first code that stores a factor, the app's, a
    recovery or a one-time code in the session, a sign-in with a one-time code
    (Block 23). A key keeps its maker's mark (D61-A).
    There is one mark, not one for a factor and one for a code.
  - A session is **limited** where it is a session without a parent key, it
    is not marked and its user needs a factor.
    An API key, a key's session, an integration's call, the settings file's
    key, an open server and a server without a store are never limited.
  - **OTP**, or setup code in names of the code, is the one-time code of
    Block 14.
- **Store:**
  - `internal/store/migrations/0202_second_factor_marks.sql`,
    `min_reader: 202`:
    `capabilities_second_factor (capability TEXT PRIMARY KEY, set_at TEXT NOT NULL, set_by INTEGER REFERENCES users (id))`;
    `setup_codes` (Block 14 uses it):
    `user_id INTEGER PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE`,
    `uuid TEXT NOT NULL UNIQUE`, `key TEXT NOT NULL` (sealed),
    `mac TEXT NOT NULL`, `expires_at TEXT NOT NULL`,
    `failures INTEGER NOT NULL DEFAULT 0`,
    `at_sign_in INTEGER NOT NULL DEFAULT 0`,
    `replaces_password INTEGER NOT NULL DEFAULT 0` (Block 23),
    `created_at TEXT NOT NULL`;
    `users.provider_2fa`, an integer defaulting to 0 (Block 24);
    `users.factor_begun`, an integer defaulting to 0, set once a user's first
    code is made or a factor is stored, never cleared, and set by the
    migration for who has a factor (Block 22);
    `ALTER TABLE roles DROP COLUMN second_factor`;
    and `factor = 0` for every session without a parent whose user has no
    factor, or has a provider's identity (`user_identities.provider_id`):
    a build of 201 marked a provider's session without a code, and the row
    does not say which sign-in made it.
  - Its down part must not ask less than 202 did:
    it adds `roles.second_factor` and sets it to 1 for every role, the
    integration's left out, that holds a marked capability or one that
    includes a marked one (the pairs of `includes`, written out), and for the
    owner's where anything is marked;
    it drops `users.provider_2fa`, `users.factor_begun` and the two tables.
    Lost, and said in its head and in `docs/store.md`:
    which capabilities were marked (a role requires the factor in their
    place), the setup codes, so that a user a reset locked to a code signs
    in with the password alone unless their role requires a factor, and a
    user with a code in place of a password cannot sign in until a password
    is set; and who had the provider sign-in ask the factor.
    `store.sql` written again.
  - `roles.go`: `Role.SecondFactor`, `Role.WithoutFactor` and
    `SetRoleSecondFactor` go; `SecondFactorCapabilities` and
    `SetCapabilitySecondFactor`, as the two of disabled capabilities.
    `users.go`: `User.RoleRequiresFactor` goes.
  - `restore.go`: `capabilities_second_factor` and `setup_codes` in the
    users' scope (`scopeTables`);
    `sealedColumns` gets `{table: "setup_codes", column: "key", aad: "uuid"}`.
  - `opensetup.go`: the marked capabilities among what an open server left,
    and in its line (`cmd/massimo/user.go`, `openSetupLine`).
- **Server, what a limited session has:**
  - `auth.go`: `principalFor` takes the marked capabilities out of a limited
    session's set and adds them to `off`, so that nothing includes them;
    `principal.withheld` lists what that took.
  - `auth.go`, `allowed`: a limited session passes no `capOwner` route.
  - `users_api.go`, `accessOf`: for a limited session the caller's side of
    the rank rule is its role's stored set (every capability for the owner)
    less the marked ones, compared with the target role's stored set as today;
    the owner's name outranks nothing.
  - A limited session is refused a reset and making another's code
    (Block 14), with `403 2fa_full_session`.
- **Every refusal for want of the factor says so** (the owner):
  one function, `refuseCapability(p, capability, otherwise)`, makes every
  refusal of a missing capability; where the capability is in `p.withheld` it
  answers `403 capability_needs_2fa` with it, else `otherwise`.
  Through it go `require`, `authorize`, `rankFail`, `assignFail`, the user
  routes' own `capability_required…` refusals (`users_api.go`), a setting's
  capability (`settings_api.go`) and the second factor's routes.
  A refusal by rank that a full session would not get answers it too, with
  the first withheld capability the target role holds;
  a route of the owner's alone answers `403 2fa_full_session`.
  A client takes both as "ask for the second factor".
  What is only left out of a list (the audit's lines, a stream's events) has
  no error: `me.withheld` says it.
- **Push and event streams** follow the token:
  - `push_api.go`, `admitPush`: every subscription's token is judged through
    `principalFor` (`admittedNow`), a regular user's too, in place of
    `holds`, so that a limited session's subscription gets only what the
    session holds.
    `notifiable` stays the question about the user.
  - `server.go`, `events`, and `resume.go`: at each keep-alive every stream,
    not only one through an integration, takes `audit`, `holds` and `told`
    again from the principal it is let in as then, and `sees` asks
    `holdsAll` of every stream.
  - A mark switched, and a session marked or unmarked, nudges the streams
    (`streamNudge`), so that none waits for its keep-alive.
- **Granting:** no check of its own in this block; Block 25 holds it to what
  the caller has (D108-C).
- **Keys:**
  `mayGiveKey` lets a session make a key, or give one a new secret, where its
  user has a factor or needs one, only where the session is marked, by a
  factor or by a one-time code (D109-B).
- **Other changes:**
  - One function, `needsFactor(ctx, role)`, replaces every read of the role's
    flag: `mayGiveKey`, `signIn.needsSetup`, the views.
  - `login_api.go`: `openSessionFrom` marks a session after the second step
    alone, no longer a provider's (D100-C).
  - `second_api.go`: turning one's factor off clears the mark of every
    session of the user, the calling one too; keys keep theirs (D84-A).
- **API:**
  - `PUT /api/v1/capabilities/{key}/second-factor` `{"required": bool}`,
    capability `capabilities`, audit `capability.second_factor`;
    asked for the password both ways (D97-A; `askRoutes`: always).
    On and off alike (D107-A): refused to a limited session
    (`2fa_full_session`).
    `GET /api/v1/capabilities` gives `second_factor` per capability.
  - `PUT /api/v1/roles/{key}/second-factor` goes, with `errcodes`'
    `role_second_owner_only`.
  - A role's view: `second_factor` is derived, true where it needs one;
    `without_second_factor` counts its users with a password or a provider's
    account and no factor.
  - `/api/v1/me`: `capabilities` is what the session holds,
    `withheld` lists what the factor would add, absent where nothing;
    `second_factor_required` of a user's view means that the user needs one.
- **Page**, only so that it builds and works:
  `admin/Roles.tsx`, `sendRoles.ts`: the switch per role (`RoleFactor`) goes.
- **The error codes** are renamed here, in a commit of their own;
  `codeName` (`errcodes_test.go`) is widened to `^[a-z0-9]+(_[a-z0-9]+)*$`.

  | Today | Becomes |
  |---|---|
  | `second_not_started` | `2fa_not_started` |
  | `second_wrong` | `2fa_wrong` |
  | `second_code_needed` | `2fa_code_needed` |
  | `second_code_wrong` | `2fa_code_wrong` |
  | `second_codes_closed` | `2fa_codes_closed` |
  | `second_factor_lost` | `2fa_factor_lost` |
  | `second_on_no_session` | `2fa_on_no_session` |
  | `second_own_only` | `2fa_own_only` |
  | `second_exists` | `2fa_exists` |
  | `second_none` | `2fa_none` |
  | `second_enrol_not_started` | `2fa_enrol_not_started` |
  | `second_reset_session` | `2fa_reset_session` |
  | `second_own_session` | `2fa_own_session` |
  | `second_needed_for_key` | `2fa_needed_for_key` |
  | `capability_needs_second` (new in this block) | `capability_needs_2fa` |
  | `second_full_session` (new in this block) | `2fa_full_session` |

  `role_second_owner_only` goes with the role's route.
  `second_code_used`, which main still has, is not renamed: Block 10 removed
  it, and no block brings it back.
  Each with its Go name (`code2FAWrong`), its `err.` key in the six tables,
  its row in `docs/api-v1.md`, the OpenAPI file and the page's and the tests'
  comparisons.
  Field names, routes and audit actions (`second_factor`, `/second-factor`,
  `"second"`) stay.
- **Tests:**
  store: the migration up, with a marked session of a user without a factor
  and of one with a provider's identity, and `factor_begun`;
  down, each role that held a marked capability or an including one
  requiring the factor, the owner too, the integration's not;
  the marks; the restore's scope and the re-sealed key.
  `internal/server/second_marks_test.go` (new):
  a role with and without a marked capability; the owner;
  `update` marked takes `restart` with it, `restart` marked is not included;
  a disabled capability needs nothing;
  a marked session has everything, one unmarked lacks exactly the marked
  ones, a provider's lacks them too;
  an API key, a key's session and an integration's call have everything;
  every route of a marked capability, walked as a limited session, answers
  `capability_needs_2fa` or `2fa_full_session`, and so does each refusal
  made inside a handler;
  a test of the source finds no `capability_required…` refusal made outside
  `refuseCapability`;
  the rank rule less the marked ones;
  a grant passes from a limited session that holds the route's capability;
  the requirement on and off, refused to a limited session, passing for a
  marked one and an API key;
  a key refused to a limited session, made by a marked one;
  `read` marked: `me`, one's own second factor and signing out still work;
  turning off unmarks every session.
  Push: a limited session's subscription gets nothing of a marked
  capability's kind, and gets it once the session is marked.
  Streams: a regular user's open stream loses the audit's events and a
  marked kind's notifications once the capability is marked, live and on a
  resume, and gets them once the session is marked.
  `test_second_factor.py` and `test_parts_guard.py`: what used the role's
  switch sets the mark by the API.
- **Documents:**
  `docs/api-v1.md` ("Authentication": needing a factor, the marks, limited
  sessions, what takes a factor; Capabilities; Roles; Integrations; Tokens;
  `me`; the event stream; Notifications; the errors; the ask table),
  the OpenAPI file, `api.d.ts`, `docs/store.md` (schema, "Migrations",
  "The second factor", the restore's scopes),
  `docs/app.md` (a provider's session makes no key before the code).
- **Translations:** `err.capability_needs_2fa`, `err.2fa_full_session`, the
  renamed keys, `log.action.capability.second_factor`;
  the role's switch texts go.
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-second-factor-roles.md` rewritten:
  "- A capability can need a second factor: until a session has given one,
  what is marked so is off."
  `claude-second-factor-store.md` amended to say capability, not role.
- **Commits:**
  `feat(api)!: Capabilities need a second factor, in place of a role's flag`,
  `refactor(api)!: The second factor's error codes begin with 2fa_`
- **Verification:**
  the local gate; `go run ./tools/apitypes -check`,
  `TestOpenAPICoversRoutes`, `TestAskTableCoversRoutes`, `TestErrorCodes`,
  `TestRaisingMigrationsHaveDownParts`.

### Block 14: SetupCode

- [x] **Goal:**
  the store keeps one-time codes; whoever manages the users makes them, and a
  reset of a factor gives one (D96-B, D102-A, D106-A).
- **The code:**
  ten characters of base32 (50 bits), shown as `xxxxx-xxxxx`, typed in any
  form, as a recovery code is.
  One a user, in `setup_codes`; a new one replaces it, under a new `uuid`,
  which names that one code.
  Kept as HMAC-SHA-256 under 32 random bytes of the row's own, sealed under
  `opaque.key` with the `uuid` as additional data (D65-B's way), so that a
  copy of `massimo.db` cannot be searched.
  Good for 7 days from when it was made, once; there is never a second one.
  It is spent only when the sign-in or action it serves succeeds.
  Two flags say what the sign-in asks:
  `at_sign_in`, set by a reset of the factor: the password and the code;
  `replaces_password`, for a new user or a password reset (Block 23):
  the code in place of the password.
  A new code keeps both flags of the one it replaces.
  A user with a factor has a code only in place of a password:
  storing a factor clears `at_sign_in` and deletes the row unless
  `replaces_password` is set, and making another kind for such a user is
  refused (`409 2fa_exists`).
  An expired or void code leaves the row, so that the sign-in stays as locked
  as it was until another is made.
- **Store** (`internal/store/setupcodes.go`, new):
  make, read, judge, and **spend by compare-and-swap**: spending, and
  replacing a used one, name the `uuid` that was judged and change nothing
  where the row has another or is gone.
  `ResetFactor` drops the factor, ends the sessions and makes the code with
  `at_sign_in`, in one transaction.
  `SetFactor` deletes the row, or keeps it for `replaces_password`.
  `DeleteUser` deletes it explicitly, as it drops the factor, since the
  user's row stays.
  Making a code and `SetFactor` set `users.factor_begun`.
  A restore (`restore.go`) sets the expiry of every code it brings back to
  now, so that a code spent or replaced since the backup does not work again;
  its flags stay, and a manager makes a new one.
- **Guessing:**
  a wrong code counts against the name and the address in the lockout, writes
  `login_failed` with `"step": "setup_code"` and pushes to the user as a wrong
  authenticator code does;
  after 30 wrong in a row on one code (D75-C's number) the code is void.
  Not at `POST /api/v1/login/code` (Block 23), which anyone can call: its
  failures count in the lockout alone, against name and address, so that
  nobody voids from outside the code of a user without a password.
  Judged under `factorMu`.
  One refusal for wrong, expired, void and none
  (`403 2fa_setup_code_wrong`), so that it tells nothing about the user.
- **Who may make one:**

  | Whose | Who |
  |---|---|
  | another user's | a signed-in session, not limited, with `users`, which outranks the user, asked for the password; never an API key used directly, an integration or an open server (as a reset, D79-A) |
  | one's own | only inside the change that answered `2fa_choose_first` (Block 15), which unmarks every session of theirs (D106-A) |
  | inside a sign-in | the first sign-in's step, and the step after a reset's code (Block 21); the password's step (Block 23) |
  | when used to unlock | the server, as the next one (Block 22) |
  | on the server | `massimo user totp <name> code`, and `off` |

  A limited session cannot make its own, or the password alone would unlock,
  and no route makes one's own: the code's route refuses the caller's name
  (`403 2fa_code_not_own`).
- **Never in clear** but in the one answer that makes it:
  `setup_code` joins `secretFields`;
  the actions whose answers hold one keep no command row;
  no log line, audit row, event or push carries it.
- **API:**
  - `DELETE …/second-factor` of another's user is the reset
    (`ResetFactor`), and answers
    `{"setup_code", "setup_code_expires_at"}`.
    The user's API keys stay (D99-A);
    with `?revoke_keys=1` they are revoked too, their heirs with them, as a
    revoke in Users does, the settings file's key excepted;
    the answer's `revoked` lists them, each a row of the audit.
    `GET …/users/{name}/tokens` already lists them for the question before.
  - `POST /api/v1/users/{name}/second-factor/code` makes one as the table
    says and answers the same; audit `second_factor.code`, a line at `info`
    with the user and who made it, and a push to the user.
  - A user's view has `setup_code_expires_at`, absent where no good code, and
    `setup_code_at_sign_in`.
- **Command line** (`cmd/massimo/user.go`, `userUsage`):
  `user totp <name> off [-revoke-keys]` resets and prints the code and its
  end, then the user's API keys (id, label, last use), saying that they still
  work and how to remove them; with `-revoke-keys` it removes them.
  `user totp <name> code` makes a new code for a user without a factor, for a
  lost or expired one, and for the only owner.
  Both audited, `off` writing the reset's line as today.
  `user list` shows `code` in the column of the second factor.
- **Tests:**
  `internal/store/setupcodes_test.go` (new): sealed and unreadable with
  another `opaque.key`, once, expired, replaced, a spend naming a replaced
  one changing nothing, both flags kept by a new one, void after 30, gone
  with a factor unless it stands for the password, gone with a user removed,
  restored as expired.
  `internal/server/setupcode_test.go` (new): each row of the table, by rank
  (an owner's code by an owner alone), by a limited session, an API key, an
  integration; one's own refused by the route; the reset's answer, with and
  without the keys revoked.
  `cmd/massimo/user_test.go`: `off` prints the code and the keys,
  `-revoke-keys`, `code`, `list`.
- **Documents:**
  `docs/api-v1.md` ("The second factor", errors, the ask table), the OpenAPI
  file, `api.d.ts`, `docs/store.md` ("The second factor", "The lockout"),
  `README.md` (the `user totp` commands).
- **Translations:** the new errors, `log.action.second_factor.code`, the push
  event.
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-second-factor-setup-code.md`:
  "- A one-time setup code, valid 7 days, sets a second factor up or unlocks a
  session; resetting a user's factor gives one, which the user then needs to
  sign in (`massimo user totp <name> off|code`)."
- **Commits:**
  `feat(api): A reset gives a one-time setup code`,
  `feat(cli): massimo user totp gives a setup code and lists the user's keys`
- **Verification:**
  the local gate; the route and error tests of Block 13.

### Block 21: CodeSignIn

Built after Block 14.

- [x] **Goal:**
  after a reset of the factor the password signs in only with the one-time
  code, a first sign-in sets a factor up or takes a code for later, and one
  field takes any code (D96-B, D103-A, D94-E, D105-C).
- **The sign-in** (`second_api.go`, `login_api.go`), by password:

  | The user | The password gives |
  |---|---|
  | has a factor | the step that asks its code, as today |
  | no factor, `at_sign_in` | `{"second": "setup_code", "pending", "expires_at"}` |
  | no factor, needs one, never signed in, no code made (D116-A) | the step `"enrol"` |
  | anything else, a user whose code a manager made included | a session, limited where the user needs a factor (D101-C, D105-C) |

- **D116 is this one row**, asked through one function,
  `freeFirstSetup(user)`.
  Under B the function and the row go, such a user falls into the last row,
  and nothing else changes: Block 23's steps do not ask it.
- **One field:** `POST /api/v1/login/second` takes `{"pending", "code"}` for
  every step.
  `recovery` stays accepted as another name of it until Block 18 takes the
  page's second field away, so that the page's sign-in by a recovery code and
  its test go on working in pull request 1.
  The server reads what was typed by the step and its form:
  six digits are the app's code;
  ten characters of base32 are a recovery code where the user has a factor,
  and the one-time code where the step waits for that.
  A wrong one is counted once.
- **The steps:**
  - to a `setup_code` step, the one-time code: right, the same pending step
    becomes an `enrol` step, **keeping the code's `uuid`**, and answers its
    secret, with `reset: {"time", "by"}` of the newest open reset, `by` absent
    for the command line (D94-E).
    Nothing is spent yet. The step takes three tries (D63-A).
  - to an `enrol` step, `{"pending", "code", "end_others"}`: the factor is
    stored and the one-time code spent; the session is marked.
  - to an `enrol` step, `{"pending", "skip": true}`: a new code is made in
    the used one's place, and the answer is a session with `setup_code` and
    `setup_code_expires_at`.
    Where the step was opened by a code, the session is marked, so that it
    has everything (D96-B); on a first sign-in by password it is limited.
- **One code, one session:**
  `skip` and the first code spend the step's code by compare-and-swap under
  `factorMu`, in the transaction that stores the factor or the next code.
  Of several pending steps opened with one code, the first to finish gets a
  session; the others are ended (`2fa_setup_code_wrong`) and get nothing.
  A step abandoned or failed spends nothing.
- A sign-in by a key asks none of this (D99-A), nor one through a provider
  unless the user chose it (Block 24).
  The password asked again (`purpose: proof`) asks no one-time code and sets
  nothing up (D92-A).
- **Tests:**
  `internal/server/setupcode_signin_test.go` (new): each row; the steps and
  `skip`; the app's code and a recovery code in the one field, and a recovery
  code as `recovery`; a step abandoned, the code still good; the next code after a skip, which the next
  sign-in wants; the lockout and the three tries; two pending steps with one
  code, finished at once, one session; a code replaced while a step waits;
  and one test that walks reset, sign-in and skip, then reads the log, the
  audit, the command rows and the events for every code it got, finding none.
- **Documents:**
  `docs/api-v1.md` ("The second step", "Setting a factor up at the
  sign-in", errors), the OpenAPI file, `api.d.ts`, `docs/store.md`.
- **Translations:** the new errors.
- **CHANGELOG:** with Block 14's.
- **Commit:**
  `feat(api): After a reset the password signs in only with the one-time code`
- **Verification:**
  the local gate.

### Block 23: CodePassword

Built after Block 21.

- [x] **Goal:**
  a new user, and a user whose password a manager resets, sign in once with a
  one-time code in place of a password, and then create one or take a new code
  (D111-B, D112-A, D113-A, D114-A).
- **Making it:**
  - `POST /api/v1/users` takes `"one_time_code": true` in place of a
    password, and answers the code;
    `POST /api/v1/users/{name}/second-factor/code` takes
    `{"replaces_password": true}`.
    Each for whoever may set that user's password, by a signed-in session
    (Block 14's table), asked as setting a password is, and never for
    oneself (`403 2fa_code_not_own`).
  - It removes the password and ends the user's sessions, as a password set by
    another does, in the transaction that stores the code.
    API keys stay.
  - Setting a password, which a manager still can (D111-B), deletes the code,
    or where `at_sign_in` is set only clears `replaces_password`.
  - `massimo user add <name> -code`, `massimo user passwd <name> -code`.
- **The sign-in:** `POST /api/v1/login/code` `{"user", "code"}`, without a
  session.
  It judges only a row with `replaces_password`.
  Any other row, the right code of a reset or one for a setup included, no
  row, a wrong or expired code and no such user are one refusal
  (`2fa_setup_code_wrong`), counted by the lockout alone, never toward the
  code's 30.
  Right, it opens pending steps, each answered by `POST /api/v1/login/second`:
  1. **with a factor** (D112-A): `{"second": "code"}`, the app's code or a
     recovery code;
  2. **the password**: `{"second": "password"}`, answered either by
     `{"pending", "new_code": true}`, the user keeping to one-time codes, or
     by a new password, in these sub-steps (a pending step has no session, so
     `POST …/users/{name}/register` is not for it):
     1. the page checks the typed password as every new one
        (`shared/password.tsx`: length, name, the list of common passwords):
        the only place that can, since the server never sees it;
     2. `{"pending", "request"}`, the OPAQUE registration request; the server
        answers `{"response", "ksf"}` (`OpaqueRegistration` under the
        user's name) and keeps nothing;
     3. `{"pending", "record", "ksf"}`: the record is held in the pending
        step.
     A client that sends `{"pending", "password"}` instead, as
     `PUT …/users/{name}` allows, has it checked by the server
     (`password.Check`, common passwords included) at that sub-step;
  3. **the factor**, where the user has none and needs one, or the code came
     from a reset of it: the `enrol` step with `skip`.
     After `new_code` a skip makes no further code: the one just made serves.
     After a password a skip makes a code for setting the factor up later,
     which after a reset the next sign-in asks beside the password (D103-A).
- **Nothing is spent, stored or changed until the last step:**
  one transaction spends the code by compare-and-swap, stores the password or
  the next code, the factor where one was set up, and makes the session,
  which is marked (D113-A).
  A new code is shown once, with the session's answer.
- A user with neither factor nor recovery code left asks the manager to reset
  the factor too; the code then signs in alone (D112-A).
- A code that stands for the password does not unlock a running session of a
  user with a factor (Block 22).
- **Tests:**
  `internal/server/setupcode_password_test.go` (new): a new user and a reset;
  each step's both answers, the password by record and in clear, a common one
  refused; a reset's code and a setup code refused here; failures leaving the
  code good; one's own refused; with a factor, the code not spent after a
  wrong app code; a step abandoned; two sign-ins with one code, one session;
  the reset of both; the old password refused; a manager's password taking the
  code away; who may make one; the codes in no log.
  `cmd/massimo/user_test.go`: both flags.
- **Documents:**
  `docs/api-v1.md` (a section "Signing in with a one-time code", Users, the
  errors, the ask table), the OpenAPI file, `api.d.ts`, `docs/store.md`,
  `README.md`.
- **Translations:** the new errors.
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-second-factor-code-password.md`:
  "- A new user, or one whose password is reset, can be given a one-time code
  in place of a password, and chooses a password at the first sign-in."
- **Commit:**
  `feat(api): A one-time code stands in for a new or reset password`
- **Verification:**
  the local gate; the route and error tests of Block 13.

### Block 22: CodeUnlock

Built after Block 23.

- [x] **Goal:**
  a running session is unlocked by the app's code, a recovery code or a
  one-time code, and setting a factor up takes a one-time code wherever the
  password alone would not be enough (D100-C, D101-C, D102-A, D105-C,
  D110-C).
- **`POST /api/v1/me/second-factor`** `{"code"}`, a session alone; audit
  `second_factor.session`.
  - For a user with a factor, the app's code or a recovery code, judged
    exactly as at the sign-in, under `factorMu`: the lockout asked first
    (`lockedOut`), a factor closed to codes (`CodesClosed`, D75-C) taking a
    recovery code alone, a lost secret refused (D83-A), `judgeFactor`,
    `wrongCode` on a wrong one (counted, logged, pushed), `recoveryUsed` for
    a recovery code.
  - For a user without one, the one-time code: judged and counted as Block 14
    says, spent by compare-and-swap with the next one made in the same
    transaction, its flags kept, so that two requests with one code unlock one
    session.
    The answer holds the next code and its end (D101-C, D102-A);
    the user is told by push.
  - Right, the session is marked.
- **A password proof given with a factor's code** marks the session that
  redeems it: the code was entered for it.
- **Setting a factor up:**
  `POST /api/v1/users/{name}/second-factor` (start) takes `{"code"}`, the
  one-time code, and needs it (`403 2fa_setup_code_needed`) where the user
  has one made for them or needs a factor, unless
  - the calling session is marked, or has a code of the last five minutes
    (Block 16 adds this), or
  - the user signs in only through a provider, with no password, and no code
    was ever made for them (D110-C): `users.factor_begun` is 0.
    A missing row does not say that, since a row goes when its code is done.
  The rule applies to an API key used directly too, whatever its mark:
  a key and the password must not tie a phone to the account.
  The enrolment keeps the code's `uuid`, and the `PUT` that stores the factor
  spends it by compare-and-swap, refused where another has replaced it.
  A user who needs none and has no code turns one on as today.
- Such a provider's user cannot take a code for later: whoever holds the
  provider sign-in could then unlock everything with it.
  They stay limited, and may set up without a code as long as none has been
  made for them.
- **API:** `me` has `setup_without_code`, absent where false.
- **Tests:**
  `internal/server/second_unlock_test.go` (new): each of the three codes; a
  wrong one counted and logged; the lockout; a factor closed to codes; a lost
  secret; the next code and its use; two unlocks with one code at once;
  a one-time code refused to a user with a factor;
  the start refused without the code, by a limited session and by an API key;
  a marked session passing; a provider's user without a code setting up in a
  first and in a later session, refused once a code was made, also after its
  row went, and getting no code of their own; the proof marking.
- **Documents:**
  `docs/api-v1.md` ("The second factor", `me`, errors), the OpenAPI file,
  `api.d.ts`.
- **Translations:** the new errors, `log.action.second_factor.session`.
- **CHANGELOG:** with Block 14's.
- **Commit:**
  `feat(api): A code unlocks a running session`
- **Verification:**
  the local gate.

### Block 25: GrantOwn

- [x] **Goal:**
  nobody adds to a role, or gives an integration, a capability they do not
  currently have (D108-C).
- **Server:**
  one function: of the capabilities a request adds, the first that the caller
  does not have (`principal.has`, so that what a held capability includes
  counts) is refused, `403 capability_needs_2fa` where the second factor
  would give it, `403 capability_required` otherwise.
  Asked before the password, and again on the row written where the write
  reads it again:
  - `POST /api/v1/roles`: every capability of the new role;
  - `PUT /api/v1/roles/{key}`: those the role does not hold yet;
  - `POST /api/v1/integrations/{uuid}/approve`: the maximum it gets, that of
    the integration it is attached to where none is named;
  - `PUT /api/v1/integrations/{uuid}`: the capabilities added to the maximum,
    and the whole maximum where it is made active again;
  - `POST /api/v1/integrations/{uuid}/accept-instance`: its maximum.
- Not asked: capabilities taken away, a name, an integration disabled or
  refused.
- **Enabling again** (D118, built as A):
  - `PUT /api/v1/roles/{key}/disabled` with `false`: every capability of the
    role, asked again inside the store's write;
  - `PUT /api/v1/capabilities/{key}` with `{"disabled": false}`:
    `403 2fa_full_session` for a limited session, and
    `403 capability_required` for who is no owner and whose role does not
    hold it;
  - `PUT /api/v1/users/{name}` that enables an integration's user again, or
    moves its end later: what its role gives within the integration's maximum,
    since `integrations` reaches such a user with no rule of rank.
- **Tests:**
  `grant_own_test.go`: each route with a capability the caller has, has not,
  and has not for want of the factor; an API key; an owner; taking away and
  renaming a role that holds more than the caller; nothing changed by a
  refusal.
- **Documents:** `docs/api-v1.md` (Roles, Integrations), the OpenAPI file.
- **CHANGELOG:** `CHANGELOG.d/Security/claude-grant-own-capabilities.md`.
- **Commit:**
  `feat(api)!: Only capabilities one has are added to a role or an integration`
- **Verification:** the local gate.

### Block 24: ProviderFactor

Built after Block 22.

- [x] **Goal:**
  a user can have their sign-in through a provider ask the second factor
  (D104-C, D115-A).
- **The setting:** `users.provider_2fa` (0202), off at first, the user's own.
  It can be switched on only with a factor (`2fa_none` without).
  A reset of the factor keeps it; the user's turning their factor off
  switches it off.
- **API:**
  `PUT /api/v1/users/{name}/second-factor/provider`
  `{"required": bool, "code"}`,
  the user's own signed-in session alone (`2fa_own_only`,
  `2fa_own_session`), asked for the password where they have one.
  On takes the app's code or a recovery code in the request, judged as in
  Block 22, and that code is what marks the session.
  Without one (`2fa_code_needed`) or with a wrong one nothing is switched and
  nothing marked.
  Off: a code of the last five minutes (D115-A; Block 16's rule, whose block
  adds the check here).
  The user's view and `me` have `provider_2fa`.
- **The sign-in:** where it is on, the route that trades the provider's
  one-time answer for a session gives a pending step as a password does:
  the factor's code, or after a reset the `setup_code` step and then
  `enrol` or `skip` (Block 21).
  The session is marked.
  Where it is off, the sign-in goes through as before (D100-C).
  A key's sign-in is not touched.
- **Tests:**
  `internal/server/second_provider_test.go` (new): off, through and limited;
  on, the step, a wrong code, the session marked; after a reset the one-time
  code; switching on without a factor, without a code and with a wrong one,
  nothing marked; off without a fresh code; turned off
  with the factor; another user and an API key refused.
- **Documents:**
  `docs/api-v1.md` ("Signing in through a provider", "The second factor"),
  the OpenAPI file, `api.d.ts`, `docs/store.md`, `docs/app.md` (the app's
  provider sign-in meets the step).
- **Translations:** the log's action.
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-second-factor-provider.md`:
  "- A user with a second factor can have it asked at their sign-in through a
  provider too."
- **Commit:**
  `feat(api): A user can have the provider sign-in ask the second factor`
- **Verification:**
  the local gate.

### Block 15: AffectedUsers

- [x] **Goal:**
  a change that makes existing users need a factor says who they are before it
  happens, and a manager among them chooses first (D97-A).
- **Who is affected:**
  regular users, enabled, not past their end, with a password, a one-time
  code in place of one or a provider's account, and no factor, who did not
  need one before the change and do after it.
- **The changes:**
  `PUT /api/v1/capabilities/{key}/second-factor` switched on;
  `PUT /api/v1/capabilities/{key}` enabled again, for a marked one;
  `PUT /api/v1/roles/{key}` adding a marked capability;
  `PUT /api/v1/roles/{key}/disabled` enabled again;
  `PUT /api/v1/users/{name}` with a role that needs one.
  A new user and the command line are not asked.
  A user enabled again, or whose end is moved later, is not listed: they
  needed a factor already, and Users' badge shows that they have none
  (Block 19).
- **API**, one function for the five (`second_affected.go`, new):
  - The caller's own session first: where the caller is among them, with no
    factor and no good setup code, `409 2fa_choose_first`.
    The page shows the dialog, and sends the change again once the caller has
    set a factor up, or with `own_code=1` where they take a code instead:
    the code is made in the transaction of the change, answered with it
    (`setup_code`, `setup_code_expires_at`), and every session of the caller
    is unmarked (D106-A).
    Nothing is changed or made before that, and `own_code` on a change that
    would not answer `2fa_choose_first` is refused (`2fa_code_not_own`).
    An API key used directly is never limited and is not asked this.
  - Then, where anyone else is affected, `409 2fa_affects` with
    `affected`: `[{"name", "display", "never_signed_in", "has_code"}]` of the
    users the caller may see, and `others`, the count of the rest.
  - The same request with `?second_factor=confirmed` makes the change.
  - Both come after the rights' checks and before the password is asked, so
    that nobody types it for a change they then cancel.
  - The line of the change in the log says how many it affected.
- **Tests:**
  `internal/server/second_affected_test.go` (new): each of the five, with
  nobody affected, with others, with the caller; confirmed; `own_code`, and
  it refused where the caller is not affected; the caller with a factor or a
  code passes; names hidden from a caller who may not see them;
  disabled, expired, integration and keys-only users left out.
- **Documents:**
  `docs/api-v1.md` (a section "A change that asks for confirmation", the
  routes, the errors), the OpenAPI file, `api.d.ts`.
- **Translations:** `err.2fa_affects`, `err.2fa_choose_first`.
- **CHANGELOG:**
  none of its own: Block 13's bullet covers it.
- **Commit:**
  `feat(api): A change that makes users need a second factor names them first`
- **Verification:**
  the local gate.

### Block 16: FreshCode

- [x] **Goal:**
  turning one's own factor off, and new recovery codes, take a code entered on
  the session within five minutes (D90-D).
- **Server:**
  `asks.go`: a second set of marks beside the password's, when a code of the
  factor was last entered on a session, kept and forgotten as those are.
  Set by: the second step of a sign-in (code or recovery code), a password
  proof given with a code, when the session redeems it, the first code that
  stores a factor, `current_password` with its `code`, and
  `POST /api/v1/me/second-factor` with the app's or a recovery code.
  Never by a password alone, a provider's sign-in or a one-time code.
  **A new enrolment starts from it:** a session with a fresh code needs no
  setup code to start one (Block 22's rule), so that a user who turned their
  factor off, which took such a code, can set up a new phone, although the
  session's mark is gone.
- **API:**
  `DELETE …/second-factor` of one's own and `POST …/second-factor/recovery`
  take an optional `{"code"}`, the app's or a recovery code in the one field.
  Switching the provider's setting off (Block 24) takes it the same way.
  After the password's ask (`ownChange`), a session without a fresh code and a
  request without one get `403 2fa_code_needed`.
  It is judged as in Block 22 (the lockout, `CodesClosed`, a lost secret,
  `judgeFactor`); a wrong one counts toward the lockout and the factor's
  count and is logged, with no push (D89-A).
  An API key used directly still does neither.
  `/api/v1/me` has `code_until`, as `password_until`.
- **UI:**
  `profile/Factor.tsx`: the confirmation of Turn off and of New recovery codes
  shows the code's field where no fresh code stands (`code_until`, and the
  refusal); `profile/send.ts` sends it.
- **Tests:**
  `second_api_test.go`: fresh from each of the five sources, stale after five
  minutes, none from a password or a provider; the code and the recovery code
  in the body; a wrong one counted.
  After turning off, the session is unmarked and starts an enrolment without
  a setup code within the five minutes, and not after them where the user
  needs a factor.
  `test_second_factor.py`: off right after the sign-in asks nothing, later it
  asks the code.
- **Documents:**
  `docs/api-v1.md` ("Turning it off, and new recovery codes"), the OpenAPI
  file, `api.d.ts`, `docs/ui.md` (My profile).
- **Translations:** `factor.offCode`, and `factor.offText` and
  `factor.renewText` as they are.
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-second-factor-enrol.md` amended:
  "- A user turns a second factor on with the password, and off with the
  password and a code, through `/api/v1/users/{name}/second-factor`."
- **Commit:**
  `feat(api): Turning a second factor off takes a code again`
- **Verification:**
  the local gate, with `test_second_factor.py`.

### Block 17: SharedParts

- [x] **Goal:**
  the two parts the next blocks draw with.
- **UI:**
  - `shared/badge.tsx`: `Badge`'s tooltip, `title`, is `string | null`,
    null or absent for none; a badge whose content is a sign alone takes it
    as its accessible name too (`role="img"`, `aria-label`).
    A badge stays text, never a control.
  - `shared/column.tsx` (new): a column of its own at the right of rows.
    `ColumnHead` (its heading and the heading's tooltip, the cell over the
    column), `ColumnRow` (anything on the left, the cell's content or none;
    `last` rounds the column's foot), `ColumnGroup` (a title's row).
    `cls` adds the caller's classes.
  - `prefs/rows.tsx`: `DevRow` is a `ColumnRow` with its switch;
    `Settings.tsx` and `Appearance.tsx` take the head and the group.
    `style.css`: the `.dev-*` rules become the column's, the page's classes
    kept beside them where a test or `no-sync` uses them.
- **Tests:**
  My settings looks and works as before: `test_preferences.py`,
  `test_icon_choice.py`, `test_parts_guard.py`; screenshots at 390 and
  1100 px compared with before.
- **Documents:** `docs/ui.md` (the table of parts: `Badge`, `Column…`).
- **CHANGELOG:** none: nothing changes for a user.
- **Commit:**
  `refactor(ui): The column of "only on this device" is a shared part`
- **Verification:** the local gate with `make ui-check`.

### Block 18: SetupDialog

- [x] **Goal:**
  one dialog sets a factor up or takes a code, for a new user, a reset user
  and a warned one, and the sign-in card takes the new steps (D94-E, D96-B,
  D100-C, D101-C, D103-A, D104-C, D110-C, D113-A, D114-A).
- **UI:**
  - **One field** for the app's code, a recovery code and a one-time code,
    its label saying which fit; "Use a recovery code" goes, and with it
    `recovery` in `POST /api/v1/login/second` (Block 21's other name), its
    test rewritten.
  - `shared/second.tsx`: `SetupForm` gets the choice: **Set up now** (the
    secret and the first code, then the recovery codes, as today) or
    **Later, with a code** (sends `skip`).
    A reset's step shows over it: "Your second factor was reset by <name> on
    <time>." or "… on the server's command line, <time>.", and "If you did not
    ask for it, tell your administrator."
  - `shared/setupcode.tsx` (new): `NewCode`, a code shown once with its end,
    Copy and "I have kept it" (as `RecoveryCodes`, which the wait holds until
    then).
  - `login.js`, `signin/`: the step `setup_code`: the field, "Ask your
    administrator for a new one if it no longer works", Back.
    A link **Sign in with a one-time code** (name and code), and the step
    `password`: a new password twice, or **Use one-time codes instead**;
    then the setup with its choice, **Skip** where a new code was just taken.
    A provider's sign-in shows the same steps where the server asks them.
  - `signin/Unlock.tsx` (new), a dialog:
    a user with a factor enters the app's code or a recovery code;
    a user without one enters the one-time code and picks **Set up 2FA** or
    **Only this time** (then `NewCode`);
    a user who has none to enter is told to ask the administrator;
    where `me.setup_without_code`, **Set up now** without a field, and
    **Later**, which closes the dialog and makes no code (D110-C).
    After it `me` is read again and the event stream opened again.
  - `shared/me.ts`: `limitedOf(me)` (`withheld` not empty) beside
    `factorMissingOf`.
  - `signin/FactorMissing.tsx`, `header/Pile.tsx`: they show while the session
    is limited or the user needs a factor and has none, a provider's user too:
    "Some of what you may do is off until you give your second factor." with
    **Enter code**, or the missing factor's text with **Set it up**; both open
    the dialog.
  - A `403 capability_needs_2fa`, `2fa_full_session` or `2fa_needed_for_key`
    opens the dialog and sends the request again once it passed (`api()`, as
    the password's ask).
  - `profile/Factor.tsx`: Turn on asks the one-time code where the server
    needs it;
    a switch **Ask it when I sign in through <provider> too**, for a user with
    a provider's account, greyed without a factor, off at first (D104-C);
    switching it on asks the code.
- **Tests:**
  `test_second_factor.py`: a new user sets up, and one skips, is warned,
  unlocks with the code and sees the next; a reset user's three steps with the
  reset shown, set up (the notice gone) and skipped (the next sign-in wants the
  new code); a wrong and an expired code; unlocking by the app's code; a
  provider's session warned; a sign-in with a one-time code, with a password
  created and with a new code kept; the provider's switch, greyed, on, and the
  step it brings; the dialog at 390 px in six languages.
  The kit gets a helper that makes a user with a code, listed in its index.
  `test_header.py`, `test_login.py`, `test_password_ask.py`.
- **Documents:** `docs/ui.md` (the sign-in, the dialog, the warning, the
  pill, My profile).
- **Translations:** six languages, FR, IT, NL and PL machine-translated and
  marked.
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-second-factor-roles-page.md` rewritten (Block 20
  adds to it):
  "- Whoever needs a second factor is led to set it up, or to unlock the
  session with a code."
- **Commit:**
  `feat(ui): One dialog sets a second factor up or takes a code for later`
- **Verification:**
  the local gate with `make ui-check`; screenshots at 390 and 1100 px.

### Block 19: SecondBadges

- [x] **Goal:**
  the page shows who has a second factor, who has a code, who lacks one, and
  what needs one.
- **UI:**
  - `admin/Users.tsx`, in a user's head:
    **2FA**, green, with a factor ("Has a second factor");
    **OTP**, amber, with a good one-time code, beside **2FA** where it stands
    for the password ("Has a one-time code, good until <time>");
    the second factor's icon in red where the user needs a factor, or the
    sign-in wants a code (`setup_code_at_sign_in`), and has neither
    ("Needs a second factor and has none").
    The old two badges go.
    A user of keys alone and an integration's user get none of them.
  - `admin/Roles.tsx`: a role that needs a factor has the icon as a badge in
    its head, beside **default role** and the users' count; in a role's list
    of capabilities, a new role's and "Capabilities for every role" a marked
    capability has it after its label.
    Tooltip "Needs a second factor"; the icon is the Appearance choice
    (`Sign`, kind `factor`).
- **Tests:**
  `test_users.py`: each of the three and none, an expired code;
  `test_second_factor.py`: the role's head and the lists; each badge's
  tooltip and name; the guard's regions.
- **Documents:** `docs/ui.md` (System settings → Users, Roles).
- **Translations:** the tooltips; `users.secondFactorMissing` and
  `roles.factorMissing` go.
- **CHANGELOG:** with Block 20's.
- **Commit:**
  `feat(ui): Users and Roles show who has and who needs a second factor`
- **Verification:**
  the local gate with `make ui-check`; screenshots at 390 and 1100 px.

### Block 20: ManageCodes

Waits for AP Dropdowns, Block 3, on main; it is built on its `Question`.

- [x] **Goal:**
  the page marks capabilities, confirms with the list of who is affected,
  makes codes and shows a reset's.
- **UI:**
  - `admin/Roles.tsx`, `CapsCard`: one capability a row (`ColumnRow`), its
    switch for every role on the left, and in a column headed **needs 2FA**
    (its tooltip: "Off for a session until it has given a second factor") a
    switch saved at once.
    A limited session cannot change them, either way (D107-A).
  - `shared/affected.tsx` (new): `409 2fa_affects` becomes a `Question`
    from the control that asked, its text, the read-only list of the affected
    (a name each, "has a code", "sets it up at the first sign-in"), "and
    <n> others", Cancel and **Require it**; Yes sends again, confirmed.
    The list goes between the text and the buttons: `Question` takes it as its
    children, added here if Dropdowns' Block 3 has no place for it.
    The mark's switch, a role's Save, enabling a capability or a role, and a
    user's Save use it.
  - `409 2fa_choose_first` opens the dialog of Block 18 for oneself
    ("This change needs a second factor of yours too"): **Set up now**, or
    **Later, with a code**; then the change is sent again, with `own_code=1`
    for the second, its confirmation follows, and `NewCode` shows the code the
    answer holds.
    Cancel changes nothing and the switch goes back (D97-A).
    Where a code was taken, the change leaves this and every other session of
    theirs limited (D106-A) until the code is entered.
  - `admin/Users.tsx`, `sendUsers.ts`:
    a new user and **Set password** offer **One-time code**, chosen at first,
    or **Password** (D111-B); a code is shown by `NewCode`;
    **Create setup code** in a user's panel, for whom the server allows it,
    asked by a `Question` where a good code would be replaced, then `NewCode`;
    **Reset second factor** says that the sessions end, that the user will
    need the code it shows next, and lists the user's API keys, which go on
    working, with a switch **Remove them too**, off at first (D99-A);
    then it shows the code.
- **Tests:**
  `test_second_factor.py`: the column; the mark with nobody affected, with a
  list, cancelled and confirmed; the manager's own choice, both ways and
  cancelled; a role's Save and a user's role.
  `test_users.py`: a code made and replaced; a reset's code, which then signs
  the user in; the reset's list of keys, kept and removed; a new user with a
  code and with a password.
  `test_admin_updates.py`.
- **Documents:** `docs/ui.md` (Roles, Capabilities for every role, Users).
- **Translations:** six languages, marked as in Block 18.
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-second-factor-roles-page.md` amended:
  "- Capabilities for every role has a column that makes a capability need a
  second factor, naming whom it affects; Users makes setup codes; whoever
  needs a factor is led to set it up, or to unlock the session with a code."
- **Commit:**
  `feat(ui): A capability is marked as needing a second factor, and Users gives codes`
- **Verification:**
  the local gate with `make ui-check`; screenshots at 390 and 1100 px;
  CI's whole run green on the pull request.

### Block 26: CodeLimited

- [x] **Goal:**
  a sign-in whose one-time code stood for the password gives a session with
  the marked capabilities off, until the new code or a factor unlocks it
  (D113-C).
- **Server:** the session of `POST /api/v1/login/code`'s last step is not
  marked, unless a factor was given or set up in it.
  The same where a provider's sign-in asked such a code.
  A sign-in with the password and a code after a reset is marked as before.
- **UI:** the warning of such a session says that the code or a factor lifts
  the limit, and its dialog offers both.
- **Tests:** `internal/server/setupcode_password_test.go`: limited after a new
  code and after a new password, lifted by the new code and by a factor;
  after a reset not limited. `test_second_factor.py`.
- **Documents:** `docs/api-v1.md`, `docs/ui.md`.
- **CHANGELOG:** the fragment of the codes in place of a password, amended.
- **Commit:**
  `feat(api): A sign-in with a one-time code alone leaves the marked capabilities off`

### Block 27: CodeTab

- [x] **Goal:**
  the sign-in card shows where a one-time code goes (D114-C).
- **UI:** `signin/Card.tsx`: a way **OTP** beside **API key**, with the name
  and the code, "Enter the one-time code your administrator gave you. You'll
  then choose a new password." and "Don't have one? Ask your administrator.";
  the password form's **Forgot password?** opens it, the typed name with it.
  The link under the password form goes.
- **Tests:** `test_second_factor.py`, `test_login.py`.
- **Documents:** `docs/ui.md`.
- **Translations:** six languages.
- **CHANGELOG:** the card's fragment, amended.
- **Commit:**
  `feat(ui): The sign-in card has a tab for one-time codes`

### Block 28: ProviderBadge

- [x] **Goal:**
  Users shows the red icon for a user who signs in through a provider alone,
  needs a factor and has none (D120-A).
- **API:** the user has `has_provider`, true with an account at a provider
  (`GET /api/v1/users`, `GET /api/v1/users/{name}`), absent otherwise.
  `internal/store`: whether a user has an identity.
- **UI:** `admin/Users.tsx`: the icon where the user needs a factor and has a
  password or a provider; a user with a provider is not "keys only".
  The page's own warning for a limited session of such a user is checked and
  tested.
- **Tests:** `internal/server`: the field; `test_users.py`;
  `test_second_factor.py`: the warning of a provider's limited session.
- **Documents:** `docs/api-v1.md`, the OpenAPI file, `api.d.ts`, `docs/ui.md`.
- **CHANGELOG:** the badges' fragment, amended.
- **Commit:**
  `feat(ui): Users marks a provider's user who needs a second factor and has none`

### Block 29: Dropped

Dropped at v1.19 before any of it was built (D121-A kept the button as built);
the number is not given again, and the list of blocks needs the row.

### Block 30: PasswordWindow

- [x] **Goal:**
  the password asked again is a window that slides (Dropdowns.D49-A, D124-A).
- **Server:** `internal/server/asks.go`: a session's mark keeps when the
  password was entered and when an ask last passed on it; it stands until 5
  minutes after the later of the two, and never past 30 minutes after the
  entry (`passwordWindow`); `asks` renews it on every ask it lets through; a
  password entered again (a proof, `provedOwn`) restarts both; `password_until`
  of `GET /api/v1/me` says where it stands now.
  `codeMarks` (a code's freshness, D90-D) is never renewed, so it stays fixed.
- **Tests:** `asks_test.go`: renewed by a passed ask, ended 5 minutes after
  the last one, ended 30 minutes after the entry however often it was renewed,
  restarted by a new entry, `password_until`; a refused ask renews nothing;
  `second_fresh_test.go` as it is (the code's window stays fixed).
- **Documents:** `docs/api-v1.md` ("The password asked again", `password_until`
  and the lines that say 5 minutes), `docs/ui.md` where it says so.
- **CHANGELOG:** one fragment.
- **Commit:**
  `feat(api): The password asked again is a window that slides, to a cap`

### Block 31: ResetRights

- [x] **Goal:**
  whoever may set a user's password may reset and prepare their second factor
  (Dropdowns.D57-C).
- **Server:** `setupcode_api.go`: `mayReset` takes `maySetPassword` in place of
  `users` (rank rule kept; limited, key, switched key, settings-file key,
  integration and open server refused as before, Dropdowns.D61-A);
  `postFactorCode` takes `needPassword` also for the plain code;
  `resetSecondFactor` and the plain code's route follow.
  `mayKeyOnly` asks `users` first, so that Key only stays `users`' alone.
  `userMay`'s flags for Reset 2FA and Prepare 2FA follow the rule.
- **Tests:** `setupcode_api_test.go`, `second_api_test.go`: a holder of
  `passwords` and of `guests` (a guest) resets and prepares, one of neither is
  refused, a user above the rank is refused for each of the three;
  `users_api_test.go`: a holder of `passwords` is refused Key only on a user
  with a factor (fails if `mayKeyOnly` goes through `mayReset` alone); a key
  and a limited session are refused as before.
- **Documents:** `docs/api-v1.md` ("One-time codes", "Reset 2FA", the
  capability of each route), `docs/ui.md`.
- **CHANGELOG:** one fragment.
- **Commit:**
  `feat(api): Whoever may set a user's password may reset and prepare their second factor`

### Block 32: ResetSettle

- [x] **Goal:**
  only a holder of `audit` settles a reset's finding, never the person who made
  it unless an owner, and the user's own page keeps a line of the last reset
  (Dropdowns.D59-A, D122-A, D123-A).
- **Server:**
  - `logalerts.go`: a `second_factor_reset` alert has Settle for a holder of
    `audit` only; where `auth.reset_settle_by_other` is on, not for the user
    who made the reset (the line's `userID`; the real user too), an owner
    excepted; a reset with no user (`via: "cli"`) any holder of `audit` settles;
    with it off, `audit` still required (D122-A);
    the user's own setting up of a factor settles nothing
    (`settleFactorResets` goes), and a holder of `users` or `guests` without
    `audit` no longer has the finding among the alerts (D128-A);
    "Key only" writes the same line, so the same rule holds;
  - `settings_api.go`: `auth.reset_settle_by_other`, a switch, on by default,
    written by an owner alone (403 `setting_owner_only`), each change audited
    as every settings write is (D125-A);
  - `login_api.go`: `factor_resets` lists the resets since the user last set a
    factor up, settled or not; a new field `last_factor_reset`, `{time, by}`,
    `by` absent for the command line, for the newest reset no holder of
    `audit` has settled, whatever the user's factor (D126-A, D127-A, D129-A);
    `setupcode_signin.go` reads the same for the step that sets a factor up.
- **UI:**
  - `signin/failed.ts`, `FactorReset.tsx`: Dismiss hides the line from this
    person's page, kept as the preference `factor_resets.hidden` or in the
    browser, and settles nothing;
  - My profile: a line "2FA reset on <date> by <name>" (or "by an
    administrator on the server") that has no way to close it, while
    `last_factor_reset` is there;
  - System settings: the switch of the setting, disabled for a user who is not
    an owner.
- **Translations** (six languages): the profile's line, the switch's label and
  hint, `err.setting_owner_only`.
- **Tests:** `internal/server`: each of who may and may not settle (the
  user, `users`, `guests`, an `audit` holder who made it, an owner who made it,
  another `audit` holder, the command line's), the setting off and its
  owner-only write, Key only's finding, enrolment settles nothing, the
  fields of `/me`; `test_second_factor.py`: Dismiss settles nothing, the
  profile's line stays, six languages at 390 px.
- **Documents:** `docs/api-v1.md` ("One-time codes", the log's alerts, `/me`,
  the settings, the error code), the OpenAPI file, `api.d.ts`, `docs/ui.md`.
  The sentence that says a reset and `POST …/second-factor/code` both write a
  `second_factor_reset` warning is corrected: the code writes none; the reset
  (`resetSecondFactor`), the command line's `massimo user totp <name> off` and
  Key only do.
- **CHANGELOG:** one fragment.
- **Commit:**
  `feat(api): Only audit settles a second factor's reset, not the one who made it`

### Block 33: SignInLog

Ships in 0.19 (the owner, 2026-12-20); built once the owner says `EXEC`.

- [x] **Goal:** a sign-in that waits for its second step is a line of the log,
  and the line of the sign-in that ends says how the factor passed (D130-A).
- **Server:**
  - `systemlog.go`:
    `logSignIn` takes the step or the second as a field of the summary where it
    has one: `login_pending` with `{user, remote, step}` at `info`,
    audit-only as `login` is;
    `login` with `{user, remote, second}` where a second step was answered.
    `step` is what the pending step asks (`pendingSecond.asks`):
    `code` for `asksFactor`, `setup_code` for `asksOneTimeCode`,
    `setup` for `asksSetup`, `password` for `asksPassword`,
    the words `logWrongCode` already uses for the first two.
    `second` is `code`, `recovery`, `setup` or `skip`.
    No line carries a code, a recovery code, a one-time code,
    a secret or a password; the summary is built from these fields alone,
    not from the request.
  - `second_api.go`:
    `holdSecond`, the one place every pending step is made (`askSecond`,
    `askSetup`, `askOneTimeCode`,
    the step of a sign-in by a code in `setupcode_password.go`,
    and a provider's through `askAtProvider`),
    writes the `login_pending` line once the step is held,
    and none where the sign-in is a proof of the password
    (`p.login.purpose == purposeProof`: `givePasswordProof` is no sign-in).
    A move from one step to the next of the same sign-in (the factor's code,
    then the new password of a sign-in by a code) writes no second line.
    `passSecond` tells how the factor passed (`code`, `recovery`, `setup`,
    `skip`) in `secondPassed`, `loginSecond` hands it to `signIn`, and
    `openSessionFrom` gives it to `logSignIn`; a sign-in with no second step
    has no `second`.
    The counting of failures,
    the lockout and the pending step's time are not touched: a line is written,
    nothing is counted by it.
  - `log.go`:
    `login_pending` is added to `eventKinds` in its place after `login`;
    `logalerts.go` gets no rule for it, so it is no alert (its level is `info`,
    below the alerts' `warn`), and `settleRules` stays as it is.
- **UI:**
  - `src/log/kinds.ts`:
    `login_pending` in `LOG_KINDS`, with source `server` in the kinds' map,
    at the place `log.go` has it (`TestLogKinds` holds the three lists
    together).
  - `src/log/text.ts`:
    the line of `login_pending` ("{user} signed in from {remote},
    waiting for {step}") with the step in words,
    and the line of `login` with the way the factor passed ("{user} signed in
    from {remote}, with {second}"); a line without them reads as before,
    so that the lines already in the log keep their text.
- **Translations** (six languages, FR, IT, NL and PL machine-translated as the
  owner accepted them, the language note unchanged): `log.kind.login_pending`,
  `log.sum.loginPending`, the words of each step, and the words of each way the
  factor passed; the files `internal/server/ui/i18n/en.json`, `de.json`,
  `fr.json`, `it.json`, `nl.json` and `pl.json`.
  `internal/server/eventline.go` needs no case: a kind without a message of
  its own reads as its words ("login pending"), and `eventline_test.go` gets
  that one case.
- **Tests:**
  - `internal/server` (`second_api_test.go`, `login_api_test.go`,
    `systemlog_test.go`, one test for each path; each is seen failing first):
    a password then a right code writes `login_pending` (`step` `code`) and then
    `login` (`second` `code`); a recovery code gives `second` `recovery`;
    a first sign-in that sets a factor up gives `step` `setup`,
    then `second` `setup`; a skip gives `second` `skip`;
    a user whose factor was reset gives `step` `setup_code`;
    a sign-in with a one-time code in place of a password gives `step`
    `password` or `code`; a password proof, with and without a second step,
    writes no sign-in line;
    a wrong code is still a `login_failed` with its `step`, nothing more;
    no password,
    code or secret is in any line (a test reads every line the sign-in wrote for
    the text of what was sent); `login_pending` is audit-only, at `info`,
    not among `GET /api/v1/log/alerts` whatever the reader holds,
    and the lockout's count is the same with the line as without it;
    `TestWrittenKindsAreListed`,
    `TestLogKinds` and `TestSettleRulesKnowTheirKinds` pass with the new kind.
  - `tools/ui-test/test_log.py`:
    the kind choice lists the new kind,
    a `login_pending` line and a `login` line with `second` read right,
    in six languages at 390 px and 1100 px; the four cases,
    as the log's other tests.
- **Documents:**
  `docs/api-v1.md` (the list of the server's sign-in lines under "The log":
  `login` with `second`, `login_pending` with `step`),
  `docs/api-v1-openapi.yaml` (the sentence that lists the audit's kinds,
  and the kind where it is an enumeration;
  `TestOpenAPICoversRoutes` is not affected), `docs/ui.md` (the log's kinds),
  `docs/ui-testing.md` where it lists the log's kinds.
- **CHANGELOG:**
  `CHANGELOG.d/0.19/Added/claude-second-factor-signin-log.md`,
  one bullet of at most 3 lines wrapped at 73:
  "The log shows a sign-in that waits for its second step,
  and says how a sign-in's second factor passed."
- **Verification:**
  `make ui`; the new Go tests and `TestLogKinds`, `TestWrittenKindsAreListed`,
  `TestSettleRulesKnowTheirKinds`, `TestUI*`,
  `TestParallelOrListed` at `nice -n 10`; `make ui-check`;
  the log's UI tests in four cases; `GUIDELINES/shared/tools/check`.
  The whole Go suite is CI's.
- **Commit:**
  `feat(api): The log says when a sign-in waits for its second step, and how it passed`

## Proposed commit message

The plan: `chore(aps): +SecondFactor v1.24`

Block 33:

`feat(api): The log says when a sign-in waits for its second step, and how it passed`

Block 13:

```text
feat(api)!: Capabilities need a second factor, in place of a role's flag

AP SecondFactor v1.12, Block 13, SecondFactor D98-C to D101-C: a second
factor was required per role, and a user of such a role could not sign in
without setting one up. A capability is now marked as needing it, once
for all roles, and a session that has given none has the marked
capabilities off and everything else. API keys are as before.

Key changes:
- internal/store/migrations/0202_second_factor_marks.sql: the marks and
  the setup codes' table; roles.second_factor dropped; min_reader 202
- internal/server/auth.go, users_api.go: a limited session's
  capabilities, rank and owner's routes
- internal/server: push and event streams follow the token; every refusal
  for want of the factor answers capability_needs_2fa or 2fa_full_session
- PUT /api/v1/capabilities/{key}/second-factor in place of the role's
  route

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
- v1.9 (2026-12-11): by `PLAN++`, the owner's D90-D, D94-E, D96-B, D97-A as
  amended, D98-C, D99-A, D100-C, D101-C, D102-A and D103-A, the badges and
  the column: the second factor is required per capability, in place of the
  role's flag, and a one-time setup code secures its setup;
  Blocks 13 to 20 added, in three pull requests stacked on #660, Block 20
  after AP Dropdowns' Block 3;
  D104 to D107 asked.
- v1.10 (2026-12-11): a review of v1.9, before anything was built:
  push and event streams judged by the token;
  D108 to D110 asked, and D107-C added as recommended;
  turning a factor off unmarks every session;
  the reset lists the user's keys and offers to remove them;
  0202's down part keeps a requirement as the roles' flag;
  a setup code spent by compare-and-swap;
  Block 14 split into 14, 21 and 22.
- v1.11 (2026-12-11): by `PLAN++`, the owner's D104-C, D105-C, D106-A,
  D107-A, D108-B, D109-B, D110-C, D111-B and D112-A:
  a one-time code in place of a new or reset password (Block 23);
  a user's choice that the provider sign-in asks the factor (Block 24);
  one field for every code; no check of its own on granting;
  one mark of a session, and no mark of a first session;
  every capability refusal for want of the factor says so;
  the error codes `second_…` renamed `2fa_…`.
  D113 to D115 asked.
- v1.12 (2026-12-11): a review of v1.11:
  switching the provider's setting on takes a code;
  no code of one's own but where the owner placed it;
  the sign-in with a code alone takes only one that stands for the password,
  and voids none;
  the password step written out;
  `recovery` accepted until Block 18;
  0202 gets `users.factor_begun` and unmarks providers' sessions;
  a restore expires the codes;
  `second_code_used` left out of the rename.
  D116 asked.
- v1.13 (2026-12-11): by the owner, D108-C in place of D108-B, only
  capabilities one has are added to a role or an integration (Block 25), and
  D116-A.
  D117 asked.
- v1.14 (2026-12-11): D118 asked after the security review, whether the grant
  rule covers enabling again; built as it does.
- v1.15 (2026-12-11): D119 asked while building the UI blocks, what answers
  the password question of a user who has no password; built as their
  one-time code does.
- v1.16 (2026-12-11): the owner's D117-A, D118-A and D119-A; D120 asked, whether
  Users shows the red icon for a provider's user.
- v1.17 (2026-12-11): by `PLAN++`, the owner's D113-C and D114-C, with Blocks 26
  and 27, and D115-A; a later idea recorded, asking for a code from the
  sign-in card; D121 asked.
- v1.18 (2026-12-11): by `PLAN++`, the owner's D120-A and D121-B, with Blocks 28
  and 29.
- v1.19 (2026-12-11): the owner kept D121 as A, as built; Block 29 is dropped
  before any of it was built, and its number stays unused.
- v1.20 (2026-12-15): by `PLAN++`, Dropdowns.D49-A, D57-C and D59-A with the
  owner's additions (owners settle their own, a setting that only owners
  change), D122-A and D123-A as recommended; Blocks 30 to 32 in a fourth pull
  request after #660; D124 to D128 taken in the writing; the part of D94-C
  that the user's new factor settles the finding is replaced.
- v1.21 (2026-12-15): D129 asked after a review of Blocks 30 to 32, built as
  A; the rule of who settles a reset narrowed (never the user it names, nor
  one the maker outranks), with smaller fixes.
- v1.22 (2026-12-17): by `PLAN+`, after the merge of #766 (Blocks 30 to 32):
  D130 asked, the log lines of a sign-in that waits for its second step and of
  how the factor passed, nothing built, with A recommended; Block 33 added.
  The owner's answers recorded: the machine translations stand, the TOTP was
  tried on a live machine, and a user on one-time codes alone is fine by design.
  D124 to D129 are not confirmed and stay as v1.20 and v1.21 wrote them;
  the idea of asking for a one-time code from the sign-in card stays later,
  its place on the roadmap undecided;
  the alert list's scan limit goes to AP AlertsStored.
- v1.23 (2026-12-20): by `PLAN++`, the owner's answers: D124-A to D129-A
  confirmed and D130-A taken (2026-12-17); Block 33 ships in 0.19 and AP
  AlertsStored in 0.20 (2026-12-20).
  The request for a one-time code from the sign-in screen stays open, with no
  roadmap place; the plan retires after Block 33 is merged, on the owner's
  word.
- v1.24 (2026-12-20): the goal boxes of the built blocks ticked, before the
  plan retires; nothing else changed.
