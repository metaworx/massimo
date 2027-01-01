# Command line

The commands of `massimo`, by what they act on:
the overview links each to its section here or to the page that describes it.

## Overview

`massimo help` lists the commands,
and `massimo help <command>`, or `-h` after a command, says what one takes.

<!-- BEGIN GENERATED overview - do not edit; run "make cli-docs" -->
| For a Cube | What it does |
|---|---|
| [`cube`](#commands-for-a-cube-massimo-cube) | The commands for a Cube; without one of them, protocol lines sent to a Cube. |
| [`cube send`](#massimo-cube-send) | Send protocol lines to a Cube over the LAN and print the replies. |
| [`cube status`](#massimo-cube-status) | Show every device of a Cube, its state and which rooms accept commands. |
| [`cube watch`](#massimo-cube-watch) | Stay connected to a Cube and print state changes. |
| [`cube backup`](#massimo-cube-backup) | Save a Cube's configuration to a JSON or YAML file. |
| [`cube restore`](#massimo-cube-restore) | Write a backup back to a Cube, only the differences, through the server here or with `-direct`. |
| [`cube network`](#massimo-cube-network) | Show or set a Cube's network configuration, or restart the Cube. |
| [`discover`](#massimo-discover) | List the Cubes and the Massimo servers on the local network. |

| The server's store | What it does |
|---|---|
| [`store`](#the-servers-store-massimo-store) | Migrate and describe the server's store, and give it a new key. |
| [`store migrate`](#massimo-store-migrate) | Create the store or apply its pending migrations. |
| [`store info`](#massimo-store-info) | Print the store's schema version, node and row counts. |
| [`store downgrade`](#massimo-store-downgrade) | Take the store back to an older schema version. |
| [`store new-key`](#massimo-store-new-key) | Give the box a new key file in the place of a stolen one. |

| Users | What it does |
|---|---|
| [`user`](#users-massimo-user) | Manage the users of the server's store. |
| [`user add`](#massimo-user-add) | Create a user. |
| [`user list`](#massimo-user-list) | List the users. |
| [`user passwd`](#massimo-user-passwd) | Set a user's password, or print a one-time code in its place. |
| [`user rename`](#massimo-user-rename) | Rename a user. |
| [`user disable`](#massimo-user-disable) | Refuse a user everything, keeping its rows. |
| [`user enable`](#massimo-user-enable) | Let a disabled user in again. |
| [`user totp`](#massimo-user-totp) | Take a user's second factor away, or make a one-time code. |
| [`user token`](#massimo-user-token) | Create an API key for a user. |
| [`user tokens`](#massimo-user-tokens) | List a user's sessions and API keys, with their ids. |
| [`user revoke`](#massimo-user-revoke) | Revoke a user's sessions and API keys. |
| [`user end-sessions`](#massimo-user-end-sessions) | End every user's sessions. |
| [`user remove-passwords`](#massimo-user-remove-passwords) | Remove every user's password. |
| [`user end-keys`](#massimo-user-end-keys) | End every session, password and API key. |
| [`user confirm-addresses`](#massimo-user-confirm-addresses) | Have every user confirm their e-mail address again. |
| [`user added`](#massimo-user-added) | List what was added or changed since a time. |

| Maintenance mode | What it does |
|---|---|
| [`maintenance`](#maintenance-mode-massimo-maintenance) | Shut the running server's API and keep its Cubes, and open it again. |
| [`maintenance on`](#massimo-maintenance-on) | Turn maintenance mode on. |
| [`maintenance off`](#massimo-maintenance-off) | Turn maintenance mode off. |
| [`maintenance status`](#massimo-maintenance-status) | Say whether maintenance mode is on. |

| The server | What it does | Acts on |
|---|---|---|
| [`server`](#the-server-massimo-server) | Run the server, show its settings, link the app to it and back it up. | the server's store, the running service |
| [`server settings`](configuration.md) | Show the settings in effect, with secrets redacted. | this computer |
| [`server run`](server.md) | Keep the Cubes connected, serve the web UI and the API and answer as a Cube. | a Cube, the server's store, the LAN |
| [`server link`](#massimo-server-link) | Print the link that adds this server to the Android app. | the server's store |
| [`server mail`](#massimo-server-mail) | Switch account mail off on the box. | the server's store |
| [`server backup`](#massimo-server-backup) | Write a plain copy of the store to a file, or make a server backup now. | the server's store, the running service |
| [`server restore`](#massimo-server-restore) | Restore scopes of a server backup. | the server's store, the running service |
| [`server backups`](#massimo-server-backups) | List the server backups and their copies. | the server's store, the running service |
| [`server backups push`](#massimo-server-backups-push) | Copy a server backup to a target. | the server's store, the running service |
| [`server backups pull`](#massimo-server-backups-pull) | Fetch a target's copy of a server backup. | the server's store, the running service |
| [`server backups keygen`](#massimo-server-backups-keygen) | Make a key for the server's backups. | this computer |
| [`server backups inspect`](#massimo-server-backups-inspect) | Show a server backup's manifest and signature. | this computer |
| [`server backups decrypt`](#massimo-server-backups-decrypt) | Open a server backup into a directory. | this computer |
| [`tls`](https.md) | The certificates of the server: show them, or make new ones. | this computer |

| The service | What it does | Acts on |
|---|---|---|
| [`service`](#the-service-massimo-service) | Install the server as a service, remove, update or restart it. | this computer, the running service |
| [`service install`](../install/linux.md#install-with-massimo-install) | Install the server as a service, or update it. | this computer, the running service |
| [`service remove`](../install/linux.md#install-with-massimo-install) | Stop and remove the service and the binary. | this computer, the running service |
| [`service update`](updates.md) | Install the newest signed release. | this computer, the running service |
| [`service restart`](server.md) | Restart the installed server. | the running service |

| Other commands | What it does | Acts on |
|---|---|---|
| [`legacy`](server.md#original-software) | Run the original MAX! software with filtered output. | this computer |
| [`credits`](#massimo-credits) | List what a build includes with each licence. | nothing |
| [`version`](#massimo-version-and-massimo-help) | Print the version. | nothing |
| [`help`](#massimo-version-and-massimo-help) | List the commands, or print a command's usage. | nothing |

| For development | What it does | Acts on |
|---|---|---|
| [`dev`](#for-development-massimo-dev) | Tools for development: decode protocol lines, or behave like a Cube. | this computer |
| [`dev decode`](#massimo-dev-decode) | Decode Cube protocol lines and print them as JSON. | nothing |
| [`dev fakecube`](#massimo-dev-fakecube) | Behave like a Cube on the LAN, with recorded data. | this computer |
<!-- END GENERATED -->

## Run it as the service user

The `store`, `user` and `maintenance` commands, and `server link`,
`server backup`, `server restore` and `server backups`,
open the server's store,
but for `server backups keygen`, `inspect` and `decrypt`, which open none;
`tls` works on the certificates in its data directory.
Run as the service user, they read the service's settings and act on its store,
from any directory;
run by anyone else without `-data` or `MASSIMO_DATA`,
they look for a store in the current directory.
A file you name to a command run so is read and written as that user:
give an absolute path it can reach.
The examples on this page that open the store use the first of these forms:

- Linux and macOS: `sudo -u _massimo massimo store info`.
  On macOS after `massimo service install`, name the program in full,
  `/usr/local/bin/massimo`, which sudo's `PATH` there lacks.
- Homebrew has no such user: name its settings and data,
  `massimo -env "$(brew --prefix)/etc/massimo/env" -data "$(brew --prefix)/var/massimo" store info`,
  with `sudo` where `sudo brew services` started the server.
- Windows, in PowerShell opened with "Run as administrator":
  `& "C:\Program Files\Massimo\massimo.exe" -env "C:\ProgramData\Massimo\env" -data "C:\ProgramData\Massimo" store info`.

## Which Cube

`-addr` names the Cube, and `cube`, `cube send`, `status`, `watch`, `backup`
and `restore -direct` work without it: they then take the first of these.
(`restore` without `-direct` asks the server on this computer,
see [`cube restore`](#massimo-cube-restore).)
The names with `<SN>` count only with a serial,
from `-sn` or `MASSIMO_CUBE_SN`.
The commands read the settings, from the environment and the settings file,
not the Cubes added in the web UI.

1. The proxy `MASSIMO_CUBE_<SN>_PROXY`, else `MASSIMO_CUBE_PROXY`
   (a running `serve`), where one is set,
   `-direct` is not given and it answers within two seconds.
   Where it does not answer, the command warns and goes on,
   or ends there with `-no-direct`.
2. The address `MASSIMO_CUBE_<SN>_ADDRESS`, else `MASSIMO_CUBE_ADDRESS`.
3. With a serial (`-sn` or `MASSIMO_CUBE_SN`),
   the Cube that answers a UDP broadcast with that serial.

Where none of these gives an address,
the command ends with an error that names `-addr`.

[`cube network`](#massimo-cube-network) does not look:
it needs `-addr`, or `-sn` with `-broadcast`.

The settings are described in [Configuration](configuration.md),
and [Troubleshooting](../troubleshooting.md) says what to try where no Cube answers.

## Global options

These options stand before the command: `massimo -sn <serial> cube status`.
`-env` and `-no-env` exclude each other, as `-direct` and `-no-direct` do.
The settings they refer to are in [Configuration](configuration.md).

<!-- BEGIN GENERATED global options - do not edit; run "make cli-docs" -->
| Option | Value | Default | Meaning |
|---|---|---|---|
| `-env` | `file` | `MASSIMO_ENV_FILE`, else `.env` in the current directory; the service user's `/etc/massimo/env` | read the settings from this file |
| `-no-env` | – | – | read no settings file |
| `-data` | `dir` | `MASSIMO_DATA`, else the service user's `/var/lib/massimo`, else the current directory | the data directory, where the store is |
| `-sn` | `serial` | `MASSIMO_CUBE_SN` | the Cube to use, by its serial number |
| `-log-level` | `level` | `MASSIMO_LOG_LEVEL`, else `info` | the level the commands log at: debug, info, warn or error |
| `-show-hidden` (older names `-show-ghosts`, `-no-ignore`) | – | – | show and touch the hidden devices for this run |
| `-direct` | – | – | connect to the Cube itself, not to a running serve's proxy |
| `-no-direct` | – | – | fail where the proxy does not answer, instead of connecting to the Cube |
<!-- END GENERATED -->

## Older names

These older names do what the new ones do, flags included.
One with a release in the table says so in a line on standard error
and is removed in that release.
`serve`, `install`, `update` and `restart` stay for good, and say nothing:
the units and programs that are installed call them.

<!-- BEGIN GENERATED older names - do not edit; run "make cli-docs" -->
| Older name | Name | Removed in |
|---|---|---|
| `massimo status` | `massimo cube status` | 0.23 |
| `massimo watch` | `massimo cube watch` | 0.23 |
| `massimo backup` | `massimo cube backup` | 0.23 |
| `massimo restore` | `massimo cube restore` | 0.23 |
| `massimo netconfig` | `massimo cube network` | 0.23 |
| `massimo config` | `massimo server settings` | 0.24 |
| `massimo serve` | `massimo server run` | never |
| `massimo link` | `massimo server link` | 0.24 |
| `massimo mail` | `massimo server mail` | 0.26 |
| `massimo store backup` | `massimo server backup` | 0.24 |
| `massimo store restore` | `massimo server restore` | 0.24 |
| `massimo store backups` | `massimo server backups` | 0.24 |
| `massimo store push` | `massimo server backups push` | 0.24 |
| `massimo store pull` | `massimo server backups pull` | 0.24 |
| `massimo store keygen` | `massimo server backups keygen` | 0.24 |
| `massimo store inspect` | `massimo server backups inspect` | 0.24 |
| `massimo store decrypt` | `massimo server backups decrypt` | 0.24 |
| `massimo install` | `massimo service install` | never |
| `massimo install -remove` | `massimo service remove` | 0.24 |
| `massimo update` | `massimo service update` | never |
| `massimo restart` | `massimo service restart` | never |
| `massimo decode` | `massimo dev decode` | 0.24 |
| `massimo fakecube` | `massimo dev fakecube` | 0.24 |
<!-- END GENERATED -->

The portal commands, `portal` (a fake portal server that decrypted what a Cube sends)
and `portal-crypto` (the AES helpers for the Cube's portal encryption),
are gone: the Cube's firmware was not extracted,
so the key from its QR code serves nothing.
They are kept on the branch `archive/portal`.

## Commands for a Cube: `massimo cube`

<!-- BEGIN GENERATED command cube - do not edit; run "make cli-docs" -->
The commands for a Cube; without one of them, protocol lines sent to a Cube.

```text
massimo cube [-addr <ip>] [flags] [line ...]
massimo cube <command> [flags]
```

Its flags are those of [`massimo cube send`](#massimo-cube-send).
<!-- END GENERATED -->

The commands for a Cube form the group `massimo cube`;
`massimo cube [line ...]`, the same as `massimo cube send`,
sends protocol lines and prints the replies.

### `massimo cube send`

<!-- BEGIN GENERATED command cube send - do not edit; run "make cli-docs" -->
Send protocol lines to a Cube over the LAN and print the replies.

```text
massimo cube send [-addr <ip>] [flags] [line ...]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-addr` | `host[:port]` | see [Which Cube](#which-cube) | Cube address (port 62910 unless given) |
| `-portal` | `seconds` | – | 'on', 'off' or a number of seconds: control the Cube's own portal polling (sends the i: command) |
| `-quiet` | – | – | do not print the greeting |
| `-sn` | `serial` | `MASSIMO_CUBE_SN` | serial number of the Cube to use |
| `-wait` | `duration` | `2s` | how long to wait for replies after each command |
<!-- END GENERATED -->

```bash
massimo cube send -addr <cube-ip> l:
```

`cube send` connects to the Cube, prints its greeting,
then sends each argument as one protocol line and prints the replies,
and closes the session.
It is meant for experiments, not for continuous operation.
A line that is no protocol line ends the command and is not sent;
the lines before it have been sent by then.
The lines are described in [The Cube protocol](../cube-protocol.md).
What the Cube acknowledges is not what a device has done:
a device confirms a command only later, after it wakes up.

See also: [`cube status`](#massimo-cube-status).

### `massimo cube status`

<!-- BEGIN GENERATED command cube status - do not edit; run "make cli-docs" -->
Show every device of a Cube, its state and which rooms accept commands.

```text
massimo cube status [-addr <ip>] [-json]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-addr` | `host[:port]` | see [Which Cube](#which-cube) | Cube address |
| `-json` | – | – | print JSON instead of a table |
| `-sn` | `serial` | `MASSIMO_CUBE_SN` | serial number of the Cube to use |
<!-- END GENERATED -->

```bash
massimo cube status
```

It lists every device the Cube knows, grouped by room, with:

- its last state;
- whether the Cube holds state for it at all;
- a communication error, shown as `ERROR`,
  with the type of the radiogram that failed, `ERROR(TimeInformation)`.

After a Cube restart every device is "not reported" until it transmits again,
window contacts only on a window change.
The Cube discards room commands while a room has such a member,
so the room is marked not ready.
`-json` prints the list for machines.

See also: [`cube watch`](#massimo-cube-watch).

### `massimo cube watch`

<!-- BEGIN GENERATED command cube watch - do not edit; run "make cli-docs" -->
Stay connected to a Cube and print state changes.

```text
massimo cube watch [-addr <ip>] [-poll 10s]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-addr` | `host[:port]` | see [Which Cube](#which-cube) | Cube address |
| `-poll` | `duration` | `10s` | device list poll interval, as serve's default (0 = never) |
| `-sn` | `serial` | `MASSIMO_CUBE_SN` | serial number of the Cube to use |
<!-- END GENERATED -->

See also: [`cube status`](#massimo-cube-status).

### `massimo cube backup`

<!-- BEGIN GENERATED command cube backup - do not edit; run "make cli-docs" -->
Save a Cube's configuration to a JSON or YAML file.

```text
massimo cube backup [-addr <ip>] [-out file]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-addr` | `host[:port]` | see [Which Cube](#which-cube) | Cube address |
| `-out` | `file` | `massimo-backup-<serial>-<time>.json` | output file; .yaml/.yml writes YAML, anything else JSON |
| `-sn` | `serial` | `MASSIMO_CUBE_SN` | serial number of the Cube to use |
| `-yaml` | – | – | write YAML instead of JSON when -out is not given |
<!-- END GENERATED -->

```bash
massimo cube backup -addr <cube-ip> -out backup.yaml
```

The file holds rooms, device names, thermostat settings, week programs,
NTP servers and time zone rules, together with the raw protocol lines.

See also: [`cube restore`](#massimo-cube-restore);
[Backup and restore](backup.md) for the server's own backups.

### `massimo cube restore`

<!-- BEGIN GENERATED command cube restore - do not edit; run "make cli-docs" -->
Write a backup back to a Cube, only the differences, through the server here or with `-direct`.

```text
massimo cube restore -from <file> [-sn <serial>] [-addr <ip>] [-dry-run] [-yes] [-portal] [-state] [-skip groups] [-direct] [-gap <pause>]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-addr` | `host[:port]` | see [Which Cube](#which-cube) | Cube address |
| `-direct` | – | – | restore straight to the Cube, not through the server |
| `-dry-run` | – | – | only print what would be sent |
| `-from` | `file` | – | backup file (JSON or YAML) |
| `-gap` | `duration` | `200ms` | pause between commands (with -direct; the server paces its own) |
| `-portal` | – | – | also restore the portal URL and whether the Cube polls it |
| `-skip` | `groups` | – | comma-separated groups to leave alone: names, settings, programs, clock |
| `-sn` | `serial` | `MASSIMO_CUBE_SN` | serial number of the Cube to use |
| `-state` | – | – | also re-apply each thermostat's mode and setpoint from the backup's state section |
| `-yes` | – | – | do not ask before sending |
<!-- END GENERATED -->

```bash
massimo cube restore -from backup.yaml -dry-run
```

#### What a restore writes

`cube restore` compares a backup (which may be edited by hand) with the Cube
and shows what would be written;
without `-dry-run` it asks and then has only the differences sent.

Each device's live state (mode, setpoint, measured temperature,
valve) is in the file for information;
`-state` re-applies mode and setpoint too.
Pairing cannot be restored over the LAN:
devices missing from the Cube are listed,
and the restore can be repeated after they have been paired again.

#### Through the server

The server running on this computer does the restore, as the web UI does:
it counts the changes it still has on their way,
waits for the radio duty cycle and goes on by itself,
and locks what the restore writes.
The command finds it by the data directory (`-data`, `MASSIMO_DATA`),
takes the Cube by `-sn`, by `-addr` (the Cube's address or its proxy's)
or, with neither, the only one the server manages,
and watches the restore with a line for each step and each wait.
Ctrl-C ends only the watching; the restore goes on,
and is aborted on the Cube's **Backup and restore** page or with
`DELETE /api/v1/cubes/{sn}/restore`.
It exits with a code other than 0 where the restore failed,
was aborted or interrupted, or nothing was sent because of a refusal.

The key shown to the server is `MASSIMO_API_TOKEN`,
from the environment or the settings file:
none on an open server, else an API key with the capability `restore`.
`-gap` has no effect there, and `-show-hidden` none either:
the server paces its commands and has its own list of hidden devices.

#### Straight to the Cube

`-direct` sends the restore straight to the Cube instead, without the server:

```bash
massimo cube restore -direct -addr <cube-ip> -from backup.yaml
```

It is needed where no server runs on this computer
and for a Cube the server does not manage;
without it the command is refused there and sends nothing.
`-dry-run` works in both cases without `-direct`.
Where the command cannot tell whether a server runs,
because this user cannot read the data directory or the service keeps its own,
it asks to be run [as the service user](#run-it-as-the-service-user);
`-direct` there would write past a running server.

#### When a change shows

A device shows a changed setting or week program only minutes later,
and a command that goes straight to the Cube does not know
what a server has on its way:
after a change, run it again a few minutes later.

See also: [`cube backup`](#massimo-cube-backup).

### `massimo cube network`

<!-- BEGIN GENERATED command cube network - do not edit; run "make cli-docs" -->
Show or set a Cube's network configuration, or restart the Cube.

```text
massimo cube network -addr <cube-ip> [-json]
massimo cube network -addr <cube-ip> -static <ip> -gateway <gw> -netmask <mask> [-dns <a>[,<b>]] [-dry-run] [-yes]
massimo cube network -addr <cube-ip> -dhcp [-dry-run] [-yes]
massimo cube network -sn <serial> -broadcast (-dhcp [-encryption] | -static ...) [-dry-run] [-yes]
massimo cube network (-addr <cube-ip> [-sn <serial>] | -sn <serial> -broadcast) -reboot [-dry-run] [-yes]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-addr` | `host[:port]` | with `-broadcast`, `255.255.255.255` | the Cube's address (port 23272); with -broadcast the target to send to |
| `-broadcast` | – | – | send the write as a broadcast carrying the serial (-sn), without reading first: the recovery for a Cube on a wrong address |
| `-dhcp` | – | – | write DHCP on, keeping the addresses as read |
| `-dns` | `servers` | as read from the Cube | one or two DNS servers for -static, comma separated |
| `-dry-run` | – | – | print the C frame as hex and send nothing |
| `-encryption` | – | – | with -broadcast and no answer to the read, send the encryption flag on (otherwise off); a flag that was read is always copied |
| `-gateway` | `address` | – | the address of the gateway, for -static |
| `-json` | – | – | print JSON instead of text |
| `-netmask` | `mask` | – | the netmask for -static, a mask such as 255.255.255.0 |
| `-reboot` | – | – | restart the Cube (R), which drops the radiograms it has not delivered; with -addr, or -sn and -broadcast |
| `-sn` | `serial` | `MASSIMO_CUBE_SN` | serial number of the Cube to use |
| `-static` | `address` | – | write this static IPv4 address, DHCP off (needs -gateway and -netmask) |
| `-yes` | – | – | write without asking |
<!-- END GENERATED -->

#### Reading

```bash
massimo cube network -addr <cube-ip>
```

`cube network` reads a Cube's network configuration over UDP 23272 (`-json` too):
the addresses in use, and the stored static configuration,
which with DHCP on is only the fallback.

#### Writing

```bash
massimo cube network -addr <cube-ip> -static <ip> -gateway <gw> -netmask <mask> -dns <dns-ip>
massimo cube network -addr <cube-ip> -dhcp
```

It writes a static address with DHCP off, or DHCP on.
A write:

1. shows the current and the new values and asks first (`-yes` skips that);
2. checks that the ip and the gateway lie in the netmask's subnet;
3. keeps the Cube's encryption flag as read;
4. reads the result again after the Cube's restart.

A static address applies at once and is followed by a restart,
as the original software does.
DHCP makes the Cube restart by itself.
`-dry-run` prints the frame and sends nothing.

#### A Cube on a wrong address

```bash
massimo cube network -sn <serial> -broadcast -dhcp
```

A wrong configuration strands the Cube on an address nothing can reach.
The way back is this write,
in broadcasts that only the Cube with that serial takes.

- It reads the stored configuration first and changes only the DHCP flag.
- When the read gets no answer, it sends zeros for the addresses.
  That loses the stored fallback (192.168.0.222/16 from the factory)
  without restoring it.

A Cube that moved networks may need a power cycle.

#### Restarting the Cube

```bash
massimo cube network -addr <cube-ip> -reboot
```

`-reboot` restarts the Cube with `R`,
as **Reboot the Cube** in System settings → Cubes does (`POST /api/v1/cubes/{sn}/reboot`,
docs/api-v1.md):
a Cube that still holds the old connection of a server whose network went down
refuses every other client until it lets go, after up to about 40 minutes,
and the restart frees it at once.
A restart drops the radiograms the Cube has not delivered,
and its rooms refuse commands for a while after it;
the command cannot see how many are pending (the web UI and the API show
the server's count), so it warns and asks first (`-yes` skips that).
On the box of a running `serve` the Cube answers `serve`'s port:
give the serial with `-sn` there, and the answer to `R` goes to `serve`.

See also: [`discover`](#massimo-discover).

### `massimo discover`

<!-- BEGIN GENERATED command discover - do not edit; run "make cli-docs" -->
List the Cubes and the Massimo servers on the local network.

```text
massimo discover [-wait 3s] [-json] [-addr ip,ip]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-addr` | `IPs` | – | comma-separated IPs to ask directly instead of broadcasting |
| `-json` | – | – | print JSON instead of the tables: an object with the cubes and the servers |
| `-wait` | `duration` | `3s` | how long to wait for answers |
<!-- END GENERATED -->

```bash
massimo discover
```

It asks for Cubes with the UDP broadcast the original software uses,
and then lists the Massimo servers that announce themselves by mDNS.

- For each Cube it prints: serial, IP, MAC, RF address, firmware,
  the gateway it uses,
  and whether it takes its address by DHCP or has a static one.
- For each server it prints: name, address, TLS, version, node.

A Cube marked `proxy` is a massimo serve that answers as a Cube:
it answers neither `N` nor `c`,
and its MAC is not eQ-3's `00:1a:22` or its address is an announced server's.

It needs UDP port 23272 and a real LAN interface (not WSL 2).
`-json` prints both lists.

See also: [`cube network`](#massimo-cube-network).

## The server's store: `massimo store`

<!-- BEGIN GENERATED command store - do not edit; run "make cli-docs" -->
Migrate and describe the server's store, and give it a new key.

```text
massimo [-data <dir>] store <command> [options] [args]
```
<!-- END GENERATED -->

The store is `massimo.db` in the data directory,
in which `serve` keeps the Cubes and the server's settings.
[Run as the service user](#run-it-as-the-service-user),
the `store` commands act on the service's store from any directory.

### `massimo store migrate`

<!-- BEGIN GENERATED command store migrate - do not edit; run "make cli-docs" -->
Create the store or apply its pending migrations.

```text
massimo [-data <dir>] store migrate
```
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo store migrate
```

It does not start `serve`.

See also: [`store downgrade`](#massimo-store-downgrade).

### `massimo store info`

<!-- BEGIN GENERATED command store info - do not edit; run "make cli-docs" -->
Print the store's schema version, node and row counts.

```text
massimo [-data <dir>] store info
```
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo store info
```

The web UI shows the same under ☰ → System info → Store,
as it shows `massimo server settings`'s settings under Settings in effect,
secrets and the values of unknown names left out.

See also: [`store migrate`](#massimo-store-migrate).

### `massimo store downgrade`

<!-- BEGIN GENERATED command store downgrade - do not edit; run "make cli-docs" -->
Take the store back to an older schema version.

```text
massimo [-data <dir>] store downgrade -to <version>
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-to` | `version` | – | the schema version of the binary to go back to |
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo store downgrade -to <version>
```

It takes the store back to what a binary for that schema version opens
(that binary's `store info` says "this binary: N"),
for going back to an older release after a migration it cannot read.

1. Stop the service.
2. Run the command with the newer binary:
   it undoes the newer migrations by their down parts.
3. The file as it was stays as `massimo.db.before-downgrade-<version>`
   (docs/store.md, "Migrations").

`service update`'s rollback does it by itself.

See also: [`store info`](#massimo-store-info), [Updates](updates.md).

### `massimo store new-key`

<!-- BEGIN GENERATED command store new-key - do not edit; run "make cli-docs" -->
Give the box a new key file in the place of a stolen one.

```text
massimo [-data <dir>] store new-key [-yes]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-yes` | – | – | do not ask before the change |
<!-- END GENERATED -->

**Stop the service first.** It cannot be undone:
no backup made before brings the passwords back.

```bash
sudo systemctl stop massimo
sudo -u _massimo massimo store new-key
sudo systemctl start massimo
```

For a stolen key file, or a copy of the box's data in other hands
(["A stolen key"](backup.md#a-stolen-key)).
The command says what stops working and asks before it changes anything.

- Every password is removed, and every sign-in and one-time code ends.
  Each user needs a new password.
- It makes a new CA certificate and server certificate.
  A browser that installed the old CA certificate refuses the server
  until the new one is installed.
  An app follows by itself only at an address that shows the box's own certificate.
- Every subscription to notifications goes.
- A backup made before gives nothing back that lets someone in.
- API keys stay; revoke those the thief may have.
  Second factors and their recovery codes stay,
  and the sealed secrets are sealed again under the new key.
- The old key file is kept beside and the server never reads it again.
  It still opens the secrets of every copy of the store made before.

Then give the owner a password with [`user passwd`](#massimo-user-passwd),
and do what the command lists as next.
The three lines above are for Linux.

See also: [`server backups keygen`](#massimo-server-backups-keygen).

## Users: `massimo user`

<!-- BEGIN GENERATED command user - do not edit; run "make cli-docs" -->
Manage the users of the server's store.

```text
massimo [-data <dir>] user <command> [options] [args]
```
<!-- END GENERATED -->

`massimo user` manages the users of the store from the box
(docs/api-v1.md, "Authentication").
The audit records what a `user` command did with the remote `cli`,
and the log a change line of each, by the command line (docs/use/web-log.md, "Log").

### The first owner

With `MASSIMO_API_TOKEN` set, the first start of `serve` creates the user
`owner` with the token as its API key, so the token keeps working.
Without it, create the first owner with `user add <name> -role owner`,
or with the form the web UI offers on the local network while there are no users.

The first regular user closes the open server,
whether it comes from the token, the form or `user add`, with whatever role.
Where anything was set up before and still works, you are told:

- `user add` prints a second line with a part for each list, such as
  `still in effect from before this user: 1 integration (Kitchen); roles added or changed: viewer; check them in System settings`.
- The web UI shows it in its toast.
- The log keeps it as a warning until it is marked seen
  (docs/api-v1.md, "Authentication").

### Which store

`massimo user` opens the store beside a running `serve`;
[run as the service user](#run-it-as-the-service-user) it acts on the service's.
Run by anyone else without `-data` or `MASSIMO_DATA`,
it uses a store in the current directory and creates none there:
it refuses, and names the service's command where the service is installed,
since a store of its own would be nobody's and `serve` would never see the change;
`store migrate` refuses the same.
Each change ends its line with the store it was written to,
and a store other than the service's draws a warning on the box that runs the service.

### Passwords

A new password has 8 to 64 characters; 15 or a few words are better.
It is none of the commonest passwords,
by Have I Been Pwned's [Pwned Passwords](https://haveibeenpwned.com/Passwords):
the 10,000 seen most often, but those too short for the rule anyway,
as typed or lower-cased;
`MASSIMO_COMMON_PASSWORDS=off` takes them, for a test server, say.
They are refused under `GODEBUG=fips140=only` too
(["SHA-1 under `fips140=only`"](server.md#sha-1-under-fips140only)).
It contains no name of the user's or the box's, whatever the case:
not the login name, the display name or a word of either,
not the first label of the box's host name, not `massimo` or `maxcube`,
each a word where it has 4 letters or more.

A password set before stays valid,
but `user rename` asks for one again:
where the old one is shorter, a common one or holds the new name,
give a new one there,
or `-no-password`, which leaves the user with its keys only.

A password set with `user add` or `user passwd` is of `auth_version` 2:
the command registers it by OPAQUE in its own process,
with the browser's key stretching, so the web UI signs in with it and the
server keeps no hash (docs/store.md section 6).
A script signs in with an API key, not a password.
An owner who lost the password is given a new one with `user passwd <name>`:
once the server has had a password, the settings file's key sets none
without the owner's password (docs/api-v1.md, "The password asked again").

### `massimo user add`

<!-- BEGIN GENERATED command user add - do not edit; run "make cli-docs" -->
Create a user.

```text
massimo [-data <dir>] user add <name> [-role <key>] [-display-name <text>] [-expires <time>] [-no-password | -password-stdin | -code]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-code` | – | – | a one-time code in place of a password |
| `-display-name` | `name` | – | the name shown |
| `-expires` | `time` | – | the end of a guest, an RFC 3339 time |
| `-no-password` | – | – | a user that logs in with keys only |
| `-password-stdin` | – | – | read the password from standard input |
| `-role` | `role` | `viewer` | the user's role |
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo user add anna -role operator
```

It asks for the password twice.
The code that `-code` prints is good once, for 7 days:
the user signs in with it and chooses a password.

See also: [Passwords](#passwords), [`user token`](#massimo-user-token).

### `massimo user list`

<!-- BEGIN GENERATED command user list - do not edit; run "make cli-docs" -->
List the users.

```text
massimo [-data <dir>] user list
```
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo user list
```

It shows each user as the page does.
The column SHOWN AS names an integration's user by the chain
"<the integration's name> › <its display name>",
with ", as <login name>" where it is linked.
The column E-MAIL shows the confirmed address,
or one removed that gets security mails still, "(removed, mails until …)",
and one that waits with "(not confirmed)", all printed in full.

See also: [`user tokens`](#massimo-user-tokens).

### `massimo user passwd`

<!-- BEGIN GENERATED command user passwd - do not edit; run "make cli-docs" -->
Set a user's password, or print a one-time code in its place.

```text
massimo [-data <dir>] user passwd <name> [-password-stdin | -code]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-code` | – | – | a one-time code in place of the password |
| `-password-stdin` | – | – | read the password from standard input |
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo user passwd <name>
```

With `-code` the password is removed and a one-time code is printed,
as with `user add -code`.

See also: [Passwords](#passwords).

### `massimo user rename`

<!-- BEGIN GENERATED command user rename - do not edit; run "make cli-docs" -->
Rename a user.

```text
massimo [-data <dir>] user rename <name> <new name> [-no-password | -password-stdin]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-no-password` | – | – | leave the user with API keys only |
| `-password-stdin` | – | – | read the new password from standard input |
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo user rename <name> <new name>
```

It asks for the password again since it goes with the name (`-no-password` to
leave the user with its keys).

See also: [Passwords](#passwords).

### `massimo user disable`

<!-- BEGIN GENERATED command user disable - do not edit; run "make cli-docs" -->
Refuse a user everything, keeping its rows.

```text
massimo [-data <dir>] user disable <name>
```
<!-- END GENERATED -->

See also: [`user enable`](#massimo-user-enable).

### `massimo user enable`

<!-- BEGIN GENERATED command user enable - do not edit; run "make cli-docs" -->
Let a disabled user in again.

```text
massimo [-data <dir>] user enable <name>
```
<!-- END GENERATED -->

See also: [`user disable`](#massimo-user-disable).

### `massimo user totp`

<!-- BEGIN GENERATED command user totp - do not edit; run "make cli-docs" -->
Take a user's second factor away, or make a one-time code.

```text
massimo [-data <dir>] user totp <name> off [-revoke-keys]
massimo [-data <dir>] user totp <name> code
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-revoke-keys` | – | – | with off: revoke the user's API keys too |
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo user totp <name> off
```

`off` is for a user who lost the phone and the recovery codes. It:

1. takes the user's second factor away and ends its sessions;
2. prints a one-time code, good once for 7 days,
   which the next sign-in asks beside the password;
3. lists the user's API keys,
   which keep working unless `-revoke-keys` removes them.

`user list` shows who has a factor or a code,
and the web UI tells the user of the reset.
`user totp <name> code` makes a new one-time code for a user without a factor.

See also: [`user tokens`](#massimo-user-tokens).

### `massimo user token`

<!-- BEGIN GENERATED command user token - do not edit; run "make cli-docs" -->
Create an API key for a user.

```text
massimo [-data <dir>] user token <name> -label <text>
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-label` | `text` | – | a text saying what the key is for (required) |
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo user token <name> -label Loxone
```

The key is printed once.

See also: [`user tokens`](#massimo-user-tokens),
[`user revoke`](#massimo-user-revoke).

### `massimo user tokens`

<!-- BEGIN GENERATED command user tokens - do not edit; run "make cli-docs" -->
List a user's sessions and API keys, with their ids.

```text
massimo [-data <dir>] user tokens <name>
```
<!-- END GENERATED -->

See also: [`user revoke`](#massimo-user-revoke).

### `massimo user revoke`

<!-- BEGIN GENERATED command user revoke - do not edit; run "make cli-docs" -->
Revoke a user's sessions and API keys.

```text
massimo [-data <dir>] user revoke <name> [<token id>]
```
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo user revoke <name> <token id>
```

`user revoke <name> [<token id>]` revokes one token or every one,
with the keys a revoked key made and theirs, which it names by id
where they are not among the tokens it names.

See also: [`user tokens`](#massimo-user-tokens).

### `massimo user end-sessions`

<!-- BEGIN GENERATED command user end-sessions - do not edit; run "make cli-docs" -->
End every user's sessions.

```text
massimo [-data <dir>] user end-sessions -all [-yes]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-all` | – | – | for every user |
| `-yes` | – | – | do not ask before the change |
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo user end-sessions -all
```

`end-sessions`, `remove-passwords` and `end-keys` end credentials for every user,
each with what the ones before it end.
`end-sessions` ends every session, with its notification subscription and every handover.
Passwords, API keys, second factors with their recovery codes and linked accounts stay.
It says what stops working and asks once (`-yes` skips the question)
(["Invalidating for all"](../server.md#invalidating-for-all)).

See also: [`user remove-passwords`](#massimo-user-remove-passwords),
[`user end-keys`](#massimo-user-end-keys).

### `massimo user remove-passwords`

<!-- BEGIN GENERATED command user remove-passwords - do not edit; run "make cli-docs" -->
Remove every user's password.

```text
massimo [-data <dir>] user remove-passwords -all [-yes]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-all` | – | – | for every user |
| `-yes` | – | – | do not ask before the change |
<!-- END GENERATED -->

It cannot be undone: no `server restore` brings a removed password back.

```bash
sudo -u _massimo massimo user remove-passwords -all
```

It ends every session, with its notification subscription,
removes every user's password and ends every open one-time code.
API keys, second factors with their recovery codes and linked accounts stay.
It says what stops working, asks once,
and then prints a one-time code for each enabled owner, shown this once
([Invalidating for all](../server.md#invalidating-for-all)).

See also: [`user end-keys`](#massimo-user-end-keys).

### `massimo user end-keys`

<!-- BEGIN GENERATED command user end-keys - do not edit; run "make cli-docs" -->
End every session, password and API key.

```text
massimo [-data <dir>] user end-keys -all [-yes]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-all` | – | – | for every user |
| `-yes` | – | – | do not ask before the change |
<!-- END GENERATED -->

It cannot be undone: no `server restore` brings an ended key back.

```bash
sudo -u _massimo massimo user end-keys -all
```

It does what [`remove-passwords`](#massimo-user-remove-passwords) does,
and ends every API key, the apps' and integrations' among them,
and every integration's open request.
The settings file's key (`MASSIMO_API_TOKEN`) is not ended,
where the command reads the server's settings file:
where someone may know it, change that line and reload or restart the server.
Second factors with their recovery codes and linked accounts stay.

See also: [`user added`](#massimo-user-added).

### `massimo user confirm-addresses`

<!-- BEGIN GENERATED command user confirm-addresses - do not edit; run "make cli-docs" -->
Have every user confirm their e-mail address again.

```text
massimo [-data <dir>] user confirm-addresses -all [-yes]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-all` | – | – | for every user |
| `-yes` | – | – | do not ask before the change |
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo user confirm-addresses -all
```

It sets every user's verified e-mail address back to be confirmed,
and says first what stops working until then
and what the address still receives
(["Confirm the addresses again"](../server.md#confirm-the-addresses-again)).

See also: [`user added`](#massimo-user-added).

### `massimo user added`

<!-- BEGIN GENERATED command user added - do not edit; run "make cli-docs" -->
List what was added or changed since a time.

```text
massimo [-data <dir>] user added -since <time>
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-since` | `time` | – | an RFC 3339 time, or a date |
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo user added -since 2026-01-02
```

`massimo user added -since <date or RFC 3339 time>` lists
what was added or changed since then,
changes of the e-mail settings, the use of mailed links
and a "confirm the addresses again" among them,
and removes nothing;
["An incident"](../server.md#an-incident) says in which order to use these.

See also: [`maintenance on`](#massimo-maintenance-on).

## Maintenance mode: `massimo maintenance`

<!-- BEGIN GENERATED command maintenance - do not edit; run "make cli-docs" -->
Shut the running server's API and keep its Cubes, and open it again.

```text
massimo [-data <dir>] maintenance <command> [options]
```
<!-- END GENERATED -->

The mode (since 0.21) is kept in `serve`'s store:
a server without one is shut by stopping its service.
What is refused and who still gets in is in
["Maintenance mode"](../server.md#maintenance-mode).

### `massimo maintenance on`

<!-- BEGIN GENERATED command maintenance on - do not edit; run "make cli-docs" -->
Turn maintenance mode on.

```text
massimo [-data <dir>] maintenance on [-user <name>] [-proxies keep]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-proxies` | `keep` | – | keep: the proxies and discovery stay open |
| `-user` | `name` | – | the name of the user the maintenance key lets in |
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo maintenance on
```

Use it when somebody may hold a way in.
`on` prints a maintenance key, this once, for one user
(`-user <name>`, else the first enabled owner),
and `-proxies keep` leaves the Cube proxies and discovery open.

See also: [`maintenance off`](#massimo-maintenance-off),
[`user added`](#massimo-user-added).

### `massimo maintenance off`

<!-- BEGIN GENERATED command maintenance off - do not edit; run "make cli-docs" -->
Turn maintenance mode off.

```text
massimo [-data <dir>] maintenance off
```
<!-- END GENERATED -->

See also: [`maintenance on`](#massimo-maintenance-on).

### `massimo maintenance status`

<!-- BEGIN GENERATED command maintenance status - do not edit; run "make cli-docs" -->
Say whether maintenance mode is on.

```text
massimo [-data <dir>] maintenance status
```
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo maintenance status
```

It says also since when the mode is on, and who turned it on.

See also: [`maintenance on`](#massimo-maintenance-on).

## The server: `massimo server`

<!-- BEGIN GENERATED command server - do not edit; run "make cli-docs" -->
Run the server, show its settings, link the app to it and back it up.

```text
massimo [-data <dir>] server <command> [options] [args]
```
<!-- END GENERATED -->

The [overview](#overview) links `server settings` and `server run`,
which other pages describe.

The server's backups are encrypted zips of the store and the files beside it.
`serve` makes such a backup each night at 03:30 (the setting `serverbackup.time`)
once the owner has given a key, copies it to its targets
(`backups/` in the data directory at first) and keeps each target's retention.
A night's backup missed while `serve` was down is made five minutes after its start,
but with `-backup-catch-up=false`, which leaves it to the next night,
as the UI tests' servers do, whose fresh store has missed every run.
Every update first takes one to the local targets, kept 30 days:
the web UI's, the night's and `massimo service update`'s, which `-no-backup` skips.
The details are in docs/store.md, "Server backups",
and the API's in docs/api-v1.md, "Server backups".

### Through the running serve

`server backup` without a file, `server backups`,
`server backups push`, `server backups pull`
and `server restore` go through this box's running `serve`,
with `MASSIMO_API_TOKEN`,
found by the address it publishes in the data directory (`serve.api`)
and proved by its node, and act on the store otherwise,
one job at a time with serve's; a restore through `serve` restarts it.

### `massimo server link`

<!-- BEGIN GENERATED command server link - do not edit; run "make cli-docs" -->
Print the link that adds this server to the Android app.

```text
massimo server link [-no-qr]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-no-qr` | – | – | print the link alone, without its QR code |
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo server link
sudo -u _massimo massimo server link -no-qr
```

On the box that runs `serve`, it prints the link
that adds this server to the Android app, for the first device;
on a terminal its QR code too.
The phone's camera opens it, or it is pasted into the app's Add form,
and no fingerprint is compared.
It reads the store and the settings `serve` runs with (docs/api-v1.md, "The link").
System info in the web UI and the app's Server info show the same.

The address in the link:

- Behind a reverse proxy, set `MASSIMO_PUBLIC_URL` for the link to carry that address.
- Where it is not set, give the proxy's certificate files in `MASSIMO_PROXY_CERTS`,
  which name exactly one host.
- `MASSIMO_LAN_ADDRESSES` names the box's addresses
  where the server cannot see them.

See also: [HTTPS and the listener](https.md).

### `massimo server mail`

<!-- BEGIN GENERATED command server mail - do not edit; run "make cli-docs" -->
Switch account mail off on the box.

```text
massimo server mail off
```
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo server mail off
```

`massimo server mail off` switches account mail off on the box,
for a smarthost that must not be used any more while the web UI is out of reach:
the settings stay,
and the owner switches it on again on System settings → E-mail
(docs/api-v1.md, "Mail").
It takes `-data` as `massimo user` does.

### `massimo server backup`

<!-- BEGIN GENERATED command server backup - do not edit; run "make cli-docs" -->
Write a plain copy of the store to a file, or make a server backup now.

```text
massimo [-data <dir>] server backup <file>
massimo [-data <dir>] server backup [-target <name>] [-label <text>]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-label` | `text` | – | a text that labels the server backup, in plain in its manifest |
| `-target` | `name` | – | the target to copy the server backup to alone, by its name |
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo server backup /var/tmp/massimo-copy.db
sudo -u _massimo massimo server backup -label "before the change"
```

With a `<file>` it writes a consistent copy of the store, also while `serve` runs.
Copying `massimo.db` alone can miss the last writes,
which are in `massimo.db-wal` until a checkpoint, at the latest at a clean stop.
The copy holds the database alone:
keep `identity.key` beside it,
since without it no password of `auth_version` 2 signs in
and no sign-in provider's client secret opens
(docs/admin/updates.md, "The store").

Without a file it makes a server backup now,
`-target <name>` to that target alone
and `-label <text>` in plain in its manifest.

See also: [`server restore`](#massimo-server-restore),
[Backup and restore](backup.md).

### `massimo server backups`

<!-- BEGIN GENERATED command server backups - do not edit; run "make cli-docs" -->
List the server backups and their copies.

```text
massimo [-data <dir>] server backups
massimo [-data <dir>] server backups <command> [options] [args]
```
<!-- END GENERATED -->

See also: [`server backups push`](#massimo-server-backups-push).

### `massimo server backups push`

<!-- BEGIN GENERATED command server backups push - do not edit; run "make cli-docs" -->
Copy a server backup to a target.

```text
massimo [-data <dir>] server backups push <id> <target>
```
<!-- END GENERATED -->

The id is the one `server backups` lists.

See also: [`server backups pull`](#massimo-server-backups-pull).

### `massimo server backups pull`

<!-- BEGIN GENERATED command server backups pull - do not edit; run "make cli-docs" -->
Fetch a target's copy of a server backup.

```text
massimo [-data <dir>] server backups pull <id> <target>
```
<!-- END GENERATED -->

The copy stays on the local target until it is deleted.

See also: [`server backups push`](#massimo-server-backups-push).

### `massimo server restore`

<!-- BEGIN GENERATED command server restore - do not edit; run "make cli-docs" -->
Restore scopes of a server backup.

```text
massimo [-data <dir>] server restore <file|id> -scope <list> -key <file> [-identity] [-identity-key <file>] [-env] [-tls] [-plan] [-force]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-env` | – | – | put the backup's env file where serve reads its own |
| `-force` | – | – | restore the accounts of a backup from before the box's key, once their list is confirmed |
| `-identity` | – | – | take the backup's node id and tenant id |
| `-identity-key` | `file` | – | the key file (identity.key) of the box the backup is of, for a backup that holds none |
| `-key` | `file` | – | the key file that opens the backup |
| `-plan` | – | – | print what the restore would do, and change nothing |
| `-scope` | `scopes` | – | the scopes, separated by commas: settings, users, integrations, units, cubes, cube:&lt;serial&gt;, apartments, history, all |
| `-tls` | – | – | put the backup's TLS files where serve keeps its own |
<!-- END GENERATED -->

```bash
sudo -u _massimo massimo server restore <id> -scope users -key <absolute-path-of-key.txt> -plan
```

The order of work:

1. Look with `-plan`: it prints what the restore would do and changes nothing.
2. Choose the scopes for `-scope`.
   Each scope is replaced whole, and a pinned backup of the store is taken first.
3. Restore, with the key in `-key`: it is read into memory and written nowhere.

A file that `-env` or `-tls` replaces is kept beside as `<name>.before-restore`
(but for the key of the server's own certificate).

The server's backups hold the key file only with `-key-in-backups`
(`MASSIMO_KEY_IN_BACKUPS=on`).
One holds it all the same: the backup taken before a restore
that changes the box's key (docs/store.md, "The key file").

#### A new box

A new box, without a regular user or a key, takes no backup of itself first
and says so on standard error.
Through its open `serve` it takes a file and every scope, `-scope all`
(["Moving to a new box"](backup.md#moving-to-a-new-box)).
On the store, without a `serve`, the restore needs the store alone:
stop the service first.

See also: [`server backups keygen`](#massimo-server-backups-keygen),
[`server backups decrypt`](#massimo-server-backups-decrypt).

### `massimo server backups keygen`

<!-- BEGIN GENERATED command server backups keygen - do not edit; run "make cli-docs" -->
Make a key for the server's backups.

```text
massimo [-data <dir>] server backups keygen -kind pq|classic [-out <file>]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-kind` | `kind` | – | the kind: pq (post-quantum) or classic (X25519) |
| `-out` | `file` | – | the file for the secret key, mode 0600; standard output without |
<!-- END GENERATED -->

```bash
massimo server backups keygen -kind pq -out key.txt
```

`server backups keygen -kind pq` or `-kind classic` makes a key for the server's backups.
The kind has no default, and the two are not mixed:
`pq` is post-quantum, `age1pq1…` and about 2000 characters long;
`classic` is X25519, `age1…`, and goes beside an `ssh-ed25519` key.
With `-out key.txt` the secret key goes to that file, mode 0600, never over one,
and the public key the server takes is printed;
without, the secret key goes to standard output.

See also: [`server backups decrypt`](#massimo-server-backups-decrypt).

### `massimo server backups inspect`

<!-- BEGIN GENERATED command server backups inspect - do not edit; run "make cli-docs" -->
Show a server backup's manifest and signature.

```text
massimo [-data <dir>] server backups inspect <file>
```
<!-- END GENERATED -->

```bash
massimo server backups inspect <file>
```

`server backups inspect <file>` prints a backup's manifest, which box signed it
and whether its payload is intact, without the key.

See also: [`server backups decrypt`](#massimo-server-backups-decrypt).

### `massimo server backups decrypt`

<!-- BEGIN GENERATED command server backups decrypt - do not edit; run "make cli-docs" -->
Open a server backup into a directory.

```text
massimo [-data <dir>] server backups decrypt <file> -key <file> -out <dir>
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-key` | `file` | – | the secret key's file |
| `-out` | `dir` | – | the dir to write into, empty or new |
<!-- END GENERATED -->

```bash
massimo server backups decrypt <file> -key key.txt -out <dir>
```

`server backups decrypt <file> -key key.txt -out <dir>` opens the backup into an empty directory,
as `age -d -i key.txt` does with its `payload.age`,
and says which box made it.

See also: [`server backups inspect`](#massimo-server-backups-inspect),
[`server backups keygen`](#massimo-server-backups-keygen).

## The service: `massimo service`

<!-- BEGIN GENERATED command service - do not edit; run "make cli-docs" -->
Install the server as a service, remove, update or restart it.

```text
massimo service <command> [options]
```
<!-- END GENERATED -->

Other pages describe its commands, which the [overview](#overview) links.

## Other commands

[`legacy`](server.md#original-software) is listed with them in the [overview](#overview).

### `massimo credits`

<!-- BEGIN GENERATED command credits - do not edit; run "make cli-docs" -->
List what a build includes with each licence.

```text
massimo credits [<name>]
```
<!-- END GENERATED -->

```bash
massimo credits preact
```

The list covers any platform. Each entry has a line with:

- its name;
- its version (for Go and each Go module, the one the binary was built with);
- its licence;
- where it comes from.

A module that only another platform's build links has `-` as its version
and reads "Go module, in another platform's build".
"and others" marks an entry whose files are under other licences too.

After an entry comes what it includes and the crates those are built with.
Their licence texts, collected for Massimo, are among the entry's files
(the Rust crates in the web UI's OPAQUE client, `opaque.LICENSE-3RD-PARTY`).
System info's **Credits and licences** shows the same embedded list.

`credits <name>`, with the name as the list prints it, prints that entry's licence:
the text of each of its files with the licence it is known by.
A name the list does not hold is an error that names `massimo credits`.
It needs no store, no settings file and no running server.

See also: the web UI's System info.

### `massimo version` and `massimo help`

<!-- BEGIN GENERATED command version - do not edit; run "make cli-docs" -->
Print the version.

```text
massimo version
```
<!-- END GENERATED -->

```bash
massimo version
massimo help cube restore
```

`massimo --version` is the same as `massimo version`.

<!-- BEGIN GENERATED command help - do not edit; run "make cli-docs" -->
List the commands, or print a command's usage.

```text
massimo help [<command>]
```
<!-- END GENERATED -->

`massimo help <command>` prints what `massimo <command> -h` prints,
and runs nothing.

See also: [Overview](#overview).

## For development: `massimo dev`

<!-- BEGIN GENERATED command dev - do not edit; run "make cli-docs" -->
Tools for development: decode protocol lines, or behave like a Cube.

```text
massimo dev <command> [options] [args]
```
<!-- END GENERATED -->

### `massimo dev decode`

<!-- BEGIN GENERATED command dev decode - do not edit; run "make cli-docs" -->
Decode Cube protocol lines and print them as JSON.

```text
massimo dev decode [file]
```
<!-- END GENERATED -->

```bash
massimo dev decode greeting.txt
```

`dev decode` reads protocol lines from the file or, without one,
from standard input, and prints as JSON what the Cube's messages say;
a line of another kind is listed under `other`, as it is.
It contacts no Cube.
A message it cannot make out is listed under `errors` in the output,
and the command goes on with the next;
a line that is no protocol line ends it with an error.

See also: [The Cube protocol](../cube-protocol.md).

### `massimo dev fakecube`

<!-- BEGIN GENERATED command dev fakecube - do not edit; run "make cli-docs" -->
Behave like a Cube on the LAN, with recorded data.

```text
massimo dev fakecube -greeting <file> | -fixture <name> [-listen 127.0.0.1:62910]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-apply` | – | `true` | carry out the acknowledged radio commands, which changes the devices' lines; false: acknowledge only |
| `-apply-after` | `duration` | – | apply a command this long after acknowledging it, as a device confirms it after its wakeup |
| `-boost-for` | `duration` | – | end a boost after this long instead of the device's boost time |
| `-clock` | – | the greeting's own date and time | keep the greeting's H line at this computer's time in the Cube's time zone, so that serve finds its clock right |
| `-control` | `address` | – | serve a control over HTTP on this loopback address, such as 127.0.0.1:62911, for tests |
| `-discovery` | `address` | – | also answer UDP discovery on this address, such as 127.0.0.1:23273, as a Cube that is not configured (serve finds it with -discover-target &lt;that address&gt;) |
| `-discovery-serial` | `serial` | `KEQ0000000` | serial of the Cube that answers -discovery |
| `-duty` | `percent` | – | duty cycle percent to report in S replies |
| `-fixture` | `name` | – | serve a built-in house, by its name, instead of -greeting: rooms (a wall thermostat with two radiator thermostats, three radiator thermostats, a shutter contact alone) |
| `-free-slots` | `slots` | `0x31` in S replies, the greeting's own in the H line | free memory slots, 0 to 255, for the S replies and the greeting's H line; 50 is a Cube that holds no radiogram |
| `-greeting` | `file` | – | file with the protocol lines to send on connect (a capture, or a backup's lines) |
| `-hold-dead` | `duration` | `41m0s` | with -single-client, how long a session that ended while the fake was silent (the control's POST /silent) is held, as the Cube holds one whose end an outage lost; an R to -discovery frees it at once |
| `-listen` | `address` | `127.0.0.1:62910` | address to listen on |
| `-pair` | `device` | – | a device that joins pairing mode, &lt;template rf&gt;,&lt;rf&gt;,&lt;serial&gt;[,&lt;delay&gt;]: a copy of the greeting's &lt;template rf&gt;, which joins &lt;delay&gt; (default 2s) after n: |
| `-single-client` | – | – | serve one client at a time, as the Cube does |
<!-- END GENERATED -->

```bash
massimo dev fakecube -greeting internal/protocol/cube/testdata/cube-fw0113-greeting.txt
```

#### What it serves

It serves recorded data on port 62910, so that everything can be tried without hardware.

- `-greeting <file>` serves a capture or a backup's lines.
- `-fixture rooms` serves a built-in house instead, with three rooms:
  a wall thermostat and two radiator thermostats;
  three radiator thermostats at different temperatures;
  a shutter contact alone.
- `-discovery 127.0.0.1:23273` also answers UDP discovery as a further Cube
  (`-discovery-serial`), which `serve -discover-target 127.0.0.1:23273` finds.

#### Pairing

`-pair 0a010d,0abcde,TEQ0000001` adds a device that joins pairing mode
two seconds after `n:` (a fourth field sets the delay).
It is a copy of the greeting's 0a010d, as 0abcde in no room,
and it joins again after it was removed.

- Once it joined, a new connection's greeting lists it too,
  with its C line and its entry in the device list, until a `t:` deletes it.
- Put into a room, its C line names the room,
  as the Cube's does once the device took the set group radiogram (0x22).
- An `m:` the fake can read, its blocks since `00`,
  is the room and device list of every greeting after it, as a Cube keeps it.

#### Memory slots and clock

`-free-slots 50` makes the S replies and the greeting's H line say 50 free memory slots,
a Cube that holds no radiogram.
Without it the S replies say `0x31`, one radiogram pending,
and the H line says the greeting's own.
A `serve` with its periodic refresh on therefore reconnects,
two minutes after a write, to read the budget.

`-clock` keeps the H line's date and time at this computer's time
in the Cube's own time zone, as a Cube whose clock is right.
Without it they are the greeting's own,
which `serve` finds off and warns of once (it checks a Cube's clock at each greeting).

#### Commands it carries out

The fake carries out the radio commands it acknowledges, as the devices do:

- a setpoint or mode (for a room command, to every thermostat of the room);
- a boost, which ends by itself after the device's boost time (`-boost-for` shortens it);
- a day's programme, the preset temperatures and the valve settings;
- the key lock and a wall thermostat's display;
- the device's group: set group (0x22) names its room in the device's C line,
  and remove group (0x23) clears it where it names the room the C line names.
  A device refuses one naming another room and is flagged with it,
  as the test Cube showed (docs/cube-protocol.md).

The device list and the C lines show the change, also in a new connection's greeting.

- An `r:` clears the communication error of the devices it lists,
  with or without `-apply`.
  It keeps the type of the radiogram that failed,
  as the Cube does (docs/cube-protocol.md).
- `-apply-after 30s` applies each command that long after the S reply,
  as a device confirms it after its wakeup.
- `-apply=false` acknowledges only.

#### Control over HTTP

`-control 127.0.0.1:62911` serves a control over HTTP, on loopback only,
for tests that drive the fake from outside.

| Request | Effect |
|---|---|
| `PUT /devices/<rf>/state` | sets a device's state from JSON |
| `POST /devices/<rf>/remove` | takes a device out of its room's lists |
| `POST /devices/<rf>/restore` | brings it back |
| `GET /devices` | gives the device list |
| `POST /drop` | makes the clients connect again and read the greeting |
| `POST /reset` | puts the fake back as it started and drops the clients |
| `POST /silent` | pulls the Cube's cable: the fake keeps its connections and holds every line |
| `DELETE /silent` | puts the cable back |
| `POST /release` | forgets a dead session (below) |
| `PUT /duty` | sets the duty cycle reported, from JSON `{"duty": n}`, 0 to 100 |
| `GET /connections` | counts the connections so far and open now, and the restarts; says whether a dead session is held, and until when |

The state's JSON is such as `{"actual_temp": 18.5, "battery_low": true}`.
It takes also `mode`, `setpoint`, `valve_pct`, `window_open`, `error`, `link_error`,
`panel_locked`, and `reported: false` for a device the Cube holds no state for.

After `/reset` the clients read the greeting's devices, states, rooms and M lines anew.
No `-pair` device has joined, nothing is silent,
and nothing acknowledged before the reset is applied after it.

#### One client at a time

`-single-client` serves one client at a time, as the Cube does.
While a client is connected, another client's dial times out on Linux;
elsewhere its connection is closed at once.

A client that leaves while the fake is silent is a session whose end the outage lost.
The fake holds it for `-hold-dead`
(41 minutes by default, as a Cube did on 2026-11-13)
and refuses every client meanwhile.
`POST /release` ends that,
as does an `R` to `-discovery`, which restarts the fake.

See also: [Testing](../testing.md).
