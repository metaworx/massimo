# NOTE Apartments v1.1: how block 1 went

The first implementation of Block 1 was reviewed as
`2026-12-03_09-56_REVIEW_Apartments_block1.md`, and the fixes as
`2026-12-03_11-40_REVIEW_Apartments_block1_v2.md` (both in `messages/`,
untracked; the names are given, not linked). The work below was applied to
the uncommitted Block 1 change; nothing was committed.

## The first review's findings, one line each

- **B1, blocker — device uuid layout:** `deviceUUID` splits the 60 device bits
  around the version nibble (bits 0..47, 48..51 version 8, 52..63) and the low
  64 bits are variant 10, the 48 Cube bits, then the 14 life bits; life above
  16383 is refused. Test vectors, a bit-flip test over all 122 key/life bits,
  and a life bound test were added.
- **B2, major — one bad serial aborts the sync:** a blank or in-batch-repeated
  serial is skipped with a `slog` Warn naming the Cube and the radio address;
  the other devices still sync.
- **B3, major — room events carry their room:** `event` gained an unexported
  `room uint8`; the runtime keeps the rooms' row ids, and `remember` sets
  `RoomID` from the device or from the room number.
- **B4, major — match across `key_tenant`, second serial refused:** `lastLife`
  tries the current `tenant.id` first, then each `key_tenant`.
- **B5, major — missing verifications:** the fake-Cube tests, the two restore
  tests, and the 0106 additive-migration test were added.
- **B6, major — `docs/store.md`:** section 5 documents `devices`, the uuid
  layout, lives, `key_tenant` and the log's columns.
- **B7, minor — CHANGELOG fragment:** rewrapped as a 73-character bullet.
- **B8, minor — a `cubes` restore removes a newer life:** documented (Q1 below).
- **B9, minor — the fixture's move:** takes a second room from the Cube's JSON
  and fails the script where there is none.
- **B10, minor — a provisional life as the last ended one:** `lastEndedLife`
  takes only answered lives (`provisional = 0`).
- **B11, nit — unused API:** `ErrNoDevice`, `DeviceByRF`, `DeviceByKey`,
  `LastEndedLife` and `roomOfDevice` were dropped.
- **B12, nit — comments that overstated the code:** corrected with B1 and B3.
- **B13, nit — hidden devices get rows:** documented in `syncDevices` and
  `docs/store.md`.
- **B14, nit — the commit message:** see C9 below.

## The second review's findings, one line each

- **C1, blocker — a device re-paired twice stops its Cube's sync:** the next
  life is now the maximum over every row of the device's keys, whatever their
  state; the revivable life stays answered-only. The twice-re-paired test was
  added.
- **C2, major — a key clash aborted the sync:** a clashing device is now
  skipped with a Warn (`ErrKeyClash` unwrapped), and the test covers a clash
  plus a good device.
- **C3, major — a life continued under an old `key_tenant` got the current key:**
  the continued life now keeps the matched row's own key, `key_tenant` and Cube
  key, so the two lives share a key and a prefix; the match test asserts it.
- **C4, major — room events still carried no room:** `logChange` takes the room
  from the audit target, `stepEvent` from a room-flagged line, and the
  `disagree` rows set it; the server test checks the change and command rows.
- **C5, minor — B10 had no test:** the C1 test asserts the revivable life is the
  answered life 0 after two re-pairings.
- **C6, minor — `docs/store.md` listed `devices` incompletely:** the six
  replication columns, the `devices_replaces` index, and the two notes were
  added.
- **C7, nit — the prefix sentence:** corrected to "the same 18 characters, the
  version digit (8) the fifteenth of them", in `deviceid.go` and `docs/store.md`.
- **C8, nit — two plan items were called departures:** corrected below.
- **C9, minor — the proposed message:** `Key changes:`, one-line paragraphs, the
  `File-revision-v1` trailer and both `Assisted-by` lines.

## Departures from the plan's Block 1 text

- The plan's step 6 asked for "a request that moves a device" without a room
  check; the fixture now takes a second room from the Cube's JSON and fails
  where there is none (B9).
- The plan did not say which ended lives are revivable; `lastEndedLife` takes
  answered lives only (B10, C5), and the next life counts over every row of the
  device's keys, not only the answered ones (C1).

## Owner questions, as each review recommended

- **Q1 (B8):** keep a newer device life as removed rather than delete it? Taken:
  **no, for now** — accept the clearing, as for rooms, and document it.
- **Q2 (B2):** skip a blank or repeated serial with a Warn, or key by radio
  address? Taken: **skip it with a Warn**.
- **Q1 (C9):** which `Assisted-by` lines? Taken: **both**, one line each, since
  the block was written by two models.

## Verification

- `gofmt -l .`: the changed files print nothing.
- `go vet ./...` for linux, windows and darwin: pass.
- `go test ./internal/store -run TestStoreSQL -update`: not run — the schema
  did not change again.
- `make ui`: pass. `MASSIMO_ENV_FILE=/dev/null go test ./...`: pass, every
  package `ok`.
- `MASSIMO_ENV_FILE=/dev/null go test -race -count=1 ./internal/store
  ./internal/server`: pass (store 389.9 s, server 541.9 s).
- `make cross-check`: pass.
- `GUIDELINES/shared/tools/changelog.sh check`: clean.
- `go test ./tools/identifiers/...`: pass.
