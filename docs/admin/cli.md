# Command line

The commands of `massimo`, the server's store and its users among them;
`serve` and `restart` are described in [Running the server](server.md),
`tls` in [HTTPS and the listener](https.md),
`config` in [Configuration](configuration.md),
and `install` in
[docs/install/linux.md](../install/linux.md#install-with-massimo-install),
`update` in [docs/admin/updates.md](updates.md).

## Overview

`massimo help` lists the commands,
and `massimo help <command>`, or `-h` after a command, says what one takes.

<!-- BEGIN GENERATED overview - do not edit; run "make cli-docs" -->
| Command | What it does | Acts on | Described |
|---|---|---|---|
| `massimo decode` | Decode Cube protocol lines and print them as JSON. | nothing | [below](#massimo-decode) |
| `massimo cube` | The commands for a Cube; without one of them, protocol lines sent to a Cube. | a Cube | [below](#commands-for-a-cube-massimo-cube) |
| `massimo cube send` | Send protocol lines to a Cube over the LAN and print the replies. | a Cube | [below](#massimo-cube-send) |
| `massimo cube status` | Show every device of a Cube, its state and which rooms accept commands. | a Cube | [below](#massimo-cube-status) |
| `massimo cube watch` | Stay connected to a Cube and print state changes. | a Cube | [below](#massimo-cube-watch) |
| `massimo cube backup` | Save a Cube's configuration to a JSON or YAML file. | a Cube | [below](#massimo-cube-backup) |
| `massimo cube restore` | Write a backup back to a Cube, only the differences. | a Cube | [below](#massimo-cube-restore) |
| `massimo cube network` | Show or set a Cube's network configuration, or restart the Cube. | a Cube | [below](#massimo-cube-network) |
| `massimo fakecube` | Behave like a Cube on the LAN, with recorded data. | this computer | [below](#massimo-fakecube) |
| `massimo discover` | List the Cubes and the Massimo servers on the local network. | the LAN | [below](#massimo-discover) |
| `massimo config` | Show the settings in effect, with secrets redacted. | this computer | [Configuration](configuration.md) |
| `massimo serve` | Keep the Cubes connected, serve the web UI and the API and answer as a Cube. | a Cube, the server's store, the LAN | [Running the server](server.md) |
| `massimo legacy` | Run the original MAX! software with filtered output. | this computer | [Original software](server.md#original-software) |
| `massimo store` | Back up, restore, migrate and describe the server's store. | the server's store | [below](#the-servers-store-massimo-store) |
| `massimo store backup` | Write a plain copy of the store to a file, or make a server backup now. | the server's store, the running service | [below](#massimo-store-backup) |
| `massimo store backups` | List the server backups and their copies. | the server's store, the running service | [below](#massimo-store-backups) |
| `massimo store push` | Copy a server backup to a target. | the server's store, the running service | [below](#massimo-store-push) |
| `massimo store pull` | Fetch a target's copy of a server backup. | the server's store, the running service | [below](#massimo-store-pull) |
| `massimo store restore` | Restore scopes of a server backup. | the server's store, the running service | [below](#massimo-store-restore) |
| `massimo store migrate` | Create the store or apply its pending migrations. | the server's store | [below](#massimo-store-migrate) |
| `massimo store info` | Print the store's schema version, node and row counts. | the server's store | [below](#massimo-store-info) |
| `massimo store downgrade` | Take the store back to an older schema version. | the server's store | [below](#massimo-store-downgrade) |
| `massimo store new-key` | Give the box a new key file in the place of a stolen one. | the server's store | [below](#massimo-store-new-key) |
| `massimo store keygen` | Make a key for the server's backups. | this computer | [below](#massimo-store-keygen) |
| `massimo store inspect` | Show a server backup's manifest and signature. | this computer | [below](#massimo-store-inspect) |
| `massimo store decrypt` | Open a server backup into a directory. | this computer | [below](#massimo-store-decrypt) |
| `massimo tls` | The certificates of the server: show them, or make new ones. | this computer | [HTTPS and the listener](https.md) |
| `massimo tls show` | Show the certificates the server presents. | this computer | [HTTPS and the listener](https.md) |
| `massimo tls self-signed` | Make a new server certificate. | this computer | [HTTPS and the listener](https.md) |
| `massimo tls ca` | Write or renew the box's CA certificate. | this computer | [HTTPS and the listener](https.md) |
| `massimo link` | Print the link that adds this server to the Android app. | the server's store | [below](#massimo-link) |
| `massimo user` | Manage the users of the server's store. | the server's store | [below](#users-massimo-user) |
| `massimo user add` | Create a user. | the server's store | [below](#massimo-user-add) |
| `massimo user list` | List the users. | the server's store | [below](#massimo-user-list) |
| `massimo user passwd` | Set a user's password, or print a one-time code in its place. | the server's store | [below](#massimo-user-passwd) |
| `massimo user rename` | Rename a user. | the server's store | [below](#massimo-user-rename) |
| `massimo user disable` | Refuse a user everything, keeping its rows. | the server's store | [below](#massimo-user-disable) |
| `massimo user enable` | Let a disabled user in again. | the server's store | [below](#massimo-user-enable) |
| `massimo user totp` | Take a user's second factor away, or make a one-time code. | the server's store | [below](#massimo-user-totp) |
| `massimo user token` | Create an API key for a user. | the server's store | [below](#massimo-user-token) |
| `massimo user tokens` | List a user's sessions and API keys. | the server's store | [below](#massimo-user-tokens) |
| `massimo user revoke` | Revoke a user's sessions and API keys. | the server's store | [below](#massimo-user-revoke) |
| `massimo user end-sessions` | End every user's sessions. | the server's store | [below](#massimo-user-end-sessions) |
| `massimo user remove-passwords` | Remove every user's password. | the server's store | [below](#massimo-user-remove-passwords) |
| `massimo user end-keys` | End every session, password and API key. | the server's store | [below](#massimo-user-end-keys) |
| `massimo user added` | List what was added or changed since a time. | the server's store | [below](#massimo-user-added) |
| `massimo maintenance` | Shut the running server's API and keep its Cubes, and open it again. | the server's store, the running service | [below](#maintenance-mode-massimo-maintenance) |
| `massimo maintenance on` | Turn maintenance mode on. | the server's store, the running service | [below](#massimo-maintenance-on) |
| `massimo maintenance off` | Turn maintenance mode off. | the server's store, the running service | [below](#massimo-maintenance-off) |
| `massimo maintenance status` | Say whether maintenance mode is on. | the server's store | [below](#massimo-maintenance-status) |
| `massimo install` | Install `massimo serve` as a service, update it or remove it. | this computer, the running service | [Linux: massimo install](../install/linux.md#install-with-massimo-install) |
| `massimo update` | Install the newest signed release. | this computer, the running service | [Updates](updates.md) |
| `massimo restart` | Restart the installed server. | the running service | [Running the server](server.md) |
| `massimo credits` | List what a build includes with each licence. | nothing | [below](#massimo-credits) |
| `massimo version` | Print the version. | nothing | [below](#massimo-version-and-massimo-help) |
| `massimo help` | List the commands, or print a command's usage. | nothing | [below](#massimo-version-and-massimo-help) |
<!-- END GENERATED -->

## Global options

These options stand before the command: `massimo -sn <serial> cube status`.
`-env` and `-no-env` exclude each other, as `-direct` and `-no-direct` do.
The settings they refer to are in [Configuration](configuration.md).

<!-- BEGIN GENERATED global options - do not edit; run "make cli-docs" -->
| Option | Value | Default | Meaning |
|---|---|---|---|
| `-env` | `file` | `MASSIMO_ENV_FILE`, else `.env` in the current directory; the service user's `/etc/massimo/env` | read the settings from this file |
| `-no-env` |  |  | read no settings file |
| `-data` | `dir` | `MASSIMO_DATA`, else the service user's `/var/lib/massimo`, else the current directory | the data directory, where the store is |
| `-sn` | `serial` | `MASSIMO_CUBE_SN` | the Cube to use, by its serial number |
| `-log-level` | `level` | `MASSIMO_LOG_LEVEL`, else `info` | the level the commands log at: debug, info, warn or error |
| `-show-hidden` (older names `-show-ghosts`, `-no-ignore`) |  |  | show and touch the hidden devices for this run |
| `-direct` |  |  | connect to the Cube itself, not to a running serve's proxy |
| `-no-direct` |  |  | fail where the proxy does not answer, instead of connecting to the Cube |
<!-- END GENERATED -->

## Older names

These older names do what the new ones do, flags included,
and say so in a line on standard error;
they are removed in 0.23:

<!-- BEGIN GENERATED older names - do not edit; run "make cli-docs" -->
| Older name | Name | Removed in |
|---|---|---|
| `massimo status` | `massimo cube status` | 0.23 |
| `massimo watch` | `massimo cube watch` | 0.23 |
| `massimo backup` | `massimo cube backup` | 0.23 |
| `massimo restore` | `massimo cube restore` | 0.23 |
| `massimo netconfig` | `massimo cube network` | 0.23 |
<!-- END GENERATED -->

## Commands for a Cube: `massimo cube`

<!-- BEGIN GENERATED command cube - do not edit; run "make cli-docs" -->
The commands for a Cube; without one of them, protocol lines sent to a Cube.

```text
massimo cube -addr <ip> [flags] [line ...]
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
massimo cube send -addr <ip> [flags] [line ...]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-addr` | `host[:port]` |  | Cube address, host[:port] (default port 62910) |
| `-portal` | `seconds` |  | 'on', 'off' or a number of seconds: control the Cube's own portal polling (sends the i: command) |
| `-quiet` |  |  | do not print the greeting |
| `-sn` | `serial` |  | serial number of the Cube to use (default MASSIMO_CUBE_SN) |
| `-wait` | `duration` | `2s` | how long to wait for replies after each command |
<!-- END GENERATED -->

`cube send` connects to the Cube, prints its greeting,
then sends each argument as one protocol line and prints the replies,
and closes the session.
It is meant for experiments, not for continuous operation.
A line that is no protocol line ends the command and is not sent;
the lines before it have been sent by then.
The lines are described in [The Cube protocol](../cube-protocol.md).
What the Cube acknowledges is not what a device has done:
a device confirms a command only later, after it wakes up.

```bash
massimo cube send -addr <cube-ip> l:
```

See also: [`cube status`](#massimo-cube-status).

### `massimo cube status`

<!-- BEGIN GENERATED command cube status - do not edit; run "make cli-docs" -->
Show every device of a Cube, its state and which rooms accept commands.

```text
massimo cube status [-addr <ip>] [-json]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-addr` | `host[:port]` |  | Cube address, host[:port] |
| `-json` |  |  | print JSON instead of a table |
| `-sn` | `serial` |  | serial number of the Cube to use (default MASSIMO_CUBE_SN) |
<!-- END GENERATED -->

`cube status` lists every device the Cube knows, grouped by room,
with its last state and whether the Cube holds state for it at all:
after a Cube restart every device is "not reported" until it transmits again,
window contacts only on a window change,
and the Cube discards room commands while a room has such a member,
so the room is marked not ready (`-json` for machines).
A device's communication error shows as `ERROR`,
with the type of the radiogram that failed, `ERROR(TimeInformation)`.

```bash
massimo cube status
```

See also: [`cube watch`](#massimo-cube-watch).

### `massimo cube watch`

<!-- BEGIN GENERATED command cube watch - do not edit; run "make cli-docs" -->
Stay connected to a Cube and print state changes.

```text
massimo cube watch -addr <ip> [-poll 10s]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-addr` | `host[:port]` |  | Cube address, host[:port] |
| `-poll` | `duration` | `10s` | device list poll interval, as serve's default (0 = never) |
| `-sn` | `serial` |  | serial number of the Cube to use (default MASSIMO_CUBE_SN) |
<!-- END GENERATED -->

`cube watch` prints state changes as they happen.

```bash
massimo cube watch -addr <cube-ip>
```

See also: [`cube status`](#massimo-cube-status).

### `massimo cube backup`

<!-- BEGIN GENERATED command cube backup - do not edit; run "make cli-docs" -->
Save a Cube's configuration to a JSON or YAML file.

```text
massimo cube backup -addr <ip> [-out file]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-addr` | `host[:port]` |  | Cube address, host[:port] |
| `-out` | `file` |  | output file; .yaml/.yml writes YAML, anything else JSON (default: massimo-backup-&lt;serial&gt;-&lt;time&gt;.json) |
| `-sn` | `serial` |  | serial number of the Cube to use (default MASSIMO_CUBE_SN) |
| `-yaml` |  |  | write YAML instead of JSON when -out is not given |
<!-- END GENERATED -->

`cube backup` saves rooms, device names, thermostat settings, week programs,
NTP servers and time zone rules, together with the raw protocol lines,
as JSON or YAML.

```bash
massimo cube backup -addr <cube-ip> [-out backup.yaml]
```

See also: [`cube restore`](#massimo-cube-restore);
[Backup and restore](backup.md) for the server's own backups.

### `massimo cube restore`

<!-- BEGIN GENERATED command cube restore - do not edit; run "make cli-docs" -->
Write a backup back to a Cube, only the differences.

```text
massimo cube restore -addr <ip> -from <file> [-dry-run] [-yes] [-portal] [-state] [-skip groups]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-addr` | `host[:port]` |  | Cube address, host[:port] |
| `-dry-run` |  |  | only print what would be sent |
| `-from` | `file` |  | backup file (JSON or YAML) |
| `-gap` | `duration` | `200ms` | pause between commands |
| `-portal` |  |  | also restore the portal URL and whether the Cube polls it |
| `-skip` | `groups` |  | comma-separated groups to leave alone: names, settings, programs, clock |
| `-sn` | `serial` |  | serial number of the Cube to use (default MASSIMO_CUBE_SN) |
| `-state` |  |  | also re-apply each thermostat's mode and setpoint from the backup's state section |
| `-yes` |  |  | do not ask before sending |
<!-- END GENERATED -->

#### What a restore writes

`cube restore` compares a backup (which may be edited by hand) with the Cube
and shows what would be written;
without `-dry-run` it asks and then sends only the differences,
respecting the radio duty cycle.

Each device's live state (mode, setpoint, measured temperature,
valve) is in the file for information;
`-state` re-applies mode and setpoint too.
Pairing cannot be restored over the LAN:
devices missing from the Cube are listed,
and the restore can be repeated after they have been paired again.

#### When a change shows

A device shows a changed setting or week program only minutes later,
and the command does not know what a running server has on its way:
after a change, run it again a few minutes later,
or restore in the web UI, which counts such changes.

```bash
massimo cube restore -addr <cube-ip> -from backup.yaml -dry-run
```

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
| `-addr` | `host[:port]` |  | the Cube's address, host[:port] (port 23272); with -broadcast the target to send to (default 255.255.255.255) |
| `-broadcast` |  |  | send the write as a broadcast carrying the serial (-sn), without reading first: the recovery for a Cube on a wrong address |
| `-dhcp` |  |  | write DHCP on, keeping the addresses as read |
| `-dns` | `servers` |  | one or two DNS servers for -static, comma separated (default: as read) |
| `-dry-run` |  |  | print the C frame as hex and send nothing |
| `-encryption` |  |  | with -broadcast and no answer to the read, send the encryption flag on (otherwise off); a flag that was read is always copied |
| `-gateway` | `address` |  | the address of the gateway, for -static |
| `-json` |  |  | print JSON instead of text |
| `-netmask` | `mask` |  | the netmask for -static, a mask such as 255.255.255.0 |
| `-reboot` |  |  | restart the Cube (R), which drops the radiograms it has not delivered; with -addr, or -sn and -broadcast |
| `-sn` | `serial` |  | serial number of the Cube to use (default MASSIMO_CUBE_SN) |
| `-static` | `address` |  | write this static IPv4 address, DHCP off (needs -gateway and -netmask) |
| `-yes` |  |  | write without asking |
<!-- END GENERATED -->

#### Reading

`cube network` reads a Cube's network configuration over UDP 23272 (`-json` too):
the addresses in use, and the stored static configuration,
which with DHCP on is only the fallback.

```bash
massimo cube network -addr <cube-ip>
```

#### Writing

It writes a static address with DHCP off, or DHCP on.
A write shows the current and the new values and asks first (`-yes` skips that),
checks that the ip and the gateway lie in the netmask's subnet,
keeps the Cube's encryption flag as read,
and re-reads the result after the Cube's restart (a static address applies at
once and is followed by a restart, as the original software does;
DHCP makes the Cube restart by itself);
`-dry-run` prints the frame and sends nothing.

```bash
massimo cube network -addr <cube-ip> -static <ip> -gateway <gw> -netmask <mask> [-dns <a>[,<b>]]
massimo cube network -addr <cube-ip> -dhcp
```

#### A Cube on a wrong address

A wrong configuration strands the Cube on an address nothing can reach.
The way back is `cube network -sn <serial> -broadcast -dhcp`,
broadcasts that only the Cube with that serial takes:
it reads the stored configuration first and changes only the DHCP flag, or,
when the read gets no answer, sends zeros for the addresses,
which loses the stored fallback (192.168.0.222/16 from the factory) without restoring it;
a Cube that moved networks may need a power cycle.

```bash
massimo cube network -sn <serial> -broadcast -dhcp
```

#### Restarting the Cube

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

```bash
massimo cube network -addr <cube-ip> [-sn <serial>] -reboot
```

See also: [`discover`](#massimo-discover).

### `massimo discover`

<!-- BEGIN GENERATED command discover - do not edit; run "make cli-docs" -->
List the Cubes and the Massimo servers on the local network.

```text
massimo discover [-wait 3s] [-json] [-addr ip,ip]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-addr` | `IPs` |  | comma-separated IPs to ask directly instead of broadcasting |
| `-json` |  |  | print JSON instead of the tables: an object with the cubes and the servers |
| `-wait` | `duration` | `3s` | how long to wait for answers |
<!-- END GENERATED -->

`discover` lists the Cubes on the LAN (serial, IP, MAC, RF address, firmware,
the gateway it uses, and whether the Cube takes its address by DHCP or has a
static one) via the UDP broadcast the original software uses,
marking `proxy` a massimo serve that answers as a Cube:
it answers neither `N` nor `c`, and its MAC is not eQ-3's `00:1a:22`
or its address is an announced server's,
and then the massimo servers that announce themselves by mDNS (name, address,
TLS, version, node; `-json` prints both lists);
it needs UDP port 23272 and a real LAN interface (not WSL 2).

```bash
massimo discover
```

See also: [`cube network`](#massimo-cube-network).

## The server's store: `massimo store`

<!-- BEGIN GENERATED command store - do not edit; run "make cli-docs" -->
Back up, restore, migrate and describe the server's store.

```text
massimo [-data <dir>] store <command> [options] [args]
```
<!-- END GENERATED -->

The store is `massimo.db` in the data directory,
in which `serve` keeps the Cubes and the server's settings.
Run as the service user they act on the service's store from any directory,
for example `sudo -u _massimo massimo store info`.

The server's backups are encrypted zips of the store and the files beside it.
`serve` makes such a backup each night at 03:30 (the setting `serverbackup.time`)
once the owner has given a key, copies it to its targets
(`backups/` in the data directory at first) and keeps each target's retention.
A night's backup missed while `serve` was down is made five minutes after its start,
but with `-backup-catch-up=false`, which leaves it to the next night,
as the UI tests' servers do, whose fresh store has missed every run.
Every update first takes one to the local targets, kept 30 days:
the web UI's, the night's and `massimo update`'s, which `-no-backup` skips.
The details are in docs/store.md, "Server backups",
and the API's in docs/api-v1.md, "Server backups".

#### Through the running serve

`store backup` without a file, `store backups`, `store push`, `store pull`
and `store restore` go through this box's running `serve`,
with `MASSIMO_API_TOKEN`,
found by the address it publishes in the data directory (`serve.api`)
and proved by its node, and act on the store otherwise,
one job at a time with serve's; a restore through `serve` restarts it.

### `massimo store backup`

<!-- BEGIN GENERATED command store backup - do not edit; run "make cli-docs" -->
Write a plain copy of the store to a file, or make a server backup now.

```text
massimo [-data <dir>] store backup <file>
massimo [-data <dir>] store backup [-target <name>] [-label <text>]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-label` | `text` |  | a text that labels the server backup, in plain in its manifest |
| `-target` | `name` |  | the target to copy the server backup to alone, by its name |
<!-- END GENERATED -->

`massimo store backup <file>` writes a consistent copy of the store,
also while `serve` runs (copying `massimo.db` alone can miss the last writes,
which are in `massimo.db-wal` until a checkpoint,
at the latest at a clean stop).
The copy holds the database alone:
`identity.key` beside it is kept with it,
since without it no password of `auth_version` 2 signs in
and no sign-in provider's client secret opens (docs/admin/updates.md,
"The store").

`store backup` without a file makes a server backup now,
`-target <name>` to that target alone and `-label <text>` in plain in its manifest.

```bash
massimo store backup copy.db
massimo store backup -label "before the change"
```

See also: [`store restore`](#massimo-store-restore),
[Backup and restore](backup.md).

### `massimo store backups`

<!-- BEGIN GENERATED command store backups - do not edit; run "make cli-docs" -->
List the server backups and their copies.

```text
massimo [-data <dir>] store backups
```
<!-- END GENERATED -->

`store backups` lists the server backups with their copies.

```bash
massimo store backups
```

See also: [`store push`](#massimo-store-push).

### `massimo store push`

<!-- BEGIN GENERATED command store push - do not edit; run "make cli-docs" -->
Copy a server backup to a target.

```text
massimo [-data <dir>] store push <id> <target>
```
<!-- END GENERATED -->

`store push <id> <target>` copies a server backup to a target.
The id is the one `store backups` lists.

```bash
massimo store push <id> <target>
```

See also: [`store pull`](#massimo-store-pull).

### `massimo store pull`

<!-- BEGIN GENERATED command store pull - do not edit; run "make cli-docs" -->
Fetch a target's copy of a server backup.

```text
massimo [-data <dir>] store pull <id> <target>
```
<!-- END GENERATED -->

`store pull <id> <target>` fetches a target's copy to the local target,
where it stays until it is deleted.

```bash
massimo store pull <id> <target>
```

See also: [`store push`](#massimo-store-push).

### `massimo store restore`

<!-- BEGIN GENERATED command store restore - do not edit; run "make cli-docs" -->
Restore scopes of a server backup.

```text
massimo [-data <dir>] store restore <file|id> -scope <list> -key <file> [-identity] [-identity-key <file>] [-env] [-tls] [-plan] [-force]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-env` |  |  | put the backup's env file where serve reads its own |
| `-force` |  |  | restore the accounts of a backup from before the box's key, once their list is confirmed |
| `-identity` |  |  | take the backup's node id and tenant id |
| `-identity-key` | `file` |  | the key file (identity.key) of the box the backup is of, for a backup that holds none |
| `-key` | `file` |  | the key file that opens the backup |
| `-plan` |  |  | print what the restore would do, and change nothing |
| `-scope` | `scopes` |  | the scopes, separated by commas: settings, users, integrations, cubes, cube:&lt;serial&gt;, history, all |
| `-tls` |  |  | put the backup's TLS files where serve keeps its own |
<!-- END GENERATED -->

#### What is restored

`store restore <file|id> -scope users,cube:KEQ0000000 -key key.txt` restores the
scopes named (`settings`, `users`, `integrations`, `cubes` or `cube:<serial>`,
`history`, `all`), each replaced whole,
a pinned backup of the store taken first;
`-identity` takes the backup's `node.id` and `tenant.id`,
`-identity-key <file>` names the key file of a backup that holds none
(the server's backups hold it only with `-key-in-backups`,
`MASSIMO_KEY_IN_BACKUPS=on`,
and the one taken before such a restore; docs/store.md, "The key file"),
`-env` its env file and `-tls` its TLS files,
each file replaced kept beside as `<name>.before-restore`
(but for the key of the server's own certificate);
`-plan` prints what it would do and changes nothing.
The key is read into memory and written nowhere.

#### A new box

A new box, without a regular user or a key, takes no backup of itself first
and says so on standard error;
through its open `serve` it takes a file and every scope, `-scope all`
(["Moving to a new box"](backup.md#moving-to-a-new-box)).
On the store, without a `serve`, the restore needs the store alone:
stop the service first.

```bash
massimo store restore <id> -scope users -key key.txt -plan
```

See also: [`store keygen`](#massimo-store-keygen),
[`store decrypt`](#massimo-store-decrypt).

### `massimo store migrate`

<!-- BEGIN GENERATED command store migrate - do not edit; run "make cli-docs" -->
Create the store or apply its pending migrations.

```text
massimo [-data <dir>] store migrate
```
<!-- END GENERATED -->

`store migrate` creates or migrates the store without starting `serve`.

```bash
sudo -u _massimo massimo store migrate
```

See also: [`store downgrade`](#massimo-store-downgrade).

### `massimo store info`

<!-- BEGIN GENERATED command store info - do not edit; run "make cli-docs" -->
Print the store's schema version, node and row counts.

```text
massimo [-data <dir>] store info
```
<!-- END GENERATED -->

`store info` prints the store's schema version,
node and row counts (also in the web UI, ☰ → System info → Store,
as `massimo config`'s settings are under Settings in effect,
secrets and the values of unknown names left out).

```bash
sudo -u _massimo massimo store info
```

See also: [`store migrate`](#massimo-store-migrate).

### `massimo store downgrade`

<!-- BEGIN GENERATED command store downgrade - do not edit; run "make cli-docs" -->
Take the store back to an older schema version.

```text
massimo [-data <dir>] store downgrade -to <version>
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-to` | `version` |  | the schema version of the binary to go back to |
<!-- END GENERATED -->

`store downgrade -to <version>` takes the store back to what a binary for that
schema version opens (its `store info` says "this binary: N"),
for going back to an older release after a migration it cannot read:
run with the newer binary and the service stopped,
it undoes the newer migrations by their down parts,
and leaves the file as it was as `massimo.db.before-downgrade-<version>` (docs/store.md,
"Migrations").
`update`'s rollback does it by itself.

```bash
massimo store downgrade -to <version>
```

See also: [`store info`](#massimo-store-info), [Updates](updates.md).

### `massimo store new-key`

<!-- BEGIN GENERATED command store new-key - do not edit; run "make cli-docs" -->
Give the box a new key file in the place of a stolen one.

```text
massimo [-data <dir>] store new-key [-yes]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-yes` |  |  | do not ask before the change |
<!-- END GENERATED -->

`store new-key` gives the box a new key file in the place of a stolen one
(["A stolen key"](backup.md#a-stolen-key)).

```bash
massimo store new-key
```

See also: [`store keygen`](#massimo-store-keygen).

### `massimo store keygen`

<!-- BEGIN GENERATED command store keygen - do not edit; run "make cli-docs" -->
Make a key for the server's backups.

```text
massimo [-data <dir>] store keygen -kind pq|classic [-out <file>]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-kind` | `kind` |  | the kind: pq (post-quantum) or classic (X25519) |
| `-out` | `file` |  | the file for the secret key, mode 0600; standard output without |
<!-- END GENERATED -->

`store keygen -kind pq` or `-kind classic` makes a key for the server's backups.
The kind has no default, and the two are not mixed:
`pq` is post-quantum, `age1pq1…` and about 2000 characters long;
`classic` is X25519, `age1…`, and goes beside an `ssh-ed25519` key.
With `-out key.txt` the secret key goes to that file, mode 0600, never over one,
and the public key the server takes is printed;
without, the secret key goes to standard output.

```bash
massimo store keygen -kind pq -out key.txt
```

See also: [`store decrypt`](#massimo-store-decrypt).

### `massimo store inspect`

<!-- BEGIN GENERATED command store inspect - do not edit; run "make cli-docs" -->
Show a server backup's manifest and signature.

```text
massimo [-data <dir>] store inspect <file>
```
<!-- END GENERATED -->

`store inspect <file>` prints a backup's manifest, which box signed it
and whether its payload is intact, without the key.

```bash
massimo store inspect <file>
```

See also: [`store decrypt`](#massimo-store-decrypt).

### `massimo store decrypt`

<!-- BEGIN GENERATED command store decrypt - do not edit; run "make cli-docs" -->
Open a server backup into a directory.

```text
massimo [-data <dir>] store decrypt <file> -key <file> -out <dir>
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-key` | `file` |  | the secret key's file |
| `-out` | `dir` |  | the dir to write into, empty or new |
<!-- END GENERATED -->

`store decrypt <file> -key key.txt -out <dir>` opens it into an empty directory,
as `age -d -i key.txt` does with its `payload.age`,
and says which box made it.

```bash
massimo store decrypt <file> -key key.txt -out <dir>
```

See also: [`store inspect`](#massimo-store-inspect),
[`store keygen`](#massimo-store-keygen).

## Maintenance mode: `massimo maintenance`

<!-- BEGIN GENERATED command maintenance - do not edit; run "make cli-docs" -->
Shut the running server's API and keep its Cubes, and open it again.

```text
massimo [-data <dir>] maintenance <command> [options]
```
<!-- END GENERATED -->

The mode is kept in `serve`'s store:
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
| `-proxies` | `keep` |  | keep: the proxies and discovery stay open |
| `-user` | `name` |  | the name of the user the maintenance key lets in |
<!-- END GENERATED -->

`massimo maintenance on` shuts the running server's API and keeps its Cubes,
for when somebody may hold a way in.
`on` prints a maintenance key, this once, for one user
(`-user <name>`, else the first enabled owner),
and `-proxies keep` leaves the Cube proxies and discovery open.

```bash
massimo maintenance on
```

See also: [`maintenance off`](#massimo-maintenance-off),
[`user added`](#massimo-user-added).

### `massimo maintenance off`

<!-- BEGIN GENERATED command maintenance off - do not edit; run "make cli-docs" -->
Turn maintenance mode off.

```text
massimo [-data <dir>] maintenance off
```
<!-- END GENERATED -->

`massimo maintenance off` opens the API again.

```bash
massimo maintenance off
```

See also: [`maintenance on`](#massimo-maintenance-on).

### `massimo maintenance status`

<!-- BEGIN GENERATED command maintenance status - do not edit; run "make cli-docs" -->
Say whether maintenance mode is on.

```text
massimo [-data <dir>] maintenance status
```
<!-- END GENERATED -->

`massimo maintenance status` says whether the mode is on,
since when and by whom.

```bash
massimo maintenance status
```

See also: [`maintenance on`](#massimo-maintenance-on).

## Users: `massimo user`

<!-- BEGIN GENERATED command user - do not edit; run "make cli-docs" -->
Manage the users of the server's store.

```text
massimo [-data <dir>] user <command> [options] [args]
```
<!-- END GENERATED -->

`massimo user` manages the users of the store from the box (docs/api-v1.md,
"Authentication").
With `MASSIMO_API_TOKEN` set, the first start of `serve` creates the user
`owner` with the token as its API key, so the token keeps working;
without it, the first owner is created with `user add <name> -role owner`
or with the form the web UI offers on the local network while there are no users.
The first regular user, made either way, whatever role `user add` gives it,
or from the token,
closes the open server and is told what was set up before it and still works,
where anything was: `user add` prints it on a second line,
a part for each list
(`still in effect from before this user: 1 integration (Kitchen); roles added or changed: viewer; check them in System settings`), the web UI in its toast, and the log keeps it as a warning until it is marked seen (docs/api-v1.md, "Authentication").

The audit records what it did with the remote `cli`,
and the log a change line of each, by the command line (docs/ui.md, "Log").

#### Which store

It opens the store beside a running `serve`;
run as the service user it acts on the service's,
for example `sudo -u _massimo massimo user add anna -role operator`.
Run by anyone else without `-data` or `MASSIMO_DATA`,
it uses a store in the current directory and creates none there:
it refuses, and names the service's command where the service is installed,
since a store of its own would be nobody's and `serve` would never see the change;
`store migrate` refuses the same.
Each change ends its line with the store it was written to,
and a store other than the service's draws a warning on the box that runs the service.

#### Passwords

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
| `-code` |  |  | a one-time code in place of a password |
| `-display-name` | `name` |  | the name shown |
| `-expires` | `time` |  | the end of a guest, an RFC 3339 time |
| `-no-password` |  |  | a user that logs in with keys only |
| `-password-stdin` |  |  | read the password from standard input |
| `-role` | `role` | `viewer` | the user's role |
<!-- END GENERATED -->

`user add <name> -role operator` asks for the password twice (`-no-password` for
a user with keys only,
`-password-stdin` to read it from standard input for scripts,
`-expires <RFC 3339>` for a guest's end,
`-code` to print a one-time code, good once for 7 days,
with which the user signs in and chooses a password).

```bash
sudo -u _massimo massimo user add anna -role operator
```

See also: [Passwords](#passwords), [`user token`](#massimo-user-token).

### `massimo user list`

<!-- BEGIN GENERATED command user list - do not edit; run "make cli-docs" -->
List the users.

```text
massimo [-data <dir>] user list
```
<!-- END GENERATED -->

`user list` shows each user as the page does (SHOWN AS:
an integration's user by the chain "<the integration's name> › <its display name>",
with ", as <login name>" where it is linked).

```bash
massimo user list
```

See also: [`user tokens`](#massimo-user-tokens).

### `massimo user passwd`

<!-- BEGIN GENERATED command user passwd - do not edit; run "make cli-docs" -->
Set a user's password, or print a one-time code in its place.

```text
massimo [-data <dir>] user passwd <name> [-password-stdin | -code]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-code` |  |  | a one-time code in place of the password |
| `-password-stdin` |  |  | read the password from standard input |
<!-- END GENERATED -->

`user passwd <name>` sets a user's password
(with `-code` the password is removed and a one-time code is printed,
as with `user add -code`).

```bash
massimo user passwd <name>
```

See also: [Passwords](#passwords).

### `massimo user rename`

<!-- BEGIN GENERATED command user rename - do not edit; run "make cli-docs" -->
Rename a user.

```text
massimo [-data <dir>] user rename <name> <new name> [-no-password | -password-stdin]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-no-password` |  |  | leave the user with API keys only |
| `-password-stdin` |  |  | read the new password from standard input |
<!-- END GENERATED -->

`user rename <name> <new name>` renames a user,
and asks for the password again since it goes with the name (`-no-password` to
leave the user with its keys).

```bash
massimo user rename <name> <new name>
```

See also: [Passwords](#passwords).

### `massimo user disable`

<!-- BEGIN GENERATED command user disable - do not edit; run "make cli-docs" -->
Refuse a user everything, keeping its rows.

```text
massimo [-data <dir>] user disable <name>
```
<!-- END GENERATED -->

`user disable <name>` refuses the user everything.

```bash
massimo user disable <name>
```

See also: [`user enable`](#massimo-user-enable).

### `massimo user enable`

<!-- BEGIN GENERATED command user enable - do not edit; run "make cli-docs" -->
Let a disabled user in again.

```text
massimo [-data <dir>] user enable <name>
```
<!-- END GENERATED -->

`user enable <name>` lets the user in again.

```bash
massimo user enable <name>
```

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
| `-revoke-keys` |  |  | with off: revoke the user's API keys too |
<!-- END GENERATED -->

`user totp <name> off` takes the user's second factor away and ends its
sessions, for a user who lost the phone and the recovery codes;
it prints a one-time code, good once for 7 days,
which the next sign-in asks beside the password, and lists the user's API
keys, which keep working unless `-revoke-keys` removes them
(`user list` shows who has a factor or a code;
the web UI tells the user of the reset).
`user totp <name> code` makes a new one-time code for a user without a factor.

```bash
massimo user totp <name> off
```

See also: [`user tokens`](#massimo-user-tokens).

### `massimo user token`

<!-- BEGIN GENERATED command user token - do not edit; run "make cli-docs" -->
Create an API key for a user.

```text
massimo [-data <dir>] user token <name> -label <text>
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-label` | `text` |  | a text saying what the key is for (required) |
<!-- END GENERATED -->

`user token <name> -label Loxone` prints a new API key once.

```bash
massimo user token <name> -label Loxone
```

See also: [`user tokens`](#massimo-user-tokens),
[`user revoke`](#massimo-user-revoke).

### `massimo user tokens`

<!-- BEGIN GENERATED command user tokens - do not edit; run "make cli-docs" -->
List a user's sessions and API keys.

```text
massimo [-data <dir>] user tokens <name>
```
<!-- END GENERATED -->

`user tokens <name>` lists the user's sessions and keys with their ids.

```bash
massimo user tokens <name>
```

See also: [`user revoke`](#massimo-user-revoke).

### `massimo user revoke`

<!-- BEGIN GENERATED command user revoke - do not edit; run "make cli-docs" -->
Revoke a user's sessions and API keys.

```text
massimo [-data <dir>] user revoke <name> [<token id>]
```
<!-- END GENERATED -->

`user revoke <name> [<token id>]` revokes one token or every one,
with the keys a revoked key made and theirs, which it names by id
where they are not among the tokens it names.

```bash
massimo user revoke <name> <token id>
```

See also: [`user tokens`](#massimo-user-tokens).

### `massimo user end-sessions`

<!-- BEGIN GENERATED command user end-sessions - do not edit; run "make cli-docs" -->
End every user's sessions.

```text
massimo [-data <dir>] user end-sessions -all [-yes]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-all` |  |  | for every user |
| `-yes` |  |  | do not ask before the change |
<!-- END GENERATED -->

`massimo user end-sessions -all`, `remove-passwords -all` and `end-keys -all`
end credentials for every user, each with what the ones before it end:
every session, then every password and open one-time code,
then every API key but the settings file's.
Each says what stops working and asks once (`-yes` skips the question),
and the last two print a one-time code for each enabled owner
(["Invalidating for all"](../server.md#invalidating-for-all)).

```bash
massimo user end-sessions -all
```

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
| `-all` |  |  | for every user |
| `-yes` |  |  | do not ask before the change |
<!-- END GENERATED -->

What it ends, and what it prints, is said under
[`user end-sessions`](#massimo-user-end-sessions).

```bash
massimo user remove-passwords -all
```

See also: [`user end-keys`](#massimo-user-end-keys).

### `massimo user end-keys`

<!-- BEGIN GENERATED command user end-keys - do not edit; run "make cli-docs" -->
End every session, password and API key.

```text
massimo [-data <dir>] user end-keys -all [-yes]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-all` |  |  | for every user |
| `-yes` |  |  | do not ask before the change |
<!-- END GENERATED -->

What it ends, and what it prints, is said under
[`user end-sessions`](#massimo-user-end-sessions).

```bash
massimo user end-keys -all
```

See also: [`user added`](#massimo-user-added).

### `massimo user added`

<!-- BEGIN GENERATED command user added - do not edit; run "make cli-docs" -->
List what was added or changed since a time.

```text
massimo [-data <dir>] user added -since <time>
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-since` | `time` |  | an RFC 3339 time, or a date |
<!-- END GENERATED -->

`massimo user added -since <date or RFC 3339 time>` lists
what was added or changed since then, and removes nothing;
["An incident"](../server.md#an-incident) says in which order to use these.

```bash
massimo user added -since 2026-01-02
```

See also: [`maintenance on`](#massimo-maintenance-on).

## Other commands

The portal commands, `portal` (a fake portal server that decrypted what a Cube sends)
and `portal-crypto` (the AES helpers for the Cube's portal encryption),
are gone: the Cube's firmware was not extracted,
so the key from its QR code serves nothing.
They are kept on the branch `archive/portal`.

### `massimo link`

<!-- BEGIN GENERATED command link - do not edit; run "make cli-docs" -->
Print the link that adds this server to the Android app.

```text
massimo link [-no-qr]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-no-qr` |  |  | print the link alone, without its QR code |
<!-- END GENERATED -->

`link`, on the box that runs `serve`, prints the link that adds this server
to the Android app, and on a terminal its QR code, for the first device:
the phone's camera opens it, or it is pasted into the app's Add form,
and no fingerprint is compared.
It reads the store and the settings `serve` runs with
(docs/api-v1.md, "The link");
a box behind a reverse proxy sets `MASSIMO_PUBLIC_URL`
for the link to carry that address,
or, where it is not set, gives its certificate files in `MASSIMO_PROXY_CERTS`,
which name exactly one host,
and `MASSIMO_LAN_ADDRESSES` names the box's addresses
where the server cannot see them.
System info in the web UI and the app's Server info show the same.

```bash
massimo link
massimo link -no-qr
```

See also: [HTTPS and the listener](https.md).

### `massimo credits`

<!-- BEGIN GENERATED command credits - do not edit; run "make cli-docs" -->
List what a build includes with each licence.

```text
massimo credits [<name>]
```
<!-- END GENERATED -->

`credits` lists everything a build of Massimo includes, for any platform,
a line each with its name,
version (Go's and each Go module's the one the binary was built with),
licence and where it comes from,
a module that only another platform's build links with `-` and "Go module,
in another platform's build",
"and others" where its files are under other licences too,
then what an entry includes and the crates those are built with,
whose licence texts, collected for Massimo,
are among its files (the Rust crates in the web UI's OPAQUE client,
`opaque.LICENSE-3RD-PARTY`),
as System info's **Credits and licences** does from the same embedded list;
`credits <name>`, the name as the list prints it, prints that entry's licence,
the text of each of its files with the licence it is known by.
It needs no store, no settings file and no running server;
a name the list does not hold is an error that names `massimo credits`.

```bash
massimo credits
massimo credits preact
```

See also: the web UI's System info.

### `massimo decode`

<!-- BEGIN GENERATED command decode - do not edit; run "make cli-docs" -->
Decode Cube protocol lines and print them as JSON.

```text
massimo decode [file]
```
<!-- END GENERATED -->

`decode` reads protocol lines from the file or, without one,
from standard input, and prints as JSON what the Cube's messages say;
a line of another kind is listed under `other`, as it is.
It contacts no Cube.
A message it cannot make out is listed under `errors` in the output,
and the command goes on with the next;
a line that is no protocol line ends it with an error.

```bash
massimo decode greeting.txt
```

See also: [The Cube protocol](../cube-protocol.md).

### `massimo version` and `massimo help`

<!-- BEGIN GENERATED command version - do not edit; run "make cli-docs" -->
Print the version.

```text
massimo version
```
<!-- END GENERATED -->

`massimo --version` is the same as `massimo version`.

<!-- BEGIN GENERATED command help - do not edit; run "make cli-docs" -->
List the commands, or print a command's usage.

```text
massimo help [<command>]
```
<!-- END GENERATED -->

`massimo help <command>` prints what `massimo <command> -h` prints,
and runs nothing.

```bash
massimo version
massimo help cube restore
```

See also: [Overview](#overview).

## For development

### `massimo fakecube`

<!-- BEGIN GENERATED command fakecube - do not edit; run "make cli-docs" -->
Behave like a Cube on the LAN, with recorded data.

```text
massimo fakecube -greeting <file> | -fixture <name> [-listen 127.0.0.1:62910]
```

| Flag | Value | Default | Meaning |
|---|---|---|---|
| `-apply` |  | `true` | carry out the radio commands acknowledged: setpoints, modes, boosts, programmes, presets, locks and the group (set group names the room in the C line, remove group clears it or flags the device) change the devices' lines (false: acknowledge only) |
| `-apply-after` | `duration` |  | apply a command this long after acknowledging it, as a device confirms it after its wakeup |
| `-boost-for` | `duration` |  | end a boost after this long instead of the device's boost time |
| `-clock` |  |  | keep the greeting's H line at this computer's time in the Cube's own time zone (its C line's rules), as a Cube whose clock is right, so that serve finds its clock right (default: the H line's date and time are the greeting's own) |
| `-control` | `address` |  | serve the control on this loopback address, such as 127.0.0.1:62911: set a device's state, remove it from its room and restore it, drop the connections, reset the fake to the greeting it started with, go silent, release a dead session (see docs/admin/cli.md) |
| `-discovery` | `address` |  | also answer UDP discovery on this address, such as 127.0.0.1:23273, as a Cube that is not configured (serve finds it with -discover-target &lt;that address&gt;) |
| `-discovery-serial` | `serial` | `KEQ0000000` | serial of the Cube that answers -discovery |
| `-duty` | `int` |  | duty cycle percentage to report in S replies |
| `-fixture` | `name` |  | serve a built-in house, by its name, instead of -greeting: rooms (a wall thermostat with two radiator thermostats, three radiator thermostats, a shutter contact alone) |
| `-free-slots` | `slots` |  | free memory slots, 0 to 255, to report in S replies and in the greeting's H line, such as 50 for a Cube that holds no radiogram (default: S replies say 0x31, one radiogram pending, and the H line is the greeting's) |
| `-greeting` | `file` |  | file with the protocol lines to send on connect (a capture, or a backup's lines) |
| `-hold-dead` | `duration` | `41m0s` | with -single-client, how long a session that ended while the fake was silent (the control's POST /silent) is held, as the Cube holds one whose end an outage lost; an R to -discovery frees it at once |
| `-listen` | `address` | `127.0.0.1:62910` | address to listen on |
| `-pair` | `device` |  | a device that joins pairing mode, &lt;template rf&gt;,&lt;rf&gt;,&lt;serial&gt;[,&lt;delay&gt;]: a copy of the greeting's device &lt;template rf&gt; in no room, joining &lt;delay&gt; (default 2s) after n:, again after a t: deleted it, and in a new connection's greeting once it joined |
| `-single-client` |  |  | serve one client at a time, as the Cube does: while a client is connected, or a dead session is held, another client's dial times out (on Linux; elsewhere its connection is closed at once) |
<!-- END GENERATED -->

#### What it serves

`fakecube` serves recorded data on port 62910 so everything can be tried without hardware,
and with `-discovery 127.0.0.1:23273` it also answers UDP discovery as a further
Cube (`-discovery-serial`),
which `serve -discover-target 127.0.0.1:23273` finds.
`-fixture rooms` serves a built-in house instead of `-greeting`:
a room with a wall thermostat and two radiator thermostats,
one with three radiator thermostats at different temperatures,
and one with a shutter contact alone.

```bash
massimo fakecube -greeting internal/protocol/cube/testdata/cube-fw0113-greeting.txt
```

#### Pairing

`-pair 0a010d,0abcde,TEQ0000001` adds a device that joins pairing mode two seconds
after `n:`, a copy of the greeting's 0a010d as 0abcde in no room,
and joins again after it was removed (a fourth field sets the delay);
once it joined, a new connection's greeting lists it too,
its C line and its entry in the device list, until a `t:` deletes it.
Put into a room, its C line names the room, as the Cube's does once the
device took the set group radiogram (0x22).
An `m:` the fake can read, its blocks since `00`,
is the room and device list of every greeting after it, as a Cube keeps it.

#### Memory slots and clock

`-free-slots 50` makes the S replies and the greeting's H line say 50 free memory slots,
a Cube that holds no radiogram;
without it the S replies say `0x31`, one radiogram pending,
for which a `serve` with its periodic refresh on reconnects to read the
budget two minutes after a write, and the H line says the greeting's own.
`-clock` keeps the H line's date and time at this computer's time in the
Cube's own time zone, as a Cube whose clock is right;
without it they are the greeting's own,
which `serve` finds off and warns of once (it checks a Cube's clock at each greeting).

#### Commands it carries out

The fake carries out the radio commands it acknowledges, as the devices do:
a setpoint or mode (to every thermostat of the room for a room command),
a boost,
which ends by itself after the device's boost time (`-boost-for` to shorten it),
a day's programme, the preset temperatures, the valve settings, the key lock,
a wall thermostat's display and the device's group:
set group (0x22) names its room in the device's C line,
and remove group (0x23) clears it where it names the room the C line names,
while a device refuses one naming another room and is flagged with it,
as the test Cube showed (docs/cube-protocol.md);
the device list and the C lines then show the change,
also in a new connection's greeting.
An `r:` clears the communication error of the devices it lists,
with or without `-apply`, and keeps the type of the radiogram that failed,
as the Cube does (docs/cube-protocol.md).
`-apply-after 30s` applies each command that long after the S reply,
as a device confirms it after its wakeup,
and `-apply=false` acknowledges only, as the fake did before.

#### Control over HTTP

`-control 127.0.0.1:62911` serves a control over HTTP, on loopback only,
for tests that drive the fake from outside.

`PUT /devices/<rf>/state` with JSON such as `{"actual_temp": 18.5, "battery_low": true}`
(also `mode`, `setpoint`, `valve_pct`, `window_open`, `error`, `link_error`,
`panel_locked`, and `reported: false` for a device the Cube holds no state for),
`POST /devices/<rf>/remove` and `/restore` to take a device out of its room's
lists and bring it back, `POST /drop` to make the clients connect again and
read the greeting,
`POST /reset` to put the fake back as it started and drop the clients,
which read it anew (the greeting's devices, states, rooms and M lines,
no `-pair` device joined, no silence, and nothing acknowledged before it
applied after it),
and `GET /devices` for the device list;
`POST /silent` and `DELETE /silent` pull the Cube's cable and put it back
(the fake keeps its connections and holds every line meanwhile),
`POST /release` forgets a dead session (below),
and `GET /connections` counts the connections so far and open now.

#### One client at a time

`-single-client` serves one client at a time, as the Cube does:
while a client is connected, another client's dial times out (on Linux;
elsewhere its connection is closed at once).
A client that leaves while the fake is silent is a session whose end the outage lost,
and the fake holds it for `-hold-dead` (41 minutes by default,
as a Cube did on 2026-11-13), refusing every client meanwhile,
until `POST /release` or an `R` to `-discovery`, which restarts the fake.

See also: [Testing](../testing.md).
