# ServerTrust: the owner's checks of Blocks 9, 13 and 14

Written 2026-12-17.
Nothing here ran on a real phone, a real browser install or a real reverse proxy.
CI ran the code, and Block 13's emulator ran its routes with a CA added by hand.
Run these when a setup is at hand, and note each result in the table at the end.
Block 13's pull request waits for part B (D51-A).

Placeholders: `<box>` is the box's address in the home network,
`<proxy>` the reverse proxy's address in the home network,
`<public>` the server's public name, `<user>` a user of the box.

## Setup, once

1. The box runs a build of `claude/servertrust-block-14`
   (Block 14 holds Blocks 9, 12 and 13).
   Plain `serve`, as at home, with the reverse proxy in front for `<public>`.
2. In the box's settings file (docs/reverse-proxy.md, "the home network"):

   ```text
   MASSIMO_LAN_ADDRESSES=<box>:<port>
   MASSIMO_PROXY_LAN_ADDRESS=<proxy>
   ```

   Restart the box. A wrong value stops it at start with
   `start_lan_address_bad`, which is the first check (A1).
3. The phone: the app of the nightly build, installed beside the release app
   as "Massimo nightly".
4. A second device with a desktop browser, on the home Wi-Fi.
5. A way to cut the router's internet, and the reverse proxy's log.

## Setup with a Windows box, the Windows nginx and a public host

This setup is for an owner whose router gets a private WAN address from the provider,
so that no forward from the internet reaches the home network,
and whose computer runs Windows with its own nginx.
It replaces steps 1 and 2 of "Setup, once":
the settings and the checks that follow are the same.
Where this section says a name, it is a placeholder (`<box>`, `<proxy>`,
`<public>`, `<port>`, `<tunnelport>`, `<testuser>`);
the real names and the files are kept outside the repository.

### The parts

| Part | What it is | Where it is |
|---|---|---|
| The box | `massimo serve` of a build of `claude/servertrust-block-14`, on a temporary data directory, with no Cube and two test accounts | the Windows computer, `<box>:<port>` in the home network, so no NAT lies between it and the phone |
| The reverse proxy in the home network | the Windows computer's nginx, a server for `<public>` on port 443 with the public name's certificate, passing to `127.0.0.1:<port>` | the same computer, so `<proxy>` is the box's own address (192.0.2.7 below) |
| The public way | a public host, whose nginx passes `<public>` to a port on its loopback, `<tunnelport>`, which an ssh remote forward from the Windows computer leads to the box | the internet; the tunnel is made from the inside, so the router needs no forward |
| The router's internet | the means to cut the way out | the router |
| The phone and a second device | the nightly app; a desktop browser on the home Wi-Fi | as in "Setup, once" |

The public host's sshd allows a remote forward for one user and one port only
(`AllowTcpForwarding remote` and `PermitListen 127.0.0.1:<tunnelport>` in a `Match User <testuser>` block,
checked with `sshd -t` and reloaded),
and its nginx passes `<public>` to `http://127.0.0.1:<tunnelport>`
with the headers of docs/reverse-proxy.md's nginx sample.
That host's nginx site for `<public>` gives up what it served for the time of the test.

### The settings

The box (`-no-env`, so that no settings file of another server is read):

```text
massimo -no-env -data <a temporary directory> serve -listen 0.0.0.0:<port>
  -trusted-proxies 127.0.0.1 -proxy-certs <the proxy's fullchain.pem>
  -proxy off -announce=off -discover-interval 0 -poll 0
MASSIMO_LAN_ADDRESSES=192.0.2.7:<port>
MASSIMO_PROXY_LAN_ADDRESS=192.0.2.7
MASSIMO_PUBLIC_URL=https://<public>
```

`-proxy off` keeps the box from answering as a Cube on the Cube port,
which a real server on the same computer holds.
The first owner is made before the box listens,
so that the public way never meets an empty store, which leaves the API open.
The Windows nginx has `server_name <public>`, `listen 443 ssl`,
the certificate files of `<public>` (copied from the public host),
and docs/reverse-proxy.md's nginx sample for the rest:
`proxy_pass http://127.0.0.1:<port>`,
`Host`, `X-Forwarded-For` and `X-Forwarded-Proto`,
and, for the event stream,
`proxy_buffering off` and a long `proxy_read_timeout`.
Its log is the proxy's log of the checks;
a `log_format` with `$remote_addr` and `$http_x_forwarded_for` shows what they ask for.
The Windows firewall opens both ports to the home network alone,
one line each, in an administrator's command prompt;
the removal lines are in Section E:

```text
netsh advfirewall firewall add rule name="massimo-test <port>" dir=in action=allow protocol=TCP localport=<port> profile=private remoteip=localsubnet
netsh advfirewall firewall add rule name="massimo-test 443" dir=in action=allow protocol=TCP localport=443 profile=private remoteip=localsubnet
```

### What each part serves

`x` = needed, `o` = helps or is the way tried, blank = not used.
The box is in every row.

| Rows | Windows nginx | Public host and tunnel | Router's internet cut |
|---|---|---|---|
| A1 to A3, D1 to D7, D9 | | | |
| B1, B3, B10 | | o (the page at `<public>`) | |
| B2, B6, B11 | | x (mobile data, a foreign network) | |
| B4 | x (the learned way) | x (the first sign-in at `<public>`) | |
| B5 | x | | x |
| B7 | x | x (it opens at `<public>`) | |
| B8 | x | x (once with internet) | x |
| B9 | | | x |
| C1 to C7, C9 | | x (the page at `<public>` first) | x (C1; C4 puts it back) |
| C8 | | x (the phone on mobile data) | |
| C10 | | | |
| D8 | o | o (either answers; `/ca.crt` is 404 at both) | |

The rows that need the reverse proxy in the home network are B4, B5, B7 and B8;
the rows that the public host alone serves are B2, B6 and B11.
At home, with the internet,
`<public>` leads to the public host, not to the Windows nginx.
The Windows nginx is reached only by the app's way at home,
which `MASSIMO_PROXY_LAN_ADDRESS` names and B4, B5, B7 and B8 test.

### Cutting the public way

- **Stop the tunnel.**
  Ctrl+C in its window: `<public>` then answers 502 from the public host,
  at home and away.
  Use it where the check needs the public name reachable and failing.
- **Take the site off the public host.**
  Its backup is copied back and nginx reloaded: the same answer,
  and the tunnel can stay up.
- **Cut the router's internet.**
  The router's own switch, or its WAN cable.
  It is the better test for B5 and C1:
  the phone and the browser then meet the failure of a real outage,
  no address to reach, where the tunnel's end gives an answer of 502.
  The Windows nginx and the box keep working,
  and the tunnel ends by itself within a minute or two (its keepalive).
  Put the internet back before B6, C4 and B10.

### The sign-in page is public while the tunnel is up

While the tunnel runs,
anyone who knows `<public>` reaches the box's sign-in page.
Take care of that for the whole test:
a temporary data directory, test accounts with passwords made for it,
no real Cube, no real room's data,
a tunnel that runs only while a check needs it,
and the tunnel taken down, and the public host's site given back, at the end.

### What the setup costs the owner

| Step | Cost |
|---|---|
| The box | copy `massimo.exe` and a start script to the Windows computer, run it in a window; nothing is installed |
| The Windows nginx | one file in its `conf.d`, the certificate files beside it, `nginx -t` and a reload (its other sites go on) |
| The firewall | two rules, removed again in Section E |
| The public host | `sudo`: a user for the tunnel, a `Match` block in sshd, a change of the nginx site for `<public>`, a copy of its certificate files (the key leaves that host for the test) |
| The tunnel | one command in a window, for as long as the checks need the public way |
| The phone | the nightly app, beside the release app |

## A. Setup and the settings (any device)

| # | Do | Expect |
|---|---|---|
| A1 | Set `MASSIMO_LAN_ADDRESSES=127.0.0.1:62910`, restart | the box refuses to start, naming the variable |
| A2 | Put the right values back, restart; sign in in a browser at `<public>`; read `GET /api/v1/app-link` (the page's network tab) | `lan` and `proxy_lan` hold the two addresses; nothing else new |
| A3 | Sign in with an account that has only read rights | the same two addresses (the owner accepted this) |

## B. Block 13: the app (the phone)

Each step says what the box's log and the reverse proxy's log show.

| # | Do | Expect |
|---|---|---|
| B1 | On the home Wi-Fi add the server by `<box>`; compare the box CA's fingerprint with `massimo tls show`; add `<public>` under Connection; sign in | the page is at `<public>`; the box's log shows the phone's home address as the peer; the proxy's log shows nothing for the page |
| B2 | Turn Wi-Fi off | the same page, no reload, no new sign-in, no certificate dialog; a change (a room's temperature) works; the proxy's log shows the mobile address |
| B3 | Turn Wi-Fi on | still the same page; the box's log shows the home address again |
| B4 | Remove the server; add it by `<public>` alone; sign in; go to the list; open it again | it opens; the proxy's log shows the phone's home address (the learned way) |
| B5 | Cut the router's internet; close the app; reopen it | the server opens through the proxy's home address, no certificate question |
| B6 | Internet back; lock the phone for 30 minutes or more; return | the page works, no new sign-in (within the session's life) |
| B7 | Set `MASSIMO_PROXY_LAN_ADDRESS` to a wrong address; restart; open once with internet; open again | it opens at `<public>`; no long hang, no dialog |
| B8 | Remove that setting; restart; open once with internet; cut the internet; reopen | the learned-key server of B4 is not reached or says it is not proven |
| B9 | At home, with the internet cut and `<public>` unreachable, stop the box and start it on another data directory (another CA) | the app shows the "certificate changed" dialog, once; it never opens the page silently |
| B10 | Same as B9 with `<public>` reachable | the page moves to `<public>` without a dialog |
| B11 | On a foreign network (mobile hotspot of a friend, a café) open the server | it opens at `<public>`; nothing hangs; note how long it took |

Note for B1 to B3: the page's address bar is not visible in the app.
The box's log and the proxy's log are the proof.

## C. Block 14: a browser takes its session home

On the desktop browser, on the home Wi-Fi, at `<public>`, signed in as `<user>`.

| # | Do | Expect |
|---|---|---|
| C1 | Cut the router's internet; wait for "server disconnected" | the status list offers **Open at home address** |
| C2 | Choose it | a new tab opens at `<box>`; the dialog asks "Continue as `<user>`?" |
| C3 | Continue | signed in as `<user>` at `<box>`; no password asked; with a second factor on the account the second factor still counts as given |
| C4 | Internet back; look at the old tab | it is signed out (the session moved) |
| C5 | Repeat C1 and C2; Cancel; open the same link again | the link is refused: the token was discarded |
| C6 | Repeat C2; in the link change `user=` to another name; open | the page ends the new session and says so |
| C7 | Repeat C2; change the password in the other tab first | the link no longer works, and the page says to sign in |
| C8 | From the phone on mobile data run the exchange against `https://<public>/api/v1/login/handover` with any token (docs/api-v1.md) | refused as not at home |
| C9 | Repeat C2 and Continue twice in two tabs | one tab is in, the other is told the token is used |
| C10 | A browser that clicked through the certificate warning at `<box>` | works the same; the manual says why the CA is better |

## D. Block 9: the CA in a browser

Each on the device named; the box's CA is fresh from `massimo tls show`.

| # | Do | Expect |
|---|---|---|
| D1 | Windows, Chrome or Edge: System information, CA section, download; compare the downloaded file's SHA-256 (docs/ca.md gives the PowerShell line) with `box CA:` of `massimo tls show` | equal; install as the document says; `<box>` opens without a warning |
| D2 | Windows, Firefox | the link opens Firefox's own dialog; **View** shows the SHA-256; compare, then tick trust |
| D3 | macOS, Safari or Chrome | download, check, Keychain steps of the document work as written |
| D4 | Linux desktop, Chrome and Firefox | the document's steps work as written |
| D5 | iPhone and iPad, Safari 27 or newer | the profile installs, or the document's AirDrop fallback works; note what Safari says |
| D6 | iPhone, an older iOS | the page says why it offers no download |
| D7 | Android, Chrome | the page says the browser cannot install the CA, and where to do it |
| D8 | Through the reverse proxy at `<public>` | `/ca.crt` answers 404; the page offers no download |
| D9 | The CA's name limit: open `https://<some other name>` pointing at the box | refused by the browser that has the CA installed |

## E. Remove what the tests left

Remove the CA from each device that took it (D1 to D5),
the test accounts and the nightly app,
and put the settings of the box back as they were.

With the setup of the Windows box, the Windows nginx and a public host,
also, in this order:

1. **The tunnel.**
   Stop it (Ctrl+C), and check that `<public>` no longer reaches the box.
2. **The public host's nginx.**
   Copy the backup of the site back, `nginx -t`, reload,
   and look at what `<public>` serves again.
   Delete the backup.
3. **The public host's sshd.**
   Copy its backup of the configuration back,
   so that the `Match User <testuser>` block goes,
   then `sshd -t` and reload.
   Delete the backup.
4. **The tunnel's user and key.**
   Remove `<testuser>` and its home on the public host,
   and the key pair on the Windows computer.
5. **The copied certificate and key.**
   Delete the directory of the proxy's files on the Windows computer,
   and any staging copy on the public host.
   The key of `<public>`'s certificate was on a second computer for the test.
6. **The Windows nginx's file.**
   Delete it from `conf.d`, `nginx -t`, reload.
   Its log of the test goes with it.
7. **The firewall.**
   Remove the two rules,
   `netsh advfirewall firewall delete rule name="massimo-test <port>"`
   and the same with `name="massimo-test 443"`,
   and look that none is left.
8. **The temporary data directory,**
   and the copy of `massimo.exe` the start script made.
9. **The router's internet,** if a check left it cut.

## Results

Fill in per row, with the date, the device and the version.
When done, the result goes to `GUIDELINES/messages/` as a `RESULT` document
(the form of the Block 3 results).

| Row | Date | Device, browser, version | Result | Note |
|---|---|---|---|---|
| | | | | |
