# ANALYSIS ServerTrust: review of the whole design before the release

For [AP ServerTrust v1.4](2026-12-13_17-59_AP_ServerTrust_one_key_one_ca.md).

Status 2026-12-22: findings 1, 2 and 5 were fixed in #849.
Findings 3, 4 and 6 are handled in the branch
`claude/servertrust-review-fixes-2` (finding 3 as the owner's option C).
Findings 7 to 12 are notes and stay as written.
The review below is as it was written on 2026-12-21.

The review of the whole (plan, "The review of the whole", D16-A), on `main` at
the merge of #845 (UiCleanup Block 15), read-only, from the code and the
documents. An attacker's reading; each finding was checked in the code named.
No test was run: every claim below is from reading, and says so where it is
not certain.

## Summary

- The built whole delivers the plan's goal: one key file and its derived CA,
  the app pinning the CA at the box's own address, a learned key only
  narrowing, the reverse proxy's home address under the system's check alone,
  signed answers binding a public address, a new key that apps follow at the
  box's own certificate, and the browser handover from home alone.
- No blocker found.
- One should-fix that contradicts a decided rule (D36-B): the box's names still
  reach a stranger behind a public proxy, by `GET /api/v1/key-statements` and by
  `/healthz`'s `tls` over an HTTPS upstream.
- One should-fix in the stolen-key procedure's text: phones that hold only a
  learned key never follow the new key, at home or away.
- Counts: blocker 0, should fix 2, later 4, note 6.

## Findings

### Should fix before the release

**1. The box's names reach a stranger behind a public proxy (D36-B reopened).**

- Where: `internal/server/server.go:1730` and `:1929-1936`
  (`keyStatements`, capability `none`, the request not read);
  `internal/certs/handover.go:350-356` (a `certificate` statement keeps the
  old self-signed certificate itself, DER);
  `internal/server/server.go:1663-1665` (`/healthz` adds `tls`, whose
  `Status.Names` are the shown certificate's subject alternative names,
  `internal/certs/certs.go:65-67`).
- What is wrong: `/ca.crt` is refused behind a proxy because "the CA
  certificate names the box, which the box tells no stranger behind a public
  proxy (D36-B)" (`internal/server/ca_api.go:76-82`), and D36-B moved the
  signed answer to a certificate of its own for the same reason.
  Two other routes without a sign-in still tell more than the CA certificate
  does:
  - `GET /api/v1/key-statements` answers through any proxy, and on every box
    that served a self-signed certificate before Block 4 it carries that
    certificate, whose names are the box's host name, `.local` name and LAN
    addresses as they were then.
  - `/healthz` through a proxy whose upstream is HTTPS (the way Block 5 pushes
    a proxy on another host that is not in `MASSIMO_TRUSTED_PROXIES`) shows the
    box's own certificate's names, LAN addresses among them.
- Scenario: a stranger on the internet asks
  `https://<public name>/api/v1/key-statements` and reads the box's former
  LAN addresses and host name from the base64 certificate; with an HTTPS
  upstream, `GET /healthz` gives the current ones.
- Why nobody needs them there: the app follows statements only where the
  connection's certificate verifies under the CA they name
  (`SignedTexts.kt:152-188`), so only on a connection to the box itself;
  the page's `tls` over a proxy describes the proxy-to-box hop, not what the
  browser saw.
- Smallest fix: answer both as `/ca.crt` does for `behindProxy(r)`
  (`ca_api.go:56-58`): `key-statements` with an empty list, `/healthz`
  without `tls`. Add one test each with a forwarding header and from a trusted
  proxy's address.

**2. The stolen-key text promises that apps follow the new key; a phone that
holds only a learned key never does.**

- Where: `docs/server.md:111-117`; the probe's learned branch
  `app/android/app/src/main/kotlin/ch/metaworx/massimo/Prober.kt:344-356`
  reads no statement, and statements are read only where `p.ca` is pinned
  (`:324-331`); the box's own certificate is refused in the handshake for a
  learned key (`PinningTrustManager.judge`, `Prober.kt:609-615`).
- What is wrong: the text says the app follows "where it reaches the server at
  an address that shows the box's own certificate, such as the LAN address",
  and that otherwise it waits "until it has reached it at home".
  For a server of which the app holds only a learned key (added at a public
  address, by hand, by a link while away, finding 3), reaching it at home
  changes nothing: its signed answer fails under the learned (old) key and the
  row says to remove the server and add it again.
- Scenario: after `massimo store new-key` the admin follows the text, opens
  each phone's app on the LAN, and the phones that hold a learned key still
  refuse the server; the admin cannot tell which phones are which.
- Smallest fix: say in `docs/server.md` ("A stolen key", the app's bullet) and
  `docs/store.md` ("A new key") that a phone that added the server at its
  public address alone has to remove it and add it again, and how to tell
  (Server info shows no CA fingerprint for a learned key, `docs/app.md`).
  No code change; D37-A's rule (a learned key adds no acceptance, so follows
  no statement) stays.

### Later

**3. A link scanned away from home drops its CA and its home addresses.**

- Where: `internal/server/ui/connect.js:2617-2632` (`addLink`): a CA is pinned
  only where an address shows a certificate the phone does not trust whose CA
  is the link's `ca`; where only the public address answers, `fp` stays `""`,
  the server is saved with the answering address alone
  (`fp ? [...ours, ...link.addresses] : ours`), and the link's `ca` is used
  for nothing; `Proven.kt:217-242` (`learn`) then takes the CA key of the
  first signed answer without comparing it with the link's hash.
- Known as "left" in the plan (Block 10, still open: "the link's node id is
  enough and its `ca` is not checked"). Worse than recorded at the seam with
  Block 13: the link's LAN addresses are dropped too, and a learned key gets
  no box way (`Routes.kt:42-53` require `pin.ca`), so a QR code scanned away
  from home gives a server that at home is reached only by its public address
  or a configured proxy address, though the link carried everything for the
  box way; and the planted-key case (D40-C's reason) stays open for exactly
  the users who had the hash in hand.
- Scenario: the owner scans the QR code of System info on a phone on mobile
  data; at home the box's address is never used, and an earlier holder of a
  certificate for the public name could have planted its key at that first
  asking without the hash being looked at.
- Smallest fix (owner's decision, recommended A):
  A, keep the link's `ca` with the new record and refuse a learned key whose
  fingerprint differs from it (no new acceptance: it only narrows further);
  B, as A, and on a match also save the link's other addresses beside the
  public one (still no box way, D40-A unchanged);
  C, as B, and on a match pin the key as confirmed (`ca`), which gives the box
  way; this makes the link's word a confirmation, which D37-A and D40-B
  declined for the signed answer alone.

**4. IPv6 at home: the addresses the page offers and the peers the exchange
takes disagree.**

- Where: `internal/applink/applink.go:384-391` and `:428-433` (an IPv6-only
  box lists its global addresses as home addresses, and the announced
  `.local` name everywhere); `internal/server/handover_api.go:72-74`
  (`atHome` takes a peer only where it is private or link-local).
- Scenario: on an IPv6-only home network, or where "Open at home address"
  goes to a name (`MASSIMO_LAN_ADDRESSES` holds one) that resolves to the box's
  global IPv6 address, the browser connects from its own global address and
  every exchange is `handover_not_home`; the page then says "not through a
  proxy", which is not the cause (compare the NOTE's open finding on that
  text).
- Smallest fix: take as "home" also a peer inside the prefix of one of the
  box's own interfaces (`hostNetworks`, already read), or leave global IPv6
  addresses out of `Home` and document it.

**5. The home rule is defeated by a common HTTPS-upstream proxy, and the
documents name only TCP passthrough.**

- Where: `internal/server/handover_api.go:59-79`; `docs/api-v1.md:2219-2223`;
  `handover_api.go:63-67`.
- What is wrong: a terminating proxy on another host of the home network,
  not in `MASSIMO_TRUSTED_PROXIES`, that forwards to `https://<box LAN
  address>:<port>` and adds no forwarding header (nginx without
  `proxy_set_header`, which sends no SNI by default and sets `Host` to the
  upstream's address) gives the box a request from a private peer, without
  SNI, whose `Host` is a home address: `atHome` is true for every client of
  that proxy on the internet.
- Severity is low because the token is a 256-bit secret kept in the browser
  (the home rule is a second fence, not the first); but the documents describe
  only a forwarder "that passes the TCP connection through unread".
- Smallest fix: one sentence in `docs/api-v1.md` and `docs/reverse-proxy.md`:
  a proxy that ends TLS and adds no forwarding header is not told apart
  either; name the proxy in `MASSIMO_TRUSTED_PROXIES` or have it send
  `X-Forwarded-For`.

**6. `MASSIMO_LAN_ADDRESSES` and `MASSIMO_PROXY_LAN_ADDRESS` take public
addresses and names, which the documents say stop the start.**

- Where: `internal/applink/applink.go:225-236` (`parseHost` refuses only
  loopback, unspecified and IPv6 link-local addresses, and `localhost`);
  `docs/api-v1.md:1471` (`start_lan_address_bad`: "is no address of the home
  network"); the NOTE of Blocks 13 and 14 ("A value that is no address of the
  home network stops the start").
- Scenario: an admin puts the public name into `MASSIMO_LAN_ADDRESSES`; it is
  taken, "Open at home address" points at the public name, and the exchange's
  `Host` check accepts that name as home (the peer rule still holds).
- Smallest fix: change the words to what is checked ("is no host name or IP
  address of another computer"), or refuse a public IP literal; the app's own
  checks make a public value harmless, so the words are the cheaper fix.

### Notes

**7. The public page does not say that its session was moved.**
D52-A's NOTE argues that a relayed token is seen because "the user would be
signed out on the public page and see it"
("NOTE ServerTrust v1.4: D52-A, the handover moves the session, and announced LAN
addresses", folded into AP ServerTrust v1.5).
The page gets the generic `401 token_wrong` (`internal/server/auth.go:1613`)
and shows the sign-in card, as after any expiry: the user cannot tell a relay
from a time-out. Later: a code such as `session_moved` for a session ended by
an exchange, said by the page once.

**8. `POST /api/v1/login/handover/discard` has no bound.**
`internal/server/handover_api.go:129-139`: from home, without a sign-in, each
request is a store write (`UPDATE tokens … WHERE handover_hash = ?`), with no
lockout or rate limit. A LAN client can keep the store's one connection busy.
Low; the exchange's lockout could count discards of unknown tokens too, or a
per-address limit as the signed answer's.

**9. Another app can starve the in-app proxy's unproven slots.**
`RouteProxy.kt:63-71` closes the oldest connection that has not given the
password once eight wait: an app on the phone that opens connections in a loop
closes the WebView's own first `CONNECT` (which is always answered with
`407` before the password) before its retry. A denial of the home way only;
nothing is reached. Note for the phone checks.

**10. The process's proxy `Authenticator` has no negative test.**
`Dialer.kt:107-121` is the process-wide default `Authenticator`; its refusals
(another host, another realm, another port, a server's `401`) are tested
nowhere (`androidTest/RouteTest.kt` proves the positive path only). The rule
reads correct; a test pins it.

**11. A link-added server that squats a real node id blocks the real one.**
By design (D39-D, "Remove and a new Add"), but at the seam with Block 10: a
stranger's link with the real box's node id, accepted once, makes the real
box's own link answer "known, not changed" (`connect.js:2583-2591`), with no
hint that the saved entry's addresses are not the box's. Already documented
as the way on; recorded for Block 11's attacker review (now AP AppPages).

**12. In the app the name limit protects nothing, by design.**
`CaTrust.opens` and `PinningTrustManager.verifyHost` compare no name
(`CaTrust.kt:144-150`, `Prober.kt:637-643`), so a holder of `identity.key`
passes as the public name too inside the app (on the box way and on any
network). This is D2-D as decided and the stolen-key text says "pose as the
server to every app"; noted because the name limit is sometimes read as a
limit for the app as well (`docs/ca.md:16-36` is right about it).

## Done well

- One key file, HKDF with distinct labels for the CA and the signing key, the
  OPAQUE half checked at parse (`internal/store/identitykey.go:182-230`);
  the CA key signs statements over a labelled text that cannot read as a
  certificate's TBS.
- The signed answer: a signing certificate of its own, refused as a server
  certificate by the app; a nonce in one spelling; `origin` only for the
  server's own named origins, never an address by number, and only where the
  system vouched; `cert` compared with the app's own handshake; D38-B kept.
- Block 13's seams hold: the box way only for a pinned CA, probed by address
  before the public name is sent; the reverse proxy's way `publicOnly`, with
  nothing pinned widening it, in the probe, the asker and the WebView
  (`MainActivity.kt:931`); every way proven again before a page loads; home
  addresses that another saved server has are dropped (`ServerStore.kt:316-321`).
- The in-app proxy: one authority, one dial target, a per-process random realm
  and password, the password only to `127.0.0.1` and only while pointed, the
  loopback itself routed through the proxy, bounded heads and tunnels; tested
  on the emulator against a program on the loopback.
- D57-B: the offer comes from the box over the pinned route, binds to one
  address and node, and the saved address still has to prove the pinned CA by
  the signed answer: an offered address cannot redirect a server to anyone
  else.
- Block 14: the token in the session's row (every way a session ends covers
  it), one transaction for the exchange, every forwarding header and the
  box's own addresses refused, SNI against `Host`, the fragment read and
  removed before anything starts, the question before the exchange, another
  user's answer ended; the tests cover each refusal one by one.
- A new key: statements followed only to a certificate the last CA signed,
  bounded chain, the old key worthless after; the stolen-key text is plain
  about what the thief can still do.

## Not reviewed

- Block 12's restore rules (D47-B, D49-A, D50-A) scope by scope: read in
  `docs/store.md` only, not in the code; Block 12 had its own attacker review.
- Block 5's listener (first-byte split, the SNI choice, session resumption)
  and Block 6's proxy-certificate reading: taken from the plan's "As built"
  and spot-read, not traced.
- The name-limit encoding in `internal/certs/namelimit.go` beyond its constants
  and `LocalLimit`; the browsers' behaviour is Block 3's table.
- `ServerApi.kt`, `Sessions.kt`, `Codes.kt` (what the app sends where) beyond
  the paths named above; Block 11 (D4-B) is AP AppPages' now.
- The web page's TSX parts (`Handover.tsx`, `ServerSign.tsx`) beyond the link's
  click and its `noopener`.
- Nothing was run: no Go test, no Kotlin test, no emulator.
