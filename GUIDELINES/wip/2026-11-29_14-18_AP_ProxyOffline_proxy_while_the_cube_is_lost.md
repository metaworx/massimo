# AP ProxyOffline v1.0: Proxy while the Cube is lost

## TL;DR

The proxy stops handing out a Cube it no longer has:
a new client is refused while the Cube is not connected,
and the clients connected when the Cube is lost are closed after two minutes;
for 0.17, on `maint/0.17`.

- new client: waits for `Ready()`, the first greeting since the start →
  waits up to 15 s for `Connected()`, refused without it (D1)
- clients connected at a loss: the frozen snapshot, `l:` answered from it →
  closed once `Lost()` has lasted 2 min (D2)
- the client's state: no signal → `Client.Changed()`,
  closed at each change of `Connected` or `Lost`, a resumed hold's too (D4)
- discovery: unchanged, silent while the Cube is lost (D3);
  no new request, a proxy already marked (D5)
- docs/proxy.md, README.md, docs/api-v1.md; one `Fixed` fragment

### Blocks

1. Signal: the Cube client tells each change of its connection
2. Refusal: a new client needs a connected Cube
3. Grace: the clients connected at a loss are closed after two minutes

## Discussion

### What is decided

The owner, 2026-11-29, at the TL;DR gate: "PLAN++ as recommended".

- **D1-A.** A new client waits up to 15 s for `Connected()`,
  as at the start, and is refused without it (`proxy_refused`).
  The wait covers the server's own reconnects:
  the refresh every six hours, a follow-up after a write, a new address.
  Rejected: B, the snapshot as today.
- **D2-A.** The clients connected when the Cube is lost are closed once
  `Lost()` has lasted two minutes.
  `Lost()` stays false through the server's own reconnects and a reboot it sent,
  and a held connection that resumes within the two minutes keeps them:
  TCP retransmits at most two minutes apart.
  Rejected: B, 60 s; C, at once; D, kept as today.
- **D3-A.** Discovery stays silent while the Cube is lost,
  as since AP LostCube (2026-11-09).
  Rejected: B, answering again.
- **D4-A.** `cubelan.Client.Changed()`:
  a channel closed, and replaced, at each change of `Connected` or `Lost`.
  Rejected: B, the proxy polling both.
- **D5-A.** No new discovery request:
  a found proxy is `kind: proxy` already, "Massimo proxy" in the page,
  and with D3-A a proxy that answers has its Cube.
  Rejected: B, a Massimo-only UDP request; C, bytes after the `I` reply.
- **D6-A.** The fix is for 0.17:
  the plan's own commits and its pull request go onto `maint/0.17`,
  merged upward into `main` (AP MaintBranch, D5-A).
  Rejected: B, `main`.
- **D7-A.** CI runs the suites;
  locally `make ui`, `gofmt -l .`, `go vet` for linux, windows and darwin,
  `GUIDELINES/shared/tools/check` and `commit-msg.sh`
  (the owner's rule of 2026-11-28).
  Rejected: B, the brief's local `go test ./...`, `-race` and `make cross`.

### What stays as it is

- the proxy's answers to a client while the Cube is connected;
- a write of a client while the Cube is lost: it fails, as today;
- the refusal's form: the connection is accepted and closed without a greeting,
  as at the start;
- the discovery answer, its bytes and when it is given.

## Analysis

### The incident of 2026-11-07

v0.10.0-alpha.1, Cube firmware 1.1.3, found by the owner's hardware tests.
A first Raspberry Pi ran `serve` with the house Cube,
its proxy on a second address of its own.
Its Ethernet link flapped from 15:30 to 16:03,
its Cube session died at 16:02:29,
and the Cube ignored every new connection until about 16:42,
keeping the dead session.
At 16:39:51 a second `serve`, on a new Pi, connected to the first one's proxy,
which logged `proxy: client connected` and sent it a full greeting
from a snapshot last updated at 15:58:59.
To the new Pi it was a live Cube,
and its own reconnect logic never had a reason to run.

### The cause

`(*Proxy).serve` (`internal/proxy/proxy.go`) waits up to 15 s on
`Client.Ready()` and refuses the client without it.
`Ready()` is closed once, at the first greeting since the start,
and never opens again:
after it the proxy greets every client from the snapshot,
whatever the Cube does.
A client already connected is not told either,
and its `l:` is answered from the snapshot (`local`),
so a downstream `serve` polling through the proxy never misses a poll
and never takes its Cube for lost.
AP LostCube (2026-11-09) made discovery silent while the Cube is lost
and left the TCP side as it was (its D2);
docs/proxy.md says so: "A client already connected keeps its connection,
and one given the address still connects and reads the last state."

### The client's states

| State | `Connected()` | `Lost()` | New client (D1-A) | Connected clients (D2-A) |
|-------|---------------|----------|-------------------|--------------------------|
| before the first greeting | false | false | waits, refused after 15 s | none |
| connected, greeting complete | true | false | greeted | kept |
| the server's own reconnect, a reboot it sent | false | false | waits | kept |
| lost, connection held (`hold.go`) | false | true | waits, refused | closed after 2 min |
| lost, redialling | false | true | waits, refused | closed after 2 min |
| a held connection resumed | true | false | greeted | kept |

A resumed hold brings no greeting:
`resumeHold` sets `online` and clears `lost` on the same session.
The client's private `greeted` channel, closed at each greeting,
therefore misses it, and `Ready()` is the first greeting's only.
`Changed()` (D4-A) is closed wherever `online` or `lost` changes:
the greeting, the session's end, a loss reported by `Run`,
a hold's beginning and its resumption.

Waiting for `Connected()` rather than for `!Lost()` also keeps a new client
from being greeted while a greeting is under way:
`beginGreeting` starts the snapshot over,
and `online` is set only at its `L`.

### A closed client

The original software shows an exception when the server side closes
while it still reads (docs/portal-protocol.md);
D2-A accepts that for a Cube lost two minutes.
A downstream `serve` reads the close as the end of its connection,
reports its Cube lost once (`cube connection lost`),
falls silent in discovery itself, and redials;
the proxy refuses it until its own Cube is back,
then greets it from the fresh snapshot.
A close is no silent loss, so the downstream client holds nothing.

## Implementation Plan

Branch `claude/proxy-offline` off `origin/maint/0.17`;
one pull request for the three blocks, against `maint/0.17`.

### Block 1: Signal

- **Goal:** the Cube client tells each change of `Connected` and `Lost`
  without polling (D4-A).
- **Changes:**
  1. `internal/cubelan/client.go`:
     a field `changed chan struct{}` under a mutex of its own,
     made in `New`;
     `Changed() <-chan struct{}` returns the current one;
     `setOnline(bool)` and `setLost(bool)` store the value
     and, where it changed, close the channel and put a new one in its place.
     Every store of `online` and `lost` goes through them:
     the greeting, the session's deferred end, `Run`'s loss.
     The order the comments state is kept:
     the warning first, then `Lost`, then the event.
  2. `internal/cubelan/hold.go`: `beginHold` and `resumeHold` the same.
  3. The comment of `Changed` says how to use it:
     take the channel, read the state, then wait on the channel,
     so that a change between the read and the wait is not missed.
- **Tests** (`internal/cubelan`, the fake Cube):
  the channel closes at the first greeting,
  at a loss (`Pause`), at the greeting after it (`Resume`),
  at a hold's beginning and its resumption (`SetSilent`),
  and twice through a `Reconnect`, `Lost()` false throughout;
  a channel taken after a change stays open while nothing changes.
- **Docs:** none; the method's comment.
- **Changelog:** none, nothing a user sees changes;
  said in the commit's `Key changes`.
  Should the check ask for one, the fragment of Block 2 begins here.
- **Verification:** `make ui`, `gofmt -l .`, `go vet` ×3,
  `GUIDELINES/shared/tools/check`; CI runs the tests.

### Block 2: Refusal

- **Goal:** a new client is greeted only while the Cube is connected (D1-A).
- **Changes:**
  1. `internal/proxy/proxy.go`, `serve`:
     the wait on `Ready()` becomes a wait for `Connected()`
     through `Changed()`, at most `Options.ConnectWait`
     (0 is 15 s; the tests set less);
     without it the client is refused as now,
     `proxy_refused` with `why` `cube not connected`.
  2. The package's and `serve`'s comments say that the greeting is the
     connected Cube's.
- **Tests** (`internal/proxy`):
  a Cube paused after the first greeting:
  a new client gets no `H` and its connection ends,
  `proxy_refused` noted; the Cube resumed: a new client gets a fresh greeting;
  a client that connects before the first greeting is greeted once it comes,
  within the wait.
- **Docs:**
  docs/proxy.md, "What a client gets" and "Discovery":
  a client is greeted while the server has the Cube,
  waits up to 15 s otherwise, and is refused;
  README.md, where `serve` loses the Cube: the proxy refuses new clients too.
- **Changelog:** `CHANGELOG.d/Fixed/claude-proxy-offline.md`.
- **Verification:** as for Block 1.

### Block 3: Grace

- **Goal:** the clients connected when the Cube is lost are closed once it has
  been lost two minutes (D2-A).
- **Changes:**
  1. `internal/proxy/proxy.go`:
     `ServeTCP` starts a watch of `Changed()`:
     at `Lost()` it arms a timer of `Options.LostGrace`
     (0 is 2 min; the tests set less),
     at `!Lost()` it stops it,
     and when it fires it closes every client connection;
     an Info line says how many.
  2. A closed client's `proxy_disconnected` carries `why` `cube_lost`.
- **Tests** (`internal/proxy`):
  a client connected, the Cube paused: its connection ends after the grace,
  not before, with `proxy_disconnected` and `why` `cube_lost`;
  a client through a `Reconnect` of the server's: kept, its `l:` answered;
  a hold that resumes within the grace (`SetSilent` on and off):
  the client kept.
- **Docs:**
  docs/proxy.md, "Discovery": a client connected is closed once the Cube
  has been lost two minutes, the original software's exception with it;
  README.md, the same line as Block 2;
  docs/api-v1.md, the proxy's events: `proxy_disconnected` with `why`.
- **Changelog:** the same fragment, amended.
- **Verification:** as for Block 1;
  then the merge of `origin/maint/0.17`, the push and the pull request.

## Proposed commit message

The plan: `chore(aps): +ProxyOffline v1.0`

Block 1:

```
feat(cubelan): The Cube client tells each change of its connection

AP ProxyOffline v1.0, Block 1 (D4-A): Client.Changed returns a channel that is closed, and replaced, whenever Connected or Lost changes: at a greeting, at a connection's end, at a loss, and at a held connection's beginning and resumption, which brings no greeting and which the Ready channel and the greetings' own channel therefore never told. The proxy waits on it in the next two blocks.

Key changes:
- internal/cubelan/client.go, hold.go: Changed, and setOnline and setLost through which every store of the two goes
- Tests: the channel at each change, through a reconnect of the server's own and a hold
- No CHANGELOG bullet: nothing a user sees changes; Block 2's fragment tells the fix

Assisted-by: claude-code:claude-opus-5-5
```

Block 2:

```
fix(proxy): A new client is refused while the Cube is not connected

AP ProxyOffline v1.0, Block 2 (D1-A): the proxy greeted a new client once the server had greeted the Cube once since the start, and from then on from the snapshot whatever the Cube did, so another serve found a Cube lost forty minutes before and never reconnected. A new client now waits up to 15 s for the Cube's connection, which covers the server's own reconnects, and is refused without it, as at the start.

Key changes:
- internal/proxy/proxy.go: serve waits for Connected through Changed, at most ConnectWait
- Tests: a client refused while the Cube is lost, greeted afresh once it is back, and greeted when the first greeting comes within the wait
- Docs: docs/proxy.md, README.md; a Fixed fragment

Assisted-by: claude-code:claude-opus-5-5
```

Block 3:

```
fix(proxy): Clients are closed once the Cube has been lost two minutes

AP ProxyOffline v1.0, Block 3 (D2-A): a client connected when the Cube was lost kept reading the snapshot, its l: answered from it, so a serve polling through the proxy never took its Cube for lost. The proxy now closes its clients once the Cube has been lost two minutes; the server's own reconnects are no loss, and a held connection that resumes within the two minutes keeps them.

Key changes:
- internal/proxy/proxy.go: ServeTCP watches Changed and closes every client at the end of LostGrace; their proxy_disconnected carries why cube_lost
- Tests: the close after the grace and not before, a client kept through a reconnect and through a resumed hold
- Docs: docs/proxy.md, README.md, docs/api-v1.md; the Fixed fragment amended

Assisted-by: claude-code:claude-opus-5-5
```

## Change History

- v1.0 (2026-11-29): first revision, from the owner's "PLAN++ as recommended"
  at the TL;DR gate; D1-A to D7-A taken.
