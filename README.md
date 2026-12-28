# Massimo

Open-source successor software for eQ-3 MAX! heating systems (MAX!
Cube LAN gateway, radiator and wall thermostats, window contacts,
eco switches) after the vendor's end of life.

Status: early development;
every release is a pre-release on the `alpha` channel (see [Versions](#versions)).

## Contents

- [Features](#features)
- [Documentation](#documentation)
- [Installing](#installing): [Linux](#linux), [Windows](#windows),
  [macOS](#macos), [Android](#android), [From source](#from-source)
- [Server](#server), with [Moving to a new box](#moving-to-a-new-box) and
  [Screenshots](#screenshots)
- [Command line](#command-line), with the [Cube variables](#cube-variables)
- [Original software](#original-software)
- [Versions](#versions)
- [Legal](#legal)

## Features

![The Rooms page](docs/screenshots/rooms-1100-light-en.png)

- **The web UI**:
  rooms as tiles with the measured and the set temperature, modes and setpoints,
  the House panel, the week programme editor, the device list and the log;
  light and dark, colour schemes of your own, six languages,
  phone and desktop ([docs/ui.md](docs/ui.md)).
- **A JSON API** with an OpenAPI description, live events and a bearer token
  ([docs/api-v1.md](docs/api-v1.md)).
- **Pairing** a new device from the web UI or the API,
  put into a room with the room's settings as the original software does,
  and a device removed from the Cube again ([docs/ui.md](docs/ui.md)).
- **Backup and restore** of a Cube's configuration as YAML or JSON,
  from the command line and the API.
- **The server as a Cube** for other clients, the original software included:
  one Cube, many clients ([docs/proxy.md](docs/proxy.md)).
- **Discovery and network configuration** of Cubes on the LAN.
- **The radio duty cycle respected**:
  a command queue per Cube, the Cube's budget in the log.
- **A service** on Linux (systemd), Windows and macOS,
  with signed updates from the web UI or `massimo update`.
- **The original software** run with a protocol log (`massimo legacy`).

Platforms: Linux on amd64 and ARM (a Raspberry Pi 1 is enough),
Windows 64-bit, macOS on Apple silicon and Intel;
the web UI in any current browser, on a phone or a desktop.

## Documentation

<!-- BEGIN GENERATED PARTIAL docs/fragments/_documents.md - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
The documents of the project, in the README and on the site's docs index.
`packaging/site/build.sh` builds a page of each one listed here,
and fails on a document under `docs/` that is neither listed here
nor named in `packaging/site/site.py` as left unlisted.

### Using it

- [README.md](README.md): what Massimo is, installing it, the server,
  the command line, the versions and channels
- [packaging/README.md](packaging/README.md): the packages and services,
  the apt repository, Homebrew, updates
- [docs/user-manual.md](docs/user-manual.md): the user manual, its first
  chapter the app's login by fingerprint
- [docs/ui.md](docs/ui.md): using the web UI
- [docs/app.md](docs/app.md): the Android app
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

### The API

- [docs/api-v1.md](docs/api-v1.md),
  [docs/api-v1-openapi.yaml](docs/api-v1-openapi.yaml): the HTTP API

### How it works

- [docs/cube-protocol.md](docs/cube-protocol.md):
  everything learned about the Cube, the portal and the radio commands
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

- [GUIDELINES/README.md](GUIDELINES/README.md): how the project is worked on:
  the guidelines, the project's contract and its coding standard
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
<!-- END GENERATED PARTIAL docs/fragments/_documents.md -->

## Installing

Massimo is one binary per platform with the web UI inside;
there is nothing else to install.
Every [release](https://github.com/metaworx/massimo/releases) carries the binaries below,
`SHA256SUMS`, the signed manifest that `massimo update` verifies,
and the build record, `massimo-build.txt`.
Every release so far is a pre-release of the flavour `alpha` (see [Versions](#versions)),
which `releases/latest` skips,
so take the newest release from the page and put its tag in place of `<tag>` below.

| Asset | For |
|---|---|
| `massimo-linux-amd64` | PC or NAS with a 64-bit Linux |
| `massimo-linux-arm64` | Raspberry Pi 3, 4, 5 and Zero 2 W with a 64-bit OS (`uname -m` says `aarch64`) |
| `massimo-linux-armv7` | Raspberry Pi 2, 3, 4 and Zero 2 W with a 32-bit OS (`armv7l`) |
| `massimo-linux-armv6` | Raspberry Pi 1 (A, B, B+), Zero and Zero W (`armv6l`; the armv7 build dies there with "illegal instruction") |
| `massimo-windows-amd64.exe` | Windows PC, 64-bit |
| `massimo-darwin-arm64` | Mac with Apple silicon |
| `massimo-darwin-amd64` | Mac with an Intel processor |
| `massimo_<version>_<arch>.deb` | the Linux binary as a Debian package: `amd64`, `arm64`, `armhf` (every 32-bit Raspberry Pi OS), see [Linux](#linux) |
| `massimo-android.apk` | the Android app, Android 8.0 or later, a client of a server on your network ([app/README.md](app/README.md), and [Android](#android) for F-Droid's app, which installs and updates it); the nightly build's is `massimo-android-nightly.apk`, an app of its own beside it |
| `massimo-android-play.aab` | the same app as Google Play takes it, signed with the upload key; not for a phone |
| `massimo-server-android.apk` | Massimo Server, the add-on to the app above that runs the server on the phone, for 64-bit ARM phones ([docs/user-manual.md](docs/user-manual.md#the-server-on-the-phone)); the nightly build's is `massimo-server-android-nightly.apk` and the devel build's `massimo-server-android-devel.apk`, beside the nightly app |

<!-- BEGIN GENERATED PARTIAL docs/fragments/_trust.md - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
**A binary is only as trustworthy as the place it came from.**
Massimo runs as a service on your network and controls your heating,
so take it from the project's [releases](https://github.com/metaworx/massimo/releases),
its apt repository, its F-Droid repository or its Homebrew tap,
and never from a copy elsewhere:
a mirror, a forum post or a prepared image may carry a changed binary,
and no check of the project's can tell.
`SHA256SUMS` proves that a download arrived as the release has it,
not who built it:
it sits on the same page as the binaries,
and whoever could replace one could replace the other.
Once a binary runs,
`massimo update` checks every later release against the release key compiled into it,
and apt against the repository's key,
so what is left to trust is the first install.
The F-Droid repository's first install is the adding of the repository:
the fingerprint F-Droid's app shows for it must be the SHA-256
of the certificate `app/android/signing/fdroid-cert.pem`,
which the page `/fdroid/` of the site shows too;
the rolling repository of the nightly app has a key and a certificate of its own,
`app/android/signing/fdroid-rolling-cert.pem`, whose fingerprint that page shows
where the site has the repository.
Android takes an update of the app only from the signer of the app installed.
To trust no build but your own, build it from the signed source:
[From source](https://github.com/metaworx/massimo#from-source).
<!-- END GENERATED PARTIAL docs/fragments/_trust.md -->

The build record says how a release was built:
the runner,
the Go version and every library of each binary with its checksum (`go version -m`,
which also reads a downloaded binary),
and the build's whole log;
`SHA256SUMS` and the signed manifest list it.
GitHub's build provenance says who built each file,
the record and `SHA256SUMS` included:
the project's release workflow, at which commit, on a GitHub runner,
signed through Sigstore rather than with the project's keys
(GitHub CLI `gh` 2.67.0 or newer: an older one can report success without a match):

```bash
gh attestation verify massimo-linux-amd64 -R metaworx/massimo
```

`SHA256SUMS.sig` is `SHA256SUMS` signed with the release key,
whose public half is `internal/update/release-key.pem` in the source,
the key `massimo update` checks against
(a `devel` or `nightly` build's with the rolling key, `rolling-key.pem`);
take the key from a checkout of the signed source, not from the release page:

```bash
base64 -d SHA256SUMS.sig > SHA256SUMS.sig.bin
openssl pkeyutl -verify -pubin -inkey internal/update/release-key.pem -rawin -in SHA256SUMS -sigfile SHA256SUMS.sig.bin
```

`serve` reads its settings from the environment or from a `.env` in the
directory it is started from (see [Cube variables](#cube-variables)).
<!-- BEGIN GENERATED PARTIAL docs/fragments/_first-settings.md - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
On the Cubes' LAN the server needs no settings to begin with:
while there are no users,
the web UI, `https://<the box>:8099/`
(the browser warns once about the box's own certificate:
compare its fingerprint with the one in the server's log),
asks whoever opens it from the local network to create the first owner,
in its sign-in card at each load:
**Skip for now** shows the page without an owner until the next load,
and **Keep it open…**, once the page's address is entered there,
stops the asking and leaves the server open to the local network;
an open server answers only its own addresses and names (its host name,
alone or under a private suffix such as `massimo.lan` or the router's `massimo.fritz.box`:
docs/api-v1.md, "Authentication"),
and another name the page is opened by goes into `MASSIMO_ALLOWED_HOSTS`;
and System settings → Cubes lists the Cubes the server finds,
each added with **Add**.
The settings take what discovery and the web UI cannot give:
the address of a Cube that discovery does not reach,
on another subnet or behind a VPN (`massimo discover` lists the Cubes it hears,
with serial and address),
and a token that becomes the owner's key at the first start,
which the API and the web UI then ask for,
so that the web UI asks nobody on the LAN for the first owner:

```
MASSIMO_CUBE_KEQ0000000_ADDRESS=192.168.1.10
MASSIMO_API_TOKEN=choose-a-long-random-string
```
<!-- END GENERATED PARTIAL docs/fragments/_first-settings.md -->

Each Cube accepts a single TCP client,
so close the original MAX! software and stop any other server before `serve` connects;
from then on they connect to the server's proxy instead of the Cube,
see [Server](#server).
The proxy needs TCP port 62910 and discovery UDP port 23272 open to the LAN,
the announcement UDP port 5353,
and the API its port (8099 below) when it listens on a LAN address;
each subsection says what that means for the firewall.
WSL 2 in its default network mode has no LAN broadcast and takes no inbound LAN
connections, so a `serve` there can neither find Cubes nor answer as one,
and `massimo discover` finds nothing (mirrored networking mode on Windows 11 lifts that);
the service belongs on a Linux box or a Raspberry Pi,
a Windows PC or a Mac on the Cube's LAN.

### Linux

A Raspberry Pi is enough, a Pi 1 included
([resource use](packaging/README.md#resource-use));
[Preparing a Raspberry Pi 1](packaging/README.md#preparing-a-raspberry-pi-1)
sets one up without a screen.

**Try it.**
On the box, with the asset for it from the table (here the arm64 one):

```bash
curl -fLO https://github.com/metaworx/massimo/releases/download/<tag>/massimo-linux-arm64
curl -fLO https://github.com/metaworx/massimo/releases/download/<tag>/SHA256SUMS
sha256sum -c SHA256SUMS --ignore-missing
chmod +x massimo-linux-arm64
./massimo-linux-arm64 serve -listen 127.0.0.1:8099
```

with the `.env` from above in the same directory, if any,
then open http://127.0.0.1:8099/ and enter the token or create the first owner;
`-listen :8099` serves the page to the LAN as well,
`-proxy off` leaves the proxy out for a first run.
A firewall on the box must allow incoming 62910/tcp, 23272/udp and 5353/udp,
and 8099/tcp for the page on the LAN (with ufw:
`sudo ufw allow 62910/tcp && sudo ufw allow 23272/udp && sudo ufw allow 5353/udp && sudo ufw allow 8099/tcp`).

**As a service.**
On a Linux with systemd, as root (`-dry-run` only shows what would be done):

```bash
sudo ./massimo-linux-arm64 install -dry-run
sudo ./massimo-linux-arm64 install
```

installs the binary as `/usr/local/bin/massimo`,
creates the system user `_massimo`,
writes the commented template as `/etc/massimo/env`,
which is all a first start needs
(with `-settings .env` on both lines, it copies your `.env` there instead,
and stops where that file is missing),
writes `massimo.service`,
the update helper `massimo-update.path` and `.service`,
and enables them;
it removes the logrotate file an older install wrote,
since `serve` rotates its log itself.
On the template's settings it does not start a new service:
a server without users answers every device on the local network (see "Server"),
so the first start is the owner's:

```bash
sudo -u _massimo /usr/local/bin/massimo user add <name> -role owner
sudo systemctl start massimo
```

or start it and create the owner in the web UI.
With `-settings .env` it starts the service at once;
a service that runs is restarted in any case.
It listens on `:8099` on every interface.
It warns when `MASSIMO_API_TOKEN` is missing,
and refuses a `.env` that `serve` cannot read before it writes anything
([Cube variables](#cube-variables)).
`-listen :80` moves the API and web UI to another address (kept by later installs),
`-no-update-helper` leaves the helper out,
and removes it where an earlier install put it,
`-no-start` only enables.
With several Cubes each needs its own `MASSIMO_CUBE_<SERIAL>_PROXY` address on the box,
see [Install by hand](packaging/README.md#install-by-hand).
Afterwards the settings are in `/etc/massimo/env` (readable by `_massimo` only),
the state in `/var/lib/massimo`, the log in `/var/log/massimo/serve.log` (JSON,
rotated by `serve` itself, readable by the group `adm`) and in the journal:

```bash
sudo systemctl start massimo
sudo systemctl stop massimo
sudo systemctl status massimo
journalctl -u massimo -f                  # or: tail -f /var/log/massimo/serve.log
sudo massimo update -restart massimo.service -health http://127.0.0.1:8099/healthz
sudo massimo install -remove              # -purge: settings, data, logs and user too
```

`-purge` deletes the store, the key file
and the server's local backups in `/var/lib/massimo`:
copy those you want to keep off the box first.
A local backup target in another directory is left alone.

`update` installs the newest signed release the box's update channel takes
([Versions](#versions)) and puts the old
binary back when the restarted server does not report the new version
(`-rollback` goes back by hand);
before it installs, the running server takes a backup of itself, kept 30 days,
asked with the key of the service's settings file ([docs/store.md](docs/store.md),
"Before an update"):
without a key for the server's backups it goes on,
where the backup fails it stops, and `-no-backup` installs without one;
the button under ☰ → Maintenance → Software update in the web UI
asks the helper to do the same,
which needs a user created, or `MASSIMO_API_TOKEN` set.
Running `install` again from a newer binary replaces the binary and the units
and keeps the settings.
Details: [Install with
`massimo install`](packaging/README.md#install-with-massimo-install),
[Moving to another network](packaging/README.md#moving-to-another-network),
[Updating](packaging/README.md#updating).

**As a package.**
On Debian, Ubuntu, Raspberry Pi OS or LoxBerry the release's `.deb` does the
same install through apt:

```bash
curl -fLO https://github.com/metaworx/massimo/releases/download/<tag>/massimo_<version>_arm64.deb
sudo apt install ./massimo_<version>_arm64.deb
```

`<version>` is the tag without its `v`, with a dot for the `-`
(`0.19.0.alpha.2` for `v0.19.0-alpha.2`);
take `_armhf` for a 32-bit Raspberry Pi OS, the Pi 1 included,
and `_amd64` for a PC.
The package creates the user and `/etc/massimo/env` to fill in,
and owns the binary from then on:
`massimo update` says when a release is out and leaves the install to apt,
the web UI's Update has the package's helper run apt for the project's source,
`apt purge massimo` removes it all,
`/var/lib/massimo` with the store, the key file
and the server's local backups in it;
a local backup target in another directory is left alone.
The project's apt repository, `https://massimo.metaworx.ch/apt/`,
makes that an `apt upgrade`:
one suite per flavour, `devel` and `nightly` signed with a key of their own,
the snippet in [The apt repository](packaging/README.md#the-apt-repository),
and each channel's page on the site names its own suite.
The update channel chosen in the web UI switches the suite at the next update.
Details: [Debian package](packaging/README.md#debian-package).

### Windows

**Try it.**
In PowerShell, in a folder of your choice (`curl.exe` comes with Windows 10 and 11):

```powershell
curl.exe -fLO https://github.com/metaworx/massimo/releases/download/<tag>/massimo-windows-amd64.exe
curl.exe -fLO https://github.com/metaworx/massimo/releases/download/<tag>/SHA256SUMS
(Get-FileHash massimo-windows-amd64.exe -Algorithm SHA256).Hash.ToLower()
Select-String massimo-windows-amd64.exe SHA256SUMS
.\massimo-windows-amd64.exe serve -listen 127.0.0.1:8099
```

The two hashes must match.
With the `.env` from above in the same folder, open http://127.0.0.1:8099/.
The binary is not code-signed.
A download with `curl.exe` starts without a word;
one made with a browser carries the mark of the web,
and a double-click on it in Explorer meets SmartScreen's "Windows protected your
PC" dialog with "Unknown publisher"
([screenshot](docs/images/windows-smartscreen-unknown-publisher.png)):
"Run anyway" runs it, and starting it from a console shows no dialog at all.
The installed service and `massimo update` are not affected ([the test
report](docs/reports/windows-test-2026-11-05.md), observation 8).
For the proxy and discovery,
Windows Defender Firewall must let the program receive on TCP 62910, UDP
23272 and UDP 5353 on the private network (the installed service gets a rule for that,
a `serve` started by hand does not),
and the original MAX! software must not be running.

**As a service.**
In PowerShell opened with "Run as administrator", in that folder:

```powershell
.\massimo-windows-amd64.exe install -dry-run
.\massimo-windows-amd64.exe install
```

installs the binary as `C:\Program Files\Massimo\massimo.exe`,
the settings as `C:\ProgramData\Massimo\env` (the commented template,
and the first start is then the owner's, as on Linux:
`& "C:\Program Files\Massimo\massimo.exe" -data "C:\ProgramData\Massimo" user add <name> -role owner`,
then `sc.exe start massimo`;
with `-settings .env` on both lines, a copy of your `.env`)
with the logs `serve.log` and `service.log` next to them,
in a folder only SYSTEM and the Administrators can read,
the service `massimo` ("Massimo" in the Services console: automatic start,
LocalSystem, restarted after 10 s on failure, listening on `:8099`;
`-listen` changes that and later installs keep it) and the firewall rule
"Massimo" for the program on private and domain networks.
On a network Windows classes as public the rule does not apply and other devices
get no answer: `Get-NetConnectionProfile` shows the profile,
`Set-NetConnectionProfile` makes a home network private;
check it again after a reboot, which can match the network to another,
public profile.

```powershell
sc.exe start massimo
sc.exe stop massimo
sc.exe query massimo
Get-Content C:\ProgramData\Massimo\serve.log -Tail 20
.\massimo-windows-amd64.exe install -remove          # -purge: the whole data folder too
```

`-purge` deletes `C:\ProgramData\Massimo` whole:
the settings, the store, the key file, the logs
and the server's local backups in it,
so copy those you want to keep off the box first.
A local backup target in another directory is left alone.

Details: [Windows](packaging/README.md#windows), and the test on a real
PC in [docs/reports/windows-test-2026-11-05.md](docs/reports/windows-test-2026-11-05.md).

**Update.**
An installed service is updated with the installed binary,
again in PowerShell opened with "Run as administrator":

```powershell
& "C:\Program Files\Massimo\massimo.exe" update -check
& "C:\Program Files\Massimo\massimo.exe" update -restart massimo -health http://127.0.0.1:8099/healthz
```

`-check` only says whether a newer signed release is out on the update channel.
Without it, `update` asks before replacing anything (`-yes` skips the question),
downloads the release's Windows binary and verifies it against the signed manifest,
test-runs it,
renames the running `C:\Program Files\Massimo\massimo.exe` to `massimo.exe.prev`,
puts the new one in its place,
and stops and starts the service `massimo` through the service manager.
With `-health` it then waits up to two minutes (`-health-timeout`) until
`/healthz` reports the new version,
and otherwise puts `massimo.exe.prev` back and keeps the failed binary as
`massimo.exe.failed`;
a binary that cannot run as a service is given up by the service manager after 30 s,
so that case ends after about 35 s.
With another `-listen` address give it in `-health`;
over `https://` the certificate is verified unless the host is the loopback
or one of the box's own addresses.
`-version <tag>` installs a given release, older ones too.

```powershell
& "C:\Program Files\Massimo\massimo.exe" update -rollback -restart massimo
Get-Content C:\ProgramData\Massimo\service.log -Tail 10
sc.exe query massimo
```

`-rollback` swaps `massimo.exe` and `massimo.exe.prev` back and restarts the
service (once more goes forward again).
The result is in the command's own output,
in `C:\ProgramData\Massimo\service.log` ("stop requested", "serve stopped",
"stopped", "started as a service", "running",
and any error that ended `serve`), and,
for the service manager's view,
in
`Get-WinEvent -FilterHashtable @{LogName='System'; ProviderName='Service Control Manager'} -MaxEvents 10`.
Running `install` again from a newer downloaded binary also replaces the binary
and keeps the settings.
The Update button under ☰ → Maintenance → Software update
works as on Linux (with
a user created or `MASSIMO_API_TOKEN` set):
the server starts the same `update` in the background,
which stops and starts the service,
rolls back when the new version does not come up,
and logs to `C:\ProgramData\Massimo\update.log`.
Details: [Windows](packaging/README.md#windows)
and [Updating](packaging/README.md#updating) in packaging/README.md.

### macOS

**Try it.**
On macOS 12 Monterey or newer,
in Terminal, with `massimo-darwin-arm64` on Apple silicon
or `massimo-darwin-amd64` on an Intel Mac:

```sh
curl -fLO https://github.com/metaworx/massimo/releases/download/<tag>/massimo-darwin-arm64
curl -fLO https://github.com/metaworx/massimo/releases/download/<tag>/SHA256SUMS
shasum -a 256 massimo-darwin-arm64 && grep massimo-darwin-arm64 SHA256SUMS
chmod +x massimo-darwin-arm64
./massimo-darwin-arm64 serve -listen 127.0.0.1:8099
```

The two hashes must match.
With the `.env` from above in the same folder, open http://127.0.0.1:8099/.
The `arm64` binary is ad-hoc signed, the `amd64` one not signed,
and neither is notarized:
a download with `curl` runs as it is,
one through a browser carries the quarantine attribute and Gatekeeper refuses it
until `xattr -d com.apple.quarantine massimo-darwin-arm64`.
With the application firewall on,
the binary must be allowed to accept incoming connections for the proxy
and discovery (install does that for the service).

**As a service.**
As root, in that folder:

```sh
sudo ./massimo-darwin-arm64 install -dry-run
sudo ./massimo-darwin-arm64 install
```

installs the Linux layout: the binary `/usr/local/bin/massimo`,
the hidden user `_massimo`,
the settings `/etc/massimo/env` (the commented template,
and the first start is then the owner's, as on Linux:
`sudo -u _massimo /usr/local/bin/massimo user add <name> -role owner`,
then `sudo launchctl bootstrap system /Library/LaunchDaemons/ch.metaworx.massimo.plist`;
with `-settings .env` on both lines, a copy of your `.env`),
the state `/var/lib/massimo`,
the log `/var/log/massimo/serve.log` (JSON, rotated by `serve`,
readable by the group `admin`),
and in `/Library/LaunchDaemons` the daemon `ch.metaworx.massimo` (started at
boot without a login, restarted 10 s after a failure, listening on `:8099`;
`-listen` changes that and later installs keep it) and the update helper
`ch.metaworx.massimo-update`.
With the application firewall on, install allows the binary.
Control it with `launchctl`, all with `sudo`:

```sh
launchctl print system/ch.metaworx.massimo                                   # state, PID, last exit
launchctl kickstart -k system/ch.metaworx.massimo                            # restart
launchctl bootout system/ch.metaworx.massimo                                 # stop until the next boot
launchctl bootstrap system /Library/LaunchDaemons/ch.metaworx.massimo.plist  # start again
tail -f /var/log/massimo/serve.log
massimo update -restart ch.metaworx.massimo -health http://127.0.0.1:8099/healthz
massimo install -remove                                                      # -purge: settings, data, logs and user too
```

`-purge` deletes the store, the key file
and the server's local backups in `/var/lib/massimo`:
copy those you want to keep off the Mac first.
A local backup target in another directory is left alone.

The button under ☰ → Maintenance → Software update in the web UI
works as on Linux,
through the helper (its log is `/var/log/massimo-update.log`).
Details: [macOS](packaging/README.md#macos).

**With Homebrew.**
`brew install metaworx/massimo/massimo-alpha` builds the release from source
(nothing needs notarization),
`brew services start massimo-alpha` runs it as you (`sudo` for a daemon at boot),
and the settings are in `$(brew --prefix)/etc/massimo/env`;
brew then owns the binary and `brew upgrade` updates it,
which the web UI's Update runs as you under `brew services` (by hand,
`brew services restart massimo-alpha` then runs the new one),
while `massimo update` says when a release is out.
The rolling channels' formulae are in a tap of their own,
`brew install metaworx/massimo-rolling/massimo-devel` or `massimo-nightly`.
Details: [Homebrew](packaging/README.md#homebrew).

### Android

The Android app, a client of a server on your network,
installs and updates through F-Droid's app from the project's own repository,
`https://massimo.metaworx.ch/fdroid/repo`.
In F-Droid's app add a repository and type `massimo.metaworx.ch`,
then compare the fingerprint it shows with the one on the page
<https://massimo.metaworx.ch/fdroid/>,
which also has a link and a QR code that add the repository.
A second repository, for testing, has the nightly app, `ch.metaworx.massimo.nightly`,
beside this one: its address, `https://massimo.metaworx.ch/fdroid/rolling/repo`,
is not reached by the host, so type it in full; its fingerprint, its link and its QR code
are on the same page, in a part of their own.
It holds the newest version of every minor line (0.17, 0.18 and so on)
of the current major version, and the newest version of every other major version,
so that a phone with an older Android still finds the last version it can run.
The current major version is that of the newest stable release,
or the highest one while no release is stable.
A pre-release (alpha, beta or release candidate)
older than the newest stable release is left out.
Every version is signed with the app's key, the same as the release's APK:
someone who installed the APK from the release is updated from the repository.
Until the first stable release the newest alpha is offered;
from then on the page says how to turn on beta versions in F-Droid's app,
which the pre-releases need.
The address and the repository's key are for good.
Details: [The F-Droid repository](packaging/README.md#the-f-droid-repository),
and [app/README.md](app/README.md) for building the app.

### From source

<!-- BEGIN GENERATED PARTIAL docs/fragments/_build.md - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
Every release can be built from its signed tag,
with git, make and Go 1.26 or later (<https://go.dev/dl/>):

```bash
git clone https://github.com/metaworx/massimo.git
cd massimo
git -c gpg.ssh.allowedSignersFile=/dev/null verify-tag <tag>
git checkout <tag>
make
```

`verify-tag` checks the tag's signature.
With no signer it trusts (`/dev/null`), git prints the key's fingerprint,
then `No principal matched.`, and exits 1;
the fingerprint must be `SHA256:R3Ihevc2jMppLJtKIhmpfRmulpf7DXuWBFbCjaU3qcs`,
which the guidelines' README names as well, under "Verifying a release",
<https://gitlab.com/metaworx/open-source/mwx-guidelines>,
on a host this repository does not control.
The key itself is deliberately not given here:
whoever could change the tags could change the line naming it.

`make` runs the tests and builds `./massimo` for this machine,
`make build` without the tests;
`make linux-armv6` builds for a Raspberry Pi 1, `make linux-arm64` for a 64-bit
Raspberry Pi OS, `make windows` for Windows,
and `make cross` every release binary, all into `dist/`.
Each of them bundles the web UI's parts first, `make ui`,
with esbuild from its Go module, which the first build downloads
as it does the other modules;
`go build ./cmd/massimo` alone stops at the missing
`internal/server/ui/parts.js` until `make ui` has made it.
The binary goes in as a release's does,
`sudo ./massimo install -dry-run`, then without `-dry-run`
(`-settings .env` on both copies your `.env` as the settings).
It follows the tag's flavour, `alpha` for an `-alpha.N` tag,
so the web UI and `massimo update` say when a release is out,
and they install the project's binary, checked against its signed manifest;
to stay on your own builds, build the next tag and run `install` again,
which replaces the binary and keeps the settings.
A tag up to v0.12.0-alpha.1 follows `HEAD` instead, which has no releases,
unless built with `make CHANNEL=alpha`;
a build of anything but a release tag is `devel`,
and follows the `devel` builds.
<!-- END GENERATED PARTIAL docs/fragments/_build.md -->

The other targets: `make linux`,
`make linux-armv7` and `make darwin` (both Mac architectures) build one more
release binary each; `make build-release` adds the build record,
`SHA256SUMS` and the release manifest; `make vet`,
`make test` and `make clean` do what they say;
`make clean-tests` removes what the test suites leave in the checkout,
their results and caches,
and `make distclean` both and what make installed into it, never `.env`,
a store or a cache that every checkout shares;
`make race` runs the race detector on the packages whose goroutines meet,
and `make fuzz` each fuzz target for `FUZZTIME` (10 s).
A build from `main`, or any other branch, is of the flavour `devel`
and follows the `devel` builds,
unless `MASSIMO_UPDATE_CHANNEL` or the setting `update.channel` names another channel,
see [packaging/README.md](packaging/README.md#updating).

## Server

```bash
massimo serve -listen 127.0.0.1:8099
```

keeps every Cube from the environment connected (one connection and one command
queue per Cube) and serves a JSON API: `/api/v1/cubes`,
`/api/v1/cubes/{serial}` (with rooms;
`PUT` and `DELETE` change and remove the Cube, `POST /api/v1/cubes` adds one),
`/api/v1/settings` (the stale threshold, the intervals and the retentions),
`/devices`, `/devices/{rf}`,
`PUT …/devices/{rf}/setpoint` and `PUT …/rooms/{id}/setpoint` with
`{"mode":"manual","temp":21.5}`,
`{"mode":"auto"}` or `{"mode":"vacation","temp":17,"until":"2026-11-10 12:00"}`,
`PUT …/devices/{rf}/lock` with `{"locked":false}` for the key lock,
`/backup?format=yaml`,
`POST …/restore/plan` and `POST …/restore` to restore a backup the way
`massimo restore` does (plan first, then send;
`GET …/restore` for the progress), and `/events` as server-sent events;
see [docs/api-v1.md](docs/api-v1.md) and the OpenAPI description in
[docs/api-v1-openapi.yaml](docs/api-v1-openapi.yaml).
Who may do what: users with roles in the store, each request carrying a
session from a sign-in or an API key as `Authorization: Bearer`
(a script takes a key: `POST /api/v1/login` takes a password
of `auth_version` 1 only),
the role granting the capabilities a route needs (setpoints, configuration,
pairing, users, …) and `GET /api/v1/me` saying which;
the audit (`GET /api/v1/audit`) records every request that changes something
and the commands (`GET /api/v1/commands/{id}`) its steps on the Cube's queue,
with `Idempotency-Key` answering a retry without a second radio command.
`MASSIMO_API_TOKEN` (or `-token`) becomes the owner's key at the first start,
and is the one token without a store (`serve -addr`);
while there are no users the API is open to the local network only,
an integration's users not counting,
and the first owner is created with `massimo user add` or by the web UI from
the local network.
See docs/api-v1.md, "Authentication".
The web UI's settings and colour schemes follow a signed-in user with the
capability `preferences` to every browser (`/api/v1/me/preferences`),
each with a switch to keep it on one device; a guest's stay in its browser.
A web UI, plain HTML and JavaScript embedded in the binary,
is served at http://127.0.0.1:8099/ :
one tile per room with the measured and the set temperature with a thermometer
and a gauge icon, up/down chevrons that send two seconds after the last click,
AUTO,
MANU and a MORE menu (Eco, Comfort, Holiday…)
plus an info and a cog button for the device list and the configuration,
a House tile whose ECO, AUTO,
COMFORT, MANU and HOLIDAY open a one-screen panel
with mode, duration and room selection,
vacation per room inline, the device list with coloured mode badges,
offsets and locks, live updates plus polling with **Refresh now**,
the Cube clock in the browser's or the Cube's time zone,
an Expert mode switch for the technical details in My settings,
a Rooms button (a house) and ☰ at the right of the header,
☰ holding the log, Cube settings, System settings, Maintenance,
System info and Personal settings,
a per-room configuration area (name, temperatures, boost and descaling,
device names and offsets, moves,
the week programme with a day editor that edits the days sharing a programme together,
copy of rooms' settings to other rooms), a help button next to every setting,
and a log view of the Cube's events.
The page speaks English, German, French, Italian,
Dutch and Polish (from the browser, or chosen in the settings),
from the translation files in `internal/server/ui/i18n/`, one per language.
[docs/ui.md](docs/ui.md) describes how to use it.
It is meant for the LAN.
The listener defaults to localhost.
Its port always speaks TLS, and plain HTTP beside it:
the first byte of a connection tells which.
Over TLS it presents the box's own certificate (below),
and, where a public certificate is set, that one for its names.
Plain HTTP is answered to this computer itself
(its loopback, or the address the connection reached),
to the trusted proxies (`-trusted-proxies`),
and to the callers `-plain-http` names (`MASSIMO_PLAIN_HTTP`,
`massimo install -plain-http`): addresses and CIDRs, or `all`.
Only `all` means everyone:
`0.0.0.0/0` covers every IPv4 caller and no other,
`::/0` no IPv4 caller.
From anyone else a `GET` or `HEAD` is redirected to `https://` on the same port,
and any other request is refused with 403 `plain_http_refused`;
the log names the setting that would allow the caller,
once a minute for an address.
A request that came through a reverse proxy which is not trusted
(it carries `X-Forwarded-For` or another forwarding header)
gets the 403 whatever its method, and is not redirected.

**Upgrading** from a release that answered plain HTTP to everyone:
a reverse proxy on another host, or in a container network,
must be named in `MASSIMO_TRUSTED_PROXIES`,
or the requests through it are refused;
a program that calls over plain HTTP from another host,
such as an integration, a script or a monitoring check,
needs `https://` or a place in `MASSIMO_PLAIN_HTTP`;
an app that saved an `http://` address of the server needs `https://`;
with `files` or `acme`,
a connection by address now gets the box's own certificate,
also where the public one names that address,
so an app that pinned the public one there asks again;
after a rollback to an older release,
an app that saved the server with `https://` and the box's certificate
cannot reach one set to `off`;
and a browser on the LAN that opens `http://<the box>:8099/`
is redirected to `https://`,
where it warns about the box's certificate once per device
and asks to sign in again.

`-tls files -tls-cert <pem> -tls-key <pem>` (or `MASSIMO_TLS_CERT`
and `MASSIMO_TLS_KEY` in the settings) adds a public certificate,
any certificate you have, presented for the names it is for;
the chain after the server's certificate as every ACME client writes it;
the files are re-read when they change,
so a renewal by certbot or acme.sh needs no restart,
only a deploy hook that copies the files where the service user can read them
(`massimo install -tls-cert … -tls-key …` does that once,
see [packaging/README.md](packaging/README.md)).
The box's own certificate needs no setup, and is served in every mode:
the server has a certificate authority (CA) of its own,
whose key derives from the box's key file,
and the CA signs the certificate the server serves
to every name and address that no public certificate is for,
and to a client that names no host.
`-tls off` (the default) and `-tls self-signed` both serve it alone;
with `self-signed` the update helper and the `massimo` commands on the box
call the server over `https://`, with `off` over `http://`.
The certificate is for the box's names
(its hostname, `<hostname>.local`, `localhost`, its addresses,
the name it announces on the LAN, `massimo-<id>.local`,
and the names you add),
is kept in the data directory's `tls/`,
is valid 825 days and is renewed 30 days before the end.
`-local-names <list>` (`MASSIMO_LOCAL_NAMES` in the settings,
which `massimo install -local-names` writes and `off` takes out)
names further names and addresses of the box's own certificate,
in every mode of `-tls`, a public domain among them;
with `off` and `self-signed`, `-tls-names` (`MASSIMO_TLS_NAMES`) does the same;
with `acme` it names the public certificate instead,
and with `files` it is ignored, since the file has its names.
A name is served by one certificate only:
the public one for its names once it is loaded,
the box's for everything else.
A Let's Encrypt certificate past its end counts as not loaded;
your own certificate files keep their names when expired.
So the box's certificate lists no DNS name that the loaded public certificate covers,
wildcards included,
and is issued again when that overlap appears or goes away.
A name moves from the box's certificate to Let's Encrypt
with `-tls acme -tls-names <name>`:
the box's certificate answers for it, where it lists it,
until Let's Encrypt's is there,
and the CA certificate stays, so no device installs it again;
then take it out of `-local-names`.
The CA may sign server certificates alone,
and for the local scope and your names alone:
names below `.local` and `home.arpa`, `localhost`, the box's short name,
the private, link-local and loopback addresses,
and the names and addresses of `-local-names`
(and of `-tls-names` with `off` and `self-signed`).
Beside them it signs only the certificate of the signed answer
(docs/api-v1.md, "The signed answer"),
which names nothing of the box and is no server's.
A short or added name that is a public suffix, under which anyone registers
(`box`, `casa`, `co.uk`, `ck`),
is permitted itself and nothing below it (`https://box/`, not `x.box`);
a wildcard of one (`*.com`) is refused.
The short name is the one the CA was first made with, also after `-renew`:
a box renamed since adds its new name to `-local-names`.
A name or an address outside, such as a public address
or the box's name in a router's own domain,
is left out of the certificate and named in the log:
add it to `-local-names` and the next start makes the CA certificate again
with it, with the same key;
`massimo tls self-signed` then puts it into the server's certificate
(the `massimo tls` commands here run as the service's user,
`sudo -u _massimo massimo tls …`, on Linux;
for macOS, Homebrew and Windows see [docs/ca.md](docs/ca.md)).
A name taken out of the settings leaves the server certificate
at the next start,
but a CA certificate made again keeps what the one before permitted,
so the name stays in the CA's,
and a start logs what it may still sign that no setting names.
`massimo tls ca -renew` makes it again from the current settings alone;
devices that installed the old one keep the wider limit
until they install the new one.
A public name that the CA newly may sign is warned of once,
in the log or by the command that made it:
get such a name a certificate from a public CA.
Every browser warns once per device:
compare the fingerprint in its certificate details with the one in the log,
in `massimo config` or in `massimo tls show` on the box,
before signing in, as the page asks (`/healthz` carries it too,
but over the connection in question).
A browser that has the CA installed warns no more,
also after a renewal or a new address.
It then takes, inside that limit, whatever the CA's key signed:
whoever takes the box's key file, or a backup that holds it,
can pose to it as any host there,
your router among them,
which the browser's exception for the one certificate does not allow.
So install it only where the limit was seen applied:
Windows, macOS, desktop Linux and Safari on iOS 27 or newer.
**On Android use the app, and install no CA certificate.**
☰ → **System info** shows the CA's fingerprint and its limit
and offers the certificate for download (`/ca.crt`, without a sign-in),
and `sudo -u _massimo massimo tls ca > massimo-ca.crt` writes it on the box
(`massimo tls show` prints its fingerprint, to compare before installing,
and the names it may sign);
[docs/ca.md](docs/ca.md) has the steps for each system.
A CA certificate made again, for a new name or by `-renew`, is installed again.
A box whose address changed gets a new certificate with
`massimo tls self-signed`, which a running server takes up at once.
`massimo tls self-signed -names <list>` adds names by hand,
which later certificates keep until `-names` is given again
(`-names ""` takes them out).

**Upgrading** a box that already served `-tls self-signed`:
its first start with the CA replaces the certificate,
so every browser warns once more;
an app that trusted the old certificate follows the box's statement
to its CA by itself
([docs/api-v1.md](docs/api-v1.md), "Key statements").
The old certificate's key signs that statement and is then deleted.
**Server backups made before the upgrade still hold that key**
(`tls/self-signed.key`):
whoever can open one can sign a statement
that leads an app which has not moved yet to a CA of their own.
Delete those backups, or encrypt them again for keys only you hold.
A rollback to the release before makes itself a new self-signed pair,
which browsers and apps ask about once more.
A server given its own certificate files, or `-tls acme`,
now presents that certificate for its names alone:
an address, another name and a client that names no host
get the box's own certificate.

`-tls acme -tls-names <name>` gets a certificate from Let's Encrypt for a
DNS name that resolves to the box, and renews it by itself:
the validation reaches the box on port 443 (a router forwards its public
443 to the server's port; the name's record is the public address,
dynamic DNS where it changes), by TLS-ALPN-01 on the listener itself,
or with `-tls-http :80` by HTTP-01 on a plain port 80 as well,
which then redirects to `https://<name>:443/`,
the port the router forwards, whatever `-listen` says.
`-acme-email` gives the account a contact address;
the account key and the certificates live in the data directory's `tls/acme/`.
A client that names no host, as one does for an address (`https://127.0.0.1`,
the update helper's health check among them),
gets the box's own certificate.
Let's Encrypt allows five failed orders an hour per name,
so experiments use its staging directory
(`-acme-directory https://acme-staging-v02.api.letsencrypt.org/directory`,
which `massimo install` takes too and writes into the settings).
`-acme-dns-hook <script>` takes the DNS-01 challenge instead,
the script by its absolute path (`massimo install` refuses a relative one):
the server asks the script to set and clear a TXT record under `_acme-challenge.<name>`,
so no port has to be open, the name may point at the box's LAN address,
and wildcards (`-tls-names '*.example.net,example.net'`) work;
`packaging/acme-dns-hooks/infomaniak.sh` and `cloudflare.sh` are the scripts
for a zone at Infomaniak or at Cloudflare (they need `curl` and `jq`);
for any other provider an ACME client that knows its API,
such as acme.sh, lego or certbot, writes the files of `-tls files` instead
(see [packaging/README.md](packaging/README.md)).
A certificate that ends within two weeks, or an order that has not succeeded,
is a warning in the log, in `/healthz` and under the page's header.
Over a connection that showed a public certificate
the server tells browsers to use `https://` for that host for a year
(`-hsts <days>`), never with the box's own certificate;
a browser that saw that refuses `http://`,
and any certificate it does not trust, until the days are up,
so before dropping the public certificate or going back to plain HTTP,
run the server once with `-hsts 0` over it,
which clears it.
A reverse proxy with TLS in front works as before and sets its own HSTS;
the UI needs the same token as the API either way.
`-trusted-proxies <addresses or CIDRs>` tells the server which peers'
`X-Forwarded-For` to believe,
so the lockout and the first-owner form see the real client,
and the page works under a path prefix such as `/massimo/`
([docs/reverse-proxy.md](docs/reverse-proxy.md), with nginx and Caddy samples).
The Android app asks the server to vouch for such a proxy:
name the proxy's host name in `MASSIMO_PUBLIC_URL`,
or better give its certificate files in `MASSIMO_PROXY_CERTS`,
which a proxy reached by an address by number needs
(`-proxy-certs`, the certificate alone, never the proxy's key;
[docs/reverse-proxy.md](docs/reverse-proxy.md), "The app behind the proxy").
The box also tells signed-in apps and pages where it is reached at home,
so that they get there while the public address is not:
its own addresses, or those of `MASSIMO_LAN_ADDRESSES`
where the server cannot see them
(in a container, or behind a proxy while it listens on the loopback),
and the proxy's of `MASSIMO_PROXY_LAN_ADDRESS`.
`-log <file>` (or `MASSIMO_LOG`) appends the log,
including every device state change, to a file as well,
one JSON object a line, made 0640;
stderr, and so the journal, stays plain `key=value`.
`-log-format json|plain` (or `MASSIMO_LOG_FORMAT`) sets both,
and `-log-file-format` and `-log-process-format` (`MASSIMO_LOG_FILE_FORMAT`,
`MASSIMO_LOG_PROCESS_FORMAT`) win over it for the file and for stderr;
`-log-process-format none` writes nothing on stderr.
`serve` rotates the file itself, on every platform:
once it would grow past `-log-rotate-size` (10M),
at once when its last line is in another format,
and on SIGHUP and a reload from the API,
so a fresh file is one **Reload now** or `systemctl reload massimo` away.
`serve.log.1` is the newest rotated file, the older ones are gzipped,
and the oldest is deleted only while more than `-log-keep` (8) are kept and
the others still cover `-log-keep-min` (5M), so that many small files stay
(`MASSIMO_LOG_ROTATE_SIZE`, `MASSIMO_LOG_KEEP`, `MASSIMO_LOG_KEEP_MIN`).
The old file's last line says so, and the new file's first,
which is a line `log_rotated` in the web UI's log too.
Every line says whose it is, `source=` (`system`, `server`, `cube`,
`device`, `queue`, `proxy`, `store`, …), and `cube=` where it concerns one;
every event of the web UI's log is one line as well,
with its `kind=` and, for a command's, `command=`,
written from the same record as the log's row.
`-log-level debug` (or `MASSIMO_LOG_LEVEL`; `info`, the default,
`warn` and `error`) adds the Debug lines,
such as every failed attempt to reach a lost Cube
and every command the proxy passes on to it;
the level is read at the start,
and a change in the settings file waits for the next restart, as listed below.
Every other command takes `-log-level` before its name,
`massimo -log-level debug watch`.
A restart from the API (`POST /api/v1/restart`, for the capability `restart`)
stops the server as SIGTERM does and exits with status 75,
which systemd, launchd and Homebrew answer with a start;
a Windows service runs `massimo restart` instead,
which stops and starts the service through the service manager.
`-restart` (or `MASSIMO_RESTART`) says when it is offered:
`auto` where a service manager starts the server again, so not in a terminal;
`exit` always, exiting 75 for whatever runs `serve`,
such as Docker's `--restart`;
`off` never.
`sudo massimo restart` restarts the installed server from a prompt as well.
`-allow-reboot` (or `MASSIMO_REBOOT=on`; `-allow-reboot=off` to say no)
lets the owner reboot the computer
`serve` runs on from the API and the web UI (`POST /api/v1/reboot`,
for the capability `reboot`, which only `owner` has),
60 seconds after the request or after the delay it names, 0 to 3600:
under systemd and launchd through the root helper
that `sudo massimo install -reboot-helper` installs
(and `-no-reboot-helper` takes out again),
as the Windows service by itself,
and never in a terminal, in Docker or as Homebrew's service
([packaging/README.md](packaging/README.md), "Rebooting from the web UI").
The switch is the owner's, off by default:
`on`, `true`, `yes`, `1` or `enabled` switch it on,
`off`, `false`, `no`, `0`, `disabled` or nothing off, in any case;
another value stops `serve` at the start,
and switches the reboot off with a warning when the settings file is read again.
`serve` applies a change of `MASSIMO_REBOOT` in the settings file at once,
unless `-allow-reboot` was given.
`serve` reads its settings file again while it runs:
it looks at it every five seconds,
and reads it once a change has held for one more look,
and on Unix also on SIGHUP (`systemctl reload massimo`),
which checkpoints the store too;
`POST /api/v1/reload` does what SIGHUP does, on every system
(☰ → Maintenance → **Reload now** in the web UI).
Both rotate the log file and checkpoint the store whatever the read finds,
a file that does not parse or cannot be read included.
`MASSIMO_API_TOKEN` applies at once, as at a start, unless `-token` was given;
every other setting that changed is listed by `GET /api/v1/restart`
as applying at the next restart.
A value the next start would refuse is also a warning in the log,
the web UI's included, with the start's own error:
`MASSIMO_LOG_LEVEL=deubg`,
or an unchanged `MASSIMO_TLS_HTTP` once `MASSIMO_TLS` is no longer `acme`.
A file that does not parse, or is there but cannot be read,
changes nothing and is such a warning too,
since every command stops on it at its start;
the warning names the bad line by its number and never quotes it.
A missing one changes nothing either, as an editor may be replacing it.
A line the read sets aside (see "Cube variables") is a warning too,
on the process's log and in the log after "the settings file: ", but no refusal:
`GET /api/v1/restart` and the web UI's **Restart** do not name it.
A start that finds one says it in the log after its start,
so that the warning stays until a read finds the file fixed.
`GET /api/v1/restart` and `POST /api/v1/reload` name what the next start refuses
until a read finds nothing refused,
and ☰ → Maintenance says it under **Restart**,
without blocking the restart.
A setting a flag fixes is the flag's, now and at the next start,
and one the process environment sets wins over the file's;
the warning names the path of `MASSIMO_TLS_KEY` by its variable.
The reload checks the log's level, formats and rotation,
`MASSIMO_HSTS`, `MASSIMO_TRUSTED_PROXIES`, `MASSIMO_RESTART`, `MASSIMO_SIGHUP`,
`MASSIMO_REBOOT`, `MASSIMO_ANNOUNCE`, `MASSIMO_COMMON_PASSWORDS`,
`MASSIMO_KEY_IN_BACKUPS`,
the TLS settings, the files they name,
and a Cube's `_IGNORE`;
a check runs where one of its settings changed since the start,
so a certificate file broken since then, its settings unchanged, is no warning.
It does not check `MASSIMO_LISTEN`, its syntax included,
nor what fails on the box rather than on the value,
which the next start still may:
the file of `MASSIMO_LOG`, the store of `MASSIMO_DATA`
and the listener of `MASSIMO_TLS_HTTP`;
every packaged service gives `-listen`, `-log` and `-data` itself.
`-sighup` (or `MASSIMO_SIGHUP`) says what SIGHUP does:
`reload`, `stop` as SIGTERM does,
or `auto`, a reload under a service manager or after `nohup`,
and a stop in a terminal, where SIGHUP means that the terminal closed.
A SIGHUP that is a reload but comes while `serve` starts,
before it is ready, is logged as a warning and ignored:
the settings were just read and the log file just opened.
Every six hours (`-refresh`,
`0` to switch it off) `serve` reconnects to each Cube,
in turn with the queued commands, and re-reads everything the Cube holds,
so a write the Cube acknowledged but did not apply cannot leave the server's
copy wrong for long.
After a configuration write it reads the device's configuration again for about
six minutes until the device has taken it,
once only for a write that changes nothing,
and after radio writes it reconnects once for the Cube's budget if radiograms
were pending, at most every 15 minutes (only while `-refresh` is on).
Writes that a client of the proxy (below) sends,
such as the original software's, are followed up the same way.
The log lists every wakeup and every radio command the Cube accepted,
with its duty cycle and free slots.
`serve` asks each Cube for its device list every 10 seconds (`-poll`),
as the original software does: the Cube answers it from its memory,
without radio time.
`-poll 0` asks never, as `watch -poll 0` does:
the server then reads the device list with each connection's greeting,
the periodic refresh's (`-refresh`) and a refresh's through the API among them,
for a test that wants no line of the server's own between its steps
(the web UI's suite runs so, `tools/ui-test/README.md`).
Between these polls the connection's TCP keepalive probes the Cube.
A Cube that stops answering, as one whose network cable is out, is lost
once it leaves two polls in a row unanswered,
within two polls and ten seconds (30 seconds by default),
and on Linux already when three keepalive probes go unanswered,
about 30 seconds after the last traffic:
`serve` logs `cube connection lost`,
and its proxy stops answering discovery for it, refuses new clients
and closes its clients once the Cube has been lost for two minutes
([docs/proxy.md](docs/proxy.md)).
`serve` holds the lost connection open for 45 minutes (`-cube-hold`,
0 not at all), since a Cube keeps a session whose end it never saw
and refuses every other client meanwhile, for 41½ minutes on one occasion
([docs/cube-protocol.md](docs/cube-protocol.md),
"Lessons from the hardware days"):
after an outage of the network of the box running `serve`,
such as a router's restart,
the Cube answers on the held connection once the network is back,
and `serve` logs `cube connection re-established` with `held=true`.
The hold ends earlier when the Cube closes the connection,
when discovery finds the Cube at another address,
or when the Cube has answered discovery for three minutes without the connection resuming;
`serve` logs `cube held connection ended` and connects anew,
at most a minute apart, until the Cube answers.

The Cube serves only one LAN client at a time,
so `serve` is itself a Cube for everyone else:
it listens on port 62910 on every interface (`-proxy <addr>[:<port>]`,
repeatable, `-proxy off` to disable) and answers UDP discovery.
A listener that cannot listen,
on an address the host does not carry yet or a port in use,
is tried again, at most 30 seconds apart, until it listens.
Every other massimo command and the original software connect to the host
running `serve` (`-addr <serve host>`) and work beside it:
reads are answered from the server's copy,
writes go through its queue to the Cube.
The original software keeps only one discovery answer per serial,
and the real Cube answers first,
so give the server a different serial for discovery with `-proxy-serial`,
for example the real one with the first letter changed,
or block the Cube's UDP answers on the PC's firewall.
See [docs/proxy.md](docs/proxy.md).

`serve` announces itself on the LAN by mDNS (UDP port 5353) as `_massimo._tcp`,
so that `massimo discover`, the apps and any DNS-SD browser find it unasked,
such as `avahi-browse -r _massimo._tcp` or `dns-sd -B _massimo._tcp`:
the instance is the box's host name,
the SRV record its API's port on the host `massimo-<node>.local`,
and the TXT record its node (`node`), version (`v`),
that it serves TLS (`tls`) and the SHA-256 (`fp`) of the box's own
certificate, which a connection to its address gets,
and which an app compares before it trusts it;
for the integrations, where the API is reached (`url`: `MASSIMO_PUBLIC_URL`,
else the address a trusted reverse proxy serves the server at,
as the last signed-in request through it said, else the server's own),
the installation's name (`loc`),
whether integrations may ask to be registered (`reg`), and `api=1`,
`GET /healthz` listing the features.
An open server answers that name and the host of `MASSIMO_PUBLIC_URL`
beside its addresses and host name;
`MASSIMO_ALLOWED_HOSTS` (comma-separated) adds others,
such as a CNAME or a container's name (docs/api-v1.md, "Authentication").
A server that announces itself also looks for Home Assistant on the LAN (`docs/api-v1.md`,
"Integrations").
It is on by default where `-listen` is reachable from the LAN,
and off on a loopback address;
the setting `announce` (☰ → Maintenance,
**Announce on the LAN**) switches it, at the next start,
and `-announce` (or `MASSIMO_ANNOUNCE`), where given, wins over it,
taking the same values as `MASSIMO_REBOOT`, and `-addr` announces nothing.
A box behind a reverse proxy listens on the loopback,
so it announces itself only with the setting or the switch on.
A switch alone is on, and its value goes after `=`, as `-announce=off`:
`serve` refuses `-announce off`, which would set it on and leave `off` and the
flags after it unread.
It shares port 5353 with the system's own responder (avahi, mDNSResponder,
Windows' mDNS);
where no interface takes multicast, as in a container without it
or before the network is up,
`serve` logs that it is not announced, runs on,
and announces itself once one does.
Interfaces come up one after another,
as IPv4 by DHCP after the Wi-Fi's own IPv6 address:
`serve` looks for one more every ten seconds in the first five minutes
and every two minutes after that,
and announces itself on it at once.

`serve` refuses a new password that is one of the commonest
(["Command line"](#command-line), `massimo user`).
`-common-passwords=off`, or `MASSIMO_COMMON_PASSWORDS=off`,
turns that off, for a test server, say;
the switch takes the same values as `MASSIMO_REBOOT`.
The log then warns at each start,
and System info says that common passwords are accepted.
The list is checked under `GODEBUG=fips140=only` too
(["SHA-1 under `fips140=only`"](#sha-1-under-fips140only)).

The key file, `identity.key` in the data directory, is the one file that opens
the users' passwords and the sealed secrets of the store,
and the box's CA key derives from it.
The server's backups hold it only with `-key-in-backups` (or
`MASSIMO_KEY_IN_BACKUPS=on` in the settings file;
`massimo install -key-in-backups` sets it), the same kind of switch.
With it they hold the key of the server's own certificate too
(`-tls self-signed`);
without it a restore issues a new certificate.
One backup holds it without the switch: the one taken before a restore that
changes the key, which stays on the box.
Without the switch a backup restores users and sign-in only where the key file is named
again (`massimo store restore -identity-key <file>`), and the server warns,
as a log line and an alert that a holder of `backup.server` settles,
until a copy is kept elsewhere or the option is on (`docs/store.md`,
"The key file").

### SHA-1 under `fips140=only`

For a security reviewer.
`GODEBUG=fips140=only` is Go's strict FIPS 140-3 mode,
in which the standard library refuses SHA-1,
since its validated module holds SHA-2 and SHA-3 alone.
Massimo lifts that refusal on purpose in two places,
each by `crypto/fips140.WithoutEnforcement`;
the rest of the program stays enforced.

The codes of authenticator apps, the second factor of a password sign-in:

- **Where:** `mac` in [`internal/totp/totp.go`](internal/totp/totp.go),
  whose function given to `WithoutEnforcement` holds the HMAC-SHA-1 and
  nothing else.
- **For what:** to compute a code (TOTP, RFC 6238),
  which must be the one the user's app computes.
- **Why it is acceptable:** the apps compute HMAC-SHA-1, the standard's
  default, and many pass over a request for another hash
  and show codes that are never right.
  The attacks known on SHA-1 are collisions, which HMAC does not rest on.
- **Without it** there would be no second factor in that mode.

The list of common passwords:

- **Where:** `digest` in
  [`internal/password/common.go`](internal/password/common.go),
  whose function holds the SHA-1 call and nothing else.
- **For what:** to look a new password up in the list of common passwords,
  in the server and in `massimo user`.
- **Why it is acceptable:** the list is a public one, Have I Been Pwned's
  [Pwned Passwords](https://haveibeenpwned.com/Passwords).
  The embedded list is built from its SHA-1 edition and holds no passwords,
  so it can only be matched by SHA-1
  (the NTLM edition is no FIPS hash either).
  SHA-1 protects nothing there: it is no security function,
  and the hash is compared and dropped, never stored or sent.
  Passwords are stored as before, without SHA-1.
- **Without it** the server would accept common passwords in that mode.

In that mode System info says so, and `GET /api/v1/system` has `fips_only`.

### Moving to a new box

A new box takes over from an old one by a server backup of the old box
(`massimo store backup`, or Maintenance → Server backups) and its key.
Install Massimo on the new box and open its page before anyone is made there
and before a Cube is added:
the sign-in card that asks for the first owner offers **Start from a backup…**
while the new box holds no Cube, room or integration,
since it takes no backup of itself first.
Choose the backup's file, or the target that holds it (WebDAV,
Nextcloud, SMB, S3 or a directory of the new box;
for SFTP download the file first),
paste its key or read it from its file, and **Open with the key**:
the card says what the backup holds and what it replaces.
A backup without an enabled owner is refused.
**Start from this backup** takes every part of it, its users and sign-in,
settings and targets, integrations, Cubes and history,
then the server restarts and the old box's users sign in as before.
The key is used for that start alone and stored nowhere.
The old box's identity is taken only where ticked, best once the old box is off,
and its settings file and certificate files likewise where the new box may write them.
This is open only while the new box has no user,
to anyone on the local network who has the backup and its key,
as making the first owner is (docs/api-v1.md, "A new box from a backup").
On the box itself, `massimo store restore <file> -scope all -key key.txt` does the same,
through the running service, or on the store with the service stopped:
a new box, without a regular user or a key, takes no backup of itself first,
and the command says so.

### A stolen key

Where the key file, `identity.key`, or a copy of the box's data may be in other
hands, stop the service and give the box a new key:

    sudo systemctl stop massimo
    sudo -u _massimo massimo store new-key
    sudo systemctl start massimo

It seals the sealed secrets again, removes every password and ends every
sign-in, and makes a new CA certificate and push key; API keys stay.
Then set the owner's password
(`sudo -u _massimo massimo user passwd <name>`),
and in every browser that installed the old CA certificate remove it and
install the new one
(`sudo -u _massimo massimo tls ca > massimo-ca.crt`).
The app follows by itself on the LAN,
and a browser with notifications subscribes again when the page is next opened.
**A copy of the old key file still opens the secrets of every backup and copy
of the store made before:**
change those secrets where they are issued,
and where the copy came with a backup or the data directory,
reissue the public certificate and change the settings file's secrets too.
What else to do: [docs/server.md](docs/server.md), "A stolen key".

### Screenshots

The web UI against the fake Cube, light and dark,
and a room's tile with its week programme:

![The Rooms page, light](docs/screenshots/rooms-1100-light-en.png)

![The Rooms page, dark](docs/screenshots/rooms-1100-dark-en.png)

![A room's tile with its week programme](docs/screenshots/config-week-1100-light-en.png)

The whole set is in [docs/screenshots/](docs/screenshots/),
taken by `make ui-screenshots` (tools/ui-test/README.md),
and as a slideshow:

![The web UI, page by page](docs/screenshots/slideshow.gif)

## Command line

`massimo help` lists the commands; the ones useful today:

```bash
massimo backup -addr <cube-ip> [-out backup.yaml]
```

saves rooms, device names, thermostat settings, week programs, NTP servers
and time zone rules, together with the raw protocol lines, as JSON or YAML.

```bash
massimo restore -addr <cube-ip> -from backup.yaml -dry-run
```

compares a backup (which may be edited by hand) with the Cube and shows what
would be written;
without `-dry-run` it asks and then sends only the differences,
respecting the radio duty cycle.
Each device's live state (mode, setpoint, measured temperature,
valve) is in the file for information;
`-state` re-applies mode and setpoint too.
Pairing cannot be restored over the LAN:
devices missing from the Cube are listed,
and the restore can be repeated after they have been paired again.

```bash
massimo status
massimo watch -addr <cube-ip>
massimo fakecube -greeting internal/protocol/cube/testdata/cube-fw0113-greeting.txt
```

`status` lists every device the Cube knows, grouped by room,
with its last state and whether the Cube holds state for it at all:
after a Cube restart every device is "not reported" until it transmits again,
window contacts only on a window change,
and the Cube discards room commands while a room has such a member,
so the room is marked not ready (`-json` for machines).
A device's communication error shows as `ERROR`,
with the type of the radiogram that failed, `ERROR(TimeInformation)`.
`watch` prints state changes as they happen;
`fakecube` serves recorded data on port 62910 so everything can be tried without hardware,
and with `-discovery 127.0.0.1:23273` it also answers UDP discovery as a further
Cube (`-discovery-serial`),
which `serve -discover-target 127.0.0.1:23273` finds.
`-pair 0a010d,0abcde,TEQ0000001` adds a device that joins pairing mode two seconds
after `n:`, a copy of the greeting's 0a010d as 0abcde in no room,
and joins again after it was removed (a fourth field sets the delay);
once it joined, a new connection's greeting lists it too,
its C line and its entry in the device list, until a `t:` deletes it.
Put into a room, its C line names the room, as the Cube's does once the
device took the set group radiogram (0x22).
An `m:` the fake can read, its blocks since `00`,
is the room and device list of every greeting after it, as a Cube keeps it.
`-free-slots 50` makes the S replies and the greeting's H line say 50 free memory slots,
a Cube that holds no radiogram;
without it the S replies say `0x31`, one radiogram pending,
for which a `serve` with its periodic refresh on reconnects to read the
budget two minutes after a write, and the H line says the greeting's own.
`-clock` keeps the H line's date and time at this computer's time in the
Cube's own time zone, as a Cube whose clock is right;
without it they are the greeting's own,
which `serve` finds off and warns of once (it checks a Cube's clock at each greeting).

The fake carries out the radio commands it acknowledges, as the devices do:
a setpoint or mode (to every thermostat of the room for a room command),
a boost,
which ends by itself after the device's boost time (`-boost-for` to shorten it),
a day's programme, the preset temperatures, the valve settings, the key lock,
a wall thermostat's display and the device's group:
set group (0x22) names its room in the device's C line,
and remove group (0x23) clears it where it names the room the C line names,
while a device refuses one naming another room and is flagged with it,
as the test Cube showed (docs/cube-protocol.md);
the device list and the C lines then show the change,
also in a new connection's greeting.
An `r:` clears the communication error of the devices it lists,
with or without `-apply`, and keeps the type of the radiogram that failed,
as the Cube does (docs/cube-protocol.md).
`-apply-after 30s` applies each command that long after the S reply,
as a device confirms it after its wakeup,
and `-apply=false` acknowledges only, as the fake did before.
`-fixture rooms` serves a built-in house instead of `-greeting`:
a room with a wall thermostat and two radiator thermostats,
one with three radiator thermostats at different temperatures,
and one with a shutter contact alone.
`-control 127.0.0.1:62911` serves a control over HTTP, on loopback only,
for tests that drive the fake from outside:
`PUT /devices/<rf>/state` with JSON such as `{"actual_temp": 18.5, "battery_low": true}`
(also `mode`, `setpoint`, `valve_pct`, `window_open`, `error`, `link_error`,
`panel_locked`, and `reported: false` for a device the Cube holds no state for),
`POST /devices/<rf>/remove` and `/restore` to take a device out of its room's
lists and bring it back, `POST /drop` to make the clients connect again and
read the greeting,
`POST /reset` to put the fake back as it started and drop the clients,
which read it anew (the greeting's devices, states, rooms and M lines,
no `-pair` device joined, no silence, and nothing acknowledged before it
applied after it),
and `GET /devices` for the device list;
`POST /silent` and `DELETE /silent` pull the Cube's cable and put it back
(the fake keeps its connections and holds every line meanwhile),
`POST /release` forgets a dead session (below),
and `GET /connections` counts the connections so far and open now.
`-single-client` serves one client at a time, as the Cube does:
while a client is connected, another client's dial times out (on Linux;
elsewhere its connection is closed at once).
A client that leaves while the fake is silent is a session whose end the outage lost,
and the fake holds it for `-hold-dead` (41 minutes by default,
as a Cube did on 2026-11-13), refusing every client meanwhile,
until `POST /release` or an `R` to `-discovery`, which restarts the fake.

```bash
massimo discover
```

`discover` lists the Cubes on the LAN (serial, IP, MAC, RF address, firmware,
the gateway it uses, and whether the Cube takes its address by DHCP or has a
static one) via the UDP broadcast the original software uses,
marking `proxy` a massimo serve that answers as a Cube:
it answers neither `N` nor `c`, and its MAC is not eQ-3's `00:1a:22`
or its address is an announced server's,
and then the massimo servers that announce themselves by mDNS (name, address,
TLS, version, node; `-json` prints both lists);
it needs UDP port 23272 and a real LAN interface (not WSL 2).

The portal commands, `portal` (a fake portal server that decrypted what a Cube sends)
and `portal-crypto` (the AES helpers for the Cube's portal encryption),
are gone: the Cube's firmware was not extracted,
so the key from its QR code serves nothing.
They are kept on the branch `archive/portal`.

```bash
massimo netconfig -addr <cube-ip>
massimo netconfig -addr <cube-ip> -static <ip> -gateway <gw> -netmask <mask> [-dns <a>[,<b>]]
massimo netconfig -addr <cube-ip> -dhcp
massimo netconfig -sn <serial> -broadcast -dhcp
massimo netconfig -addr <cube-ip> [-sn <serial>] -reboot
```

`netconfig` reads a Cube's network configuration over UDP 23272 (`-json` too):
the addresses in use, and the stored static configuration,
which with DHCP on is only the fallback.
It writes a static address with DHCP off, or DHCP on.
A write shows the current and the new values and asks first (`-yes` skips that),
checks that the ip and the gateway lie in the netmask's subnet,
keeps the Cube's encryption flag as read,
and re-reads the result after the Cube's restart (a static address applies at
once and is followed by a restart, as the original software does;
DHCP makes the Cube restart by itself);
`-dry-run` prints the frame and sends nothing.
A wrong configuration strands the Cube on an address nothing can reach.
The way back is `netconfig -sn <serial> -broadcast -dhcp`,
broadcasts that only the Cube with that serial takes:
it reads the stored configuration first and changes only the DHCP flag, or,
when the read gets no answer, sends zeros for the addresses,
which loses the stored fallback (192.168.0.222/16 from the factory) without restoring it;
a Cube that moved networks may need a power cycle.
`-reboot` restarts the Cube with `R`,
as **Reboot the Cube** in System settings → Cubes does (`POST /api/v1/cubes/{sn}/reboot`,
docs/api-v1.md):
a Cube that still holds the old connection of a server whose network went down
refuses every other client until it lets go, after up to about 40 minutes,
and the restart frees it at once.
A restart drops the radiograms the Cube has not delivered,
and its rooms refuse commands for a while after it;
the command cannot see how many are pending (the web UI and the API show
the server's count), so it warns and asks first (`-yes` skips that).
On the box of a running `serve` the Cube answers `serve`'s port:
give the serial with `-sn` there, and the answer to `R` goes to `serve`.

```bash
massimo link
massimo link -no-qr
```

`link`, on the box that runs `serve`, prints the link that adds this server
to the Android app, and on a terminal its QR code, for the first device:
the phone's camera opens it, or it is pasted into the app's Add form,
and no fingerprint is compared.
It reads the store and the settings `serve` runs with
(docs/api-v1.md, "The link");
a box behind a reverse proxy sets `MASSIMO_PUBLIC_URL`
for the link to carry that address,
or, where it is not set, gives its certificate files in `MASSIMO_PROXY_CERTS`,
which name exactly one host,
and `MASSIMO_LAN_ADDRESSES` names the box's addresses
where the server cannot see them.
System info in the web UI and the app's Server info show the same.

```bash
massimo credits
massimo credits preact
```

`credits` lists everything a build of Massimo includes, for any platform,
a line each with its name,
version (Go's and each Go module's the one the binary was built with),
licence and where it comes from,
a module that only another platform's build links with `-` and "Go module,
in another platform's build",
"and others" where its files are under other licences too,
then what an entry includes and the crates those are built with,
whose licence texts, collected for Massimo,
are among its files (the Rust crates in the web UI's OPAQUE client,
`opaque.LICENSE-3RD-PARTY`),
as System info's **Credits and licences** does from the same embedded list;
`credits <name>`, the name as the list prints it, prints that entry's licence,
the text of each of its files with the licence it is known by.
It needs no store, no settings file and no running server;
a name the list does not hold is an error that names `massimo credits`.

### Cube variables

The Cubes are configured in the environment or in `.env` in the current
directory (`KEY=VALUE` lines,
`-env <file>` or `MASSIMO_ENV_FILE` for another file,
`-no-env` for none;
the environment wins over the file).
A name given twice takes its first line, at a start as at a reload,
and `massimo config` names its lines;
on Windows a name in two cases is given twice,
as `MASSIMO_X` and `massimo_x` are one variable there.
Names are upper case, but for the serial in a Cube's line:
on Windows the start takes `massimo_listen` as `MASSIMO_LISTEN`,
and so do a reload and `massimo config`;
on Linux and macOS such a line is set aside, a Cube's line too
(`line 3 sets MASSIMO_LISTEN in another case, ignored: names are upper case`),
and a Cube's variable named in another case in the environment is not read,
`MASSIMO_CUBE_KEQ0000000_Name` where `MASSIMO_CUBE_keq0000000_NAME` is.
A UTF-8 byte order mark at the file's start is skipped,
and UTF-16 text, as PowerShell 5.1's `>` or `>>` writes it, is refused:
save it as UTF-8.
A line without a name is ignored, and so is a `MASSIMO_ENV_FILE` line:
name the file with `-env`.
Every command but `version` and `help` warns of a line set aside on stderr at its start,
by its number and never its value
(`warning: /etc/massimo/env: MASSIMO_HSTS is given on lines 3 and 4; the first wins`),
`massimo config` lists them after the settings,
`serve` says them in its log too, and `install` among its warnings,
on Linux and macOS those of the settings file it installs,
on Windows those of the one it keeps, unless the command's start read it.
`install -settings` refuses a path that is not there, with the system's error,
and a file `serve` cannot read, with the error `serve` gives:
UTF-16 text, a line that is not `KEY=VALUE`, a line too long to read.
It refuses a value the next start refuses too, and a `-tls` option alike,
every one on a line of its own, in the start's words,
the file read as that start reads it after the install:
`-tls` and its options in place of the file's,
the `-tls-cert` and `-tls-key` pair loaded where it is,
a path where the service opens it,
a relative one at the service's working directory, `/var/lib/massimo`,
and on macOS the service's `-log-process-format none`.
It refuses them before it installs anything,
also where a settings file is kept and the file would not be copied.
A settings file a re-install keeps it reads as `serve` does,
but skips a line that is not `KEY=VALUE` with a warning,
and warns of a value the next start refuses,
so that an upgrade does not fail on it,
on Windows before it stops the service.
What `install` cannot check stays the start's refusal:
whether the service user may read a file or run the DNS hook;
on Windows, whose service manager picks the service's working directory,
the TLS settings beside a relative path, with a warning;
and the box's state at the start, such as a port already taken,
or the server's own certificate, which only the start makes.
On Linux and macOS the service user, the owner of `/etc/massimo/env`,
reads that file alone and keeps its data in `/var/lib/massimo`,
from any directory, as `sudo sshd` reads sshd's own configuration;
`-env`, `-no-env` or `MASSIMO_ENV_FILE` turns both off.
Keep the file out of git; `massimo config` shows what is in effect,
secrets redacted, as is the value of a name it does not know.

`serve` keeps the Cubes in its own store instead,
`massimo.db` in the data directory (`-data <dir>` before the command name,
or `MASSIMO_DATA`; else the current directory,
so a terminal run puts it next to `.env`, or the service user's;
the installed services pass the state directory,
see [packaging/README.md](packaging/README.md#the-store)).
At every start `serve` adds to the store each Cube of the file it does not know yet,
logged as `cube added from the settings file`;
that is how the first start after the update takes the file over,
and how a Cube added to the file by hand later is still picked up.
From then on the store wins for that Cube: `_ADDRESS`, `_NAME`, `_PROXY`,
`_PROXY_SERIAL` and `_IGNORE` are read from the store,
and a line of the file that differs is logged at the start
(`settings file differs from the store, the store wins`,
with both values) and shown on the Cube in `GET /api/v1/cubes` (`file_differs`)
and under System settings → Cubes in the web UI, which offers the file's value.
That page, and `POST /api/v1/cubes`, `PUT` and `DELETE /api/v1/cubes/{serial}`,
add a Cube, change its name, address, proxy and hidden devices,
and remove it while `serve` runs.
A removed Cube keeps its settings and history in the store: found again,
it is added as new, or restored with them (**Restore** in the web UI,
`"restore": "<uuid>"` in the API).
`massimo config` prints, per Cube,
which value is the store's and which line of the file differs.
`MASSIMO_API_TOKEN`, `MASSIMO_LISTEN`, `MASSIMO_LOG`, `MASSIMO_LOG_LEVEL`,
`MASSIMO_LOG_FORMAT` and the other `MASSIMO_LOG_…`,
the TLS and update variables and `MASSIMO_CUBE_SN` stay in the file only,
and every command other than `serve` keeps reading all of its lines as before.
`-addr` and `-sn` still pick a Cube for one run and write nothing for it;
`serve -addr` runs without the store altogether (no `massimo.db` is opened or created,
found Cubes are not kept).
`massimo store backup <file>` writes a consistent copy of the store,
also while `serve` runs (copying `massimo.db` alone can miss the last writes,
which are in `massimo.db-wal` until a checkpoint,
at the latest at a clean stop),
`store migrate` creates or migrates it without starting `serve`,
`store new-key` gives the box a new key file in the place of a stolen one
(["A stolen key"](#a-stolen-key)),
and `store info` prints its schema version,
node and row counts (also in the web UI, ☰ → System info → Store,
as `massimo config`'s settings are under Settings in effect,
secrets and the values of unknown names left out).
The copy holds the database alone:
`identity.key` beside it is kept with it,
since without it no password of `auth_version` 2 signs in
and no sign-in provider's client secret opens (packaging/README.md,
"The store").
Run as the service user they act on the service's store from any directory,
for example `sudo -u _massimo massimo store info`.
`store downgrade -to <version>` takes the store back to what a binary for that
schema version opens (its `store info` says "this binary: N"),
for going back to an older release after a migration it cannot read:
run with the newer binary and the service stopped,
it undoes the newer migrations by their down parts,
and leaves the file as it was as `massimo.db.before-downgrade-<version>` (docs/store.md,
"Migrations").
`update`'s rollback does it by itself.
A rollback from 0.22 to 0.21 or older disables every guest and every scoped user,
those who hold a stay among them, since 0.21 knows no scope and would give
each its role's whole reach;
an owner turns each back on by hand,
and one turned on has its role's whole reach there.
`store keygen -kind pq` or `-kind classic` makes a key for the server's backups,
encrypted zips of the store and the files beside it.
The kind has no default, and the two are not mixed:
`pq` is post-quantum, `age1pq1…` and about 2000 characters long;
`classic` is X25519, `age1…`, and goes beside an `ssh-ed25519` key.
With `-out key.txt` the secret key goes to that file, mode 0600, never over one,
and the public key the server takes is printed;
without, the secret key goes to standard output.
`store inspect <file>` prints a backup's manifest, which box signed it
and whether its payload is intact, without the key;
`store decrypt <file> -key key.txt -out <dir>` opens it into an empty directory,
as `age -d -i key.txt` does with its `payload.age`,
and says which box made it.
`serve` makes such a backup each night at 03:30 (the setting `serverbackup.time`)
once the owner has given a key, copies it to its targets
(`backups/` in the data directory at first) and keeps each target's retention.
A night's backup missed while `serve` was down is made five minutes after its start,
but with `-backup-catch-up=false`, which leaves it to the next night,
as the UI tests' servers do, whose fresh store has missed every run.
`store backup` without a file makes one now,
`-target <name>` to that target alone and `-label <text>` in plain in its manifest;
`store backups` lists them with their copies,
`store push <id> <target>` copies one to a target and `store pull <id> <target>`
fetches a target's copy to the local target, where it stays until it is deleted.
`store restore <file|id> -scope users,cube:KEQ0000000 -key key.txt` restores the
scopes named (`settings`, `users`, `integrations`, `units`, `cubes` or `cube:<serial>`,
`history`, `all`), each replaced whole,
a pinned backup of the store taken first;
`-identity` takes the backup's `node.id` and `tenant.id`,
`-identity-key <file>` names the key file of a backup that holds none
(the server's backups hold it only with `-key-in-backups`,
`MASSIMO_KEY_IN_BACKUPS=on`,
and the one taken before such a restore; docs/store.md, "The key file"),
`-env` its env file and `-tls` its TLS files,
each file replaced kept beside as `<name>.before-restore`
(but for the key of the server's own certificate);
`-plan` prints what it would do and changes nothing.
The key is read into memory and written nowhere.
A new box, without a regular user or a key, takes no backup of itself first
and says so on standard error;
through its open `serve` it takes a file and every scope, `-scope all`
("Moving to a new box").
On the store, without a `serve`, the restore needs the store alone:
stop the service first.
These five go through this box's running `serve`, with `MASSIMO_API_TOKEN`,
found by the address it publishes in the data directory (`serve.api`)
and proved by its node, and act on the store otherwise,
one job at a time with serve's; a restore through `serve` restarts it.
Every update first takes one to the local targets, kept 30 days:
the web UI's, the night's and `massimo update`'s, which `-no-backup` skips.
The details are in docs/store.md, "Server backups",
and the API's in docs/api-v1.md, "Server backups".

`massimo user` manages the users of the store from the box (docs/api-v1.md,
"Authentication"):
`user add <name> -role operator` asks for the password twice (`-no-password` for
a user with keys only,
`-password-stdin` to read it from standard input for scripts,
`-expires <RFC 3339>` for a guest's end,
`-code` to print a one-time code, good once for 7 days,
with which the user signs in and chooses a password), `user list`,
which shows each user as the page does (SHOWN AS:
an integration's user by the chain "<the integration's name> › <its display name>",
with ", as <login name>" where it is linked), `user passwd <name>`
(with `-code` the password is removed and such a code printed),
`user rename <name> <new name>`,
which asks for the password again since it goes with the name (`-no-password` to
leave the user with its keys), `user disable <name>` and `user enable <name>`,
`user totp <name> off` takes the user's second factor away and ends its
sessions, for a user who lost the phone and the recovery codes;
it prints a one-time code, good once for 7 days,
which the next sign-in asks beside the password, and lists the user's API
keys, which keep working unless `-revoke-keys` removes them
(`user list` shows who has a factor or a code;
the web UI tells the user of the reset),
`user totp <name> code` makes a new one-time code for a user without a factor,
`user token <name> -label Loxone` prints a new API key once,
`user tokens <name>` lists the user's sessions and keys with their ids,
and `user revoke <name> [<token id>]` revokes one token or every one,
with the keys a revoked key made and theirs, which it names by id
where they are not among the tokens it names.
A new password has 8 to 64 characters; 15 or a few words are better.
It is none of the commonest passwords,
by Have I Been Pwned's [Pwned Passwords](https://haveibeenpwned.com/Passwords):
the 10,000 seen most often, but those too short for the rule anyway,
as typed or lower-cased;
`MASSIMO_COMMON_PASSWORDS=off` takes them, for a test server, say.
They are refused under `GODEBUG=fips140=only` too
(["SHA-1 under `fips140=only`"](#sha-1-under-fips140only)).
It contains no name of the user's or the box's, whatever the case:
not the login name, the display name or a word of either,
not the first label of the box's host name, not `massimo` or `maxcube`,
each a word where it has 4 letters or more.
A password set before stays valid,
but `user rename` asks for one again:
where the old one is shorter, a common one or holds the new name,
give a new one there,
or `-no-password`, which leaves the user with its keys only.
A password set with `user add` or `user passwd` is of `auth_version` 2:
the command registers it by OPAQUE in its own process,
with the browser's key stretching, so the web UI signs in with it and the
server keeps no hash (docs/store.md section 6).
A script signs in with an API key, not a password.
An owner who lost the password is given a new one with `user passwd <name>`:
once the server has had a password, the settings file's key sets none
without the owner's password (docs/api-v1.md, "The password asked again").
It opens the store beside a running `serve`;
run as the service user it acts on the service's,
for example `sudo -u _massimo massimo user add anna -role operator`.
Run by anyone else without `-data` or `MASSIMO_DATA`,
it uses a store in the current directory and creates none there:
it refuses, and names the service's command where the service is installed,
since a store of its own would be nobody's and `serve` would never see the change;
`store migrate` refuses the same.
Each change ends its line with the store it was written to,
and a store other than the service's draws a warning on the box that runs the service.
The audit records what it did with the remote `cli`,
and the log a change line of each, by the command line (docs/ui.md, "Log").
With `MASSIMO_API_TOKEN` set, the first start of `serve` creates the user
`owner` with the token as its API key, so the token keeps working;
without it, the first owner is created with `user add <name> -role owner`
or with the form the web UI offers on the local network while there are no users.
The first regular user, made either way, whatever role `user add` gives it,
or from the token,
closes the open server and is told what was set up before it and still works,
where anything was: `user add` prints it on a second line,
a part for each list
(`still in effect from before this user: 1 integration (Kitchen); roles added or changed: viewer; check them in System settings`), the web UI in its toast, and the log keeps it as a warning until it is marked seen (docs/api-v1.md, "Authentication").

Users may also sign in through an OpenID Connect provider beside their password,
such as Nextcloud, Google or Microsoft:
the owner adds the provider in System settings → Sign-in providers
and assigns users their e-mail in System settings → Users;
what to register at the provider is in docs/oidc.md.

Only the Cube's own settings have a per-Cube form with the serial in it,
`MASSIMO_CUBE_<SERIAL>_ADDRESS` for `MASSIMO_CUBE_ADDRESS`,
which wins for that Cube;
the plain form applies to any Cube unless the table says otherwise.

| Variable (per-Cube form) | Meaning |
|---|---|
| `MASSIMO_CUBE_<SERIAL>_ADDRESS` | The Cube's address, host[:port]. `serve` serves every Cube that has one. |
| `MASSIMO_CUBE_<SERIAL>_PROXY` | The address of a running `massimo serve` that answers as this Cube. Every command except `serve` connects to it instead of the Cube, because the Cube serves one client at a time and `serve` usually holds that connection; `serve` listens on it. When the proxy does not answer within two seconds, the command prints a warning and connects to the Cube's own address: during the few seconds `serve` restarts, for example after an update, that direct connection takes the Cube's only slot and keeps `serve` from reconnecting until the command ends. Before the command name, `-no-direct` (`massimo -no-direct status`, for scripts) makes that an error instead, and `-direct` skips the proxy and connects to the Cube itself even when the proxy answers; the two exclude each other, and `-addr` always wins. For `serve` the plain form only with a single Cube in the file. |
| `MASSIMO_CUBE_<SERIAL>_PROXY_SERIAL` | The serial `serve` uses in UDP discovery replies for this Cube, see [docs/proxy.md](docs/proxy.md). For `serve` the plain form only with a single Cube in the file. |
| `MASSIMO_CUBE_<SERIAL>_IGNORE` | Radio addresses to hide, comma separated, in addition to room 255 (below). |
| `MASSIMO_CUBE_<SERIAL>_NAME` | A user-friendly name the API and the UI show next to the serial. For `serve` the plain form only with a single Cube in the file. |
| `MASSIMO_CUBE_SN` | The Cube to use when no `-sn` is given. |
| `MASSIMO_DATA` | The data directory, where `serve` keeps `massimo.db` (also `-data <dir>` before the command name); default the current directory, `/var/lib/massimo` for the service user. |
| `MASSIMO_ACME_EMAIL` | With `-tls acme`: the certificate authority account's contact address (`-acme-email`). |
| `MASSIMO_ACME_DIRECTORY` | With `-tls acme`: the certificate authority's directory, default Let's Encrypt's (`-acme-directory`). |
| `MASSIMO_ACME_DNS_HOOK` | With `-tls acme`: the script for the DNS-01 challenge, by its absolute path (`-acme-dns-hook`, "Server"). |
| `MASSIMO_GITHUB_TOKEN` | Optional GitHub token for `massimo update` and the server's update checks: it raises GitHub's limit of 60 requests an hour per address. |

`-sn <serial>` selects a Cube:
every command then reads that Cube's variables and, without an address,
discovers the Cube on the LAN; with `-addr` instead,
the serial the Cube reports selects them.
`-addr` always wins over the variables.
`serve -sn <serial>` serves that one Cube instead of every configured one.

`serve` serves every Cube its store has as configured.
From the file it takes over every Cube with an `_ADDRESS`, and also, by serial,
every Cube with a `_NAME` or a `_PROXY` but no `_ADDRESS`;
the one given with `-sn` or `MASSIMO_CUBE_SN` is served for the run when nothing
else is configured.
A Cube without an address is connected at the address it answers UDP discovery from,
and reconnected when that changes.
A key alone does not make `serve` take a Cube.
A lone `MASSIMO_CUBE_ADDRESS` without a serial is served from the file,
beside the Cubes of the web UI too, until the Cube reports its serial,
and then added to the store;
its proxy listens on the plain `MASSIMO_CUBE_PROXY` from the start,
before the serial is known.
A Cube added in the web UI beside it is another Cube,
with a proxy only on an address of its own.
Where that is the plain Cube itself, `serve` serves it once:
a plain address equal to its address, the Cube's port where one gives none,
or a host name and an IP of it, either way round, at that port,
ties the plain lines to it at the start,
and so does the serial the plain Cube reports.
The start looks the names up for 2 s at most, and only until the tie is saved;
a name with the IPs of several Cubes ties none, and the log names them.
`massimo config` shows the same tie.
The plain lines are then that Cube's, compared with its row, whose values win,
as for its other lines in the file:
a plain `MASSIMO_CUBE_PROXY` that differs from the row, an empty one included,
is shown on the Cube with its button and listens nowhere.
The log says so: take the plain lines out of the file,
or take a value from the file in the web UI.
A plain `MASSIMO_CUBE_PROXY` without the plain address is the proxy of the one
Cube with lines of its own in the file, and `serve` ignores it otherwise.
Beside the variables of one Cube, such as its `_PROXY`,
the plain `MASSIMO_CUBE_ADDRESS` is that Cube's when `MASSIMO_CUBE_SN` names it,
as for the other commands.
`serve` runs discovery at the start and every 30 minutes (`-discover-interval`,
`0` for only on request through the API,
but for a Cube it can only connect through discovery,
`-discover-target <host>` to ask given addresses instead of broadcasting,
`-discover-listen <addr>` for a socket on another address than UDP 23272,
which only a test's fake Cube answers to),
lists Cubes it finds that are not configured in the API (`GET /api/v1/cubes`
with `"configured": false`),
keeps them in the store so that they are still listed after a restart,
and logs a configured Cube that answers from another address than configured,
once until that changes,
and gives it as the Cube's `found_elsewhere` in the API.
A lost Cube is searched for at once and every minute until it is back,
one with a fixed address only where the interval is not `0`,
and followed to its new address where it follows discovery.
`-poll`, `-refresh` and `-discover-interval` win for one run over the store's
settings `poll_interval`, `refresh_interval` and `discover_interval`,
and `-stale-after` over `stale_after` and `stale_after_wall` (`duty_wait`,
how long radio commands wait at a used-up duty cycle, has no flag),
also below the hour the API allows, so that a test sees a thermostat go stale;
the settings then name the flag (`fixed_by`),
a value set through the API meanwhile is stored,
and a start without the flag takes it,
and Maintenance shows those intervals read-only,
and Maintenance → Limits those thresholds.

Room 255 is the room for hidden devices:
a device that is paired but never reports blocks every command to the room the
Cube counts it in, and the Cube never drops it,
so the way out is to park it in room 255 on the Cube (edit a backup and restore it,
see docs/cube-protocol.md).
Every massimo command,
the API and the proxy then hide that room and its devices without any configuration,
so `status` on another computer and the original software do not see them either,
and `restore` keeps them exactly as the Cube has them.
The devices in `MASSIMO_CUBE_<SERIAL>_IGNORE` (for `serve`,
the Cube's hidden list in the store) are hidden in the same way.
`-show-hidden` before the command name (`serve -show-hidden` for the server;
`-show-ghosts` and `-no-ignore` are older names) shows and touches them for one run,
for example to move a device out again.

## Original software

```bash
massimo legacy -out max-session.log
```

starts the original MAX! software (Java 8, installation directory
`C:\ProgramData\MAX` by default, `-dir` otherwise) and prints only the
protocol-relevant lines: API and gateway calls, radiograms, send results,
and the Cube search (the interfaces it binds to, the adapters it tries,
how many gateways it found).
The software never prints the LAN lines it writes, not even at debug level,
so `legacy` reconstructs them from the logged gateway calls (`s:`, `t:`, `m:`,
`z:`, `c:`, `l:`, `n:`, `x:`, `q:`) and prints each beneath its call,
marked `lan (derived)`.
`-out` saves the complete output, `-all` shows it, `-width` shortens long lines.
With `serve` running, point the software at the serve host rather than the Cube:
in its Cube list pick the entry with the serve host's address (started with
`-proxy-serial`, it appears under that serial).

## Versions

Development happens on `main`.
`make release <flavour>` tags `main` as the next release of that flavour,
`alpha`, `beta`, `rc` or `stable` (also `make release FLAVOUR=<flavour>`,
or `make release-alpha` and its siblings),
which CI tests, builds, signs and publishes,
and then fast-forwards the branch `release/<flavour>` to it.
Before the release commit it dumps the store the release writes
into `internal/store/testdata/releases/` and commits it,
for the migrations' tests of every later binary (docs/store.md, "Migrations");
that needs go, curl, jq, python3 and sqlite3, and about a minute.
Everything below `v1.0.0`, and every version with a suffix (`-alpha.N`,
`-beta.N`, `-rc.N`), is a pre-release;
only a plain `vX.Y.Z` from `v1.0.0` on is stable.
Below `v1.0.0` a minor release may break things.
The version is the newest one any release has:
`make release alpha` counts the suffix up (`v0.2.0-alpha.2`),
`make release beta` and `make release rc` cut that version's next beta or rc,
and `make release stable` that version itself, `v0.2.0`.
A new feature or breaking change starts the next minor
(`make release alpha BUMP=minor` gives `v0.3.0-alpha.1`),
a fix of a stable release the next patch (`make release stable BUMP=patch`),
and `BUMP=major` the next major.
The next tag never sorts before one already out:
no alpha after that version's beta, no pre-release after its stable release
(`packaging/next-version.sh` says which `BUMP` starts the next one).
`make release` without a flavour stops,
and so it does with `VERSION=` or `RELEASE=`:
those are the build's, `make build-release`,
which `make release` was until 2026-11-12.

A release is made on `main`, or on a line's maintenance branch (below),
checked out, clean and equal to its `origin` copy.
`make release <flavour>` cuts `CHANGELOG.md`'s `[Unreleased]` into the release's
section with `GUIDELINES/shared/tools/changelog.sh`,
commits it on that branch as `chore(release): vX.Y.Z-beta.N`,
and tags that commit,
signed, with the section as the tag's message,
so the tag carries the release notes, and the GitHub release shows them.
It then pushes the branch and the tag together or not at all;
CI's run of the tag waits for the whole suite before it releases
(`GUIDELINES/project/CI.md`, "Releases"),
and moves `release/<flavour>` once the release is out,
so that the branch names what that flavour's boxes are offered.
It refuses when the branch's head is released already,
when `changelog.sh check` finds something,
and when `[Unreleased]` holds no bullet.
The release commit also carries `app/version.json`, the Android app's version
and its versionCode, which `packaging/app-version.sh` counts
and `changelog.sh check` holds to the changelog's newest release
([app/README.md](app/README.md), "Versions").
`make release <flavour> DRY=1` shows what it would cut, tag and push,
and does none of it;
`ASSISTED_BY=agent:model` gives an agent's release commit its `Assisted-by` trailer.

At a line's feature freeze, `make freeze <x.y>`
(also `make freeze FREEZE=<x.y>`) cuts the maintenance branch `maint/<x.y>`.
`main` moves on to the next line, `x.(y+1)`.
It runs on `main`, checked out and equal to `origin/main`,
and the guidelines' `changelog.sh freeze` pushes the branch
and a signed commit that changes `packaging/line` alone, or nothing
(see "The release line", below);
it refuses where that branch exists, where the name is not two numbers (`0.17`),
where a release of a later line is out, where the line file says another line,
and where `[Unreleased]` holds a bullet,
and `DRY=1` shows what it would do and pushes nothing.
No local branch moves: `git pull --ff-only` brings `main` along.
From then on `main` takes the next line's features,
and `maint/<x.y>` the line's completions and fixes:
a pull request for x.y alone targets `maint/<x.y>`,
and every x.y release is cut there with `make release <flavour>`,
which counts the tags of x.y and the lines before it
(`BUMP=minor` starts a line that has no release yet,
`BUMP=patch` is a fix of its stable release).
On `main`, `make release` refuses a version of a frozen line.
Whoever merged into `maint/<x.y>`, or released there,
merges it upward into `main` straight away, with a `merge:` commit,
so that `main` holds every fix.
CI tests a push to `maint/<x.y>` as one to `main`,
but the `devel` and `nightly` builds and the site stay `main`'s.
An old maintenance branch releases nothing after the next freeze,
but for a security fix.
`release/<flavour>` only moves forward, so such a release,
of a version older than one already out, leaves `release/<flavour>`
and the Homebrew formula as the newer one made them.
Its run makes the repositories and deploys the site
([packaging/README.md](packaging/README.md), "A release of an older line").
Approve one release run at a time.
The store's migrations are numbered in blocks of 100:
the line keeps numbering in its block,
and `main`'s next migration starts at the next hundred,
which `make freeze` prints;
a fix `main` needs as well gets a guarded copy at the top of `main`'s block
(docs/store.md, "Migrations").

Every release has a flavour, from the least stable to the most:
`devel`, every commit of `main` whose tests passed;
`nightly`, once a day the newest of those;
`alpha`, the `-alpha.N` tags; `beta`, the `-beta.N` tags;
`rc`, the release candidates, `-rc.N`; and `stable`, a plain `vX.Y.Z`.
`devel` and `nightly` are one GitHub release each,
`release/devel` and `release/nightly`, replaced in place,
signed with a key of their own that boxes accept for those two alone.
Every flavour is also an apt suite and a Homebrew formula,
`massimo-alpha` to `massimo` for stable,
and `massimo-devel` and `massimo-nightly` in the tap `metaworx/massimo-rolling`,
each holding its own releases and every more stable flavour's.
A box follows an update channel, one of those names,
and takes its channel's releases and every more stable flavour's:
a box on `alpha` takes a later beta, rc or stable release too.
Its channel is `MASSIMO_UPDATE_CHANNEL`, else the setting `update.channel`,
else its build's flavour;
every channel's newest build is at `release/<channel>`,
a branch for the numbered flavours, a tag for the rolling ones.
The documentation of each channel's newest build is on the site,
<https://massimo.metaworx.ch/docs/>, with `main`'s beside it
(see [packaging/README.md](packaging/README.md#the-site)).
Boxes get each release from `massimo update` or the web UI
(see [packaging/README.md](packaging/README.md#updating)).
`make` builds carry the version of `packaging/version.sh` (see "The release line", below),
`go run` builds report the commit only with `go run -buildvcs=true`.

### The release line

`packaging/line` names the release line the branch builds for, `X.Y`,
in its first line that is not blank or a comment
(the rule of the guidelines' `changelog.sh release-line`).
On `maint/X.Y` it says `X.Y`;
on `main` it says the line after the newest one frozen,
and `make freeze` moves it.
The changelog's fragments are kept per line,
`CHANGELOG.d/<line>/<Heading>/<slug>.md`,
so that a frozen line's fragments and `main`'s never mix.
CI's job Guidelines holds the file to its branch (`packaging/version.sh check`):
on a pull request the branch is the one it targets.

A build's version is the base tag's, as `git describe` names it:
`v0.18.0-alpha.2` for the tag itself,
`v0.18.0-alpha.2-3-g1a2b3c4` for a build three commits after it.
The base is the nearest tag of the build's own line where one is reachable,
though a tag of an older line is nearer,
which a release merged upward is:
`main` on 0.19, with `v0.19.0-alpha.1` behind it,
would otherwise take its name, its Debian version and its Android versionCode
from the merged `v0.18.0`, and they would fall below the branch's own.
Where the line has no tag yet, the base is the nearest tag there is.
Once `main` has moved on to a line that has no tag yet,
that name would be the previous line's,
and a box on the devel channel would be offered its next alpha as a newer version.
A build of a commit whose line is above the base tag's
is named for the line it is built for instead:
`v0.19.0-0.dev-4242-g1a2b3c4`,
where 4242 counts every commit the build holds.
`0.dev` sorts below the line's first alpha,
above every release and build of the lines before it,
and a later build above an earlier one;
its Debian package is `0.19.0~0.dev+4242.g1a2b3c4`,
its Android versionName `0.19.0-0.dev-4242-g1a2b3c4`
(its versionCode is still counted from the base tag, as for every build),
and the Homebrew formula of a rolling channel takes the name as it is.
The line is read from the commit that is built, not from the working tree,
and a branch without the file, or a shallow clone,
whose commits cannot be counted, keeps `git describe`'s name.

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
