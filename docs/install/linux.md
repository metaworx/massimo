# Installing on Linux

Massimo on Linux, tried, as a service or as a package;
the table of binaries and the `.env` file are in [Installing](overview.md).
`<tag>` stands for the newest release's tag,
from the [releases page](https://github.com/metaworx/massimo/releases).

A Raspberry Pi is enough, a Pi 1 included
([resource use](../../packaging/README.md#resource-use));
[Preparing a Raspberry Pi 1](../../packaging/README.md#preparing-a-raspberry-pi-1)
sets one up without a screen.

**Try it.**
On the box, with the asset for it from [the table](overview.md) (here the arm64 one):

```bash
curl -fLO https://github.com/metaworx/massimo/releases/download/<tag>/massimo-linux-arm64
curl -fLO https://github.com/metaworx/massimo/releases/download/<tag>/SHA256SUMS
sha256sum -c SHA256SUMS --ignore-missing
chmod +x massimo-linux-arm64
./massimo-linux-arm64 serve -listen 127.0.0.1:8099
```

with the `.env` of [Installing](overview.md) in the same directory, if any,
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
a server without users answers every device on the local network (see
[docs/admin/server.md](../admin/server.md#the-api-and-who-may-use-it),
"The API and who may use it"),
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
and refuses a `.env` that `serve` cannot read before it writes anything,
as [the rules](../admin/configuration.md#how-the-settings-file-is-read) of that file say.
`-listen :80` moves the API and web UI to another address (kept by later installs),
`-no-update-helper` leaves the helper out,
and removes it where an earlier install put it,
`-no-start` only enables.
With several Cubes each needs its own `MASSIMO_CUBE_<SERIAL>_PROXY` address on the box,
see [Install by hand](../../packaging/README.md#install-by-hand).
Afterwards the settings are in `/etc/massimo/env` (readable by `_massimo` only),
the state in `/var/lib/massimo`, the log in `/var/log/massimo/serve.log` (JSON,
rotated by `serve` itself, readable by the group `adm`) and in the journal:

```bash
sudo systemctl start massimo
sudo systemctl stop massimo
sudo systemctl status massimo
journalctl -u massimo -f                  # or: tail -f /var/log/massimo/serve.log
sudo massimo update -restart massimo.service -health http://127.0.0.1:8099/healthz
```

`update` installs the newest signed release the box's update channel takes
([Versions](../releasing.md)) and puts the old
binary back when the restarted server does not report the new version
(`-rollback` goes back by hand);
before it installs, the running server takes a backup of itself, kept 30 days,
asked with the key of the service's settings file ([docs/store.md](../store.md),
"Before an update"):
without a key for the server's backups it goes on,
where the backup fails it stops, and `-no-backup` installs without one;
the button under ☰ → Maintenance → Software update in the web UI
asks the helper to do the same,
which needs a user created, or `MASSIMO_API_TOKEN` set.
Running `install` again from a newer binary replaces the binary and the units
and keeps the settings.
Details: [Install with
`massimo install`](../../packaging/README.md#install-with-massimo-install),
[Moving to another network](../../packaging/README.md#moving-to-another-network),
[Updating](../../packaging/README.md#updating).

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
and **Uninstall**, below, says how it goes.
The project's apt repository, `https://massimo.metaworx.ch/apt/`,
makes that an `apt upgrade`:
one suite per flavour, `devel` and `nightly` signed with a key of their own,
the snippet in [The apt repository](../../packaging/README.md#the-apt-repository),
and each channel's page on the site names its own suite.
The update channel chosen in the web UI switches the suite at the next update.
Details: [Debian package](../../packaging/README.md#debian-package).

**Uninstall.**
A service installed with `massimo install`:

```bash
sudo massimo install -remove              # -purge: settings, data, logs and user too
```

stops and removes the service, its units and the binary,
and keeps the settings in `/etc/massimo`, the state in `/var/lib/massimo`,
the log in `/var/log/massimo` and the user `_massimo`;
`-dry-run` shows what would be done.
With `-purge` the settings, the logs and the user go too.
`-purge` deletes the store, the key file
and the server's local backups in `/var/lib/massimo`:
copy the backups you want to keep off the box first,
**and the key file `identity.key` with them**:
without it a restore brings back no users and no sign-in,
unless the backups hold it (`-key-in-backups`)
([The key file](../admin/backup.md#the-key-file)).
Check too that you still have the secret key that opens the backups:
the server does not keep it.
A local backup target in another directory is left alone.

The package is removed by apt:
`apt remove massimo` keeps the settings, the store, the logs and the user,
and `apt purge massimo` removes it all,
`/var/lib/massimo` with the store, the key file and the server's local backups in it;
a local backup target in another directory is left alone.
Before `apt purge`, copy the backups you want to keep off the box first,
**and the key file `identity.key` with them**:
without it a restore brings back no users and no sign-in,
unless the backups hold it (`-key-in-backups`)
([The key file](../admin/backup.md#the-key-file)).
Check too that you still have the secret key that opens the backups:
the server does not keep it.
The apt source and its key stay:
`sudo rm /etc/apt/sources.list.d/massimo.sources`
and `sudo apt purge massimo-archive-keyring` remove them.

Firewall rules you added, such as the ufw ones above, stay.
Where you installed the box's CA in a browser or a system,
remove it there too (`Massimo box CA`, [ca.md](../ca.md)).
