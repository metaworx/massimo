# AP MobileApp v2.7: the Android and iOS apps

## TL;DR

Roadmap items 16 and 17: the web UI in a thin native shell for Android and iOS,
a client of a server or a server itself.
v2.7 plans the owner's decisions of 2027-01-01 and 01-02 on the server on the
phone.

- on `main`: the Android client, the add-on "Massimo Server", F-Droid
  repositories of our own
- the phone's server: TLS at the loopback too, its CA handed to the app (D216-C)
- owner made → login stored at once
- card: on every page of the list → Add server until activated, Settings,
  a "Server" tab (D215-A)
- new: delete the server's data (D218-A), a new CA (D219-C)
- CA renewal with the same key (D219-A): built already
- next: the phone checks; F-Droid's own (5), Play (6), push (11), iOS (9)

### Blocks

1. Core: `app/core` bound by gomobile, the Makefile targets, a test
   (done)
2. Connect: the connect page and the bridge contract (done)
3. Shell: the Android app in client mode (done)
4. Release: the CI job, reproducibility, signing, the version file (done)
5. F-Droid: the recipe, the submission, our signature;
   the owner's developer verification
6. Play: the listing, Data safety, the signing key, the closed test
7. Local: the server on the phone, as the add-on app "Massimo Server"
   (done)
8. Login: the login by fingerprint (done)
9. iOS: the Swift shell, the same bridge, the App Store (item 17)
10. Documents: the README's section on the apps, `docs/app.md` complete
11. Push: UnifiedPush and the embedded FCM distributor
12. Polish: the findings of the first phone test (done)
13. Check: the findings of the login's check (done)
14. Second check: the sign-in card, Forget all, the keys left valid (done)
15. List and card: a tap asks the fingerprint (done)
16. Sessions and keys: this device's key, sessions signed out later (done)
17. One prompt and the lockout: one wrapping key (done)
18. Emulator: an instrumented suite and its CI job (done)
19. The list: ☰, Exit, a server's settings in sections, Store login (done)
20. The menu and the cards: the server's ☰, the copies (done)
21. The sessions: held with the process, the revoke codes (done)
22. Sessions bound to the phone: every request signed (done)
23. Our own F-Droid repository: the numbered releases, on the project's site (done)
24. The rolling F-Droid repository: nightly, with devel as unstable (done)
25. The CA of the phone's server: the add-on tells the app its key
26. TLS at the loopback: https, pinned unasked, no plain HTTP
27. The owner's login stored as the owner is made
28. The card's places: Add server, Settings, the tab "Server"
29. Delete the server's data
30. A new certificate authority

## Discussion

### Where it comes from

The owner's words for item 16: run as a stand-alone service,
or connected to an existing Massimo; published on F-Droid and on Google Play;
item 17: the same for iOS, on the App Store.
Added on 2026-11-08 and 2026-11-09: run the full service locally or connect to
an existing one; a server's local or remote address by the network the phone is on;
several servers; biometric login; push notifications on certain events.
On 2026-12-10: an F-Droid repository of our own,
as Total Commander's and Thunderbird's are.
On 2026-12-17: iOS will be done.

The facts outside the repository, each with the date it was read,
are in the analysis beside this plan,
`2026-11-09_00-10_ANALYSIS_MobileApp_modes_stack_stores.md`
(F-Droid's policy and reproducible builds, Android developer verification,
Google Play's and Apple's requirements, gomobile, the platforms, UnifiedPush).
Blocks 5, 6, 7, 9 and 11 rest on it (D184-A).

### What v2.0 replaced

v1.7 had 5,678 lines, four fifths of them the history of built blocks.
v2.0 keeps what binds the blocks still to run,
every block's number and heading,
and a line for every decision that code, tests or documents cite.
The reasoning, the findings F1 to F57, each "As built" and the old Change History
are in git:

```bash
GUIDELINES/shared/tools/plans.sh show MobileApp v1.7
```

How the built app behaves is `docs/app.md`'s, not this plan's.

### Decided with v2.7

The owner's, on 2027-01-01 and 2027-01-02.

- **D213-A.** The two Google Play services fixes are backported to the 0.17
  line.
  Done: #1227, merged and merged up.
- **D214-C.** The emulator rig turns the captive-portal check off, so that its
  Wi-Fi needs no internet validation.
  Done: #1236 into the 0.19 line, merged up.
- **D215-A.** The card "Run the server on this phone" appears only on the
  "Add server" page while the phone's server is not activated, on the Settings
  page, and as a tab of its own, "Server", beside Connection, Login and Info in
  the server's settings in the server list (Block 28).
- **D216-C.** The phone's server speaks TLS from the start, at the loopback
  too.
  The app's entry for it is `https://` and the app pins the phone's own CA
  unasked, getting it from the add-on and not over the network.
  Creating the owner can then store the login by fingerprint at once.
  "Other devices may connect" only opens the server to the network.
  There is no switch to turn TLS off, its code is removed, not commented out,
  and there are no existing installs to migrate (Blocks 25 to 27).
- **D217-B.** The app's pull-to-refresh is off while anything Back closes is
  open.
  Under way on `maint/0.21` by another builder; no block here.
- **D218-A.** A guarded button in the app deletes the phone server's data,
  only while the server is off, behind a confirmation that names what is lost:
  users, settings, history, the certificate authority (Block 29).
- **D219-A.** The CA's certificate is renewed by itself before it expires,
  with the same key, so that other phones keep trusting it.
  The server does this already (the Analysis); no block.
- **D219-C.** A button "New certificate authority" in the server's tab, for a
  compromised key: a new key and a new server certificate; the phone's own app
  pins it unasked; a confirmation says that every other device must add the
  server again; a switch "Also sign out everyone", on by default, ends all
  sessions (Block 30).

### Decided with v2.5

- **D212-A** (2026-12-28). On 0.17 to 0.19, an interface that joins after the
  first is announced at the next two-minute round; 0.20 and `main` announce it
  at once.
  Nothing is ported.
  Not taken: porting that into `maint/0.17` and merging it up (B).
  The retry itself, for a server started before its network is up, is on every
  line: #917 went into `maint/0.17` and is merged upward.

### Decided with v2.3

- **D211-D** (2026-12-25). The phone's own server is never offered for adding on
  its own phone: "On this network" leaves it out, and its link or its address
  typed there leads to "This phone" at the loopback.
  Other devices add it as any server.
  An entry under its LAN address made the card's button try the loopback,
  which is refused, as a server known with a CA is not saved over plain HTTP.
  Not taken: the button opening the saved entry (A), a second entry at the
  loopback (B), leaving it (C), an entry that is there by itself (E).
  D211-A was taken beside it the same day.
- **D211-A** (2026-12-25). The card's button also opens an entry of the phone's
  own server saved under its LAN address, as `v0.20.0-alpha.1` allowed: it
  makes no second entry and keeps the sign-in, and a server known with a CA is
  still never reached over plain HTTP.

### Decided with v2.1

The owner's words for Block 7, on 2026-12-21: a setting for a permanent mode,
the service running in the background all the time,
or serving only while the app is active,
disconnecting just before it goes to sleep;
and the service optional, so that the app can still be used as a client alone.
So the server on the phone has three modes, `off` (the default),
`foreground` ("While the app is open") and `permanent` ("Always"),
with two switches: other devices may connect, and start when the phone starts.
On the same day, for Block 1: the core gets a CI job of its own, "App core",
and Blocks 1 and 7 land in 0.20 only.

- **D202-B** (2026-12-18). The "current major" of D176-E is the newest stable
  release's.
- **D203-B** (2026-12-18). The store's texts stay in
  `app/android/fastlane/metadata/android/`, with no `fastlane/` at the root.
- **D204-J** (2026-12-23). The server is an app of its own, "Massimo Server",
  an add-on the app drives over a link that both sides check by signature;
  the app carries no core and none of the server's permissions.
  The add-on is released for `arm64-v8a` alone, signed with the app's key,
  with the app's version, on the releases and in both F-Droid repositories.
  Not taken: the core inside the app (for arm64 alone, one APK for each ABI,
  or every ABI in one), a 32-bit APK on the release page alone,
  placeholder libraries.
- **D205-C** (2026-12-22). The app makes the first owner of the phone's server
  by a direct store call, as `massimo user add` does; without an owner the server
  runs in no mode, so it is never open.
  It replaces Block 7's `auth.keep_open` steps (FirstOwner.D18-A, which stays for
  a box).
  Not taken: kept open until a first owner is made (A), the first owner made over
  the server's own page (B).
- **D206-C** (2026-12-22). "Forgot the password" in the app sets a new one for any
  user, as `massimo user passwd` does, and can turn that user's second factor off.
  The app asks for no screen lock first, and says in plain words that whoever
  holds the unlocked phone can do this.
  Not taken: no way back in (A); the key file in the backups and a restart,
  so that a restore brings the users back (B).
- **D207-A** (2026-12-24). The phone's server makes a new certificate under the
  same authority where the phone has an address on the LAN that the certificate
  lacks; an app pins the authority and asks nothing.
  Not taken: leaving it, with browsers warning (B).
- **D208-A** (2026-12-24). A running server looks for such an address every 30 s.
  Not taken: the hourly certificate check (B), Android's event for a changed
  network (C), at the next start alone (D).
- **D209-A** (2026-12-25), replaced by D210-D the same day: 0.20 with the add-on,
  AP Apartments in 0.21.
- **D210-D** (2026-12-25). The owner's release plan:
  0.20 takes AP AppPages, Block 1 and the add-on (Block 7);
  0.21 the Cube programmes and settings, the setpoint history and all Cubes on
  one page; AP Apartments 0.22.
  0.20 is frozen once Blocks 1 and 7 are on `main`.
  First answered as the add-on in 0.21 (D210-A), which the owner corrected the
  same night: 0.20 was meant.
  Not taken: the add-on with no release named (B), D209-A (C).

### Decided with v2.0

The owner's, on 2026-12-17, but where a date is given.

- **D170-C.** Our own F-Droid repository comes now, in the alpha,
  as a block of its own (Block 23), before Block 5 and not tied to it.
  Not taken: ready for the first beta (A); after Block 5 and the first stable
  release (B); in place of Block 5 (D); not at all (E).
- **D171-A.** It is a directory of the project's site, `fdroid/`,
  its index carried as a release asset as the apt repository's is.
  Not taken: a repository of its own on Pages (B), raw files in git (C),
  another host (D).
- **D172-A.** Its index is signed by a key of its own,
  which the owner makes and keeps in two places, in the `signing` environment,
  its certificate committed.
  Not taken: the app's key (B), a hardware module (C).
- **D173-E.** Two repositories, as apt has numbered and rolling suites:
  the main one holds the numbered releases, the newest stable one suggested
  and rc, beta and alpha as unstable updates (Block 23);
  a rolling one, later, holds the nightly app, the nightly build suggested and
  devel as its unstable updates (Block 24).
  Until then D173-A holds, which is the main one alone.
  Not taken: a second repository for pre-releases at once (B);
  every release suggested (C);
  beta in the main one and alpha with devel in another (D),
  which would need devel signed with the release key,
  since F-Droid's app takes no update of another signer.
- **D174** goes into D173-E: the nightly is in the rolling repository,
  not in the main one.
- **D175-A.** No client is asked to list the repository yet;
  once it has carried a few releases, a pull request to NeoStore adds it.
- **D176-E.** The main repository keeps the owner's choice of versions:
  the newest version of every minor of the current major,
  and the newest version of every earlier major;
  with two additions:
  a pre-release older than the newest stable release is left out,
  since F-Droid marks as unstable only what is above the suggested version,
  and would offer such a one as stable;
  and the script fails above a size, 200 MB to begin with,
  for a person to decide what goes.
  Not taken: three versions (A) or ten (B), with which a phone with an old Android
  finds nothing once as many newer ones are out;
  all, in an archive beside the repository (C), which grows with every release;
  the owner's rule as worded (D).
- **D177-A.** This revision, Major, in the same file.
  Not taken: retiring the plan for several new ones (B), iOS split off now (C),
  a Minor revision that prunes (D), leaving it (E).
- **D178-A.** D162 to D169 and D185 to D199, taken in runs since v1.7
  and carried out at once, come from their merged pull requests and the NOTE
  of the phone runs.
- **D179-A.** One line for each decision that is cited;
  more for what binds an open block and for D147 to D161.
- **D180-A** every block keeps its number and its heading;
  **D181-A** v2.0 is read before it is committed;
  **D182-A** now, without waiting for another phone check;
  **D183-A** iOS stays Block 9, and whether it gets a plan of its own is asked
  when it starts;
  **D184-A** the analysis stays beside the plan.
- **D200-A.** The main repository's address is
  `https://massimo.metaworx.ch/fdroid/repo`, for good;
  the rolling one's is `https://massimo.metaworx.ch/fdroid/rolling/repo`.
  Not taken: `/fdroid/release/stable/repo` (B), a name that would not fit what
  it holds, and that no user could reach by typing the host alone.
- **D201-A.** Block 23 ships on `maint/0.18` and is merged up,
  since a release runs the workflow of its own commit:
  from `main` alone the repository would stay empty until 0.19's first alpha.
  Not taken: `main` (B).

### Why the script chooses the versions (D176-E)

Android installs no older version over a newer one,
so an old version serves a new install alone;
F-Droid's app offers a phone the newest version its Android can run,
so one too old for the newest app still finds the last that fits.
F-Droid's own setting only counts versions (`archive_older`),
so our script chooses them.
An APK has 1.7 MB today; Block 7 puts the Go core into it, and a major 0 has
no limit of its minors but 99, which is what the size limit is for.

### The register of decisions

A line for each decision that something outside this plan cites,
with the rule as it holds today.
The next free number is D280;
D220 to D279 are set aside for two other sessions.
Another plan's decision has that plan's name before it.

#### The app and its stores

- **D10-A** the toolchain lives in WSL, nothing needs Windows, as `app/README.md`
  cites it; the plan's own D10-B, the phone test's findings, became Block 12.
- **D88-A** `compileSdk` 37, `targetSdk` 36, `minSdk` 26; Dependabot's Gradle
  group split into libraries and build tools (wrapper, AGP).
- **D120-A** the manifest removes androidx.emoji2's `EmojiCompatInitializer`: no
  font provider of Google Play services; `ManifestTest` holds it.
- **D121-A** no binder call of discovery on the main thread: `Discovery` makes
  its NSD calls on one worker behind `Lan`.
- **D129-A** the cover (fingerprint wall) is kept when dark mode, language or
  font size remakes the screen; one rule, `hides()`.

Not cited, see v1.7: D1, D2, D7, D8, D9.

#### The bridge and the connect page

- **D62-A** the sign-in card shows the server's name and full address, with an ⓘ
  for its id and certificate fingerprint, from the bridge (version 5).
- **D65-A** the key the phone keeps is tagged "this device's key" on its My
  profile row, by the bridge's key id, however the session was made.
- **D73-A** a server's page opens the app's own page for the server's settings and
  for the app's; it neither reads nor saves them.
- **D82-A** a page's API call unanswered after about 20 s fails as "no answer"
  and its button stops spinning (`apiRequest`, shared code).
- **D108-A** Show in My profile goes through a tap's reachability check; a
  server page failing to load returns to the list, marked not reachable.
- **D109-A** a tap on a server's row stays immediate, opening where the last
  probe found it; a main frame failing to load returns to the list (D108-A).
- **D128-A** the bridge's listener is added once per WebView for every origin,
  never removed (replaces D124-A); `Origins.caller` still gates callers.
- **D164-C** where another node answers at a saved address, the row says so and
  a tap only says it; Connection takes it on once its new id is typed
  (`takeNode`), which drops the old server's CA.
- **D187-A** Back asks the page over the bridge (`backOpen`, event `back`),
  which says ahead whether anything is open; **D188-A** AP AppPages built it.
- **D193-A** the version row always copies; the list's is the same shared part.

Not cited, see v1.7: D4, D6, D32, D39, D124.

#### Release and CI

- **D12-A** version in committed `app/version.json`: `changelog.sh cut` writes
  `version`, `make release` `versionCode`; Guidelines holds it to the changelog.
- **D13-B** the builds that carry the app are the version tags and the nightly
  build (D18-A).
- **D14-A** `build.yml` builds the app unsigned; "Sign the Android app" signs it
  in `signing`, beside `sign`, under the one approval.
- **D15-D** APK and AAB join the release's `SHA256SUMS`, signed as
  `SHA256SUMS.sig` (a nightly's by the rolling key); signed files are attested.
- **D16-A** PKCS#12 keystores as base64 secrets (`massimo` APK, `upload` AAB,
  `rolling` nightly); certificates in `app/android/signing/`; no secret, no app.
- **D17-A** the job Android app runs as LAN's does: What to test's answer `app`
  and the Tested record's `app=`.
- **D18-A** only the nightly carries a rolling APK,
  `ch.metaworx.massimo.nightly`, beside the release's; no devel build, no Play.
- **D19-A** the nightly APK is signed inside `rolling` before its one publish; a
  fault there warns and the build goes out without the APK.
- **D21-A** `versionCode` `MMmmPPbbbb`: major at most 20, minor and patch 99,
  commits since the first tag 9999; `make release` checks it against the tag.

Not cited, see v1.7: D3, D20, D28, D29, D59.

#### The login by fingerprint and the kept key

- **D34-B** one kept login per server, bound to its id, `node`, pinned
  fingerprint and the user, used at whichever address answers with the `node`.
- **D35-A** a key admitting the screen lock (Android 11+) survives a new
  fingerprint, a biometric-only one (8 to 10) does not; lock off voids all.
- **D36-A** replaced by AP ServerTrust's D26-A and D27-A: no key is made or sent
  over any `http://` address, the private ranges included.
- **D42-A** "Enable login by fingerprint" is on the first-owner form too.
- **D56-A** Forget all asks first (AP AppPages), then revokes each key at its
  server as Turn off does; the fingerprint only where no session is held.
- **D63-A** one wrapping key of the app seals every kept login, so Forget all
  asks once (Block 17); D34-B and D47-A stand.
- **D72-B** a server asked at each return asks each time it is opened from the
  list, whether the app was hidden or not.
- **D74-A** a tap where a login is kept asks the fingerprint, PIN allowed; a
  cancel opens the sign-in card. The row's ⋯ offers the other ways (AP AppPages).
- **D125-A** the return's prompt is asked once the activity is resumed and its
  window focused (`ReturnAsk`); no re-ask on error 10.
- **D162-A** Store login answered `403 password_needed` asks for the password,
  makes its proof in the page and sends the request again once; Cancel keeps
  nothing and says so.
- **D167-A** a bound key the server refused gets no Renew; Turn off and Store
  login do that work.

Not cited, see v1.7: D11, D22, D23, D24, D25, D30, D33, D37, D47, D101.

#### Sessions, Turn off and the revoke codes

- **D31-A** a session names the key that made it (`tokens.parent_id`); revoking
  a key ends its sessions; a new session by a key ends its earlier one.
- **D46-A** the list marks where the app holds a session, checked at each probe;
  Sign out is per server and of all, the latter asked first (AP AppPages).
- **D57-A** a key that could not be revoked stays noted as id and user, no
  secret; the next session there revokes it; the settings name it.
- **D58-A** Remove with a kept login turns it off first.
- **D64-A** the server does not count a token it issued and that has ended
  (revoked, logged out, expired) toward the address lockout.
- **D67-A** My profile reads its list only once the sign-in's revoke of a key
  left is done; a key that sign-in revoked is not marked, and a toast names it.
- **D68-A** a `401` for a request sent before the page's current sign-in does
  not open the card (read resent, write fails); a replaced session signs out.
- **D69-A** Remove signs the app's session out before it forgets it.
- **D70-A** a session forgotten while its server is down is recorded beside
  `unrevoked` and signed out at the next contact.
- **D80-B** `DELETE /api/v1/me/token` revokes the bearer, session or key (a
  key's sessions with it), audited `token.revoke`; `POST /api/v1/logout` stays.
- **D86-A** `DELETE …/tokens/{id}` answers `409` for the settings file's
  `MASSIMO_API_TOKEN`; `GET …/tokens` marks it `from_settings`.
- **D89-A** `DELETE /api/v1/users/{name}` answers `409` for the user that holds
  the settings file's `MASSIMO_API_TOKEN`.
- **D100-A** the app drops a session without a logout where the server ended it
  itself: a new session from its key, or a key revoked with its sessions.
- **D102-A** each server keeps user and id of the held session, no secret; at
  start one no longer held moves to `unended`, ended at the next sign-in.
- **D103-A** the F44 toast showed as it should; its emulator case and UI case
  stay as a guard.
- **D105-A** while a server does not answer, "signed in as …" turns grey and the
  settings say Sign out ends the session once it answers (D112-A).
- **D106-A** only the password routes answer a cancelled request as "too many
  password checks"; elsewhere the audit says the client went away.
- **D112-A** a revoke code (SHA-256 of a label and the secret) ends a dropped
  token: `POST /api/v1/tokens/revoke`, no token, always `204`.
- **D116-A** every code of a removed server is dropped 90 days after the Remove
  at the latest, a session's after 30 days.
- **D117-A** a removed server's codes follow its node: posted wherever a listed
  server answers with that node; re-adding the node takes them back.
- **D126-A** no code post revokes a session whose sign-out runs in this process
  until its logout has answered (`Leaving`).
- **D127-A** a replaced session's logout runs with the replacement, before the
  check (`Sessions.replace`); a failed logout leaves the note in `unended`.
- **D130-A** no check revokes a session left whose code is marked leaving
  (`KeysLeft` shares the process's `Leaving`).
- **D131-A** the check of a replaced session sends no revoke; it answers what
  the last check of the session held now found.
- **D132-A** a refused or failed check forgets or clears only while its token is
  still held.
- **D133-A** `look` answers a user only while the token is held; the `Refused`
  and `Failed` catches write nothing once the list's Exit came.
- **D134-A** nothing is sent after the list's Exit, even by a run begun before
  it (`ServerApi.send`, `Prober.one`, Revoker, `Codes.postGone`).
- **D135-A** a key from Store login whose undo fails other than with `404` is
  noted as left with its revoke code, Exit or not.
- **D136-A** a fingerprint sign-in answered after Exit leaves its session
  unrecorded, bounded by D31-A, Turn off, Forget all, Remove; no code.
- **D137-A** Turn off after its key's own revoke was refused notes the key as
  left, marked `refused`; the next sign-in there asks about it (D142-A).
- **D139-A** a refused key is marked on the note everywhere; its extra words
  were withdrawn as too complicated.
- **D141-A** after a `403` on the key's own revoke the app sends the key's
  revoke code at once; with no answer it says it revokes at the next contact.
- **D142-A** a refused key is said once: at the moment only what happened; at
  the next sign-in one question, Revoke or Keep; Remove one line (D140 in it).
- **D143-A** the question names who gave the new secret, when and from which
  address, read from the audit by the user's own key list (a server half).
- **D145-A** a note whose code the server took is asked about only where the
  list shows the key took a new secret and still lives; else revoked by id.
- **D189-A** a store failure that is the client's own cancellation is logged at
  debug; a deadline or a real failure stays an error.
- **D190-B** a session label over 64 bytes is cut at a space, ending in "...";
  the app's page labels its password, OPAQUE and one-time-code sign-ins;
  **D195-A** its provider sign-in too.

Not cited, see v1.7: D110, D113, D140, D144, D146.

#### The list, the menus and the cards

- **D43-A** "Open at start", one server at most, on for the first added;
  it opens an `https://` address only (AP ServerTrust, Block 1).
- **D44-A** no header while signed out; the version at the card's foot and first
  in its ☰.
- **D45-A** the sign-in row reads "Sign in with: Name | API key" (Name became
  Password, D55-A) and "Select server" stands apart.
- **D49** the sign-in row starts with a fingerprint button where a login is
  kept, which logs in at once; Password stays the pane chosen.
- **D51-B** a server's certificate shows as facts in its settings, no dialog:
  the Info section's since D163-A, with the CA's fingerprint and name limit.
- **D53-A** an app-wide Appearance applies to the list and to every server's page
  set to "as the system"; it is on the Settings page now (AP AppPages).
- **D54-C** "Select server …" is in the sign-in card's ☰, and in the app a
  Cancel button left of "Sign in" returns to the list.
- **D55-A** the sign-in row says "Password" in place of "Name".
- **D66-A** key ids are shown at any time: a server's settings show the kept
  login's key id, and each My profile row shows its id.
- **D84-A** a password's eye in the shared field, behind the server setting
  `auth.password_reveal`, on by default; a browser's own eye stays hidden.
- **D90-A** one ☰ in the header: the version row, Sign out of all, Forget all,
  Exit; Servers, Add server and Settings are page links (AP AppPages).
- **D91-A** Exit ends the app as a swipe from the recents does: sessions in
  memory dropped, nothing sent, `finishAndRemoveTask`; Android only.
- **D92-A** the cards take the page's full width, up to the 1100 px of a
  server's page.
- **D93-A** Back in a panel with changes asks once: discard the changes, or
  stay.
- **D94-A** in a server's settings Save and Cancel are off while the form holds
  what is stored; the panel closes by Back or a labelled ✕.
- **D95-A** servers sort by the name shown, in the phone's collation, case and
  accents ignored, numbers by value; a manual order is a later plan.
- **D96-A** no "…" on an entry that only opens a page or a panel (Select server,
  This server's settings, App settings); Add server… kept it.
- **D98-A** the new password's repetition is outlined in red while it is not
  empty and differs from the first, with "The two passwords differ" under it.
- **D104-A** a request's failure under My profile also shows in the page's
  toast; the message line keeps it after the toast goes.
- **D107-A** the trailing space a password manager's autofill leaves after the
  user name is trimmed on every sign-in path, the server too.
- **D111-A** a server's settings in sections, Connection, Login and Info (D163-A);
  Save and Cancel are Connection's alone; Remove is in the row's ⋯ (AP AppPages).
- **D115-D** every copy shows its word through `showBubble`: above the control,
  at the window's foot where the tap closes a menu; D97-A's toast is gone.
- **D118-A** Submit says that the new password and its repetition differ under
  the repetition alone; an empty repetition is said on the form's line (D123-A).
- **D163-A** a server's settings have Info in place of Certificate: the server's
  version and node id, then the certificate's facts.
- **D185-A** a tap with about 8 dp or more of finger travel stays a scroll,
  Android's own limit.
- **D191-A**, **D192-B** while the eye shows a new password its repetition is
  hidden and not required; AP AppPages built it.
- **D194-D** `massimo tls show` is drawn as code that copies itself, in every
  language.

Not cited, see v1.7: D26, D38, D40, D41, D48, D50, D52, D60, D61, D97, D99, D119, D123.

#### Sessions bound to the phone, decided

- **D147-E** The phone makes an EC key pair in the Keystore per kept login,
  never exported, no prompt; its public key goes to the server once, when the
  phone's API key is made. Per 30-s window the phone signs the window; every
  request in it carries that signature, or is refused. A session made by a bound
  key is bound to the same key; no address list, no rebind.
- **D148-C** the login with the phone's key, `POST /api/v1/login/key`, needs
  nothing more than the window's signature every request carries under D147-E.
- **D149-A** the fingerprint at a start is as today: `ask` decides per server,
  `start` the default. The signing key asks no prompt, since one that did would
  ask every 30 s. The words of the three choices say what each guards: the
  binding a copy, the fingerprint the phone in another's hand.
- **D150-F** a missing or wrong signature on a bound key or its session is
  `401 token_wrong`, as an ended token is, counted toward no lockout; so is a
  key or session used from an address outside a list the user set
  (`403 key_address_refused` is gone). The key's row under My profile and the
  Warn line show the last refused use; a disabled user's or role's `403` stays.
- **D151-D** ES256 (ECDSA P-256, SHA-256) over
  `"massimo key proof v1\n" ‖ purpose ‖ "\n" ‖ window ‖ "\n" ‖ key id`, purpose
  `request` or `make`; signature in DER, public key an SPKI; header
  `X-Massimo-Key-Proof` (narrowed by D161-C: no time in the text, the make proof
  in the body as `bind_proof`).
- **D152-C** the phone's time goes in the header beside the signature; the
  server checks the signature against its own clock alone, windows cur-2 to cur,
  tolerance 30 s (15 s before D161-C). `401 clock_off` names the offset when the
  sent time is more than 30 s off, before the token is read, counted toward no
  lockout. Within its window a signature is taken again, by design.
- **D153-C** where the Keystore no longer gives the signing key (screen lock
  turned off on every version, a new fingerprint on Android 8 to 10) the app
  turns the login off as Turn off does, its key ended by its revoke code
  (D112-A); the user signs in by password and keeps the login anew, bound. A new
  fingerprint from Android 11 leaves both keys.
- **D155-C** a login kept before binding asks the password once, at its first
  use at a server that can bind (`/healthz` feature `key_proof`); then the app
  keeps a new, bound login and revokes the old key. A server older than Block 22
  keeps the login as today and the app says it cannot bind it.
- **D156-C** a bound key holds no list, no manage-users switch and no new
  secret: `PUT …/tokens/{id}` refuses `allowed_from` and `manages_users`,
  `POST …/tokens/{id}/rekey` answers `409 key_bound`, `POST …/tokens` refuses
  `bind_key` beside either (`400 key_bind_list`). The phone renews its key by
  keeping the login anew.
- **D160-A** on a `401` at Turn off (a key refused at a list, a login kept
  before binding) the app also sends the key's revoke code at once; the server
  answers `204` to every code, so the key stays noted and is asked about at the
  next sign-in (D137-A, D142-A). The words at the moment do not change.
- **D161-C** the phone signs the window of the server's time, estimated from
  each answer's `Date`; the signed text has no time (changing D151-D); header
  `t=`, `d=`, `w=`, `s=`. Tolerance 30 s, windows cur-2 to cur, a signature
  lives at most 90 s; on `401 clock_off` the app reads the server's time by
  `GET /healthz` and retries once; the make proof travels in the body.
- **D165-A** once a login is kept bound, the app makes a session from the new key
  and signs the password's session out: every session at a server that binds is
  one of its key.
- **D166-A** where that trade failed, the password's session is held and noted as
  owed; the next opening asks the prompt once; Cancel or a second failure opens
  the page and ends nothing.
- **D168-A** any other session beside a login kept bound is owed the same trade;
  a key that can make no session waives it.
- **D169-C** a fingerprint login ends every other session the app holds or has
  noted at that server, any user's; other devices' sessions stay.

Not cited, see v1.7: D114, D138, D154, D157, D158, D159.

#### Tests and the emulator

- **D71-A** each fix comes with a test at the level that holds it; an emulator
  suite (WebView, bridge, fingerprint simulated) runs locally and in CI.
- **D122-A** the emulator suite pins `system-images;android-34;default;x86_64`,
  revision 4, without Google Play services, locally and in CI.
- **D186-A** the NOTE of the phone runs rode with the next pull request (#689).
- **D196-A** the phone checks run on `tools/app-phone/rig.sh`, its directory
  outside every worktree, its processes without the checkout's `.env`.
- **D197-B** CI's job `emulator` runs three legs by test class
  (`tools/app-emulator/legs.txt`) behind one result;
  **D198-B** the legs are not rebalanced, a new class goes into the shortest;
  **D199-A** that split was one pull request.

Not cited, see v1.7: D5, D83, D85, D87.

#### Left to other plans

- **D75** the expiry of API keys (an idle limit and an optional end date, an
  integration's key always under the limit): taken over by AP KeyLife.
- **D76-A** "New secret" on a key's row (id and label kept, secret shown once,
  the key's sessions ended but the caller's): taken over by AP KeyLife.
- **D81-A** a key is never shown again, the store keeps only its hash and the
  re-key is the way back: taken over by AP KeyLife.

Not cited, see v1.7: D27, D77, D78, D79.

### Left open

To do, each with its place:

- the phone checks of Blocks 25 to 30, which need a phone (each block names
  them);
- D219-C's new CA does not cure a stolen `identity.key`, from which passwords'
  records, sealed secrets and the signing key derive; on a phone only a new
  server does (Block 29): the owner's to weigh once Block 30 is read;
- whether F-Droid's buildserver makes the same APK, and has platform 37: Block 5;
- `targetSdk 37`, which opts the app into Android 17's behaviour:
  a step of its own with a phone check (D88-A).
  AP ServerTrust's Block 13 found on the emulator that a build targeting 37 without
  the permission `ACCESS_LOCAL_NETWORK` could not connect to an address of its own
  network, and one targeting 36 could (its sub-agent's report, not checked);
- CI does not check `gradle-wrapper.jar` against Gradle's published sums,
  only the distribution's: offered at D88-A's gate and not taken; with Block 5;
- the emulator job's time limits, 32 minutes for its step and 45 for the job,
  come down after two weeks of the three legs' times, about 2026-12-26:
  the session "SteadyTests" holds it
  (Q6 of the second analysis of the emulator job's runtime, on `main`);
- the phone checks of Blocks 1 and 7, which no phone has run:
  an hour with the screen off under "Always", the Cube held (if it is lost,
  whether to take a CPU wake lock is the owner's);
  the start with the phone, and after an update of the add-on;
  another device by the link and in a browser, at a new Wi-Fi address too;
  what Android calls the Wi-Fi and the mobile network (D207-A);
  a file picker under "While the app is open"; `logcat -b crash` for seccomp;
- the phone check of D211-A, which no phone has run: the own server added by its
  Wi-Fi address on `v0.20.0-alpha.1`, the app updated to `alpha.2`, Wi-Fi off,
  and the card's button opens it with the sign-in kept;
- the phone checks of the repositories: the link and the QR code,
  an update of a phone installed from GitHub, NeoStore and Droid-ify (Block 23),
  and the rolling repository (Block 24);
- the privacy page's new paragraphs and the add-on's store texts are read by the
  owner before a release carries them;
- whether a devel app at every push stays worth its minutes: about 2027-01-03.

Not checked, since the phone rig cannot set it up, or skipped by agreement:
a bound session used from another network (Block 22's step 2),
the screen lock turned off and on again (its step 8),
and Show in My profile with the server just stopped (Block 19's step 9).
F53's cause, Back leaving the app, was read from the code and not traced;
its cure is AP AppPages' Block 3, whose phone check is that plan's.

Known limits, left as they are:

- on a phone, a restore of users and sign-in is refused, since the core hands the
  server no restart and puts no key file into backups (`docs/app.md`, "Limits");
  D206-C is the way back in (Block 7);
- every app on the phone reaches `127.0.0.1:8099` and may try the login (Block 7);
- discovery does not move an entry of the phone's own server, held at
  `127.0.0.1:8099`, to the address it finds while another server answers on that
  port (read by the review of #974, not tried);
- where reading a renewed certificate fails once, the old one may be served until
  a restart (D208-A);
- x86 and x86_64 are outside the seccomp work (Block 1);
- `login.keep`'s undo is lost where the activity is made anew during its prompt,
  and its new key stays valid, recorded nowhere;
  androidx.biometric may cancel a second prompt started while the first closes,
  that key then left, not stuck (Block 14);
- a used stream ticket that an EventSource sends again counts toward the lockout,
  outside D64-A; `making`, a keep making the app key,
  is cleared only by its prompt's answer (Block 17);
- `Bridge.keep` reads the session on the main thread;
  `POST /api/v1/update` behind a running look could pass its 75 s limit (Block 16);
- disabling the user that holds the settings file's key, an end date that passes,
  or another role leave the key live but take the owner's rights from it,
  and the file then recovers no owner until that is undone (D89-A);
- the WebView fetches its fonts from Google Play services' provider at every start,
  and a death of that process in the first seconds can still end the app,
  rarely (D120-A); the emulator suite runs without it (D122-A);
- a load given up for another (`ERR_ABORTED`) has no reliable emulator case;
- the caller is not checked before a message is parsed, and a message has no size
  cap (D128-A's hardening, not taken);
- D129-A's path on Android 8.0 and 8.1 is fixed by reading, the emulator running
  API 34 alone;
- a session without a code, held from before D112-A and never checked since,
  is never marked as leaving (D130-A);
  a replacement after the check's held step still lets the list and each revoke go
  with the old token (D131-A);
- no test for D133-A's one lock over two reads, nor for `look`'s two tests of Exit
  (D134-A): neither has a seam.

Dropped from v1.7's list: what is done since
(a version tag's signing, seen on v0.18.0-alpha.3, whose APK carries the committed
certificate and whose attestation job passed;
the phone checks of Blocks 19 to 21 and of the fixes; the second Back;
the sprite's two marks; the UI tests' clock);
the connect page's cosmetic points (the toast over the settings' foot,
Forget all's two lines, ⓘ's fingerprint),
whose places AP AppPages and AP UiCleanup have drawn anew since;
the emulator cases of Blocks 15 to 17 each seen failing once with its fix undone;
and the owner's own server's audit after D101-A's Forget all.

### Not in this plan

- the trust of a server, its CA, the link that adds a server and its code:
  AP ServerTrust; signing a device in by such a code: a roadmap item of its own;
- the connect page's parts: AP AppPages;
  the rest of that page in TSX: the roadmap's item 22;
- an APNs relay for iOS push, and iOS push in the first iOS release:
  decided when Block 9 starts;
- a proof per request over its method and URL (DPoP, RFC 9449, or RFC 9421);
  Block 22's key pair would serve it;
- a browser's session bound by a WebCrypto key (D154-A);
- a manual order of the server list (D95-A);
- showing the user manual in the app (D37-A);
- saving a file the page offers, as a backup's download: the app says it cannot;
- the Cubes of every signed-in server in the Cube choice (the owner, 2026-11-18):
  the adapter would fetch each server's Cubes;
- the Windows installer's firewall rule for a Public network (D27-A):
  opened on request, from the interface, behind a UAC prompt (the owner, 2026-11-18);
  for the roadmap's "Small ones";
- widgets, a wear app, Android Auto; notifications by e-mail or webhook.

### Who runs it

One pull request per block, a session for each or the session "Android app";
a Sonnet builder, an Opus reader before the push, CI the test (the owner, 2026-12-10).

- **Blocks 1 and 7** are merged, into `main` and `maint/0.20`: #905, #907,
  and #974 for D211.
- **Blocks 25 to 30** go into `main`, which builds 0.22.
  The order: 25, then 26, then 27.
  28 touches other files and runs beside 25 to 27.
  29 follows 28, and 30 follows 26, 28 and 29,
  since 29 and 30 both add a method at the end of the link's interface and a
  control to the card.
  So 27 and 29 may run beside each other; each merges `main` before its pull
  request.
- **Blocks 5 and 6** wait on the owner's accounts; 5 uses Block 23's texts.
- **Block 11** after 7, or before it without the core's own notifications.
- **Block 9** on a Mac: the owner's is touched only on the owner's word.
- **Block 10** is spread over the others.

## Analysis

### What the app is

One page of our own, `connect.html`, bundled in the app from the same `ui/`
sources the server embeds, and the server's page itself,
loaded from the server the user chose or, with Block 7, from the one on the phone,
Massimo Server's.
The adapter is native, small, and does what a page cannot.
The two talk through one object, `window.massimo`,
whose contract is `docs/app.md`, at version 14 on `main` (AP Apartments),
within whose 13 Block 7 added `core.*`:
every call a Promise over the platform's message channel,
the adapter checking each message's origin,
so that the connect page gets the server list and a server's page only what is its own.

Every call and event of the client is there and built for Android.
Two groups are not on `main`:

| What the adapter does | Calls and events | Block |
|---|---|---|
| the server on the phone | `core.*`, the event `core` | 7 |
| push to this phone | `push.*`, the event `notification` | 11 |

### What other plans changed under this one

- **AP ServerTrust** (0.19, on `main`).
  A server has a CA of its own from one key file, `identity.key`, and the app
  trusts that CA's key at every address (its D1-A, D2-D);
  the server's port always speaks TLS, loopback and trusted proxies excepted
  (D8-B); the app sends nothing by itself over plain HTTP;
  a public address vouches for itself by a signed answer;
  a link adds a server.
  For Blocks 7 and 9 that replaces v1.7's rule of a certificate pinned at first use.
- **AP AppPages** (0.20, on `main` since #902): `connect.js` is gone, the connect
  page is typed modules in `ui/src/connect/`, and the old card of the server on
  the phone moved with it; its contract version is 13.
- **AP AppPages** (0.19, on `main`).
  The connect page takes the server page's shared parts where it has a twin
  (`connect-parts.js`), and Back is told over the bridge what is open.
  Gradle makes that bundle at every build, so **building the app needs Go 1.26 or
  newer and, at the first build, the network for the esbuild module**
  (`tools/uibundle/go.mod`, `app/README.md`).
  v1.7's "F-Droid's first recipe is then Gradle alone" is wrong since.

### The core (for Block 1)

`app/core` is a Go package in the root module (it imports `internal/serve`,
which a module of its own could not),
bound by `gomobile bind` (golang.org/x/mobile, BSD-3-Clause; the analysis,
section 2):

- `Start(dataDir, listen, optionsJSON string) error`:
  opens the store in `dataDir`, starts the server on `listen`
  (`127.0.0.1:8099` by default, so that an open server is reachable by the page
  alone; plain HTTP, which the server's port still speaks on loopback),
  no proxy and no announcement unless the options ask;
- `Stop()`, `Status() string` (JSON: running, the address, the Cubes, the version);
- an `Events` interface the adapter implements: `OnStatus(json)` and
  `OnNotification(json)`, the latter the server's local deliverer.

Bound types stay within gomobile's: strings, ints, bools,
an interface of such methods; no slices but `[]byte`, no maps;
a panic across the boundary ends the process,
so every entry point recovers and returns an error.
`go.mod` keeps `golang.org/x/mobile` through a `tool` directive,
since the bound package does not import it but `gomobile bind` needs it in the graph.
The Makefile targets: `app-core-android` (`-target android -androidapi 26`,
the `.aar` into `app/android/core/`, gitignored),
`app-core-ios` (`-target ios,iossimulator`, the XCFramework into
`app/ios/Frameworks/`), both with `-trimpath`, `-buildvcs=false` and
`-ldflags=-buildid=` for reproducibility,
both needing the NDK or Xcode, which the targets check for and name,
and both depending on `ui`, since the server embeds the web UI's bundle.
A test, `app/core/core_test.go`, starts the core over a temporary directory
against the fake Cube's greeting, reads `/healthz`, stops it: plain `go test`.

### The server on the phone, and push (for Blocks 7 and 11)

**The server on the phone** (D204-J to D208-A).
Massimo Server holds the core and three choices of its own: the mode, `lan`, `boot`.
`foreground` runs the core while the app is in front;
`permanent` runs it in `CoreService`, a foreground service of type
`connectedDevice` (no six-hour limit, may start from `BOOT_COMPLETED`;
its prerequisite met by `CHANGE_WIFI_MULTICAST_STATE`)
with a notification and a Wi-Fi lock.
The system's list of apps spared from battery saving is opened,
not the direct dialog, which Play restricts.
With `lan` off the server listens on the loopback alone;
on, it speaks TLS with the phone's own CA (AP ServerTrust), announces itself,
and another phone adds it by its link.
The core's data is in the add-on's `noBackupFilesDir`, `identity.key` with it,
so a lost phone loses the server unless a backup target holds a copy.
"The phone is the server now: the Cube accepts one client" is said in words.
Android's rules with their sources are the analysis, section 2.

**Push.**
`org.unifiedpush.android:connector` in both flavours,
the `embedded_fcm_distributor` in `play` only (a Firebase project and its
`google-services.json` in the `play` source set, kept out of `foss`);
the endpoint and keys posted to the server through the bridge
(`POST /api/v1/me/push`, which renews by `replaces`);
a received message rendered from the app's strings per kind into a notification
channel, a tap opening the server's page;
the core's `OnNotification`, which arrives in the add-on's process,
so either the add-on posts it or the link carries it to the app (Block 11's gate).

### The phone's server: TLS, its CA, its data (for Blocks 25 to 30)

- **TLS at the loopback works already.**
  The server's port speaks TLS and plain HTTP on every listen address, told by
  the first byte (`internal/serve/port.go`),
  and the box's certificate is made at every start
  (`internal/serve/tls.go`, `boxSource`), with `localhost`, `127.0.0.1` and
  `::1` among its names (`internal/certs/selfsigned.go`, `namesWith`), which the
  CA's name limit permits (`namelimit.go`).
  What says `http://` is the core's `localURL` (`app/core/core.go`),
  `CoreController`'s status, `Addresses.phoneServer` and what rests on it, and
  the page's `add.ts` and `core.ts`.
  Plain HTTP at the loopback is still answered
  (`internal/server/plain.go`, `plainAllowed`).
- **The lifetimes.**
  The server certificate lasts 825 days and is made again 30 days before its
  end; the CA certificate lasts ten years and is made again, with the same key,
  subject and key id, once less than 825 days are left
  (`internal/certs/ca.go`, `boxCA.ensure`), at a start and hourly
  (`serve.go`, `certs.Watch`).
  That is D219-A, tested in `box_test.go`.
  A browser that installed the CA certificate installs the new one; the app
  pins the key.
- **The app has no way to get the CA from the add-on.**
  `core.status()` has no such field and `app/core` no such call.
  The app pins a CA key (`Server.ca`, `ServerStore.savePinned`),
  and never replaces one it holds.
- **The owner is made in the store alone** (`app/core/owner.go`), with no
  session; Store login needs a session and an `https://` address
  (`Bridge.kt`, `keep`).
  The sign-in that confirms a new server saves it pinned and signs in at once
  (`SignIn.kt`; `signin.tsx`, `follow`).
- **The CA key derives from `identity.key`** (`store.DeriveCAKey`).
  The one "new key" there is (`store/newkey.go`) replaces the key file and
  removes every password, which D219-C does not ask.
- **Ending all sessions** is one store step, `EndAllSessions`
  (`internal/store/invalidate.go`); `app/core` has no call for it.
  API keys stay.
- **The data** are the add-on's `noBackupFilesDir/core` (store, `identity.key`,
  `tls/`, the marks, the backup target on the phone) and
  `filesDir/core_settings.json`.
  Android's `clearApplicationUserData` would also revoke the add-on's
  permissions and cut the link, so Block 29 deletes the files itself.
- **The card** is one section of `connect.html` that `renderPages` does not
  hide, so it shows under every page of the list
  (`pages.ts`, `core.ts`, `corecard.tsx`).
  A server's tabs are listed in `settings.ts` and `connection.tsx`.

### The release, as it is (for Blocks 5, 6, 23 and 24)

- A release is cut with `make release <flavour>` on the line's branch;
  CI tests the tag, `build.yml` builds every file without a secret and attests it,
  and `release.yml` signs and publishes, in the environment `signing`
  for a version tag and in `signing-rolling` for `devel` and `nightly`.
  Called by `ci.yml`, `release.yml` is the one of the tag's own commit.
- The app's version is the tag's: `app/version.json`, its `versionCode`
  `MMmmPPbbbb` (D21-A, `packaging/app-version.sh`), which rises from alpha to
  stable within a version and from version to version.
  F-Droid's update check reads the file at the tag.
- `foss` and `play` are `ch.metaworx.massimo`;
  the nightly is an app of its own, `ch.metaworx.massimo.nightly`, with a key of
  its own (D18-A).
  A devel build has no app today.
- Every release since v0.17.0-alpha.1 carries `massimo-android.apk`, signed with the
  app's key (1.3 MB there, 1.7 MB at v0.18.0-alpha.3),
  its line in `SHA256SUMS`, which the release key signs.
- `app-publish` adds the app to the release after `sign`,
  each signing job started beside `sign` under one approval
  and waiting inside (`packaging/wait-for-job.sh`).
- The site is built anew by every run, without a key and without a state:
  the apt repository from the newest release's signed index
  (`massimo-apt-index.tar.gz`), its packages fetched again by the list inside
  (`pool.tsv`) and checked by their sums.

### F-Droid's own repository (for Block 5)

The analysis, section 4, has the policy.
The recipe in `fdroiddata`, `metadata/ch.metaworx.massimo.yml` (D1-A):
AGPL-3.0-or-later, the repository,
`Binaries`, the signed APK's URL on the release, and `AllowedAPKSigningKeys`,
our certificate's SHA-256, so that F-Droid publishes our signature or nothing;
`AutoUpdateMode: Version`, `UpdateCheckMode: Tags` with `UpdateCheckData` on
`app/version.json`;
the build entry with `subdir` and `gradle: [foss]`;
a Go built from source by `srclibs`, as sing-box's and syncthing-android's
recipes do, **from the first recipe on**, since Gradle's task `makeUi` bundles the
connect page's parts with it;
esbuild comes as a Go module, so the module cache is filled in `prebuild` and
`scanignore`d;
since Block 7 the app's recipe needs no NDK and no gomobile (D204-J);
the add-on needs a recipe of its own, with `sdkmanager` for the pinned NDK,
gomobile from the module cache and `make ui` before `gomobile bind`.

The owner's steps: Android developer verification
(from 2027 every certified Android phone installs only apps of a verified
developer, F-Droid's and our own repository's included; $25 once;
a Google Play Console account covers it);
the package name registered with the key's fingerprint;
a lost key cannot be registered again.

### Google Play (for Block 6)

The analysis, section 5.
The owner's personal account, identity verified; the app created under D1-A;
Play App Signing with our own key uploaded before the first open-testing or
production release;
the listing in English and German at least, screenshots from the UI suite's set;
the Data safety form, "no data collected" (every byte goes to a server the user
chose); no foreground-service declaration, since the app has no service and the
add-on is not on Play (were it, it would need one); the target API Play asks;
internal testing at once for the owner's phones,
then the closed test with 12 testers opted in for 14 days,
which a personal account created after 2023-11-13 must run, then production.
The tracks, as proposed at Block 4's gate, for Block 6's gate to decide:
an alpha to the internal test, a beta and an rc to the closed test and later the
open one, a stable release to production, the 14-day closed test run on an alpha.
The app's host (AP ServerTrust, Block 10) names the key phones see the app by:
with our own key in Play App Signing that is the release's.

### Our own F-Droid repository (for Blocks 23 and 24)

**How F-Droid picks a version**, read on 2026-12-17 in the source of
`fdroidserver` and of F-Droid's app:

- the index marks a version "Beta" where its `versionCode` is above the app's
  `CurrentVersionCode`, and no other; where the metadata names none,
  the newest version is taken for it
  (`fdroidserver/index.py`, `fdroidserver/update.py`);
- the app offers such a version only to a user who turned on beta versions,
  for that app or for all;
  it knows this one channel, so one repository cannot keep alpha, beta and rc apart;
- it offers nothing at or below the installed `versionCode`,
  nothing the phone's Android cannot run,
  and nothing signed by another key than the installed app's (`UpdateChecker.kt`);
- an address typed without a path gets `/fdroid/repo`,
  one ending in `/repo` is taken as it is (`RepoUriGetter.kt`).

Not read: how NeoStore and Droid-ify choose; Block 23's phone check tries them.

**What that gives.**

| The repository | holds | suggested | unstable |
|---|---|---|---|
| `/fdroid/repo` (Block 23) | `ch.metaworx.massimo`, numbered releases | the newest stable | rc, beta, alpha above it |
| `/fdroid/rolling/repo` (Block 24) | `ch.metaworx.massimo.nightly` | the nightly | devel above it |

Until the first stable release no version is named as the suggested one,
so every user gets the newest alpha.
From then on a tester turns on beta versions, once, in F-Droid's app:
the repository's page says so before that release comes out.
Since a line runs from alpha to stable before the next one starts its alphas,
a tester follows one line at a time, but cannot leave out the alphas.

Someone who installed the APK from the GitHub release is updated from the
repository: the key is the same.
Someone who later finds the app in F-Droid's own repository too
gets the same signature there (Block 5), or the app is not published there at all.

**Made without the key, signed with nothing else.**
`fdroidserver` (AGPL-3.0, a tool of the build alone) brings some twenty Python
packages, which should not run beside a key.
`fdroid update --nosign` writes the index files from the APKs with the
repository's public key given (`repo_pubkey`);
a signature is then a JAR signature over `entry.json` and `index-v1.json`,
which the JDK's `jarsigner` and the SDK's `apksigner` make alone,
as `fdroid signindex` calls them.
So one job without a secret makes the index,
and one job with the key and without `fdroidserver` checks and signs it:
the index named by `entry.json` has its sum,
every APK in it is one a release's signed `SHA256SUMS` names,
the package is ours and its signer the committed certificate.
A bad package in the first job can then spoil a text, not slip in an app.

**On the site.**
The signed index goes onto the release as an asset, without the APKs,
with a list of each one's path, sum and URL on its release, as apt's has.
Every run of the site fetches the APKs again by that list.
F-Droid's app leaves an index aside that is not newer than the one it has seen
(`IndexV2Updater.kt`),
so the site takes the index made last, not the one of the highest version.
A deploy replaces the whole site: once a release carries an index,
a build that cannot get it deploys nothing, as with apt.

**What a thief of the repository's key could do:**
offer another app, or an old version of ours, to whoever uses the repository;
not an update of the installed app, whose signature Android checks.
The answer is a new repository key, which every user adds by hand.

### The iOS shell (for Block 9)

`app/ios`: an Xcode project with Swift Package Manager, no CocoaPods.
The bridge is the contract of `docs/app.md`, whatever version it has then,
over a `WKUserScript` at `atDocumentStart` and a `WKScriptMessageHandlerWithReply`;
a call Android alone needs, such as `backOpen`, says so there.

- **No add-on:** iOS has nothing like a second app that shares a data directory
  or runs a service for the first, so there the core is part of the app;
  D204-J is Android's alone.
- **The page:** `WKWebView`; the bundled `ui/` served by a `WKURLSchemeHandler`.
- **Trust,** as `docs/app.md`, "The server's CA", has it, not v1.7's pinning:
  the box's CA key compared in `URLSession`'s and `WKWebView`'s authentication
  challenge, the server's certificate alone judged, never its chain;
  the signed answer for a public address; no question for a server with a CA;
  nothing held sent over plain HTTP.
  Whether `WKWebView` takes such a certificate for every request of the page,
  the event stream's among them, is the first thing to try.
- **The login bound to the phone:** the kept key in the Keychain under an access
  control that asks for Face ID or Touch ID;
  Block 22's signing key in the Secure Enclave, which makes P-256 keys alone and
  signs ECDSA with SHA-256 as the Keystore does,
  usable while the phone is unlocked, without a prompt;
  the public key sent as an SPKI, the signature in DER,
  checked against `internal/server/testdata/keyproof_vector.json`.
- **Discovery:** `NWBrowser`; the local-network usage description and
  `NSBonjourServices`.
- **The link that adds a server:** a universal link on the app's host,
  whose repository then also serves Apple's association file
  (AP ServerTrust, Block 10).
- **The server on the phone** while the app is open, with the XCFramework of
  `make app-core-ios`: iOS suspends an app about 30 s after it leaves the
  foreground, so it serves nobody around the clock, and pushes nothing.
- **The App Store:** the owner enrolls as an individual ($99 a year;
  a sole proprietor must), the seller's name the owner's legal name;
  an additional permission to the AGPL for App Store distribution,
  which the owner can grant as the copyright holder (the analysis, section 1),
  in `app/ios/LICENSE-EXCEPTION.md` and the listing;
  guideline 4.2 is met by what the shell adds over a web page
  (discovery, biometrics, the embedded server, the CA).
- **CI:** a job on the macOS runner, `xcodebuild` for the simulator, no signing.

For the block's gate: the lowest iOS version, whether iOS gets a plan of its own
(D183-A), the App Store before or after the stand-alone mode, push at all.

### Sessions bound to the phone: what still binds

Built (Block 22) and described in `docs/app.md`, "The login bound to the phone",
and `docs/api-v1.md`, "A key bound to its phone".

- **The threat** (D114-A, D138-A):
  a token is a bearer, read in transit, from the page or from the phone's memory,
  and used from wherever the thief is.
  A copy of a key or of a session is worth nothing without the phone's private key.
- **Every way to hold a session keeps to it**:
  each session the app holds at a server that binds is one of the kept key,
  or is owed the trade (D165-A, D166-A, D168-A).
  Blocks 7, 9 and 11 hold a session through the same one place,
  `Sessions.put` on Android.
- **What it does not stop:** a signature is taken again within its window,
  90 s at most, with that one key;
  a script in the server's page can ask for the window's header while the page is
  open; whatever runs inside the app on an unlocked, rooted phone can sign,
  and cannot take the key away.

### Risks

- The frozen line's release workflow gains two jobs (Block 23, D201-A).
  Neither is needed by another job of the release but the site,
  which takes the newest index there is where they fail;
  a failure there holds back no binary, no apt and no app.
- The repository's address and key are for good:
  each is in the clients of everyone who added it.
- Pages gives a site 1 GB and 100 GB a month, shared with the apt repository;
  the script's size limit (D176-E) and the site's own size in its log watch it.
- `fdroidserver` is pinned by version and hash; its index format moves on
  (version 2 beside version 1 today), and both are written.
- With Block 7 each repository lists the add-on beside the app;
  with both, D176-E's 200 MB holds about 17 releases.
- The app and the add-on are two installs that must match, signed alike and
  speaking the link's protocol; else the card says which to update, or that the
  two are not from one source.
- gomobile is experimental by its own README; the core's surface is small,
  and `-buildmode=c-shared` with a hand-written JNI layer is the fallback behind
  the same `app/core` API.
- Reproducibility: gomobile has leaked the checkout path into the library's build
  info; CI's two builds at two paths catch it before F-Droid does.
- The 14-day closed test delays production on Play;
  F-Droid, our repository and the GitHub release do not wait for it.
- From 2027 an unregistered package does not install on a certified phone,
  from our repository either: the registration is Block 5's step 2,
  and needed by then whatever F-Droid says.
- The phone as the server holds the Cube's one client:
  a second server on the same Cube loses it, which the page says before it starts.
- Block 26 changes the app and the add-on together: a pair of different ages is
  told to update, by the link's protocol.
- Block 29 deletes for good: only the mode off, a confirmation that names what
  is lost, and a test that nothing outside the two places goes.
- Block 30 locks out every other device, which is its purpose: the
  confirmation says so.

### What changes, by file, in the blocks still to run

| File | Block | Change |
|---|---|---|
| `packaging/fdroid/**`, `app/android/signing/fdroid-cert.pem` | 23, 24 | the index's scripts, its texts, their test; the repository's certificate |
| `.github/workflows/release.yml`, `site.yml`, `ci.yml`, `packaging/site/**`, `Makefile` | 23, 24 | the two jobs, the site's `fdroid/`, `make fdroid-test` |
| `.github/workflows/build.yml` | 24 | the app of a devel build |
| `packaging/README.md`, `app/README.md`, `README.md`, `GUIDELINES/project/CI.md`, `docs/fragments/_trust.md` | 23, 24 | the repository, its key, how to add it |
| `app/core/*.go`, `go.mod`, `Makefile`, `.github/workflows/ci.yml` | 1 | the bound package, the `tool` directive, the targets, the job "App core" |
| a merge request to `fdroiddata` | 5 | the recipe; here `app/README.md`'s section |
| the Play Console | 6 | the owner's; `app/README.md` records the steps |
| `app/android/server/**`, `link/**`, `app/**` | 7 | the add-on, the link, the app's side of it |
| `internal/{certs,serve,announce,netif}`, the connect page, `packaging/**`, the workflows | 7 | the certificate and addresses, the card, the add-on's release |
| `app/android/**` | 11 | push |
| `app/ios/**`, `.github/workflows/ci.yml` | 9 | the Xcode project, the macOS job |
| `docs/app.md`, `docs/user-manual.md` | 7, 9, 11 | each block's part |
| `README.md`, `docs/roadmap.md`, `GUIDELINES/wip/HANDOVER.md` | 10 | the apps' section; the roadmap and the handover by the coordinating session |
| `CHANGELOG.d/` | 1, 7, 9, 11, 23, 24, 25 to 30 | a fragment per change |
| `app/core/**`, `app/android/server/**`, `link/**` | 25, 26, 29, 30 | the CA handed over, https, the new calls |
| `app/android/app/**` | 26, 27, 29, 30 | the pin from the add-on, the sign-in, the new calls |
| `internal/server/ui/src/connect/**`, `ui/i18n/*.json`, `tools/ui-test/**` | 26 to 30 | the card, the tab, the dialogs |
| `internal/serve/**`, `internal/server/plain.go` | 26, 30 | no plain HTTP at the phone, the CA key file |

## Implementation Plan

Each block ends with what the contract asks of a change:
`make ui` before anything compiles Go; locally the tests of what the block touches,
at `nice -n 10` with `MASSIMO_ENV_FILE=/dev/null`
(for the app the Gradle tasks `:app:assembleFossDebug`,
`:app:testFossDebugUnitTest`, `:app:lintFossDebug` and `:app:lintNightlyDebug` in
`app/android`, with `JAVA_HOME=/usr/lib/jvm/java-17-openjdk-amd64
ANDROID_HOME=$HOME/Android/Sdk`; `make actionlint` for a workflow);
`gofmt -l .` empty, `go vet` for linux, windows and darwin,
and `GUIDELINES/shared/tools/check` before every push.
The whole suites, the emulator's among them, are CI's.
A new emulator test class goes into a line of `tools/app-emulator/legs.txt`.
Each new test is seen failing with its fix undone.
Nothing reaches a real Cube or a box: the fake Cube answers;
a phone is the owner's, used on the owner's word,
its checks on `tools/app-phone`'s rig.
No builder or reviewer runs `./gradlew --stop`,
which stops every Gradle daemon of the user, other sessions' builds among them.
Every commit cites `AP MobileApp v2.0, Block <n>`,
Blocks 25 to 30 `AP MobileApp v2.7, Block <n>`;
a block's bullet is a fragment, `CHANGELOG.d/<line>/<Heading>/<slug>.md`;
a pull request per block.

### Block 1: Core

Built on `claude/mobile-core`; for 0.20 (D210-D).

1. `app/core/core.go`: `Start`, `Stop`, `Status`, the `Events` interface,
   the recover in every entry point; `core_test.go`.
2. `go.mod`: `golang.org/x/mobile` as a `tool`;
   `Makefile`: `app-core-android`, `app-core-ios`, depending on `ui`,
   with the checks for the NDK and Xcode and the reproducibility flags;
   `.gitignore` for the outputs;
   a CI job of its own, "App core", makes the `.aar` and the XCFramework.
3. The fragment, Added:

   ```
   - `app/core`, the server as a library for the apps, bound by gomobile
     into an `.aar` and an XCFramework (`make app-core-android`,
     `make app-core-ios`; `docs/app.md`).
   ```

**Verification:**
`go test ./app/core/`;
`make app-core-android` on a machine with the NDK makes the `.aar`,
and `gomobile bind` lists the bound symbols without a type complaint;
two builds at two paths are the same bytes; the APK's size before and after.

### Block 2: Connect

Done: `ui/connect.html`, `connect.js` and the contract in `docs/app.md`.

### Block 3: Shell

Done: `app/android`, the client mode; the phone test of 2026-11-17 passed it.

### Block 4: Release

Done: the CI job "Android app", the signing and the release's APK and AAB,
`app/version.json`; a version tag's signing seen on v0.18.0-alpha.3.

### Block 5: F-Droid

1. The recipe written and tried with `fdroid build` in the F-Droid buildserver
   image where possible, else reviewed against the recipes of the analysis:
   the Go it needs from the start, esbuild's module, platform 37 for
   `compileSdk`; the listing's texts are Block 23's;
   CI checks `gradle-wrapper.jar` against Gradle's published sums;
   `app/README.md`: the F-Droid section.
2. The owner: Android developer verification,
   the package name registered with the key's SHA-256
   (our own repository needs it from 2027 too).
3. The Request For Packaging, or the merge request, to `fdroiddata`:
   every release has carried the APK since v0.17.0-alpha.1,
   so when it is sent, an alpha or the first stable release, is asked at the
   block's gate.

**Verification:**
F-Droid's rebuild matches the release APK (their verification page says so),
which CI's two paths on one machine cannot show;
the app appears on F-Droid under our signature.

### Block 6: Play

1. The owner: the app in the Play Console, Play App Signing with our key,
   the listing, the Data safety form, the foreground-service declaration
   once Block 7 is in, the internal testing track.
2. The tracks decided at the block's gate, from the proposal in the Analysis;
   the closed test with 12 testers for 14 days; then production.
3. `app/README.md`: the Play section, the steps recorded.

**Verification:**
the internal track installs on the owner's phone and updates from the release;
production approved.

### Block 7: Local

Merged into `main` for 0.20 (#907), as the owner's words of 2026-12-21
and D204-J to D208-A have it.
How it behaves is `docs/app.md`, "The server on the phone".

1. `app/android/server`, the add-on "Massimo Server", and `app/android/link`,
   its interface; the app without the core; each side checks the other's signature;
   the bridge's contract 13, `core.*`.
2. The three modes and two switches, `CoreService`, the boot and update receivers,
   the screen that asks for what "Always" needs.
3. The owner and the password reset in the app (D205-C, D206-C).
4. Other devices: TLS with the phone's own CA, the link,
   a certificate that follows the address (D207-A, D208-A).
5. The add-on's APK on the releases and in both F-Droid repositories.
6. The card and the dialogs on AP AppPages' connect page.
7. The phone's own server is never offered for adding on its own phone
   (D211-D).
8. The card's button also opens an entry of it saved under its LAN address
   (D211-A).

**Verification:**
the Gradle tasks and CI's emulator tests;
on a phone, the checks in "Left open".

### Block 8: Login

Done: the login by fingerprint and `POST /api/v1/login/key`.

### Block 9: iOS

1. Tried first, on a Mac, before the adapter is written:
   `WKWebView` taking the CA's certificate for a page, its requests and its event
   stream; a call of the bridge answered; the signing key of the Secure Enclave
   against the shared vector.
   The block's gate follows it, with the questions of the Analysis.
2. `app/ios`: the Xcode project and the adapter,
   the login by Face ID or Touch ID through the Keychain,
   the login bound to the phone, the link that adds a server;
   the XCFramework from `make app-core-ios`; the licence exception text.
3. `.github/workflows/ci.yml`: the macOS job;
   the XCFramework made the same bytes at two builds, which it is not yet
   (its property list's build time, the archive members' times).
4. The owner: the Apple Developer Program as an individual, TestFlight, the review.
5. `docs/app.md`, its iOS parts as built.
6. The fragment, Added:

   ```
   - The iOS app (`app/ios`): the same page and bridge as Android's, with
     Bonjour discovery, the Keychain and Face ID or Touch ID; the server
     runs in it while the app is open (`docs/app.md`).
   ```

**Verification:**
the simulator build in CI; on an iPhone, the checks of the phone test,
of the login by fingerprint and of its binding, on the rig.

### Block 10: Documents

1. `README.md`: a section "The apps", with the repository and the store links;
   `docs/app.md` complete: the two modes, the bridge, the stores, the limits.
2. The roadmap (items 16 and 17) and the handover: the coordinating session;
   this plan's lines pruned at its retirement by the session that retires it.

**Verification:**
`GUIDELINES/shared/tools/check` clean;
every bridge call in `docs/app.md` exists in both adapters.

### Block 11: Push

For the block's gate: the core runs in the add-on (D204-J), so its notifications
come from there or over the link.

1. The UnifiedPush connector in both flavours,
   the embedded FCM distributor in `play`; the registration,
   the endpoint through the bridge to the server;
   the notification channels per kind, the texts in six languages;
   the core's notifications into the same channels;
   the connect page's "Notify me on this phone".
2. Tests: the message rendering per kind; by hand with ntfy as the
   distributor against a `serve` with a subscription.
3. `docs/app.md`, `docs/user-manual.md`.
4. The fragment, Added:

   ```
   - The Android app is notified by the server through UnifiedPush, or
     through Google's service in the Play build (`docs/app.md`).
   ```

**Verification:**
the Gradle tasks; a window opened at the fake Cube notifies the phone after the
delay, with the app closed.

### Block 12: Polish

Done: the toasts and names, the self-signed notice, Dependabot for Gradle.

### Block 13: Check

Done: the sign-in card, the menus, Turn off, the appearance.

### Block 14: Second check

Done: Forget all revoking, the keys left valid, Turn off with a session.

### Block 15: List and card

Done: a tap asks the fingerprint; the card names its server.

### Block 16: Sessions and keys

Done: this device's key in My profile, `DELETE /api/v1/me/token`, the time limit.

### Block 17: One prompt and the lockout

Done: one wrapping key (D63-A); an ended token not counted (D64-A).

### Block 18: Emulator

Done: `make app-emulator-test` and its CI job, three legs since #717.

### Block 19: The list

Done: ☰ and Exit, a server's settings in sections, Store login, pull down.

### Block 20: The menu and the cards

Done: the server's ☰ with its version row, the copies, Sign out to the list.

### Block 21: The sessions

Done: sessions held with the process, `POST /api/v1/tokens/revoke`.

### Block 22: Sessions bound to the phone

Done: #609, with D161-C; the phone check of 2026-12-10 passed but for two steps
("Left open").

### Block 23: Our own F-Droid repository

Done: #783 into `maint/0.18`, merged up with #786; live since v0.18.0-alpha.4
at `massimo.metaworx.ch/fdroid/repo`, installed from there on the emulator and on
the owner's phone. `packaging/README.md` describes it; D202-B, D203-B.
Its open phone checks are in "Left open".

### Block 24: The rolling F-Droid repository

Done: #834; live since 2026-12-20 at `massimo.metaworx.ch/fdroid/rolling/repo`,
with a key of its own, the nightly suggested and a devel app at every push to
`main` as unstable ("Left open": whether that stays).

### Block 25: The CA of the phone's server

Additive: nothing behaves otherwise yet.
Touches `app/core`, `app/android/server`, `app/android/link` (a status key),
`docs/app.md`.
First of the TLS blocks; it may run beside Block 28.

1. `app/core`: `CA(dataDir)` answers the CA's public key
   (SubjectPublicKeyInfo, base64) from the store's keys, `""` without a store;
   a test that it is the key of the CA certificate a start makes.
2. The add-on notes it in a file `ca` beside `owner`, written where an owner is
   made and at each start, so that a status loads no library;
   the status carries it as `ca` (`Link.CA`), `""` for none.
3. `docs/app.md`, "The server on the phone's status": the field, and in "The
   store, the data and the owner" that the CA's certificate is made again,
   with the same key, before its end (D219-A).
4. The fragment, `CHANGELOG.d/0.22/Added/phone-ca-status.md`:
   the server on the phone tells the app the key of its certificate authority.

**Verification:**
`go test ./app/core/`; `:server:testFossDebugUnitTest` (the status has `ca`
after an owner and a start, and none before);
the public key only is in the status and no log.

### Block 26: TLS at the loopback

After Block 25.
Touches `app/core`, `internal/serve`, `internal/server/plain.go`,
`app/android/server`, `link`, `app`, the connect page (`core.ts`, `add.ts`),
the i18n texts, the UI and emulator tests, `docs/app.md`.
One pull request: half of it leaves the phone's server unreachable.

1. The core: `localURL` answers `https://`; an option of `serve.Config` that
   the core alone sets refuses plain HTTP from the loopback and the phone's own
   addresses too (a redirect to `https://`, as from the network);
   the core's option `plain_http`, which would let a caller in plain text, is
   removed with its tests.
2. The add-on: the status's `url` is `https://127.0.0.1:8099/`;
   `Link.PROTOCOL` rises to 2, so that a pair of different ages is told to
   update.
3. The app: `Addresses.phoneServer` means `https://` at the loopback's port;
   for that address the adapter takes the CA key from the add-on's status, never
   from the handshake and never from the page, pins it in `probe` and `save`,
   asks no question, and replaces the pin of the phone's entry where the
   add-on's key differs, the one exception to a CA that stays;
   an entry that differs loses the session held.
   A handshake of another CA at that address is refused, and nothing is sent.
4. The plain branches for the phone's own server are removed, not commented
   out: `add.ts`' `atHome`, `core.ts`' plain loopback in `toLoopback` and
   `whoAnswers`, the adapter's plain allowances.
   No switch for TLS is added.
   "Other devices may connect" keeps meaning the network alone, and its hint
   says so.
5. `docs/app.md`: "The modes", "On its own phone" and "Limits" (the limit "No
   kept login at the phone's own address" goes), "The build" untouched;
   `connect.coreLanHint` and `connect.coreLoopback` in the six languages.
6. The fragment, `CHANGELOG.d/0.22/Changed/phone-server-tls.md`:
   the server on the phone speaks TLS at the phone's own address too, the app
   trusts its certificate authority unasked, and plain HTTP is no longer
   answered there.

**Verification:**
`go test` of `app/core`, `internal/serve` and `internal/server` (plain refused
for the core, answered as before for `serve` on a box);
the app's unit tests (the pin from the add-on, a handshake of another CA
refused, a changed CA repinned, nothing repinned for another address);
`make ui-check` and the UI tests touched;
the emulator classes `Local*` on `https://`;
on a phone: add and open "This phone", the server off and on, Other devices off
and on.

### Block 27: The owner's login stored as the owner is made

After Block 26.
Touches `coredialogs.tsx`, `core.ts`, the i18n texts, the UI and emulator
tests, `docs/app.md`; no new bridge call.

1. The dialog "The server's owner" has the switch "Log in by fingerprint
   next time", on by default, shown where the phone has a strong biometric.
2. With it on, the page keeps the name and the password until the server runs
   at the mode chosen, then adds "This phone" by the sign-in that saves a
   server pinned (`signInStart`, `signInFinish`, whose CA check is Block 26's
   for this address) and keeps the login (`keep`), and drops the password;
   no sheet is shown, the fingerprint prompt is the one thing asked.
3. A mode not taken, a start that fails or a sign-in that fails drops the
   password and says in one line that the login can be stored in the server's
   settings.
4. `docs/app.md`, "The store, the data and the owner".
5. The fragment, `CHANGELOG.d/0.22/Added/phone-owner-login.md`:
   making the owner of the server on the phone can store the login by
   fingerprint at once.

**Verification:**
a UI test with the fake bridge (the switch on and off, a failed start, the
password nowhere kept after);
the emulator's `LocalOwnerTest` with a simulated finger;
on a phone, one run.

### Block 28: The card's places

Independent of Blocks 25 to 27.
Touches `connect.html`, `pages.ts`, `cards.ts`, `corecard.tsx`,
`settings.ts`, `settingspanel.tsx`, `connection.tsx`, the i18n texts,
`style.css`, `core.ts` (what shows the card), the UI tests, `docs/app.md`.
Blocks 26 and 27 change other functions of `core.ts`; the later one merges
`main` first.

1. The card shows on the "Add server" page while the status's mode is `off`
   (no add-on, no owner and no state read among them), and on the Settings page;
   on no other page.
   The page's state is judged as it is shown, so that a mode chosen on "Add
   server" does not take the card from under the finger.
2. The settings of the phone's own server (the loopback address at port 8099,
   under `http://` until Block 26, or the node the server answered with) have a
   fourth tab, "Server", after Info, which holds the card.
3. There is one card: it moves between the three places, so that its ids stand
   once, and leaves a closing panel before the panel goes.
4. Back, the focus and an open question of the card work in the tab as on the
   pages.
5. `docs/app.md`, "The connect page" and "A server's settings".
6. The fragment, `CHANGELOG.d/0.22/Changed/phone-card-places.md`:
   the card "Run the server on this phone" is on Add server until the server is
   activated, on the app's Settings page and in that server's settings, not
   under every page.

**Verification:**
UI tests at 390 px: each page and the tab, with mode `off` and `permanent`,
no second `#core-card`, no tab at another server, Back from the tab;
the emulator classes that click the card;
on a phone, the three places.

### Block 29: Delete the server's data

After Block 28.
Touches `app/android/server`, `link` (a method at the end of the interface),
`app` (`Bridge.kt`, `CoreCalls.kt`, `AddonClient.kt`, `Origins.kt`),
`corecard.tsx`, `core.ts`, the i18n texts, tests, `docs/app.md`.

1. The add-on: `deleteData`, refused unless the mode is `off` and the core
   neither runs nor starts; on the controller's worker, the directory `core`
   renamed aside and removed, and `core_settings.json` back to its defaults;
   a directory left aside by a stopped process is removed at the next start.
   The status has `deletable` where there is data to delete.
2. `core.deleteData()` on the bridge, from the connect page alone; after it the
   adapter forgets its entries of the phone's own server with their logins,
   sessions and pin, asking no server.
3. The card, where `deletable` and the mode is `off`, on the Settings page and
   in the tab "Server", not on "Add server":
   "Delete the server's data", with a confirmation that names the users, the
   settings, the history and the certificate authority, says that other devices
   have to add the new server again, that backups kept on this phone go too,
   and has Cancel focused.
4. `docs/app.md`.
5. The fragment, `CHANGELOG.d/0.22/Added/phone-delete-data.md`:
   the app can delete the data of the server on the phone while it is off.

**Verification:**
add-on unit tests (refused in each mode and while starting; nothing outside the
directory and the settings file is touched; a half-done delete is finished);
UI tests of the button's conditions and the confirmation;
an emulator test: delete, then a new owner and "This phone" anew;
on a phone, one run.

### Block 30: A new certificate authority

After Blocks 26, 28 and 29.
Touches `app/core`, `internal/serve/tls.go`, `internal/certs`,
`app/android/server`, `link`, `app`, `corecard.tsx`, `core.ts`, the i18n texts,
tests, `docs/app.md`.

1. The core: a CA key file of its own, `ca.key` beside `identity.key`, which
   takes the place of the derived key where it is there, for the certificates,
   the signed answer, the sign-in's server check, the link and `CA(dataDir)`;
   set through a field of `serve.Config` that the core alone fills.
   A backup of the phone carries it and a restore puts it back, so that a
   restore does not bring the compromised key back unasked.
   `NewCA(dataDir, signOut)` writes a random P-256 key there, removes the CA
   certificate, the server certificate and the hand-over statements,
   and with `signOut` runs `EndAllSessions`.
   No statement is signed with the old key, so that no app follows to the new
   one by itself.
2. The add-on: `newCA`, with an owner only; a running server is stopped, the
   key made and the server started again; the note `ca` written anew.
   The status has `new_ca` where the add-on has the call.
3. `core.newCA(signOut)` on the bridge, from the connect page alone; the adapter
   repins from the add-on (Block 26).
4. In the tab "Server" alone: the button "New certificate authority", the
   confirmation, which says that every other phone and browser must add the
   server again, that a stolen key file of the server is not covered by it,
   and the switch "Also sign out everyone", on by default.
5. `docs/app.md`, "The server's CA" and "The server on the phone".
6. The fragment, `CHANGELOG.d/0.22/Added/phone-new-ca.md`:
   the server on the phone can get a new certificate authority, for a
   compromised key.

**Verification:**
Go tests: the new key's CA and leaf verify, the old pin does not, passwords
still sign in, sessions end with the switch and stay without it, no statement,
`serve` on a box unchanged;
add-on and app unit tests (running and stopped; the pin replaced);
UI tests of the dialog;
an emulator test; on a phone, a second device refused and added again.

## Proposed commit message

The revision's registration, a commit of its own:

```
chore(aps): +MobileApp v2.7

AP MobileApp v2.7 plans the server on the phone speaking TLS at the loopback, the card's new places, deleting its data and a new certificate authority.

Key changes:
- GUIDELINES/wip/2026-11-09_02-30_AP_MobileApp_android_ios_apps.md: v2.7: D213-A to D219-C recorded; Blocks 25 to 30; the Analysis of the phone's server; "Left open" and "Who runs it" brought up to date.

D219-A needs no block: the CA certificate is renewed with the same key already.

File-revision-v1: GUIDELINES/wip/2026-11-09_02-30_AP_MobileApp_android_ios_apps.md::v2.7::2027-01-02::TL;DR, Discussion, Analysis, Implementation Plan, Proposed commit message, Change History::D213-A to D219-C, Blocks 25 to 30
Assisted-by: claude-code:claude-sonnet-5-6
```

The blocks' commits still to come:

9. `feat(app): The iOS app`
10. `docs(app): The apps' documents`
11. `feat(app): Push through UnifiedPush`
25. `feat(app): The add-on tells the app the key of its certificate authority`
26. `feat(app): The server on the phone speaks TLS at the loopback too`
27. `feat(app): Store the owner's login as the owner is made`
28. `feat(ui): The card of the server on the phone in three places`
29. `feat(app): Delete the data of the server on the phone`
30. `feat(app): A new certificate authority for the server on the phone`

Blocks 1 and 7 are merged;
Blocks 5 and 6 commit nothing but `app/README.md`'s sections and Block 5's check.

## Change History

- v2.7 (2027-01-02): after the owner's decisions of 2027-01-01 and 01-02.
  D213-A to D219-C; Blocks 25 to 30.
  Made from v2.5: v2.6 is on `feat/ios` (Block 9 handed to a plan of its own),
  and the merge of that branch keeps both.
  No NOTE to fold.

- v2.5 (2026-12-29): after the owner's `D212-A: leave it` and
  `EXEC update the plan`.
  The announcement's retry is on every line and no longer left open.
  No NOTE to fold.

- v2.4 (2026-12-25): after the owner's `EXEC D211-A too`.
  The button also opens an entry made before D211-D. No NOTE to fold.

- v2.3 (2026-12-25): after the owner's `EXEC D211-D`, the card's button having
  been found to refuse for a server added under its LAN address.
  Blocks 1 and 7 are done. No NOTE to fold.

- v2.2 (2026-12-25): after the owner's `EXEC`, "add-on in 0.21", corrected the
  same night by the owner: "i meant 0.20".
  D210-D replaces D209-A: 0.20 takes AP AppPages and Blocks 1 and 7,
  0.22 AP Apartments. No NOTE to fold.

- v2.1 (2026-12-25): after the owner's `PLAN++` of 2026-12-25.
  Records the three modes, D202-B to D209-A with the server as an add-on app,
  Blocks 1 and 7 as built and not merged, and Blocks 23 and 24 as done.
  No NOTE to fold.
- v2.0 (2026-12-17): replaces v1.7, whose direction it keeps and whose history it
  leaves to git, after the owner's `PLAN+` of 2026-12-17.
  Carried over: the open Blocks 1, 5, 6, 7, 9, 10 and 11, the open points,
  what is not in the plan, a line for every cited decision, every block's number.
  New: D170 to D184, D200 and D201, all decided on 2026-12-17; Blocks 23 and 24.
  Brought up to date: the trust of a server (AP ServerTrust), the app's page and its
  build (AP AppPages), the release as it is.
  Folded in: "NOTE MobileApp v1.7: Block 22 built and merged, D161-C decided" and
  "NOTE MobileApp v1.7: phone runs of 12-10 to 12-12 F49 to F57".
  Before it: v1.0 (2026-11-09), v1.1 (2026-11-18), v1.2 (2026-11-20),
  v1.3 (2026-11-21), v1.4 (2026-11-23), v1.5 (2026-11-27),
  v1.6 (2026-11-28), v1.7 (2026-12-09).
