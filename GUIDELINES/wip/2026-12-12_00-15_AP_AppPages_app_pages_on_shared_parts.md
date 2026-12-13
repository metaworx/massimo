# AP AppPages v1.3: App pages on shared parts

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

State on 2026-12-13: Blocks 1 (#688), 2 (#690), 3 and 4 (#693), 5 (#704),
6 (#713), 7 (#701), 8 (#706), 9 (#695), 10 (#694), 11 (#703), 12 (#714,
with v1.2), 13 (#716) and 14 (#724) are merged into `main`.
What is left are the owner's phone checks and two open points
(Implementation Plan, "Before the retirement").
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

### Decisions

The owner's, on 2026-12-11 to 2026-12-13; the next is D29.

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
  The fix is the Dropdowns plan's, its PR #727: `RowHead` draws an icon
  without a label as decorative, and the PR drops the app's label too.
  The point closes with its merge.
- Block 14, an open point: with the rows' badges drawn by `Badge`,
  `badgeEl` of `components.js` has no caller left; by D11-A it goes in the
  block that removes its last user, and Block 14 left it: a small change of
  this plan's, with `badge.tsx`'s header comment and `docs/ui.md`'s `Badge`
  row, which name it.
- Block 14: `src/rowmenu.tsx` is renamed `src/serverhead.tsx`
  (`MassimoParts.serverHead`).
  The classes the Android tests read are kept: `server-row`, `server-open`,
  `server-menu-btn` and `server-menu-<item>`.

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

### Before the retirement

The plan is built; it does not retire until each of these is settled.

- The owner's phone checks still to do, each in its block's "Phone check"
  line: Blocks 3, 4, 5, 6, 8, 11, 12, 13 and 14.
  Block 5's check adds: a wrong code, a recovery code, and Back with the
  dialog open, as its PR said.
- The icon's label, which Dropdowns' #727 drops: settled when it merges
  (Analysis, "The run of 2026-12-12").
- `badgeEl`, left in `components.js` with no caller since Block 14 (D11-A;
  Analysis).

## Proposed commit messages

- The plan: `chore(aps): +AppPages v1.3, with Blocks 13 and 14`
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
