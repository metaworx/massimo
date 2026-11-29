# AP CopiedDays v1.0: Days the copy sent

## TL;DR

The line under **Put into a room** says what the copy did with the week
programme: none of it sent where the device's already was the room's,
how many days were sent where some differed, the whole of it where all did;
where "the week programme for 0 of 7 days" read as "not sent".

- `put.copied` "… for {days} of 7 days" → three texts by `copied.days`:
  - 0 → `put.copiedNone`: already the room's, nothing sent
  - 1–6 → `put.copiedDays` (`.one`/`.other`, PL also `.few`/`.many`):
    n days sent, the rest already matched
  - 7 → `put.copiedAll`: the whole programme sent
- six i18n files; FR/IT/NL/PL machine-translated, marked by their file's note
- `test_pairing.py` → expects the text of the case it reaches
- `docs/ui.md`, `docs/api-v1.md` → `days` is the days that differed and were sent
- a `Fixed` fragment: the text shipped since v0.15.0-alpha.1
- onto `maint/0.17`, merged upward (D1)

### Blocks

1. Copy result: the programme's days said as what was sent

## Discussion

### What is asked

The owner, 2026-11-23, re-added a factory-reset WT into a room whose
programme is the factory programme:
every day already matched, `days` was 0,
and the line said "the week programme for 0 of 7 days",
which the owner read as "the programme was not sent".
The brief of 2026-11-29: make the message say what happened -
with 0, that the device's week programme already was the room's;
with 1 to 6, how many days were sent and that the others already matched;
with 7, that the whole programme was sent;
one key per case or a plural form; every key in all six languages.

### Open decisions

Each the owner's; the recommended option first.
Block 1 is written for the recommended options.

**D1. Branch.**
- **A (recommended):** `maint/0.17`, then merged upward into `main`:
  the text has shipped since v0.15.0-alpha.1 and 0.17 carries it,
  a fix for x.y targets `maint/<x.y>` (contract §3, "Branches and pull
  requests"), and the plan's own commits go there too (MaintBranch.D5-A).
- **B:** `main` only: 0.17 ships the misleading text.

**D2. The English wording** (Block 1, step 2).
- **A (recommended):** as written there:
  "The room's settings were copied" first, as now,
  then what of the programme, so that the three read as one family
  and `put.configSkipped.*` stay the texts where nothing was copied.
- **B:** the owner's own words, given at the gate.

**D3. The test of the three texts.**
- **A (recommended):** `test_pairing.py`'s check follows the three cases
  and checks the one the fake Cube reaches;
  `TestUI`'s key checks (`internal/server/ui_test.go`) hold the keys in all
  six languages, `.one` and `.other` for a `tn` key. Costs nothing more.
- **B:** a new case answers the PUT itself (`page.route`)
  with `days` 0, 3 and 7 and reads the line each time:
  all three branches in the page,
  at the cost of a case run four times (languages, widths) on a faked answer.

### What stays as it is

- The server: `copied.days` stays the number of days sent
  (`CopyCommands`, whose comment says so already).
- `put.configSkipped.*` replace the programme's text, as now.
- The repair's answer (`…/repair/config`): the page shows no days for it.

## Analysis

- **Where the text comes from:**
  `copiedText` (`internal/server/ui/src/shared/put.tsx:79-88`):
  `t("put.copied", { days: c.days ?? 0 })`, unless `config_skipped`.
- **What `days` is:**
  `CopyCommands` (`internal/cubeio/pairing.go`), step 4:
  one 0x10 per day of the room's programme that differs from the device's own
  (`RoomSettings.Days`), no command where no day differs;
  `Copied{Days: len(days)}`, 0 to 7.
  `Copied.add` sums it, but only the programme's step carries days.
- **With 0 the rest was still sent:**
  0x11 with the room's temperatures and 0x12 with its valve settings
  (steps 2 and 3) go out whatever the days;
  "The room's settings were copied" stays true,
  only the programme had nothing to send.
- **Shipped:**
  `pairing.copied` with the same text in v0.15.0-alpha.1 and v0.16.0-alpha.1,
  `put.copied` since "fix(ui): The pairing form keeps what is typed"
  (2026-11-20); a defect in a released version, so a `Fixed` fragment
  (COMMIT.md §5.2).
- **Plural:**
  `tn(key, n, params)` (`internal/server/ui/i18n.js:132`)
  takes `key.<form>` by `Intl.PluralRules`, else `key.other`, and fills `{n}`.
  For 1 to 6, DE, EN, FR, IT and NL need `one` and `other`;
  PL needs `one` (1), `few` (2-4) and `many` (5-6), and keeps `other`,
  as `credits.sum.*` does.
- **The test:**
  `test_pair_put_into_a_room_and_remove` (`tools/ui-test/test_pairing.py:184-194`)
  builds the expected text in the page with `t("put.copied", { days: c.days })`
  and asserts it in the row's outcome; it moves with the keys.
- **The app** (`app/`) shows no copy result: nothing there.

## Implementation Plan

The plan's registration, `chore(aps): +CopiedDays v1.0`,
onto `maint/0.17` and merged upward (D1-A);
the block on a branch from `origin/maint/0.17`,
its pull request into `maint/0.17`,
and after its merge `maint/0.17` merged upward into `main`.

### Block 1: Copy result

- **Goal:**
  the copy's line says whether the week programme needed sending,
  and how much of it was sent.
- **Changes:**
  1. `internal/server/ui/src/shared/put.tsx`, `copiedText`:
     the programme's text by `c.days`:
     0 → `t("put.copiedNone")`, 7 → `t("put.copiedAll")`,
     else `tn("put.copiedDays", days)`;
     its doc comment names the three.
  2. `internal/server/ui/i18n/<lang>.json` ×6:
     `put.copied` removed;
     `put.copiedNone`, `put.copiedDays.one`, `put.copiedDays.other`
     (PL also `.few` and `.many`) and `put.copiedAll` in its place.
     English (D2-A):
     - `put.copiedNone`: "The room's settings were copied; the device's week
       programme already was the room's, so none of it was sent."
     - `put.copiedDays.one`: "The room's settings were copied, and {n} day of
       the week programme; the rest of it already matched the room's."
     - `put.copiedDays.other`: "The room's settings were copied, and {n} days
       of the week programme; the rest of it already matched the room's."
     - `put.copiedAll`: "The room's settings were copied, and the whole week
       programme."

     German written as English is; FR, IT, NL and PL machine-translated,
     their files' `i18n.machineNote` marking them, as for every key there.
  3. `tools/ui-test/test_pairing.py:184-194`:
     the expected text by the same three cases, with `t` and `tn` in the page
     (D3-A).
  4. Docs:
     `docs/ui.md` ("the days of the programme copied" → the three cases);
     `docs/api-v1.md` (`days`: the days of the room's programme that differed
     from the device's and were sent, 0 where none did).
  5. `CHANGELOG.d/Fixed/claude-copied-days.md`: one bullet.
- **Verification:**
  - the six JSON files parse; `make ui` and `make ui-check` exit 0;
  - `make ui-test` for `test_pair_put_into_a_room_and_remove` alone,
    its four cases, on ports of its own
    (`PYTEST_ADDOPTS='test_pairing.py -k test_pair_put_into_a_room_and_remove'`);
  - `GUIDELINES/shared/tools/check` and `commit-msg.sh` on the commit;
  - the Go suite, `TestUI`'s key checks among it, left to CI
    (no Go file changes).

## Proposed commit message

The plan: `chore(aps): +CopiedDays v1.0`

Block 1:

```
fix(ui): The copy's line says which days of the week programme were sent

AP CopiedDays v1.0, Block 1 (D1-A, D2-A, D3-A): putting a thermostat into a room with the copy said "the week programme for 0 of 7 days" where the device's programme already was the room's, which read as the programme not sent. The line now says that none of it needed sending, how many days were sent and that the rest already matched, or that the whole programme was sent.

Key changes:
- internal/server/ui/src/shared/put.tsx: copiedText picks put.copiedNone, put.copiedDays by its plural, or put.copiedAll by copied.days
- internal/server/ui/i18n: the three texts in place of put.copied, in six languages, FR/IT/NL/PL machine-translated
- tools/ui-test/test_pairing.py: the outcome expected by the same three cases
- Docs: docs/ui.md, docs/api-v1.md (what days counts); a Fixed fragment

Assisted-by: claude-code:claude-opus-5-5
```

## Change History

- v1.0 (2026-11-29): first revision,
  from the brief of 2026-11-29 after the owner's question of 2026-11-23
  ("the week programme for 0 of 7 days"); D1 to D3 open.
