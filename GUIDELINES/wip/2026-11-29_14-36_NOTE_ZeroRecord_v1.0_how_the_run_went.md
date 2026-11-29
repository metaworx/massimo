# NOTE ZeroRecord v1.0: how the run went

The owner's `PLAN++ as recommended` of 2026-11-29 ran Blocks 1 to 4
on `claude/zero-record`, from `origin/maint/0.17` (D3-A);
nothing pushed.

## Where it went differently

- **The wall thermostats of the Cube at .25.**
  The plan's Analysis says no real wall thermostat is paired with it,
  read from the proxy's greeting, whose nine are virtual.
  That is wrong: the proxy leaves out a real wall thermostat that a
  virtual one stands in for (`Proxy.clientHidden`).
  The Cube's newest backup in breno's store (2026-11-23) holds six,
  207 bytes each, length byte 0xce, one of them ending in `07 18 30`
  as the record at 000000 does.
  So the record has the shape of that Cube's own wall thermostats'
  records; Block 4 says so in `docs/cube-protocol.md`.
- **Block 1:** `TestConfigZeroRecord` went into
  `internal/protocol/cube/zero_test.go`, beside the package's other tests
  of 000000, not `cube_test.go`.
  The fixture keeps the Cube's CRLF, `-text` in `.gitattributes`
  as the recorded greeting is; the commit says so.
- **Block 3:** the entry's warning, and the forgetting, come at a
  greeting's end only (the L line read and the greeting over),
  where the warning came at a greeting's L line before,
  read or not.
- **Block 4** also rewrote Block 3's sentence on the debug lines:
  "a re-read's (`refresh_interval`) among them",
  where it named breno's 30 minutes.

## Verification

- `make ui`, `gofmt -l .` (none), `go vet ./...` for linux, windows and
  darwin (0), `commit-msg.sh` on each commit (0 errors),
  `changelog.sh check` (well-formed),
  `GUIDELINES/shared/tools/check --commit-range origin/maint/0.17..HEAD`:
  12 checks, all well.
- No test ran here, by the owner's rule of 2026-11-28:
  `TestConfigZeroRecord`, `TestZeroEntryIsKeptAndNoDevice`,
  `TestClientWarnsOfZeroEntry` and `TestClientWarnsOfZeroEntryOnce`
  run first in CI, at the pull request.
- The capture: through the proxy at .35 on breno, a plain TCP connect,
  nothing sent; the store and the log read only.
  Nothing was sent to a Cube.

## Left

- `origin/maint/0.17` moved during the run (`chore(aps): +SteadyTests v1.4`):
  the plan's registration is to be rebuilt on its tip before it is
  pushed, and the branch to merge it.
- The pushes, the pull request into `maint/0.17` and the upward merge
  into `main`: the owner's signal.
