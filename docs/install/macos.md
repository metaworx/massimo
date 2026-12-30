# Installing on macOS

Massimo on a Mac, tried, as a service or with Homebrew;
the table of binaries and the `.env` file are in [Installing](overview.md).
`<tag>` stands for the newest release's tag,
from the [releases page](https://github.com/metaworx/massimo/releases).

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
With the `.env` of [Installing](overview.md) in the same folder,
open http://127.0.0.1:8099/.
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
and the first start is then the owner's, as on [Linux](linux.md):
`sudo -u _massimo /usr/local/bin/massimo user add <name> -role owner`,
then `sudo launchctl bootstrap system /Library/LaunchDaemons/ch.metaworx.massimo.plist`;
with `-settings .env` on both lines of a first install,
a copy of your `.env`, and the service starts at once),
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
```

The button under ☰ → Maintenance → Software update in the web UI
works as on [Linux](linux.md),
through the helper (its log is `/var/log/massimo-update.log`).
Details: [The service in detail](#the-service-in-detail).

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
Details: [Homebrew](#homebrew).

**Uninstall.**
A service installed with `massimo install`:

```sh
sudo /usr/local/bin/massimo install -remove   # -purge: all, user included
```

unloads its LaunchDaemons and removes them and the binary,
with the application firewall's entry for it,
and keeps the settings in `/etc/massimo`, the state in `/var/lib/massimo`,
the log in `/var/log/massimo`, `/var/log/massimo-update.log`,
`/var/log/massimo-reboot.log` where the reboot helper was installed,
and the user `_massimo`;
`-dry-run` shows what would be done.
With `-purge` the settings, the logs and the user go too.
`-purge` deletes the store, the key file
and the server's local backups in `/var/lib/massimo`:
copy the backups you want to keep off the Mac first,
**and the key file `identity.key` with them**:
without it a restore brings back no users and no sign-in,
unless the backups hold it (`-key-in-backups`)
([The key file](../admin/backup.md#the-key-file)).
Check too that you still have the secret key that opens the backups:
the server does not keep it.
A local backup target in another directory is left alone.

With Homebrew, stop its service with `brew services`, then:

```sh
brew uninstall massimo-alpha
```

removes it;
the settings under `$(brew --prefix)/etc/massimo` stay, as brew keeps them,
and the store in `$(brew --prefix)/var/massimo`
and the logs under `$(brew --prefix)/var/log` are not the formula's to remove:
delete them yourself where you want them gone.
Before you delete the store, copy the backups you want to keep off the Mac first,
**and the key file `identity.key` with them**:
without it a restore brings back no users and no sign-in,
unless the backups hold it (`-key-in-backups`)
([The key file](../admin/backup.md#the-key-file)).
Check too that you still have the secret key that opens the backups:
the server does not keep it.
Where you installed the box's CA in a browser or a system,
remove it there too (`Massimo box CA`, [ca.md](../ca.md)).

## The service in detail

On a Mac (macOS 12 Monterey or newer, on Apple silicon or Intel),
with `massimo-darwin-arm64` or `massimo-darwin-amd64` from a release
(with your own settings, a `.env` in the current folder,
add `-settings .env` to both `install` lines):

```sh
chmod +x massimo-darwin-arm64
sudo ./massimo-darwin-arm64 install -dry-run
sudo ./massimo-darwin-arm64 install
```

The `arm64` release binary is ad-hoc signed (which Apple silicon requires),
the `amd64` one is not signed, and neither is notarized.
A download with `curl` runs as it is;
one through a browser carries the quarantine attribute,
and Gatekeeper refuses to start it until that is removed:
`xattr -d com.apple.quarantine massimo-darwin-arm64`.
The installed copy and the updates the helper downloads carry none.

The layout is the Linux one, since macOS keeps `/etc` and `/var` (as
`/private/etc` and `/private/var`) for the system's own daemons and
leaves them alone on system updates; so the paths here, in the API docs
and in the update helper are the same everywhere:

- the binary `/usr/local/bin/massimo` (the folder is made when missing,
  as on a fresh Apple silicon Mac);
- the hidden system user and group `_massimo` (made with `dscl`,
  the first free ID from 400; it has no shell and no login),
  which runs the server;
- the settings `/etc/massimo/env` (the template, or a copy of `-settings`),
  mode 0600, owned by `_massimo`;
  the service starts by the rule of
  [Install with `massimo install`](linux.md#install-with-massimo-install),
  the owner made first with
  `sudo -u _massimo /usr/local/bin/massimo user add <name> -role owner`,
  then started with
  `sudo launchctl bootstrap system /Library/LaunchDaemons/ch.metaworx.massimo.plist`;
- the state `/var/lib/massimo` and the helper's status
  `/var/lib/massimo-update/status.json`;
- the log `/var/log/massimo/serve.log`:
  the plist passes `-log`, so `serve` writes and rotates it as on Linux,
  in `/var/log/massimo`, `_massimo:admin` 0750
  (install warns of a `MASSIMO_LOG` in the settings, which the flag overrides);
  `-log-process-format none` keeps it off stderr, which launchd appends to
  `/var/log/massimo/serve.stderr.log`, `_massimo:admin` 0640
  (launchd opens it as the job's user),
  and which holds only what serve prints before its log
  and what the Go runtime prints itself, such as a panic.
- the LaunchDaemon `ch.metaworx.massimo` in `/Library/LaunchDaemons`:
  started at boot without anyone logging in, restarted 10 s after it fails,
  running
  `massimo -env /etc/massimo/env serve -listen :8099 -update-request /var/lib/massimo/update-request`;
- the update helper `ch.metaworx.massimo-update` (root),
  which launchd starts when the server writes `/var/lib/massimo/update-request`:
  the counterpart of the systemd path unit,
  so the web UI can start updates as on Linux
  (see [From the web UI](../admin/updates.md#from-the-web-ui)).
  Its log is `/var/log/massimo-update.log`.

`-listen <addr>` changes the address,
and installing again keeps it (it is read back from the installed property list);
the helper's health check follows it.
`-tls-cert` and `-tls-key` work as on Linux,
the files beside the settings owned by `_massimo`,
and the helper's health check follows (`https://`). macOS lets a user other than
root listen on a port below 1024 only on every address,
so `-listen :80` works and `-listen 192.168.1.5:80` does not (install warns).
With the application firewall on,
install allows incoming connections for the binary;
otherwise there is nothing to do.

Running `install` again replaces the binary and the property lists and restarts
the server.
Updates by hand:

```sh
sudo massimo update -restart ch.metaworx.massimo -health http://127.0.0.1:8099/healthz
```

As on Linux the new binary is renamed into place (which macOS needs for a signed binary:
one overwritten in place is killed), the old one kept as `massimo.prev`,
and `-rollback` goes back.

## Homebrew

On a Mac with Homebrew the tap `metaworx/massimo` carries a formula per update channel,
`massimo-alpha` for `alpha`, `massimo-beta`, `massimo-rc`,
and `massimo` for `stable` once those are released,
built from the release's source on the Mac, so that nothing needs notarization:

<!-- BEGIN GENERATED PARTIAL docs/fragments/_brew-install.md - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
```sh
brew install metaworx/massimo/massimo-alpha
brew services start massimo-alpha
```
<!-- END GENERATED PARTIAL docs/fragments/_brew-install.md -->

The rolling channels have a tap of their own, `metaworx/massimo-rolling`,
with `massimo-devel` and `massimo-nightly`
(`brew install metaworx/massimo-rolling/massimo-devel`).
All the formulae install `bin/massimo`:
one is installed at a time, and another channel's replaces it
(`brew uninstall massimo-alpha && brew install metaworx/massimo-rolling/massimo-devel`,
then `brew services start massimo-devel`).

The formula builds `bin/massimo` with Go, its one build dependency,
and the web UI's parts first where the release has them (`go -C tools/uibundle run .`,
as `make ui` does), since the archive git makes of a tag holds no bundle;
it writes the settings template to `$(brew --prefix)/etc/massimo/env` when there is none,
keeps the store in `$(brew --prefix)/var/massimo` and the log in
`$(brew --prefix)/var/log/massimo/serve.log`,
which serve writes and rotates itself (`-log`, `-log-process-format none`;
`var/log/massimo.log` takes only what it prints before the log),
and its service runs `massimo serve -listen :8099` as you while you are logged in;
`sudo brew services start massimo-alpha` installs a LaunchDaemon that runs as
root at boot instead.
Nothing needs to go into the settings file for a start.
<!-- BEGIN GENERATED PARTIAL docs/fragments/_brew-owner.md - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
`brew` never starts the service by itself,
and until it has an owner every device on the local network may use it,
so create the owner in the web UI at once,
or before the start with
`massimo -data $(brew --prefix)/var/massimo user add <name> -role owner`;
the Cubes are added there too.
`brew upgrade` does not restart a running service;
`brew services restart massimo-alpha` does.
<!-- END GENERATED PARTIAL docs/fragments/_brew-owner.md -->
A formula follows every more stable channel too, as `massimo update` does:
a release moves its own formula and every less stable one whose version is older,
each built as its own flavour,
so that `brew upgrade massimo-alpha` installs a newer `beta` or `stable` release.

One owner of the binary: brew owns it,
and the marker under the formula's `share/massimo` tells massimo so.
`massimo update` says when a release is out and leaves it to `brew upgrade massimo-alpha`;
`massimo install` refuses,
since that is the layout of a Mac without Homebrew (on an Intel Mac both would
write to `/usr/local/bin`).

**Updates from the web UI.**
brew refuses to run as root, so there is no root helper:
under `brew services` as you, the server starts the helper itself,
this binary in its helper mode, as you and in a session of its own,
with the request and its last result in `$(brew --prefix)/var/massimo`
and its log in `$(brew --prefix)/var/log/massimo-update.log`.
It runs `brew update` (left out where `HOMEBREW_NO_AUTO_UPDATE` is set,
as `brew upgrade` leaves it out) and `brew upgrade massimo-alpha`,
which builds the release from source, so it takes minutes;
then it restarts the job with `launchctl kickstart -k`,
whose service runs the formula's `opt` binary, now the new one,
and waits until `/healthz` reports it.
Nothing is downgraded.
The channel is the formula's;
`MASSIMO_UPDATE_CHANNEL` naming another one keeps the button off,
with the reason.
The tap's formula is pushed after the release is out,
so the server offers a release only once the formula has it:
it reads the `version` of the formula on GitHub,
`raw.githubusercontent.com/metaworx/homebrew-<name>/HEAD/Formula/<formula>.rb`
for the tap `metaworx/<name>` that brew's install receipt names,
the file `brew update` fetches;
a formula from another tap is offered the release on GitHub.
Where `HOMEBREW_NO_AUTO_UPDATE` keeps the local tap old,
the helper finds nothing newer,
and the server holds that version back until a later check finds it.
A server that `sudo brew services` runs as root,
or one started by hand, keeps the button off as well:
`brew upgrade massimo-alpha` and a restart of the service are then yours.
