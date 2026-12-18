# NOTE UnscaledWaits v1.0: Block 4 deviations

Where the guard of Block 4 reads less or more than the plan says,
what the plan's lines below leave to stay,
and what stays open.

## Where the guard differs from the plan

- A `testkit.Within` whose result is dropped is not read.
  The plan lists it among what the guard finds.
  It is left out: the lines after a `Within` check what it waited for,
  so its timeout fails the test, with a message of its own,
  and a test that drops the result and checks nothing after it is for the review.
  "Still written by hand" in `docs/testing.md` names it among what the guard cannot check.
- An elapsed-time guard is read where its subject is `time.Since(start)`
  of a plain variable, or a variable the function assigns from
  `time.Since(start)` or `time.Now().Sub(start)` (`took := time.Since(start)`,
  then `took > d`, also `if took := …; took > d`).
  The plan says `time.Since(x)`;
  `time.Since(row.At)`, the age of a time the product set, is no wait,
  and a rule that flagged it would ask for a comment that is not true.
  An elapsed time that a function returns (`took := s.stop(t)`)
  and `time.Now().Sub(start)` compared at once are not read.
- The guard follows the scale further than the plan,
  and stricter:
  through a variable or a constant of the package
  and through a function of another package (`testkit.LiveReplyTimeout()`),
  but a name passes only where every value it takes is scaled
  (a literal assigned in a closure, a parameter, a range variable fail it),
  and a function only where every return is.
  The plan follows a variable of the same function only.
- The plan's `Gate for a hook that can hold` names a type.
  The comments name its method, `Gate.Pass`, which the product's hook calls;
  a comment may name a method (`Gate.Pass`, `Watch.Never`, `Watch.Await`)
  or a function (`Scale`), as the module declares it.
- The guard also reads `time.NewTimer`, `time.NewTicker`, `time.Tick`,
  `context.WithTimeoutCause` and `WithDeadlineCause`,
  and reads a package under the alias a file gives it.
  The plan names none of them; no test file uses any of them today.
- `internal/install/windows_exit_test.go`,
  the `time.After` of the child's ceiling,
  takes the comment instead of a rule for it:
  the parent scales the ceiling and tells the child through `MASSIMO_TEST_CHILD_MS`,
  which a parse of the child's file cannot see.

## What the guard cannot see

- It parses `_test.go` files and finds the call forms of "Still written by hand" only,
  so it does not see an option field (`ReplyTimeout:`, `Timeout:`),
  a dial's timeout (`net.DialTimeout`),
  a duration passed through a function's parameter,
  a scale applied elsewhere,
  or a sleep inside a script a Go test writes.
  A hand polling loop is found as the `time.Sleep` or `time.After` inside it.
- It reads a name as scaled where the scale is in it:
  `min(testkit.Scale(d), 10*time.Millisecond)`,
  a field of a struct that has one scaled field,
  and a name assigned in another way (through a pointer,
  or a package variable that a function sets) are not solved.
- It does not see a method value (`sleep := time.Sleep`),
  and a comment's helper may be any function or method of the module:
  a bare name such as `String` passes.
- Two waits inside a script a Go test writes stay as they are,
  in `tools/app-emulator/scripts_test.go`:
  the poll of 20 scans of 0.1 s in `TestSlotHoldHandsTheLocksToOneHolder`,
  which ends at once when the holder is found,
  and the trap's `read -r -t 20` in `TestSlotHoldOutlivesASignalToTheGroup`,
  which waits for the test's write in the fifo,
  a ceiling that only a test that never writes reaches.
  Both come with the 0.17 line's change to those tests, which keeps them,
  and their reason is given here, not as a fix there.

## Left open

- The maint-only gaps are left alone, as the plan says:
  16 lines in 9 files on `maint/0.17` and 5 lines on `maint/0.18`.
  They come with the merge of a line below into the next one,
  where `TestUnscaledWaits` fails on a wait that has no comment,
  and the merge adds it.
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
  - `TestALostCubeIsSearchedForWhileLost` (`internal/server/discovery_test.go`):
    its 600 ms are about three retries,
    a risk on a starved runner that a hook in the product would remove.
  - `TestUpdatePostsOneAtATime` (`internal/server/update_api_test.go`):
    `Scale` on the helper's work would strengthen the overlap it checks.
  - `refused` (`internal/cubelan/fakecube/oneclient_test.go`):
    scaling its 300 ms read would be safe and would harden the "served" case.
- The reasons in the comments are the analyses' own, reworded.
  Whether each is true, and each helper the closest one, is for the review:
  the guard reads only that the helper exists.
