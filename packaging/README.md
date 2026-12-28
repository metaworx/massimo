# Running `massimo serve` as a service

`massimo serve` is meant to run all the time on a small always-on Linux box next
to the Cubes, such as a Raspberry Pi.
`massimo install` sets it up as a systemd service with the files of this directory,
which are compiled into the binary;
"Install by hand" below lists the same steps.
On Windows it installs a Windows service instead (see "Windows"),
on a Mac LaunchDaemons (see "macOS").

- `systemd/massimo.service`:
  the unit.
  Runs as the user `_massimo`, reads its settings from `/etc/massimo/env`,
  listens on port 8099 on every interface (API and web UI;
  `install -listen` changes it),
  logs to `/var/log/massimo/serve.log` (JSON, 0640) and the journal (plain),
  and restarts on failure and after a restart from the API,
  which exits with 75 (`RestartForceExitStatus`, not counted as a failure).
  `systemctl reload massimo` sends SIGHUP (`ExecReload`):
  the settings file read again and the store checkpointed.
  `/var/log/massimo` is `_massimo:adm` 2750, made by the postinst and by
  `massimo install` rather than by `LogsDirectory=`,
  which would give it back to the service's group at every start:
  the files serve makes there take the group `adm`, whose members read them
  (the service's own group where there is no `adm`).
- `systemd/massimo-update.path` and `systemd/massimo-update.service`:
  the update helper,
  which installs a new release when the web UI or the API asks for one (see Updating).
- `launchd/ch.metaworx.massimo.plist` and `launchd/ch.metaworx.massimo-update.plist`:
  the service and the update helper on macOS (see "macOS").
- `env.template`:
  the settings file every install starts from, embedded as well.
- `nfpm.yaml` and `deb/`:
  the Debian package `make packages` builds (see "Debian package").
- `apt/`:
  the apt repository the release workflow publishes (see "The apt repository").
- `newer-line.sh` and `numbered-releases.sh`:
  whose scripts an older line's release makes its repositories with
  (see "A release of an older line").
- `fdroid/`:
  the F-Droid repository the release workflow publishes, its scripts, their
  requirements and their test (see "The F-Droid repository").
- `homebrew/`:
  the Homebrew formula's template and renderer (see "Homebrew").
- `site/`:
  the pages of the project's site, <https://massimo.metaworx.ch>,
  the home with the install routes, the privacy policy and the page of the
  F-Droid repository,
  which the apt repository's publishing puts beside it (see "The apt repository"
  and "The F-Droid repository").

Every service starts `serve` with `-env <settings file>`,
so a line there reaches it without a change to its command line.
`MASSIMO_LOG_LEVEL=debug` adds the Debug lines to the log from the service's next restart,
such as every failed attempt to reach a lost Cube and every command the proxy
passes on to it; the log then grows faster,
so remove the line again after the diagnosis.
`env.template` does not carry it:
the package and `install` start a stopped service only when the settings
set more than the template does, comments and blank lines aside,
so a new setting there would make an untouched file look filled in after an upgrade.

The repository's `.gitattributes` keeps everything in this directory with LF line endings,
also in a Windows checkout with `core.autocrlf`,
so that the binary embeds the files byte for byte as reviewed.
A binary file added here needs its own `-text` line there.

Each Cube accepts exactly one TCP client.
Only one `massimo serve` can be connected to a Cube at a time,
so stop any other server (and close the original MAX! software) before starting this one;
afterwards, clients connect to the server's proxy instead of the Cube.

## Download or build

Every release on <https://github.com/metaworx/massimo/releases> has the binaries below,
`SHA256SUMS`, a signed manifest and the build record, `massimo-build.txt`;
`sha256sum -c SHA256SUMS --ignore-missing` checks a download,
and `gh attestation verify <file> -R metaworx/massimo` that the project's
release workflow built it (`gh` 2.67.0 or newer; docs/install/overview.md).
A release carries the Android files too, where the app's signing keys are set:
the app, `massimo-android.apk` (`massimo-android-play.aab` for Google Play),
and the add-on that runs a server on the phone, Massimo Server,
`massimo-server-android.apk` (arm64 only), signed with the app's key;
the devel and the nightly builds name theirs `-devel` and `-nightly`.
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
as docs/admin/server.md, "The API and who may use it", says.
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
again (see "Rebooting from the web UI");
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
(below, and docs/admin/https.md),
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

`massimo install -remove` stops and removes the service,
its units and the binary; `-purge` also removes the settings, the state,
the logs and the user.
The state, `/var/lib/massimo`,
holds the store, the key file and the server's local backups:
copy the backups you want to keep off the box first.
A local backup target in another directory is left alone.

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
(`packaging/line`, [docs/releasing.md](../docs/releasing.md#the-release-line)),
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
and `cloudflare.sh` (see `-acme-dns-hook` above;
it suggests their `curl` and `jq`),
and the reboot helper's `massimo-reboot.path` and `.service`,
disabled (see "Rebooting from the web UI");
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
as docs/admin/server.md, "The API and who may use it", says:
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
as "Install by hand" describes.
A new password that is one of the commonest is refused
(`MASSIMO_COMMON_PASSWORDS=off` there takes them, for a test server;
docs/admin/server.md, "Common passwords").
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
`-tls` and its options into the settings as "Install with `massimo install`" puts them,
`-listen` as the listen drop-in there and the update helper's health drop-in,
the update helper's path unit enabled, or disabled with `-no-update-helper`,
`-reboot-helper` and `-no-reboot-helper` as the reboot helper's path unit
enabled or disabled,
then a restart, by the rule of "Install with `massimo install`".
`massimo install -remove` points at `apt remove massimo`;
`apt purge massimo` takes the settings, the store, the logs and the user too,
as `-remove -purge` does,
the key file and the server's local backups in `/var/lib/massimo` included;
a local backup target in another directory is left alone.
A box set up with `massimo install` keeps its own updater:
the package refuses to install over it until `sudo massimo install -remove` has run,
which keeps the settings and the store;
a `-listen` address is set again afterwards with `sudo massimo install -listen <addr>`.

**Updates through apt.**
The package's update helper is the one of "From the web UI" below,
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

The package is built by `make packages` (nfpm, at the version the Makefile pins,
through `go run`) from `nfpm.yaml`,
the scripts in `deb/` and the unit `deb/unit.sh` derives;
`make deb-test` installs,
checks and purges it in a Debian container (`deb/test.sh`),
as CI does on trixie and on bookworm.
That container has no systemd;
`make deb-systemd-test` runs the cases that need one (`deb/systemd-test.sh`),
each in a container of its own with systemd as its first process:
the first start left to the owner and the owner line as printed,
the restart of a running service,
the upgrade from v0.12.0-alpha.1 with the service running,
a person called massimo, a box an older release took over,
and `massimo install` over v0.12.0-alpha.1's hand install. lintian reports two
errors by design,
the statically linked binary and the missing Debian-format changelog (the
changelog is `CHANGELOG.md` on GitHub).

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
("The store").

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
the key itself is on the site too, as `massimo.asc`, for a check by hand.
A new key would reach the boxes only through a keyring package carrying both
keys in one file on a site the old key still signs,
which `publish.sh` does not make: it signs each kind of suite with one key.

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
Both public halves are committed,
`packaging/apt/archive-key.asc` and `packaging/apt/rolling-archive-key.asc`,
so that either run makes the same keyring package,
and `publish.sh` refuses to sign a suite with a key whose fingerprint is not
the committed one for its kind.

The repository is built by `packaging/apt/publish.sh` in the release workflow
(the pool from GitHub's releases, `apt-ftparchive`, `InRelease` signed by gpg,
the keyring package by nfpm) and put on the site with the pages and the docs
(see "The site"); it has no state of its own,
so a release that is deleted on GitHub leaves the pool at the next release.
Each release also carries the signed index as `massimo-apt-index.tar.gz`,
so that the site can be rebuilt from `main` without the key,
which only the release tags reach:
`apt/dists/` as signed, `apt/massimo.asc` and `apt/massimo-rolling.asc`,
the snippet, `apt/massimo-archive-keyring.deb`, and `apt/pool.tsv`,
one line per package of the pool, tab-separated:
its path under `apt/`, its SHA-256,
and the download URL of the release file it is,
or `included` for a package in the tarball itself (the keyring package);
`publish.sh --index-asset <file>` writes it.
A rolling build's run writes the index of its one suite
(`publish.sh --rolling <flavour>`) and attaches it to `release/<flavour>`,
replacing the one before;
`packaging/site/build.sh` adds each rolling index beside the numbered suites,
and leaves out a suite whose index is missing or does not check out,
with a warning, so that a failed rolling build takes no site offline.
`packaging/apt/test.sh` builds it from `dist/` with two throwaway keys,
checks that `publish.sh` refuses a key that is not the committed one,
verifies `InRelease` and the index asset, the keyring package's two files,
and a rolling suite that verifies with the rolling key alone,
builds the site from the repository, from the index asset alone,
and from it with the rolling index,
and installs from that in a container as the snippet above does,
the rolling suite beside it,
then upgrades to a newer package through the update helper while another
process holds apt's lock,
as CI does on trixie and on bookworm (`make apt-test`).
Until the owner has made the key and set the secrets,
the workflow skips the steps.

The owner's steps, once:

- Make the key, offline:
  `gpg --quick-gen-key "Massimo apt repository" rsa4096 sign 2y`;
  the fingerprint is `<fpr>` below.
- Put `gpg --armor --export-secret-keys <fpr>` into the secret `MASSIMO_APT_KEY`
  of the `signing` environment and the passphrase into `MASSIMO_APT_KEY_PASSPHRASE`
  (GUIDELINES/project/CI.md, section 5).
- In the repository's settings, Pages → Source: GitHub Actions.
- Then Environments → `github-pages` → Deployment branches and tags:
  add a rule for the version tags, `v[0-9]*.[0-9]*.[0-9]*`.
  The environment GitHub makes for Pages deploys from the default branch only,
  and a release's deploy runs for its tag,
  so without the rule a release's deploy is refused;
  a push to `main` deploys under the default rule.
- The domain (the CNAME, the custom domain and HTTPS set on 2026-11-09):
  verify `metaworx.ch` for the account under its settings → Pages,
  with the TXT record GitHub names, so that no other account can claim it;
  at the DNS provider, a CNAME record
  `massimo.metaworx.ch` → `metaworx.github.io` (the account's address,
  without the repository's name);
  in the repository's settings, Pages → Custom domain `massimo.metaworx.ch`,
  then "Enforce HTTPS" once GitHub has the certificate.
  A site deployed by a workflow needs no `CNAME` file.
- Before the key expires,
  `gpg --quick-set-expire <fpr> 2y` and the secret again;
  the next release publishes the renewed key and a newer keyring package.
- The rolling apt key (done on 2026-11-12):
  `gpg --quick-gen-key "Massimo apt repository (rolling)" rsa4096 sign 2y`,
  its secret key in `MASSIMO_ROLLING_APT_KEY` of the `signing-rolling` environment
  and its passphrase in `MASSIMO_ROLLING_APT_KEY_PASSPHRASE`;
  its public half committed as `packaging/apt/rolling-archive-key.asc`
  (`gpg --armor --export "=Massimo apt repository (rolling)"`),
  as the other key's is as `packaging/apt/archive-key.asc`.
  A renewed or new key is committed again before the run that signs with it.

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

## The F-Droid repository

The Android app installs and updates through F-Droid's app from the project's
own repository, <https://massimo.metaworx.ch/fdroid/repo> (AP MobileApp,
Block 23), as the apt repository serves the Debian package.
Someone types `massimo.metaworx.ch` into F-Droid's app, compares the
fingerprint it shows with the one on the page <https://massimo.metaworx.ch/fdroid/>,
and gets the app and every later release.
The page shows the address, the fingerprint of the repository's certificate,
the `fdroid.link` link and its QR code, how to turn on beta versions,
and how to check the app's signer.

**What it holds.**
The app, `ch.metaworx.massimo`, as the APKs of the numbered releases
(`v<x>.<y>.<z>` and its alphas, betas and release candidates; a release without
`massimo-android.apk` is passed over, and so are the rolling releases).
Which of them (D176-E, `choose-versions.sh`, a function of the tags alone):
the newest version of every minor of the current major and the newest version
of every other major, since Android installs no older version over a newer one
and a phone with an old Android finds the newest version it can run;
the current major is the newest stable release's, or the highest while no
release is stable, so that the first alpha of a new major does not make it the
current one and the stable line keeps its minors;
a pre-release older than the newest stable release is left out,
since F-Droid marks as unstable only what is above the suggested version
and would offer such a one as stable; and the newest stable release stays
whatever the rule says, since it is the suggested version.
The suggested version is the newest stable release's, and none is named while
there is none: F-Droid then marks nothing unstable and everyone gets the
newest alpha.
From the first stable release on, F-Droid's app offers an alpha, a beta or a
release candidate above it to a user who turned on beta versions only,
for the app or for all; it has the one channel, so they cannot be kept apart.
The page says so before that release comes out.
The script fails above 200 MB of APKs (`--max-size-mb`),
the app's and the add-on's together,
for a person to decide what goes.
The nightly and the devel build have a repository of their own,
the rolling one ("The rolling F-Droid repository", below).

**The add-on, Massimo Server** (AP MobileApp v2.0, Block 7).
The repository holds a second package,
`ch.metaworx.massimo.server`, the add-on that runs the server on the phone,
from the releases that carry `massimo-server-android.apk` beside the app
(a release without the app gives no add-on).
It is signed by the app's key, since the app and the add-on check each other's signature,
and has the versionCode of its release's app.
The rule above is run for each package on the releases that carry it,
so that an add-on that the latest releases do not carry is not taken away:
Android installs no older version over a newer one.
Each package has its own suggested version, by the same rule.
A release without the add-on is as good as one with it,
and the repository of no add-on release is made as before there was one:
the app is listed, the add-on begins with the first release that carries it.

**How it is made**, by three scripts of `packaging/fdroid/`, so that no key runs
beside a Python package:

- `publish.sh`, without a key (modelled on `packaging/apt/publish.sh`):
  lists the releases through `gh`, takes each chosen release's APK
  (the app's and the add-on's) and its
  `SHA256SUMS` with the signature, and checks the signature against the release
  key, the APK's sum, its package, its one signer against
  `app/android/signing/app-cert.pem` and its v3 signature,
  and runs `fdroid update --nosign` with the repository certificate's public
  key.
  fdroidserver (AGPL-3.0, a tool of the build alone) and the Python packages
  under it are installed into a virtual environment from
  `requirements.txt`, pinned by version and hash;
  the app's name and texts in English and German are kept once in
  `app/android/fastlane/metadata/android/`, in Fastlane's layout,
  where `publish.sh` reads them (`--metadata` names another directory),
  and the add-on's in `app/android/server/fastlane/metadata/android/`
  (`--addon-metadata`), read only where a release carries the add-on.
  It writes `repo/`, unsigned, and `apks.tsv`.
- `sign.sh`, with the key and without fdroidserver, which takes nothing on
  trust that the first job made:
  it refuses a keystore whose certificate is not the committed one before it
  makes anything;
  it lists the releases itself, chooses among them by the rule above for each
  package, and requires `apks.tsv` to name exactly the chosen ones, each by the
  one address a release's APK has
  (`https://github.com/<repo>/releases/download/<tag>/massimo-android.apk`,
  the add-on's `massimo-server-android.apk`),
  so that the first job cannot leave the newest out or keep one the rule drops;
  it fetches every chosen release's `SHA256SUMS` and verifies it with the
  release key, and holds each APK to the sum there, to its package, to the
  app's one signer and to its v3 signature;
  a release's add-on has its app's versionCode;
  it reads each APK's versionCode and versionName, which the index must carry;
  and it holds the index to all of that with `check-index.py`:
  the app's package and, where the list has an add-on, the add-on's and no other,
  exactly those APKs, each with its sum and the app's
  signer, only the fields of a version that an APK alone gives, each package's
  newest stable release as its suggested version, no mirror, no other address, no
  request to install or uninstall, no link among the files, and timestamps at
  most 7 days in the past and 1 hour in the future.
  It passes on the three index files, the APKs of the list, and the icons and
  graphics (PNG or JPEG), and nothing else the first job left in its directory.
  It signs `entry.jar` with `apksigner` (the JAR signature alone, for Android 6
  and 7) and `index-v1.jar` with `jarsigner` (SHA1withRSA with SHA1 digests,
  which the old clients of that index read), and reads both back: each jar
  holds its JSON file as it was checked and nothing else, and has one signer,
  the committed certificate.
  The keystore's password is kept out of the environment and reaches only the
  three programs that sign or read the key: `keytool`, `apksigner sign` and
  `jarsigner`.
  A bad package in the first job can spoil a text and cannot slip an app in.
- `choose-versions.sh`, the rule above.

`publish.sh` and `sign.sh` take `--kind numbered|rolling`, numbered by default.
`lib.sh`'s `fd_profile` sets what a kind has of its own:
the packages, the key's alias, the certificates, the address,
the texts and the name of the index asset.
The rolling repository is made by the same functions, not by copies of their checks.

`test.sh` (`make fdroid-test`) runs them with throwaway keys,
APKs made and signed in the test and a `gh` of its own: the table of tags, the
repository and its index, what each script refuses (an APK of another signer, a
wrong sum, another package, a foreign key, an index that is not the releases',
a timestamp outside its window, the size limit), the signed result read back,
all of it for releases without an add-on and, at its end, for releases with one,
the index asset, and the site built from it (below) with a `curl` of its own,
and what that build refuses (a jar that does not verify or holds more than its
JSON file, an index or a list that is not the signed index's, a file in the
tarball that `sign.sh` does not write, an APK address off GitHub).
It also fails where `app/android/signing/fdroid-cert.pem` is committed without
`packaging/site/fdroid-qr.svg` (below).
CI runs it once, on trixie, in the Debian package job.

**The jobs** of `release.yml`, for a version tag:

1. "Index the F-Droid repository", after "Publish the Android app"
   (`needs`, since a job without an environment that waited inside for a job
   of the `signing` environment would start polling before anyone has approved
   it): no environment and no secret, `publish.sh` with fdroidserver.
   Its repository goes to the next job as an artifact.
   Nothing depends on it but the next job and the site:
   a failure holds back no binary, no apt and no app, and fails no release
   (`continue-on-error`).
   That is about the job: a fault that the site's build finds in a repository
   is another matter (below).
2. "Sign the F-Droid repository", in the `signing` environment, started beside
   "Sign and publish" under the one approval and waiting inside for the first
   (`packaging/wait-for-job.sh`): `sign.sh` with the key, no fdroidserver and
   no cache of any kind.
   It attaches `massimo-fdroid-index.tar.gz` to the release,
   from which the site takes the repository.
   Without the key's two secrets or without
   `app/android/signing/fdroid-cert.pem` it warns and signs nothing,
   as the app's signing job does, and so where the first job did not succeed
   or its artifact is not to be had (the download is `continue-on-error`, and
   its failure gives the same warning);
   a refusal of `sign.sh` fails the job.
   The job takes an index that is at most about an hour old:
   the first job runs after the app is published, and this one waits for it
   for 3600 s at most.
   `sign.sh` takes timestamps at most 7 days in the past and 1 hour in the
   future, which leaves room for the one late case, the signing job run again
   alone: it takes the same artifact, which is kept one day, and within that
   day signs the same index again; after it the download fails, and the job
   ends green with the warning and signs nothing.
   To get an index then, re-run "Index the F-Droid repository" on its own,
   then "Sign the F-Droid repository";
   the repository goes online with the next deploy of another commit,
   since Pages keeps the first deploy of a commit (see "The site").

The site (`site.yml`) waits for these two and for the rolling repository's two
and is built whatever they answer:
from the index made last (below).
A failed F-Droid job stops no deploy of the apt repository or the docs.
A fault that `build.sh` finds in a repository once a release carries an index
stops all of it: the build ends in exit 1 and nothing is deployed (below).

**The key** is an RSA key of 4096 bits in a PKCS#12 keystore, alias `fdroid`,
that the owner makes and keeps in two places, as `app/README.md`,
"The signing keys", has it for the app's.
The secrets `MASSIMO_FDROID_KEYSTORE` (the keystore in base64) and
`MASSIMO_FDROID_KEYSTORE_PASSWORD` are in the `signing` environment;
its certificate, which is public, is committed as
`app/android/signing/fdroid-cert.pem`, and `sign.sh` signs only with a key
that has it.
The owner's steps, once, are that section's commands with the alias `fdroid`
and the secrets above (the commands are `keytool -genkeypair` and
`keytool -exportcert`, then the keystore and its password into `signing`):
`app/README.md` has them written out for this key too.
The QR code of the page is drawn from the certificate's fingerprint (below):
it is committed together with the certificate, in the same commit, and
`packaging/fdroid/test.sh` fails where the certificate is committed without it.
The repository's code reached `main` with the upward merge of `maint/0.18`
(AP MobileApp v2.0, Block 23), before the next 0.18 tag,
so that a site built from `main` keeps `/fdroid/repo/` too,
from the newest index, once a release carries one (see "On the site", below).

The repository's fingerprint, the one the page shows and F-Droid's app asks
a user to compare, is the SHA-256 of that certificate's DER form;
`packaging/site/build.sh` computes it from the committed file at every build:
`openssl x509 -in app/android/signing/fdroid-cert.pem -outform DER | sha256sum`.

**The index asset.**
Each release also carries the signed index as `massimo-fdroid-index.tar.gz`,
so that the site can be rebuilt from `main` without the key,
which only the release tags reach:
`fdroid/repo/` as signed (`entry.json` and `entry.jar`, `index-v1.json` and
`index-v1.jar`, `index-v2.json`, the icons), without the APKs,
and `fdroid/apks.tsv`, one line per APK, tab-separated:
its path under `repo/`, its SHA-256,
and the download URL of the release file it is.
`sign.sh --index-asset <file>` writes it.

**On the site** (see "The site"): `packaging/site/build.sh` takes a repository
just signed (`--fdroid`), or, in a release's run too, the index asset of the
numbered release whose index was made last (`--fdroid-index newest`),
and puts the repository at `fdroid/repo/`.
The index asset's own time counts and not the highest version:
F-Droid's app leaves aside an index that is not newer than the one it has seen.
What the build checks, with no key, before it serves anything:

- the certificate exists, and `jarsigner` and `keytool` (the JDK's, JDK 17 or
  later; the site's job puts the runner's on the `PATH`) are there to read the
  jars: without any of them the build fails and says so;
- `entry.jar` and `index-v1.jar` verify with `jarsigner -verify` (by the JDK's
  own rules for `entry.jar`, which is signed with SHA-256; with the one rule that
  disables SHA1 lifted for `index-v1.jar`, which is signed with SHA1 for the old
  clients), and the one signer that `keytool` reads from what Java verified is
  that certificate;
- each of the two jars is one plain archive: it begins with a local file
  header, ends with the 22 bytes of its end-of-archive record with no comment
  after them, its central directory ends where that record begins and starts
  where the record says, and it uses no zip64; a second archive in the comment
  of the record, bytes before the first entry or a comment refuse it, since
  Java (which verified the signature) and Python (which reads the file) find
  the archive in a file by different rules and could be shown different ones;
- each of the two jars holds its JSON file, byte for byte equal to the one
  beside it, and nothing else but one signature, which is `META-INF/MANIFEST.MF`,
  one `<N>.SF` and its block `<N>.RSA`, `.DSA` or `.EC`, named in capitals:
  a block with no signature file beside it, a second one, or a member under
  `META-INF/` in another case refuses, since Java pairs the files of a signature
  without regard to case;
- `index-v2.json` is the file the signed `entry.json` names, by SHA-256 and
  size;
- the APK sums are the signed `index-v2.json`'s, by file name: `apks.tsv` names
  the same APKs, each once, with the same sums, and the APKs of a directory
  (`--fdroid`) are those the index names and no others;
- `index-v2.json` and `index-v1.json` list the app's package of the repository,
  and, or not, its add-on's, the same ones both, and no other (`index_apks`):
  `ch.metaworx.massimo` and `ch.metaworx.massimo.server` for this repository,
  `ch.metaworx.massimo.nightly` and `ch.metaworx.massimo.nightly.server`
  for the rolling one;
  an index of one package is served too,
  one made before there was an add-on or from releases that carry none;
- a repository directory (`--fdroid`) is held to the same names as an index
  asset: the five index files and the images (PNG and JPEG under `icons*/`,
  `ch.metaworx.massimo/` and `ch.metaworx.massimo.server/`), as plain files;
  the APKs of a directory are at its top and nowhere else, and the asset adds
  `apks.tsv` and holds no APK;
  a page, a status file or an APK in a subdirectory refuses;
- every image is the signed index's: `index-v2.json` gives the SHA-256 and the
  size of each image it refers to, and an image of that name has them;
  of the others only what `fdroid update` makes besides is let through, and by
  no sum the index has: the launcher icon of a version in `icons/` and in each
  `icons-<density>/` as `<package>.<versionCode>.png`, where the index lists
  that version (the file is a PNG, by its first eight bytes, of at most 2 MiB),
  and a copy under the package's directory of an image the
  index names, by its bytes (the plain name beside the one with the hash in
  it); any other image refuses the repository.
  The images the index names and the directory lacks are not asked for:
  `sign.sh` passes on no file whose name has a `=` in it, as the names
  `fdroid update` makes from a hash have;
- each APK is fetched, over https alone, from
  `https://github.com/<repo>/releases/download/<tag>/massimo-android.apk`
  (the add-on's `massimo-server-android.apk`),
  with this repository and a numbered version tag, and has the sum the signed
  index names.

Anything that does not check out fails the build.
A deploy replaces the whole site, so once a release carries an index
a build that cannot get it, or finds that it does not check out, deploys
nothing: that is `build.sh`'s exit 1, and the apt repository and the docs are not
deployed either (a failed F-Droid job is another case: the site takes the newest
index, and the apt repository and the docs are deployed).
While no release carries an index, the site is built without `fdroid/repo/` and
deployed as before, since there is nothing to take offline.
Deleting the asset from every release would take the repository offline at
the next deploy: nothing tells that from a repository never made.
The page `/fdroid/` (`packaging/site/fdroid.html`, English and German) and the
home's link to it are part of the site where it has the repository, which needs
the certificate (the page shows its fingerprint) and the QR code (below).
The repository's own address, `/fdroid/repo/`,
shows a small page in place of a 404 (`packaging/site/fdroid-repo.html`,
English and German,
with no fingerprint: it points to `/fdroid/`);
the app opens it to fetch the add-on.
What both pages say of the add-on stands between `BEGIN ADDON` and `END ADDON`,
and is kept only where the repository holds the add-on's APK;
it is the site's file and none of the repository's,
which `build.sh` writes after the checks above,
so that a repository or an index that brings an `index.html` of its own is refused.

**The QR code** of the link is a committed SVG, `packaging/site/fdroid-qr.svg`,
drawn once with `main`'s `internal/qrcode` from the `fdroid.link` link the
page shows, since the address and the key do not change;
`build.sh` includes it where the page is built and fails clearly where it is
missing.
The link carries the certificate's fingerprint, so the QR code is committed in
the same commit as `app/android/signing/fdroid-cert.pem`;
`packaging/fdroid/test.sh`, which the Debian package job runs, fails where the
certificate is committed and the QR code is not, so that CI says so before a
release's site build does.
`TestFDroidQRCodeHoldsTheCertificatesLink` of `internal/qrcode` reads the picture back,
as that package's own tests read the codes it draws (`internal/qrcode/qrtest`),
and requires the link it holds to be
`https://fdroid.link/#https://massimo.metaworx.ch/fdroid/repo?fingerprint=`
and the SHA-256 of the DER form of the committed certificate in capitals,
which is what `build.sh` puts into the page.
A certificate changed without a new picture,
or a picture of another link, fails `go test`, in Vet and test.
The rolling repository has a picture and a test of its own (below).

**A release from a line without the add-on.**
A release runs the scripts of its own tag,
and those of a line before 0.20 know one package, the app.
Where a newer version tag is on `origin`, of whatever flavour
(`packaging/newer-release.sh`), such a release makes no F-Droid repository
and deploys no site, so it takes nothing out of the repository.
So a 0.19.x cut after a 0.20 pre-release is published with its app on GitHub,
and the index made last stays the 0.20 release's, with the add-on.
F-Droid's app offers that 0.19.x
only once a later release of the newest line makes the repository again,
which holds the newest version of every minor (above);
until then a fix in it reaches nobody through F-Droid.
A tag made before that check, such as `v0.18.0-alpha.4`, has none:
a release run of it made again would index the app alone,
and that index, the newest made,
would take the add-on out until the next release of the newest line.
The `maint/0.17` tree has no F-Droid repository at all.

**What a thief of the key could do:** offer another app, or an old version of
ours, to whoever uses the repository; not an update of the installed app,
whose signature Android checks.
The answer is a new repository key, which every user adds by hand.
So **the address and the key are for good**:
both are in the clients of everyone who added the repository.

The files of `packaging/fdroid/`:

| File | What |
|---|---|
| `publish.sh` | the repository without a key: the releases' APKs checked, `fdroid update --nosign` |
| `sign.sh` | the checks again, `entry.jar` and `index-v1.jar` signed with the key, the index asset |
| `choose-versions.sh` | which releases it holds, from the tags |
| `choose-rolling.sh` | which of the rolling repository's two builds it holds, from their versionCodes |
| `check-index.py` | the index held to the APK list (standard library only) |
| `lib.sh` | the checks of a release's app and add-on that `publish.sh` and `sign.sh` share, and the two kinds' profiles |
| `requirements.in`, `requirements.txt` | fdroidserver, and with its hashes what it needs |
| `rolling/metadata/android/` | the nightly app's store texts, "Massimo nightly", English and German |
| `rolling/server/metadata/android/` | the nightly add-on's store texts, "Massimo Server nightly", English and German |
| `test.sh` | the test: `make fdroid-test` |
| `test-rolling.sh` | the rolling repository's test: `make fdroid-rolling-test` |
| `test-rolling-site.sh` | the site with both repositories: `make fdroid-rolling-site-test` |

## The rolling F-Droid repository

A second F-Droid repository, for testing, holds the app of the devel and the nightly build
(AP MobileApp v2.0, Block 24): <https://massimo.metaworx.ch/fdroid/rolling/repo>.
Its app is `ch.metaworx.massimo.nightly`, "Massimo nightly",
which installs beside the release app and replaces nothing of it.
The app is signed with the rolling app key (`app/android/signing/rolling-cert.pem`),
which now signs the devel build's app as well as the nightly build's,
and the repository's own key signs the index.
It is no source of stable releases: the numbered repository is.
Its address needs to be typed in full:
the host `massimo.metaworx.ch`, typed into F-Droid's app,
reaches the numbered repository alone.
The page <https://massimo.metaworx.ch/fdroid/> has the rolling repository's address,
its fingerprint, the nightly app's signer, the `fdroid.link` link and the QR code,
in a part of its own.
The rolling repository needs the numbered one on the site,
since that page is where its address and fingerprints are:
a site without the numbered repository has no rolling one either.

**What it holds.**
At most two APKs of the app, one per build,
each as `ch.metaworx.massimo.nightly_<versionCode>.apk`,
and at most two of its add-on, `ch.metaworx.massimo.nightly.server_<versionCode>.apk`
(`massimo-server-android-nightly.apk` and `-devel.apk` on the two releases,
signed by the rolling app key, with the versionCode of its build's app).
The add-on's builds are chosen by the same rule on their own versionCodes,
and a build without the add-on leaves the add-on to the other.
The nightly build's is always held, and is the suggested version (`CurrentVersionCode`).
The devel build's is held only where its versionCode is above the nightly's
(`choose-rolling.sh`),
and F-Droid's app offers it above the nightly build to a user who turned on beta versions.
Equal versionCodes are one commit, so one APK, the nightly's.
A devel build below the nightly's is left out,
as the numbered repository leaves out a pre-release older than the newest stable release.
With no nightly APK on its release, nothing is suggested and the devel build stands alone.
The versions are functions of the commit (`packaging/version.sh`
and `packaging/app-version.sh describe`),
so that the devel and the nightly build of one commit make the same one.
A build's release without its APK, its `SHA256SUMS` or the signature is passed over.

**The two kinds of run.**
A push to `main` whose tests passed is a devel build, and every night,
or a manual run on `main`, a nightly build.
Both publish their release (`release/devel`, `release/nightly`, replaced in place)
in the `rolling` job of `release.yml`.
Then two jobs make the repository from the two releases as they are:
"Index the rolling F-Droid repository" (`publish.sh --kind rolling`,
fdroidserver, no key, no environment)
and "Sign the rolling F-Droid repository"
(`sign.sh --kind rolling`, the key, no fdroidserver;
GUIDELINES/project/CI.md, section 6).
They run only where `rolling` published its build.
The kind that ran last attaches its signed index to its own release
as `massimo-fdroid-rolling-index.tar.gz`, which the next build's Publish step keeps,
and the site takes the newer of the two.
The releases' assets are replaced by every build,
so the index holds its APKs, as the apt index holds its packages,
and no address of one.
Signings are serialised by the concurrency group `fdroid-rolling`
on the signing job alone, and none is cancelled once it runs;
a group over `rolling` as well could cancel a nightly build's publishing for a devel build's.
A signing that waited in vain leaves its index to the next run's,
which is made from the releases as they are.

**Tamper and drift.**
`sign.sh --kind rolling` holds each APK of the list by itself,
trusting nothing of the first job:
its sum against the list, its package, its one signer against `rolling-cert.pem`,
its versionCode and versionName, which the index must carry, its name,
that a build's add-on has its app's versionCode,
and the list against `choose-rolling.sh`'s rule for each package,
and then the index as for the numbered repository.
What fails the job is a TAMPER, which no honest run makes:
an APK, a sum, a signer or a field that is not right,
an address or a request a client must not be given,
a stale or future-dated index, a link, a `SHA256SUMS` the rolling key did not sign,
a keystore that is not the committed certificate's,
any key, certificate or release key of the numbered repository,
and a certificate issued again over the numbered repository's key
(the public key is compared as well as the certificate),
and an index that holds what the releases do not carry,
with no release file newer than it (below).
What only warns is a DRIFT, with exit status 0, nothing signed and nothing written:
the index passed every check, and the releases are not what it was made from,
since a newer push replaced an APK in between.
A listed APK is then not the one the signed `SHA256SUMS` names now,
or a build's release carries none now,
or the rule keeps other builds of those now there.
A drift is looked for after the tamper checks,
so that a bad index is never passed off as a late one,
and only what the releases name now is signed.
Two rules keep the one from passing for the other.
The releases moved on only where one of their files,
a `SHA256SUMS` or an APK of either release, is newer than the index's own timestamp
(`entry.json`'s) less ten minutes for the clocks.
Where none is, the releases are what they were when the index was made,
and an index that does not hold what they carry is a tamper,
however genuine each of its builds is:
an index of an older build, of the devel build alone while the nightly's is live,
or with a build dropped.
And the other flavour's `rolling` job replaces the files of its release one by one,
outside the signing group, so that a read can meet a release half replaced
(the new APK with the old `SHA256SUMS`, the new `SHA256SUMS` with the old signature).
A check of the releases that fails is therefore made again once,
after `FDROID_RACE_WAIT` seconds (60; the tests set it by a `sleep` of their own),
and fails the job only where it fails again
with the files of the two releases (name, id and time of each)
unchanged since before the first read.
Where it passes the second time, or the files changed, it is a drift:
the releases were being replaced.
The signing step attaches the index only where `sign.sh` wrote one.
A tamper fails the job and stops no deploy:
the site keeps the signed index the release held before,
or leaves the rolling repository out (below).

**The key** is as the numbered repository's:
an RSA key of 4096 bits in a PKCS#12 keystore of its own, alias `fdroid-rolling`,
which the owner makes and keeps in two places.
The secrets `MASSIMO_FDROID_ROLLING_KEYSTORE` (in base64)
and `MASSIMO_FDROID_ROLLING_KEYSTORE_PASSWORD` are in the `signing-rolling` environment,
which `main` alone may use and which has no required reviewers,
so that the signing job follows `rolling` by plain `needs` and polls nothing.
Its certificate is committed as `app/android/signing/fdroid-rolling-cert.pem`,
and `sign.sh` signs only with a key that has it.
The numbered repository's key and the rolling one's refuse each other:
each script takes the other kind's certificate, app certificate and release key
as an error.
Without the two secrets or the certificate the signing job warns and signs nothing,
and the site keeps the rolling repository of the newest signed index, or has none.
The owner's steps are those of `app/README.md`, "The signing keys",
with the alias, the names and the environment above.

**The QR code** of the link
`https://fdroid.link/#https://massimo.metaworx.ch/fdroid/rolling/repo?fingerprint=<fingerprint>`,
the fingerprint the SHA-256 of the DER form of `fdroid-rolling-cert.pem` in capitals,
is a committed SVG, `packaging/site/fdroid-rolling-qr.svg`,
drawn once with `main`'s `internal/qrcode` as the numbered one is.
The certificate and the picture are committed in one commit.
`packaging/fdroid/test-rolling-site.sh` fails where the certificate is committed without it.
`TestFDroidRollingQRCodeHoldsTheCertificatesLink` of `internal/qrcode` reads the picture back
and requires that link;
it skips while no certificate is committed,
and requires the picture from the day the certificate is.
`build.sh` ends in exit 1 where the certificate is committed and the picture is not,
the one exit of 1 the rolling repository has.

**On the site** (see "The site"):
`packaging/site/build.sh` has `--fdroid-rolling <dir>`,
the signed repository of a run as `sign.sh --kind rolling` wrote it,
or `--fdroid-rolling-index <file|newest>`,
the signed index of a rolling release, `massimo-fdroid-rolling-index.tar.gz`;
`newest` takes the one made last of `release/nightly` and `release/devel`,
by the asset's own time.
`--fdroid-rolling-cert` and `--fdroid-rolling-qr` name the two files above
where they are not at their places.
Without one of the first two the site has no rolling repository,
and `--no-fdroid` takes neither.
`site.yml` passes `--fdroid-rolling-index newest` in every run.
The repository is put at `fdroid/rolling/repo/`,
with a page at its address (`packaging/site/fdroid-rolling-repo.html`,
written after the checks, like the numbered one's)
and its part of the page `/fdroid/`,
between `BEGIN ROLLING` and `END ROLLING` in `packaging/site/fdroid.html`.
What the pages say of the nightly add-on stands between `BEGIN NIGHTLY-ADDON` and `END NIGHTLY-ADDON`,
and is kept only where the rolling repository holds the add-on's APK.
Where the site has no rolling repository that part is dropped with its markers,
so that `/fdroid/` and the repository's files are the numbered ones
as they were, file for file.
The home page `index.html` is not:
it carries one sentence about the rolling repository's certificate
(`docs/fragments/_trust.md`) even where the site has no rolling repository.
The checks are the numbered repository's, the same functions under the rolling profile:
the certificate for the two jars,
the package `ch.metaworx.massimo.nightly`, and, or not, its add-on, in both indexes,
the layout, the images and the links,
and `apks.tsv` against the signed index, one for one,
with the APKs inside the tarball, no network and no address.
The site does not read an APK's signer, versionCode or versionName:
that is the signing job's, where `apksigner` and `aapt2` are.
The site holds each APK to the sum the signed index names and to the list.
The failure policy is the rolling apt suites', not the numbered repository's:
a fault of the rolling repository of any kind leaves `fdroid/rolling/` out
with a `::warning::` line and does not change the exit status,
so that a faulty rolling build takes no site offline.
Such a fault is no release or asset yet, a listing that fails, a check that fails,
no certificate committed yet, or no numbered repository on the site.
A fault of the numbered repository still fails the build, as before.

**Known limits.**
- A signing job still pending in the group `fdroid-rolling` is cancelled when a newer one queues,
  since GitHub keeps one waiting job per group.
  The run can show it as cancelled; the next run indexes both releases.
- The numbered site stays the numbered one, file for file,
  in `/fdroid/` and in the repository's files;
  the home page `index.html` carries one sentence about the rolling certificate
  even where the site has no rolling repository.
- Block 23's gaps are open still:
  the index's `minSdkVersion`, `maxSdkVersion`, permissions, `nativecode` and `added`
  are not compared with the APK,
  and an index of an older genuine pair of builds is refused as a tamper
  only by the rule above (no release file newer than the index);
  where one is newer, it is a drift, which signs nothing.

`test-rolling.sh` (`make fdroid-rolling-test`) tests the repository
with throwaway keys, small APKs made and signed in the test and a `gh` of its own:
the table of versionCodes, what `publish.sh` and `sign.sh --kind rolling` refuse as tamper
and what they only warn of as drift, the half replaced release read again after a wait,
and the signed result read back.
`test-rolling-site.sh` (`make fdroid-rolling-site-test`) tests the site built with both repositories,
in both languages, and each fault that leaves the rolling one out.
CI runs both once, on trixie, in the Debian package job, after `test.sh`,
with fdroidserver installed once into a virtual environment that the three tests share (`FDROID_VENV`).
`packaging/rolling_fdroid_test.go` and `packaging/rolling_fdroid_site_test.go`
hold the workflows' jobs, conditions and wiring.

## A release of an older line

A release of a line, where a newer version is published,
reaches F-Droid, apt and the site, and takes nothing newer offline,
since both repositories list every published release.
What it does not take from its own tag is what a newer line may have added to:

- The site is `main`'s `site.yml`, building `main`'s tree (see "The site").
- The scripts of the repositories, their requirements and their certificates
  are the newest release's (`packaging/newer-line.sh`, in the jobs that build
  apt, index F-Droid and sign it): the newest newer release that carries the
  job's index asset, at the commit its manifest names,
  signed by the release key of the run's own tree, checked out into
  `newer-line/`; the job summary names the tag and the commit.
  Where no newer release carries one, F-Droid is skipped with a warning
  and apt fails.
  The two F-Droid jobs choose each for itself, and the signing one signs
  nothing where they differ: re-run "Index the F-Droid repository" on its own,
  then "Sign the F-Droid repository";
  the repository goes online with the next deploy of another commit,
  since Pages keeps the first deploy of a commit (see "The site").
- The apt job lists the releases again before it attaches its index,
  and attaches nothing where they changed: run the job again.

apt keeps the ten newest releases of each channel (`publish.sh --releases`),
by version, so an older line's patch can fall out of apt
once ten newer releases of its channel exist.

Approve one release run at a time, so that two runs do not overlap.

What an older line relies on in `main`'s side is listed and tested in
`packaging/older_line_test.go`: `site.yml`'s inputs and permissions,
the scripts' options, variables and outputs.
An input is added on `main` before a caller passes it.

## The site

The project's site, <https://massimo.metaworx.ch>,
is built by `packaging/site/build.sh`, without a key,
and deployed to GitHub Pages by `.github/workflows/site.yml`,
which the release workflow calls at every run: a release,
a push to `main` (the devel build) and the nightly build.
A release calls `main`'s `site.yml` and builds from `main`'s tree,
not from its tag's:
a deploy replaces the whole site,
so an older line's copy would drop what it does not know of.
A release commit is deployed by its tag's run alone:
its push to `main` runs no release workflow, since the tag's run tests it,
and a nightly build that finds it at `main`'s head builds and deploys nothing
(GUIDELINES/project/CI.md, section 6).
Pages keeps the first deploy of a commit:
deploy-pages names a deploy by the run's commit, `GITHUB_SHA`,
and a later deploy of the same commit reports success and changes nothing.
On 2026-11-11 a nightly build had deployed the release commit of
v0.14.0-alpha.1 with the index of the release before,
and apt did not offer the release until the next commit's deploy.
A redeploy therefore needs a commit Pages has not deployed yet:
the next push to `main`, or `gh workflow run nightly.yml --ref main`
where `main`'s head was never deployed,
such as a commit of documents alone, whose push deploys nothing.
It holds:

- `apt/`, the apt repository, from the `massimo-apt-index.tar.gz` made last,
  in a release's run too, its
  pool downloaded by `pool.tsv` and every package checked by its sum.
  v0.13.0-alpha.2 is the first release that carries one.
  A build that finds none deploys nothing,
  since a deploy replaces the whole site and one without `apt/` would take
  the repository offline (`build.sh` exits 3, and the job ends green).
- `fdroid/repo/`, the F-Droid repository (see "The F-Droid repository"),
  from the `massimo-fdroid-index.tar.gz`
  of the numbered release whose index was made last, its APKs downloaded by `apks.tsv`
  and every one checked by the sum of the signed index, the jars verified and held to
  the certificate, and `fdroid/`, its page, with the fingerprint of
  `app/android/signing/fdroid-cert.pem` computed at the build, and
  `fdroid/repo/index.html`, the page at the repository's address.
  While no release carries an index the site has none of them (the build is not an error);
  once one does, a build that cannot get it, or finds that it does not check out,
  deploys nothing: `build.sh` ends in exit 1, and the apt repository and the docs are not
  deployed either.
  A failed F-Droid job is another case: the site then takes the newest index.
  The code of the repository reached `main` with the upward merge of `maint/0.18`
  (AP MobileApp v2.0, Block 23), before the next 0.18 tag,
  so a site built from `main` has `/fdroid/repo/` too, from the newest index,
  once a release carries one.
- `fdroid/rolling/repo/`, the rolling F-Droid repository
  (see "The rolling F-Droid repository"), where there is one:
  the `massimo-fdroid-rolling-index.tar.gz` of `release/nightly` or `release/devel`,
  whichever was made last, with its APKs in it,
  checked as the numbered one is under the rolling profile,
  with the page at its address, `fdroid/rolling/repo/index.html`,
  and its part of the page `/fdroid/`.
  A fault of it, or no index yet, leaves it out with a warning and deploys the rest;
  it needs the numbered repository on the site.
  Runs of the site are not serialised across refs: a nightly run that listed the
  releases just before a release attached its index can deploy after that release's
  site, and the older index is then on the site until the next deploy, which fixes it.
- At the root, `index.html`,
  the landing page of the most stable channel (below), and the pages of `site/`:
  `privacy.html`, the privacy policy of the project and its apps,
  which the app stores' listings link, and `site.css`,
  the stylesheet of every page.
- Under `docs/<channel>/`, the documentation of each channel,
  built from its newest build, `release/<channel>` (a branch for `alpha`,
  `beta` and `stable`, a tag for `devel` and `nightly`),
  and under `docs/main/` from `main`.
  The documents are those `docs/fragments/_documents.md` lists,
  the list in README.md's "Documentation" too;
  each is converted by the guidelines' `md_html.py`,
  with the heading ids GitHub gives, links between the documents to their pages,
  and every other link to GitHub at that commit,
  or to the guidelines at its pin,
  by `packaging/site/site.py` into `doc.html.in`.
  Each channel's `docs/<channel>/index.html` is its landing page:
  the home of that build's own `site/index.html`, with the install routes as
  that build has them and the suites filled in, then its list of documents;
  so the install routes on the page are those of the release a reader of
  that channel installs, not `main`'s.
  The root is a copy of the most stable channel's landing page,
  its links pointing into `docs/<channel>/`.
  `docs/channels.json` names the channels built,
  a selector on every page (`docs.js`) changes to the same page of another,
  and `docs/` sends a reader to the most stable one.
  A build without the list (every build before 2026-11-10) gets no docs:
  its `docs/` still held the working documents.

The build fails on a document under `docs/` missing from the list (for `main`),
unless `site.py` names it as left unlisted on purpose
(the test plans and their reports),
on a link to a file the commit does not have,
and on a link to a page or a heading that is not there.
CI's `Site` job builds the pages and the docs of every pull request that way,
and `make site` those of the checkout into `dist/site`;
the links are root-relative, so read it served,
`python3 -m http.server -d dist/site`.

## The app's host

`https://app.massimo.metaworx.ch` is the host of the links meant for the
Android app, one page for each action, apart from the project's site,
which takes no data from a link.
The link that adds a server is `…/add#…` (docs/api-v1.md, "The link"):
the data is in the fragment, which a browser does not send to the host.
The app declares the host with `autoVerify`,
and Android opens its links in the app once the host serves
`/.well-known/assetlinks.json` with the certificate the installed app is
signed with.

The host is a GitHub Pages site of its own, as one repository's site has one
custom domain: the repository `metaworx/massimo-app-host`,
and a DNS record `app.massimo`, a CNAME to `metaworx.github.io`.
Its pages and their tests are in this repository, `packaging/app-host/`
(AP ServerTrust, Block 10, D24-A, D43-C):

| File | Is |
|---|---|
| `index.html` | the home, `/`: what the app is and where to get it (below) |
| `add.html`, `add.js`, `app-host.css` | the page `/add` (below) |
| `privacy.html` | the host's own privacy note, English and German, with no script |
| `CNAME` | the custom domain, as the app's manifest declares it |
| `.nojekyll` | empty, so that no Jekyll build skips the folder `.well-known` |
| `build.sh` | makes the pages, and `/.well-known/assetlinks.json`, into a folder |
| `fingerprints.txt` | the fingerprints `build.sh` cannot read from a certificate |

**The home `/`** says what the Android app is, a thin native shell that keeps
several servers, signs in with biometrics and brings push notifications,
and where to get it, in English and German.
It runs no script, loads nothing from another host and sends no referrer.
Google Play, F-Droid and the project's own F-Droid repository are listed as
planned, each without a link, so that no address of a listing that does not exist is
written down; the APK on the project's releases page is the way until then.
A source's link comes in the change that goes with its release,
and `/add` points to the home for the install.

**The page `/add`** is static: one script of its own, `add.js`,
no resource from another host, no referrer sent, and kept out of search
engines.
A content security policy in the page lets it request its own script and style
and nothing else, a `fetch` included.
The script reads the fragment in the page and sends it nowhere:
it shows the server's name and addresses as text, never as markup,
a link of a newer form or with no data as a message,
and a button on Android that opens the app by an `intent:` link naming the
release's package, `ch.metaworx.massimo`, and the scheme `massimo:`,
with the data shown as its query, so that no other app takes it.
Only the keys the page knows go into it (`v`, `n`, `ca`, `a`, `name`,
and an invitation's `invite` and `user`),
never an unknown one or a later `otp`,
and a character outside the data's own alphabet is escaped there,
so that nothing of a link can add a setting to the intent.
The page drops the addresses and marks the app drops too:
the phone's own addresses, a port that is none, and more than two combining
marks on a character.
The link's text is shown beside the button, to paste into the app's Add form
where the button does nothing.
The nightly app has another package: it is in `assetlinks.json`,
so that a link can be tried before a release,
and the button, which names the release's package, does not reach it.
The page points to the home for how to install the app.
An invitation's link (docs/app.md, "An invitation's link") holds a login name
besides, and a one-time code for a guest who has none yet:
the page names who is invited, shows a malformed value nowhere,
gives the code to the app in the `intent:` alone, never in a bare `massimo:`
address, with all the data in that address's fragment in place of its query,
which Android writes into the system's log,
and has **Open in the browser**, naming the host it goes to,
to the link's first public address with the invitation's fragment,
or, with addresses of the home network alone, to the first of them,
saying that the server is reached there only
and that the browser will warn about its certificate.

**`assetlinks.json`** names each package with the certificates it is signed with:

| Package | Signed with | Fingerprint from |
|---|---|---|
| `ch.metaworx.massimo` | the app key | `app/android/signing/app-cert.pem` |
| `ch.metaworx.massimo` | Google Play's app signing key | `play` in `fingerprints.txt` or `--fingerprint play=…` |
| `ch.metaworx.massimo` | F-Droid's key, where it signs with its own | `fdroid`, likewise; left out where not given |
| `ch.metaworx.massimo.nightly` | the rolling key | `app/android/signing/rolling-cert.pem` |

The upload key is not in it: no phone sees it.
`build.sh` reads the fingerprints of the two certificates with `openssl`,
and takes the others as a fingerprint typed in, never made up:
it fails, and writes nothing,
where a certificate is missing, the Play fingerprint is not given,
or a value is no SHA-256 (an empty one, a word, a marker such as `<sha256>`,
a run of one byte or of a short pattern),
or the Play or F-Droid value is the upload key's
where `upload-cert.pem` is there.
`--without play` publishes without Play's key, as a choice made out loud.
Play's fingerprint is public (Android reads it from the file),
and the owner takes it from the Play Console, "App signing".

**Publishing** is the host repository's own workflow,
`.github/workflows/publish.yml` of `metaworx/massimo-app-host`,
run by hand (`workflow_dispatch`).
It tests its own checks, checks out this repository's public `main`
(`packaging/app-host/` and `app/android/signing/` only),
runs `packaging/app-host/build.sh --out site`,
checks the folder before anything is published
(exactly the files the host serves, the `CNAME`,
and an `assetlinks.json` that parses and names the two packages),
uploads it with `include-hidden-files`, deploys it to Pages,
and checks the published site:
the pages and `assetlinks.json` answer 200 with their content type,
without a redirect, and with the bytes deployed.
Its inputs are `play_fingerprint`, Play's certificate where `fingerprints.txt`
does not hold it, `without_play`, which passes `build.sh --without play` as a
choice made out loud (the run then warns that the app from Play does not open
the host's links), and `check_published`, which a run before the DNS record is
there turns off.
The run's summary names the commit of `main` it published and shows the
finished `assetlinks.json`.
No secret is anywhere, and a push publishes nothing by itself.
The workflow lives in the other repository, so that anything that can run a
workflow on `main` here cannot name another app;
that repository's README has the owner's steps, and no check of this
repository reads the workflow.

**Tests:**
`go test ./packaging/app-host`.
`apphost_test.go` builds the folder with certificates made for the test,
and with this repository's own, and fails on a placeholder that would be
published or a missing Play fingerprint that is not refused,
on a page that loads or does anything it should not,
and on a host, a package or a scheme that is not the app's.
`add_test.js` runs the page's script in a fake page with node's own runner
(the Go test skips where there is no `node`):
a link's fields are shown as text, markup in them is not run,
and every way to a request, a storage or a navigation is a trap.
The intent link's form was tried by hand on an emulator (Android 14, x86_64,
`am start -c android.intent.category.BROWSABLE 'intent://add?…#Intent;scheme=massimo;package=…;end'`)
with a debug build of the release package and of the nightly one:
the release package's activity opened with the link's data, cold and running,
and asked "Add this server?" with the name and addresses, a name holding
`#Intent;package=…;end` shown as that text; with only the nightly installed,
the same link of the release package found no activity.
That was a hand-made link, not the page's own output, in no browser,
and `include-hidden-files` was not tried (it runs on GitHub's side).
The page's button on a phone, the statement list tester and `pm get-app-links`
are not tested by any of it: they are the owner's checks, below.

**What is published** (looked at on 2026-12-25):
the host answers `/add` and `/.well-known/assetlinks.json`
with `200` and no redirect, over `https://`.
Its `assetlinks.json` names the app key's and the rolling key's certificates,
not Google Play's.

**What is not done, and is the owner's:**

- the SHA-256 fingerprint of Google Play's app signing key,
  as a `play` line of `fingerprints.txt`:
  until it is there, the publishing build refuses without `--without play`;
- whether F-Droid signs with a key of its own (an `fdroid` line);
- the checks on a phone with the app:
  Google's Digital Asset Links statement list tester,
  `adb shell pm get-app-links ch.metaworx.massimo`,
  and the button and a scanned code tried there.

Where a phone has not verified the host,
as with an install from Google Play so far,
the `https://` link does not open the app by itself,
and a link is pasted into the app's Add form.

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
sudo -u _massimo massimo status -sn <serial>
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
massimo status -addr <proxy address>
```

and the web UI is at `https://<box>:8099/`;
the browser warns about the certificate once until the CA is installed.

## The store

`serve` keeps the Cubes, the Cubes discovery found, its settings and its
node identity in `massimo.db` in the data directory, which every
installer passes with `-data`:

| Where | Data directory | Who |
|---|---|---|
| Linux service | `/var/lib/massimo` (`StateDirectory=massimo`, `StateDirectoryMode=0750`) | user `_massimo` |
| macOS LaunchDaemon | `/var/lib/massimo` | user `_massimo` |
| Windows service | `C:\ProgramData\Massimo` (SYSTEM and Administrators only) | LocalSystem |
| A command as `_massimo` (Linux, macOS) | `/var/lib/massimo`, unless `-env`, `-data` or `MASSIMO_DATA` | user `_massimo` |
| Terminal run | the current directory, or `-data <dir>` / `MASSIMO_DATA` | you |

Next to `massimo.db` (mode 0600) live `massimo.db-wal` and `massimo.db-shm`
while the server runs, `identity.key` (0600), the box's one key file
(the server's OPAQUE keys; the box's CA key and signing key follow from it),
without which no password of `auth_version` 2 signs in
and no secret sealed in the store opens,
and `opaque.key`, its copy for a rollback;
the server's backups hold it, but for the one taken before a restore that
changes the key, only if the server runs with `-key-in-backups`
(`sudo massimo install -key-in-backups` sets `MASSIMO_KEY_IN_BACKUPS=on`
in the settings file, `-no-key-in-backups` takes it out),
and an install without it prints a warning that says so:
keep a copy of `identity.key` elsewhere then;
a copy of the database belongs with all of them,
or is made with `massimo store backup <file>`,
which is consistent while the server runs.
`sudo -u _massimo massimo store info` shows the schema version,
the node and the row counts; `massimo config` shows, per Cube,
which values the store has and which line of `/etc/massimo/env` differs.
The Cubes' events, the log the web UI shows, are in `massimo.db` too,
for the days `log.keep_days` says (30 by default, `GET`/`PUT /api/v1/settings`):
a state event takes about 0.65 KB with its indexes (measured),
so a house of thirty devices that sends 3000 events a day adds about 2 MB a day,
60 MB over the 30 days.
The Cubes' backups are there as well, about 11 KB each for thirty devices,
taken only after a change and kept as the `backups.*` settings say (docs/api-v1.md,
"Backups"), a few megabytes at most.
The file stops growing at that size, since the server reuses the pages the daily
prune frees and never runs `VACUUM`;
`massimo store backup` writes a compact copy.

**The first start after the update to a release with the store** needs nothing done.
The server creates `massimo.db`, migrates it to schema version 1,
and adds every Cube of `/etc/massimo/env` to it,
one log line each (`store created`, `schema migrated`,
`cube added from the settings file`);
the Cubes connect and the proxies listen as before, from the same values.
`/etc/massimo/env` keeps its lines.
From then on the store wins for a Cube it knows: its `_ADDRESS`, `_NAME`,
`_PROXY`,
`_PROXY_SERIAL` and `_IGNORE` lines only add a Cube the store does not know yet,
and a line that differs from the store is logged at every start.
Keys, IVs, the token, the listen address,
the log and the update variables stay in the file.
A known Cube is changed in the web UI under System settings → Cubes (or with
`PUT /api/v1/cubes/<SN>`), which applies at once, without a restart;
where a line of the file differs,
the Cube's panel says so and offers "Take the file's value".

A Windows service installed before this release runs without `-data` until
`install` is run again with the new binary;
such a service uses `C:\ProgramData\Massimo` anyway,
since its working directory is `System32`.
The systemd unit's working directory has always been `/var/lib/massimo`,
so an old unit with a new binary puts the file in the same place.

**Rollback** (`massimo update -rollback`, or the helper after a failed
health check) is safe: the previous binary knows no store, reads
`/etc/massimo/env` as it always did and leaves `massimo.db` alone.
Changes made in the store meanwhile are not in the file,
so the old binary serves the file's values.
Updating again opens the database as it was left and logs the lines of the file
that differ.
An older binary refuses a file only when a later migration changed a meaning
(raised its `min_reader`, docs/store.md, "Migrations");
it then names the copy `massimo.db.before-<version>` made before it.
So the rollback looks at the store too:
where the binary put back refuses it (its `store info`),
the rollback stops the service and runs the binary it set aside (`massimo.failed`,
after `-rollback` `massimo.prev`) as
`store downgrade -to <the old binary's schema version>`,
which undoes the newer migrations by their down parts;
where that binary is gone or fails after a failed health check,
the binary put back does it by the down parts the store keeps.
Both run as `_massimo`, the owner of `massimo.db`:
the helper, root, opens no store itself.
The result is in the update's status and output,
and the file as it was stays as `massimo.db.before-downgrade-<version>`.
Massimo removes neither copy;
delete one by hand once you will not need it
(docs/store.md, "Migrations", says what each gives back).
A binary up to v0.16 has no such rollback:
after the update from it to one that raised `min_reader`, a failed health check
leaves the service down, and the newer binary takes the store back by hand,
`N` being the version that `massimo store info` names in its refusal
("this one is for version N"):

```bash
sudo systemctl stop massimo.service
sudo -u _massimo massimo store info
sudo -u _massimo /usr/local/bin/massimo.failed store downgrade -to <N>
sudo systemctl start massimo.service
```

`install -remove` keeps the data directory, `-purge` removes it
with the store, the key file and the server's local backups in it;
a local backup target in another directory is left alone.

## Moving to another network

- Cubes ship with DHCP on (factory fallback 192.168.0.222/16),
  so a Cube gets an address from the new router.
  Reserve it there, because a configured address is fixed.
  A Cube configured by serial only follows its discovery answers by itself;
  for one with an address,
  change it under System settings → Cubes in the web UI,
  or empty it there so that the Cube follows its discovery answers.
- The fixed proxy addresses added with `nmcli` stay on the interface when the box moves.
  On the new network they must be free and outside the router's DHCP range:
  remove them with `-ipv4.addresses` and add new ones as above.
  The address from DHCP itself follows the new router.
- A Cube that was moved may still answer ping but not TCP 62910 or UDP
  23272 until it is power-cycled.
- A Cube that already has a client (for example this server) accepts no second
  one and drops the connection attempt silently,
  so a test connection from elsewhere times out instead of being refused.
  Test through the proxy instead: `massimo status -addr <proxy address>`.

## Updating

Development happens on `main`; `make release <flavour>` tags it,
CI tests the tag while `.github/workflows/build.yml` builds it,
and `.github/workflows/release.yml` signs and publishes the release,
then fast-forwards the release branch `release/<flavour>` to it.
A security release of an older line, where a newer version is out,
is published as the others are, but leaves the newer release what it has
(`packaging/newer-release.sh`): the release branch of its flavour and
that flavour's Homebrew formula.
Its F-Droid and apt repositories are made, and the site is deployed
(see "A release of an older line").
Each release has a **flavour**, from the least stable to the most:
`devel`, every commit of `main` whose tests passed;
`nightly`, once a day the newest of those;
`alpha`, the `vX.Y.Z-alpha.N` releases;
later `beta` (`-beta.N`) and `stable` (a plain `vX.Y.Z`).
`devel` and `nightly` are one GitHub release each,
`release/devel` and `release/nightly`, replaced in place by the next build;
the others are a release per tag.
A box follows an **update channel**, one of those names,
and takes the newest release of its channel's flavour or a more stable one:
a box on `alpha` takes a beta, rc or stable release too,
one on `devel` everything.
The channel is `MASSIMO_UPDATE_CHANNEL` where set,
else the setting `update.channel` (`PUT /api/v1/settings`,
`{"update.channel": "devel"}`,
or ☰ → Maintenance → Software update, **Update channel**),
else the flavour of the running binary;
`massimo update -channel <name>` uses another for one run,
and `massimo update -check` shows the channel and where it came from.
Before the web UI's Update installs a release of another flavour,
the server stores its channel as `update.channel` where nothing names one,
so that a box on `beta` stays on `beta` after a stable release;
`massimo update` by hand cannot write the server's store, and says so instead.
A build of anything but a release tag is of the flavour `devel`.
A release is installed only when it is newer than the running version,
so switching the channel never goes back in version,
and a box on a build of the line `main` builds before it has a tag
(`0.19.0-0.dev-4242-g1a2b3c4`) is not offered the alphas of the lines before it;
`-version <tag>` installs a given release (`release/devel` the devel build),
older ones too.
A check fetches the signed manifests of the releases its channel takes alone,
known by the tag's label (`-alpha.N` is `alpha`, a plain tag `stable`)
or the rolling build's tag;
neither is signed, the manifest decides.
v0.1.0-alpha.10 and .11 were made before the branch was renamed
and are signed for `phase-0` under alpha's label,
so a check on `phase-0` finds no release;
on those, set `MASSIMO_UPDATE_CHANNEL=alpha`.

By hand, as root:

```bash
sudo massimo update -check
sudo massimo update -restart massimo.service -health http://127.0.0.1:8099/healthz
```

It downloads the release's manifest and checks its signature against the public
key compiled into the running massimo,
downloads the binary for this machine (`massimo-linux-armv6` on a Pi 1),
for as long as the line needs but given up after a minute without data,
and checks its SHA-256 against the manifest,
runs `<new binary> version` to make sure it starts here,
has the running server take a backup of itself,
asked with the key, the address and the TLS of `/etc/massimo/env`
(root writes no store of the service's user,
so where a key is set and the service is stopped it stops here;
without a key for the server's backups it goes on, `-no-backup` skips it;
docs/store.md, "Before an update"),
keeps the old binary as `/usr/local/bin/massimo.prev` and renames the new one into place.
With `-restart` it restarts the unit,
with `-health` it waits until `/healthz` reports the new version and otherwise
puts the old binary back (the failed one stays as `massimo.failed` until the
next update succeeds).
Where the service has TLS the URL is `https://…`;
the helper does not verify the certificate of a loopback address,
nor of an address one of the box's interfaces has when the check starts;
any other host is verified.

Back to the previous binary (once more goes forward again):

```bash
sudo massimo update -rollback -restart massimo.service
```

The release list comes from GitHub's API,
which allows 60 requests an hour per address without a token.
Behind an address many share (a CI runner,
a large NAT) the check can then fail with `403 Forbidden`;
`MASSIMO_GITHUB_TOKEN`, a GitHub token without any rights,
lifts the limit (in the settings for the server's check,
in the environment for `massimo update`).
With it the release's files, its manifest, signature and binary,
come through the API too rather than from github.com's download pages,
which on 2026-11-08 held requests without a token until the check gave up.
It is sent to the API only, and changes nothing about what is installed:
that is still decided by the signature.

### From the web UI

The service runs as `_massimo` and cannot write `/usr/local/bin`,
so the web UI only asks:
`POST /api/v1/update` writes `/var/lib/massimo/update-request`,
and the path unit starts the helper as root,
which does exactly the update above.
The request carries nothing but the channel name,
the helper reads nothing else the `_massimo` user can write (in particular
not `/etc/massimo/env`),
and the release must verify against the compiled-in key,
so a compromised server can at most install the newest signed release
of any channel: the helper follows the channel the request names,
`devel` and `nightly` included.
Starting updates from the API needs a user created, or `MASSIMO_API_TOKEN` set.

```bash
sudo install -m 0644 massimo-update.path massimo-update.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now massimo-update.path
```

`massimo.service` passes `-update-request /var/lib/massimo/update-request` to `serve`,
which enables the button under ☰ → Maintenance → Software update.
The helper's log is in `journalctl -u massimo-update`,
its last result in `/var/lib/massimo-update/status.json` and in the UI.
On macOS the same request starts the LaunchDaemon `ch.metaworx.massimo-update`
instead (see "macOS");
on Windows the server starts the helper itself (see "Windows");
the Debian package's own helper runs apt (see "Debian package").

The release key: the workflow signs with `MASSIMO_RELEASE_KEY`,
a secret of the repository's `signing` environment that only version tags can use,
and where each run waits for the owner's approval;
its public half is `internal/update/release-key.pem`.
The rolling key signs the `devel` and `nightly` builds:
`MASSIMO_ROLLING_KEY`, a secret of the `signing-rolling` environment,
which only `main` can use;
its public half is `internal/update/rolling-key.pem`,
and a binary accepts it for those two flavours alone,
so that a box that follows `alpha` or above takes nothing signed with it,
unless it is switched to `devel` or `nightly`,
which a request to the update helper can do ("From the web UI").
`RELEASE_BRANCH_DEPLOY_KEY`, in `signing` too,
is the private half of a deploy key with write access,
with which the release fast-forwards `release/<flavour>`;
`ROLLING_TAG_DEPLOY_KEY`, in `signing-rolling`, that of another,
with which the rolling builds move `release/devel` and `release/nightly`.
`HOMEBREW_TAP_DEPLOY_KEY` and the apt key are in `signing` as well (see "Homebrew"),
and one approval lets every job holding one of them run.
The repository's rulesets keep the version tags from being moved or deleted
and let the `release/*` branches only fast-forward (GUIDELINES/project/CI.md,
section 6).
A new key needs a release built with the new public key before releases signed
with it are accepted.

## Rebooting from the web UI

The owner can reboot the computer from ☰ → Maintenance
(`POST /api/v1/reboot`, for the capability `reboot`, which only `owner` has),
60 seconds after asking or after the delay given there, 0 to 3600,
and take the reboot back meanwhile.
Two things make it so, and both are the owner's:
`MASSIMO_REBOOT=on` in the settings file (or `serve -allow-reboot`),
which `serve` applies at once (`true`, `yes`, `1` and `enabled` too,
in any case),
and on Linux and macOS a root helper that only root installs:

```bash
sudo massimo install -reboot-helper
```

| Where `serve` runs | Who reboots | Needs |
|---|---|---|
| Linux, systemd's service (`massimo install`, the Debian package, Raspberry Pi OS) | `massimo-reboot.path`, which starts `massimo-reboot.service` as root | `install -reboot-helper` and the switch |
| macOS, `massimo install`'s LaunchDaemon | the LaunchDaemon `ch.metaworx.massimo-reboot`, as root | `install -reboot-helper` and the switch |
| the Windows service | the service itself (LocalSystem), `shutdown.exe /r` | the switch |
| Homebrew's service, a terminal, Docker, Linux without systemd | nobody | – |

Where something is missing the page says what, as `GET /api/v1/reboot` does.

**Why a helper, and no sudo.**
`massimo.service` runs with `NoNewPrivileges=yes`,
so `sudo` cannot raise privileges from it whatever sudoers says,
and the sandbox stays as it is.
As for updates, the server only asks:
once the delay is over it writes `/var/lib/massimo/reboot-request`,
the path unit (on macOS launchd's `WatchPaths`) starts the helper,
and the helper removes the request and reboots (`systemctl reboot`,
on macOS `shutdown -r now`).
It reads nothing, not even the request,
so a compromised server can at most reboot the box,
and only where the owner switched that on and root installed the helper.
The request goes before the reboot, so a reboot never starts the next one;
`serve` removes a request the helper has not taken within 30 seconds,
and one it finds at its start.
`serve` knows the helper is there by the link that enabling the path unit makes,
`/etc/systemd/system/paths.target.wants/massimo-reboot.path`,
and on macOS by `/Library/LaunchDaemons/ch.metaworx.massimo-reboot.plist`;
both are root's.
Windows needs no helper: the service runs as LocalSystem,
which may shut the computer down,
and only SYSTEM and the Administrators write its settings file.

**By hand**, as for the update helper:

```bash
sudo install -m 0644 massimo-reboot.path massimo-reboot.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now massimo-reboot.path
```

The Debian package ships both units in `/usr/lib/systemd/system/`, disabled;
`sudo massimo install -reboot-helper` enables the path unit
(`sudo systemctl enable --now massimo-reboot.path` does the same),
and an upgrade keeps it enabled.
`-no-reboot-helper` disables it again, and on a hand install removes the units;
installing again without either flag keeps what is there.
The helper's log is `journalctl -u massimo-reboot`,
on macOS `/var/log/massimo-reboot.log`.

The system stops the service as at every shutdown,
so the store is closed as at every stop;
the thermostats keep their programmes meanwhile,
and the Cube is connected again once the box is back.
A box that does not come back (a failing SD card, a kernel update half done)
needs someone at it: there is no rollback for a reboot.

## Windows

From a command prompt opened with "Run as administrator", in the folder
holding `massimo-windows-amd64.exe` from a release:

```bat
massimo-windows-amd64.exe install -dry-run
massimo-windows-amd64.exe install
```

With your own settings (a `.env` as described in docs/admin/configuration.md),
add `-settings .env` to both lines.

It installs the binary as `C:\Program Files\Massimo\massimo.exe`,
the settings as `C:\ProgramData\Massimo\env` (the commented template,
or a copy of `-settings <.env>`) with the log `serve.log` next to them,
in a folder only SYSTEM and the Administrators can read,
since the settings hold the Cube keys.
It creates the service `massimo` (Massimo in the Services console):
automatic start, running as LocalSystem, restarted after 10 s on failure,
running `massimo -env C:\ProgramData\Massimo\env serve -listen :8099 -log …`;
and a firewall rule for the program on private and domain networks (not public ones),
which covers the API, the Cube proxy, discovery and the mDNS announcement.
`-listen <addr>` changes the address, and installing again keeps it.
It starts the service by the rule of "Install with `massimo install`":
a box that never ran on the template's settings is left for its owner,
who creates the owner first from an administrator PowerShell,
`& "C:\Program Files\Massimo\massimo.exe" -data "C:\ProgramData\Massimo" user add <name> -role owner`,
or after `sc.exe start massimo` in the web UI.
`-tls-cert <pem> -tls-key <pem>` copies the files into `C:\ProgramData\Massimo\`
and sets `MASSIMO_TLS`,
`MASSIMO_TLS_CERT` and `MASSIMO_TLS_KEY` in the settings, as on Linux;
the helper's `-health` URL follows (`https://`).
A restart from the API starts `massimo restart -service massimo` detached,
which stops and starts the service through the service manager;
`massimo restart` from an administrator prompt does the same.
`sc.exe start massimo`, `sc.exe stop massimo` and `sc.exe query massimo` control it;
`install -remove` deletes the service, the rule and the program folder,
`-purge` also the whole data folder `C:\ProgramData\Massimo`:
the settings, the store, the key file, the logs
and the server's local backups in it.
A local backup target in another directory is left alone.

Updates from an administrator prompt:

```bat
"C:\Program Files\Massimo\massimo.exe" update -restart massimo -health http://127.0.0.1:8099/healthz
```

Windows lets a running `.exe` be renamed but not replaced,
so the update renames `massimo.exe` to `massimo.exe.prev` and puts the new one
in its place, then restarts the service through the service manager;
`-rollback` works as on Linux.
With `-health`, a release that cannot run as a service is given up after about
35 s (the service manager's 30 s for a process to answer it, error 1053);
one that runs but never reports the new version on `/healthz` after `-health-timeout`,
two minutes.

The web UI starts updates too (☰ → Maintenance → Software update,
or `POST /api/v1/update` with the API token).
Nothing on Windows watches a file, and the service already runs as LocalSystem,
so the server starts the helper itself:
it writes the channel into `C:\ProgramData\Massimo\update-request` and runs the
installed
`massimo.exe update -request … -status C:\ProgramData\Massimo\update-status.json -restart massimo -health http://127.0.0.1:8099/healthz` as a detached process, which outlives the service it stops and does exactly the update above (the `-health` URL follows the service's `-listen`).
The helper gets the server's environment without the settings (no Cube keys,
no API token; only `MASSIMO_GITHUB_TOKEN`),
and writes its output to `C:\ProgramData\Massimo\update.log`,
which is not rotated; its last result is in `update-status.json` and in the UI,
the server's `update requested` and `update helper started pid=…` lines in `serve.log`,
and the stop and start in `service.log` and the System event log.
The three files are in the data folder only SYSTEM and the Administrators can write,
and `-purge` removes them with it.
`install` passes `-update-request` and `-update-status` to `serve`;
`install -no-update-helper` leaves them out, which hides the button.
Should the helper die between stopping and starting the service,
the service stays stopped: `sc.exe start massimo` brings it back.

## macOS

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
  the service starts by the rule of "Install with `massimo install`",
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
  so the web UI can start updates as on Linux (see "From the web UI").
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

Control it with `launchctl` (all with `sudo`):

```sh
launchctl print system/ch.metaworx.massimo                             # state, PID, last exit
launchctl kickstart -k system/ch.metaworx.massimo                      # restart
launchctl bootout system/ch.metaworx.massimo                           # stop until the next boot
launchctl bootstrap system /Library/LaunchDaemons/ch.metaworx.massimo.plist   # start again
```

Running `install` again replaces the binary and the property lists and restarts
the server.
`install -remove` unloads both LaunchDaemons and removes them and the binary;
`-purge` also the settings, the logs, the user
and the state directory with the store, the key file
and the server's local backups in it;
a local backup target in another directory is left alone.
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

```sh
brew install metaworx/massimo/massimo-alpha
brew services start massimo-alpha
```

The rolling channels have a tap of their own, `metaworx/massimo-rolling`,
with `massimo-devel` and `massimo-nightly`
(`brew install metaworx/massimo-rolling/massimo-devel`):
each rolling build's run renders its formula from the build's commit,
versioned as `packaging/version.sh` names it, `git describe`'s name
off the nearest tag of the branch's own line (`0.14.0-alpha.1-94-g38cfa28`),
which brew sorts after the tag it follows,
or, for the line `main` builds before it has a tag,
the line's own (`0.19.0-0.dev-4242-g1a2b3c4`; `render.sh` takes both),
or from the newest numbered release where that is newer,
and pushes it with a deploy key that only `main`'s runs reach
(`HOMEBREW_ROLLING_TAP_DEPLOY_KEY`, the `signing-rolling` environment),
so that the numbered tap's key stays out of their reach.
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
Nothing needs to go into the settings file for a start:
brew never starts the service by itself,
and until it has an owner every device on the local network may use it,
so create the owner in the web UI at once,
or before the start with
`massimo -data $(brew --prefix)/var/massimo user add <name> -role owner`;
the Cubes are added there too.
`brew upgrade` does not restart a running service;
`brew services restart massimo-alpha` does.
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
`brew uninstall massimo-alpha` removes it;
the settings under `etc/massimo` stay, as brew keeps them.

The formula is rendered from `homebrew/massimo.rb.in` by `homebrew/render.sh`
for each release,
conflicting with the tap's other formulae (all install `bin/massimo`),
and pushed to the tap with a deploy key by `.github/workflows/publish.yml`,
which the release workflow calls once the release is published;
CI's macOS job renders it for a tarball of the checkout,
builds and tests it, checks the marker,
and upgrades it to a second rendering through the update helper's command.
Until the owner has made the tap and the key, the workflow skips the push.

The owner's steps, once:

- Create the repository `metaworx/homebrew-massimo`;
  the workflow writes `Formula/<name>.rb`.
- Make a deploy key, `ssh-keygen -t ed25519 -f tap-deploy-key -N ''`:
  the public half as a deploy key of the tap with write access,
  the private half as the secret `HOMEBREW_TAP_DEPLOY_KEY` of this repository's
  `signing` environment (GUIDELINES/project/CI.md, section 5),
  `gh secret set HOMEBREW_TAP_DEPLOY_KEY --env signing < tap-deploy-key`.
  A repository secret of that name, where it was kept until 2026-11-11,
  is deleted once the environment holds it:
  any run on any branch can read a repository secret.
- For the newest release, published before the tap existed:
  `gh workflow run publish.yml --ref <tag> -f tag=<tag>`,
  approved as a release is;
  every later release pushes its formula itself.

## Resource use

Measured on a Raspberry Pi 1 Model B (BCM2835, 700 MHz,
512 MB of which 426 MB are left to Linux) with Raspberry Pi OS Lite 32-bit (trixie),
serving two Cubes with about 30 devices, the API,
the web UI and two proxy listeners:

- `massimo` resident memory: 7 MB after start,
  9 MB after five minutes (`VmRSS` in `/proc/<pid>/status`;
  the Pi kernel has memory accounting off,
  so `systemctl status` shows no memory line).
- CPU: under 1 % on average, about 1 s of CPU time for the first five minutes;
  both Cubes connected within a second of starting.
- The whole system uses about 110 MB (`free -m`), leaving over 300 MB available;
  the root filesystem needs 2.1 GB.
- The web UI's page loads in about 0.25 s over the 100 Mbit Ethernet.
- Wrong passwords, ten in a row (measured on 2026-12-12): each check hashes
  19 MiB for a few seconds, one at a time on this board,
  and the server collects the garbage after every hash, about 50 ms,
  so `massimo` peaks at 66 MB (`VmHWM`) where it reached 175 to 214 MB
  while the 32-bit collector kept the dead states;
  `docs/store.md`, "The lockout", says why.

## Learnings

From the install days on the Pi and the Mac,
kept here because they cost time to learn.

- Pi 1: Ethernet only, no networking over USB;
  the current Pi OS 32-bit still supports it and uses cloud-init user-data;
  about 9 MB RSS; memory cgroup accounting is off,
  so `systemctl status` shows no memory line;
  the first boot takes about 10 minutes.
- macOS: a signed binary overwritten in place gets SIGKILL,
  which is why `install` and `update` rename into place. launchd tests without
  root work in the `gui/<uid>` domain only while that user is logged in at the console;
  `user/<uid>` fails over SSH with "Bootstrap failed: 5";
  SIP blocks `launchctl setenv` in the system domain,
  so a root helper gets its environment only through its plist.
- GitHub's API allows 60 requests an hour per address without a token,
  which is what `MASSIMO_GITHUB_TOKEN` is for.
- For a sudoers line with a command list,
  check with `sudo -n <allowed command>`, not `sudo -n true`.
- A Cube's proxy address must be an address of the host.
  One the host takes on after `serve` starts,
  a second address added by hand or brought up late by the network manager,
  is picked up within 30 s,
  since a listener that cannot listen is tried again (docs/proxy.md);
  until then the Cube's panel and System Info say why it does not listen.
  Before that (seen on a Pi on 2026-11-13) it stayed down until `serve` restarted.
