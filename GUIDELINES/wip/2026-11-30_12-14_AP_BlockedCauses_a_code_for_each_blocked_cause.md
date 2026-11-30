# AP BlockedCauses v1.0: A code per cause

## TL;DR

Each cause `serve` gives for a restart, a reboot or an update it cannot start
from the API gets an error code of its own,
so that the page says the cause and its hint in its language again;
on `main`, for 0.18.

- `RestartOptions.Blocked`, `RebootOptions.Blocked`, `UpdateOptions.Blocked`:
  free English text → an `error`, one exported sentinel per cause (D4-A)
- restart: one `restart_unavailable` → `restart_switched_off`,
  `restart_no_service_manager`, `restart_job_object`
- reboot: one `reboot_unavailable` → `reboot_user_service`, `reboot_no_service`
- update: one `update_helper_unstartable` → `update_job_object`,
  `update_no_health_url` (the address and its reason as params)
- the API's `error` word for word as today; the generic codes stay,
  for a cause `serve` does not name
- `err.*` in six languages, rows in `docs/api-v1.md`, Go and UI tests;
  one `Fixed` fragment, amended by each block

### Blocks

1. Restart: three causes, three codes
2. Reboot: two causes, two codes
3. Update: two causes, two codes

## Discussion

### What is decided

The owner, 2026-11-29, at the gate of the restart row's fix (#531):
"EXEC D1-A D2-A", D2-A being this follow-up as a `fix(api)` of its own;
then, 2026-11-30, "PLAN D2", and after the TL;DR gate and an EVAL of the
session "AP ErrorCauses": "PLAN++ D3-A D4-A".
The decisions keep the numbers of this session's gates; the next is D5.

- **D3-A. Scope:** the restart, the reboot and the update, three blocks.
  The three lost their causes the same way,
  and AP ErrorCauses' Block 2 reuses the update's sentinels and codes where its
  `start_error` holds the same cause.
- **D4-A. How `serve` hands the cause to the server:**
  `Blocked` becomes an `error`.
  `internal/server` exports one sentinel per cause, its text today's English.
  The state functions choose the code in a `switch` over `errors.Is`,
  one `refuse(…, codeX)` per case,
  since `TestErrorCodes` (`refusalsNameDeclaredCodes`) accepts a refusal site
  only where it names a code variable;
  an error of no known cause keeps the generic code with its own text.
  A cause's variable part (the listen address) is a param,
  read by `errors.As`; a wrapped reason the code cannot word is a `detail` param.

### What AP ErrorCauses said (its session, 2026-11-30, an EVAL)

- None of its blocks covers `blocked`/`blocked_code`:
  they code the update view's `*_error` fields, stored backup errors,
  the restart's `refused[]`, and System info's errors.
- This plan lands first; ErrorCauses merges `main` after it.
  The six tables' `err.*` keys are one sorted block,
  so a conflict there resolves as the union, sorted;
  `errcodes_cubes.go` and the "Error codes" table take separate rows.
- The causes are our own code's findings, so sentinels, not its classifier
  (which is for net, os, tls and a target's HTTP status).
- `blockingOf` (`errcodes_passed.go`) already carries a refusal's code and
  params into `blocked_code` and `blocked_params`:
  the page needs the `err.*` texts and nothing else.

### What stays as it is

- The generic codes and their English:
  `restart_unavailable`, `reboot_unavailable`, `update_helper_unstartable`,
  for an unknown cause and where `Blocked` is nil.
- The views' `blocked` text and every other refusal of the three views.
- The command line's English (`massimo serverrestore`'s "does not restart by
  itself" line reads the restore answer's own `Restart.Blocked` text).

## Analysis

### Where the cause is lost

ErrorCodes' Block 3 gave the three views their codes.
Where `serve` named a cause, the view kept its text as `error`
but filed it under one code:

- `restartState` (`internal/server/restart_api.go`):
  `refuseSaying(409, o.Blocked, codeRestartUnavailable)`
- `rebootState` (`internal/server/reboot_api.go`):
  `refuseSaying(409, o.Blocked, codeRebootUnavailable)`
- `updateBlocked` (`internal/server/update_api.go`):
  `refuseSaying(403, s.opts.Update.Blocked, codeUpdateUnstartable)`

The page says a refusal by its code where it has `err.<code>`,
so it shows the generic sentence and loses the cause and its hint;
`maint/0.17`, without the codes, still shows the English with both.

### The causes

| View | Cause, where `serve` finds it | Today's English (stays the `error`) | Code |
|------|-------------------------------|-------------------------------------|------|
| restart | `-restart off` or `MASSIMO_RESTART=off` (`restartBy`, `cmd/massimo/restart.go`) | the restart is switched off (-restart off) | `restart_switched_off` |
| restart | no service manager known (`restartBy`) | no service manager would start this server again (in a terminal, or under one massimo does not know: -restart exit if it restarts serve) | `restart_no_service_manager` |
| restart | Windows, a job object that kills its processes (`newRestartHelper`) | the server runs in a job object that would end massimo restart with it; restart the service from an administrator prompt (massimo restart) | `restart_job_object` |
| reboot | Homebrew's service, a user (`rebootBy`, `cmd/massimo/reboot.go`) | Homebrew's service runs as a user, who cannot reboot the computer | `reboot_user_service` |
| reboot | no system service (`rebootBy`) | only a server the system runs as a service reboots its computer: systemd's, launchd's or the Windows service | `reboot_no_service` |
| update | Windows, a job object that kills its processes (`jobDecision`) | the server runs in a job object that would end the update helper with it; update from an administrator prompt (massimo update -restart massimo) | `update_job_object` |
| update | a listen address with no `/healthz` (`install.HealthURL`, from `serveUpdateHelper`) | -listen or MASSIMO_LISTEN: the update helper cannot ask %q for /healthz: %v | `update_no_health_url`, params `listen`, `detail` |

### The doubled "from here" of the update

The Software page wraps the update's blocked in `update.blocked`,
"Updating from here is not possible: {reason}.",
and `err.update_helper_unstartable` begins
"the server cannot start the update helper from here",
the doubling #531 fixed in the restart's row.
Block 3 drops its "from here" in all six languages, as #531 did.

### The sentinels and the one type

In a new file `internal/server/blocked.go`,
each text a constant that both the sentinel and its code's format use,
so that the English cannot drift:

- `ErrRestartSwitchedOff`, `ErrRestartNoServiceManager`, `ErrRestartJobObject`
- `ErrRebootUserService`, `ErrRebootNoService`
- `ErrUpdateJobObject`, `ErrUpdateNoHealthURL`

`install.HealthURL`'s error carries the address and the reason;
`internal/server` does not import `internal/install`, and need not:
`serveUpdateHelper` wraps it in `*server.HealthURLError{Listen, Err}`,
whose `Error()` is `Err`'s text, unchanged,
whose `Is(ErrUpdateNoHealthURL)` is true,
and whose `Unwrap()` is `Err`;
`updateBlocked` reads it with `errors.As`:
`listen` the address, `detail` the reason `readListen` gave.

## Implementation Plan

Branch `claude/blocked-causes` off `origin/main`, after the plan's commit;
one pull request for the three blocks, against `main`.
Each block: `make ui`, `gofmt -l .`, `go vet` for linux, windows and darwin,
`make ui-check`, `GUIDELINES/shared/tools/check`; CI runs the tests
(the owner's rule since 2026-11-28).

### Block 1: Restart

- **Goal:** the restart's three causes each have their code (D4-A).
- **Changes:**
  1. `internal/server/blocked.go`: the three restart sentinels,
     their texts as constants.
  2. `internal/server/errcodes_cubes.go`: `codeRestartSwitchedOff`,
     `codeRestartNoServiceManager`, `codeRestartJobObject`,
     their formats the constants.
  3. `internal/server/server.go`: `RestartOptions.Blocked error`,
     its comment naming the sentinels.
  4. `internal/server/restart_api.go`, `restartState`:
     where `By` is "", a `switch` over `errors.Is(o.Blocked, …)`,
     one `refuse(409, codeX)` per cause;
     another non-nil error `refuseSaying(409, o.Blocked.Error(), codeRestartUnavailable)`;
     nil `refuse(409, codeRestartUnavailable)`.
  5. `cmd/massimo/restart.go`: `restartBy` returns the sentinels;
     `cmd/massimo/update_helper_windows.go`: `newRestartHelper` and
     `restartHelperStarter` return `server.ErrRestartJobObject`,
     `jobDecision` a kill-on-close flag instead of the update's text,
     which `updateHelperStarter` words itself until Block 3;
     `update_helper_other.go`'s stubs follow; `serve.go` logs the error.
  6. `ui/i18n/*.json`: `err.restart_switched_off`,
     `err.restart_no_service_manager`, `err.restart_job_object`,
     each with its hint; FR/IT/NL/PL machine-translated, as their files say.
- **Tests:**
  `internal/server`: `TestRestartBlocked`, each cause's code and its English,
  an unknown error and nil with `restart_unavailable`;
  `cmd/massimo`: `TestRestartBy` and `TestRestartHelper` by `errors.Is`,
  `TestJobDecision`;
  `tools/ui-test/test_error_texts.py`: the restart row for
  `restart_no_service_manager` in en and de, the row's words once.
- **Docs:** `docs/api-v1.md`, "Error codes": the three rows;
  `restart_unavailable`'s row for a cause `serve` does not name.
- **Changelog:** `CHANGELOG.d/Fixed/claude-blocked-causes.md`.

### Block 2: Reboot

- **Goal:** the reboot's two causes each have their code (D4-A).
- **Changes:**
  1. `internal/server/blocked.go`: `ErrRebootUserService`, `ErrRebootNoService`.
  2. `internal/server/errcodes_cubes.go`: `codeRebootUserService`,
     `codeRebootNoService`.
  3. `internal/server/reboot_api.go`: `RebootOptions.Blocked error`;
     `rebootState` as Block 1's `restartState`,
     the generic `reboot_unavailable` for the rest.
  4. `cmd/massimo/reboot.go`: `rebootBy` returns the sentinels;
     `serve.go` (`serveReboot`) follows.
  5. `ui/i18n/*.json`: `err.reboot_user_service`, `err.reboot_no_service`.
- **Tests:**
  `internal/server`: `TestRebootBlocked`, each cause's code;
  `cmd/massimo`: `TestRebootBy` by `errors.Is`;
  `tools/ui-test/test_error_texts.py`: the reboot row for `reboot_no_service`.
- **Docs:** `docs/api-v1.md`, "Error codes": the two rows,
  `reboot_unavailable`'s row as in Block 1.
- **Changelog:** the fragment amended.

### Block 3: Update

- **Goal:** the update's two causes each have their code,
  and the Software page says its reason without a second "from here" (D4-A).
- **Changes:**
  1. `internal/server/blocked.go`: `ErrUpdateJobObject`, `ErrUpdateNoHealthURL`,
     `HealthURLError`.
  2. `internal/server/errcodes_cubes.go`: `codeUpdateJobObject`;
     `codeUpdateNoHealthURL`, its format HealthURL's, params `listen`, `detail`.
  3. `internal/server/update_api.go`: `UpdateOptions.Blocked error`;
     `updateBlocked` as Block 1's, `errors.As` for the address and the reason.
  4. `cmd/massimo/update_helper_windows.go`: `updateHelperStarter` returns
     `server.ErrUpdateJobObject`;
     `cmd/massimo/serve.go`, `serveUpdateHelper`: HealthURL's error wrapped in
     `*server.HealthURLError`.
  5. `ui/i18n/*.json`: `err.update_job_object`, `err.update_no_health_url`;
     `err.update_helper_unstartable` without its "from here".
- **Tests:**
  `internal/server`: the update view's `blocked_code` and params per cause
  (`update_api_test.go`, `update_auto_test.go`'s blocked night);
  `cmd/massimo`: `serveUpdateHelper` with port 0 by `errors.Is` and `errors.As`,
  `TestHelperStarterGuard` and the job object;
  `tools/ui-test/test_error_texts.py`: the Software page's line for
  `update_no_health_url` in en and de, "from here" once.
- **Docs:** `docs/api-v1.md`, "Error codes": the two rows,
  `update_helper_unstartable`'s row as in Block 1.
- **Changelog:** the fragment amended.

## Proposed commit message

The plan: `chore(aps): +BlockedCauses v1.0`

Block 1:

```
fix(api): The restart's blocked names its cause by a code of its own

AP BlockedCauses v1.0, Block 1 (D4-A): -restart off, a server no service manager would start again, and a Windows job object now refuse the restart with restart_switched_off, restart_no_service_manager and restart_job_object, so the page says the cause and its hint in its language again.

Key changes:
- internal/server/blocked.go: the restart's sentinels; RestartOptions.Blocked an error
- internal/server/restart_api.go: restartState chooses the code by errors.Is; restart_unavailable for any other cause
- cmd/massimo: restartBy and the Windows restart helper return the sentinels
- i18n: the three err.* texts in six languages
- Tests: each cause's code and English; the restart row in en and de
- Docs: docs/api-v1.md, Error codes
- CHANGELOG.d/Fixed/claude-blocked-causes.md

Since the codes, every cause was filed under restart_unavailable, and the page showed its generic text in place of the cause.

Assisted-by: claude-code:claude-opus-5-5
```

Block 2:

```
fix(api): The reboot's blocked names its cause by a code of its own

AP BlockedCauses v1.0, Block 2 (D4-A): Homebrew's user service and a server the system does not run as a service now refuse the reboot with reboot_user_service and reboot_no_service.

Key changes:
- internal/server/blocked.go: the reboot's sentinels; RebootOptions.Blocked an error
- internal/server/reboot_api.go: rebootState chooses the code by errors.Is
- cmd/massimo/reboot.go: rebootBy returns the sentinels
- i18n: the two err.* texts in six languages
- Tests: each cause's code; the reboot row
- Docs: docs/api-v1.md, Error codes
- CHANGELOG.d/Fixed/claude-blocked-causes.md amended

Assisted-by: claude-code:claude-opus-5-5
```

Block 3:

```
fix(api): The update's blocked names its cause by a code of its own

AP BlockedCauses v1.0, Block 3 (D4-A): a Windows job object and a listen address the update helper cannot ask for /healthz now block updates with update_job_object and update_no_health_url, the address and its reason as params; the Software page's line says "from here" once.

Key changes:
- internal/server/blocked.go: the update's sentinels and HealthURLError; UpdateOptions.Blocked an error
- internal/server/update_api.go: updateBlocked chooses the code by errors.Is and errors.As
- cmd/massimo: the Windows update helper and serveUpdateHelper return the causes
- i18n: the two err.* texts in six languages; err.update_helper_unstartable without its "from here"
- Tests: each cause's code and params; the Software page's line
- Docs: docs/api-v1.md, Error codes
- CHANGELOG.d/Fixed/claude-blocked-causes.md amended

Assisted-by: claude-code:claude-opus-5-5
```

## Change History

- v1.0 (2026-11-30): first revision, from the owner's D2-A at the gate of #531,
  "PLAN D2", and "PLAN++ D3-A D4-A" after the EVAL of the session
  "AP ErrorCauses"; D3-A and D4-A taken.
