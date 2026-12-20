# AP AlertsStored v1.1: Open alerts kept on the row

## TL;DR

The log's alert list works out at every read which warnings are still open,
from the newest thousand warnings and the newest thousand lines of each settling
kind, so a flood of warnings can push an older open alert out of the list,
and a busy settling kind can leave a settled alert open.
This plan stores the state on the log's row when the settling line is written,
and the list reads only the open rows.

- today: scan 1000 (`alertScan`) + 1000 per settling kind (`settleScan`),
  derived at each read → an older open alert drops out; a settled one can stay
- after: `log.settled_by_id`,
  set in the transaction that writes the settling line;
  a partial index on the open rows; no scan limit
- timed alerts (`ends`), the person's settle and who may settle or see an
  alert stay as they are
- a migration with a down part, a backfill that runs the current rules once
- ships in 0.20, not in 0.19 nor in a maintenance branch (D1-A to D4-A taken)
- nothing is built before the owner says `EXEC`; the whole Go suite is CI's
- open: D5 (the migration's number)

### Blocks

1. Store: the column, the index, the settle at write time, the backfill
2. Alerts: the list reads the open rows, the scan limits go
3. Docs: the store's and the API's text

## Discussion

### Where this comes from

The evaluation of 2026-12-17 after the merge of #766,
on the second factor's reset alert: whether an older open alert,
such as a reset that only an auditor settles,
can drop out of the alert list after a flood of warnings.
It can, by the code (Analysis).
The owner has said what is wanted (the list must not forget an open alert),
not how; the options below are the plan's.

### Decided at v1.1

The owner, 2026-12-17: D1-A, D2-A, D3-A and D4-A, as recommended below.
Release (the owner, 2026-12-20): 0.20.
The change touches the store, so it is no fix for 0.17, 0.18 or the 0.19 line,
and nothing of it goes to a maintenance branch.
Its migration then belongs to 0.20, not to 0.19's block (02xx) that v1.0 named;
the rule is D5, new.

- **D5.
  Which number does the migration take?**
  - **A (recommended).**
    The 0.20 migrations start a block of their own after Apartments' 03xx: 04xx,
    and this plan's migration is the first, 0400.
    The blocks so far are one per release line (01xx for 0.18, 02xx for 0.19,
    03xx for Apartments), and a block of its own keeps 0.20's numbers apart
    from branches that are still open on the lower ones.
  - B.
    The next free number after the highest on `main` when Block 1 is built.
  - C.
    Another block, which the owner names.
  - The rule of the blocks is written in no tracked document but plans (AP
    MobileApp and AP SecondFactor mention it in passing); `docs/store.md`
    names only "0.19's block".
  - Block 1 waits for the answer to D5 and for `EXEC`.

### Asked at v1.0

Asked at v1.0 and taken at v1.1 (D1-A, D2-A, D3-A, D4-A):

Each with its recommendation first.

- **D1.
  Where does the open or settled state of an alert live?**
  - **A (recommended).**
    On the log's row: a column `settled_by_id`,
    the id of the line that settled it, empty while open;
    written in the same store transaction that writes the settling line,
    so that the rules are applied once, at write time;
    a partial index on the open rows; a migration,
    and a backfill of the existing rows by running today's rules once.
    The list then reads the open rows alone, with no scan limit.
    Why: the answer no longer depends on how much else was logged, a read is
    one indexed query instead of up to a dozen scans that decode JSON, and the
    rules run once per written line instead of once per poll.
    The column holds the id and not a time, since the rules compare ids (an
    alert is settled by a line logged after it, whatever the clocks say, "AP
    ClockWakeup v1.1, Block 5") and the id names the line for anyone who asks
    what settled it.
  - **B, not chosen.**
    No schema change: read every warning of the log in batches until it is
    exhausted, and every settling line the same way.
    It is correct and small,
    but a read costs the log's size (30 days by default,
    more where `log.keep_days` is larger or 0),
    every poll of every open page pays it, and the work grows with the log,
    not with the alerts.
  - **C, not chosen.**
    Per-kind caps in place of one,
    so that one noisy kind cannot push out another.
    It is still a cap: a kind that is noisy enough loses its own older alerts,
    and the settling reads keep theirs.
- **D2.
  Does `settleScan` go too?**
  - **A (recommended): yes.**
    With D1-A a settling line settles at the moment it is written, and nothing
    reads settling lines afterwards, so there is nothing to bound.
  - B, not chosen: keep it for the backfill's reads.
    A backfill that sees only the newest 1000 lines of a settling kind would
    leave settled alerts open where the live rule closes them, so the backfill
    reads in pages to the end of the log and a cap would be wrong there.
- **D3.
  What does the migration do to the file's readers, and to a restore?**
  - **A (recommended).**
    The migration raises `min_reader` to its own number,
    as 0201 and 0202 did where an older binary would write what this one reads
    wrongly:
    a binary for 203 writes warnings and settling lines without the state,
    and the rows it wrote would then be open for ever in the new binary's list.
    It comes with a down part (the rule after 0201:
    every migration above 201 has one) that drops the index and the column
    and loses only the stored state, which the older binary derives itself.
    `massimo store downgrade` and the rollback of `massimo update` take the
    file back as they do for 0201 and 0202.
  - B, not chosen.
    Additive, `min_reader` stays 202, and the writer advances a watermark (the
    highest id the rules have been applied to, a settings row); a start finds
    rows past it, which an older binary wrote, and applies the rules to them.
    A rollback to a binary of 202 stays a plain rollback, at the price of a
    second path that runs at every start and has to be proved to give the same
    answer as the write-time one.
  - C, not chosen.
    Additive and no catch-up, as 0203 accepted for a date:
    after a rollback and back,
    an alert that the older binary's lines settled stays open.
    Here that is a wrong alert, not an old date.
  - **Common to A, B and C:**
    a restore by scope of `history` replaces the log whole after the backup's
    store was migrated on a copy (as `Restore` does today),
    so the rows arrive with the column empty or with the backup's own;
    the restore then runs the same backfill over what it restored,
    so that the live state matches the restored log.
    A restore of a backup from before the column is covered by that, and Block
    1's tests say it.
- **D4.
  Does the answer of `GET /api/v1/log/alerts` page?**
  - **A (recommended).**
    `limit` (default and at most 1000) and `before` (the id of the oldest alert
    already read), newest first, and `more: true` where the page was cut;
    `level`, the worst level, is of all the open alerts the reader sees,
    not of the page.
    Without it a flood of open alerts,
    such as thousands of failed sign-ins that nobody has settled,
    is an answer of unbounded size, which every open page polls.
    A reader that sends no `limit` gets the newest 1000,
    as today's list has at most,
    and the log's alert view says "and older ones" where `more` is set.
  - B, not chosen: no paging, the whole list.
    It is the simplest, and the worst case is an unbounded answer.

### What is settled

- The person's settle (`POST /api/v1/log/alerts/{id}/settle`, `bySettle`,
  `settledBy`) and the rights of who may settle an alert and which audit lines a
  reader sees (`signInRights`, `factorResetSettles`, `audit`) stay as they are:
  they are about the reader, the state is about the line.
  The stored state is the same for everyone, as a settle already holds "for
  everyone" (`settlingLines`' comment, D10-A of AP FailedSignIns).
- Timed alerts (`ends`: `hold`,
  `locked_out`) stay computed at read time on the open rows,
  since whether they have ended depends on the time of the read.
  They stay open rows in the index until the log's pruning removes them, which
  `log.keep_days` bounds; Block 1 measures how many a busy box has.
- The reset banner and the My profile line read by kind (`factorResetsOf`,
  `lastFactorResetOf`);
  their lookup of a user is by the name in the line's JSON, in Go, as now.
  They read the open state from the row, and `namedLines` reads its rows in
  pages to the end in place of the first 1000, which the `since` of the
  account's creation already keeps small.
- A device's flag alerts (`flagAlerts`,
  from the newest `flagScan` = 200 state lines of the device) are another
  derivation with another limit and another cause; they stay,
  and a later plan may take them.

### Not in this plan

- The log page's own search over the lines it has loaded, and what the log
  filters by in SQL; this plan changes the alert list only.
- Any new settle rule, and any change of who may settle what.

## Analysis

Read on `origin/main` of 2026-12-17, "merge(UiCleanup/Block-9):
Every icon-only button shows its name in a tooltip (#778)".
Paths are under `internal/` unless they say otherwise.

### How the list is worked out today

`logAlerts` (`server/logalerts.go`):

1. Reads the newest `alertScan = 1000` lines at warn or above, of the server
   and of every Cube that has a store row (`storedLog` with `minLevel: warn`,
   `limit: alertScan`).
   `store.Events` takes a walk for each Cube and the server's,
   each at most `limit`,
   merges them by id and keeps the newest `limit` of the whole.
   `store.MaxEventsPage` is 1000, so the constant is also the largest page.
   The reader's visibility applies: audit lines only for a holder of `audit`.
2. For a holder of `users` or `guests` without `audit`,
   adds the failed sign-ins they may settle, read apart (`namedLines`,
   newest 1000 of the kind).
3. Reads the settling lines (`settlingLines`):
   for every kind that any of the lines read names in its rule's `by`,
   and `settled` where a kind is settled by a person,
   the newest `settleScan = 1000` of that kind after the id of the oldest line
   read, at any level (one query for each kind).
4. `unsettled` decides in Go which of the lines are open: not past its `ends`,
   and no later line (by id) of the same Cube settles it by `settledBy` or by
   its rule (`by`, below warn unless `any`, with `match`).
   Nothing about the result is stored.
5. Adds the flags of the devices that are set now (`flagAlerts`), and sorts.

Where the answer is wrong, by the code:

- **An open alert drops out.**
  Every warning and error of every Cube and the server competes for the 1000
  places, whether it is settled or not.
  A flood (a Cube that flaps, a radio command that fails for hours, a series of
  failed sign-ins) takes the places, and an older alert that nothing has
  settled is not read at all.
  A reset of a second factor, which only an auditor settles,
  and a failed sign-in, which only a person settles,
  are exactly the alerts that stay open longest and so are the oldest.
- **A settled alert can stay open.**
  A settling kind with more than 1000 lines after the oldest line read
  (`command` is a settling kind, and a command logs a line for each of its
  states) has only its newest 1000 read, so the line that settled an older
  alert may be outside the window; the alert then shows as open.
  This is read off the code and not reproduced; Block 2's flood test covers it.
- **The cost grows with the log, not with the alerts.**
  A poll decodes up to 1000 lines of JSON and up to 1000 more for each
  settling kind that occurs among them.
  The partial index `log_cube_warn` (`WHERE level >= 4`, migration 0014) serves
  the first read; the settling reads use the kind's index.

What the code already has that the plan uses:

- `settleRules`, `bySettle`, `settledBy`, `sameCommand` and the other `match`
  functions are pure functions of two events, so they run unchanged at write
  time on the decoded line of the new row and on each open row it may settle.
- `unsettled`'s inner test (a rule, `any`, `belowWarn`, `match`, `settledBy`)
  becomes one function, `settles(alert, later)`, which the write-time settler
  and the backfill share, and `unsettled` itself goes to the tests as the
  oracle of an equivalence test (below).
- The writer (`store.writeEvents`) already writes a batch in one transaction,
  row by row, and a failure drops the batch whole: a settle in that
  transaction is committed or lost with its line.
  The command line's `InsertEvent` goes through the same function with no
  server; the lines it writes (a user made, an open setup,
  a factor reset) are of kinds no rule names in `by`,
  so inserting them open is right, and a test holds that.

### The store

`log` (`store/migrations/store.sql`) has the columns `id`, `uuid`, `cube_id`
(NULL for the server's), `time`, `kind`, `source`, `level`, `device`, `serial`,
`effective_user_id`, `real_user_id`, `data`, `command_id` and `visibility`, and
indexes on `cube_id`, `(cube_id, time)`, `(cube_id, kind)`, `(cube_id, source)`,
`(cube_id, serial)`, the partial `log_cube_warn` (`cube_id`, `level >= 4`), the
users and the command.
The last migration on `main` when this was read is 0203,
the fourth of 0.19's block (02xx). 0202 is the last that raised `min_reader` (to
202); 0203 is additive and keeps it.
The rules of the next migration are `docs/store.md`, "Migrations": a migration
that only adds keeps `min_reader`, one that changes a meaning raises it, and
every migration above 201 has a down part.

The design, which Block 1 builds:

- **Column.**
  `log.settled_by_id INTEGER`, no foreign key (as `tokens.parent_id`, so that
  its down part can drop it and a pruned settling line leaves no hole), NULL
  for a row that is open or never an alert.
  An alert is a row with `level >= 4`; a row below warn has the column empty and
  is in no index.
- **Index.**
  `log_open ON log (cube_id, id) WHERE level >= 4 AND settled_by_id IS NULL`.
  SQLite uses a partial index only for terms that imply its `WHERE`,
  and cannot tell it of a bound value (the comment on `warnTerm`),
  so the query writes the literals, as `warnTerm` does.
  The index serves the list, newest first per Cube, and the settler's read of
  one Cube's open rows; a second index on `(cube_id, kind)` is added only if
  Block 1's plan test on a log of 100 000 open failed sign-ins shows the
  settler's kind filter too slow.
- **The settler.**
  The server hands the store a `Settler` (`Store.SetSettler`,
  before the writer starts) that `writeEvents` calls inside the batch's
  transaction after each insert, with the new row's id, the row,
  and a small handle to read the open rows of a Cube (or the server's) of given
  kinds and to mark rows settled by an id.
  For a new line L it settles,
  among the open rows of the same Cube with an id below L's:
  - those of a kind whose rule names L's kind in `by`, where L is below warn or
    the rule has `any`, and `match` allows it;
  - where L is a `settled` line, the row its `line` names, if its rule lets a
    person settle it (`bySettle`).
  Only then is L itself, if it is at warn or above, left open.
  A store with no settler (the command line) leaves every row open.
- **Backfill.**
  After the migration, and at a start where the watermark settings row says
  the rows past it are not done, the server applies the same rules to the
  existing rows in id order, in chunks, each its own transaction, advancing the
  watermark `log.settled_through`; it runs before the writer starts and before
  the server answers its first request, and a kill leaves it where it was.
  It is the write-time rule applied to old rows, so an equivalence test holds
  it against the oracle (`unsettled`, with no scan limit) on generated logs.
  How long it takes on a large log is measured in Block 1 on a fixture, and
  the plan states no figure before.
- **A restore** of `history` runs the backfill over the restored rows (D3).

### What the list reads after

`logAlerts` reads `EventQuery{Open: true}` (the literal terms above),
for the Cubes of `cubes` and the server, with the reader's visibility,
newest first, paged by D4;
the `lines=true` answer and the `seen` marks work on the rows as before.
`ends` is checked on each open row at the read.
`ownAlerts`, `openAmong` and the rest of the named kinds read the open rows of
their kinds in place of `settlingLines`.
`alertScan`, `settleScan` and `settlingLines` go; `flagScan` stays.

## Implementation Plan

Nothing is built before the owner says `EXEC`,
and the plan's own text is `PLAN+`'s.
Each block is one pull request into `main`, built by a Sonnet sub-agent on a
branch from `origin/main`, with the blocks it needs merged, and reviewed by an
Opus sub-agent before the push.
Commits are signed, cite `AP AlertsStored v<X.Y>, Block <n>` and end with
`Assisted-by:` alone.
Locally the focused Go tests run at `nice -n 10` with
`MASSIMO_ENV_FILE=/dev/null`, plus `gofmt -l .`, `go vet` for linux,
windows and darwin, and `GUIDELINES/shared/tools/check`; the whole Go suite,
the race run and the cross builds are CI's.
Each new test is seen failing before its change.
A shipped-code commit carries its CHANGELOG fragment
(`CHANGELOG.d/<line>/<Heading>/<slug>.md`,
one bullet of at most 3 lines wrapped at 73),
so each of Blocks 1 and 2 has its own; Block 3 is documents alone.
The migration's number is open (D5; 0400 under D5-A, written below as `<N>`),
and it is of 0.20's block.
A fragment goes under the release line `main` has when the block is built,
0.20 (`CHANGELOG.d/<line>/`).

### Block 1: Store

- [ ] **Goal:** the log's row says whether it is settled,
  written in the transaction of the line that settles it,
  and existing rows are brought to the same state (D1-A, D3).
- **Store** (`internal/store/`):
  - `migrations/<N>_log_settled.sql`:
    `ALTER TABLE log ADD COLUMN settled_by_id INTEGER`, the index `log_open`,
    `-- min_reader: <N>` under D3-A (`202` under B or C);
    `<N>_log_settled.down.sql` drops the index and the column,
    and its header names what it loses;
    `migrations/store.sql` follows (`TestStoreSQL`).
  - `events.go`:
    `Event.SettledByID`; `EventQuery.Open` (the literal terms of the partial
    index); `SetSettler` and the `Settler` type;
    `writeEvents` calls it after each insert, in the transaction,
    and a failure of the settler fails the batch as a failed insert does.
  - A backfill entry (`BackfillSettled`) that walks the rows in id order from
    the watermark `log.settled_through`, in chunks of a transaction each,
    with the settler;
    the watermark is a settings row that a restore never carries (listed in
    `docs/store.md` beside `auth.way_in`),
    since the restore recomputes the state of the rows it brings.
  - `restore.go`:
    `log` rows keep `settled_by_id` in a restore of `history` where the backup
    has it,
    and the restore runs the backfill over the restored rows (the restore's copy
    of `log` is read first, and the test says which of its columns it carries).
- **Tests** (`internal/store/`, a fake settler):
  - migrating an empty file, and a file at every earlier version, to the latest;
    an older reader (D3-A: a binary of an earlier schema refuses the file,
    naming `massimo store downgrade`); the raising migration's down part,
    from the binary and from the file (`TestRaisingMigrationsHaveDownParts`,
    `downgrade_test.go`);
  - a settling line's row and the settle of the rows it names commit together,
    and a failed batch leaves neither;
  - a row written with no settler is open; `InsertEvent` of the command line's
    kinds leaves every row open and settles nothing;
  - the query plan of the open read uses `log_open` on a log of 100 000 open
    rows (`EXPLAIN QUERY PLAN`, as the other log queries' plan tests);
  - the backfill is resumable (a stop in the middle, a second run finishes),
    and does nothing on a log it has done;
  - a restore of `history` from a backup before the column,
    and from one after it, leaves the right state.
- **Documents:**
  `docs/store.md` (section 5's `log` table,
  "Migrations" for <N> with its `min_reader` and its down part,
  "Restore by scope" for the backfill and the watermark).
- **CHANGELOG:**
  `CHANGELOG.d/<line>/Changed/claude-alertsstored-row.md`:
  the log keeps whether a warning is settled (a store change,
  the schema raises `min_reader` under D3-A, which the bullet says).
- **Commit:**
  `feat(store): The log row says whether a warning is settled`

### Block 2: Alerts

- [ ] **Goal:** the alert list reads only open rows,
  and no scan limit is left (D1-A, D2-A, D4-A).
- **Server** (`internal/server/`):
  - `logalerts.go`:
    `settles(alert, later)` extracted from `unsettled`,
    which moves to `logalerts_test.go` as the oracle;
    the server's settler (`settleOnWrite`) built from `settleRules`,
    `bySettle` and `settledBy`, handed to the store before the writer starts;
    the backfill run at start before the first request is answered.
  - `logAlerts`, `ownAlerts`, `openAmong`,
    `lastFactorResetOf` read the open rows of their kinds (`storedLog` with
    `open`), `namedLines` reads to the end in pages; `settlingLines`,
    `alertScan` and `settleScan` are removed, `flagScan` stays;
    `ends` is checked on each open row.
  - `getLogAlerts`:
    `limit`, `before` and `more` of D4-A,
    the worst `level` over all the reader's open alerts.
- **UI** (`internal/server/ui/`), if D4-A is taken: the log's alert view says
  "and older ones" where `more` is set; the text key in the six language files;
  the types (`api.d.ts`) follow the OpenAPI schema.
- **Tests:**
  - the flood: 5000 settled warnings (a `backup` failed, then ok,
    each pair) and then one old open alert of another kind is still listed;
    and the other way,
    a `command` failed and acknowledged with 1500 later command lines between is
    not listed;
  - an equivalence test: on generated logs of every kind in `settleRules`, in
    random order, the stored state and the oracle's `unsettled` agree, for
    the write-time path and for the backfill;
  - the reader-rights tests are unchanged and pass: `TestFailedSignInStays`,
    `TestSettleFailedSignIn`, `TestMeFailedSignIns`, `TestLogAlertSettle`,
    `TestAlertsSettledByOrder` (a clock set back), `TestSettledSettles`, the
    factor-reset tests of Block 32;
  - timed alerts end by themselves; `limit`,
    `before` and `more` page the open alerts, and the level counts all of them;
  - a UI test of "and older ones", in the four cases.
- **Documents:**
  `docs/api-v1.md` ("GET /api/v1/log/alerts": `limit`, `before`, `more`),
  `docs/api-v1-openapi.yaml`, `docs/ui.md`.
- **CHANGELOG:**
  `CHANGELOG.d/<line>/Fixed/claude-alertsstored-no-scan.md`:
  an older open alert no longer drops out of the alert list after a flood of
  warnings, and a settled one no longer stays open behind a busy kind.
- **Commit:**
  `fix(api): An open alert stays in the list however much is logged after it`

### Block 3: Docs

- [ ] **Goal:** the text says where an alert's state lives and what the list
  reads.
- **Documents:**
  `docs/store.md` (a section on the open alerts: the column, the index,
  the settler, the backfill and its watermark,
  the two numbers that went and the one that stays),
  `docs/api-v1.md` ("The log's alerts":
  the table of what settles each kind says nothing different,
  and the sentence about how far back the list looks is removed or changed),
  the comment of `logalerts.go` that still says a scan.
- **Verification:**
  `GUIDELINES/shared/tools/check`; no code.
- **Commit:**
  `docs(store): Where an alert's state lives, and what the list reads`

### Build order and bases

| Order | Block | Base |
|---|---|---|
| 1 | 1 | `origin/main` |
| 2 | 2 | `origin/main` with Block 1 |
| 3 | 3 | `origin/main` with Block 2 |

No release is cut between Blocks 1 and 2 without the owner's word: Block 1
raises `min_reader` (D3-A) and nothing reads the state until Block 2.
The SecondFactor plan's Block 33 changes the sign-in lines of the log only; the
two plans share no file but `docs/api-v1.md` and the language files, and
whichever merges second merges `main`.

### Open points

D5 only, with its recommendation above.
The settings row `log.settled_through` and the name of the migration are
proposals a builder may improve, and says so in the pull request.

## Proposed commit message

The plan: `chore(aps): +AlertsStored v1.1`

Block 1:

```text
feat(store): The log row says whether a warning is settled

AP AlertsStored v1.1, Block 1, D1-A and D3-A: whether a warning or an error
is settled was worked out at every read from the newest thousand lines. The
row now keeps the id of the line that settled it, set in the transaction
that writes that line, and a backfill brings the existing rows to the same
state.

Key changes:
- internal/store/migrations/<N>_log_settled.sql: the column and the index
  of the open rows; min_reader raised, with a down part
- internal/store/events.go: the settler runs in the writer's transaction;
  the open rows can be read by their index
- internal/store/restore.go: a restore of history brings the state with it

Assisted-by: claude-code:claude-sonnet-5-5
```

## Change History

- v1.0 (2026-12-17): the first revision, by `PLAN+`, from the evaluation after
  the merge of #766.
  Three blocks; D1 to D4 asked, each with its recommendation first.
- v1.1 (2026-12-20): by `PLAN+`, the owner's D1-A, D2-A,
  D3-A and D4-A (2026-12-17); release 0.20,
  nothing to a maintenance branch (2026-12-20).
  The migration's number is open: D5 asked, 0400 recommended.
  Nothing is built before the owner answers D5 and says `EXEC`.
