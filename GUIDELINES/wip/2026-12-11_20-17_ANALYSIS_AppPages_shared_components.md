# ANALYSIS: the app's pages and the shared components

Status: evaluation for the owner (signal PLAN: findings only; no plan is
written, nothing is committed).
Written 2026-12-11 against main at "merge(Dropdowns/Block-6): The app's build
makes its own bundle (#684)".
Sources read: `internal/server/ui/connect.js` (2,513 lines),
`connect.html` (236), `src/connect.tsx` (110), `src/shared/`, `components.js`
(970), `docs/app.md`, `docs/ui.md`, `tools/uibundle/`, the Dropdowns plan
(section "The app's pages, handed on", D9, D10), `tools/ui-test/test_connect.py`
(3,290 lines, 56 tests), `fake_bridge.js`, the Kotlin androidTests.

## 1. TL;DR

- The hand-on list is small and worth doing as the first four blocks:
  copiable fingerprint, a Back that knows the shared box (and a label for its
  Cancel), the five confirmations in the shared box with their kind, and the
  ☰ on `Dropdown`/`MenuItem`/`VersionRow`.
  The Go note is already written (`app/README.md`, `docs/app.md`); only the
  F-Droid recipe is open, and that is the other session's.
- I agree with D10-A: a plan of its own ("AppPages"), not a new block of
  AP MobileApp (v1.7, 5,678 lines, about to be compacted), and not the
  "MobileApp, Block 8" session (Block 8 is the finished Login block).
  One plan holds both the hand-on items and the rest, so one session owns
  `connect.js` at a time.
- Of 36 elements, about 12 should use, extend or gain a shared part (the
  five confirmations, the ☰ and its version row, Info's facts, tabs, the
  Connection form, the Back stack, and a new typed-id confirmation); the
  other 24 stay the app's own, mostly because they are drawn from bridge
  state and a shared part would only add a second way to do the same.
- Moving the whole page to TSX is not worth it now: about 2,500 lines, 56 UI
  tests and 7 emulator tests bound to its classes, and no user-visible gain.
  Do the parts in order and decide on the rest after the Connection form.
- Bundle cost, measured: `connect-parts.js` is 32,357 bytes today. Menu and
  dots add 3.3 KB, tabs 1.0, the form fields 7.1, badge/copy/kv 3.3, the
  modal 0.4; all of those together 45.4 KB (+13.1 KB). Re-using
  `passwordask.tsx` would add 33 KB (it pulls `password.tsx`): keep it out.
- Two real gaps beyond the brief: the emulator tests (Kotlin) click the
  questions and Turn off/Sign out of all directly, so they change with
  block 3; and no guard stops a shared part that calls a global of `app.js`
  (`fmtAge`, `helpOpen`, `askLogin`) from being pulled into the app's
  bundle, where it would throw at run time.

## 2. Every element

Column "Rec": **use** an existing shared part; **extend** it; **new** shared
part (and the server's pages take it too); **keep** the app's own.
"Tests" names what must change or be added. All `test_*` are in
`tools/ui-test/test_connect.py` unless named.

| # | Element and where | Server page's counterpart | Rec | Reason, cost, tests |
|---|---|---|---|---|
| 1 | Servers card: `#servers`, `.tile-head`, `#servers-empty` | the page's cards (`card.ts`, `chrome/Cards.tsx`), which fold | keep | Static markup, no fold in the app; nothing to share. Cost 0. |
| 2 | "Check again" ↻: `#probe-btn`, `probeAll`, `whileBusy` | `IconButton`, `BusyButton` (`question.tsx`) | keep | One button, `whileBusy` does the turning. A TSX twin gains nothing. The pull-down (row 33) drives the same button. |
| 3 | Server row: `tpl-server`, `serverRow`, `fillRow`, `renderServers` | none (Cube/room rows differ) | keep | App-only: probe state, session, three buttons, long press. Keyed in-place redraws keep focus while probes answer; porting means re-deriving that. Class names are bound by the tests (`.server-row`, `.server-open`, `.server-cog`, also 3 Kotlin tests). |
| 4 | State and session badges: `stateBadge`, `badgeEl` (ok, warn, bad, mode, fill-ok) | `Badge` (`badge.tsx`), same markup | keep now; use when the row moves | `badgeEl` has no user left in plain code but `connect.js`; `Badge` would add 0.5 KB. A swap alone changes nothing the user sees. Do it with row 3 if row 3 ever moves. |
| 5 | Status line and toast: `say`, `showToast`, `sayDown`, `#toast`, `showResult` | the same plain `showToast`; `ResultLine` in TSX | keep | Already one implementation: server TSX calls the plain `showToast` too (`header/send.ts`, `profile/send.ts`). Nothing to move. |
| 6 | "Bound", "refused", "pending" lines in Login: `fillLogin` (`server-login-bound`, `server-login-unbound`, `server-login-bind-old`, key and session lines) | `shared/tokens.tsx` (My profile's keys and sessions, with `Dots`) | keep | These are muted text lines made of bridge state, 10 conditions, one `dataset.key` per redraw. Not badges: the page has no "waived" label at all (see section 7). Tokens' rows are a different list (revoke at the server). |
| 7 | Settings panel shell: `settingsPanel`, `.server-panel`, head, `×` (`closeSettingsAsked`) | `rooms/Config.tsx` (panel with `Tabs`) | keep until row 8 | The shell is thin; its logic (Back, discard, focus) is the page's. Moves only with a TSX Connection form. |
| 8 | Tabs: `.server-tab`, `showSection`, the disk mark and the dot | `shared/tabs.tsx` `Tabs` | extend, later | `Tabs` has no per-tab mark, no `id`/`aria-controls`, and its class is `tab`, not `page-link server-tab`. Extend with an optional mark slot and ids (+1.0 KB). Only worth it with the Connection form (row 9); tests `test_connect_sections`, `test_connect_settings`. |
| 9 | Connection form: name, LAN, remote (`fieldRow`, `addressInput`), Open at start (`switchEl`), "when asked" select, push switch, `formFooter`, `connectionDiffers`, `takeKept`, `markConnection` | `TextField`, `Select`, `Switch`, `FormFooter`, `useDraft`/`Meanwhile` (`field.tsx`) | use, in a block of its own | This is where shared code buys most: `Draft` is what `connectionDiffers` + `takeKept` + the "changed here" disk hand-code (comparing, untouched fields following the kept value). +7.1 KB. Risk: `forms.ts` registers forms for the web page's "unsaved" dialog; the app must use `Draft` without that registry, or a Draft-only entry. Tests: `test_connect_settings`, `_sections`, `_kept_meanwhile`, `_width`; selectors `.server-connection`, `input[name]`. |
| 10 | Remove server: `.server-remove`, `.server-remove-box`, `fillRemove`, `removeServer` | `Question` (Cube "Remove", `cubes/Actions.tsx:128`) | use (hand-on A1) | Floated, kind warning. Question text keeps the keys/sessions left. Kotlin `SessionsTest.kt:82-83` waits for `.server-remove-box .confirm-yes`; both change. |
| 11 | Login section: `fillLogin`, `showsKeys`, Sign out, Turn off, Store login, Show in My profile | `tokens.tsx` rows | keep; Turn off and Sign out ask (N2, N8 is not asked) | Data and buttons come from the bridge. Only Turn off gets `Question`. Tests: 9 uses of `.server-login-off` in `test_connect.py`, 7 in Kotlin (`CodesTest`, `SessionsTest`, `HeldTest`) gain a Yes click. |
| 12 | Info, Server: `fillServer`, `.fp-row`, `.server-node` | `KvList` (`kv.tsx`, `dl.kv`) | use, with row 9 | Same thing (name, value, mono). `.fp-row` CSS goes if all three of its users move (rows 12, 13, 17). +0.4 KB. |
| 13 | Info, Certificate: `fillCert`, `tpl-cert`, `showFingerprint` | none: the web page shows no fingerprint on purpose (`header/Tls.tsx`) | keep, add copy | The fingerprint copies with `copyEl`, as the take-on id already does (plain, no bundle change). Hand-on item 3. Test `test_connect_certificate`. |
| 14 | Take on another server: `takeOnBox`, `markTakeOn`, `fillTakeOn`, `takeOn` | `signin/KeepOpen.tsx` (comment in `takeOnBox` says it copies its form and style) | new shared `TypedConfirm` | Two hand copies of one pattern: warning, copyable id, field, button off until equal, hint. Extract into `shared/`, KeepOpen and the app take it. ~2 KB. Region rules forbid the app importing `signin/`, so it must be extracted. Tests: `test_keep_open.py` and `test_connect_another_server_answers`. |
| 15 | Add card: `#add`, `#add-form`, `addAddress`, `warnPlain`, `openAdd`/`closeAdd` | `Adder` (`adder.tsx`, a list's "Add" form) | keep | The card is a page section shown by the ☰, with discovery under it; `Adder` is the end of a list. |
| 16 | Found servers: `tpl-found`, `foundRow`, `renderFound`, `#found-state` | `cubes-found` list in the Cube card (web) | keep | Bridge events, not API reads; an `Add` button per row. Not the same data. |
| 17 | Fingerprint sheet: `#fp-dialog`, `askTrust` | `Modal` (`dialog.tsx`), but no web twin | keep; Back stack first (row 31) | Works. `Modal` would give the same, +0.4 KB and a promise wrapper to write. No gain until the Back stack exists; then it is cheap. Tests: `test_connect_fingerprint_sheet`, `_back`. |
| 18 | Move sheet: `#move-dialog`, `moveSheet`, `saveMove` | none | keep (same as 17) | As row 17. |
| 19 | Password dialog: `#password-ask`, `askPassword`, `makeProof` (OPAQUE through the bridge) | `shared/passwordask.tsx` | keep | The page copies its texts and classes already. The TSX one proves through the server's API and drags `password.tsx` (+33 KB, measured). An option `prove(user, password)` on `askPassword` could work; the price is 33 KB for one dialog. Revisit only if the page goes fully to TSX. |
| 20 | Store login: `storeLogin`, `storesLogin`, `storeAsked` | none | keep | Bridge logic. |
| 21 | App settings card: `#app-card`, `#app-appearance`, `saveAppearance` | `ModeSelect` (`mode.tsx`), which writes through `chooseMode` of `theme.js` | keep | The app's choice goes to the bridge (`saveSettings`), not to `theme.js`. One select. |
| 22 | Run the server on this phone: `#core-card`, `renderCore` | none | keep | App only. |
| 23 | ☰ menu: `#servers-menu`, `initMenu`, `renderMenu`, `dropdown`, `menuArrows` | `chrome/Menu.tsx`: `Dropdown`, `MenuItem`, `VersionRow`, `Question` | use (hand-on) | Same widget, hand-made twice. After the move, `dropdown`, `placeMenu`, `menuArrows` leave `components.js` for the page's use. +3.3 KB. Needs a mount handle and a signal for what shows (`can(...)`, a login kept, version). Tests: `test_connect_list_menu`, `_menu_and_add_card`, `_back`; Kotlin `ForgetAllTest`, `Rig`/`Page` selectors `#menu-*`. |
| 24 | ☰ version row: `initVersion`, `copyable`, `copyIcon` | `VersionRow` (`shared/server.tsx`) | use with row 23 | Same copy-and-close behaviour; `Copy` has `foot`/`after` for it. |
| 25 | Question of Forget all: `askInCard`, `#servers-ask`, `forgetAll` | `Question` (Forget key, `chrome/Menu.tsx:150`) | use (A2) | Asked from the ☰'s summary, as the handle already supports. Kotlin `ForgetAllTest.kt:34-35` changes. |
| 26 | Question of Sign out of all: `signOutAll` | the same | use (N3), new | Asks nothing today. New i18n key in 6 languages. |
| 27 | Question of unsaved settings: `closeSettingsAsked`, `conn.discard`, `confirmInPlace` | `Question`; `FormsDialog` is the web's dialog, a different thing | use (A3) | Needs a Cancel label of its own ("Stay"). The Back special case `back.ask` goes. |
| 28 | `confirmBox`, `confirmInPlace` in `components.js` | `ConfirmBox` | delete | After 10, 25, 27 the only callers are gone (`connect.js` alone calls them). Delete with block 3, and their CSS. |
| 29 | Fields and hints: `.field`, `.field-hint`, `.muted.small`, help texts | `Field` `hint`, `HelpButton`/`HelpText` (`help.tsx`) | keep (hints); do not take Help | `help.tsx` reads `helpOpen` of `app.js`, which the page does not load. The app has hints only. Rows 9 and 15 take `Field`'s hint when they move. |
| 30 | Copy buttons: `copyEl`, `copyable`, `copyIcon`, the version row, the take-on id | `Copy`, `CopyPair`, `CopyIcon` | keep plain; shared when 14, 24 move | Both call the same `copyText`/`showBubble` of `components.js`; no drift to fix. |
| 31 | Back: `anyOpen`, `syncBack`, `onPopState`, `closeTop`, `panelShown`, `back` | `popup.ts` has a stack of open boxes, and Escape; nothing for Back (the web has no phone Back) | extend `popup.ts`, new handle | Section 3, gap 1. |
| 32 | Close buttons `×`: `#add-close`, `#app-close`, `.server-close` | `IconButton` | keep | One glyph, wired in the page. |
| 33 | Pull-down refresh: `onBridgeEvent` "refresh" | none (native) | keep | Kotlin emits it; the page checks every server as ↻ does. Test `test_connect_pull_down`. |
| 34 | Icons and marks: `.icon-defs` sprite in `connect.html`, `mark-corner-*`, `mark-warn`, `mark-x`, `signEl` | `Icon`, `Sign`, `Mark` (`icon.tsx`) and the same sprite in `index.html` | keep, add a guard | The sprite is copied by hand from `index.html`; `ui_test.go` checks only that `mark-warn` and `mark-x` exist. Add a Go test that each symbol shared by both files has the same path data. |
| 35 | No-bridge notice: `#no-bridge` | `Notice` | keep | Static line, shown in browsers. |
| 36 | Language and look: `setLanguage("auto")`, `applyAppearance`, `applyI18n` | `lang.ts`, `theme.js` | keep | i18n is already the same file for both. |

## 3. The hand-on items and gaps, and how to close each

1. **N2 and N3: ask before Turn off and before Sign out of all.**
   `turnOff` (called from `fillLogin`) and `signOutAll` call the bridge at
   once. Wrap each in `MassimoParts.confirm(button, {kind: "warning", ...})`.
   N8, the app's sign-out of one server, stays as it is (D12-A).
   New keys `connect.loginOffQuestion` and `connect.signOutAllQuestion` in the
   six language files. Turn off is in a panel that redraws while probes
   answer: the box holds the button element, so it must outlive `fillLogin`'s
   keyed redraw (`box.dataset.key`); the handle's "an element whose question is
   open is not asked again" and the focus rule cover it, but a redraw that
   removes the button must close the box (it does: a button gone from the
   page closes its box, `popup.ts`). Test: a case in
   `test_connect_asks_in_the_shared_box`-style for each, and the Kotlin
   tests below.
2. **A1 to A3 floated, each of the five a warning.**
   A1 `.server-remove` and A2 `forgetAll` move to `confirm`; A3
   (`closeSettingsAsked`) too, with "Stay" as the Cancel label (gap 2).
   Delete `confirmBox`, `confirmInPlace`, `askInCard`, `#servers-ask`,
   `.server-remove-box` and their CSS. docs/app.md loses "The page's own
   questions ... still ask in the page".
3. **Fingerprint copiable on Info.** In `fillCert` wrap each `.cert-fp`,
   `.cert-fp-old`, `.cert-fp-new` with `copyEl(fp, {icon: true, label})`,
   copying the colon form (the form `showFingerprint` keeps, docs/app.md).
   `showFingerprint` breaks lines at colons with `<wbr>`; `copyEl` takes text,
   so a small wrapper keeps both. No bundle change. Test:
   `test_connect_certificate` clicks the copy and reads the clipboard
   through the page's bubble (see `test_copy.py` for the pattern).
4. **The ☰ on shared parts.** `Dropdown` + `MenuItem` + `VersionRow` in
   `connect.tsx`, mounted into `#servers-menu` through a handle (the web
   page's `mounter` in `region.ts`), state in a signal that `renderMenu`
   writes (`any`, `can("signOutAll")`, `login kept`, `settings`, `exit`,
   `version`). IDs `menu-add`, `menu-sign-out-all`, `menu-forget-all`,
   `menu-app`, `menu-exit` and `menu-version` stay, as the tests use them.
   The `toggle` hook that `Asking` has for `details.menu` and the line in
   `connect.tsx` "the connect page's ☰ is not one" go.
5. **Go note.** Done: `app/README.md` (lines 46-53) and `docs/app.md` (26-27,
   250-255) say the build needs Go of `tools/uibundle/go.mod` (1.26.0) and that
   Gradle runs the bundler (`MakeUi` in `build.gradle.kts`, which names the Go
   version and fails with a message). Left: nothing for this plan.
   F-Droid's recipe must install Go and may need network for the esbuild
   module (`go.sum` pins it; the build runs `go run`). That is the other
   session's evaluation of our own F-Droid repository, which should read
   AP MobileApp Block 5, where line 342 still says "F-Droid's first recipe
   is then Gradle alone". Only the link is named here.
6. **Gap 1: Back does not close the shared box.** `anyOpen` (around line
   2012, not 1906 as the brief says) lists `servers-menu`, the three dialogs
   and `conn.panels`; the box is none of them. A box is open, no history
   entry is pushed, Back closes the panel under it or leaves the app. Same for
   `askInCard`'s question. Close it by one mechanism in `popup.ts`: export
   `openBoxes()` (count) and `closeTopBox()`, and a listener
   `onBoxes(fn)` told when the stack changes; `connect.tsx` puts them on
   `MassimoParts` (`open`, `closeTop`, `watch`). In `connect.js`, `anyOpen`
   adds `MassimoParts.open()`, `onPopState` calls `closeTop()` first (before
   the menu), and `syncBack` runs on `watch`. Back on a box is Cancel. The old
   `askInCard` gap needs no fix of its own: it goes with the function (block
   3). The same stack is where the fingerprint sheet and the move sheet
   would register later (rows 17, 18).
7. **Gap 2: the handle's Cancel label is fixed.** `Question` hard-codes
   `t("action.cancel")` (`question.tsx`, in `answers`). Add an optional
   `no` label to `Question` and to `Confirmation` in `connect.tsx` (the
   existing `stay` prop of `Question` means "the focus stays", so the name
   cannot be reused). A3 passes `t("leave.stay")`. The server pages are
   unchanged.
8. **Gap 3: the ☰ is still the page's own.** Item 4 above.
9. **Gap 4: F-Droid needs Go 1.26 or newer and network.** Item 5 above.
10. **Gap 5 (new): nothing stops a shared part that calls a global of
    `app.js` from being bundled into the app.** `Badge`'s `Age`/`Since` call
    `fmtAge` and `observedSince`, `help.tsx` calls `helpOpen`, `FormsDialog`
    calls `askLogin`; none exists on the connect page. Tree shaking drops
    unused functions, so it fails only when a block imports one by mistake.
    Close it: the UI tests run the page under the `guard` fixture (console
    errors fail), and each block that imports a part opens it once; add a
    small Go test beside `ui_test.go` that lists the files `connect.tsx`
    reaches (esbuild's metafile) against a list of "needs app.js" files.
11. **Gap 6 (new): the emulator tests drive these controls.** See section 4.

## 4. Tests that guard the page

- `tools/ui-test/test_connect.py` loads `connect.html` through
  `fake_bridge.js` (3,290 lines, 56 tests). References touched:
  `confirm-yes`/`servers-ask`/`server-remove-box` 22, `server-login-off` 9,
  `menu-sign-out-all` 4. Block 3 changes about 10 tests (remove, forget all,
  discard, turn off, sign out all); block 4 about 6.
  Existing `test_connect_asks_in_the_shared_box` is the pattern for new ones.
  UI tests run on CI; locally only the touched files, four cases at most
  (memory: UI suite left to CI).
- `tools/ui-test/idioms/` guards the test code's idioms (fixed pauses,
  copies between tests, kit names); new tests must use the kit's helpers and
  stay below its `copies.txt` limits. No file there names `connect`.
- Kotlin androidTests (CI emulator job): `ForgetAllTest.kt:29-35` clicks
  `#menu-sign-out-all`, `#menu-forget-all`, then `#servers-ask .confirm-yes`;
  `SessionsTest.kt:41,61,82-83`, `CodesTest.kt:72,179,204`, `HeldTest.kt:65`
  click `.server-login-off`, `.server-remove-box .confirm-yes`. All need the
  question's Yes click; add one helper `Page.confirm()` for the floating
  box `.float.confirm-box .confirm-yes`. No androidTest opens a floating box
  in the real WebView today, so block 3 also adds the first
  (ForgetAllTest is the natural place).
- `internal/server/ui_test.go` checks that `connect.html` loads
  `connect-parts.js` before `connect.js` and holds `mark-warn`/`mark-x`;
  extend with the sprite guard (row 34).
- Phone check on the owner's phone, after block 3 and after block 4: open a
  question near the bottom of the screen (placement and page scroll, `D11-A`
  of Dropdowns), Back with a box open, rotate, the keyboard open, and a
  question while a probe answers. The Dropdowns plan's Block 6 had no
  emulator or phone proof of a box in the WebView under the app's `meta` CSP.

## 5. Whole page to TSX, or parts

- Whole page: `connect.js` is 2,513 lines of which about 1,200 draw and
  1,300 are bridge logic (probes, saves, take-on, proof). A TSX page would
  rewrite the drawing as state-driven components. The in-place, keyed
  redraws that keep a field's focus while a probe answers (`dataset.key`)
  become signals. Cost: 4 to 6 blocks, a rewrite of `test_connect.py`'s
  selectors only where classes change (keep them), and 7 Kotlin tests.
  Risk: regressions in focus, Back and the in-flight states the 56 tests only
  partly cover; the phone is the only real WebView check. Gain: one language,
  `components.js` can lose about 600 lines (it is used by `connect.js`,
  `week-program.js`, `home.js`).
- Parts: each block removes a hand copy, ships alone and is testable.
  After rows 9 and 14 the remaining plain code is the bridge logic and the
  row, which are the page's own anyway.
- Order if the whole page is ever chosen: Back stack, confirmations, ☰, Info
  and certificate, Connection form with Tabs, Login section, the list rows,
  the Add card. That is the same order as the proposed blocks, so choosing
  parts first loses nothing.
- Recommendation: parts, and take the decision on the Login section and
  the list after block 6.

## 6. Proposed blocks

Each block merges alone and the app works after it. Titles in the project's
commit style; the plan's name is a proposal.

1. `feat(app/connect): A server's certificate fingerprint copies from its Info page`
   Row 13. Tests: `test_connect_certificate`; docs/app.md line on Info.
2. `feat(app/connect): The phone's Back closes the shared box, and its Cancel has a label`
   `popup.ts` stack API, the handle's `open`/`closeTop`/`watch`, `no` on
   `Question` and `Confirmation`, `anyOpen`/`onPopState` use them.
   Tests: `test_connect_back` with a box open (the handle in
   `test_connect_asks_in_the_shared_box`), `test_float.py`/`test_confirm.py`
   for the label; no visible change yet.
3. `feat(app/connect): The page asks before it signs out of all or turns a login off, and its questions float`
   Rows 10, 11, 25, 26, 27, 28; N2, N3, A1-A3, five warnings; deletes
   `confirmBox`/`confirmInPlace`/`askInCard`; 6 languages; docs. Tests:
   about 10 changed in `test_connect.py`, Kotlin `Page.confirm()` and 4 files,
   first emulator test of a box. Phone check. This block and block 2 should
   go in one pull request, two commits, so that `askInCard` never needs a
   fix of its own.
4. `refactor(app/connect): The ☰ is the shared menu`
   Rows 23, 24: `Dropdown`, `MenuItem`, `VersionRow` through a handle;
   removes `dropdown`/`placeMenu`/`menuArrows` use. Tests: menu tests in
   `test_connect.py`, `ForgetAllTest`; bundle +3.3 KB; phone check.
5. `refactor(app/connect): Info shows its facts in the shared list`
   Rows 12 (and the `.fp-row` rows of 13): `KvList`; removes `.fp-row` if the
   sheet moves too. Small; may fold into block 6.
6. `refactor(ui): The typed-id confirmation is one shared part`
   Row 14: `TypedConfirm` out of `signin/KeepOpen.tsx`, the app takes it.
   Tests: `test_keep_open.py`, `test_connect_another_server_answers`.
7. `refactor(app/connect): The Connection form is drawn by the shared fields`
   Rows 8, 9: `Tabs` extended (mark, ids), `TextField`/`Select`/`Switch`/
   `FormFooter`, `Draft`. Bundle +8 KB. Tests: 8 settings tests; the largest
   risk of the plan; phone check.
8. Stop here and decide (section 7, D2) on the Login section and the list.

Block 1 is independent and may go first or last. Blocks 4 and 6 are
independent of each other.

## 7. Open decisions

**D1. Where does the work belong?**
- **D1-A (recommended).** A plan of its own, "AppPages", holding blocks 1-7,
  and the hand-on message to "MobileApp, Block 8" is not sent. Reason: AP
  MobileApp is 5,678 lines and may be compacted to v2.0 by another session,
  so a new block would collide with that; one session owns `connect.js`;
  Block 8 of MobileApp is the finished Login block, so that name no longer
  matches a live block.
- **D1-B.** D9-A as written: the MobileApp session does the hand-on items
  (blocks 1-4), a new plan the rest. Cost: two sessions in one file,
  conflicts in `connect.js` and `test_connect.py`, and the MobileApp plan
  gets a block while it is being compacted.
- **D1-C.** All into AP MobileApp as Block 23. Cost: the collision above and
  a plan already too long to read.

**D2. Whole page to TSX, or parts?**
- **D2-A (recommended).** Parts, blocks 1-7; decide the Login section and
  the list after block 7. Each step ships alone and tests stay bound to the
  same classes.
- **D2-B.** Hand-on items only (blocks 1-4), nothing after. Cost: two hand
  copies stay (take-on, Connection form) and `components.js` keeps its
  helpers.
- **D2-C.** The whole page now. Cost and risk in section 5; no user gain.

**D3. Back with a question open.**
- **D3-A (recommended).** Back is Cancel of the box: the box closes, the panel
  stays, the history entry is pushed again. It is what Escape does, and it
  removes the `back.ask` special case.
- **D3-B.** Back closes the box and the panel under it. Cost: a lost draft,
  and the "Stay" label of A3 would be a lie.

**D4. Name and scope of the Cancel label.**
- **D4-A (recommended).** An optional `no` label on `Question` and on the
  handle's `Confirmation`; "Stay" for A3 only.
- **D4-B.** A set of Cancel texts by kind. Cost: the labels are not by kind
  (A3 is a warning like the others); more keys in six languages.

**D5. Which fingerprints copy.**
- **D5-A (recommended).** Every fingerprint on the Info page (found,
  pinned, old, new), as the plan says "on a server's Info page".
- **D5-B.** Also on the fingerprint sheet (`#fp-dialog`). Reason to take it:
  the user compares it with `massimo tls show`. Cost: a copy button on the
  trust decision itself; copying is not trusting, but the sheet is the one
  place where a user hurries.

**D6. How the ☰ is built (block 4).**
- **D6-A (recommended).** `Dropdown` + `MenuItem` + `VersionRow` mounted
  through a handle, state in a signal. The whole menu then looks and behaves
  as the web's.
- **D6-B.** Keep the markup, take only the floating from `popup.ts` for the
  list. Cost: `dropdown`/`menuArrows`/`placeMenu` stay in `components.js`
  and the ☰ stays a third copy; smaller now, no gain later.

**D7. The typed-id confirmation (block 6).**
- **D7-A (recommended).** One shared `TypedConfirm`, taken by `KeepOpen` and
  the app. It touches a server page's test (`test_keep_open.py`), which is
  the price of ending the copy.
- **D7-B.** Leave both copies; add a test that compares their markup.
  Cost: the next change is made twice.

**D8. The Connection form (block 7).**
- **D8-A (recommended).** Use `Field`, `Switch`, `Select`, `FormFooter`,
  `Draft`, in one block, +8 KB, with `Draft` used outside the web page's
  form registry. Reason: it replaces `connectionDiffers`/`takeKept`/
  `markConnection`, which is the page's most fragile code.
- **D8-B.** Keep it. Cost: the page's most-changed code stays hand-written.

**D9. The password dialog.**
- **D9-A (recommended).** Keep the page's own (row 19). Cost of the change
  is +33 KB for one dialog.
- **D9-B.** Add `prove(user, password)` to `askPassword` and use it. Cost:
  +33 KB in every APK and a second mounting of the server's password code in
  the app.

**D10. The sprite.**
- **D10-A (recommended).** Keep the copy in `connect.html` and add a Go test
  that shared symbols have equal path data.
- **D10-B.** One shared sprite file loaded by `<use href>`. Cost: an
  external `<use>` under the app's origin and CSP is untried; a test would
  have to prove it in the WebView.

**D11. Dead plain helpers.**
- **D11-A (recommended).** Delete each helper of `components.js` in the
  block that removes its last user (`confirmBox`, `confirmInPlace`
  in block 3; `dropdown`, `placeMenu`, `menuArrows` in block 4; the rest
  as it comes).
- **D11-B.** One cleanup block at the end. Cost: dead code lives
  through the plan and the CSS with it.

## 8. What I could not check

- I did not run a UI test, a Kotlin test or the emulator; this is reading.
  The test counts are grep counts of `test_connect.py` and the androidTest
  files, not a run.
- Bundle sizes are real: from a scratch copy of `tools/uibundle` (in the
  session's scratch directory, not in the repository) with extra entry
  points that import each shared part beside `connect.tsx`. Sizes are
  minified bytes, not gzipped; the APK stores the file zipped, which I did
  not measure.
- `make ui` was run once at `nice -n 10`; its output files are not tracked.
- I could not see the box in the real WebView, so placement under the
  app's `meta` CSP and the phone's keyboard are untested. `Float`/`popup.ts`
  use CSSOM calls (allowed under a CSP without `style-src`), but only a phone
  confirms it.
- Whether `Draft` can be used without the web page's form registry
  (`forms.ts`) I read but did not try; block 7's cost depends on it.
- The F-Droid evaluation is another session's and I did not read it. The
  fdroiddata recipe is outside this repository.
- Where the brief and the code disagree: `anyOpen`/`syncBack` are at lines
  2012-2043, not 1906-1934; the Dropdowns plan has D1 to D16, no D17; the
  page has no "waived" label (bound, unbound and "old" login lines only, no
  refused or waived badge); "MobileApp, Block 8" is the Login block, built
  long ago. The line numbers the plan gives for A1-A3 and N2-N3
  (`connect.js:760`, `:1618`, `:687`, `:965`, `:1809`) are stale too; I found
  the code by function name.
