# AP ReaderDocs v1.6: Accurate documents by reader

## TL;DR

This plan corrects the published documents and the site on the released lines,
then splits the four reader-facing documents by reader on `main`,
and orders the names of the commands they describe.

- security, install, stale text, app claims → fixed on `maint/0.19`, merged up
- faults of 0.20 only → fixed on `maint/0.20`
- `README.md`, `packaging/README.md`, `docs/user-manual.md`, `docs/ui.md`
  → `docs/install/`, `docs/use/`, `docs/admin/`
- reference documents → keep their paths
- new start, troubleshooting and contributing pages; site navigation
- checks → links, headings, settings and commands stay right
- command line page: long blocks of text → a heading per command,
  synopsis and flags made from the program
- the release with the fixes → the session "RELEASES", after Block 5
- printed API token, ignored arguments → fixed on the release lines
- Cube commands → `massimo cube …` in 0.21; the rest noun first in 0.22,
  the server's backups → `massimo server …`
- home page → what Massimo is, from the README's opening;
  install text in the install pages only (2026-12-30)
- step two → built on `feat/apartments`, the 0.22 line;
  the plan retires after Block 19 (2026-12-31)
- Blocks 1 to 18 and 20 merged; next: Block 19
- open: none of the decisions since v1.0

### Blocks

1. Housekeeping and test reports leave the published documents
2. Security and privacy statements say what the code does
3. The install steps work as written
4. Stale text and dead links
5. The app's claims
6. Screenshots of the 0.19 web UI
7. Checks for links, cited headings and addresses
8. The install pages leave `README.md`
9. `README.md` becomes a short front page
10. Entry pages, and the document list by reader
11. `packaging/README.md` becomes the maintainer's document
12. The user manual splits
13. `docs/ui.md` splits
14. Site navigation, landing page and versions
15. Checks for commands, screenshots and install steps
16. A command reference made from the program
17. A printed API token and ignored arguments, on the release lines
18. Renaming, step one: the Cube commands form a group
19. Renaming, step two: noun first
20. The home page says what Massimo is

## Discussion

### Decisions

Numbers up to D11 are those of the evaluation of 2026-12-25;
D12 to D34 are this plan's.
The options of D17 to D21, and D23, are set out in the analysis of the names
(Analysis, "The command names").

- **D1-D. Full split of the reader-facing documents only.**
  `README.md`, `packaging/README.md`, `docs/user-manual.md` and `docs/ui.md`
  go into a tree by reader.
  `docs/api-v1.md`, `docs/store.md`, `docs/cube-protocol.md`, `docs/testing.md`
  and the other documents tests read or code cites keep their paths.
  The split runs on `main`, after the accuracy fixes have merged up
  (the owner, 2026-12-25).
  Not taken: A, keep every path and carve sections out;
  B, entry pages only;
  C, split everything.
  Reasons: no shipped program, web UI or app opens a documentation page
  (of the site's addresses only `/add`, `/a` and `/apt` are used);
  about 300 code comments and several Go tests name the reference documents
  by path;
  and a split file breaks the upward merges from four maintenance lines.
- **D2-B. Housekeeping and test reports.**
  S1: the owner first cleans up what the text points at,
  then the text leaves the published roadmap
  and is kept outside the repository.
  S2: `docs/testing-writes.md`, `docs/testing-windows.md`
  and the two reports under `docs/reports/` come off the site's list,
  and the apparently real names and addresses in them become placeholders.
  On `maint/0.19` (the owner, 2026-12-25).
- **D4-A. Fixes start on `maint/0.19`,**
  as the owner's exception to "the lowest line with the fault":
  `maint/0.17` and `maint/0.18` get no documentation fix from this plan.
  A fault that exists only since 0.20 starts on `maint/0.20`.
  Merged upward line by line into `main` (the owner, 2026-12-25).
- **D9-A. The session "RELEASES" cuts the release that carries the fixes,**
  after Blocks 1 to 5 have merged up.
  This plan names no version (the owner, 2026-12-25).

- **S1-A. The owner's clean-up for S1 is done**
  (the owner, 2026-12-25).
- **D3-A. The owner adds the `[0.19.0-alpha.1]` section**
  to the body of `v0.19.0-alpha.2` under "Since 0.18";
  it stays the owner's own step (the owner, 2026-12-26).
- **D5-A, D6-A, D8-A, D10-A, D11-A and D12-A**
  are taken as recommended (the owner, 2026-12-26):
  the landing page keeps its install blocks, made from the fragments;
  a short `CONTRIBUTING.md`;
  the app host's page says what exists;
  the integration's default is described, and changing it is a question of its own;
  the owner stated the start page's facts;
  this plan made the one roadmap edit.
- **D7-B. `Homepage` and `Documentation=`
  name `https://massimo.metaworx.ch/`;**
  `go.metaworx.ch` gets no address (the owner, 2026-12-26).
- **D13-B. The stubs of `docs/ui.md` and `docs/user-manual.md`
  are kept for good** (the owner, 2026-12-26),
  so Blocks 12 and 13 add no roadmap item for their removal.
- **D14-A. Block 5 is the 0.19 pull request alone;**
  T6 and X3 stay with the session "AppPages" (the owner, 2026-12-25).
- **D15-A. "Documents move with the code"
  names the pages under `docs/admin/` for the command line**
  (the owner, 2026-12-26).
- **D16-A. The run NOTE rides with the next block's first pull request;**
  nothing is pushed alone (the owner, 2026-12-28).
  That is Block 11's, the next into `main`.
- **D17-E. The commands are renamed in two steps**
  (the owner, 2026-12-28).
  Step one, in 0.21: the Cube commands form the group `cube`
  (Block 18).
  Step two, in 0.22: the rest goes noun first;
  `tls`, `user`, `maintenance`, `credits`, `version` and `help`
  keep their names, and `store` its database commands
  (D24-D; Block 19).
- **D18-C. An old name works for two minor releases,**
  with a one-line notice on stderr, and is then removed
  (the owner, 2026-12-28):
  `status`, `watch`, `backup`, `restore` and `netconfig`
  work in 0.21 and 0.22 and are gone in 0.23;
  `config`, `link`, `decode`, `fakecube`, `install -remove` (D27-B)
  and the moved `store` commands (D24-D)
  work in 0.22 and 0.23 and are gone in 0.24.
- **D19-A. The names a program calls are frozen,**
  written down and held by a test (the owner, 2026-12-28):
  `serve`, `update`, `restart`, `version`, `install`, `store info`,
  `store downgrade`, `-env` and `-data`.
  They stay for good.
  `serve`, `update`, `restart` and `install` get a second name in step two,
  so these four have two names for good,
  and units and helpers keep the old words.
- **D20-A. The two faults are fixed now, on their own,**
  from the lowest release line that takes fixes;
  the differing help forms go with the renaming
  (the owner, 2026-12-28; Block 17).
- **D21-A. Rename first, then the reference** (the owner, 2026-12-28):
  Block 16 runs after Block 18.
- **D22-A. `serve`, `install` and `update` get a row and a link**
  on the command line page,
  and no generated flag tables on their own pages (the owner, 2026-12-28).
- **D23. `legacy` keeps its name and stays at the top level**
  (the owner, 2026-12-28).
  It is not a developer's command only:
  it is also how someone runs the original software beside Massimo.
  `discover` stays at the top level too (D17-E).

- **D24-D. The server's backups move to the `server` group,
  and `store` keeps the database commands**
  (the owner, 2026-12-28; an option of the owner's own, table in Block 19).
  A backup sits with the thing it is taken of,
  so `cube backup` and `server backup` are a pair;
  the files of a backup get their own words under `server backups`.
  Not taken: A, `store` stays as it is;
  B, `server backup` and the like beside a `store` that keeps them all;
  C, only the commands on files leave `store`.
- **D25-B. Both faults of Block 17 are fixed from `maint/0.17`,
  in one pull request** (the owner, 2026-12-28),
  also the ignored arguments, which are no security fix.
- **D26-A. The six labels say "the network line"**
  (the owner, 2026-12-28; Block 18).
- **D27-B. `install -remove` goes in 0.24,**
  as the other old names do (the owner, 2026-12-28);
  `install` stays frozen.
- **D28-A. Two roadmap items for removing the old names,**
  0.23 for step one's and 0.24 for step two's,
  written when the plan retires (the owner, 2026-12-28).
- **D29-B. The package's `preinst` names `massimo service remove` alone**
  (the owner, 2026-12-28; Block 19).
  On a hand-installed binary older than 0.22
  the hinted line fails as an unknown command.
  Not taken: A, the message names `install -remove` too, for such a binary.
- **D30-A. The NOTE on Blocks 11, 16, 17 and 18
  rode with Block 12's pull request** (the owner).
- **D31-B. The Linux install test is run by hand after a release**
  (the owner, 2026-12-30);
  `docs/releasing.md` has the step, and no workflow runs it.
  Nothing to build.
  Not taken: A, nightly; C, in every pull request's CI;
  D, a workflow of its own after a release.
- **D32-B. The home page says what Massimo is,
  and its top is built from the README's opening through a fragment**
  (the owner, 2026-12-30),
  so the two have one source.
  The install text is in the install pages only;
  the home page has one line per platform that links to its install page,
  and its old anchors keep answering (Block 20).
  It replaces what Block 14 took of D5-A for the landing page's install blocks.
  Not taken: A, the same without the shared fragment;
  C, keep the home page as it is.
- **D33-A. The plan retires after Block 19** (the owner, 2026-12-31),
  which D34-A settles.
  Not taken: B, Block 19 goes into a plan of its own
  and this plan retires now;
  C, Block 19 goes into a roadmap item and this plan retires now.
- **D34-A. Block 19 is built on `feat/apartments`, the 0.22 line,**
  and comes as a pull request into it (the owner, 2026-12-31).
  Not taken: B, it waits until `make freeze 0.21` has moved `main` to 0.22,
  as the plan said.

### Open points

None.

The owner's, outside any block: D3-A's step,
publishing the app host, and whether the default of S5
and the update helper's channel (S10) should change.

The owner's checks, **unverified** here for want of hardware or a platform:
Homebrew on both Mac architectures and the macOS minimum;
the Windows steps (I5, the firewall rule, SmartScreen);
the Pi 1 and armv6 steps;
adding the F-Droid repository on a phone;
app links opening on Android;
I4 and I7 as run commands;
S9 and S10 as run.

### Left open by Block 19

- **For the roadmap item of the 0.24 removal (D28-A):**
  `tools/store-fixture/make.sh` runs `fakecube` and `store backup`
  on `HEAD` too, so the removal changes it.
- **The owner's, at publishing the app host:**
  `packaging/app-host/` serves apps of every server version,
  and servers up to 0.21 know only `massimo link`:
  publish late, or name both.
- **The owner's, in the workflows:** six lines of
  `.github/workflows/platforms.yml` run `fakecube` (four)
  and `install -remove` (two),
  which become `dev fakecube` and `service remove` before 0.24.

### Left open by Blocks 11 to 18

- **Block 18 freezes more than D19-A lists,** which Block 19 keeps:
  `serve -log-process-format` and `serve -proxy`,
  which the launchd job and the formula pass,
  and the refusal text of a store that is too new, which a rollback reads.
- **Block 11 keeps three installed files as they were:**
  two systemd path units and the reboot job for launchd
  still cite `packaging/README.md`,
  whose cited headings keep their "Moved to" lines,
  since `massimo install` compares installed units byte for byte.
- **A new command** needs its entry in `cmd/massimo/commands.go`
  and its section in `docs/admin/cli.md`.
- **Seen in Block 17 and left:**
  `config` and `tls show` print the TLS key's path in their `tls:` line;
  `serve -token= <value>` repeats the typed value in its error;
  `cube` sends a line before it refuses a later unknown flag.
- **Documents:** long stretches stand under one heading
  in the web UI's pages and `docs/ui-internals.md`;
  maintenance mode and its card are said twice;
  `docs/releasing.md` and `docs/admin/updates.md` both describe
  the flavours and the channels;
  "Through the running serve" and the paragraphs on passwords
  in `docs/admin/cli.md` are long;
  the API page's "on this page" lists second-level headings only.
- **Block 14's choices, each the owner's to change:**
  the sidebar is hidden on the landing page below 60rem;
  lists show titles without descriptions;
  the two old-address stubs are built and not listed;
  two marks "(since 0.21)" stand, on the settings run
  and on `massimo maintenance`.
- **The command line page's check refuses** `{push,pull}`, `-- -x`
  and a flag named alone that no command has.
- **Checks:** the command line page's check does not read
  backtick substitution, HTML, indented code in a list,
  or what follows `exec`, `if`, `!`, `doas` or `sudo --user <name>`;
  K4 does not read indented blocks, code spans
  or a fence on a list item's own line;
  CI builds only `main`'s tree with the real converter.
- **The install test fails between releases**
  where a page runs ahead of the last release,
  as the Linux page's `massimo cube status` does;
  arm64 and armv6 blocks run with the amd64 files.
- **Other lines move text by hand** at their next merge of `main`:
  the feature branches of mail, the heat source and the apartments
  in `docs/ui.md`, `docs/user-manual.md` and `docs/app.md`,
  and `maint/0.20` in six lines under "Rooms".
- **Unverified,** for want of a platform or hardware:
  the Windows service, its helpers and the launchd jobs after an update;
  `sudo` with a real service user; Homebrew;
  a screen reader, other browsers and a real phone;
  the command line page as GitHub shows it;
  the failure marks of K4 on a runner;
  the apt line of the site with a real repository;
  the macOS and Windows install blocks;
  the pictures on another machine's fonts;
  the French, Italian, Dutch and Polish label "the network line";
  anything on a real Cube.

### Left open by Blocks 1 to 10

- **The landing page** names eco buttons without the owner's limit
  (shown and kept, not operated): Block 14.
- **The screenshot run** (`tools/ui-test/screenshots.py`):
  its fixed machine answer leaves out the processor count,
  and the redirect address, the log's lines of one time
  and the first automatic backup's row change between runs;
  the pictures are still to compare on `main`: Block 15.
- **Text on its way into `README.md`** from `feat/apartments`,
  `feat/heatsource` and `feat/mail` belongs in `docs/admin/cli.md`:
  the rollback sentence, `units` in the scopes of `store restore`
  and the paragraph on `massimo mail off`: Block 16 names it.
- **The upward merges** are made by the session
  "Organize and plan the LeftOpen analyses";
  the home page line of the packages and units and the 0.20 follow-up
  (the privacy page's push sentence and four menu paths) wait for them.
- **`docs/roadmap.md`:** the error texts of item 8
  and some clauses of item 12 have shipped,
  and it names a "Code signing policy" section that `README.md` lacks.
- **Wording:** `app/core/core.go` places the three intervals
  under System settings;
  System settings' capability list says "thermostats" for RT or WT;
  `docs/proxy.md` on the proxy's serial setting
  does not match its row in the configuration page;
  the install overview offers the server add-on on an Android phone,
  which the start page's hosts do not name (the owner's).
- **`docs/images/`:** a picture only the Windows test report names
  is still copied to the site.
- **Unverified:** every Windows, macOS, Homebrew, apt and Android command
  of the new pages, a whole store downgrade between two releases,
  "Install by hand" under systemd, the changed Homebrew formula,
  the settings run across a restart, the portal exceptions, real removals,
  going back to the original software (the owner's hardware test),
  and the French, Italian, Dutch and Polish settings hint.

## Analysis

Lines are of `origin/maint/0.19`, unless marked 0.20,
read on 2026-12-25 after the freeze of 0.20.
Each fault of the accuracy blocks holds on `maint/0.20` and `main` too,
unless its row says otherwise.
Most hold on 0.17 and 0.18 as well (D4-A leaves them).

T19 is dropped: `maint/0.19` rightly gives bridge contract version 12,
and 0.20 and `main` give 13.
L5 of the evaluation is no finding: relative links and anchors are clean.

How the site takes a change:

- The published alpha pages are built from the newest alpha tag,
  so a fix on a maintenance line reaches them with a release only.
- Each channel's landing page is made from that channel's own commit
  of `packaging/site/index.html`,
  and the site's root is the landing page of the most stable channel.
  The root therefore changes with a release only.
- `/docs/main/` follows `main`.
  `privacy.html` and the F-Droid pages are taken from `main`:
  a change to them is live once it reaches `main`.
- `main`'s `packaging/site/site.py` builds the trees of the older tags too,
  with their own `_documents.md` and `index.html`.

### Security and privacy

| Label | File and line | Wrong | Right |
|---|---|---|---|
| S1 | `docs/roadmap.md:88-97` (0.20: 85-90) | the published roadmap holds a housekeeping list about test boxes, keys and backups | remove after the owner's clean-up; keep it outside the repository |
| S2 | `docs/testing-writes.md:20-22, 68, 92`; `docs/reports/write-test-2026-11-05.md:5, 143-151`; `docs/reports/windows-test-2026-11-05.md:46, 109`; `docs/testing-windows.md`; `docs/api-v1.md:8131` (`main`: 8172) | names, addresses and hosts that look real; one radio address of them in an example of the API document | placeholders; the four test documents off the site's list |
| S3 | `packaging/site/privacy.html:22, 33, 40` (German 57, 68, 75) | the server asks GitHub only on two user actions; the Android app is said to send notifications; "As of 17 December 2026" (0.20: 24 December) | it checks every six hours too; name the night's update, apt and Homebrew, backup targets, OpenID Connect; keep the Web Push the server sends to the push service a browser registered; say that the Android app has no notifications yet; raise the date |
| S4 | `packaging/README.md:2059-2060`; `README.md:414`; `cmd/massimo/install.go:40` | Windows `-purge` removes settings and log | it removes the whole data directory: store, key file, local backups |
| S5 | `docs/homeassistant.md:63-65` | `integration` reads, sets, locks and configures | a default approval grants every capability of the role's ceiling |
| S6 | `docs/api-v1.md:9436, 1174, 2562, 4280, 9299`; `docs/oidc.md:41`; `docs/ui.md:4138`; `docs/api-v1-openapi.yaml:7366`; `err.backup_target_secret_lost` and `providers.secretLost` in the six language files (`en.json:155, 2231`); the server's own texts, below | the key file is `opaque.key` | `identity.key`; a backup holds it only with `-key-in-backups` |
| S7 | `docs/server.md:613-617, 56ff`; `docs/store.md:220, 328-330` | secrets stay out of the store | the store holds them sealed, with the key file beside it |
| S8 | `README.md:308`; `docs/store.md:1114`; `packaging/deb/massimo-update.service:2-3` | account `massimo` | `_massimo` |
| S9 | `README.md:490`; `packaging/README.md:2109` | the Mac binaries are ad-hoc signed | the arm64 one only |
| S10 | `packaging/README.md:1911, 1938`; `packaging/deb/massimo-update.service:5-6` | the helper stays on the box's channel; the rolling key signs nothing an alpha box takes | it follows the request's channel: the newest signed release of any channel |
| S11 | `docs/api-v1.md:8683-8684` | `POST /api/v1/update` needs `MASSIMO_API_TOKEN` | two cases, both said: a server without users refuses it though its other routes are open (`updateBlocked`, `codeUpdateOpen`); once there are users it needs the capability `update` |
| S12 | `docs/proxy.md:354-356` | "no authentication" is the document's last line | say it at the top |
| S13 | `README.md`, `packaging/README.md` (absent); `packaging/deb/postrm:24` | no warning that `-purge` and `apt purge` delete the local server backups | warn |

S3: the paragraph on Firebase and UnifiedPush itself is D8's; with D8-A it stays.
0.20's page has one more section, "The server on the phone",
which the merge keeps.

S6's language files are under `internal/server/ui/i18n/`.
The server's own texts that name the wrong file:
the error texts of `internal/server/errcodes_sbresults.go:43`,
`internal/server/errcodes_passed.go:103`,
`internal/serverbackup/catalogue.go:218`,
`internal/store/factors.go:65` and `internal/store/opaque.go:57`;
the log lines of `internal/server/second_api.go:174`
and `internal/server/setupcode_password.go:86`;
and `tools/ui-test/test_server_backups.py:557`, which quotes one of them.
Without them the API's text and the page's text would differ.
Right as they stand, since they mean the file of the build before:
`docs/api-v1-openapi.yaml:9146, 9312`,
`newBox.keysFrom.backup-opaque` (`en.json:3598`),
`packaging/README.md:1695` and `docs/store.md`'s account of the old file.
`docs/api-v1-openapi.yaml:5778, 6526` are judged one by one:
a restore writes both files.

### Install steps

| Label | File and line | Wrong | Right |
|---|---|---|---|
| I1 | `packaging/README.md:129` | `releases/latest/download/…` answers 404: every release is a pre-release | the tag's address, as `README.md:262` |
| I2 | `docs/reverse-proxy.md:369` | `/usr/local/bin/massimo` after `apt install` | `/usr/bin/massimo` |
| I4 | `packaging/README.md:1666`; `docs/ca.md:87` (also 220, 239) | `massimo tls …` without the service account | `sudo -u _massimo` |
| I5 | `packaging/README.md:2058`; `internal/install/windows.go:175` | `sc start` is `Set-Content` in PowerShell 5.1 | `sc.exe start` |
| I6 | `packaging/README.md:654` | installs a version no longer in the pool; silent on the store | a version that is there, and what a downgrade does to the store |
| I7 | `docs/reverse-proxy.md:302ff` | no `client_max_body_size`: a backup upload meets nginx's 1 MB | set it in the nginx samples |
| I8 | `README.md:282, 390, 502, 611` | every block has `install -settings .env`, which stops without the file | `install`, with `-settings` as the option |
| I9 | `README.md:191, 341` | no macOS minimum, no `.deb` download step, no `gh` version for `attestation` | state the three |
| I10 | `packaging/README.md:1595-1625` | "Install by hand" omits the update helper the unit expects | add it |
| I11 | `packaging/env.template:2, 14, 24, 32` as Homebrew installs it | names a user and commands that do not exist there | true for Homebrew, or made so by the formula |
| I12 | `docs/reverse-proxy.md:365-369` | adds `MASSIMO_TRUSTED_PROXIES` and names no reload | name it |

I3 (the release notes) is no file: see D3.

### Stale text and links

| Label | File and line | Wrong | Right |
|---|---|---|---|
| T1 | `packaging/app-host/index.html:31, 37-39` (German 56, 62-64) | F-Droid repository "planned"; push notifications | D8 |
| T2 | `docs/app.md:3`; `docs/fragments/_documents.md:18`; `docs/ui.md:5109`; `packaging/site/privacy.html:22, 57`; `connect.noBridge` in every language | "Android and iOS" | Android only |
| T3 | `docs/design.md:21-42`, linked at `README.md:8` | the status of 2026-11-05 as today's | mark it dated; the README stops sending new readers there |
| T4 | `README.md:685-692`; `docs/api-v1.md:103-148`; `docs/ca.md:27, 76` | the web UI of an earlier release | today's buttons, menus, languages and settings |
| T5 | `docs/user-manual.md:35, 43, 229`; `docs/ui.md:5131-5145` | the list's ☰ holds "Add server…" and "App settings" | they are page links; "In the apps" agrees with `docs/app.md` |
| T6 | **0.20 only:** `docs/user-manual.md:134-135, 160` | compare the authority's fingerprint when adding a server | the password confirms the server |
| T7 | `README.md:853, 912` | "a later release of the app" | the app does it |
| T8 | `README.md:291`; `packaging/README.md:141, 456`; `cmd/massimo/install.go:73` | install writes the log rotation | it removes an older one |
| T9 | `packaging/README.md:1828, 1574-1593`; `docs/app.md:1083-1087` | the channel selector is to come; the app host is not set up | both exist |
| T10 | `docs/api-v1.md:9447`, 0.19 only | removing devices needs the original software | the API and the web UI do it |
| T11 | `README.md:470`; `docs/update-windows.md:52ff` | sends users to a past design whose "Today" is old | link user text; mark the design dated |
| T12 | `discover.hintFile`, every language | no Windows settings path; sends a user to `README.md` | name the path and a user page |
| T13 | `docs/cube-protocol.md:134-136`; `docs/testing-writes.md:4-9`; `docs/ui-testing.md:20` | writes "never touched a device"; nothing implemented | as the reports and the code have it |
| T14 | `docs/roadmap.md:32-36, 47, 55, 101` (0.20: 95 only) | shipped items listed | remove (D12) |
| T15 | `docs/store.md:3021, 3028`; `README.md:1746` | roles and flags of `user add` incomplete; "every variable has a per-Cube form"; ACME and GitHub token variables absent | complete; only the Cube settings have one |
| T16 | `docs/homeassistant.md:50` | the integration is "not published yet" | the repository is public, without a release |
| T17 | `README.md:1166-1167` | the common-passwords warning reads as part of the backup keys | move it to its paragraph |
| T18 | `docs/screenshots/` | pictures older than the UI | take them again |
| T20 | `docs/store.md:2576` | the new-box page has no key file field | it has one |
| L1 | `README.md:348`; `packaging/README.md:627` | `https://massimo.metaworx.ch/apt/` as a link: 404 | as code, not a link; the released changelog section stays |
| L2 | `packaging/nfpm.yaml:17`; `Documentation=` of the systemd units | `go.metaworx.ch` has no address | D7 |
| L3 | `AGENTS.md:628`; `GUIDELINES/README.md:180`; `GUIDELINES/project/_CONTRACT.md:108`, `CI.md:312, 325`; `config.ini:276` | `CONTRIBUTING.md` does not exist | D6 |
| L4 | `packaging/site/index.html:68, 73, 84, 87, 91, 165`; `docs/fragments/_trust.md:29` | a release's page links to `main`, whose documents now differ | links within the channel |

T14: #915 reworded or removed roadmap items 2, 7 and 9 on `main`
before 0.20 was cut, so 0.20 and `main` list less than 0.19.
T2 and T9: `docs/app.md` of 0.20 differs from 0.19's by about 1,300 lines.

### The app's claims

Paths under `app/android/app/src/main/kotlin/ch/metaworx/massimo/`.

| Label | File and line | Wrong | Right |
|---|---|---|---|
| X1 | `docs/user-manual.md:185` | for a server whose key was taken on trust, trust the box's certificate at home | the app refuses it (`Prober.kt` judge, `ServerStore.kt` trust); remove and add the server again |
| X2 | `docs/user-manual.md:359-362` (0.20: 489-492); `app/README.md:78` (0.20: 79) | plain `http://` works as usual at home, for sign-in by fingerprint too | the kept key is never sent over plain HTTP (`Origins.kt` keyAllowed); a password sign-in works |
| X3 | **0.20 and `main` only:** `docs/api-v1.md:8300-8301` (0.20) | a plain or numbered address "is not asked, and adds the server as before" | an unproven address adds nothing (`ui/src/connect/link.ts`); right on 0.19 |

### Structure

Where the three reading paths break today:

- **A new user:** which hardware is supported (P1), is it safe for the Cube
  and how to go back (P2), what it looks like (P3) are missing or buried;
  the README opens with a dated status and an index of every document (P4);
  the landing page has no navigation and no picture (P5).
- **Someone installing:** the steps are in three places and have drifted (P6):
  the landing page lacks the README's note on a network
  that Windows classes as public;
  no page for HTTPS, backup, uninstall or troubleshooting (P7);
  `docs/ui.md` has no heading before line 736 (P8);
  the settings come before the sections that rely on them (P9).
- **An advanced user:** no full settings reference (P10),
  no API quick start, and "Integration users" far down the API document (P11),
  operator steps sit inside design documents (P12),
  no contributing page (P13), no heading for logs (P14).

P12's steps are `docs/server.md`, "A stolen key" and "One name at home and away",
and `docs/store.md`, "Server backups".
They stay there, since reference documents keep their paths (D1-D):
the admin pages link to them by heading.

No check compares a document with `--help` or with the settings the code reads,
follows a link outside the built pages,
or holds a cited heading (`<document>, "Heading"`) to one that exists.
At least five such citations on `main` name a heading that is not there:
`packaging/README.md, "Versions"` (`packaging/version.sh:3`,
`packaging/next-version.sh:10`, `packaging/version_test.go:142`),
`docs/ui.md, "Settings"` (`tools/ui-test/test_preferences.py:3`),
`docs/ui.md, "Week programme"` (`internal/server/ui/week-program.js:6`)
and `docs/ui.md, "A question shows what it is"`
(`internal/server/ui/src/connect/sheets.tsx:147`).

Code and documents name the four files in many forms:
with straight quotes, with curly ones in the language files,
with Go's escaped quotes, in parentheses, without a comma, as a link,
bare ("see packaging/README.md") and broken over two lines.
On `main`, `packaging/README` stands on about 240 lines,
and a pattern for the plain form finds a third of them.
A bare `README.md` under `tools/` means the file beside it.

`README.md`'s "Server" on `main` is one section of 536 lines (640 to 1175)
without a sub-heading, so its parts are given below by line.

The site's build fails for `main` (`--strict`)
where a document under `docs/` is not listed (`packaging/site/site.py`).
D2-B's four files stay where they are,
since `internal/server/restore_api.go` and `README.md` cite the reports,
so the build needs a list of documents left out on purpose.
A link to one of them then goes to GitHub at that commit.

### The command line page

`docs/admin/cli.md` on `main`, read on 2026-12-28:

- 404 lines under four headings (the title, `store`, `maintenance`, `user`);
  two paragraphs of 85 and 78 lines.
- No section for `decode` or `cube`; `legacy` is in `docs/admin/server.md`,
  "Original software".
- Written by hand, as the help is; no check compares the two.
- The top help, the printed flag lists and the hand-written usage blocks
  of `store`, `user`, `tls`, `maintenance` and `netconfig` differ in form:
  `-h` ends with 0 or 1, `tls -h` is an unknown command,
  `tls show -h` runs `show`, `decode -h` opens a file of that name.
- `serve -h` prints the values in effect as flag defaults,
  the API token among them.
- Flag sets are made in the functions that run the commands,
  about forty of them.
  Those read for this revision parse before they act.
- Other documents cite or link the title "Command line"
  and the headings of `store` and `user` by name or anchor.

### The command names

The commands, their flags, the findings on their names and help,
who calls which name, and the schemes of D17 with a table of old and new names
are in `2026-12-28_18-57_ANALYSIS_ReaderDocs_command_names_v2.md`.
Read again for this revision, on `main`:

- No program on a box was found to call `install`;
  it is frozen by D19-A all the same.
- The callers of the frozen names pass flags with them:
  `serve -listen -log -update-request -update-status`,
  `update -request -status -restart -health`,
  `restart -service`, `store downgrade -to`;
  `update` reads the schema version from the text of `store info`
  and the version from that of `version`.
- `backup`, `restore`, `watch`, `status`, `config`, `discover`, `install`,
  `legacy`, `update` and `fakecube` check nothing of what is left over,
  on `main` and on `maint/0.17` to `maint/0.20`;
  `decode` ignores a second file, `tls show` and `version` what follows.
- `serve -h` prints the API token's variable as the default of `-token`
  on each of those lines.

### Other plans

- **AP DocLeftovers** (another session's, on `maint/0.19`)
  corrects released documents and `docs/roadmap.md`.
  Both plans touch `docs/api-v1.md`, `docs/api-v1-openapi.yaml`, `docs/ui.md`,
  `docs/store.md`, `docs/cube-protocol.md`, `docs/proxy.md`,
  `packaging/README.md` and `docs/roadmap.md`,
  and both regenerate `internal/server/ui/src/api.d.ts` from the OpenAPI file:
  whoever merges second runs `make api-types` again.
  In `docs/proxy.md` it changes lines 219-220 and this plan lines 354-356,
  and `.github/workflows/release.yml`, which it edits, cites
  `README.md`, "Installing", a heading that stays.
  This plan leaves its passages alone.
  Its roadmap work on `main` and #915 remove some of T14 there (D12).
- **"AppPages"** corrects on `main`, on its own branch,
  `docs/user-manual.md` ("How the app knows a server", "Info",
  "Not encrypted") and `tools/app-phone/README.md`;
  #907 changes other paragraphs of the manual.
  At the upward merges its text is kept on `main`.
  Block 12 starts after its pull request has merged.
- **`feat/apartments`, `feat/heatsource`, `feat/mail`**
  edit `docs/ui.md`, `docs/api-v1.md` and `docs/user-manual.md`
  (several hundred lines each), and `README.md` and `packaging/README.md` too.
  Each split, Blocks 8, 9, 11, 12 and 13, is announced to those sessions' owner
  before it starts.
  Block 13 is the last split, and the owner says when.
- **`feat/0.21`** is being merged into `main` and deleted.
  The splits start from `main` after it.

## Implementation Plan

### How the plan runs

- Blocks 1 to 6 are one pull request each into `maint/0.19`,
  from a branch not named `maint/*`,
  then merged upward with `merge:` commits, `maint/0.20`, then `main`.
  Block 5 has a second pull request into `maint/0.20`.
- The first step of each reads its findings again on the target line.
  Each pull request says which lines were checked.
- Blocks 7 to 16, 18 and 20 are pull requests into `main`,
  Block 19 into `feat/apartments` (D34-A);
  Block 17 goes into release lines and is merged up.
  Block 8 starts when Blocks 1 to 6 have reached `main`.
- The order of the open blocks:

  | Order | Block | Waits for |
  |---|---|---|
  | 1 | Block 17, the two faults | nothing |
  | 2 | Block 11, the maintainer's document | nothing |
  | 3 | Block 18, renaming step one, for 0.21 | Block 17 in `main`; Block 11, so that moved text is changed once |
  | 4 | Block 16, the command reference | Blocks 11 and 18 |
  | 5 | Block 15, the checks | Block 16 |
  | 6 | Block 19, renaming step two, for 0.22 | `feat/apartments`, Block 16 |
  | - | Block 20, the home page | Block 14; not Block 19 |

  Blocks 12 to 14 run in that order among themselves,
  and neither wait for Blocks 15 to 19 nor hold them.
- Each block carries its own document updates.
  A change to a shipped path has its fragment under `CHANGELOG.d/<line>/`.
- Every commit cites `AP ReaderDocs v<X.Y>, Block <n>`,
  the revision current when the block ran.
- **The documentation checks,** which every Verification names:
  `GUIDELINES/shared/tools/check`;
  the site, as CI's Site job builds it,
  `packaging/site/build.sh --out <tmp> --ref main=HEAD --no-apt --no-fdroid`
  (`site.py … --strict` and `site.py check`);
  and, at `nice -n 10` with `MASSIMO_ENV_FILE=/dev/null`,
  `go test ./tools/identifiers/`
  and the Go tests that read a touched document:
  `openapi_test.go`, `asks_routes_test.go`, `errcodes_test.go`
  and `radiogram_test.go`;
  `go test ./tools/ui-test/idioms/` for `docs/ui-testing.md`;
  `go test ./tools/apitypes/` where the OpenAPI file changed.
  The whole suite runs on CI through a draft pull request.

### Block 1: Housekeeping and test reports leave the published documents

Into `maint/0.19`. Covers S1, S2.

Steps:

1. Ask the owner whether the clean-up for S1 is done, and D12.
   Without both, S1 waits and S2 goes alone.
2. Remove roadmap item 13 whole; leave the numbers as they are.
3. Replace the names, addresses and hosts at S2's lines by placeholders
   (`KEQ0000000`, `0a0101`, example hosts),
   the radio address in `docs/api-v1.md` among them;
   read the four test documents through for more.
4. Take the four test documents off `docs/fragments/_documents.md`;
   give `packaging/site/site.py` a named list of documents left unlisted
   on purpose, which `--strict` accepts;
   correct the sentences that say every document under `docs/` is listed
   (`site.py`'s own description, the opening of `_documents.md`,
   `packaging/README.md`, "The site");
   run `sync-docs.sh`.
5. At the upward merges, remove the same text from 0.20's shorter item.

Verification: the documentation checks;
the built `main` tree has no page of the four test documents;
a `git grep` for each replaced value, over the four test documents
and `docs/api-v1.md`, finds nothing.
Values of the same shape stay elsewhere on purpose:
an example LAN address in `cmd/massimo/legacy.go`, `legacy_test.go`
and `tools/ui-test/test_connect.py`,
and room names and radio addresses in the fixtures of the Go tests.

### Block 2: Security and privacy statements say what the code does

Into `maint/0.19`. Covers S3 to S13.

Steps:

1. Correct the privacy page, in English and German (S3):
   add what the server reaches, keep its Web Push to browsers,
   say that the Android app has no notifications yet,
   leave the paragraph on Firebase and UnifiedPush (D8),
   and raise the "As of" date in both languages.
   At the merge into `maint/0.20`, keep that line's section on the phone's
   server, and its date where it is the later one.
2. Say what `-purge` deletes, on Windows and Linux (S4, S13),
   the help text included.
3. Name the integration's full default (S5, D10-A).
4. Replace `opaque.key` where the key file is meant (S6):
   in the documents, the OpenAPI file, the two keys of all six language files,
   the server's error texts and log lines, and the UI test that quotes one;
   `make api-types`.
   Keep the old name at the places the Analysis lists as right.
5. Correct S7 to S12.
   S8 and S10 change the same comment of the update service.
   Read the handler before S11, and say both of its cases.

Verification: the documentation checks;
`go test` over `./internal/server/`, `./internal/serverbackup/`,
`./internal/store/`, `./cmd/massimo/` and `./tools/apitypes/`;
`tools/ui-test/test_server_backups.py`
and each other UI test file that asserts a changed text.

### Block 3: The install steps work as written

Into `maint/0.19`. Covers I1, I2, I4 to I12.

Steps:

1. Correct the steps of the table, the `-no-start` message included (I5).
2. For I11, correct the template or let the formula write the true lines;
   read `packaging/homebrew/massimo.rb.in` first.
3. Run the Linux commands that need no hardware in a container
   (I1, I2, I4, I8, the `.deb` step of I9).
4. Mark what stays unverified: I5, I9's macOS minimum, I11 on a Mac.

Verification: the documentation checks;
`go test ./internal/install/ ./cmd/massimo/ ./packaging/`
(the last for the formula's render test);
each corrected download address answers a `HEAD` request.

### Block 4: Stale text and dead links

Into `maint/0.19`. Covers T1 to T5, T7 to T17, T20, L1, L2.

Steps:

1. Correct T1 to T5, T7 to T9, T11 to T17, T20 and L1.
   T14 needs D12.
   T1 goes live only when the owner publishes the app host.
2. T10, on 0.19 only: at the merge into `maint/0.20`
   keep that line's rewritten section.
3. T14 at the upward merges: the upper line's text is kept,
   and only an item still listed there is removed.
4. T2 and T9 in `docs/app.md` at the upward merges:
   the upper line's text is kept, and the correction is made in it.
5. L2: with D7-A, check that the name answers once the owner has set it.

Verification: the documentation checks;
`go test ./internal/server/` for the language files,
`./cmd/massimo/` for T8 and `./tools/ui-test/idioms/` for T13.

### Block 5: The app's claims

Into `maint/0.19` for X1 and X2,
and a second pull request into `maint/0.20` for T6 and X3.

Steps:

1. X1 and X2 on `maint/0.19`, carried into 0.20's wording at its merge.
2. On `maint/0.20`: T6, and X3 in `docs/api-v1.md`.
3. "AppPages" corrects X1, X2 and T6 on `main` on its own branch:
   at the merge into `main`, keep main's text.
   Whether it also covers X3 on `main` is not known:
   where it has, main's text is kept there.

Verification: the documentation checks;
each app claim read against the Kotlin or TypeScript line it rests on.

**After this block has merged up:**
tell the session "RELEASES" that the fixes of Blocks 1 to 5
are on the lines (D9-A).

### Block 6: Screenshots of the 0.19 web UI

Into `maint/0.19`. Covers T18.

Steps:

1. Take the committed set again from the 0.19 UI against the fake Cube,
   by the UI suite's screenshot run, names unchanged.
2. Look at every picture, and remove one no document names.
3. At the upward merges, take again a page that differs on the upper line.

Verification: the documentation checks;
every image a document names exists.

### Block 7: Checks for links, cited headings and addresses

Into `main`. Covers K1, K2, K6.

Steps:

1. K1: `tools/doccheck/links.py` holds every relative link and anchor
   of every tracked `.md` and site `.html`,
   and refuses `blob/main` in the landing page and fragments
   (its current uses are listed as allowed until Block 14).
2. Correct the citations that name no heading today,
   those the Analysis lists and any other the script finds,
   before the check is switched on.
3. K2: `tools/doccheck/headings.py` holds every cited heading
   in code and documents to a heading that exists.
   It reads the forms the Analysis lists:
   straight, curly and escaped quotes, parentheses, a link before the heading,
   no comma, and a citation over two lines.
   Its description says which forms it does not read.
4. Both run in CI's Guidelines job, as scripts and not Go tests,
   so that a change of documents alone stays a cheap run.
5. K6: one more context in `tools/identifiers` for a radio address in prose.

Verification: the documentation checks;
each script fails once on a planted broken link and a planted wrong heading,
in each form of step 3, and passes without them.

### Block 8: The install pages leave `README.md`

Into `main`. Covers P6 and P7 in part.

Target tree (lines are main's `README.md` of 2026-12-25;
the first step reads them again, since Blocks 2 to 5 change the text):

| New page | What moves into it |
|---|---|
| `docs/install/overview.md` | "Installing", 127-252: platform table, trust, first settings |
| `docs/install/linux.md` | "Linux", 253-356 |
| `docs/install/windows.md` | "Windows", 357-474 |
| `docs/install/macos.md` | "macOS", 475-547 |
| `docs/install/android.md` | "Android", 548-576 |
| `docs/install/source.md` | "From source", 577-639 |

`README.md` keeps a short "Installing" with one command per platform
and a link to each page, because code and documents cite that heading.
Each moved sub-heading keeps a line "Moved to …" for one release.

Steps:

1. Move the text, without rewriting it, then fit the joints.
2. Move the PARTIAL blocks `_trust`, `_first-settings` and `_build` with it,
   and list each new page in `docs/fragments/_documents.md`.
3. Fix the links: `packaging/site/index.html`, links within the moved text,
   and every naming of the file.
   Read each hit of `git grep -n 'README\.md'`
   under `cmd`, `internal`, `app`, `packaging`, `tools`, `docs`, `.github`,
   `GUIDELINES/project` and in `AGENTS.md`,
   and each hit of `git grep -n 'massimo#'`;
   leave a hit that means another directory's README.
   A citation of "Installing" stays true;
   one of a platform's heading or anchor goes to the new page.

Verification: the documentation checks and `tools/doccheck/`;
`sync-docs.sh --check`;
the moved text compared with the old, section by section.

### Block 9: `README.md` becomes a short front page

Into `main`. Covers P4, P7, P9, P10, P12, P14, K3.

Target tree (lines are main's `README.md` of 2026-12-25, read again first):

| New page | What moves into it |
|---|---|
| `docs/admin/server.md` | "Server", 640-675: running it, the routes and roles in brief; 925-1154: logs, restart, reboot, reload and SIGHUP, refresh and poll, a lost Cube, the one client and the proxy on port 62910, the announcement on the LAN with `MASSIMO_ALLOWED_HOSTS`, common passwords; "SHA-1 under `fips140=only`", 1176-1217; "Original software", 1849-1868 |
| `docs/admin/https.md` | "Server", 704-924: the listener and plain HTTP, the TLS modes, the box's certificate and its CA, ACME, HSTS, trusted proxies, the home address |
| `docs/admin/backup.md` | "Server", 1155-1175: the key file; "Moving to a new box", 1218-1246; "A stolen key", 1247-1270 |
| `docs/admin/cli.md` | "Command line", 1288-1498; from "Cube variables": the `massimo store` commands, 1591-1669, and `massimo user`, 1670-1745 |
| `docs/admin/configuration.md` | "Cube variables", 1499-1848, less what `cli.md` takes: how the settings file is read (1499-1590), every setting, variable, flag and default, `-sn` (1767ff); room 255 (1834-1847) beside the `_IGNORE` setting; the OpenID Connect paragraph (1746-1750) as a pointer to `docs/oidc.md` |
| `docs/releasing.md` | "Versions", 1869-1991, and "The release line", 1992-2033 |
| `docs/use/screenshots.md` | "Server", 676-703: the web UI in brief; "Screenshots", 1271-1287 |

`README.md` stays, since GitHub shows it: about 300 lines.
It keeps "Contents", "Features", "Documentation" and "Legal",
gains a pitch and one screenshot,
and has short "Installing", "Server", "Command line", "Cube variables"
and "Versions" sections that point on,
because code and documents cite those headings.
Each moved sub-heading keeps a line "Moved to …" for one release.

Steps:

1. Move the text by the line ranges, without rewriting it,
   then fit the joints and give the parts of "Server" their headings.
2. P12: `docs/admin/backup.md` links to `docs/server.md`, "A stolen key",
   `docs/store.md`, "Server backups",
   and the `massimo store` commands of `docs/admin/cli.md`;
   `docs/admin/https.md` links to `docs/server.md`,
   "One name at home and away".
   The steps themselves stay in the reference documents.
3. List each new page in `docs/fragments/_documents.md`.
4. Fix the links as in Block 8, by the same two greps.
   The settings texts point at `docs/admin/configuration.md`:
   `packaging/env.template:1, 16`
   and `discover.hintFile` in the six language files.
   A citation of a kept heading stays true;
   one of "SHA-1 under `fips140=only`" (`docs/api-v1.md`, twice, by anchor)
   and of any other moved sub-heading goes to the new page.
5. K3: a script in `tools/doccheck/` holds every `MASSIMO_*` the code reads
   to a row in `docs/admin/configuration.md`, and the reverse,
   with a named list of exceptions.

Verification: the documentation checks and `tools/doccheck/`;
`sync-docs.sh --check`;
`go test ./internal/server/` for the language files;
the moved text compared with the old, range by range;
K3's script fails once on a planted setting without a row.

### Block 10: Entry pages, and the document list by reader

Into `main`. Covers P1 to P3, P7, P8 in part, P11, P13, P14, L3.

Steps:

1. `docs/start.md`: what it is, what it needs, supported Cube, devices
   and hosts, screenshots, what is written to the Cube, going back,
   one client at a time, radio duty cycle. Needs D11's facts.
2. `docs/troubleshooting.md`: symptom, check, fix;
   the Cube not found, the one-client limit, the certificate warning,
   a Windows public network, the logs.
3. An uninstall part per platform page, with what `-purge` deletes.
4. At the top of `docs/api-v1.md`: a "Quick start", a key and one request,
   and a short "Integration users" that points at
   "Integrations: /api/v1/integrations"
   and "Acting for an integration's users".
5. `CONTRIBUTING.md` (D6-A): build, tests, where documents live.
6. Regroup `_documents.md`: Start, Use, Run, Reference, How it works,
   Contributing, and a last group for the stubs of moved documents;
   `docs/app.md` under Contributing;
   a dated banner on each design record.

Verification: the documentation checks and `tools/doccheck/`;
each command of the two new pages and the quick start run
against the fake Cube.

### Block 17: A printed API token and ignored arguments, on the release lines

Into release lines, not `main`; merged up (D20-A).
Runs first, and Block 18 waits for it.

From `maint/0.17`, in one pull request for both faults (D25-B),
though the contract gives a line that old a security fix alone:
the owner's decision.
Both faults stand on `maint/0.17` to `maint/0.20` and on `main`.
The upward merge is made by the session that makes the upward merges,
not as a step of this plan;
on each higher line it conflicts in `cmd/massimo/serve.go` only.

What the build found:

- the TLS key's path was printed as the token was, and is fixed with it;
- `tls self-signed` ignored what was left over too, and is included;
- `tls show -h`, which ran `show`, now prints the usage;
- `version -h`, which printed the version, now fails.

Steps:

1. `serve`: the `-token` and `-tls-key` flags take no default
   from the environment into their values.
   Without the flag the token comes from `MASSIMO_API_TOKEN` as before;
   `-h` names the variables and prints no value.
   `-token ""` still means no authentication.
   Read the other defaults of `serve -h` for secrets.
2. Refuse what is left over, before anything is read or done:
   `backup`, `restore`, `watch`, `status`, `config`, `discover`, `install`,
   `legacy`, `update`, `fakecube` and `version` on any argument,
   `tls show` and `tls self-signed` on any, `decode` on a second file;
   on each line, those it has.
   `help <word>` is left to Block 18.
3. The message has the form `netconfig` has already:
   `error: backup: unexpected argument "mybackup.yaml"`, exit 1,
   and names the first one left over.
4. Read every command line of the units, plists, the formula,
   the Windows service and the helpers: each passes flags alone.
5. Fragments of the line: the token's and the key path's under
   `CHANGELOG.d/0.17/Security/`, the arguments' under
   `CHANGELOG.d/0.17/Fixed/`,
   saying that a command line with extra arguments now fails.

What breaks: a script that passed an extra argument,
and so lost every flag after it, ran until now and now ends with 1.
`massimo install remove -dry-run` installed; it now changes nothing.

A commit on a branch whose history does not hold this revision
names the plan's revision commit by its summary line
in place of the block, since `commit-msg.sh` refuses a revision
the branch does not have.

Verification: on each line `go test ./cmd/massimo/ ./packaging/`
and the whole suite on CI;
a test for each command of step 2, with a flag after the extra argument,
that nothing was written, sent or connected;
a test that `serve -h` with a placeholder token and key path
in the environment and in a settings file prints none of them,
and that `serve` still takes both from each;
a test that parses each packaged command line with nothing left over.

Unverified until run: the Windows service and the launchd jobs
on their platforms.

### Block 11: `packaging/README.md` becomes the maintainer's document

Into `main`. Covers P6, P7.

Target tree (lines are main's `packaging/README.md` of 2026-12-25,
read again first):

| Page | What moves into it |
|---|---|
| `docs/install/overview.md` | the introduction's user part: 52-57, the settings file and the Debug level; 68-71, one server per Cube |
| `docs/install/linux.md` | "Download or build", "Preparing a Raspberry Pi 1", "Install with `massimo install`", "Install by hand" |
| `docs/install/debian.md` (new) | "Debian package"; "The apt repository" and "Moving from the old address", their user part, with `_apt-sources` |
| `docs/install/windows.md` | "Windows" |
| `docs/install/macos.md` | "macOS"; "Homebrew", its user part |
| `docs/admin/updates.md` (new) | "Updating", its admin part: 1877-1991, the flavours and the channel a box follows, `massimo update`, "From the web UI"; "Rebooting from the web UI"; "The store", whole |
| `docs/admin/server.md` | "Moving to another network", "Resource use" |

`packaging/README.md` stays, as the maintainer's document:
publishing the apt repository and the formula, both F-Droid repositories,
a release of an older line, the site, the app host and "Learnings";
of "Updating", how a release is made (1866-1876)
and the release keys, deploy keys and rulesets (1992-2014);
and the install internals, which are the introduction's list
of this directory's files that the binary embeds (1-50)
with its notes on `env.template` and line endings (58-66).
Each moved heading keeps a line "Moved to …" for one release.

Steps:

1. Move the text.
   Four sections are shared and are split:
   the introduction, "The apt repository", "Homebrew" and "Updating".
2. Fix the links: the landing page's anchors,
   and every hit of `git grep -n 'packaging/README'`, each one read.
   Shipped texts among them:
   `err.update_managed_apt_source` (curly quotes) and `err.update_no_helper`
   in the six language files;
   `internal/server/blocked.go` and `internal/server/errcodes_cubes.go`;
   `internal/install/install.go` and `darwin.go`;
   `cmd/massimo/install.go` and `update_apt.go`.
   `cmd/massimo/serve_packaged_test.go`
   and `internal/server/update_api_test.go` quote one of them.
   A citation of a section that stays remains true.
3. List the new pages; a message change has its CHANGELOG fragment.

Verification: the documentation checks and `tools/doccheck/`;
`go test ./cmd/massimo/ ./internal/install/ ./internal/server/`;
each UI test file that asserts a changed message;
`packaging/apt/test.sh` and `packaging/fdroid/test.sh` on CI.

### Block 18: Renaming, step one: the Cube commands form a group

Into `main`, for 0.21, before the line is frozen.
Covers D17-E's first step, D18-C and D19-A.
Runs after Blocks 17 and 11.

| Old | New |
|---|---|
| `status` | `cube status` |
| `watch` | `cube watch` |
| `backup` | `cube backup` |
| `restore` | `cube restore` |
| `netconfig` | `cube network` |
| `cube [line…]` | `cube send [line…]`; the bare form stays |

`discover` and `legacy` keep their names.

The dispatch: `cube` followed by a known word is that subcommand,
anything else is a raw line, as today.
Flags follow the subcommand;
a flag before it leaves the raw form.

One place decides the names: a table in `cmd/massimo`
with each command's name, its old names and the release that drops them.
Dispatch, help, the notice and the error hints read it.
An old name does what the new one does, flags and exit code included,
and first prints one line on stderr,
such as `note: "massimo restore" is now "massimo cube restore"`.
Standard output, `-json` included, does not change.
`serve`, `update`, `restart`, `install`, `version`, `store info`
and `store downgrade` never print a notice.

Help, one form for every command and subcommand:
`-h` and `help <command>` print its own usage, end with 0 and run nothing
(`tls -h`, `tls show -h`, `decode -h`, `version -h` and the subcommands
of `store`, `user`, `tls` and `maintenance` among them),
and `help` writes to standard output.
`version -h`, which Block 17 leaves failing, is one of those this mends.
An unknown command or flag stays an error.
The notice and the help name the new names only.

Units, plists, the formula, the Windows service arguments
and the helpers are not touched.
Of the translations only the label of the network line changes (D26-A).

Steps:

1. Add the table and the `cube` group, with the aliases and the notice.
2. Make the help forms alike.
3. Change the hint strings of the program and the line the web UI builds
   (`internal/server/ui/home.js`, and its UI tests),
   and the label of its copy button in all six languages,
   which then says "the network line" (D26-A).
4. Change the documents on `main` to the new names:
   `git grep` for each old name, each hit read,
   the pages under `docs/`, `packaging/README.md`, `README.md`
   and `docs/cube-protocol.md`'s commands among them.
   The older lines' documents keep the old names, which their binaries know;
   text merging up from them is changed at the merge.
   The pages of `packaging/site/` name none of these commands.
5. The test of the frozen names: each command line of the units, plists,
   formula, Windows service arguments, helpers and of
   `internal/update`'s runs of another binary parses against the table,
   uses frozen words alone and no old or new alias,
   and `store info` keeps the line `update` reads.
   `docs/releasing.md` lists the frozen names and their flags.
6. A fragment under `CHANGELOG.d/0.21/Changed/`,
   with the old names and that 0.23 drops them.
7. Tell the owner of `feat/apartments`, `feat/heatsource` and `feat/mail`
   that a command of theirs needs its entry in the table.

Verification: the documentation checks and `tools/doccheck/`;
`go test ./cmd/massimo/ ./packaging/ ./internal/update/`;
`go test ./tools/helpers/`;
the UI tests that assert the network line;
each old and new name run against the fake Cube, outputs compared;
a test that walks every command and subcommand with `-h`.

Unverified until run: rollback.
A script with a new name fails on 0.20;
from the code, `massimo cube backup` there connects to the Cube,
reads its greeting, refuses `backup` as no protocol line and sends nothing,
which holds the Cube's one connection for some seconds.
Also the service and the helpers on Windows, macOS and Homebrew
after an update.

### Block 16: A command reference made from the program

Into `main`, after Blocks 11 and 18 and before Block 15 (D21-A).
Covers P10 for the command line.
The owner, 2026-12-28: the page is not well readable for a human,
with little structure and very large blocks of text,
and the generated reference block is to be added.

The page, `docs/admin/cli.md`:

| Part | Holds | Written |
|---|---|---|
| Overview | a table: command, what it does, what it acts on (a Cube, the server's store, the running service, this computer, the LAN, nothing), where described | generated |
| Global options | the flags before the command | generated table, text by hand |
| "Commands for a Cube: `massimo cube`" | `cube status`, `cube watch`, `cube backup`, `cube restore`, `cube network`, `cube send`; `discover` | the group's heading and one for each |
| "The server's store: `massimo store`" | its subcommands | the group's heading and one for each subcommand or close group |
| "Maintenance mode: `massimo maintenance`" | `on`, `off`, `status` | as above |
| "Users: `massimo user`" | its subcommands | as above |
| Other commands | `link`, `credits`, `decode`, `version` and `help` | a heading each, one for the last two |
| For development | `fakecube` | its behaviour and its HTTP control under sub-headings |

Each command's heading is followed by one line on its purpose,
its synopsis and its flag table (flag, value, default, meaning),
all three generated,
then the explanation, one or two examples and "See also",
written by hand.
`serve`, `restart`, `tls`, `config`, `install`, `update` and `legacy`
have a row of the overview with a link to the page that describes them,
and no second description (D22-A).
`legacy` stands among the commands for everyone,
not under "For development" (D23).
The title and the headings of `store`, `maintenance` and `user`
keep their words, so that citations and anchors hold.

The mechanism:

- Block 18's table of commands and subcommands is extended:
  path, old names, positional arguments, one-line purpose, what it acts on,
  where it is described, and whether it has flags.
  The command list of `massimo help` is printed from it,
  with the text it then has.
- The flags come from the commands' own flag sets:
  each `flag.NewFlagSet` becomes a `newFlagSet` helper that records the set,
  and a test calls each command that has flags with `-h`,
  which registers them and returns before anything acts.
  A command without flags is never called,
  since it has none to register.
- The renderer and the check are Go tests in `cmd/massimo`.
  `make cli-docs` rewrites the page's generated regions,
  each between a `<!-- BEGIN GENERATED … -->`
  and a `<!-- END GENERATED -->` comment.
- Not taken: reading the printed `-h` text,
  which differs in form from command to command
  and has no flag list for a `store` or `user` subcommand;
  a hidden subcommand, which would ship in every binary for the build's use.

The output is the same everywhere:

- It is rendered with every `MASSIMO_*` setting empty
  and no settings file.
  The test fills each setting named in `docs/admin/configuration.md`
  with probe values: a flag whose default changes
  must be declared with its variable,
  and is shown as the variable's name and the built-in default,
  never as a value.
- A default that depends on the platform
  (`restart -service`, `legacy -dir`)
  is shown as a declared text that says so for all platforms.
- No path of the running program appears: examples say `massimo`.
- Commands stand in the table's order, flags by name, lines end with LF.
  A flag with an empty help text is hidden.

Blocks 17 and 18 have by then ended the printed token
and the differing help forms;
the probes of the environment stay as the guard against another such default.

The names are those of step one (D17-E).
After step two the page's store section splits,
the server's backups going to a `server` group (D24-D);
Block 19 regenerates the page.
The old ones stand in one short table of old and new names,
made from the program, and the check accepts them while the program does.
Block 19 keeps the generator and the check,
and redoes the table's paths, the headings of the renamed commands,
the examples and text written by hand, the generated regions
and the anchors the link check then reports.

Steps:

1. Read the page, the commands and the dispatch again on `main`,
   since commands arrive from other plans.
2. Extend the table and add `newFlagSet`; change no command's behaviour.
   Improve a flag's help text where the table would read badly.
3. Restructure the page by hand:
   move the text under the headings, without rewriting it,
   cut long paragraphs at sentence ends and add sub-headings,
   write the examples and "See also",
   and new text for `decode` and `cube`.
4. Add the renderer and `make cli-docs`, and generate the regions.
   A sentence that only repeats a generated line is removed
   and named in the pull request.
5. Add the check, `TestCommandReference` and
   `TestCommandReferenceFaults`, both in `serialTests` with their reason.
   It fails where:
   - a generated region differs from what the program gives,
     or a marker is missing;
   - a case of a dispatch switch of the commands or the global options
     (read from the source) has no entry in the table,
     or an entry has no case;
   - an entry has neither a heading nor an overview row;
   - outside the generated regions, a command line in a code block
     or a code span names a command, a subcommand
     or a flag the program does not have.
     A flag named by itself must be one of some command.
6. Run it in CI's Guidelines job, in the step "Documents",
   after the UI bundle's action:
   `go test -count=1 -run '^TestCommandReference' ./cmd/massimo/`
   with `MASSIMO_ENV_FILE=/dev/null`.
   The Guidelines job, because a change of documents alone
   runs no Vet and test;
   the bundle, because the program embeds it.
   Vet and test runs the same tests where code changed.
7. Documents: `CONTRIBUTING.md`, "Where the documents live",
   and `docs/testing.md` say how to regenerate;
   `GUIDELINES/project/CI.md` describes the step;
   a fragment under `CHANGELOG.d/0.21/Changed/`.
8. Tell the owner of `feat/apartments`, `feat/heatsource` and `feat/mail`
   that a new command needs its table entry and its text in the page,
   and that the check fails their merge until then.

Verification: the documentation checks and `tools/doccheck/`;
`go test ./cmd/massimo/` and `go test ./tools/helpers/`;
`make actionlint`;
the old page compared with the new sentence by sentence,
outside the generated regions, by a throwaway script:
each old sentence is found, or is listed in the pull request
with where it went or why it left;
`TestCommandReferenceFaults` plants a table changed by hand,
a command without an entry, an unknown command, an unknown flag,
a missing marker and a setting's value in a default,
and the check reports each;
`make cli-docs` twice leaves no difference,
also with settings in the environment;
the page read on GitHub and in the built site, at 1100 and 390 px.

Unverified until run: what the step adds to the Guidelines job's time
(its limit is 10 minutes and it keeps no Go cache);
that no command acts before it parses `-h`
(the test requires `flag.ErrHelp` from each and gives an empty data directory);
the output on macOS and Windows.

### Block 12: The user manual splits

Into `main`, after "AppPages"' pull request has merged.
Covers P6 for the app's user.

Target tree (sections of main's `docs/user-manual.md`):

| New page | What moves into it |
|---|---|
| `docs/use/app-servers.md` | the list of servers, its menu, a server's settings, "Another server answers here", "App settings", "Moving between servers", "At home, in a browser" |
| `docs/use/app-trust.md` | "How the app knows a server" |
| `docs/use/app-phone-server.md` | "The server on the phone" |
| `docs/use/app-fingerprint.md` | the login by fingerprint, to "Forgetting a login" |

`docs/user-manual.md` stays for good as a list of "Moved to" lines
under its headings (D13-B).
The stub stays listed in `docs/fragments/_documents.md`,
in the last group, so that the site's old address answers.

Steps:

1. Move the text and list the pages.
2. Fix the links: `_documents.md`, links within the text,
   and every hit of `git grep -n 'user-manual'`.

Verification: the documentation checks and `tools/doccheck/`.

### Block 13: `docs/ui.md` splits

Into `main`, when the owner says, the feature branches' owner told.
Covers P8, T5's duplicate.

Target tree (lines are main's `docs/ui.md`):

| New page | What moves into it |
|---|---|
| `docs/use/web-start.md` | 1-735 (sign-in, first owner, with new headings), "A session taken to the home address" |
| `docs/use/web-basics.md` | menus, questions, toasts, header, "The app is older than the server needs", "In the apps" without what `docs/app.md` holds |
| `docs/use/web-rooms.md` | "Rooms", "Repairs" |
| `docs/use/web-log.md` | "Log" and its sub-sections |
| `docs/use/web-account.md` | "Personal settings" |
| `docs/use/web-system.md` | "Cube settings", "System info" |
| `docs/use/web-settings.md` | "System settings" |
| `docs/use/web-maintenance.md` | "Maintenance" |
| `docs/ui-internals.md` | "How the page is built" to the end |

`docs/ui.md` stays for good as a list of "Moved to" lines
under its headings (D13-B).
The stub stays listed in `docs/fragments/_documents.md`,
in the last group, so that the site's old address answers.
`docs/app.md`, `docs/proxy.md`, `docs/homeassistant.md`, `docs/ca.md`,
`docs/oidc.md`, `docs/reverse-proxy.md` and the reference documents
stay where they are.

Steps:

1. Move the text, add the missing headings, list the pages.
   The web UI's text of `docs/use/screenshots.md` joins `web-start.md`.
2. Fix the links: every hit of `git grep -n 'ui\.md'`
   that means this file (not `docs/ui-testing.md` or another),
   and of `git grep -n 'How the page is built'`;
   the error text of `tools/uibundle/guard.go` and the contract's
   references in `AGENTS.md`'s project file among them.

Verification: the documentation checks and `tools/doccheck/`;
`go -C tools/uibundle test .`, since that directory is a module of its own;
`go test ./tools/helpers/`;
`make ui-check`.

### Block 14: Site navigation, landing page and versions

Into `main`. Covers P3, P5, P6 in part, L4.

Steps:

1. A header on every page and a sidebar from the groups of `_documents.md`,
   "on this page" from the headings.
2. The landing page: one sentence, a screenshot, five features,
   "Will it work with mine?", "Is it safe?", a part per platform,
   the Windows part with the note on a public network,
   the documents by title; its title and description kept by `site.py`.
3. Install blocks from the fragments the install pages use (D5-A),
   the apt `Suites:` line set per channel on both.
4. L4: `site.py` maps the landing page's and `_trust`'s links into the channel;
   drop the allowance of Block 7.
5. The landing page names eco buttons as the start page does:
   shown and kept, not operated.
6. The README says it describes its own branch and links the released docs;
   a newer feature is marked "(since x.y)",
   and `tools/doccheck/` refuses a version above the line's own.

The new landing page reaches `/docs/main/` with the merge
and the site's root with the next release.

Verification: the documentation checks and `tools/doccheck/`;
the changed `site.py` builds the trees of the tags `v0.19.0-alpha.2`
and `v0.20.0-alpha.1`, with their ungrouped `_documents.md`
and their own `index.html`, and `site.py check` passes on them;
the built site viewed at 1100 and 390 px;
`packaging/fdroid/test.sh` still finds its link.

### Block 15: Checks for commands, screenshots and install steps

Into `main`. Covers K4, K5, K7.

Steps:

1. K4: every `massimo <command> -flag` in a fenced block
   parses against that command's flags,
   by Block 16's reading of commands and the table of Blocks 18 and 16,
   old names included while they are accepted.
   Block 16 holds `docs/admin/cli.md`; K4 holds every other document.
2. K5: the UI test writes the screenshots; a release cut refreshes them;
   every image named exists.
   What changes between runs (Discussion, "Left open") is made fixed first.
3. K7: the Linux install blocks run in a container against the last release.

Verification: the documentation checks;
each check fails once on a planted fault;
the draft pull request's CI is green.

### Block 19: Renaming, step two: noun first

Into `feat/apartments`, the 0.22 line (D34-A), for 0.22 (D17-E, D24-D).
The line is 0.22, so that no 0.21 release carries half of it.

| Old | New | Old name |
|---|---|---|
| `serve` | `server run` | for good |
| `config` | `server settings` | gone in 0.24 |
| `link` | `server link` | gone in 0.24 |
| `store backup <file>` | `server backup <file>` | gone in 0.24 |
| `store backup [-target <name>] [-label <text>]` | `server backup [-target <name>] [-label <text>]` | gone in 0.24 |
| `store restore <file\|id>` | `server restore <file\|id>` | gone in 0.24 |
| `store backups` | `server backups` | gone in 0.24 |
| `store push <id> <target>` | `server backups push <id> <target>` | gone in 0.24 |
| `store pull <id> <target>` | `server backups pull <id> <target>` | gone in 0.24 |
| `store inspect <file>` | `server backups inspect <file>` | gone in 0.24 |
| `store decrypt <file>` | `server backups decrypt <file>` | gone in 0.24 |
| `store keygen` | `server backups keygen` | gone in 0.24 |
| `install` | `service install` | for good |
| `install -remove` | `service remove` | gone in 0.24 |
| `update` | `service update` | for good |
| `restart` | `service restart` | for good |
| `decode` | `dev decode` | gone in 0.24 |
| `fakecube` | `dev fakecube` | gone in 0.24 |

`store info`, `store downgrade`, `store migrate` and `store new-key`
keep their names, the first two frozen.
`tls`, `user`, `maintenance`, `credits`, `version`, `help`, `discover`
and `legacy` keep theirs.
Flags and arguments go with their command.
`server backups` alone lists, as `store backups` did;
followed by a known word it is that subcommand.
The frozen words of D19-A work for good and print no notice;
`serve`, `update`, `restart` and `install` then have two names for good.
Units, plists, the formula, the Windows service arguments, the helpers,
and `internal/update`'s calls keep the old words,
so that a rollback finds a binary that knows them.

Every place class it touches:

- the table, dispatch, help and the notices of `cmd/massimo`;
- hint strings in Go, the server's error texts
  that name `store restore` and `store decrypt` among them,
  and the texts the installers and the package's scripts print;
- web UI hints in all six languages, and the UI tests that assert them;
- `packaging/app-host/`, which names `link`
  and changes on its host when the owner publishes it;
- `packaging/site/`: `privacy.html` is published from `main` at once,
  so no page there uses a new name before a release has it;
- `README.md`, `packaging/README.md` and the pages under `docs/`,
  `docs/store.md` and the API document among them,
  the command line page with its headings and generated regions
  (its store section splits, and `make cli-docs` regenerates them)
  and every citation of them; install steps use a new name
  only once a release knows it;
- what names `install -remove` (D27-B), before 0.24 drops it:
  the CI workflows, the Debian package's messages and their tests
  (`packaging/deb/`), and the program's own hint for removing a package;
- the CI workflows and the tools that run the current binary;
  `tools/store-fixture` keeps the old words for older releases.

Steps:

1. Find out whether any program calls a moved name as a command line:
   the backup an update takes first, a unit, a helper,
   the server behind the web UI, CI and the package's scripts.
   **Unverified** until then.
   A name that is called is frozen as `store info` is (D19-A):
   it works for good, prints no notice,
   and its callers keep the old words.
2. Read the places again on `feat/apartments`,
   and add the names to the table.
3. Change the texts by the classes above, `make cli-docs` among them.
4. Move what names `install -remove` to `service remove`:
   the CI workflows, `packaging/deb/` and its tests;
   the `preinst` message names `sudo massimo service remove` alone (D29-B),
   and `packaging/deb/test.sh` expects that line.
5. Extend the frozen-names test where a caller was added since.
6. A fragment under `CHANGELOG.d/0.22/Changed/`,
   with the old names and which release drops which.

What breaks (D29-B): the package refuses to install over a hand install
and hints `sudo massimo service remove`.
That runs the hand-installed binary.
Where it is older than 0.22, the user gets `unknown command "service"`
and the list of its commands, and nothing is removed;
`massimo install -remove` would work there, and the message does not say so.

The removals are not this block's:
the plan's retirement writes two roadmap items,
step one's old names in 0.23 and step two's in 0.24 (D28-A).

Verification: as Block 18's, with the UI tests of each changed text;
`GUIDELINES/shared/tools/check` and the site's build;
`packaging/deb/test.sh` and `packaging/apt/test.sh` on CI;
each moved command run under both names on a store, outputs compared.

Unverified until run: rollback from 0.22 to 0.21 with units in place,
the Windows service, launchd and Homebrew after an update,
and the French, Italian, Dutch and Polish hints by a native speaker.

### Block 20: The home page says what Massimo is

Into `main`. Covers D32-B, P6.

Steps:

1. The README's opening (what Massimo is, "Start here", the status line)
   becomes the fragment `docs/fragments/_opening.md`;
   `sync-docs.sh` writes it into `README.md`
   and into `packaging/site/index.html`,
   and `site.py` leads the home page's `.md` links to the channel's pages.
2. "Features", "Will it work with mine?" and "Is it safe?" stay.
   "Install" becomes one line per platform, each to its install page;
   the trust paragraph, the install commands and the first settings
   leave the home page.
   A sentence no install page holds moves to one first; nothing is dropped.
3. Every `id` of a part that leaves stays on the line that links
   to that part's page; a link to such an anchor in this repository
   goes to the install page.
4. The apt source's suite and the list of published suites
   hold on the install page, per channel.

The new home page reaches `/docs/main/` with the merge
and the site's root with the next release of the first channel built,
since `site.py index` makes the root from that channel's page.

Verification: as Block 14's;
`sync-docs.sh --check`;
the site built with the two older tags beside `main`, and checked;
`packaging/apt/test.sh` on CI, which builds the site without documents;
a comparison of what left the home page with where it now stands.

## Proposed commit message

For this revision:

```
chore(aps): +ReaderDocs v1.6

The owner took D34-A, so Block 19 is built on the 0.22 line at once instead of waiting for main to move to 0.22.

Key changes:
- D33-A and D34-A recorded; the plan retires after Block 19.
- Block 19 goes into feat/apartments.
- What building Block 19 leaves to the retirement and to the owner is listed.
- The TL;DR says that Block 20 is merged and Block 19 is next.
- How the plan runs, its order table and Block 19's step 2 name feat/apartments.
- What building Block 19 leaves to the retirement and to the owner is listed.

File-revision-v1: GUIDELINES/wip/2026-12-25_14-50_AP_ReaderDocs_accurate_documents_by_reader.md::v1.6::2026-12-31::TL;DR, Discussion, Implementation Plan::D33-A, D34-A and what Block 19 leaves open
Assisted-by: claude-code:claude-sonnet-5-6
```

## Change History

- **v1.0** (2026-12-25): first revision, from the evaluation of 2026-12-25
  and the owner's D1-D, D2-B, D4-A and D9-A.
- **v1.1** (2026-12-28): Block 16, the command reference made from the program,
  from the owner's words of 2026-12-28 on `docs/admin/cli.md`;
  D22 open.
  Block 15's K4 reads commands as Block 16 does and leaves it that page,
  so that the two do not hold one page twice.
  Folded in: "NOTE ReaderDocs v1.0: blocks 1 to 6 as run"
  and "NOTE ReaderDocs v1.0: blocks 7 to 10 as run":
  the decisions, D13-B in Blocks 12 and 13,
  Block 14's eco buttons, Block 15's screenshots and what is left open.
- **v1.2** (2026-12-28): the owner's D16-A, D17-E, D18-C, D19-A, D20-A,
  D21-A, D22-A and D23; D24 to D28 open.
  New: Block 17, the two faults; Block 18, renaming step one;
  Block 19, step two.
  Block 16 runs after Block 18, names the Cube commands as the group
  and lists `legacy` for everyone; Block 15 accepts old names
  only while the program does.
  The analysis of the command names added, which the plan rests on.
- **v1.3** (2026-12-28): the owner's D24-D, D25-B, D26-A, D27-B and D28-A;
  D29 open.
  Block 17 is one pull request from `maint/0.17` and records what its build found;
  Block 18 names the label;
  Block 19 moves the server's backups to the `server` group
  and moves what names `install -remove`;
  Block 16 says that Block 19 regenerates its page.
  The analysis has a second version, `_v2`, with the decisions.
- **v1.4** (2026-12-28): the owner's D29-B:
  the `preinst` message names `massimo service remove` alone;
  Block 19 says what breaks by it.
  The analysis does not list D29 and is left as it is.
- **v1.5** (2026-12-30): the owner's D30-A, D31-B and D32-B.
  New: Block 20, the home page says what Massimo is.
  Folded in: "NOTE ReaderDocs v1.4: blocks 11, 16, 17 and 18 as run"
  and "NOTE ReaderDocs v1.4: blocks 12 to 15 as run":
  the decisions and what is left open.
- **v1.6** (2026-12-31): the owner's D33-A and D34-A:
  Block 19 is built on `feat/apartments`, the 0.22 line,
  and the plan retires after it.
