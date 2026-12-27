# Testing: how a test waits

The Go tests run against the fake Cube and need no hardware and no network (the contract,
"Tests").
Most of what they check happens a little later than the call that caused it:
a line reaches the fake Cube, the event pump hands an event on,
a backup is written.
This document says how a test waits for that.
The web UI's tests are [docs/ui-testing.md](ui-testing.md)
and [tools/ui-test/README.md](../tools/ui-test/README.md).

## The rule

A test waits for the thing it checks, never for a fixed time.

- **A thing that is to happen** is waited for until it holds,
  and the test goes on the moment it does.
- **A thing that is not to happen** is checked until something that shows it
  would have happened by then: a later line, an event, a count.
  A sleep proves nothing on a slow runner,
  where the thing would have come later.
- **Every wait's length takes the scale**, so that a slow runner waits longer:
  every deadline after which the test fails.
  Lengthening that can only let a slow runner pass;
  lengthening any other time can change what the test checks.

## The kit

`internal/testkit` holds the waits; only test files import it,
and its `TestOnlyTestsImportTheKit` fails where another file does.

| Call | What it does |
|------|--------------|
| `testkit.Eventually(t, what, cond)` | checks `cond` every 10 ms until it holds; fails after 5 s, scaled: "timed out after 5s waiting for *what*", the length as scaled (10s under `make race`) |
| `testkit.Within(d, cond)` | reports whether `cond` holds within `d`, scaled, and fails nothing |
| `testkit.Never(t, what, cond, end)` | fails where `cond` holds before `end` does, or where `end` does not come within 5 s, scaled; checks `cond` once more when `end` holds |
| `testkit.Scale(d)` | `d` times the scale: for a deadline the kit does not hold, such as a `select` on a channel |
| `testkit.For(d)`, `testkit.Every(d)` | options of the three waits: another length than `testkit.Wait` (5 s), another tick than `testkit.Tick` (10 ms) |
| `testkit.Cleanup(t, f)` | `t.Cleanup(f)` that lets go of `f` as it runs, so that a finished test keeps no store or server that `f` closes ("A cleanup that holds something big") |

`what` names what the test waits for, as the failure will read:
"the second backup", "the cube's connect".
Like `t.Fatal`, `Eventually` and `Never` are called from the test's own goroutine;
`Within` fails nothing and may be called from any.

Where the failure should show what the test saw,
the test says it itself:
`if !testkit.Within(5*time.Second, cond) { t.Fatalf("…: %v", seen) }`.

A helper that names what it waits for keeps its name and waits through the kit,
as `waitConnected` in `internal/server` does:
the name says what the test needs, the kit how long it waits.

A test of a day, a window or a timer moves a clock on instead of waiting:
`testkit.NewClock(at)` stands at `at` until the test's `Add`,
which runs the timers of `AfterFunc` it passes, in their order.
A product that takes a clock with a timer type of its own takes the kit's
through a small adapter of the test's package,
as `kitClock` is the server's `notify.Clock`.
The room checks' clock of the drift tests (`checkClock`) is another:
the real time plus an offset the test moves on,
so that the Cube's time, read at the greeting, moves on by itself too.

A date the code under test compares with the real clock is never a literal:
it is future when written and past some day later,
and the test then fails with no change to the code
(`TestUserCommands` gave a guest an end date written out).
The test takes the day from the clock, as `time.Now().UTC().Add(48 * time.Hour)`,
or pins the code's clock.

## A cleanup that holds something big

A cleanup that closes a store, a server or another thing of megabytes
is registered with `testkit.Cleanup(t, f)`, not `t.Cleanup(f)`.
It runs `f` at the test's end as `t.Cleanup(f)` does,
in the same order among the test's cleanups,
and lets go of `f` as it runs:
the closure the test keeps is a cell that `f` has left empty.
The testing package takes a cleanup off the end of the test's list
without clearing its place there,
so that a finished test keeps the closure of every cleanup it ran,
and the closure what it captured,
and the test binary's root test keeps each finished parallel test until the binary ends.
A store's event buffer is 4096 events, half a megabyte and more,
and each of `internal/server`'s tests that opened a store
kept its own to the end of the run:
in a subset of 119 tests 91 buffers were alive after the last of them,
68 MiB of the 105 MiB the heap held,
and the whole package's run, a 32-bit process in the armv6 job,
ran out of memory.

`storekit.Open` and `OpenAt` close their store through it,
and so do the start of `internal/server`'s rig
(the server's stop and the fake Cube's close) and `keepStore`.
A test that registers a cleanup over a store, a server, a fake Cube
or a client of its own takes it too.
A cleanup of a socket or a small value needs no such care.
What stays alive after it is held by a timer of the runtime:
a stopped one stays in a processor's heap
until the stopped ones are a quarter of it (the notify sink's scan),
a running one until it fires (the timer of a pairing that a test left running),
and each holds the closure it was made with, and what the closure captured:
a few servers of a run, not one of each test.

## The scale

`MASSIMO_TEST_SCALE` multiplies every wait: a positive number,
1 where it is not set.
A value that is not a positive number stops the tests at their first wait.

| Run | Scale | Why |
|-----|------:|-----|
| `go test ./...`, `make test` | 1 | |
| `make race` | 2 | the race detector slows the tests down |
| `make test-armv6` | 4 | QEMU runs them several times slower than the host |

CI's jobs run the same targets, and so the same scales.
A wait that holds returns at once, so a larger scale costs time only where a
test would fail anyway.

**A `-race` run by hand** takes what `make race` gives its tests:
scale 2, and `RACEGCFLAGS` ("The race detector").
A plain `go test -race` gives each wait half that time,
and a store-heavy test needs about twice its time with `checkptr` on in SQLite,
so a wait that holds under `make race` can time out there:
that timeout is the run's, not a flaky test's.
Where a document names `go test -race ./...`, as the shared Go baseline does,
it means `make race` here.
One package or one test runs through the target:

```
make race RACEPKGS=./internal/server TESTFLAGS='-run TestLogAfter'
```

or, after `make ui`, by hand with both:

```
MASSIMO_ENV_FILE=/dev/null MASSIMO_TEST_SCALE=2 go test -race -count=1 \
	'-gcflags=modernc.org/...=-d=checkptr=0' ./internal/server
```

What does not take the scale:

- **A window after which the test passes** because nothing came,
  such as a read that is to time out:
  a longer one may meet a later line that belongs there.
- **A sleep**, which paces the test against the product's own timers.
- **A time the test checks as the product's behaviour**,
  such as "connected within 700 ms after the address changed".
- **A time the test gives the product** as an option,
  such as a poll interval or a backup window:
  the product's own clock is not the test's wait.

**A product timer a test waits out** - a wait for an answer that never comes,
a window that runs to its end - is shortened through an option:
a field of the product's options or of the call's, 0 for the product's default,
which only the test sets.
A new one is never a package variable the test swaps,
which keeps the test off the parallel ones ("Parallel tests");
the tests that still swap one,
such as `TestWallReset` its `wallSilence` and `cmd/massimo`'s apt tests `healthEvery`,
are on their package's `serialTests`.
The network configuration's reads and writes take `cubelan.NetWaits`,
which `massimo netconfig` leaves 0.
Its tests against the fake Cube give the calls it answers deadlines of half a second,
scaled, and 5 s for a restart;
the calls it leaves unanswered get short waits of their own (`silentWaits`),
not scaled, since those are waited out in full.
The search's wait for the N and c answers of an answer is
`cubelan.SearchOptions.LateWait`, the server's `Options.discoveryLate`:
a second from the answer, which outlasts a test's run of 200 ms
wherever a proxy answers the identify request alone;
500 ms, scaled, in the runs of `discovering`.
Of such an option, a deadline for an answer that comes takes the scale,
since a slow runner would fail it, as `NetWaits.Ask` does;
a window waited out where nothing answers, as `NetWaits.Reread`,
and a pace the product keeps, as `NetWaits.Settle`, do not.
Where the length is what the test checks,
such as the second a late Cube gets (`TestSearchWaitsForALateAnswer`),
the test keeps the product's.

**A client's timeout against a local fake** is such a deadline
where the fake's answer is to come:
`internal/update`'s `shortAnswerWait` is 250 ms, scaled,
since a slow runner's answers take longer.
Where the timeout is what the test checks,
it is given to the call the test checks alone:
`TestDownloadOutlastsTheClientTimeout` reads the release with a client without one,
and only its download gets the client's 250 ms, which it outlasts;
the release's first answers took longer than that once on Windows.
A Cube client's `ReplyTimeout` is a deadline for the fake's answers too.
The short timings of a quick test client are named in the kit:
`testkit.QuickReplyTimeout`, 50 ms,
and `testkit.QuickPollInterval`, 100 ms.
The tests that shorten the timeout to wait it out against a silent fake,
and check the loss it brings against the poll's interval, which is not scaled,
keep the length they give.
The setup of a greeting that comes as its session ends,
`lateGreeting` in `internal/cubelan`'s tests,
also runs connections that must stay up,
and two answers a slow runner delays past the timeout would end one:
its client takes `testkit.Scale(testkit.QuickReplyTimeout)`.

A test that waits longer than it needs to shows in CI:
the jobs Vet and test, Race and Test (armv6, QEMU)
name their 20 slowest tests and their 10 slowest packages in the run's summary
(`GUIDELINES/project/CI.md`, section 3).

## A write on its way

The fake Cube applies a radio command once it acknowledged it:
at once, or `ApplyAfter` later, as a device takes it at its wakeup.
A test that checks a write while it is on its way -
pending, its tag, a 412 for a tag from before it -
does not race that window:
on a slow runner its read comes after the apply,
or after the re-read that confirms it.
It holds the fake's apply instead, for as long as it needs:

```go
release := fc.HoldApply() // the devices asleep: the write stays on its way
t.Cleanup(release)
// the write, and what the test checks while it is on its way
release() // they wake and take it
// the wait for the confirmation
```

- **While a hold lasts** the fake applies nothing:
  each command that falls due meanwhile,
  at its acknowledgement or `ApplyAfter` later,
  is applied at the release, in the order they fell due,
  before the release returns.
- **Holds nest**, and only the last release applies;
  a second call of one release does nothing,
  so `t.Cleanup(release)` beside the test's own call is safe.
- **A test that never releases** keeps the write on its way to its end,
  as `TestRoomProgramTagOfTheMembers` does.
- **A helper that checks a write's answer** holds the apply over its own
  call and releases it as it returns, as the drift rig's `setRoom2` does:
  a rig that polls often, as that one every 50 ms,
  shows the devices' new state to a slow handler before it judges the write,
  which it then finds confirmed, not pending.
- **`ApplyAfter` stays** for a test of the delay itself,
  as `TestApplyDelayDiscardAndOff`.

**The follow-up outlasts the release.**
The server re-reads a written C line after each of its `FollowUpDelays`
and judges the write not confirmed at the last re-read:
a release after it leaves the write unconfirmed.
`TestProgramTag` re-reads every 100 ms, 600 times.
The follow-up ends at the first re-read that shows the write,
so only a held write waits for more.
A write the L entry confirms, such as a setpoint, needs no re-read,
but its deadline (`confirmWithin`) counts from the answer,
and takes the scale, as in `TestRoomCommandConfirmed`,
or the test sets it ("A write's deadline").

## A write's deadline

A write that a device does not show is judged at its deadline,
`confirmWithin` after the Cube's answer (`confirm.go`):
its warning, and for a room setpoint of the API's its re-send (`resend.go`).
A test of what comes then does not race that window either:
it would have to check all it checks while the write is pending,
and make each newer write, before the window ran out.
It gives its writes a deadline they never reach, an hour,
and sets the moment itself:

```go
r := startServer(t, confirming(time.Hour, 0)) // the drift rig: resendOptions(time.Hour, …)
// the write, and what the test checks while it is pending
r.dueNow(2) // room 2's write is due: the follow-up judges it at once
// the wait for its warning, its re-send
```

- **`r.dueNow(room)`** (`confirm_test.go`) makes the deadline of the room's
  open write now and wakes the follow-up, which judges it at once.
  It waits for a write to the room whose deadline is still to come:
  called again after a warning, it makes the re-send's own write due,
  once the re-send has gone.
  Where none comes, it fails naming the room's unconfirmed lines,
  such as a `not_resent` and its why.
- **Before the call** the test waits for what the deadline is to find,
  such as the members that hear showing the write,
  since the deadline judges what the Cube's snapshot shows at that moment.
- **The queue's hold** (`engine.Options.SlotWait`) is no write's deadline,
  and nothing ends it early.
  A test of a re-send behind it checks the hold's length as the product's:
  the re-send's line comes the hold's wait after the hold's line,
  as in `TestUnconfirmedRoomCommandResentBehindTheHold`,
  not that nothing came by a moment the test happens to read.
  A test that must act during the hold, as
  `TestUnconfirmedRoomCommandNotResent`'s "superseded behind the hold",
  still has the hold's wait to do it in.

## The race detector

`-race` turns on `checkptr` too, which checks, as the code runs,
each conversion of an `unsafe.Pointer` to a typed pointer and its arithmetic.
`modernc.org/sqlite` is SQLite's C translated to Go and made of such steps:
under `-race`, checking them was half the time of opening a fresh store,
which the migrations make and most tests now copy ("The store's template").
So `make race` turns `checkptr` off for the packages under `modernc.org` alone
(`RACEGCFLAGS` in the `Makefile`),
and the store-heavy tests take about half as long.
The race detector stays on in every package, SQLite's included,
and `checkptr` in Massimo's own packages and in every other dependency.
SQLite's pointer steps are its own project's to test.
Go gives a package the last `-gcflags` whose pattern matches it, not their sum,
so a `-gcflags=all=…` in `TESTFLAGS` checks SQLite's steps again,
as `make race RACEGCFLAGS=` does alone.
A `-gcflags` in `GOFLAGS` comes before the `Makefile`'s,
so under `make race` a `-gcflags=all=…` there no longer reaches SQLite's packages:
put it in `TESTFLAGS`.

## The watcher

`Eventually` waits for a state: a count, a flag, an answer of the API.
A test that waits for **the next line or event after an action** -
the fake Cube's next `s:`, the server log's next warning,
the stream's next state -
waits through a watch instead,
and for the next line of the log's API through the log's cursor (below):
a state can already hold from before the action,
or be met by a line that is not the one the test caused.

A `testkit.Watch[T]` keeps every item it is fed, in the order fed.
The test marks it **before** the action, and waits from the mark:

```go
lines := cubewatch.Lines(fc)
m := lines.Mark()
// the action
got, next := lines.Await(t, m, "the s: line", cubewatch.Type('s'))
```

| Call | What it does |
|------|--------------|
| `w.Mark()` | the cursor after the last item fed: "from now on" |
| `w.Await(t, from, what, match)` | the first item from the cursor that matches, the rest skipped, and the cursor after it, from which a next wait goes on; fails after 5 s, scaled |
| `w.AwaitN(t, from, what, n, match)` | the first `n` items from the cursor that match, and the cursor after the last: "three failed retries"; the failure says how many came |
| `w.AwaitAll(t, from, what, matches...)` | an item for each match, in any order, each item for one match at most |
| `w.Count(from, match)`, `w.Since(from, match)` | how many items from the cursor match, and those items: for a test that compares them as a whole once they have come |
| `w.Seen(from, match)` | a condition that holds once a match came: the `cond` of an `Eventually`, or the `end` of a `Never` |
| `w.Never(t, from, what, match, end)` | as `testkit.Never`: fails where a match comes before `end` holds |
| `w.Has(t, from, what, match)`, `w.HasNot(t, from, what, match)` | the check, once the action is over, that a match has come, and returns it with the cursor after it; or that none has: fails at once, with what came |
| `w.Ended()`, `w.Err()` | whether the feed is over, such as a stream that ended; and why, as `End` said: `nil` while it goes on or where it ended plainly, a stream's read error where it was cut |

A `nil` match takes every item.
`Await`, `AwaitN` and `Never` take the kit's options (`testkit.For`,
`testkit.Every`).
A wait is woken by each item, so it goes on the moment its item came.
Where it times out, the failure says what it waited for, how long,
and what came since the mark, the last 20 items:

```
timed out after 5s waiting for the s: line; 3 since the mark:
	1 l:
	2 f:ntp.homematic.com,ntp.homematic.com
	3 l:
```

A feed that ended (`w.End`) fails a wait at once, with its reason.

- **Mark before the action**, never after:
  an item that comes before the mark is not waited for,
  and one that comes between the action and a late mark is lost.
- **A filter in place of an exact count:**
  `w.Since(m, cubewatch.Except('l'))` is what the Cube received since the mark
  without the polls, which come whenever the poll's clock says.
- **A wait after a wait** goes on from the cursor the first returned,
  not from a new `Mark`, which would skip what came meanwhile.
- **"Nothing came"** is `w.Never` with an end that shows it would have come:
  often an item of the same watch, `w.Seen(m, isPoll)`.
- **"At least n"** is `w.AwaitN`, not an `Eventually` on a `Count`,
  whose failure would not say what came.
- **A count of tries** a retry loop makes is counted from the change too,
  where the test changes what the tries meet:
  `TestProxyRetriedUntilTheAddressIsThere` counts the listens since its error changed,
  since the slot's own count reaches any number before the change.
- **Once the action is over** - the process ended, the call returned
  with its log written - nothing of it is on its way any more:
  `w.Has` checks that an item came, `w.HasNot` that none did, at once.
  Where an item could still be on its way, they are `Await` and `Never`.

The feeders:

| Feed | Call | Item |
|------|------|------|
| a logger the test hands the product | `log, w := testkit.LogWatch(level, tee...)` | `testkit.Record`: `Level`, `Msg`, `Attrs` (groups joined by dots, values as text), `Line`; matched by its whole message with `testkit.Msg(msg, key, value, …)` or `testkit.MsgAt(level, msg, …)`, by a part of its line (without the time) with `testkit.Contains(text…)` or `testkit.ContainsAt(level, text…)` |
| a child process's log (`cmd/massimo`) | `testkit.ReadLog(w, stderr)` | the same `Record`, read from slog's text or JSON lines |
| an event stream the test opened | `testkit.StreamWatch(t, resp.Body)` | `testkit.Event`: `ID`, `Kind`, `Data`, or a `Comment` such as the keep-alive; matched with `testkit.Kind(kind, contains…)`; `w.Err()` tells a stream the server ended (`nil`) from one that was cut |
| a channel the test would read, such as a Cube client's `Events()` | `testkit.ChanWatch(t, ch, show)` | the channel's |
| the lines a fake Cube receives | `cubewatch.Lines(fc)` | `cube.Message`; filtered with `cubewatch.Type('s')` and `cubewatch.Except('l', 'f')` |

`testkit` imports no package of the module:
their tests import the kit, and an import back would be a cycle.
The fake Cube's lines are watched in `internal/testkit/cubewatch`,
a test-only package too,
through the fake Cube's hook `OnReceive`, which changes nothing the fake does.
The fake receives each line as it reads it,
also while it is silent (`SetSilent`), when it holds every answer:
a wait for a command written behind a poll the silence holds sees it come.
`cubewatch` does not import the Cube client,
so that the client's tests can use it;
the client's events are a `testkit.ChanWatch`.
The fake Cube's own tests cannot import `cubewatch`;
one that waits for its lines feeds a `testkit.Watch` from `OnReceive` itself.
A `ChanWatch` takes its items from the channel in a goroutine of its own,
so "once the action is over" holds for it only once the item that shows it
came through the watch: a `Has` or `HasNot` right after the action can miss
an item still in the channel.

## The log's cursor

The log's API (`GET …/log`, `docs/api-v1.md`) is no feed a watch could take:
a client reads it,
and a watch fed by a goroutine reading it would need a read to catch up at each mark.
A test of `internal/server` that waits for the log's next line after an action -
a device's state line, an `error_reset`, a warning of a write not confirmed -
marks the fake Cube's log before the action and waits from the mark,
as with a watch (`logcursor_test.go`, AP LogCursor):

```go
m := logMark(t, ts)
// the action
ev, next := logAfter(t, m, "the error_reset", logLine("error_reset", "0a010d"))
```

| Call | What it does |
|------|--------------|
| `logMark(t, ts)`, `logMarkAs(t, ts, token)` | the cursor after the newest line of the fake Cube's log, at any level: "from now on"; its read writes the store's pending lines first, so that a line kept before the mark is behind it; `logMarkAs` for a server that asks for a token |
| `logStart(ts)` | the cursor before the log's first line, for a helper that counts the whole log, "the log has n", as `waitWatch`, `waitOutcome` and `waitSlotsEvents` do, or takes its first line of a kind, as `waitUnconfirmed` |
| `logAfter(t, c, what, match)` | the first line after the cursor that matches, and the cursor after it, from which a next wait goes on; fails after 5 s, scaled |
| `logAfterN(t, c, what, n, match)` | the first `n` lines after the cursor that match, and the cursor after the last; the failure says how many came |
| `logLines(t, c, match)` | the lines after the cursor that match, as the log holds them now: once the action is over, what came since the mark, or that none came after the lines a wait took |
| `logLine(kind, device)` | a match of a line of `kind`, and of `device` where it is not `""`, at info and above: the line a page shows without `level=` |

A cursor is the id of the last line before it.
Each check of a wait reads the log forward with `after=<id>` from the last line it read,
at every level, page after page,
in the test's own goroutine:
it reads each line once, misses none, and stops at no page's `limit`,
where a count over one page stopped at its 500 or 1000 lines.
Since it reads every level, a match says the level it takes:
`logLine` and `atInfo` take what a page without `level=` shows,
a match of its own takes a debug line too.
A `nil` match takes every line.
A failure says what came since the cursor, the last 20 lines,
each with its id, level, kind, device, changes and summary,
as a watch's does.
A cursor beyond the log's newest line, one the log never gave out,
is the API's `409`, and fails the test at once (AP LogCursor, D3-A).

The helpers read one route, a Cube's own:
the fake Cube's, `GET /api/v1/cubes/KEQ0000100/log` (`cubeLogPath`).
A test of every Cube's log, `GET /api/v1/log`, reads that route directly.
A Cube without its row in the store keeps its log in memory,
whose ids lie far above the store's:
a mark taken then is beyond the store's newest line
once the Cube's log moves to the store with its row,
and every read from it is answered `409`.
With `stored()` the Cube has its row before the start returns.

- **Mark before the action**, never after, as for a watch;
  after `pumpSync` where the pump could still write an earlier report's line,
  which the wait would take for the action's, as `settleState` marks.
- **A wait after a wait** goes on from the cursor the first returned.
- **"The log has n"** - n warnings, n slots lines -
  is `logAfterN` from `logStart`,
  and `logLines` after the cursor it returned is empty:
  none came after them.
  So is "this line, and no second one" after a mark,
  as TestAutoReset checks its second `error_reset`.
- **Right after the start**,
  the log holds what the start waited for ("The start"):
  the greeting's lines, the connected line, `server_started`,
  what the pump's turn of the connected line writes.
  A test reads them directly, without a wait.
- **A line written by a call that returned**, such as `s.logServer`'s,
  is in the log at the next read, the store's pending lines written first;
  a wait from a mark before the call returns it at its first read.

The cursor or a watch of the server's log (`withLog`, `testkit.LogWatch`):

- **The cursor** is for what a client of the API reads:
  a line of the log as the store or the memory keeps it,
  with its id, its level, its summary, its command and who started it;
  a filter's page (`kind=`, `device=`, `command=`) is read directly
  once the cursor has its lines.
- **`testkit.LogWatch`** is for what the server writes to its process log,
  serve's text log:
  the message and attributes a user reads there, the Cube client's lines,
  a warning that is no line of the API's log.
  A line of the API's log is printed there too,
  but a test of what the API's log keeps waits through the cursor:
  the printed line has no id,
  and is printed before the store keeps it, or drops it.

## The pump

The API shows a Cube's devices,
rooms and connection from the Cube client's snapshot,
which changes the moment the client reads the Cube's line.
The server's event pump takes the client's event after that,
and only then writes the log's line, publishes the stream's event,
confirms a write or queues a reset.
A test that saw a change through the API and goes on to read the log,
the stream or an alert, or changes the Cube again,
can be ahead of the pump: on a loaded runner it is.

In `internal/server`'s tests, `rt.pumpSync(t)` waits until the runtime's pump
has handled every event its client had sent out at the call,
those of the Cube's lines the client was handling then included;
`pumpSync(t, s)` does it for each of the server's Cubes.
After it:

- **the log** holds the pump's lines: `GET …/log` writes the store's pending
  events before it reads;
- **a subscriber's channel** holds the pump's events,
  as `TestWallReset`'s does;
  a stream read over HTTP still needs a watch's `Await`,
  since the handler writes it in a goroutine of its own;
- **what the pump does in its turn** is done:
  a room's confirmation, a reset queued, a backup's window touched.

When a test needs it:

- **after the start, before the first action**, where what the test checks is
  measured against the greeting:
  a configuration's or a list's changes, a state line's.
  The start calls it ("The start");
- **after it saw a change through the API**,
  before it reads the log, the stream's events or the alerts,
  or changes the Cube again;
- **before a test event** (`mark`) that ends a `Never` on the stream:
  what the pump makes of the steps before is then published before it.

What it does not cover:

- **a change the client makes outside the Cube's lines** -
  a lost connection, a first dial that fails
  (the `disconnected` of a Cube that never answers, `secondCube`),
  a held connection that resumes, a pairing -
  which the test waits for by its event or its line,
  or by the call that made it, as a device forgotten by the removal;
- **what the pump starts and does not wait for**:
  a command it queues (its line on the fake Cube, through `cubewatch`),
  a re-read, a notification;
- **the server's timers**,
  such as a backup window, a follow-up's delays or a write's deadline.

It rests on three values that exist for tests:
the Cube client's count of the Cube's lines it is handling,
and the number of the last event it sent out (`cubelan.Event.Seq`;
both through `Client.EventCounts`),
and the pump's number of the last event it handled (`runtime.pumped`).
An event dropped because no one read it leaves no gap:
a newer one follows it, and the pump that handled that one is past both.

## The start

Every test of `internal/server` starts its server with
`startServer(t, opts...)` (`start_test.go`),
over a fake Cube KEQ0000100 with the recorded greeting.
It returns once the Cube is connected,
through its runtime whatever the API's token asks,
the pump has handled the greeting (`pumpSync`),
and the store's writer has written what came before,
the server's start included: the same for every test,
which waits for none of it again.
With `withCubes` it waits for nothing:
no Cube, and not the store's writer, which `Run` may not have started yet.
`Run` starts the writer before it starts a listener or a Cube:
the writer is registered when `Run` has started it,
so that a flush or a read of the log waits for it from then on,
and the events queued before `Run` are written before the first Cube is dialled
(`TestRunWritesWhatWasQueuedBeforeIt`).
The rig it returns:

| Field | What it is |
|-------|------------|
| `r.fc`, `r.addr`, `r.lines` | the fake Cube, its address, and the watch of every line it received (`cubewatch.Lines`); `nil` with `withCubes` |
| `r.s`, `r.ts`, `r.rt` | the server, its API (`httptest`), and KEQ0000100's runtime; `r.rt` is `nil` with `withCubes` |
| `r.st` | the store, `nil` without one |
| `r.log` | the watch of the server's log, with `withLog` |
| `r.stop()` | stops the API, then `Run`, and waits for its end; the cleanup calls it, and a test that stops the server itself, as a restart does |

The options:

| Option | What it does |
|--------|--------------|
| `withOptions(o)` | the server's options; the start sets their Cubes, and a gap of 1 ms where `o.Queue` sets none |
| `editOptions(f)` | changes them, after `withOptions` whatever the order |
| `stored()`, `onStore(st)` | a store, a copy of the template ("The store's template") or one given, whose row of KEQ0000100 is the Cube, added where it has none; `seedStore(f)` writes to it before the server starts, an event of the log through `seedEvent` (below the table) |
| `storeOn(clock)` | with `stored()`: the store counts its times on `clock`'s, not on the real ones (`storekit.OpenAt(t, dir, now)`, `Open` with the store's clock), for a test whose clock stands in the past: the store keeps its events `log.keep_days`, 30 days, from its own time, and on the real one the events of a first start were pruned as the next start began, once the real day was 30 past the test's; `resetsOn(clock)` sets it |
| `withGreeting(g)`, `changeGreeting(f)`, `rooms()` | another greeting, a change to it, the rooms fixture (`fakecube.RoomsFixture`) with the commands applied |
| `withFake(f)`, `withCube(f)` | a change to the fake before it starts, to the Cube's configuration |
| `withCubes(cfg…)`, `alsoCube(cfg)` | other Cubes in place of the fake's, for a Cube that is late, held or found; one beside it; the start waits for neither |
| `again(r)`, `overFake(fc, addr)` | the store and the fake of an earlier start: the server started again; a fake started already |
| `beforeRun(f)` | a change to the server before it runs |
| `quiet()` | a poll once an hour, so none while the test runs, and no refresh |
| `withLog(level)` | the server's log into `r.log` |
| `listenOn(ports)` | the proxies' listeners from the ports the test holds ("Ports") |

An event of the log is seeded by `seedEvent(t, st, cubeID, ev)`,
in the function `seedStore` is given:
it writes at once (`Store.InsertEvent`) and fails the test on an error,
so that the seed does not depend on the start.
`st.AddEvent` only queues the event for the writer that `Run` starts after the seed;
`Run` writes it before the first Cube is dialled,
so that a watch that reads the log once, at the Cube's first greeting,
as the slots' and the mismatches' do, finds it there too.
The writer prunes the events older than `log.keep_days`, 30 days, as it starts,
the log's newest row excepted:
a seed dated more than that before the real day takes `storeOn(clock)` too.
An event the server emits after the start, a watch's at the first greeting,
is queued by the pump, which the test's read can be ahead of ("The pump"):
a test that reads one waits for it, as `waitSlotsEvents` does,
and does not read the log once.

A test file bundles what all its tests need into an option of its own,
as `storedRooms`, `resetsOn`, `confirming` and `discovering` do;
a rig with waits of its own builds on the start and keeps its name (`startDrift`,
`startSlotsCube`, `startMismatchCube`, `startMovingCube`).
The recorded greeting is read once for every test:
`recorded(t)` returns a copy of it, the test's to change.
One test runs the server by hand, since it tests `Run`'s start and end:
`TestNothingStartsAfterRun`.

## Parallel tests

The tests of `internal/server`, `internal/store`, `cmd/massimo`,
`internal/cubelan` with its fake Cube, and `internal/serve` run in parallel:
every test calls `t.Parallel()` as its first statement,
but those on its package's `serialTests` in `parallel_test.go`,
each with its reason.
Go runs the listed tests first, one after the other,
and the parallel ones once the listed ones have ended,
as many at a time as `-parallel` says (by default as many as there are CPUs).
The other packages are not guarded:
a test there runs in parallel where its author called `t.Parallel()`,
as many of `internal/testkit`'s and `packaging`'s do,
and one after the other where not;
the serial ones of a package run first, as above.
Nothing checks them, so a parallel test there follows the same rules (no `t.Setenv`,
no swapped package variable, no fixed port) on its own.

A test goes on the list where it:

- **swaps a package variable** (`lookupCNAME`, `argonKey`, `pruneChunk`)
  or calls `t.Setenv`, which panics in a parallel test;
- **changes what the whole process shares**:
  its environment, its working directory (`t.Chdir`),
  a signal sent to it (`TestCatchSighup`),
  or what it counts for all its goroutines,
  such as the allocations of `runtime.MemStats`;
- **binds a fixed port**,
  such as a Cube added through the API as the only one,
  whose proxy listens on the Cube's port, :62910;
- **checks a time as the product's**,
  such as "the observer's calls return within 500 ms",
  which the tests beside it would stretch.

`cmd/massimo` keeps its options in package variables,
such as the selected Cube of `-sn`, the log level and the update's hooks,
and reads its settings from the environment;
`internal/serve` reads the settings file's Cubes from the environment.
A test of either that sets them stays on the list,
until the product takes them as arguments.

A swap goes through `testkit.Swapping(t)`, called before it,
in the test or in the helper that makes the swap, as `fakeDiscovery` does.
It sets an environment variable through `t.Setenv`,
so a swap in a parallel test panics at once instead of racing with the tests beside it.

`TestParallelOrListed` in each of the packages calls
`testkit.ParallelOrListed(t, ".", serialTests)`,
which reads the package's test files, those of every system,
and fails where a test neither calls `t.Parallel()` first nor is on the list,
where a listed test calls it,
where the list names a test that is not there or gives no reason,
and where `Parallel()` is called outside a test's own body and a subtest's
function literal, such as in a helper.
The kit's own test holds the guard to each of these.

A subtest calls `t.Parallel()` where it builds its own server,
as those of `TestUnconfirmedRoomCommandNotResent` do;
one that goes on from what the subtest before it left does not.
The guard does not check which subtests call it.

What the parallel tests share:

- **the recorded greeting**, read once;
  `recorded(t)` returns the test's own copy;
- **a helper's state across tests**,
  such as `serverStore`'s map of each test's store, which is a `sync.Map`;
- **the environment as `TestMain` left it**:
  `internal/serve`'s unsets every `MASSIMO_CUBE_*` variable before the tests run,
  its parallel tests fail where one is set (`noCubeEnv`),
  and `clearCubeEnv` makes the plain forms the serial test's,
  so that what a settings file it loads sets is undone at its end;
- **massimo built once** (`builtBinary` in `cmd/massimo`),
  which the tests that run `massimo serve` as a process start side by side,
  each with a data directory of its own and the API at port 0,
  in `massimo-test-bin-*` in the temp directory:
  `TestMain` removes it, trying for 5 s,
  and names on stderr one it could not remove (seen with `-v`),
  and a run sweeps one a killed run left once it is a day old;
- **the store's template**, made once per test binary and only read;
  each test writes a copy of its own ("The store's template");
- **SQLite's allocator**,
  since `modernc.org/libc` takes one lock for every `malloc` and `free` of the process:
  the tests that open a fresh store wait for each other while its migrations run,
  which is why most tests open a copy of the template instead.
  The store's tests still take no less time on more than four cores:
  under `make race` their time is that of the migrations' own tests,
  which migrate released stores and take up to 50 seconds each.

On a busy machine, a step that a quiet one always wins can come second:

- **a wait for the Cube client to see a fake that closed** is `awayWait`,
  the kit's wait and the client's reply timeout,
  since a poll the close cut off waits that out first;
- **a C line set with the fake's `SetConfig`** is not in its greeting,
  so a reconnect brings the old one back:
  `takeConfig` sets both, as the Cube's greeting carries what its devices took.

## The store's template

A store the migrations make costs about a tenth of a second,
and under `make race` most of a second,
much of it under the one lock of SQLite's allocator ("Parallel tests"):
sixteen opened side by side take as long as sixteen one after the other.
The migrations therefore run once per test binary, into a template,
and a test that opens a store itself opens a copy of it,
which costs a few milliseconds, 25 under `make race`,
unless it needs a fresh store (below).

`storekit.Open(t, dir)` (`internal/testkit/storekit`) opens the store of `dir`,
of a new temporary directory where `dir` is `""`,
and closes it at the test's end (through `testkit.Cleanup`,
"A cleanup that holds something big");
where `dir` has no `massimo.db`, its file is first a copy of the template,
and a file already there is opened as it is, as a restart's is.
`internal/server`'s `testStore` and the start's `stored()`,
`internal/serve`'s `testStore`,
and the tests of `cmd/massimo` that open a store for a server they build
open their stores through it.
`storekit.Raw(t, st)` opens a second connection to the file of `st`,
past the store, as another process holds one,
waiting for a lock as the store does, and closes it at the test's end:
for a test that writes what the store never writes,
such as a row an older version left,
or that holds the file's lock while the store works.

- **The template** is a store that `store.Open` makes in a temporary directory,
  at the version `test`, the first time a test asks for it:
  it is closed, its file read, and the directory removed at once.
  The close brings the WAL into the file;
  a `-wal` or `-shm` left behind, which would hold what a copy lacks,
  or a file below the binary's schema version, which every copy would migrate,
  fails each test that asks for the template.
- **A copy** is the template's bytes, mode 0600.
  `store.Open` finds nothing to migrate,
  and makes `node.key` and `opaque.key` as it does for a fresh store.
  What the file holds is the template's in every copy of the binary:
  `node.id` and `tenant.id`, the seeded rows and their times;
  and `Created()` reports false.
- **A test opens a fresh store** where a copy is not what it checks:
  a migration's own test, an upgrade, a raise or a downgrade,
  and a test of what the migrations make of an empty file,
  such as the schema (`TestStoreSQL`, `TestSyncColumns`),
  the seeded roles and the node's identity.
  A test that needs two distinct node identities,
  such as a test of two nodes' sync,
  opens fresh stores too: copies share `node.id` and `tenant.id`.
- **Where the product opens the store itself**,
  as `serve.Open`, a `massimo serve` process and `massimo user` do,
  it makes its store on the empty data directory, as at a first start,
  and the test copies nothing into it.

The half of the template that needs no store is the kit's,
as `testkit` holds the watch that `cubewatch` builds on ("The watcher"):
`testkit.FileTemplate(name, build, check)` makes the file `name` once per test binary
in a temporary directory, refuses a `-wal` or `-shm` beside it,
takes its bytes, runs `check` on it, and removes the directory;
`testkit.WriteNew(path, b)` writes a copy, mode 0600,
where no file is at `path` yet.
`storekit` builds on them with `store.Open` and a read-only open,
and so do `internal/store`'s own tests (`template_test.go`),
which cannot import `storekit`, since it imports the store:
`open(t, dir)` opens a copy where `dir` has no store yet,
`copied(t)` is a temporary directory that holds one,
for a test that opens it with options of its own, such as a clock or a log,
and `openFresh(t, dir)` runs the migrations.

## Ports

A test holds a port for as long as it needs it, and hands the listener on.
It never closes a listener to learn a free port,
nor closes one and opens another on its port:
between the two, another program can take it,
such as another package's tests under `make race`.

- **`testkit.Listen(t)`, `testkit.ListenPacket(t)`**:
  a TCP listener, a UDP socket, on the loopback at a port the system chose,
  closed at the test's end.
  The test hands them on: `fc.Serve(testkit.Listen(t))`,
  or to a product's listen hook.
  A UDP socket held and never read is an address where nothing answers,
  such as a discovery target without a Cube.
- **`testkit.BindOrSkip(t, err)`** ends a test whose own listen failed:
  it skips where the platform lacks the address,
  as macOS has 127.0.0.1 alone of the loopback's 127.0.0.0/8,
  and fails on any other error, such as a port another program holds,
  which a skip would turn into a green run with the test not run.
  CI's jobs Vet and test, Race and Test (armv6,
  QEMU) name every test that skipped, with its reason,
  in the run's summary (`GUIDELINES/project/CI.md`, section 3);
  the Windows and macOS jobs do not report their skips.
- **`testkit.Closed(t, ln)`** says whether a listener is closed.
  A test that a product stopped listening asks the listener the product
  was handed or opened, never a dial of its port that is to be refused:
  a port the product has given up is nobody's,
  so that another program, such as another package's tests,
  can take it, and the dial then connects and says nothing of the product.
  It asks the listener's own socket, and answers at once:
  it takes no deadline and no connection from an accept in progress,
  and it fails the test for a listener that gives no socket (a TLS listener).
  `internal/serve`'s `TestCloseWithoutRun` asks the instance's listener,
  and the server's `ports.closed(t, addr)` the proxy's, as below.
- **The server's proxies** listen through `heldPorts` (`ports_test.go`)
  and the start's `listenOn(ports)`, over the hook `Options.proxyListen`.
  `ports.hold(t)` is an address whose listener goes to the first listen at it.
  `ports.taken(t)` is one the proxy gets only once the test frees it:
  until then its listens fail as at a port another program holds,
  since the test holds it.
  `ports.listens(addr)` counts the listens at an address:
  `TestProxyRetryStops` holds a port it never gives,
  and checks that a stopped slot tries it no more.
  `ports.closed(t, addr)` is whether the proxy closed the listener it was given:
  `TestPutCube` checks that the old address of a moved proxy is closed
  and was listened at once.
- **The announcer** takes its two sockets through `options.listen`
  (`heldSockets` in `internal/announce`).
- **The Cube goes and comes back** with `fc.Pause()` and `fc.Resume()`,
  in place of a fake closed and a second one started on its address.
  `Pause` drops the clients and refuses new ones;
  the address stays the fake's.
  On Linux a client's dial is refused, as at an address where nothing listens:
  the listener closes, and a socket bound without listening holds the port.
  Elsewhere the listener stays open, and the fake resets each connection it
  accepts before any line: the dial succeeds, and the connection ends at once.
  The Cube client takes both as a failed attempt.
  `Resume` greets as before, with what changed in the fake meanwhile,
  and the port is its listener's alone again.
  A `SingleClient` fake keeps a dead session it holds across the pause,
  and refuses as before once resumed.
  A fake that is never paused is unchanged,
  but for a `SingleClient` fake on a listener that is not TCP's,
  which refuses a second client by a close;
  `massimo fakecube` has no pause, and listens on TCP.
  For the moment of a `Resume`, another listener can take the port,
  as in the race of a port freed and taken again; `Resume` then fails.
- **An address where no Cube is** is a paused fake
  (`goneFake` in `internal/cubelan`'s tests).

Where a product takes an address alone, no listener can be handed on,
and the free-port helper stays there, its comment saying why:

- `freeUDP` in `internal/server`, for the server's own discovery socket
  (`Options.DiscoveryAddr`), which the test also sends to;
- `freeAddr` in `internal/serve`, for the proxy of `MASSIMO_CUBE_PROXY`;
- `freeAddr` in `cmd/massimo`, for serve's `-proxy`
  and the Windows service test's `-listen`.

## Still written by hand

- **A sleep before "nothing came"** stays where the test has no end to wait for yet,
  and takes no scale: the server's timers, which `pumpSync` does not end,
  are such waits.
- **An address nothing listens on**, for a dial that is to fail
  where no fake Cube stands for it,
  is a listener opened and closed: `deadAddr` in `internal/env`,
  `dead` in `cmd/massimo`'s `options_test.go`,
  `closed` in `internal/server`'s `proxied_test.go`.
- **A shell that a test signals** waits for the test in reads of a second,
  not in one long `read -t`:
  a signal that reaches bash just before a read blocks is seen only when that read ends,
  so the shell's trap would run late by the whole wait
  (`slotWaits` in `tools/app-emulator/scripts_test.go`).
  A read for data the test writes to a fifo loses nothing:
  the data stays queued.
