# Running the server

What `massimo serve` does once it runs:
its API, its log, restarts, the Cubes it keeps and the one it stands in for.

## The API and who may use it

```bash
massimo server run -listen 127.0.0.1:8099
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
`massimo cube restore` does (plan first, then send;
`GET …/restore` for the progress), and `/events` as server-sent events;
see [docs/api-v1.md](../api-v1.md) and the OpenAPI description in
[docs/api-v1-openapi.yaml](../api-v1-openapi.yaml).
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
and is the one token without a store (`server run -addr`);
while there are no users the API is open to the local network only,
an integration's users not counting,
and the first owner is created with `massimo user add` or by the web UI from
the local network.
See docs/api-v1.md, "Authentication".

## Logs

[Troubleshooting](../troubleshooting.md#where-the-logs-are)
says where each platform keeps the log.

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
`massimo -log-level debug cube watch`.

## Restart, reboot and reload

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
`sudo massimo service restart` restarts the installed server from a prompt as well.
`-allow-reboot` (or `MASSIMO_REBOOT=on`; `-allow-reboot=off` to say no)
lets the owner reboot the computer
`serve` runs on from the API and the web UI (`POST /api/v1/reboot`,
for the capability `reboot`, which only `owner` has),
60 seconds after the request or after the delay it names, 0 to 3600:
under systemd and launchd through the root helper
that `sudo massimo service install -reboot-helper` installs
(and `-no-reboot-helper` takes out again),
as the Windows service by itself,
and never in a terminal, in Docker or as Homebrew's service
([Rebooting from the web UI](updates.md#rebooting-from-the-web-ui)).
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
A line the read sets aside
(see ["How the settings file is read"](configuration.md#how-the-settings-file-is-read))
is a warning too,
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

## Refresh, poll and a lost Cube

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
`-poll 0` asks never, as `cube watch -poll 0` does:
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
([docs/proxy.md](../proxy.md)).
`serve` holds the lost connection open for 45 minutes (`-cube-hold`,
0 not at all), since a Cube keeps a session whose end it never saw
and refuses every other client meanwhile, for 41½ minutes on one occasion
([docs/cube-protocol.md](../cube-protocol.md),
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

## One client at a time: serve as a Cube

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
See [docs/proxy.md](../proxy.md).

## The announcement on the LAN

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
  remove them with `-ipv4.addresses` and add new ones as in
  [Install by hand](../install/linux.md#install-by-hand).
  The address from DHCP itself follows the new router.
- A Cube that was moved may still answer ping but not TCP 62910 or UDP
  23272 until it is power-cycled.
- A Cube that already has a client (for example this server) accepts no second
  one and drops the connection attempt silently,
  so a test connection from elsewhere times out instead of being refused.
  Test through the proxy instead: `massimo cube status -addr <proxy address>`.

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

## Common passwords

`serve` refuses a new password that is one of the commonest
(["Command line"](cli.md#users-massimo-user), `massimo user`).
`-common-passwords=off`, or `MASSIMO_COMMON_PASSWORDS=off`,
turns that off, for a test server, say;
the switch takes the same values as `MASSIMO_REBOOT`.
The log then warns at each start,
and System info says that common passwords are accepted.
The list is checked under `GODEBUG=fips140=only` too
(["SHA-1 under `fips140=only`"](#sha-1-under-fips140only)).

## SHA-1 under `fips140=only`

For a security reviewer.
`GODEBUG=fips140=only` is Go's strict FIPS 140-3 mode,
in which the standard library refuses SHA-1,
since its validated module holds SHA-2 and SHA-3 alone.
Massimo lifts that refusal on purpose in two places,
each by `crypto/fips140.WithoutEnforcement`;
the rest of the program stays enforced.

The codes of authenticator apps, the second factor of a password sign-in:

- **Where:**
  `mac` in [`internal/totp/totp.go`](../../internal/totp/totp.go),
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
  [`internal/password/common.go`](../../internal/password/common.go),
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
