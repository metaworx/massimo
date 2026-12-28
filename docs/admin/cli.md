# Command line

The commands of `massimo`, the server's store and its users among them;
`serve` and `restart` are described in [Running the server](server.md),
`tls` in [HTTPS and the listener](https.md),
`config` in [Configuration](configuration.md),
and `install` and `update` in [packaging/README.md](../../packaging/README.md).

`massimo help` lists the commands; the ones useful today:

```bash
massimo backup -addr <cube-ip> [-out backup.yaml]
```

saves rooms, device names, thermostat settings, week programs, NTP servers
and time zone rules, together with the raw protocol lines, as JSON or YAML.

```bash
massimo restore -from backup.yaml -dry-run
```

compares a backup (which may be edited by hand) with the Cube and shows what
would be written;
without `-dry-run` it asks and then has only the differences sent.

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

`-direct` sends the restore straight to the Cube instead, without the server:

```bash
massimo restore -direct -addr <cube-ip> -from backup.yaml
```

It is needed where no server runs on this computer
and for a Cube the server does not manage;
without it the command is refused there and sends nothing.
`-dry-run` works in both cases without `-direct`.
Where the command cannot tell whether a server runs,
because this user cannot read the data directory or the service keeps its own,
it asks to be run as the user the server runs as
(on Linux `sudo -u _massimo massimo restore …`);
`-direct` there would write past a running server.
A device shows a changed setting or week program only minutes later,
and a command that goes straight to the Cube does not know
what a server elsewhere has on its way:
after a change, run it again a few minutes later.

Each device's live state (mode, setpoint, measured temperature,
valve) is in the file for information;
`-state` re-applies mode and setpoint too.
Pairing cannot be restored over the LAN:
devices missing from the Cube are listed,
and the restore can be repeated after they have been paired again.

```bash
massimo status
massimo watch -addr <cube-ip>
massimo fakecube -greeting internal/protocol/cube/testdata/cube-fw0113-greeting.txt
```

`status` lists every device the Cube knows, grouped by room,
with its last state and whether the Cube holds state for it at all:
after a Cube restart every device is "not reported" until it transmits again,
window contacts only on a window change,
and the Cube discards room commands while a room has such a member,
so the room is marked not ready (`-json` for machines).
A device's communication error shows as `ERROR`,
with the type of the radiogram that failed, `ERROR(TimeInformation)`.
`watch` prints state changes as they happen;
`fakecube` serves recorded data on port 62910 so everything can be tried without hardware,
and with `-discovery 127.0.0.1:23273` it also answers UDP discovery as a further
Cube (`-discovery-serial`),
which `serve -discover-target 127.0.0.1:23273` finds.
`-pair 0a010d,0abcde,TEQ0000001` adds a device that joins pairing mode two seconds
after `n:`, a copy of the greeting's 0a010d as 0abcde in no room,
and joins again after it was removed (a fourth field sets the delay);
once it joined, a new connection's greeting lists it too,
its C line and its entry in the device list, until a `t:` deletes it.
Put into a room, its C line names the room, as the Cube's does once the
device took the set group radiogram (0x22).
An `m:` the fake can read, its blocks since `00`,
is the room and device list of every greeting after it, as a Cube keeps it.
`-free-slots 50` makes the S replies and the greeting's H line say 50 free memory slots,
a Cube that holds no radiogram;
without it the S replies say `0x31`, one radiogram pending,
for which a `serve` with its periodic refresh on reconnects to read the
budget two minutes after a write, and the H line says the greeting's own.
`-clock` keeps the H line's date and time at this computer's time in the
Cube's own time zone, as a Cube whose clock is right;
without it they are the greeting's own,
which `serve` finds off and warns of once (it checks a Cube's clock at each greeting).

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
`-fixture rooms` serves a built-in house instead of `-greeting`:
a room with a wall thermostat and two radiator thermostats,
one with three radiator thermostats at different temperatures,
and one with a shutter contact alone.
`-control 127.0.0.1:62911` serves a control over HTTP, on loopback only,
for tests that drive the fake from outside:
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
`-single-client` serves one client at a time, as the Cube does:
while a client is connected, another client's dial times out (on Linux;
elsewhere its connection is closed at once).
A client that leaves while the fake is silent is a session whose end the outage lost,
and the fake holds it for `-hold-dead` (41 minutes by default,
as a Cube did on 2026-11-13), refusing every client meanwhile,
until `POST /release` or an `R` to `-discovery`, which restarts the fake.

```bash
massimo discover
```

`discover` lists the Cubes on the LAN (serial, IP, MAC, RF address, firmware,
the gateway it uses, and whether the Cube takes its address by DHCP or has a
static one) via the UDP broadcast the original software uses,
marking `proxy` a massimo serve that answers as a Cube:
it answers neither `N` nor `c`, and its MAC is not eQ-3's `00:1a:22`
or its address is an announced server's,
and then the massimo servers that announce themselves by mDNS (name, address,
TLS, version, node; `-json` prints both lists);
it needs UDP port 23272 and a real LAN interface (not WSL 2).

The portal commands, `portal` (a fake portal server that decrypted what a Cube sends)
and `portal-crypto` (the AES helpers for the Cube's portal encryption),
are gone: the Cube's firmware was not extracted,
so the key from its QR code serves nothing.
They are kept on the branch `archive/portal`.

```bash
massimo netconfig -addr <cube-ip>
massimo netconfig -addr <cube-ip> -static <ip> -gateway <gw> -netmask <mask> [-dns <a>[,<b>]]
massimo netconfig -addr <cube-ip> -dhcp
massimo netconfig -sn <serial> -broadcast -dhcp
massimo netconfig -addr <cube-ip> [-sn <serial>] -reboot
```

`netconfig` reads a Cube's network configuration over UDP 23272 (`-json` too):
the addresses in use, and the stored static configuration,
which with DHCP on is only the fallback.
It writes a static address with DHCP off, or DHCP on.
A write shows the current and the new values and asks first (`-yes` skips that),
checks that the ip and the gateway lie in the netmask's subnet,
keeps the Cube's encryption flag as read,
and re-reads the result after the Cube's restart (a static address applies at
once and is followed by a restart, as the original software does;
DHCP makes the Cube restart by itself);
`-dry-run` prints the frame and sends nothing.
A wrong configuration strands the Cube on an address nothing can reach.
The way back is `netconfig -sn <serial> -broadcast -dhcp`,
broadcasts that only the Cube with that serial takes:
it reads the stored configuration first and changes only the DHCP flag, or,
when the read gets no answer, sends zeros for the addresses,
which loses the stored fallback (192.168.0.222/16 from the factory) without restoring it;
a Cube that moved networks may need a power cycle.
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
massimo link
massimo link -no-qr
```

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
massimo credits
massimo credits preact
```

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

## The server's store: `massimo store`

`massimo store backup <file>` writes a consistent copy of the store,
also while `serve` runs (copying `massimo.db` alone can miss the last writes,
which are in `massimo.db-wal` until a checkpoint,
at the latest at a clean stop),
`store migrate` creates or migrates it without starting `serve`,
`store new-key` gives the box a new key file in the place of a stolen one
(["A stolen key"](backup.md#a-stolen-key)),
and `store info` prints its schema version,
node and row counts (also in the web UI, ☰ → System info → Store,
as `massimo config`'s settings are under Settings in effect,
secrets and the values of unknown names left out).
The copy holds the database alone:
`identity.key` beside it is kept with it,
since without it no password of `auth_version` 2 signs in
and no sign-in provider's client secret opens (packaging/README.md,
"The store").
Run as the service user they act on the service's store from any directory,
for example `sudo -u _massimo massimo store info`.
`store downgrade -to <version>` takes the store back to what a binary for that
schema version opens (its `store info` says "this binary: N"),
for going back to an older release after a migration it cannot read:
run with the newer binary and the service stopped,
it undoes the newer migrations by their down parts,
and leaves the file as it was as `massimo.db.before-downgrade-<version>` (docs/store.md,
"Migrations").
`update`'s rollback does it by itself.
`store keygen -kind pq` or `-kind classic` makes a key for the server's backups,
encrypted zips of the store and the files beside it.
The kind has no default, and the two are not mixed:
`pq` is post-quantum, `age1pq1…` and about 2000 characters long;
`classic` is X25519, `age1…`, and goes beside an `ssh-ed25519` key.
With `-out key.txt` the secret key goes to that file, mode 0600, never over one,
and the public key the server takes is printed;
without, the secret key goes to standard output.
`store inspect <file>` prints a backup's manifest, which box signed it
and whether its payload is intact, without the key;
`store decrypt <file> -key key.txt -out <dir>` opens it into an empty directory,
as `age -d -i key.txt` does with its `payload.age`,
and says which box made it.
`serve` makes such a backup each night at 03:30 (the setting `serverbackup.time`)
once the owner has given a key, copies it to its targets
(`backups/` in the data directory at first) and keeps each target's retention.
A night's backup missed while `serve` was down is made five minutes after its start,
but with `-backup-catch-up=false`, which leaves it to the next night,
as the UI tests' servers do, whose fresh store has missed every run.
`store backup` without a file makes one now,
`-target <name>` to that target alone and `-label <text>` in plain in its manifest;
`store backups` lists them with their copies,
`store push <id> <target>` copies one to a target and `store pull <id> <target>`
fetches a target's copy to the local target, where it stays until it is deleted.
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
A new box, without a regular user or a key, takes no backup of itself first
and says so on standard error;
through its open `serve` it takes a file and every scope, `-scope all`
(["Moving to a new box"](backup.md#moving-to-a-new-box)).
On the store, without a `serve`, the restore needs the store alone:
stop the service first.
These five go through this box's running `serve`, with `MASSIMO_API_TOKEN`,
found by the address it publishes in the data directory (`serve.api`)
and proved by its node, and act on the store otherwise,
one job at a time with serve's; a restore through `serve` restarts it.
Every update first takes one to the local targets, kept 30 days:
the web UI's, the night's and `massimo update`'s, which `-no-backup` skips.
The details are in docs/store.md, "Server backups",
and the API's in docs/api-v1.md, "Server backups".

## Maintenance mode: `massimo maintenance`

`massimo maintenance on` shuts the running server's API and keeps its Cubes,
for when somebody may hold a way in;
`massimo maintenance off` opens it again,
and `massimo maintenance status` says whether the mode is on,
since when and by whom.
`on` prints a maintenance key, this once, for one user
(`-user <name>`, else the first enabled owner),
and `-proxies keep` leaves the Cube proxies and discovery open.
The mode is kept in `serve`'s store:
a server without one is shut by stopping its service.
What is refused and who still gets in is in
["Maintenance mode"](../server.md#maintenance-mode).

## Users: `massimo user`

`massimo user` manages the users of the store from the box (docs/api-v1.md,
"Authentication"):
`user add <name> -role operator` asks for the password twice (`-no-password` for
a user with keys only,
`-password-stdin` to read it from standard input for scripts,
`-expires <RFC 3339>` for a guest's end,
`-code` to print a one-time code, good once for 7 days,
with which the user signs in and chooses a password), `user list`,
which shows each user as the page does (SHOWN AS:
an integration's user by the chain "<the integration's name> › <its display name>",
with ", as <login name>" where it is linked), `user passwd <name>`
(with `-code` the password is removed and such a code printed),
`user rename <name> <new name>`,
which asks for the password again since it goes with the name (`-no-password` to
leave the user with its keys), `user disable <name>` and `user enable <name>`,
`user totp <name> off` takes the user's second factor away and ends its
sessions, for a user who lost the phone and the recovery codes;
it prints a one-time code, good once for 7 days,
which the next sign-in asks beside the password, and lists the user's API
keys, which keep working unless `-revoke-keys` removes them
(`user list` shows who has a factor or a code;
the web UI tells the user of the reset),
`user totp <name> code` makes a new one-time code for a user without a factor,
`user token <name> -label Loxone` prints a new API key once,
`user tokens <name>` lists the user's sessions and keys with their ids,
and `user revoke <name> [<token id>]` revokes one token or every one,
with the keys a revoked key made and theirs, which it names by id
where they are not among the tokens it names.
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
`massimo user end-sessions -all`, `remove-passwords -all` and `end-keys -all`
end credentials for every user, each with what the ones before it end:
every session, then every password and open one-time code,
then every API key but the settings file's.
Each says what stops working and asks once (`-yes` skips the question),
and the last two print a one-time code for each enabled owner
(["Invalidating for all"](../server.md#invalidating-for-all)).
`massimo user added -since <date or RFC 3339 time>` lists
what was added or changed since then, and removes nothing;
["An incident"](../server.md#an-incident) says in which order to use these.
The audit records what it did with the remote `cli`,
and the log a change line of each, by the command line (docs/ui.md, "Log").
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
