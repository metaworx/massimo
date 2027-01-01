# Troubleshooting

New to Massimo? [Start here](start.md).

Each part says what you see, what to check and how to fix it:
[the Cube is not found](#the-cube-is-not-found),
[the Cube takes one client at a time](#the-cube-takes-one-client-at-a-time),
[the browser warns about the certificate](#the-browser-warns-about-the-certificate),
[Windows classes the network as public](#windows-classes-the-network-as-public)
and [where the logs are](#where-the-logs-are).

A command here is `massimo`, the installed binary;
a downloaded one goes by the name of its file
(see the page of your [platform](install/overview.md)).
On Windows, where `service install` puts nothing on the `PATH`,
it is `& "C:\Program Files\Massimo\massimo.exe"`.

## The Cube is not found

**What you see.**
System settings → Cubes lists no Cube,
or `massimo discover` prints `no cube answered`.

**Check.**

```bash
massimo discover
```

It asks the network and prints every Cube that answers,
with its serial and address,
and where none answers it adds hints about the firewall.

- The box must be on the Cube's network.
  WSL 2 in its default network mode has no LAN broadcast,
  so `massimo discover` finds nothing there ([Installing](install/overview.md)).
- A firewall on the box must allow incoming 23272/udp (discovery).
  With ufw:

  ```bash
  sudo ufw allow 23272/udp
  ```

  The other ports are listed in [Firewall](proxy.md#firewall).
- A Cube that was moved to another network may answer a ping,
  but neither TCP 62910 nor UDP 23272, until it is power-cycled.

**Fix.**

- A Cube on another subnet or behind a VPN does not hear the broadcast.
  Ask it by its address:

  ```bash
  massimo discover -addr <cube-ip>
  ```

  and for a Cube the server does not have yet,
  give the address in the server's settings file,
  then restart the server,
  with the Cube's serial in place of `KEQ0000000`:

  ```
  MASSIMO_CUBE_KEQ0000000_ADDRESS=192.168.1.10
  ```

  The settings file is `/etc/massimo/env`
  for a server installed with `massimo service install` or the Debian package,
  `C:\ProgramData\Massimo\env` on Windows,
  `$(brew --prefix)/etc/massimo/env` with Homebrew,
  and else `.env` in the directory `serve` is started from
  or the file given with `-env`
  ([how it is read](admin/configuration.md#how-the-settings-file-is-read)).
- A Cube the server already holds by an address that no longer fits:
  change or empty the address under System settings → Cubes;
  an empty one makes the Cube follow its discovery answers
  ([Moving to another network](admin/server.md#moving-to-another-network)).

## The Cube takes one client at a time

**What you see.**
A command or a program waits and then fails to reach the Cube,
while the original MAX! software or a `serve` holds it.
A `massimo` command that goes to the Cube itself ends with
`no greeting from <address> within 30 s`.
The second client gets no error that says so: its connection times out.
The same message comes for a wrong address,
and from the proxy while `serve` is not connected.

**Check.**
Which program holds the Cube:
the original software, `massimo serve`, FHEM, openHAB or another.

**Fix.**

- With `serve` running, connect everything else to the server,
  which answers as a Cube on port 62910 ([the LAN proxy](proxy.md)).
  For a `massimo` command:

  ```bash
  massimo cube status -addr <serve-host>
  ```

  For the original software, pick the server's address in its Cube list.
  It keeps one discovery answer for each serial,
  and the real Cube answers first,
  so give the server another serial for discovery,
  such as the real one with its first letter changed:
  **Serial in discovery replies** in the Cube's settings under System settings →
  Cubes, or for one run by hand:

  ```bash
  massimo server run -proxy-serial XEQ0000200
  ```

- Without `serve`, close the original software
  or stop the other server before `serve` connects.
- After an outage of the network of the box running `serve`,
  the Cube may still hold the old connection
  and refuse every other client.
  `serve` usually takes the connection up again by itself,
  and the Cube lets go after up to about 40 minutes: wait if you can.
  To free it at once, the owner uses **Reboot the Cube**
  in the Cube's ⋯ menu under System settings → Cubes, or:

  ```bash
  massimo cube network -addr <cube-ip> -reboot
  ```

  A restart drops the radiograms the Cube has not delivered,
  and its rooms refuse commands for a while after it.
  On the box of a running `serve`, give the serial with `-sn`
  ([`cube network`](admin/cli.md)).

## The browser warns about the certificate

**What you see.**
The browser warns about `https://<the box>:8099/`.
The server's certificate is signed by the box's own certificate authority,
which no browser knows until you install it,
so each device warns once.

**Check.**
Compare the fingerprint in the browser's certificate details with the one in the
server's log, on the line `api listening`
(`fingerprint=` in the journal and a terminal,
`"fingerprint":` in `serve.log`;
with a public certificate the box's own is `box_fingerprint`),
or with the one this command prints on Linux, run as the service's user:

```bash
sudo -u _massimo massimo tls show
```

For a `serve` started by hand, run `massimo tls show` in its directory.
On macOS, Homebrew and Windows the command is longer:
[Get the certificate, and check it](ca.md#get-the-certificate-and-check-it).

**Fix.**
Where they match, either accept the browser's exception for the one certificate,
which it asks again after a renewal or a new address, or install the box's CA,
which stops the warnings:
[The box's CA in a browser](ca.md) has the steps and what the CA can do.
On Android, use the app, and install no CA certificate.
For a box whose address changed,
`tls self-signed`, run the same way as `tls show`,
makes a new certificate, which a running server takes up at once
([HTTPS](admin/https.md#the-boxs-certificate-and-its-ca)).

## Windows classes the network as public

**What you see.**
Other devices get no answer from the server on a Windows PC.

**Check.**
In PowerShell, `Get-NetConnectionProfile` shows the profile of the network.
The firewall rule "Massimo" that `service install` adds applies to private and domain
networks only.

**Fix.**
At home only, make the network private,
in PowerShell run as administrator;
`<n>` is `InterfaceIndex` in the first command's output:

```powershell
Set-NetConnectionProfile -InterfaceIndex <n> -NetworkCategory Private
```

Check it again after a reboot,
which can match the network to another, public profile
([Installing on Windows](install/windows.md)).
A `serve` started by hand gets no firewall rule:
Windows Defender Firewall must let the program receive on TCP 62910,
UDP 23272 and UDP 5353 on the private network,
and on TCP 8099 for the web UI, with `-listen :8099`
(by default it listens on the PC alone).

## Where the logs are

**The web UI.**
☰ → Log lists the Cube's recent events.

**The server's log.**

| The server runs | The log |
|---|---|
| Linux, `massimo service install` or the Debian package | `/var/log/massimo/serve.log` and the journal |
| Windows service | `C:\ProgramData\Massimo\serve.log`, with `service.log` beside it |
| macOS, `massimo service install` | `/var/log/massimo/serve.log` |
| Homebrew | `$(brew --prefix)/var/log/massimo/serve.log` |
| by hand | the terminal; `-log <file>` writes a file as well |

Follow it on Linux with either of:

```bash
journalctl -u massimo -f
tail -f /var/log/massimo/serve.log
```

On macOS with `tail -f /var/log/massimo/serve.log`,
and on Windows, in PowerShell opened with "Run as administrator":

```powershell
Get-Content C:\ProgramData\Massimo\serve.log -Tail 20
Get-Content C:\ProgramData\Massimo\service.log -Tail 10
```

**More detail.**
`-log-level debug`, or `MASSIMO_LOG_LEVEL=debug` in the settings file,
adds the Debug lines, such as every failed attempt to reach a lost Cube.
The server reads the level at its start, so restart it:
`sudo massimo service restart` on Linux,
`sudo /usr/local/bin/massimo service restart` on macOS,
`& "C:\Program Files\Massimo\massimo.exe" service restart`
from an administrator PowerShell on Windows,
`brew services restart massimo-alpha` with Homebrew.
Every other command takes it before its name:

```bash
massimo -log-level debug cube watch
```

[Logs](admin/server.md#logs) has the formats and the rotation.
A log holds the names of your rooms and devices, serials,
IP addresses and the box's names:
look through it before you give it to anyone.
