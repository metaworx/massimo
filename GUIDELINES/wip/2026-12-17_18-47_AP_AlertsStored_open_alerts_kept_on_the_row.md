# AP AlertsStored v1.4: Open alerts kept on the row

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
  a backfill runs the current rules once, in the background after the start
- release 0.21, pull requests into `feat/0.21`; the migration: built as 0300,
  renumbered into 04xx before the pull request (D5-B, D6-B,
  the renumbering gate)
- during the backfill the list answers `pending` (D7-A);
  pruning keeps open alerts a person must settle (D8-A)
- `PLAN++`:
  built and committed locally;
  no push and no pull request before the owner's word
- open: nothing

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
| D6-B | Block 1 builds with a provisional 0300, renumbered into 04xx before the pull request. | 2026-12-25 |
| D7-A | During the backfill the alert list answers `pending`, and the ☰ sign stays. | 2026-12-25 |
| D8-A | Pruning keeps the open alerts that a person has to settle. | 2026-12-25 |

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
written below as `<N>`: in the pull request the next free number of 04xx,
0401 where AP SetpointHistory's Block 2, which has 0400, is merged first
("whoever adds a migration second takes the next number", its text);
in the local build 0300 (D6-B).
D5-A, a fixed 0400, is not taken.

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

### Asked at v1.3, taken at v1.4

The owner, 2026-12-25: D6-B, D7-A and D8-A.
D6-B is not the option v1.3 recommended.

- **D6.
  Which number does Block 1 build with, while `feat/0.21` cannot load 04xx?**
  `nextVersion` (`internal/store/migrate.go`) takes the last number plus 1
  or the next multiple of 100 above it (`nextBlock`).
  `origin/feat/0.21` and `origin/main` end at 0204, and 0.20 has no migration:
  0300 loads, 0400 and 0401 are refused.
  AP SetpointHistory's D11-A (taken) lifts that, in its Block 2,
  whose branch (`claude/setpointhistory-b2-store`,
  local and not pushed on 2026-12-25) holds the rule
  and `0400_log_setpoints.sql`.
  No branch but Apartments' (0.22, to be renumbered) holds a 03xx.
  - A, recommended at v1.3 and not taken.
    Block 1's branch merges the head of that branch and takes 0401.
    A forgotten number would collide and be refused,
    at the price of building on another session's unpushed branch.
  - **B (taken).**
    Block 1 builds with a **provisional 0300**, `min_reader` 300,
    which today's rule loads, on `feat/0.21` as it is.
    AP SetpointHistory's branch is not merged,
    and this plan does not change `nextVersion`.
    Before the pull request the migration is renumbered into 04xx:
    **the renumbering gate** (Implementation Plan).
    - **The risk, stated:**
      nothing refuses a 0300 that is left in.
      It loads today, and it still loads beside a 0400 once the rule changes
      (0204, 0300, 0400 is a valid order).
      A forgotten 0300 would ship in 0.21,
      and a store that took it keeps that number for good.
    - **0300 is also 0.20's next number:**
      `make freeze` names it as `main`'s next migration.
      A migration that 0.20 adds before its freeze is 0300 too;
      it reaches `feat/0.21` with the next merge of `main`,
      and the loader then refuses the two ("both are version 300").
      That is a collision in the build, not in a shipped file,
      and the renumbering ends it; until then Block 1's branch
      merges `main` only through `feat/0.21`.
    - It is safe while nothing is pushed, released or deployed:
      only the builder's test stores ever hold 0300.
      No store other than a test's is opened with a build of these branches
      before the gate is passed.
  - C, not taken.
    Block 1 waits until AP SetpointHistory's Block 2 is merged into `feat/0.21`.
  - D, not taken.
    This plan changes `nextVersion` itself, in Block 1.
- **D7.
  What does the alert list show while the backfill runs?**
  The server answers requests while it starts
  (`serve.go` starts `Run` beside the listener),
  and the backfill of a large log may take minutes,
  so it runs in the background (Analysis, "Backfill").
  Until it is through, the rows it has not reached read as open
  though a later line settled them.
  - **A (taken).**
    `GET /api/v1/log/alerts` answers `"pending": true` with no alerts and no
    `level`; the ☰ sign stays as the page last drew it,
    the log's alert view says that the alerts are being worked out,
    and the page asks again as it polls.
    Why: nothing wrong is ever shown, and it lasts once, after the update.
    - **The plan's own, not put to the owner:**
      `GET /api/v1/me` goes without its alerts meanwhile,
      as it already does where the log cannot be read,
      and a settle answers 503 with `Retry-After`.
      Both follow from A (neither may answer from half-settled rows),
      and the pull request of Block 2 names them for the owner.
  - B.
    The list answers from the rows as they are, half settled.
    Old settled warnings show as open for minutes, and may be pushed
    as new by a client that follows the list.
  - C.
    The old scan stays in the code for the time of the backfill.
    The right answer by today's rule, at the price of keeping
    `settlingLines` and both limits, which D2-A removes.
  - D.
    The server does not answer before the backfill is through.
    The update's health check waits 2 minutes (`massimo update`,
    `-health-timeout`) and then rolls back: a large log would undo the update.
- **D8.
  Does the log's pruning take an open alert?**
  `pruneWalk` deletes every row older than `log.keep_days` (30 by default),
  open or not.
  Today that is hidden behind the scan; with the state stored,
  an alert that only a person settles, such as a second factor's reset,
  is forgotten after 30 days though nobody settled it,
  which is what this plan set out to end.
  - **A (taken).**
    Pruning spares the open rows of the kinds a person settles (`bySettle`):
    they stay until settled, however old, and are pruned once they are.
    Timed rows and the kinds only a counterpart settles are pruned as today.
    The store asks the settler which kinds those are,
    as literals in the statement,
    so that the walk keeps its plan (`TestEventsPrunePlan`).
    The number of such rows is bounded by nothing but the people:
    D4-A's paging holds the answer's size.
  - B.
    Pruning stays as it is: an open alert lives `log.keep_days` at most,
    and the documents say so.
  - C.
    Every open row is spared, of every kind.
    A counterpart that never comes then keeps its row for ever.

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
- **The settle route reads one row.**
  `settleLogAlert` finds the alert in the whole list today.
  With a paged list it would answer 404 for an alert beyond the first page,
  so it reads the one open row of that id, with the reader's visibility and
  rights as the list applies them (and `ownLine` for a person's own name);
  a test settles an alert beyond page 1.
- Timed alerts (`ends`: `hold`, `locked_out`) are checked at the read,
  since whether one has ended depends on the time of the read.
  A busy box writes many, and each would stay an open row for 30 days,
  so the writer's daily pass, and its pass at the start,
  marks those that have ended as settled by themselves
  (`settled_by_id` = the row's own id).
  The open rows of the timed kinds are then few.
- **The reads by name.**
  `lastFactorResetOf` and `ownAlerts` want open lines:
  they read the open rows of their kinds.
  `factorResetsOf` wants every reset since the user last set a factor,
  settled or not: it stays a read by kind and time (`namedLines`),
  with the `since` it has.
  Their lookup of a user is by the name in the line's JSON, in Go, as now.
  Each read stops at a page (1000) and says so where it was cut:
  `GET /api/v1/me` gains `more` beside its alerts,
  in place of v1.2's read to the end, which no flood bounds.
- A device's flag alerts (`flagAlerts`,
  from the newest `flagScan` = 200 state lines of the device) are another
  derivation with another limit and another cause; they stay,
  and a later plan may take them.
- **D4-A beside `after`, `seen` and `lines`** (the route has all three).
  - A page is `limit` stored alerts at most, newest first,
    after `after` and `seen` are applied.
  - The answer carries its own cursor, `next_before`,
    the id to send as `before` for the next page, absent at the end;
    `more` is true where it is there.
    A reader never takes the cursor from an alert's id:
    a device's flag alert carries the id of a state line,
    which is no place in the list of stored alerts.
  - The flags are of now and few:
    they go with the first page, the one without `before`,
    and count neither towards `limit` nor towards the cursor.
  - `level` is D4-A's: the worst of all the open alerts the reader sees,
    whatever the page, `after` and `seen`.
    It comes from one SQL aggregate over the reader's open rows,
    not from reading them:
    the timed kinds are left out of it and read apart, being few,
    and a manager's failed sign-ins, which are found by name in Go,
    are all warnings and add `warn` where one is open.
    This differs from today for a reader without `seen=true`,
    whose `level` was of the unseen alerts alone; the web UI sends `seen=true`.
    v1.2's reading (the level of what the request selects) is withdrawn.
  - The ☰ sign and the log's count show "1000+" where `more` is set.
- **D3-A in 0.21.**
  `min_reader` never falls from one migration to the next (`loadMigrations`
  refuses it),
  so every migration numbered after this one declares at least `<N>`,
  AP HouseSettings' among them where it comes later;
  its "`min_reader` unchanged" then means `<N>`, not 202.
  AP SetpointHistory's 0400 comes before the renumbered one and keeps 202.
  Its header says that a raise "would keep nothing out", of its own columns;
  this plan's header says why its migration raises all the same,
  and that a binary for 400 is refused with it.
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
  and the settler is set in `New`, before `StartEvents`,
  so that the lines queued before `Run` are settled as they are written.
- **`Run` is started beside the listener** (`internal/serve/serve.go`):
  the server answers requests while it starts,
  so nothing in `Run` holds the first answer back,
  and v1.2's "before the first request is answered" did not hold.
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
  `packaging/line` on `feat/0.21` says 0.21 since #906 was merged (AP
  SetpointHistory, D12-A); a fragment is `CHANGELOG.d/0.21/<Heading>/<slug>.md`.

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
AP SetpointHistory's rule; until then Block 1 builds with 0300 (D6-B).

The design, which Block 1 builds:

- **Column.**
  `log.settled_by_id INTEGER`, no foreign key (as `tokens.parent_id`, so that
  its down part can drop it and a pruned settling line leaves no hole), NULL
  for a row that is open or never an alert.
  An alert is a row with `level >= 4`; a row below warn has the column empty and
  is in no index.
  A row settled stays settled: nothing sets the column back to NULL,
  and a row whose settling line was pruned keeps the id.
  A timed row that ended carries its own id.
- **Index.**
  One,
  `log_open ON log (cube_id, id) WHERE level >= 4 AND settled_by_id IS NULL`.
  SQLite uses a partial index only for terms that imply its `WHERE`,
  and cannot tell it of a bound value (the comment on `warnTerm`),
  so the query writes the literals, as `warnTerm` does.
  The shape is the list's: a page of a Cube's open rows, newest first,
  is a walk of it with no sort, however many are open.
  The settler's read filters the kind over the same walk,
  and is kept off it where it would find nothing (below).
  No second index: v1.1 left `(cube_id, kind)` to a measurement;
  the settler's guard takes its place, and Block 1's plan tests hold it.
- **The settler.**
  The server hands the store a `Settler` in `New` (`Store.SetSettler`),
  so that no line is ever written without it:
  the lines queued before `Run` are written by `StartEvents`, after `New`.
  The field is set once and read by the writer:
  it is guarded as the writer's other fields are, or atomic,
  and a second `SetSettler` is refused.
  `insertEvents` calls it inside the batch's transaction after each insert
  that was not refused, with the new row's id, the row,
  and a handle on **that transaction alone**:
  to read a Cube's open rows of given kinds, to read one row by its id,
  and to mark rows settled by an id.
  It never calls the `Store`:
  the store has one connection (`SetMaxOpenConns(1)`),
  which the transaction holds, and a call would wait for itself.
  For a new line L it settles,
  among the open rows of the same Cube with an id below L's:
  - those of a kind whose rule names L's kind in `by`, where L is below warn or
    the rule has `any`, and `match` allows it;
  - where L is a `settled` line, the row its `line` names, read by its id,
    if its rule lets a person settle it (`bySettle`).

  Only then is L itself, if it is at warn or above, left open.
  - **Errors.**
    It returns an error only for SQL that failed, which drops the batch.
    A row whose JSON it cannot decode, the new one or an open one,
    is skipped, with a warning at most once a minute (`s.warn`):
    one bad row must not stop the log.
  - **No scan for nothing.**
    Most lines of a settling kind, every state of a `command` among them,
    settle nothing.
    The settler keeps, per Cube and kind, whether a row may be open:
    read once at the start by one grouped query over `log_open`,
    set when a row at warn or above is written,
    and read again by the daily pass.
    It reads the store only where a kind L could settle is marked.
    The mark errs to the safe side: a mark too many costs one read.
  - A store with no settler (the command line) leaves every row open
    and never moves the watermark;
    the lines it writes are settled by nothing but a person,
    whose `settled` line names them.
- **Backfill.**
  The server applies the same rules to the rows that were there before,
  in id order, in chunks, each its own transaction,
  advancing the watermark `log.settled_through`.
  - It runs **in the background, after `StartEvents`**, started by `Run`:
    the server answers requests while it starts,
    and a large log must not hold the start past the update's health check.
    It takes the log's newest id as its end when it starts;
    the rows after it are the live writer's.
    The two agree whatever their order:
    a live line settles an old open row the backfill has not reached,
    and the backfill, reaching an old settling line,
    marks only rows that are still open.
  - Until it is through, the alert routes do not answer from the rows (D7).
  - A kill leaves it where it was, and the next start goes on.
  - **A rules version** is stored beside the watermark (`log.settled_rules`,
    a number in the code that a change of `settleRules` or of a `match` raises).
    A start that finds another version runs the backfill again from the first
    row, over the open rows alone: a row settled is never opened again,
    so a new rule can settle more and never less.
    A test pins the version to the rules:
    it fails where they changed and the number did not.
  - It is the write-time rule applied to old rows, so an equivalence test holds
    it against the oracle (`unsettled`, with no scan limit) on generated logs,
    also while the live writer writes beside it.
  - **Measured in Block 1**, on a fixture of 1 000 000 rows on the Pi 1 class
    (the armv6 container) and on the build host:
    the migration's `CREATE INDEX` and `ALTER TABLE`, which run inside `Open`
    and so before the server answers at all, the backfill, and the down part,
    whose `DROP COLUMN` rewrites the table.
    The pass mark: the migration takes well under the update helper's 2 minutes
    (a quarter of it at most);
    if it does not, the block stops and the plan is revised.
    The backfill's and the down part's times go into `docs/store.md`.
- **The watermark and the migration.**
  The up migration and the down part both delete `log.settled_through`
  and `log.settled_rules`.
  A file taken down and up again has rows that an older binary wrote without the
  state, and a watermark left behind would pass over them.
  A test takes a file down, writes as the older binary does, and up again.
- **A restore** of `history` (D3).
  The log is restored whole with its ids moved above the live ones (`buildMaps`,
  `r.offset["log"]`; the copy writes `b.id + offset`).
  The ids a row names must move with it, in the restore's transaction:
  - `settled_by_id` of a restored row, where the backup has the column:
    plus the offset;
  - the `line` in the summary of a restored `settled` row (`json_set` on
    `data`), which names an alert by its id: plus the offset.
    Today that line is left as it was, and a settle of the backup settles
    nothing after a restore; the same change puts that right.
  - the watermark and the rules version are deleted in the same transaction,
    so that the backfill runs over the restored rows:
    by the server straight after its restore, in the background as at a start,
    or at the next start after a restore from the command line.

  The watermark is a settings row that a restore never carries.
  Tests: a non-zero offset, a backup from before the column and one with it.

### What the list reads after

`logAlerts` reads `EventQuery{Open: true}` (the literal terms above),
for the Cubes of `cubes` and the server, with the reader's visibility,
newest first, a page at a time (D4-A, "What is settled");
`lines=true`, `after` and the `seen` marks work on the rows as before.
`ends` is checked on each open row of a timed kind at the read.
`ownAlerts`, `openAmong` and `lastFactorResetOf` read the open rows of their
kinds in place of `settlingLines`; `factorResetsOf` keeps `namedLines`.
`settleLogAlert` reads its one row.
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
  `packaging/line` on `feat/0.21` says 0.21 since #906 was merged.
- **The migration's number** is `<N>` below:
  0300 in the build (D6-B), `min_reader` 300,
  and the next free number of 04xx after the renumbering gate (D5-B).
  The builder writes the number in as few places as the code allows,
  and lists them in Block 1's last commit message, for the gate.
- **The renumbering gate**,
  before Block 1's pull request and before any push of a block's branch for
  others to run.
  It is passed when:
  1. AP SetpointHistory's Block 2 is an ancestor of `origin/feat/0.21`
     (`git merge-base --is-ancestor`), so that 04xx loads there;
     if the owner wants the pull request earlier, the gate stops and asks.
  2. `origin/feat/0.21` is merged into Block 1's branch, and Blocks 2 and 3
     take Block 1's.
  3. The migration is renamed to the next free number of 04xx,
     with its down part, `-- min_reader`, its header, `store.sql`,
     `docs/store.md`, the tests, the fixture script and the fragment,
     in one commit:
     `fix(store): The log's settled column takes its number in 0.21's block`.
  4. No 03xx is left:
     `ls internal/store/migrations | grep '^03'` prints nothing,
     and `git grep -nE '\b0?300\b'` over the files of Block 1 finds no
     number of the migration.
  5. The store's tests, the released stores' and the downgrade's run again.
  6. The coordinating session confirms the gate in its message before the
     pull request is opened; the pull request's text names the final number.

### Block 1: Store

- [ ] **Goal:** the log's row says whether it is settled,
  written in the transaction of the line that settles it,
  and existing rows are brought to the same state (D1-A, D3).
- **Store** (`internal/store/`):
  - The base: `claude/alertsstored-021` with `origin/feat/0.21` merged,
    and nothing of AP SetpointHistory's branch (D6-B).
    This plan does not change `nextVersion`.
  - `migrations/<N>_log_settled.sql`:
    `ALTER TABLE log ADD COLUMN settled_by_id INTEGER`, the index `log_open`,
    the two settings rows deleted, `-- min_reader: <N>` (D3-A),
    and a header that says why it raises (after the gate: where 0400 did not);
    `<N>_log_settled.down.sql` drops the index and the column and deletes the
    two settings rows, and its header names what it loses;
    `migrations/store.sql` follows (`TestStoreSQL`, `-update`).
  - `events.go`:
    `Event.SettledByID`; `EventQuery.Open` (the literal terms of the partial
    index), the read of one open row by its id,
    and the worst level of the open rows as one aggregate; `SetSettler`,
    set once, and the `Settler` type with its transaction handle;
    `insertEvents` calls it after each insert that was not refused;
    a failure of its SQL fails the batch,
    a refused row (`refusedRow`) is dropped alone, unsettled, as today.
  - The daily pass (`PruneEvents`' caller) asks the settler for the timed rows
    that have ended and marks them settled by themselves;
    `pruneWalk` spares the open rows of the kinds the settler names.
  - `BackfillSettled`:
    walks the rows in id order from the watermark to the end it is given,
    in chunks of a transaction each, with the settler; it refuses to run,
    and the watermark never moves, without a settler.
    `log.settled_through` and `log.settled_rules` are settings rows that the
    API does not take and a restore never carries
    (listed in `docs/store.md` beside `auth.way_in`).
  - `restore.go`:
    a restore of `history` moves `settled_by_id` and the `line` of the restored
    `settled` rows by the log's offset and deletes the two settings rows,
    in its transaction (Analysis, "A restore").
- **Tests** (`internal/store/`, a fake settler):
  - migrating an empty file, and a file at every earlier version, to the latest;
    an older reader (a binary of an earlier schema refuses the file,
    naming `massimo store downgrade`); the raising migration's down part,
    from the binary and from the file (`TestRaisingMigrationsHaveDownParts`,
    `downgrade_test.go`);
    down, rows written without the state, and up again:
    the watermark is gone and the backfill reaches them;
  - a settling line's row and the settle of the rows it names commit together,
    and a failed batch leaves neither;
    a batch with a refused row writes and settles the others;
    an alert and the line that settles it in one batch, in both orders;
  - the settler's SQL error drops the batch;
    a row it cannot decode is skipped, warned of once, and the batch is written;
  - a row written with no settler is open; `InsertEvent` of the command line's
    kinds leaves every row open and settles nothing;
    two `Store` handles on one file, one without a settler:
    its rows are open, and the other's settle of them holds;
  - `SetSettler` beside a running writer, under `-race`;
    a second one is refused;
  - the query plans (`EXPLAIN QUERY PLAN`,
    as the other log queries' plan tests):
    the open page walks `log_open` with no sort on 100 000 open rows;
    with 10 000 ended holds,
    the daily pass marks them and the settler's read of the Cube's open rows no
    longer meets them; a line whose kinds are not marked open reads nothing;
    the prune's plan is unchanged (`TestEventsPrunePlan`);
  - an open row whose settling line was pruned stays settled;
    an open row of a kind a person settles outlives `log.keep_days`,
    and is pruned once settled;
  - the backfill is resumable (a stop in the middle, a second run finishes),
    does nothing on a log it has done,
    runs again over the open rows where the rules version differs,
    and opens no settled row;
  - a restore of `history` with a non-zero offset,
    from a backup before the column and from one with it:
    the restored rows' `settled_by_id` and `line` name the moved rows,
    and the watermark is gone;
  - the released stores still migrate (`TestMigratesReleasedStores`),
    and `tools/store-fixture/make.sh` logs a warning and the line that settles
    it, so that a later release's dump has a value in the column.
- **Measurements**
  (Analysis, "Measured in Block 1"), with their pass mark;
  the figures in `docs/store.md` and in the pull request.
- **Before the pull request:**
  the renumbering gate, above (D6-B).
- **Documents:**
  `docs/store.md` (section 5's `log` table,
  "Migrations" for <N> with its `min_reader` and its down part,
  "Restore by scope" for the offset, the backfill and the two settings rows).
- **CHANGELOG:**
  `CHANGELOG.d/0.21/Changed/claude-alertsstored-row.md`:
  the log keeps whether a warning is settled (a store change,
  the schema raises `min_reader`, which the bullet says).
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
    `bySettle` and `settledBy`, with the rules version, the per-kind marks,
    the timed rows' ends and (D8-A) the kinds a person settles;
    it is handed to the store in `New`.
  - `Run` (`server.go`) starts the backfill after `StartEvents`,
    in the background, on the server's context;
    a restore of `history` by the server starts it again.
    While it runs the alert routes answer as D7 says.
  - `logAlerts`, `ownAlerts`, `openAmong` and `lastFactorResetOf` read the
    open rows of their kinds (`storedLog` with `open`), a page at most;
    `factorResetsOf` keeps `namedLines`;
    `settlingLines`, `alertScan` and `settleScan` are removed, `flagScan` stays;
    `ends` is checked on each open row of a timed kind.
  - `getLogAlerts`:
    `limit`, `before`, `more` and `next_before` beside `after`,
    `seen` and `lines`; `level` from the aggregate;
    the devices' flags with the first page; `pending` (D7-A).
  - `settleLogAlert` reads the one open row of the id, with the reader's
    visibility and rights.
  - `GET /api/v1/me`:
    `more` beside its alerts; none while `pending`.
- **UI** (`internal/server/ui/src/log/alerts.ts`, `ui/src/chrome/`, parts):
  the log's alert view says "and older ones" where `more` is set and reads the
  next page by `next_before`; the ☰ sign and the count show "1000+";
  while `pending` the sign stays as it was and the view says so (D7-A);
  the text keys in the six language files;
  the types (`api.d.ts`, `make api-types`) follow the OpenAPI schema.
- **Tests:**
  - the flood: 5000 settled warnings (a `backup` failed, then ok,
    each pair) and then one old open alert of another kind is still listed;
    and the other way,
    a `command` failed and acknowledged with 1500 later command lines between is
    not listed;
  - an equivalence test: on generated logs of every kind in `settleRules`, in
    random order, the stored state and the oracle's `unsettled` agree, for
    the write-time path, for the backfill,
    and for the backfill beside a live writer;
  - the rules version: a test that fails where `settleRules` changed
    and the number did not;
  - the reader-rights tests are unchanged and pass: `TestFailedSignInStays`,
    `TestSettleFailedSignIn`, `TestMeFailedSignIns`, `TestLogAlertSettle`,
    `TestAlertsSettledByOrder` (a clock set back), `TestSettledSettles`, the
    factor-reset tests of Block 32;
  - timed alerts end by themselves; `limit`, `before`,
    `more` and `next_before` page the open alerts,
    with `after` and with and without `seen=true`; a flag alert moves no cursor;
    the level is of all of them;
  - a settle of an alert beyond page 1, by who may, and its refusals as today;
  - `pending` during a held backfill, on the list, on `/me` and on a settle,
    and the list after it;
  - a `login_pending` line is no alert and settles nothing;
  - a UI test of "and older ones", of "1000+" and of `pending`,
    in the four cases.
- **Documents:**
  `docs/api-v1.md` ("GET /api/v1/log/alerts": `limit`, `before`, `more`,
  `next_before`, `pending`, what `level` is of; the settle's 503; `/me`),
  `docs/api-v1-openapi.yaml`, `docs/ui.md`.
- **CHANGELOG:**
  `CHANGELOG.d/0.21/Fixed/claude-alertsstored-no-scan.md`:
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
| 1 | 1 | `claude/alertsstored-021` with `origin/feat/0.21` (D6-B) |
| 2 | 2 | Block 1's branch |
| 3 | 3 | Block 2's branch |

No release is cut between Blocks 1 and 2 without the owner's word: Block 1
raises `min_reader` (D3-A) and nothing reads the state until Block 2.
This plan merges into `feat/0.21` after AP SetpointHistory's Block 2
(the renumbering gate).

### Neighbouring plans on `feat/0.21`

| Plan | Shares | What follows |
|------|--------|--------------|
| AP SetpointHistory, Block 2 | `store/events.go` (the `INSERT`, `Event`, `EventQuery`, `eventsQuery`), `store.sql`, `server/log.go`, `docs/store.md`, 04xx; its D11-A and D12-A | whoever merges second merges `feat/0.21` and takes the next number; its migration after this one declares `min_reader` `<N>` |
| AP HouseSettings, Block 3 | `store/restore.go`, `store.sql`, `server/log.go`, 04xx | the same |
| The home page of all Cubes | the header's log count, perhaps | none known; read again before Block 2's pull request |
| AP Apartments (0.22) | `log.room_id`, and which log lines a scoped user or a guest sees | the open read takes the reader's visibility as `Events` gives it; Apartments' merge of `feat/0.21` applies its scopes to the alert list |

### Open points

- No decision is open.
- The renumbering gate stands between the build and Block 1's pull request.
- D7-A's two details that the owner was not asked (`/me` without its alerts,
  a settle's 503) are the plan's own.
- The owner's word for the first push and the pull requests.
- `docs/roadmap.md`, item 26 (v0.21), does not name this plan;
  the roadmap is the coordinating session's.
- The settings rows' names and the name of the migration are
  proposals a builder may improve, and says so in the pull request.

## Proposed commit message

The plan: `chore(aps): +AlertsStored v1.4`

Block 1:

```text
feat(store): The log row says whether a warning is settled

AP AlertsStored v1.4, Block 1, D1-A and D3-A: whether a warning or an error
is settled was worked out at every read from the newest thousand lines. The
row now keeps the id of the line that settled it, set in the transaction
that writes that line, and a backfill brings the existing rows to the same
state.

Key changes:
- internal/store/migrations/<N>_log_settled.sql: the column and the index
  of the open rows; min_reader raised, with a down part
- internal/store/events.go: the settler runs in the writer's transaction;
  the open rows can be read by their index
- internal/store/restore.go: a restore of history moves the ids a row
  names with the rows, and the state is worked out again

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
- v1.3 (2026-12-25): the plan review folded in; the design holds.
  A restore moves the ids a row names;
  the backfill runs in the background and has a rules version;
  the migration and its down part delete the watermark;
  the settler is set in `New`, gets the transaction alone and fails only on SQL;
  the answer has its own cursor, the settle reads one row,
  the level is one aggregate; ended timed rows are marked; one index;
  measurements with a pass mark;
  more tests. 0401 after AP SetpointHistory's 0400 (D6-A).
  D7 (the list during the backfill) and D8 (pruning) asked.
- v1.4 (2026-12-25): the owner's answers.
  D6-B, not the recommended A: Block 1 builds with a provisional 0300 and is
  renumbered into 04xx at a named gate before the pull request;
  the risk of a 0300 left in, and that 0300 is 0.20's next number, are stated.
  D7-A: `pending` during the backfill;
  `/me` and the settle's 503 are marked as the plan's own.
  D8-A: pruning keeps the open alerts a person has to settle.
