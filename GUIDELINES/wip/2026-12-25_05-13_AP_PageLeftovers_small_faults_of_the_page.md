# AP PageLeftovers v1.3: small faults of the page

## TL;DR

The web page's small faults that retired plans left open are fixed,
each with the test that shows it.

- certificate reading: old session's answer → ignored by the next one
- log's **Older**: stale scroll position → place measured at the answer
- failed hiding of the sign-ins' notice: line stays → taken back
- settings change during the settings' read: overwritten → kept
- tooltip: vanishes under the mouse → can be hovered
- unread switch: silent → line said; read even where the list fails
- leftovers: a declaration, two ids, a comment, `hideToast()`,
  a field's place
- personal page's title on a phone: cut beside **Forget key** → whole
- Blocks 1 to 6 and 8 on `maint/0.19` → `maint/0.20` → `main`;
  Block 7 on `main`

### Blocks

1. The certificate's reading keeps to its session
2. Older keeps the view where it is
3. A hiding that works takes the failed one's line back
4. A change made while the settings are read is kept
5. A tooltip stays while the mouse is on it
6. A settings read that fails is said
7. Leftovers of the page
8. The personal page's title is not cut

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

### Not in this plan

- The provider sign-in while drafts are kept (D3-A).
- The notification rules changed while the settings are read
  (**Notifications**, not **My settings**):
  they are written over only where a sign-in held changes of them.
- A settings push that was already sent before the settings' read began.
- A read of the settings begun between the two `PUT`s of
  `pushPreferences`: it writes the server's schemes over a change that
  still waits, and that change is lost.
  The path: the first `PUT` is slow, another request's `401` opens the
  card, the same user signs in, and the sign-in starts a read.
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
  `icon-window-preview` and `icon-radio-preview`, which nothing reads.
  `icon-factor-preview` is read by a test and stays.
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
- `ui/src/prefs/Appearance.tsx`: `Preview`'s `id` optional;
  drop `icon-window-preview` and `icon-radio-preview`.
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

## Proposed commit message

Registration, made:
`chore(aps): +PageLeftovers v1.0`.
Revision v1.1, made:
`chore(aps): PageLeftovers v1.1` -
"The lines are 0.19, 0.20 and main, and every decision is taken."
Revision v1.2, made:
`chore(aps): +PageLeftovers v1.2`.
This revision:
`chore(aps): PageLeftovers v1.3` -
"What the sign-in card holds beside a read, and D10's options."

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

## Change History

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
