# Updating

How a box takes a new release, by hand and from the web UI,
rebooting it from there,
and what the server's store does across an update.
The Debian package and Homebrew update their own way:
[Debian package](../install/debian.md), [Homebrew](../install/macos.md#homebrew).

Each release has a **flavour**, from the least stable to the most:
`devel`, every commit of `main` whose tests passed;
`nightly`, once a day the newest of those;
`alpha`, the `vX.Y.Z-alpha.N` releases;
later `beta` (`-beta.N`), `rc` (`-rc.N`) and `stable` (a plain `vX.Y.Z`).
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
This page says `massimo update`, the name that stays for good,
since a box before 0.22, or one rolled back that far, knows no `service update`.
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

## From the web UI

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

By hand, with the two files from `packaging/systemd/` of a checkout:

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
instead (see [macOS](../install/macos.md#the-service-in-detail));
on Windows the server starts the helper itself
(see [Windows](../install/windows.md#the-windows-service-in-detail));
the Debian package's own helper runs apt
(see [Debian package](../install/debian.md#debian-package)).

## Rebooting from the web UI

The owner can reboot the computer from ☰ → Maintenance
(`POST /api/v1/reboot`, for the capability `reboot`, which only `owner` has),
60 seconds after asking or after the delay given there, 0 to 3600,
and take the reboot back meanwhile.
Two things make it so, and both are the owner's:
`MASSIMO_REBOOT=on` in the settings file (or `server run -allow-reboot`),
which `serve` applies at once (`true`, `yes`, `1` and `enabled` too,
in any case),
and on Linux and macOS a root helper that only root installs:

```bash
sudo massimo service install -reboot-helper
```

| Where `serve` runs | Who reboots | Needs |
|---|---|---|
| Linux, systemd's service (`massimo service install`, the Debian package, Raspberry Pi OS) | `massimo-reboot.path`, which starts `massimo-reboot.service` as root | `service install -reboot-helper` and the switch |
| macOS, `massimo service install`'s LaunchDaemon | the LaunchDaemon `ch.metaworx.massimo-reboot`, as root | `service install -reboot-helper` and the switch |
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

**By hand**, as for the update helper,
with the two files from `packaging/systemd/` of a checkout:

```bash
sudo install -m 0644 massimo-reboot.path massimo-reboot.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now massimo-reboot.path
```

The Debian package ships both units in `/usr/lib/systemd/system/`, disabled;
`sudo massimo service install -reboot-helper` enables the path unit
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
(`sudo massimo service install -key-in-backups` sets `MASSIMO_KEY_IN_BACKUPS=on`
in the settings file, `-no-key-in-backups` takes it out),
and an install without it prints a warning that says so:
keep a copy of `identity.key` elsewhere then;
a copy of the database belongs with all of them,
or is made with `massimo server backup <file>`
(`store backup` on a release before 0.22),
which is consistent while the server runs.
`sudo -u _massimo massimo store info` shows the schema version,
the node and the row counts; `massimo server settings` shows, per Cube,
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
`massimo server backup` writes a compact copy.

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

`service remove` keeps the data directory, `-purge` removes it
with the store, the key file and the server's local backups in it;
a local backup target in another directory is left alone.

## See also

- [Versions and releases](../releasing.md)
- [The server's store: `massimo store`](cli.md#the-servers-store-massimo-store)
- [Backups, the key file and a new box](backup.md)
