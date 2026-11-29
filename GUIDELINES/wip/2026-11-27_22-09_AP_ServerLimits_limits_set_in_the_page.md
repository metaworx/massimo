# AP ServerLimits v1.2: Limits set in the page

## TL;DR

The server's limits that only the settings API set are rows of a card of their
own on the Maintenance page (Blocks 1 and 2, merged);
v1.1 added the owner's points of 2026-11-29 (Blocks 3 to 5 merged, Block 6 open);
v1.2 has the server refuse the audit's days from who may not read the audit;
for 0.18, on `main`.

- Blocks 1 to 5 → merged (#505, #508, #523, #526, #525); Block 6 → #528
- `audit.keep_days` from a holder of `settings` without `audit` → refused
  (`403`, a code of its own), so that no one clears the audit by a low value
- a closed menu (the Cube choice, ☰, MORE) → opens at ArrowDown, Alt+ArrowDown
- Limits rows, Cube intervals → one shared `StepSelect` on `useSetRow`;
  one label rule; "Saved: {value}." fading after 5 s; Default first everywhere
- Home shown → its rooms read, the poll restarted
- `audit.keep_days`, `commands.keep_days` → two rows asking before a shorter
  value; the commands pruned at the change
- Firefox on Windows closing a list opened by Alt+ArrowDown → its own;
  documented, Space opens a list

### Blocks

1. The window limits: a card of their own on the Maintenance page (merged, #505)
2. The stale thresholds and the log's days,
   and `-stale-after`'s `fixed_by` (merged, #508)
3. Menus open at the arrow keys (merged, #523)
4. One list of steps for the Maintenance page (merged, #526)
5. Home reads its rooms when it is shown (merged, #525)
6. The audit's and the finished commands' days (#528)
7. The audit's days need the audit at the API too (on #528)

## Discussion

### What is decided

The owner, 2026-11-27:
"PLAN D2's fix on `main`" (D2 of the gate retiring nine plans:
AP Signs had left the window limits to roadmap item 6), then, at the TL;DR gate,
"PLAN++ all A".
Every decision below is taken as A.

- **D1-A.
  Scope: all of roadmap item 6.**
  - **A (taken).**
    The window limits, both stale thresholds and `log.keep_days`:
    one pattern, and item 6 closes whole.
  - **B.**
    The window limits alone.
  - **C.**
    A, and `audit.keep_days` and `commands.keep_days` too (taken in v1.1,
    D10-A).
- **D2-A.
  Where: a card of its own on the Maintenance page.**
  - **A (taken).**
    After the Maintenance card, drawn by the maintenance region.
  - **B.**
    Rows in the Maintenance card, which would grow from 9 rows to 14.
  - **C.**
    A card on System settings: a new region,
    the duration helpers moved to `shared/`.
- **D3-A.
  The control: a `Select` of steps, saved at once.**
  - **A (taken).**
    As the Cube intervals are (`useSetAtOnce`), the default sent as `null`.
  - **B.**
    A number field, saved when left.
  - **C.**
    A form with Save and unsaved marks.
- **D4-A.
  The warning before the alert: refused steps disabled.**
  - **A (taken).**
    The steps the server would refuse are listed, but disabled;
    equal is allowed, as the server allows it.
  - **B.**
    Every step offered; the server refuses.
  - **C.**
    Raising the warning past the alert carries the alert along.
- **D5-A.
  A change shows at once: the page reads its rooms again.**
  - **A (taken).**
    At a `change` of a window limit or a stale threshold.
  - **B.**
    The server sends state events for the devices it affects.
  - **C.**
    Nothing until the next load of the rooms.
- **D6-A.
  Who sees it: `settings` added to `systemOf` and `hasSystem`.**
  - **A (taken).**
    A custom role holding `settings` may open the page its rows are on.
    No default role is affected:
    the owner and the integration role hold other capabilities of the page
    already, and a manager does not hold `settings`.
  - **B.**
    As it is.
- **D7-A.
  Lowering `log.keep_days`: a question first.**
  - **A (taken).**
    Steps from 14 days; a choice under the value in effect asks first,
    since the prune it starts cannot be undone.
  - **B.**
    Saved at once, every value offered.
- **D8-A.
  `-stale-after`'s `fixed_by`: fixed in Block 2.**
  - **A (taken).**
    With the flag given, a `PUT` of a stale threshold is stored and no longer
    changes the value in effect, so that `in_effect` and `fixed_by` agree;
    the stored value takes effect at a start without the flag.
    A Go case shows it.
  - **B.**
    Left as it is.

### Taken for v1.1

The owner, 2026-11-29, after #505 and #508 merged:
"PLAN next revision" with five points (D1-C; a saved line that never goes;
what "the rooms follow at once" means; Alt+ArrowDown; D9 and one component),
then the answers at two TL;DR gates, and "PLAN++".
D9, asked at the completion gate of v1.0 (the Limits card's 24 h step read
"24 hr" where the Cube intervals' read "1 day"), is answered by D13 and D14.

- **D10-A.
  D1-C: the audit's and the finished commands' days.**
  - **A (taken).**
    Both rows; the server prunes the finished commands at a change of
    `commands.keep_days`, so that the row's question is true;
    the audit's row shown to holders of `settings` and `audit`.
  - **B.**
    The audit's row alone.
  - **C.**
    Neither.
- **D11-C.
  The saved line fades.**
  - **A.**
    It names the value and goes when its list is opened again.
  - **B.**
    As A, cleared at any key.
  - **C (taken).**
    A success fades after 5 s (`fader`, `RESULT_FADE_MS`);
    a failure stays until the next try.
- **D12-B.
  The text: "Saved: {value}."**
  - **A.**
    The effect with the value ("an open window's sign turns amber after 15
    min").
  - **B (taken).**
    "Saved: {value}." alone; "the rooms follow at once" goes.
- **D13-A.
  One label rule, the owner's, with the page's short units.**
  Minutes under an hour; hours up to and including 48 h;
  days and hours up to 366 days; years beyond.
  A value not whole in its unit (only one set through the API) takes the next
  unit down ("1 hr, 30 min", "2 days, 2 hr");
  a count of days reads in days up to 366, then in years;
  0 is the row's own word (Off, Forever).
  The units are the browser's short forms (`Intl.NumberFormat`,
  `unitDisplay: "short"`), as everywhere on the page:
  English "hr" is the same in the singular and the plural, as "min" is.
  - **A (taken).**
    The short forms ("24 hr", "2 yrs").
  - **B.**
    Long forms in the lists ("24 hours", "2 years").
- **D14-A.
  One shared list of steps.**
  - **A (taken).**
    `StepSelect` in `shared/`, both cards on it, and D10's rows;
    its allowed steps a callback (`allowed(n)`) read at each drawing,
    not only when the list opens: a list has no "opened" event,
    and on Windows the arrow keys move a closed list,
    which skips only the options disabled already.
  - **B.**
    Two rows, their labels aligned only.
- **D15-A.
  The Cube intervals take "Default (x)" first, as the Limits rows.**
  - **A (taken).**
    "Default (x)" first and sent as `null`, as the Limits rows.
  - **B.**
    As before, the default's step sent as `null`.
- **D16-A.
  A closed menu opens at the arrow keys.**
  - **A (taken).**
    At ArrowDown and Alt+ArrowDown on its summary,
    a `Picker` also at Alt+ArrowUp and F4, the focus on the chosen item,
    else the first (the menu button pattern).
  - **B.**
    At Alt+ArrowDown and F4 only.
- **D17-A.
  Home reads its rooms when it is shown.**
  - **A (taken).**
    Home shown reads the rooms and restarts the poll, the owner's proposal;
    the read at a limit's `change` stays, for a page that stays on Home
    (its stream is open, so its poll reads no rooms).
  - **B.**
    Home's read instead of the read at the `change`.
- **D18-A.
  One shared row.**
  - **A (taken).**
    `useSetRow(save, ask?)` in `shared/` gives each place of a row that saves
    at once what it draws: the control's value, change and busy state,
    the line with its fade, the question's buttons while a choice asks;
    `StepSelect` is drawn with it, and Announce's choice takes it.
    Save and Cancel as on the room tile's temperature are not taken for a list:
    a choice is one act, saved at once (AP UnsavedMarks, D6-A);
    the buttons are the question's, where a choice asks first.
  - **B.**
    `StepSelect` alone.

### Taken for v1.2

The owner, 2026-11-29, at the completion gate of v1.1's run:
"D19-B, as otherwise a user can simply clear the audit by setting it to a low
value", then "EXEC D19-B after the merge fix", and "D21-A", "D22-A".

- **D19-B.
  The server refuses `audit.keep_days` without `audit`.**
  - **A.**
    The page's rule alone: it shows the audit's row to holders of `audit`,
    and the API takes the key from any holder of `settings`.
  - **B (taken).**
    A `PUT` of `audit.keep_days` from a holder of `settings` without `audit` is
    refused, so that no one shortens, and so clears, a record they cannot read.
- **D21-A.
  Which keys: `audit.keep_days` alone.**
  - **A (taken).**
    The audit is the record of who did what.
  - **B.**
    `commands.keep_days` and `log.keep_days` too, whose rows say in part who did
    what.
- **D22-A.
  Where: on #528's branch, a commit of its own after Block 6's.**
  - **A (taken).**
    The page's rule and the server's land together; #528 named Blocks 6 and 7.
  - **B.**
    A pull request of its own after #528.

### What stays as it is

- The server's rules for these keys: their ranges, the default as `null`,
  the alert not under the warning, the prune at a lower `log.keep_days`.
- The window rule's refusal:
  its code `setting_alert_under_warning` came with Block 1,
  where a page first sent these settings.
- No unsaved marks on these rows (AP UnsavedMarks, D6-A).
- The native lists' keys: the owner's test of 2026-11-29 found that Firefox on
  Windows closes a list opened by Alt+ArrowDown itself, a plain list too,
  while Chrome keeps it open, and a probe on Massimo's page showed nothing of
  the page acting in between; Space opens a list in every browser.
- The other set-at-once lines (Users, Roles, Integrations), whose text names
  the new state.
- The roadmap: item 6 is pruned at this plan's retirement, by this session.
- Any retirement, a release.

## Analysis

Read on `main` at `merge: maint/0.17 into main, with +NOTE ErrorCodes v1.0`,
2026-11-27; for v1.1 at `merge(ErrorCodes/Block-7): …` (#510), 2026-11-29,
with a probe in headless Chromium against the fake Cube and the owner's tests
in Firefox and Chrome on Windows.

### The server

- **The keys.**
  `window_warn_after` and `window_alert_after` (`internal/store/settings.go`),
  defaults 5 min and 10 min (`internal/view/view.go`), range 1 min to 24 h,
  applied at once (`durationSettings` in `internal/server/settings_api.go`).
  `stale_after` (default 50 h) and `stale_after_wall` (24 h),
  range 1 h to 30 days, applied at once.
  `log.keep_days`: 0 to 3650, 0 keeping the log forever, default 30;
  a write prunes at once (`PruneEventsSoon`).
- **The rule.**
  The alert may not be under the warning; equal is allowed.
  A `PUT` is checked against the limits it leaves in effect,
  a key sent as `null` counting as its default;
  a refusal is a `400` in English.
- **The route.**
  `GET` and `PUT /api/v1/settings` need the capability `settings`:
  by default the owner's and the integration role's, not a manager's.
  A `PUT` takes any subset of keys.
  Each duration answers its value, default, value in effect and `fixed_by`,
  the flag that decides it instead (`Options.SettingsFixedBy`).
- **The Go tests** of the window limits are there (`TestWindowSettings`,
  `TestWindowTimes`).

### For Block 1: the Maintenance page

- **The pattern.**
  The Maintenance card (`src/maintenance/Maintenance.tsx`, `store.ts`):
  each Cube interval is a `Select` of steps saved at once (`useSetAtOnce`),
  its default sent as `null`, a refusal shown on a `ResultLine`,
  a hint line under the row;
  the region follows the stream's `change` events of its keys.
- **Who opens the page.**
  `systemOf` (`src/shared/me.ts`) and `hasSystem` (`login.js`),
  which must agree line for line,
  list the cards' capabilities and leave out `settings`;
  so a custom role with `settings` alone cannot open the page its rows are on
  (D6-A).
- **Where the limits take effect.**
  The page never reads them:
  the server writes each device's `window.warn_at` and `window.alert_at`,
  and the page compares them with its clock (`src/model/device.ts`).
  After a change the header's Cube entry follows at its next poll,
  but the tiles keep the old times until the rooms are read again,
  which nothing does while the stream is open (D5-A).
  The stale flags behave the same way.
- **Tests nearby:**
  `test_cube_intervals.py`, `test_maint_updates.py`,
  `test_refresh_now.py` (roles), `test_system_layout.py`,
  `test_parts_guard.py`, `test_rooms.py` (the window signs).
  #473 changes most of them and the kit's idioms:
  the new test file follows the kit as #473 leaves it.

### For Block 2: the rest of item 6

- **No row** for either stale threshold or `log.keep_days` today.
- **`-stale-after`** fixes both stale thresholds for a run
  (`cmd/massimo/serve.go`), and `GET` names it in `fixed_by`;
  but a `PUT` of either key still calls `SetStaleAfter` or `SetStaleAfterWall`,
  so the value in effect changes while `fixed_by` says the flag decides it
  (D8-A).
- **Lowering `log.keep_days`** prunes the log at once;
  the question of `shared/question.tsx` (`useAsk`, `Question`) is the shared
  element for asking first.

### For Block 3: the menus

- The header's Cube choice is the shared `Picker`, a `<details class="menu">`
  (`src/shared/menu.tsx`), not a list.
  Enter and Space open it; Alt+ArrowDown, ArrowDown, Alt+ArrowUp and F4 do
  nothing (proved in headless Chromium, and in Chrome on Windows,
  where ArrowDown scrolls the page),
  because `menuArrows` (`components.js`) returns while a menu is closed.
- `menuArrows` serves every menu: ☰, the sections menu, MORE, the `Picker`
  and the connect page's.
  `focusCurrent` (`menu.tsx`) puts the focus on a `Picker`'s chosen item.

### For Block 4: the two lists of steps

- **The saved line.**
  Each row's line is a fixed text (`limits.saved`, `limits.keepSaved`,
  `maint.intervalSaved`, `maint.announceSaved`), cleared only when Maintenance
  is shown again or at a sign-out.
  Proved: a second and a third save change nothing in the DOM,
  so nothing shows and a screen reader hears nothing.
  An empty `ResultLine` is `display:none`, so its status element leaves the
  accessibility tree.
  `fader` and `actionRunner({fade})` (`src/shared/action.ts`) take a success
  back after `RESULT_FADE_MS`, 5 s.
- **The two rows.**
  The Cube intervals (`Maintenance.tsx`): `intervalLabel`, composite,
  days from 24 h ("1 day"); no Default choice;
  their hint a loose `<p>` that the list does not name, an accessibility gap;
  a failed read not said.
  The Limits rows (`Limits.tsx`): `limitLabel`, hours up to 2 days ("24 hr");
  Default first; steps off (D4-A); the hint named by the list;
  read-only under a flag; the log's question.
  No other list on the page is a list of steps saved at once.
- **The page's labels** of how long something lasted (`fmtAge`, the stale
  entry) read minutes under an hour, hours under 48 h, days beyond;
  D13-A's rule keeps them and adds days and hours and years.

### For Block 5: Home and the poll

- Showing Home reads nothing today.
  The page polls every `poll` seconds (`app.js`, `poll`, `startPolling`):
  the header, the version, the log's sign, and the rooms only while the live
  updates are not connected; the stream's events read them otherwise,
  a limit's `change` among them (Block 1).
  `restartPolling` starts the poll again where it runs.

### For Block 6: the audit's and the commands' days

- `audit.keep_days`:
  0 to 3650, 0 for ever, default 365; a write prunes at once (`PruneEventsSoon`:
  the log, then the audit), logged as `audit_pruned`.
- `commands.keep_days`:
  0 to 3650, default 0, for ever; a write only stores it:
  the prune runs inside `AddCommand`, at most once an hour,
  at the next write request (`internal/store/commands.go`),
  removing finished commands older than the days with their steps and unlinking
  their audit rows.
  `docs/api-v1.md` says it "applies at once": not so.
- Both need `settings`; no page shows either.
  A custom role with `settings` but without `audit` could shorten a record it
  cannot read.
- The card's store holds one question (`limitAsk`; `settleAsk` finds the one row
  that asks), so each row's question must become its own first.

### For Block 7: the audit's days at the API

- `GET` and `PUT /api/v1/settings` need `settings` alone
  (`internal/server/server.go`); `putSettings` checks no capability per key.
  Since Block 6 the page shows the audit's row only to holders of `audit`
  as well, and says the API takes the key from any holder of `settings`.
- AP ErrorCodes' rule (`TestErrorCodes`): a refusal with `403` fails
  `go test` unless it refuses with a declared code;
  no page meets this one, since the page hides the row.
- By default the owner's role and the integration role hold both `settings`
  and `audit`; only a custom role can hold the one without the other.

## Implementation Plan

Blocks 1 to 5 are merged, as #505, #508, #523, #526 and #525.
Each block is one pull request against `main`:
Blocks 3, 4 and 5 on branches from `origin/main`, Block 6 on Block 4's branch
(#528), Block 7 a commit of its own on Block 6's branch (D22-A);
a second reader reads each block before its pull request;
the owner merges.

### Block 1: The window limits

- **Merged:**
  #505, 2026-11-28.
- **Goal:**
  the two window limits set on the Maintenance page, in a card of their own,
  and the tiles' window signs following a change at once (D2-A, D3-A, D4-A,
  D5-A, D6-A).
- **Changes:**
  1. A card of its own after the Maintenance card on the Maintenance page:
     its frame in `ui/partials/` with its title and help slot,
     its part drawn by the maintenance region (`src/maintenance/`),
     shown to whoever holds `settings`, as the intervals' rows are.
     Its title is "Limits", a name that holds once Block 2 adds its rows.
  2. Two rows, "Window open: warning after" and "Window open: alert after":
     each a `Select` saved at once, as the Cube intervals are,
     its steps 1, 2, 3, 5, 10, 15, 20, 30 and 45 min, 1, 2, 4, 8, 12 and 24 h,
     its first choice the default, named with its value and sent as `null`;
     a stored value that is no step shown as itself;
     a refusal on a `ResultLine`; a hint line under each row.
  3. The steps the server would refuse are disabled (D4-A):
     in the warning's row each step above the alert in effect,
     in the alert's row each step under the warning in effect,
     the default choice included; equal stays allowed.
  4. At a `change` of either key, whether made on this page or another,
     the page reads its rooms again (D5-A),
     through the load that `app.js` already has.
     The builder checks who receives the stream's `change` of a setting:
     where a page without `settings` does not,
     the block says so and leaves the server as it is.
  5. `settings` added to `systemOf` (`src/shared/me.ts`) and `hasSystem`
     (`login.js`), line for line (D6-A).
  6. The texts' keys in all six `ui/i18n/<lang>.json`,
     FR, IT, NL and PL machine-translated and marked.
- **Tests:**
  a new `tools/ui-test/test_window_limits.py`:
  the card's two rows show the values in effect;
  a step chosen sends the exact `PUT` body, held at its route,
  and the default sends `null`;
  the refused steps are disabled in both rows, equal allowed,
  the default choice disabled where its value would be refused;
  a refusal shows on the row's `ResultLine`;
  a role without `settings` sees no card;
  a custom role holding `settings` alone opens the Maintenance page and the card;
  an open window's sign on its room's tile follows a change of the warning
  without a reload (the `clock` marker, as the window signs' tests of
  `test_rooms.py` set it).
  The whole suite once in one case (`-k 1100-en`) on the committed tree,
  since the card adds a part to a page other files test.
- **Documents:**
  `docs/ui.md` (Maintenance: the card and its rows; Signs:
  a window sign follows a change of the limits; The stream:
  a `change` of a window limit reads the rooms again; How the page is built:
  the part); `docs/api-v1.md`, at a device's `window`:
  `warn_at` and `alert_at` follow a change of the limits at once,
  and a client reads the devices again to see it;
  the Maintenance page's screenshots retaken (`make ui-screenshots`).
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-serverlimits-window-limits.md`:
  "- The window limits, how long a window may stay open before its sign turns
  amber and then red, are set on the Maintenance page."
- **Commit:**
  `feat(ui): The window limits set on the Maintenance page`
- **Verification,** each by its exit code:
  `make ui`; `gofmt -l .` printing nothing;
  `go vet ./...` for linux, windows and darwin;
  `MASSIMO_ENV_FILE=/dev/null go test ./...`;
  `make cross-check`; `make ui-check`;
  `make ui-test` of the changed and new test files in all four cases,
  and of the whole suite in one case;
  `reflow.sh --check` on both documents;
  `changelog.sh check --staged --strict`;
  `GUIDELINES/shared/tools/check` before the push.

### Block 2: The stale thresholds and the log's days

- **Merged:**
  #508, 2026-11-28.
- **Goal:**
  the stale thresholds and `log.keep_days` set in the same card,
  a lower `log.keep_days` asked first,
  and a flag that fixes a stale threshold winning over a `PUT` (D1-A, D5-A,
  D7-A, D8-A).
- **Changes:**
  1. Server (D8-A, a commit of its own first):
     a `PUT` of `stale_after` or `stale_after_wall` while `fixed_by` names
     the flag is stored and not applied;
     `in_effect` stays the flag's, and the stored value takes effect at a
     start without the flag.
  2. Three rows in the card:
     "Radiator thermostat unreachable after", steps 12, 24 and 36 h, 50 h,
     3, 4, 5, 7, 14 and 30 days;
     "Wall thermostat unreachable after", steps 6, 12, 24, 36 and 48 h,
     3 and 7 days;
     "Keep the log", steps 14, 30, 60, 90, 180 and 365 days, 2, 5 and 10 years,
     and Forever (0).
     Each a `Select` saved at once, the default first and sent as `null`,
     a stored value that is no step shown as itself.
  3. A stale threshold that `fixed_by` names is shown read-only,
     its hint naming the flag.
  4. A `log.keep_days` choice under the value in effect asks first,
     with the shared `Question`, saying that the older entries go at once;
     No leaves the value as it was (D7-A).
     Forever and a higher choice are saved at once.
  5. At a `change` of a stale threshold the page reads its rooms again,
     as Block 1 does for the window limits (D5-A).
  6. The texts' keys in all six `ui/i18n/<lang>.json`.
- **Tests:**
  Go, `internal/server`: with `SettingsFixedBy` naming the stale thresholds,
  a `PUT` of each answers `200`, stores the value and leaves `in_effect`
  as the flag set it; without the flag it applies at once, as before.
  Seen failing before the change.
  UI, `test_window_limits.py`,
  renamed `test_limits.py` where the builder finds that clearer:
  the three rows' values and their exact `PUT` bodies;
  a fixed stale threshold read-only, its hint naming the flag;
  a lower log choice asking, No sending nothing, Yes sending the value;
  a higher one and Forever sent at once;
  a stale flag on a tile following a change of its threshold without a reload.
  The whole suite once in one case on the committed tree.
- **Documents:**
  `docs/ui.md` (Maintenance: the three rows, the question);
  `docs/api-v1.md` (settings: a key a flag fixes is stored and applies at a
  start without the flag);
  `README.md` at `-stale-after`, where its text says otherwise;
  the Maintenance page's screenshots retaken.
- **CHANGELOG:**
  `CHANGELOG.d/Fixed/claude-serverlimits-stale-after-fixed.md`:
  "- With `-stale-after` given,
  a stale threshold set through the API no longer changes the value in effect:
  the flag decides, as the settings say.";
  `CHANGELOG.d/Added/claude-serverlimits-stale-and-log.md`:
  "- The stale thresholds and the days the log keeps are set on the Maintenance
  page; a shorter log asks first."
- **Commits:**
  `fix(server): A stale threshold that -stale-after fixes stays the flag's`,
  then `feat(ui): The stale thresholds and the log's days set on the Maintenance page`.
- **Verification,** each by its exit code: as Block 1's,
  and `MASSIMO_TEST_SCALE=2 go test -race -count=1 ./internal/server`.

### Block 3: Menus open at the arrow keys

- **Goal:**
  a closed menu opens from its summary at the arrow keys, as the menu button
  pattern has it, the header's Cube choice among them (D16-A).
- **Changes:**
  1. `menuArrows` (`components.js`): on a closed menu,
     ArrowDown and Alt+ArrowDown on its summary open it and put the focus on its
     chosen item,
     else its first (`focusCurrent` of `shared/menu.tsx` for a `Picker`),
     with `preventDefault`, so that the page does not scroll;
     a `Picker` opens at Alt+ArrowUp and F4 too.
     An open menu's keys stay as they are.
  2. Every menu that `menuArrows` serves takes it: ☰, the sections menu,
     MORE, the `Picker` (the header's Cube choice) and the connect page's.
- **Tests:**
  the Cube choice opens at ArrowDown, Alt+ArrowDown, Alt+ArrowUp and F4,
  the focus on the chosen Cube and the page not scrolled;
  ☰ and MORE open at ArrowDown, the focus on the first item;
  Escape and a click outside close them as before;
  in the files that test the menus, which the builder names.
  The whole suite once in one case on the committed tree,
  since every page has menus.
- **Documents:**
  `docs/ui.md` (the header's Cube choice;
  the menus' keys and the `Dropdown` row).
- **CHANGELOG:**
  `CHANGELOG.d/Fixed/claude-serverlimits-menu-arrows.md`:
  "- A closed menu, the header's Cube choice among them,
  opens at the arrow keys."
- **Commit:**
  `fix(ui): A closed menu opens at the arrow keys`
- **Verification,** each by its exit code: as Block 1's.

### Block 4: One list of steps for the Maintenance page

- **Goal:**
  the Limits rows and the Cube intervals drawn by one shared list of steps on
  one shared row, with one label rule and a saved line that names its value
  and fades (D11-C, D12-B, D13-A, D14-A, D15-A, D18-A).
- **Changes:**
  1. `src/shared/duration.ts`:
     `durationLabel(seconds, zero)` and `daysLabel(days, zero)` by D13-A's rule,
     with the page's short units (`fmtUnit`);
     `intervalLabel` and `limitLabel` go, their callers on these.
  2. `useSetRow(save, ask?)` in `src/shared/`: the control's value,
     change and busy state (on `useSetAtOnce`); the line, "Saved:
     {value}." on a success, fading after `RESULT_FADE_MS` (`fader`),
     a failure staying until the next try; while a choice asks,
     the question's props (`Question` with `stay` and `off`);
     the empty line kept in the accessibility tree.
  3. `StepSelect` in `src/shared/steps.tsx`, drawn with `useSetRow`:
     the setting, its steps, its label kind, `allowed(n)` read at each drawing,
     its hint named by the list, read-only where `fixed_by` names a flag,
     `save(n | null)`, an optional ask;
     "Default ({label})" first and sent as `null`,
     a stored value that is no step listed as itself,
     the steps not allowed off, the default too.
  4. The five Limits rows and the four Cube intervals on `StepSelect`;
     the intervals take "Default (x)" first (D15-A),
     their hint now named by their list.
  5. Announce's choice on `useSetRow`, its line on the same rule.
  6. The texts: one "Saved: {value}." in six languages;
     `limits.saved`, `limits.keepSaved`, `maint.intervalSaved` and
     `maint.announceSaved` go, with "the rooms follow at once".
  7. `docs/ui.md`:
     Space opens a list in every browser;
     Firefox on Windows closes one opened by Alt+ArrowDown at once,
     its own behaviour.
- **Tests:**
  `test_limits.py`, `test_cube_intervals.py`,
  `test_maint_updates.py` and the Announce row's tests:
  the labels by the rule in EN and DE (24 h "24 hr", 50 h "2 days, 2 hr",
  730 days "2 yrs"); Default first for the intervals, sent as `null`;
  a save's line naming its value and gone after 5 s (the `clock` marker),
  a second save's line shown anew; a failure staying;
  each hint named by its list; `test_parts_guard.py`;
  the Go `TestSharedPartsKnowNoRegion` and `TestUIFileHeaders`.
  The whole suite once in one case on the committed tree.
- **Documents:**
  `docs/ui.md` (How the page is built: `StepSelect`, `useSetRow`,
  `duration.ts`; Maintenance and Limits; a list's keys);
  the Maintenance page's screenshots retaken.
- **CHANGELOG:**
  `CHANGELOG.d/Changed/claude-serverlimits-step-lists.md`:
  "- The Maintenance page's lists say the value they saved, and the line goes
  after a few seconds; their times read alike, and the Cube intervals offer
  their default first."
- **Commit:**
  `feat(ui): One list of steps for the Maintenance page's settings`
- **Verification,** each by its exit code: as Block 1's.

### Block 5: Home reads its rooms when it is shown

- **Goal:**
  Home shown after another page reads its rooms and restarts the poll,
  so that its tiles are fresh; the read at a limit's change stays (D17-A).
- **Changes:**
  1. When Home is shown from another page (its menu entry, its link,
     the browser's back), not at the page's start, which reads them already:
     `loadRooms()` and `restartPolling()` (`app.js`),
     so that the next poll comes a full interval later.
  2. Nothing else of the poll changes:
     while the stream is open it reads no rooms.
- **Tests:**
  Home shown after Maintenance reads the rooms once,
  and a room changed on the fake Cube meanwhile follows on its tile;
  the poll's next run an interval after (the `clock` marker);
  the page's start reading the rooms once, as before;
  the read counts of `test_shell_updates.py` still right;
  in the file the builder finds fits.
  The whole suite once in one case on the committed tree.
- **Documents:**
  `docs/ui.md` (the pages; the poll and the stream).
- **CHANGELOG:**
  `CHANGELOG.d/Changed/claude-serverlimits-home-reads-rooms.md`:
  "- Showing Home reads its rooms again,
  so that its tiles are fresh after time on another page."
- **Commit:**
  `feat(ui): Home reads its rooms when it is shown`
- **Verification,** each by its exit code: as Block 1's.

### Block 6: The audit's and the finished commands' days

- **Goal:**
  the days the audit and the finished commands are kept set in the Limits card,
  each asking before a shorter value,
  and a shorter `commands.keep_days` pruning at once,
  as the log's and the audit's do (D10-A).
- **Changes:**
  1. Store and server, a commit of its own first:
     a write of `commands.keep_days` prunes the finished commands at once
     (a store method called from the `PUT`, as `PruneEventsSoon` is for the log
     and the audit), not at the next command up to an hour later;
     `docs/api-v1.md`'s "applies at once" then holds.
  2. The card's question one per row (`limitAsk`, `settleAsk` by key),
     so that each row asks on its own.
  3. Two rows after "Keep the log", on `StepSelect`: "Keep the audit", steps 30,
     60, 90, 180 and 365 days, 2, 5 and 10 years, and Forever, default 365 days,
     shown to holders of `settings` and `audit`; "Keep finished commands",
     steps 14, 30, 60, 90, 180 and 365 days, 2, 5 and 10 years, and Forever,
     default Forever; a shorter choice in each asking first,
     saying that the older entries go at once.
  4. The texts in six languages.
- **Tests:**
  Go, `internal/store`: a shorter `commands.keep_days` removes at once the
  finished commands older than it, their steps with them,
  their audit rows unlinked; `internal/server`: the `PUT` does it;
  each seen failing before.
  UI, `test_limits.py`: both rows' steps and exact `PUT` bodies;
  a shorter choice asking in each row, the other row's question untouched;
  the audit's row hidden from a role holding `settings` without `audit`.
  The whole suite once in one case on the committed tree.
- **Documents:**
  `docs/ui.md` (Limits); `docs/api-v1.md` (`commands.keep_days`).
- **CHANGELOG:**
  `CHANGELOG.d/Fixed/claude-serverlimits-commands-pruned.md`:
  "- A shorter `commands.keep_days` removes the older finished commands at once,
  where it waited for the next command, up to an hour.";
  `CHANGELOG.d/Added/claude-serverlimits-audit-commands-days.md`:
  "- The days the audit and the finished commands are kept are set on the
  Maintenance page; a shorter time asks first."
- **Commits:**
  `fix(store): A shorter commands.keep_days prunes the finished commands at once`,
  then
  `feat(ui): The audit's and the finished commands' days set on the Maintenance page`.
- **Verification,** each by its exit code: as Block 2's.

### Block 7: The audit's days need the audit at the API too

- **Goal:**
  a `PUT` of `audit.keep_days` from a holder of `settings` without `audit`
  refused, so that no one clears the audit by a low value (D19-B, D21-A).
- **Changes:**
  1. `putSettings` (`internal/server/settings_api.go`): a write of
     `audit.keep_days`, a value or `null`, from a principal without `audit`
     is refused with `403` before any key of the request is written or
     audited, with a declared code (e.g. `setting_needs_capability`,
     its params the setting and the capability), its English text saying so.
  2. Its code in `internal/server/errcodes*.go`, its text in the six tables
     where the rule asks for one.
- **Tests:**
  Go, `internal/server`: a custom role holding `settings` without `audit`:
  the `PUT` of `audit.keep_days` refused with its code and nothing of the
  request written; another key of the same role taken;
  a holder of both taken; seen failing before.
- **Documents:**
  `docs/api-v1.md` (the setting, and the Error codes' row);
  `docs/ui.md` (Limits: the page's rule and the server's agree).
- **CHANGELOG:**
  `CHANGELOG.d/Security/claude-serverlimits-audit-days-need-audit.md`:
  "- Setting the days the audit keeps needs the capability audit too,
  so that a holder of settings alone cannot clear the audit."
- **Commit:**
  `fix(security:api): Setting the audit's days needs the audit capability too`
- **Verification,** each by its exit code:
  `gofmt -l .`; `go vet` for linux, windows and darwin;
  `MASSIMO_ENV_FILE=/dev/null go test ./internal/server ./internal/store`;
  `MASSIMO_TEST_SCALE=2 go test -race -count=1 ./internal/server`;
  `make ui` and `make ui-check` where a table changes;
  `reflow.sh --check` on both documents; `changelog.sh check --staged --strict`;
  `GUIDELINES/shared/tools/check`.

## Proposed commit message

The plan: `chore(aps): +ServerLimits v1.0`; the revisions:
`chore(aps): ServerLimits v1.1`, `chore(aps): ServerLimits v1.2`

Block 7:

```
fix(security:api): Setting the audit's days needs the audit capability too

AP ServerLimits v1.2, Block 7 (D19-B, D21-A): a PUT of audit.keep_days from a holder of settings without audit is refused, so that no one clears the audit by setting a low value.

Key changes:
- internal/server/settings_api.go: the audit's days need audit as well as settings, refused before any key is written
- internal/server: the refusal's code
- Tests: a role with settings alone refused, another key taken, a holder of both taken
- Docs: docs/api-v1.md, docs/ui.md; a Security fragment

The page already showed the audit's row only to holders of audit (Block 6); the server now holds the same rule.

Assisted-by: claude-code:claude-opus-5-5
```

Block 1:

```
feat(ui): The window limits set on the Maintenance page

AP ServerLimits v1.0, Block 1 (D2-A to D6-A): the two window limits, how long a window may stay open before its sign turns amber and then red, are set on the Maintenance page, in a card of their own, each a list of steps saved at once. The steps the server would refuse are disabled, so that the alert is never under the warning, and the page reads its rooms again at a change, so that the tiles' signs follow at once. A custom role holding settings may now open the page.

Key changes:
- internal/server/ui: the Limits card and its two rows; the rooms read again at a change of a window limit; settings in systemOf and hasSystem; the texts in six languages
- Tests: test_window_limits.py
- Docs: docs/ui.md, docs/api-v1.md, the Maintenance screenshots; an Added fragment

Assisted-by: claude-code:claude-opus-5-5
```

Block 2:

```
fix(server): A stale threshold that -stale-after fixes stays the flag's

AP ServerLimits v1.0, Block 2 (D8-A): with -stale-after given, a PUT of stale_after or stale_after_wall changed the value in effect while the settings named the flag as what decides it. It is now stored and applies at a start without the flag.

Key changes:
- internal/server/settings_api.go: a stale threshold a flag fixes is stored, not applied
- Tests: a PUT of each under the flag leaves in_effect as the flag set it
- Docs: docs/api-v1.md; a Fixed fragment

Assisted-by: claude-code:claude-opus-5-5
```

```
feat(ui): The stale thresholds and the log's days set on the Maintenance page

AP ServerLimits v1.0, Block 2 (D1-A, D5-A, D7-A): the Limits card takes the two stale thresholds and the days the log keeps, each a list of steps saved at once. A threshold that -stale-after fixes is shown read-only, a shorter log asks first since the prune cannot be undone, and the page reads its rooms again at a change of a threshold.

Key changes:
- internal/server/ui: three rows in the Limits card; the question before a shorter log; the texts in six languages
- Tests: the rows, the fixed threshold, the question, the stale flag following a change
- Docs: docs/ui.md, the Maintenance screenshots; an Added fragment

Assisted-by: claude-code:claude-opus-5-5
```

Block 3:

```
fix(ui): A closed menu opens at the arrow keys

AP ServerLimits v1.1, Block 3 (D16-A): a closed menu ignored the arrow keys, so the header's Cube choice, the main menu and MORE opened only at Enter or Space, and ArrowDown scrolled the page. A closed menu now opens from its summary at ArrowDown and Alt+ArrowDown, the Cube choice also at Alt+ArrowUp and F4, with the focus on the chosen item or the first.

Key changes:
- internal/server/ui/components.js: menuArrows opens a closed menu
- Tests: the Cube choice and the menus at each key
- Docs: docs/ui.md; a Fixed fragment

Assisted-by: claude-code:claude-opus-5-5
```

Block 4:

```
feat(ui): One list of steps for the Maintenance page's settings

AP ServerLimits v1.1, Block 4 (D11-C, D12-B, D13-A, D14-A, D15-A, D18-A): the Limits rows and the Cube intervals are drawn by one shared list of steps on one shared row. Their times read by one rule, the intervals offer their default first, and a save says "Saved:" with its value, a line that goes after five seconds, where the old line never went and a second save showed nothing new.

Key changes:
- internal/server/ui/src/shared: duration.ts, useSetRow and StepSelect
- internal/server/ui/src/maintenance: the Limits rows, the Cube intervals and Announce on them; the texts in six languages
- Tests: the labels, the defaults, the saved line and its fade
- Docs: docs/ui.md, the Maintenance screenshots; a Changed fragment

Assisted-by: claude-code:claude-opus-5-5
```

Block 5:

```
feat(ui): Home reads its rooms when it is shown

AP ServerLimits v1.1, Block 5 (D17-A): Home shown from another page reads its rooms and restarts the poll, so that its tiles are fresh after time spent elsewhere; the read at a limit's change stays for a page that stays on Home.

Key changes:
- internal/server/ui: Home's showing reads the rooms and restarts the poll
- Tests: the read at Home, the poll after it, the start's one read
- Docs: docs/ui.md; a Changed fragment

Assisted-by: claude-code:claude-opus-5-5
```

Block 6:

```
fix(store): A shorter commands.keep_days prunes the finished commands at once

AP ServerLimits v1.1, Block 6 (D10-A): a write of commands.keep_days only stored the setting, and the finished commands older than it went at the next command, up to an hour later, while the API's documents said it applied at once. A write now prunes them at once, as the log's and the audit's days do.

Key changes:
- internal/store, internal/server: the prune at a write of commands.keep_days
- Tests: the store's prune and the PUT's
- Docs: docs/api-v1.md; a Fixed fragment

Assisted-by: claude-code:claude-opus-5-5
```

```
feat(ui): The audit's and the finished commands' days set on the Maintenance page

AP ServerLimits v1.1, Block 6 (D10-A): the Limits card takes the days the audit and the finished commands are kept, each a list of steps asking before a shorter time, since what it removes cannot come back; the audit's row shows to those who may read the audit.

Key changes:
- internal/server/ui: two rows on StepSelect, one question per row; the texts in six languages
- Tests: the rows, their questions, the audit's row and its role
- Docs: docs/ui.md; an Added fragment

Assisted-by: claude-code:claude-opus-5-5
```

## Change History

- v1.0 (2026-11-27): first revision,
  from the owner's "PLAN D2's fix on `main`" and, at its TL;DR gate,
  "PLAN++ all A": D1-A to D8-A taken.
- v1.1 (2026-11-29): Blocks 3 to 6, from the owner's "PLAN next revision"
  after #505 and #508 merged, the answers at two TL;DR gates and "PLAN++":
  D10-A, D11-C, D12-B and D13-A to D18-A taken; D9 answered by D13 and D14;
  the native lists' Alt+ArrowDown found to be Firefox's own.
- v1.2 (2026-11-29): Block 7, from the owner's "D19-B" at the completion gate
  of v1.1's run and "EXEC D19-B after the merge fix": D19-B, D21-A and D22-A
  taken; Blocks 3 to 5 marked merged, Block 6 open as #528.
