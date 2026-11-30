# NOTE ChangeRaces v1.0: how the run went

How Blocks 1 to 3 went under `PLAN++` (D1-A to D4-A),
what differs from the plan, what it left open, and what verified it.

## What it made

As the plan's blocks have it:

- **Block 1, Watch:** `cubelan.Client.LostSince()`,
  set and cleared with `Lost` under `changeMu`;
  `watchLost` arms the grace for `LostSince()` plus `LostGrace`,
  again at each new loss, and closes the clients only where the loss
  it was armed for still holds.
- **Block 2, Reconnect:** the greeting stores `Connected` and `Lost` and swaps
  the `greeted` channel in one section of `c.mu`;
  the lock order is `c.mu`, then `changeMu`, and nothing takes them the other way.
- **Block 3, Session end:** the end closes the connection, waits for its reader,
  and only then stores `Connected` false;
  the reader can block on nothing the end releases after the wait.
- One fragment, `CHANGELOG.d/Fixed/claude-change-races.md`, from Block 2;
  Block 1 left ProxyOffline's bullet as it stands, that fix not yet released.
- Each window has a test that holds it open, and each test fails on the old code
  every time, as the builder reasoned it; none was run locally.

## What differs from the plan

- **A fourth window, fixed in Block 3.**
  After an earlier loss, a greeting completed while the session ended cleared
  `Lost`, and `Run`, told of no greeting, reported no loss after it:
  the Cube looked not lost while the client dialled again,
  the proxy answered discovery and stopped its grace.
  The session's end now reports such a greeting (`end.greeted`),
  and `Run` reports the loss after it, with a new `LostSince()`;
  a test of its own.
  The plan's Analysis for Block 3, "with `Lost` true beside it after `Run`'s loss",
  held only for a session with no earlier loss.
- **Each loss a time of its own.**
  A clock that has not moved since the last loss gives the new one a nanosecond
  more (`lastLoss`), since Windows' clock is coarse.
- **Block 1's proxy test has two parts:**
  the first grace running out while the watch is held, and before it is held;
  the second fails on the old code every time,
  the first only where the watch's read of the first loss came before the greeting.
- **Block 3's test hook** is the existing `beforeApply`, which already sits between
  the greeting's `L` and the greeting's section; no new hook.
  Its session ends on two missed polls, so the client dials again, as the plan has it.
- **The scratch directory.**
  The builder removed `GUIDELINES/temp/change-races/`, holding the run's scripts
  and messages, in Block 1, not knowing they were there;
  they were made again from the plan.

## What it left open

- **A Send's error at a session's end.**
  Between the end's close and its section of `c.mu`, a few microseconds,
  a Send's write fails with the closed connection's error
  instead of `ErrNotConnected`,
  so the API answers a plain failure instead of `cube_not_connected`;
  the same is so already after a Reconnect's or a reboot's close.
  `write` could map `net.ErrClosed` to `ErrNotConnected`.
- **A Reconnect during a session's end.**
  A Reconnect called before the late greeting's section,
  while `c.conn` is still set, reads the current channel,
  which the late greeting closes:
  it returns at the greeting of a connection already closed,
  and the next command finds the client between connections.
  The window is a few microseconds within an already rare case.

## What verified it

- `make ui`, `gofmt -l .` and `go vet ./...` for linux, windows and darwin exit 0
  over the branch.
- `GUIDELINES/shared/tools/check` over the branch: 12 checks, all well;
  `commit-msg.sh`, `changelog.sh check --staged` clean for each commit.
- The Go suite, `make race` and the cross builds are left to CI.
