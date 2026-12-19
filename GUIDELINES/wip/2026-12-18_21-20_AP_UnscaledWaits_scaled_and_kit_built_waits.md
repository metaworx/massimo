# AP UnscaledWaits v1.0: Scaled and kit-built test waits

## TL;DR

The Go tests still wait and time out by literal durations that ignore `MASSIMO_TEST_SCALE` (`testkit.Scale`), and sleep where the test kit has a wait.
The plan reads the waits the first search missed, fixes the ones that can fail with no fault, moves the hand-written waits to the kit, and adds a guard that asks every literal wait left to say why, in the one comment form: `// Built by hand, not through <helper>: <reason>`.
Every fix is built on the lowest line that has both the fault and the helper, and merged upward.

- 68 lines read on `origin/main`: 23 change (12 M → `Eventually`/`Within`, 6 N → `Never`, 5 Dfix → `Scale`), 41 stay (25 with no reason yet), 4 are false hits
- about 80 more places beside the list: read in Block 1, then fixed or kept like the rest
- can fail with no fault: store prune hook, `scripts_test.go` 1 s inside a 3 s trap, `rebootTake`, elapsed guards
- guard `TestUnscaledWaits` in `tools/helpers`, main only: a literal wait needs a scaled duration or the comment; the helper the comment names must exist in the tree; the reason is not checked
- "Parallel tests" in `docs/testing.md`: last sentence wrong on 0.17, 0.18 and main → a count-free text, 0.17 first
- decided: D1-A, D2-C, D3-A, D4-A; nothing open that blocks a block

### Blocks

1. Read the waits the first search missed (no code)
2. The tests that can fail with no fault
3. The hand-written waits go to the kit
4. Reasons on the waits that stay, the guard and the docs rows
5. The "Parallel tests" page

## Discussion

### What the owner asked for

On 2026-12-18 the owner decided that the unscaled waits of the Go tests become a plan of their own, apart from AP RequestHelpers, after a per-line read (the PLAN of that day).
The read is the analysis "UnscaledWaits: the unscaled waits of the Go tests, read line by line" (`GUIDELINES/wip/2026-12-18_20-08_ANALYSIS_UnscaledWaits_per_line_read.md`); where it and this plan differ, this plan holds.

With `PLAN++`, answering the gate that offered it, the owner said:

> the decided comment form is C: `// Built by hand, not through <helper>: <reason>`. It names the helper the site skips, for example `// Built by hand, not through callWith: it sets the request's Host, which the headers map cannot.`
> * Why: this is the hint you ask for. The original failure was a new test copying sibling tests that never mentioned `callWith`. A site that carries `not through callWith` teaches the next reader that a kit function exists, even when they only copy the neighbour.
> * Guard: it can check the form. The named helper must be a function that exists in the tree, which a parse finds, so a typo or a renamed helper fails at once.
> * Limits: the guard still can't tell whether the reason is true. The named helper has to be the closest one: `send` for a stream, the core for most others.
> * Failure message: a site with no comment already gets a message that names the core helper and the "Which helper do I need?" table, as the plan says.

The scope the gate stated for `PLAN++`, restated and not widened: write this plan; run Blocks 1 to 5, each as a pull request into the lowest line that has the fault; nothing merged, retired or released. The only pushes are the branches of those pull requests.

### What is decided

- **D1-A: where a fix starts.** On the lowest line that has both the fault and the helper it needs: `maint/0.17` for what 0.17's kit can do, `maint/0.18` for what needs `Gate` or a file 0.17 lacks, `main` for what only main has; merged upward line by line, never main first and a backport. Each pull request says which lines were checked. This is the contract's rule of 2026-12-18.
- **D2-C: how a wait that stays says why.** One comment on the line above it (or the same line): `// Built by hand, not through <helper>: <reason>`, as the owner's words above. The gate had offered A (`// Unscaled: <reason>`) and B (a count per file that only falls); C is the owner's own, so the options stay lettered A, B, C. `<helper>` is the kit function the site skips and the closest one: `Eventually` or `Within` for a wait that must come, `Never` for a window with an end, `Gate` for a hook that can hold, `Scale` for a deadline, `Watch` for a log or a feed. The guard reads the form and checks the helper exists; whether the reason is true is a human's.
- **D3-A: the rest of the waits are read first.** Block 1 reads the places the first search missed before any block fixes them, so the table is whole when the guard lands.
- **D4-A: the "Parallel tests" sentence.** A count-free replacement, as a docs-only pull request into `maint/0.17`, merged upward. Extending `TestParallelOrListed` to `serverbackup` and `certs` is a later plan, not this one.

## Analysis

The numbers are those of the analysis, counted on `origin/main` a5e8ef5e; a builder counts again on its own line and matches a line by its text, not its number, since lines shift on the older lines.

### The classes of the 68 lines

| class | what it is | lines | to do |
|---|---|---:|---|
| M | a wait for something that must come, written by hand | 12 | `Eventually` or `Within`; 3 are Windows-only |
| N | a window for something that must not come, and an end exists | 6 | `Never`, or a wake and an end |
| Dfix | a deadline of the test's own, not scaled | 5 | `testkit.Scale` |
| N0 | nothing comes and no end exists | 13 | stays, with its reason |
| P | the product's own timer, or the test's own input | 22 | stays; two pairs drop through a `Gate` |
| Dctx | a context the product waits out | 5 | stays (docs "The scale") |
| bench | a benchmark's sampler tick | 1 | stays, the guard skips benchmarks |
| false | scaled already through a variable | 4 | none |

So 23 lines change and 41 stay; of the 41, 13 carry a reason comment, 3 a part of one, 25 none.

### What can go red with no fault

`internal/store/commands_test.go` `TestCommandsPruneSoon` and `events_test.go` `TestEventsPruneYields` (a 2 ms hook per prune chunk: a slow `Audit` fails the first), `tools/app-emulator/scripts_test.go` `TestSlotHoldOutlivesASignalToTheGroup` (a 1 s sleep inside a script's `sleep 3`), `cmd/massimo/reboot_test.go` (`rebootTake` of 300 ms beside a goroutine on a scaled deadline), the elapsed guards (`users_keyonly_test.go`, `update_test.go`), and the Dfix lines. Most N0 lines cannot go red; they only prove less on a slow runner.

### The lowest line

`maint/0.17` has the same text for M 12 of 12, N 3 of 6, Dfix 1 of 5, P 17 of 22, N0 11 of 13, Dctx 3 of 5. Its kit has `Eventually`, `Within`, `Never`, `For`, `Every`, `Scale`, `Watch`, `NewClock`; it has no `Gate`, `Ready`, `LiveReplyTimeout`, `HoldRequest`, `Between`. `maint/0.18` has the same text for all but three files that exist on main only (`certs/scope_test.go`, `serve/port_test.go`, `server/users_keyonly_test.go`). `tools/helpers` is not on 0.17.

Main has already fixed some waits that 0.17 (16 lines in 9 files) and 0.18 (5 lines) still have: the stop tests' 300 and 500 ms, `windows_exit_test.go`, `search_test.go`, and others. They are maint-only gaps in the owner's sense of 2026-12-05 (what main has solved is not fixed again on a line below it), so this plan leaves them, and the analysis names them.

### What a guard finds, and what it cannot

It finds, in `_test.go` files outside `Benchmark` functions, a call of `time.Sleep`, `time.After`, `time.AfterFunc`, `context.WithTimeout` or `WithDeadline` with a literal duration, `SetReadDeadline(time.Now().Add(<literal>))`, a hand polling loop, an elapsed guard `time.Since(x) > <literal>`, and a `testkit.Within` call whose result is dropped. It follows a variable to a `Scale` assignment in the same function, so the four false hits pass. It cannot tell M from N0 from P, check that a reason is true, see an option field (`ReplyTimeout:` and `Timeout:` are times given to the product, which the docs do not scale unless the test must catch a state in them), follow a duration through a function's parameter, or see a sleep inside a script a Go test writes. Those stay the review's.

### Patterns that become helpers

By the authors' rule (a pattern found more than once becomes a documented kit helper; a local fix stays only where a sweep finds it once):

1. wait until a product's clock window has passed: written once at `proxy/responder_test.go` (`Eventually(time.Since(r.ownSend) > defaultOwnEcho)`), wanted twice more in the same file;
2. wake the server-backup loop and wait for its next arm, then check nothing happened: three sites in `server/serverbackups_test.go` and the same wake in `serverbackups_retry_test.go`: one helper beside `r.advance`;
3. the store's `pruneStep` hook held by a `Gate`: two tests, one helper;
4. a hand polling loop with a deadline: `Eventually` or `Within` does it, no helper;
5. an elapsed guard with a literal: `testkit.Scale`, no helper.

Whether a helper is the kit's or a test file's own is the builder's call by that rule: the kit where a second package shows the pattern, a file's own where the pattern sits in one type's private fields.

### "Parallel tests"

A Go test runs in parallel exactly where it calls `t.Parallel()`; the serial ones of a package run first. Only six directories are guarded by `TestParallelOrListed` (`cmd/massimo`, `internal/cubelan`, `internal/cubelan/fakecube`, `internal/serve`, `internal/server`, `internal/store`). The page's last sentence, "The other packages' tests still run one after the other", is wrong on main (16 unguarded packages with `t.Parallel()`), on `maint/0.18` (9) and on `maint/0.17` (5). The sentence is identical on the three. The replacement, count-free:

> The other packages are not guarded: a test there runs in parallel where its author called `t.Parallel()`, as many of `internal/testkit`'s and `packaging`'s do, and one after the other where not; the serial ones of a package run first, as above. Nothing checks them, so a parallel test there follows the same rules (no `t.Setenv`, no swapped package variable, no fixed port) on its own.

## Implementation Plan

### The run

- **Pull requests, one for each line the work lands on**, each a branch of its own off the line, none merged by the run:

  | PR | into | holds | based on |
  |---|---|---|---|
  | A | `maint/0.17` | Block 5 | `origin/maint/0.17` and the plan's commit |
  | B | `maint/0.17` | Blocks 2 and 3 for what 0.17 has and its kit can do; the analysis of Block 1 | the same |
  | C | `maint/0.18` | Blocks 2 and 3 for what needs `Gate`, `serverbackup` and the files 0.17 lacks | `origin/maint/0.18` and the plan's commit, cherry-picked |
  | D | `main` | Blocks 2 and 3 for what only main has, and Block 4 | `origin/main`, the plan's commit cherry-picked, then B's and C's heads merged in, so that its checks pass; a draft until B and C are merged and merged upward |

- **The plan's commit** is `chore(aps): +UnscaledWaits v1.0, with its analysis`, made before the run's first project write, and **not pushed alone**: it is the first commit of A, B, C and D (a cherry-pick where the base differs), so it reaches each line with the work, and the owner's word is needed to push it alone. The analysis of Block 1 is a commit of its own in B.
- **Builders** run in Sonnet sub-agents, each in its own worktree (no session writes into another's); **reviews** in Opus sub-agents, one for each pull request, given the diff and not my conclusion. A builder brief says: `nice -n 10`; focused tests by name with `-run` over the touched packages, `-count=1`, `MASSIMO_ENV_FILE=/dev/null`, and again at `MASSIMO_TEST_SCALE=3` for a changed wait; never `go test ./...`, `make race`, `make cross`, no stress loop, never `./gradlew --stop`; `gofmt -l .`, `go vet` for linux, windows and darwin (it compiles the tests), `GUIDELINES/shared/tools/check` (from the main checkout's copy where the worktree's `GUIDELINES/shared` is empty), `commit-msg.sh` on every message; a Windows-only test is compiled with `GOOS=windows go vet` and run by CI's Windows job, and the pull request says so. The whole suite is CI's.
- **Commits**: functional, one block each at most, every message citing `AP UnscaledWaits v1.0, Block <n>`; the `Key changes:` list says where `changelog.sh check` asks for no bullet (tests and docs); `Assisted-by: claude-code:<model id>` last, no `Co-Authored-By`. A pull request's title is `merge(UnscaledWaits/Block-<n>): <headline>` within 101 characters, its body in commit form, checked with `commit-msg.sh`; opened ready once its review is done and its fixes pushed, a draft while either is to come; D a draft until its lower pull requests are merged.
- **Each fix names its lines by content.** A builder confirms every line on its own base with `git show origin/<line>:<file> | grep -F` before it edits, drops a line the line below already solved, and says in the pull request which lines it checked. A line whose old test lacks the pattern is not touched.
- **After the run, in the owner's order:** A and B merged into `maint/0.17`; `maint/0.17` merged into `maint/0.18` (a pull request of its own, a branch of its own); C merged; `maint/0.18` merged into `main`; D's merge of its bases then drops out of its diff, it is made ready and merged. The plan retires after D, on the owner's word.

### Block 1: Read the waits the first search missed

The places the first search did not list, from the analysis's section 3: `ReplyTimeout:` literals (13 lines), single dials with a literal timeout (19), `time.AfterFunc` let-go delays (10), `SetReadDeadline(time.Now().Add(<literal>))` (7), `context.WithDeadline` (2), elapsed guards `time.Since(x) > <literal>` (11 hits), `rebootTake`, `windows_exit_test.go` and `dns01_test.go` deadlines, the `serverbackup` stall tests, `proxy_test.go`'s `answered(300ms)`, `cubes_race_test.go`'s dropped `Within` result, the sleeps inside the scripts `scripts_test.go` writes, and `oneclient_linux_test.go`'s dial.

- Three Sonnet readers, by group of packages, read each place with its whole test and the helpers it calls, and classify it with the classes above, adding `OPT` (a time given to the product, which stays unless the test must catch a state in it) and `EG` (an elapsed guard, which takes `Scale`). They read from git refs and change nothing.
- **Output:** the analysis "UnscaledWaits: the waits the first search missed", one row for each place: file and line, test, what it waits for, class, what to do or why it stays, confidence, whether 0.18 and 0.17 have the same text, whether a reason is written. It is a commit of its own in B. Its rows that change are taken by Blocks 2 and 3 on their lines; the rest by Block 4.
- **Verification:** every place of the list has a row; the counts add up; I check six rows against the code, the low-confidence ones first.

### Block 2: The tests that can fail with no fault

Each on the lowest line that has the fault and the helper:

- `cmd/massimo/reboot_test.go`: `rebootTake` scaled in the first call, the text "300ms" of the second kept (0.17)
- `internal/update/update_test.go`: the fake GitHub's 10 s backstop (Dfix), the elapsed guards of 3 s and 5 s, and `slowBinary`'s 200 ms against `answerWait` made `Scale(200ms)` (0.17)
- `internal/certs/dns01_test.go`: the `took > 3s` guard (0.17, if its old test has it)
- `tools/app-emulator/scripts_test.go` `TestSlotHoldOutlivesASignalToTheGroup`: the trap writes a marker and reads the fifo `slotWaits` makes; the test waits for the marker with `Eventually` (the lowest line that has the helper; **a design nobody has run**)
- `internal/store/commands_test.go` and `events_test.go`: `pruneStep` held by a `Gate` instead of 2 ms a chunk, one helper for both, the flush's context scaled (0.18, which has `Gate`; **untested design**)
- `internal/serverbackup/s3_test.go`, `smb_live_test.go`: the live runs' `Scale` (0.18); the stall tests' guards after Block 1 (0.18)
- `internal/server/users_keyonly_test.go`: the 5 s guard and the two elapsed guards (main only)
- the rows of Block 1 that are Dfix or EG, on their lowest line

**Verification:** each changed test passes alone at scale 1 and at `MASSIMO_TEST_SCALE=3`, `-count=3`, at `nice -n 10`; the store pair also with its `Audit` slowed once by hand in the test run, to see that it no longer fails; a Windows-only one compiles under `GOOS=windows`; the review reads each diff against the class table.

### Block 3: The hand-written waits go to the kit

- the 12 M lines: `reboot_test.go` poll, `serve_stop_test.go` `removeBuilt`, `serve_stop_windows_test.go` (two), `certs/dns01_test.go` hook-child poll, `cubelan/client_test.go` greeting spin, `proxy/responder_test.go` (two, with one helper for the window pattern), `serve/setup_test.go` `proxyGreeting`, `server/backups_api_test.go` restore spin (two lines), `server/cubes_race_test.go` hammer (0.17)
- the 6 N lines: `service_windows_test.go` (Windows), `cubelan/client_test.go` Reconnect sampler, `server/followup_test.go` re-reads (0.17); `server/serverbackups_test.go` three, with the wake-and-arm helper beside `r.advance` (0.18)
- the rows of Block 1 that are M or N, on their lowest line
- each replaces a sleep with `Eventually`, `Within`, `Never` or a `Watch`, keeps the failure text, and where the readers had low confidence (`serve_stop_windows_test.go` second line, `service_windows_test.go`, `cubes_race_test.go`) the pull request says so

**Verification:** each changed test passes alone at scale 1 and at 3, `-count=3`; Windows-only ones compile and are left to CI's Windows job; the helper has a test of its own in the kit or beside its file; the kit's documented rows (`docs/testing.md`, "Which helper do I need?") name a new kit helper, and `tools/helpers`'s kit-list test passes.

### Block 4: Reasons on the waits that stay, the guard and the docs rows

Main only (the guard needs `tools/helpers`, which 0.17 lacks, and 0.18's maint-only gaps would fail it).

- **The comment:** every wait that stays (13 N0, 22 P, 5 Dctx, the stays of Block 1, the changed lines that keep a literal) gets `// Built by hand, not through <helper>: <reason>`, the helper the closest of the kit's; the 13 reasons already written are reworded into the form.
- **The guard** `TestUnscaledWaits` in `tools/helpers/unscaled_test.go`, beside `refused_test.go`: walks the `_test.go` files, finds the sites of the analysis's guard section, accepts a scaled duration (a `Scale` or kit duration, followed through a variable) or the comment; `<helper>` is `testkit.X`, `X` or `Type.X` and must name a function or method declared in the tree (a parse of the module's Go files), and the reason must hold at least three words. Its failure message names the kit's waits by what they wait for (`Eventually` or `Within`; `Never` with an end; `Scale`), the comment form, and `docs/testing.md`'s "Which helper do I need?" and "Still written by hand". It has self-tests on source it parses itself: each call form found, a scaled variable passed, a comment with an unknown helper failed, a comment with no reason failed, a benchmark skipped. If AP RequestHelpers' guard has landed on `main` by then with a comment parser of the same form, this guard reuses it, and one parser serves both; if not, this guard's is written to be reused.
- **The docs:** "Still written by hand" and "The scale" in `docs/testing.md` state the form and the guard; the kit's rows are brought up to date.

**Verification:** `go test ./tools/helpers/ -run 'TestUnscaledWaits'` passes on the PR's tree and fails on a tree where one sleep loses its comment (shown once, in the pull request); every wait of the list and of Block 1 is a pass, a fix or a comment; `GUIDELINES/shared/tools/check` passes; the review reads the comments for the truth of their reasons and for the closest helper, which the guard cannot.

### Block 5: The "Parallel tests" page

- `docs/testing.md`, "Parallel tests": the last sentence replaced by the text of the analysis above, on `maint/0.17`; the same edit merges upward unchanged.
- **Verification:** the page reads right; `GUIDELINES/shared/tools/check` passes; the site build's link check is CI's.

### Build order and bases

1. Block 1: three readers at once; read-only; started with the plan.
2. A, B and C at once, each its builder, as soon as Block 1 has rows for their lines (A at once).
3. D after B's and C's heads are pushed.
4. One Opus review for each of A to D; findings fixed on the branch; each pull request opened ready once its review is done (D a draft).

### Open points

- Every replacement is a reading of the code; none was run when the plan was written. The blocks' focused runs prove them. The Windows-only ones are CI's.
- **Designs nobody has run:** the marker and fifo of `scripts_test.go`, the `Gate` on `pruneStep`, the wake-and-arm of the server-backup tests. Each is proved by its own focused test at scale 3 before its pull request is ready, or dropped to a stay with a reason.
- The maint-only gaps (16 lines on 0.17, 5 on 0.18) are left; if a later release line is cut before main's fixes reach them, they come with the merge.
- A merge of a line below into `main` can carry a hand wait with no comment; `TestUnscaledWaits` then fails at that merge, which is its purpose, and the merge adds the comment.
- Extending `TestParallelOrListed` to `serverbackup` and `certs` needs a `serialTests` list with a reason for each serial test; a later plan.
- Retirement waits for the owner's word, and for these points.

## Proposed commit message

```
chore(aps): +UnscaledWaits v1.0, with its analysis

AP UnscaledWaits v1.0, Scaled and kit-built test waits, is registered with the analysis it rests on: the Go tests' waits take the scale or the kit, and a guard asks each literal wait that stays to say why.

Key changes:
- GUIDELINES/wip/2026-12-18_21-20_AP_UnscaledWaits_scaled_and_kit_built_waits.md: the plan, five blocks, each fix on the lowest line that has the fault and merged upward
- GUIDELINES/wip/2026-12-18_20-08_ANALYSIS_UnscaledWaits_per_line_read.md: the 68 lines read one by one, their classes, and what a guard can find

D1-A, D2-C, D3-A and D4-A are taken. Nothing of it is built.

File-revision-v1: GUIDELINES/wip/2026-12-18_21-20_AP_UnscaledWaits_scaled_and_kit_built_waits.md::v1.0::2026-12-18::All::first revision, by PLAN++
File-revision-v1: GUIDELINES/wip/2026-12-18_20-08_ANALYSIS_UnscaledWaits_per_line_read.md::v1::2026-12-18::All::the analysis the plan rests on
Assisted-by: claude-code:claude-sonnet-5-5
```

## Change History

- **v1.0** (2026-12-18, `PLAN++`): first revision. Written from the analysis "UnscaledWaits: the unscaled waits of the Go tests, read line by line"; the owner's comment form (D2-C) taken in place of the gate's two options.
