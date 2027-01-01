# The server mode: encryption at rest, the public server, sync

The owner's questions after the first version of docs/store.md,
with the answers from the design conversation of 2026-11-05 and 2026-11-06,
kept here so that the server mode starts from them:
can all data at rest be encrypted, end to end,
with one main key that a user's password unlocks and that can be shared with
or revoked from users;
and how would the store of an edge service and a public server stay in sync,
with a client free to connect to either.
Neither is built now.
The last two parts say what version 1 prepares for them and what that adds to
the decisions of docs/store.md section 10.

## The purpose is data protection

The reason for end-to-end encryption is liability:
data the operator cannot read is data there is little to be liable for.
That holds, with a limit:
encrypted personal data is still personal data under the GDPR and the nDSG (the terms,
the hosting location and the access controls remain duties),
but the exposure collapses,
and the duty to notify the people themselves of a breach falls away when the
data was unintelligible to whoever took it (GDPR art. 34(3)(a);
the Swiss duty is risk-based, and encryption is what lowers the risk).

Portal mode breaks the argument.
The Cube's portal traffic is encrypted with the Cube's own key and IV,
and whatever terminates it has the plaintext; it cannot be the app,
because the Cube expects its reply within its poll cycle and a phone is not always there.
So portal mode is "the edge runs in the cloud for you":
the same engine and the same store, hosted instead of on a Pi,
with something of the operator's holding the Cube key around the clock.
That gives two tiers with two promises,
and the terms say which one a customer is on:

- **Edge mode**:
  zero knowledge is possible; the server relays and stores what it cannot open.
- **Portal mode**:
  the server processes plaintext;
  the case rests on the ordinary measures (encryption at rest with the operator's keys,
  access control, hosting, terms).

## What encryption at rest protects

Massimo's data is names of rooms and devices, addresses, week programmes,
and a history of temperatures, valve positions and open windows:
who is at home and when, personal data in the sense of design.md section 6.
"At rest" means the store file, the backups in it, the exports,
and the log file (`serve -log`, `MASSIMO_LOG`),
which carries the same device names and state changes as `events`;
an encrypted store beside a plaintext log protects nothing,
so the file log either stays off, or is redacted, or is encrypted with the rest.
The Cube's own memory and the radio are eQ-3's and out of reach.

Of this, two things are encrypted so far:
the store's secrets,
sealed with a key derived from the key file, `identity.key`,
which lies beside the store (docs/store.md section 6),
and the server's own backups,
encrypted for the owner's keys (docs/store.md, "Server backups").
The rest of the store and the log file are not.

- **On a standalone box or an edge** what is protected is a copy:
  the SD card out of a stolen Pi,
  a `massimo.db` or a backup carried to another computer, an old disk.
  Not protected: the running box.
  The server must decrypt to work (it connects to Cubes, writes events,
  serves the page), so the key is in its memory,
  and whoever is root on the box while it runs has the data.
  An unattended service after a reboot needs its key without a person typing a password,
  so on the box the key sits in a file in the state directory,
  readable by the service user only, or in a TPM where there is one.
  That is honest: it is the protection full-disk encryption gives,
  done by the application for the one file and its copies.
- **On the public server** the operator, and anyone who breaks into the server,
  must not be able to read the tenants' data.
  That is end to end: the server holds ciphertext,
  the keys are with the users and their edge agents,
  the decryption happens in the browser, the app and the edge.

## A stolen key

Whoever has the key file, `identity.key`, can pose as the server to every app
that pinned its CA, as any host, whatever its name, and, to a browser that
installed the CA certificate, as any host inside the CA's limit:
the app takes any certificate this CA's key signed, the name limit being
for browsers and protecting nothing inside the app (docs/ca.md).
With a copy of the store they also open the sealed secrets
and can guess passwords without asking the server.
Whoever took it with a backup or a copy of the data directory
has more than the key file:
the key of the public certificate (your own or ACME's),
the ACME account key, and every secret of the settings file.
The box then takes a new key, with the service stopped
(docs/store.md, "A new key"):

    sudo systemctl stop massimo
    sudo -u _massimo massimo store new-key
    sudo systemctl start massimo

The command says what stops working and asks once.
Run it as the server's user:
as root it refuses a data directory that is another user's.
Every password is removed and every sign-in ends; API keys stay.
Afterwards:

- **Passwords.**
  Give the owner one on the box:
  `sudo -u _massimo massimo user passwd <name>` (or `-code` for a one-time code).
  The owner gives the others theirs, on the page or with the same command.
  Second factors and recovery codes stay as they were;
  a thief with a copy of the store knows the factors' secrets,
  so set them up again.
- **Browsers** that installed the old CA certificate
  ("Massimo box CA" and eight digits) do not trust the server any more.
  Remove that certificate from the browser or the system,
  then install the new one
  (`sudo -u _massimo massimo tls ca > massimo-ca.crt`;
  other systems: [ca.md](ca.md), "Get the certificate, and check it");
  until it is removed, the old key still poses as hosts inside its limit.
  A browser without it warns once, as at the first visit.
- **The app** follows by itself, by a statement the old CA key signed,
  where it reaches the server at an address that shows the box's own
  certificate, such as the LAN address;
  it says once that the server has a new key, and asks no question.
  At a public or a proxied address alone it says that it cannot check the server
  until it has reached it at home, or the server is removed and added again.
  The same goes for an app that never reached the box since it got its CA.
  A phone that holds only a learned key, one it took at the server's public
  address with no CA key pinned, never follows the new key, at home or away:
  it follows statements only from a pinned CA, and the box's own certificate
  is refused at the LAN address for a learned key.
  Its Server info shows no CA key fingerprint,
  and its row says to remove the server and add it again;
  do that at the LAN address,
  where the sign-in that confirms a new server pins the new CA key.
  A phone whose Server info shows a CA key fingerprint follows by itself.
  Someone with the old key can sign such a statement too,
  and lead an app that has not moved yet to a CA of their own
  where they stand between it and the server:
  open each phone's app on the LAN soon.
- **API keys** stay, the settings file's `MASSIMO_API_TOKEN` too:
  revoke and make anew those the thief may have had.
- **The public certificate**, where the server has one of your own
  (`MASSIMO_TLS_CERT`, `MASSIMO_TLS_KEY`) or one of ACME's:
  the new key file changes neither its key nor the certificate.
  Have it issued again with a new key and the old one revoked at its issuer
  with the reason "key compromise".
  With ACME, revoke the certificate first, with a tool of the issuer's
  (Massimo has none; the file in the data directory's `tls/acme/` named after
  the domain holds key and certificate),
  then stop the server and remove `tls/acme/`:
  its next start makes a new account key and orders a new certificate.
  The thief keeps the old account key;
  deactivate that account at the issuer where its tool can.
- **The settings file's other secrets**,
  such as `MASSIMO_GITHUB_TOKEN`, and the DNS hook's token:
  change them where they are issued.
- **Push notifications.**
  The push key is new too and every subscription is gone,
  so that the old one reaches no browser through Massimo again.
  At its next start the server sends each old subscription one last notification,
  "Open Massimo to keep getting notifications", with the old key,
  and then forgets that key.
  A browser that had notifications on subscribes again by itself
  when the page is next opened and signed in,
  where notifications are still permitted and the browser lets a page subscribe
  without a tap; one that does not says so under 👤 → Notifications,
  and **Turn on on this device** does it.
  Safari may want the tap: this is not tried.
  Subscriptions made with an API key or through an integration
  cannot subscribe again by themselves: they get the last notification and end,
  and their client subscribes anew.
  Who had the key file and a copy of the store has the old push key still,
  and can send to the old subscriptions until each browser has let go of its own.
- **Secrets at their source.**
  The old key opens the secrets of every copy of the store made before:
  change the sign-in providers' client secrets and the backup targets'
  passwords and tokens where they are issued.
- **Backups.**
  Make a new one and keep a copy of the new key file.
  A backup made before gives nothing back that lets someone in,
  and so does one a thief makes up of this box, signed with the old key or
  with one of their own (docs/store.md, "A backup from before the box's key"):
  from users and sign-in only the accounts that are missing,
  without passwords, and the sign-in providers, disabled and without secrets,
  and from the integrations the missing ones, disabled and without keys.
  On the page the owner confirms the list;
  on the box it takes `-force` and the words `restore accounts`,
  typed at a terminal:
  `massimo store restore <backup> -scope users -key <file> -force`.
  Read the list: a forged backup can list accounts of the thief's,
  which have no password until you give one.
  Cubes and history of such a backup restore as they are, a Cube's address too.
  A backup that does not name this box restores as another box's, in full:
  restore only a backup whose origin you know.
  A box set up anew does not know the key was replaced,
  and would take it back from an old backup.
- **Copies of the old key** lie in the data directory:
  `identity.key.retired`, and any `*.before-restore` file of a restore.
  The server reads none of them; delete them once no older backup is needed.

Boxes that share a key file, after a restore of users with another box's key,
each need the command.
A theft of the running box is more than a theft of the key:
whoever had root there had the data.

## Maintenance mode

The maintenance mode shuts the server's API and keeps its Cubes,
for when somebody may hold a way in (AP IncidentTools).
On the server, as the server's user, beside the running server:

    sudo -u _massimo massimo maintenance on [-user <name>] [-proxies keep]
    sudo -u _massimo massimo maintenance status
    sudo -u _massimo massimo maintenance off

It takes `-data` as `massimo user` does,
and needs serve's store:
a server without one is shut by stopping its service.

An owner signed in on the page switches the mode on too,
under **☰** → **Maintenance**, or by `POST /api/v1/maintenance/on`
(docs/api-v1.md):
with the password entered in the last 5 minutes,
and with no API key, the settings file's among them.
The maintenance key is then the owner's own, shown once on that page;
the owner's session is shut out like every other.
**keep the Cube proxies open** does what `-proxies keep` does.
The page's switch changes nothing while the mode is on
and switches nothing off.
The server an app carries on a phone has no switch.

While it is on, every API request is answered `503` `maintenance`
(docs/api-v1.md, "Maintenance mode", lists what is let in).
Nobody signs in, and sessions and API keys are refused, not ended.
The server's own work goes on: it stays connected to its Cubes,
and whatever it does by itself it does as before.

Two ways in stay:

- **The maintenance key.**
  `on` makes one for one user (`-user`, else the first enabled owner),
  none that reaches only the rooms of its stays,
  and prints it this once; the store keeps only its hash.
  It opens a session by `POST /api/v1/maintenance/enter`,
  and that session may switch the mode off.
  The key ends with the mode, and so do its sessions.
  The maintenance key alone switches the mode off,
  with no second factor asked, by design (D7-D),
  so keep it as you keep a password.
  A session it opened cannot make API keys or hand its session over;
  what else it changed, a user or a one-time code for one, stays.
  `on` again while the mode is on makes a new key
  and ends the sessions of the one before.
  A server without any user has no key.
- **The settings file's `MASSIMO_API_TOKEN`, from the box itself:**
  for `store backup`, `push`, `pull` and a running restore.
  The request must come from a loopback address
  and carry no header a proxy adds.
  A reverse proxy on the same machine that adds no forwarding header
  makes every request from outside look local:
  **such a set-up must not rely on the settings file's key in this mode**,
  since whoever has that key gets in through the proxy.
  Have the proxy set `X-Forwarded-For`,
  or take the token out of the settings file.

A server still running a version before this one does not know the mode
and stays open:
after an update, restart the server before you rely on it,
and check that `GET /healthz` says `maintenance: true`.

Within a few seconds of the switch the running server also

- ends every event stream but those of the maintenance key's sessions;
- closes its Cube proxies (docs/proxy.md):
  their clients are dropped, the ports refuse new ones,
  and they no longer answer discovery.
  A proxy that a Cube added or re-addressed meanwhile would open
  stays closed too.

`off` opens them again, those of `-proxy` among them;
with `-proxy off` there is none to open.
`on -proxies keep` leaves the proxies and discovery as they are;
the streams end all the same.
A server started while the mode is on opens no proxy.
The connection to each Cube, its polls and everything scheduled stay;
a write that a proxy client had handed over before the switch
may still be sent.
A pairing already running at the switch is not stopped:
the Cube stays in pairing until its own timer ends.
No restore of a backup switches the mode on or off.

## Invalidating for all

Where somebody may hold credentials of the server,
three commands end them for everybody (AP IncidentTools),
each with the ones before it.
On the server, as the server's user, beside the running server,
in maintenance mode or not:

    sudo -u _massimo massimo user end-sessions -all
    sudo -u _massimo massimo user remove-passwords -all
    sudo -u _massimo massimo user end-keys -all

| Command | Ends | Keeps |
|---------|------|-------|
| `end-sessions` | every session, its notification subscription, every handover | passwords, API keys |
| `remove-passwords` | the same, every password, every open one-time code | API keys |
| `end-keys` | the same, every API key and every integration's open request | the settings file's key |

Second factors, recovery codes and linked accounts stay.
Each command says what stops working and how many enabled users have which
way back, and asks once (`-yes` skips the question);
it is all or nothing.
`remove-passwords` and `end-keys` print a one-time code for each enabled owner,
once: with it an owner signs in and chooses a new password,
a second factor still asked where one is on,
and gives codes to the others.
An invitation's code is such a one-time code and ends with them,
also where the guest is signing in with it;
the stays made with it remain, and let nobody in without a new code.
For 14 days the sign-in card says when the passwords were removed.
With mail set up, the running server also mails every enabled user
with a confirmed address one notice of the step, a command's too
(AP IncidentTools v1.3, D15-A):
what was ended for all users, when, and how to get back in.
It holds no link, no code and no name of who ran the step.
It goes with the security notices switched off too,
waits while mail is off,
and several steps run before it is queued are told once, as the largest.
The command queues nothing itself:
a server that was stopped sends it at its next start.
A mail that cannot go delays or fails no step.
The notice shares Mail's limits:
an address gets at most five of them a day,
and for a later step that day Mail's notice that more changes followed.
A step run while mail is not set up is never told by mail.
Where the sign-in offers a password reset by mail
and the step did not leave it off,
the notice of a step that removed passwords says so, in one sentence
that is the same for everybody.

**Reset by mail afterwards** (AP IncidentTools v1.4, Block 13).
A user whose password `remove-passwords` or `end-keys` removed
can set a new one by a mailed link ("Password reset by mail", docs/api-v1.md),
with an address confirmed more than 30 days before the removal.
`-addresses-before <date>` gives another cut-off, a date or an RFC 3339 time,
not later than now; a date counts from its midnight
in the server's time zone, which the command names beside the cut-off;
`-no-reset-by-mail` leaves reset by mail off for those users.
The two go with no other step, and not together:

    sudo -u _massimo massimo user remove-passwords -all -addresses-before 2026-01-02
    sudo -u _massimo massimo user end-keys -all -no-reset-by-mail

The step also sets back to be confirmed again
every address that was set or confirmed at or after the cut-off,
whoever's it is, the caller's and that of an account without a password too
("Confirm the addresses again" below says what that means for an address).
With `-no-reset-by-mail` the usual cut-off of 30 days holds for this.
Such an address gets no reset by mail,
also not once the account has a password again,
until the user has confirmed it from a signed-in session.
It still receives the notice of the step.
Managers and owners whose own address is set back
get no requests to a manager by mail until they confirm it again;
the count shown before the step tells how many addresses are set back.

The command says, before it asks and after the step,
the cut-off or that it is off, how many addresses are set back and since when,
how many accounts without a password are admitted,
and whether reset by mail is on at all.
A cut-off holds also while the reset by mail is off,
and counts once it is switched on.
Everything else the reset asks of an account stays asked:
the roles it never mails, and a second factor where the role needs one.
A user who never had a password gets no reset by mail.
After a second removal, a user still without a password is held
by the stricter choice of the two: no reset by mail over a date,
an earlier date over a later one.
The choice ends with the user's next password,
with a removal of that one user's password on purpose,
with a rename, and with `massimo store new-key`;
a one-time code leaves it.
No backup brings or removes it.
Every link mailed before the step stops working,
and the mails that wait with one, or ask a manager, are not sent.

A running server refuses the ended sessions and keys at once
and ends their event streams within 30 seconds.

An owner does the first two on the page too, without a shell:
**☰** → **Maintenance** → **For all users**,
**End all sessions** and **Remove all passwords**.
The page spares who presses: their session stays,
at the passwords' step they set their new password with it,
and the other owners' one-time codes are shown there once
instead of one for each enabled owner.
At **Remove all passwords** the page asks too who may reset theirs by mail:
for addresses confirmed more than 30 days ago,
confirmed before a date, or nobody.
The page has no button for `end-keys`.

`end-keys` cannot end the settings file's `MASSIMO_API_TOKEN`,
which the next start would not bring back:
change that line in the settings file and reload or restart the server.
It reads the line from the settings file of the command (`-env`),
which must be the server's:
it spares the one key that is that line's token and ends every other,
whatever its label.
Where the line matches no live key, or the file has none, the command says so
before it asks, and goes on: no key is spared,
and after changing the line reload or restart the server.

Stays by design: linked accounts (one linked during the incident still signs in);
after `end-sessions` and `remove-passwords` the API keys and the phones' kept logins;
the settings file's key; and, while maintenance mode is on, the maintenance key.

What was added since the trouble began, `added` lists and does not remove.
Run it **before** the steps, and again after them:

    sudo -u _massimo massimo user added -since 2026-01-02

It takes a date, from its local midnight, or an RFC 3339 time
(`2026-01-02T15:04:05Z`), and lists the users, API keys, linked accounts and
second factors added or changed since,
and the changes of who gets in from the audit log,
those of settings, capabilities, server backups and pairing among them,
a change of the e-mail settings or a held restore of them dismissed,
a mailed link used and a password reset by one,
and, of the apartments, a stay added or changed, a room put in,
and an apartment changed (its stays' times follow its time zone).
Audit rows older than `audit.keep_days` are gone, and the command says how long
that is.

A restore from a backup made before these steps
does not bring the removed passwords and keys back:
no password of the backup is taken, one set here since the step stays,
a user without one and without a linked provider gets in by a one-time code
(an owner in that state needs the command line on the box),
and no API key of the backup is taken
but one that is live here now, the settings file's among them.
The restore's plan and outcome say so.
Second factors and recovery codes do come back from an older backup.
A box set up anew takes the steps' times from a backup that holds them,
and restores one made before in full
(docs/store.md, "A backup older than an invalidation").

### Confirm the addresses again

Where somebody may have access to users' mailboxes,
or an account's e-mail address may be somebody else's,
every user can be asked to confirm their address again
(AP IncidentTools v1.3, Block 9; D13-A, D14-A).
It ends no session, password or key, and it spares nobody:

    sudo -u _massimo massimo user confirm-addresses -all

Every verified address becomes one that waits to be confirmed,
as a newly entered one does; where another address waits already,
that one stays.
The verified one also becomes the address before:
it keeps receiving the account's security notices, and nothing else,
for as long as no address is confirmed,
and for 7 days once another is confirmed in its place or the address is removed.
Where an older address before still lasts,
that one keeps its place and its days, and the verified one gets none.
Until a user has confirmed, there is for that user
no password reset by mail and no mail to them as a manager.
Confirming the same address ends its time as the address before,
with no notice of a change.
Another address set instead, or a removal, is told to it
as at any change of a confirmed address, the link that drops it included.
The reset links are dropped, and so are the mails that wait for an address set back,
but those of a verification link
and the security notices to an address that still receives them.
The command says how many addresses it sets back and asks once (`-yes` skips the question).
An owner does the same on the page
(**☰** → **Maintenance** → **For all users** → **Confirm addresses again…**),
their own address included.

No mail is sent at the step.
A user asks for the link under their profile and confirms it, signed in,
within its 24 hours; a provider that names the address at the next sign-in
confirms it too,
but not an address the user typed over the provider's, which only the link confirms.
After **Remove all passwords** a user first gets back in, by a one-time code,
and then confirms.

## An incident

Somebody may hold a way into the server:
a password, a session, an API key, a phone, the key file or a copy of the store.
The procedure below orders what "Maintenance mode" and "Invalidating for all",
above, and "A stolen key" describe.
The commands run on the server, as the server's user,
beside the running server unless a step says otherwise.

### 1. Shut the server, keep the heating

    sudo -u _massimo massimo maintenance on

Without a shell on the box, an owner does it on the page
(**☰** → **Maintenance** → **Switch on**, the password asked),
and gets the maintenance key there; step 3 needs the box all the same.
Where the owner's password may be known to someone else,
use the command: the page's switch gives its key to whoever has that password.

- **Closes:** the API and with it the page, the apps and integrations,
  the event streams, the Cube proxies with their clients, and discovery.
  `-proxies keep` leaves the proxies and discovery open.
- **Goes on:** the heating, since the Cubes keep their week programmes,
  and the server's own work: its connection to the Cubes, polling, backups
  and pushes.
- **The maintenance key** is printed once.
  Keep it as you keep a password:
  it lets its one user in while the mode is on,
  and it alone switches the mode off from outside the box.
  On the box, `massimo maintenance off` does too.

After an update, check that the restarted server says `maintenance: true`
at `GET /healthz`.

Do not stop the service or pull the network cable instead.
A stopped server leaves its Cubes to any client on the network.
Pulling the cable is no better:
a Cube can go on holding the server's old connection
and refuse the server for a long time
(docs/cube-protocol.md, "Lessons from the hardware days"),
and takes any client once it lets go.

### 2. See what was added

    sudo -u _massimo massimo user added -since 2026-01-02

It changes nothing.
Give it the time the trouble may have begun.
Read the audit log too, in the page's **Log**, signed in with the maintenance key,
for as long as the log is kept.
Run `added` **again after step 3**:
what somebody added is not removed by the steps alone.
Remove it, or note it to remove once you are done.

### 3. End what may be known

| What may be known | Step | What it costs |
|-------------------|------|---------------|
| a session: a browser left signed in, a lost computer | `massimo user end-sessions -all` | everybody signs in again, and their sessions' notification subscriptions go |
| a password, or a one-time code | `massimo user remove-passwords -all` | the same, and everybody without a linked provider needs a one-time code |
| an API key, a phone's login by fingerprint, an integration | `massimo user end-keys -all` | the same, and every key ends: apps, integrations and scripts need new ones |
| a mailbox, or an address that may not be its user's | `massimo user confirm-addresses -all` | no reset by mail and no manager's mail for a user until they confirm again; the security notices go on to the address |
| the key file or a copy of the store | `massimo store new-key` with the service stopped ("A stolen key"), then `massimo user end-keys -all` | the above, and new certificates and push key; the Cubes are free for other clients while the service is stopped |
| a sign-in provider's account | change its password at the provider, or switch the provider off (**System settings** → **Sign-in providers**) | whoever signs in by it, until it is on again |

Without a shell, an owner runs `end-sessions`, `remove-passwords`
and `confirm-addresses` on the page,
signed in with the maintenance key
(**☰** → **Maintenance** → **For all users**):
the page's own session stays, and the others' codes are shown there once.
`end-keys` needs the box.

The first three `user` steps each include the ones before it,
say what stops working and ask once;
`confirm-addresses` stands apart
("Confirm the addresses again").
Run alone it does not stop whoever holds a live session,
who can ask for the link and redeem it,
so run it after the sessions' step.
`new-key` removes every password and open one-time code,
so run it before `end-keys`, whose codes would otherwise stop working.
The mode stays on across the restart.
`remove-passwords` and `end-keys` print a one-time code for each enabled owner,
once.
A step run on the box ends the maintenance key's sessions too;
the key enters again.
After the steps that remove passwords,
the server backups' card on the **Maintenance** page warns, for `audit`,
that a backup made before restores no password,
until the step's alert is settled in the log.

With mail set up, the running server tells each user with a confirmed address
of the step by mail ("Invalidating for all").

### 4. Change the settings file's key

The keys' step spares the settings file's `MASSIMO_API_TOKEN`.
Where it may be known, change that line
(`/etc/massimo/env` on a packaged box).
The running server reads the file within seconds,
`sudo systemctl reload massimo` does it at once,
and a server started with `-token` needs a restart with another one.
The old key then ends, with the keys it made.
Whatever used it, a script for `store backup` or `push` among them,
needs the new one.

### 5. Hand out one-time codes

A code is good for seven days.
The owners' printed codes go to the owners;
they sign in once the mode is off.
Everybody else gets a code from an owner or a manager, on the page,
once it is off, or on the box:

    sudo -u _massimo massimo user passwd <name> -code

### 6. Open the server again

End the sessions **before** you switch the mode off:

    sudo -u _massimo massimo user end-sessions -all

A session the mode refused is not ended:
one that somebody else holds works again as soon as the mode is off.
Where a step of 3 has run since the mode went on,
the sessions of before it are gone already.

Then:

    sudo -u _massimo massimo maintenance off

It ends the maintenance key and its sessions.
The proxies and discovery open again.

### What these tools do not cover

- A pairing already running at the switch goes on until the Cube's own timer
  ends.
- A write a proxy client had begun before the switch is completed.
- A server still running a version from before the mode ignores it.
- A reverse proxy on the box that adds no forwarding header makes every request
  look local ("Maintenance mode").
- Provider links, second factors and recovery codes stay through every step.
  Who may have a factor's secret sets it up again.
- A restore onto a box that never knew of the invalidation,
  and files put back by hand after `massimo store decrypt`,
  bring old passwords back.
- The phone's own server has no maintenance mode:
  neither the command nor the page's switch is there.

## One name at home and away

A box with a public address, behind a reverse proxy or with a public
certificate, is best opened by that name everywhere:
one origin, one sign-in, one page.
The Android app does that by itself at home, by the box's address there
or the reverse proxy's (docs/app.md, "The way at home").
A browser can too, without any change of Massimo,
where the home network's DNS answers the public name with the box's address:

- the box must listen on the public address's port there, commonly 443,
  and present a certificate the browser takes for the name:
  its public certificate (`-tls files` or `-tls acme`),
  or the box's own where its CA is installed;
- an open server, one without users, answers only names it knows:
  set `MASSIMO_PUBLIC_URL` to the public address;
- a phone or browser that asks a DNS server of its own choosing,
  Android's Private DNS set to a named provider among them,
  does not see the home network's answer and goes the public way.

Without such a DNS entry a browser at home reaches the box by its own
address while the public one cannot be reached:
the page offers "Open at home address" (docs/ui.md),
a new origin, which takes the page's session along after a question
(docs/api-v1.md, "A session taken to the home address")
or else asks for its own sign-in.

## The key scheme

- One **data key** per tenant (the "main key"): 256 random bits,
  versioned (`key_id` 1, 2, …).
  Content is encrypted with it, AES-256- GCM,
  each row's table and identifier as associated data so that a ciphertext cannot
  be moved to another row.
- **Per user, a wrapped copy.**
  The password never leaves the client:
  the user signs in by OPAQUE (docs/store.md section 6, `auth_version` 2),
  whose client ends every sign-in with an export key that the server never sees,
  the same at each sign-in until the password is set again.
  HKDF of the export key gives the wrapping key,
  and the data key is stored wrapped with it (`user_keys`: user, key_id,
  wrapped bytes).
  The server stores the user's OPAQUE record,
  no hash of anything the client sends;
  guessing against a copy of the store needs the server's key file
  (`identity.key`) as well,
  and then costs an argon2id per guess, at the record's parameters.
  A backup made before may still hold it (as `opaque.key` in one from before
  the key file, as `identity.key` in one made with `-key-in-backups` since):
  the keys derived from it, the box's CA included,
  are known to whoever can open one,
  and a new key closes that (below, "A stolen key");
  the server's warning about the key file says so.
  A new password is a new registration and a new export key,
  so the client wraps the data key again in the same step.
- **Sharing** is wrapping the data key for another user.
  For a household the simple way is an invitation: the owner,
  logged in and so holding the data key, creates the user with a one-time code;
  the data key travels wrapped under that code;
  the new user sets a password and the client re-wraps.
  A guest's stay (design.md section 6) would work the same way,
  with the wrap deleted at its end.
- **Revoking** is deleting the user's wrap and rotating: a new data key,
  the content re-encrypted,
  the old key kept wrapped for the remaining users so that old backups
  and exports still open (`keys` keeps every version).
  Deleting the wrap alone is not enough,
  the revoked user may have kept the old key.
- **Devices** are key holders too:
  an edge agent keeps the data key wrapped under a device key in its state directory;
  an integration (Loxone, a script) gets a scoped key or none.
- **A forgotten password loses the data** unless another owner holds a wrap or a
  recovery key was printed at setup.
  That is the price of end to end and has to be said in the UI the moment it is turned on.

## Encryption in the local store

`modernc.org/sqlite` has no page-level encryption (no SQLCipher),
so on a box the choices are the filesystem (LUKS or dm-crypt on the Pi,
BitLocker, FileVault: operational,
nothing in the code) or the application encrypting content column by column.
Column encryption keeps the structural columns in plaintext,
because the indexes and the queries need them: identifiers, `tenant_id`,
`cube_id`, `serial` (the server connects by it and discovery matches it),
`users.name` (the login lookup), `tokens.hash`, times, `kind`, `device`;
and it encrypts the content: names, addresses, `hidden`, `settings.value`,
`preferences.value`, `events.data`, `audit.detail`, `backups.body`, `note`.
Nothing in the schema of docs/store.md section 5 indexes a content column
or filters on one,
and the UI's log filter runs in the browser on the rows it fetched,
so the split costs no feature.
A content column holds either plaintext or a versioned envelope with a prefix,
and the store layer decrypts on read by a per-table list of columns;
an unencrypted file and an encrypted one are the same schema.

The envelope is one format for everything: the columns,
the backups in the store,
and the passphrase-encrypted export that design.md section 7 already asks for
(argon2id and AES-GCM).
This plan was replaced, and no `internal/seal` exists:
`internal/store/secret.go` seals the secrets in the database
(AES-GCM under a key derived from `identity.key`),
and `internal/serverbackup` encrypts the server backups with age.
Column encryption has not come.

## Where the data lives on the server

Per-tenant files, not encrypted rows in a shared database.
Column encryption with plaintext structure is for the box;
on the server it would exist so that the server could index events by Cube and time,
and in the model where the edge owns the site the server never needs that:

- On the **edge tier** the server holds one encrypted blob per tenant
  and site that it cannot open (the latest snapshot the edge pushed,
  the backups) and a small account database it must read (users,
  memberships, billing) that carries no heating data.
- On the **portal tier** the hosted engine is the edge code,
  so its store is one SQLite file per tenant with the schema of docs/store.md section 5,
  the same code and the same migrations.
  One file per tenant is a known pattern at scale (replication of the files to
  object storage for durability) and is the compliance-friendly form:
  erasure is deleting the file and its backups,
  portability is handing the file over, and a query cannot cross tenants.
  The PostgreSQL route of design.md (row-level security in one database) is for
  cross-tenant work only, which the account database does.

The server runs ZFS with encryption already,
so at rest is settled there without touching the application:
one dataset per tenant with its own key gives the files their own key,
snapshots and erasure.
The caveat is the same for every server-held key, ZFS,
MariaDB or MySQL with their built-in tablespace encryption,
PostgreSQL with `pgcrypto` or Percona's `pg_tde`,
SQLCipher through cgo on a server build, `fscrypt` with a key per directory:
they protect a stolen disk and a leaked backup,
which is what the portal tier and the account database need,
and none of them is the operator-cannot-read promise.
Only keys the server never has give that,
which is why the edge tier needs none of them for site data.
No second DBMS in the stack unless scale asks.

## Who queries what on the edge tier

With ciphertext only, the public server cannot render a page from the data,
search it, run rules or schedules, or put content into a push notification.
Clients connect through it,
because the edge is behind NAT with a changing address, but it is a relay,
not a database:

- **Edge online**, the normal case:
  the app's request goes through the server to the edge,
  which answers from its own store, live, the same API as on the LAN.
  The encryption is between app and edge,
  with a session key the two agree through the relay;
  the server copies frames it cannot read.
  Every query the UI makes today is answered as today, one hop later.
- **Edge offline**:
  the server hands out the last encrypted snapshot the edge pushed (state,
  metadata, the recent history: tens of kilobytes for a house);
  the app decrypts it and shows it as "state as of 14:32, edge offline",
  read-only.
  The log filter runs in the browser already today, so a snapshot is enough.
  Commands queue at the server, encrypted, and go down when the edge is back,
  with the states the `commands` table tracks.

Ruled out on this tier: searching a long history without downloading it,
notifications composed on the server (the edge composes them,
the server pushes an opaque payload),
and anything running on the server while the edge is down,
which is moot without a Cube to act on.
Whoever needs those is on the portal tier.
The web UI is already a client-side program over the API,
so decrypting in the browser is natural; what is missing there is argon2id,
which WebCrypto does not have (AES-GCM, HKDF and PBKDF2 it has),
so the page would carry a small WebAssembly argon2 module,
one dependency in a UI that has none,
or use PBKDF2 with a high iteration count for the browser's key,
which is weaker.

## The edge's connection

One persistent outbound WebSocket over TLS to port 443, opened by the edge,
a ping every 30 to 60 seconds (home routers drop idle TCP mappings after a few minutes),
reconnection with jittered backoff capped at about a minute;
the server marks the site offline after about 90 seconds without a ping and the
app shows it.
Not polling: a press on the phone's chevron should reach the Cube in a second or two,
polling fast enough for that costs more than the pings and is still slower,
and the Cube's own portal, which polls every few seconds,
is the sluggishness the edge replaces.
Cost on a Pi 1: one connection, one goroutine, a few bytes a minute;
on the server one goroutine per edge.

Over the one connection, multiplexed as streams with a small frame header:
commands down; states, events, snapshots and replication up;
and the relayed app sessions, one stream each,
the same API framed over the stream.
At connect: the server's certificate from the public CA,
and the edge's Ed25519 device key signing a server challenge,
which is simpler on a Pi than client certificates and is the "device certificate
or token" of design.md section 6;
the release signing in internal/update uses the same primitives.
A long-polling fallback for networks that block WebSockets fits behind the same
framing later.

## Trusting the code: the page comes from the edge

The weak point of end to end in a browser is that the page is only as
trustworthy as whoever serves it:
a compromised or coerced server could serve a page that leaks the key,
so "we could not read it" would become "we would have had to change the code to read it".
The owner's answer: the edge signs what it serves,
the client pins the edge's key after the user has checked its fingerprint once,
at setup, and the server only caches; a tampered server is recognised.

That works, with one condition:
the verifier must be anchored outside the server,
because a verifier that arrives from the server is replaced with the page.
The page includes one module that is not the project's,
the OPAQUE client in WebAssembly (`ui/vendor/opaque.js`, docs/ui.md),
which comes from the server like the rest and which the anchors cover in the same way.
Two anchors do it, and both are standard browser mechanics rather than a custom scheme:

1. **A web app installed from the edge, on the LAN.**
   The edge serves the page over its own TLS;
   the user confirms the edge's certificate fingerprint once (the same
   fingerprint the edge shows at setup,
   as text and as the QR of design.md section 8).
   The browser installs the service worker from the edge's origin,
   and from then on the page's code lives in the browser and updates only from
   that origin, which is unreachable away from home,
   so the server can never replace it;
   data goes to the server's relay as a plain fetch.
   The service worker, trusted because it came from the edge,
   is then the verifier for everything after:
   a new bundle relayed through the server is accepted only with a valid
   signature from the pinned edge key,
   which is exactly the owner's signing scheme,
   with the service worker as the place it runs.
   The same key authenticates the edge in the end-to-end session,
   so the one fingerprint check covers code and data.
2. **An installed app shell** (the Capacitor shells of design.md section 8):
   the shell is the anchor,
   it holds the pinned key and verifies the bundles it loads,
   wherever they came from.

Residual risks, to be named in the terms:
a user who never installed from the LAN uses the server-served page and is on
the weaker promise;
a browser may evict the cached code under storage pressure (the app asks for
persistent storage);
a self-signed certificate on the edge needs the one-time confirmation,
which users skip unless the setup makes it a step (a public certificate for a
name that resolves to the LAN address avoids the dialog);
the edge's key lives in its state directory,
so replacing the Pi by copying the directory keeps the pin,
and a new key means re-pairing every client.

## Sync: the edge owns the site, the server owns the accounts

Three ways to keep two stores in step:

- The server is the master and the edge a cache: the site stops
  working when the line is down, which design.md section 6 rules out.
- Both write everything and conflicts are resolved (version vectors, CRDTs):
  heavy, and wrong for data that has a physical source of truth, the Cube,
  which only the edge can read and write.
- **One writer per row.**
  Site data (Cubes, rooms, devices, their configuration and state, events,
  backups, site settings) is written by the edge only, which mirrors the Cube;
  account data (users, roles, memberships, shares,
  preferences) is written by the server only,
  and a standalone box is its own server.
  A change to site data asked for at the server is a **command**,
  relayed to the edge, executed there against the Cube,
  with the result coming back as events, never a write to a replica.
  With one writer per row there is nothing to reconcile:
  sync is replication from the owner to the other side plus a command queue in
  the other direction.

This is design.md section 5 (asynchronous writes with a command id and a state,
`Idempotency-Key`) and section 6 (edge agents over an outbound connection,
port 62910 never exposed) joined up.
The restore API of pull request #28 already has that shape: a plan,
a send that answers 202 with an id, the progress as events,
the state on request.
A client connects to either side with the same API (design.md section 8);
the server answers site data from its replica and marks how fresh it is.
The API already carries `received`,
`last_seen` and `stale` per value and `updated` per Cube;
the server mode passes those through unchanged rather than stamp its own time on
a replica.

How replication works:

- Rows of the synced tables carry `version` (bumped on every write),
  `updated_at`, `deleted_at` (a tombstone;
  nothing synced is ever deleted in place,
  a purge removes old tombstones) and `origin` (the node that owns the row).
  A follower asks the owner for every row with a version above the last it saw,
  per table; append-only tables (`events`, `audit`,
  `backups`) are followed by their identifier.
  With end to end, the replicated content columns are ciphertext and
  the structural columns are not.
- A `commands` table on both sides: identifier, tenant, Cube, origin, user,
  the request, state (`queued`, `sent`, `acknowledged`, `failed`, `dropped`),
  result, the idempotency key.
  On the edge the engine's `Ticket` and `Result` become these rows;
  the relay forwards `queued` rows and writes the states back.

Identity and authentication across nodes:

- A node (edge or server) has an identifier and an Ed25519 key pair,
  generated at first start and kept in the state directory beside the device key,
  not in the store.
  The server keeps a `nodes` table; an edge enrols with a one-time code,
  the QR of design.md section 8.
- A user logged in at the server must be able to use the edge on the LAN with
  the same session, also when the line to the server is down:
  either the server signs its session tokens (tenant, user, role,
  expiry) with its key and the edge verifies them with the server's public key,
  offline; or the tokens stay opaque and the edge asks the server, with a cache.
  Signed tokens are the one that keeps the house usable;
  they need a token format with a version prefix so that today's random tokens
  and tomorrow's signed ones can coexist in the same column.
- A box proves itself to its app already, by the CA it derives from its key
  file (docs/store.md, "The box's certificate authority"):
  where the app sees that CA's certificate, the TLS handshake is the proof,
  and at a public or proxied address the box signs an answer that names the
  certificate or the address (docs/api-v1.md, "The signed answer").
  A node enrolled with a server is another matter and keeps its own key pair.

## Tenants, sites, edges and Cubes

- **Cube to tenant is n:1.**
  A tenant, a household or an organisation, has one or more Cubes;
  a Cube belongs to one tenant at a time and is transferred by an update with an
  audit row, never owned twice.
  People reach another tenant's Cubes through a membership or a share,
  not through a Cube with two tenants.
- **Tenant to edge is 1:n, through sites.**
  A tenant has one or more sites;
  a site has one edge (the box holding the Cubes' single LAN connections)
  or none on the portal tier; a site has n Cubes,
  and one edge serves several Cubes already today.
  A box serving two tenants (a property manager's) is the manager being a member
  of each tenant, not a shared edge.
- **Version 1** has no `tenant_id` (a store is one tenant's,
  on a box and as one file per tenant on the portal tier;
  the server's account database has its own schema; docs/store.md section 5),
  only `tenant.id` in `settings`,
  and `origin` (the node identity below) is the site's identity,
  since a standalone box is one site.
  The identity lives in the store and the state directory and survives a
  replaced Pi by copying them; a `sites` table comes with the server.

## What version 1 prepares

Each item says what it costs now and what it saves.
They are small; together they are a day in stages (a) and (b) of docs/store.md.

1. **UUIDv7 on every row that will be replicated or exported**:
   `users`, `tokens`, `cubes`, `preferences`, `events`, `audit`, `backups`,
   and `commands` when it comes.
   The rowid stays the internal key;
   a `uuid TEXT NOT NULL UNIQUE` column is enough,
   with `github.com/google/uuid`, which is in the dependency tree already.
   Cost: one column and an index per table, 36 bytes a row.
   Saves: the one migration that can never be finished,
   renumbering rows that other nodes and old exports already refer to.
   This is what open decision 7 of docs/store.md now recommends.
2. **`version`, `deleted_at` and `origin` on the owned tables** (`users`,
   `tokens`, `cubes`, `settings`, `preferences`, `backups`),
   bumped and set by the store layer,
   and no `DELETE` of a synced row anywhere in the code:
   "remove" sets `deleted_at`,
   as the Cube row already does with `configured = 0`.
   Cost: three columns, a few lines in the store layer,
   a purge in the retention job.
   Saves: a change-tracking retrofit over every write path.
3. **A node identity at first start**:
   a UUID and an Ed25519 key pair in the state directory,
   the identifier in `settings` as `node.id` and on `/healthz`.
   Cost: twenty lines.
   Needed by item 2's `origin`.
4. **The content and structure rule**:
   no index and no `WHERE` on a content column,
   kept by a test in `internal/store` that lists the content columns and checks
   the schema's indexes against them.
   Cost: nothing but the discipline.
   Saves: queries that would have to be rewritten when a column becomes ciphertext.
5. **`internal/seal`, replaced:** no such package exists;
   the secrets are sealed in `internal/store/secret.go`
   and the server backups are encrypted with age in `internal/serverbackup`.
   Cost: a small package.
   Saves: a second format when the columns are encrypted.
6. **A password flow that can move to the client**:
   store the KDF parameters explicitly (the PHC string has them) and an
   `auth_version` on `users` (1: the server hashes the password, 2:
   the client derives the authentication key and the server hashes that),
   so that the key scheme arrives as a change at the next login,
   not as a reset of every password.
   Cost: one column and the `auth_version` check at login.
   Saves: every user re-enrolling.
   Done: `auth_version` 2 is the sign-in by OPAQUE (docs/store.md section 6),
   the record in `users.opaque_record` (migration 0007),
   and a user of version 1 moves to 2 at the next sign-in in the browser.
7. **`commands` in stage (b) of docs/store.md** with `Idempotency-Key` on the
   write routes and `GET /api/v1/commands/{id}`:
   the restore API's id and state made general, the engine's tickets durable,
   `audit` pointing at the command.
   Cost: a table, the wrapper, the engine writing its states.
   Pays now: the UI's "pending" count survives a restart and says what is pending;
   a retried `PUT` does not send twice.
   Saves: the relay's queue later.
8. **Secrets in the store are sealed.**
   What the server keeps secret there (the push key,
   a provider's client secret, a user's second factor, setup codes,
   a backup target's secret) is sealed with a key derived from `identity.key`,
   which lies beside the store,
   so a copy of `massimo.db` alone does not hold it.
   Cube keys and IVs and the bootstrap token remain in the env file.
   With end to end they move into the store encrypted.
9. **No API field for freshness** now: `received`, `last_seen`, `stale`,
   `updated` and `started_at` exist; the server mode passes them through.
   Cost: none.
   The rule is written down here so that the server mode does not invent its own.

Not worth preparing now, because each can be added behind the above
without touching what exists: the `keys` and `user_keys` tables
(additive migration when encryption is turned on), the sync protocol
and the `nodes` table, signed tokens,
SQLCipher or a filesystem choice, PostgreSQL migrations, the relay.
The schema stays SQLite-only until the server mode is built.

## What this adds to the decisions

Items 12 to 18 of docs/store.md section 10.
Items 14 to 16 among them touch version 1 and are the ones to take with the first ten;
the rest shape the server mode and can wait for it.
