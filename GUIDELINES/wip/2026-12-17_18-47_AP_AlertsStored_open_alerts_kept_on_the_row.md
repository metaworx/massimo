# AP AlertsStored v1.23: Open alerts kept on the row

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
- release 0.21; pull requests into `main`, which is 0.21 now;
  merging them is the owner's
- the migration: 0303, `min_reader` 303, after
  `0302_guest_without_configure` (#1078), which `main` took first
- during the backfill the list answers `pending` (D7-A)
- pruning keeps open alerts a person must settle (D8-A),
  but failed sign-ins and the proxy's refusals age out again (D9-A),
  and so do failed and unconfirmed commands (D13-A)
- one index of the open rows, by kind, visibility and level
- floods of proxy alert rows: AP ProxyLimits' work, not this plan's (D10-D)
- Blocks 1 to 3 merged (#1082, #1092, #1101)
- Block 4, the follow-up of D14-A (the owner, 2026-12-30: "Build it"):
  a proxy client's failed `command` lines → the first at once,
  the equal ones of 5 minutes in one count line; equal = same device and key,
  whatever the client's address, the error and the payload
- D15-B (the owner, 2026-12-30):
  a counted line settles the older ones like it → 3 open rows at most
  that a room's command reads, however long a flood lasts;
  measured after 130 000 failures: 0.5 ms, before 2.3 s
- D16-B (the owner, 2026-12-30):
  a proxy client's command to radio address 000000, or that links a device to it
  → refused by the proxy, no command made, a proxy line of its own;
  before, 5 760 open rows a day with devices of the client's choosing;
  the refusals' own lines still add up, as the proxy's other refusals do:
  2 304 open rows a day from one address, about 6 000 a day for a Cube at most
- D17-A (the owner, 2026-12-30): left so, as for `proxy_discarded`
- D16-D not built (the owner, 2026-12-30):
  failed commands for made-up devices while the Cube is away,
  20 devices a loss at most, stay as they are
- `massimo maintenance off` settles the maintenance warning too
  (`server.SettleAlertsIn`)
- the Pi 1 pass mark (30 s) is not clearly met (28.7 to 34.1 s emulated,
  host load 55 to 62); Block 1 went in so on the owner's word (2026-12-28);
  no more is measured, no Pi 1 being available (the owner, 2026-12-30)

### Blocks

1. Store: the column, the index, the settle at write time, the backfill
2. Alerts: the list reads the open rows, the scan limits go
3. Docs: the store's and the API's text
4. Commands: a proxy client's repeated failed commands are counted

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
| Release | 0.21; it replaces 0.20. Built on `feat/0.21`, which was merged into `main` and retired (#934). | 2026-12-25 |
| Process | Plan and plan review by Fable, build and code review by Opus. | 2026-12-25 |
| Run | `PLAN++`; each block's pull request goes into `main`, and merging it is the owner's. | 2026-12-25 |
| Blocks | 0.21's migrations are 03xx; 0.20 has none; Apartments (0.22) takes 04xx. The numbering rule stays. | 2026-12-25 |
| D6 | Settled by that: the next free number of 03xx, which is 0301. D6-B's renumbering into 04xx is gone. | 2026-12-25 |
| D9-A | Failed sign-ins and the two proxy kinds age out after `log.keep_days` though open; the index of the open rows serves the reads by kind. It reverses D8-A for these three kinds. | 2026-12-25 |
| D7-A | During the backfill the alert list answers `pending`, and the ☰ sign stays. | 2026-12-25 |
| D8-A | Pruning keeps the open alerts that a person has to settle. | 2026-12-25 |
| D10-D | Floods of proxy alert rows from a LAN client: a rate limit with a count row, built under AP ProxyLimits; it does not hold this plan. | 2026-12-25 |
| D13-A | Open `command` and `unconfirmed` alerts age out after `log.keep_days` too. It narrows D8-A for these two kinds. | 2026-12-28 |
| D14-A | Block 2 merges as it is; a follow-up folds a proxy client's repeated failed `command` rows into one counted row. | 2026-12-28 |

**The release.**
v1.1 named 0.20 (the owner, 2026-12-20).
The owner, 2026-12-25: 0.21, built on `feat/0.21`.
Every pull request of this plan went into `feat/0.21` until that branch
was merged into `main` (#934); they go into `main` now ("The run").
The change touches the store,
so nothing of it goes to a maintenance branch either, as before.

**D5-B, the migration's number.**
The owner, 2026-12-20:
"just say the next open numbers of the release it will be built for".
The migration takes the next free number of its release's block,
read when Block 1 is built and again before its pull request.

**The blocks** (the owner, 2026-12-25, through the release session,
and recorded as D11-D of AP SetpointHistory v1.2,
read on `origin/claude/setpointhistory-b2-store`;
that revision is not on `origin/feat/0.21` yet, whose copy is v1.1):
01xx is 0.18's, 02xx 0.19's, **03xx 0.21's**,
04xx Apartments' (0.22). 0.20 has no migration,
and one it still gets before its cut takes no 03xx number.
The numbering rule stays (`nextVersion`: the last plus 1,
or the next multiple of 100); AP SetpointHistory's D11-A is dropped.
It replaces the blocks v1.2 to v1.4 named (03xx 0.20, 04xx 0.21).

This plan's migration is therefore **0301**, `min_reader` 301:
AP SetpointHistory's Block 2 was merged into `feat/0.21` first,
with `0300_log_setpoints.sql`, which keeps `min_reader` 202.
`<N>` below is 0301.
A migration merged after it takes the next number
and declares `min_reader` 301 or more ("D3-A in 0.21");
the coordinating session tells the session
"Programme and settings overview page" once Block 1 is merged.
D5-A, a fixed 0400, is not taken.

**The process.**
The owner, 2026-12-25: the plan is written by a Fable sub-agent
and reviewed by a Fable sub-agent;
each block is built by an Opus sub-agent and its code reviewed by another.
It replaces "built by Sonnet, reviewed by Opus" of v1.1.

**The run.**
The owner said `PLAN++`: Blocks 1 to 3 are built in order, signed,
each on its branch.
The owner, 2026-12-25, as the coordinating session passed it on:
"continue merging you blocks once green and remember to also sporadically
merge main into your target branch, if applicable."
v1.5 took that for pull requests into `feat/0.21`, merged once green.
Since then `feat/0.21` was merged into `main` and retired (#934,
merged 2026-12-25; the release session, on the owner's word),
and `main` is the line 0.21.
So each block's pull request goes into **`main`**,
and **merging it is the owner's**, as the contract says of `main`;
this replaces v1.5's and v1.6's "into `feat/0.21`, merged once green"
wherever the text below still names that branch.
The plan's retirement is not part of the run.

### The number and `main` at v1.9

`main` holds `0301_config_runs.sql` (AP HouseSettings), so D5-B gives this
plan **0302**, `min_reader` 302; `nextVersion` allows no other number but a
new block's 0400, which is Apartments'.
The only other claims of a 03xx number above 0301 are on `feat/heatsource`
and `feat/mail`, which hold Apartments' migrations under their old numbers
and their own after them, all to be renumbered into their releases' blocks.
Where this document says 0301 for this plan's migration, it means 0302,
and 300 for "the version before it" means 301.

Two changes of `main` reach the blocks:

- **A settings run** (`config_run`, AP HouseSettings) is a kind that ends at
  its own time: `settleRules` holds it, so it is a timed kind of the stored
  state too. No line settles it, so the rules' version stays 1,
  which no released server has had before.
- **A proxy's count lines** (AP ProxyLimits, Block 1, `summary.more` and
  `summary.like`) are rows of their kind and are settled as it is.
  The writer records a row's id for the line that counts more like it
  before it settles by that row.
  The equivalence test's logs hold count lines,
  and a test writes counted lines through the writer.

### The number and `main` at v1.10

`main` holds `0302_guest_without_configure.sql` (#1078) after
`0301_config_runs.sql`, so D5-B gives this plan **0303**, `min_reader` 303.
Where this document says 0301 or, in "The number and `main` at v1.9", 0302 for
this plan's migration, it means 0303, and "the version before it" is 302.
The measurements dated before v1.10 were taken under the number they name.

`0302_guest_without_configure` deletes one row of `role_capabilities` and
keeps `min_reader` 202.
It touches neither the log nor `settings`, and who may see or settle an alert
is asked of other capabilities than `configure`,
so the column, the backfill and the down part stay as they were.
This plan's down part takes a file back to 302;
the guest's `configure` stays gone there, as 0302's down part gives nothing back.

### The command line and `main` at v1.12

Block 1 is merged (#1082). Three changes of `main` reach Block 2:

- **The maintenance mode** (`maintenance`) is a warning that the mode's next
  line settles, and `massimo maintenance off` writes that line itself.
  A store of the command line has no settler, so the warning would stay open.
  Block 2 adds `server.SettleAlertsIn`,
  which gives the command's store the server's rules before it writes the line.
  It is the one line of the command line's that settles an alert;
  the others are still written without a settler and settle nothing.
- **`proxy_reset_refused`** (AP ProxyLimits, Block 3)
  is a kind that a person settles and that any client on the LAN can cause.
  It is `byAge: true`, as D9-A has it for `proxy_discarded` and
  `proxy_delete_refused`; without it a client could fill the log
  with rows that are never pruned.
  Where this document names those two kinds with `login_failed`,
  it means this one too.
  `TestOldAlertsAnybodyCausesArePruned` asks it of every `proxy_` kind in the
  rules that a person settles.

- **The server backups' card** (AP IncidentTools, Block 11)
  reads the alert list for its warning after all passwords were removed.
  It reads page after page until it finds the removal,
  and on `pending` it keeps what it showed and asks again every 5 seconds
  while Maintenance is shown, since no event says that the backfill is through.

The rules' version stays 1, since no released server has had it.

### Asked at v1.3, taken at v1.4

The owner, 2026-12-25: D7-A and D8-A.

- **D6.
  Which number does Block 1 build with?**
  Asked at v1.3 while 0.21's block was taken to be 04xx,
  which `nextVersion` refuses after 0204.
  The owner took B at v1.4, a provisional 0300 renumbered into 04xx before the
  pull request, and not the recommended A, a merge of AP SetpointHistory's
  branch for its rule change.
  The owner's later word on the blocks ("The blocks", above) settles it:
  0.21's block is 03xx, the rule stays,
  and 0300 is no provisional number but the block's first,
  which AP SetpointHistory took by merging first; this plan has 0301.
  D6-B's renumbering gate and its stated risks (a 0300 left in,
  0300 as 0.20's next number) fall away with the 04xx target;
  what is left is one check before the pull request (Implementation Plan,
  "The number check").
  Options A, C and D are not taken; git keeps their text.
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

### Asked after the code review, taken at v1.6

- **D9.
  Do the open alerts that anyone can cause stay for ever?**
  The Fable review of the built blocks measured it:
  whoever reaches the sign-in page writes a `login_failed` row with each try,
  and a refused proxy client a `proxy_discarded` or `proxy_delete_refused`.
  Under D8-A none of them is ever pruned while open,
  so their number has no bound,
  and at 500 000 open rows one poll of the alerts held the store's one
  connection for about 4.7 s.
  - **A (taken, recommended; the owner, 2026-12-25).**
    `login_failed`, `proxy_discarded` and `proxy_delete_refused` age out after
    `log.keep_days` again, open or not, as before this plan.
    It reverses D8-A for these three kinds alone:
    a second factor's reset and the other kinds a person settles stay kept.
    A second partial index keeps the reads by kind fast within that time.
    As built, it is no second index:
    `log_open` itself leads with the kind (Analysis, "Index").
  - B, not taken.
    D8-A stays for all kinds, with the index alone.
  - C, not taken.
    D8-A stays, with the index and a settle of all failed sign-ins up to one.
  - D, not taken.
    Ship as built.

### Floods of proxy alert rows, taken at v1.8

- **D10.
  What bounds the proxy alert rows a LAN client can cause?**
  A refused client on the LAN proxy writes a `proxy_discarded` or
  `proxy_delete_refused` row with each try (D9).
  - **D (taken; the owner, 2026-12-25).**
    A rate limit that counts instead of ignoring rows:
    equal rows are written once and then as one count row.
    It is built under AP ProxyLimits and does not hold this plan.
  - A, not taken: a plain rate limit, as a separate fix.
  - B, not taken: settle in small batches.
  - C, not taken: accept it.

### Commands that nobody settles, taken at v1.13

- **D13.
  Do open `command` and `unconfirmed` alerts stay for ever?**
  A person may settle both (`hand`), so D8-A kept them past `log.keep_days`.
  A client of the LAN proxy can cause any number of them,
  a command that fails or a write that nobody confirms, as it can the refusals of D9.
  - **A (taken; the owner, 2026-12-28).**
    Both age out after `log.keep_days`, open or not: `byAge: true` on both,
    as D9-A has it for the sign-ins and the proxy's refusals.
    It narrows D8-A for these two kinds.
    What a person settles and nobody can cause at will stays kept:
    a second factor's reset, `open_setup`, `invalidated` and `wall_reset`.
  - B, not taken.
    Only the rows that the LAN proxy wrote age out.
  - C, not taken.
    Both stay until somebody settles them.

  The index stays as D9-A has it, and the migration as Block 1 merged it.
  `log_open` leads with the Cube and the kind, whichever kind it is,
  so the reads by kind find these two as any other,
  and a command's settling reads its own device's rows in it.
  The prune does not use it: it walks `log_cube_time`
  and asks each row's kind, of a list that is two longer.

### What an acknowledged command reads, taken at v1.14

- **D14.
  What bounds the open failed room commands that an acknowledged one reads?**
  A command acknowledged settles the failed ones of its device and key.
  A room's commands name no device, so each one acknowledged reads every open
  failed room command of its Cube, in the transaction that writes its line.
  Measured by the reviewer of Block 2 on 2026-12-28,
  on the owner's workstation at `nice` 10:

  | Open failed room commands | One acknowledged takes |
  |---|---|
  | 43 000, a day of one LAN address | about 0.9 s |
  | 130 000 | 2.6 s |

  D13-A bounds them by `log.keep_days`, not within that time.
  The proxy's own lines are counted by `proxyCounter` (AP ProxyLimits, Block 1),
  but the `command` rows of its clients come from the queue and do not pass it.
  - **A (taken; the owner, 2026-12-28).**
    Block 2 merges as it is.
    A follow-up folds repeated failed `command` rows of proxy clients into one
    counted row, as D10-D has it for the proxy's own lines ("Open points").
  - B, not taken.
    The folding is built into Block 2.
  - C, not taken.
    Only commands to the address 000000 are refused, before a row is written.

### Open rows across the windows, taken at v1.18

- **D15.
  What bounds the counted rows over the time the log is kept?**
  D14-A counts as `proxyCounter` does: the first line at once,
  the equal ones of 5 minutes in one count line.
  That bounds the rows of one window, not their sum.
  A client that keeps failing leaves a first row and a count row
  without a device each 5 minutes,
  and a third where it names more than ten devices:
  576 to 864 open rows a day that a room's command of the Cube reads,
  whatever the client varies; those with a device are D16's
  (Analysis, "A proxy client's failed commands").
  They stay open until `log.keep_days` takes them (D13-A),
  and every acknowledged room command still reads them all.
  The times of this table are worked out from D14's, about 21 µs a row;
  what was measured for B follows it.

  | | Open rows a room's command reads | One acknowledged takes |
  |---|---|---|
  | today, one address, after 30 days | 1 300 000 | about 27 s |
  | A, after 30 days | 17 280 to 25 920 | about 0.35 to 0.55 s |
  | B, at any time | 3 at most | as with none |
  | C, after 30 days | 1 440 to 2 160 | about 0.03 to 0.05 s |

  - A, not taken.
    The windows alone, as D14-A is worded.
    No rule of what settles what changes.
    The rows grow with `log.keep_days`, and without end where it is 0.
  - **B (taken; the owner, 2026-12-30).**
    A, and a counted line settles the older counted ones like it:
    a proxy client's failed command that is written, or a count of them,
    settles the open ones of the same device and key that proxy clients
    caused before it; a count line leaves the line it counts open.
    The newest failure and its count are the alert, as the newest `slots`,
    `cube_clock` and `clock` line already is (`any`);
    the older ones stay in the log, settled by the newer.
    At most a first row, its count row and one row for the further devices
    are open among those a room's command reads, at any time,
    whatever `log.keep_days` is, and after a restart or a kill too,
    since the store settles them and nothing is remembered for it.
    Why: it is the one option whose bound does not grow with time,
    and it costs one condition in the rule of `command`.
    A failed command of a user, the API or a schedule is no counted line:
    it settles nothing and is settled as today.
  - C, not taken.
    A, with a window of one hour for these lines.
    No rule changes; a count comes up to an hour late,
    and the rows still grow where `log.keep_days` is 0.

  **Measured in Block 4** on 2026-12-30, on the owner's workstation
  at `nice` 10, on synthetic lines in a store in a temporary directory:
  the batch that writes the line of an acknowledged room command
  whose key settles none of them, 21 times for each row.
  The load is the 1-minute average of 16 cores, before and after.

  | Failed room commands before it | Open rows | Median | Least | Most | Load |
  |---|---|---|---|---|---|
  | none | 0 | 0.20 ms | 0.15 ms | 3.1 ms | 18.6, 18.6 |
  | 43 000, each written, as before Block 4 | 43 000 | 1.01 s | 0.62 s | 1.93 s | 17.9, 16.6 |
  | 130 000, each written, as before Block 4 | 130 000 | 2.31 s | 1.65 s | 5.69 s | 14.7, 14.8 |
  | 43 000 through the counter, 30 a minute | 2 | 0.39 ms | 0.30 ms | 12.0 ms | 14.8, 14.8 |
  | 130 000 through the counter, 30 a minute | 2 | 0.49 ms | 0.36 ms | 0.84 ms | 13.9, 13.9 |

  The pass mark, no longer than with none within the spread of the runs,
  is met by the ranges, which overlap;
  the medians are 0.2 to 0.3 ms above, the read of the two open rows,
  and do not grow with the failures before.
  The host was not quiet.

### Failures for devices of a client's choosing, B taken at v1.20

- **D16.
  What becomes of a proxy client's line that is refused before it is sent,
  and that names a device?**
  Up to v1.18 this plan said that a failure at no cost has no device.
  That is wrong; both reviewers of Block 4 reproduced the contrary.
  `cube.CheckZero` refuses an `s:` to radio address 000000,
  and also one that adds or removes the link partner 000000,
  whatever device the line is for.
  Its step fails with that device as the target, and nothing was sent.
  A client can so fail commands for any address it likes,
  one the Cube does not know among them.
  As Block 4 was built then, ten devices had lines of their own in 5 minutes,
  a first and a count each, which only a line of the same device settled:
  5 760 open rows a day where the client names new devices all the time,
  about 173 000 after 30 days of `log.keep_days`.
  They were open alerts of the list and of its count.
  A room's command still read 3 rows at most,
  but passed over these in the index;
  what that takes with so many was not measured.
  The figures are worked out from the window and the cap.
  - A, not taken.
    A proxy client's line refused before it is sent (`cube.ErrZeroAddress`)
    is logged and counted as one of no device, with the empty key.
    It needs one condition where the line is made and no new kind,
    but the two debug lines and the two rows of `commands` stay for each,
    and any acknowledged command without a device settles the alert.
  - **B (taken; the owner, 2026-12-30: "EXEC D16-B").**
    The proxy refuses such a line before a command is made of it,
    and counts it as a line of its own, as its other refusals
    (`proxyCounter`; AP ProxyLimits, Block 1).
    It saves the two debug lines and the two rows of `commands`
    that each refused line cost,
    and no line of a device comes of it.
    The proxy asks `cube.CheckZero` itself, on the lines as they would go,
    so that it and the Cube client cannot differ.
  - C, not taken.
    It stays as built, and the documents say so.
  - D, not taken (the owner, 2026-12-30: "Don't build D16-D"; asked at v1.20).
    Beside B: a proxy client's failed command for a device that the Cube
    does not know is logged and counted as one of no device.
    What it would still change was tried in Block 4 with the fake Cube away:
    25 `s:` lines to 25 made-up addresses left ten failed lines,
    each with its made-up device, and one line that counts the other 15.
    A client can do so only while the server's connection to its Cube is down,
    or the Cube silent and not yet taken as lost,
    and only on a connection it already had:
    the proxy closes these two minutes after the loss (`Options.LostGrace`)
    and greets no new one.
    Two minutes touch two windows at most,
    so that one loss leaves 20 made-up devices at most,
    a first line and a count each.
    A line that the Cube discards is no failure of a proxy client's
    and writes no warning.
    For D: no line then names a device that nobody has.
    Against it: a device just paired, which the server does not list yet,
    would lose its name in the log, for a case that an outage alone opens.
    B took what was free at any time; what is left stays as it is.

### Refusals that stay open, taken at v1.22

- **D17.
  What bounds the open lines of the refused commands over the time the log is kept?**
  Each `proxy_command_refused` line, and each count of them,
  is an open alert until a person settles it
  or `log.keep_days` takes it (D16-B, `byAge`).
  Two are equal where the client's address and the line's letter are.
  One address that sends all four letters (`s:`, `t:`, `r:`, `z:`)
  leaves 2 304 open rows a day, measured in the reviews of Block 4:
  a line and a count for each letter, every 5 minutes.
  Several addresses leave about 6 000 a day for a Cube at most,
  worked out from the cap: ten lines, their counts and one for the rest,
  every 5 minutes.
  No acknowledged command reads them, since they are of another kind;
  they are open alerts of the list and of its count.
  - **A (taken; the owner, 2026-12-30).**
    It stays so, and this plan records it.
    Why: `proxy_discarded` has the same limit,
    and the owner left the proxy's refusals to their age (D9-A)
    and their floods to AP ProxyLimits (D10-D);
    one kind of refusal bounded otherwise than the others would need a reason
    that the others do not have.
  - B, not taken.
    Each new `proxy_command_refused` line settles the older ones of its kind,
    as D15-B has it for the counted commands,
    so that the newest and its count are the alert.
    The open rows then no longer grow with time.
    Against it: a refusal from one address settles another's,
    so that the alert list names the last client alone;
    the older lines stay in the log.

  Block 4 is built as A has it.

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
    It comes from one SQL aggregate over the reader's open rows.
    Where the aggregate cannot tell, the server looks on:
    a guests' manager's failed sign-ins, whose names are in the lines' JSON,
    and the holds, lockouts and settings runs that may have ended.
    This differs from today for a reader without `seen=true`,
    whose `level` was of the unseen alerts alone; the web UI sends `seen=true`.
    v1.2's reading (the level of what the request selects) is withdrawn.
  - **The work of one answer is bounded** (as built):
    ten reads of 1000 rows at most, for the page and for the level alike.
    A reader who may see few of the rows gets a short page with its cursor
    and goes on from there.
    Where the search for the level ends with older rows left,
    `level` answers `warn`, never empty.
  - `GET /api/v1/me` looks for a person's own failed sign-ins among the
    newest 1000 open ones of all names,
    and `"failed_sign_ins_more": true` says that older ones were not looked at
    (v1.3 named the field `more`).
  - The ☰ sign and the log's count show "1000+" where `more` is set.
- **D3-A in 0.21.**
  `min_reader` never falls from one migration to the next (`loadMigrations`
  refuses it),
  so every migration numbered after this one declares at least `<N>`,
  AP HouseSettings' among them where it comes later;
  its "`min_reader` unchanged" then means `<N>`, not 202.
  AP SetpointHistory's 0300 came first and keeps 202;
  its header says that a raise "would keep nothing out", of its own columns,
  and this plan's header says why 0301 raises all the same:
  a binary for 300 writes settling lines without the state.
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
Its number is one of 03xx, 0.21's block (D5-B, "The blocks"):
0300 follows 0204 by the rule as it is, and 0301 follows 0300.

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
  One, as built with D9-A:
  `log_open ON log (cube_id, kind, visibility, level, id, device) WHERE +level
  > = 4 AND settled_by_id IS NULL`.
  There is no `log_open_kind`; v1.6's second index is not built.
  - It holds the open rows alone, each Cube's by their kind,
    their visibility and their level, and in id order within these.
    A read goes to the kinds, the visibility and the level it wants,
    however many rows of others are open:
    anybody on the network can have a failed sign-in written.
    With the device, one device's rows are found in the index too.
  - SQLite uses a partial index only for terms that imply its `WHERE`,
    and cannot tell it of a bound value (the comment on `warnTerm`),
    so the query writes the literals, as `warnTerm` does.
  - Earlier shapes: `(cube_id, id)` at v1.3,
    `(cube_id, id, kind, device)` as first built.
    Both walked every open row of the Cube for a read of one kind.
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
  - **No scan for nothing** (as built).
    Most lines of a settling kind, every state of a `command` among them,
    settle nothing.
    - A rule may carry `when`, asked of the later line alone and first:
      whether it can settle any row at all, by its state or its outcome,
      as a command only sent cannot.
      The store reads nothing for such a line.
    - The store remembers which kinds of each Cube may have an open row,
      and reads nothing for a line whose kinds have none.
      It reads them again once a day, after a failed batch, and once another
      connection has written to the file (`PRAGMA data_version`).
    - Of a kind that only its own device's lines settle it reads that device's
      rows alone, found in `log_open`.
  - A store with no settler (the command line, but for `maintenance off`,
    "The command line and `main` at v1.12") leaves every row open
    and never moves the watermark;
    the lines it writes are settled by nothing but a person,
    whose `settled` line names them.
- **Backfill.**
  The server applies the same rules to the rows that were there before,
  in id order, in chunks, each its own transaction,
  advancing its mark in the settings row `log.settled` (one row, as built:
  `rules`, `through`, `end` and `done`; v1.3 planned two rows).
  A transaction takes at most 5000 ids,
  100 lines that may settle a row or are open, or about 200 ms,
  so that the writer and the reads go on between two.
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
  - **The prune waits for it** (as built):
    until the backfill is through, the prune takes no row of the log,
    since a line it has not read may settle a row that would then stay open.
  - A kill leaves it where it was, and the next start goes on.
  - **A rules version** is stored in the same row (`rules`,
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
    (a quarter of it at most, 30 s).
    On the Pi 1 class 0301's statements took 35 to 45 s,
    measured while the host's load was about 60, so the mark was not met
    and the figure was not a fair one.
    Measured again on 2026-12-26 they took 28.7 to 34.1 s, on a busy host too,
    and the owner dropped any further measurement on 2026-12-30
    ("Open points", "The Pi 1 pass mark").
    The backfill's and the down part's times go into `docs/store.md`.
- **The watermark and the migration.**
  The up migration and the down part both delete `log.settled`.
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
  - the settings row `log.settled` is deleted in the same transaction,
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

### A proxy client's failed commands

Read on `origin/main` of 2026-12-30, "merge:
maint/0.20 into main, with the sent mode kept for a boost (#1131)",
for Block 4.

- **Where the rows come from.**
  A line a proxy client passes on is a command of the queue
  (`proxy.go`, `handle`): `Passthrough`, no `Key`,
  its `Target` the address of an `s:` line and none for any other line,
  its `Asked` the server's `askedBy` with `by` `proxy` and the client's
  `remote` (`proxyCommand`, `server/proxylog.go`).
  The queue's observer writes a line of the log for each state of its step
  (`stepObserver.stepEvent`, `server/commands.go`):
  `queued` and `sent` at debug, `acknowledged` at info,
  and `retried`, `failed` and `dropped` at warn.
  `retried` does not occur for a proxy client:
  the queue does not send a `Passthrough` command again.
  They go through `rt.emit`, not through `proxyCounter`,
  whose lines are the proxy's own (`proxyEvent`).
- **What failed at no cost** (before D16-B; the proxy refuses it since).
  The Cube client refuses a line to radio address 000000 before it is
  sent (`cube.CheckZero`, `cubelan/client.go`), and the step fails.
  The line of an `s:` to that address, and of a `t:`, `r:` or `z:` that names it,
  has no device.
  An `s:` that adds or removes 000000 as a link partner is refused as well,
  whatever device it is for, and its line has that device:
  a client could fail commands for devices of its choosing at no cost (D16).
  The client got no reply to any of these, tried on the fake Cube,
  and gets none now.
  The proxy lets an address send 30 radio commands a minute
  (`proxy/limits.go`), which is D14's 43 000 rows a day;
  the limit is by address, so a client with several addresses,
  as IPv6 gives it, writes that many times as much.
  The other failures a client cannot have at will:
  a Cube whose link is down, a reply that does not come.
- **What the read costs.**
  The rule of `command` has `device`, so the store reads the open rows of
  the acknowledged line's device alone (`settleOpen`, `store/settle.go`).
  A room's command has none, and reads every open row without one:
  each is decoded, since the key that `sameCommand` compares is in the JSON.
  The rows of a device are passed over in the index, not decoded.
- **What is equal.**
  The rule compares the device and the key, so two failed lines of proxy
  clients are equal where their device and their key are: both are settled
  by the same acknowledged command, and a count row that keeps them is
  settled as the row it counts (D14-A).
  The key of a proxy client's command is empty today.
  Nothing else is compared:
  - not the client's address: `proxyCounter` has it in its key,
    and one program with many addresses would then be as many lines;
  - not the error, the state (`failed`, `dropped`, `retried`) nor the
    step: a client can vary the first, and the step differs with every
    command;
  - not the payload, which the step's line does not hold.

  Reconnecting changes nothing: the counting is a Cube's, not a connection's.
  What a client can still vary is the device,
  by commands that fail while the Cube is away (D16-D):
  ten devices are written in a window,
  and the further ones counted in one line without a device, as
  `proxyCounter` caps its differing lines.
  So a window leaves 21 rows at most, of which 3 have no device
  (a first, its count, the rest), whatever the client does.
- **`before` is by kind, and would end every window.**
  `rt.emit` asks `proxyLines.before(ev.Kind)`, which writes the pending
  counts of every kind related to the line's and ends the window of a
  kind that the line's kind settles.
  `command` settles `command`, and every state of every command is a
  `command` line, the `queued` of the next failing one among them:
  asked by kind, each command would end the window, and nothing would be
  counted.
  For these lines it is asked of the line: only one that can settle
  (`canSettle`: an acknowledged command) writes the pending counts,
  and only those of its own device and key, whose counting it ends.
- **The count line** is a `command` line of the source `queue` at warn,
  with the device, the serial, the room, the key and the state of the line
  it counts, `more` and `like`, and no step and no command row.
  It is an alert of its own, settled as its kind is
  (AP ProxyLimits, D3-A), and goes by its age (D13-A):
  the prune and the alert list need nothing.
  The page words a count line only for the kinds that begin with `proxy_`
  (`ui/src/log/text.ts`), and the server's own log only for the source
  `proxy` (`eventMessage`): both need the `command` count's words,
  in the six languages.
- **Successes in between** (found while building).
  A client's command without a device, such as `m:` or `z:`,
  has the device and the key of a failed one like it: none, and the empty one.
  Each one acknowledged settles the failures before it and ends their
  counting, so that a client that fails and succeeds in turn
  still has one warning line written for each failure.
  Those rows are settled, and no command reads them;
  the log grows by them until the prune takes them.
- **What is not lost.**
  Every command of a proxy client keeps its row in `commands` with its
  outcome and the client's address, counted or not;
  a counted one has no outcome line in the log,
  so `GET …/log?command=<id>` shows its `queued` and `sent` alone.
- **What still grows.**
  The `queued` and `sent` lines of each command, at debug,
  and its two rows in `commands` are written before the outcome is known.
  They are no alerts and nothing reads them to settle;
  they go by their age.
  The proxy's own text line, "proxy: command failed", is written for each too.
  A limit on them is not this plan's (`docs/roadmap.md`, item 33).
- **`unconfirmed` needs nothing.**
  It is written for a write that the Cube took and a device does not show,
  so each costs a radio command, which the duty cycle and the proxy's limit
  bound; a newer write of a kind replaces the older one to the same device
  (`confirm.go`), so a device has one open write of a kind at a time.
  Its rule reads the open rows only for a re-send that every member shows,
  which the server sends and a client cannot cause.
- **The stop.**
  The server closes `proxyLines` before the steps' worker is flushed
  (`server.go`, `Run`), so the step lines of the commands drained at the
  stop would come after the close.
  The counting of commands closes after that flush and before the store's
  writer stops; a line after it is written as it is.
  A kill loses the counts of 5 minutes at most, as it does the proxy's;
  the commands' rows are there all the same.
- **The rule and its version** (D15-B).
  `command` gets `any`, and its `when` and `match` let a counted line settle
  counted ones.
  No line of a log written before has the mark of a counted line,
  so no line settles other alerts than before:
  `settleVersion` stays 1, and `TestSettleVersion` gets the new sum.
  There is no migration, and an older reader loses nothing.
  The line of the further devices is settled by the next such line
  or by a person, not by an acknowledged command, which has no `rest`.
- **A restore moves the `like`** (found while building).
  A restore of the history moves the ids that count lines name,
  and did so for the source `proxy` alone (`store/restore.go`);
  a command's count line has the source `queue`
  and would have named another line after it.
  Block 4 moves both.

## Implementation Plan

The owner said `PLAN++` (Discussion, "The run"):
after the review of this revision the blocks are built in order and committed
locally.
Each block's branch is pushed and its pull request into `main` opened;
merging it is the owner's (Discussion, "The run").

- **Who.**
  Each block is built by an Opus sub-agent in a worktree and on a branch of its
  own,
  and its code is reviewed by another Opus sub-agent before its last commit;
  this plan is reviewed by a Fable sub-agent first.
  No agent writes into another session's worktree.
- **Where.**
  Each block is one pull request into `main`,
  the next block's branch starting from the one before;
  `origin/main` is merged in before it, never a rebase.
  The plan's own commits are on `claude/alertsstored-021`,
  cut from `feat/0.21` before its merge, and Block 1's branch holds them,
  so that they reach `main` with Block 1.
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
  by the block's pull request.
- **CHANGELOG.**
  A shipped-code commit carries its fragment,
  `CHANGELOG.d/0.21/<Heading>/<slug>.md`,
  one bullet of at most 3 lines wrapped at 73,
  so each of Blocks 1 and 2 has its own; Block 3 is documents alone.
  `packaging/line` on `main` says 0.21 since #934.
- **The migration's number** is `<N>` below: 0303, `min_reader` 303
  ("The number and `main` at v1.10").
- **What is built.**
  Blocks 1 to 3 are merged (#1082, #1092, #1101).
  Block 4 is built, the owner having said "Build it" on 2026-12-30,
  on `claude/alertsstored-b4`, from `origin/main`,
  with D15-B; its pull request is not opened yet.
  D9-A is built with
  the one index above, and `byAge` on the rules of `login_failed`,
  `proxy_discarded` and `proxy_delete_refused` (`settleRules`),
  which the prune reads;
  since v1.12 on `proxy_reset_refused`,
  and since v1.13 on `command` and `unconfirmed` (D13-A).
  The plan's text follows them where it says "as built".
  The Fable review's check of the last state ("merge:
  The alert store's smaller plan test into the documents' branch") found nothing
  to fix.
- **The number check**, before Block 1's pull request and again before its
  merge: `git ls-tree origin/main internal/store/migrations/` after a fetch.
  Where it holds no 0301, the number stays.
  Where it holds one, `origin/main` is merged and the migration takes
  the next free number, with its down part, `-- min_reader`, its header,
  `store.sql`, `docs/store.md`, the tests, the fixture script and the fragment,
  in one commit, and the store's tests run again;
  the loader refuses two files of one number, so it cannot be missed.
  Done: Block 1 is merged with 0303, after `main`'s 0302.

### Block 1: Store

- [ ] **Goal:** the log's row says whether it is settled,
  written in the transaction of the line that settles it,
  and existing rows are brought to the same state (D1-A, D3).
- **Store** (`internal/store/`):
  - The base: `claude/alertsstored-021` with `origin/main` merged.
    This plan does not change `nextVersion`.
  - `migrations/<N>_log_settled.sql`:
    `ALTER TABLE log ADD COLUMN settled_by_id INTEGER`, the index `log_open`,
    the settings row `log.settled` deleted, `-- min_reader: <N>` (D3-A),
    and a header that says why it raises;
    `<N>_log_settled.down.sql` drops the index and the column and deletes the
    settings row, and its header names what it loses;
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
    `pruneWalk` spares the open rows of the kinds the settler names (D8-A):
    those a person settles, less `login_failed`, `proxy_discarded` and
    `proxy_delete_refused` (D9-A) and, since v1.13, `command` and
    `unconfirmed` (D13-A), which go by their age;
    it takes nothing until the backfill is through.
  - `BackfillSettled`:
    walks the rows in id order from the watermark to the end it is given,
    in chunks of a transaction each, with the settler; it refuses to run,
    and the watermark never moves, without a settler.
    `log.settled` is a settings row that the
    API neither takes nor gives and a restore never carries
    (listed in `docs/store.md` beside `auth.way_in`).
  - `restore.go`:
    a restore of `history` moves `settled_by_id` and the `line` of the restored
    `settled` rows by the log's offset and deletes the settings row,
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
    and is pruned once settled; an open `login_failed`,
    `proxy_discarded` and `proxy_delete_refused` older than `log.keep_days` is
    pruned, a second factor's reset is not (D9-A);
    nothing is pruned before the backfill is through;
  - the plans of the reads by kind at 500 000 open rows of one kind use the
    index by its kind, and the time of an alert poll there is measured (D9-A);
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
  the number check, above.
- **Documents:**
  `docs/store.md` (section 5's `log` table,
  "Migrations" for <N> with its `min_reader` and its down part,
  "Restore by scope" for the offset, the backfill and the settings row).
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

### Block 4: Commands

- [x] **Goal:** a proxy client's failed commands that repeat are one written
  line and a count, and the open rows that an acknowledged command reads
  stay few however long a client keeps failing (D14-A, D15-B).
- **The counting** (`internal/server/`):
  - `proxycount.go`: the counter is made general, not copied:
    what makes two lines equal and what a count line is are the counter's
    to be told.
    The proxy's own lines keep theirs (`proxyKey`, the summary, the source
    `proxy`), and their tests pass unchanged.
    A Cube gets a second counter for its commands (`rt.commandLines`),
    with the same window and cap (`proxyWindow`, `proxyDiffering`;
    AP ProxyLimits, D1-A) and the same clock of the tests (`proxyAfter`).
  - Equal are two lines of the same device and key (Analysis, "What is equal").
    A window writes the lines of ten devices,
    and counts the further ones in one line.
  - A written line of the counter carries `summary.asked`, `proxy`,
    the mark of a counted line, and `summary.remote`,
    the client's address without its port.
    A count line carries the device, the serial, the room, the key and the
    state of the line it counts, `asked`, `more` and `like`,
    and `remote` where every counted line had the first's.
    The line of the further devices carries `asked`, `more`, `like` and
    `rest`, and no device.
  - `commands.go`, `stepEvent`: a line at warn of a command whose `Asked`
    is a proxy client's goes to the counter in place of `rt.emit`;
    every other line goes as today.
    A counted line reaches neither the log, the stream nor the server's own
    log, as the proxy's counted lines do not.
  - `rt.emit`: before a `command` line that can settle (`canSettle`),
    the pending counts of its device and key are written,
    and their counting ends, so that the next failure is written at once
    (Analysis, "`before` is by kind").
    No other line writes or ends anything of the commands' counter.
  - The counter closes at the Cube's removal as `proxyLines` does,
    and at the server's stop after the steps' worker is flushed
    (Analysis, "The stop").
  - `store/restore.go`: a restore moves the `like` of a command's count line
    (Analysis, "A restore moves the `like`").
  - Before the change the builder looks for what reads a command's outcome
    from its line of the log and not from its row in `commands`,
    in `internal/server` and `ui/src`, since a counted command has no such
    line, and names what it finds in the pull request.
- **The rule** (D15-B; `logalerts.go`, `settler.go`):
  - `command` gets `any`.
    Its `when` holds for an acknowledged line, as today,
    and for a counted one (`asked` is `proxy`, at warn).
  - Its `match` is `sameCommand` and the same `rest`, and then:
    the later line is acknowledged; or both are counted,
    and the later one's `like` is not the alert.
  - `settleVersion` stays 1; `TestSettleVersion` gets the new sum and the
    names of the new functions.
- **The refusal** (D16-B; `proxy/proxy.go`, `passthrough`):
  - a client's line that `cube.CheckZero` refuses is not passed on:
    an `s:` to 000000 without the room flag, one that adds or removes 000000
    as a link partner, a `t:`, an `r:` and a `z:` that name it.
    It is asked of the lines as they would go,
    after the virtual wall thermostats and the hidden devices.
  - No command is made, so that there is no row and no line of one,
    and the client gets no reply, as before.
  - The line is `proxy_command_refused` at warn, with the client's `remote`,
    the `line`'s letter and `why` `zero_address`, and no device,
    which a client could vary; the server's own log has the whole command
    at debug.
  - It is settled by a person, or leaves by its age (`byAge`, as D9-A).
    `settleVersion` stays 1: no line of a log written before is one.
- **UI and texts:**
  - `ui/src/log/text.ts`: a `command` line with `more` reads
    "{n} more failed commands of proxy clients like #{like}",
    without `like` "… like an earlier one",
    and with `rest` "{n} more failed commands of proxy clients,
    for other devices"; each in its forms of number,
    in the six language files, as `log.sum.proxyMore` is.
    The first line's words stay.
  - `eventline.go`, `eventMessage`: the same for the server's own log.
- **Tests:**
  - the counter (`proxycount_test.go`, the fake clock):
    lines that differ in address, error, state and step are one line and
    one count; eleven devices in a window are ten lines and a rest;
    an acknowledged command of the same device and key writes the count
    before itself and ends the counting, one of another device does not,
    and a `queued` or `sent` line does not;
    the close writes what is pending, and a line after it is written;
  - the flood, on the store: 100 000 failed commands of proxy clients to
    radio address 000000, from changing addresses and with changing errors,
    over 1 000 windows of the fake clock:
    the open `command` rows without a device are 3 at most after each window
    and at the end,
    and the log has no more than 3 `command` rows at warn for each window;
  - through the proxy and the fake Cube: a client's burst while the Cube is
    away leaves one failed line at once and, the window over,
    one count of the others; the commands' rows are all there, each failed;
  - through the proxy and the fake Cube, each case of `CheckZero`:
    nothing reaches the Cube, no command is made, the client gets no reply;
    links of 15 made-up devices to 000000 are one line and one count,
    which a person settles;
  - a counted failure and then an acknowledged command of the same device
    and key: the alert list has neither the line nor its count;
  - unchanged: a failed command of a user, of the API and of a schedule is
    written each time, is not counted, settles nothing,
    is not settled by a counted line, and is settled by its acknowledged
    command and by a person as before; the tests of them pass untouched;
  - the equivalence test's logs hold counted lines and counts,
    and the stored state agrees with the oracle;
  - a count row older than `log.keep_days` is pruned though open
    (`TestOldAlertsAnybodyCausesArePruned` covers the kind);
  - a UI test of the count line's words in the log and in the alert list
    (`tools/ui-test/test_log.py`), in the four cases.
- **Measurement:**
  an acknowledged room command is timed as D14's table was:
  the batch that writes its line, on the owner's workstation at `nice` 10,
  with 0, 43 000 and 130 000 open failed room commands written as today's
  code writes them, and after the same number of commands went through the
  counter.
  The owner is told before the run, since it loads the host for a while.
  The pass mark: after the flood it takes no longer than with none,
  within the spread of the runs.
  The figures go into D14's text here and into the pull request.
- **Documents:**
  `docs/api-v1.md` (the events' text on count lines: a `command` line's
  `asked`, `remote`, `more`, `like` and `rest`; "Alerts":
  what settles a `command`), `docs/proxy.md` ("The log's repeated lines"),
  `docs/store.md` (section 9 (d), where it names what settles a command),
  `docs/use/web-log.md` (the count line's words).
- **CHANGELOG:**
  `CHANGELOG.d/0.21/Changed/claude-alertsstored-commands-counted.md`:
  a LAN proxy client's repeated failed commands are counted in one line
  of the log.
  The slowness is not named: it came with Block 2, which no release has.
- **Verification:**
  the focused Go tests of `internal/server` and `internal/store` at
  `nice -n 10`, `gofmt -l .`, `go vet` for the three platforms,
  `go test ./tools/helpers/...`, `make ui-check`, the touched UI test file,
  `GUIDELINES/shared/tools/check`; the suites are CI's.
- **Commit:**
  `fix(server): A proxy client's repeated failed commands are counted in one line`

### Build order and bases

| Order | Block | Base |
|---|---|---|
| 1 | 1 | `claude/alertsstored-021` with `origin/main` |
| 2 | 2 | Block 1's branch, then `origin/main` once Block 1 is merged |
| 3 | 3 | Block 2's branch, then `origin/main` once Block 2 is merged |
| 4 | 4 | `origin/main`, Blocks 1 to 3 being merged |

No release is cut between Blocks 1 and 2 without the owner's word: Block 1
raises `min_reader` (D3-A) and nothing reads the state until Block 2.
Block 2 follows Block 1 without a pause for that reason.
The owner merges; Block 2's pull request says that it follows Block 1's.

### Neighbouring plans of 0.21

| Plan | Shares | What follows |
|------|--------|--------------|
| AP SetpointHistory, Block 2 | `store/events.go` (the `INSERT`, `Event`, `EventQuery`, `eventsQuery`), `store.sql`, `server/log.go`, `docs/store.md`, 03xx; its D11-D and D12-A | whoever merges second merges `feat/0.21` and takes the next number; its migration after this one declares `min_reader` `<N>` |
| AP HouseSettings, Block 3 | `store/restore.go`, `store.sql`, `server/log.go`, 03xx | the same |
| The home page of all Cubes | the header's log count, perhaps | none known; read again before Block 2's pull request |
| AP Apartments (0.22) | `log.room_id`, and which log lines a scoped user or a guest sees | the open read takes the reader's visibility as `Events` gives it; Apartments' merge of `feat/0.21` applies its scopes to the alert list |

### Open points

- No decision is open.
- **The refusals' lines add up, and are left so** (D17-A):
  `proxy_command_refused` leaves open alerts
  until a person or `log.keep_days` settles them,
  2 304 a day from one address that sends all four letters,
  about 6 000 a day for a Cube at most from several.
- **The follow-up of D14-A is Block 4, built and not merged.**
  This plan retires only once it is merged,
  or once another plan has taken it over and says so in its own text;
  the gate that offers the retirement names it.
- **How a line to radio address 000000 fails** is read off the code
  (`cube.CheckZero`), with the fake Cube; no real Cube was asked.
- **What a proxy client's flood still writes** after Block 4:
  two debug lines and two rows of `commands` for each command,
  and the proxy's text line (Analysis, "What still grows").
  They slow no command down and go by their age;
  a limit is for the plan of `docs/roadmap.md`, item 33, or AP ProxyLimits.
- **Rows with a device** that proxy clients' failures leave are two a
  device at most under D15-B, and ten new devices in 5 minutes at most.
  A room's command passes over them in the index.
  Since D16-B a client can cause them only while the Cube is away,
  for 20 devices a loss at most (D16-D).
- **The Pi 1 pass mark is closed, dropped by the owner** (2026-12-30:
  "no pi1 available. drop that measurement.").
  It is the mark of the migration's statements (Analysis,
  "Measured in Block 1"), 30 s.
  Measured again on 2026-12-26 on 0302, 1,000,000 rows, `qemu-arm` arm1176,
  nine runs: 28.7, 29.3, 29.6, 29.9, 30.0, 30.0, 30.8, 30.9 and 34.1 s,
  at a load of 55 to 62 on 16 cores; natively 1.8 to 2.1 s of processor time.
  The host was not quiet.
  Three passed 30 s, so the mark is not clearly met;
  Block 1's pull request was opened on the owner's word of 2026-12-28.
  The figures stand as they are, emulated;
  the statements were never timed on a real Pi 1, and will not be for this plan.
- D7-A's two details that the owner was not asked (`/me` without its alerts,
  a settle's 503) are the plan's own.
- `docs/roadmap.md`, item 26 (v0.21), does not name this plan;
  the roadmap is the coordinating session's.
- The settings rows' names and the name of the migration are
  proposals a builder may improve, and says so in the pull request.

## Proposed commit message

The plan: `chore(aps): +AlertsStored v1.23`

Block 1:

```text
feat(store): The log row says whether a warning is settled

AP AlertsStored v1.7, Block 1, D1-A and D3-A: whether a warning or an error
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

Block 4, three commits:

```text
fix(server): A proxy client's repeated failed commands are counted in one line
fix(server): A counted command settles the counted ones before it
fix(proxy): A client's command to radio address 000000 is refused before a command is made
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
- v1.5 (2026-12-25): the owner's word on the blocks,
  through the release session: 0.21's migrations are 03xx, 0.20 has none,
  Apartments takes 04xx,
  the numbering rule stays. 0300 is this plan's number where it merges first,
  else the next; D6-B's renumbering gate shrinks to that check.
  Block pull requests go into `feat/0.21` and are merged once green,
  in place of "no push before the owner's word".
- v1.6 (2026-12-25): D9-A taken after the code review:
  failed sign-ins and the two proxy kinds age out again though open,
  reversing D8-A for those three, and a second partial index.
  The migration is 0301 with `min_reader` 301, AP SetpointHistory's 0300
  being merged first.
  The text follows what is built: `log_open (cube_id, id, kind, device)`,
  one settings row `log.settled`, the prune waiting for the backfill,
  ten reads of 1000 rows an answer with `warn` where the search was cut,
  `failed_sign_ins_more`, a rule's `when`.
- v1.7 (2026-12-25): D9-A is built, with one index:
  `log_open` by kind, visibility and level, and no `log_open_kind`;
  `byAge` on the three rules; the review's last check found nothing to fix.
  The pull requests go into `main`, `feat/0.21` being merged and retired (#934),
  and merging them is the owner's; the number check reads `origin/main`.
  Open: the Pi 1 pass mark of 0301's statements, measured again before
  Block 1's pull request.
- v1.8 (2026-12-26): D10 recorded, D10-D taken (2026-12-25):
  floods of proxy alert rows are AP ProxyLimits' work, a rate limit with a
  count row; this plan's blocks are unchanged.
- v1.9 (2026-12-26): `main` merged into the blocks' branches.
  The migration is 0302, `min_reader` 302, `main` holding `0301_config_runs`;
  `config_run` is a timed kind; AP ProxyLimits' count lines are settled as
  their kind, and the tests hold that.
  The Pi 1 mark measured again: 28.7 to 34.1 s, not clearly met.
- v1.10 (2026-12-27): `main` merged into the blocks' branches.
  The migration is 0303, `min_reader` 303, `main` holding
  `0302_guest_without_configure` (#1078), which changes nothing of this plan's.
- v1.11 (2026-12-28): Block 1's pull request opens with the Pi 1 figure as
  it stands (the owner's word).
- v1.12 (2026-12-28): Block 1 is merged (#1082), and `main` into Block 2.
  `massimo maintenance off` settles the maintenance warning from the command
  line, by `server.SettleAlertsIn`; `proxy_reset_refused` ages out though open,
  as D9-A has it for the proxy's other two.
- v1.13 (2026-12-28): D13 asked and D13-A taken:
  open `command` and `unconfirmed` alerts age out after `log.keep_days` too,
  which narrows D8-A for these two kinds; the index stays.
  The server backups' card reads the alerts' pages and asks again on `pending`
  ("The command line and `main` at v1.12").
- v1.14 (2026-12-28): D14 asked and D14-A taken:
  Block 2 merges as it is, and a follow-up counts a proxy client's repeated
  failed `command` rows in one row; it is an open point that the retirement
  waits for. Block 3's documents say which kinds go by their age.
- v1.15 (2026-12-28): Block 2 is merged (#1092), and `main` into Block 3,
  whose pull request is next.
  The follow-up of D14-A stays open ("Open points").
- v1.16 (2026-12-28): the number check is no longer open,
  Block 1 being merged with 0303.
  Block 3's documents corrected after its review:
  what the prune takes, how the list, `/me` and a settle each read the open rows,
  and the three kinds that end by their time.
- v1.17 (2026-12-30): Block 3 is merged (#1101).
  Block 4 written, the follow-up of D14-A (the owner, 2026-12-30:
  "Build it"): a proxy client's failed commands counted by device and key.
  D15 asked: the counting bounds a window's rows, not their sum over
  `log.keep_days`; B recommended, a counted line settles the older ones
  like it, and Block 4 is written for it.
  `unconfirmed` needs nothing.
- v1.18 (2026-12-30): D15-B taken (the owner, 2026-12-30):
  a proxy client's counted line settles the older ones like it.
  Block 4 is built, and D15's figures measured: 0.4 to 0.5 ms after
  43 000 and 130 000 failures, 1.0 and 2.3 s before.
  Found while building: a restore did not move the `like` of a command's
  count line, which Block 4 mends; successes in between still leave a line
  for each failure, settled; `retried` does not occur for a proxy client.
- v1.19 (2026-12-30): after the reviews of Block 4.
  D16 asked: a failure at no cost can name a device of the client's choosing,
  by an `s:` that links or unlinks 000000,
  which the plan denied up to v1.18; its passages are corrected.
  The words of the count line are in `docs/use/web-log.md`,
  to which `main` moved the log's text,
  and the CHANGELOG names the new behaviour alone, under Changed.
- v1.20 (2026-12-30): D16-B taken (the owner, 2026-12-30) and built:
  the proxy refuses what `cube.CheckZero` refuses before a command is made,
  by a line of its own.
  D16-D asked: failed commands for devices the Cube does not know,
  which a client can still cause while the Cube is away, found by a trial.
- v1.21 (2026-12-30): after the reviews of D16-B, which found no fault in the code.
  D17 asked: the refusals' own lines stay open and add up over the days,
  which the TL;DR did not say; A recommended, to leave it.
- v1.22 (2026-12-30): D16-D not taken and D17-A taken (the owner, 2026-12-30):
  what a client can still leave while the Cube is away,
  and the refusals' open alerts, stay as they are. No code changes.
- v1.23 (2026-12-30): the Pi 1 measurement is dropped (the owner, 2026-12-30:
  "no pi1 available. drop that measurement."), and its open point closed;
  the emulated figures stand.
