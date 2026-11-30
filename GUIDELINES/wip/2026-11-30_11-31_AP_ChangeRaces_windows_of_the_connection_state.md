# AP ChangeRaces v1.0: Windows of the connection state

## TL;DR

Three short windows around the Cube client's connection state, where something
happens too early, are closed;
for 0.17, on `maint/0.17`.

- proxy's watch: a greeting and a new loss between two reads →
  the first grace runs on, clients closed early → the grace counts from each loss,
  `Client.LostSince()` (D1)
- `Reconnect` at a greeting: between `setOnline(true)` and the channel swap →
  returns at this greeting, not its own → both under `c.mu` (D2)
- session's end: `Connected` false before the close →
  a greeting's `L` read in between sets it true after the end →
  the end waits for the reader first (D3)
- each window held open by a test hook: the test fails on the old code
- Block 1 leaves ProxyOffline's bullet as it is; Blocks 2 and 3, one `Fixed` fragment

### Blocks

1. Watch: the grace counts from each loss
2. Reconnect: a Reconnect at a greeting waits for the next one
3. Session end: no greeting after a connection's end

## Discussion

### What is decided

The owner, 2026-11-29, after AP ProxyOffline retired with two of these windows
named in its NOTE and in its retirement:
"fix: a greeting and a new loss landing between two reads of the proxy's watch;
a Reconnect called at the very moment of a greeting. PLAN";
then, 2026-11-30, at the TL;DR gate: "PLAN++ as recommended".

- **D1-A.** `cubelan.Client.LostSince()`: the time of the current loss,
  zero while the Cube is not lost, stored with `Lost` under `changeMu`.
  The proxy's watch arms the grace for `LostSince()` plus `LostGrace`,
  and arms it again whenever `LostSince()` changes;
  the grace then also counts from the loss itself, not from the watch's wake.
  Rejected: B, a count of losses, the grace still counted from the wake.
- **D2-A.** The greeting stores `Connected` and `Lost` and swaps the `greeted`
  channel under `c.mu`,
  so that a `Reconnect` that has seen `Connected`, or woke at `Changed`,
  takes the next greeting's channel.
  The lock order is `c.mu`, then `changeMu`; nothing takes them the other way.
  Rejected: B, the swap before the store, which lets a `Reconnect` return
  while `Connected` is still false.
- **D3-A.** The window at the session's end, found reading for D2, is closed here:
  the end closes the connection and waits for the reader to finish
  before it stores `Connected` false.
  Rejected: B, ANALYSIS LeftOpen.
- **D4-A.** On `maint/0.17`: Block 1's window came with 0.17's proxy fix
  (AP ProxyOffline, #519).
  Rejected: B, `main`.
- **Verification:** CI runs the suites (the owner's rule of 2026-11-28);
  locally `make ui`, `gofmt -l .`, `go vet` for linux, windows and darwin,
  `GUIDELINES/shared/tools/check` and `commit-msg.sh`.

### What stays as it is

- `Changed()`, `Connected()`, `Lost()` and `Ready()` as they are documented;
- the orderings the client's comments state:
  the warning first, then `Lost`, then the event;
  the line before the event;
- the proxy's `ConnectWait` and `LostGrace` and their defaults.

## Analysis

### For Block 1: the watch

`watchLost` (`internal/proxy/proxy.go`) takes `Changed()`, reads `Lost()`,
arms the grace at a change from not lost to lost and stops it at the change back.
It reads the level, not each change:
a greeting (`Lost` false) and a new loss (`Lost` true)
both reported before it reads again look to it like no change.
The grace armed for the first loss then runs on,
and the clients greeted in between are closed less than `LostGrace`
after the second loss.
A held connection that resumes and is lost again gives the same.

`LostSince()` names each loss by its time:
a new loss has a new time, which the watch compares with the one it armed for.
It is set where `setLost(true)` changes the value and cleared where `setLost(false)` does,
under `changeMu`, so that a reader of `Changed()` sees both together.

### For Block 2: a Reconnect at a greeting

At a greeting's `L` the reader goroutine of `session` (`internal/cubelan/client.go`)
calls `setOnline(true)` and `setLost(false)`,
then takes `c.mu`, closes `c.greeted` and puts a new channel in its place.
`reconnect` takes `c.mu`, reads `c.conn` and `c.greeted`, closes the connection
and waits on the channel it read.
A `Reconnect` called between the store and the swap,
by a caller that saw `Connected()` true or woke at `Changed()`,
reads the old channel, which the swap closes a moment later:
it returns at this greeting, while the connection it closed is being dialled again.
The queue's refresh (`engine.Command.Reconnect`) then reports a refresh
that has not happened yet,
and the next command or read finds the client between connections.
Holding `c.mu` from the store to the swap leaves no such moment:
the `Reconnect` waits for the lock and reads the new channel.

### For Block 3: the session's end

`session` defers `conn.Close()` first and the end of the session second,
so the end (`setOnline(false)`, `endHold`, the pending reply closed) runs first
and the connection is closed after it.
The reader goroutine reads on meanwhile:
an `L` it reads then, the greeting of a session that ends before its greeting
(two polls unanswered, the context's end), sets `Connected` true after the end.
`Connected` then stays true while `Run` dials again,
with `Lost` true beside it after `Run`'s loss,
and the proxy's `waitConnected` greets new clients from a Cube that is gone.
Closing the connection first and waiting for the reader to end
before `setOnline(false)` makes the end the last word.
The reader must not block on anything the end releases:
it delivers a reply to the pending command into a buffered channel
(`handle`), which the block checks.

## Implementation Plan

Branch `claude/change-races` off `origin/maint/0.17`;
one pull request for the three blocks, against `maint/0.17`.

### Block 1: Watch

- **Goal:** the proxy closes its clients `LostGrace` after the latest loss,
  however the losses and greetings fall between the watch's reads (D1-A).
- **Changes:**
  1. `internal/cubelan/client.go`:
     a field `lostSince time.Time` under `changeMu`,
     set where `setLost(true)` changes `lost`, cleared where `setLost(false)` does;
     `LostSince() time.Time`, its comment saying it is zero while not lost
     and new at each loss.
  2. `internal/proxy/proxy.go`, `watchLost`:
     the grace armed for `LostSince()` plus `LostGrace`,
     armed again where `LostSince()` differs from the time it was armed for,
     stopped where it is zero;
     when it runs out, the clients are closed only where `LostSince()`
     is still the time it was armed for;
     nothing armed again for a loss whose clients it closed.
- **Tests:**
  `internal/cubelan`: `LostSince()` zero before the first loss,
  set at a loss (`Pause`) and at a hold's beginning (`SetSilent`),
  zero again at the greeting and at the resumption, and new at the next loss;
  `internal/proxy`: a test hook in `watchLost` before it reads the state,
  held while the Cube comes back and is lost again,
  and the client greeted in between closed not before `LostGrace` after the second
  loss; the test fails on the old code.
- **Docs:** none; the comments.
- **Changelog:** none, ProxyOffline's bullet (`CHANGELOG.d/Fixed/claude-proxy-offline.md`)
  is accurate as it stands, the fix not yet released; said in the commit.
- **Verification:** `make ui`, `gofmt -l .`, `go vet` ×3,
  `GUIDELINES/shared/tools/check`; CI runs the tests.

### Block 2: Reconnect

- **Goal:** a `Reconnect` called at any moment of a greeting waits for the greeting
  of its own connection (D2-A).
- **Changes:**
  `internal/cubelan/client.go`, the greeting in `session`'s reader:
  `c.mu` taken before `setOnline(true)` and released after the swap of `c.greeted`;
  the comment says why, and the lock order, `c.mu` then `changeMu`.
- **Tests:** `internal/cubelan`:
  a `Reconnect` started at the moment `Connected` turns true
  (an in-package test hook at the greeting)
  returns only after the fake has counted the second connection and its greeting;
  the test fails on the old code.
- **Docs:** none; the comments.
- **Changelog:** `CHANGELOG.d/Fixed/claude-change-races.md`.
- **Verification:** as for Block 1.

### Block 3: Session end

- **Goal:** nothing read on a connection after its session's end makes the client
  look connected (D3-A).
- **Changes:**
  `internal/cubelan/client.go`, `session`:
  the reader goroutine closes a channel of its own when it returns;
  the session's end closes the connection, waits for that channel,
  and only then calls `setOnline(false)`, `endHold` and the rest;
  the reader's delivery of a reply checked not to block on what the end releases.
- **Tests:** `internal/cubelan`:
  a session that ends before its greeting while the greeting's `L` is read
  (an in-package test hook at the greeting, held until the connection is closed):
  `Connected()` is false after the end and stays false while the client dials again;
  the test fails on the old code.
- **Docs:** none; the comments.
- **Changelog:** the same fragment, amended.
- **Verification:** as for Block 1;
  then the merge of `origin/maint/0.17`, the push and the pull request.

## Proposed commit message

The plan: `chore(aps): +ChangeRaces v1.0`

Block 1:

```
fix(proxy): The grace before the clients are closed counts from each loss

AP ChangeRaces v1.0, Block 1 (D1-A): the proxy's watch arms the grace for the time of the latest loss, Client.LostSince, so that a greeting and a new loss between two of its reads no longer leave the first loss's grace running.

Key changes:
- internal/cubelan/client.go: LostSince, set and cleared with Lost under changeMu
- internal/proxy/proxy.go: watchLost arms the grace for LostSince plus LostGrace, again at each new loss
- Tests: LostSince at each loss, greeting, hold and resumption; the watch held between two reads while the Cube comes back and is lost again
- No CHANGELOG bullet: the proxy's fix is not released yet, and its bullet stays accurate

A client greeted between the two losses was closed less than LostGrace after the second one; the grace also counted from the watch's wake, not from the loss.

Assisted-by: claude-code:claude-opus-5-5
```

Block 2:

```
fix(cubelan): A Reconnect at the moment of a greeting waits for its own greeting

AP ChangeRaces v1.0, Block 2 (D2-A): the greeting stores Connected and swaps the channel a Reconnect waits on under one lock, so that a Reconnect called as Connected turns true no longer returns at that greeting.

Key changes:
- internal/cubelan/client.go: the greeting holds c.mu from setOnline to the swap of greeted
- Tests: a Reconnect started as Connected turns true returns after the second connection's greeting
- CHANGELOG.d/Fixed/claude-change-races.md

Such a Reconnect read the old channel and returned while the connection it had closed was being dialled again, so the queue's refresh reported a refresh that had not happened yet.

Assisted-by: claude-code:claude-opus-5-5
```

Block 3:

```
fix(cubelan): Nothing read after a connection's end makes the client look connected

AP ChangeRaces v1.0, Block 3 (D3-A): a session's end closes the connection and waits for its reader before it stores Connected false, so that a greeting read in between no longer leaves Connected true while the client dials again.

Key changes:
- internal/cubelan/client.go: the reader closes a channel at its end; the session's end closes the connection and waits for it
- Tests: a session ending as its greeting is read leaves Connected false
- CHANGELOG.d/Fixed/claude-change-races.md amended

The proxy greeted new clients in that state, from a Cube the server had lost.

Assisted-by: claude-code:claude-opus-5-5
```

## Change History

- v1.0 (2026-11-30): first revision, from the owner's "fix: … PLAN" of 2026-11-29
  on the two windows AP ProxyOffline's NOTE named,
  and "PLAN++ as recommended" at the TL;DR gate; D1-A to D4-A taken.
