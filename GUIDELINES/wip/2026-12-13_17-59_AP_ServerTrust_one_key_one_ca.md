# AP ServerTrust v1.4: One key, one CA

## TL;DR

A Massimo server gets one key file and a certificate authority (CA) of its own,
and the Android app trusts a server by that CA's key at every address.
Plain HTTP ends for everything but the machine itself and trusted proxies.

- key files: two → `identity.key`; backups hold none unless an option says
- certificate: self-signed → signed by the box's CA, name-limited
- listener: TLS always; plain for loopback and trusted proxies
- app: pins the CA; renewals and moves ask nothing;
  a server with a CA gets no question
- public or proxied address: node id alone → a signed answer
- a key learned at a public address only narrows
- at home: the public URL, dialled at the LAN by a proxy in the app;
  a learned key also needs a relay on the box; a browser takes its session
- first contact: also a link; a stolen key: a command, apps follow
- open: D52
- state: Blocks 1 to 8 and 10's app merged; 12 built; next 13, then 9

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
13. LAN through the proxy
14. A browser takes its session to the home address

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

The owner's, on 2026-12-13 to 2026-12-16; the next is D53.
D52 is open (below).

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
- **D26-A.**
  The login by fingerprint is refused over every `http://` address,
  the home network's private ranges included,
  whether the user's tap or the page starts it.
  A server with a plain address alone signs in by password.
  The rule is `Origins.keyAllowed`; the password's proof keeps
  `Origins.plainOutside`.
  Block 1 went further than its text on the owner's word.
- **D27-A.**
  No key is made over `http://` either (Store login, the sign-in's switch,
  `ServerApi.createKey`), carried out with D26-A.
- **D28-A.**
  The old backups hold the key that becomes the CA's:
  Block 2's warning and the documents say so, and a new key (Block 12)
  closes it.
  Taken as recommended ("EXEC as recommended").
  Not taken: Block 4 issues no CA on a box that ever had a backup until a new
  key is made (B).
- **D29-A.**
  The upward merge into `main` waits for the "Fix flaky tests" session's merge.
  Moot since: the upward merge became a pull request of its own after #740.
  Not taken: open "merge: maint/0.18 into main" now (B).
- **D30-A.**
  The web page's restore of a default backup, which is refused without an
  `identity_key` field, gets the field: it went into Block 2's own pull request
  as a separate last commit (TSX, the six languages, the UI tests), and is
  built.
  Not taken: a follow-up before the release (B), leaving it to the CLI and the
  API (C).
- **D31-A.**
  On `main` a bound login's proof goes over plain HTTP for the user's own acts
  (a tap, `setToken`, sign-out, Remove),
  where Block 1 read "attaches no key proof" as "by itself".
  What never goes over plain HTTP is the kept key's secret.
- **D32-A.**
  The clock learnt from a plain answer's `Date` is not kept:
  an `http://` address takes what was learnt at the same server's `https://`
  address, else none; where more than one entry has that address, none.
- **D33-A.**
  Block 4 was built before the phone half of Block 3 (2026-12-14).
  The results came the same day (Analysis, "The CA and its name limit")
  and changed nothing in the code.
- **D34-C.**
  Block 4 stays as built.
  The CA's installation is offered and documented only where its limit was
  seen applied: Windows, macOS, desktop Linux and current iOS.
  For Android the app, and no installation of the CA,
  Firefox on Android included, since its CA lies in the store Chrome reads.
  The CA's fingerprint is shown, so that it can be checked at the installation.
  Not taken: an intermediate with the limit under a root whose random key is
  kept nowhere (A), keeping Block 4 and only warning (B).
- **D35-E.**
  Where D17-A takes the admin's names from:
  `MASSIMO_LOCAL_NAMES` (new; `serve -local-names`, `install -local-names`)
  names the box's own certificate in every mode, a public domain among them;
  `MASSIMO_TLS_NAMES` names it in `off` and `self-signed`, is ignored with a
  log line in `files`, and names what to get from Let's Encrypt in `acme`;
  `MASSIMO_TLS_CERT` and `_KEY` are the admin's certificate.
  The supplied certificate (files or Let's Encrypt) answers its own names once
  loaded, the box's everything else, and the box's lists no DNS name the loaded
  one covers.
  The CA certificate is never narrowed by itself:
  `massimo tls ca -renew` alone does, and a warning comes once per name
  when a public name first enters what the CA may sign.
- **D36-B.**
  The signed answer is signed by a certificate of its own, not the server's
  TLS key (Analysis, "The signed answer").
  It closes the finding that a stranger behind a public proxy reads the box's
  names from the answer.
- **D37-A.**
  The signed answer also carries the CA's public key (`ca_key`,
  SubjectPublicKeyInfo in base64, never the CA certificate),
  and the app keeps it after the first proof at a publicly trusted address of
  a server it has pinned nothing of.
  A key so learned only narrows what the app accepts and adds no acceptance of
  its own: else whoever held a publicly trusted certificate for the name at
  the first asking would hold every address of the server, the LAN one
  included, with any certificate under their key.
  It is stored apart (`learned_ca`); `ca` stays what a user or the pinned
  certificate confirmed.
  This changed the server's protocol after the plan's text;
  the signed answer was in no release.
- **D38-B.**
  An address that answered `cert` and then answers `origin` stays refused until
  the server is added again.
- **D39-D.**
  A server with a CA, confirmed or learned, gets no certificate question.
  Where its address shows another CA, or a certificate that does not fit its CA,
  the page says one error and nothing else; the ways on are the take-on,
  where another server id answers, and Remove with a new Add (Block 8).
  D39's other letters (A to C, E and F) were weighed and are not taken, and
  none is reused; a confirmation dialog on the take-on (F) was declined,
  so the take-on has none, only a hint in its warning.
- **D40-A.**
  Block 8 closes without loosening the rule for a server that holds only a
  learned key: its LAN address is not opened by the learned key alone, the
  app says so truly, and the ways on are the public address or Remove and Add
  at the LAN address.
  Block 13 is to try to make the LAN address work (D40-J).
- **D40-J.**
  Block 13, "LAN through the proxy": a learned-key server opens at its LAN
  address under the system's normal check, with no question and no loosened
  rule.
  It adopts D40-E only where the box already holds the public certificate
  itself (Block 5 serves it by name already, so for such a box only the app's
  side is new) and adds the relay for the proxied case.
  Its first step, how the WebView reaches the address, is done,
  and the owner's decision after it is D42-A.
- **D41-A.**
  Block 13 lands in the same release as Blocks 4 to 10 and 12,
  and the review of the whole waits for it,
  unless the owner drops or changes Block 13 after its first step.
  He kept it after that step (D42-A), so it ships with the release.
  Not taken: a later release for Block 13,
  the review of the whole not waiting for it (B).
- **D42-A.**
  Block 13 stays.
  The app side is route 2b of its first step:
  a `CONNECT` proxy inside the app, on 127.0.0.1,
  set with `androidx.webkit` `ProxyController`,
  which splices to the box's LAN address.
  Route 3, split-horizon DNS on the LAN,
  is documented as an option on the same relay.
  Not taken: route 2b alone (B),
  Block 13 dropped and the release with D40-A's limit (C).
- **D43-C.**
  The app host's repository publishes `packaging/app-host/` from this
  repository's public `main` by a workflow of its own, which the owner runs.
  Not taken: a workflow on `main` here with a deploy key (A),
  copying by hand (B).
- **D44-A.**
  After a network change the app switches its route silently, on the same page.
  Where that fails, the page's warning that the server cannot be reached gets
  "Retry now", and in the app "Search the local network"
  (on a private network alone) and "Back to the server list".
  The switch is Block 13's;
  the warning's buttons go to a revision of AP AppPages.
  Not taken: both in Block 13 (B).
- **D45-A.**
  The app learns the box's LAN addresses from what the server tells a signed-in
  user already (`GET /api/v1/app-link`, Block 10),
  and tries them when the public address fails,
  with the same checks and nothing sent before they pass.
  It must have learned them before; a box in a container may report a wrong one.
  A browser gets only a link that opens the home address
  (a certificate warning, a new sign-in), and pings nothing:
  the page's security policy, the browser's local-network permission and the
  certificate stand against it.
  Not taken: the browser pings (B), discovery alone (C).
- **D46-B.**
  A one-use handover token moves a browser's session to the home address,
  so that opening it there asks for no new sign-in (Block 14).
  It is built as a small block of its own, for the browser alone.
  Not taken: recorded with the roadmap's one-time sign-in item (A).
- **D47-B.**
  A backup made before a new key gives its users back instead of being refused:
  the owner, "only by owners or the commandline with a special confirmation
  dialog and a --force flag".
  On the command line `--force` and an interactive confirmation that lists the
  accounts and providers are both required.
  Not taken: the refusal kept (A).
- **D48-A.**
  A new push key comes with the new key; browsers register again silently when
  next opened, and the box sends one last notification with the old key.
  Not taken: the push key kept (B).
- **D49-A,** with the sign-in providers.
  Such a restore brings only the accounts and roles that are missing,
  with no password, key, factor or identity link;
  a missing provider comes back disabled, without its client secret,
  with auto-create off; the confirmation lists accounts and providers.
  Not taken: API keys, second factors and links too (B).
- **D50-A.**
  A backup that names this box and is not signed with its current key follows
  that rule for everything that lets someone in: an owner's confirmation in the
  web page, or on the command line `--force` and an interactive confirmation,
  and no password, key or token
  (which backups and what: Analysis, "A stolen key").
  It does not cover a backup that poses as another box's.
  Not taken: only documented (B).
- **D51-A.**
  The same page at home goes into Block 13:
  on a WebView with `PROXY_OVERRIDE`,
  for every server with a public address the page is the public URL,
  and the proxy inside the app only chooses where to dial;
  checked on a real phone before the block's pull request.
  Not taken: a block of its own (B), dropped (C).

The other letters of D40 were weighed and are not taken, by the owner's wish;
none is reused:

- **D40-B.** One sheet confirming the learned key.
- **D40-C.**
  Under a learned key, accept at the record's saved LAN address
  (a literal private IP or a `.local` name, `https` only)
  a certificate the system does not vouch for,
  where a fresh signed answer of the kind `cert`
  (the app's own number, the record's node, verified under the learned key)
  names exactly the connection's leaf: the narrowed signed answer.
  It is safe against a keyless attacker on the LAN
  (a relay, a replay and a swapped certificate all fail).
  It is rejected because a planted key, a publicly trusted certificate for
  the public name held only at the very first asking, would then be usable
  from the LAN or a hostile Wi-Fi until the user removes the server.
- **D40-D.** A confirmation at the public add.
- **D40-E.**
  The public certificate served on the LAN by the box without a relay.
  Weighed as the only mechanism, it covers only a box that holds the public
  certificate itself, and for a box behind a proxy it would need the
  certificate and its key copied onto the box, which D9-A forbids.
- **D40-F.** A promotion of the learned key after the first login.
- **D40-G.** The narrowed signed answer (C) with the first LAN address only.
- **D40-H.** The first LAN address only, with no proof.
- **D40-I.**
  C with a proof at the public address in the same run.
  It would close the planted-key hole, and locks out phones that cannot reach
  the public address from home.
- **D40-K.** C now, and J removes it later.

The reason D37-A's rule stands: a learned key adds no acceptance of its own.

Considered by the owner and not decided:

- **D28-C.**
  An automatic rotation of the key by the update, since a backup made before
  Block 2 still holds the old key's bytes: the owner asked whether the new
  version could not run Block 12's command by itself.
  It needs `PLAN+` and is for later; nothing is built.
  Its cost is that every password is set again (D23-A).

Waiting for the owner:

- **D52. Does Block 14 ship in the release that carries Block 13?**
  - **A (recommended).**
    It is not tied to that release: it is a convenience.
    The review of the whole takes it where it is built by then;
    else its own attacker review stands for it.
  - **B.** It ships with that release, and the release waits for it.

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
  `packaging/app-host/` (D24-A);
- the two settings of Block 13's relay, `MASSIMO_RELAY_NAMES` and
  `MASSIMO_RELAY_PROXY`.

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
- The buttons of the page's warning that the server cannot be reached
  (D44-A): a revision of AP AppPages.
- The F-Droid recipe, the "Android app" session's.
  This plan adds no library to the app and no permission.
- For the "Android app" session and the roadmap:
  on the emulator, a build targeting API 37 without `ACCESS_LOCAL_NETWORK`
  could not connect to an on-link LAN address,
  and one targeting 36 could (Block 13's first step, 2026-12-16:
  the sub-agent's report, not checked).
  The app targets 36 (`app/android/app/build.gradle.kts`).
  It is not Block 13's alone.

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
- With it the key file travels with the users and sign-in, as `opaque.key` does
  today (Block 2 built it so: the identity scope carries `node.id` and
  `tenant.id` and no key file), and the box certificate's key with the TLS files.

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

The names the admin adds are those of `MASSIMO_LOCAL_NAMES`, and of
`MASSIMO_TLS_NAMES` with `off` and `self-signed` (D35-E, which replaced the
plan's first reading, that they were `MASSIMO_TLS_NAMES` alone).

What browsers and phones did with the name limit (Block 3, tried on
2026-12-14 with the CA certificate as Block 4 writes it, marked critical,
installed in the browser or the system; the server certificates were opened by
address; inside the limit: the address, `heating.local`, `box`;
outside it: `x.box`, a foreign name, a public address):

| Browser | Inside | Outside |
|---|---|---|
| Windows: Chrome 158, Firefox 162 | accepted | refused |
| macOS Sequoia: Safari 27.2, Chrome 159, Firefox 162 | accepted | refused |
| Linux desktop: Chrome 156, Firefox 162 (with openssl and Go) | accepted | refused |
| iOS 27: Safari | accepted | refused |
| Android 17: Firefox 163 | accepted | refused |
| Android 17: Chrome 159 | accepted | **accepted** |
| iOS 12.5.8: Safari | accepted | **accepted** |

So Chrome on Android and the old iOS apply no limit of an installed CA.
The excluded `.box` is needed: without it desktop browsers accept `x.box`.
Between iOS 12.5.8 and 27 nothing was tried; from which version the limit
holds is open.
D34-C follows from the table: the CA is installed in a browser only where the
limit was seen applied.
A limit on an intermediate (D34-A) was tried: Chrome on Android, both iOS
versions and desktop Firefox applied it, Firefox on Android opened nothing,
unexplained.

What Block 9 needs from the tries:

- iOS uses an installed CA only once it is switched on under Settings,
  General, About, Certificate Trust Settings; iOS 12.5.8 needed a restart too.
- A CA sent with `Content-Disposition: attachment` did not install on iOS (the
  likely cause; without the header it did).
- Firefox on Windows did not use the system's store, it imports the CA itself;
  on macOS it used the keychain.
- Whoever stands between the box and a browser while the CA is downloaded can
  hand it another one; the fingerprint is the check.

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
  the push key is made anew (D48-A);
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

A backup names this box where it gives this box's node id
(read from its store; the manifest holds none)
or one of this box's public key fingerprints.
Such a backup gives what lets someone in only by the confirmation
when it is signed by a key this box never had,
or by any former key on a box where `new-key` has run
(all of those were made before a new key, D47-B).
On a box that never ran `new-key`, its own former keys
(`node.key`, a restore's) restore as before.

The confirmation is an owner's in the web page;
on the command line it is `--force` and an interactive confirmation that lists
the accounts and providers, both required
(D47-B, D50-A).
With it come the missing accounts and roles, and the missing sign-in providers,
disabled, without client secret and with auto-create off;
no password, key, factor, identity link or token (D49-A).
Block 12 lists it scope by scope.
This does not cover a backup made up and signed with a key of the thief's own
that names no key or node of this box,
which restores as another box's: the documents say so.

The old push key pair is kept, sealed under the new key, until the server's
first start after the command, which sends the last notification with it once
and then drops it with the old subscriptions (D48-A).
A failed send is not repeated and keeps nothing.
A restore never brings the old pair back.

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
A link made before the new key names the old CA.
The app follows no statement from a link,
which holds a key's fingerprint and not the key:
where the address needs the CA it asks its trust question,
and at an address the phone trusts it adds the server as it does any other
("As built", Block 10).

### The signed answer

The app must know at a public or proxied address that the server behind
it is the one whose CA it pinned.
The node id alone is public (`/healthz`, the announcement).

The answer is signed by a signing certificate of its own (D36-B), and
carries that certificate, which the CA signed, and the CA's public key (D37-A).
So the CA signs no answer (D11-A), and the app verifies with ECDSA P-256,
which every Android version of the app has.
Ed25519 is in the platform only from Android 13 on (not checked here).

The signing certificate (D36-B):

- an ECDSA P-256 key made in memory at each start, never written to disk;
- its certificate signed by the box's CA, with no DNS name, address or other
  subject alternative name, key usage digital signature alone,
  extended key usage document signing alone (RFC 9336, since a certificate
  with none is good for every purpose, a server's among them),
  and no server authentication;
- marked as signing-only by the subject common name exactly
  `massimo server proof`, which no server certificate of the box can get;
- the same life as the server certificate (825 days), never past the CA
  certificate, starting on a whole day one to two days before it is made,
  so that it does not tell when the box last started;
- made again, with a new key, by the certificate watcher where fewer than
  30 days remain or the time is before its start, and by a request that finds
  the time outside its dates;
- without the CA key the request is refused.

The app takes a signing certificate only where the pinned CA key signed it,
it is within its dates, it carries exactly that common name,
and its key verifies the signature;
its TLS rule refuses a server certificate with that common name,
since the rule of the pinned key does not compare names.
Accepted: the certificate's issuer lets a stranger behind a public proxy link
that address to the box's CA.

The request is `POST /api/v1/server-proof`,
`{"purpose", "nonce", "origin"}`, answered with
`{"text", "signature", "certificate", "ca_key"}`,
the certificate the signing certificate alone.
There is one purpose, `address`.
The app's random number is 32 bytes in one spelling of base64.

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

No TLS key signs this text: the signing certificate's key is none of
a connection's, so a TLS 1.2 signature, which covers a number the client
chooses, cannot be made to read as an answer (D36-B).

What the app does with the answer, as built in Block 7:
it remembers the kind of answer at an address and refuses a later change from
`cert` to `origin` (D38-B); in `cert` mode it requires the certificate shown to
be within its dates, compares the leaf alone and never a certificate of the
chain; it accepts an `origin` answer only where a system root vouched for the
address, never one the user added; and it never reads an answer as binding a
path.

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

A link that moved (Block 10, as built):

- a link whose fragment holds the data is read as it is, whatever its host:
  the app asks before it adds, and trusts nothing of a link;
- an `https://` address without the data is asked where it moved,
  with no cookie and nothing of the app's:
  a pasted one where nothing answers at it as a server's address,
  a tapped one at the app's own host alone,
  since another app can make up an intent that names any host;
- a 301 or a 302 is followed, five in a row at most, to `https://` only,
  the fragment carried along where the target names none,
  the body not read, and the whole takes 15 seconds at most;
- the first address that holds the data is the link,
  else the app says that the link holds no server;
- only on the user's own act: a pasted link, a scanned code, a tapped link.

So the page can move to another address by a redirect,
and a pasted short link works.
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
  the SHA-256 of the CA's public key,
  in unpadded base64 of the URL's alphabet; absent without a CA.
- `a`:
  an `https://` address, once for each, six at most.
- A key the app does not know is ignored.
  A later `otp` for the one-time sign-in is such a key:
  an app without it adds the server and signs in by password.
- The app takes the same data as the query of a `massimo:` address.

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
So the app's rules for one, as built, are:

- it always asks before it adds,
  with the name and the addresses as the link gives them, as text,
  and says that such a link comes from one's own Massimo;
  nothing is requested before the answer;
- no fingerprint is compared where an address answers with the link's node id
  and a CA of the link's hash, which the app then pins,
  or with that node id over a certificate the phone trusts;
  else the server is added as an address typed is, with the trust question;
- a link whose node a saved server has changes nothing of that server
  and says so, without a question;
- the link's other addresses are saved beside the verified one
  only where a CA is pinned;
- an address is taken only of printable ASCII, at a port there is,
  and never the phone's own;
  a name keeps nothing that hides, reorders or draws nothing,
  and two combining marks on a character at most.

A user who confirms a stranger's link has a stranger's server in the list,
and its page asks for a password.
Block 11 is what stops the password from reaching it.

The server makes the link and the picture of its code
(`GET /api/v1/app-link`, capability `read`;
`internal/applink` and `internal/qrcode`, with the vendored `rsc.io/qr`,
which the one-time codes' picture used already).
The web page's System info shows both to every role,
the app's Server info while it holds a session,
and `massimo link` prints them on the box for the first device.
The addresses are the server's own,
never a request's `Host` or a proxied address:
`MASSIMO_PUBLIC_URL`, the public certificate's host names,
the interfaces' addresses and the announced name
(`docs/api-v1.md`, "The link").
A box behind a proxy sets `MASSIMO_PUBLIC_URL`.
The app learns the box's LAN addresses from the same answer (D45-A).

The emulator case that starts the app's own component with a link passed in
#768's CI; no phone and no camera's scan was tried,
so nothing says that a camera app passes the fragment on.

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

- a repository `metaworx/massimo-app-host` and the DNS record `app.massimo`,
  a CNAME to `metaworx.github.io`, with HTTPS enforced.
  The owner creates both;
- the pages' source and their tests live in this repository
  (`packaging/app-host/`);
  that repository publishes them from this one's public `main` by a workflow of
  its own, which the owner runs (`workflow_dispatch`), with no secret, and what
  is published is tied to a commit (D43-C).
  A push here publishes nothing by itself.

None of it is built or published yet.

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
and the scheme `massimo:` for the button (#768).
Until the host serves `assetlinks.json`,
the `https://` link does not open the app by itself,
and a link is pasted into the Add form.

AP Apartments planned the same host in its Block 16,
with a join link that carries `fp=<certificate sha256>`,
and without the scheme `massimo:`.
Under this plan a link names the node id and the CA instead of a certificate.
That plan is another session's and is not changed here:
the owner is told, for its next revision.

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

### The WebView's route to a LAN address (Block 13)

Android's WebView has no API to send a TLS name other than its URL's host.
The routes were tried on 2026-12-16 by a sub-agent, on emulators only,
the table on the android-34 image with WebView 113.
The box was stood in by a small relay on the ClientHello's server name,
the reverse proxy by a second host,
the publicly trusted certificate by a test CA in a throwaway app's network
security config, under `box.example.invalid`;
nothing of Massimo's server or app was used.
The code and the logs are lost with the worktree they were in,
and what follows is the sub-agent's report, not checked against them:
Block 13's own tests prove the route again.

| Route | Result | What was seen |
|---|---|---|
| 1. `https://<LAN address>:<port>/` | fails | no SNI for an address; the certificate check fails |
| 2. `ProxyController` to a `CONNECT` proxy on the box | works | SNI, check, origin and `Host` are the public name's; needs plain `CONNECT` from the LAN, against D8-B |
| 2b. The same proxy inside the app, on 127.0.0.1 | works | as 2; the box gets only the TLS bytes |
| 3. Split-horizon DNS, no app change | works, with limits | needs the box on the public URL's port; Private DNS set to a named provider bypasses it |
| 4. `shouldInterceptRequest` | fails | a POST arrives with no body; server-sent events stall |

Seen besides:

- the app's own requests work: a socket to the LAN address with the public
  name as SNI and the default hostname check;
- a proxy's password through `onReceivedHttpAuthRequest`:
  tried on WebView 83, 113 and 145;
- `PROXY_OVERRIDE` and the reverse bypass list: present on WebView 113 and 145;
  83 lacks the bypass, and lacks what the app requires today;
- WebView 145 sends a ClientHello of about 1.8 KB in two or three reads.

Not tried: a phone, a vendor's WebView, WebView 84 to 112, a real certificate,
Massimo's own server, app, signed answer and `PinningTrustManager`,
a real reverse proxy, a network change, the app in the background, IPv6,
HTTP/3, a second app against the port.

### One page over two routes (Block 13, D51-A)

Tried on 2026-12-16 by a sub-agent, on emulators with WebView 113 and 145,
with the real server and a test reverse proxy:
the page at the public URL, and the app's proxy dialling the LAN address or
the public one.
What follows is its report, not checked again.

- It works for a server with a pinned box CA behind a reverse proxy
  (`onReceivedSslError` proceeds by the CA; no relay on the box)
  and with a public certificate on the box (no callback).
  It does not for a learned-key server, which needs Block 13's relay;
  the relay's route can use the same proxy.
- Scripts, the sign-in's WebAssembly, `fetch`, writes and event streams work.
- A decision to proceed is remembered per host and certificate, not per port,
  until a restart, a new leaf, `clearSslPreferences` (for new connections
  alone) or a valid certificate seen:
  a switch to the public route calls it and drops the tunnels.
- A cache filled over the public route breaks loading over the LAN certificate,
  a blank or unstyled page:
  `clearCache(true)` at each switch to the LAN, or `LOAD_NO_CACHE` while on it.
- Closing the tunnels replays a `PUT` in flight, which is then executed twice:
  a new proxy port for each route, and the old tunnels closed some seconds
  later.
  A dead path must still be closed, so the web UI should send `Idempotency-Key`
  on its writes; the server keeps it already (`internal/server/commands.go`),
  and the page sends none today.
- A hostile host at the LAN address would see the public name in the
  ClientHello: the app probes by the address and checks the CA before it routes.
- The app's own requests can keep dialling the LAN address as today.
- The service worker is never registered in the WebView.
- HSTS received over the public route does not stand in the way:
  the decision to proceed still works, also with the HSTS record kept across a
  restart (WebView 113 and 145).
- An open server must name its public host (`MASSIMO_PUBLIC_URL`):
  its host check takes that name, those of `MASSIMO_ALLOWED_HOSTS` and of its
  certificates (`internal/server/auth.go`, `openHostAllowed`).

Not tried: a real phone, Android below 14, the real app, nginx, preloaded HSTS
names, Private DNS, a VPN, IPv6 alone, Doze.

### Collisions

- `connect.js`, `Bridge.kt`, `ServerStore.kt`, `Prober.kt` and
  `MainActivity.kt` are also the "Android app" session's and AP MobileApp's.
  Blocks 1, 7, 8, 10, 11 and 13 change them;
  each is announced to the owner before it starts.
- AP AppPages has its phone checks open on the same pages.
  Agreed with AP AppPages v1.4:
  its blocks that change `connect.js` come after #764 and #768, both merged.
  The warning's buttons (D44-A) are its revision's,
  and Blocks 13 and 14 change the same page (`app.js`, the server's sign,
  `ui/src/header/ServerSign.tsx`).
- The bridge's contract version: Block 7 took 11 and Block 10 took 12 (#768);
  Block 13 takes none, no call or field of the bridge changing;
  the numbers go in merge order.
- The roadmap's item 22 will rewrite `connect.js`.
  A block of this plan that lands after it is built on the TSX page.
- The backup and restore code is also the store plans'.
  Block 2 changes which key file a restore places,
  and that a backup holds none.
- AP Apartments' Block 16 builds on the app's host that Block 10 makes (D24-A),
  and adds its pages and its scanner.
  Its link's form and its word on the scheme `massimo:` differ ("The app's
  host").

### As built: Blocks 1 to 8, 10 and 12

What the blocks left that later work, a reviewer or the owner needs.
What each built and how it was proved is in its commits and the documents.
For Blocks 1 to 8 and 10 no phone was tried, no emulator suite run locally
(CI runs it), Windows and macOS were checked locally by `go vet` alone,
and no real reverse proxy, certificate authority or integration was tried.

**Block 1** (D26-A, D27-A, D31-A, D32-A).

- Still open, narrowed by Block 8 for a server with a CA alone: a WebView
  restored after a process kill reloads a plain page an earlier tap opened, with
  the sealed session available to it (Block 8 drops such a page for the list
  where the server has a CA and the run has not proven the address), and an open
  plain page's own requests keep carrying the token after a network change.
  For a server without a CA both stay as they were.
- Still open: a clock over 30 seconds off is not corrected at a plain address
  where nothing was learnt at `https://`.
  What was learnt is in memory alone, and only `ServerApi`'s answers teach it,
  not the probe's `GET /healthz`, so after a start of the app a home `http://`
  `lan` address is read by the phone's own clock.
  `docs/app.md`, "The server's clock", says what the user sees.

**Block 2.**

- The key file: a fresh store writes `opaque.key` beside `identity.key`, with
  the same bytes, so that the build before finds its own file;
  the retry label of the CA is `massimo identity ca v1 <n>`, `<n>` from 1.
- A backup: the key file travels with the users scope only, not the identity
  scope (`node.id` and `tenant.id`); the manifest has a field `files.layout`;
  a backup's former keys are merged only where its manifest is signed by the
  signing key that the key file it carries derives, at most 50 a restore,
  never changing an entry the box has; a backup's `node.key` joins no record,
  so a box that restores another box's backup made before the upgrade does not
  call that box's older backups "this box";
  a restore of rows that hold sealed values is refused where no key file is
  known for them.
- Still open: a restore of the history scope replaces the log's lines and can
  drop the alert line of an open warning about the key file; the new key file
  takes the owner of `opaque.key` and no test covers that; the warning's
  occasion `new_key` has no producer until Block 12;
  a backup made before Block 2 still holds the key's bytes
  (the warning and the documents say so; D28-C is the owner's consideration).

**Block 3.** Done; its table is in "The CA and its name limit".

**Block 4** (D33-A, D34-C).

- The CA certificate holds more than the plan's limit: extended key usage
  server authentication, and the one domain `invalid` for e-mail addresses and
  URIs, so that its key signs nothing but server certificates.
  It lasts ten years and is made again once fewer than 825 days are left.
- A public suffix as short name or added name is permitted exactly (`box`,
  `com`, `co.uk`, `ck`), the names below it excluded, a wildcard of one is
  refused; where an added name lies below such a suffix, the suffix is left out
  of the limit and of the certificate, and logged.
  `localhost` is permitted, and the permitted ranges include loopback and
  link-local beside the private ones.
- A name or address outside the limit is left out of the server certificate
  and named in the log; nothing adds itself to the limit.
  That takes a public address, a global IPv6 address of an interface, a shared
  address of an overlay network (`100.64/10`) and a host name in a router's
  own domain.
- The CA certificate keeps the short name it was first made with; a box
  renamed adds the new name to its settings (D35-E).
  `massimo tls ca -renew` keeps it too.
- Every server backup holds `handover.json` (payload role `handover`), and a
  restore puts it on a box of the same node that has none.
  A restore keeps no `box.key.before-restore`: the server certificate's key is
  none of the box's key files.
- `serve -addr` without a store takes the CA's key from the key file and signs
  no statement; without a key file it serves a self-signed pair, in memory
  unless `self-signed` writes it.
  The start fails where the statement cannot be stored, and the key stays;
  a `handover.json` that does not parse is moved aside and the start goes on.
- Still open: the CA covers every private network's ranges, not only the
  home's (D17-A as decided), so its key signs for a router of any network a
  device with the CA joins; backups made before Block 4 hold `self-signed.key`,
  and whoever opens one can sign a statement that leads an app which has not
  moved yet to a CA of their own (the docs say to delete or re-encrypt them,
  and the box signs for a new pair, since a rollback needs it); directory names
  and other kinds of names are not constrained, Go writing no such constraint
  without encoding it by hand (the extended key usage still limits what such a
  certificate is good for); a permitted name permits every name below it, and
  what a public suffix is the list of the build's `golang.org/x/net`;
  a limit made narrower takes nothing back from a
  browser that installed the wider certificate; a build before Block 4 cannot
  decrypt a backup that holds `handover.json`.

**Block 5** (D35-E).

- Served over plain HTTP as before, since they ask from the box itself: the
  update helper's check, the packaging checks, the commands that talk to the
  running server, the UI suite's servers, a reverse proxy on the box.
  Not served without a change: a proxy on another host or in a container
  network that `MASSIMO_TRUSTED_PROXIES` does not name (refused), an
  integration, script or monitoring check on another host (a `GET` redirected,
  a write refused), a client of a container whose port is mapped (the bridge's
  address), a browser on the LAN at `http://<box>:8099` (redirected to
  `https://`), and an `http://` address saved in the app (its probe followed no
  redirect until Block 7).
  Not touched: the listener of `MASSIMO_TLS_HTTP`, the Cubes' connections and
  the Cube proxy.
- The switch is `MASSIMO_PLAIN_HTTP`, `serve -plain-http` and
  `massimo install -plain-http` (`off` takes the line out), in the settings
  file, never in the store, applied at the next start.
  "The machine itself" is a loopback peer, or a peer at the address the
  connection reached.
  A refused or redirected request is logged once a minute for one address.
- A request through a proxy that is not trusted is refused whatever its method
  (`403 plain_http_refused`, naming `MASSIMO_TRUSTED_PROXIES`), where the plan
  redirects a `GET`: the proxy's `Host` is its own name, so the redirect would
  point at the proxy's host.
  A forwarding header (`X-Forwarded-For`, `X-Real-IP`, `Forwarded`,
  `X-Forwarded-Proto`, `X-Forwarded-Host`) tells it.
  Another caller is redirected with `302`, `no-store`, to the same port.
- The health checks, the units and `serve.api` are unchanged: they ask from the
  box and their scheme still goes by `MASSIMO_TLS`, so an update and a rollback
  to an earlier release work as before.
  Only the macOS job's check changed: the box's certificate sends no HSTS.
- `GET /api/v1/system` reports the connection's certificate too.
  A name is the public certificate's when that covers it (files: its names;
  ACME: the names asked for), an address never.
  A resumed TLS session keeps the record of its certificate and is not resumed
  under a name that gets the other one.
  A connection has one minute for its handshake and a request one minute for
  its header; neither bounds a body or an answer, so event streams stay open.
- Every server with a store announces `tls=1` and an `https://` address, and
  `fp` is that of the box's certificate; the box's certificate holds the
  announced name `massimo-<id>.local`.
  An IPv4 range in IPv6 form is read as the IPv4 range in `MASSIMO_PLAIN_HTTP`
  and `MASSIMO_TRUSTED_PROXIES`.
  With `-key-in-backups` the box's pair is in the backup with `off` and
  `self-signed`, with `files` and `acme` it is not.
- D35-E as built: the box's certificate is issued from the names of now alone,
  never those of the certificate before (which also ends Block 4's reading that
  the names of a restored certificate carry into its next issue);
  three records in `tls/` hold what the
  certificate cannot (`box.withheld`, the names left to the supplied
  certificate, `box.byhand`, the names of `-names`, and `box.settings`, the
  listed names that came from the settings); the box's own host name is left to
  the supplied certificate too where that covers it, and a covered name stays
  one of the server's names for the host check of an open server, which
  compares names literally (Block 13's requests meet it); `off` in
  `MASSIMO_LOCAL_NAMES` names nobody; the once-per-name warning is not raised
  for a router's domain or a name of the supplied certificate; a start no longer
  narrows the CA
  certificate, the one remake that permits less being a public suffix
  permitted exactly (`box`) that leaves the limit when a name below it is
  added; `massimo tls self-signed -names` replaces the names given before;
  `massimo install` keeps `MASSIMO_TLS_NAMES` with `off` and `self-signed`
  also after `acme`, with a warning, and a switch to `files` or `acme` moves
  the names the new line does not hold into `MASSIMO_LOCAL_NAMES`.
  "Loaded" is, for the files, the pair that loads, expired or not; for Let's
  Encrypt an ECDSA certificate of the name, cached or got since, not past its
  end; its order runs beside the handshakes, one at a time per name.
  The TLS-ALPN-01 challenge reaches the ACME source for its own names alone.
  DNS-01 orders when its certificate lacks one of the names.
  A start logs, at Info, what the CA may sign that no setting of the box's
  names.
- Still open: no integration was tried (whether Loxone's Miniserver can speak
  TLS to the box's certificate, and what the Home Assistant integration does
  with a box that announced plain HTTP before); a public certificate is no
  longer presented at an address, also where it names the address, so an app
  that pinned it there asks about the box's certificate; a refused caller has
  sent its password or key in plain text already; a proxy that adds no
  forwarding header is taken for any other caller; a server without a store and
  without a key file presents a new certificate at every start, announcing
  nothing; the names of the box's certificate are fixed when it is issued, a
  new address or host name coming in at its renewal or with
  `massimo tls self-signed`; a key's `allowed_from` takes an IPv4 range in IPv6
  form as written, and it matches nobody; a wildcard among the local names
  stays in the box's certificate where the supplied one is for a name under it,
  and whether to leave it out or refuse it is the owner's; `serve -addr`
  without a key file does not follow a changed public certificate; after
  `-tls acme`, `install -tls off` makes the public names the box's, and
  whether such a switch should drop them is the owner's; the commands read the
  settings, not a running server's flags, and a running server issues from the
  settings of its start; the three records are in no backup; where the box's
  certificate takes over an expired name, `/healthz` and the page's header show
  the box's state on that connection; two new fingerprints come where the
  supplied certificate is away for a while; HTTP-01 (`-tls-http`) has no test
  of the handover.

**Block 6** (D36-B).

- The certificate before a change is kept for seven days only, counted from
  when the change is read (at each request, at the check of the proxy and once
  an hour), in memory, lost at a restart.
  A file is read again only when its size or time changed; one that is gone or
  gives no certificate is a change; its first certificate counts; one that is a
  certificate authority's and not self-signed is refused, so that a
  `chain.pem` names no issuer; a proxy's self-signed one is taken.
- Several certificates are one value joined by commas, each as
  `SHA256:AB:CD:…`; the app looks for its own among them.
  An origin is matched exactly, as a browser writes it, `https://` alone and a
  host name alone: an address by number is never signed, neither from
  `MASSIMO_PUBLIC_URL` nor from the public certificate; a name of the public
  certificate counts on port 443 alone and a wildcard names none, since any
  name under it would let another holder of such a name relay.
  The address a proxy was last seen at is not among the origins.
- What is a proxy's is a request from a trusted proxy with any header the
  server takes as a proxy's; from such an address over TLS without one it is
  answered as own TLS, and in plain HTTP without one it is refused.
- The proxy's certificate files are `MASSIMO_PROXY_CERTS`
  (`serve -proxy-certs`, paths separated by commas, `off` for none);
  `massimo install` keeps the file's line.
  Files that are given and do not read refuse (`503`), with no falling back to
  the origin, which would bind less than the admin asked for; a start does not
  check them.
  The mismatch with what the system information reads is logged at most daily
  for one proxy and host; the request for a signed answer starts no such read.
- The bound is 30 requests within a minute of one IPv4 address or one IPv6
  `/64`, the client's where a trusted proxy names it; the limiter is that of
  the registration requests, which now keeps at most 4096 addresses.
- A resumed TLS session is taken only while the certificate its ticket recorded
  is the one a full handshake would show for that hello.
  No name in `/healthz` says that the server signs: an older one answers with a
  refusal.
- What the app does, which the server cannot: it checks the answer itself, that
  is the signing certificate under the pinned CA key and within its dates, the
  signature, the label, the purpose, its own number and the node id (Block 7).
- The vectors are `internal/server/testdata/server_proof_vector.json`, with its
  fake CA key and no private key: answers to take and to refuse, each naming
  the rule it fails (`MASSIMO_WRITE_PROOF_VECTOR=1` writes them).
  `tools/identifiers` passes over `SHA256:` with all its 32 pairs, and nothing
  shorter.
- Still open: a certificate shared with other hosts, a wildcard or a shared
  proxy's, lets a neighbour that holds it relay the answer; with
  `MASSIMO_PROXY_CERTS` set every trusted proxy's certificate belongs in the
  list, one list serving them all; a restart between a renewal of the files and
  the proxy's reload refuses the app until the proxy shows the new certificate,
  as does a proxy that takes the new one up more than seven days late; a proxy
  that sends no `X-Forwarded-For` or `X-Real-IP` has all its clients share one
  bound; a box whose first CA certificate was made while its clock was far
  behind signs nothing an app takes until the watcher has made the CA
  certificate again, up to an hour after the time is right.

**Block 7** (D37-A, D38-B).

- The WebView loads a page the phone's authorities trust by itself, and asks the
  app only about a certificate they do not trust, so there the trust check is
  not the WebView's: the app withholds the token and the key proof until the
  address has proved itself, and what a user types into the page goes where it
  was loaded from.
  A token is handed to a page only after the address is asked again; a key proof,
  which a page asks with its requests, takes the run's proof.
- Learning the key (D37-A): the addresses saved as the server's are its LAN and
  remote address; a certificate trusted for a redirect (`followed`) is a pin, so
  such a server is not asked; an address written as a number is not asked; an
  address is asked once per server and node while the app runs, a network
  failure, a `429` and a `5xx` counting for no asking; the key is kept only where
  the record still has the node and the address the asking started from and
  nothing pinned (compare and set); only the app's own requests ask, before they
  send, never a probe; a removed server, of which only revoke codes are left,
  learns nothing and keeps the key it had.
- A learned key is stored apart (`learned_ca`, `Pin.learned`), so the
  hand-over, a new key's statements, the WebView's question, a permanent
  redirect and Server info behave for it as before D37-A.
  Server info names no fingerprint of a learned key.
  A learned key adds two things beside that: no plain `http://` for what is held,
  and, at an `https://` address, the signed answer beside the system's
  authorities, with the certificate's name.
  The failure's words ("remove it here and add it again") are for the answer
  failing under the key alone, not for a certificate the system does not vouch
  for.
- The box's CA is the certificate of the chain whose common name starts with
  `Massimo box CA `, that is a CA and signed the leaf; no other authority is
  ever pinned.
  The app keeps the key as SubjectPublicKeyInfo in base64; the page is told its
  fingerprint alone, `ca_fingerprint`, in the form of the "box CA key" line of
  `massimo tls show`.
- The signed answer and the statements are asked over connections of their own,
  which take any certificate, send nothing the app holds, and check what comes
  back against the certificate seen.
  A request with something held trusts no system authority for a server with a
  CA: the handshake refuses, the answer is asked, and the request is made once
  more for the certificate the answer proved.
  What was proved is kept while the app runs, per CA, node and origin, with the
  certificate; the kind of an answer is kept with the server across starts
  (`cert_at`).
- A server with a CA gets no request over plain HTTP from the app's own
  requests, revoke codes included, which wait for another address.
- A new key forgets the session held, keeps the kept login, moves the codes of a
  removed server to the new CA, and is told once, at the latest at the next
  start; bounds: eight new keys in a row, 64 statements read, a probe three
  times its four seconds.
- A redirect of a server without a CA asks once per origin, naming both
  addresses, on the same host too; what the user trusts there is kept for that
  origin beside the pinned certificate (`followed`), and no CA is pinned from a
  redirect's target.
  At a first contact the target's address is saved only where it moved for good
  (`301` over HTTPS from an address that passed) on the same host; else the
  address typed is saved and the page asks, naming both addresses.
  A redirect that is not saved is remembered while the app runs.
  A redirect of a server with a CA to a target that fails the check is an
  error on the row, not a question.
- A CA-signed certificate outside its dates is an error on the row and in the
  WebView, naming its dates and the phone's clock, with no question.
  The hand-over asks a self-signed pinned certificate, and a CA with the public
  key of the certificate it signed is pinned never.
- The bridge is version 11: `probe(urls, fp, id)`, and a result carries
  `moved_to`, `ca`, `ca_names`, `ca_excluded` and `ca_addresses`.
- For Block 12: the statement of the kind `ca` is in `docs/api-v1.md`, "Key
  statements": its fourth line is the CA key before, as `massimo tls show`
  prints its "box CA key"; it is served with the older ones over a connection
  with the server's certificate under the new CA, and a vector of the server's
  for it replaces the one the app's tests make themselves.
- What stops working once a server's CA key is learned (read from the code,
  tried on no phone): at an `http://` address beside the public one the page is
  handed no session and no key proof, and no password proof is relayed; a
  redirect's target and a second public address must be proven by the signed
  answer, and a public address the server cannot vouch for is refused; a server
  rolled back to a version without the signed answer is refused.
- Not run: the renewal of the emulator case (`ServerCaTest`) is a stand-in, it
  changes the certificate the app keeps and does not renew the server's;
  the bridge has no JVM test, what its `trust` forgets being tested as
  `Server.otherKey`; no test drives the WebView's message for a certificate
  outside its dates; no phone, so Android's TLS stack and hostname verifier are
  not tried; no reverse proxy, so that the server's cross-origin protection lets
  the signed answer's request pass is taken from the request carrying no `Origin`
  and no `Sec-Fetch-Site` header (Block 13 depends on it); the app's own requests
  on Android 8 and 9 may not speak TLS 1.3 (not checked; the box's certificate is
  not held to it).
- Still open: a stolen old self-signed key still hands a phone over once, where
  that phone has pinned the certificate and not yet been handed over, to the
  attacker's CA, which then stays (an expired certificate does it too); the
  first proof is trust on first use, so a wrong key learned then makes the real
  server's public address fail until the server is added again, its giver
  gaining no address by it, each still needing a certificate the system trusts;
  a stolen server or signing key proves an address until its end, which is
  Block 12's subject.

**Block 8** (D39-D, D40-A).

- The step from `https://` down to `http://` is refused in `addServer`'s choice
  of the answer, where the node is known; `addressURLs` is unchanged, and the
  plain addresses of what was typed are still asked there, the probe of Add
  naming no server and carrying nothing held.
  Add passes over a plain answer of a node known with a CA and takes an
  `https://` answer of it where the typed address has one.
- A plain address of a server with a CA is asked for a redirect alone, carrying
  nothing held and taking nothing but the pointer; only an `https://` target
  that passes the check counts, and a redirect over plain HTTP never becomes the
  saved address.
- `open` has the address prove itself anew for a server with a CA, before any
  prompt: a `GET /healthz` that carries nothing, and the signed answer where
  the certificate is not the CA's; a plain address is asked for its redirect
  first, and the target is loaded; the WebView asks the app nothing about a
  certificate the phone trusts, so the check stands before the load.
  Why nothing opens is said as it is: the probe's own error, an address not
  reached as that, and a proof that failed with what helps (to remove the server
  and add it again, for a confirmed CA key as for a learned one), but not where
  the address asked to be asked later or the phone's authorities do not vouch
  for an `origin` answer.
  An address the check does not reach is as a page that failed to load: `open`
  rejects with the code `unreached`, and the connect page probes the server
  again and says that it does not answer; where it answers again at once,
  nothing is said.
  A page the WebView would restore is dropped, for the list, where the server
  has a CA and the run has not proven the address after the system ended the
  app, and where the server was removed meanwhile.
- "Marked not private" is a server without a CA whose address found is plain
  HTTP, in the home network too; a server without a CA over `https://` is not
  marked.
- The take-on drops the CA with the node, but `ServerStore.save` is what drops
  it, for every change of a known node with the redirect targets trusted, and
  only `takeNode` may make one for a server with a CA (D39-D); the pinned
  certificate stays as before, so that where the new node shows that very
  certificate under a box CA the next probe pins that CA.
- D39-D as built: where a server's address shows another CA, or a certificate
  that does not fit its CA, at an address of its own or at a redirect's target,
  the page says one error and nothing else; no certificate is kept beside a
  learned key at a redirect's target; the row still says the certificate
  changed, and Server info shows the old and the new fingerprint as information.
  `ServerStore.trust` refuses for a server with a CA, pinned or
  learned, with the code `ca_kept`, whatever its arguments, `added` and a
  redirect's target included (a certificate its
  own pinned CA signed changes nothing; the first-time flow of Add is not
  touched: it trusts a server saved a moment before, which has no CA yet, and the
  redirect target's own trust is asked only for a server whose first certificate
  had none); `ServerStore.save` refuses a changed
  `node` of such a server with the same code, `TakeOn.take` being the one caller
  that passes `takingOn`, and refuses a second record, new or by a node change,
  with the node of a server that has a CA (Remove and a new Add are not touched,
  the removed record being gone: that is the documented way on);
  the page says `connect.caOther` for a
  CA the user confirmed and `connect.caLearned` for a learned one (D40-A),
  chosen by `ca_fingerprint` (the app's `err_ca_kept` says that the app holds
  the key of a CA, true of both, so D40-A changed words and not code);
  no sheet, no **Trust**, no replacing or dropping
  of the CA, no confirming of a learned key.
  What sets a CA by itself is left: the hand-over and a certificate its own CA
  signed (`pinned`), the new key the old one vouched for (`newKey`) and a
  learned key where nothing is pinned (`learned`); they are proofs, not a
  user's yes.
  What the user trusted by hand of such a server before stays as it is.
  An address typed in Add that shows a certificate nobody vouches for still gets
  the first-time sheet, whatever server the node says it is; **Trust** there
  pins nothing for a saved server.
- A removed server's revoke codes go back only under its CA: `Codes.adopt` and
  `Codes.postGone` take and post them only at a server that holds the same CA,
  `Bridge.trust` taking them back once it has pinned it, since a server is saved
  before its certificate is trusted; where it does not, they stay in Gone until
  their time.
  A removed server that held no CA is as before.
  A server re-added at an address the phone trusts, with no `trust` call, gets
  its codes posted by `postGone` once the key is learned, but not taken into
  its entry.
- The take-on's warning ends with the owner's hint: if the administrator has not
  said the server was reinstalled or replaced, do not take it on, cancel and
  get in touch.
- D40-A as built: a server that holds only a learned key is not opened at its
  LAN address where the box's own certificate there is not vouched for by the
  phone's authorities; the error is `connect.caLearned`, in the six languages,
  saying that the certificate shown is not proven to be the server's, so the app
  does not go on there, and that the public address is the way in, or Remove and
  a new Add at this address.
  Remove forgets the record whole; Add at the LAN address shows the first-time
  sheet of the box CA key and pins it; the public address is then added under
  Connection in the server's settings, which saves without a question, or by
  Add, which fills the empty address of a server with a pinned fingerprint where
  the address answers with its node and passes the check of its pinned CA.
  `docs/app.md`, the manual and the API document say so; Block 13's documents
  replace that text.
- What stops working: a server with a CA is not reachable at an `http://`
  address that answers for itself in place of redirecting (one the box allows
  plain HTTP to, or a proxy in front that serves plain HTTP), and the address
  has to be changed to `https://` in the server's settings; a box of this
  release redirects everyone else, and such an address goes on working; the
  owner's choice of 2026-12-11 for moving to a plain address now holds for a
  server without a CA alone: a plain LAN address beside a TLS proxy outside,
  where the box serves plain HTTP at the LAN address, is no longer opened once
  the CA is learned at the public address;
  a server saved with plain addresses alone is not
  opened at the start; a wrong key learned at the first proof, or a box set up
  anew under another CA, is put right by Remove and a new Add alone, and
  a learned key cannot be confirmed by trusting the LAN certificate any more.
- Still open: an `https://` announcement still moves the LAN address of a server
  with a CA without a question, where the address answers with the server's
  node and passes its check (`moveableLan`, `maybeMoveLan`), a server with
  neither a confirmed key nor a pinned fingerprint being asked; the check before
  a page loads and the load are two connections, so whoever holds a certificate
  the phone trusts for the name, and is on the way, can pass the first and
  answer the second, and what the page fetches later, and a certificate or a
  network that changes while it is open, the app does not see; a CA learned
  while a plain page of the server is open leaves the page open, its own
  requests carrying its token; the page's list may be a probe behind where the
  CA was learned since, a tap at a plain address that answers for itself being
  refused with a message until the next probe.
- Run by CI alone, in #764's emulator job, which passed: the new cases of
  `ServerCaTest`, the two emulator cases changed for D39-D and
  `CodesTest.aServerAddedAgainWithItsNodeTakesItsCodesBack`.
  Still without a test: that `Bridge.open` calls `Addresses.opened`, that
  `MainActivity` calls `Addresses.restores`, Remove's forgetting of the opening
  and the words of a page's proof that was not reached; no case is left for a
  load the WebView itself fails, every server of the rig having a CA.

**Block 10** (D19-A, D22-B, D25-C; merged, #768).

- Choices the plan had not settled: the route `GET /api/v1/app-link` and
  `massimo link [-no-qr]`, which reads the store and the settings beside a
  running server, `serve.api` now holding `listen`; six addresses at most,
  IPv6 only where there is no IPv4, without loopback, link-local and container
  or virtual machine bridges, and `MASSIMO_PUBLIC_URL` alone where the server
  listens on loopback; a link that starts the app shows the list in place of
  the server opened at start; from a server's page a link of the app's host
  goes to Android by a tap alone, never by the page's script or a redirect,
  and a `massimo:` address never goes on.
- The bridge is version 12: `readLink`, `followLink`, `takeLink`, `appLink` and
  the event `link`.
- The roadmap has the one-time sign-in as item 23.
- Found by the code review, the attacker review and CI, and fixed: Server info
  never showed the link, the bridge's script not defining `appLink`; the link
  could carry an address that a proxied request named, which any signed-in user
  can set, so it takes `MASSIMO_PUBLIC_URL` only; following a link had no bound
  on the whole (now 15 seconds); an address of a link could be the phone's own,
  or hold other than printable ASCII; a name could pile up combining marks; a
  link that arrived while the list was read did not wait for it.
- Still open: no real phone and no camera's scan was tried; a link that arrives
  while a covered server page is shown may let the fingerprint prompt appear
  first; a link's host can, by a redirect, make the app send a blind `GET` to a
  private address whose certificate the phone trusts (left); at an address whose
  certificate the phone trusts, the link's node id is enough and its `ca` is not
  checked (left).

**Block 12** (D21-D, D23-A; on its branch, no pull request yet).

- The command is `massimo store new-key [-yes]`, with the server stopped:
  the new key beside the old one, one transaction of the store that names it,
  the files last, `identity.key` the very last.
  A writable open finishes or drops a command that stopped.
- Made anew: the OPAQUE keys (the password records removed, those of version 1
  too), the sealing key, the CA key with the CA and server certificates and the
  signed answer's, and the signing key, the old one recorded as replaced.
  Sessions and outstanding one-time codes are ended; API keys and phones' key
  proofs stay, and the recovery codes under the new sealing key.
- Found by the code review and the attacker review, and fixed:
  the command run as root followed links that the service user can put into the
  data directory (as root, no new key on a store another user owns);
  a backup signed with a replaced signing key, the earlier `node.key` among
  them, could still give a user back;
  a restore cleared the note that the server had a way in;
  the command now names the file that keeps the old key, and what else to
  reissue.
- CI is green on the branch as first built.
  D47-B to D50-A, which replace the refusal of users and sign-in that it built,
  are being built into it, as is the new push key.

## Implementation Plan

From this revision on a session of its own runs the blocks,
by the owner's `EXEC` of 2026-12-13.
It coordinates and verifies, and the plan is its from there:
its NOTEs, its revisions and its retirement.

### Where the blocks stand

- Blocks 1 to 8 are merged: Block 1 on `maint/0.18` and, by the upward merge,
  on `main`; Block 3 is done (its table is in "The CA and its name limit");
  Block 8 by #764, on 2026-12-16.
- Block 10's app side is merged (#768), on 2026-12-16.
  Its rest, the app host's pages and repository, is offered as a session of its
  own, and waits for the owner's steps.
- Block 12 is built on its branch, reviewed, its findings fixed;
  D47-B to D50-A are being built into it; no pull request yet.
- Blocks 9 and 11 are not started, as their sections have them.
  Block 11 still waits for the roadmap's item 22.
- Block 13: two trials are done (the route, D42-A; one page over two routes,
  D51-A); nothing is built.
- Block 14 is not started; whether it ships with the release is D52.
- Open for the owner: D52.
  The findings still open are in "As built: Blocks 1 to 8, 10 and 12";
  those marked the owner's wait for his word, none gates a block.

Each block: a Sonnet sub-agent builds it on a branch of its own,
an Opus sub-agent reviews it from the code alone, then the commit,
the checks (`commit-msg.sh`, `changelog.sh check --staged`, `reflow.sh --check`,
`GUIDELINES/shared/tools/check`, each by its exit code),
the push and the pull request, opened ready.
The owner merges; CI is watched with `gh run watch`.

The review process (D16-A):

- Each revision of this plan was reviewed by an Opus sub-agent before its gate.
- Blocks 2, 4, 6, 7, 8, 10, 12, 13 and 14 get a second Opus review that plays
  the attacker, against the three attackers of the analysis' section 1, and,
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
- After Blocks 10, 12 and 13, one Opus review of the whole design as built
  ("The review of the whole").
- These are reviews by a model, not an audit by a cryptographer.

Local tests are focused, at `nice -n 10`, with `MASSIMO_ENV_FILE=/dev/null`;
UI tests only of the files a block touches;
the whole suite and the emulator are CI's.
Every new text has its key in all six `internal/server/ui/i18n/<lang>.json`.
Every block carries its `CHANGELOG.d` fragment and the documents it changes.
No build runs `./gradlew --stop`.
No secret, real serial, device name or real address goes into code,
a test or a document: `KEQ0000000`, `example.invalid`.

Order, the owner's:
Block 10's app side and Block 13's first step first, both done;
then Block 12, then the rest of Block 13, then Block 9.
Block 10's host in a session of its own (D43-C).
Block 11 comes when item 22 allows.
Block 9 follows Block 4; Block 12 follows Blocks 4 and 7;
Block 13 follows Blocks 5, 7, 8 and 10; Block 14 follows Block 13.
Every block starts from `origin/main`;
Block 10 started from Block 8's branch, merged since.

Block 2 may land alone.
Blocks 4 to 10, Blocks 12 and 13 and the review of the whole land in one release
(D41-A):
in 0.19 if they are done before it is cut, else all in the next.
Block 14's release is D52.
A release with plain HTTP off and without the app's pin on the CA would
leave every app asking at each renewal, with no way back to plain.

### Block 1: The app sends nothing by itself over plain HTTP (`maint/0.18`)

The findings H6 and H10 of the whole-code review of 2026-12-11, narrowed
until Block 8 (D6-B).
Merged; D26-A, D27-A, D31-A and D32-A decided how its key and clock bullets
went, and the bullets below are the plan's first wording.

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
Done on 2026-12-14, after Block 4 was built (D33-A); the table is in the
Analysis, "The CA and its name limit".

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
  (TLS, the upgrade), `packaging/README.md`; `docs/server.md` stayed unchanged,
  being the design of the server mode, which says nothing of the port.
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

D3-A, D37-A, D38-B, D39-D, D40-A.
Merged (#764).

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
- A server with a CA, confirmed or learned, gets no certificate question
  (D39-D): the app and the page refuse what would replace, drop or confirm its
  CA, as "As built" says, and a removed server's revoke codes go back only
  under the same CA.
- A server that holds only a learned key is not opened at its LAN address by
  that key alone (D40-A): the page says so truly, `connect.caLearned`, and the
  ways on are the public address, or Remove and Add at the LAN address.
  This is the limit of this block; Block 13 lifts it, and its documents replace
  the limit's text.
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
- D34-C: the installation is offered and documented only where the limit was
  seen applied: Windows, macOS, desktop Linux and current iOS.
  For Android the document says: the app, and no installation of the CA,
  Firefox on Android included.
  It names the CA's fingerprint as the check at the installation, and what
  Block 3's tries found (the iOS switch under Certificate Trust Settings, the
  download without `Content-Disposition: attachment`, Firefox's own import on
  Windows, and that whoever stands on the way while the CA is downloaded can
  hand it another one).
- `docs/ui.md`, `README.md`.

**Verification:**
UI tests of the system information, in their four cases;
the download's bytes are the CA certificate.

### Block 10: A link, and its code, that adds a server

D5-B, D19-A, D22-B, D24-A, D25-C.
The server's link, the app's side and their documents are merged (#768)
(the form and the rules in the Analysis, the choices in "As built").
What is left is the app's host.
Read first: `packaging/site/` and its `privacy.html`;
`.github/workflows/site.yml`; `app/android/signing/README.md`.

- In `packaging/app-host/` with their tests: the page `/add`,
  `assetlinks.json`, the privacy note, `.nojekyll` and the `CNAME` file
  (Analysis, "The app's host").
- In the repository `metaworx/massimo-app-host`, the workflow that publishes
  them from this repository's `main`, run by the owner (D43-C).
  Its file needs a push with the `workflow` scope, or over SSH.
- The owner's steps: that repository;
  the DNS record `app.massimo`, a CNAME to `metaworx.github.io`,
  with HTTPS enforced;
  the SHA-256 fingerprint of Play's app signing key;
  and from the "Android app" session, whether F-Droid signs with a key of
  its own.
- `packaging/README.md`, "The app's host", and `docs/app.md` say what is
  published then.

**Verification:**
the page's tests: the fragment shown as text, markup in a name not run,
no request made;
`assetlinks.json` parses and names the certificates this repository holds;
the page's button opens the app on the emulator, and `/add` answers 200;
the owner's check: Google's statement list tester, `pm get-app-links` on a
phone, and the code scanned with its camera.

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
Built on its branch ("As built");
D47-B to D50-A are being built into it, and the pull request comes after.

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
- What a restore takes from a backup made before the new key,
  or from one that names this box and is not signed with its current key:
  D47-B, D49-A and D50-A (Analysis, "A stolen key", which says which backups),
  with an owner's confirmation in the web page,
  and on the command line `--force` and an interactive confirmation that lists
  the accounts and providers, both required.
  The check holds for every scope on its own
  (as built, the check of a replaced signer runs only where users and sign-in
  are restored).
  What lets someone in, and does not come back without what D49-A allows:
  - users and sign-in: password records, second factors, recovery codes,
    setup codes, users' API keys, identity links and pre-links, sessions and
    kept logins; the missing accounts, roles and disabled providers come back;
  - integrations: no integration's API key, identity or link;
  - the env file: not `MASSIMO_API_TOKEN`;
  - the settings scope, `-tls` and `-identity`: the builder checks each and
    reports where it grants access.
- A new push key (D48-A): the old pair stays sealed under the new key, the
  server sends one last notification with it at its first start after the
  command, then drops it and the old subscriptions; a failed send neither
  loops nor keeps it, and a restore never brings it back.
  A command that fails sends nothing.
  Browsers register again silently when next opened;
  subscriptions made with API keys are removed too and do not register again by
  themselves.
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
a backup signed before is "this box", and gives what lets someone in only as
D50-A has it;
a stop at each step leaves a box that starts with the old key,
or whose next start finishes the command;
the code as it was before Block 2 starts on the new key;
a restore refuses the replaced key, from a backup and from a file;
users and sign-in from a backup made before the new key, and from one that
names this box and is not signed with its current key:
refused in the web page without an owner's confirmation, and on the command line
where `--force` or the interactive confirmation is missing;
with them only the missing accounts, roles and providers as D49-A has them,
listed in the confirmation, nothing else that lets someone in;
the same for a restore of the integrations alone, which gives no API key,
identity or link; the env file gives no `MASSIMO_API_TOKEN`;
on a box that never ran `new-key`, a backup signed by its former `node.key`
restores as before;
the push key is new, one last notification goes with the old one at the first
start and no second at the next, a failed send and a failed command leave
nothing to send, a restore brings the old pair not back, and a browser
registers again while an API key's subscription stays removed;
the emulator on CI: an app that pinned the old CA follows to the new one
with the notice and without a question,
and an app that meets another CA without a statement asks.

### Block 13: LAN through the proxy

D40-J, D37-A, D41-A, D42-A, D44-A, D45-A, D51-A.
Read first: `internal/serve/serve.go` and `tls.go` (Block 5's listener, which
tells TLS from plain HTTP by the first byte on one port, and the certificate
chosen by name); `internal/server/auth.go` (trusted proxies, allowed hosts)
and `internal/server/server.go` (the cross-origin protection);
the Block 6 code that reads the proxy's certificate; the
app's `Prober.kt`, `PinningTrustManager` (`judge`, `verifyHost`), `CaTrust.kt`,
`ServerApi.kt`, `Proven.kt` (`Asker`), `MainActivity.kt` (the WebView, the
network callback) and the code that opens an address (`Addresses.kt`,
`Bridge.kt`);
`connect.js` (`moveableLan`, `maybeMoveLan`) and `app.js` (the requests);
`internal/server/app_link_api.go` and `internal/applink`;
`docs/app.md`, "A learned key only narrows".

The goals:

- A server with a public address keeps one page, the public URL,
  at home and away: one origin and one sign-in,
  and a change of network keeps the page (D51-A, D44-A).
- A server that holds only a learned key (D37-A) opens at its LAN address under
  the system's normal check, with no question and no loosened rule (D40-J).
  A learned key adds no acceptance of its own and stays so
  (D40-A; D40-C, D40-I and D40-B are the reasons why).
  The way is to make the public certificate the one the app sees at the LAN
  address, for the public name.
  The LAN address then has exactly the public address's strength, including the
  planted-key attacker, who still holds a valid certificate for the public name.

Both first trials are done (Analysis, "The WebView's route to a LAN address"
and "One page over two routes"): route 2b, with route 3 as a documented option
(D42-A).

**What holds for which server.**
The public address is the saved remote one, over `https://`.

- **With a box CA the app has pinned:** no relay.
  At the LAN address the WebView meets the public certificate, where the box
  holds it for that name, or else the box's own, at the public origin,
  and `onReceivedSslError` proceeds by the CA alone.
  The app's own requests dial the LAN address as today, without the proxy,
  where `verifyHost` compares no name for a certificate under the pinned CA.
- **With a learned key alone:** the LAN address needs the public certificate for
  the public name, by the relay, or by the box where it holds that certificate
  itself (D40-E).
  The app's own requests go to the public URL through the proxy
  (`openConnection(Proxy)`), so that every origin they name stays the public
  one: the signed answer vouches only for the server's named origins.
  They check the public name by the system's check and the signed answer,
  nothing held sent before.
  To try in the build: whether `HttpsURLConnection` sends the proxy's password
  on `CONNECT`, likely only through an `Authenticator`,
  which is the process's own and then answers the app's loopback proxy alone.
- A server with no public address, or a WebView without `PROXY_OVERRIDE`:
  no route, and as today; a learned-key server's LAN address gets D40-A's error.
  A server without a box CA was not tried; the block settles it.

**The app side**, on a WebView with `PROXY_OVERRIDE`:

- **The routes** of one public URL: the public address, and the LAN one,
  the saved `lan` address or one learned (D45-A).
  The order, this revision's reading and not a decision:
  the saved LAN address where it passes its checks, else the public address,
  else a learned one (D45-A).
  `open`, `Addresses.pick` and the server opened at start, given a LAN address,
  load the public URL with the LAN route on.
  An app signed in at the LAN origin likely asks for one new sign-in at its
  first switch to the public one (not tried).
  `Opened` holds the public URL and origin, the dial target beside them:
  `Origins.caller`, `onReceivedSslError`, `serverScriptFor` and `proven.pass`
  go by that origin.
  The connect page shows the addresses as today.
- **The check before the route.**
  The app probes the LAN address by the address itself and checks the CA,
  so that a hostile host there is never sent the public name;
  for a learned-key server against the learned key, which only narrows,
  and then over the route, whose result stands for the LAN address.
- **The proxy.**
  A `CONNECT` proxy inside the app listens on 127.0.0.1 alone.
  Each route is a listener of its own, at a new port the system picks,
  with exactly one `name:port`, the public URL's, and one dial target,
  never one a request names; the override names the port of the route shown.
  It reads the `CONNECT` line with a size cap and a short time-out,
  serves a bounded number of connections at a time,
  and ends no TLS: the public name is checked by whoever asks.
- **Its password**, since another app on the phone can reach the port,
  is made anew for each process.
  The WebView asks it through `onReceivedHttpAuthRequest`,
  which gives no port and does not say whether a proxy or a server asks:
  so the proxy's realm is random,
  and the password goes only to a request whose host is the loopback address
  and whose realm is the proxy's.
- **The WebView** is set to the proxy with `ProxyController`
  (`androidx.webkit`, a library the app has already),
  before the page loads wherever the server has a LAN address, so that a switch
  needs no reload.
  The override takes all of the app's WebView traffic, and not its
  `HttpsURLConnection`s; where the WebView has the reverse bypass list,
  checked at run time too, it limits the override to the public host,
  and where it has not, the proxy refuses every other target.
  `setProxyOverride` and `clearProxyOverride` are asynchronous:
  nothing is loaded until the listener has run.
  Switching the override itself on or off needs a reload:
  a running event stream stays on its old path,
  and an old direct connection is reused after clearing.
- **The switch (D44-A).**
  The app's callback is registered only between `onStart` and `onStop`
  and tells the connect page alone today.
  On a change of the default network, and at `onStart` where the active network
  differs, the app checks again and moves the override to the route that passes,
  silently and on the same page.
  A route remembers the `Network` it was proven on and dials with that
  network's socket factory, so that a stale one fails closed.
  The old listener's tunnels are closed some seconds later, not at once,
  which would replay a `PUT` in flight;
  a dead path is closed all the same,
  so the web UI sends `Idempotency-Key` on its writes.
  To the public route: `clearSslPreferences`, and the tunnels dropped.
  To the LAN route: `clearCache(true)`, or `LOAD_NO_CACHE` while on it,
  the block's choice.
  Where no route passes, the page stays with its warning that the server cannot
  be reached; the warning's buttons are AP AppPages'.
- **Learned addresses (D45-A).**
  With the session it holds, the app asks `GET /api/v1/app-link` and keeps the
  box's LAN addresses from the answer;
  it tries them when the public address fails, with the checks above and
  nothing sent before they pass.
  A box that listens on loopback alone names none, and one in a container may
  name a wrong one.
  When the app asks and where it keeps them is the block's.
  A browser gets only a link that opens the home address,
  "Open at home address", in the page's warning that the server cannot be
  reached, after AP AppPages' "Retry now"
  (the app's own two buttons never show in a browser).
  It opens in a new tab (this revision's reading), without an opener,
  and the old page stays.
  The page learns the address while it is connected, from the same answer;
  where the box names none, there is no link.
- **When the route is cleared:** on leaving the server's page,
  with the reverse bypass or without;
  on Remove and on a change of the server's addresses.
  An activity made anew in the same process is not leaving.
  A new process starts without the override and restores no page of a server
  with a CA (`Addresses.restores` asks `process.proven`):
  the list's probe, or the open at start, sets the route again.
- **A new LAN address of a learned-key server.**
  An announced one is taken only where the routed probe passes:
  the node, the system's check for the public name and the signed answer at the
  public origin.
  It then moves at once, as a pinned server's does:
  `maybeMoveLan` counts `ca_learned` as proven, beside `ca_fingerprint` and
  `fp`, the one change of the connect page
  (today an announced address of such a server is at most asked about).
  A typed one is saved as today, since saving asks nothing of an address and the
  phone may be away, and is used only where the routed probe passes.

**When a learned-key server's LAN route is on.**
There is no setting in the app and nothing is announced:
the app finds a relaying box by trying.
Where the routed probe passes, the LAN address works.
Where it does not, the box does not relay, or is not the one reached,
and the app shows what it shows today: D40-A's error (`connect.caLearned`)
for a certificate that is not vouched for,
and that the server does not answer where nothing does.

**Open, for the block to settle:**
whether a saved plain LAN address, asked for its redirect alone as today,
gives the route the `https://` address it redirects to.

**The option without the app: DNS** (route 3).
On the LAN the public name resolves to the box, which serves it or relays it:
the same relay, and no change of the app.
As seen in the first step, it needs the box on the public URL's port,
and Android's Private DNS set to a named provider bypasses it.
`docs/server.md` says so.

**The server side,** for the learned-key servers.

- The relay belongs in Block 5's listener, ahead of the handshake: the first
  byte already tells TLS from plain HTTP on one port, so no port of its own is
  needed.
  It reads the unencrypted ClientHello's server name (SNI), with a size cap,
  within the one-minute handshake bound.
  It puts the hello together before it reads the name:
  WebView 145 sends about 1.8 KB in two or three reads,
  and a hello may be split over several records.
  Where the name is a configured public name, it forwards the bytes unchanged,
  neither inspecting nor altering them, to the proxy, which ends the TLS with
  the public certificate and passes the request to the same instance as any
  proxied request.
- Where the box itself holds the public certificate (its own files or
  Let's Encrypt, Block 5), it serves it for that name and relays nothing:
  D40-E, adopted only there.
  A hello of `acme-tls/1` for a name the box manages itself is never relayed.
- A name that is none, one not configured, and a hello with no name are served
  as today.
- Two settings, in the settings file like Block 5's switch and
  `MASSIMO_PROXY_CERTS`, never in the store: which public names are relayed
  (`MASSIMO_RELAY_NAMES`) and the proxy's address with its port
  (`MASSIMO_RELAY_PROXY`); both names proposed.
- A relayed request meets the server's cross-origin protection and host check.
  Block 7 took the protection to let the signed answer's request pass from its
  carrying no `Origin` and no `Sec-Fetch-Site` header, with no real reverse
  proxy tried; this block depends on it, and a covered name stays one of the
  server's names for the host check (D35-E).

The block settles or records:

- **The relay's reach is the hello's name, and no more than that.**
  After the handshake the proxy usually picks its virtual host by the HTTP
  `Host` header, so a LAN client can send the public name in its hello and
  another host in its request, from the box's address, which can pass an IP
  allow-list for internal hosts.
  Either the proxy must refuse a request whose `Host` differs from the TLS
  name (nginx: compare `$ssl_server_name` with `$host`), and the block tests
  it, or this is recorded as an accepted residual and added to the attacker
  review.
  The block settles which, and says so in the documents either way.
- **No loop.**
  If the proxy's upstream to the box is HTTPS with the public name as its TLS
  name, the box would relay back to the proxy: it never relays a connection
  from a trusted proxy's address or from loopback; tested.
- **Client addresses.**
  Through the relay every LAN client is the box's own address to the proxy,
  and so to the server: the signed answer's bound (30 a minute per address)
  is shared by the whole LAN, `allowed_from` sees the box, and the audit and
  the logs see the box.
  The block names the PROXY protocol v2 option, or accepts the cost and says
  so; and a relayed request is never "the machine itself" (Block 5).
  It also settles how `X-Forwarded-For` is handled.
- **The uplink.**
  With a proxy on the internet, the LAN address works only while the box
  reaches that proxy: an internet outage locks the LAN out, which is close to
  why D40-I was rejected.
  Recorded; it does not apply where the box holds the certificate itself.
- **D38-B.**
  An address recorded as `cert` (`cert_at`) that later gets an `origin` answer
  through the proxy stays refused until the server is added again.
  `cert_at` of a relayed connection is keyed by the public origin,
  not the LAN address, with a test.
- Encrypted Client Hello would hide the name from the relay; it is not used.
- What the block misses: a LAN-only box with no public name never gets a
  learned key, so Block 13 changes nothing for it; it keeps the box CA and its
  first-time sheet.

The documents: `docs/server.md` (the DNS option among them,
and that an open server must name its public host),
`README.md` (behind a proxy), `docs/app.md`, `docs/user-manual.md` and
`docs/api-v1.md`, whose D40-A limit text this block's replaces;
a `CHANGELOG.d` fragment; every new text in the six languages.

**Verification:**
tests of the relay with a fake proxy: a hello for a configured public name is
forwarded byte for byte and nothing of the stream is altered, also when the
hello comes in several pieces; a name that is not configured and a hello with no
name are served by the box and reach no proxy; a hello over the size cap is
refused; the box's own public certificate is served where it holds one;
a connection from a trusted proxy's address or loopback is never relayed;
the request that comes back through the proxy is that of a proxied request,
with the client address as settled, and a request whose `Host` differs from the
TLS name as settled;
tests of the app's proxy: it listens on 127.0.0.1 alone, each route at a port of
its own, and the override names it; another name, another port and a request
that is no `CONNECT` are refused, so is one without the password or with a wrong
one, a `CONNECT` line over the cap or too slow, and a connection over the bound;
the password goes only to the loopback host with the proxy's realm, not to
another host or realm; the route is cleared on leaving the server's page, with
the reverse bypass and without it, on Remove and on a change of the addresses;
another app's connection to the port, tried on the emulator, reaches nothing;
tests of one page over two routes: the CA checked at the LAN address before any
connection that names the public host; a switch both ways keeps the page and its
sign-in, loads it whole after a cache filled over the other route, and leaves no
decision to proceed on the public route; a write in flight at a switch is
executed once; a learned address is tried only when the public one fails, and
sent nothing before its checks pass;
on the app: the Kotlin tests with the Go server's vectors, for a learned-key
server at its LAN address: a certificate the system vouches for the public name,
one for another name, one that is the box's own (refused), the signed answer,
and `cert_at` for a relayed address; `open`, `pick` and the open at start load
the public URL; an announced address moves at once only where the routed probe
passes, and a typed one is used only then; no route without `PROXY_OVERRIDE`,
and nothing loaded before the override's listener has run;
a network security config in the debug build alone (`src/debug/res/xml`,
`debug-overrides`) trusts a test CA for the emulator's proxy, no key of it
committed; the release config stays as it is, which trusts the system's
authorities alone, and a check shows that the release build's merged config
holds no override;
how a run supplies the CA, a plain debug build having none, is the block's;
the emulator on CI: a server with a box CA behind a reverse proxy, and a
learned-key server behind a relaying box, open at their LAN addresses with no
question, at the public URL's origin, the event stream on the route; opened
again after a new process; switching the network keeps the page; HSTS received
over the public route leaves the LAN route working, also after a restart;
an app that holds only a learned key and meets a box that does not relay still
gets D40-A's error;
and the DNS option, with a DNS stand-in for the public name, opens the public
address at the box with no route;
before the block's pull request, a check on a real phone (D51-A) of what the
trials did not try: its WebView, the real app, a real certificate and nginx, a
network change and the app in the background, Doze, Private DNS, a VPN, IPv6
alone, HSTS from the public route and a preloaded HSTS name;
and Android below 14.
The second Opus review plays the attacker: a hostile Wi-Fi in front of the
LAN address, one that holds a publicly trusted certificate for the public name
only at the first asking, a client on the LAN that sends the public name in its
hello and another host in its request, a relay used to reach the proxy's
other hosts or to loop back, the loopback proxy: another app that uses it,
and whoever asks for its password, a host at a saved or learned LAN address,
and a decision to proceed or a cache that outlives a switch.

### Block 14: A browser takes its session to the home address

D46-B, D45-A, D44-A.
For the browser alone; the app switches its route by itself (Block 13).
Read first: `internal/server/ui/app.js` (the session in `localStorage`,
`readToken`, what the page does with the URL's `#`; `es.onerror`) and
`header.js` (`serverReached`); `ui/src/header/ServerSign.tsx`;
`internal/store/tokens.go` (`alive`, `TouchToken`, `RevokeOtherTokens`,
`AddKeySession`, every way a session ends) and the functions that write a
password; `internal/server/login_api.go` (`openSessionFrom`), `users_api.go`,
`asks.go` (the marks) and `keyproof.go`; `internal/server/auth.go`
(`clientIP`, `trustedProxy`, `forwarded`, `localPeer`);
`internal/server/ui.go` (`securityHeaders`).

- **Who gets a token.**
  A session of a sign-in alone: of the kind `session`, with no `parent_id`,
  not through an integration and not made by a key.
  Never an API key, never a call made on a user's behalf,
  and never a session that was handed over.
  The page gets it at sign-in, beside its session,
  so that it has it when the connection is lost;
  a session open at the upgrade gets one when its page next connects.
  One endpoint gives it and renews it, and refuses every other bearer.
- **The token** is good once and lives four hours
  (this revision's proposal), renewed while the page is connected.
  The box stores its hash alone, on the session's row,
  so that every way the session ends covers it,
  and no restore brings it back.
  A password change ends it too:
  every store function that sets or removes a password clears the user's
  hashes, since a user's own change ends no session today (`users_api.go`).
  A sign-in's upgrade of a stored password record changes no password.
- **Replaced.**
  The next time the original page connects after an attempt,
  the server gives it a new token and the old one ends.
- **Where it is exchanged:** at the home address alone, the LAN address D45-A
  tells the page. The server refuses unless all of this holds:
  - the TCP peer is a private or link-local address,
    not loopback and not a trusted proxy;
  - the request has no header of forwarding: `X-Forwarded-*`, `X-Real-IP`,
    `Forwarded`, `Cf-Connecting-IP`, `True-Client-IP`, `Via`
    (`forwarded` checks three of them today);
  - its `Host` is one of the LAN addresses that the app-link lists.

  A proxy that passes TCP through defeats this, and the documents say so.
- **The exchange** consumes the hash, checks the original session again and
  inserts the new one in one transaction, so that of two at once one succeeds.
  The token comes in the body of a `POST`, with no CORS.
  A wrong token counts against the address as a wrong bearer does.
  An audit entry names both sessions and the address, never the token,
  and no log holds it.
  The new session's label says where it came from.
- **The new session lives only while the original does:**
  a `handed_from` link, joined in `alive` as `parent_id` is,
  so that whatever ends the original ends it.
  Its end is never past the original's.
  This is the revision's choice: that its use moved the original's end, as a
  key session's use counts for its key, would let a relayed session keep both
  alive.
  So a session used at home alone ends when the original does,
  30 days after the original's last use.
  "End the others" from the new session spares the original.
- **It has no more rights.**
  The second-factor column alone is copied, read at the exchange.
  It gets no password mark and no code mark, so that its first change that
  gives access answers `password_needed`.
- **The click.**
  The token and the user's name go after the `#` of the URL,
  on the user's click alone.
  "Open at home address" (Block 13) opens in a new tab (this revision's
  reading): where the home address times out, the old page is still there.
  It cannot learn what happened across origins, its policy forbidding a request
  there (`default-src 'self'`), and could not renew the token, the server being
  unreachable.
  Nothing received the token then: the fragment is never sent over the network,
  and no page loaded. So it is good for another try.
- **The new page** reads the fragment and removes it from the address bar
  before the router or anything else starts.
  It then asks "Continue as <name>?", also where it has a session already,
  and exchanges only on a yes; the name from the fragment is shown and decides
  nothing.
  Where the answer names another user, the page revokes the new session.
  Where the token was just replaced, was used or has ended, the page says that
  the handover no longer works and shows the sign-in
  (this revision's choice).
- **What it does not protect.**
  Whoever answers at the home address after the user clicks past a certificate
  warning can relay the token and get that session;
  less than signing in there by hand, which gives them the password.
  With the box's CA installed they cannot.
  The documents say so.

A store migration for the hash and `handed_from`; `docs/ui.md`,
`docs/api-v1.md`, the manual, the six languages, a `CHANGELOG.d` fragment.

**Verification:**
the endpoint refuses, each by itself, an API key, a session made from a key, an
integration's key with and without a user's name, and a handed-over session,
and gives a session open before the upgrade its token;
the exchange works once, and of two at once one succeeds;
refused after four hours, a second time, from loopback, from a public address,
from a trusted proxy, with each forwarding header and with another `Host`;
the token ends with a password change, one's own and another's, by every path
that writes a password;
the new session ends on the original's sign-out, its revoke from the list, a new
key, a rename, a factor reset and the user's removal, and does not outlive the
original's end date; "end the others" from it keeps the original;
it has the original's rights and second-factor column alone, and its first
access-giving change answers `password_needed`;
the box holds the hash alone, the audit entry names both sessions and the
address, a wrong token is counted against the address, and no log holds a token;
a new token replaces the old after an attempt;
the UI tests of the four cases: nothing is sent without the click, the link
opens a new tab and the old page keeps its token, the fragment is read and gone
before anything else starts, the question comes before the exchange, another
name in the answer revokes the new session, and a time-out leaves the token
usable.
The second Opus review plays the attacker: a host at the home address behind a
certificate warning, a link sent by another, a token read from the history or
the browser's storage, a proxy the server was not told of, TCP passed through,
and a handed-over session that would outlive its original.

### The review of the whole

After Blocks 10, 12 and 13, before the release that carries
Blocks 4 to 10, 12 and 13:
one Opus review of the design as built, from the code and the documents,
asked by name about

- the key file's bytes used as they are and as the derivations' input;
- the signing certificate of the answer, and that no TLS key signs it (D36-B);
- the hand-over statement;
- the statement of a new key, and what the old key's thief can do with one;
- the CA key that signs a statement besides certificates;
- every redirect the app follows;
- the link, and what a stranger's link can reach;
- every path by which the app sends something it holds;
- the relay of Block 13: what it forwards, to whom,
  that a name that is not configured reaches nobody, a request whose `Host`
  differs from the TLS name as the block settled it, and the loop;
- the loopback proxy inside the app: who can use it, and what it dials;
- one page over two routes, and the addresses learned from the app-link;
- the handover token of Block 14, a new way in;
- what a restore gives back after a new key (D47-B, D49-A, D50-A).

Its findings are fixed, or put to the owner, before the release.
Block 11 gets the attacker's review of its own.

### Before the retirement

- The roadmap: item 21 is done by Blocks 6 and 7;
  item 22's open point on a plain LAN address is settled by Blocks 1 and 8;
  item 7's local CA is Block 4's, for the box itself.
- The roadmap gains: `opaque.key` and `node.key` retired in the release
  after the one that carries Block 2, with the rule for a downgrade;
  and, told to the "Android app" session,
  the finding on API 37 and `ACCESS_LOCAL_NETWORK` ("Not this plan's").
- The owner's steps of Block 10:
  the repository and the DNS record of the app's host,
  and its `assetlinks.json` checked.
- AP Apartments' session told, through the owner, of the host as built,
  of the link's form and of the scheme `massimo:`.
- The owner's phone checks of Blocks 7, 10, 12 and 13.
- The analysis goes with the plan: kept or removed, decided at the retirement.

## Proposed commit messages

- The plan: `chore(aps): +ServerTrust v1.0, with its analysis`, committed
- Revision v1.1: `chore(aps): +ServerTrust v1.1`, committed
- Revision v1.2: `chore(aps): +ServerTrust v1.2`, committed
- Revision v1.3: `chore(aps): +ServerTrust v1.3`, committed
- This revision: `chore(aps): +ServerTrust v1.4`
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
  fingerprint to compare`, merged (#768);
  its rest: `feat(app): The app's host serves the page of the link and names
  the app`
- Block 11: `feat(app): The password confirms the server at the first sign-in`
- Block 12:
  `feat(store): A command gives the box a new key, and the apps follow it`
- Block 13:
  `feat(app): One page at home and away, through a proxy inside the app`
- Block 14: `feat(api): A browser takes its session to the home address`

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
- v1.2 (2026-12-15): by `PLAN++`, on the owner's D40-A and D40-J.
  D26-A to D40-A recorded as taken (D28-A, D29-A and D30-A among them, D29-A moot
  since), D40-J as the new Block 13, "LAN through the proxy", and the other letters
  of D40 as weighed and not taken; D28-C noted as considered, with its cost; D41,
  Block 13's release, open; the next decision is D42.
  Block 13 first settles the WebView's route, J as first described working for the
  app's own requests and not for the WebView; the relay's reach by the hello's name,
  its loop, client addresses, uplink and `cert_at` are for the block to settle.
  Block 3's table and the changed signed answer (D36-B, D37-A) folded into the
  Analysis, a new Analysis section "As built: Blocks 1 to 8" holds what the blocks
  left, the Implementation Plan's "Where the blocks stand" holds the state, and
  Blocks 8 and 9 and the review of the whole name D39-D, D40-A and D34-C.
  Reviewed by an Opus sub-agent after its first commit, and its findings worked in:
  the missing decisions D28 to D30, Block 13's feasibility and reach, the release
  left as v1.1 has it with D41 open, what the NOTEs held that the first text lost,
  and the TL;DR cut to its budget.
  The NOTEs it folds in, removed with it:
  "NOTE ServerTrust v1.1: block 1 plain http deviations",
  "NOTE ServerTrust v1.1: block 1 on main",
  "NOTE ServerTrust v1.1: block 2 key file",
  "NOTE ServerTrust v1.1: block 4 the box's CA",
  "NOTE ServerTrust v1.1: block 5 TLS on the server's port",
  "NOTE ServerTrust v1.1: block 5 the box's own names",
  "NOTE ServerTrust v1.1: block 6 the signed answer",
  "NOTE ServerTrust v1.1: block 6 signing certificate",
  "NOTE ServerTrust v1.1: block 7 the app pins the CA" and
  "NOTE ServerTrust v1.1: block 8 the app never asks less than before".
- v1.3 (2026-12-16): by `PLAN+ D42-A`.
  D41-A and D42-A recorded as taken; D43, how the app host's pages are
  published, asked; the next is D44.
  Block 13 rewritten: its first step done, the app side a proxy inside the app
  (route 2b), split-horizon DNS a documented option, the server's `CONNECT`
  route removed, its open points named; the step's routes in a new Analysis
  section.
  Block 10's app side recorded as built, its choices, review findings and open
  points in "As built", the app's host left to build.
  The owner's order (10 and 13's first step, then 12, the rest of 13, 9), the
  agreement with AP AppPages v1.4 and the finding on API 37 recorded.
  Block 8 is merged (#764).
  Reviewed by an Opus sub-agent before its gate, and its findings worked in:
  how the LAN address goes to the public URL over the route, the app's requests
  through the same proxy, the network change, a new LAN address, the proxy's
  bounds, the debug build's test CA, the DNS option's verification, D43's
  option C and Block 10's host in the order.
  The NOTEs it folds in, removed with it:
  "NOTE ServerTrust v1.2: D41-A block 13 ships with the release" and
  "NOTE ServerTrust v1.2: block 13 step 1, the WebView's route".
- v1.4 (2026-12-16): by `PLAN+`, among them `PLAN+ D46-B`.
  D43-C, D44-A, D45-A, D46-B, D47-B, D48-A, D49-A, D50-A and D51-A taken;
  D52, Block 14's release, asked; the next is D53.
  New: Block 14, the handover of a browser's session to the home address.
  Block 13 also gives a server with a public address one page at home and away:
  the silent switch, the learned LAN addresses, and for a server with a box CA
  no relay and no proxy for the app's own requests, which v1.3 had for the
  learned-key servers alone and which stays so; the trial's report in a new
  Analysis section.
  Block 12 recorded as built with its review findings, and what D47-B to D50-A
  change in it; Block 10's app side recorded as merged (#768), its host's
  publishing as D43-C has it.
  Reviewed by an Opus sub-agent before its gate, and its findings worked in:
  which backups D50-A reaches, what lets someone in scope by scope, the command
  line's confirmation, the old push key, HSTS in the trial, the order of the
  routes and the workflow's push scope; and, by a security review of Block 14,
  who gets a handover token, its own life, what ties the new session to the
  original, what the exchange refuses and records, and the question before it.
  No NOTE to fold in.
