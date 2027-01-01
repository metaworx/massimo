# Persistent storage for `massimo serve`

The design for the store the server keeps its own data in: what it is for,
the engine, where the file lives, what moves out of `.env`, the schema,
users and roles, the commands, the migration of an installed box,
the stages of the work and the decisions the owner takes before any code is written.
It follows section 4 of the proposal of 2026-11-05 and roadmap item 6;
docs/design.md sections 2, 6 and 7 are the frame.
Stages (a) to (c) shipped in v0.7.0-alpha.1 to v0.9.0-alpha.1,
and stages (d) and (e) are implemented (section 9);
the owner's decisions are listed in section 10, and the improvements left
for later in section 11. docs/server.md looks further ahead,
at encryption at rest, the public server and sync,
and says what version 1 prepares for them.

## 1. Why a store

Everything the server knows beyond the Cube's own data lives in one of two places today,
and both lose it:

- In `.env` (or `/etc/massimo/env`, `C:\ProgramData\Massimo\env`),
  read once at the start through `internal/env`,
  so every change needs an edit with root and a restart.
  Per Cube, from `env.go`: `MASSIMO_CUBE_<SN>_ADDRESS`, `_KEY`, `_IV`, `_PROXY`,
  `_PROXY_SERIAL`, `_IGNORE` (the hidden devices), `_NAME`,
  and `MASSIMO_CUBE_SN` for the commands.
  For the server: `MASSIMO_LISTEN`, `MASSIMO_API_TOKEN`, `MASSIMO_LOG`,
  `MASSIMO_UPDATE_REQUEST`, `MASSIMO_UPDATE_CHANNEL`, `MASSIMO_GITHUB_TOKEN`,
  and `MASSIMO_ENV_FILE` naming the file.
  `MASSIMO_UPDATE_CHANNEL` and `MASSIMO_GITHUB_TOKEN` are not in `env.Known`,
  so `massimo server settings` marks them as unknown names;
  that is a small bug to fix on the way.
- In the memory of the `serve` process, in `internal/server`:
  the last 500 events per Cube (`logSize`, `runtime.events`,
  what `GET …/log` and the UI's log view show),
  the Cubes discovery found (`Server.found`,
  the `foundCube` entries `GET /api/v1/cubes` lists with `"configured": false`),
  the devices that joined during the last pairing (`cubelan.InclusionState.Paired`),
  the lockout after wrong tokens (`authLimiter` in auth.go,
  from pull request #7), the stream tickets, the cached release check,
  and a Cube's `observed_since`.
  A restart, including the one every update does, empties all of it.

The UI's own settings (poll interval, expert mode, clock, language,
the Cube seen last, the token) are in the browser's `localStorage`, per browser,
so a phone and a laptop never agree,
and the colour schemes of the proposal's section 2 would join them there.

The features in the queue need something that outlives a restart and is editable
without root: Cube names, addresses and hidden devices edited in the UI;
found Cubes that stay found;
a log that survives an update and holds more than 500 lines;
a history of backups taken automatically;
users with roles instead of one token for everyone; and preferences per user.
The update helper already keeps two small files in `/var/lib/massimo`
and `/var/lib/massimo-update` (the request and `status.json`,
`internal/update/helper.go`); the store is the same idea for everything else,
in one file.

## 2. Engine

Three candidates, with the trade-offs as measured or as they follow from the code.
All numbers are stripped (`-s -w`), `CGO_ENABLED=0`,
`-trimpath` builds with Go 1.26.8, the release build's flags, on 2026-11-05;
`massimo` itself is 9.1 MB on linux/amd64 and 8.8 MB on linux/armv6 today.

### SQLite through `modernc.org/sqlite`

A translation of SQLite's C source to Go,
so it builds with `CGO_ENABLED=0` for every target `make cross` produces.
Checked: a minimal program using it cross-compiles on one machine for linux/armv6,
linux/arm64, darwin/arm64 and windows/amd64 without any C toolchain.

- Binary size: the minimal program is 6.6 MB against 1.6 MB for a program that
  only prints a line,
  so about 5 MB more per release binary on every target (6.5 MB on armv6 and arm64,
  6.4 MB on darwin/arm64, 6.5 MB on windows/amd64 for the same program).
  `massimo` would go from about 9 MB to about 14 MB.
  The Pi 1 downloads that once per update;
  the helper's test run of the new binary is unchanged.
- Dependencies: eight modules compiled in (`modernc.org/sqlite`,
  `modernc.org/libc`, `modernc.org/mathutil`, `modernc.org/memory`,
  `github.com/remyoudompheng/bigfft`, `github.com/dustin/go-humanize`,
  `github.com/google/uuid`, `golang.org/x/sys`,
  the last one already ours) and two more indirect in `go.mod` (`mattn/go-isatty`,
  `ncruces/go-strftime`) against the two of today. govulncheck in CI covers them;
  the review's "standard library first" rule gets its first large exception,
  which this document is the place to record.
- Go version: `modernc.org/sqlite` v1.61.1 declares `go 1.26.0`,
  so `go.mod` must rise from 1.24 to 1.26 (an older release of the module may
  declare less; to check when the stage starts).
  CI already pins 1.26 and the handover lists the rise as a follow-up anyway
  (for `x/sys` ≥ 0.44).
- Speed: slower than C SQLite, a few times on small statements.
  The server writes a few thousand rows a day and reads a page of the log now and then;
  on the Pi 1 that is nothing.
  Measured on 2026-11-09 (section 5, `events`):
  the writer's batch of 100 events takes 0.15 s on the Pi 1;
  a page of errors, which read all of 90,000 events, took 5 to 16 s there,
  and since migration 0011's index of the warnings 1.7 s.
- Queries: real SQL, so the log can be paged and filtered by time,
  kind and device, the audit by user, the backups listed and pruned by age,
  all in the engine with indexes; retention is one `DELETE`.
- The server mode of design.md (PostgreSQL,
  many tenants) gets the same schema with another driver;
  the SQL stays in the common subset (section 5).
  Tenancy is a file per tenant, not a column (section 5, docs/server.md),
  so design.md section 6's `tenant_id` lives in the server's account database,
  not here.
- One file to copy for a backup of the server itself, and a format
  every tool can open (`sqlite3 massimo.db`), which matters for the
  support bundle and the export of design.md section 7.

### `go.etcd.io/bbolt` with files

A key-value store in one file, pure Go, transactional.

- Binary size: 2.0 MB for the minimal program, so about 0.4 MB more;
  one module (`x/sys` is already there); declares `go 1.25`.
- No queries: buckets and byte keys.
  Settings, Cubes, users, tokens and preferences fit (one bucket each,
  JSON values), the log and the audit do not:
  paging by time and filtering by device means designing key prefixes and scanning,
  retention means iterating,
  and every question the UI asks later ("the setpoint changes of this room last
  week") is code instead of a query.
  The proposal's answer, the log and the backups as files next to the database,
  means three formats (bbolt, JSON lines with their own rotation,
  backup files with their own listing) where SQLite has one.
- No path to PostgreSQL: the server mode would be a second
  implementation of the whole store, not another driver.

### A JSON state file

Read at the start, written atomically on change,
like the update helper's `status.json`.

- No dependency at all and no binary growth.
- Enough for settings, Cube entries and a handful of users and preferences,
  read and written as a whole.
  Not for a log of tens of thousands of rows (every append rewrites the file),
  not for a backup history,
  not for anything two processes touch (`massimo user add` while `serve` runs).
  It would be replaced within two stages.

### Recommendation

SQLite through `modernc.org/sqlite`.
The costs are a bigger binary (5 MB), a dependency tree of ten modules,
and Go 1.26; the gain is that every feature in the queue is a table and a query,
that `massimo user add` can run beside the server,
that one file carries everything the box knows,
and that the server mode is a driver away. bbolt is the right answer for a
program that never asks questions of its data; the log view already does.

Either way the engine sits behind `internal/store`:
a `Store` type with methods per concern (`Cubes`, `Settings`, `Users`, `Tokens`,
`Preferences`, `Events`, `Audit`,
`Backups`) and plain Go types in the signatures,
no `database/sql` outside the package,
so the server and the commands never see the engine.
Tests of the store run against a temporary file;
tests of the server get a store in a temporary directory next to the fake Cube,
as today they get the fake Cube.

## 3. Location

One file, `massimo.db`, in the data directory.
SQLite in WAL mode keeps `massimo.db-wal` and `massimo.db-shm` next to it while
the server runs;
they belong to the database and are copied with it or not at all (a copy of the
`.db` alone while the server runs can miss the last transactions;
`massimo server backup <file>`, stage (a),
writes a consistent copy with SQLite's `VACUUM INTO`,
to a temporary file renamed into place once complete,
so that a crash leaves the file empty, never a partial database).
A clean stop of `serve` brings the WAL into `massimo.db` before it closes the
store (`PRAGMA wal_checkpoint(TRUNCATE)`, which also runs while another program
has the file open, where SQLite's own checkpoint at the last close does not)
and logs `store closed`, or why the file alone is behind;
`Store.Checkpoint` does the same for the running server.
A process that is killed leaves the WAL beside the file, its data safe,
and the next open reads it:
binaries before v0.10.0-alpha.1 ended so on SIGTERM and at a Windows service stop,
which is why a box updated from them kept `massimo.db` at the size it was created
with until its first clean stop.

| Where | Data directory | Who | Mode |
|---|---|---|---|
| Linux service (`massimo service install`) | `/var/lib/massimo` | user `_massimo` | directory 0750 (`StateDirectory=massimo`, `StateDirectoryMode=0750`), file 0600 |
| macOS LaunchDaemon | `/var/lib/massimo` | user `_massimo` | directory 0750 (`install.StateDir`), file 0600 |
| Windows service | `C:\ProgramData\Massimo` | LocalSystem | the directory's ACL: SYSTEM and Administrators only (`winSettings`) |
| A command as `_massimo` (Linux, macOS) | `/var/lib/massimo`, unless `-env`, `-data` or `MASSIMO_DATA` | user `_massimo` | as the services' |
| Terminal run | the current directory, or `-data <dir>` | the user | file 0600 |

These are the directories the installers create today (`internal/install`:
`StateDirectory=massimo` in the systemd unit, `StateDir` on macOS,
`WinPaths.DataDir` on Windows) and the systemd unit's `WorkingDirectory`;
the update request already lives there on Linux and macOS.
`ProtectSystem=strict` in the unit leaves exactly that directory writable,
so no unit change is needed for the file to be created.

The data directory is a global option like `-env`: `massimo -data
<dir> serve …`, default `MASSIMO_DATA`, else the current directory;
for the service user, the owner of `/etc/massimo/env`, without `-env`,
`/var/lib/massimo` and that settings file alone (`useServiceDefaults`).
The installers pass it explicitly in the unit,
the plist and the Windows service arguments (`ServiceArgs`),
so nothing depends on the working directory;
a Windows service runs in `System32`, so there the default is not usable,
and a binary updated by hand before `install` has written the new arguments
falls back to `%ProgramData%\Massimo` when it runs as a service (`svc.IsWindowsService`,
which `service_windows.go` already asks).
`massimo server settings` prints the data directory and whether the database exists.

The file is created by the server with mode 0600 (SQLite creates it with 0644
less the umask,
so the store creates the empty file itself first and opens it after) and the WAL
and SHM files inherit the database's mode.
Nothing in the store is a secret in version 1 except the token hashes and the
password hashes, but the log and the audit hold device names,
temperatures and who did what, which are personal data (design.md section 6).
Since then it holds sealed secrets too (section 4).

Settings of the engine: `journal_mode=WAL` (readers do not block the writer,
and the `user` commands can run beside the server),
`synchronous=NORMAL` (a power cut loses at most the last transactions,
never the file; the SD card of a Pi 1 is the reason not to use `FULL`),
`busy_timeout=5000`, `foreign_keys=ON`,
one writing connection (`SetMaxOpenConns(1)` is enough at this load and avoids
`SQLITE_BUSY` inside one process).
Event rows are written by one goroutine in batches (every second or every 100 events),
so a burst after a reconnect is one transaction, not hundreds.

## 4. What moves out of `.env`, what stays

Stays in `.env`, because it is needed before the store is open,
or is a secret that the owner sets
(the secrets the server makes or takes in are sealed in the store, section 6):

| Variable | Why it stays |
|---|---|
| `MASSIMO_LISTEN`, `-listen` | the API's address, needed to start; changing it is a restart anyway |
| `MASSIMO_TLS`, `MASSIMO_TLS_CERT`, `MASSIMO_TLS_KEY`, `MASSIMO_TLS_NAMES`, `MASSIMO_LOCAL_NAMES`, `MASSIMO_HSTS`, `MASSIMO_ACME_EMAIL`, `MASSIMO_ACME_DIRECTORY`, `MASSIMO_TLS_HTTP`, `MASSIMO_ACME_DNS_HOOK`, `-tls`, `-tls-cert`, `-tls-key`, `-tls-names`, `-local-names`, `-hsts`, `-acme-email`, `-acme-directory`, `-tls-http`, `-acme-dns-hook` | the listener's TLS, needed to start; `massimo service install -tls …` writes them; the owner's files live beside this one, the box's CA and server certificate and the ACME account and certificates in the data directory's `tls/` |
| `MASSIMO_LOG`, `-log` | opened before anything else, and the place errors of the store itself go |
| `MASSIMO_LOG_LEVEL`, `-log-level` | the level of that log, set before the store opens, whose own lines are logged at it |
| `MASSIMO_API_TOKEN`, `-token` | a secret; becomes the owner's API key (section 6) and keeps working as today |
| `MASSIMO_CUBE_<SN>_KEY`, `_IV` | read by nothing since AP PortalDrop: the portal commands are gone, kept on the branch `archive/portal`; a line left is named as ignored |
| `MASSIMO_DATA`, `-data` | names the store |
| `MASSIMO_ENV_FILE`, `-env` | names the file |
| `MASSIMO_UPDATE_REQUEST`, `MASSIMO_UPDATE_CHANNEL`, `MASSIMO_GITHUB_TOKEN` | the update helper's contract with root and a secret |
| `MASSIMO_REBOOT`, `-allow-reboot` | the owner's switch for the reboot of the computer, which the API must not be able to turn on (`docs/api-v1.md`, "GET /api/v1/reboot, …") |
| `MASSIMO_ANNOUNCE`, `-announce` | the announcement on the LAN by mDNS, which goes with the listener and starts with it, over the setting `announce` where given (docs/admin/server.md, "The announcement on the LAN") |
| `MASSIMO_COMMON_PASSWORDS`, `-common-passwords` | the switch of the refusal of common passwords, on without it, which the API must not be able to turn off; `massimo user` reads the variable too (docs/admin/server.md, "Common passwords") |
| `MASSIMO_ALLOWED_HOSTS` | the names an open server answers to besides its own (docs/api-v1.md, "Authentication"), read by the listener before the store matters |
| `MASSIMO_PUBLIC_URL` | the announcement's `url`, where the clients reach the API, before the address the trusted reverse proxy serves it at (docs/admin/server.md, "The announcement on the LAN"); the link that adds the server to the app carries it, else the one host `MASSIMO_PROXY_CERTS` names (docs/reverse-proxy.md) |
| `MASSIMO_LAN_ADDRESSES`, `MASSIMO_PROXY_LAN_ADDRESS` | the box's and the reverse proxy's addresses in the home network, which the box tells signed-in users (docs/api-v1.md, "GET /api/v1/app-link"); settings of the file, never of the store, so that no account can point an app elsewhere |
| `MASSIMO_CUBE_SN` | selects a Cube for the commands, which do not open the store |

Moves into the store, editable in the UI and through the API afterwards:

| Variable | Store |
|---|---|
| `MASSIMO_CUBE_<SN>_ADDRESS` | `cubes.address`; an empty address with `follow_discovery` is today's "configured by serial only" |
| `MASSIMO_CUBE_<SN>_PROXY` | `cubes.proxy_address` (the listener of the server for that Cube) |
| `MASSIMO_CUBE_<SN>_PROXY_SERIAL` | `cubes.proxy_serial` |
| `MASSIMO_CUBE_<SN>_IGNORE` | `cubes.hidden`, a JSON list of radio addresses |
| `MASSIMO_CUBE_<SN>_NAME` | `cubes.name` |
| the found Cubes | rows in `cubes` with `configured = 0` |
| the event ring | `events` |
| the lockout | `auth_failures` |
| the plain forms (`MASSIMO_CUBE_ADDRESS` with one Cube, `-addr`) | a row whose serial is filled in when the Cube reports it, as `serveTargets` handles it today |

New in the store, with no `.env` counterpart: the server's settings (`settings`:
the stale threshold `view.StaleAfter`, the poll and refresh intervals,
the discovery interval, the log retention, the backup retention;
the flags keep working and win for one run), users, tokens, preferences,
the audit and the backup history.

### Seeding and precedence

At every start, after the migrations, the server reads `.env` as it
does today and compares it with the store:

1. A Cube that has `.env` lines (`_ADDRESS`,
   or `_NAME` or `_PROXY` without an address,
   the same rule as `serveTargets`) and no row in `cubes` is added from those lines,
   with `source = 'env'`, and logged: `cube added from the settings file`,
   with the serial and the file.
   This is the seeding on the first start,
   and it is also the fallback for a Cube added to the file by hand later:
   the file keeps working as a way to add a Cube.
2. A Cube that has a row is served from the row.
   Its `.env` lines, if any, are compared;
   a line whose value differs from the row is logged once at the start
   (`settings file differs from the store, the store wins`,
   with the variable name and both values,
   except that keys are never logged) and shown in Settings → Cubes as a notice
   on that Cube with a button "Take the value from the file".
   The store wins because the UI edited it on purpose; a stale line in
   the file is the expected state on a box that was migrated and
   never had its file cleaned.
   The plain lines (`MASSIMO_CUBE_ADDRESS` and the other plain forms,
   with no line of a serial) are the Cube's that `seed.plain_serial` names,
   compared with its row in the same way.
   The server sets it when the plain Cube first reports its serial,
   and the start when a configured row's address is the plain address
   (the same host whatever its case, an IPv6 zone in its own case,
   the same port, `62910` where one gives none),
   or, where no row's is as written, when a row at the same port has a host
   with an IP address of the plain host's: a host name and an IP of one Cube.
   Where several rows have one, none is tied, and the log names them.
   The start looks each name up once, all of them within 2 s,
   and a lookup that fails or does not answer in time ties nothing;
   `massimo server settings` shows the tie the same way.
   Two runtimes would dial one Cube, which serves one client.
   The log then says that the plain lines are that Cube's;
   the start's line names its row's address beside the plain one.
3. Keys and IVs came from `.env` by serial in every case,
   for the portal commands, which are gone since AP PortalDrop.
4. `-addr` and `-sn` on the command line work as today for one run and write nothing.

What the user sees: the first start after the update logs the store's creation,
the migration to version 1, the Cubes seeded and the owner created (section 6),
one line each.
Settings → Cubes shows every Cube with its source (file or UI), its values,
and the notice of a difference.
`massimo server settings` prints, next to each variable,
whether the store has a row for that Cube and which value is in effect.

Version 1 kept every secret in the file.
Since then the store holds secrets too (the push key,
providers' client secrets, second factors, setup codes,
backup targets' secrets),
each sealed with a key derived from `identity.key`, not from `.env`;
the key file lies beside the store ("The key file"),
so a copy of `massimo.db` alone does not open them.

## 5. Schema, version 1

As SQLite would take it.
The listing below is the readable one, and leaves some columns out;
`internal/store/migrations/store.sql` is the complete schema at the latest version,
as the migrations leave an empty file ("Migrations", below).
Times are `TEXT` in RFC 3339 with the `Z` suffix (sortable,
no time zone surprises on the Pi); JSON documents are `TEXT`;
booleans are `INTEGER` 0 or 1; identifiers are the rowid.
The dialect stays in the subset PostgreSQL takes with mechanical changes
(`INTEGER PRIMARY KEY`, with `AUTOINCREMENT` or without, to identity columns,
`TEXT` times to `timestamptz`,
JSON `TEXT` to `jsonb`), so the server mode is a second migration directory,
not a second schema.
There is no `tenant_id` and no `tenants` table (decided 2026-11-06,
against design.md section 6's "from day one"): a store is one tenant's,
on a box by nature and on the portal tier as one file per tenant (docs/server.md),
so a tenant column inside the file would be the same value on every row.
The server's account database, where tenants matter, has its own schema.
The file knows whose it is by `tenant.id`, a UUID in `settings`,
seeded at the first start next to `node.id`.

```sql
CREATE TABLE schema_version (
    version    INTEGER NOT NULL,   -- the migration applied
    min_reader INTEGER NOT NULL,   -- the oldest schema version a binary may be built for and still open this file
    applied_at TEXT    NOT NULL,
    applied_by TEXT    NOT NULL    -- the massimo version string
);

CREATE TABLE roles (
    id         INTEGER PRIMARY KEY,
    uuid       TEXT    NOT NULL UNIQUE,       -- migration 0024: it replicates
    key        TEXT    NOT NULL,              -- 'owner', 'manager', 'operator', 'guest', 'viewer', 'integration', or the key of a created role
    name       TEXT    NOT NULL DEFAULT '',   -- display name; '' shows the key's translated default
    builtin    INTEGER NOT NULL DEFAULT 0,    -- 1: seeded; owner is builtin and immutable
    disabled   INTEGER NOT NULL DEFAULT 0,
    guest      INTEGER NOT NULL DEFAULT 0 CHECK (guest = 0 OR key NOT IN ('owner', 'integration')),  -- migration 0405: 1, a user of the role is always scoped (D42-A); seeded on the built-in guest
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL,
    updated_by INTEGER REFERENCES users (id),
    created_by INTEGER REFERENCES users (id)
);
-- migration 0024: the key unique among the roles not removed (UNIQUE (key) before)
CREATE UNIQUE INDEX roles_key ON roles (key) WHERE deleted_at IS NULL;

CREATE TABLE role_capabilities (
    role_id    INTEGER NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    capability TEXT    NOT NULL,              -- a capability's key (section 6)
    PRIMARY KEY (role_id, capability)
);

CREATE TABLE capabilities_disabled (
    capability  TEXT    NOT NULL,
    disabled_at TEXT    NOT NULL,
    disabled_by INTEGER REFERENCES users (id),
    PRIMARY KEY (capability)
);

CREATE TABLE capabilities_second_factor (    -- migration 0202: the capabilities that need a second factor
    capability TEXT    NOT NULL,
    set_at     TEXT    NOT NULL,
    set_by     INTEGER REFERENCES users (id),
    PRIMARY KEY (capability)
);

CREATE TABLE users (
    id            INTEGER PRIMARY KEY,
    name          TEXT    NOT NULL,              -- the login name, lower case, 1 to 254 (below)
    display_name  TEXT    NOT NULL DEFAULT '',
    password_hash TEXT    NOT NULL DEFAULT '',   -- argon2id in PHC string form; '' = no password login (keys only)
    role_id       INTEGER NOT NULL REFERENCES roles (id),
    integration_id INTEGER REFERENCES integrations (id),  -- migration 0024: the integration whose user it is
    disabled      INTEGER NOT NULL DEFAULT 0,
    expires_at    TEXT,                          -- guests: disabled from this time on
    invited_by    INTEGER REFERENCES users (id),
    created_at    TEXT    NOT NULL,
    updated_at    TEXT    NOT NULL,
    updated_by    INTEGER REFERENCES users (id),
    last_login_at TEXT,
    provider_2fa  INTEGER NOT NULL DEFAULT 0,    -- migration 0202: 1 where a sign-in through a provider asks the second factor
    factor_begun  INTEGER NOT NULL DEFAULT 0,    -- migration 0202: 1 once a factor or one-time code was made, or a password removed
    password_changed_at TEXT,                    -- migration 0203: when the password was last set; NULL for none, or one set before 0203
    bound_by_maker INTEGER NOT NULL DEFAULT 0,   -- migration 0405: 1, made by a scoped user; the maker's scope bounds this one's (P4)
    scoped        INTEGER NOT NULL DEFAULT 0,    -- migration 0405: 1 once the user held a stay row, and until Store.ClearScoped (D56-A)
    lang_seen     TEXT    NOT NULL DEFAULT '',   -- migration 0601: the language the last sign-in asked for; '' for none
    email         TEXT    NOT NULL DEFAULT '',   -- migration 0603: the verified e-mail address, the one in effect; lower case, '' for none
    email_verified_at TEXT,                      -- migration 0603: when it was verified
    email_pending TEXT    NOT NULL DEFAULT '',   -- migration 0603: an address set and not yet verified
    email_old     TEXT    NOT NULL DEFAULT '',   -- migration 0603: the verified address before a change or a removal
    email_old_until TEXT,                        -- migration 0603: until when email_old counts, 7 days; NULL while set back
    email_removed INTEGER NOT NULL DEFAULT 0,    -- migration 0604: 1, the address was removed and none set since
    email_changed_at TEXT,                       -- migration 0605: when the address in effect last changed
    email_identity INTEGER,                      -- migration 0606: the identity that verified email; NULL for a link
    email_release_due INTEGER NOT NULL DEFAULT 0, -- migration 0608: 1, email_old is still to be mailed its release link
    email_old_identity INTEGER,                  -- migration 0609: the identity that verified email_old; NULL for a link
    factor_asked_at TEXT,                        -- migration 0610: when a reset of the factor was last asked for
    password_mail_from TEXT                      -- migration 0611: from when the password counts for the sensitive mail settings
);
-- migration 0024: the name unique among the users not removed (UNIQUE (name) before)
CREATE UNIQUE INDEX users_name ON users (name) WHERE deleted_at IS NULL;

CREATE TABLE user_bounds (                   -- migration 0405: the last scope of a maker, copied for each user it bounds (Q1)
    user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    room_uuid  TEXT    NOT NULL,             -- a room's uuid, held across restore scopes
    created_at TEXT    NOT NULL,
    PRIMARY KEY (user_id, room_uuid)
);

CREATE TABLE user_factors (                  -- migration 0201: a user's second factor, one at most
    id           INTEGER PRIMARY KEY,
    uuid         TEXT    NOT NULL UNIQUE,
    user_id      INTEGER NOT NULL UNIQUE REFERENCES users (id) ON DELETE CASCADE,
    kind         TEXT    NOT NULL CHECK (kind IN ('totp')),
    secret       TEXT    NOT NULL,           -- the codes' secret, sealed, the row's uuid its additional data
    recovery_key TEXT    NOT NULL,           -- 32 random bytes the recovery codes are kept under, sealed as secret
    last_step    INTEGER NOT NULL DEFAULT 0, -- the newest time step a code was taken for
    failures     INTEGER NOT NULL DEFAULT 0, -- wrong codes in a row; at 30 recovery codes alone
    created_at   TEXT    NOT NULL,
    version      INTEGER NOT NULL DEFAULT 1,
    origin       TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE recovery_codes (                -- migration 0201
    user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    mac     TEXT    NOT NULL,                -- HMAC-SHA-256 of the code under the factor's recovery_key, hex
    used_at TEXT,                            -- NULL until the code is taken
    PRIMARY KEY (user_id, mac)
);

CREATE TABLE setup_codes (                   -- migration 0202: a user's one-time code, one at most
    user_id           INTEGER PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    uuid              TEXT    NOT NULL UNIQUE,      -- names this one code
    key               TEXT    NOT NULL,             -- 32 random bytes the code is kept under, sealed, the uuid its additional data
    mac               TEXT    NOT NULL,             -- HMAC-SHA-256 of the code under key, hex
    expires_at        TEXT    NOT NULL,
    failures          INTEGER NOT NULL DEFAULT 0,   -- wrong codes in a row
    at_sign_in        INTEGER NOT NULL DEFAULT 0,   -- 1: the password signs in only with it
    replaces_password INTEGER NOT NULL DEFAULT 0,   -- 1: it stands in place of the password
    created_at        TEXT    NOT NULL
);

CREATE TABLE tokens (
    id             INTEGER PRIMARY KEY,
    user_id        INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind           TEXT    NOT NULL CHECK (kind IN ('session', 'api')),
    hash           TEXT    NOT NULL UNIQUE,      -- SHA-256 of the token, hex; the token itself is never stored; a new secret keeps the old one in a revoked row (AP KeyLife, Block 5)
    label          TEXT    NOT NULL DEFAULT '',  -- 'MASSIMO_API_TOKEN', 'Loxone', 'Firefox on the laptop'
    created_at     TEXT    NOT NULL,
    expires_at     TEXT,                         -- sessions: moved on every use; API keys: the end date, NULL for none (AP KeyLife, Block 4)
    last_used_at   TEXT,
    last_used_from TEXT    NOT NULL DEFAULT '',  -- the client's address
    deleted_at     TEXT,                         -- revoked; revoked_at until migration 0024 (D7)
    parent_id      INTEGER,                      -- migration 0025: the key a session was made from; NULL for a sign-in's and for a key
    revoke_hash    TEXT,                         -- migration 0100: SHA-256 of the token's revoke code, hex; NULL where the store never held the secret
    made_by        INTEGER,                      -- migration 0101: the API key that made a key; NULL for every other token
    idle_exempt    INTEGER NOT NULL DEFAULT 0,   -- migration 0102: 1 for an API key kept from the idle limit (auth.key_idle_days)
    secret_at      TEXT,                         -- migration 0106: when an API key last took a new secret; NULL until it takes one
    allowed_from   TEXT,                         -- migration 0108: an API key's addresses and CIDR ranges, comma-joined; NULL for anywhere
    manages_users  INTEGER NOT NULL DEFAULT 0,   -- migration 0109: 1 for a key held to addresses that manages other users without the password
    bind_key       TEXT,                         -- migration 0200: the public key of the phone an API key is bound to, an SPKI in base64url, P-256; NULL for every other token
    refused_from   TEXT,                         -- migration 0200: the address of the key's last refused request, its session's included; NULL until one
    refused_at     TEXT,                         -- migration 0200: the time of that request, written at most once a minute per key
    factor         INTEGER NOT NULL DEFAULT 0,   -- migration 0201: 1 for a token that gave a second factor, 0 else
    handover_hash  TEXT,                         -- migration 0204: SHA-256 of a session's handover token, hex; NULL while it holds none
    handover_expires_at TEXT,                    -- migration 0204: when that token ends; NULL with it
    handed_over    INTEGER NOT NULL DEFAULT 0    -- migration 0204: 1 for a session an exchange made, which gets no handover token; 2 for the session an exchange ended (Block 17: it is revoked in the same transaction)
);
CREATE INDEX tokens_user ON tokens (user_id);
CREATE INDEX tokens_parent ON tokens (parent_id) WHERE parent_id IS NOT NULL;  -- migration 0025
CREATE UNIQUE INDEX tokens_revoke ON tokens (revoke_hash) WHERE revoke_hash IS NOT NULL;  -- migration 0100
CREATE INDEX tokens_made_by ON tokens (made_by) WHERE made_by IS NOT NULL;  -- migration 0101
CREATE UNIQUE INDEX tokens_handover_hash ON tokens (handover_hash) WHERE handover_hash IS NOT NULL;  -- migration 0204

CREATE TABLE settings (
    key        TEXT    NOT NULL,   -- 'stale_after', 'poll_interval', 'log.keep_days', 'backups.keep_days_auto', 'auth.key_idle_days', …
    value      TEXT    NOT NULL,   -- JSON: a string, a number or a document
    updated_at TEXT    NOT NULL,
    updated_by INTEGER REFERENCES users (id),
    PRIMARY KEY (key)
);

CREATE TABLE cubes (
    id                 INTEGER PRIMARY KEY,
    serial             TEXT    NOT NULL,              -- upper case, as printed on the Cube
    configured         INTEGER NOT NULL DEFAULT 1,    -- 0: found by discovery, not served
    name               TEXT    NOT NULL DEFAULT '',
    address            TEXT    NOT NULL DEFAULT '',   -- host[:port]; '' with follow_discovery: from discovery
    follow_discovery   INTEGER NOT NULL DEFAULT 0,    -- the address follows the Cube's discovery answers
    proxy_address      TEXT    NOT NULL DEFAULT '',   -- the server's listener for this Cube, host[:port]; '' = none
    proxy_serial       TEXT    NOT NULL DEFAULT '',   -- the serial used in discovery replies; '' = the Cube's
    proxy_virtual      INTEGER NOT NULL DEFAULT 0,    -- migration 0024, cube_options before: the proxy shows the virtual wall thermostats
    proxy_enabled      INTEGER NOT NULL DEFAULT 1,    -- migration 0404: the Cube's proxy switch; its listener runs only where this and the setting proxy.enabled are on
    hidden             TEXT    NOT NULL DEFAULT '[]', -- JSON list of radio addresses, as _IGNORE
    source             TEXT    NOT NULL DEFAULT 'env' CHECK (source IN ('env', 'ui', 'discovery', 'flag')),
    -- what discovery reported last, for GET /api/v1/cubes
    mac                TEXT    NOT NULL DEFAULT '',
    rf_address         TEXT    NOT NULL DEFAULT '',
    firmware           TEXT    NOT NULL DEFAULT '',
    tz_rules           TEXT    NOT NULL DEFAULT '',   -- migration 0402: the Cube's last zone rules, JSON {"winter": …, "summer": …}; '' none
    discovered_address TEXT    NOT NULL DEFAULT '',
    first_seen         TEXT,
    last_seen          TEXT,
    created_at         TEXT    NOT NULL,
    updated_at         TEXT    NOT NULL,
    updated_by         INTEGER REFERENCES users (id)
);
-- migration 0024: the serial unique among the Cubes not removed
-- (StoreRaise.D11-A; UNIQUE (serial) before)
CREATE UNIQUE INDEX cubes_serial ON cubes (serial) WHERE deleted_at IS NULL;

CREATE TABLE preferences (
    user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    key        TEXT    NOT NULL,   -- 'scheme' (the massimo-scheme/1 document), 'ui' (poll, expert, clock, language), 'notify'
    value      TEXT    NOT NULL,   -- JSON
    updated_at TEXT    NOT NULL,
    PRIMARY KEY (user_id, key)
);

CREATE TABLE push_subscriptions (            -- migration 0010
    id         INTEGER PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_id   INTEGER NOT NULL REFERENCES tokens (id) ON DELETE CASCADE,  -- the session or key that subscribed
    endpoint   TEXT    NOT NULL UNIQUE,      -- the push service's URL
    p256dh     TEXT    NOT NULL,             -- the subscriber's keys, base64url (RFC 8291)
    auth       TEXT    NOT NULL,
    label      TEXT    NOT NULL DEFAULT '',
    created_at TEXT    NOT NULL,
    last_ok_at TEXT,                         -- the last message the push service took
    failures   INTEGER NOT NULL DEFAULT 0,   -- failed deliveries since then
    identity_id INTEGER REFERENCES user_identities (id) ON DELETE CASCADE,  -- migration 0104: made through an integration for one of its users, the identity; NULL for every other
    instance_id TEXT    NOT NULL DEFAULT ''  -- migration 0104: the installation id of that call
);
CREATE INDEX push_subscriptions_identity ON push_subscriptions (identity_id);  -- migration 0104

CREATE TABLE rooms (                         -- migration 0017
    id          INTEGER PRIMARY KEY,
    uuid        TEXT    NOT NULL UNIQUE,     -- the room's uid in the API (room_uid)
    cube_id     INTEGER NOT NULL REFERENCES cubes (id) ON DELETE CASCADE,
    room_id     INTEGER NOT NULL,            -- the Cube's room number
    temp_method TEXT    NOT NULL DEFAULT 'median',  -- median or mean: a room without a wall thermostat
    rf_address  TEXT    NOT NULL DEFAULT ''  -- the virtual wall thermostat's address; '' its room number
);
CREATE UNIQUE INDEX rooms_room ON rooms (cube_id, room_id) WHERE deleted_at IS NULL;

CREATE TABLE devices (                         -- migration 0400: one row per device life
    id          INTEGER PRIMARY KEY,
    uuid        TEXT    NOT NULL UNIQUE,       -- a UUIDv8 of the device's keyed part and its life, the life's id in the API
    device_key  BLOB    NOT NULL,              -- 8 bytes: HMAC-SHA-256(tenant.id, serial), cut to 60 bits
    key_tenant  TEXT    NOT NULL DEFAULT '',   -- the tenant.id the key was made with, so a restore onto a box with another one still matches
    life        INTEGER NOT NULL DEFAULT 0,    -- 0, 1, 2, … on one Cube
    serial      TEXT    NOT NULL DEFAULT '',   -- the device's serial number, as the Cube reports it
    rf_address  TEXT    NOT NULL DEFAULT '',   -- the device's radio address, 6 hex digits
    type        TEXT    NOT NULL DEFAULT '',   -- the device's type, as the Cube reports it
    cube_name   TEXT    NOT NULL DEFAULT '',   -- the last name the Cube held for it
    cube_id     INTEGER NOT NULL REFERENCES cubes (id) ON DELETE CASCADE,
    room_id     INTEGER REFERENCES rooms (id) ON DELETE SET NULL,  -- the room now; NULL: none
    started_at  TEXT    NOT NULL,              -- the life's first sighting
    ended_at    TEXT,                          -- the life's end; NULL: live
    provisional INTEGER NOT NULL DEFAULT 0,    -- 1: a re-pairing not yet answered
    merged_into INTEGER REFERENCES devices (id) ON DELETE SET NULL, -- Block 2: a provisional life revived into an ended one
    replaces_id INTEGER REFERENCES devices (id) ON DELETE SET NULL, -- Block 2: a successor with another serial
    created_at  TEXT    NOT NULL,
    updated_at  TEXT    NOT NULL,
    updated_by  INTEGER REFERENCES users (id),
    version     INTEGER NOT NULL DEFAULT 1,
    deleted_at  TEXT,
    origin      TEXT    NOT NULL DEFAULT '',
    replaced_as TEXT    NOT NULL DEFAULT ''    -- migration 0401: how a replacement ended the life: ended, hidden, room0, remove
);
CREATE UNIQUE INDEX devices_life ON devices (cube_id, device_key, life) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX devices_replaces ON devices (replaces_id) WHERE replaces_id IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX devices_key ON devices (device_key);
CREATE UNIQUE INDEX devices_rf ON devices (cube_id, rf_address) WHERE ended_at IS NULL AND merged_into IS NULL AND deleted_at IS NULL;

CREATE TABLE apartments (                      -- migration 0402
    id         INTEGER PRIMARY KEY,
    uuid       TEXT    NOT NULL UNIQUE,        -- the apartment's id in the API
    key        TEXT    NOT NULL,               -- for people, in the routes; unique among the rows not removed
    name       TEXT    NOT NULL DEFAULT '',
    time_zone  TEXT    NOT NULL DEFAULT '',        -- a zone's name or a fixed offset; '': the server's setting
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL,
    updated_by INTEGER REFERENCES users (id) ON DELETE SET NULL,
    version    INTEGER NOT NULL DEFAULT 1,
    deleted_at TEXT,
    origin     TEXT    NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX apartments_key ON apartments (key) WHERE deleted_at IS NULL;

CREATE TABLE apartment_rooms (                 -- migration 0402
    apartment_id INTEGER NOT NULL REFERENCES apartments (id) ON DELETE CASCADE,
    room_uuid    TEXT    NOT NULL,             -- rooms.uuid, held by uuid, no foreign key: another restore scope
    created_at   TEXT    NOT NULL,
    PRIMARY KEY (apartment_id, room_uuid)
);

CREATE TABLE apartment_units (                 -- migration 0503: the heating units of an apartment
    id           INTEGER PRIMARY KEY,
    uuid         TEXT    NOT NULL UNIQUE,
    apartment_id INTEGER NOT NULL REFERENCES apartments (id) ON DELETE CASCADE,
    unit_uuid    TEXT    NOT NULL,             -- units.uuid, held by uuid, no foreign key: another restore scope
    created_at   TEXT    NOT NULL,
    created_by   INTEGER REFERENCES users (id) ON DELETE SET NULL,
    updated_at   TEXT    NOT NULL,
    updated_by   INTEGER REFERENCES users (id) ON DELETE SET NULL,
    version      INTEGER NOT NULL DEFAULT 1,
    deleted_at   TEXT,
    origin       TEXT    NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX apartment_units_target ON apartment_units (apartment_id, unit_uuid) WHERE deleted_at IS NULL;
CREATE INDEX apartment_units_unit ON apartment_units (unit_uuid);

CREATE TABLE apartment_users (                 -- migration 0402: one row per stay
    id           INTEGER PRIMARY KEY,
    uuid         TEXT    NOT NULL UNIQUE,      -- the stay's id in the API
    apartment_id INTEGER NOT NULL REFERENCES apartments (id) ON DELETE CASCADE,
    user_uuid    TEXT    NOT NULL,             -- users.uuid, held by uuid, no foreign key: another restore scope
    starts_local TEXT,                         -- YYYY-MM-DDTHH:MM in the apartment's zone; NULL: no start
    ends_local   TEXT,                         -- likewise; NULL: no end
    created_at   TEXT    NOT NULL,
    created_by   INTEGER REFERENCES users (id) ON DELETE SET NULL,
    updated_at   TEXT    NOT NULL,
    updated_by   INTEGER REFERENCES users (id) ON DELETE SET NULL,
    version      INTEGER NOT NULL DEFAULT 1,
    deleted_at   TEXT,
    origin       TEXT    NOT NULL DEFAULT '',
    CHECK (starts_local IS NULL OR ends_local IS NULL OR starts_local < ends_local)
);
CREATE INDEX apartment_users_user ON apartment_users (user_uuid);
CREATE INDEX apartment_users_apartment ON apartment_users (apartment_id);

CREATE TABLE room_labels (                     -- migration 0403; device_labels, apartment_labels and role_labels the same, on devices, apartments and roles
    id         INTEGER PRIMARY KEY,
    uuid       TEXT    NOT NULL UNIQUE,
    target_id  INTEGER NOT NULL REFERENCES rooms (id) ON DELETE CASCADE,
    language   TEXT    NOT NULL CHECK (language IN ('', 'de', 'en', 'fr', 'it', 'nl', 'pl')),  -- '': the label for no language ("default" in the API)
    label      TEXT    NOT NULL,               -- trimmed, 1 to 64 bytes, no control characters
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL,
    updated_by INTEGER REFERENCES users (id) ON DELETE SET NULL,
    version    INTEGER NOT NULL DEFAULT 1,
    deleted_at TEXT,
    origin     TEXT    NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX room_labels_target ON room_labels (target_id, language) WHERE deleted_at IS NULL;

-- cube_options (migration 0018) went into cubes.proxy_virtual in 0024

CREATE TABLE log (                           -- events until migration 0014, made again by 0009 and 0014
    id         INTEGER PRIMARY KEY,
    cube_id    INTEGER REFERENCES cubes (id) ON DELETE CASCADE,  -- NULL: the server's
    time       TEXT    NOT NULL,
    kind       TEXT    NOT NULL,                  -- connected, state, paired, cube_found, … as the stream names them
    source     TEXT    NOT NULL DEFAULT '',       -- device, cube, system, config, …; '' a row of a binary before 0009
    level      INTEGER NOT NULL DEFAULT 0,        -- slog's: -4 debug, 0 info, 4 warn, 8 error
    device     TEXT    NOT NULL DEFAULT '',       -- radio address, '' when none
    serial     TEXT    NOT NULL DEFAULT '',       -- the device's serial number, or the Cube's for its own lines
    effective_user_id INTEGER REFERENCES users (id),  -- 0024, user_id before: whose rights it was started with; NULL: the Cube, the server's own jobs, a server without users, or a user a restore removed while the line waited (user_lost in data)
    data       TEXT    NOT NULL,                  -- JSON: the event object as GET …/log returns it today
    command_id INTEGER REFERENCES commands (id) ON DELETE SET NULL,  -- migration 0014: the command the row belongs to
    visibility TEXT    NOT NULL DEFAULT 'read' CHECK (visibility IN ('read', 'audit')),  -- 0014: audit for an auditor's eyes alone
    real_user_id INTEGER REFERENCES users (id),   -- 0024: who started it, the effective user but for an integration's user acting for a linked one
    room_id    INTEGER REFERENCES rooms (id) ON DELETE SET NULL,   -- migration 0300: the room of the row, set when the event is emitted; NULL: none
    set_by     TEXT,                              -- 0300: who or what changed a setpoint; NULL but on the row of a setpoint change
    settled_by_id INTEGER,                        -- migration 0303: the line that settled a warning or an error, its own id where it ended by its time; NULL: open, or no alert
    device_id  INTEGER REFERENCES devices (id) ON DELETE SET NULL, -- migration 0400: the device's life the row belongs to; NULL: none
    unit_id    INTEGER REFERENCES units (id) ON DELETE SET NULL    -- migration 0500: the unit of the row; NULL: none
);
CREATE INDEX log_cube_time ON log (cube_id, time);
-- migrations 0004 and 0009: each in id order within its terms,
-- since SQLite keeps the rowid last in an index
CREATE INDEX log_cube ON log (cube_id);
CREATE INDEX log_cube_kind ON log (cube_id, kind);
CREATE INDEX log_cube_source ON log (cube_id, source);
CREATE INDEX log_cube_serial ON log (cube_id, serial);
CREATE INDEX log_user ON log (effective_user_id) WHERE effective_user_id IS NOT NULL;
CREATE INDEX log_real_user ON log (real_user_id) WHERE real_user_id IS NOT NULL;  -- 0024
-- migration 0011: the warnings and errors alone, each Cube's in id order
CREATE INDEX log_cube_warn ON log (cube_id) WHERE level >= 4;
-- migration 0303: the open ones among them
CREATE INDEX log_open ON log (cube_id, kind, visibility, level, id, device) WHERE +level >= 4 AND settled_by_id IS NULL;
-- migration 0014: a command's rows
CREATE INDEX log_command ON log (command_id) WHERE command_id IS NOT NULL;
-- migration 0300: a page of a room's rows by time, for AP Apartments
CREATE INDEX log_room_time ON log (room_id, time) WHERE room_id IS NOT NULL;
-- migration 0500: a unit's rows
CREATE INDEX log_unit_time ON log (unit_id, time) WHERE unit_id IS NOT NULL;
-- migration 0300: the setpoint changes alone, a room's and each Cube's, in id order
CREATE INDEX log_set_room ON log (cube_id, room_id) WHERE set_by IS NOT NULL;
CREATE INDEX log_set ON log (cube_id) WHERE set_by IS NOT NULL;
-- migration 0014 kept the log as the binaries before it knew it, a view
-- events with INSTEAD OF triggers; 0024 dropped it

CREATE TABLE audit (
    id        INTEGER PRIMARY KEY,
    time      TEXT    NOT NULL,
    effective_user_id INTEGER REFERENCES users (id),  -- 0024, user_id before: whose rights; NULL: no authentication configured, or the server itself
    real_user_id      INTEGER REFERENCES users (id),  -- 0024: who made the request, as in the log
    token_id  INTEGER REFERENCES tokens (id),
    remote    TEXT    NOT NULL DEFAULT '',       -- the client's address
    action    TEXT    NOT NULL,                  -- 'setpoint', 'room.config', 'device.name', 'pairing.start', 'cube.update', 'user.add', 'login', 'login.failed', 'update.start', …
    cube_id   INTEGER REFERENCES cubes (id),
    target    TEXT    NOT NULL DEFAULT '',       -- 'device:0abc12', 'room:3', 'user:anna'
    detail    TEXT    NOT NULL DEFAULT '{}',     -- JSON: the request as received, secrets removed, and the result
    result    TEXT    NOT NULL DEFAULT 'ok' CHECK (result IN ('ok', 'refused', 'failed'))
);
CREATE INDEX audit_time ON audit (time);
-- migration 0024: the filter by user (user_id, time before), and who made it
CREATE INDEX audit_user ON audit (effective_user_id, time) WHERE effective_user_id IS NOT NULL;
CREATE INDEX audit_real_user ON audit (real_user_id, time) WHERE real_user_id IS NOT NULL;
-- migration 0014: a command's audit row, and the SET NULL of a pruned command
CREATE INDEX audit_command ON audit (command_id) WHERE command_id IS NOT NULL;

CREATE TABLE backups (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,  -- migration 0013
    cube_id    INTEGER NOT NULL REFERENCES cubes (id) ON DELETE CASCADE,
    taken_at   TEXT    NOT NULL,
    reason     TEXT    NOT NULL CHECK (reason IN ('auto', 'manual', 'before_restore', 'upload')),  -- migration 0005
    format     TEXT    NOT NULL CHECK (format IN ('json', 'yaml')),
    tool       TEXT    NOT NULL DEFAULT '',      -- backup.File.Tool, the version that took it
    size       INTEGER NOT NULL,                 -- bytes before compression
    sha256     TEXT    NOT NULL,                 -- of the file before compression
    user_id    INTEGER REFERENCES users (id),    -- who asked, for manual, before_restore and upload
    note       TEXT    NOT NULL DEFAULT ''
);
CREATE INDEX backups_cube_time ON backups (cube_id, taken_at);

-- migration 0024 (StoreRaise.D5-B), backups.body before
CREATE TABLE backup_data (
    id   INTEGER PRIMARY KEY REFERENCES backups (id) ON DELETE CASCADE,  -- the backup's
    data BLOB    NOT NULL                       -- the backup file, gzip; a tombstone has no row
);

CREATE TABLE backup_pending (                   -- migration 0026: the windows of a change's backup
    cube_id      INTEGER PRIMARY KEY REFERENCES cubes (id) ON DELETE CASCADE,
    ref          TEXT    NOT NULL,  -- backup.ConfigHash of the reference they count against
    hash         TEXT    NOT NULL,  -- backup.ConfigHash at the last look
    first_change TEXT    NOT NULL,  -- backups.auto_max counts from it
    last_change  TEXT    NOT NULL   -- backups.auto_min counts from it
);

CREATE TABLE auth_failures (
    key          TEXT    PRIMARY KEY,            -- 'addr:<ip>' or 'user:<name>'
    window_start TEXT    NOT NULL,
    count        INTEGER NOT NULL,
    locked_until TEXT
);

CREATE TABLE auth_providers (                   -- migration 0016
    id            INTEGER PRIMARY KEY,
    uuid          TEXT    NOT NULL UNIQUE,
    key           TEXT    NOT NULL,             -- unique among the live ones
    name          TEXT    NOT NULL DEFAULT '',
    issuer        TEXT    NOT NULL,             -- https://…, its discovery document under it
    client_id     TEXT    NOT NULL,
    client_secret TEXT    NOT NULL DEFAULT '',  -- never answered
    scopes        TEXT    NOT NULL DEFAULT 'openid email profile',
    auto_create   INTEGER NOT NULL DEFAULT 0,
    auto_role_id  INTEGER REFERENCES roles (id), -- NULL: viewer
    auto_domains  TEXT    NOT NULL DEFAULT '[]', -- 0024: a JSON array, comma-separated before; []: any
    groups_claim  TEXT    NOT NULL DEFAULT 'groups', -- migration 0020: the claim of the groups
    allowed_groups TEXT   NOT NULL DEFAULT '[]', -- migration 0020: a JSON array; []: any
    enabled       INTEGER NOT NULL DEFAULT 1,
    email_counts  INTEGER NOT NULL DEFAULT 1,   -- migration 0603: 1, a verified e-mail of the provider's counts as the user's
    created_at    TEXT    NOT NULL,
    updated_at    TEXT    NOT NULL,
    updated_by    INTEGER REFERENCES users (id),
    version       INTEGER NOT NULL DEFAULT 1,
    deleted_at    TEXT,
    origin        TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE integrations (                     -- migration 0021
    id               INTEGER PRIMARY KEY,
    uuid             TEXT    NOT NULL UNIQUE,
    kind             TEXT    NOT NULL,                -- homeassistant
    name             TEXT    NOT NULL DEFAULT '',     -- the installation's name as reported
    instance_id      TEXT    NOT NULL DEFAULT '',     -- the installation id the owner accepted
    pending_instance TEXT    NOT NULL DEFAULT '',     -- one seen and not accepted
    url              TEXT    NOT NULL DEFAULT '',
    app_version      TEXT    NOT NULL DEFAULT '',
    max_caps         TEXT    NOT NULL DEFAULT '[]',   -- JSON: the key's maximum, within the role integration
    state            TEXT    NOT NULL DEFAULT 'pending',  -- pending, active, disabled, refused
    request_code     TEXT    NOT NULL DEFAULT '',
    request_expires_at TEXT,                          -- 0024, request_expires before
    request_remote   TEXT    NOT NULL DEFAULT '',
    key_issued_at    TEXT,
    merged_into      INTEGER REFERENCES integrations (id),  -- a request approved as an earlier integration
    key_from         TEXT,                            -- migration 0108: the ranges its key is held to; NULL for anywhere
    units_to_integrations INTEGER NOT NULL DEFAULT 0  -- migration 0500: 1, other integrations see its units
    -- and created_at, updated_at, updated_by, version, deleted_at, origin;
    -- 0024 dropped key, user_id and system_user_id (StoreRaise.D8-C):
    -- its users are those whose users.integration_id it is,
    -- named <uuid>:, <uuid>:system and <uuid>:<subject>
);

CREATE TABLE units (                            -- migration 0500: a unit an integration provides
    id             INTEGER PRIMARY KEY AUTOINCREMENT,  -- never reused after a delete
    uuid           TEXT    NOT NULL UNIQUE,
    integration_id INTEGER NOT NULL REFERENCES integrations (id) ON DELETE RESTRICT,
    source_key     TEXT    NOT NULL,               -- the source's key; unique with integration_id among the rows not removed
    kind           TEXT    NOT NULL,               -- heat_source, …
    description    TEXT    NOT NULL,               -- JSON as validated, the source's labels included
    state          TEXT    NOT NULL DEFAULT '{}',  -- JSON: field key to value
    available      INTEGER NOT NULL DEFAULT 1      -- 0: the source says so, or its integration is disabled
    -- and created_at, updated_at, updated_by (ON DELETE SET NULL), version,
    -- deleted_at, origin
);
CREATE UNIQUE INDEX units_source ON units (integration_id, source_key) WHERE deleted_at IS NULL;
-- and commands.unit_id (REFERENCES units ON DELETE SET NULL), migration 0500
CREATE INDEX commands_unit ON commands (unit_id) WHERE unit_id IS NOT NULL;

CREATE TABLE unit_labels (                      -- migration 0502: the owner's names of a unit and its parts
    id         INTEGER PRIMARY KEY,
    uuid       TEXT    NOT NULL UNIQUE,
    unit_id    INTEGER NOT NULL REFERENCES units (id) ON DELETE CASCADE,
    item       TEXT    NOT NULL,   -- '' the unit, group:<key>, field:<key>, option:<field>:<value> or action:<key>
    language   TEXT    NOT NULL CHECK (language IN ('', 'de', 'en', 'fr', 'it', 'nl', 'pl')),
    label      TEXT    NOT NULL,   -- trimmed, 1 to 64 bytes, no control or format character but the zero-width joiner
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL,
    updated_by INTEGER REFERENCES users (id) ON DELETE SET NULL,
    version    INTEGER NOT NULL DEFAULT 1,
    deleted_at TEXT,
    origin     TEXT    NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX unit_labels_target ON unit_labels (unit_id, item, language) WHERE deleted_at IS NULL;

CREATE TABLE user_identities (                  -- migration 0016, made again by 0021 and 0024
    id           INTEGER PRIMARY KEY,
    uuid         TEXT    NOT NULL UNIQUE,
    effective_user_id INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,  -- 0024, user_id before: the user it acts as
    provider_id  INTEGER REFERENCES auth_providers (id) ON DELETE CASCADE,  -- an OIDC provider's, or
    integration_id INTEGER REFERENCES integrations (id) ON DELETE CASCADE,  -- an integration's: exactly one set
    subject      TEXT,                          -- the provider's sub, the integration's user id or system; NULL until bound
    email        TEXT    NOT NULL DEFAULT '',   -- lower case
    created_at   TEXT    NOT NULL,
    created_by   INTEGER REFERENCES users (id),
    bound_at     TEXT,
    last_used_at TEXT,
    name         TEXT    NOT NULL DEFAULT '',   -- migration 0019: at the provider, at the last sign-in or link
    username     TEXT    NOT NULL DEFAULT '',   -- preferred_username, likewise
    groups       TEXT    NOT NULL DEFAULT '[]', -- a JSON array of strings, likewise
    real_user_id INTEGER REFERENCES users (id), -- 0021 (own_user_id until 0024), an integration's: the user made at its first call, kept when linked
    system_generated INTEGER NOT NULL DEFAULT 0,-- 0021: the integration's own system user (Home Assistant's Supervisor, …)
    last_level   TEXT    NOT NULL DEFAULT ''    -- 0021: the level of its last call, for display; 0024: '', view, control or admin
    -- 0024 (StoreRaise.D6-B): and updated_at, version, deleted_at, origin;
    -- a removed identity is a tombstone
);
-- unique (provider_id, subject) where bound, (provider_id, email) where not,
-- (integration_id, subject) for an integration's, each among the identities not removed

CREATE TABLE server_backup_keys (               -- migration 0103: the server's backups
    id           INTEGER PRIMARY KEY,
    uuid         TEXT    NOT NULL UNIQUE,
    label        TEXT    NOT NULL DEFAULT '',   -- in plain in every manifest
    recipient    TEXT    NOT NULL,              -- age1pq1…, age1… or ssh-ed25519 …
    fingerprint  TEXT    NOT NULL UNIQUE,
    kind         TEXT    NOT NULL,              -- pq, x25519 or ssh-ed25519
    confirm_hash TEXT    NOT NULL DEFAULT '',   -- a key made, unconfirmed: hash of its last six characters
    created_at   TEXT    NOT NULL,
    created_by   INTEGER REFERENCES users (id)
);

CREATE TABLE server_backup_targets (            -- migration 0103
    id         INTEGER PRIMARY KEY,
    uuid       TEXT    NOT NULL UNIQUE,
    name       TEXT    NOT NULL,                -- unique without regard to case
    kind       TEXT    NOT NULL,                -- local, webdav, nextcloud, sftp, smb, s3
    config     TEXT    NOT NULL DEFAULT '{}',   -- the kind's fields as JSON, its secret aside
    secret     TEXT    NOT NULL DEFAULT '',     -- sealed, the uuid the additional data
    takes      TEXT    NOT NULL DEFAULT 'every',-- every, daily, weekly or monthly
    retention  TEXT    NOT NULL DEFAULT '{}',   -- JSON: last, daily, weekly, monthly, yearly
    enabled    INTEGER NOT NULL DEFAULT 1,
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL,
    updated_by INTEGER REFERENCES users (id)
);

CREATE TABLE server_backups (                   -- migration 0103
    id           INTEGER PRIMARY KEY,
    uuid         TEXT    NOT NULL UNIQUE,       -- the manifest's
    time         TEXT    NOT NULL,              -- the manifest's created; a failed one's last try
    trigger      TEXT    NOT NULL,              -- scheduled, manual, before-update, before-restore, uploaded
    user_id      INTEGER REFERENCES users (id), -- who asked; NULL: the schedule, a scan
    state        TEXT    NOT NULL DEFAULT 'made', -- made or failed
    size         INTEGER NOT NULL DEFAULT 0,
    sha256       TEXT    NOT NULL DEFAULT '',   -- the file's
    manifest     TEXT    NOT NULL DEFAULT '',   -- manifest.json as signed
    signature    TEXT    NOT NULL DEFAULT '',   -- manifest.sig
    pinned_until TEXT,
    error        TEXT    NOT NULL DEFAULT '',   -- a failed one's, in English
    tries        INTEGER NOT NULL DEFAULT 0,
    next_try     TEXT,
    error_code   TEXT    NOT NULL DEFAULT '',   -- migration 0107: error's code, '' for none
    error_params TEXT    NOT NULL DEFAULT '{}'  -- JSON object: the values the code's text names
);

CREATE TABLE server_backup_copies (             -- migration 0103
    backup_id  INTEGER NOT NULL REFERENCES server_backups (id) ON DELETE CASCADE,
    target_id  INTEGER NOT NULL REFERENCES server_backup_targets (id) ON DELETE CASCADE,
    path       TEXT    NOT NULL DEFAULT '',     -- the file's name there
    state      TEXT    NOT NULL,                -- there, failed or missing
    pulled     INTEGER NOT NULL DEFAULT 0,      -- pulled by hand: kept until deleted
    pushed_at  TEXT,
    checked_at TEXT,
    error      TEXT    NOT NULL DEFAULT '',     -- in English
    tries      INTEGER NOT NULL DEFAULT 0,
    next_try   TEXT,
    error_code   TEXT  NOT NULL DEFAULT '',     -- migration 0107, as server_backups'
    error_params TEXT  NOT NULL DEFAULT '{}',
    PRIMARY KEY (backup_id, target_id)
);

CREATE TABLE mail_address_resets (            -- migration 0607: addresses confirmed within a day
    mark     TEXT PRIMARY KEY,                -- the address's keyed mark, never the address
    reset_at TEXT NOT NULL
);

CREATE TABLE mail_links (                     -- migration 0602: the links mailed, not yet used
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    kind                TEXT    NOT NULL,            -- verify, reset, invite or release
    user_id             INTEGER NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    address             TEXT    NOT NULL DEFAULT '', -- the address it was mailed to
    hash                TEXT    NOT NULL,            -- SHA-256 of the token, hex
    expires_at          TEXT    NOT NULL,
    password_changed_at TEXT    NOT NULL DEFAULT '', -- the user's when it was made
    registrations       INTEGER NOT NULL DEFAULT 0,  -- password registrations begun with it
    created_at          TEXT    NOT NULL
);

CREATE TABLE mail_outbox (                    -- migration 0600: account mail queued and sent
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    uuid       TEXT    NOT NULL UNIQUE,
    message_id TEXT    NOT NULL,             -- the Message-ID of every try
    kind       TEXT    NOT NULL,             -- what the mail is
    class      INTEGER NOT NULL,             -- 0: security notice; 1: any other; 2: password reset; 3: request to a manager
    recipient  TEXT    NOT NULL DEFAULT '',  -- the address; "" for a test mail
    user_id    INTEGER REFERENCES users (id) ON DELETE SET NULL,
    body       TEXT    NOT NULL DEFAULT '',  -- sealed, the uuid its additional data; "" once sent or given up
    asked_factor TEXT,                        -- migration 0610: a request to a manager's factor, its uuid
    state      TEXT    NOT NULL,             -- queued, sending, sent, failed or cancelled
    tries      INTEGER NOT NULL DEFAULT 0,
    reply_code INTEGER NOT NULL DEFAULT 0,
    expires_at TEXT,
    give_up_at TEXT    NOT NULL,             -- the 24 hours, put off by a wait for a limit or a pause
    held_since TEXT,
    next_try   TEXT    NOT NULL,
    sent_at    TEXT,
    created_at TEXT    NOT NULL,
    updated_at TEXT    NOT NULL
);
```

Notes on the tables:

- `cubes` holds the found Cubes too (`configured = 0`),
  so "Add" in the UI is an update of the row and `GET /api/v1/cubes` is one query;
  the discovery columns are what `foundCube` carries today.
  A Cube row is never deleted by the server;
  "Remove" sets `configured = 0` and `deleted_at` (`RemoveCube`) and keeps the events,
  the audit and the backups of the Cube with the row.
  Discovery makes no row for a serial with removed rows (StoreRaise.D20-B):
  it is found in memory only until it is added, as new or restored.
- `log.data` (`events.data` before migration 0014) is the event JSON as the
  stream and `GET …/log` send it,
  so the UI's log view keeps its format,
  less a `state` event's `state.received`,
  the per-value times the tiles' ages read and the log does not;
  `kind`, `device` and `time` are copied out for the indexes,
  and the row's `id` is the log's cursor (stage (d)).
  Migration 0009 (AP Logging v1.1, Block 3) adds the server's own events,
  with `cube_id` NULL, and copies out `source`, `level`, `serial` and `user_id`:
  a Cube's log shows the server's events beside its own,
  and a page chooses a source, a level and above,
  a device by its serial and a user.
  A page reads one index from its end, in id order,
  under 2 ms at 90,000 events of one Cube (`TestEventsPageQuery`);
  with the server's events it is two such walks, the Cube's and the server's,
  each limited to the page and merged by id,
  since one query for both would sort.
  A page after a cursor (`after=<id>`, AP LogCursor) walks the same index
  forward from the cursor, `id > ? ORDER BY id ASC`,
  since every index carries the rowid after its columns:
  the first rows after it, oldest first, without a sort or a new index.
  A page's walks are statements of their own,
  between which the writer can commit:
  a server's row committed after the Cube's walk would come in the server's,
  and a Cube's row below it would stay behind the page's last id for good.
  So every walk of a page forward, or of more than one walk,
  stops at the newest id read before them,
  once the page has written what is pending (`Events`):
  `+id <= ?`, a filter that leaves each walk its index.
  The ids are given out in the order of the commits,
  so a row at or below that id is committed and in every walk that matches it:
  a client that pages on from the last id misses none.
  `log.id` has no `AUTOINCREMENT`:
  SQLite gives a new row the highest id plus one,
  so a log the prune emptied would give its ids out again.
  The prune therefore keeps the log's newest row, whatever its age:
  the highest id never falls, and no id is given out twice;
  the row kept goes at a later prune, once a newer one is written.
  That is AP LogEdges' D5-A,
  reversing AP LogCursor's D10-A, which left the reuse documented.
  A store restored from an older copy still gives ids out again:
  a cursor beyond `max(id)` is answered `409`,
  one that such a reuse has already passed goes unnoticed.
  Section 11 keeps `AUTOINCREMENT` for a later migration.
  A page before a time looks up the newest id before it first.
  The level is no column of an index, its "and above" being a range that would
  give up the id order: a page reads past the rows below it.
  Before migration 0011, a page of warnings among 90,000 rows,
  with fewer than a page of them, read them all:
  140 ms on a PC, 154 ms on a Raspberry Pi 5,
  and 11 s on a Raspberry Pi 1, the store's one connection held all the while.
  0011's partial index `events_cube_warn` (`log_cube_warn` since 0014)
  holds the warnings and errors alone,
  each Cube's in id order, the server's under `cube_id IS NULL`.
  A page at `warn` or above carries the literal term `level >= 4` beside the bound level,
  since SQLite takes a partial index only for terms that imply its `WHERE`,
  and cannot tell that of a bound value.
  Such a page reads those rows only, under 2 ms on a PC at 90,000 events
  where it took 90 to 120 ms (`TestEventsPageQuery`);
  a page of errors reads at most the warnings:
  1.7 s on the Pi 1 at 90,000 events, a third of which are warnings there.
  Only a `restart`, `reboot` or `update` its helper did not start is at `error`,
  and the UI offers no such choice,
  so only `GET …/log?level=error` meets that walk.
  With a kind, a source, a device or a user as well,
  the page reads that term's index and checks the level on its rows.
  A batch of 100 events with a third warnings took 2 to 3 ms on the PC
  with the index as without it,
  the spread between runs larger than any difference.
  Migration 0014 (AP OneLog v1.1, Block 4) names a row's command,
  `command_id`, which the command's prune sets to NULL,
  and its `visibility`: `read` for what a user with `read` sees,
  `audit` for the rows only a user with `audit` sees,
  sign-ins, lockouts and a failed sign-in's settle among them;
  the log's alerts show a failed sign-in also to who may settle it,
  as docs/api-v1.md says under "GET /api/v1/log/alerts";
  a page by command reads `log_command`.
  Migration 0300 (AP SetpointHistory v1.1, Block 2) names a row's room,
  `room_id`, set when the event is emitted: a device's row carries the room
  the Cube's metadata has the device in then, a room's own event
  (a room setpoint, a rename) that room;
  the Cube's own line has none;
  a line of a device that is in no room, or has left, has the room its event names
  (the room it left, or a command's), else none.
  A device's row carries its life too, `device_id` (migration 0400),
  and where the life says a room, that room.
  A room's number is used again, so a line that comes late,
  such as a "not confirmed" of a deleted room, can carry the new room of that number.
  A room that the Cube's list no longer holds is on no line but those of its deletion
  and of the devices that left with it.
  Where a number is removed and used again before the server has read the list between,
  the new room keeps the old one's row, as it keeps its uid and settings.
  Not so a room the server makes itself
  (`room_name` of `PUT /api/v1/cubes/{sn}/devices/{rf}`,
  a repair that lists a room again):
  under the structure lock, before it takes a number,
  the store marks the rows of the numbers the list no longer holds,
  so that the new room is in no apartment and has no label of a deleted one;
  where that write fails, no room is made and nothing is sent to the Cube.
  A number that another program or a restore of the Cube removes and uses again
  between two reads keeps its row, as above.
  It also adds `set_by`, who or what changed a setpoint,
  on the row of a setpoint change alone (docs/api-v1.md, the log's event).
  To tell what a setpoint change differs from after a start,
  the server reads once per Cube the newest `state` row with a valid state
  of each of its RTs and WTs, by its serial (`LastStates`):
  a walk of `log_cube_serial` from its end that stops at the first such row,
  so it does not grow with the log.
  A device whose rows are pruned or missing has nothing to differ from.
  A page of setpoint changes carries the literal term `set_by IS NOT NULL`,
  as a page of warnings does its level:
  a room's reads `log_set_room`, one without a room `log_set`,
  a device's `log_cube_serial`, and the week programme's changes
  (`program`, and `linked`, those a linked device passes on)
  are left out by a filter on the rows read.
  A page of a room without the setpoint term has no index of its own:
  it walks the Cube's rows and filters them,
  all of them for a room with less than a page, as a deleted one;
  a client combines `room` with `setpoints`, or expects that walk.
  `log_room_time` serves none of these, which are in id order;
  it is for AP Apartments' pages of a room by time.
  Retention is a daily `DELETE … WHERE time < ?` by `log.keep_days`,
  per Cube and then for the server's rows,
  30 days by default as decision 5 took it, 0 keeping everything.
  Each chunk walks `log_cube_time` and leaves out the log's newest row (above),
  `id < (SELECT max(id) FROM log)`, which SQLite reads at the table's end:
  its last chunk, which finds nothing, reads no row but the one it keeps
  (`TestEventsPrunePlan`).
  Since migration 0303 it spares the open rows of the kinds a person settles,
  however old, but those that whoever reaches the server can have written,
  and waits for the backfill (section 9 (d), "The open alerts").
  Each chunk begins at the time of the last row the one before took,
  so that the rows it spares are read once a prune.
  Measured in `TestEventSize` (stage (d), and again with 0009's columns):
  a state event of about 420 bytes of JSON takes about 730 bytes in the file,
  its indexes included (640 before 0009),
  so a house with thirty devices that sends 3000 events a day adds about 2.2 MB a day
  and 66 MB at the default retention,
  in a file on an SD card.
  Measured on 2026-11-09 on a copy of each of the owner's two stores,
  with a test binary of the store at schema 8 and one at 9,
  on the copy and on the copy grown to 90,000 events with its own events,
  the median of 30 batches and of 10 pages:
  - The writer's batch of 100 events, in one transaction:
    124 ms at schema 8 and 147 ms at 9 on a Raspberry Pi 1 (one core, 426 MB),
    2.7 ms and 3.4 ms on a Raspberry Pi 5,
    so 0009's two indexes cost about a fifth more.
    Now and then a batch waits seconds on the Pi 1, at 8 as at 9,
    for a checkpoint of the WAL on the SD card.
  - A page of 200 events: 59 ms at 8 and 80 ms at 9 on the Pi 1,
    1.0 ms and 1.5 ms on the Pi 5.
  - A page of 200 warnings: 110 ms on the Pi 1,
    a third of whose events are warnings;
    154 ms on the Pi 5, whose busiest Cube has none,
    so the page reads every row.
    The same walk takes 11 s on the Pi 1 (a page of errors,
    of which it has none), 5 to 16 s from one page to the next.
  - Measured again on 2026-11-09 on new copies of both stores,
    with a test binary at schema 10 and one at 11, at 90,000 events:
    migration 0011 takes a page of 200 warnings from 58 ms to 1.9 ms on the Pi 5,
    and from 99 ms to 75 ms on the Pi 1, whose walk was short already;
    a page of errors, of which neither has any,
    from 153 ms to 2.0 ms on the Pi 5,
    and from 5.6 s to 1.7 s on the Pi 1, where it reads every warning.
    The writer's batch of 100 events took 146 ms at 10 and 145 ms at 11 on the Pi 1,
    3.3 ms and 3.4 ms on the Pi 5:
    the index costs the insert nothing to measure.
- `audit` makes durable what today only the log has:
  which client sent which write.
  The `api()` wrapper in `server.go` is the one place every handler passes through,
  so one hook there records the action,
  the user and the result for every non-GET route; the handlers add the target.
  Login attempts and user changes are recorded as well.
  Each key an integration's attach or revoke revokes has a row of its own,
  `token.revoke`, beside the request's (AP IntegrationLeftovers, D29-A).
  Nothing in `detail` is a secret:
  passwords and tokens are removed before the row is written.
  Retention: the events' writer prunes the rows older than `audit.keep_days`
  beside the log, daily and when the setting changes, in chunks by
  `audit_time` (365 by default, 0 keeping everything; AP OneLog v1.1, Block 8),
  and says so in an `audit_pruned` line.
  Until then nothing pruned the audit, though this section said so.
- `backup_data.data` holds the file itself, gzip-compressed,
  a row of its own beside its backup's since migration 0024 (`backups.body` before),
  so that a list of backups does not walk the files' overflow pages;
  because a backup of a Cube with thirty devices is tens of kilobytes,
  about 11 KB compressed (the six-device fixture: 24 KB of JSON, 2.2 KB gzip),
  and the server takes one only after a change;
  one file to copy wins over a directory of files to keep in step.
  `auto` is the server's own after a change of the Cube's configuration,
  `before_restore` the one a restore takes before writing,
  `upload` the file a restore was sent, `manual` one taken by hand (stage (e);
  migration 0005 replaced `connect` and `daily`).
  Retention per Cube: the newest `backups.keep_newest` whatever their age,
  of the others `auto` for `backups.keep_days_auto` days and the rest for
  `backups.keep_days_manual` (open decision 5's 90 and 365).
  The prune deletes the rows, so the id is `AUTOINCREMENT` (migration 0013):
  SQLite never gives a deleted backup's id to a later one,
  and an id the API named before a prune names no other backup.
- `backup_pending` (migration 0026) is the server's watch of a Cube whose
  configuration differs from its reference, kept so that the automatic backup's
  windows hold across a start (section 9 (e)):
  a row while the Cube is dirty, none while it is clean.
  It is a table of its own, not columns of `cubes`,
  so that a Cube row's `version` and `updated_at` keep meaning a change of its
  configuration in the store.
  A row has no `uuid`, `version`, `deleted_at` or `origin`:
  the watch is this server's, is not replicated,
  and is deleted rather than marked.
- `config_run_restores` and `config_run_steps` (migration 0304)
  are what a Cube's restore, a row of `config_runs` of the kind `restore`, restores:
  the backup as JSON, the plan's options and hash, the backup taken before it,
  whether it was aborted and still has a move to finish (`aborting`),
  and one row per step (kind, device, room, what the plan said, state, why, attempts,
  and as JSON what the plan saw and what a judgement needs after a restart).
  No command lines are kept: a step is planned again at its turn.
  A restore of the store's users or integrations keeps such a run going,
  and forgets who started it.
- `config_runs` and `config_run_values` (migration 0301)
  are the server's settings runs, one per Cube, finished ones too
  until the next one takes its place, so that a run goes on after a restart:
  `config_runs` the run (uuid, Cube, kind, state, why, the request's command,
  user and API key, started, ended, alive, idle seconds),
  `config_run_values` one field of one thermostat
  (room, device, field, `old`, `new`, `was` as JSON, state, why, attempts
  when the Cube accepted it, and what a cut-off send left open).
  A retry writes the run anew under the same uuid;
  an undo is a new run of the old values, whose `forced` rows are sent
  although the device shows the value already.
  The rows of a run are committed before its first radiogram,
  a room's as `sending` before its command is queued, the result after.
  Registration and abort commit with `synchronous=FULL`,
  so that a power cut keeps them without a checkpoint;
  a call through an integration keeps its user's identity, level
  and installation id, which `commands` does not.
  A run's `id` is never given out twice (`AUTOINCREMENT`).
  `real_user_id` is the starter's real user.
  A restore of users or integrations ends the live runs (`interrupted`, `starter`).
  A removed Cube's run is ended (`interrupted`); a deleted row's run goes
  with it (`ON DELETE CASCADE`).
  The command a live run names is not dropped at a start.
  They are not replicated, without `version`, `deleted_at` or `origin`,
  and never restored, so a restore of the server leaves a run going.
- `server_backup_keys`, `server_backup_targets`, `server_backups` and
  `server_backup_copies` (migration 0103) are the catalogue of the server's own
  backups ("Server backups", section 7).
  They are this server's: not replicated, without `version`,
  `deleted_at` or `origin`, deleted rather than marked,
  and never replaced by a restore.
  A backup's and a copy's `error` keeps its English text,
  which `massimo server backups` and the log show;
  `error_code` and `error_params` (migration 0107, AP ErrorCauses, D3-A)
  keep its code and the values the code's text names,
  which the API gives as `code` and `params` and the page says in its language
  (docs/api-v1.md, "Error codes"):
  one of the catalogue's own (`internal/serverbackup`, `faults.go`),
  or its cause's (`internal/cause`).
  A row without an `error` has no code, whatever the columns hold.
  A target's `secret` is sealed as a provider's client secret is (section 6,
  "Sign-in through OpenID Connect"), its `uuid` the additional data.
  A key made by the server is kept pending with a hash of its identity's last six
  characters, never the identity, and goes after an hour unconfirmed.
- `auth_failures` is the `authLimiter` of #7 keyed by address,
  plus a key per user name so that password guessing from many addresses behind
  a reverse proxy locks the name rather than the proxy.
  The limits (ten in a minute, five minutes) stay.
  Rows outside the window and the lockout are pruned on every write to the table,
  which keeps it bounded as `maxTracked` does today.
- Identifiers: the rowid stays the internal key,
  and every row that will be replicated or exported (`users`, `tokens`, `cubes`,
  `preferences`, `log`, `audit`, `backups`, `commands`, and since migration 0024
  `roles` and `user_identities`) also carries `uuid TEXT NOT NULL UNIQUE`,
  a UUIDv7 (decision 7, taken 2026-11-06; docs/server.md says why).
  The owned tables (`users`, `tokens`, `cubes`, `settings`, `preferences`,
  `backups`, and since 0024 `user_identities`) also carry `version INTEGER`,
  `deleted_at TEXT` and `origin TEXT` (decision 14, taken),
  `deleted_at` every table's tombstone (StoreRaise.D7: `tokens.revoked_at` until
  0024), and the first migration seeds `settings` with `node.id` and
  `tenant.id`. The listing above leaves those columns out so that it stays
  readable; the migration file has them,
  and so does `internal/store/migrations/store.sql`.
- `rooms` (migration 0017) are each Cube's rooms as the server knows them,
  kept in step with the Cube's metadata:
  a room it names gets a row and a uid, one it leaves out is marked deleted,
  and a room that takes a deleted room's number later gets a row of its own.
  The uid is the room's `room_uid` in the API,
  which a client keeps for the room's life;
  the other columns are the settings of the room's virtual wall thermostat
  (docs/api-v1.md, "The virtual wall thermostat").
  A row has `version`, `deleted_at` and `origin`, as the owned tables do.
- `devices` (migration 0400) are each device's lives, one row per life, a
  physical device on one Cube from one pairing to its removal, kept in step
  with the Cube's metadata as `rooms` are
  (and an accepted factory reset ends every room row and life of its Cube
  at its `A:`, docs/api-v1.md, "Factory reset"):
  a first sighting starts life 0, a forget ends it, a name or a room change
  updates the row, and a re-pairing is a new life. The uuid is a UUIDv8 of
  60 bits of HMAC-SHA-256(`tenant.id`, serial), 48 of HMAC-SHA-256(`tenant.id`,
  Cube serial) and a 14-bit life, split around the version and the variant
  (`internal/store/deviceid.go`): every uuid of one physical device starts
  with the same 18 characters, the version digit (8) the fifteenth of them.
  `key_tenant` keeps the `tenant.id` a row's key was made with, so a restore
  onto a box with another one still matches; the key hides serials from scoped
  and API-only users, not from holders of `settings`, who can read `tenant.id`.
  `Store.CubeKey(serial)` gives that Cube part, as 12 hexadecimal digits under
  the current `tenant.id`, to name a Cube without its serial
  (docs/api-v1.md, "The apartment's view").
  A re-pairing whose `device_key` has an ended, answered life on the Cube
  runs on a `provisional` life until someone answers it
  (docs/api-v1.md, "Device lives"):
  a revival marks the provisional row `merged_into` the ended life, which
  becomes live again with the provisional row's radio address, type, name
  and room, and never rewrites the log: a log row keeps the `device_id` it
  was written with. A read of the log follows `merged_into`, one step
  (AP Apartments v1.5, Block 12, R4): `Events` names the continued life;
  an answer "new" clears the flag;
  `replaces_id` links a successor to the life of another device it replaces,
  unique per predecessor (`devices_replaces`), never the device itself,
  a life of its own `device_key` or serial (on another Cube refused as such,
  the lives of different Cubes kept apart), a re-pairing not yet answered,
  or a loop, which one recursive query over the predecessor's chain finds
  by id, `device_key` and serial.
  A replacement ends the predecessor's life (AP Apartments v1.2, D24.1),
  in the room it had before the replacement's writes moved it,
  and `replaced_as` (migration 0401) keeps how:
  `ended` (it had ended already), `hidden` (an open life the Cube's visible
  list did not show, ended without a line sent), `room0` (taken out of its
  room and kept paired) or `remove` (unpaired from the Cube); `''` for a life no
  replacement ended.
  A replaced life is not offered for revival: the device re-paired starts an
  answered life (D24.4).
  A device replaced while `hidden` or `room0` that the visible list shows
  again, outside room 0, starts an answered life and is a return,
  which the server logs as `device_returned` (D24.5);
  while it stays hidden, or in room 0, it gets no life.
  A move between rooms answered "new" ends the life in the room it left and
  inserts the next life, with the same key and the life number the next over
  every row of the device on the Cube; a provisional life is refused, so
  that an end never answers a re-pairing.
  No answer of Block 2 adds a column or a table; Block 2a adds `replaced_as`.
  `log.room_id` (migration 0300) and `log.device_id` (migration 0400) name
  the room and the device's life of each row, set when the event is emitted:
  a device's event names its life and its room, a room's own event its room
  alone. They are
  `ON DELETE SET NULL`, so a restore of one scope leaves the other side.
  A device of a hidden room has a row too, with no room. A row has `version`,
  `deleted_at` and `origin`, as the owned tables do.
- `apartments`, `apartment_rooms` and `apartment_users` (migration 0402; AP Apartments,
  Block 4, D12-A, D41-A, D43-A) are the apartments, the rooms that belong to each and the
  users' stays in it (docs/api-v1.md, "Apartments").
  `apartments.key` is for people and unique among the rows not removed
  (`apartments_key`), so a removed apartment's key is free again;
  its row has `version`, `deleted_at` and `origin` as the owned tables do.
  The rooms and the users are held **by uuid, not by a foreign key**
  (`apartment_rooms.room_uuid`, `apartment_users.user_uuid`),
  since they are in other restore scopes: the store checks them on write
  (a room that is live, a user that is live), a restore of `cubes` or `users` leaves the
  memberships, and one whose target is gone is ignored and shown as **lost** where the
  apartment is read (a room no live room answers to, a stay whose user is gone).
  A lost room stays until its owner takes it out (`DELETE .../rooms/{room_uid}`);
  a removed user's stays stay as they are, shown lost and counted for nobody,
  and a holder of `apartments` removes them by the user's uid (the stay routes
  take it for the login name).
  `apartment_rooms` has no replication columns of its own: a room put in or taken out
  bumps its apartment's `version`.
  `apartment_users` is **one row per stay**:
  `starts_local` and `ends_local` are nullable **local date-times without a zone**
  (`2006-01-02T15:04`, to the minute, so that text compares as time within one zone;
  AP Apartments v1.4, Block 4, D51-E, which replaced D44-A's UTC instants),
  the interval half-open, `starts_local <= t < ends_local`:
  both NULL is always, a start only an open end,
  an end only from the row's `created_at`, read in the apartment's zone, until then;
  a `CHECK` keeps `starts_local` before `ends_local` where both are set.
  Every check turns the local times into instants
  by the apartment's zone as it is at that moment
  and compares them with the server's clock;
  a change of zone keeps the local times and moves the moments,
  and a time the zone skips counts as the moment after the gap,
  one it repeats as its first occurrence.
  `apartments.time_zone` is the apartment's own zone,
  a name Go loads or a fixed offset such as `+01:00`, `''` for none:
  the setting `server.time_zone` then applies
  (docs/api-v1.md, "GET and PUT /api/v1/settings";
  its default the system's own zone, written once at the first start that finds none:
  its IANA name, else its current fixed offset).
  `cubes.tz_rules` is the Cube's last zone rules as its greeting gave them,
  JSON `{"winter": {…}, "summer": {…}}` of the two time-zone rules, `''` for none:
  written at a greeting only where they differ from what is stored,
  and, like `mac`, `firmware` and `rf_address`,
  without a bump of the row's `version`, `updated_at` or `origin`;
  the server checks an apartment's zone against them (docs/api-v1.md, "The zone").
  A restore brings both columns back with their tables (scopes `cubes` and `apartments`).
  The setting `server.time_zone_told` is the box's own record of the server's
  warning about an unnamed zone, which no restore replaces
  (as `keys.warning`): a JSON object `{"zone", "state", "occasion"}`.
  `zone` is the value the warning was last told:
  the next start compares it with `server.time_zone` and tells a change the running server
  did not see, a `massimo server restore` or an edit while it was stopped.
  `state` is `open` from the line's raise, `settled` once a holder of `settings`
  settled it by hand, and absent otherwise;
  `occasion` is the line's, for a line told again.
  The record is written before the line,
  so that one that cannot be written raises nothing,
  and a line the log lost (its prune, or a crash before the log wrote it)
  while the zone is still not named
  is raised again.
  A record of the form before, the zone's name alone as a string, reads as `open`.
  The setting `server.proxy_apartments_told` is the box's own record, a string,
  of the shared-LAN alert (log kind `proxy_apartments`):
  `open` from its raise, `settled` once a holder of `settings` settled it by hand,
  and removed once the server settles the alert because the condition ended.
  It is written before the line.
  A start with it `settled` raises nothing, and with it `open` raises nothing
  while a line is open,
  but raises again where the log lost the line (its prune, or a crash).
  No restore replaces or clears it, as for `server.time_zone_told`.
  There is no unique (apartment, user): a user may stay again.
  That two stays of one user in one apartment do not overlap is checked in the writing
  transaction (a stay that begins where another ends does not overlap);
  the index on `user_uuid` is for the request, which reads the principal's stays.
  Ending a current stay sets `ends_local` to the apartment's local minute now,
  a coming stay is deleted, a past one stays
  and only a purge deletes it; a deleted stay is a tombstone (`deleted_at`).
  A removed apartment's stays keep their dates.
- `apartment_units` (migration 0503; AP HeatSource v1.3, Block 9)
  are the heating units of each apartment, one row per unit in an apartment;
  a unit may be in several.
  The unit is held by uuid, as a room is, since units are in another restore scope:
  the store checks it on write (`ErrNoUnit` for one that no read shows),
  and one that is deleted, pruned or of a removed integration leaves the row,
  shown as **lost** where the apartment's units are read, until it is taken out.
  A source that deletes a unit and puts it again gets a new uuid,
  so the row stays lost.
  Putting a unit in twice changes nothing.
  Unlike a room's, the row has `uuid`, `version`, `deleted_at` and `origin` of its own,
  so a unit taken out is a tombstone and the apartment's `version` is not bumped.
  Removing an apartment takes its units out in the same transaction;
  its rooms and stays stay as they are.
- `roles.guest`, `users.bound_by_maker`,
  `users.scoped` and `user_bounds` (migration 0405; AP Apartments v1.4, Block 9,
  part 9a; D42-A, D56-A, P4, Q1,
  Q3) are what the store keeps for a user's scope (section 6,
  "The scope of a user").
  `roles.guest` is the guest flag: seeded on the built-in `guest` role,
  which holds no capability `guests` (Q3),
  and refused for `owner` and `integration` by a `CHECK` and by `AddRole`
  (`ErrGuestFlag`); `POST` and `PUT` of the roles set it (AP Apartments v1.6,
  Block 13).
  `users.bound_by_maker` is set by `addUser` where the maker's scope is not nil
  at that moment (the maker is the acting user, `invited_by`;
  a user made by an integration or by a provider's sign-in is never bound).
  `users.scoped` is sticky: the first stay row sets it (`AddStay`),
  and only `Store.ClearScoped` clears it;
  a user that holds a stay row when the migration runs is flagged by it.
  `user_bounds` holds, per bound user, the rooms (by uuid,
  as `apartment_rooms` does) of its maker's last scope.
  The replication columns of a user are not bumped by the flag `scoped`,
  as the Cubes' `tz_rules` bump none.
- `room_labels`, `device_labels`, `apartment_labels` and `role_labels` (migration 0403;
  AP Apartments v1.4, Block 5) hold the names a target has per language
  (docs/api-v1.md, "Labels"). Each row names its target by a foreign key with
  `ON DELETE CASCADE` and has `language` (one of the six of the page or `''` for
  the label for no language, which the API spells `default`) and `label`
  (trimmed, 1 to 64 bytes, no control character);
  a row has `version`, `deleted_at` and `origin` as the owned tables do.
  The pair (`target_id`, `language`) is unique among the rows not removed
  (a partial index, since a label taken away is a tombstone, as every owned row is).
  A **device's** labels belong to its **life** (`devices.id`, not the key of the device):
  a new life (a move answered "new", a re-pairing answered "new",
  the return of a device that was not replaced, any new row of the same device)
  copies the last life's labels in the transaction that makes it
  (`copyDeviceLabels`); a life that was replaced has a successor and copies none,
  so that the returning device does not read its successor's names.
  A replacement gives the predecessor's whole set to the successor's life where the run
  confirms it (the offer's `labels`; the successor's own labels go, in the same
  transaction), store only,
  sending nothing to a Cube; a revival (`merged_into`) needs no copy,
  since a label read for the provisional row resolves through `merged_into` one step
  to the life that continues; what was set on the provisional life meanwhile is
  copied onto the revived life in the revival's transaction. A room's labels follow the room's row, an apartment's
  and a role's theirs (a role by its key's row).
  The resolver reads them lazily per request and per stream event, no cache:
  label, else the label for no language, else the stored name, else for a built-in
  role its text in the UI's files (docs/api-v1.md, "Labels").
- `unit_labels` (migration 0502; AP HeatSource v1.3, Block 7)
  holds the owner's names of a heating unit
  and of its groups, fields, options and actions, by language
  (docs/api-v1.md, "The owner's labels of a unit").
  It names the unit's row (`ON DELETE CASCADE`), so the labels of a deleted unit stay
  as long as its row does.
  An item that leaves the unit's description keeps its labels, for when it comes back.
- `cubes.proxy_virtual` (docs/proxy.md) was a table of its own,
  `cube_options` (migration 0018), so that a binary built for an earlier version
  read `cubes` as before; migration 0024 made it a column of the Cube's row,
  which a change of it now versions.
- A removed row keeps its unique name, which is unique among the rows not
  removed only (migration 0024, StoreRaise.D10-A and StoreRaise.D11-A):
  `users.name`, `roles.key`, `auth_providers.key`, `apartments.key`,
  `rooms (cube_id, room_id)` and `cubes.serial`.
  A Cube whose serial has removed rows is added as a row of its own,
  or one of them is restored by its uuid, with its log,
  backups, rooms, commands and audit (`AddCube`, `RemovedCubes`).
- `push_subscriptions` (migration 0010) are the browsers and apps a user's
  notifications go to by Web Push (docs/api-v1.md, "Notifications"):
  each tied to the session or API key that subscribed,
  so that revoking it, or removing the user, deletes the row;
  one whose session ended or whose user is disabled is kept and not sent to,
  nor one made with an integration's key while a call of it would be refused
  (the server's check, AP IntegrationLeftovers, Block 2),
  nor one whose user, or whose chain through an integration,
  lacks the capability `notifications` (section 6; D9-A).
  One made through an integration for one of its users,
  for the Massimo user it is linked to or for its own,
  names the identity it was made through, `identity_id`,
  and the installation id of that call, `instance_id` (migration 0104;
  AP IntegrationLeftovers, D2-A),
  and goes with the end of that link, in the transaction that ends it:
  the integration user's removal (`DeleteUser`),
  an unlink or a link to another user (`LinkIntegrationUser`,
  the same link keeping it),
  and the removal of an identity left acting for nobody at its user's next call
  (`IntegrationUser`).
  `AddPushSubscription` reads the identity in the transaction that writes the row,
  and refuses one that no longer acts as the row's user (`ErrPushLinkEnded`),
  so that a link ending after the call was let in leaves no row.
  A restore by scope removes every such row whose identity no longer acts for
  its user once the scopes are replaced ("Restore by scope", section 7).
  The two columns count only while the row's key is a key of the identity's
  integration and the row's user is not the key's own (`pushIdentityCounts`):
  a binary before 0104 that gives a known endpoint to another caller leaves
  them as the row's maker wrote them.
  A row so given to a caller through no integration,
  or to the integration's own key without a user,
  is the new caller's, naming no identity;
  one given to another user of the same integration keeps its maker's identity,
  which acts for another user than the row's,
  and so does a row naming an identity that such a binary's removal made a tombstone,
  which no next call takes (`IntegrationUser` takes only the live ones):
  each is passed over at a delivery,
  whose check refuses an identity that acts for another user or is a tombstone
  (AP IntegrationLeftovers, Block 2),
  until a restore of users and sign-in or of the integrations removes it,
  as it removes every row whose identity no longer acts for its user.
  `last_ok_at` is the last message its push service took, `failures` the
  failed ones since; one its push service knows no more (`404`, `410`),
  or failing for seven days, is deleted.
  A row has a `uuid` but no `version`, `deleted_at` or `origin`:
  a subscription is bound to this server's VAPID key, is not replicated,
  and is deleted rather than marked.
  The VAPID key pair (RFC 8292) is the setting `push.vapid`,
  made at its first use and kept sealed,
  as the providers' client secrets are (section 6,
  "Sign-in through OpenID Connect"; AP SealedSecrets v1.0):
  its value is the JSON string of the box,
  the setting's key its additional data,
  so a `server backup` carries it but opens it only beside its key file (`identity.key`);
  a plain one, from before, is sealed at the next open.
  One that no longer opens is made anew, and the browsers subscribe again
  for the new key at their next visit.
  `GET /api/v1/settings` does not show it.
  Account mail is two settings (AP Mail, docs/api-v1.md, "Mail"):
  `mail`, a JSON object of the switch, the smarthost's host, port, mode,
  user and CA certificate, the sender and reply addresses,
  the server's two limits
  and `notices_off`, the switch of the security notices turned off
  (left out while they are on),
  and `mail.password`, sealed as `push.vapid` is, its key its additional data;
  the box holds the password with a mark of the host, port, mode, user
  and CA it was entered for, and reads as lost beside any other,
  so that a `mail` row written by another way never takes it elsewhere.
  The two are written in one transaction,
  and a change of host, port, mode, user or CA without a password
  deletes the stored one;
  a restore of the settings brings the pair together.
  `GET /api/v1/settings` shows neither.
  The `mail` object also holds `reset`, the password reset by mail switched on,
  and `reset_excluded`, the role keys never mailed one
  (both left out while unset; AP Mail, Block 10).
  A role removed is taken out of `reset_excluded` in the same transaction,
  and a restore of the settings drops the keys of roles the box does not have.
  Switching it off, or leaving a role out,
  deletes the `reset` rows of `mail_links` of the users concerned and marks
  their queued reset mails (`mail_outbox`, kind `password_reset`) cancelled,
  as every change that voids a reset link does.
  A restore of the settings keeps it on only where it was on before
  and in the backup, and keeps the roles left out of both.
- A user's e-mail address (migration 0603; AP Mail, Block 6; docs/api-v1.md,
  "The e-mail address") is kept on the user's row in two states:
  `email_pending` waits, `email` with `email_verified_at` is verified.
  Only `Store.VerifyEmail`, within the transaction that redeems a `verify` link
  and after checking that the link's address is the one that waits,
  and `Store.ProviderEmail`, for an address a provider vouches for,
  set `email` to an address; `Store.SetEmail` writes `email_pending`,
  and at a removal it also empties `email` and fills `email_old`.
  A change or a removal moves the verified address to `email_old`
  for 7 days (`email_old_until`), after which the mail worker clears it.
  `email_old` receives the security notices and the `release` mail alone
  and never counts as the account's address
  (`UserEmail.InEffect` and `Owns` are the verified `email`;
  `Receives` and `Receiving` take in `email_old`).
  While `email_old` lasts it is not replaced:
  an address that was the account's between it and now goes at once,
  and its recipient in `mail_outbox` is forgotten as a removed one's.
  An `email_old` confirmed again is the account's `email`,
  and the address it replaces becomes `email_old`, for 7 days of its own.
  `email_changed_at` is written by every change of the account's address,
  a first verification and a removal included, never moves back,
  and is what `UserEmail.ChangedSince` returns;
  `UserEmail.SettledAt`, the later of it and `email_verified_at`,
  is what counts the time the account's address has stood.
  An address kept when its provider's identity stops vouching for it
  gets `email_verified_at` of that moment, since no mailed link ever proved it:
  `SettledAt` counts anew from it, and `email_changed_at` stays.
  `SetEmail` and `VerifyEmail` delete the user's rows of `mail_links` of the kind
  `verify` (a removal and a verification: all of the user's)
  and mark the user's queued verification mails in `mail_outbox` cancelled, not removed,
  in the same transaction;
  but `SetEmail` leaves both alone for the address that already waits.
  The verification mail, its link and the cancelling of the mail that waits are written
  in one transaction (`Store.QueueVerification`);
  the links mailed to the same address before stay, until one is redeemed or they expire.
  The three addresses are content columns: no index, no filter; they are matched in Go.
  A removal that leaves a user no address sets `email_removed`,
  and every `SetEmail` of an address clears it;
  `ProviderEmail` records the identity in `email_identity`,
  and `Store.settleDistrusted` unties the address once that identity
  is deleted or replaced, its provider is removed, the provider's `email_counts` is off
  or the provider gets another issuer or client id,
  in the transaction of each such write, as the action said (`AddressFate`):
  removed, as a removal of the user's does it (it becomes `email_old`,
  `email_removed` set where nothing waits), or kept, the column cleared.
  Nothing vanishes without trace but by the rule that the oldest address keeps its end.
  Where nobody is asked, in a restore's transaction and at the server's start
  (`DropUnvouched`, for what an older binary unlinked),
  the address is removed.
  While the identity stands, `Store.ProviderEmail` writes nothing.
  An address that becomes the one before through a change of the user's keeps its identity
  in `email_old_identity`: once that identity vouches no more,
  whatever the action says, the column is cleared and the address keeps its time.
  `email_changed_at` stays where the account's address does not change.
  A removed user's are cleared, the mark with them.
  Every change of the account's address that leaves `email_old` sets
  `email_release_due` and voids the user's `release` link and waiting mail;
  the mail worker mails the old address a new link
  and clears the mark once the mail is queued or never goes,
  and a restore clears it unsent.
  An older binary that removes a user does not know the columns
  and leaves the addresses on the removed row.
  They are restored with the user; a restored `email_pending` has no link.
  `email_identity` and `email_old_identity` have no foreign key;
  a restore maps both to the identity's new id as it takes the row,
  and an identity it does not bring leaves a value that vouches for nothing,
  so that the address is removed (`restorer.replace`).
  After a restore the addresses, the address before with its end
  and the time of the last change are those of the backup.
- `mail_address_resets` (migration 0607; AP Mail, Block 6) holds,
  for an address confirmed within the last 24 hours,
  its keyed mark (as a forgotten recipient of `mail_outbox`) and when.
  It is written in the transaction that confirms the address,
  and the mails to the address queued until then
  count no more into the share of an unverified address,
  and still into every other limit of the address.
  The mail worker removes a row after 24 hours.
  The table is never restored.
- `mail_links` (migration 0602; AP Mail, Block 5; docs/api-v1.md,
  "Mailed links") holds the links that can still be used, the token's hash only.
  The row is looked up by that hash, which is unique.
  A newer link of the same kind and user replaces the older one;
  `reset` links stand beside each other, each until it expires.
  A row goes when its link is used, has expired, or its user is removed or
  disabled, in the same transaction;
  a password set or removed, a one-time code given, a factor reset,
  a role change and a rename take the user's reset links.
  The `address` is a content column.
  The table is never restored, and a restore of the users or the integrations
  removes every row, so that no restore makes a link valid again.
- `mail_outbox` (migration 0600; AP Mail, Block 3; docs/api-v1.md, "Mail")
  holds a mail from the moment it is queued, one worker sending them.
  Its `body` (subject, text and the recipient's name) is sealed as a provider's
  client secret is, the row's `uuid` its additional data,
  so a box copied to another row does not open,
  and it is erased once the mail is sent or given up.
  A test mail goes outside the queue and has a row without body or recipient,
  written `sent` before its send and set `failed`, without `sent_at`,
  where it did not go: the day's bound of test mails counts both.
  The sealed text holds the recipient and the user too,
  and a row whose columns differ from it is not sent.
  The `recipient` is a content column: no query or index names it,
  and the server counts a recipient's limit in Go.
  Once an address is removed or replaced, or its user removed,
  the user's rows that no longer wait hold in its place a keyed hash of it,
  which the limits still count.
  A row that ends after its address went is hashed by the write that ends it,
  and a restore hashes what the restored users no longer have.
  The hash's key is derived from the key file, apart from the sealing key;
  after a new key file the limits no longer know the older hashes.
  A row sent, failed or cancelled goes after 30 days.
  A user removed or disabled, by a restore too, has its waiting mails cancelled,
  but a disabled user's security notices, which still go.
  A restore never replaces or removes a row of the table, and brings over
  from the backup the waiting security notices alone
  ("Restore by scope", section 7): a restore must not send an old link.
  One of `users` or `integrations` removes every link, and cancels every waiting mail
  that carries one (`reset`, `verify`, `release`).
  A server backup carries the table as it is
  (recipients readable, but the forgotten ones, bodies sealed).
- `roles`, `role_capabilities` and `capabilities_disabled` are the capability
  model of section 6;
  the first migration seeds the six default roles with their sets.
  `users.role_id` replaces the role text;
  `expires_at` is for guests, `invited_by` records who made a user.
- Provenance and the audit (decided 2026-11-06):
  every row a user can edit carries `updated_at` and `updated_by` (`users`,
  `roles`, `cubes`, `settings`; `preferences` belong to their user,
  a token to its user, a backup has `user_id`),
  and `created_by` where it says something (`roles`; `users.invited_by`).
  That is the current state's provenance, cheap to show ("changed by anna,
  3 days ago") without a join over the audit,
  and it survives the audit's retention.
  The audit is the history: every write, who, when, what,
  including the refused ones; it is append-only and pruned,
  so it cannot serve as the current state.
  `role_capabilities` has no timestamps: a row is inserted or deleted,
  never updated,
  and the change of a role's set is recorded on the role row (`updated_at`,
  `updated_by`,
  `version`) and in the audit with the capability added or removed.
  Sync (docs/server.md) replicates owned rows by `version` and `updated_at`,
  so those two are needed on every owned row regardless of the audit;
  a role replicates with its set.
- Times are `TEXT` because SQLite has no date type:
  a column declared `DATETIME` has numeric affinity and stores whatever is inserted.
  The choices are text in ISO 8601,
  integer seconds or milliseconds since the epoch, or a Julian day as a real.
  Text in RFC 3339 with the `Z` suffix sorts correctly,
  reads in `sqlite3` and in exports and diffs,
  is what SQLite's own date functions take,
  and maps to PostgreSQL's `timestamptz` without conversion;
  the cost is 20 bytes against 8 and a string comparison,
  which is nothing at this scale.
  The columns are declared `TEXT`, not `DATETIME`, on purpose.

### Measuring on a box

The store's benchmarks (`internal/store/events_bench_test.go`)
time the writer's batch of 100 events, `BenchmarkWriteEvents`,
and pages of 200 of the busiest Cube, `BenchmarkEventsPage`:
all of its events, its warnings, its errors, and with the server's rows.
They share one store a run, made by their first call:
a copy of a box's store when `MASSIMO_STORE_BENCH_COPY` names one,
grown to `MASSIMO_STORE_BENCH_ROWS` events (90,000)
with the newest 1000 events of its busiest Cube, cycled;
else rows of their own, as `TestEventsPageQuery` fills them,
3000 under `-short`.
No writer runs, so nothing is pruned,
and each batch adds its rows to the store the pages read.
`BenchmarkLogSettled` makes a store of its own of `MASSIMO_STORE_BENCH_ROWS` rows
at 204, the version before 0300,
and times migration 0303's statements, the open that takes 0300 to 0303,
the backfill and the downgrade to 204 on it, once.
CI runs each once, to see that it still runs, and compares no time.

On one of the owner's boxes, only with the owner's go:

1. `make store-bench` builds `dist/store-bench-linux-arm64` for a Pi 5 and
   `dist/store-bench-linux-armv6` for a Pi 1;
   built from two commits, they compare a change.
2. The owner copies the store as the service's user,
   `sudo -u _massimo massimo -env /dev/null -data /var/lib/massimo store backup /var/tmp/massimo-copy.db`
   (`server backup` from 0.22 on; the box may run an older release),
   and gives the copy to the user who runs the benchmarks.
3. Each binary runs on the copy, one after the other,
   its own store on the SD card (`TMPDIR=/var/tmp`, since `/tmp` is a tmpfs):
   `TMPDIR=/var/tmp MASSIMO_STORE_BENCH_COPY=/var/tmp/massimo-copy.db ./store-bench-linux-armv6 -test.run '^$' -test.bench . -test.benchtime 30x -test.count 5`.
   Its first line names the store, its events and their levels;
   each benchmark's line gives the time a batch or a page took (`ns/op`)
   and the events a page held.
4. The copy and the binaries are deleted;
   only the times leave the box, and the service and its file stay untouched.

### Migrations

`internal/store/migrations/NNNN_<name>.sql`, embedded with `go:embed`,
applied in order inside one transaction each,
with the version and the `min_reader` of each written to `schema_version`.
The numbers start at 1 and rise, each the one before plus 1
or the next multiple of 100 above it ("Two lines of releases", below).
The first file is `0001_initial.sql`, the whole schema above.
`0002_commands_auth.sql` (stage (b)) adds `users.auth_version`,
the `commands` table of docs/server.md item 7 (a parent row per write request
and a step row per engine command beneath it, with `parent_id`,
`idempotency_key`, `state`, `status`, `request` and `result`;
NOTE StoreUsers v1.0 of the plan: one table, `commands.keep_days` the retention)
and `audit.command_id`, additively.
`0007_opaque.sql` adds `users.opaque_record` and `users.opaque_ksf`,
the record of a password of `auth_version` 2 and its key stretching (section 6,
"The sign-in by OPAQUE"), additively:
a binary of before reads such a user as one with keys only.
`0009_events_sources.sql` (AP Logging v1.1, Block 3) makes `events` again,
since SQLite cannot drop the NOT NULL of `cube_id`:
a new table, every row copied with its id and uuid,
the old one dropped, the new one renamed, the indexes made.
It fills the new columns from each row's JSON:
the serial from the event or its device view,
else from another row of the same Cube and radio address,
else for the Cube's own C line the Cube's; the source from the event,
else `system` for a restore's,
`cube` for the Cube's own C line and for a row of no device,
`device` for the rest; the level `warn` for `disconnected`, `debug` for `hello`,
`info` for the rest.
It keeps `min_reader` 1:
a binary of version 8 reads its Cube's rows by `cube_id = ?`,
never meeting a NULL one, and writes rows without the new columns,
which take their defaults;
the writer of a binary of version 9 to 23 filled those (`source` empty) at its start,
and 0024 fills them once, the binaries since knowing no such rows.
`0011_events_warnings.sql` (AP Logging v1.2, Block 8) adds `events_cube_warn`,
an index of the log's warnings and errors alone (section 5, `events`),
additively: a binary of before writes and reads as it did,
and SQLite keeps the index for its rows too.
`0014_log.sql` (AP OneLog v1.1,
Block 4) makes `commands` again with `AUTOINCREMENT`,
for the reason 0013 gave the backups, and `events` again as `log`,
with `command_id` and `visibility`; it declares `-- foreign_keys: off`,
so the runner applies it with the foreign keys off, set outside its transaction,
since `DROP TABLE` with them on deletes the rows first,
which would set every `audit.command_id` to NULL and delete the steps;
it runs `PRAGMA foreign_key_check` before the commit.
It keeps `min_reader` 1 by a view:
`events` shows the log's columns as the binaries before it knew them,
and its `INSTEAD OF` triggers turn their insert,
update and delete into the log's.
SQLite counts no rows changed through a view,
so the prune of such a binary removes one chunk per Cube a pass;
the next pass goes on.
0024, which raises `min_reader`, dropped the view.
`0013_backups_autoincrement.sql` (AP BackupIds v1.0) makes `backups` again
with `AUTOINCREMENT`, as 0005 made it:
without it SQLite gives a new row the highest id plus one,
so a prune that removed the newest backup handed its id to the next.
The copy starts `sqlite_sequence` at the highest id left,
and the rename carries it to the new table;
an id pruned before the upgrade can still be given out once more.
It keeps `min_reader` 1: the columns and their meaning stay,
and a binary of before chooses a new id by the table's schema as well.
`0023_down_parts.sql` (AP StoreRaise v1.2, Block 1,
D1-D) adds `schema_version.down_sql`, additively: the down part of each version,
which the binary writes into its row at every start where the row has none (the
"down parts" rule below).
`0024_raise.sql` (AP StoreRaise v1.2,
Block 3) is the first migration that raises `min_reader`, to 24:
no binary built for 23 or earlier opens a file it migrated,
and each refuses it naming `massimo store downgrade -to <its version>`,
which the newer binary runs.
It drops what was kept for older binaries alone (the view `events`,
the fill of rows without a source, `cube_options`,
now `cubes.proxy_virtual`) and tidies the schema:
the backups' files in `backup_data`;
`effective_user_id` and `real_user_id` in `log`,
`audit` and `user_identities` (StoreRaise.D2-A;
`real_user_id` filled for every row with a user,
the audit rows of a call through an integration with its user's own);
an integration's users named `<uuid>:`,
`<uuid>:system` and `<uuid>:<subject>` under `users.integration_id`,
and `integrations` without `key`, `user_id` and `system_user_id`
(StoreRaise.D3-A, StoreRaise.D8-C); the columns of a replicated row on
`user_identities`, whose deletes are tombstones now,
and a uuid on `roles` (StoreRaise.D6-B); `tokens.revoked_at` as `deleted_at`
(StoreRaise.D7); a removed row's name unique among the live ones only,
the users' `-del-…` suffixes taken off (StoreRaise.D10-A, StoreRaise.D11-A);
and the rest of StoreRaise.D9-A (`commands.deleted_at` and `commands_cube_time`
gone, `auto_domains` a JSON array, `request_expires_at`,
a CHECK on `last_level`). It runs with the foreign keys off and makes a table
again as `<name>_new`, copied, dropped and renamed; `log` is altered,
never made again. Its down part, `0024_raise.down.sql`,
makes the file of version 23 again to the byte of `sqlite_master`,
every row a binary for 23 wrote as it was; its header names what it loses,
L1 to L8: who made a row where an integration acted for a linked user (L1),
the removed identities (L2),
the integration users' and the removed users' names,
made again by the rules of 23 (L3, L5), an integration's key,
made again from its name (L4), the role's uuid and a second row of one key (L6),
the time and the user of a Cube's option (L7),
and the never written `deleted_at` of tokens and commands (L8).
Several rows of one serial (a Cube added again after its removal,
StoreRaise.D15-C) are all kept: the one not removed keeps the serial,
else the newest removed, and each other, removed,
is `<serial>~<its id>` in `cubes.serial` alone, with its log, backups, rooms,
commands and audit rows;
`log.serial` and the serials in the rows' JSON stay as written.
A binary for 23 reads only the Cubes not removed, and every read of the log
is by `cube_id`, so their lines do not meet;
0024 takes the `~<id>` off again.
`0025_token_parent.sql` (AP MobileApp v1.1, Block 8, D31-A) adds
`tokens.parent_id` and its index, additively, keeping `min_reader` 24:
a session made from a key names it (section 6, "A session from a key").
A binary for 24 writes its tokens without the column and makes no session from a key;
one that revokes a key leaves the key's session live in its row,
which a binary since 0025 refuses, a session counting only while its key does.
The column has no foreign key, so that its down part,
`0025_token_parent.down.sql`, can drop it and the index;
it loses which key made a session, and only that.
`0026_backup_pending.sql` adds `backup_pending` (AP BackupWatch v1.0, Block 1),
additively, keeping `min_reader` 24:
a dirty Cube's windows of its automatic backup,
kept across a start (section 9 (e)).
A binary for 24 or 25 leaves the table alone and keeps its watch in memory,
as before;
a row it leaves behind, its backup taken without deleting it,
names another reference in `ref`, and this binary's next start deletes it.
Its down part, `0026_backup_pending.down.sql`, drops the table;
it loses the windows of a pending backup, and only that,
which the binary of 25 begins again at its first look.
`0100_token_revoke.sql`, the first of `main`'s block after the freeze of 0.17
("Two lines of releases"), adds `tokens.revoke_hash` and its unique index
(AP MobileApp v1.6, Block 21, D112-A), additively, keeping `min_reader` 24:
the hash of a token's revoke code (section 6, "A token's revoke code").
A binary for 24 to 26 writes its tokens without the column,
which this binary fills at a token's next use.
Its down part, `0100_token_revoke.down.sql`, drops the column and the index;
it loses the tokens' revoke codes, and only that.
`0101_token_maker.sql`, the second of `main`'s block,
after 0100 (AP KeyLife v1.0, Block 2, D5-A),
adds `tokens.made_by` and its index, additively, keeping `min_reader` 24:
the API key that made a key,
where the bearer of its making was that key (section 6, "Keys made by keys").
A binary for 24 to 100 writes its tokens without the column,
so a key it makes has no maker, and its revoke of a key,
by its id or by its code, leaves the keys that key made,
which a revoke by this binary of the key's own maker still reaches,
the makers being followed through a revoked key.
It keeps `min_reader` by the rules below:
it adds a nullable column and an index, and changes the meaning of no column.
What such a binary does not do, revoke the heirs and refuse a session whose key
is past its end, is its code's, not the file's:
`expires_at` and `parent_id` mean what they meant,
and a binary that runs reads them its own way,
as one for 24 left the sessions of a key it revoked (0025).
A raise would make every rollback to the 0.17 line, or to a binary of 100,
a downgrade of the file, and would protect nothing a file can carry:
the heirs a rollback's revoke leaves are reached again by this binary's
revoke of their maker's maker,
and no key has an end before AP KeyLife's Block 4.
The column has no foreign key, so that its down part,
`0101_token_maker.down.sql`, can drop it and the index,
taking the file back to 100;
it loses which key made a key, and only that.
`0102_token_idle.sql`, the third of `main`'s block, after 0101 (AP KeyLife v1.0,
Block 3, D7-A), adds `tokens.idle_exempt`, a column defaulted to 0, additively,
keeping `min_reader` 24:
an API key kept from the idle limit of the setting `auth.key_idle_days` (section 6,
"The life of a key").
A binary for 24 to 101 writes its tokens without the column,
so a key it makes is held to the limit,
and knows no idle limit at all, so it lets in a key this binary ends unused.
A raise of `min_reader` would not keep such a key out:
an end is a state read at each check and nothing is written (D6-A),
so the older binary that a downgrade serves would let it in all the same.
Its down part, `0102_token_idle.down.sql`, drops the column,
taking the file back to 101;
it loses which keys were kept from the limit, and only that,
and a binary of 102 or later that opens the file again holds every key to it.
AP KeyLife's Block 4, an API key's end date, adds no migration:
the end date is `tokens.expires_at`, a column of 0001 that every binary reads
for the token itself,
so a binary for 24 to 102 refuses a key past its end date too;
one before Block 2 lets in that key's session, as the paragraph of 0101 says,
which is its code's and not the file's, and `min_reader` stays 24.
Nor does Block 5, a key's new secret:
it writes the key's `tokens.hash` and a revoked row of the old hash,
columns of 0001 that every binary reads as this one does,
and moves `revoke_hash` (0100) with them,
so a binary for 24 to 102 lets the new secret in
and refuses the old one as a revoked token, and `min_reader` stays 24.
`0103_server_backups.sql`, the fourth of `main`'s block,
after 0102 (AP ServerBackup v1.0, Block 2),
adds the four tables of the server's backups and seeds `backup.retry` for `manager`,
additively, keeping `min_reader` 24:
a binary for 24 to 102 leaves the tables alone and ignores the capability.
Its down part, `0103_server_backups.down.sql`, drops the tables
and removes `backup.server` and `backup.retry` from every role,
taking the file back to 102;
it loses the catalogue, and only that: the files stay on their targets,
and a target added again is scanned for them.
`0104_push_identity.sql`, the fifth of `main`'s block,
after 0103 (AP IntegrationLeftovers v1.0, Block 1, D1-A, D2-A),
adds `push_subscriptions.identity_id`, with its foreign key to
`user_identities` and its index,
and `push_subscriptions.instance_id`, defaulted to `''`,
additively, keeping `min_reader` 24:
the identity a subscription made through an integration for one of its users
was made through, and the installation id of that call,
so that the end of the link removes it (section 5, `push_subscriptions`).
It removes the rows of before that were made so,
those whose user is not their key's user, which name no identity (D1-A):
no end of a link could take them,
and the integration's next subscription of its endpoint makes the row again,
whole, so no reader of the range needs them.
A binary for 24 to 103 writes its rows without the columns,
so one it makes through an integration for one of its users names no identity,
and this binary never sends to it (Block 2, D1-A);
its update of a known endpoint for another caller leaves the columns of
the row's maker before,
which this binary takes only where the row's key is a key of the identity's integration;
it sends to every row by its own rule, which is its code's and not the file's,
so a raise of `min_reader` would keep out nothing a rollback lets in.
The foreign key is the column's own, so that a restore by scope follows it as
it follows `token_id` ("Restore by scope", section 7),
and SQLite drops it with the column:
the down part, `0104_push_identity.down.sql`, drops the index and both columns,
taking the file back to 103;
it loses which identity and which installation made a row, and only that.
`0105_notifications_capability.sql`, the sixth of `main`'s block,
after 0104 (AP IntegrationLeftovers v1.1, Block 4, D11-A, D12-A, D16-A),
gives the capability `notifications` (section 6) wherever `preferences` is,
additively, keeping `min_reader` 24:
a row of `role_capabilities` beside every row of `preferences`,
a role of the owner's alike;
`notifications` in every `integrations.max_caps` that holds `preferences`,
the list sorted as the store writes it;
and a row of `capabilities_disabled` beside that of `preferences`,
with its time and its user.
It changes no row's `version` or `updated_at`, as 0022 and 0103 changed none,
so that `open_setup` names no default role it did not name before.
Where `preferences` is switched off for every role,
so is `notifications` from the update on (D12-A),
and the users of a role or a maximum without `preferences` get none (D11-A):
their subscriptions, still sent to before,
nothing asking `preferences` at a delivery, are kept and passed over.
A binary for 24 to 104 ignores the capability it does not know,
which none of its routes asks and its ceiling drops from a maximum,
and lets subscribe and notifies by `preferences`, as before,
which is its code's and not the file's;
its page saves no role and no maximum that holds `notifications`,
which its server refuses as a capability it does not know,
as a binary of 0.17 saves no manager holding `backup.retry` since 0103.
A role such a binary makes and an integration it approves hold no `notifications`,
so their users are told nothing once a binary of 105 runs again,
until the owner gives it.
A raise would make every rollback to 0.17, or to a binary of 104, a downgrade,
and keep nothing out.
Its down part, `0105_notifications_capability.down.sql`,
removes `notifications` from the three,
the other entries of a list in their order, taking the file back to 104;
it loses which roles, maxima and switch-offs held it, and only that.
`0106_token_secret_at.sql`, the seventh of `main`'s block,
after 0105 (AP KeyLife v1.2, Block 8, D12-A, D16-A), adds `tokens.secret_at`,
a column `NULL` where not written, additively, keeping `min_reader` 24:
when an API key last took a new secret (`RekeyToken`),
from which the idle clock counts as from a use (section 6,
"The life of a key").
A binary for 24 to 105 gives a new secret without the column
and counts the idle clock from the last use or the making alone,
so a key that took a new secret and stayed unused since may end there earlier than here,
as it did before 0106.
Its down part, `0106_token_secret_at.down.sql`, drops the column,
taking the file back to 105;
it loses when each key last took a new secret, and only that.
`0107_server_backup_errors.sql`, the eighth of `main`'s block,
after 0106 (AP ErrorCauses v1.0, Block 3, D3-A),
adds `error_code`, defaulted to `''`, and `error_params`, defaulted to `'{}'`,
to `server_backups` and to `server_backup_copies`,
additively, keeping `min_reader` 24:
the code of a backup's or a copy's `error` and the values its text names (section 5,
`server_backups`), `error` keeping the English text.
A row of before has its text alone.
A binary for 24 to 106 writes its rows without the columns;
its change of a row's error leaves the code and the params of the error before
beside the new text, until a binary of 107 or later writes the row again,
and a row whose error it takes away has no code,
whatever the columns hold, since a row without an error has none.
A raise of `min_reader` would make every rollback to such a binary a downgrade
and keep no more than that out.
Its down part, `0107_server_backup_errors.down.sql`, drops the columns,
taking the file back to 106;
it loses the codes and the params, and only that:
the errors' texts stay.
On a store of 500 000 log rows (149 MB,
a tenth with a user) a desktop took 2.0 s for the raise,
its copy `massimo.db.before-24` included, and 2.2 s for the down part,
its copy included (`TestRaiseTimes` with `MASSIMO_STORE_RAISE_ROWS`;
not measured on a Raspberry Pi yet).
`0108_token_from.sql`, the ninth of `main`'s block,
after 0107 (AP KeyLife v1.3, Block 11, D25-A, D44-A),
adds `tokens.allowed_from` and `integrations.key_from`,
columns `NULL` where not written, additively, keeping `min_reader` 24:
the addresses and CIDR ranges an API key is held to,
each as `netip.Prefix.String` writes it, joined by commas,
and those an integration's approval gives the key it collects;
a session made from a key is held to its key's list, read at each request;
an entry that does not read lets no address in.
A binary for 24 to 107 ignores the columns and lets such a key in from anywhere,
so a rollback to one loosens every key held to addresses until a binary of 108 runs again.
Its down part, `0108_token_from.down.sql`, drops both columns,
taking the file back to 107;
it loses which keys and integrations were held to addresses, and only that.
`0109_token_manages.sql`, the tenth of `main`'s block,
after 0108 (AP KeyLife v1.3, Block 12, D26-A, D45-A),
adds `tokens.manages_users`, `INTEGER NOT NULL DEFAULT 0`, additively,
keeping `min_reader` 24: 1 for an API key held to addresses that,
used directly, adds users, sets other users' passwords and gives them roles
without the password.
The store refuses it on a key without `allowed_from`,
and a list removed while it is on (`ErrSwitchNeedsFrom`),
judged on the row as it is written.
A binary for 24 to 108 ignores the column and asks such a key as any.
Its down part, `0109_token_manages.down.sql`, drops the column,
taking the file back to 108;
it loses which keys were switched, and only that.
`0200_token_bind.sql`, the first of 0.19's block,
after 0109, which closed 0.18's (AP MobileApp v1.7, Block 22, D147-E),
adds `tokens.bind_key`, `tokens.refused_from` and `tokens.refused_at`,
columns `NULL` where not written, additively, keeping `min_reader` 24:
`bind_key` is the public key of the key pair the phone keeps in its Keystore,
an SPKI in base64url, P-256 alone, which the server checks the phone's
signature against (`internal/server/keyproof.go`) and from which no secret
of the phone's can be had;
a session made from a key reads its key's, as it reads its key's list,
and holds none of its own.
`refused_from` and `refused_at` are the address and the time of the last
request of a key, or of its session, refused for a missing or wrong signature
or for an address outside the key's list (D150-F),
written at most once a minute per key, on the key's row.
The store refuses a key made with `bind_key` and a list or the switch
(`ErrBindWithList`; D156-C).
A binary for 24 to 109 ignores the columns and takes a bound key as any key,
its signature not asked for,
so a rollback to one loosens every bound key until a binary of 200 runs again
(D155-C).
Its down part, `0200_token_bind.down.sql`, drops the three columns,
taking the file back to 109;
it loses which keys were bound and each key's last refusal, and only that.
`0201_second_factor.sql`, the second of 0.19's block,
after 0200 (AP SecondFactor v1.1, Block 1, D74-A),
adds the tables `user_factors` and `recovery_codes`,
`roles.second_factor` and `tokens.factor`, the last two defaulted to 0,
and is the second migration that raises `min_reader`, to 201 (section 6,
"The second factor").
It only adds, but a binary from before it reads none of it
and would sign a user who has a second factor in with the password alone,
so no such binary opens the file:
the store copies it to `massimo.db.before-201` first,
a binary for 200 or earlier refuses it naming `massimo store downgrade`,
and the rollback of `massimo service update` runs that itself.
Every migration after it keeps `min_reader` at 201 or above and brings a
down part.
Its down part, `0201_second_factor.down.sql`,
drops the two tables and the two columns, taking the file back to 200;
it loses every second factor and its recovery codes,
which roles require one and which tokens passed one, and only that.
`0202_second_factor_marks.sql`, the third of 0.19's block
(AP SecondFactor v1.12, Block 13, D98-C),
adds the tables `capabilities_second_factor` and `setup_codes` and the columns
`users.provider_2fa` and `users.factor_begun`, both defaulted to 0
(the latter set for who has a factor), drops `roles.second_factor`,
which the capabilities' marks replace and no release has,
and takes the mark from every session of a sign-in whose user has no factor or
has an account at a provider: a build of 201 marked a provider's session
without a code, and the row does not say which sign-in made it.
It raises `min_reader` to 202: a binary for 201 reads neither the marks nor a
one-time code's lock on a sign-in, and so would ask less.
Its down part, `0202_second_factor_marks.down.sql`,
must not ask less than 202 did:
every role, the integration's left out, that holds a marked capability,
or one that includes a marked one, requires the factor in their place,
and the role `owner` where anything is marked.
It loses which capabilities were marked, a role requiring the factor in their
place;
the one-time codes,
so that a user a reset locked to a code signs in with the password alone
unless their role requires a factor,
and a user with a code in place of a password cannot sign in until a password
is set;
and who had the sign-in through a provider ask the second factor.
`0203_password_changed_at.sql`, the fourth of 0.19's block,
after 0202 (AP UiCleanup v1.0, Block 1, D67-A),
adds `users.password_changed_at`, a time, `NULL` where not written,
additively, keeping `min_reader` 202:
when the user's password was last set.
Every write of a password sets it and every removal empties it
(`AddUser` and its kin, `SetPassword`, `SetOpaqueRecord`,
a password chosen at a one-time code's sign-in, a rename, Key only and a
one-time code in a password's place);
neither the rehash of a hash at a sign-in nor the move of a user to
`auth_version` 2 there changes it ("The sign-in by OPAQUE"),
and a password set before this migration has no date until it is changed.
A binary for 202 ignores the column and writes passwords without it,
so after a rollback to one and back a password changed meanwhile shows the
older date;
one removed meanwhile leaves its date in the row,
which the API does not give for a user without a password.
Its down part, `0203_password_changed_at.down.sql`, drops the column,
taking the file back to 202;
it loses when each password was set, and only that.
`0204_session_handover.sql`, the fifth of 0.19's block,
after 0203 (AP ServerTrust, Block 14, D46-B, D52-A),
adds `tokens.handover_hash`, `handover_expires_at` and `handed_over`
with their index, additively, keeping `min_reader` 202
("A session taken to the home address").
A binary for 202 ignores them; it has no exchange,
and writes passwords without emptying a hash,
so after a rollback to one and back a handover token of before
lives out its four hours at most.
Its down part, `0204_session_handover.down.sql`, drops them,
taking the file back to 203;
it loses the handover tokens held, and which sessions were moved home.
`0300_log_setpoints.sql`, the first of the block after 0204
("Two lines of releases"; AP SetpointHistory v1.1, Block 2),
adds `log.room_id` and `log.set_by` with the indexes `log_room_time`,
`log_set_room` and `log_set`, additively, keeping `min_reader` 202
(section 5, `log`).
A binary for 202 or later reads the file and writes its log rows without them.
Its down part, `0300_log_setpoints.down.sql`, drops the indexes and the columns,
taking the file back to 204;
it loses the room and the setpoint source of every log row, and only that.
`0400_devices.sql`, the first of AP Apartments' block,
after 0303 (AP Apartments v1.1, Block 1),
adds the `devices` table and `log.device_id`,
additively, keeping `min_reader` 303 (section 5, `devices`):
a binary for 303 reads the file and ignores the table and the column.
`log.room_id` and its index are `0300_log_setpoints`'.
The devices are in restore scope `cubes` beside the rooms, the log's columns
stay in `history`, which restores alone, and each foreign key is
`ON DELETE SET NULL` ("Restore by scope", section 7), so a restore of one
scope leaves the other side: a `cubes` restore of an older backup removes a
newer life and clears the log rows that named it, their room left intact.
The down part, `0400_devices.down.sql`, drops the table and the column,
taking the file back to 303;
it loses the devices' lives and the life of every log row, and only that.
`0401_devices_replaced.sql`, the second of AP Apartments' block,
after 0400 (AP Apartments v1.2, Block 2a),
adds `devices.replaced_as`, how a replacement ended a life,
additively, keeping `min_reader` 303 (section 5, `devices`):
a binary for 303 to 400 reads the file and ignores the column.
It is needed because a replaced device's return is told apart by it:
a life a replacement ended while the device was hidden,
or kept paired in room 0, from one whose device was removed from the Cube,
which comes back as any re-paired device;
the room of the ended life is its row's `room_id`, kept.
The down part, `0401_devices_replaced.down.sql`, drops the column,
taking the file back to 400;
it loses how each replaced life was replaced, and only that:
a replaced device back then starts its life without the alert.
The binary for 400 that reads the file then,
as one for 303 to 400 reads a file of 401,
offers the revival of a replaced life again, as Block 2 did:
`replaces_id` stays, but that binary does not read it there,
and a revival it takes leaves a live life that its successor's `replaces_id` still names.
`0402_apartments.sql`, the third of AP Apartments' block,
after 0401 (AP Apartments v1.4, Block 4),
adds the three tables of the apartments, `apartments`,
`apartment_rooms` and `apartment_users`, and the column `cubes.tz_rules`
(edited in place for D51-E, the file being unreleased),
additively, keeping `min_reader` 303 (section 5, `apartments`):
it only adds tables, indexes and a column with a default,
and a binary for 303 to 401 reads the file and ignores them,
which none of its routes asks, so a rollback is no downgrade;
a raise of `min_reader` would keep out nothing a rollback lets in.
The apartments are in their own restore scope,
`apartments` ("Restore by scope", section 7).
The down part, `0402_apartments.down.sql`, drops the three tables
and the column `cubes.tz_rules` and deletes the capability `apartments` from `role_capabilities`,
`capabilities_disabled` and `capabilities_second_factor`
(as 0105's does for `notifications`),
taking the file back to 401; it loses the apartments,
their rooms and their stays, which roles held `apartments`,
and whether it was switched off or asked for a second factor, and only those.
A binary for 303 to 401 ignores the capability `apartments`, which it does not know
and none of its routes asks;
its server refuses to save a role that holds it, as a capability it does not know,
until the owner takes it out there.
The down part leaves none behind, so that a file at 401 holds none.
`0403_labels.sql`, the fourth of AP Apartments' block (Block 5),
adds the four label tables (section 5, `room_labels` and the others),
additively, keeping `min_reader` 303: it only adds tables and indexes,
and a binary for 303 to 402 reads the file and ignores them,
which none of its routes asks, so a rollback is no downgrade.
The labels are in the restore scopes of their targets
(`room_labels` and `device_labels` in `cubes`, `apartment_labels` in `apartments`,
`role_labels` in `users`). The down part, `0403_labels.down.sql`,
drops the four tables, taking the file back to 402; it loses the labels.
`0404_cubes_proxy_enabled.sql`, the fifth of AP Apartments' block (Block 8),
adds the column `cubes.proxy_enabled`,
1 by default, so that no Cube loses its proxy by the migration,
additively, keeping `min_reader` 303.
A binary for 303 to 403 reads the Cubes by the columns it knows,
ignores the new one,
and ignores the setting `proxy.enabled` too, which it does not know,
so it starts every configured proxy listener.
A raise of `min_reader` would keep nothing out that matters:
the older binary that a downgrade serves would run the proxy all the same,
and no row it reads or writes is wrong for it.
The column is in the restore scope `cubes` with the rest of the row.
The down part, `0404_cubes_proxy_enabled.down.sql`, drops the column,
taking the file back to 403; it loses the Cubes' switches.
`0405_scope_bound.sql`,
the sixth of AP Apartments' block (Block 9, part 9a, D57-A),
adds `roles.guest`, `users.bound_by_maker`,
`users.scoped` and the table `user_bounds` (section 5, `roles`,
`users` and `user_bounds`; section 6, "The scope of a user"),
and sets two kinds of rows,
the guest flag of the built-in `guest` role and `users.scoped` of every user
that holds a stay row,
and takes from every guest role the capabilities it may not hold
(D59-A, D60-B; section 6): the built-in `guest` loses `configure`
where 0302 left it in a set an owner changed.
It raises `min_reader` to 405:
a binary for 303 to 404 knows no scope,
and reading the file it would give every guest and every scoped user
its role's whole reach.
A binary for 404 or earlier refuses the file,
naming `massimo store downgrade -to <its version>`,
and the rollback of `massimo service update` runs that itself;
the store copies the file to `massimo.db.before-405` first.
The guest flag's `CHECK` refuses a write, a restore's among them,
that sets it on `owner` or `integration`.
The new table is in the restore scope `users` ("Restore by scope", section 7).
The down part, `0405_scope_bound.down.sql`,
must not reach more than 405 did:
it disables every user that 405 scopes, before it drops what says who is scoped,
and an owner turns each back on by hand,
after which that user has its role's whole reach in 0.21 or older.
A user is scoped as the scope of a user is (section 6, "The scope of a user"):
where its role carries the guest flag (the built-in `guest` included),
where `users.scoped` or `users.bound_by_maker` is set,
or where it holds a stay row that is not deleted,
of any date and any apartment, the removed ones included.
A stay row that was deleted (a coming stay ended, or a purge) scopes no one,
so a user whose rows were all deleted and whose flag was cleared is not disabled:
it reaches its role's house in 0.22 too.
A removed user, which no binary lets in, is left as it is.
A user of the role `owner` is never disabled,
a scoped one being a data anomaly (a restore's):
it holds every capability in 0.21 as in 0.22,
and the file must keep an enabled owner.
It touches no session or key:
a disabled user is refused at every request,
and by the event stream at each keep-alive, whatever token it holds,
and the tokens work again where the user is turned on.
The capabilities 405 took from the guest roles are not given back:
a binary for 404 gets a guest with fewer capabilities,
and its users are disabled anyway.
It then drops the table and the three columns, taking the file back to 404;
it loses which users were bound, which were flagged scoped,
which roles were guest roles and the makers' copies,
and every scoped user is disabled,
the guests that existed before the upgrade among them.
`0301_config_runs.sql` (AP HouseSettings v1.5, Block 3)
adds the tables `config_runs` and `config_run_values`
with the indexes `config_runs_cube` and `config_runs_command`,
additively, keeping `min_reader` 202.
A binary for 202 or later reads the file, neither resumes nor locks,
and leaves the rows.
Its down part, `0301_config_runs.down.sql`, drops both tables,
taking the file back to 300; only the settings runs are lost.

`0302_guest_without_configure.sql` takes `configure` from the role `guest`
where it still holds exactly its seeded set, `read`, `setpoint` and `configure`
(section 6); a set an owner changed stays as it is.
It keeps `min_reader` 202: a binary for 202 or later reads the set like any other.
Its down part changes nothing, taking the file back to 301:
a set of `read` and `setpoint` may be one an owner narrowed,
and a downgrade gives nobody a capability.

`0304_config_run_steps.sql`, after 0303 (AP HouseSettings v1.16, Block 8),
adds the tables `config_run_restores` and `config_run_steps`
(section 5, "config_run_restores").
It only adds, and keeps `min_reader` 303:
a binary from before it finds a run of the kind `restore` without values
and ends it without sending anything.
Its down part, `0304_config_run_steps.down.sql`,
drops both tables and deletes the runs of the kind `restore`,
taking the file back to 303.

`0303_log_settled.sql`, after 0302 (AP AlertsStored v1.3, Block 1, D1-A, D3-A),
adds `log.settled_by_id`, the line that settled a warning or an error,
and the index of the open rows, `log_open`
(section 9 (d), "The open alerts").
It raises `min_reader` to 303 though it only adds:
a binary for 302 or before writes the lines that settle a row without saying so on the row,
and the backfill, once through, would not look at them again,
so that the alert would stay open for good after a rollback and back.
The rows that are there are not touched in the migration;
the server brings them to the same state in the background.
Its down part, `0303_log_settled.down.sql`,
drops the index and the column, taking the file back to 302;
it loses which line settled what,
which a binary for 302 works out at each read,
and which the backfill works out again after an update.
Both delete the setting `log.settled`, how far the backfill is,
so that it reads the rows a binary for 302 wrote meanwhile.
On a log of 1,000,000 rows, 520 MB, at 204, a third of them warnings
and 1000 of them failed commands that nothing settles
(`BenchmarkLogSettled`), on a PC with several times the work it has cores for,
where the processor time counts and not the clock,
the migration's statements take about 2 s of it,
and the open from 204, which takes 0300 too, took 11 s,
nearly all of it the copy of the file that a raise makes first;
the backfill took 2 min 30 s in the background,
and `massimo store downgrade` to 204 with its copy 19 s.
Emulated as a Pi 1 (`qemu-arm`, arm1176) on the same PC
the statements take 29 to 34 s (nine runs, 30 s in the middle),
and the open, the backfill and the downgrade took 2 min 44 s, 39 minutes and 3 min 14 s.
An index of the same rows in the order of their ids took 26 s there;
the rest is the sorting by kind, visibility and level.
The open of so large a log can so take longer than the 2 minutes
`massimo service update` waits for the server (`-health-timeout`);
of 300,000 rows it took 40 to 50 s.
The backfill's time grows with the failed commands left open too,
which each command acknowledged after them is held against.

`0500_units.sql` (AP HeatSource v1.3, Block 1)
adds the table `units`, `commands.unit_id`, `log.unit_id`
and `integrations.units_to_integrations` (off),
additively, keeping `min_reader` 405.
The units are in a restore scope of their own, `units`
("Restore by scope", section 7).
A unit keeps its integration (`ON DELETE RESTRICT`),
so a restore of `integrations` alone keeps the row of one it removes,
marked removed: its units stay in the table,
no list or read of the store shows them,
and the restore repairs nothing.
A unit reads as available only while its integration is active,
whatever its row says, since a restore can bring back one that says so.
The down part, `0500_units.down.sql`, drops the table and the three columns,
taking the file back to 405;
it loses the units, and which commands and log rows were a unit's.
`0501_units_capabilities.sql` (AP HeatSource v1.3, Block 2,
HeatSource.D9-A)
adds the capability `units.read` to every role that holds `read`
and `units.control` to every role that holds `setpoint`
and is no guest role,
and both, by the same rules, to every integration's maximum (section 6);
what is switched off for every role, or asks for a second factor,
comes along (HeatSource.D17-A), from `read` to `units.read` and from `setpoint`
to `units.control`, with its time and user
(`capabilities_disabled`, `capabilities_second_factor`), guest roles or not,
so that the upgrade fails closed; no version changes.
It only adds rows and entries of a list, and declares `min_reader` 405.
A binary for 405 reads the file, its routes asking for neither,
and is restricted by the grants, failing closed:
its server refuses even a rename of a guest role that holds one
(400 `guest_capability`),
and a role's set that still names one (400 `capability_unknown`)
or an integration's maximum that does (400 `integration_capability_beyond`).
Its page draws no switch for the two but sends them back
with a role that is no guest role and with an integration's maximum,
so there they are taken out through the API alone;
a guest role's capabilities save on the page, which leaves them out.
A scoped holder of `guests` cannot manage guests there,
since its scope keeps neither and the guest role holds `units.read`.
Refused there too, for want of `units.*` in that binary's own list
of capabilities, which is where the owner's come from
(a regular user holds what their role's set in the file names):
enabling a disabled role that holds them;
enabling a disabled integration again,
or attaching to one, without naming a maximum,
and accepting an instance, where the integration's maximum holds them
(403 `capability_required`);
and giving an integration's user, as a holder of `integrations`
without `users`, a role that holds them (403 `role_beyond_integration`;
the list of assignable roles on the old page
omits such roles for every caller).
The remedy is to take `units.*` out of the role's set
or the integration's maximum through the API first;
that write passes, since it adds nothing.
After a rollback and a second upgrade the migration does not run again,
the file staying at its version:
a switch-off, a second-factor mark or a removal of `setpoint`
made under the old binary is not followed by `units.control`,
nor one of `read` by `units.read`,
so the administrator checks both capabilities afterwards.
The down part removes both from the roles, the maxima,
the switch-offs and the second-factor marks;
it runs in a downgrade below 405 alone,
since `massimo store downgrade -to 405` finds nothing to do.

`0502_unit_labels.sql` (AP HeatSource v1.3, Block 7)
adds the table `unit_labels`, additively, keeping `min_reader` 405.
A rolled-back binary of 405 to 501 reads the file and ignores the table,
so it shows the source's names alone;
where it prunes a deleted unit, the unit's labels go with it, by the foreign key.
Its restore of `units` does not know the table:
the labels of a unit that stays are kept as they are,
those of a unit it removes go with the unit,
and none comes from the backup.
The down part, `0502_unit_labels.down.sql`, drops the table,
taking the file back to 501; it loses the labels.

`0503_apartment_units.sql` (AP HeatSource v1.3, Block 9)
adds the table `apartment_units` (section 5, `apartment_units`),
additively, keeping `min_reader` 405.
It is in the restore scope `apartments` ("Restore by scope", section 7).
A rolled-back binary of 405 to 502 reads the file and ignores the table,
and its restore of `apartments` takes no unit from the backup.
The down part, `0503_apartment_units.down.sql`, drops the table,
taking the file back to 502; it loses which units were in which apartment.

Rules:

- A migration is additive when it only adds tables,
  nullable or defaulted columns, or indexes; it keeps `min_reader`.
  It may also remove rows that no reader in its range needs,
  and its paragraph above says why (0104),
  and add rows, or entries to a list a column holds,
  that a reader in its range ignores (0022, 0103, 0105),
  or take a capability from a default role's seeded set (0302).
  A binary built for schema version N opens a file at version M > N when
  `min_reader` of M is at most N, ignoring what it does not know.
  This is what makes a rollback of the binary safe (section 8).
- A migration that drops or renames something, or changes a meaning,
  raises `min_reader` to its own version,
  and the store copies the file to `massimo.db.before-<version>` first,
  with the WAL checkpointed,
  so that a rollback to an older binary has a file it can open.
  The log says so.
- Massimo never removes a copy,
  and reads none by itself:
  both kinds stay until someone deletes them.
  A `massimo.db.before-<version>` copy is the file as it was before that
  migration;
  putting it back runs no down part, and loses everything written since;
  it is the way back where neither the binary nor the file has a down part.
  Delete it once you will not go back to a release from before that
  migration, or would do so by `massimo store downgrade`, which keeps what
  was written since.
  A `massimo.db.before-downgrade-<version>` copy holds what the downgrade
  dropped;
  delete it once none of that is wanted back.
  A copy holds the password and key hashes of its time,
  and is as sensitive as the file (mode 0600).
- A binary that finds a file with `min_reader` above its own version
  refuses to start with a message naming the copy and the versions;
  it never downgrades a file by itself.
- The down parts: a migration whose `min_reader` is above 1,
  the one that raised it and every one after it (an additive one too,
  since it was made on the raised schema), comes with `NNNN_<name>.down.sql`,
  plain SQL that undoes it;
  `TestRaisingMigrationsHaveDownParts` fails without one.
  The binary embeds them and writes each into `schema_version.down_sql` of its version,
  so that the file carries them for a binary that knows the version by its row alone.
- `massimo store downgrade -to <N>` takes the file back to what a binary for
  schema version N opens: it undoes, newest first,
  the migrations from the first whose `min_reader` is above N up to the file's version,
  in one transaction with the foreign keys off and checked before the commit,
  and deletes their `schema_version` rows;
  the additive migrations before that first one stay,
  since N's binary reads them, so the file can end above N.
  The SQL of each comes from the binary that runs it, else from the file.
  It needs the file alone: it opens it with `locking_mode=EXCLUSIVE`,
  so a running `serve`, which holds a shared lock, makes it fail
  ("stop the service first"), and nobody opens the file while it runs.
  It copies the file first to `massimo.db.before-downgrade-<version>` (`-2`,
  `-3` where an earlier downgrade left that name),
  owned by the file's owner where root runs it.
  A version without a down part in either stops it before anything changes,
  naming the `massimo.db.before-<version>` copy as the way back.
  It loses what the newer schema added, and only that.
- The rollback of `massimo service update` (after a failed health check,
  and `-rollback`) asks the binary it put back whether it opens the file (its
  `store info`, which names its schema version N also in its refusal);
  where it does not, the rollback stops the service,
  runs the binary it set aside (`.failed`, after `-rollback` `.prev`,
  the newer one) as `store downgrade -to <N>`, else,
  after a failed health check, the binary put back,
  which is the one that ran the update and downgrades by the file's own down parts,
  and says what it did in the update's status (docs/admin/updates.md,
  "The store").
  The update runs as root and opens no store itself:
  where root runs them, both binaries run as the owner of `massimo.db`.
  apt, brew and the Windows installer never downgrade a binary.
- The store refuses a file it did not create (no `schema_version`
  table) rather than migrating a stranger's database.
- Tests: migrating an empty file to the latest version,
  migrating a file at every earlier version,
  opening a newer additive version with an older reader,
  and a test-only raise undone by its down parts,
  from the binary and from the file,
  to the schema of a fresh file (`downgrade_test.go`).
  For 0024 (`raise_test.go`, StoreRaise.D14-A): each release's dump,
  migrated to the newest version and downgraded for its own release,
  equals the dump migrated only as far as that downgrade stops,
  in `sqlite_master` and in every row but for the columns of the losses (`losses0024`,
  which names them by L1 to L8)
  and the guest's `configure`, which 0302's down part does not give back;
  a store of version 23 with a row of every kind 0024 changes goes up and down again so,
  and the losses themselves are checked where the raised schema holds what 23 cannot;
  two rows of one serial go down and up again with all their rows,
  the log byte for byte.
  The comparison takes `sqlite_sequence` as a table like any other, so the
  AUTOINCREMENT counters of `backups` and `commands` are compared too.
- The stores the releases wrote: `internal/store/testdata/releases/<tag>.sql`
  is the text dump of the store a release's `serve` wrote against the fake Cube,
  one for each release since the store came (v0.7.0-alpha.1),
  made by `tools/store-fixture/make.sh <tag>`,
  and since 2026-11-12 by `make release` itself:
  it dumps `HEAD` under the coming tag's name and flavour
  (`make.sh --ref HEAD --flavour <flavour> <tag>`),
  the release commit changing only the changelog,
  and commits the dump as `test(store): The store <tag> writes` before the release commit,
  so that the tag holds its own dump;
  the release CI's `sign` refuses a tag without it.
  The script builds the tag and sends every release the same requests:
  the settings, setpoints, a room renamed, a user and a key,
  a backup by hand, each where the release takes it.
  Then it dumps the release's own `store backup` with `sqlite3 .dump`.
  A dump is text, so a review reads it and `tools/identifiers` checks it;
  only placeholders reach it.
  `TestMigratesReleasedStores` loads each as its release left it and opens it,
  which migrates it:
  the file stays sound, no table loses a row (0104's removal included,
  since no release's dump holds a subscription made through an integration),
  `events` keeps exactly its own,
  every event has its source, and the log, the users and the backups read;
  its schema is a fresh store's, compared by SQLite's pragmas
  (each table's columns with type, `NOT NULL`, default and key,
  its foreign keys and its indexes), not by the text of the statements;
  and no column holds fewer values that are not NULL than before,
  but for the columns a migration moves, drops or empties on purpose,
  which the test lists with the migration and the reason (`columnFates`);
  `TestReleasedStoresDownAgain` takes each down again (above).
  Each release's file is so migrated by every later binary;
  a tag's own dump, at its binary's schema, is opened as it is.
- `store.sql`, beside the migrations, is the schema they make of an empty file,
  generated, never edited by hand:
  every table as SQLite keeps its statement (an added column at its end),
  each followed by its indexes, by name,
  under the schema version and its `min_reader`.
  `TestStoreSQL` (`migrate_test.go`) fails, naming the first line that differs,
  until a new migration writes it again with
  `go test ./internal/store -run TestStoreSQL -update`;
  the file goes into the migration's commit,
  so that its pull request shows the migration's effect as a difference of it.
  It is for reading: it is no migration,
  the binary embeds only the numbered files,
  and a store is made by the migrations alone,
  which insert rows as well (the roles and capabilities, the node and tenant
  ids) and are the path every upgrade takes.
  One file is enough, since git keeps each version's
  (`git show <tag>:internal/store/migrations/store.sql`).
  `TestMigrationFilesNamed` holds the directory to the numbered migrations and
  `store.sql`: a file of another name would be skipped without a word.

`0600_mail_outbox.sql` (AP Mail v1.0, Block 3) adds the table `mail_outbox`
(section 5), and keeps `min_reader` 405: a binary for 405 does not know it.
Its down part drops the table, with the mails waiting in it.
A downgrade runs it last of mail's down parts,
so that it also deletes what mail wrote into older tables:
the settings `mail`, `mail.password` and `mail.off_by_restore`,
and the rows of the capability `mail`.

`0601_users_lang_seen.sql` (AP Mail v1.0, Block 4) adds `users.lang_seen`,
the first range of a sign-in's `Accept-Language`
that is one of the six UI languages,
and keeps `min_reader` 405: a binary for 405 writes users without it.
It is written as the last login is, with no new version of the row,
and by a sign-in that ends in a session alone.
A mail to the user is written in it
where the user's `ui` preference names no language (docs/use/web-account.md, "My settings").
Its down part drops the column.

`0602_mail_links.sql` (AP Mail v1.0, Block 5) adds the table `mail_links`
(section 5), and keeps `min_reader` 405.
Its down part drops the table: the links mailed and not used open nothing.

`0603_users_email.sql` (AP Mail v1.0, Block 6) adds a user's e-mail address,
`users.email`, `email_verified_at`, `email_pending`, `email_old` and `email_old_until`,
and `auth_providers.email_counts` (section 5), and keeps `min_reader` 405:
the columns are additive, empty where not written.
Its down part drops the six columns: the addresses are lost.

`0604_users_email_removed.sql` (AP Mail v1.0, Block 6) adds `users.email_removed`,
and keeps `min_reader` 405: additive, 0 where not written.
Its down part drops the column: a provider may then fill a removed address again.

`0605_users_email_changed.sql` (AP Mail v1.0, Block 6) adds `users.email_changed_at`,
and keeps `min_reader` 405: additive, NULL where not written
but for an address verified before, which takes `email_verified_at`.
Its down part drops the column.

`0606_users_email_identity.sql` (AP Mail v1.0, Block 6) adds `users.email_identity`,
and keeps `min_reader` 405.
Its down part drops the column: a provider's address then stays when its identity goes.

`0607_mail_address_resets.sql` (AP Mail v1.0, Block 6)
adds the table `mail_address_resets`
(section 6), and keeps `min_reader` 405.
Its down part drops the table.

`0608_users_email_release.sql` (AP Mail v1.0, Block 6) adds `users.email_release_due`,
and keeps `min_reader` 405: additive, 0 where not written.
Its down part drops the column.

`0609_users_email_old_identity.sql` (AP Mail v1.0, Block 6)
adds `users.email_old_identity`, and keeps `min_reader` 405.
Its down part drops the column:
an address before that a provider verified then stays when its identity goes.

`0610_users_factor_asked.sql` (AP Mail v1.0, Block 8) adds `mail_outbox.asked_factor`
and `users.factor_asked_at`,
when the user last asked a manager to reset the second factor
(docs/api-v1.md, "Asking a manager to reset the factor"),
and keeps `min_reader` 405: a binary for 405 writes users without it.
It is written with no new version of the row.
Its down part drops the two columns.

`0611_users_password_mail_from.sql` (AP Mail v1.0, Block 11) adds
`users.password_mail_from`,
from when the account's password counts for the sensitive mail settings;
NULL where nothing waits, and for every password set before the migration.
The writes that start a wait and those that never do are in
docs/api-v1.md, "Mail: /api/v1/mail and /api/v1/mail/test", "The wait".
The store notes it in the transaction of the write,
the latch `auth.way_in` read and set there too.
A write says that the command line makes it on the box
by its `by`, `store.FromBox`; every other one counts as made over the network.
A new wait never shortens one that runs.
A value that cannot be read refuses what waits for it.
It keeps `min_reader` 405: a binary for 405 writes users without it.
Its down part drops the column.

#### Two lines of releases

A release may come from a fix line, `maint/<x.y>`, while `main` goes on,
so the numbers come in blocks of 100.

- The fix line numbers within the current block (0027, 0028, …).
  `main` starts the next hundred at the freeze that cuts the fix line (0100).
- `loadMigrations` takes each number as the one before plus 1,
  or the next multiple of 100 above it: 0026 to 0100 is a new block,
  0026 to 0050 or to 0200 is refused, and so is a number twice.
  The error names the file.
- The store never applies a number below its own version.
  A store of `main`'s block skips the fix line's files,
  which `main` holds since the fix line merges upward.
- A change of the fix line that `main` needs as well gets a copy at the top
  of `main`'s block, written for `main`'s schema and guarded,
  so that it does nothing where the change is in place:
  on a store that came from the fix line,
  and on a fresh store, which runs every file in order
  and so takes the fix line's migration first.
- A fix line's migration is additive and guarded:
  a new table, column or index,
  `IF NOT EXISTS`, or a check of `pragma_table_info` before a column is added.
  It makes no table again.
- The risk that stays: a migration of the newer line that makes a table again
  copies the columns it knows.
  One written before the fix existed drops the fix's column, with its values,
  on a store that came from the fix line,
  and the guarded copy then adds the column back empty.
  `TestMigratesReleasedStores` catches that before the newer line ships,
  since every later binary migrates every released store's dump:
  the column then holds fewer values than before,
  where the fix line's dump holds a value in it
  (`tools/store-fixture/make.sh` sends every release the same requests,
  so a fix's column needs one of its own there).
  The fix is a copy of that migration that carries the column over.
- A downgrade undoes the versions the file's `schema_version` holds,
  not every number between them.

## 6. Users, roles and capabilities

A capability model, decided by the owner on 2026-11-06.
Every route is guarded by a **capability**; a **role** is a set of capabilities;
a user has one role.
The default roles and their sets are seeded at the first start and can be
changed afterwards by whoever holds the `roles` capability, with one exception:
`owner` always has every capability and cannot be edited, disabled or deleted,
and the store refuses to disable, delete, demote or give an end date to the
last enabled owner user without one,
an integration's user with the role `owner` not counting.
The default roles keep their keys (`owner`, `manager`, `operator`, `guest`,
`viewer`, `integration`), so that the code,
the documentation and the translations can refer to them;
each has a display name that can be overwritten,
which is how a role is "renamed";
further roles can be created with any set of capabilities and deleted when no
user has them.
A capability can be disabled,
which denies it to every role but `owner` (for example `pair` while nobody should pair,
or `update` on a box the owner updates by hand);
that needs the `capabilities` capability, which only `owner` has by default.
A role can be disabled, which is the `roles.disable` capability;
a disabled role's users keep their login and are refused everything,
and the page says why.

The capabilities, what each allows and the routes it guards
are the table of docs/api-v1.md ("Authentication"),
held to the routes the server registers by a test
(`TestCapabilityTableCoversRoutes` in `internal/server/openapi_test.go`).
`integrations` came with migration 0021, `repair` with 0022,
`backup.server` and `backup.retry` with 0103, `notifications` with 0105,
`units.read` and `units.control` with 0501.

<!-- BEGIN GENERATED PARTIAL docs/fragments/_capability-rules.md - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
`update` and `reboot` each include `restart`, since each restarts the server:
their holder passes every check of `restart` as a holder of `restart` does,
and `GET /api/v1/me` lists `restart` beside them.
`backup.server` includes `backup.retry` alike: who makes,
pushes and pulls the server's backups sees their state and retries one.
`cubes` includes `discover` (AP HomePage, D11-F):
who adds and configures Cubes searches for them too.
The include is taken at the check, on the set the bounds leave
(the role's set less the capabilities disabled for every role,
an integration's ceiling and maximum, a call's level):
an integration whose maximum holds `update` and not `restart` restarts the server,
a call of it at `control`, which leaves no `update`, does not,
and `restart` disabled for every role is disabled for their holders too.
Nothing stored changes, and no migration runs:
`GET /api/v1/roles` shows each role's set as saved,
and the rule below compares the stored sets.
`reboot` does not include `update`, nor `update` `reboot`,
and `preferences` and `notifications` include neither the other:
one keeps one's settings,
the other is being told (AP IntegrationLeftovers, D7-C).

`units.read` sees the heating units that an integration bridges,
`units.control` controls them; neither includes the other (AP HeatSource).
`units.control` can be marked as needing a second factor,
as any capability can;
that limits a session, never an API key,
so a call through an integration is never limited by it.

A user changes only users whose role has no capability its own lacks,
and gives only such roles: an owner changes everyone,
nobody but an owner changes an owner or gives the role `owner`,
and a role made with `users` but without, say, `restore` changes no manager.
A holder of `integrations` changes an integration's user whatever its role,
but one stored as `owner`, which stays an owner's alone,
and gives it only a role it outranks
that lies within the integration's maximum (AP AccessEnds, D47-A, D48-A):
so the manager, which does not outrank `integration`,
moves such a user off it, and an owner gives it back.
<!-- END GENERATED PARTIAL docs/fragments/_capability-rules.md -->

The rule holds for `users`, `guests` and `passwords` alike,
and for `integrations` in the role it gives (docs/api-v1.md, "Authentication").
Both includes were decided on 2026-11-25 (AP StartConfiguration, D37),
and on the same day that `reboot` does not include `update` (D40-A);
that of `cubes` came with AP HomePage (D11-F).

The default roles, as seeded.
`owner` has every capability.

| Capability | `manager` | `operator` | `guest` | `viewer` | `integration` |
|---|---|---|---|---|---|
| `read` | ✓ | ✓ | ✓ | ✓ | ✓ |
| `preferences` | ✓ | ✓ | | ✓ | ✓ |
| `notifications` | ✓ | ✓ | | ✓ | ✓ |
| `setpoint` | ✓ | ✓ | ✓ | | ✓ |
| `lock` | ✓ | ✓ | | | ✓ |
| `configure` | ✓ | ✓ | | | ✓ |
| `rename` | ✓ | | | | ✓ |
| `structure` | ✓ | | | | ✓ |
| `pair` | ✓ | | | | ✓ |
| `discover` | ✓ | ✓ | | | ✓ |
| `backup` | ✓ | ✓ | | | ✓ |
| `restore` | ✓ | | | | ✓ |
| `repair` | ✓ | | | | ✓ |
| `guests` | ✓ | | | | ✓ |
| `passwords` | ✓ | | | | |
| `restart` | ✓ | | | | ✓ |
| `integrations` | ✓ | | | | |
| `backup.retry` | ✓ | | | | |
| `units.read` | ✓ | ✓ | ✓ | ✓ | ✓ |
| `units.control` | ✓ | ✓ | | | ✓ |
| `cubes`, `cubes.reboot`, `settings`, `update`, `reboot`, `audit` | | | | | ✓ |
| `factory.reset` | | | | | |
| `users`, `roles`, `roles.disable`, `capabilities`, `auth`, `backup.server`, `apartments`, `mail` | | | | | |

**Switched off, or in need of a second factor:**
the upgrade gave `units.read` what `read` had of either,
and `units.control` what `setpoint` had (migration 0501, HeatSource.D17-A);
afterwards each is switched and marked on its own.

**A role made after the upgrade** gets neither by itself,
as with `notifications`:
since `viewer` and `guest` hold `units.read`,
a role without it cannot manage viewers or guests
(403 `role_beyond_yours`, whose `capability` names what is lacked
for a guest role, and for any other to a holder of `roles`;
the role editor says so for a role with `guests`),
nor can a call whose integration's maximum lacks it
give their roles to the integration's users.

**A guest role holds a fixed set.**
A role with the guest flag (`roles.guest`, D42-A) holds only `read`,
`setpoint`, `lock`, `preferences`, `notifications`, `guests`,
`units.read` and `units.control`
(AP Apartments v1.4, D59-A and D60-B; the units' two, AP HeatSource;
`store.GuestCapabilities`, the one list, from which the server's `scopeKept`
is built with `configure`).
A guest reaches its rooms only through its apartment's routes,
and `configure` there sets a room's config and week programme,
which outlive a guest's stay.
`AddRole` and `UpdateRole` refuse a guest-flagged role that holds anything else
with `ErrGuestCapability` (a `*GuestCapabilityError` naming the first one in
the sorted set; what a capability includes is of no matter, the includer being
refused itself), and the guest flag on a role that holds one.
Migration 0405 takes every other capability from every guest role,
the built-in guest's `configure` where 0302 left it.
A restore (full) takes them from every guest-flagged role the backup brings,
logs one line and never fails on it;
a restricted restore adds a missing role without capabilities.
The server drops them again from a principal whose role has the flag,
whatever its rows hold (a hand edit).
A scoped user whose role is not a guest role keeps `configure`
(a resident with a stay sets its room's temperatures and week programme
through its apartment).

So `manager` is `operator` plus guests, pairing, names, structure, restore,
the server's restart (migration 0006, 2026-11-07),
the passwords of other users (migration 0008,
2026-11-08) and the repairs (migration 0022, 2026-11-15, AP RadioHealth,
D166-A), which the role integration gains with its ceiling,
and the state of the server's backups with the retry of a failed one (`backup.retry`,
migration 0103, 2026-11-27, AP ServerBackup, D13-A), which it does not (D15-A);
`backup.server`, which makes, pushes and pulls the server's backups,
is seeded for no role, as `auth` is: a server backup holds the people,
the sign-in and the integrations, and the owner gives it;
`apartments`, which manages the apartments, their rooms and their guests' stays
(migration 0402, AP Apartments), is seeded for no role either:
the owner gives it to the role that keeps them;
`reboot` is seeded for no role (2026-11-08):
restarting the server is not rebooting a computer that may run other services too;
nor is `cubes.reboot` (2026-11-14):
a Cube's restart drops the radiograms it has not delivered,
and the owner gives it to a role where that is wanted;
nor is `factory.reset` (2026-12-26, AP ProxyLimits, D13-A):
a Cube's factory reset loses its rooms, devices and programmes,
so that the owner alone holds it until giving it to a role,
and the role integration never holds it;
`operator` runs the heating, locks, configures, discovers and takes backups;
`guest` reads and sets temperatures and sees the heating units;
it had `configure`, and with it the week programmes, the settings of rooms
and devices and the mark of new batteries, until migration 0302 (2026-12-27),
and 0405 takes it from every guest role, a set an owner changed included
(a guest role holds only
`read`, `setpoint`, `lock`, `preferences`, `notifications`, `guests`,
`units.read` and `units.control`;
see "A guest role holds a fixed set", below);
`viewer` reads, sees the heating units, keeps its settings
and is notified; `integration` is fixed, as `owner` is (migration 0021,
2026-11-14, AP IntegrationUsers):
it is the role of the registered integrations and of their users,
and the ceiling of every call through an integration ("Integrations", below).
It holds every capability but those that manage people,
sign-in and the integrations themselves (`users`, `passwords`, `roles`,
`roles.disable`, `capabilities`, `auth`, `integrations`, `apartments`),
and the server's backups, which hold all that (`backup.server`, `backup.retry`;
AP ServerBackup, D15-A), so that an integration can never widen its own users;
each integration's maximum narrows it further.
It cannot be changed, disabled or given to a regular user.
Its users before 0021, API keys made by hand for an integration,
moved to the ordinary role `integration-v0`, "integration (before 1.0)",
with exactly the set they had (read, setpoint, lock,
and configure where migration 0012 gave it).
Moves and deletions (`structure`) go with the names to `manager`,
because a move changes the house as a name does; if `operator` should keep them,
that is one row of the seed.
`preferences` keeps one's settings and colour schemes on the server (stage (c));
a guest has it not, so a guest's settings stay on its devices,
where the defaults apply anyway (decided 2026-11-06),
and an integration's users keep theirs if it ever shows them a page.
`notifications` is being told, by push and on one's own event streams,
which the page shows as toasts,
with the rules of what notifies one (the preference `notify`)
and one's own subscriptions (AP IntegrationLeftovers, D7-C);
`preferences` gave it until migration 0105, which gave it
to every role and every integration's maximum holding `preferences`,
switched off where `preferences` was (D11-A, D12-A);
a guest has neither, so it is told nothing (D10-A).

Guests are users of a guest role (the built-in `guest` is one),
created by a holder of `guests`, with an invitation
(a one-time code or link, and stays; the guest then sets a password,
keeps using codes or links a provider) or without one,
and an optional end date, after which the user is disabled,
with `users.expires_at` and `users.invited_by` in the schema.
The time-limited share of design.md section 6 is the stay.
A holder of `guests` may only create,
change and remove users whose role is a guest role;
everything else needs `users`.
It reaches regular guests alone, and a call through an integration,
which holds `guests` where its maximum and its chain do,
that integration's own users stored as `guest` alone, and creates none;
an integration's users are changed by holders of `users`, by the rank rule,
and of `integrations`, every one but one stored as `owner` (AP AccessEnds,
D41-A4 and A5; docs/api-v1.md, "Users").

The mapping is a table in `internal/server/auth.go` from route pattern to capability,
checked in the `api()` wrapper after the token is resolved: the user's role,
its capabilities minus the disabled ones, nothing for a disabled role,
everything for `owner`.
A new route without an entry fails closed,
and the test that compares the routes with the OpenAPI file (`openapi_test.go`)
also checks that every route has a capability;
the OpenAPI file documents the capability per operation.
The label routes of rooms and devices are `rename`, those of apartments `apartments`
and those of roles `roles`.
The two routes whose capability depends on the body (`PUT …/devices/{rf}`:
`name` is `rename`,
`room_id` or `room_name` is `structure`) are checked in the handler after decoding,
and the table of docs/api-v1.md names the route in both rows.
The capability `mail` (account mail, AP Mail) is the owner's alone:
no role is seeded with it, no integration's maximum holds it,
the store refuses it on every other role,
and a row for it that a restore brings gives nothing.

The list of capabilities is Go code, not a table,
because a capability is a line in the route table;
the roles and their sets are rows (section 5), seeded by the first migration.

### Bootstrap and compatibility

- A regular user is a user that is not removed and is not an integration's
  (`users.integration_id IS NULL`), a disabled one included;
  "users" below means regular users (AP LooseEnds, D1).
  A server whose only users are an integration's is open,
  as one without users, and warns so at its start
  (`the server is open: its only users are an integration's; create the owner`)
  unless it is kept open on purpose;
  a version before counted them, so such a server was closed and becomes open
  at the upgrade (D2).
- With `MASSIMO_API_TOKEN` set and no user in the store (the first start after the update,
  or a store with an integration's users alone),
  the server creates the user `owner` with the role `owner` and no password,
  and a token of kind `api` with the hash of `MASSIMO_API_TOKEN`,
  label `MASSIMO_API_TOKEN`.
  Every client that sends the token today,
  the Pi's scripts and the web UI with its stored token among them,
  keeps working with full rights, which is what the token means today.
- At every later start, and whenever `serve` reads the file again while it runs
  (every five seconds it looks, and on SIGHUP),
  a `MASSIMO_API_TOKEN` whose hash is not in `tokens` is
  added to the owner's keys with the same label,
  and one that was removed from the file is revoked,
  with the keys it made ("Keys made by keys", below; AP KeyLife, D8-A).
  The file's key sets the server's first password unasked;
  once the server has had a password or a provider's account (`auth.way_in`,
  below), a change that gives access made with it asks for the owner's password,
  as with every key (docs/api-v1.md, "The password asked again").
  An owner who lost the password is given a new one on the box,
  `massimo user passwd <name>`.
  The API does not revoke the file's key,
  nor remove the user that holds it (`409`; docs/api-v1.md, "Users:
  /api/v1/users and /api/v1/users/{name}" and "Tokens:
  /api/v1/users/{name}/tokens"): a revoked row keeps its hash, unique,
  so the next start could not add it back.
  The file's key that an older start gave to an integration's user with the role `owner`,
  live or revoked since (a revoke of the integration revokes it), moves,
  at the start, to the first enabled regular owner,
  or to the user `owner` made where there is none, in one transaction with it,
  live again and its sessions ended,
  and the log says from whom (`the settings file's key moved from an integration's user`;
  AP LooseEnds, D1): such a user holds no key of its own.
  Whoever can edit the file is root or the service user,
  who can edit the database anyway.
- Without `MASSIMO_API_TOKEN` and without users,
  the API stays open as today (acceptable on the default localhost listener,
  docs/api-v1.md says so already),
  and Settings shows "No users yet" with a form that creates the first owner
  with a password; the form works only while there are no users,
  and makes one owner:
  the store counts the users again in the transaction that writes it,
  which holds the database's one write lock from its start (`_txlock=immediate`),
  so of two at the same moment the second is refused (AP FirstOwner, D15).
  `massimo user add` does the same from the command line (open decision 4 on
  whether the form should exist).
  The first regular user, made by the form,
  by `massimo user add` whatever its role, or from `MASSIMO_API_TOKEN`,
  is told once what was set up while there was none,
  or left by an owner since removed, and still works (`OpenSetup`,
  AP AccessEnds, Block 3): the integrations active with a key,
  or one still to be collected with the approval's code,
  the sign-in providers enabled,
  the roles added or changed (one that is not a default role,
  or a default one past its first version;
  never owner or integration), the capabilities turned off,
  the server-backup keys confirmed (label and fingerprint; every later
  backup is encrypted for them) and the server-backup targets enabled
  (name, kind and host, never a user or a secret; every later backup
  goes to them), the local target the server makes itself apart;
  a request still waiting is not listed (AP AccessEnds, D15).
  It is the log's `open_setup` line at warn,
  a log alert until a person settles it,
  the form's toast and the command's second line (docs/api-v1.md,
  "Authentication").
  The setting `page.cubes_loaded` (`auto`, the default, `all` or `one`)
  says how many Cubes a page loads at once (docs/api-v1.md,
  "GET and PUT /api/v1/settings"): it needs no migration and applies at once.
  The setting `auth.keep_open` (false by default) keeps such a server open on purpose:
  the web UI does not ask for the first owner (AP FirstOwner, D11),
  and nothing changes about who is let in: the local network,
  under the server's own names only (docs/api-v1.md, "Authentication").
  It counts only while there are no users:
  every transaction of the store that makes a user removes it,
  the API's first owner, `massimo user add`, the owner of `MASSIMO_API_TOKEN`
  and a provider's user among them;
  an integration approved and its users leave it as it is,
  and the server removes it at its start and at each reload of the settings
  file where it finds users beside it,
  which a process of an older version can leave;
  each removal is an Info line, `keep-open setting removed`.
  A server that loses all its users asks for the first owner again.
  One window is left: where a process of an older version adds a user while the
  setting is on,
  and every user is removed again before the next start or reload,
  the setting is in effect again without anybody having been asked;
  only a start or a reload closes it.
- With users present, every `/api` request needs a valid token:
  the `Authorization: Bearer` header as today,
  with a session token or an API key.
  Tokens are random, 32 bytes, shown once; the store holds the SHA-256.
  The tickets for the event stream stay as they are, in memory,
  issued to any token that may read the Cube; they carry the user for the audit.

### Login in the web UI

`POST /api/v1/login` with `{"user": "anna", "password": "…"}` answers,
for a password of `auth_version` 1 only
(one of version 2 signs in by OPAQUE; a script takes an API key,
docs/api-v1.md),
`{"token": "…", "expires_at": "…", "user": {"name": …, "role": …}}`;
`POST /api/v1/logout` revokes the session; `GET /api/v1/me` returns the user,
the role and its effective capabilities,
so the page can hide what the role may not do.
The page keeps the token in `localStorage` as `massimo.token` and sends the header,
exactly as it does with the API token today,
so the change in app.js is the login form in place of the token prompt (name and password,
or a token pasted into a second field for the integration case) and the
role-dependent hiding.
No cookies, so no CSRF handling; the token never goes into a URL.
Sessions last 30 days and are extended on use (`expires_at` moved,
at most once an hour);
the owner sees every session and key under Settings → Users and revokes them there.
Passwords are hashed with argon2id from `golang.org/x/crypto`, pure Go,
one more module,
with OWASP's parameters on every box:
19 MiB, two passes, one lane (`m=19456,t=2,p=1`),
so that a hash costs the same wherever the store goes.
The first releases used the library's 64 MiB and one pass on four lanes,
which took 4.5 s a hash and 64 MiB an attempt on a Raspberry Pi 1 (one core,
426 MB, measured on 2026-11-07);
the new ones take about 55 % of that time and 30 % of that memory
(`BenchmarkPassword` in `internal/store`, on one core).
The PHC string carries the parameters, so an old hash still verifies,
and a sign-in that matches one hashes the password again with these:
an old hash goes at its user's next sign-in, at the cost of one hash more then.
Only `password_hash` is written, as `last_login_at` is,
and only where it is still the old one;
the row keeps its version and update time, since the password is the same.
A stored string that asks for more than 256 MiB, 16 passes or 16 lanes
is refused rather than allocated,
and so is one of another argon2 version than 19 or with a salt under 8 bytes.
A hash is the cost of the call, so the answers that need none come first:
a user add finds a taken name or an unknown role,
and a password change a user that is not there, before it hashes.

### A session from a key

The apps' login by fingerprint (docs/app.md) keeps an API key of the user's
own on the phone, made by `POST /api/v1/users/{name}/tokens`,
and `POST /api/v1/login/key` turns it into a session (docs/api-v1.md).
A session is extended at each use,
so without a tie a revoked key's session would live as long as the phone used it:
the session names its key in `tokens.parent_id` (migration 0025),
empty for a session of a sign-in and for a key.
`RevokeToken` of a key revokes its live sessions with it,
and what they subscribed to push;
the key's next session revokes its earlier one, in the same transaction,
so a key has one live session at a time;
and a session counts only while its key does,
neither revoked, past its end nor ended unused (AP KeyLife, Blocks 2 and 3),
which also ends one whose key a binary before 0025 revoked.
That is one rule, `alive` in `internal/store/tokens.go`,
of a token not revoked, not past its own end, not an API key ended unused
("The life of a key", below), its user not removed,
and of a session made from a key only while the key is neither revoked,
past its end nor ended unused,
wherever a token is let in, counted or sent to:
`TokenByHash` and `TokenAlive` give a token under it,
and `TokenAliveAs` too while it holds the secret it was let in with,
`TokenEnded` says a token the store issued is not,
(`TokenEnding` also says whether an exchange of a handover token ended it),
`Tokens` lists the sessions under it and the keys while not revoked,
a key past its end staying listed, to be revoked,
`PushSubscriptions` sends to a session's devices under it,
and `AddKeySession` and `AddKeySessionAs` make a session from a key under it alone,
the latter also only while the key holds the secret it was let in with.
A password set by someone else ends the sessions,
those made from keys among them, and leaves the keys.
So does another user's password removed as Key only (`SetKeyOnly`), which
takes the second factor with its recovery codes, what asks the factor at a
provider's sign-in and a pending one-time code in the same transaction, and
reports which of the two it took (AP Dropdowns v1.6, Block 17); the caller's
rule is asked again of the user as that transaction reads it (a `check`, as
`UpdateUser`'s change is, which reads nothing from the store, the transaction
holding its one connection), so that a role or a factor changed since the
caller looked is judged, and a refusal takes nothing;
the removal of `SetPassword`, one's own and an integration's user's, takes the
password alone.

### Keys made by keys

Any key of a user makes keys, for its user and for those its user manages,
so a key that leaked could make more keys,
which its revoke would leave (AP KeyLife v1.0, Block 2, D5-A).
A key made by `POST /api/v1/users/{name}/tokens` whose bearer is an API key
names that key in `tokens.made_by` (migration 0101), its heir;
a key made by a session,
of a sign-in or made from a key by `POST /api/v1/login/key`,
by `massimo user token`,
by the bootstrap or at an integration's collection of its key names none.
A key the bootstrap takes in as the settings file's has no maker either:
the bootstrap clears `made_by` of the file's key it finds,
before it revokes the file's old key, which may have made it.
A key is made with a maker only while the maker is alive,
the check and the insert one statement (`AddKey`, else `ErrNoToken`, a `401`):
a request whose bearer was let in before its revoke,
and makes its key after it, makes none,
so that no live key names a revoked maker that no later revoke reaches;
nor does one let in with a secret the maker no longer holds (`KeyOptions.Maker`,
its hash checked in the same statement; Block 5).
`RevokeToken` revokes, in its transaction, the heirs of the token it revokes,
and so does `RevokeByCode`,
a revoke by the token's code ("A token's revoke code", below), in its own,
followed through `made_by` from key to key in any state,
so that a key past its end, or one an older binary revoked alone,
passes the revoke on to the keys it made,
with their sessions and what those subscribed to push,
and returns the heirs it revoked, by id;
`DeleteUser` revokes the heirs of the user's tokens with them,
and the bootstrap's revoke of a key that is no longer the settings file's takes
them too (D8-A), its log line saying how many;
a key of the file's label that a revoke before it in the same bootstrap took is
passed over, and the file's new token is added all the same.
The settings file's key is never an heir:
the store keeps in memory the hash `Bootstrap` last applied,
at the start and at each reading of the file,
and a revoke's heirs pass over that key and the keys it made,
whoever made it, as the API revokes it neither by a revoke nor with its user
(MobileApp.D86-A, D89-A);
`massimo user`, which runs no bootstrap, knows no such hash.
A key's end, by its end date, takes none:
an heir lives past its maker's end, and only a revoke reaches it.

### A session taken to the home address

A session of a sign-in may hold one handover token,
with which a browser takes it to the box's home address
(docs/api-v1.md, "A session taken to the home address").
The store keeps its hash alone, on the session's row (`handover_hash`),
and its end four hours on (`handover_expires_at`).
A new one replaces it.
Every function that sets or removes a password empties the user's hashes:
`SetPassword` and `SetOpaqueRecord` with their kin,
a password chosen at a one-time code's sign-in, a rename, Key only,
a one-time code in a password's place, a new key and a restore.
A sign-in's rehash of a hash or upgrade of a record changes no password
and leaves them.
The exchange checks the session again by the rule alive,
ends it as a revoke does and makes the new one, in one transaction,
so that of two at once one succeeds.
The ended row keeps the hash,
so that a token tried again after a lost answer is known as ended,
not as a wrong one.
A discard empties the hash of a session that lives, and of no other.
A new token and its end are written in a transaction of their own,
so that of two the one that ends later is the one the row holds.
The new session has `handed_over` 1, the old one's `factor`
and a label that names the old one's;
it is otherwise a session of a sign-in,
and it holds no handover token.
The old session's row is marked `handed_over` 2 in the same transaction
(AP ServerTrust, Block 17, D63-A), with the revoke that ends it:
no migration, the column is an `INTEGER` without a `CHECK`, and every reader
of it on a row that lives tests `= 0` (`SetHandover`, the exchange), so a 2
never reads as a session that may hold a handover token.
`TokenEnding` reads the mark, only of a token that is not live, and says
`Moved` for it, `Ended` for any other end (`TokenEnded` is its yes or no):
the server answers `401` `session_moved` to a request that presents that
token, in place of `token_wrong`.
A revoked row is never live again, so the mark lets nothing in.
No store code deletes a token row, so the mark lasts as long as the row; a
restore never brings sessions back (`scopeTables`), and a new key revokes
them without touching the mark.
Rows replicate whole, by `version` (docs/server.md, "Sync"; no code of it
exists yet), and the revoke has raised the version, so a node that follows
the row gets the mark with the end.

### A token's revoke code

A client that forgot a token without its server answering ends it by its
revoke code at the next contact (`POST /api/v1/tokens/revoke`,
docs/api-v1.md; the apps, docs/app.md).
The code is `RevokeCode(secret)`,
the hex of SHA-256 of `massimo revoke v1` followed by the token as the server gave it,
and the store keeps `HashToken` of the code in `tokens.revoke_hash` (migration 0100),
not the hash it keeps of the token: with that,
the store and every backup of it could revoke every token,
while no code can be had back from its hash.
The store writes the column where it makes the secret (`addToken`,
`AddKey`, `AddKeySession`); a token whose hash it is handed (`AddTokenHash`)
and the settings file's key (`Bootstrap`) get none.
A token made before 0100 gets it at its first use after it:
the server works it out from the secret presented and `TouchToken` writes it,
within the hour of the last use too, keeping one written;
the settings file's key is passed over there.
`RevokeByCode` revokes the token of a code as `RevokeToken` does,
in one transaction with its sessions, its heirs,
the keys a key made and theirs with their sessions ("Keys made by keys", above),
and what they all subscribed to push, a token past its end included,
and returns the heirs it revoked; a token revoked already,
an unknown code and the settings file's key match nothing,
the store knowing that key by the hash `Bootstrap` last applied,
as the heirs of a revoke do,
so that a key made by `POST …/tokens` and then named in the file keeps its code
but is not ended by it while the file names it;
the code is looked up by a plain read first,
so that one that matches nothing takes no write transaction,
and a match is read again inside it.

### The life of a key

An API key unused for the days of the setting `auth.key_idle_days` ends (AP KeyLife v1.0,
Block 3; AP MobileApp, D75): whole days, 0 or unset for off, the default (D2-A),
at most 3650, read at each check, so that a change applies at once.
The idle clock is the latest of the key's last use, its making,
and its last new secret (`secret_at`, migration 0106; AP KeyLife, D12-A, D16-A),
since a new secret is handed to whoever will use the key:
`max(created_at, coalesce(last_used_at, created_at), coalesce(secret_at, created_at))`
at or before the time of the check less the limit has ended,
the two that may be `NULL` `coalesce`d since SQLite's `max` of several values
is `NULL` where one is,
and the making a value of its own, so that a last use and a new secret
both before it (a clock stepped back) count from the making, as in Go.
A new secret writes `secret_at` alone:
`last_used_at` and `last_used_from` stay what the key's uses were (D16-A).
A session's use is its key's: where the server writes a session's last use,
at most once an hour, it writes the key's too, with that use's address,
so a phone that uses its session keeps its key.
The idle part joins the rule `alive` ("A session from a key", above),
for the token itself and for the key a session was made from,
so an ended key's session ends with it, and its heirs live on:
an end is no revoke,
and a revoke still reaches the key, by its id or by its code
(`RevokeByCode` matches a code on `deleted_at` alone, D6-A),
its heirs with it.
Two keys never end by it:
one kept from it, `tokens.idle_exempt` (migration 0102),
which only who manages the key's user sets (D7-A)
and an integration's key never has (MobileApp.D75);
and the settings file's key (D3-A), known by its hash,
which the store keeps in memory as `Bootstrap` last applied it,
at the start and at each reading of the file,
not by a mark on its row: the file may change.
An end is a state read at each check, and nothing is written (D6-A):
an ended key stays listed, to be revoked, with why it ended,
and lives again, its session with it while the session's own 30 days last,
where the limit is raised or turned off, or the key kept from it.
Its use never brings it back,
since the rule refuses it before its use is written,
and writes no hash of its revoke code either ("A token's revoke code", above):
a key made before 0100 that ended unused before its first use since keeps none,
and its code matches nothing.
`Tokens` gives each key its life by the same rule in Go (`IdleEndsAt`, `EndsAt`,
the earlier of its end date and its idle end, and `Ended`, `idle` or `expired`),
which `TestKeyEndRule` holds to the SQL on one table of cases;
`SetTokenLife` changes a key's exclusion.

A key may also take an end date (AP KeyLife v1.0, Block 4; AP MobileApp, D75):
`tokens.expires_at`,
which the rule `alive` always read for the token itself and,
since Block 2, for the key a session was made from,
`NULL` for none, as every key had before.
`AddKey` makes a key with one (`KeyOptions.Expires`) and `SetTokenLife` sets,
moves or removes it (`TokenLife.Expires`, the zero time for none);
a date not after the store's clock, as the rule compares the two,
is `ErrEndPassed`, and nothing is made or changed:
a key is ended now by its revoke.
At its date the key ends, its session with it,
and is listed with `Ended` `expired`;
its heirs live on, an end being no revoke (D5-A),
and a revoke still reaches the key, by its id or by its code, its heirs with it
(`RevokeByCode` on `deleted_at` alone, as for an idle end).
The end is a state read at each check, as the idle end is (D6-A):
the date moved later, or removed, brings the key back, its session with it.
Who may move it is the server's question:
the key's user sets one or moves it earlier, who manages the user also later
or removes it (D10-A),
never the key itself as the bearer, nor a session made from it (D4-A, D9-A).
For a caller that does not manage the user,
the server asks `SetTokenLife` with `NoLater`,
a condition of the write itself, so that an end another request set
between the server's read and the write is judged (`ErrEndLater`);
`RekeyToken` judges a key kept from the idle limit inside its transaction
the same way (`ErrKeyKept`, its `kept` false).
The settings file's key never ends by a date (D3-A):
the bootstrap clears the end date of the key it takes in as the file's,
a key made with one and then put into the file among them,
and the end-date part of `alive`, as its idle part, passes over the file's hash,
for the key and for a session made from it,
so that an end date left in its row, by a binary before that, ends nothing;
`SetTokenLife` refuses that key (`ErrSettingsKey`),
and the server finds it by `KeyByHash`, its hash among the keys not revoked,
whatever else of its life, so that it refuses every change of it.

A live key may take a new secret (AP KeyLife v1.0, Block 5; MobileApp.D76-A),
the way back to a key whose secret is lost,
since the store keeps its hash alone (D81-A),
and the way to refuse whatever holds the key's secret now.
Its heirs, the keys made with it, stay:
for a secret that may have leaked, a revoke ends a key and the keys it made.
`RekeyToken` replaces the key's hash in one transaction,
and the hash of its revoke code with it, the new secret's,
so the key keeps its row:
its id, label, making, last use, end date, exclusion, maker and heirs,
and the new secret's code ends it and its heirs ("A token's revoke code");
it writes `secret_at` with them, the new secret counting as a use
for the idle limit (migration 0106; AP KeyLife, D12-A, D16-A),
and `factor`, the mark of the token that asked for the new secret
("The second factor").
The old hash is kept in a revoked row of its own,
an API key of the key's user and label, made and revoked at that moment,
with no maker:
the hash is unique, and a revoked row keeps its hash,
so a client still sending the old secret is a token that ended (`TokenEnded`),
not a guess that counts toward the lockout (MobileApp.D64-A);
a hash replaced alone would make it one.
The old secret's revoke code, none for a key made before 0100,
moves onto that row, after the key's row took the new one,
the column being unique:
the old secret's code then matches a revoked row alone and ends nothing,
as a code taken already does, and the key lives on.
Every session of the key (a key has one at a time, `AddKeySession`) is revoked
with what it subscribed to push,
since no session made from the key may give it a new secret (AP KeyLife, D9-A),
and what the key itself subscribed goes too:
whoever held the old secret holds no session and no subscription.
What a request let in with the old secret does next is held to that secret,
since the key keeps its id:
`AddKeySessionAs` and a key made with `KeyOptions.Maker` take the key only
while its hash is still the one the request was let in with (`ErrNoToken`),
and `TokenAliveAs`, which the event stream asks at each keep-alive
and at a ticket's redemption,
no longer finds it, so a stream opened with the old secret ends,
and a ticket taken with it opens none.
A key that is not live, by its revoke, its end date or the idle limit,
takes none (`ErrNoToken`),
and an integration's key none (`ErrIntegrationUser`):
the integration learns its key by its approval's code alone.
The settings file's key, known by the hash `Bootstrap` last applied,
takes none (`ErrSettingsKey`, as for `SetTokenLife`; the API's `409`):
the next start would not add the file's key back,
its hash being taken by the old secret's row.
Who may is the server's question, as for the end date.

### The password asked again

A change that gives access asks for the password of the caller's user (AP KeyLife v1.3;
docs/api-v1.md, "The password asked again").
When a password was last entered on a session is kept in the server's memory,
not in the store: a restart forgets every mark, and a session is then asked
at its next such change.
The setting `auth.way_in`, which the API does not take, latches that the server
has had a way in, a password or an account at a sign-in provider (D36-A):
until it does, one's own password and a link to a provider are set unasked,
so that the first one comes from the settings file's key.
The API's first password or identity writes it,
and a check that finds a user with a password or an OPAQUE record,
removed ones included, or an identity at a provider, writes it too,
as the start does once for a store from before it;
nothing clears it, a restore neither:
a restore of settings, users or integrations keeps the latch,
and sets it where the backup says its server had a way in.

### The key file

A box has one key file, `identity.key` in the data directory (mode 0600):
one PEM block of type `MASSIMO IDENTITY KEY`, 96 bytes,
the private scalar of the OPAQUE key exchange (32 bytes) and the OPRF seed (64 bytes).
Everything the box keeps secret follows from it (AP ServerTrust v1.1, Block 2;
`internal/store/identitykey.go`):

| Key | Made by | Used for |
|-----|---------|----------|
| the OPAQUE keys | the 96 bytes as they are | the sign-in (section "The sign-in by OPAQUE") |
| the sealing key | HKDF-SHA256, label `massimo sealed secrets v2`, as before | the sealed secrets (the client secrets of sign-in providers, the targets' secrets, the VAPID key) |
| the CA key, P-256 | HKDF-SHA256 over all 96 bytes, label `massimo identity ca v1` | the box's own certificate authority ("The box's certificate authority") |
| the signing key, Ed25519 | HKDF-SHA256 over all 96 bytes, label `massimo identity signing v1`, 32 bytes as the seed | the manifests of the server's backups |

The 32 bytes of the CA key are read as a P-256 scalar with
`ecdsa.ParseRawPrivateKey`;
the rare value out of range is met by the label with a number after it,
`massimo identity ca v1 1`, then `… 2`,
up to 64 tries (the form of the number is this build's choice).
A fingerprint is `SHA256:` and the unpadded base64 of a SHA-256:
of the DER of the CA key's public key,
of the 32 bytes of the signing key's public key,
of the 32 bytes of the OPAQUE public key.
`internal/store/testdata/identity_key_vector.json` holds one fixed key file
and the public values that follow from it (and a signature),
the CA's subject and name limit, one hand-over statement
and the statement of a new key,
read by the Go tests and the app's;
it is made of bytes that say they are a sample,
and
`MASSIMO_WRITE_IDENTITY_VECTOR=1 go test -run TestIdentityKeyVector ./internal/store` writes it again.

**The start.**
A store that can be written makes `identity.key` where it is missing:
from `opaque.key` where that is there, with the same bytes, else new,
and syncs it.
`opaque.key` (in its old PEM form) stays and nothing reads it but a start where
`identity.key` is missing:
a build of before can still start on the same directory, a rollback.
A fresh store writes both, equal.
`node.key` is no longer made; where one is there,
its public key is joined to the box's former signing keys (below).
Two key files that are both there and differ refuse the start,
and the message says which of them the store's rows (the OPAQUE records,
the sealed secrets) are sealed with:
the one whose keys the store's record names, or, without a record,
the `opaque.key` of the build before.
The other is a leftover:
move it out of the data directory and keep it until the store is sound;
neither is to be deleted blind.
The key file is made only where it is not there (written beside and linked,
which fails where the name exists),
so that two opens of one fresh directory end with one key.
A start run as root right after an upgrade gives the new `identity.key` the
owner of `opaque.key` (of the database where there is none) where it can;
a fresh data directory run as root is root's whole:
run the commands as the service user (`sudo -u _massimo massimo …`),
or the service cannot read the file.

**The record of keys.**
`keys.record` (a setting,
never a restore's) holds the fingerprints of the CA key,
the signing key and the OPAQUE key, a list `former` of keys the box had (kind,
public key, fingerprint, day, reason: `node.key`, `restore` or `new-key`),
and whether the last start had `-key-in-backups`.
At each start the keys derived from the file are compared with the record;
a mismatch refuses the start, naming the file's fingerprint and the record's.
A store with a record, or a user of `auth_version` 2, or a sealed secret,
and no key file refuses to start too (a key file is made only for a store that
has none of these); the message says what to put back.

**The key file and the backups.**
A server backup holds no key file,
unless the server runs with `-key-in-backups` (`MASSIMO_KEY_IN_BACKUPS=on` in
the settings file; the switch is read by `serve`,
`massimo service install -key-in-backups` sets it as it sets `-tls`,
`-no-key-in-backups` takes it out; it is no setting of the store,
so that no restore and no page changes it).
One backup holds it all the same: the one taken before a restore that changes
the box's key (below), which stays on the box.
The key file would otherwise sit with the data it opens,
in a file the owner's backup keys open:
a backup that holds it opens the sealed secrets and the passwords' records for
whoever has its key.
The signature of the manifest is by the signing key derived from the key file in
either case, and a box knows its former keys (`keys.record`,
the `node.key` of before, the keys a restore replaced):
a backup is still "this box's" by any of them.
The first backup made without the option is the change an upgrade brings:
older backups hold `opaque.key` and `node.key`, newer ones neither.
A backup's manifest says which layout its payload has (`files.layout`:
absent for the build before,
2 since the key file) and whether it holds `identity.key` (`files.key`);
opening a backup checks both against the payload,
and `server backups inspect` prints the real files from them.
A build that is rolled back to cannot open a backup made with `-key-in-backups`:
it does not know the file name `identity.key` and rejects the payload
(`server backups decrypt` and a restore of it, with this build or a later one, work;
the box's own files are unchanged).

**The warning.**
Without the option a box lost with its key file loses its users' passwords
and its secrets, whatever its backups hold.
The server says so, as a log line at warn, kind `key_file` (summary `occasion`:
`first_start`, `first_config`, `option_gone`,
`new_key`) and an audit row `serverbackup.key_file_warning`, on four occasions:

| Occasion | When |
|----------|------|
| `first_start` | the first start without the option on a store that has a backup (a row of the catalogue), a backup target or a key of the backups |
| `first_config` | the first backup configuration (a target or a key) on a box started without the option |
| `option_gone` | a start without the option after one that had it |
| `new_key` | a new key file was made by `massimo store new-key` (below, "A new key"), noted in the store and written to the log at the next start; it is raised again even while a warning is open |

The warning, in its log line, its audit row (`note`),
`massimo service install`'s print and the `key_file` object of the API,
says one more thing, but for a new key file (`new_key`):
any backup made before still holds the key file (`opaque.key` in one from
before the key file, `identity.key` in one that holds it since);
the keys derived from it, the box's CA included,
are known to whoever can open one,
and a new key closes that (`massimo store new-key`, with the server stopped).
Each occasion is raised once.
The warning is open until a holder of `backup.server` settles it,
by `POST /api/v1/server-backups/key-file/settle` (a line `key_file_ok`,
`how: hand`), or a start with the option does (`how: option`).
`POST /api/v1/log/alerts/<id>/settle` alone does not (409,
`alert_settled_otherwise`):
what the key file's absence means is not over once a person has seen the alert.
The warning's state, `keys.warning`, is the box's own, like the record:
no restore replaces it, and one of the history scope,
which replaces the log's lines,
leaves the state without its alert line (not repaired).
`GET /api/v1/server-backups` carries `key_file` (`in_backups`, `warning`,
`occasion`, `note`),
and `massimo service install` without the option prints the warning.

**The restore.**
With users and sign-in a restore takes a key file,
from the first of these that exists:

1. the backup's `identity.key` (a backup made with the option);
2. the backup's `opaque.key` (a backup made before this block);
   its `node.key` and its own record of keys, if it has one, are ignored:
   a backup of that layout predates records;
3. this box's own key file,
   where its fingerprints are those the backup's record names;
4. the file named by `-identity-key` (`massimo server restore`;
   the request's `identity_key`, a PEM text),
   which must be the one the backup's record names.

Without any the restore is refused (`server_restore_no_identity_key`) before
anything changes,
and a key named that is not the record's is refused
(`server_restore_key_wrong`).
The plan says what the box's keys will be afterwards (`keys` in the answer:
the source, the fingerprints before and after,
whether the keys change and whether another box has them,
and what that means for the CA and signing keys).
A key the box's record lists as replaced on purpose (`new-key`) is refused
(`server_restore_key_replaced`, 409): it was taken out of use.
A backup of this box from before its key, as one made before `new-key`,
takes no key file at all and is restored restricted
("A backup from before the box's key").
A signature by another key proves nothing:
a backup that does not name this box, made up and signed with a new key,
shows as another box's and restores as one.
The keys the box had and the restore replaces become former keys with the reason
`restore`;
the former keys of the backup's own record join them (a restore of the key of a
box that was upgraded brings that box's `node.key` along,
so that its backups of before still show as this box's),
but only where the backup proves its record:
its manifest is signed by the signing key that the key file taken from the
backup derives, so that its maker held that key file.
A backup without a key file, one restored with this box's own key,
one of the layout before the key file,
and one signed by another key bring no former key;
a backup's `node.key` never becomes one.
What a backup brings is only appended:
an entry the box's record has already is never touched,
upgraded or given another reason, and a key the box holds now,
takes or has just replaced is skipped; entries are read by their public keys,
at most 50 in one restore, and none where the record already holds 1000.
The plan says how many the backup brings (`former_added`,
and a line in `effects`; the command prints it).
The keys the box replaces itself are always written (up to 100 beyond that);
a record with no room for one refuses the restore
(`store: the record of the box's former keys is full`) rather than forget a key.
A restore that changes the box's key takes its pinned backup first with the key
file in it, whatever the option says (the backup stays in the local targets),
and keeps each key file it replaces as `<name>.before-restore`,
`<name>.before-restore.<day>`, then a number after it:
a second restore never overwrites the copy of the first,
so the original key stays recoverable.
A restore writes key files 0600 whatever mode the files it replaces had.
The replaced keys pile up in the data directory as
`identity.key.before-restore[...]` and `opaque.key.before-restore[...]`,
and as `.restore-before-*` where a restore stopped half way;
all are 0600 and hold the old key.
They open the older backups:
an administrator deletes them once the old key is no longer needed.
The backup taken before such a restore holds the key file and stays on the box:
a push by hand of it to a target that is not local is refused
(`server_backup_key_stays_local`, 409) unless the server runs with `-key-in-backups`.
A temporary file of a key creation that a crash left
(`.identity.key.new-*`, 0600) older than a minute is removed at the next start.
A rename that fails after the store's commit leaves the new key file staged
beside its place (`.identity.key.restore-…`) and names it in the error;
the next start is refused and says to stop the server and rename it.
A restore of settings or integrations from a backup that holds no key file,
on a box whose own key is not the one the backup's record names,
is refused (`server_restore_no_identity_key`) where the rows taken hold a sealed
value: the key file is named by `-identity-key`.
A restore that takes the backup's settings file keeps this box's line
`MASSIMO_KEY_IN_BACKUPS`, the backup's own is dropped.
The key file travels with the users scope only;
the identity scope takes `node.id` and `tenant.id`.
The web page of a new box that restores from a backup asks for the key file
(`identity.key`, pasted or read from a file)
where the backup holds none, or the plan says it is needed or wrong.

### A new key

`massimo store new-key [-yes]` gives the box a new key file in the place of
one that may be in other hands (AP ServerTrust v1.2, Block 12, D21-D, D23-A;
`internal/store/newkey.go`; docs/server.md, "A stolen key").
It runs with the service stopped: it holds the store alone,
and fails where a `serve` has it open.
It says what stops working and asks once; without a yes nothing is changed.

What is keyed from the key file, and what a new one does with it:

| What | Keyed from the file | A new key |
|------|---------------------|-----------|
| password records (`auth_version` 2) | the OPAQUE keys, the file's bytes | removed, every user's, a removed user's too |
| password records of version 1 | no: argon2 alone | removed too, since a copy of the store lets their passwords be guessed (D23-A) |
| sealed secrets: providers' client secrets, targets' secrets, second factors and their recovery keys, the one-time codes' keys, waiting mails' bodies | the sealing key | opened and sealed again; one that does not open stays as it is |
| the CA key | derived | new; a new CA certificate and server certificate |
| the signing key of the backups' manifests | derived | new; the old public key is a former one |
| the key of a signed answer | made in memory, certified by the CA key | follows the CA |
| sessions | no: 32 random bytes, their hashes kept | ended all the same |
| one-time codes | the codes' keys are sealed | ended, since a copy of the store and the old key give the codes |
| API keys, a phone's kept login among them, and `MASSIMO_API_TOKEN` | no: random, their hashes kept | stay |
| a phone's key proof | no: the phone's own key, its public half kept | stays |
| the push key | not derived: random, but sealed, so its secrecy rests on the file: who had it and a copy of the store has the push key | retired: a new one is made at its first use; every subscription goes, after one last notification with the old key (below) |
| recovery codes | kept under each factor's sealed key | stay |

The order is what makes a stop half-way harmless:

1. The new key is written beside the old one as `identity.key.new`.
2. One transaction seals the secrets again, removes the password records,
   ends the sessions and codes, takes out the push key and every subscription
   (below), records the new fingerprints,
   lists the old signing and CA keys among the former ones with the reason
   `new-key`, a `node.key` listed there among them,
   raises the warning `new_key` and keeps that the server has had
   a way in, so that no first password is set without one.
3. The files move: the statement of the kind `ca`, signed with the old CA key,
   joins `tls/handover.json` (docs/api-v1.md, "Key statements");
   the old key file is kept as `identity.key.retired`
   (`identity.key.retired-2` and on where that is taken),
   which nothing reads again;
   `opaque.key`, where it lies beside, takes the new bytes,
   so that a build from before the key file starts on the new key;
   `node.key`, where it is there, becomes `node.key.retired`,
   and such a build makes itself another;
   `identity.key.new` becomes `identity.key`.

A phone follows the new key by the statement of the kind `ca` only where it
pins the old CA key: Server info shows that CA key's fingerprint.
A phone that holds only a key it learned at the server's public address
follows no statement, and must remove the server and add it again
(docs/server.md, "A stolen key"; docs/app.md, "A learned key only narrows").

A store opened for writing that finds `identity.key.new` settles it before it
reads the key file: where the record names its key,
step 3 is done again, each part without effect the second time;
where the record names the old key, the file is removed and the box is as it was.
Where the command finds an earlier one finished this way,
it says so and makes no further key.
The push key goes with the owner's decision of 2026-12-16 (D48-A):
the transaction moves the old pair and the subscriptions into the setting
`push.vapid_retired`, sealed under the new key,
and deletes `push.vapid` and every row of `push_subscriptions`.
For each subscription a browser made for itself,
not one through an integration,
it keeps in `push.renewals` the SHA-256 of its endpoint, its user and its label,
by which the web page subscribes that browser again (docs/api-v1.md, "The subscription").
The next start of a server takes `push.vapid_retired` out of the store,
and only then sends each of those subscriptions one `push_renew` notification:
a send that fails or is stopped half-way is not made again,
and the old key is nowhere after it.
Neither setting is restored from a backup.
A restore of the settings from a backup that holds no `push.vapid`,
as one made before the new key was first used,
keeps the store's own,
so that the browsers subscribed since keep being told.

The command then makes the CA certificate and the server certificate under the
new CA key, keeping the CA's short name; where that fails, the next start makes
them.
It writes an audit row `key.new`, and the first start afterwards logs the
new keys' fingerprints and the warning that there is a new file to keep.
Run it as the user the server runs as.
As root it refuses a data directory, a `massimo.db` or a `tls/`
that another user owns or may write to, before it opens anything:
that user could put links there, which root's writes would follow out of
the directory.
For the same reason no other open for writing by such a process settles
`identity.key.new`:
it goes on where the record still names the old key,
and is refused where the record names the new one,
until the server's next start has finished it.

**`new-key` or invalidating for all?**
`new-key` is for a key file that may be in other hands:
it replaces the box's keys, needs the service stopped,
removes every password and ends every session, and keeps the API keys.
`massimo user end-sessions`, `remove-passwords` and `end-keys`, each with `-all`
(docs/server.md, "Invalidating for all";
`internal/store/invalidate.go`; AP IncidentTools v1.0, Block 4),
are for credentials that may be in other hands:
they run beside the running server, keep the box's keys, CA and push key,
and `end-keys` ends the API keys as well.
They write the times `auth.invalidated_at` and `auth.keys_invalidated_at`,
which no API takes and no restore brings or removes.
Each is later than the one before, by a second at least,
also with a clock that went backwards.
A step also writes in its transaction `auth.invalidation_untold`,
`{"step": …, "at": …}` (AP IncidentTools v1.3, Block 8;
`internal/store/invalidate_untold.go`):
the step whose notices by mail are not queued yet.
A larger step that waits there stays, with its time;
any other is replaced.
The running server queues the notices and clears it in one transaction,
so that a server that ends in between queues them at its next start.
No API takes it and no restore brings or removes it.
A step writes its audit row and log lines in its own transaction,
and leaves every user's `updated_at` and `updated_by` as they are,
so that `massimo user added` lists only the users somebody changed
(`version` counts up as ever).

**Confirm the addresses again.**
`massimo user confirm-addresses -all` and the owner's button
(AP IncidentTools v1.3, Block 9; `internal/store/confirm_addresses.go`)
set every user's verified address, removed users' too, back to one that waits,
in one transaction:
`email` moves to `email_pending`, `email_verified_at` and `email_identity` go,
and where another address waits, that one stays.
`email` moves to `email_old` too, with no `release` mail due
and no end (`email_old_until` NULL, `UserEmail.OldOpen`),
unless an older one still lasts, which then keeps its place and days.
So one address can stand as `email_pending` and `email_old` both
(`UserEmail.WaitsAsBefore`): it receives the security notices and owns nothing.
The entry with no end lasts until the account's next change of address
(`Store.moved`): no prune takes it, and typing another address changes nothing of it.
Its confirmation empties `email_old`.
Another address confirmed in its place leaves it there,
starts its 7 days and sends the notice and the `release` mail,
as at any replacement,
and a removal (`Store.SetEmail`, `DropPendingEmail`) does the same at once.
`email_changed_at` and the link of an older address before stay.
An address that stays the one that waits has its count of unverified mails
started anew (`mail_address_resets`), as at a confirmation.
Where a user had typed the provider's address again, which waits for its link
(`email_identity` set and `email_pending` equal to `email`),
`email_removed` is set, so that still no provider confirms it;
a verification or a new address clears it.
The reset links go and the reset mails are cancelled,
and so are the other mails that wait for an address set back,
the requests to a manager among them,
but those of a `verify` link and,
where it became the address before, its security notices.
The same transaction writes `auth.addresses_invalidated_at`,
a time as the two above, which no API takes and no restore brings or removes,
and the audit row and log lines, which hold a count and no address.
No notice by mail waits for this step.
`massimo user added` lists it (`auth.confirm_addresses`).

### The box's certificate authority

The box's CA signs the box's own certificate,
which `serve` presents in every mode of `MASSIMO_TLS`
(AP ServerTrust v1.1, Blocks 4 and 5; `internal/certs`),
and the certificate of the signed answer (below).
Its key is the CA key above and is written nowhere.
The files are in the data directory's `tls/`, mode 0600:

| File | What it holds |
|------|---------------|
| `ca.pem` | the CA certificate: subject `Massimo box CA` and 8 hex digits of the public key's SHA-256, subject key identifier the first 160 bits of that SHA-256 over the key's point, no path beyond itself (path length 0), the limit below, ten years |
| `box.pem` | the server certificate, a new P-256 key at each issue, 825 days, and behind it the CA certificate, as the server sends both |
| `box.key` | its key; in a server backup only with `-key-in-backups` |
| `box.withheld` | the box's names that `box.pem` leaves to the public certificate, one a line, so that they are taken again when it gives them up; there only while there are some |
| `box.byhand` | the names of `massimo tls self-signed -names`, which later certificates keep |
| `box.settings` | the names of `box.pem` that the settings gave it, so that one they give up leaves it at the next start |
| `handover.json` | the signed statements served at `GET /api/v1/key-statements`; in every server backup |
| `.box.lock` | empty; the lock that orders the server's issues and `massimo tls self-signed` |
| `self-signed.pem` | the certificate of before the CA, kept; its key `self-signed.key` is deleted once its statement is kept |

**The limit** (`internal/certs/namelimit.go`).
The CA's extended key usage is server authentication alone,
so that no certificate for signing code or mail, or for a client,
verifies under it.
Its name constraints, marked critical, permit
DNS names: the box's short name, `.local`, `home.arpa`, `localhost` and the
names of `MASSIMO_LOCAL_NAMES`, and with `off` and `self-signed` of
`MASSIMO_TLS_NAMES`, outside those;
addresses: 10/8, 172.16/12, 192.168/16, 169.254/16, 127/8, `::1/128`,
`fc00::/7`, `fe80::/10` and the addresses of those settings outside those;
and for e-mail addresses and URIs the one domain `invalid`, which is no one's.
A permitted name permits every name below it,
but a public suffix (the public suffix list; `box`, `com`, `co.uk`),
or a name right below which one of the list's wildcard rules makes suffixes
(`ck`, `kawasaki.jp`):
that is permitted exactly, the names below it excluded (`.box`).
Where a permitted name lies below such a suffix,
as `heating.fritz.box` beside a box named `box`,
the suffix is left out of the limit and of the certificate, and logged,
since an exclusion wins over a permission.
A wildcard of a public suffix is refused and logged.
The server certificate lists only what the limit permits:
browsers refuse a certificate that lists even one entry outside it.

**The CA certificate is written once.**
It is made again, with the same key, subject and key identifier, where
the server certificate needs a name it may not sign,
where less than 825 days of it are left,
where it is not of the form this build writes,
or where it is not of this box's CA key (another key file, after a restore).
It is never narrowed by itself: one of this box's CA made again keeps
what it permitted, the short name among it,
and a start logs what it may still sign that no setting names.
`massimo tls ca -renew` alone makes it from the current settings only,
the short name kept.
A box renamed, by its admin or its network, adds nothing,
and the new short name is left out of the server certificate until
`MASSIMO_LOCAL_NAMES` holds it.
A public name that the CA newly may sign (compared with the certificate
before) is warned of once, in the log or by the command that made it;
not one of the local scope, of a home router's domain
(`fritz.box`, `attlocal.net`, `easy.box`, `o2.box`, `kabel.box`)
or of the public certificate, and no public suffix itself.

**The server certificate's names** are those of the box now,
of the settings now and those added by hand,
never those of the certificate before.
A start issues it again where the settings gave it a name
that they give no more; a changed host name or address alone does not.
On a phone, where no command makes a certificate,
the server there also issues it again, at a start and while it runs,
for an IPv4 address on the LAN that it lacks,
where it listens for other devices ([docs/app.md](app.md), "The core").
Where that certificate is not written, the old one is served.
A name that moved to the names of `-tls acme` stays listed
until Let's Encrypt's certificate for it is loaded.

**Which certificate a name gets.**
The public certificate (the files, or Let's Encrypt's) answers its names
once it is loaded, Let's Encrypt's only until its end,
the box's everything else,
and the box's lists no DNS name that the loaded public certificate covers;
it is issued again when that overlap appears or goes away.
A name of `-tls acme` that has no certificate yet is answered by the box's
where its certificate lists it, and ordered beside the handshake;
the TLS-ALPN-01 challenge of a name of `-tls acme` always reaches
the ACME source.
A session is resumed only for a name that gets the same kind of
certificate as when the session was made.

**The signing certificate.**
The signed answer (docs/api-v1.md, "The signed answer") has a key of its own,
made in memory at each start and in no file and no backup.
The CA signs its certificate,
which names nothing of the box
and is marked by the subject common name `massimo server proof`,
a name no server certificate of the box can have.
Its extended key usage is document signing alone,
which the CA's, server authentication, does not hold,
so that a verifier that holds to the usages takes it for nothing:
the app checks the CA key's signature on it itself.

**The hand-over.**
At a start with a `self-signed.key` there, its key signs a statement that names
the node id and the CA key (docs/api-v1.md, "Key statements"),
the statement and the certificate are written to `handover.json`,
and only then is the key deleted,
with its copies (`self-signed.key.before-restore*`, `self-signed.key.tmp`
and a write's leftovers).
A crash leaves the key, and the next start signs,
or the statement, and the next start deletes the key.
A pair that does not load signs nothing and stays.
A `handover.json` that does not parse is moved aside as
`handover.json.damaged` and logged;
the start signs anew where the old key is still there,
and goes on without a statement where it is not.
A restore of an older backup with its TLS files puts such a pair where
`box.pem` and `box.key` are: the next start signs with it too.
A server without a store (`server run -addr`) signs nothing.

A server backup holds `handover.json`, which is public,
and a restore puts the statements that name the node the box has then,
and whose certificate is the one they pin and signed them,
on a box that has none of its own, whatever the restore takes besides:
a box set up on a new disk with its kept key and node id
(`-identity`, `-identity-key`) still leads apps over.
A build before this one cannot decrypt a backup that holds the file.
**Backups made before the CA hold `self-signed.key`.**
Its holder can sign a statement
that leads an app which has not moved yet to a CA of their own:
delete those backups, or encrypt them again for keys only you hold.

**A rollback** to a build before the CA finds `self-signed.pem` without its key
and makes a new self-signed pair;
browsers and apps ask once more,
and the next start of this build signs a statement for that pair.

### The sign-in by OPAQUE

A user of `auth_version` 2 signs in by OPAQUE (RFC 9807),
and the server never sees the password: the client blinds it,
the server evaluates it under a key of its own for the user,
and the client runs argon2id over the result, in the browser,
at the parameters above, and keeps the password.
The server keeps a registration record in `users.opaque_record` (192 bytes:
the client's public key, a masking key and an envelope) with its argon2id
parameters in `users.opaque_ksf`, and `password_hash` empty;
nothing it keeps is a hash of anything the client sends.
A guess against a copy of the store needs the server's keys too,
`identity.key` in the data directory (mode 0600, section "The key file"):
the AKE private key and the OPRF seed,
and then costs an argon2id a guess, as a hash does.
Lost, the key file makes every record useless and its user needs a password set again,
so the box's backup keeps the data directory, not the file alone,
or a copy of the key file is kept elsewhere (section "The key file and the backups").
The OPRF key of a user follows from the seed and the login name,
which does not change, so a name meets the same key with a record,
with a hash of version 1 or with no user at all;
a name without a record is answered from a fake one of the same shape,
and the start does not tell which names exist.
The suite is ristretto255-SHA512 with 3DH,
`github.com/bytemare/opaque` on the server and `@serenity-kit/opaque`
(`opaque-ke` in WebAssembly) in the browser.
The answer to a start also carries `check`,
an HMAC of the node id and the CA's public key keyed with the KE3 the server expects,
by which an app that knows the password confirms the CA
before it trusts the server's certificate
(docs/api-v1.md, "The sign-in by OPAQUE"; `Store.ServerCheck`).
It is no proof of which server has the password:
any server holding a record of the same password can make one for its own CA,
and so can whoever knows the password,
for a sign-in they answer themselves with a record of their own.
A copy of this store and key file is this server to any client.
`bytemare/ksf`, which the Go module pulls in, does not build for 32-bit
targets in its release 0.5.0; `third_party/bytemare-ksf` is that release with
the two lines fixed, through a `replace` in `go.mod`, until a release has it.

What it costs the server: a start (KE1 to KE2) takes 0.76 ms and 20 KB on one
amd64 core and 5.1 ms on a 32-bit build, the finish a MAC check
(`BenchmarkOpaqueLogin` in `internal/store`),
so about 0.1 s on the Raspberry Pi 1 by the ratio of section 6's hashes,
against about 2 s and 19 MiB for a hash.
The sign-in takes two requests (docs/api-v1.md, "The sign-in by OPAQUE"),
and so does a registration: the server answers the client's request,
keeping nothing, and the record arrives with the user add or the password
change in place of `password`.
One's own password change proves the current one with a sign-in whose finish
answers a proof, good once for five minutes, in place of a session.
A sign-in started and a proof keep the row's password columns as they were
(`PasswordState`, in memory only, for that comparison alone)
and are refused once the row holds others,
whichever process wrote them; the rehash at a sign-in is none,
since the state is taken after it.
What rests on such a check is written by a statement that compares the state
again in its own transaction, the session of a password sign-in
and one's own new password among them, so that no change falls in between.

A user of version 1 moves to version 2 at the next sign-in in the browser.
The browser cannot know a user's version, and the start does not say it,
so the start of a user of version 1 is answered from a fake record and the
browser cannot finish it;
while the box takes the password sign-in, the browser then sends the password,
over TLS, with the start's login, which the sign-in takes over,
so the attempt counts once.
The answer adds a proof, good once,
and the browser registers the same password and sets the record with it:
the hash is gone, and the password crosses no more.
The proof is marked, so that the server takes the record for the same
password and leaves `password_changed_at` as it was.
That is the one time an existing password crosses;
the other is a mistyped password of a user of version 2,
which the browser cannot tell from one of version 1 while the box takes the
password sign-in.
The setting `auth.password_login` (true by default) ends both:
off, `POST /api/v1/login` answers `403`, the start says so,
and every user signs in by OPAQUE alone.
System settings → Users shows the switch to a holder of `settings`,
with how many users still have a hash,
who cannot sign in once it is off until a password is set for them.

### The second factor

A user may have a second factor, a code of an authenticator app (TOTP),
beside the password (AP SecondFactor; `internal/store/factors.go`,
migration 0201).

- **One a user**, in `user_factors`, of kind `totp`.
  An integration's user has none, since it signs in by no password.
  A user removed takes its factor and recovery codes with it.
  Replacing a factor is dropping it first
  (`SetFactor` refuses a user that has one).
- **Sealed.**
  `secret`, the secret of the codes, and `recovery_key`,
  32 random bytes of the factor's own,
  are sealed under the key file with the row's uuid as additional data,
  as the other secrets of the store are (section 6,
  "Sign-in through OpenID Connect").
  With the key file lost neither opens:
  no code and no recovery code can be judged,
  and the factor is to be reset.
- **A code passes once.**
  `last_step` is the newest time step a code was taken for,
  the enrolment's code included,
  and only a newer one is taken (`UseStep`, one statement),
  so that a code that was read over a shoulder or sent twice at once passes
  nowhere again, also after a restart.
- **Asked after a password.**
  A password sign-in by a user with a factor, by OPAQUE or of version 1,
  for a session or for a proof of the password,
  keeps a pending step in the server's memory and gives nothing yet
  (`internal/server/second_api.go`; docs/api-v1.md, "The second step"):
  it lasts five minutes, is held to the address, takes three wrong codes
  and gives one session or proof, and a restart ends it.
  After a reset a sign-in for a session keeps such a step too,
  which asks the one-time code.
  The server judges one code at a time,
  from the lockout's check to the failure's count.
  A sign-in through a provider or by a key asks nothing.
- **A code is judged against the factor that was read**:
  `UseStep`, `UseRecovery` and `FactorFailed` name it by its uuid,
  so that where it was reset and set again in between,
  a code of the old one neither passes the new one nor counts against it.
- **Ten recovery codes**, each of ten characters of base32 (50 bits),
  shown once as `xxxxx-xxxxx` and taken once, however they are typed.
  `recovery_codes` keeps each as its HMAC-SHA-256 under `recovery_key`:
  a plain hash of 50 bits could be searched in a copy of `massimo.db`.
  New codes replace all the old ones.
  Because the key is the factor's own,
  a restore that seals it again under another key file
  keeps the codes good.
- **30 wrong codes in a row** (`failures`),
  a wrong recovery code counting as one,
  close the factor to codes:
  it takes a recovery code alone until a right one or a reset.
  A right code or recovery code sets the count to 0.
  This is beside the lockout ("The lockout"),
  whose fixed window a patient guesser stays under.
- **A capability may need one** (`capabilities_second_factor`,
  migration 0202), marked once for all roles.
  A user needs a factor where their role holds a marked capability,
  includes counted; an integration's user never does.
  One who needs a factor, has none, has never signed in, was never given
  a one-time code and had no password removed
  sets it up inside the first password sign-in,
  before a session is made
  (docs/api-v1.md, "Setting a factor up at the sign-in").
  A session that gave none is limited:
  the marked capabilities are off in it
  (docs/api-v1.md, "Needing a second factor").
- **A token says whether it gave a factor** (`tokens.factor`):
  1 for a session made after the second step or marked since,
  a key made by a token that has it,
  and the settings file's key at every start;
  a session made from a key copies its key's,
  and a key given a new secret takes the mark of the token that asked for it.
  A key of `massimo user token` has 1 too.
  A session through a provider has 0.
  `users.provider_2fa` is the user's choice that a sign-in through a provider
  asks the factor: set only while the user has one (`SetProviderFactor`),
  kept by a reset, 0 again where the user turns the factor off.
  `users.factor_begun` is 1 once a factor has been stored or a one-time code
  made for the user, or a password of theirs removed,
  and nothing sets it back:
  a restore of users keeps it for a user who is here before it
  and in the backup under the same uuid,
  and sets it where that user had a password here and ends without one;
  a user new from the backup has the backup's value.
  The removals that count include those for everybody
  (`massimo user remove-passwords` and `end-keys`, a removed user's too)
  and a password a restore leaves out
  ("A backup older than an invalidation", "A backup from before the box's key").
  The tokens of before have 0.
  A user turning their own factor off takes the mark from every session of
  theirs; keys keep it.
- **Only a token marked 1 makes a key or gives one a new secret**,
  where its user has a factor or needs one
  (`403 2fa_needed_for_key`).
- The enrolment may end the user's other sessions and keys (`RevokeOtherTokens`):
  all but the calling one,
  the key a calling session was made from, and the settings file's key,
  with the keys the ended ones made.
  A user's own new password may end them the same way (`end_others` of
  `PUT /api/v1/users/{name}`, AP ServerTrust v1.6, Block 18, D70-A): the
  password is stored first, and a failed ending leaves it stored.
- **Turned on, off and reset** under the user's name
  (docs/api-v1.md, "The second factor"), and on the box by
  `massimo user totp <name> off`.
  Turning it off and new recovery codes take a session asked for the
  password, and no code of their own (D90-C).
  A new secret waits ten minutes in the server's memory for its first code.
- **One-time codes** (`setup_codes`, migration 0202), one a user at most,
  ten characters of base32, good once, void after 30 wrong ones in a row.
  Each code has its own life, 7 days unless another is asked (1 hour to
  30 days, `SetupCodeUse.Life`), and ends with its user's `expires_at` where
  that is sooner.
  The row keeps the code's HMAC-SHA-256 under 32 random bytes of its own,
  sealed under the key file with the row's `uuid` as additional data, so that
  a copy of the file cannot be searched.
  The `uuid` names that one code: it is spent by deleting the row of that
  `uuid`, so that a code replaced meanwhile is not taken for it.
  A running session is unlocked by it, the next code made and the session
  marked in one transaction (`UnlockWithCode`), and a factor set up in a
  session spends it as it is stored (`SetFactorWithCode`).
  At a sign-in it is spent in the transaction that makes the session,
  with the factor stored or the next code made
  (`FinishCodeSignIn`, `internal/store/codesignin.go`):
  one code gives one session.
  A code in place of the password may end with a provider's account
  linked instead of a password, in the same transaction.
  `at_sign_in` (a reset's) and `replaces_password` say what the sign-in asks;
  a new code keeps both of the one it replaces, not its life.
  An invitation (`Invite`, `internal/store/invitations.go`; AP Apartments
  v1.6, Block 15) writes a guest, its code and its stays in one transaction,
  or a new code and the stays for a user that has never signed in, or the
  stays alone; it has no table of its own.
  A code with `replaces_password` is a new user's or one given for a
  forgotten password (`AddCodeUser`, `GivePasswordCode`): the user has no
  password, and signs in with the code at a route of its own, whose failures
  count in the lockout alone
  (docs/api-v1.md, "Signing in with a one-time code").
  Setting a password deletes it, or where `at_sign_in` is set clears
  `replaces_password`.
  A user with a factor has a code only in place of a password:
  storing a factor deletes the row, or keeps it for `replaces_password`.
  An expired or void code leaves its row until another is made.
  Removing a user deletes it, and so does `SetKeyOnly`, which removes the
  password and the factor with it; a restore of the users sets the expiry of
  every code it brings back to the moment of the restore.

### The commands

`massimo user add <name> [-role <key>] [-display-name <text>]
[-expires <time>] [-no-password | -password-stdin | -code]`
(the role's key is `owner`, `manager`, `operator`, `guest`,
`viewer`, the default, `integration` or that of a created role;
`-expires` is a guest's end, RFC 3339;
the password is asked twice, or read from standard input,
`-no-password` makes a key-only user,
and `-code` gives a one-time code in the password's place), `user list`,
`user passwd <name>`,
`user rename <name> <new name>` (asks for the password again,
or `-no-password`), `user disable <name>`, `user enable <name>`,
`user totp <name> off [-revoke-keys]` (the second factor away, the sessions
ended, a one-time code printed), `user totp <name> code` (a new one-time code),
`user token <name> -label <text>` (prints a new API key once),
`user tokens <name>` (the sessions and keys with their ids),
`user revoke <name> [<token id>]`.
A login name has 1 to 254 of the letters `a` to `z`, digits and `. _ - @ + '`,
starting with a letter or a digit, lower case (`internal/store/usernames.go`);
a command line takes a name with an apostrophe in double quotes.
The setting `auth.user_names` (`any`, `email`, `email_mx`) asks a new name
to be an e-mail address, with `email_mx` one whose domain takes mail;
`user add` and `user rename` read it and look the domain up as the server does.
It is checked where a name is made only: names that exist stay and sign in,
and the bootstrap `owner` and integration users are exempt.
A new password has 8 to 64 characters and contains no name of the user's or the box's,
nor `massimo` or `maxcube` (`internal/password`),
of an e-mail address the whole of it and the part before its `@`, not its domain's words;
one set before stays valid, but a rename asks for one again.
These are the only commands that open the store;
they take `-data` like `serve` and run as the service user,
which reads the service's settings and store from any directory
(`sudo -u _massimo massimo user add anna`),
beside a running server thanks to WAL.
Run by anyone else, the data directory is `-data`, else `MASSIMO_DATA`,
else the current directory, where they create no store:
without `massimo.db` there they refuse,
naming the service's command where the service is installed,
so that a password or a key never goes to a store the server does not read
(the owner's commands on the breno box did, on 2026-11-12, without `sudo`).
`store migrate` creates a store only in a directory named so.
Each change names the store it wrote,
and a store other than the service's, where the service is installed,
draws a warning.
A `user add` that makes the store's first regular user prints a second line,
what was set up before it and still works, where anything was,
and writes the log's `open_setup` line by the command line (above);
whether it is the first is counted in the transaction that writes it,
so that of it and a first owner made at the same moment one alone is told.
`user add` and `user passwd` set a password of version 2:
both halves of the registration run in the command,
with the server's keys from the data directory,
and the key stretching runs as the browser's library runs it,
with `opaque-ke`'s salt of 16 zero bytes and output of 64,
which RFC 9807 leaves open,
so that the record opens in the browser;
`tools/ui-test` checks that with a user the command added.
The record holds the name it was registered under,
the credential identifier from which the server derives the user's OPRF key,
so `user rename` registers the password again under the new name
and ends the user's sessions; its keys, preferences and audit stay with the row.
A password these commands write waits for nothing,
and one of `user passwd` or `user rename` ends a wait that runs
(docs/api-v1.md, "Mail", "The wait").
A removed user's row keeps its name, which is unique among the users not
removed only (migration 0024, StoreRaise.D10-A),
so that the name is free and a user added under it is a row of its own.
From migration 0015 to 0024 a removed row was renamed `<name>-del-YYYYMMDD-HHNN`,
the removal's time in UTC, `-<id>` added where that was taken;
0024 took the suffixes off.
(Until 0015 a new user took the removed one's row over, with its history.)
The audit records them with `user_id` NULL and `remote` `cli`.

### The lockout

`authLimiter` keeps its behaviour, backed by `auth_failures` (section 5):
a failed token, ticket or password check counts against the address and,
for a login, against the user name;
a request that offers no token and no ticket is refused uncounted,
and so is a token the store issued that has ended:
revoked, past its end, its user removed,
or a session whose key was revoked (`TokenEnded`;
`docs/api-v1.md`, "Authentication");
ten in a minute lock for five minutes with `429` and `Retry-After`.
The counters survive a restart,
which closes the loophole where a restart cleared them.

The counters see a failure only once its hash is done,
so attempts sent together would all pass them.
An address therefore signs in once at a time:
a login from an address whose sign-in is still being checked is `429`
with `Retry-After: 1`, which counts as no failure,
so that the lockout counts each attempt before the next one starts;
the web UI's dialog sends one at a time.
A sign-in by OPAQUE holds its address from the start to the finish,
at most a minute, and counts as a failure at the start:
the client can tell from the start's answer alone whether its password was right,
so a start never finished is a guess all the same.
The finish that proves the password clears the counters as a password sign-in does,
and lifts a lockout that its own start set.
For a user with a second factor neither does:
the right password counts once, a password sign-in's as a start's,
and each wrong code counts, so that the right passwords between them wipe
nothing and the codes cannot be guessed without end (AP SecondFactor, D62-A).
The code that passes clears the counters,
and lifts a lockout that its own password set;
that lockout does not hold up its own three codes, any other does.
And the hashes are bounded besides.
At most one a core, four at the most, run at once, and eight more wait;
a check, a user add or a password change beyond them
is answered `503` with `Retry-After: 5`.
So a box holds at most that many 19 MiB blocks for passwords in use at once.
`GET /api/v1/system` and System info tell the numbers a server runs with:
`cpus`, `password_slots` and `password_queue`.
Before the gate collected, the freed blocks waited for the collector as well:
eight checks sent together peaked at 38 MiB of heap with one slot,
152 MiB without the bound, and eight times 64 MiB with the parameters
of the first releases (`BenchmarkPasswordChecksAtOnce` in `internal/store`,
whose gate collects nothing, as every gate of a test binary).

The gate also frees what the hashes leave.
On a 32-bit ARM the collector scans a hash that asynchronous preemption
stopped in the middle conservatively,
so a word of its state that looks like a pointer keeps a dead 19 MiB state:
a Raspberry Pi 1 went to 175 to 214 MB after ten wrong passwords,
on a box with 437 MB (measured on 2026-12-12).
A collection that runs while no hash does frees them,
and a flooded gate with several slots never drains,
so after as many hashes have begun as it has slots, since its last collection,
the gate freezes:
it begins none, the running ones finish, a collection runs with none running,
and it opens again; it also collects whenever it drains.
Those who wait are served in the order they came,
and those who arrive during a freeze or a collection wait behind them.
A box then holds its base and about one state a slot, whatever the load,
twice that where a check rehashes an old hash in its slot:
66 MB against 175 to 214 MB on the Pi 1, 116 MB against 205 MB on four slots.
One slot, the Pi 1's, collects after every hash,
which takes about 50 ms against a hash's seconds;
with several, a slot that frees up during a freeze waits for the collection,
and a caller is refused (`503`) once those running and waiting are as many
as the slots and the eight places, so one can be while a slot is free.
A check reads its user inside its slot, and the read has a deadline of its own,
`userReadWait`, half a second:
past it the slot is given back and the caller is answered `503` as for a full gate,
so that a stalled database cannot hold every sign-in;
the write of a rehash has no deadline, being rare.
Such a stall is logged as a warning to the server's log and stderr,
never to the database, which is what stalled,
and names the deadline and nothing of the user:
the first at once, which starts a window of 30 seconds,
then one line a window that counts the stalls since,
by a timer, so that a flood that has stopped is logged too.
The same code runs on every platform, with no case for the 32-bit one.

### Sign-in through OpenID Connect

A user may sign in through an OpenID Connect provider beside the password (AP Oidc):
Nextcloud, Google, Microsoft, Authentik, Keycloak,
each a row of `auth_providers` with its issuer,
whose discovery document names the endpoints, and the client's id and secret.
A user's identity at a provider is a row of `user_identities`:
the provider's subject (`sub`), which does not change,
finds the user at each sign-in.
An e-mail an owner assigns to a user is a pre-link without a subject,
bound to the subject at the first sign-in with that e-mail verified by the provider,
and by the subject alone from then on, since an address can change hands.
A waiting e-mail is one per provider.
Where a provider creates users (`auto_create`),
a sign-in without an identity creates one with the provider's role
(`viewer` where it names none),
for an e-mail of the allowed domains (any where none are named),
its name from the provider's `preferred_username` or the e-mail,
`-2`, `-3` added where taken,
or, where `auth.user_names` is `email` or `email_mx`, the verified e-mail itself,
refused and not suffixed where it is taken.
A removed provider is a tombstone whose identities are deleted,
and a removed user's identities go with it.
An owner may assign the user id at the provider (`sub`) instead of an e-mail,
bound from the start (AP Oidc v1.1).
A user links its own account by a sign-in at the provider started from My profile,
which replaces the user's other identities at that provider;
an account another user has is refused.
Each sign-in and link writes what the provider said of the account:
the e-mail, the name, the user name and the groups (migration 0019).
A provider may admit only some groups,
read from its groups claim (migration 0020):
an account in none of them neither signs in nor links.
An identity no sign-in has used may be changed;
a used one is removed and assigned again.
The client secret is sealed (AP Oidc v1.1, Block 9; AP SealedSecrets v1.0):
AES-256-GCM with a key derived from `identity.key` (HKDF-SHA256, its own label),
so no key file of its own;
the column keeps `v2:` and the base64 of the nonce and the box,
the provider's uuid its additional data,
so that a box copied to another row does not open.
A copy or a backup of `massimo.db` alone so does not hold the secrets.
A plain secret, as v0.15.0-alpha.1 kept them,
is sealed at the next open of a writable store;
so is one a build of main sealed as `v1:` with a key file of its own,
`secret.key`,
which is then renamed `secret.key.retired` for the owner to delete.
Lost, or another store's, `identity.key` leaves each secret unopened,
as each password: the provider answers `secret_lost`,
and the owner enters the secret again;
a change that does not write it keeps the box, which the key found again opens.
The secret is never answered (`has_secret`).

### Integrations

An integration, Home Assistant first,
acts for users of its own (AP IntegrationUsers, migration 0021):
a row of `integrations` per installation the owner approved,
and per request waiting or refused.
A request comes without a key and waits ten minutes with a short code the owner compares;
at most five wait at once.
Approved, the integration gets its own user `<uuid>:`,
the integration's uuid and a colon, holding its API key,
a user `<uuid>:system` for the calls no user started,
both with the role `integration` and `users.integration_id` naming it,
and its maximum, `max_caps` (migration 0024,
StoreRaise.D3-A and StoreRaise.D8-C; until then a `key` made from its name,
`casa-esempio`, and users `<key>` and `<key>.system`).
The own user's `display_name` is the reported name at first,
and follows a name reported anew only while it still is the name reported before:
a name the owner gave stays.
The names of an integration's users follow `^<uuid>:([a-z0-9]{1,64}|system)?$`;
only the store makes them, and the rule of every other name has no colon.
An integration's user acts through its integration alone:
the store gives it no key but the integration's own (`CollectIntegrationKey`),
no session, no password of either version and no identity at a provider
(`ErrIntegrationUser`), whatever its role,
so that no route can give it a way in of its own;
what it held before stays, a key acting while its integration is active and
within the role `integration` and the integration's maximum,
a password or an identity signing in nowhere.
They are not regular users: they neither close an open server nor block its
first owner ("Bootstrap and compatibility").
A request approved as an earlier integration (`merged_into`) reuses that one's row,
users and links, as after a key lost or revoked;
a revoke ends the key and keeps the rest.
`instance_id` is the installation id the owner accepted;
a call from another is refused and the id kept in `pending_instance`
until the owner accepts it.

Each of the integration's users is a row of `user_identities` with `integration_id` set,
its id at the integration as `subject`: made at its first call,
with a user of its own (`real_user_id`, named `<uuid>:<the id, lower case>`;
`own_user_id` and `<key>.<the id's first 8 characters>` before 0024) of the role
`integration`.
`effective_user_id` is the user its calls act as: its own,
or the Massimo user the owner linked it to,
several of an integration's users to one where wanted.
Removing a user removes the identities that act as it,
an integration's user's own too, linked or not (AP AccessEnds, D54-A).
The integration's next call for that user makes its identity anew, unlinked:
with its user `<uuid>:<the id>` made anew where that was removed,
or, where the Massimo user it was linked to was removed and it is left,
with that user again, as the owner left it (AP LinkedRemoval, D2-A);
never with a user of that name of no integration or of another,
nor with one another identity has.
An identity whose own user was removed while the identity stayed,
as an older store holds one, acts for nobody:
no list shows it, no link takes it and no stream goes on for it,
and the next call removes it and makes it anew so, without a migration (D1-A).
One whose linked user was removed only a link racing that removal could leave,
which the link no longer lets through, since it reads its target
in the transaction that writes it;
it is treated so all the same.
The log and the audit write both:
whose rights a row was made with (`effective_user_id`),
and who made it (`real_user_id`).
A call's capabilities are what the user's role, the role `integration`,
the linked user's role,
the maximum and the call's level all allow (docs/api-v1.md,
"Acting for an integration's users").

0021 made `user_identities` again for both kinds,
`provider_id` NULL for an integration's: a store of a 0.15.0 alpha,
once migrated, is not for that alpha again,
although `min_reader` stays 1 (D10-C), since only the alphas had the table.
An integration may provide units (`units`, migration 0500),
such as a heating unit, keyed by its own key for each.
An integration that is disabled, a revoked one among them,
has its units marked unavailable in the same transaction,
and only an active integration's units are written.
Its units go to other integrations only where
`units_to_integrations` is on.
An integration has at most 32 units, counted in the transaction
that inserts one.
The delete of a unit by its source keeps its row in `units`
(HeatSource.D22-D): `deleted_at` is set, the state emptied and the unit
unavailable, while its id, uuid, source key and description with its
labels stay, so that `commands.unit_id` and `log.unit_id` go on naming
it. No read returns it but `HistoryUnit` and `HistoryUnits`, for the rows
that name it, and it does not count against the 32.
The row of a deleted unit is removed
once no command and no log row names it: at the delete itself, which
writes its own line first, else by the next prune of the log or of the
commands (`PruneUnits`).
Of the deleted units of one integration that no command and no open
warning or error names, at most 32 are kept, the newest deleted
(HeatSource.D33-A): the older ones are removed by the same steps,
their lines' `unit_id` is set to `NULL`,
and those lines are read as lines of an unknown unit.

A unit's command is a row of `commands` with its `unit_id`, the target
`unit:<uuid>`, and in its `request` the `item` and the `value` or `params`.
Who reads it is decided by the unit (HeatSource.D32-A, D37-A;
docs/api-v1.md, "Commands and Idempotency-Key"): its author, or a holder
of `audit` who sees the unit; through an integration either only while the
caller sees the unit; a scoped user none.
It ends once, by a compare-and-set on its state (`FinishCommand`),
and only who won writes the log's line.

A unit's log row has its `unit_id`, no Cube, a kind that is a unit's
alone (`unit_…`) and the visibility `audit`.
Its reader is decided by the unit instead of by that visibility
(HeatSource.D31-A, D32-A; `EventQuery.Units`, `internal/store/unitlog.go`):
whoever sees the unit reads it, a holder of `audit` who does not, does not;
a row of an unknown unit goes to a holder of `audit` who does not come
through an integration, and never to a scoped user.
The filter is part of the query, so that a page is full where the rows are there.
A server from before this rule, after a rollback, shows these rows to
holders of `audit` alone.

A unit's audit row has no column of its unit:
its target is `unit:<uuid>` (or what a refused request named),
and a row refused before its target was known has the unit's route
in `detail.path` alone.
A caller through an integration is listed such a row
only where the target names a unit that it sees,
a deleted one still kept too, and so none of a pruned one
(HeatSource.D38-A; `AuditListSeen`, `internal/store/audit.go`);
the filter is part of the query, as for the log's rows.
Every other caller is listed every row.
A server from before this rule lists them all to a holder of `audit`.

The settings: `integrations.requests` (true by default) lets integrations ask;
`server.proxied_url`, which the server writes,
is the address a trusted reverse proxy serves it at,
the announcement's `url` where `MASSIMO_PUBLIC_URL` is not set;
only a request of a caller who holds `settings` sets it.

### The scope of a user

AP Apartments v1.4, Block 9, part 9a (D42-A, D56-A, P4, Q1, Q3):
`Store.ScopeOf(ctx, user, now)` answers which rooms a user may reach,
in one read transaction,
with the caller's `now` (the store's clock is `Store.Now`;
nothing is cached across calls).
Nothing in the server reads it before part 9b; it limits nothing by itself.
The answer is a `*store.Scope`, and **nil means unscoped**:
"scoped" is "not nil", and no check reads `len(Rooms)` for it,
since a guest whose stay ended has the empty set,
which is a scope that grants no room.

- **`own(u)`** applies where `u`'s role carries the guest flag (`roles.guest`),
  `u` holds a stay row that is not deleted, of any date and in any apartment,
  a removed one included (it fails closed),
  or `u` is flagged `users.scoped` (D56-A).
  It holds the rooms of the live apartments whose stay holds now
  (`Stay.StateAt`: current while `lo <= now < hi`,
  so a stay ending exactly now is past), read in the apartment's zone (D51-E:
  the stay's dates are local times), else the server's,
  less the rooms that are lost.
  No current stay is the empty set.
  Apartments of the scope are those whose stay holds,
  with the scope's rooms in each, one without rooms included.
- **`bound(u)`** applies where `u.bound_by_maker` (P4):
  the maker's effective scope where the maker is scoped now,
  else the copy in `user_bounds` (Q1), else the empty set.
  A removed maker is none that is scoped.
  A disabled or expired maker still bounds: the bound follows rows,
  not the account's state.
  The chain stops at `MaxScopeDepth` (8) links: a user, its maker,
  that maker's maker and so on, 8 hops at most.
  A longer chain, a cycle,
  a maker whose row is missing and a bound user with no maker recorded are
  the empty set, with a Warn once per user and cause.
  The chain is counted as the read follows it:
  a link to a removed maker is the last, since the read goes on with its copy.
  The same cap is refused where a user is made:
  `AddUser` and the other inserters of a regular user fail with
  `ErrScopeChainTooDeep` where the maker's own chain is already 8 links long,
  rather than make a user that is born empty;
  the same error covers a chain that cannot be followed there
  (a cycle, a maker row that is missing).
  A maker that is removed makes no one: `ErrNoUser`.
- **Errors.**
  An error is never unscoped: callers refuse.
  `ScopeOf` returns nil and an error for an unknown user (`ErrNoUser`),
  a failed transaction or context, and any SQL error,
  an unreadable row of a maker among them.
  Only what the rows say is the empty set: those cases of the chain above.
- The **effective scope** is `own ∩ bound` where both apply,
  the one that applies otherwise, and nil only where neither does.
  Of an intersection the apartments are those that hold a room of it,
  with those rooms;
  a user with stays alone keeps an apartment that holds no rooms,
  and a user that is only bound lists the apartments that hold a room of its
  maker's scope.
- **Units** (AP HeatSource v1.3, Block 9).
  Each apartment of a scope carries the uuids of its units
  (`ScopeApartment.Units`, sorted, the lost ones left out;
  `ScopeApartment.HoldsUnit`).
  The scope has no list of units of its own:
  whether an apartment that holds units and no room gives a user anything
  is not decided here.
  A scope read from the copy of a maker's scope (Q1),
  which records rooms alone, holds no units,
  whatever the apartments of those rooms hold now.
  Where own scope and bound both apply, or two scopes are narrowed
  (`NarrowScopes`, a call through an integration),
  an apartment keeps of its units those, by uuid,
  that an apartment of the second holds, whichever one,
  of those that hold a room of the intersection.
  A unit put in or taken out, deleted or of a removed integration
  is a changed scope to the server, as a changed room is.
- **`Until`** is the next start or end of a stay after `now` (an open end is
  none), over the user's own stays in live apartments and its makers';
  zero for none.
  **`HasStays`** says the user holds any stay row.
- **The sticky flag (D56-A).**
  `AddStay` sets `users.scoped` in the transaction that writes the user's first
  stay row; a purge (`EndStay` with `purge`), a deleted row,
  a removed apartment and a restore never clear it,
  so none unscopes a user by accident.
  `Store.ClearScoped` is the one way,
  which the server reserves for an unscoped holder of `users`
  (`PUT /api/v1/users/{name}` with `"scoped": false`, part 9e).
  `Store.ClearBound` clears `bound_by_maker` and the copy the same way
  (`"bound_by_maker": false`).
  Where the flag, a row and the guest flag are all gone, the user is unscoped.
  The migration flags every user that holds a stay row.
  **A restore** replaces the stay rows (scope `apartments`) and the flag (scope
  `users`) separately,
  so it keeps them consistent in its own transaction (`restorer.keepScoped`):
  after a restore of either scope,
  every user that was flagged before and is still there is flagged,
  and so is every user that holds a stay row; the flag is never lowered,
  and a restore of the users that brings an older flag cannot unscope a user the
  live rows scope.
  A role's guest flag limits its users without theirs, so a restore of the
  `users` or the `integrations` that brings an older flag or role would widen
  them: every user that was of a guest role before and is of none after is
  flagged too, a user moved to a guest role since the backup among them;
  so is a user that only the backup had, restored into a role that was a
  guest role here and is none after.
  Owners are excepted.
  A restricted restore flags an account it adds whose role is a guest role in
  the backup and none here.
  One line of the log says how many.
  An administrator clears the flag on purpose (`"scoped": false`).
- **The log window (AP Apartments v1.5, Block 12).**
  `Store.LogWindows(ctx, user, now, rooms)` answers, for the rooms of a scope
  (by uuid), the windows in which a scoped user may read the log rows of
  each: a stay's `[starts_local, ends_local)` as instants (`Stay.Window`, in the
  apartment's zone as it is at the call), a room's windows the union over the
  user's stays in the live apartments that hold it; a user bound by its maker
  alone has its creation on, cut by the maker's windows, and none where the
  maker's scope is a copy; a user with no scope is open on every room asked
  for, which the caller's scope narrows.
  A window starts at the later of the stay's start and the stay row's
  `created_at`, and at the later of that and the `created_at` of the
  `apartment_rooms` row of the room (D64-A): a stay made late, or a room
  taken in later, reads none of the rows of before, nor of the guests before
  it; a room moved out and back reads from its return.
  Windows are clipped to the log's retention (`log.keep_days` and a day for the
  daily prune): a span that ended before it is dropped, one that began before
  begins at it. A creation time that does not read opens nothing: a stay
  row whose `created_at` does not read is skipped (it has no window), as is a
  room's, and a bound user's own creation.
  `EventQuery.Windows` applies them in the events query itself
  (`windowTerm`): the walk of a Cube reads the id range between the earliest
  start and the latest end of that Cube's windows (as `Since` and `Before`
  do, by the covering index `log_cube_time`: the subqueries are `INDEXED BY`
  it), and the windows are one JSON argument read by `json_each`, a filter and
  no range of an index, so that a page keeps its own index and the id order
  and any number of windows is no depth of expression; a row passes where the
  room it is read by is a window's room and its time lies in it; a nil list is
  no limit, an empty one no row, a page of windows holds no server row, and a
  row of no room never passes.
  A row is read by its room (`effectiveRoom`), but for one written between a
  move's radio writes and the new life it starts (S3): it carries the old life
  and the new room, and is read by the room `NewLifeOnMove` wrote back to the
  old life (the life, found through `merged_into`, ended at or after the row, in
  another room than the row's, and the life that follows began at that end in the
  row's room).
  `Events` names a row's `device_id` through `merged_into`, one step (R4).
  `Store.EventsInWindows` tells which of some ids the windows let through, for
  the alerts of a device's flag.
  A windowed read leaves out the lines of a settings run (`config_run`,
  `config_run_room`) and of a Cube's restore (`restore_step`,
  `restore_done`): both are the house's.
- **The copy (Q1).**
  Where a write ends a maker's scope,
  the same transaction writes its effective scope at that moment into
  `user_bounds` for every user it bounds (`invited_by` is the maker
  and `bound_by_maker` is set, not removed):
  the rows of each are replaced by the scope's room uuids.
  The writes are `DeleteUser`, `ClearScoped` and `ClearBound`,
  and `EndStay` where it deletes a stay row (`keepBounds`),
  each writing only where the user had a scope before and has none after.
  So **a stay that ends with the clock writes nothing**;
  **a maker out of its last row stays scoped through its flag**, writes no copy,
  and the users it bounds follow it to the empty set until the flag is cleared,
  when the copy of its then scope is written (the empty set,
  since no stay holds);
  a maker whose flag is missing (a row the flag did not reach) copies at its
  last row, as Q1 says.
  A copy made in a gap between two stays is the empty set, which is no row.
  A copy names rooms by uuid; a room gone is ignored where it is read,
  and it can hold rooms that no live apartment holds any more
  (the apartment was removed, or the room left it):
  access is decided by `Rooms`, never by `Apartments`.
  The copy is read only where the maker is not scoped,
  and a maker put into an apartment again widens its users' bound to its new
  scope again.
- **A user's own stays (part 9d).**
  `Store.StaysOf(ctx, userUUID)` lists the user's stay rows that are not deleted,
  of any date and in any apartment, a removed one included (marked
  `ApartmentRemoved`, the row staying as `DeleteApartment` leaves it),
  by their start, each with its apartment's name and the zone in use
  (`ZoneName`: the apartment's own, else the server's setting,
  `""` for the system's).
  It reads in one transaction and limits nothing;
  GET /api/v1/me/stays answers from it
  (`Stay.LocalRange` and `Stay.Instants` give the dates, `""` and the zero time
  for an open end).
- A user's scope is not a capability:
  `units.read` and `units.control` are kept in a scoped user's set;
  the unit routes are unscoped until HeatSource's Block 9 moves them.

### Later: ownership per Cube

Roadmap 6 names owner arbitration per Cube.
That is a stage after (b): a column `cubes.control_owner` (`''`, `app`,
`thermostat`, `loxone`, as design.md section 4 defines them,
per Cube first and per room when the room model exists) and a check in the write
paths that refuses or forwards writes according to it,
added by its own migration, and the lease for Loxone with it.
Nothing in version 1 depends on it.

## 7. The commands and the store

The `cube` commands, `discover`, `server settings`, `legacy`,
`install` and `update` keep reading `.env` through `internal/env` and talk to
the Cube or to the proxy, as they do today; they do not open the store.
That is why `_ADDRESS`,
`_PROXY` and `_KEY` keep their meaning in the file on a box that runs the commands:
for the commands they are the configuration, for `serve` the seed.
`massimo server settings` says which is which.

The exceptions are `user` (section 6), `server backup` and `store` (stage (a):
`server backup <file>` for a consistent copy,
`store migrate` to apply migrations without starting the server,
`store info` for the version and the counts,
`store downgrade -to <N>` to take it back for an older binary, section 5,
"Migrations",
`store new-key` for a new key file in the place of a stolen one, section 6,
"A new key"), which open the store directly.
`server backups keygen`, `server backups inspect` and `server backups decrypt`
handle the keys and the files of the server's backups,
and open no store ("Server backups", below).
`server backup` without a file makes a server backup now (`-target <name>`,
`-label <text>`), `server backups` lists them,
`server backups push <id> <target>` and `server backups pull <id> <target>` copy one,
`server restore <file|id> -scope <list> -key <file>` restores one by scope:
these go through this box's running `serve`, its API with `MASSIMO_API_TOKEN`,
so that the job is the server's, and open the store otherwise.
`serve` publishes its API's address in the data directory, `serve.api`,
however `-listen` was given (a flag, the settings file, a systemd drop-in,
the Windows service's arguments), and removes it at its stop;
without one the commands ask the address of `MASSIMO_LISTEN` on this box
(`https` where `MASSIMO_TLS` is on).
The key goes only to a server whose `/healthz` names the node of the store
in the data directory; another that answers there gets none.
On the store, a command takes the jobs' lock `.serverbackup.lock`,
which serve's jobs take as well, and waits up to 30 seconds for another job.
They are the command line's first use of the API;
the `-server <url>` mode below would widen it.

A later mode `massimo -server <url> cube status` lets the commands use the server's
API with a key instead of the Cube protocol,
which gives them the server's names and hidden lists, the audit,
and the no-direct-fallback behaviour the handover asks for.
It is not part of the store stages.

### Server backups

A server backup holds the whole store and the files beside it,
encrypted for the owner's keys (`internal/serverbackup`).
It is one zip, stored without compression, of three files in this order:

| File | What it is |
|------|------------|
| `manifest.json` | plain: what the backup is, without a name of a Cube, a room or a user |
| `payload.age` | an [age](https://age-encryption.org/v1) file for the owner's recipients (`filippo.io/age`), of a deflated zip: `files.json`, `massimo.db`, `identity.key` (only with the start option `-key-in-backups`), `env` (the env file `serve` reads, where it has one) and `tls/<name>` (the TLS files) |
| `manifest.sig` | the Ed25519 signature of `manifest.json`'s bytes by the box's signing key (derived from `identity.key`), in base64 |

The manifest is found through the zip's central directory,
so a target lists its backups by ranged reads, without fetching a whole file,
and the payload's size and hash are checked without the key.

A backup is made in steps, and nothing of it is held whole in memory:
the log's lines the server has not yet written are written first,
so that the backup holds the line of a change it holds;
the snapshot (`VACUUM INTO`, as `server backup <file>` writes it)
goes to a temporary directory in the data directory;
the payload is encrypted into a temporary `payload.age` and hashed as it is written;
the snapshot is removed, the manifest signed,
and the archive written whole (`internal/safefile`), mode 0600.
When the backup ends, failing or not, its temporary files are gone,
and so is the file's name where it failed.
A crash leaves them:
the temporary directory, `.serverbackup-*` in the data directory,
holds the snapshot in plain until the next backup removes it,
once it is older than six hours;
the file's name, empty, and safefile's temporary file beside it
hold nothing of the store in plain.
It needs about twice the store free in the data directory
and the store's size where the file goes;
with less, it is refused with the numbers before anything is written.

The manifest's fields, format 1:

| Field | What it holds |
|-------|---------------|
| `format` | 1; a newer one is refused with "update first" |
| `kind` | `store-snapshot`, a snapshot of the whole store; a later export would be a kind of its own |
| `uuid` | the backup's, a UUIDv7, the same wherever a copy of it is |
| `created` | when it was made, UTC |
| `trigger` | `scheduled`, `manual`, `before-update` or `before-restore`; `uploaded` is a file that came in by upload, which keeps the trigger it was made with |
| `label` | the owner's text, at most 100 characters, without control characters or invisible formatting ones (a bidirectional override, a zero-width space), the zero-width joiner of emoji aside; left out where empty |
| `version` | Massimo's version of the server that made it |
| `schema` | the snapshot's `version` and `min_reader` |
| `node` | the box that made it: `public_key`, `node.key`'s public part in base64, and its `fingerprint` |
| `counts` | rows not removed: `users` (not an integration's), `integrations`, `cubes`, `rooms`, `audit`, `log` |
| `files` | what the payload holds beside the store and its keys: `env`, whether the env file, and `tls`, how many TLS files |
| `recipients` | for each recipient its `label`, `kind` (`pq`, `x25519` or `ssh-ed25519`) and `fingerprint` |
| `payload` | `size` and `sha256` (hex) of `payload.age`, the encrypted file |

A manifest whose text is not one Massimo writes is refused as no backup,
signed or not:
a label or a recipient's label with a control or an invisible formatting character,
another trigger, a uuid that is not one, a version that is not printable,
a fingerprint or a hash that is not one.

`files.json`, first in the payload, names each other file of it once,
with its `role` and its `source`, where it was on the box that made it,
so that a restore puts each back:

| Role | File |
|------|------|
| `store` | `massimo.db`, the snapshot |
| `identity-key` | `identity.key`, only in a backup made with `-key-in-backups` |
| `opaque-key`, `node-key` | `opaque.key`, `node.key`, in a backup made before the key file (read, never written) |
| `env` | `env`, the env file `serve` reads |
| `tls-cert`, `tls-key` | `tls/<name>`, the files `MASSIMO_TLS_CERT` and `MASSIMO_TLS_KEY` name; with `off` and `self-signed`, `box.pem` and `box.key`, only in a backup made with `-key-in-backups` |
| `acme-account`, `acme-cert`, `acme-key`, `acme-…` | `tls/<name>`, the files of `tls/acme/` |
| `handover` | `tls/handover.json`, the hand-over statements, in every backup of a box that has them; not counted among the TLS files |

Two TLS files of one name are `tls/<name>` and `tls/2-<name>`.
A name the payload holds is one of these,
checked for every system it may be opened on:
nothing outside the directory,
no Windows device name such as `CON` or `nul.txt`,
no trailing dot or space.

The signature says who made a backup:
this box, another box with its fingerprint, or bad.
It is checked with the public key the manifest names,
so it proves that nothing was changed since that box made it,
not that a box is to be trusted.
A bad signature, or a payload whose size or hash differs from the manifest's,
is refused before the payload is opened.
Opening reads the payload from the file once:
it is copied into the directory it is opened into while it is hashed,
and decrypted from that copy, so that what is opened is what was hashed,
whatever a target answers a second time.
Each file is written no longer than its size,
and sizes the free space cannot take are refused first.
A fingerprint is `SHA256:` and the unpadded base64 of a SHA-256:
of the node's 32-byte public key;
of an `ssh-ed25519` key's wire form, as `ssh-keygen -l` shows it;
of an age recipient's line.

The keys are of two kinds, which do not go into one file,
since a classic recipient beside a post-quantum one would open what that one keeps closed;
age itself refuses the mix, and a box's recipients are all of one kind:

- **Post-quantum**, `age1pq1…`, ML-KEM-768 with X25519, about 2000 characters:
  a copy taken today stays closed to a quantum computer later.
- **Classic**, X25519, `age1…`, 62 characters,
  and the owner's own `ssh-ed25519` line, which goes beside it.

The server keeps the recipients alone; the secret key stays with the owner,
and only it opens a backup.
On the command line:

- `massimo server backups keygen -kind pq|classic [-out <file>]` makes a key;
  the kind has no default.
  The secret key goes to the file, mode 0600, never over one that exists,
  or to standard output with a warning;
  the public key, the line the server takes, is printed.
  The file is as `age-keygen` writes it.
- `massimo server backups inspect <file>` prints the manifest,
  who signed it (this box being the one whose signing key,
  or one of its former keys, signed it),
  and whether the payload is the one the manifest names; it needs no key.
  Of a manifest whose signature does not verify it prints nothing.
- `massimo server backups decrypt <file> -key <file> -out <dir>` checks the signature and the hash,
  then writes the payload's files, `files.json` among them,
  into an empty or new directory, mode 0600.
  It prints who signed the backup, and warns where that was another box.
  The key is an age key file or an OpenSSH `ssh-ed25519` private key without a passphrase.

A backup opens without Massimo too, with `unzip` and age:

```sh
unzip -p backup.zip payload.age | age -d -i key.txt > payload.zip
unzip payload.zip -d restored
```

`age -d -i ~/.ssh/id_ed25519` opens one made for an `ssh-ed25519` line,
and asks for the key's passphrase where it has one.

#### The catalogue

The store keeps what is known of the backups (migration 0103, section 5;
`internal/store/serverbackups.go`), and `internal/serverbackup`'s `Catalogue`
runs the jobs on it, for `serve` and for `massimo store` alike:

- **The keys** a backup is encrypted for, each with its label,
  in plain in every manifest.
  Only the owner adds, names and removes one (docs/api-v1.md, "Server backups").
  A label changed goes into the backups made later;
  those made before keep the one they were made with.
  An `ssh-ed25519` line added without a label takes its comment as one,
  a fingerprint among its words left out (`serverbackup.CommentLabel`).
  A key the server made is pending until the owner types back the last six
  characters of its identity, which it showed once;
  the store keeps the recipient and a hash of those six, never the identity,
  and drops a pending key after an hour.
  Pending keys encrypt nothing.
- **The targets** the copies go to, each of a kind (`serverbackup.Kind`:
  its fields, the card's form, and how to make one; `local` first, WebDAV,
  Nextcloud, SFTP, SMB and S3 after), with its fields as JSON
  and its one secret field sealed with its `uuid` as the additional data,
  what it takes and its retention.
  A change that would send a target's secret elsewhere brings the secret again (v1.1,
  D26-A): else a user who may change targets, but never sees a secret,
  could send it to a server of their own.
  Each kind says which of its fields tell where it goes (`Field.Where`):
  of WebDAV and Nextcloud the scheme,
  host and port of the `url` or the `server`; of SMB the `host`,
  the `port` and the domain, given as `domain`,
  as `DOMAIN\user` or as `user@domain`,
  whose suffix a domain-joined host resolves and passes the sign-in on to.
  A new folder, user, share, name, retention or schedule keeps the secret;
  S3's secret key signs each request and is never sent (`Kind.SecretStays`),
  and SFTP's key is the server's own, so neither is ever asked for again.
  A target added is scanned: the backups it holds are added by their manifests,
  read with ranged reads and without the key,
  so that a new box sees them at once; a copy no longer there is `missing`.
  Where a backup finds no target at all, the local one is made:
  `backups/` in the data directory, every backup, the default retention.
  A local target holds a copy on the same disk as the store,
  which does not survive that disk.
- **The backups**, one row each, its `uuid` the manifest's,
  with the file's size and hash, the manifest as signed and its signature,
  and **their copies**, one per target that holds the file, under the same name
  (`massimo-<UTC time>-<uuid>.zip`).
  A copy is put by a temporary name and renamed, so that one broken off leaves
  nothing under the name.

#### The schedule

- One schedule makes each backup once (D11-A), daily at `serverbackup.time`,
  `03:30` by default, in the box's local time:
  after a change to summer time the night is 23 hours, after the change back 25,
  and a time the change skips is the hour after it.
- A run missed while the server was down is made five minutes after its start.
- Nothing is made while no key is set.
- Each target takes every backup, or the first of each day, week (Monday to
  Sunday) or month of which it holds none, in the box's time.
  A backup that no target takes, one made by hand on a daily target's day,
  goes to the local targets.

#### Retention

Each target keeps its copies by restic's forget policy (D12-A),
`{"last": N, "daily": D, "weekly": W, "monthly": M, "yearly": Y}`:
the N newest, and the newest of each of the last D days, W weeks, M months and
Y years that hold a copy; a copy any of them keeps is kept,
and the others are deleted, the files with their rows.
Beyond restic, a pinned backup is kept while it is pinned (one before an update
or a restore for 30 days, one pinned by hand until it is unpinned),
a copy pulled to local stays until it is deleted,
a target's newest copy is never pruned, and a policy of zeros keeps everything,
as restic refuses an empty one.
A new target keeps 7 days, 4 weeks and 6 months.
The prune runs after each copy to the target; a backup left without a copy goes
from the catalogue.
A copy the target refuses to delete for its lock (`ErrRetained`: an S3 bucket's
object lock, a key that may not delete) is kept, with a warning in the log,
and tried again at the next prune.

#### Retries and alerts

A backup is a `failed` row until its first copy is there, its error saying so,
so that a stop or a crash in the middle of its copies leaves a backup to retry,
never one made without a file;
the catalogue's writes after the backup is made outlive a request gone or a stop.
A scheduled backup that fails, before its file or with no copy there,
is kept as `failed`, and so is a copy of one that fails;
each is tried again after 5 minutes, 30 minutes and 2 hours,
the backup in its own row, with its `uuid` and its tries counted on,
a copy as the same file put again from a copy that is there.
After the third retry the failure is a warning in the log, `server_backup`,
an alert of the log until a later success on its target,
and, once, the notification `server_backup_failed`, on by default,
for the users who hold `backup.retry` and `notifications`;
then it waits for a retry by hand.
A backup made by hand, by a command, before an update or a restore,
is not retried by itself: its failure is its request's answer and a warning,
it is not kept where no copy of it is there,
and its failed copies wait for a retry by hand.
The next scheduled run replaces a scheduled backup that failed.
A run the schedule missed counts as missed while no scheduled backup since it
has a copy there.
One job runs at a time on a data directory, serve's and a command's alike:
each takes the lock `.serverbackup.lock` in it (flock, LockFileEx).
A holder of `backup.retry` retries at once what failed: as the schedule made it,
pruning no more than the schedule would, and revealing nothing,
the file being encrypted (D13-A).

#### WebDAV

A target of the kind `webdav` is a folder on a WebDAV server,
such as a Synology box or a storage box,
reached with the standard library alone (`internal/serverbackup/webdav.go`);
Nextcloud has a kind of its own on the same client (below):

| Field | What it holds |
|-------|---------------|
| `url` | the folder's whole URL, such as `https://cloud.example.com/remote.php/dav/files/anna/Backups/`: `https://` where the URL names no scheme, `http://` only where it says so, which the card warns of, since the password then travels in clear; without a user, a password, a query or a fragment in it; one that names no server or does not parse is refused as the target is added, with that example (`Kind.Valid`) |
| `user` | the user it signs in as, by basic authentication, without a colon |
| `password` | the secret, sealed; an app password where the server has them |

- A copy is put (`PUT`) to a hidden name beside its own,
  `.<name>.<random>.tmp`, and moved (`MOVE`, `Overwrite: F`) to its name,
  so that a put broken off leaves nothing under the name;
  its temporary file is deleted, or by a later put once it is a day old;
  a hidden file of a name not of that form stays, whoever made it.
  A name goes into the URL escaped, as one part of its path,
  and one that would name the folder itself or another is refused.
  A put asks `Expect: 100-continue`,
  so that a refusal, a quota spent among them, comes before the file is sent.
- A file of the name that is there already is not replaced:
  of the same size it is taken for the copy (a move whose answer was lost),
  of another the put fails and says so.
- A folder missing is made (`MKCOL`), its parents too.
- The backups are listed with `PROPFIND` at depth 1
  and read with ranged `GET`s of 4 MiB at least,
  so that reads that follow one another come from one request.
- The card's Test makes the folder where it is missing,
  puts a small file as a copy is put, reads it back and deletes it.
- A redirect is not followed, the password would go along:
  the error names where it points, to be put in the target.
- The client waits 30 s for a connection and for TLS,
  5 minutes for an answer once the request is sent,
  and gives a transfer up once no byte moved for 2 minutes.
- An error names the server, the request, the file and the HTTP status
  with what it means (`401`, `403`, `413`, `423`, `507`), never the password.

#### Nextcloud

A target of the kind `nextcloud` (AP ServerBackup v1.1, D25-A)
is a folder in a Nextcloud user's files,
reached by the WebDAV target's client,
as above (`internal/serverbackup/nextcloud.go`);
ownCloud serves its files at the same path, and is reached the same way:

| Field | What it holds |
|-------|---------------|
| `server` | the address Nextcloud opens at, such as `https://cloud.example.com`, with the path it is served under where it has one (`https://example.com/nextcloud`): `https://` where it names no scheme, `http://` only where it says so, warned of as WebDAV's `url` is; without a user, a query, a fragment or `remote.php` in it, its path without a `.`, a `..` or an empty part (`//`) |
| `user` | the user, as in the WebDAV address of the user's Files settings, not `.` or `..`, without `/`, `\` or `:` |
| `folder` | a folder in the user's files, `Massimo` by default, its parts separated by `/`, without `.` or `..`; made where it is missing |
| `password` | the secret, sealed: an app password, made in Nextcloud under Settings → Security |

- The folder's URL is `<server>/remote.php/dav/files/<user>/<folder>/`,
  the user and each part of the folder escaped as one part of the path
  (`serverbackup.NextcloudURL`).
- A server, a user or a folder that makes no URL is refused as the target is added,
  with what is wanted (`Kind.Valid`).
- Everything else is WebDAV's:
  the copies, the listing, the reads, Test, the timeouts and the errors.

#### The SFTP target

The kind `sftp` (D8-A) reaches a directory on a host that speaks SSH,
in-process, with `golang.org/x/crypto/ssh` and `github.com/pkg/sftp`
(`internal/serverbackup/sftp.go`);
NAS boxes and storage boxes speak it, and OpenSSH's `scp` runs over it.

| Field | What it holds |
|-------|---------------|
| `host` | the host's name or address |
| `port` | 22 by default |
| `user` | the user it logs in as |
| `path` | the directory, relative to the user's login directory where not absolute, that directory where empty; made where missing |
| `host_key` | the host's key, confirmed: its fingerprint, `SHA256:…`, or its public key line |

- **Its key**, an Ed25519 pair of its own,
  is made by the server when the target is added (`Kind.MakeSecret`):
  the private part, in OpenSSH's form, is the target's secret,
  sealed as the others are and never answered;
  the public line, `ssh-ed25519 AAAA… massimo-server-backup`,
  is the target's `public_key`,
  for the user's `~/.ssh/authorized_keys` on the host.
  Nobody enters the secret: `"secret": ""` makes a new pair,
  also for a target whose key no longer opens (`secret_lost`).
- **A host whose key is not confirmed** is offered nothing,
  and nothing is written:
  the connection stops at the host's key (`serverbackup.HostKeyError`),
  and the add's scan and the target's test answer its fingerprint.
  The owner compares it with the host's own,
  `ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub` on the host,
  and confirms it as `host_key`.
  A key that changed is refused with both fingerprints, every time,
  until the owner confirms the new one.
  Ed25519 is asked for first, then ECDSA, then RSA signed with SHA-2;
  a key line in `host_key` asks for its own kind alone.
- **A copy** goes to a hidden temporary name beside its own,
  `.<name>.<random>.part`, mode 0600 where the host takes it, and is renamed:
  in one step by `posix-rename@openssh.com` where the host offers it,
  else by removing the name first, which SFTP's own rename does not replace.
  A copy broken off leaves nothing under its name;
  a temporary file a broken line left is removed by the next copy after a day,
  and the hidden files of other programs stay.
  A copy is read by ranges, so a scan reads the manifests alone.
- **Each job** opens a connection of its own, with timeouts:
  30 seconds to connect, 45 up to the SFTP session,
  and 2 minutes without a byte from the host,
  which a keepalive every 30 seconds keeps from striking a connection merely idle.
  An error names `user@host:port` and what refused:
  the host's key, the target's key with where its line goes,
  or the host's SFTP status.

#### The SMB target

An SMB target, of kind `smb`, is a folder of a share on a NAS,
a Windows computer or Samba (`internal/serverbackup/smb.go`).
It is reached in-process over SMB 2 and 3,
with `github.com/cloudsoda/go-smb2`, the same on every platform:
no share is mounted on the box,
so Windows' service account needs no rights on one.

| Field | What it holds |
|-------|---------------|
| `host` | the server's name or address, without `smb://` or `\\` |
| `port` | 445 by default |
| `share` | the share's name, without `/` or `\` |
| `path` | a folder in the share, its parts separated by `/` or `\`, the share's root where empty; made where it is missing |
| `user` | the user it signs in as; `DOMAIN\user`, with no `domain` given, is taken as both |
| `password` | the user's password, the target's secret |
| `domain` | the domain or workgroup, where the server asks for one |

- It signs in by NTLM with the user and the password,
  and signs every message,
  which also refuses a server that would take a wrong password for its guest.
- It offers SMB 3.1.1 with AES-GCM and AES-CCM,
  and encrypts where the server asks for it:
  Samba's `server smb encrypt = required`,
  Windows' `Set-SmbShare -EncryptData $true`.
  It cannot ask for encryption where a server only offers it:
  go-smb2 encrypts where the server asks, for the session or the share,
  and has no setting by which a client asks for it,
  so a share that does not ask is reached signed, not encrypted.
  A copy is encrypted by age in any case;
  the share's encryption hides the names and the listing on the network too.
- Each call connects, signs in, mounts the share and logs off again;
  a copy opened for ranged reads keeps its connection until it is closed.
  Each request to the server has a minute,
  the connection with its sign-in among them:
  one that takes longer ends the connection, and its error says so.
- A copy is written to a hidden temporary name beside its own,
  `.<name>.<random>.part`, in writes of 1 MiB,
  then flushed, closed and renamed over the name,
  so that a copy broken off leaves nothing under the name;
  the temporary file is removed where the put fails,
  and one a crash left by the next put,
  once the server's clock says it is a day old.
- The card's Test makes the folder where it is missing,
  and writes, reads back and deletes a small file in it:
  a target that cannot delete cannot prune.
- An error names the target as `//host/share/path` and what the server answered,
  "The attempted logon is invalid" for a refused password,
  "{Network Name Not Found}" for a share that is not there;
  it never holds the password.
- `make target-test` tests it against Samba with signing and encryption required
  (`tools/target-test/README.md`).

#### The S3 target

The kind `s3` keeps the copies in a bucket of an S3-compatible store (D10-A):
AWS, MinIO, Backblaze B2, Wasabi, Cloudflare R2 and Hetzner among them.
It speaks five calls of the S3 API, signed with AWS Signature Version 4,
all with Go's standard library:
`PUT`, `GET` with a range, `HEAD`, `DELETE` and `ListObjectsV2`.

| Field | What it holds |
|-------|---------------|
| `endpoint` | the store's URL without a path, such as `https://s3.eu-central-1.amazonaws.com`; `https` where it names no scheme, `http` only where it says so |
| `region` | the bucket's region, `us-east-1` by default; R2 takes `auto` |
| `bucket` | the bucket, made with the store's own tools |
| `prefix` | a folder in the bucket, empty for its top; the backups go directly under it, and keys below it are left alone |
| `path_style` | the bucket reached by path, `https://host/bucket/…`, not by virtual host, `https://bucket.host/…`; MinIO needs it, and so do an endpoint given by its address and a bucket with dots over `https` |
| `access_key` | the key's id |
| `secret_key` | the key's secret, the kind's secret field, sealed by the store |

- A copy is put in one `PUT`, under its final name:
  S3 has no rename and needs none, since a `PUT` is atomic,
  and one broken off or refused leaves nothing.
  One `PUT` takes at most 5 GiB, so a larger backup is refused with its size.
  The body is sent unsigned (`UNSIGNED-PAYLOAD`),
  with its `Content-MD5`, read once ahead from the file on the box
  (or from the copy on another target a push reads, which is read twice),
  since a bucket with object lock takes no `PUT` without it,
  AWS's rule, and the store checks the body by it;
  TLS carries it, and the check reads the copy back with its hash.
- A copy is read by ranges, each a `GET` with `Range`,
  and with `If-Match` on the version `HEAD` found,
  so that an object replaced while it is read is refused.
  A read that follows the one before fetches twice as much ahead, up to 8 MiB,
  so that a copy read whole costs a few requests.
- The list goes page by page, with its continuation token,
  and holds the names a backup may have, directly under the prefix.
- The card's test lists the bucket,
  then writes, reads back and deletes a probe, `.massimo-check-<random>`.
- The key needs `s3:ListBucket` on the bucket,
  and `s3:PutObject`, `s3:GetObject` and `s3:DeleteObject` under the prefix.
- A request that moves no byte for two minutes is broken off,
  and so is an answer whose header takes as long; a redirect is not followed.
  An error says the store's status, its code and its message,
  and the bucket's region where the store names another.
- **Object lock.**
  A bucket with object lock is versioned,
  and there a `DELETE` succeeds by hiding the object behind a delete marker:
  the copy goes from the catalogue,
  while the locked version stays in the bucket until its lock ends,
  out of the key's reach, and the store's own tools bring it back.
  A `DELETE` the store refuses keeps the copy (`ErrRetained`):
  `AccessDenied`, a key that may not delete,
  or an answer that speaks of a lock, a retention or WORM,
  such as MinIO's for a locked version.
  The prune warns, `server backups: a copy the target keeps`, and goes on;
  a copy deleted by hand stays, the request answering `409` with why.
- `TestS3Live` runs the target against a real store,
  where `MASSIMO_TARGET_TEST_S3_ENDPOINT`, `_BUCKET`, `_REGION`, `_KEY`
  and `_SECRET` are set, as `make target-test` sets them for its MinIO,
  and against a bucket with object lock and a default retention too,
  `_LOCK_BUCKET`.

#### Restore by scope

The owner restores chosen scopes of a backup (D6-A, D7-A;
`internal/serverbackup`, `Catalogue.Restore`; docs/api-v1.md, "Server backups").
Each table of the store belongs to scopes by its rows,
in one list beside the store's queries (`internal/store/restore.go`,
`scopeTables`), and a test fails on a table that is in none:
a table added later is placed there, or a restore would leave it out.

| Scope | Rows | File |
|-------|------|------|
| `settings` | the settings but `node.id`, `tenant.id`, `auth.way_in`, `push.vapid_retired`, `push.renewals` and `log.settled`, the targets of the server's backups with their sealed secrets, their keys (on a running box only those it holds now) | – |
| `users` | the users that are not an integration's, `user_bounds`, `user_factors`, `recovery_codes`, `setup_codes`, `roles`, `role_capabilities`, `role_labels`, `capabilities_disabled`, `capabilities_second_factor`, `auth_providers`, the providers' identities, the users' API keys, preferences and push subscriptions on a key | `identity.key` (and `opaque.key`), see "The key file" |
| `integrations` | the integrations, their users, identities, keys and preferences | – |
| `units` | `units` and `unit_labels`: the units the integrations provide, with their descriptions, states and the owner's labels; a unit is taken by its uuid, and needs its integration, restored with it or here already | – |
| `cubes`, `cube:<serial>` | each Cube by its serial, with its rooms and their devices and their labels (`room_labels`, `device_labels`), Cube backups and their files, and its commands | – |
| `apartments` | `apartments`, `apartment_labels`, `apartment_rooms`, `apartment_units` and `apartment_users` (the stays, with their dates): a restore carries the dates; it leaves the rooms, the units and the users it names, so a restore of `cubes`, `units` or `users` leaves the memberships, and one whose target is gone is shown as lost (the units of a backup restored without `units` are lost unless the box has them); `users.scoped` is the users' scope's and never lowered by a restore of either ("The scope of a user", section 6) | – |
| `history` | `audit`, `log` (with its `room_id`, `device_id` and `unit_id`, set to NULL where the rooms, devices or units are gone), the commands of no Cube, the units' among them (with their `unit_id`, likewise); `log.settled` is deleted | – |
| the identity, ticked | `node.id`, `tenant.id` | – (the key file travels with `users` alone) |
| never | `push.vapid_retired`, `push.renewals`, `log.settled`, the sessions and the push subscriptions on one, `auth_failures`, `backup_pending`, `config_runs`, `config_run_values`, `config_run_restores` and `config_run_steps`, `schema_version`, `server_backups` and `server_backup_copies`, the live catalogue; `auth.way_in`, which a restore sets and never clears | – |

##### A backup older than an invalidation

Where every password or API key was removed for everybody
(docs/server.md, "Invalidating for all"),
a restore does not bring them back
(AP IncidentTools v1.0, D14-A; `internal/store/restore_invalidated.go`).
A backup is of after a step only where its own store holds
the very time this store holds in `auth.invalidated_at`,
or `auth.keys_invalidated_at` for the keys:
no restore replaces these settings,
so only a store that went through the step,
or was restored from one that had, holds it.
A backup with an earlier time, another box's, none, or one that does not read
is older; no clock of the backup's is asked.
A store that holds no such time restores as ever.

- **Older than the passwords' step**
  (users and sign-in, and the integrations):
  no password of the backup comes back.
  A user who is live here when the restore begins,
  the same by its uuid, keeps the password it has here,
  set since the step or empty;
  a user only the backup has, or one removed here, comes without one.
  An OPAQUE password is bound to the login name and to the key file:
  a user whose name the restore changes,
  or every such user where it takes another key,
  comes without a password too.
  Who had a password, in the backup or here, and comes without one
  has it recorded as removed (`users.factor_begun`).
  As after every restore, no one-time code works, a live one included.
  Second factors, recovery codes, linked accounts and preferences come back
  as the backup holds them.
  A user without a linked provider and without a password gets in by a
  one-time code (`massimo user passwd <name> -code`, or a manager's from the
  page); an owner in that state needs the command line on the box.
  The server stays one that has had a way in (`auth.way_in`),
  so that no first password is set unasked.
- **Older than the keys' step:**
  no API key is taken from the backup, a user's or an integration's,
  but one that is live here now, the settings file's among them,
  and the integrations' open requests are closed.
  A key made since the step that the backup lacks is removed,
  as by any restore.
  An audit or log row that names a key left out keeps no key,
  and the plan counts it among the references let go (`report.cleared`).

The plan and the answer say so (`report.invalidated`),
and so do the page's confirmation and `massimo server restore`,
through the server or on the store.
A restricted restore (below) brings no credential anyway.

- **Older than "confirm the addresses again"**
  (users and sign-in; the time `auth.addresses_invalidated_at`):
  each verified address of the backup comes back as one to be confirmed
  ("Confirm the addresses again"), before the restore decides what mail stays,
  and becomes the address before as at the step,
  and its count of unverified mails starts anew as there.

**A store that holds no such time**, a new box's among them,
takes the backup's where the backup has one,
so that it tells a backup of before the step from then on.
A restricted restore gives none.
A time the store holds is never replaced.
A new box started from a backup made before a step knows nothing of it:
it restores that backup in full,
and so does a box's files put back by hand (`massimo server backups decrypt`).

A restore of `apartments` replaces which units each apartment holds:
one from a backup made before migration 0503,
whose store holds none once brought to this schema,
takes every assignment away.

The units' commands and log rows are the history's, as those of no Cube are.
A restore of `integrations` alone may remove an integration that has units:
its row then stays, marked removed, since the units name it,
and its units stay in the table, left out of every list and read;
the restore repairs nothing.
A unit reads as available only while its integration is active,
whatever its row says, since a restore can bring back one that says so.
Restore `units` with `integrations` to have the backup's units instead.

##### Waiting security notices

`mail_outbox` belongs to no scope's replacement: the live queue stays as it is.
A restore of the users cancels every waiting request to a manager
(class 3; AP Mail v1.0, Block 8), which was judged against the accounts
it replaces; `users.factor_asked_at` comes from the backup with its user,
while `users.password_mail_from` is judged anew
(`internal/store/restore_mailwait.go`):
each account against the live one of its uuid before the restore replaces it,
with the same stored password and no new role owner keeping the later
of the two waits, every other one with a password or the role owner
waiting from the restore.
None starts where the command restores into the store itself
(`RestoreSelection.OnBox`), or where the server, read before anything
is replaced, never had a way in:
every account then keeps the later of the two waits.
Every time the restore brought is written as the store writes one;
one that cannot be read, or lies more than 24 hours after the restore,
becomes 24 hours from the restore.
A restore that leaves a way in latches `auth.way_in`,
whether or not the backup had the latch
(docs/api-v1.md, "Mail", "The wait").
A restore of `users` adds the backup's security notices that still wait
(the owner's decision D27-C of AP Mail; `internal/store/restore_notices.go`),
and asks nothing.
A row of the backup is brought over where all of this holds:

- it is of the class of security notices and of a kind the server writes
  as one, waits (`queued` or `sending`), carries no link (no expiry),
  was made less than 72 hours ago, the longest a mail waits,
  is no larger than a notice is,
  and holds the line every notice ends with, in one of the six languages;
- the restore brings its user, who is not removed after it
  (a disabled user's notices come over);
- that user holds the recipient's address after the restore
  (the confirmed one or the old one of the last seven days);
- the live table has no row of its `uuid`, or a cancelled one,
  which is queued again;
  a notice sent, failed or still waiting is not queued a second time;
- the limits of a notice have room, every row that waits counting,
  however old: those that wait (not asked of a kind that tells of a takeover),
  the recipient's of a day,
  and the kind's of a day for one user and recipient.

One restore brings at most 100.

Beside those, the server tells each user a restore of `users` brought,
at the address it then holds, that the users come from a backup of its time
(`notice_restored`, at most 200 users a restore, not from a restricted backup
nor in a plan; queued by the server after the restore, sealed with the
restore's key as any mail queued then).
It keeps its `uuid`, Message-ID and age, is due at once,
is given up 24 hours later, and its body is sealed again with the key
the box has after the restore.
A notice whose body does not open with the backup's key is left;
the log says how many were queued and how many left.
The server's limits of an hour and a day hold for it as for any other mail.
A restricted restore brings none: its backup is not trusted.
With the security notices switched off, as the settings are after the restore,
none is brought over either, and the line counts them as left.

##### Mail off by a restore

A restore of `users`, and one of `settings` that brings another mail server
(host, port, mode, user or CA certificate), another sender or reply address,
mail switched off where it was on, or another switch of the security
notices (`internal/store/mail_off.go`), writes in its own
transaction, whether or not mail is set up:

- the switch of `mail` off, where it is set up;
- the setting `mail.off_by_restore`,
  `{"off": true, "since": …, "lifted": …, "logged": …}`.
  It is the box's own, restored by no restore, so that restored settings
  with mail on neither switch it on nor lift it,
  and it survives restarts, a key taken by the restore included
  (the outbox is then held until the restart, and off by the restore after it);
- after a restore of `users`, the waiting mails that carry a link cancelled:
  the restore removed the links.

Ending the hold asks the password itself,
so an owner whose password or role a restore through the server changed
ends it only after the wait (docs/api-v1.md, "Mail", "The wait").
No command on the box ends it:
`massimo server mail off` works at once and keeps mail off.
The card and the restore's notice say so;
the notice waits with the other mails while the hold stands.

The restore also cancels every waiting mail to an address at which its
restored user gets no security notices.

While `off` is true nothing is sent, no waiting mail is given up by its age,
and no release mail is made.
Switching mail on or dismissing the warning sets `off` false and `lifted`,
and gives every waiting mail 24 hours from then;
the 72 hours of a mail run from `lifted` where that is later than its making.
The server writes the `mail` warning of state `restored` once (`logged`),
when mail is set up, at its next start where the restore ran without one.

A restore that gives the store another key holds the outbox
until the server's restart, and a `mail` warning says that it is paused:
nothing is sent, and nothing given up for a body that does not open,
while the running server still holds the key of before.
A mail queued in that time is sealed with the restore's key,
so that the next start sends it;
a row past its expiry or 72 hours old goes although the outbox is held,
but no security notice, and none while mail is off by the restore.
Until that restart, the server refuses any further restore and its plan
(`server_restore_key_waits`, 409):
it would seal with the key of before.

##### A backup from before the box's key

A backup that names this box, by its node id or by one of the fingerprints of
its keys, and is not signed with the box's current key
is restored restricted (the owner's decisions of 2026-12-16, D47-B, D49-A, D50-A;
`internal/serverbackup/restricted.go`, `internal/store/restore_accounts.go`):
whoever had a key the box had before, or any key of their own, can have made it.
The one exception is a backup signed with a former key on a box that never ran
`new-key`, whose key changed by a restore: it restores as before.
Of a restricted backup nothing that lets someone in is restored:

- **Users and sign-in** only add what is missing;
  what the store holds stays exactly as it is.
  Accounts come with their names and roles,
  without a password record, second factor, recovery code, one-time code,
  identity, API key or session,
  and a role of theirs that is missing comes without capabilities.
  An account keeps the flags `bound_by_maker` and `scoped` of the backup but
  not its maker (`invited_by` is cleared,
  as it is for a row without credentials), so a bound one has the empty set,
  with a Warn, until a holder of `users` who is unscoped clears the flag.
  Who had a password, in the backup or in the row removed here
  that the account takes, has it recorded as removed (`users.factor_begun`),
  as has who had it recorded in that row or in the backup.
  A missing role whose uuid a role here has, under another role key,
  refuses the restore of users and sign-in:
  no role keeps its uuid and changes its key, so the backup was altered.
  Sign-in providers that are missing come disabled, without their client secret,
  creating no accounts.
- **Integrations** that are missing come disabled, without keys,
  without a maximum, links to accounts or request code.
- **Settings** change only how long things are kept and when the backups are made
  (`restrictedSettings`); no other setting, no target and no backup key.
- **Cubes** and **history** are replaced as by any restore.
- The **units** are not taken, asked for or not: the box's own stay
  as they are, and each integration sends its units again.
  A restore of the units alone is refused:
  no backup is taken and nothing restarts.
  A unit sent again where the box had none has a new id.
  So on a new box the apartments' restored units stay lost:
  each has to be taken out and the new one put in.
  A restored command or log row whose unit is not on the box names none.
  An integration the restore adds, or brings back from a removed row,
  has `units_to_integrations` off.
- The env file, the TLS files, the identity, the key file
  and the backup's hand-over statements are not taken.

Users and sign-in, and the integrations, need a confirmation:
the plan lists (`accounts_only`) every account with the role it gets here,
as this box has it and never as the backup calls it,
a role that comes with it marked as new and without any right,
every provider with its issuer, client id, scopes, e-mail domains,
groups claim and allowed groups,
and every integration with its address, installation, version and users.
The restore goes only with that list's hash,
which is over every value that users, sign-in and integrations would write
(not over the settings, the Cubes or the history),
and is checked again on what is written:
another backup in the place of the one listed is refused.
On the command line it needs `-force` and the words `restore accounts`,
typed at a terminal: a pipe or a file gives no confirmation.
A server without a user takes no accounts from such a backup,
since none would have a password:
it would ask for a sign-in that nobody has.

A backup of a box that does not name this one, a new box's source among them,
restores in full.
So does, on a box set up anew, a backup from before the old box's new key:
the new box does not know that the key was replaced.

A restore undoes no revocation:
an API key revoked or rotated since the backup stays revoked
(its hash is revoked again after the scope is replaced),
so a user deleted since and brought back comes back without the API keys
the delete revoked.
On a running box, `settings` takes from the backup only the server backup keys
whose fingerprint the store holds now, and keeps those added since:
a key deleted since stays deleted.
A new box (one started from a backup) holds no key and takes the backup's.

A restore of users and sign-in judges the second factor of each user
who is there before it and in the backup under the same uuid,
and not removed in the backup:

- The same factor on both:
  the higher last step of an app's code and the box's count of wrong codes stay.
  Of one set of recovery codes, a code spent on either side is spent.
  Of two sets nobody can say which is the newer, so every code is spent.
- Wherever every recovery code is spent so, or by the last rule below,
  the count of wrong codes starts at none,
  so that the app's codes go on working, a factor closed to them too.
- A reset's one-time code, on either side,
  made after the other side's factor: the reset stands, with that code.
- Two different factors: the newer one stays.
  A factor on the box that the backup lacks stays, with its codes,
  also where the backup's user was made key only.
- No factor on the box, one in the backup: the backup's comes back.
  Its recovery codes are spent where the box had a factor or a one-time code
  for the user at some time, or had removed the user,
  so the password alone is never left where the backup had a factor.

A code kept from the box never stands in the place of a password
that the user then has;
it does where there is none and the backup's code did.
Whether a sign-in through a provider asks a factor that both have
is as the backup has it.
Any other user's factor comes back as the backup has it,
and a user removed in the backup has none.
The report counts the rows the restore takes, not those the box keeps.

What this leaves open:

- After a restore over renewed recovery codes, on either side,
  the user has none left and makes new ones;
  one who has also lost the phone needs a reset.
- A reset whose new factor was turned off again leaves no mark:
  the backup's older factor comes back, its recovery codes spent;
  where that happened in the backup and the box is behind,
  the box's older factor stays, its codes good.
- "Newer" and "after" compare times: a clock that went back misleads them.
- A user who turned the factor off since the backup
  and deleted the app's entry gets the factor back with every code spent,
  and needs a reset; for an only owner that is
  `massimo user totp <name> off` on the box.

The env file and the TLS files are restored only where ticked, each on its own,
since a new box's paths can differ:
the env file goes where this server reads its own,
the TLS files where it keeps its own (files mode's,
else the server certificate's, `tls/box.pem` and `tls/box.key`,
and the ACME directory).
A box with no public certificate restored from a backup without its certificate's key
issues a new certificate at its next start.
Each file replaced stays beside as `<name>.before-restore`,
but for `tls/box.key`:
the server certificate's key is none of the box's key files,
and a copy would be a key the box's CA vouches for.
The hand-over statements come without a tick
("The box's certificate authority").
A place this server cannot write refuses the restore, and the plan says so,
of the env file and of the TLS files whether they are asked for or not:
under the systemd unit's protection (`ProtectSystem=strict`) only the data
directory and the log's are writable to `serve`, so `/etc/massimo/env` and
`/etc/massimo/cert.pem` are put in place by hand, from `massimo server backups decrypt`.

A restore, in this order:

1. The backup is opened with the owner's key,
   which the request carries and nothing writes,
   into a temporary directory in the data directory (`.serverbackup-restore-*`,
   removed at its end, or by the next backup after a crash).
   A backup whose store is of a newer schema than this one's is refused first:
   update first.
   One of an older schema is migrated there, on its copy alone.
2. It is planned: run in a transaction and rolled back.
   A refusal takes no backup.
   Users and sign-in, or the identity,
   are refused where the server cannot restart itself,
   since it keeps their keys in memory.
3. Every file is written beside its place, with a copy of the file it replaces,
   so that nothing but renames is left once the store is restored;
   one that cannot be written refuses the restore here.
4. A local backup is taken, pinned for 30 days (`before-restore`).
   What the server writes from then until the store's commit, a few seconds,
   is in neither: the answer names both times (`before_backup_time`,
   `restored_at`).
5. The scopes are replaced whole, in one transaction:
   - A row of the backup takes the id of the live row of its uuid,
     or of its natural key (a role's key, a Cube's serial, a target's name,
     a key's fingerprint), or a new one;
     its references follow through a map of the backup's ids to this store's,
     read from the schema (`PRAGMA foreign_key_list`),
     so that a later table's are followed without new code.
     A reference to a row of another scope maps to the live row of its uuid.
   - A reference to a row of another scope that this store lacks refuses the restore
     with the list of what is missing (a user by name, a Cube by serial, …).
     One the schema lets go (`ON DELETE SET NULL`) is cleared,
     and so is one to a session, which never comes back.
     So a restore of the history without the Cubes keeps a line's room
     where the store has the room still, and leaves the line without one
     where it does not (`log.room_id`).
     A restore of the Cubes without the history leaves a line without its room
     where the backup does not hold that room's row,
     and a line that waited for the writer meanwhile is written without it.
   - A live row the backup lacks is removed.
     Where a row outside the scopes still names it, by a reference the schema
     does not let go, and its table keeps removed rows (`deleted_at`),
     it stays, marked removed:
     a user who left since the backup stays in the audit's rows.
     What the schema removes with it (`ON DELETE CASCADE`) goes,
     the sessions of a user removed among them.
     A target that holds a copy of a pinned backup stays whatever the backup says,
     so that the backup taken first keeps its copy and undoes the restore by its id.
   - Whatever the scopes, every session's handover token is emptied
     (section 6, "A session taken to the home address"),
     since the restore may bring other passwords.
   - With users and sign-in or the integrations,
     a push subscription made through an integration whose identity no longer acts
     for its user once the scopes are replaced goes,
     counted with the rows removed (section 5, `push_subscriptions`):
     the backup may hold one whose link has ended since,
     and the identities it brings back may end a link.
   - The audit's and the log's rows take ids above those this store gave,
     as new rows would, so that the newest line a user saw (`log.seen`)
     or hid (`signins.hidden`) hides nothing that comes after.
     The ids the log's rows name move with them (AP AlertsStored v1.3, Block 1):
     the line that settled a warning (`settled_by_id`),
     and the alert a person's `settled` line names in its summary.
     The setting `log.settled` is deleted in the same transaction,
     so that the backfill runs over the restored rows,
     which a backup from before migration 0303 brings without their state:
     after a restore by the server at once, else at its next start.
   - Users and sign-in that would leave no owner, where there was one,
     is refused.
   - The sealed secrets of the rows taken are opened with the backup's
     key file and sealed with this store's.
     With users and sign-in, the key file travels too, since a password of
     version 2 opens with it alone: every sealed secret, the live ones too,
     is then sealed with the backup's (D7-A).
     Where it comes from is the next section.
6. The files are renamed into place: `identity.key` (and `opaque.key`, its
   copy for a rollback) with users and sign-in,
   the env file and the TLS files where ticked.
7. The server restarts, as `POST /api/v1/restart` does:
   it keeps its keys and its node in memory.
   It restarts also where a file failed after the store's commit,
   which the answer then names.
   Where no restart follows a restore of TLS files,
   because the server cannot restart itself or the restart did not start,
   it checks its own certificate before it answers:
   a restored one that the box's CA did not sign,
   another box's, is made again, so that the next handshake shows its own,
   and one of this CA stays as restored.
   Not where the restore took users and sign-in or the identity,
   since the server holds the old CA key until it is restarted.

"Take the backup's identity" takes `node.id` and `tenant.id` only;
the box's keys change with users and sign-in alone.
The plan says whether the box that made the backup still answers on the network,
since two boxes of one identity clash.
A Cube restored is the store's rows alone:
writing its configuration onto the Cube stays the Cube restore
(`POST /api/v1/cubes/{sn}/restore`), with its radio cost,
which the restore's answer offers for each Cube with the newest of its Cube backups.
"Check with the key" opens a backup into a temporary directory the same way
and runs `PRAGMA integrity_check` on its store, changing nothing:
a backup nobody has opened is a hope, not a backup.

On the command line, `massimo server restore <file|id> -scope <list> -key <file>`,
with `-identity`, `-env`, `-tls` and `-plan`,
goes through a running `serve` (its API with `MASSIMO_API_TOKEN`,
a file uploaded first), so that the restore is that server's,
and acts on the store otherwise: under the jobs' lock,
with the store held alone,
which a `serve` that has it open refuses (`store.ErrInUse`);
`-plan` prints what it would do and changes nothing,
a file uploaded for it removed again where the server did not hold it.
The restore on the store itself, and no other, starts no wait
for the sensitive mail settings
(`RestoreOptions.OnBox`, docs/api-v1.md, "Mail", "The wait").

A new box starts from a backup in its first owner's window (AP ServerBackup,
Block 11; docs/api-v1.md, "A new box from a backup"): every scope,
no backup taken first, since the box has nothing to keep and no key yet,
and the restore refused, counted in the restore's own transaction,
where the store has a regular user (`RestoreSelection.NoUsers`),
so that a first owner another request made meanwhile is never restored over;
where it holds a configured Cube, a room or an integration (`NoData`,
`Store.NewBoxHolds`), which a restore without a backup first would lose; and,
with users and sign-in,
where the backup leaves no enabled regular owner (`NoUsers`,
`ErrRestoreNoOwner`): the box would stay open,
to be restored and restarted again, or have nobody to sign in as its owner.
The backup handed waits in `.serverbackup-newbox-*` in the data directory,
encrypted as it came, for at most an hour,
and goes with the first owner made and at the server's next start.
`massimo server restore` on a new box, a store without a regular user, a key,
a configured Cube, a room or an integration,
takes no backup first either and says so on standard error:
on the store with `NoUsers` and `NoData` too, any scopes;
through the box's open `serve` by these routes,
a file and every scope (`-scope all`).
Elsewhere it takes the backup first as before.

#### Before an update

Every update the server starts, by hand, at night or as Install now,
first takes a backup, trigger `before-update`,
to the local targets alone and pinned for 30 days,
as the server and under whoever holds `update`, with no backup capability;
its `uuid` goes into the update's history (`update.history`) and its log line.
A request is answered at once, the update being started while the backup runs,
on a context of its own that a client giving up does not end,
within 30 minutes, the wait for another backup job included.
Without a key the update goes on, and says so.
A backup that fails stops the update, which says why,
and leaves no row, as no backup by hand does;
Update without a backup goes on without one,
`no_backup`, an audit row of its own.
A new backup before an update takes the pin of an earlier one no update used,
so that tries in a row, or the route's calls, keep one pinned.
`massimo update` by hand has this box's running `serve` take it
(`POST /api/v1/update/backup`), found and proved by its node
as the server backups' commands find it,
with the key, the address and the TLS of the environment,
and where nobody names a data directory or a settings file, as for root,
of the service's settings file for what the environment leaves unset.
Where no `serve` takes it, none answering or the key refused,
the store's keys decide, read without writing:
without a key the update goes on, with a line;
with one the backup is made on the store, under the jobs' lock,
carrying the service's settings file and TLS files,
but never by root on a store that is another user's:
it stops instead, and `-no-backup` installs without one.
The update helper takes none: the server that wrote its request took it.

## 8. Migration of an installed box

The Pi runs `massimo serve` as a systemd service with `/etc/massimo/env`,
`WorkingDirectory=/var/lib/massimo` and `StateDirectory=massimo`,
and takes updates through the helper.

First start after the update to a release with stage (a):

1. `serve` reads `/etc/massimo/env` as before.
2. There is no `massimo.db` in the data directory (the working directory,
   `/var/lib/massimo`, until the unit passes `-data`; the same directory).
   The store creates the file with mode 0600,
   applies `0001_initial.sql` and writes `schema_version` 1.
3. Seeding (section 4): every Cube with lines in the file gets a row;
   the log says `store created` with the path,
   `schema migrated` with the version,
   and `cube added from the settings file` per Cube.
4. With stage (b): the owner and its API key from `MASSIMO_API_TOKEN`,
   logged as `owner created from MASSIMO_API_TOKEN`.
5. The Cubes connect as before,
   the proxies listen on the addresses from the rows, which are the file's.
   `/healthz` reports the new version, the helper's health check passes,
   the update is done.

The user does nothing.
The file keeps its lines; they are now seeds and fallbacks (section 4),
and the next `massimo install` writes a template whose comments say so.
The UI shows the Cubes under Settings → Cubes with source "settings file",
and from there on edits go to the store.

Rollback (`massimo update -rollback`,
or the helper after a failed health check):
the previous binary from `/usr/local/bin/massimo.prev` starts,
reads the file as it always did and ignores `massimo.db`, which stays in place.
Edits made in the UI meanwhile are not in the file,
so the rolled-back server serves the file's values;
the log says nothing about it because that binary knows no store.
The next update finds the database, opens it (section 5, migrations:
a later version opens an earlier file;
an earlier binary with store support opens a later additive file) and logs the
differences to the file as in section 4.

Windows: the same, with `C:\ProgramData\Massimo\massimo.db`;
the service's working directory is `System32`,
so the fallback for a service without `-data` (section 3) covers the binary
updated by hand before `install` has written the new arguments. macOS:
the same as Linux,
`WorkingDirectory` in the plist is `/var/lib/massimo` already.
A terminal run (`massimo serve` in a project directory with `.env`)
gets `./massimo.db` next to the file; `.gitignore` gets `massimo.db*`.

`install -remove` keeps the data directory as it keeps the settings;
`-purge` removes it, as it does today with `/var/lib/massimo`.

## 9. Stages

One pull request each, in this order,
every one leaving the box working without the next.
Every stage updates docs/api-v1.md and the OpenAPI file for its routes
(`TestOpenAPICoversRoutes` enforces it),
README.md for its variables and commands, packaging/README.md for the paths,
and the pages under docs/use/ for its panels;
`go test -race ./...` and `make ui-test` at 1100 and 390 px before the merge.

### (a) The store, Cubes and settings

- Packages and files: `internal/store` (new: `store.go` with `Open`, `Close`,
  `Migrate`, the engine settings; `migrations/0001_initial.sql`; `cubes.go`,
  `settings.go`, `seed.go` taking the values `internal/env` reads;
  `backup.go` for the online copy; tests with a temporary file).
  `cmd/massimo/options.go` and `main.go` for `-data` and `MASSIMO_DATA`;
  `cmd/massimo/serve.go` opens the store and seeds from `serveTargets`' result
  instead of handing `CubeConfig` straight to the server;
  `cmd/massimo/store.go` (new: `backup`, `migrate`, `info`);
  `cmd/massimo/config.go` prints the store's view.
  `internal/server`: the runtimes come from `cubes` rows, a Cube can be added,
  changed and removed while the server runs (a runtime starts or stops;
  a changed proxy address restarts that listener), the found Cubes are rows,
  `summary` and `listCubes` read them; the settings (`StaleAfter`,
  intervals) come from `settings` with the flags winning.
  `internal/install`: `-data` in the unit's `ExecStart`,
  the plist and `ServiceArgs`; the env template's comments; `-purge` unchanged.
  `internal/env`: `Known` learns the two missing names and `MASSIMO_DATA`.
- API: `POST /api/v1/cubes` `{"serial": "KEQ0000000"}` (add a found Cube,
  or one by serial), `PUT /api/v1/cubes/{sn}` with any of `name`, `address`,
  `follow_discovery`, `proxy_address`, `proxy_serial`, `hidden`,
  `DELETE /api/v1/cubes/{sn}`; `GET`/`PUT /api/v1/settings`.
  `GET /api/v1/cubes` gains `source` and the difference notice.
- UI: Settings → Cubes: the list with the found ones and "Add",
  a panel per Cube with the fields above,
  the hidden devices as a list of the Cube's devices with switches (replacing
  the hand-written `_IGNORE` line), the notice when the file differs;
  Settings → Server: the stale threshold and the intervals.
- Tests: store (migrate from empty; seed twice is idempotent;
  the precedence of section 4 for each variable;
  a Cube added by hand to the file after the first start);
  server with the fake Cube and a temporary store (add, change,
  remove a Cube at run time; the found Cube becomes configured;
  the hidden list from the row hides as the variable did;
  `hidden_test.go` unchanged in outcome); install (`-data` in the unit,
  the plist and the Windows arguments); the smoke test (edit a name,
  hide a device, the tile disappears).

### (b) Users, login, tokens, audit

Implemented on 2026-11-06, the web UI on the components of the UI structure
work (AP StoreUsers v1.0).

- Packages and files: `internal/store/users.go`, `roles.go`, `tokens.go`,
  `audit.go`, `lockout.go`, `commands.go`, `password.go`, `bootstrap.go`,
  `migrations/0002_commands_auth.sql`; `internal/engine`:
  an `Observer` of every command with an `ID`;
  `internal/server/auth.go` rewritten around the store (token lookup by hash,
  the capability per route and the effective set per user,
  the limiter on `auth_failures`), `login_api.go` (new), `users_api.go` (new),
  `roles_api.go` (new),
  `audit.go` and `commands.go` (new) with the hooks in `api()`;
  `cmd/massimo/user.go` (new);
  `golang.org/x/crypto` for argon2id and `golang.org/x/term` for the prompt;
  `internal/server/ui`: `login.js`, `users.js`, `roles.js` (new),
  app.js (the token prompt becomes the login form, hiding by capability),
  i18n.js (one `auth.*` block).
- API: `POST /api/v1/login`, `POST /api/v1/logout`, `GET /api/v1/me`;
  `GET`/`POST /api/v1/users`, `GET`/`PUT`/`DELETE /api/v1/users/{name}`,
  `GET`/`POST /api/v1/users/{name}/tokens`,
  `DELETE /api/v1/users/{name}/tokens/{id}`; `GET`/`POST /api/v1/roles`,
  `PUT`/`DELETE /api/v1/roles/{key}`, `PUT /api/v1/roles/{key}/disabled`,
  `GET /api/v1/capabilities`, `PUT /api/v1/capabilities/{key}`,
  `PUT /api/v1/capabilities/{key}/second-factor`;
  `GET /api/v1/audit?before=&limit=&user=`; `GET /api/v1/commands/{id}` and
  `Idempotency-Key` on every write route.
  Every existing route gets its capability (`x-capability` in the OpenAPI file).
- UI: the login page; Settings → Users: the list, add,
  invite a guest with an end date, role, disable, reset password,
  the sessions and keys with revoke; Settings → Roles:
  the capability grid per role, rename, create, disable,
  and the switch per capability; the first-owner form when there are no users,
  answered only to clients on the local network;
  "Forget token" becomes "Log out".
- Tests: the bootstrap from `MASSIMO_API_TOKEN` (the old token keeps full rights;
  a changed token is added; a removed one is revoked);
  each default role against each route (a table test over the route list),
  a created role, a disabled capability, a disabled role,
  the immutable owner and the last owner; a guest's end date;
  the lockout across a server restart;
  the audit row of every write handler with the fake Cube;
  the smoke test logs in as an operator and sees no Settings → Users.

### (c) Preferences

Implemented on 2026-11-06 (AP StorePrefs v1.0).

- Files: `internal/store/preferences.go`,
  `migrations/0003_preferences_capability.sql`, `internal/server/me_api.go`;
  app.js,
  login.js and theme.js read the server copy when signed in and fall back to the
  browser's.
- The capability `preferences` (section 6): a role with it keeps its settings
  on the server; manager, operator and viewer have it,
  guest and integration not, so a guest's settings stay on its devices.
- API: `GET /api/v1/me/preferences`,
  `GET`/`PUT`/`PATCH`/`DELETE /api/v1/me/preferences/{key}`, the value a JSON document
  (`PUT` replaces it, `PATCH` lays a JSON merge patch over it,
  read and written in one transaction):
  `ui` is poll, expert, clock, language, the mode and the chosen scheme;
  `schemes` the user's own, a list of `massimo-scheme/1` documents;
  `log.seen` the user's marks of the log's alerts (AP LogAlerts,
  `docs/api-v1.md`, "GET /api/v1/log/alerts");
  `signins.hidden` up to which line the user hid the failed sign-ins
  on their name (AP FailedSignIns,
  `docs/api-v1.md`, "Preferences: /api/v1/me/preferences"),
  `factor_resets.hidden` which resets of their second factor the user
  dismissed from their page (AP SecondFactor v1.20, Block 32).
  A write is an audit row and no command.
- UI: the settings follow the user across browsers;
  under each a switch "only on this device" keeps its value in the browser,
  which then wins; the browser's keys stay the cache,
  and the only copy without a sign-in or the capability.
- Tests: the store's round trip; the routes per user, a guest refused the write,
  no user and no store; the pytest suite sets the poll and a scheme,
  opens a fresh context with the same token and sees them,
  keeps the mode for one device, and signs a guest in, which has no switches.

### (d) The log in the store

Implemented on 2026-11-06 (AP StoreLog v1.0), with its review's fixes (v1.1).

- Files: `internal/store/events.go` (the writer:
  a batch in one transaction at 100 events or a second after the first,
  before a read, before a server backup and at the stop;
  a line that names a command, a user, a room or a device
  that a restore removed while the line waited
  is kept without that reference (AP Apartments v1.5, D68-B):
  where one of its two users is gone, both are cleared
  and the line's data says `user_lost`,
  and one Info line for the batch says how many lines were kept so;
  a line the store still refuses, such as one of a removed Cube,
  is dropped alone, counted and warned of;
  the paging query;
  the daily prune per Cube in chunks of 5000,
  answering a read and a stop between two chunks);
  `internal/server/log.go` (`remember` hands a Cube's event to the writer,
  `GET …/log` reads the store), the log's part,
  `internal/server/ui/src/log/` (the log view pages with "Older",
  chooses a kind and a device).
  Migration 0004 (v1.1): the indexes a page walks in id order;
  the review found a page sorting every one of a Cube's rows,
  1.3 s at 90,000 events, while it held the store's one connection.
  The writer stops after the server's other goroutines,
  so that what they emit as they stop is written.
  It starts before the Cubes connect:
  `StartEvents` registers it before it returns,
  so that a read of the log (`FlushEvents`) waits for it,
  and `Run` writes the events queued before it before it starts a listener or a Cube.
- API: `GET …/log?before=&limit=&kind=&device=`,
  `before` an event's `id` or a time, `limit` 1 to 1000 (200),
  each event with its `id`, oldest first; the stream is unchanged.
  The ring of 500 stays only for a Cube without a row in the store (`server run -addr`,
  a `-sn` Cube before discovery noted it);
  once it gains its row, the log is the store's, without the ring's events.
  Since AP LogCursor, `after=<id>` pages forward on both log routes,
  `409` for a cursor beyond the newest id (`ErrBeyondNewest`),
  and the ring's events carry ids too,
  from one counter of the server's, started at its start in microseconds,
  taken with the append under one lock (`logRing`, `internal/server/log.go`).
  A clock set behind the previous run's gives a cursor of that run a `409`,
  and the client reads the log again;
  the unit needs no ordering on the clock,
  since systemd and systemd-timesyncd set it forward before `serve` starts,
  to their build time or the time last saved,
  also on a Raspberry Pi without a clock of its own (AP LogEdges, D6-A).
  A device hidden later keeps its events until the prune.
- Settings: `log.keep_days` in `/api/v1/settings` (30, 0 keeps everything,
  at most 3650), applied at once; Settings → Server waits for its own plan.
- UI: "Older events" above the log's lines, a choice of kind and of device;
  the server's log reaches back across restarts.
  The pages fetched stay past 2000 lines; an answer after Clear, another choice
  or another Cube is dropped; the error line shows whatever is chosen.
- Tests: a burst of events in one transaction;
  every event of a Cube once when paged by id, its times shared;
  the time bound and the filters; the prune per Cube in chunks;
  the size per event, about 640 bytes for a state event (section 5's note);
  the log across a restart on one store;
  the pytest suite's filters and Older. v1.1:
  the plan of every page shape without a sort;
  a prune that answers a flush and stops on a stop;
  the last events of a stopping server; the ring by device and by time;
  the pytest suite's late and failed answers.
- Decisions, as recommended: the cursor is the event's `id`,
  since a burst's events share a millisecond (D1);
  a page oldest first, as before (D2);
  the stored copy without `state.received` (D3); 30 days, 0 for ever (D4);
  the ring only as the fallback without a row (D5);
  the setting in the API only (D6); no migration 0004 for a kind index (D7).
  After the review: findings 1 to 8 fixed, 9 documented, 10's gaps closed (D8);
  each fix on the branch of its code (D9);
  migration 0004 after all, D7 reversed (D10).

#### The open alerts

Whether a warning or an error is settled is on its row
(AP AlertsStored v1.3; `internal/store/settle.go`):
`log.settled_by_id` is the id of the line that settled it,
the row's own id where it ended by its time, `NULL` while it is open.
A row settled is never opened again,
and one whose settling line was pruned stays settled.

- What settles what is the server's to say, in the `Settler` it gives the store
  once (`SetSettler`), before the first line is written.
  The store applies it in the transaction that writes a line:
  the open rows of the same Cube, or the server's, with a lower id take the
  line's id where the rules say so, and both commit or neither does.
  The settler is asked about rows and never reads the store,
  whose one connection the transaction holds.
- A line it cannot read, the new one or an open one,
  is passed over and warned of once a minute; the batch is written.
- Most lines of a kind that may settle something settle nothing.
  The store therefore remembers which kinds of each Cube may have an open row,
  and reads nothing for a line whose kinds have none;
  it reads them again once a day, after a failed batch,
  and once another connection has written to the file (`PRAGMA data_version`).
  It reads nothing either for a line that can settle no row at all,
  as a command only sent, which the settler says from the line alone.
  Of a kind that only its own device's lines settle
  it reads that device's rows alone, found in `log_open`.
- A command acknowledged reads the open failed ones of its device,
  a room's command those of no device.
  A LAN proxy client can cause any number of these,
  so its failed commands are counted
  and each such line settles the older ones like it (D14-A, D15-B).
  Of no device, two at most are open of these clients for each room number,
  two for no room, and one line of the further ones.
  They are told apart by the room that the line's `summary` holds,
  not by the row's `room_id`, which is empty for a room the Cube does not list
  and which a restore may clear.
  The exception is two lines that both have a `room_id` and differ in it:
  they are of two rooms, as when a new room took a deleted one's number,
  and neither settles the other.
  Only where one of the two lines holds no room, as a user's command
  or a line from before, does `room_id` decide, and an empty one
  matches no numbered room.
- `log_open` holds the open rows by their Cube, kind, visibility and level,
  and within these, a group, by their id, with the device.
  A read lists the groups of a Cube first, by three seeks for each at most,
  takes those it wants and merges their newest ids:
  a page, a kind, what a line settles and the kinds that are open
  cost nothing for the rows of other groups, however many there are,
  and the worst level is read from the groups alone.
  With 500,000 failed sign-ins open, on a busy PC,
  the worst level and a page of a user who may see none of them
  took 2 to 3 ms each.
- A store without a settler, the command line's, writes its rows open and
  settles nothing.
  `massimo maintenance off` alone takes the server's rules before it writes,
  since its line settles the alert of the mode that was on.
  The server's has it from its start, also where it cannot read
  how far the backfill is: the alerts are then pending until the backfill has looked.
- The rows that end by their time, a hold, a lockout and a settings run,
  are marked by the writer's daily pass and its pass at the start,
  so that those of a busy box do not stay among the open ones.
- The prune spares the open rows of the kinds a person settles, however old,
  until somebody settles them (D8-A); it takes every other row by its age.
  Among these are eight kinds a person settles (D9-A, D13-A, D16-B;
  HeatSource.D36-C):
  `login_failed`, `proxy_discarded`, `proxy_delete_refused`,
  `proxy_reset_refused`, `proxy_command_refused`, `command`, `unconfirmed`
  and `unit_unanswered`,
  which whoever reaches the server or its proxy can have written,
  so that a flood of them does not fill the store for good.
- `BackfillSettled` brings the rows from before migration 0303,
  and a restored log's, to the same state:
  the same rules, in id order, up to the newest row there was when it began,
  at most 5000 ids, 100 lines that may settle a row or are open,
  or, those read, about 200 ms a transaction,
  so that the writer and the reads go on between two.
  The setting `log.settled`, which the API neither takes nor gives,
  says how far it is, in the same transaction:
  `rules`, the version of the rules, `through`, `end` and `done`.
  A stop loses nothing, and rules of another version start it again,
  over the rows still open.
  Until it is through, `AlertsSettled` says no and the prune takes nothing,
  since a line it has not read may settle a row that would then stay open.

The server's settler is `internal/server/settler.go`:
`settleRules` of `logalerts.go`, a person's settled line beside them,
and `settleVersion`, which a change of a rule raises
(`TestSettleVersion` fails where it does not).
A rule's `byAge` names a kind that a person settles
and that the prune takes by its age all the same (above).
The server gives it to the store in `New`,
and runs the backfill in the background as it starts
and after each restore of the history, a failed one again after a minute.

The alert list (`GET /api/v1/log/alerts`), a person's own alerts in
`GET /api/v1/me` and a settle read the open rows, each in its own way:

- The list reads a page of them through `log_open`, newest first,
  and the worst level of all of them from the groups that have open rows,
  without the rows themselves.
  A heating unit's rows are judged one by one by their unit,
  which the groups cannot tell:
  the worst level leaves their kinds out of the groups
  and reads the open `unit_unanswered` rows beside them.
  An open row is in the list however old it is,
  until it is settled or the prune takes it.
  A hold, a lockout or a settings run that has ended since the daily pass
  is left out at the read.
- `GET /api/v1/me` looks for a person's own failed sign-ins
  among the newest 1000 open ones of all names, through `log_open` too,
  and says `failed_sign_ins_more` where older ones were not looked at;
  for the last reset of their second factor it looks as far, and says nothing.
- A settle reads the one row by its id (`OpenEvent`), on whatever page it is.
- A scoped principal's list reads the open rows of its stays' windows alone,
  by `EventQuery.Windows` in the same walk, which goes through a group's rows
  until the page is full; its failed sign-ins are looked for
  among the newest 1000 open ones of all names before the page asked for.
- It used to read the newest 1000 warnings and the newest 1000 lines that may
  settle one, and to work out from those which are open:
  a flood of either hid an open alert, or kept a settled one open.
  Both numbers are gone.
- What is left is the size of an answer, a page of 1000 with a cursor,
  and its work, ten reads of 1000 rows at most:
  a reader who may see few of them gets a short page and goes on from its cursor.
  The worst level is looked for as far too, where the groups cannot tell:
  a guests' manager's failed sign-ins, whose names are in the lines' JSON,
  and the holds, lockouts and settings runs that may have ended.
  Where that search ends with older ones left, the level is `warn`, never empty.
- A device's flag is no row of the log's open ones:
  it is an alert while the device has it, at the line that set it,
  looked for in the device's newest 200 state lines (`flagScan`).
- Until the backfill is through, the list says `pending` and a settle is refused.

### (e) Backup history

Implemented on 2026-11-07 (AP StoreBackups v1.0).

- Files: `internal/store/backups.go` (add, list, read,
  delete as a tombstone without the file, the prune, the windows kept),
  migrations 0005 (the four reasons),
  0013 (an id never given out twice) and 0026 (the windows kept across a start);
  `internal/server/backups.go` (the automatic backup) and `backups_api.go` (the routes);
  `backup.ConfigHash` and `cubelan.SnapshotOf` (the comparison);
  `backup.js` with its partials (the Settings panel).
- When the server takes one: only after a change.
  The Cube's configuration, the decoded part of a backup without the live state,
  the time, the NTP servers and the raw lines, is hashed and compared with the
  newest backup's, or after a restore with the file restored;
  the backup follows `backups.auto_min` minutes (60) after the last change,
  at the latest `backups.auto_max` (120) after the first,
  and at once for a Cube without one, also once its last is deleted or pruned.
  The comparison runs once a minute after a connection or a configuration event,
  so changes made outside Massimo count once the Cube reports them;
  the reference lives in memory, read from the newest backup,
  and again from the one then newest once the newest is deleted,
  or pruned, which `backups.keep_newest` 0 allows.
  A restore takes `before_restore` first and is refused when it cannot,
  and keeps the file of its body as `upload`.
- The windows across a start (AP BackupWatch v1.0, Block 1, D1-C):
  a dirty Cube's first and last change are kept in `backup_pending`,
  with the hash of the configuration and of the reference they count against.
  The look that finds the Cube dirty, or changed again while dirty,
  writes them, so at most once a minute;
  a backup stored, the Cube clean again, and a delete, a prune or a restore that
  resets the reference delete them, and a clean Cube costs the store no write.
  The Cube's runtime reads them when it is made,
  so that the list's `changed` and `due` are right from the first request after a start.
  The first look then keeps them while the configuration is the one kept,
  and counts another as a change at that look, the first change kept;
  a change made while no server ran is so a change at the first look.
  Windows kept against another reference than the newest backup are left over,
  by a binary before 0026 that took the backup, and go.
  Before that, every start began both windows again:
  a change got its backup at `auto_min` after the last start,
  not after the change,
  and starts closer together than `auto_min` never let it come.
- The backup at a stop: a clean stop (SIGINT, SIGTERM, a SIGHUP that `-sighup`
  makes a stop, the Windows service manager's stop, the restart from the API,
  the update's restart of the service) takes the `auto` backup of each connected
  Cube with a change pending, after a last look, before the Cubes' runtimes end
  and so before serve closes the store;
  the Cubes at once, within 5 s in all,
  inside serve's 10 s for the server's stop.
  A Cube not connected, under a restore, or whose backup fails, is logged
  (a failure as a `backup` line with `at: stop`,
  a warning for what the Cube did not give, an error for what failed here)
  and keeps its windows for the next start.
  A Cube without any backup gets its first at the first look after the next start.
- API: `GET`/`POST …/backups` (the list newest first,
  with `changed` and `due` while one is pending; one by hand with a note),
  `GET …/backups/{id}` (as stored, or `?format=`),
  `DELETE …/backups/{id}` (capability `restore`),
  `GET …/backups/{id}/diff?against={id}`;
  the plan and the restore take `backup=<id>`; the settings `backups.auto_min`,
  `backups.auto_max` (never below `auto_min`), `backups.keep_days_auto`,
  `backups.keep_days_manual`, `backups.keep_newest`.
  A Cube without a row in the store has none of it (503).
- A Cube no longer served (AP BackupWatch v1.0, Block 3, D4-B, D5-A, D6-A):
  a row of the store that no runtime serves,
  taken out of the configuration or only found,
  keeps its backups, the newest `backups.keep_newest` whatever their age.
  Its list (without `changed` and `due`), the file, the diff and the delete
  find it by its row;
  `POST …/backups` and the restore answer 409,
  as it takes no backup and no restore.
  `GET /api/v1/cubes` gives each Cube's count kept, `backups`,
  and `GET /api/v1/backups/unserved` lists the rows not served that keep backups,
  with the count and the newest's time,
  both from one grouped query by serial (`KeptBackups`).
- UI: Maintenance → Cube backups, and Cube settings → Backup and restore
  for the Cube seen last: the download as YAML or JSON,
  a backup by hand, the list with download, the comparison with the one before,
  restore and delete, a restore from a file; a restore shows its plan first,
  then each step as the Cube took it.
  After the served Cubes,
  a fold for each Cube that route lists, also one no longer on the network,
  marked not served: download, comparison and delete, no backup and no restore;
  one of them goes onto another Cube by that Cube's restore from a file.
- Tests: the store's round trip,
  the prune by reason and age and the migration's copy;
  no id given out again after a prune or a purged tombstone,
  and 0013's copy with its sequence; the hash;
  the first backup, none without a change,
  one after a quiet window and one at `auto_max`;
  the change against the one before after deleting the newest,
  and one at once, with an id of its own,
  after deleting all or pruning the only one;
  the windows across a start,
  `auto_min` after the change and `auto_max` after the first,
  the first request after the start naming both;
  a change while stopped counted at the first look;
  the stop's backup, before the store closes (`internal/serve`),
  of a change pending and of one only the stop's look saw;
  no write of the windows while a Cube is clean; windows left over dropped;
  the table's round trip, 0026 read by a binary for 25, and its down part;
  the routes and the settings' check;
  a restore keeping `before_restore` and `upload`, by id, and clean after;
  the diff of a backup against itself and an edited copy;
  a found Cube's backups listed, given out in both formats,
  compared and deleted,
  409 for its backup and its restore, and the counts by serial;
  the list of the rows not served,
  without the served Cube, a row without backups, a tombstone or a removed row,
  and its capability;
  the pytest suite's panel,
  with the fold of a Cube not served that discovery does not hear.
- Decisions, the owner's of 2026-11-07: the whole panel in this stage (D1);
  backups after a change with a quiet window and a latest (D2,
  D3 folded into it); the five settings (D4); deleting needs `restore` (D5);
  a restore refused without its own backup (D6); the planner's diff (D7).
  A newer version that decodes a field the older did not changes the hash,
  so one automatic backup may follow an update.

After (e): ownership per Cube (section 6),
`-server` for the commands (section 7), secrets in the store,
the export and import of design.md section 7 on top of the store,
the PostgreSQL driver with the server mode.

## 10. Open decisions for the owner

Status on 2026-11-06: the owner took 4 (the form,
for local-network clients only), 7 (UUIDv7),
replaced 6 by the capability model of section 6,
and took every other item as recommended, 2, 3, 5 and 8 to 18 included.
Item 1, the engine, was taken the same day: SQLite;
the comparison the owner asked for stays below for the record.
Also decided that day:
no `tenant_id` in the site store and the provenance columns,
both in the notes of section 5.
Stage (a) shipped in v0.7.0-alpha.1.
Stage (b) was built the same day (AP StoreUsers v1.0):
item 6's seed row confirmed, the engine writing the states of each command's
steps (item 16), the first owner through `POST /api/v1/users`,
guests without an invitation flow until the UI needs one,
`golang.org/x/term` for the password prompt,
and one `commands` table with `commands.keep_days` rather than a history
table (NOTE StoreUsers v1.0: commands history).
Stage (c) followed (AP StorePrefs v1.0): the keys `ui` and `schemes`,
a switch per setting for this device only,
and the capability `preferences`, which a guest has not.
Stage (d) followed (AP StoreLog v1.0 and v1.1): the log in the store,
paged by the event's id, 30 days kept, the ring only without a row,
migration 0004 for the pages' indexes.
Stage (e) followed (AP StoreBackups v1.0): the backup history,
taken after a change rather than daily, with the five `backups.*` settings,
the Settings panel, and migration 0005 for the reasons.

1. Taken: SQLite through `modernc.org/sqlite`.
   For it: SQL with indexes and queries for the log,
   the audit and the backup history;
   one file per tenant on the portal tier with the same code (docs/server.md)
   and the same SQL for PostgreSQL later;
   transactions and migrations as plain SQL files;
   the `sqlite3` tool on any box to look at a file.
   Against: about 5 MB more per binary and eight modules more (section 2,
   measured), `go 1.26` in `go.mod`,
   a translated C code base as the dependency (large,
   but maintained and widely used), more surface for govulncheck.
   For `go.etcd.io/bbolt`: one small pure-Go module, 0.4 MB,
   transactions over key-value buckets, nothing translated from C.
   Against: no queries, so every list is a scan or a hand-built index kept in
   step by the code; the log and the backups as files beside it,
   each with its own retention;
   no path to the per-tenant files of the hosted engine or to PostgreSQL;
   no tool to inspect a file;
   a store interface that would have to hide two very different shapes if the
   choice ever changed.
   The recommendation stays SQLite;
   bbolt is the right answer only if the dependency weight outweighs the log,
   the audit and the server mode.
2. Secrets: keys, IVs and the API token stay in `.env` in version 1 (recommended),
   or move into the store encrypted with a key from `.env` from the start.
3. Precedence when the file and the store differ for a Cube:
   the store wins with a notice and a "take the file's value" button (recommended),
   or the file wins,
   which keeps file-based administration but silently undoes UI edits at every restart.
4. Taken: the first owner without `MASSIMO_API_TOKEN` is created with the
   one-time form in the UI,
   which works while there are no users and is answered only to clients on the
   local network: the request's own address is loopback,
   a private range (RFC 1918) or link-local;
   `X-Forwarded-For` is believed only from the proxies `-trusted-proxies` names
   (docs/reverse-proxy.md),
   so behind one of them the form is offered to local-network clients,
   and behind any other `massimo user add` on the box is the way.
5. Retention defaults: events 30 days, automatic backups 90 days,
   manual and before-restore backups 365 days; and whether `events`
   should also be capped by size for the SD card.
6. Replaced by the capability model of section 6: six default roles (`owner`,
   `manager`, `operator`, `guest`, `viewer`,
   `integration`) as sets of capabilities, adjustable except `owner`,
   with renames, further roles, and capabilities and roles that can be disabled.
   `MASSIMO_API_TOKEN` bootstraps an `owner`.
   Confirmed 2026-11-06:
   moves and deletions (`structure`) with `manager`, not with `operator`.
7. Taken: UUIDv7 from version 1 on every row that will be replicated
   or exported (docs/server.md says why and what it costs).
8. Browser sessions in the `Authorization` header stored in `localStorage`,
   as the token is today (recommended, no cookies and no CSRF),
   or a cookie session with CSRF tokens.
9. The data directory of a terminal run: the current directory (recommended;
   the file lands next to `.env`),
   or a per-user directory such as `$XDG_STATE_HOME/massimo`.
10. Whether the proxy listener addresses move into the store with the
    other Cube values (recommended; the listener restarts on a change)
    or stay in the file as listen addresses like `MASSIMO_LISTEN`.
11. Whether stage (b) follows (a) directly (recommended:
    the audit and the roles are what the UI edits of (a) ask for) or the
    preferences and the log come first because the colour-scheme work is waiting for them.

From docs/server.md, the later questions:

12. **End to end as the goal of the server mode** (recommended,
    since the data path, edge owns and server relays, is the same either way),
    or server-side encryption with operator-held keys, which keeps rendering,
    search and notifications on the server.
    The choice shapes what the server mode may ever do with the data;
    it does not change version 1 of the store.
13. **Local encryption at rest on the box** as a stage (f) with the key in a
    file in the state directory, once column encryption exists,
    or left to the filesystem.
    Either way, the plaintext log file is the hole to close first.
14. **Tombstones, `version`,
    `origin` and the node identity from version 1** (recommended,
    docs/server.md, "What version 1 prepares", items 2 and 3).
15. Taken: the password flow moved to the client with `auth_version` 2,
    the sign-in by OPAQUE (section 6; docs/server.md, "What version 1 prepares",
    item 6).
16. Taken: `commands` with `Idempotency-Key` in stage (b) (docs/server.md,
    "What version 1 prepares", item 7),
    the engine writing the states of each step through an observer,
    one table with `commands.keep_days` rather than a history table.
17. Taken: the browser's key derivation is a WebAssembly module in the no-build UI,
    `@serenity-kit/opaque` vendored as `ui/vendor/opaque.js`,
    with OPAQUE's argon2id in it,
    the UI's "no dependencies" rule bent knowingly for it (docs/ui-internals.md,
    "How the page is built"); PBKDF2 from WebCrypto fits neither OPAQUE library.
    Its export key is the wrapping key's source when end to end comes (docs/server.md,
    "The key scheme").
18. **The trust anchor for the page** (docs/server.md, "Trusting the code"):
    the web app installed from the edge on the LAN with the service worker as
    the verifier, the app shells, or both.

## 11. Future improvements

Changes worth making that wait for other work,
each with what it waits for and why.

**`AUTOINCREMENT` for `log.id`**,
with the next migration that makes `log` again anyway.
Today the prune keeps the log's newest row (section 5, `log.id`),
so no id is given out twice;
that holds only as long as the prune is the only thing that deletes log rows.
`AUTOINCREMENT` would make it the schema's guarantee, covering any later delete:
a route that clears the log, or a `DELETE` run by hand.
On its own it costs a rebuild of `log` at the upgrade,
1.7 s at 90,000 rows on a PC and not measured on a Raspberry Pi,
and a down part under the store's downgrade rule (section 5, "Migrations"),
which is why it waits for a rebuild that is needed anyway.
Migration 0013 did the same for `backups` (section 5, "Migrations").

**`AUTOINCREMENT` for `audit.id`**,
with the next migration that makes `audit` again anyway,
should anything come to key on the audit's ids.
`audit.id` has none either, and nothing keeps the audit's newest row:
once a prune by `audit.keep_days` has emptied the table,
the next row is given id 1 again.
Nothing depends on the ids today:
`before` on `GET /api/v1/audit` is a time, not an id,
no foreign key points at them,
the web UI reads only a command's row,
by its command (`GET /api/v1/commands/{id}`),
a backup of the store copies the rows as they are,
and `massimo store info` only counts them.
The one reader is the app's instrumented tests
(`app/android/app/src/androidTest/kotlin/ch/metaworx/massimo/Host.kt`),
within one test on a fresh server.

**The schema's other names**,
with the next migration that makes the table again anyway:
`cubes.first_seen`, `auth_failures.window_start` and `locked_until`
beside the `*_at` names; `enabled` beside `disabled`;
`log.device` beside `rf_address`; and the backups' other columns.
They are names alone, so no migration is made for them.
