# AP ErrorCauses v1.2: Error causes in the page's language

## TL;DR

The error texts the page still shows in English get codes:
an error from outside our code is classified by its cause,
its English text kept as `detail`;
one of our own gets a code of its own;
every kept error carries `code` and `params` beside its text,
as AP ErrorCodes did for refusals.

- outside errors → `internal/cause`: DNS, refused, timeout, unreachable,
  certificate, HTTP status, sign-in refused, address in use, permission,
  missing file, no space, a bad address (D1-A)
- page → "<the cause in its language> (<detail>)" through `refusalText`
- the update view → codes, `update_managed`'s causes, HealthURL's reason (D5-A)
- stored backup errors → `error_code`, `error_params` columns (D3-A)
- the restart's start checks → a code each (D2-A)
- branch → `main`, for 0.18 (D4-A)
- Blocks 1–6 → merged; Block 7 → the classifier's rare limits (D8-D)

### Blocks

1. Causes: `internal/cause`, its codes, their texts in six languages
2. Update: the update view's errors, `update_managed`'s causes,
   HealthURL's reason
3. Backups: stored errors by migration, job steps, the target test,
   a restore's refusals and errors
4. Restart: a code for each start check's refusal
5. System info: the proxy listener's and the proxy certificate's errors
6. Leftovers: an address not available, the settings file's own refusals,
   a TLS certificate and key that do not load
7. Limits: GitHub's rate limit with a token, an address Windows blocks,
   a host that is down, a certificate not valid yet further down the chain

## Discussion

### What the owner decided

AP ErrorCodes (retired 2026-11-29) gave every refusal a code;
its completion gate listed the fields the page still shows in English.
The owner asked to plan them ("PLAN", 2026-11-29),
and at the TL;DR gate and its EVALs, 2026-11-30:

- **D1-A.**
  Errors from outside our code (the network, the OS, TLS, a backup target)
  are classified by their cause into a few codes,
  their English text kept as the parameter `detail`;
  an error of no known cause keeps no code.
- **D2-A.**
  The restart's `refused[]`, the start checks of the settings file,
  get a code for each check's refusal, its variable and value as params.
- **D3-A.**
  A server backup's and a copy's stored error keep their code in two new
  columns, `error_code` and `error_params`, by a migration in `main`'s block;
  `error` keeps the English text for the command line,
  and a row stored before keeps its text alone.
- **D4-A.**
  On `main`, for 0.18.
- **D5-A.**
  AP BlockedCauses' two leftovers go into Block 2:
  `update_managed`'s texts, the Homebrew one holding HealthURL's reason,
  and `update_no_health_url`'s `detail`
  (BlockedCauses' completion, relayed by the owner).
  Then "PLAN+ as recommended".

### After the run

Blocks 1 to 5 are merged (#549, #552, #554, #551, #550).
The run's completion gate listed what stays in English,
and the owner answered with "PLAN+ D6-A" (2026-12-07):

- **D6-A.**
  A Block 6 for what a user is likely to meet:
  a proxy's "cannot assign requested address",
  the settings file's own refusals such as "expected KEY=VALUE",
  and a TLS certificate and key that do not load.
  Homebrew's other reasons, the SMB target's errors
  and the update helper's message stay English:
  rare, or other programs' words.

### The rare limits

Block 6 is merged (#569), and the completion gate listed the limits the
builders had reported, with a gap in `docs/ui.md` (D7-A, #574).
The owner asked for an EVAL of fixing all five (D8-C)
and answered it with "PLAN++ D8-D" (2026-12-08):

- **D8-D.**
  A Block 7 for the four the classifier can mend;
  the fifth is dropped:
  after an older binary rewrites a server backup's error,
  the code of the error before stays beside the new text
  (documented in migration 0107);
  it needs an older version run on the file, a backup that fails then,
  and an upgrade again.
  The plan retires with Block 7's pull request, as its last commit.

### Before it

- AP BlockedCauses (retired, on `main`) gave the views' `blocked` reasons
  of the restart, the reboot and the update a code per cause,
  through sentinels in `internal/server/blocked.go`;
  this plan reuses its codes where an update's start fails for one of them.
- AP ErrorCodes' mechanism stays:
  `errorCode`, `refuse`, `refuseSaying`, `failure`, `blockingOf`
  (`internal/server/errcodes*.go`), `refusalText` of `ui/app.js`,
  a nested refusal as the parameter `reason`,
  and `TestErrorCodes`, which holds the codes to the six tables and to
  `docs/api-v1.md`'s "Error codes".
- The owner, 2026-11-28: "no local tests. run them in CI".

### What stays as it is

- Every `error` keeps its English text:
  the log, the command line and scripts read it as before.
- An error of no known cause keeps no code, and the page shows its text.
- A secret is never a parameter:
  the start checks name a secret's variable, as `hideSecrets` does now.

## Analysis

### The fields

| Field | Where it is made | What it holds |
|-------|------------------|---------------|
| GET update `check_error`, `source_error` | `update_api.go`, the release check and the package source | an HTTP or network error |
| GET update `start_error`, `backup.error` | `update_backup.go`, a start that failed before the helper | our refusal, or a backup's error |
| GET update `blocked`, `update_managed` | `cmd/massimo/serve_brew_darwin.go:42`, `serve_packaged.go:29-41` | free English: Homebrew with HealthURL's error, apt, an apt source missing, a channel apt ignores |
| `update_no_health_url`'s `detail` | `internal/install/listen.go`, `readListen` | our "bad port", or `net.SplitHostPort`'s `*net.AddrError` |
| a server backup's and a copy's `error` | `internal/serverbackup/catalogue.go:469`, `:592`, `:948`, `:1002` | a make or a push error, a target's error, our "not on the target at its scan" |
| a job's steps' `error` | `serverbackups.go`, the job's outcomes | the same errors, live |
| a target test's `error` | `serverbackups.go`, the test | a target's error, live |
| a restore plan's `refused`, `env_refused`, `tls_refused`; a restore's `error` | `internal/serverbackup/restore.go`, `serverrestore.go`, `newbox.go` | a file not placed, the store's refusal, a restart that is needed |
| the restart's `refused[]` | `cmd/massimo/startchecks.go`, about 16 checks | the parsers' errors of the settings |
| a proxy listener's `error` | `runtimes.go`, `proxyFailure`, `proxyStatus` | a listen error: address in use, permission |
| a proxy's certificate `error` | `proxied.go:274-290` | a handshake or certificate error, our "the proxy presented no certificate" |

The log's lines and a command's steps carry codes already (ErrorCodes' Block 5).

### The classifier (Block 1)

`internal/cause` reads an error with `errors.Is` and `errors.As`
and gives a code and its params, or nothing:

- the network: `*net.DNSError` (the host), `syscall.ECONNREFUSED`,
  `EHOSTUNREACH` and `ENETUNREACH` (the address), a timeout (`net.Error`'s
  `Timeout`, `os.ErrDeadlineExceeded`, `context.DeadlineExceeded`);
- TLS: `x509.UnknownAuthorityError`, `x509.HostnameError`,
  `x509.CertificateInvalidError` (expired or not yet valid);
- HTTP: a status, through a typed error the HTTP clients of the server's own
  return, the sign-in refused for 401 and 403;
- the OS: `syscall.EADDRINUSE` (the address), `fs.ErrPermission`,
  `fs.ErrNotExist` (the path), `syscall.ENOSPC`;
- an address: `*net.AddrError`'s "missing port in address" and
  "too many colons in address".

Each gives the parameter `detail`, the error's English text.
The codes are listed in the package;
`internal/server` declares each as an `errorCode`, and `TestErrorCodes`
holds the list to the declarations, the six tables and the documents.
`internal/serverbackup` and `cmd/massimo` use the package too,
which is why it is not `internal/server`'s.

### The shape

- A kept error is the object of ErrorCodes' Block 5:
  `error`, `code`, `params` as siblings.
- A field that is a string beside other fields gains `<field>_code` and
  `<field>_params`, as `blocked` did (`check_error_code`, …),
  so that no client reading the string breaks.
- A cause inside one of our refusals is its nested `reason`,
  which `refusalParams` shows in the page's language already.

### The stored errors (Block 3, D3-A)

`server_backups.error` and `server_backup_copies.error`
(`docs/store.md`, migration 0103) hold the error's text.
The migration takes the next free number in `main`'s block
(0106 on 2026-11-30) and adds `error_code TEXT NOT NULL DEFAULT ''` and
`error_params TEXT NOT NULL DEFAULT '{}'` to each.
`massimo serverbackup list` keeps showing `error`.

### The leftovers (Block 6, D6-A)

- **An address the host does not carry.**
  A listen on it fails with `EADDRNOTAVAIL`, on Windows `WSAEADDRNOTAVAIL`
  (10049), which `internal/cause` does not know.
  A proxy listener on an address the host does not carry yet fails this way,
  one of the usual reasons it does not listen (`runtimes.go`, `proxyFailed`),
  so a new cause `address_not_available` shows there at once.
- **The settings file's own refusals** (`internal/env/dotenv.go`, `readFile`):
  a line that is not `KEY=VALUE`, a UTF-16 file or line (`env.ErrUTF16`),
  and a line too long to read (`bufio.ErrTooLong`).
  A reload that cannot read the file keeps such an error in `refused[]`
  (`cmd/massimo/reload.go`, `unreadable`, `server.NewRefusal`),
  which Maintenance's restart row shows.
- **A TLS certificate and key that do not load**
  (`internal/serve/tls.go`, `CheckTLS` → `certs.OpenFiles` → `certs.Load`,
  `tls.LoadX509KeyPair`):
  crypto/tls gives no typed errors.
  A key that does not match the certificate is told apart by its text,
  which a test pins; every other failure, a bad PEM among them, is one code
  with the error as its detail.
  The key's path stays a secret: `hideParams` names its variable instead.

### The classifier's limits (Block 7, D8-D)

- **GitHub's rate limit with a token** (`internal/update`, where it builds
  `cause.HTTPStatus`): a used-up token's request is answered 403 or 429 with
  `X-RateLimit-Remaining: 0`, or `Retry-After`,
  and a 403 then reads as `sign_in_refused`; it is `http_status` instead.
- **An address Windows blocks:** a listen answers `WSAEACCES`
  both for a port another program holds exclusively
  and for one Windows has reserved, and both read as
  `address_not_permitted`.
  A listen (`net.OpError.Op` "listen") then has the cause `address_blocked`,
  whose text names both; a dial keeps `address_not_permitted`.
- **A host that is down:** `EHOSTDOWN`, common on macOS, and Windows'
  `WSAEHOSTDOWN` (10064) have no cause; both are `host_unreachable`.
- **A certificate not valid yet further down the chain:**
  the system verifiers of Windows and macOS name the leaf,
  so an intermediate whose validity has not begun reads as expired.
  The handshake's `tls.CertificateVerificationError` carries the chain:
  with no certificate of it past its validity,
  one not yet valid makes the cause `tls_not_yet_valid`.

## Implementation Plan

Each block is a pull request onto `main`, branched from `origin/main`.
The deviations of a run go into one NOTE (AGENTS.md §5.4).
No test runs locally (the owner, 2026-11-28):
`make ui`, gofmt, vet ×3, `make ui-check` and the guidelines check do,
and CI runs the tests.
Placeholders only: `KEQ0000000`, `0a0101`, example hosts of RFC 2606.

### Block 1: Causes

- **Goal:**
  errors from outside our code classified by cause (D1-A).
- **Changes:**
  1. `internal/cause` (new): `Of(err) (Cause, bool)`,
     `Cause{Code string; Params map[string]any}`, the list of codes;
     the typed HTTP status error the server's HTTP clients wrap theirs in.
  2. `internal/server/errcodes_causes.go`:
     an `errorCode` for each, a helper that turns a classified error into
     a `failure` or a nested `reason`.
  3. `err.<code>` in the six tables, FR/IT/NL/PL machine-translated.
- **Tests:**
  `internal/cause`, a table of real errors made in the test
  (a refused dial on a closed loopback port, a `net.DNSError`,
  certificates made with `crypto/x509`, `os` errors on a temporary directory);
  `TestErrorCodes` holds the list to the declarations and tables.
- **Documents:**
  `docs/api-v1.md` "Errors" (a cause and its `detail`) and "Error codes".
- **CHANGELOG:**
  none: nothing is shown yet.
- **Commit:**
  `feat(api): Errors from outside the server are known by their cause`

### Block 2: Update

- **Goal:**
  the update view says each of its errors in the page's language (D5-A).
- **Changes:**
  1. `check_error` and `source_error` gain `_code` and `_params`, by cause.
  2. `start_error` and `backup.error` gain `code` and `params`:
     our refusal's, BlockedCauses' where it is one of its causes, else the
     cause's.
  3. `UpdateOptions.Managed` becomes an error, a cause each:
     Homebrew (HealthURL's refusal as its `reason`), apt,
     an apt source missing (the source), a channel apt ignores
     (suite, source, channel); `update_managed` refused with its cause's code.
  4. `install.readListen`'s "bad port" a sentinel with a code;
     `update_no_health_url`'s `detail` becomes its nested `reason`.
  5. The page's Software part through `refusalText`.
- **Tests:**
  the update's API tests assert each code; `cmd/massimo`'s for Managed;
  the UI tests of the Software part, in CI.
- **Documents:**
  `docs/api-v1.md`, the OpenAPI file, `docs/ui.md`.
- **CHANGELOG:**
  `Changed`: "The update's errors and why a package manager updates the
  server are said in the page's language."
- **Commit:**
  `feat(api): The update's errors carry their codes`

### Block 3: Backups

- **Goal:**
  the server backups' errors, stored and live, carry their codes (D3-A).
- **Changes:**
  1. A migration in `main`'s block: `error_code` and `error_params` on
     `server_backups` and `server_backup_copies`;
     `store.ServerBackup` and `ServerBackupCopy` with them.
  2. `internal/serverbackup`: a failed make, push or scan keeps its cause's
     code, or ours (a key missing, "not on the target at its scan").
  3. The API's backup and copy views, a job's steps,
     a target test's answer, a restore plan's `refused`, `env_refused`,
     `tls_refused` and a restore's `error` with `code` and `params`
     (`server_restore_needs_restart`, `server_restore_missing` and
     `server_restore_no_owner` reused).
  4. The page's server backups parts through `refusalText`;
     `massimo serverbackup list` keeps `error`.
- **Tests:**
  the store's migration and a row read back with its code across a restart,
  a row stored before without one; the catalogue's and the API's tests;
  the UI tests of the parts, in CI.
- **Documents:**
  `docs/store.md`, `docs/api-v1.md`, the OpenAPI file, `docs/ui.md`.
- **CHANGELOG:**
  `Changed`: "A server backup's, a copy's and a restore's errors are said
  in the page's language."
- **Commit:**
  `feat(api): The server backups' errors carry their codes, stored ones too`

### Block 4: Restart

- **Goal:**
  each start check's refusal carries a code (D2-A).
- **Changes:**
  1. `server.Refusal` gains `Code` and `Params`.
  2. `cmd/massimo/startchecks.go`: each check's refusal a code,
     its variable and its value as params, a secret's value never;
     a parser's error of a known kind through `internal/cause`.
  3. Maintenance's restart row through `refusalText`.
- **Tests:**
  `cmd/massimo`'s start checks, each refusal's code;
  `internal/server`'s GET restart; the UI tests of the row, in CI.
- **Documents:**
  `docs/api-v1.md` (`GET /api/v1/restart`), the OpenAPI file, `docs/ui.md`.
- **CHANGELOG:**
  `Changed`: "What the next start refuses of the settings is said in the
  page's language."
- **Commit:**
  `feat(api): The next start's refusals carry their codes`

### Block 5: System info

- **Goal:**
  the proxy listener's and the proxy certificate's errors carry codes.
- **Changes:**
  1. `proxyFailure`, `proxyStatus` and `proxyCert` gain `error_code` and
     `error_params`, by cause;
     "the proxy presented no certificate" a code of its own.
  2. System info's and the Cube form's lines through `refusalText`.
- **Tests:**
  the listener's and the certificate's tests assert the codes;
  the UI tests of System info and the Cube page, in CI.
- **Documents:**
  `docs/api-v1.md`, the OpenAPI file, `docs/ui.md`.
- **CHANGELOG:**
  `Changed`: "A proxy that does not listen, or whose certificate fails,
  says why in the page's language."
- **Commit:**
  `feat(api): The proxy's listener and certificate errors carry their codes`

### Block 6: Leftovers

- **Goal:**
  the three leftovers a user is likely to meet are said in the page's
  language (D6-A).
- **Changes:**
  1. `internal/cause`: `address_not_available` (param `address`),
     `EADDRNOTAVAIL` and Windows' 10049;
     its `errorCode` in `errcodes_causes.go`.
  2. `internal/env`: a sentinel for a line that is not `KEY=VALUE`, and the
     parser's errors with their path and line as a typed error,
     every text as before.
     `server.NewRefusal` gives them `settings_file_not_key_value`,
     `settings_file_utf16` and `settings_file_line_too_long`
     (params `path`, `line`).
  3. `internal/certs`: a pair that does not load as a typed error;
     `tlsRefusal` (`cmd/massimo/startchecks.go`) gives
     `start_tls_key_mismatch` or `start_tls_pair_unusable`
     (params the certificate's and the key's settings, `detail`).
  4. `err.<code>` in all six tables, FR/IT/NL/PL machine-translated.
- **Tests:**
  a listen on an address of RFC 5737 for `address_not_available`;
  the parser's three refusals; a key that does not match and a bad PEM,
  made in the test; each code at its refusal, and no secret in any param;
  all in CI.
- **Documents:**
  `docs/api-v1.md` "Error codes" and the restart's refusals; `docs/ui.md`.
- **CHANGELOG:**
  `Changed`: "An address that is not available, a settings file that cannot be
  read and a TLS pair that does not load are said in the page's language."
- **Commit:**
  `feat(api): An address not available, the file's refusals and a TLS pair`

### Block 7: Limits

- **Goal:**
  the four limits of the classifier mended (D8-D).
- **Changes:**
  1. `internal/update`: a rate-limited answer is no refused sign-in
     (a field of `cause.HTTPStatus` beside `Anonymous`).
  2. `internal/cause`: `address_blocked` for a listen's `WSAEACCES`;
     `EHOSTDOWN` and 10064 among the unreachable; the chain's validity for
     a certificate outside it.
  3. `address_blocked` declared in `errcodes_causes.go`,
     `err.address_blocked` in all six tables.
- **Tests:**
  each case in `internal/cause`'s tests, Windows' in its own file;
  `internal/update`'s rate-limited answers; all in CI.
- **Documents:**
  `docs/api-v1.md` "Error codes".
- **CHANGELOG:**
  `Changed`: "A used-up GitHub token, an address Windows blocks, a host that
  is down and a certificate not valid yet are said as such."
- **Commit:**
  `feat(api): A rate limit, a blocked address, a down host and a young chain`

Every block's **Verification,** each by its exit code:
`make ui`; `gofmt -l .` prints nothing;
`go vet ./... && GOOS=windows go vet ./... && GOOS=darwin go vet ./...`;
`make ui-check`; `GUIDELINES/shared/tools/check`;
the tests in CI.

## Proposed commit message

The plan's own, onto `main` (D4-A):
`chore(aps): +ErrorCauses v1.0`,
its trailer
`File-revision-v1: GUIDELINES/wip/2026-11-30_15-59_AP_ErrorCauses_error_causes_in_the_page_language.md::v1.0::2026-11-30::All::first revision`.

This revision: `chore(aps): +ErrorCauses v1.2`, with its trailer.
The retirement, the last commit of Block 7's pull request:
`chore(aps): -ErrorCauses`.

Blocks 1–7: as their **Commit** lines,
each with its Key changes, `For AP ErrorCauses v<X.Y>, Block <n>`
and `Assisted-by:` naming the model that built it.

## Change History

- v1.0 (2026-11-30): first revision, from the owner's "PLAN" on AP ErrorCodes'
  leftovers, D1-A to D5-A at the TL;DR gate and its EVALs,
  and "PLAN+ as recommended".
- v1.1 (2026-12-07): Block 6 for the leftovers a user is likely to meet,
  at the owner's "PLAN+ D6-A"; Blocks 1 to 5 merged.
- v1.2 (2026-12-08): Block 7 for the classifier's four rare limits,
  the fifth dropped (D8-D), at the owner's "PLAN++ D8-D";
  the plan retires with Block 7's pull request.
