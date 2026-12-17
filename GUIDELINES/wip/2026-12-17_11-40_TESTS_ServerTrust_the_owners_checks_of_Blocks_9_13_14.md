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

## Results

Fill in per row, with the date, the device and the version.
When done, the result goes to `GUIDELINES/messages/` as a `RESULT` document
(the form of the Block 3 results).

| Row | Date | Device, browser, version | Result | Note |
|---|---|---|---|---|
| | | | | |
