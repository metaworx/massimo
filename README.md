# Massimo

<!-- BEGIN GENERATED PARTIAL docs/fragments/_opening.md - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
Open-source successor software for eQ-3 MAX! heating systems (MAX!
Cube LAN gateway, radiator and wall thermostats, window contacts;
eco buttons are shown and kept, not operated) after the vendor's end of life.

One program, `massimo serve`, on a small box on the Cubes' network
(a Raspberry Pi 1 is enough) gives them a web UI for phone and desktop,
a JSON API, and a proxy through which the original MAX! software keeps working.
It runs on your own hardware, with no account and no cloud.
[Start here](docs/start.md): what it needs, what is supported
and what it writes to your Cube.

Status: early development;
every release is a pre-release on the `alpha` channel (see
[Updating](docs/admin/updates.md)).
<!-- END GENERATED PARTIAL docs/fragments/_opening.md -->

![The home page, a card per Cube](docs/screenshots/rooms-1100-light-en.png)

This README describes the branch it stands on.
The documentation of each release, per update channel,
is at <https://massimo.metaworx.ch/docs/>.
A feature that a release does not have yet is marked "(since x.y)",
the release line that brings it.

## Contents

- [Start here](docs/start.md) and [Troubleshooting](docs/troubleshooting.md)
- [Features](#features)
- [Documentation](#documentation)
- [Installing](#installing): [Linux](docs/install/linux.md),
  [Windows](docs/install/windows.md), [macOS](docs/install/macos.md),
  [Android](docs/install/android.md), [From source](docs/install/source.md)
- [Server](#server): [Running it](docs/admin/server.md),
  [HTTPS](docs/admin/https.md), [Backups and a new box](docs/admin/backup.md),
  [The web UI](docs/use/web-start.md#the-web-ui-in-brief)
  and [screenshots](docs/use/screenshots.md)
- [Command line](#command-line): [The commands](docs/admin/cli.md),
  with the [Cube variables](#cube-variables) in
  [Configuration](docs/admin/configuration.md)
- [Original software](#original-software)
- [Versions](#versions): [Versions and releases](docs/releasing.md)
- [Legal](#legal)

## Features

- **The web UI**:
  rooms as tiles with the measured and the set temperature, modes and setpoints,
  each Cube's panel, the week programme editor, the device list and the log;
  light and dark, colour schemes of your own, six languages,
  phone and desktop
  ([docs/use/web-start.md](docs/use/web-start.md)).
- **A JSON API** with an OpenAPI description, live events and a bearer token
  ([docs/api-v1.md](docs/api-v1.md)).
- **Pairing** a new device from the web UI or the API,
  put into a room with the room's settings as the original software does,
  and a device removed from the Cube again, with care:
  removal factory-resets the device,
  and a backup does not bring its pairing back
  (pairing: [docs/use/web-settings.md](docs/use/web-settings.md),
  removing: [docs/use/web-rooms.md](docs/use/web-rooms.md)).
- **Backup and restore** of a Cube's configuration as YAML or JSON,
  from the command line and the API.
- **The server as a Cube** for other clients, the original software included:
  one Cube, many clients ([docs/proxy.md](docs/proxy.md)).
- **Discovery and network configuration** of Cubes on the LAN.
- **The radio duty cycle watched**:
  a command queue per Cube holds the server's own radio commands back
  near the limit, and the log shows the Cube's budget.
- **A service** on Linux (systemd), Windows and macOS,
  with signed updates from the web UI or `massimo update`.
- **The original software** run with a protocol log (`massimo legacy`).

Platforms: Linux on amd64 and on a Raspberry Pi, 32 and 64 bit
(a Raspberry Pi 1 is enough), Windows 10/11 64-bit,
macOS 12 or newer on Apple silicon; for Intel Macs built, not tested;
the web UI in any current browser, on a phone or a desktop.

## Documentation

<!-- BEGIN GENERATED PARTIAL docs/fragments/_documents.md - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
The documents of the project, in the README and on the site's docs index.
`packaging/site/build.sh` builds a page of each one listed here,
and fails on a document under `docs/` that is neither listed here
nor named in `packaging/site/site.py` as left unlisted.

### Start

- [docs/start.md](docs/start.md): start here: what Massimo needs,
  what is supported, what it writes to the Cube, and going back
- [README.md](README.md): what Massimo is, installing it in short,
  and where each part is described
- [docs/install/overview.md](docs/install/overview.md):
  installing: which binary, what its checks prove, the first settings
- [docs/install/linux.md](docs/install/linux.md):
  installing on Linux and a Raspberry Pi
- [docs/install/debian.md](docs/install/debian.md):
  the Debian package and the apt repository
- [docs/install/windows.md](docs/install/windows.md):
  installing and updating on Windows
- [docs/install/macos.md](docs/install/macos.md):
  installing on macOS, Homebrew included
- [docs/install/android.md](docs/install/android.md):
  installing the Android app
- [docs/install/source.md](docs/install/source.md):
  building from source
- [docs/troubleshooting.md](docs/troubleshooting.md):
  symptom, check and fix: the Cube not found, one client at a time,
  the certificate warning, a public network on Windows, the logs

### Use

- [docs/use/screenshots.md](docs/use/screenshots.md):
  screenshots of the web UI
- [docs/use/web-start.md](docs/use/web-start.md):
  the web UI in brief, the browser it needs, signing in and the first owner
- [docs/use/web-basics.md](docs/use/web-basics.md):
  the web UI's menus, messages and header
- [docs/use/web-rooms.md](docs/use/web-rooms.md):
  the home page, its Cubes' cards and rooms, and repairs
- [docs/use/web-programmes.md](docs/use/web-programmes.md):
  the week programmes of all rooms
- [docs/use/web-roomsettings.md](docs/use/web-roomsettings.md):
  the settings of all rooms
- [docs/use/web-apartments.md](docs/use/web-apartments.md):
  apartments, inviting guests and what a guest sees
- [docs/use/web-devices.md](docs/use/web-devices.md):
  devices that move, return or are replaced
- [docs/use/web-log.md](docs/use/web-log.md): the log page
- [docs/use/web-account.md](docs/use/web-account.md):
  personal settings, the profile and notifications
- [docs/use/web-system.md](docs/use/web-system.md):
  Cube settings, restoring a Cube and System info
- [docs/use/web-settings.md](docs/use/web-settings.md):
  System settings
- [docs/use/web-maintenance.md](docs/use/web-maintenance.md):
  Maintenance and the maintenance mode
- [docs/use/web-email.md](docs/use/web-email.md):
  account mail: setting it up, one's address, the security notices
  and resetting a password by mail
- [docs/use/app-servers.md](docs/use/app-servers.md):
  the app's list of servers, a server's settings,
  and moving between servers
- [docs/use/app-trust.md](docs/use/app-trust.md):
  how the app knows that a server is yours
- [docs/use/app-phone-server.md](docs/use/app-phone-server.md):
  the server on the phone
- [docs/use/app-fingerprint.md](docs/use/app-fingerprint.md):
  the app's login by fingerprint

### Run

- [docs/admin/server.md](docs/admin/server.md): running `massimo serve`:
  the API, the log, restarts, the Cubes, the proxy, the original software
- [docs/admin/https.md](docs/admin/https.md): HTTPS,
  the certificates and the listener
- [docs/admin/backup.md](docs/admin/backup.md): the key file,
  moving to a new box, a stolen key
- [docs/admin/cli.md](docs/admin/cli.md): the command line, `massimo store`
  and `massimo user` included
- [docs/admin/configuration.md](docs/admin/configuration.md): the settings file
  and every variable
- [docs/admin/updates.md](docs/admin/updates.md): updating,
  rebooting from the web UI, and the store across an update
- [docs/proxy.md](docs/proxy.md): the server as a Cube for other clients
- [docs/homeassistant.md](docs/homeassistant.md): Home Assistant,
  through the proxy today and with an integration of its own later
- [docs/reverse-proxy.md](docs/reverse-proxy.md):
  `massimo serve` behind a reverse proxy
- [docs/ca.md](docs/ca.md): the box's certificate authority in a browser:
  installing it, what that lets it do, and the exception instead
- [docs/oidc.md](docs/oidc.md): signing in through an OpenID Connect
  provider such as Nextcloud, Google or Microsoft
- [docs/known-issues.md](docs/known-issues.md):
  what a release is known to do wrong, and the line that fixes it

### Reference

- [docs/api-v1.md](docs/api-v1.md),
  [docs/api-v1-openapi.yaml](docs/api-v1-openapi.yaml): the HTTP API
- [docs/cube-protocol.md](docs/cube-protocol.md):
  everything learned about the Cube, the portal and the radio commands

### How it works

- [docs/background.md](docs/background.md): the evaluation before the project,
  licence reasoning, routes to a public server, sources
- [docs/design.md](docs/design.md): the design proposal, target environments,
  phases and their status
- [docs/store.md](docs/store.md): the design of the server's persistent storage:
  engine, schema, users and roles, migration of installed boxes
- [docs/server.md](docs/server.md): the server mode: encryption at rest,
  the public server, sync, and what the store prepares for them
- [docs/update-windows.md](docs/update-windows.md):
  the design for updates from the web UI on Windows: the options,
  the recommendation, the changes per file, the CI and real-PC tests

### Contributing

- [CONTRIBUTING.md](CONTRIBUTING.md):
  where a contributor starts: building, testing, the documents,
  proposing a change
- [GUIDELINES/README.md](GUIDELINES/README.md): how the project is worked on:
  the guidelines, the project's contract and its coding standard
- [packaging/README.md](packaging/README.md): packaging and publishing,
  for maintainers: the repositories, the site, the app's host
- [docs/releasing.md](docs/releasing.md): versions, releases and channels
- [docs/roadmap.md](docs/roadmap.md): what comes next, in order
- [docs/testing.md](docs/testing.md): the front page of the tests:
  every suite and how it runs, the rules of a steady test, the authors' rule,
  the kits' helpers by pattern, then how a Go test waits
- [tools/ui-test/README.md](tools/ui-test/README.md): `make ui-test`,
  the web UI smoke test with Playwright, and its setup
- [docs/ui-testing.md](docs/ui-testing.md): testing the web UI:
  its kit first, for the page's own reads and its stream, and the guard of
  the page's parts; then the evaluation of 2026-11-06, the smoke test,
  Cypress and Playwright compared, screenshots, the recommendation
- [docs/app.md](docs/app.md): how the Android app is built: the connect page,
  the bridge, the server on the phone (installing it: docs/install/android.md)
- [docs/ui-internals.md](docs/ui-internals.md): how the web UI is built,
  for those who change it
- [docs/ui.md](docs/ui.md):
  the old address of "Using the web UI": where each of its sections is now
  <!-- site: not listed -->
- [docs/user-manual.md](docs/user-manual.md):
  the user manual's old address: where each of its chapters is now
  <!-- site: not listed -->
<!-- END GENERATED PARTIAL docs/fragments/_documents.md -->

## Installing

Massimo is one binary per platform with the web UI inside.
[docs/install/overview.md](docs/install/overview.md) says which binary fits which box,
what a download's checks prove and the first settings.
In short; each page has the steps before and after:

- Linux: download the binary for the box and make it executable, then
  `sudo ./massimo-linux-arm64 install` (here a 64-bit Raspberry Pi);
  or install the Debian package,
  from the project's apt repository or the release's `.deb`
  ([Linux](docs/install/linux.md));
- Windows: download the binary, then, in PowerShell run as administrator,
  `.\massimo-windows-amd64.exe install` ([Windows](docs/install/windows.md));
- macOS, with Homebrew: `brew install metaworx/massimo/massimo-alpha`,
  then `brew services start massimo-alpha` ([macOS](docs/install/macos.md));
- Android: add the repository `massimo.metaworx.ch` in F-Droid's app
  and compare its fingerprint ([Android](docs/install/android.md));
- from source: `make` in a checkout of a release's tag
  ([From source](docs/install/source.md)).

A service newly installed on Linux or Windows waits for its first owner:
the page says how to create one and start it.

### Linux

Moved to [docs/install/linux.md](docs/install/linux.md).

### Windows

Moved to [docs/install/windows.md](docs/install/windows.md).

### macOS

Moved to [docs/install/macos.md](docs/install/macos.md).

### Android

Moved to [docs/install/android.md](docs/install/android.md).

### From source

Moved to [docs/install/source.md](docs/install/source.md).

<!-- For whoever resolves a later merge: text that a maintenance or feature
     branch adds below here belongs in the page under docs/admin/
     (or docs/releasing.md, docs/use/screenshots.md, docs/use/web-start.md)
     that holds its section.
     Move it there; never drop it. -->

## Server

`massimo serve` keeps every Cube connected and serves the web UI and a JSON API;
[docs/admin/server.md](docs/admin/server.md) says what it does,
[docs/admin/https.md](docs/admin/https.md) how it listens,
[docs/admin/backup.md](docs/admin/backup.md) what to keep safe,
and [docs/use/web-start.md](docs/use/web-start.md#the-web-ui-in-brief)
what the web UI shows.

### SHA-1 under `fips140=only`

Moved to [docs/admin/server.md](docs/admin/server.md#sha-1-under-fips140only).

### Moving to a new box

Moved to [docs/admin/backup.md](docs/admin/backup.md#moving-to-a-new-box).

### A stolen key

Moved to [docs/admin/backup.md](docs/admin/backup.md#a-stolen-key).

### Screenshots

Moved to [docs/use/screenshots.md](docs/use/screenshots.md#screenshots).

## Command line

`massimo help` lists the commands;
[docs/admin/cli.md](docs/admin/cli.md) describes them,
`massimo store` and `massimo user` among them.

### Cube variables

The settings file and every variable, with its default, are in
[docs/admin/configuration.md](docs/admin/configuration.md).

## Original software

Moved to [docs/admin/server.md](docs/admin/server.md#original-software).

## Versions

Every release has a flavour, from `devel` to `stable`,
and a box follows one as its update channel:
[docs/releasing.md](docs/releasing.md) says how versions are named and released.

### The release line

Moved to [docs/releasing.md](docs/releasing.md#the-release-line).

## Legal

Licensed under the [GNU Affero General Public License v3.0 or later](LICENSE).
What the binary includes besides Massimo's own code, Go, the Go modules it
links and what [third_party/](third_party) and the web UI's vendor directory hold,
is listed in the web UI under ☰ → System info → **Credits and licences**,
each with its licence's text, and by `massimo credits` on the command line;
`make credits` writes the list into `internal/credits/`, and `go test` fails
while it has fallen behind ([tools/credits/README.md](tools/credits/README.md)).
The privacy policy of the software, the apps and the project's site is
<https://massimo.metaworx.ch/privacy.html>.

<!-- BEGIN GENERATED PARTIAL docs/fragments/_trademark.md - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
"MAX!" and "eQ-3" are trademarks of eQ-3 AG.
This project is not affiliated with or endorsed by eQ-3.
<!-- END GENERATED PARTIAL docs/fragments/_trademark.md -->
