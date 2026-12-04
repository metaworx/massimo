# NOTE ChangeRaces v1.2: how block 5 went

How Block 5, Write errors and shared setups, went under `PLAN++`
(D6-B, D7-A, D8-A, D9-A, D10-A), on #541's branch,
what differs from the plan, what is left open, and what verified it.

## What it made

As the plan's Block 5 has it:

- `write` answers `ErrNotConnected`, the cause kept beside it,
  for every error of the connection's write but its own deadline;
  Block 4's case of a closed connection is one of them;
- `internal/testkit`: `QuickReplyTimeout` (50 ms) and `QuickPollInterval`
  (100 ms), used where the tests wrote the reply timeout out,
  and the poll beside them; two tests with a value of their own keep it;
- `lateGreeting` holds either the first connection's greeting or the one after a
  loss, and `TestAGreetingAsTheSessionEndsAfterALossLeavesItLost` uses it,
  with no assertion weaker; its reply timeout takes the scale;
- tests of a write failing with a reset, a broken pipe and the kernel's timeout,
  and of one meeting its deadline;
- docs/testing.md names the values and the setup's scale;
- the `Fixed` fragment says "as a connection ends or breaks".

## What differs from the plan

- Nothing in what the block made.
  A sub-agent of the session's model built it.

## What it left open

As the builder listed them, and one verified by the coordinating session.

- **Routes outside `commandError`** still answer a broken write without a code:
  the metadata write (`writeMetadata`) and pairing's start and stop answer
  502 with the error's text, older than this plan;
  D6-B's `cube_not_connected` holds for the routes through `commandError`.
- **The scaled setup** helps only where the scale is above 1
  (`make race` 2, armv6 4);
  a plain `go test`, the Windows job's included, runs it at 50 ms.
- **Other tests with live connections** keep an unscaled 50 ms:
  `TestOneMissedPollKeepsTheConnection`, and `TestAHeldConnectionResumes`
  for its Send after the resumption; neither seen to fail.
- **A failed write does not end the connection:**
  a Send may answer `ErrNotConnected` while `Connected()` is still true,
  until the reader or the polls end the session.
- **A write that meets its deadline** may leave a partial line on a connection
  that stays in use, older, and kept by D6-B.
- **"Every error but the deadline"** includes momentary ones, such as `ENOBUFS`,
  where the connection may live on.
- **A closed connection's error** now carries the local and the Cube's addresses
  in the API's error text and the log, as a reset's did already.

## What verified it

- `gofmt -l .` and `go vet ./...` for linux, windows and darwin exit 0.
- `GUIDELINES/shared/tools/check` over the branch: 12 checks, all well;
  `commit-msg.sh`, `changelog.sh check` and `reflow.sh --check` clean.
- The Go suite, `make race` and the cross builds are left to CI.
