# AP OpenAlerts v1.2: Open alerts in the log

## TL;DR

The log gets a filter for its open alerts, and ☰ counts unseen and open;
a person settles an alert that nothing else settles, for everyone.

- level choice → last option **Open alerts**; "warnings" → "warnings and above" (D3-A)
- open alert → every unsettled one, seen ones without highlight (D2-B)
- ☰ and its Log entry → "2/5" unseen/open, "5" once all seen,
  none once all settled (D9-A)
- **Mark all as seen** → **Mark shown as seen** (D5-A);
  none shown → **Show all alerts** (D6-A)
- "this Cube" → amber, "all Cubes (3 more)", an empty view's button (D4-A, D11-A)
- **Settle** → a `settled` event at info, for everyone,
  only where nothing else settles (D10-B, D12-A);
  also a failed `command`, an `unconfirmed` write (D15-A), a `wall_reset` (D16-A)
- API → `GET /api/v1/log/alerts?seen=true&lines=true`,
  `POST /api/v1/log/alerts/{id}/settle` (`read`, D14-A)
- a Cube removed → its alerts go with it, as today; a test holds it (D13)

### Blocks

1. Battery: `docs/ui.md` says the battery alert by its level (a correction)
2. Settle: the alerts' `seen` and `lines`, the settle route, the `settled` kind
3. Open: the log's Open alerts, ☰'s two numbers, Mark shown as seen,
   Show all alerts, Settle
4. Hand: Settle for a failed command and an unconfirmed write too
5. Wall: Settle for a wall thermostat's mode reset too

## Discussion

### What the owner decided

The owner asked, after the battery fix of #479 (merged on 2026-11-27),
for a filter of the log's open alerts,
for "Mark all as seen" to mark only the alerts shown,
and for the button to read "Show all alerts" while none is shown.
The EVAL of 2026-11-27 (D2–D7) and its follow-ups settled:

- **D1-C** (before this plan, built in #479):
  a device's battery is an alert by the server's level, not by the Cube's flag;
  its `battery` event at warn once `low`, settled by the same device's next at `ok`;
  `weak` at info, no alert.
- **D2-B.**
  Open alerts are every unsettled alert,
  the seen ones listed without their highlight.
  ☰ and its Log entry show both numbers, unseen and open,
  and ☰'s sign stays until every alert is settled.
- **D3-A.**
  "Open alerts" is the last option of the level choice;
  the range choice and Older are hidden under it;
  "warnings" becomes "warnings and above", in all six languages.
- **D4-A.**
  `GET /api/v1/log/alerts?lines=true` gives each alert's line.
  The Cubes choice is respected:
  under Open alerts and "this Cube", the Cubes choice turns amber
  while other Cubes have open alerts,
  and the All Cubes option says it in words, "all Cubes (3 more)";
  where this Cube has none, the rows give way to
  "Check all Cubes for more alerts" with a button that sets All Cubes.
- **D5-A.**
  The button reads **Mark shown as seen**, and marks the alerts shown alone.
- **D6-A.**
  **Show all alerts** sets Open alerts and All Cubes,
  and clears the kind, the source or device, who and the text filter.
- **D7-A.**
  A plan of its own, on `main`, for 0.18.
- **D8-A** (before this plan): #479 had no plan.
- **D9-A.**
  ☰'s mark reads "2/5" for unseen/open, "5" alone once all are seen,
  nothing once all are settled;
  its tone is the worst open alert's;
  a screen reader hears "2 unseen of 5 open alerts".
  The Log entry of ☰'s menu shows the same.
- **D10-B.**
  Settling is once for all.
  A kind that no later event settles gets a **Settle**:
  the server writes a `settled` event at info,
  naming the line and the person,
  and that event settles it for everyone.
- **D11-A.**
  The server's own alerts show under All Cubes only,
  and count towards the Cubes choice's amber;
  where there is one Cube and so no Cubes choice,
  Open alerts shows them with the Cube's.
- **D12-A.**
  Only the kinds that nothing else settles can be settled by hand:
  a disconnect stays open until the Cube connects again.
- **D13** (the owner, with `PLAN++`):
  a disconnect is also settled by the Cube's removal.
  It is so today: the alerts cover the Cubes with a row in the store,
  and a removal takes the row (`deleteCube`),
  so every alert of a removed Cube leaves the list.
  Block 2 adds the test that holds it and says so in the API's documents.

### At the completion gate of v1.0

The run of Blocks 1–3 found alerts whose counterpart may never come.
On 2026-11-28 the owner answered:
"merge main into the branch, note the update on error messages on API refusals",
then `PLAN++ as recommended`:

- **D14-A.**
  `POST /api/v1/log/alerts/{id}/settle` needs `read`,
  the capability that shows the alert;
  the `settled` line names who settled it.
  It was the plan's own choice in v1.0, and the owner keeps it.
- **D15-A.**
  A failed `command` and an `unconfirmed` warning are settled by a person's Settle too,
  beside the later event that settles them today:
  a command never acknowledged again
  and a write other than a room's setpoint would stay open for good,
  and ☰'s mark with them (D2-B).
  A disconnect still has no Settle (D12-A).

Main, merged into the branch before Block 4, brought AP ErrorCodes' codes by area:
the settle's two codes sit in `errcodes_cubes.go` beside the log's,
their rows in `docs/api-v1.md` "Error codes" under the log's;
a malformed id's 400 stays without a code, as a bad `after`'s does.
Main also settles a `wall_reset` by its room's agreement (`wallAgreed`),
so it is no longer a kind a person settles.

### At the completion gate of v1.1

On 2026-11-29 the owner asked whether the run must coordinate with the tests
of the session "Let the log filter battery and wall-reset events",
and sent `PLAN++ D16-A push`:

- **D16-A.**
  A `wall_reset` is settled by a person's Settle too, beside its room's agreement:
  one whose room was put right within ten minutes, or that has no room,
  has no later line that settles it.
- **That session's work** is #500, merged into `maint/0.17` on 2026-11-28
  and upward into `main`; it is in the branch since main's first merge,
  and its tests (`wallreset_test.go`, `logalerts_test.go`) pass on the branch.
  No pull request of it is open, so the coordination is Block 5's:
  its rule `wallAgreed` stays, and its tests pass with Settle beside it.

### What stays as it is

- A person's marks: the preference `log.seen`, or the browser's own.
- What settles every other kind (`settleRules`).
- The devices' flag alerts, communication error and link error,
  which follow the device's state and are settled by no hand.
- The audit's lines, for a holder of `audit` only.

## Analysis

### The alerts today

`GET /api/v1/log/alerts` (`internal/server/logalerts.go`) lists the
warnings and errors of every Cube with a row and of the server
that no later event settles (`unsettled`, by `settleRules`),
and the devices' flags set now (`flagAlerts`),
leaving out what the signed-in person marked seen (`seenOf`).
A kind with neither `by` nor `ends` in `settleRules`,
or missing from it (`proxy_discarded`, `proxy_delete_refused`, `open_setup`,
also `wall_reset`), is settled by nothing:
only a person's mark hides it, for that person.

The page (`ui/src/log/alerts.ts`) asks at every poll (`app.js` `poll`
and `refresh`), keeps the unseen alerts in `logAlerts`,
highlights their lines (`levelOf`) and hands ☰ one count and a tone
(`MassimoParts.chrome.log(count, tone)`, `ui/src/chrome/`).
**Mark all as seen** (`markAllLogSeen`) moves the mark `all`
up to the newest alert, so it marks every alert, shown or not.

The log's lines (`ui/src/log/store.ts`) come from `GET /api/v1/log`
or a Cube's `…/log`, by the level, kind, source or device, who and range;
none of them asks for "unsettled".

### The answer

With `seen=true` the route lists the alerts the person marked too,
each with `"seen": true` or `false`, so that the page counts both numbers;
a browser without a user still applies its own marks.
With `lines=true` each alert carries `line`,
its event as `GET /api/v1/log` lists it,
so that the page draws the open alerts from one answer, of every Cube at once,
however old their lines are.
An alert of a kind that only a person settles carries `"settle": true`.
The worst `level` is that of the alerts listed.

### The settle

`POST /api/v1/log/alerts/{id}/settle` finds the open alert of that id
in the person's alerts (`logAlerts`);
it refuses one there is not (404) and one of a kind that something else
settles (409, D12-A), each with a code declared in `errcodes.go`
(AP ErrorCodes).
It writes `settled`, at info, with `line` (the alert's id) and the alert's `kind`
in its summary, into the log the alert is in:
the Cube's (`emitBy`) or the server's (`logServer`),
so that `unsettled`'s rule of the same Cube holds,
and with the person named, as every person's action is.
`unsettled` settles an alert whose kind has neither `by` nor `ends`
by a later `settled` whose `line` is its id;
`logAlerts` reads the `settled` events where any line is of such a kind.
`settled` joins `eventKinds` and `LOG_KINDS` (`TestLogKinds`)
and has its text in the log's line (`eventline.go`, the page's kinds).

### The page

Open alerts is a level, `open`, beside `debug`, `info` and `warn`:
under it the log draws the alerts' lines (`?seen=true&lines=true`)
through the other choices (Cubes, kind, source or device, who, the text),
newest first, the unseen highlighted with **Mark seen**,
the seen ones plain; the range choice and Older are hidden.
The list follows the alerts' loads: every poll, as today,
and after a mark or a settle.
Under "this Cube" the server's lines and the other Cubes' are left out
(D11-A) and counted for the amber and the option's words.
☰'s numbers come from the same answer:
unseen are those neither the server nor the browser has marked.
**Mark shown as seen** marks the unseen alerts among the lines the log
has drawn for its choices, one by one (`lines` of `log.seen`),
not the mark `all`, which would take the ones not shown.
**Show all alerts** takes its place while no unseen alert is drawn
and open alerts exist that the log does not show,
that is, unless it shows Open alerts under All Cubes with no other choice.

### Alerts whose counterpart may never come (D15-A)

`settleRules` gives `command` a counterpart, the same command key
acknowledged for the same device (`sameCommand`),
and `unconfirmed` one, a later re-send to the same room that every member shows
(`resendSettles`).
A command that is never sent again, a device's write other than a room's setpoint,
and a re-send that never comes leave the alert open for good.
A rule's `hand` lets a person settle it as well:
`bySettle` becomes the kinds with `hand`, or with neither `by` nor `ends`;
`unsettled` takes a `settled` line naming the alert for them too,
and its counterpart as before, whichever comes first.
The alert carries `settle`, which the page's Settle already follows,
so the page needs no change of its own.
A `wall_reset` is the same since main's `wallAgreed` (D16-A):
its counterpart is its room's agreement after the reset,
which a room put right early, or no room, never gives.

## Implementation Plan

The five blocks go onto one branch, `claude/open-alerts` from `origin/main`,
and one pull request onto `main`, which the owner merges;
its title and body in commit form (`merge(OpenAlerts/Blocks-1-5): …`).
Main is merged into the branch before Block 4 (the owner, 2026-11-28),
and again before the pull request where it has moved.
The plan's own commit goes onto `main` first, no branch, no pull request
(0.18; `maint/0.17` takes none of it).
Deviations from the plan go into one NOTE for the run (AGENTS.md §5.4).
Every test uses the fake Cube or the store with `MASSIMO_ENV_FILE=/dev/null`;
placeholders only (`KEQ0000000`, `0a0101`).
UI tests run on free ports, the four cases 1100-de, 1100-en, 390-de, 390-en,
for the files touched; the full suites are CI's.

### Block 1: Battery

- **Goal:**
  `docs/ui.md` "Log" says the battery alert as #479 built it (D1-C);
  it still says "battery warning while the device has them".
- **Changes:**
  1. `docs/ui.md`, "Log":
     the alerts' list says a device's battery `low` until its level is ok again,
     by new batteries marked or the server's rules;
     the state line's **battery warning** stays as it is, the flag's change,
     at info and no alert;
     the document's version raised, with its trailer.
- **Tests:** none (a document).
- **CHANGELOG:** none (`docs/**` is not shipped).
- **Commit:**
  `docs(ui): The log's battery alert goes by the level`
- **Verification:** `GUIDELINES/shared/tools/check` exits 0.

### Block 2: Settle

- **Goal:**
  the alerts' answer gives both numbers and the lines,
  and a person settles an alert that nothing else settles,
  for everyone (D2-B, D4-A, D10-B, D12-A, D13, D14-A).
- **Changes:**
  1. `internal/server/logalerts.go`:
     `seen=true` and `lines=true` on `GET /api/v1/log/alerts`;
     `logAlert` gains `seen`, `settle` and `line`;
     `unsettled` settles a kind with neither `by` nor `ends`
     by a later `settled` whose `line` is its id;
     `logAlerts` reads the `settled` events where one is needed;
     the header comment says so.
  2. The route `POST /api/v1/log/alerts/{id}/settle` (`read`):
     404 for an id that is no open alert of the person's,
     409 for a kind something else settles,
     each through `refuse` with its code declared in `errcodes.go`
     and its `err.<code>` in all six `ui/i18n/<lang>.json`;
     the `settled` event at info into the alert's log, the person named;
     200 `{"ok": true}`.
  3. `internal/server/log.go` `eventKinds`, `ui/src/log/kinds.ts`
     `LOG_KINDS` and `LOG_KIND_SOURCE`: `settled`;
     its line's text (`eventline.go`, the page's kind texts in all six).
- **Tests** (`internal/server`), each seen failing before the change:
  - `TestLogAlertsSeenAndLines`: `seen=true` lists a marked alert with
    `seen: true` beside an unmarked one; `lines=true` carries each alert's line
    as `GET /api/v1/log` lists it; `settle` on `proxy_discarded` alone.
  - `TestLogAlertSettle`: a `proxy_discarded` and an `open_setup` settled by
    the route leave the alerts of the person who settled and of another user;
    the `settled` line is at info, in the alert's log, with `line`, `kind`
    and the person; a `disconnected` answers 409, an unknown id 404,
    an audit line for a person without `audit` 404.
  - `TestSettledSettles`: a unit test of `unsettled` with `settled` lines,
    one naming another id, one before the alert.
  - `TestLogAlertsCubeRemoved` (D13): a removed Cube's `disconnected`
    leaves the alerts.
  - `TestOpenAPICoversRoutes`, the capability table's test and `TestLogKinds`
    pass with the new route and kind.
- **Documents:**
  `docs/api-v1.md` "GET /api/v1/log/alerts" (`seen`, `lines`, `settle`,
  the settle row of the table, a removed Cube) and a section for the settle route,
  the capability table's `read` row;
  the OpenAPI file; `ui/src/api.d.ts` regenerated.
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-open-alerts-settle.md`:
  "API: an alert that nothing else settles is settled by a person,
  for everyone (`POST /api/v1/log/alerts/{id}/settle`);
  the alerts list the seen ones and their lines on request."
- **Commit:**
  `feat(api/log-alerts): A person settles an alert nothing else settles`
- **Verification,** each by its exit code: `make ui`;
  `MASSIMO_ENV_FILE=/dev/null go test ./internal/server/...`;
  `gofmt -l .` prints nothing;
  `go vet ./... && GOOS=windows go vet ./... && GOOS=darwin go vet ./...`;
  `make ui-check`; `make cross-check`; `GUIDELINES/shared/tools/check`.

### Block 3: Open

- **Goal:**
  the log's Open alerts, ☰'s two numbers, Mark shown as seen,
  Show all alerts and Settle (D2-B, D3-A, D4-A, D5-A, D6-A, D9-A, D10-B, D11-A).
- **Changes:**
  1. `ui/src/log/alerts.ts`:
     asks with `seen=true` (and `lines=true` while the log shows Open alerts);
     keeps every open alert with whether it is seen,
     the highlights for the unseen alone;
     hands ☰ unseen, open and the worst open alert's tone;
     `markShownLogSeen` in place of `markAllLogSeen`;
     `settleLogAlert(id)`, the alerts loaded again after it,
     a refusal on the message line.
  2. `ui/src/log/choices.ts`, `Log.tsx`, `store.ts`, `state.ts`:
     the level `open`, last, "Open alerts"; "warnings and above";
     under it the alerts' lines through the other choices,
     the range choice and Older hidden;
     under "this Cube" the other Cubes' and the server's left out,
     the Cubes choice amber and its option "all Cubes (n more)",
     and with none of this Cube's
     "Check all Cubes for more alerts" with its button;
     with one Cube, the server's shown with the Cube's (D11-A);
     **Mark shown as seen**, or **Show all alerts** where no unseen alert is
     drawn and the log does not show them all;
     **Clear** back to info.
  3. `ui/src/log/Line.tsx`: **Settle** beside **Mark seen** on an alert with `settle`.
  4. `ui/src/chrome/`: `MassimoParts.chrome.log(unseen, open, tone)`;
     ☰'s mark "2/5", "5", or none, and its Log entry alike,
     with the screen reader's words.
  5. `ui/i18n/<lang>.json`, all six (FR/IT/NL/PL machine-translated):
     the new texts, "warnings and above".
- **Tests** (`tools/ui-test/test_log_alerts.py`, the four cases),
  each seen failing before the change:
  - Open alerts lists a seen alert plain and an unseen one highlighted,
    the range choice and Older hidden.
  - ☰ and its Log entry read "1/2", then "2" after Mark seen,
    and lose the mark once both are settled.
  - Mark shown as seen under a kind chosen leaves another kind's alert unseen;
    Show all alerts then sets Open alerts and All Cubes and clears the kind.
  - Under "this Cube" with another Cube's alert: the Cubes choice amber,
    its option's words, the empty view's text, and its button sets All Cubes.
  - Settle on a `proxy_discarded` line removes it from Open alerts,
    and no Settle on a `disconnected` line.
- **Documents:**
  `docs/ui.md` "Log" (Open alerts, the two numbers, the buttons, Settle)
  and its chrome rows (`chrome.log`);
  `docs/ui-testing.md` where a helper is added.
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-open-alerts-log.md`:
  "The log shows its open alerts, ☰ counts the unseen and the open ones,
  Mark shown as seen marks the alerts shown, and Settle settles one that
  nothing else does."
- **Commit:**
  `feat(ui/log): The log's open alerts, and ☰ counts unseen and open`
- **Verification,** each by its exit code: `make ui`; `make ui-check`;
  `MASSIMO_ENV_FILE=/dev/null go test ./internal/server/...`;
  `gofmt -l .` prints nothing;
  `go vet ./... && GOOS=windows go vet ./... && GOOS=darwin go vet ./...`;
  `make cross-check`;
  `test_log_alerts.py`, `test_log.py` and `test_chrome*.py` in the four cases;
  `GUIDELINES/shared/tools/check`.

### Block 4: Hand

- **Goal:**
  a failed `command` and an `unconfirmed` warning are settled by a person's Settle,
  for everyone, beside their counterpart (D15-A).
- **Changes:**
  1. `internal/server/logalerts.go`:
     `settleRule` gains `hand`; `command` and `unconfirmed` have it;
     `bySettle` takes it; the header comment, `settleRules`' and the two rules' say so.
- **Tests** (`internal/server`), each seen failing before the change:
  - `TestLogAlertSettle`: a failed `command` and an `unconfirmed` warning
    carry `settle`, are settled by the route and leave the alerts;
    a `disconnected` still answers 409.
  - `TestSettledSettles`: a `command` alert settled by a `settled` line naming it,
    and one settled by its counterpart as before.
- **Documents:**
  `docs/api-v1.md` (the settling table's `command` and `unconfirmed` rows,
  the settle route's kinds), the OpenAPI file's settle description;
  `docs/ui.md` "Log" (Settle on a failed command and an unconfirmed write;
  no longer "stays open").
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-open-alerts-settle.md` names them
  (the same release's bullet, not a second one).
- **Commit:**
  `feat(api/log-alerts): A failed command and an unconfirmed write are settled by hand too`
- **Verification,** each by its exit code: `make ui`;
  `MASSIMO_ENV_FILE=/dev/null go test ./internal/server/...`;
  `gofmt -l .` prints nothing;
  `go vet ./... && GOOS=windows go vet ./... && GOOS=darwin go vet ./...`;
  `make ui-check`; `make cross-check`;
  `test_log_alerts.py` in the four cases;
  `GUIDELINES/shared/tools/check`.

### Block 5: Wall

- **Goal:**
  a `wall_reset` is settled by a person's Settle, for everyone,
  beside its room's agreement (D16-A).
- **Changes:**
  1. `internal/server/logalerts.go`: `wall_reset` gains `hand`;
     its rule's comment, and `wallreset.go`'s, say so.
- **Tests** (`internal/server`), each seen failing before the change:
  - `TestLogAlertSettle`: a `wall_reset` carries `settle`,
    the route settles it and it leaves the alerts.
  - `TestSettledSettles`: a `wall_reset` settled by a `settled` line naming it.
  - #500's tests of the rule pass as they are:
    a `wall_reset` still settled by its room's agreement.
- **Documents:**
  `docs/api-v1.md` (the settling table's `wall_reset` row, the settle route's kinds),
  the OpenAPI file's settle description; `docs/ui.md` "Log"
  (Settle on a wall thermostat's mode reset).
- **CHANGELOG:**
  `CHANGELOG.d/Added/claude-open-alerts-settle.md` names it.
- **Commit:**
  `feat(api/log-alerts): A wall thermostat's mode reset is settled by hand too`
- **Verification,** each by its exit code: `make ui`;
  `MASSIMO_ENV_FILE=/dev/null go test ./internal/server/...`;
  `gofmt -l .` prints nothing;
  `go vet ./... && GOOS=windows go vet ./... && GOOS=darwin go vet ./...`;
  `make cross-check`; `go run ./tools/apitypes -check`;
  `test_log_alerts.py` in the four cases;
  `GUIDELINES/shared/tools/check`.

## Proposed commit message

The plan's own, onto `main`:
`chore(aps): +OpenAlerts v1.0`,
its trailer
`File-revision-v1: GUIDELINES/wip/2026-11-27_22-01_AP_OpenAlerts_open_alerts_in_the_log.md::v1.0::2026-11-27::All::first revision`.

Block 2:

```
feat(api/log-alerts): A person settles an alert nothing else settles

For AP OpenAlerts v1.0, Block 2 (D2-B, D4-A, D10-B, D12-A, D13, D14-A): an alert that no later event settles is settled by a person's settle, for everyone, as a settled line in its log; the alerts' answer lists the seen ones and their lines on request, for the page's Open alerts.

Key changes:
- internal/server: GET /api/v1/log/alerts with seen and lines; POST /api/v1/log/alerts/{id}/settle; the settled kind.
- Tests: TestLogAlertsSeenAndLines, TestLogAlertSettle, TestSettledSettles, TestLogAlertsCubeRemoved.
- Docs: docs/api-v1.md, the OpenAPI file, api.d.ts; an Added fragment.

Assisted-by: claude-code:claude-opus-5-5
```

Blocks 1, 3, 4 and 5: as their **Commit** lines,
each with its Key changes and the same trailer.

This revision's own, on the branch before Block 4:
`chore(aps): +OpenAlerts v1.1`,
its trailer
`File-revision-v1: GUIDELINES/wip/2026-11-27_22-01_AP_OpenAlerts_open_alerts_in_the_log.md::v1.1::2026-11-28::All::D14-A kept, D15-A and Block 4`.

v1.2's own, on the branch before Block 5:
`chore(aps): +OpenAlerts v1.2`,
its trailer
`File-revision-v1: GUIDELINES/wip/2026-11-27_22-01_AP_OpenAlerts_open_alerts_in_the_log.md::v1.2::2026-11-29::All::D16-A and Block 5`.

## Change History

- v1.0 (2026-11-27): first revision,
  from the owner's answers to the EVAL of 2026-11-27
  (D2-B, D3-A, D4-A, D5-A, D7-A) and its follow-ups (D6-A, D9-A, D10-B,
  D11-A, D12-A), and `PLAN++ as recommended` with the Cube's removal (D13);
  D14-A the plan's own choice.
- v1.1 (2026-11-28): at v1.0's completion gate the owner kept D14-A
  and took D15-A with `PLAN++ as recommended`:
  Block 4, a failed command and an unconfirmed write settled by hand too;
  main merged into the branch first, with AP ErrorCodes' codes by area
  and a `wall_reset` settled by its room's agreement.
- v1.2 (2026-11-29): at v1.1's completion gate the owner took D16-A
  with `PLAN++ D16-A push`:
  Block 5, a `wall_reset` settled by hand too, beside #500's rule;
  then the push and the pull request.
