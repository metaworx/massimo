# NOTE UnscaledWaits v1.0: Block 4 deviations

Where the guard of Block 4 reads less or more than the plan says,
where a site stays that the plan's rows would change,
and what stays open.
The limits of the guard are in `docs/testing.md`, "Still written by hand".

## Where the guard differs from the plan

- A `testkit.Within` whose result is dropped is not read.
  The plan lists it among what the guard finds.
  It is left out: the lines after a `Within` check what it waited for,
  so its timeout fails the test, with a message of its own,
  and a test that drops the result and checks nothing after it is for the review.
  "Still written by hand" in `docs/testing.md` names it among what the guard cannot check.
- An elapsed-time guard is read where its subject is `time.Since(start)`
  or `time.Now().Sub(start)` of a plain variable, or a variable the function
  assigns from either (`took := time.Since(start)`,
  then `took > d`, also `if took := …; took > d`).
  The plan says `time.Since(x)`;
  `time.Since(row.At)`, the age of a time the product set, is no wait,
  and a rule that flagged it would ask for a comment that is not true.
  An elapsed time that a function returns (`took := s.stop(t)`) is not read.
- The guard follows the scale further than the plan,
  and stricter:
  through a variable or a constant of the package
  and through a function of another package (`testkit.LiveReplyTimeout()`),
  but a name passes only where every value it takes is scaled
  (a literal assigned in a closure, a parameter, a range variable fail it),
  and a function only where every return is.
  The plan follows a variable of the same function only.
  `testkit.For` is not a scale:
  it gives an option, which the wait scales itself.
- The plan's `Gate for a hook that can hold` names a type.
  The comments name its method, `Gate.Pass`, which the product's hook calls;
  a comment may name a method (`Gate.Pass`, `Watch.Never`, `Watch.Await`)
  or a function (`Scale`), as the module declares it.
- The guard also reads `time.NewTimer`, `time.NewTicker`, `time.Tick`,
  `context.WithTimeoutCause` and `WithDeadlineCause`,
  and reads a package under the alias a file gives it.
  The plan names none of them; no test file uses any of them today.
- Six elapsed guards stay literal, with a comment naming `Scale`.
  Each checks a timer of the product or of the fake,
  which the test does not scale:
  `hookWaitDelay` in `internal/certs/dns01_test.go`,
  `ReplyGap` in `internal/cubelan/client_test.go`,
  the second of an inclusion in `internal/cubelan/fakecube/fakecube_test.go`,
  `SlotWait` and `DutyWait` in `internal/engine/queue_holds_test.go`,
  `DutyWait` in `internal/engine/queue_test.go`.
  A scaled bound would no longer be the timer's length,
  and a lower bound cannot fail on a slow runner.
  The plan's rule for an elapsed guard is `Scale`,
  which fits a test's own limit only.
- `internal/install/windows_exit_test.go`,
  the `time.After` of the child's ceiling,
  takes the comment instead of a rule for it:
  the parent scales the ceiling and tells the child through `MASSIMO_TEST_CHILD_MS`,
  which a parse of the child's file cannot see.
- The plan has this guard reuse the comment parser of AP RequestHelpers'
  guard, if that has landed on `main` with one of the same form,
  so that one parser serves both.
  It has landed (`tools/helpers/requests_test.go`),
  and this guard keeps its own parser (`parseBuiltByHand` in `unscaled_test.go`).
  The two read the one comment form by different rules:
  RequestHelpers' takes a helper of `internal/testkit` or of the same test package,
  a reason that is not empty, and the comment directly above;
  this one takes any function or method the module declares,
  a reason of three words or more, and the comment on the line or above.
  A comment that names a helper of the kit or of its package,
  with three words or more, directly above, satisfies both.
  One parser for both is not built here:
  it changes RequestHelpers' rules, which merged first, and is left to a plan of its own.
- The plan lists a hand polling loop among what the guard finds.
  The guard has no rule for one:
  it finds a loop through a literal wait inside it
  (`time.Sleep`, `time.After`, a timer), and through nothing else.

## Left open

- Sites that stay although their row of the analyses names a change
  that none of the lower pull requests made,
  each with the comment that says why it stays:
  - `TestSendReturnsWithTheReplyApplied` (`internal/cubelan/client_test.go`):
    the hook's pause could be a `Gate` in `beforeApply`,
    which would make the check exact;
    today a stall of the runner only makes the test prove less.
  - `TestPortsKeep` (`internal/testkit/ports_test.go`):
    an Accept counter in the kit's `keptListener`
    would show that the accept goroutine is blocked.
  - `graceFromEachLoss` (`internal/proxy/proxy_test.go`):
    a clock option of the proxy would remove its pace.
  - `TestUpdatePostsOneAtATime` (`internal/server/update_api_test.go`):
    `Scale` on the helper's work would strengthen the overlap it checks.
  - `refused` (`internal/cubelan/fakecube/oneclient_test.go`):
    scaling its 300 ms read would be safe and would harden the "served" case.
- Two waits inside a script a Go test writes stay as they are,
  in `tools/app-emulator/scripts_test.go`, which the guard cannot see:
  the poll of 20 scans of 0.1 s in `TestSlotHoldHandsTheLocksToOneHolder`,
  which ends at once when the holder is found,
  and the trap's `read -r -t 20` in `TestSlotHoldOutlivesASignalToTheGroup`,
  which waits for the test's write in the fifo,
  a ceiling that only a test that never writes reaches.
  Both come with the 0.17 line's change to those tests, which keeps them,
  and their reason is given here, not as a fix there.
- The reasons in the comments are the analyses' own, reworded.
  Whether each is true, and each helper the closest one, is for the review:
  the guard reads only that the helper exists.
