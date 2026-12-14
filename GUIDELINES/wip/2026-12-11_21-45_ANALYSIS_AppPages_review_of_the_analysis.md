# REVIEW: ANALYSIS AppPages, the app's pages and the shared components

Reviewed: `GUIDELINES/wip/2026-12-11_20-17_ANALYSIS_AppPages_shared_components.md`
(untracked, 373 lines), against the owner's answers of 2026-12-11
(D1-A, D3-A to D8-A, D10-A, D11-A; D2 open; D9 leaning to B).
Read on this worktree's HEAD, "chore(aps): +ANALYSIS ReviewTwo, the whole-code
review of 2026-12-11", and, where it matters, on `origin/main` as it stands now:
main has moved on by "merge(SecondFactor/Blocks-1-28): Capabilities need a second
factor, and a code can replace a password (#660)", which changes `passwordask.tsx`,
`second.tsx`, `asks.go`, `opaque_api.go` and `docs/app.md` (not `connect.js`,
not the app's Kotlin).

Nothing was changed, committed or pushed. One scratch build ran: a copy of
`tools/uibundle` in the session's scratch directory, at `nice -n 10`, bundling
`connect.tsx` with extra imports (sizes and the bundle's text below come from it).
"Confirmed" means I read the code path, or the scratch bundle shows it.
"Reading" means inferred.

## 1. TL;DR

- **D2: recommend A, amended.** Parts, not the whole page. With D9-B, the parts
  remove every copy that has a twin on the server's page. The whole page (C) adds
  one language, but no less duplication, at a test cost the analysis understates,
  and it would rewrite the bridge logic that the open H6/H10 fix will change.
  Name the stop point: after the Connection form, with a measured list of the
  twins left.
- **D9: recommend B, but not as "33 KB for one dialog".** The real cost is
  elsewhere, and the real gain is bigger than the analysis says:
  1. The proof needs a host, not only a `prove` hook. The dialog and the code form
     call ten globals of `app.js`/`login.js` (`signIn`, `apiRequest`, `endSession`,
     `serverSkew`, `appBridge`, `loadMe`, …).
  2. Importing `passwordask.tsx` breaks the app's whole bundle **at load**.
     `field.tsx` imports `badge.tsx`, which imports `data.ts`, whose first
     statement writes `state.settings` of `app.js`. This hits blocks 6 and 7 too,
     not only D9-B.
  3. **The app's Store login is broken today on main for a user with a second
     factor.** The bridge's `proofFinish` gets a pending second step where it
     expects a proof, and throws "no proof in the answer". The shared dialog
     brings the code form; the bridge still needs a call for the second step.
- **The guard is needed with or without D9-B.** Put it in `tools/uibundle`
  (esbuild `Define` markers for every plain global the connect page does not
  load). It fails `make ui` and the APK's build, and nobody keeps a list.
- **Block order:**
  - Fingerprint copy.
  - Guard + `data.ts` split.
  - [Back + label, then the five questions] in one pull request.
  - Password dialog + code step (D9-B, the bug's fix).
  - ☰.
  - Typed confirmation.
  - Connection form + Tabs.
  - Stop and decide.
- **Wrong or stale in the analysis:** the forms.ts risk of block 7, "FormsDialog
  calls askLogin", "tree shaking drops it", deleting `.server-remove-box`,
  `menuArrows`/`placeMenu` leaving `components.js`, D10-B's "external `<use>`
  untried", and `VersionRow` being usable as it is (it calls `splitVersion` of
  `header.js`).

## 2. D2: parts, hand-on only, or the whole page

### What the duplication really is (confirmed)

These copies have a twin on the server's page:

- confirmations: `confirmBox`/`confirmInPlace` vs `ConfirmBox`/`Question`;
- the ☰: `dropdown`, `initMenu`, `initVersion` vs `Dropdown`/`MenuItem`/`VersionRow`;
- the typed-id confirmation: `takeOnBox` vs `signin/KeepOpen.tsx`
  (`connect.js:1443-1455` says it copies it);
- the Connection form: `fieldRow`/`switchEl`/`formFooter`
  plus `connectionDiffers`/`takeKept` vs `Field`/`Switch`/`FormFooter`/`useDraft`;
- the password dialog: `connect.js:1238-1326` vs `shared/passwordask.tsx`;
- Info's facts (`.fp-row`) vs `KvList`;
- the list's badges (`badgeEl`) vs `Badge`.

Sixteen helpers of `components.js` are called by `connect.js` alone (counted by
call): `elem`, `button`, `submitButton`, `setOff`, `badgeEl`, `signEl`, `copyable`,
`copyIcon`, `switchEl`, `formEl`, `formFooter`, `fieldRow`, `confirmBox`,
`confirmInPlace`, `fromTemplate`, `dropdown`.

After A's blocks plus D9-B, only these plain twins are left:

- `badgeEl` and `signEl` of the list rows;
- the DOM builders (`elem`, `button`, `fromTemplate`, `setOff`).

The builders are no twin of anything. Everything else left in `connect.js` is
bridge logic (probes, saves, take-on, proof, discovery, core) or drawing that has
no web twin: the list rows, the Login section's lines, the Add card, the found
list, the core card, App settings. So under "the less code duplication the
better", A plus D9-B removes nearly all of it. C would add only "one language".

### What C really costs (confirmed unless marked)

The analysis gives "4 to 6 blocks … and 7 Kotlin tests". It misses these:

- **The tests read the page's globals.** The androidTests read `conn.*` and
  `back.*` of `connect.js` in 35 places. Every `EmulatorTest` helper does:
  `ready`, `tap`, `openSettings` (`EmulatorTest.kt:122-140`), `LIST_READY`,
  `ListTest`'s `back.entry`/`back.ready` (`ListTest.kt:70-80`), and
  `ConnectPageTest`'s `conn.searching`. `test_connect.py` evaluates `conn.`/`back.`
  in 31 places. A TSX page must keep them as window globals, or rewrite every
  emulator test, not 7.
- **`TestUIPage`** (`internal/server/ui_test.go:354`, its lookup at `:395`)
  holds every `$("id")` of `connect.js` to the static ids of `connect.html`. Every element that TSX draws
  leaves that markup, so the plain script must stop looking it up. This already
  bites under A (see section 4).
- **The module problems are the same under A and C.** The `data.ts` load-time
  write and the page-only globals (section 3.2) must be solved under either.
  C only meets them all at once.
- **A collision with H6/H10** of ReviewTwo. They need a design decision on the
  app's trust of a plain-HTTP LAN address
  (`GUIDELINES/wip/2026-12-11_15-48_ANALYSIS_ReviewTwo_whole_code_review.md:152-170`,
  `:332-339`).
  Their fix changes `probeServer`/`checkSession` (`connect.js:269-326`) and may add
  a sheet. C would rewrite the same code while that decision is open (reading).

### A better middle

It is the analysis' A, with four changes:

1. A prerequisite block: the guard, and the split of `data.ts` (section 3.2).
2. D9-B as its own block, early, because it carries a bug fix.
3. The ☰'s two questions (A2, N3) may be wired twice. Block 3 wires them through
   `MassimoParts.confirm` from plain code; the ☰ block draws them in TSX, as
   `chrome/Menu.tsx:168` does for "Forget key". The rework is about ten lines.
   The Kotlin and UI selectors stay the same, as both use `ConfirmBox`'s classes.
   I accept it, so that N2 and N3 reach users first.
4. A named stop after the Connection form. At that point, present the twins
   still left (expected: `badgeEl`/`signEl` of the rows) and H6/H10's state, then
   decide on the Login section and the rows.

**Recommendation: D2-A as amended.**
It ends every copy that has a twin. Each block ships alone. No block rewrites the
bridge logic that H6/H10 will change.

## 3. D9: the password dialog

### 3.1 Point 1: how `prove` would work, and what else differs

Today:

- **The server's page.** The dialog's proof is `signIn(a.user, password, "proof",
  code.ask)` (`shared/passwordask.tsx:202`). That is `login.js:632-659`: OPAQUE over
  `api/v1/login/start` and `/finish` with `apiRequest`. Then `secondStep(…,
  second)` hands a pending step to the dialog's code form (`login.js:664-669`).
- **The app.** `makeProof` (`connect.js:1307-1326`) runs the same OPAQUE client,
  and the bridge carries the two messages (`proofStart`, `proofFinish`;
  `Bridge.kt:493-509`).

A `prove(user, password)` hook alone is not enough (confirmed). The dialog needs
a host with five parts:

- `prove(user, password, second)`: answers a proof, or hands a pending step to
  `second`, as `signIn` does.
- `send(body)`: posts a step's code. `second.tsx`'s `send` is
  `apiRequest("POST", "api/v1/login/second", …)` (`second.tsx:141`; main `:169`).
  The app has no page session and must go through the bridge.
- `skew()`: `Skew` reads `serverSkew` of `app.js` (`second.tsx:145`). The app
  knows each server's `clock_off` (`connect.js:1056`).
- `inApp`: `WithProvider` asks `appBridge()` of `app.js` (`passwordask.tsx:299`),
  and then `loadIdentities` and `loadLoginProviders` through the page's session.
- `ways`: the ways it answers.
  - The app answers `password`, `provider` (its text only) and `none`
    (`connect.js:1228`, `:1242`).
  - `first` calls `apiRequest`, `registerPassword` and `loadMe`
    (`passwordask.tsx:263-267`).
  - Main's new `code` way (`WithOneTimeCode`) posts `api/v1/me/second-factor`
    with the page's session, and calls `loadMe` and `me`.
  - Neither `first` nor `code` can run in the app.

Register the web's host in `index.ts`, and the app's in `connect.tsx` / `connect.js`.
Then `passwordask.tsx` and `second.tsx` call no page global, and the guard passes.
The app's host is per ask (`id`, `url` of the probe), so pass it with the call:
`MassimoParts.askPassword(params, host)`.

Other differences (confirmed unless marked):

- **Wrong password.**
  - Web: `failedText` reads `err.status === 401` and `passwordOff`
    (`passwordask.tsx:135-141`).
  - App: the bridge's errors carry `code` (`login_wrong`), not `status`
    (`Bridge.kt:753-763`).
  - A password of the old kind: the web signs in with the password itself
    (`login.js:647-656`). The app refuses on purpose, saying so in its own words
    (`connect.js:1323-1325`, `connect.passwordAskOld`).
  - `failedText` already honours `said` (`:137`), so the host can throw said errors.
- **Rate limit and lockout.** Both show `passwordAsk.failed` with the error. The
  app says it through `refusalSaid` (`err.<code>`, `connect.js:1341-1347`); the web
  through `apiRequest`'s message. Equal texts are reading, not checked.
- **A wrong code loses its tries left in the app.** A 401 becomes `Refused` with
  no params (`ServerApi.kt:329`). `second_wrong` carries the tries left as a param
  (`second_api.go:314`), so in the app the code form could not say how many are
  left. Keep params on 401s for the new call.
- **The mount point.** `mounter("password-ask")` (`passwordask.tsx:360`) renders a
  `Modal`, itself a `<dialog>`, into the element of that id. On the web page that
  is a `<div>` (`index.html:270`). In `connect.html:172-184` it is the page's own
  `<dialog id="password-ask">`, so the result would be a dialog in a closed dialog.
  `connect.html` must hold `<div id="password-ask"></div>`. Then `connect.js`
  loses its lookups of `password-ask*` (`TestUIPage`), and Back reads
  `dialog.password-ask` instead of `$("password-ask")` (`connect.js:2013`, `:2090`).
- **Back.** Today `askPassword` calls `syncBack` itself (`connect.js:1288-1296`).
  The `Modal` opens a moment later, in its own layout effect
  (`dialog.tsx:131-143`), so the plan must tell `connect.js` when it opens.
  Use block 2's `watch`, or the host's.
- **Symbols.** `PasswordField` draws `icon-eye` and `icon-eye-off`
  (`password.tsx:822`). `FormFooter`'s saved look draws `icon-check`
  (`field.tsx:470`). `connect.html`'s sprite has none of them.

### 3.2 Point 2: what the import graph assumes (confirmed by the scratch build)

The scratch bundle of `connect.tsx` plus `askPassword` is 64,833 bytes; today's
is 31,762. It holds these globals that `connect.html` does not load (it loads
`i18n.js`, `components.js`, the bundle and `connect.js`, `connect.html:230-234`):

- `app.js`: `state`, `api`, `apiRequest`, `appBridge`, `fmtShortTime`,
  `helpOpen`, `serverSkew`.
- `theme.js`: `themeState`.
- `login.js`: `signIn`, `endSession`, `loadMe`, `registerPassword`, `startProvider`.
- `providers.js`: `loadLoginProviders`.

**At load, the whole bundle stops.**

- **Where it throws.** `shared/data.ts:33` runs `state.settings = live({ ...state.settings })`
  at module level. `:128` starts a `setInterval`, and `:132` adopts `themeState`.
- **How it gets in.** `badge.tsx:15` imports `./data`, `field.tsx:22` imports
  `./badge`, and `passwordask.tsx:32` imports `FormFooter` from `./field`.
- **Tree shaking keeps it**, because it has side effects. The scratch bundle holds
  `state.settings=`.
- **The result.** On `connect.html`, `state` is undefined, so the IIFE throws
  before `connect.tsx:109-110` registers `confirm` and sets `window.MassimoParts`.
  Every question of the page is then gone.

**The same happens without D9-B.** A connect bundle that imports only
`FormFooter` holds `state.settings=` too, and so does one that imports only
`Badge`. So blocks 6 (`KeepOpen` uses `Field` and `ResultLine`, `KeepOpen.tsx:24-27`)
and 7 (the form fields) break the page at load as the analysis plans them.
Menu, Tabs, KvList, Copy and Modal do not (scratch: no `state.` in their bundles).

**At draw time** (each throws a `ReferenceError` the moment it draws):

- `VersionRow` → `splitVersion` of `header.js` (`server.tsx:37`; `header.js:107`).
- `Skew` → `serverSkew` (`second.tsx:145`).
- `Notice`'s `since`, `Age`, `Since` → `fmtShortTime`/`fmtAge`/`observedSince`
  (`badge.tsx:60`, `:93-99`, `:112`).
- On main: the reset notice of `second.tsx` → `fmtShortTime`.
- `useHelp` reads `helpOpen` only where a field has `help`, as `Field` draws the
  help only then (`field.tsx:178`, `:184-192`). A field without `help` is safe.

**At call time:** `signIn`, `apiRequest`, `registerPassword`, `loadMe`,
`appBridge`, `loadIdentities`→`api`, `loadLoginProviders`, `startProvider`,
`endSession` (`second.tsx:98`, `:106`, `:115`).

**`window.MassimoParts`:** `connect.tsx:110` replaces it with its own `parts`.
Nothing in the graph reads entries set by the web page's `index.ts` (reading,
by grep).

### 3.3 Point 3: Store login for a user with a second factor

**Broken on main (confirmed by reading the path end to end; not run).**

The path, step by step:

1. The app's session has passed the factor. Otherwise `postToken` first refuses
   with `2fa_needed_for_key` (main `users_api.go`, `mayGiveKey` before `asks`).
2. Store login makes its key with that session. After 5 minutes, or once the page
   forgot the mark, the server refuses with `403 password_needed`
   (`asks.go:162-188`). No exemption exists for a session with a factor.
3. The page asks for the password and proves it through the bridge:
   `proofStart`, then `proofFinish` → `POST /api/v1/login/finish`
   (`ServerApi.kt:208-217`).
4. `loginFinish` → `givePasswordProof` → `askSecond` (`opaque_api.go:351-360`).
   For a user with a factor, the server answers 200 with `{second, pending,
   expires_at, recovery_left}` (`second_api.go:106-129`; main `:179`). It neither
   refuses nor gives a proof.
5. `ServerApi.proofFinish` reads `proof`, finds none, and throws
   `Failed(200, "no proof in the answer")` (`ServerApi.kt:216`).
6. The page says "Not confirmed: …" in the bridge's words (`connect.js:1332-1336`),
   empties the field, and every try ends the same way.

Two side effects:

- **Counted failures.** Each try's start counts as a failure against the name and
  the address. A pending step clears nothing (D62; `opaque_api.go:292`,
  `second_api.go:101-104`). Ten in a minute lock both for 5 minutes (SecondFactor
  plan, "The lockout").
- **Pending steps.** Each try also leaves a pending step held for 5 minutes.

What holds today:

- **Workaround.** Sign out, sign in again with the password and the code, then
  Store login within 5 minutes without leaving the app.
- **Scope.** The second factor is on main only, so 0.19, which is not released
  (maint/0.18 has no `askSecond`). No released app is affected.
- **Main's `code` way.** A user who signs in with one-time codes alone (D119-A)
  gets `way: "code"`. `connect.js:1242` resolves at once, and the page says "the
  server asks for the password of {user} first" (`connect.storeLoginAsked`). That
  is misleading for a user without a password (reading).
- **The fake bridge differs from the real one.** Its `proofFinish` answers
  `o.proof`, which is undefined for a step (`fake_bridge.js:518-521`), so the page
  does nothing: `if (!made) return;` (`connect.js:1278`). No UI test can see the
  bug.

**What does D9-B bring "for free"?**

- **It brings** the code form with its text, the recovery code, the tries left,
  the expiry, its errors in six languages, and the flow of `signIn`'s `second`
  callback into the same dialog. That is everything the plain page would
  otherwise have to copy a third time.
- **It does not bring** the transport:
  - The Kotlin `proofFinish` must pass the step on instead of throwing.
  - A new bridge call (say `proofSecond(id, url, pending, code|recovery)` →
    `POST /api/v1/login/second`) must go at the probe's address, with the pinned
    fingerprint and the 401's params kept.
  - It needs a `can` entry, `Origins.kt`'s list, `OriginsTest`, `ServerApiTest`,
    and the bridge table in `docs/app.md:423-427`.
  - On main the second step may answer a further step (`Passed | Step`), which
    the host must take too.

**Recommendation: D9-B.** It is the only route that fixes the bug without a
third copy of the code form. Put it in its own block, right after the guard and
the split. See D12 for who fixes the bug and when.

## 4. Block order, pull requests, tests

**Block A. Fingerprint copy (D5-B)**

- Plain `copyEl` on Info (`fillCert`) and on `#fp-dialog`.
- Independent; first.
- Note: `showBubble` appends the bubble to `document.body` (`components.js:381-399`).
  Over a modal `<dialog>`, which is in the top layer, it is likely hidden; the copy
  itself works (reading).
- Tests:
  - `test_connect_certificate`;
  - `test_connect_fingerprint_sheet`, with the bubble seen over the sheet, or the
    text said in the sheet.
- Kotlin: none (`KeepTest.kt:25-28` keeps `#fp-dialog`/`#fp-trust`).

**Block B. The app's bundle takes no global of the web page**

- Move `minuteNow`, `windowNow` and the clock functions out of `data.ts` into
  their own module. Imported by `badge.tsx`, `log/index.tsx`, `signin/index.tsx`,
  `model/device.ts`, `rooms/store.ts` and `index.ts`.
- `data.ts` stays the web's, imported first by `index.ts` alone.
- Add the guard (section 5).
- `ConnectPageTest` asserts `typeof MassimoParts.confirm === "function"` in the
  real WebView, under its CSP.
- Tests:
  - `make ui` (the guard);
  - a dry run of a forbidden import, which must fail;
  - the web UI tests that read the minute (CI);
  - `go test ./internal/server`.
- No Kotlin test change beyond the smoke line.
- Prerequisite of blocks E, F, G and any `Badge`.

**Block C. Back closes the shared box, and Cancel has a label (D3-A, D4-A)**

- As the analysis says, plus:
  - `open()` counts only boxes still in the page (section 6, claim 2);
  - Back on a held box (D13);
  - `closeTop` gives the focus back as Escape does (`popup.ts:235-238`);
  - the API takes dialogs too, so that the fingerprint sheet, the move sheet
    (H7's) and a future H6 sheet plug in.

**Block D. The five questions (N2, N3, A1-A3)**

- One pull request with C, two commits. I agree, for a stronger reason than
  `askInCard`:
  - Block D removes `back.ask` (`connect.js:788-799`, `:2027`), the special case for the
    discard question asked by Back.
  - Without C's API, Back with a box open would close the panel under it or leave
    the app.
- The anchor of A3 when Back asks: no button asked, so name it (the `×` of the panel).
- The focus moves from Cancel (`components.js:692`) to the action for all five,
  by Dropdowns D15-C. See D14 for A3.
- UI tests: about 10 in `test_connect.py`.
- Kotlin, a `confirm()` helper in `EmulatorTest.kt` (where `openSettings`/`section`
  live) for `.float.confirm-box .confirm-yes`. Lines that change:
  - `ForgetAllTest.kt:29` (Sign out of all asks now), `:34-35`;
  - `SessionsTest.kt:41`, `:61` (Yes before the biometric prompt), `:82-83`;
  - `CodesTest.kt:72`, `:179`, `:204`;
  - `HeldTest.kt:65`.
  - A new case in `ListTest`'s Back test: open a box by `touch()` (a real tap; a
    synthetic click gives no user activation, so `syncBack` pushes no entry,
    `connect.js:2028-2031`), press Back, and the box closes while the panel stays.
- Phone check.
- Docs: `docs/app.md` (table: `no`; the sentence on the page's own questions) and
  `docs/ui.md:4160` (MassimoParts holds more than `confirm`).
- i18n: `connect.loginOffQuestion` and `connect.signOutAllQuestion` in six
  languages (`TestUITranslations`).

**Block E. The password dialog on the shared one, with the second factor's code (D9-B)**

- The host (section 3.1), with `connect.html`'s `<div id="password-ask">`.
- Kotlin: `proofFinish` passes the step on, plus the new `proofSecond` call.
- `fake_bridge.js`'s `proofFinish` mirrors Kotlin, and it relays `proofSecond`.
- The sprite gains `icon-eye`, `icon-eye-off` and `icon-check`.
- Tests:
  - `test_connect_store_login_asks_the_password`: `#password-ask-send` and
    `#password-ask-cancel` at `test_connect.py:2944`, `:2947`, `:2978`, `:2979`
    become `button[type=submit]` and `.form-cancel`; `answer_ask`
    (`helpers.py:2616-2627`) already works;
  - `test_connect_certificate:1482`: `password-ask` is no longer a `<dialog>` of
    the static page;
  - a new case for a user with a TOTP factor (a code, a wrong code with its tries
    left, a recovery code);
  - `ServerApiTest` and `OriginsTest`.
- Kotlin androidTests: none touch `#password-ask*` (grep).
- Needs block B. It may go before or after C and D; if before, it keeps its own
  Back lookup until C lands.

**Block F. The ☰ on `Dropdown`/`MenuItem`/`VersionRow` (D6-A)**

- `splitVersion` moves into shared TS. `header.js` reaches it through
  `MassimoParts`, or the caller passes the short version.
- `VersionRow`'s copy name is `header.versionTitle`, not the app's `connect.version`.
- `connect.js`'s lookups of `servers-menu` and `menu-*` go (`TestUIPage`). Its
  state goes in through the handle and its actions come back as callbacks.
- The menu becomes a floating box of `popup.ts` (`menu.tsx` `onFloat`), so Back's
  "close the menu" becomes C's "close the top box".
- A2 and N3 are drawn in TSX.
- Only `dropdown` leaves `components.js`. `menuArrows` stays (`menu.tsx:152`); so
  does `placeMenu`, its default `place`.
- Kotlin: `ListTest.kt:51-53`, `:71-74` and `ForgetAllTest.kt:29`, `:33` keep
  working, if the `details` keeps `id="servers-menu"` with its `summary` as direct
  child.
- `TapTest`'s `#menu-*` are the server page's ☰, which is untouched.

**Block G. The typed-id confirmation (D7-A)**

- Needs B, because `KeepOpen` uses `Field` and `ResultLine`.
- The shared part must not call `askLogin` (`KeepOpen.tsx:74`). That stays in
  `KeepOpen`.
- Kotlin: none (no androidTest takes a server on).

**Block H. The Connection form with Tabs (D8-A)**

- Needs B.
- `useDraft` without a place is the component's own state (`field.tsx:45-79`). No
  `forms.ts` registry is needed: the analysis' risk is not one.
- Keep `server-tab` (through `Tab.cls`), `data-tab` (`tabs.tsx:49` has it) and
  `.server-section[data-section]` with `hidden`. `EmulatorTest.kt:145-146` (every
  test's `section`) depends on them.
- Tabs gains ids, `aria-controls` and a mark slot. The app's class `current` vs
  `active` is a CSS change.
- `icon-check` for `SaveButton`.

**Block I. KvList on Info**

- Small. Fold it into H, or into A, if Info's rows move then.

**Stop point.** Decide on the Login section and the rows (D2).

**Pull requests:**

- A alone.
- B alone. It touches the web's `index.ts`/`badge.tsx`.
- C and D together.
- E alone (Kotlin).
- F alone.
- G alone. It touches a server page's `test_keep_open.py`.
- H alone, with I if folded.

## 5. The guard (asked by the coordinating session)

The danger is not only calls. The module-level code of `data.ts` (section 3.2)
runs at load. Tree shaking keeps it, so "fails only when a block imports one by
mistake" is too mild: the first `FormFooter` import fails the page.

**Recommended: in `tools/uibundle`, for the connect target only.**

1. Read `connect.html`'s `<script src>` list: today `i18n.js`, `components.js`.
2. Collect the names declared in `src/plain/*.d.ts`, except the files of those
   scripts.
3. Pass each name to esbuild's `Define` as an unused marker identifier (e.g.
   `__pageOnly_state`). Define replaces free identifiers only, not locals.
4. After the build, any marker in the output refuses it. The message names the
   global and the metafile's inputs that mention it.

Why there:

- The list is kept by nobody new. The `.d.ts` files are kept for the type check
  anyway, and the page's script tags are the truth.
- It fails `make ui` and Gradle's `MakeUi` (`app/build.gradle.kts:131-175`), so no
  APK goes out with a broken page.
- It enforces the rule `docs/ui.md:4163-4165` states with no check.
- It needs no `ci.yml` change. A unit test of the guard itself would need a CI
  step for the `tools/uibundle` module, and so a workflow push (the token's
  workflow scope is on one host only).

Not recommended:

- A Go test in `internal/server` that greps the built `connect-parts.js`: the
  minified text has property keys and strings, and the test needs `make ui` first.
- A hand-kept list of "needs app.js" files: it rots.

Add beside it:

- `ConnectPageTest`'s smoke line for `MassimoParts.confirm`. That is the real
  WebView and the real CSP.
- One UI case per new shared part, under the `guard` fixture: page errors fail it
  (`conftest.py:1006`).
- A Go test that every `"icon-…"`/`"mark-…"` literal in `connect-parts.js` is a
  symbol of `connect.html`, together with D10-A's equality test.

**Does D9-B make it urgent?** Yes, but it is urgent without D9-B too: blocks G
and H import `field.tsx`. D9-B's graph holds 17 page globals, several on paths a
UI test rarely walks: `FirstPassword`, `WithProvider`, `endSession` at a step
left, `Skew` past 30 s, main's reset notice. So the guard must land in block B,
before E, G and H.

## 6. Facts checked

**Confirmed right:**

- `Question` hard-codes Cancel's text (`question.tsx:328`).
- `stay` means the focus stays (`question.tsx:263`, `:220-222`).
- `anyOpen`, `syncBack` and `onPopState` sit at `connect.js:2012`, `:2025` and
  `:2080`.
- `Tabs` has no mark slot, no ids and no `aria-controls` (`tabs.tsx:33-57`).
- `KeepOpen` and `takeOnBox` are copies (`connect.js:1443-1455`).
- `help.tsx` reads `helpOpen` (`:28`, `:37-38`); `badge.tsx`'s `Age`/`Since` read
  `fmtAge`, `observedSince` and `fmtShortTime`.
- `ui_test.go:64-68` checks only `mark-warn` and `mark-x`. Today all 12 symbols
  that both pages hold are equal (scratch compare), so D10-A's test passes at once.
- The test counts: 56 tests, 3,290 lines, 22/9/4 references.
- `badgeEl` is used by `connect.js` alone.

**Wrong or stale:**

1. **Block 7's risk is misplaced.** The analysis puts it in "`forms.ts` registers
   forms…, Draft without that registry". `useDraft` needs no registry
   (`field.tsx:45-79`). The real blocker is `data.ts`, through `badge.tsx`
   (section 3.2).
2. **"A button gone from the page closes its box (popup.ts)" is only partly
   true.**
   - `place()` closes such a box (`popup.ts:287-291`). It runs only at open, at a
     resize, when `document.body`'s size changes (`popup.ts:131-136`), at a modal's
     scroll, and from `placePopups`.
   - `fillLogin`'s rebuild (`connect.js:1063-1064`) removes the Turn off button
     and the box's host with it, since the host sits beside the button
     (`connect.tsx:99`). A stale entry may then stay in the stack.
   - That is harmless for Escape (`popup.ts:227`). Block C's `open()` must still
     count only connected boxes, or Back is eaten by an invisible box (reading).
3. **"FormsDialog calls askLogin" is wrong.** `dialog.tsx:32` names it in a
   comment. The callers are `KeepOpen.tsx:74`, `owner.ts:30`, `signin/Owner.tsx:242`
   and `signin/store.ts:282`.
4. **"Tree shaking drops unused functions, so it fails only when a block imports
   one by mistake" is wrong.** Module-level side effects stay (section 3.2).
5. **"Delete … `.server-remove-box`" is wrong.** It is the Remove section's
   container, the hint and the Remove button (`connect.js:870`), not the question.
   The floating box lands inside it (`connect.tsx:99`), so `SessionsTest.kt:82-83`'s
   selector would still match. Change it anyway, for one helper.
6. **"`dropdown`, `placeMenu`, `menuArrows` leave `components.js`" is wrong for
   two of them.** `menuArrows` is the web's ☰'s too (`menu.tsx:152`), and
   `placeMenu` is its default (`components.js:911`). Only `dropdown`
   (`components.js:848`) loses its last user.
7. **D10-B's "an external `<use>` under the app's origin and CSP is untried" is
   wrong.** The connect page's brand marks are external `<use href="ui/brand/brand.svg#…">`
   (`components.js:812-813`, `connect.html:54`) under the same meta CSP. D10-A
   stays the better choice: D10-B would change every `Icon` on the web page for
   12 lines. But D10-B's stated cost is not the reason.
8. **`VersionRow` is not "the same" for the app.** It calls `splitVersion` of
   `header.js` (`server.tsx:37`), and it names its copy with `header.versionTitle`.
9. **"No androidTest opens a floating box today, so block 3 adds the first
   (ForgetAllTest is the natural place)" needs correcting.** The four changed
   tests open boxes themselves. The missing case is Back with a box, which needs
   `touch()` in `ListTest`.
10. **The analysis lists 7 Kotlin tests for C.** The `conn.`/`back.` dependence
    is 35 references in all the emulator tests (section 2).
11. **The analysis' base predates #660.** `passwordask.tsx` and `second.tsx` grew
    on main, with `WithOneTimeCode` and multi-step answers, and the refusal code
    was renamed `second_needed_for_key` → `2fa_needed_for_key`. `docs/app.md` was
    updated on main; the app passes the text through, so nothing in `connect.js`
    names the code.

## 7. Collisions with ReviewTwo

These are merged into main by "merge: maint/0.18 into main, with the fixes of the
whole-code review of 2026-12-11 (#663–#682)", before the analysis' base:

- **H7** (the move sheet; `askMove`/`moveSheet`, `connect.js:338-447`). It is
  already in `anyOpen` and `onPopState` (`connect.js:2013`, `:2091`). Block C must
  keep it.
- **M60** ("Add leaves a saved server as it is"; `saveNew`/`fillsKnown`,
  `connect.js:2213-2262`). A known server is no longer re-pinned after the sheet.
  So the sheet's "first trust" wording no longer misleads, and D5-B's copy on the
  sheet needs no wording change.

Open:

- **H6/H10** (the app's trust of a plain-HTTP LAN address; design decision
  pending). Blocks A to I do not touch `probeServer`/`checkSession`. The
  collisions:
  - a new sheet would join Back's API (block C must take dialogs generically);
  - the stop point should wait for that fix;
  - C would collide head-on.
- **H9** (fixed, #666) changes no page.
- **SecondFactor #660** (merged 21:33) is the base block E must start from.

None of them changes what AppPages should do, beyond these points.

## 8. What a plan must also hold

- **i18n.** Every new key in six languages (`TestUITranslations`). ReviewTwo
  notes the fr/it/nl/pl texts are unread by a speaker.
- **Docs.**
  - `docs/ui.md`: the shared-parts table (Question's `no`, `popup.ts`'s new
    exports, the typed confirmation, the host of `passwordask`), `:4160`
    (MassimoParts entries), `:4257` (`dropdown`) and `:4163-4165` (now enforced).
  - `docs/app.md`: the confirmation table, the bridge table, and Store login with
    a second factor (`:847-860`).
- **`TestUIPage`.** Every element that moves to TSX takes its `$()` lookups out of
  `connect.js`. That is 31 lookups for `servers-menu`, `menu-*` and
  `password-ask*` alone.
- **`TestSharedPartsKnowNoRegion`.** The typed confirmation moves into `shared/`.
  The app's password host lives in `connect.tsx` / `connect.js`, not in `shared/`.
- **CSP.** No inline style attributes: Preact and `popup.ts` write through the
  CSSOM (`connect.tsx:95`, `popup.ts:326`). Images are `self`/`data:` only.
- **Gradle.** Nothing new. `BundleUi` copies `ui/` but `index.html`, `partials`,
  `src` and `parts.js` (`app/build.gradle.kts:243-245`). The guard in `uibundle`
  also guards the APK build. F-Droid needs Go, as noted.
- **CI.** Changes to `connect.js`, `connect.html` or `i18n/` already start the
  emulator job (`bundled` in `ci.yml:398-399`).
- **The phone check** of the analysis' section 4 stands. Add:
  - a box near the bottom with the keyboard open;
  - Back on a held box;
  - the code step of Store login.

## Open decisions

**D2. Whole page to TSX, or parts?** My recommendation is **A, amended**.

- Parts, with:
  - a guard and `data.ts` split block first;
  - D9-B as its own early block;
  - A2/N3 redrawn in the ☰ block;
  - a stop after the Connection form, with a measured list of the twins left and
    H6/H10's state.
- Reason: A plus D9-B removes every copy that has a web twin. C adds one language,
  no less duplication. It costs a rewrite of 35 emulator references and 31 UI-test
  references to `conn`/`back`, and it collides with H6/H10's pending fix.

**D9. The password dialog.** My recommendation is **B**.

- The shared dialog, through a host: `prove`, `send`, `skew`, `inApp`, `ways`.
- The web's host is registered by `index.ts`, the app's per call.
- Reason: it is the only route that fixes the second-factor bug without a third
  copy of the code form. 33 KB is no cost on a 1.3 MB APK. The real costs are the
  host, the `data.ts` split and one bridge call, and the first two are needed
  anyway.

**D12. Who fixes Store login for a user with a second factor, and when.**

- **D12-A (recommended).** AppPages, as block E (D9-B with the code step),
  right after block B, before 0.19 is cut. Reason: one code form, the shared one.
  The bug is on main only, so no release carries it.
- **D12-B.** A stopgap now, by the session that owns MobileApp: Kotlin rejects a
  pending step with a code, and the page says in plain words to sign in again
  with the code and then store the login. D9-B brings the code step later.
  Cost: two passes over the same lines. Take it only if 0.19 is cut before block E.
- **D12-C.** SecondFactor's session, in plain `connect.js`. Cost: a third code
  form, against D9's aim.

**D13. Back while a box is held (its Yes is being sent).**

- **D13-A (recommended).** Nothing closes it, and the page's history entry is
  pushed again, as Escape does nothing then (`popup.ts:230-234`). Reason: the
  request's outcome is said in the box's place; one rule for Escape and Back.
- **D13-B.** Back closes the panel under it, or leaves the app. Cost: the outcome
  of the request is said nowhere, and a held box would float over a page that has
  gone.

**D14. Which button of the unsaved-settings question (A3) has the focus.**

- **D14-A (recommended).** Stay. Reason: that is today's focus
  (`components.js:692`) and the web's own unsaved dialog (`dialog.tsx:61-66`, `:104`, Stay
  primary and focused). A Back then Enter keeps the draft. Cost: `Question` learns
  to give its escape button the focus (one option).
- **D14-B.** Discard, by Dropdowns D15-C's rule for confirmations. Cost: an Enter
  after Back discards what was typed.

**D15. Main's `code` way in Store login**
(a user without a password, SecondFactor D119-A).

- **D15-A (recommended).** Not answered in the app. The dialog says to sign in
  again on the server's page and store the login within 5 minutes (one new text,
  six languages). Reason: the shared `WithOneTimeCode` posts with the page's
  session and shows a new code once, which the connect page has no session or
  place for.
- **D15-B.** A bridge call for `POST /api/v1/me/second-factor` with the app's
  session, so the shared form works. Cost: another bridge call and contract
  entry, and a one-time code shown in the app's list page.

**D16. Where the guard lives.**

- **D16-A (recommended).** `tools/uibundle`, esbuild `Define` markers from
  `src/plain/*.d.ts` minus the scripts `connect.html` loads, plus
  `ConnectPageTest`'s `MassimoParts.confirm` line. Reason: exact (free identifiers
  after tree shaking), fails `make ui` and the APK build, no list to keep, no
  workflow change.
- **D16-B.** A Go test in `internal/server` that greps the built `connect-parts.js`.
  Cost: inexact on minified code; needs `make ui` before the test.
- **D16-C.** A hand-kept list of files that need `app.js`. Cost: it rots, and it
  cannot see `data.ts`'s load-time write through a fourth file.
