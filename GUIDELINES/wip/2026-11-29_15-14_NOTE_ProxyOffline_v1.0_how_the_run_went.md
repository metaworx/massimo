# NOTE ProxyOffline v1.0: how the run went

How Blocks 1 to 3 went under `PLAN++` (D1-A to D7-A),
what differs from the plan, and what verified them.

## What it made

As the plan's blocks have it:

- **Block 1, Signal:** `cubelan.Client.Changed()`;
  every store of `online` and `lost` goes through `setOnline` and `setLost`,
  which close the channel and replace it where the value changes,
  the store and the close under one mutex of their own,
  so that a channel taken after a read closes only at a change the read did not see.
- **Block 2, Refusal:** `serve` waits for `Connected()` through `Changed()`,
  `Options.ConnectWait` at most (15 s), and refuses the client as before without it;
  the proxy no longer calls `Ready()`.
- **Block 3, Grace:** `ServeTCP` runs `watchLost`,
  which arms `Options.LostGrace` (2 min) at the change to `Lost()`,
  stops it at the change back, reads `Lost()` again when it runs out,
  and closes the greeted clients, each `proxy_disconnected` with `why` `cube_lost`
  and one Info line, `proxy: cube lost, closing clients`.
- Docs: docs/proxy.md ("Clients find the proxy by themselves",
  "What a client gets", "Discovery"), README.md (the loss line),
  docs/api-v1.md (the proxy's events);
  one fragment, `CHANGELOG.d/Fixed/claude-proxy-offline.md`.

## What differs from the plan

- **A reboot the server sent.**
  The plan's state table has a new client wait through one.
  A Cube's restart takes 43 to 61 s on hardware, longer than the 15 s wait,
  so a client that comes then is refused, as D1-A has it;
  the clients connected keep their connection, `Lost()` staying false.
- **The massimo commands through the proxy.**
  While the server is not connected to its Cube,
  `status`, `backup` and `restore` through the proxy now end after 30 s with
  `no greeting from <address> within 30 s`,
  where they read the last state;
  docs/proxy.md says so, written with Block 3's docs.
- **The original software's exception.**
  The plan cites docs/portal-protocol.md for it,
  which is docs/cube-protocol.md since 2026-11-13, and neither says it;
  the source is the proxy's comment on `q:`.
  docs/proxy.md now states it without a reference.
- **Two choices beyond the plan:**
  the Info line is written only where clients were closed,
  and the watch ends when `ServeTCP` returns, so that a retried `ServeTCP`
  never runs two.
- **Block 1 without a fragment:**
  nothing a user sees changes, as its message says;
  `changelog.sh check --staged` accepts it, and the fragment begins with Block 2.
- **The proxy tests' Cube client** has a backoff of 10 ms (`setupWith`),
  so that it connects again soon after a paused fake resumes.
- **A limit left as it is:**
  a greeting and a new loss both reported between two reads of the watch
  leave the first grace running,
  so the clients are closed less than a full grace after the second loss.

## What verified it

- Every test that dials a proxy was read for a Cube that is not connected
  (internal/server, internal/serve, internal/proxy, cmd/massimo,
  the UI, LAN and emulator suites):
  none dials while its Cube is away beyond the wait;
  the follow-up test that dials right after the budget's reconnect now waits for
  its greeting.
- `make ui`, `gofmt -l .` and `go vet ./...` for linux, windows and darwin exit 0
  over the branch with `maint/0.17` merged.
- `GUIDELINES/shared/tools/check` over the branch: 12 checks, all well;
  `commit-msg.sh`, `changelog.sh check --staged` and `reflow.sh --check` clean.
- The Go suite, `make race` and the cross builds are left to CI (D7-A).
