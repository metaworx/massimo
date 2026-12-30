# AP IncidentTools v1.3: Maintenance mode, invalidating for all

## TL;DR

A running server gets a maintenance mode that shuts every door but keeps its
Cubes, and commands that end all sessions,
remove all passwords and end all keys.
Stage 1 and Blocks 10 to 12 are built and in `main`;
v1.3 writes Stage 2 out, built on AP Mail's line.

- mode: `massimo maintenance on|off|status`, kept in the store
- API while on: `503 maintenance`; sessions and keys refused, not ended
- let in: a maintenance key; the settings file's key from the box itself
- on: command, an owner's button, or App settings on a phone
- invalidating: three steps; one-time codes for owners
- restore: a backup older than the invalidation brings no password
- Stage 2, on `feat/mail` (D28-A):
  - Block 7: commands only → an owner's two buttons, the presser spared
  - Block 8: silence → one notice to each verified address
  - Block 9: "confirm your address again", with its restore rule
  - held: reset by mail as a way back (P14, Mail.D48)

### Blocks

1. The mode: the setting, the command, the `503`, the two ways in (built).
2. Proxies, discovery and streams follow the mode (built).
3. The page's card, the connect page, `/healthz` (built).
4. Invalidating for all: three commands, the list of what was added (built).
5. The restore latch for passwords and one-time codes (built).
6. The incident's procedure in the documents (built).
7. Stage 2: the owner's buttons for invalidating.
8. Stage 2: notices by mail; reset by mail as a way back (held).
9. Stage 2: "confirm your address again", and its restore rule.
10. The owner's button that switches maintenance mode on (built).
11. Two gaps: the app's connect page, the warning after an invalidation
    (built).
12. The switch in App settings for the server on a phone (built).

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

Taken by the owner, 2026-12-29 and 2026-12-30:

- **P11 to P13:** Block 12 was built with A of each (`EXEC`, 2026-12-29):
  the link's protocol stays 1; the phone's server's own card has no field for
  a key; the switch works while the server does not run.
- **D28-A:**
  all of Stage 2, Blocks 7 to 9, is built on a branch off `feat/mail`,
  with pull requests into `feat/mail`; it ships with AP Mail.
  Not taken: D28-B (Block 7 into `main` now);
  D28-C (wait until AP Mail is in `main`).

The next free decision is D29.

Agreed with the session "E-mail", 2026-12-30 (was P3):

- the restore rule of "confirm again" (D14-A, amends Mail.D36-B);
- one notice to each verified address from the three `-all` commands (D15-A,
  the exception to Mail's Block 7, item 7): through Mail's notice path,
  once for a command;
- Stage 2's migration is 0612, renumbered with Mail's block at its merges;
- not agreed, held: the reset by mail of D11-A (P14).

Open points, each with what the plan does until the owner says otherwise.
P1 to P3 and P5 to P13 are closed.

- **P4, an integration's key** ends with the keys' step as any key does.
- **P14, reset by mail after a removal**
  (Block 8; D11-A against Mail.D48, which the owner has not answered).
  After a removal of all passwords,
  an address that an intruder confirmed on an account would fetch that
  account's new password by mail.
  - A (recommended): not built.
    The ways back stay a one-time code and a sign-in provider (Mail.D48-A
    would also switch the reset off at the removal).
  - B: built, for an address confirmed before the removal alone,
    never one confirmed or changed after it,
    with every limit of Mail's Block 10; migration 0612 marks the removal
    on the user.

  Nothing of it is built until the owner answers.
- **P15, the other owners' one-time codes at the button**
  (Block 7): the command prints a code for each enabled owner.
  - A (recommended): the button's answer shows a code for each other enabled
    owner, once, as the command prints them.
  - B: none; the presser gives codes from the Users page.

  A builder takes A.
- **P16, a maintenance session at the buttons**
  (Block 7): while the mode is on, the key's session is the only one the page
  has.
  - A (recommended): an owner's maintenance session may press both buttons,
    the password asked; the incident's procedure runs in the mode.
  - B: refused; in the mode the commands alone invalidate.

  A builder takes A.
- **P17, the notice with security notices switched off**
  (Block 8).
  - A (recommended): it is sent all the same, as the owners' notice of the
    switch is.
  - B: it follows the switch.

  A builder takes A.
- **P18, the mail of "confirm again"**
  (Block 9).
  - A (recommended): no mail at the step.
    The profile says that the address is to be confirmed,
    and the user asks for the link there, as for a new address.
  - B: a confirmation mail to every address at once.

  A builder takes A.
- **P19, where "confirm again" is switched**
  (Block 9).
  - A (recommended): a command, `massimo user confirm-addresses -all`,
    and an owner's button beside the two of Block 7.
  - B: the command alone.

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

Stage 2, read on `feat/mail`:

- The three steps are `EndAllSessions`, `RemoveAllPasswords` and `EndAllKeys`
  (`st/invalidate.go`), each one transaction through `invalidate()`,
  with a `StepRecord` that writes the audit row and the log lines inside it.
  None spares a session or a user.
- `InvalidationPlan` counts what a step would change and the ways back.
- The command (`cmd/massimo/invalidate.go`) runs the plan, asks, runs the step
  and prints the owners' codes (`printOwnerCodes`);
  its log line is `server.CommandLineInvalidated`, kind `invalidated`,
  `via: cli`.
- `POST /api/v1/maintenance/on` (`srv/maintenance.go`) is the model of an
  owner's route from a session alone, the password asked and the mark spent
  (`asks`, `forgetMarks`).
- One's own password is set by `POST me/profile/register`
  and `PUT me/profile` (`srv/opaque_api.go`, `srv/users_api.go`);
  `(*Server).resetPassword` (`srv/mail_reset.go`) takes a record or a typed
  password and returns a `store.NewPassword`;
  `writePassword` (`st/codepassword.go`) writes one inside a transaction.
- The page: `ui/src/maintenance/` (`Maintenance.tsx`, `Switch.tsx`),
  `ui/src/shared/password.tsx` (`NewPassword`).
- Notices: `srv/mail_notices.go` (`tellAccount`, `tellUsers`, `queueNotice`),
  the kinds in `st/notices.go` (`NoticeKinds`, `NoticeReserved`),
  the texts under `mail.*` in `ui/i18n/` and `srv/mail/<kind>.tmpl`.
  A user receives at the verified address, and at the old one while it lasts.
- The command line queues no mail: rendering, limits and the set-up are the
  server's. A row written by another process waits for the worker's timer,
  an hour at most.
- Limits: 30 notices an hour and 200 a day for the server;
  a reserved kind's first notice to a user has a reserve of its own,
  60 an hour and 400 a day; a held notice is given up after 72 hours.
  There is no bulk path.
- While mail is off after a restore, notices queue and wait;
  switched off otherwise, they are given up after 24 hours;
  not set up, they are dropped.
- `resetMay` (`srv/mail_reset.go`) refuses a user without a password
  (Mail.D22-A).
  No column says that a removal took a password:
  the user looks like one who never had one.
- The address: `st/user_email.go`, the columns `email`, `email_verified_at`,
  `email_pending`, `email_old` and their kin.
  `email` is only ever written verified;
  an address to be confirmed is `email_pending`.
  It is verified by the mailed link, redeemed with the user's own session and
  factor (`srv/users_email.go`, `srv/mail_links.go`),
  or by a sign-in provider that names the same address (`ProviderEmail`).
- Without a verified address a user gets no reset and no notice,
  and a manager without one is not asked by mail.
- A restore of the users copies the backup's address columns (Mail.D36-B).
  The latch of Block 5 is `st/restore_invalidated.go` (`latches`, `olderThan`,
  `withhold`), which runs before the restore's mail steps.
- Mail's migrations are 0600 to 0611.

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

Blocks 7 to 9 are Stage 2 (D28-A).
They are built on `feat/mail`, the line of AP Mail,
each on a branch of its own, `claude/incidenttools-block-<n>`,
stacked in the order 7, 8, 9, each a pull request into `feat/mail`.
The session "E-mail" merges none of them and is told of each.
The changelog fragments go under the line `feat/mail` builds.
Each block changes who gets in or what mail goes out:
each gets a security review before its pull request.
`feat/mail` has neither Block 12 nor the command table of `main`;
nothing here needs them.

### Block 7: the owner's buttons

D10-A and D12-A.
On the Maintenance page an owner ends all sessions or removes all passwords.
There is no button for the keys' step.

1. `st/invalidate.go`:
   the sessions' and the passwords' step take what to spare:
   - a session, left out of the tokens ended, of their push subscriptions
     and of the count;
   - a user, left out of the passwords removed, of the one-time codes expired,
     of the owners' codes and of the ways back,
     with a new password written in the same transaction (`writePassword`).

   Without it the steps do what they do today, the command line's among them.
2. `GET /api/v1/auth/invalidation?step=sessions|passwords`, capability `owner`:
   the plan's counts and ways back, as the command prints them before it asks.
3. `POST /api/v1/auth/end-sessions` and `POST /api/v1/auth/remove-passwords`,
   capability `owner`. In this order:
   - refused without a store and without a named user
     (`capability_owner_only`);
   - refused to an API key, from a session alone;
   - `asks(r, askGive)`, the mark spent after the step,
     so that one entry of the password runs one step;
   - `end-sessions` spares the caller's session;
   - `remove-passwords` takes the caller's new password,
     a record of `me/profile/register` or a typed one where the server takes
     that, checked as any new password, spares the caller's session and user
     and writes the password in the step;
     it answers a one-time code for each other enabled owner (P15),
     `Cache-Control: no-store`;
   - the streams are nudged, so that ended sessions' streams close.
4. A maintenance session of an owner may call them (P16):
   the rows of `credentialRoutes` say so, and the tests of D17-A's rule hold.
5. The record: the audit rows `auth.end_sessions` and `auth.remove_passwords`
   with the caller and the remote, the counts and no name;
   the `invalidated` log line with who and from where in place of `via: cli`;
   `routeSecrets` for the record and the password;
   neither the audit nor a log holds a code.
6. The rows: `askRoutes` and the table of `docs/api-v1.md`,
   `srv/audit.go`, `srv/route_modes_table_test.go`, the capability table,
   `docs/api-v1-openapi.yaml` with `make api-types`.
7. The page (`ui/src/maintenance/`): a part "For all users" with two rows,
   for an owner.
   Each row: what the step ends, the plan's counts in a question,
   the password as asked;
   the passwords' row also the fields of a new password (`NewPassword`),
   then the other owners' codes, shown once with a button that copies each.
   The warning of Block 11 appears as it does after a command.
8. Texts and error codes in all six `ui/i18n` files (FR, IT,
   NL and PL machine-translated and marked as the files do it).
9. Tests:
   - store: each step with and without sparing; the spared session works,
     every other answers `401`; the spared user signs in with the new password
     and no other user with theirs; the owners' codes leave the presser out;
   - routes: an owner with and without the mark; a second press needs the
     password again; another role; an API key; an integration;
     a limited session; the open mode; a maintenance session;
     a weak new password changes nothing;
     no code and no password in an audit row or a log line;
     the table tests of item 6;
   - UI tests in `tools/ui-test/test_maintenance.py`: each row, the question
     with its counts, the password, the result, the codes.
10. Docs: `docs/api-v1.md`, `docs/ui.md`, `docs/server.md` ("An incident"),
    the user manual, `docs/roadmap.md` (item 31); the changelog fragment.

**Verification:**
`gofmt -l .` prints nothing; `go vet ./...`;
`nice -n 10 env MASSIMO_ENV_FILE=/dev/null go test -count=1 -run '<new and touched>'`
in `./internal/server/ ./internal/store/ ./cmd/massimo/`,
with the table tests of item 6, `TestErrorCodes`, `TestUITranslations`
and `TestParallelOrListed`;
`make ui`, `make ui-check`; the touched UI test files with own ports;
`go test -count=1 ./tools/ui-test/idioms ./tools/helpers ./tools/identifiers`;
`GUIDELINES/shared/tools/check`; the security review.
The whole suite is CI's.

### Block 8: notices by mail

D15-A.
After each of the three steps, from a button or from a command,
every user with a verified address is told once what was ended
and how to get back in.
The reset by mail as a way back (D11-A) is held (P14) and no part of this
block.

1. `st`:
   each step writes, in its transaction, a setting `auth.invalidation_untold`:
   the step, the time and who ran it.
   A later step before the notices went replaces it with the larger step.
   The API never takes the setting and no restore brings it.
2. `st/notices.go`, `srv/mail_notices.go`:
   one new kind, `invalidated`, in its place in the kinds' list, reserved,
   sent with the security notices switched off too (P17).
   Its text names the step, the day and that it was done for all users,
   and the ways back: a one-time code from a manager, or a sign-in provider.
   It holds no link that acts, no code and no name of who ran it.
   Texts in all six `ui/i18n` files, the layout `srv/mail/invalidated.tmpl`.
3. `srv`:
   the server queues the notices, never the command:
   the tick of Block 2 reads the setting, queues one notice for every enabled
   user that receives mail (`tellUsers`, with no cap of its own),
   and clears the setting in the transaction that queues.
   A button's route calls the same function at once.
   A server that starts with the setting there does the same.
   A command's notices therefore go out within the tick, with no wait for the
   outbox's timer.
4. What Mail's rules already decide stays:
   the outbox's limits and the 72 hours; mail off or not set up;
   a failing mail never fails or delays the step.
5. Tests, against the fake mail server: one notice for each verified address
   and for a live old address, none for an unverified one, a disabled user
   or an integration's; once for a command and once for a button;
   two steps before the tick give one notice of the larger;
   with notices off; with mail off; a restart between step and tick;
   no secret in a notice; the setting survives no restore.
6. Docs: `docs/server.md` ("An incident"), `docs/store.md`, `docs/ui.md`,
   the user manual; the changelog fragment.

**Verification:**
as Block 7, with Mail's table tests of the kinds and the texts,
and the security review.

### Block 9: confirm the address again

D13-A and D14-A.
A fourth step, for itself and not part of the three:
every user's address is to be confirmed again.

1. `st/user_email.go`:
   a function that moves a verified address back to be confirmed:
   `email` becomes `email_pending` where no other address waits there,
   else the waiting one stays and the verified one goes;
   the verified time and a provider's tie go; the old address and its days
   stay, so that notices still reach it.
   One transaction for all users, removed ones too,
   which writes the time into the setting `auth.addresses_invalidated_at`,
   which the API never takes and no restore touches,
   and cancels the mail links and the waiting mails that rest on a verified
   address.
2. `cmd/massimo`:
   `massimo user confirm-addresses -all` (P19).
   It says before it runs what stops working until a user has confirmed:
   the reset by mail, the notices, the mail to a manager;
   and asks once (`-yes`).
3. `POST /api/v1/auth/confirm-addresses`, as the routes of Block 7,
   with a third row on the page (P19);
   the presser's address is to be confirmed like any other.
4. No mail at the step (P18).
   The profile and the Users page show the address as to be confirmed,
   as they show a new one, and the user asks for the link there.
   A sign-in through a provider that names the address confirms it,
   as it does today.
5. The restore (amends Mail.D36-B):
   a restore of the `users` scope from a backup older than
   `auth.addresses_invalidated_at`, "older" decided as Block 5 decides it,
   brings each of its verified addresses back as to be confirmed,
   by the function of item 1, before the restore's mail steps.
   `-plan` and the restore's result say so.
   A store without a time adopts the backup's; a restricted restore does not.
6. The record: an audit row with the count and no address;
   a log line with its alert for owners; the notice of Block 8 does not cover
   this step, since no address receives mail after it.
7. Tests: the step's rows; a waiting address stays; the old address stays;
   no reset, no notice and no manager's mail until confirmed;
   the link and a provider confirm; a backup from before and one from after;
   the latch survives every scope; the routes' and commands' tables.
8. Docs: `docs/server.md` ("An incident"), `docs/store.md`, `docs/api-v1.md`,
   `docs/ui.md`, the user manual; the changelog fragment.

**Verification:**
as Block 7, with `./internal/serverbackup/`, and the security review.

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

### Block 12: the switch in App settings (built)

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

As built, beside the items above (Block 12):

- `/healthz` says `maintenance_key: false` only on a phone's server:
  a box without users also has a mode without a key,
  and there the card's words would be wrong.
- The app's switch-on writes the stored `maintenance` warning with its alert;
  the log says "in the app".
- With no store, the switch answers off and makes none.
- After a failed call the add-on reads the mode again.

Left as it is:

- The audit rows of the app's switch name the command line as their remote,
  as the core's writes of the users do.
- Not tried: an emulator, a phone.

### After the blocks

- Retirement at the owner's word, after Stage 2 or with it carried over.

## Proposed commit message

For this revision, before Block 7's commits on the same branch:

```
chore(aps): +IncidentTools v1.3

AP IncidentTools v1.3 writes Stage 2 out, Blocks 7 to 9, to be built on AP Mail's line (D28-A), and records Block 12 as built.
```

Block 7:

```
feat(server): An owner ends all sessions or removes all passwords from the page

For AP IncidentTools v1.3, Block 7 (D10-A, D12-A). The owner who presses keeps their session and, at the passwords' step, sets a new password in the same step; the other owners' one-time codes are shown once.

Key changes:
- the two steps spare a session and a user where asked
- three routes for an owner's session, the password asked for each step
- a part "For all users" on the Maintenance page
```

Block 8:

```
feat(server): Every verified address is told once after an invalidation for all

For AP IncidentTools v1.3, Block 8 (D15-A). The running server queues one notice for each user after a step, from a button or a command.

Key changes:
- a new notice kind, sent with security notices off too
- the step leaves a setting that the server's tick turns into notices
```

Block 9:

```
feat(server): An owner asks every user to confirm their address again

For AP IncidentTools v1.3, Block 9 (D13-A, D14-A). A command and a button set every verified address back to be confirmed, and a backup older than that restores its addresses the same way.

Key changes:
- massimo user confirm-addresses -all, and the owner's button
- the restore latch for addresses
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
- v1.3 (2026-12-30): Block 12 recorded as built, P11 to P13 closed with A;
  D28-A recorded; P3 closed by the agreement with the session "E-mail",
  but for the reset by mail, held as P14; Blocks 7 to 9 written out,
  P15 to P19 opened.
