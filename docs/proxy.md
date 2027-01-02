# The LAN proxy: `massimo serve` as a Cube

The Cube serves a single TCP client on port 62910.
While `massimo serve` holds that connection, every other program waits:
the other massimo commands, the original software, FHEM, openHAB.
The server therefore answers as a Cube itself, on every interface, port 62910,
and the other programs connect to the server instead.
Only the server talks to the Cube,
and its command queue sees every radio command,
so the duty cycle and the memory slots are accounted for once.

**The proxy has no authentication, like the Cube: bind it to a trusted LAN.**

```bash
massimo server run                       # proxy on :62910, discovery on UDP 23272
massimo server run -proxy 192.168.1.5    # one interface
massimo server run -proxy off            # API only
massimo server run -proxy KEQ0000200=:62910 -proxy KEQ0000100=:62911
```

Without `-proxy`, each Cube listens on its `MASSIMO_CUBE_<SERIAL>_PROXY` address,
which is also the address clients use,
the Cube of a plain `MASSIMO_CUBE_ADDRESS` on the plain `MASSIMO_CUBE_PROXY`,
beside other Cubes too,
and a single Cube without that variable listens on `:62910`.
With several Cubes each `-proxy` listener names its Cube,
or `-sn <serial>` restricts the server to one Cube.
Discovery is answered only for a listener on port 62910,
since a discovery reply carries no port.

A listener that cannot listen is tried again until it does:
an address the host does not carry yet,
such as a second address that is added later or that the network manager
brings up after `serve` starts, or a port another program still holds.
The first try is at the start, or when the proxy address is set;
the next after a second, the wait doubling up to 30 seconds.
`serve` logs `proxy listener not started` at Error with the reason
the first time and whenever the reason changes,
each further try only at Debug,
and `cube proxy listening` once it listens, with the number of tries it took.
A listener that fails while it listens, which is rare,
logs `proxy listener failed` and is tried again the same way.
Until it listens it is neither among the Cube's `proxy_listening`
nor in the discovery replies.

## Several Cubes on one host

A discovery reply carries no address either:
the client connects to the IP the reply came from, port 62910.
So every Cube needs an IP of its own on the host.
Give the host a second address,
on Linux for example `ip addr add 192.168.1.47/24 dev eth0` (or the equivalent
in NetworkManager so it survives a reboot), and set

```bash
MASSIMO_CUBE_KEQ0000200_PROXY=192.168.1.44
MASSIMO_CUBE_KEQ0000100_PROXY=192.168.1.47
```

The server then listens on each address and answers discovery for each
Cube from its address, on one shared UDP socket.

## Switches, and no sign-in

The proxy has no sign-in.
Any client on the LAN that reaches a listener reads and sets every room of its Cube,
apartments or not.
The apartments' scopes, which keep a guest to the rooms of a stay,
bind the API and the apps, not this port.
On a LAN the guests share, stop the proxy,
or the listener of the Cubes they could reach.
Home Assistant's `maxcube` integration reads through the proxy
([homeassistant.md](homeassistant.md)), so it stops with it.

Two switches stop a Cube's listener, and it runs only where both are on:

- the setting `proxy.enabled` (`GET`/`PUT /api/v1/settings`, on by default)
  for every listener;
- the Cube's own `proxy_enabled` (`PUT /api/v1/cubes/{sn}`, on by default).

A stop frees the port at once,
closes the clients connected through it,
and takes the listener out of the discovery replies.
The listener is kept as it was,
with its address, its discovery serial and its Cube's `-proxy-serial`.
Turning the switches on starts it again there,
not worked out again from the Cube's row;
an address or serial put meanwhile replaces it.
A port another program took meanwhile is tried again as above.
Turning the setting on starts only the Cubes whose own switch is on.
The Cube's `proxy_stopped` says which switch keeps a listener stopped
(`server` or `cube`),
and `cube_proxies` of `GET /api/v1/system` lists it
with `listening` false and `stopped_by`.
A server that starts with the setting off starts no listener
and keeps them as stopped ones.
The switches are stored and survive a restart;
a restore brings back the switches of its backup.

Where serve's `-proxy` fixes the listeners, the command line decides.
Both switches are stored and stop nothing:
the setting shows `fixed_by` `-proxy`,
its `in_effect` saying whether a listener runs at all (false for `-proxy off`),
and the Cube shows `proxy_fixed_by`.
A start without `-proxy` takes them, as it does a changed proxy address.
The environment and the settings file have no line for the switches.

With the proxy off, the other massimo commands (`massimo cube status`, `cube backup`,
and the rest) try the proxy first, as below, and then the Cube itself,
which the running server holds, so they wait or fail until the proxy is on.

The log's alert `proxy_apartments` ("shared LAN", at warn) says all this
while some listener of a served Cube runs, bound or retrying,
those fixed by `-proxy` included,
and not only held closed by the maintenance mode,
and an apartment has a user,
a live stay of a live user in a live apartment that is current or coming
(docs/api-v1.md, "The shared-LAN alert").
It names no room, Cube or apartment, only the occasion and two counts.
The server settles it when either ends, a holder of `settings` may settle it
by hand, and after that it stays quiet, through a restart too,
until the condition has ended and formed again.

## Clients find the proxy by themselves

Set `MASSIMO_CUBE_<SERIAL>_PROXY=<server host>` in `.env`.
Every command except `serve` then connects to the proxy when it answers within
two seconds and to the Cube itself otherwise,
so the `cube` commands (`cube status`, `cube watch`, `cube backup`,
`cube restore` and the raw lines)
work the same whether the server is running or not.
`-addr` bypasses this.
While the server is not connected to its Cube, the proxy refuses them,
and `cube status`, `cube backup` and `cube restore` end after 30 s with
`no greeting from <address> within 30 s` ("What a client gets").

`massimo discover` lists the proxy among the Cubes, marked `proxy`,
and the servers that announce themselves by mDNS in a table of their own
(docs/admin/cli.md, "Command line").
The proxy answers a search with the serial of the Cube it serves,
unless `-proxy-serial` gives another,
once the Cube has sent its first greeting, which carries the serial;
a search then hears that serial twice, from the Cube and from the proxy:
`discover` lists both answers, each with its address and MAC.
It tells the proxy's by the MAC, which the client's ARP cache has for the
address that answered:
a Cube's begins with eQ-3's `00:1a:22`,
the proxy's is its host's network card's.
Where the cache has none (the server on the same box as `discover`),
the address decides: it is an announced server's.
The Cube's discovery reply has no field for a MAC address,
so the proxy cannot announce one inside the Cube protocol, and need not.

## What a client gets

On connect, the greeting a real Cube sends: `H` with a fresh connection id,
the current duty cycle, free memory slots and clock, then `M`,
the `C` line of every device and `L`.
A client is greeted while the server is connected to the Cube.
Otherwise it waits up to 15 s for the connection,
which covers the server's start and its own reconnects:
the refresh, a follow-up after a write, a new address.
Without the connection the client is refused, as at a start without the Cube:
its connection is closed without a greeting, and the log says `proxy_refused`.
After the greeting a client gets only the replies to its own lines, in order:
the original software takes the next line it reads for the reply to the command it sent,
so a line it did not ask for makes every later reply one line late ("S:
expected", "ACK expected").
A change of the Cube's state therefore shows at the client's next `l:`,
which the original software sends every 10 s.
Several clients may be connected at the same time.

| Client line | Handling |
|---|---|
| `l:` | answered from the server's copy, the Cube is not asked |
| `c:<rf>` | answered from the server's copy; passed through when unknown, and the answer added to the copy |
| `q:` | closes the connection |
| `s:`, `r:` | passed through the queue; the Cube's `S:` is relayed |
| `m:` | passed through, `A:` relayed, the server's copy of the metadata updated |
| `z:`, `t:`, `v:`, `f:`, `u:`, `i:`, `w:`, `e:`, `d:` | passed through, the reply relayed |
| `a:` | the factory reset: passed through only in an opened window, see "Factory reset" |
| `n:`, `x:` | pairing through the server, see below |

A command that addresses radio address 000000 as a device is not passed on,
since no device has that address:
an `s:` to it, or one that adds or removes it as a link partner,
whatever device the line is for,
and a `t:`, an `r:` or a `z:` that names it.
Nothing of it reaches the Cube, it has no row of the commands,
and the client gets no reply to it.
The log says `proxy_command_refused`, with the client's address
and without the device the line was for.
A room's `s:` command, which carries 000000 in place of a device, passes.

Passed-through lines go to the Cube exactly as sent, one queue entry per line,
in order with the server's own commands.
The queue adds no wakeup or error reset for them:
a client that speaks the protocol sends its own `z:` and `r:` lines,
as the original software does.

A client's radio write (`s:`) that the Cube took is followed up as the server's
own writes are (docs/admin/server.md,
"Refresh, poll and a lost Cube"):
after a configuration write (week programme,
preset temperatures, valve settings,
room group) the server reads the device's `C` line again for about six minutes
until it shows what was written (docs/api-v1.md,
"Writes confirmed by the devices"), or for a write that does not decode,
a room group's, until it changes,
for every thermostat of the room when the write was addressed to the room;
a radiogram that changes nothing,
whose values a device's `C` line shows already,
is read again once only for that device,
unless an earlier write to it is still awaited,
such as the client's radiogram before it that changed something (docs/api-v1.md,
"Writes confirmed by the devices");
after any radio write it reconnects once for the budget if radiograms were pending.
A setpoint, a key lock and a display mode are confirmed by the devices' states instead,
as the API's own are (docs/api-v1.md, "Writes confirmed by the devices"):
a room-flagged one by every visible thermostat of the room (the wall thermostats
alone for the display), a direct one by its device;
one whose radiogram does not decode is not.
Its `unconfirmed` line in the log has the `source` `proxy`.
A link re-reads nothing.
A write the Cube discarded is not followed up.

## Hidden devices

The devices of room 255 and those on the server's hidden list
(`MASSIMO_CUBE_<SERIAL>_IGNORE`,
see docs/admin/configuration.md) are hidden from proxy clients too:
they are left out of the greeting's metadata and C lines and of every L line,
so `cube status` on another computer and the original software do not show them.
Room 255 itself is hidden as well;
the original software allocates the lowest free id and never reaches 255,
so it cannot reuse it.
Any other room of hidden devices stays visible, empty.
Park devices that never report in room 255 by editing a backup (the room id
and the devices' `room_id`) and restoring it with `massimo -show-hidden cube restore`,
which moves the devices and sets the Cube's room byte for them.
A metadata write from a client is forwarded with the hidden devices and their
room put back, so a client that never saw them cannot remove them from the Cube;
the server logs when it does that.
A delete command (`t:`) naming a hidden device is refused for that device and logged:
the others in it are deleted,
and when none is left the proxy answers the client itself without sending anything,
so a client cannot delete a hidden device (and make the Cube send it a factory reset).
The Cube answers a `t:` with an `A:` line for each device it names,
each when it is done with it;
the server waits for all of them before the next command,
and the client gets one for each device it named, the hidden ones included.
`server run -show-hidden` switches all of this off.
Once the Cube answered a client's `t:`,
the server's copy forgets the devices it deleted,
as after `DELETE /api/v1/cubes/{sn}/devices/{rf}`,
so that the original software's deletions show at once.

## Virtual wall thermostats

With the Cube's option `proxy_virtual` on (the Cube's settings in the web UI,
or `PUT /api/v1/cubes/{sn}`),
the proxy shows its clients the API's view `virtual`:
every room has one wall thermostat, its virtual one (docs/api-v1.md,
"The virtual wall thermostat"), and the real wall thermostats are left out,
as hidden devices are.
The original software allows one wall thermostat per room and shows a room by it,
so it shows the room's temperature as Massimo's other clients do.
A client sees the change at its next connection.

Nothing of a virtual wall thermostat reaches the Cube:

- The greeting's room and device list names it in its room,
  its C line has a wall thermostat's layout with the room's presets and week programme,
  as `GET …/devices/{rf}` gives them for it,
  the room's by its one order (docs/api-v1.md, "The virtual wall thermostat"),
  and its entry in the L line has its state; `c:` and `l:` answer the same.
- A metadata write is stripped of the virtual wall thermostats,
  and the real wall thermostats are put back.
  One the proxy cannot read,
  such as a part after the first of a multi-part write,
  is not sent while the option is on; the client gets `A:`,
  and the log a `proxy_warning`.
- A set-temperature or week programme command to a virtual wall thermostat
  goes to its room, as a real wall thermostat's reaches its room.
  Settings, display, key lock,
  links and group go to the room's real wall thermostat; where there is none,
  the proxy answers with `S:` and sends nothing.
  A link with a virtual wall thermostat is a link with the room's real one,
  or answered the same way.
- A `t:` that deletes a virtual wall thermostat is answered and leaves it.
- The original software offers to move and delete a virtual wall thermostat as any device;
  a moved one is stripped from the metadata write as above,
  so it is back in its own room at the next connect.

Pairing a real wall thermostat through the original software is refused by it,
since every room shows one: pair it through Massimo's web UI,
or with the option off.
The option is off until a test with the original software has passed:
through the proxy with the option on, the greeting, a setpoint,
a week programme, a configuration,
a move of an RT into a room with a virtual wall thermostat,
a rename and a metadata write,
and nothing reaching a device it would not reach without the option.

## Pairing

`n:<seconds>` from a client starts pairing on the server,
the same mode as `POST /api/v1/cubes/{sn}/pairing` (docs/api-v1.md):
the server sends `n:` to the Cube through its queue,
and every `N` line the Cube sends while the mode lasts is relayed to that client
however late it comes, including the empty `N` line at the end.
A client that sends `n:` while pairing already runs,
from the API or another client, joins it and gets the lines from then on.
`x:` ends pairing for everyone; the Cube's answer to it, if any, is relayed.
The server fetches the C line of every device that joins,
so its device list and the API have the new device (in no room) at once,
and the `c:` the original software sends next is answered as well.
The rest of the original software's sequence, the wakeup, the links, the group,
the presets and the metadata write that puts the device into a room,
is passed through as usual.
Without a time, or with more than 255 seconds,
the proxy asks for 60 or 255 seconds, the longest a Cube keeps the mode
(docs/cube-protocol.md, "Pairing a device, as the original software does it");
its log names the time a client asked for where it was more.

## The log's repeated lines

Any program on the LAN may connect at any rate,
so the Cube's log does not get a line for each of a client's events:
the first is written at once,
and the equal ones of the next five minutes as one line,
"3 more events like #4711"
(`docs/api-v1.md`, "GET /api/v1/cubes/{sn}/events").
Expert mode shows each line's id;
a line that came in while the log was open shows it once the log is loaded again.
The stream and the server's own log get the same lines.

A client's commands that fail are counted too, by the device they were for
and its room,
or by the room alone where a room's command names no device
(radio address 000000 with the room flag):
the first is written at once,
and those of the next five minutes as "3 more failed commands of proxy clients like #4711",
whatever address they came from and whatever their error.
Ten devices or rooms have lines of their own in those five minutes;
one line counts the commands to the others.
Among the open alerts are the newest such line of a device or room and its count:
each settles the older ones.
Every command keeps its own row, with its outcome and the client's address
(`GET /api/v1/commands/{id}`).
A command refused for radio address 000000 ("What a client gets") is none of them:
it has no row, and its line, `proxy_command_refused`, is counted as the proxy's own are.

## Firewall

On a host with ufw, the ports to open on the LAN interface: 62910/tcp (proxy),
23272/udp (discovery), 5353/udp (the announcement by mDNS),
and the API's port when it listens on a LAN address (8099/tcp by default):

```bash
sudo ufw allow 62910/tcp && sudo ufw allow 23272/udp && sudo ufw allow 5353/udp && sudo ufw allow 8099/tcp
```

## Budget

When the duty cycle the Cube last reported is at or above 80 %,
a radio command from a client (`s:`, `r:`) is not sent;
the client receives `S:<duty>,1,<slots>`, a discarded answer,
which is what the Cube itself does at 100 %.
Below it the command is sent and the real answer relayed.
The server's own commands go up to the queue's limit of 95 %,
so that they keep the rest of the duty cycle.
A discard sends nothing to the Cube, so that no reply tells when the duty cycle
has fallen: where the budget that discards is older than ten minutes,
the server reads it again by reconnecting, which takes no air time,
once in ten minutes at most.

A `massimo cube restore -direct` through the proxy is a client too,
held to the limits below.
Its first radio command answered as discarded ends it,
as at 80 % duty cycle or above,
or while a settings run or a restore has the settings locked.

While a restore of the server writes names and moves devices, the structure is locked too:
a client's metadata write (`m:`) and deletion (`t:`) are answered as the Cube answers them
and not sent, a link radiogram is answered as discarded,
and pairing (`n:`) is not started.
Each is logged as `proxy_discarded` with `why` `locked`.

## Limits

Each client address has limits of its own for each Cube,
whatever its connections and ports; the server's own commands have none.
The values are fixed.

| Lines | Limit | Over it |
|---|---|---|
| radio commands, `s:` and `r:` | duty cycle below 80 % ("Budget"); 30 a minute | answered as discarded, not sent |
| every other command | 20 at once, then 1 a second | delayed |
| reads, `l:` and `c:`; a greeting counts 10 | 60 at once, then 2 a second | delayed |
| `q:` | none | |
| connections | 8 | closed without a greeting |

"At once, then" means that an address may send that many in a burst,
and gets one of them back at that rate;
60 reads cover a `c:` for every device of a full Cube.
A delayed line is not refused: the proxy reads no further until its turn,
so that the client's replies keep their order.
A connection that ends, or the server's stop, ends its delay,
and the line that waited counts no longer.
A command discarded for the rate and a connection refused are lines of the log
(`proxy_discarded`, `proxy_refused`) with their reason,
repeated ones counted as described above.
A client with many addresses is not held back by these limits.

Massimo's own senders keep to the rate of radio commands,
so that a server or a `massimo cube restore -direct` whose Cube is another server's proxy
is not cut off:
the queue sends 30 at once, then one each two seconds,
its own `r:` resets and retries among them.
This holds with a real Cube too, where a long settings run or restore
past its first 30 radio commands goes no faster than that.
The commands of that server's own LAN clients are counted and not held back.
The rate is counted per address:
several senders at one address (two servers, or a server and a restore
on one host), or a sender started anew just after a burst,
can still go past it, and their commands are then answered as discarded.

While the server sends a settings run to the Cube,
a client's week programme, temperature, valve, display and key lock commands
get the same discarded answer and are not sent;
setpoints pass (docs/api-v1.md, "The settings lock").

## Factory reset

`a:` sets the Cube back to its factory state:
its rooms, devices and programmes are lost.
The proxy does not pass a client's `a:` on and sends it no reply,
since an invented `A:` would claim a reset that did not happen;
the log says `proxy_reset_refused`, with the client's address.
`A:` is treated as `a:`.
A line with a carriage return, a NUL or another control character inside
is dropped as not a protocol line,
so that no `a:` hides behind another command.

A holder of `factory.reset` can allow it for a short time:
"Allow factory reset" in the Cube's settings, in expert mode
(shown with `cubes` or `pair`, which the panel needs),
or `POST /api/v1/cubes/{sn}/proxy/reset-window`
(docs/api-v1.md), 60 s by default, 300 s at most.
The window closes when the Cube answers a passed `a:` with `A:`;
an `a:` without an answer leaves it open until it ends,
and while one is under way, another is refused.
It passes only to the Cube of its listener, while the server is connected to it,
and not while a restore, a settings run or another change of the Cube
is going.
What waits for its turn is not sent once the window is closed or over,
the client has left or the Cube at the address is another.
A restart of the server closes it.
The maintenance mode closes it too (docs/server.md, "Maintenance mode"):
switching it on closes every Cube's window, with a line in the log,
and while it is on no window is opened and no client's `a:` passes,
with `-proxies keep` as without;
an `a:` already on its way to the Cube cannot be taken back.
The log says who opened the window and what became of the `a:`.

The server's own factory reset, on Maintenance
(`POST /api/v1/cubes/{sn}/factory-reset`), needs no window.

## Discovery

The server answers the UDP discovery request (port 23272,
opcode `I`) with the Cube's radio address and firmware and its own IP address,
so `massimo discover` and the original software list it.
The real Cube answers too, under the same serial.
The original software keeps only the first answer per serial,
so it may never show the proxy;
give the server a different serial for discovery replies,
for example the real one with the first letter changed:

```bash
massimo server run -proxy-serial XEQ0000200
```

or, in `.env`, `MASSIMO_CUBE_<SERIAL>_PROXY_SERIAL=XEQ0000200`.
The TCP greeting always carries the real serial.
Alternatively block the Cube's UDP answers on the PC's firewall.
The server shares port 23272 with the other programs on its host (SO_REUSEADDR,
with SO_REUSEPORT on Linux and macOS),
so that the original software there binds it too, as its search must.
A datagram to a shared port's own address reaches one socket only,
and the Cubes answer that way, to port 23272 of the address that asked.
The server's discovery socket is therefore dual-stack:
Windows and Linux give such a datagram to an IPv4 socket on the port first,
whichever was bound first,
and the original software opens an IPv4 one for each search,
for 2 s per network.
While it is open, the software gets the Cubes' answers and the other servers',
and the server's own searches and reboots wait for it,
3 s after its last search, 30 s at most;
a search of the server's that it interrupts lists what it heard
and takes no Cube for gone (`discovery run cut short` in the log).
Its network settings dialogue works the same way,
but for a search of the server's that comes in between;
an answer that comes to the server instead, other than to a search,
is logged at Warn,
once a minute (`a Cube answered another program on this host`),
and stopping the server for that work avoids it.
The server also answers a search from its own host by the subnet's broadcast,
which every socket on the port receives,
for a host where its socket is not dual-stack (without IPv6,
where it opens udp4), or a system not measured (macOS).
A program that keeps the port open with an IPv4 socket, shared,
keeps the Cubes' answers to itself as long:
the server then finds no Cube.
A program that binds the port without sharing it keeps it to itself:
`massimo discover` and `massimo cube network` take another port beside a running server,
and where such a program holds the port first,
the server runs without discovery and logs a warning;
clients are then given the address by hand.

The answer follows the Cube:
from the loss the server logs (`cube connection lost`) to the next greeting
it answers nothing,
so that other servers and the original software see the Cube go,
as they would without the proxy.
A reconnect of the server's own (the refresh, a follow-up after a write,
a new address) is no loss, and the answers go on.
A client connected at the loss is closed once the Cube has been lost two minutes,
which the original software shows as an exception,
as at any close from the server's side while it reads;
a reconnect of the server's own keeps it,
and so does a held connection that resumes within the two minutes.
One that connects meanwhile waits up to 15 s for the Cube
and is refused without it ("What a client gets").
The server itself is found whatever its Cube does:
it announces itself by mDNS as `_massimo._tcp`, which the apps,
`massimo discover` and Home Assistant browse (docs/admin/server.md,
"The announcement on the LAN");
the Cube's discovery has no answer for a server,
since the original software would take one for another Cube.

The same socket serves the server's own discovery of Cubes (the API's
`POST /api/v1/cubes/discover`, at the start and every 30 minutes):
the Cubes answer to port 23272 only,
so the request goes out from it and their answers come back to it.
The search is the one `massimo discover` runs:
it asks every answer for the addresses in use (`N`) and the stored configuration (`c`),
which a Cube answers and the proxy does not,
so an answer to either is a Cube's,
and one without, from a MAC that is not eQ-3's, a proxy's.
The proxy answers that request too;
an answer from one of the host's own addresses with one of the server's serials
is its own and left out.

Another server on the LAN, with no proxy serial set here,
hears the Cube's serial from the Cube and from this proxy:
it lists the Cube once (docs/api-v1.md, "GET /api/v1/cubes"),
at its own address, with this server's address under `proxies`.
A Cube it serves by serial only goes to the proxy,
since this server holds the Cube's one LAN connection,
and stays there while the proxy answers.
