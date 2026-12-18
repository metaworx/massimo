# AP AppPages v1.4: App pages on shared parts

## TL;DR

The Android app's own pages (`connect.html`, `connect.js`) take the server
page's shared parts wherever the server's page has a twin, and the app's
Store login learns the second factor's code.

- app's bundle: a web-page global breaks it → the build refuses one
- fingerprint: shown → copies, on Info and the trust sheet
- Back: the page's history entry → the page tells the app what is open
- Turn off ("Forget login…"), Sign out of all: at once → ask first
- password dialog: the server's, through a host; Store login asks for the
  second factor's code (a bug on `main`)
- the list: two cards → page links; a row's cog → a ⋯ menu
- ☰, typed-id confirmation, Connection form, tabs, Info's facts →
  shared parts
- a new password's repetition hides while the eye shows it
- Store login: a clock off the server's → a note; both factors tested
- a server's row → the shared list row; the Login section stays hand-made
- Back on a server's page: leaves the server at once → closes what is open first;
  the first Back that would leave a server asks for a second
- the app's password dialog: no eye, a wrong password emptied → the server's
  eye; a wrong password stays, selected
- a TOTP code used once in its step: untested → tested; where this device
  took the code a moment ago, its refusal says so
- a signed-in server's ⋯: the app's items → also the server's pages
- "Open in the authenticator app": dropped by the app → handed to Android
- a server's ⋯: framed beside the row's button → inside the row's frame
- a server the app cannot work with: found at the first failed step → said
  on its row before it, and by the server's page where the app is the older

### Blocks

1. The certificate's fingerprint copies, on Info and on the trust sheet
2. The app's bundle takes no global of the web page
3. Back closes what is open, told over the bridge, and Cancel has a label
4. Forget login and Sign out of all ask, and the page's questions float
5. The server's password dialog, with the second factor's code
6. The ☰ is the shared menu, and every version row copies
7. One shared typed-id confirmation
8. The Connection form and its tabs on the shared parts
9. Info's facts in the shared list
10. A new password's repetition hides while the eye shows it
11. Servers, Add server and Settings are page links
12. A server's row has a ⋯ menu
13. Store login warns of a clock off the server's, and a user with both
    factors is tested
14. A server's row in the app is the shared list row, its ⋯ right-most
15. Back on a server's page closes what is open, and leaving asks twice
16. The password dialog keeps a wrong password, selected
17. A TOTP code used once is tested, and one this device took says so
18. The app's password dialog has its eye, from the server's `/healthz`
19. The app hands the authenticator link to Android
20. A signed-in server's ⋯ offers the server's pages
21. A server's ⋯ sits inside its row's frame
22. The app and a server's page say what cannot work together, before a step fails

State on 2026-12-17: Blocks 1 (#688), 2 (#690), 3 and 4 (#693), 5 (#704),
6 (#713), 7 (#701), 8 (#706), 9 (#695), 10 (#694), 11 (#703), 12 (#714,
with v1.2), 13 (#716) and 14 (#724) are merged into `main`.
Blocks 15 to 22 are new in v1.4 and none is built.
Since 2026-12-16 `main` has taken AP ServerTrust's Blocks 8 (#764), 10 (#768,
and #775, the app's host page), 9 (#772) and 12 (#771), the bridge's contract
12, AP UiCleanup's Blocks 4 (#774, the toasts stack), 12 (#776, F9) and 9 (#778,
a tooltip on every icon-only button), AP ClockWakeup's Block 3 (#777) and #773
(a link that arrives as the app answers that none waits is asked about too);
v1.4 is read against `main` as of #778.
The owner answered D30 to D32 on 2026-12-17 (D30-A and F, D31-D, D32-A) and
asked for `PLAN+ v1.4`: Blocks 17, 20 and 22 are written to those answers.
What is left of Blocks 1 to 14 are the owner's phone checks and two open points
(Implementation Plan, "Before the retirement").
The owner's phone round of 2026-12-13 passed Blocks 3, 4, 8, 11, 12 and 14,
found F1 to F12 (Discussion), and left Block 5's check and F6's retry open.
#703 and #706 landed by a fast-forward of `main` onto a fresh branch from
`main` merged with the pull request's branch, the owner's way of
2026-12-12.

## Discussion

### What the owner asked for

AP Dropdowns made one floating box for the server's page (Float, Dropdown,
Dots, Question, ConfirmBox, with kinds) and the app's second bundle,
`connect-parts.js`, from `internal/server/ui/src/connect.tsx`, with the
handle `MassimoParts.confirm`.
Its section "The app's pages, handed on" left these for the app:

- ask before a login is turned off (N2) and before "Sign out of all" (N3);
- float the page's confirmations (A1 to A3), each of the five a warning;
- make the certificate's SHA-256 fingerprint copiable on a server's Info
  page;
- move the page's ☰ to the shared components;
- note that building the app needs Go (done: `app/README.md`,
  `docs/app.md`).

Dropdowns.D10-A put the rest of the page under a plan of its own.
On 2026-12-11 the owner asked for this session "to review the analysis …
and to eventually plan and build AppPages (build with sonnet, review with
opus)", and on D9: "I think reusing server's password dialog would be good.
the less code duplication the better. why is 33kB an issue on an app that
is a few MBs?"

The owner's phone round of 2026-12-13 (the checklist and its evaluation, two
untracked messages of that day, which this plan carries on) passed
Blocks 3, 4, 8, 11, 12 and 14 and found twelve things:

- F1, F2: Back on a server's page, on the sign-in card and signed in, leaves
  the server with its ☰ open (Block 15).
- F3: a Back that leaves a server should not do so by accident (Block 15).
- F4: the app's password dialog has no eye (Block 18).
- F5: a wrong password empties the field (Block 16).
- F6: a TOTP code is refused at Store login, a recovery code taken (Block 17).
- F7: a signed-in server's ⋯ should offer the server's ☰ items (Block 20).
- F8: "Open in the authenticator app" does nothing (Block 19).
- F9: My profile's Second factor heading with a badge: the server page's,
  built by AP UiCleanup's Block 12 (D73-A, "active" or "required").
- F10: a backup and a restore of the app's data: a roadmap item, since the
  app has `android:allowBackup="false"` (`AndroidManifest.xml:16`) and a kept
  login is a Keystore key that cannot leave the phone.
- F11: badges that seem to hide the address: as designed (a row leaves its
  address out where the name is that address, `connect.js:618`); nothing to do.
- F12: the ⋯ inside the server's frame (Block 21).

On 2026-12-14 the owner took D29-A (F3) and sent F9 on, to AP UiCleanup.
On 2026-12-16 the owner asked for `PLAN+ v1.4 based on the latest code on
main`, and for the version check (Block 22) in this plan, not on the roadmap.
On 2026-12-17 the owner answered D30 to D32 and asked for `PLAN+ v1.4`.

### Decisions

The owner's, on 2026-12-11 to 2026-12-17; the next is D33.

- **D1-A.** A plan of its own, run by this session; not a block of AP
  MobileApp.
- **D2-A.** Parts, Blocks 1 to 9, then a stop to decide on the Login
  section and the list rows, with a measured list of the twins left.
  Not taken: the hand-on items alone (B), the whole page to TSX now (C).
- **D3-A.** Back with a question open is the box's Cancel: the box closes,
  the panel under it stays.
- **D4-A.** An optional `no` label on `Question` and on the handle,
  used for "Stay" alone.
- **D5-B.** The fingerprints copy on the Info page and on the trust sheet
  (`#fp-dialog`).
- **D6-A.** The ☰ is the shared `Dropdown`, `MenuItem` and `VersionRow`.
- **D7-A.** One shared `TypedConfirm`, taken by `signin/KeepOpen.tsx` and by
  the app.
- **D8-A.** The Connection form takes the shared fields and `Draft`.
- **D9-B.** The app asks for a password with the server's dialog
  (`shared/passwordask.tsx`), through a host.
  Not taken: the app's own dialog (A).
- **D10-A.** The sprite stays copied in `connect.html`; a Go test holds the
  symbols both pages have equal.
- **D11-A.** A helper of `components.js` goes in the block that removes its
  last user.
- **D12-A.** This plan fixes Store login for a user with a second factor,
  in Block 5, before 0.19 is cut.
  Not taken: a stopgap by MobileApp's session (B), SecondFactor's session
  in plain JS (C).
- **D13-A.** Back while a box is held (its Yes being sent) closes nothing,
  as Escape does; the app stays (in a browser, the page's history entry is
  pushed again).
- **D14-A.** The unsaved-settings question (A3) gives "Stay" the focus, as
  today and as the server's unsaved dialog does.
  Not taken: Discard, by Dropdowns.D15-C (B).
- **D15-B.** A user who signs in with one-time codes and no password gets
  the shared code form in Store login too, through a bridge call for
  `POST /api/v1/me/second-factor` with the app's session.
  Not taken: a plain text sending the user to the server's page (A).
- **D16-A.** The guard lives in `tools/uibundle`: esbuild `Define` markers
  for the web page's globals; a marker in the app's bundle fails the build.
  Not taken: a Go test grepping the bundle (B), a hand-kept list (C).
- **D17-A.** "Sign out of all" asks first, and "Forget all stored
  credentials" asks in the shared box, each a warning floating from the ☰,
  as the server's ☰ asks "Forget key" (Block 4).
- **D18-A.** A server's row gets a ⋯ menu, the shared `Dots`, in place of
  the cog and the sign-in icon, after Block 6 (Block 12).
  Its items: the server opened; signed out, where a session is held; at
  its sign-in card; Stored logins, Server info and Settings, the panel at
  their tab; Remove server.
  Not taken: the sign-in icon kept beside the ⋯ (B).
- **D19-A.** The settings stay a panel unfolding under the row, with the
  shared `Tabs` (Block 8); the ⋯'s items open it at their tab.
  Not taken: Info alone as a float (B), all three as floats (C).
- **D20-A.** The App settings and Add a server cards become page links, as
  the server page's settings bar: Servers, the first page once a server is
  saved; Add server, while none is; Settings.
  Before Block 6, so that the ☰ is built once (Block 11).
  Not taken: the links before the Servers card (B), the cards as floats
  (C), the cards kept (D).
- **D21-A.** The ⋯'s first items follow what the app holds for the server.
  A login kept and a session held are one case, no sign-in form: "Open as
  {user}", its icon the fingerprint where the phone asks first, the key
  where a kept login opens at once, the person where a held session does;
  then "Sign in another way…", the sign-in card past what the app holds.
  With neither, "Sign in…".
  "Sign out" wherever a session is held, a login kept or not; "Forget
  login…" wherever a login is kept.
  Not taken: "Open" only where a login is kept, "Sign in" always, and
  "Advanced sign-in…" (B).
- **D22-A.** One name, "Forget login…", in the ⋯ and in the Login tab, in
  place of "Turn off".
  Not taken: "Turn off" kept in the Login tab (B).
- **D23-A.** The settings panel's Remove section goes once the ⋯ removes
  the server (Block 12).
  Not taken: the panel keeps it (B).
- **D24-C.** Asked at Block 10: when the form's own submit hides a
  password the eye showed, does the repetition keep its mirrored value?
  A kept it, B emptied it; taken is C, the owner's own: "A, and on a
  refused submit the password is masked again with both fields holding it,
  so that no password shows unexpectedly after a submit".
  Block 10 (#694) already does it: the submit's capture hides the
  password, the repetition keeps the copy, and
  `test_a_submit_keeps_the_repetition_the_eye_showed` asserts both.
  No code was needed.
- **D25-A.** Block 5's two carried points, the skew note at Store login
  (the bridge hands the clock offset it notes from every answer's Date on
  the step it gives the page) and a UI case of a user with both a TOTP
  factor and one-time codes (a kit helper for such a user), are Block 13 of
  this plan, after Block 12: the code and its tests were fresh, and both
  points small (2026-12-12).
  Not taken: a later plan (B), where both would wait for a plan not yet
  written and the case of TOTP with one-time codes stay untested meanwhile.
- **D26-A.** The Login section stays hand-made (2026-12-12): it is bridge
  state with no twin on the server's page, the most-tested and most
  recently changed part, and the move buys no behaviour.
  Not taken: a later plan, after ReviewTwo's H6/H10 is decided (B);
  moving it onto parts as blocks of this plan (C).
- **D27-D.** The owner's own option (2026-12-12): one shared list-row part,
  an icon, a title, badges and the menu ⋯, for the app's server rows and
  the server page's rows, a room's device rows among them.
  - Built by AP Dropdowns v1.5, Block 19 (#723): `RowHead` and `ListRow`
    in `src/shared/listrow.tsx`.
  - Integrated into the app by this plan's Block 14 (#724).

  Not taken: `Badge` for the three badge sites as a Block 14 (A); the whole
  row to TSX with its badges (B); leaving them (C).
- **D28-A.** `MassimoParts.rowHead`, the plain-script entry of the shared
  row, is dropped in Block 14's PR (2026-12-13).
  The app's row draws `RowHead` through its own part, `serverhead.tsx`,
  because the ⋯'s items need icons, `busy` and the hand-over.
  Any later row of the app is a TSX part too.
  Not taken: keeping it for a later plain-script row (B).
- **D29-A.** The first Back that would leave a server for the list shows the
  toast "Press Back again for the server list"; a second Back within its time
  leaves (the owner, 2026-12-14).
  Not taken: a question with Stay and Leave (B), Back as now (C).
  The toast is Android's own, shown by `MainActivity` (Analysis, "Back on a
  server's page").
- **D30-A and D30-F, together** (the owner, 2026-12-17: "I think it would be
  good to see it in the app list, rather than only after opening. so I vote
  for A+F"), Block 22.
  - **A.** The server announces the lowest app contract version its page works
    with, `app_contract: {min}` in `/healthz`, and the app compares it with
    its own contract version (`massimo.version`): below `min` the row says
    "Update the app", before the server is opened.
    The app names the features it needs of a server (the `features` list that
    `/healthz` already carries); a missing one says "This server is too old
    for this app" on the row.
    No `max`: a server cannot know at its release that a later contract
    breaks it, since contracts only add calls and the page tests for calls.
    `min` is true only while the contract number rises with every app release
    that changes what the app asks of a server, which today it does for bridge
    changes alone; Block 22 writes that rule down.
    The list of needs begins empty and grows when the app starts to need a
    feature.
  - **F.** Both sides check, each with what it already sees.
    The server's page runs in the app and sees `massimo.version`, which every
    app gives; it compares it with the same `min` and says "Update the app"
    itself.
    An app cannot skip that, since it is the server's own code, and it works
    for apps already out, which ignore the field.
    Alone, F shows "Update the app" only once the server's page opens; with A
    the row says it before.
    F answers the owner's question of 2026-12-17: a server that only announces
    leaves the comparison to an app that may ignore it, and an app cannot know
    by itself what the server's page needs.
  - A over D (the features alone): D has no "Update the app", since a server
    cannot say what the app lacks.
  - Not taken: `min` alone (B); B and an app-held oldest server release,
    compared with the `version` the probe reads (C), a constant that needs a
    decision at each app release; the features alone (D); no check, each step
    failing with its own message (E).
- **D31-D** (the owner, 2026-12-17), Block 17.
  The owner asked whether the app could keep the codes it sent for about 45 s
  and, on a `2fa_wrong`, compare the code with them, to say that this code was
  used before; and noted that the app cannot always tell before sending,
  since the first submit may not have been validated by the server.
  So the device remembers the codes the server took, not every code sent: a
  wrong code typed again would read as "used".
  It keeps them in memory only, never written, for 90 s from the taking: the
  server takes a code of the steps now-1 to now+1, 30 s each (`totp.go`).
  A hash adds no secrecy to six digits; the memory and the short time protect
  them.
  Where the server refuses with `2fa_wrong` a code this device took a moment
  ago, the line says so exactly; any other refusal keeps D31-A's line.
  No server change, and a guesser on another device learns nothing.
  In a browser the record is the page's memory; in the app it is the
  bridge's, since the connect page and a server's page are separate pages,
  and a code taken on one can be refused on the other.
  Not taken: the reworded line alone (A: it stays as the line of every other
  refusal); a `2fa_code_used` answer of the server's (B: AP SecondFactor's
  answer, which would tell whoever has the password that a code was valid a
  moment ago); the tests alone (C).
- **D32-A** (the owner, 2026-12-17), Block 20.
  The ⋯'s server items take what the session may do from the session check the
  app makes anyway: the check's `GET /api/v1/me` keeps the capabilities beside
  the user, and each server of `servers()` carries them as a field
  `capabilities`, as it carries `session` and `opening`.
  No new request; the list is as old as the last probe, and the server's own
  page decides on opening what the session may see.
  A server whose session has not been checked since the app started shows none
  of the server's items until its probe has answered.
  Not taken: a call of its own, made as the ⋯ opens (B); items with no check
  (C).
- **Taken over from AP MobileApp, decided there on 2026-12-12:**
  - MobileApp.D187-A and MobileApp.D188-A (AP MobileApp's finding F53):
    Back is told over the bridge what is open (Analysis, Block 3), in place
    of v1.0's history entry.
  - MobileApp.D191-A, placed here by MobileApp.D192-B: a new password's
    repetition hides while the eye shows it (Block 10).
  - MobileApp.D193-A: `VersionRow` always copies, and the app list's
    version row is one (Block 6).
- **The coordinating session's addition:** a guard so that no shared part
  reading a global of the web page can enter the app's bundle (Block 2).

### Not this plan's

- The F-Droid recipe (it needs Go 1.26 or newer and network for esbuild):
  the "Android app" session's F-Droid evaluation.
  AP MobileApp's line "F-Droid's first recipe is then Gradle alone" is
  stale, and that session's.
- The app's trust of a plain-HTTP LAN address (ReviewTwo H6, H10): open,
  with its design decision pending.
  It changes `probeServer`/`checkSession`, which no block here touches;
  the stop after Block 12 left it open.
- The rest of the app's page in TSX: on the roadmap since 2026-12-13
  (`docs/roadmap.md`, item 22; the owner's).
  This plan moved the parts with a twin on the server's page (D2-A) and
  leaves the rest (D26-A).
- F9, My profile's Second factor heading with its badge: the server page's,
  built by AP UiCleanup's Block 12 (#776, D73-A).
- F10, the backup and restore of the app's data: the roadmap's.
- F11, the address left out of a row that is named by it: as designed.
- The server's answer for a code used already (D31-B, not taken): AP
  SecondFactor's; the owner may ask for it later, by a message.
- Links that add a server (AP ServerTrust, Block 10) arrive at the app as an
  intent, and `MainActivity.external()`, which Block 19 widens for `otpauth:`,
  hands `https` links to Android, and Block 10's host is verified, so such a
  link can come back into the app as an incoming one: that is safe because
  Block 10 asks before it adds.
  Block 10 holds such a link to a tap in `shouldOverrideUrlLoading`, not in
  `external()` (Collisions).

## Analysis

Rests on `wip/2026-12-11_20-17_ANALYSIS_AppPages_shared_components.md`
(Sonnet, 36 elements of the app's pages) and on its review by an Opus
sub-agent, `wip/2026-12-11_21-45_ANALYSIS_AppPages_review_of_the_analysis.md`.
Where the two differ, the review holds, and so does this section.

### What moves and what stays

Of the 36 elements, these have a twin on the server's page and move:
the five questions, the ☰ and its version row, the password dialog, the
typed-id confirmation, the Connection form with its tabs, Info's facts.
With them the copies of `components.js` that only `connect.js` uses go,
each with its last user (D11-A).

These stay the app's own, drawn from the bridge's state with no twin:
the Login section's lines, the Add page's form and the found list, the
core card, the App settings' rows, the toast and status line, the
no-bridge notice, the pull-down refresh.
Block 11 makes Add a server and App settings pages of shared links, Block
12 gives each row the shared ⋯, and Block 14 draws each row's head, its
badges among it, with the shared list row (D27-D).
After Block 12, only the rows' `badgeEl`/`signEl` and the DOM builders
(`elem`, `button`, `fromTemplate`, `setOff`) were expected to be left of
the hand-made parts (`signEl` was gone already, and Block 14 took the
badges); the stop measured it (Implementation Plan, "The stop, held").

The whole page to TSX was not taken (D2-A).
It removes no more duplication, and it would rewrite the 35 references of
the emulator tests and the 31 of `test_connect.py` to `conn.`/`back.`, and
the probe code that H6/H10's fix will change.

### The app's bundle breaks at load on a web-page module

`shared/data.ts` writes `state.settings` of `app.js` at module level
(`data.ts:33`), starts a timer and adopts `themeState`.
`badge.tsx` imports `./data` for `minuteNow`, `field.tsx` imports
`./badge`, and `passwordask.tsx` imports `./field`.
Tree shaking keeps a module's side effects, so the first import of a field,
a badge or the password dialog into `connect-parts.js` throws on
`connect.html`, which has no `state`, before `MassimoParts` is set: every
question of the page is gone.
A scratch bundle showed it for `FormFooter` alone and for `Badge` alone;
`Dropdown`, `Tabs`, `KvList`, `Copy` and `Modal` are clean.

Other globals throw only when drawn or called, but the guard below is
static: any of them left in the bundle fails the build, called or not.
A scratch build with the guard's markers found:

- `Field` (Blocks 7, 8): `helpOpen` (`help.tsx`) and `fmtShortTime`
  (`Meanwhile` → `Notice`, `badge.tsx`);
- the password dialog (Block 5), 15 globals: `api`, `apiRequest`,
  `appBridge`, `endSession`, `fmtShortTime`, `helpOpen`,
  `loadLoginProviders`, `loadMe`, `passwordAtStep`, `registerPassword`,
  `serverSkew`, `signIn`, `startProvider` and, through `data.ts`, `state`
  and `themeState` (`passwordask.tsx`, `second.tsx`, `setupcode.tsx`);
- `VersionRow` (Block 6): `splitVersion` of `header.js`.

So each global leaves the shared parts the app takes, one of two ways:
a helper with no page state moves into shared TS (`fmtShortTime`,
`splitVersion`); one that needs the web page (`helpOpen`, the sign-in, the
API, the session) is reached through a host the page registers, the web
page's in `index.ts`, the app's in `connect.tsx` or with the call.
Block 2 does it for what `Field` and `Badge` reach, so that Blocks 7 and 8
find them clean; Block 5 for the password dialog; Block 6 for
`splitVersion`.

### The guard (D16-A)

In `tools/uibundle`, for the connect target alone:

- read `connect.html`'s `<script src>` list (today `i18n.js`,
  `components.js`);
- collect the names the `src/plain/*.d.ts` files declare, minus those of
  the scripts the page loads;
- pass each to esbuild's `Define` as a marker identifier (Define replaces
  free identifiers only, not locals);
- a marker in the output refuses the build, naming the global and the
  inputs of the metafile that mention it.

It fails `make ui` and Gradle's `MakeUi`, so no APK goes out with a broken
page, and nobody keeps a list.
It needs no workflow change.
`ConnectPageTest` adds a line that `MassimoParts.confirm` is a function in
the real WebView, under the page's CSP.

### Store login with a second factor (D12-A)

Broken on `main` today, by reading the path end to end (not run):

1. Store login makes the key with the app's session; after five minutes,
   or once the mark is gone, the server answers `403 password_needed`.
2. The page proves the password through the bridge: `proofStart`, then
   `proofFinish` → `POST /api/v1/login/finish` (`ServerApi.kt`).
3. For a user with a second factor, `givePasswordProof` answers the
   pending step (`second`, `pending`, `expires_at`, `recovery_left`)
   instead of a proof (`opaque_api.go`, `askSecond`).
4. `proofFinish` finds no `proof` and throws "no proof in the answer";
   the page says "Not confirmed" and empties the field.

Each try counts as a failed sign-in (a pending step clears nothing), and
ten in a minute lock the name and the address for five minutes.
The fake bridge's `proofFinish` answers `o.proof`, which is undefined for a
step, so no UI test sees it.
The second factor is on `main` only: no release carries the bug.
The workaround: sign in again with the password and the code, then store
the login within five minutes.

### The password dialog's host (D9-B, D15-B)

The server's dialog proves with `signIn` of `login.js` and posts the code
step with `apiRequest`; the app proves through the bridge.
A `prove` hook alone is not enough.
The dialog and the code form take a host:

- `prove(user, password, second)`: a proof, or a pending step handed to
  `second`, as `signIn` does;
- `send(body)`: posts a step's code (`POST /api/v1/login/second`);
- `oneTimeCode(body)`: the code way of a user without a password
  (`POST /api/v1/me/second-factor`, D15-B);
- `skew()`: the server's clock offset (the app knows each server's
  `clock_off`);
- `inApp`, `ways`, and whether the user has a second factor (the web reads
  `me`).

The web's host is registered by `index.ts`; the app's is passed with each
ask, `MassimoParts.askPassword(params, host)`, since it is per server.
Then `passwordask.tsx` and `second.tsx` call no page global.
Further differences the host must keep:

- the bridge's errors carry `code`, not `status`: a wrong password says
  what the web says;
- a password of the old kind: the app refuses it in its own words, as
  today (`connect.passwordAskOld`); the web signs in with it;
- rate limits and lockouts through `refusalSaid`, as today;
- a 401 of the bridge loses its params today (`ServerApi.kt`); the new
  calls keep them, so that a wrong code says the tries left;
- the mount point: `connect.html`'s `<dialog id="password-ask">` becomes a
  `<div>`, or the shared `Modal` nests in a closed dialog;
- the `Modal` is not on `popup.ts`'s stack and opens in a layout effect:
  Block 3's stack takes the shared `Modal` too, so Back sees it; a held
  dialog (a step being sent, a new code shown) reopens on a close
  (`dialog.tsx`), so Back leaves it open and the app stays (D13-A);
- the dialog's parts draw `icon-eye`, `icon-eye-off`, `icon-dice`,
  `icon-info`, `icon-help` and `icon-check`, which `connect.html`'s sprite
  lacks (Block 2 adds them);
- D15-B: `WithOneTimeCode` reads "has a second factor" from `me` and closes
  on an error when `me` is empty, which in the app it always is;
  `password_needed` carries only `user` and `way`; without `factor_code`
  the server refuses with `2fa_code_needed`; `me/second-factor` takes a
  session's token alone.
  So the flag comes from `GET /api/v1/me` with the server's held session,
  the sign-out check is a host hook, and the call's bearer is the held
  session.

### Back and the shared box

`anyOpen` (`connect.js`) lists the ☰, the three dialogs and the panels;
the floating box is none of them, so Back with a question open closes the
panel under it or leaves the app.
`popup.ts` keeps a stack of open boxes for Escape.
Its `place()` closes a box whose button is gone, but runs only at open, at
a resize and a few other times: after `fillLogin`'s redraw removes the Turn
off button, a stale entry can stay in the stack.
So the count Back reads takes only boxes still in the page.
A held box ignores Escape (`popup.ts`); Back does the same (D13-A).

### Back over the bridge (F53)

AP MobileApp's phone check found (F53): with App settings open and the ☰
over them, the second Back leaves the app.
The page keeps one history entry while anything is open (AP MobileApp,
Block 19) and pushes it again after a Back without a user's activation, so
the WebView marks it skippable, `canGoBack()` answers false, and the app's
back callback (`MainActivity`, `doUpdateVisitedHistory`) is off.
`BACK_READY_MS` and the wait for the first touch (`awaitTouch`) work
around the same mark.

MobileApp.D187-A and MobileApp.D188-A: on the list, the page tells the app
over the bridge, ahead of time, whether anything is open; the app's back
callback follows that state, not `canGoBack()`, and asks the page to close
its top layer; with nothing open, Back leaves the app.
On a server's page the callback stays `canGoBack()`.

Two of `MainActivity`'s paths set the callback from `canGoBack()` today,
`doUpdateVisitedHistory` (586) and `onPageFinished` (609 to 613), which
answers false on the list after its `clearHistory`.
The list's own `replaceState` (`openApp`, `openFromAddress`) and its load
with a panel opened by its address (`#app-settings`, `#settings=<id>`) run
them with a panel open, which would turn the callback off: F53 again.
So while the list is shown, both leave the callback to the page's state,
and that state is reset to closed at each `onPageStarted`.

App-to-page messages are one-way events (`Bridge.event`, `docs/app.md`
"The events"): the app sends Back as an event and does not wait for an
answer.
While the page's state says something is open, Back never leaves the app,
so a held box keeps the app (D13-A); the page closes its top layer and
tells its state again.

MobileApp.D187-A's case of a browser has none here: without a bridge the
page stops at its notice (`#no-bridge`, `init()`,
`test_connect_without_bridge`), so the page's history path goes whole.
The fake bridge of the UI tests is a bridge: it keeps the state and sends
Back as the app does.

### Facts the review corrected

- `menuArrows` stays in `components.js`: the server's ☰ uses it
  (`menu.tsx`).
  `dropdown` and `placeMenu` lose their last user in Block 6 (`menu.tsx`
  passes its own place; `connect.js` alone takes the default).
- `.server-remove-box` is the Remove section's container, not its question:
  it stays (until Block 12, D23-A).
- `useDraft` needs no registry of `forms.ts`: a draft without a place is
  the component's own state (`field.tsx`).
- `FormsDialog` does not call `askLogin`; `KeepOpen.tsx`, `owner.ts` and
  `signin/` do. `TypedConfirm` must not: `KeepOpen` keeps that call.
- `VersionRow` is not usable as it is: it shows the server's `version`
  signal and names its copy `header.versionTitle` ("server version"); the
  app's row shows the app's version, named `connect.version`.
  `Dropdown` draws its own `<details id>`, so it goes into a container of
  `connect.html`, not into `#servers-menu`.
- `KvList` takes `[name, text, mono?]` only: no copy icon, no `<wbr>`, no
  class per value, which the tests read (`.cert-fp`, `.server-node`, …).
- `fieldRow`, `switchEl` and `numberInput` are the week programme editor's
  too, through `config.js`'s kit: they stay.
- An external `<use>` under the app's CSP works already (the brand marks);
  D10-A stands for its own reasons.
- `TestUIPage` holds every `$()` of `connect.js` to `connect.html`'s static
  ids, so each element drawn in TSX takes its lookups out (33 for the ☰
  and the password dialog).
- All 12 symbols both pages hold are equal today, so D10-A's test passes at
  once.

### Tests that drive the page

- `tools/ui-test/test_connect.py` (56 tests) through `fake_bridge.js`;
  `test_connect_asks_in_the_shared_box` is the pattern for a question.
- The Kotlin androidTests click the questions and the Login section:
  `ForgetAllTest.kt` (29, 33-35), `SessionsTest.kt` (41, 61, 82-83),
  `CodesTest.kt` (72, 179, 204), `HeldTest.kt` (65); the ☰ in
  `ListTest.kt` (51-53, 71-74); the sections through `EmulatorTest.kt`
  (145-146).
  They evaluate JS in the WebView; a floating box's Yes is clicked the
  same way.
  Until Block 3, a synthetic click gives no user activation, so a Back
  test opens its box with `touch()`, a real tap; once the page tells the
  app what is open, Back needs no activation.
  `canGoBack()` is asserted by `ListTest.kt` (74) and `TapTest.kt`
  (114, 120).
- `internal/server/ui_test.go`: the page loads `connect-parts.js` before
  `connect.js`, its marks, `TestUIPage`, `TestSharedPartsKnowNoRegion`,
  `TestUITranslations`.
- CI's emulator job starts on a change to `app/`, `tools/uibundle/`,
  `src/shared/`, `connect.tsx` or the plain files of `internal/server/ui/`
  (`ci.yml`): every block runs it.
- Every new shared part the app takes gets a UI case under the `guard`
  fixture, in which a page error fails.
- The page's CSP (a `meta` element): no inline style attribute, so Preact
  and `popup.ts` write styles through the CSSOM; images `self` and `data:`
  only.
- Phone checks are the owner's.

### The run of 2026-12-12

What the merged blocks found or changed beyond the plan's text (v1.1's;
Blocks 13 and 14 had none before they merged):

- Block 9: with Info's facts in the shared `KvList`, a name sits beside its
  value above 480 px (as in System info), and in one column at a phone's
  width.
  No fragment was owed, since Info is unreleased.
- Block 8: the app's meanwhile notice is the app's own: "Changed meanwhile
  by the app, now: {value}. Save keeps yours." with the button "Use the
  app's" (`connect.keptMeanwhile`, `connect.takeKept`), since the app
  moved its own record (a name heard, an address found again).
  The switches show on/off.
  Contract v1.33.0.
- Block 6: `formEl` and `submitButton` left `components.js` with
  `dropdown` and `placeMenu` (D11-A, their last users gone with Blocks 7
  and 8), and "the take-on's field" left the contract's connect-page
  clause; both went in Block 6's contract revision, v1.34.0, so that the
  contract took one revision.
  With nothing to show (an app older than contract 7 and no server), the
  list's ☰ draws no button.
- Block 11: the empty list says "No server yet: add one under Add
  server."; the row of page links is named "Pages" (`connect.pages`); the
  focus after Back goes to the link of the page shown.
- Block 5: a one-time code shown at the server's proof limit is kept (the
  answer without a proof still carries the next code).
  The skew note at Store login and the TOTP-plus-one-time-code UI case are
  carried to Block 13 (D25-A).
- Block 7: the take-on's id copies under the name "Copy <id>", as on
  `main` before.
- Block 13: the skew is the server's clock less the phone's, as the
  answers' Date noted it.
  It is a field within the bridge's version 10, which is unreleased, so
  there is no new number and no change of the contract.
- Block 14, an open point: the shared `RowHead` always draws its icon's
  span with role "img", and axe then wants it named.
  So the app's row passes the label "Server" (`connect.info.server`), and a
  screen reader says "Server" before every row.
  The fix was the Dropdowns plan's, its PR #727: `RowHead` draws an icon
  without a label as decorative, and the PR dropped the app's label too.
  It is merged, and the point is closed.
- Block 14, an open point: with the rows' badges drawn by `Badge`,
  `badgeEl` of `components.js` has no caller left; by D11-A it goes in the
  block that removes its last user, and Block 14 left it: a small change of
  this plan's, with `badge.tsx`'s header comment and `docs/ui.md`'s `Badge`
  row, which name it.
- Block 14: `src/rowmenu.tsx` is renamed `src/serverhead.tsx`
  (`MassimoParts.serverHead`).
  The classes the Android tests read are kept: `server-row`, `server-open`,
  `server-menu-btn` and `server-menu-<item>`.

### The phone round of 2026-12-13, read again on `main` of 2026-12-17

Every code place of the evaluation was taken on 2026-12-13 and 2026-12-14.
Since then AP Dropdowns' Blocks 20 and 21 (#747, #746), AP UiCleanup's
Blocks 1 to 4, 9 and 12 (#745, #749, #751, #774, #778, #776), AP ServerTrust's
Blocks 1, 2 and 4 to 10 and 12 (Block 10 in two parts, #768 and #775) and AP
ClockWakeup's Block 3 (#777) have merged into `main`, the last of them as of
#778 on 2026-12-17.
Each finding was read again in the code.
No cause changed; some places did.
What the merged blocks changed in a design of this plan:

- ServerTrust's Block 8 (#764): the row has a "plain" badge
  (`rowBadge`, `connect.js:616`, "not private") and Server info a "not
  private" line (`connect.js:1460`) for a server reached over plain HTTP;
  `ProbeResult` has `unreached` (`Prober.kt:116`); an answer of a server with a
  CA over plain HTTP counts for nothing.
  Block 22's badges sit beside the "plain" one, and Block 22's fields follow
  the same rule: a probe answer that is not believed carries none.
- ServerTrust's Block 10 (#768): the bridge's contract is `12`
  (`bridge.js:77`) with `readLink`, `followLink`, `takeLink`, `appLink` and
  the event `link`; and `Origins.handsOn` (`Origins.kt:66`), the tap rule in
  `shouldOverrideUrlLoading` (`MainActivity.kt:674`): a link the app itself
  takes goes on to Android by a tap alone.
  Block 19 takes `otpauth` into that rule, not a second one.
- ServerTrust's Block 9 (#772) shows the box's CA on the web page's System
  info, and Block 12 (#771) is the server's stolen-key path: neither changes a
  file or a call that Blocks 15 to 22 change.
- UiCleanup's Block 4 (#774): the connect page's toast is the list `#toasts`,
  `say(text, {kind})` (`connect.js:124`), and the bundle has the entry `toast`
  (`connect.tsx:265`).
  F3's and F8's toasts are Android's own and do not meet it (Analysis, "Back on
  a server's page").
- ServerTrust's #775 (Block 10's second part) is the app's host page,
  `packaging/app-host/`, and ten lines of `docs/app.md`: no file of Blocks 15
  to 22 but that one.
- ClockWakeup's #777 changes the Cube view (`cubeView`), not `/healthz`:
  `server.go:1642` stands.
- UiCleanup's Block 12 (#776) built F9: `profile/Factor.tsx` and
  `test_second_factor.py`.
  Block 17 adds its cases to that test file, as new tests beside those of
  #776, and changes none of its lines.
- UiCleanup's Block 9 (#778) put a tooltip on every icon-only button
  (`shared/tooltip.tsx`, `data-tip`; `Dropdown` takes `icon`, which `Dots`
  passes): the ⋯'s summary carries it, with no `title` in its place, and
  `style.css` lets no selection start on a `summary[data-tip]`.
  The tooltip is no box of the popup stack, closes no menu and does not count
  for the app's Back (`docs/ui.md`), so Block 15's `closeTop` never sees it.
  Block 21 moves the ⋯'s frame and keeps the summary and its `data-tip`.
- The two open points of "The run of 2026-12-12" are settled on `main`: the
  server row's icon is drawn decorative (`docs/app.md`, "A server's row": no
  `iconLabel`), and `badgeEl` and the mark builders were removed with no
  caller left (#734).

- F1, F2: the cause stands.
  `followBack` (`MainActivity.kt:519`) sets the callback from `web.canGoBack()`
  on a server's page, and `handleOnBackPressed` (`:285-288`) goes
  `web.goBack()` (the evaluation said line 470).
  `popup.ts` has `openPopups`, `closeTopPopup` (305) and `watchPopups` (320)
  (#778 added `across` and `modalOf` beside them), and only
  `connect.tsx:262-264` registers them.
  Dropdowns' Block 20 changed `popup.ts` and `dialog.tsx` for the password
  box leaving the top layer, not the calls Back uses.
- F3: nothing leaves a server with a question or a toast; the cause is the
  plain `web.goBack()`.
- F4: the cause stands.
  `reveal` is `shared/password.tsx:61` (Dropdowns' Block 21, the dice, moved
  its line by one), set on the server's page by `chrome/index.tsx:63` from
  `header.js:146`, which reads `/healthz`.
  `connect.tsx` and `connect.js` set it nowhere, and `Prober.interpret`
  (`Prober.kt:426-441`) takes only `ok`, `node_id`, `version` and
  `features.key_proof` from the answer.
  `/healthz` carries the setting `auth.password_reveal` as the top-level field
  `password_reveal` (`server.go:1642`, `true` without a store).
  Where an `ok` answer lacks the field the web page shows the eye
  (`!(h && h.password_reveal === false)`); the app does the same for an answer
  it has, and shows none where it has no answer (Block 18).
  `common_passwords`, the other field the page reads there, is not needed
  here: Store login proves a password that exists and checks no new one.
- F5: the cause stands, at `passwordask.tsx:238` (`setPassword("")`; the
  evaluation said 233).
  Dropdowns' Block 20 changed the file (Store login's box leaves the top
  layer), not this line.
  The second step's forms empty a wrong code (`second.tsx:273`, `:336`,
  `:373`); a code is typed anew and they stay.
  No other dialog empties a wrong password.
- F6: the cause stands as traced.
  `totp.Check` takes a step above the last used one (`totp.go:110`),
  `UseStep` writes it (`factors.go:297`, `last_step < ?`) and
  `judgeFactor` (`second_api.go:497-509`) counts a code refused for that as
  a wrong one: `FactorFailed` is called, so a code used moments ago spends
  one of the three tries and counts toward the 30 in a row that close the
  factor to codes.
  The server's reuse is tested already: `TestSecondStepWindow`
  (`second_test.go:308`) takes each offset once and asserts `2fa_wrong` the
  second time, and `TestCheckTakesNoStepTwice` (`totp_test.go:88`) and
  `TestUseStep` (`factors_test.go:233`) hold it below.
  What no case does is the pages: the UI helpers take a later step each time
  (`helpers.py:2860`, `totp_code`, "each step once"; `enrol_factor`, 2879).
  Block 17 adds that, so the Go side is owed no test.
  AP SecondFactor answers a wrong and a used code alike (`2fa_wrong`, D63-A,
  `second_api.go:432`), and the page said "Wrong code. Tries left": D31-D has
  the device word the case it knows ("A code the device took", below).
  The owner's retry, with a code of a later step, is still open; the evidence
  is the same either way, since a code of a later step passes.
- F7: nothing built yet; what the bridge has is under "The ⋯'s server pages".
- F8: the cause stands.
  `external()` (`MainActivity.kt:824-831`) passes `http`, `https` and `mailto`
  and drops the rest, and `Origins.handsOn` (Block 10) decides before it
  whether a navigation goes on to it at all; the link is `shared/factor.tsx:38`.
- F12: the cause stands, in `style.css` lines that moved (2800-2807 for the
  row and its head, 1327-1328 for the ⋯'s framed summary, 1996 for the
  button): Block 14's head is a framed button and a framed ⋯ side by side, and
  `.server-head > .list-row-head` has the 6 px gap between them.

### Back on a server's page (F1 to F3, D29-A)

The list's page tells the app what it has open, over the bridge, and the
app's callback follows (Block 3).
A server's page cannot: the bridge's calls of a server's page are a short
list, and the page is the server's, of any version.
So the app asks the page when Back is pressed, with a script it runs in the
main frame of the server shown (`web.evaluateJavascript`, which the app does
not use anywhere yet):

- the page: `src/index.ts` registers `closeTop` (`register("closeTop",
  closeTopPopup)`), so that `MassimoParts.closeTop()` exists on the web page as
  it does on the app's; it closes the box opened last as Escape does, the ☰
  and the ⋯ among them, a modal dialog that joined (`joinDialog`), and a
  question, and answers whether there was one, a held box counting as found
  and staying; a tooltip (UiCleanup's Block 9) is no box of that stack and never
  makes the answer `true`;
- the app: the script is the app's constant,
  `window.MassimoParts && typeof MassimoParts.closeTop === "function" ?
  MassimoParts.closeTop() : false`;
  it reads nothing from the page but a boolean, and runs only while a server's
  page is shown (`shown` is not the list's);
- an answer `true` ends the Back; any other (`false`, `null` for a page
  without the function, an error, no answer within `BACK_ASK_MS`, about 400
  ms) goes on to the step below, so an older server's page, which has no
  `closeTop`, behaves as asked at once;
- the step: the Back leaves the server where the history entry before the
  current one (`web.copyBackForwardList()`) is not of the server's origin
  (`Origins.of`), that is, the list, or where there is no entry before it; a
  page of ☰ pushes its own entry (`shared/pages.ts:136`), and Back from it goes
  to the page before as now (`web.goBack()`);
- leaving, D29-A: the first Back arms for `BACK_AGAIN_MS` (2000 ms, a short
  toast's length) and shows the toast; a second within it leaves: it goes back,
  or, where no list is behind the page, loads the list
  (`web.loadUrl(Origins.CONNECT_URL)`, as `certificateRefused` does); a Back
  after the time arms again; any change of the history
  (`doUpdateVisitedHistory`) and a Back that closed something disarm.

The asynchronous answer needs rules, which `ServerBack` holds:

- one ask at a time: a Back pressed while an ask is out is dropped, and an
  answer that arrives late (after the timeout, or after the page changed) is
  dropped by a sequence number;
- the second Back is timed at its press, not at its answer;
- a newer toast cancels the older (`Toast.cancel()`);
- a page that answers `true` every time would trap the user: after three
  `true` answers in a row within `BACK_AGAIN_MS` of each other, the next Back
  skips the ask and goes to the step.

The app opens a server with no list behind it where it starts at one
(`openAtStart`, `MainActivity.kt:361-384`; `docs/app.md`: the first server
added, unless another is picked).
There `canGoBack()` is false, so today the callback is off and Back with the
☰ open sends the app to the background.
So the callback is on for every server's page (`shown` is a server's origin,
`followBack`, line 519), and a Back with nothing open and no entry before the
page is a leaving Back: the toast, then the list.
Where `shown` is null (a server's first load, nothing shown yet), the callback
is off, and Back leaves at once without the toast.

This is not a bridge call and takes no number: a script the app owns, run on
the page the user is looking at, answered with one boolean.
The decision, as a Kotlin class with the clock passed in (`ServerBack`),
is tested on the JVM; the page's `closeTop` is tested through the web page's
UI cases.
The emulator shows both together, but no suite test reads a native toast yet:
it asserts `ServerBack`'s state, and the visible toast is the phone check's,
unless UiAutomator proves steady with it.

The toast is Android's own (`Toast`, as `download_unsupported` is), shown by
`MainActivity`.
The page shown is the server's: it has no toast of the app's, and the connect
page's `showToast` is not loaded there.
AP UiCleanup's Block 4, which stacks the toasts, changes the pages' toasts
(the connect page's too), not Android's, so nothing here waits for it;
Block 19's "no app takes the link" is the same Android toast.
Its text is in `res/values*/strings.xml`, six languages, as the app's other
texts are.

### The ⋯'s server pages (F7, D32-A)

What the bridge has: `openServerSettings()` and `openAppSettings()` on a
server's page (version 5, `docs/app.md`) go to the connect page; `open(id,
url, opts)` on the connect page loads one of the server's addresses, alone or
with My profile's key fragment `#profile?key=<id>` (`ServerStore.opening`,
version 4), and the session check (`session`) makes `GET /api/v1/me`
(`Sessions.look`, `ServerApi.whoami`) which reads `user`, `token` and
`second_factor` of the answer and drops `capabilities`.
The server's ☰ entries are the pages of `chrome/pages.ts` (`MENU_PAGES`,
`PAGE_VIEWS`), each with a hash and who may open it:

| Entry | Hash | Who sees it |
|---|---|---|
| Log (`nav.logTitle`) | `#log` | everyone |
| Cube settings (`nav.cubeTitle`) | `#cube` | `cubes` or `pair` |
| System settings (`nav.settingsTitle`) | `#system` | `settingsPageOf` |
| Maintenance (`nav.maintTitle`) | `#maintenance` | `systemOf` |
| System info (`nav.infoTitle`) | `#info` | `read` |
| Personal settings (`nav.userTitle`) | `#me` | every user |

The least that serves F7:

- the connect page decides the items with the functions of `shared/me.ts`
  (`can`, `settingsPageOf`, `systemOf`, each takes the answer of `me` as
  an argument) over the capabilities of the server's field (D32-A), and a
  shared list of the six entries, so that the
  server's ☰ and the ⋯ cannot differ: the entries and their hashes move to
  a module both read;
- the labels are the server page's own keys, which `connect.html` has (all
  texts are in the same six files): no new key but a rule above them;
- an item opens the server as a tap does, at that place: `open(id, url +
  hash)`, where `ServerStore.opening` takes the six hashes of the table
  besides `profile?key=<id>`; the adapter's list and `pages.ts` are held
  equal by a test that reads both, as D10-A's does for the sprite;
- the page behind the hash is the server's: it falls back to the Rooms page
  for a page the session may not see, and the sign-in card shows where the
  session was withheld or has ended;
- the items sit under the ⋯'s own and a rule, for a server whose session is
  held and which answers at an address it may ask (the rule of the next
  paragraph); with none, the ⋯ is as today.

The adapter asks nothing it did not ask: D32-A reads what `Sessions.look`
reads already, over the pinned connection, and at a plain address `look`
asks nothing and answers what the last check found
(`Sessions.kt:461`).
The check's request goes through `ServerApi` with the server's pin and, for a
server with a CA, never with less than the CA (AP ServerTrust, Block 8, #764).

### A code the device took (F6, D31-D)

The server refuses a code it took already with the answer it gives a wrong one,
`2fa_wrong` with `tries` (`second_api.go:432`), and the form's line for it is
`second.wrong` (`second.tsx:335`).
D31-D has the device say what only it knows: that it sent this code a moment
ago and the server took it.

What is recorded, and when:

- a code is recorded where the server took it: the answer to a step that is no
  refusal (the pass, or the next step); never a code sent, never a code
  refused, since a wrong code typed again would read as "used"; a code whose
  answer never came (the connection lost, a 5xx after the server took the
  step) is not recorded, since the device cannot know the server took it: a
  later refusal of it keeps D31-A's line, which names "one used already", and a
  retry in the same flow meets `2fa_not_started`, the step being spent;
- the record is the six digits, per server, with the time of the taking; no
  user is part of it, since the connect page's relay in Kotlin does not know
  the name and a code taken for one user refused for another, within 90 s, is
  one chance in a million; a hash of six digits is undone as fast as the
  digits are guessed, so it adds no secrecy (and, in the page, would make the
  call asynchronous); what protects them is that they live in memory only,
  and for 90 s;
- it stops counting 90 s after the taking: the server takes a code of the
  steps now-1 to now+1, 30 s each (`totp.go:108-111`), so 90 s after the
  taking no step matches the code any more, whichever of the three it was;
  at most 16 entries are kept, the oldest dropped;
- only a TOTP code is recorded, six digits once the spaces are left out as
  `totp.Check` leaves them out; a recovery code works once for good, so "used
  a moment ago" would say the wrong thing of it, and its refusal keeps D31-A's
  line;
- where the server refuses with `2fa_wrong` a code that is on the record, the
  line is `second.used`, with the tries left: the server counts it as a wrong
  try, which the line does not hide;
- a code of an earlier step than the last one taken (`step > last`, which
  `totp.Check` also refuses) is not on the record unless this device took it,
  and keeps D31-A's line, which says "or one used already".

Where a TOTP code is sent, and which records:

- the `CodeForm` (`second.tsx:316`) draws the code step of the sign-in card
  (a server's page, in a browser and in the app), of the password dialog on a
  server's page (`askCode`, `WithPassword`'s `ask`) and of Store login on the
  connect page.
  It sends through `AskHost.send` (`POST api/v1/login/second`; on the connect
  page the bridge's `proofSecond`, which `askHost` calls for Store login and
  for the dialog's code step alike), and records, in `post`'s success and in
  the `2fa_wrong` branch;
- `login.js`'s `currentPassword` (`askCode` with an empty `pending`) also
  draws it: `CodeForm` answers the code as typed (`second.tsx:327-330`), and
  the change sends it as `currentCode`, refused with `2fa_code_wrong`; the
  record sits in `post`'s success, so this branch records nothing;
- `WithOneTimeCode`'s factor code (`passwordask.tsx:370`, `POST
  me/second-factor` with `factor_code`, the bridge's `oneTimeCode` in the
  app, `2fa_code_wrong`, `second_unlock.go:128`), My profile's
  `FactorQuestion` (`profile/Factor.tsx:67`, which serves every change of the
  factor, the provider switch (`putProviderFactor`) too, not only Off),
  `shared/factor.tsx` and the unlock of a limited session
  (`signin/Unlock.tsx`) send a TOTP code through their own requests and are
  refused with `2fa_code_wrong` and `factor.wrongCode`: none records, none
  was found by the round, and the record's two calls would serve them, which
  is the owner's to ask for;
- `SetupForm`'s first code is a new secret's (`LastStep` 0) and is never "used";
  `SetupCodeForm`'s one-time code is not a TOTP code (`2fa_setup_code_wrong`).

Where the record lives:

- in a browser, a module variable of the web page's host (`index.ts`,
  `setWebHost`), lost at a reload: never `localStorage` or `sessionStorage`;
- in the app, the bridge, in memory: the connect page and a server's page are
  two pages, so a code the server's sign-in took can be refused at Store login
  (the owner's F6 path) and the page's own memory would not know it.
  On the connect page the bridge relays `proofSecond` itself, so Kotlin
  records the code on its success and, on its `2fa_wrong`, checks it: the
  refusal reaches the page with `used: true` among its params (as `tries`
  does, `stepFailed` of `connect.js`) where the code is on the record, and the
  connect page calls nothing new.
  Only a server's page, whose sign-in the WebView sends itself, needs two
  calls: `codeTaken(code)` after a request the server took and
  `codeWasTaken(code)` after a `2fa_wrong`, both for the server the app
  opened.
  `Bridge` hands the calls and the relay to one class, `TakenCodes`, that
  takes a clock and nothing else: no store, no file, never `toJson`, nor a
  log; it answers only a boolean, and only to a page that holds the code
  already.
  The record is per server, 16 entries at most for each, so one server's page
  cannot push another's out.
  An app before the calls leaves a server's page to its own memory, as a
  browser does (the page asks for the call, as `docs/app.md` says of every
  later one).
- Who may call: `Origins.allowed` refuses a call missing from its lists
  (`serverCalls`, `connectCalls`, `Origins.kt:76-85`); the two calls go into
  `serverCalls` alone.
  `Origins.caller` gives `SERVER` only to the opened origin's main frame, and
  the call is keyed to `opened.id`, so a page reaches only its own server's
  record: codes that server took and the page knows already.

The refusal's line is chosen in the form: the sync refusal of the connect
page (`used` in the params) at once; on a server's page in the app
`codeWasTaken` answers asynchronously while the form's refusal callback is
synchronous, so the form returns `true` at once, empties the field, and sets
its line when the answer comes, a sequence number keeping a late answer from
overwriting a newer line.

### The version check (D30)

Three numbers exist today:

- the bridge's contract version, `massimo.version`, which is `12` on `main`
  (`bridge.js:77`, AP ServerTrust Block 10); the app's connect page is bundled
  with the adapter, so the two are the same number, and the server's page
  tests for calls rather than for a number (`docs/app.md`, "A later version
  adds calls and fields; the page tests for what it uses");
- the server's release, `version` of `/healthz`, which the probe reads
  already (`ProbeResult.version`) and shows in Server info;
- the server's `features`, name and `MAJOR.MINOR` (`server.go:1642`), of which
  the app reads `key_proof` alone.

The server has no number of its own today for the app versions it works with.
What the owner described, a server that names a minimum and a maximum, needs
one: the contract number, which the server's maintainers can raise.
A `max` cannot be set honestly: a server cannot know at its release that a
later contract breaks it; contracts only add calls, and the page tests for
calls, so a `max` that is set is a false alarm.
So the range is a `min`: the lowest contract version at which the server's page
works as it is meant to.
It can name an app that breaks only if the contract number rises with every
app release that changes what the app asks of a server or what a page of it
needs; today it rises for bridge changes only.
Block 22 writes that rule into `docs/app.md`, where the number's history is, and
into `app/README.md`, and tests in Go that `min` is not above the number of
`bridge.js`.

The reverse, an app that needs a newer server than it finds, is what the app
alone can know.
D30-A holds it as the features the app needs, which the server's `/healthz`
already lists and whose list grows with the server's API (`features` rises
with a route; the app names a feature when it starts to need it, and today
none is required, so the list begins empty); C's release constant was not
taken.

The owner asked whether the server's announcement, which the app may ignore,
is enough; D30-F answers it.
The server's own page runs in the app and sees the bridge's number
(`massimo.version`: `bridge.js:77` sets it for the connect page and a server's
page alike), so the page can compare it with `min` and say "Update the app"
itself.
It is the server's own code, which an app cannot skip, and it serves an app
released before Block 22, which ignores the field.
The page's place for it is the top of `<main>`, where the failed sign-ins'
notice, the kept changes' and the open server's warning are (`index.html`, one
slot each, each a part mounted by `mounter`): a new slot `#app-old-slot` and a
part of the header's that draws the shared `Notice` (`badge.tsx`).

`min` has one source, the Go constant behind the field of `/healthz`.
The page reads it from the answer `header.js` `checkVersion` fetches already
(it reads `version`, `password_reveal` and `common_passwords` from the same
answer), and the app from the probe, so no second copy exists to differ.
The other way, a constant generated into the page with a Go test that the two
agree, has a second copy, a generator step and a test, for nothing the field
does not give.

The fields belong to `/healthz`, which is open (`api-v1.md`, "GET /healthz")
and is not part of the signed answer: that is its own request,
`POST /api/v1/server-proof` (AP ServerTrust, Block 6).
So they are read where the TLS is not proven, a plain address or an address the
system's authorities vouch for, and anyone on the way can write them.
The rule: the version check only shows a message; it never allows, loosens or
hides anything, and no step of the app asks it.
A forged "Update the app" is a nuisance, a forged answer that fits hides a
warning that only helps; neither opens or closes a connection.
The app reads them from the probe's answer, in `Prober.interpret`, beside
`version`, and the server's page from the `/healthz` answer it fetches.
AP ServerTrust's #764 (merged) added the row's "plain" badge (`rowBadge`) and
the "not private" line of Server info, and Block 22's badge and line go beside
them; its `unreached` result is the kind of answer that carries none.
The probe clears them wherever it clears the rest of an answer that cannot be
believed: for any answer that is not `ok`, and where a redirect that was not
followed is stripped (`Prober.kt:274`).

### The new texts

Every text of Blocks 15 to 22 in English, for the gate; each pull request
brings the five other languages.

| Key | Where | English |
|---|---|---|
| `back_again` | Android string, Block 15 | Press Back again for the server list |
| `link_unhandled` | Android string, Block 19 | No app on this phone opens this link. Enter the key shown above in your authenticator app instead. |
| `factor.openApp` | the page, Block 19 (was "Open in the authenticator app") | Add to an authenticator app on this device |
| `second.wrong` | the page, Block 17 with D31-A, the line of every refusal but a code this device took (was "Wrong code. Tries left: {tries}") | Wrong code, or one used already: each code works once; for the app's code, wait for its next one. Tries left: {tries} |
| `second.used` | the page, Block 17 with D31-D, a code this device took a moment ago | This code was used a moment ago. Each code works once: wait for your authenticator's next code. Tries left: {tries} |
| `connect.state.updateApp` | the row's badge, Block 22 | Update the app |
| `connect.state.serverTooOld` | the row's badge, Block 22 | This server is too old for this app |
| `connect.info.updateApp` | Server info, Block 22 | This server needs a newer version of this app. Update the app. |
| `connect.info.serverTooOld` | Server info, Block 22 | This server is too old for this app: it lacks {features}. |
| `notice.appOld` | the server's page in the app, Block 22 (D30-F) | This app is older than this server needs. Update the app; until then some things may not work. |

Blocks 16, 18, 20 and 21 add no text: Block 20 reuses the server page's own
`nav.*` labels.

### Collisions

- ReviewTwo's H7 (the move sheet) and M60 (Add leaves a saved server as it
  is) are on `main`: the move sheet stays in Back's list (Block 3).
- H6/H10 are open (above, "Not this plan's"); Block 3 takes dialogs
  generically, so a sheet they add joins Back without a change here.
- SecondFactor (#660, on `main`) is the base of Block 5: `passwordask.tsx`
  and `second.tsx` grew the code way and steps that answer a further step.
- AP MobileApp's #689 (MobileApp.D194-D, with MobileApp.D189-A and
  MobileApp.D190-B) fills the trust sheet's compare paragraph
  (`#fp-compare`, `connect.fpCompare` with `{command}`) at each `askTrust`,
  beside Block 1's copies there; whichever of #689 and Block 1 merges
  second takes the other in.
- The cog `.server-cog` that Block 12 removes is clicked by 42 lines of
  `test_connect.py`, `EmulatorTest.kt` (`openSettings`) and `CodesTest.kt`
  (its private `settings`); the sign-in icon `.server-signin` is read by 10
  lines of `test_connect.py`; the panel's Remove section
  (`.server-remove`, D23-A) is read by `ListTest.kt` (95), `SessionsTest.kt`
  (83) and 21 lines of `test_connect.py`.
- AP Dropdowns' Blocks 20 and 21 are merged (#747, #746): Blocks 15, 16 and 18
  wait for nothing of theirs.
- AP UiCleanup (v1.2 on `main`: Blocks 1 to 4 merged as #745, #749, #751 and
  #774, Block 9 as #778, Block 12 as #776; Blocks 5 to 8, 10, 11 and 13 open):
  - Block 4 changed what the connect page's toast is: the list `#toasts`,
    `say(text, {kind})` in place of `say(text, {bad})`, and a twelfth entry of
    the app's bundle, `toast`.
    Blocks 15 and 19 show no toast of the page (their toasts are Android's) and
    do not meet it.
  - Block 9 (#778) gave every icon-only button a tooltip (`data-tip`):
    `Dropdown` takes `icon`, which `Dots` passes, so the ⋯'s summary has it.
    The tooltip is no box of the popup stack and does not count for the app's
    Back.
    It changed no line a v1.4 block changes: Block 21 moves the ⋯'s frame and
    keeps the summary and its `data-tip`, and Block 15's `closeTop` never sees
    the tooltip.
  - Block 12 (#776) is F9: `profile/Factor.tsx` and `test_second_factor.py`;
    Block 17's cases are new tests in the same file.
  - Block 5 (the lines the plain scripts write) changes `components.js`,
    `src/index.ts`, `src/connect.tsx` and `connect.js`; Blocks 10 and 11 (the
    toast column and the open pile) `connect.html`, `connect.js`, `popup.ts`,
    `float.tsx` and `style.css`; Block 13 `help.tsx` and `style.css`.
  - Block 6 (errors drawn by hand) changes `shared/passwordask.tsx` and
    `shared/second.tsx` (their error lines: in `CodeForm` the `<p
    class="small bad second-error">`, line 349), Block 7 `shared/password.tsx`,
    Block 8 (header levels) `connect.html`, `connect.js` and `style.css` (the
    app's server tile an `h3`).
  - Where a v1.4 block only shares a file with one of these, it does not wait:
    whichever merges second merges `main`.
    The pairs: Block 15 and UiCleanup's Block 5 share `src/index.ts` (Block 15
    adds one registration) and Block 15 only reads `popup.ts`; Block 16 and
    Block 6 share `passwordask.tsx`, Block 6 changing the error line beside the
    line Block 16 changes; Block 17 and Block 6 share `second.tsx`, Block 6
    changing how `CodeForm` shows its error (the line under `setError`) where
    Block 17 chooses the text, so the pair may touch neighbouring lines and the
    builder who merges second re-applies his change on what the first left;
    Blocks 18 and 20 share `connect.js` with Blocks 5, 8 and 10, and
    `connect.tsx` with Block 5; Block 21 shares `style.css` with Blocks 8, 10,
    11 and 13; Block 22 shares `connect.js` with Blocks 5, 8 and 10 and
    `index.html` with Block 10 (other lines: its sprite and the toast column's
    place).
    Block 17 shares `passwordask.tsx` with Block 16 and UiCleanup's Block 6
    (the dialog hands the form its `wait`), `src/index.ts` with Block 15 and
    UiCleanup's Block 5 (the web host), `connect.js` with Blocks 5, 8 and 10
    (`askHost`), `Origins.kt` with Blocks 19 and 20 (the call lists), and
    `Bridge.kt` with Block 20.
    None of them changes the same lines as a v1.4 block but that pair, to this
    plan's reading; a builder who finds one waits for it.
- AP ServerTrust (v1.3 on `main`; the session answered on 2026-12-16):
  - Blocks 1 to 10 and 12 are merged; #764 (Block 8), #768 (Block 10), #772
    (Block 9) and #771 (Block 12); Block 10's second part (#775) is the app's
    host page.
    Block 11 (the password confirms the server at the first sign-in) is not
    started and waits for the roadmap's item 22; it builds on Block 16's kept
    password.
    Block 13 (`MainActivity`'s WebView set-up, `Prober.kt`, `Addresses.kt`,
    `Bridge.kt`) comes after a trial.
    No block of v1.4 waits for ServerTrust any more.
  - What Block 8 and Block 10 changed in the files v1.4 meets: `Prober.kt`
    (`unreached`, the plain-HTTP rule), `connect.js` (`probeServer`,
    `fillRow`'s "plain" badge, `fillServer`'s "not private" line, the Add form
    that takes a link, Server info's link), `connect.tsx` and `connect.html`,
    `strings.xml`, `fake_bridge.js` and `docs/app.md`; Block 10 added the
    bridge calls `readLink`, `followLink`, `takeLink` and `appLink` and the
    event `link`.
  - Block 19 and ServerTrust's Block 10 share the tap rule in
    `shouldOverrideUrlLoading` (`MainActivity.kt:674`):
    `Origins.handsOn` (`Origins.kt:66`) passes a link to the app's host or
    `massimo:` to Android only with `hasGesture()` and not `isRedirect`, and
    leaves `external()` (824) as it is, which drops `massimo:` by its list of
    schemes.
    Block 10 landed first, so Block 19 takes `otpauth` into `handsOn` and into
    `external()`'s list, one rule with one test, not a second case.
  - ServerTrust's Blocks 4 to 10, 12 and 13 must land in one release.
    Blocks 8, 9, 10 and 12 are merged, so Blocks 17 to 22 ride in the release
    that takes them, or the next if that is cut first (their fragments then go
    to `CHANGELOG.d/0.20`).
  - The bridge's contract version is 12 on `main` (ServerTrust Block 10), and
    12 is not released: no `v0.19` tag exists, `CHANGELOG.md` has 0.19 under
    "Unreleased", and `maint/0.18` carries 7.
    Block 17 adds two calls (`codeTaken`, `codeWasTaken`), and Blocks 18, 20 and
    22 each add a field or an accepted value; all four come within 12 with no
    new number while it stays unreleased, as Blocks 12 and 13 came within 10
    and Block 10 itself within 11's successor; if 12 is released before one of
    them merges, that block takes 13.
    Block 17's two calls (on a server's page alone) share `bridge.js`,
    `Bridge.kt` and `Origins.kt` with Block 20, whose field `capabilities` is in
    `Bridge.kt`'s server JSON, and `docs/app.md` and `fake_bridge.js` with
    Blocks 18, 20 and 22; Blocks 18 and 22 change neither `bridge.js` nor
    `Bridge.kt`.
    No order among them: whichever merges second merges `main`.
  - `/healthz` is not covered by the signed answer (its own request,
    `POST /api/v1/server-proof`): Blocks 18 and 22 read it where the TLS is not
    proven, and what they read may only show a message or an eye, never allow
    or loosen anything; the server's own page reads `min` from the same answer
    (Block 22).
    ServerTrust agreed to the eye on 2026-12-16, with two bounds (Block 18).
  - A request the app sends with a session goes through `ServerApi` with the
    server's pin and the checks of today: nothing held over plain HTTP, and a
    server with a CA never with less (Block 20).
- AP SecondFactor (v1.19, open) owns the server's answers for a code
  (`2fa_wrong`): Block 17 changes none of them, D31-B not being taken.

## Implementation Plan

Each block: a Sonnet sub-agent builds it on a branch of its own from
`origin/main`, an Opus sub-agent reviews it, then the commit, the checks
(`commit-msg.sh`, `changelog.sh check --staged`, `reflow.sh --check`,
`GUIDELINES/shared/tools/check`, each by its exit code), the push and the
pull request.
The owner merges; CI is watched with `gh run watch`.
Local tests are focused, at `nice -n 10`, with `MASSIMO_ENV_FILE=/dev/null`;
UI tests only of the files a block touches; the whole suite and the
emulator are CI's.
Every new text has its key in all six `ui/i18n/<lang>.json`.
Every block carries its `CHANGELOG.d` fragment, runs `make ui` (the guard
from Block 2 on), and updates `docs/app.md` and `docs/ui.md` where it
changes what they say.
No build runs `./gradlew --stop`.

Order: Blocks 1, 2 and 10 are independent; Blocks 3 and 4 need neither
1 nor 2; Blocks 5, 7 and 8 need Block 2; Block 5 follows Blocks 3 and 4
and lands before 0.19 is cut; Block 11 follows Blocks 2 and 3; Block 6
follows Blocks 3 and 11; Block 12 follows Blocks 4 and 6; Block 9 follows
Block 1; Block 13 follows Block 5; Block 14 follows Block 12 and AP
Dropdowns' Block 19.
A block starts from `origin/main` once the blocks it needs, and the plan's
revision that describes it, are merged.
v1.1 rode in Block 1's pull request: Block 2, unchanged since v1.0,
started before that merge and cited v1.0.
v1.2 rode in Block 12's pull request (#714), which started from
`origin/main`, Blocks 1 to 11 merged.
Blocks 13 and 14 were built and merged before their text, at the owner's
word; v1.3 records them as merged.
Thirteen pull requests into `main`: Blocks 3 and 4 in one, a commit each;
every other block alone.

v1.4 (2026-12-16) adds Blocks 15 to 22; it was written on `main` at the merge
of #767 and is brought to `main` as of #778 (2026-12-17), with the owner's
answers of that day.
Order of Blocks 15 to 22: AP ServerTrust's #764 and Block 10 are merged, so no
block waits for ServerTrust.
Blocks 15, 16, 17 and 19 are independent of each other; Block 16 comes before
ServerTrust's Block 11, which builds on the kept password.
Block 18 comes before Block 22 (both change `Prober.interpret`); Blocks 20, 21
and 22 are otherwise independent of each other and of Block 18.
Block 17 now adds two bridge calls and Kotlin, so it shares `bridge.js`,
`Bridge.kt` and `Origins.kt` with Block 20 and `docs/app.md` and
`fake_bridge.js` with Blocks 18, 20 and 22; none of them waits for it, and
whichever merges second merges `main`.
A block shares files with AP UiCleanup's open blocks (Collisions) and does not
wait for them: whichever merges second merges `main`.
Each starts from `origin/main`, and merges `main` again where a block it shares
a file with lands first.
Blocks 17, 18, 20 and 22 each touch the bridge's contract: 12 is current and
unreleased, so they come within it, and take 13 only if 12 is released first
(Collisions).
v1.4 rides in the pull request of the first of Blocks 15 to 22 that starts,
as v1.1 and v1.2 rode in theirs, and is not pushed alone (a plan's first
revision only is).

### Block 1: The certificate's fingerprint copies, on Info and on the trust sheet

- `fillCert`: beside each `.cert-fp`, `.cert-fp-old` and `.cert-fp-new` a
  copy icon of `components.js` (`copyable` with `copyIcon`), copying the
  colon form that `showFingerprint` keeps; the element itself keeps the
  bare fingerprint and its `<wbr>` breaks, which `KeepTest.kt` and
  `test_connect.py` read.
- The trust sheet (`#fp-dialog`, `askTrust`): the same beside `#fp-new`
  (D5-B).
  `showBubble` puts its bubble into `document.body`, under a modal
  `<dialog>`'s top layer: inside the sheet the copy says so where it can be
  seen.
- `docs/app.md`: Info and the trust sheet.
- No Kotlin change.

**Verification:** `test_connect_certificate` and
`test_connect_fingerprint_sheet` click each copy and read the clipboard,
in their four cases; `go test ./internal/server -run 'TestUI'`.

### Block 2: The app's bundle takes no global of the web page

- `minuteNow`, `windowNow` and the clock's timer move out of `shared/data.ts`
  into a module of their own, which `badge.tsx` and the other importers
  take; `data.ts` stays the web page's, imported first by `index.ts`.
- What `Field` and `Notice` reach leaves the page's globals (Analysis):
  `help.tsx` takes the help's opener from a host that `index.ts` registers
  (on the app's page there is none, and its fields carry hints, not help);
  `fmtShortTime` moves into shared TS where the plain scripts reach it too,
  or reaches the part through the host; no copy of it.
- The guard in `tools/uibundle` (D16-A, Analysis), described in
  `tools/uibundle/README.md`.
- `connect.html`'s sprite gains `icon-eye`, `icon-eye-off`, `icon-dice`,
  `icon-info`, `icon-help` and `icon-check`, copied from `index.html`, for
  the parts of Blocks 5, 7 and 8.
- D10-A: a Go test beside `ui_test.go` that each symbol both `index.html`
  and `connect.html` hold has the same path data, and that each `icon-…`
  or `mark-…` name in `connect-parts.js` is a symbol of `connect.html`.
- `ConnectPageTest`: `MassimoParts.confirm` is a function in the WebView.
- `docs/ui.md`: the clock's module, the help's host, and the rule that the
  app's bundle takes no web-page global, now enforced; `docs/app.md`: the
  build refuses one.

**Verification:** `make ui` and `make ui-check` pass; a scratch import of
`Field` into `connect.tsx` passes the guard, and one of `askPassword` fails
it, naming its globals (both shown in the pull request, not committed);
`go test ./internal/server -run 'TestUI'`; the web page's UI tests of the
help, the notices and the minute, chosen by grep, in their four cases; the
emulator on CI.

### Block 3: Back closes what is open, told over the bridge, and Cancel has a label

- `popup.ts` exports the count of open boxes still in the page, the close
  of the top box (Escape's path, the focus given back as Escape gives it,
  a held box left open, D13-A) and a listener of the stack.
  The stack takes the shared `Modal` (`dialog.tsx`) too, so that Block 5's
  dialog and, later, the sheets join Back.
- `connect.tsx` puts them on `MassimoParts` (`open`, `closeTop`, `watch`).
- AP MobileApp's F53 (MobileApp.D187-A, MobileApp.D188-A, Analysis): the
  page keeps no history entry of its own.
  `connect.js`: `anyOpen` counts the boxes too; `syncBack` runs on `watch`
  and on each open and close, and tells the app over a new bridge call
  whether anything is open (the ☰, a box, a dialog, the fingerprint sheet,
  the move sheet of H7, a panel, the settings' question).
  A new event `back` from the app closes the top layer (a box before the
  panel under it, D3-A; a held box stays, D13-A), and the page tells its
  state again.
  The history path goes: the entry's push and take-back, `onPopState`,
  `keepHash`'s use there, `BACK_MS`, `awaitTouch` and `BACK_READY_MS`.
- Kotlin (`MainActivity`, `Bridge`): while the list is shown, the back
  callback is on exactly while the page's state says something is open,
  and sends the event; `doUpdateVisitedHistory` and `onPageFinished` leave
  it to that state, which is reset to closed at each `onPageStarted`; on a
  server's page the callback stays `canGoBack()`.
- The contract goes to version 10: `bridge.js`'s `api.version` and the new
  call, `Origins.kt`'s `connectCalls` (the list's page alone) with
  `OriginsTest`, a "Version 10 adds …" paragraph and the event in "The
  events" of `docs/app.md`; `fake_bridge.js`'s `contract` default, with a
  case at version 9.
- `fake_bridge.js` keeps the state and sends Back as the app does.
- `Question` takes an optional `no` label (D4-A) and an option that gives
  its escape button the focus (D14-A); the handle's `Confirmation` passes
  both.
- `docs/ui.md`: `Question`'s options, `popup.ts`'s exports, the entries of
  `MassimoParts` (it holds more than `confirm`); `docs/app.md`: the
  handle's entries, the bridge's new call and version, Back.

**Verification:** `test_connect_back` through the fake bridge's Back: a
box opened through the handle closes and the panel under it stays; a held
box stays; App settings with the ☰ over them, Back, Back, and both are
closed; `test_connect_asks_in_the_shared_box` for the `no` label and the
focus; in their four cases.
Emulator (CI): `ListTest` presses the system Back with App settings open
and the ☰ over them, twice, the list still shown, and a third Back leaves
the app; the same with a server's settings; the list opened by
`#app-settings` and by `#settings=<id>`, and after `openApp`'s
`replaceState`, Back closes the panel.
`ListTest`'s `assertTrue(canGoBack())` (74) and its waits on `back.ready`
and the entry go; `TapTest`'s `assertFalse` (114, 120) stay.
Phone check (the owner's): App settings open, the ☰ over them, Back, Back;
the same with a server's settings; the settings' question with a second
Back.

### Block 4: Forget login and Sign out of all ask, and the page's questions float

- `turnOff` and `signOutAll` ask through `MassimoParts.confirm`, a warning
  each (N2, N3); new keys `connect.loginOffQuestion`,
  `connect.signOutAllQuestion`.
  The app's sign-out of one server asks nothing, as before.
- D22-A: the Login tab's "Turn off" is "Forget login…", and its question
  and outcomes say "forget"; the keys `connect.loginOff*` keep their
  names, their texts change in six languages, and so does
  `connect.removeQuestionLogin` ("turned off first"); `docs/app.md`'s
  "Turn off" lines and `docs/ui.md`'s (4120, 4146, 4169) follow.
- Remove server (A1), Forget all (A2, from the ☰) and the unsaved settings
  (A3) move to the handle, each a warning.
  A3 says "Stay" (`leave.stay`) and gives it the focus (D14-A); asked by
  Back, its anchor is the panel's `×`.
  The other four give the action the focus (Dropdowns.D15-C).
- A Turn off button removed by `fillLogin`'s redraw takes its box with it.
- `askInCard` and `#servers-ask` go (`back.ask` went with Block 3);
  `confirmBox` and `confirmInPlace` leave `components.js` with the CSS only
  they use, `.panel.confirm-box` (D11-A); `.float.confirm-box` and `.confirm-text`
  are the shared `Question`'s and stay.
- Kotlin: a `confirm()` helper in `EmulatorTest.kt` clicks the floating
  box's Yes; `ForgetAllTest`, `SessionsTest` (Yes before the biometric
  prompt), `CodesTest` and `HeldTest` use it; `ListTest` opens a question
  (without `touch()`, since Block 3), presses Back, and the question closes
  while the panel stays.
- `docs/app.md`: the confirmation table; "The page's own questions … still
  ask in the page" goes.

**Verification:** about ten cases of `test_connect.py` (remove, forget all,
discard, forget login, sign out of all), each answered No and Yes, in their
four cases; the androidTests on CI.
Phone check (the owner's): a question near the bottom of the screen, Back
with a question open, Back on a held question, a rotation, the keyboard
open, a question while a probe answers.

### Block 5: The server's password dialog, with the second factor's code

- The host of `passwordask.tsx`, `second.tsx` and `setupcode.tsx`
  (Analysis): `prove`, `send`, `oneTimeCode`, `skew`, `inApp`, `ways`, the
  second factor's flag and the sign-out check; the web page's ways that
  the app does not answer (`first`, the provider's start, a step's
  sign-out, `loadMe`) are reached through the web's host alone.
  After it, those files reach no page global, and the guard passes with
  the dialog in the app's bundle.
- The web's host is registered by `index.ts`; the app's is passed with
  each ask, `MassimoParts.askPassword(params, host)`.
- `connect.html` holds `<div id="password-ask"></div>`; `connect.js` loses
  its own dialog and its `password-ask*` lookups, and keeps the bridge's
  proof (`makeProof`) as the host's `prove`.
- Back reads the dialog through Block 3's `open`/`closeTop`; a held dialog
  is not closed, and the app stays (D13-A).
- D15-B: the second factor's flag from `GET /api/v1/me` with the server's
  held session; the code way's call with that session as its bearer.
- Kotlin: `ServerApi.proofFinish` hands a pending step on instead of
  throwing; a new call `proofSecond` (`POST /api/v1/login/second` at the
  probe's address, with the pinned fingerprint, a 401's params kept, a
  further step taken); the calls of D15-B (`GET /api/v1/me`,
  `POST /api/v1/me/second-factor`); their bridge entries, `can`,
  `Origins.kt`, `OriginsTest`, `ServerApiTest`.
- `fake_bridge.js`: `proofFinish` answers a step as Kotlin does, and relays
  the new calls.
- The fragment goes under Added: no release carries the bug.
- `docs/app.md`: the bridge table, Store login with a second factor and
  with one-time codes; `docs/ui.md`: the dialog's host.

**Verification:** `test_connect_store_login_asks_the_password` on the
shared dialog's selectors; new cases for a user with a TOTP factor (a code,
a wrong code with its tries left, a recovery code), for a user without a
password (the next code shown once), and for Back with the dialog open and
held; `test_connect_certificate`; the web page's password-dialog tests,
chosen by grep, since its host changes; `ServerApiTest`, `OriginsTest`;
the guard passes.
Phone check (the owner's): Store login for a user with a second factor.

### Block 6: The ☰ is the shared menu, and every version row copies

- `connect.tsx` draws `Dropdown`, `MenuItem` and `VersionRow` into a
  container of `connect.html`; the `Dropdown` keeps the id `servers-menu`
  with its `summary` as a direct child.
  `renderMenu` writes their state as a signal (Sign out of all possible, a
  login kept, exit, the version); the actions come back as callbacks.
  Add and App settings left the ☰ with Block 11.
- `VersionRow` takes the version and its copy's name (the app's version,
  `connect.version`; the server's page passes its own).
- MobileApp.D193-A: `VersionRow` always copies; its `copy` option goes, so
  that the sign-in card's ☰ (`signin/Card.tsx`) copies too (AP MobileApp's
  F56), and the
  app list's version row is a `VersionRow`.
- `splitVersion` moves into shared TS: `server.tsx`, `SysInfo.tsx` and
  `signin/Card.tsx` import it; `header.js`'s definition and its line in
  `header.d.ts` go; `test_system_info.py` stops reading the global.
- The ☰ floats on `popup.ts`, so Back closes it as the top box (Block 3).
- Forget all and Sign out of all are drawn in TSX, as the server's ☰ draws
  "Forget key", with the same classes.
- The ids `menu-sign-out-all`, `menu-forget-all`, `menu-exit`,
  `menu-version`, `menu-version-row`, `menu-version-sep` and the `hidden`
  the tests read stay, or the tests (`test_connect.py`, `ListTest.kt`)
  change with the block.
- `dropdown` and `placeMenu` leave `components.js` (D11-A); `menuArrows`
  stays; `popup.ts`'s path for plain menus goes where nothing else uses
  it.
  `Asking`'s `toggle` hook for `details.menu` and the line in `connect.tsx`
  "the connect page's ☰ is not one" go; `connect.js`'s lookups of the ☰
  go.
- The contract's sentence "and those of the connect page by
  `components.js`, which makes them" (`GUIDELINES/project/_CONTRACT.md`)
  is rewritten, a minor version of the contract, with `AGENTS.md` and
  `GUIDELINES/README.md` regenerated; the pull request names it for the
  owner.
- `docs/ui.md`: `dropdown`'s row, `VersionRow`, `splitVersion`;
  `docs/app.md`: the ☰.

**Verification:** `test_connect_list_menu`, `_menu_and_add_card`,
`_back`; `test_system_info.py`, the server page's ☰ tests and the sign-in
card's ☰, chosen by grep; in their four cases; `ListTest`, `ForgetAllTest`
on CI.
Phone check (the owner's): the ☰ open, Back; the version copied, with its
toast and the ☰ closed, from the sign-in card's ☰ in a browser and in the
app, the signed-in ☰ and the list's ☰.

### Block 7: One shared typed-id confirmation

- `TypedConfirm` in `shared/`, out of `signin/KeepOpen.tsx`: the warning,
  the id to copy, the field, the button off until the two are equal by a
  predicate the caller passes (`KeepOpen`'s `sameAddress` stays in
  `signin/store.ts`), the hint; `KeepOpen` takes it and keeps its own
  `askLogin` call.
- The take-on (`takeOnBox`) draws it through a handle.
- `docs/ui.md`: its row; `docs/app.md`: the handle's entry.

**Verification:** `test_keep_open.py` and
`test_connect_another_server_answers`, under the `guard` fixture, in their
four cases.

### Block 8: The Connection form and its tabs on the shared parts

- `TextField`, `Select`, `Switch`, `FormFooter` and `useDraft` replace the
  form's `fieldRow`, `switchEl` and `formFooter` rows and
  `connectionDiffers`, `takeKept` and `markConnection`.
  `formFooter`, `formEl` and `submitButton` leave `components.js` where
  they lose their last user (D11-A); `fieldRow`, `switchEl` and
  `numberInput` stay, the week programme's kit.
- `Tabs` gains a mark slot (the disk mark and the dot), ids and
  `aria-controls`; the class `server-tab`, `data-tab` and
  `.server-section[data-section]` with `hidden` stay for
  `EmulatorTest.kt`'s `section`.
  The panel keeps opening at a tab given, the way in of Block 12's items
  (D19-A).
- The contract's "the connect page's own inputs aside"
  (`GUIDELINES/project/_CONTRACT.md`) is rewritten, a minor version, as in
  Block 6.
- `docs/ui.md`: `Tabs`' mark and ids; `docs/app.md`: the form.

**Verification:** the settings cases of `test_connect.py` (`_settings`,
`_sections`, `_kept_meanwhile`, `_width` and the rest that open the form),
in their four cases; the web page's tab tests, chosen by grep; the
androidTests on CI.
Phone check (the owner's): the form edited while a probe answers, Back with
a change kept.

### Block 9: Info's facts in the shared list

- Info's rows (the server's name, version and node; the certificate's
  subject, dates and fingerprints) are drawn by `KvList` through a handle.
  `KvList` grows a node as a value and a class per row, so that the
  fingerprints keep their copy (the shared `CopyIcon`) and `<wbr>` breaks,
  and the classes the tests read (`.cert-fp`, `.cert-subject`,
  `.server-version`, `.server-node`) stay.
- `connect.js`'s lookups of Info's rows go; `.fp-row` goes where its last
  user moves (the trust sheet keeps it until it moves).
- `docs/ui.md`: `KvList`'s value and class.

**Verification:** `test_connect_certificate`, `test_connect_info_server`
and `test_connect_another_server_answers`, in their four cases; the web
page's `KvList` users, chosen by grep.

### Block 10: A new password's repetition hides while the eye shows it

MobileApp.D191-A, placed here by MobileApp.D192-B; independent of the
other blocks; on the app's page too once Block 5 brings the password
dialog there.

- `NewPassword` (`shared/password.tsx`, one eye for both fields): while the
  eye shows the password, the repetition is hidden and not required, and
  `NewPassword` keeps its value equal to the password through the pair's
  setter, so that each caller's own `newPasswordProblem` passes unchanged;
  when the eye hides the password again, the repetition comes back empty
  and required.
- Its users, each unchanged: the first owner's card (`signin/Owner.tsx`),
  Change password (`profile/Profile.tsx`), `shared/passwordask.tsx` and
  `shared/second.tsx`.
  A new user's password (`admin/Users.tsx`) is a single field, not the
  pair.
- `docs/ui.md`: `NewPassword`'s row.

**Verification:** `test_password_eye.py` and the UI tests of the four
users, chosen by grep: the pair submitted with the password shown and the
repetition hidden; the eye closed again, the repetition empty and
required; in their four cases.

### Block 11: Servers, Add server and Settings are page links

D20-A; after Blocks 2 and 3, and before Block 6, so that the ☰ is built
once.

- A shared row of page links, out of `chrome/Bar.tsx`'s `page-switch` (a
  button per page with its icon and `.page-link-label`, `aria-current` on
  the page shown, the labels' width); `Bar.tsx` takes it.
- `connect.tsx` draws it through a handle in place of the Servers card's
  title: Servers (`icon-servers`), Add server (`icon-plus`), Settings
  (`icon-cog`).
  Servers is the first page once a server is saved, Add server while none
  is; ↻ stays with Servers, on its page alone.
- The Add a server and App settings cards are the pages of their links:
  their own title and `×` go; the core card stays where it is.
- The ☰ loses Add and App settings (`menu-add`, `menu-app`,
  `menu-app-sep`); `ListTest.kt` and `test_connect.py` change with it.
- Back on Add server or Settings shows Servers: Block 3's state counts a
  page other than the first as open.
- The list opened at `#app-settings` (`openAppSettings`, `APP_HASH`, kept
  across the activity made anew) shows the Settings page.
- `connect.html`'s sprite gains `icon-servers`, copied from `index.html`.
- `docs/app.md`: the list's page links; `docs/ui.md`: the shared row.

**Verification:** `test_connect_menu_and_add_card`, `_list_menu`, `_back`
and the App settings cases, chosen by grep; the server page's settings-bar
tests, chosen by grep; in their four cases; the androidTests on CI.
Phone check (the owner's): the links at 390 px in each language, Back from
Add server and from Settings, a first start with no server.

### Block 12: A server's row has a ⋯ menu

D18-A with D21-A, D22-A and D23-A; after Blocks 4 and 6.

It builds on what is merged since v1.1: Block 6's list ☰
(`MassimoParts.menu`, `src/listmenu.tsx`, with a handle `button()`);
Block 8's `toggleSettings(id, tab)`, which shows the tab on an open panel,
the way in of the ⋯'s Stored logins, Server info and Settings items;
Block 11's pages, the rows being on the Servers page; Dropdowns' `dots.tsx`
and `shared/handover.ts` (`useHandover`, `useFocusReturn`, AP Dropdowns'
Block 13, #707), and `MenuItem`'s `blank`.
`handover.ts` serves Remove: its Yes takes the row while the focus is in
its ⋯, and `useHandover` gives the focus on; the row's handle is unmounted
before `renderServers` removes the `li`.

- Each row ends in the shared `Dots` (`dots.tsx`), drawn by a handle of
  `connect.tsx` per row, giving `button()` as the ☰'s handle does (the
  anchor for `MassimoParts.confirm` and the focus target of
  `closeSettings`), redrawn by `fillRow` with an open ⋯ kept open, in
  place of the cog (`.server-cog`) and the sign-in icon (`.server-signin`).
  A long press opens the ⋯, where it opened the settings: `Dots` has no
  `open` prop, so through its `<details>` (`summaryRef`) or a prop added.
  The row's tap opens the server as before.
- Their users change with them: `fillRow` (the cog's `aria-expanded`, the
  sign-in icon's `hidden`), `closeSettings` (the focus back on the ⋯'s
  button, which `test_connect_back` asserts), the `tpl-server` template,
  the items' classes for the tests,
  the rows' rules in `style.css`, and `docs/app.md`'s lines on the row's
  sign-in icon.
- Its items, by what the app holds for the server (D21-A):
  - a login kept or a session held: "Open as {user}", its icon saying how
    Open goes: the fingerprint where the phone asks first, the key where a
    kept login opens at once, the person where a held session does; the
    user is the session's where the app holds both; a long name ends in
    "…"; then "Sign in another way…" (`icon-signin`), the server opened at
    its sign-in card (`{signIn: true}`);
  - neither: "Sign in…" (`icon-signin`), as the row's tap;
  - "Sign out" (`icon-signout`) where a session is held: the session ends,
    a kept login stays;
  - "Forget login…" where a login is kept, without an icon, like
    Delete and Revoke there, with `MenuItem`'s `blank`, since this ⋯'s
    other items have icons: Block 4's question, from the ⋯ (D22-A);
  - Stored logins (`icon-id`), Server info (`icon-info`) and Settings
    (`icon-cog`): the panel at the Login, Info and Connection tab, through
    the tabs as they are (Block 8 keeps the way in, D19-A);
  - Remove server… (`icon-trash`, which the owner named for it in D18-A,
    unlike the server page's Delete): Block 4's question, a warning, from
    the ⋯ (D23-A): the panel's Remove section goes, with its users
    (`.server-remove`, which `ListTest.kt`, `SessionsTest.kt` and
    `test_connect.py` read; grep them), the tests' path to Remove being the
    ⋯.
    Leaving with it: `connection.tsx`'s `fillRemove` option and
    `.server-remove-box`; `connect.js`'s `fillRemoveBox` and `fillRemove()`;
    `.server-remove-hint`, its rules in `style.css`, and the keys
    `connect.removeHint` and `connect.removeHintLogin`; `test_connect.py`'s
    reads of `.server-remove-box` and `.server-remove-hint`.
    The question's text (keys and sessions left, D142-A) moves to the ⋯
    item's question.
  - A failure of Sign out, Forget login… or Remove from the ⋯ goes to the
    toast (`say(…, {bad: true})`, as Sign out of all does), since
    `signOut`, `turnOff` and `forgetLogin` report it in the Login line
    through `showResult(msg, …)`, and the ⋯ has no `msg`; the ⋯ shows its
    work with `Dots`' `busy`, not with `whileBusy` on a button.
- How Open goes is the app's rule (`Opening.kt`: the phone's setting, a
  kept login, a held session, an owed trade asked with the key, D166-A),
  which the page cannot rebuild from `login`, `ask` and `session` of the
  server's state; the bridge gives the rule's answer as a field of each
  server, within the bridge's version 10, no new number, since 10 is
  unreleased (as Block 5's calls came; maint/0.18's bridge is 7;
  `_CONTRACT.md` is not bumped), in `Bridge.kt`'s server JSON beside
  `Opening.of`, with `docs/app.md`, `bridge.js` and `fake_bridge.js`.
  An app before 10 has no such field: "Open as {user}" then draws `blank`,
  with no icon of how.
- `connect.html`'s sprite gains `icon-fingerprint`, `icon-user` and
  `icon-id`, copied from `index.html`, and `icon-trash`, new, drawn in the
  sprite's style and held by `connect.html` alone.
- New keys for the items, in six languages.
- `EmulatorTest.kt`'s `openSettings` and `CodesTest.kt`'s `settings` open
  the panel through the ⋯; `ListTest`'s
  `backClosesAQuestionAndTheSettingsUnderItStay`, which opens Remove's
  question in the panel to show that the panel stays (D3-A), takes a
  question that stays in the panel: Forget login… of the Login tab;
  `test_connect.py`'s uses of `.server-cog` go through one helper.
- `docs/app.md`: the list's rows, the confirmation table's "its button in
  the settings", and the Remove section's lines (grep "Remove" and
  "sign-in icon"); `docs/ui.md`: `Dots` on the app's page and the Remove
  box.

**Verification:** new cases of `test_connect.py` for each holding (none, a
session, a login, both; the phone asking first or not): the items, their
icons and names, each item's action; the long press; the settings cases
through the helper; in their four cases; the androidTests on CI.
`OpeningTest` and `ServerStoreTest` for the new field.
Phone check (the owner's): the ⋯ of each kind of row at 390 px in each
language, a long user name, "Open as" with the fingerprint asked, Forget
login… and Remove server… answered No and Yes.

### Block 13: Store login warns of a clock off the server's, and a user with both factors is tested

D25-A: Block 5's two carried points; after Block 5.

- `ServerApi`: a pending step carries `skew`, the server's clock less the
  phone's in ms as the answers' Date noted it (`Proofs.offsetMs`, new, 0 by
  default; `LoginProofs` gives `KeyProof.offsetMs`), for `proofFinish` and
  for a further step of `proofSecond`.
  The field is within the bridge's version 10, unreleased: no new number,
  no change of the contract.
- `connect.js`: the app's host keeps the step's skew and its `skew()`
  gives it, so that the shared second step shows its note as on a server's
  page.
- `fake_bridge.js`: the step carries the config's `skew`, by server id.
- `helpers.py`: `enrol_factor`, which `factor_user` and the new
  `code_factor_user` (a user without a password who has a factor) share;
  `conftest.py`: `api_call` takes a proof.
- `docs/app.md`, `docs/ui.md`, `docs/ui-testing.md` and Block 5's
  fragment, under Added.
- Left out: the web page's sign-in has no case of a user with both factors
  either, and none is added.

**Verification:** `ServerApiTest` for the field; the Store login cases of
`test_connect.py` at a skew of 2 minutes (the note shows), of -20 s and of
none (no note), and for a user with both a TOTP factor and one-time codes,
signed in with the app's code and with a recovery code;
`test_second_factor.py`'s case that uses `factor_user`; in their four
cases; the androidTests on CI.
Phone check (the owner's): Store login of a user with a second factor, on a
phone whose clock is off by more than 30 seconds, shows the note, and none
with the clock right.

### Block 14: A server's row in the app is the shared list row, its ⋯ right-most

D27-D with D28-A; after Block 12 and AP Dropdowns' Block 19 (#723), which
built `RowHead` and `ListRow` (`src/shared/listrow.tsx`).

- `src/rowmenu.tsx` becomes `src/serverhead.tsx`: `MassimoParts.serverHead`
  draws `RowHead` (its main part a "button") as elements, with Block 12's
  items, their icons, `busy` and the hand-over kept, in place of
  `MassimoParts.rowMenu`.
- `connect.html`'s `tpl-server` is a `li.server-row` with one
  `div.server-head`; `connect.js` mounts `serverHead` on it, wires the tap
  as an action, and hands the name, the address and the badges over as
  data.
- A long press, a contextmenu from inside `button.server-open`, still opens
  the ⋯; the hand-over's dots selector follows the new head.
- `style.css`: `.server-open`'s own layout, `.server-where`,
  `.server-badges` and `.server-menu-host` go for the part's `.list-row-*`;
  the ⋯ stays as tall as the row, centred, right-most.
- D28-A: `MassimoParts.rowHead` and its page-script cases go;
  `mountRowHead` and what served only it leave `listrow.tsx`, and
  `test_list_row.py` is deleted.
- The classes the Android tests read stay (`server-row`, `server-open`,
  `server-menu-btn`, `server-menu-<item>`), and so do `server-name` and
  `server-where` for the UI tests and the styles: no Kotlin changes.
  `RowHead` and `ListRow` are otherwise untouched.
- The icon has the label "Server" (`connect.info.server`) until the part
  draws an unlabelled icon as decorative (Analysis, the open point).
- `docs/app.md` and `docs/ui.md`: the app's server row draws `RowHead`
  through `serverHead`, and `rowHead` is gone; Block 12's fragment names
  the new look.
- The badges are data (`RowBadge`) that `serverHead` draws with the shared
  `Badge`: `stateBadge` and `fillRow` call `badgeEl` no more, and it stays
  in `components.js` with no caller (Analysis, an open point).

**Verification:** `test_connect.py`'s `row_menu`, `list_and_open`,
`connect_settings` and `remove_server_asks` cases, which read the badges in
the head's button (`wait_state`), and a new case, `row_head`: the shared
head, the ⋯ beside the button, a server named by its address shown once, a
long name with badges at 390 px, and a redraw by a probe while the ⋯ is
open; in their four cases; `make ui`, `make ui-check`, and the Go tests of
`TestUI`, `TestConnectSprite` and `TestSharedParts`; the androidTests on CI.
Phone check (the owner's): each server row shows the servers icon, the name
with its badges, the address under them and the ⋯ right-most, as tall as the
row.
A tap opens the server; a long press opens the ⋯.
With a long name and a session, the ⋯ stays right-most.

### Block 15: Back on a server's page closes what is open, and leaving asks twice

F1, F2, F3 and D29-A, in one block: all three change the one place that
answers Back on a server's page (`MainActivity`), and the toast is useless
without the close before it.
After nothing.
It changes `src/index.ts` as UiCleanup's Block 5 does, and reads `popup.ts`,
which UiCleanup's Block 11 changes (whichever merges second merges `main`;
Block 9, which changed it too, is merged, #778).

- `src/index.ts`: `register("closeTop", closeTopPopup)` and its type in the
  page's parts, as `connect.tsx:263` has it.
  `docs/ui.md`: the entry.
- `MainActivity.kt`: `handleOnBackPressed` for a server's page (line 285)
  asks the page first, `web.evaluateJavascript` with the script of the
  Analysis (a constant), and on any answer but `true` goes to the step.
  `followBack` (519): the callback is on for every server's page (`shown` is
  a server's origin), not while `canGoBack()`, so that a server opened at the
  start with no list behind it (`openAtStart`) closes its ☰ on Back too, and a
  leaving Back there loads the list after the toast.
  Where `shown` is null the callback is off.
- `ServerBack.kt` (new): the decision with the clock passed in: closed, go
  back inside the server, leaving armed (the toast), leaving again within
  `BACK_AGAIN_MS` = 2000 (go, or load the list), disarmed by any history change
  and by a close; one ask at a time with a sequence number that drops a late
  answer; `BACK_ASK_MS` about 400; the second Back timed at its press; a newer
  toast cancels the older; three `true` answers in a row within `BACK_AGAIN_MS`
  skip the ask (a page that always answers `true` must not trap the user).
  Whether Back leaves is read from `web.copyBackForwardList()` (no entry
  before the current one, or one that is not of `bridge.opened`'s origin).
- The toast: `Toast.makeText(…, R.string.back_again, Toast.LENGTH_SHORT)`;
  the text in "The new texts", six `res/values*/strings.xml`.
- `docs/app.md`, "Back": the paragraph's "On a server's page the callback stays
  on while the WebView can go back" is replaced by the callback being on for
  every server's page, the script, the step and the toast.
- `CHANGELOG.d/<line>/Changed/claude-apppages-server-back.md`, the line being
  the one the block ships in (0.19, or 0.20 where it misses 0.19).

**Verification:**
`tools/ui-test/test_server_back.py` (new), under the `guard` fixture, in the
four cases: on the web page `MassimoParts.closeTop()` answers `false` with
nothing open; with the ☰ open it closes it and answers `true`, the focus on
the ☰'s button; with a question open (Forget key) the box closes and the page
stays; with a modal dialog open it closes it; with a held box it answers `true`
and the box stays.
`ServerBackTest` (JVM, no Android) for each state of `ServerBack`, a late
answer, the third `true` in a row, and the second Back's press time.
Emulator (CI), a new `ServerBackTest.kt` beside `TapTest`: a server opened with
the list behind it, the ☰ opened, system Back, the ☰ closed and the page still
shown; Back with nothing open, `ServerBack` armed and the page shown; a second
Back, the list; a server opened at the start with no list behind it, the ☰
opened and Back: the ☰ closes and the app is still in front; a page of ☰
shown (Log) and Back, the Rooms page, no toast.
The toast on screen is the phone check's, unless UiAutomator is steady with it.
Phone check (the owner's), signed in, on the sign-in card, and with the server
opened at the app's start: the ☰ open, Back closes it; a question open, Back
closes it; Back with nothing open shows the toast, a second Back within two
seconds shows the list; a page of ☰ and Back.

### Block 16: The password dialog keeps a wrong password, masked and selected

F5.
After nothing; ServerTrust's Block 11 builds on it, and UiCleanup's Block 6
changes the same file.

- `shared/passwordask.tsx` (`WithPassword`, 238): the wrong password stays in
  the field and the field is selected, `input.current?.select()` after the
  focus, so that typing replaces it and an arrow key edits it.
  The error line is as before.
- The field is masked after the submit: `PasswordInput` hides a shown
  password at every submit in a capture listener (`password.tsx:785-795`,
  D24-C), so after a wrong password the field is masked, and the eye still
  offers to show it.
  The block keeps that and tests it.
- The form comes back from the code step with `input.current` null at the
  catch, where only the focus effect runs: that effect selects the password too
  (`useEffect` on `code.wait`), so the kept password is selected there as
  well.
- The dialog is one for both pages (the web's `askPassword`, the app's Store
  login), so one change serves both.
- The second step's forms keep emptying a wrong code (`second.tsx`): a code is
  typed anew, and it stays so.
- `docs/ui.md`: the dialog's row.
- `CHANGELOG.d/<line>/Changed/claude-apppages-wrong-password-stays.md`.

**Verification:** `test_password_ask.py` and
`test_connect_store_login_asks_the_password` (`test_connect.py:3751`), in
their four cases: a wrong password answered with the error line, the field
holding the same password, masked, with the selection spanning it; the eye
offers to show it and shows it; the next typed key replaces it; and after a
wrong code step and back, the same.
Phone check (the owner's): Store login with a wrong password, typed over at
once, and with the eye used before the submit; and with a password manager
filling the field (Dropdowns' open D65, the password box in the app's WebView
with a password manager, rides here).

### Block 17: A TOTP code used once is tested, and one this device took says so

F6, D31-D (the owner, 2026-12-17), with D31-A's line for every other refusal.
After nothing; independent.
It adds two bridge calls to a server's page and a relay in Kotlin, so it shares
`bridge.js`, `Bridge.kt` and `Origins.kt` with Block 20, `docs/app.md` and
`fake_bridge.js` with Blocks 18, 20 and 22, and `askHost` of `connect.js` with
UiCleanup's Blocks 5, 8 and 10: none waits for it, and whichever merges second
merges `main`.
It shares `second.tsx` with UiCleanup's Block 6, which changes how `CodeForm`
shows its error, and `passwordask.tsx` with Block 16 and Block 6 (Collisions).
The bridge's contract: Collisions' rule (within 12 while it is unreleased).
The owner's retry with a code of a later step is still open and changes
nothing here: it decides only whether the cause is the replay guard, which the
trace says it is.

- The record and the line (Analysis, "A code the device took"):
  `shared/second.tsx`'s `CodeForm` tells the host the code was taken where
  `send` answers with no refusal, and in the `2fa_wrong` branch chooses the
  line: `second.used` with the tries where the refusal carries `used: true` or
  the host says the code was taken, else `second.wrong` as before
  (`second.tsx:335`; the field is emptied and the focus returns as before, and
  the third wrong code still ends the step with `second.spent`).
  The host's answer may be asynchronous: the form returns `true` at once and
  sets the line when it comes, a sequence number keeping a late answer from
  overwriting a newer line.
  Only six digits, spaces left out, are recorded: a recovery code never.
- `shared/host.ts`: `AskHost` gains `codeTaken(code)` and `codeWasTaken(code)`
  (boolean, or a promise of one), both optional.
  The web page's host (`index.ts`, `setWebHost`) answers them: in a browser a
  `Map` in memory (never `localStorage` or `sessionStorage`), entries stop
  counting 90 s after the taking, are purged at each call, at most 16; in the
  app it calls the bridge where `massimo.codeTaken` is there, else it keeps its
  own.
  The connect page's host (`askHost`, `connect.js`) answers neither: Kotlin
  does (below).
- The bridge: `Bridge.kt` records a code in `proofSecond`'s success and, on its
  `2fa_wrong`, adds `used: true` to the refusal's params where the code is on
  the record, in `TakenCodes`, a new class that takes a clock and nothing else
  (`TAKEN_MS` 90 000, at most 16 entries per server, cleared with the bridge at
  `close()`).
  `bridge.js` gives a server's page `codeTaken(code)` and `codeWasTaken(code)`,
  which `Bridge.kt` keys to `opened.id`; `Origins.serverCalls` gains both, and
  `connectCalls` neither (`OriginsTest`, as Block 3 did for `backOpen`).
  `TakenCodes` is never given to `ServerStore`, a file, `toJson` or a log.
- `second.wrong`'s new text (D31-A, the line of every refusal but the one of a
  code this device took; it is the line for a wrong recovery code too, the code
  form taking both, AP SecondFactor D65-A) and `second.used`, in the six
  language files ("The new texts").
- `fake_bridge.js`: kind `server` gets both calls, with the same rule on the
  page's own clock, so that `page.clock` moves it; kind `connect`'s
  `proofSecond` records on success and adds `used: true` to a `2fa_wrong` for a
  code on the record, as Kotlin does.
- `docs/app.md`: "Where the bridge exists" adds the two calls to the server
  page's list, the relay's `used`, and the rule that a code is held in memory
  for 90 s and never written; `docs/ui.md`: the form's two lines.
- Not built: a record for the forms refused with `2fa_code_wrong` (Analysis,
  "A code the device took"); the owner may ask.
- `CHANGELOG.d/<line>/Changed/claude-apppages-code-used-once.md`.

**Verification:**
- `test_second_factor.py`, four new tests, no helper (`totp_code(secret,
  offset)` is pure: a test keeps the string and sends it twice), in their four
  cases:
  - signs in with a code at the card, signs out and signs in again with the
    same code within its step: the line is `second.used`, one try is spent
    (`tries` left 2), and the code of the next step passes;
  - a wrong code sent twice: `second.wrong` both times, never `second.used`;
  - the used code sent again after a 90 s jump of the page's clock (`own_page(
    clock=True)` installs it before the page loads; the server still refuses
    the code, and after the jump `serverSkew` makes the form show
    `second.skew`, which the test expects): `second.wrong`, the record being
    over;
  - a recovery code taken and sent again: `second.wrong`.
- The app page's half, with the fake bridge of kind `server`: a code taken
  calls `codeTaken` (`bridge_calls`), a `2fa_wrong` asks `codeWasTaken`
  and shows `second.used` when it answers `true`, and with a bridge without
  the calls the page's own memory serves.
- `test_connect.py`: Store login through the fake bridge (which relays the real
  server), in their four cases: a code taken, sent again: `second.used`; a wrong
  code sent twice: `second.wrong`.
- Kotlin: `TakenCodesTest`: a code counts at 89 999 ms and not at 90 000, per
  server, the cap per server, cleared by `clear()`; the class takes a clock and
  nothing else, so it has nothing to write; `proofSecond`'s success records and
  its `2fa_wrong` carries `used`; `OriginsTest`: the two calls allowed from a
  server page's main frame and from nowhere else.
- `TestSecondStepWindow` passes unchanged.
- Phone check (the owner's, his F6 path): a code the server's own sign-in has
  just taken, sent at Store login: the line `second.used`; a wrong code twice:
  the wrong line; the same used code after 90 s: the wrong line; the next
  code passes.

### Block 18: The app's password dialog has its eye, from the server's `/healthz`

F4.
After nothing (#764 and Block 10 are merged); before Block 22, which changes
`interpret` too.
It shares `connect.js` with UiCleanup's Blocks 5, 8 and 10, and
`src/connect.tsx` with Block 5, and merges `main` after any that lands first.
The bridge's contract: Collisions' rule (within 12 while it is unreleased).

- `Prober.interpret` (`Prober.kt:411`) reads `password_reveal` into
  `ProbeResult.passwordReveal` (a nullable boolean: an `ok` answer without the
  field is what a server before the setting says, which the web page reads as
  on; any answer that is not `ok`, and a redirect that was not followed and is
  stripped at `Prober.kt:274`, carry none) and `toJson` writes
  `password_reveal`.
- `connect.js`: the probe keeps the field of the answer of the address the
  password goes to, and the password dialog's host (`askHost`) hands it to the
  dialog at every opening: a registered part `MassimoParts.reveal`
  (`connect.tsx`, `register("reveal", …)`, setting the signal of
  `shared/password.tsx:61`, which starts `null` in the connect bundle and is
  one global for all servers), to the probed value, and to off where there is
  none (no probe answered, or the answer is stale).
  ServerTrust's two bounds, agreed on 2026-12-16:
  - the value is never stored with the server: only the current answer
    counts, and the default is off, no eye;
  - the value comes from the address the password actually goes to, never from
    another address of the server probed beside it.
- Why an unsigned `/healthz` may set the eye: ServerTrust's rule is about what
  the app sends and what it accepts, and the eye does neither; it shows the
  user their own typing.
  The field is not unchecked either: over `https://` the probe reads
  `/healthz` only after its certificate check, and the server's own page reads
  the same unsigned `/healthz` in the same WebView to show its eye.
  A forged `true` only lets the phone's user see what they typed.
  ServerTrust agreed on 2026-12-16.
- `fake_bridge.js`: the probe result carries `password_reveal` by server.
- `docs/app.md`: the probe result's table (a row), Store login's dialog; the
  rule that the field only shows or hides the eye.
- The contract: a field of the probe result (Collisions).
- `CHANGELOG.d/<line>/Fixed/claude-apppages-eye-in-the-app.md`.

**Verification:** `ProberTest` for the field, present as `true`, as `false`,
missing in an `ok` answer, and cleared on a failed answer and on a stripped
redirect; `test_connect_store_login_asks_the_password` with a server whose
setting is off (no eye) and on (the eye shows, and reveals the password), a
server not probed (no eye), and the address the password goes to answering
differently from the other (its own value counts), `guard` fixture, in their
four cases.
Phone check (the owner's): Store login on a server whose `auth.password_reveal`
is on shows the eye, and on one with it off shows none; with a password manager
(Dropdowns' open D65 rides here).

### Block 19: The app hands the authenticator link to Android

F8.
After nothing; Block 10 landed first.
Changes `strings.xml`, which Block 15 also changes (merge `main` after it).
The tap rule is ServerTrust's: `Origins.handsOn` (`Origins.kt:66`), called in
`shouldOverrideUrlLoading` (`MainActivity.kt:674`) before `external()`.
`otpauth` joins that rule and `external()`'s list: one rule, one test.

- `MainActivity.external()` (824) and its caller `shouldOverrideUrlLoading`
  (664): the schemes `external()` passes are `http`, `https`, `mailto` and
  `otpauth`, decided by a function of `Origins` that a JVM test can call
  (`Origins.externalScheme`).
  `otpauth` starts the activity as ACTION_VIEW only for a tap, by
  `Origins.handsOn`, whose test for "a link the app itself takes" gains
  `otpauth`: `request.hasGesture()` and not `request.isRedirect`, since
  `shouldOverrideUrlLoading` also gets scripted navigations and redirects, and
  an intent must not start without the user.
  The BROWSABLE category the others have stays (whether the owner's app
  declares it for `otpauth` is not known); where no app takes the link
  (`ActivityNotFoundException`) the app's own toast says so (the text in "The
  new texts").
  No package-visibility entry is needed: `startActivity` of an implicit intent
  needs none, only a query does.
- `shared/factor.tsx:38`: the link's text says what it does and names no
  product, for any device (`factor.openApp` is the server page's text in every
  browser), the text in "The new texts".
  A browser opens it where an app has registered the scheme, as before.
- The `href` stays `otpauth://totp/…`: `test_second_factor.py:403` reads it.
- `docs/app.md`: the links the app passes on; `docs/ui.md`: the link's text.
- `CHANGELOG.d/<line>/Fixed/claude-apppages-otpauth-link.md`.

**Verification:** `OriginsTest` for the schemes (`otpauth://totp/…` passes,
`javascript:`, `intent:`, `file:` and a missing scheme do not) and, with
Block 10's cases for `handsOn`, for `otpauth` (a tap passes; no gesture, or a
redirect, does not start); the web page's `test_second_factor.py` cases that read
`.factor-link`, in their four cases, for the text; the emulator (CI): a tap on
the link with no app installed shows the toast, the page stays.
Phone check (the owner's): the link in My profile's setup opens the
authenticator the owner uses (KeePass), or the toast where none takes it.

### Block 20: A signed-in server's ⋯ offers the server's pages

F7, D32-A (the owner, 2026-12-17).
After nothing (#764 and Block 10 are merged).
It shares `connect.js`, `docs/app.md` and `src/connect.tsx` with Block 18 and
with UiCleanup's Blocks 5, 8 and 10 (`connect.tsx`: Block 5):
whichever merges second merges `main`.
The bridge's contract: Collisions' rule (within 12 while it is unreleased).

- One shared list of the server page's entries and their hashes
  (`chrome/pages.ts`'s `MENU_PAGES`, `PAGE_VIEWS`, the capability tests of
  `shared/me.ts`), read by the server's ☰ and by the app's ⋯, so that they
  cannot differ.
  The tests of `shared/me.ts` read `mode` with `capabilities` (with no mode
  `can` answers true for all): the field carries `mode`, or the page builds
  `{mode: "users", capabilities}`, since a session is held in users mode only.
- Kotlin: `Checked` keeps the capabilities `GET /api/v1/me` answers
  (`ServerApi.Me`, `whoami`); `Sessions` hands them on; `Bridge`'s server JSON
  carries `capabilities` beside `session` and `opening`, an array, read only,
  never kept, absent where the session has not been checked yet, so that the
  page draws no server item for it (D32-A).
  The request is the session check's, which goes through `ServerApi` with the
  server's pin and the checks of today: nothing is held over plain HTTP, and a
  server with a CA is never reached with less.
- `ServerStore.opening` takes the six hashes of the Analysis' table beside
  `profile?key=<id>`; `OriginsTest` and `ServerStoreTest`.
- `src/serverhead.tsx`: the ⋯ draws, under its own items and a rule, an item
  for each page the session may open, with the icons of the server's ☰
  (`icon-log`, `icon-cube3d`, `icon-cog`, `icon-tool`, `icon-info`,
  `icon-user`), the labels of `nav.*`; a tap runs `open(id, url + hash)`,
  as the row's tap would with that place, the opening rule (the fingerprint
  first where the phone asks) unchanged.
  `connect.html`'s sprite gains the icons it lacks
  (`TestConnectSpriteMatchesIndex`).
- `connect.js`: the row's state hands `capabilities` to the head.
- `fake_bridge.js`: `capabilities` by server; `open` takes the hashes.
- `docs/app.md`: the server field, "A server's row", `open`'s fragments and
  the contract's paragraph; `docs/ui.md`: the shared list.
- `CHANGELOG.d/<line>/Added/claude-apppages-server-pages-in-the-menu.md`.

**Verification:** `test_connect.py` (a case
`test_connect_row_menu_offers_the_servers_pages`, in the four cases):
a viewer sees Log, System info and Personal settings, an operator also
Maintenance (operators have `backup`), an owner all six,
a server with no checked session none, each item opens the server at its
hash through the fake bridge; the tests that count the ⋯'s items follow;
`ServerStoreTest`, `OriginsTest`, `SessionsTest` for the field; a Go test that
the adapter's hash list and `pages.ts`'s are equal; the emulator (CI) opens a
server at `#log`.
Phone check (the owner's): the ⋯ of a signed-in server at 390 px in each
language shows the items its session may open, each opens the server at its
page; a server signed out shows none; an expired session opens the sign-in
card.

### Block 21: A server's ⋯ sits inside its row's frame

F12.
Styles only.
Changes no `connect.js`; the ⋯'s items float, and the summary's height does
not change, so it need not wait for Block 20.
It waits for nothing: it shares `style.css` with UiCleanup's Blocks 8 to 11 and
13 and merges `main` after any that lands first.
UiCleanup's Block 9 (#778, merged) gave the ⋯'s summary, an icon-only
`summary` of `Dropdown` (`Dots` passes `icon`), a tooltip: `data-tip` in place
of a `title`, and no selection or callout on a `summary[data-tip]`.
Block 21 keeps that attribute and the summary as the element the tooltip is
set on, only moving its frame; the row's open button has its name as a word
and keeps its `title`.
The verification shows the tooltip above the ⋯ at 390 px (a hold of 0.5 s on
the ⋯ shows it; a long press on the row's open button still opens the ⋯, two
different elements).

- `style.css`: the frame (border, radius, fill) goes to `.server-head`; the
  open button (`.server-open`) and the ⋯'s summary
  (`.server-head > .list-row-head > details.dots > summary`) lose their own
  frames; the ⋯ is the right end of the head, as tall as the row, set apart by
  a hairline or by space (settled by the screenshots in the pull request); the
  hover and the open states of each part show inside the frame.
- Left as they are: the tap, the long press, `server-row`, `server-open`,
  `server-menu-btn` and `server-menu-<item>`, the badges, and `list-row-*`,
  which the shared row's other users keep.
- `docs/ui.md`: the app's server row.
- `CHANGELOG.d/<line>/Changed/claude-apppages-row-frame.md`.

**Verification:** `make ui-screenshots` of the list at 390 px and 1100 px, in
the four cases, with a short and a long name, badges that wrap and a session;
the existing row cases (`test_connect_row_menu_follows_what_the_app_holds`,
`test_connect_row_head_is_the_shared_list_row`) stay green, with their axe
checks.
Phone check (the owner's): each row shows one frame, the ⋯ at its right end,
as tall as the row; a tap opens the server and a long press opens the ⋯.

### Block 22: The app and a server's page say what cannot work together, before a step fails

The owner's request of 2026-12-16; D30-A and D30-F (the owner, 2026-12-17).
After Block 18 (both change `Prober.kt` and `docs/app.md`); #764 and Block 10
are merged.
It shares `connect.js` with UiCleanup's Blocks 5, 8 and 10, `index.html` with
Block 10 (other lines), and `chrome/index.tsx` and `signin/Card.tsx` with
none: whichever merges second merges `main`.
The fields are read where the TLS is not proven, so they only show a message
(Analysis).
The bridge's contract: Collisions' rule (within 12 while it is unreleased).

- Server: `/healthz` gains `app_contract: {"min": n}` (`server.go`, the handler
  at `GET /healthz`, line 1642), from one constant of `internal/server`: the
  one source of `min`.
  A Go test holds `min` at or below the contract version in
  `app/android/app/src/main/res/raw/bridge.js`.
  The first `min` is the lowest contract version at which the server's page
  works as it is meant to, found by reading the page's uses of `massimo.*`,
  and named in the pull request.
  A hidden `serve` option (`-app-contract-min`, and an environment variable
  beside it, as `-common-passwords` has) overrides it for a test server; none
  exists today, so this block adds it.
  `docs/api-v1.md`, "GET /healthz": the field, with the rule that it only shows
  a message.
- The rule that makes `min` true is written into `docs/app.md` and
  `app/README.md`: the contract number rises with every app release that
  changes what the app asks of a server or what a page of it needs, not for
  bridge changes alone.
- The app (A), Kotlin: `Prober.interpret` reads `app_contract.min` into
  `ProbeResult.appMin` (0 for none) and the `features` map into
  `ProbeResult.features`, and `toJson` writes them; no step of the app uses
  them.
  Any answer that is not `ok`, and a redirect that was not followed and is
  stripped (`Prober.kt:274`), carry none.
- The app (A), `connect.js`: `probeState` carries the fields; `fillRow` adds a
  badge (`rowBadge`, the warn tone) "Update the app" below `min`, so that the
  list says it before the server is opened, and "This server is too old for this
  app" where a feature the app needs is missing (the app's list of needs begins
  empty), beside #764's "plain" badge (`connect.js:616`) and "not private" line
  (`connect.js:1460`); Server info gains a line with the same words.
  A tap still opens the server: the message never blocks.
  The app's number is `massimo.version` (12 on `main`).
- The server's page (F), in the app only, where `window.massimo.version` is a
  number: `header.js`'s `checkVersion` hands `app_contract.min` of the
  `/healthz` answer it fetches already to `MassimoParts.chrome.appMin(n)` (a
  signal beside `reveal`, in `chrome/index.tsx`), at each look, so that a server
  restarted with a higher `min` shows it at the next poll; `shared/app.ts` gets
  `appVersion()`.
  A part `header/AppOld.tsx`, in a new slot `#app-old-slot` at the top of
  `<main>` (`index.html`, with the failed sign-ins', the kept changes' and the
  open server's slots), draws the shared `Notice` (`role="note"`) with
  `notice.appOld` while `min` is above the app's number: no Hide, it stays, and
  blocks nothing.
  `<main>` is hidden while signed out (`style.css:198`, `body.signed-out main`),
  and an old app without a held session lands on the card, where it most likely
  fails (`login.keep`, `proof`): so the sign-in card draws the same notice
  (`signin/Card.tsx`, reading the same signal, as it reads the `selfSigned`
  line beside it, `#login-tls`).
  `checkVersion` runs before `loadMeAndPreferences` (`app.js`), so the signal is
  set before the card shows.
  In a browser there is no check.
  Typed with the other bridge fields in `src/plain/app.d.ts`; `docs/ui.md`: the
  notice.
- An app before Block 22 ignores `min` at its row; the server's page still
  tells its user on opening, on the card as signed in.
- The keys of "The new texts" in the six files.
- `fake_bridge.js`: the probe result carries `app_min`, `features`, by server.
  The bridge of kind `server` gives `version: cfg.login ? 2 : 1`
  (`fake_bridge.js:267`), which a real `min` would turn into the notice on
  every in-app page test (about 49 `own_page(app=…)` call sites, and
  `screenshots.py`): the default becomes `cfg.contract || 12` for both kinds
  (the number current when the block merges), and the notice's test sets a
  lower one.
- The contract: fields of the probe result (Collisions).
- `docs/app.md`: the probe result's table, the row, Server info, the server's
  page's notice; `docs/ui.md`: the badge and the notice.
- `CHANGELOG.d/<line>/Added/claude-apppages-version-check.md`.

**Verification:** Go: `/healthz` carries `app_contract`, the override, and the
constant's test; `ProberTest` for the fields present, absent, and cleared on a
failed answer and a stripped redirect; `test_connect.py`, in the four cases: a
server whose `min` is above the app's number shows "Update the app" on its
row and in Info, one without a feature the app needs shows "This server is too
old for this app" (with a need added by the test), one with neither shows
none, a probe that fails shows none; the tap still opens.
The server's page, a new `test_app_too_old.py` with the fake bridge of kind
`server` and `/healthz` answered through `safe_route` with a `min` (as
`test_maint_updates.py` does), in four scenarios: the bridge's `version` below
`min` shows the notice with its words, at `min` none, no bridge (a browser)
none, and an answer with no `min` none; the notice has no Hide and a click
elsewhere leaves it; and the same below `min` on the sign-in card, signed out,
where `<main>` is hidden and the card's own copy shows.
Phone check (the owner's): a test server started with the hidden option set
above the app's number shows the badge in the list and the line in Info, the
tap still opens it, and its page shows the notice, signed in and on the
sign-in card.

### The stop, held

A gate after Block 12, not a block, held on 2026-12-12 and given to the
owner as an evaluation.
It measured what was left of the hand-made parts: `connect.js` was 2,386
lines, 533 of them hand-made DOM that a shared part does or could draw
(the Login section's 134, with no twin, and the rows' badges' 25 among
them); `components.js` 781; `connect.html` 212.
D26-A left the Login section hand-made.
D27-D led to Block 14, the shared list row.
ReviewTwo's H6/H10 is still open, and not this plan's.
v1.4 (2026-12-16) leaves the record as it is.
Block 5's phone check and F6's retry are still open, and Blocks 15 to 22 come
before the retirement.

### Before the retirement

The plan is built to Block 14 and v1.4 adds Blocks 15 to 22; it does not
retire until each of these is settled.

- The owner's phone checks still to do: Block 5's, still open (a wrong code, a
  recovery code, and Back with the dialog open, as its PR said); Blocks 6 and
  13, checked again after Blocks 15 to 19, since F1 to F6 were found in them;
  and those of Blocks 15 to 22 once built.
  Blocks 3, 4, 8, 11, 12 and 14 passed on 2026-12-13.
- F6's retry: Store login with a code of a later step than the server's last
  sign-in (the owner's, still open); Block 17's case shows the cause either way.
- The owner's answers of 2026-12-17 (D30-A and D30-F, D31-D, D32-A) are in;
  Blocks 22, 17 and 20 are written to them.
- Settled on `main` since v1.3: the icon's label (Dropdowns' #727 drew the
  row's icon decorative) and `badgeEl` (removed with no caller left, #734);
  nothing of them is left to carry.
- The retirement comes after Blocks 15 to 22; AP ServerTrust's Blocks 8 and 10
  are merged and no longer a wait.

## Proposed commit messages

- The plan: `chore(aps): +AppPages v1.4, with Blocks 15 to 22`
- Block 1: `feat(app): A server's fingerprint copies from its Info page and
  its trust sheet`
- Block 2: `build(ui): The app's bundle refuses a part that needs the
  server page's scripts`
- Block 3: `feat(app): The phone's Back closes what the list has open,
  however many layers`
- Block 4: `feat(app): Forget login and Sign out of all ask first, and the
  page's questions float`
- Block 5: `feat(app): Store login asks for the second factor's code in the
  server's dialog`
- Block 6: `feat(app): The ☰ is the server page's menu, and every version
  row copies`
- Block 7: `refactor(ui): The typed-id confirmation is one shared part`
- Block 8: `refactor(app): The Connection form is drawn by the shared
  fields`
- Block 9: `refactor(app): Info shows its facts in the shared list`
- Block 10: `feat(ui): A new password's repetition hides while its eye
  shows it`
- Block 11: `feat(app): Servers, Add server and Settings are page links`
- Block 12: `feat(app): A server's row opens, signs in and signs out from
  a ⋯ menu`
- Block 13: `feat(app): Store login warns of a clock off the server's, and a
  user with both factors is tested`
- Block 14: `feat(app): A server's row in the app is the shared list row,
  its ⋯ right-most`
- Block 15: `merge(AppPages/Block-15): Back on a server's page closes what is
  open, and leaving asks twice`
- Block 16: `merge(AppPages/Block-16): The password dialog keeps a wrong
  password, selected`
- Block 17: `merge(AppPages/Block-17): A TOTP code used once is tested, and one
  this device took says so`
- Block 18: `merge(AppPages/Block-18): The app's password dialog has its eye
  from the server's /healthz`
- Block 19: `merge(AppPages/Block-19): The app hands the authenticator link to
  Android`
- Block 20: `merge(AppPages/Block-20): A signed-in server's ⋯ offers the
  server's pages`
- Block 21: `merge(AppPages/Block-21): A server's ⋯ sits inside its row's frame`
- Block 22: `merge(AppPages/Block-22): The app and a server's page say what cannot
  work together, before a step fails`

Pull request titles: `merge(AppPages/Block-<n>): <headline>`; Blocks 3
and 4: `merge(AppPages/Blocks-3-4): Back closes what is open, and Forget
login and Sign out of all ask`.

## Change History

- v1.0 (2026-12-12): first revision, by `PLAN++`, on the analysis of
  2026-12-11 and its review; D1-A, D3-A, D4-A, D5-B, D6-A to D8-A, D10-A
  and D11-A of 2026-12-11, D2-A, D9-B, D12-A, D13-A, D14-A, D15-B and
  D16-A of 2026-12-12; reviewed by an Opus sub-agent before its commit,
  and its findings worked in.
- v1.1 (2026-12-12): by `PLAN++`, with D17-A to D22-A of 2026-12-12 and
  D23 asked; MobileApp.D187-A, MobileApp.D188-A (AP MobileApp's F53),
  MobileApp.D191-A and MobileApp.D193-A taken over;
  Block 3's Back told over the bridge; Block 4's "Turn off" is "Forget
  login…"; Block 6's version row always copies; Blocks 10 to 12 added;
  the NOTE "AppPages v1.0: decisions of 2026-12-12" folded in and removed;
  reviewed by an Opus sub-agent before its commit.
- v1.2 (2026-12-12): by `PLAN++`, with D23-A and D24-C of 2026-12-12 and
  D25 asked; Block 12 made current, on what Blocks 6, 8 and 11 and
  Dropdowns' Block 13 built; the blocks' state (Blocks 1 to 11 merged);
  the run's findings folded in (Analysis, "The run of 2026-12-12"; Block 4
  no longer lists `back.ask`); reviewed by an Opus sub-agent before its
  commit, and its findings worked in.
- v1.3 (2026-12-13): by `PLAN+`, with D25-A, D26-A and D27-D of 2026-12-12
  and D28-A of 2026-12-13; Blocks 13 and 14 added as merged (#716, #724;
  Blocks 1 to 14 are on `main`); the stop recorded as held; the roadmap's
  item 22 named under "Not this plan's"; the run's findings folded in; the
  phone checks and the open points listed before the retirement; reviewed
  by an Opus sub-agent before its commit, and its findings worked in.
- v1.4 (2026-12-16): by `PLAN+`, on the code of `main` at the merge of #767 ("merge:
  maint/0.18 into main, with the discovery sockets' ports in the server's
  tests"); Blocks 15 to 22 added for the owner's
  phone round of 2026-12-13 (F1 to F8, F12) and the version check the owner
  asked for in this plan on 2026-12-16; D29-A of 2026-12-14 recorded, D30 to
  D32 asked; F9, F10 and F11 recorded as not this plan's; each finding read
  again in the code (Analysis), the collisions with AP Dropdowns, AP UiCleanup,
  AP ServerTrust (#764, Block 10) and AP SecondFactor written down with the
  ServerTrust session's answer of 2026-12-16; "The stop, held" and "Before the
  retirement" made current.
  Reviewed on Opus before the gate: three must-fixes (Open at start, the masked
  wrong password, a hash) and sixteen should-fixes worked in;
  D30's options ordered with `min` and the features first (A);
  ServerTrust's answer on the eye and on `external()` written in.
  Brought to `main` as of #773 on 2026-12-17: ServerTrust's Blocks 8 and 10
  merged (contract 12), UiCleanup v1.2 (F9 is its Block 12).
  Brought to `main` as of #778 on 2026-12-17, with the owner's answers of that
  day: D30-A+F, D31-D, D32-A; options D30-F and D31-D added from the owner's
  questions.
  A second Opus review of the owner's answers: two must-fixes (the notice on
  the sign-in card, the bridge's call lists) and the rest worked in.
