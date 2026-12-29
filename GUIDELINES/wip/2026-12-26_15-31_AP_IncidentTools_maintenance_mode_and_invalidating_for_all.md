# AP IncidentTools v1.2: Maintenance mode, invalidating for all

## TL;DR

A running server gets a maintenance mode that shuts every door but keeps its
Cubes, and commands that end all sessions,
remove all passwords and end all keys.
Stage 1 and Blocks 10 and 11 are built;
v1.2 adds the switch for the server on a phone.

- mode: `massimo maintenance on|off|status`, kept in the store
- API while on: `503 maintenance`; sessions and keys refused, not ended
- proxies, discovery, streams: closed with the mode, unless kept
- let in: a maintenance key; the settings file's key from the box itself
- on: command, or an owner's button with the password asked again
- off: on the box, or by the key's holder
- invalidating: three steps; one-time codes for owners
- restore: a backup older than the invalidation brings no password
- phone's own server (Block 12): no switch → on and off in App settings,
  no key
- Stage 2 (after Mail): more buttons, notices, "confirm again"

### Blocks

1. The mode: the setting, the command, the `503`, the two ways in (built).
2. Proxies, discovery and streams follow the mode (built).
3. The page's card, the connect page, `/healthz` (built).
4. Invalidating for all: three commands, the list of what was added (built).
5. The restore latch for passwords and one-time codes (built).
6. The incident's procedure in the documents (built).
7. Stage 2: the owner's buttons for invalidating.
8. Stage 2: notices by mail; reset by mail as a way back.
9. Stage 2: "confirm your address again", and its restore rule.
10. The owner's button that switches maintenance mode on (built).
11. Two gaps: the app's connect page, the warning after an invalidation
    (built).
12. The switch in App settings for the server on a phone.

## Discussion

The plan rests on the evaluation
`wip/2026-12-26_10-57_ANALYSIS_IncidentTools_maintenance_mode_and_mass_invalidation.md`,
which holds the options of D1 to D16 and the reasons.
Taken by the owner, 2026-12-26:

- **D1-A:**
  the mode is built, as a mode of the running server.
- **D2-A:**
  "maintenance mode", `massimo maintenance on|off|status`.
- **D3-A:**
  kept in a setting of the store that the API never takes and no restore brings.
- **D4-D** (offered after the evaluation, not in it):
  nobody is let in but
  - the holder of a **maintenance key** made at switch-on: shown once,
    bound to one user, valid only while the mode is on, ended with it;
  - the **settings file's key, from the box itself**,
    for `store backup`, `push`, `pull` and a running restore.

  Not taken: named users (D4-E), owners (D4-F), by address (D4-G).
- **D5-A:**
  sessions and keys are refused with `503`, not ended.
- **D6-B:**
  the proxies close with the mode; a flag keeps them.
- **D7-D** (offered after the evaluation):
  on by an owner's button, with the password entered in the last 5 minutes;
  off on the box, or by the maintenance key's holder.
- **D8-A:**
  all of the server's own work goes on.
- **D9-A:**
  three steps, each including the one before: all sessions;
  all passwords and open one-time codes; all API keys.
  Second factors, recovery codes and provider links stay.
- **D10-A:**
  commands first, an owner's button after, the button without the keys' step.
- **D11-A:**
  the way back is a one-time code;
  the command prints one for each enabled owner.
  Reset by mail also accepts a user whose password this removed (amends
  Mail.D22-A).
- **D12-A:**
  the owner who presses the button is spared and sets a new password in the same
  step; pressing needs the password entered in the last 5 minutes.
- **D13-A:**
  no invalidation of addresses; "confirm again" is a later block.
- **D14-A:**
  a backup older than the last invalidation restores no password record and no
  one-time code;
  with "confirm again" its verified addresses come back to be confirmed (amends
  Mail.D36-B).
- **D15-A:**
  a line on the sign-in card for 14 days,
  and with Mail a notice to each verified address,
  from the command line too (an exception to the rule of Mail's Block 7).
- **D16-A:**
  one plan in two stages.
  Stage 1 needs no mail and goes into `main`.
  Stage 2 follows AP Mail.

Taken by the owner since, 2026-12-26:

- **D17-A:**
  a maintenance session may change its own user's password, second factor
  and provider link, the current password asked (as built).
  Not taken: D17-B (refused there too).
- **D18-A** (was open point P1):
  the owner's button that switches maintenance mode on from the page is built
  now, as a block of its own (Block 10) with its own pull request after Stage 1;
  it does not wait for AP Mail.
  Not taken: D18-B (it stays in Stage 2).
- **D19-A** (was P5):
  the Android app's prober, `Prober.kt`, passes `maintenance` on,
  in one small pull request after Stage 1 together with D20-A (Block 11).
  Not taken: D19-B (into Stage 1's pull request);
  D19-C (left until the phone work of 0.22).
- **D20-A** (was P6):
  the Maintenance page gets a warning after an invalidation that backups older
  than it restore no password, in the same small pull request.
  Not taken: D20-B (into Stage 1's pull request);
  D20-C (left to the documents).

Taken by the owner since, 2026-12-26 to 2026-12-28:

- **D21-A** (was P7):
  only an owner's session switches the mode on;
  an API key, the settings file's key and a maintenance session are refused.
- **D22-A** (was P8):
  the page shows the key once, and a button enters with it;
  the owner's ordinary session is refused from then on.
- **D23-B** (was P9):
  a tick box beside the button keeps the Cube proxies open,
  unticked by default.
  Not taken: D23-A (no choice on the page).
- **D24-A** (was P10):
  the warning reads the open `invalidated` log alerts;
  holders of `audit` see it.
- **D25-A:**
  a session the app made from a key counts as a session at the switch
  and must give the password (as built).
  Not taken: D25-B (refused outright).
- **D26-A:**
  a sign-in step answered from a maintenance session is refused before it
  writes, fixed in a small pull request of its own into `main`,
  with the lines AP Apartments wrote for the same fault, word for word.
- **D27-A** (was P2):
  the server on a phone gets a switch in App settings, for on and off,
  with no maintenance key; the page's switch stays refused there (Block 12).
  Not taken: D27-B (the page's switch allowed there too);
  D27-C (the mode left out on a phone).

The next free decision is D28.

Open points, each with what the plan does until the owner says otherwise.
P1, P2 and P5 to P10 are closed by D18-A to D24-A and D27-A.

- **P3, the three amendments of Mail's rules**
  (D11-A, D14-A, D15-A) are Stage 2 and are agreed with the session "E-mail"
  before Block 8.
- **P4, an integration's key** ends with the keys' step as any key does.
- **P11, the link's protocol**
  (Block 12): the switch is a new call of the link between the two apps.
  - A (recommended): the protocol stays 1.
    The add-on's status carries `maintenance`,
    and the app shows the switch only where the status has that key,
    so an add-on from before simply offers none.
  - B: the protocol rises to 2,
    and an app and an add-on of different ages ask for the other's update
    before anything else works.

  A builder takes A.
- **P12, the phone's server's own card**
  (Block 12): while the mode is on,
  the server's page shows Block 3's card with a field for a key
  that does not exist there.
  - A (recommended): `/healthz` says that the mode has no key,
    and the card then leaves the field out
    and says that the mode ends in the app's App settings.
  - B: the card stays as it is.

  A builder takes A.
- **P13, while the server on the phone does not run**
  (Block 12).
  - A (recommended): the switch works then too, with the store alone,
    as the forgotten password's does;
    the server starts in the mode.
  - B: the switch is offered only while the server runs.

  A builder takes A.

## Analysis

Found on `main`; `srv/` is `internal/server/`, `st/` is `internal/store/`,
`ui/` is `internal/server/ui/`.

The choke point:

- `routes()` (`srv/server.go`) wraps every API route in
  `api(pattern, capability, h)`, which audits,
  calls `s.authorize` and maps refusals to JSON.
  `/healthz`, `/ca.crt` and the page's files (`uiRoutes`,
  `srv/ui.go`) are outside it.
- `authorize` (`srv/auth.go`) returns early for `capNone` and in the open mode.
  So the mode's check sits in `api()`, before `authorize`,
  and holds for every auth mode.
- A refusal carries a code (`errorCode`, `refuse`, `srv/errcodes*.go`);
  `TestErrorCodes` wants `err.<code>` in all six `ui/i18n` files and a row in
  `docs/api-v1.md`.
  The page drops its session on a `401` alone (`ui/app.js`);
  a `503` becomes a refusal with the code's text.
- New routes need their rows:
  `TestOpenAPICoversRoutes`, `TestCapabilityTableCoversRoutes`,
  `TestAskTableCoversRoutes`, `TestAuditOfEveryWrite`.

The setting:

- Settings are read from the store at each use;
  nothing caches them (`st/settings.go`).
  A setting written by the command beside the running server is seen at the next
  read.
- `putSettings` (`srv/settings_api.go`) takes listed keys alone.
  A restore leaves out the keys named in two lists of `st/restore.go`
  (the settings scope's `NOT IN`, and the "never" list);
  `keepWayIn` (`st/settings.go`) is the model of a latch a restore keeps.
- What a setting cannot do by itself is close a listener or end a stream:
  `streamNudge` is in the server's process.
  The server therefore reads the mode on a short tick (2 s) and acts on a
  change.
- The legacy mode has no store:
  the command refuses there and names the service's stop.

The command line:

- `main` (`cmd/massimo/main.go`) switches on the command; `usage()` lists them.
- `userCmd.open` (`cmd/massimo/user.go`) opens the store beside a running
  server;
  `u.audit` writes an audit row with the remote `cli` (`server.UserAdmin`,
  `srv/useradmin.go`), `logChange` a log line.
- `storeNewKey` asks once (`-yes`, `[y/N]`, `readYes`).
- No test ties commands to a document; they are described in `docs/server.md`,
  `README.md` and the usage texts.

The ways in while the mode is on:

- The settings file's key is known by its hash (`s.fileHash`,
  `Token.SettingsKey`).
- "From the box itself": `clientIP` (`srv/auth.go`) reads forwarding headers
  only from a trusted proxy.
  The test is: the peer is loopback,
  and the request carries no forwarding header at all.
  Behind a reverse proxy on the same box, a request from outside carries the
  header the proxy adds and is refused.
  A proxy on the box that adds none makes every request look local:
  the documents say that such a setup must not rely on this way in.
- The maintenance key needs no table: the setting holds its hash,
  its user and the ids of the sessions it opened.

Proxies, discovery, streams:

- `startProxyOn`, `runProxy` and the removal near `proxyListening`
  (`srv/runtimes.go`) already start and stop a Cube's proxy at run time;
  ending the run's context closes the listener and every client
  (`proxy.ServeTCP`).
  The server's own connection to the Cube is another object and stays.
- Discovery answers come from one shared socket (`ensureResponder`,
  `proxy.Responder`), which also carries the server's own searches:
  members are removed, the socket stays.
- The streams (`events` in `srv/server.go`, `srv/merged_stream.go`)
  re-check their admission every 30 s and on `streamNudge`.

Invalidating:

- `newKeyRows` (`st/newkey.go`) has the statements for all users:
  the password columns of `users` emptied, `setup_codes` expired,
  session tokens marked deleted, `endAllHandovers`.
  They are for the stopped service; the same statements in one transaction
  serve the running one.
- `revokeSessions` (`st/tokens.go`) also removes push subscriptions;
  `RevokeOtherTokens` spares the settings file's key.
- The settings file's key cannot be ended for good:
  `Store.Bootstrap` (`st/bootstrap.go`) adds it again at the next start.
  The keys' step spares it and names the file.
- `GivePasswordCode` (`st/codepassword.go`) makes a one-time code.
- The rule of the last owner covers disabling, removing and demoting,
  not a removed password: hence the owners' codes.

The restore:

- The `users` scope (`st/restore.go`) replaces users with their password
  columns, `setup_codes` and API tokens; sessions never come back.
- A backup from before `new-key` is restored restricted
  (`internal/serverbackup/restricted.go`, `additive` with `noCredentials()`
  in `st/restore_accounts.go`).
  The latch here is narrower: the time of the last invalidation,
  in a setting no restore touches, compared with the backup's time.

The page:

- Sign-in card: `ui/src/signin/Card.tsx`.
  Maintenance page: `ui/partials/maintenance.html`, `ui/src/maintenance/`.
  Connect page: `ui/connect.html`, `ui/src/connect/probe.ts`.
- The Android app's `Prober.kt` reads `/healthz`.
  `/healthz` keeps answering, so Stage 1 left the app as it was;
  its connect page on a phone says "in maintenance" since Block 11.

Neighbours:

- AP Mail (`feat/mail`, 0.24) adds `massimo mail off` and the address states;
  nothing of Stage 1 touches its files but `cmd/massimo/main.go`'s switch
  and `srv/server.go`'s route table, a line each.
- AP HeatSource (0.23) will run jobs that the mode must never stop (D8-A):
  the mode's check is in `api()` alone, never in a scheduler.
- No store migration in Stage 1.

Blocks 10 and 11, read on Stage 1's branch:

- The command's `on` (`cmd/massimo/maintenance.go`) makes the key with
  `store.NewSecret`,
  keeps its hash and its user's uuid (`store.SetMaintenance`) and writes the
  audit row `maintenance.on`.
  It writes no log line: the `maintenance` warning comes at each start with
  the mode on (`srv/systemlog.go`).
- The route `maintenance/off` (`srv/maintenance.go`) is the model of a route
  that ends the mode, with its log line.
- "Password asked again" (`srv/asks.go`):
  `asks(r, askGive)` asks a session without a mark;
  a mark stands 5 minutes from the last ask that passed,
  30 minutes at most from the entry of the password.
  Each such route has a row in `askRoutes` and in the table of `docs/api-v1.md`.
- `capOwner`, written `"owner"` at the route, is the owner alone,
  with a full session, never through an integration.
  In the open mode it lets everyone by, so the route checks for a named user.
- The mode shuts the caller's own session out at once:
  `maintenanceShut` (`ui/app.js`) puts the card in place of the page at the next
  `503`, which would take a key shown on the page away with it.
- The phone's server is configured in `app/core/options.go`,
  with no command line to switch the mode off (Block 12).
- The page's Maintenance card is `ui/src/maintenance/Maintenance.tsx`;
  its Server backups card is `ui/src/serverbackups/`.
- The store's time of the last removal of passwords, `auth.invalidated_at`,
  is given out by no route.
  Each step writes an `invalidated` log line in its transaction, with its step,
  which is an open alert until a person settles it (`srv/logalerts.go`),
  read by `GET /api/v1/log/alerts` for a holder of `audit`.

Block 12, read on `main`; `and/` is `app/android/`:

- The app reaches the server on the phone without the server's API:
  the calls on the users, `Users`, `CreateOwner` and `SetPassword`
  (`app/core/owner.go`), work on the store alone (`withStore`,
  with a `server.UserAdmin`), while the server runs and while it does not.
- Such a call travels:
  `ui/src/connect/core.ts` → `window.massimo.core.*`
  (`and/app/src/main/res/raw/bridge.js`) → `Bridge.kt`, `CoreCalls.kt`,
  `AddonClient.kt` → the link `IMassimoServer.aidl` (`and/link/`) →
  the add-on's `LinkService.kt`, `LinkEndpoint.kt`, `CoreController.kt`,
  `CoreHost.kt`, `CoreLib.kt` → the core.
  `Origins.kt` lists the calls of the connect page alone.
- The add-on checks its caller in every call (`CallerCheck`):
  the app's package, signed as the add-on is.
- The link's first call is `protocol()`, `Link.PROTOCOL`, 1 today;
  a key added to the status does not raise it (`docs/app.md`,
  "The link and its checks").
- The status carries `owner`, which the add-on notes (`OwnerMark`)
  without loading the library.
- The card of the server on the phone is `ui/src/connect/corecard.tsx`;
  its row for a forgotten password is the model of a row for an owner's
  server.
- The store's switch-on of Block 10, `SwitchMaintenanceOn`,
  refuses where the mode is on;
  a mode without a key exists already, for a server without users.
- The server's options there set `NoMaintenanceSwitch`,
  which refuses the page's switch with `maintenance_not_here`.

## Implementation Plan

Each block is a branch of its own, `claude/incidenttools-block-<n>`,
stacked on the one before.
Blocks 1, 4, 5 and 10 change who gets in:
each gets a security review before it counts as done.
The changelog line is the one `main` builds (`CHANGELOG.d/0.21/` today).

### Stage 1 as built

Blocks 1 to 6 are built and in `main`,
with the fixes of the reviews of Blocks 1, 2, 4 and 5.

Not tested: a real service on a box, and anything on hardware.
Not seen in a browser: the sign-in card's line, the restore's notices,
the card inside the app, the four machine-translated languages.

Left as it is:

- A pairing start that the Cube had begun at the switch is logged as
  not started.
- A pairing already running at the switch goes on until the Cube's timer ends.
- A reverse proxy on the box that adds no forwarding header makes every request
  look local.
- A new box, and files copied in by hand, bring old passwords back.
- That a new box adopts the times of the invalidations is tested in the store,
  not through the route.

### Block 1: the mode (built)

1. `st`:
   the setting `maintenance` (a JSON value: on, since, by, proxies kept,
   the key's hash and user, its session ids), with `Maintenance()`,
   `SetMaintenance`, `ClearMaintenance`; in both of `st/restore.go`'s lists;
   not among `putSettings`' keys.
2. `cmd/massimo/maintenance.go`:
   - `on [-user <name>] [-proxies keep]`:
     writes the setting, makes the maintenance key for `-user` (default:
     the first enabled owner), prints it once;
   - `off`:
     clears the setting, ends the key's sessions;
   - `status`:
     on or off, since when, by whom, proxies kept or closed;
   - `on` and `off` write an audit row (remote `cli`), `status` none;
     `off` writes a log line too;
     all are refused without a store.
3. `srv`:
   in `api()`, before `authorize`: while the mode is on,
   `503` with the code `maintenance`, but for
   - `GET key-statements`, `POST server-proof`, `POST tokens/revoke`;
   - `POST maintenance/enter` (takes the key, opens a session for its user,
     notes the session's id in the setting; limited as sign-ins are);
   - a request with a session the setting names;
   - a request with the settings file's key from the box itself.
4. `POST maintenance/off` for a session the setting names (D7-D);
   it ends that session with the others.
5. `/healthz` gains `maintenance: true` while on.
6. A log line at each start while the mode is on, with its alert for owners.
7. Tests: every route of the table answers `503` while on,
   the exceptions do not; a session works again after `off`;
   the key enters once per session, a wrong key is counted by the limiter;
   the settings file's key from loopback, with a forwarding header,
   and from elsewhere; the open mode; a restore leaves the setting;
   the command's three forms.
8. Docs: `docs/api-v1.md`, `docs/api-v1-openapi.yaml`,
   `docs/server.md` (the command), the usage text; the changelog fragment.

As built, beside the items above:

- A session that the maintenance key opened makes no credential that would
  outlive the mode: `403 maintenance_session` on the handover routes,
  on login by key and by one-time code,
  on making or re-keying an API key and on approving an integration.
  User administration and one-time codes for others stay allowed,
  and its own user's password, second factor and provider link (D17-A).
- "From the box itself" refuses every proxy header the server knows,
  `Via` among them.
- A setting that does not parse as an object reads as on.
- `on` while the mode is on makes a new key and ends the old key's sessions.
- A server without users gets no maintenance key.
- The key alone switches the mode off; no second factor is asked (D7-D).
- `on` writes no log line;
  the warning of item 6 comes at each start.

**Verification:**
`gofmt -l .` prints nothing; `go vet ./...`;
`nice -n 10 env MASSIMO_ENV_FILE=/dev/null go test -count=1 -run '<new and touched>'`
in `./internal/server/ ./internal/store/ ./cmd/massimo/`,
with the route, ask, audit and error-code table tests;
`go test -count=1 ./tools/helpers ./tools/identifiers`;
`GUIDELINES/shared/tools/check`; the security review.
The whole suite is CI's.

### Block 2: proxies, discovery, streams (built)

1. A tick of 2 s in the server reads the mode and, on a change,
   stops or starts every Cube's proxy by the means `srv/runtimes.go` has,
   removes or adds the discovery members, and nudges the streams.
2. A stream's re-check refuses while the mode is on,
   but for a session the setting names.
3. `-proxies keep` leaves proxies and discovery as they are.
4. A proxy that a Cube's add or an address change would start while the mode
   is on is not started.
5. Tests with the fake Cube: a proxy client is dropped and the listener is gone
   within the tick, the server's Cube connection stays and polls,
   discovery is silent; all back after `off`; `-proxies keep`;
   a stream ends at the switch.
6. Docs: `docs/server.md`; the changelog fragment.

As built, beside the items above:

- The settings file's key gets no stream while the mode is on.
- Web push goes on (D8-A).
- A proxy client's lines sent before the switch do not reach the Cube after it;
  a write that the Cube had begun is completed and logged with its true result.
- A setting that cannot be read keeps the proxies shut at start and ends the
  streams; it is logged once.

**Verification:**
as Block 1, with `./internal/proxy/`; no security review.

### Block 3: the card, the connect page (built)

1. The page: on `503 maintenance`, or `maintenance` in `/healthz`,
   one card in place of the sign-in card:
   what the mode is and a field for the maintenance key;
   no "since", since `/healthz` gives no time without a sign-in.
   A key's session has a banner with the button that switches the mode off.
   The page keeps its session meanwhile, and loads anew when the mode ends.
2. The connect page (`ui/src/connect/`) lists a server in maintenance as such,
   once the app's adapter passes `maintenance` on (Block 11 for Android).
3. Texts in all six `ui/i18n` files (FR, IT, NL and PL machine-translated and
   marked as the files do it).
4. UI tests in a file of its own, by `docs/ui-testing.md`:
   the card appears, the key enters, off returns the sign-in card.
5. Docs: `docs/ui.md`, the user manual; the changelog fragment.

**Verification:**
`make ui`, `make ui-check`; the touched UI test files with own ports;
`go test -count=1 ./tools/ui-test/idioms`;
`TestUIPage`, `TestUIFileHeaders` and the i18n key test;
`GUIDELINES/shared/tools/check`.

### Block 4: invalidating for all (built)

1. `st`:
   one transaction for each step, counting what it changed:
   - sessions: every session token, the handovers, their push subscriptions;
   - passwords: the step before, and the password columns of every user,
     removed users too, and every open one-time code;
   - keys: the steps before, and every API token but the settings file's.

   The passwords' step writes the time into the setting `auth.invalidated_at`,
   which the API never takes and no restore touches.
2. `cmd/massimo/user.go`:
   `end-sessions -all`, `remove-passwords -all`, `end-keys -all`.
   Each says before it runs what stops working and how many users have which way
   back (a provider, a manager's code, the box alone), and asks once (`-yes`).
   `remove-passwords` and `end-keys` then print a one-time code for each enabled
   owner.
   `end-keys` names the settings file's key and its file.
3. `massimo user added -since <time>`:
   keys, provider links, second factors, users and role changes since then,
   from the store and the audit log.
   It removes nothing.
4. One audit row for each run with the step and the counts, no names;
   a log event with its alert for owners;
   both written in the step's transaction.
   The warning on the Maintenance page was not built (Block 11).
5. The sign-in card shows for 14 days after the passwords' step:
   "All passwords were removed on <day>.
   Ask for a one-time code."
   The day reaches the page in the response header
   `X-Massimo-Passwords-Removed` of `GET login/providers`.
6. The commands run beside the running server and in the mode.
   The server's streams end with their sessions at the next re-check.
7. Tests: each step's rows and counts; second factors,
   recovery codes and provider links stay; the settings file's key stays;
   the owners' codes sign in; a session ended this way answers `401`;
   the card's line and its end.
8. Docs: `docs/server.md`, `docs/store.md`, `docs/api-v1.md`;
   the changelog fragment.

As built, beside the items above:

- The keys' step also closes integrations' open requests.
- The label of the settings file's key is reserved (`token_label_reserved`).
- The times of the invalidations only go forward, by a second at least.
- The ways back are counted by role.
- `added -since` also lists changed settings, backup keys and targets,
  restores, updates, handovers, pairings and Cube changes.

**Verification:**
as Block 1, with the security review.

### Block 5: the restore latch (built)

1. A restore of the `users` scope from a backup older than `auth.invalidated_at`
   brings no password of the backup and expires all one-time codes,
   live ones too.
   - "Older" is decided without a clock:
     a backup counts as newer only where its own store holds exactly the time
     that this store holds, so another box's backup counts as older.
   - A user who exists on both sides keeps the live password;
     a live OPAQUE record is dropped where the restore changes the user's name
     or the key file.
   - With the keys' step taken,
     a key of the backup is kept only where it is live here,
     the integrations scope included.
   - A store without a time adopts the backup's;
     a restricted restore does not.
2. `-plan` and the restore's result say so;
   the command has no scope question.
3. Tests: a backup from before and one from after;
   the restricted restore unchanged; the latch itself survives every scope.
4. Docs: `docs/store.md`; the changelog fragment.

**Verification:**
as Block 1, with `./internal/serverbackup/` and the security review.

### Block 6: the procedure (built)

1. `docs/server.md`, "An incident": mode on;
   read the audit log and `user added -since`; invalidate;
   change the settings file's key; hand out codes; mode off.
   With what each step costs, and that the heating goes on.
2. The user manual: what a user sees, and what to ask for.
3. `docs/roadmap.md`:
   Stage 2 as an item, numbered after the last (item 31).

**Verification:**
`GUIDELINES/shared/tools/check`.

Blocks 7 to 9 are Stage 2: they wait until AP Mail is in `main`,
and are written out in a later revision of this plan,
once Mail's tables are there.

### Block 7: the owner's buttons

On the Maintenance page: end all sessions, remove all passwords.
Owner alone, the password entered in the last 5 minutes (`askGive`),
not through an integration; the caller spared (D12-A).
The button for the maintenance mode is Block 10 (D18-A).

**Verification:**
stated with the block's revision.

### Block 8: notices by mail

One notice to each verified address, the command line's runs included;
reset by mail accepts a user whose password the step removed.

**Verification:**
stated with the block's revision.

### Block 9: confirm the address again

"Confirm your address again", and D14-A for addresses.

**Verification:**
stated with the block's revision.

Blocks 10 to 12 do not wait for AP Mail.
Blocks 10 and 11 are built and in `main`.

### Block 10: the owner's button for maintenance mode (built)

D7-D and D18-A.
The button switches the mode on alone:
it goes off on the box, or by the key's holder through the banner of Block 3,
never by an ordinary session.

1. `st`:
   a switch-on that refuses, within its transaction,
   where the mode is on already,
   so that it never replaces the key of a command run meanwhile.
2. `srv/maintenance.go`:
   `POST /api/v1/maintenance/on`, capability `owner`, no field in the request,
   `{"key": "…", "since": "…"}` in the answer.
   In this order:
   - refused without a store, and without a named user (the open mode;
     `capability_owner_only`);
   - refused to an API key (P7), a new code `maintenance_on_session_only`;
   - refused on the phone's own server (P2), a new code `maintenance_not_here`;
   - `asks(r, askGive)`:
     `password_needed` without a mark of the last 5 minutes,
     the window as `asks.go` slides it;
   - the key made with `store.NewSecret`,
     its hash and the owner's uuid kept (D4-D), `By` the owner's name,
     proxies closed (P9);
   - the streams nudged; the tick closes the proxies.
3. A maintenance session is refused the route (`credentialRoutes`,
   `maintenance_session`);
   every other session and key is refused by the mode itself once it is on.
4. `askRoutes`:
   the route, "always, from a session alone".
   `srv/audit.go`: `maintenance.on`, no command to replay,
   so that no stored answer holds the key;
   neither the audit nor a log holds it.
5. A log line as the route `maintenance/off` writes its own:
   the server's log and the stored `maintenance` warning with its alert,
   with who and from where.
6. `app/core/options.go`:
   the server says it has no switch;
   the page learns from the `me` answer whether to offer it.
7. The page: a row in `ui/src/maintenance/`, for an owner, where offered:
   what the mode shuts and how it ends, a question, the password as asked,
   then the key, shown once,
   with a button that copies it and one that enters with it (P8,
   `enterMaintenance`).
   While the key is on screen `ui/app.js` holds the card back.
8. The error codes in all six `ui/i18n` files, with the row's texts (FR, IT,
   NL and PL machine-translated and marked as the files do it).
9. Tests: an owner with and without the mark; another role; an API key;
   an integration; a limited session; the open mode; the phone's server;
   a mode already on; the key enters and its session switches off;
   the key in no audit row and no log line;
   `TestCapabilityTableCoversRoutes`, `TestAskTableCoversRoutes`,
   `TestAuditOfEveryWrite`, `TestErrorCodes`, `TestOpenAPICoversRoutes`;
   a UI test in `tools/ui-test/test_maintenance.py`:
   the button, the password, the key, in, off.
10. Docs: `docs/api-v1.md` (the route, the codes, "The password asked again"),
    `docs/api-v1-openapi.yaml` with `make api-types`,
    `docs/server.md` ("Maintenance mode" and "An incident"),
    `docs/ui.md`, the user manual,
    `docs/roadmap.md` (item 31 without the mode's button);
    the changelog fragment under `CHANGELOG.d/0.21/`.
11. A security review before its pull request.

As built, beside the items above:

- The route takes a field, `keep_proxies` (D23-B).
- A second press while the mode is on gets the mode's `503` and no key,
  while a second `massimo maintenance on` on the box replaces the key:
  the box wins.
- The switch spends the password mark:
  one entry of the password switches on once.
- A key of a mode ended on the box leaves the screen:
  the page asks `/healthz` every 5 s while the key is shown.
- A session the app made from a key must give the password (D25-A).
- A sign-in step answered from a maintenance session is refused before it
  writes (D26-A).

Left as it is:

- A reload, closed tab, dropped network or sign-out before the key is copied
  leaves the mode on, with only the box to end it (in the documents).
- Sessions are ended before the mode is switched off (in the documents).
- The switch's event line carries `by` twice.
- A stolen session with a fresh mark switches on once without the password
  being typed: the standing rule of the mark (D7-D).
- A wrong key at `maintenance/enter` counts against the address,
  so clients behind one untrusted reverse proxy can lock each other out of the
  entry.
- The settings file's key used from the box is no maintenance session:
  a sign-in step begun before the mode and answered with that key completes.
- A provider's sign-in spends its code before the refusal,
  and a refused sign-in by password leaves its failure counted.
- The two sibling cases of D26-A's fix,
  a factor's code used up and a factor's setup stored, have no test.

Not tried: a real service, a phone, hardware,
a press during a running restore, a real browser's clipboard,
the Android WebView.

**Verification:**
`gofmt -l .` prints nothing;
`go vet ./...`, also with `GOOS=windows` and `GOOS=darwin`;
`nice -n 10 env MASSIMO_ENV_FILE=/dev/null go test -count=1 -run '<new and touched>'`
in `./internal/server/ ./internal/store/ ./app/core/`,
with the table tests of item 9;
`make ui`, `make ui-check`; the touched UI test files with own ports;
`go test -count=1 ./tools/ui-test/idioms ./tools/helpers ./tools/identifiers`;
`GUIDELINES/shared/tools/check`; the security review.
The whole suite is CI's.

### Block 11: two gaps of Stage 1 (built)

The app's connect page (D19-A):

1. `app/android/app/src/main/kotlin/ch/metaworx/massimo/Prober.kt`:
   `ProbeResult` gets `maintenance`;
   `interpret` sets it for an `ok` answer that says `maintenance: true`;
   `toJson` writes it only where true;
   a redirect that was not followed drops it with the other fields.
   `Bridge.kt` passes the result on as it is.
2. Tests: `app/android/app/src/test/kotlin/ch/metaworx/massimo/ProberTest.kt`
   (true, false, a text, not `ok`, the JSON);
   `TrustTest.kt` beside its test of a redirect not followed.
3. Docs: `docs/app.md`, "A probe result", without the sentence that the
   Android adapter does not pass it on;
   `docs/server.md`, "What these tools do not cover", without its last point.

The warning (D20-A):

4. The Server backups card of the Maintenance page (`ui/src/serverbackups/`):
   while an `invalidated` alert of the step `passwords` or `keys` is open (P10),
   a warning that all passwords were removed on <day> and that a backup older
   than that restores none.
   The sessions' step alone gives no warning.
   It is read from `GET /api/v1/log/alerts` as the log's sign reads it
   (`ui/src/log/alerts.ts`), for a holder of `audit`,
   and goes when the alert is settled.
5. The text in all six `ui/i18n` files.
6. UI tests in `tools/ui-test/test_server_backups.py`:
   no alert, each step, settled.
7. Docs: `docs/ui.md`, the user manual, `docs/server.md` ("An incident"),
   `docs/roadmap.md` (item 31 without the two leftovers);
   the changelog fragment under `CHANGELOG.d/0.21/`.

**Verification:**
in `app/android`, `./gradlew :app:testFossDebugUnitTest :app:lintFossDebug`
(never `./gradlew --stop`); `make app-emulator-test` where KVM is open,
else CI's job Android emulator; `make ui`, `make ui-check`;
the touched UI test files with own ports;
`go test -count=1 ./tools/ui-test/idioms ./tools/identifiers`;
`GUIDELINES/shared/tools/check`.

Left as it is:

- A removal run on the command line may reach an open page only at the next
  showing of Maintenance (not checked).
- With an older removal alert still open after the newest is settled,
  the warning shows the older day.
- The FR, IT, NL and PL texts of Blocks 10 and 11 are machine-translated
  and unreviewed.

### Block 12: the switch in App settings

D27-A.
The server on a phone gets the mode with one switch, in the app's App settings,
on the card of the server on the phone.
Whoever holds the phone stands where the command line's user stands on a box:
there is no maintenance key, and nobody is let in while the mode is on.
The proxies close with the mode (D6-B); the card offers no choice.
The page's switch stays refused there (`maintenance_not_here`).
One branch, `claude/incidenttools-block-12`, from `main`,
and one pull request into `main`.

1. `app/core`, in a file of its own beside `owner.go`:
   - `Maintenance(dataDir)`:
     `{"on": false}`, or `{"on": true, "since": "…"}`;
   - `SetMaintenance(dataDir, on)`:
     on, the store's switch-on without a key, `By` the app,
     which changes nothing where the mode is on;
     off, the store's clearing, which ends nothing but the mode,
     there being no key's sessions;
     it answers what `Maintenance` answers;
   - both with `withStore`, while the server runs and while it does not (P13);
   - an audit row `maintenance.on` or `maintenance.off` for each change,
     named as the core's writes of the users name themselves,
     and the log line the command's `off` writes;
   - the running server's tick (Block 2) closes and opens the proxies.
2. `app/core/options.go`:
   `NoMaintenanceSwitch` stays;
   its comments name the app's switch as what ends the mode.
3. `/healthz` and the server's card (P12):
   `maintenance_key: false` beside `maintenance: true` where the mode has no
   key; the card of Block 3 then leaves the key's field out
   and says that the mode ends in the app's App settings.
   The text in all six `ui/i18n` files.
4. The link (`and/link/…/IMassimoServer.aidl`):
   `setMaintenance(boolean on)`, answering the core's JSON text,
   added after the last call; `Link.PROTOCOL` stays 1 (P11).
   The add-on: `LinkService.kt`, `LinkEndpoint.kt`, `CoreController.kt`,
   `CoreHost.kt`, `CoreLib.kt`, behind `CallerCheck` as every call.
   The status gains `maintenance`, noted as `owner` is,
   so that reading it loads no library;
   it is noted anew after each switch and at each start of the server.
5. The app: `AddonClient.kt`, `CoreCalls.kt`, `Bridge.kt`,
   `core.setMaintenance(on)` in `bridge.js`,
   listed in `Origins.kt` for the connect page alone.
   Where the add-on is not `ok` the call is refused as a write of a user is
   (`err_no_addon`).
6. The card (`ui/src/connect/corecard.tsx`, `core.ts`, `types.ts`):
   a row with a switch "Maintenance mode" and what it shuts,
   shown where the status has `maintenance` and the server has an owner;
   switching on asks once, switching off does not;
   the state line says "in maintenance" while the mode is on.
   The texts in all six `ui/i18n` files (FR, IT,
   NL and PL machine-translated and marked as the files do it).
7. Tests:
   - `app/core`: on, off, on twice, while the server runs and while it does
     not; the running server answers `503 maintenance` after the switch and
     takes a session again after it; a proxy the options asked for closes and
     comes back; the audit rows; a server without an owner;
   - `internal/server`: `/healthz` with and without a key;
   - the add-on: `LinkEndpointTest.kt`, `CoreControllerTest.kt`,
     `CallerCheckTest.kt` (the new call is refused to a stranger);
   - the app: `CoreCallsTest.kt`, `AddonClientTest.kt`, `OriginsTest.kt`
     (a server's page cannot call it), a status without the key;
   - UI tests in `tools/ui-test/test_connect.py`:
     the row with and without the key in the status, on with its question,
     off; in `tools/ui-test/test_maintenance.py`: the card without the field.
8. Docs: `docs/app.md` ("The calls of the connect page", "The core",
   "The link and its checks", "The store, the data and the owner", "Limits"),
   `app/README.md`, `docs/api-v1.md` and `docs/api-v1-openapi.yaml`
   (`/healthz`) with `make api-types`,
   `docs/server.md` ("Maintenance mode": the phone), `docs/ui.md`,
   the user manual;
   the changelog fragment under the line `main` builds.
9. A security review before its pull request:
   the block adds a way to shut everyone out, and a call across two apps.

**Verification:**
`gofmt -l .` prints nothing; `go vet ./...`;
`nice -n 10 env MASSIMO_ENV_FILE=/dev/null go test -count=1 -run '<new and touched>'`
in `./app/core/ ./internal/server/ ./internal/store/`,
with `TestErrorCodes`, `TestOpenAPICoversRoutes`, `TestUITranslations`
and `TestParallelOrListed`;
in `app/android`,
`./gradlew :app:testFossDebugUnitTest :server:testDebugUnitTest :app:lintFossDebug`
with the task names as the build has them (never `./gradlew --stop`);
`make app-emulator-test` where KVM is open, else CI's job Android emulator;
`make ui`, `make ui-check`; the touched UI test files with own ports;
`go test -count=1 ./tools/ui-test/idioms ./tools/helpers ./tools/identifiers`;
`GUIDELINES/shared/tools/check`; the security review.
The whole suite is CI's.
Not provable here: the switch on a real phone, which is the owner's check.

### After the blocks

- Retirement at the owner's word, after Stage 2 or with it carried over.

## Proposed commit message

For this revision, in Block 12's commit or before it:

```
chore(aps): +IncidentTools v1.2

AP IncidentTools v1.2 records Blocks 10 and 11 as built, takes D21-A to D27-A and adds Block 12, the switch for maintenance mode in the app's App settings.
```

Block 12:

```
feat(app): The server on a phone gets maintenance mode, switched in App settings

For AP IncidentTools v1.2, Block 12 (D27-A). The card of the server on the phone switches the mode on and off; nobody is let in meanwhile, and no maintenance key is made.

Key changes:
- the core switches the mode with the store alone, running or not
- the link and the bridge carry the switch; a server's page cannot call it
- the server's own card says where the mode ends, without a key's field
```

## Change History

- v1.0 (2026-12-26): first revision,
  after the owner's decisions D1 to D16 (D4-D, D6-B, D7-D, the others A);
  nine blocks, six of them Stage 1.
- v1.1 (2026-12-26): Stage 1 recorded as built, and "NOTE IncidentTools v1.0:
  stage 1 as built" folded in; D17-A to D20-A recorded, P1, P5 and P6 closed,
  P7 to P10 opened; the mode's button moved from Block 7 to the new Block 10;
  Block 11 added.
- v1.2 (2026-12-28): Blocks 10 and 11 recorded as built,
  and "NOTE IncidentTools v1.1: blocks 10 and 11 as built" folded in;
  D21-A to D27-A recorded (D23-B), P2 and P7 to P10 closed,
  P11 to P13 opened; Block 12 added, the switch in App settings for the
  server on a phone.
