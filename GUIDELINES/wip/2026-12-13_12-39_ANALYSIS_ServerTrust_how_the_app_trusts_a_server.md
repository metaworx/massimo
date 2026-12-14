# ANALYSIS ServerTrust: how the app and the web page trust a server

Written 2026-12-13 for the owner's questions of that day.
Read against `origin/main` at "merge(AppPages/Block-14):
The plain badge and mark builders, left without a caller, are removed (#734)".
An analysis: no plan rests on it, nothing is built, nothing ran on a device.
An Opus reviewer read it against the code and attacked the design;
its findings are folded in (section 9).

Words used here:
the **pin** is what the app keeps of a server to know it again;
the **identity key** is a key pair of the server's that stays the same
while the server is the same server (section 5);
**plain** is HTTP without TLS.

## TL;DR

- The owner's position holds:
  without a certificate authority, a first connection needs the user's trust.
  One thing is added: the user's password is an anchor too.
  A password sign-in (OPAQUE) proves the server to whoever knows the password.
  It helps only where the password is typed into the app's own page,
  never into a page the server in question sent (D4).
- Recommended: one identity key per server,
  pinned by the app at the first connection,
  and TLS on every connection of the app, shown with that key.
  The server offers that TLS in every mode,
  also where it serves plain HTTP today, on the same port.
  The app then never speaks plain HTTP to a server that has shown its key.
- This is the owner's proposal (encrypt to the server's pinned public key)
  in its vetted form.
  TLS does the key exchange, it covers the page in the WebView as well as the
  app's own calls, and the app has the pin code for it already.
- The identity key comes from `node.key`, not from `opaque.key` (D2).
- For a server that has shown its key it closes H6 and H10,
  makes H7's tap unnecessary,
  ends the new trust at every certificate renewal,
  and answers the cross-check:
  the identity is proven on the LAN by the handshake
  and at a public name by a signed answer.
- Plain HTTP itself cannot be verified against someone on the same network.
  A signed proof (roadmap item 21) can keep some strangers out,
  but what is sent after it stays readable and changeable.
- H6 and H10 reach further today than the review said (section 2):
  the phone's signature and its revoke codes go out unasked too.
  An interim guard is recommended (D6).
- A browser can do none of this.
  It trusts a certificate authority, an exception the user made, or nothing.

| Question | Public certificate | Self-signed | Plain HTTP |
|---|---|---|---|
| First connection, today | the phone's authorities, no sheet | the sheet, compared by eye; the certificate pinned | one tap, nothing kept but the node id |
| First connection, recommended | as today; the identity taken once a signed answer proves it | the sheet, for the identity key | not spoken: TLS with the identity key, with the sheet |
| Address change, today | the node id the new host names | the pinned certificate, at any address | the node id and a tap |
| Address change, recommended | a signed answer naming the address | the handshake, no tap | the handshake, no tap |
| Renewal, today | nothing to do | a new key every 825 days: sheet, login forgotten | nothing |
| Renewal, recommended | nothing to do | the key stays: nothing to do | nothing |
| Public TLS beside LAN HTTP, today | equal node ids, the LAN first | | |
| Public TLS beside LAN HTTP, recommended | the identity, both ways | | |

## 1. What a first trust can rest on

There are four anchors, and no fifth:

1. **An authority the device trusts already**, and the name the user typed.
2. **A value the user carries** from the server to the phone:
   a fingerprint compared, a code scanned or typed.
3. **A secret both sides hold already**:
   the user's password, a setup code.
4. **Nothing**:
   the first contact is believed,
   and later ones are compared with it (trust on first use).

Encryption is none of them.
Encrypting to a key says nothing about whose key it is:
an attacker hands out a key of their own and passes everything on.
So every design below needs one of the four at the first contact,
and differs only in what it does afterwards.

The attackers to meet:

- **T1, a stranger's network.**
  The phone is away from home.
  A host there answers at the server's saved LAN address (H6),
  or announces the server's node (H7).
  It cannot reach the path between the phone and the real server.
- **T2, someone on the same network** as the phone and the server:
  a guest or a device on the home LAN, or the Wi-Fi the phone is on.
  They read, change and pass on what crosses it.
- **T3, an impostor at the first contact**:
  the address typed or found leads to them.

## 2. What the code does today

| Step | What happens | Where |
|---|---|---|
| A probe | `GET /healthz`; a certificate counts where the phone's authorities trust it for the host, or where its SHA-256 is the pin; a pinned one whatever its names | `Prober.kt:151`, `:257`, `:270` |
| Authorities | the system's only, never one a user added; plain HTTP allowed | `network_security_config.xml:9-13` |
| Adding a server | `https://` and `http://` are asked at once and the first that answers is taken; a server that answers is saved with the node id it names; a certificate not trusted shows the sheet first | `connect.js:146-157`, `:2064-2096`, `:2025` |
| The pin | the SHA-256 of the whole certificate, with `trusted_at`; one per server, for both addresses | `Bridge.kt:329`, `ServerStore.kt:299`, `Fingerprint.kt:20` |
| The page in the WebView | a certificate the system refuses goes on only where it is the pin and the origin is the opened server's | `MainActivity.kt:657-668` |
| Which address | the LAN one first, where it answers with the saved node id | `connect.js:242-255`, `Addresses.kt:23`, `:38` |
| The session check | at every probe that finds the server, the held session goes as a bearer to that address | `connect.js:287`, `:297`; `Bridge.kt:259`; `Sessions.kt:453`; `ServerApi.kt:445` |
| The phone's signature | goes with every request that carries a bearer, for a login kept bound | `ServerApi.kt:436`, `:446` |
| The revoke codes | posted without a token before every session check, at an opening and at the list's showing; a code the address says it took, or does not know, is done with | `Bridge.kt:265`, `:622`; `Codes.kt:42-57` |
| A tap | the kept key goes to that address (`POST /api/v1/login/key`); refused only over plain HTTP outside the private ranges | `Bridge.kt:734-735`, `:767`; `Origins.kt:133` |
| The opened page | is handed the held session and the phone's signatures, and may ask for the login by fingerprint itself | `Bridge.kt:348`, `:421`, `:450`; `Origins.kt:69-71` |
| Open at start | the same choice of address, without a tap | `MainActivity.kt:313` |
| The server's clock | taken from the `Date` of every answer, without a limit; the phone signs by it | `ServerApi.kt:462`, `KeyProof.kt:42-45` |
| A found address | a pinned server moves at once to an `https://` address showing its pin; any other move asks | `connect.js:361-374`, `:393` |
| A changed certificate | the row says so; a tap shows the old and the new fingerprint; trusting it forgets the kept login | `connect.js:249`, `:656-666`; `Bridge.kt:329-343` |
| The server's certificate | self-signed: a new key pair at each renewal, valid 825 days, renewed 30 days before the end | `internal/certs/selfsigned.go:42-44`, `:122`, `:149` |
| The server's keys | `node.key`: Ed25519, signs backups; `opaque.key`: the OPAQUE key pair and seed, the seal key derived from it | `internal/store/identity.go:35`, `:139`; `internal/store/opaque.go:35`, `:119` |
| `/healthz` | names the node id to anyone, and the fingerprint of the certificate the server serves | `internal/server/server.go:1599-1610` |
| The Host header | checked only on a server that asks for no sign-in | `internal/server/auth.go:1473-1484` |

The findings of the review of 2026-12-11, as `origin/main` stands:

- **H6: open, and wider than the review said.**
  The node id is public: `/healthz` gives it unasked, and mDNS announces it.
  Whatever answers at the saved plain LAN address with that id is sent,
  with no tap, at every probe (the list shown, a network change, ↻,
  a search, Open at start):
  - the held session;
  - for a login kept bound, a live signature of the phone with it,
    which is all the real server asks of that session;
  - the revoke codes that wait, which it can swallow:
    what the user ended then stays valid at the real server.

  Open at start loads the page there and hands it the session.
  "The saved LAN address" need not be a number:
  a `.local` name or a name without a dot counts as private
  (`Origins.kt:116-118`),
  and on a stranger's network whoever answers for that name is asked.
- **H10: open, and it needs no tap on a row.**
  A tap sends the bound key itself.
  So does the page: one loaded by Open at start may ask for the login by
  fingerprint, and the app shows its own prompt with the server's name.
  The signed text names the window and the key id,
  not the server (`KeyProof.kt:106`),
  and the server takes a window for about 90 s (`internal/server/keyproof.go`,
  `keyProofWindowOK`).
  Over plain HTTP the `Date` is the impostor's:
  a page left open can move the phone's clock for that address
  and collect signatures of windows to come,
  which work at the real server when their time comes.
- **H7: narrowed** by pull request 681:
  a found address that no pin proves asks in a sheet.
  The tap is the only guard there, and after it H6 applies.
- **M60: fixed** by the same pull request:
  Add changes nothing of a saved server (`connect.js:2121-2131`),
  but for an empty address that its pin proves (`:2104-2113`).

One wording in `README.md` (the mDNS paragraph) does not fit the app:
it says an app compares the TXT record's `fp` before it trusts a certificate.
The app reads the field (`Discovery.kt:335`) and the page does not use it,
rightly: the record comes from the same network as the certificate.

## 3. The proposals so far, weighed

### 3.1 The owner's: encrypt to the server's pinned key

The app encrypts its request to the server's pinned public key,
with a one-time key of its own inside, and the server answers to that key.

- **It is sound** once the pin is the real server's key.
  It is then what HPKE (RFC 9180) and the Noise NK pattern do,
  and it stops T1 and T2 for what goes through it.
- **It needs an anchor all the same** (section 1): the pin's first contact.
- **It covers the app's own calls only.**
  The server's page loads in the WebView from the same address.
  Its session and its scripts would cross in the clear,
  unless every request of the page went through the scheme too:
  a proxy inside the app, since the WebView hands the app no request body.
  That is a second TLS, written here.
- **It needs a guard against a replayed request**, kept by the server.
- **TLS with a pinned key gives the same and more**,
  from stacks both sides have:
  the handshake is the one-time key exchange,
  the certificate's key is the pinned key,
  the page is covered with the app's calls,
  and a request stays secret even if the server's key leaks later,
  which encrypting to a fixed key does not give.
  The app's pin code is written and tested (`PinningTrustManager`,
  `onReceivedSslError`).

So the proposal is right in what it wants, and TLS is the way to build it.
"A certificate derived from the server's key" is section 5.

### 3.2 The AppPages session's answer

Its four points hold, and section 3.1 says the same.
Its open points, checked:

- **Does an OPAQUE sign-in prove the server to the password's holder?
  Yes.**
  The record the client opens with the password holds the server's public
  key under its tag (RFC 9807), and the key exchange then proves that the
  other side holds the private key.
  The client library returns that public key and a session key
  (`serverStaticPublicKey`, `sessionKey`:
  the names are inside the WebAssembly of `ui/vendor/opaque.js`,
  not in its text).
  The server's library returns the session key beside the value the server
  keeps today (`internal/store/opaque.go:339`).
  The session key is the one to use: the other key the client gets,
  the export key, the server never has.
- **Can that confirm a certificate?
  Yes, as a channel binding, under four conditions.**
  The server adds to the sign-in's answer a check value,
  made with a key derived from the session key,
  over what it says of itself: its node id and its identity key.
  Someone in the middle can pass the sign-in on but cannot make that value.
  1. The code that checks it is the app's own (the connect page),
     not a page the server in question sent.
  2. **The password was never typed into a page that server sent.**
     An impostor who has read the password makes a record of its own for it,
     and its check value then fits its own key.
     Today the first sign-in is typed into the server's page (`login.js`),
     so a check at Store login alone (after it) catches a relay
     that did not read the password, and no more.
  3. The app compares the key the value names with the key of the
     connection the sign-in ran over, not with the pin alone.
  4. The value is required of every server that shows an identity key:
     a missing one fails.
  Its limits: it needs a password of `auth_version` 2
  (a provider's sign-in and an old password hash have none),
  and over a connection that ends at a proxy's certificate
  there is no identity key in the handshake to compare.
  A variant for a plan to weigh:
  the key each side saw goes into the sign-in's own context,
  empty today, so that a middleman makes the sign-in itself fail.
- **One key for two protocols?**
  Not needed.
  A key derived for one purpose with a label of its own (as the seal key is
  derived from `opaque.key` today) is a separate key.
  What is to be avoided is using the OPAQUE private key itself as a TLS
  or signing key.
- **`node.key` as the candidate?
  Yes**
  (D2).

## 4. The questions

Each with the threat, what happens today (section 2 has the places),
the options, and the recommendation.
The recommended design is in one piece in section 5.

### 4.1 Trust at the first connection

**Over a certificate of a public authority.**

- Threat: T3 through a wrong name alone; T2 has no way in.
- Today: the phone's authorities, no sheet, nothing pinned.
- Options:
  - **A (recommended).**
    As today, and the app takes the server's identity key, unasked,
    once a signed answer proves it (section 4.2).
    The key named in `/healthz` alone is not enough:
    any host with a certificate for its own name can name another server's
    node id and key, and would then be taken for that server.
  - **B.**
    Pin the certificate too.
    An ACME certificate changes every 60 to 90 days: a sheet each time.

**Over a self-signed certificate.**

- Threat: T3 and T2 at that one moment.
  Only the comparison with `massimo tls show` stops them;
  a user who taps Trust unread has anchor 4.
- Today: the sheet, then the certificate's SHA-256 pinned.
- Options:
  - **A (recommended).**
    The sheet stays, for the identity key in place of the certificate.
    The password confirms it where the sign-in is the app's own (D4).
  - **B.**
    As A, and a code scanned from a signed-in browser or from the box in place
    of the comparison by eye (D5).
  - **C.**
    As today.

**Over plain HTTP.**

- Threat: all three.
  The session crosses readable,
  and a changed page reads the password as it is typed,
  whatever OPAQUE does on the wire.
- Today: one tap, no sheet;
  a warning only outside the private ranges (`connect.js:2173`).
  Add takes `http://` where `https://` does not answer,
  so whoever can drop the TLS attempt gets plain HTTP.
- Options:
  - **A (recommended).**
    The app does not speak plain HTTP to a server that offers the identity key's
    TLS; every server does, in every mode (D3).
    The first contact is then the self-signed case above.
    A plain answer at Add is an older server or an attack,
    and the app says so before it takes it.
  - **B.**
    A signed proof over HTTP (roadmap item 21), section 4.4.
  - **C.**
    An encryption of the app's own over HTTP (section 3.1).
  - **D.**
    As today.

### 4.2 Verifying again after an address change

**Public certificate.**

- Threat: the new name is another host's.
  The authority vouches for the name, not for "the same server".
- Today: the node id alone.
  It is reached only by the user's own edit, or by the move sheet's tap.
- Recommended: **a signed answer.**
  The server signs with the identity key a random number of the app's,
  its node id, a label of the purpose,
  and the address it is asked as: scheme, host and port.
  The app takes the address where the authority vouches for the name
  and the answer names that very address.
  A relay gains nothing, since the real server signs no stranger's name.
  That holds under rules a plan has to keep:
  - the server signs only for names on a list of its own, matched exactly:
    the host of `MASSIMO_PUBLIC_URL`, the ACME names,
    the names of a certificate from files;
  - never for what a request says: the Host header, a forwarded host,
    an address by number.
    Today's check of the Host header is no such list (it takes any address by
    number, and runs only on an open server);
  - behind a reverse proxy the server can sign only where `MASSIMO_PUBLIC_URL`
    is set.

  This is item 21's signature, inside TLS.

**Self-signed.**

- Today: sound for the app.
  The pin counts at any address and whatever the certificate's names,
  so a found `https://` address that shows it is taken with no tap,
  and the app needs no new certificate for a new address.
  A browser does, and `massimo tls self-signed` makes one with a new key,
  which is a new sheet in the app (section 4.3).
- Recommended: the identity key stays when the certificate is made anew.

**Plain HTTP.**

- Today: the node id and a tap; then H6.
- Recommended: as section 4.1, no plain HTTP;
  the handshake proves the server at the new address, with no tap.

### 4.3 Verifying again after a certificate renewal

**Public certificate.**
Nothing is pinned, so nothing is to do, today and later.
One case breaks today:
a server with an authority's certificate reached by an address the
certificate does not name, its LAN address.
From files, every caller is shown the one certificate;
with ACME, a caller that names no host is shown the first name's
(`internal/certs/acme.go:117-128`).
The app shows the sheet, pins that certificate,
and the pin breaks at each renewal.
The identity key would mend it,
if such a caller is shown the identity's certificate;
that changes what a browser by address and the update's own check are shown
(section 8).

**Self-signed.**

- Today: every 825 days less 30 the server makes a new key pair.
  The app shows the old and the new fingerprint;
  the user compares again, and the kept login is forgotten.
- Threat: a renewal and an attack show the same sheet,
  and the renewal teaches the tap.
- Recommended: the key stays, the certificate around it is renewed.
  The app sees nothing.
  A sheet about a changed key then means a new server, a lost key file,
  or an attack.

**Plain HTTP.**
Nothing to renew.

### 4.4 Cross-verifying public TLS and LAN HTTP

- Threat: T1.
  The two addresses are tied by the node id alone, which is public,
  and the LAN address is asked first.
  A stranger's host at the LAN address wins over the real, verified remote one.
- Options:
  - **A (recommended).
    The identity key, both ways.**
    On the LAN it is proven by the handshake:
    the server offers TLS there even where it serves plain HTTP,
    on the same port.
    At the public name it is proven by the signed answer of section 4.2,
    also behind a reverse proxy, whose certificate the server does not hold.
    Whichever address the app meets first gives the pin (the sheet on the LAN,
    the signed answer at the public name), and the other is proven against it.
    The owner's setup, plain at home beside a TLS proxy outside, stays as it
    is for browsers and the proxy; the app alone speaks TLS on the LAN.
  - **B.
    A signed proof over HTTP**, item 21 with one rule added:
    the server answers it only to a caller on its own networks and not through a
    proxy it trusts.
    That is meant to keep a stranger's host from passing the question on
    through the server's public address.
    It cannot be relied on: a port forward that rewrites the sender,
    Docker's own proxy,
    a tunnel or a TCP proxy on the box all make the internet look like the LAN,
    and a LAN caller with a public IPv6 address is refused.
    It does not stop T2, it protects nothing sent afterwards,
    and a stranger's host that answers as an older server, without the proof,
    has to be refused all the same.
  - **C.
    Never the plain LAN address where an `https://` one answers.**
    No protocol, but the owner's setup then always goes through the proxy,
    and fails where the router cannot reach its own public address,
    or without the internet.
  - **D.
    Tie a plain address to the network it was added on.**
    A network's name needs the location permission, and `docs/app.md` says
    no Wi-Fi name is read.
    What is readable without it, the gateway and the DNS domain,
    is the same on many networks, and all of it can be copied.

## 5. The recommended design, in one piece

**The server.**

- **The identity key**:
  an EC P-256 key pair derived from `node.key` with a label of its own,
  never stored.
  P-256 because the WebView takes no Ed25519 certificate,
  and derived because `node.key` itself signs the backups.
  It changes when the node does,
  and travels with a restore that takes the identity.
- **The identity's certificate**:
  self-signed with that key, made for the box's names,
  made anew whenever they change or it ends.
  `-tls self-signed` shows it to everyone.
- **Offered in every mode.**
  With TLS off, the listener tells a TLS caller from an HTTP one by the
  first byte and shows the identity's certificate.
  With a certificate from files or ACME: section 4.3's case.
- **`/healthz`** names the identity key's fingerprint.
- **The signed answer** (section 4.2), under its rules.
- **The password's check value** (section 3.2), under its conditions.
- **`massimo tls show`** prints the identity key's fingerprint.

**The app.**

- **The pin is the identity key's fingerprint**, in place of the certificate's.
- **Nothing held goes to an address that has not shown the key**:
  no session, no kept key, no signature, no revoke code.
  The handshake shows the pinned key,
  or the phone's authorities trust the certificate
  and the signed answer names the address.
- **Never less.**
  Once a server has a pin, no plain answer counts for it,
  nor one that says the server offers no such thing,
  nor an announcement of it without TLS.
  A server saved plain takes its pin at the first probe that finds its key,
  through the sheet.
- **The first contact** tries TLS first.
  A certificate of an authority needs no sheet;
  the identity's shows the sheet.
- **A found or changed address** is proven by the handshake, with no tap.
- **Another node at the addresses** (`takeNode`) has another key:
  it is taken with the sheet, not with the old pin, which `TakeOn` keeps today.
- **The WebView** compares the certificate's key with the pin.
  At an address under an authority's certificate the page rests on the
  authority, as in a browser; the signed answer is the app's own check.
- **A server without an identity key** (an older one) is as today (D3).

**Today's pins.**
A box that is self-signed today gets a new key with this,
so every phone would see the changed-certificate sheet once and forget its kept
login.
A plan can spare that:
the server signs the identity key once with the old certificate's key,
and an app that holds the old pin takes the new one unasked.

**What it closes.**
For a server that has shown its key: H6 and H10, H7's tap,
the sheet at each renewal and each address change.

**What it leaves.**
The first contact still rests on the sheet, the password, or an authority.
A lost `node.key` is made anew without a word beyond a log line today
(`internal/store/identity.go:85-106`), the node id staying:
the apps would see a changed key, so that has to be said loudly.
A browser gains nothing:
over a self-signed certificate it asks once per certificate,
over plain HTTP it has nothing to check with.
The page can only say so.

**An iOS app** (roadmap item 17) can follow the same rules;
not checked.

## 6. Decisions for the owner

- **D1.
  The direction**
  - **A (recommended).**
    The identity key, pinned,
    and TLS on every connection of the app (section 5).
    Stops T1 and T2, covers the page, uses the app's pin code.
    The server's listener and the signed answer are the new work.
  - **B.**
    A signed proof over plain HTTP, item 21 with the LAN rule (section 4.4 B).
    Smaller.
    The rule cannot be relied on, and the LAN stays readable.
  - **C.**
    An encryption of the app's own over HTTP (section 3.1).
    The most work; the page is covered only with a proxy in the app.
  - **D.**
    Nothing new.
    H6 and H10 stay.
- **D2.
  Where the identity key comes from**
  - **A (recommended).**
    Derived from `node.key`.
    It is the box's identity already,
    and a restore that takes the identity keeps the apps' trust.
    It cannot be changed without a new node.
  - **B.**
    Derived from `opaque.key`.
    Works, but ties the apps' trust to the passwords' secret:
    a restore of the users onto another box carries it there,
    and a new one costs every password.
  - **C.**
    A key file of its own, kept across renewals and signed by `node.key`.
    It can be changed without a sheet,
    and today's self-signed key could become it,
    which spares today's pins without a signature of handover.
    One more file to back up and restore, and the app pins two things.
- **D3.
  Plain HTTP in the app**
  - **A (recommended).**
    None to a server that has shown its key, and never back.
    An older server works as today, its row saying it is not private.
  - **B.**
    As A, and an older server gets no kept login and nothing sent unasked over
    plain HTTP, until it is updated.
  - **C.**
    Plain stays a choice per server ("this network is trusted").
- **D4.
  The password confirms the server**
  - **B (recommended).**
    The first sign-in moves to the app's own page,
    and the server's check value is required there.
    It stops an impostor before a password reaches it.
    It goes with roadmap item 22, which moves the Login section.
  - **A.**
    Only where the app's own page asks for the password today (Store login).
    Small, but it catches a relay that did not read the password,
    and no more (section 3.2).
  - **C.**
    No.
    The sheet alone.
- **D5.
  A code to scan in place of the comparison by eye**
  - **A (recommended).**
    Later, as a roadmap item:
    a signed-in browser or the box shows the addresses and the fingerprint as a
    code, which the app scans or takes as text.
  - **B.**
    In this plan.
  - **C.**
    No.
- **D6.
  H6 and H10 until then**
  - **B (recommended).**
    A guard in 0.18.x and on `main`:
    over plain HTTP the app sends nothing by itself.
    No session check, no revoke codes, no Open at start there;
    where the server's `https://` address answers too, that one is used.
    A server with a plain address alone waits for a tap.
    It narrows both findings to a tap on a network one trusts.
  - **A.**
    No change before the plan.
    The attack is aimed: someone who knows the node id (anyone who was on the
    home LAN, or reaches `/healthz`), on a network the phone joins,
    answering for the saved LAN address.
    What it gets is in section 2.

## 7. Roadmap and documents

- **Item 21** is rewritten by D1-A:
  the pinned key and its proof stay,
  the proof is the TLS handshake,
  and the signature remains for an address under an authority's certificate.
  Its three open points are answered:
  the key (D2), the relay (the handshake, and the signed answer's rules),
  and the readable traffic (TLS).
  Under D1-B it stays, with the LAN rule added.
- **Item 22**'s first open point, the trust of a plain LAN address,
  is this decision.
  The probe and the session check it rewrites change with D1:
  decided first, then built once.
  D4-B moves the first sign-in with it.
- **Item 7** (a local CA) is not needed for the app;
  it would still spare a browser its exception.
- **Item 17** (iOS): the same rules.
- A plan would change `docs/app.md` ("How the page uses it",
  "The login by fingerprint"), `README.md` (the TLS and the mDNS paragraphs),
  `docs/api-v1.md` (`/healthz`, the signed answer)
  and the note in `network_security_config.xml`.

## 8. Not checked, and points for a plan

1. Nothing ran: no device, no emulator, no test.
   H6 and H10 are read from the code.
2. One listener for TLS and plain HTTP by the first byte:
   a known technique, not tried here.
   The first byte is read in the connection's own routine, under a deadline,
   so that an idle caller does not hold up the others.
   The plain answers must not start sending the header that tells a browser
   to use TLS only (`internal/server/server.go`, HSTS), which follows the
   TLS source today.
3. The identity's certificate for a caller that names no host,
   on a box with a certificate from files or ACME:
   it changes what a browser by address is shown,
   and the update helper's check at `https://127.0.0.1`.
4. The P-256 key from derived bytes:
   the reviewer reads Go 1.26's `ecdsa.GenerateKey` as ignoring the reader it is
   given, and names `ecdsa.ParseRawPrivateKey` with a derived number.
   To confirm when it is written.
5. The WebView on Android 8 and 9, where the certificate is read from the
   saved state (`MainActivity.kt:816-821`): the key must be read from it too.
6. A service worker does not register over a certificate the system refuses.
   That is so for a pinned self-signed server today,
   and plain HTTP has none either: nothing is lost, nothing gained.
7. The page's storage is per address:
   a server that moves from `http://` to `https://` starts with it empty.
8. The client should bound the key-stretching parameters a server names,
   against a server that asks for all the phone's memory.
9. The formats, the signed and the derived texts and their labels,
   should be read by a reviewer for cryptography before they are built.

## 9. The review

An Opus reviewer read this analysis against the code and attacked the design.
It confirmed the references of section 2 and the paths of H6 and H10,
that a renewal makes a new key pair, that M60 is fixed and H7 narrowed,
and the facts about OPAQUE.
What it found is folded in:

- the phone's signature, the revoke codes, the page's own call for the login
  by fingerprint, and the clock taken from a plain answer (section 2);
- the conditions of the password's check,
  which turned D4's recommendation from A to B;
- that an identity key named over an authority's connection must be proven
  by the signed answer before it counts, and the answer's rules;
- the holes in "never less": Add's fall back to plain HTTP,
  a plain announcement, `takeNode`'s kept pin, a lost `node.key`;
- that the LAN rule of section 4.4 B cannot be relied on;
- the cost for today's pins, and D2-C's way around it;
- the fuller exposure, which turned D6's recommendation from A to B.
