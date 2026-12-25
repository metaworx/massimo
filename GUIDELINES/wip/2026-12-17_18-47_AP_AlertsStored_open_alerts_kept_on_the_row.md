# AP AlertsStored v1.2: Open alerts kept on the row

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
- a migration with a down part, `min_reader` raised;
  a backfill that runs the current rules once
- release 0.20 → 0.21, pull requests into `feat/0.21`;
  the migration: the next free number of 0.21's block, 04xx (D5-B)
- `PLAN++`:
  built and committed locally;
  no push and no pull request before the owner's word
- open: D6 (Block 1's number while 04xx cannot be loaded)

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

### Decided

| Id | Taken | By the owner on |
|----|-------|-----------------|
| D1-A | The state on the log's row, `settled_by_id`, written with the settling line. | 2026-12-17 |
| D2-A | `settleScan` goes too. | 2026-12-17 |
| D3-A | The migration raises `min_reader` and has a down part. | 2026-12-17 |
| D4-A | The answer pages: `limit`, `before`, `more`. | 2026-12-17 |
| D5-B | The migration takes the next free number of its release's block. | 2026-12-20 |
| Release | 0.21, on the branch `feat/0.21`; it replaces 0.20. | 2026-12-25 |
| Process | Plan and plan review by Fable, build and code review by Opus. | 2026-12-25 |
| Run | `PLAN++`: the blocks are built and committed locally, nothing is pushed. | 2026-12-25 |

**The release.**
v1.1 named 0.20 (the owner, 2026-12-20).
The owner, 2026-12-25: 0.21, built on `feat/0.21`.
Every pull request of this plan goes into `feat/0.21`,
and nothing of 0.21 goes to `main` before 0.20 is frozen.
The change touches the store,
so nothing of it goes to a maintenance branch either, as before.

**D5-B, the migration's number.**
The owner, 2026-12-20:
"just say the next open numbers of the release it will be built for".
The migration takes the next free number of its release's block,
read when Block 1 is built and again before its pull request.
The blocks are one per release line: 01xx for 0.18, 02xx for 0.19,
03xx for 0.20, 04xx for 0.21; Apartments (0.22) moves from 03xx to 05xx.
This plan's migration is therefore one of 04xx,
written below as `<N>`: 0400 if it is the first there, else the next.
D5-A, a fixed 0400, is not taken:
AP SetpointHistory's Block 2 names 0400 too,
and "whoever adds a migration second takes the next number" (its text).

**The process.**
The owner, 2026-12-25: the plan is written by a Fable sub-agent
and reviewed by a Fable sub-agent;
each block is built by an Opus sub-agent and its code reviewed by another.
It replaces "built by Sonnet, reviewed by Opus" of v1.1.

**The run.**
The owner said `PLAN++`: once this revision is reviewed,
Blocks 1 to 3 are built in order and committed locally, signed,
each on its branch.
No branch is pushed and no pull request is opened until the owner says so;
the plan's retirement is not part of the run.

### Open

- **D6.
  Which number does Block 1 build with, while 04xx cannot be loaded?**
  `nextVersion` (`internal/store/migrate.go`) takes the last number plus 1
  or the next multiple of 100 above it (`nextBlock`).
  `origin/feat/0.21` and `origin/main` end at 0204, and 0.20 has no migration:
  0300 would load, 0400 and 0401 are refused, and so every store test fails.
  AP SetpointHistory's D11-A (taken) lifts that:
  "feat(store): A migration block starts at any later multiple of 100",
  the first commit of its Block 2,
  which is on that plan's branch (`claude/setpointhistory-b2-store`,
  local and not pushed on 2026-12-25) and not yet on `feat/0.21`.
  No branch but Apartments' (0.22, to be renumbered) holds a 03xx,
  and none holds a 04xx (read on 2026-12-25).
  - **A (recommended).**
    Block 1's branch merges AP SetpointHistory's Block 2 branch as it then
    stands, for the rule alone,
    and takes the next free number of 04xx it finds there:
    0400 while that branch has no migration, 0401 once it has its 0400.
    The number is **provisional**.
    Before Block 1's pull request the branch merges `origin/feat/0.21`
    and the migration is renumbered to the next free number there:
    the two file names, `-- min_reader`, `store.sql`,
    the documents, the tests and the fragment, in one commit.
    Why: the build starts now, under the rule 0.21 will have,
    and a provisional 0400 left as it was collides with the other plan's 0400,
    which the loader refuses ("both are version"), so it cannot be forgotten.
    The pull request is opened once the rule is on `feat/0.21`,
    so that it carries no commit of another plan.
    It is safe while nothing is pushed, released or deployed:
    only the builder's test stores ever hold the provisional number.
  - B.
    Provisional 0300, which today's rule loads, renumbered as under A.
    It needs no commit of another plan,
    but a 0300 left in by mistake still loads once 04xx exists,
    and would ship in 0.21 under 0.20's number.
  - C.
    Block 1 waits until AP SetpointHistory's Block 2 is merged into `feat/0.21`,
    and takes the number after its 0400.
    No renumbering, and no date: Blocks 2 and 3 wait with it.
  - D.
    This plan changes `nextVersion` itself, in Block 1.
    Two plans then change the same lines, and the second merge conflicts.
  - Until the owner answers, the run builds under D6-A:
    it writes nothing a renumbering does not undo.
    Under every option the final number is D5-B's.
  - The store's data are not at stake before the pull request:
    a store that has taken a migration keeps its number for good,
    so the number is fixed when Block 1 is pushed for others to run,
    not earlier.

### Asked at v1.0

Asked at v1.0 and taken at v1.1 (D1-A, D2-A, D3-A, D4-A),
each with its recommendation first.
D5 was asked at v1.1, with a fixed 0400 as A,
the next free number as B and another block as C; B is taken, above.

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
    a binary for 204 writes warnings and settling lines without the state,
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

- **D4-A beside `after` and `seen`** (found at v1.2; the route has both).
  `after` leaves out the alerts up to an id,
  and without `seen=true` the alerts the reader has marked seen are left out.
  A page is counted on the alerts the answer carries, after both:
  the server reads open rows on until it has `limit` of them or the rows end,
  and `more` says that an older one would follow.
  `level` stays what it is today, the worst of the alerts the request selects,
  now over all of them and not over the page alone.
  The flags of the devices (`flagAlerts`) are of now and few:
  they go with the first page, the one without `before`.
- **D3-A in 0.21.**
  `min_reader` never falls from one migration to the next (`loadMigrations`
  refuses it),
  so every migration numbered after this one declares at least `<N>`,
  AP SetpointHistory's and AP HouseSettings' among them where they come later;
  their "`min_reader` unchanged" then means `<N>`, not 202.
  A binary of 0.20 refuses a file of 0.21 and names `massimo store downgrade`,
  as D3-A meant for 0.20.

### Not in this plan

- The log page's own search over the lines it has loaded, and what the log
  filters by in SQL; this plan changes the alert list only.
- Any new settle rule, and any change of who may settle what.

## Analysis

Read on `origin/main` of 2026-12-17, "merge(UiCleanup/Block-9):
Every icon-only button shows its name in a tooltip (#778)",
and read again on `origin/feat/0.21` of 2026-12-25,
"chore(aps): SetpointHistory v1.1, measured last",
which holds `main` to "merge(MobileApp/Block-1):
The server as a library for the phone apps, bound for Android and iOS (#905)".
Paths are under `internal/` unless they say otherwise.

### What moved between the two readings

`server/logalerts.go` is unchanged: `settleRules`, `unsettled`, `logAlerts`,
`settlingLines`, `namedLines`, `ownAlerts`, `openAmong`,
the three constants and `getLogAlerts` are as v1.0 read them,
and their callers outside the file are `login_api.go` (`ownAlerts`,
`factorResetsOf` and `lastFactorResetOf`, for `GET /api/v1/me`)
and `setupcode_signin.go` (`factorResetsOf`).
What differs:

- **A new kind, `login_pending`**
  (AP SecondFactor, Block 33): a sign-in that waits for its second step.
  It is below warn, of the audit, and no rule names it in `by`:
  it is no alert and settles nothing.
  `login` gained a field (`second`) and no level.
  No settle rule was added or changed.
- **The writer** (`store/events.go`):
  `StartEvents` registers the writer before it returns (`server.go`, in `Run`,
  before the listeners and the Cubes start),
  and what was queued before `Run` is written at that first flush.
  `insertEvents` is the transaction now, and `writeEvents` wraps it:
  a row the store refuses for a constraint (`refusedRow`) is dropped alone
  and the rest of the batch is written; any other failure drops the batch.
  The writer also flushes before every server backup.
  For this plan: the settler is not called for a refused row,
  which has no id; a failure of the settler is no constraint,
  so it drops the batch, as planned;
  and the settler and the backfill come before `StartEvents`,
  so that the lines queued before `Run` are settled as they are written.
- **`InsertEvent`** still goes through `writeEvents`,
  for three lines of the command line (`cmd/massimo/user.go`): a `change`,
  an `open_setup` and a factor reset.
  None is named in a `by`.
- **The log's rows have one writer**, the `INSERT` of `insertEvents`;
  a restore copies the table (`scopeTables`, `log` under `history`),
  and pruning deletes by time.
  Nothing else writes or updates a row of `log`.
- **A restore** now ends every handover token (`endAllHandovers`);
  nothing of it touches the log.
- **AP ConfigWrites, Block 4** ("fix(api): A repair or copy the device took
  ends the older write it replaced") ends writes in the server's memory
  (`confirm_config.go`); it writes no log line of another kind or level,
  and the rules of `command` and `unconfirmed` read as before.
- **The store** is at 0204 (`0204_session_handover.sql`, additive,
  `min_reader` 202); 0.20 has no migration.
- **`GET /api/v1/log/alerts` has `after`, `seen` and `lines`**,
  which v1.1's D4-A did not name ("What is settled").
  The web UI reads it in `ui/src/log/alerts.ts` (`?seen=true`),
  and `ui/src/chrome/` shows the count.
- **The line.**
  `packaging/line` on `feat/0.21` says 0.20 until #906 is merged (AP
  SetpointHistory, D12-A, taken: 0.21);
  a fragment is `CHANGELOG.d/0.21/<Heading>/<slug>.md` after it.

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
- The writer (`store.insertEvents`) already writes a batch in one transaction,
  row by row: a settle in that transaction is committed or lost with its line.
  A row refused for a constraint is dropped alone ("What moved between the two
  readings"), any other failure drops the batch.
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
The last migration on `feat/0.21` and on `main` is 0204,
the fifth of 0.19's block (02xx). 0202 is the last that raised `min_reader` (to
202); 0203 and 0204 are additive and keep it.
The rules of the next migration are `docs/store.md`, "Migrations": a migration
that only adds keeps `min_reader`, one that changes a meaning raises it, and
every migration above 201 has a down part.
Its number is one of 04xx (D5-B), which the loader takes only with
AP SetpointHistory's rule (D6).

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
  before `StartEvents`) that `insertEvents` calls inside the batch's
  transaction after each insert that was not refused, with the new row's id,
  the row,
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
  watermark `log.settled_through`; it runs before `StartEvents` and before
  the server answers its first request, and a kill leaves it where it was.
  It is the write-time rule applied to old rows, so an equivalence test holds
  it against the oracle (`unsettled`, with no scan limit) on generated logs.
  How long it takes on a large log is measured in Block 1 on a fixture, and
  the plan states no figure before.
- **A restore** of `history` runs the backfill over the restored rows (D3).

### What the list reads after

`logAlerts` reads `EventQuery{Open: true}` (the literal terms above),
for the Cubes of `cubes` and the server, with the reader's visibility,
newest first, paged by D4; the `lines=true` answer,
`after` and the `seen` marks work on the rows as before,
and a page counts the alerts left after them ("What is settled").
`ends` is checked on each open row at the read.
`ownAlerts`, `openAmong` and the rest of the named kinds read the open rows of
their kinds in place of `settlingLines`.
`alertScan`, `settleScan` and `settlingLines` go; `flagScan` stays.

## Implementation Plan

The owner said `PLAN++` (Discussion, "The run"):
after the review of this revision the blocks are built in order and committed
locally.
Nothing is pushed and no pull request is opened before the owner's word.

- **Who.**
  Each block is built by an Opus sub-agent in a worktree and on a branch of its
  own,
  and its code is reviewed by another Opus sub-agent before its last commit;
  this plan is reviewed by a Fable sub-agent first.
  No agent writes into another session's worktree.
- **Where.**
  Each block is one pull request into `feat/0.21`, once the owner says so;
  `origin/feat/0.21` is merged in before it, never a rebase.
  The plan's own commits are on `claude/alertsstored-021`,
  cut from `origin/feat/0.21`, and Block 1's branch starts there,
  so that they reach `feat/0.21` with Block 1.
- **Commits** are signed, cite `AP AlertsStored v<X.Y>, Block <n>` and end
  with `Assisted-by:` alone, no `Co-Authored-By`.
- **Tests.**
  The author reads `docs/testing.md` first and takes the kit's helpers.
  Each new test is seen failing before its change.
  Locally the focused Go tests run at `nice -n 10` with
  `MASSIMO_ENV_FILE=/dev/null`, plus `gofmt -l .`, `go vet` for linux,
  windows and darwin,
  `go test ./tools/helpers/...` and `GUIDELINES/shared/tools/check`;
  for Block 2's UI change `make ui-check` and its one touched UI test file.
  The whole Go suite, the race run, the UI suite and the cross builds are CI's,
  by a draft pull request or a manual run once the owner allows a push:
  a push to `feat/0.21` runs none.
- **CHANGELOG.**
  A shipped-code commit carries its fragment,
  `CHANGELOG.d/0.21/<Heading>/<slug>.md`,
  one bullet of at most 3 lines wrapped at 73,
  so each of Blocks 1 and 2 has its own; Block 3 is documents alone.
  The line is 0.21 once `packaging/line` on `feat/0.21` says so (#906,
  AP SetpointHistory's D12-A);
  Block 1's branch merges that commit where `feat/0.21` lacks it,
  since `changelog.sh check --staged` asks for the branch's line.
- **The migration's number** is `<N>` below:
  the next free number of 04xx (D5-B), provisional until the pull request (D6).

### Block 1: Store

- [ ] **Goal:** the log's row says whether it is settled,
  written in the transaction of the line that settles it,
  and existing rows are brought to the same state (D1-A, D3).
- **Store** (`internal/store/`):
  - The base: `claude/alertsstored-021` with, where `feat/0.21` lacks them,
    #906's commit (the line) and AP SetpointHistory's Block 2 branch
    (the rule that loads 04xx), merged, not copied (D6-A).
    This plan does not change `nextVersion`.
  - `migrations/<N>_log_settled.sql`:
    `ALTER TABLE log ADD COLUMN settled_by_id INTEGER`, the index `log_open`,
    `-- min_reader: <N>` (D3-A);
    `<N>_log_settled.down.sql` drops the index and the column,
    and its header names what it loses;
    `migrations/store.sql` follows (`TestStoreSQL`, `-update`).
    A migration numbered after it declares `min_reader` `<N>` or more.
  - `events.go`:
    `Event.SettledByID`; `EventQuery.Open` (the literal terms of the partial
    index); `SetSettler` and the `Settler` type;
    `insertEvents` calls it after each insert that was not refused,
    in the transaction;
    a failure of the settler fails the batch as a failed insert does,
    and a refused row (`refusedRow`) is dropped alone, unsettled, as today.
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
    a batch with a refused row writes and settles the others;
  - a row written with no settler is open; `InsertEvent` of the command line's
    kinds leaves every row open and settles nothing;
  - the query plan of the open read uses `log_open` on a log of 100 000 open
    rows (`EXPLAIN QUERY PLAN`, as the other log queries' plan tests);
  - the backfill is resumable (a stop in the middle, a second run finishes),
    and does nothing on a log it has done;
  - a restore of `history` from a backup before the column,
    and from one after it, leaves the right state;
  - the released stores still migrate (`TestMigratesReleasedStores`),
    and `tools/store-fixture/make.sh` logs a warning and the line that settles
    it, so that a later release's dump has a value in the column.
- **Before the pull request**
  (D6-A): `origin/feat/0.21` merged,
  `<N>` renumbered to the next free number there, in the file names,
  `-- min_reader`, `store.sql`, the documents, the tests and the fragment;
  the store's tests run again.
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
    `bySettle` and `settledBy`;
    in `Run` (`server.go`) it is handed to the store and the backfill runs,
    both before `StartEvents`, so before the lines queued before `Run` are
    written and before the first request is answered.
  - `logAlerts`, `ownAlerts`, `openAmong`,
    `lastFactorResetOf` read the open rows of their kinds (`storedLog` with
    `open`), `namedLines` reads to the end in pages; `settlingLines`,
    `alertScan` and `settleScan` are removed, `flagScan` stays;
    `ends` is checked on each open row.
  - `getLogAlerts`:
    `limit`, `before` and `more` of D4-A beside `after`, `seen` and `lines`;
    a page counts the alerts left after `after` and `seen`,
    `level` is the worst of all the request selects,
    and the devices' flags go with the first page ("What is settled").
- **UI** (`internal/server/ui/src/log/alerts.ts`, a part):
  the log's alert view says "and older ones" where `more` is set;
  the text key in the six language files;
  the types (`api.d.ts`, `make api-types`) follow the OpenAPI schema.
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
    `before` and `more` page the open alerts, with `after` and with and
    without `seen=true`, and the level counts all of them;
  - a `login_pending` line is no alert and settles nothing;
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
| 1 | 1 | `claude/alertsstored-021` with #906's commit and the block rule (D6-A) |
| 2 | 2 | Block 1's branch |
| 3 | 3 | Block 2's branch |

No release is cut between Blocks 1 and 2 without the owner's word: Block 1
raises `min_reader` (D3-A) and nothing reads the state until Block 2.

### Neighbouring plans on `feat/0.21`

| Plan | Shares | What follows |
|------|--------|--------------|
| AP SetpointHistory, Block 2 | `store/events.go` (the `INSERT`, `Event`, `EventQuery`, `eventsQuery`), `store.sql`, `server/log.go`, `docs/store.md`, 04xx; its D11-A and D12-A | whoever merges second merges `feat/0.21` and takes the next number; its migration after this one declares `min_reader` `<N>` |
| AP HouseSettings, Block 3 | `store/restore.go`, `store.sql`, `server/log.go`, 04xx | the same |
| The home page of all Cubes | the header's log count, perhaps | none known; read again before Block 2's pull request |
| AP Apartments (0.22) | `log.room_id`, and which log lines a scoped user or a guest sees | the open read takes the reader's visibility as `Events` gives it; Apartments' merge of `feat/0.21` applies its scopes to the alert list |

### Open points

- D6, with its recommendation above; the run builds under D6-A meanwhile.
- The owner's word for the first push and the pull requests.
- `docs/roadmap.md`, item 26 (v0.21), does not name this plan;
  the roadmap is the coordinating session's.
- The settings row `log.settled_through` and the name of the migration are
  proposals a builder may improve, and says so in the pull request.

## Proposed commit message

The plan: `chore(aps): +AlertsStored v1.2`

Block 1:

```text
feat(store): The log row says whether a warning is settled

AP AlertsStored v1.2, Block 1, D1-A and D3-A: whether a warning or an error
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

Assisted-by: claude-code:claude-opus-5-6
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
- v1.2 (2026-12-25): by `PLAN++`.
  Release 0.21 on `feat/0.21`, replacing 0.20 (the owner, 2026-12-25);
  D5-B taken (2026-12-20): the next free number of the release's block, 04xx;
  plan and plan review by Fable, build and code review by Opus.
  The Analysis read again on `origin/feat/0.21`:
  the writer's `insertEvents` and `StartEvents`, `login_pending`, 0204,
  `after` and `seen` beside D4-A's paging, the line 0.21.
  D6 asked: 04xx does not load on `feat/0.21` yet,
  a provisional number recommended, renumbered before the pull request.
  The blocks are built and committed locally; nothing is pushed.
