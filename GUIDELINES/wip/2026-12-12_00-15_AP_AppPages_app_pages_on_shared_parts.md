# AP AppPages v1.0: App pages on shared parts

## TL;DR

The Android app's own pages (`connect.html`, `connect.js`) take the server
page's shared parts wherever the server's page has a twin, and the app's
Store login learns the second factor's code.

- app's bundle: a web-page global breaks it → the build refuses one
- fingerprint: shown → copies, on Info and the trust sheet
- Back with a question open: closes the panel → closes the question
- Turn off, Sign out of all: at once → ask first; five questions float
- password dialog: the app's copy → the server's, through a host;
  Store login asks for the second factor's code (a bug on `main`)
- ☰, typed-id confirmation, Connection form, tabs, Info's facts: hand
  copies → `Dropdown`, `TypedConfirm`, the fields, `Draft`, `Tabs`,
  `KvList`
- then a stop: the twins left; the list rows and the Login section decided

### Blocks

1. The certificate's fingerprint copies, on Info and on the trust sheet
2. The app's bundle takes no global of the web page
3. Back closes the shared box, and its Cancel has a label
4. Turn off and Sign out of all ask, and the page's questions float
5. The server's password dialog, with the second factor's code
6. The ☰ is the shared menu
7. One shared typed-id confirmation
8. The Connection form and its tabs on the shared parts
9. Info's facts in the shared list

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

The owner's, on 2026-12-11 and 2026-12-12; the next is D17.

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
  as Escape does; the page's history entry is pushed again.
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
  the stop after Block 9 states where it stands.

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
the list rows and their badges, the Login section's lines, the Add card and
the found list, the core card, App settings, the toast and status line,
the no-bridge notice, the pull-down refresh.
After Block 9, only the rows' `badgeEl`/`signEl` and the DOM builders
(`elem`, `button`, `fromTemplate`, `setOff`) are expected to be left of
the hand-made parts; the stop measures it.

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
  (`dialog.tsx`), so Back pushes its entry again (D13-A);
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

### Facts the review corrected

- `menuArrows` stays in `components.js`: the server's ☰ uses it
  (`menu.tsx`).
  `dropdown` and `placeMenu` lose their last user in Block 6 (`menu.tsx`
  passes its own place; `connect.js` alone takes the default).
- `.server-remove-box` is the Remove section's container, not its question:
  it stays.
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
  A synthetic click gives no user activation, so a Back test opens its box
  with `touch()`, a real tap.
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

### Collisions

- ReviewTwo's H7 (the move sheet) and M60 (Add leaves a saved server as it
  is) are on `main`: the move sheet stays in Back's list (Block 3), and the
  trust sheet's wording needs no change for D5-B's copy.
- H6/H10 are open (above, "Not this plan's"); Block 3 takes dialogs
  generically, so a sheet they add joins Back without a change here.
- SecondFactor (#660, on `main`) is the base of Block 5: `passwordask.tsx`
  and `second.tsx` grew the code way and steps that answer a further step.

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

Order: Blocks 1 and 2 are independent; Blocks 3 and 4 need neither;
Blocks 5, 7 and 8 need Block 2; Block 5 follows Blocks 3 and 4 and lands
before 0.19 is cut; Block 6 follows Block 3; Block 9 follows Block 1.
A block starts from `origin/main` once the blocks it needs are merged.
Eight pull requests into `main`: Blocks 3 and 4 in one, a commit each;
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

### Block 3: Back closes the shared box, and its Cancel has a label

- `popup.ts` exports the count of open boxes still in the page, the close
  of the top box (Escape's path, the focus given back as Escape gives it,
  a held box left open, D13-A) and a listener of the stack.
  The stack takes the shared `Modal` (`dialog.tsx`) too, so that Block 5's
  dialog and, later, the sheets join Back.
- `connect.tsx` puts them on `MassimoParts` (`open`, `closeTop`, `watch`).
- `connect.js`: `anyOpen` counts the boxes; `onPopState` closes the top
  box first and pushes the entry again where it closed nothing; `syncBack`
  runs on `watch`; the move sheet stays in the list (H7).
- `Question` takes an optional `no` label (D4-A) and an option that gives
  its escape button the focus (D14-A); the handle's `Confirmation` passes
  both.
- `docs/ui.md`: `Question`'s options, `popup.ts`'s exports, the entries of
  `MassimoParts` (it holds more than `confirm`); `docs/app.md`: the
  handle's entries, Back on a box.

**Verification:** `test_connect_back` with a box opened through the handle
(as `test_connect_asks_in_the_shared_box` opens one): Back closes it and
the panel stays; a held box stays; `test_connect_asks_in_the_shared_box`
for the `no` label and the focus; in their four cases.

### Block 4: Turn off and Sign out of all ask, and the page's questions float

- `turnOff` and `signOutAll` ask through `MassimoParts.confirm`, a warning
  each (N2, N3); new keys `connect.loginOffQuestion`,
  `connect.signOutAllQuestion`.
  The app's sign-out of one server asks nothing, as before.
- Remove server (A1), Forget all (A2, from the ☰) and the unsaved settings
  (A3) move to the handle, each a warning.
  A3 says "Stay" (`leave.stay`) and gives it the focus (D14-A); asked by
  Back, its anchor is the panel's `×`.
  The other four give the action the focus (Dropdowns.D15-C).
- A Turn off button removed by `fillLogin`'s redraw takes its box with it.
- `back.ask`, `askInCard` and `#servers-ask` go; `confirmBox` and
  `confirmInPlace` leave `components.js` with the CSS only they use,
  `.panel.confirm-box` (D11-A); `.float.confirm-box` and `.confirm-text`
  are the shared `Question`'s and stay.
- Kotlin: a `confirm()` helper in `EmulatorTest.kt` clicks the floating
  box's Yes; `ForgetAllTest`, `SessionsTest` (Yes before the biometric
  prompt), `CodesTest` and `HeldTest` use it; `ListTest` opens a question
  by `touch()`, presses Back, and the question closes while the panel
  stays.
- `docs/app.md`: the confirmation table; "The page's own questions … still
  ask in the page" goes.

**Verification:** about ten cases of `test_connect.py` (remove, forget all,
discard, turn off, sign out of all), each answered No and Yes, in their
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
  is not closed, and the entry is pushed again (D13-A).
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

### Block 6: The ☰ is the shared menu

- `connect.tsx` draws `Dropdown`, `MenuItem` and `VersionRow` into a
  container of `connect.html`; the `Dropdown` keeps the id `servers-menu`
  with its `summary` as a direct child.
  `renderMenu` writes their state as a signal (a server saved, Sign out of
  all possible, a login kept, the settings, exit, the version); the
  actions come back as callbacks.
- `VersionRow` takes the version and its copy's name (the app's version,
  `connect.version`; the server's page passes its own).
- `splitVersion` moves into shared TS: `server.tsx`, `SysInfo.tsx` and
  `signin/Card.tsx` import it; `header.js`'s definition and its line in
  `header.d.ts` go; `test_system_info.py` stops reading the global.
- The ☰ floats on `popup.ts`, so Back closes it as the top box (Block 3).
- Forget all and Sign out of all are drawn in TSX, as the server's ☰ draws
  "Forget key", with the same classes.
- The ids `menu-add`, `menu-sign-out-all`, `menu-forget-all`, `menu-app`,
  `menu-exit`, `menu-version`, `menu-version-row`, `menu-version-sep`,
  `menu-app-sep` and the `hidden` the tests read stay, or the tests
  (`test_connect.py`, `ListTest.kt`) change with the block.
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
`_back`; `test_system_info.py` and the server page's ☰ tests, chosen by
grep; in their four cases; `ListTest`, `ForgetAllTest` on CI.
Phone check (the owner's): the ☰ open, its version copied, Back.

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

### After Block 9: the stop

A gate, not a block: the hand-made parts left in `connect.js` and
`components.js`, measured; where ReviewTwo's H6/H10 stand; and the decision
on the Login section and the list rows (D2-A).

## Proposed commit messages

- The plan: `chore(aps): +AppPages v1.0, with the analysis and its review`
- Block 1: `feat(app): A server's fingerprint copies from its Info page and
  its trust sheet`
- Block 2: `build(ui): The app's bundle refuses a part that needs the
  server page's scripts`
- Block 3: `feat(app): The phone's Back closes an open question, and its
  Cancel can say Stay`
- Block 4: `feat(app): Turn off and Sign out of all ask first, and the
  page's questions float`
- Block 5: `feat(app): Store login asks for the second factor's code in the
  server's dialog`
- Block 6: `refactor(app): The ☰ is the server page's menu`
- Block 7: `refactor(ui): The typed-id confirmation is one shared part`
- Block 8: `refactor(app): The Connection form is drawn by the shared
  fields`
- Block 9: `refactor(app): Info shows its facts in the shared list`

Pull request titles: `merge(AppPages/Block-<n>): <headline>`; Blocks 3
and 4: `merge(AppPages/Blocks-3-4): Back closes an open question, and Turn
off and Sign out of all ask`.

## Change History

- v1.0 (2026-12-12): first revision, by `PLAN++`, on the analysis of
  2026-12-11 and its review; D1-A, D3-A, D4-A, D5-B, D6-A to D8-A, D10-A
  and D11-A of 2026-12-11, D2-A, D9-B, D12-A, D13-A, D14-A, D15-B and
  D16-A of 2026-12-12; reviewed by an Opus sub-agent before its commit,
  and its findings worked in.
