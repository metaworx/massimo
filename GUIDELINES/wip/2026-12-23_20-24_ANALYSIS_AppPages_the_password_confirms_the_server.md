# ANALYSIS AppPages: the password confirms the server

For [AP AppPages v2.2](2026-12-12_00-15_AP_AppPages_app_pages_on_shared_parts.md),
Block 31: ServerTrust's Block 11, under ServerTrust.D4-B and ServerTrust.D16-A.
The design, with an attacker's review worked in; no code of it is written.
Page files are as this plan has them, server files as `main` has them.
`ui/` is `internal/server/ui/`,
`kt/` is `app/android/app/src/main/kotlin/ch/metaworx/massimo/`.
Written on D55-A, D56-A and D57-A, decided in section 11.

## 1. TL;DR

- Where Add shows a fingerprint sheet today, the app asks name and password.
- Every `login/start` of a server with a CA answers a check value too,
  which the app checks against the CA key of its own handshake.
- Only then it pins, saves and sends OPAQUE's third message (KE3), over the pin.
- Once the password has opened the answer, a bad check ends it: nothing saved.
- Where no check can be made, the app compares a link or a fingerprint.

## 2. Today: from Add to the first sign-in

| Step | What happens | Where |
|---|---|---|
| Add | the typed text becomes addresses, or is read as a link | `ui/src/connect/add.ts:157-165`, `addresses.ts:37` |
| Probe | the first that answers, or shows an untrusted certificate, is taken | `add.ts:38-48` |
| Trust | an untrusted certificate shows the fingerprint sheet | `add.ts:69-70`, `trust.ts` |
| Save | saved with `ask: "start"`; `trust` pins what the sheet showed | `add.ts:134-139`; `kt/ServerStore.kt:425` |
| Link | a CA matching the link's `ca` is pinned with no question; else as Add | `link.ts:93-106` |
| Tap, sign-in | the server's page loads, asks the password and runs OPAQUE | `open.ts:34-45`; `kt/Bridge.kt:963-1003`; `ui/src/signin/Card.tsx`, `ui/login.js:734-761` |

So a server that is not the user's reads the password on the page it sent.
The app's own page asks a password only at Store login, for a saved server,
over its pin (`ui/src/connect/password.ts`; `kt/Bridge.kt:631-646`).

## 3. The exchange on the server

`POST /api/v1/login/start`, every answer of a server with a CA:
`login`, `ke2`, `ksf`, `v1`, `expires_at` as today, and `node_id`, `check`.

```
check = HMAC-SHA-256(ClientMAC,
        "massimo server check v1\n" node_id "\n" ca_key "\n")
```

- `ClientMAC` is the KE3 the server expects, which it holds from KE2 on
  (`internal/store/opaque.go`, `OpaqueStart.mac`).
  The client has the same bytes once the password opens KE2.
- `node_id` and `ca_key` are the server's own, nothing of the request;
  `ca_key` is written as in the signed answer (`internal/certs/proof.go:73-76`).
- `check` is sent as base64url without padding, 43 characters.
  The format is fixed once released.
- A server with a CA is one whose store holds its keys.
- No new route, no purpose, no change to `login/finish` or the limits.
  The start counts one attempt, and the finish clears it, as today
  (`internal/server/opaque_api.go:298-341`).
- **A guesser learns no more.**
  KE2 alone already says whether a guessed password was right (`docs/api-v1.md`,
  "The sign-in by OPAQUE"), and `check` says the same.
- **For the cryptography's review:**
  a MAC keyed with the expected `ClientMAC` leaves the server before the client
  has proven anything; it rests on HMAC not giving its key away.

The same answer elsewhere:

- `purpose: "proof"` gains the two fields; its finish is unchanged.
- An unknown user and a password of the old kind have a fake record,
  which has a `ClientMAC` too: the fields look alike and name nobody,
  and KE2 does not open in the app.
- An older app and the web page read the fields they know by name
  (`kt/ServerApi.kt:316`, `ui/login.js:737-744`).
- A server with no CA sends neither field.

`internal/store` needs a method that computes `check`;
`Store.CAKey()` exists.
The files: `docs/api-v1.md`, `LoginStarted` in `docs/api-v1-openapi.yaml`,
`ui/src/api.d.ts`.

**The other option (D55-C):**
a separate exchange, `purpose: "check"` and `POST /api/v1/login/check`,
with a proof made from KE3 and a value keyed from the session key,
then a second sign-in: two argon2 runs, two counted attempts, more routes.
KE3 must not leave the app there either.
**OPAQUE's context**, ServerTrust's variant, is not to be had:
the vendored client takes no `context` (names read in `ui/vendor/opaque.js`).

## 4. The app's calls

For the connect page alone (`connectCalls`, `kt/Origins.kt`).

| Call | Arguments | Answer | Refuses |
|---|---|---|---|
| `signInStart` | `url`, `user`, `ke1`, the node announced or linked, the link's `ca` | `handle`, `ke2`, `ksf` | not `https://`; a redirect; neither case below; a leaf outside its dates; no users; locked out; a sign-in running |
| `signInFinish` | `handle`, `ke3`, name, the link's addresses | the saved server, and `user` or the pending step | a handle unknown or past its minute; `check_failed`; `other_server` |
| `signInDrop` | `handle` | nothing | nothing |
| `signInSecond` | `id`, `url`, `pending`, `code` | `user`, or a further step | as `proofSecond`, and plain HTTP altogether |

**A box CA in the handshake:**

- The first connection accepts an unknown certificate,
  but the handshake fails where `CaTrust.boxCa` (`kt/CaTrust.kt:184`) finds no
  box CA that signed the leaf, as in `LeafRecorder` (`kt/Proven.kt:162`).
- With a link's `ca`, it fails for any other CA key, before the name is sent.
- `check` is compared with that handshake's CA key,
  read only once the answer has come.
- KE3 goes over a pin of that CA.

**A public certificate, at a link's address:**

- Only where `linkKey` proved the link's key at this very address.
  `Proven.linked` keeps by node and fingerprint alone,
  so the address is kept with it.
- `login/start`, `/healthz`, `login/finish` and the drop all go through
  `ServerApi.exchange` with `Pin(ca, node)`:
  the signed answer first, then only the certificate it vouched for
  (behind a proxy any system one of that name, see the limits).
- `check` is compared with that key.

Then, in both:

1. The page opens KE2 and hands KE3 over; Kotlin compares `check`.
2. The check's `node_id` must match the link's node pattern, never empty,
   the node announced or linked, and `/healthz` over the pin.
   A node the list has already is left as it is.
3. The app saves the server with the CA key pinned, in one step,
   as `saveLinked` does for a key (`kt/ServerStore.kt:500`),
   and the leaf's fingerprint only where the box CA signed the leaf.
4. KE3 goes to `login/finish`, for the same `login`, over the pin alone.

Kotlin compares, so no call lets the page name a key to be pinned.
`signInDrop` runs on a refused check, `other_server`, a listed node and Cancel:
64 zero bytes as KE3 where the start was made, nothing secret,
and the server frees the address for a retry.

## 5. The sign-in after it

The app keeps the session as `setToken` does (`Sessions.replace`, then `look`);
the connect page never sees it.
The page then calls `open`, and the server's page takes the session by `token`
(`kt/Opening.kt`: a session held opens at once).

| What `login/finish` answers | What the app does |
|---|---|
| A session | keeps the login if the switch is on (`keep`), opens the server |
| A step for a code | asks it in the same sheet (`shared/second.tsx`), `signInSecond` |
| A factor to set up, or a one-time code asked | says so, opens the server's page, which asks the password again |
| A refusal | the server stays saved and pinned; says it; its page signs in |

The form has the switch of the server card (`Card.tsx:379`),
which no longer shows.

## 6. What a user sees

| Way into Add | What happens |
|---|---|
| By address, the found list, a redirect, a box CA | the form; a redirect names both addresses |
| By address, a certificate with no box CA | the comparison below |
| A link whose `ca` a box CA or `linkKey` proves at an address | the form, over such addresses alone, whatever its others show |
| A link without `ca` | refused |
| A link's address where neither proves it, a number with a public certificate included | refused (`connect.link.caOther` for another CA key) |
| A link with no address that answers | did not answer |

**A link never reaches Add.**
Today `link.ts:102` hands a link none of whose addresses is its server to Add,
and `link.ts:106-108` saves one whose `ca` no key was asked for.
The form for a matching link is settled by ServerTrust's plan, at the link:
"Block 11 is what stops the password from reaching it".

**Links without `ca`.**
A server names none only without a CA: `massimo link` where `tls/ca.crt` is not
in the data directory (`cmd/massimo/link.go:105-110`),
the app-link call where it has no certificate of its own CA.
A server that has run `serve` with its store has one (`internal/serve/tls.go`,
`boxSource`).
No released version makes links (the tags and `maint` lines hold no
`internal/applink`), so hardly an honest one is lost.

**The comparison (D56-A).**
It stands where no check can be made:
no box CA, no users, KE2 not opening, `ksf` above the ceiling,
or the user choosing "I sign in another way".
The user pastes the server's link or its fingerprint, or types the fingerprint.
Only that text answers it.
The sheet never shows what the server presented, not after a mismatch either,
so there is nothing to copy.
A scanned code or an opened link is an ordinary link add with its own question,
never the answer to an open comparison.
On a match the server is pinned and saved, and its own page signs in.
There is no Trust button.

**On a link** the link itself is the comparison.
"I sign in another way", and no users, save the server pinned as the link says,
after the sentence below.
After a KE2 that did not open, a link add offers only a retry and Cancel,
and for that node or CA key "I sign in another way" is not offered again in the
same run.

**Once KE2 has opened**, a check that is missing,
refused or wrong has one outcome: do not go on, nothing saved, a retry.
No comparison is offered.

Before the check has passed, the page shows no server text and no server params,
only fixed texts by known code.
The announced name is not proven, so the texts say the address.

| Case | Text |
|---|---|
| Title of the form | Sign in to check the server |
| Above the form | The app has not checked the server at {address} yet. Your own server can prove itself with your password, which is not sent. |
| Fields, buttons | Name · Password · Keep the login by fingerprint · Sign in · I sign in another way · Cancel |
| Under way | Checking the server… |
| KE2 does not open | Wrong name or password, or the server at {address} is not yours. The app cannot tell which. Nothing was saved. |
| `check_failed` | Do not go on. The server at {address} did not prove that the certificate it shows is its own. Someone may be in between. Nothing was saved. |
| `other_server` | This is another server than the one you picked. Nothing was saved. |
| Comparison | Paste your server's link, or the fingerprint that `massimo tls show` prints on it. |
| Another way, on a link | Only the link says this server is yours. Do not enter a password or code on its page unless you made the link yourself. |
| A link without `ca`, or not proven | This link does not show which server is yours. Nothing was added. |
| `ksf` above the ceiling | The server asks for more work than the app does at a first contact. Nothing was saved. |
| It does not match | That is not what the server at {address} shows. It was not added. |
| No users | This server says it has no users yet. If you have signed in to this server before, this is not it. |
| Leaf outside its dates | today's `err_cert_dates` |
| Locked out, a sign-in running | Too many attempts: try again later. |
| Not reached, any other | The server at {address} did not answer. Try again. |
| Sign-in failed after the check | The server is added and checked, but the sign-in failed. Sign in on its page. |
| A factor to set up | The server is added. Set up your second factor on its page. |

**The stretching parameters** come from a server not yet proven.
The server's own ceiling (`internal/store/password.go:44-46`) takes 7.5 s,
today's values 75 ms (measured in the review).
At a first contact the page refuses more than `m=65536,t=4,p=4`,
drops the sign-in, says so and goes to the comparison.

**Plain HTTP, for a new server (D57-A):**
only where the user typed `http://`, and after a question.
Never from the found list,
and never as a step down of an address typed without a scheme.
A plain address that redirects to `https://` is followed only to the same host,
unless the user typed `http://`.
Saved servers are unchanged.
In the found list an announcement without TLS never replaces one with TLS of
the same node; its row has the badge "http" too,
and its Add says how to add it: "The server at {address} answers only without
encryption. To add it all the same, type its address with http:// in front."
The badge "http" of the server list (amber) stands where the address found is
plain, and where no address answers and every saved one is plain;
its tooltip says that the connection is not private.

## 7. Who does not get the form

| Who | What they get |
|---|---|
| Provider or API key only, a one-time code | "I sign in another way": the comparison |
| A password of the old kind | "Wrong name or password…", then by Add the comparison; the password is never sent |
| A server without users | the comparison, with its text |
| A public certificate, by Add | no form: the authority vouches, and the server's page takes the password, as today |
| A learned key (ServerTrust.D37-A) | only saved servers: no change |
| A server older than the CA | the comparison, with the certificate's fingerprint |

A server with a public certificate still takes the password on its own page.

No released version shows a CA (none holds `internal/certs/ca.go`);
without `check` the next one's servers would end every form in "do not go on".

## 8. The attacker

| Who | What they get | What stops them |
|---|---|---|
| A stranger in the LAN with a box CA of their own | name, KE1; one password guess per attempt | KE2 does not open |
| The same with no box CA | the comparison | it cannot match the user's link or fingerprint |
| The same, announcing without TLS | today: the server is added | D57-A |
| A relay with a certificate of its own, passing everything on | name, KE1, KE2, `check` for the real CA | `check` does not fit its key; KE3 is not sent to it |
| An impostor with a stolen public name | added with no question, its page asks | nothing in this block |
| A malicious server the user really adds | name, one guess per attempt | OPAQUE; the `ksf` ceiling |
| A stranger's link with a real node id and their own box CA | the form | KE2 does not open; "I sign in another way", with its sentence, still adds it |
| The same without `ca`, or with a public certificate and no proof | nothing | refused |

**The announcement without TLS.**
One with the real node id replaces the honest entry of the found list with an
`http://` address (`ui/src/connect/found.ts`, `onFound`; `addresses.ts`,
`serviceURL`); `add.ts` takes the answer with no question,
and that server's page asks the password over plain HTTP.
Hence D57.

**Falling back.**
A relay can make any check fail, and cannot make one pass.

**Offline guessing.**
Before the server is proven the app sends the name and KE1,
which holds the password only blinded.
An impostor can answer with a record and a `check` made for one guessed
password, and passes if the guess is right:
one online guess per attempt the user makes.
A weak password is the risk.

**Limits.**

- Any other Massimo box on which the user has the same password can confirm its
  own CA, under any name and node id.
- A thief with a copy of the store and the key file passes on a new phone,
  where the user sets the old password again.
- Whoever shares the password, or read it from a page, can make a passing
  server (ServerTrust's second condition).
- Whoever holds a valid certificate for the server's public name can relay a
  server behind a proxy, vouched for by name: they do get KE3, and so a session.
  Today their page gets the password itself.
- A server's own page can copy the form and its "not sent".
- Servers with a public certificate are left out,
  so a phishing domain's page still gets the password.

In `docs/`, the stolen key's limit goes to `store.md` and `server.md`,
the others to `app.md`, "The server's CA".

## 9. Tests

| Layer | Test | What it proves |
|---|---|---|
| Go | `check` against a vector, shared with Kotlin | the derivation |
| Go | the same record on a server with another CA: another value | ServerTrust's first point |
| Go | a relay with its own CA, or one that changes the value, never holds KE3, and no token exists | ServerTrust's second point |
| Go | unknown user and old kind: same shape; no CA: neither field; `purpose: "proof"` still ends in a proof | no names told, nothing else changed |
| Kotlin, JVM | wrong, missing, other CA, other node, a listed node: nothing saved, no KE3 sent | the order of section 4 |
| Kotlin, JVM | no box CA, or another than the link's: nothing sent; the real chain with a wrong key: no byte sent; KE3 only over the pin | where things go |
| Emulator on CI | real server: add, sign in, second factor; a relay with its own CA refused | the whole way, ServerTrust's third point |
| UI, `fake_bridge.js`, four cases | each text; no server text or fingerprint shown; no comparison after KE2 opened; the link rows, none reaching Add; `http://` only as typed | what the user sees |

**Measured in the reviews**, with the vendored client in node against the
server's own store and routes, and in a TLS test:

- KE3 is exactly the client's MAC, which the server holds before KE3 comes;
  OPAQUE's session key is equal on both sides.
- With the two fields on a scratch copy, KE2 opens and `check` fits,
  with no purpose and with `proof`; an unknown user's has the same shape;
  the existing sign-in, second-step and proof tests pass.
- The real chain with a wrong key: the trust manager saw the real CA,
  the handshake failed, and no byte was sent.

## 10. The order of the commits

The server's half; the app's calls with their Kotlin tests;
the form with the links' rules; the comparison.
Plain HTTP for a new server stands alone.

## 11. For the owner

### Where this departs from ServerTrust's text

- No separate exchange: the check comes beside KE2 with every start,
  and the app holds back the KE3 that would open a session.
  "An exchange that opens no session" would not have been enough:
  a relay writes the request, and a KE3 sent to it opens one.
- The value is keyed from `ClientMAC`, not from the session key.
- A link without `ca`, or with one not proven, is refused and never reaches Add.
- An impostor is stopped only where it lets the form show (D56, D57).

### New calls, fields and texts, for the go

The two fields and the label of section 3;
the four calls of section 4 and the codes `check_failed`, `other_server`,
within contract 12 while it is unreleased; the rules and texts of section 6.

### Decisions

The owner's, of 2026-12-23, with the go for the calls, fields and texts above.

- **D55-A.**
  One exchange, the server's half in 0.19:
  one password run and one counted attempt,
  and no server ever shows a CA it cannot be checked by.
  Not taken: the server's half with the app's in 0.20 (B),
  ServerTrust's separate exchange (C, section 3).
- **D56-A.**
  Where the check cannot run, or KE2 does not open,
  the app compares the server's link or fingerprint, pasted or typed,
  and shows nothing to copy; there is no Trust button.
  A link add is its own comparison: "I sign in another way" adds it,
  with its sentence, unless KE2 did not open for it in this run.
  A user without link or fingerprint cannot add the server until they get one.
  Not taken: today's comparison by eye with Trust and a warning (B),
  only a retry and Cancel (C).
- **D57-A, with a badge.**
  A new server over plain HTTP is added only where the user typed `http://`,
  after a question; an old plain server is no longer added from the found list.
  A server reached over plain HTTP has the amber badge "http" in the server
  list, in place of "not private".
  Not taken: a question each time (B), as today (C).

## Not verified

- That OPAQUE blinds KE1 (section 8) is from RFC 9807, not read in the code.
- That every address of the form sends the CA certificate; the probe does too.
- That `shared/second.tsx` can be drawn in the connect page's sheet.
