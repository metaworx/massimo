# Start here

Massimo is open-source successor software for eQ-3 MAX! heating systems.
One program, `massimo serve`, runs on a box of yours
on the Cube's network, with no account and no cloud.
It gives the system a web UI for phone and desktop, a JSON API,
and a proxy for the original MAX! software.

## What you need

- A MAX! Cube and its devices.
- A computer on the Cube's network that runs `massimo serve`,
  all the time if the web UI is to be there all the time.
- A browser.

## What is supported

**Cube firmware.**
1.1.3 is supported; other versions are untested and may work.

**Devices.**

- Radiator thermostats (RT), wall thermostats (WT)
  and shutter contacts are supported.
- The RT+ is expected to work, untested.
- The eco button is shown and kept, not operated.
- Pairing is supported.
- Removing a device and moving it between rooms: with care, take a backup.
  Removal factory-resets the device.

**Hosts.**
Supported are Linux amd64, Raspberry Pi (32 and 64 bit),
Windows 10/11 64-bit and macOS 12 or newer on Apple silicon.
For an Intel Mac Massimo is built, not tested.

Several Cubes are served.

## What it looks like

![The Rooms page](screenshots/rooms-1100-light-en.png)

![A room's tile with its week programme](screenshots/config-week-1100-light-en.png)

More in [the web UI in brief, and screenshots](use/screenshots.md).

## What is written to your Cube

**When `serve` connects**, it changes nothing:
it reads what the Cube holds and then asks for the device list.

**Without being asked**, `serve` sends three radio commands.
You cannot turn them off.

1. **An error reset.**
   A device that the Cube has flagged with a communication error
   reports again: Massimo sends the command that resets the flag,
   at most once a day for a device.
2. **A room setpoint once more.**
   You set a temperature in the web UI or through the API,
   and five minutes later an RT or WT of the room does not show it:
   it is sent once more, unless something has changed meanwhile.
3. **A room's state again.**
   The RT and WT of a room disagree, however that came about.
   After ten minutes the log warns;
   after ten more, one state is sent to the whole room.
   A room with an open window is left out.

The second and the third together happen at most once a day for a room.
[The API's description](api-v1.md#the-room-checks)
says which state is sent.

**Only when you act:**
temperatures and modes, settings and week programmes,
names and rooms, pairing, moving, removing and repairing devices,
the Cube's clock, a restore of a backup and the Cube's network settings.
Ahead of a command, Massimo may send a wakeup or an error reset.
What a program connected through the proxy sends is passed on to the Cube.

## Going back

Stop Massimo; your Cube keeps what you changed.
Nothing is required of the original software's portal before Massimo,
and Massimo leaves the portal setting alone,
unless you ask for it
(`massimo restore -portal` or `massimo cube -portal`).

Before your first change, save a backup of the Cube:
[`massimo backup`](admin/cli.md),
or **Backup and restore** in the web UI.

## One program at a time

The Cube takes one connection,
and `serve` keeps it for as long as it runs.
Other programs, the original software among them,
connect to `serve` instead, which answers as a Cube on port 62910
([serve as a Cube](admin/server.md#one-client-at-a-time-serve-as-a-cube)).
The proxy has no authentication, like the Cube:
keep it on a network you trust.
[Troubleshooting](troubleshooting.md#the-cube-takes-one-client-at-a-time)
says what to do when a program does not reach the Cube.

## The radio duty cycle

The Cube reports its radio duty cycle, a percentage,
and how many free memory slots it has;
Massimo shows both.

`serve` queues its own radio commands for each Cube.
At a duty cycle of 95 % or more, or with fewer than 5 free slots,
they wait, so many changes at once take a while.
The error reset above does not wait: it costs no radio time.
Programs connected through the proxy, and `massimo cube`,
are not held to all of these limits.

## Next

- [Installing](install/overview.md)
- [Troubleshooting](troubleshooting.md)
- [The user manual](user-manual.md)
