# AP PageLeftovers v1.10: small faults of the page

## TL;DR

The web page's small faults that retired plans left open are fixed,
each with the test that shows it.

- certificate reading: old session's answer → ignored by the next one
- log's **Older**: stale scroll position → place measured at the answer
- failed hiding of the sign-ins' notice: line stays → taken back
- settings change during the settings' read: overwritten → kept
- tooltip: vanishes under the mouse → can be hovered
- unread switch: silent → line said; read even where the list fails
- leftovers: a declaration, a comment, `hideToast()`, a field's place
- personal page's title on a phone: cut beside **Forget key** → whole
- colour scheme waiting behind the settings' save: a read of the settings
  writes over it → kept
- save between a sign-in and the read of who it is: can go under the new
  user → nothing is saved until the page has read who signed in
- request sent again after another sign-in, under the newer one → keeps
  the token it was first sent with, else not sent
- a late `/me` answer paired with a newer token → not taken, read again
- Blocks 1 to 6 and 8 to 11 on `maint/0.19` → `maint/0.20` → `main`;
  Block 7 on `main`
- browser too old: the warning names what is missing → says what will not
  work; Chromium 105 stated as the oldest supported,
  which a run confirmed
- the apps' connect page below Chromium 105 stays blank under the warning
  (D16-A, no fallback)
- Block 12 on `maint/0.20` → `main`

### Blocks

1. The certificate's reading keeps to its session
2. Older keeps the view where it is
3. A hiding that works takes the failed one's line back
4. A change made while the settings are read is kept
5. A tooltip stays while the mouse is on it
6. A settings read that fails is said
7. Leftovers of the page
8. The personal page's title is not cut
9. A scheme waiting behind the settings' save is kept
10. No preference is saved before the page has read who signed in
11. A request keeps its sign-in, and who is in is taken with its token
12. The warning says what will not work, and the oldest browser is stated

## Discussion

In this plan `ui/` is `internal/server/ui/`.

- **D1-B.** The lines (the owner, 2026-12-25, PLAN++:
  "adapt to maint/0.19, maint/0.20 and main").
  A fix lands on the lowest of `maint/0.19`, `maint/0.20` and `main`
  that has the fault, and is merged upward.
  - B (taken): Blocks 1 to 6 on `maint/0.19`;
    Block 7's tidy-ups, which mend nothing, on `main`.
  - A (not taken, replaced): Blocks 1 to 5 on `maint/0.19`,
    Blocks 6 and 7 on `main`:
    0.19 and 0.20 would keep Block 6's fault.

  None of the faults is a security fix.
  Block 4's fault can lose one settings change, no other data:
  the change must fall within the one request that reads the settings,
  and the user sees the setting go back.
  0.17 and 0.18 are left out, as decided, though they have it too.
- **D2-A.** A settings read that fails says a message line,
  and the settings are read where the card's list read fails too
  (the owner, 2026-12-25).
- **D3-A.** A sign-in through a provider after a `401`,
  while drafts are kept, stays a documented known gap of `docs/ui.md`
  (the owner, 2026-12-25).
- **D4-A.** Older measures the log's scroll position
  when its answer is drawn, not before it asks
  (the owner, 2026-12-25, PLAN++).
  - A (taken): a tap on **Older** during a read on is never lost,
    and no state is added.
  - B (not taken): Older waits for the read on and runs after it:
    more state, and the button answers later.
  - C (not taken): the button is disabled while a read on runs:
    under **All Cubes** it would flicker at every poll.
- **D5-A.** While the settings are read, their pushes wait,
  and what was changed meanwhile is laid over the answer
  (the owner, 2026-12-25, PLAN++).
  - A (taken): the change is kept and then sent.
  - B (not taken): the controls of **My settings** are disabled
    until the answer: every page load would show them dead for a moment.
  - C (not taken): the answer is judged as a change held at a sign-in is:
    a change made a second ago could be dropped as "superseded".
- **D6-D.** A press on a tooltip shown by hover
  (the owner, 2026-12-25, PLAN++).
  - D (taken): the press presses nothing and takes the tip away,
    so a second press reaches the control under it.
    Cost: one wasted press.
  - A (not taken): the tip stays after the press.
    Cost: a control under it cannot be pressed
    until the mouse leaves the tip or Escape.
  - B (not taken): the tip stays click-through, as today,
    and is kept while the mouse is over it.
    Cost: a press on it presses a control that the user cannot see.
  - C (not taken): the tip goes after a short delay.
    Cost: a slow hand loses it.
- **D7-A.** The line of a failed settings read is the card's own result line,
  under **Users** and under **Integrations**
  (the owner, 2026-12-25, PLAN++).
  - A (taken): it stands beside the switches that it explains,
    as the **Maintenance** card does.
  - B (not taken): the page's message line at the top:
    far from the switches.
- **D8-A.** `hideToast()` is deleted on `main` only
  (the owner, 2026-12-25, PLAN++).
  - A (taken): it has no caller, and removing it fixes nothing in a release.
  - B (not taken): deleted on `maint/0.19` and merged up:
    a change of a released line for no user.
- **D9-B.** Block 6's line, as 0.19 has its fault too
  (the coordinating session, 2026-12-25, under the owner's rule:
  "decide on where to land each fix").
  - B (taken): `maint/0.19`, merged upward:
    the lowest line with the fault (D1-B).
  - A (not taken): `maint/0.20`, merged into `main`:
    one merge less, but 0.19 keeps switches that stay disabled
    without saying why.
- **D10-A.** The personal page's cut title, found by AP TestLeftovers
  and put to the owner as TestLeftovers.D12
  (the owner, 2026-12-25).
  - A (taken): a new block of this plan, Block 8, on the lowest of
    `maint/0.19`, `maint/0.20` and `main` that shows the fault,
    AP TestLeftovers' Block 5 landing after it.
  - B (not taken): that block lands the headings walk with this case
    under Known gaps of `docs/ui.md`, and the fix goes on the roadmap.
  - C (not taken): the long-heading check is dropped from that block.
- **D11-B.** A read of the preferences that begins between the two saves
  (`PUT`s) of one push loses a change of a colour scheme without a word
  (the owner, 2026-12-26, asked as "PageLeftovers.D11").
  It takes a slow first save, the `401` of another request
  that opens the sign-in card, and the same user's sign-in,
  whose `afterLogin` starts a read.
  - B (taken): it is closed, each setting being taken
    only just before its own save (Block 9).
    Cost, told to the owner: where the settings' save meets a `401`,
    a scheme that still waits is then held by the card
    and sent at the sign-in, instead of being said not saved;
    a documented behaviour of the card and its tests change.
  - A (not taken): left, and named in the plan:
    it was so on `maint/0.19` before.
- **D12-D.** The personal page's row below 360 px
  (German, signed in by an API key),
  where after Block 8's title fix the ☰ **Sections** button
  was pushed partly out of the window,
  which cannot be scrolled to it
  (the owner, 2026-12-26, asked as "PageLeftovers.D12").
  - D (taken): below 360 px the button drops its icon and some padding,
    so that the title, the button's words and ☰ stay whole on one row.
    Built in Block 8, merged as #991.
  - A (withdrawn by the coordinating session once the review showed
    that ☰ cannot be reached): accept the row as first built.
  - B (not taken): below 360 px the title is cut as before.
  - C (not taken): below 360 px the button on a row of its own.
- **D13-D.** A save that goes out under a sign-in
  whose user the page has not read
  (the owner, 2026-12-26, asked as "PageLeftovers.D13";
  the analysis "EVAL PrefsSync: a redesign of the preferences sync?").
  D taken by the owner, 2026-12-26.
  - D (taken): one rule at the send, asked by every path that sends
    (Block 10).
  - A (not taken): leave it, named in the plan.
  - B (not taken): the sign-in card drops what it held when it is closed
    after a sign-in: it guards one way only.
  - C (not taken): the sync is redesigned from scratch, on `main` only:
    it rewrites settled code, and leaves 0.19 and 0.20 with the fault.
  - E (not taken): a check at the server alone:
    it adds to the API on a maintenance line.
- **D14-A.** Two faults older than Block 10, which its "What stays" named:
  a request sent again reads the page's token anew,
  and `takeMe` notes the token held when `/me` answers,
  not the one the read was sent with
  (the owner, 2026-12-26, asked as "PageLeftovers.D14").
  A taken by the owner, 2026-12-26.
  - A (taken): a new Block 11 closes both.
  - B (not taken): both are left, named in the plan.
  - C (not taken): a Block 11 for the retries only.
- **D15-A.** The oldest browser the pages work in
  (the owner, 2026-12-31, asked as
  "Which do you take for PageLeftovers.D15, pages below Chromium 105?":
  "A: and add to the warning for each missing function WHAT will not work").
  A taken by the owner, 2026-12-31.
  - A (taken): Chromium 105 is recorded as the oldest supported,
    once a run of it confirms that;
    there is no fallback code,
    and the warning says plainly, for each missing need,
    what will not work, and without `dialog:modal`
    what of the page that is (Block 12).
  - B (not taken): a fallback for the selector `dialog:modal` at its sites:
    the pages would work from about Chromium 97;
    below it the password sign-in still fails
    (from the browsers' documentation, not run).
  - C (not taken): A and B.
  - D (not taken): record only, and leave LeftOpen's UI-13 open.

  The condition is met (2026-12-31):
  Chromium 105.0.5195 showed no warning and worked as the control
  (Analysis, "The oldest browser").
- **D16-A.** The apps' connect page below Chromium 105,
  which draws nothing there but the logo and the warning
  (the owner, 2026-12-31, asked as
  "Which do you take for PageLeftovers.D16,
  the app's connect page below Chromium 105?":
  "A: no fallback").
  A taken by the owner, 2026-12-31.
  - A (taken): no fallback, the warning says that the page does not load:
    D15-A already takes no fallback for these versions,
    and the warning is true.
  - B (not taken): a fallback for the selector `dialog:modal`
    on the connect page only:
    the list of servers would draw in an older WebView;
    it is code and a test for versions that are not supported,
    and nothing of it was run.

### Not in this plan

- The provider sign-in while drafts are kept (D3-A).
- The notification rules changed while the settings are read
  (**Notifications**, not **My settings**):
  they are written over only where a sign-in held changes of them.
- A settings push that was already sent before the settings' read began.
- Two overlapping `PUT`s of one preference, the older arriving last:
  the server keeps the older value.
  A possible later block: one push at a time.
- Another tab of the same browser that reads the settings while this
  tab's change still waits.
- The newer of two reads fails and the older succeeds:
  the older takes nothing, so the settings are not read.
- A read fails, and a push then meets a `401`: the page says the change
  was not saved, and the next sign-in still sends it.
- A tooltip shown by the keyboard's focus or a held finger:
  no pointer is involved.

## Analysis

The line numbers are those of `maint/0.19`.
The source files named here are the same on `maint/0.19`, `maint/0.20`
and `main`, but for `ui/components.js`, `ui/style.css` and `docs/ui.md`,
so 0.20 and `main` have every fault below that 0.19 has.
All items were read in the code; none was tried in a browser.

### Collisions with open plans

- The plans in `GUIDELINES/wip/` on `maint/0.19`, `maint/0.20` and `main`
  were searched for the files and functions below:
  no open block does this work.
  `feat/0.21` changes only `ui/src/api.d.ts` under `ui/`, the UI tests
  and `docs/ui.md` against its merge base with `main`.
  Nothing merged since v1.0 does a block's work.
- **AP DocLeftovers** edits other sentences of `docs/ui.md`,
  its "Known gaps" among them.
- **AP Dropdowns** (one floating box) says that the tooltip is no box
  of its popup stack, and changes neither `ui/src/shared/tooltip.tsx`
  nor `.tooltip`.
  Block 5 keeps that: the tip stays outside the stack.
  One point touches it: a click on the tip must not reach the popup's
  click-outside handler (`ui/src/shared/popup.ts:399-401`),
  which would close an open menu.
- **AP HomePage**: its Block 1 is merged into `maint/0.17` (#932)
  and not yet into the lines above.
  It changes `ui/app.js`, `ui/rooms.js`, parts under `ui/src/rooms/`
  (`Devices.tsx` among them) and `docs/ui.md`;
  it changes neither `loadOlder`, `ui/components.js` nor `ui/style.css`.
  When it has been merged upward, line numbers in `Devices.tsx`
  and `docs/ui.md` move, and `VirtualSettings` takes its Cube's serial.
  Its later blocks change `ui/style.css`, `rooms/Devices.tsx`
  and, in its Block 8, `loadOlder`:
  whichever lands second keeps Block 2's measure at the draw.

### The certificate's reading

- Today: `certRead` (`ui/src/sysinfo/store.ts:137`) sets `cert.reading`
  and clears it in `finally` without asking whose session it is.
  A sign-out clears it (`forgetSysinfo`, line 268).
- Fault: a reading from before the sign-out answers after the next user's
  reading has begun and clears the flag.
  An event's read then finds no reading and starts the readings anew:
  one extra request beside the one on its way.
- Fix: take `session()` before, clear only where `stillSession`.
- Lines: `maint/0.19`, `maint/0.20` and `main`.

### Older

- Today: `loadOlder` (`ui/src/log/store.ts:444`) holds back while a load
  runs, not while a read on (`logState.polling`) runs.
  It saves `box.scrollTop` before it asks (line 456)
  and puts it back after the draw (line 482).
- Fault: a read on already on its way adds lines on top meanwhile,
  and keeps the view's place (`addLogLines`).
  Older then puts the old number back, and the view jumps.
- Fix: read `scrollTop` just before Older draws.
  The older lines come in below, so the current number is the right one.
  A tap is never held back.
- Must not break: the box sticking to the top (`logState.stick`),
  `test_log_older`, and the resync that waits for Older
  (`test_a_resync_waits_for_older`).
  A read on cannot start while Older runs: `pollLog` and `serverEvent`
  both ask `logState.loading`.

### The hiding of the failed sign-ins

- Today: `hideAttempts` and `dismissReset`
  (`ui/src/signin/failed.ts:170` and `:235`) call `showMessage` on a failed
  save and drop what it returns.
- Fault: a later hiding that works leaves "could not be hidden" standing.
- Fix: keep the returned function and call it at the next save
  of the same preference that works,
  as `pushPreferences` of `ui/login.js` does.
  `showMessage`'s function takes back its own message only.

### A change while the settings are read

- Today: `loadPreferences` (`ui/login.js:1123`) marks the changes whose push
  waits (`pending`, line 1126) before it asks for the preferences (line 1138).
- Fault: a change made while the request is out is not in that mark.
  The answer is written over it (`storeUserSetting`, `takeSchemes`),
  and the push that follows sends the server's value back.
  The push can also go out while the read is on its way,
  and the older answer then writes over the browser.
  The page is shown from `/me` on, so **My settings** can be used.
- What is there already, and stays:
  the commit "fix(ui): A change held at the sign-in gives way to a newer
  value and to 12 hours, and the page says so" judges what a sign-in held
  and what waited before the read (`judgeHeld`).
- Fix: note the names changed while a read is out (`noteMade` tells each),
  let a push wait until no read is out,
  and lay the noted values over the server's once it has answered.
- A read that meets a `401` is sent again after the sign-in
  (`api`, `ui/app.js:806-828`), in the same session,
  while `afterLogin` starts a second one (`ui/login.js:900`).
  What the card holds (`holdPushes`, line 453) is judged by that second read,
  by age and by the server's value (`judgeHeld`),
  so it must not also be laid over;
  and only the newest read may take its answer.
- A name changed before a read and again during it is in the read's mark:
  judged as well, it would be listed as not saved while the newer value
  is sent, and get the first change's time (`madeAt`, lines 1156 and 1176).
- Not covered: a setting kept for this device only is never written over.

### The tooltip

- Today: `mouseMoved` (`ui/src/shared/tooltip.tsx:172`) takes a hover's tip
  away as soon as the mouse is on something with no `data-tip`,
  the tip included, and the tip has `pointer-events: none`
  (`ui/style.css:286`, the rule `.bubble, .tooltip`).
- Fault: WCAG 1.4.13 asks that content shown on hover can be hovered.
- Fix: the hover tip takes the pointer, and it stays while the mouse is
  on it or in the gap between it and its button.
- Must not break: the tip of a focus or a held finger; Escape; a press
  elsewhere; a scroll; the copy's bubble, which shares the style rule;
  the connect page, which mounts the same tooltip.
  `test_tooltip.py` asserts `pointer-events: none` today (line 167)
  and changes with the block.

### A settings read that fails

- Today:
  `loadPasswordLogin` (`ui/src/admin/sendUsers.ts:235`) and
  `loadRequestsSwitch` (`ui/src/integrations/store.ts:231`) swallow
  a failed read.
  Each runs after its card's list read (`ui/src/admin/index.tsx:55-61`,
  `ui/src/integrations/index.tsx:32-34`), so a failing list skips it.
  The switches are disabled until read, which is safe.
- Lines: `maint/0.19`, `maint/0.20` and `main`.
- Fault: **Accept passwords sent to the server**,
  **Eye button on password fields**, the reset-settle switch,
  the key idle field and **Integrations may ask to be registered**
  stay dead, and the page does not say why.
- Fix: both functions throw, the card says the line
  (`maint.cannotAsk`, a text that exists in all six languages),
  and the read runs whether or not the list was read.
  Where the list failed too, the list's line stays.
- The **Maintenance** card does this already for its own settings.

### The personal page's title

Found by AP TestLeftovers' headings walk (its Block 5, on `main`,
`test_long_headings_fit_at_390` of `tools/ui-test/test_headings.py`):
on the personal page in German at 390 px, signed in by an API key,
**Persönliche Einstellungen** is cut in both words:
the title's column is 92 px wide and the title needs 137 px.
French and Polish were clean.
A user's session, whose button says the shorter **Abmelden**,
was not checked.

By reading (no UI run):
`ui/src/chrome/Bar.tsx` draws the row `.page-bar`, a flex row that does not
wrap, with `.page-title` (the `h2` and `#me-line`), the button
`#logout-btn` and the sections menu.
`ui/style.css` lets `.page-title` shrink to nothing (`min-width: 0`),
keeps the button at its full width (`flex: none`), and gives every
`.page-bar h2` `overflow: hidden` and `text-overflow: ellipsis`;
on the personal page the title may wrap (`white-space: normal`),
but a word wider than its column is then cut.
The markup, these styles and the two German texts are the same on
`maint/0.19`, `maint/0.20` and `main`,
so the lowest line with the fault is `maint/0.19` (D1-B);
there the fault is read, not seen.

### The leftovers

- `serverSkew` is defined in `ui/header.js:58` and declared in
  `ui/src/plain/app.d.ts:111`, the file of `app.js`'s globals.
  `ui/src/plain/header.d.ts` is where it belongs.
- `ui/src/prefs/Appearance.tsx:103` and `:107` give two previews the ids
  `icon-window-preview` and `icon-radio-preview`,
  which a UI test reads through a composed name
  (`tools/ui-test/test_icon_choice.py`), as it reads
  `icon-factor-preview`: all three stay.
- The header of `ui/src/leaving/index.tsx` (lines 14 to 17) says that
  the page's chrome is plain. The chrome is parts now;
  `docs/ui.md` says "it is no part of the page's chrome".
- `hideToast` (`ui/components.js:255`) has no caller on `maint/0.19`,
  `maint/0.20` or `main` but the tests (D8-A).
- The virtual WT's address field (`ui/src/rooms/Devices.tsx:279`,
  `wide={false}`) was reported as indented under its label
  and a few pixels past the row's edge.
  Not verified: the field styles changed since the report.
  A non-wide control that wraps goes to the right of its line
  (`ui/style.css:2336`, `margin-left: auto`).

### A scheme behind the settings' save

The lines are those of `ui/login.js` on `maint/0.19` with Blocks 1 to 8.

- Today: `pushPreferences` (line 1130) waits for the reads under way
  (`prefsReads`, line 1083), then `takeScheduled` (line 1070)
  takes `ui` and `schemes` in one turn and sends them one after the other.
- Fault: while the first `PUT` is out, the second preference is neither
  scheduled nor noted.
  A read begun then (`loadPreferences`, line 1189) marks as waiting
  only what `prefsSync.keys` still holds (line 1192),
  so it writes the server's schemes over the browser's,
  and `preferenceBody("schemes")`, built after the first `PUT`,
  sends the server's own back: the change is gone, without a word.
  `holdPushes` (line 458) finds nothing to hold either,
  and `flushPreferences` (line 1155), a page hidden or left,
  returns at once, since no timer runs:
  the scheme stays in the browser only.
- The path to it: the first `PUT` is slow, another request's `401`
  opens the sign-in card, the same user signs in,
  and `afterLogin` starts a read.
  The same loss takes a Log out during the first `PUT`,
  and a page closed during it.
- Lines: `maint/0.19`, `maint/0.20` and `main`.

### The oldest browser

Added with v1.8; unlike the rest of this section, it was tried in browsers,
with the pages of `main` as of 2026-12-30:
the headless run on 2026-12-30 and 31,
the owner's observation on 2026-12-31.

- The owner, IceCat 115.24.0 on Windows (built on Firefox ESR 115;
  the site had to be allowed in its LibreJS add-on first),
  against a `main` build of the server with no Cube connected:
  the warning shows and names `:has()`; after **Close**, sign-in works;
  no rooms were seen, since no Cube was connected.
- A headless run against a fake Cube, widths 1100 and 390, English only,
  Chromium 161 (control), 104.0.5112 and 91.0.4472:
  - 161: no warning, everything tried works.
  - 104: the warning names `:has()` and `dialog:modal`.
    Password sign-in, room tiles, a setpoint change and the week dialog
    (focus kept inside, page behind blocked) work.
    Choosing a page from the menu ☰ stays on **Rooms**;
    the menus (**More**, a device's ⋯, ☰) open
    but close neither by Escape nor by a click outside;
    the dialog that asks the password again never opens (**Save** spins);
    a toast is hidden under an open dialog;
    the **Copy** button's bubble does not show;
    the header shows behind the sign-in card (`:has()` missing).
    Pages do show when their address is typed.
  - 91: the warning names `Array.at`, `:has()` and `dialog:modal`.
    As 104, except: the password sign-in fails
    ("WebAssembly.compile(): Wasm code generation disallowed by embedder":
    the browser ignores the Content-Security-Policy source
    `'wasm-unsafe-eval'`, set in `internal/server/ui.go`;
    an API key signs in);
    the password-ask dialog opens;
    a toast fades in without sliding and does not follow the finger
    (CSS `translate` missing).
- The main fault's cause, confirmed in the code of `main` and `maint/0.20`:
  `dialog:modal` used as a selector throws where the browser does not know it
  (`ui/src/shared/popup.ts`, `modals()`;
  `ui/src/shared/toastover.ts`, `topDialog()`;
  `ui/src/shared/dialog.tsx`, twice; `ui/components.js`, `showBubble`).
- The check (`ui/browser-check.js`) names the need,
  but its text says only "Parts of the page may not work".
  It does not test the Content-Security-Policy source:
  it tests only that `WebAssembly` exists.
- Not run: any version between 104 and 161; a real Android WebView,
  a phone or an installed app; the apps' connect page;
  languages other than English; most pages' controls.
- The check is on `maint/0.20` and `main`, not on `maint/0.19`.
- From AP UiCleanup, not checked again:
  `Array.prototype.at`, the CSS `translate` property and `inert`
  need Chromium 92, 104 and 102, and `dialog:modal` needs 105.

Runs since, with v1.9 (2026-12-31), on the `maint/0.20` line,
against a fake Cube or the UI kit's fake bridge, headless on Linux:

- Chromium 105.0.5195 on `/`, widths 1100 and 390, English:
  no warning; the password sign-in, the room tiles, a setpoint change,
  the pages from ☰, the menus closing by Escape and by a click outside,
  the password asked again, a message over that dialog,
  the **Copy** button's bubble and the week programme editor
  worked as in the control, a current Chromium.
- Chromium 105.0.5195 on the apps' connect page (Block 12's review),
  390 px, German, with no server and with one:
  no warning, the list drew, ☰ opened and Escape closed it,
  no page error, as in a current Chromium;
  no server was added and no sign-in tried.
- Not covered: a real Android WebView, a phone, the installed app,
  the pages of `main`, factory reset.
- Chromium 90.0.4392 confirms the need of the policy source:
  it refuses the password sign-in, and the check names
  `'wasm-unsafe-eval'`.
- Chromium 104.0.5112 on the connect page, with the fake bridge:
  nothing is drawn but the logo and the warning,
  because `dialog:modal` as a selector throws;
  taking `Array.at` or `replaceChildren` or `queueMicrotask` away
  in a current Chromium leaves the page's list empty too.
- Chromium 105 has no `color-mix()`:
  some borders and fills of the style sheet are not drawn there.

## Implementation Plan

### How the plan runs

- The coordinating session runs the plan with one building sub-agent,
  one pull request per block from a branch of its own
  (never a branch named `maint/*`) into the block's line.
  The coordinating session merges it once it is green,
  and merges upward (the owner, 2026-12-25).
- A block on `maint/0.19` is merged upward in two `merge:` commits,
  `maint/0.19` into `maint/0.20`, then `maint/0.20` into `main`.
- The coordinating session decides the line of each fix,
  and asks the session "RELEASES" where it is unsure.
- 0.17 and 0.18 were checked and are left, as the owner decided (D1-B).
  Each pull request says which lines were checked.
- Every commit cites `AP PageLeftovers v1.2, Block <n>`
  (before this revision, `v1.1`), is signed,
  ends with `Assisted-by: claude-code:<model-id>`
  and has no `Co-Authored-By`.
  v1.1's commit rode with Block 1's pull request,
  v1.2's rides with Block 4's.
- Nothing is sent to a real Cube; tests use the fake Cube.
- Focused tests run locally at `nice -n 10`, the suites on CI.
- UI tests go into the existing file of their area in `tools/ui-test/`,
  with the kit's helpers (`docs/ui-testing.md`, section 1),
  never with a fixed sleep.
  A builder runs the touched files only, in the four cases
  (1100 and 390 px, en and de), as
  `nice -n 10 tools/ui-test/run.sh smoke <file>`.

### Block 1: The certificate's reading keeps to its session

- Line: `maint/0.19`, merged into `maint/0.20`, then into `main`.
- `ui/src/sysinfo/store.ts`, `certRead`:
  `const n = session();` before the load,
  and `if (stillSession(n)) cert.reading = false;` in its `finally`.
  Both are imported already.
  The comment says that the reading is its session's.
- Test, `tools/ui-test/test_system_info.py`,
  `test_a_late_certificate_reading_leaves_the_next_users_alone`
  (`clock` mark, `own_page`):
  - `hold` `GET /api/v1/system`, each answer a proxy without a certificate
    (`released(..., body=...)`, as `test_proxy_certificate_followed` builds it);
  - show **System info**, answer, run the clock 2 s: a reading is held;
  - `sign_off(page, "sign-out")` (it signs the operator in),
    show **System info** again, answer, run 2 s:
    the next user's reading is held;
  - release the first user's reading,
    then dispatch a `change` event with the action `cube.add`
    on `state.events` and answer the event's read;
  - run the clock 2 s: no further request beside the held ones.
    Without the fix there is one.
- Docs: none (no behaviour that `docs/ui.md` states changes).
- CHANGELOG: `CHANGELOG.d/0.19/Fixed/claude-pageleftovers-certificate.md`,
  "- A proxy certificate's reading from before a sign-out no longer
  disturbs the next user's **System info**."
- **Verification:** `tools/ui-test/run.sh smoke test_system_info.py`;
  `make ui-check`;
  `MASSIMO_ENV_FILE=/dev/null nice -n 10
  go test ./internal/server/ -run 'TestUI' -count=1`
  and the guards
  `go test ./tools/helpers/ ./tools/identifiers/ ./tools/ui-test/idioms/`;
  `gofmt -l .`;
  `go vet ./... && GOOS=windows go vet ./... && GOOS=darwin go vet ./...`.
  The whole suite is CI's.

### Block 2: Older keeps the view where it is

- Line: `maint/0.19`, merged into `maint/0.20`, then into `main`.
- `ui/src/log/store.ts`, `loadOlder`:
  remove `const top = ...` before the request (line 456);
  read it instead after the answer's checks, directly before `draw()`.
  Its comment says why: a read on may have added lines on top meanwhile.
  No guard on `logState.polling` (D4-A).
- Test, `tools/ui-test/test_log_updates.py`,
  `test_older_keeps_the_place_when_a_read_on_lands_meanwhile`,
  with `open_log(page, 400, "#log?range=all")`, `SMALL_BOX`,
  `SCROLL_DOWN`, `READ_LINE` and the file's `Held`:
  - scroll down, hold the read on, dispatch `RESYNC`.
    Hold `limit=200&after=` only and never widen it to `after=`:
    **Older** first asks `?limit=1&after=` (`logGone`,
    `ui/src/log/store.ts:517`), and held there it would never go on;
  - press **Older**; hold its page (`before=`);
  - add a line to `stub.lines`, then release the read on
    (`StubLog` answers at the release): the line comes in on top;
  - read the first line in view, release Older's page;
  - the same line stands at the same place, and the older lines are there.
    Without the fix it has moved by the new line's height.
- Docs: none; `docs/ui.md` ("Log") already says the view stays where it was.
- CHANGELOG: `CHANGELOG.d/0.19/Fixed/claude-pageleftovers-older.md`,
  "- **Older events** no longer moves the log's view where new lines came in
  while it was fetching."
- **Verification:**
  `tools/ui-test/run.sh smoke test_log_updates.py` and
  `tools/ui-test/run.sh smoke test_log.py`; `make ui-check`;
  the `TestUI` run and the guards of Block 1; `gofmt -l .`;
  `go vet` for linux, windows and darwin. The whole suite is CI's.

### Block 3: A hiding that works takes the failed one's line back

- Line: `maint/0.19`, merged into `maint/0.20`, then into `main`.
- `ui/src/signin/failed.ts`:
  - a module record of the take-back of each preference's failed save,
    for `HIDDEN_PREF` and `DISMISSED_PREF`;
  - `hideAttempts` and `dismissReset`: on a failure keep what
    `showMessage` returns;
    on a save that works, in the same session, call it and forget it;
  - `forgetFailed` forgets both;
  - the comments of the two functions say so.
- Tests, `tools/ui-test/test_failed_sign_ins.py`:
  - `test_a_hide_that_works_takes_the_failed_ones_line_back`:
    a `Refusal` of the `PUT` with `armed=1`, **Hide**: the line;
    a new failed sign-in (`fail_sign_ins`), `loadMe()`, **Hide** again:
    `message_line` is "";
  - `test_a_dismiss_that_works_takes_the_failed_ones_line_back`:
    two reset lines given by `me_route`, the same two steps with
    **Dismiss**.
  Both fail without the fix.
- Docs: `docs/ui.md`, the sentences "A save the server does not take is said
  on the message line" of the notice:
  "and a later one that works takes the line back".
- CHANGELOG: `CHANGELOG.d/0.19/Fixed/claude-pageleftovers-hide.md`,
  "- The line that a hiding of the failed sign-ins failed goes once a later
  one works."
- **Verification:**
  `tools/ui-test/run.sh smoke test_failed_sign_ins.py`; `make ui-check`;
  the `TestUI` run and the guards of Block 1; `gofmt -l .`;
  `go vet` for linux, windows and darwin. The whole suite is CI's.

### Block 4: A change made while the settings are read is kept

- Line: `maint/0.19`, merged into `maint/0.20`, then into `main`.
- `ui/login.js`:
  - a set of the reads under way, each
    `{ ui: new Set(), schemes: new Set(), mark, done }`,
    `done` resolved when the read is over, however it ends,
    and the number of the newest read;
  - `noteMade(key, name)` adds `name` to `key` of every read under way;
  - `holdPushes` empties the noted names of every read under way:
    what the card holds is judged after the sign-in (`judgeHeld`),
    not scheduled by that read;
  - a read under way, then a change, then a `401` of another request
    whose card takes the push, then the read's answer (sent while the
    token was good) while the card is open: the answer would write the
    server's value over the browser's, the sign-in would find nothing
    changed, and the change would be lost without a word.
    `maint/0.19` has this today.
    The rule: what the open card holds is kept in the browser by a read
    that answers meanwhile, neither judged nor scheduled by that read;
    the sign-in then judges the change by its age and the server's value
    as before.
    So `holdPushes` gives every read under way the names it holds
    (`settingChanges`, `heldSchemeChanges`), which the read takes out of
    its mark and lays over its answer;
  - what the card holds: the scheduled preferences, and each preference
    of which a read under way notes a change or has a mark, such as a
    held one that no push waits for. `holdPushes` returns these as
    `prefs`, so that the sign-in judges them; a preference that the card
    does not hold stays the read's;
  - for the names the card holds, the value that held before the answer
    stays in `prefsSync.held`, so that the sign-in judges the change
    against what it replaced and finds it superseded where the server
    holds another value by then;
  - the read is over once its answer is taken, before a language's table
    is fetched, which has no time limit;
  - `loadPreferences`: after its early return, add a read
    before `await api("GET", "api/v1/me/preferences")`.
    It starts with the noted names of the reads under way,
    and its `mark` is theirs joined with its own (`joinMarks`, its own last),
    so that nothing an older read holds is lost;
    it clears the mark of the reads that it takes over from,
    which write nothing of it then;
    take it away and resolve `done` in a `finally` around the whole rest,
    so that the failed read and the ended session do so too.
    The resolve comes after the values are laid over,
    and before a language's table is fetched;
  - after the answer or its failure: a read that a newer read of the same
    session has followed takes nothing of it and writes nothing,
    `HELD_KEY` neither;
  - before `mark` is judged (`judgeHeld`) or kept under `HELD_KEY`,
    take the noted names out of `mark.ui` and `mark.schemes`;
    their `madeAt` stays the time of the last change;
  - before anything of the answer is taken,
    keep the browser's values of the noted names
    (`storedSettings()`, `schemeColours(themeState.custom, name)`,
    null for a scheme taken away);
  - after the server's values and the judged changes are taken,
    lay them over (`takeSettings`, `takeSchemeChanges`)
    and `schedulePreferences` for each of `ui` and `schemes` that had one;
    `prefsSync.held` stays the server's, set before,
    but for the names the card holds;
  - `pushPreferences`: while a read is under way, await the `done` of all
    of them and look again (a loop, not one wait),
    then `takeScheduled()`.
    `flushPreferences` (a page hidden) is as before;
  - the comments of the functions changed say so.
- Do not change `judgeHeld`, the held mark or the notice of the changes
  not saved.
- Tests, `tools/ui-test/test_preferences.py`, both with the clock paused,
  the preferences' `GET` held (`hold`, pattern `**/api/v1/me/preferences`),
  `loadPreferences()` called by `page.evaluate`,
  and the held read answered with the preferences as they were
  before the change (`released(..., body=...)`):
  - `test_a_change_made_while_the_settings_are_read_is_kept`:
    the poll typed in **My settings**, 2 s run: no `PUT` yet
    (`sent_requests`);
    released: the field and `state.settings` hold the typed value,
    `wait_server` gets it, another setting is the server's.
    Also with the poll typed before the read and again during it,
    the answer holding a third value:
    no notice of a change not saved, and the last value kept;
  - `test_an_overtaken_read_of_the_settings_takes_nothing`:
    two reads held, the newer answered first,
    then the older with other values: the page keeps the newer's;
  - `test_a_scheme_made_while_the_settings_are_read_is_kept`:
    a scheme stored (`putCustomScheme`, `storeCustomSchemes`) while held;
    released: it is in the page and then on the server.
  All fail without the fix.
- Test, `tools/ui-test/test_sign_in_resend.py`, beside `hours_later`,
  `test_a_change_held_from_a_read_is_judged_by_its_age`:
  the preferences' `GET` held, the poll changed, the read answered `401`,
  the clock moved past 12 hours (`hours_later`), the same user signed in,
  both reads then held answered:
  the server's value stays, and no `PUT` carries the change.
  It fails where `holdPushes` leaves the noted names.
- Test, `tools/ui-test/test_preferences.py`,
  `test_a_newer_read_takes_over_what_the_older_held`:
  a change held from before and two reads held, the older answered first:
  no `PUT` while the newer is out, and the older's held change is sent.
  It fails where the newer read does not take over the marks.
- Test, `tools/ui-test/test_preferences.py`,
  `test_a_change_a_newer_read_took_over_is_judged_once`:
  with the older read still out, the newer finds the held change superseded;
  the notice is closed and a third read does not show it again.
  It fails where the newer read leaves the older one's mark.
- Test, `tools/ui-test/test_sign_in_resend.py`,
  `test_a_change_the_card_holds_survives_a_read_answered_meanwhile`,
  the poll and a colour scheme: the read answered while the card is open
  and the same user signs in (both reach the server);
  the read answered while the card is open and the card dismissed, and
  answered after the card is dismissed (both changes are sent with the
  browser's values; without a session the server refuses them and the
  page says so).
  It fails where `holdPushes` gives the reads nothing.
  Its ending with both values changed on another device expects both told
  as superseded and neither sent; it fails where the held values are the
  answer's.
- Test, `tools/ui-test/test_sign_in_resend.py`,
  `test_a_held_change_a_read_is_judging_stays_with_the_card`:
  a sign-in's read out with a held poll, a `401`, the answer while the
  card is open, the sign-in: the server gets the poll.
- Tests, `tools/ui-test/test_preferences.py`:
  `test_a_failed_read_keeps_no_value_that_was_changed_again` and
  `test_a_language_table_that_does_not_come_holds_no_push`.
  The file's other tests must stay green: they cover the held changes.
- Docs: `docs/ui.md`, "Personal settings", beside the sign-in's judging:
  a change made while the settings are being read is kept and sent after.
- CHANGELOG: `CHANGELOG.d/0.19/Fixed/claude-pageleftovers-settings.md`,
  "- A change in **My settings** made while the page reads the server's
  settings is no longer lost."
- **Verification:**
  `tools/ui-test/run.sh smoke test_preferences.py` and
  `tools/ui-test/run.sh smoke test_sign_in_resend.py`;
  `make ui-check`; the `TestUI` run and the guards of Block 1;
  `gofmt -l .`; `go vet` for linux, windows and darwin.
  The whole suite is CI's.

### Block 5: A tooltip stays while the mouse is on it

- Line: `maint/0.19`, merged into `maint/0.20`, then into `main`.
- `ui/src/shared/tooltip.tsx`:
  - the box has the class `tooltip hover` for a tip shown by hover;
  - `mouseMoved`, first, for a hover's tip that is shown:
    keep it (and clear a pending timer) where the target is inside `host`,
    or where the target has no tip of its own and the point lies in the gap:
    between the box's edge and the button's edge that face each other,
    across the width of both (`getBoundingClientRect`, 1 px of play).
    Over another button with a tip, that one takes over, as today;
  - `pressed`: a press on the tip of a hover (target inside `host`)
    leaves the tip for now and does nothing else;
  - `clicked`: a click inside `host` is prevented and stopped
    (`preventDefault`, `stopPropagation`), before it reaches the popup's
    click-outside handler, and only then takes the tip away (D6-D):
    a tip gone between press and release could let the click reach the page;
  - a `mousedown` inside `host` is prevented (not passive), so that the
    focus stays where it is;
  - the file's header says that a hover's tip can be hovered.
- `ui/style.css`: `.tooltip.hover { pointer-events: auto; }` after the
  `.tooltip` rule. `.bubble` is unchanged.
- Tests, `tools/ui-test/test_tooltip.py` (`clock` mark, `tooltip`,
  `tooltip_at`):
  - `test_the_tooltip_stays_while_the_mouse_is_on_it_or_on_its_way`:
    hover a button with the tip above and one with the tip below;
    move into the gap, then onto the box, run the clock: still shown;
    move away: gone;
  - `test_a_press_on_the_tooltip_presses_nothing`:
    with ☰ open, a tip hovered and pressed: ☰ stays open
    and the tip is gone; over a button of the test that the tip covers,
    the first press counts none and the second one;
  - line 167: a hover's tip takes the pointer;
    the tip of a focus keeps `pointer-events: none`,
    and the test's docstring ("no pointer event") says so.
  The first two fail without the fix.
- Docs: `docs/ui.md`, "Menus and tips": "It goes with the mouse leaving the
  button" becomes leaving the button and the tip, with the gap between them,
  and a press on the tip presses nothing and takes the tip away.
- CHANGELOG: `CHANGELOG.d/0.19/Fixed/claude-pageleftovers-tooltip.md`,
  "- A tooltip can be hovered: it stays while the mouse moves onto it."
- **Verification:**
  `tools/ui-test/run.sh smoke test_tooltip.py`, and as a check the files
  that hover, where a tip could now cover what they press:
  `test_dots.py`, `test_room_marks.py`, `test_room_unset.py`,
  `test_connect.py`, `test_toasts.py`, `test_toast_column.py`;
  `make ui-check`;
  the `TestUI` run and the guards of Block 1; `gofmt -l .`;
  `go vet` for linux, windows and darwin. The whole suite is CI's.

### Block 6: A settings read that fails is said

- Line: `maint/0.19`, merged into `maint/0.20`, then into `main`.
- `ui/src/admin/sendUsers.ts`, `loadPasswordLogin`:
  no `try`/`catch` of its own: a failed read throws.
- `ui/src/admin/index.tsx`, System settings shown:
  take `session()`; load the users;
  where the list was read, `reads.value++` as today (line 58);
  on failure say `users.failed` as today and remember it;
  then `loadPasswordLogin()` in both cases;
  where it fails and the list did not,
  `usersMsg(t("maint.cannotAsk", { error }), false)`.
  Both lines, the list's too, are said only where `stillSession(n)`.
- `ui/src/integrations/store.ts`, `loadRequestsSwitch`:
  no `catch`: a failed read throws.
- `ui/src/integrations/index.tsx`: the same shape around `refresh()`,
  with `msgIn(n, ...)`.
- The comments of the four places say so.
  The switches stay disabled until read.
- Tests:
  - `tools/ui-test/test_users.py`,
    `test_a_failed_read_of_the_settings_is_said`:
    a `Refusal` of `GET /api/v1/settings` (500, "disk full"):
    `#users-msg` says `maint.cannotAsk`, `#password-login` is disabled;
  - `tools/ui-test/test_users.py`,
    `test_the_settings_are_read_where_the_users_cannot_be`:
    `GET /api/v1/users` refused: the users' line stands,
    `#password-login` is enabled and as stored;
  - `tools/ui-test/test_integrations.py`, the same two for
    `#integration-requests` (the list's read refused is
    `GET /api/v1/integrations`).
  All fail without the fix.
- Docs: `docs/ui.md`, "where the read fails it stays disabled until the page
  is shown again" (line 3691 on `maint/0.19`):
  add that a line beside it says why,
  for every switch and row the sentence names
  (**Announce on the LAN**, the Cube intervals and **Limits** have it
  already), and that **Users** and **Integrations** read the settings even
  where their list cannot be read.
- CHANGELOG: `CHANGELOG.d/0.19/Fixed/claude-pageleftovers-switches.md`,
  "- **Users** and **Integrations** say where their settings cannot be read,
  and read them where their list cannot be."
- **Verification:**
  `tools/ui-test/run.sh smoke test_users.py` and
  `tools/ui-test/run.sh smoke test_integrations.py`; `make ui-check`;
  the `TestUI` run and the guards of Block 1; `gofmt -l .`;
  `go vet` for linux, windows and darwin. The whole suite is CI's.

### Block 7: Leftovers of the page

- Line: `main` for the tidy-ups.
  A fix of the virtual WT's address field goes to the lowest of
  `maint/0.19`, `maint/0.20` and `main` that shows the fault,
  and is merged upward.
- First, the look: with expert mode, `open_vwt` in the UI test's browser,
  a screenshot of the virtual WT's settings at 1100 and at 390 px,
  in en and de, on `maint/0.19`, then on `maint/0.20` and on `main`
  (their `ui/style.css` differs from 0.19's).
  Where the address field is indented under its label or passes the row's
  edge, fix it (`wide` on that `TextField` in `ui/src/rooms/Devices.tsx`,
  or the style that causes it) and add to
  `tools/ui-test/test_rooms.py`
  `test_the_virtual_wts_address_field_stays_in_its_row`:
  the input's box lies inside the form's, and starts where the label's does
  when it wraps.
  Where it is not so, change nothing and say so in the pull request,
  with the screenshots.
- `ui/src/plain/header.d.ts`: declare `let serverSkew: number;`
  with its comment; remove it from `ui/src/plain/app.d.ts`.
- ~~`ui/src/prefs/Appearance.tsx`: `Preview`'s `id` optional;
  drop `icon-window-preview` and `icon-radio-preview`.~~
  Not done: `tools/ui-test/test_icon_choice.py:124` reads both ids
  through a composed name, `#icon-%s-preview`.
- `ui/src/leaving/index.tsx`, header: a region of its own because it is no
  part of the page's chrome and no region imports another.
- `ui/components.js`: delete `hideToast` and its comment;
  the comment above `toastWaiting` names `showToast` and `clearToasts`.
  `ui/src/plain/components.d.ts`: the comment of `toastsReady` likewise.
  `clearMessages` of `ui/src/shared/toaststore.ts` stays:
  without `all` only the tests' kit then calls it, and its comment says so.
  Search `hideToast` again on the branch before deleting.
- Tests:
  - `tools/ui-test/test_toasts.py`:
    `test_a_handle_says_why_its_message_went` ends "cleared" with
    `MassimoParts.toast.clear()` in place of `hideToast()`;
    `test_a_message_raised_before_the_parts_is_kept` uses `clearToasts()`,
    and its expected cards follow;
  - `tools/ui-test/test_connect.py`: the docstring that names
    `hideToast()` says it without the name.
- Docs: `docs/ui.md`, the three places that name `hideToast`
  ("Toasts", the list of the messages at the foot, the table's
  `createToast` row).
- Commits: the leftovers are one `refactor(ui)` commit with no CHANGELOG
  fragment, its Key changes saying so (nothing a user reads changes,
  `GUIDELINES/shared/COMMIT.md` §5.2).
  A fix of the field is a `fix(ui)` commit of its own,
  in its own pull request into its line, with
  `CHANGELOG.d/<that line>/Fixed/claude-pageleftovers-field.md`
  (`0.19`, `0.20`, or `main`'s `0.21`),
  "- The virtual WT's address field stays in its row."
- **Verification:**
  `tools/ui-test/run.sh smoke test_toasts.py`, `test_connect.py`
  (and `test_rooms.py` where the field changed);
  `test_appearance.py` as a check; `make ui-check`;
  the `TestUI` run and the guards of Block 1; `gofmt -l .`;
  `go vet` for linux, windows and darwin. The whole suite is CI's.

### Block 8: The personal page's title is not cut

- Line: `maint/0.19`, merged into `maint/0.20`, then into `main`.
- `ui/style.css`, the personal page's row only: the button gives way,
  the title keeps its longest word.
  - `.page-title`: `flex: 1 1 0; min-width: min-content;`
    in place of `min-width: 0`
    (`#me-line` breaks anywhere, so the title's words alone set it);
  - `.logout-btn`: `flex: 0 1 auto; height: auto; min-height: 36px;`
    so that **Schlüssel vergessen** takes two lines where the row is too
    narrow.
  The title is then never cut and never ends in an ellipsis,
  and the button and the sections menu stay on the title's row.
  This is by reading, not tried. Where it does not hold at 390 px,
  stop and hand back; do not move the button to a row of its own unasked.
- Test, `tools/ui-test/test_header.py`,
  `test_the_personal_pages_title_is_whole_beside_the_button`, at 390 px in
  German, with the API key's session and with a user's session:
  `#me-title` holds its text (`scrollWidth <= clientWidth`), and the title,
  the button and the sections menu follow one another within the window.
  It fails without the fix with the key's session.
  `test_personal_page_says_who_is_in` compares the tops of the button and
  of the sections menu: with a button of two lines it compares their
  middles.
- On `main`, the headings walk of AP TestLeftovers, Block 5, guards it
  once both have landed; that block's branch lands after this block has
  reached `main`.
- Docs: `docs/ui.md`, the personal page's row: where the row is narrow,
  the button's words wrap and the title stays whole.
- CHANGELOG: `CHANGELOG.d/0.19/Fixed/claude-pageleftovers-title.md`,
  "- The title of **Personal settings** is no longer cut off on a narrow
  phone."
- **Verification:**
  `tools/ui-test/run.sh smoke test_header.py` in the four cases;
  a screenshot of the row at 390 px in German, both sessions, in the pull
  request; `make ui-check`; the `TestUI` run and the guards of Block 1;
  `gofmt -l .`; `go vet` for linux, windows and darwin.
  The whole suite is CI's.

### Block 9: A scheme waiting behind the settings' save is kept

- Line: `maint/0.19`, merged into `maint/0.20`, then into `main`.
- `ui/login.js`:
  - `pushPreferences` takes the settings (`ui`), sends their `PUT`,
    and only then takes the colour schemes (`schemes`) and sends theirs:
    each is taken just before its own save,
    after waiting for the reads under way, as Block 4's loop does;
  - taking one preference leaves the other scheduled,
    and ends the wait of `schedulePreferences` only with the last one,
    so that `flushPreferences`, `holdPushes` and `logout`,
    which take what is left, work as before;
  - `holdPushes` (line 458) takes no waiting push where the page knows
    nobody (`state.me` null: the read of who is in failed, its card
    dismissed): the card could neither judge it nor give it back
    (`resumePushes` schedules only where `canSync`), so a scheme waiting
    behind the refused save would be lost without a word.
    It goes at once, and is said not saved, as before this block;
  - `resumePushes` (line 475) is unchanged;
  - `flushPreferences`: a `PUT` that fails on a page that lives on,
    in the same session and for the same user, is taken up again
    (`sendAgain`): where the sign-in card of that user is open,
    it holds it as `holdPushes` would have, the reads under way told,
    so that it neither goes meanwhile nor under whoever signs in;
    else it is scheduled,
    and the push that follows says a failure:
    since the settings are saved first, a flush now takes a scheme
    that the running push would have sent and said.
    Where the request cannot be sent at all
    (the app with no key proof kept, `apiRequest`, which then resolves),
    it takes nothing, and what waits stays for the push;
  - `prefsSync.who` notes the user who scheduled what waits
    (`schedulePreferences`, which runs only with a user known).
    Once another user is known, their scheduling, their read
    (`loadPreferences`), a push and a flush drop it.
    While the page knows nobody it goes as before,
    to be refused and said where the page holds no token;
    the same user signing in again keeps it;
  - `forgetSession` drops what still waits
    (`takeScheduled`, before anything is forgotten):
    sent later it would take what the browser holds by then,
    and a Log out followed by the same user's sign-in
    would empty their colour schemes on the server.
    What it drops is said not saved,
    except where another user is known to be signed in;
  - `dropOthers` also takes back what the line says of a failed save
    (`prefsSync.failed`), so that the next user does not read
    of the change of the user who left;
    the same user signing in again still sees it;
  - the comments say so.
  Nothing of what Block 4 built changes: the card takes what a read
  under way notes or judges, the names it holds keep the value they
  replaced, the read ends before the language table is loaded,
  and each change is judged once.
- What changes for the user:
  - a read begun during the first save finds the scheme's change
    still waiting and keeps it;
  - a `401` on the settings' save leaves the scheme scheduled:
    the sign-in card holds it, and the same user's sign-in judges and
    sends it by the rules of the held changes (the age of 12 hours,
    the server's value, "superseded"), where it said it was not saved
    before.
    A card dismissed gives it back to be sent, without a session,
    which the server refuses and the page says, as for any held change;
  - a Log out or a page left during the first save sends the scheme;
  - a scheme changed during the first save is sent once, its newest
    value;
  - the settings are saved before the schemes also after the editor's
    **Save**, **Import** and **Delete** (it was the order of scheduling);
    between the two saves another device may read a chosen scheme that
    is not there yet, and shows the default colours until its next read;
  - a save sent as the page was hidden that fails is sent again,
    or held by the sign-in card where that is open;
  - a change still waiting when the page forgets who was signed in
    is said not saved, and never sent;
    another user's sign-in takes that line back;
  - what another user left waiting is dropped, not sent.
- What stays:
  - the sign-in card opens once more after a dismissed card,
    at the scheme's refusal; it would come back at the next poll anyway;
  - a read begun while a `PUT` of the same preference is out still shows
    the old value ("Not in this plan");
  - a hidden page's save that fails while the page knows nobody
    is not tried again, and nothing is said;
  - two orderings are closed by Block 10: a save that fires between
    another user's sign-in and the read of who they are,
    and a sign-in card closed in that time.
- Tests, `tools/ui-test/test_preferences.py`, with the clock paused,
  the reads held by `ReadsHeld` and the settings' `PUT` held:
  - a read begun while the settings' save is out,
    answered with the preferences as they were: the scheme reaches the
    server;
  - the scheme changed while the settings' save is out:
    the server gets the newest, once;
  - the page hidden while the settings' save is out:
    the scheme's `PUT` goes at once.
  All fail without the fix.
- Test, `tools/ui-test/test_preferences.py`,
  the scheme's `PUT` sent as the page is hidden answered 500:
  the page shown again, the scheme is sent again and reaches the server.
  It fails without the fix.
- Test, `tools/ui-test/test_preferences.py`,
  in the app with no key proof kept, the page hidden
  while the settings' save is out: nothing is sent then,
  and the scheme goes after that save.
  It fails without the fix.
- Test, `tools/ui-test/test_sign_in_resend.py`,
  the operator's scheme waiting behind the settings' save,
  the page knowing nobody, another request's `401`,
  and the owner signed in:
  the owner's server and page keep the owner's schemes.
  It fails without the fix.
- Test, `tools/ui-test/test_sign_in_resend.py`,
  the settings' save refused with a scheme waiting:
  the card holds the scheme and no `PUT` of it goes;
  the same user signed in, the server gets it;
  dismissed, the page says it was not saved.
  It fails without the fix.
  `test_a_change_the_card_holds_survives_a_read_answered_meanwhile`
  stays as it is: its endings "dismissed" and
  "answered-after-dismissal" fail where `holdPushes` takes a waiting push
  with nobody known.
- Test, `tools/ui-test/test_sign_in_resend.py`,
  the scheme's `PUT` sent as the page is hidden answered 500
  under the sign-in card:
  nothing goes while the card is open;
  the same user signed in, the server gets the scheme;
  another user signed in, their read of who is in still out,
  nothing goes.
  It fails without the fix.
- Test, `tools/ui-test/test_sign_in_resend.py`,
  the same `PUT` failing while a Log out is under way:
  the page says it was not saved;
  the user signed in again and the page hidden
  before the settings' read answers,
  no schemes are sent and the server keeps them,
  and the line still says it.
  Another user signed in instead does not see the line.
  The server's schemes are asserted before the line,
  so that each is proven by itself:
  it fails without the drop at the server's schemes,
  without the line at the line's assertion,
  and, for the other user, without `dropOthers` taking the line back.
- Docs: `docs/ui.md`, beside "a settings change waiting for its second
  waits for the sign-in" and "A change made while the settings are being
  read is kept": the two saves go one after the other, each preference
  still to be saved until its own, so that a read keeps it, the card
  holds it, and a page left sends it; the card holds a scheme waiting
  behind a refused save of the settings.
- CHANGELOG:
  `CHANGELOG.d/0.19/Fixed/claude-pageleftovers-scheme-waiting.md`,
  "- A colour scheme waiting behind a slow save of the settings is no longer
  lost."
- **Verification:**
  `tools/ui-test/run.sh smoke test_preferences.py` and
  `tools/ui-test/run.sh smoke test_sign_in_resend.py`, the new and changed
  tests in the four cases; `make ui-check`; the `TestUI` run and the guards
  of Block 1; `gofmt -l .`; `go vet` for linux, windows and darwin.
  The whole suite is CI's.
- **Upward:** 0.19 into 0.20, then into `main`:
  `ui/login.js` is the same there, `docs/ui.md` is not:
  take each line's sentences beside their neighbours.

### Block 10: No preference is saved before the page has read who signed in

- Line: `maint/0.19`, merged into `maint/0.20`, then into `main`.
- The rule (D13-D): no save of a preference goes out while the page holds
  a token whose user it has not read.
- `ui/login.js`:
  - `userRead`: true where the page holds no token, or where who is in is
    known (`state.me`) and was read with the token held (`meToken`).
    A read of who is in that failed leaves nobody known,
    though `meToken` names the token held;
  - the paths that send the settings and the schemes ask it:
    `takeScheduledKey` (the push),
    `flushPreferences` (a page hidden or left) and `logout`;
    what would have been sent stays waiting;
  - `logout` sends nothing more once another token is held:
    what it had not yet sent is said not saved;
  - `forgetSession` takes a waiting rule's save too,
    and says it not saved as it says the settings',
    the line the rule's owner's where only a rule was unsent;
  - `takeMe` schedules what waits anew (`dropOthers` first,
    so another user's goes);
  - `settleSignIn` takes the same user as soon as they are read,
    so that their saves go on even where the card was closed meanwhile.
- `ui/src/notify/send.ts`: `saveRules` waits on while `userRead` says no,
  and `sendNow` sends nothing then.
  The rules shown note whose they are.
  Once another user is taken as who is in (`dropAnothers`),
  they and their waiting save are dropped at once
  and that user's read, the card off until then;
  a read asked for the user before that answers late is dropped.
- What changes for the user: after a card closed early, the same user's
  held changes are saved once the page has read who is in,
  not at once.
- What stays (two orderings more are closed by Block 11:
  an answer of `/me` taken with another token than its read's,
  and a request sent once more under a newer sign-in):
  - three preferences are saved without asking the rule:
    `log.seen` (`ui/src/log/alerts.ts`),
    `signins.hidden` and `factor_resets.hidden`
    (`ui/src/signin/failed.ts`);
    they go only on a click and never wait;
  - during a Log out's first save the session ends
    and the same user signs in:
    Log out then ends that new session,
    another request's `401` opens a card
    which takes the key that Log out added back,
    and `forgetSession` finds nothing waiting and says nothing,
    so that the change is lost without a word
    (reached only by a sign-in inside a Log out);
  - a page left while a save waits for the read of who is in
    keeps the change in the browser only;
  - a card closed before the sign-in has begun to read who it is
    (while the app keeps a key or a login):
    that change and every later one wait
    until the page reads who is in;
  - `/me` refused with something that does not pass
    (`403`, or `clock_off` twice in the app) while the token stays:
    a waiting change waits until another read of who is in,
    and a Log out then drops it and says so;
  - a card closed, the same user signed in, and `/me` answered `500`:
    the change is dropped and said not saved.
- Tests, `tools/ui-test/test_preferences.py`, the read of who is in held:
  - a card closed before another user is read: nothing is sent,
    also as the page is hidden, at a Log out,
    and where the closed read of who is in ends with nobody known;
    once read, the first user's changes are dropped;
  - a save due where nobody was known before: the same,
    a rule's too, also at a Log out once the next user is read;
    the same user's rule is saved;
  - the same user: saved once read, and a later change too;
  - a sign-in during a Log out's save: nothing more goes,
    and the page says so;
  - a Log out says a rule it could not send,
    a line that stays for the rule's owner and goes for another;
  - the card's first read out as the page comes to know nobody:
    the card comes on, for the same user and for another;
  - another user's rules: the card off until they are read,
    also where that read fails,
    then a change goes over their own,
    and a late answer of the first user's is dropped.
  All fail without the fix.
- Docs: `docs/ui.md`, the saves at the sign-in.
- CHANGELOG:
  `CHANGELOG.d/0.19/Fixed/claude-pageleftovers-one-send-rule.md`.
- **Verification:**
  `tools/ui-test/run.sh smoke test_preferences.py` and
  `tools/ui-test/run.sh smoke test_sign_in_resend.py` in the four cases;
  `make ui-check`; the `TestUI` run and the guards of Block 1;
  `gofmt -l .`; `go vet` for linux, windows and darwin.
  The whole suite is CI's.
- **Upward:** 0.19 into 0.20, then into `main`,
  where this revision replaces `main`'s v1.5 of the plan.

### Block 11: A request keeps its sign-in, and who is in is taken with its token

- Line: `maint/0.19`, merged into `maint/0.20`, then into `main`.
- Two rules (D14-A).
  A request keeps the token it was first sent with across its own
  sendings: where the page holds another by then, or none,
  it is not sent again and fails as not sent,
  or, where the server has answered that the first sending still runs,
  as no answer: it may have been done all the same.
  An answer of `/me` is taken only as the user of the token
  the read was sent with: else it is not taken and the page reads again.
- `ui/app.js`:
  - `apiRequest` takes the token of the first sending (`first`);
    its retries (a clock found off, a first sending still running)
    and `api`'s after the unlock and the password's dialogs pass it on,
    and a request whose bearer differs fails (`lateNotSent`, status 401),
    one first sent without a token among them;
    after `idempotency_running` it fails by `noAnswer` instead,
    since the server has the change and doing it again would do it twice;
  - `apiRaw` does the same for what is not a read, over its own retries;
    a read of it goes on as a read sent again after a sign-in does;
  - `apiRequest` notes beside every answer the token it went with
    (`readWith`), a weak map, so that no caller changes.
- `ui/login.js`:
  - `takeMe` takes an answer only where it was read with the token held,
    and says whether it did;
  - `loadMe` reads again where an answer or a refusal is not the held
    token's: each further read needs the token to have changed while the
    one before was out, so that it settles;
  - the card's read is kept with its own token (`meAfterSignIn`).
- What changes for the user:
  - a change that had to be sent again after another sign-in,
    or after a sign-out, is said not sent and not stored for the newer
    user; after a dismissed dialog or a sign-in of the same user
    under a new session it is to be made again;
  - a slow read of who is in never shows the user before as signed in
    under the new one.
- What stays:
  - a read sent again takes the token held, as a read refused with `401`
    already does: it stores nothing;
  - a read of who is in that fails without an answer (no network)
    keeps what was known only where that was read with the token held,
    as before;
    a `500` is an answer to a token: one of another token than the held
    is not taken and the page reads again, one of the held token keeps
    what was known as before;
  - the same user under a new session inside the wait for a running
    write no longer learns its real outcome, which the sending again
    with the same key told them before:
    they read that it may have been done all the same;
  - where the session ends inside the wait for a running write and nothing
    else has noticed, the page still holds the token: it is asked for again,
    meets a plain `401` and is said not sent, though the first sending may
    have been done, as on `maint/0.19` before.
- Tests, in `tools/ui-test/test_sign_in_resend.py`,
  with the kit's held requests:
  - a preference `PUT` and a write of another kind answered
    `409 idempotency_running`, another user signed in meanwhile:
    no second sending, the write fails as may have been done;
  - the same for `clock_off` on the app's signed requests: not sent,
    but as may have been done where a sending was found running before;
  - the unlock and password dialogs' sending again after another
    sign-in: not sent;
  - a read of who is in held across another user's sign-in:
    not taken, one further read, and the new user shown;
  - an answer of `/me` that is no object: read once.
  All fail without the fix.
- Docs: `docs/ui.md`, the requests sent again and who is signed in.
- CHANGELOG:
  `CHANGELOG.d/0.19/Fixed/claude-pageleftovers-sent-again.md`,
  "- A change sent again after another user signed in is no longer stored for
  them, and a late answer of who is in no longer names the user before."
- **Verification:**
  `tools/ui-test/run.sh smoke test_sign_in_resend.py`,
  `test_preferences.py` and `test_key_proof.py` in the four cases;
  `make ui-check`; the `TestUI` run and the guards of Block 1;
  `gofmt -l .`; `go vet` for linux, windows and darwin.
  The whole suite is CI's.
- **Upward:** 0.19 into 0.20, then into `main`;
  `ui/app.js` differs between the lines: take each line's neighbours.

### Block 12: The warning says what will not work, and the oldest browser is stated

- Line: `maint/0.20`, the lowest line that has the check,
  then merged into `main`; one pull request.
  Its commits cite `AP PageLeftovers v1.9, Block 12`.
- The warning (D15-A): for each need that `ui/browser-check.js` tests
  (the list on `maint/0.20`), a short text of what will not work without it,
  in every language of the page,
  translated also where the check reads the table itself.
  The texts stand in the skeleton's warning, in `index.html` and
  `connect.html` both, hidden, in English with `data-i18n`,
  and the check shows those of what is missing;
  so `i18n.js` and the check's own reading both translate them.
  The check stays ES5 (`TestUIBrowserCheck`).
  A need whose lack stops most of the page, `dialog:modal` at least,
  names what fails:
  changing pages, closing menus, the password asked again.
  Each text is taken from where the page's code uses the need;
  needs with the same effect may share one.
  Where a need's effect cannot be established,
  the pull request says "not established" and no effect is guessed.
  In the warning such a need shows its name alone.
- The check also tests that the browser takes `'wasm-unsafe-eval'`:
  a need of its own, asked only where `WebAssembly` exists,
  `new WebAssembly.Module` of the 8-byte empty module,
  which is synchronous and throws where the policy refuses it
  (`WebAssembly.validate` does not ask the policy,
  and `WebAssembly.compile` answers after the warning is written).
  Its text: the password sign-in will not work, an API key does.
  Tried in a current Chromium with the server's header; not tried in 91:
  the block's run of an old Chromium confirms it there, or says it could not.
- Before the minimum is written, Chromium 105 (Playwright 1.25 ships it)
  is run against a fake Cube as in the Analysis ("The oldest browser"),
  and the result is recorded.
  Where 105 does not work, the block stops and reports.
- Docs: no document on `maint/0.20` names a minimum today.
  It is written in `docs/user-manual.md` (a browser),
  `docs/app.md`, "The connect page" (Android WebView),
  and at the check in `docs/ui.md`, "The plain scripts":
  Chromium 105, with what was run.
  On `main` the manual's and `docs/ui.md`'s texts are in `docs/use/`
  and `docs/ui-internals.md`: the upward merge puts them there.
  Safari's and Firefox's minimum only as far as a run
  or the check's own needs establish them;
  for Firefox 115 the owner's IceCat observation is cited.
- What stays: no fallback is built;
  below the minimum the page warns and stays as it is,
  and the apps' connect page below Chromium 105 stays blank under the warning
  (D16-A).
- Tests, `tools/ui-test/test_browser_check.py`:
  each need's text shows where that need is simulated missing,
  in the four cases (English and German);
  French, Italian, Dutch and Polish by the language files' comparison
  (`TestUITranslations`), and one of them through the stored language.
  They fail without the block.
- CHANGELOG:
  `CHANGELOG.d/0.20/Fixed/claude-pageleftovers-browser-warning.md`,
  "- The warning of a browser too old says what will not work in it."
- **Verification:**
  `tools/ui-test/run.sh smoke test_browser_check.py` in the four cases;
  the `TestUI` run and the guards of Block 1;
  `gofmt -l .`; `go vet` for linux, windows and darwin.
  The whole suite is CI's.
- **As built** (v1.9):
  - the connect page's items are its own:
    `Array.at`, `dialog:modal` and `replaceChildren` are in the item
    "The page does not load.", since it draws nothing without them,
    and it has no item for changing pages or for the empty lines;
    `Object.fromEntries` has no item there, nothing of that page
    seen to fail without it, and is named alone;
  - where "The page does not load." applies, on either page,
    the warning shows that item alone, so that **Close** stays in the window;
  - the other items are the same on both pages:
    they describe the web UI that the app opens in the same WebView;
  - Chromium 90 confirms the need `'wasm-unsafe-eval'`;
    a reverse proxy with a stricter `Content-Security-Policy`
    makes it count as missing in a current browser;
  - the check reads the language's table itself,
    so that a very late answer could overwrite the page's own translation
    of the warning where the language held at the server differs
    from the browser's: a known limit, not provoked.
- **Upward:** 0.20 into `main`.

## Proposed commit message

Registration, made:
`chore(aps): +PageLeftovers v1.0`.
Revision v1.1, made:
`chore(aps): PageLeftovers v1.1` -
"The lines are 0.19, 0.20 and main, and every decision is taken."
Revision v1.2, made:
`chore(aps): +PageLeftovers v1.2`.
Revision v1.3, made:
`chore(aps): PageLeftovers v1.3` -
"What the sign-in card holds beside a read, and D10's options."
Revision v1.4, made:
`chore(aps): +PageLeftovers v1.4` -
"D11-B, D12-D and Block 9."
Revision v1.5, made:
`chore(aps): +PageLeftovers v1.5` -
"Block 7 keeps the preview ids, and Block 9 names one more hole."
Revision v1.6, made:
`chore(aps): +PageLeftovers v1.6` -
"D13-D and Block 10."
Revision v1.7, made:
`chore(aps): +PageLeftovers v1.7` -
"D14-A and Block 11."
Revision v1.8, made, in one commit with other plan files:
`chore(aps): +DocLeftovers v1.2, +PageLeftovers v1.8, +ANALYSIS LeftOpen,
+ANALYSIS PrefsSync`.
Revision v1.9, made:
`chore(aps): +PageLeftovers v1.9` -
"The runs of Chromium 105, Block 12 as built, and D16 asked."
This revision:
`chore(aps): +PageLeftovers v1.10` -
"D16-A: no fallback on the connect page."

One per block:

1. `fix(ui): A certificate reading of before a sign-out leaves the next one alone`
2. `fix(ui): Older keeps the log's place when a read on lands meanwhile`
3. `fix(ui): A hiding that works takes the failed one's line back`
4. `fix(ui): A change made while the settings are read is kept`
5. `fix(ui): A tooltip stays while the mouse is on it`
6. `fix(ui): A settings read that fails is said, and tried without the list`
7. `refactor(ui): The page's leftovers are gone`
   - and, only where the look shows the fault,
     `fix(ui): The virtual WT's address field stays in its row`
8. `fix(ui): The personal page's title is not cut beside Forget key`
9. `fix(ui): A scheme waiting behind the settings' save is kept`
10. `fix(ui/prefs): No save before the page has read who signed in`
11. `fix(ui): A request keeps its sign-in, and who is in is taken with its token`
12. `fix(ui): The warning of a browser too old says what will not work`

## Change History

- v1.10 (2026-12-31): the owner's decision D16-A:
  no fallback on the apps' connect page below Chromium 105.
- v1.9 (2026-12-31): the runs of Chromium 105 that D15-A asked for,
  what Block 12 built otherwise on the apps' connect page,
  and D16, asked and open.
- v1.8 (2026-12-31): the owner's decision D15-A and the new Block 12,
  for the oldest browser the pages work in (LeftOpen's UI-13),
  with what two tests in old browsers found.
- v1.7 (2026-12-26): the owner's decision D14-A and the new Block 11,
  which closes the retried request and the slow read of who is in
  that Block 10's "What stays" named.
- v1.6 (2026-12-26): the owner's decision D13-D and the new Block 10,
  which closes the two orderings that Block 9's "What stays" named.
  The preview ids are read by a UI test: the Analysis says so.
- v1.5 (2026-12-26): Block 7 does not drop the two preview ids,
  which a UI test reads through a composed name.
  Block 9's "What stays" gains the sign-in card closed
  before the page has read who signed in.
- v1.4 (2026-12-26): the owner's decisions D11-B and D12-D.
  New Block 9: a colour scheme waiting behind the settings' save is kept;
  the window between the two `PUT`s leaves "Not in this plan".
- v1.3 (2026-12-26): from Block 4's review: what `holdPushes` returns, the held
  values of what the card holds, the read's end, their tests,
  and the holes that stay, the window between the two `PUT`s with its path.
  D10 has its options.
- v1.2 (2026-12-26): Block 4 keeps what the sign-in card holds when a read
  answers meanwhile, and a newer read clears the mark it takes over,
  with their tests.
  New Block 8, the personal page's cut title (D10).
  The window between the two `PUT`s joins "Not in this plan".
- v1.1 (2026-12-25): the owner's PLAN++.
  Every decision is taken, D6 as D6-D and the new D9 as D9-B.
  0.20 is frozen: Block 6 moves to `maint/0.19` (D9-B),
  the upward merges pass through `maint/0.20`,
  and a fix of the address field goes to the lowest line that shows it.
  AP HomePage's Block 1 is merged into `maint/0.17`.
- v1.0 (2026-12-25): first revision.
  It takes the small faults of the page that retired plans left open.
