# NOTE Apartments v1.1: how block 2 went

The first implementation of Block 2 was reviewed as
`2026-12-03_21-16_REVIEW_Apartments_block2.md`, and the fixes as
`2026-12-03_22-16_REVIEW_Apartments_block2_round2.md` (both in `messages/`,
untracked; the names are given, not linked, and their substance is below).
The second review's verdict was "ready to commit". Both reviews read the code
without a shell; the checks at the end were run by the implementer.

## The first review's findings, one line each

- **R1, major — `"life": "new"` on a provisional life answered it:**
  `NewLifeOnMove` refuses a provisional life with `ErrUnanswered` and no
  longer writes `provisional`; the route refuses it as
  `409 device_life_unanswered` before anything is sent. Store and route tests
  check that no line is sent and that the revivable life is still the answered
  one, so B10 holds.
- **R2, major — the "log unchanged" test missed the rows that matter:**
  `TestDeviceLifeRevive` writes a setpoint event during the provisional life,
  checks that its row names that life and room, and compares every row with
  `reflect.DeepEqual` after the revival; `TestReviveLifeLeavesTheLog` checks
  the row count and the `(device_id, room_id)` pairs around `ReviveLife`.
- **R3, major — a failed `"life": "new"` answered a plain 200:** `room_id` 0
  or above 255 with `new` gets 400 up front; a move that went through but whose
  new life was not started answers 200 with `life_error`
  (`device_life_not_started`). Documented and covered by
  `TestDeviceMoveLifeNotStarted`; the store stays consistent for every reason.
- **R4, minor — the `merged_into` resolution is not built:** the comment in
  `devicelives.go` and `docs/store.md` now say Block 12 will resolve it; it is
  on Block 12's checklist below.
- **R5, minor — capability edge cases untested:** `TestDeviceLifeCapabilities`
  covers each case asked for (`""`, `null`, `Replaces`, duplicate keys,
  `revive` with `replaces`), plus `configure`, `pair` and `structure` callers
  on GET and POST of the restore. The duplicate key whose last value is null
  ends as "new", with no link written, and is kept as acceptable.
- **R6, minor — the restore's binding untested:** `TestDeviceLifeRestoreStale`
  checks a stale plan (`409 repair_changed`), a missing plan (400), and that
  no line is sent.
- **R7, minor — rules of `replaces` untested:** `TestSetReplacesRules` covers
  the serial under another `key_tenant`, a merged row, a change from A to B and
  back, the same link set again, and another Cube with another serial and with
  the same one.
- **R8, minor — the chain walk cost up to 16384 queries under the write lock:**
  one recursive CTE (`replacesChain`) on the transaction; the comment is
  corrected; a 500-link chain is tested both ways.
- **R9, minor — the restore preview hid the planner's notes:**
  `life_restore_unread` is given up front where the C line has no settings,
  and where the plan is empty and carries a note about the device; the notes
  about the device go into the preview's `notes` (S5 is the remaining nit).
- **R10, minor — `configure` reads another Cube's configuration and backups:**
  left open, for the owner (Q1 below).
- **R11, minor — a device's lives on another Cube are neither revivable nor a
  predecessor:** left open, for the owner (Q2 below); `TestSetReplacesRules`
  pins today's behaviour.
- **R12, nit — a backup that cannot be read logged at Warn:** logged at Error.
- **R13, nit — errors dropped:** the `LastInsertId` error is checked and
  wrapped; a `CubeByID` error is logged at Error.
- **R14, nit — trailing JSON accepted, `replaces` not checked:** trailing data
  is refused (a second `Decode` must return `io.EOF`); `replaces` is trimmed,
  lower-cased and must be a uuid before the store is asked; `store.MaxLife` is
  exported and used instead of the literal.
- **R15, nit — `replaces` and "new" write no log row:** left open, for the
  owner (Q3 below); only the audit records them today.
- **R16, nit — oversized files keep growing:** the life branch of
  `updateDevice` moved into `lifeOnMove`, `prepareLifeOnMove` and
  `finishLifeOnMove` in `devicelife_api.go`; `config_api.go` shrinks from 1350
  to 1320 lines. Splitting `config_api.go`, `server.go` and `auth.go` is left
  as a follow-up for the owner.

## The second review's findings, one line each

- **S1, minor — `life_error.params.reason` is English prose in a translated
  message:** left; a token per reason with its own i18n key is the fix, for a
  later block.
- **S2, minor — after a `life_error` the new life cannot be retried:** left;
  handed to Block 3 below.
- **S3, nit — log rows of the move window can name the old life in the new
  room:** left; nothing reads the pair yet, so it is on Block 12's checklist
  below.
- **S4, nit — the loop walk leaves out the serial rule:** left; the walk
  matches `id` and `device_key` only, and adding `OR serial = ?` is the fix.
  Walking deleted rows errs on the safe side and stays.
- **S5, nit — `restoreNothing` takes any note of the device as "unread":**
  left; conservative, since it never claims `life_restore_same` wrongly, but
  the message can be wrong. Matching only the C-line note is the fix.
- **S6, nit — `devicelife_api.go` is over 500 lines (609):** left; move the
  restore (`buildLifeRestore`, `settingsOf`, `deviceNotes`, `restoreNothing`)
  into `devicelife_restore.go` when the R16 split is done.

## Departures from the plan's Block 2 text

- The restore has a preview-and-run route of its own,
  `GET`/`POST /api/v1/cubes/{sn}/devices/{rf}/life/restore?plan=`, which needs
  `configure` and is bound to its preview by the plan hash, rather than being a
  field of `POST …/life`; its cost is shown before anything is sent.
- A revival takes its settings from the newest stored backup taken before the
  life ended: a factory-reset device has no other source, and the preview names
  the backup.
- The offer's `labels` stay `[]` until Block 5.
- A `replaces` predecessor is refused (`replaces_same_device`) if it has the
  same `device_key` or the same serial: the serial counts as the same device.
- `POST …/life` is registered under `pair`; the handler requires `structure`
  for `replaces`, and `allowed` lets a `structure` holder reach the route.
- A new lock, `livesMu`, per runtime: the pump's sync and a route's answer
  write the store's lives and reload the cache one after the other, taken
  before `devicesMu`.
- New codes beyond the plan's: `device_life_unanswered` (R1),
  `device_life_not_started` (R3, only inside `life_error` of a 200 answer) and
  `life_restore_unread` (R9), beside the `err.*` codes of the plan's refusals
  (`device_life_unknown`, `device_life_answered`, `device_life_not_revivable`,
  `device_life_new_needs_move`, `replaces_unknown`, `replaces_self`,
  `replaces_same_device`, `replaces_loop`, `replaces_taken`,
  `life_restore_no_source`, `life_restore_no_settings`,
  `life_restore_types_differ`, `life_restore_same`), all in the six i18n files.
- A move with `"life": "new"` refuses a provisional life (R1), and `room_id` 0
  together with `"life": "new"` is refused with 400 (R3).
- `docs/user-manual.md` is unchanged: Block 2 has nothing a user sees, and
  Block 3 owes it.
- `internal/server/ui/src/api.d.ts` was regenerated for the new fields.

## For Block 12's checklist

- **R4:** reads resolve `device_id` through `merged_into`, one step; the plan
  claims it, and nothing builds it yet.
- **S3:** log rows written between a move's radio writes and `NewLifeOnMove`
  carry the old life and the new room; scoping by life uses the life's
  `[started_at, ended_at)` window, not the row's `room_id` alone.

## For Block 3

- **S2:** retrying a new life after a `life_error` is refused as
  `device_life_new_needs_move`, so today the only way is a move out and back,
  two moves of radio duty. The page, or a later block, offers a way to start a
  new life without a radio write, such as `POST …/life {"new": true}` allowed
  for an answered life whose room changed since it started.

## Open questions for the owner

1. **R10:** should `configure` alone see the restore's source Cube and
   `backup_id`? Recommended: **hide them from a caller without `backup`**, and
   review the restore routes again in Block 10 (D6).
2. **R11:** should `replaces` be allowed across Cubes for the same
   `device_key`, or refused with a code of its own? Recommended: **a code of
   its own**, saying lives on different Cubes are kept apart.
3. **R15:** should a `replaces` link and a "new" answer write a log row?
   Recommended: **a `device_replaces` row**, for the history Block 3 shows.
4. **The implementer's:** should a predecessor named by `replaces` have its
   life ended? Recommended: **no**, not in this block — the link is all the
   answer writes; decide with Block 3's page.
5. **The implementer's:** should the offered name and room be applied by the
   server, or stay a client's offer? Recommended: **a client's offer**, applied
   by the client through the existing routes.
6. **The implementer's:** should the restore also cover mode and setpoint?
   Recommended: **not in this block**.

## Verification

- `make ui`: pass.
- `MASSIMO_ENV_FILE=/dev/null go test ./...`: pass, every package `ok`.
- `make race`: pass (server 762.3 s, store 310.3 s, the other packages a few
  seconds each).
- `gofmt -l .`: prints nothing.
- `go vet ./...` for linux, windows and darwin: pass.
- `make cross-check`: pass.
- `make ui-check`: pass.
- `GUIDELINES/shared/tools/changelog.sh check`: clean.
- `go test ./tools/identifiers/...`: pass.
