# AP ServerTrust v1.1: One key, one CA

## TL;DR

A Massimo server gets one key file and a certificate authority (CA) of its own,
and the Android app trusts a server by that CA's key at every address.
Plain HTTP ends for everything but the machine itself and trusted proxies.

- key files: `opaque.key` + `node.key` → one `identity.key`;
  CA and signing key derived
- backups: key file inside → left out, unless a start option includes it
- server's certificate: self-signed → signed by the box's CA, name-limited
- listener: plain or TLS → TLS always, same port;
  plain for loopback and trusted proxies
- app's pin: one certificate → the CA's key;
  renewals, moves and redirects ask nothing
- public or proxied address: node id alone → a signed answer
- first contact: a trust question → also a link on `app.massimo.metaworx.ch`
- a stolen key: no way out → a command for a new key; apps follow
- browsers: an exception per certificate → or the CA installed
- 0.18.x now: the app sends nothing by itself over plain HTTP

### Blocks

1. The app sends nothing by itself over plain HTTP (`maint/0.18`)
2. One key file, `identity.key`
3. The CA's name limit, tried in browsers and on phones
4. The box's CA signs the server's certificate
5. TLS always on the server's port, and plain HTTP off
6. The signed answer
7. The app pins the CA
8. The app never asks less of a server than before
9. Browsers: the CA shown, downloaded and documented
10. A link, and its code, that adds a server
11. The password confirms the server at the first sign-in
12. A stolen key: the box takes a new one

## Discussion

### What the owner asked for

On 2026-12-13 the owner asked how the Android app, and the web page,
establish and keep trust in a Massimo server:
at the first connection over a publicly verified certificate, over a
self-signed one and over plain HTTP;
again after an address change and after a certificate renewal;
and across a public TLS address and a plain LAN address of one server.
The analysis
(`GUIDELINES/wip/2026-12-13_12-39_ANALYSIS_ServerTrust_how_the_app_trusts_a_server.md`)
answers each, with what the code does today.
It was written before the decisions below;
where it and this plan differ, this plan holds.

### Decisions

The owner's, on 2026-12-13; the next is D26.

Taken:

- **D2-D.**
  The identity key is the key of a CA of the box.
  It signs the server's certificate; the app pins the CA,
  and a browser's user installs it or keeps an exception.
  Not taken: a key derived from `node.key` and shown in a self-signed
  certificate (A), one derived from `opaque.key` (B), a key file of its own (C).
- **D5-B.**
  A code to scan is in this plan and carries the server's identity.
  Its form is the app's URL, `https://app.massimo.metaworx.ch/`,
  with all data in the fragment,
  and leaves room for a one-time sign-in of the device later.
  Not taken: later (A), never (C), with the one-time sign-in now (D).
- **D7-A.**
  On a box with a public certificate a caller is shown a certificate by the name
  it asks for.
  Not taken: a setting by the caller's address (B).
- **D8-B.**
  Plain HTTP is off on every install from the update on,
  loopback and trusted proxies excepted, with a switch to allow more.
  The owner's reason: alpha, less admin work, less code, less complexity.
  Not taken: only new installs (A), as today (C).
- **D9-A.**
  Behind a proxy the server vouches for an address by the proxy's certificate
  where its path is given, else by its public name.
  The certificate only, never the proxy's private key.
  Not taken: the name alone (B), the certificate alone (C).
- **D10-A.**
  `opaque.key` as it is becomes the one key file;
  the CA key and the node's signing key derive from it, and `node.key` goes.
  Taken by implication: the owner answered the question for D10-A and D12-A with
  "D12-A".
  Not taken: `node.key` as the root (B), two keys (C), a new root CA key
  with passwords moved at the next sign-in (D).
- **D11-A.**
  No intermediate CA: the CA signs server certificates and nothing else.
  From v1.1 on its key also signs the statement of a new key (D21-D).
  Not taken: root, intermediate, server certificate (B).
- **D12-A.**
  The file is named `identity.key`.
  Not taken: `node.key` (B), `private.key` (C).
- **D13-A.**
  The node id stays its own stored value;
  the key vouches for it in the signed answer.
  Not taken: derived on new installs (B), on every box (C).
- **D17-A.**
  The CA's name limit is the local scope: `.local`, `home.arpa`, the private,
  link-local and loopback addresses, the box's short name,
  and names the admin adds.
  It is shown on Server info.
  Not taken: no limit (B), the box's exact names only (C).
- **D18-A.**
  An app that pins today's certificate comes to pin the CA by a statement that
  the old certificate's key signs, and follows it without a question.
  An app that was not updated asks its trust question, as at a renewal today.
  Not taken: one trust question for each server after the update (B), the old
  certificate served until its renewal is due (C).
- **D19-A.**
  The phone's camera opens the link and the app takes it;
  the app has no scanner of its own, for now.
  Not taken: a scanner inside the app (B).
- **D20-D.**
  The key file is not in a backup,
  unless a start option of the server includes it.
  The option is written by `massimo install` into the settings file,
  as `-tls` is, and is never a setting in the store.
  A box that has backups and starts without the option warns,
  in the log and the audit, that the key must be kept separately.
  Only someone who may edit backup configurations settles the warning,
  or a start with the option; it comes again when the option is taken away.
  Not taken: the key file always travels with users and sign-in (A), with
  the identity alone (B), users always bring the identity (C).
- **D21-D.**
  A command that gives the box a new key after a theft is a block of this plan
  (Block 12), and the app follows the box to its new CA.
  Not taken: a roadmap item (A),
  also a list of revoked CA keys published for the app (B),
  a CA of the project above the boxes' with a revocation list (C),
  the app's rule alone (E).
- **D22-B.**
  The link's host is `app.massimo.metaworx.ch`.
  AP Apartments set it for every app link on 2026-12-02 (its D14-C);
  the owner confirmed it for this plan on 2026-12-13.
  Not taken: a path on the project's site (A).
- **D23-A.**
  At a new key every password is set again.
  Not taken: each record moved at its user's next sign-in (B).
- **D24-A.**
  Block 10 of this plan builds the app's host;
  AP Apartments' Block 16 then adds its pages to it.
  Not taken: Apartments builds it and this plan's link waits (B).
- **D25-C.**
  The app follows redirects, 301 and 302:
  of a link that moved and of a server that moved.
  Not taken: links alone (A), servers alone (B).

Planned as recommended, not yet confirmed by the owner
(neither `PLAN+` of 2026-12-13 named them;
the run the owner started that day builds on them as planned):

- **D1-A.**
  The direction: an identity key pinned, and TLS on every connection of the app.
  D2-D, D7-A, D8-B and D9-A rest on it.
- **D3-A.**
  The app uses no plain HTTP to a server that has shown its key,
  and never goes back; a server too old to have one works as today,
  marked not private.
- **D4-B.**
  The password confirms the server at the first sign-in,
  which moves into the app's own page (Block 11).
- **D6-B.**
  Until then, a guard in 0.18.x and on `main` (Block 1).
- **D14-A.**
  The keys' public parts are recorded in the store,
  as a record and a self-check, never as a source of trust.
- **D15-A.**
  No second, derived route for the OPAQUE keys is built;
  `auth_version` is the tag, and the move at a sign-in the route,
  should one be needed.
- **D16-A.**
  The review process of the Implementation Plan.

Names proposed in this revision, changed on the owner's word:

- the start option `-key-in-backups`,
  in the settings file `MASSIMO_KEY_IN_BACKUPS=on`,
  and the restore's `-identity-key` (D20-D);
- the command `massimo store new-key` (D21-D);
- the repository `metaworx/massimo-app-host` and the source directory
  `packaging/app-host/` (D24-A).

The owner's to bring, for Block 10: the fingerprint of Play's app signing key,
and from the "Android app" session whether F-Droid signs with a key of its own.

### Not this plan's

- The one-time sign-in of a device by the scanned code (D5-D):
  a roadmap item of its own.
  The link's form leaves the room (Block 10).
- The app's page in TSX (the roadmap's item 22).
  Block 11 needs a sign-in form on the app's own page, and waits for that
  item's plan or joins it.
- The CA signing certificates for other hosts,
  UPnP and the rest of the roadmap's item 7.
- A list of revoked CA keys that the app reads from the project's site (D21-B),
  and a CA of the project above the boxes' (D21-C).
- AP Apartments' pages on the app's host, `/join` and `/open`,
  and its scanner in the app.
- An iOS app.
- The F-Droid recipe, the "Android app" session's.
  This plan adds no library to the app and no permission.

## Analysis

The threats, the four things a first trust can rest on and the state of
the code are in the analysis, sections 1 and 2.
This section holds what the blocks build on and what was tried since.

### The key file

`opaque.key` holds 96 bytes in one PEM block:
the OPAQUE key pair's private number (32) and the seed of the per-user
keys (64) (`internal/store/opaque.go`, `loadOpaque`).
The key of the sealed secrets is derived from all 96 with HKDF-SHA256 and
the label `massimo sealed secrets v2` (`internal/store/secret.go`,
`deriveSealKey`).
`secret.key`, the file before it, was kept with the suffix `.retired`.

The same bytes become `identity.key`.
Two more keys derive from them, each with a label of its own:

| Key | Kind | Label |
|---|---|---|
| The CA's | P-256 | `massimo identity ca v1` |
| The node's signing key | Ed25519 | `massimo identity signing v1` |

The CA key is P-256 because a WebView takes no Ed25519 server certificate
(the analysis' reviewer; not tried here).
A P-256 key cannot be made from a reader in Go 1.26:
`ecdsa.GenerateKey` ignores a fixed one (tried, two calls gave two keys).
The path that works: 32 bytes from HKDF, taken where they are a number
from 1 to the group's order less one, else the next try, each try with its
number in the label, then `ecdsa.ParseRawPrivateKey`.

Tried on 2026-12-13 in scratch programs on Go 1.26.12, outside the project,
with a sample file of random bytes in the server's form:

- the CA key and the signing key are the same at two reads of the file;
- they differ from another key derived from it;
- one changed byte of the file gives another CA key;
- a server certificate signed after a restart verifies under the CA
  certificate made before it.

The CA certificate is not the same bytes twice, as its signature is random.
It is written once and kept; what is pinned is the key.

The OPAQUE keys stay the file's own bytes (D15-A).
That the first 32 bytes are used as they are while all 96 feed the
derivations is not the textbook order.
It is so today for the sealing key; no attack on it is known to this session.
The review of the whole design (D16-A) is asked about it by name.

### The node's signing key changes once

`node.key` is an Ed25519 key of its own, made at random, and signs the
manifest of a backup (`internal/serverbackup/serverbackup.go`).
A missing `node.key` is made anew at the start with one log line, the node
id staying (`internal/store/identity.go`, `loadIdentity`);
a missing `opaque.key` is made anew too (`loadOpaque`).

From Block 2 on the signing key derives from `identity.key`, so it changes
once on every box.
A backup signed by the old key would show as "another box"
(`internal/serverbackup/open.go`, `Verdict`); it still opens.
The old key's public half is therefore recorded (D14-A), and a backup
signed by a recorded former key of the box is "this box".
The old `node.key` stays where it is for one release ("A rollback");
the server never deletes it.

### The record of the keys (D14-A)

The store's settings gain one key in the identity scope, beside `node.id`
and `tenant.id` (`internal/store/restore.go`, `ScopeIdentity`):
the fingerprints of the CA key, the signing key and the OPAQUE public key;
the former signing keys and CA keys with their public halves,
each with the day it was replaced (Block 12);
and whether the last start included the key file in backups (D20-D).

- At the start the server compares the file with the record and refuses on a
  mismatch, naming both.
- A store that has a record, a user with `auth_version` 2 or a sealed secret,
  and no key file, refuses to start.
  A key file is made only for a store that has none of these.
- Nothing outside the box trusts the record.
  Whoever can write the database can write the key file.

### The key file and the backups (D20-D)

Today every backup holds `opaque.key` and `node.key`
(`internal/serverbackup/serverbackup.go`),
encrypted for recipients whose own keys the server never keeps.
`opaque.key` travels with the users and sign-in,
and `node.key` with the identity,
which a restore takes only where it is asked to (`-identity`;
`internal/serverbackup/restore.go`, `placeFiles`).
Whoever can open one backup has every key of the box.

From Block 2 on a backup holds no key file: not `identity.key`,
and not `opaque.key` and `node.key` while they lie beside it.
From Block 4 on it holds no private key of the box's own certificate either.
A backup adds the self-signed pair today (`internal/serve/tls.go`,
`BackupTLSFiles`), and the app compares no names:
that key alone would pose as the box until its certificate ends.
A restore without it issues a new certificate.
It holds the record of the keys' public parts,
and the derived key signs it as before.

The start option (proposed: `-key-in-backups`,
`MASSIMO_KEY_IN_BACKUPS=on`) puts the key file back into backups.

- `massimo install` writes it into the settings file,
  and later installs keep it, as they keep `-tls` (`cmd/massimo/install.go`).
- The server reads it at the start.
  It is no setting in the store:
  neither the web page nor a restored store changes it.
  A restore that takes the backup's settings file keeps this box's line for the
  option, and the server writes that line nowhere itself.
- With it the key file travels with the users and sign-in and with the identity,
  as `opaque.key` does today, and the box certificate's key with the TLS files.

A restore of users and sign-in from a backup without the key file:

- on a box whose key file is the one the backup's record names:
  nothing more is needed;
- otherwise the restore takes the key from a file the admin names (proposed:
  `-identity-key`), checks it against the backup's record,
  and refuses without one,
  as it refuses a backup without `opaque.key` today (`ErrNoOpaqueKey`).
- a key that this box's record lists as replaced (Block 12) is refused,
  from a backup and from a file, and the restore's plan names it.

A restore of users with another box's key file gives this box that box's
CA and signing key: its apps trust anew, and the two boxes share their keys.
The restore's plan says before it runs what the box's keys will be
afterwards and what stops working.

What the default costs: a box whose disk is lost, and whose admin kept no copy
of the key file, gets its data back without passwords and sealed secrets,
and its apps trust anew.
The warning is what stands against that:

- **When.**
  The first start without the option,
  on a store that has a backup or a backup configuration;
  a first backup configuration made on such a box;
  a start that finds the option gone after a start that had it;
  and a new key (Block 12), which is a new file to keep.
- **What.**
  A log line and an audit entry:
  the key file is not in backups and must be kept separately,
  and backups made before still hold the earlier key file and the certificate's
  key.
- **Settled.**
  By a holder of the right that edits backup configurations (`backup.server`),
  or by a start with the option.
  The right of the log alerts (`log.settle`) does not settle it.
  Settled, it stays so across restarts until one of the occasions comes again.
  Whether it is settled, and whether the last start had the option,
  are this box's: no restore replaces them.

`massimo install` prints the same at an install without the option.

A backup made before Block 2 holds `opaque.key` and `node.key`.
A restore reads it: `opaque.key` is the key file, and `node.key` gives a
former public key.

### A rollback

An older build that finds no `opaque.key` makes a new one without a word
(`loadOpaque`),
and every password record and sealed secret is lost with the old one.
The store's version gate does not prevent that.
The gate itself holds: the migrations run before the keys are read
(`internal/store/store.go`, `start`).
But `massimo store downgrade` and the copy `massimo.db.before-<version>`
put the database back, not a key file (`internal/store/downgrade.go`),
and the older build then starts.

So Block 2 renames nothing.
`identity.key` is written with `opaque.key`'s bytes, and `opaque.key` and
`node.key` stay where they are, unused, for one release.
Both key files present with different bytes refuse the start.
A rollback to the build before finds its files:
the OPAQUE keys and the sealing key are the same bytes, and the old
signing key signs again.

The same secret in two files of one directory, with the same mode, gives
nobody a new way to it.
No migration is needed: the record of the keys is a settings row.
The release after 0.19 retires the two files, with a rule for the
downgrade decided then ("Before the retirement").

### The CA and its name limit (D17-A)

Tried on 2026-12-13 with Go's verifier, the limit being `.local`,
`home.arpa`, the private ranges and the short name `box`:

| Change | Result |
|---|---|
| `box.local` renamed to `heating.local` | accepted |
| A new LAN address | accepted |
| The short name renamed to one not listed | refused |
| A name of an own domain, not listed | refused |
| That name after the CA certificate was made again, same key | accepted |
| A public address, a foreign site's name | refused |
| A limit on DNS names only, then a public address | accepted |

So the limit covers addresses as well as names,
a short name is listed by itself,
and a name outside the local scope is added by making the CA certificate again
with the same key.
The app is not touched by that; a browser with the CA installed installs
the new certificate for the new name.

The names the admin adds are those of `MASSIMO_TLS_NAMES`, which the
self-signed certificate takes today (`internal/certs/selfsigned.go`).

Not tried: whether browsers and phones honour a name limit on a CA the user
installed, and whether they accept it marked critical.
Block 3 tries it before Block 4 writes any CA certificate.

A name limit on an intermediate would not hold against the key's holder,
who makes an intermediate of their own (tried); hence D11-A.

### The hand-over from today's pins (D18)

The app pins the SHA-256 of a server's whole certificate today (`ServerStore`,
`fp`), and keeps nothing else of it.
A pinned certificate is not checked for its dates (`Prober.kt`,
`PinningTrustManager`).
The first certificate the CA signs is another certificate, so every app
would ask its trust question again.
On a network that is not the user's own, that question is the attack itself.

- **A (taken).**
  At the first start with the CA the server signs,
  with the last self-signed certificate's key,
  a statement that names the node id and the CA key.
  It keeps the statement and the old certificate, and deletes the old key.
  The app follows it under these rules:
  - it asks for the statement with nothing it holds sent;
  - only while it has no CA pinned for the server;
  - the old certificate's SHA-256 is its pin, and that certificate's key
    verifies the statement;
  - the certificate of the connection the statement came over verifies
    under the CA it names;
  - from then on the old fingerprint counts for nothing.

  A replayed statement points at the true CA.
  Whoever took the old key before the update could pose as the server
  under the old pin already.
- **B.**
  One trust question for each server at the app's first contact after the
  update.
  No code; it teaches the user to tap Trust.
- **C.**
  The old certificate is served until its renewal is due,
  and the app learns the CA over it.
  Browsers wait up to 825 days for the CA's certificate.

An app that was not updated sees a changed certificate and asks, as it
does at a renewal today.
The new app does the same where a statement cannot be checked.

The statement is one signed text, which a new key (Block 12) uses too:

    massimo key statement v1
    <kind>
    <node id>
    <the SHA-256 the app has pinned>
    <the new CA's public key, base64>
    <the day>

| kind | Signed by | What the app has pinned |
|---|---|---|
| `certificate` | the last self-signed certificate's key | that certificate's SHA-256 |
| `ca` | the CA key before | that CA key's SHA-256 |

The day is for the reader; nothing is decided by it.
The app follows a statement of either kind only where its node id is the saved
server's.

The CA key signs this one text besides certificates (D11-A).
A certificate's signed part starts with the byte of a DER sequence,
and this text with its label, so neither reads as the other.
The review of the whole is asked about it by name.

### A stolen key (D21-D, D23-A)

Whoever has the key file can pose as the server to every app that pinned its CA,
and, to a browser that installed the CA, as any host inside the limit.
With a copy of the store they also read the sealed secrets and can guess
passwords without asking the server.

Today a deleted `opaque.key` is replaced at the next start without a word.
Block 2 refuses that start for a store with users or sealed secrets.
So the plan owes a command that replaces the key on purpose (Block 12;
proposed: `massimo store new-key`, with the server stopped):

- it writes a new key file.
  The old one stays as `identity.key.retired`, as `secret.key` did,
  and the server never reads it again.
  While `opaque.key` lies beside it ("A rollback") the command writes the
  new bytes there too, and retires `node.key`:
  a build before Block 2 then starts on the new key, and makes itself a
  signing key with one log line, as it does today;
- it seals every sealed secret again under the new key;
- it removes every password record (D23-A), and ends every session.
  Each user sets a new password by the ways a forgotten one is set today.
  A thief with a copy of the store can guess the old passwords,
  so new ones are needed whatever the server does;
- it lists first what else is keyed from the file - sessions, API keys,
  key proofs, the push keys - and makes each anew or shows that it is not;
- it makes a new CA certificate and a new server certificate;
- it signs, with the old CA key, a statement of the kind `ca`,
  and keeps it with the earlier ones, which the server serves as a chain;
- it records the former keys (D14-A), so a backup signed before is "this box";
- it raises the warning of D20-D: there is a new file to keep.

A failure half-way leaves the box as it was, or the next start finishes it.
The new key is written beside the old as `identity.key.new`;
the store changes in one transaction, which also records the new key;
the files move last.
A start that finds `identity.key.new` finishes the move where the record names
its key, and removes it where the record names the old one.

A restore never brings a replaced key back ("The key file and the backups").
What a backup made before the new key still gives is settled in Block 12,
and put to the owner where it loses data.

Boxes that share a key file, after a restore of users with another box's key,
each need the command: a new key on one leaves the other with the old.
A statement moves only the apps of the box whose node id it names.

The app follows a statement of the kind `ca` as it follows the hand-over's:

- it asks for the statements with nothing it holds sent;
- each statement's node id is the saved server's;
- the first statement's old key is the CA key it has pinned,
  and each next one's is the one before's new key, a few at most;
- the certificate of the connection verifies under the last new CA key;
- from then on the old CA key counts for nothing;
- it tells the user once that the server has a new key.
  That is a notice, not a question, and the user signs in again.

What the statement is worth: the thief holds the old key too, and can sign one
that names a CA of their own.
They gain nothing by it that the old pin did not give them.
It lets the real box move the apps that meet it first, without a question.
An app that meets the thief first has the thief's CA,
and asks its trust question when it meets the real box.
A list of revoked keys published for the app would close that case;
it is not taken (D21-B).

A browser gets nothing from a statement:
the old CA is removed by hand and the new one installed,
and the documents say so.
A link made before the new key (Block 10) names the old CA;
the app follows the statements from it, or asks its trust question.


### The signed answer

The app must know at a public or proxied address that the server behind
it is the one whose CA it pinned.
The node id alone is public (`/healthz`, the announcement).

The answer is signed by the key of the box's own server certificate, and
carries that certificate, which the CA signed.
So the CA signs no answer (D11-A), no further key kind is needed,
and the app verifies with ECDSA P-256,
which every Android version of the app has.
Ed25519 is in the platform only from Android 13 on (not checked here).

The signed text starts with a fixed label:

    massimo server proof v1
    <purpose>
    <the app's random number, base64>
    <node id>
    <kind>
    <value>

What `kind` and `value` say is what the server can vouch for:

| The request reached the server | kind | value |
|---|---|---|
| over its own TLS, not through a trusted proxy | `cert` | the SHA-256 of the certificate it showed on that connection |
| through a trusted proxy whose certificate files are given (D9-A) | `cert` | the SHA-256 of each file's certificate |
| through a trusted proxy without them | `origin` | the origin the app named, only where it is one of the server's own |
| otherwise | none | the request is refused |

A request with forwarded headers from a trusted proxy is the proxy's,
whatever the last hop to the server was.

The server knows the certificate it showed from a record it keeps for each
connection, which Block 5 builds:
Go's connection state does not hold the server's own certificate.

The server's own origins are an explicit list: that of
`MASSIMO_PUBLIC_URL` and the names of its public certificate.
It never signs what a `Host` or forwarded header says.
The app compares a `cert` with the certificate its own handshake saw,
and an `origin` with the address it used,
which the system's authorities verified.

A proxy may show more than one certificate, an ECDSA and an RSA one, and
changes them at a renewal, not at one moment with its files.
So the setting takes several files, and the server remembers each file's
certificate before the last change.
The system information reads the proxy's certificate already
(`sysinfo.proxyHint`); where that one is none of the files', the server logs it.
An app that finds no match tries again later and sends nothing held meanwhile.

That a TLS key also signs this text is put to the attacker's review of Block 6
by name.
TLS 1.3 signs a text that starts with 64 spaces and a label of its own.
TLS 1.2 signs the client's random number, then the server's,
then the key exchange.
A client chooses its number, so those 32 bytes can be this label's;
the server's 32 random bytes after them cannot be made to read as the rest of
this text.
The other way round, the answer's signature is a TLS 1.2 signature only
for a client whose own random number is this text's start.
The box's certificate is not held to TLS 1.3:
the app's own requests on Android 8 and 9 may not speak it (not checked here).

### What the app keeps and checks

The app keeps the CA's public key itself, not only its hash:
the WebView hands `onReceivedSslError` the server's certificate alone,
without its chain (`MainActivity.kt`),
and a certificate is checked against a key, not a hash.

A server's certificate is accepted where the pinned CA key signed it and
it is within its dates.
Its names are not compared, as today for a pinned certificate (`Prober.kt`,
`verifyHost`): the CA signs for this box only.
So a renewal and an address change ask nothing.

An old app with a new server:

- at a saved `https://` address it sees a changed certificate, asks,
  and pins it as today, asking again at each renewal;
- at a saved plain address it stops working.
  Its probe follows no redirect (`Prober.kt`, `one`), and the WebView
  follows it to an origin that is not the opened server's and refuses the
  certificate without a question (`MainActivity.kt`,
  `onReceivedSslError`).
  The user changes the address to `https://`, or the box allows plain
  HTTP for the LAN with the switch.

The new app follows a redirect ("Redirects").
A new app with an old server works as today (D3-A).

### Redirects (D25-C)

Today the app's probe follows no redirect (`Prober.kt`, `one`).
The WebView follows one, to an origin that is not the opened server's,
and refuses the certificate there.

A server that moved (Block 7):

- the app's probe follows a 301 or a 302, five in a row at most.
  No other request of the app follows one:
  it stops, and the probe runs first;
- never from `https://` to `http://`;
- the target is an address like any other.
  Before the app sends anything it holds, the target passes the server's check:
  a certificate under the pinned CA, or, at a public or proxied address,
  the system's authorities and the signed answer for this node (Block 6);
- for a server without a pinned CA,
  a target on the same host and port asks the trust question once,
  and a target on another host asks it with both addresses named;
- a 301 replaces the saved address only where it came over TLS from an address
  that passed the check itself, and its target passed without a question.
  Every other redirect is used for this run, and the saved address stays;
- the WebView is opened at the verified address,
  so the origin it meets is the server's.

A redirect that came over plain HTTP may be anyone's.
It leads only to a target that must pass the same check,
so a forged one gains a failure, not a server.

A link that moved (Block 10):

- a link whose fragment holds the data is read as it is, whatever its host:
  the app asks before it adds, and trusts nothing of a link;
- an `https://` link without the data is requested once,
  with no cookie and nothing of the app's;
  a 301 or a 302 is followed, five in a row at most, to `https://` only,
  the fragment carried along where the target names none, as a browser does it.
  The body is not read;
- the last address's fragment holds the data,
  else the app says that the link holds no server;
- only on the user's own act: a pasted link, a scanned code, a tapped link.

So the page can move to another address by a redirect, and a short link works.
In a browser a redirect needs nothing of the app.

The host itself moves by its DNS record, and everything stays.
By a redirect it loses the direct opening:
Android verifies `assetlinks.json` only where it is served without a redirect
(Android's documentation, read on 2026-12-13; not tried).
The link then opens in the browser, which follows the redirect to the page,
and the page's button opens the app.
GitHub Pages, the host's planned home, cannot be told to redirect a host or a
page elsewhere (as remembered; not tried):
a redirect of the host needs another home for it.
It answers a folder's address without its last slash with a 301 of its own (as
remembered).
So the page is a file, `add.html`, which Pages serves at `/add`;
Block 10 tries it.

### One listener for TLS and plain HTTP

The server listens on one port (`internal/serve/serve.go`) and serves TLS
on it where a mode is set (`internal/serve/tls.go`).
From Block 5 on the first byte of a connection on that port tells TLS from HTTP:

- TLS: the certificate by the name asked (D7-A).
  The names of a public certificate get that one;
  every other name, an address, and a hello without a name get the box's.
  Today a hello without a name gets the first public name's certificate
  (`internal/certs/acme.go`).
  The update helper's check of the box's own address does not verify the
  certificate (`cmd/massimo/update.go`, `healthClient`),
  so it needs only an answer.
- Plain HTTP from the machine itself, from a trusted proxy
  (`MASSIMO_TRUSTED_PROXIES`) or from a caller the switch names: served.
- Plain HTTP from anyone else: a `GET` or `HEAD` is redirected to
  `https://` on the same port; any other request is refused with an error
  that names the switch.

Not this port's, and left as they are: the listener of `MASSIMO_TLS_HTTP`,
which answers the certificate authority's HTTP challenge in plain HTTP,
and the connections to the Cubes.

`MASSIMO_TLS` then chooses the public certificate, and `off` means none;
the box's certificate is served in every mode.

HSTS goes out today on every answer of a server that terminates TLS,
a self-signed one included,
for 365 days by default (`internal/server/server.go`,
`cmd/massimo/servetls.go`).
From Block 5 on it goes out only on a connection that showed the public
certificate:
on the box's certificate it would bind every port of the host in a browser that
has the CA.
That needs the record of the certificate shown on each connection, which
`/healthz` and the signed answer need too.

A proxy that is not named in `MASSIMO_TRUSTED_PROXIES` is not trusted
(`internal/server/auth.go`), and many installs behind a proxy name none.
Their proxy's plain requests would be refused after the update.
The server logs such a refusal with the setting that allows it, and the
upgrade's text says it first.

Not checked: which integrations call the server over plain HTTP and cannot do
TLS.
Loxone's Miniserver is the likely one (`docs/design.md`).
Block 5 lists them before it changes the default, and the switch is their way.

### The link and its code (D5-B, D19)

The link is the app's URL with everything in the fragment, which a
browser does not send to the site:

    https://app.massimo.metaworx.ch/add#v=1&n=<node id>&ca=<hash>&a=<address>&a=<address>&name=<name>

- `v`:
  the form's version; an app refuses a higher one.
- `ca`:
  the SHA-256 of the CA's public key.
- `a`:
  an address, once for each.
- A key the app does not know is ignored.
  A later `otp` for the one-time sign-in is such a key:
  an app without it adds the server and signs in by password.

How the link reaches the app:

- **A (taken, for now).**
  The phone's camera reads the code and opens the link;
  Android hands it to the app, which the manifest declares for that host.
  Where the app does not take it, the site's page opens, with a button
  that opens the app and the way to install it.
  The Add form also takes a pasted link.
  No camera permission, no scanning library, nothing for F-Droid to approve.
- **B.**
  Also a scanner inside the app: a library and a permission,
  the "Android app" session's recipe changed.

A link is only as good as the place it came from:
anyone can make one, and a web page can open it.
So the app's rules for one are:

- it always asks before it adds,
  with the name and the addresses as the link gives them,
  and says that such a link comes from one's own Massimo;
- no fingerprint is compared where an address answers with a CA of that hash
  and with the link's node id; else the usual trust question follows;
- a link whose node the app already has changes nothing of the saved server,
  and says so, as the Add form does (`connect.js`, `saveNew`).

A user who confirms a stranger's link has a stranger's server in the list,
and its page asks for a password.
Block 11 is what stops the password from reaching it.

Who shows the link: the web page's system information, the app's Server info,
and the command line on the box for the first device.
The code's picture is made by the server, so one encoder serves all three.

Not tried: that Android, and the camera apps, pass the fragment on to the app.
Block 10's emulator test starts the app with such a link.

### The app's host (D22-B, D24-A)

`app.massimo.metaworx.ch` carries every link that is meant for the app,
one static page for each action: `/add` here, and AP Apartments' `/join`
and `/open` later.
The rule is one: every link on the host is for the app.
The project's site stays a website, with no page that takes data from a link;
the host has a privacy note of its own.
The site's privacy text says that it runs no scripts,
and its document pages load `docs.js` (`packaging/site/doc.html.in`):
found on 2026-12-13, not this plan's, and told to the owner.

The host is a GitHub Pages site of its own,
as one repository's site has one custom domain:

- a repository (proposed:
  `metaworx/massimo-app-host`) and the DNS record `app.massimo`,
  a CNAME to the organisation's Pages domain, with HTTPS enforced.
  The owner creates both;
- the pages' source and their tests live in this repository (proposed:
  `packaging/app-host/`), and are published to that one.
  Block 10 reads first how the release publishes the Homebrew tap with a deploy
  key (`.github/workflows/release.yml`),
  and proposes the same or a copy by hand, before it builds either.

`/.well-known/assetlinks.json` names each package with the certificate it is
signed with:

| Package | Signed with | Fingerprint from |
|---|---|---|
| `ch.metaworx.massimo` | the app key | `app/android/signing/app-cert.pem` |
| `ch.metaworx.massimo` | Play's app signing key | the Play Console, by the owner |
| `ch.metaworx.massimo.nightly` | the rolling key | `app/android/signing/rolling-cert.pem` |
| `ch.metaworx.massimo` | F-Droid's key, where it signs itself | the "Android app" session |

The upload key is not in it: no phone sees it.
The nightly is in it so that a link can be tried before a release.
The file is served with 200, as JSON and without a redirect.
A site published from a branch needs a `.nojekyll` file for the folder that
starts with a dot (as remembered; not tried).
One published by `actions/upload-pages-artifact` needs its
`include-hidden-files`, which version 5 has (its release notes,
read on 2026-12-13; not tried).
Block 10 tries the way it takes, before the owner's check.
The owner checks it with Google's statement list tester, and on a phone
with `adb shell pm get-app-links ch.metaworx.massimo`.

The page `/add`:

- static, one script, no resource from elsewhere, no referrer sent;
- it reads the fragment in the page alone and sends it nowhere;
- it shows the server's name and addresses as text, never as HTML;
- a button opens the app by an `intent:` link that names the release's package
  and the scheme `massimo:`, with the same data in its query,
  so that no other app takes it (as remembered;
  Block 10 tries it on the emulator).
  Where a browser knows no `intent:` link, the page shows the link's text
  to paste into the app;
- a later `otp` never travels over a scheme that any app can declare;
- it says how to install the app, and is kept out of search engines.

The app declares the host with `autoVerify`, for every path,
and the scheme `massimo:` for the button.

AP Apartments planned the same host in its Block 16,
with a join link that carries `fp=<certificate sha256>`,
and without the scheme `massimo:`.
Under this plan a link names the node id and the CA instead of a certificate.
That plan is another session's and is not changed here:
the owner is told, for its next revision.

The information file of 2026-12-13 on the page and `assetlinks.json`
(`GUIDELINES/messages/`,
not committed) was written for a path on the project's site;
this section replaces its host and its deploy.

### The password as the confirmation (D4-B)

OPAQUE gives both sides a session key that nobody relaying the messages learns.
A check value keyed from it over the node id and the CA key tells the app that
the server holding the user's password record is the one whose CA it is about to
pin.
That only helps where the app's own page asks for the password:
in the server's page, an impostor's page reads the password itself.

Whoever relays the exchange over a TLS of their own reads everything the server
answers.
So the exchange that carries the check value opens no session and
returns nothing else of use.
The app pins the CA on the check value, and signs in over the pinned
connection afterwards.

The app's own page runs OPAQUE already, for Store login (`connect.js`,
`makeProof`); a sign-in form of its own it has not.
The server's `GenerateKE2` output has the session secret, which is thrown
away today (`internal/store/opaque.go`, `StartOpaque`).

The app never recognises a server by its OPAQUE public key (D15-A): it
may change with a later `auth_version`.

### Collisions

- `connect.js`, `Bridge.kt`, `ServerStore.kt`, `Prober.kt` and
  `MainActivity.kt` are also the "Android app" session's and AP MobileApp's.
  Blocks 1, 7, 8, 10 and 11 change them;
  each is announced to the owner before it starts.
- AP AppPages has its phone checks open on the same pages.
- The bridge's contract version is 10; Block 7 takes the next.
- The roadmap's item 22 will rewrite `connect.js`.
  A block of this plan that lands after it is built on the TSX page.
- The backup and restore code is also the store plans'.
  Block 2 changes which key file a restore places,
  and that a backup holds none.
- AP Apartments' Block 16 builds on the app's host that Block 10 makes (D24-A),
  and adds its pages and its scanner.
  Its link's form and its word on the scheme `massimo:` differ ("The app's
  host").

## Implementation Plan

From this revision on a session of its own runs the blocks,
by the owner's `EXEC` of 2026-12-13.
It coordinates and verifies, and the plan is its from there:
its NOTEs, its revisions and its retirement.

Each block: a Sonnet sub-agent builds it on a branch of its own,
an Opus sub-agent reviews it from the code alone, then the commit,
the checks (`commit-msg.sh`, `changelog.sh check --staged`, `reflow.sh --check`,
`GUIDELINES/shared/tools/check`, each by its exit code),
the push and the pull request, opened ready.
The owner merges; CI is watched with `gh run watch`.

The review process (D16-A):

- Each revision of this plan was reviewed by an Opus sub-agent before its gate.
- Blocks 2, 4, 6, 7, 8, 10 and 12 get a second Opus review that plays the
  attacker, against the three attackers of the analysis' section 1, and,
  for Blocks 2 and 12,
  a thief of the key file with and without a copy of the store;
  its brief names the threat, not this plan's reasoning.
- Every derivation is fixed by a known-answer test:
  a fixed key file gives fixed public keys, in one vector file that the Go
  tests and the Kotlin tests both read.
  The app's tests verify signed answers and hand-over statements that the
  Go server produced.
- Block 3 is a check on real browsers and phones,
  before any CA certificate is written.
- After Blocks 10 and 12, one Opus review of the whole design as built ("The
  review of the whole").
- These are reviews by a model, not an audit by a cryptographer.

Local tests are focused, at `nice -n 10`, with `MASSIMO_ENV_FILE=/dev/null`;
UI tests only of the files a block touches;
the whole suite and the emulator are CI's.
Every new text has its key in all six `internal/server/ui/i18n/<lang>.json`.
Every block carries its `CHANGELOG.d` fragment and the documents it changes.
No build runs `./gradlew --stop`.
No secret, real serial, device name or real address goes into code,
a test or a document: `KEQ0000000`, `example.invalid`.

Order: Block 1 starts from `origin/maint/0.18` and reaches `main` by the upward
merge.
Every other block starts from `origin/main`.
The plan's own commits are on `maint/0.18` and reach `main` with that merge.
Before it a commit on a branch from `main` cannot cite the plan:
`commit-msg.sh` refuses a plan that the branch does not hold (tried on
2026-12-13).
Until then Block 2 is built and reviewed, and committed after.
Block 3 needs nothing built.
Block 4 follows Blocks 2 and 3; Block 5 follows Block 4;
Block 6 follows Block 5; Block 7 follows Blocks 4 and 6;
Block 8 follows Blocks 5 and 7; Block 9 follows Block 4;
Block 10 follows Block 7;
Block 11 follows Block 7 and the roadmap's item 22;
Block 12 follows Blocks 4 and 7.

Block 2 may land alone.
Blocks 4 to 10, Block 12 and the review of the whole land in one release:
in 0.19 if they are done before it is cut, else all in the next.
A release with plain HTTP off and without the app's pin on the CA would
leave every app asking at each renewal, with no way back to plain.
Block 11 comes when item 22 allows.

### Block 1: The app sends nothing by itself over plain HTTP (`maint/0.18`)

The findings H6 and H10 of the whole-code review of 2026-12-11, narrowed
until Block 8 (D6-B).

- Over a plain `http://` address the app makes no session check (`Sessions.kt`,
  `look`), posts no revoke codes (`Codes.kt`),
  attaches no key proof (`ServerApi.kt`,
  `exchange`) and does not open the server at the start (`MainActivity.kt`,
  `openAtStart`).
- Where a server's `https://` address answers too,
  that one is used (`Addresses.kt`, `pick`).
- A server with a plain address alone waits for a tap;
  with the tap it works as today.
- The login by fingerprint over plain HTTP: read first what
  `Bridge.kt`'s `fingerprint` and `Origins.kt`'s `plainOutside` allow, and
  bring them under the same rule.
- The clock learnt from a plain answer's `Date` (`KeyProof.kt`,
  `note`) is not kept.
- `docs/app.md`:
  what the app does over plain HTTP.

**Verification:**
unit tests of each guard with a plain and a TLS address; the emulator on CI;
no change of the page's contract.

### Block 2: One key file, `identity.key`

D10-A, D12-A, D13-A, D14-A, D15-A, D20-D.
Read first: `internal/store/opaque.go`, `identity.go`, `secret.go`,
`restore.go`, `store.go` (`start`), `downgrade.go`;
`internal/serverbackup/serverbackup.go`, `files.go`, `open.go`, `restore.go`;
`cmd/massimo/store.go`, `install.go`, `serve.go`;
the log alerts and how one is settled (`internal/server/audit.go`,
`backups_api.go`);
the fragment `CHANGELOG.d/Fixed/claude-restore-needs-opaque-key.md`.

- The file: `identity.key`, mode 0600, one PEM block with a label of its own,
  the bytes those of `opaque.key`.
- At the start of a writable store: where `identity.key` is missing and
  `opaque.key` is there, `identity.key` is written from it and synced.
  `opaque.key` and `node.key` stay, unused (Analysis, "A rollback").
  Both key files present with different bytes: the server refuses to start.
- The CA key and the signing key derive as in the Analysis; the sealing
  key and the OPAQUE keys as today.
- `node.key`'s public half goes into the record.
- The record and its checks (Analysis, "The record of the keys"):
  no key file is made for a store that has users or sealed secrets.
- Backups are signed by the derived key and hold no key file (D20-D);
  `Verdict` knows the box's former keys.
- The start option that includes the key file: in `serve`,
  in the settings file, in `install` and its later runs (Analysis,
  "The key file and the backups").
- The warning: its four occasions, its log line and audit entry,
  and how it is settled; `massimo install` prints it.
- The restore takes the key file from the backup where it holds one,
  from the box where it is the one the backup's record names,
  else from the file named, and refuses without.
  Its plan says what the box's keys will be afterwards.
  A backup made before this block restores.
- A restore that takes the backup's settings file keeps this box's line for the
  option; a key that the record lists as replaced is refused.
- The vector file of the known-answer tests.
- `docs/store.md`, `docs/server.md`, `README.md` (the key files, the backups),
  `packaging/README.md`, `docs/testing.md`.
  The `CHANGELOG.d` fragment says what an upgrade changes:
  backups no longer hold the key file.

**Verification:**
known-answer tests of both derivations; tests of each start case (fresh, copied,
both equal, both different, key missing with users); a rollback test:
the store opened by this build, then by the code as it was before,
signs a user in and reads a sealed secret;
a backup made by the build before this block restores,
with and without the identity;
a backup without the key file restores users onto a fresh store with the key
file named and keeps their passwords, and is refused without it;
with the option a backup holds the key file and restores as before;
each occasion of the warning raises it once, and each way settles it,
`log.settle` alone not;
a restore with the backup's settings file leaves the option as the box had it.

### Block 3: The CA's name limit, tried in browsers and on phones

A check, with no change to the project.

- A scratch CA with the limit of D17-A, marked critical,
  and a server certificate under it,
  made by a scratch program in `GUIDELINES/temp/servertrust/`.
- Installed and tried in Chrome and Firefox on the desktop, by this session;
  in Chrome on Android and Safari on iOS, by the owner.
- For each: a name inside the limit, a name outside it,
  an address inside and one outside.
- The result goes into the next revision of this plan and decides how
  Block 4 writes the limit.

**Verification:**
the table of results, each cell tried, none inferred.

### Block 4: The box's CA signs the server's certificate

D2-D, D11-A, D17-A, D18-A.
Read first: `internal/certs/selfsigned.go`, `certs.go`, `files.go`;
`cmd/massimo/tls.go`.

- The CA certificate: the derived key, no path beyond itself, the name
  limit of D17-A in the form Block 3 found to work.
  Written once; made again with the same key when `MASSIMO_TLS_NAMES`
  changes the limit or it nears its end.
- The server's certificate: a new key at each issue, the names as today,
  signed by the CA, renewed as today.
  The server sends it with the CA certificate.
- The hand-over (D18-A): at the first start with the CA the statement,
  of the kind `certificate` and in the Analysis' form, is signed with the
  last self-signed certificate's key; the statement and that certificate
  are kept and served, and the old key is deleted.
  Statements are served as a chain, which Block 12 extends.
- The box certificate's private key leaves the backups,
  unless the option includes it (Analysis, "The key file and the backups");
  a restore without it issues a new certificate.
- `massimo tls show` names the CA's fingerprint and its limit;
  a subcommand writes the CA certificate.
- `/healthz` names the CA key's fingerprint.
- The page's note on a self-signed certificate (`header.selfSigned`) speaks of
  the CA.
- `README.md`
  (TLS), `docs/server.md`, `docs/api-v1.md`.

**Verification:**
a certificate issued after a restart verifies under the CA certificate written
before it; a name outside the limit is refused,
and accepted after the limit grew;
the hand-over statement verifies with the kept certificate's key,
and the old key is gone after it;
a backup made without the option holds no private key of the CA or of the box's
certificate, and its restore issues a new certificate;
`massimo tls show` in a test.

### Block 5: TLS always on the server's port, and plain HTTP off

D7-A, D8-B.
Read first: `internal/serve/serve.go`, `tls.go`; `internal/certs/acme.go`,
`dns01.go`; `internal/server/auth.go` (trusted proxies, allowed hosts);
`internal/server/server.go` (HSTS); `cmd/massimo/update.go`,
`servetls.go`.

- First, the list of callers over plain HTTP: the integrations, proxies
  not named as trusted, the update helper, the packaging's health checks,
  the UI tests' servers.
- The server's port tells TLS from HTTP by the first byte;
  the listener of `MASSIMO_TLS_HTTP` and the Cubes' connections are not touched.
- The certificate by the name asked, and a record of the certificate
  shown on each connection (Analysis, "One listener").
- Plain HTTP as there, with the switch: a setting and an `install` option,
  naming more callers by address or range, or all.
  A refused plain request is logged with the setting that allows it.
- HSTS only on a connection that showed the public certificate.
- `/healthz` reports the certificate of the connection it answers on.
- The update helper's check and the packaging's follow.
- `README.md`
  (TLS, the upgrade), `docs/server.md`, `packaging/README.md`.
  The `CHANGELOG.d` fragment says what an upgrade changes:
  a proxy must be named as trusted,
  a caller over plain HTTP is allowed by the switch,
  and an app with a saved plain address needs `https://`.

**Verification:**
tests of a TLS and a plain connection on one port, from loopback,
from a trusted proxy, from a proxy not named and from another address;
of the certificate chosen, and recorded, for a public name, another name,
an address and no name;
HSTS present with the public certificate and absent with the box's;
the UI suite's servers start as before;
the systemd and Windows packaging checks on CI.

### Block 6: The signed answer

D9-A, D13-A.
Read first: `internal/server/server.go` (`/healthz`),
`auth.go` (`ParseAllowedHosts`, trusted proxies), `keyproof.go`;
the code behind `sysinfo.proxyHint`, which reads the proxy's certificate.

- One request without a sign-in: the app's random number, a purpose and
  the origin it used; the answer as in the Analysis.
- The proxy's certificates: a setting with their paths; each file's
  certificate and the one before it; a logged mismatch with what the
  system information reads.
- The server's own origins, as an explicit list.
- A rate limit, as the other requests without a sign-in have.
- Vectors for the app's tests.
- `docs/api-v1.md`, `docs/server.md`, `README.md` (behind a proxy).

**Verification:**
a test for each row of the Analysis' table,
the trusted proxy over TLS among them;
a request naming a foreign origin is refused;
a `Host` or forwarded header changes nothing of what is signed;
the vectors verify with a second implementation in the test.

### Block 7: The app pins the CA

D1-A, D17-A, D18-A, D21-D, D25-C.
Read first: `Prober.kt`, `MainActivity.kt` (`onReceivedSslError`, `der`),
`Bridge.kt` (`trust`, `probe`, `session`, `token`, `openKept`),
`ServerStore.kt`, `ServerApi.kt`, `connect.js` (`askTrust`, `fillCert`,
`addServer`).

- `Server` gains the CA's public key;
  the certificate's fingerprint stays for display,
  and for the hand-over until a CA is pinned.
- The trust check of the Analysis, in the app's own requests and in the WebView.
- The first contact: the trust sheet shows the CA's fingerprint, once.
- The hand-over, under the five rules of the Analysis.
- A new key: the statements of the kind `ca`, under the rules of "A stolen key",
  with its notice.
  The rule is built here, so that the first app that pins a CA can follow one;
  Block 12 builds the command that signs them.
- A server that moved: the probe follows a 301 and a 302 under the rules of
  "Redirects".
- The signed answer: before a session check, a token, a login key,
  a key proof or a revoke code goes to an address whose certificate the pinned
  CA did not sign.
  The result is kept for that address and certificate while the app runs.
- Server info shows the CA's fingerprint, its name limit, and the server
  certificate's fingerprint and end.
- The bridge's contract version rises.
- `docs/app.md`.

**Verification:**
Kotlin tests with the Go server's vectors: a certificate under the CA,
one under another CA, an expired one,
each signed answer and each of its failures; the hand-over: a right statement,
one over a connection of another CA, one for a server that has a CA pinned,
and the old fingerprint refused afterwards;
a statement of the kind `ca`: a right one, a chain of two, one whose old key
is not the pinned one, one over a connection of another CA,
one of either kind for another node id;
a redirect: to `https://` on the same host, to another host,
from `https://` to `http://` (refused), a sixth in a row (refused),
a 301 over TLS that moves the saved address, a 301 over plain HTTP and one
after a trust question that do not, a 302 that does not,
and nothing held sent before the target is verified;
the emulator on CI:
a renewal and an address change ask nothing, another CA asks;
`test_connect.py` for the sheet and Server info, in their four cases.

### Block 8: The app never asks less of a server than before

D3-A.

- A server that has shown a CA is never reached over plain HTTP, and
  never by the system's authorities alone without the signed answer.
- The Add form's step from `https://` down to `http://` (`connect.js`,
  `addressURLs`) is refused for a node the app knows with a CA.
- A plain announcement moves no address of such a server (`onFound`,
  `maybeMoveLan`).
- The take-on of another node (`TakeOn.kt`, `take`; the bridge's
  `takeNode`) drops the CA with the node: the new node is trusted anew.
- A server without a CA: as today,
  marked not private on its row and on Server info.
- Block 1's guard stays for those servers.
- `docs/app.md`.

**Verification:**
a test for each rule; the emulator on CI with a server that drops to plain HTTP
and one that presents a system-trusted certificate without the answer.

### Block 9: Browsers: the CA shown, downloaded and documented

- The web page's system information: the CA's fingerprint, its name limit,
  a download of the CA certificate.
- The CA certificate is served without a sign-in.
- A document for each platform Block 3 tried: installing the CA,
  what the limit means, the exception as the other way.
- The documents say plainly what an installed CA can do:
  whoever takes `identity.key` can pose, to a browser that has the CA,
  as any host inside the limit,
  the router and other devices of the home network among them.
  The exception for the one certificate does not have that cost.
- `docs/ui.md`, `README.md`.

**Verification:**
UI tests of the system information, in their four cases;
the download's bytes are the CA certificate.

### Block 10: A link, and its code, that adds a server

D5-B, D19-A, D22-B, D24-A, D25-C.
Read first: `packaging/site/` and its `privacy.html`;
`.github/workflows/site.yml` and the tap's publishing in `release.yml`;
`app/android/signing/README.md`; `AndroidManifest.xml`, `build.gradle` (the
flavours' package names).

- The link's form (Analysis), parsed in one place in the app; a version
  it does not know is refused with a message.
- The server makes the link and its code's picture; the encoder is a
  library of a permissive licence, named in the pull request.
- Shown on the web page's system information, on the app's Server info,
  and by a `massimo` subcommand in the terminal.
- The app takes the link from an intent and from the Add form's field,
  under the three rules of the Analysis: it always asks before it adds,
  it compares no fingerprint where the CA and the node id are the link's,
  and it changes nothing of a server it has.
- A link that moved: followed under the rules of "Redirects".
- The manifest declares the host with `autoVerify`, and the scheme `massimo:`.
- The app's host (Analysis, "The app's host").
  First the way its pages are published, put to the owner before it is built.
  Then, in `packaging/app-host/` with their tests: the page `/add`,
  `assetlinks.json`, the privacy note, `.nojekyll` and the `CNAME` file.
- The owner's steps, asked for when the block starts:
  the repository, the DNS record, Play's fingerprint, F-Droid's signer.
- `docs/app.md`, `docs/ui.md`, `packaging/README.md`; the roadmap gains
  the one-time sign-in as an item.

**Verification:**
the emulator test starts the app with a link and finds the question before the
server is added, and no fingerprint asked;
with a wrong `ca` or another node id it finds the trust question;
with a node the app has, nothing of that server changed;
with a higher `v` the message; unit tests of the parser,
unknown keys among them; the code's picture decodes to the link in a test;
a link without the data that redirects to one with it adds the server after the
question, and one that redirects to `http://`, or six times, does not;
the page's tests: the fragment shown as text, markup in a name not run,
no request made;
`assetlinks.json` parses and names the certificates this repository holds;
the emulator test starts the app's own component with the link,
as a build that is not verified is not offered an `https://` link on Android 12
and later (as remembered); the page's button opens the app on the emulator,
and `/add` answers 200.

### Block 11: The password confirms the server at the first sign-in

D4-B.
Waits for the plan of the roadmap's item 22, and may move into it.

- The server gives a check value keyed from the OPAQUE session key over
  the node id and the CA key (`internal/store/opaque.go`), in an exchange
  that opens no session and returns nothing else.
- The app's own page has the sign-in form;
  with a right check value the app pins the CA without a trust question,
  and signs in over the pinned connection.
- `docs/app.md`, `docs/api-v1.md`.

**Verification:**
a test that a server with another CA and the same password record fails the
check; that a relay which changes the CA fails it,
and has read no session token and nothing that opens one; the emulator on CI.

### Block 12: A stolen key: the box takes a new one

D21-D, D23-A.
Read first: Block 2's code as merged; `internal/store/secret.go` (how
`secret.key` was retired and the secrets sealed again); the ways a forgotten
password is set today (`cmd/massimo`, the users' and the sign-in's routes);
what else reads the key file.

- First the list of what is keyed from the file, in the pull request:
  each made anew by the command, or shown not to depend on it.
- The command (Analysis, "A stolen key"), with the server stopped:
  the new key file, the old one retired, the secrets sealed again,
  the password records removed and the sessions ended,
  the new CA certificate and server certificate,
  the statement of the kind `ca` added to the chain,
  the former keys recorded, the warning of D20-D raised.
- `opaque.key` gets the new bytes and `node.key` is retired,
  while they lie beside the key file.
- A start finishes a command that stopped after the store changed.
- What a restore still takes from a backup made before the new key,
  put to the owner where it loses data.
- It says before it runs what stops working, and asks once.
- A failure half-way leaves the box as it was.
- The first start after it logs the new key's fingerprints.
- `docs/server.md`, `docs/store.md`, `README.md` (a stolen key): the command,
  what to do in a browser that has the old CA, the passwords,
  and that a copy of the old key file opens the secrets of older backups.

**Verification:**
a test of the command on a store with users, sealed secrets and sessions:
the secrets read under the new key, no password record and no session left,
the old sign-in refused, the statement verifies with the old CA key,
a backup signed before is "this box";
a stop at each step leaves a box that starts with the old key,
or whose next start finishes the command;
the code as it was before Block 2 starts on the new key;
a restore refuses the replaced key, from a backup and from a file;
the emulator on CI: an app that pinned the old CA follows to the new one
with the notice and without a question,
and an app that meets another CA without a statement asks.

### The review of the whole

After Blocks 10 and 12, before the release that carries Blocks 4 to 10 and 12:
one Opus review of the design as built, from the code and the documents,
asked by name about

- the key file's bytes used as they are and as the derivations' input;
- a TLS key that signs the answer;
- the hand-over statement;
- the statement of a new key, and what the old key's thief can do with one;
- the CA key that signs a statement besides certificates;
- every redirect the app follows;
- the link, and what a stranger's link can reach;
- every path by which the app sends something it holds.

Its findings are fixed, or put to the owner, before the release.
Block 11 gets the attacker's review of its own.

### Before the retirement

- The roadmap: item 21 is done by Blocks 6 and 7;
  item 22's open point on a plain LAN address is settled by Blocks 1 and 8;
  item 7's local CA is Block 4's, for the box itself.
- The roadmap gains: `opaque.key` and `node.key` retired in the release
  after the one that carries Block 2, with the rule for a downgrade.
- The owner's steps of Block 10:
  the repository and the DNS record of the app's host,
  and its `assetlinks.json` checked.
- AP Apartments' session told, through the owner, of the host as built,
  of the link's form and of the scheme `massimo:`.
- The owner's phone checks of Blocks 3, 7, 10 and 12.
- The analysis goes with the plan: kept or removed, decided at the retirement.

## Proposed commit messages

- The plan: `chore(aps): +ServerTrust v1.0, with its analysis`, committed
- This revision: `chore(aps): +ServerTrust v1.1`
- Block 1: `fix(app): The app sends nothing by itself over plain HTTP`
- Block 2: `feat(store): One key file, identity.key, holds the box's identity`
- Block 3: none; its result rides in the plan's next revision
- Block 4: `feat(certs): The box's own CA signs the server's certificate`
- Block 5: `feat(serve): The server's port always speaks TLS, and plain
  HTTP is for loopback and trusted proxies`
- Block 6: `feat(api): The server signs an answer that binds it to an address`
- Block 7: `feat(app): The app trusts a server by its CA, at every address`
- Block 8:
  `feat(app): A server that has shown its CA is never reached with less`
- Block 9:
  `feat(ui): The system information shows the CA and offers its certificate`
- Block 10: `feat(app): A link, and its code, adds a server without a
  fingerprint to compare`
- Block 11: `feat(app): The password confirms the server at the first sign-in`
- Block 12:
  `feat(store): A command gives the box a new key, and the apps follow it`

Pull request titles: `merge(ServerTrust/Block-<n>): <headline>`.

## Change History

- v1.0 (2026-12-13): first revision, by `PLAN+`,
  on the analysis of 2026-12-13 and the owner's answers of that day; D2-D, D5-B,
  D7-A, D8-B, D9-A, D10-A, D11-A, D12-A, D13-A and D17-A taken; D1-A, D3-A,
  D4-B, D6-B, D14-A, D15-A and D16-A planned as recommended; D18,
  D19 and D20 asked; reviewed by an Opus sub-agent before its gate,
  and its fifteen findings worked in: the key files stay for a rollback,
  the restore's key (D20), the first sign-in that opens no session,
  the question a link always asks, the hand-over's rules, HSTS as it is today,
  the record of the certificate shown, and what an upgrade breaks.
- v1.1 (2026-12-13): by `PLAN+`, on the owner's answers of that evening.
  D18-A, D19-A, D20-D, D21-D, D22-B, D23-A, D24-A and D25-C taken.
  New: Block 12, the command that gives the box a new key,
  with the statement's one form and the app's rule in Block 7;
  the Analysis' "The key file and the backups", "A stolen key",
  "Redirects" and "The app's host".
  Changed: a backup holds no key file unless a start option includes it,
  with its warning (Block 2);
  the link is `https://app.massimo.metaworx.ch/add#...`, on a host of its own
  that Block 10 builds;
  the app follows 301 and 302, for a server and for a link (Blocks 7 and 10);
  blocks from `main` wait for the plan to reach it;
  a session of its own runs the blocks, and the plan is its from here.
  Reviewed by an Opus sub-agent before its commit,
  and its eleven findings worked in:
  the box certificate's key leaves the backups too;
  a restored settings file does not turn the option on;
  a replaced key is not restored; a new key keeps the rollback's files in step,
  and a start finishes a command that stopped;
  a 301 moves the saved address only over TLS;
  a statement counts for its own node only;
  the page's button names the app's package; the warning's right and its state.
