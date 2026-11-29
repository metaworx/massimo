# AP Packaging v1.2: deb, apt, Homebrew, site

## TL;DR

Massimo has packages beside its raw binaries, with one rule:
one owner of the binary per box, recorded by a marker the package ships,
so that `massimo update` defers to apt or brew where they own `/usr/bin/massimo`.
Blocks 1 to 3 and Block 11 are built; Blocks 4 to 10 wait for their
conditions or went to another plan.

- `.deb` by nfpm (amd64, arm64, armhf), the marker, `massimo update` and the
  web UI deferring to apt; the Homebrew tap with `brew services` → built,
  merged 2026-11-06 (Blocks 1 to 3); the apt upgrade 0.10.0 → 0.11.0 checked
  on a Pi (2026-11-08); the tap is published, `Formula/massimo-alpha.rb`
- apt repository → `massimo.metaworx.ch/apt/` (CNAME, Pages domain and HTTPS set
  2026-11-09); the old address works for apt again, the hand edit of the
  sources line stays recommended
- the site's index page and the privacy policy (English,
  German) → `packaging/site/`, built (Block 11);
  contact `massimo@metaworx.ch` (D12)
- Windows signing → D5 stands, unsigned; SignPath waits for reputation (D23-A)
- rpm, MSI, the container, LoxBerry, `.pkg` → each a revision when its
  condition holds (D8); the button's helper → AP AptUpdate
- left for the owner: the ruleset's two Debian checks, the served site and
  `apt update` on a Pi after the next release, `brew install` on a Mac

Rests on
[2026-11-06_13-05_ANALYSIS_Packaging_packages_signing_channels.md](2026-11-06_13-05_ANALYSIS_Packaging_packages_signing_channels.md)
and its addendum
[2026-11-06_13-41_ANALYSIS_Packaging_certum_windows_signing.md](2026-11-06_13-41_ANALYSIS_Packaging_certum_windows_signing.md);
the owner's decisions D1 to D11 are in the Discussion.

### Blocks

1. Deb: nfpm, the maintainer scripts, the derived unit,
   the marker and its readers, `make packages`,
   the packages in the release and the manifest, the container test,
   the documents (built, merged 2026-11-06)
2. Apt: the publishing script, the keyring package,
   the Pages deploy behind the secret, the CI test with a throwaway key,
   the documents and the owner's steps (built, merged 2026-11-06)
3. Homebrew: the formula template with its service block and test,
   the render script, the publish workflow, the macOS CI test,
   the documents (built, merged 2026-11-06)
4. Windows signing: SignPath first, Certum as fallback (waits, D5;
   SignPath waits for reputation, D23-A)
5. Rpm: the package for dnf boxes (waits for a request)
6. MSI and winget: the WiX installer and the manifest (waits for a beta or stable channel)
7. Helper: the web UI's update button running apt or brew (carried over to AP AptUpdate)
8. Container: the image on ghcr.io (waits for a NAS user)
9. LoxBerry: the plugin around the deb (waits for a LoxBerry user)
10. Pkg: the notarized `.pkg` with a cask (waits for Mac users off Homebrew)
11. Site: `massimo.metaworx.ch` on the project's GitHub Pages, the apt
    repository under `/apt/`, the home and privacy pages, the documents;
    the owner's DNS and Pages steps (built, with D12 to D14)

## Discussion

The analysis measured what is there (section 1),
set the rules every option keeps (section 2), weighed the packages,
repositories, signing routes and installers per platform (sections 3 to 5),
GoReleaser against nfpm with steps (section 6),
and put the blocks in order (section 9);
the addendum weighed Certum's three products for Windows.
The owner answered on 2026-11-06 with `PLAN++` and "no special windows signing ATM":

- **D1.**
  nfpm with the Makefile and release.yml as they are;
  GoReleaser's free edition cannot split the build from the signing across jobs,
  and its Homebrew support is casks.
- **D2.**
  The marker: `massimo update` and the web UI show the newer version and the
  manager's command and install nothing;
  the helper running apt or brew is Block 7, later.
- **D3.**
  The apt repository on the project's GitHub Pages, stateless,
  rebuilt from the releases.
- **D4.**
  A new RSA 4096 OpenPGP key with a two-year expiry, made by the owner offline,
  its private half in the `signing` environment,
  its public half in the repository.
- **D5, the owner's.**
  No Windows code signing now: neither SignPath nor Certum.
  Block 4 holds the place; the sign job's signature check comes with it.
- **D6.**
  The MSI and winget wait for a beta or stable channel (Block 6).
- **D7.**
  A tap with a formula built from source and `brew services`;
  bottles later if asked.
- **D8.**
  Blocks 5 to 10 wait for their conditions; the first wave is Blocks 1 to 3.

**Names chosen here**, routine and not decisions of the owner's:
the package `massimo`, the keyring package `massimo-archive-keyring`,
the marker `/usr/share/massimo/packaged` (`share/massimo/packaged` under brew's
prefix; three lines as built: the manager, the upgrade command,
the remove command),
the tap `metaworx/homebrew-massimo` with the formula `massimo-alpha` for the
channel `alpha` and `massimo` for a stable channel, the workflow `publish.yml`,
the site path `https://metaworx.github.io/massimo/apt/`,
the package maintainer the owner's public git identity.

**What the deb starts.**
The service is enabled and started only when `/etc/massimo/env` holds a `MASSIMO_` line,
as `massimo install` does,
so a fresh box is not serving the LAN without a token;
the postinst says what to fill in.

**The settings file is not a conffile.**
`postinst` creates `/etc/massimo/env` from the shipped template when missing
and never touches it afterwards,
so dpkg never asks about a file holding Cube keys;
`apt purge` removes it with the rest.

**Branch and pull request:**
this worktree's branch,
one pull request for the three blocks once the owner signals it,
`origin/main` merged into the branch first, never rebased;
nothing is pushed or opened without a signal.

**Later, as revisions of this plan**,
each from the analysis's section 9 when its condition holds:
Windows code signing (the owner's D5), the rpm (a request),
the WiX installer and winget (a beta or stable channel),
the helper running apt or brew from the button (carried over to AP AptUpdate in v1.1),
the container image on ghcr.io (a NAS user),
the LoxBerry plugin around the deb (Block 1 and a LoxBerry user),
and the notarized `.pkg` (Mac users off Homebrew).

**Who runs it:**
this session, under `PLAN++` for Blocks 1 to 3 with the owner's accounts left out:
no key is made, no secret set, no Pages enabled, no tap repository created;
every step that needs one is written, tested with a throwaway,
and skipped in CI until the secret exists.

**Revision v1.1 (2026-11-09): the site.**
The owner asked for `massimo.metaworx.ch` as the project's address,
with the apt repository under it, while planning the apps (AP MobileApp):
both stores want a privacy policy and a site to link, and an apt source line
should name the project, not GitHub.
Investigated at the TL;DR gate of 2026-11-09 and decided there, as recommended:

- **D9.**
  The site's pages live in `packaging/site/`,
  plain HTML that `publish.sh` copies into the artifact,
  so that `packaging/apt/test.sh` sees the whole site and the deploy stays as it is;
  not rendered from `docs/` by a generator in the workflow.
- **D10.**
  The privacy policy in English and German first,
  the other four languages when the apps' listings need them.
- **D11.**
  This session writes the revision; a session of its own runs Block 11.

What was found, and what it changed: `publish.sh` writes the apt tree to
`<site>/apt/` with an `index.html` beside it already, so the repository is one
level down today and only its base URL changes.
The owner set the domain while this revision was written (2026-11-09):
the CNAME `massimo.metaworx.ch → metaworx.github.io` (GitHub requires the
account's `github.io`, never the repository's address), the custom domain in
the Pages settings, "Enforce HTTPS"; the site answers and serves the suites.
Three Raspberry Pis follow the old address.
GitHub redirects it with the path kept,
but to `http://` first and only then to `https://`,
and apt refuses the first hop ("Redirection from https to 'http://…' is forbidden";
tested with `apt-helper` on 2026-11-09),
so no box on the old address can fetch anything,
a migration in the package's `postinst` would reach nobody,
and the sources line is changed by hand, once per box,
documented for anyone who set a box up before the change.
Block 7, the update button running apt or brew,
is carried over to AP AptUpdate (route 1,
the owner's choice of 2026-11-09 after that session's answer):
one plan and one session own the subject, both halves, apt and brew,
and D2's "installs nothing" ends when that plan's work lands;
the roadmap's item 3 follows.
Blocks 4 to 10 get their headings in the Implementation Plan,
each a line saying what it waits for, so that the blocks keep the numbers the
roadmap and this Discussion use.

**Names chosen in v1.1:**
`packaging/site/` with `index.html` and `privacy.html`;
the branch `claude/packaging-site`.

**Decisions at Block 11's gates of 2026-11-09**
(NOTE Packaging v1.1: block 11 site):

- **D12, the contact:**
  `Martin Rüegg <massimo@metaworx.ch>`, the owner's choice of address,
  on the privacy page, as the package's maintainer in `packaging/nfpm.yaml`
  (the keyring package takes it from there),
  and as `Upstream-Contact` in `packaging/deb/copyright`;
  the two packaging files are outside the block's list.
  Released packages keep the address they were built with.
- **D13-C, one text for the page and the README:**
  the owner asked the guidelines session "CLI scripts libraries"
  (mwx-guidelines) to teach `sync-docs.sh` to fill a `GENERATED PARTIAL` block
  in an HTML document; the request went out on 2026-11-09.
  Until a guidelines release with it reaches Massimo's submodule pin,
  `packaging/site/index.html` is written by hand;
  its links are absolute, as a fragment shared with `README.md` needs them.
  Moving the shared parts into a fragment is a later change.
- **D14-A, Homebrew on the page:**
  the owner made the tap `metaworx/homebrew-massimo` and its deploy key on 2026-11-09;
  the tap holds `Formula/massimo-alpha.rb`.

**Decision of 2026-11-09 on Block 4**
(NOTE Packaging v1.1: signpath waits for reputation),
taken after reading SignPath Foundation's application form; the plan's D5,
no Windows code signing for now, stands:

- **D23-A, the owner's:**
  Windows stays unsigned (D5),
  and the application to SignPath waits until the Reputation field has something
  to name: the site live, with its download and privacy pages;
  a thread or two where MAX! users are (the FHEM, LoxBerry,
  ioBroker and openHAB communities); some stars and links from outside.
  The analysis's fallback holds from the application on:
  declined, or no answer two months after it, then Certum in the cloud.
  The name given in the form should be one a search finds, such as "Massimo,
  a server for eQ-3 MAX!
  Cubes".
- **D23-B, left:**
  Certum's Open Source Code Signing in the Cloud: no reputation test,
  identity only; 49 EUR a year; the owner's name on every dialog;
  the reputation restarting with each yearly certificate;
  "Product is out of stock" again on 2026-11-09.
- **D23-C, left:**
  Azure Artifact Signing: 9.99 USD a month;
  Microsoft's newer quickstart lists Switzerland for organisations
  and individuals only in the US and Canada,
  so it needs metaworx to qualify as an organisation,
  with three years of verifiable history in the analysis's reading.
- **What the form asks** (read at https://signpath.org/apply on 2026-11-09;
  the analysis, section 4.1, had the terms, not the form): Project Name,
  required ("A Google search for this name should clearly identify your
  project": "Massimo" alone finds a clothing brand and a vehicle maker,
  a search with "MAX!
  Cube" and "metaworx" found nothing that day); Reputation,
  required (links or information showing the project is widely used or trusted:
  media coverage, blog posts, download statistics, GitHub insights,
  community discussions); Download URL, optional,
  but the page "must mention that the project uses the SignPath Foundation for
  code signing"; also required: the repository and homepage addresses,
  a tagline, a category, a description, the build system,
  and the applicant's name and e-mail address for a SignPath account;
  the form sits behind a reCAPTCHA.
- **Where Massimo stood** on 2026-11-09:
  the repository created on 2026-11-03, without stars, forks or watchers;
  14 releases with 2,555 asset downloads, many of them the owner's own boxes;
  no third-party mention found; the site live only with the next release.
  The owner judged that an application would be refused,
  and the read of the form agreed.
- **Unsigned meanwhile** costs what `README.md` already says under Windows:
  SmartScreen's "Windows protected your PC" on a double-click in Explorer,
  passed with "Run anyway", and nothing from a console;
  `massimo update` never meets SmartScreen (`docs/update-windows.md`,
  "Defender and SmartScreen").
- Sources, read 2026-11-09: https://signpath.org/apply;
  https://learn.microsoft.com/azure/artifact-signing/quickstart;
  https://shop.certum.eu/open-source-code-signing-on-simplysign.html.

## Analysis

What changes, by file:

| File | Block | Change |
|------|------:|--------|
| `packaging/nfpm.yaml` | 1 | new: the package from `dist/`, expanded from `VERSION`, `NFPM_ARCH`, `BINARY`; depends on adduser and init-system-helpers, recommends logrotate; xz |
| `packaging/deb/preinst`, `postinst`, `prerm`, `postrm` | 1 | new: the hand-install guard; the user, `/etc/massimo`, the settings from the template, enable and start through deb-systemd-helper; stop on remove; purge |
| `packaging/deb/unit.sh` | 1 | new: derives `dist/deb/massimo.service` from the embedded unit (`/usr/bin/massimo`, no `-update-request`), asserting both substitutions |
| `packaging/deb/packaged`, `copyright` | 1 | new: the marker (`apt`, the upgrade command, the remove command); the DEP-5 copyright |
| `packaging/deb/test.sh` | 1 | new: the container test: install, the user and modes, the marker, `install` and `update` refusing, the kept settings, the guard, purge |
| `packaging/env.template`, `embed.go` | 1 | the settings template moves out of `install.go` and is embedded, so the deb ships the same bytes |
| `internal/install/install.go`, `packaged.go`, tests | 1 | `Packaged(root)` reads the marker at its absolute path and beside the binary; `Install` configures only on a packaged box, `Remove` refuses |
| `internal/install/darwin.go` | 1, 3 | `InstallDarwin` and `RemoveDarwin` refuse under brew |
| `cmd/massimo/update.go`, `serve.go` | 1 | `update` refuses on a packaged box (`-check` still reports); `serve` passes the manager to the server |
| `internal/server/update_api.go`, test | 1 | `UpdateOptions.Managed`, the first reason `updateBlocked` gives |
| `Makefile` | 1 | `NFPM`, `DEBVER`, `PACKAGES`, `packages`, `deb-test`; `release` builds them, SHA256SUMS and the manifest cover them |
| `.github/workflows/ci.yml` | 1, 2, 3 | the job Debian package (trixie and bookworm); the apt test; the formula on the macOS job |
| `.github/workflows/release.yml` | 1, 2 | the packages uploaded; the apt publish and Pages deploy behind `MASSIMO_APT_KEY` |
| `.github/workflows/publish.yml` | 3 | new: on `release: published`, the formula rendered and pushed to the tap behind `HOMEBREW_TAP_DEPLOY_KEY` |
| `packaging/apt/publish.sh`, `keyring.nfpm.yaml`, `test.sh` | 2 | new: the pool from the last ten releases per channel or from a directory, apt-ftparchive, InRelease, the keyring deb, the site; the test with a throwaway key in a container |
| `packaging/homebrew/massimo.rb.in`, `render.sh` | 3 | new: the formula template (source build, marker, service, test) and its renderer |
| `packaging/README.md` | 1, 2, 3 | "Debian package", "The apt repository", "Homebrew" |
| `README.md` | 1, 2, 3 | Installing: the apt route and the brew route |
| `docs/api-v1.md`, `docs/api-v1-openapi.yaml` | 1 | `blocked`'s reasons gain the package manager |
| `GUIDELINES/project/CI.md` | 1, 2, 3 | the jobs, the secrets, the release steps; v1.2.0 |
| `CHANGELOG.md` | 1, 2, 3 | a bullet per block under Unreleased |
| `packaging/site/index.html`, `privacy.html` | 11 | new: the home with the install routes, the privacy policy (D9, D10) |
| `packaging/apt/publish.sh`, `test.sh` | 11 | the base URL `https://massimo.metaworx.ch/apt`; the pages copied and the placeholder filled; the test's file list |
| `packaging/README.md`, `README.md` | 11 | the apt snippet's address; "The apt repository" with the domain and the owner's DNS and Pages steps |
| `GUIDELINES/project/CI.md` | 11 | section 6: the site's address and the custom domain |

**What stays:**
the raw binaries and their names (the updater asks for them by name),
`massimo install` on a box without a package,
the update helper and the button there, the manifest's shape (more assets,
same fields), the channel from the tag,
the two-job release with the key in `sign` only,
`make cross` and the CI jobs that exist.

**How the pieces fit:**

- The deb holds the release binary unchanged,
  so the manifest's SHA-256 of `massimo-linux-arm64` is also the SHA-256 of
  `/usr/bin/massimo`;
  `make release` lists the debs in SHA256SUMS and the manifest.
- `Packaged` is read by `install`,
  `update` and `serve` from `/usr/share/massimo/packaged` and from
  `<dir of the binary>/../share/massimo/packaged` (brew's Cellar);
  its three lines give the manager, the upgrade command and the remove command
  (which `massimo install -remove` prints), and the text "managed by apt:
  sudo apt …" is what `updateBlocked` returns first,
  what `massimo update` prints, and what `install` says before configuring only.
- The derived unit is the embedded one with two substitutions,
  made at build time,
  so a change to `massimo.service` reaches the deb on the next build.
- The apt site is derived from the releases:
  the publish script lists them with `gh`, takes the newest ten per channel,
  downloads their debs into `pool/<channel>/` (the site has no state,
  so a release deleted on GitHub leaves the pool at the next release),
  writes `dists/<channel>/` with apt-ftparchive and signs `InRelease`;
  the test feeds it a directory of debs and a throwaway key instead.
- The formula builds from the tag's source tarball with `std_go_args`,
  writes the marker under `share/massimo/`, serves with `brew services`,
  and tests itself by starting `serve` on a loopback port and reading `/healthz`.

**Risks:**

- nfpm's deb version of a `git describe` string (`v0.7.0-alpha.1-3-gabc`) is
  only for local and CI builds; a release has an exact tag.
  The Makefile names the file itself.
- The container test has no systemd:
  `deb-systemd-helper` works without one and `deb-systemd-invoke` does nothing,
  so start and restart are proved on a real box by the owner, not in CI.
- The macOS job's formula build adds Go's compile time to the job (a few minutes).
- The publish script's GitHub listing depends on `gh` and the release being published;
  it runs after `gh release create` in the same job.
- `apt-ftparchive` and `gpg` are on ubuntu-latest;
  nfpm comes through `go run` at a pinned version.

### The site (Block 11)

**GitHub Pages and the domain** (docs.github.com, read 2026-11-09):
a custom subdomain of a project site is a CNAME record at the registrar pointing
at `metaworx.github.io`, "excluding the repository name";
the domain is entered under the repository's Settings → Pages → Custom domain;
GitHub recommends verifying the domain for the account first (a TXT record it names),
so that no other account can claim it; DNS changes take up to 24 hours,
and "Enforce HTTPS" becomes available within 24 hours of that,
with GitHub's certificate.
A site published by a GitHub Actions workflow needs no `CNAME` file,
and one in the artifact is ignored.
A custom domain on this repository alone leaves the account's other project
sites at their `github.io` addresses.

**The apt repository under it.**
`publish.sh` builds `<out>/apt/` and `<out>/index.html`,
the artifact is `site/`, and Pages serves it at the site's root:
`https://metaworx.github.io/massimo/apt/` today,
`https://massimo.metaworx.ch/apt/` with the domain.
The only value that changes is the default of `--base-url`,
which the `massimo.sources` sample and the index page name;
the suites, the pool, the keyring package and `InRelease` are untouched.
The `.sources` snippet in `packaging/README.md` and the README's Linux section follow.
The old address is not dead for browsers but is for apt: GitHub answers
`https://metaworx.github.io/massimo/apt/…` with a 301 to the same path on
`http://massimo.metaworx.ch`, which answers a 301 to `https://`; apt stops at
the first hop and refuses the downgrade.
So every box set up before the change edits its URIs line once:

```bash
sudo sed -i 's#https://metaworx.github.io/massimo/apt#https://massimo.metaworx.ch/apt#' /etc/apt/sources.list.d/massimo.sources && sudo apt update
```

`packaging/README.md` carries that line with the error text a box sees,
so that it is found by searching for it.
No migration in `postinst`: a package can reach only a box that can fetch it,
and the file keeps its name, so AP AptUpdate's helper names the same file.

**The pages.**
`packaging/site/index.html`: what Massimo is, in a paragraph,
and the install routes, each a line with its command or link:
the Debian package and the apt snippet, Homebrew, the Windows installer,
the raw binaries of the release, the apps once they exist;
`packaging/site/privacy.html`: the privacy policy, English then German,
in short sections:
the software runs on the user's own hardware and sends nothing to metaworx;
the apps talk only to the server the user chose;
the site is served by GitHub Pages under GitHub's privacy statement; no cookies,
no analytics; the contact.
Plain HTML, no script, a few CSS rules in the file, readable at 390 px.
`publish.sh` copies `packaging/site/*` into `<out>/` and fills the suites into
the index page's placeholder `{{SUITES}}` in place of writing the page itself;
`packaging/apt/test.sh` checks `index.html`,
`privacy.html` and the placeholder's replacement.
The texts are the owner's to approve at the block's commit gate.

**What the apps take from it**
(AP MobileApp, Blocks 5, 6 and 9):
`https://massimo.metaworx.ch/privacy.html` as the privacy policy of both listings,
`https://massimo.metaworx.ch/` as the site;
`.well-known/` for App Links and universal links is added when those blocks need it,
served as-is by an Actions deployment.

**Risks:**
the domain, the redirect and HTTPS are in place, so nothing waits on DNS;
a box whose owner misses the README's note stays on the old address and sees
apt's error naming the forbidden redirect, which the note quotes;
GitHub's redirect of the old address is observed, not documented,
and may change, which costs nothing once every box names the new address.

## Implementation Plan

Every block ends with the contract's test gate for what it touched:
`MASSIMO_ENV_FILE=/dev/null go test ./...` (`-race` for `internal/server`),
`gofmt -l .` empty, `go vet ./...` for linux, windows and darwin, `make cross`,
`shellcheck` and `bash -n` on every shell script,
and `GUIDELINES/shared/tools/check`.
Nothing reaches a Cube, the owner's boxes,
or the network beyond module and image downloads; no key,
token or real serial is written anywhere.
Each block is one or more functional commits citing `AP Packaging v1.0, Block <n>`,
each with its CHANGELOG bullet.

### Block 1: Deb

1. `packaging/env.template`:
   the Linux settings template moved out of `install.go`,
   embedded in `packaging/embed.go`; `envTemplate()` returns it,
   `darwinEnvTemplate` and `windowsEnvTemplate` keep their replacements.
2. `packaging/deb/unit.sh`:
   writes `$2` from `$1` with `/usr/bin/massimo` for `/usr/local/bin/massimo`
   and without ` -update-request /var/lib/massimo/update-request`,
   a header comment naming the package,
   and fails unless both substitutions matched.
3. `packaging/deb/preinst`:
   on `install`, refuse while `/etc/systemd/system/massimo.service` exists,
   naming `sudo massimo install -remove`.
   `postinst` on `configure`:
   `adduser --system --group --home /var/lib/massimo --no-create-home --shell /usr/sbin/nologin massimo` when missing; `/etc/massimo` 0750 and `/etc/massimo/env` 0600 from `/usr/share/massimo/env.template` when missing, both `massimo:massimo`; `deb-systemd-helper unmask` and `enable`; `systemctl daemon-reload` and `deb-systemd-invoke restart` when systemd runs and the settings hold a `MASSIMO_` line, else a message with the file to fill in and `systemctl start massimo`.
   `prerm` on `remove`: `deb-systemd-invoke stop`, `deb-systemd-helper disable`.
   `postrm` on `purge`: `/etc/massimo`, `/var/lib/massimo`, `/var/log/massimo`,
   `deb-systemd-helper purge`, `deluser --system massimo`.
   All four POSIX sh, shellcheck clean.
4. `packaging/deb/packaged` (`apt`,
   `sudo apt update && sudo apt install massimo`,
   and the remove command on a third line) and `copyright` (DEP-5,
   AGPL-3.0-or-later).
5. `packaging/nfpm.yaml`:
   name, `arch: ${NFPM_ARCH}` (`amd64`, `arm64`, `arm6`),
   `version: ${VERSION}` with the semver schema, maintainer,
   homepage `https://go.metaworx.ch/massimo`, licence, section `net`,
   priority `optional`, depends `adduser`, `init-system-helpers (>= 1.52)`,
   recommends `logrotate`, contents (the binary 0755, the derived unit,
   the logrotate file as config, the marker, the template, the copyright),
   the four scripts, `deb.compression: xz`, `deb.fields.Bugs`.
6. `Makefile`:
   `NFPM ?= go run github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.48.0`,
   `DEBVER` from `VERSION` (`v` dropped, `-` to `~`),
   `PACKAGES` (the three debs), `deb-unit`, `packages` (the unit,
   then nfpm per architecture with `SOURCE_DATE_EPOCH` from the commit),
   `deb-test` (the container test on `debian:trixie-slim`),
   `release: clean cross packages` with SHA256SUMS and the manifest over
   `BINARIES` and `PACKAGES`; `BINARIES` for the cross build only.
7. `internal/install/packaged.go`:
   `Manager{Name, Command}` with `String()` ("managed by apt: sudo apt …"),
   `Packaged(root string) (Manager, bool)` reading `root + PackagedPath` and,
   with no root, the marker beside the binary; `Install`:
   on a packaged box with `apt` or `dnf`, print the manager, skip the binary,
   the user, the units and enable, copy `-settings` when the file is missing,
   write the `-listen` drop-ins, `daemon-reload`, restart as today; `Remove`:
   refuse with `apt remove massimo` and `apt purge massimo`;
   `InstallDarwin` and `RemoveDarwin`:
   refuse under any manager ("installed by brew: brew services …").
8. `cmd/massimo/update.go`:
   after the flags, without `-check`,
   a packaged binary is refused with the manager's text (in helper mode the
   status says `failed`); `cmd/massimo/serve.go`:
   `upd.Managed` from `Packaged("")`.
   `internal/server/update_api.go`: `UpdateOptions.Managed`,
   returned first by `updateBlocked`.
9. `packaging/deb/test.sh`:
   in a Debian container with `dist/` mounted:
   `apt-get install ./massimo_*_amd64.deb`, then the user and group,
   `/etc/massimo` 0750, `env` 0600 owned by massimo and holding the template,
   the unit under `/usr/lib/systemd/system` with `/usr/bin/massimo` and no
   `-update-request`, the marker's text, `massimo version`,
   `massimo install -dry-run` saying "managed by apt" and not "install … as /usr/local",
   `massimo install -remove` failing with `apt remove`,
   `massimo update` failing with "managed by apt" and no network,
   a changed `env` kept across `--reinstall`, `apt-get purge` leaving no user,
   no `/etc/massimo`, no marker; then the guard:
   a unit in `/etc/systemd/system` makes the install fail.
10. `.github/workflows/ci.yml`:
    the job "Debian package" (ubuntu-latest, matrix `debian:trixie-slim`,
    `debian:bookworm-slim`): setup-go,
    `make linux linux-arm64 linux-armv6 packages`, the test script in the image,
    the debs as an artifact.
    `.github/workflows/release.yml`: `make release` builds the packages;
    `gh release create` uploads `dist/*.deb` beside the rest;
    the verify step checks SHA256SUMS over everything;
    the notes name the package.
11. Tests: `internal/install`: `TestPackagedMarker` (absent,
    present with two lines, one line, beside the binary),
    `TestInstallPackagedConfiguresOnly` (no binary written, no useradd,
    no units, the drop-in written, the settings copied, restart run),
    `TestRemovePackagedRefuses`, `TestEnvTemplateEmbedded`; `internal/server`:
    `TestUpdateManaged` (GET says `blocked` with the text and `available`,
    POST 403); `cmd/massimo`:
    `TestUpdateRefusesPackaged` through `-binary` on a temp layout.
12. Documents: `packaging/README.md` "Debian package" (what it installs,
    the marker, install from the file, the listen drop-in, remove and purge,
    moving a hand install over), the file list at the top; `README.md` Linux:
    "As a package"; `docs/api-v1.md` and the OpenAPI description;
    `GUIDELINES/project/CI.md` v1.2.0 sections 2 and 6.
13. The CHANGELOG bullet under Added: a Debian package per release (amd64,
    arm64, armhf), installed with `apt install ./massimo_<version>_<arch>.deb`;
    on such a box `massimo update` and the web UI show what is out and leave the
    install to apt (packaging/README.md, "Debian package").

**Verification:**
the test gate; `make packages` with a tag-shaped `VERSION` gives three debs
whose `dpkg-deb -I` shows the version `0.7.0~alpha.1`,
the depends and the scripts, and `dpkg-deb -c` the six paths;
`lintian` reports no more than the two errors that are by design (see How it
went); `make deb-test` passes here;
`shellcheck -s sh` is clean on the four scripts.

**How it went**
(NOTE Packaging v1.0: blocks 1 to 3, Block 1; NOTE Packaging v1.1:
apt upgrade check):

1. The marker has three lines, not two: the manager, the upgrade command,
   and the remove command, which `massimo install -remove` prints;
   the plan read the remove hint from Go.
2. `lintian` reports two errors, not "nothing worse than a warning":
   `statically-linked-binary` (every Go binary) and `no-changelog`
   (the Debian changelog format; the changelog is `CHANGELOG.md` on GitHub).
   Both are by design and documented in packaging/README.md.
3. The updater's test (`TestUpdateRefusesPackaged`) swaps a package-level hook
   for `install.Packaged` rather than going through `-binary`:
   the marker is read beside the running binary,
   which a test cannot place next to `go test`'s binary without touching the build tree.
4. `packaging/deb/test.sh` checks the `ExecStart=` line alone for `-update-request`,
   since the derived unit keeps the embedded one's comment naming the flag;
   the header the derivation adds says why there is no helper.
5. The container cannot start the service (no systemd);
   the enable is proved through deb-systemd-helper's symlinks,
   the start on a real box is the owner's check (done below).
6. Two checks fed through a pipe to `grep -q` misread a success under `pipefail`;
   both tests feed such checks from here-strings, as the shell rules ask.
7. The owner's check, 2026-11-08 (roadmap check 1.10),
   on a Raspberry Pi 5 without a Cube,
   with Massimo 0.10.0~alpha.1 from the suite `alpha` and the marker (`apt`,
   the upgrade command, the remove command); nothing was sent over the radio:
   - Signed in, the owner saw Update offer 0.11.0-alpha.1 as newer,
     "managed by apt" with `sudo apt update && sudo apt install massimo`,
     and the button install nothing.
   - `GET /api/v1/update` answers 401 without a token on a box with users
     and no `MASSIMO_API_TOKEN`: only a signed-in user sees it, as intended.
   - `sudo apt-get update && sudo apt-get install --only-upgrade massimo`
     brought 0.11.0~alpha.1 and left the box's other upgrades alone.
     The service restarted with a new PID and no loop,
     stayed enabled and kept its `listen.conf`;
     `/healthz` reported the new version,
     the store migrated from schema 5 to 7 and made its OPAQUE key,
     and the only warning was "no cube configured yet".
     The marker was unchanged.
8. The owner's question of an apt source for the regular `apt update`
   and `apt upgrade`: the `.sources` file of `packaging/README.md`,
   "The apt repository", after the keyring package, is that;
   `unattended-upgrades` takes the repository only with `"origin=Massimo";` in
   its `Origins-Pattern`, which the same section says.
   Nothing to change.
9. The DNS-01 hooks need `curl` and `jq` (found by the TLS checks):
   the package ships both hooks and names neither,
   and a hook run on a box without `jq` fails.
   AP HookDeps takes it: the hooks check for both,
   and the package suggests them.

### Block 2: Apt

1. `packaging/apt/publish.sh` (bash, `set -euo pipefail`): `--out <dir>`,
   `--key <id>`, `--releases <n>` (10), `--repo metaworx/massimo`,
   `--from <dir> --channel <name>` for a local pool; lists the published,
   non-draft releases with `gh release list --json`,
   reads each tag's channel from its name,
   keeps the newest `n` per channel (`sort -V` within a channel),
   downloads `*.deb` into `pool/<channel>/`,
   adds the keyring deb (built with nfpm from the exported public key,
   `Architecture: all`, version `1.0.<UTC time of the publish to the second>`),
   writes `dists/<channel>/main/binary-<arch>/Packages` and `.gz` through
   `apt-ftparchive packages` split by architecture,
   `Release` with Origin and Label `Massimo`, Suite and Codename the channel,
   the architectures and `main`,
   `InRelease` by `gpg --clearsign` and `Release.gpg` by `--detach-sign`,
   `massimo.asc` at the root (exported from the key in CI at each release,
   not committed), a `massimo.sources` sample and a one-page `index.html`.
2. `packaging/apt/keyring.nfpm.yaml`:
   `massimo-archive-keyring`,
   `/usr/share/keyrings/massimo-archive-keyring.gpg` from `${KEYRING}`.
3. `packaging/apt/test.sh`:
   a throwaway key in a temporary `GNUPGHOME` (`gpg --batch --quick-gen-key`),
   `publish.sh --from dist --channel alpha`,
   then a container with the site mounted at `/repo`:
   `massimo.asc` into `/etc/apt/keyrings`, a `.sources` with `file:///repo/apt`,
   `apt-get update` verifying `InRelease`,
   `apt-get install massimo massimo-archive-keyring`,
   `apt-cache policy massimo` naming the suite,
   the keyring in `/usr/share/keyrings`.
4. `.github/workflows/ci.yml`:
   the apt test after the deb test in the same job (amd64 only).
   `.github/workflows/release.yml`: two jobs, `apt-build` in the `signing`
   environment and `apt-deploy` in `github-pages`,
   after the release is published and only when `MASSIMO_APT_KEY` is set:
   import the key with its passphrase, `publish.sh --out site`,
   `actions/upload-pages-artifact`, `actions/deploy-pages`;
   `permissions` gain `pages: write` and `id-token: write`.
5. Documents: `packaging/README.md` "The apt repository" (the snippet with `Signed-By`,
   the suites as channels, `unattended-upgrades` with `origin=Massimo`,
   the keyring package, the key's rotation, and the owner's steps:
   making the key offline, the two secrets in `signing`,
   Pages set to GitHub Actions); `README.md` Linux;
   `GUIDELINES/project/CI.md` sections 5 and 6.
6. The CHANGELOG bullet under Added:
   an apt repository on the project's GitHub Pages, one suite per channel,
   signed with the repository key; the keyring package (packaging/README.md,
   "The apt repository").

**Verification:**
`packaging/apt/test.sh` passes here and in CI; `shellcheck` clean;
a release without the secret skips the steps (the `if` on the mapped environment
variable); the site's `InRelease` verifies with `gpgv` against `massimo.asc`.

**How it went**
(NOTE Packaging v1.0: blocks 1 to 3, Block 2; NOTE Packaging v1.1:
apt upgrade check):

1. The repository's public key is not committed to the repository:
   the site serves it as `massimo.asc`,
   exported from the key in CI at each release,
   so that nothing can drift between the two; the plan had a committed copy.
2. The keyring package's version was first the key's expiry date,
   so that an extended key is a newer package;
   it is now the time of the publish, `1.0.<UTC time to the second>`,
   since `fix(apt): version the keyring package by the time of the publish` (the
   box of the owner's check had `1.0.20261107084637`,
   from the publish of 0.10.0-alpha.1).
3. The container test keeps Debian's own sources:
   the slim images lack `adduser`, which the package depends on;
   `apt-cache policy` proves the package itself came from the suite.
4. The apt steps are two jobs, `apt-build` in the `signing` environment and
   `apt-deploy` in `github-pages`, rather than steps of the sign job:
   an environment secret and a Pages deployment cannot share one job,
   and the sign job stays what it was.
   `apt-build` installs `apt-utils` when the runner lacks it.
5. The pool keeps the newest ten releases per channel and the site has no state,
   so a release deleted on GitHub leaves the pool at the next release.

### Block 3: Homebrew

1. `packaging/homebrew/massimo.rb.in`:
   class and name from the channel (`massimo-alpha`, `massimo`),
   `url` of the tag's tarball, `sha256`, `license "AGPL-3.0-or-later"`, `head`,
   `depends_on "go" => :build`,
   `install` with
   `std_go_args(ldflags: "-s -w -X main.version=v#{version} -X main.channel=<channel>")`
   and the marker written to `share/"massimo"/"packaged"` (`brew`,
   `brew upgrade <formula>`),
   `post_install` making `etc/"massimo"` and `var/"massimo"` and the settings
   from the template when missing,
   `service do` (`serve -listen :8099` with `-env` and `-data`, `keep_alive`,
   the log under `var/"log"`), `caveats` (the settings file, `brew services`,
   `sudo` for a daemon at boot, not to mix with `massimo install`),
   `test do` starting `serve -listen 127.0.0.1:<port> -proxy off` and reading `/healthz`.
2. `packaging/homebrew/render.sh`:
   `--tag`, `--channel`, `--url`,
   `--sha256` (computed from the URL when absent), `--out`; fills the template.
3. `.github/workflows/publish.yml`:
   on `release: published`, when `HOMEBREW_TAP_DEPLOY_KEY` is set:
   the channel from the tag name, `render.sh`,
   clone `metaworx/homebrew-massimo` over SSH with the deploy key,
   `Formula/<name>.rb`, commit and push.
4. `.github/workflows/ci.yml`, the macOS job:
   a tarball of the checkout with `git archive`, served over a local port,
   the formula rendered with that URL,
   `brew install --build-from-source`, `brew test`, the marker's text,
   `massimo update` and `massimo install -dry-run` refusing with "brew",
   `brew uninstall`.
5. Documents: `packaging/README.md` "Homebrew"; `README.md` macOS;
   `GUIDELINES/project/CI.md` sections 2 and 5.
6. The CHANGELOG bullet under Added: a Homebrew tap,
   `brew install metaworx/massimo/massimo-alpha`, built from source,
   run with `brew services`;
   on such a Mac `massimo update` leaves the install to brew (packaging/README.md,
   "Homebrew").

**Verification:**
`render.sh` on `v0.7.0-alpha.1` gives a formula `brew audit --strict` accepts
(where brew is available); the macOS CI job installs, tests and uninstalls it;
`shellcheck` clean.

**How it went**
(NOTE Packaging v1.0: blocks 1 to 3, Block 3; NOTE Packaging v1.1:
apt upgrade check):

1. The formula is `massimo-alpha` for the channel and `massimo` for stable from the start,
   each conflicting with the other, as the plan named them.
2. The formula states its `version` explicitly,
   since a tarball served from a local port in CI carries no version in its URL.
3. CI's macOS job serves the tarball of the checkout over a local port
   (`python3 -m http.server`) rather than a `file://` URL,
   which brew's downloader may not take;
   `brew test` and the marker checks run against that install.
4. `brew audit` did not run on the build machine (no Homebrew there);
   the formula's Ruby syntax is checked,
   and the macOS CI job is the first build of it.
5. The formula's test starts `serve -listen 127.0.0.1:<port> -proxy off`
   and reads `/healthz`,
   which answers with no Cube configured (checked on Linux).
6. The tap is published: `metaworx/homebrew-massimo` exists,
   with `Formula/massimo-alpha.rb` for v0.12.0-alpha.1,
   pushed by the publish workflow on 2026-11-09.
   Not checked: `brew install` and `brew services` on a Mac (roadmap check 1.7).

### Block 4: Windows signing

Waits for the owner's D5 to change: SignPath Foundation first, Certum as the
fallback (the addendum); written as a revision when it does.
D23-A (2026-11-09): the application to SignPath waits until its Reputation
field has something to name (see the Discussion); nothing is built.
Block 4 was not started during the run of Blocks 1 to 3, per D5.

### Block 5: Rpm

Waits for a request from a dnf box; the deb's nfpm configuration gives the
rpm with little more than a second target.

### Block 6: MSI and winget

Waits for a beta or stable channel (D6):
the WiX installer and the winget manifest.

### Block 7: Helper

Carried over to AP AptUpdate (route 1, the owner's choice of 2026-11-09):
the web UI's update button running `apt` or `brew` through a root helper
where the marker names a manager, both halves; D2's "installs nothing" ends
when that plan's work lands.
Nothing of it runs under this plan.

### Block 8: Container

Waits for a NAS user: the image on ghcr.io from the release binary.

### Block 9: LoxBerry

Waits for a LoxBerry user: the plugin around the deb.

### Block 10: Pkg

Waits for Mac users off Homebrew: the notarized `.pkg` with a cask.

### Block 11: Site

1. The owner's steps, done on 2026-11-09 before this revision was registered:
   the CNAME `massimo.metaworx.ch → metaworx.github.io`,
   Settings → Pages → Custom domain, "Enforce HTTPS".
   Left: verify `metaworx.ch` for the account under its Pages settings (the
   TXT record GitHub names), if not done yet;
   and on each of the three Raspberry Pis, once, the sources line:

   ```bash
   sudo sed -i 's#https://metaworx.github.io/massimo/apt#https://massimo.metaworx.ch/apt#' /etc/apt/sources.list.d/massimo.sources && sudo apt update
   ```

2. `packaging/site/index.html` and `privacy.html` as the Analysis describes,
   with the placeholder `{{SUITES}}` in the index.
3. `packaging/apt/publish.sh`:
   the default `--base-url https://massimo.metaworx.ch/apt`;
   the pages copied from `packaging/site/` and the placeholder filled;
   the inline page removed.
   `packaging/apt/test.sh`: `privacy.html` in the file list,
   the placeholder gone from the built `index.html`,
   the `.sources` sample naming the new address.
4. `packaging/README.md`:
   the snippet and "The apt repository" with the address,
   the domain's setup beside the key and Pages steps,
   and a note for a box set up before 2026-11-09,
   with apt's error text and the command of step 1; `README.md`:
   the Linux section's address; `GUIDELINES/project/CI.md` section 6.
5. `CHANGELOG.md`, Unreleased, Changed:

   ```
   - The apt repository's address is `https://massimo.metaworx.ch/apt`,
     under the project's site with its install routes and privacy policy
     (`packaging/README.md`, "The apt repository").
   ```

**Verification:**
the test gate; `packaging/apt/test.sh` passes with the two pages checked;
`shellcheck` clean; the pages validate (`tidy -q -e`,
where available) and read at 390 px;
`/usr/lib/apt/apt-helper download-file https://massimo.metaworx.ch/apt/dists/alpha/InRelease <file>` succeeds, as it does today; after the next release the index page served is the one from `packaging/site/` and `privacy.html` answers 200; on one Pi, on the owner's word, `sudo apt update` after the hand edit lists the suite without an error.

**How it went**
(NOTE Packaging v1.1: block 11 site):

1. **The old address works for apt again.**
   Checked at 05:25 on 2026-11-09: GitHub answers
   `https://metaworx.github.io/massimo/apt/…` with a 301 straight to
   `https://massimo.metaworx.ch/apt/…`,
   and `apt-helper download-file` on the old address succeeds.
   Earlier that day the redirect went through `http://`, which apt refuses.
   The hand edit of the sources line stays recommended,
   since the redirect is GitHub's and not documented;
   `packaging/README.md`, "Moving from the old address", says both.
2. **What the privacy page describes beyond the plan's list:**
   the server's own connections (GitHub for the release check,
   when System settings is opened or `massimo update` runs;
   the certificate authority and the DNS provider with `-tls acme`);
   and notifications as AP MobileApp and AP ServerAnnouncements plan them:
   Web Push, encrypted for the device, through UnifiedPush,
   or Firebase Cloud Messaging in the Google Play build.
   Where those blocks land differently, the page changes with them.
3. **The index page has no line for the apps**, which do not exist yet.
4. **`publish.sh`** puts the suites into the placeholder joined by ", ".
   The page's snippet names the project's address whatever `--base-url` says;
   only the `.sources` sample follows the option.
5. **`GUIDELINES/project/CI.md`** is v1.14.0:
   section 6 gains a fact, which GOVERNANCE.md §1.1 counts as a minor change.
6. **Verification:**
   tidy is not installed on the build machine, so `tidy -q -e` (5.8.0) ran in a
   `debian:trixie-slim` container, on the pages of a site `publish.sh` built;
   the pages were rendered at 390 and 1100 px, light and dark,
   with the Playwright venv of the main checkout,
   and no element is wider than the viewport.
   Left to the owner: the pages served after the next release,
   `privacy.html` answering 200, and `apt update` on one Pi after the hand edit.

## How the run went

From NOTE Packaging v1.0: blocks 1 to 3 ("Across the run",
"The owner's steps left") and NOTE Packaging v1.1: apt upgrade check:

1. Windows code signing (Block 4) was not started, per the owner's D5.
2. The IDE's quality pass was unavailable; the fallback was `gofmt`,
   `go vet` for the three platforms, `shellcheck` and `bash -n` on every script,
   a YAML parse of the workflows, `reflow.sh` on the documents and
   `GUIDELINES/shared/tools/check`.
3. The guidelines' checks reported one finding that predated the work,
   a reflow warning in `tools/ui-test/README.md`.
4. The owner's steps left after Blocks 1 to 3:
   - Add the new required checks to the ruleset on `main`:
     "Debian package (debian:trixie-slim)" and "(debian:bookworm-slim)".
     State on 2026-11-09: `main` requires Vet and test, Guidelines,
     govulncheck (linux), govulncheck (windows), Windows service,
     macOS LaunchDaemon and Screenshots;
     the two Debian checks are not among them yet.
   - The apt key, its secrets and Pages from GitHub Actions (`MASSIMO_APT_KEY`,
     `MASSIMO_APT_KEY_PASSPHRASE` in `signing`; packaging/README.md,
     "The apt repository"): done by 2026-11-08, the repository was live.
   - The tap and its deploy key `HOMEBREW_TAP_DEPLOY_KEY`:
     done 2026-11-09 (D14-A).
   - On the Pi: `sudo massimo install -remove`, the apt snippet,
     `sudo apt install massimo`, `sudo massimo install -listen :80`,
     once a release with the package is out: the upgrade was checked 2026-11-08.
   - The package's maintainer field carries the owner's public git identity,
     now `massimo@metaworx.ch` (D12).

## Proposed commit messages

The revision's registration, a commit of its own on `main`:

```
chore(aps): +Packaging v1.1

The plan gains Block 11, the project's site at massimo.metaworx.ch with the apt repository under it and the pages both app stores ask for; Blocks 4 to 10 get their headings so that their numbers hold, and Block 7 is carried over to AP AptUpdate.

Key changes:
- GUIDELINES/wip/2026-11-06_13-55_AP_Packaging_deb_apt_homebrew.md: v1.1, the TL;DR for the plan as it stands, D9 to D11, the site's Analysis and Block 11; Block 7 carried over to AP AptUpdate.

File-revision-v1: GUIDELINES/wip/2026-11-06_13-55_AP_Packaging_deb_apt_homebrew.md::v1.1::2026-11-09::TL;DR, Discussion, Analysis, Implementation Plan, Proposed commit messages, Change History::Block 11, the site; Block 7 carried over to AP AptUpdate; the headings of Blocks 4 to 10
Assisted-by: claude-code:claude-fable-5-1
```

The blocks' commits, each citing `AP Packaging v<X.Y>, Block <n>` and ending
with the attribution trailer:
Block 1,
`feat(packaging): a Debian package built with nfpm, and the updater deferring to apt`;
Block 2,
`feat(packaging): an apt repository on GitHub Pages, published from the releases`;
Block 3,
`feat(packaging): a Homebrew formula built from source, published to the tap`
(all three merged on 2026-11-06);
Block 11,
`feat(packaging): The project site at massimo.metaworx.ch, the apt repository under it`.

## Change History

- v1.0 (2026-11-06): first revision,
  from the analysis of 2026-11-06 and its Certum addendum; the owner's D1 to D8,
  D5 "no special Windows signing" for now.
- v1.1 (2026-11-09): Block 11, the site at `massimo.metaworx.ch` with the
  apt repository under `/apt/` and the pages the app stores ask for,
  from the TL;DR gate of 2026-11-09 (D9 to D11);
  Blocks 4 to 10 given their headings; Block 7 carried over to AP AptUpdate.
- v1.2 (2026-11-29): every NOTE folded in at the owner's word before the retirement:
  NOTE Packaging v1.0: blocks 1 to 3;
  NOTE Packaging v1.1: block 11 site;
  NOTE Packaging v1.1: apt upgrade check;
  NOTE Packaging v1.1: signpath waits for reputation.
