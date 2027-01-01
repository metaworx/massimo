# Configuration

The settings file and the variables:
how they are read, what each does, and how they stand to the store.

## How the settings file is read

The Cubes are configured in the environment or in `.env` in the current
directory (`KEY=VALUE` lines,
`-env <file>` or `MASSIMO_ENV_FILE` for another file,
`-no-env` for none;
the environment wins over the file).
A name given twice takes its first line, at a start as at a reload,
and `massimo server settings` names its lines;
on Windows a name in two cases is given twice,
as `MASSIMO_X` and `massimo_x` are one variable there.
Names are upper case, but for the serial in a Cube's line:
on Windows the start takes `massimo_listen` as `MASSIMO_LISTEN`,
and so do a reload and `massimo server settings`;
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
`massimo server settings` lists them after the settings,
`serve` says them in its log too, and `service install` among its warnings,
on Linux and macOS those of the settings file it installs,
on Windows those of the one it keeps, unless the command's start read it.
`service install -settings` refuses a path that is not there, with the system's error,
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
What `service install` cannot check stays the start's refusal:
whether the service user may read a file or run the DNS hook;
on Windows, whose service manager picks the service's working directory,
the TLS settings beside a relative path, with a warning;
and the box's state at the start, such as a port already taken,
or the server's own certificate, which only the start makes.
On Linux and macOS the service user, the owner of `/etc/massimo/env`,
reads that file alone and keeps its data in `/var/lib/massimo`,
from any directory, as `sudo sshd` reads sshd's own configuration;
`-env`, `-no-env` or `MASSIMO_ENV_FILE` turns both off.
Keep the file out of git; `massimo server settings` shows what is in effect,
secrets redacted, as is the value of a name it does not know.

## The store and the file

`serve` keeps the Cubes in its own store instead,
`massimo.db` in the data directory (`-data <dir>` before the command name,
or `MASSIMO_DATA`; else the current directory,
so a terminal run puts it next to `.env`, or the service user's;
the installed services pass the state directory,
see [docs/admin/updates.md](updates.md#the-store)).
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
`massimo server settings` prints, per Cube,
which value is the store's and which line of the file differs.
`MASSIMO_API_TOKEN`, `MASSIMO_LISTEN`, `MASSIMO_LOG`, `MASSIMO_LOG_LEVEL`,
`MASSIMO_LOG_FORMAT` and the other `MASSIMO_LOG_…`,
the TLS and update variables and `MASSIMO_CUBE_SN` stay in the file only,
and every command other than `serve` keeps reading all of its lines as before.
`-addr` and `-sn` still pick a Cube for one run and write nothing for it;
`server run -addr` runs without the store altogether (no `massimo.db` is opened or created,
found Cubes are not kept).

## Signing in through a provider

Users may also sign in through an OpenID Connect provider beside their password,
such as Nextcloud, Google or Microsoft:
the owner adds the provider in System settings → Sign-in providers
and assigns users their e-mail in System settings → Users;
what to register at the provider is in [docs/oidc.md](../oidc.md).

## Every variable

Only the Cube's own settings have a per-Cube form with the serial in it,
`MASSIMO_CUBE_<SERIAL>_ADDRESS` for `MASSIMO_CUBE_ADDRESS`,
which wins for that Cube;
the plain form applies to any Cube unless the table says otherwise.

Where a variable is a switch, it takes the words listed for `MASSIMO_REBOOT`.
They are in [Restart, reboot and reload](server.md#restart-reboot-and-reload).

| Variable (per-Cube form) | Meaning |
|---|---|
| `MASSIMO_CUBE_<SERIAL>_ADDRESS` | The Cube's address, host[:port]. `serve` serves every Cube that has one. |
| `MASSIMO_CUBE_<SERIAL>_PROXY` | The address of a running `massimo serve` that answers as this Cube. Every command except `serve`, and `cube restore` where the server does the restore, connects to it instead of the Cube, because the Cube serves one client at a time and `serve` usually holds that connection; `serve` listens on it. When the proxy does not answer within two seconds, the command prints a warning and connects to the Cube's own address: during the few seconds `serve` restarts, for example after an update, that direct connection takes the Cube's only slot and keeps `serve` from reconnecting until the command ends. Before the command name, `-no-direct` (`massimo -no-direct cube status`, for scripts) makes that an error instead, and `-direct` skips the proxy and connects to the Cube itself even when the proxy answers; the two exclude each other, and `-addr` always wins. For `cube restore`, `-direct` after the command restores without the server ([cli.md](cli.md#massimo-cube-restore)). For `serve` the plain form only with a single Cube in the file. |
| `MASSIMO_CUBE_<SERIAL>_PROXY_SERIAL` | The serial `serve` uses in UDP discovery replies for this Cube, see [docs/proxy.md](../proxy.md). For `serve` the plain form only with a single Cube in the file. |
| `MASSIMO_CUBE_<SERIAL>_IGNORE` | Radio addresses to hide, comma separated, in addition to room 255 (below). |
| `MASSIMO_CUBE_<SERIAL>_NAME` | A user-friendly name the API and the UI show next to the serial. For `serve` the plain form only with a single Cube in the file. |
| `MASSIMO_CUBE_SN` | The Cube to use when no `-sn` is given. |
| `MASSIMO_DATA` | The data directory, where `serve` keeps `massimo.db` (also `-data <dir>` before the command name); default the current directory, `/var/lib/massimo` for the service user. The installed services pass `-data` themselves, so a line in their settings file has no effect on them, and `massimo service install` has no option for it. |
| `MASSIMO_ACME_EMAIL` | With `-tls acme`: the certificate authority account's contact address (`-acme-email`). |
| `MASSIMO_ACME_DIRECTORY` | With `-tls acme`: the certificate authority's directory, default Let's Encrypt's (`-acme-directory`). |
| `MASSIMO_ACME_DNS_HOOK` | With `-tls acme`: the script for the DNS-01 challenge, by its absolute path (`-acme-dns-hook`, [HTTPS](https.md#a-lets-encrypt-certificate)). |
| `MASSIMO_GITHUB_TOKEN` | Optional GitHub token for `massimo service update` and the server's update checks: it raises GitHub's limit of 60 requests an hour per address. |
| `MASSIMO_ENV_FILE` | The settings file to read instead of `./.env`, or instead of the service's file for the service user (`-env <file>`); read from the environment only. |
| `MASSIMO_API_TOKEN` | A secret you choose: at the first start, with no user yet, it becomes the API key of a new user `owner`, and a later one the store does not know is added to an enabled owner's keys, the earlier one revoked; without a store (`server run -addr`) it is the one token (`-token`). Without it and without a user, every device on the local network may use the server. |
| `MASSIMO_LISTEN` | The address `serve` listens on (`-listen`), default `127.0.0.1:8099`. The installed services pass their own, default `:8099`, so a line in their settings file does not move them: on Linux, macOS and Windows change it with `massimo service install -listen <addr>`; Homebrew's service always listens on `:8099`. |
| `MASSIMO_LOG` | A file the log is appended to as well as stderr (`-log`); default none. The installed services pass their own log file, so a line in their settings file has no effect on them, and `massimo service install` has no option for it. |
| `MASSIMO_LOG_LEVEL` | The level every command logs at, `debug`, `info`, `warn` or `error` (`-log-level`), default `info`. |
| `MASSIMO_LOG_FORMAT` | The log's format, `json` or `plain`, on stderr and in the file alike (`-log-format`); default plain on stderr and json in the file. |
| `MASSIMO_LOG_FILE_FORMAT` | The log file's format, over `MASSIMO_LOG_FORMAT` (`-log-file-format`); default json. |
| `MASSIMO_LOG_PROCESS_FORMAT` | The format on stderr, `json`, `plain` or `none` for nothing there, over `MASSIMO_LOG_FORMAT` (`-log-process-format`); default plain. |
| `MASSIMO_LOG_ROTATE_SIZE` | The size past which the log file is rotated (`-log-rotate-size`), default `10M`; `0` rotates it only on a format change, SIGHUP and a reload. |
| `MASSIMO_LOG_KEEP` | The number of rotated log files kept at least (`-log-keep`), default `8`. |
| `MASSIMO_LOG_KEEP_MIN` | The oldest rotated file is deleted only while the others still cover this much (`-log-keep-min`), default `5M`. |
| `MASSIMO_TLS` | The public certificate of the port, `off`, `files`, `acme` or `self-signed` (`-tls`); default `off`, or `files` where a certificate or key file is given ([HTTPS](https.md)). |
| `MASSIMO_TLS_CERT` | With `-tls files`: the certificate, PEM, with its chain (`-tls-cert`). |
| `MASSIMO_TLS_KEY` | With `-tls files`: the certificate's private key, PEM (`-tls-key`). |
| `MASSIMO_TLS_NAMES` | With `-tls acme`: the DNS names to get a certificate for; with `off` and `self-signed`: names and addresses of the box's own certificate (`-tls-names`); ignored with `files`. |
| `MASSIMO_LOCAL_NAMES` | Further names and addresses of the box's own certificate (`-local-names`), or `off`; default none. |
| `MASSIMO_TLS_HTTP` | With `-tls acme`: a plain address, such as `:80`, for the HTTP-01 challenge and a redirect to HTTPS (`-tls-http`); default none. |
| `MASSIMO_HSTS` | With a public certificate: the days browsers are told to use HTTPS (`-hsts`), default `365`; `0` clears it. |
| `MASSIMO_PLAIN_HTTP` | The callers answered in plain HTTP beside this computer and the trusted proxies, addresses and CIDRs, or `all` (`-plain-http`); default none. |
| `MASSIMO_TRUSTED_PROXIES` | The reverse proxies whose `X-Forwarded-For` and `X-Real-IP` name the client, addresses and CIDRs (`-trusted-proxies`); default none. |
| `MASSIMO_PROXY_CERTS` | The certificate files of the reverse proxies in front of the server, PEM, comma separated, or `off` (`-proxy-certs`); default none. |
| `MASSIMO_PUBLIC_URL` | The URL the clients reach the API at, such as `https://heating.example.net`, where it is not the server's own: the announcement, the app's link and the names an open server answers to use it; default none. |
| `MASSIMO_ALLOWED_HOSTS` | Further names an open server answers to besides its own, comma separated; default none. |
| `MASSIMO_LAN_ADDRESSES` | The box's addresses in the home network, told to signed-in apps and pages in place of those the server finds itself: host names or addresses, each with a port or none, comma separated. |
| `MASSIMO_PROXY_LAN_ADDRESS` | The reverse proxy's address in the home network, told apart from the box's; default none. |
| `MASSIMO_ANNOUNCE` | Whether `serve` announces itself on the LAN by mDNS, `on` or `off` (`-announce`); unset, the setting `announce` of the store decides. |
| `MASSIMO_COMMON_PASSWORDS` | Whether a new password that is one of the commonest is refused (`-common-passwords`), default `on`. |
| `MASSIMO_KEY_IN_BACKUPS` | Whether the server's backups hold the key file, `identity.key` (`-key-in-backups`), default `off`. |
| `MASSIMO_REBOOT` | Whether the owner may reboot the computer from the API and the web UI (`-allow-reboot`), default `off`. |
| `MASSIMO_RESTART` | When a restart from the API and the web UI is offered, `auto`, `exit` or `off` (`-restart`), default `auto`. |
| `MASSIMO_SIGHUP` | What SIGHUP does on Unix, `auto`, `reload` or `stop` (`-sighup`), default `auto`. |
| `MASSIMO_UPDATE_CHANNEL` | The update channel the box follows; unset, the setting `update.channel`, else the build's flavour ([Versions and releases](../releasing.md)). Not where apt or Homebrew updates the box: there the apt source's suite or the formula is the channel, and another value here stops updates from the web UI. |
| `MASSIMO_UPDATE_REQUEST` | With the update helper: the file that asks it for an update (`-update-request`); default none. |

`-sn <serial>` selects a Cube:
every command then reads that Cube's variables and, without an address,
discovers the Cube on the LAN; with `-addr` instead,
the serial the Cube reports selects them.
`-addr` always wins over the variables.
`server run -sn <serial>` serves that one Cube instead of every configured one.

## Which Cubes `serve` takes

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
`massimo server settings` shows the same tie.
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

## Room 255 and hidden devices

Room 255 is the room for hidden devices:
a device that is paired but never reports blocks every command to the room the
Cube counts it in, and the Cube never drops it,
so the way out is to park it in room 255 on the Cube (edit a backup and restore it,
see docs/cube-protocol.md).
Every massimo command,
the API and the proxy then hide that room and its devices without any configuration,
so `cube status` on another computer and the original software do not see them either,
and `cube restore` keeps them exactly as the Cube has them.
The devices in `MASSIMO_CUBE_<SERIAL>_IGNORE` (for `serve`,
the Cube's hidden list in the store) are hidden in the same way.
`-show-hidden` before the command name (`server run -show-hidden` for the server;
`-show-ghosts` and `-no-ignore` are older names) shows and touches them for one run,
for example to move a device out again.
