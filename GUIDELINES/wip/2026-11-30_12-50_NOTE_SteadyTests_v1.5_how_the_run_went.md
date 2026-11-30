# NOTE SteadyTests v1.5: how the run went

The owner's "all A" of 2026-11-30 on v1.5's TL;DR gate, as its `PLAN++`,
with AP ServerLimits' flaky tests added.

## What was built

- **#532**
  (Block 29, into `maint/0.17`):
  the queue clears a command from flight before it sends the result,
  so that whoever holds the result never finds it pending;
  `dueNow`'s failure lists the room's unconfirmed lines.
- **#533**
  (Blocks 28, 30, 31 and 32, against `main`):
  - the kit's scale follows the host's load where `MASSIMO_TEST_SCALE` is
    not set, capped at 8, and a wait's failure names its scale;
  - `testkit.Gate`, a hold the test lets go,
    with the rig's `holdQueue` and `queueHeld`;
  - the four tests that failed under load, each fixed in the test:
    the store's log rows read once written (`storekit.Events`),
    a reconnect after a drop waited for past a poll (`regreeted`),
    planted lives of an hour, a stream's keep-alive asked by the test;
  - the parts' clock held while a test counts (`held_timers`' `minute`
    and `window`),
    and a held route let go and its answer waited for (`released`).

## Where the run went otherwise than the plan

- **The investigation came first:**
  both confirmation flakes were reproduced under load and their causes shown by
  plants before v1.5 was written; Block 22's follow-up change played no part.
- **Block 30's sweep** found a second test acting within a fixed hold,
  `internal/cubeio`'s `TestTimedOutPairingIsWithdrawn`, so the hold became a
  kit helper (`testkit.Gate`) rather than the rig's alone.
- **Block 31's four causes** were all in the tests;
  `TestUserRefusalCodes`' fix is local, the only test of its kind.
- **Blocks 31 and 32 added test hooks to shipped code** (`streamNudge` in
  `server.go`, the parts' clock in `ui/src`), each with its fragment.
- **Block 32's first cause** was not the minute tick, as reported,
  but the open window's warning and alert times;
  its second, a late answer or a late send, could not be told apart:
  `released` covers the answer, `UI_TEST_SCALE` alone the send.
- **v1.5's plan commit** went out with a line too long for the line-break check,
  fixed by the next commit; the full check now runs before a plan push.
- **Local runs** were the plant proofs and what compiles or lints;
  CI ran the suites.

## Found outside the plan

- CI's "Vet and test" runs without `MASSIMO_TEST_SCALE`,
  so Block 28's load rule applies there too.
- `UI_TEST_SCALE` does not follow the host's load, unlike the Go kit and the
  emulator's boot.
- `ready(t, c)` is copied in four packages (backup, proxy, cubeio, cubelan).
- `config.ini` lists `internal/testkit` as shipped, while the kit's commits
  carry no fragment.
- The Cube client ignores the connection's end while a poll waits for its reply,
  so a close or a `Reconnect` redials only after the 10 s timeout.
- `internal/cubelan`'s `hold_test.go:60` checks `HeldUntil()` within 10 s of
  the real clock.
- Late tickets (a minute's `TicketLifetime`) are redeemed expecting a 401;
  a run past the minute would pass for the wrong reason.
- The fake Cube's open window warns and alerts 5 and 10 minutes after the set
  starts, inside whichever test runs then.
- `test_admin_updates.py`:
  `switch_saved_at_once`'s continue branch is never taken,
  and `open_main_menu` is imported unused.
- `test_sign_out_late.py` and `test_stream.py` keep local `let_go` copies.
