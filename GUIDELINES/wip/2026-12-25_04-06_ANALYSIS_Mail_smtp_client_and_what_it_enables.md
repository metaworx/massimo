# EVAL Mail: an SMTP client, and what e-mail enables

2026-12-25, for the owner. An evaluation only: no code, no plan, no commit.
Read at `main`, `origin/feat/apartments` and `origin/claude/alertsstored-v10`
by three read-only research passes; the facts the conclusions rest on were checked again by hand.

## TL;DR

- Massimo sends no mail today, by two standing decisions:
  Apartments D10-A ("the server sends no mail") and SecondFactor D27-A ("no codes by e-mail").
  Mail revises the first and should keep the second.
- A user has **no e-mail address** in the store. Mail needs one, verified, before anything else.
- The client is small: Go's standard library, no new dependency, the password sealed as every other secret is.
- The value is in three things no other channel can do:
  reaching a person who has no device signed in (invitations, guests),
  self-service password reset, and security notices out of band.
- The risk is in one thing: every recovery path by mail makes the account as strong as the mailbox.
  Recommended: reset by mail is opt-in and never lifts a second factor; e-mail is never a factor.
- "Signed" is recommended to mean: DKIM by the smarthost, and single-use links with expiry.
  S/MIME and OpenPGP cost much and show recipients little.
- Proposed first version: transport, settings and test mail, the address and its verification,
  security notices, invitations, opt-in password reset.
  Notifications, reminders and digests by mail are the second version, on a stored event model.

## 1. What is there today

| Subject | Fact | Where |
|---|---|---|
| A user's address | `users` has no e-mail column. The only address is `user_identities.email`, of a provider sign-in: assigned by a manager, or taken from the provider. No verified flag is stored. A local user has none. | `internal/store/migrations/store.sql` |
| Invitations | Planned, not built (Apartments Block 15): a guest user plus a one-time code; the page offers Copy, QR and `mailto:`. No request route for a new code. | AP Apartments on `feat/apartments` |
| Login names | Planned, not built (Apartments Block 14): a name may be an e-mail address, checked for syntax or MX, not for ownership. | same |
| Second factor | TOTP is on `main`: QR enrolment, ten recovery codes, a manager or `massimo user totp <name> off` resets it. E-mail as a factor was rejected, citing NIST SP 800-63B and OWASP. | `internal/server/second_*.go`, retired AP SecondFactor |
| Forgotten password | No self-service. "Forgot password?" opens the one-time-code tab; a manager or `massimo user passwd` on the box gives the code. | `docs/ui.md` |
| One-time codes | `setup_codes`: one per user, 7 days, single use, kept as an HMAC under a sealed key. The pattern for a mailed link. | `internal/store/setupcodes.go` |
| Secrets | Sealed in the store: AES-256-GCM, key derived from `opaque.key`. Provider secrets, backup targets, the push key and second factors use it. The API returns a flag, never the secret; the audit replaces secret fields. | `internal/store/secret.go`, `internal/server/audit.go` |
| Notifications | `internal/notify`: a kind and data, no text, **no severity**. State and deduplication (30 min per kind and device) are in memory. Only a user with a push subscription is a recipient. No quiet hours, no escalation, no record of what was sent. | `internal/notify/` |
| Push | Web Push with a 24 h life. The service worker shows a toast if a page is focused, else a system notification. Texts are rendered in the client. The Android app has no notification code yet. | `internal/push/`, `ui/sw.js` |
| Preferences | A switch and a delay per kind, per user. No choice of channel. Language is a user setting, default "auto" (the browser's), so the server may not know it. | `ui/src/notify/` |
| Alerts | AlertsStored (planned, 0.21) keeps an open alert on its log row, with per-person seen marks. | AP AlertsStored |
| A retry that survives a restart | The server's own backups: state and next try in the store. The pattern for an outbox. | `internal/server/serverbackups.go` |
| The server's public address | `MASSIMO_PUBLIC_URL`, else the proxy certificate's single host. It can be empty. | `internal/server/app_link_api.go` |
| Outbound "test" action | The backup target's test: capability `backup.server`, no rate limit, no refusal of private addresses. | same |

KeyLife, which the task names for the password, is about API keys' life.
The mechanism the password needs is the sealing above (AP SealedSecrets).

## 2. (a) Where e-mail helps features that exist or are planned

| Feature | What mail adds | Worth |
|---|---|---|
| Guest invitation (Apartments Block 15) | The server sends the link; the inviter types an address instead of copying a link into their own mail. A reminder before the code ends. | high |
| A stay's end (Apartments) | "Your access ends tomorrow" to the guest; "the stay ended" to the host. | medium |
| A user's creation | The one-time code reaches the user without the manager passing it on. | high |
| Integration users | None: they have no way in and nobody reads for them. Their integration's failures go to whoever manages integrations. | none |
| Alerts (AlertsStored) | An open alert nobody has seen for a time reaches someone. This is the "unseen" signal escalation needs. | high |
| Server backup failed | Today a toast and a push, to those who have a device signed in. Mail reaches the owner who has none. | high |
| Local store backup failed, certificate expiring | Neither is notified today at all (log only). Both are operator mails by nature. | high |
| Update available | A mail for a security release; the rest in a digest. | low |
| Battery low, link error | A reminder when it has lasted days, not the first report. | medium |
| Cube offline, frost | A mail when it lasts and nobody has seen the push. | medium |
| HeatSource | Nothing of its own: it has no guests, alerts or notifications in its plan. A unit's fault would be an ordinary alert. | none |
| Server announcements | No such feature exists (`internal/announce` is mDNS). Mail would be its only channel to people who never open the page. | later |

## 3. (b) What only e-mail makes possible

1. **A verified way to reach a person outside the house's devices.** Everything below rests on it.
2. **Self-service password reset.**
3. **Security notices out of band**: "your password was changed", "your second factor was reset",
   "a key was made in your name". They are useful exactly when the attacker holds the session.
4. **Invitations the server delivers**, and reminders of ones not accepted.
5. **Notifications to a user with no push subscription** (no app, a browser that refuses push).
6. **Digests**: a daily or weekly summary has no place in a toast or a push.

### E-mail and the second factor

| Use | What it would be | Security cost | Recommendation |
|---|---|---|---|
| A code by mail as the second factor | A six-digit code mailed at sign-in | The mailbox is usually open on the same device, often behind the same or a reused password, and readable by the mail provider. It proves no possession. Where reset is by mail too, the mailbox alone is the whole account: two factors become one. | **No.** SecondFactor D27-A stands. |
| Recovery of a lost TOTP device by mail | A mailed link that removes the factor | The factor is then worth what the mailbox is worth. An attacker with the mailbox removes it and signs in with a reset password. | **No.** Recovery codes, a manager, or the command on the box, as today. |
| Mail around the second factor | A notice when a factor is added, reset or a recovery code used; a mailed request to a manager, "please reset my factor" | None: it adds a witness and removes nothing. | **Yes.** |
| Password reset by mail | A single-use link, short life | Without a second factor the account is as strong as the mailbox. With one, the reset replaces the password only and the factor is still asked. | **Opt-in**, off by default; rules below. |

Rules for a reset by mail, if it is built:
the answer is the same whether the name exists or not;
the link does not sign in, and never lifts a second factor;
it ends every session and key of the user and mails a notice;
it is single use, 30 minutes, kept as a hash;
opening it shows a page and only a button consumes it, because mail scanners follow links;
limits per account and per address; and a role can be excluded (the owner has the command on the box).

## 4. (c) Reminders

| What | First | Again | Form |
|---|---|---|---|
| Battery low | after 3 days still low | weekly | digest |
| Window open | after 2 hours, sooner under frost | once more after a day | single |
| Cube offline | after 1 hour unseen | daily; one mail when it is back | single |
| A vacation's end | the day before | no | single |
| A command not confirmed | next digest | while open | digest |
| An API key's end date | 14 days before | 3 days before | single, to the key's owner |
| A key's idle limit | 7 days before | no | single |
| Certificate | 14 days before, only when the renewal has failed | 7 days, 1 day | single, to the operator |
| Server backup failing | at the first failure after its retries | daily; one mail when it works | single |
| Invitation not accepted | to the inviter, 2 days before the code ends | no | single |
| Invitation, to the invited person | at half the code's life | never a second | single |
| A stay's end | the day before | no | single |
| Update | weekly; a security release at once | no | digest |

- **Digest**: daily at an hour the user sets (07:00 by default), or weekly. Only what is still open goes in.
- **Single mails** are for what needs a person today.
- **Quiet hours**, per user, 22:00 to 07:00 by default: they hold push, and defer mail to their end.
  Frost, a long Cube outage and security notices pass.
- **A cap** per user and day (ten); above it the rest waits for the digest.

## 5. (d) One model for toasts, push and mail

**Today** a notification is made in memory and goes to the open pages' streams and to push at once;
the page and the service worker decide between a toast and a system notification.
Nothing knows whether anyone saw it, and nothing survives a restart.

**Proposed:**

- **An event** has an id, a kind, a severity, a subject (Cube, room, device, user), a time,
  and a state: open or settled. It is stored, so that a restart and a later mail can refer to it.
  Where it is an alert it is AlertsStored's log row, not a second record.
- **Severity**, four values: `info`, `warning`, `urgent`, `security`.
  Each kind has a default; today's kinds map without change in behaviour.
- **Preferences** per user and kind: each channel on or off, and the delay before mail.
  The defaults follow the severity, so a user sets nothing to get sensible behaviour.
- **Escalation**, one ladder:

  | Step | When | Channel |
  |---|---|---|
  | 1 | at once | toast in every open page |
  | 2 | at once, if no focused page showed it | push |
  | 3 | still unseen and still open after the delay | mail |

  Delay by default: `urgent` 15 minutes, `warning` 4 hours, `info` the digest only.
  `security` skips the ladder: mail at once, always, beside the toast.
- **Seen** is any of: a focused page showed the toast and said so; the push was opened;
  the alert was marked seen; the event settled (the window closed). A seen or settled event sends no mail.
- **Deduplication**: every channel carries the event's id. A delivery row per event, user and channel
  says what went out, so the same event is never sent twice on one channel,
  and events of one subject within a few minutes go in one mail.
- **A user without an address** gets steps 1 and 2 as today, and the alert in the page at the next visit.
  Reset by mail is not offered to them. Their page says once that an address would add mail.
  A security notice then goes by push and into the log only.
- **A user without a subscription** becomes a recipient for the first time, by mail.

**The address.** A new address on the user, with the time it was verified.
The user sets it themself; a manager may set it too.
Either way only a verification mail goes to it until its link is used.
An address a provider reports as verified counts as verified.
An invitation's address is verified by redeeming the invitation.
Where login names are addresses (Apartments Block 14), the name is the default, still unverified.

## 6. (e) The client

| Subject | Assessment |
|---|---|
| Library | Go's `net/smtp`, `net/mail` and `mime` suffice: STARTTLS, AUTH PLAIN, and implicit TLS by a TLS dial handed to the client. AUTH LOGIN is some twenty lines. The package is frozen, not deprecated. It sets no timeouts: the client sets deadlines on the connection. |
| Ports | 587 with STARTTLS **required**: a server that does not offer it is refused, never continued in clear. 465 with implicit TLS. |
| Certificate | Always verified, TLS 1.2 at least. No switch to turn it off. A private smarthost is served by naming its CA file. Clear text only to a loopback address, for a mail server on the same box. |
| XOAUTH2 | Matters only for a personal Gmail or Microsoft 365 mailbox used as the smarthost without an app password. It needs an OAuth client per provider and token refresh. Not for the first version; the authentication is built as an interface so it can follow. Which providers still take a password is to be checked when the plan is written. |
| The password | Sealed in the store, as a backup target's is. The API returns "set" or "lost"; the audit replaces it; the SMTP conversation is logged at Debug with the AUTH lines removed. Not in the settings file, which holds its secrets in clear. |
| Queue | An outbox table, one worker, serial. Retry after 1 min, 5 min, 30 min, 2 h, 6 h; given up after 24 h, or at its link's expiry if sooner. A permanent refusal (5xx) is not retried. A queued mail that carries a link is sealed, and deleted once sent, so no token rests in the store in clear. A failing smarthost raises an alert for the operator. |
| Limits | Per server (30 an hour, 200 a day by default, below most smarthosts' own), per recipient (10 a day), and per trigger a stranger can pull (a reset request: 3 an hour per account and per address). |
| Bounces | **None are seen.** A smarthost accepts the mail and bounces it later, to the sender's mailbox. Massimo sees only a refusal during the conversation. So the sender address must be a mailbox somebody reads, and an address is known good only by its verification. |
| Templates | Go's `text/template`, embedded, in the six languages, their keys held to all six by the test that holds the UI's. The server renders text for the first time: today all text is the client's. The language is the user's setting; for "auto" the server records the language the page last used. |
| Body | Plain text only at first: nothing to inject into, no remote content, every client shows it, and a link is visible in full. HTML beside it can follow. Names put into headers are encoded and stripped of line breaks. |
| Headers | `Message-ID`, `Date`, `Auto-Submitted: auto-generated`, and for notifications a link to the preferences. |
| Privacy | A mail names rooms and states and passes the smarthost's operator. The settings page says so. |
| Dependencies | None with the standard library. Should one be wanted later: `wneessen/go-mail` (MIT), `emersion/go-msgauth` for DKIM (MIT), `ProtonMail/go-crypto` for OpenPGP (BSD-3-Clause). All fit AGPL-3.0-or-later; the credits test catches an addition. |
| Pi 1 | Expected to be easy: one TLS handshake per batch, serial sending, small text. Not measured; the client's block measures a handshake and a send on the Pi 1 test box. |
| Settings page | A section "E-mail": host, port, mode, user, password, sender name and address, reply address, limits, and a warning where the public address is empty, since links need it. |
| Test mail | Sends to an address typed in, shows the server's answer (code and first line), is limited and audited. It opens a connection to a host the caller names, as the backup target's test does. |
| Capability | A new one, `mail`, for the owner alone and outside what an integration can hold. `settings` is within an integration's reach, and whoever sets the smarthost reads every reset link. The password is asked for the change, as for other changes that give access. |

### What "signed" can mean

| Meaning | What it gives | Cost | Recommendation |
|---|---|---|---|
| DKIM by the smarthost | The mail passes SPF and DMARC and is not spam. The sender address must be one the smarthost may send for. | Nothing in Massimo; a line in the documents. | **Yes.** |
| DKIM by Massimo | The same, where the smarthost does not sign. | A key on the box, a DNS record the owner publishes, canonicalisation code or a library. | Only if a smarthost in use does not sign. |
| S/MIME | Some clients show a signed mark. | A certificate for the sender address from a public authority, renewed yearly; one from Massimo's own CA shows a warning instead. A CMS library. The key on the box. Web mail mostly shows nothing. | No. |
| OpenPGP | A signature a recipient with the key and the tool can check. | A key to publish and keep; a library. Most recipients see an attachment they do not understand. | No. |
| Signed links | An invitation or reset link nobody can forge, that ends and works once. | Small: the one-time-code pattern exists. A random token kept as a hash does it; a self-contained HMAC token adds nothing once single use needs a row anyway. | **Yes.** |

## 7. Open decisions

- **D1. The plan's name**
  - **A (recommended).** `Mail`: short, and what commits will cite.
  - **B.** `Outbox`: names the queue, not the feature.
- **D2. What "signed" means for the first version**
  - **A (recommended).** DKIM by the smarthost, and single-use links: covers forgery and spam at no key cost.
  - **B.** A plus DKIM by Massimo: a key and a DNS record, needed only for a smarthost that does not sign.
  - **C.** S/MIME or OpenPGP on the body: a certificate or key to keep, and most recipients see nothing.
- **D3. Library**
  - **A (recommended).** The standard library: no dependency, the project's rule.
  - **B.** `go-mail`: XOAUTH2 and more ready-made, one more module to track.
- **D4. XOAUTH2**
  - **A (recommended).** Later, behind an interface: PLAIN and LOGIN serve every smarthost made for the purpose.
  - **B.** In the first version: an OAuth client per provider, for personal mailboxes as smarthost.
- **D5. Clear text and unverified certificates**
  - **A (recommended).** Never, but clear text to loopback and a CA file for a private smarthost.
  - **B.** A switch to turn verification off: one click from sending a password in the open.
- **D6. Where the address lives**
  - **A (recommended).** On the user, verified by a link; a provider's verified address counts.
  - **B.** The login name is the address (Apartments Block 14): no new field, but a name is not verified and not every user has one.
- **D7. Password reset by mail**
  - **A (recommended).** Opt-in, off by default, never lifts a second factor, a role can be excluded.
  - **B.** On by default: convenient, and every account without a factor is as strong as its mailbox.
  - **C.** Not built: the manager's one-time code stays the only way.
- **D8. E-mail as a second factor**
  - **A (recommended).** No; SecondFactor D27-A stands.
  - **B.** Allowed where no factor is required: weaker than TOTP and it invites the collapse described above.
- **D9. A lost TOTP device**
  - **A (recommended).** No recovery by mail; mail carries the notice and the request to a manager.
  - **B.** A mailed link removes the factor: the factor is then worth the mailbox.
- **D10. Invitations**
  - **A (recommended).** The server mails them where an address is given; Copy, QR and `mailto:` stay. This revises Apartments D10-A.
  - **B.** The owner keeps sending them: Apartments stays untouched, and mail's best use is left out.
- **D11. How mail joins the notifications**
  - **A (recommended).** The stored event model of section 5, in a second version, on AlertsStored.
  - **B.** Mail as one more sink of today's `notify`: quick, but one event arrives three times and nothing knows it was seen.
- **D12. Body**
  - **A (recommended).** Plain text only.
  - **B.** Plain and HTML: nicer, with an injection surface and twice the templates.
- **D13. Who may configure it**
  - **A (recommended).** A new capability `mail`, owner only, password asked.
  - **B.** `settings`: no new capability, and an integration could redirect reset mails.
- **D14. Release facts** (from the session "RELEASES", its proposal, not yet the owner's word)
  - **A (recommended).** As proposed: fragments in `CHANGELOG.d/0.24/`; `packaging/line` set to 0.24 with the first fragment; migrations numbered provisionally after the base's last and moved to the 07xx block at the merge into `main`.
  - **B.** Another block or line: name it.
- **D15. The first version's scope**
  - **A (recommended).** Section 8 below.
  - **B.** Everything, notifications and reminders included: one long plan resting on AlertsStored before it has landed.
  - **C.** Transport, settings and test mail alone: nothing a user notices.

## 8. Proposed scope of the first version

In: the client; the settings section, the sealed password, the capability, the test mail;
the outbox with retry and limits; templates in six languages, plain text;
the address and its verification; single-use links;
security notices; invitations by mail; password reset, opt-in.

Out, for the second version: the stored event model, mail as an escalation step, per-channel preferences,
reminders, digests, quiet hours.
Out altogether unless decided otherwise: e-mail as a factor, recovery of a factor by mail,
S/MIME, OpenPGP, DKIM by Massimo, XOAUTH2, HTML, bounce handling.

## 9. Rough blocks

| # | Block | Rests on |
|---|---|---|
| 1 | The client: STARTTLS and implicit TLS, PLAIN and LOGIN, deadlines; a fake SMTP server in the test kit; a Pi 1 measurement | |
| 2 | Settings: the section, the sealed password, capability `mail`, the audit's redaction, the test mail | 1 |
| 3 | The outbox: table, worker, backoff, limits, the alert when the smarthost fails | 1 |
| 4 | Templates: six languages, the user's language known to the server, header safety | 3 |
| 5 | The address: field, verification mail, the provider's verified address | 3, 4 |
| 6 | Single-use links: token, expiry, the page with its button, the public address | 5 |
| 7 | Security notices: password, second factor, keys | 5 |
| 8 | Invitations by mail, and the inviter's reminder | 6, Apartments Block 15 |
| 9 | Password reset, opt-in | 6, 7 |
| 10 | Documents' sweep, the security review of the credential, token and recovery paths | all |

Each block carries its documents and its changelog fragment.
Second version: the event model and deliveries; mail as the third step; preferences per channel;
reminders, digest and quiet hours.

## 10. What the plan must watch

1. `feat/heatsource` holds no work of its own yet: its tip is an ancestor of `feat/apartments`,
   360 commits behind it. `feat/mail` is cut from it as asked, and will need both merged in.
2. Block 8 rests on Apartments Block 15, which is not built. Until it is, the invitation block waits.
3. The second version rests on AlertsStored, planned for 0.21.
4. A link in a mail needs the server's public address. A server reachable only at home gives links that work only at home.
5. The plan's name was not checked against retired plans' names; `check-plans.sh` does that when the plan is written.
