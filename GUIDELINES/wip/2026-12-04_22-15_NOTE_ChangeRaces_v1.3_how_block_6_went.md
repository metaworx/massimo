# NOTE ChangeRaces v1.3: how block 6 went

How Block 6, Metadata and pairing, went under `PLAN++` (D11-B),
on #541's branch,
what differs from the plan, what is left open, and what verified it.

## What it made

As the plan's Block 6 has it:

- `cubeRefusal`, in a new `internal/server/errcodes_passed.go`
  named and shaped as `main`'s:
  502 and the error's text, with `cube_not_connected` where the send met no
  connection;
  `writeMetadata`, `startPairing` and `stopPairing` use it;
- `TestCodesOfAFailedSend`: the three routes,
  the metadata write through a room's new name,
  over a connection whose writes fail while its reads go on:
  the code and the text, and no code for a write that meets its deadline;
- `docs/api-v1.md` unchanged: its row `cube_not_connected` `502` covers these;
- the `Fixed` fragment says "commands, room and name changes and pairing".

## What differs from the plan

- "A repair's last step included" changes nothing a client sees:
  on 0.17 a repair's answer copies only the error's text and status.
- The test breaks the connection rather than losing it:
  with no connection, pairing's start answers `503` before it sends.
- A sub-agent of the session's model built it.

## What it left open

Older than this plan, and not changed.

- On 0.17 these still show a lost connection without the code:
  the `503` refusals before anything is sent, a repair's answer,
  the "not sent" results of a room's configuration where only some devices fail,
  the copy of a room's settings, which drops the code on purpose,
  a refresh's `502`, and a restore plan's note on the time server.
- A metadata write superseded or timed out answers `502` without a code,
  where a command's result has one.
- `docs/api-v1.md`, Pairing, names no `502`, on `main` either.

`main` gives a code to the `503` refusals, a repair's failed step, the room
configuration's "not sent" results, the refresh,
and a superseded or timed-out metadata write.

## The upward merge

Simulated against `main` as it stood.
Once #541 is merged into `maint/0.17`, the merge into `main` conflicts in:

- `internal/server/errcodes_passed.go` and `errcodes_passed_test.go`,
  new on both sides: `main`'s are the broader ones.
  Taking `main`'s test file drops `TestCodesOfAFailedSend`;
  to keep it there, append it,
  its second case then expecting what `main` answers for such an error;
- `internal/testkit/testkit.go`, the package comment's list:
  both additions stay.
  It conflicted before Block 6,
  and AP SteadyTests reports that its #544 conflicts there too.

`config_api.go` and `pairing_api.go` merge clean.

## What verified it

- `gofmt -l` and `go vet ./...` for linux, windows and darwin exit 0.
- `GUIDELINES/shared/tools/check` over the branch: 12 checks, all well;
  `commit-msg.sh` and `changelog.sh check` clean.
- `go test` is left to CI;
  that the new test fails on the old code is reasoned, not run.
  CI on the push was still running when this was written, with nothing failing.
