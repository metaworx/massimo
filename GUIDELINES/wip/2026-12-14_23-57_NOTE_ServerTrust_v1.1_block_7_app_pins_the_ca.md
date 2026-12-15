# NOTE ServerTrust v1.1: block 7 the app pins the CA

Where block 7, "The app pins the CA",
differs from the plan's text, what was chosen where the plan is silent,
what it leaves open, and what the later blocks have to know.

## The owner's decisions

- **D37-A, taken.**
  The signed answer also carries the CA's public key (`ca_key`,
  SubjectPublicKeyInfo in base64, never the CA certificate),
  and the app keeps it after the first proof at a publicly trusted address
  of a server it has pinned nothing of.
  This changes the server's protocol after the plan's text;
  the signed answer was in no release.

  A key so learned only narrows what the app accepts.
  The first build of D37-A took it for a pinned CA like any other;
  the attacker review showed that whoever holds a publicly trusted certificate
  for the name at the first asking then had every address of the server,
  the LAN one included, with any certificate under their key.

- **D38-B, taken.**
  An address that answered `cert` and then answers `origin` stays refused
  until the server is added again, as built.

## Deviations

- **The WebView loads a page the phone's authorities trust by itself.**
  It asks the app only about a certificate they do not trust,
  so there the trust check is not the WebView's.
  The app withholds the token and the key proof until the address has proved itself;
  the page itself loads,
  and what a user types into it goes where it was loaded from.

- **The renewal of the emulator case is a stand-in.**
  `ServerCaTest` changes the certificate the app keeps and does not renew the server's.

- **One rule of block 8 is taken forward**, for the app's choice of an address
  alone: a server with a CA, pinned or learned, gets nothing held
  at a plain `http://` address the app chose itself
  (the session's check, Sign out, Sign out of all, Exit, Forget login,
  Forget all, Remove, revoke codes, keys left, Store login,
  the password's proof)
  where its `https://` address answers.
  As first built, the plain LAN address answered first,
  was refused there, and nothing was done.

## Chosen where the plan is silent

- **Learning the CA key** (D37-A):
  - the addresses saved as the server's are its LAN and remote address;
  - a certificate trusted for a redirect (`followed`) is a pin,
    so such a server is not asked;
  - an address written as a number, IPv4 or IPv6 in any form, is not asked;
  - an address is asked once per server and node while the app runs;
    a network failure, a `429` and a `5xx` count for no asking,
    so an address that never finishes its answer is asked at each request,
    which it holds for the asking's time limit,
    twice the time-out of one read;
  - the key is kept only where the record still has the node and the address
    the asking started from, and nothing pinned (compare and set);
  - only the app's own requests ask, before they send, a probe never,
    so a server the app holds nothing of learns at its first such request;
  - a removed server, of which only revoke codes are left, learns nothing,
    and keeps the key it had.

- **A learned key is stored apart** (`learned_ca`, `Pin.learned`);
  `ca` stays what a user or the pinned certificate confirmed,
  so the hand-over, a new key's statements, the WebView's question,
  a permanent redirect and the server info behave for it as before D37-A.
  The server info names no fingerprint of a learned key,
  only that of the CA in the chain at the address looked at.
  It adds two things: no plain `http://` for what is held,
  and at an `https://` address the signed answer beside the system's authorities,
  with the certificate's name.
  Trusting a certificate for the server drops it;
  trusting one at a redirect's target keeps it,
  and that certificate counts at its origin as before.
  The failure's words ("remove it here and add it again") are for the answer
  failing under the key alone,
  not for a certificate the system does not vouch for,
  which the trust question takes.

- **The box's CA** is the certificate of the chain whose common name starts
  with `Massimo box CA `, that is a CA and signed the leaf.
  No other authority is ever pinned, a public one's or an owner's own.

- **The app keeps the CA's key**, SubjectPublicKeyInfo in base64,
  and the page is told its fingerprint alone, `ca_fingerprint`,
  in the form of the "box CA key" line of `massimo tls show`.

- **The signed answer and the statements** are asked over connections of their own,
  which take any certificate, send nothing the app holds,
  and check what comes back against the certificate seen.
  A request with something held trusts no system authority for a server with a CA:
  the handshake refuses, the answer is asked,
  and the request is made once more for the certificate the answer proved.

- **What was proved is kept while the app runs**, per CA, node and origin,
  with the certificate.
  A token is handed to a page only after the address is asked again;
  a key proof, which a page asks with its requests, takes the run's proof.

- **The kind of an answer** is kept with the server across starts (`cert_at`),
  so that a `cert` address is not taken with `origin` after a restart either.

- **A server with a CA gets no request over plain HTTP** from the app's own requests,
  revoke codes included, which wait for another address.

- **A new key** forgets the session held, keeps the kept login,
  moves the codes of a removed server to the new CA,
  and is told once, at the latest at the next start.

- **Another certificate trusted for a server with a CA**,
  one the box's CA did not sign, takes the CA's place after the trust sheet:
  the CA is dropped,
  the session forgotten and the kept login's key left to revoke.

- **A redirect of a server without a CA** asks once per origin,
  naming both addresses, on the same host too.
  What the user trusts there is kept for that origin beside the pinned
  certificate (`followed`), which stays for the address that redirects,
  and no CA is pinned from a redirect's target.
  At a first contact the target's address is saved only where it moved for good
  (`301` over HTTPS from an address that passed) on the same host;
  else the address typed is saved,
  and unless it moved so, the page asks, naming both addresses:
  on the sheet of the target's certificate,
  or, where the phone trusts that one, about the redirect itself.

- **A redirect that is not saved** is remembered while the app runs.

- **A redirect of a server with a CA** to a target that fails the check is an
  error on the row, not a question.

- **Bounds:**
  eight new keys in a row, 64 statements read,
  and a probe has three times its four seconds for its several requests.

- **The bridge** is version 11:
  `probe(urls, fp, id)`, and a result carries `moved_to`, `ca`, `ca_names`,
  `ca_excluded` and `ca_addresses`.

- **A CA-signed certificate outside its dates** is an error on the row and in the WebView,
  naming its dates and the phone's clock.
  No question is asked, and no trust of the user's drops the CA for it.

- **The hand-over asks a self-signed pinned certificate**,
  and a CA with the public key of the certificate it signed is pinned never.
  The old certificate's dates are not read, as the plan says.

## Findings left open

- **A stolen old self-signed key still hands a phone over once**,
  where that phone has pinned the certificate and not yet been handed over:
  to the attacker's CA, which then stays.
  An expired certificate does it too.

- **A tap on the row still opens a plain address.**
  The connect page opens the address its probe found first,
  the plain LAN one included: the ordinary tap, not only one aimed at it.
  A page there of a server with a CA is handed no session and no signature,
  and a sign-in typed on it goes in the clear.
  Block 8, in the same release, refuses plain HTTP for such a server.

- **What stops working once a server's CA key is learned** (D37-A),
  where it was trusted by the system's authorities alone before.
  Read from the code, tried on no phone:
  - at an `http://` address beside the public one,
    the page is handed no session and no key proof,
    and no password proof is relayed;
  - a redirect's target, and a second public address,
    must be proven by the signed answer;
    a public address the server cannot vouch for is refused;
  - a box set up anew shows "address not proven" at its public address,
    not "another server answers here", until block 8's `takeNode`;
  - a server rolled back to a version without the signed answer is refused.
  At the box's own LAN address the trust question stays the way out.
  It goes to the owner; no way around any of it is built.

- **The first proof is trust on first use**,
  so a wrong key learned then makes the real server's public address fail
  until the server is added again or a LAN certificate is trusted.
  Its giver gains no address by it:
  each still needs a certificate the system trusts.

- **A stolen server or signing key proves an address until its end**,
  which is block 12's subject.

- **The plain-HTTP path of a server with a CA** is block 8's,
  a page there that can sign the app out among it.

## For block 8

- The app's own requests already refuse plain HTTP and the system's authorities
  alone for a server with a CA.
  Its probe still reports a plain address as answering,
  the WebView still opens one,
  and the connect page's steps down and `maybeMoveLan` are as before,
  but for an `https://` address.

- `takeNode` does not drop the CA yet.

- Whether the trust sheet may still replace a server's CA by a certificate that
  CA did not sign, as it does now, belongs to "never asks less".

- The choices of an address for what is held pass over plain ones already
  (`Addresses.takes`, the connect page's `send`);
  the row's tap does not.

## For block 10

- The app follows a redirect in the probe alone (`Prober.one`);
  a link's own requests need their rule there or beside it.

- A link that names the CA by its fingerprint does not let the app follow a
  `ca` statement from it:
  the statement is verified with the key before,
  which the app has only where it pinned it.

- A CA is pinned by `ServerStore.trust` or `ServerStore.pinned(id, ca)`;
  `Proven.candidate` hands a trust question the CA that a probe saw beside a certificate.

## For block 12

- The statement of the kind `ca` is written down in docs/api-v1.md,
  "Key statements": the fourth line is the CA key before as
  `massimo tls show` prints its "box CA key".
  Serve it with the older ones,
  over a connection with the server's certificate under the new CA.
  A vector of the server's for it replaces the one the app's tests make themselves.

## Not tried

No emulator run: the cases are compiled only.
The bridge has no JVM test:
what its `trust` forgets is tested as `Server.otherKey`.
No test drives the WebView's message for a certificate outside its dates.
No phone, so Android's TLS stack and hostname verifier are not tried;
the JVM tests run the rules on the desktop's.
No reverse proxy: that the server's cross-origin protection lets the request
pass is taken from the request carrying no `Origin` and no `Sec-Fetch-Site` header.
