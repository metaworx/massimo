# Installing on Linux

Massimo on Linux, tried, as a service or as a package;
the table of binaries and the `.env` file are in [Installing](overview.md).
`<tag>` stands for the newest release's tag,
from the [releases page](https://github.com/metaworx/massimo/releases).

A Raspberry Pi is enough, a Pi 1 included
([resource use](../admin/server.md#resource-use));
[Preparing a Raspberry Pi 1](#preparing-a-raspberry-pi-1)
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

<!-- BEGIN GENERATED PARTIAL docs/fragments/_service-install.md - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
```bash
chmod +x massimo-linux-arm64
sudo ./massimo-linux-arm64 install -dry-run
sudo ./massimo-linux-arm64 install
```
<!-- END GENERATED PARTIAL docs/fragments/_service-install.md -->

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
With `-settings .env`, on a box without a settings file yet,
it starts the service at once;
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
see [Install by hand](#install-by-hand).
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
`massimo install`](#install-with-massimo-install),
[Moving to another network](../admin/server.md#moving-to-another-network),
[Updating](../admin/updates.md).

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
The package creates the user and `/etc/massimo/env`,
which a first start needs nothing in,
and owns the binary from then on:
`massimo update` says when a release is out and leaves the install to apt,
the web UI's Update has the package's helper run apt for the project's source,
and **Uninstall**, below, says how it goes.
The project's apt repository, `https://massimo.metaworx.ch/apt/`,
makes that an `apt upgrade`:
one suite per flavour, `devel` and `nightly` signed with a key of their own,
the snippet in [The apt repository](debian.md#the-apt-repository),
and each channel's page on the site names its own suite.
The update channel chosen in the web UI switches the suite at the next update.
Details: [Debian package](debian.md).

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

## Download or build

Which released binary fits which box, what a release carries
and how to check a download: [Installing](overview.md).
Building from a signed tag: [From source](source.md).

To build instead, pick the target for the board (all need a 32-bit or 64-bit
Linux to match):

| Board                                  | OS             | Target              |
|----------------------------------------|----------------|---------------------|
| Raspberry Pi 1 (A, B, B+), Zero, Zero W | 32-bit         | `make linux-armv6`  |
| Raspberry Pi 2, 3, 4, Zero 2 W         | 32-bit         | `make linux-armv7`  |
| Raspberry Pi 3, 4, 5, Zero 2 W         | 64-bit         | `make linux-arm64`  |
| PC, NAS                                | 64-bit         | `make linux`        |
| Mac (Intel / Apple silicon)            |                | `make darwin`       |
| Windows PC                             | 64-bit         | `make windows`      |

`uname -m` on the box says which: `armv6l` needs the armv6 build (the armv7
one dies there with "illegal instruction"), `armv7l` the armv7 build,
`aarch64` the arm64 build.

## Preparing a Raspberry Pi 1

The current Raspberry Pi OS Lite (32-bit) still runs on the Pi 1 and needs about 2.8 GB,
so a 4 GB card is enough.
Raspberry Pi Imager can preset the user, SSH key and hostname.
When writing the image by hand,
the boot partition's `user-data` (cloud-init) does the same on first boot,
for example:

```yaml
#cloud-config
hostname: massimo
users:
- name: pi
  groups: users,adm,sudo,netdev
  shell: /bin/bash
  sudo: ALL=(ALL) NOPASSWD:ALL
  ssh_authorized_keys:
  - ssh-ed25519 AAAA... you@host
enable_ssh: true
ssh_pwauth: false
```

The Pi 1 has no network over USB (its micro-USB port only powers it),
so it needs Ethernet.
The first boot takes about ten minutes.

## Install with `massimo install`

On the box, with the binary for it (from a release, or built and copied over),
as root:

```bash
curl -fLO https://github.com/metaworx/massimo/releases/download/<tag>/massimo-linux-armv6
chmod +x massimo-linux-armv6
sudo ./massimo-linux-armv6 install -dry-run
sudo ./massimo-linux-armv6 install
```

(`<tag>` is the release's tag, from the releases page;
a `releases/latest/download/…` address skips pre-releases,
so it finds nothing while there are only alphas.)
Check the download against `SHA256SUMS` first, as in
[Try it](#installing-on-linux), above.
It installs the binary as `/usr/local/bin/massimo`,
creates the system user `_massimo`, its state directory `/var/lib/massimo`
and `/etc/massimo/env` (the commented template,
or a copy of `-settings <.env>`), writes `massimo.service`,
the update helper `massimo-update.path` and `.service`,
and enables them;
it removes the logrotate file an older install wrote,
since `serve` rotates its log itself.
An account `massimo` that an older release made,
with the home `/var/lib/massimo`, is renamed `_massimo` in place:
it keeps its ID, so its files and a running service follow.
Any other `massimo` is a person's, and is left alone, also by `-remove -purge`.
Where an older release ran the service as such a person's account,
its files are still that person's, which `_massimo` cannot read:
`install` says so and names the `chown -R` that hands them to the service.
It starts the service when the settings set more than the template does
(its comments and blank lines aside),
and restarts it when it runs;
a box that never ran on the template's settings is left for its owner,
because a server without users answers every device on the local network,
as [docs/admin/server.md](../admin/server.md#the-api-and-who-may-use-it),
"The API and who may use it", says.
It warns when a Cube's `_PROXY` address is not one of the box's addresses (serve
could not listen there and would restart every ten seconds;
install adds no addresses) and when `MASSIMO_API_TOKEN` is missing.
On every system it refuses a `-settings` file that `serve` cannot read
(a line that is not `KEY=VALUE`, a line too long to read, UTF-16 text)
with the error `serve` gives, and a `-settings` path that is not there,
before it writes anything, on Windows before it stops the service,
also where a settings file is kept and the file would not be copied.
It refuses as well what the next start refuses
of the file's values and of the `-tls` options,
every refusal on a line of its own, in the start's words,
the file read as that start reads it after the install:
`-tls` and its options in place of the file's lines,
the `-tls-cert` and `-tls-key` pair loaded where it is,
a path of the file's and the hook of `-acme-dns-hook` checked as root sees them,
a relative path at the service's `WorkingDirectory`, `/var/lib/massimo`,
and on macOS the plist's `-log-process-format none` in place of that line.
A relative `-acme-dns-hook` it refuses on every system,
asking for the absolute path.
It cannot check whether `_massimo` may read the key or run the DNS hook,
the box's state at the start, such as a port already taken,
or the server's own certificate, which only the start makes:
those stay the start's refusals.
On Windows, whose service manager picks the working directory,
it leaves the TLS settings beside a relative path to the start, with a warning.
In a settings file it keeps it warns of a line that is not `KEY=VALUE`
and of a value the next start refuses instead,
so that a re-install does not fail on it,
on Windows before it stops the service.
A settings file it keeps but cannot read, UTF-16 text or a line too long,
it warns of as one the next start refuses,
and keeps the TLS the units have, as it does not know the file's:
the update helper's health check as it was, `https://` or `http://`,
the listen drop-in's `CAP_NET_BIND_SERVICE` where it has it,
which `MASSIMO_TLS_HTTP=:80` needs,
and on macOS the helper's URL as it was,
rather than set them back as if TLS were off;
where there were none, the helper checks `http://`.
It says what it keeps, and to run it again once the file is fixed.
`-tls` over such a file it refuses before it writes anything,
on Windows before it stops the service:
its lines would go into a file the start refuses.
Windows has no units that follow the settings' TLS.
Nothing needs to go into `/etc/massimo/env` for the first start.
Either create the owner first and then start the service:

```bash
sudo -u _massimo /usr/local/bin/massimo user add <name> -role owner
sudo systemctl start massimo
```

or start it and create the owner in the web UI from the local network,
which asks for the owner at each load until it exists,
and which until then may use it unasked;
the Cubes are added there too (System settings → Cubes, "Found on the LAN").
The binary's full path and `-env` let the first line run from any directory,
a home directory the service user may not enter included,
and through a sudo whose PATH lacks `/usr/local/bin`, as on macOS.

Running `install` again, from a newer binary,
replaces the binary and the units and restarts the service by the same rule;
existing settings are kept,
and a unit that differs from the new one (edited with `systemctl edit --full`)
is kept as `<unit>.bak`.
Local changes belong in a drop-in (`systemctl edit massimo`),
which install never touches.
`-no-update-helper` leaves the helper out,
and on a box an earlier install gave it disables `massimo-update.path`
and removes both units and their drop-in, as macOS unloads its own;
`-reboot-helper` adds the reboot helper and `-no-reboot-helper` takes it out
again (see [Rebooting from the web UI](../admin/updates.md#rebooting-from-the-web-ui));
`-no-start` only enables.

`-listen <addr>` moves the API and web UI off `:8099`,
for example to port 80 (`sudo massimo install -listen :80`,
or `192.168.1.200:80` for one address only).
It writes two drop-ins that later installs keep:
`massimo.service.d/listen.conf` sets `MASSIMO_LISTEN` and, below port 1024,
grants the service `CAP_NET_BIND_SERVICE`,
since the user `_massimo` cannot bind such a port otherwise;
`massimo-update.service.d/listen.conf` sets `MASSIMO_HEALTH`,
where the update helper checks the restarted server.
Deleting both files (and `systemctl daemon-reload`,
`systemctl restart massimo`) goes back to `:8099`.

The server's port always speaks TLS,
with a certificate for the box's names that the server's own CA signs
(below, and [docs/admin/https.md](../admin/https.md)),
and plain HTTP to the box itself and to the proxies of `MASSIMO_TRUSTED_PROXIES`.
`-plain-http <addresses or CIDRs>` names further callers of plain HTTP
(`all` for every one; `::/0` covers no IPv4 caller),
writing `MASSIMO_PLAIN_HTTP` into `/etc/massimo/env`,
which later installs keep; `-plain-http off` takes it out.
**Upgrading** from a release that answered plain HTTP to everyone:
name a reverse proxy on another host, or in a container network,
in `MASSIMO_TRUSTED_PROXIES`;
a program that calls over plain HTTP from another host
needs `https://` or a place in `MASSIMO_PLAIN_HTTP`;
an app that saved an `http://` address needs `https://`;
and the package's and the installer's health checks on the box,
which ask over the loopback, are unchanged.

`-local-names <list>` names further names and addresses
of the box's own certificate, in every mode of `-tls`,
a public domain among them,
writing `MASSIMO_LOCAL_NAMES` into `/etc/massimo/env`,
which later installs keep; `-local-names off` takes it out.
The CA may sign what the list names from the next start on;
a name taken out of it stays in the CA certificate until
`sudo -u _massimo massimo tls ca -renew` (docs/admin/https.md,
"The box's certificate and its CA").

`-tls-cert <pem> -tls-key <pem>` adds a public certificate,
presented for the names it is for:
the files are copied to `/etc/massimo/cert.pem` and `key.pem`,
owned by `_massimo` and mode 0600, and `MASSIMO_TLS=files`,
`MASSIMO_TLS_CERT` and `MASSIMO_TLS_KEY` are set in `/etc/massimo/env`,
which later installs keep.
The server re-reads the files when they change, so a renewal needs no restart:
certbot keeps its files under `/etc/letsencrypt/live/<name>/`,
readable by root only, so a deploy hook copies them over
(`--deploy-hook 'cp "$RENEWED_LINEAGE"/fullchain.pem /etc/massimo/cert.pem; cp "$RENEWED_LINEAGE"/privkey.pem /etc/massimo/key.pem; chown _massimo:_massimo /etc/massimo/*.pem'`).
The update helper then checks `https://127.0.0.1:8099/healthz`
(`massimo-update.service.d/listen.conf`),
without verifying the certificate of a loopback address,
nor of one of the box's own addresses (a specific `-listen`),
which a connection to never leaves the box.
`-tls self-signed [-tls-names <list>]` sets `MASSIMO_TLS=self-signed` instead,
which has the box's own certificate alone, as without `-tls`,
and the update helper check it over `https://`;
`-tls-names` adds names to that certificate, as `-local-names` does.
The server makes a certificate authority of its own at its first start,
whose key derives from the key file,
and a certificate for the box's names that it signs, into
`/var/lib/massimo/tls/`, renews it 30 days before it expires,
and logs its fingerprint,
which `massimo tls show` prints too (as the user `_massimo`,
which reads the service's settings and data directory from any directory),
with the CA's fingerprints and the names it may sign;
browsers warn once per device until the CA certificate
(`sudo -u _massimo massimo tls ca > massimo-ca.crt`) is installed in them.
After a move to another address,
`sudo -u _massimo massimo tls self-signed` makes a new one,
served at the next connection.
`-tls acme -tls-names <name> [-acme-email <address>] [-acme-directory <url>] [-tls-http :80]` sets
`MASSIMO_TLS=acme` with the name, the contact,
the CA's directory and the helper address:
the server orders the certificate from Let's Encrypt at its start
(from its staging directory with
`-acme-directory https://acme-staging-v02.api.letsencrypt.org/directory`,
the way to a first try,
since the production one allows five failed orders an hour),
into `/var/lib/massimo/tls/acme/`, and renews it by itself.
The name must resolve to the box's public address and the router forward
port 443 to the service's port (`-listen :443` with the capability,
or the forward to `:8099`);
with `-tls-http :80` the listen drop-in grants the capability for port 80 too.
`massimo tls show` (as `_massimo`) prints what was issued.
`-acme-dns-hook <script>` with `-tls acme -tls-names …` takes the DNS-01
challenge instead of a port, the script given by its absolute path,
which install asks for: the server runs
`<script> set _acme-challenge.<name> <value>` before the validation and
`<script> clear …` after it,
also after a set that failed, so a clear removes only the records of that value;
it waits until the resolver shows the record,
and keeps the certificate and its key in `/var/lib/massimo/tls/acme/`.
The name may point at the box's LAN address,
and wildcards work (`-tls-names '*.example.net,example.net'`).
The script runs as `_massimo` with the server's environment less the `MASSIMO_` variables,
so its own secret comes from a file;
a run ends after two minutes, with every process it started.
`packaging/acme-dns-hooks/infomaniak.sh` is the script for a zone hosted at
Infomaniak (its name servers, not merely registered there):
it needs `curl` and `jq` (`sudo apt install curl jq`;
it names the one that is missing),
and a token with the DNS scope from the API section of the Infomaniak
manager in `/etc/massimo/infomaniak.token` (owned by `_massimo`, mode 0600).
It hands the token to `curl` on its standard input, never on its command line,
which every local user can read,
and gives each call 30 seconds.
It ran against the real API on 2026-11-08;
the test runs it against a fake one.

From a checkout of the source:

```bash
sudo install -D -o _massimo -g _massimo -m 0755 packaging/acme-dns-hooks/infomaniak.sh /usr/local/lib/massimo/infomaniak.sh
sudo install -o _massimo -g _massimo -m 0600 /dev/stdin /etc/massimo/infomaniak.token <<< "$INFOMANIAK_TOKEN"
sudo massimo install -tls acme -tls-names massimo.example.net -acme-dns-hook /usr/local/lib/massimo/infomaniak.sh
```

`packaging/acme-dns-hooks/cloudflare.sh` is the script for a zone at Cloudflare,
with the same needs and the same care for its token:
an API token with the permission Zone → DNS → Edit on the zone,
made from the template "Edit zone DNS" under My Profile → API Tokens,
in `/etc/massimo/cloudflare.token` (owned by `_massimo`, mode 0600).
It finds the zone by name;
where the token may not list it,
a line `CLOUDFLARE_ZONE_ID=<id>` in `/etc/massimo/env` names it
(the id is on the zone's overview page):
the script gets every variable of the settings file but the `MASSIMO_` ones.
The test runs it against a fake of Cloudflare's API.

From a checkout of the source:

```bash
sudo install -D -o _massimo -g _massimo -m 0755 packaging/acme-dns-hooks/cloudflare.sh /usr/local/lib/massimo/cloudflare.sh
sudo install -o _massimo -g _massimo -m 0600 /dev/stdin /etc/massimo/cloudflare.token <<< "$CLOUDFLARE_TOKEN"
sudo massimo install -tls acme -tls-names massimo.example.net -acme-dns-hook /usr/local/lib/massimo/cloudflare.sh
```

A box with the Debian package has both scripts already,
as `/usr/share/massimo/acme-dns-hooks/infomaniak.sh` and `cloudflare.sh`:
there `curl` and `jq`, which the package suggests without installing them,
the token file and the `massimo install` line are all it takes,
with `-acme-dns-hook /usr/share/massimo/acme-dns-hooks/<provider>.sh`.

For a DNS provider without a script here,
an ACME client that knows its API writes the files of `-tls-cert` and `-tls-key`,
and the server takes up each renewal by itself:
acme.sh has DNS API scripts for well over a hundred providers (`--dns dns_<provider>`,
with the variables its wiki names for each),
lego (`--dns <provider>`) about as many, certbot's DNS plugins the common ones.
acme.sh is set up as in docs/reverse-proxy.md, step 3:
its directories, the token kept for the renewals,
and the timer Debian's package lacks.
Its certificate then goes into Massimo's files instead of nginx's:

```bash
A="--home /etc/acme.sh --config-home /etc/acme.sh --cert-home /etc/acme.sh/certs"
sudo acme.sh $A --install-cert -d massimo.example.net --ecc \
    --fullchain-file /etc/massimo/cert.pem --key-file /etc/massimo/key.pem \
    --reloadcmd "chown _massimo:_massimo /etc/massimo/cert.pem /etc/massimo/key.pem"
sudo massimo install -tls-cert /etc/massimo/cert.pem -tls-key /etc/massimo/key.pem
```

`massimo install` reads the files before it writes them back as the service user's,
and the `chown` keeps them so after each renewal.
certbot does the same for Infomaniak:
`certbot certonly --authenticator dns-infomaniak -d massimo.example.net` with
the plugin `certbot-dns-infomaniak` (`pip install`) and its credentials file
(`dns_infomaniak_token = …`, mode 0600, `--dns-infomaniak-credentials`),
plus the deploy hook above that copies the files;
certbot's renewal service sees no shell environment,
so the token goes into the credentials file or the unit's `Environment=`.
`lego --dns infomaniak -d massimo.example.net run` with
`INFOMANIAK_ACCESS_TOKEN` is the other way,
with a newer lego than Debian 13's 4.9.1, which fails with Infomaniak
(docs/reverse-proxy.md, step 3).
`MASSIMO_LOCAL_NAMES` belongs to no mode and stays through them all.
An install with another `-tls` mode removes the variables of the one before
(`MASSIMO_TLS_CERT`, `MASSIMO_TLS_KEY`, `MASSIMO_TLS_NAMES`,
`MASSIMO_ACME_EMAIL`, `MASSIMO_ACME_DIRECTORY`, `MASSIMO_TLS_HTTP`,
`MASSIMO_ACME_DNS_HOOK`) and sets those the new one is given;
an install without `-tls` keeps them all.
`MASSIMO_TLS_NAMES` stays with `-tls off` and `-tls self-signed`,
which read it as names of the box's certificate.
A switch from one of these to `-tls files` or `acme` moves the names
that the new `MASSIMO_TLS_NAMES` does not hold
into `MASSIMO_LOCAL_NAMES`, and the install says so.
`-tls off` drops the public certificate again;
run the service once with `-hsts 0` over it first,
since a browser that saw the server's HSTS header refuses `http://`,
and the box's own certificate under that name,
for a year otherwise.

## Install by hand

From the build machine (here for a Pi 1 at `pi.local`, user `pi`):

```bash
make linux-armv6
scp dist/massimo-linux-armv6 packaging/systemd/massimo.service \
    packaging/systemd/massimo-update.path packaging/systemd/massimo-update.service pi@pi.local:
```

On the Pi:

```bash
sudo install -m 0755 massimo-linux-armv6 /usr/local/bin/massimo
massimo version
sudo useradd --system --user-group --home-dir /var/lib/massimo --no-create-home --shell /usr/sbin/nologin _massimo
sudo install -d -m 0750 -o _massimo -g _massimo /etc/massimo
sudo install -d -o _massimo -g adm /var/log/massimo && sudo chmod 2750 /var/log/massimo
sudo install -m 0644 massimo.service massimo-update.path massimo-update.service /etc/systemd/system/
```

`massimo-update.path` and `.service` are the update helper,
which installs a release when the web UI asks;
`massimo.service` expects it (`-update-request`).

Then write `/etc/massimo/env` (same format as the `.env` described in
docs/admin/configuration.md) and make it readable only by the service:

```bash
sudo install -m 0600 -o _massimo -g _massimo /dev/null /etc/massimo/env
sudoedit /etc/massimo/env
```

What to set there:

- `MASSIMO_CUBE_<SN>_ADDRESS` for every Cube.
- `MASSIMO_CUBE_<SN>_PROXY`:
  the address this box answers on for that Cube,
  one of the box's own IP addresses.
  Each Cube needs its own address,
  because port 62910 can be bound once per address.
  Keeping the box's own address free and adding one extra address per Cube is
  the tidiest setup; addresses outside the router's DHCP range,
  on Raspberry Pi OS (NetworkManager):

  ```bash
  sudo nmcli con mod "Wired connection 1" +ipv4.addresses 192.168.1.49/24 +ipv4.addresses 192.168.1.50/24
  sudo nmcli device reapply eth0
  ```

  For a first run without the proxy, add `-proxy off` to `ExecStart`
  (`sudo systemctl edit --full massimo`).
- `MASSIMO_CUBE_<SN>_PROXY_SERIAL` if the original software should see a
  serial other than the Cube's.
- `MASSIMO_API_TOKEN` to require a Bearer token on the API.
- `MASSIMO_LOG=/var/log/massimo/serve.log`,
  so that `massimo` commands run as `_massimo`, which read `/etc/massimo/env`,
  agree with the unit (which passes `-log`).

Check the settings and that the Pi reaches a Cube before enabling the
service (with no other server connected to that Cube):

```bash
sudo -u _massimo massimo config
sudo -u _massimo massimo cube status -sn <serial>
```

Start it and follow the log:

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now massimo-update.path
sudo systemctl enable --now massimo
journalctl -u massimo -f
```

From another machine, with the box's CA certificate
(`sudo -u _massimo massimo tls ca > massimo-ca.crt` on the box,
then copy the file):

```bash
curl --cacert massimo-ca.crt -H "Authorization: Bearer <token>" https://<box>.local:8099/api/v1/cubes
massimo cube status -addr <proxy address>
```

and the web UI is at `https://<box>:8099/`;
the browser warns about the certificate once until the CA is installed.
