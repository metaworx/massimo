# ANALYSIS ReviewTwo: whole-code review of 2026-12-11

Date: 2026-12-11 15:48 (run 15:22 to 17:00).
Session: Whole review 2026-12.
Not a plan; the owner's PLAN+ makes one.
Untracked until then.
Nothing was fixed, committed or pushed; no hardware,
service or other worktree was touched.

Refs: `origin/maint/0.18` at "merge(WaitRetry/Block-1): A release's wait tries
a failed job listing again until its deadline (#658)" (the whole tree),
`origin/main`, `origin/feat/apartments`, `claude/secondfactor-v19` (diffs).

The reviewers' own files, one per group and angle,
are in this worktree's `GUIDELINES/messages/` as `REVIEW_<group>_<angle>.md`
(untracked).
Each finding below names its file and number, so the full text (where, what,
why, proposed fix) is one lookup away.
"Confirmed" means this session re-read the code path named;
"reviewer" means only the subagent read it.

## TL;DR

- 10 findings rated high (H1 to H8 in section 2, H9 and H10 in section 6),
  8 of them confirmed here in the code; about 55 medium; the rest low.
  No tool finding is high after judgement:
  govulncheck is clean on both branches,
  gosec's HIGH hits were judged false positives or acceptable (G407 nonce,
  G402 own-address TLS, G204 exec).
- The highs cluster in two places:
  the Cube path (a LAN host can exhaust the server's memory through the proxy;
  the 45-minute hold ends after about half a minute;
  a restore and the "list" repair skip the room master rule;
  the proxy passes `a:` through) and the Android app (a plain-HTTP LAN address
  is trusted on any network; discovery rewrites a saved address unasked).
- One high is on the SecondFactor branch only: a provider sign-in reaches the
  marked capabilities through new recovery codes (follows decision D90-C).
- Medium themes: an open server has no Host check (DNS rebinding);
  `roles` and `integrations` holders can exceed their rank (already closed on
  the SecondFactor branch by D108-C, not on maint/0.18 or main);
  restore ordering around `opaque.key`;
  restore revives revoked keys and deleted backup recipients;
  restore and update can overlap; hiding a room deletes its store row;
  several structure writes race a proxy client or a restore.
- Tests: 83.9 % statement coverage on maint/0.18, suite green.
  The gaps that matter are failure and rollback branches (update, restore),
  the reconnect backoff and hold (no test would fail if they broke),
  and the fake Cube accepting what a real Cube discards.
- Apartments holds Blocks 1, 2 and 2a only;
  there is no apartment boundary yet to attack.
  Its three-dot diff is 80 files with no renames:
  the "moved files" of the two-dot diff are main's newer work.

## 1. What ran

| Block | Scope | Agents | State |
|---|---|---|---|
| 0 | tools baseline, maint/0.18 and main | 1 Sonnet | done |
| 1.1 | store (store, serverbackup, backup, safefile) | 4 Opus, 3 Sonnet | done; second pass (security, data safety) see section 6 |
| 1.2 | server and API | 5 Opus (security split in two), 3 Sonnet | done; second pass (data safety) see section 6 |
| 1.3 | Cube path | 4 Opus, 2 Sonnet | done; second pass (security) see section 6 |
| 1.4 | UI and tools/ui-test | 2 Opus, 1 Sonnet | done; no UI coverage mapping (the parts have no unit-test runner) |
| 1.5 | app (Kotlin) | 1 Opus, 1 Sonnet | done; second pass on main's key binding see section 6 |
| 1.6 | tools, Makefile, workflows, packaging, update, install | 1 Opus, 1 Sonnet | done |
| 1.7 | docs | 1 Sonnet | done |
| 2 | maint/0.18..main | 2 Opus, 1 Sonnet | done |
| 3 | main..feat/apartments | 2 Opus | done |
| 3b | main..claude/secondfactor-v19 | 2 Opus | done; the branch moved during the review (Block 15 added at 15:41, read afterwards) |

Deviations from the brief, both because of the 17:00 stop:
groups ran side by side instead of one at a time, and in the smaller groups
and the diffs one agent took two or three angles (its file name says which).

Every reviewer's file ends with "Not finished"; section 7 collects them.

## 2. High

### H1. One proxy client can exhaust the server's memory (LAN, no authentication)
- Where: `internal/protocol/cube/message.go:72` (`ReadRaw`: `ReadString('\n')`,
  no limit), reached from `internal/proxy/proxy.go:380`;
  read deadline 24 h (`proxy.go:379`);
  `packaging/systemd/massimo.service:26` (`Restart=on-failure`, no `MemoryMax`).
- What: a client that sends bytes without a newline grows the heap until the
  process is killed; the same reader serves the Cube client, so a host
  answering as a Cube can do it too.
- Severity: high.
  Confirmed.
  Same code on main.
- Fix: cap the line (the longest legitimate line plus margin) in `ReadRaw`,
  close on overflow; a fuzz target for line length.
- Source: REVIEW_cube_security F1 (F2, F4, F6 are its medium siblings:
  no cap on clients, the radio budget, a commands row per line).

### H2. The read deadline ends a held connection after 20 to 30 s
- Where: `internal/cubelan/client.go:552` (deadline before each read), `:766`
  (`readDeadline` = 3 x poll + 30 s), `:649` (the session loop returns on
  `readErr` also while held).
- What: nothing is read during a hold,
  so the deadline fires long before `Options.Hold`;
  the session ends and the socket closes.
  The hold exists to avoid the Cube's lockout of up to 41 minutes after a host
  link drop.
- Severity: high.
  Confirmed by reading.
  The reviewer's probe test (through `go test -overlay`,
  tree unchanged) saw a 3-minute hold end after 28.2 s; not re-run here.
  Not checked on hardware.
  `client.go` is the same on main.
- Fix: while held, set the deadline past `HeldUntil()`; a regression test with
  `readDeadline < Hold` (the tests' 100 ms poll hides it today).
- Source: REVIEW_cube_coherence F1.

### H3. A Cube restore does not settle the room masters
- Where: `internal/backup/plan.go` (planNames: the metadata's room per device);
  `cubeio.SettleMasters` has no caller in `internal/backup`.
- What: a restore that changes a device's room keeps the old masters:
  a master that left stays, a room without RT or WT keeps a non-zero master.
  Breaks the room master rule of 2026-12-08.
- Severity: high.
  Confirmed (callers of `SettleMasters` on maint/0.18: `cubeio/pairing.go`,
  `cubeio/remove.go`, `server/config_api.go` only).
  `plan.go` is the same on main.
- Fix: settle the masters of every room the plan's names step touches.
- Source: REVIEW_cube_data-safety F1 (F2, F3, F12 are restore siblings).

### H4. The "list" repair moves a metadata entry without settling masters
- Where: `internal/server/repair_api.go:767` (buildList).
- Severity: high.
  Confirmed on maint/0.18.
  On main the file is reworked (`devicemove.go` settles masters for moves);
  whether main's buildList goes through it was not verified.
- Fix: `SettleMasters` for the room left and the room entered, or route the
  repair through the shared move.
- Source: REVIEW_cube_data-safety F4.

### H5. The LAN proxy passes a client's `a:` to the Cube unchanged

**Closed by the owner, 2026-12-11 16:45: this is the intended behaviour.**
**The proxy can be switched off where it is not wanted.
No fix.**
- Where: `internal/proxy/proxy.go:516` (passthrough); `docs/proxy.md:115` lists
  `a:` among the passed-through letters.
- What: the proxy shields hidden devices from a client's `t:` and `m:`,
  not from `a:`; no backup is taken first.
- Severity: high IF `a:` is the Cube's reset,
  which rests on community protocol notes and is not confirmed on hardware.
  The pass-through itself is confirmed.
  Owner's call whether to test it on the test Cube.
- Fix: refuse `a:` from a proxy client (answer as the Cube would on failure),
  or take a Cube backup first; a setting to allow it.
- Source: REVIEW_cube_data-safety F7; REVIEW_cube_security F3 (every other
  letter passed raw: `u:`, `i:`, `e:`, `d:`, `f:`, unknown letters).

### H6. The app trusts a plain-HTTP LAN address on any network
- Where: `internal/server/ui/connect.js:259-313` (probeServer, checkSession);
  `app/.../Addresses.kt:23` (good: `/healthz` ok with the saved node id);
  `Bridge.kt:243` ("session"); `Sessions.kt:280` (look sends the held token).
- What: the node id is public.
  At every list start the page probes each saved server and the app sends the
  held session as a bearer to whichever address answered.
  A host on a foreign network at the same private address gets the session with
  no tap;
  on maint/0.18 the login by fingerprint then also gives it the kept API key.
- Severity: high.
  Confirmed on maint/0.18 (the automatic session check and the identity check).
  Not run on a device.
  On main the key is bound (migration 0200);
  the reviewer says the binding narrows but does not close it (see section 6).
- Fix: over `http://` send no bearer, key or code automatically; better, bind
  an http LAN address to the network it was added on.
- Source: REVIEW_app_security-data-coherence F1.

### H7. Discovery rewrites a saved server's LAN address unasked
- Where: `internal/server/ui/connect.js:320-331` (maybeMoveLan),
  same on main (`:332`); `app/.../Discovery.kt:322-335`.
- What: an mDNS advert carrying a saved server's node id becomes that server's
  LAN address whenever the saved one does not answer (the normal state away from
  home), without a prompt, persisted.
  The reviewer adds that the advert picks http or https,
  so a pinned https address can be replaced by http (not re-read here).
  Turns H6 into "anyone on the same Wi-Fi".
- Severity: high.
  Confirmed (the unasked save), maint/0.18 and main.
- Fix: never save a discovered address without a tap; never https to http;
  probe with the pin first.
- Source: REVIEW_app_security-data-coherence F2.

### H8. SecondFactor branch only: a provider sign-in reaches the marked capabilities
- Where (on `claude/secondfactor-v19`): `internal/server/login_api.go:578` (a
  provider sign-in marks the session "password entered"),
  `second_api.go:917` (ownChange), `:1038` (renewRecovery),
  `second_unlock.go:35` (unlockSession).
- What: within the mark's window `renewRecovery` returns ten new recovery codes
  with no code asked; one of them marks the session as having passed the factor.
  The same window turns the factor off.
- Severity: high for the feature.
  Confirmed: the mark, ownChange and renewRecovery.
  That the unlock accepts a recovery code is the reviewer's.
  It follows decision D90-C ("a sign-in through a provider satisfies it too"),
  so it is a decision to revisit, not a slip.
- Fix: ownChange refuses an unmarked session of a user who has a factor.
- For: the session "Run AP CommonPasswords, then AP SecondFactor for 0.19".
- Source: REVIEW_secondfactor_security F1.

## 3. Medium, security

| # | Finding | Where | State | Source |
|---|---|---|---|---|
| M1 | An open server (no regular user yet, or `auth.keep_open`) checks no `Host`: a web page a LAN user opens can drive the whole API by DNS rebinding (first owner, new-box restore). High on a box kept open | `server/auth.go:1203-1213`, `:652`; `server.go:1727` | confirmed (no `r.Host` check in the request path; same on main); browser side not tried | server_security-A F1, -B F7 |
| M2 | A holder of `roles` can write any capability into its own role | `server/roles_api.go:149` (putRole) | confirmed on maint/0.18; main the same; closed on the SecondFactor branch (D108-C) | server_security-B F1 |
| M3 | A holder of `integrations` gets a key with the whole integration ceiling | `server/integrations_api.go:248`, `:330` | confirmed; as M2 for the branches | server_security-B F4 |
| M4 | `POST /api/v1/users/{name}/register` decodes an unbounded body; any signed-in user reaches it | `server/opaque_api.go:334`; `audit.go:107` (action "" skips the 1 MiB read-ahead) | confirmed | server_security-B F5 |
| M5 | Backup recipient keys and targets set up while the server was open are not in the first owner's report | `store/opensetup.go:21-37` | confirmed (the struct lists integrations, providers, roles, capabilities off) | store_security F1 |
| M6 | An upload can replace a catalogued backup's local copy with other content; no compare with the catalogued hash | `serverbackup/catalogue.go:1099-1153` | confirmed for Upload; "copies opened unhashed" at restore is the reviewer's | store_security F2 |
| M7 | A restore by scope revives API keys revoked or rotated since the backup | `store/restore.go:197`, `:204`, `:1138-1185` | confirmed (tokens in both scopes; rows inserted column for column) | store_security F3 |
| M8 | A restore of `settings` re-adds backup recipient keys deleted since | `store/restore.go:189` | confirmed (table in scope) | store_security F4 |
| M9 | Discovery answers are trusted: made-up serials become `cubes` rows and pushes; a "proxy" answer can take over a following Cube's session | cubelan discovery, `followAddress` | reviewer (part b "likely") | cube_security F5 |
| M10 | apt publishing signs the `.deb` assets the releases hold now, unverified against the signed `SHA256SUMS` | `packaging/apt/publish.sh:169-172` | confirmed (download, no check seen in fetch) | tools_security F1 |
| M11 | `massimo install -tls…` as root follows a link at `/etc/massimo/env` | `internal/install/tls.go` (setEnvLines) | reviewer | tools_security F2 |
| M12 | Windows: a non-administrator can pre-create `%ProgramData%\Massimo` and keep control | install, icacls | reviewer ("likely") | tools_security F3 |
| M13 | main only: set-up at sign-in lets a password-only holder take the second factor and end the user's other tokens | `login_api.go` openSessionFrom, `second_api.go` askSetup | reviewer | main_security F1 |
| M14 | SecondFactor branch: `POST /me/second-factor` accepts a session made from an API key | `second_unlock.go` | reviewer | secondfactor_coherence F2 |
| M15 | SecondFactor branch: D108-C not enforced when enabling a capability or a role | capabilities and roles "disabled" routes | reviewer; owner's question | secondfactor_coherence F1 |

## 4. Medium, data safety

| # | Finding | Where | State | Source |
|---|---|---|---|---|
| M20 | A users-scope restore commits the store, resealed with the backup's key, before `opaque.key` is renamed into place; a crash, power cut or failed rename between loses every sealed secret and password sign-in, undetected at start | `serverbackup/restore.go:525-544` | confirmed (order); the durability argument is the reviewer's | store_data-safety F1, server_data-safety F2 |
| M21 | A backup without `opaque.key` passes the payload check; restored with users, every live secret is resealed with a random key that is then deleted | `serverbackup/files.go:121`, `store/opaque.go:95-114` | confirmed (check and key creation); needs an uploaded or hand-made backup | store_data-safety F2 |
| M22 | A server restore and an update can start together | `server/serverrestore.go:227-249`, `update_api.go:622-687` | reviewer | server_data-safety F1 |
| M23 | The update helper's 2-minute health wait can roll back while the new binary still migrates | update helper | reviewer | server_data-safety F3, tools_data-safety F1 |
| M24 | A Cube restore runs without the structure lock | `server/restore_api.go:518` | confirmed (no `lockStructure` in the file) | server_data-safety F4, server_coherence F1 |
| M25 | CLI commands of a newer binary migrate the store under a running older serve | `store.Open` takes no lock | reviewer | server_data-safety F5 |
| M26 | Deleting the last server-backup key silently turns off every backup, the pre-update one included | serverbackups | reviewer | server_data-safety F6 |
| M27 | Hiding a room deletes its `rooms` row: `room_uid` and virtual WT settings are lost | `server/vwt.go:65-93`, `store/rooms.go:85-129` | confirmed (`VisibleRooms` passed to `SyncRooms`) | server_data-safety F7; Apartments data-safety F1 is its consequence there |
| M28 | Structure writes use the metadata read before their radio half; a proxy client's write in between is lost | config_api, cubeio | reviewer | cube_data-safety F5 |
| M29 | A proxied multi-part metadata write leaves the snapshot on the old list | proxy | reviewer; needs the test Cube | cube_data-safety F6 |
| M30 | A move's radio halves stay queued when the request ends and run later, unlocked | `config_api.go` moveDevice | reviewer | cube_data-safety F11 |
| M31 | The reboot guard ignores a running structure change or restore | cube_reboot | reviewer | cube_data-safety F8 |
| M32 | A restore's room move is split over two option groups; restore moves send link radiograms to hidden devices | `backup/plan.go` | reviewer | cube_data-safety F2, F3 |
| M33 | A reply that comes after its timeout answers the next command expecting that type | `cubelan/client.go:1036`, `:776-810` | confirmed by reading (pending matched by type alone); the reviewer's probe showed it on the fake Cube | cube_coherence F2 |
| M34 | With virtual WTs on, a client's move of one re-groups the real WT | `proxy/virtual.go:211-227` | reviewer | cube_coherence F3 |
| M35 | The programme's If-Match is checked, not held | `server/config_api.go:1187`, `:1233` | reviewer ("verified") | server_coherence F2 |
| M36 | UI: a Cube switch during House or Copy writes the other Cube's rooms | `House.tsx:164-189`, `configuration.ts:534-556` | reviewer | ui_data-safety F1 |
| M37 | UI: the backup-target and provider forms send unchanged fields at the values last read | `Targets.tsx:215-224`, `Providers.tsx:79-94` | reviewer | ui_data-safety F2 |
| M38 | App: a login, token or gone file that does not parse is replaced by the next write | LoginStore and siblings | reviewer | app F3 |
| M39 | main only: setting the Cube's clock does not check that the server's own clock is synchronised | clock route and warning | reviewer | main_data-safety F1 |
| M40 | Bootstrap cannot take back a settings-file token whose key row was revoked | `store/bootstrap.go` | reviewer | store_coherence F1 |
| M41 | `RenameUser` gives an integration's user a password | store users | reviewer | store_coherence F2 |
| M42 | Restore's `loadInfo` and `missing` skip `rows.Err()` | `store/restore.go` | reviewer | store_coherence F3 |
| M43 | Apartments: a hidden device alone in its room loses its room before it is replaced | `vwt.go:75`, `rooms.go:110`, `devices.go:291` | reviewer | apartments_data-safety F1 |
| M44 | Apartments: a change line about a device is stored without room and device life; Block 12's scoped log would hide it | `server/audit.go` logChange | reviewer | apartments_coherence F1 |

## 5. Medium, tests and surveys

- **No test proves the reconnect backoff, the duty-cycle hold's re-read,
  or queue priority**:
  with each removed or reversed,
  the Cube path's packages pass (mutation runs through an overlay).
  REVIEW_cube_test-accuracy F1, F2, F4.
- **The fake Cube carries out setpoint commands a real Cube discards**
  (to a room member directly; rooms whose members have no valid state).
  cube_test-accuracy F3.
- **Authorization tests**:
  no test refuses a non-owner the owner's keys,
  nor the owner-only routes to an integration acting for the owner;
  the https check that stands in for the id_token's signature is never
  exercised. server_test-accuracy F1 to F3.
- **Every test store shares node.id and tenant.id**, so the "another box"
  restore tests cannot fail on an identity mix-up. store_test-accuracy F1.
- **UI**:
  room deletion has no UI test;
  the week programme's save is tested against stubs only;
  stubs are not checked against the OpenAPI;
  the Go guard regexes miss several spellings. ui_test-accuracy F1 to F6.
- **App**:
  `Bridge.kt` and `MainActivity.kt` have no unit test;
  the tests rebuild the Bridge's callbacks by hand and have drifted;
  the Android 8 to 10 branches run nowhere. app_tests F1 to F3.
- **Coverage gaps by risk**:
  update Swap/Rollback/Stage failures, `runRestore` and `runBackup` at 0 %,
  restore refusals and the CASCADE / SET NULL arms of the restore's repair,
  migration and downgrade failure branches, the proxy's "command failed" reply,
  parsers on short input.
  REVIEW_*_coverage.
- **Redundancy**:
  about 25 list functions in the store share one body (nil versus empty slice
  already differs);
  about 26 handlers decode the body by hand in five variants (14 refuse unknown
  fields, 12 do not); six name-limit checks with six codes;
  protocol bytes built by hand in `proxy/virtual.go` and `fakecube/apply.go`;
  two `CubePort` constants and four "add port" copies (two break on bare IPv6);
  stale `.part` cleanup three times with differing rules;
  the "keep until expiry, sweep when full" map about nine times.
  REVIEW_*_redundancy.
- **Docs**:
  `docs/homeassistant.md:63-70` tells the reader to create a user of role
  `integration`, which the API refuses;
  README and packaging/README say an update from the UI needs
  `MASSIMO_API_TOKEN`; help text still names `MASSIMO_CUBE_KEY` and `_IV`;
  `docs/testing-writes.md` names a site's rooms and device addresses (file:line
  in REVIEW_cube_docs; none repeated here);
  `CONTRIBUTING.md` is cited and does not exist; `docs/design.md` is stale.
  REVIEW_*_docs, REVIEW_docs_coherence.
- **CI scripts**:
  three places read a failed `gh` call as "nothing there" (`release.yml:612`,
  `:691`, `packaging/site/build.sh:125`);
  `install -remove -purge` ignores a failed stop before deleting the data
  directory. tools_coherence F1, F2, F11, F12.

Low findings (about 110) are in the reviewers' files and are not repeated.

## 6. Second pass

Five Opus reviewers took the security and data-safety areas the first pass left
unread.
Their files: `REVIEW_store_security_pass2.md`,
`REVIEW_store_data-safety_pass2.md`, `REVIEW_server_data-safety_pass2.md`,
`REVIEW_cube_security_pass2.md`, `REVIEW_main_app-keybinding_security.md`.

High, main only:

- **H9.
  A phone-bound key can make new keys without the password.**
  `asks` returns nil for `askMake` when the caller is an API key
  (`internal/server/asks.go:174` on main);
  `postToken` (`users_api.go:1298-1304`) refuses no bound bearer (`key_bound` is
  used on two other routes); `asks_test.go:221` asserts "a key makes a key".
  A copy of the bound key plus one proof makes an unbound key.
  Confirmed on `origin/main`.
  Fix: refuse it with `409 key_bound`.
  Source: main_app-keybinding F1.
- **H10.
  H6 and H7 hold on main, and the binding does not narrow H6.**
  A fingerprint opening at an `http://` LAN address posts the bound key itself
  with a live proof to the impostor (`Bridge.kt:711` to `ServerApi.kt:221` on
  main), which also sets the phone's clock for that origin from its own `Date`.
  Reviewer; not re-read here.
  It corrects main_security F2.
  Source: main_app-keybinding F2.

Medium:

| # | Finding | Where | State | Source |
|---|---|---|---|---|
| M50 | A restore from the catalogue opens whatever file sits at the copy's path: no compare of the manifest's uuid or of the catalogued SHA-256; `ScanTarget` re-points a catalogued backup to any target file carrying its uuid. Whoever can write to a remote target rolls a restore back to an older backup. Widens M6; one fix closes both | `serverbackup/catalogue.go:799` (openCopy), `:943`, `restore.go:221` | confirmed (openCopy and the restore's open: no compare) | store_security_pass2 F2 |
| M51 | Push subscriptions: no per-user cap, any http(s) host, loopback and LAN included; endpoints that never answer hold the 8 delivery slots and delay every other user's pushes | `store/push.go:107`, `server/push_api.go:204`, `push/push.go:84` | reviewer | store_security_pass2 F1 |
| M52 | A target that holds another box's backups puts them into this box's retention: this box's prune deletes the other box's backups, pinned ones included | `serverbackup/catalogue.go:943-991`, `:872-926`, `keep.go:69-120` | reviewer ("traced end to end") | store_data-safety_pass2 F1 |
| M53 | The room checks' automatic re-send has no `Wanted` check: it can put back an older state over a newer setpoint or a change at the wall | `server/drift.go` (resendRoom) | reviewer | server_data-safety_pass2 F1 |
| M54 | Setpoint, lock and configuration writes wait 2 minutes and never withdraw the command: the API answers 502 and the row says `failed`, but the radio command is still sent later, unfollowed | `server/server.go:2311`, `:2184`, `config_api.go:116`, `:952` | reviewer | server_data-safety_pass2 F2 |
| M55 | Block 8's re-send checks "changed" only on members that had shown the first write; in a room with one RT or WT a hand change is overwritten | `server/resend.go` | reviewer | server_data-safety_pass2 F3 |
| M56 | An unconfirmed write never expires and keeps its room "confirming": the room checks skip the room, which reads as "in step" | confirm, drift | reviewer | server_data-safety_pass2 F4 |
| M57 | `PUT /api/v1/cubes/{sn}` takes any host:port as a Cube's address; `cubes` is in the integration ceiling: port scan with banner bytes in the log, or a hostile Cube swapped in (which brings H1) | cubes_api; `auth.go:90` (ceiling holds `cubes`: confirmed) | reviewer for the rest | cube_security_pass2 F10 |
| M58 | An integration request's "seen on the LAN" badge and pre-selected "attach" rest on an `instance_id` the requester chooses | integrations | reviewer | cube_security_pass2 F1 |

The second pass also read every migration (0001 to 0026, 0100 to 0109,
up and down) in full and found them sound,
one doc wording aside (store_data-safety_pass2 F5:
the 0103 down part also drops every backup key and target,
which `docs/store.md` does not say).

### Third pass

Four Opus reviewers, 15:56 to 16:08: the server handlers nobody had read,
the UI's sign-in and connect scripts, the workflows and install code,
and the second factor, OIDC and new UI code on main.
No high finding.
Files: `REVIEW_server_unread-handlers_pass3.md`,
`REVIEW_ui_signin-connect_pass3.md`, `REVIEW_tools_ci-install_pass3.md`,
`REVIEW_main_second-factor-oidc-ui_pass3.md`.

| # | Finding | Where | State | Source |
|---|---|---|---|---|
| M60 | App: adding a "new" server whose probe answers with a saved server's node rewrites that server's address, replaces its pinned certificate after a sheet shown as a first trust, and drops its kept login; over http one tap, no sheet. Reaches https-pinned servers, which H6 and H7 do not | `server/ui/connect.js:1893-1904` (saveNew) | confirmed (the known server is saved with the new address, then `bridge.trust`); the sheet's wording is the reviewer's | ui_signin-connect_pass3 F1 |
| M61 | UI: a failed programme read is shown as a 17 °C all-week programme; Copy then writes it over other rooms' programmes, and Send goes without If-Match | `server/ui/src/rooms/configuration.ts:130` | confirmed (`.catch(() => null)`, then `programmeOf(null)`); the Copy path is the reviewer's | ui_signin-connect_pass3 F2 |
| M62 | macOS: the root update helper runs `/usr/local/bin/massimo`; on an Intel Mac with Homebrew that directory belongs to the Homebrew user | install, launchd helper | reviewer; needs a Mac | tools_ci-install_pass3 F1 |
| M63 | macOS: `massimo install` chowns and chmods by path; its checks refuse symbolic links, not hard links | `internal/install` | reviewer; needs a Mac | tools_ci-install_pass3 F2 |

Low, of note: an open event stream keeps its audit right from connect, so a
user who loses `audit` keeps receiving sign-in lines (server_unread F1); a
waiting reboot and an update do not check each other (F6); the Tested status
is trusted from any run on any SHA (tools_ci-install F7); main only, the
Cube clock route has no server-side cost check and `cubes` is in the
integration ceiling (main_pass3 F1).

Checked and found sound on main by the third pass: TOTP against RFC 6238,
no code taken twice in a window, the second step's brute-force bound,
the pending step's binding, recovery codes, the audit of resets,
no secret in a URL, log or cache, CommonPasswords (nothing leaves the page).
H8's bypass does not exist on main in that form (renewing recovery codes
and turning the factor off both need a code there);
main is wider by decision D23-A instead:
a provider sign-in gets the factor mark.

## 7. Not finished (to continue on the owner's word)

Each reviewer's file lists its own; the areas of weight:

- store: `integrations.go`, `providers.go`, `push.go`, `identity.go`,
  `opaque.go` for coherence; tokens/integrations/users tests for accuracy.
- server: the repair, server-backup, newbox, update, reboot,
  restart and system APIs, discovery, the log files for coherence; drift,
  logalerts, congruence, newbox, proxied tests for accuracy;
  OpenAPI schemas field by field against the Go views.
- Cube path: `cubelan` scan, arp, udp; the proxy's discovery half;
  `docs/cube-protocol.md` beyond 45 %.
- UI: `login.js` and `connect.js` in depth, the CSS, the "keeps a draft" rule.
- app: `AppKey`, `LoginStore`, `Revoker`, `KeysLeft`, `Discovery` line by line;
  the emulator and signing scripts.
- tools: `install.go` in full, nightly, site, caches and platforms workflows,
  the `ci-*.sh` scripts, GitHub settings (required reviewers, tag protection).
- main diff: the OIDC changes, the new UI code for XSS,
  device clock and wakeup code, Dropdowns' placement code,
  most new Go test files.
- SecondFactor: the UI sources, `systemlog.go`, restore of the new tables.
- Apartments: restore of `devices.merged_into` / `replaces_id`,
  a backup from before 0300, docs and OpenAPI against the routes.
- Not done at all: coverage with `-coverpkg` (cubeio's numbers are understated),
  a UI coverage map, a review of maint/0.17 (D1-A).

## 8. Towards a plan (for the owner's PLAN+)

- Released defects (maint/0.18, merged upward): H1 to H7, M1 to M12, M20 to M42,
  M50 to M58.
  One block per group, as the EVAL's Block 4 says.
- main only: H9, H10, M13, M39.
- Other sessions' branches: H8, M14,
  M15 and the REVIEW_secondfactor_* files to "Run AP CommonPasswords,
  then AP SecondFactor for 0.19"; M43,
  M44 and the REVIEW_apartments_* files to "AP Apartments".
  Nothing was sent to either.
- Needs the test Cube before a fix is designed: H5 (`a:`), M29, H2's hold on
  real hardware.

## 9. What has been done (2026-12-11, 16:40 to 20:45)

Added after the review, on the owner's orders of that afternoon.
Sections 1 to 8 stand as written at 16:08 and are not updated;
where they and this section differ, this section holds.

### How it ran

- One fix agent per finding, each in its own worktree and on its own branch
  `claude/review-<finding>`, with a test that fails without the fix.
- Each branch got a focused manual CI run and a review by a second agent.
  A branch judged not solid went back to its fix agent, as often as needed
  (M6 with M50 took seven reviews); a solid one got its pull request.
- The owner merged all 18 pull requests.
  maint/0.18 was then merged up into main; its five conflicts all came from
  these fixes meeting main's newer work, and none went to another session.

### Fixed and merged

| Finding | Pull request | Base |
|---------|--------------|------|
| H1, a proxy client's line has a limit | 665 | maint/0.18 |
| H2, hold and read deadline | 668 | maint/0.18 |
| H3, a Cube restore settles the masters | 671 | maint/0.18 |
| H4, the list repair settles the masters its move concerns | 675 | maint/0.18 |
| H7 with M60, the connect page's address moves | 681 | maint/0.18 |
| H9, a bound key makes no key | 666 | main |
| M1, an open server checks the Host header | 679 | maint/0.18 |
| M4, the register routes limit their body | 663 | maint/0.18 |
| M5, backup keys in the open set-up | 669 | maint/0.18 |
| M6 with M50, a backup's copy is checked before use | 682 | maint/0.18 |
| M7 with M8, a restore undoes no revocation | 674 | maint/0.18 |
| M21, a restore of users needs the OPAQUE key | 670 | maint/0.18 |
| M24, a Cube restore takes the structure lock | 680 | maint/0.18 |
| M27, a hidden room keeps its row | 667 | maint/0.18 |
| M51, the cap on push subscriptions (not its SSRF half) | 677 | maint/0.18 |
| M61, a programme that cannot be read | 672 | maint/0.18 |
| The stale doc and help-text passages | 673 | maint/0.18 |
| The CI scripts that took a failed `gh` call for an empty answer | 664 | maint/0.18 |

Each pull request's text lists what its reviewer left open.

### The owner's decisions

- **H5: closed, no fix.**
  It is the intended behaviour;
  the proxy can be switched off where it is not wanted.
- **M1-names: A.**
  An open server answers its host name's first label only bare,
  under a suffix of `internal/server/private-suffixes.txt`,
  or under a search domain of the box's `/etc/resolv.conf`;
  everything else through `MASSIMO_ALLOWED_HOSTS`.
  The suffix list is a text file of its own, on the owner's word.
- **H7 with M60: http to http.**
  A discovery move to a plain address is allowed where the saved LAN address is
  plain too.
- **H7-move: A.**
  A found address is saved without a tap only for a pinned server moving to an
  https address that shows its own certificate;
  every other move asks in a sheet.
- **Roadmap item 21,** optional: a signed proof of the server for the app,
  which would make that tap unnecessary (pull request 683).
- **maint-reword: A.**
  The merge commits of pull requests 680 and 682 had summaries over 108
  characters, since the forge appends ` (#n)` to the title.
  The last three merge commits of maint/0.18 were made again with shorter
  summaries, the same trees and parents, and pushed with the owner's bypass.

### Choices applied that the owner can still overrule

- M7 with M8: a new box takes all of the backup's keys;
  a running box keeps the keys added since the backup.
- M24: a rename, move, removal or repair asked for during a Cube restore waits,
  and is refused with 503 once its own wait is over.
- M51: a 17th live push subscription is refused.
- M6 with M50: several routes read a backup's copy in full once more,
  and a target's scan reads every file of a known backup.
- H7 with M60: a pinned server whose saved LAN address is plain is asked too,
  since the pin covers only its https address.

### Not fixed

- **Waiting for the owner's decision:**
  - M20, the store commits before `opaque.key` is placed.
  - M33, a late Cube reply is taken for the next command's.
  - The rolling suite's `|| true` in `packaging/site/build.sh`.
  - The battery route's 409, for which no failing test was found.
  - M51's SSRF half.
  - M5's refusal of backup-key and target writes on an open server.
- **Need a design decision:**
  H6 and H10, the app's trust of a LAN address.
  H7's fixes narrow H6 and do not close it.
- **Another session's branch:**
  H8, M14, M15 (SecondFactor) and M43, M44 (Apartments).
  Nothing was sent to either session.
- **Every other medium and low finding** of sections 3 to 6: no agent ran.
- **Section 7** is unchanged: the areas listed there are still unread.

### Not verified

- Nothing ran on a Cube, on a phone or in a browser by hand.
- The French, Italian, Dutch and Polish texts added with H7, M51 and M61
  were not read by a speaker.
- H2's hold on real hardware, as section 8 says.

### Where the rest is

The fix agents' patches and the reviewers' files, one `REVIEW_<branch>.md`
per branch with every round's verdict, are in `GUIDELINES/messages/fixes/`
of the session's worktree.
That directory is not tracked; the pull requests carry the same conclusions.

For the next run: a pull request's title stays within 101 characters,
so that the summary with ` (#n)` stays within 108.
