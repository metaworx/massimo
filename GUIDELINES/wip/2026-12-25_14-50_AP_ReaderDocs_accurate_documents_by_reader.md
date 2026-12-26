# AP ReaderDocs v1.0: Accurate documents by reader

## TL;DR

This plan corrects the published documents and the site on the released lines,
then splits the four reader-facing documents by reader on `main`.

- security, install, stale text, app claims → fixed on `maint/0.19`, merged up
- faults of 0.20 only → fixed on `maint/0.20`
- `README.md`, `packaging/README.md`, `docs/user-manual.md`, `docs/ui.md`
  → `docs/install/`, `docs/use/`, `docs/admin/`
- reference documents → keep their paths
- new start, troubleshooting and contributing pages; site navigation
- checks → links, headings, settings and commands stay right
- the release with the fixes → the session "RELEASES", after Block 5
- open: D3, D5 to D8, D10 to D13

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

## Discussion

### Decisions

Numbers are those of the evaluation of 2026-12-25; D12 and D13 are new here.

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

### Open points

Not answered yet; the plan is built on option A of each.

- **D3. The release notes of 0.19's first alpha (I3).**
  The notes of `v0.20.0-alpha.1` carry nothing of 0.19's security block
  (read on 2026-12-25), so I3 stands and the owner can decide now.
  - **A (recommended).** The owner adds the `[0.19.0-alpha.1]` section
    to the body of `v0.19.0-alpha.2` under "Since 0.18".
    Nothing in git changes.
  - **B.** Publish a release for the tag `v0.19.0-alpha.1`:
    complete history, and a second 0.19 release to explain.
  - **C.** Leave it; the next release's notes say it.
- **D5. The landing page's install blocks.**
  - **A (recommended).** Keep them, made from the fragments
    the install pages use: one source, and the first screen still installs.
  - **B.** Tiles that link into the install pages: shorter, one click more.
- **D6. `CONTRIBUTING.md` (L3).**
  - **A (recommended).** A short one at the root:
    GitHub shows it on every pull request.
  - **B.** Remove the five citations of it.
- **D7. `go.metaworx.ch` (L2).**
  - **A (recommended).** The owner points the name at a redirect to the site:
    this mends installed boxes too.
  - **B.** Change `Homepage` and `Documentation=`
    to `https://massimo.metaworx.ch/`: new installs only.
- **D8. The app host's page (T1).**
  - **A (recommended).** Say what exists: the project's F-Droid repository,
    live; Google Play and F-Droid's own, planned;
    notifications only once the app has them.
  - **B.** A, and drop the privacy text on Firebase and UnifiedPush
    until push ships.
- **D10. What a default approval gives an integration (S5).**
  - **A (recommended).** Correct the text now,
    and take the default as a question of its own,
    with its own plan and tests.
  - **B.** Text only: the page shows what is granted, and the owner approves it.
- **D11. The facts the start page needs (P1, P2).**
  - **A (recommended).** The owner states which Cube firmware
    and which devices count as supported and how far,
    what Massimo writes to a Cube without being asked,
    and the way back to the original software.
    A subagent drafts the list from the code and `docs/cube-protocol.md`.
  - **B.** Write "tested with" only, from the records of the hardware days.
- **D12. The roadmap edit (S1, T14).**
  The contract leaves `docs/roadmap.md` to the coordinating session
  and to a retiring plan's session.
  On 2026-12-25 the owner gave AP DocLeftovers the roadmap edit on `main`
  (its D1-A).
  This plan's edit is on `maint/0.19` and merges up into the same file,
  so two plans would hold it.
  - **A (recommended).** The owner gives this plan the one edit on `maint/0.19`:
    the removal of S1 and the shipped items of T14.
    At the merges the upper line's text wins.
  - **B.** The coordinating session makes it, and S1 and T14 leave this plan.
- **D13. The stubs of `docs/ui.md` and `docs/user-manual.md`.**
  - **A (recommended).** Kept for one release, removed at the next line's work,
    as a roadmap item the owner allows.
  - **B.** Kept for good: they cost two files and keep every old address.

The owner's, outside any block: D3, D7, the clean-up for S1,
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
- Blocks 7 to 15 are pull requests into `main`, in order.
  Block 8 starts when Blocks 1 to 6 have reached `main`.
- Each block carries its own document updates.
  A change to a shipped path has its fragment under `CHANGELOG.d/<line>/`.
- Every commit cites `AP ReaderDocs v1.0, Block <n>`.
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

`docs/user-manual.md` stays for one release as a list of "Moved to" lines
under its headings (D13).
While it exists, the stub stays listed in `docs/fragments/_documents.md`,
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

`docs/ui.md` stays for one release as a list of "Moved to" lines
under its headings (D13).
While it exists, the stub stays listed in `docs/fragments/_documents.md`,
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
5. The README says it describes its own branch and links the released docs;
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
   parses against that command's flags.
2. K5: the UI test writes the screenshots; a release cut refreshes them;
   every image named exists.
3. K7: the Linux install blocks run in a container against the last release.

Verification: the documentation checks;
each check fails once on a planted fault;
the draft pull request's CI is green.

## Proposed commit message

For the plan's registration:

```
chore(aps): +ReaderDocs v1.0

A plan to make the documents say what the code does and to order them by reader, from the evaluation of 2026-12-25 and the owner's decisions of that day.

Key changes:
- AP ReaderDocs v1.0, fifteen blocks: six accuracy blocks on the 0.19 line and upward, then checks, the split of four reader-facing documents and the site on the development line.
- Decisions D1-D, D2-B, D4-A and D9-A taken; D3, D5 to D8 and D10 to D13 open.

File-revision-v1: GUIDELINES/wip/2026-12-25_14-50_AP_ReaderDocs_accurate_documents_by_reader.md::v1.0::2026-12-25::All::Fifteen blocks
Assisted-by: claude-code:claude-fable-5-2
```

## Change History

- **v1.0** (2026-12-25): first revision, from the evaluation of 2026-12-25
  and the owner's D1-D, D2-B, D4-A and D9-A.
