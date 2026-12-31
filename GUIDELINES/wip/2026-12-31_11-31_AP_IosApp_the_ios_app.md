# AP IosApp v1.0: The iOS app

## TL;DR

Roadmap item 17, taken out of AP MobileApp's Block 9 (MobileApp.D242-A):
the web UI in a thin Swift shell for the iPhone, a client of a server first.
The trials of 2026-12-30 passed in the Simulator; the app is built on `feat/ios`.

- page: the bundled connect page and a server's own page in `WKWebView`
- bridge: the contract of `docs/app.md`, version 13, call by call as Android's
- trust: the server's certificate judged against its box's CA, at every connection
- kept login → Keychain behind Face ID or Touch ID; bound → Secure Enclave key
- project: `project.yml` → XcodeGen on the Mac → `project.pbxproj` committed
  (MobileApp.D245-C)
- lowest iOS 15 (MobileApp.D241-B); tested on iOS 26 alone
- first release: client only, no server in the app, no push
  (MobileApp.D243-A, D244-A)
- push relay: a plan of its own, later (MobileApp.D244-D)
- waits on the owner: Apple's programme, an iPhone, the licence exception's words

### Blocks

1. Shell: the project, the page, the CA at every connection, the bridge's base
2. Servers: the list, the probe, discovery, the adapter's own requests
3. Sign-in: the sign-in at a server, the session, the server's page
4. Kept login: the Keychain, Face ID or Touch ID, the revoke codes
5. Bound login: the Secure Enclave key, every request signed
6. Links: the link that adds a server, the remote address
7. CI: the macOS job, the project's drift guard
8. iPhone: the checks on a phone, the owner's signing
9. App Store: the licence exception, the listing, TestFlight, the review
10. Server in the app: the core while the app is open
11. Push, the app's side

## Discussion

### Where it comes from

AP MobileApp v2.5 held iOS as its Block 9, with its step 1 "tried first, on a Mac".
The owner asked for a session to build it on 2026-12-28
and gave `EXEC` for the trials on 2026-12-30.
This plan takes over that block's steps 2 to 6;
AP MobileApp keeps the Android app, the core and the bridge's contract,
and its Block 9 now points here.

### Decided by the owner

The decisions were asked under AP MobileApp's numbers and are cited so;
this plan's own numbers start at D1.

- **MobileApp.D240-A** (2026-12-30). The work goes to a branch of its own,
  `feat/ios`, off `main`: iOS has no release in the release plan.
- **MobileApp.D241-B** (2026-12-31). The lowest iOS is 15.
  Nothing here runs iOS 15: only iOS 26 is tested, and the documents say so.
- **MobileApp.D242-A** (2026-12-31). A plan of its own, this one.
- **MobileApp.D243-A** (2026-12-31). The client first;
  the server in the app is a later block (10).
- **MobileApp.D244-A** (2026-12-31). No push in the first release.
- **MobileApp.D244-D** (2026-12-31, by `PLAN++` on the recommendation).
  The relay that iOS push needs is a plan of its own, written when push is
  taken up; Block 11 here is the app's side and waits for it.
- **MobileApp.D245-C** (2026-12-31, the owner's proposal).
  `project.yml` is the source of the Xcode project;
  XcodeGen runs on the Mac alone, and the generated `project.pbxproj` is
  committed, so that CI and a reader build without the tool.

### Left open

Each is put to the owner when its block starts:

- the release that takes `feat/ios`, and so the fragment's line folder (Block 9);
- the wording of `app/ios/LICENSE-EXCEPTION.md`, a grant by the copyright holder:
  drafted, put to the owner, and no wording committed that the owner has not
  approved (Block 9);
- the app's name and bundle id on the App Store:
  `ch.metaworx.massimo` as Android's is assumed until then (Block 9);
- the Apple team id, which the link's association file needs:
  the owner's, known once the programme is joined (Block 6);
- an iPhone and the owner's signing for the checks no Simulator shows (Block 8).

### Not in this plan

- the Android app, the core's Go package, the bridge's contract:
  AP MobileApp; a call iOS cannot serve says so in `docs/app.md`;
- the relay for iOS push: a plan of its own (MobileApp.D244-D);
- the app's host and Apple's association file on it:
  AP ServerTrust's repository, another session's; Block 6 asks it;
- an iPad layout, a widget, a watch app, Mac Catalyst.

### Who runs it

One session, on the owner's Mac, which is touched on the owner's word alone:
everything under one build directory in the home folder,
no sudo, no package manager, no Apple account, no signing identity.
A Sonnet builder, an Opus reader before a push (the owner, 2026-12-10).
One pull request per block into `feat/ios`.

## Analysis

### What the trials showed

Run on 2026-12-30 in the Simulator (an iPhone 17, iOS 26.3, on an Intel Mac
without Metal), against a server built from the tree with the fake Cube,
at `https://127.0.0.1`, its certificate signed by the server's own CA.

- **The CA.** `WKWebView` takes the certificate for the page, its scripts,
  styles and images, `fetch`, XHR and the event stream.
  The server's certificate alone is judged:
  its signature over the to-be-signed part checked with the CA's public key,
  and its dates.
- **Every connection asks.**
  The web view's delegate is asked once for each new TLS connection,
  whatever the request, and WebKit keeps no earlier answer.
  On Android the app does not see the connections after the page's load;
  on iOS the adapter judges every one.
- **How to refuse.**
  Cancelling the challenge leaves an event stream without an `error` event;
  rejecting the protection space gives it at once.
  Default handling would let a certificate through that the system trusts,
  so it is no refusal for a server with a CA.
- **The bridge.** A `WKUserScript` at the document's start defines
  `window.massimo` before the page's own scripts;
  a `WKScriptMessageHandlerWithReply` answers a call.
  Its error is a string alone, so `code` and `params` travel in the reply's
  value and the script throws from them.
  A user script has no filter by origin:
  the script checks `location.origin`,
  and the handler the frame's security origin and that it is the main frame.
- **The signing key.** A P-256 key through `SecKey`,
  its public key as an SPKI in base64url, the signature ES256 in DER:
  the five cases of `internal/server/testdata/keyproof_vector.json` verify,
  and a signature made in Swift passes the server's own check.
  A key kept in the Keychain needs the keychain entitlement,
  which a signed app has.
- **The core.** Two builds of the XCFramework differ in the binaries and in
  `Info.plist`, as `docs/app.md` says.

Not shown: a real Secure Enclave (the Simulator reports one, the Mac has none);
an address on the LAN, a `.local` name and App Transport Security for them;
the local-network prompt; a redirect, the signed answer, a renewal;
any iOS below 26.3; a phone.

### The shape of the app

- **`app/ios/project.yml`** names one target, the app:
  its bundle id, the lowest iOS, the entitlements, `Info.plist`'s keys,
  the local package, the bundled `ui/` as a folder.
  **`app/ios/Massimo.xcodeproj/project.pbxproj`** is what XcodeGen makes of
  it, committed.
  `tools/app-ios/` holds the scripts that run on the Mac:
  the pinned XcodeGen built from its source, the generation,
  and the guard that generates anew and compares (the drift guard).
- **`app/ios/Package.swift`**, a local Swift package with all the code:
  a library of what needs no web view (the trust, the key proof, the store,
  the texts), tested by `swift test` on the Mac itself,
  and the adapter with the web view, tested in the Simulator.
  No dependency from outside: Apple's frameworks alone.
- **The bundled page.** `make ui` makes the bundle; the app's build copies
  `ui/` as Android's `makeUi` and `BundleUi` do,
  and a `WKURLSchemeHandler` serves it under a scheme of the app's own.
- **File by file as Android's.** Each Kotlin file of the adapter that is not
  Android's alone has a Swift file of the same name and task,
  so that a change of the contract is made twice in the same place.
  Android's alone: the add-on (`Addon*`, `CoreCalls`), `backOpen`,
  the multicast lock.
- **What iOS cannot serve.** `core.*` until Block 10, `push` until Block 11,
  `exit()`, `backOpen`: each answers as `docs/app.md` then says.

### Risks

- **The Mac** is one virtual machine: the Simulator boots in six minutes,
  and CI's macOS runners are scarce. The logic is tested without the Simulator
  where it can be.
- **Only iOS 26 is tested,** with 15 the lowest.
  An API newer than 15 is refused by the compiler; behaviour is not.
- **The drift guard is local** until Block 7 shows whether XcodeGen builds on
  an ordinary runner.
- **XcodeGen's output** is taken to be the same at two runs; Block 1 proves it
  before the guard relies on it.
- **Apple's review** may ask for what a web page in a shell lacks
  (guideline 4.2): discovery, the biometric login and the CA are the answer.
- **The AGPL and the App Store:** an additional permission by the copyright
  holder, the owner's to grant.

## Implementation Plan

Each block ends with what the contract asks of a change:
`make ui` before anything compiles Go;
the tests of what the block touches, at `nice -n 10`,
with `MASSIMO_ENV_FILE=/dev/null`;
on the Mac `swift test` for the library, a Simulator build of the app,
and the drift guard;
`GUIDELINES/shared/tools/check` before every push.
The whole suites are CI's.
Each new test is seen failing with its fix undone.
Nothing reaches a real Cube or a box: the fake Cube answers.
A phone is the owner's, used on the owner's word.
Each block brings its own lines of `docs/app.md` and `app/README.md`.
No builder or reviewer runs `./gradlew --stop`.
Every commit cites `AP IosApp v1.0, Block <n>`; a pull request per block.

### Block 1: Shell

1. `tools/app-ios/`: XcodeGen at a pinned version and checksum, built from
   its source into the Mac's build directory; `generate`, and the guard.
   Two generations compared, byte for byte.
2. `app/ios/project.yml`, the generated project, `Package.swift`,
   the app's entry, `Info.plist`'s keys, the entitlements.
3. The web view: the bundled connect page under the app's scheme;
   a server's page at its address.
4. The trust: the certificate judged against a CA's key at every challenge,
   refused by rejecting; that it refused is remembered for the page's message.
5. The bridge: the script at the document's start, the handler,
   the checks of origin and frame, errors with `code` and `params`,
   `version`, and each call not yet built answering so.
6. `app/README.md`, "The iOS app": the toolchain, building, testing.
   `docs/app.md`: what the trials showed, in its iOS lines and "The server's CA".

**Verification:**
`swift test`: the trust against a certificate made in the test
(right CA, wrong CA, a changed byte, outside its dates, the proof's
certificate never taken as a server's);
the app built for the Simulator from the committed project;
in the Simulator the connect page shown and a bridge call answered;
the guard clean.

### Block 2: Servers

1. The store of servers and settings (`ServerStore`, `AppSettings`).
2. The probe and the adapter's own requests through `URLSession` under the
   same trust (`Prober`, `ServerApi`, `CaTrust`, `Origins`):
   pinning, never less than before, the redirect, the signed answer,
   no question for a server with a CA.
3. Discovery by `NWBrowser`; the local-network text and `NSBonjourServices`;
   the `network` event by `NWPathMonitor`.
4. App Transport Security for an address on the LAN.
5. The calls of the list: `servers`, `save`, `remove`, `discover`, `probe`,
   `trust`, `settings`, `saveSettings`, `about`, `takeNode`.

**Verification:**
`swift test` over the store and the rules of the probe, against a local server
in the test; in the Simulator, a server found, added and listed.

### Block 3: Sign-in

1. `open`, `session`, `signOut`, `signOutAll`, `forget`, `forgetAll`,
   `signInStart`, `signInFinish`, `signInDrop`, `signInSecond`,
   `secondFactor`, `oneTimeCode`, `token`, `setToken`, `connect`.
2. The server's page with its session; the events the page gets.

**Verification:**
in the Simulator, against a server with the fake Cube:
a sign-in with a password, the page shown, the stream open, a sign-out.

### Block 4: Kept login

1. The kept key in the Keychain under an access control that asks for Face ID
   or Touch ID (`AppKey`, `LoginKey`, `LoginStore`, `Biometric`);
   `NSFaceIDUsageDescription`.
2. `keep`, `proofStart`, `proofFinish`, `proofSecond`, `login.status`,
   `login.keep`, `login.off`, `login.fingerprint`.
3. The sessions and the revoke codes
   (`Sessions`, `Revoker`, `KeysLeft`, `Gone`, `Codes`, `TakenCodes`).

**Verification:**
`swift test` over the stores; in the Simulator with its enrolled Face ID,
a login kept, the app started anew, the login used, and turned off.

### Block 5: Bound login

1. The signing key per kept login in the Secure Enclave, usable while the
   phone is unlocked, without a prompt (`BindKey`).
2. The header's proof (`KeyProof`, `LoginProofs`), `proof(resync)`,
   and the adapter's own requests carrying it.

**Verification:**
`swift test` reads the shared vector as the server's test does;
in the Simulator, a bound login's requests accepted by the server
and refused with the key removed.

### Block 6: Links

1. The link that adds a server, as a universal link on the app's host
   and by `readLink`, `followLink`, `takeLink`, `linkKey`, `appLink`.
2. `remoteOffer`, `remoteAnswer`.
3. The association file: asked of the session that holds the app's host,
   with the team id once the owner has it.

**Verification:**
`swift test` over the link's checks; in the Simulator the link opened by
`simctl openurl`.

### Block 7: CI

1. `.github/workflows/ci.yml`: a job on the macOS runner,
   `swift test` and `xcodebuild` for the Simulator, no signing,
   run only where `app/ios` or what it builds from changed,
   and counted as not run where no runner takes it, as the platform jobs are.
2. The drift guard in CI, on an ordinary runner if XcodeGen builds there.
3. `GUIDELINES/project/CI.md`.

**Verification:** `make actionlint`; the job seen green once, by a manual run.

### Block 8: iPhone

1. The owner: Apple's programme, a signing identity on the Mac, an iPhone.
2. The checks no Simulator shows: the Secure Enclave, Face ID, an address on
   the LAN and the local-network prompt, the app left and resumed,
   the phone locked.

**Verification:** the checks' list, run with the owner, its findings fixed.

### Block 9: App Store

1. `app/ios/LICENSE-EXCEPTION.md`, in the owner's approved words.
2. The listing's texts, the privacy answers, the screenshots.
3. The version from `app/version.json`; the fragment, Added,
   in the line folder of the release that takes `feat/ios`:

   ```
   - The iOS app (`app/ios`): the same page and bridge as Android's, with
     Bonjour discovery, the Keychain and Face ID or Touch ID (`docs/app.md`).
   ```

4. The owner: TestFlight, the review.

**Verification:** an archive built and accepted by TestFlight.

### Block 10: Server in the app

1. `make app-core-ios` made the same bytes at two builds
   (the property list's version, the archive members' times).
2. The XCFramework in the app; the core started while the app is open;
   the `core.*` calls that iOS can serve.

**Verification:** two builds compared in CI; in the Simulator the phone's own
server opened from its card.

### Block 11: Push, the app's side

Waits for the relay's plan (MobileApp.D244-D) and for AP MobileApp's Block 11.
The registration with Apple, the token posted to the server (`push`),
a received message shown.

**Verification:** set when the relay's plan is written.

## Proposed commit message

The plans' registration, a commit of its own:

```
chore(aps): +IosApp v1.0, +MobileApp v2.6
```

The blocks' commits:

1. `feat(app/ios): The iOS app's shell, with the page, the CA and the bridge`
2. `feat(app/ios): Servers are found, probed and listed`
3. `feat(app/ios): The sign-in at a server and its page`
4. `feat(app/ios): A login kept behind Face ID or Touch ID`
5. `feat(app/ios): A kept login is bound to the phone`
6. `feat(app/ios): The link that adds a server`
7. `ci(app/ios): The iOS app is built and tested on the macOS runner`
8. `fix(app/ios): The findings of the checks on an iPhone`
9. `feat(app/ios): The App Store's texts and the licence exception`
10. `feat(app/ios): The server runs in the app while it is open`
11. `feat(app/ios): Push notifications`

## Change History

- v1.0 (2026-12-31): the first revision, after the owner's `PLAN++` of
  2026-12-31, from AP MobileApp v2.5's Block 9 and the trials of 2026-12-30.
