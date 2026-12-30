# Installing the Debian package

The release's `.deb` and the project's apt repository,
for Debian, Ubuntu, Raspberry Pi OS and LoxBerry;
installing without apt is on [Linux](linux.md),
and the table of binaries in [Installing](overview.md).
`<tag>` stands for the newest release's tag,
from the [releases page](https://github.com/metaworx/massimo/releases).

## Debian package

Every release also carries a Debian package per architecture,
`massimo_<version>_amd64.deb`, `_arm64.deb` and `_armhf.deb`.
The package's version is the release's written as dpkg sorts it
(`0.7.0~alpha.1` for `v0.7.0-alpha.1`).
A package built between releases,
such as a rolling build's or one of `make packages`,
carries what `git describe` adds behind a `+` (`0.7.0~alpha.1+3.gabc1234`),
so that dpkg sorts it after the release it follows and before the next one.
The tag is the nearest one of the branch's own release line where it has one,
so that a release of an older line merged upward,
which `git describe` would find nearer,
does not take the name below the branch's own;
where the line has no tag yet, it is the nearest tag there is.
A build of a line that has no tag yet, which `main` builds once it has moved on
(`packaging/line`, [docs/releasing.md](../releasing.md#the-release-line)),
is named for that line, `v0.19.0-0.dev-4242-g1a2b3c4`,
and its package is `0.19.0~0.dev+4242.g1a2b3c4`:
below the line's first alpha, above every release of the lines before it.
The file name writes the `~` and the `+` as dots (`massimo_0.7.0.alpha.1_arm64.deb`),
as GitHub names the asset.
The armhf one holds the armv6 binary and runs on every 32-bit Raspberry Pi OS,
the Pi 1 and the Zero included (Debian's own armhf needs a Pi 2 or later).
On a Debian, Ubuntu, Raspberry Pi OS or LoxBerry box:

```bash
curl -fLO https://github.com/metaworx/massimo/releases/download/<tag>/massimo_<version>_arm64.deb
sudo apt install ./massimo_<version>_arm64.deb
```

It installs the release binary as `/usr/bin/massimo`,
the unit as `/usr/lib/systemd/system/massimo.service` (the embedded one with that path),
the update helper's `massimo-update.path` and the package's own `massimo-update.service`,
enabled (see "Updates through apt" below),
the marker `/usr/share/massimo/packaged`,
the DNS-01 hooks `/usr/share/massimo/acme-dns-hooks/infomaniak.sh`
and `cloudflare.sh` (see [`-acme-dns-hook`](linux.md#install-with-massimo-install);
it suggests their `curl` and `jq`),
and the reboot helper's `massimo-reboot.path` and `.service`,
disabled
(see [Rebooting from the web UI](../admin/updates.md#rebooting-from-the-web-ui));
its scripts create the user `_massimo`,
`/etc/massimo/env` from the template and the state directory `/var/lib/massimo`
when they are missing, and enable the service.
The account `massimo` of an older package is renamed `_massimo` in place,
keeping its ID, so its files and a running service follow;
a person's `massimo` is left alone, also by a purge.
Where an older package ran the service as a person's `massimo`,
the files are still that person's, and the service cannot read them;
the package says so and names
`sudo chown -R _massimo:_massimo /etc/massimo /var/lib/massimo /var/log/massimo`.
A script of your own that names `massimo`, such as a certbot deploy hook,
needs the new name.
They start it only when the settings set more than the template does
(its comments and blank lines aside),
because a server without users answers every device on the local network,
as [docs/admin/server.md](../admin/server.md#the-api-and-who-may-use-it),
"The API and who may use it", says:
on a fresh box the first start is the owner's.
Nothing needs to go into `/etc/massimo/env` for that.
Either create the owner first and then start the service:

```bash
sudo -u _massimo /usr/bin/massimo user add <name> -role owner
sudo systemctl start massimo
```

or start it and create the owner in the web UI from the local network,
which asks for the owner at each load until it exists,
and which until then may use it unasked.
The Cubes are added there too, under System settings → Cubes,
"Found on the LAN";
`/etc/massimo/env` takes what the web UI does not,
as [Install by hand](linux.md#install-by-hand) describes.
A new password that is one of the commonest is refused
(`MASSIMO_COMMON_PASSWORDS=off` there takes them, for a test server;
docs/admin/server.md, "Common passwords").
Instead of creating the owner yourself,
you can put an API token into `/etc/massimo/env` (`MASSIMO_API_TOKEN`):
it becomes the owner's key when
`sudo systemctl start massimo` first starts the service.
While `/etc/massimo/env` is still the template,
`sudo massimo install -settings .env` copies your file there
and starts the service, an empty file too.
The service listens on the LAN,
so it announces itself by mDNS (docs/admin/server.md,
"The announcement on the LAN"; `MASSIMO_ANNOUNCE=off` stops it);
a firewall on the box lets in 5353/udp for that,
beside 62910/tcp and 23272/udp for the proxy and 8099/tcp for the page (with ufw:
`sudo ufw allow 5353/udp`).
The next package upgrades the binary and restarts a running service,
whatever the settings, and leaves a stopped one stopped,
unless its settings are filled in;
the settings and the store are left alone.

**One owner of the binary.**
On such a box apt owns `/usr/bin/massimo`, and the marker tells massimo so:
`massimo update` run by hand still says when a newer release is out,
but leaves the install to `sudo apt update && sudo apt install massimo`
(the apt repository below) or to the next release's package by hand,
and the web UI's button has the package's update helper run apt
(see "Updates through apt" below).
`massimo install` keeps only what configures:
`-settings` over a settings file that is still the template,
`-tls` and its options into the settings as
[Install with `massimo install`](linux.md#install-with-massimo-install)
puts them,
`-listen` as the listen drop-in there and the update helper's health drop-in,
the update helper's path unit enabled, or disabled with `-no-update-helper`,
`-reboot-helper` and `-no-reboot-helper` as the reboot helper's path unit
enabled or disabled,
then a restart, by the rule of
[Install with `massimo install`](linux.md#install-with-massimo-install).
`massimo install -remove` points at `apt remove massimo`;
`apt purge massimo` takes the settings, the store, the logs and the user too,
as `-remove -purge` does,
the key file and the server's local backups in `/var/lib/massimo` included;
a local backup target in another directory is left alone.
Before `apt purge`, copy the backups you want to keep off the box first,
**and the key file `identity.key` with them**:
without it a restore brings back no users and no sign-in,
unless the backups hold it (`-key-in-backups`)
([The key file](../admin/backup.md#the-key-file)).
Check too that you still have the secret key that opens the backups:
the server does not keep it.
A box set up with `massimo install` keeps its own updater:
the package refuses to install over it until `sudo massimo install -remove` has run,
which keeps the settings and the store;
a `-listen` address is set again afterwards with `sudo massimo install -listen <addr>`.

**Updates through apt.**
The package's update helper is the one of
[From the web UI](../admin/updates.md#from-the-web-ui),
started by the same request file,
but with apt as the owner it installs no release itself:
it takes the request, whose channel names the suite apt is to follow,
and runs apt for the massimo source of "The apt repository" alone,

```bash
apt-get update -o Dir::Etc::sourcelist=/etc/apt/sources.list.d/massimo.sources \
  -o Dir::Etc::sourceparts=- -o APT::Get::List-Cleanup=0
apt-get install -y --only-upgrade -o Dpkg::Options::=--force-confdef \
  -o Dpkg::Options::=--force-confold -o DPkg::Lock::Timeout=120 \
  massimo massimo-archive-keyring
```

so it follows that source's suite and does what `apt upgrade` does for massimo
and its keyring package, a new or rotated key arriving as any update does,
the other sources' lists left as they are.
Where the request names another update channel than the source's suite,
chosen in the web UI (the setting `update.channel`),
the helper first points the source at that channel's suite:
the `Suites:` line, and `Signed-By:` to the rolling key's file
for `devel` and `nightly` or back to the other,
every other line kept, written whole;
where `apt-get update` then fails, it puts the old file back.
`--only-upgrade` downgrades nothing,
so a box that moves to a more stable channel keeps its version
until that channel has a newer one.
It changes only a source as "The apt repository" sets it up:
one entry, one suite, the project's repository or a local `file:` one,
and `Signed-By:` a file of `massimo-archive-keyring`;
any other is left to its owner,
and the helper's last run names the line to edit.
A rolling suite needs the keyring package's rolling key:
where the box's `massimo-archive-keyring` predates it,
the helper first fetches the source's current suite
and upgrades the keyring package from there,
and switches once the key is in place.
While another apt run holds apt's lock (`unattended-upgrades` among them)
it waits up to two minutes for each command,
since `apt-get update` does not wait itself,
then reports apt as busy.
The server follows the source's suite for its check as well,
`Suites:` of `/etc/apt/sources.list.d/massimo.sources`, read at each check,
unless the setting `update.channel` names another channel,
which the next update switches to:
the web UI says "Installed by apt" with that channel,
and refuses an update while `MASSIMO_UPDATE_CHANNEL` names another one,
while the source is missing (a package installed from its file alone),
or while the helper is off.
The package's `postinst` restarts the service,
and the helper waits until `/healthz` reports the version apt installed.
When it does not, the helper reports that, with the way back,
`sudo apt install massimo=<previous version>`,
and downgrades nothing:
an older binary would run on a store the newer one may have migrated.
The GitHub release is out before the apt repository has it,
so the server offers a release only once apt's index has it:
it reads the `Packages.gz` of the suite the next update uses,
without root and unsigned, for the box's architecture,
from the source's `URIs:` (the site, or a local `file:` one),
and offers the newest `massimo` there, never newer than the signed release;
until then the web UI says "v… is out; apt has it not yet".
apt verifies the index and the package before the helper installs anything.
Where the helper still finds nothing newer for a version,
"apt has nothing newer yet",
the server holds that version back until a later check finds it in the index.
Its sandbox is lighter than the hand install's,
since apt and the package's scripts write `/usr`, `/etc` and `/var`;
its log is `journalctl -u massimo-update`,
its last result `/var/lib/massimo-update/status.json`.
`sudo massimo install -no-update-helper` turns it off,
and a later package keeps it off;
`sudo massimo install` turns it on again.

## The apt repository

The packages of the newest ten releases of every update channel are also in an
apt repository on the project's site,
`https://massimo.metaworx.ch/apt/`, one suite per channel (`alpha`;
later `beta` and `stable`; the rolling `devel` and `nightly` below),
each holding its own channel's packages and those of every more stable one
(`devel` < `nightly` < `alpha` < `beta` < `rc` < `stable`),
as `massimo update` takes them,
so that a box on `alpha` is offered a `beta` or `stable` release that is newer,
the same for every Debian and Ubuntu release since the binary is static,
signed with the repository's own OpenPGP key (RSA 4096;
not the Ed25519 release key of the manifest, which apt cannot use).

<!-- site: suites -->

To follow a channel, install the keyring package first, then the sources:

<!-- BEGIN GENERATED PARTIAL docs/fragments/_apt-sources.md - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
```bash
curl -fsSLo /tmp/massimo-archive-keyring.deb https://massimo.metaworx.ch/apt/massimo-archive-keyring.deb
sudo apt install /tmp/massimo-archive-keyring.deb
sudo tee /etc/apt/sources.list.d/massimo.sources <<'EOF'
Types: deb
URIs: https://massimo.metaworx.ch/apt
Suites: alpha
Components: main
Signed-By: /usr/share/keyrings/massimo-archive-keyring.gpg
EOF
sudo apt update && sudo apt install massimo
```
<!-- END GENERATED PARTIAL docs/fragments/_apt-sources.md -->

`apt upgrade` then installs each release as it is published.
`apt list -a massimo` lists the versions still in the pool,
and `sudo apt install massimo=<version>` goes back to one of them.
apt changes the program, not the store.
An older release opens the store a newer one left,
unless a migration of the newer one changed what the file means
(raised its `min_reader`).
Then the older one refuses to start, and `journalctl -u massimo` says why:
`<N>` below is the version in "this one is for version N",
the older release's own, not the one the file needs.
Install the newer release again, take the file back with it,
and go back once more:

```bash
sudo apt install massimo
sudo systemctl stop massimo
sudo -u _massimo massimo store downgrade -to <N>
sudo apt install massimo=<version>
sudo systemctl start massimo
```

What the newer schema added is lost;
the file as it was stays as `massimo.db.before-downgrade-<version>`
([The store](../admin/updates.md#the-store)).

`unattended-upgrades` upgrades Debian's own origins only;
`"origin=Massimo";` in its `Unattended-Upgrade::Origins-Pattern` adds this repository.
The package `massimo-archive-keyring` carries the key as
`/usr/share/keyrings/massimo-archive-keyring.gpg`, the file `Signed-By:` names,
and the rolling suites' key beside it (below),
and is in the suite as well,
so that apt verifies with the key of the newest keyring package,
and an extended key arrives through apt.
Its version is the time of the publish, so it only goes up.
The first download is the one trusted through HTTPS alone,
as a downloaded key would be;
the key itself is on the site too, as
[`massimo.asc`](https://massimo.metaworx.ch/apt/massimo.asc),
for a check by hand.

**The rolling suites** `devel` and `nightly` hold the rolling builds' packages,
whose versions sort after their tag's (`0.14.0~alpha.1+43.g1608118`).
They are signed with a second key, the rolling apt key,
by the rolling build's own run on `main`,
which never sees the numbered suites' key;
its public half is the keyring package's second file,
`/usr/share/keyrings/massimo-rolling-archive-keyring.gpg`,
and `massimo-rolling.asc` on the site.
A box follows one with its own snippet, `massimo-devel.sources` on the site,
installed as `/etc/apt/sources.list.d/massimo.sources`,
the file the update helper reads:
`Suites: devel` and `Signed-By:` that second file;
the channel's page on the site shows it so.
A box on `alpha` names the first file alone,
so a leaked rolling key reaches no box on a numbered suite.

### Moving from the old address

Until 2026-11-09 the repository was at `https://metaworx.github.io/massimo/apt`,
which a box set up before then still names in `/etc/apt/sources.list.d/massimo.sources`.
GitHub redirects that address to the new one.
When the domain was set up, the redirect went through `http://` first,
and apt refused it:

```text
Redirection from https to 'http://massimo.metaworx.ch/…' is forbidden
```

Since later that day it goes straight to `https://` and apt follows it,
but the redirect is GitHub's and not documented,
so change the line once:

```bash
sudo sed -i 's#https://metaworx.github.io/massimo/apt#https://massimo.metaworx.ch/apt#' /etc/apt/sources.list.d/massimo.sources && sudo apt update
```

The file keeps its name, and the keyring package and the key stay as they are.

## See also

- [Updating](../admin/updates.md): the channels, `massimo update`
  and the web UI's Update
- [Linux](linux.md), "Uninstall": removing the package or a `massimo install` service
- [Linux](linux.md#install-with-massimo-install): `massimo install` and its options
