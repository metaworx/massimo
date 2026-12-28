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
```

The button under ☰ → Maintenance → Software update in the web UI
works as on [Linux](linux.md),
through the helper (its log is `/var/log/massimo-update.log`).
Details: [macOS](../../packaging/README.md#macos).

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
Details: [Homebrew](../../packaging/README.md#homebrew).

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
