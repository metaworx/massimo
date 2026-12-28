# EVAL IncidentTools: a maintenance mode, and invalidating all passwords or addresses

Written 2026-12-26 for the owner's two questions of that day,
asked while reviewing AP Mail v1.0:

1. Should there be a switch that turns off all logins and proxies (a maintenance
   mode), switchable from the command line?
2. Should there be a button that invalidates all e-mail addresses
   or all passwords at once?

Read on `main` as of "merge: maint/0.20 into main,
with the 0.17 line's note of the announcement fix",
and AP Mail v1.0 on its unpushed block branches (read only).
Nothing was built and nothing was run.
No plan exists for this; section 5 proposes one, named `IncidentTools`.

## 1. Short answer

- **Question 1: yes.**
  A maintenance mode of the running server, switched on the box.
  It closes the API, the sign-ins, the streams and the Cube proxies,
  and keeps the server's own connection to each Cube.
  That last point is what stopping the service cannot give:
  a stopped server frees each Cube's one connection to whoever is on the network.
- **Question 2, passwords: yes, in three steps** an owner picks from:
  end all sessions; also remove all passwords and one-time codes;
  also end all API keys.
  As a command on the box first, as an owner's button after it.
  One part exists already and is too heavy for this:
  `massimo store new-key` removes every password,
  but changes the box's keys too.
- **Question 2, addresses: no, not as asked.**
  An address marked unconfirmed receives no security notice,
  so the users would go untold exactly when it matters.
  What the incident needs is that mail is no way in for a while:
  turn reset by mail off (AP Mail's Block 10 has that switch),
  and, as a later block, "confirm your address again",
  which keeps the notices and holds only the reset.
- **A plan of its own**, in two stages:
  what needs no mail can go into `main` ahead of Mail;
  what touches addresses, notices and reset by mail follows Mail (0.24).
- 16 decisions for the owner are in section 4, D1 to D16.

## 2. Question 1: a maintenance mode

### 2.1 What "all logins and proxies" covers here

The server has three authentication modes (`docs/api-v1.md`, "Authentication"):
`users` (a key is needed), `open` (a store without a regular user:
the local network may do everything) and `legacy` (no store).
Every API request passes one place,
`Server.authorize` behind the `api()` wrapper (`internal/server/auth.go`),
the open mode and the routes without a sign-in included.
That one place is where a maintenance mode refuses.

| Way in | Today | In maintenance mode |
|--------|-------|---------------------|
| Password sign-in (`/login/start`, `/finish`, `/login`, `/login/second`) | open to anyone who reaches the server | refused |
| One-time code (`/login/code`) | the same | refused |
| Sign-in through a provider (`/login/oidc/…`, the callback) | the same | refused, the callback too |
| Sessions (bearer, 30 days from last use) | valid until ended | refused, not ended (D5) |
| API keys, a phone's kept login (`/login/key`), an integration's key | valid until ended | refused, not ended (D5) |
| `MASSIMO_API_TOKEN`, the settings file's owner key | applied every 5 s; the API cannot end it | refused (D4) |
| Integration requests (`/integrations/requests`, no sign-in) | anyone may ask, an owner approves | refused |
| The open mode's local network | everything | refused |
| The home handover, mailed links, reset by mail (Mail) | by their own rules | refused |
| Event streams (`/cubes/{sn}/events`) | checked every 30 s and on a nudge | ended at the switch |
| The page's files (`/`, `/ui/*`, `sw.js`) | served without a sign-in | served: the page says what is going on |
| `/healthz`, `/ca.crt`, key statements, the server proof | no sign-in | answered: a phone must still know its server; `/healthz` says `maintenance` |
| Revoking a key by its code (`POST /tokens/revoke`, no sign-in) | open | answered: it only ever closes a door |
| The Cube proxies (TCP 62910 per Cube) | **no sign-in at all**, as a Cube has none; a client may write, pair and delete | listeners closed, clients dropped |
| Discovery answers (UDP 23272) for the proxies | answered | silent, as while a Cube is lost |
| The app's connect page | lists the server, signs in | lists it as in maintenance |

The proxies are the widest door of all:
the original software, Home Assistant's own MAX! integration
and every `massimo` Cube command connect there without a key.
A mode that closed the sign-ins and left the proxies would close the lesser half.

### 2.2 What keeps working

- **The heating.**
  The Cubes keep their week programmes,
  and an RT or WT in auto follows its programme by its own clock.
  The server is not needed for that today.
  That changes with AP HeatSource (0.23), where the server drives a heat source:
  the mode must never stop such a job.
  It stops doors, not work.
- **The server's connection to each Cube.**
  Kept, with its polling and its refresh.
  A Cube serves one client:
  while the server holds it, nobody else on the network gets in.
- **The server's own work**, all of it (D8):
  polling, the reset of transmit errors,
  the re-sends of orders given before the switch,
  battery evaluation, the automatic Cube backups, the server backup at 03:30,
  the update check and the night update where it is on,
  certificate renewal, the mDNS announcement, pushes, and Mail's outbox,
  so that security notices still go out.
- **The command line on the box** where it opens the store itself:
  `massimo user …` (a new password, a one-time code, disable, revoke,
  the second factor), `massimo store info`, `store backup <file>`,
  and with Mail `massimo mail off`.
- **Not, unless D4 says otherwise:**
  - the commands that go through the API with the settings file's key:
    `store backup` to a target, `store backups`, `push`, `pull`,
    and `store restore` while the server runs (stopped,
    it restores offline as today);
  - the Cube commands, which go through the proxy:
    `status`, `watch`, `cube …`, `backup`, `restore` of a Cube.
    They cannot fall back to the Cube either, since the server holds it.

### 2.3 What exists today that comes close

| Means | What it does | What it lacks |
|-------|--------------|---------------|
| `systemctl stop massimo` (or `launchctl bootout`, `sc stop`) | everything off; a clean stop says `q:` to the Cube | frees every Cube to any client on the network; no backups, no supervision; the page is simply gone; `Restart=on-failure` and a reboot bring it back |
| `massimo serve -proxy off` | no proxy listeners for that run | a start option, not a switch; the API stays open |
| `massimo user disable <name>` | that user's sessions and keys answer 403 and work again on enable | one user at a time; the last owner cannot be disabled; the proxies stay |
| `massimo user revoke <name>` | ends that user's sessions and keys | one user at a time; the user signs in again at once |
| The setting `auth.password_login` | turns off the plain-password paths | OPAQUE, providers, keys and codes go on |
| A provider's `enabled`, a role's or integration's disable | that one door | each alone |
| The failure limiter | 5 minutes of 429 after 10 failures a minute | against guessing, not against a known password |
| `massimo store new-key` | removes every password, ends sessions and codes | service stopped; new box keys; section 3.1 |

There is no maintenance, read-only or "nobody signs in" mode,
and `/healthz` has no state to tell.

### 2.4 The options

**A.
Document "stop the service".**
No code.
It is the wrong tool for an incident on the local network:
the Cubes are then open to the very network the incident is on.
And the reflex that goes with it, pulling the box's network cable,
is the one case with a known cost:
on firmware 1.1.3 a Cube keeps the server's dead connection and refuses it
afterwards, for 41½ minutes in one measurement (`docs/cube-protocol.md`,
"Lessons from the hardware days").

**B.
The smallest useful version (recommended).**

- `massimo maintenance on|off|status`, run on the box as the service user.
  It writes a setting in the store, beside a running server,
  as `massimo user` and Mail's `massimo mail off` do.
  The API never takes that setting, and a restore never brings it (D3).
- The mode survives a restart, a crash and an update.
  A mode that a reboot lifts would open the doors at the worst moment.
- Every API route answers `503` with the code `maintenance`,
  but for the few rows of 2.1 that stay.
  `503`, not `401`: the page drops its session on a `401`
  and an integration may discard its key; on a `503` both keep them and wait.
- Streams end; proxy listeners close, their clients are dropped,
  discovery goes silent.
  The server's Cube connections are not touched.
- The page shows one card: the server is in maintenance, nothing to enter.
  The app's connect page reads `/healthz` and says the same.
- One audit row for on and one for off (no user, remote `cli`),
  a log line at each start while it is on, with its alert for owners.
- Nobody is let in, an owner neither (D4).
  Everything an incident needs is on the command line.
- `legacy` (no store) has no setting to write: there the service is stopped.

Cost: the choke point, the proxy and discovery switch at run time
(today the listeners are set at start),
the stream's end, one card, the command, the documents.
My estimate: three blocks.

**C.
The fuller version** adds, each on its own:

1. An owner's **button to switch it on** (Maintenance page, password asked,
   owner alone, not through an integration).
   For the owner who is not at the box.
   Off stays on the box: a stolen owner session must not lift it.
2. **The box's own key from the box itself** stays valid (D4-B),
   so that `store backup`, `push`, `pull` and a running restore work.
3. **A proxy on loopback** for the box's own Cube commands.
4. **A text** the owner gives (`-message`), shown on the card.
5. **A timed end** (`-for 2h`): for planned work.
   For an incident it is a trap, so never the default.
6. **Radio held too**
   (D8-B): the server's re-sends wait.
7. **On with an action**:
   `maintenance on -end-sessions`, section 3.

### 2.5 Risks

- **Locking oneself out.**
  Only with the button of C.1: an owner without a shell on the box
  switches it on and cannot switch it off.
  The button's text has to say it, and name the command.
  With B alone the person switching is on the box already.
- **A box nobody can get onto.**
  Whoever cannot run a command on the box cannot recover a lost owner password
  today either; the mode adds no new case.
  A broken store is restored offline, as today, and the mode is not restored.
- **The phone's own server** (the app hosts one) has no command line.
  There the app's screen is "the box".
  The plan has to give it the switch, or leave the mode out there.
  Not checked in the code; an open point for the plan.
- **The proxies and the Cube's lockout.**
  Dropping a proxy client closes that client's socket alone.
  The server's connection to the Cube stays, so nothing here causes the lockout.
  The lockout follows an unclean drop of the server's own link,
  which is what option A's cable pull risks.
- **The original software** reads its replies in order and is simply cut.
  It finds no Cube until the mode ends: it cannot reach the Cube directly,
  since the server holds it.
  That is the point, and the card should say it.
- **Home Assistant** shows its devices as unavailable for the time.
- **The name.**
  The page already has System settings → Maintenance,
  and the log has `locked_out` for a sign-in lockout.
  "Maintenance mode" is the owner's word and reads well beside that page (D2).

### 2.6 Recommendation

Build B.
Take C.1 (the button to switch on) and C.2 (the box's key) as later blocks
of the same plan; leave C.3 to C.7 until somebody misses them.

## 3. Question 2: invalidating all passwords, or all addresses

The case: credentials may be known to an attacker.
Three different things may be known, and each has its own answer.

| What may be known | What ends it | Exists today |
|-------------------|--------------|--------------|
| A session token | end all sessions | per user (`user revoke`), not for all |
| Passwords | remove all passwords, end the open one-time codes | per user; for all only inside `store new-key` |
| What a stolen session could make: API keys, a phone's kept login, an integration's key | end all keys | per user |
| The store's file or the key file | `massimo store new-key` | yes |
| A provider's account | disable the provider, at the provider change the password | yes |
| A mailbox | turn reset by mail off | with Mail's Block 10 |

### 3.1 What exists

- `massimo store new-key`
  (AP ServerTrust; `docs/store.md`, "A new key"): service stopped;
  removes every user's password record, ends all sessions and one-time codes,
  keeps API keys, second factors, recovery codes and provider links.
  It also makes a new CA and a new signing key and retires the push key:
  phones must follow or add the server again.
  Right for a stolen key file, far too much for a guessed password.
- Per user: `massimo user passwd`, `revoke`, `totp off`, `disable`;
  "end my other sessions and keys" on one's own profile.
- A password set by somebody else ends the user's sessions and leaves the keys.
- No route and no command ends all users' sessions, passwords or keys.

### 3.2 "Invalidate all passwords": what it has to mean

- **The password itself.**
  With OPAQUE the server keeps a record, not a password.
  "Must change at the next sign-in" is no answer:
  whoever knows the password signs in first and changes it.
  Invalidating is **removing the record**, for every user, removed users too,
  the version 1 records as well.
  `new-key` already has that statement.
- **One-time codes** that are open end:
  a stolen manager session could have made one for any account.
- **Sessions** end.
  Without that, a removed password changes nothing for whoever is signed in
  already.
- **API keys** are a step of their own.
  They are random and were never typed by anyone,
  but a stolen session can make one, and it outlives the session.
  Ending all of them cuts every integration and every phone's kept login,
  which must each be set up again.
  So: offered, not forced (D9).
- **`MASSIMO_API_TOKEN`** cannot be ended by the server:
  it is applied from the settings file every 5 seconds.
  The command says so and names the file; the owner changes the line.
- **Second factors and recovery codes stay.**
  They are sealed under the key file, and removing them makes accounts weaker.
  The one-time-code sign-in asks the factor first,
  so a user with a factor is still protected by it.
- **Provider links stay.**
  The provider's password is not ours to change.
  But a stolen session with a known password can link the attacker's account.
  The command therefore **lists** what was added since a time the owner gives:
  keys, provider links, factors, users, role changes (and addresses, with Mail).
  Removing is the owner's decision, row by row, with the tools that exist.

### 3.3 How the users get back in

| Way | Who | Notes |
|-----|-----|-------|
| A provider | whoever has a linked account | unchanged by all of this |
| A one-time code from a manager or owner | everybody below them | 7 days, one use; the factor is asked first |
| `massimo user passwd <name> [-code]` | anybody, by whoever is on the box | the way for the owner |
| Reset by mail (Mail's Block 10) | **nobody, as the plan stands** | below |

- **Reset by mail does not help as planned.**
  It is off unless an owner turned it on,
  it excludes `owner` and `manager` (Mail.D21-D),
  and by Mail.D22-A a user **without a password gets no reset mail**.
  After a mass removal that is every user.
  If reset by mail is to be a way back, the removal has to leave a mark,
  "had a password until the invalidation", that Block 10 accepts (D11).
  Where the mailboxes may be known too, it must stay shut.
- **The only owner.**
  The rule that protects the last owner covers disabling, removing and demoting,
  not a removed password.
  An owner with no password, no provider and no key is locked out
  until somebody runs a command on the box.
  So the command, run on the box, **prints a one-time code for each enabled
  owner** when it is done.
  From the page, the owner who presses the button is spared:
  their session stays, and the dialog asks for a new password of their own
  in the same step (D12).
- **Before it runs**, the command or dialog says how many users have which way
  back: a provider, a manager who can give a code, or the box alone.

### 3.4 "Invalidate all e-mail addresses"

What AP Mail stores per user (Block 6):
the address in effect with the time it was verified, a pending one,
and the old one, which receives security notices for 7 more days
and is good for nothing else (Mail.D34-A).
An unverified address receives its verification mail and nothing else.

| Form | Effect | Verdict |
|------|--------|---------|
| Remove all addresses | no notices, no reset, every user types it again | loses the notices when they matter; no |
| Mark all unverified | the same, but the address is kept: no notice goes to it, reset is off, a verification mail goes out to each | the same loss; and a verification link needs the user's own session, so a user whose password was also removed cannot even confirm; no |
| Turn reset by mail off | mail is no way in; notices go on; open reset links are void | exists with Block 10, costs nothing; **yes, first** |
| "Confirm your address again" | per user: notices go on, reset is held until the user, signed in, confirms by a mailed link | the form that fits; a later block |
| Roll back addresses changed since a time | an address set during the incident loses its effect | useful, deep in Mail's rules; left open |

- Mail's own rules already cover much of the case:
  one's own address is set only with the current password and the factor's code,
  a new one is verified only in the user's own session,
  the old one is told for 7 days,
  and a new address gets no reset mail for 24 hours (Mail.D25-A).
- What they cannot cover is an attacker who knows the password:
  that attacker passes the first check.
  The answer to that is section 3.2, not the address.
- "Confirm again" needs one new state on the user (verified, to be confirmed),
  which is Mail's table and Mail's rules.
  It belongs after Mail has shipped,
  as a block of this plan or of Mail's second version;
  the session "E-mail" should say which.

### 3.5 With a restore, and with Mail's switch

- **A restore of the users undoes a removal.**
  The `users` scope brings the backup's password records.
  A backup from before the invalidation brings back the very passwords that were
  removed.
  Sessions are never restored; passwords are.
- The store has the pattern for this:
  a backup from before `new-key` is restored *restricted*,
  with nothing that lets someone in (`docs/store.md`,
  "A backup from before the box's key").
  The same latch fits here:
  the time of the last invalidation is kept in a setting no restore touches,
  and a backup older than it restores no password record and no one-time code
  (D14).
- **Addresses.**
  The owner chose that a restore takes the backup's address state as it is
  (Mail.D36-B).
  With "confirm again" that would lift the hold: the backup says "verified".
  The narrow amendment: from a backup older than the invalidation,
  a verified address comes back as "to be confirmed" (D14).
  Until "confirm again" exists there is nothing to amend.
- **Mail's wish of today, mail off after a restore with a warning**
  (offered there as Mail.D37), would cover the mail side by itself.
  Block 10 already says that a restore never turns reset on.
- **Mail's on/off switch.**
  None of the commands here needs mail.
  With mail off no notice goes out,
  so the telling cannot rest on mail alone (D15).
  An address is saved, pending, while mail is off; that stays.

### 3.6 Buttons, commands, or both

- **Commands first.**
  `massimo user end-sessions -all`, `massimo user invalidate-passwords`,
  `massimo user end-keys -all` (names for the plan to settle),
  each saying what stops working and asking once,
  as `store new-key` does.
  They open the store beside the running server, as `massimo user` does,
  and work in maintenance mode.
- **A button after**, on the Maintenance page:
  owner alone, password asked, not through an integration,
  not from a limited session; the caller spared.
  The owner asked for a button, and an owner is often not at the box.
  An attacker with an owner's session could press it,
  but that attacker can already remove every user.
- The button does not include the keys' step by default:
  cutting every integration by a click is the costliest of the three.

### 3.7 The audit log, and telling the users

- **Audit:**
  one row per run with the step and the counts (sessions, passwords, codes,
  keys), no names in the detail; the actor, or no user and remote `cli`.
  A log event with its alert for owners, as `second_factor_reset` has.
  A warning on the Maintenance page until an owner settles it,
  as `new_key` has.
- **The sign-in card:**
  one line for 14 days, "All passwords were removed on <day>.
  Ask for a one-time code."
  It is the same for every name typed, so it tells nothing about an account.
  Without it a user sees only "wrong password".
- **By mail (with Mail):**
  one notice to each verified address, the old address too while it lasts.
  Block 7 says the command line's changes send none.
  That rule fits a single change by whoever holds the box;
  for a removal that hits everybody it needs an exception (D15).
  Notices have a budget of their own (30 an hour, 200 a day):
  a large house's notices queue, they are not lost.
- **Push:**
  none.
  A session's end removes its subscriptions.

## 4. The decisions

Question 1:

- **D1, a maintenance mode**
  - **A (recommended).**
    Build it, as a mode of the running server that keeps the Cube connections
    (2.4 B): the only form that shuts the proxies without opening the Cubes.
  - **B.**
    Document "stop the service": no code;
    the Cubes are open to the network meanwhile,
    and a pulled cable risks the Cube's lockout.
- **D2, its name**
  - **A (recommended).**
    "Maintenance mode", `massimo maintenance on|off|status`: the owner's word,
    and its state sits naturally on the Maintenance page.
  - **B.**
    "Lockdown", `massimo lockdown …`: says the purpose,
    but sits close to the log's `locked_out`.
- **D3, where the switch is kept**
  - **A (recommended).**
    A setting in the store that the API never takes and no restore brings;
    survives a restart; audited; the page can show it.
    The way `massimo user` and `massimo mail off` already work.
  - **B.**
    A line in the settings file (`MASSIMO_MAINTENANCE`):
    read within 5 s by the watcher that exists, works without a store,
    can be set with an editor; not audited, and the phone's server has no file.
  - **C.**
    In memory: gone at a restart, which opens the doors unasked.
- **D4, who is let in while it is on**
  - **A (recommended).**
    Nobody.
    The box's command line does the work.
    An owner's password may be the one that leaked.
  - **B.**
    As A, and the settings file's key counts when it comes from the box itself,
    so that `store backup`, `push`, `pull` and a running restore work.
    A later block; the test of "from the box" behind a reverse proxy is the
    delicate part.
  - **C.**
    Owners may sign in: handy for planned work, useless in an incident.
- **D5, sessions and keys while it is on**
  - **A (recommended).**
    Refused with `503`, not ended; they work again after.
    Ending is a step of its own (D9), taken or not.
  - **B.**
    Ended at the switch: planned work would sign everybody out.
- **D6, the proxies**
  - **A (recommended).**
    Closed with the mode, always; the server keeps the Cubes.
  - **B.**
    A flag keeps them (`-proxies keep`): for work on the page alone.
- **D7, switching it from the page**
  - **A (recommended).**
    On by an owner's button, in a later block; off on the box alone.
  - **B.**
    The box alone, for good.
  - **C.**
    On and off from the page: a stolen owner session lifts it.
- **D8, the server's own work while it is on**
  - **A (recommended).**
    All of it goes on: backups, polling, the re-sends of orders given before,
    notices, pushes, updates.
  - **B.**
    The server's radio re-sends wait too: quieter,
    but an order given just before stays unconfirmed.

Question 2:

- **D9, invalidating for all users**
  - **A (recommended).**
    Three steps, each including the one before: all sessions;
    all passwords and open one-time codes; all API keys.
    Factors, recovery codes and provider links stay;
    what was added since a given time is listed.
  - **B.**
    Passwords with sessions only.
  - **C.**
    Nothing new: `store new-key` and the per-user commands, documented.
- **D10, where it is done**
  - **A (recommended).**
    Commands on the box first, an owner's button after,
    the button without the keys' step.
  - **B.**
    Commands only.
  - **C.**
    The button only: an owner locked out has no tool.
- **D11, the way back**
  - **A (recommended).**
    One-time codes.
    The command prints one per enabled owner; managers give the rest.
    Reset by mail, where it is on,
    also accepts a user whose password this removed: an amendment of Mail.D22-A,
    to be settled with the session "E-mail".
  - **B.**
    One-time codes only; Mail.D22-A stays as it is.
- **D12, the owner who presses the button**
  - **A (recommended).**
    Spared: the session stays,
    and the dialog asks for a new password of their own in the same step.
  - **B.**
    Not spared: the owner needs the box at once.
- **D13, the addresses**
  - **A (recommended).**
    No invalidation of addresses.
    The incident's step is "reset by mail off" (Block 10's switch).
    "Confirm your address again" follows as a later block, after Mail.
  - **B.**
    "Confirm again" in the first version: waits for Mail's tables.
  - **C.**
    Mark all unverified: the users lose their notices.
- **D14, a restore after an invalidation**
  - **A (recommended).**
    A backup older than the last invalidation restores no password record and no
    one-time code; with "confirm again",
    its verified addresses come back to be confirmed:
    a narrow amendment of Mail.D36-B.
  - **B.**
    As it is, with a warning in the restore's question:
    the removed passwords come back by a restore.
- **D15, telling the users**
  - **A (recommended).**
    The line on the sign-in card for 14 days,
    and with Mail one notice to each verified address,
    from the command line too: an exception to Block 7's rule.
  - **B.**
    The sign-in card's line alone.

Both:

- **D16, the plan and its release**
  - **A (recommended).**
    One plan, `IncidentTools`, in two stages.
    Stage 1 needs no mail: the mode, the three steps as commands,
    the restore latch for passwords, the sign-in card's line.
    It goes into `main` for the line `main` builds when it is ready;
    the session "RELEASES" names the line.
    Stage 2 follows Mail (0.24 or the line after): the buttons,
    the notices, D11's amendment, "confirm again".
  - **B.**
    One plan, all of it after Mail: simpler to schedule,
    and the mode waits for a feature it does not need.
  - **C.**
    Two plans, `MaintenanceMode` and `MassInvalidation`:
    they share the incident's procedure and its documents.

## 5. The plan proposed

`AP IncidentTools`, written once D1, D3, D4, D9 and D16 are taken;
the others can be taken at its gate.

Stage 1 (no mail):

1. The mode's switch and the choke point: the setting, the command,
   the `503`, `/healthz`, the audit rows and the log.
2. The proxies, discovery and the streams follow the switch at run time.
3. The page's card and the app's connect page.
4. End all sessions; remove all passwords and codes; end all keys:
   the commands, the list of what was added since a time,
   the owners' one-time codes, the sign-in card's line.
5. The restore latch for passwords and codes.
6. The incident's procedure in `docs/server.md` and the user manual:
   mode on, read the audit log, invalidate, change the settings file's key,
   hand out codes, mode off.

Stage 2 (after Mail):

7. The owner's buttons: mode on, and the first two steps.
8. Notices by mail, the command line's included; D11's amendment.
9. "Confirm your address again", and its restore rule.

Every block of 1, 4, 5, 7 and 9 changes who gets in.
They should get the review Mail's credential blocks get:
a security review before each pull request.

Open points for the plan, not for now:

- the phone's own server has no command line (2.5);
- whether an integration's key should survive the keys' step by a flag;
- the open mode: a store without a regular user has nothing to invalidate,
  and the mode there shuts the local network out.
