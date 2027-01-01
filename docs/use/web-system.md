# The web UI's pages about a Cube and the server

Cube settings, restoring a Cube's backup, and System info.

## Cube settings

☰ → **Cube settings** shows the panel of one Cube,
as System settings → Cubes draws it, for a role with `cubes` or with `pair`
(the pairing alone for `pair`): of the Cube seen last,
and with several Cubes the page's title row has a choice of the Cube,
closed the Cube's icon and name (icon and caret alone on a narrow screen,
and on a phone the page shown in that row is its icon alone too),
open every Cube in the order of the cards with its sign and serial.
A card's ⋯ → **Cube settings** opens the page for that card's Cube.
The page's row, **Cube settings** filled among the settings pages,
stays under the header as the page scrolls, as every page's does,
with **Sections** at its right end: the Cube and Backup and restore.
Under it the panel is open and stays open: its head, the Cube's sign, name,
serial and radio budget, with its pill at the right end of the same box and,
right-most, at the head's top right, the menu **⋯** of its actions,
is its first row, and a click on it folds nothing.
Where the pill does not fit beside the name, serial and radio budget
it goes under ⋯ and ends where ⋯ does (see
[The head row](../ui-internals.md#the-head-row)).
The page follows its Cube choice and every poll, as the card does,
and what it saves shows in System settings.
The panel is built once and follows every poll in place:
its problem list stays open and follows the data,
a focused button keeps the focus, and what is typed stays,
each field with the "changed meanwhile" of System settings;
Reboot's question names the radiograms pending as the Cube says now,
and a line of the settings file that comes to differ while the panel is shown
gets its notice with **Take the file's value**.
The pairing is part of the panel and follows in place too:
the countdown counts down in its line, a device that joins is added under it,
and stays where an answer of the pairing asked for before it joined comes after it,
and the time typed and a joined device's name and room stay, with the focus,
through the countdown, a pairing event, a device that joins and a poll;
what a joined device's form holds stays while the panel moves
between System settings and Cube settings,
and is forgotten at a sign-out, as the Cubes' rooms are,
and when another user signs in after an expired session.
So does Repair… with its box ([Repairs](web-rooms.md#repairs)).
What is typed in a Cube's settings stays until it is saved or reset:
when the panel closes, from System settings to Cube settings and back,
and when another Cube is chosen, each Cube's with its Cube;
it is forgotten at a sign-out and when the Cube is no longer served.
**Save** says how it stands: off and plain while nothing is changed,
in the accent colour once something is,
with the warning mark before its text once the focus has left the form,
the form was closed or left, or a minute has passed since the last change,
turning while it saves, with the cross after a save that failed,
the server not reached or the value refused (the message line says why,
no field is outlined), until a save goes through or Reset,
and with the check for five seconds after a save.
**Reset**, beside it and off while nothing is changed,
takes the values stored back.
While the settings are unsaved, or a save failed, the Cube's problem list,
in its panel's head and in the header's list of every Cube,
shows the disk with the corner mark, amber, red after a failed save,
"Cube settings: not saved",
as it shows a disk for each of its rooms' unsaved settings (Rooms,
the device list); a click on it opens the settings,
the Cube's panel in System settings, else Cube settings with the Cube chosen,
and puts the focus into them.
A panel is drawn in one place at a time:
while Cube settings is shown, System settings' list does not hold it.
In expert mode the panel, here and in System settings, ends in a row
for a role with `factory.reset`: whether a client of the LAN proxy
may factory-reset the Cube (docs/proxy.md, "Factory reset").
A time, 60 s to begin with and 300 at most, and **Allow factory reset**;
while it is allowed, the countdown and **Stop allowing**.
While a factory reset is on its way to the Cube the row says so,
as **Stop allowing** is too late for it.
The maintenance mode closes the window,
and while it is on the row's **Allow factory reset** is refused.
The row follows the server each second, so that it goes back
when the Cube has answered a reset or the time is over.
The panel is shown only with `cubes` or `pair`,
so that a role with `factory.reset` and neither of them
has no such row and allows the reset through the API.
A user limited to apartments has no such row, and with an apartment
chosen neither is it drawn.

Under the panel the Cube's **Backup and restore** (with `backup`),
as Maintenance → Cube backups shows it for each Cube.

## Restoring a Cube

A Cube's backup, one the server keeps or a file, is restored under
**☰** → **Cube settings** → **Backup and restore**
(**Restore…** in a backup's **⋯**, or **Restore from file…**).
The page first shows what would be sent and what it costs of the Cube's
hourly radio budget, and sends nothing until you say so.

A restore may take a while.
Where the budget runs short it waits and goes on by itself,
also after a restart of the server, and you may leave the page.
While it runs you cannot rename, change rooms or pair until the devices
are moved, nor change settings until it ends;
temperature and mode can still be changed.
The box shows each step, and others who see the Cube's backups see it too.
**Abort** stops it: what was sent stays on the Cube.
Once it is over, the box says which devices are not in their planned room
and what was not sent.
A device that a move may have left in no room is named first.
**Retry** sends the rest and puts such a device right,
and **Restore the backup from before** takes the Cube back towards
how it was before the restore.

## System info

☰ → **System info** is for every role with `read`, a viewer's too:
its row stays under the header while the page scrolls,
with the viewer's title in it, the one settings page that role has.
The facts are the server's,
a Cube's in its panel under System settings → **Cubes**.
Where the server accepts common passwords
(`server run -common-passwords=off` or `MASSIMO_COMMON_PASSWORDS=off`),
a warning above the table says so and names both,
and the page's row carries an amber badge, **common passwords accepted**.
Where the server runs in strict FIPS mode (`GODEBUG=fips140=only`,
`fips_only`), a notice in the same place, for a security reviewer,
says that, as an exception to that mode, the server uses SHA-1
for the codes of authenticator apps, which compute them with HMAC-SHA-1,
and to check new passwords against the list of common ones (if enabled),
a public list made of SHA-1 hashes, where SHA-1 protects nothing
([SHA-1 under `fips140=only`](../admin/server.md#sha-1-under-fips140only)).
It has no badge, and is shown with the list off too, for the codes.
The page is a table of the server's version and what it was built with,
when it started, as the server's clock read it, to the second in its zone,
then how long ago, the server's time in its own zone, ticking,
with a note where it differs from this browser's clock by more than 5 s,
both times in this browser's zone when the pointer rests on them,
the certificate the browser sees, how it was installed (the Debian package,
Homebrew, the Windows service, a systemd or launchd service, or other: by hand,
a container or another supervisor), the system it runs on with its processor,
the **Processors** the server uses (`cpus`: what Go's runtime takes,
which honours a container's CPU limit, so not always the machine's count),
the **Password checks at once**, as "2 at once, 8 may wait"
(`password_slots` and `password_queue`: a check beyond them is refused,
`password_busy`; a dash on a server without a store),
the host's full name, the host bold and the domain as it is,
the interfaces the server listens on, a line each with the name,
the MAC and the addresses, an asterisk marking the web interface's,
the Cube proxies' listeners, a line each with the Cube's serial,
the address and "listening", or a notice for one that does not listen:
the error, in the page's language by its cause,
with its English text in brackets,
else in English (`refusalText`; AP ErrorCauses),
since when, and the next try when the pointer rests on it,
counted in a badge in the page's row while it fails (docs/proxy.md),
and the address the server sees this browser at (`docs/api-v1.md`,
"GET /api/v1/system").
The certificate is the one the server showed this page (its source, names and expiry;
none on plain HTTP), or, where a trusted proxy serves the page, the proxy's,
"(proxied)": its names, expiry and issuer as the server read it,
"not trusted" where it is not valid,
or, where the reading failed, "not readable" and why,
said as a listener's error is;
with the address the proxy serves,
a link to it in a new window and its copy icon;
"being read…" while the server reads it,
which it does within seconds of the first request:
the page asks again every 2 s while it is shown,
and says "could not be read" when 30 s have not brought it;
where the proxy names no scheme (no `X-Forwarded-Proto`),
the page's own scheme and address,
and that with that header the server reads the proxy's certificate;
a page on HTTPS whose requests reach the server in plain HTTP says "(proxied)" too,
and that `-trusted-proxies` would show more.
The server's version copies on a click, or by its copy icon, whole,
with what it was built with (☰'s does too, closing ☰,
its "Copied" at the window's foot);
so do each Cube proxy's serial, the serial it answers discovery with ("as …",
where it answers discovery) and its address,
which the original software connects to.
A copy says "Copied" in the page's bubble above what it copied
(below it at the window's top,
[Signs, texts and buttons](../ui-internals.md#signs-texts-and-buttons));
on a page served over plain HTTP the browser gives no clipboard to the page,
and the copy goes through its copy command instead,
the focus given back to where it was.
Below the facts, for every role, a fold
**The server's certificate authority (CA)**,
on a server whose own CA signs its certificate,
shows the CA certificate's SHA-256 fingerprint,
the key's fingerprint as the app shows it, both copyable,
when the certificate ends, and its name limit:
the names it may sign for, those below which it may not, and the addresses.
Where a browser applies the limit (Windows, macOS, desktop Linux,
and Safari on iOS 27 or newer; [docs/ca.md](../ca.md))
it goes on: a warning of what an installed CA can do,
the check of the **downloaded file's** fingerprint
against the line `box CA:` of `massimo tls show` on the server
(the number on the page proves nothing about the file,
which someone in between can replace alone),
the link **Download the CA certificate** (`ca.crt`),
on an iPhone or iPad the step under Certificate Trust Settings,
and in a desktop Firefox the word that it may open a dialog of its own,
where the fingerprint is compared before any trust is ticked.
Anywhere else it offers no download and says why:
on Android use the app and install no CA;
an older iOS, another browser on iOS, ChromeOS,
a Linux with a touch screen or a system the page does not know
get the list of where it is offered;
in the app, which pins the CA's key, none is needed;
and behind a reverse proxy, whose certificate the browser sees,
the server is to be opened at its own address.
What the browser is, is read from what it says of itself,
which a setting of the browser can change.
Then, for every role, a fold **Add to the Android app** shows the link
that adds this server to the app and its QR code
(`GET /api/v1/app-link`, docs/api-v1.md), read each time the fold is opened,
and again, while it is open, as the page is shown,
after the server's restart and after the settings are read again:
the phone's camera opens the link, or it is pasted into the app's Add form,
and the app asks before it adds the server,
comparing no fingerprint, since the link names the server's CA.
The link is shown with its copy icon.
It holds `MASSIMO_PUBLIC_URL` and the server's own names and addresses,
never the address a proxied request names:
a box behind a proxy sets `MASSIMO_PUBLIC_URL` for the link to carry it,
or, where it is not set, gives the proxy's certificate files
(`MASSIMO_PROXY_CERTS`), which name exactly one host;
that address is the host's root, on port 443,
and a proxy that serves under a path prefix
or on another port sets `MASSIMO_PUBLIC_URL`
(docs/reverse-proxy.md, "The link that adds the server to the app").
Where the server has no address a phone could reach it at,
the fold says to set `MASSIMO_PUBLIC_URL` or to listen on the network,
and, where the proxy's certificate names several hosts
or only a wildcard, that this is why;
a read that fails says why, with **Try again**.
`massimo server link` prints the same on the box.
At its end, for a holder of `settings`,
**Store** opens to what `massimo store info` shows: the file,
the schema version, the node and tenant and the rows per table,
its head the file, the schema and the rows in all;
**Settings in effect** to what `massimo server settings` shows: the version,
the settings file, the data directory, the listen address, TLS,
the log level and every `MASSIMO_*` variable with where it came from, a key,
an IV, a token or a password as "set, not shown",
as is a name Massimo does not know, beside "unknown name" (`docs/api-v1.md`,
"GET /api/v1/store, GET /api/v1/config").
Last, for every role, **Credits and licences** lists everything the server includes:
Massimo itself, Go's runtime and standard library, the Go modules it links,
and what the repository vendors (Preact and its signals, Tabler's icons,
the OPAQUE client, the QR encoder of `rsc.io/qr`),
its head the number of entries;
each entry a fold of its own, its head the name, the version and the licence,
Go's and each Go module's the version the server was built with,
none for a module that only another platform's build links,
whose body says it is in another platform's build,
"licence in its text" where the text is known by no name,
and "other licences among its files" where not all its files are under that one;
its body where it comes from, what else it includes where its note names it
(the Rust crates in the OPAQUE client), with the words that it includes
the crates those are built with too,
and that their licence texts, collected for Massimo from the crates' archives,
are among its files,
and each file of its licence (`LICENSE`, `NOTICE`, `PATENTS` and the like)
with the licence it is known by, its text as text in a box that scrolls,
which the file's name labels:
the OPAQUE client's are its own `opaque.LICENSE`, MIT,
and `opaque.LICENSE-3RD-PARTY`, the texts of its crates,
which no one licence names,
so that its head says "MIT, other licences among its files".
The list is `/ui/credits.json`,
the file `make credits` writes into `internal/credits/` and the server embeds,
with the versions of Go and of each module the binary was built with,
which the file leaves out (`tools/credits/README.md`),
served as the page's other files are, revalidated,
with an ETag that holds the list's digest; the data hold names and identifiers,
every sentence around them is the page's;
the page fetches the list as the fold is first opened,
and not again while it holds it; a fetch that fails says why in the fold,
with **Try again**; once the list comes its first entry takes the focus,
and a try that fails again gives it back to **Try again**;
an answer that comes after a sign-out, or after the page has left System info,
changes nothing,
and a fold left open fetches the list when the page is shown again.
`massimo credits` prints the same list (`docs/admin/cli.md`, "Command line").
The page is drawn in place as its facts are read again,
while a certificate is being read and each time the page is shown,
and as its clock ticks:
the folds stay open, a text selected stays selected
and a copy's bubble says "Copied" at it until it fades.
A sign-out forgets the facts, the store, the settings in effect and the credits,
and ends the readings of a certificate;
the next user who opens the page reads them again.
While it is shown, the page follows the server's events:
a `resync` of the stream, after the server's restart, reads the facts,
the store and the settings in effect; `settings_read`,
the settings file read again, the store and the settings in effect;
a `change` that adds, changes or takes away a Cube (`cube.add`, `cube.update`,
`cube.remove`) the facts,
since the proxies' listeners and the interfaces listened on change with it.
No other event changes a fact it shows:
the proxies' events are about their clients, not their listeners,
and the store's rows, which every event adds to,
are read when the page is shown.
The certificate's readings keep their count and their pace through an event's read;
where an event's read finds the certificate being read and nothing reading it,
as after a restart, the readings start anew, their count at none.
