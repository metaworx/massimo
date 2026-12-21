# AP AppPages v2.2: The app's page in TSX

## TL;DR

The Android app's connect page, `connect.js` (2,797 lines),
first moves whole into typed modules under `src/connect/`, a section a module,
its design kept: the same functions and the bridge's calls in the same order
(D34-D).
Cases run before and after the move show that nothing changed.
Then its state becomes signals and its drawing moves into parts,
a section a block, as the server's page is drawn.
What a user sees stays as it is, but in Blocks 30 to 35.
Four faults of the old page are fixed on the way (D40, D42 to D44),
three of them in `maint/0.17` first and merged up.

- port: plain `connect.js` → typed modules, one commit a module (Block 23)
- state: `conn` → signals, under the same name (D37-A)
- drawing: hand-made → parts: the sheets, Login (D35-A), panel and Info,
  the list, the cards
- AP ServerTrust: its rules moved unedited; its D44-A buttons are Block 30
  (D39-A); its Block 11 is this plan's Block 31 (D36-B)
- built on one branch off `main`, checked by manual CI runs;
  merged after 0.19 is cut (D38-A)
- old faults: Block 32 on `maint/0.17` (D42, D43, D44-A), Block 33 on `main`
  (D40-D); the branch carries them by hand (Block 34) and then drops the
  parts' copying of the old drawing (D41-A, Block 35)
- v1.4: Blocks 1 to 22 merged; its phone checks and F6's retry carried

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
23. `connect.js` is typed modules
24. The page's state is signals
25. The sheets are parts
26. The Login section is a part
27. A server's settings panel and its Info are parts
28. The list is a part
29. The cards are parts
30. The server's warning that it cannot be reached gets ServerTrust's buttons
31. The password confirms the server at the first sign-in
32. A save, the found list and Sign out are fixed on the old lines
    (on `maint/0.17`, merged up)
33. Two sheets asked at once wait their turn, and the open one shows them
    (on `main`)
34. The branch carries Blocks 32 and 33 into the modules
35. The parts follow the data, as the data changes

State on 2026-12-21: Blocks 1 to 22 are merged.
Blocks 23 to 29 are built on `claude/apppages-v2`, each reviewed and green on
manual CI runs.
Block 30 waits for ServerTrust's Blocks 13 and 14 on `main`,
Block 31 for the owner's confirmation of ServerTrust.D4-B and ServerTrust's
hand-over.
Blocks 32 to 35 are new in v2.2.
D34 to D44 are taken; the next is D45.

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
This plan takes that design as given and moves its rules unedited
(Analysis, "AP ServerTrust's rules, moved unedited").
It decides the trust of no address.

AP ServerTrust hands two things to this plan:

- Block 11, "The password confirms the server at the first sign-in"
  (ServerTrust.D4-B, also planned as recommended):
  it "waits for the plan of the roadmap's item 22, and may move into it".
  It needs a sign-in form on the app's own page, which that page has not.
  Under D36-B it is this plan's Block 31.
- ServerTrust.D44-A: "the warning's buttons go to a revision of AP AppPages".
  They are Block 30.

The owner also asked whether 0.19 should be cut and frozen before v2.0 is built.
The answer given was yes, before v2.0's first block merges,
but the cut waits for ServerTrust's Block 13:
ServerTrust.D41-A ties its Blocks 4 to 10 and 12, already on `main`,
to Block 13 in one release, and the release of its Block 14 is ServerTrust.D52.
D38 writes that in.

v2.0 went to the gate on 2026-12-20 with D34-A recommended:
the logic left plain and only the drawing moved.
The owner asked instead whether `connect.js` could be split into typed modules
at once, its design kept,
"no visible gain but better modularization and type checking",
whether its functions could be tested before and after,
and whether the move goes in one commit or one a module.
The answer was D34-D, a new option:
cases written first, run against today's file and again after each step,
and one commit a module, in one block.
The owner then took D34-D and the other decisions as recommended,
D36 to be weighed again under D34-D; it is D36-B (Decisions).
The owner added that a push of the branch after a commit allows a manual CI run
of the app's tests, a second layer of verification,
and asked for every new block to be built on a branch off `main`
until a question comes up that only the owner can answer.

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

The owner's, on 2026-12-11 to 2026-12-21; the next is D45.
The full text of D1 to D32 is in v1.4; D33 is recorded here.
Each is a line, with the block it went into.
Code and documents cite D7, D10, D14 to D18, D21 to D23, D25,
D27, D29 to D33, D41 and D43 (`git grep "AppPages.*D[0-9]"`).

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

**Taken on 2026-12-20, D34 to D39**
(asked in v2.0, taken by the owner's `PLAN++` of v2.1:
D34-D and D36-B as below, the rest as v2.0 recommended).
New letters never reuse old ones.

- **D34-D.
  `connect.js` moves whole into typed modules first, its design kept.**
  Block 23 ports the file into modules under `src/connect/`,
  a section a module of about 100 to 400 lines:
  every function keeps its name, its body and its calls in their order;
  the changes are types, imports and exports,
  and the assertions strict TypeScript asks for.
  Blocks 24 to 29 then move the state into signals and the drawing into parts,
  as v2.0 planned them, in TypeScript.
  The owner's reason: no change a user sees,
  but smaller files, modules and a type check over the whole page.
  Gain besides: the bundle owns the model,
  so the script order v2.0's Block 23 had to work around is gone;
  ServerTrust's Block 11 is built in TypeScript.
  Cost: one block of about 2,800 lines,
  reviewed function by function against the old file;
  the embed, the Go tests that name `connect.js` and the contract's sentence
  change;
  ServerTrust's rules are moved, not rewritten,
  and the cases before and after show it.
  Not taken: A (the logic stays plain, the drawing alone moves),
  B (the logic rewritten into modules section by section,
  `connect.js` removed last), C (not now).
- **D35-A.**
  The Login section's drawing moves too; D26-A is given up.
  D26-A's reasons are its cost:
  the section is bridge state with no twin on the server's page,
  it is the most-tested and most recently changed part,
  and the move buys no behaviour.
  Not taken: B (it stays hand-made).
- **D36-B.**
  AP ServerTrust's Block 11 (ServerTrust.D4-B) joins this plan as Block 31,
  its design and its attacker's review as that plan has them
  (ServerTrust.D16-A).
  v2.0 recommended A (it stays ServerTrust's);
  under D34-D the page it adds a form to is the typed modules this plan builds,
  and ServerTrust's retirement then waits on nothing of this plan.
  Before Block 31 is built:
  the owner confirms ServerTrust.D4-B, planned as recommended there,
  and ServerTrust's plan records the hand-over.
  Cost: this plan carries a security block it did not design.
- **D37-A.**
  `conn` keeps its name and is the model itself,
  backed by signals from Block 24,
  read and written by the tests as the server page's UI tests read `state`
  (`test_app_too_old.py:53`, `test_icon_choice.py:157`, `conftest.py:1025`,
  `test_log.py`).
  After Block 23 the bundle puts `conn` and the functions the tests call on
  `window` under their names.
  The writes made in place are made whole (Block 24).
  A test's call of a drawing function that a block moves changes in that
  block.
  Every id, class and data attribute a test reads stays on the element it reads.
  Not taken: B (one read-only handle on `MassimoParts`).
  UiParts.D220 is about the `MassimoParts.<region>` functions,
  not about the state the tests read.
- **D38-A.**
  Blocks 23 to 29 merge after 0.19 is cut,
  so that 0.19 ships the page its phone checks were made on,
  and the move settles on `main` for 0.20.
  The cut waits for ServerTrust's Block 13 (ServerTrust.D41-A).
  Block 30 merges once ServerTrust's Blocks 13 and 14 are merged,
  in 0.19 if that is before the cut.
  Cost: a fix of the app's page on the 0.19 line is written against the old
  `connect.js`, and its merge up to `main` is a port by hand;
  ServerTrust's Block 11, now Block 31, lands in 0.20.
  Not taken: B (each block merges when it is ready).
- **D39-A.**
  The pile's "Refresh now" (`src/header/Pile.tsx:39-46`) is
  ServerTrust.D44-A's retry, as it is: no second item, no new text.
  Cost: D44-A's words "Retry now" are not used.
  Not taken: B ("Retry now" while the server is down), C (a second item).

**Taken on 2026-12-21, D40 to D44**
(by the owner's `PLAN++` of v2.2; D44 was asked then).
New letters never reuse old ones.

- **D40-D.
  Two sheets asked at once: the second waits its turn,
  and the open sheet shows the ones waiting.**
  Old defect: the page's sheets (fingerprint, link, move) are modal;
  a second ask of a sheet replaces the first, whose flow never settles,
  so linking stays stuck;
  and Back closes the sheets in a fixed order, not the top one.
  Two meet only when a link comes in from outside while one is open;
  each has a flow waiting on its answer.
  Options:
  A (the second waits its turn),
  B (it answers the open one "no"),
  C (as it is),
  D (new, 2026-12-21: A, and the open sheet shows the ones waiting).
  D: the asks are queued, one open at a time
  (the move sheet keeps its rule of not being asked while another is;
  Back answers the open one as its Cancel does, and the next opens);
  behind the open sheet a frame for each one waiting, two at most,
  as the message pile's, drawn by the same shared part;
  a line in the sheet says how many wait (six languages);
  the frames pulse once as one joins, and not where motion is reduced.
  Not a steady blink: it draws the eye from the fingerprints the sheet asks
  to compare, and a blink past five seconds needs a way to stop it.
  No switching between sheets: each is modal,
  and each has a flow waiting on its answer.
  Taken: D (Block 33, on `main`).
- **D41-A.
  The parts follow the data after the move, not before.**
  Up to Block 29 the parts copy the old drawing:
  a key over what the old code compared rebuilds a part where it rebuilt it,
  at the moments it drew (Rules, Blocks 26 to 29);
  then one commit of its own (Block 35) drops the copying,
  with a changelog fragment:
  a busy Sign out stays busy, an open question stays open and the focus stays
  put through a redraw.
  Options: A (this), B (copy for good), C (draw in place inside the move
  commits).
  Taken: A.
- **D42-A.
  A slow Save closes another server's panel opened meanwhile (old defect).**
  Fixed in a commit of its own with a fragment (Block 32).
  Option B: left.
  Taken: A.
- **D43-A.
  The found list's old defects.**
  A found row's Add sends the name the row was made with, not the one heard
  since;
  while two found servers share an address each drawing leaves one more row
  behind, and a left-behind row's Add adds another server.
  Fixed in a commit of its own with a fragment (Block 32).
  Option B: left.
  Taken: A.
- **D44-A (asked 2026-12-21).
  The double sign-out.**
  Sign out's busy state is the button's, and a redraw while it runs draws a new
  button that a second tap signs out with again;
  on `maint/0.17`, `maint/0.18` and `main` alike.
  A: fixed on `maint/0.17` with D42 and D43, merged up (Block 32).
  B: the old lines keep it, and only D41-A ends it on the branch.
  Taken: A.
- **Lines checked for D42 to D44**
  (the lowest-line rule, `AGENTS.md`: a fix goes to the lowest line whose code
  has the fault, as a pull request into that maint line, merged upward):
  the faults of D42, D43 and D44 are in `connect.js` on `maint/0.17`,
  `maint/0.18` and `main`.
  D40's needs the link sheet, which only `main` has:
  on 0.17 and 0.18 the trust sheet is asked from the page's own buttons,
  which a modal sheet covers,
  and the move sheet is not asked while a dialog is open.

### Not this plan's

- AP ServerTrust's trust rules: Block 23 moves them unedited,
  and Block 31 builds ServerTrust.D4-B's design as that plan has it.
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
in `src/connect/`, with no plain script of its own:

- the entry stays `src/connect.tsx` and the bundle `connect-parts.js`,
  which now holds the logic too; the guard (D16-A) stays;
- the state is the app's own model, `conn`,
  never the web page's `shared/data.ts`, which writes `app.js`'s `state`;
- `connect.html` loads `i18n.js`, `components.js` and `connect-parts.js`;
  the modules call the builders of `components.js` and the `t` of `i18n.js`
  as the parts do, declared in `src/plain/*.d.ts`;
- from Block 25 on, regions mount by id into `connect.html`'s skeleton
  (`mounter`);
- `serverhead.tsx`, `connection.tsx` and `listmenu.tsx` move into
  `src/connect/` in Block 23.

During Block 23 the moved sections and the plain rest live side by side.
The bundle loads first, so a moved section is on `window` under its names
for the plain rest,
and calls the plain rest at run time only,
through names declared in a `src/plain/connect.d.ts` of the block's own.
Both go in the block's last commit, with `connect.js`,
and the page's start then runs from the bundle.
A missing bundle fails closed:
the APK is refused without it (`app/android/app/build.gradle.kts:238-241`).
`BundleUi` copies all of `ui/` but its exclusions and needs no change
(`build.gradle.kts:243`).
The web page's bundle, `parts.js`, imports nothing of `src/connect/`
(`TestRegionsKnowNoOtherRegion`, `ui_test.go:849-870`).

The risk of redraw: parts draw on a later tick than the plain code draws today.
A test that calls a function and reads the DOM at once (`keepServer(…)`
then `renderServers()`, `test_connect.py:4426,4432`;
the row count of `LIST_READY`, `EmulatorTest.kt:290-293`) gets a wait,
as the server page's tests do, from Block 25 on.
Each block names the waits it adds.

### The cases before and after (D34-D)

`connect.js` is a plain script that starts the page as it loads,
so a test runner outside a browser cannot load today's file.
The UI suite can:
`test_connect.py` already calls ten of its functions by name in the page,
on `fake_bridge.js`.
The cases built cover about 38 functions with about 380 rows,
those that touch neither the page nor the bridge.
AP ServerTrust's rules lead them: `plainOutside` (197), `plainHTTP` (209),
`hasCA` (219), `probeState` (294), `rowMenuState` (608), `caNotGoneOn` (784),
and `firstPage` (1911).
`moveableLan` (402) is a top-level async function that calls the bridge's probe:
the cases reach it in its branches before the probe.
`knownPlain` and `caOverPlain` are inner functions of `addServer`, whose first
statement awaits the bridge, so no case reaches them.
Block 23's first commit writes table-driven cases over them,
inputs and the answer expected, and runs them against today's file;
each later commit runs them unchanged.
They show what the page does now, its quirks too:
`isPrivateHost` is true for "", null and 5 and false for
`::ffff:192.168.1.1`; `plainHTTP("ftp://…")` is true;
`parseURL` appends "/" to a file path; `keyForm(":")` is true;
`hasCA` takes any truthy `ca_learned`; `connectionDiffers` returns
`form.differs()`'s value; `certOf` drops `ca_addresses` without `ca_names`;
`rowMenuState` says "fingerprint" for an unknown rule; `caNotGoneOn` gives the
learned-key text for a server with no CA; `probeState` takes the first answer.
None is changed.
The drawing stays covered as it is, by `test_connect.py` and the Android
classes.
A runner of TypeScript tests outside a browser could come later,
as a new tool in CI; the move does not need it.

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

### AP ServerTrust's rules, moved unedited

Each of these is in `connect.js` today, with its citation.
Block 23 moves them into `src/connect/` with their bodies and citations as
they are, types added;
the cases before and after hold them, and the review reads them line by line.
No later block edits them:
a block that redraws what they decide (the sheet, the rows)
keeps their texts and tests.
Block 31 adds ServerTrust.D4-B's rule beside them.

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
no block changes Kotlin that decides trust but Block 31,
as ServerTrust designed it.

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
Under D36-B Block 11 is this plan's Block 31,
built after the sheets (Block 25) and the Login section (Block 26),
whose buttons call `storeLogin`, the password's host and `makeProof`.
Its form stands beside them.
Its design, its check value and its attacker's review stay as ServerTrust has
them.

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
So Block 30 prefers the fragment route, where the connect page searches itself.

### Collisions

- **AP UiCleanup's Block 8** (#833, a draft: one level model for headers)
  changes two lines of `connect.js` (`settingsPanel`'s two headings take the
  class `caption`) and one of `connect.html`,
  besides `style.css` and `src/shared/`.
  If it merges first, a merge of `main` into the branch carries the two lines
  into the module by hand.
- **AP ServerTrust's Blocks 13 and 14** (branches,
  waiting for the owner's phone check; 14 is stacked on 13).
  Block 13 changes `probeState`'s signature and its caller `probeServer`:
  `probeState(s, probed, asked)`,
  and a state of `lan` also for an address that is not among those asked but one
  of the box's home addresses the app learned (ServerTrust.D45-A);
  ten lines of `connect.js`.
  Under D38-A Block 13 merges before Blocks 23 to 29,
  and a merge of `main` into the branch carries its ten lines into the module
  by hand, with a case before and after for the new `lan` state.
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
  Block 30 changes `ServerSign.tsx`, `header.js`,
  the `i18n` files and `style.css` too, and so comes after both.
- **The bridge's contract:**
  12 on `main`, unreleased (`docs/app.md:618`, `:937`; `bridge.js:77`);
  the released line is at 7.
  Blocks 23 to 29 add no call and no number.
  Block 30's call, if the owner takes one, and Block 31's calls
  come within 12 while it is unreleased, else with the next number.
- **The "Android app" session (MobileApp)** shares `Bridge.kt`,
  `MainActivity.kt`, `Prober.kt` and the androidTest classes with this plan.
  Under D37-A only `ListTest.kt`'s two writes in place change (Block 24);
  Block 31 changes `Bridge.kt` and `Origins.kt`.
- **The contract's sentence** (`AGENTS.md:787-794`) says `connect.js` clones the
  `<template>`s of `connect.html`,
  and that a plain script writes no copy of an element.
  Block 23 names `src/connect/` where it names `connect.js`;
  Blocks 28 and 29 take the templates out, and Block 29 changes the sentence to
  match.
  The owner sees each change in its pull request.
- **The 0.19 cut**
  (D38-A).

## Implementation Plan

### Rules of every block

- Block 23 moves code only: every function keeps its name, its body and its
  calls in their order, with types, imports and exports added.
  Every function of today's `connect.js` lands in exactly one module.
  A lookup the code takes to be there is asserted,
  so that a missing element throws as it does today;
  no check is added that skips instead.
- Blocks 24 to 29 move drawing only: the logic a part calls stays in its module.
  Where a part keeps what the hand-drawn code rebuilt, the move keeps the old
  rebuild and its moments, and says so (D41-A);
  Block 35 drops them.
  Each block that takes markup out of `connect.html` rewrites, in that block,
  every user of that markup, and says so.
- No change a user sees but in Blocks 30 to 35:
  the same texts and keys, the same ids and classes,
  the bridge's calls in the same order, the same answers to the tests.
  A defect found on the way, a type's finding too, is told to the owner and
  fixed only on the owner's word, in a commit of its own.
- ServerTrust's rules (Analysis, "AP ServerTrust's rules,
  moved unedited") are not edited.
- Line numbers name today's `connect.js`;
  after Block 23 a function is found by its name in `src/connect/`.
- Parts draw on a later tick:
  a test that reads the DOM after a call gets a wait,
  and the block names it.
- Checks, each by its exit code: `make ui`, `make ui-check`, the guard,
  `go test ./internal/server` for the page's ids, and the cases before and
  after.
  Locally only the UI test files the block touches and the `test_connect.py`
  cases of the moved section, in one case (390-en), at `nice -n 10`,
  with `MASSIMO_ENV_FILE=/dev/null`.
  Then the branch is pushed and CI runs by hand on it
  (`gh workflow run ci.yml --ref claude/apppages-v2
  -f only="go ui uitypes android"`):
  the owner's second layer, with the whole UI suite and the emulator's three
  legs.
  No `./gradlew --stop`: it kills every Gradle daemon of the user.
- No changelog fragment where nothing a user sees changes; the commit says so.
- `docs/ui.md` and `docs/app.md` are kept current in each block,
  under their real headings: `docs/app.md` "The connect page" (16),
  "A confirmation on the connect page" (381), "The list's ☰" (494),
  "A server's settings" (517), "A server's row" (545),
  "The calls of the connect page" (755), "How the page uses it" (957);
  `docs/ui.md` "Header" (1247), "How the page is built" (5043),
  "The parts" (5106).
- Code comments cite `AP AppPages v2.1, Block N`;
  those of Blocks 32 to 35 cite `AP AppPages v2.2, Block N`.
- A Sonnet sub-agent builds, an Opus sub-agent reviews from the code alone.
  The owner merges.

### Order

All blocks are built on one branch, `claude/apppages-v2`, off `main`,
one after the other: 23, 24, 25, 26, 27, 28, 29;
then 31, once the owner has confirmed ServerTrust.D4-B and ServerTrust's plan
records the hand-over.
Block 30 is built once ServerTrust's Blocks 13 and 14 are merged:
while 0.19 is not yet cut, from `main` on a branch of its own,
so that it can land in 0.19 (D38-A),
its fragment then in the old `connect.js` and carried into the modules by hand;
else on this branch.
`main` is merged into the branch as UiCleanup's Block 8 and ServerTrust's
blocks land (Collisions).
No pull request is opened before the 0.19 cut, since none may merge before it
(D38-A);
the branch is pushed and checked by manual CI runs.
After the cut each block gets its pull request from a branch at its last
commit, stacked in order (`merge(AppPages/Block-<n>)`); the owner merges.
This revision, v2.0 before it, and the roadmap's pointer
(`docs(roadmap): The app's page in TSX is AP AppPages v2.1`)
ride in Block 23's pull request.

v2.2 adds Blocks 32 to 35.
Blocks 32 and 33 are built at once, outside the branch:
Block 32 on `maint/0.17`, one pull request, merged up line by line into
`maint/0.18` and `main` by the session after the owner's merge;
Block 33 on `main`, one pull request.
This revision rides in Block 32's pull request (the plan's commits go to the
branch its work merges into while a block ships in that line)
and reaches `main` by the upward merge;
Block 33's branch carries its commit too, which drops out once `main` has it.
Block 34 comes after both are on `main`, Block 35 after Block 34,
Blocks 30 and 31 as before.
The branch still opens no pull request before the 0.19 cut (D38-A).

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

### Block 23: `connect.js` is typed modules

D34-D, D37-A.
From `main`; UiCleanup's Block 8 and ServerTrust's Block 13 are carried into
the modules by hand where they merge first (Collisions).

The file moves whole into `src/connect/`, a section a module,
as the file's own `// ---` sections cut it (Analysis, "The page today"),
each about 100 to 400 lines.
Every function keeps its name, its body and its calls in their order (Rules).
Types: a server, a probe, a link, the page's model `conn`,
and the bridge's connect calls, typed from `connectCalls`
(`Origins.kt:82-86`) and `bridge.js`;
`fake_bridge.js` answers as it does.
`serverhead.tsx`, `connection.tsx` and `listmenu.tsx` move into `src/connect/`
too.
As built: `ListTest` reads `back.told` by bare name, so `back` stays on `window`
(D37-A's list); the bundle carries `"use strict"`, as the old file did;
the app's CI gate missed `src/connect*` on `main` (#836).

Commits, in order, each passing the checks:

1. The cases before and after (Analysis), in a test file of their own in
   `tools/ui-test/`, passing against today's `connect.js`.
2. The base: `conn`, `$`, the constants, `back`, `theBridge`, `serverById`,
   `can`, `say` and `takeBack`, and the types.
   The plain rest reads them from `window`; `conn` keeps its name (D37-A).
3. One commit a section, in the file's order: the addresses, the servers,
   a server's settings, the password and what follows it, the page links,
   Back, adding a server, the link, discovery, the server on the phone.
   A moved section is on `window` for the plain rest,
   and calls the plain rest through `src/plain/connect.d.ts`.
4. The start: `connect.js` goes,
   and `connect.html` loads `connect-parts.js` after `i18n.js` and
   `components.js`.
   `src/plain/connect.d.ts` goes with the moved sections' `window` names,
   but for `conn` and the functions the tests call (D37-A).
   The embed (`internal/server/ui.go:44`), `TestUIServed` (`ui_test.go:48`,
   `:54`), `uiScriptsOffPage` (`:210`, `:82`) and `uiPageScripts` (`:237`)
   change;
   `TestUIPage` (`ui_test.go:366-383`) learns the ids `src/connect/` looks up,
   against `connect.html`;
   `opaqueModule` and `keyStretching` are declared in
   `src/plain/components.d.ts`;
   the contract's sentence (`AGENTS.md:787-794`) names `src/connect/` where it
   names `connect.js`.

A commit of its own points the roadmap's item 22 at this plan,
its stale open point replaced by ServerTrust's settlement.
No fragment: nothing a user sees changes.

Docs: `docs/ui.md` ("How the page is built", "The parts"),
`docs/app.md` ("The connect page", "The calls of the connect page",
"How the page uses it").

**Verification:**
the cases before and after at every commit, unchanged;
`make ui-check` (strict `tsc` and Biome over the modules) and the guard;
`TestUIServed`, `TestUIPage`, `TestRegionsKnowNoOtherRegion`,
`go test ./internal/server`;
the manual CI run, with the whole UI suite and the emulator's three legs,
on the block's last commit;
an Opus review of each module against its old lines,
ServerTrust's rules line by line;
no test but the new cases changes.

### Block 24: The page's state is signals

D34-D, D37-A.

`conn`'s data fields become signals in the bundle that owns them since
Block 23, as `shared/data.ts:22-45` adopts `state` on the server's page.
Its element fields (`panel`, `form`, `menu`, `links`) stay plain handles,
not signals.
`conn` keeps its name (D37-A).

- The twelve writes in place (today's `connect.js` 126, 132, 244, 324, 328,
  345, 478, 1879, 2095, 2610, 2611, 2620) and the tests' (`ListTest.kt` 212
  and 243, `test_connect.py` 4033) are made whole.
  `TestStateWrittenWhole` (`ui_test.go:1000`) reads `src/connect/` already,
  and learns `conn`'s fields.
- No drawing moves yet: the functions that draw read the fields as they do now.

`connect.html` and `components.js` lose nothing.

As built: some fields stay plain: `bridge`, `toast` (handles `say` and
`takeBack` write in place), `moveNo` (a `Set`), `linking` and `linkWaits`
(`takeLinks`' loop).
An adopted field's item properties (`s.session`) are a blind spot of
`TestStateWrittenWhole`, so they are written whole by hand.

Docs: `docs/ui.md` ("How the page is built"), `docs/app.md` ("The connect page").
Commit: `refactor(app): The app's page keeps its state in signals`.

**Verification:**
`TestStateWrittenWhole`; the cases before and after;
a check in `test_connect_logic.py` that each adopted field is an accessor;
the manual CI run.

### Block 25: The sheets are parts

D34-D.

Moves: `#fp-dialog`, `#link-dialog` and `#move-dialog` (`connect.html` 176-205)
drawn by parts from signals, their ids kept (`#fp-title`, `#fp-text`,
`#fp-old-row`, `#fp-old`, `#fp-new-label`, `#fp-new-cert`, `#fp-new-ca`,
`#fp-new`, `#fp-compare`, `#fp-cancel`, `#fp-trust`; `#link-title`,
`#link-name`, `#link-addresses`, `#link-text`, `#link-cancel`, `#link-add`;
`#move-title`, `#move-text`, `#move-no`, `#move-yes`).
The drawing of `askTrust` (2250), `askLink` (2370) and `moveSheet` (489),
and the fingerprint helpers `showFingerprint`, `fingerprintCopy`,
`fingerprintName` and `nameFingerprintSheet`.
`askTrust`, `askLink` and `askMove` stay promises in their modules over them,
and every ServerTrust rule beside them stays.
The sheet's fingerprints and Info's `Fingerprint` (`src/connect.tsx` 239-249)
become one part, `shared/fingerprint.tsx`.
As built: the sheets are plain modal `<dialog>`s in `src/connect/sheets.tsx`,
mounted into `#sheets` at init, which throws where it is missing
(`TestUIPage` holds every mount to an id of `connect.html`);
`shared/dialog.tsx`'s `Modal` is not used (it makes `useId` ids and joins the
popup stack, which would change Back's order).
An open sheet does not follow a change of language (the old one did in part,
by `data-i18n`); unreachable, as the page sets its language once at start.
`askMove` is dropped where a sheet is asked (`sheetAsked`) as well as where
`dialog[open]` holds.

Users of the markup rewritten here: `anyOpen` reads `$("fp-dialog").open`,
`$("move-dialog").open` and `$("link-dialog").open` (`connect.js:2111-2113`);
it reads their open state from the sheets' part in this block,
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

### Block 26: The Login section is a part

D35-A.

Moves: the drawing of `fillLogin` (1079-1137) and `showsKeys` (1146-1164).
The section is a part drawn into the panel;
ids and classes kept (`.server-session`, `.server-login-off`,
`.server-login-kept`, `.server-store-login`, `.server-key-show`,
`.server-key-left`).
Its buttons call the plain `signOut`, `turnOff`,
`storeLogin` and `showInProfile`.
`storeLogin`, the password's host (`askHost`), `makeProof`, `signOut`,
`forgetLogin`, `showInProfile` and `probed` (1169) stay in their module.
The panel, until Block 27, is hand-made and mounts the part.
As built: the part draws the section anew as its key changes (session, login,
`login_key`, Store login, down, keys left, sessions left, bind, clock),
where `fillLogin` rebuilt it, and patches in place otherwise (D41-A):
a busy Sign out, Forget login's question and the focus go with the old
rebuild, as before.
The part keeps no empty title on Show in My profile.
The open server gone from `conn.servers` draws nothing until `renderServers`
drops the panel.

Block 31 adds ServerTrust's sign-in form beside these parts (D36-B).
This block builds no sign-in form.

`connect.html` and `components.js` lose nothing.

Tests: `CodesTest`, `KeepTest`, `SessionsTest`,
`HeldTest` and `ListTest` (`.server-login-*`, `.server-key-*`) run unchanged;
`test_connect.py`'s Login and Store login cases need no wait (every test read is
a later task); its two calls of `askPassword` stay (the function stays logic).

Docs: `docs/ui.md`, `docs/app.md` ("A server's settings").
Commit: `refactor(app): The Login section is a part`.

**Verification:**
the Store login cases on CI (Block 5's carried check is the owner's, by phone);
`proofStart` and `proofFinish` are called in the same order with the same
arguments, shown by the unchanged cases;
the clock note and both factors (Block 13) as before.

### Block 27: A server's settings panel and its Info are parts

D34-D.

Moves: the drawing of `settingsPanel` (930-972): its head and sections,
and `showSection`; and Info's drawing: Server (`fillServer`, 1483),
the app link (`fillAppLink`, 1531),
the take-on (`fillTakeOn`) and Certificate (`fillCert`, 1665).
`toggleSettings`, `saveSettings`, `fillFacts`,
`askAppLink` and `takeOn` stay in their module.

- The panel is one part: head, tabs, the Connection form (`connection`),
  the Login part (Block 26) and Info.
  As built: `MassimoParts.settingsPanel` replaces `MassimoParts.connection`
  (`settingspanel.tsx`, `infosection.tsx`); the `display:contents` host and the
  `data-key` attributes are gone.
  The panel is drawn at `fillFacts`' moments (D41-A): `fillFacts` writes
  `conn.drawn` by `drawnWrite()` (`src/connect/drawn.ts`), which has every part
  on the page work out what it draws then, from the data as it stands then;
  `useDrawn` works a part's content out at its first drawing and at those
  moments only.
  Info's boxes are kept by the old `dataset.key`; Server, the link and
  Certificate read the server by its id at the moment (the kept server where it
  is gone), the take-on stays while another server answers, with what is typed
  in it, and Info and the panel keep what the last moment drew where the server
  has left `conn.servers`.
  The head's name, the ✕ label and Info's headings are frozen per panel as
  built.
  `dropResult` stays: the Login line is a plain `<p>` that `showResult` writes,
  and its call moved into the part's cleanup.
  `.server-panel`, `.server-close`, `.server-tab[data-tab]`,
  `.server-section[data-section]`,
  `.server-certificate` and `.cert-ca` are kept.
- Info's facts stay the shared `KvList`;
  `fillAppLink`'s ServerTrust citation (its Block 10, contract 12) moves with it.
- `saveSettings` takes the Connection form's draft through the handle, as today.

Tests changed here: `test_connect.py`'s five calls of `showSection`,
which wait for `section_shown` as the part hides and shows the sections a
microtask later;
its reads of `conn.panel` (2123-2299) are as they were.
`toggleSettings` stays logic; its seven calls are not touched.

`components.js` loses nothing here: `dropResult` keeps its caller (D11-A).

Docs: `docs/ui.md`, `docs/app.md` ("A server's settings").
Commit: `refactor(app): A server's settings panel and its Info are parts`.

**Verification:**
`ServerCaTest`'s five on CI; the certificate section for a server with a CA,
one without and one that changed;
the settings' unsaved-changes question with "Stay" focused (D14-A).

### Block 28: The list is a part

D34-D.

Moves: the drawing of the list: `serverRow` (567), `fillRow` (640),
`renderServers`' drawing (680) and the badges, from the signals.
The list is a part mounted into an emptied `#server-list` (`#servers-body`
already holds `#server-list` and `#servers-empty`, `connect.html` 110-113),
drawn by `drawList` synchronously with `render()` where `renderServers` drew,
from what it worked out of servers and probes then (D41-A: no signal of the
data).
As built: a row is kept by its server's id and made anew where there is none,
placed in the order of the names by the old steps (a row's focus is lost where
the old moved it and nowhere else);
`drawList` takes the rows that went out of the list before it renders, in the
page's order, as `renderServers` did, so that the focus goes on from the same
neighbours; `serverRow`'s actions are `rowActions`, `fillRow`'s head state is
`rowState`, its settings step is `settle`.
The row's head is `MassimoParts.serverHead`, made with the row and destroyed
with it.
`.server-row[data-id]`, `.server-open`, `.session-badge`,
`#server-list` and `#servers-empty` are kept.

`<template id="tpl-server">` (227-231) goes from `connect.html`,
and `serverRow`'s `fromTemplate` with it.
`openServer`, `rowMenuState`, `signOutAll`, `forgetAll`,
`askRemove` and `removeServer` stay in their module, with ServerTrust's rules beside them,
so `hideToast` keeps its callers.

Tests changed here: none; `test_connect.py`'s calls of `renderServers` (4) and
`renderMenu` (2) need no wait, as the list draws in their own task.
`EmulatorTest.kt`'s `LIST_READY` reads the same selectors and waits as before.

Docs: `docs/ui.md`, `docs/app.md` ("A server's row").
Commit: `refactor(app): The list of servers is a part`.

**Verification:**
`ListTest`'s ten and `TapTest`'s eight on CI; the ⋯'s items as v1.4's Blocks 12,
20 and 21 have them; Forget all, Sign out of all and Remove still ask first;
the row's frame (Block 21) as it was, by a screenshot at 390 px in the UI case.

### Block 29: The cards are parts

D34-D.

Moves: the Add form (`#add-form`, `#add-address`, `#add-warn`, `#add-msg`,
the submit), the found list (`#found-list`, `#found-state`, `#search-btn`,
`foundRow` and `renderFound`), App settings (`#app-card`, `#app-appearance`,
`#app-msg`) and the server on the phone (`#core-card`, `#core-status`,
`#core-stop`, `#core-start`, `renderCore`).
`<template id="tpl-found">` (234-236) goes.
As built: the Add card (the found list and the Add form), App settings and the
server on the phone (`#add`, `#app-card`, `#core-card`) are drawn into emptied
sections by `mountCards` at the page's start, each asserted present and empty.
The Add form and App settings are drawn once and their elements are the
page's for as long as it lives; the Add card is drawn again at each
`renderFound` and `renderCore` at each of theirs, in the same task, from what
they are given then (D41-A);
`coreDo` and `initCore` stay in `core.ts`, `found.ts` keeps `search`, `onFound`
and `plainState`.
The found list is kept as the old one drew it, defect included (D43-A):
rows taken by address as the old `Map` took them from the DOM's children,
new rows last and none moved;
while two found servers share an address, each drawing leaves one more row
behind (a search draws twice), which shows the last name drawn into it while
its Add adds the server it was made for;
a row's Add adds the server as found when the row was made.
The logic (`addServer`, `addAddress`, `search`, `onFound`, `saveNew`, `initApp`,
`saveAppearance`, `coreDo`, `initCore`) stays in its modules and calls the parts.

Users of the markup rewritten here: `init`'s wiring of `#add-form`,
`#add-address` and `#search-btn` (2772-2778) and `showPage`'s `#add-msg` (1966)
move into the parts.
`#probe-btn` stays in the skeleton, its wiring as it is; 15 UI tests read it.

`components.js` loses the builders left without a caller (D11-A):
`setOff` (last caller `renderCore` 2673-2674),
`fromTemplate` (last callers `serverRow` and `foundRow`),
and others as checked then, never from the survey alone;
`setOff` and `dropResult` keep their callers.

The contract's sentence on the page cloning the templates
(`AGENTS.md:787-794`) changes to match; the owner sees it in the pull request.
`docs/ui.md` and `docs/app.md` describe how the app's page is built.

Tests changed here: none; `test_connect.py`'s calls of `showPage` need no wait,
as `showPage`, `renderFound` and `renderCore` draw in their own task;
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

### Block 30: The server's warning that it cannot be reached gets ServerTrust's buttons

ServerTrust.D44-A, D39-A.
After ServerTrust's Blocks 13 and 14 are both merged (Order):
both change `ServerSign.tsx`, `header.js`, the six `i18n/*.json`,
`style.css` and `src/index.ts`.

On the server's page (`src/header/ServerSign.tsx`,
the pile while the server is down):

- the retry is the pile's "Refresh now", as it is (D39-A);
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

### Block 31: The password confirms the server at the first sign-in

D36-B: AP ServerTrust's Block 11, under ServerTrust.D4-B and
ServerTrust.D16-A, its design as that plan has it.
After Blocks 25 and 26 (Order),
once the owner has confirmed ServerTrust.D4-B and ServerTrust's plan records
the hand-over.

From ServerTrust's plan, as it stands:

- The server gives a check value keyed from the OPAQUE session key over
  the node id and the CA key (`internal/store/opaque.go`), in an exchange
  that opens no session and returns nothing else.
- The app's own page has the sign-in form;
  with a right check value the app pins the CA without a trust question,
  and signs in over the pinned connection.
- `docs/app.md`, `docs/api-v1.md`.

Here (Analysis, "ServerTrust's two hand-overs"):
the form is a part beside the sheets and the Login section, in `src/connect/`,
on the shared `shared/passwordask.tsx`, `shared/second.tsx` and
`shared/factor.tsx`; `makeProof` runs the OPAQUE client as it does.
New: a bridge call that returns the check value and one that signs in over the
pinned connection (`connectCalls`, `Origins.kt:82-86`; `Bridge.kt`),
and the server's exchange.

Its first step writes the design out from ServerTrust's plan and analysis:
the exchange, the calls, the store's key and what a user sees;
an Opus attacker's review reads it before any code, as ServerTrust.D16-A asks.
Any call, field or text beyond ServerTrust's design is put to the owner
before it is built.
A user sees the first sign-in on the app's own page: a changelog fragment.
New calls come within contract 12 while it is unreleased,
else with the next number.

Docs: `docs/app.md`, `docs/api-v1.md`.
Commit: `feat(app): The password confirms the server at the first sign-in`.

**Verification:**
a test that a server with another CA and the same password record fails the
check; that a relay which changes the CA fails it,
and has read no session token and nothing that opens one;
the emulator on CI; the owner's phone check.

### Block 32: A save, the found list and Sign out are fixed on the old lines

D42-A, D43-A, D44-A.
On `maint/0.17`, one pull request, merged up line by line into `maint/0.18` and
`main` by the session after the owner's merge (the lowest-line rule, `AGENTS.md`).
The faults are in `connect.js` on all three lines.
Three commits of their own, each with a fragment in `CHANGELOG.d/0.17/Fixed/`:

1. D42-A: a save closes its server's panel only while that panel is the open
   one (0.17: the `conn.open = null; conn.panel = null` after the await;
   0.18 and `main`: the `settingsClosed()` there).
   Test: a slow save, another server's panel opened meanwhile stays open.
2. D43-A: the found list holds one entry an address and one a server:
   what is heard replaces the entry with its node or its address,
   and an entry left at that address by an older announcement goes;
   rows are matched by address;
   a row's Add takes the entry the list holds at the tap (name and node).
   Tests: a name heard again is the one Add sends;
   two servers heard at one address leave one row through several drawings,
   and its Add adds the server it shows.
3. D44-A: a server's sign-out runs once at a time:
   a second one while it runs is not started
   (the ⋯ menu's too, on lines that have it),
   and a Sign out drawn while it runs is drawn busy.
   Test: a slow sign-out, a redraw in between,
   a second tap does not call the bridge.

This revision rides in this pull request.
Code comments cite `AP AppPages v2.2, Block 32`.

**Verification:**
the three tests fail before their commit and pass after;
`test_connect.py` in one case; CI on the pull request into `maint/0.17`.

### Block 33: Two sheets asked at once wait their turn, and the open one shows them

D40-D.
On `main`, one pull request (the link sheet is `main`'s alone).
Two commits:

1. No visible change: the pile's two frames become a shared part
   that `PileFront` (`src/shared/pilefront.tsx`) draws with its markup
   unchanged.
2. The fix: the three sheets' asks are queued, one open at a time;
   the move sheet keeps its rule of not being asked while another is;
   Back answers the open one as its Cancel does, and the next opens.
   Behind the open sheet, the frames for the ones waiting, two at most;
   a line in the sheet saying how many wait,
   in all six languages (de en fr it nl pl);
   one pulse of the frames as one joins, none where motion is reduced.
   Fragment in `CHANGELOG.d/0.19/Fixed/`.

Its branch carries this revision's commit too, which drops out once `main` has
it.
Code comments cite `AP AppPages v2.2, Block 33`.

**Verification:**
a second ask while a sheet is open waits and opens after the first is answered,
with both flows settled; Back answers the open one and the next opens;
frames and line show with one and two waiting and not with none;
no pulse under reduced motion; the pile's markup unchanged by commit 1.

### Block 34: The branch carries Blocks 32 and 33

D40-D, D42-A, D43-A, D44-A.
On `claude/apppages-v2`, once Blocks 32 and 33 are on `main`:
a merge of `main`, and the four fixes carried by hand into the modules that
hold that code now (settings, the found list, Sign out, the sheets);
the found list's copied defect (Block 29) is removed with it.
The cases (`tools/ui-test/test_connect_logic.py`) and the comparison against
`main`'s `connect.js` rerun; a manual CI run.
Code comments cite `AP AppPages v2.2, Block 34`.

### Block 35: The parts follow the data

D41-A.
On the branch, after Block 34: one commit drops the copying of the old drawing:
the keys over what the old code compared, `conn.drawn` and `useDrawn`,
and the synchronous renders; the parts follow the data's signals.
Fragment for the next line's changelog: an open question stays open and the
focus stays put through a redraw.
Tests for what a user sees.
Code comments cite `AP AppPages v2.2, Block 35`.

### Before the retirement

The plan does not retire until each of these is settled.

- The owner's phone checks carried from v1.4: Block 5's; Blocks 6 and 13 again;
  Blocks 15 to 22 from the nightly app.
- F6's retry.
- The phone round after Block 35, and the phone checks of Blocks 30 and 31.
- AP ServerTrust's plan records Block 11's hand-over (D36-B).
- The roadmap's item 22 removed.
- The analyses of 2026-12-11 kept or removed at the retirement.

## Proposed commit messages

- The plan: `chore(aps): +AppPages v2.0, the app's page in TSX`,
  `chore(aps): +AppPages v2.1, connect.js as typed modules first`,
  riding in Block 23's pull request with
  `docs(roadmap): The app's page in TSX is AP AppPages v2.1`;
  `chore(aps): +AppPages v2.2, the old faults fixed on the old lines` rides in
  Block 32's.
- Block 23: `test(ui): The app page's logic has cases to hold it through its move`,
  `refactor(app): The app page's <section> is a typed module` a section,
  and `refactor(app): The app's page is typed modules, connect.js removed`.
- Block 24: `refactor(app): The app's page keeps its state in signals`.
- Block 25: `refactor(app): The fingerprint, link and move sheets are parts`.
- Block 26: `refactor(app): The Login section is a part`.
- Block 27: `refactor(app): A server's settings panel and its Info are parts`.
- Block 28: `refactor(app): The list of servers is a part`.
- Block 29: `refactor(app): The cards of the app's page are parts`.
- Block 30: `feat(ui): The warning that the server cannot be reached offers the way back`.
- Block 31: `feat(app): The password confirms the server at the first sign-in`.
- Block 32: `fix(app): A save closes only the panel it was made for`,
  `fix(app): The found list holds one entry an address and one a server`,
  `fix(app): A server's sign-out runs once at a time`.
- Block 33: `refactor(ui): The pile's frames are a shared part` and
  `fix(app): Two sheets asked at once wait their turn, and the open one shows them`.
- Block 34: `merge(AppPages/Block-34): The fixes of the old lines are in the modules`.
- Block 35: `refactor(app): The parts follow the data, as the data changes`.
- Pull request titles: `merge(AppPages/Block-<n>): <headline>`.

## Change History

- v2.2 (2026-12-21): by `PLAN++`.
  D40-D (new option), D41-A, D42-A and D43-A taken; D44-A asked and taken.
  New: Blocks 32 to 35: the old faults of a save, the found list and Sign out
  fixed on `maint/0.17` (Block 32), two sheets asked at once on `main`
  (Block 33), the branch carries both (Block 34), and the parts follow the data
  after the move (Block 35).
  Rule added: where a part keeps what the hand-drawn code rebuilt, the move
  keeps the old rebuild and says so.
  Folded in from building Blocks 23 to 29: the cases' real size and the
  quirks they record, the fields left plain, the sheets as plain modal
  dialogs, the panel's moments (`conn.drawn`, `useDrawn`), the list's and
  cards' drawing as built, and the waits that were not needed.
  Next decision: D45.
- v2.1 (2026-12-20): by `PLAN++`.
  D34-D, a new option the owner asked about, taken:
  `connect.js` moves whole into typed modules first (Block 23),
  with cases run before and after;
  D35-A, D37-A, D38-A and D39-A taken as recommended;
  D36-B taken, weighed again under D34-D as the owner asked.
  Block 23 is the move; v2.0's Blocks 23 to 28 are Blocks 24 to 29,
  its Block 29 is Block 30; Block 31 is AP ServerTrust's Block 11.
  Built on one branch off `main` and checked by manual CI runs,
  the pull requests after the 0.19 cut.
  Not reviewed again before its run; each block is reviewed on Opus.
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
