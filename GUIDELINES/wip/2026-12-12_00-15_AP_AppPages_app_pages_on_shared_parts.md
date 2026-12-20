# AP AppPages v2.0: The app's page in TSX

## TL;DR

The Android app's connect page, `connect.js` (2,797 lines),
is drawn by parts as the server's page is, a section a block,
and its state becomes signals.
Its logic and its start stay plain,
so AP ServerTrust's rules stay where they are.
What a user sees and does stays as it is.

- state: plain `conn` → signals, the same name (D34, D37)
- drawing: hand-made DOM → parts, a section a block: the sheets, Login (D35),
  panel and Info, the list, the cards
- logic, start, Back: plain, untouched
- AP ServerTrust: its rules left in place;
  its Block 11 on the new parts after Blocks 24 and 25 (D36); its D44-A buttons:
  Block 29
- merged after 0.19 is cut (D38); the retry's wording: D39
- v1.4: Blocks 1 to 22 merged; its phone checks and F6's retry carried
- asked: D34 to D39

### Blocks

1. The certificate's fingerprint copies, on Info and on the trust sheet (merged)
2. The app's bundle takes no global of the web page (merged)
3. Back closes what is open, told over the bridge,
   and Cancel has a label (merged)
4. Forget login and Sign out of all ask, and the page's questions float (merged)
5. The server's password dialog, with the second factor's code (merged)
6. The ☰ is the shared menu, and every version row copies (merged)
7. One shared typed-id confirmation (merged)
8. The Connection form and its tabs on the shared parts (merged)
9. Info's facts in the shared list (merged)
10. A new password's repetition hides while the eye shows it (merged)
11. Servers, Add server and Settings are page links (merged)
12. A server's row has a ⋯ menu (merged)
13. Store login warns of a clock off the server's,
    and a user with both factors is tested (merged)
14. A server's row in the app is the shared list row, its ⋯ right-most (merged)
15. Back on a server's page closes what is open, and leaving asks twice (merged)
16. The password dialog keeps a wrong password, masked and selected (merged)
17. A TOTP code used once is tested, and one this device took says so (merged)
18. The app's password dialog has its eye, from the server's `/healthz` (merged)
19. The app hands the authenticator link to Android (merged)
20. A signed-in server's ⋯ offers the server's pages (merged)
21. A server's ⋯ sits inside its row's frame (merged)
22. The app and a server's page say what cannot work together,
    before a step fails (merged)
23. The page's state is signals
24. The sheets are parts
25. The Login section is a part
26. A server's settings panel and its Info are parts
27. The list is a part
28. The cards are parts
29. The server's warning that it cannot be reached gets ServerTrust's buttons

State on 2026-12-20, read against `main` at the merge of #826 (AP UiCleanup's
Block 13): Blocks 1 to 22 are merged.
Blocks 23 to 29 are new in v2.0 and none is built.
D34 to D39 are asked.

## Discussion

### What the owner asked for

v1.4 ends with the plan built to Block 22 and the roadmap's item 22,
"The app's page in TSX", left to a revision of this plan.
On 2026-12-13 the owner put that item on the roadmap:
the rest of the app's connect page moves into parts in TSX,
as the server's page is built.
On 2026-12-20 the owner asked for it as this plan's v2.0:

> v2 would only mention the old blocks very briefly and refer to v1.4 for
> details or actually just start basically from scratch as a new plan would.
> ServerTrust's design must not be easily overturned,
> but item 22 adapted accordingly (i think it was written before the security
> review that lead to ServerTrust.

Item 22 names an open point that is open no longer.
"The trust of a plain-HTTP LAN address (H6, H10),
a design decision still open" is settled by AP ServerTrust's merged Blocks 1
and 8,
under ServerTrust.D3-A as planned there (no plain HTTP to a server that has
shown its key) and ServerTrust.D8-B (plain HTTP off on every install but for the
machine itself and trusted proxies).
ServerTrust.D3-A is "planned as recommended,
not yet confirmed by the owner" in that plan.
This plan takes that design as given and leaves its rules where they are
(Analysis, "AP ServerTrust's rules, left in place").
It decides the trust of no address.

AP ServerTrust hands two things to this plan:

- Block 11, "The password confirms the server at the first sign-in"
  (ServerTrust.D4-B, also planned as recommended):
  it "waits for the plan of the roadmap's item 22, and may move into it".
  It needs a sign-in form on the app's own page, which that page has not.
  D36 asks where it goes.
- ServerTrust.D44-A: "the warning's buttons go to a revision of AP AppPages".
  They are Block 29.

The owner also asked whether 0.19 should be cut and frozen before v2.0 is built.
The answer given was yes, before v2.0's first block merges,
but the cut waits for ServerTrust's Block 13:
ServerTrust.D41-A ties its Blocks 4 to 10 and 12, already on `main`,
to Block 13 in one release, and the release of its Block 14 is ServerTrust.D52.
D38 writes that in.

Block numbers go on from 23,
since merge and pull request titles cite `AppPages/Block-<n>` with no version
(`git log --grep`), and a second Block 1 would be found with v1.0's.
That is this plan's form, not a question.

Every decision of another plan carries its plan's name here (`ServerTrust.D3-A`,
`MobileApp.D187-A`, `UiParts.D220`).
A bare D3-A, D16-A or D26-A is this plan's own.

### What v1.4 leaves

Blocks 1 to 22 are merged, by pull request:

| Block | Pull request | Block | Pull request |
|---|---|---|---|
| 1 | #688 | 12 | #714 |
| 2 | #690 | 13 | #716 |
| 3 and 4 | #693 | 14 | #724, and #734 (the plain badge and mark builders left without a caller are removed) |
| 5 | #704 | 15 | #789 |
| 6 | #713 | 16 | #785 |
| 7 | #701 | 17 | #792 |
| 8 | #706 | 18 | #793 |
| 9 | #695 | 19 | #814 |
| 10 | #694 | 20 | #795 |
| 11 | #703 | 21 | #791 |
| | | 22 | #817 |

Three more landed beside them: #805 and #816
(the password box takes its focus as it is drawn; #805 on `maint/0.18`,
and #816 its merge up) and #820 (the app tests' finger taps an element once
it stands still).
v1.4's text stays in git
(`GUIDELINES/shared/tools/plans.sh show AppPages v1.4`),
with its blocks' detail.
The analyses of 2026-12-11 stay in `wip/` until the retirement.

Open, carried over:

- the owner's phone checks: Block 5's (a wrong code, a recovery code,
  and Back with the dialog open); Blocks 6 and 13 again after Blocks 15 to 19,
  since F1 to F6 were found in them; Blocks 15 to 22 from the nightly app,
  three of them needing a server that runs `main`;
- F6's retry: Store login with a code of a later step than the server's last sign-in.

Recorded here, as v1.4 asked:

- **D33**, taken on 2026-12-18: `BACK_ASK_MS` is 1 s,
  not "about 400" as v1.4 wrote (`ServerBack.kt:133-136`:
  a page that closed its ☰ answered in 114 to 550 ms on the emulator).
- The first-load rule of Block 15, made exact from the code.
  `onPageStarted` sets `shown` to the origin of whatever page starts to load
  (`MainActivity.kt:732-733`).
  So `followBack` (`MainActivity.kt:523-525`) turns the callback on from the
  start of a server's first load, as `shown` is that server's origin.
  `shown` is null only before the WebView has started any page
  (`MainActivity.kt:98`);
  there the callback is off and Back is Android's own.
  v1.4 put the null at a server's first load.

### Decisions

The owner's, on 2026-12-11 to 2026-12-18, and those asked in this revision;
the next is D40.
The full text of D1 to D32 is in v1.4; D33 is recorded here.
Each is a line, with the block it went into.
Code and documents cite D7, D10, D14 to D18, D21 to D23, D25,
D27 and D29 to D33 (`git grep "AppPages.*D[0-9]"`).

**Taken, D1 to D33:**

- **D1-A.**
  A plan of its own, not a block of AP MobileApp.
- **D2-A.**
  Parts for Blocks 1 to 9,
  then a stop to decide on the Login section and the list rows.
  Not taken then: the whole page to TSX now (C), which item 22 takes up.
- **D3-A.**
  Back with a question open is the box's Cancel (Block 3).
- **D4-A.**
  An optional `no` label on `Question`, for "Stay" (Block 3).
- **D5-B.**
  The fingerprints copy, on Info and on the trust sheet (Block 1).
- **D6-A.**
  The ☰ is the shared `Dropdown`, `MenuItem` and `VersionRow` (Block 6).
- **D7-A.**
  One shared `TypedConfirm` (Block 7).
- **D8-A.**
  The Connection form takes the shared fields and `Draft` (Block 8).
- **D9-B.**
  The app asks for a password with the server's dialog,
  through a host (Block 5).
- **D10-A.**
  The sprite stays copied in `connect.html`; a Go test holds the symbols equal.
- **D11-A.**
  A helper of `components.js` goes in the block that removes its last user.
- **D12-A.**
  Store login for a user with a second factor is fixed in Block 5.
- **D13-A.**
  Back while a box is held closes nothing (Block 3).
- **D14-A.**
  The unsaved-settings question gives "Stay" the focus (Block 4).
- **D15-B.**
  A user with one-time codes and no password gets the shared code form in Store
  login (Block 5).
- **D16-A.**
  The guard lives in `tools/uibundle`:
  a web-page global in the app's bundle fails the build (Block 2).
- **D17-A.**
  "Sign out of all" asks first,
  and "Forget all stored credentials" asks in the shared box (Block 4).
- **D18-A.**
  A server's row gets a ⋯ menu in place of the cog (Block 12).
- **D19-A.**
  The settings stay a panel under the row,
  with the shared `Tabs` (Blocks 8 and 12).
- **D20-A.**
  The App settings and Add server cards become page links (Block 11).
- **D21-A.**
  The ⋯'s first items follow what the app holds for the server (Block 12).
- **D22-A.**
  One name, "Forget login…", in the ⋯ and in the Login tab (Blocks 4 and 12).
- **D23-A.**
  The settings panel's Remove section goes with the ⋯ (Block 12).
- **D24-C.**
  On a refused submit the password is masked again,
  both fields holding it (Block 10, no code needed).
- **D25-A.**
  The skew note and the test of both factors are Block 13.
- **D26-A.**
  The Login section stays hand-made.
  Given up by D35-A, if the owner takes it.
- **D27-D.**
  One shared list row for the app's rows and the server page's (Dropdowns' Block
  19, #723; this plan's Block 14).
- **D28-A.**
  `MassimoParts.rowHead` is dropped;
  the app's row draws `RowHead` through its own part (Block 14).
- **D29-A.**
  The first Back that would leave a server shows a toast;
  a second within its time leaves (Block 15).
- **D30-A and D30-F.**
  The server announces `app_contract: {min}` and its features;
  both sides check (Block 22).
- **D31-D.**
  The device remembers the codes the server took, for 90 s,
  in memory (Block 17).
- **D32-A.**
  The ⋯'s server items take the session's capabilities from the session check
  (Block 20).
- **D33.**
  `BACK_ASK_MS` is 1 s (Block 15; Discussion, above).

Taken over from AP MobileApp, decided there on 2026-12-12:

- MobileApp.D187-A and MobileApp.D188-A:
  Back is told over the bridge what is open (Block 3).
- MobileApp.D191-A: a new password's repetition hides while the eye shows it (Block 10).
- MobileApp.D193-A: `VersionRow` always copies,
  and the list's version row is one (Block 6).

The coordinating session's addition:
a guard so that no shared part reading a global of the web page enters the app's
bundle (Block 2).

**Asked in v2.0.**
Each option has its cost, the recommended first with its reason.
New letters never reuse old ones.

- **D34.
  How far the page moves.**
  - **A (recommended): the server page's way.**
    The page's state in signals, every drawing in parts,
    the logic and the start stay plain in `connect.js`,
    and AP ServerTrust's rules stay where they are, untouched.
    The reason: the page's logic has no twin on the server's page,
    and the twins are all in the drawing (Analysis, "The page today"),
    so item 22's sharing is in the drawing;
    the server's page keeps its logic and its start in plain scripts (`app.js`,
    `header.js`, `login.js`; `AGENTS.md:776-787`),
    adopts `state` as signals and lets parts draw.
    Gain: no trust rule and no tested logic rewritten;
    the same pattern as the server's page.
    Cost: `connect.js` keeps its logic plain and untyped:
    of its 2,797 lines about 700 are functions that draw (summed from the table
    of the page's functions) and move, so about 2,000 stay.
  - **B: no plain script left.**
    Each of Blocks 24 to 28 also moves its section's logic into typed modules,
    and a last block removes `connect.js`.
    Gain: types over the logic and the bridge's calls;
    one language for the page.
    Cost:
    - about 1,400 lines of tested logic, ServerTrust's rules among them,
      rewritten with nothing a user sees (D26-A's own reason);
    - a bridge type held to `bridge.js` and to `fake_bridge.js`'s connect calls;
    - no TypeScript test runner exists (`make ui-check` is `tsc` and Biome,
      `Makefile:297-300`),
      so the logic is tested through `test_connect.py` alone,
      or a runner is a new tool in CI;
    - the probe's block would wait for ServerTrust's Block 13,
      whose `probeState` change it would move;
    - the block that removes `connect.js` changes its embed
      (`internal/server/ui.go:44`), `TestUIServed` (`ui_test.go:48`, `:54`),
      `uiScriptsOffPage` (`:210`, `:82`), `uiPageScripts` (`:237`; `TestUIPage`,
      `TestUIScriptGlobals` and `TestUITranslations` keep checking
      `connect.html`), the contract's sentence (`AGENTS.md:787-794`),
      and declares `opaqueModule` and `keyStretching` in
      `src/plain/components.d.ts`;
    - the D44-A block becomes Block 30.
  - **C: not now.**
    Item 22 stays on the roadmap; v2.0 holds only the D44-A block.
    Cost: two ways of drawing a page stay,
    and ServerTrust's Block 11 builds on today's page or waits on.
- **D35.
  The Login section.**
  - **A (recommended):**
    its drawing moves too, D26-A is given up.
    The reason: under D34-A every drawing moves,
    a hand-made section would leave the panel drawn two ways,
    and ServerTrust's Block 11 puts its sign-in form beside it.
    Cost: D26-A's reasons, which the owner would be giving up:
    the section is bridge state with no twin on the server's page,
    it is the most-tested and most recently changed part,
    and the move buys no behaviour (v1.4, D26-A).
  - **B:**
    it stays hand-made.
    Cost: the panel's part holds one plain island,
    and the page keeps two ways of drawing.
- **D36.
  ServerTrust's Block 11**
  (ServerTrust.D4-B, planned as recommended there,
  not yet confirmed by the owner).
  - **A (recommended):**
    it stays ServerTrust's,
    its design and its attacker's review as that plan has them
    (ServerTrust.D16-A).
    It is built once Blocks 24 and 25 are merged.
    This plan builds no first sign-in of its own.
    The reason: its check value is the store's and the server's
    (`internal/store/opaque.go`),
    and the owner asked that ServerTrust's design not be easily overturned.
    Cost: under D38-A, Block 11 lands in 0.20 at the earliest,
    since Blocks 24 and 25 merge after the cut.
  - **B:**
    it joins this plan as a block, its design and review ServerTrust's.
    Cost: this plan carries a security block it did not design.
- **D37.
  What the tests read.**
  The tests read selectors, and also `conn` and plain functions (Analysis,
  "What the tests read").
  - **A (recommended):**
    `conn` keeps its name and is the model itself, backed by signals,
    read and written by the tests as the server page's UI tests read `state`
    (`test_app_too_old.py:53`, `test_icon_choice.py:157`, `conftest.py:1025`,
    `test_log.py`).
    The writes made in place are made whole (Block 23).
    A test's call of a drawing function that a block moves changes in that
    block; the plain functions the tests call that stay are not touched.
    Every id, class and data attribute a test reads stays on the element it reads.
    The reason: the same state under the same name cannot drift,
    and of the Android classes only `ListTest`'s two writes in place change.
    Cost: the tests keep reading a plain global, as the server page's do.
  - **B:**
    one read-only handle on `MassimoParts`, the tests changed in Block 23.
    Cost: ten Android classes, the "Android app" session's, changed at once,
    and a second name for the same state.
  - UiParts.D220 is about the `MassimoParts.<region>` functions the plain
    scripts and the tests call, not about the state they read.
- **D38.
  When the blocks merge.**
  - **A (recommended):**
    Blocks 23 to 28 merge after 0.19 is cut,
    so that 0.19 ships the page its phone checks were made on and the move
    settles on `main` for 0.20.
    The cut waits for ServerTrust's Block 13 (ServerTrust.D41-A).
    Block 29 merges once ServerTrust's Blocks 13 and 14 are merged,
    in 0.19 if that is before the cut.
    Cost: a fix of the app's page on the 0.19 line is written against the old
    `connect.js`,
    and its merge up to `main` is a port by hand where the section has moved;
    ServerTrust's Block 11 lands in 0.20.
  - **B:**
    each block merges when it is ready, in 0.19 where it lands before the cut.
    Cost: the move lands in the release whose phone checks are open.
- **D39.
  The retry.**
  `main` already has the warning:
  `server.down` reads "The server cannot be reached;
  tried again every {seconds} s" (`i18n/en.json:45`,
  the sign's words in `src/header/ServerSign.tsx:38-41`),
  and the pile opens with "Refresh now",
  which polls (`src/header/Pile.tsx:39-46`).
  - **A (recommended):**
    the pile's "Refresh now" is ServerTrust.D44-A's retry, as it is:
    no second item, no new text.
    Cost: D44-A's words "Retry now" are not used.
  - **B:**
    while the server is down the item reads "Retry now".
    Cost: one item with two labels.
  - **C:**
    a second item "Retry now".
    Cost: two items that do the same.

### Not this plan's

- ServerTrust's Block 11 (under D36-A) and its trust rules.
- The server page's own plain scripts (`app.js`, `header.js`, `login.js`):
  the roadmap's item 20 splits long files.
- The F-Droid recipe: the "Android app" session's.
- F9, F10 and F11 as v1.4 has them:
  F9 is the server page's Second factor heading (AP UiCleanup's Block 12, #776);
  F10 is the backup and restore of the app's data, the roadmap's;
  F11 (an address left out of a row named by it) is as designed.
- The answer for a code used already (D31-B, not taken): AP SecondFactor's.

## Analysis

Measured from the code of `main` at the merge of #826.
Paths are under `internal/server/ui/` unless they start with another top directory.

### The page today

`connect.js` is 2,797 lines,
`connect.html` 244 and `components.js` 846 (loaded by both pages).
`connect.js` has 136 top-level functions and cuts itself with `// ---` comments:

| Section | Lines | Holds |
|---|---|---|
| header | 1-134 | `$` (33), the constants (36-61), `conn` (63-90), `back` (99), `theBridge` (102), `serverById`, `can`, `say` (124), `takeBack` |
| addresses | 135-228 | `parseURL`, `hostOf`, `isPrivateHost`, `plainOutside`, `plainHTTP`, `hasCA`, `serviceURL`: logic only |
| the servers | 229-798 | load, probe, session check, LAN move, badges, rows, list, `openServer` |
| a server's settings | 799-1237 | `settingsPanel`, `saveSettings`, `fillFacts`, `fillLogin`, `probed` (1169), `storeLogin` |
| the password asked again, and what follows | 1238-1901 | the password (1245-1393), `signOut`, Info, `turnOff`, `forgetAll`, `removeServer` |
| the page links | 1902-2088 | pages, appearance, ☰, version, Exit |
| Back | 2089-2175 | `syncBack`, `onBack`, `closeTop` |
| adding a server | 2176-2364 | the fingerprint sheet, `addServer` |
| the link that adds a server | 2365-2560 | `askLink`, `addLink`, `takeLinks`, `saveNew`, `addAddress` |
| discovery | 2561-2664 | `search`, `onFound`, `renderFound` |
| the server on the phone | 2665-2740 | `renderCore`, the three `#hash` readers |
| start | 2741-2797 | `onBridgeEvent`, `init` |

Most of it is logic.
The functions that only call the bridge and reason about its answers (the
address helpers, `loadServers` to `probeAll`, the LAN move, `openServer`,
`saveSettings`, `storeLogin`, `askHost`, `makeProof`, `signOut`, Back,
`addServer`, `addLink`, `takeLinks`, `saveNew`, `search`, `onFound`,
`onBridgeEvent`) fill about half the file.
The functions that draw (`serverRow`, `fillRow`, `renderServers`,
`settingsPanel`, `fillLogin`, `showsKeys`, `fillServer`, `fillAppLink`,
`fillTakeOn`, `fillCert`, the page links' `renderPages`, the appearance form,
the fingerprint, link and move sheets, `foundRow`, `renderFound`,
`renderCore`) add up to about 700 lines,
the table of the page's functions summed.
The hand-built element lines are few and in few places:
`fillLogin` builds 15 lines of elements, `settingsPanel` 11, `fillCert` 9,
`fillServer` 7, `showFingerprint` 4.
The file's calls of the builders: `elem(` 17, `textEl(` 22, `button(` 5,
`fromTemplate(` 2, `showResult(` 10, `whileBusy(` 10, `setOff(` 4,
`hideToast(` 4, `clear(` 6.

Already parts, called through `window.MassimoParts.*` on 29 lines of `connect.js`:

- the rows' head (`serverHead`, `src/serverhead.tsx`, 195 lines), the ☰ (`menu`,
  `src/listmenu.tsx`, 81 lines);
- the page links (`pageLinks`), the Connection form and its tabs (`connection`,
  `src/connection.tsx`, 206 lines);
- the confirmation boxes (`confirm`), Info's facts (`facts`),
  take-on (`takeOn`), the password dialog (`askPassword`, `reveal`),
  the popup stack (`open`, `closeTop`, `watch`) and the toasts (`toast`,
  `result`, `resultOut`), registered in `src/connect.tsx` (280 lines).

The hand-drawn rest, by element:
the Login and Info sections inside a server's panel; the fingerprint,
move and link sheets (`#fp-dialog`, `#move-dialog`, `#link-dialog`,
`connect.html` 176-205); the found list (`<template id="tpl-found">`, 234-236);
the server row's `li` (`<template id="tpl-server">`, 227-231);
and the cards for Add server (120-136),
App settings (141-154) and the server on the phone (156-163).

The bridge: `connect.js` calls 28 names in 45 sites as `conn.bridge.<name>(…)`,
and `core`'s `start`,
`stop` and `status` (2692-2695) make 31 names and 48 sites;
it reads the number `conn.bridge.version`.
`push` (943) and `core` are properties, and neither is in `bridge.js`:
`initCore` returns at once without `core`.
`Origins.kt:82-86` lists 29 names in `connectCalls`, `hello` among them;
`OriginsTest.kt:49` holds that set to `bridge.js`.
Version 12 is at `bridge.js:77`.

`connect.html` has 54 ids outside its sprite;
`connect.js` reads 44 of them by `$("id")`.
The sprite (35 symbols,
31-81) is held equal to `index.html`'s by `TestConnectSpriteMatchesIndex`
(`internal/server/ui_sprite_test.go:42`).
`#page-root` (86-166) holds the page's content,
so that a dialog may make it inert;
`#servers-body` already holds `#server-list` and `#servers-empty` (110-113).
The scripts are `i18n.js`, `components.js`, `connect-parts.js`, `connect.js`,
in that order (238-242),
and `TestUIServed` requires that order (`ui_test.go:54`);
the page loads no `app.js`.

`components.js` builders and who calls them outside `components.js`:

- `setOff` (4 calls, all `connect.js`; the last, `renderCore` 2673-2674),
  `fromTemplate` (2: `serverRow`,
  `foundRow`) and `dropResult` (1) have no other caller;
- `hideToast` (4) has `connect.js` alone, its last callers `signOutAll` (1432),
  `forgetAll` (1803) and `askRemove` (1851);
- `copyLabel`, `copyable` and `copyIcon` are called directly in the fingerprint
  sheet (`nameFingerprintSheet` 2237,
  `fingerprintCopy` 2205 and 2207) and through `copyEl`, which `home.js` calls;
- `setBusy` runs through `whileBusy`, which `rooms.js` calls;
- `clear`, `textEl`, `button` and `showResult` have callers in `app.js`
  and `week-program.js` as well; `elem` has one caller outside `connect.js`,
  `components.js`'s own `copyEl` (508).

D11-A applies: a builder goes in the block that removes its last caller,
read from the code at that block, never from this list alone.

### How the server's page is built, and the app's page after

The server's page is a plain shell with parts mounted into it as islands,
one Preact root to a region.
`src/index.ts` imports every region,
and each registers its functions on `window.MassimoParts`
(`shared/region.ts:23-27`; a name registered twice throws).
A region's root is drawn once into the element of the shell that has its id
(`mounter`, `shared/region.ts:35-45`), and from then on follows its signals.
`shared/data.ts`, the first import of `index.ts`,
turns the fields of the web page's plain `state` object into signals (`adopt`,
`data.ts:22-45`), so that a plain write redraws a part.
That works there because `parts.js` loads after `app.js` (`index.html:341,353`).
Plain code reached from a part is an `Island` (`shared/island.tsx`);
the plain globals a part calls are declared in `src/plain/*.d.ts`; `docs/ui.md`,
"How the page is built", has the whole.

The app's page differs on three points:

- its parts take a host element the script made and render into it (`confirm`,
  `takeOn`, `facts`, `serverHead`, `connection`, `menu`),
  where the server's page mounts by id;
- its state, `conn`, is a plain `const` (`connect.js:63`,
  not a property of `window`), with no signals,
  and `connect.js` has 198 lines that name it;
- its parts are a bundle of their own,
  `connect-parts.js` from `src/connect.tsx` (`tools/uibundle/main.go:51`),
  loaded before `connect.js`,
  and the guard (D16-A) refuses a web-page global in it,
  since `connect.html` loads `i18n.js` and `components.js` alone.

After the move the app's page follows the server page's pattern,
in `src/connect/`:

- the entry stays `src/connect.tsx` and the bundle `connect-parts.js`;
  the guard stays;
- the state is the app's own model, never the web page's `shared/data.ts`,
  which writes `app.js`'s `state`;
- regions mount by id into `connect.html`'s skeleton (`mounter`),
  and the plain logic reaches a part through `MassimoParts`,
  each part registering its own names as the existing six do;
- `serverhead.tsx`, `connection.tsx` and `listmenu.tsx` move into `src/connect/`
  in Block 23.

`src/plain/connect.d.ts` declares the plain globals of `connect.js` that the
parts call, which is what a `plain/*.d.ts` is.
The guard becomes two-way: `parts.js`, whose page is `index.html`,
refuses the names `connect.d.ts` declares,
so that a part of the web page cannot call a `connect.js` global and pass both
checks (`tools/uibundle/guard.go`, `pageGlobals`).
A missing bundle fails closed:
the APK is refused without it (`app/android/app/build.gradle.kts:238-241`)
and the page throws at its first part call.
`BundleUi` copies all of `ui/` but its exclusions and needs no change
(`build.gradle.kts:243`).

The risk of redraw: parts draw on a later tick than the plain code draws today.
A test that calls a plain function and reads the DOM at once (`keepServer(…)`
then `renderServers()`, `test_connect.py:4426,4432`;
the row count of `LIST_READY`, `EmulatorTest.kt:290-293`) gets a wait,
as the server page's tests do.
Each block names the waits it adds.

### What the tests read (D37)

Android instrumented tests
(`app/android/app/src/androidTest/kotlin/ch/metaworx/massimo/`):
61 `@Test` in 13 classes, in three legs (`tools/app-emulator/legs.txt`:
leg 1 BoundTest, HeldTest, ServerBackTest; leg 2 TapTest, CodesTest,
AddLinkTest; leg 3 ListTest, SessionsTest, ForgetAllTest, KeepTest,
ConnectPageTest, ServerCaTest; `EnrollTest` first in each).
`Page.kt` drives the WebView:
`click(selector)` is `document.querySelector(sel).click()`,
and `message(...)` reads `#toasts .toast-card`.
`EmulatorTest.kt` is the base class (no `@Test`):
`row(id)` is `.server-row[data-id="<id>"]` (265),
and `LIST_READY` (290-293) reads `#server-list .server-row` and `#add`'s
`hidden` class.

The tests read selectors, and also the page's state:

- `conn.servers`
  (BoundTest 3, CodesTest 6, EmulatorTest 2, ForgetAllTest 2, HeldTest 2,
  KeepTest 1, ListTest 3, SessionsTest 3);
- `conn.probes[id].state|url|error`
  (CodesTest, EmulatorTest, HeldTest, ListTest 4, ServerCaTest 4);
- `conn.searching`
  (ConnectPageTest), `conn.bridge` (EmulatorTest, ListTest),
  `MassimoParts.confirm` (ConnectPageTest 2);
- `ListTest.kt` reads `conn.probeSeq` (196, 201),
  writes `probeSeq` and `probes` (212, 243) and calls `keepServer` (211, 242).

`test_connect.py` (104 tests, 5,341 lines) reads `conn.*` on 35 lines:
`opening` (1102 and on), `open` and `panel` (2123-2299), `menu` (3602),
`panels` (3830), and writes `probes` (4033).
It also calls ten plain functions: `toggleSettings` 7 times, `showSection` 5,
`renderServers` 4, `keepServer` 2, `renderMenu` 2, `askPassword` 2,
`showPage` 2, and `serverById`, `loadServers` and `probeServer` once each.
`fake_bridge.js` (792 lines; the connect bridge from 489,
default `version` 12) reads no `conn`.
`test_toast_column.py` has one test that loads the page (985).

Selectors drawn by `connect.js` itself,
which a block that moves their section keeps: `.server-row` (`serverRow` 567,
`tpl-server`), `.server-panel` (`settingsPanel` 956-960), `.server-login-off`,
`.server-store-login`, `.server-key-show`, `.server-key-left`,
`.server-login-kept` and `.server-session` (`fillLogin`),
`.server-certificate .cert-ca` (`settingsPanel` 954, `fillCert` 1705-1716),
`.server-close` (959), `#fp-new`, `#fp-trust`, `#fp-cancel` (`#fp-dialog`),
`#link-add`, `#link-name`, `#link-addresses li` (`#link-dialog`), `#add`,
`#add-form`, `#add-address`, `#app-card`.
`#probe-btn` is read by 15 tests of `test_connect.py` (33 lines) and by no Android test.
Selectors already drawn by parts stay as the parts draw them: `.server-open`,
`.server-menu-btn`, `.server-menu-<item>`, `#servers-menu`, `#menu-exit`,
`#menu-sign-out-all`, `#menu-forget-all`, `.confirm-box`, `.confirm-yes`,
`#page-links .page-link`.

`conn` is written in place at `connect.js` 126, 132, 244, 324, 328, 345, 478,
1879, 2095, 2610, 2611 and 2620,
and by the tests at `ListTest.kt` 212 and 243 and `test_connect.py` 4033.
A signal sees a write of the whole field and not one in place.

So the selectors are the contract, and D37-A keeps them.
The state is read under the name it has.

### AP ServerTrust's rules, left in place

Each of these is in `connect.js` today, with its citation.
Under D34-A no block moves them: they stay in the plain logic, unedited.
A block that redraws what they decide (the sheet,
the rows) keeps their texts and tests.

| Rule | Where | Source |
|---|---|---|
| `plainOutside`: a plain address outside the home network is warned of | 197; `warnPlain` 2556 | the Add form's warning |
| `plainHTTP`: the home network's plain addresses too: no key is made or sent | 209 | ServerTrust.D26-A, ServerTrust.D27-A |
| `hasCA`: a server that has shown a CA, confirmed or learned, is never reached over plain HTTP | 219 | ServerTrust.D3-A |
| `probeState` drops a plain answer for a server with a CA | 294-296 (comment 289-290) | ServerTrust.D3-A |
| `moveableLan`: a plain announcement moves no address of a server with a CA; plain only where the saved LAN address is plain | 402-422 (412) | ServerTrust.D3-A, the owner's choice of 2026-12-11 |
| `addServer`'s `caOverPlain` and `connect.knownPlain`: the step down from `https://` to `http://` is none for a known node with a CA | 2312-2318 | ServerTrust.D3-A |
| `openServer`: a server with a CA gets no certificate question; the sheet and "Trust" only without one | 749-775 | ServerTrust.D39-D |
| `caNotGoneOn`: the error where another CA, or an unproven certificate at a LAN address, shows; no sheet, nothing to trust | 784-787 | ServerTrust.D39-D, ServerTrust.D40-A |
| `rowMenuState`: over any plain HTTP the key is not sent, so a login opens the card with no prompt | 596-612 | its comment cites MobileApp.D36-A, which ServerTrust.D26-A and ServerTrust.D27-A replaced |
| `fillAppLink`: the link that adds this server to another phone | 1531 | ServerTrust's Block 10, contract 12 |
| `addLink`, `takeLinks`, `askLink`: a link is asked about before anything is added or sent | 2370-2467 | ServerTrust's Block 10 |

The Kotlin side (`Origins.keyAllowed`,
the bridge's refusals) is not in this plan:
no block changes Kotlin that decides trust.

### ServerTrust's two hand-overs

**Block 11 and ServerTrust.D4-B.**
It needs, on the app's page, a sign-in form (user, password, second factor),
which `connect.html` has not:
its only password input is the shared dialog drawn into the empty
`#password-ask` (218; `shared/passwordask.tsx:473`),
and only after `storeLogin` was refused with `password_needed`.
Today the first sign-in to a server happens on the server's own page:
Add (`addServer` 2304,
`saveNew` 2493) saves the server with `ask: "start"` and no session (2507),
and a tap (`openServer` 718) loads the server's page in the WebView,
whose card (`login.js`,
`src/signin/Card.tsx`) asks for the user and the password.
No page of the app asks the password of a server that is not yet signed in.
What Block 11 builds on is here already:
`makeProof` (1344) runs the OPAQUE client in the page and the bridge's
`proofStart` and `proofFinish` carry the two messages;
the shared parts that draw a sign-in (`shared/passwordask.tsx`,
`shared/second.tsx`, `shared/factor.tsx`) exist.
What is not: a bridge call that returns the check value,
and one that signs in over the pinned connection (`connectCalls` has neither);
the server side is ServerTrust's too.
Under D36-A this plan gives Block 11 the parts to stand beside:
the sheets (Block 24) and the Login section (Block 25),
whose buttons call the plain `storeLogin`, the password's host and `makeProof`.
Block 11 adds its sign-in form beside them.
Its design, its check value and its attacker's review stay ServerTrust's.

**ServerTrust.D44-A.**
On `main` the server's page has the warning: `server.down` (`i18n/en.json:45`),
the sign's words in `src/header/ServerSign.tsx:38-41`,
and a pile whose first item is "Refresh now",
which polls (`src/header/Pile.tsx:39-46`).
On ServerTrust's Block 13 branch the pile, while the server is down,
also holds "Open at home address", for a browser.
ServerTrust.D44-A asks for three buttons:

| Button | Where | What exists | What is missing |
|---|---|---|---|
| Retry now | the warning, in a browser and in the app | "Refresh now" (`server.reload` is another item, the reload) | D39: whether it is the retry as it is, relabelled, or a second item |
| Search the local network | in the app, on a private network alone | `discover` for the connect page alone (`bridge.js:82`, `connectCalls`); `connect.js`'s `search` (2565) | a way to reach it from a server's page: a fragment of the connect page that opens the Add page with a search (its fragments are `#app-settings`, `#settings=<id>` and `#unreachable=<id>`, `Origins.kt:21-32`, `connect.js:45-60`), or a call in `serverCalls` (`Origins.kt:89`) |
| Back to the server list | in the app | `connect()` (`bridge.js:133`, `serverCalls`; `Bridge.kt:536-539`), which loads the list with no fragment | the button |

`connect()` shows the Add page only while the list is empty (`firstPage` 1911);
nothing opens it, or a search, from a server's page.
A change to `serverCalls` widens what a server's page, a remote one too,
may ask of the app,
and starts a scan of the phone's network from a page that is not the app's own;
that is ServerTrust's trust surface, and it goes to ServerTrust's review first.
So Block 29 prefers the fragment route, where the connect page searches itself.

### Collisions

- **AP UiCleanup's Block 8** (one level model for headers) is being built since
  2026-12-20, as its session told the owner.
  It changes `connect.html`, `connect.js`, `style.css` and `src/shared/`.
  Block 23 starts from `main` after it is merged.
- **AP ServerTrust's Blocks 13 and 14** (branches,
  waiting for the owner's phone check; 14 is stacked on 13).
  They change `probeState`'s signature and its caller `probeServer`:
  `probeState(s, probed, asked)`,
  and a state of `lan` also for an address that is not among those asked but one
  of the box's home addresses the app learned (ServerTrust.D45-A);
  ten lines of `connect.js`.
  Block 23's whole writes in `probeServer` (324-345) sit beside the change at
  328: whichever merges second resolves it.
  They change `Bridge.kt` (`withLearned`, `openAt`, `learnHome`),
  add `RouteTest.kt` to leg 1, and change the server page's `app.js`,
  `header.js` (+82), the six `i18n/*.json`, `style.css`, `src/index.ts`,
  `src/api.d.ts`,
  `src/plain/app.d.ts` and `src/header/ServerSign.tsx` (the "down" item).
  They change files this plan's blocks also change:
  `tools/ui-test/test_connect.py` (+14, one test),
  `tools/ui-test/fake_bridge.js` (+16, the probe's `home`),
  `docs/app.md` (+103) and `docs/ui.md`.
  They do not change `connect.html`, `src/connect.tsx`,
  `components.js` or the three part files.
  Block 29 changes `ServerSign.tsx`, `header.js`,
  the `i18n` files and `style.css` too, and so comes after both.
- **ServerTrust's Block 11** under D36.
- **The bridge's contract:**
  12 on `main`, unreleased (`docs/app.md:618`, `:937`; `bridge.js:77`);
  the released line is at 7.
  The move adds no call and no number.
  Block 29's call, if the owner takes one,
  would come within 12 while it is unreleased, else with the next number.
- **The "Android app" session (MobileApp)** shares `Bridge.kt`, `MainActivity.kt`,
  `Prober.kt` and the androidTest classes with this plan.
  Under D37-A only `ListTest.kt`'s two writes in place change (Block 23).
- **The contract's sentence** (`AGENTS.md:787-794`) says `connect.js` clones the
  `<template>`s of `connect.html`,
  and that a plain script writes no copy of an element.
  Blocks 27 and 28 take the templates out;
  the sentence changes at Block 28's gate.
- **The 0.19 cut**
  (D38).

## Implementation Plan

### Rules of every block

- Each block moves drawing only; the logic it calls stays plain,
  in `connect.js`.
  Every function of `connect.js` stays in the file or is named in exactly one block.
- Each block that takes markup out of `connect.html` rewrites, in that block,
  every plain user of that markup, and says so.
- No change a user sees: the same texts and keys, the same ids and classes,
  the bridge's calls in the same order, the same answers to the tests.
  A defect found on the way is told to the owner and fixed only on the owner's
  word, in a commit of its own.
- ServerTrust's rules (Analysis, "AP ServerTrust's rules,
  left in place") are not edited.
- Parts draw on a later tick:
  a test that reads the DOM after a plain call gets a wait,
  and the block names it.
- Checks: `make ui`, `make ui-check`, the guard,
  and `go test ./internal/server` for the page's ids.
  Locally only the `test_connect.py` cases of the moved section,
  in one case (390-en), at `nice -n 10`, with `MASSIMO_ENV_FILE=/dev/null`.
  The whole UI suite and the emulator's three legs are CI's.
  No `./gradlew --stop`: it kills every Gradle daemon of the user.
- No changelog fragment where nothing a user sees changes; the commit says so.
- `docs/ui.md` and `docs/app.md` are kept current in each block,
  under their real headings: `docs/app.md` "The connect page" (16),
  "A confirmation on the connect page" (381), "The list's ☰" (494),
  "A server's settings" (517), "A server's row" (545),
  "The calls of the connect page" (755), "How the page uses it" (957);
  `docs/ui.md` "Header" (1247), "How the page is built" (5043),
  "The parts" (5106).
- Code comments cite `AP AppPages v2.0, Block N`.
- A Sonnet sub-agent builds, an Opus sub-agent reviews from the code alone,
  and each check runs by its exit code.
  The owner merges.

### Order

23 after UiCleanup's Block 8 is merged;
24 and 25 next (ServerTrust's Block 11 waits for them); 26, 27, 28;
29 once ServerTrust's Blocks 13 and 14 are both merged.
Blocks are built one at a time,
each from `origin/main` after the one before is merged;
only one pull request is open.
Under D38-A the next may be built and reviewed before the cut,
its pull request waiting for it;
the cost is a rebase of the held branch over what merges meanwhile
(ServerTrust's Blocks 13 and 14, UiCleanup's Block 8).
This revision and the roadmap's pointer
(`docs(roadmap): The app's page in TSX is AP AppPages v2.0`) ride in the first
pull request that merges, which may be Block 29's under D38-A.
Block 29's comments cite a revision that is on `main` only then.

Blocks 1 to 22 are merged; v1.4 has their text,
and each heading below is one line.

### Block 1: The certificate's fingerprint copies, on Info and on the trust sheet

Merged (#688); v1.4 has it.

### Block 2: The app's bundle takes no global of the web page

Merged (#690); v1.4 has it.

### Block 3: Back closes what is open, told over the bridge, and Cancel has a label

Merged (#693, with Block 4); v1.4 has it.

### Block 4: Forget login and Sign out of all ask, and the page's questions float

Merged (#693, with Block 3); v1.4 has it.

### Block 5: The server's password dialog, with the second factor's code

Merged (#704); v1.4 has it.
Its phone check is open.

### Block 6: The ☰ is the shared menu, and every version row copies

Merged (#713); v1.4 has it.

### Block 7: One shared typed-id confirmation

Merged (#701); v1.4 has it.

### Block 8: The Connection form and its tabs on the shared parts

Merged (#706); v1.4 has it.

### Block 9: Info's facts in the shared list

Merged (#695); v1.4 has it.

### Block 10: A new password's repetition hides while the eye shows it

Merged (#694); v1.4 has it.

### Block 11: Servers, Add server and Settings are page links

Merged (#703); v1.4 has it.

### Block 12: A server's row has a ⋯ menu

Merged (#714); v1.4 has it.

### Block 13: Store login warns of a clock off the server's, and a user with both factors is tested

Merged (#716); v1.4 has it.

### Block 14: A server's row in the app is the shared list row, its ⋯ right-most

Merged (#724 and #734); v1.4 has it.

### Block 15: Back on a server's page closes what is open, and leaving asks twice

Merged (#789); v1.4 has it.

### Block 16: The password dialog keeps a wrong password, masked and selected

Merged (#785); v1.4 has it.

### Block 17: A TOTP code used once is tested, and one this device took says so

Merged (#792); v1.4 has it.

### Block 18: The app's password dialog has its eye, from the server's `/healthz`

Merged (#793); v1.4 has it.

### Block 19: The app hands the authenticator link to Android

Merged (#814); v1.4 has it.

### Block 20: A signed-in server's ⋯ offers the server's pages

Merged (#795); v1.4 has it.

### Block 21: A server's ⋯ sits inside its row's frame

Merged (#791); v1.4 has it.

### Block 22: The app and a server's page say what cannot work together, before a step fails

Merged (#817); v1.4 has it.

### Block 23: The page's state is signals

D34-A, D37-A.
After UiCleanup's Block 8 is merged.

Its first step decides how `conn` becomes signal-backed with the script order,
`connect-parts.js` before `connect.js`,
which `TestUIServed` requires (`ui_test.go:54`):

- either the server page's order:
  the plain script first and the bundle adopting `conn` after it,
  as `shared/data.ts:22-45` adopts `state`, with `TestUIServed` changed;
- or the bundle owning the model and `connect.js` binding it at its top.

It is chosen by reading what `connect.js` calls of a part at load.
`conn` keeps its name (D37-A).
Its element fields (`panel`, `form`, `menu`, `links`) stay plain handles,
not signals.

Moves: the model, `conn`'s fields (63-90).
`$`, the constants, `back`, `theBridge`, `serverById`, `can`,
`say` and `takeBack` stay plain.

- The twelve writes in place (`connect.js` 126, 132, 244, 324, 328, 345, 478,
  1879, 2095, 2610, 2611, 2620) and the tests' (`ListTest.kt` 212 and 243,
  `test_connect.py` 4033) are made whole.
  `TestStateWrittenWhole` (`ui_test.go:964`) learns `conn`'s fields.
- `serverhead.tsx`, `connection.tsx` and `listmenu.tsx` move into `src/connect/`.
  `docs/ui.md`'s region table says `src/connect/` is the app page's and not one
  of the web page's regions (`TestRegionsKnowNoOtherRegion`,
  `ui_test.go:849-870`, holds while it imports only `shared/` and `model/`).
- `src/plain/connect.d.ts` declares the plain globals of `connect.js` that the
  parts call, and the guard is made two-way (Analysis).
- The check that every id looked up exists (`TestUIPage`,
  `ui_test.go:366-383`) learns the ids `src/connect/` mounts into,
  against `connect.html`.
- The roadmap's item 22 is pointed at this plan,
  its stale open point replaced by ServerTrust's settlement.

`connect.html` and `components.js` lose nothing.
No test changes its reads: `conn` keeps its name.

Docs: `docs/ui.md` ("How the page is built", "The parts"),
`docs/app.md` ("The connect page").
Commit: `refactor(app): The app's page keeps its state in signals`.

**Verification:**
the guard in both directions and `make ui-check` pass; `TestUIServed`,
`TestStateWrittenWhole` and `TestUIPage`; `go test ./internal/server`;
the emulator's three legs on CI; `test_connect.py` in one case;
a redraw after a plain write of the whole field,
by a case that reads the DOM after a wait.

### Block 24: The sheets are parts

D34-A.

Moves: `#fp-dialog`, `#link-dialog` and `#move-dialog` (`connect.html` 176-205)
drawn by parts from signals, their ids kept (`#fp-title`, `#fp-text`,
`#fp-old-row`, `#fp-old`, `#fp-new-label`, `#fp-new-cert`, `#fp-new-ca`,
`#fp-new`, `#fp-compare`, `#fp-cancel`, `#fp-trust`; `#link-title`,
`#link-name`, `#link-addresses`, `#link-text`, `#link-cancel`, `#link-add`;
`#move-title`, `#move-text`, `#move-no`, `#move-yes`).
The drawing of `askTrust` (2250), `askLink` (2370) and `moveSheet` (489),
and the fingerprint helpers `showFingerprint`, `fingerprintCopy`,
`fingerprintName` and `nameFingerprintSheet`.
`askTrust`, `askLink` and `askMove` stay plain promises over them,
and every ServerTrust rule beside them stays.
The sheet's fingerprints and Info's `Fingerprint` (`src/connect.tsx` 239-249)
become one part.

Plain users of the markup rewritten here: `anyOpen` reads `$("fp-dialog").open`,
`$("move-dialog").open` and `$("link-dialog").open` (`connect.js:2111-2113`);
it reads their open state through `MassimoParts` in this block,
so that Back does not throw on `null.open`.
`initFingerprintSheet` and `askMove`'s handlers move into the parts.

`connect.html` loses the three dialogs' markup.
`components.js` loses nothing: `copyLabel` (2237),
`copyable` and `copyIcon`
(2205, 2207) lose their direct calls here but keep callers through `copyEl` (`home.js`).

Tests: `KeepTest` (`#fp-new`, `#fp-trust`, `#fp-cancel`),
`AddLinkTest` (`#link-*`,
`#fp-*`) and the `test_connect.py` cases of the sheets run unchanged;
waits are added where a case reads a sheet at once.

Docs: `docs/ui.md` ("The parts"), `docs/app.md` ("The connect page").
Commit: `refactor(app): The fingerprint, link and move sheets are parts`.

**Verification:**
`AddLinkTest`'s five and `KeepTest`'s two on CI;
`test_connect.py`'s sheet cases in one case; Back with a sheet open closes it;
`TestUIPage` passes with the ids gone from `connect.html`;
ServerTrust's rules (`openServer`'s no-question branch, `caNotGoneOn`,
`knownPlain`) unedited, shown by `git diff` of their lines.

### Block 25: The Login section is a part

D35-A.
Where the owner takes D35-B, this block does not run,
and the section stays hand-made.

Moves: the drawing of `fillLogin` (1079-1137) and `showsKeys` (1146-1164).
The section is a part drawn into the panel;
ids and classes kept (`.server-session`, `.server-login-off`,
`.server-login-kept`, `.server-store-login`, `.server-key-show`,
`.server-key-left`).
Its buttons call the plain `signOut`, `turnOff`,
`storeLogin` and `showInProfile`.
`storeLogin`, the password's host (`askHost`), `makeProof`, `signOut`,
`forgetLogin`, `showInProfile` and `probed` (1169) stay plain.
The panel, until Block 26, is plain and mounts the part through `MassimoParts`.

ServerTrust's Block 11 adds its sign-in form beside these parts (D36-A).
This block builds no sign-in form.

`connect.html` and `components.js` lose nothing.

Tests: `CodesTest`, `KeepTest`, `SessionsTest`,
`HeldTest` and `ListTest` (`.server-login-*`, `.server-key-*`) run unchanged;
`test_connect.py`'s Login and Store login cases get a wait where they read the
section at once; its two calls of `askPassword` stay (the function stays plain).

Docs: `docs/ui.md`, `docs/app.md` ("A server's settings").
Commit: `refactor(app): The Login section is a part`.

**Verification:**
the Store login cases on CI (Block 5's carried check is the owner's, by phone);
`proofStart` and `proofFinish` are called in the same order with the same
arguments, shown by the unchanged cases;
the clock note and both factors (Block 13) as before.

### Block 26: A server's settings panel and its Info are parts

Moves: the drawing of `settingsPanel` (930-972): its head and sections,
and `showSection`; and Info's drawing: Server (`fillServer`, 1483),
the app link (`fillAppLink`, 1531),
the take-on (`fillTakeOn`) and Certificate (`fillCert`, 1665).
`toggleSettings`, `saveSettings`, `fillFacts`,
`askAppLink` and `takeOn` stay plain.

- The panel is one part: head, tabs, the Connection form (`connection`),
  the Login part (Block 25) and Info.
  `.server-panel`, `.server-close`, `.server-tab[data-tab]`,
  `.server-section[data-section]`,
  `.server-certificate` and `.cert-ca` are kept.
- Info's facts stay the shared `KvList`;
  `fillAppLink`'s ServerTrust citation (its Block 10, contract 12) moves with it.
- `saveSettings` takes the Connection form's draft through the handle, as today.

Tests changed here: `test_connect.py`'s calls of `showSection` (5) and its reads
of `conn.panel` (2123-2299),
which become a wait for the part and then the same reads.
`toggleSettings` stays plain; its seven calls are not touched.

`components.js` loses `dropResult`'s direct call if it is the last (D11-A,
read at this block).

Docs: `docs/ui.md`, `docs/app.md` ("A server's settings").
Commit: `refactor(app): A server's settings panel and its Info are parts`.

**Verification:**
`ServerCaTest`'s five on CI; the certificate section for a server with a CA,
one without and one that changed;
the settings' unsaved-changes question with "Stay" focused (D14-A).

### Block 27: The list is a part

Moves: the drawing of the list: `serverRow` (567), `fillRow` (640),
`renderServers`' drawing (680) and the badges, from the signals.
The list is a part mounted into an emptied `#server-list` (`#servers-body`
already holds `#server-list` and `#servers-empty`, `connect.html` 110-113);
rows follow their server and probe without `renderServers`' row-by-row update.
`.server-row[data-id]`, `.server-open`, `.session-badge`,
`#server-list` and `#servers-empty` are kept.

`<template id="tpl-server">` (227-231) goes from `connect.html`,
and `serverRow`'s `fromTemplate` with it.
`openServer`, `rowMenuState`, `signOutAll`, `forgetAll`,
`askRemove` and `removeServer` stay plain, with ServerTrust's rules beside them,
so `hideToast` keeps its callers.

Tests changed here: `test_connect.py`'s calls of `renderServers` (4)
and `renderMenu` (2), which call the part's redraw and wait for it.
`EmulatorTest.kt`'s `LIST_READY` reads the same selectors and waits as before.

Docs: `docs/ui.md`, `docs/app.md` ("A server's row").
Commit: `refactor(app): The list of servers is a part`.

**Verification:**
`ListTest`'s ten and `TapTest`'s eight on CI; the ⋯'s items as v1.4's Blocks 12,
20 and 21 have them; Forget all, Sign out of all and Remove still ask first;
the row's frame (Block 21) as it was, by a screenshot at 390 px in the UI case.

### Block 28: The cards are parts

Moves: the Add form (`#add-form`, `#add-address`, `#add-warn`, `#add-msg`,
the submit), the found list (`#found-list`, `#found-state`, `#search-btn`,
`foundRow` and `renderFound`), App settings (`#app-card`, `#app-appearance`,
`#app-msg`) and the server on the phone (`#core-card`, `#core-status`,
`#core-stop`, `#core-start`, `renderCore`).
`<template id="tpl-found">` (234-236) goes.
The logic (`addServer`, `addAddress`, `search`, `onFound`, `saveNew`, `initApp`,
`saveAppearance`, `coreDo`, `initCore`) stays plain and calls the parts.

Plain users of the markup rewritten here: `init`'s wiring of `#add-form`,
`#add-address` and `#search-btn` (2772-2778) and `showPage`'s `#add-msg` (1966)
move into the parts.
`#probe-btn` stays in the skeleton, its wiring as it is; 15 UI tests read it.

`components.js` loses the builders left without a caller (D11-A):
`setOff` (last caller `renderCore` 2673-2674),
`fromTemplate` (last callers `serverRow` and `foundRow`),
`dropResult` and others as checked then, never from the survey alone.

The contract's sentence on `connect.js` cloning the templates
(`AGENTS.md:787-794`) changes, and is put to the owner at this block's gate.
`docs/ui.md` and `docs/app.md` describe how the app's page is built.

Tests changed here: `test_connect.py`'s calls of `showPage` (2) get a wait;
the Add form's and the found list's cases run unchanged otherwise.

Docs: `docs/ui.md` ("How the page is built"),
`docs/app.md` ("The connect page"), `AGENTS.md`.
Commit: `refactor(app): The cards of the app's page are parts`.

**Verification:**
`ConnectPageTest` and `ListTest` on CI (`#add`'s `hidden` class);
the three legs; `TestConnectSpriteMatchesIndex`; `TestUIPage`,
which now checks the ids the parts mount into;
the owner's phone round over the whole page from the nightly app: the list, Add,
a link, Login, Info, settings, Back, App settings, the server on the phone;
nothing looks or acts otherwise.

### Block 29: The server's warning that it cannot be reached gets ServerTrust's buttons

ServerTrust.D44-A, D39.
After ServerTrust's Blocks 13 and 14 are both merged:
both change `ServerSign.tsx`, `header.js`, the six `i18n/*.json`,
`style.css` and `src/index.ts`.

On the server's page (`src/header/ServerSign.tsx`,
the pile while the server is down):

- the retry, as D39 settles it: the pile's "Refresh now" as it is (A),
  "Retry now" while the server is down (B), or a second item (C);
- in the app, "Search the local network" (on a private network alone) and "Back
  to the server list" (`connect()`).

The way to the search is the connect page's fragment route:
a fragment like the three of `Origins.kt:21-32`,
the connect page searching itself.
A change to `serverCalls` (`Origins.kt:89`) goes to ServerTrust's review first,
and to the owner.
Its first step reads how the page learns that the phone is on a private network,
and how the fragment opens the Add page with a search.
Any new call or field is put to the owner before it is built,
and comes within contract 12 while it is unreleased.

New texts, in all six languages,
under `server.*` (as `server.reload` and `server.openHome`), the keys proposed:

| Key | English |
|---|---|
| `server.searchNetwork` | Search the local network |
| `server.backToList` | Back to the server list |
| `server.retryNow` | Retry now (only under D39-B or D39-C) |

Tests: `test_server_sign.py`, on `fake_bridge.js` (`kind: "server"`),
and an androidTest case if the app's route changes.

Docs: `docs/ui.md` ("Header"), `docs/app.md`,
`docs/api-v1.md` if a call is added.
Changelog fragment: a user sees new buttons.
Commit: `feat(ui): The warning that the server cannot be reached offers the way back`.

**Verification:**
with the fake bridge, a server that does not answer shows the retry,
and in the app also the other two, the second only on a private network;
the retry probes again and clears on an answer;
"Back to the server list" calls `connect()`;
the search opens the Add page and searches; the owner's phone check.

### Before the retirement

The plan does not retire until each of these is settled.

- The owner's phone checks carried from v1.4: Block 5's; Blocks 6 and 13 again;
  Blocks 15 to 22 from the nightly app.
- F6's retry.
- The phone round after Block 28, and Block 29's phone check.
- ServerTrust told which merged blocks its Block 11 builds on (D36-A).
- The roadmap's item 22 removed.
- The analyses of 2026-12-11 kept or removed at the retirement.
- D34 to D39 answered.

## Proposed commit messages

- The plan: `chore(aps): +AppPages v2.0, the app's page in TSX`,
  riding in the first pull request that merges with
  `docs(roadmap): The app's page in TSX is AP AppPages v2.0`.
- Block 23: `refactor(app): The app's page keeps its state in signals`.
- Block 24: `refactor(app): The fingerprint, link and move sheets are parts`.
- Block 25: `refactor(app): The Login section is a part`.
- Block 26: `refactor(app): A server's settings panel and its Info are parts`.
- Block 27: `refactor(app): The list of servers is a part`.
- Block 28: `refactor(app): The cards of the app's page are parts`.
- Block 29: `feat(ui): The warning that the server cannot be reached offers the way back`.
- Pull request titles: `merge(AppPages/Block-<n>): <headline>`.

## Change History

- v2.0 (2026-12-20): by `PLAN+`.
  Replaces v1.4 with the roadmap's item 22, starting afresh as the owner asked.
  Carried over: the blocks' numbers (Blocks 1 to 22, merged, a line each),
  a line for each of D1 to D32, D33 recorded,
  Block 15's first-load rule made exact, the open phone checks and F6's retry,
  what is not this plan's.
  New: D34 to D39 asked, Blocks 23 to 29;
  AP ServerTrust's design taken as given and its rules left in place,
  with its two hand-overs (Block 11, D44-A).
  No NOTE to fold.
  Reviewed on Opus before the gate, its findings worked in.
  Before it: v1.0 (2026-12-12), v1.1 (2026-12-12), v1.2 (2026-12-12),
  v1.3 (2026-12-13), v1.4 (2026-12-16).
