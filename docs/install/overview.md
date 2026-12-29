# Installing

Which binary fits which box,
what a download's checks prove and the first settings;
each platform then has a page of its own:
[Linux](linux.md), [the Debian package](debian.md), [Windows](windows.md),
[macOS](macos.md), [Android](android.md) and [from source](source.md).
Updating an installed box: [Updating](../admin/updates.md).

Massimo is one binary per platform with the web UI inside;
there is nothing else to install.
Every [release](https://github.com/metaworx/massimo/releases) carries the binaries below,
`SHA256SUMS`, the signed manifest that `massimo update` verifies,
and the build record, `massimo-build.txt`.
Every release so far is a pre-release of the flavour `alpha`
(see [Versions](../releasing.md)),
which `releases/latest` skips,
so take the newest release from the page
and put its tag in place of `<tag>` on the platforms' pages.

| Asset | For |
|---|---|
| `massimo-linux-amd64` | PC or NAS with a 64-bit Linux |
| `massimo-linux-arm64` | Raspberry Pi 3, 4, 5 and Zero 2 W with a 64-bit OS (`uname -m` says `aarch64`) |
| `massimo-linux-armv7` | Raspberry Pi 2, 3, 4 and Zero 2 W with a 32-bit OS (`armv7l`) |
| `massimo-linux-armv6` | Raspberry Pi 1 (A, B, B+), Zero and Zero W (`armv6l`; the armv7 build dies there with "illegal instruction") |
| `massimo-windows-amd64.exe` | Windows PC, 64-bit |
| `massimo-darwin-arm64` | Mac with Apple silicon |
| `massimo-darwin-amd64` | Mac with an Intel processor |
| `massimo_<version>_<arch>.deb` | the Linux binary as a Debian package: `amd64`, `arm64`, `armhf` (every 32-bit Raspberry Pi OS), see [Debian package](debian.md) |
| `massimo-android.apk` | the Android app, Android 8.0 or later, a client of a server on your network ([app/README.md](../../app/README.md), and [Android](android.md) for F-Droid's app, which installs and updates it); the nightly build's is `massimo-android-nightly.apk`, an app of its own beside it, and the devel build's `massimo-android-devel.apk` |
| `massimo-android-play.aab` | the same app as Google Play takes it, signed with the upload key; not for a phone |
| `massimo-server-android.apk` | Massimo Server, the add-on to the app above that runs the server on the phone, for 64-bit ARM phones ([docs/use/app-phone-server.md](../use/app-phone-server.md#the-server-on-the-phone)); the nightly build's is `massimo-server-android-nightly.apk` and the devel build's `massimo-server-android-devel.apk`, beside the nightly app |

The Android files are in a release only where the app's signing keys are set;
the app and the add-on are signed with the app's key.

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
[From source](https://massimo.metaworx.ch/#from-source).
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
directory it is started from.
See [how that is read](../admin/configuration.md#how-the-settings-file-is-read).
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

Every service starts `serve` with `-env <settings file>`,
so a line there reaches it without a change to its command line.
`MASSIMO_LOG_LEVEL=debug` adds the Debug lines to the log from the service's next restart,
such as every failed attempt to reach a lost Cube and every command the proxy
passes on to it; the log then grows faster,
so remove the line again after the diagnosis.
The other levels and the log itself: [Logs](../admin/server.md#logs).

Each Cube accepts a single TCP client,
so close the original MAX! software and stop any other server before `serve` connects;
from then on they connect to the server's proxy instead of the Cube,
see [Server](../admin/server.md#one-client-at-a-time-serve-as-a-cube).
The proxy needs TCP port 62910 and discovery UDP port 23272 open to the LAN,
the announcement UDP port 5353,
and the API its port (8099 on the platforms' pages) when it listens on a LAN address;
the pages for Linux, Windows and macOS say what that means for the firewall.
WSL 2 in its default network mode has no LAN broadcast and takes no inbound LAN
connections, so a `serve` there can neither find Cubes nor answer as one,
and `massimo discover` finds nothing (mirrored networking mode on Windows 11 lifts that);
the service belongs on a Linux box or a Raspberry Pi,
a Windows PC or a Mac on the Cube's LAN.

New here: [Start here](../start.md).
Where something does not work: [Troubleshooting](../troubleshooting.md).
