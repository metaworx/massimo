# AP IncidentTools v1.0: Maintenance mode, invalidating for all

## TL;DR

A running server gets a maintenance mode that shuts every door but keeps its
Cubes, and commands that end all sessions,
remove all passwords and end all keys.

- mode: none → `massimo maintenance on|off|status`, kept in the store
- API while on: `503 maintenance`; sessions and keys refused, not ended
- proxies, discovery, streams: closed with the mode; `-proxies keep` leaves them
- let in: a maintenance key made at switch-on;
  the settings file's key from the box itself
- off: on the box, or by the key's holder
- the server's own work: all of it goes on
- invalidating: three steps, each with the one before, as commands
- way back: one-time codes; one printed for each owner
- restore: a backup older than the invalidation brings no password
- Stage 2 (after Mail): buttons, notices, "confirm again"

### Blocks

1. The mode: the setting, the command, the `503`, the two ways in.
2. Proxies, discovery and streams follow the mode.
3. The page's card, the connect page, `/healthz`.
4. Invalidating for all: three commands, the list of what was added.
5. The restore latch for passwords and one-time codes.
6. The incident's procedure in the documents.
7. Stage 2: the owner's buttons.
8. Stage 2: notices by mail; reset by mail as a way back.
9. Stage 2: "confirm your address again", and its restore rule.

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

Open points, each with what the plan does until the owner says otherwise:

- **P1, the button for the mode.**
  D16-A puts every button into Stage 2, D7-D came after it.
  The mode's button needs nothing of Mail.
  The plan keeps it in Block 7; it can move behind Block 3 at the owner's word.
- **P2, the phone's own server** has no command line.
  The mode is left out there:
  `massimo maintenance` is the only switch of Stage 1.
- **P3, the three amendments of Mail's rules**
  (D11-A, D14-A, D15-A) are Stage 2 and are agreed with the session "E-mail"
  before Block 8.
- **P4, an integration's key** ends with the keys' step as any key does.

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
  `/healthz` keeps answering, so the app needs no change in Stage 1.

Neighbours:

- AP Mail (`feat/mail`, 0.24) adds `massimo mail off` and the address states;
  nothing of Stage 1 touches its files but `cmd/massimo/main.go`'s switch
  and `srv/server.go`'s route table, a line each.
- AP HeatSource (0.23) will run jobs that the mode must never stop (D8-A):
  the mode's check is in `api()` alone, never in a scheduler.
- No store migration in Stage 1.

## Implementation Plan

Each block is a branch of its own, `claude/incidenttools-block-<n>`,
stacked on the one before, for a pull request into `main`.
Blocks 1, 4 and 5 change who gets in:
each gets a security review before it counts as done.
The changelog line is the one `main` builds (`CHANGELOG.d/0.21/` today).

### Block 1: the mode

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
   - each writes an audit row (remote `cli`) and a log line;
     refused without a store.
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

**Verification:**
`gofmt -l .` prints nothing; `go vet ./...`;
`nice -n 10 env MASSIMO_ENV_FILE=/dev/null go test -count=1 -run '<new and touched>'`
in `./internal/server/ ./internal/store/ ./cmd/massimo/`,
with the route, ask, audit and error-code table tests;
`go test -count=1 ./tools/helpers ./tools/identifiers`;
`GUIDELINES/shared/tools/check`; the security review.
The whole suite is CI's.

### Block 2: proxies, discovery, streams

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

**Verification:**
as Block 1, with `./internal/proxy/`; no security review.

### Block 3: the card, the connect page

1. The page: on `503 maintenance`, or `maintenance` in `/healthz`,
   one card in place of the sign-in card:
   what the mode is, since when, a field for the maintenance key,
   and, for a key's session, a button that switches the mode off.
   The page keeps its session meanwhile.
2. The connect page (`ui/src/connect/`) lists a server in maintenance as such.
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

### Block 4: invalidating for all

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
   a warning on the Maintenance page until an owner settles it.
5. The sign-in card shows for 14 days after the passwords' step:
   "All passwords were removed on <day>.
   Ask for a one-time code."
   The day reaches the page through `GET login/providers`.
6. The commands run beside the running server and in the mode.
   The server's streams end with their sessions at the next re-check.
7. Tests: each step's rows and counts; second factors,
   recovery codes and provider links stay; the settings file's key stays;
   the owners' codes sign in; a session ended this way answers `401`;
   the card's line and its end.
8. Docs: `docs/server.md`, `docs/store.md`, `docs/api-v1.md`;
   the changelog fragment.

**Verification:**
as Block 1, with the security review.

### Block 5: the restore latch

1. A restore of the `users` scope from a backup made before
   `auth.invalidated_at` takes the users without their password columns
   and without one-time codes; API tokens come as the scope brings them
   unless the keys' step ran after the backup, then none.
2. The restore's question and its result say so.
3. Tests: a backup from before and one from after;
   the restricted restore unchanged; the latch itself survives every scope.
4. Docs: `docs/store.md`; the changelog fragment.

**Verification:**
as Block 1, with `./internal/serverbackup/` and the security review.

### Block 6: the procedure

1. `docs/server.md`, "An incident": mode on;
   read the audit log and `user added -since`; invalidate;
   change the settings file's key; hand out codes; mode off.
   With what each step costs, and that the heating goes on.
2. The user manual: what a user sees, and what to ask for.
3. `docs/roadmap.md`:
   Stage 2 as an item, numbered after the last.

**Verification:**
`GUIDELINES/shared/tools/check`.

Blocks 7 to 9 are Stage 2: they wait until AP Mail is in `main`,
and are written out in a later revision of this plan,
once Mail's tables are there.

### Block 7: the owner's buttons

On the Maintenance page: the mode on (the key shown once to that owner),
sessions, passwords.
Owner alone, the password entered in the last 5 minutes (`askGive`),
not through an integration; the caller spared (D12-A).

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

### After the blocks

- Retirement at the owner's word, after Stage 2 or with it carried over.

## Proposed commit message

For the registration:

```
chore(aps): +IncidentTools v1.0

AP IncidentTools v1.0, maintenance mode, invalidating for all: a running server gets a maintenance mode that shuts every door but keeps its Cubes, and commands that end all sessions, remove all passwords and end all keys.
```

For each block, in this form (Block 1 shown):

```
feat(server): A maintenance mode shuts the API and keeps the Cubes

For AP IncidentTools v1.0, Block 1. massimo maintenance on writes a setting that the running server reads; every route then answers 503 but for the few that only close a door.

Key changes:
- the setting is never taken by the API and never restored
- a maintenance key made at switch-on lets its one user in until the mode ends
- the settings file's key counts from the box itself alone
```

## Change History

- v1.0 (2026-12-26): first revision,
  after the owner's decisions D1 to D16 (D4-D, D6-B, D7-D, the others A);
  nine blocks, six of them Stage 1.
