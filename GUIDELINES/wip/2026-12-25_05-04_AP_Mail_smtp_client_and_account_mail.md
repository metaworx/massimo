# AP Mail v1.0: SMTP client and account mail

## TL;DR

Massimo gets a mail client of its own, through a smarthost.
It verifies a user's address, tells the user what changed on the account,
delivers invitations and, where an owner turns it on, resets a password.

- Today: no mail, no address → verified address on the user
- Library: standard library only; STARTTLS or implicit TLS, always verified
- Settings: own card, sealed password, capability `mail` (owner alone)
- Outbox: stored, retried, limited, one worker
- Links: single use, expiring, consumed by a button only
- Reset by mail: off by default, never lifts a second factor
- Not here: notifications by mail, bounces, HTML, direct delivery
- Block 9 waits for AP Apartments' Block 15
- Open: D19 to D26

### Blocks

1. The SMTP client and a fake server in the test kit
2. Settings, sealed password, capability `mail`, test mail
3. The outbox
4. Texts in six languages, and the recipient's language
5. Single-use links and the public address
6. The address and its verification
7. Security notices
8. The request to a manager
9. Invitations by mail
10. Password reset, opt-in
11. Closing review

## Discussion

The plan rests on the evaluation
[`EVAL Mail: an SMTP client, and what e-mail enables`](2026-12-25_04-06_ANALYSIS_Mail_smtp_client_and_what_it_enables.md)
(`wip/2026-12-25_04-06_ANALYSIS_Mail_smtp_client_and_what_it_enables.md`).
It holds the facts, the alternatives and their costs.
This plan holds what is built and how.

### Decisions taken by the owner

All on 2026-12-25.

| # | Decision | Reason |
|---|----------|--------|
| D1-A | The name is `Mail` | short, and what commits cite |
| D2-A | "Signed" is DKIM by the smarthost and single-use links with expiry; no DKIM by Massimo, no S/MIME, no OpenPGP | covers forgery and spam with no key to keep |
| D3-A | The standard library only (`net/smtp`, `net/mail`, `mime`, `crypto/tls`); no new module | the project's rule |
| D4-A | AUTH PLAIN and LOGIN; XOAUTH2 later, authentication behind an interface | serves every smarthost made for the purpose |
| D5-A | Certificate always verified, TLS 1.2 at least, no switch; 587 requires STARTTLS, 465 is implicit TLS; clear text to loopback only; an optional CA file | no password goes out in the open |
| D6-A | The address lives on the user with the time it was verified; verified by a mailed link; a provider's verified address counts | every other use rests on a verified address |
| D7-A | Password reset by mail is opt-in, never lifts a second factor, and a role can be excluded (rules in Block 10) | the account is then as strong as the mailbox |
| D8-A | E-mail is never a second factor; SecondFactor.D27-A stands | it proves no possession |
| D9-A | No recovery of a lost TOTP device by mail; mail carries the notice and a request to a manager | the factor would be worth the mailbox |
| D10-A | The server mails invitations where an address is given; Copy, QR and `mailto:` stay; this revises Apartments.D10-A | the best use of mail |
| D11-A | Notifications by mail come in a second version, on a stored event model built on AP AlertsStored | one model for toast, push and mail |
| D12-A | Plain text bodies only | nothing to inject into, links visible in full |
| D13-A | A new capability `mail`, for the owner role alone, outside what an integration can hold; the password is asked for a change | whoever sets the smarthost reads every reset link |
| D14-A | Ships in 0.24; fragments in `CHANGELOG.d/0.24/`; migrations provisional, then renumbered into the 06xx block | the release plan's numbering |
| D15-A | Scope: client, settings, outbox, texts, address, links, security notices, invitations, opt-in reset | a usable first version without AlertsStored |
| D16-A | No bounce reading now; the outbox keeps a Message-ID per mail | a later reader has something to match |
| D17-A | Smarthost only, no direct delivery; a local mail server on loopback serves whoever wants it | direct delivery needs SPF, PTR and a queue of its own |
| D18-A | The form of later bounce handling stays open; the door stays open by a Message-ID per mail and an envelope sender that can carry a per-mail tag | the choice depends on the owner's gateway |

On D14: the analysis' D14 names a 07xx block, which is superseded.
The blocks are 03xx for 0.21, 04xx for 0.22, 05xx for 0.23 and 06xx for 0.24.

### Open decisions

- **D19, who may set another user's address**
  - **A (recommended).**
    Whoever may set that user's password (capability `passwords`,
    within their bounds), with the password asked.
    With reset on, an address is a way into the account, as a password is.
    Asked as `askGive`, never unasked through a switched key;
    the setter never verifies it.
  - **B.**
    Whoever holds `users`: simpler to find on the page,
    but a role with `users` alone could then take an account over by mail.
  - **C.**
    Only the user: a manager cannot help a user who has none.
- **D20, how an invitation verifies the address**
  - **A (recommended).**
    The mailed link carries a verification token of its own,
    which no other copy of the invitation holds.
    The maker is shown the same one-time code,
    so the code proves nothing about the mailbox.
  - **B.**
    The invitation verifies nothing;
    a verification mail follows the first sign-in: one mail more.
  - **C.**
    Redeeming the invitation verifies, as the analysis says:
    a maker who types any address and redeems the code marks it verified.
- **D21, which roles reset by mail excludes at first**
  - **D (recommended).**
    `owner` and every role that holds a capability outside `integrationCeiling`
    (`users`, `passwords`, `roles`, `roles.disable`, `capabilities`, `auth`,
    `integrations`, `apartments`, `backup.server`, `backup.retry`, `mail`),
    judged when a mail is queued and again at redeem.
    The built-in `manager` is so excluded.
    The owner's exclusion cannot be lifted in this version.
  - **C.**
    `owner` and every role that holds `passwords` or `users`:
    their mailbox is a way to others' accounts.
    The owner can lift an exclusion.
  - **A.**
    `owner` alone.
  - **B.**
    None: the owner turns exclusions on.
- **D22, a user with no password (one-time codes or a provider alone)**
  - **A (recommended).**
    No reset mail: a reset would give the account a way in that nobody set up.
  - **B.**
    A reset mail for every user with a verified address.

- **D23, a reset asked by an address that several users share**
  (M9 allows that, and after AP Apartments' Block 14 a login name may be
  another user's address)
  - **D (recommended).**
    The login name's account and every eligible account whose address matches
    are mailed, each mail naming its login:
    a guest named as somebody's address must not swallow that person's request.
  - **A.**
    An exact login name wins;
    else one mail per eligible account, each naming its login name.
  - **B.**
    A login name only: a user who forgot the name cannot reset.
  - **C.**
    Addresses are unique: whoever sets one learns that it is in use.
- **D24, the second factor at a reset's redeem**
  - **A (recommended).**
    A user who has a factor is asked its code at redeem,
    as the one-time-code sign-in asks it first; sessions and keys end.
  - **B.**
    No code is asked: the mailbox alone changes the password
    and ends sessions and keys.
  - **C.**
    The code is asked, keys stay.
- **D25, a hold after an address change**
  - **A (recommended).**
    No reset mail for 24 hours after a new address is verified
    where an older one existed.
  - **B.**
    For 7 days.
  - **C.**
    No hold.
- **D26, who learns of a reset**
  - **A (recommended).**
    Audit rows for requested, mailed and redeemed, without the address,
    and a log line with its alert for owners.
  - **B.**
    Also a mail to managers.
  - **C.**
    The user's notice only.

Blocks 1 to 5, 7 and 8 need none of them.
D19 is needed for Block 6, D20 for Block 9, D21 to D26 for Block 10.

### Decisions made in this plan

- **M1:**
  the package is `internal/mail`: client, message and limits,
  with no HTTP and no store in it.
  The outbox worker and the routes are in `internal/server`.
- **M2:**
  mail has routes of its own (`/api/v1/mail…`),
  not keys of `PUT /api/v1/settings`, which the capability `settings` opens,
  and an integration can hold that.
- **M3:**
  the texts are keys `mail.*` in `internal/server/ui/i18n/<lang>.json`,
  read by the server as `internal/server/labels.go` reads built-in role names;
  a Go `text/template` embedded per mail lays the paragraphs out.
- **M4:**
  every mail body is sealed in the outbox, not only one with a link.
  Once a mail is sent or given up, its body is erased;
  the row stays 30 days with its Message-ID (D16-A).
- **M5:**
  a link is `<public address>/#mail=<token>`.
  The fragment reaches no server and no access log.
  The public address is `MASSIMO_PUBLIC_URL` or the proxy certificate's host
  (`linkPublicURL`, `internal/server/app_link_api.go`),
  never a request's `Host`.
- **M6:**
  a link's token is 32 random bytes, kept as its SHA-256.
- **M7:**
  links come before the address (Blocks 5 and 6),
  the reverse of the analysis' section 9:
  the verification mail is the first link there is.
- **M8:**
  the analysis puts the inviter's reminder into the invitation block,
  and reminders out of the first version.
  D15-A lists no reminders, so Block 9 builds none.
- **M9:**
  an address is checked and kept by the rule of a provider's address,
  `normalEmail` (`internal/store/identities.go`).
  Beside it, it must parse by `net/mail` as one bare address, with no name,
  and be ASCII: this version does no SMTPUTF8.
  Addresses are not unique: two users may share one.
- **M10:**
  the security review of the analysis' Block 10 runs before the pull requests of
  Blocks 2, 3 and 5 to 10, where a fix is cheap;
  Block 11 reviews what they make together.
- **M11:**
  the CA of D5-A is not a path:
  the card takes the CA certificate's PEM text, kept as a setting,
  so that nothing reads a file the caller names.

## Analysis

The analysis' sections 1 to 6 hold.
This part names only what the blocks build on, and what the code adds to it.

### What exists (2026-12-25, `feat/mail`)

- `users` has no address.
  `user_identities.email` holds a provider's, and no verified flag is kept.
  `email_verified` of the provider is read in `internal/server/oidc.go`.
- Secrets: `SetSecretSetting` and `SecretSetting`
  (`internal/store/settings.go`), over `sealedSettings` there;
  `sealedColumns` (`internal/store/restore.go`) lists the sealed ones.
- Audit: `secretFields` and `routeSecrets` (`internal/server/audit.go`)
  already redact `password`, `current_password` and `token`.
- Capabilities: the list `capabilities` and `integrationCeiling`
  (`internal/server/auth.go`), `adminCapabilities` (`internal/server/oidc.go`),
  `CAPABILITIES` (`internal/server/ui/login.js`).
  `backup.server` is seeded for no role and held by the owner.
- The password asked again: `s.asks(r, askGive)` (`internal/server/asks.go`).
- A limiter of failures:
  `s.limiter` with `store.LockoutAddr` and `store.LockoutUser`.
- A job that survives a restart: `serverBackupLoop` and `retryDue`
  (`internal/server/serverbackups.go`), its clock `sbClock`.
- Factor events pass through one function,
  `tellFactor` (`internal/server/second_api.go`), and `partingPush` beside it.
- A new password of a holder without a session:
  `passPassword` (`internal/server/setupcode_password.go`),
  `RecordPassword` and `TypedPassword` (`internal/store/codepassword.go`).
- The server already renders translated text:
  `internal/server/labels.go` reads `ui/i18n` for built-in role names,
  and `callerLanguage` picks the caller's language.
- `TestUITranslations` (`internal/server/ui_test.go`) refuses a key that English
  lacks, not one that another language lacks.
  `internal/server/errcodes_test.go` holds `err.*` to all six;
  the mail texts need a guard of that kind.
- Routes have scope modes (`internal/server/route_modes.go`):
  `api` with `"none"` is public, `api` otherwise unscoped, `apiSelf` own.
- Content columns (`internal/store/rule_test.go`) are never filtered on
  or indexed: an address is one, so it is matched in Go.
- Store migrations on `feat/mail` end at `0305_scope_bound`.
- `packaging/line` says `0.20`.

### Design: what binds every block

| Subject | Rule |
|---------|------|
| Deadlines | the client sets one on the connection for every step; no send hangs |
| STARTTLS | a server that does not offer it on 587 is refused, never continued in clear |
| Certificate | verified, TLS 1.2 at least; no option skips it |
| Body encoding | quoted-printable |
| Headers | names and subjects encoded (`mime.QEncoding`), CR and LF stripped, addresses parsed by `net/mail` |
| Every mail | `Message-ID`, `Date`, `Auto-Submitted: auto-generated`, plain text UTF-8 |
| Envelope sender | a parameter of a send, the sender's address by default (D18-A) |
| Debug log | the SMTP conversation with AUTH lines and the message body left out |
| Addresses in logs | masked, in the Debug conversation, in refusal lines and in Warn lines |
| Secrets | the SMTP password and a token are in no log, audit row, command row, API answer or settings file |
| Retry | 1 min, 5 min, 30 min, 2 h, 6 h; then every 6 h; given up after 24 h, or at its link's expiry if sooner; the 24 h do not run while a mail waits for a limit or the outbox is paused |
| Permanent refusal | only a 5xx to RCPT or DATA fails the mail, which is not retried |
| Configuration fault | a 5xx at the greeting, EHLO, STARTTLS, AUTH or MAIL FROM, a TLS failure, a password that does not open: the outbox pauses |
| Delivery | at least once; the same Message-ID on every try |
| Limits | per server 30 an hour and 200 a day; per recipient 10 a day; per trigger a stranger can pull; reset mails at most a third of the hourly limit and 3 a day per recipient, sent after verifications |
| Notices' budget | their own, 30 an hour, 200 a day and 20 per recipient a day; they count against no other limit and no other kind counts against theirs |
| Unverified recipient | 2 mails a day, over all accounts |
| Client address | a per-client limit counts an IPv6 client by its /64 |
| Failing smarthost | a warning line in the log, with its alert, for the operator |
| Addresses | an unverified address receives its verification mail, and an invitation (Block 9), nothing else |

No mail is ever sent to a real server by a test.

## Implementation Plan

### How the run goes

- Builders are Sonnet sub-agents, one block each.
- An Opus sub-agent reviews each block's work before its pull request.
- A Fable sub-agent does the security review of the credential, token and
  recovery paths (Blocks 2, 3 and 5 to 10) before their pull requests:
  the stake is high.
  The closing review (Block 11) is Fable's too.
- Each block is on a branch cut from `feat/mail`;
  its pull request targets `feat/mail`,
  opened as a draft while a question that could change it is open.
- Commits are signed (`timeout 60 git commit`),
  cite `AP Mail v1.0, Block <n>`,
  and end in `Assisted-by: claude-code:<model-id>`, with no Co-Authored-By.
- Local tests are focused on what the block touches, at `nice -n 10`,
  with `MASSIMO_ENV_FILE=/dev/null`; the whole suite is CI's.
  `make ui` comes before a test of `internal/server`.
- Merges are the owner's.
  Nothing is pushed to `main` or a `maint/*` line.

Every block follows the project contract:

- in a block with a route, `internal/server/ui/src/api.d.ts` generated anew
  (`TestGeneratedFileCurrent`, `tools/apitypes`);
- SPDX headers, comments, `fmt.Errorf` wrapping, `slog` levels;
- every text in all six `ui/i18n/<lang>.json`;
  a new refusal is a declared error code with its `err.` text;
- its documents in the same commit:
  `docs/api-v1.md` and `docs/api-v1-openapi.yaml` for each route,
  `docs/store.md` for each table, column, setting and capability,
  `docs/ui.md` for each part of the page,
  `docs/user-manual.md` for what a user sees,
  `README.md` where the command line changes;
- its changelog fragment, `CHANGELOG.d/0.24/<Heading>/<slug>.md`.

Each migration takes the next free number on `feat/mail` at the time,
declares its `min_reader` (additive: unchanged), has its `.down.sql`,
places new tables in `scopeTables` (`internal/store/restore.go`),
names every foreign key's `ON DELETE`,
and regenerates `store.sql` (`TestStoreSQL -update`).
The numbers are renumbered at every merge that brings migrations of its own,
since a duplicate number is refused, and at the latest at the merge into `main`.
The 06xx block opens only above an existing 05xx:
that holds, since `feat/mail` merges into `main` after the 0.23 line is cut.

`packaging/line` is set to `0.24` by a commit of its own on Block 1's branch,
before the first fragment:
`chore(packaging): Set the release line of feat/mail to 0.24`.
It has no changelog bullet.

### Block 1: The SMTP client and a fake server in the test kit

**Delivers:**
a client that sends one message through a smarthost.
Nothing in the server calls it yet.

**Files:**

- new `internal/mail/`: `client.go`, `message.go`, their tests;
- new `internal/testkit/smtpfake/`: the fake server;
- `docs/testing.md`:
  the fake's rows in "The kit" and "Which helper do I need?".

**Design:**

1. A connection is described by host, port, mode (`starttls`, `tls`, `plain`),
   user, password, an optional CA certificate as PEM text (M11)
   and the name said in EHLO, by default the sender address's domain.
2. `plain` is judged by the dialled connection's remote address after
   resolution: refused unless it is loopback (`netip.Addr.IsLoopback` after
   `Unmap`, so `::1` and mapped addresses count), whatever the host is named.
3. `starttls` refuses a server that does not offer it, on loopback too.
4. The CA certificate adds to the system's roots; it does not replace verification.
5. `net/smtp` sets no timeouts: the client dials with a context
   and sets the connection's deadline for every step.
6. Authentication is an interface with PLAIN and LOGIN (D4-A).
7. A refusal says its stage (greeting, EHLO, STARTTLS, TLS, AUTH,
   MAIL FROM, RCPT, DATA), its code and first line, at most 200 bytes.
   Only a 5xx at RCPT or DATA is the mail's fault;
   a 5xx earlier and a TLS failure are the configuration's.
8. The Debug log writes the conversation without AUTH lines and without DATA,
   and with addresses masked (`u***@example.org`),
   in a refusal's first line too.
9. A send takes the envelope sender as its own argument (D18-A).
10. The body is encoded quoted-printable (`mime/quotedprintable`).
11. The Message-ID and the EHLO default use the sender address's domain,
    never the host name.

**The fake server is new to the kit:**
`cubewatch`, `storekit` and `internal/push/pushtest` speak other protocols,
and none can be extended to SMTP.
It sits under `internal/testkit`, which is already out of the shipped paths.
It uses `testkit.Listen`, `testkit.CertPair` (a certificate for `localhost`),
a `testkit.Watch` of the lines it received, and `testkit.Gate` to hold a step.
It can leave STARTTLS out, answer any step with a chosen code,
and record messages.

**Tests:**

- STARTTLS and implicit TLS, PLAIN and LOGIN;
- refused: no STARTTLS, an unknown certificate, TLS 1.1, `plain` to a
  connection that is not loopback, `localhost` resolving elsewhere among them;
- the CA's PEM text makes the fake's certificate pass;
- a server that stops answering ends at the deadline;
- a refusal at each stage names that stage, and its kind:
  temporary, the mail's, or the configuration's;
- a subject and a name with CR and LF add no header;
- the Debug log holds neither the password nor its base64 form,
  and no unmasked address;
- the Message-ID and EHLO hold no host name;
- `BenchmarkSend`, for the Pi 1 measurement (an owner's check).

**Documents:**
`docs/testing.md` only.

**Fragment:**
`Added/mail-client.md`.

**Verification:**
the new tests; `go vet` of linux, windows and darwin;
`TestOnlyTestsImportTheKit` and `tools/helpers`;
the credits test unchanged (no new module).

### Block 2: Settings, sealed password, capability `mail`, test mail

**Delivers:**
an owner sets the smarthost on System settings → E-mail and sends a test mail.

**Files:**

- `internal/store/settings.go` (`sealedSettings`), new `internal/store/mail.go`;
- new `internal/server/mail_api.go`;
  `internal/server/server.go`, `auth.go`, `audit.go`, `oidc.go`;
- `internal/store/roles.go`; `internal/server/asks.go` (`askRoutes`),
  `asks_routes_test.go` (`askCapabilities` gains `mail`);
- `internal/server/ui/src/admin/sendProviders.ts` (`ADMIN_CAPS`),
  `Roles.tsx` (`capChoices`), `internal/server/ui/src/api.d.ts`;
- new `cmd/massimo/mail.go` (`massimo mail off`), `cmd/massimo/main.go`;
- new `internal/server/ui/partials/mail.html` and its entry in `uiPartials`
  (`internal/server/ui.go`); new `internal/server/ui/src/mail/`;
  `internal/server/ui/login.js`.

**Design:**

1. Settings `mail` (on or off, host, port, mode, user, CA certificate as PEM
   text, sender name and address, reply address, the two server limits)
   and `mail.password`,
   the latter sealed.
2. `GET` and `PUT /api/v1/mail`, `POST /api/v1/mail/test`,
   all with the capability `mail`, unscoped.
   The capability alone does not open them.
   They are checked as `capOwner` is (`internal/server/auth.go`):
   not a limited session, not scoped, not through an integration.
   And they are refused while the server is open:
   outside users mode `has` and `isOwner` are true for everyone,
   and `unasked` (`asks.go`) asks nothing.
3. `mail` joins `capabilities`, `adminCapabilities` and `CAPABILITIES`,
   with `cap.mail`; it is seeded for no role and is not in `integrationCeiling`.
   The store refuses it on every role but `owner` (D13-A),
   and the Roles card offers no switch for it there.
4. `PUT` asks the password (`askGive`);
   its row, and the test mail's, are in `askRoutes` and the ask table.
5. A change of host, port, mode, user or CA certificate clears the stored password
   unless the same request sends one:
   a stored password never goes to a server it was not entered for.
6. The test mail uses the stored settings alone, to an address typed in.
   It is limited to 5 in 10 minutes,
   is audited, and answers `ok` or the reply code,
   with the first line only where it is an SMTP reply.
   Its text is a fixed English one until Block 4.
7. Mail is off by the switch, which keeps the settings,
   or without a sender address or a host: every later block asks.
8. `massimo mail off`, a new sub-command, turns the switch off on the box.

**Security, checkable:**

- [ ] the password is in no `GET` answer: the answer says `set` or `lost`;
- [ ] it is in no audit row, log line, command row or settings file;
- [ ] a role other than `owner` cannot be given `mail`;
- [ ] a call through an integration gets `403`;
- [ ] an open server refuses the mail routes;
- [ ] a limited or scoped session is refused them;
- [ ] the answer carries no line that is not an SMTP reply;
- [ ] `PUT` without the password proof is refused `password_needed`;
- [ ] a new host without a new password leaves no password stored;
- [ ] the test mail cannot name a server, and its limit holds;
- [ ] the test mail's recipient is in no audit row (`routeSecrets`)
      and in no log line unmasked.

**Tests:**
the API round trip and each refusal above, against the fake server;
the sealed value in the file is not the password;
a restore of `settings` keeps the pair together; `TestOpenAPICoversRoutes`,
`TestCapabilityTableCoversRoutes`, `TestPageCapabilitiesAreTheServers`,
the route modes' table test, `TestAskTableCoversRoutes`;
a UI test of the card at 390 and 1100 px; `massimo mail off`.

**Documents:**
`docs/api-v1.md` (routes, capability table, "The password asked again"),
the OpenAPI file, `docs/store.md` (sections 4 and 5 for the settings,
section 6 for the capability), `docs/ui.md` ("System settings"),
`README.md` (`massimo mail off`),
`docs/user-manual.md`: the smarthost signs with DKIM,
the sender address is a mailbox somebody reads, and bounces are not seen (D2-A,
D16-A).

**Fragment:**
`Added/mail-settings.md`.

**Verification:**
the tests; `make ui-check`; the UI test file; the Fable security review.

### Block 3: The outbox

**Delivers:**
mail is queued in the store and sent by one worker, across restarts.

**Files:**

- a migration: `mail_outbox`; `internal/store/mail.go`;
  `internal/store/restore.go` (`scopeTables`, `sealedColumns`);
- new `internal/server/mail_outbox.go`; `server.go` (`Run`, `Options`);
- `internal/server/ui/src/log/kinds.ts` and the server's `eventKinds`;
- `internal/server/logalerts.go` (`settleRules`);
- `internal/store/rule_test.go` (`contentColumns`: the recipient).

**Design:**

1. A row: uuid, Message-ID, kind, recipient, user (nullable), the sealed body,
   the expiry, state (`queued`, `sending`, `sent`, `failed`, `cancelled`),
   tries, next try, last reply code, times.
   A sealed body's additional data is its row's uuid.
2. One worker, serial, started by `Run`, woken on a new row;
   none on a read-only store.
   Its clock comes from `Options`, for the tests.
3. Delivery is at least once, with the same Message-ID on every try.
   A row found `sending` at the start is sent again.
4. Backoff and giving up by the table above.
   Only a 5xx at RCPT or DATA fails a mail at once.
5. A configuration fault, `store.ErrSecretLost` for `mail.password` among them,
   pauses the outbox.
   It keeps its rows and bodies, counts no try, warns once,
   and the 24 h do not run while it is paused; a link's expiry still does.
   It resumes when the settings change, or when a probe works:
   the oldest mail tried again after 1, 5 and 30 minutes, then hourly.
6. A sealed body that no longer opens makes its row `failed`, with a log line.
7. Sent or given up: the body is erased (M4).
   Rows older than 30 days go.
8. A recipient's or a trigger's limit is checked when a mail is queued,
   and a refused one is logged at Warn, its address masked.
   A mail over the server's limit waits, and its 24 h do not run meanwhile.
   The recipient's limit is counted in Go: the address is a content column.
   An unverified recipient gets 2 mails a day, over all accounts.
9. Security notices have a budget of their own (the design table)
   and never count against a limit that other kinds fill.
   Verification mails are sent before reset mails,
   and reset mails take at most a third of the hourly limit,
   3 a day per recipient.
10. From this block on the test mail counts into the server's limit.
11. The server writes one warning line of kind `mail` when mail starts failing
    or pauses, and one when it works again, not one per mail.
    A rule of `settleRules` lets the second settle the first.
12. A removed or disabled user's queued mails are cancelled.
13. The table is never restored: a restore must not send old mail.

**Tests:**
backoff steps on a `testkit.Clock`, the 6 h step repeating until 24 h;
a 5xx at each stage: RCPT and DATA fail the mail,
greeting, EHLO, STARTTLS, AUTH and MAIL FROM pause the outbox;
a TLS failure and a password that does not open pause it;
resume on a settings change and on a working probe;
a queued mail survives a restart; a row caught mid-send is sent again
with the same Message-ID; a body that does not open fails with its line;
the body is not readable in the file and gone after the send;
a box moved to another row does not open; each limit,
the notices' own budget with every other limit full,
the order and share of reset mails;
a mail waiting for a limit outlives 24 h; no unmasked address in a log line;
one alert per failure, settled by the recovery;
`TestEveryTableInAScope`, `TestLogKinds`, `TestSettleRulesKnowTheirKinds`,
`TestNoFilterOnContent`.

**Documents:**
`docs/store.md` (the table),
`docs/api-v1.md` and the OpenAPI file (the log's kind `mail`),
`docs/ui.md` ("Log").

**Fragment:**
`Added/mail-outbox.md`.

**Verification:**
the tests; the server's shutdown does not wait for a send that hangs;
the Fable security review.

### Block 4: Texts in six languages, and the recipient's language

**Delivers:**
a mail is rendered in its recipient's language.
The test mail is the first one.

**Files:**

- a migration: `users.lang_seen`; `internal/store/users.go`;
- new `internal/server/mail_texts.go` and `internal/server/mail/*.tmpl`;
- `internal/server/labels.go` (`callerLanguage`), `login_api.go`;
- `internal/server/ui/i18n/*.json`.

**Design:**

1. Keys `mail.<mail>.subject` and `mail.<mail>.…`, values with `{name}`
   placeholders as the UI's.
2. A recipient's language: the `ui` preference's `lang`;
   else `users.lang_seen`, recorded from `Accept-Language` at sign-in;
   else English.
3. A stranger's request never chooses the language of another user's mail.
4. A name in a body or a header passes the header rule.
   A name a user set (display name, login name, apartment name)
   is cut in a body to 40 characters of letters, digits and spaces,
   on a line of its own after fixed words,
   so that no name becomes a link or look-alike text in a mail to a third party.
   The login name in a mail to that account's own verified address stays whole.
5. FR, IT, NL and PL are machine translations, marked as the UI's are.
6. The test mail's fixed English text moves into the texts.

**Tests:**
a new guard holds every `mail.*` key to all six languages with the same
placeholders, built as `internal/server/errcodes_test.go` checks `err.*`;
the language order; every mail rendered in every language,
with no placeholder left unfilled;
names that look like URLs become plain words.

**Documents:**
`docs/store.md` (the column), `docs/ui.md` ("The data" and the translations).

**Fragment:**
`Added/mail-texts.md`.

**Verification:**
the guard fails for a key removed from one language.

### Block 5: Single-use links and the public address

**Delivers:**
the one mechanism every mailed link uses, and its page.

**Files:**

- a migration: `mail_links`; `internal/store/mail.go`, `restore.go`,
  `rule_test.go` (`contentColumns`: the address);
- new `internal/server/mail_links.go`; `server.go`, `audit.go`,
  `ui/src/api.d.ts`;
- `internal/server/ui/src/signin/` (new `MailLink.tsx`),
  `internal/server/ui/login.js` (the fragment `#mail=`).

**Design:**

1. A link: purpose, user, the address it was mailed to, token hash, expiry,
   used at.
   A new link of the same user and purpose replaces the old one.
2. `POST /api/v1/mail-links/open` with the token answers the purpose and the
   name to show, and consumes nothing.
3. `POST /api/v1/mail-links/register` takes the token and an OPAQUE registration
   request, checks the token and consumes nothing:
   a registration takes two requests,
   as `passPassword` does (`internal/server/setupcode_password.go`).
   Block 10 uses it.
4. `POST /api/v1/mail-links/redeem`, the last step, consumes the token,
   in one transaction with what it does.
   The three routes are public and take the token in the body;
   a verification link is redeemed only with that user's own session (Block 6).
5. The page reads the fragment, clears it (`history.replaceState`),
   shows what the link does and one button.
6. An unknown, used and expired token give one refusal.
7. Failures count against the client's address in the lockout,
   an IPv6 client by its /64.
8. `register` runs the OPRF of the current record,
   and could test password guesses outside the lockout:
   at most 5 calls per link, then the link is void,
   and each counts against the client's address.
9. A link is made only for an `https` public address.
   Without one no link is made:
   the refusal names `MASSIMO_PUBLIC_URL`, and the E-mail card warns.
10. A reset link records the user's `password_changed_at`.
    `register` and `redeem` check again every condition of the reset's
    eligibility (Block 10), and that the user's address still equals the one
    mailed.
11. A password changed another way, a one-time code given (`GivePasswordCode`,
    `internal/store/codepassword.go`), a factor reset and a role change
    drop the user's reset links.
12. A removal and a disabling of the user drop all links.
13. The table is never restored.

**Security, checkable:**

- [ ] the store holds the token's hash only;
- [ ] no `GET` consumes a token; opening the page consumes nothing;
- [ ] `open` and `register` consume nothing;
- [ ] two redeems of one token: one succeeds;
- [ ] the link's host never comes from a request;
- [ ] no link is made for an address that is not `https`;
- [ ] the sixth `register` call finds the link void;
- [ ] the token is in no audit row, log line or URL the server receives.

**Tests:**
each item above, with a test purpose; expiry on a `testkit.Clock`;
two IPv6 addresses of one /64 share their count;
a forged `Host` and `X-Forwarded-Host` change no link;
a UI test of the page and its button.

**Documents:**
`docs/api-v1.md`, the OpenAPI file, `docs/store.md`, `docs/ui.md`.

**Fragment:**
`Added/mail-links.md`.

**Verification:**
the tests; the Fable security review.

### Block 6: The address and its verification

**Delivers:**
a user has an address, verified by a mailed link or by a provider.

**Files:**

- a migration: `users.email`, `users.email_verified_at`, `users.email_pending`,
  `users.email_old`, `users.email_old_until`,
  and `auth_providers.email_counts`;
  `internal/store/users.go`, `providers.go`, `rule_test.go`
  (`contentColumns`);
- `internal/server/providers_api.go`, `internal/server/ui/src/admin/Providers.tsx`;
- `internal/server/users_api.go` (`PUT /api/v1/users/{name}`,
  `PUT /api/v1/me/profile`), `mail_links.go`, `oidc.go`;
- `internal/server/ui/src/profile/Profile.tsx`,
  `internal/server/ui/src/admin/Users.tsx`;
- `internal/server/asks.go` (`askRoutes`), `audit.go` (`routeSecrets`),
  `ui/src/api.d.ts`;
- `cmd/massimo/` where `massimo user` lists a user.

**Design:**

1. The store holds three addresses:
   the one in effect (`email`, `email_verified_at`),
   a pending one (`email_pending`),
   and the old one with its end (`email_old`, `email_old_until`).
2. Setting an address stores it as pending and queues its verification mail.
   The link lives 24 hours.
   The verified address in effect stays in effect for notices and reset
   until the pending one is verified;
   it then moves to `email_old` and receives notices for 7 more days.
   An address in effect that was never verified is simply replaced.
3. A removal, the address set empty, follows the same rule:
   the verified address stays in effect for notices and reset for 7 days,
   then goes; a pending one goes at once.
4. A user sets or removes its own address as `putUser`
   (`internal/server/users_api.go`) takes the user's own password change:
   with `current_password`, and the factor's code beside it (`currentCode`)
   for a user with a factor, counted in the lockout, or with a proof.
   Never on a password mark of `asks`, however fresh,
   and whatever the user holds:
   a stolen session must not set an address, verify it and reset the password.
   A user without a password cannot set one's own in this version.
5. Another user's address is set as D19 says.
6. A verification link is redeemed only with that user's own session:
   the page asks to sign in, and a setter can never verify for the user.
7. `POST …/email/verify` sends the mail again.
   Setting and resending count together: 3 an hour and 6 a day per account.
8. A provider's verified address fills an empty one, or verifies the same one.
   It never replaces an address the user set.
   Each provider has a switch "its verified address counts",
   on by default (D6-A).
9. An integration's user has no address: it has no way in.
10. An address is a content column: no index, no filter, matched in Go.
11. The answer of a user holds `email`, `email_verified` and `email_pending`
    for the user itself and for who may set it, and for nobody else.
12. The address is saved, pending,
    also while mail is off or no public address exists,
    and the page says why no verification mail went.
13. A new pending address voids the link of the one before;
    when one takes effect, every other link of the user is dropped.
14. The routes that set it are in `askRoutes`
    and the ask table of `docs/api-v1.md`.

**Security, checkable:**

- [ ] only the user, and whom D19 names, can set an address
      (Block 9 adds the invitation's one exception);
- [ ] one's own address is set or removed only with `current_password`
      (and the factor's code) or a proof, never on a password mark;
- [ ] the old verified address stays in effect until the new one is verified,
      and gets notices for 7 days after;
- [ ] a verification link does nothing without that user's session;
- [ ] a provider with its switch off verifies no address;
- [ ] an unverified address receives its verification mail only
      (and, from Block 9, an invitation);
- [ ] an address is not shown to a role that cannot set it;
- [ ] no address is in an audit row or a change line of the log:
      `email` is in `routeSecrets` of each route that takes it;
- [ ] a scoped principal learns no address outside its own.

**Tests:**
set, verify, change, remove, resend, the limits of 3 and 6;
a session with a fresh password mark, without `current_password`, is refused;
a factor user without its code is refused;
the old address's 7 days on a `testkit.Clock`; the provider's switch;
a verification link without a session, and with another user's; with mail off;
`TestAskTableCoversRoutes`;
the provider's verified and unverified address; the matrix of who may set;
`TestNoIndexOnContent`; a restore of `users` brings the address back.

**Documents:**
`docs/api-v1.md` (with "The password asked again"), the OpenAPI file,
`docs/store.md`, `docs/ui.md` ("My profile", Users),
`docs/oidc.md` (the verified address), `README.md` if `massimo user` prints it.

**Fragment:**
`Added/mail-address.md`.

**Verification:**
the tests; the UI test of My profile; the Fable security review.

### Block 7: Security notices

**Delivers:**
a user with a verified address is told what changed on the account.

**Files:**

- new `internal/server/mail_notices.go`;
- `second_api.go` (`tellFactor`, `partingPush`) and `tellFactor`'s callers,
  `users_api.go`, `setupcode_api.go`, `setupcode_signin.go`, `oidc.go`.

**Design:**

1. Notices: password set, changed or removed; a one-time code given;
   the second factor set up, turned off, reset, its recovery codes renewed,
   a recovery code used, the code entry closed after wrong codes,
   a session unlocked by a one-time code (`unlocked`);
   a key made or re-keyed; a provider account linked or removed;
   the address changed or removed, to the old address.
   While `email_old` lasts, every notice goes to it too.
2. They hook into the functions that already make the change or tell it,
   `tellFactor` first, not into routes.
3. `tellFactor` gets no request today.
   Its signature gains the cause, the client's address and who acted,
   and every caller passes them.
4. `wrong_code` sends no mail: a stranger could fill a mailbox.
5. A notice carries no token, no code, no password and no link that acts.
   It says when, from which address, and by whom.
6. A user cannot turn them off.
7. The command line's changes send none: whoever runs it holds the box.

**Security, checkable:**

- [ ] no notice holds a secret;
- [ ] `wrong_code` queues no mail;
- [ ] a failing or absent mail never fails the change it reports.

**Tests:**
one per event, against the fake server, with its address and actor;
no mail without a verified address; the push behaviour unchanged.

**Documents:**
`docs/ui.md`, `docs/user-manual.md`.

**Fragment:**
`Security/mail-security-notices.md`.

**Verification:**
the tests; the Fable security review.

### Block 8: The request to a manager

**Delivers:**
a user who lost the second factor asks those who may reset it (D9-A).

**Files:**

- `internal/server/second_api.go` (the pending step), `mail_notices.go`,
  `server.go`, `audit.go`, `ui/src/api.d.ts`;
- `internal/server/ui/src/signin/`.

**Design:**

1. "Ask a manager to reset my factor": on the second step, for a user
   who proved its password, `POST /api/v1/login/second/ask`,
   with the pending step's id.
2. It mails those who may reset that user and have a verified address,
   once a day per user.
3. It changes nothing on the account and does not spend the pending step.
4. It is offered only where mail is on.

**Security, checkable:**

- [ ] the request needs a pending step, so a proved password;
- [ ] its limit holds, and its answer does not name the managers
      or say whether any has an address;
- [ ] the pending id is in no audit row (`routeSecrets`).

**Tests:**
who is mailed; the limit; no pending step, no mail;
the lockout behaviour unchanged.

**Documents:**
`docs/api-v1.md`, the OpenAPI file, `docs/ui.md`, `docs/user-manual.md`.

**Fragment:**
`Added/mail-ask-a-manager.md`.

**Verification:**
the tests; the Fable security review.

### Block 9: Invitations by mail

**Waits for AP Apartments' Block 15**, merged into `feat/mail`.
Invitations are not built on `feat/mail` or `main` today.
The block reads that plan's revision of the day for the route's shapes.

**Delivers:**
the maker types an address, and the server mails the invitation.

**Files:**
Apartments Block 15's route and invitation card;
`internal/server/mail_notices.go` or a file beside it,
`setupcode_signin.go` (`endCodeSignIn`), `mail_links.go`, `audit.go`,
`ui/src/api.d.ts`.
The builder names the rest from what is merged.

**Design:**

1. `POST /api/v1/invitations` takes an optional `email`.
2. A new or never signed-in guest: the address is stored unverified,
   and the mail carries the link with the one-time code.
   This is the one exception to D19:
   the maker of an invitation stores the address of a guest it made
   who has never signed in, and nothing else.
3. An existing user: the mail goes to its verified address only,
   with the link without a code.
   The typed address changes nothing.
   The card and the answer say one neutral text, whatever the user's address:
   "Mailed if this user has a verified address."
4. The address is verified as D20 says.
   With D20-A the mailed link alone carries an added key beside Apartments'
   `#invite=<code>&user=<name>`, holding a token of Block 5.
   The invitation page passes it on with the sign-in's last step
   (`endCodeSignIn`), which consumes it in the same transaction.
   That step is the user's own sign-in, so Block 6's item 6 holds.
   The builder settles the key's name from Apartments Block 15 as merged.
5. The maker's language is the mail's.
6. The mail says who invites and which apartments, as the sign-in step does.
7. Limits: 10 invitations a day per maker, and the recipient's limit:
   a guest may invite guests, and must not become a relay.
8. The mail's text is fixed: the maker adds no words of its own.
   The names in it are cut as Block 4 says.
   A mailed code lives 7 days at most, whatever `life` the maker chose.
9. The queued mail is cancelled when a new code replaces its code,
   and given up at the code's expiry.
10. Copy, QR and `mailto:` stay as they are (D10-A).
    While mail is off or no public address exists, no mail goes,
    the address is stored as above, the card says why,
    and Copy, QR and `mailto:` work as today.
11. A NOTE of this block records on AP Apartments that Apartments.D10-A is
    revised; that plan's file is not edited here.

**Security, checkable:**

- [ ] the maker learns nothing of an existing user's address;
- [ ] the address is in no audit row (`routeSecrets`);
- [ ] the verification token is only in the mailed link;
- [ ] the limits hold for a scoped maker;
- [ ] the code is in the sealed body only;
- [ ] a mailed code lives 7 days at most;
- [ ] a name in the mail becomes no link.

**Tests:**
the four states of Apartments Block 15 with an address; the limits;
D20's verification; mail off; a `life` over 7 days with an address;
URL-like display and apartment names.

**Documents:**
`docs/api-v1.md`, the OpenAPI file, `docs/ui.md`, `docs/user-manual.md`.

**Fragment:**
`Added/mail-invitations.md`.

**Verification:**
the tests; the UI test of the invitation card; the Fable security review.

### Block 10: Password reset, opt-in

**Delivers:**
where an owner turns it on, a user resets a forgotten password by mail.

**Files:**

- `internal/server/mail_api.go` (the settings `mail.reset` and the excluded
  roles), new `internal/server/mail_reset.go`,
  `features.go` or the answer the sign-in card reads;
- `internal/store/codepassword.go`; `audit.go` (`routeSecrets`),
  `ui/src/api.d.ts`, `internal/store/restore.go`;
- `internal/server/ui/src/signin/`, `internal/server/ui/src/mail/`.

**Design:**

1. Off by default.
   Turning it on asks the password.
2. `POST /api/v1/password-reset` takes a login name or an address.
   It answers `202` with one text, whatever the input,
   and looks the user up after the answer is out.
3. A mail goes to a user that is enabled and not ended, has a password (D22),
   a verified address, a role that is not excluded (D21),
   and has its factor where its role needs one
   (`userNeedsFactor`, `internal/server/second_marks.go`):
   else the mailbox holder enrols a factor of their own at the sign-in's set-up
   step.
   An address that several users share is answered as D23 says.
4. Limits: 3 an hour per account and per client address (an IPv6 client by its
   /64), and 3 reset mails a day per recipient.
   A request while the user's link is under 10 minutes old queues nothing:
   a stranger cannot replace the link the user just received.
5. The link lives 30 minutes, single use, its token kept as a hash (Block 5).
6. The page shows the name and a form; the button redeems.
   The new password is set as a one-time code's holder sets one:
   by OPAQUE registration, its first request to
   `POST /api/v1/mail-links/register` (Block 5),
   or typed where the server accepts that; it passes the same checks.
7. Redeeming ends sessions, and API keys as D24 says,
   mails a notice and does not sign in.
   The notice lists the linked provider accounts, which stay.
8. The factor is never changed.
   Its code is asked at redeem as D24 says, counted as at the sign-in,
   and at the next sign-in as ever.
   A one-time code asked beside the password after a manager's reset stays.
9. A new address is held as D25 says before a reset mail goes to it.
10. Requested, mailed and redeemed are recorded as D26 says.
11. The sign-in card offers "Forgot password?" by mail only where it is on;
    the one-time-code way stays beside it.
12. It is never offered without an `https` public address and a working host.
13. A restore of `settings` never turns reset on.

**Security, checkable:**

- [ ] known name, unknown name, excluded role: same status, same body,
      and no lookup before the answer;
- [ ] no user enumeration by timing, limit answer or error;
- [ ] a redeem never opens a session;
- [ ] a redeem never lifts, resets or replaces a second factor;
- [ ] a factor user is asked its code at redeem (D24);
- [ ] a user whose role needs a factor and has none gets no reset mail;
- [ ] every session of the user is gone after it, and every key as D24 says;
- [ ] `register` and `redeem` refuse where any condition of item 3 no longer
      holds, or the address differs from the one mailed;
- [ ] a restore never turns reset on;
- [ ] a used, expired or replaced link sets nothing;
- [ ] an excluded role gets no mail and cannot redeem an older link;
- [ ] turning reset off makes open links void;
- [ ] what was asked for is in no audit row or log line (`routeSecrets`);
- [ ] reset mails cannot use up the server's limit.

**Tests:**
each item above; the sign-in after a reset asks the factor;
each event of Block 5's item 11 voids the link;
a second request within 10 minutes; the hold of D25 on a `testkit.Clock`;
the page's flow in a UI test.

**Documents:**
`docs/api-v1.md`, the OpenAPI file, `docs/store.md`, `docs/ui.md`,
`docs/user-manual.md`,
with the warning that an account without a second factor is then as strong as
its mailbox.

**Fragment:**
`Added/mail-password-reset.md`.

**Verification:**
the tests; the Fable security review.

### Block 11: Closing review

**Delivers:**
a Fable review of the whole, after Blocks 1 to 10.

1. Every "Security, checkable" item is checked again on `feat/mail`.
2. The paths that cross blocks: an address changed while a link is queued,
   a user removed with mail waiting, a restore, a new `opaque.key`,
   a read-only store, mail switched off with links open.
3. The documents against the code: routes, settings, texts.
4. Findings are fixed in this block; what stays open goes into one NOTE.

**Files:**
what the findings touch.

**Tests:**
one per finding fixed.

**Documents:**
as the fixes need them.

**Fragment:**
none where nothing a reader sees changes;
else the fragment of the block concerned is amended.

**Verification:**
a manual CI run of `feat/mail` passes;
the review's report names each item as checked.

### What the plan must watch

- `feat/heatsource` holds no work of its own yet.
  `feat/mail` will need `feat/apartments` and `feat/heatsource` merged in.
- Block 9 waits for AP Apartments' Block 15.
- Links need the server's public address, which can be empty.
  A server reachable only at home gives links that work only at home.
- A measurement of a TLS handshake and a send on a Pi 1
  (`BenchmarkSend`) is an owner's check:
  the Pi is touched only on the owner's word.
- A merge of `main` into `feat/mail` keeps `packaging/line` at `0.24`.

### After this plan

**The second version (D11-A):**
notifications by mail on a stored event model with a kind,
a severity and deliveries, built on AP AlertsStored.
It escalates from toast to push to mail, with preferences per channel,
reminders, a digest and quiet hours.
It is a plan revision of its own, after AlertsStored has landed.

**XOAUTH2:**
for a personal mailbox as smarthost without an app password;
it fits behind the authentication interface of Block 1.

**HTML:**
a part beside the plain text, once a mail needs more than text.

**DKIM by Massimo:**
only if a smarthost in use does not sign.

**Bounces (D16-A, D18-A):**
an SMTP receiver for bounces a gateway forwards,
or a mailbox read by IMAP or POP3,
matched by the Message-ID or by a tag in the envelope sender.

## Proposed commit message

```
chore(aps): +Mail v1.0, +ANALYSIS Mail

AP Mail plans an SMTP client on the standard library, the settings, outbox, texts and single-use links over it, and by them a verified address, security notices, invitations and an opt-in password reset.

File-revision-v1: GUIDELINES/wip/2026-12-25_05-04_AP_Mail_smtp_client_and_account_mail.md::v1.0::2026-12-25::All::Eleven blocks; D1-A to D18-A taken, D19 to D26 open.
File-revision-v1: GUIDELINES/wip/2026-12-25_04-06_ANALYSIS_Mail_smtp_client_and_what_it_enables.md::v1::2026-12-25::All::The evaluation the plan rests on
Assisted-by: claude-code:claude-sonnet-5-6
```

## Change History

- **v1.0** (2026-12-25): First revision, from the owner's decisions D1-A
  to D18-A on the evaluation of 2026-12-25.
  Eleven blocks; D19 to D26 open.
