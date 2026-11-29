# AP ZeroRecord v1.0: The 207-byte C line

## TL;DR

The C line of 207 bytes that the Cube at .25 sends at every greeting
is its record at radio address 000000 (AP ZeroSlot), not its own
configuration: serve names it so and warns of it once,
and the fixture and the docs hold its captured bytes.

- captured 2026-11-29 through breno's proxy at .35:
  all zero but the length byte 0xce and `07 18 30` at 0xcc
  → a testdata file, byte for byte
- "C: cube payload too short (207 bytes, need 238)"
  → "C: radio address 000000 is no device (207 bytes)" (D1-A)
- two warnings at every greeting, every 30 minutes on breno,
  96 a day → once while greetings repeat them, at debug after (D2-A)
- `docs/cube-protocol.md`: the bytes, a wall thermostat's record size,
  the Cube's own C line reads
- onto `maint/0.17`, merged upward (D3-A)
- two `Fixed` fragments: both shipped in v0.16.0-alpha.1

### Blocks

1. Fixture: the captured C line at 000000
2. Decoder: the record at 000000 named as no device
3. Client: the two warnings once while repeated
4. Docs: the record's bytes in `docs/cube-protocol.md`

## Discussion

### What is asked

The owner's brief of 2026-11-29: every connection to the Cube at .25
(proxy .35, firmware 1.1.3) logged on 2026-11-13
`C: cube payload too short (207 bytes, need 238)`.
Find what the payload holds and why it is shorter,
whether the decoder should accept it and what it would lack,
and what the error costs:
the Cube's configuration dropped, or only logged.
The raw line from breno's proxy, never from the Cube itself;
the finding in the protocol document with the date and the firmware;
no real serial, address or key in code, fixtures, documents or commits.

### Decisions

Taken by the owner's `PLAN++ as recommended` (2026-11-29),
and D3 by the owner's question "would this not go to maint/0.17?".

**D1. The decoder's error for the record.**
- **A (taken):** `DecodeConfig` refuses a configuration whose address is
  000000 with `cube.ErrZeroAddress`:
  the log says what the line is, where "cube payload too short" sent
  this question here.
- **B:** the text stays; docs and fixture only.

**D2. The two warnings at every greeting.**
- **A (taken):** at Warn at the first greeting that has them,
  at Debug while later greetings repeat them;
  a greeting without one forgets it, so that it is warned of again where
  it comes back.
- **B:** at every greeting, as ZeroSlot made them: 96 lines a day on breno.

**D3. Branch.**
- **A (taken):** `maint/0.17`, then merged upward into `main`:
  0.17 is frozen and not released, it carries both texts,
  and a fix for x.y targets `maint/<x.y>`
  (contract §3, "Branches and pull requests";
  the plan's own commits too, MaintBranch.D5-A).
- **B:** `main` only: 0.17 ships the warnings at every greeting.

## Analysis

- **How it was read:** 2026-11-29 13:56, on breno,
  a plain TCP connect to the proxy at .35 port 62910, nothing sent.
  The proxy builds its greeting from serve's snapshot (`Proxy.greeting`),
  which since ZeroSlot keeps a line it cannot read as the Cube sent it
  (`Snapshot.keepAsReceivedLocked`): the bytes are the Cube's of the
  13:30:23 greeting.
  The direct read of 2026-11-14 (serve stopped, ZeroSlot's D69-B)
  gave the same length, length byte, address and type.
- **The Cube's own C line** is 238 bytes, length byte 0xed,
  at the Cube's own address, and decodes: nothing of it is short.
- **The line of 207 bytes** is `C:000000,…`;
  the log line's `cube` field is the connection's serial, not the
  payload's.

  | Offset | Bytes | As a wall thermostat's record |
  |---|---|---|
  | 0x00 | `ce` | length byte |
  | 0x01-0x03 | `00 00 00` | radio address 000000 |
  | 0x04 | `00` | type 0, which the decoder takes for the Cube's |
  | 0x05-0x11 | zero | room, firmware, test result, serial |
  | 0x12-0x15 | zero | comfort, eco, max and min: 0 °C |
  | 0x16-0xcb | zero | week programme, no switch point |
  | 0xcc | `07` | offset 0.0 K |
  | 0xcd | `18` | window-open temperature 12.0 °C |
  | 0xce | `30` | boost 5 minutes at 80 % |

  207 bytes is a wall thermostat's record exactly (0x16 + 182 + 3),
  and the last three are the MAX! factory defaults of those settings:
  a wall thermostat's slot cleared, or never written, but for its tail.
  That is a reading: no record says how it came,
  and no real wall thermostat is paired with this Cube
  (the nine of the proxy's greeting are its virtual ones).
  Not a shorter portal URL field, and no other Cube layout.
- **Not accepted, as either type:**
  as a Cube's configuration it has no portal flag, an empty URL and
  neither time zone rule (0xd6 and 0xe2 lie past its end), and it would
  be a second configuration of type Cube in the snapshot,
  by which `internal/server` finds the Cube's own
  (`server.go`, `config_api.go`);
  as a wall thermostat's its type byte says otherwise,
  and it holds no address, no serial and no programme.
  ZeroSlot's handling holds: kept as received, no device.
- **What it costs today:** two Warn lines per greeting in `serve.log`,
  nothing else.
  Breno runs 0.16.0~alpha.1+1305; since ZeroSlot (2026-11-14) the
  line is kept for the proxy and backups, 000000 is no device and nothing
  is sent to it.
  The text of 2026-11-13, "bad message from cube", was v0.14's,
  which dropped the line, so that the proxy's greeting lacked it;
  the Cube's own configuration was never touched.
  The lines are not in the store's log (no row of `log` names them),
  so the page and its alerts do not show them.
- **Why every 30 minutes:** breno's store sets `refresh_interval` to
  `"30m"` (the default is 6 h): serve reconnects to each Cube to re-read
  it, and each reconnect is a greeting.
  `serve.log` and `serve.log.1` hold 718 greetings' worth.
- **Where the warnings are made:** `Client.fold`
  (`internal/cubelan/client.go`), for a line `Snapshot.apply` keeps
  (`ErrKeptAsReceived`) and, at a greeting's L line, for the entry at
  000000 (`Snapshot.listsZero`).
  A `Client` lives for its Cube's whole serve run, through reconnects,
  so it can remember what it has warned of.
- **The fixture:** `zeroConfig` (`internal/cubelan/zero_test.go`)
  is the line's shape with every byte zero but the length byte,
  "the Cube's were not recorded"; the capture records them.
  It holds no identifier: 000000 is in `tools/identifiers/allowed.txt`.

## Implementation Plan

The branch `claude/zero-record` from `origin/maint/0.17` (D3-A);
the plan's registration, `chore(aps): +ZeroRecord v1.0`, its first
commit, which goes onto `maint/0.17` alone, and the blocks' commits after
it, for a pull request into `maint/0.17`; after its merge `maint/0.17`
merged upward into `main`.
The pushes, the pull request and the merges are not in this run.

Verification by the owner's rule of 2026-11-28: what compiles and lints
runs here (`make ui`, `gofmt -l .`, `go vet` for linux, windows and
darwin, `GUIDELINES/shared/tools/check`, `commit-msg.sh`);
the tests run in CI.

### Block 1: Fixture

- **Goal:** the tests read the record at 000000 as the Cube sent it.
- **Changes:**
  1. `internal/protocol/cube/testdata/cube-fw0113-zero-record.txt`:
     the captured line, CRLF as the greeting's fixture.
  2. `internal/cubelan/zero_test.go`: `zeroConfig(t)` loads it,
     its comment says where it came from.
  3. `internal/protocol/cube/cube_test.go`: `TestConfigZeroRecord`:
     the fixture's payload is 207 bytes, all zero but the length byte
     0xce and `07 18 30` at 0xcc; `ParseConfig` refuses it.
- **Verification:** gofmt, `go vet` ×3; the tests in CI.

### Block 2: Decoder

- **Goal:** the error says the line at 000000 is no device's (D1-A).
- **Changes:**
  1. `internal/protocol/cube/config.go`, `DecodeConfig`:
     after the header, a configuration at `ZeroAddress` is refused with
     `fmt.Errorf("C: %w (%d bytes)", ErrZeroAddress, len(b))`,
     before its type is looked at.
  2. `internal/protocol/cube/zero.go`: `ErrZeroAddress`'s comment names
     the C line too.
  3. `cube_test.go`, `TestConfigZeroRecord`:
     `errors.Is(err, ErrZeroAddress)`.
  4. `docs/cube-protocol.md`, the paragraph on 000000:
     the line is refused as no device's, where it said that a Cube's
     configuration needs 238 bytes.
  5. `CHANGELOG.d/Fixed/claude-zero-record-error.md`.
- **Verification:** as Block 1.

### Block 3: Client

- **Goal:** the two warnings once while greetings repeat them (D2-A).
- **Changes:**
  1. `internal/cubelan/client.go`:
     `Client.warned` (with `warnMu`): what `fold` has warned of,
     a kept C line by its text and the entry at 000000 by a key of its
     own; `warnOnce(key)` gives `log.Warn` the first time and
     `log.Debug` after; at a greeting's L line `forgetWarned` drops
     what the greeting did not repeat, then the entry's warning is
     made.
  2. `internal/cubelan/snapshot.go`: `keptLines`,
     the texts of the lines kept as received.
  3. `internal/cubelan/zero_test.go`: `TestClientWarnsOfZeroEntryOnce`:
     a reconnect with the same greeting gives both at Debug, no Warn;
     one without them, then one with them again, warns again.
  4. `docs/cube-protocol.md`: "serve warns of them at each greeting"
     → once, and at debug while greetings repeat them.
  5. `CHANGELOG.d/Fixed/claude-zero-record-warning.md`.
- **Verification:** as Block 1; `make race` covers `internal/cubelan`
  in CI.

### Block 4: Docs

- **Goal:** the record's bytes are in the protocol findings.
- **Changes:**
  1. `docs/cube-protocol.md`, the paragraph on 000000
     ("Lessons from the hardware days"):
     the read of 2026-11-29 (firmware 1.1.3, through the proxy,
     which repeats the kept line as received):
     all zero but the length byte and `07 18 30` at 0xcc, the factory
     defaults of a wall thermostat's offset, window-open temperature and
     boost; 207 bytes, a wall thermostat's record; the Cube's own C line
     238 bytes, read.
- **Verification:** `GUIDELINES/shared/tools/check` (reflow, citations).

## Proposed commit message

The plan: `chore(aps): +ZeroRecord v1.0`

Block 1:

```
test(cube): The record at radio address 000000 is the line the Cube sent

AP ZeroRecord v1.0, Block 1: the tests' C line at 000000 had every byte zero but its length byte, as the Cube's were not recorded. One of the owner's Cubes sent it again on 2026-11-29 (firmware 1.1.3), read through the proxy of a serve, which repeats it as received: all zero but the length byte 0xce and 07 18 30 at 0xcc. The fixture is that line, byte for byte.

Key changes:
- internal/protocol/cube/testdata/cube-fw0113-zero-record.txt: the captured line
- internal/cubelan/zero_test.go: zeroConfig reads it
- internal/protocol/cube/cube_test.go: TestConfigZeroRecord, its bytes and that it is refused

Assisted-by: claude-code:claude-opus-5-5
```

Block 2:

```
fix(cube): A C line for radio address 000000 is said to be no device's

AP ZeroRecord v1.0, Block 2 (D1-A): a Cube's C line for 000000, whose zero type byte is the Cube's own, was refused as "cube payload too short (207 bytes, need 238)", which read as the Cube's own configuration come short. DecodeConfig now refuses a configuration at 000000 with ErrZeroAddress, "radio address 000000 is no device".

Key changes:
- internal/protocol/cube/config.go: the configuration at ZeroAddress refused before its type
- internal/protocol/cube/zero.go: ErrZeroAddress names the C line too
- internal/protocol/cube/cube_test.go: TestConfigZeroRecord expects ErrZeroAddress
- Docs: docs/cube-protocol.md; a Fixed fragment

Assisted-by: claude-code:claude-opus-5-5
```

Block 3:

```
fix(cubelan): The lines at radio address 000000 are warned of once

AP ZeroRecord v1.0, Block 3 (D2-A): serve warned of a C line it keeps as received and of the entry at 000000 at every greeting, and a Cube re-read every 30 minutes gave 96 warnings a day of the same two lines. The client now warns of each at the first greeting with it and logs it at debug while later greetings repeat it; a greeting without it forgets it.

Key changes:
- internal/cubelan/client.go: warned, warnOnce and forgetWarned
- internal/cubelan/snapshot.go: keptLines
- internal/cubelan/zero_test.go: TestClientWarnsOfZeroEntryOnce
- Docs: docs/cube-protocol.md; a Fixed fragment

Assisted-by: claude-code:claude-opus-5-5
```

Block 4:

```
docs(cube): The bytes of the record at radio address 000000

AP ZeroRecord v1.0, Block 4: the C line one of the owner's Cubes sends for 000000, read again on 2026-11-29 (firmware 1.1.3) through the proxy, is all zero but its length byte and the factory defaults of a wall thermostat's offset, window-open temperature and boost, and 207 bytes is a wall thermostat's record; the Cube's own C line is 238 bytes and reads.

Key changes:
- docs/cube-protocol.md: the record's bytes, in the lessons of the hardware days

Assisted-by: claude-code:claude-opus-5-5
```

## Change History

- v1.0 (2026-11-29): first revision, from the owner's brief of 2026-11-29
  and the capture of that day; D1-A, D2-A taken by `PLAN++`,
  D3-A by the owner's question.
