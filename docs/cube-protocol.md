# MAX! Cube protocol

What is known about the MAX!
Cube: its LAN protocol (TCP 62910) and UDP protocol (23272),
the radio commands it sends,
and how it and the original software talked to eQ-3's portal ("MAX! internet control").
Reconstructed from the ERNW/Insinuator analysis (2016),
from the behaviour of the original local software (version 1.4.6),
and from experiments with real Cubes (firmware 1.1.3) in 2026.
Facts marked *unverified* still need confirmation on hardware.
Serials and radio addresses in the examples are placeholders since 2026-11-08,
`KEQ0000…` and `0a…`, in the lines quoted as captured too,
which are otherwise as the hardware sent them.

This is the single record of what is known about the Cube's behaviour,
on the LAN as well as towards the portal;
until 2026-11-13 it was `docs/portal-protocol.md`.
Massimo's own portal tools, `massimo portal` and `portal-crypto`,
are gone since then, kept on the branch `archive/portal`
with `docs/firmware-extraction.md`, the attempt to read the Cube's firmware:
without the firmware, the key from the QR code serves nothing.

## Contents

- [Verified on hardware](#verified-on-hardware), the summary
- [Transport](#transport)
- [Two clients of the portal](#two-clients-of-the-portal)
- [Local commands involved (TCP 62910)](#local-commands-involved-tcp-62910)
- [Portal requests made by the PC software](#portal-requests-made-by-the-pc-software)
- [The complete setup
  sequence](#the-complete-setup-sequence-captured-from-the-original-software-2026-11-04)
- [Lookup service](#lookup-service)
- [What is public](#what-is-public-research-2026-11-04)
- [Recovering the IV from a Cube](#recovering-the-iv-from-a-cube)
- [Observed polling](#observed-polling-cube-firmware-113-november-2026)
- [The H line](#the-h-line)
- [How devices report](#how-devices-report)
- [One LAN client at a time](#one-lan-client-at-a-time)
- [LAN commands verified against the original
  software](#lan-commands-verified-against-the-original-software-146)
  - [Verified on hardware with
    Massimo](#verified-on-hardware-with-massimo-2026-11-04-cube-jeq-live-devices)
  - [Pairing a device, as the original software does
    it](#pairing-a-device-as-the-original-software-does-it), followed by moves,
    wall thermostats, the key lock, set-temperature addressing,
    room commands and never-reporting devices
- [What the PC software (1.4.6) knows about the
  portal](#what-the-pc-software-146-knows-about-the-portal)
- [Cube UDP protocol (port
  23272)](#cube-udp-protocol-port-23272-discovery-network-setup-firmware)
- [Open questions](#open-questions)

## Verified on hardware

On two Cubes with firmware 1.1.3 and their thermostats,
wall thermostats and window contacts, November 2026;
the sections below give the details and dates.
Everything else comes from captures of the original software (1.4.6),
its decompiled code or public analyses, and says so.

- **Encryption**:
  AES-128-CBC with a per-Cube key (the QR code) and a per-Cube IV,
  which `e:` with zero bytes reveals over the LAN.
- **Portal polling**:
  after `u:` and `i:00000000,00000000` the Cube POSTs its full state (H, M, C…,
  L) every few minutes; command lines in the reply have no effect.
- **One LAN client at a time** on TCP 62910; a second one waits.
- **Written by Massimo and seen on the devices**:
  0x11 preset temperatures, 0x10 one day of the week programme,
  0x12 valve settings (each after a `z:` room wakeup), `m:` renames,
  `i:ffffffff,00000000` (portal polling off), 0x80 key lock in both directions;
  their cost in duty cycle and memory slots.
- **Set temperature (0x40)**:
  a device in a room is accepted only when addressed as its room,
  and one command addressed as the room sets every member,
  whichever one it names.
  The setpoint shows in a member's L entry when that member acknowledges,
  within seconds for a device that answers; the mode only with its next report.
- **Room commands are discarded while any member has no state** (no valid L entry):
  after a Cube restart until every member has transmitted,
  and for good with a paired device that never reports.
  The room that counts is the room byte of the device's C line,
  not the metadata.
  Such a device cannot be deleted (`t:` is acknowledged, the device stays),
  so it is parked in room 255 and hidden.
- **Budget**:
  the Cube still accepts commands at 100 % duty cycle,
  and every unacknowledged radiogram holds a memory slot
  until the device answers or the Cube restarts;
  the Cube also spends radio time on its own retries.
- **Communication error** (until 2026-11-15 Massimo's "transmit error"):
  the error flag of an L entry (0x08 of the first flags byte) says that the
  Cube's last radiogram to the device failed,
  and byte 4 gives that radiogram's type;
  it stays until `r:`, which costs no radio time and no slot,
  or a Cube restart.
  A room command to a room whose members are all flagged is accepted and lost.
  Massimo calls it the communication error, as the original software's UI does
  ("Communication error!", "Kommunikationsstörung!"),
  and byte 6's 0x40, which the original names `transmitError`, the link error.
- **Set group (0x22), remove group (0x23) and wakeups**
  (the test Cube, 2026-11-26 and 27, one radiator thermostat):
  0x22 sets the room byte of the device's C line, to a room the list lacks too;
  0x23 sets it to 0 only where it names the room the byte names,
  and naming another room the device refuses it and is flagged with 0x23.
  A room's wakeup reaches only the devices whose C line names the room,
  a device wakeup (`z:1e,D,<rf>`) the device itself;
  a wakeup keeps a device awake about a minute, with `05` as with `1e`,
  and only on the LAN connection that sent it.
- **Moves** (the test Cube, 2026-11-27 to 12-09,
  a radiator and a wall thermostat):
  from a clean state a move took out of and into a room with a wall thermostat,
  and into a new room, with or without the explicit 0x23.
  The C line is the Cube's record of a device's room,
  and the device can hold another room:
  it then takes the 0x23 of that room, the byte going to 0,
  and refuses the C line's,
  which the Cube most likely sends itself before a 0x22 to another room,
  so no such 0x22 reaches it; pairing it again cleared that.
  A room left with a wall thermostat alone got the master 000000
  from the original software, and the Cube took it.
- **The Cube's clock and a device's**
  (the test Cube, 2026-11-27, read on a wall thermostat's display):
  `v:<rules>,<seconds>` sets the Cube's clock, the seconds counted from
  2000-01-01 00:00 UTC, and the Cube then pushes the new time to its devices;
  NTP pulls the Cube's clock back within minutes and pushes nothing.
  Radiogram 0x03 TimeInformation in an `s:` from a LAN client is not passed on.
- **Key lock state** is bit 0x20 of the second flags byte of an L entry.
- **Network configuration over UDP 23272**:
  `c` reads the stored static configuration and the DHCP flag,
  `N` the addresses in use, `C` writes (status 1 applied at once, 2 restarting),
  from a capture of the original software; see the Cube UDP protocol section.

Verified with Massimo on hardware since: the configuration writes of the API
(2026-11-05, docs/reports/write-test-2026-11-05.md)
and a pairing (2026-11-16, the log of repairs and moves below).
Not yet verified with Massimo on hardware:
the UI panels on those writes, but for a move
(2026-12-09, T4 of the moves below; test plan in docs/testing-writes.md),
and of pairing the points marked *unverified*
in "Pairing a device, as the original software does it".

## Transport

- `POST <portal url>` (default `http://max.eq-3.de:80/cube`), headers
  `Opt: "http://www.eq-3.com/MAX"; ns=MAX` and `MAX-Serial: <serial>`.
- Body: AES-128-CBC ciphertext of CR LF separated protocol lines, zero padded,
  **not** base64 encoded on the wire.
- Key and IV are fixed per device.
  The key is printed on the circuit board as a QR code:
  `K` followed by 32 hex digits.
  It is not derivable from the serial, MAC,
  RF address or chip ID (74 hash-based candidates tested, none matched).
  The IV never crosses the wire;
  it is recovered with the local `e:` command (see below).
- The portal replies with the same encoding.
  Only the body is encrypted; there is no TLS,
  no authentication tag and no replay protection.

## Two clients of the portal

1. **The Cube itself** polls the portal URL once polling is enabled (see `i:` below).
   What it sends while polling and how commands come back has not been captured yet.
2. **The local PC software** also talks to the portal directly,
   using the Cube as an encryption oracle: it builds the lines,
   sends them to the Cube with `e:`, and POSTs the ciphertext.
   This is how user accounts were created and remote access toggled.

## Local commands involved (TCP 62910)

| Command | Reply | Meaning |
|---|---|---|
| `u:<url>` | `A:` | Store the portal URL. Verified. |
| `i:<interval>,<0>` | `A:` | Portal polling. Both values are 32-bit, 8 hex digits. The original software sends `i:00000000,00000000` after a successful portal login and `i:ffffffff,00000000` (-1, "infinite") to disable. Verified syntax; effect on hardware: *unverified*. |
| `e:<base64>` | `E:<base64>` | Encrypt with the device key. Verified. |
| `d:<base64>` | `D:<base64>` | Decrypt; plaintext comes back zero padded. Verified. |

The Cube's own configuration (`C:` message for the Cube) holds the URL at
offset 0x55 and a "portal enabled" byte at 0x12.

## Portal requests made by the PC software

Every request starts with `H:<serial>,<rf address>,<firmware>` (short form)
and then one of:

| Line | Reply | Meaning |
|---|---|---|
| `B:<user>,<md5(password + serial)>,<enabled 0/1>,<password>` | `b:OK` or an error text | Create or update the portal account; the third field enables remote access. Verified with the original software against this implementation. |
| `G:` | `g:<user>,<true/false>` | Read account and remote-access state (*unverified* field order). |
| `J:1` / `J:0` | `j:OK` | Enable or disable remote access on the portal. |
| `P:…` / `O:…` | `p:` / `o:` | Set/get user data. Not analysed. |
| `V:` / `W:<code>` | `v:` / `w:` | Product activation. Not analysed. |

After `B:` or `J:` succeeds, the PC sends `i:` to the Cube with 0 (enabled)
or -1 (disabled).

The original portal was observed replying `i:000051b1,00000000,ffffffff` in
front of `b:OK`.
The PC software ignores that line; it may be meant for the Cube's own polling.
Meaning of the fields: unknown.

## The complete setup sequence (captured from the original software, 2026-11-04)

With a hosts entry for `www.max-portal.eq-3.de` pointing at this server:

1. `GET /lookup` (headers `Opt`, `MAX-Serial`) → `200`, body = device URL.
2. LAN: `u:<device URL>` → `A:`.
3. LAN `e:` of `H:<serial>,<rf>,<fw>` + `G:` → `POST <device URL>` → reply
   decrypted with LAN `d:` → `g:<user>,<true|false>`.
4. Same with `B:<user>,<md5>,1,<password>` → `b:OK`.
5. LAN: `i:00000000,00000000` → `A:`.
   The Cube polls the device URL from then on.

Note that the Cube resolves the device URL through the network's DNS, not
the PC's hosts file, so the URL returned by `/lookup` must be reachable
by the Cube (an IP address, or a name the router resolves).

## Lookup service

Before contacting the portal,
the PC software did a `GET http://www.max-portal.eq-3.de/lookup` with the same
two headers;
the response (body or `Content-Location` header) was the per-device portal URL,
which was stored in the Cube with `u:` if it differed.
The service is gone; the URL is now set directly.

The Cube's factory default was a lookup URL as well:
the C message of a Cube documented in 2014 (Bouni's protocol notes) still
carries the stale tail `0/lookup` after `http://max.eq-3.de:80/cube\0`,
which fits exactly `http://max-portal.eq-3.de:80/lookup`.
So a Cube may itself follow the lookup procedure (GET,
then POST to the returned URL).
Untested with Massimo's fake portal (on the branch `archive/portal`):
set `u:http://<host>:80/lookup` and watch for a GET.

## What is public (research, 2026-11-04)

The only published decrypted portal traffic is in the 2016 Insinuator article:
the PC software's `B:` request and the real portal's reply
`i:000051b1,00000000,ffffffff\r\nb:OK\r\n` plus zero padding.
That `i:` line therefore answered a PC request, not a Cube poll;
the reply to a poll was never published.
No captures, dumps or replacement portals exist anywhere else (FHEM, openHAB,
ioBroker, Home Assistant, GitHub, Wayback Machine checked;
www.max-portal.eq-3.de was never archived).
Other portal hosts: max-portal.elv.de (ELV),
smarthome.md.de:8080 (mobilcom-debitel).

Hardware: the Cube is an Atmel AT91SAM7X256/512 (ARM7TDMI) with a TI CC1101 on a
TRX868 module; JTAG on header ST3, UART0 on ST1, debug on ST2,
erase jumper J1 (a-culfw CUBe port, ELVjournal 1/2012 schematic).
The a-culfw reflash erases the chip,
and nobody has published a dump of the stock firmware.
A JTAG read-out of an unmodified Cube would be the only way to get it,
and only if the chip's security bit is not set.

## Recovering the IV from a Cube

Send 32 zero bytes to `e:` (`e:AAAA…AAA=`).
In CBC with a zero first block,
the first ciphertext block is the IV encrypted with the key,
so decrypting that block with the key yields the IV.
`massimo portal-crypto iv` did this and also verified the chaining with the second block;
it is on the branch `archive/portal`.

Verified on a real Cube: the same plaintext always gives the same ciphertext,
the first block of a 16-byte and a 32-byte message is identical,
and the second block differs from the first for identical plaintext blocks,
which rules out ECB and a per-message IV.

## Observed polling (Cube firmware 1.1.3, November 2026)

After `u:` and `i:00000000,00000000` the Cube POSTs to the URL.
Each poll carries the full state: `H:` (long form, new connection id each time),
`M:`, every `C:` and `L:`.
Request headers:

    POST /cube HTTP/1.1
    Host: <host>
    connection: close
    Content-Length: <n>
    Opt: "http://www.eq-3.com/MAX", ns=MAX
    MAX-Serial: <serial>

Gaps between polls grew from about 4 to 10–12 minutes within the first hour
after `i:00000000,00000000`, regardless of the reply (`i:` with various values,
`{conn}` echoed, or no reply line at all).
`i:00000078,00000000` (120) did not shorten the gaps,
so the first field is not an interval in seconds;
whether other units apply is untested.
Both `u:` and `i:` make the Cube poll within about 20 s, which has to be
kept apart from interval effects when measuring.

Capture of 2026-11-04 02:04–02:21 (PC side, Wireshark):
`i:00000078,00000000` over the LAN was followed by a poll 6 s later;
the next attempt came 7 min 18 s after that,
as eight SYNs over 15 s that nothing answered (the portal was not listening on
that port at the time), then a RST.
Unanswered attempts therefore look like missing polls in the portal log;
the gaps of 29,
58 and 91 minutes seen later that morning are close to multiples of one period
and probably include such failed attempts.
A Wireshark capture on the portal host filtered on the Cube's address shows them.

In the same capture the duty cycle went from 0 to 68 % and all six
thermostats got the error flag (L entry byte 5 = 0x0c, byte 4 = 0x03)
between 02:05 and 02:10 without any LAN command: the Cube spends radio
time on its own retries to unreachable devices (they were not mounted).
Byte 4 = 0x03 names the radiogram that failed, the Cube's own
TimeInformation push (see the byte at offset 4, below).
A client must expect budget to disappear without having sent anything.

**Commands in the reply are ignored.**
Lines `f:…` (NTP servers),
`v:…` (time zone) and `m:…` (metadata) sent in the poll reply had no effect,
while the same lines over the LAN work.
How the original portal delivered commands to the Cube is still unknown;
the reply channel is not it, at least not in this form.

## The H line

The greeting's first line, as the original software 1.4.6 reads it
(`MaxCubeStateFactory.parseHeader`), with what eleven greetings of three of
the owner's Cubes showed in February 2026 (Cube firmware 1.1.3):

| Field | Content |
|---|---|
| 0 | serial |
| 1 | radio address, hex |
| 2 | firmware, hex: `0113` (275) for 1.1.3 |
| 3 | not read; always `00000000` |
| 4 | not read; new at every connection |
| 5 | duty cycle in %, hex |
| 6 | free memory slots, hex (`32` = 50 when idle) |
| 7 | date `YYMMDD`, two hex digits each |
| 8 | time `HHMM`, two hex digits each, local time |
| 9 | "stateCubeTime", decimal; always 3 |
| 10 | "ntpCounter", hex; always `0000` |

The date and time were the PC's local time to the minute at every connect.
The software shows them and compares nothing with them.
A Cube that reaches its NTP servers keeps to them:
set 7 minutes ahead with `v:` on 2026-11-27,
the test Cube was right again 6 to 8 minutes later
("LAN commands verified against the original software").

## How devices report

From the original software's logs,
which hold the L line every 10 s (2026-02-19 to 03-05,
three of the owner's Cubes, Cube firmware 1.1.3),
and from serve's store on one of the owner's hosts (2026-11-11 to 14):

- A wall thermostat reports about every 3 minutes (2.7 min at least).
- A radiator thermostat in manual mode with its valve still reports once a day,
  at 12:00 local, the decalcification hour of every device there,
  and not on its decalcification day (Saturday):
  its entry changes every 24 h, over a weekend after 48 h.
  Whether it follows the decalcification hour or noon itself is open.
  In auto mode it reports at the programme's switch points.
- A temporary temperature, sent with `auto` and a temperature,
  ended at a switch point of the week programme and at midnight
  (2026-12-28 and 29, Cube firmware 1.1.3, one of the owner's Cubes,
  a room of a wall thermostat and a radiator thermostat,
  both holding one week programme:
  17 °C until 06:00, 21 °C until 22:10, 17 °C until 24:00,
  the next day starting at 17 °C too):
  - Both reported `auto` with a temporary 6.0 °C at 22:07.
    After the switch point at 22:10,
    the radiator thermostat reported `auto` at 17.0 °C at 22:11:05,
    the wall thermostat at 22:11:15.
  - Sent `auto` with 6.0 °C again at about 22:12:30,
    both reported it at 22:13:32, and still at 23:57.
  - The server saw the wall thermostat at `auto` 17.0 °C at 00:01:05
    and the radiator thermostat at 00:01:35,
    nothing having been written to the room since 23:57.
  - So midnight ended the temporary temperature
    although the programme's temperature did not change there,
    and both stayed in `auto`.
  - Two adjacent periods of one temperature within a day were not observed.
- A shutter contact reports only when the window moves.
- How a setpoint shows in the L line
  (one of the owner's Cubes, firmware 1.1.3, read every 10 s;
  three turns by the owner on 2026-12-28,
  and the store of five Cubes from 2026-11-15 to 12-28):
  - A turn at the wall thermostat, and two at the radiator thermostat linked to it,
    each showed 5 to 7 s later, at both devices in the same reading:
    the L line does not tell which one was turned.
    Of 58 earlier changes in manual with no command sent near them,
    48 showed at all devices of the room in one reading,
    the others within 140 s.
  - A switch point showed at the devices of a room up to 3 minutes apart
    (243 times, half within 10 s, 95 % within 100 s),
    and where one showed alone first, in rooms with a wall thermostat,
    it was that one 123 times and a radiator thermostat 81 times.
  - Where the two devices of a room held different week programmes,
    the radiator thermostat went to its own programme's temperature
    and 50 s to 2½ minutes later back to the wall thermostat's;
    at the wall thermostat's switch points it followed up to 3 minutes later.
  - A boost left alone ended 30 to 33 minutes after it showed,
    at the devices of a room up to 2 minutes apart.
  - A week programme sent to a device in auto, away from a switch point,
    moved its setpoint to the new programme's temperature 4 s later
    (once, a radiator thermostat; its wall thermostat, not reached yet,
    set it back 50 s later).
- After a restart of the Cube, or a loss of its connection
  after which it held no device's state, as after a restart,
  a wall thermostat in manual shows as auto first,
  with its right setpoint, and as manual again 140 to 290 s later:
  12 times, one restart asked for and three such losses
  between 2026-11-24 and 12-24,
  all of a Cube's within 10 s of each other, 4¾ to 5½ minutes after the loss.
  No radiator thermostat did.
- A radiator thermostat's measured temperature (bytes 9 and 10 of its entry)
  stays in the L entry only for 10 s to 13 min after such a report (median 2.3 min),
  then reads 0 again.
  The original software never shows it; Massimo keeps the last one with its age.
- Byte 6 bit 0x08 of an entry is set in winter as in summer: it is the device's
  automatic DST switching, which the original software reads and never uses,
  not summer time.
- What radio commands cost (2026-02-19, the original software):
  a 0x40 to a room of two or three thermostats 3 % of the duty cycle
  (about 1.1 s of air time), the same however many members,
  and its memory slot back within 3 to 6 s once the members answered.
  A 0x40 to a room whose members did not answer held its slot for at least
  3.9 days at 0 % duty.
- The valid bit (0x10 of the first flags byte) says the Cube heard the device
  lately (2026-11-15, Cube firmware 1.1.3, two wall thermostats of one of the
  owner's Cubes, their batteries taken out and put back by the owner):
  a wall thermostat lost it 4¾ to 5¾ minutes after its batteries came out,
  about two of its 3-minute reports, and had it again within a minute of the
  batteries going back.
  The entry is then "out of date", as the original software calls it:
  flag 0x02 alone, the values of the last report kept;
  Massimo shows them as `last_known`.
  Radiator thermostats, which report once a day when idle, kept it for more
  than 23 hours of silence (2026-02-19/20); wall thermostats that missed a
  report or two lost it for a minute (2026-11-12 and 13).
- A device's battery flag (byte 6 bit 0x80),
  2026-11-11 to 15 on the owner's Cubes:
  - Two radiator thermostats showed it for 1 to 4 minutes at a time,
    ten and four times in three days,
    each time with a report out of turn and cleared by another:
    the device reports when its battery state changes.
  - In the decalcification hour (Saturday 11:03 to 11:05 UTC),
    all three that ever flickered showed it,
    and were the only radiator thermostats to report then:
    the valve's full travel is the week's heaviest load.
  - A wall thermostat, with no motor,
    went from clear to steady between two reports.
  - From flickering to steady,
    on the owner's Cubes from 2026-11-11 to 2026-12-08 (Cube firmware 1.1.3):
    two radiator thermostats of one room flickered for a few minutes about once a day,
    then, for their last 7 and 40 hours,
    every hour at the same minute (:02 to :07), each time longer,
    from 2 minutes to 52 and 54, their valves closed; the next one stayed on.
    That was at least 5.7 and 4.6 days after their first flicker; they
    stayed on 6.1 and 4.6 days, until new batteries.
    A third flickered 26 times in 11 days,
    never longer than 4 minutes and at no fixed minute,
    mostly with its valve open, and has not shown it since 2026-11-22.
    In February five devices had it steady for 4 to 7 days, until new batteries.
  - A wall thermostat whose batteries go back in starts in auto mode on its
    week programme: one that had been on manual 6 °C came back on auto 5.5 °C
    (2026-11-15), its room's radiator thermostat still on manual; Massimo
    warns of such a return in its log (`wall_reset`).
  - Massimo keeps a level per device from this: weak at the first flag,
    low when it stays 15 minutes,
    weak again ok after the next decalcification without it.
    On those two, low came 2 and 15 hours before the flag stayed.
- The duty cycle falls within the hour:
  on one Cube from 21 % at 14:05 to 3 % at 14:42 on 2026-11-13 with no client command,
  and 21 % five minutes after a full hour;
  3 of 19 falls between readings had no full hour between them.
  It is probably the share of the last 60 minutes,
  not a counter reset on the hour,
  so after a hold Massimo reads the budget again in steps (`duty_wait`) rather
  than waiting for the next full hour.

## One LAN client at a time

The Cube serves a single TCP connection on port 62910.
A second client, from the same or another computer,
waits until the first one closes its connection or times out (observed with
`massimo serve` holding the connection: `cube backup`,
`cube status` and the original software all hung until `serve` was stopped).
Every client therefore either shares one connection or takes turns,
which is why Massimo's server should also act as a Cube for other clients.
A turn wants a pause (2026-12-08, Cube firmware 1.1.3):
a client that connected in the second `serve` stopped got the greeting only after 17 s,
and its `l:` went unanswered for 10 s;
one that connected 10 s after the stop got both at once.

## LAN commands verified against the original software (1.4.6)

Captured on 2026-11-04 while operating the original UI:

| UI action | Line sent | Reply |
|---|---|---|
| Set time zone | `v:<base64 of winter rule + summer rule>` (24 bytes, **no time field**) | `A:` |
| Any command to a device in error state, or to its room | `r:<count>,<base64 addresses>` first, one `r:01` per flagged device (below) | `S:` |
| Room 1 manual 15 °C | `s:AARAAAAACgEKAV4=` | `S:` |
| Room 3 auto | `s:AARAAAAACgEIAwA=` | `S:` |
| All rooms 6.5 °C until 04.11.2026 02:00 | `s:AARAAAAACgEKAY2kmgQ=` … | `S:` |

`a:`, the factory reset, has not been sent to a Cube here:
that the Cube answers it `A:` is assumed, not observed
(the fake Cube of the tests answers so).
The server takes no reset as done without that answer,
and the LAN proxy passes a client's `a:` only in a window
a holder of `factory.reset` opened (docs/proxy.md, "Factory reset").

A time-zone rule is 12 bytes: a name of up to 5 characters, a month,
a weekday (0 Sunday), an hour and the offset from UTC in seconds.
It begins on the month's last such weekday at the hour.

The original software 1.4.6 writes, for every zone of its list of about 60
European ones, summer = {the zone's summer name, month 3, Sunday, hour 2,
raw offset plus the summer saving} and winter = {its winter name, month 10,
Sunday, hour 3, raw offset}; with "no automatic change" the same two, the
summer's with the winter's offset.
Source: `LocalController.writeNewTimezoneConfiguration` in
`MaxLocalBackend-1.4.6.jar` (read with `javap`) and the zone list of its
page, on 2027-01-01.
So a Cube in London holds hours 2 and 3, not the local 1 and 2, as a
greeting and a captured line here show (GMT/BST, EET/EEST).
Massimo reads the hour as the local clock's until the change.
That is its reading: for CET/CEST it and the original software's hours
agree; what the firmware makes of the hour elsewhere nobody has observed.
Of five Cubes read on 2027-01-01, one held hour 0 in its summer rule where
the other four held 2.
How it came to hold that is not known.

A second capture (week program, presets, valve settings, renames):

| UI action | Lines sent | Reply |
|---|---|---|
| Edit week program of room 1 | `z:1e,G,01` (wake the room, below), then one `s:` (0x10) per changed day, e.g. `s:AAQQAAAACgEKAQRO3VTzRQoxIDEgMSAxIA==` (Wednesday, 4 points padded with the last) | `A:`, then `S:` per day |
| Temperature offset -2 °C | `r:` if in error state, then `s:AAARAAAACgEKACwePQkDCgM=` (0x11; flags 00, room 00) | `S:` |
| Boost 5 min / 80 % | `s:AAQSAAAACgEKATAM/wA=` (0x12) | `S:` |
| Rename room or device, reorder rooms | `m:00,<base64 metadata>` (index only, no count) | `A:` |

All of these match the builders in `internal/protocol/cube` byte for byte.
A metadata write longer than one block of 1900 base64 characters numbers its
`m:` lines in decimal, two digits below 10, as the original software 1.4.6
builds them (`"0" + i`), so the eleventh block is `m:10`, not `m:0a`;
from the bytecode only, since no Cube here needs more than one block.
The `z:` duration `1e` was read as 30 s; the original software 1.4.6 names
the field `durationInMinutes`.
Measured on the test Cube on 2026-11-26 and 27 (firmware 1.1.3,
"Lessons from the hardware days"), a wakeup kept a radiator thermostat awake
about a minute, ending between 60 and 70 s, with `05` as with `1e`:
neither 30 s nor 30 minutes, and the value did not set the window.
What the byte means is left to AP ClockWakeup;
`cube.CmdWakeup` still takes it as seconds.
The software wakes a room only before configuration writes and 0x82,
never before 0x40, and only a room with a radiator thermostat.
A day of the week programme with more than 7 switch points goes as two 0x10 telegrams:
the first with points 1 to 7, the second with points 8 to 13,
marked with bit 4 (0x10) of the day byte and padded to 6 points with the last one,
as the original software 1.4.6 builds it
(`SetRoomWeekTemperatureProfile.createDayPartSpec`), and as Massimo does.
Verified on hardware 2026-11-15 (Cube firmware 1.1.3, one radiator thermostat
of one of the owner's Cubes, through serve's proxy, after a `z:` room wakeup):
the C line held all 8 points of a test day within 17 s,
and the day was written back afterwards.
Two wakeups and three telegrams (the test and the restore) cost 3 % of the duty cycle;
up to three memory slots were held, one still two minutes later.
A 0x11 command to a device in error state that was **not** preceded by `r:` came
back as discarded (`S:14,1,31`); the software then reports "Command discarded".
When the software sends `r:`, from its bytecode (`ResetRadiogramBuilder`) and
its logs of 2026-02-19 (Cube firmware 1.1.3):
in front of every command that makes radiograms, one `r:01,<address>` for
each device in the command's scope whose error flag is set,
silent devices included.
The scope of a room setpoint or mode is every device of the room,
of a link change or a removal the device itself.
By its design byte 4, the failed radiogram's type,
decides by its category (below):
a failed link change (0x20–0x23) would be reset only before a link change,
a failed Reset (0xF0) only before a removal, any other before every command.
In practice every flagged device in the scope is reset:
`FrameType` fills its code map while its constants are built,
and the end of its static initialisation sets the map back to `null`,
so byte 4 is never found and every flagged device reads as `Error` (seen 2026-11-15,
Cube firmware 1.1.3:
before a room mode command the software reset four members of the room whose
byte 4 was 0x21, and its own model listed them as `Error`).
The `link_error` bit alone is never reset.
The software never resets on its own: no timer, nothing on a device's report.
While the UI is open it calls the backend every 10 s,
and each call sends one `l:` (2026-02-23 to 03-05: 88 000 polls of one Cube,
99.8 % 10 s apart).
The backend sends `q:` when the UI stops calling for a time set outside the jars,
about 30 s, not after 30 s without user activity: one Cube was held 10½ days
without a command.
When the connection idles it sends the line `e:something` as a keepalive.
The software can also set the Cube's clock:
`MaxLocalApi.setCubeTime` sends `v:<rules>,<seconds in hex>`,
lowercase and unpadded, only when the seconds are above 0;
the epoch is in its UI, not in its jars,
and the call was never seen in its logs.
It reads the next line after a command as its reply (seen 2026-11-14 through
Massimo's proxy, software 1.4.6): a line it did not ask for comes back as "S:
expected", "ACK expected" or "device list expected", each reply one line late,
while the commands themselves still reach the Cube.

`f:` alone, `cube.CmdGetNTP`, asks for the Cube's NTP servers.
Not a capture of the original software:
on 2026-12-30 the line was sent once to one of the owner's Cubes
(firmware 1.1.3, `0113` in its greeting) through Massimo's LAN proxy,
which passes it to the Cube as sent and relays the reply (`docs/proxy.md`),
not over a direct connection.
No radio was used.
The reply came 0.3 s later, one line ending CR LF:

    F:ntp.homematic.com,ntp.homematic.com

Massimo's builder (`cube.CmdSetTime`: the Cube's own time-zone rules,
then the seconds since 2000-01-01 00:00 UTC as 8 lowercase hex digits)
was tried on the test Cube on 2026-11-27 (firmware 1.1.3,
a radiator thermostat and a wall thermostat linked in one room),
straight to the Cube with serve stopped, with the time 7 minutes ahead:

- The Cube answered `A:`,
  and its H line 11 s later showed the time 7 minutes ahead.
- The Cube pushed its new time to the wall thermostat by radio on its own:
  the duty cycle rose from 57 to 72 % within a minute with nothing else sent,
  about 5 s of air time,
  and an hour later the wall thermostat's display was still 7 minutes ahead.
  Whether the push reached the radiator thermostat, which shows no clock,
  was not seen.
- NTP pulled the Cube's clock back 6 to 8 minutes after the `v:`,
  and the Cube pushed nothing then: the duty cycle stayed,
  and the wall thermostat kept the wrong time.
  A device given a wrong time by a `v:` keeps it until the Cube's next push.
- Radiogram 0x03 TimeInformation from a LAN client is not passed on.
  After a device wakeup (`z:1e,D,<rf>`, answered `A:`),
  an `s:` with 0x03 as FHEM's 14_CUL_MAX.pm builds it for its radio stick,
  with flags 0x04, group 0, the device's address
  and five bytes of local time 2 hours ahead, got no `S:` within 6 s,
  and the same with flags 0x00 none within 12 s,
  where every other `s:` of those days got one at once.
  Only the wakeups cost duty cycle, one memory slot was held each time,
  and the wall thermostat's display did not change.
- The next morning the wall thermostat showed the right time again.
  Overnight the radiator thermostat's byte 4 had gone to 0x09,
  the value every device shows after a Cube restart:
  most likely the Cube restarted and pushed its time, which is not confirmed.

No line of the Cube carries a device's time, so Massimo estimates it:
AP ClockWakeup v1.1, Block 5, and `docs/api-v1.md`, the devices' `clock`.
In auto mode a thermostat changes its setpoint from one period's temperature
to the next at the switch points of its week programme, by its own clock.
The minutes between a switch point by the server's clock in the Cube's time zone
and the state that shows the change say how far it is off,
give or take the poll's 10 s and a wall thermostat's 3 minutes between reports.
The log of a household's five Cubes from 2026-12-02 to 12-09,
15,283 state events, gave no estimate:
every thermostat was in manual mode at 5 to 5.5 °C,
its 17 setpoint changes were holds and returns from a link error,
and no switch point was crossed in auto mode.
A device without an estimate shows nothing alarming:
its `clock` says it is not known, and why.

### The Cube's clock pushed to its devices (2026-12-10 and 11)

What `v:` costs the Cube's duty cycle, from the first uses of "Set the clocks"
(`POST /api/v1/cubes/{sn}/clock`) on the test Cube (firmware 1.1.3),
the owner clicking, and a reading of the duty cycle (`budget`) before,
20 s after, and 1 to 10 minutes after each click, with 2026-11-27's:

| when | devices known | answering | rooms they are in | duty cycle, before to peak | cost |
|---|---|---|---|---|---|
| 11-27 | 6 to 7 | 2 | 1 | 57 to 72 | +15 |
| 12-10, 02:06 | 7 | 2 | not recorded | 4 to 18 | +14 |
| 12-10, 22:54 | 6 | 6 | 6 | 3 to 9 | +6 |
| 12-11, 00:41 | 6 | 6 | 6 | 6 to 12 | +6 |
| 12-11, 01:28 | 6 | 6 | 6 | 12 to 18 | +6 |
| 12-11, 02:42 | 6 | 6 | 3 (4, 1, 1) | 6 to 10 | +4 |
| 12-11, 03:17 | 6 | 6 | 3 (4, 1, 1) | 7 to 7 | +0 |

- The rise came within 20 s of the click and then held for 10 minutes;
  nothing came later. The Cube's own time on its `H` line matched at once.
- A device that answers costs about 1 point, each silent device the Cube knows
  about 2½ to 3, close to a wakeup's 3 (the owner's model, 2026-12-10).
  The silent ones, listed as known but not reporting, were 4 to 5 on 11-27
  and 5 on 12-10, 02:06: 1 per answering and 3 per silent device gives 14 to 17
  for 11-27 and 17 for 12-10, against the +15 and +14 read, and 6 for each
  of the +6s.
- The room test (the owner's, 2026-12-11): the same 6 devices in 3 rooms,
  four radiator thermostats in one room, the wall thermostat and a radiator
  thermostat each alone, instead of 6 rooms, cost +4 and then +0,
  so the cost does not grow with the devices alone.
  Per device it would have been 6 each time, per room 3.
  Two readings do not settle a rule,
  and the second +0 is not explained.
- A Cube's restart costs on its own: +6 within 5 minutes with all 6 devices
  answering, in both layouts (duty 0 at the greeting, 6 once all had reported),
  and +38 within 8 minutes on 12-10 (0 at 21:27, 38 at 21:35, no command
  between), when several devices had been silent.
- The duty cycle fell by itself: 49 to 3 % within 45 minutes on 12-10
  with no command between, and, on 12-11, by the restart's 6 points
  (18 to 12) about an hour after the restart, and from 10 to 7
  in the 35 minutes between the two clicks of the room test.
- These are the Cube's own duty-cycle figures, not what went over the air,
  which is not known without a receiver.

By these Massimo estimates 1 point per device the Cube holds a valid state for
and 3 per device it does not (AP ClockWakeup v1.3, D19-D).

### Verified on hardware with Massimo (2026-11-04, Cube JEQ…, live devices)

Through `massimo cube restore` on a radiator thermostat:
0x11 preset temperatures (eco 17 → 16.5 shown on the device),
0x10 week program (one day), 0x12 valve settings (boost 5 → 10 min,
shown as 600 s on the device), each after a `z:` room wakeup;
`m:` (rename of a wall thermostat, confirmed by the next M line);
`i:ffffffff,00000000` (portal polling off, confirmed by the C line).
Budget per write: two memory slots while in flight,
duty cycle +3 % for 0x11/0x12, +8 % for one day of 0x10.

Two changes in a row, and a restore (2026-12-28, Cube firmware 1.1.3,
one of the owner's Cubes, a radiator thermostat in manual 5.5 °C,
through the web UI and the API of `serve`).
A 0x11 carries all of a device's temperatures,
so one built from a C line that does not show the last change yet
takes that change back:

- Comfort 21 → 21.5 °C, and about 2 s later eco 5.5 → 6 °C,
  while the C line still showed 21 and 5.5:
  the C line showed 21.5 °C 3 s after the first,
  and both values about 16 s after the second.
  Massimo builds the second 0x11 on what it sent last.
- Both put back by one 0x11: in the C line after about 15 s.
- Comfort 21.5 °C again, and a restore of the backup (21 °C)
  while the C line still showed 21:
  the server saw the change on its way and sent one 0x11,
  where a comparison with the C line alone found nothing to do.
  The restore ended 3 s after the change;
  the C line never showed 21.5 °C, and still 21 °C at the last look, 107 s later.

### Pairing a device, as the original software does it

Log of pairing a wall thermostat (NEQ…, rf 0a010e, fw 16) into room 4,
which held a radiator thermostat (0a0103) and two shutter contacts (0a0104,
0a0106):

1. `n:` inclusion mode; the Cube answers `N:<type><rf><serial>ff` when a device joins.
   Devices paired earlier but never put into a room are listed as new devices
   too (they have a C line but no M entry).
2. `z:1e,G,04` wakeup, then one 0x20 (add link partner) radiogram per pair in
   both directions:
   to the radiator thermostat with the room flag (`00 04 20 … 0a0103 04 0a010e 03`),
   to each shutter contact (`00 00 20 … 0a0104 00 0a010e 03`),
   and to the new device for each partner (`00 00 20 … 0a010e 00 0a0103 01`,
   `… 0a0104 04`, `… 0a0106 04`);
   then 0x22 set group (`00 00 22 … 0a010e 00 04`).
3. `c:0a010e` to fetch the new device's configuration.
4. 0x40 set temperature, auto, temp 0 (`… 40 … 0a010e 00 00`).
5. `z:` wakeup, then 0x11 preset temperatures to **every** thermostat of the room,
   radiator and wall alike,
   with the room's values (`27 22 3d 09 07 0a 03` = 19.5/17/30.5/4.5, offset 0,
   window 5.0 °C, 15 min).
6. `z:` wakeup, 0x12 to the new device (`30 0c ff 00` = boost 5 min 80 %,
   decalc Sat 12:00, max valve 100 %, offset 0).
7. `z:` wakeup, 0x10 for all seven days to the new device (Mon..Fri,
   Sat, Sun; 7 switch points, padded with the last one), then 0x11 once
   more to the new device.
8. `m:` with the device added to the room and device list.

Massimo pairs the same way (`POST /api/v1/cubes/{sn}/pairing`,
or `n:` through the proxy).
The Cube sends an empty `N` line when the time is up (seen on hardware, below).
Massimo relies on the following,
which comes from other implementations and is *unverified* on hardware:
`n:` and `x:` get no immediate reply; the Cube sends one `N` line (type,
address, ten characters of serial,
0xff) per device as it joins and an empty `N` line when `x:` ends the mode;
the metadata does not change by pairing;
commands such as `c:` work while the mode lasts.
Massimo also ends the mode itself ten seconds after the requested time.

The pairing time (2026-11-14, Cube firmware 1.1.3, one of the owner's Cubes,
from the log of its `serve`):
`POST …/pairing` with 60 s sent `n:003c`,
and the Cube's empty `N` line came 60.1 s later;
with 300 s it sent `n:012c`, and the empty `N` line came 44.2 s later.
44 is 0x2c, the low byte of 0x012c:
the Cube reads only the low byte of the four hex digits,
so pairing lasts at most 255 s,
and `n:0100` (256 s) is presumably read as 0.
What the Cube does with 0, or with `n:` without a time, is *unverified*.
Both ends were the Cube's own:
no `x:` was sent, and Massimo's own end would have come ten seconds later.
No device joined in either.
The original software (1.4.6) sends four hex digits as well
(`Conversion.toHex16` of `inclusionModeTimeoutSeconds`);
the time it is configured with was not found.
Massimo asks for at most 255 s (`cube.MaxInclusion`),
and a longer time from a proxy client is capped there.

Massimo gives a thermostat it puts into a room,
after pairing or in a move (`PUT /api/v1/cubes/{sn}/devices/{rf}`, 2026-11-06),
the room's settings as in steps 4 to 7: 0x40 directly to the device (flags 0,
room 0, as in the log above),
0x11 to the device and every thermostat with a valid state,
with the room's values, each keeping its own offset, 0x12 to the device,
and 0x10 only for the days that differ from the device's own,
then 0x11 to the device; `"copy": false` skips it.
The order of steps 4 to 7 is the original software's,
but Massimo writes the metadata (step 8) before them, with the links,
and since AP RoomMajority (Block 2, 2026-11-23) their values differ:

- **The 0x40** carries the room's state from before the change,
  its mode, setpoint and holiday end (RoomMajority.D8-A),
  where the original sends auto with temperature 0:
  on 2026-11-23 (Cube firmware 1.1.3) a room of one radiator thermostat in manual 5 °C,
  set at the device, got a wall thermostat by a copy like the original's,
  whose auto reached the radiator thermostat within a minute,
  and the room went to its programme.
  Massimo reads the state before it links the device,
  the room's members only, by the order its room checks send a room's state in
  (Massimo's own setpoint, what most members show, the newest change,
  the master's, the wall thermostat's, a radiator thermostat's),
  and, once a radiogram of the link half went through,
  holds it for those checks,
  which send it to the room should the device's own state reach its partners after all.
  Auto with temperature 0 remains where the room is on its programme,
  has no state, or has no other thermostat.
  Where the Cube discards the direct 0x40,
  the state goes once more as a room command after the programme (RoomMajority.D16-A).
- **The configuration** is the room's by one rule (RoomMajority.D9, D5-A)
  instead of the first other thermostat's:
  per radiogram, the temperatures (0x11), the valve settings (0x12)
  and each day of the programme (0x10),
  what more than half of the room's other thermostats share,
  else the master's, the wall thermostat's, a radiator thermostat's,
  a thermostat the Cube holds no valid state for passed over;
  the window-open minutes and the valve settings among the radiator thermostats alone,
  which alone store them,
  else the wall thermostat's boost settings and the original's defaults
  (window open 15 minutes, descaling Saturday 12:00, valve 100 % and 0 %).
  The 0x11 to every thermostat stays,
  but for one the Cube holds no valid state for,
  whose own configuration did not count:
  a member whose temperatures differ takes the room's there.
  The days and the 0x12 go to the new device only.
That a device which was in a room before takes the direct 0x40 is *unverified*,
since a direct 0x40 to a room member was discarded on 2026-11-04 (below):
Massimo resets the device first, and once more and retries after a discard,
only where its error flag is set, as before every direct radiogram,
and its discard ends nothing but says so in the answer.

Moving a device to another room (same software,
wall thermostat from room 4 to room 5): wakeup of the old room,
0x23 remove group (`… 23 … 0a010e 00 04`),
0x21 remove link partner for every device of the old room in both directions
(same addressing as 0x20), `m:` with the device taken out of the room,
then wakeup of the new room,
0x20 add link partner for every device of the new room in both directions,
0x22 set group, `c:` fetch, 0x40 auto, 0x11 to the room's thermostats, 0x12,
0x10 × 7, 0x11, `m:` with the device in the new room.
Links are therefore the only per-device data that is not readable from the Cube;
a restore derives them from the room layout.

The original software moved a radiator thermostat (0a0101) much the same way
on the test Cube (2026-11-28 10:44, firmware 1.1.3, the Cube at .211, its log),
out of room 7, which it shared with a wall thermostat (0a0102),
into the empty room 1.
It sent every line at once; the Cube queued them (free slots 48 down to 37),
and the move cost 12 points of the duty cycle.
The lines, in order:
`z:1e,G,07`; 0x23 of room 7 (`00 00 23 … 0a0101 00 07`);
the 0x21 to the moving device, then the one to the wall thermostat (both below);
`m:` without the device;
`z:1e,G,01`, 0x22 of room 1 (`00 00 22 … 0a0101 00 01`); `c:0a0101`;
room 1's temperatures (0x11), its week programme (0x10 × 7) and the 0x11 again,
each after `z:1e,G,01`;
`m:` with the device in room 1.
It woke no device itself, and nothing was to be linked in the empty room.
The move failed as Massimo's had the evening before:
the device held room 1 already, while its C line named room 7 and kept it
(set group and remove group, below).

Each room of the room list names its master, a radio address.
In that move the original software named a room's radiator thermostat as its master:
its first `m:` gave room 7, left with the wall thermostat alone, 000000,
and its second gave room 1 the device moved in.
The Cube took the first with `A:` when it was written again that day (17:10),
and served the second back byte for byte.
On 2026-12-09 (the Cube at .7) it took lists with an empty room at 000000,
and a radiator thermostat moved into room 1 took two room setpoints
while the list named room 1's master 000000.
So the Cube takes a master of 000000,
and the original software's master is most likely a room's radiator thermostat.
Massimo's rule differs (AP FakeGroup, Block 6):
a master that is still a radiator or wall thermostat of the room stays,
else the room's wall thermostat, else its first radiator thermostat,
and 000000 only where neither is left.

Massimo moves a device the same way (`PUT …/devices/{rf}`, the placement repair,
a restore whose room differs, and the add of a device whose C line names a room;
`cubeio.MoveCommands`), but for two things the test Cube showed on 2026-11-26
("Lessons from the hardware days"), since AP FakeGroup (Block 4, 2026-11-27):

- **The 0x23 names the room the device's C line names**, not the room list's,
  and is left out where the C line names none:
  a device refuses a 0x23 of another room and is flagged with it.
- **The device is woken itself** (`z:1e,D,<rf>`, after the room's wakeup),
  since a room's wakeup reaches only the devices whose C line names the room:
  before the unlink half where its C line names another room than the one it leaves,
  or none, and before the link half always,
  the device not being in the new room's group yet.

So a move of a device whose C line names room A, the room it is listed in,
into an empty room B sends `z:1e,G,<A>`, an `r:` for each flagged member of A,
0x23 A and the 0x21s of A's partners; then `z:1e,G,<B>`,
`z:1e,D,<rf>` and 0x22 B, no partner to link in B; then `m:` and `c:<rf>`,
and the copy of the room's settings unless `"copy": false`.
Whether a device's wakeup right after its room's keeps the room's wakeup for
the other members is *unverified*.

Both orders took from a clean state,
as the test Cube showed on 2026-12-09 (firmware 1.1.3, the Cube at .7,
"Lessons from the hardware days"):
three moves sent line by line without the 0x23,
the device's own wakeup and the 0x22 of the new room,
with the 0x21s and the 0x20s where a room held the wall thermostat,
and one of Massimo's moves as above, with it;
each time the C line named the new room, the device without a flag.
The moves of 2026-11-27 and 28, Massimo's and the original software's (above),
failed on the device, which held another room than its C line named;
pairing it again cleared that.

A replacement that keeps its predecessor paired in room 0
(`…/devices/{rf}/life/replace` with `predecessor=room0`,
AP Apartments v1.2, Block 2a, 2026-12-08) is *not confirmed on hardware*:
the predecessor's unlink half (`z:1e,G,<A>`, the `r:`s of A's flagged members,
0x23 A, the 0x21s on both sides),
then the new device's move into the same room A, as above
(its unlink half where it was in another room,
then `z:1e,G,<A>`, `z:1e,D,<rf>`, the 0x20s on both sides, 0x22 A),
then one `m:` with the predecessor in room 0 under its parked name
and the new device in A,
and the masters of the rooms that `m:` changes in that same `m:`,
by Massimo's rule above:
a master that is still a radiator or wall thermostat of its room stays,
else the room's wall thermostat, else its first radiator thermostat,
else 000000, never a window sensor or an eco button.
The rule is applied over each room as the one write leaves it,
after the new device is placed:
a wall thermostat that replaces the room's wall thermostat master becomes the master,
and a new device already in the predecessor's room, which moves nowhere,
leaves the room without the predecessor as its master.
The room the new device leaves is settled too.
Whether the new device's link half right after the predecessor's unlink half
reaches the members that have not taken the 0x21s yet,
and how the members take a master's change, is *unverified*.

The Cube takes a link radiogram with the room flag (0x20, 0x21) as one delivery
per member of the room's group, about one memory slot each (2026-11-15, Cube
firmware 1.1.3, one of the owner's rooms with three radiator thermostats; the
original software's removal the same day took 4 slots in a room of 4).
The member the radiogram is addressed to took it at once; the others were
still pending ten minutes later and took it with the next wakeup of the room.
Whether every member then acts on it was not settled:
the devices pass setpoint changes on among themselves,
so a member that kept a partner hides one that dropped it.
Massimo sends one room-flagged link radiogram to each radiator thermostat.

On the test Cube (firmware 1.1.3), on 2026-11-28 and 2026-12-09,
a move removed a link as it added one:
0x21 went to both sides, as 0x20 does,
to the moving radiator thermostat 0a0101 without the room flag
(`00 00 21 … 0a0101 00 0a0102 03`),
and to its partner, the wall thermostat 0a0102 of room 7,
with the room flag and the room's group (`00 04 21 … 0a0102 07 0a0101 01`),
each naming the other and its type.
After the two 0x21s the two no longer set each other's setpoints,
on 2026-11-28 and 2026-12-09 alike;
after the two 0x20s of the same form they did (2026-12-09),
as the owner checked at the devices and the service's log showed.
A removal sends only the room's 0x21 (below).

Boost over the air (2026-11-13, Cube firmware 1.1.3, through Massimo's proxy):
one room-addressed 0x40 with mode 3 in its top bits
(`00 04 40 00 00 00 <rf of a room member> <room> c0|<setpoint>`),
the setpoint the room had (5.5 °C), to a room of a radiator thermostat and
a wall thermostat, both in manual.
The Cube answered `S:12,0,31`; within 40 seconds both L entries showed mode 3
and the radiator thermostat's valve 100 %,
its C line's boost setting (30 minutes at 100 % on these devices;
5 minutes at 80 % in the earlier captures, the devices' defaults differ).
The devices showed the boost's remaining minutes on their displays.
After the boost time the radiator thermostat's entry returned to manual at 5.5 °C,
valve 0 %, 31 minutes after the command;
the wall thermostat's followed two minutes later, with its next report.
Nothing else was sent: a boost ends by itself in the mode the devices had.
One radio write, the duty cycle 18 % before and 21 % after.

A setpoint write ends a boost at once (2026-12-28, Cube firmware 1.1.3,
the owner's try):
a room of four radiator thermostats and a wall thermostat was in a boost,
its mode 3 first shown between 20:02:55 and 20:04:35.
At 20:17:51, the boost still on,
the web UI sent one room write of `auto` with 21.5 °C,
and all five reported `auto` at 21.5 °C within 14 seconds.

`auto` with a temperature keeps `auto` (2026-12-28, Cube firmware 1.1.3):
a room of a wall thermostat and a radiator thermostat was in manual at 5.0 °C.
At 18:53:39 it was sent `auto` without a temperature,
and 8 seconds later both reported `auto` at 21.0 °C,
the week programme's.
At 18:54:20 it was sent `auto` with 6.0 °C,
and 7 seconds later both reported `auto` at 6.0 °C.
The valve stood at 0 % throughout.

One wall thermostat per room (2026-11-12, the original software 1.4.6,
Cube firmware not noted):
moving a wall thermostat into a room that has one already is refused by the
software before it sends anything, with "Attention:
You cannot add any more devices of this type.
The maximum number of devices of this type has been reached for this room."
The message speaks of "devices of this type",
so the software probably limits the other types per room as well;
eQ-3's documents name up to 8 radiator thermostats and 8 window contacts per
wall thermostat.
Those limits are not confirmed: only the wall thermostat's was seen.
The Cube's metadata itself could hold two (one written by another tool),
and nothing says how the radiator thermostats would choose between two
temperatures and two setpoints.
Massimo refuses a second wall thermostat in a room the same way (`PUT …/devices/{rf}`,
`409`) and copes with a Cube that has two (docs/api-v1.md,
"The virtual wall thermostat").

So wall thermostats take 0x11 and 0x12 with the same payloads as radiator thermostats,
and their C line ends with offset,
window-open temperature and boost (3 bytes after the week program at 0x16).
Seen on hardware on 2026-11-15 (Cube firmware 1.1.3, through Massimo's proxy):
a 0x11 to one wall thermostat, after a wakeup of its room, with its eco
temperature raised by 0.5 °C and its other presets as they were,
was in its C line at the server's first re-read, 15 s after the Cube's answer,
and the 0x11 that put it back as fast; the other values stayed.
0x12 to a wall thermostat was not tried.
Their L entry (12 bytes) carries the setpoint at offset 8 and the measured
temperature at 12 (with bit 7 of byte 8 as the ninth bit);
byte 7 is not a valve but the display mode: 0x01 shows the setpoint,
0x04 the measured temperature,
set with radiogram 0x82 and one byte (4 or 0) after a room wakeup
(`00 00 82 … 0a010e 00 04`).

**FrameType.** The original software's `FrameType` enum
(MaxEssentialsBackend 1.4.6) lists
every radiogram the system knows, with the codes:
0x00 SystemInformation (pair ping), 0x01 Inclusion (pair pong), 0x02 Answer,
0x03 TimeInformation, 0x10 ConfigWeekTemperatureProfile,
0x11 ConfigTemperatures, 0x12 ConfigValveFunctions, 0x20 AddLinkPartner,
0x21 RemoveLinkPartner, 0x22 SetGroupAddress, 0x23 RemoveGroupAddress,
0x30 ShutterContactState, 0x40 ControlMode (set temperature),
0x41 SetPointTemperature, 0x42 SetPointAndCurrentTemperature (wall thermostat),
0x43 ComfortTemperature, 0x44 EcoTemperature,
0x45 CurrentTemperatureAndHumidity, 0x50 PushButtonState,
0x60 HeatingThermostatState, **0x80 LockManualControls**,
0x81 DaylightSavingTimeMode, 0x82 SwitchDisplaySetPointActual, 0xF0 Reset,
0xF1 WakeUp, 0xFF Test (read again from the jar on 2026-11-15:
this list had 0xF0 and 0xF1 the other way round and 0x70 for 0x45;
no code of Massimo uses these two).
Each type has a category,
meant to decide when the software resets a device whose radiogram of that type
failed (above; in practice it never does): Configuration for 0x10–0x12 and 0x82,
Control for 0x40, 0x41, 0x43, 0x44 and 0x80, Assignment for 0x20–0x23,
Remove for 0xF0, none for the rest.
Massimo ranks a failed radiogram by them (`RadiogramType.Severity`,
RadioHealth.D181): Assignment and Remove first, which change the system's
structure, then Configuration, then Control, then the rest;
a communication error's alert names the most severe of the radiograms
that failed while the flag stayed set (docs/api-v1.md, "GET /api/v1/log/alerts").
The same code is byte 4 of an L entry whose error flag is set (below).
Only `FrameType` itself references `LockManualControls`:
the software has no UI for the key lock and never sends 0x80.
The lock state is readable,
as bit 0x20 of the second flags byte of an L entry (confirmed on hardware:
unlocking a thermostat at the device turned its flags from 0x1238 to 0x1218).
Massimo sends 0x80 with one payload byte (1 lock, 0 unlock) like 0x82,
directly to the device after a room wakeup (`z:1e,G,<room>` then
`00 00 80 000000 <rf> 00 00`).
Verified on hardware 2026-11-04 in both directions:
two locked radiator thermostats (fw 22) were unlocked over the air and one locked again,
the Cube answered `S:` not discarded,
the lock bit followed with the device's next report and the device showed the lock,
and the duty cycle rose by 2 % per command.
On the device the lock is toggled with Auto/Manu plus the second button,
see the eQ-3 manuals.

**Set temperature (0x40) addressing**, verified 2026-11-04:
a device that is in a room is only accepted as its room (flags 0x04, room id);
both flags 0 with the room id and flags 0 with room 0 were discarded by the Cube
for such a device.
A device without a room (just paired) takes flags 0 and room 0.

A set-temperature command (0x40) with the room flag sets every member of the
room whose number it carries, whichever member its header names:
the room's master,
its wall thermostat or any of its radiator thermostats (2026-11-15,
Cube firmware 1.1.3,
one of the owner's rooms with a wall thermostat and three radiator thermostats,
through serve's proxy, no wakeup; each command set all four within 7 to 17 s,
one memory slot and 3 % of the duty cycle each).
A command whose header names a device of another room sets that device too,
besides the room it names; that device's own wall thermostat put it back
to its room's setpoint about two minutes later.

Which member Massimo names (AP RoomMajority, D9, 2026-11-23,
in place of AP DeviceUnPairingFix's D167): the first of the room's one order,
its master where that is a thermostat of the room, else its wall thermostat,
else its first radiator thermostat, then each other one in the Cube's order,
a member without valid state (valid bit 0x10 clear, below) passed over;
where every thermostat of the room is without state, the first of the same
order with them, since such a radiogram must name one.
The same order names the member a link radiogram of a move,
a removal or a placement goes to,
and gives the state the room checks send again (docs/api-v1.md,
"The room checks").
Passing over a member without state has not been tried on hardware:
the Cube discards room commands while any member has none (below),
so it matters most to those link radiograms.

Room commands and never-reported members, 2026-11-04: on a Cube with four rooms,
0x40 to the two rooms whose members had all reported was accepted,
0x40 to the two rooms that each held a paired contact that had never reported
(no valid L entry) was discarded, for any recipient, with or without a wakeup,
and the original software got the same `CommandDiscarded` for one of them.
The Cube apparently refuses a group command while a member cannot acknowledge it.

The contacts in question turned out to be fine.
The rule, confirmed after a power cycle of the Cube:
**the Cube discards a room command while any member of the room has no state in
the L line** (valid bit 0x10 of the first flags byte clear).
A restart clears every entry;
a device gets its entry back when it next transmits.
Radiator and wall thermostats do so on their own within minutes to hours,
a window contact only on a window change, the eco switch only on a button press.
Right after the restart only the rooms whose members had all reported accepted commands;
opening and closing the two windows of a refused room and turning its
thermostat's wheel made that room accept within a minute.
The original software is subject to the same rule.
A driver must therefore expect discards for a while after a Cube restart (seen
as a reconnect) and may tell the user which devices it is waiting for.

Devices that never report:
three devices paired (C lines) but in no room (no M entry),
listed by the original software as "new devices", never get an entry either.
`t:<count>,<force>,<base64 addresses>` — the same line the software sends for
"delete devices" — was answered with `A:` for each of them,
but the devices stayed in the device list.
Moving them into a room in the original software,
removing them from that room and deleting the room (by hand in the UI,
logged as `arrangeNewDevice`, `removeDevices`,
`removeRoom`) did not remove them either; the next backup still listed them,
unnamed, and a power cycle of the Cube did not drop them.
The FHEM project notes that `t:` makes the Cube send a factory reset to the device,
which a removal of 2026-11-15 confirmed ("Lessons from the hardware days"),
so a device that never answers is apparently never dropped.
Massimo deletes a device as the original software removed one that answers
on 2026-11-15 ("Lessons from the hardware days";
`DELETE /api/v1/cubes/{sn}/devices/{rf}`):
a wakeup of the device's room, one `r:` per flagged member of the room,
one 0x21 with the room flag naming the device,
`t:01,1,<rf>`, `m:` without it, and its copy forgets the device on the `A:`.
Until then it sent 0x23 and 0x21 per partner in both directions,
which the Cube discarded twice that night, before the `t:`.
The original software's removal dropped the device from the Cube's lists;
Massimo's with the same sequence was confirmed once, on 2026-12-10,
for a device alone in its room:

- A radiator thermostat in installation mode, alone in its room except for
  the room's virtual wall thermostat, was removed.
  Massimo sent the unlink (no lines, since its only partner was virtual),
  `t:` and `m:`, each answered `A:`.
- The next greeting, 10 minutes later, no longer listed it,
  and Massimo said the Cube's free memory slots were back at 50 after 12 minutes.
- After its valve adaptation the device showed no antenna symbol,
  so it was unpaired (the owner, at the device).
- The duty cycle rose 3 points across it (46 to 49 %),
  with only `t:` and `m:` sent.

That confirms the sequence for a device alone in its room,
not for one with partners, whose unlink lines are still *unverified* on hardware.

Which room such a device blocks is decided by the room byte of its own C line,
not by the metadata (experiment 2026-11-04, one never-reporting device 0a0101):
moving it into room 1 in the original software (`m:`, `z:`, 0x20 links,
0x22 group 1) set its C-line room to 1 and room 1 commands were discarded at once;
deleting it from room 1 (`z:`, 0x21, `t:01,1,…`,
`m:` without it) left the C-line room at 1 and room 1 stayed blocked,
the device being "new" again;
putting it back into a parking room (`arrangeNewDevice`: 0x22 group 6, `c:`,
`m:`) set the byte to 6 and room 1 accepted commands again.
This is how the previous owner's leftovers blocked rooms 4 and 5 (their C lines said 4,
4 and 5 while they were unlisted).
Earlier the same day, deleting the three never-reporting devices from a parking
room and then removing that room put the bytes back to 4, 4 and 5,
so removing the room seems to restore an older value; keep the parking room,
with the devices in it, instead.
The device types of the three are shutter contacts;
their serials start with IEQ.

Set group and remove group on the test Cube (2026-11-26, firmware 1.1.3,
through the proxy of the owner's service,
a radiator thermostat alone in its room, its C line read after each step):

- **0x23 naming the room the C line names**, after that room's wakeup,
  set the room byte to 0 within 45 s; no flag, its slot back.
- **0x23 naming another room**, after a wakeup of the device's own room,
  was refused by the device: the byte stayed for the 4 minutes watched,
  and the Cube flagged the device with byte 4 0x23 (below);
  an `r:` cleared the flag.
- **0x22** set the byte to its group once the device heard it,
  also to a room the Cube's room and device list did not have yet,
  which an `m:` then added.
- A 0x23 to a flagged device without an `r:` first was discarded (`S:…,1,…`),
  as a 0x11 to one was (above).

So the room byte follows a 0x22, and a 0x23 of the room it names;
a 0x23 of any other room changes nothing and flags the device.
What a 0x23 does that names room 0 was not tried.
Massimo's moves follow it since AP FakeGroup (Block 4, above),
and `massimo dev fakecube` does the same (docs/admin/cli.md).

The C line is the Cube's record of the device's room,
and the device can hold another,
as the test Cube showed (2026-11-27 and 28, firmware 1.1.3, the Cube at .211,
"Lessons from the hardware days").
A radiator thermostat whose C line named room 7 held room 1,
at the latest from 2026-11-27 19:41 until 2026-11-28 14:24:
it refused the 0x23 of room 7 each time, flagged with 0x23,
and took the 0x23 of room 1, after which its C line's room byte read 0.
So a 0x23 must name the room the device holds,
and the C line shows that room only while the two agree.
Before a 0x22 that names another room than the C line's,
the Cube most likely sends the 0x23 of the C line's room itself:
on 2026-11-28 13:33 only room 1's wakeup and the 0x22 of room 1 were sent,
yet the queue held two slots where the 0x22 needs one,
and the device was flagged with byte 4 0x23.
While that 0x23 failed, no 0x22 of room 1 reached the C line, whoever sent it:
Massimo's move, the original software's or a 0x22 alone.
A 0x22 that named the C line's own room went through (2026-11-27),
as one to a device in no room had (2026-11-26).
Pairing the device again cleared it;
from that clean state every move took (2026-12-09, the moves above),
with the explicit 0x23 or without it.

After a 0x40 set-temperature command the Cube writes the new setpoint into a
member's L entry when the member acknowledges it,
within 1 to 19 s in four room commands of 2026-02-19 (Cube firmware 1.1.3,
the original software 1.4.6, polled every 10 s),
while the mode bits change only with the device's next report,
about 45 s later in one observation (a room shown as auto at the new temperature
in between).
A member that does not answer keeps its old setpoint:
on one Cube whose last memory slot the command took, no member showed it in
19 hours of polling, and two room commands to a room whose members were both
flagged (2026-11-13 and 14) were never shown either.
An `S:` not discarded therefore says the Cube took the command,
not that the room did;
the original software marks such a room "dirty" until an L line changes it.
A client that needs the mode should wait for the next L line rather than read
the one right after the command.

A window contact showed the link-error bit (0x40 of the second flags byte) after
its room's wall thermostat had been moved out and back in;
the bit cleared with the contact's next transmission (one open and close of the window).

Bit 0x04 of the first flags byte (byte 5) has no known meaning:
in the original software's logs and in seven of Massimo's backups
(2026-11) it was seen only with the error flag 0x08,
as 0x0c, 0x0e and 0x1e,
and the original software does not read it.
Massimo gives it as `flag_04`.

The byte at offset 4 of an `L` entry is the type of the last radiogram to the
device that failed, its `FrameType` code (above), as the original software
reads it (`DeviceStateSerializer`, 1.4.6), and only while the error flag
(0x08 of the first flags byte) is set.
Seen on Cubes with firmware 1.1.3: 0x09 in every entry after a Cube restart;
with the flag, 0x03 TimeInformation (15 of 16 flagged entries on four of the
owner's Cubes on 2026-11-14, the Cube's own time push), 0xF1 WakeUp,
0x81 DaylightSavingTimeMode (six devices of one Cube on 2026-02-12;
the original software has a builder for 0x81, `SetDeviceDaylightSavingMode`,
but no class of its two backend jars uses it),
0x21 RemoveLinkPartner (a room's four radiator thermostats, one of which
was being removed, after the Cube discarded the removal, 2026-11-15),
and 0xf6, which the list lacks.
The test Cube showed five values from 2026-11-27 to 12-09 (firmware 1.1.3,
"Lessons from the hardware days"):
0x23 RemoveGroupAddress on a radiator thermostat that refused a 0x23;
0x21 on a wall thermostat after the original software's move,
most likely for a link it had dropped already;
0xF1 on the radiator thermostat after the same move, a wakeup it did not answer;
0x03 on the wall thermostat after its battery had been out;
and 0x09 on every device after the Cube's restart of 2026-11-27 18:16.
After an `r:` the byte kept the failed type (0x03 in four of four resets,
the original software's logs of 2026-02-19; 0x21 in four of four on 2026-11-15,
after the reset and a room command the devices took),
so without the flag it says nothing.
Massimo reads it so (`cube.DeviceState.FailedRadiogram`, the codes and names
of the list above in `cube.RadiogramType`) and gives it with the flag alone,
as the device state's `failed_radiogram` (docs/api-v1.md).

Duty cycle and memory slots: with the thermostats out of range,
each command raised the duty cycle (0x44 → 0x64 = 100 %) and consumed one free
memory slot (50 → 38) because the Cube keeps the unacknowledged radiogram queued.
At 100 % the Cube still accepted commands (`S:64,0,…`, not discarded).
A driver must therefore watch both numbers.

## What the PC software (1.4.6) knows about the portal

Decompiled from the jars (javap), 2026-11-04.
Classes under `de.eq3.max.al.local.remoteproxy`.

- Lookup: `GET <LookupURL>` (default `http://www.max-portal.eq-3.de/lookup`)
  with the `Opt`/`MAX-Serial` headers.
  `200` → the body is the device-app URL;
  `301` → `Content-Location` is the new lookup URL (max. 3 hops).
  If the result differs from the Cube's stored URL the software sends `u:<url>`
  over the LAN.
  With the lookup disabled, `http://max.eq-3.de/cube` is used.
- PC requests are `H:<serial>,<rf>,<fw>\r\n` plus one line,
  encrypted through the Cube's `e:`.
  Lines: `G:` (get credentials), `B:<user>,
  <md5(pw+serial)>,<1|0>,<pw>` (set), `J:<1|0>` (remote access on/off),
  `P:<key>,<value>` / `O:<key>` (user data),
  `V:` / `W:<code>` (product activation).
  Replies are decrypted through `d:` and parsed as `<letter>:<f0>,<f1>,…`:
  `b:OK`, `g:<user>,<true|false>`, `j:OK`, `o:<value>`,
  `v:<activated>,<activationDate>,<expiryDate>,<daysTillExpiry>,
  <informAboutExpiry>,<webShopURI>,<base64 businessName>[,<base64 texts>]`,
  `w:<activated>,<expiryDate>,<daysTillExpiry>,<criteriaKeyViolation>`.
- **The software never parses the `i:` line of a reply.**
  Its three fields are not named anywhere.
  The LAN command is built as `i:<interval>,<token>` with `token = 0`;
  the software only ever sends `i:00000000,00000000` (after `b:OK`/`j:OK` with
  remote access on) or `i:ffffffff,00000000` (off).
- The software never sends device commands through the portal;
  everything goes over TCP 62910.
  No portal server code is bundled.
- Other constants: software version check `GET http://max.eq-3.de/software`,
  software updates `http://www.max.eq-3.de/maxupdate/version.txt` and `digest.txt`,
  downloads `http://www.max-portal.elv.de/max/lib/`,
  notifications `http://max.eq-3.de/messaging`.
  The software refuses Cubes with firmware outside 273..275 (1.1.3 = 275).

## Cube UDP protocol (port 23272): discovery, network setup, firmware

From `de.eq3.max.al.local.update.*` and `CubeFinder`.
Requests go unicast to the Cube,
or to 224.0.0.1 / 255.255.255.255 for discovery.
Packet:

    bytes 0..7   "eQ3Max*\0"
    bytes 8..17  serial, padded with '*' ("**********" = any Cube)
    byte 18      opcode
    bytes 19..   payload

Opcodes: `I` identify, `N` get IP, `B` enter bootloader, `U` init update,
`W` write frame, `R` reboot, `c`/`C` get/set network configuration (ip, gateway,
netmask, dns1, dns2, dhcp flag, encryption flag),
`h`/`H` get/set portal URL (`H`: port big-endian 16 bit, host, ',', path).

Replies: `"eQ3MaxAp"` (application) or `"eQ3MaxBl"` (bootloader), serial, `>`,
opcode, data.
For `I` the data is the RF address (4 bytes,
leading zero) and the firmware version (2 bytes), as seen on the wire,
the serial and the address replaced by placeholders:
`eQ3MaxApKEQ0000100>I 00 0a 01 07 01 13`.

Network configuration, **confirmed on hardware** (2026-11-06,
a Cube with firmware 1.1.3,
from a Wireshark capture of the original software 1.4.6 setting a static address
and then DHCP again):

- `N` gives the addresses in use: ip, gateway, netmask, dns1,
  dns2 (four bytes each); the original software reads the ip only.
- `c` gives the **stored static configuration and the flags**,
  not the DHCP lease: ip, gateway, netmask, dns1, dns2 (four bytes each),
  the DHCP flag and the encryption flag (one byte each), 22 bytes.
  With DHCP on, a factory Cube reports 192.168.0.222/16 with gateway and DNS
  192.168.0.1 and flag 1; the stored addresses are then only the fallback.
  Seen once, on 2026-02-12, in the original software's logs:
  a Cube with DHCP on and no lease answered discovery
  from 192.168.0.222/16
  and refused a TCP connection from another subnet.
  `massimo discover` takes gateway,
  netmask and DNS from `N` and only the DHCP flag from `c`;
  `massimo cube network` shows both, labelled.
- `C` writes the configuration; its payload is exactly the `c` reply's layout.
  The frame as the software sent it and `massimo cube network` sends it:

      bytes 0..7   "eQ3Max*\0" bytes 8..17  the Cube's serial,
      padded with '*' (never "**********") byte 18      'C' bytes 19..22 ip
      bytes 23..26 gateway bytes 27..30 netmask bytes 31..34 dns1 (zero when
      none) bytes 35..38 dns2 (zero when none) byte 39      DHCP flag,
      0 or 1 byte 40      encryption flag, 0 or 1

  41 bytes.
  The static write on the wire carried
  `c0a801de c0a80101 ffffff00 c0a80101 00000000 00 01` (192.168.1.222/24,
  gateway and DNS 192.168.1.1, DHCP off, encryption on);
  the DHCP write afterwards was the same bytes with the DHCP flag `01`.
  The encryption flag (1 on that Cube) was copied unchanged;
  Massimo copies it from a `c` read too.
- The Cube answers `C` with one status byte: `01` after a static write,
  sent **from the new address** within 30 ms, so the address applies at once;
  `02` after a write that turns DHCP on,
  after which the Cube restarts by itself and takes a lease (2 = restart,
  as in the firmware update replies).
- The software sends `R` (reboot, with the serial) right after `C`.
  After the static write the Cube answered `R` with `02` from the new address;
  after the DHCP write the `R`s went unanswered because the Cube was already restarting.
  `massimo cube network` sends `R` after a status `01` only,
  waits a second for its answer and goes on without one.
- `R` alone restarts the Cube, which frees one that still holds a dead session
  ("Lessons from the hardware days", 2026-11-13).
  Massimo sends it only on a person's word, since a restart drops the radiograms
  the Cube has not delivered: **Reboot the Cube** in System settings → Cubes,
  `POST /api/v1/cubes/{sn}/reboot` from the server's discovery socket,
  and `massimo cube network -reboot`.
- After the move, the original software's own network dialogue failed to look
  the Cube up again although the `I` replies arrived,
  so it could not set DHCP back in the same run; a restart of the software did.
  `massimo cube network` finds the Cube again with `N` (at the old address,
  at the new one and, after a DHCP write,
  as a broadcast with the serial) and reads `c` from the address that answered,
  allowing a few seconds for the restart.

Run of `massimo cube network` against the same Cube
(2026-11-06, firmware 1.1.3):
a static write got status `01`, the `R` after it status `02`,
and the re-read after the restart answered at once at the same address with mode static.
A DHCP write got status `02` and the Cube restarted;
it answered pings again about 30 to 40 s after the write and then reported DHCP
at its lease, with the static values written before as the stored fallback.
`cube network` therefore waits up to 60 s after a DHCP write or a status `02`,
sending `N` every 2.5 s (unicast to the old and new addresses,
broadcast with the serial).

Because the serial selects the Cube, `C` also works as a broadcast,
the way back for a Cube on a wrong address (`cube network -sn <serial> -broadcast -dhcp`).
It first sends `c` the same way and, when the Cube answers,
writes its stored addresses and encryption flag back with only the DHCP flag changed;
without an answer it sends zeros for the addresses,
which then replace the stored fallback.
Not tried on hardware.

Firmware update: `N`, `I`, `B` (then wait for the bootloader to answer `N`),
`U`, then one `W` per frame (`index16, length16, data`,
reply `status, index16` with status 0 fail / 1 ok / 2 restart),
then wait for the reboot.
The frames come from `firmware.enc` in the jars: ASCII hex,
each frame `length16` + data,
1170 frames alternating 274 and 18 bytes plus a final 34.
**The PC software does not decrypt it**;
the content has the entropy of ciphertext and the key lives in the Cube's bootloader,
so the firmware cannot be analysed from the software alone.

## Lessons from the hardware days

What the days at the Cube taught beyond the protocol lines,
kept here because they cost time to learn.

- A Cube with a client refuses a second client's SYNs
  with a reset that has sequence number 0 and no ACK,
  which Linux ignores in SYN-SENT (2026-11-13, firmware 1.1.3, tcpdump on a Pi
  while `serve` held the Cube):
  a direct test connection times out and looks like a dead Cube.
  Test through the proxy.
- A Cube that moved networks or booted during an unstable network can answer
  ping but not TCP 62910 or UDP 23272; a power cycle fixes it.
- Removing the IP address `serve` used as its source before restarting `serve`
  leaves the Cube holding a dead session, since the FIN cannot be sent;
  the Cube needed a power cycle.
  Restart `serve` first, then change addresses.
  Linux picks the first static address on the interface as the source for Cube
  connections, not the DHCP one.
  A UDP `R` frees such a Cube without the power cycle (the next entry).
- An outage of the network of the box running `serve` leaves the Cube holding
  `serve`'s connection after `serve` gave it up, and the Cube refuses `serve`
  until it lets go (2026-11-13, firmware 1.1.3, measured with tcpdump on a Pi):
  - The owner rebooted the router, so the box's link went down and up four times
    in about a minute.
    The two Cubes whose connections were idle were lost after 26–30 s:
    the keepalive (15 s idle, 5 s apart, 3 probes) ended them,
    with "read: connection timed out",
    and the kernel's reset never reached the Cubes.
    The three Cubes in the middle of a poll kept their connections:
    TCP retransmits unacknowledged bytes for many minutes,
    and keepalive probes wait until they are acknowledged.
  - The Cubes kept the dead session and answered every new SYN with a reset
    with sequence number 0 and no ACK.
    Linux ignores such a reset in SYN-SENT,
    so every dial ended in "i/o timeout".
    This is the refusal a second client meets (the first entry),
    with `serve` its own second client.
  - The refusal ended by itself after 41½ minutes,
    for both Cubes at the same second.
    In a reproduction, which dropped the box's traffic to one Cube's port 62910
    for 26 s with an nft rule, it had not ended after 15¾ minutes.
  - A SYN from the dead connection's own address and port got no answer at all,
    not even a challenge ACK, so the kernel cannot reset the old connection,
    and the sequence number for a reset written by hand is unknown.
  - A UDP `R` (`"eQ3Max*\0"`, the serial, `R`, to port 23272) freed the Cube:
    it stopped answering ping at once, answered again within 43 s,
    and `serve` reconnected 61 s after the `R`.
    A restart drops the radiograms the Cube has not delivered yet (below).
- Two routers on the same 192.168.1.0/24 (wired and Wi-Fi) on one box make
  routing ambiguous; the Wi-Fi side needed SO_BINDTODEVICE.
- A Cube restart drops undelivered radiograms.
  A device move whose radiograms are lost leaves the metadata right and the
  device's links half done; the only sign is the device's link_error flag,
  and the fix is repeating the move.
- A window contact fetches radiograms only right after it transmits
  and not always all at once: a move needed two window cycles per direction,
  with an error reset first.
  Read the pending count fresh from the Cube to know when a move is done.
- Functional link check for a contact: window open,
  that room's thermostat goes to its window-open temperature within a minute,
  other rooms do not react, and it goes back after closing.
- Cost: about 1.25 % duty cycle per radio configuration write,
  about 8 % per device move; 1 % per hour is about 36 s of air time.
- The Cube sends its H line (budget, free slots,
  hence pending radiograms) only when a connection starts and in S replies;
  no command asks for it.
  The Cube changes a device's C line only after the device acknowledged (1 to 4 min);
  the setpoint in L also follows the device's acknowledgement,
  the mode its next report.
- The Cube answers UDP discovery only to port 23272,
  whatever the request's source port, so on the box running `serve`,
  `massimo discover` sees only `serve`'s own proxy answer;
  use `POST /api/v1/cubes/discover` there.
  `serve` shares the port (2026-11-14, measured on Windows 11 and Linux
  with Java 8's `MulticastSocket`, as the original software 1.4.6 binds it):
  a unicast datagram to a shared port reaches one socket, a broadcast all.
  Between IPv4 sockets, Windows gives it to the one bound first
  and Linux to the one bound last;
  an IPv4 socket gets it before a dual-stack one, in either order
  (Linux with SO_REUSEPORT on the dual-stack one),
  so `serve`'s discovery socket is dual-stack.
  With the service's udp4 socket, bound at boot, the original software on the PC
  found no Cube: all ten answers on the owner's LAN went to the service.
  With the dual-stack socket, the service running beside it on Windows 11,
  the original software found all ten (2026-11-15,
  five Cubes on firmware 1.1.3 and another server's five proxies).
  Across Windows accounts, as between the service and a user,
  the port is shared only where the first socket set SO_REUSEADDR.
- The original software 1.4.6 (`MaxLocalBackend-1.4.6.jar`):
  its search (`CubeFinder`) opens `MulticastSocket(23272)` for each network interface,
  joins 224.0.0.1, sends the identify request to 255.255.255.255 and 224.0.0.1,
  listens 2 s and closes the socket again;
  it takes a Cube's address from the answer's source address,
  so another program cannot answer for a Cube.
  Its network settings and firmware update (`CubeUdpProxy`) open 23272
  for each operation and send to the Cube's address.
  GitHub creates no push event for more than three tags pushed at once,
  which is unrelated to Cubes but was learned the same night.
- After a Cube restart, the eco switch stays "not reported" until someone presses it;
  harmless.
- A device's transmit error (the L entry's error flag,
  0x08 of the first flags byte) says that the Cube's last radiogram to the device failed,
  and it stays until `r:` or a Cube restart (Cube firmware 1.1.3,
  the owner's Cubes, 2026-11-13 to 15,
  and the original software's logs of 2026-02-12 to 03-05):
  - The names cross: the original software 1.4.6 reads this bit as its radio
    error (`DeviceStateSerializer`: `BITPOS_RADIO_ERROR` 3 of byte 5),
    the device's `RadioState` with byte 4,
    and names byte 6's 0x40 `transmitError`
    (`@DeviceStateParameter(bytePos=1, bitPos=6)` on every device type,
    the setter's parameter called `unreachable`),
    which is Massimo's `link_error`.
    So Massimo's "transmit error" is the original's radio error.
  - A radiogram the device does not answer sets it:
    nearly always the Cube's own time push after its restart,
    to a device it has not heard yet (byte 4 0x03),
    and also a client's radiograms, such as a removal's link changes (0x21).
  - The device's own reports never clear it:
    one wall thermostat carried it for a day while reporting every few minutes,
    and the original software's logs show no change in 19 hours on one Cube
    and in 10½ days on another.
  - `r:` clears it at no radio cost:
    five of five resets were answered with the duty cycle and the free memory
    slots as before (one `r:01,<radio address>` through `serve`'s proxy answered
    `S:03,0,32`, and four in the original software's logs, one of them on a
    Cube with a single slot free),
    and the next device list, 2–13 s later, had the flag cleared,
    for a device the Cube had not heard since its restart too.
    So `r:` is the Cube's bookkeeping, not a radiogram;
    a reset device stayed clear (3½ days and 17 hours, the longest watched).
    Massimo's queue therefore sends a command of `r:` lines alone past its
    holds for the duty cycle and the free slots (AP RadioHealth v1.2, D183-B),
    and a command with a radiogram waits as before.
  - A Cube restart clears every flag.
    A Cube that does not hear a device by its first wakeup and time push
    flags it again within minutes (four devices within 6 minutes,
    2026-02-19); one that hears them does not:
    a Cube whose thermostats all reported within 5 minutes of its restart
    flagged nothing in the next 13 hours (2026-11-14),
    nor its six window contacts without batteries.
  - A room command to a room whose members were all flagged was accepted (not discarded,
    one slot) and never carried out, twice (2026-11-13 and 14);
    the original software resets every flagged device of the room before a room
    command (the LAN commands verified against it, above).
    Massimo's queue does the same since AP RadioHealth v1.2: before a
    room-flagged radiogram, one `r:01` for each device whose C line names
    the room and whose error flag is set, none for the link error alone,
    and after a discard the same resets and one retry.
    The same holds for every flagged device in a command's scope
    (RadioHealth.D182-A): a radiogram sent to a device directly,
    such as the room configuration write's 0x11 and 0x12 to each thermostat or a
    copy's steps, gets one `r:01` for that device first,
    once per device and command. And `serve` resets a flagged device that
    reports, at most once a day (the log's `error_reset`):
    the device answers again, so the Cube's next radiogram to it has a chance,
    and nothing else would clear the flag.
- A radiogram for a device that does not answer holds its memory slot,
  without radio time, until the device answers or the Cube restarts,
  and a Cube with no slot left discards every command
  (the original software's logs of 2026-02-19, Cube firmware 1.1.3:
  a room setpoint took a Cube's last slot of 50 and held it at 0 % duty
  for at least 4 hours, and the next room setpoint was discarded).
  The same Cube still had one slot free when it was restarted on 2026-11-14;
  the restart freed all 50, and they stayed free at its eleven greetings of
  the next 13 hours, a command taking a few of them for minutes.
  A window contact woken with a new battery and three window cycles before the
  restart had freed none, so the radiograms were for other devices;
  the Cube does not say which.
- Removing a device that answers from its room (2026-11-15, Cube firmware 1.1.3,
  one of the owner's Cubes,
  a radiator thermostat from a room with four other members): Massimo's removal,
  a room wakeup, then 0x21 to and from each partner (eight radiograms) and 0x23,
  was discarded by the Cube twice, with 48 slots free, before `t:` was sent,
  and within a minute the room's five members were flagged with byte 4 0x21.
  The original software then removed it with a room wakeup,
  an `r:` for the leaving device,
  **one** 0x21 to the room as a group (`s:` flags 0x04, the room,
  a member as the recipient,
  the leaving device's address and type as the payload),
  which took a slot for each remaining member (49 → 45) and was accepted
  although those four were flagged,
  then `t:01,1,<address>` and `m:` without the device.
  So a removal sends no 0x21 to the leaving device and no 0x23;
  which of Massimo's lines the Cube discarded is not known.
  The removed thermostat came out factory-reset (the owner, at the device,
  when it was paired with another Cube the next day, as a new device):
  `t:` does make the Cube send the device a factory reset, as FHEM notes.
- A wall thermostat with new batteries reports a measured temperature of 0
  in its L entry until it has measured (2026-11-13, Cube firmware 1.1.3,
  seen as 0.0 °C in a room on the owner's Cube):
  0 means "not measured", as it does for a radiator thermostat,
  and Massimo keeps the last measured value meanwhile.
- The original MAX! software cannot find a Cube again in the same run after it
  moved the Cube to a static address; a restart of the software does.
- A Cube can list an entry at radio address 000000 (2026-11-13 and 14,
  Cube firmware 1.1.3, one of the owner's Cubes,
  read from its own greeting with nothing sent):
  its L line holds `0b 00 00 00 09 00 …`, 000000 without flags,
  and its greeting a C line `C:000000,…` of 207 bytes, length byte 0xce,
  address and type bytes zero: type 0 is the Cube's own,
  but the line is no device's configuration,
  and the decoder refuses it as such (`cube.ErrZeroAddress`),
  not as a Cube's configuration, which needs 238 bytes.
  No C line of a device and no room name it, and no record says how it came.
  Read again on 2026-11-29 (Cube firmware 1.1.3) through the proxy of a `serve`,
  which repeats the kept line as received,
  the C line is all zero but its length byte and its last three bytes,
  `07 18 30` at 0xcc: where a wall thermostat's record has its offset (0.0 K),
  its window-open temperature (12.0 °C) and its boost (5 minutes at 80 %),
  the factory defaults of the three.
  207 bytes is a wall thermostat's record exactly (0x16 + 182 + 3):
  that Cube's six wall thermostats send theirs of that length,
  length byte 0xce, one of them with the same three bytes at its end
  (its backup of 2026-11-23),
  so the line reads like a wall thermostat's slot cleared but for its tail.
  The Cube's own C line, at its own address, is 238 bytes and reads.
  Massimo shows no device there and keeps both lines as received,
  so that its proxy and a backup give what the Cube gave;
  `serve` warns of them at the first greeting that has them,
  and logs them at debug while later greetings repeat them,
  a re-read's (`refresh_interval`) among them.
  Nothing is sent to 000000 as a device (`cube.CheckZero`):
  removing a device makes the Cube send a factory reset to its address,
  which to 000000 could reach more than intended.
  A room's radio command, which may carry 000000 with the room flag,
  is not refused.
  Clearing the entry is left to the owner, outside Massimo.
  It was cleared so on 2026-12-08 (Cube firmware 1.1.3, the same Cube),
  with `serve` stopped and a plain TCP client on the Cube's own address:
  after the greeting, `l:` was answered at once,
  `t:01,1,AAAA` with `A:` and nothing else within 30 s,
  and the next `l:` listed 25 entries instead of 26, none at 000000;
  the next greeting had neither that entry nor the C line.
  A paired device that never answers stays after the same `t:` ("Pairing a device,
  as the original software does it"); this entry went at once.
  The duty cycle rose from 13 to 24 % within those 34 s,
  and the free memory slots stayed at 50.
  The other 25 entries read as before, one's temperature byte aside,
  their error and link-error flags as they were,
  and in the 17 minutes after, two devices went on reporting temperatures
  and none showed a new error.
  An attempt of 2026-11-30 got no reply and left the entry:
  its `t:` went out on a timer, before the greeting had ended.
- Repairs, moves and a pairing through Massimo, read from its log (2026-11-16,
  Cube firmware 1.1.3, two of the owner's Cubes):
  - A room's re-link, adding only (a room of a wall thermostat and two
    radiator thermostats): one command per member after the room's wakeup,
    12 radiograms in all, every one accepted; the free slots went 49 → 38
    and were all back within 6 minutes.
    One radiator thermostat had failed the Cube's wakeups before it
    (byte 4 0xF1) and kept failing them after it,
    taking a room setpoint only after 680 s:
    a re-link mends links, not a weak radio path.
    Its link error, set for 101 hours,
    had cleared at a report of its own shortly before.
  - A move of a radiator thermostat into an empty room:
    the wakeup and the four radiograms of the unlink half,
    then the 0x22 for the new room, were accepted,
    but the device failed the 0x23 (flagged 10 s later,
    byte 4 0x23) and its C line kept the old room;
    Massimo's check of the C lines against the room list warned of it at the next C lines,
    6 minutes later.
    One slot was still held 12 minutes after the move and was free 3½ minutes after that.
    The test Cube showed the same pattern on 2026-11-26 (the next entry):
    a device refuses a 0x23 of a room its C line does not name,
    and a 0x22 after the new room's wakeup does not reach a device that is
    not in that room's group yet.
    The move back sent one radiogram out of the empty room and the link
    half into the old one; the Cube discarded one of its lines,
    took it after an `r:` and one more send,
    and the next device list had both radiator thermostats' error flags cleared.
  - The copy of a move or a pairing sends 0x40 auto with temperature 0,
    as the original software does: the moved thermostat went to auto,
    16 °C, while its room's other two were manual at 5.5 °C.
    Massimo's room checks,
    which leave a room alone until a structure change's read-back has ended,
    reported the disagreement once it had lasted 10 minutes after that,
    and re-sent the state most of the room's thermostats showed (manual,
    5.5 °C) as one room command 11 minutes later;
    the moved thermostat took it within 11 s.
  - Placing a radiator thermostat whose C line named no room into the room
    its list names (a wakeup and three radiograms):
    its C line named the room 18 s later.
    The room's wall thermostat, which had reported a link error before,
    still reported it half an hour later.
  - A factory-fresh radiator thermostat paired and put into a room with a wall thermostat:
    three link radiograms and the copy were accepted,
    one slot held for over 12 minutes.
    It measured 15.9 °C before it was mounted and 11 °C on its cold radiator,
    and then showed "window open" on its display while the wall thermostat did not;
    both kept the same setpoint, as linked partners pass it on.
    Massimo reads no window-open state of a thermostat from its L entry.
  - A radiator thermostat whose batteries were taken out and put back
    (for its calibration on the new radiator) first reported manual,
    20 °C, with the link error set; 30 s later its link error was clear
    and its setpoint its room's, 4.5 °C, from its wall thermostat partner,
    with nothing sent by the Cube.
- Set group, remove group and wakeups on the test Cube (2026-11-26 and 27,
  firmware 1.1.3, one radiator thermostat alone in its room;
  through the proxy of the owner's service on 2026-11-26,
  later straight to the Cube with the service stopped;
  each probe a 0x22 that set the room the C line named already,
  which changes nothing):
  - **A room's wakeup reaches only the devices whose C line names the room.**
    After a 0x23 had left the thermostat in no group,
    the original software's move of it into a new room (`z:1e,G,<old room>`,
    0x23 of the old room, `m:` without it, `z:1e,G,<new room>`,
    0x22 of the new room, `c:`, `z:1e,G,<new room>`,
    0x11) was accepted line by line but for the 0x11, which the Cube discarded;
    the thermostat took neither the 0x23 nor the 0x22 and was flagged with 0x23,
    its C line in no room, the Cube's room and device list without it,
    while the original software showed it in the new room.
    A device wakeup, `z:1e,D,<rf>`, woke it: accepted with `A:`,
    2 to 3 % of the duty cycle, a slot held for at least a minute, no flag;
    the 0x22 right after it took.
    The same thermostat in no group took a room setpoint addressed through it,
    as Massimo addresses a room, at 17 % of the duty cycle in one radiogram;
    whether a member the address does not name takes it was not tested.
  - **A wakeup keeps a device awake about a minute, whatever its value.**
    On one standing LAN connection (2026-11-27,
    the readings from `r:` answers every 2 s),
    radiograms 10 to 60 s after `z:1e,G,<room>` were cheap (0 to 1 point of the
    duty cycle,
    the slot back in 2 to 5 s) and the one at 70 s was not (4 → 12 %,
    the slot not back within 8 s); after `z:05,G,<room>` the same,
    cheap up to 60 s and 16 → 24 % at 70 s.
    Through the service's proxy on 2026-11-26 the window ended between
    45 and 60 s in one run,
    and in another a radiogram at 70 s was cheap and one at 4 minutes not.
    So it ends near one minute, a few seconds either way,
    and the value does not set it, at least from `05` to `1e`.
    Radiograms 10 or 15 s apart inside the window did not prolong it.
  - **A wakeup ends with its LAN connection**, or at a new client's greeting:
    sent on a connection of its own that closed at once,
    no wakeup held, `z:05`, `z:1e` and `z:3c` alike,
    the first radiogram 12 to 17 s later costing 5 to 6 points each.
    Massimo's server and the original software keep one connection,
    so their wakeups hold;
    `massimo cube`, a connection per call, cannot use one.
  - **What the radio costs:**
    a wakeup about 3 points of the duty cycle,
    a radiogram to a sleeping device 8 to 11;
    one radiogram stayed pending 56 s and cost 59 points (through the proxy,
    an `r:` every 2 s), why is not known.
    Two `r:` lines while a radiogram was pending added nothing
    (9 points against 11 without): `r:` does not make the Cube send it again.
  - **The duty cycle is the air time of the last hour**:
    it held at 46 % for the 30 minutes read with nothing sent,
    each entry leaving the count an hour after it was spent.
  - **`r:` takes the address in base64**:
    one with the address in hex was refused (`S:…,1,…`).
- A move out of a room with a wall thermostat failed on the test Cube (2026-11-27 and 28,
  firmware 1.1.3, the Cube at .211; a radiator thermostat, the RT below,
  and from 2026-11-27 18:06 a wall thermostat, the WT,
  which the owner's service paired into the RT's room 7 and linked with it;
  Massimo's move through the service, the rest straight to the Cube,
  the service stopped):
  - **The RT held another room than its C line named.**
    Two moves of the RT into the empty room 1 left its C line at room 7:
    Massimo's (2026-11-27 19:41) and the original software's (2026-11-28 10:44,
    the moves under "Pairing a device, as the original software does it").
    At each 0x23 of room 7 the RT was flagged with byte 4 0x23,
    at 19:41, 19:52 and 10:34,
    the last within 3 s of a plain send, right after it had taken a 0x21:
    it heard the 0x23 and refused it.
    It took the 0x22 of room 7 without a flag (20:03, 21:53),
    and removing its link to the WT first changed nothing (10:34).
    At 14:24, after an `r:` and its own wakeup, it took the 0x23 of room 1:
    its C line's room byte read 0 within 3 s, no flag.
    So it held room 1 while its C line named room 7, at the latest from 19:41.
    How it came to is not known:
    that afternoon, alone in room 7,
    it had taken a radiogram after room 7's wakeup at no cost,
    and nothing was addressed to it before 19:41
    but the WT's pairing and placement at 18:06, the links to it among them;
    the Cube restarted at 18:16.
  - **The Cube most likely sent the 0x23 of the C line's room itself**
    before a 0x22 that named another room (13:33):
    only room 1's wakeup and the 0x22 of room 1 were sent,
    yet the queue held two slots where the 0x22 needs one,
    and the RT was flagged with byte 4 0x23, where it had been 0xF1.
    After an `r:` it was flagged again with no air time spent,
    two slots still held.
    The RT showed CAL, its decalcification, from about noon,
    so whether it refused that 0x23 or did not answer is open.
    No 0x22 of room 1 reached the C line while room 7's 0x23 failed:
    neither Massimo's at 19:41, nor the original software's at 10:45,
    nor this one.
  - **After the 0x23 of room 1, three 0x22s of room 1 were flagged**,
    each within 3 s and with no air time after the wakeup, byte 4 staying 0x23:
    3 s after the 0x23, at 16:53 after an `r:`,
    and at 17:10 with the RT taken out of the room list first,
    as the original software writes the list between its 0x23 and its 0x22.
    Whether the RT refused them or the Cube failed them is not known.
    The owner then paired the RT again, which cleared it (the next entry).
  - **The links:**
    after the 0x21s to both, the RT's taken at 10:34,
    the WT's most likely at 19:41,
    the RT and the WT no longer set each other (the owner's check).
  - **What the radio cost:**
    one point of the duty cycle is about 0.36 s of air time,
    100 % being the 36 s an hour allows.
    From the evening of 2026-11-27 on,
    the first radiogram to the RT after a wakeup, room 7's or its own,
    cost 3 points, about a second of air time;
    that afternoon, the RT alone in room 7, it had cost 0.
    The next one went plain, at no cost.
    The original software's move cost 12 points.
    With nothing sent, the duty cycle rose by 15 points at 17:06 and 17:07,
    and the slot the 0x22 of 16:53 held came free:
    the Cube spends air time on a radiogram pending for a flagged device
    before it gives it up.
    `r:` clears the flag, but a pending radiogram sets it again (13:34).
  - **Byte 4** showed 0x23, 0x21, 0xF1, 0x03 and 0x09
    (the byte at offset 4 of an `L` entry, above).
- Moves on the test Cube from a clean state (2026-12-09, firmware 1.1.3,
  the Cube at .7, the one of the entry above;
  the RT alone in room 1 since it was paired again on 2026-11-28, no flag;
  the WT in room 7, its battery out until after T1;
  through the proxy of the owner's service, v0.17.0-alpha.1-671,
  each C line read from the service's re-reads); each move took:
  - T1, room 1 into the new room 8:
    `z:1e,D,<rf>`, 10 s later the 0x22 of room 8;
    the C line named room 8 at the first re-read, 16 s later, no flag;
    then one `m:` added room 8, the RT its master,
    and left room 1 empty at 000000.
  - T2, room 8 into room 7: `z:1e,D,<rf>`, the 0x22 of room 7, the `m:`,
    then `z:1e,G,07` and the two 0x20s, the WT's with the room flag;
    the C line named room 7 in 15 s, no flag,
    and the RT and the WT set each other's setpoints from then on,
    as the owner checked.
  - T3, room 7 back into room 8: `z:1e,G,07` and the two 0x21s, the RT's first,
    the WT's with the room flag; `z:1e,D,<rf>`, the 0x22 of room 8, the `m:`;
    the C line named room 8 in 15 s, no flag, and they no longer did.
  - T4, room 8 into room 1, Massimo's move by the owner in the service's UI
    (its lines under "Pairing a device, as the original software does it"):
    `z:1e,G,08`, the 0x23 of room 8;
    `z:1e,G,01`, `z:1e,D,<rf>`, the 0x22 of room 1;
    the `m:`; the room's mode alone, room 1 holding no other RT or WT;
    the C line named room 1, no flag,
    and the service's read-back said the move was done 12 minutes later,
    the free slots back at 49.
  - So a move takes with the explicit 0x23 (T4) and without it (T1 to T3),
    out of and into a room with a WT and into a new room.
    Whether the Cube sent a 0x23 itself in T1 to T3 is not visible:
    the fewest free slots were the wakeup's and the 0x22's.
  - T4's room list kept every master:
    room 1 stayed at 000000 with the RT in it,
    and room 8, left empty, still named the RT.
    The RT took the owner's two room setpoints of room 1 at 000000,
    before the owner repaired the master the service's check reported.
    Massimo's move sets both rooms' masters since AP FakeGroup (Block 6).
  - A wakeup cost 0 to 3 points of the duty cycle, a radiogram sent plain 0.
    Between T2 and T3 the duty cycle rose from 13 to 39 %
    with nothing sent by the proxy's client or the service:
    radiograms of the Cube's own, one or two pending on and off
    since the WT's battery was back; which ones is not known.

## Open questions

- Does `i:00000000,00000000` start the Cube's polling immediately,
  and at which rate?
- What does the Cube POST while polling (state? only `H:`?), and in which
  form does the portal deliver commands (`s:`-style lines in the reply?).
- ~~Is the IV identical on every Cube or per device?~~ Per device:
  two Cubes (KEQ…, JEQ…) have different IVs (2026-11-04).
- Meaning of the `i:` reply fields.
  The LAN command is `i:<interval>,
  <token>`; the reply has a third field. Hypothesis to test with long
  measurements: the first field sets the poll interval (0x51b1 = 20913; in
  tenths of a second that is 34.9 min, in the range of the gaps seen).
- The third `B:` field is "remote access enabled".
- Does the Cube's push after a `v:` with the time reach every device,
  and what does it cost each?
  A radiator thermostat shows no clock, so it was not seen (2026-11-27).
- Whose clock does a radiator thermostat's change show
  in a room with a wall thermostat of the same week programme?
  With different programmes it did both:
  it switched at its own points and took the wall thermostat's
  ("How devices report", 2026-12-28).
  The estimate of a device's clock takes each device's changes as its own clock's;
  one that took the wall thermostat's would show that one's clock instead.
- Which bits of byte 6 say that a window contact is open?
  Massimo reads bit 0x02;
  the original software 1.4.6 counts bits 0-1 with the value 1 or 2 as open,
  so the two differ at 1 and 3.
  No contact in the original software's logs or in the backups read with them
  ever reported, so they do not settle it.
  The raw `L` entries of one contact, window open and closed, would settle
  it.
