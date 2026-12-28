# AP TestLeftovers v1.1: tests that were promised

## TL;DR

Retired plans left tests unwritten, and test faults unfixed;
this plan writes and fixes them, and changes no behaviour of the product.

- request from a test's own goroutine: `t.Fatalf` there
  → error judged where the test waits, a guard keeps it so
- four waits written by hand → exact, or scaled
- password as a draft → refused by the field's type (D4-D)
- missing tests: a channel read, the log's who choice, signs' symbols,
  log query parameters
- CI: Code result's wait, carried verdict, `CODE_CHECK=1`;
  What to test on a push
- UI kit: two more states of the headings' walk, long headings,
  a wait that says what it saw
- lines: Block 1 `maint/0.19`, merged up through `maint/0.20`;
  Blocks 2 to 5 `main`
- CHANGELOG: one bullet, for the field's type (Block 3)

### Blocks

1. The requests from a test's own goroutines
2. The waits written by hand
3. The tests that are missing
4. Code result and What to test
5. The headings' walk and a wait that gives up

## Discussion

### Decisions

- **D1-A: a sibling that returns the error, beside each helper.**
  `tryDo` beside `do`, and `tryPostBackup` beside `postBackup`,
  sharing what they decode.
  `do` and `postBackup` stay on `testkit.Request`,
  so that no other caller changes.
- **D2-A: the guard refuses what reaches `testkit.Request`, no more.**
  A guard for every `t.Fatal` in a goroutine would have to follow
  `testkit.Eventually` and the watches too,
  which the tests call from the test's goroutine by rule,
  and `go vet` already reports a direct call.
- **D3-A: `graceFromEachLoss` keeps its wait**
  (the owner, 2026-12-25, PLAN++).
  The wait ends at a moment after which the first grace has surely run out,
  so it cannot fail on a slow runner; it only costs 300 ms.
  Not taken:
  - B: a test seam in `internal/proxy` for the grace's timer.
    Cost: shipped code and a CHANGELOG bullet for a test's sake,
    and the grace counts from `cubelan.Client.LostSince`,
    which is the real time, so a clock of the proxy alone removes no pace.
- **D4-D: the type refuses a draft on a password field**
  (the owner, 2026-12-25, PLAN++).
  The rule is "a password or secret is never a draft",
  and the page offers a test no way to read the forms' drafts.
  `TextField`'s properties allow `type="password"` only without `draft`,
  so `make ui-check` fails on a password field given one.
  It holds for every field, those written later too,
  needs none of Preact's internals
  and changes nothing the page does.
  Its cost: one type in a shipped path, so a CHANGELOG bullet;
  it does not see a draft handed on as `value` and `set`;
  and nothing fails if somebody loosens the type again.
  Not taken:
  - A: a test walks Preact's tree of the drawn page and reads the drafts.
    No shipped change.
    Cost: a form's draft lives in a module map of `shared/forms.ts`
    (`records`), so the walk sees only a draft handed on as an object,
    often nested (`Providers.tsx` passes one object of drafts);
    it must go into nested objects and arrays and into `__c.__H.__[i].__`,
    does not see a form's draft handed on as `value` and `set`,
    keeps a list of fields by hand,
    and breaks where a Preact update renames its internals.
  - B: a function on `window.MassimoParts` that lists the drafts.
    Cost: shipped code and a CHANGELOG bullet,
    and it sees only the drafts it is told of.
  - C: a Go test that reads the sources for a password field with a draft.
    Cost: blind to a value that goes through a variable or a part's property.
- **D5-A: long headings are checked, not photographed.**
  A check fails by itself; a screenshot proves nothing until somebody looks.
  It runs in one case and switches the page's language itself.
- **D6-A: `wait_until` stays truthy or falsy.**
  Where it gives up it returns a false value that says the last value seen.
  Some 2000 calls stay as they are.
- **D7-A: What to test's push side is tested where the script is.**
  The tests of `packaging/` already run the step's inline script
  (`runWhatToTest`), so nothing moves into the library
  and `.github/**` is not touched.
- **D11-A: a fix lands on the lowest of `maint/0.19`, `maint/0.20` and `main`
  that has the fault, and is merged upward** (the owner, 2026-12-25).
  `maint/0.17` and `maint/0.18` are left out,
  since none of these fixes is a security fix or mends a loss of data.
  New tests, guards and types that mend no fault of a release stay on `main`.

### Not in this plan

- D8: one parser for the two guards of the `Built by hand` comment:
  both rules are documented (the owner, 2026-12-25).
- D9: the tests that were seen failing once and have not come back:
  they wait for a next sighting, and belong to the session
  "Fix flaky tests" (the owner, 2026-12-25).
  Asked on 2026-12-25 at the owner's word, that session answered from its
  records of 2026-12-18 to 25: none was seen again by name;
  one failure in `test_unsaved.py` is not yet settled by its test's name.
- D10: moving the suite's waits to Playwright's `expect`,
  or allowing `expect` in new tests only (the owner, 2026-12-25).
- How an engine other than Chromium counts a visually hidden title
  or a closed fold: the suite runs Chromium alone (`conftest.py`),
  and another engine would need a harness of its own.
- A fault that a new test finds in shipped code,
  a heading cut off among them:
  it is reported, not fixed here.
- The one more site on `feat/apartments` and `feat/heatsource`
  (below, "For Block 1"): those branches fix it.

## Analysis

Read on `origin/maint/0.19`, `origin/maint/0.20`, `origin/main`
(which builds 0.21) and `origin/feat/0.21` (its merge into `main`, #934,
is open); no test was run.
Line numbers are the same on all four, unless a line is named.
Nothing merged since v1.0 does a block's work.

### Open plans

- AP SetpointHistory (on `feat/0.21`) changes `parseLogQuery`, the two log
  routes in the OpenAPI file and `openapi_test.go`.
  Block 3's test there compares both sides, so it stays true (below).
- AP NewRoom and AP PageLeftovers use or change a `TextField`
  that is no password field.
- AP DocLeftovers changes `internal/server/openapi_test.go`
  (its Block 1, on `maint/0.19`),
  which Block 3 here changes too: the later of the two merges.
  Where its helper that reads the OpenAPI file is there, Block 3 uses it.
- `GUIDELINES/project/CI.md` is changed by AP DocLeftovers (its Block 2)
  and by #907; no block here changes it.
  Were one to, the later would merge, and the document's version would be
  the next free version at the time of the commit, never a fixed number.
- AP Apartments and AP HeatSource carry one test that Block 1's guard refuses.
- No other open plan read changes the code of these blocks.
  `internal/server`'s test files are edited by many branches:
  Block 1 changes only the lines named.

### For Block 1: a request that fails the test from another goroutine

`testkit.Request` (`internal/testkit/request.go`) calls `t.Fatalf`
where a request cannot be sent or an answer's body cannot be read,
and so do `do`, `callAPI`, `getJSON`, `callWith` and `postBackup`
of `internal/server`'s tests.
`t.Fatalf` ends only the goroutine that calls it.
The test's goroutine goes on,
and where it waits with a bare receive, it hangs until `go test`'s timeout.
`go vet` reports a direct call alone.

A reading of every `go` statement, `wg.Go`, `AfterFunc` and function handed
to `atOnce` in the test files finds these eleven sites in ten tests,
the same, at the same lines, on `maint/0.19`, `maint/0.20`, `main` and
`feat/0.21`, all in `internal/server`.
The later lines have new goroutines in their tests,
and none of them sends through such a helper:

| Test | File and line | Helper |
|------|---------------|--------|
| `TestConcurrentAddsIntoOneRoom` | `config_api_test.go:894` | `do` |
| `TestRemoveAndAddAtOnce` | `config_api_test.go:999`, `:1003` | `do` |
| `TestCopyTakesANewerSetpoint` | `config_api_test.go:1781` | `do` |
| `TestConcurrentAddCube` | `cubes_race_test.go:34` | `do` |
| `TestUnconfirmedRoomCommandNotResent` | `resend_test.go:317` | `do` |
| `TestRestoreHoldsTheStructureLockWhileItRuns` | `restore_api_test.go:458` | `do` |
| `TestRestoreWaitsForTheStructureLock` | `restore_api_test.go:516` | `postBackup` |
| `TestCubeClockWaitsForTheDutyCycle` | `cube_clock_test.go:389` | `do` |
| `TestWakeupWaitsForTheHolds` | `wakeup_api_test.go:90` | `do` |
| `TestUnlockOnceAtOnce` | `second_unlock_test.go:175` (`atOnce`) | `callAPI` |

One more runs on a goroutine of the server's:
`TestUpdateTakesABackupFirst`'s `onStart` (`update_backup_test.go:148`)
calls `beforeUpdate` (`:117`), which calls `t.Fatal`.
No guard can see it: the function is called by the product, not by a `go`
statement.
Block 1 fixes it by hand; the guard's limit is written down,
and review reads callbacks.

`tools/helpers`, `tools/helpers/requests_test.go` and `testkit.TryRequest`
exist on `maint/0.19` as on the lines above it.
The guard reaches `maint/0.20` and `main` by the upward merges,
with the fixes of these eleven sites;
those two lines, and `feat/0.21`, have no site that `maint/0.19` lacks,
so the merges have none of their own to fix.
The merges run the guard on the merged tree,
which finds a site that lands before them.

On `origin/feat/apartments` and `origin/feat/heatsource`,
`TestDeviceLifeAnsweredWhileTheStructureIsLocked`
(`devicelife_api_test.go`) calls the rig's method `answered`,
which uses `callAPI`, from a goroutine.
The guard will fail it once those branches merge `main`:
each fixes it in that merge, or before.

### For Block 2: waits written by hand

`TestUnscaledWaits` asks every unscaled wait for the comment
`// Built by hand, not through <helper>: <reason>`.
Five sites carry one although a change would harden each.

| Site | Today | Change | Its comment |
|------|-------|--------|-------------|
| `TestSendReturnsWithTheReplyApplied`, `internal/cubelan/client_test.go:508` | the hook pauses 50 ms; a stalled test goroutine lets a fault pass | `testkit.Gate` in `beforeApply` | goes |
| `TestPortsKeep`, `internal/testkit/ports_test.go:81` | sleeps 10 ms for the accept to block | a count in `keptListener` | goes |
| `graceFromEachLoss`, `internal/proxy/proxy_test.go:504` | waits out the first grace | none (D3) | stays |
| `TestUpdatePostsOneAtATime`, `internal/server/update_api_test.go:501` | the fake helper works 200 ms, unscaled | `testkit.Scale` | goes |
| `refused`, `internal/cubelan/fakecube/oneclient_test.go:34` | the read of 300 ms, unscaled | `testkit.Scale`, the read alone | goes |

`refused`'s dial of 300 ms stays.
On Linux the fake refuses by dropping the SYN
(`internal/cubelan/fakecube/oneclient.go`),
so a refused dial waits out its whole timeout,
and the kernel sends the SYN again after about a second.
`TestADeadSessionIsHeldUntilHoldDead` holds the dead session for an unscaled
300 ms: a dial scaled far enough would still be waiting at that second SYN,
be served, and fail the test on a loaded host.
`TestUnscaledWaits` does not read a dial's timeout.

**The line.** A site would go to `maint/0.20` if its test could fail there by
its own weakness. None of the four can:
- `TestSendReturnsWithTheReplyApplied`: a stalled test goroutine can only let
  a fault pass;
- `TestPortsKeep`: where the accept has not begun at the close,
  `Accept` finds the listener closed and fails the same way;
- `TestUpdatePostsOneAtATime`: a late second POST meets the helper's
  "running" and is refused all the same;
- `refused`: a slow read reads as refused, which the callers either expect
  or ask again for five seconds, scaled.

So Block 2 stays on `main` (D11-A).

The gate makes the premise exact:
the reply is known to be read and not yet applied.
That `Send` has not returned by then is still a window,
since nothing shows that a waiting goroutine would have run;
`testkit.Within` gives it, counted from that moment and scaled.

### For Block 3: tests that are missing

- **A password or secret is never a draft.**
  The rule is a comment
  (`internal/server/ui/src/shared/field.tsx`, `TextField`);
  its type allows `draft` with `type="password"`.
  A draft is kept by its form across its parts, so a secret in one
  would outlive the field.
  `tools/ui-test/test_admin_updates.py` checks a provider's secret
  stays in its field and Reset clears it, not where it is kept.
  Today's password fields all pass `value` and `set`, or take no draft:
  `PasswordField` (`shared/password.tsx`) has no `draft`,
  and the `TextField` passwords are in `admin/Providers.tsx:108`,
  `serverbackups/Targets.tsx:361` and `signin/FromBackup.tsx`.
  So the type can change without a call changing.
  `TextValue` is shared by the text fields alone; `type` is not part of it.
  It is a shipped path (`internal/**`).
  `[CLEANUP]` does not fit: `COMMIT.md` 4.1 limits it to imports, whitespace,
  formatting and rearranging, so the change needs its bullet (5.1),
  as a fragment (5.5, 5.6).
  It mends no fault of a release, so it goes to `main`,
  whose line is 0.21.
- **The channel's read after the page's own change.**
  `ownChannelEnded` reads the settings once more where an event came meanwhile
  (`internal/server/ui/src/software/store.ts:105-114`).
  `test_the_channels_own_change_event_reads_nothing_behind_its_back`
  (`test_maint_updates.py:417`) checks the read held back, not the one after.
- **The log's who choice for a first owner.**
  `logLoadUsers` asks again where who is in changed
  (`internal/server/ui/src/log/store.ts:649-654`).
  On a server without users it keeps an empty list;
  once the first owner is made, the list must be read.
  A test covers a key pasted
  (`test_the_who_choice_follows_another_user_without_a_sign_out`),
  none covers the first owner.
- **Every sign's `<symbol>`.**
  A `<use href="#icon-x">` of a symbol that is not there draws an empty box.
  `internal/server/ui_sprite_test.go` checks the names of the app's connect
  page against `connect.html`;
  nothing checks the server's page against `ui/index.html`.
  No name is built at run time in the sources read;
  some quoted names with these prefixes are classes or ids, not symbols.
  No name in use lacks its symbol in the sources of the four lines.
- **The log routes' query parameters.**
  `parseLogQuery` (`internal/server/log.go:122`) reads ten keys;
  `docs/api-v1-openapi.yaml` lists them twice,
  under `/api/v1/cubes/{sn}/log` and `/api/v1/log`.
  `openapi_test.go` compares routes and capabilities alone.
  The ten keys and both lists are the same on the four lines.
  AP SetpointHistory's Block 2 (#912, on `feat/0.21`) keeps each line's room
  and adds no parameter yet; a later block of it adds `setpoints` and `room`
  to the code and to both routes, which this comparison accepts.

### For Block 4: the pipeline's scripts

`GUIDELINES/project/CI.md`, section 2:
Code result gives the verdict of a run that changes documents alone.
It waits for a run still going,
walks on where a run only carried a verdict,
and, asked with `CODE_CHECK=1` by What to test on a push,
answers whether a verdict is known.

- `packaging/code-result.sh` has `TestCodeResultUnrun` and
  `TestCodeResultTestedRecord` (`packaging/ci_retry_test.go`).
  Their fake `gh` (`codeResultRoutes`) answers one completed run,
  so the wait (`code-result.sh`, the loop with `sleep 20`),
  a carried verdict and `CODE_CHECK=1` are tested by nothing.
- What to test's site answer is inline in `ci.yml`.
  The pull-request side has `TestCIPullRequestSiteAlone`
  (`packaging/ci_lib_test.go`);
  the push side, where `CODE_CHECK=1` can turn `code=false` into
  `code=true`, has no test.
  `runWhatToTest` (`ci_manual_test.go`) runs the step's script whole,
  so the push side needs no change of the workflow (D7).
- The script's `sleep` is an external command,
  so a `sleep` of the test's in the `PATH` keeps the test from waiting.

### For Block 5: the headings and the UI kit

- `tools/ui-test/test_headings.py` walks its states at the suite's cases,
  1100 and 390 px in English and German.
  It has no first-run setup card and no Cube in error,
  and checks levels and looks, not whether a heading fits.
  Some headings show a name and are cut with an ellipsis by design
  (`style.css`: `.tile-head h3`, `.house-name`); names are data,
  not translations.
  The page bar's title is cut the same way, and is a translation.
  French and Polish are no cases;
  the page changes its language in place (`changeLanguage`, `applyLanguage`).
- `wait_until` (`tools/ui-test/helpers.py`) returns `False` alone where it
  gives up, so a failure does not say what the page showed;
  `settled` returns the last value, and a wait that threw raises `LookThrew`.
  By a rough count at least 1700 of some 2200 calls compare inside the
  expression, so their last value is only `False`: the gain is in the others.
  pytest prints the call with its expression already, and cuts a `repr`
  in the middle at 240 characters.

## Implementation Plan

### How the plan runs

The coordinating session runs the plan with one building sub-agent,
one pull request per block from a branch of its own into the block's line
(never a branch named `maint/*`);
it merges a pull request once it is green
and merges upward (the owner, 2026-12-25).
This revision's commit rides with Block 1's pull request.

- Block 1: a branch cut from `origin/maint/0.19`, then two upward merges,
  `maint/0.19` into `maint/0.20` and `maint/0.20` into `main`,
  each a `merge:` commit.
  Before each is pushed, the tree guards run on the merged tree:
  `go test ./tools/helpers/ ./tools/identifiers/ ./tools/ui-test/idioms/`.
- Blocks 2 to 5: branches cut from `origin/main`,
  after Block 1 has reached `main`, one after the other.
- `maint/0.17` and `maint/0.18` are left out (D11-A).
  Each pull request says which lines were checked.
- Reviews are by Opus sub-agents;
  the coordinating session verifies.
- Every commit cites `AP TestLeftovers v1.1, Block <n>`, is signed,
  and ends with `Assisted-by: claude-code:<model-id>`, with no
  `Co-Authored-By`.
- Nothing is sent to a real Cube; tests use the fake Cube.
- One change touches a shipped path, the field's type in Block 3 (D4-D),
  and has a CHANGELOG fragment.
  Everything else is exempt: `*_test.go`, `internal/testkit/**`, `tools/**`
  and `docs/**`.
- Focused tests run locally with `MASSIMO_ENV_FILE=/dev/null` at `nice -n 10`;
  the suites run on CI.

### Block 1: The requests from a test's own goroutines

Line: `maint/0.19`, merged upward into `maint/0.20`, then into `main`.
No CHANGELOG fragment: test files, `tools/**` and `docs/**` only.

**The guard first**, so that it is seen to fail on the sites of the table.
New file `tools/helpers/goroutines_test.go`,
reusing `readRequestFiles` and `testFile` of `requests_test.go`:

- per package (`testFile.pkg`), the failing helpers:
  every function and method of its test files that calls `testkit.Request`
  (by the file's own name of the import), or a failing helper;
  a bare call matches a function, a selector `x.m(…)` a method name,
  and a name that is a parameter or a local of the calling function
  matches none (`atOnce`'s `send`);
  a local function literal that calls one counts too;
- the places that run elsewhere: a `go` statement (literal or call),
  a `.Go(func…)` call, `time.AfterFunc` and `context.AfterFunc`,
  and a function literal handed to a helper of the package
  that calls that parameter from a `go` statement (found by reading,
  so that `atOnce` and any later one count);
- a call of `testkit.Request` or of a failing helper in such a place fails
  `TestNoFailingRequestOffTheTest`, naming file, line and helper,
  and saying to send with `testkit.TryRequest`, `tryDo` or `tryPostBackup`
  and to judge the error where the test waits;
- no allow list and no comment that excuses a site.

`TestRequestsOffTheTestFind` holds it on fixtures, one case each:
a `go` literal, `go helper()`, `wg.Go`, `AfterFunc`, a runner like `atOnce`,
a helper two calls deep, a method, a local literal,
a shadowing parameter, `testkit.TryRequest` (not found),
and a call on the test's own goroutine (not found).

The package comment (`tools/helpers/doc.go`) describes the check and what it
does not see: a callback that the product, a server or a fake Cube runs,
a helper reached through a struct field or an interface,
and two methods of one name, which it takes for one.

**The call sites** (`internal/server`):

- In `config_api_test.go`, a type
  `reply struct{code int; out map[string]any; err error}` and
  `tryDo(ts, method, path, body) reply`,
  on `testkit.TryRequest` with `testkit.Raw()`;
  `do` and `tryDo` share the decoding of the answer.
  In `restore_api_test.go`, `tryPostBackup` likewise, sharing its options
  with `postBackup`.
- Each site of the table sends with these, passes the `reply` on,
  and the test's goroutine calls `t.Fatal` on `err`.
- No site keeps a bare receive:
  before each, `testkit.Eventually` waits until the channel holds what it is to
  hold, as `resend_test.go` does,
  with `testkit.For(…)` where the request does radio work
  (the two adds at once, the remove beside an add, the copy, the restore):
  today's receives have no limit, and the default of 5 s must not add a flake;
  `TestRestoreWaitsForTheStructureLock` takes one channel of `reply` in place
  of its two.
  `TestConcurrentAddCube` keeps its `wg.Wait` and checks the errors after it.
- `TestUnlockOnceAtOnce`: the function handed to `atOnce` sends with
  `testkit.TryRequest`, reports a failure with `t.Error`
  and returns an empty `secondAnswer`, as `secondRig.postSecond` does.
- `update_backup_test.go`: `backupsBefore(ctx, st)` returns the backups and an
  error; `beforeUpdate` calls it and fails on the error;
  `onStart` calls `backupsBefore`, and the test checks the error after
  `b.settle()`.

Documents: `docs/testing.md`:
"The requests of a server test" (rows for `tryDo` and `tryPostBackup`,
and that the guard holds the rule, with its limit)
and a row in "The guards and the soak".

**Verification:** `make ui` once, then

    MASSIMO_ENV_FILE=/dev/null nice -n 10 go test ./internal/server/ -count=1 \
      -run 'TestConcurrentAddsIntoOneRoom|TestRemoveAndAddAtOnce|TestCopyTakesANewerSetpoint|TestConcurrentAddCube|TestUnconfirmedRoomCommandNotResent|TestRestoreHoldsTheStructureLockWhileItRuns|TestRestoreWaitsForTheStructureLock|TestCubeClockWaitsForTheDutyCycle|TestWakeupWaitsForTheHolds|TestUnlockOnceAtOnce|TestUpdateTakesABackupFirst'
    go test ./tools/helpers/ ./tools/identifiers/

`gofmt -l`; `go vet` for linux, windows and darwin.
The guard's first run, before the call sites change, names the eleven sites.
At each upward merge, the tree guards on the merged tree
and the `internal/server` run above.
The whole suite is CI's, on each line.

### Block 2: The waits written by hand

Line: `main`: none of the four tests can fail on `maint/0.20` by its own
weakness (Analysis).

- `internal/cubelan/client_test.go`, `TestSendReturnsWithTheReplyApplied`:
  the hook calls `gate.Pass()` of a `testkit.Gate` for an `L` or `C` line.
  After the connection and the forgotten device, for each of the two sends:
  `release := gate.Hold()` (also `t.Cleanup(release)`),
  `done := sendAsync(ctx, c, m)`,
  `gate.Held(t, "the reply read, not yet applied")`,
  fail where `testkit.Within(100*time.Millisecond, …)` sees `len(done)` 1,
  `release()`, `outcome(t, …, done)`, then check the snapshot as today.
  `sendAsync` and `outcome` are in `send_turn_test.go`, the same package.
  The builder shows once that the test fails with `handle`'s two steps
  swapped (the reply handed to `Send` before `c.fold`), and restores them.
- `internal/testkit/ports.go`: `keptListener` counts, under its `mu`,
  the calls that are inside `Accept` past the closed check.
  `TestPortsKeep` waits with `Eventually` for that count to be 1
  in place of its sleep.
  The field stays unexported.
- `internal/server/update_api_test.go`, `TestUpdatePostsOneAtATime`:
  `time.Sleep(testkit.Scale(200 * time.Millisecond))`.
- `internal/cubelan/fakecube/oneclient_test.go`, `refused`:
  the read's deadline takes `testkit.Scale`;
  the dial's timeout stays 300 ms, since on Linux a refused dial waits it out
  and a longer one meets the kernel's next SYN after the dead session has ended.
  A comment says so.
- The four comments `Built by hand` of these sites go.
  `graceFromEachLoss` keeps its comment (D3-A).

**Verification:**

    MASSIMO_ENV_FILE=/dev/null nice -n 10 go test ./internal/cubelan/ \
      ./internal/cubelan/fakecube/ ./internal/testkit/ ./internal/server/ -count=20 \
      -run 'TestSendReturnsWithTheReplyApplied|TestPortsKeep|TestPortsClosed|TestUpdatePostsOneAtATime|TestSingleClientRefusesASecond|TestADeadSessionIsHeldUntilHoldDead'
    go test ./tools/helpers/ ./tools/identifiers/

`gofmt -l`; `go vet` for linux, windows and darwin.
The whole suite, the race detector's among it, is CI's.

### Block 3: The tests that are missing

Line: `main`: a type and new tests, which mend no fault of a release.

Two commits: the field's type, then the tests.

- `internal/server/ui/src/shared/field.tsx`, `TextField` (D4-D):
  its properties become a union over `type`:
  `"password"` goes with a free field by `value` and `set`,
  or one read through `inputRef`, both without `draft`;
  every other type keeps `TextValue` as it is.
  The component's comment says that the type holds the rule,
  and that it does not see a draft handed on as `value` and `set`
  (`value={d.value} set={d.set}`), which review reads for.
  No call changes.
  The builder shows once that `make ui-check` fails with `draft` put on the
  provider's secret, and takes it out again.
  Fragment `CHANGELOG.d/0.21/Changed/claude-testleftovers-password-draft.md`:
  "- The web UI's types refuse a draft for a password field."
- `tools/ui-test/test_maint_updates.py`,
  `test_the_channels_own_change_event_reads_nothing_behind_its_back`:
  the two held checks are let go with `released(page, c, fallback=True)`,
  then `wait_held(page, reads, n=n + 3)`, then `answered(page)`,
  then the settings were read exactly three more times:
  one by each of the two changes, one for the event that was missed.
  The reads follow one another, so `answered(page)` alone could fall between
  two of them.
  It fails with `reader(…)` taken out of `ownChannelEnded` (two reads).
  Its docstring says so.
- `tools/ui-test/test_first_owner.py`,
  `test_the_log_lists_the_users_once_the_first_owner_is_made`:
  `own_page(…, lambda: stage["me"])` with `stage = {"me": OPEN_SERVER}`,
  as `test_create_the_owner_from_the_card` does; the card skipped;
  the log shown, no who choice (`#log-user` hidden) and no read of the users;
  the owner made from the banner (`#open-banner-create`,
  `stub_creation(page, stage=stage)`, the form filled),
  which sets `stage["me"]` to `None`, so that who is in is the server's own;
  the log shown, `#log-user` shown and `MassimoParts.log.state.users` filled,
  waited for with `wait_until`.
  The builder shows once that it fails with `usersFor === who`
  taken out of `logLoadUsers`.
- `internal/server/ui_sprite_test.go`, `TestPageNamesOnlyItsSymbols`:
  every quoted name `icon-…` or `mark-…` (single, double or back quotes,
  an optional `#`) in `ui/index.html`, `ui/partials/*.html`, `ui/parts.js` and
  the plain scripts `ui/*.js` but `connect-parts.js` and `sw.js`
  is a symbol of `ui/index.html` (`symbolsOf`).
  The names that are classes or element ids are listed in the test with a
  reason each. In the sources they are `icon-defs`, `icon-factor-preview`,
  `icon-factor-select`, `icon-preview`, `icon-radio-preview`,
  `icon-radio-select`, `icon-window-preview`, `icon-window-select`,
  and `icon-btn` where the built `parts.js` holds it as a word of its own;
  the builder takes the list from the files the test reads.
  An entry that no file names fails the test.
  It fails where nothing is found.
- `internal/server/openapi_test.go`, `TestLogQueryParametersDocumented`:
  parses `log.go`, takes the string keys that `parseLogQuery` reads from
  `r.URL.Query()` (`Get`, `Has`, an index), and compares them as sets with the
  `in: query` parameters (a `$ref` followed) of `GET /api/v1/cubes/{sn}/log`
  and `GET /api/v1/log`, each way, naming the key and the route.
  It reads the file with the helper of `openapi_test.go` where AP DocLeftovers
  has made one.
  Any other use of the query's variable fails the test,
  so that a helper that reads keys for `parseLogQuery` cannot hide them.
  It fails where it finds no key.

**Verification:** `make ui`, `make ui-check`, then

    MASSIMO_ENV_FILE=/dev/null nice -n 10 go test ./internal/server/ -count=1 \
      -run 'TestPageNamesOnlyItsSymbols|TestConnectSpriteMatchesIndex|TestLogQueryParametersDocumented|TestOpenAPICoversRoutes'
    PYTEST_ADDOPTS='test_maint_updates.py test_first_owner.py' make ui-test
    go test ./tools/ui-test/idioms ./tools/helpers/ ./tools/identifiers/

`changelog.sh check` for the fragment;
`gofmt -l`; `go vet` for linux, windows and darwin.
The whole suite is CI's.

### Block 4: Code result and What to test

Line: `main`: new tests, which mend no fault of a release.

`packaging/ci_retry_test.go`:

- `runCodeResult` and `codeResultRoutes` are extended, not copied:
  a stage per test with the runs of each commit, each run's jobs and its
  statuses in turn (`in_progress`, then `completed`),
  `CODE_CHECK`, the deadline, the head commit,
  and a listing that fails;
  the two tests there now keep their cases.
  A `sleep` of the test's, written beside the fake `gh`, logs its argument
  and returns.
- `TestCodeResultWaitsForARunGoing`: a run in progress once, then completed
  and green → exit 0, one `sleep 20`, the output says it waits;
  with a deadline of 0 and a run in progress → exit 1, "did not finish within".
- `TestCodeResultCarried`: a commit whose run ran Code result,
  the commit before it with the run that gave the verdict:
  red there → exit 1, naming that run, although a green `Tested` status stands
  on the carrying commit; green there → exit 0.
- `TestCodeResultCheck` (`CODE_CHECK=1`): a red verdict → exit 0 and no
  summary; a run going → exit 0 with no `sleep`;
  no run → exit 1; the runs not listed → exit 2.

`packaging/ci_lib_test.go`, `TestCIPushWhatToTest`:
a helper beside `runWhatToTestOnPullRequest` makes the same scratch repository,
with a `packaging/code-result.sh` of the test's that logs `CODE_CHECK` and
exits as told, and runs the step as a push to `main`
(`GITHUB_REF=refs/heads/main`, `BEFORE` the base).
Cases:

- the site's documents alone, verdict known → `code=false`, `site=true`;
- the same, unknown (exit 1) → `code=true`, `site=false`, the summary says
  this run tests it;
- the same, unreadable (exit 2) → as unknown;
- code changed → `code=true`, and the script not called;
- every call of the script has `CODE_CHECK=1`.

Each case is shown to fail once with the branch of the script it tests
taken out.

Documents: none; `GUIDELINES/project/CI.md` describes these paths already.

**Verification:**

    MASSIMO_ENV_FILE=/dev/null nice -n 10 go test ./packaging/ -count=1 \
      -run 'TestCodeResult|TestCIPushWhatToTest|TestCIPullRequest|TestCIManualRun'
    go test ./tools/helpers/ ./tools/identifiers/

`gofmt -l`; `go vet` for linux, windows and darwin.
The whole suite is CI's.

### Block 5: The headings' walk and a wait that gives up

Line: `main`: tests and the test kit, which mend no fault of a release.

- `tools/ui-test/helpers.py`, `wait_until`:
  where it gives up with no error, it returns a value that is false
  and whose `repr` is the last value the expression gave,
  cut at 150 characters, and the wait's seconds;
  the expression is left out, since pytest prints the call with it;
  what it returns when it holds, and `LookThrew`, stay.
  The builder searches first for a caller that compares the result with
  `False` or `is False`; none is known.
  A class for that value is a new name of the kit,
  so it has its line in the index ("The kit's names"),
  which `tools/ui-test/idioms/kitindex_test.go` asks for.
- `tools/ui-test/test_kit_waits.py`, a new file,
  `test_a_wait_that_gives_up_says_the_last_value`:
  marked `@pytest.mark.cases("390-en")`, since it checks no layout:
  `wait_until(page, "1 - 1", 0)` is false and its `repr` names `0` and the
  seconds; `wait_until(page, "true", 0)` is `True`.
- `tools/ui-test/test_headings.py`:
  - `test_the_owner_card_has_its_own_title`: a page with `OPEN_SERVER`
    (`own_page`, `owner_card`), walked; `finish([("dialog", 3)])`;
  - `test_a_cube_in_error_skips_no_level`: with the `reads` fixture,
    the Cube not connected, its link stale, a device with a transmit error and
    a proxy that does not listen (`reads.cube`); walks the rooms,
    Cube settings, System settings and the header's open problem list;
  - The states of the main walk move into a function of the file that takes
    the `look` to call at each state; the Cube's repairs take it too.
    The level test calls it with `Walk.look`; its states and checks stay.
  - `test_long_headings_fit_at_390`, marked `@pytest.mark.cases("390-en")`:
    one walk, whose `look` at each state sets the page to German, French and
    Polish in turn (`changeLanguage`, then `applyLanguage`, nothing stored on
    the server), checks, and sets English again,
    as `test_group_title.py` does.
    It walks the main states, then the setup card and the Cube in error,
    with the same `look`.
    Every heading shown ends within the window and is not cut
    (`scrollWidth` within `clientWidth`),
    those for a screen reader and those that show a name apart
    (room tiles' `h3`, `.house-name`, a panel's `.panel-name`,
    listed in the test);
    the failure names language, state and heading.
- A heading that is cut off is a fault in the page:
  the builder stops and reports it, and does not loosen the check.

Documents: `docs/ui-testing.md`:
the index line of `wait_until` and "Waits and cleanups"
say that a wait that gives up says the last value it saw.

**Verification:**

    PYTEST_ADDOPTS='test_headings.py test_kit_waits.py' make ui-test
    go test ./tools/ui-test/idioms ./tools/helpers/ ./tools/identifiers/

The whole suite is CI's.

## Proposed commit message

This revision, in Block 1's pull request:

`chore(aps): TestLeftovers v1.1`

The owner's decisions and the lines after `maint/0.20` was cut.

One proposed summary line per commit of the blocks, two for Block 3:

- `test(server): A request from a goroutine of its own stops no test there`
- `test(waits): Four waits written by hand are made exact or take the scale`
- `refactor(ui): A password field's type refuses a draft`
- `test(ui): A channel read, the who choice, signs and log keys are tested`
- `test(packaging): Code result's waits and What to test on a push are tested`
- `test(ui-test): Two states more for the headings, and waits say what they saw`

## Change History

- v1.1 (2026-12-25): the open decisions taken as recommended (D3-A, D4-D),
  the lines after `maint/0.20` was cut (D11-A), how the plan runs,
  and the site lists checked on the four lines.
- v1.0 (2026-12-25): first revision,
  from the test items that retired plans left open,
  reviewed before it was presented.
