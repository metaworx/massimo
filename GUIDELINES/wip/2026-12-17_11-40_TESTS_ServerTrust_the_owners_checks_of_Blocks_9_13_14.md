# ServerTrust: the owner's checks of Blocks 9, 13 and 14

Written 2026-12-17, revised 2026-12-22.
The owner ran A1 to A3, B1 to B11 and C1 to C5 and C7 to C10 on 2026-12-21
(C6 is covered by a UI test): B10's expected
line was wrong and is corrected below, B9's first run was void for want of the
entry it needs, and C3's first run was void because the browser ran on the box's
own computer.
The rows B12 to B17 and C11 to C13 are new, for what was built or decided since:
the offer of a public address (D57-B), a link's `ca` (D69-C), a looping app on
the loopback (D65-A), an IPv6 home network (the review's finding 4) and the
refusal of a handshake with no ALPN (Block 16, C12 and C13).
Nothing in the new rows has run on a real phone, a real browser install or a
real reverse proxy; CI ran the code.
Run these when a setup is at hand, and note each result in the table at the end.

Placeholders: `<box>` is the box's address in the home network,
`<proxy>` the reverse proxy's address in the home network,
`<public>` the server's public name, `<user>` a user of the box.

## Setup, once

1. The box runs a build of `main` that holds Blocks 9 and 12 to 15
   (the merges #772, #771, #846, #847, #849 and #852).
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
| The box | `massimo serve` of a build of `main` (Blocks 9 and 12 to 15), on a temporary data directory, with no Cube and two test accounts | the Windows computer, `<box>:<port>` in the home network, so no NAT lies between it and the phone |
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
| A1 to A3, C11, D1 to D7, D9 | | | |
| B1, B3, B10, B12 to B14 | | o (the page at `<public>`) | |
| B2, B6, B11, B15 to B17 | | x (mobile data, a foreign network, the public way) | |
| B4 | x (the learned way) | x (the first sign-in at `<public>`) | |
| B5 | x | | x |
| B7 | x | x (it opens at `<public>`) | |
| B8 | x | x (once with internet) | x |
| B9 | | | x |
| C1 to C7, C9 | | x (the page at `<public>` first) | x (C1; C4 puts it back) |
| C8 | | x (the phone on mobile data) | |
| C10 | | | |
| C13 | o (a second nginx at its defaults in front of the box) | | |
| D8 | o | o (either answers; `/ca.crt` is 404 at both) | |

The rows that need the reverse proxy in the home network are B4, B5, B7 and B8;
the rows that the public host alone serves are B2, B6, B11 and B15 to B17.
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
Each row names the entry it needs, since a row run on another entry proves
nothing (B9's first run was void so):

- **E1** is the entry of B1: added by `<box>` at home, with the box CA compared
  against `massimo tls show` and so pinned, and `<public>` added under
  Connection, so that it has a public address.
- **E2** is the entry of B4: added by `<public>` alone, which holds a learned
  key and no pinned CA.
- **E3** is an entry added from the app's discovery at home (Search the local
  network): it has the box's address and no public address, and its link lists
  `<public>` as exactly one public `https://` address.

| # | Do | Expect |
|---|---|---|
| B1 | On the home Wi-Fi add the server by `<box>`; compare the box CA's fingerprint with `massimo tls show`; add `<public>` under Connection; sign in | the page is at `<public>`; the box's log shows the phone's home address as the peer; the proxy's log shows nothing for the page |
| B2 | On E1, turn Wi-Fi off | the same page, no reload, no new sign-in, no certificate dialog; a change (a room's temperature) works; the proxy's log shows the mobile address |
| B3 | On E1, turn Wi-Fi on | still the same page; the box's log shows the home address again |
| B4 | Remove the server; add it by `<public>` alone; sign in; go to the list; open it again | it opens; the proxy's log shows the phone's home address (the learned way) |
| B5 | On E2, cut the router's internet; close the app; reopen it | the server opens through the proxy's home address, no certificate question |
| B6 | On E1 or E2, internet back; lock the phone for 30 minutes or more; return | the page works, no new sign-in (within the session's life) |
| B7 | On E2, set `MASSIMO_PROXY_LAN_ADDRESS` to a wrong address; restart; open once with internet; open again | it opens at `<public>`; no long hang, no dialog |
| B8 | On E2, remove that setting; restart; open once with internet; cut the internet; reopen | the learned-key server of B4 is not reached or says it is not proven |
| B9 | First remove E2 and add E1 again as in B1. On E1 (it must pin the old CA, and have the box's address), at home, with the internet cut and `<public>` unreachable, stop the box and start it on another data directory (another CA) | the app shows the "certificate changed" dialog, once; it never opens the page silently |
| B10 | On E1, same as B9 with `<public>` reachable | the app does not move the page to `<public>` silently: a changed box CA is proven at no way of the entry, so the app refuses with one error (another CA, not proven), as in B9, and opens nothing; it asks no Trust question (a server with a CA gets none, D39-D). Then put the box back on its old data directory. The case where only the way changed, not the key, is B2 |
| B11 | On E1 or E2, on a foreign network (mobile hotspot of a friend, a café) open the server | it opens at `<public>`; nothing hangs; note how long it took |
| B12 | On the home Wi-Fi remove E3 if it is there, find the box by Search the local network, add it as E3, and sign in | after the first sign-in the app asks once whether to use `<public>` away from home; nothing was asked before the sign-in |
| B13 | In B12's question answer Yes. Then turn Wi-Fi off and open the entry | the entry's Connection holds `<public>`; the page opens at `<public>` with no second sign-in beyond the first one at that address; Remove E3 and repeat B12 with the answer No: the entry is saved without a public address; sign out and in again, close and open the app: the question does not come again for that host and node; another entry for another host is asked |
| B14 | Needs a box with two public names. The link lists the public URL first, then the names of the box's own public certificate at the port it listens on (not where it listens on a loopback address alone): set `MASSIMO_PUBLIC_URL` to `https://<public>` and give the box a public certificate that also names `<public2>` (`-tls files` with `MASSIMO_TLS_CERT` and `_KEY`); read `GET /api/v1/app-link` to see that it lists both. A proxy's certificate alone gives one, and gives none where `MASSIMO_PUBLIC_URL` is set (D55-A). Remove E3, add the box by discovery again as an E3, and sign in | no question is asked; the same where the link lists none, and where the entry has a public address already. Where the link lists one address only, the row is not set up: say so in the results |
| B15 | Remove every entry of the box (E1, E2, E3), so that no saved server has its node. On the phone on mobile data (away from home) scan the QR of the box's System information (the link carries `ca`) or open the link; sign in; then come home on the Wi-Fi and open the entry | the add succeeds at `<public>`; the entry holds the CA as confirmed (Server info shows its fingerprint, not "learned"), and the link's other addresses are saved; at home the box's own address opens the server and the proxy's log shows nothing for the page |
| B16 | Remove every entry of the box again (B15's entry too). Make a link whose `ca` differs: the link of another box, or the same link with one character of the hash changed (or the box's `<public>` pointed at another box); scan it on mobile data | the add is refused, saying that the server shows a certificate authority other than the one in the link; nothing is saved; an address that gives no signed answer (a proxy that blocks `POST /api/v1/server-proof`) is refused saying the server did not prove that it is the one in the link, and saves nothing |
| B17 | Needs the public way and E1 (add it again as in B1 after B16). With the entry opening, loop TCP connections to the in-app proxy's loopback port from another process on the phone: over `adb shell`, `while :; do echo | nc 127.0.0.1 <port>; done` with the phone's own `nc` (`ss -ltn` or `cat /proc/net/tcp` lists the loopback ports; the proxy's appear when the entry opens, one for each way); where the phone has no `nc`, the same loop in a Termux script; say in the results which was used. At home, then once with Wi-Fi off | the page still opens by the public way; at home the home way may fail while the loop runs and the page then comes by the public address (D65-A leaves the code as it is) |

Note for B1 to B3: the page's address bar is not visible in the app.
The box's log and the proxy's log are the proof.

## C. Block 14: a browser takes its session home

On a desktop browser, on the home Wi-Fi, at `<public>`, signed in as `<user>`.
The browser must run on another device than the box's own computer: the box
refuses an address of its own (C3's first run was void so).
Each repeat of a row starts from the whole state: sign in again at `<public>` in
the first tab, and at `<box>` sign out in the tab there first, so that it holds
no session of its own; a handover moves the session, and a token is good once.

| # | Do | Expect |
|---|---|---|
| C1 | Cut the router's internet; wait for "server disconnected" | the status list offers **Open at home address** |
| C2 | Choose it | a new tab opens at `<box>`; the dialog asks "Continue as `<user>`?" |
| C3 | Continue | signed in as `<user>` at `<box>`; no password asked; with a second factor on the account the second factor still counts as given |
| C4 | Internet back; look at the old tab | it is signed out (the session moved); once the box says `session_moved` (Block 17), the page says so, and until then it shows the sign-in card as after any expiry |
| C5 | Repeat C1 and C2; Cancel; open the same link again | the link is refused: the token was discarded |
| C6 | Repeat C2; in the link change `user=` to another name; open | the page ends the new session and says so |
| C7 | Repeat C2; change the password in the other tab first | the link no longer works, and the page says to sign in |
| C8 | From the phone on mobile data run the exchange against `https://<public>/api/v1/login/handover` with any token (docs/api-v1.md) | refused as not at home |
| C9 | Repeat C2 and Continue twice in two tabs | one tab is in, the other is told the handover no longer works and shows the sign-in |
| C10 | A browser that clicked through the certificate warning at `<box>` | works the same; the manual says why the CA is better |
| C11 | An IPv6 home network, if one is at hand: the box and the browser on one global IPv6 /64, `<box>` an IPv6 address of the box or a name that resolves to it (set in `MASSIMO_LAN_ADDRESSES`); C1 to C3 | the exchange works from the browser's global address; the page does not say "not at home". Where no such network is at hand, say so in the results: the Go test `TestHandoverGlobalIPv6AtHome` holds the rule (a global peer inside the /64 or longer prefix of an interface that is up and no tunnel; 6to4 and Teredo never), and nothing else here covers it. Where a second IPv6 subnet is at hand, a browser in it is refused with `handover_not_home` by design (the width and the one-subnet limit, D59-A) |
| C12 | Needs a build with Block 16. C1 to C3 again, directly at `<box>`, in Chrome, Firefox and Safari | the exchange works in each. A browser that offers no ALPN would be refused, and the box's log would say "no ALPN": stop and note it, since a false refusal breaks the handover for everyone |
| C13 | A second nginx in the home network, not in `MASSIMO_TRUSTED_PROXIES`, with `proxy_pass https://<box>:<port>` and no `proxy_set_header`; open the handover link through it (`https://<proxy2>/`) and Continue | refused with the home-network words; the box's log names the missing ALPN and the peer; a proxy that offers ALPN (Caddy, Traefik) is not caught, which the documents say |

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
the test accounts, the entries E1 to E3, the looping test app of B17
and the nightly app,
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
