# Start here

Massimo is open-source successor software for eQ-3 MAX! heating systems.
One program, `massimo serve`, runs on a box of yours
on the Cube's network, with no account and no cloud.
It gives the system a web UI for phone and desktop, a JSON API,
and a proxy for the original MAX! software.
Every release is a pre-release so far.

## What you need

- A MAX! Cube and its devices.
- A computer on the Cube's network that runs `massimo serve`,
  all the time if the web UI is to be there all the time.
- [A browser](use/web-start.md#which-browser).

## What is supported

**Cube firmware.**
1.1.3 is supported; other versions are untested and may work.

**Devices.**

- Radiator thermostats (RT), wall thermostats (WT)
  and window contacts are supported.
- The RT+ is expected to work, untested.
- The eco button is shown and kept, not operated.
- Pairing is supported.
- Removing a device and moving it between rooms: with care, take a backup.
  Removal factory-resets the device.

**Hosts.**
Supported are Linux amd64, Raspberry Pi (32 and 64 bit),
Windows 10/11 64-bit and macOS 12 or newer on Apple silicon.
For an Intel Mac Massimo is built, not tested.
An Android phone with a 64-bit ARM processor can be the host too,
with the app's add-on Massimo Server
([the server on the phone](use/app-phone-server.md)).

Several Cubes are served.

## What it looks like

![The home page, a card per Cube](screenshots/rooms-1100-light-en.png)

![A room's tile with its week programme](screenshots/config-week-1100-light-en.png)

More in [the web UI in brief](use/web-start.md#the-web-ui-in-brief)
and in the [screenshots](use/screenshots.md).

## What is written to your Cube

**When `serve` connects**, it changes nothing:
it reads what the Cube holds and then asks for the device list.

**Without being asked**, `serve` sends radio commands in four cases.

1. **An error reset.**
   A device that the Cube has flagged with a communication error
   reports again: Massimo sends the command that resets the flag,
   at most once a day for a device.
2. **A room setpoint once more.**
   You set a temperature in the web UI or through the API,
   and five minutes later an RT or WT of the room does not show it:
   it is sent once more, unless something has changed meanwhile.
3. **A room's state again.**
   The RT or WT of one room show different settings,
   however that came about;
   two in auto, each on its own week programme, do not count.
   After ten minutes the log warns;
   after ten more, one state is sent to the whole room.
   A room with an open window is left out.
4. **A settings run that a restart cut off.**
   A settings run sends settings to several rooms, one room at a time.
   It is started through the API; the web UI has no screen for it.
   Where `serve` stops or is killed during one,
   it carries the run on by itself after the next start:
   no sooner than seven minutes after it has reached the Cube again,
   it reads the Cube, sends what was still waiting,
   and sends a value that was on its way once more
   where the device still shows the old one.
   It does not carry it on after more than a day away,
   or where the user or API key that started it may no longer send it.

The first three cannot be turned off.
The fourth can be cancelled, before the restart or while it waits after it:
[`DELETE …/config/run`](api-v1.md#delete-apiv1cubessnconfigrun)
in the API.

The second and the third together happen at most once a day for a room;
after you add or move an RT or WT into the room, once more.
[The API's description](api-v1.md#the-room-checks)
says which state is sent.

**Only when you act:**
temperatures and modes, settings and week programmes,
names and rooms, pairing, moving, removing and repairing devices,
the Cube's clock, a restore of a backup, the Cube's network settings
and rebooting the Cube.
Ahead of a command, its own included,
Massimo may send a wakeup or an error reset.
What a program connected through the proxy sends is passed on to the Cube.

## Going back

Stop Massimo; your Cube keeps what you changed.
Nothing is required of the original software's portal before Massimo,
and Massimo leaves the portal setting alone,
unless you ask for it
(`massimo cube restore -portal`, the API's restore with `portal`,
`massimo cube -portal`),
or a program connected through the proxy changes it.

Before your first change, save a backup of the Cube:
[`massimo cube backup`](admin/cli.md),
or **Backup and restore** in the web UI.
A backup holds settings, not pairings:
a device you removed must be paired again
before its settings can be restored.

## One program at a time

The Cube takes one connection,
and `serve` keeps it for as long as it runs.
Other programs, the original software among them,
connect to `serve` instead, which answers as a Cube on port 62910
([serve as a Cube](admin/server.md#one-client-at-a-time-serve-as-a-cube)).
With several Cubes,
each needs an address of its own on the box for this
([Several Cubes on one host](proxy.md#several-cubes-on-one-host)).
The proxy has no authentication, like the Cube:
keep it on a network you trust.
[Troubleshooting](troubleshooting.md#the-cube-takes-one-client-at-a-time)
says what to do when a program does not reach the Cube.

Until there is a first user or an API token,
every device on your local network may use a server that listens on it:
create the user first ([Users](admin/cli.md#users-massimo-user)).

## The radio duty cycle

The Cube reports its radio duty cycle, a percentage,
and how many free memory slots it has;
Massimo shows both.

`serve` queues its own radio commands for each Cube.
At a duty cycle of 95 % or more, or with fewer than 5 free slots,
they wait, so many changes at once take a while.
The error reset above is not held by these limits itself,
but it waits its turn behind a command that is.
Programs connected through the proxy, and `massimo cube`,
are not held to all of these limits.

## Next

- [Installing](install/overview.md)
- [Troubleshooting](troubleshooting.md)
- [The web UI](use/web-start.md),
  and for the app [its list of servers](use/app-servers.md),
  [how it knows a server](use/app-trust.md),
  [the server on the phone](use/app-phone-server.md)
  and [the login by fingerprint](use/app-fingerprint.md)
