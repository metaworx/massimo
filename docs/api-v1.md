# Massimo HTTP API, version 1

To start: [Quick start](#quick-start), a key and one request.

The API is served by `massimo serve` (default `127.0.0.1:8099`).
The port speaks TLS,
and plain HTTP beside it (docs/admin/https.md, "The listener and plain HTTP"):
over TLS with the box's own certificate, signed by the server's own CA,
and with a public certificate (`-tls files`, `-tls acme`) for that certificate's names;
on a connection that showed the public certificate
every response carries `Strict-Transport-Security`,
a year by default (`-hsts <days>`, `0` clears it).
Plain HTTP is answered to the server's own computer, to the trusted proxies
(`MASSIMO_TRUSTED_PROXIES`) and to the callers of `MASSIMO_PLAIN_HTTP`.
Only `all` means everyone there; `::/0` covers no IPv4 caller.
From any other address a `GET` or `HEAD` is answered `302` to `https://`
on the same port, and any other request `403` `plain_http_refused`,
as is every request that carries a forwarding header
(`X-Forwarded-For`, `X-Real-IP`, `Forwarded`,
`X-Forwarded-Proto` or `X-Forwarded-Host`):
it came through a reverse proxy that is not trusted.
Every response is JSON unless stated otherwise.
The machine-readable description is in [api-v1-openapi.yaml](api-v1-openapi.yaml).
The web UI's types are generated from its schemas (`make api-types`,
`tools/apitypes`), so a change to a schema writes them again in the same change.

The server keeps one persistent connection and one command queue per Cube.
Reads answer from the server's copy of the Cube's state,
which the Cube refreshes on every change and which the server polls every 10 seconds.
Writes go through the queue, which serialises commands,
respects the radio duty cycle and the Cube's memory slots (a command of `r:` lines alone,
which take neither, does not wait for them),
sends radio commands no faster than a LAN proxy takes them
(30 at once, then one each two seconds; docs/proxy.md, "Limits"),
and resets a device's communication error (`error`) before a command that reaches it:
one `r:`, which costs no radio time,
for each device whose flag is set that a command names or sends a radiogram to directly,
and for every member of the room a room command names whose flag is set.

## Quick start

A key and one request, on the box that runs `serve`.

1. Make a user with a key.
   Where there is no user yet, create the owner,
   which asks for a password twice;
   the first user closes an open server ([Authentication](#authentication)):

   ```bash
   massimo user add <name> -role owner
   ```

   Give the script a user of its own with the smallest role that does:
   `viewer` reads,
   and `operator` also sets temperatures,
   changes settings and week programmes;
   for reading and setting temperatures alone,
   make a role of your own with `read` and `setpoint`
   (a `guest` reaches no room without a stay in an apartment):

   ```bash
   massimo user add <script> -role viewer -no-password
   massimo user token <script> -label script
   ```

   The key is printed once.
   These commands act on the server's store:
   run them as the service's user on an installed Linux
   (`sudo -u _massimo massimo user …`)
   or macOS (`sudo -u _massimo /usr/local/bin/massimo user …`);
   on Windows and with Homebrew name the data directory before `user`,
   `-data "C:\ProgramData\Massimo"`
   or `-data "$(brew --prefix)/var/massimo"`;
   for a `serve` started by hand, run them in its directory
   or with `-data <dir>`
   ([`massimo user`](admin/cli.md#users-massimo-user)).

2. Send the key as a bearer token:

   ```bash
   curl -H "Authorization: Bearer <key>" http://127.0.0.1:8099/api/v1/cubes
   ```

   The answer is the list of the Cubes;
   `/api/v1/cubes/{serial}/rooms` has the rooms of one Cube
   ([Routes](#routes)).

From another computer the server answers over TLS,
with the box's own certificate.
Write the box's CA certificate on the box, copy the file to the computer,
and give it to `curl`
(on an installed server `massimo tls ca` runs as the service's user,
as the commands above;
on macOS, Homebrew and Windows the command is longer,
[Get the certificate, and check it](ca.md#get-the-certificate-and-check-it)):

```bash
massimo tls ca > massimo-ca.crt
curl --cacert massimo-ca.crt -H "Authorization: Bearer <key>" https://<the box>:8099/api/v1/cubes
```

The server listens on `127.0.0.1` unless `-listen` says otherwise,
as the installed services do (`:8099`).

## Integration users

An integration, Home Assistant first,
is a program that acts for users of its own:
each of its calls can name the user it acts for
and the level that user has for the call.
How one is registered:
[Integrations: /api/v1/integrations](#integrations-apiv1integrations).
How it names its user, and what that user may then do:
[Acting for an integration's users](#acting-for-an-integrations-users).

## Web UI

The server also serves a web page at `/` (files under `/ui/`) built on this API,
plain HTML and JavaScript embedded in the binary, no setup.
It shows one tile per room in the manner of the original software:
the measured temperature (IS, from a wall thermostat,
or from a radiator thermostat when it reported one;
"–" otherwise) and the setpoint (SET) side by side at the same size,
each with a small icon above its label (a thermometer for IS, a gauge for SET),
with up and down chevrons next to SET (shown on hover,
always on touch screens) that change it in 0.5 °C steps and send the value as a
manual setpoint two seconds after the last click,
with Save and Cancel while it waits; AUTO and MANU buttons
and a MORE menu with Eco, Comfort, Holiday… and, in AUTO, Hold (Manual);
Holiday… opens the vacation panel, and while the room is in vacation mode
MORE is highlighted and reads "Holiday until …";
AUTO and MANU close an open vacation panel.
Right of the mode buttons an info button opens the device list and a cog the
configuration, one of the two at a time,
a click on the highlighted one closes it.
The ⋯ menu holds Boost, lock and unlock of the room's thermostats,
Wake up, Repair… and, for an empty room, deletion.
A Cube's panel sets the rooms chosen of that Cube to ECO or COMFORT (manual at the room's eco
or comfort temperature from its thermostat's configuration), AUTO, MANU
or HOLIDAY;
the mode in the Cube's card head opens it, with everything on one screen,
no wizard: the mode (ECO, AUTO, COMFORT, or MANU or HOLIDAY
with a temperature),
"Permanently" or "Until" a date and time (not for AUTO, and HOLIDAY has
"Until" alone; tomorrow 06:00 by default, for HOLIDAY a week ahead at 06:00;
a temperature with "Until" is sent as vacation mode),
the rooms to apply it to with an "All rooms" box, and Send,
which runs the room commands one after another and lists the result per room.
Enter in any field sends.
Vacation for one room is an inline panel in its tile in the same way,
and deleting an empty room asks inline.
The device list (room name or info button) shows each device with its mode
or window state as a filled badge at the right (green auto and closed,
amber manual, blue holiday, red open), warnings outlined before it,
type and address on a second line,
and the values in two columns with the decimals aligned: valve and offset left,
set and actual right in bold with the gauge and thermometer icons,
and the per-thermostat lock.
Setpoints are set per room only, as in the original software.
The cog of a tile expands the tile into the room's configuration,
one screen per section with Send and Cancel, Enter sends: Room (rename),
Temperatures (comfort, eco, open-window temperature and minutes,
maximum and minimum; only the changed fields are written,
to every thermostat of the room, with the result per device),
Devices (boost duration and valve opening, descaling day and hour,
valve limits for the room, then per device its name, temperature offset,
the display mode of a wall thermostat,
and a move to another room behind an inline confirm),
Week programme (day buttons:
a click edits that day and selects every day with the same programme;
the "Only {day}" switch, off by default, sends an edit to all selected days,
on to the edited day alone, which then leaves the group;
the day's switch points as rows "until … at … °C" with add and remove,
the last fixed at 24:00, a bar of the day above them;
a "Copy {day} to …" section with every day as a toggle,
the days already sharing the programme greyed out, "All days" and Copy,
after which the copied days join the group while the switch is off;
Reset day and Reset all left of Cancel and Send;
Send writes the days that differ from the loaded programme),
and Copy (a Rooms section with a switch per room, "All rooms" and "None",
and a Settings section with Temperatures,
Week programme and Radiator settings as switches;
what is stored for this room goes to each selected room, one after another,
through `PUT …/rooms/{id}/config` with the chosen fields and `PUT …/rooms/{id}/program`,
with a result per room).
A help button next to each setting shows a short explanation of it.
All texts come from one translation table per language
(`ui/i18n/<language>.json`): English, German, French, Italian, Dutch and Polish;
the language follows the browser or the Language setting.
Icon buttons carry labels for screen readers,
the mode buttons are a group with their pressed state,
the page icons a navigation with the current page marked,
every control has a visible focus ring, and Escape closes an open menu or panel;
the pages pass an axe-core check without violations.
At its right end the header has the server's sign with every Cube's problems,
the home button (a house) and ☰.
☰ holds the pages the role may open: the log, Week programmes and Room settings
(every Cube's rooms, `#programmes` and `#roomsettings`), Cube settings, System settings,
Maintenance, System info and Personal settings;
its first row is the server's version.
The log lists the Cube's recent events from `GET …/log` and then the live ones,
one line each with the local time, kind, device and a short state text,
with a filter box and a clear that only empties the view;
the tiles keep their state meanwhile.
A Cube's card and its choice of the log and Cube settings show its name when one is configured.
My settings, on the personal page ☰'s Personal settings opens,
has the poll interval (10 s by default;
the header is refreshed on it,
and the rooms as well while the event stream is down;
**Refresh now**, in the list of the server's sign, runs the same refresh
at once, rooms included,
and shows how long ago the server last replied),
the Expert mode switch (off by default; on,
the tiles show radio addresses and device types;
the Cube's firmware, addresses and clock are in its facts),
and whether the Cube clock is shown in the browser's time zone or the Cube's own;
that page says who is signed in and signs out.
In the tiles a thermometer marks the measured temperature (IS) and a target the
setpoint (SET);
AUTO and MANU close an open holiday panel and drop a pending stepper value.
The device list shows per device its name with the mode or window state as a
badge and the warnings next to it, the type and address beneath, and valve,
offset, set and actual in a grid with the decimal points aligned.
On every poll the page compares the server's version from `/healthz` with the
one it was loaded with and reloads itself when they differ,
immediately when nothing is open,
otherwise the server's sign turns amber
and its list offers "Reload the page for the new version".
The Cube clock is converted from the Cube's time zone rules (`config.tz_winter`
and `tz_summer` of the cube detail); hovering it shows the same instant as UTC.
The Cube seen last and the settings are kept in the browser;
the settings of a signed-in user with the capability `preferences`
follow the user too.
Results of every action appear in the tile,
including the devices to nudge when the Cube discarded a room command.
The page follows the event stream.
With users, the page asks for a name and a password (or an API key) once and
keeps the session in the browser, hides what the role may not do, and offers
System settings → Users and Roles to those who may;
every route needs the header except the event stream,
which browsers open without headers and which takes a ticket (see Authentication):
the page gets a new one for every connection and, after an error,
closes the stream and opens it again with a fresh ticket,
waiting longer after each failure.
The tiles and the device list show how old the values are from `received` and `last_seen`,
and warn about stale devices.
The page and its files are public, the API behind them is not.

## Authentication

The server authenticates in one of three ways, by what it has.
In this document a server's users are its regular users,
those that are not an integration's, disabled ones included:
"a server without users" is one whose only users, if any, are an integration's.

- **Users**, a store with at least one regular user:
  every `/api` request carries `Authorization: Bearer <token>`,
  a session from a sign-in (by OPAQUE, or by `POST /api/v1/login`
  for a password of `auth_version` 1 only; or through a provider),
  one made from a key by `POST /api/v1/login/key`,
  or an API key from `POST /api/v1/users/{name}/tokens`;
  otherwise `401`.
  A script takes an API key, not a password.
  The token names a user, the user's role grants capabilities,
  and every route needs one of them (the table below);
  a request without it is `403` with the message `capability "pair" required`.
  A disabled user, a guest past its end date or a disabled role is `403` too,
  with the reason.
  A user with a second factor gets a session by a password only after its code
  ("The second step"),
  and one who needs a factor and has none sets one up there
  before it gets a session ("Needing a second factor").
  A sign-in through a provider, an API key, a session made from one
  and the command line on the box ask for no code.
- **Open**, a store without regular users, the state before the first owner:
  every request from the local network may do everything,
  as the original software can on the LAN.
  It answers only its own addresses and names,
  so that no web page reaches it under a name of the page's (DNS rebinding):
  an address, `localhost`, the host's name,
  the host name's first label bare (`massimo`) or followed by exactly one private suffix,
  nothing after it:
  one of [`internal/server/private-suffixes.txt`](../internal/server/private-suffixes.txt)
  (`massimo.local`, `massimo.lan`, `massimo.home.arpa`)
  or a `search` or `domain` suffix of the box's `/etc/resolv.conf`
  of two labels or more (`massimo.fritz.box`; none on Windows and macOS);
  the name its announcement gives it (`massimo-<node>.local`),
  the host of `MASSIMO_PUBLIC_URL`, a name of its own certificate,
  and the names of `MASSIMO_ALLOWED_HOSTS` (comma-separated).
  A host name of `localhost` gives no first label.
  Behind a trusted proxy the host the proxy forwards is judged alike,
  so a proxy's public name needs `MASSIMO_ALLOWED_HOSTS`.
  Another name gets 403 `server_open_host_refused`.
  A regular user is every user that is not an integration's,
  a disabled one included;
  an integration's users do not count, so a server with an integration
  approved and no owner stays open.
  Its calls are then anyone's from the local network, as every other:
  not attributed to its users,
  `X-MassimoHA-On-Behalf-Of` not read, its maximum not applied,
  and `GET /api/v1/me` with its key says `"mode": "open"`;
  an installation beyond the local network is refused.
  Its chain of rights begins with the first owner.
  The start of a server whose only users are an integration's warns
  `the server is open: its only users are an integration's; create the owner`,
  unless it is kept open on purpose (`auth.keep_open`);
  the removal of the last regular user warns
  `the server is open: its last regular user was removed; create the owner`,
  naming whom and by whom.
  `POST /api/v1/users` from an address on the local network creates the first
  owner (see that route), and `massimo user add` does the same on the box;
  or the server starts from another box's backup, with that box's users
  ("A new box from a backup", under "Server backups").
  The first regular user,
  made either way or from `MASSIMO_API_TOKEN` at a start or a reload of the settings file,
  is told once what was set up before it and still works, where anything was,
  as a rule while the server was open,
  else left by an owner since removed (AP AccessEnds, Block 3):
  the integrations active with a key, or one still to be collected,
  the sign-in providers enabled, the roles added or changed,
  the capabilities turned off, the server-backup keys confirmed
  and the server-backup targets enabled (the local one the server makes
  itself apart), by name, never a key or a secret.
  The log's `open_setup` line at `warn` says it,
  an alert until a person marks it seen, with its line in the server's log,
  `the first regular user was made; what was set up before it still works: check it`,
  and the first owner's answer of `POST /api/v1/users` holds it as `open_setup`.
  The setting `auth.keep_open` says the server is kept open on purpose,
  so that the web UI does not ask for the first owner;
  it changes nothing about who is let in:
  the local network, under the server's own names only (above),
  and goes with the first regular user (GET and PUT /api/v1/settings).
- **Token**, no store (`server run -addr`):
  `MASSIMO_API_TOKEN` (or `-token`) is the one token, as before the store;
  without it the API is open as in open mode.

An open server answers its local network only:
the box itself, the private ranges (RFC 1918),
IPv6 unique local and link-local addresses.
A client beyond them gets `403` with
`this server is open and answers only its local network; …`,
and so does a request whose forwarding header names a client,
`X-Forwarded-For`, `X-Real-IP` or `Forwarded`,
unless it comes from a proxy of `-trusted-proxies`, whose client then decides:
a reverse proxy on the box would otherwise pass the internet through as itself.
`/healthz` stays open.

`/healthz` is always open.
The errors say which: `401` is a missing, wrong, revoked or expired token,
`403` a token whose user may not do this.
An API key held to a list of addresses, or a session made from it,
used from an address in none of them,
or through a forwarding peer that is not of `-trusted-proxies`,
is `401` with `token_wrong`, "missing or wrong token", as a token that ended is,
once the token is found (the address's lockout is checked before that),
before its user is read,
counted toward no lockout, its use not written (AP KeyLife v1.3, D25-A;
AP MobileApp v1.7, D150-F; "Tokens"):
no refusal tells a thief that a key lives,
and the key's owners see the refusal, its time and its address
on the key's row, `refused_from` and `refused_at`, and in the server's log.
v0.18.0-alpha.1 answered `403` `key_address_refused`, a code that is gone.
A key bound to its phone, or a session made from it, without the phone's
signature is `401` `token_wrong` the same way, and a header whose time is
more than 30 s off the server's is `401` `clock_off` before any token is
read ("A key bound to its phone").
The `403` of a user or a role that may not use the API stays.

A write that another site's page sent is refused in every mode,
before the token is looked at,
with `403` and `{"error": "cross-origin request refused"}`:
a request whose `Sec-Fetch-Site` is `cross-site` or `same-site`,
or, without that header, whose `Origin` names another host than its `Host`.
A browser sends a `POST` with a plain-text body from any page without asking
the server first, and an open server would serve it.
`GET`, `HEAD` and `OPTIONS` pass,
and so does a client that sends neither header, such as curl or a script.
Behind a reverse proxy see [reverse-proxy.md](reverse-proxy.md),
"The `Host` header".

`MASSIMO_API_TOKEN` and the store:
at the first start with the variable set and no user,
the server creates the user `owner` with the role `owner`,
no password and the token as its API key (label `MASSIMO_API_TOKEN`),
so every client that sends the token keeps working with full rights.
At every later start, and whenever the server reads the file again while it runs
(it looks every five seconds, and on SIGHUP;
see docs/admin/server.md, "Restart, reboot and reload"),
a token in the file that the store does not know is added to an enabled owner's keys,
and a key with that label whose secret is not the file's any more is revoked.
The file's key that an older start gave to an integration's user,
live or revoked since, moves to that owner,
or to the user `owner` the start makes where there is no other,
since an integration's user holds no key of its own.
The file's key is a key like any other for the password's asks (below):
it sets the server's first password unasked,
and once the server has had a password or a provider's account
a change that gives access made with it asks for the owner's password.
An owner who lost the password is given a new one on the box:
`massimo user passwd <name>` (docs/admin/cli.md, "Users: `massimo user`").

The capabilities, what each allows and the routes it guards,
`…` standing for any part of a path;
a test holds each row to the routes the server registers with its capability,
and the OpenAPI file carries each operation's as `x-capability`:

| Capability | Allows | Routes |
|---|---|---|
| `read` | see everything of the Cubes and one's own user: rooms, devices (an apartment's rooms beside `apartments`), a device's lives, configuration, programmes, the log and the stream, the pairing and restore state, a command's outcome, the heat-demand summary, the server's log and its alerts, settling an alert that nothing else settles, a failed sign-in on one's own name among them, the system's facts, the update state | `GET /api/v1/cubes`, `GET /api/v1/cubes/{sn}`, `GET …/rooms`, `GET …/devices`, `GET …/devices/{rf}`, `GET …/devices/{rf}/lives`, `GET …/config`, `GET …/config/run`, `GET …/proxy/reset-window`, `GET …/rooms/{id}/config`, `GET …/rooms/{id}/program`, `GET …/apartments/{id}/rooms`, `GET …/apartments/{id}/rooms/{room_uid}/config`, `GET …/apartments/{id}/rooms/{room_uid}/program`, `GET …/devices/{rf}/program`, `GET …/log`, `GET …/events`, `POST …/events/ticket`, `GET /api/v1/events`, `POST /api/v1/events/ticket`, `GET …/apartments/{id}/events`, `POST …/apartments/{id}/events/ticket`, `GET …/pairing`, `GET …/restore`, `GET /api/v1/commands/{id}`, `GET /api/v1/demand`, `GET /api/v1/log`, `GET /api/v1/log/alerts`, `POST /api/v1/log/alerts/{id}/settle`, `GET /api/v1/system`, `GET /api/v1/app-link`, `POST /api/v1/me/handover`, `GET /api/v1/push/vapid`, `GET /api/v1/update`; `GET /api/v1/me`, `GET /api/v1/me/stays` and one's own preferences, `GET /api/v1/me/preferences…`, for any signed-in user |
| `preferences` | keep one's own settings and colour schemes on the server, so that they follow the user across browsers; without it they stay in the browser | `PUT`/`PATCH`/`DELETE /api/v1/me/preferences/{key}`, every key but `notify` |
| `notifications` | be notified, by push and on one's own event streams, which the page shows as toasts, choose what notifies one, and list and make one's own subscriptions | `PUT`/`PATCH`/`DELETE /api/v1/me/preferences/notify`, `GET`/`POST /api/v1/me/push`, `GET /api/v1/me/push/renewals`, `DELETE /api/v1/me/push/{id}` (one's own subscription without it) |
| `setpoint` | set temperatures and modes; of an apartment's rooms and devices beside `apartments` ("The apartment's view") | `PUT …/devices/{rf}/setpoint`, `PUT …/rooms/{id}/setpoint`, `PUT …/apartments/{id}/rooms/{room_uid}/setpoint`, `PUT …/apartments/{id}/devices/{device_uid}/setpoint` |
| `lock` | lock and unlock the thermostats' buttons; of an apartment's devices beside `apartments` | `PUT …/devices/{rf}/lock`, `PUT …/apartments/{id}/devices/{device_uid}/lock` |
| `configure` | temperatures, device settings, week programmes, and new batteries marked | `POST …/config/plan`, `POST`/`DELETE …/config/run`, `PUT …/rooms/{id}/config`, `PUT …/devices/{rf}/config`, `PUT …/rooms/{id}/program`, `PUT …/apartments/{id}/rooms/{room_uid}/config`, `PUT …/apartments/{id}/rooms/{room_uid}/program`, `PUT …/devices/{rf}/program`, `POST …/devices/{rf}/battery`, `GET`/`POST …/devices/{rf}/life/restore`; the copy of a room's settings in `PUT …/devices/{rf}` |
| `rename` | room and device names, and their labels ("Labels", below); the owner's labels of a heating unit the caller sees ("Units", below) | `PUT …/rooms/{id}`, `PUT …/devices/{rf}` with `name`; `GET …/rooms/{id}/labels`, `PUT`/`DELETE …/rooms/{id}/labels/{lang}`, `GET …/devices/{rf}/labels`, `PUT`/`DELETE …/devices/{rf}/labels/{lang}`; `GET …/units/{id}/labels`, `PUT`/`DELETE …/units/{id}/labels/{lang}`, `GET …/units/{id}/items/{item}/labels`, `PUT`/`DELETE …/units/{id}/items/{item}/labels/{lang}` |
| `structure` | move and remove devices, delete rooms, name the device a new one replaces, list the ones it may replace, and replace it | `PUT …/devices/{rf}` with `room_id` or `room_name`, `POST …/devices/{rf}/life` with `replaces`, `GET …/devices/{rf}/predecessors`, `GET`/`POST …/devices/{rf}/life/replace`, `DELETE …/devices/{rf}`, `DELETE …/rooms/{id}`; beside `repair`, `GET`/`POST …/repair/unlink-relink` |
| `pair` | put the Cube into pairing mode and stop it, and answer whether a re-paired device continues its last life | `POST`/`DELETE …/pairing`, `POST …/devices/{rf}/life` with `revive` or `new` for a re-pairing (`new` for an answered life: a move remembered needs `structure`, otherwise `pair` or `structure` gets the refusal, below) |
| `discover` | search again for a Cube that is not connected, and search the LAN for Cubes; the manager's and the operator's by default, included in `cubes` | `POST /api/v1/cubes/discover` |
| `backup` | download a backup, and the backups the server keeps | `GET …/backup`, `GET`/`POST …/backups`, `GET …/backups/{id}`, `GET …/backups/{id}/diff`, `GET /api/v1/backups/unserved` |
| `restore` | plan and run a restore, delete a kept backup | `POST …/restore/plan`, `POST`/`DELETE …/restore`, `DELETE …/backups/{id}` |
| `repair` | the repairs of a Cube's rooms and devices: their communication errors reset, a device's configuration re-sent from its room, a device placed or listed where the Cube and its list disagree, a room's master named, a room re-linked; "unlink all and re-link" needs `structure` as well ("Repairs", below); a room or a device woken up on demand ("Wakeups", below) | `GET`/`POST …/repair/…`; `GET`/`POST …/repair/unlink-relink` with `structure` as well; `POST …/rooms/{id}/wakeup`, `POST …/devices/{rf}/wakeup` |
| `guests` | create, invite, change, disable and remove users whose role is a guest role, and give them an end date, reset and prepare their second factor: regular ones, or for a call through an integration that integration's own, which makes no user ("Users", below); for a scoped user the users it made alone, and their stays in its own apartments ("A scoped maker", below); see and settle the failed sign-ins on their names ("GET /api/v1/log/alerts", below) | the users routes, `GET`/`POST`/`PUT`/`DELETE /api/v1/users…`, for those users; `POST …/apartments/{id}/users/{name}/stays`, `PUT`/`DELETE …/apartments/{id}/users/{name}/stays/{stay}` (an unscoped holder of `apartments` too); `POST /api/v1/invitations` (an unscoped holder needs `apartments` too) |
| `users` | every user: create, role, disable, password set or removed (a removal, Key only, takes the second factor and a pending one-time code too), tokens, the identities they sign in with, a second factor reset; see and settle every failed sign-in ("GET /api/v1/log/alerts", below) | `GET`/`POST /api/v1/users`, `GET`/`PUT`/`DELETE …/users/{name}`, `GET`/`POST …/users/{name}/tokens`, `PUT`/`DELETE …/users/{name}/tokens/{id}`, `POST …/users/{name}/tokens/{id}/rekey`, `POST …/users/{name}/register`, `POST …/users/{name}/email/verify`, `GET`/`POST`/`PUT`/`DELETE …/users/{name}/second-factor`, `POST …/users/{name}/second-factor/recovery`, `POST …/users/{name}/second-factor/code`, `PUT …/users/{name}/second-factor/provider`, `GET`/`POST`/`PUT`/`DELETE …/users/{name}/identities…` |
| `passwords` | set the password of a user (the manager's by default), not remove it (that is `users`'); reset or prepare the second factor of a user whose password it may set | `GET /api/v1/users`, `GET …/users/{name}`, `PUT …/users/{name}` with a password, `POST …/users/{name}/register` |
| `roles` | a role's capabilities and name, create and delete roles, a role's labels ("Labels", below) | `GET`/`POST /api/v1/roles`, `PUT`/`DELETE /api/v1/roles/{key}`, `GET …/roles/{key}/labels`, `PUT`/`DELETE …/roles/{key}/labels/{lang}` |
| `roles.disable` | disable and enable a role | `PUT /api/v1/roles/{key}/disabled` |
| `capabilities` | disable and enable a capability for every role but `owner`, and say which need a second factor | `GET /api/v1/capabilities`, `PUT /api/v1/capabilities/{key}`, `PUT /api/v1/capabilities/{key}/second-factor` |
| `cubes` | add, configure and remove Cubes, and set the clocks of a Cube and its devices (`POST /api/v1/cubes/{sn}/clock`, below); includes `discover` | `POST /api/v1/cubes`, `PUT`/`DELETE /api/v1/cubes/{sn}`, `POST /api/v1/cubes/{sn}/clock` |
| `cubes.reboot` | reboot a Cube, which drops the radiograms it has not delivered; seeded for no role | `POST /api/v1/cubes/{sn}/reboot` |
| `factory.reset` | reset a Cube to its factory state, which loses its rooms, devices and programmes, and allow a client of the LAN proxy to do so; seeded for no role, never an integration's | `POST /api/v1/cubes/{sn}/factory-reset`, `POST /api/v1/cubes/{sn}/proxy/reset-window`, `DELETE /api/v1/cubes/{sn}/proxy/reset-window` |
| `settings` | the server's settings, its store and the settings in effect | `GET`/`PUT /api/v1/settings` (`audit.keep_days` with `audit` as well), `GET /api/v1/store`, `GET /api/v1/config` |
| `update` | start a software update, its backup of the server first, take that backup alone, and answer the automatic update's question; includes `restart` | `POST /api/v1/update`, `POST /api/v1/update/backup`, `PUT /api/v1/update/answer` |
| `restart` | restart the server through the service manager that runs it, read its settings file again, and read a Cube again at once | `GET`/`POST /api/v1/restart`, `POST /api/v1/reload`, `POST /api/v1/cubes/{sn}/refresh` |
| `reboot` | reboot the computer the server runs on, where its owner switched that on; includes `restart`; seeded for no role | `GET`/`POST`/`DELETE /api/v1/reboot` |
| `audit` | read the audit | `GET /api/v1/audit`; with `settings`, `PUT /api/v1/settings` with `audit.keep_days` |
| `auth` | the OpenID Connect providers users sign in through; seeded for no role | `GET`/`POST /api/v1/providers`, `PUT`/`DELETE /api/v1/providers/{key}` |
| `integrations` | the registered integrations: requests, approval, their maximum, their users and links ("Integrations", below); an integration's users but those stored as `owner`: their name, state, end date, keys and removal, and a role within their integration's maximum ("Users", below) | `GET /api/v1/integrations`, `GET …/integrations/found`, `GET`/`PUT`/`DELETE …/integrations/{uuid}`, `POST …/integrations/{uuid}/approve`, `POST …/integrations/{uuid}/refuse`, `POST …/integrations/{uuid}/accept-instance`, `PUT …/integrations/{uuid}/users/{id}`; the users routes for an integration's users |
| `apartments` | the apartments, their rooms and the users' stays in them ("Apartments", below; the stay routes are `guests`' too); seeded for no role, never an integration's | `GET`/`POST /api/v1/apartments`, `GET`/`PUT`/`DELETE …/apartments/{id}`, `PUT`/`DELETE …/apartments/{id}/rooms/{room_uid}`, `GET …/apartments/{id}/labels`, `PUT`/`DELETE …/apartments/{id}/labels/{lang}` |
| `units.read` | see the heating units an integration bridges ("Units", below) | `GET /api/v1/units`, `GET /api/v1/units/{id}`, `GET /api/v1/units/events`, `POST /api/v1/units/events/ticket` |
| `units.control` | control the heating units that are seen: set their writable fields and run their actions; each unit's answer says what the caller may control | `POST /api/v1/units/{id}/set`, `POST /api/v1/units/{id}/actions/{key}` |
| `backup.server` | the server's own backups: make one now, pin, check, download and upload one, push and pull a copy, delete one, and the targets with what each takes and its retention; the keys' list; includes `backup.retry`; seeded for no role, never an integration's ("Server backups", below) | `POST /api/v1/server-backups`, `POST …/server-backups/upload`, `POST …/server-backups/key-file/settle`, `PUT …/server-backups/{id}/pin`, `POST …/server-backups/{id}/check`, `GET …/server-backups/{id}/file`, `PUT`/`DELETE …/server-backups/{id}/copies/{target}`, `POST …/copies/{target}/pull`, `DELETE …/server-backups/{id}`, `GET`/`POST /api/v1/server-backup-targets`, `GET …/server-backup-targets/kinds`, `PUT`/`DELETE …/server-backup-targets/{uuid}`, `POST …/server-backup-targets/{uuid}/test`, `GET /api/v1/server-backup-keys` |
| `backup.retry` | see the state of the server's backups and retry a failed backup or copy, nothing more (the manager's by default) | `GET /api/v1/server-backups`, `POST …/server-backups/{id}/retry` |
| `mail` | account mail: the smarthost, the sender and the test mail ("Mail", below); the owner's alone: no other role can be given it, no integration's maximum holds it, and an open server refuses its routes | `GET`/`PUT /api/v1/mail`, `POST /api/v1/mail/test`, `POST /api/v1/mail/dismiss` |

<!-- BEGIN GENERATED PARTIAL docs/fragments/_capability-rules.md - do not edit; run "GUIDELINES/shared/tools/sync-docs.sh" -->
`update` and `reboot` each include `restart`, since each restarts the server:
their holder passes every check of `restart` as a holder of `restart` does,
and `GET /api/v1/me` lists `restart` beside them.
`backup.server` includes `backup.retry` alike: who makes,
pushes and pulls the server's backups sees their state and retries one.
`cubes` includes `discover` (AP HomePage, D11-F):
who adds and configures Cubes searches for them too.
The include is taken at the check, on the set the bounds leave
(the role's set less the capabilities disabled for every role,
an integration's ceiling and maximum, a call's level):
an integration whose maximum holds `update` and not `restart` restarts the server,
a call of it at `control`, which leaves no `update`, does not,
and `restart` disabled for every role is disabled for their holders too.
Nothing stored changes, and no migration runs:
`GET /api/v1/roles` shows each role's set as saved,
and the rule below compares the stored sets.
`reboot` does not include `update`, nor `update` `reboot`,
and `preferences` and `notifications` include neither the other:
one keeps one's settings,
the other is being told (AP IntegrationLeftovers, D7-C).

`units.read` sees the heating units that an integration bridges,
`units.control` controls them; neither includes the other (AP HeatSource).
`units.control` can be marked as needing a second factor,
as any capability can;
that limits a session, never an API key,
so a call through an integration is never limited by it.

A user changes only users whose role has no capability its own lacks,
and gives only such roles: an owner changes everyone,
nobody but an owner changes an owner or gives the role `owner`,
and a role made with `users` but without, say, `restore` changes no manager.
A holder of `integrations` changes an integration's user whatever its role,
but one stored as `owner`, which stays an owner's alone,
and gives it only a role it outranks
that lies within the integration's maximum (AP AccessEnds, D47-A, D48-A):
so the manager, which does not outrank `integration`,
moves such a user off it, and an owner gives it back.
<!-- END GENERATED PARTIAL docs/fragments/_capability-rules.md -->

The users routes say what the caller may do with each user they list
(`"may": {"manage": true, "password": true, "roles": ["guest", "viewer"], "beyond": false}`):
change it, set its password,
and give it the roles of `roles`, in the roles' order,
empty where it may give none;
of those, for an integration's user only the roles within the role `integration`
and its integration's maximum, and `integration` itself ("Integrations"),
never `owner`.
`beyond` says that an integration's user's role, as stored, lies beyond those,
`false` for every other user:
a role `roles` leaves out may lie within them and be one the caller does not outrank.
So a holder of `users` without `roles` or `integrations` learns from it
the keys of the roles it outranks and, for each integration's user,
which of them lie within that integration's maximum.
A holder of `integrations` may manage an integration's user but one stored as `owner`,
and set no password of it ("Users", below).

The default roles and their sets are those of docs/store.md section 6:
`owner` has every capability and cannot be changed,
`manager` is `operator` plus guests, pairing, names, structure,
restore, the repairs, the restart and the retry of the server's backups,
`operator` runs the heating, locks, configures, discovers and takes backups,
`guest` reads and sets temperatures and sees the heating units
(`read`, `setpoint` and `units.read`),
`viewer` reads, sees the heating units, keeps its settings and is notified,
and `integration`, fixed like `owner`, is the role of the
registered integrations and their users and the ceiling of their calls
(docs/store.md section 6); a regular user is never given it,
and an integration's user given another role may be given it back.
A role's set can be changed, a role renamed, created and disabled,
and a capability disabled for every role but `owner`,
through the routes of `/api/v1/roles` and `/api/v1/capabilities`.
A user's own user and the routes of `/api/v1/users/{name}` with the user's
own name are open to it for its display name and its password.
The own account's routes are also under `/api/v1/me/profile`,
needing no capability ("Your own profile").
`GET /api/v1/auth/invalidation`, `POST /api/v1/auth/end-sessions`,
`POST /api/v1/auth/remove-passwords`
and `POST /api/v1/auth/confirm-addresses` are the owner's alone,
like `POST /api/v1/maintenance/on` ("Invalidating for all from the page").
The keys of the server's backups and their restore are the owner's alone,
a user of the role `owner` and never a call through an integration:
no capability gives them (`x-capability: owner` in the OpenAPI file;
"Server backups", below).

Ten failed token checks from one address within a minute lock that
address out for five minutes: every `/api` request from it is then
answered `429` with a `Retry-After` header, the right token included.
A failed check is a wrong token, an empty `Bearer` header among them,
or a wrong ticket; a request that offers neither (no `Authorization: Bearer`,
no `ticket` or `token` on the stream) is answered `401` and counts as none,
since it guesses nothing: a page before its sign-in,
or a scanner behind a proxy not in `-trusted-proxies`,
does not lock the address out.
Nor does a token the server issued and that has ended: a session revoked,
logged out or past its end, a revoked key,
a key past its end date or ended unused (`auth.key_idle_days`, Tokens),
the old secret of a key given a new one (`POST …/tokens/{id}/rekey`, Tokens),
a session whose key was revoked, is past its end or ended unused,
or the token of a removed user is answered `401` with the words of a wrong token,
and counts as none, since a guessed token never matches one that was issued:
a client that sends again a session that ended,
as a page does after a link that stalled,
does not lock its address out (`POST /api/v1/login/key`'s key included).
A wrong Bearer token counts beside any token and is answered `401` as it is alone:
the stream's `ticket` or `token` beside it is not read;
a wrong ticket counts beside the Bearer token of a disabled user,
of a guest past its end or of a disabled role,
though the request is answered that token's `403`.
A failed login counts against the address and against the user name,
so that password guessing from many addresses locks the name.
With a store the counters survive a restart.
The address is the TCP peer's, or,
with `-trusted-proxies` naming the proxy's address,
the client the proxy passes in `X-Forwarded-For`
(the rightmost entry that is not a trusted proxy;
an entry that is not an address makes it the proxy),
or `X-Real-IP` when there is no `X-Forwarded-For`;
without it the headers are ignored, since anyone can set them,
and behind a reverse proxy the limit then applies to the proxy as a whole
(docs/reverse-proxy.md).

A request with a body is checked when it arrives and again once its body has been read:
a caller revoked, ended, disabled or demoted in between,
or without a token on a server that has its first owner by then,
is answered as that request would be now, and nothing is changed.

The event stream is opened by browsers without headers,
so it takes a ticket instead:
`POST /api/v1/cubes/{sn}/events/ticket` with the token returns one,
and `GET /api/v1/cubes/{sn}/events?ticket=<ticket>` opens the stream with it.
The stream of all Cubes has its own pair,
`POST /api/v1/events/ticket` and `GET /api/v1/events?ticket=<ticket>`.
A ticket is good for one connection to that Cube's stream within a minute
and carries the user that asked for it;
a client gets a new one for every connection,
also after the stream broke off (an `EventSource` stops retrying after a `401`,
so it reports the error and the client opens a new one).
`?token=<token>` on the stream is still accepted but deprecated since 2026-11-05,
and the response says so with the header `Deprecation: @1793836800` (RFC 9745):
it puts the token into URLs, browser history and proxy logs,
and it will be removed in a later release.

### A scoped user

A user is **scoped** where its role is a guest role (the built-in `guest` is one),
where it ever held a stay in an apartment,
or where a scoped user made it.
See docs/store.md section 6, "The scope of a user".
The server reads the scope at each request and each keep-alive of a stream,
at that moment's time, and keeps none from the request before.
A call through an integration is held to the intersection of the scopes of
the user it acts as, the integration's own user for that identity and the key's;
no integration has a scope of its own.
An owner is never scoped:
the role `owner` is refused a scoped user (`400 owner_unscoped`),
and one that a restore made scoped holds no owner-only route.

A scoped principal keeps only these of the capabilities its role holds,
whatever the role is given:
`read`, `setpoint`, `lock`, `configure`,
`preferences`, `guests`, `notifications`,
`units.read`, `units.control`.
`GET /api/v1/me` lists them in `capabilities`.
Notifications follow the same set:
a scoped user is told no kind that needs a dropped capability.
A role with the guest flag (the built-in `guest`) holds only `read`,
`setpoint`, `lock`, `preferences`, `notifications`, `guests`,
`units.read` and `units.control`
(`guest_capabilities` in `GET /api/v1/roles`;
a role's `guest` is its flag, set by `POST` and `PUT` of the roles):
a guest reaches its rooms through its apartment's routes alone,
and `configure` there sets the room's config and week programme,
which outlive a guest's stay.
`PUT /api/v1/roles/{key}` and `POST /api/v1/roles` refuse any other capability
on such a role (`400 guest_capability`, naming it),
and the flag on a role that holds one,
the server drops it from a guest role's principal whatever the role holds,
and the upgrade took `configure` from the built-in `guest`.
A scoped user whose role is no guest role keeps `configure`.
A scoped holder of `guests` gives only roles it outranks by what it keeps.
A role with the flag may hold a capability that needs a second factor
among the six: a user of it is limited at sign-in until it enters a code
or sets a factor up ("Needing a second factor"), with no code of its own.
A scoped user's second factor is still asked of its role's whole set,
since its scope can end;
a session that needs one is limited in what its scope leaves of the marked capabilities.

**Upgrading to 0.22.**
The built-in `guest` carries the guest flag,
so a guest that existed before is scoped with no stay
and sees no room, no Cube and no log line of the house
until it is given a stay in an apartment.
An app older than 0.22 can report another user's kept key as revoked
while a guest's session is held on the same phone,
though the key stays good:
update the app before guests use it.

A scope that cannot be read refuses the request,
`500`, or `401` where the user is gone;
it is never taken for no scope.
An event stream ends at its next keep-alive
where its caller's scope is not the one it opened with.
Five routes narrow by what they answer ("The filtered routes", below):
`GET /api/v1/commands/{id}`, `GET /api/v1/demand`, `GET /api/v1/log`,
`GET /api/v1/log/alerts` and `POST /api/v1/log/alerts/{id}/settle`.
Of the apartments, a scoped user reaches its own alone, as "The apartment's
view" and "The apartment's stream" say below.
`GET /api/v1/me` and `GET /api/v1/me/stays` tell it its scope and its stays
("`me` and a scope", below).

A scoped user takes its session to the box's home address as anyone does
(AP Apartments v1.5, D67-C;
"A session taken to the home address"):
it reads `GET /api/v1/app-link`
and is given a handover token by `POST /api/v1/me/handover`.
By the first it learns every address the server has for a phone:
the public ones, also where it came in by another,
the box's own in the home network with its announced name,
and the reverse proxy's there;
with them the link and the code that add the server to the app.

#### The route modes

Each route has one of six modes (AP Apartments v1.5, Block 10, part 10e;
`x-mode` in the OpenAPI file, absent for `unscoped`).
The mode is checked for a scoped principal alone, after the caller is known
and before its capability, so that the answer is the same
whatever the role holds; an unscoped principal meets none of it.

| Mode | Routes | A scoped principal gets |
|------|--------|-------------------------|
| `public` | the sign-ins, `GET /api/v1/key-statements`, `POST /api/v1/server-proof`, `POST /api/v1/tokens/revoke`, an integration's request, the mailed links, the password reset, the maintenance entry (24) | no principal is read; the route as for anyone |
| `self` | `/api/v1/me` and everything under it, `/api/v1/me/profile/…` among them (24 twins), `POST /api/v1/logout`, `POST /api/v1/login/key`, `GET /api/v1/push/vapid`, `GET /api/v1/app-link` (23, and the twins) | the route, its capability still asked; `me/stays`, `me/handover` and a twin refuse a call through an integration (`403`) |
| `maker` | `GET`, `POST /api/v1/users`, `/api/v1/users/{name}/…`, the three stay routes, `POST /api/v1/invitations` (31) | `404` without `guests`, and `404 user_unknown` on its own name under `/users/{name}/…`; the handlers narrow the rest ("A scoped maker"); but the three key routes on its own name answer as their twins, with or without `guests` ("Your own profile") |
| `apartment` | the apartment's view and its stream (10) | the resolver's answer ("The apartment's view") |
| `filtered` | `GET /api/v1/commands/{id}`, `GET /api/v1/demand`, `GET /api/v1/log`, `GET /api/v1/log/alerts`, `POST /api/v1/log/alerts/{id}/settle` (5) | what its scope leaves of the answer ("The filtered routes") |
| `unscoped` | every other route (194): every one under `/api/v1/cubes`, the management of apartments, roles, settings, backups, the update, restart and reboot | `404`, as a path no route serves |

The `404` of the mode is the mux's own answer for a path no route serves,
the same status, headers and body, but for one header:
it carries `Cache-Control: no-store`, as every answer to a scoped principal does,
the mode's `404`, a `200`, a `4xx` and the apartment's stream among them.
It is the same for a route whose capability the scope drops,
for an owner's route and for a target outside the scope
(a Cube that exists answers as one that does not).
An unscoped principal's answers carry nothing added.
A wrong method on a route that exists is the mux's `405` before the mode is
read, so that the methods of a path are the OpenAPI file's to tell.
On the deprecated `?token=` stream path the `Deprecation` header is left off
the `404`.

A write that the mode refuses is an audit row of the principal,
`refused`, with the route's action and no command,
as a refusal for a missing capability is.
A ticket of a Cube's stream taken before its user was scoped is spent
at its redeem and answered `404` by the mode,
as the Cube's stream is `unscoped`; the same ticket does not open it twice
(`401`).
`POST /api/v1/login/key` stays `self`, so that a scoped user's app signs in;
a guest's script that read `/api/v1/cubes` finds `404` from this version.

#### The filtered routes

Five routes answer a scoped principal from what its scope leaves them
(AP Apartments v1.5, Block 10, part 10d; AP HeatSource v1.3, Block 8);
an unscoped principal's answers are as they were.
A call through an integration for a user linked to a scoped user
is scoped as that user is.

- `GET /api/v1/commands/{id}`:
  a scoped principal gets its own command of a room of its scope,
  asked by its id or its number, in a short form:
  `id`, `action`, `state`, `status`, `created_at`, `updated_at`,
  `finished_at` and a `result` of `ok`, `confirmation` (where there is one),
  `discarded` and `code` (of an error);
  `result` is left out while the command has none (queued or sent),
  which the full view gives as `{}`.
  It has no `cube`, `target`, `user`, `request`, `steps` or `audit`,
  and no budget, room number or error text.
  A command is its own where its user is the user the call acts as,
  and of a room of its scope where its target is that room
  (its number read as a number),
  or a device that is in one now.
  Another's command, its own of a room outside its scope or of its account,
  and an id no command has answer one `404` (`command_unknown`),
  the same but for the id asked.
- `GET /api/v1/demand` gives a scoped principal the calling rooms of its
  scope, without `cube_serial`; `count`, `stale_count`, `lowest_setpoint`
  and `highest_setpoint` are of those rooms alone ("GET /api/v1/demand").
- `GET /api/v1/log` gives a scoped principal the rows of the rooms of its
  scope that were written during one of its own stays (AP Apartments v1.5,
  Block 12), and its own account's lines:
  the failed sign-ins that `GET /api/v1/me` lists as `failed_sign_ins`,
  and, where it holds `guests` (a scoped maker), those on the names of the
  users it made, oldest first, with the query's `after`, `before`, `limit`
  and the rest as for anyone.
  The window of a stay is `[starts_local, ends_local)` read in the apartment's
  zone as it is when the log is read (a skipped local time starts at the
  instant after the gap, a repeated one at its first occurrence);
  a window starts at the later of the stay's start and its row's creation
  (a stay with no start, or one in the past, does not read the guests before
  it; AP Apartments v1.5, Block 12, D64-A), and at the later of that and the
  moment the apartment took the room in; a stay with no end runs on.
  The windows of a room are the union of the user's stays in the apartments
  that hold it: during a stay the user reads the rows of its earlier stays
  there, never the rows of the stay before or after it, nor of a gap;
  after its last stay it reads none.
  A user bound by its maker alone has the window from its own creation, cut by
  the maker's stays; where the maker's scope is a copy, none.
  A row of no room is never read.
  A row written between a move's radio writes and the new life it starts
  carries the old life and the new room (S3): it belongs to the old life, and
  so to the room the device left, which reads it within its window; the
  new room does not.
  A row of a device is read by its life as `merged_into` continues it (R4).
  A row of a room is told by the rule of the stream of an apartment: no
  `cube_serial` and no `serial` anywhere (not in the state, a change's target
  or a summary), no `stored_name`, no `mismatches`, no `summary` (a battery's
  level excepted, and a `linked` setpoint change's `partner`),
  no `error` text, no `list_changes`, and of a failure's
  `params` the numbers and the room alone: `room`, `device` (the radio
  address), `min`, `max`, `limit`, `minutes`, `steps`, `step`, `tries`,
  `duty`, `free`, `held`, `cost`, `dead`, `day`, `command`, `status`, `size`,
  `line`, `kind`, `window` and `after`; any other, a `user` among them, is left
  out.
  Of the summary of a command line it keeps `state`, `duty_pct` and
  `free_slots`, and of an unconfirmed write `write`, `room`, `outcome`,
  `minutes`, `seconds`, `why`, `program` and each device by its `rf_address`
  with what it `shows`, so that the page words them; never the target, the key
  or a serial.
  A row written during a move, read by the room the device left, has no
  `room_id` and `room_uid` in its state or its changes.
  A virtual wall thermostat's serial is the server's own and stays.
  **Names (AP Apartments v1.5, Block 12, D64-A):** `by`, `effective_user` and
  `real_user` of a row, and a name in a line of its own account, name the
  reader itself and the users it made (`invited_by` is the reader, checked by
  the user's id, so that a name taken again is another user) and no one
  else: another guest's, its maker's, an owner's and an integration's names
  are left out, each field on its own, and a name carries its display name
  alone.
  Nor is it told that a restore removed a line's user (`user_lost`).
  `user=` is accepted for the reader itself and the users it made only;
  any other value, whether the name exists or not, is `400`, with one answer.
  `serial=` and `device=` given as a serial number are `400` as well
  (the radio address of a device is kept).
  The log has no code for a parameter it does not take, so these answer `400`
  with a plain message, as a bad `limit` does.
  "Made" has two rules, each for its own question: the names of the log are the
  owner's rule, "created by the guest themselves" (`invited_by`, any role); the
  failed sign-ins of the made users are D62-A's sign-in rights (a guest it made,
  and `guests` held). A failed sign-in on a made user's name is listed to its
  maker only from the moment that user was made, as the user's own are.
  An `after` beyond the newest id is `200` with `[]`, not `409`:
  a `409` would tell the newest id of the house's log.
  A call through an integration has no account of its own to list,
  none of the made users', and no room's row (D65-A).
  `GET /api/v1/cubes/{sn}/log` is not filtered; a scoped principal has
  no `/cubes` route from Block 10, part 10e, on.
  **Setpoint changes (AP Apartments v1.6, Block 19 item 2, D7-A):**
  a row of a room says who or what changed a setpoint, in `set_by`.
  A request's is `user`, with `by`, only where the row's user is the reader
  itself or a user it made.
  Any other user's, no user's and a LAN proxy client's read `set_by` `other`,
  a value a scoped reader alone gets,
  with nothing on the line that tells them apart:
  no `by`, `effective_user`, `real_user`, `command`, `summary` or `params`.
  The lines beside it can still tell a person from a program, never who (D74-A):
  a write through the API leaves a `change` line and `command` lines without a `device`,
  a LAN proxy client's leaves `command` lines that name one.
  `server`, `end`, `window`, `program`, `device` and `unseen` read as they do for anyone,
  but that a `window` row of a move, read by the room the device left, reads `other`;
  `summary.via` is never told.
  `setpoints=` and `room=` work as for anyone, inside the reader's windows:
  `limit` counts the rows after the filter.
  `setpoints=no_program` goes by what the reader is told:
  a `linked` row of a move, read as `other` by the room the device left, stays.
  A `room=` outside them, or a uid the server does not know,
  answers `200` with `[]`, one the same as the other;
  the room a row is read by counts,
  so that the row of a move answers for the room the device left alone.
  The lines of the reader's own account are no setpoint changes and in no room:
  either filter leaves them out.
  `command=` finds no setpoint change that reads `other`.
  A bad `setpoints` is `400`, as for anyone.
- `GET /api/v1/log/alerts` lists the same failed sign-ins as alerts,
  each with `settle`, and the alerts of the house whose line is a row of its
  rooms inside its windows, listed without `settle`
  (each line told as in the log, "GET /log" above:
  no `cube_serial`, no `serial`, no other user's name), read from the windows
  themselves, so that the house's own alerts never crowd them out, and the
  flags set on the devices of those rooms, also without `settle`, and no other alert:
  not the server's, a Cube's, nor the failed sign-ins of a user it did not
  make.
  A reset of a second factor is the audit's line, which a scoped principal,
  holding no `audit`, never gets.
  A limited session whose `guests` waits for its second factor
  gets its own alone.
- `POST /api/v1/log/alerts/{id}/settle` settles one of the failed sign-ins:
  its own and, holding `guests`, the made users'.
  An alert of its rooms inside its windows is listed but the house's to
  settle: `403` (`alert_settle_forbidden`) where a person settles it,
  `409` (`alert_settled_otherwise`) where only something else does
  (a device's flag among them; D66-A).
  An alert of the house outside its rooms or its windows, another account's
  failed sign-in, a reset line and an id no alert has answer one `404`
  (`alert_unknown`).

### Needing a second factor

A capability can be marked as **needing a second factor**
("Capabilities"; AP SecondFactor v1.12, D98-C), once for all roles,
`owner` among them.
A user **needs** a factor where what their role holds, what it includes
counted, has a marked capability;
a disabled capability needs nothing,
and an integration's users, who sign in by no password, need none.

A session is **marked** once it has given a second factor:
the second step of a sign-in,
a one-time code beside the password at a sign-in after a reset,
the first code that stores a factor, a code that unlocks it
("Unlocking a session"),
or a proof of the password that came with a code.
A key keeps the mark of the token that made it.
A sign-in through a provider gives none (D100-C).

A session of a sign-in that is not marked, of a user who needs a factor,
is **limited**: the marked capabilities are off in it.

- Whatever it is refused for want of one of them answers
  `403 capability_needs_2fa`, with the capability:
  a route that needs it, a field or a setting that does,
  and a user or role it would reach with it.
- A route of the owner's alone, a reset of a second factor and switching a
  capability's requirement answer `403 2fa_full_session`.
- It manages only whom its role's capabilities, less the marked ones, reach:
  an owner's session outranks nobody by its role's name.
- Its event streams and the push subscriptions made with it get nothing
  that needs a marked capability.
- `GET /api/v1/me` lists what it holds in `capabilities`
  and what the factor would add in `withheld`.

A client takes either answer as "ask for the second factor",
and sends it to unlock the session ("Unlocking a session").

An API key, a session made from a key, an integration's call,
the settings file's key, an open server and the command line are never
limited (D99-A).

A limited session cannot add a marked capability to a role or give it to an
integration, as nobody gives what they do not currently have
("Roles"; D108-C): `403 capability_needs_2fa`.

Where a capability is marked while the only owner has no second factor,
that owner's sessions become limited;
the way back is `massimo user totp <owner> code` on the server,
or another owner.

### A change that asks for confirmation

Five changes can make users who have no second factor need one
("Needing a second factor"; AP SecondFactor v1.12, Block 15, D97-A):

- `PUT /api/v1/capabilities/{key}/second-factor` that marks a capability;
- `PUT /api/v1/capabilities/{key}` that enables a marked one again;
- `PUT /api/v1/roles/{key}` that adds a marked capability;
- `PUT /api/v1/roles/{key}/disabled` that enables a role again;
- `PUT /api/v1/users/{name}` that gives the user a role that needs one.

**Affected** are the regular users, enabled and not past their end,
who sign in by a password, a one-time code in place of one or a provider,
have no factor, and need one after the change but not before it.
A new user and the command line are not asked.

Such a change is not made at once:

1. Where the **caller** is affected, by a session of a sign-in, and has no
   good one-time code: `409 2fa_choose_first`.
   The same request is sent again once the caller has set a factor up,
   or with `?own_code=1`, which takes a code instead:
   it is made with the change, the answer has `setup_code` and
   `setup_code_expires_at`, shown once,
   and **every session of the caller** loses its mark,
   so that each has the marked capabilities off until the code or a factor
   unlocks it (D106-A).
   `own_code=1` where there is nothing to choose is
   `403 2fa_code_not_own`.
   An API key is never limited and is not asked this.
2. Where **others** are affected: `409 2fa_affects`, with
   `"affected": [{"name", "display", "never_signed_in", "has_code"}]` of
   those the caller may see, and `others`, the count of the rest.
   The same request with `?second_factor=confirmed` makes the change.

Both come after the check of the caller's rights and before the password is
asked.
The change's line in the log has `affected`, how many there were.

### The password asked again

A change that gives access asks for the password of the caller's user;
a change that takes access away never does (AP KeyLife v1.3, D22-A).
The table names every write route of the people,
the sign-ins and the server's backups, with what of it asks and what never does;
a test holds it to the server's own table (`askRoutes`,
`internal/server/asks.go`) and to the routes registered.
Reads never ask, nor do the calls an open server and a server without a store answer;
the command line on the box asks nothing either.

| Route | Asks | Never |
|---|---|---|
| `POST /api/v1/users` | with a password, a record or a one-time code (S); without any, a session | a key used directly, a user without a password |
| `POST /api/v1/invitations` | always, from a session alone | – |
| `PUT /api/v1/users/{name}` | a password or a record, one's own or another's (S for another's); a role beyond the user's, or an enabled one for a disabled (S); a disabled user enabled; an end later, or removed; bound_by_maker or scoped cleared; email, one's own with current_password or a proof and never on a session's mark, another's as any change that gives | the display name; disabling; a narrower role; an earlier end; a password removed |
| `DELETE /api/v1/users/{name}` | – | always |
| `POST /api/v1/users/{name}/register` | – | always: it stores nothing |
| `POST /api/v1/users/{name}/second-factor` | always | – |
| `PUT /api/v1/users/{name}/second-factor` | the password no longer the one its secret was asked with | else: its secret was asked for |
| `DELETE /api/v1/users/{name}/second-factor` | always, from a session alone | – |
| `POST /api/v1/users/{name}/second-factor/recovery` | always, from a session alone | – |
| `POST /api/v1/users/{name}/second-factor/code` | always, from a session alone | – |
| `PUT /api/v1/users/{name}/second-factor/provider` | always, from a session alone | – |
| `POST /api/v1/users/{name}/email/verify` | – | always: it mails the stored address that waits alone |
| `POST /api/v1/users/{name}/tokens` | a session; idle_exempt true; manages_users true | a key used directly otherwise |
| `PUT /api/v1/users/{name}/tokens/{id}` | always | – |
| `POST /api/v1/users/{name}/tokens/{id}/rekey` | always | – |
| `DELETE /api/v1/users/{name}/tokens/{id}` | – | always |
| `POST /api/v1/users/{name}/identities` | always | – |
| `PUT /api/v1/users/{name}/identities/{id}` | always | – |
| `DELETE /api/v1/users/{name}/identities/{id}` | where an address goes with it, as for a removal of the address | else |
| `POST /api/v1/users/{name}/identities/link/{key}` | – | always: the confirmation asks |
| `POST /api/v1/users/{name}/identities/link/pending/{code}` | always | – |
| `DELETE /api/v1/users/{name}/identities/link/pending/{code}` | – | always |
| `PUT /api/v1/me/profile` | a password or a record, one's own or another's (S for another's); a role beyond the user's, or an enabled one for a disabled (S); a disabled user enabled; an end later, or removed; bound_by_maker or scoped cleared; email, one's own with current_password or a proof and never on a session's mark, another's as any change that gives | the display name; disabling; a narrower role; an earlier end; a password removed |
| `POST /api/v1/me/profile/email/verify` | – | always: it mails the stored address that waits alone |
| `POST /api/v1/me/profile/register` | – | always: it stores nothing |
| `POST /api/v1/me/profile/second-factor` | always | – |
| `PUT /api/v1/me/profile/second-factor` | the password no longer the one its secret was asked with | else: its secret was asked for |
| `DELETE /api/v1/me/profile/second-factor` | always, from a session alone | – |
| `POST /api/v1/me/profile/second-factor/recovery` | always, from a session alone | – |
| `POST /api/v1/me/profile/second-factor/code` | always, from a session alone | – |
| `PUT /api/v1/me/profile/second-factor/provider` | always, from a session alone | – |
| `POST /api/v1/me/profile/tokens` | a session; idle_exempt true; manages_users true | a key used directly otherwise |
| `PUT /api/v1/me/profile/tokens/{id}` | always | – |
| `POST /api/v1/me/profile/tokens/{id}/rekey` | always | – |
| `DELETE /api/v1/me/profile/tokens/{id}` | – | always |
| `POST /api/v1/me/profile/identities` | always | – |
| `PUT /api/v1/me/profile/identities/{id}` | always | – |
| `DELETE /api/v1/me/profile/identities/{id}` | where an address goes with it, as for a removal of the address | else |
| `POST /api/v1/me/profile/identities/link/{key}` | – | always: the confirmation asks |
| `POST /api/v1/me/profile/identities/link/pending/{code}` | always | – |
| `DELETE /api/v1/me/profile/identities/link/pending/{code}` | – | always |
| `POST /api/v1/providers` | always | – |
| `PUT /api/v1/providers/{key}` | unless its one field is enabled false | disabling |
| `DELETE /api/v1/providers/{key}` | – | always |
| `POST /api/v1/roles` | always | – |
| `PUT /api/v1/roles/{key}` | a capability added; the guest flag taken away | the name; capabilities removed; the guest flag set |
| `DELETE /api/v1/roles/{key}` | – | always |
| `PUT /api/v1/roles/{key}/labels/{lang}` | – | always |
| `DELETE /api/v1/roles/{key}/labels/{lang}` | – | always |
| `PUT /api/v1/roles/{key}/disabled` | false | true |
| `PUT /api/v1/capabilities/{key}` | enabling | disabling |
| `PUT /api/v1/capabilities/{key}/second-factor` | always | – |
| `POST /api/v1/integrations/{uuid}/approve` | always | – |
| `POST /api/v1/integrations/{uuid}/refuse` | – | always |
| `POST /api/v1/integrations/{uuid}/accept-instance` | always | – |
| `PUT /api/v1/integrations/{uuid}` | a capability added to max_caps; state active from disabled; units_to_integrations turned on | the name; a narrower maximum; disabling; units_to_integrations turned off |
| `PUT /api/v1/integrations/{uuid}/users/{id}` | a user linked | null |
| `DELETE /api/v1/integrations/{uuid}` | – | always |
| `POST /api/v1/maintenance/on` | always, from a session alone | – |
| `POST /api/v1/auth/end-sessions` | always, from a session alone | – |
| `POST /api/v1/auth/remove-passwords` | always, from a session alone | – |
| `POST /api/v1/auth/confirm-addresses` | always, from a session alone | – |
| `PUT /api/v1/settings` | auth.key_idle_days changed; auth.password_login turned on | every other key |
| `PUT /api/v1/mail` | always; where mail goes, silencing it and the reset ask the password itself | – |
| `POST /api/v1/mail/dismiss` | the password itself | – |
| `POST /api/v1/mail/test` | – | always: it uses the stored settings alone |
| `POST /api/v1/server-backups` | – | always |
| `POST /api/v1/server-backups/upload` | always | – |
| `POST /api/v1/server-backups/key-file/settle` | – | always |
| `PUT /api/v1/server-backups/{id}/pin` | – | always |
| `POST /api/v1/server-backups/{id}/check` | – | always |
| `DELETE /api/v1/server-backups/{id}` | – | always |
| `PUT /api/v1/server-backups/{id}/copies/{target}` | – | always |
| `DELETE /api/v1/server-backups/{id}/copies/{target}` | – | always |
| `POST /api/v1/server-backups/{id}/copies/{target}/pull` | always | – |
| `POST /api/v1/server-backups/{id}/retry` | a failed copy on a local target where none on a local target is there, put again from another | a copy from one on a local target; a copy to another target; a backup made again |
| `POST /api/v1/server-backup-targets` | – | always |
| `PUT /api/v1/server-backup-targets/{uuid}` | – | always |
| `DELETE /api/v1/server-backup-targets/{uuid}` | – | always |
| `POST /api/v1/server-backup-targets/{uuid}/test` | – | always |
| `POST /api/v1/server-backup-keys` | always | – |
| `POST /api/v1/server-backup-keys/{uuid}/confirm` | always | – |
| `PUT /api/v1/server-backup-keys/{uuid}` | – | always |
| `DELETE /api/v1/server-backup-keys/{uuid}` | – | always |
| `POST /api/v1/server-backups/{id}/restore/plan` | – | always |
| `POST /api/v1/server-backups/{id}/restore` | always | the plan |
| `POST /api/v1/server-backups/{id}/check-key` | – | always |
| `POST /api/v1/setup/backup` | – | always: the open server alone |
| `POST /api/v1/setup/backup/list` | – | always: the open server alone |
| `POST /api/v1/setup/backup/fetch` | – | always: the open server alone |
| `POST /api/v1/setup/backup/plan` | – | always: the open server alone |
| `POST /api/v1/setup/backup/restore` | – | always: the open server alone |
| `POST /api/v1/apartments/{id}/users/{name}/stays` | always | – |
| `PUT /api/v1/apartments/{id}/users/{name}/stays/{stay}` | an earlier start, a later end, an end or a start removed | a stay that shrinks or does not change |
| `DELETE /api/v1/apartments/{id}/users/{name}/stays/{stay}` | – | always |

- **A session** is not asked within 5 minutes after a password was entered on it,
  while the user still has the password it had then
  (the upgrade of its stored record to version 2 is no other password):
  a sign-in by a password (OPAQUE included) or through a provider marks the
  session it makes, and a proof sent with one of its requests marks it again,
  from when the proof was issued, its password entered, not from its use.
  The window slides (AP SecondFactor v1.20, Block 30): every ask it lets
  through renews it for another 5 minutes, and it ends 30 minutes after the
  password was entered at the latest, however often it was renewed; a
  password entered again, by a proof, starts it anew.
  A one-time code's window is not this one and does not slide ("The second
  factor", "Turning it off": a code of the last 5 minutes).
  A session made from a key (`POST /api/v1/login/key`) starts unmarked.
  The mark is kept in memory: a restart forgets every mark,
  a sign-out and a revoke end the session's,
  and `DELETE /api/v1/me/password-mark` forgets the caller's (`204`,
  a key `204` with nothing to forget),
  which the web UI sends in the app as it leaves the screen.
  `GET /api/v1/me` says until when it stands now (`password_until`),
  which moves on with each ask it lets through, up to the cap.
- **An API key used directly** is asked at every such change;
  it makes a key unasked, since it could make one by its session as well.
- **S, a key switched to manage users:**
  an API key held to addresses whose `manages_users` is on, used directly,
  passes the asks marked S unasked: a user added with a password,
  another user's password set, a role beyond the user's given (AP KeyLife v1.3,
  Block 12, D26-A, D45-A).
  Everything else still asks it: its own user's password and sign-in,
  a user enabled, a later end, identities, providers, roles and capabilities,
  integrations, any key's list, switch, secret and life,
  and the server's backups;
  a session made from such a key is asked as any ("Tokens").
- **The proof** of the password goes with the request in the header
  `X-Massimo-Password-Proof`, on any route and method:
  the one `POST /api/v1/login/start` with `"purpose": "proof"` answers,
  or for a user still of version 1 `POST /api/v1/login` with it,
  good once, for its user alone, for 5 minutes.
  A user with a second factor gets it from `POST /api/v1/login/second`,
  after the code ("The second step");
  a session is likewise taken as having had a password entered only after it.
  It is spent at the ask, even where the write then fails; one that is wrong,
  used, too old or another user's is `403 password_proof_wrong`.
  `PUT /api/v1/users/{own}` takes its body's `proof` or a right
  `current_password` as the ask's proof as well,
  and the header's proof in place of `current_password`.
  A user with a second factor gives its code beside `current_password`,
  in `code` (`403 2fa_code_needed`, `2fa_code_wrong`),
  judged and counted as at the sign-in ("The second step");
  a wrong `current_password` counts as a failed sign-in towards the lockout,
  of the address and of the user (`429 address_locked_out`, `user_locked_out`).
- **The refusal** is `403` with the code `password_needed` and the params `user`,
  the caller's user, and `way`, how it can answer: `password`,
  with its password; `provider`, by a sign-in through its provider again,
  which marks the new session, the change then being made again; `first`,
  while the server has never had a password or a provider's account,
  by setting the user's first password, which asks nothing, and then its proof;
  `code`, a user without either who signs in with one-time codes, with its
  current one ("Unlocking a session");
  `none`, a user without any of these, whom a manager gives a password,
  or `massimo user passwd` on the box.
  Never `401`, which would sign a page out.
  The ask comes after the request is read and the caller's rights and the target
  are checked, before anything is written: a refused request writes nothing.
- **The first way in:**
  while the server has never had a password or an account at a provider (the
  setting `auth.way_in`, which the first one latches,
  a removed user's password counting too), a password, one's own or another's,
  a user added with one, an account at a provider assigned or a link confirmed,
  and a provider added or changed ask nothing,
  so that the first password is set with the settings file's key,
  or a server of providers alone gets its first account;
  a sign-in through a provider that binds an account or makes a user latches it too.
- **An integration's calls,** with its key or for one of its users,
  are never asked, it having no password to give;
  a change of `auth.key_idle_days`, and `auth.password_login` turned on,
  are then refused (`403 setting_not_integrations`).
- **One ask a request:**
  a request that gives access in several ways,
  a role and an end date of a user say, asks once, a proof being good once.
- **Judged as it is written:**
  a user's, a role's and an integration's change that was not asked is judged
  again on the row it writes, and asked where a change made meanwhile,
  a user disabled say, makes it give; a setting,
  right before the settings are written.
  A user's or a role's write gives up for that and is made once more,
  so that nothing is asked while the store's transaction is open;
  a user changed more than once meanwhile is `409`, its fields not written.
- **A retry with the same `Idempotency-Key`** replays the `403`:
  a client sends the proof with a new key.

### Maintenance mode

`massimo maintenance on` on the server (docs/server.md, "Maintenance mode"),
or an owner by `POST /api/v1/maintenance/on`,
shuts the API while the server goes on with its own work.
While it is on, every `/api` route answers `503` with the code `maintenance`,
in every one of the three modes above.
Sessions and API keys are refused, not ended:
they work again once the mode is off.
Let in are:

- `GET /api/v1/key-statements`, `POST /api/v1/server-proof`
  and `POST /api/v1/tokens/revoke`;
- `POST /api/v1/maintenance/enter`, with the maintenance key;
- a session that key opened;
- the settings file's `MASSIMO_API_TOKEN` as the bearer, from the box itself alone:
  the TCP peer is a loopback address
  and the request carries no header a proxy adds
  (`Forwarded`, `X-Forwarded-For`, `X-Real-IP` and the other forwarding headers).
  A reverse proxy on the same machine that adds none of them
  makes every request look local:
  such a set-up must not rely on the settings file's key being held to the box.

An event stream opened by `?ticket=` or `?token=` is refused too,
unless its ticket or token is that of a session the maintenance key opened.
Within a few seconds of the switch every other event stream ends,
one opened with the settings file's key among them,
and none of those opens while the mode is on.
The Cube proxies and their discovery replies close too,
unless `maintenance on` was given `-proxies keep`
(docs/server.md, "Maintenance mode").
`GET /healthz` says `maintenance: true` while the mode is on;
the page's files and `GET /ca.crt` are answered as ever.
At each start with the mode on,
and when the page or a phone's app switches it on,
the log has a `maintenance` warning,
an alert for a holder of `audit`, which the mode going off settles.

## Identifiers

- `{sn}` is a Cube's serial number, as printed on it (`KEQ0000100`);
  case does not matter.
- `{rf}` names a device: by its serial number, as printed on it (`MEQ0000101`),
  case not mattering, or by its radio address, six hex digits (`0a0102`);
  the two cannot be confused.
  A serial reaches a device while the Cube has it, and a serial the Cube
  does not have is `404`.
  Radio address 000000 is no device's and is `400` ("radio address 000000 is no device"):
  a Cube can list an entry there, which no list of the API shows,
  and nothing is sent to it (docs/cube-protocol.md).
  The answers carry both, `serial` and `rf_address`,
  and the audit names a device by its serial (`device:MEQ0000101`).
- `{id}` is a room number as the Cube assigns it (1..255).
- A room's virtual wall thermostat is also `{rf}`:
  by its radio address, its serial (`VWT0000005`) or its room, `room-5`
  (see "The virtual wall thermostat").

## Errors

Errors are `{"error": "<message>"}` with a matching status: `400` bad input,
`401` missing or wrong token, `403` a user who may not do this,
`429` locked out after repeated wrong tokens, tickets or passwords,
`404` unknown Cube, device or room,
`409` the command was replaced by a newer one for the same target before it was sent (or,
for a restore, a guard rail: see POST /restore),
`413` a body over the limit (a backup of more than 1 MB),
`502` the Cube discarded the command or the connection failed,
`503` the Cube has not sent its greeting yet, or the server is in maintenance mode.

A refusal a client may meet carries a `code` beside `error`,
which says what was refused,
and `params`, the values its text names, by name (AP ErrorCodes):

```json
{"error": "room 2 has no thermostat", "code": "room_no_thermostat", "params": {"room": 2}}
```

- `code` is lower-case words joined by `_`, and never renamed once released;
  one code may come with more than one status (a `409` on a write,
  a `404` on a read).
  The table below lists them.
- `params` holds a room as its `{id}`, a number
  (so does a parameter whose name ends in `_room`),
  a device as the request named it, its radio address or its serial,
  and devices as a list of radio addresses;
  it is absent where the text names nothing.
  `reason`, where a refusal names another one that stopped it,
  is that one as an error answer, its `error`, `code` and `params`.
- `error` stays the server's English text, as the log has it:
  a client that finds no `code`, or one it does not know,
  shows `error` and goes by the status.
- An error without a code is input no client sends (a body that does not parse,
  an id out of range) or a failure on the server's side.
  A route's refusal with `401`, `403`, `404`, `409`, `412`, `413`, `429`, `502`
  or `503` has one wherever a client can meet it,
  which `TestErrorCodes` holds the server's sources to.
- A Go error the server passes on, the store's, a package's or the link's,
  keeps its own words as `error`, with the code of its kind;
  one of no kind a client meets keeps none,
  and a command's that is of no known kind is `command_failed`,
  its words the `reason`.

**An error kept with a result**,
of a step or a run that failed and that no refusal answered,
has the same three fields beside the result's own:

```json
{"ok": false, "error": "step 3 (…): engine: command discarded by the cube", "code": "command_discarded"}
```

- So do a command's row and its steps (`GET /api/v1/commands/{id}`)
  and the replay of its `Idempotency-Key`,
  a restore's run and steps (`GET …/restore`,
  the events `restore_step` and `restore_done`),
  a room configuration's devices, a repair's steps,
  the log's lines and the stream's events,
  and the last failed reboot (`GET /api/v1/reboot`).
- So do the server's backups: a backup's and a copy's `error`,
  kept in the store, a job's steps, a target's test,
  and a restore's answer ("Server backups").
  Where the error's words are a field beside others,
  a target added's `scan_error` and a restore plan's `refused`,
  `env_refused` and `tls_refused`,
  its code and params stand beside it as `<field>_code` and `<field>_params`.
- Why an action is refused now, `blocked` of `GET /api/v1/reboot`,
  `GET /api/v1/restart` and `GET /api/v1/update`,
  has its code and params beside it as `blocked_code` and `blocked_params`:
  the refusal a `POST` meets.
- So has every field that is a string beside other fields,
  `check_error` and `source_error` of `GET /api/v1/update`,
  its code and params beside it as `<field>_code` and `<field>_params`;
  its `start_error` and `backup` have `code` and `params` beside their `error`.
- What the next start refuses of the settings,
  `refused` of `GET /api/v1/restart` and `POST /api/v1/reload`,
  has its code and params beside its `error` where the server knows it.
- One kept before the server gave codes has its `error` alone,
  which a client shows as it is.

**An error from outside the server's own code**,
of the network, the system, TLS or an HTTP server,
is known by its cause (AP ErrorCauses):
where the server gives such an error a code,
the code is its cause's (the causes in "Error codes" below),
and `params` holds the values the cause's text names,
among them always `detail`, the error's English text.
The code stands beside that text, which stays the error,
or, where the error stopped what a refusal refuses,
in the refusal's `reason`;
a `500` of `POST /api/v1/update` whose helper could not be asked or started
keeps its own words as `error`, with the cause's code.
An error of no cause the server knows keeps no code,
and a client shows its text.

The web UI says each code in the page's language (docs/ui-internals.md,
"Signs, texts and buttons").

A room command is discarded by the Cube while it holds no state for a device in that room:
one that never reported,
or one that has not reported since the Cube restarted (window contacts only
transmit on a window change).
The error message then names the devices and the response carries their
addresses as `no_state`,
and with the room as `params` (`command_discarded_no_state`).
Make them report (open and close the window, turn the thermostat's wheel),
replace a dead battery, or remove the device from the Cube:

```json
{"error": "engine: command discarded by the cube: the cube holds no state for room 4 members 0a0104, 0a0105 …",
 "code": "command_discarded_no_state", "params": {"room": 4, "devices": ["0a0104", "0a0105"]},
 "no_state": ["0a0104", "0a0105"]}
```

### Error codes

The codes a client may branch on, by area,
each with the statuses it comes with and its `params`;
`TestErrorCodes` holds the table to the server's codes and to the web UI's texts.

**The maintenance mode** ("Maintenance mode"), on any `/api` route:

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `maintenance` | 503 | – | the server is in maintenance mode, and the request is none it lets in |
| `maintenance_off_key_only` | 403 | – | `POST /api/v1/maintenance/off` without a session the maintenance key opened |
| `maintenance_session` | 403 | – | a session the maintenance key opened asks for a session, a key or a token that would outlive the mode |
| `maintenance_on_session_only` | 403 | – | `POST /api/v1/maintenance/on` with an API key, the settings file's among them |
| `maintenance_not_here` | 403 | – | `POST /api/v1/maintenance/on` on the server an app carries on a phone |
| `invalidation_session_only` | 403 | – | `POST /api/v1/auth/end-sessions`, `/remove-passwords` or `/confirm-addresses` with an API key, the settings file's among them |

**The lookups** every request to a Cube, a room or a device passes:

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `cube_unknown` | 404 | `cube` | the server serves no Cube of that serial |
| `cube_none` | 404 | – | `GET /api/v1/events` and its ticket: the server serves no Cube |
| `cube_not_connected_yet` | 503 | – | the Cube has not sent its greeting yet |
| `room_unknown` | 404 | `room` | the Cube has no room of that id, or the room is hidden |
| `device_unknown` | 404 | `device` | the Cube has no device of that radio address or serial, or the device is hidden |

**A device's life** (see "Device lives"):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `device_life_unknown` | 409 | `device` | the store keeps no life of the device yet: the Cube's list does not name it, or the server has no store |
| `device_life_answered` | 409 | `device` | `revive` or `new` for a life that is no re-pairing waiting for an answer, and `new` for an answered life whose failed move the server does not remember (it restarted, the device moved since, or no move failed) |
| `device_life_not_revivable` | 409 | `life`, `device` | `revive` names another life than the device's last ended one on the Cube |
| `device_life_new_needs_move` | 409 | `device` | `PUT …/devices/{rf}` with `"life": "new"` and no move of a listed device to another room |
| `device_life_unanswered` | 409 | `device` | `PUT …/devices/{rf}` with `"life": "new"` for a provisional life, a re-pairing nobody has answered yet: answer it first |
| `device_life_not_started` | – | `device`, `reason` | not a refusal: the `life_error` of a `PUT …/devices/{rf}` with `"life": "new"` whose move went through but whose new life was not started (`200`), `reason` why as a token: `stayed` (it stayed in its room), `ended` (its life ended or changed meanwhile), `unanswered` (a re-pairing waiting for an answer) or `store` (the store did not take it), which the page says as `err.device_life_not_started.<token>` |
| `replaces_unknown` | 404 | `uuid` | no device life of that uuid |
| `replaces_self` | 409 | `device` | the device names its own life as the one it replaces |
| `replaces_same_device` | 409 | `device` | the predecessor is a life of the same device, its `device_key` the same: that is a revival |
| `replaces_loop` | 409 | `device`, `uuid` | the predecessor's own chain of predecessors leads back to the device |
| `replaces_taken` | 409 | `uuid` | another device replaces that life already |
| `replaces_other_cube_same_device` | 409 | `device` | the predecessor is a life of the same device, its `device_key` or its serial the same, on another Cube: the lives of different Cubes are kept apart |
| `replaces_other_type` | 409 | `device`, `type`, `predecessor_type` | the predecessor is of another type family than the device: the two radiator thermostats (`radiator_thermostat`, `radiator_thermostat_plus`) are one family, and `wall_thermostat`, `shutter_contact` and `eco_switch` one each |
| `replaces_unanswered` | 409 | `uuid` | the predecessor is a re-pairing nobody has answered yet: answer it first |
| `replaces_active_other_cube` | 409 | `uuid`, `cube` | the predecessor is active on another Cube, `cube`: take it out of its room or remove it there first |
| `replaces_choice_needed` | 400 | `uuid`, `choices` | the predecessor is active or hidden_in_room and the replacement's `predecessor` is missing, `choices` the two, `room0` and `remove`; or it is unpaired and `predecessor` is not `remove`, `choices` `remove` alone |
| `replaces_choice_unused` | 400 | `uuid`, `state` | `predecessor` given for a predecessor that is neither active, hidden_in_room nor unpaired, `state` `ended` or `hidden` |
| `replaces_needs_preview` | 409 | `uuid`, `route` | `POST …/life` with `replaces` names an active, hidden_in_room or unpaired predecessor, which only the replacement's route, `route`, replaces |
| `replaces_unparkable` | 409 | `device`, `type` | the replacement's `room0` for a predecessor `device` of a `type` that has no word for a parked name: remove it instead |
| `life_restore_no_source` | 409 | `device` | the device was neither revived nor replaces another |
| `life_restore_no_settings` | 409 | `uuid` | the predecessor is no device of a served Cube, and no stored backup of its Cube holds its settings |
| `life_restore_types_differ` | 409 | `device`, `type`, `source_type` | the device and its predecessor are not both radiator thermostats or both wall thermostats |
| `life_restore_same` | 409 | `device` | the device has its predecessor's settings already |
| `life_restore_unread` | 409 | `device` | the restore planner noted that the device's configuration (its C line) has not been read yet, so its settings cannot be compared with its predecessor's |

**A room's thermostats**,
which its setpoint, its configuration and its week programme go to:

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `room_no_thermostat` | 409, 404 | `room` | the room has no thermostat: a write is `409`, a read of its programme `404` |
| `room_thermostat_unplaced` | 409, 404 | `room`, `device` | the Cube's list has a thermostat in the room, `device` the first, but its C line names another room or none, so that the Cube has no thermostat there; the repair `…/devices/{rf}/repair/place` puts it there |

**Rooms and devices**, their names, the rooms they are in,
and the Cube's structure, which one change at a time writes.
While a restore writes names and moves devices, a rename, move, removal,
room delete, pairing or repair of the structure is refused with `config_locked`
(below, "The structure lock"):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `structure_change_running` | 503 | – | another change of the Cube's rooms and devices did not end within the request's time |
| `name_empty` | 400 | – | a room's or a device's name is empty |
| `name_too_long` | 400 | `max` | the name is longer than `max` bytes, the Cube's limit |
| `room_ids_full` | 409 | – | a `room_name` asks for a new room and every id from 1 to 254 is taken |
| `room_not_empty` | 409 | `room`, `device` | a room to delete still has a device, `device` the first |
| `room_wall_thermostat_taken` | 409 | `room`, `device` | a wall thermostat moved, added, placed or listed into a room that has one, `device` |
| `device_room_needed` | 409 | `device` | a device in no room yet, written without a `room_id` or `room_name` |
| `device_settings_not_copied` | 502, 409 | `device`, `room`, `reason` | the device is in the room, but copying the room's settings to it stopped, for `reason`, with its status |
| `setpoint_mode_invalid` | 400 | – | a setpoint's `mode` is none of `auto`, `manual`, `vacation`, `boost` |
| `device_zero_address` | 400 | – | the path names the radio address 000000, which a Cube may list but is no device |
| `metadata_not_written` | 400 | `reason` | the Cube's room and device list with the change cannot be encoded, for `reason` |
| `setpoint_until_invalid` | 400 | – | a vacation's `until` is no `YYYY-MM-DD HH:MM` on the hour or the half hour, or a date out of range |

**A device's and a room's configuration**,
a value out of the range the original software offers:

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `config_temp_offset_invalid` | 400 | – | `temp_offset` is no multiple of 0.5 from -3.5 to 3.5 |
| `config_window_minutes_invalid` | 400 | – | `window_open_minutes` is not 0..60 in steps of 5 |
| `config_boost_minutes_invalid` | 400 | – | `boost_minutes` is not 0..30 in steps of 5, or 60 |
| `config_boost_valve_invalid` | 400 | – | `boost_valve_pct` is not 0..100 in steps of 5 |
| `config_decalc_hour_invalid` | 400 | – | `decalc_hour` is not 0..23 |
| `config_valve_pct_invalid` | 400 | `field` | `max_valve_pct` or `valve_offset_pct`, `field`, is not 0..100 |
| `temp_invalid` | 400 | `field` | a temperature, `field` (`temp` of a setpoint), is no multiple of 0.5 from 4.5 to 30.5 °C |
| `config_decalc_day_invalid` | 400 | – | `decalc_day` is no day of the week |
| `config_not_encodable` | 400, 502 | `reason` | the settings merged with the device's own cannot be encoded, for `reason`; `502` as a copy's `reason` |
| `config_min_above_max` | 400 | `device` | the changes would put `device`'s minimum temperature above its maximum |
| `config_nothing_to_send` | 400 | – | no change of the request differs from what is written |
| `config_plan_changed` | 409 | – | the run's plan is not the one asked for any more |
| `config_field_not_for_device` | 400 | `field`, `device` | the named thermostat's type has no setting `field` |
| `config_field_not_for_room` | 400 | `field`, `room` | no thermostat of the room has `field`, or it is per device |
| `config_run_running` | 409 | – | a settings run of the Cube is running or waiting |
| `config_run_none` | 404 | – | no settings run of the Cube to abort |
| `config_run_unknown` | 404 | `run` | the Cube holds no settings run `run` to retry or undo |
| `config_locked` | 409 | `run` | the settings cannot be written while the settings run or restore `run` is going; also a rename, move, removal, room delete, pairing or structure repair while a restore writes names and moves, with who started it in `by`; a scoped user is given no `run` and no `by` |
| `config_backup_not_stored` | 503 | `reason` | the backup before the run was not stored, for `reason` |
| `program_day_invalid` | 400 | `day`, `reason` | a day of the week programme cannot be written, for `reason`: too many switch points, times that do not increase, not ending at 24:00, a temperature out of range |
| `program_changed` | 412 | – | a week programme's `If-Match` names another tag than its current one, which `etag` carries |

**A room's virtual wall thermostat** (see "The virtual wall thermostat"):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `vwt_lock_no_wall_thermostat` | 409 | `room` | a lock of a room without a real wall thermostat |
| `vwt_rename_with_room` | 409 | `room` | a rename or a move of the virtual wall thermostat, which goes with its room |
| `vwt_remove_with_room` | 409 | `room` | a removal of the virtual wall thermostat, which goes with its room |
| `vwt_temp_method_invalid` | 400 | – | `temp_method` is neither `median` nor `mean` |
| `vwt_address_invalid` | 400 | – | `rf_address` is neither six hex digits nor `""` |
| `vwt_address_real` | 409 | `device` | `rf_address` is a real device's, `device` |
| `vwt_address_taken` | 409 | `address`, `room` | `rf_address`, `address`, is the virtual wall thermostat's of another room |

**The pairing and new batteries**:

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `pairing_seconds_invalid` | 400 | `max` | `seconds` is not 1..`max` |
| `pairing_running` | 409 | – | the Cube is in pairing mode already |
| `battery_no_report` | 409 | `device` | the Cube holds no current report of the device |
| `battery_still_low` | 409 | `device` | the device still reports its batteries low |

**A command's result**, of a write sent to the Cube through its queue;
`error` is the result's own:

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `command_superseded` | 409 | – | a newer command for the same target replaced it before it was sent |
| `command_discarded` | 502 | – | the Cube discarded the command |
| `command_discarded_no_state` | 502 | `room`, `devices` | the Cube discarded a room command, since it holds no state for those members of the room, also in `no_state` |
| `command_unwanted` | 502 | – | the command was no longer wanted when its turn came |
| `cube_not_connected` | 502, 503 | – | the server's connection to the Cube is down: a command's result `502`; `503` for a request that needs the connection before it sends, as pairing, a removal, a repair, a backup or a restore |
| `cube_busy` | 502 | – | another command is waiting for the Cube's reply |
| `command_timed_out` | 502 | – | the command's time ran out while it waited for the radio budget or its turn: it was withdrawn, and nothing of it is sent later |
| `cube_no_reply` | 502 | – | the Cube left a line of the command unanswered within the reply timeout |
| `command_failed` | 502 | `reason` | the command failed for another `reason`, the link's own words: the connection dropped, a reconnect failed |
| `server_restarted` | 503 | – | a command's row the server's start dropped while its request ran; a replay of its `Idempotency-Key` answers it |

A write has its time, two minutes, or five for a room's configuration,
a week programme and a device's move, the wait for its turn included.
One not begun by then is withdrawn;
one the queue is sending by then is answered with the Cube's result.
While the Cube has few free memory slots (under 5) or its duty cycle is used up,
the queue holds radio commands for longer than that,
so a write is refused then, not sent late.
A client that goes away does not end its setpoint, key lock,
configuration or week programme:
it is still sent within its time, and confirmed.

**A Cube added, changed or removed**
(`POST /api/v1/cubes`, `PUT` and `DELETE /api/v1/cubes/{sn}`),
its fields as typed in its form:

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `cube_name_bad` | 400 | `max` | the name is longer than `max` bytes, is no text or has a control character |
| `cube_address_bad` | 400 | `address` | `address` is not `host` or `host:port` |
| `cube_address_port_bad` | 400 | `address` | the port of `address` is not 1 to 65535 |
| `cube_proxy_address_bad` | 400 | `address` | `proxy_address` is not `host[:port]` or `:port` |
| `cube_proxy_address_port_bad` | 400 | `address` | the port of `proxy_address` is not 1 to 65535 |
| `cube_proxy_serial_bad` | 400 | `serial` | `proxy_serial` is not letters and digits, at most 16 |
| `server_no_store` | 503 | – | the server runs without a store, which the request needs: a Cube's row, the settings, the update's answer, the push key, `GET /api/v1/store` |
| `cube_served_already` | 409 | `cube` | `POST`: the Cube is served already |
| `cube_restore_not_removed` | 409 | `cube` | `POST` with `restore`: the serial has a row that is not removed |
| `cube_restore_unknown` | 404 | `restore`, `cube` | `POST` with `restore`: the serial has no removed row of that uuid |
| `cube_not_stored` | 409 | `cube` | the Cube is served for this run only (`-addr`, `-sn`), not from the store, so its row is not changed or removed here |
| `cube_hidden_bad` | 400, 409 | `address` | an address of `hidden` is no radio address of six hex digits; `409` for a stored row's |
| `cube_row_not_found` | 404 | – | the store has no row of the Cube, or no removed one of the `restore` |
| `cube_row_exists` | 409 | – | `POST`: the store has a row of the serial |

**A Cube's refresh and reboot** (`POST …/refresh`, `POST …/reboot`),
and a change of a Cube that has not said its serial:

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `cube_serial_not_known_yet` | 409 | – | the Cube has not reported its serial yet |
| `cube_address_not_known_yet` | 409 | – | the Cube has no address: none is given, and discovery has not found it |
| `cube_rebooting` | 409 | – | a refresh while the Cube reboots: its greeting after the reboot reads it again |
| `cube_reboot_pending` | 409 | `pending` | more radiograms are pending, as the Cube last said, than the request's `pending`: a reboot drops them |
| `cube_refresh_failed` | 502 | `cube`, `reason` | the refresh's reconnect failed, for `reason`, with the link's state where it is down |
| `cube_reboot_failed` | 502 | `cube`, `reason` | the R was not sent, for `reason` |
| `reset_window_seconds_invalid` | 400 | `max` | `POST …/proxy/reset-window`: `seconds` outside 1 to `max` |
| `reset_window_in_maintenance` | 409 | – | `POST …/proxy/reset-window` while the maintenance mode is on |
| `cube_reset_running` | 409 | – | `POST …/factory-reset`: another `a:` is under way |
| `cube_reset_wrong_cube` | 409 | `found`, `serial` | `POST …/factory-reset`: the Cube connected reports the serial `found`, not `serial`; nothing was sent |
| `cube_reset_not_sent` | 502 | `reason` | the `a:` was not sent, for `reason` |
| `cube_reset_not_confirmed` | 502 | `reason` | the `a:` was sent and not answered with `A:`, for `reason`: the Cube may or may not have been reset |
| `discovery_port_taken` | 503 | – | `POST …/discover`: another program holds the discovery port |

**A Cube's backups and restores** (`…/backups`, `…/restore`):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `backup_no_history` | 503 | – | the Cube has no row in the store, so the server keeps no backups of it |
| `cube_not_served` | 409 | `cube` | a backup or a restore of a Cube whose row the store keeps and that the server does not serve |
| `backup_unknown` | 404 | `backup`, `cube` | the Cube has no stored backup of that id |
| `restore_running` | 409 | – | a restore to the Cube is running already, also one that started while this one waited for the structure |
| `restore_plan_changed` | 409 | – | the plan made again from the request differs from its `plan`: the Cube or the backup has changed; `error` names both |
| `restore_none` | 404 | – | `DELETE`: no restore is running or waiting; `POST …?retry=`: the Cube's restore over is not that one |
| `restore_aborted` | 409 | – | on a restore, its events and its command: it was aborted |
| `restore_interrupted` | 409 | – | on a restore, its events and its command: it was interrupted |
| `restore_move_failed` | 409 | `device`, `from`, `room` | on a restore's step: the Cube did not take the move; the device may be linked in neither room |
| `restore_move_slots` | 409 | `device`, `slots` | on a restore's step: the move needs more memory slots than the Cube has |
| `restore_backup_no_cube` | 400 | `cube` | the backup names no Cube; `cube` is this one |
| `restore_backup_other_cube` | 400 | `from`, `cube` | the backup is of the Cube `from`, not of `cube` |
| `cube_other_serial` | 409 | `found`, `serial` | a restore or a settings run: the Cube that answers is `found`, not the configured `serial` |
| `restore_file_too_large` | 413 | `max` | the file in the body is larger than `max` bytes |
| `restore_file_empty` | 400 | – | the body is empty |
| `restore_file_bad` | 400 | `reason` | the file is no backup the server reads, for `reason` |
| `restore_backup_not_stored` | 503 | `reason` | the backup before the restore was not stored; `reason` is that refusal as an error answer, or its text |

A backup taken or a restore planned while the server is not connected to the Cube
is refused with `503` and `cube_not_connected`.
A restore that waited 2 minutes for another change of the Cube's rooms and devices
is refused with `503` and `structure_change_running` (Rooms and devices, above).

**The computer's reboot, the server's restart and the settings file's reload**
(`/api/v1/reboot`, `/api/v1/restart`, `/api/v1/reload`):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `reboot_user_service` | 409 | – | on macOS, `serve` runs as Homebrew's service, as a user who cannot reboot the computer |
| `reboot_no_service` | 409 | – | the system does not run `serve` as its service: it runs in a terminal, in a container, or on Linux without systemd |
| `reboot_unavailable` | 409 | – | nobody reboots the computer from this server, for a cause `serve` does not name; `error` says it where `serve` gives one |
| `reboot_switched_off` | 409 | – | the owner's switch is off (`MASSIMO_REBOOT`, `-allow-reboot`) |
| `reboot_no_helper` | 409 | – | the root helper the system needs is not installed; `error` says how to install it |
| `reboot_begun` | 409 | – | the reboot has begun |
| `reboot_waiting` | 409 | – | a reboot waits, which a second reboot and a restart wait for |
| `reboot_not_waiting` | 409 | – | `DELETE`: no reboot waits |
| `reboot_open` | 403 | – | the server is open, and the request does not come from the box itself |
| `reboot_delay_bad` | 400 | `max` | `delay` is not 0 to `max` seconds |
| `restart_switched_off` | 409 | – | the restart is switched off (`-restart off`, `MASSIMO_RESTART=off`) |
| `restart_no_service_manager` | 409 | – | no service manager would start the server again: `serve` runs in a terminal, or under one it does not know (`-restart exit` trusts that one to start it again) |
| `restart_job_object` | 409 | – | on Windows, the server runs in a job object that would end `massimo service restart` with it |
| `restart_unavailable` | 409 | – | nobody would start the server again, for a cause `serve` does not name; `error` says it where `serve` gives one |
| `restart_under_way` | 409 | – | a restart is under way, which a second restart and a reboot wait for |
| `restart_open` | 403 | – | the server is open, and the request does not come from the box itself |
| `update_running` | 409 | – | an update is running, which a second update, a restart and a reboot wait for; `error` names the helper's state where it knows it |
| `reload_no_settings_file` | 409 | – | `POST /api/v1/reload`: the server reads no settings file |
| `settings_reload_failed` | 500 | `reason` | `POST /api/v1/reload`: the settings file could not be read, for `reason`, its error as `refused` of `GET /api/v1/restart` has it: with the code of the file's refusal or of its cause where it has one |
| `reboot_failed` | – | `reason` | `GET /api/v1/reboot`, the last reboot's `error`: the helper refused it, for `reason` |
| `reboot_not_done` | – | `after` | `GET /api/v1/reboot`, the last reboot's `error`: the computer is still up after `after` |

**An update** (`POST /api/v1/update`, `PUT /api/v1/update/answer`):
first why this box starts none from the API, then why not now:

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `update_managed` | 403 | – | a package manager updates the server, for a cause with no code of its own; `error` says it |
| `update_managed_by` | 403 | `manager`, `command` | the package manager `manager` updates the server, with `command` |
| `update_managed_brew` | 403 | `command`, `reason` | Homebrew owns the server, which cannot start `brew`'s update, for `reason`, the error with its code where it has one, `update_no_health_url` among them; `command` updates it |
| `update_managed_apt_source` | 403 | `source` | apt owns the server, and the apt source the update helper upgrades from, `source`, is missing or names no suite |
| `update_managed_apt_channel` | 403 | `suite`, `source`, `channel` | apt follows the suite `suite` of `source`, and `MASSIMO_UPDATE_CHANNEL` names another, `channel` |
| `update_open` | 403 | – | the server is open: it starts no update |
| `update_from_service` | 403 | – | on Windows, only the installed service starts updates |
| `update_no_helper` | 403 | – | no update helper is installed |
| `update_helper_off` | 403 | – | the update helper the package installed is off; `error` says how to turn it on |
| `update_job_object` | 403 | – | on Windows, the server runs in a job object that would end the update helper with it |
| `update_no_health_url` | 403 | `listen`, `reason` | on Windows, and in `update_managed_brew`'s `reason` under brew, the listen address `listen` has no `/healthz` the update helper could ask (port 0, a service name, no port), for `reason`, why it cannot be read: `listen_port_bad`, or the address's cause |
| `listen_port_bad` | – | – | `update_no_health_url`'s `reason`: the port of the listen address is no number from 1 to 65535 |
| `update_helper_unstartable` | 403 | – | the server cannot start a helper that outlives it, for a cause `serve` does not name; `error` says it |
| `update_no_channel` | 403 | – | no update channel is set, and the build has no flavour |
| `update_dev_build` | 403 | – | a development or modified build, which is updated by hand |
| `update_held` | 409 | `version`, `source` | `version` is held back: the helper found nothing to install for it, and no check since has found it in `source` |
| `update_not_in_source` | 409 | `version`, `source` | `version` is released, but the package source `source` has it not yet |
| `update_no_release` | 409 | `channel` | the channel has no release |
| `update_up_to_date` | 409 | `version` | the server runs the newest release, `version` |
| `update_not_offered` | 409 | `version`, `offered` | `PUT …/update/answer`: the answer's `version` is not the one offered, `offered` |
| `update_none_offered` | 409 | `version` | `PUT …/update/answer`: no version is offered |
| `update_auto_off` | 409 | `setting` | `PUT …/update/answer`, `tonight` or `skip`, while automatic updates are off by the setting `setting` |
| `update_check_failed` | 502 | `reason` | the check for a release failed, for `reason`, the check's error with its cause's code where it has one, and no release is known |
| `update_source_failed` | 502 | `source`, `reason` | reading the package source `source` failed, for `reason`, its error with its cause's code where it has one |
| `update_starting` | 409 | – | an update is being started already, the server's backup before it running; `error` names its version where it knows it |
| `update_backup_same_version` | 409 | `version` | `POST …/update/backup` for `version`, the one that runs |
| `update_backup_no_local_target` | 409 | – | the server's backup before the update failed, so the update did not start: no local target is switched on |
| `update_backup_failed` | 503, 500 | `reason` | the server's backup before the update failed, so the update did not start, for `reason`, the backup's error as an error answer, with its code where it has one: `503` where its time ran out |
| `update_no_local_target` | – | – | `GET /api/v1/update`, the failed `backup`'s `error`: no local target is switched on |

**The server's backups, their targets and keys**
(see "Server backups"); an error of a job keeps its own words as `error`:

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `server_backup_store_read_only` | 503 | – | the store is open read-only |
| `server_backup_unknown` | 404 | `backup` | no server backup of the path's uuid |
| `server_backup_not_found` | 404 | – | the backup a job names is none, or gone meanwhile |
| `server_backup_no_key` | 409 | – | no key is set, so no backup is made |
| `server_backup_no_copy` | 409 | – | no target holds a copy of the backup |
| `server_backup_has_copies` | 409 | – | `DELETE …/server-backups/{id}` of a backup a target holds a copy of |
| `server_backup_key_stays_local` | 409 | – | a push by hand of a backup that holds the box's key file (the backup taken before a restore that changes the key) to a target that is not local, on a server started without `-key-in-backups` |
| `server_backup_not_retried` | 409 | – | a retry of a backup made by hand that failed |
| `server_backup_nothing_to_retry` | 409 | – | a retry of a backup of which nothing failed |
| `server_backup_pull_local` | 409 | – | a pull from the local target |
| `server_backup_job_running` | 409 | – | another job of the server's backups runs on the data directory: serve's schedule, or a command |
| `server_backup_too_large` | 413 | `max` | an upload, or a new box's backup, larger than `max` bytes |
| `server_backup_not_a_backup` | 400 | – | the file is no server backup |
| `server_backup_newer_format` | 422 | – | the backup is of a newer format than this server reads |
| `server_backup_bad_signature` | 422 | – | the manifest's signature does not verify |
| `server_backup_payload_changed` | 422 | – | the payload is not the one the manifest names |
| `server_backup_timed_out` | 503 | – | the job's time ran out, or its client went away, before it was done |
| `server_backup_failed` | 502 | `reason` | the job failed, for `reason`: a target, the store or a file |
| `backup_target_unknown` | 404 | `target` | no target of the path's uuid |
| `backup_target_not_found` | 404 | – | the target a job names is none, or switched off |
| `backup_target_no_copy` | 404 | – | `POST …/server-backups/{id}/check` of the copy on a target that holds none of the backup, one deleted meanwhile |
| `backup_target_exists` | 409 | – | a target of that name exists |
| `backup_target_keeps_file` | 409 | – | the target keeps the file, as an S3 bucket's object lock does |
| `backup_target_kind_unknown` | 409 | `kind` | `PUT …/server-backup-targets/{uuid}` of a target whose kind this server does not know; kept too with the error of a job or a test of such a target |
| `backup_target_name_bad` | 400 | `max` | the name is empty, longer than `max` bytes, or holds a control character |
| `backup_target_settings_bad` | 400 | `reason` | the kind does not take the target's settings, for `reason` |
| `backup_target_secret_again` | 400 | – | a change to the settings that say where the secret goes, without the secret |
| `server_backup_key_recipient_bad` | 400 | – | the recipient is no public key the server takes, or a secret key |
| `server_backup_key_mixed_kinds` | 409 | – | a key of another kind than the keys set: post-quantum and classic do not go into one file |
| `server_backup_key_exists` | 409 | – | the key is set already |
| `server_backup_key_last_six` | 400 | – | `…/confirm` without six characters |
| `server_backup_key_confirm_wrong` | 422 | – | `…/confirm` with six that are not the key's last |
| `server_backup_key_unknown` | 404 | – | `…/confirm` of a key that is none, or whose hour is over |
| `server_backup_key_not_found` | 404 | – | the key a route names is none, or gone meanwhile |
| `server_backup_key_label_bad` | 400 | `max` | a key's label longer than `max` characters or with a control or an invisible formatting character, or `PUT …/server-backup-keys/{uuid}` without `label` |

**A server's restore and a new box from a backup**
(see "Server backups" and "A new box from a backup"):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `backup_key_file_bad` | 400 | – | `key_file` does not read as a key |
| `server_backup_key_wrong` | 422 | – | none of the keys in `key_file` opens the backup |
| `server_backup_newer_schema` | 422 | – | the backup's store is newer than this server's |
| `server_restore_needs_restart` | 409 | `reason` | users and sign-in, or the identity, on a server that cannot restart itself; `reason` is why not, as an error answer |
| `server_restore_key_waits` | 409 | – | a restore before this one replaced the server's key and the server has not restarted since |
| `server_restore_missing` | 409 | – | the backup's rows name rows of other scopes this store lacks; with the `report` |
| `server_restore_no_owner` | 409 | – | users and sign-in would leave the server without an enabled owner; with the `report` |
| `new_box_closed` | 409 | – | the server has users: the new box's window has closed |
| `new_box_holds` | 409 | – | the server holds a configured Cube, room or integration; `error` counts them |
| `new_box_has_data` | 409 | – | data came meanwhile, which the restore without a backup first would lose |
| `new_box_no_backup` | 404 | – | no backup was handed to the server |
| `new_box_backup_expired` | 404 | `minutes` | the backup handed waited longer than `minutes`, and went |
| `new_box_backup_replaced` | 409 | – | another backup was handed since; `error` names both uuids |
| `new_box_receiving` | 409 | – | another backup is being received |
| `new_box_body_too_large` | 413 | `max` | the body is larger than `max` bytes |
| `backup_target_failed` | 502 | `reason` | the target the request describes failed, for `reason` |
| `backup_target_no_backup` | 404 | `name` | the target lists no backup of that name |
| `backup_target_fetch_failed` | 502 | `name`, `reason` | fetching the backup `name` failed, for `reason` |

A restart or an update under way is `restart_under_way` and `update_running`;
a request without a store `server_no_store`.

**The errors of the server's backups kept with a result** (see "Server backups"):
a backup's and a copy's `error`, a job's step, a target's test and its scan,
and a restore's plan and answer, whose codes are these,
those of the refusals above, or a cause's (below).
A restore refused before the store changed for a file it cannot put in place
answers its code with `502`:

| Code | Status | Params | The error |
|------|--------|--------|-----------|
| `server_backup_copies_broken_off` | – | – | the backup was made and no target holds it yet: a stop or a crash broke its copies off |
| `backup_copy_missing_at_scan` | – | – | the target did not hold the copy at its scan |
| `backup_copy_missing_at_check` | – | – | the target did not hold the copy at its check |
| `backup_copy_wrong_size` | 422 | `path`, `target`, `size`, `want` | a check found the file `path` on the target `target` of `size` bytes, not the backup's `want`; refused where it is the last copy a restore, its plan, `check-key`, a download from the file's start, or a push or pull would read |
| `backup_copy_other_backup` | 422 | `path`, `target`, `backup` | a check found the file `path` on `target` to be the backup `backup`; refused as `backup_copy_wrong_size` |
| `backup_copy_changed` | 422 | `path`, `target` | a check or a scan found the file `path` on `target` not the one of its hash, or one that does not verify, its cause in `error`; refused as `backup_copy_wrong_size`, and for an upload of another file under a backup's uuid, `path` the copy's name |
| `backup_target_secret_lost` | – | `target` | the target's sealed secret does not open (`identity.key` changed): enter it again |
| `backup_target_host_key_unconfirmed` | – | `key_type`, `key` | an SFTP host's key, `key`, is not confirmed yet as the target's `host_key` |
| `backup_target_host_key_changed` | – | `key_type`, `key`, `pinned` | an SFTP host shows the key `key`, not the one confirmed, `pinned` |
| `backup_target_key_refused` | – | `user`, `detail` | an SFTP host refused the target's key for `user` |
| `server_restore_no_identity_key` | 422 | – | users and sign-in, or any scope whose rows hold a sealed value, asked of a backup that holds no key file, where this box's is not the one the backup's record names and no `identity_key` was given |
| `server_restore_key_replaced` | 409 | – | the key file the restore would take is one this box's record lists as replaced on purpose (`new-key`) |
| `server_restore_key_wrong` | 422 | – | the `identity_key` given is not the key file the backup's record names |
| `server_identity_key_bad` | 400 | – | `identity_key` does not read as a key file |
| `server_restore_accounts_unconfirmed` | 409 | – | users and sign-in or integrations of a restricted backup without `accounts_confirm` ("A backup from before the box's key") |
| `server_restore_accounts_changed` | 409 | – | `accounts_confirm` confirms another list than would come back now |
| `server_restore_accounts_no_users` | 409 | – | a restricted backup's accounts, which have no password, for a server without a user |
| `server_restore_accounts_role` | 409 | – | a restricted backup's role, missing here by its key, is one this box holds under another role key |
| `server_restore_restricted` | 409 | – | the env file, the TLS files or the identity asked of a restricted backup |
| `server_restore_units_only` | 409 | – | `units` alone asked of a restricted backup, which never restores them |
| `server_restore_no_env_file` | 502 | – | the env file asked of a backup that holds none |
| `server_restore_no_env_place` | 502 | – | the server reads no env file the backup's could go into |
| `server_restore_no_tls_files` | 502 | – | the TLS files asked of a backup that holds none |
| `server_restore_no_tls_place` | 502 | `file`, `role` | the server has no place for the backup's TLS file `file`, of the role `role` |
| `server_restore_unwritable` | 502 | `path`, `reason` | the server cannot write `path`, for `reason`, as an error kept with a result |
| `server_restore_files_failed` | – | `reason` | after the store's commit, not every file was put in place, for `reason` |
| `server_restore_restart_failed` | – | `reason` | the restart after a restore did not start, for `reason`: the restore's `restart.blocked` |

**The log and the server's facts**:

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `log_after_beyond` | 409 | `after` | `after` is beyond the log's newest line: the client reads the log again |
| `alert_unknown` | 404 | `line` | `POST …/log/alerts/{id}/settle`: the line is no open alert of the caller's and no open failed sign-in on their own name (no line of that id, one settled already, or an audit's line that the caller does not see, a second factor's reset among them for a caller without `audit`) |
| `alert_settle_forbidden` | 403 | `line` | `POST …/log/alerts/{id}/settle`: the line is a failed sign-in among the caller's alerts that the caller may not settle, having neither `users`, nor `guests` for a guest's name, nor the name itself; or a second factor's reset that a user made, the caller being no owner, while `auth.reset_settle_by_other` is on, one that names the caller, or any such reset where the call is through an integration; or the line is the time zone's warning (`time_zone`) or the shared-LAN alert (`proxy_apartments`) and the caller lacks `settings`; or the caller is scoped and the line is an alert of its rooms, listed to it without `settle`, of a kind a person settles (the house's to settle) |
| `alert_settled_otherwise` | 409 | `line`, `kind` | `POST …/log/alerts/{id}/settle`: the alert's kind is settled by a later event or its end, or a device's flag by its clearing, not by a person |
| `alerts_pending` | 503 | – | `POST …/log/alerts/{id}/settle`: the server is working the log's alerts out, after an update or a restore of the history; `Retry-After` is 5 |
| `config_not_shown` | 503 | – | `GET /api/v1/config`: the server does not show its settings in effect |
| `proxy_no_certificate` | – | – | `GET /api/v1/system`, the `error_code` of `proxy.certificate`: the proxy presented no certificate |
| `integrations_lan_not_asked` | 502 | `reason` | `GET /api/v1/integrations/found?refresh=1`: the LAN was not asked, for `reason` |

**A call through an integration** (see "Acting for an integration's users"),
whose `error` names the link that refused:

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `bad_header` | 400 | – | the header says something it may not |
| `not_integration` | 403 | – | the header with a key that is no registered integration's |
| `integration_disabled` | 403 | – | the integration is disabled or revoked |
| `instance_pending` | 403 | – | another installation id than the accepted one |
| `user_disabled` | 403 | – | the integration's user, its linked user or one of their roles is disabled |
| `forbidden` | 403 | – | a capability the chain did not leave |

**A repair** (see "Repairs"):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `repair_changed` | 409 | – | the repair as it is now differs from the preview whose plan the run names |
| `repair_duty_cycle` | 409 | `duty`, `cost`, `max` | the duty cycle, `duty` %, and the repair's, about `cost` %, would reach the queue's hold at `max` % |
| `repair_memory_slots` | 409 | `free`, `held`, `min` | the slots the repair's room radiograms hold, `held`, would leave fewer free than `min` |
| `repair_stopped` | 502, 409, … | `step`, `steps`, `reason` | the run stopped at `step` of `steps`, for `reason`, with its status |
| `repair_none_flagged` | 409 | – | no device of the Cube has a communication error |
| `repair_room_none_flagged` | 409 | `room` | no device of the room has a communication error |
| `repair_master_valid` | 409 | `room`, `device` | the room's master, `device`, is a thermostat of the room |
| `repair_master_none` | 409 | `room` | the room has no thermostat to name as its master: its master is 000000 already, or the room list still has a radiator or wall thermostat there whose C line names another room or none |
| `repair_room_disagrees` | 409 | `room`, `devices` | the Cube and its list disagree on these devices of the room |
| `repair_link_too_few` | 409 | `room` | the room has fewer than two devices to link |
| `repair_device_no_room` | 409 | `device` | the Cube has the device in no room |
| `repair_rooms_differ` | 409 | `device`, `room`, `list_room` | the Cube has the device in `room`, its list in `list_room` |
| `repair_config_same` | 409 | `device`, `room`, `thermostats` | the device has the room's temperatures and week programme already |
| `repair_config_pending` | 409 | `room` | a configuration write to a thermostat of the room is still on its way |
| `repair_device_unlisted` | 409 | `device` | the Cube's list does not list the device |
| `repair_list_no_room` | 409 | `device` | the Cube's list places the device in no room |
| `repair_placed_already` | 409 | `device`, `room` | the Cube has the device in the room its list has |
| `repair_hidden_room` | 409 | `device`, `room` | the Cube has the device in its hidden room |
| `repair_listed_already` | 409 | `device`, `room` | the Cube's list has the device in the room the Cube has |
| `room_name_needed` | 409 | `room` | a listing into a room the Cube's list does not have, without `room_name`; `room` is also at the top level |
| `repair_no_other_thermostat` | 409 | `room` | `…/repair/resend`: the room has no other thermostat to take the configuration from |
| `repair_no_valid_thermostat` | 409 | `room`, `dead` | `…/repair/resend`: the room's `dead` other thermostats have no valid state the Cube holds |
| `repair_resend_impossible` | 400 | `device`, `reason` | `…/repair/resend`: the device's configuration cannot be built, for `reason` |

**The server's door and the token check** (see "Authentication");
a token nobody holds and one that ended are one code, as their `error` is one:

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `server_open_local_only` | 403 | – | the server is open and the client is beyond its local network |
| `server_open_host_refused` | 403 | – | the server is open and the request's `Host` (behind a trusted proxy the forwarded host) is not one of its own names (see "Authentication", open) |
| `cross_origin_refused` | 403 | – | another site's page sent the write |
| `plain_http_refused` | 403 | – | the request came in plain HTTP from an address that is neither the server's own computer, a trusted proxy nor named in `MASSIMO_PLAIN_HTTP`, and is no `GET` or `HEAD`, which are redirected to `https://`; one that carries a forwarding header gets this for every method |
| `server_proof_too_many` | 429 | – | more than 30 requests for a signed answer within a minute from the address, for IPv6 from its `/64`; `Retry-After` is 60 |
| `server_proof_unvouched` | 403 | – | no signed answer for the way the request came: plain HTTP with no header of a trusted proxy, or a server without a store ("The signed answer") |
| `server_proof_origin_foreign` | 403 | – | through a trusted proxy without certificate files, and the `origin` asked is none of the server's own host names; an address by number never is |
| `server_proof_no_proxy_certificate` | 503 | – | through a trusted proxy, and there is no certificate to name: no file of `MASSIMO_PROXY_CERTS` gives a server certificate, and none did within the last seven days |
| `token_wrong` | 401 | – | the token is missing, nobody's, or ended: revoked, logged out or expired (a session that a handover took over is `session_moved`); and the bearer key of `POST …/tokens` or `POST /api/v1/login/key` revoked or ended after the request was let in |
| `address_locked_out` | 429 | – | too many failed token checks or sign-ins from the address; `Retry-After` says for how long |
| `user_locked_out` | 429 | – | too many failed sign-ins for the name; `Retry-After` says for how long |
| `user_account_disabled` | 403 | `user` | the token's or the sign-in's user is disabled |
| `user_account_expired` | 403 | `user` | the token's or the sign-in's user is past its end date |
| `role_disabled` | 403 | `role` | the token's user's role is disabled |
| `capability_required` | 403 | `capability` | the caller lacks the capability, outside a call through an integration (`forbidden`) |
| `capability_owner_only` | 403 | – | the route is the owner's alone, and the caller is no owner |
| `email_alone` | 400 | – | `email` in a `PUT` of a user beside another field than `current_password`, `code` and `proof` |
| `email_integration_user` | 403 | `user` | an e-mail address for an integration's user, which has none |
| `email_needs_password` | 403 | – | one's own e-mail address set or removed by a user without a password |
| `mail_needs_password` | 403 | – | where mail goes or in whose name changed, mail or its notices switched off, a restore's hold ended, a limit lowered, or the reset turned on or widened, by a user without a password |
| `mail_password_too_new` | 403 | `until` (an instant, RFC 3339) | a change that `mail_needs_password` refuses, by a user whose password does not count for it yet: "Mail", "The wait" |
| `email_pending_changed` | 409 | – | `drop_pending` names an address that is not the one that waits |
| `email_none_pending` | 409 | – | the confirmation mail asked again while no address waits |
| `email_verify_limit` | 429 | `hour`, `day` | the account's confirmation mails of the hour or the day are used up (`Retry-After`) |
| `mail_address_bad` | 400 | – | the test mail's recipient, or a user's e-mail address, is not one plain address |
| `mail_bad_value` | 400 | `field` | a mail setting the server does not take |
| `mail_link_gone` | 404 | – | a mailed link that is unknown, used or expired |
| `mail_link_limit` | 429 | – | too many requests of the mailed links (`Retry-After`) |
| `mail_link_sign_in` | 403 | – | a link that needs its user's own session, without it |
| `mail_needs_users` | 403 | – | a mail route on a server without users |
| `mail_off` | 409 | – | a request that mails, while the server sends no mail |
| `mail_no_public_address` | 409 | – | a link to be mailed while the server has no `https` public address |
| `mail_not_set_up` | 409 | – | a test mail while no smarthost or no sender address is stored |
| `mail_password_lost` | 409 | – | the stored password does not open: enter it again |
| `mail_password_missing` | 409 | – | a test mail while the smarthost has a user and no password is stored |
| `mail_test_budget` | 429 | – | a test mail while the server's limit of the hour or the day has no room (`Retry-After`) |
| `mail_test_day` | 429 | – | a 21st test mail within a day (`Retry-After`) |
| `mail_test_limit` | 429 | – | a sixth test mail within 10 minutes (`Retry-After`) |
| `owner_capability` | 400 | `capability` | a role other than `owner` given a capability that is the owner's alone |

**The sign-ins** (see the sign-in routes);
a wrong name and a wrong password are one code, as their `error` is one:

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `login_no_store` | 409 | – | the server has no store: it takes its API token |
| `login_no_users` | 409 | – | the server has no users yet |
| `login_password_off` | 403 | – | the password sign-in is off (`auth.password_login`) |
| `login_running` | 429 | – | a sign-in from the address is running; `Retry-After` is 1 |
| `login_wrong` | 401 | – | a wrong name or password |
| `login_not_started` | 401 | – | no sign-in by OPAQUE was started under `login`, or it took too long |
| `login_integration_key` | 403 | – | a registered integration's key asks for a session |
| `handover_refused` | 403 | – | a handover token is asked for by anything but a session of a sign-in: an API key, a session made from a key, an integration's call, or a session handed over |
| `handover_gone` | 401 | – | the handover token is no longer good: unknown, used, replaced, past its four hours, emptied by a password change, or its session ended |
| `handover_not_home` | 403 | – | a handover token is exchanged from the home network only, at one of the box's home addresses, straight to the box, with no proxy between ("A session taken to the home address") |
| `session_moved` | 401 | – | the token is the session's that an exchange of its handover token ended, taking it over at the home address; it is `token_wrong` in every other respect, same status, nothing counted against the address, and only a request that presents that token is told ("A session taken to the home address") |
| `2fa_not_started` | 401 | – | no password sign-in waits under `pending` from this address, it took too long, or its user, factor or one-time code changed since |
| `2fa_wrong` | 401 | `tries` | a wrong code or recovery code; the pending step takes `tries` more |
| `2fa_code_needed` | 403 | – | without `code`: one's own password change by `current_password`, for a user with a second factor, or switching the factor on at the provider sign-in; and, with no code entered in the last 5 minutes, turning the factor off, off at the provider sign-in, or new recovery codes |
| `2fa_code_wrong` | 403 | – | a `code` is wrong: beside `current_password`, to unlock a session, or the first one of a secret, in My profile or at a sign-in that sets a factor up |
| `2fa_codes_closed` | 403 | – | 30 wrong codes in a row: a recovery code alone is taken |
| `2fa_on_no_session` | 500 | – | a sign-in that set a factor up stored it and then made no session: the factor is on, its recovery codes were given to nobody |
| `2fa_provider_starts` | 409 | – | the password step of a one-time-code sign-in started a sign-in at a provider five times already ("A provider at the password step") |
| `2fa_choose_first` | 409 | – | a change that makes the caller need a second factor, by a session of a sign-in without a factor or a good one-time code ("A change that asks for confirmation") |
| `2fa_affects` | 409 | – | a change that makes others need a second factor, without `second_factor=confirmed`; `affected` and `others` say whom |
| `2fa_setup_code_needed` | 403 | – | a second factor set up without the one-time code that it takes |
| `2fa_setup_code_wrong` | 403 | – | a one-time code is wrong, used, replaced or expired, or there is none: one refusal for each |
| `2fa_factor_lost` | 403 | – | the user's second factor cannot be read, and is to be reset |
| `2fa_own_only` | 403 | – | a secret, its first code or new recovery codes asked for by anyone but the user |
| `2fa_exists` | 409 | – | the user has a second factor already |
| `2fa_code_not_own` | 403 | – | a one-time code asked for one's own user |
| `2fa_none` | 404 | – | the user has no second factor |
| `2fa_enrol_not_started` | 409 | – | no secret waits for a code of this token, or it took too long |
| `2fa_reset_session` | 403 | – | another user's factor reset, or taken with the password by Key only, or a one-time code made for them or for a new user, by an API key, an integration or a server without users |
| `2fa_own_session` | 403 | – | one's own factor turned off, new recovery codes asked for or a session unlocked with an API key used directly |
| `2fa_needed_for_key` | 403 | – | `POST …/tokens` or `POST …/tokens/{id}/rekey` by a token that did not pass the second factor its user has, or needs |
| `capability_needs_2fa` | 403 | `capability` | the session lacks the capability only because it has given no second factor ("Needing a second factor") |
| `2fa_full_session` | 403 | – | a route of the owner's alone, a reset of a second factor or Key only for a user who has one, or switching a capability's requirement, by a limited session |
| `password_busy` | 503 | – | the store runs as many password checks as it takes; `Retry-After` is 5 |
| `oidc_code_unknown` | 401 | – | no sign-in through a provider under the code, or it took too long |
| `oidc_user_gone` | 401 | – | the user of the sign-in through a provider was removed since |

**The first owner** (see "Users"):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `first_owner_not_local` | 403 | – | the first owner is created from an address beyond the local network |
| `first_owner_password_needed` | 400 | – | the first owner has no password |
| `first_owner_exists` | 409 | – | another request made the first owner meanwhile |
| `opaque_no_keys` | 503 | – | the store's OPAQUE keys are not readable |

**Users and their tokens** (see "Users" and "Tokens"):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `user_no_store` | 503 | – | the server has no store, so no users |
| `user_unknown` | 404 | `user` | no user of that name |
| `user_name_bad` | 400 | – | the name breaks the rule of a user's name; `error` names it |
| `user_name_not_email` | 400 | – | a new name is no e-mail address, which the setting `auth.user_names` asks |
| `user_name_no_mail_domain` | 400 | `domain` | `auth.user_names` is `email_mx` and the name's domain takes no mail: a null MX, or neither MX, A nor AAAA |
| `user_name_lookup_unanswered` | 503 | `domain` | `email_mx`: DNS did not answer within 3 s, or too many lookups were asked; with `Retry-After` |
| `user_display_name_long` | 400 | `max` | the display name is longer than `max` bytes |
| `user_integration_no_way_in` | 403 | `user` | a key, a password or an identity for an integration's user |
| `user_integration_guest` | 403 | `user` | an integration's guest, which its integration and holders of `integrations` or `users` change |
| `user_integration_own` | 403 | `user`, `integration` | the removal of an integration's own user, which the integration's removal keeps |
| `user_owner_only` | 403 | – | an owner changed by one who is no owner |
| `user_holds_settings_key` | 409 | `user` | the removal of the user that holds the settings file's `MASSIMO_API_TOKEN` |
| `integration_own_users_only` | 403 | – | a call through an integration for a user that is not its integration's |
| `role_beyond_yours` | 403 | `role`, `capability` | a user or a role with capabilities the caller's role lacks, or its scope drops for a scoped caller; `capability` is the list of those, in the capabilities' order (`["units.read"]`), given for a guest role, and for any other role only to a caller that holds `roles`, without which no role's set can be read; else left out, as where there is no such role or the role changed while the request ran |
| `role_beyond_integration` | 403 | `role` | a role beyond the maximum of the user's integration |
| `role_integration_only` | 403 | – | the role `integration` for a user that is no integration's |
| `role_owner_only` | 403 | – | the role `owner` given by one who is no owner |
| `capability_required_to_give` | 403 | `capability`, `role` | the role given needs `capability` of the caller |
| `capability_required_to_create` | 403 | `capability`, `role` | the user created with the role needs `capability` of the caller |
| `password_needed` | 403 | `user`, `way` | a change that gives access, without a password entered on the session in the last 5 minutes or a proof in `X-Massimo-Password-Proof`; `way` is `password`, `provider`, `first`, `code` or `none` (Authentication, "The password asked again") |
| `password_proof_wrong` | 403 | – | the proof of the current password is wrong, used or too old |
| `password_current_wrong` | 403 | – | `current_password` is wrong |
| `token_label_length` | 400 | `max` | the key's label is empty or longer than `max` bytes |
| `token_label_reserved` | 400 | `label` | a new key's label is `MASSIMO_API_TOKEN`, which is kept for the settings file's key |
| `token_unknown` | 404 | `user`, `token` | the user has no live token of that id |
| `token_settings_key` | 409 | – | a revoke of the settings file's `MASSIMO_API_TOKEN`, a change of its life (`PUT …/tokens/{id}`) or a new secret for it (`POST …/tokens/{id}/rekey`) |
| `user_not_found` | 404 | – | the store has no such user, where the path's name is no longer there |
| `user_exists` | 409 | – | a user of the name exists |
| `user_last_owner` | 409 | – | the change would leave no enabled owner without an end date |
| `user_integration_alone` | 403 | – | the store refuses a way in of its own for an integration's user |
| `user_expires_at_bad` | 400 | – | `expires_at` is no time in RFC 3339, nor `null` |
| `password_too_short` | 400 | `min` | the new password has fewer than `min` characters |
| `password_too_long` | 400 | `max` | the new password has more than `max` characters |
| `password_common` | 400 | – | the new password is one of the commonest (see "Users") |
| `password_has_name` | 400 | – | the new password contains the user's or the server's name, which it does not name |
| `token_not_found` | 404 | – | the store has no such token |

**Roles and capabilities** (see "Roles" and "Capabilities"):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `capability_unknown` | 400, 404 | `capability` | no capability of that name: in a role's set `400`, as the path's `404` |
| `role_name_long` | 400 | `max` | the role's name is longer than `max` bytes |
| `guest_capability` | 400 | `capability` | a role with the guest flag cannot hold the capability: only `read`, `setpoint`, `lock`, `preferences`, `notifications`, `guests`, `units.read` and `units.control` |
| `role_not_found` | 404, 400 | – | no role of the key: as the path's `404`, given to a user or as a provider's `auto_role` `400` |
| `role_exists` | 409 | – | a role of the key exists |
| `role_in_use` | 409 | – | the role still has users |
| `role_key_bad` | 400 | – | the key is not a lower-case letter, then up to 31 lower-case letters, digits, `_` and `-` |
| `role_immutable` | 403 | – | the roles `owner` and `integration` are not changed |

**Apartments** (see "Apartments"):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `apartment_unknown` | 404 | `apartment` | no apartment of that key or uid, or it is removed |
| `apartment_key_taken` | 409 | `key` | another apartment, not removed, has the key |
| `apartment_key_reserved` | 400 | `key` | the key is `events`, which is reserved; an apartment that has it already keeps it |
| `apartment_room_unknown` | 404 | `room` | `PUT …/rooms/{room_uid}` names a room that no live room has, or whose Cube is removed |
| `apartment_room_absent` | 404 | `room` | `DELETE …/rooms/{room_uid}` names a room the apartment does not hold |
| `stay_unknown` | 404 | `stay`, `user` | the user has no stay of that id in the apartment |
| `stay_overlap` | 409 | `user` | the stay overlaps another stay of the user in the apartment; from `POST /api/v1/invitations` `params` hold `apartment`, the apartment's key, beside `user` |
| `stay_past` | 409 | – | a stay that is over is changed or ended without `purge=true` |
| `apartment_zone_bad` | 400 | `zone` | `time_zone` of an apartment is no zone Go loads and no fixed offset such as `+01:00` |
| `stay_local_bad` | 400 | `field` | `starts_local` or `ends_local` (`field`) is not a local date and time as `2026-12-24T15:00`, to the minute and with no zone |
| `owner_unscoped` | 400 | – | a stay for an owner, who is never scoped; the role `owner` given by `PUT /api/v1/users/{name}` to a user that is scoped |
| `integration_user_unscoped` | 400 | – | a stay for an integration's user, which takes its linked user's scope |
| `stay_outside_yours` | 400 | – | a scoped maker gives a stay for a user it did not make (or no user has), in an apartment outside its scope, or beyond its own stay there |
| `scope_chain_too_deep` | 400 | `limit` | a scoped maker whose own chain of makers is `limit` (8) users long, or cannot be followed (a cycle, a missing maker), makes a user |
| `code_life_bad` | 400 | `min`, `max` | `life` of a one-time code is outside `min` to `max` seconds ("Invitations") |
| `invitation_role_not_guest` | 400 | `role` | an invitation names a role that carries no guest flag |
| `invitation_not_guest` | 409 | `user` | an invitation of a user whose role is no guest role |
| `user_flags_clear_only` | 400 | – | `bound_by_maker` or `scoped` is set to `true`, or either is sent to `POST /api/v1/users` |

A start that is not before its end,
an end that is not after now and a key that breaks the rule are `400` with no code of their own.

**Labels** (see "Labels"):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `label_language_bad` | 400 | `language` | `{lang}` is none of `de`, `en`, `fr`, `it`, `nl`, `pl` and `default` |
| `label_bad` | 400 | `max` | the label is empty after its trim, over `max` (64) bytes, no text, or holds a control character |
| `labels_no_store` | 503 | – | the server has no store, which labels need |

**Sign-in providers and identities** (see "Providers" and "Identities"):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `provider_unknown` | 404 | `provider` | no provider of that key, or for a sign-in or a link none enabled |
| `provider_key_needed` | 400 | – | a new provider without `key` |
| `identity_last_way_in` | 409 | – | a user's removal of the last way it signs in |
| `identity_link_own_only` | 403 | – | a link started for another user |
| `identity_confirm_own_only` | 403 | – | a pending link read, confirmed or dropped for another user |
| `identity_link_unknown` | 404 | – | no pending link under the code, or it took too long |
| `identity_taken` | 409 | – | the account is linked to another user |
| `provider_not_found` | 404 | – | the store has no such provider |
| `provider_exists` | 409 | – | a provider of the key exists |
| `provider_bad` | 400 | `reason` | the provider's settings break the store's rule, `reason` |
| `provider_auto_role_owner` | 400 | `role` | `auto_role` is `owner` |
| `provider_auto_role_admin` | 400 | `role`, `capability` | `auto_role` holds an administrative capability, `capability` |
| `provider_issuer_unreached` | 400 | `issuer`, `reason` | an enabled provider's issuer was not reached, for `reason` |
| `provider_issuer_other` | 400 | `named`, `issuer` | the issuer's document names another issuer, `named` |
| `provider_unreached` | 502 | `provider`, `reason` | a sign-in or a link: the provider was not reached, for `reason` |
| `identity_not_found` | 404 | – | the store has no such identity |
| `identity_exists` | 409 | – | the account is linked already |
| `identity_used` | 409 | – | the identity was used for a sign-in, so its subject is not changed |
| `email_bad` | 400 | – | the e-mail is not valid |

**Integrations** (see "Integrations"):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `integration_requests_off` | 403 | `setting` | the server takes no registration requests |
| `integration_requests_too_many` | 429 | – | too many registration requests from the address; `Retry-After` is 60 |
| `integration_capability_beyond` | 400 | `capability` | `max_caps` names a capability beyond the role `integration` |
| `integration_name_length` | 400 | `max` | the name is empty or longer than `max` bytes |
| `integration_unknown` | 404 | `integration` | no integration of that uuid, or a request only |
| `integration_not_found` | 404 | – | the store has no such integration, or no request under the code |
| `integration_not_pending` | 410 | – | the integration is no pending request any more |
| `integration_request_gone` | 410 | – | the request was refused or expired, or its key was collected and used |
| `integration_requests_waiting` | 429 | – | too many registration requests wait for the owner; `Retry-After` is 60 |
| `integration_link_bad` | 400 | – | an integration's user linked to a Massimo user that is no user of its own |

**Heating units** (see "Units"):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `unit_unknown` | 404 | `unit` | no unit of that id, or one the caller does not see; for a source, no unit under that source key |
| `unit_source_only` | 403 | – | the write of a unit, or the list of a source's keys, by anyone but the own key of the integration that provides it |
| `unit_body_too_large` | 413 | `max` | a body of a unit route over 64 KiB |
| `unit_limit` | 409 | `max` | a new unit of an integration that has 32 |
| `unit_unavailable` | 409 | – | a command to a unit that is not available |
| `unit_not_connected` | 409 | – | a command to a unit whose source has been not connected for longer than 15 s |
| `unit_no_control` | 422 | – | a set of a field the unit does not have or that is not writable, or a run of an action it does not have; `403` where the caller may not control it |
| `unit_value_invalid` | 400 | `key`, `reason` | a value or an action's parameter that the description does not allow; `reason` is `type`, `option`, `min`, `max`, `step`, `control` or `missing` |
| `unit_param_unknown` | 400 | – | an action's parameter that the action does not have |
| `unit_command_limit` | 409 | `max` | a command to a unit that has 8 waiting |
| `unit_refused` | – | – | a command's result: its unit's source refused it |
| `unit_timeout` | – | – | a command's result: the source did not confirm it within 60 s |
| `unit_lost` | – | – | a command's result: it did not reach the source within 60 s |
| `unit_deleted` | – | – | a command's result: its unit was removed while it waited |
| `unknown_item` | 400 | `item` | a label of a part of a unit that its description does not have, or has twice |
| `unit_item_encoding` | 400 | `item` | a label path's option item whose value is not base64url of UTF-8 |

**Settings** (see "GET and PUT /api/v1/settings"):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `setting_zone_bad` | 400 | `key`, `zone` | `server.time_zone` is no zone Go loads and no fixed offset such as `+01:00` |
| `setting_keep_open_users` | 409 | `setting` | `auth.keep_open` on a server with users |
| `setting_owner_only` | 403 | `setting` | a write of `auth.reset_settle_by_other`, a value or `null`, by anyone but a user of the role owner |
| `setting_not_integrations` | 403 | `setting` | a call through an integration that changes `auth.key_idle_days`, which gives access and asks for a password an integration cannot give |
| `setting_choice_bad` | 400 | `setting`, `choices` | a value not among the setting's `choices`, joined by commas |
| `setting_duration_range` | 400 | `setting`, `value`, `min`, `max` | a duration outside the setting's range |
| `setting_duration_range_off` | 400 | `setting`, `value`, `min`, `max` | a duration outside the setting's range, which `0` switches off |
| `setting_alert_under_warning` | 400 | `alert`, `warning` | `window_alert_after`, its duration `alert`, under `window_warn_after`, its duration `warning`, each as the request leaves it in effect |
| `setting_error_not_above_warning` | 400 | `error`, `warning` | `clock_error`, its duration `error`, not above `clock_warn`, its duration `warning`, each as the request leaves it in effect |
| `capability_required_to_set` | 403 | `capability`, `setting` | the request sets `setting`, a value or `null`, which needs `capability` of the caller besides `settings`: `audit.keep_days` needs `audit`; refused before any of its keys is written |
| `update_window_bad` | 400 | `window`, `example` | `update.auto_window` is no window `HH:MM-HH:MM`, such as `example` |
| `update_window_short` | 400 | `window`, `min` | `update.auto_window` is shorter than `min` minutes |

**Preferences, notifications and commands**
(see "Preferences", "Notifications" and "Commands and Idempotency-Key"):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `preference_no_user` | 409 | – | no user is signed in: an open server, or its one token |
| `preference_unknown` | 404, 400 | `preference` | the user has no preference of that key; a key the store refuses `400` |
| `push_link_ended` | 403 | – | `POST …/me/push` through an integration for one of its users whose link ended while the subscription was made |
| `push_subscriptions_full` | 409 | `limit` | `POST …/me/push` of a new endpoint for a user who has 16 subscriptions; a live known endpoint of the user's own still updates |
| `push_subscription_unknown` | 404 | `subscription` | the user has no subscription of that id |
| `idempotency_running` | 409 | – | the request of the same `Idempotency-Key` still runs |
| `idempotency_reused` | 422 | – | the `Idempotency-Key` was used for another request |
| `command_unknown` | 404 | `command` | no command of that id the caller may read |
| `preference_value_bad` | 400 | `preference`, `reason` | the document is not one the server reads as that preference, for `reason` |
| `preference_too_large` | 413 | `max` | the preference is larger than `max` bytes |
| `stream_tickets_too_many` | 503 | – | `POST …/events/ticket`: too many stream tickets are outstanding |
| `client_gone` | 503 | – | the request ended, its client gone or its time up, before the store answered |

**An API key's life and its new secret**
(AP KeyLife; see "Tokens"):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `key_end_passed` | 400 | `expires_at` | `POST …/tokens` or `PUT …/tokens/{id}` with an end date not in the future, `expires_at` as the server read it |
| `end_date_year_one` | 400 | `expires_at` | an `expires_at` that reads as the zero time (`0001-01-01T00:00:00Z`), which would else mean none: a key's or a user's |
| `key_end_later` | 403 | `user` | `PUT …/tokens/{id}` moving a key's end date later, or removing it, from a caller that does not manage the key's user |
| `key_keep_forbidden` | 403 | `user` | `idle_exempt` at `POST …/tokens` or `PUT …/tokens/{id}` from a caller that does not manage the key's user |
| `key_life_session` | 400 | `token` | `PUT …/tokens/{id}` of a session, whose life is its own 30 days |
| `key_life_integration_kept` | 400 | – | `idle_exempt: true` for an integration's key, always held to the idle limit |
| `new_secret_session` | 400 | `token` | `POST …/tokens/{id}/rekey` of a session |
| `new_secret_integration` | 403 | – | `POST …/tokens/{id}/rekey` of an integration's key |
| `new_secret_kept` | 403 | `key`, `user` | `POST …/tokens/{id}/rekey` of a key kept from the idle limit, from a caller that does not manage the key's user |
| `new_secret_ended` | 409 | `key` | `POST …/tokens/{id}/rekey` of a key that has ended, by its end date or unused |
| `key_from_bad` | 400 | `entry` | an `allowed_from` entry at `POST …/tokens` or `PUT …/tokens/{id}` that is neither an address nor a CIDR range without a zone |
| `key_from_wider` | 403 | `entry` | `POST …/tokens` by a key held to a list, or its session, naming an `allowed_from` entry not within that list |
| `key_switch_needs_from` | 400 | – | `manages_users: true` at `POST …/tokens` or `PUT …/tokens/{id}` for a key without `allowed_from`, or `allowed_from: []` while the switch is on |
| `clock_off` | 401 | `offset` | a request whose `X-Massimo-Key-Proof`, or a `bind_proof` at `POST …/tokens`, names a time more than 30 s from the server's, whatever its token, known or not; `offset` the difference in seconds, the `t` of the header less the server's time, signed; counted toward no lockout |
| `key_bind_bad` | 400 | – | `bind_key` at `POST …/tokens` that is no EC P-256 public key as an SPKI in base64url, or whose `bind_proof` of purpose `make` is missing or does not match it |
| `key_bind_list` | 400 | – | `bind_key` at `POST …/tokens` beside `allowed_from` or `manages_users`, whatever their value, or with the list a bearer held to addresses would give the key |
| `key_bound` | 409 | `key` | `PUT …/tokens/{id}` with `allowed_from` or `manages_users`, or `POST …/tokens/{id}/rekey`, for a key bound to its phone; `POST …/tokens` with a bound key as bearer, `key` naming it |

**What the next start refuses of the settings**
(`refused` of `GET /api/v1/restart` and `POST /api/v1/reload`),
which come with no status of their own.
`variable` names the setting refused and `value` its value, or the entry of it,
that the start does not take;
`cert_variable` and `key_variable` name the settings of a certificate and a key,
and `detail` is the check's English text.
A secret's value, the path of `MASSIMO_TLS_KEY`,
is never among the params, `detail` included:
it is named by its variable.
A refusal of the settings file itself comes without a setting:
one of its text has a code of its own,
`path` being the file and `line` the number of the line,
and one of a file that cannot be read has the code of its cause, below,
where there is one.
A refusal of another kind has no code:

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `settings_file_not_key_value` | – | `path`, `line` | line `line` of the settings file `path` is not `KEY=VALUE` |
| `settings_file_encoding` | – | `path`, `line` | the settings file `path` holds UTF-16 text, as PowerShell 5.1's `>` or `>>` writes it, at line `line`: 1 for a file that is so as a whole |
| `settings_file_line_too_long` | – | `path`, `line` | line `line` of the settings file `path` is too long to be read |
| `start_log_format_bad` | – | `variable`, `value` | `MASSIMO_LOG_FORMAT` or `MASSIMO_LOG_FILE_FORMAT` is neither `json` nor `plain` |
| `start_log_process_format_bad` | – | `variable`, `value` | `MASSIMO_LOG_PROCESS_FORMAT` is none of `json`, `plain` and `none` |
| `start_log_size_bad` | – | `variable`, `value` | `MASSIMO_LOG_ROTATE_SIZE` or `MASSIMO_LOG_KEEP_MIN` is no size |
| `start_log_keep_bad` | – | `variable`, `value` | `MASSIMO_LOG_KEEP` is no number of files |
| `start_log_level_bad` | – | `variable`, `value` | `MASSIMO_LOG_LEVEL` is none of `debug`, `info`, `warn` and `error` |
| `start_hsts_bad` | – | `variable`, `value` | `MASSIMO_HSTS` is no number of days, 0 or more |
| `start_trusted_proxy_bad` | – | `variable`, `value` | `value`, an entry of `MASSIMO_TRUSTED_PROXIES`, is neither an address nor a CIDR |
| `start_plain_http_bad` | – | `variable`, `value` | `value`, an entry of `MASSIMO_PLAIN_HTTP`, is neither an address, a CIDR nor `all` |
| `start_restart_bad` | – | `variable`, `value` | `MASSIMO_RESTART` is none of `auto`, `exit` and `off` |
| `start_sighup_bad` | – | `variable`, `value` | `MASSIMO_SIGHUP` is none of `auto`, `reload` and `stop` |
| `start_switch_bad` | – | `variable`, `value` | the switch `MASSIMO_REBOOT`, `MASSIMO_ANNOUNCE`, `MASSIMO_KEY_IN_BACKUPS` or `MASSIMO_COMMON_PASSWORDS` is neither on nor off |
| `start_cube_hidden_bad` | – | `variable`, `value` | `value`, an entry of `MASSIMO_CUBE_IGNORE` or of a Cube's own, is no radio address of six hex digits |
| `start_lan_address_bad` | – | `variable`, `value` | `value`, an entry of `MASSIMO_LAN_ADDRESSES` or `MASSIMO_PROXY_LAN_ADDRESS`, is no usable host name or IP address: malformed, the loopback, the unspecified address, an IPv6 link-local address or `localhost` ("GET /api/v1/app-link") |
| `start_tls_mode_bad` | – | `variable`, `value` | `MASSIMO_TLS` is none of `off`, `files`, `self-signed` and `acme` |
| `start_needs_acme` | – | `variable`, `value` | `MASSIMO_TLS_HTTP` or `MASSIMO_ACME_DNS_HOOK` is set without TLS by ACME |
| `start_tls_http_with_dns_hook` | – | `variable`, `value` | `MASSIMO_TLS_HTTP`, the port of the HTTP-01 challenge, is set beside `MASSIMO_ACME_DNS_HOOK` |
| `start_tls_files_missing` | – | – | TLS from files without both `MASSIMO_TLS_CERT` and `MASSIMO_TLS_KEY` |
| `start_tls_names_missing` | – | – | TLS by ACME without `MASSIMO_TLS_NAMES` |
| `start_tls_name_address` | – | `variable`, `value` | `value`, a name of `MASSIMO_TLS_NAMES`, is an IP address, which gets no certificate |
| `start_tls_name_wildcard` | – | `variable`, `value` | `value`, a wildcard name, without `MASSIMO_ACME_DNS_HOOK`, whose DNS-01 challenge it needs |
| `start_tls_name_not_public` | – | `variable`, `value` | `value`, a name of `MASSIMO_TLS_NAMES`, is no public DNS name |
| `start_dns_hook_not_executable` | – | `variable`, `value` | `value`, the file of `MASSIMO_ACME_DNS_HOOK`, is not executable (not checked on Windows) |
| `start_file_unusable` | – | `variable`, `reason` | the file of `MASSIMO_TLS_CERT`, `MASSIMO_TLS_KEY` or `MASSIMO_ACME_DNS_HOOK` cannot be used; `reason` is its cause, with its code and params |
| `start_tls_key_mismatch` | – | `cert_variable`, `key_variable`, `detail` | TLS from files whose private key does not belong to the certificate |
| `start_tls_pair_unusable` | – | `cert_variable`, `key_variable`, `detail` | TLS from files whose certificate and key do not load otherwise: no PEM, the two files switched, one that does not parse, or one that cannot be read for no cause known |

**A revoke by code** (`POST /api/v1/tokens/revoke`):

| Code | Status | Params | Refused because |
|------|--------|--------|-----------------|
| `revoke_code_malformed` | 400 | – | the body is not `{"code": …}` with 64 lower-case hex digits |

**The causes of an error from outside the server** (see "Errors"),
which come with no status of their own;
each has `detail`, the error's English text:

| Code | Status | Params | The cause |
|------|--------|--------|-----------|
| `dns_unresolved` | – | `host`, `detail` | the name `host` could not be resolved |
| `connection_refused` | – | `address`, `detail` | `address` refused the connection |
| `host_unreachable` | – | `address`, `detail` | the host or the network of `address` cannot be reached |
| `timed_out` | – | `detail` | no answer came in time |
| `tls_untrusted` | – | `detail` | the certificate's authority is not trusted |
| `tls_name_mismatch` | – | `host`, `detail` | the certificate is not for the name `host` |
| `tls_expired` | – | `detail` | the certificate's validity has ended |
| `tls_not_yet_valid` | – | `detail` | the certificate's validity has not begun |
| `http_status` | – | `status`, `detail` | an HTTP answer of a status the server's client does not take, `status`, among them a 401 or 403 to a request without credentials and a 403 of GitHub's rate limit |
| `sign_in_refused` | – | `detail` | an HTTP answer of status 401 or 403 to a request that carried credentials, a rate limit's aside |
| `address_in_use` | – | `address`, `detail` | something listens at `address` already |
| `address_not_permitted` | – | `address`, `detail` | the system does not permit the server to use `address`, as a privileged port |
| `address_blocked` | – | `address`, `detail` | Windows does not let the server listen at `address`: another program holds it, or Windows has reserved the port |
| `address_not_available` | – | `address`, `detail` | the system cannot assign `address`, as one a Cube proxy listens at that the host does not carry |
| `permission_denied` | – | `path`, `detail` | the system does not permit the server to access the file or directory `path` |
| `file_missing` | – | `path`, `detail` | the file or directory `path` does not exist |
| `no_space` | – | `detail` | no space is left on the disk |
| `address_port_missing` | – | `address`, `detail` | `address` names no port |
| `address_too_many_colons` | – | `address`, `detail` | `address` has more colons than a host and a port take, as an IPv6 address without brackets |

## Routes

### GET /healthz

`{"ok": true, "version": "massimo v0.1.0 …", "started_at": "2026-11-05T18:20:00+01:00"}`

`started_at` is when the server process started;
a new time with the same version means the server was restarted.

`features` is what this server can do, by name and version `"MAJOR.MINOR"`:
`{"event_ids": "1.0", "vwt": "1.0", …}`.
A minor rises when a feature gains something compatible (a field, a route),
so a client written for 1.0 works with 1.3,
and one that needs 1.2 asks for a minor of at least 2;
under `/api/v1` the major stays 1.
A name never changes meaning: a feature that goes is taken out of the map.
A server without the field, older than these names, has none of them.
The map is the running server's, not its build's:
without a store (`server run -addr`) the features that need one are left out.

| Name | What it says the server has | Needs the store | First in |
|------|-----------------------------|-----------------|----------|
| `event_ids` | the stream's ids, resuming by `Last-Event-ID` or `last_event_id`, `resync` | no | 0.13.0-alpha.1 |
| `idempotency` | `Idempotency-Key` on writes | yes | 0.8.0-alpha.1 |
| `commands` | `GET /api/v1/commands/{id}`, and command ids in answers | yes | 0.8.0-alpha.1 |
| `vwt` | virtual wall thermostats, `devices=`, `room_uid`, `temp_method` | no | the release after 0.15.0-alpha.1 |
| `program_etag` | the programme's tag, `If-Match`, `412`, `pending`, the config event's `changed` and `etag`, `GET …/devices/{rf}/program` | no | the release after 0.15.0-alpha.1 |
| `boost` | `{"mode": "boost"}` on the setpoint routes | no | the release after 0.15.0-alpha.1 |
| `proxy_virtual` | the Cube option `proxy_virtual` | yes | the release after 0.15.0-alpha.1 |
| `integration` | registered integrations (`/api/v1/integrations`) acting for their users (`X-MassimoHA-On-Behalf-Of`), `integration` and `acts_for` in `/api/v1/me` | yes | the release after 0.15.0-alpha.1 |
| `log_after` | `after=<id>` on the log's routes, the forward cursor; an `id` on every line of the log kept in memory; `409` for a cursor beyond the newest line | no | the release after 0.16.0-alpha.1 |
| `log_setpoints` | `setpoints=` and `room=` on the log's routes; an older server ignores both and answers every line | no | the release after 0.20.0-alpha.1 |
| `key_proof` | keys bound to their phone: `bind_key` at `POST …/tokens`, the header `X-Massimo-Key-Proof`, `401` `clock_off` ("A key bound to its phone") | yes | the release after 0.18.0-alpha.2 |
| `proxy_switch` | the setting `proxy.enabled`, and a Cube's `proxy_enabled`, `proxy_stopped` and `proxy_fixed_by` | yes | the first release of 0.22 |
| `units` | the heating units an integration provides: `/api/v1/units` ("Units") | yes | the first release of 0.23 |

What a key may do is not here but in `GET /api/v1/me`.
`maintenance` is `true` while the maintenance mode is on ("Maintenance mode"),
and absent otherwise.
`maintenance_key` is `false` beside it
where the mode of a server an app carries on a phone has no maintenance key,
so that no key ends it (the app's App settings do),
and absent otherwise.
`node_id` is the box's identifier from its store (`node.id`,
a UUID made at the first start, see docs/store.md);
it stays the same across restarts and updates.
`password_reveal` is the setting `auth.password_reveal` (below),
`true` without a store: whether the web UI's password fields offer their eye;
the page reads it here, before anyone signs in,
so that the sign-in card shows the eye or not from its first drawing.
`cubes_loaded` is the value in effect of the setting `page.cubes_loaded`
(below), `all` or `one`, `auto` without a store or a choice resolved:
the page reads it at its start and at each poll;
where the field is missing, as on an older server, the page loads all.
`common_passwords` is whether a new password that is one of the commonest
is to be refused (see "Users"):
`false` where `server run -common-passwords=off` or `MASSIMO_COMMON_PASSWORDS=off`
turned that list off;
the web UI's check follows it.
`app_contract` is `{"min": n}`, the lowest contract version of the Massimo app
(`massimo.version`, docs/app.md) at which this server's page works as it is
meant to, from the one constant `AppContractMin` of `internal/server`
(the hidden `server run -app-contract-min`, or `MASSIMO_APP_CONTRACT_MIN`, sets
another for a test server).
The app's list and the server's page in the app compare it with their number
and say "Update the app" below it.
The answer is not signed, so the field only shows a message:
nothing is allowed, loosened or hidden by it, and no step of a client asks it.
`tls`, over TLS, describes the certificate the connection showed,
and is absent over plain HTTP
and to a request that came through a reverse proxy
(as `GET /ca.crt` says it, "The CA certificate"):
there the browser sees the proxy's certificate,
so that the web page says nothing of the box's own,
neither under its header nor on its sign-in card:
`{"source": "files", "names": ["massimo.example.net"], "not_after": "2027-02-01T00:00:00Z", "fingerprint": "SHA256:…", "self_signed": false}`;
`source` is `files` (the owner's files, re-read when they change),
`self-signed` (the server's own certificate)
or `acme` (Let's Encrypt),
the fingerprint is the SHA-256 of the certificate as browsers show it,
and `warning` is set while something needs the owner:
a certificate within two weeks of its end,
or an order from Let's Encrypt that has not succeeded yet.

With `self-signed` the box's own CA signs the certificate,
so `self_signed` is `false` and `ca_fingerprint` is set:
`SHA256:` and unpadded base64 of the SHA-256 of the CA's public key
(SubjectPublicKeyInfo), which an app pins
and which stays when the CA certificate is made again
([HTTPS,
"The box's certificate and its CA"](admin/https.md#the-boxs-certificate-and-its-ca)).
`self_signed` is `true` for a certificate that signs itself,
such as an owner's own in `files` mode.

### The CA certificate: GET /ca.crt

Without a sign-in.
The certificate of the box's own certificate authority, in PEM,
the bytes `massimo tls ca` writes,
as `application/x-x509-ca-cert`, without `Content-Disposition`
(with one iOS did not install it) and with `Cache-Control: no-store`.
It is the certificate of the data directory at the time of the request,
so one narrowed by `massimo tls ca -renew` beside a running server
is served from then on.

`404` on a server that has no CA of its own (without TLS, or without a key file),
and to a request that came through a reverse proxy:
from a trusted proxy's address, or with a header a proxy adds
(`X-Forwarded-For`, `X-Real-IP`, `Forwarded`, `X-Forwarded-Proto`,
`X-Forwarded-Host`).
Such a browser sees the proxy's certificate and has no use for the CA,
and the CA certificate names the box.
A proxy that adds none of these headers and is not named as trusted
is not told from a browser.

`GET /api/v1/system` says what the CA is (`ca`), for a signed-in user.
[docs/ca.md](ca.md) says where it is to be installed, and what that costs.

### Key statements: GET /api/v1/key-statements

Without a sign-in, and nothing of the asker's is read.
`{"statements": [{"text": "…", "signature": "…", "certificate": "…"}]}`,
empty where there is none;
a statement of the kind `ca` has `key` in the place of `certificate`.

A server that served a self-signed certificate before it had a CA of its own
signs one statement at its first start with the CA,
with that certificate's key, and then deletes the key.
`text` is six lines joined by newlines, the last without one:

    massimo key statement v1
    certificate
    <node id>
    <the certificate's SHA-256, "SHA256:" and colon-separated upper-case hex>
    <the CA's public key, SubjectPublicKeyInfo, base64>
    <the day, YYYY-MM-DD>

`signature` is the ECDSA signature of the SHA-256 of `text`,
ASN.1 DER in base64,
and `certificate` the certificate whose key signed it, DER in base64.

An app that pins that certificate follows the statement only
while it has no CA pinned for the server,
where the node id is the saved server's,
the certificate's SHA-256 is its pin and the certificate's key verifies the
signature,
and the certificate of the connection the statement came over
verifies under the CA it names.
From then on the old fingerprint counts for nothing.
The day is for the reader; nothing is decided by it.

A statement of the kind `ca` names a new key of the box's CA,
in place of one that is no longer to be trusted:
`massimo store new-key` signs one (docs/store.md, "A new key").
`text` has six lines as above:

    massimo key statement v1
    ca
    <node id>
    <the SHA-256 of the CA key before, "SHA256:" and unpadded base64>
    <the new CA's public key, SubjectPublicKeyInfo, base64>
    <the day, YYYY-MM-DD>

The fourth line is over the key's SubjectPublicKeyInfo
and is written as `massimo tls show` prints it on its line "box CA key",
not as a certificate's fingerprint.
`signature` is made as above with the CA key before.
`key` is that key before, SubjectPublicKeyInfo in base64,
by which a restore checks the statement;
the app reads neither `key` nor `certificate`:
it verifies with the key it pins.
An app follows it where the node id is the saved server's,
the fourth line names the CA key it pins and that key verifies the signature;
through at most eight such statements, one after the other,
and only where the certificate of the connection they came over verifies under
the last CA named.

A server's backups hold the statements, which are public,
and a restore puts those of the box's node whose signature verifies
(under the certificate or the `key` it carries)
on a box that has none,
so that a box set up on a new disk with its kept key still leads apps over.
A backup made before the CA holds the old certificate's key,
with which its holder can sign such a statement
for an app that has not moved yet (docs/store.md,
"The box's certificate authority").

The list is oldest first:
a box rolled back to a build before the CA makes a new self-signed pair,
and the next start with the CA adds a statement for it.

### The signed answer: POST /api/v1/server-proof

Without a sign-in.
An app that pins the box's CA asks it at an address whose certificate that CA
did not sign, a public or a proxied one,
before it sends anything it holds there.
An app that has pinned nothing of a saved server asks it too,
at an `https://` address of the server's whose certificate
the system's authorities verified, to learn the CA's key ("Learning the CA's key",
below).

```json
{"purpose": "address", "nonce": "…", "origin": "https://massimo.example.net"}
```

- `purpose` is `address`, the one purpose there is:
  whether the server at this address is the node the app knows.
- `nonce` is 32 bytes of the app's, new for every request,
  in base64 with padding.
- `origin` is the origin the app used, as a browser writes it:
  `https://`, the host name in lower case and ASCII,
  without a dot at its end,
  and the port only where it is not 443; no path and no trailing slash.
  It is read only where the answer names it (below).

The answer:

```json
{"text": "…", "signature": "…", "certificate": "…", "ca_key": "…"}
```

`text` is six lines joined by newlines, the last without one:

    massimo server proof v1
    <purpose, as asked>
    <nonce, as asked>
    <node id>
    <kind: cert or origin>
    <value>

`signature` is the ECDSA signature (P-256) of the SHA-256 of `text`,
ASN.1 DER in base64,
made with a key for these answers alone,
which the server makes in memory at each start and never writes to disk.
`certificate` is that key's certificate, DER in base64,
which the box's CA signed.
Neither the CA's key nor the key of a server certificate signs an answer.
`ca_key` is the public key of that CA,
its SubjectPublicKeyInfo, DER in base64.
The CA certificate is never sent:
its name limit names the box's hosts.
`ca_key` is not part of `text` and not signed.

The signing certificate is marked as signing-only by its subject common name,
exactly `massimo server proof`,
a name with spaces, which no server certificate of the box has.
It holds no DNS name, no address and no other subject alternative name,
so that a stranger who asks reads no name or address of the box from it.
Its key usage is digital signature alone,
and its extended key usage document signing alone (RFC 9336),
never server authentication.
It is valid for 825 days, as a server certificate is,
never past the CA certificate's end,
from a midnight UTC one to two days before it is made,
so that its start does not tell when the box started.
The server makes another one, with a new key,
where fewer than 30 days remain
and where its clock stands before the certificate's start,
which it looks at once an hour,
and at a request where its clock stands outside the certificate's dates.
In a TLS handshake the app refuses a server certificate of this common name:
the pinned CA key signed this one too.

What `kind` and `value` say is what the server can vouch for:

| The request reached the server | `kind` | `value` |
|---|---|---|
| over its own TLS, not through a trusted proxy | `cert` | the SHA-256 of the certificate the connection showed, the box's or the public one |
| through a trusted proxy whose certificate files are given (`MASSIMO_PROXY_CERTS`) | `cert` | the SHA-256 of each file's certificate, and of the one it held before a change of the last seven days, joined by `,` |
| through a trusted proxy without them | `origin` | the `origin` asked, only where it is one of the server's own |
| otherwise | – | refused |

A SHA-256 is written as browsers show it:
`SHA256:` and colon-separated upper-case hex.

A request is a proxy's where it comes from an address of
`MASSIMO_TRUSTED_PROXIES` with a header a proxy sets
(`X-Forwarded-For`, `X-Real-IP`, `Forwarded`, `X-Forwarded-Proto`,
`X-Forwarded-Host` or `X-Forwarded-Port`, among others),
whatever the last hop to the server was.
Plain HTTP without such a header, from the server's own computer among them,
is refused.

Name the proxy's own address in `MASSIMO_TRUSTED_PROXIES`, not a range
around it: a neighbour inside the range that sends such a header is taken for
a proxy, and can get an answer that names an origin
where one that names a certificate was due.
The proxy should send `X-Forwarded-For`:
without it all its clients are one address, with one bound.

Of each file of `MASSIMO_PROXY_CERTS` the first certificate counts.
A file that begins with a certificate authority's that is not self-signed,
a chain's, is refused and said in the log.
A file that is gone, or gives no certificate, is a change like a renewal:
what it held is named for seven days more.
A certificate the proxy shows that is in none of the files is logged
at the server's check of the proxy's certificate, not at a request:
the check starts when System Info is opened through the proxy
and repeats at most once a day.

The server's own origins are that of `MASSIMO_PUBLIC_URL`, where it is
`https://`, and `https://<name>` on port 443 for each host name of its
public certificate (`-tls files`, `-tls acme`); a wildcard names none.
An address by number is never one of them:
behind a proxy, a box whose public URL is an address
gives the proxy's certificate files in `MASSIMO_PROXY_CERTS`,
and over its own TLS it needs neither.
Nothing a `Host` or a forwarding header says is signed.

The app takes the answer only where all of it holds
(for an app that pins a CA key, `ca_key` is not read):

1. the CA key it pins signed `certificate`, which is within its dates;
2. the subject common name of `certificate` is exactly
   `massimo server proof`:
   a server certificate of the box, which the CA signed too,
   is refused here;
3. that certificate's key verifies `signature` over `text`;
4. the label, `purpose` and `nonce` are the ones it sent,
   and the node id is the saved server's;
5. for `cert`, one of the values is the SHA-256 of the certificate its own
   connection saw;
   for `origin`, the value is the origin it used,
   over a certificate the system's authorities verified.

An app that finds no match sends nothing it holds, and asks again later:
a proxy changes its certificate at a renewal,
not at one moment with its files.

Refusals: `400` for a body that is not as above;
`403` `server_proof_unvouched` or `server_proof_origin_foreign`;
`503` `server_proof_no_proxy_certificate`,
where no file gives a server certificate
and none did within the last seven days;
and `429` `server_proof_too_many`, with `Retry-After`,
after 30 requests within a minute of one IPv4 address
or one IPv6 `/64`.
A server without a store (`server run -addr`) signs no answer.
Test vectors are in
[`internal/server/testdata/server_proof_vector.json`](../internal/server/testdata/server_proof_vector.json).

#### Learning the CA's key

An app that has pinned nothing of a saved server,
neither a CA key nor a certificate's fingerprint,
takes `ca_key` for the server's CA key (AP ServerTrust, D37-A), only where

- the address is an `https://` one saved as the server's,
  never one a redirect led to that is not saved;
- it names its host by a name, not by a number;
- the system's authorities, never one a user added,
  verified the certificate of the connection the answer came over,
  for both kinds;
- all the rules above hold with `ca_key` as the CA key;
- the app's record of the server still has that node and address,
  and still nothing pinned, when the answer comes.

It asks before it sends anything it holds to that address,
once for an address while it runs;
a network failure, a `429` or a `5xx` counts for no asking,
and an answer that takes too long as a whole is given up.
Where it gets no such answer, from a server before this one,
a refusal or a signature that does not verify,
nothing changes and nothing is said.

A key taken so is kept apart from a pinned one
and only narrows what the app accepts.
An address takes what the app holds
where the system's authorities vouch for its certificate
and a signed answer under this key proves it;
a plain `http://` address takes nothing.
The key makes no certificate the server's by itself:
one the system does not vouch for, the box's own at the LAN address for one,
gets no trust question for a server that has this key,
and passes by nothing else:
the app says that the certificate is not proven to be the server's
and does not go on there;
the public address is the way in,
or the user removes the server and adds it again at the LAN address.

The first proof is trust on first use:
whoever can show a publicly trusted certificate for the address
at the first asking can give a key of their own.
A wrong key taken then makes the real server's public address fail,
until the server is removed and added again.

### POST /api/v1/login, POST /api/v1/logout, DELETE /api/v1/me/token, GET /api/v1/me, DELETE /api/v1/me/password-mark

**`POST /api/v1/login` takes a password only for a user
of `auth_version` 1.**
A user whose password is of version 2 signs in by OPAQUE
(`login/start` and `login/finish`, below) alone:
this route answers them `401` `login_wrong`,
deliberately the same as for a wrong password,
and counts it as a failed sign-in, towards the lockout.
Of version 2 is every password set by `massimo user add` or
`massimo user passwd` on the box, and every one set from the web UI's pages,
which register it by OPAQUE in the browser.
A sign-in with a password on those pages also moves a user of version 1
to version 2, so that a password that worked here can stop working.
Of version 1 is a plain `password` sent to `POST /api/v1/users`,
`PUT /api/v1/users/{name}` or the password step of `POST /api/v1/login/second`.
**A script uses an API key**, not a password, as the bearer header:
`massimo user token <name> -label <label>` on the box,
or `POST /api/v1/users/{name}/tokens`.

For a user of version 1,
`POST /api/v1/login` with `{"user": "anna", "password": "…"}`,
and an optional `label` that names the session under the user's tokens
("Firefox on the laptop"; the browser's `User-Agent` when absent;
a label over 64 bytes is cut at a space and ends in `…`,
the ellipsis counted and no character split,
a first word that long cut between characters; AP MobileApp v1.7, D190-B),
answers a session:

```json
{
  "token": "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
  "expires_at": "2026-12-06T10:42:00Z",
  "user": {"name": "anna", "display_name": "Anna", "role": "operator", "disabled": false, "has_password": true,
           "auth_version": 1, "second_factor": false, "second_factor_required": false, "provider_2fa": false,
           "created_at": "…", "updated_at": "…", "last_login_at": "…"},
  "role": {"key": "operator", "name": "Operator", "disabled": false, "second_factor": false},
  "capabilities": ["backup", "configure", "discover", "lock", "read", "setpoint", "units.control", "units.read"]
}
```

The token is shown once; the client sends it as the bearer header.
Where failed sign-ins on the name are open,
the answer has `failed_sign_ins` too, as `GET /api/v1/me` lists them (below),
and `factor_resets` where a reset of the user's second factor is open;
so has the answer of a sign-in by OPAQUE, through a provider or by a key.
A session lasts 30 days from its last use;
its end and its last use are written at most once an hour.
Case does not matter in the name.
A wrong name or password is `401` and counts against the address and the name
(ten in a minute lock either for five minutes, `429`);
an address signs in once at a time,
so a login while another from the same address is being checked
is `429` with `Retry-After: 1`, and counts as no failure;
a disabled user or a guest past its end date is `403`,
and so is every password sign-in while `auth.password_login` is off
(`GET and PUT /api/v1/settings`);
a user whose role is disabled logs in and is then refused every route.
The server hashes at most one password a core at once, four at the most,
with eight more waiting, in the order they came;
after as many hashes as slots it holds the next caller back
until the running ones have ended,
and then for a collection that frees their memory,
about 50 ms on a Raspberry Pi 1,
and those held count among the waiting;
a login beyond them is `503` with `Retry-After`, and so is a user add or a
password change (`docs/store.md` section 6, "The lockout"),
and one whose client went away while it waited for its turn.
A check whose read of the user waited longer than half a second for the store
is `503` with `Retry-After` too, counts as no failed sign-in,
and is logged (`docs/store.md` section 6, "The lockout").
Any other request of the users' routes whose client went away before the store answered,
a token's revoke the client gave up on among them,
is audited as `failed` with "the client went away before the answer",
a `503` no client reads, and never as a password check that waited.
`409` on a server without users, where the first owner is created with
`POST /api/v1/users` or `massimo user add`,
and on one without a store (`server run -addr`), which takes the API token.
`login` names a sign-in by OPAQUE for the name, started from the same address,
that the client could not finish (below):
the password sign-in takes it over, so the attempt, counted at its start,
counts once, and the address it holds is this request's;
for another name or address it is `400`.
For a user still of `auth_version` 1, the answer then adds `upgrade`,
a proof good once for five minutes, while the password stays the same,
with which the client sets the user's own record (`PUT /api/v1/users/{name}`
with `record`, `ksf` and `proof`) without the password.
A record set with this proof leaves `password_changed_at` as it was.
With `"purpose": "proof"`, with or without `login`,
it answers `{"proof": "…", "expires_at": "…"}` in place of a session and makes none:
a proof of the password, good once for five minutes,
for the header `X-Massimo-Password-Proof` of a change that asks for it (Authentication,
"The password asked again"; AP KeyLife v1.3, D31-A),
its failures counted and cleared as a sign-in's; any other `purpose` is `400`.
For a user with a second factor both the sign-in and the proof are answered by
the pending step instead ("The second step", below),
and the right password counts once toward the lockout, as a wrong one does,
until the code clears it.
A sign-in by a user who needs a factor and has none is answered by the
step that sets one up (there too); the proof is not.

`POST /api/v1/logout` revokes the session that makes the call, `{"ok": true}`.
An API key answers `400`; a key is revoked under the user's tokens,
or by itself (below).

`DELETE /api/v1/me/token` revokes the token that makes the call,
whatever it is: a session, or an API key and the sessions made from it,
with the keys it made and theirs ("Tokens", below),
`{"ok": true, "id": 4, "heirs": [7]}` with the token's id and the heirs' ids,
`[]` for none (AP MobileApp, D80-B; AP KeyLife, D5-A).
It is one call for any token, without the user's name or the token's id:
the apps revoke a kept key with the key alone so,
and an integration may revoke its own key.
It is audited as `token.revoke`, as a revoke under the user's tokens is.
A caller without a token of a user,
on an open server or with the one token of a server without users, is `400`,
and so is an integration's call on a user's behalf (`X-MassimoHA-On-Behalf-Of`),
which would revoke the integration's key in that user's name:
the integration revokes its key without the header.
The settings file's token, `MASSIMO_API_TOKEN`, is `409`:
the next start would not add the owner's key back, its hash being taken,
so it is changed or removed in the settings file;
a revoke under the user's tokens is `409` too (below).

`POST /api/v1/tokens/revoke` with `{"code": "…"}`, and no token,
ends a token by its revoke code, for a client that forgot the token without
its server answering, as the apps do at a sign-out, a turned-off login or a
removed server (`docs/app.md`; AP MobileApp, D112-A).
The code is the hex of SHA-256 of `massimo revoke v1` followed by the token
as the server gave it, 64 lower-case hex digits:
only a client that once held the token can work it out,
and the store keeps the code's own SHA-256 (`tokens.revoke_hash`,
`docs/store.md` section 5), from which no code can be had back,
so that neither the store nor a backup of it can revoke a token.
The code lets nothing in: no request is authenticated by it.
The server keeps it for every token it makes,
and for a token made before the update from its first use after it;
a token not used since its update has none, and its code matches nothing.
The live token of the code is revoked, an API key's sessions with it,
and its heirs, the keys it made and theirs, with their sessions (AP KeyLife,
D5-A; "Tokens", below), as by `DELETE /api/v1/me/token`;
the settings file's token is left live, as no revoke ends it:
its own code ends it no more than a revoke does,
and the code of a key that made it passes over it and the keys it made.
A token past its end, an API key past its end date (`expires_at`) among them,
and an API key ended unused (`auth.key_idle_days`) are not revoked,
and their codes revoke them all the same, their heirs with them (AP KeyLife,
D6-A).
The answer is `204` whether the code matched or not (a live token,
one that ended, the settings file's, none),
so that it tells nobody which codes are live.
A body that is not that object, or a code that is not 64 lower-case hex digits,
is `400` with `revoke_code_malformed`;
a client drops such a code rather than post it again.
While the address is locked out it is `429` with `Retry-After`,
but a code never counts toward the lockout, matched or not:
one that matches nothing is a code taken already,
a token that ended by itself, or one the server has not seen since its update.
A match is audited as `token.revoke_code`,
the token its target and its user its subject,
with a line under Configuration and the log's Info line "token revoked" `by=code`,
both naming the heirs it took (`heirs`, by id) where it took any,
as a revoke's do; a code that matches nothing, the settings file's,
a malformed body and a locked-out address write no row of their own:
they are counted per address and minute as refused requests are,
in rows of their own apart from the address's other refused requests,
with no line.
No row and no line carries the code.
A server without a store has no token to revoke and answers `204` at once.

`GET /api/v1/me` says who the caller is:

```json
{
  "mode": "users",
  "user": {"name": "anna", "role": "operator", …},
  "role": {"key": "operator", "name": "Operator", "disabled": false},
  "capabilities": ["backup", "configure", "discover", "lock", "read", "setpoint", "units.control", "units.read"],
  "token": {"id": 3, "kind": "session", "label": "Firefox on the laptop", "created_at": "…", "expires_at": "…", "last_used_at": "…", "last_used_from": "192.168.1.20"}
}
```

`mode` is how the server authenticates (Authentication above).
With users, `user`, `role`, `capabilities` (the effective set:
the role's minus the disabled capabilities, every one for `owner`,
none for a disabled role, and what those include, `restart` beside
`update` or `reboot` ("Authentication"), less what a limited session lacks
("Needing a second factor")) and `token`, the one presented,
as this request leaves it: its use written, so that a key's `idle_ends_at`
counts from it (Tokens);
outside users mode `user` and `role` are null and `capabilities` is every one.
`setup` is true on an open server for a caller on the local network,
the one that may create the first owner,
an integration's users beside it or not.
`kept_open` is true on an open server while the setting `auth.keep_open` is on,
and absent otherwise: the web UI then does not ask for the first owner.
`label_languages` lists the languages the page offers a label in, the setting
`labels.languages`, in the fixed order; absent for none, and for a caller that holds
none of `rename`, `apartments` and `roles`
(the page draws its name fields for those alone).
`new_box` is true where `setup` is and the store holds no configured Cube,
room or integration, and absent otherwise:
the server may start from a backup instead ("A new box from a backup").
`auth_version` 1 says the server hashes the password;
2, that the user signs in by OPAQUE (below) and the server never sees it.
`password_until` is when the caller's session stops being taken as having just
entered a password (5 minutes after the last ask it let through, 30 minutes
after the password at the latest), absent for none, for a key
and once the password is another;
`code_until` the same for a code of the second factor
("The second factor", "Turning it off");
`withheld` lists the capabilities the caller's second factor would add,
absent where there are none ("Needing a second factor");
`first_password` is true while the server has never had a password or an account
at a provider, and absent otherwise (Authentication,
"The password asked again");
`setup_without_code` is true for a user who may set a second factor up without
a one-time code, and absent otherwise ("The second factor").
`maintenance_switch` is true for an owner's own session that may switch the
maintenance mode on (`POST /api/v1/maintenance/on`), and absent otherwise.

#### `me` and a scope

AP Apartments v1.4, Block 9, part 9d (D45-A, D51).
For a user of the store `GET /api/v1/me` also says:

```json
{
  "scope": {"apartments": [{"uid": "…", "key": "chalet", "name": "Chalet", "time_zone": "Europe/Zurich",
                            "rooms": ["…room uid…"]}]},
  "scope_until": "2026-12-24T14:00:00Z",
  "has_stays": true,
  "time_zone": "Europe/Zurich"
}
```

- `scope` is `null` for a user that is not scoped ("A scoped user"),
  never an empty list;
  for a scoped one it holds `apartments`, the apartments of its scope by key,
  the empty list where no stay holds now (and a maker's scope holds no room).
  An apartment is listed where the apartment's own routes answer for it,
  with only the rooms they would list ("The apartment's view"):
  a room that is lost, hidden, or of a Cube the server does not read is not named,
  and no serial, Cube or room number is.
  `name` is the apartment's name in the caller's language;
  `time_zone` the zone its stays' dates are read in
  (the apartment's own, else the server's).
  A call through an integration shows the call's scope,
  the intersection of those it carries ("A scoped user").
- `scope_until` is the next instant its scope may change by the clock,
  the start or end of one of its stays (or its maker's) after now,
  `null` for none and for a user that is not scoped.
  It gives an instant only, and no apartment:
  a maker's stay edge can fall there without changing the user's scope.
  A write to a stay or a zone changes it with no notice:
  a client asks again where its timer ends.
- `has_stays` is true where the user holds a stay of any date,
  in an apartment that was removed too, and false otherwise;
  it is always false through an integration,
  whose call lists no stays (`GET /api/v1/me/stays`, below).
- `time_zone` is the server's zone, the setting `server.time_zone`,
  else the system's.
  A stay's dates are local times of **its apartment's** zone,
  which `scope.apartments` and `GET /api/v1/me/stays` name; this is the
  server's, for what is not a stay's.

A holder of `guests` also has `guest_roles`, the guest roles it may give a
user, each with its `key` and its `name` in the caller's language
(AP Apartments v1.6, Block 13):

```json
{"guest_roles": [{"key": "guest", "name": "Guest"}]}
```

They are those with the guest flag that it outranks; a disabled role is left
out. One that may give none has the empty list, and a caller without
`guests` has no such field. It is not in a sign-in's answer.

The same read cuts the capabilities of a sign-in's answer,
which carries none of these fields.
A scope that cannot be read refuses `GET /api/v1/me`
(`500`, or `401` where the user is gone).

`GET /api/v1/me/stays` lists the caller's own stays,
of any date and in any apartment,
by their start; any signed-in user may ask (it needs no capability,
so that a guest whose stay is not current or whose role lacks `read` still can),
and it answers the empty list `[]` for one without a stay.
Nobody's other stays are listed.
A caller that is no user of the store, and any call through an integration,
are refused as a route of one's own account (`/api/v1/users/{name}`) refuses
them: `403 capability_required` naming `users`
(through an integration the plain `403` of its own, "Authentication"),
since the stays outside the call's scope are not the call's to read.

```json
[{"id": "…", "apartment": {"key": "chalet", "name": "Chalet"}, "time_zone": "Europe/Zurich",
  "starts_local": "2026-12-24T15:00", "ends_local": "2026-12-27T11:00",
  "starts_at": "2026-12-24T14:00:00Z", "ends_at": "2026-12-27T10:00:00Z", "state": "coming"}]
```

- `starts_local` and `ends_local` are local date-times of `time_zone`,
  `YYYY-MM-DDTHH:MM`, the form the stay routes use;
  `starts_at` and `ends_at` are the same as UTC instants, by the zone's rules
  now (a zone changed moves them, a summer-time change is the zone's);
  an open end is `null` in all four, and a stay with an end alone starts at its creation.
- `state` is `current`, `coming` or `past` at the server's clock.
  A stay that is not current shows its apartment's key and name and its dates,
  and nothing of its rooms: the apartment's routes answer `404` outside a stay.
- `apartment` is `null` for an apartment that was removed; its stays remain,
  and the page says "removed apartment".

`DELETE /api/v1/me/password-mark` forgets that a password was entered on the
caller's session, so that its next change that gives access asks for it,
`204`; a key has nothing to forget, `204` too.
The web UI sends it in the app as the app leaves the screen.
It is audited as `password.forget`.

`failed_sign_ins` lists the failed sign-ins on the user's own name
that nobody has settled yet, newest first,
each with the `id` of its line in the log,
its `time` and the address it came from, `remote`:

```json
"failed_sign_ins": [{"id": 4731, "time": "…", "remote": "192.0.2.10"}]
```

They are the log's `login_failed` lines of the user's name since the account was made,
so that a name taken again inherits nothing of a removed user's.
The user may settle each (`POST /api/v1/log/alerts/{id}/settle`),
with `audit` or without;
a later sign-in settles none.
Only a regular user signed in has them:
the field is absent where there are none, through an integration,
for an integration's user and outside users mode,
and while the server works the log's alerts out
(`pending` of `GET /api/v1/log/alerts`), as `last_factor_reset` is then.
They are looked for among the newest 1000 open failed sign-ins of all names;
`"failed_sign_ins_more": true` says that older ones were not looked at;
a scoped principal is never told it,
since it speaks of others' failed sign-ins too.

`factor_resets` lists the resets of the user's second factor since the user
last set one up, settled or not, newest first, to the same callers (AP
SecondFactor v1.20, Block 32),
each with the `id` of its line in the log, its `time`
and `by`, the name of the user who reset it,
absent for a reset on the server's command line:

```json
"factor_resets": [{"id": 4780, "time": "…", "by": "olga"}]
```

They are the log's `second_factor_reset` lines of the user's name.
The user does not settle them, and setting a factor up does not either:
the finding is the audit's, settled by a holder of `audit` alone,
and, while `auth.reset_settle_by_other` is on, by an owner alone
where a user made the reset ("GET /api/v1/log/alerts").
The notice of them that the web UI shows is dismissed from its page alone,
which it keeps as the preference `factor_resets.hidden`, `{"lines": [4780]}`,
and settles nothing; the list ends with the user's next factor.

`last_factor_reset` is the newest of them, one object of the same fields,
absent where there is none: My profile says "2FA reset on …, by …" from it
for as long as it stands, which no one can dismiss, so that the real user
sees it where someone else closed the notice (D123-A).
It is the newest reset no holder of `audit` has settled, whether or not the
user has set a factor up since, so that it stays where someone else set one up
after the reset (D129-A); once the finding is settled it goes.
It is read from the log: a log that has rolled the line off no longer says it.

### POST /api/v1/login/key

A session from an API key,
for the apps' login by fingerprint ([app.md](app.md)):
the phone keeps a key of the user's own,
made by `POST /api/v1/users/{name}/tokens`,
and turns it into a session when the user passes the fingerprint.
The bearer is the key; the optional body `{"label": "…"}` names the session
as `POST /api/v1/login`'s does (the `User-Agent` when absent, cut as there),
and the answer is that route's: `token`, `expires_at`, `user`, `role`,
`capabilities`.

The session names its key: `key_id` in the token list and in `GET /api/v1/me`.
The key's next session ends the earlier one,
so a phone holds one live session per key,
and revoking the key (`DELETE /api/v1/users/{name}/tokens/{id}`) ends the
session at its next request, as the key's end does:
a session counts only while its key is neither revoked nor past its end (AP KeyLife,
Block 2).
A key made with that session as the bearer is no heir of the key ("Tokens",
below).
A password set by someone else ends the sessions and leaves the keys,
as it does for every key.

A wrong key is `401` and counts toward the address's lockout,
as every failed token check does;
a revoked one, or one past its end, is `401` and does not,
as no token that ended does (Authentication above);
a session as the bearer is `400`;
a disabled user, a guest past its end date, a disabled role
and a registered integration's key are `403`;
`409` on a server without users or without a store.
It sends no password, so it works while `auth.password_login` is off.
Its audit action is `login.key`.

### POST /api/v1/maintenance/on

Switches the maintenance mode on ("Maintenance mode").
For an owner's own session alone
(an API key, the settings file's among them, is `403` `maintenance_on_session_only`;
another role, a limited session and an integration `403`;
a server without a signed-in user, such as an open one, `403` `capability_owner_only`),
with the password entered on it in the last 5 minutes
or a proof of it in `X-Massimo-Password-Proof`
("The password asked again"; else `403` `password_needed`).
The server an app carries on a phone has no switch: `403` `maintenance_not_here`.

The body may be left out: `{"keep_proxies": true}` leaves the Cube proxies
and discovery open, as `maintenance on -proxies keep` does;
without it they close.
The answer is `200` `{"key": "…", "since": "…"}`:
the maintenance key of the caller's user, given this once,
with `Cache-Control: no-store`; no line, row or alert holds it,
and the same `Idempotency-Key` does not give it again.
From then on the caller's session is refused as every other is;
the key enters by `enter` below.
While the mode is on already, nothing changes and no key is given:
the request is `503` `maintenance` as every other,
a session of the maintenance key is `403` `maintenance_session`.
`GET /api/v1/me` says `maintenance_switch: true` for a session
that may use this route.
The switch writes the log's `maintenance` warning, with who and from where,
and the audit's `maintenance.on`.

### Invalidating for all from the page: GET /api/v1/auth/invalidation, POST /api/v1/auth/end-sessions and /remove-passwords

An owner's two buttons of "Invalidating for all" (docs/server.md;
AP IncidentTools v1.3, Block 7), and the third, "Confirm addresses again"
(Block 9).
The command's steps spare nobody;
these spare who calls them.
There is no route for the keys' step.
All these are routes of the owner's alone:
another role, a limited session and an integration are `403`,
and so is a server without a signed-in user, such as an open one
(`capability_owner_only`).

`GET /api/v1/auth/invalidation?step=sessions`, `?step=passwords`
or `?step=addresses` answers what a step would end, and changes nothing:
`{"step": "passwords", "sessions": 4, "subscriptions": 1,
"passwords": 3, "codes": 1, "addresses": 0, "waiting": 0,
"ways": {"users": 3, "provider": 1, "code": 1, "box": 1}}`.
At the addresses' step `addresses` counts the users whose verified address
would be set back, the caller among them, and `waiting` those of them
for whom another address waits already,
whose verified one becomes the address before where no older one lasts;
the other counts are 0.
The caller's session, and at the passwords' step the caller's user,
are left out of every count.
`ways` says how the other enabled users get in again without a password,
as the command says it before it asks.
Another `step` is `400`.

The `POST` routes are for a session alone (an API key,
the settings file's among them, is `403` `invalidation_session_only`),
with the password entered on it in the last 5 minutes
or a proof of it in `X-Massimo-Password-Proof` ("The password asked again";
else `403` `password_needed`).
One entry of the password runs one step.
A session the maintenance key opened may call them.

`end-sessions` takes no body, or `{}`.
It ends every session of every user but the caller's,
the caller's other ones among them,
with their notification subscriptions and handovers;
the ended sessions' event streams close.

`remove-passwords` takes the caller's new password:
`{"record": "…", "ksf": "…"}`, a registration record of
`POST /api/v1/me/profile/register`,
or `{"password": "…"}`, typed, where the server takes one.
It is checked as every new password,
and one that is refused changes nothing and spends nothing.
The step ends what `end-sessions` ends,
removes every other user's password and ends their open one-time codes,
and writes the caller's new password, all in one transaction.
The write counts as the caller's own change of the password:
a caller who had one waits for nothing before changing the e-mail settings,
and one who had none waits as after a first password;
the caller's one-time code that stood in its place ends,
and a mail tells the change where the server sends such mails.
Nobody else is mailed by the step.

Both answer `200`
`{"sessions": 4, "passwords": 3, "codes": 1, "addresses": 0,
"owners": [{"name": "olga", "code": "…", "expires_at": "…"}]}`,
with `Cache-Control: no-store`.
`owners` holds a one-time code for each other enabled owner,
given this once; it is empty at the sessions' step.
No line, row or alert holds a code or a password,
and the same `Idempotency-Key` does not give the codes again.
The audit has a row `auth.end_sessions` or `auth.remove_passwords` with the caller,
the address and the counts,
and the log the warning `invalidated` with who and from where,
as the command's runs write it with `"via": "cli"`.

`confirm-addresses` takes no body, or `{}`, and spares nobody:
every user's verified address, the caller's too,
becomes one that waits to be confirmed and the address before,
with no end until another is confirmed or it is removed, and 7 days from then,
unless an older one still lasts
(docs/server.md, "Confirm the addresses again").
It answers the same object with `addresses` alone counting,
and `owners` empty; no mail is sent.
The audit has a row `auth.confirm_addresses` with the count and no address,
and the log the warning `invalidated` with the step `addresses`.

### POST /api/v1/maintenance/enter and /api/v1/maintenance/off

The maintenance mode's two doors ("Maintenance mode").

`enter` takes `{"key": "…"}`, the key `massimo maintenance on` printed
or `POST /api/v1/maintenance/on` answered,
without a token, and answers a session of the key's user
as `POST /api/v1/login` answers a sign-in.
The key works as often as it is entered while the mode is on.
A wrong key is `401` `token_wrong` and counts toward the address's lockout,
as is any key while the mode is off.
A user who needs a second factor gets a limited session,
which `POST /api/v1/me/second-factor` unlocks.
A disabled user or one past its end is `403`,
a body without a key `400`, and a server without a store has no key (`401`).
No row and no line carries the key.

`off`, with a session that `enter` opened, switches the mode off
and ends every session the key opened, the caller's own with them:
`200` `{"ok": true}`.
Any other caller the mode lets in is `403` `maintenance_off_key_only`,
and so is every caller while the mode is off.

A session that `enter` opened makes nothing that outlives the mode:
it is `403` `maintenance_session` on
`POST /api/v1/maintenance/on`,
`POST /api/v1/me/handover`, `/api/v1/login/handover`,
`/api/v1/login/key`, `/api/v1/login/code`,
`/api/v1/users/{name}/tokens`, `…/tokens/{id}/rekey`
and `/api/v1/integrations/{uuid}/approve`,
and on any sign-in that would answer a session,
refused before a step of `/api/v1/login/second` writes anything
(no password, linked account or recovery code is spent).
A password's proof it gets as any session does.
User administration stays open to it,
one-time codes for other users included.

### A session taken to the home address: POST /api/v1/me/handover, /login/handover, /login/handover/check, /login/handover/discard

A browser signed in at an address it loses at home, such as a public one,
takes its session to the box's home address
(the web page's "Open at home address").
The browser keeps each address's storage apart,
so the page at home has no session of its own:
the page asks for a handover token while it is connected,
puts it into the link's fragment at the click,
and the page at home exchanges it.

`POST /api/v1/me/handover`, without a body,
answers `{"token": "…", "expires_at": "…"}`:
a handover token for the session that calls,
in the place of any it holds, good once and for four hours.
Only a session of a sign-in gets one:
an API key, a session made from a key, an integration's call,
on a user's behalf or not, and a session handed over are `403`
`handover_refused`.
A scoped user, a guest among them, is given one as anyone is
("A scoped user").
The exchange gives the new session its user's scope as any session has it,
read at each request: the token carries none.
The store keeps the token's hash alone, on the session's row.
Every change of the user's password empties it:
one's own, another's, a reset, a new key, a restore and the command line;
a sign-in's upgrade of a stored password record changes no password
and leaves it.
The call is not audited.

`POST /api/v1/login/handover` with `{"token": "…"}`, without a bearer,
ends the session that holds the token
and answers a new session of its user, as `POST /api/v1/login` does,
in one transaction: of two exchanges at once one succeeds.
The old session ends as a sign-out ends it,
its push subscriptions with it, so that the browser subscribes anew.
The new one is an ordinary session,
with the old one's second-factor mark and no password or code entered on it,
so that its first change that gives access answers `403` `password_needed`
(or asks for the factor's code, as for any session),
and a label that names the old one.
It gets no handover token of its own.

`POST /api/v1/login/handover/check` with `{"token": "…"}`, without a bearer,
answers `204` where the exchange of this token would be taken now,
and else exactly what the exchange would answer, status, code and words:
the page at home asks it before it asks its user,
so that a link the box refuses is not asked about.
It uses the token up not and ends no session.
It tells nothing the exchange would not tell, and less where the exchange
succeeds: no name and no session.
It is bounded as the exchange is:
a token the box does not know counts toward the address's lockout,
a locked address is `429`,
and a check that passes lifts no count, unlike an exchange,
so that a token held buys no guesses.
Its audit action is `session.handover_check`,
whose detail names the session the exchange would end, `from_token`,
never the token.

The exchange, and with it the check, is taken at home alone; anything else is `403`
`handover_not_home`, which uses the token up not and counts nothing:

- the request comes over TLS, its connection from a private or link-local
  address, or a global IPv6 one inside a prefix of 64 bits or more of one of
  the box's own interfaces that is up and no tunnel (the browsers of an IPv6
  home network have such addresses; a public IPv4 prefix, an IPv6 prefix
  shorter than 64 bits or of 127 bits or more, a tunnel and any address
  of 6to4 (`2002::/16`) or Teredo (`2001::/32`) do not count),
  that is neither the loopback, one of the box's own interface
  addresses nor one of `MASSIMO_TRUSTED_PROXIES`
  (where the box cannot read its own addresses, it takes no exchange);
- the name in TLS's SNI, where the client sends one, is the `Host`'s,
  as a browser's is; it sends none for an IP address;
- it carries no header a proxy adds: `X-Forwarded-…`, `X-Real-IP`,
  `Forwarded`, `Cf-Connecting-IP`, `True-Client-IP` or `Via`;
- its `Host` is one of the addresses `lan` of `GET /api/v1/app-link`;
- its TLS handshake offered an ALPN protocol, which the box negotiated
  (`h2` or `http/1.1`); a handshake with none is refused,
  and the box logs `api: handover refused, no ALPN in the TLS handshake`
  with the peer's address.

The rule's width, for global IPv6 addresses: every address of a network of
64 to 126 bits of an interface that is up and no tunnel counts, so a box with
a public IPv6 prefix of that length on such an interface (a hosting
provider's network, say) takes the other hosts of that prefix for home.
One IPv6 subnet is what works: a browser with a global IPv6 address in
another subnet than the box's interface, as in a routed IPv6 home, is refused,
which fails closed (the user signs in once more).
A unique local IPv6 address (`fc00::/7`) counts as private, as a private IPv4
address does, from any subnet, and so do two private IPv4 subnets.
No setting widens the rule.

A forwarder that passes the TCP connection through unread adds no header:
one that routes by a public name is refused by the SNI,
another, from an address of the home network not named as a trusted proxy,
is not told apart from a browser at home,
and nor is a container's port publishing that rewrites the source address;
so is a proxy that ends TLS and sends no `X-Forwarded-For`,
unless it is named in `MASSIMO_TRUSTED_PROXIES` (docs/reverse-proxy.md).
The ALPN test is a net for such a proxy, no proof:
it catches one whose TLS greeting offers no ALPN, and a browser that offers
none; it does not catch a proxy that offers ALPN, or a TCP forwarder, which
pass.
Which proxies send no ALPN is from memory and not run here:
nginx at its default is thought to send none, and the project's browser
checks run it; Caddy and Traefik are thought to offer it; Envoy, HAProxy and
a Go proxy at their defaults are thought to send none, and Apache to offer
`http/1.1`, none of them verified.
"Refused" proves no proxy, and "not refused" no browser.
Browsers are expected to offer `h2` and `http/1.1`;
that is not yet verified in Chrome, Firefox and Safari.
The check and the discard route have the same test.

Every refusal of the three routes is a line of the box's log,
`api: handover refused, <reason>`, with the peer's address, the path and the
`Host`, never the token:
at warn once in five minutes for an address and a reason, and at debug
otherwise, since these requests need no sign-in.
At the exchange every token the box does not know is `401` `handover_gone`
and counts toward the address's lockout, as a wrong bearer does:
a wrong one, one replaced by a newer one,
one emptied by a password change and one discarded.
One the box knows that ended (past its time, with its session,
or by its exchange) is the same answer and does not count:
a try again after a lost answer counts nothing,
and a password change forgets an ended one too.
`POST /api/v1/login/handover/discard` with `{"token": "…"}`,
without a bearer, ends a token unexchanged,
as the page at home does where its user does not take the session.
It is taken at home alone, as the exchange is (`403` `handover_not_home`),
ends the token and nothing else, and answers `204`
for a token the box does not know too, counting nothing.
It is not audited.

The exchange's audit action is `session.handover`,
whose detail names the two sessions, `from_token` and `to_token`,
never the token.

The session the exchange ended is marked in its row (`handed_over` 2), in the
exchange's transaction.
A later request that presents that session's own token, from the page that
held it, is `401` `session_moved` in place of `token_wrong`:
the same status, so that a client that reads the status alone ends its
session as it did; the words say that the session was taken over at the home
address (the exchange proves a client there, normally the user's own browser,
and no more), that the user signs in again, and, if that was not them, changes
the password in My profile with its box "End my other sessions and API keys"
ticked, which ends the other sessions and API keys (`end_others` of
`PUT /api/v1/users/{name}`, "Users");
nothing is counted against the address, as for any token that ended.
It does not say who moved the session or from where.
The box logs the request at info (`api: a session taken over at the home address
is used again`), with the address it came from and the session's id, never a token.
Only a request that presents the moved token itself is told:
a token nobody holds, one past its time and one logged out stay `token_wrong`,
and a guess never hits a hash that was issued.
The web page says it once, on the sign-in card, where it drops the token, and
asks nothing more of it.

### The sign-in by OPAQUE: POST /api/v1/login/start, POST /api/v1/login/finish

A user of `auth_version` 2 signs in without sending the password,
a hash of it or anything that could be replayed: OPAQUE (RFC 9807;
suite ristretto255-SHA512 with 3DH, argon2id run by the client,
the empty context, the public keys as identities),
as `@serenity-kit/opaque` and `github.com/bytemare/opaque` implement it.
Every message is base64url without padding.

`POST /api/v1/login/start` with `{"user": "anna", "ke1": "…"}`,
the client's KE1 (96 bytes), answers

```json
{"login": "…", "ke2": "…", "ksf": "m=19456,t=2,p=1", "v1": true, "expires_at": "…", "node_id": "…", "check": "…"}
```

KE2 (320 bytes), the argon2id parameters the client is to run for the record,
and the login to finish under, good for a minute.
A name without a record of version 2, unknown or of version 1,
is answered from a fake record of the same shape,
so the start does not say which names exist; its finish fails.
A start is a guess, since the client can tell from KE2 alone whether its
password was right:
it counts as a failed login against the address and the name at once,
and a finished sign-in clears both again,
the lockout its own start set included.
The address is held from the start to the finish, at most the minute:
a start or a `POST /api/v1/login` from it meanwhile is `429` with `Retry-After: 1`.
`v1` says whether the box still takes `POST /api/v1/login`,
for a client whose finish fails:
the web UI then signs in with the password and `login`,
and upgrades a user of version 1 at once.
A bad KE1 is `400`; the name's lockout `429`, as for the login.

**The server check** (AP AppPages v2.2, Block 31, D55-A).
`node_id` and `check` are for an app that does not trust the server's certificate yet:
with them the password confirms the server's CA.
`node_id` is the server's instance id, as in `/healthz`,
and `check` is base64url without padding, 43 characters, of

```
HMAC-SHA-256(key, "massimo server check v1\n" + node_id + "\n" + ca_key + "\n")
```

`key` is the 64 bytes of KE3,
which the server expects from KE2 on and a client has once its password has opened KE2;
`ca_key` is the public key of the server's CA,
SubjectPublicKeyInfo DER in standard base64 with padding,
as the signed answer writes it.
A client computes the value with the key of the box's CA
in the chain of its own TLS handshake.
Where the chain holds none (a public certificate, a proxy's),
there is nothing to compare:
it takes the `ca_key` of a signed answer it has proven, or does not use `check`.
Where the values differ, it sends no KE3.
KE3 finishes the sign-in, so whoever gets it gets the session:
a client sends it only after `check` fits,
and only over a connection under that CA.
The server never sends it, and it cannot be computed from `check`.
Every answer of a start has both fields, with a purpose or without,
and for a name without a record of version 2 too, in the same shape;
only a server older than 0.19 sends neither,
and a client that needs the check treats a missing one as a wrong one.
`check` says no more about a guessed password than KE2 does.
Its limit: any server that holds a record of the same password
can make a `check` for its own CA,
whatever node id it names,
such as another Massimo box on which the user has that password;
so can whoever knows the password,
for a sign-in they answer themselves with a record of their own.
And a copy of this server's store and key file is this server to any client.
The label, the lines and the encodings are fixed once released;
`internal/store/testdata/server_check_vector.json` holds a known answer.

`POST /api/v1/login/finish` with `{"login": "…", "ke3": "…"}`
and an optional `label` answers the session of `POST /api/v1/login`.
A wrong KE3 is `401` "wrong user or password" and counts nothing more;
an unknown login, one finished already or one past its minute, `401` too.
`"purpose": "proof"` at the start makes the finish answer
`{"proof": "…", "expires_at": "…"}` in place of a session:
a proof of the password, good once for five minutes,
for one's own password change.
For a user with a second factor the finish answers the pending step instead,
for a session as for a proof, and clears nothing the start counted.
For a user without a factor whose role requires one, a finish that asks for a
session answers the step that sets one up.

A sign-in and a proof hold for the password they were begun with.
Once the user's password is set anew or removed, by anyone,
the box's `massimo user` included,
a `login/finish` of a sign-in started before answers `401` "wrong user or password",
and so does a `POST /api/v1/login` still on its way:
neither makes a session.
A pending step of such a sign-in is gone too (`401 2fa_not_started`;
"The second step"),
and one already past its checks ends without a session.
A proof given before either, `upgrade` among them, is then `403`,
in `X-Massimo-Password-Proof` too, where it marks no session,
and so is a change of one's own password that was checked against the old one
and not yet written, which then changes nothing;
only the fields a holder of `users` sent with it,
which that holder writes without the password, are written.
After a removal a user sets a password without a proof,
as a user with keys only does.
Sessions already made are not ended by this.
Who sets another user's password ends them,
and one's own new password ends the user's others where it asks for that
(`end_others`, "Users").
One that stays and was marked by a password entered before the change
is marked no longer and is asked again;
the session that changed its own user's password stays marked,
from when that password was entered.
One's own password write that a mark let through
changes nothing where the password has changed since,
and an upload of a server backup is not kept
where its sender's password changed while the file came:
both `403 password_needed`.

### The second step: POST /api/v1/login/second

A password that matched does not always give what it was sent for
(AP SecondFactor v1.12, Block 21).
`POST /api/v1/login` and `POST /api/v1/login/finish` then answer a
**pending step**, by what the user has:

| The user | The step |
|---|---|
| has a second factor, a code of an authenticator app (docs/store.md section 6, "The second factor") | the factor's code (`second` `totp`) |
| has none, and the factor was reset ("One-time codes") | the one-time code (`second` `setup_code`), whether or not the code is still good |
| has none, needs one ("Needing a second factor"), has never signed in, no one-time code was ever made for them and no password of theirs removed | setting one up (`second` `enrol`) |
| anyone else, one whose one-time code a manager made among them | none: the session, limited where the user needs a factor and has none |

The password asked again (`"purpose": "proof"`) takes only the first row:
it asks no one-time code and sets nothing up, and the sessions the user has
stay.
A sign-in through a provider, by an API key, and the command line on the box
are not asked.

```json
{"second": "totp", "pending": "…", "expires_at": "…", "recovery_left": 10, "ask_manager": true}
{"second": "setup_code", "pending": "…", "expires_at": "…"}
```

`pending` is no token: it is good for this route alone.
`POST /api/v1/login/second` takes it with one of two:

- `code`: whatever the step asks.
  The six digits the app shows (spaces are left out) or one of the recovery
  codes, however it is typed, where the user has a factor;
  the one-time code where the step waits for it.
- `"skip": true`, at a step that sets a factor up, and `400` elsewhere.

Both or neither is `400`.
It needs no token.
The step of a factor's code answers what the password asked for:
the session of `POST /api/v1/login`
(with `upgrade` where the sign-in took over a start for a user still of
version 1), or `{"proof": "…", "expires_at": "…"}`.

- A pending step lasts **5 minutes**, is held to the address the password
  came from and gives **one** session or proof.
  It takes **3 wrong codes**: the third spends it.
- A pending step that is unknown, used, spent, too old,
  asked for from another address, or whose user, password or factor changed
  since, is `401 2fa_not_started`: sign in again.
  A restart of the server ends every pending step.
  With the password sign-in switched off meanwhile it is
  `403 login_password_off`.
- A wrong code of either kind counts as a failed sign-in toward the lockout
  of the address and of the name
  (`429 address_locked_out`, `user_locked_out`),
  is a `login_failed` line of the log, and the user is told
  ("Notifications", `second_factor`), since whoever gave it knows the
  password.
  A right password clears no failure while a step waits;
  the session or proof clears them.

**The factor's code.**

- A **code** of the app is taken for the time step of now, the one before or
  the one after (30 seconds each), and **once**: the same code, or an older
  one, is wrong after it.
- A **wrong** code or recovery code is `401 2fa_wrong` with `tries`,
  how many the pending step still takes.
  Its line of the log has `"step": "code"`.
- After **30 wrong codes in a row** the factor takes a recovery code alone,
  until one passes or the factor is reset:
  an app's code is then `403 2fa_codes_closed`, not judged and not counted.
- A factor whose secret the server cannot read (`identity.key` lost) is
  **reset only**: the password is answered `403 2fa_factor_lost`,
  and no code or recovery code is taken.

One's own password change by `current_password` takes `code` beside it
("The password asked again").
Its audit action is `login`, or `login.failed` for a wrong code;
neither the pending step nor a code is kept.

#### Asking a manager to reset the factor

A user who has lost the factor asks those who may reset it
(AP Mail v1.0, Block 8):
`POST /api/v1/login/second/ask` with `{"pending": "…"}`, without a token,
answers `{"ok": true}`.
The step of a factor's code says with `"ask_manager": true`
that it takes this request:
a password sign-in on a server that sends mail.
The password asked again, a sign-in through a provider,
one by a one-time code in place of the password
and every other step do not (`400`).

- The users who may reset that user's factor
  (`DELETE /api/v1/users/{name}/second-factor`, signed in with their own
  factor) and have a **verified** address are mailed, **10 at most** for
  one request: those whose day is not full first, among them the lowest
  role that suffices, then those with the fewest requests today.
  No disabled or ended user is mailed.
- The mail names the login as the store holds it, the time and the address
  the request came from, and says that somebody who entered the password
  could not give the code. Before how to reset it says to check with the
  person by another way than mail, what to do where they did not ask,
  and that the one-time code a reset shows is handed over in person or by
  phone. It holds no secret and no link.
  It is no security notice and has limits of its own
  ("Mail: /api/v1/mail and /api/v1/mail/test").
- A request **lasts a day**. It is judged again when it is sent: it is not
  sent once the factor was reset, turned off or set up anew, or the manager
  may not reset it any more or has another address; giving the factor, at a
  sign-in or anywhere else, cancels a waiting one.
  So does deleting the manager, at once, and deleting the asking user,
  when it is to be sent.
- A restore of the users cancels every waiting one and holds mail off
  (`off_by_restore`): until mail is switched on again, the step offers no
  request and the route answers `409 mail_off`, as with mail off.
  No request's day runs into such a hold or past it.
- A user asks **once a day**, whatever the number of sign-ins; where nothing
  could be queued although somebody may reset the factor, the day is not
  spent. A manager gets at most 5 requests a day, and where one more is left
  out, one mail a day that says so. Both limits are stored, so a restart
  keeps them. After a restore of the users, a manager's count goes on from
  the outbox as it is (the cancelled ones not counted), and the time a user
  last asked is the backup's.
- Where the asking user has a verified address, a security notice says
  that the request was made. `security_notices` off silences it with the
  other notices, never the mail to the managers.
- The answer is the same whether or not anybody is mailed,
  and whether or not the day's request was used;
  the mails are queued beside the request.
- Nothing on the account changes: no code is counted, the step stays
  and lasts no longer, and the lockout is as before.
  A pending step that is unknown, spent, too old or asked for from another
  address is `401 2fa_not_started`, a locked out one `429`,
  and on a server that sends no mail `409 mail_off`.

The audit action is `second_factor.ask`: one row for a step that asks,
none for a request without a live step or for a step's later ones.
No row keeps the pending step.

**The one-time code.**
The right one turns the same pending step into one that sets a factor up
(below), and spends nothing: a step left there leaves the code good.
A wrong, used, replaced or expired one is `403 2fa_setup_code_wrong`.
Its line of the log has `"step": "setup_code"`, it counts against the code,
and the 30th in a row voids it.

#### Setting a factor up at the sign-in

The step shows a new secret to set an authenticator app up with
(AP SecondFactor v1.5, Block 8):

```json
{"second": "enrol", "pending": "…", "expires_at": "…",
 "secret": "JBSW Y3DP …", "uri": "otpauth://totp/…", "qr": "data:image/svg+xml;base64,…",
 "reset": {"time": "…", "by": "olga"}}
```

`secret`, `uri` and `qr` are those of "The second factor", below.
`reset` is there after a one-time code, where a reset of the factor is still
open: when it was, and by whom, `by` absent for the server's command line.
It is shown only here, behind the code (D94-E).

`POST /api/v1/login/second` with `pending` then takes one of two:

- `code`, the app's first code, stores the factor and answers the session,
  marked as having passed it, with `recovery_codes`, the ten codes, shown
  this once.
  `"end_others": true` beside them ends the user's other sessions and API
  keys, with `ended` and `end_failed` as `PUT …/second-factor` answers them.
- `"skip": true` puts the factor off: it answers the session with
  `setup_code` and `setup_code_expires_at`, a **new one-time code** in the
  used one's place, shown this once.
  After the password and a one-time code the session is marked, so that it
  holds everything the user's role does (D96-B),
  and the next password sign-in asks the new code again (D103-A).
  After a one-time code that stood in place of the password it is limited,
  until the new code or a factor unlocks it (D113-C).
  At a first sign-in, which asked no code, the session is limited too,
  and the next sign-in asks none.

The code the step was opened with is spent only here,
with the factor or the new code and the session, all of it or nothing:
**one code gives one session**.
Of several sign-ins opened with one code the first to end gets it;
the others are ended, and answered `403 2fa_setup_code_wrong`,
as is one whose code was replaced or has expired meanwhile.
No session exists before.

- The step lasts **5 minutes** from the password and is held to the address,
  as the others are.
- A wrong first code is `403 2fa_code_wrong`: it is a code of a secret the
  caller was just given, so it counts nowhere and takes none of the step.
- A factor set up or a one-time code made meanwhile ends the step of a first
  sign-in (`401 2fa_not_started`).
- The factor is turned on as in My profile: a line of the log
  (`second_factor.on`, by the user) and a notification.
  The audit log has a row `second_factor.on`, or `second_factor.code` after
  a skip, beside the sign-in's `login`.
- `500 2fa_on_no_session`: the factor was stored and the session then could
  not be given.
  The user signs in again with a code of the app,
  and makes new recovery codes in My profile.

### Signing in with a one-time code: POST /api/v1/login/code

A new user, or one whose password was forgotten, can be given a one-time code
**in place of a password** (AP SecondFactor v1.12, Block 23; "One-time
codes").
The user signs in with it once and then chooses a password,
or a new code to stay with.

`POST /api/v1/login/code` takes `{"user": "anna", "code": "abcde-fghij"}`,
with an optional `label` for the session, and needs no token.
It takes only a code that stands in place of a password.
Everything else, the right code of a reset or of a factor's setup included,
no code, a wrong or expired one and no such user,
is one refusal, `403 2fa_setup_code_wrong`.
Since anyone can call it, such a failure counts toward the lockout of the
address and the name and **never against the code**,
or anybody could void the code of a user who has nothing else.
The right code counts one such failure too, as any sign-in that waits for its
second step does, and the sign-in's success clears it.

The right code answers a pending step, which
`POST /api/v1/login/second` answers as it does a password's
("The second step"): 5 minutes, held to the address.
The steps follow one another:

1. **The second factor**, where the user has one (D112-A):
   `{"second": "code", "pending": "…", "expires_at": "…", "recovery_left": 10}`,
   answered by `code`, the app's or a recovery code.
   Whoever has neither any more asks a manager to reset the factor too;
   the code the reset gives then signs in alone.
2. **A password**: `{"second": "password", "pending": "…", "expires_at": "…"}`,
   with `invitation` for a guest ("Invitations") and `providers`
   ("A provider at the password step"),
   answered with `pending` and one of these, or a provider's account:
   - `"new_code": true`: no password; the session comes with `setup_code`,
     the next code, which stands in the password's place as this one did.
   - `request`, an OPAQUE registration request, answered
     `{"response": "…", "ksf": "…"}` with nothing kept,
     and then `record` and `ksf`, the registration's record,
     as `PUT /api/v1/users/{name}` takes them
     ("Passwords of auth_version 2").
     The client holds the password to the rule: the server never sees it.
   - `password`, the password itself, held to the rule by the server;
     `403 login_password_off` where the password sign-in is off.
3. **Setting a factor up** ("Setting a factor up at the sign-in"),
   where the user has none and needs one, or the code came from a reset:
   the first code of the new secret, or `skip`.
   After `new_code` a skip makes no further code: the one just made serves.
   After a password it makes one for setting the factor up later,
   which after a reset the next sign-in asks beside the password.

**Nothing is spent, stored or changed before the last step**,
but a code of the second factor, which is used once it is taken:
a sign-in left halfway leaves the one-time code good.
The last step spends it and stores the password or the next code,
and the factor, with the session, all or nothing,
so that one code gives one session.
The session is marked only where a code of the second factor was given or a
factor set up.
Else it is **limited** where the user needs a factor (D113-C):
`POST /api/v1/me/second-factor` with the new code unlocks it
("Unlocking a session"), and so does setting a factor up.
A sign-in by a code sends no password, so it works where the password
sign-in is off.

#### A provider at the password step

The password step carries `"providers": [{"key": "cloud", "name": "Nextcloud"}]`,
the enabled ones as `GET /api/v1/login/providers` lists them
(AP Apartments v1.6, Block 18).
An account at one of them can be linked in the password's place,
with these bodies of `POST /api/v1/login/second`:

| Body, beside `pending` | Answer |
|---|---|
| `"provider": "cloud", "redirect": "https://…/"` | `{"url": "…", "expires_at": "…"}`, the provider's page, as `POST /api/v1/login/oidc/{key}` |
| `"resume": true` | the password step again, with `user`, the login name; it extends nothing |
| `"confirm": "…"` | `{"account": {"provider", "provider_name", "email", "name", "username", "subject", "replaces"}, "step": {…}}`, `step` as `resume` answers it |
| `"confirm": "…", "link": true` | the end, as a password's: the session, or the step that sets a factor up |

- **The start** keeps the step for **11 minutes** from the first one,
  held to the same address.
  A step starts at most **5** sign-ins (`409 2fa_provider_starts`);
  a new start drops the account held, and the older flow's callback fails.
  The provider must be there and switched on (`404 provider_unknown`).
- **A link replaces** the user's other identity at that provider,
  as in My profile: `replaces` lists it, to be shown before `link`.
- **The callback** looks no user up, binds no e-mail, makes no session and
  counts nothing against the address.
  It sends the browser to the page with
  `#invite-back=<confirm code>`, or with
  `#invite-back-error=<reason>`:
  `denied`, `failed` (the step is gone, is asked from another address,
  started another flow since, or the provider's answer did not do),
  `group` (in none of the groups the provider admits)
  or `taken` (the account is another user's).
- **The account is stored only at the end**, in one transaction with the code
  spent and the session made.
  An account another user got meanwhile is `409 identity_taken`,
  a provider gone or switched off `404 provider_unknown`:
  nothing is written, the code stays good,
  and the step asks its password again.
  A confirm code the step does not hold, or one without its `pending`,
  is `404 identity_link_unknown` and spends nothing.
- **The way back never names the step** (D72-A):
  the tab that started keeps `pending`, so that who follows a leaked
  provider's address has no step.
  A tab closed on the way leaves the one-time code to start again with.
- A guest whose role needs a second factor is led on to setting one up,
  and the account is linked when that step ends.

Neither `pending` nor the confirm code is written to the log or the audit log.
The audit log has a row `identity.link` beside the sign-in's `login`;
a start is `login.start`.

### Invitations: POST /api/v1/invitations

An invitation is a guest user made by the maker, with a one-time code in
place of a password ("Signing in with a one-time code") and its stays
("Apartments"). There is no table of invitations, no route that looks one up
and none that redeems one: the guest signs in with the code as anyone does
(AP Apartments v1.6, Block 15).

The route needs `guests` (mode `maker`);
a caller that is not scoped needs `apartments` too, as on the stay routes,
and a scoped one gives stays within its own, to users it made.
Only a signed-in session may call it:
an API key used directly, a call through an integration and a server without
users are `403 2fa_reset_session`, a limited session `403 2fa_full_session`.
The password is asked once for all of it ("The password asked again"),
after every refusal below and before anything is written.

```json
{"name": "anna", "display_name": "Anna", "role": "guest", "life": 604800,
 "expires_at": null,
 "apartments": [{"key": "a1", "starts_local": "2027-01-24T15:00",
                 "ends_local": "2027-01-27T11:00"}]}
```

- `role` is `guest` when absent, and always a role with the guest flag;
- `display_name`, `role` and `expires_at`, the account's end, are a new
  user's alone;
- `life` is the code's ("One-time codes");
- `apartments` has at least one entry and at most 50, the dates as a stay's.
  An entry equal to a stay the user has (the same apartment and the same two
  dates) is that stay: answered, not refused, so that the same invitation can
  be sent again.

`201` for a user made, else `200`:

```json
{"state": "made", "user": {}, "stays": [],
 "setup_code": "abcde-fghij", "setup_code_expires_at": "2027-01-31T15:00:00Z",
 "link": "https://app.massimo.metaworx.ch/add#v=1&n=…&invite=abcde-fghij&user=anna",
 "link_bare": "…&invite=&user=anna",
 "direct": "https://heating.example.invalid/#invite=abcde-fghij&user=anna",
 "direct_bare": "https://heating.example.invalid/#invite=&user=anna",
 "direct_own_ca": false,
 "qr": "data:image/png;base64,…"}
```

| `state` | The user | What happens |
|---|---|---|
| `made` | no user has the name | the guest is made, with its code and stays |
| `renewed` | has never signed in: no password, provider, factor, session (an ended one counts) or first sign-in (an API key alone does not change that) | a new code replaces the old one, the stays are added |
| `existing` | signs in already | the stays alone: no `setup_code…`, only the bare links, without `invite`; its password and sessions stay |

A disabled or ended user stays so; `user` says it.
`user` is as `POST /api/v1/users` answers it,
`stays` are the entries' stays, in their order, as the stay routes answer them.

The links are made from the server's own addresses, never the request's host.
`link` and `link_bare` are the app link ("The link") with the keys `invite`
and `user`; absent where the server has no CA of its own or no `https`
address. `direct` and `direct_bare` are its first address with
`#invite=…&user=…`, absent without one; `direct_own_ca` is true where that
address is neither the public URL nor a name of the public certificate,
so that a browser warns there.
`user` and `invite` are percent-encoded, `+` as `%2B`.
In the bare links an empty `invite` says that a code comes another way.
For `existing` they have `user` alone, `…&user=anna` and `…/#user=anna`,
as no code is to be had: a new one would remove the password.
`qr` is `link` as a QR code, else `direct`, for `existing` the bare one of
either; absent where there is none.
The fragment is never sent to a server,
and a page or scanner that only reads a link redeems nothing.

**Refused**, in this order, with nothing written:

1. `403 capability_required`, `2fa_reset_session`, `2fa_full_session`;
2. the body: `400` for more than 50 apartments, before anything is read,
   `user_name_bad`, `user_display_name_long`, `code_life_bad`,
   `invitation_role_not_guest`, no apartment;
3. a user the caller may not manage, for a scoped maker one it did not make:
   `409 user_exists`, whatever that user is;
4. a user whose role is no guest role: `409 invitation_not_guest`
   (its stays are added on the apartment's card),
   and an integration's user: `400 integration_user_unscoped`;
5. `404 apartment_unknown` (a caller that is not scoped),
   `400 stay_outside_yours` (a scoped one), `400 stay_local_bad` with `field`
   as `apartments[1].starts_local`, `409 stay_overlap` with `apartment`
   beside `user`, `400 scope_chain_too_deep`, and what `POST /api/v1/users`
   refuses of the role and, for a guest that is made, of the name
   (`auth.user_names`, "Users"); the domain is looked up last,
   after the password is asked.
   A refusal of an entry's dates names the entry, as `apartments[1]: …`.

No answer is kept for an `Idempotency-Key`: a retry is a new request,
which answers `renewed` with another code, and the first is dead.

**Taking it back.** Of an invitation never used: remove the user, whose stays
go with it, or give a new code; no route deletes a code alone.
Of a user that signs in already: end its stays.
A code does not depend on its maker once made;
the guest's rooms follow the maker through the bound.

**At the sign-in** the password step ("Signing in with a one-time code",
and the same step after a factor or a reset's code) has, for a user whose
role carries the guest flag and whose maker still exists,
`"invitation": {"by": "Olga", "apartments": [{"key": "a1", "name": "…"}]}`:
`by` the maker's display name, else its login name;
`apartments` those of the user's current and coming stays, each once, named
as `GET /api/v1/me/stays` names them; it may be empty.
Only the holder of the right code is answered it.

The audit has one row, `user.invite`; neither it nor the log holds the code.

### Sign-in through OpenID Connect: /api/v1/login/providers, /api/v1/login/oidc/…

A user may sign in through an OpenID Connect provider beside the password:
Nextcloud, Google, Microsoft, Authentik, Keycloak,
each found by its issuer's discovery document (docs/store.md section 6,
"Sign-in through OpenID Connect").
None of the four routes needs a token.

`GET /api/v1/login/providers` lists the enabled providers for the sign-in's buttons,
`[{"key": "cloud", "name": "Nextcloud"}]`, empty on a server without users.
For 14 days after every password was removed
(`massimo user remove-passwords -all` or `end-keys -all`)
the answer has the header `X-Massimo-Passwords-Removed`,
its day on the server's clock (`2026-01-02`), the same for every caller.
The answer is `Cache-Control: no-store`.

`POST /api/v1/login/oidc/{key}` with `{"redirect": "https://massimo.example.com/"}`,
the page's own address, starts a sign-in:
the authorization code flow with PKCE (S256), a `state` and a `nonce`,
the server a confidential client.
It answers `{"url": …, "expires_at": …}`, the provider's page,
which the browser opens; the sign-in waits ten minutes.
The redirect URI is the page's address plus `api/v1/login/oidc/callback`,
which must be registered at the provider:
behind a reverse proxy the server cannot know its own address, the page does,
and a provider sends nobody to a redirect URI it does not know.
An address locked out is `429`, as for a password;
an unknown or disabled provider `404`,
a discovery document that cannot be read or does not do `502`.

`GET /api/v1/login/oidc/callback?code=…&state=…` is where the provider sends the browser.
The server trades the code at the token endpoint (`client_secret_basic`,
or `client_secret_post` where the provider names only that) and reads the `id_token`,
which comes straight from the provider over TLS,
so OpenID Connect Core 1.0, 3.1.3.7,
lets that stand in for checking its signature;
its `iss`, `aud` (and `azp`), `exp` and `nonce` are checked.
Where the discovery document names a `userinfo_endpoint`,
the server reads it with the access token and fills in what the `id_token` lacks:
the e-mail with `email_verified`, `name` and `preferred_username`;
Nextcloud's OIDC app sends them there only, since its 2.0.
An answer for another `sub` fails the sign-in;
one that cannot be read is logged, and the `id_token` goes on alone.
The user is found by the provider's subject (`sub`);
else by an e-mail an owner assigned to a user,
which the provider says it verified (`email_verified`),
and which binds the subject to the user from then on;
else, where the provider creates users, a new user for an e-mail of its domains,
with its role.
Its name is made of `preferred_username` or the e-mail's local part,
`-2`, `-3` added where it is taken;
where `auth.user_names` is `email` or `email_mx` it is the verified e-mail itself,
and where that is no address or is taken, no user is made (`refused`)
and nothing is suffixed.
Its domain is not looked up under `email_mx`:
the provider has verified the mailbox.
The browser goes back to the page with `#oidc=<code>`,
a one-time code good for a minute,
or with `#oidc-error=<reason>`
(a flow that a password step started goes back with `#invite-back` instead,
"A provider at the password step"):
`denied` (at the provider), `failed` (its answer did not do),
`refused` (no user here for the account),
`noemail` (none found, and the provider sent no e-mail),
`unverified` (none found, and the e-mail, which an assignment waits for
or a user would have been created for, is not marked verified),
`group` (the account in none of the groups the provider admits)
or `disabled` (the user is disabled or has expired).
A refusal of a sign-in but `denied` counts as a failed sign-in of the address,
and is a `login_failed` line of the log,
beside a warning with the provider, the account and the reason.
A state is good once.

`POST /api/v1/login/oidc/finish` with `{"code": …}`,
and an optional `label` as `POST /api/v1/login`'s has,
trades the code for the session,
as `POST /api/v1/login` answers it, with `"provider"` its key;
from the address the callback came from, once.
The session's token so never sits in a URL, a history or a proxy's log.
The session has not passed a second factor, so one of a user who needs one is
limited ("Needing a second factor").

**Where the user switched it on** ("The second factor"), the finish asks the
second factor as a password sign-in does (AP SecondFactor v1.12, Block 24,
D104-C): in place of the session it answers a pending step for
`POST /api/v1/login/second` ("The second step"),
`"totp"` for the factor's code,
or after a reset of the factor `"setup_code"` for the one-time code,
followed by a new factor or `skip`,
and where that code also stands in place of a password, first by the
password's step ("Signing in with a one-time code").
The session it ends in is marked and carries `"provider"`.
It works where the password sign-in is off.
A sign-in by an API key is not touched.

### Users: /api/v1/users and /api/v1/users/{name}

A user added with a password or a one-time code, another's password set or
replaced by a code, a role beyond the user's,
a disabled user enabled and an end moved later or removed ask for the password
("The password asked again"); a user added without one asks a session alone.

`GET` and `POST /api/v1/users`; `GET`, `PUT` and `DELETE /api/v1/users/{name}`.
The users of the store (docs/store.md section 6), each with one role.
The routes need `users`;
a holder of `guests` reaches them for users whose role is a guest role
(its flag, `guest_role` in a user), regular ones,
or for a call through an integration that integration's own;
a holder of `integrations` for an integration's users,
whatever their role but `owner`; and a user reaches its own name (see below),
but never through an integration:
a call for an integration's user linked to a Massimo user has none of the rights
of that user's own name.
A call through an integration is one with its key
or with a key one of its users holds from before ("Acting for an integration's users",
below);
another integration's key reaches none of its users,
and a holder of `guests` that comes through no integration none of an integration's
(AP AccessEnds, D41-A4 and A5).
Every one answers `503` on a server without a store.

`GET /api/v1/users` lists the users by name, as `GET /api/v1/me` shows a user
(`guest_role` says whether its role carries the guest flag);
a holder of `users` or `passwords` sees every user,
any other caller the users it may change, as above, and itself (AP AccessEnds,
D45-A).
Each user carries `display`, how it is shown:
its `display_name`, else its `name`;
an integration's user ("Integrations", below) by the chain
`"<the integration's name> › <its display name>"`,
with `", as <login name>"` where it is linked to a Massimo user
(`"Home › Anna, as anna"`),
and `integration`, with the integration's `uuid`.
`display_name` stays as it is.
`second_factor` says whether the user has one ("The second factor", below),
`second_factor_required` whether it needs one ("Needing a second factor"),
`provider_2fa` whether its sign-in through a provider asks the factor too,
`has_provider` (absent where false) whether it has an account at a sign-in
provider, which tells a user who signs in through one from a user of keys
alone.
`password_changed_at` is when the password was last set,
one's own or another's;
it is absent for a user without a password
and for a password set before the server kept the date.
The move of a password to `auth_version` 2 at a sign-in ("The sign-in by
OPAQUE") leaves it, the password being the same.
`bound_by_maker` says that the user was made by a scoped user,
whose scope bounds its own (P4),
and `scoped` that the user has held a stay, or that a restore kept a guest
limited, and stays scoped where no stay remains (D56-A):
both are always present, `false` for a user that is neither.
Only an unscoped holder of `users` that outranks the user clears either,
by `PUT` with `"bound_by_maker": false` and/or `"scoped": false`
(AP Apartments v1.4, Block 9, part 9e):

- `bound_by_maker` cleared takes the copy of its maker's last scope with it
  (docs/store.md section 6), in one write;
  the user's own scope alone applies then, and it is unscoped where it has none;
  where that ends its scope, the users it made hold the copy of its last one (Q1);
- `scoped` cleared ends the user's scope where it has no stay row
  and its role is no guest role;
  where that ends its scope, the users it made hold the copy of its last one,
  as where it was removed;
- a clear of a flag the user does not have is no change:
  it asks no password, writes no audit line and wakes no stream;
- `true` is `400 user_flags_clear_only`, as is either field in a `POST`:
  a bound or a flag is never set by hand, the server sets them;
- a scoped caller, one without `users` and one that does not outrank the user
  is `403` as for any change of the user (`capability_required`, `role_beyond_yours`);
- the change asks for the password, as a role beyond the user's does,
  since it widens what the user reaches ("The password asked again");
  it is audited with `bound_by_maker` and `scoped` from `true` to `false`
  in its change line (`user.update`),
  and the running streams look at their scope again at once.

No route re-parents a bound user or gives it another maker.

**A scoped maker (AP Apartments v1.4, Block 9, part 9e; D36-A, D55-A).**
A scoped holder of `guests` manages the users it made alone,
those whose `invited_by` is its user (through an integration, the user it acts as):

- `GET /api/v1/users` lists those users and no other, not even its own;
- every `/api/v1/users/{name}/…` route it passes
  (the user's keys, its password, its second factor, its one-time code and its identities)
  answers for such a user only;
  for any other user it answers `404 user_unknown` with the body of a name that does not exist,
  so that no answer tells it whose account that is,
  and `POST …/register` takes such a name as one it may add;
  only that a name is taken is known to it, as `POST /api/v1/users` answers
  `409 user_exists` for a taken name;
- it may give a one-time code to a user it made
  (`POST …/{name}/second-factor/code`)
  and reset its second factor (`DELETE …/{name}/second-factor`),
  and to no other user,
  within the rank rule and a session that is not limited, as an unscoped manager does;
- it makes users through `POST /api/v1/users`, guest roles alone
  (`guest_roles` in `GET /api/v1/me`);
  a user made while it is scoped is bound by it (`bound_by_maker`),
  and the role `owner` is `403 role_owner_only`, the rank rule refusing first;
- a maker whose own chain of makers is 8 users long makes none:
  `400 scope_chain_too_deep` with `limit` 8,
  since the user would be born with the empty set;
  a chain that cannot be followed (a cycle) is the same;
  a maker that is removed makes none either
  (`401 token_wrong`, as a scope that cannot be read of a user that is gone).

An unscoped holder of `guests` still reaches every guest, as before.
The routes of this section are the `maker` mode's (AP Apartments v1.5,
Block 10, part 10e; "The route modes"), which refuses before the handlers narrow:

- a scoped principal without `guests` finds each of them, the three stay
  routes included, as `404`, the mux's own answer for a path no route serves,
  with `Cache-Control: no-store`; a session whose `guests` waits for its second
  factor (it is limited) still gets `403 capability_needs_2fa`;
- on its own name under `/users/{name}/…` (the case of the name does not
  matter; through an integration, the name of the user it acts as) it gets
  `404 user_unknown` with the body of a name no user has,
  and its own account is `/api/v1/me/profile`
  ("Your own profile"); the stay routes keep `400 stay_outside_yours`
  for its own name, as for every user it did not make.
  The three key routes on the own name are the exception
  ("Your own profile"), for a scoped principal with or without `guests`.

`POST /api/v1/users` creates one:

```json
{"name": "anna", "display_name": "Anna", "role": "operator", "password": "…"}
```

`name` is the login name, 1 to 254 of letters `a` to `z`, digits,
`.`, `_`, `-`, `@`, `+` and `'`, starting with a letter or a digit,
kept in lower case; a `+` in the `user=` of a query is written `%2B`.
The setting `auth.user_names` may ask a form besides
(`any`, the default, `email` or `email_mx`):
under `email` the name is an e-mail address,
ASCII with one `@` and a domain with a dot,
an international domain in its punycode form (`400 user_name_not_email`);
under `email_mx` the server also looks up, in DNS,
**the domain the caller gives**: an MX record is accepted, else an A or AAAA;
a null MX or a domain with neither is `400 user_name_no_mail_domain`
and is logged at info,
and DNS not answering within 3 seconds is `503 user_name_lookup_unanswered`
with `Retry-After`.
It goes to the server's own resolver, which may know internal names too
(`nas.local`, the hosts file).
The lookup is the last check before the user is written,
and the server makes at most 4 at a time, one at a time for one user,
and 30 a minute for one user
(beyond that the same `503`);
a resolver that runs past the 3 seconds keeps its place until it returns.
The setting is checked where a name is made: here, at `POST /api/v1/invitations`
for a guest that is made, by `massimo user add` and `user rename`,
and for a user a provider creates (the form alone, no lookup:
the provider has verified the mailbox); never at a sign-in,
and a name that exists already stays as it is.
The bootstrap `owner` and an integration's users are exempt.
A holder of `users` may not read the settings:
the users' answers carry `name_refused: true`
on a name the setting would refuse by its form, nothing looked up.
`role` is a role's key, `viewer` when absent;
`password` may be absent for a user that logs in with keys only,
or replaced by `record` and `ksf`, a password of version 2 (below),
or by `"one_time_code": true`;
`disabled` and, for a guest, `expires_at` (RFC 3339) as well.
A new `password` has 8 to 64 characters, counted in Unicode code points as sent,
not normalised;
outside that it is `400` with `password: at least 8 characters`
or `password: at most 64 characters`, and nothing is written.
Nor is it one of the commonest passwords:
the 10,000 seen most often in Have I Been Pwned's
[Pwned Passwords](https://haveibeenpwned.com/Passwords),
but those known to be shorter than 8 characters,
compared whole, as sent and lower-cased.
Such a password is `400` with `password: a common password`,
unless `server run -common-passwords=off` or `MASSIMO_COMMON_PASSWORDS=off`
turned that list off (`common_passwords` of `/healthz`);
`massimo user` follows the variable.
It is refused under `GODEBUG=fips140=only` too
([SHA-1 under `fips140=only`](admin/server.md#sha-1-under-fips140only)).
The server serves the list at `GET /ui/common-passwords.bin`, without a key:
the first 5 bytes of each one's SHA-1, sorted, with nothing between them.
The length is checked first, then the list, then the names.
Nor does it contain a name, whatever the case of either:
the user's login name and display name (in `PUT` the new one too),
each and each run of letters in them,
the server's name (the first label of its host's name),
the first label of the request's `Host` where it is no IP address and not `localhost`,
`massimo` and `maxcube`;
a name or a run of fewer than 4 letters is none.
Such a password is `400` with `password: contains the user's or the server's name`,
which names none of them, and nothing is written.
A `Host` that a reverse proxy rewrites, or a client sets,
only adds a word to the request's own check or takes one away:
it decides nothing else.
`massimo user` checks against the user's names and the host's name;
the web UI, which sends a `record`,
checks against the host it was opened by and, in the app,
the name the app gives the server, not the host's own name (docs/use/web-start.md).
A `record` is not checked: the server never sees the password in it,
so a client that registers by OPAQUE holds its users to the rule itself,
the list included.
A password set before the rule signs in as it is.
A `guests` holder creates guests only (`403` otherwise),
and a call through an integration none:
every user made here is a regular one.
The answer is `201` with the user; a name in use is `409`, a bad name,
an unknown role or an unknown field `400`,
too many password checks at once `503` with `Retry-After`, as for the login.
The name of a removed user can be used again,
for a new user in a row of its own,
which starts without the old one's preferences or history.

With `"one_time_code": true` the user gets a one-time code instead of a
password, and the answer holds it once, in `setup_code`, with
`setup_code_expires_at`; the user signs in with it and chooses a password
("Signing in with a one-time code").
Only a signed-in session creates such a user, and not a limited one
(`403 2fa_reset_session`, `2fa_full_session`);
the first owner needs a password.

On a server without regular users (an integration's do not count),
`POST /api/v1/users` creates the first owner:
open to a caller on the local network (loopback, a private range, link-local),
`role` `owner` (absent, or that) and a password or a record required,
`403` from anywhere else; `massimo user add` on the box is the other way.
The first owner is created once:
where two requests come at the same moment,
the server counts the regular users again as it writes the owner,
and the second is `409` with `the first owner exists already: sign in`;
its registration (below) kept nothing, so nothing is left of it.
Its answer holds `open_setup` where anything set up before it still works
(Authentication):
`integrations` (`uuid`, `name`), `providers` (`key`, `name`, `auto_create`),
`roles` (`key`, `name`), `capabilities_off`, `backup_keys` (`label`,
`fingerprint`) and `backup_targets` (`name`, `kind`, `host`),
each where it lists any.
From then on the server is in users mode (Authentication).

`GET /api/v1/users/{name}` is one user.
`PUT /api/v1/users/{name}` changes any of `display_name`, `role`, `disabled`,
`expires_at` (`null` clears it) and `password`;
absent fields stay, an unknown one is `400`,
and so is an `expires_at` that reads as the zero time (`0001-01-01T00:00:00Z`),
here and at `POST`, rather than clearing the end.
A user changes its own `display_name` and,
with `current_password` or a `proof` from the sign-in by OPAQUE,
its own `password` or `record` (a user with a second factor gives its `code`
beside `current_password`; a proof had it already);
a user with keys only (`has_password` false),
and a holder of `users`, set it without, and are asked for the password then,
the body's `proof` or a right `current_password` being the ask's proof too,
but while the server has never had a password or a provider's account (Authentication,
"The password asked again"; AP KeyLife v1.3, D35-A, D36-A);
one's own password removed (`"password": ""`) is not asked;
the rest needs `users` (`guests` for a guest it reaches, above),
a password `passwords` too,
each for a user the caller outranks ("Authentication"),
except that another regular user's password **removed** needs `users` alone
(below, "Key only");
a holder of `integrations` changes an integration's user's `display_name`,
`disabled` and `expires_at`, and removes it, whatever its role but `owner`,
and gives it a `role` it outranks within the integration's maximum,
any beyond it `403` (AP AccessEnds, D47-A, D48-A);
the answer is the user with its `may`, as the list gives it.
A refusal of an integration's rule says why:
`a call through an integration changes its own integration's users alone`,
`the user <name> is an integration's: its own integration, a holder of integrations or of users changes it`
to a holder of `guests` of no integration,
and `the role <key> lies beyond the maximum of its integration`.
A `password` is held to the rule of `POST`,
before anything of the request is written,
and for an integration's user it is `403` before that, whatever its length;
a password set by someone else ends the user's sessions, in the one write:
where they cannot be ended, the password stays as it was;
an empty password removes it.
Every password stored, one's own or another's, a plain one or a record,
also voids what was given or begun with the old one
("The sign-in by OPAQUE"):
its proofs, and the sign-ins still under way, which make no session.

**`end_others`** beside a user's **own** new `password` or `record`
ends the user's other sessions and API keys once the password is stored,
as the second factor's `end_others` does (below; AP ServerTrust v1.6, Block 18,
D70-A).
The calling token stays, a session or an API key,
and so do the key a calling session was made from and the settings file's key.
No sign-in under way with the old password makes a session past this:
one made before the password was stored is among those ended,
and none is made after it.
The answer is the user as above with `ended`, the ids of what ended
(`[]` where nothing else was there),
or with `end_failed` true in its place where the others could not be ended:
the new password stands then,
and the user signs in again
and revokes them in the list of its sessions and keys.
It is `400` on any other request, before anything of it is written:
another user's password or record, one's own password removed,
a request that sets none, and `POST /api/v1/users`.
`false` and absent end nothing.
It comes after the proofs the change asks for (`current_password` and `code`,
the ask), so a refused change ends nothing.
The box logs one line at info, `own password set, other sessions and keys
ended`, with the user, the count and the address, and no token.
The web page's My profile offers it as a box ticked by default
(`docs/use/web-account.md`);
the password step of a sign-in with a one-time code
(`POST /api/v1/login/second`) is no change from a session
and takes no `end_others`.

**Key only** is another regular user's password removed (`"password": ""`,
no `record`; AP Dropdowns v1.6, Block 17, D56-D):
the user is then one with keys only, and the removal takes the user's
**second factor with its recovery codes** (and what asks the factor at a
provider's sign-in) and a **pending one-time code** with the password, in one
step, so that it is done wholly or not at all; the user's sessions end and its
API keys stay.
It needs `users` and the rank rule, which neither `passwords` nor `guests`
give for it: a holder of `passwords` alone or of `guests` for a guest it reaches
is `403 capability_required` with `capability "users" required`, a user beyond
the caller's rank `403 role_beyond_yours` and an owner `403 user_owner_only`,
each before anything of the request is written, a `display_name` of the same
request included.
For a user who **has a second factor**, which it takes away, it needs what a
reset of the factor needs (below, "A reset"), by the same rule: a **session**
of a sign-in or made from a key, not limited; an API key used directly, one
switched to manage users, the settings file's key and a call through an
integration are `403 2fa_reset_session`, and a limited session is
`403 2fa_full_session`, each before anything is written.
For a user without a factor, a pending one-time code aside, a key does it as it
does a password removed.
It asks nothing, as a password removed never does;
the change line of the request, `user.update`, says what it took besides the
password, `second_factor` and `setup_code` from `true` to `false`;
where it takes a second factor, it writes the `second_factor_reset` warning
a reset writes ("One-time codes", below), with the signed-in user's name and
address (AP Dropdowns v1.7, Block 21, D64-A),
and the user is told, as of a reset;
a password alone or a pending code alone writes none.
Three removals are not Key only and take the password alone, as before: one's
own, an integration's user's (its holders, `passwords` and `integrations`, keep
their right to it, such a user having no factor and no code), and the command
line's (`massimo user passwd`).

A password of version 2 is set in two steps.
`POST /api/v1/users/{name}/register` with `{"request": "…"}`,
the client's registration request (32 bytes),
answers `{"response": "…", "ksf": "m=19456,t=2,p=1"}`;
nothing is kept.
The client finishes with the password and sends the record (192 bytes) as `record`,
with that `ksf`, in `POST /api/v1/users` or `PUT /api/v1/users/{name}`,
in place of `password`.
The registration is open to whoever may set the name's password,
or add a user of it:
the first owner from the local network on a server without users.
The record replaces a hash of version 1 and the user is of version 2;
a `password` set later makes it version 1 again.
A record that does not decode, or a `ksf` below the cost of
`m=19456,t=2,p=1` or above 256 MiB, 16 passes or 16 lanes, is `400`.
The last enabled owner without an end date cannot be disabled, demoted
or given an end date (`409`): an owner with one does not count,
nor does an integration's user, whatever its role.
A change made while another changes the same user is judged again on the row it writes;
a user changed more than once meanwhile is `409`, its fields not written.

`DELETE /api/v1/users/{name}` removes a user: its sessions and keys are revoked,
with the keys its keys made ("Tokens", below),
its preferences removed,
an integration's user's link ended,
and its row stays for the audit with its name,
which is free again (docs/store.md, migration 0024);
`{"ok": true, "name": "anna"}`.
The last enabled owner without an end date stays (`409`);
a user cannot remove itself.
An integration's own user, `<uuid>:`, which holds its key,
and its user `<uuid>:system` stay (`403`), for every caller:
`DELETE /api/v1/integrations/{uuid}` removes the integration itself and keeps both,
so that a request from the same installation can be attached to it ("Integrations",
below).
The user that holds the settings file's key, `MASSIMO_API_TOKEN`,
stays too (`409`), as the key's revoke is refused (below, "Tokens"):
the removal would revoke the key with the user's tokens,
and the next start would not add it back, its hash being taken;
the key is changed or removed in the settings file first (AP MobileApp v1.4,
D89-A).

#### The e-mail address

A user has one e-mail address, in two states (AP Mail v1.0, Block 6):
`email_pending` is an address set and not yet confirmed,
`email`, with `email_verified` true, the confirmed one, the account's address.
Only a confirmed address receives the server's mails;
an address that waits receives the mail with its link and nothing else.

- **Setting it.**
  `PUT /api/v1/users/{name}` (or `/api/v1/me/profile`) with `{"email": "user@example.org"}`,
  in a request of its own: beside `email` only `current_password`, `code` and `proof`
  are taken (`400 email_alone`).
  The address is one plain ASCII address (`400 mail_address_bad`), kept in lower case,
  of a mail domain of two labels or more (no `[…]`, no IP address),
  with a local part of at most 64 bytes without `%` and `!`.
  `POST /api/v1/users` takes no `email` (`400 email_alone`).
  The write keeps no command row, which would hold a hash of the address:
  a repeated `Idempotency-Key` runs it again.
  One's own is set with `current_password` or a proof,
  with the app's `code` for a user with a second factor,
  and never on a session's mark, however fresh;
  a session that has not given the factor its user needs sets none (`403 2fa_full_session`),
  and a user without a password none either (`403 email_needs_password`).
  Another user's is set by an unscoped caller that may set that user's password,
  asked for its own as any change that gives;
  a key switched to manage users is asked too.
  An integration's user has no address (`403 email_integration_user`).
- **Confirming it.**
  The address is stored as `email_pending` and mailed a link, good for 24 hours.
  The link is redeemed by `POST /api/v1/mail-links/redeem` with the purpose `verify`,
  with a full session of the user's own:
  not without one, not with another user's, the setter's among them,
  not with an API key or a session made from one;
  of a user who has a second factor, a session that has given it.
  The server checks again, in the write that confirms it,
  that the link's address is the one that waits.
  Nothing else confirms an address but a provider's verified one (below).
  A new address and a removal void the link before it and cancel its mail,
  in the same write.
  A mail sent again cancels the one that waits, and its link stands beside those mailed
  to the same address before: each works until one of them is used or it expires,
  so that asking again takes no link away.
  The address that waits set again by `PUT` is a mail sent again,
  a repeated `Idempotency-Key` among them.
- **Changing it.**
  While the new address waits, `email` stays as it is.
  Once the new one is confirmed, the one before receives security notices too for 7 days.
  Through further changes and removals within those 7 days
  the oldest address keeps its end,
  and an address that was the account's in between goes at once.
  A notice already queued to it is still sent: it tells of what happened while
  the address was the account's, which a later change must not suppress.
  Where the address before is confirmed again,
  the one it replaces becomes the address before, with 7 days of its own.
- **The address before.**
  It only receives the account's security notices, and the release mail (below).
  It never counts as the account's address:
  no reset and no other mail of the account's goes to it,
  and after a removal the account has no address.
- **Dropping the new address.**
  `{"drop_pending": "<address>"}`, proved as a change and sent instead of `email`,
  gives up the address that waits and leaves the confirmed one;
  where none is confirmed it is a removal.
  It names the address it drops:
  where another waits by now, or none, nothing is changed (`409 email_pending_changed`).
- **Removing it.**
  `{"email": ""}`, proved as a change: nothing waits any more, every link mailed to the
  user is void, the account has no address,
  and a confirmed one removed receives the security notices for 7 days more.
  An earlier address, removed or replaced, is shown as `email_kept`
  with `email_kept_until` for as long as it receives them.
  One set back to be confirmed again ("Confirm the addresses again")
  is both `email_pending` and `email_kept`,
  and has no `email_kept_until` until the account confirms another address
  or removes it: its 7 days start then.
  The removal is remembered: no provider fills an address in again
  until the user, or whoever may set it, sets one.
- **The mail.**
  The answer's `email_mail` says whether the mail was handed to the outbox (`sent`),
  or why not: `off` (the e-mail is off), `no_public_address` (no `https` public address
  for the link), `user_off` (the user is disabled or ended),
  `limited` (the account's limit),
  `failed` (it could not be queued, as with too many mails waiting).
  The address is stored either way.
  While an address waits and no mail can go to it, the user's `email_blocked` says why:
  `off`, `no_public_address` or `user_off`.
  `POST /api/v1/users/{name}/email/verify` mails a new link for the address that waits
  and answers `{"email_mail": …}` alone
  (`409 email_none_pending` where none waits); it asks for no password,
  and a limited session is refused (`403 2fa_full_session`).
  An address set and a mail sent again count together,
  3 an hour and 6 a day for one account (`429 email_verify_limit`,
  with `Retry-After` until the account has room again).
  An unconfirmed address gets at most 4 mails in 24 hours,
  over all accounts and kinds together,
  but for the security notices an account sends an address set back to be confirmed,
  which do not count for that account
  (docs/server.md, "Confirm the addresses again");
  an account that mailed it none within them is admitted once beyond the 4,
  up to 8 for the address.
  Any confirmation of the address, by a link or a provider,
  starts that count anew for every account.
  A mail held back by it is answered `sent` all the same,
  so that the answer never tells whether another account has the address;
  the page says the limit beside every address that waits.
- **Dropping the old address at once.**
  After each change or removal that leaves an old address,
  made by whatever way, the old address is mailed a `release` link,
  where the user is enabled, at most 2 a day.
  While mail is off, the server has no public `https` address
  or a limit holds the mail back, it stays due
  and goes once it can, until the old address's end.
  It lives until the old address's end, a later change replaces it,
  and it is redeemed by the user signed in.
  Redeemed, the old address receives nothing more;
  mails to it that already wait still go,
  and the time of the last change stays.
  A restore mails no such link.
- **Who is shown it.**
  The user itself, and a caller that may set it: `may.email` says so.
  For anyone else the three fields are absent;
  a scoped user is shown its own alone,
  and a session that has given no second factor none, its own among them,
  an identity's `email` and `addresses` included.
  The audit row of a change says that an address waits, was confirmed or was removed,
  never the address; the log shows it masked (`a***@example.org`),
  a linked account's too.
  A command row keeps no address either,
  so a repeated `Idempotency-Key` answers without the fields that hold one:
  `email`, `email_pending`, `email_kept`, `email_kept_until` and `email_blocked`
  of a user, `email` of an identity.
- **A provider's address.**
  At a sign-in through a provider whose `email_counts` is true (the default),
  an e-mail the provider says is verified fills an empty address, confirmed,
  and confirms the same one that waits; it never replaces an address.
  An address confirmed so stands on that linked account,
  and an action after which the account vouches no more says whether the address goes:

  | Action | Field | Absent |
  |---|---|---|
  | `DELETE …/identities/{id}` | `?remove_address=true` or `false` | true |
  | `POST …/identities/link/pending/{code}` | `?remove_address=…`, for the identity replaced | true |
  | `PUT /api/v1/providers/{key}`, `email_counts` false or another issuer or client id | `remove_addresses` in the body | false |
  | `DELETE /api/v1/providers/{key}` | `?remove_addresses=…` | false |

  Removed, the account's address is the address before,
  by the rule that the oldest keeps its end,
  and receives security notices alone for 7 days, with its release mail;
  the account then has no address, and no provider fills one in
  (where an address waits, that one stays and no such mark is set).
  No action removes the address before:
  where it stands on the identity, it keeps its 7 days, whatever the field says,
  so that the password alone cannot cut the oldest address off.
  Kept, the address counts as the user's own.
  No mailed link ever proved it, so it counts as confirmed from that moment:
  a password reset by mail to it waits 24 hours anew,
  and the notice of the keeping says so.
  Nothing changed, so no release link is mailed and its time stays.
  An identity's `addresses` in the list name the account's address
  where it stands on it,
  and a provider's `confirmed_addresses` counts those.
  Where an older binary unlinked an identity or removed a provider,
  and where a restore brings no identity for an address,
  the server removes the address at its start or in the restore;
  an address before keeps its time.
  Confirmed by a mailed link, the address is the user's own and stays.
  The same address set by the user waits for such a link,
  as `email_pending` beside `email`, and is mailed one;
  until it is redeemed, a sign-in at the provider does not end the wait,
  and the address stays the provider's.
  After a removal it fills and confirms nothing until an address is set again,
  which it then confirms where it is the same.
  It is taken once the sign-in's session is made.
  A user who has a second factor gets it only at a sign-in that asked for the factor
  (`PUT …/second-factor/provider`);
  a limited session, one that has not given the factor its user needs, takes none,
  and unlocking it later does not fetch the address.
- **Backups.**
  The addresses travel with the user. Links are never restored:
  a restored address that waits has no link, and `…/email/verify` mails a new one.

### Your own profile: /api/v1/me/profile

The routes of the caller's own account:
every route under `/api/v1/users/{name}/` but the user's `DELETE`, 24 in all,
with `/me/profile` in place of `/users/{name}`.
Since the route modes (AP Apartments v1.5, Block 10, part 10e),
a scoped user meets `/api/v1/users/{name}/…` as `404 user_unknown` for its own name;
a guest then changes its password, sets up a second factor,
links a provider or ends a session here.

Three routes are the exception (AP Apartments v1.6, Block 16, D69-A):
`GET` and `POST /api/v1/users/{name}/tokens`
and `DELETE /api/v1/users/{name}/tokens/{id}`
on a scoped user's own name run as their twins here,
with the same handlers, asks, refusals and audit rows.
The app makes, lists and revokes its keys by them,
so that an app installed before works for a scoped user too.
The name is compared as above, and is the only one:
another user's name answers as before.
A call through an integration, `PUT …/tokens/{id}`,
`POST …/tokens/{id}/rekey` and every other route on the own name
keep their `404`.

| Route | Its original |
|---|---|
| `GET`, `PUT /api/v1/me/profile` | `GET`, `PUT /api/v1/users/{name}` |
| `GET`, `POST /api/v1/me/profile/tokens` | `GET`, `POST …/users/{name}/tokens` |
| `PUT`, `DELETE /api/v1/me/profile/tokens/{id}` | `PUT`, `DELETE …/users/{name}/tokens/{id}` |
| `POST /api/v1/me/profile/tokens/{id}/rekey` | `POST …/users/{name}/tokens/{id}/rekey` |
| `POST /api/v1/me/profile/register` | `POST …/users/{name}/register` |
| `POST /api/v1/me/profile/email/verify` | `POST …/users/{name}/email/verify` |
| `GET`, `POST`, `PUT`, `DELETE /api/v1/me/profile/second-factor` | the same under `…/users/{name}/second-factor` |
| `POST /api/v1/me/profile/second-factor/recovery`, `…/code` | `POST …/users/{name}/second-factor/recovery`, `…/code` |
| `PUT /api/v1/me/profile/second-factor/provider` | `PUT …/users/{name}/second-factor/provider` |
| `GET`, `POST /api/v1/me/profile/identities` | `GET`, `POST …/users/{name}/identities` |
| `PUT`, `DELETE /api/v1/me/profile/identities/{id}` | `PUT`, `DELETE …/users/{name}/identities/{id}` |
| `POST /api/v1/me/profile/identities/link/{key}` | `POST …/users/{name}/identities/link/{key}` |
| `GET`, `POST`, `DELETE /api/v1/me/profile/identities/link/pending/{code}` | the same under `…/users/{name}/identities/link/pending/{code}` |

- **The name is the caller's.**
  The server sets it from the caller's user and calls the original's handler,
  so every narrowing the original does still applies:
  a guest cannot give itself a role or an end date,
  and what an own-name call to the original asks for, it asks for here
  (the table of "The password asked again" has a row for each write).
  The body of a call is the original's, and is read as the original reads it.
- **Who may call.**
  The routes need no capability, any signed-in user may;
  `x-capability: any` in the OpenAPI file.
  A caller that is no user of the store, and any call through an integration,
  are refused as a route of one's own account refuses them:
  `403 capability_required` naming `users`
  (through an integration the plain `403` of its own, "Authentication");
  an open server's caller is no user, and is refused so.
- **The same answers.**
  A twin answers the status and the code its original answers for the caller's own name,
  for a full session, a key used directly,
  a session that has not given its second factor, a viewer and a guest alike,
  and writes the same audit row and command row:
  the action of the original, the target `user:<name>` of the caller.
- `POST …/second-factor/code` answers `2fa_code_not_own` for the caller's own account,
  as its original does; it is here to keep the set whole.
- The prefix is `profile` because `/api/v1/me/second-factor` already exists
  and unlocks a session.
  The routes under `/api/v1/users/{name}/` stay for whoever may call them.

### Unlocking a session: POST /api/v1/me/second-factor

A limited session ("Needing a second factor") is unlocked by a code
(AP SecondFactor v1.12, Block 22):
`{"code": "…"}` marks the calling session.
It is a session's alone (`403 2fa_own_session` for an API key).

- A user **with a factor** gives the app's code or a recovery code,
  judged and counted as in "The second step":
  `403 2fa_code_wrong`, `2fa_codes_closed` after 30 wrong ones in a row,
  `2fa_factor_lost`, and the lockout.
  The answer is `{"ok": true}`.
- A user **without** one gives the one-time code
  (`403 2fa_setup_code_wrong`, counted against the code too).
  The code is spent and the **next one** made in its place, with the unlock,
  so that one code unlocks one session; the answer holds it, once:
  `{"ok": true, "setup_code": "abcde-fghij", "setup_code_expires_at": "…"}`.
  The user is told by a notification.

**In place of the password.**
A user who has no password and signs in with one-time codes answers the
password question with its current code (`way` `code`; D119-A):
`{"code": "…", "proof": true}`, with the app's code or a recovery code in
`factor_code` where the user has a factor
(`403 2fa_code_needed`, `2fa_code_wrong`).
The code is spent and the session marked as above,
and the answer holds the next code and a `proof` with its `expires_at`,
good once in `X-Massimo-Password-Proof`.
A user with a password, or a code that does not stand in place of one,
is `403 2fa_setup_code_wrong`, and nothing is spent.

A proof of the password given with a factor's code ("The password asked
again") marks the session that redeems it too.
The audit action is `second_factor.session`.

### The second factor: /api/v1/users/{name}/second-factor

A user's second factor, the codes of an authenticator app that a password
sign-in then asks for ("The second step"; AP SecondFactor v1.2).
A user turns it on and off itself;
whoever manages users can only take it away.

| Route | Who |
|---|---|
| `GET …/second-factor` | the user, and whoever sees the user |
| `POST …/second-factor`, `PUT …/second-factor` | the user alone, asked for the password |
| `DELETE …/second-factor` | the user, signed in and asked for the password; a signed-in whoever may set the user's password who outranks the user: `users`, `passwords`, `guests` for a guest it reaches |
| `POST …/second-factor/recovery` | the user alone, signed in and asked for the password |
| `PUT …/second-factor/provider` | the user alone, signed in and asked for the password |
| `POST …/second-factor/code` | a signed-in whoever may set the user's password who outranks the user, asked for the password; never the user; the same with `replaces_password` |

**"The user alone"** means a session or an API key of that user:
anyone else, a server without users included,
is `403 2fa_own_only`, and a call through an integration has none of the
rights of a user's own name.

`GET` answers `{"enabled": false}`, or

```json
{"enabled": true, "kind": "totp", "since": "2026-12-10T18:00:00Z", "recovery_left": 10}
```

with `"secret_lost": true` where the server cannot read the factor, which is
then reset only, and `"codes_closed": true` after 30 wrong codes in a row,
when a recovery code alone is taken.

**Turning it on** takes two requests.
`POST` makes a secret and stores nothing.
It asks for the password ("The password asked again"):
a session is not asked within 5 minutes of a password entered on it
or of its last ask (the window slides, to 30 minutes),
an API key used directly is asked every time.
The `PUT` with the first code asks nothing,
unless the user has another password by then:
then the current one is asked (`403 password_needed`),
and the secret waits for the request sent again.

Where the password is not enough it takes the user's **one-time code** too,
as `{"code": "abcde-fghij"}` (AP SecondFactor v1.12, Block 22):
where a code has been made for the user, or the user needs a factor.
Without it, `403 2fa_setup_code_needed`; with a wrong one,
`403 2fa_setup_code_wrong`, counted as at the sign-in.
No code is needed

- by a **session of a sign-in that is marked** ("Needing a second factor"):
  it has given a factor or a code; and
- by a user who **signs in only through a provider**, with no password, and
  for whom no code was ever made (D110-C): `setup_without_code` of
  `GET /api/v1/me` says so.
  Such a user takes no code for later either, or whoever holds the provider
  sign-in could unlock everything with it.
  A user whose password was removed, by themselves or another,
  does not count as signing in only through a provider.

An API key, and a session made from one, needs the code whatever its mark:
a key and the password must not tie a phone to the account.
The `PUT` spends the code as it stores the factor,
and is refused where the code was replaced meanwhile
(`403 2fa_setup_code_wrong`), or one was made that it should have taken
(`403 2fa_setup_code_needed`).
A code in place of the password stays for that.

```json
{"secret": "GEZD GNBV GY3T QOJQ GEZD GNBV GY3T QOJQ",
 "uri": "otpauth://totp/Massimo:anna@…?issuer=Massimo&secret=…",
 "qr": "data:image/svg+xml;base64,…",
 "expires_at": "…"}
```

`secret` is for typing into the app, `uri` is the link an app on the same
device opens, and `qr` is that link as a QR code, for an `<img>`.
The secret waits **10 minutes** in the server's memory; another `POST`
replaces it.

`PUT` with `{"code": "123456", "end_others": false}`, the app's first code,
stores the factor.
Only the session or key that asked for the secret may send it
(`409 2fa_enrol_not_started` for another, or after 10 minutes);
a wrong code is `403 2fa_code_wrong` and may be sent again.

```json
{"recovery_codes": ["abcde-fghij", "…"], "ended": [7, 9]}
```

The ten recovery codes are shown **once**.
With `end_others` true every other session and API key of the user ends,
`ended` naming them
(the key a calling session was made from stays, as does the settings file's);
should that fail after the factor was stored,
the answer has `end_failed` true in its place.
The calling session is marked as having passed the factor;
an API key used directly is not.

Proofs of the user's password given before are dropped,
and the user's other sessions are asked for the password again,
since neither came with a code.

**Turning it off, and new recovery codes**, take a **session** of the user's,
of a sign-in or made from a key, with the password entered on it in the last
5 minutes or its proof ("The password asked again"), as turning it on does,
and a **code of the factor** (AP SecondFactor v1.12, Block 16, D90-D).
A code entered on the session in the last 5 minutes serves;
else the request brings one, `{"code": "123456"}`,
the app's code or a recovery code.
Without either, `403 2fa_code_needed`.
A wrong one is `403 2fa_code_wrong`, counted against the factor and the
lockout and logged; no notification tells of it,
since it comes from the user's own session, asked for the password.

A code counts as entered

- at the second step of a sign-in, and with a proof of the password that was
  given with a code, once the session uses it;
- with the first code of a factor, in My profile or at the sign-in;
- with `current_password` and its code, and with `POST /api/v1/me/second-factor`
  and a code of the factor; and
- with a code in a request named here.

A password alone, a sign-in through a provider and a one-time code never
count.
`GET /api/v1/me` says until when it stands (`code_until`);
it is kept and forgotten as the password's mark is.
Within those 5 minutes a session sets a new factor up without a one-time code,
so that turning it off and on again needs none.
An API key used directly is `403 2fa_own_session`, with a proof too.

**Turning it off** is `DELETE`.
It answers `{"ok": true}`; the user's sessions and keys stay.
Every session loses its mark, the calling one too,
so that one of a user who needs a factor is limited from then on;
keys keep their mark.

**New recovery codes** are `POST …/second-factor/recovery`,
answered `{"recovery_codes": […]}`;
the old ones are gone.

A factor closed to codes after 30 wrong ones takes a recovery code here too.

**A reset** is `DELETE` of another user's factor, with no body.
It is for whoever may set the user's password (AP SecondFactor v1.20,
Block 31; AP Dropdowns D57-C): `users`, `passwords`, or `guests` for a guest it
reaches, with a role that outranks the user's,
a **session** of a sign-in or made from a key, and the password as above.
An API key used directly never resets a factor,
one switched to manage users neither (`403 2fa_reset_session`),
nor does a call through an integration, nor a limited session
(`403 2fa_full_session`).
It ends the user's sessions; its API keys stay,
unless the request has `?revoke_keys=1`:
they are then revoked, each with its sessions and the keys it made,
the settings file's key excepted.
It answers the one-time code the user then needs ("One-time codes"):

```json
{"ok": true, "setup_code": "abcde-fghij", "setup_code_expires_at": "…",
 "revoked": [{"id": 12, "label": "script"}]}
```

`revoked` is there with `revoke_keys=1`, each key of it a row of the audit;
should revoking fail after the factor was reset,
the answer has `revoke_failed` true in its place.
On the box, `massimo user totp <name> off` does the same,
with `-revoke-keys`.

#### One-time codes

A one-time code is ten letters and digits, shown as `xxxxx-xxxxx` and typed
in any form, good **once** and for **7 days** (AP SecondFactor v1.12,
Block 14), or for the `life` asked where it is made
(`POST /api/v1/users` with `one_time_code`, `POST …/second-factor/code` and
`POST /api/v1/invitations`; AP Apartments v1.6, D40-A):
seconds from 3600 (1 hour) to 2592000 (30 days),
`400 code_life_bad` otherwise, absent or `null` for 7 days.
A code never outlives its account: it ends with the user's `expires_at` where
that is sooner, under an hour too, and at no stay's end.
A user has one at most: a new one replaces it.
30 wrong codes in a row void it.
The server keeps only its MAC, and shows it in the one answer that made it:
no log, audit row, notification or later answer holds it.
A restore expires the codes it brings back.

A reset gives one, and `POST …/second-factor/code` makes one for another
user, with no body or with `life`, under the rules of a reset, which are those of setting
the user's password: `users`, `passwords`, or `guests` for a guest it reaches,
each with the rank rule (AP SecondFactor v1.20, Block 31).
Key only stays `users`' alone, since it takes the factor away
("Users", above):

```json
{"setup_code": "abcde-fghij", "setup_code_expires_at": "…"}
```

A user who has a second factor gets none (`409 2fa_exists`),
but one in place of the password.

With `{"replaces_password": true}` the code stands **in place of the
password** ("Signing in with a one-time code"), as a new user's does:
the password is removed and the user's sessions end, API keys staying.
It is for whoever may set that user's password,
a holder of `passwords` too, by a signed-in session that is not limited,
and never for oneself.
For a user whose role carries the guest flag the answer has `link`,
`link_bare`, `direct`, `direct_bare`, `direct_own_ca` and `qr` too
("Invitations").
A password set afterwards, which a manager still can (D111-B),
takes the code away; after a reset the sign-in goes on to ask it beside the
password.
A password removed, Key only ("Users", above), takes a pending code too, of
either kind, with the second factor.
On the box: `massimo user add <name> -code`,
`massimo user passwd <name> -code`.

After a reset the user's password signs in only with the code
("The second step"), until a factor is set up.
A code a manager made otherwise is not asked at the sign-in.
**Nobody makes their own** (`403 2fa_code_not_own`),
or a limited session would unlock itself with the password alone.
On the box, `massimo user totp <name> code` makes one for any user,
the only owner included.
A user's view in "Users" has `setup_code_expires_at` while the code is good,
and `setup_code_at_sign_in` after a reset.

A reset (`resetSecondFactor`), `massimo user totp <name> off` and Key only
where it takes a factor each write a `second_factor_reset` warning into the
log, an open alert for a holder of `audit` ("GET /api/v1/log/alerts"):
the user is told of it by `factor_resets` of `GET /api/v1/me`,
and it stays open until someone who may settles it
("GET /api/v1/log/alerts"),
which the user's setting a factor up does not
(AP SecondFactor v1.20, Block 32, Dropdowns.D59-A).
Making a one-time code (`POST …/second-factor/code`) writes none.
A user who lost the phone signs in with a recovery code, or has the factor
reset.

Each change is a line of the log (`second_factor.on`, `.off`, `.reset`,
`.renew`, `.code`) and a notification `second_factor` to that user.
A reset ends the sessions and with them what they subscribed to push;
those subscriptions are read before it and told of it once it has happened,
as the user's API keys' are (AP SecondFactor, D88-A).
No answer of these routes is kept for an `Idempotency-Key`:
a retry is a new request.

**Asked at the sign-in through a provider too**
(AP SecondFactor v1.12, Block 24, D104-C):
`PUT …/second-factor/provider` with `{"required": true, "code": "123456"}`
switches it on, `{"required": false}` off;
off takes a code as turning the factor off does, in `code` or one entered in
the last 5 minutes, where the user has a factor;
`200` with `{"ok": true, "required": …}`.
It is off at first, and the user's own: from a signed-in session of the user
(`403 2fa_own_only`, `403 2fa_own_session` for an API key),
asked for the password both ways.
On takes a factor (`404 2fa_none`) and the app's code or a recovery code in
the request (`403 2fa_code_needed` without, `2fa_code_wrong` for a wrong one,
counted as to unlock a session); the code marks the session.
So whoever holds the provider's account alone does not switch it, either
way.
A reset of the factor keeps it, and the sign-in then asks the one-time code;
turning the factor off switches it off.
The user and `GET /api/v1/me` say `provider_2fa`.
The audit action is `second_factor.provider`.

### Tokens: /api/v1/users/{name}/tokens

`GET` and `POST /api/v1/users/{name}/tokens`;
`PUT` and `DELETE /api/v1/users/{name}/tokens/{id}`;
`POST /api/v1/users/{name}/tokens/{id}/rekey`.
A user's sessions and API keys, as `GET /api/v1/me` shows the one presented;
the same rules of access as the user.

`GET` lists the live ones, oldest first, without their secrets:
a key not revoked, ended or not, and a session not revoked, not past its end,
and, made from a key, only while the key lives;
the key that is the settings file's `MASSIMO_API_TOKEN` carries `"from_settings": true`,
found by the hash of the file's token, not by its label (AP MobileApp v1.4,
D86-A);
a key made with another key as the bearer carries that key's id as `made_by`,
absent for every other token.
`POST` with `{"label": "Loxone"}` creates an API key and answers `201` with the key once;
`"expires_at"` beside the label gives it an end date (below),
an RFC 3339 time in the future, `null` or absent for none,
one that has passed or is no time `400`, and no key made;
`"idle_exempt": true` keeps it from the idle limit (below),
from who manages the user alone (`403` for anyone else);
`"allowed_from"` holds it to a list of addresses and ranges (below),
and `"manages_users": true` switches such a key to manage users (below);
an integration's user gets none (`403`, "Acting for an integration's users").

**A key needs the second factor** (AP SecondFactor v1.2, Block 5;
D70-A, D77-A).
Where the caller has one ("The second factor"), or needs one
("Needing a second factor"),
the token that asks must have passed it, else `403` `2fa_needed_for_key`,
and no key is made; a password's proof does not help.
It has passed it as a session of a sign-in that gave a code,
as the session that turned the factor on,
as a key made by such a token, by `massimo user token`
or by the settings file, and as a session made from such a key.
A session and a key from before the factor was turned on have not:
signed in again with the code, the user makes its keys.
The rule is the caller's, whoever the key is for:
who manages users needs its own factor, not the other user's.
The key made has passed it where the token that made it had.

A key made asks for the password of a session not marked,
and one kept from the idle limit of every bearer, an API key used directly too
(Authentication, "The password asked again"; AP KeyLife v1.3, D21-A):
The request's own session or key is checked again as the key is written,
and as a key's life or secret is (below):
one that ended since the request was let in writes nothing, `401`,
as the same request would be answered now:

```json
{"token": "…", "id": 4, "kind": "api", "label": "Loxone", "created_at": "…"}
```

The key is kept nowhere but in this answer:
the command of the request keeps the answer without `token`,
and a retry with its `Idempotency-Key` answers `201` without it too.

`DELETE …/tokens/{id}` revokes a session or a key by the `id` of the list,
`{"ok": true, "id": 4, "heirs": [7, 9]}`;
a token of another user is `404`.
The settings file's key is `409`, as `DELETE /api/v1/me/token` answers it:
it is changed or removed in the settings file,
since the next start would not add it back, its hash being taken.
A session made from a key (`POST /api/v1/login/key`) carries the key's id as `key_id`;
revoking the key revokes that session with it, and the key's end ends it.

A key made by a `POST` whose bearer is an API key is that key's heir (AP KeyLife v1.0,
Block 2, D5-A), whichever user it is made for: `made_by` names the key.
A key made by a session is no heir,
a session of a sign-in or one made from a key by `POST /api/v1/login/key`,
nor is one made by `massimo user token`, by the settings file's bootstrap
or at an integration's collection of its key;
a key put into the settings file loses its maker at the next reading of the file.
A `POST` whose bearer key was revoked or ended after the request was let in
makes no key and is `401` with `token_wrong`.
A revoke takes the heirs, and theirs, with their sessions:
`DELETE …/tokens/{id}`, `DELETE /api/v1/me/token`,
a revoke by the key's code (`POST /api/v1/tokens/revoke`), a user's removal,
and the bootstrap's revoke of a key that is no longer the settings file's.
The answers of the two `DELETE`s name them in `heirs`, by id, `[]` for none,
and so do their log lines and their change lines (in the `subject`);
a revoke by code, whose answer is `204`,
names them in its log line and its change line,
and a removal's and the bootstrap's log lines say them too.
The settings file's key is never an heir, nor are the keys it made:
the revoke of the key that made it and its maker's user's removal pass over it,
as its own revoke is `409`.
A key's end takes none: an heir lives past it, and only a revoke reaches it.
A token revokes itself the same way, as its own bearer:
a key with `DELETE …/tokens/{id}` and its own id,
or any token with `DELETE /api/v1/me/token`,
which needs neither the name nor the id;
a session ends itself with `POST /api/v1/logout`.

An API key unused for the days of the setting `auth.key_idle_days` (GET and PUT
/api/v1/settings; off by default) ends (AP KeyLife v1.0, Block 3),
and its session with it: the idle clock is the key's last use,
a use of its session included, or its making where it was never used,
or its last new secret where that came later (AP KeyLife, D12-A, D16-A),
so a phone that signs in by fingerprint and uses its session keeps its key.
An ended key and its session are refused as ended tokens,
which do not count toward the lockout (Authentication);
nothing is written when a key ends, so it lives again,
its session with it while the session's own 30 days last,
where the limit is raised or turned off, the key kept from it,
or its end date moved later or removed (D6-A);
its use never brings it back, since it is refused before its use is written,
nor writes the hash of its revoke code (`POST /api/v1/tokens/revoke`).
An end is no revoke: a revoke still reaches an ended key,
by its id or by its code, its heirs with it.
The list shows each key's life: `idle_exempt`,
true for a key kept from the limit and always for the settings file's key,
which the limit passes over (D3-A); `idle_ends_at`, when it ends unused,
absent where the limit is off or the key is kept from it;
and for a key that has ended `ended`, `idle`, or `expired` past its end date,
listed to be revoked.
For a key that took a new secret the list shows `secret_at`, when,
and where the audit still has its `token.rekey` row (kept `audit.keep_days`),
`secret_by`, the name of who gave it (the user, or whoever manages the user),
and `secret_from`, the address it came from (AP MobileApp, D143-A);
the list is the user's and the manager's alone, and so are these facts,
and a key that never took a new secret has none of them.
`PUT …/tokens/{id}` with `{"idle_exempt": true}` keeps a key from the limit,
`false` holds it to it again, for who manages the key's user alone (`users`,
or `guests` for a guest it reaches, within the rank rule: D7-A),
the key's own user not, unless it manages itself;
it answers the key as the list shows it, and is audited as `token.update`,
its change line from and to.
A body without `idle_exempt`, `expires_at`, `allowed_from` or `manages_users`,
or with another field, is `400`,
a session `400`,
an integration's key kept from the limit `400` (it is always held to it,
and its integration registers again once it ended),
the settings file's key `409`, a token of another user `404`.
Every `PUT …/tokens/{id}` asks for the password, a shorter end included,
of every bearer, the key itself and a session made from it among them,
which so change that key's life with the password alone (Authentication,
"The password asked again"; AP KeyLife v1.3, D18-C, D39-A);
a refusal of the rules above comes before the ask.

What binding a key and its sessions covers:
a key, and a session made from it, changes a key's life,
its own included, and gives one a new secret, with the password alone,
and sets its own user's password or confirms a link to a provider with it too;
every other change that gives access asks the same ("The password asked again").
What it leaves open is what D22-A leaves free:
a key used directly makes a key, and a user without a password or an account
at a provider, unasked (D21-A), the keys so made going with the key's revoke;
and a key switched to manage users (below) passes the rows its table marks S.

An API key may take an end date (AP KeyLife v1.0, Block 4; AP MobileApp, D75),
at its `POST` or later with `PUT …/tokens/{id}` and
`{"expires_at": "2026-12-24T18:00:00Z"}`, which sets or moves it,
or `{"expires_at": null}`, which removes it;
the list shows it as the key's `expires_at`, absent for none.
At its end date the key ends, its session with it,
refused as ended tokens that do not count toward the lockout,
and is listed with `ended` `expired`, to be revoked;
an end is no revoke, so the keys it made live on (D5-A).
Nothing is written when it ends (D6-A):
moved later or removed, the key lives again,
its session with it while the session's own 30 days last.
The key's user, signed in or with another of its keys,
sets an end date on a key without one or moves it earlier;
who manages the user (`users`, or `guests` for a guest it reaches,
within the rank rule) also moves it later or removes it,
judged against the end as it stands, whoever set it,
and anyone else is `403` (`key_end_later`, D10-A),
so that a key's user cannot undo an end that who manages it chose;
an integration's key's that of a holder of `users` or `integrations`,
on its row in the integration's user's panel;
the integration registers again once its key ended.
A time that has passed, or now, is `400` and changes nothing:
a key ends now by its revoke;
so is one that reads as the zero time (`0001-01-01T00:00:00Z`),
which is neither an end date nor none, here as for a user's `expires_at`.
It asks for the password as every `PUT …/tokens/{id}` does (above).
The settings file's key takes none (`409`, D3-A), in any state of it:
an ended one would lock the owner out,
since the bootstrap adds it back only where its hash is unknown.
A key that becomes the settings file's loses its end date at the bootstrap,
and the file's key never ends by one, whatever its row holds.
The bearer that very key, or a session made from it, moves that key's end
date with the password alone (D4-A, D39-A).
A user or a key with no right to the user is `403`, as for its other fields.
The change is audited as `token.update`,
its change line from and to (`null` for none).

An API key may be held to the addresses it is used from (AP KeyLife v1.3,
Block 11; D25-A, D44-A):
`"allowed_from": ["192.0.2.10", "2001:db8::/64"]` at its `POST`,
or later with `PUT …/tokens/{id}`, which sets the list or, with `[]`, clears it,
so that the key is let in from anywhere again;
the list shows it as the key's `allowed_from`,
each entry a CIDR range (an address alone as `/32` or `/128`), absent for none.
An entry is an IPv4 or IPv6 address or a CIDR range without a zone,
at most 32 of them; one that is neither is `400` `key_from_bad`,
a range of every address (`/0`) and more entries `400`.
The key is checked at every request against the client's address as the server reads it,
the client a trusted proxy names (Authentication):
from an address in none of its ranges it is `401` `token_wrong`, as a token
that ended is (AP MobileApp v1.7, D150-F; v0.18.0-alpha.1 answered `403`
`key_address_refused`, a code that is gone),
which counts toward no lockout and writes no use,
logged as a warning with the key's id and the address,
and written on the key's row as `refused_from` and `refused_at`,
at most once a minute per key;
and so is a request forwarded (`X-Forwarded-For`,
`Forwarded`) through a peer that is no trusted proxy, wherever it came from,
as the open server's check of the local network refuses one,
and a request through a trusted proxy whose `X-Real-IP` names another client
than its `X-Forwarded-For`, that client being no trusted proxy itself:
a proxy that writes `X-Real-IP` alone and passes the client's own
`X-Forwarded-For` on lets the client pick its address,
so the key takes neither (docs/reverse-proxy.md).
A session made from the key (`POST /api/v1/login/key`) is held to the key's list,
as it stands at each request: a list narrowed refuses it at once.
A key made by a key held to a list, or by its session,
takes that list where its `POST` names none,
and one it names must lie within it (`403` `key_from_wider`),
so that no key a limited key makes at its `POST` is let in from further;
a later `PUT` of its `allowed_from`, which asks for the password, may widen it.
The keys so made keep their own list afterwards,
a later change of the maker's not reaching them.
An event stream opened by a key held to a list ends at its next keep-alive
once its address is no longer in the list,
and a stream ticket taken at an allowed address opens no stream from another.
Setting or clearing the list asks for the password as every `PUT …/tokens/{id}` does;
the settings file's key takes none (`409`).
An integration's key takes the address of its request where its approval says so
("Integrations").

The list holds a key to where it is used; what it does not do:
a host at an allowed address that is itself compromised uses the key as it may;
a reverse proxy in front of the server must be one of its trusted proxies
(`-trusted-proxies`, `MASSIMO_TRUSTED_PROXIES`, none by default),
or every request it forwards is refused for a key held to a list;
a proxy or port forward that adds no header is itself the address the server sees,
so the list must name it;
an address that DHCP hands out anew locks the key out until the list follows it;
an IPv6 host often changes its address within its /64,
which the list then names;
the push deliveries of the key's user's subscriptions go where they were registered,
not held by the list; and it is not meant for the phone app's key,
which moves between networks and, bound to its phone, holds no list at all
("A key bound to its phone").

A key held to addresses may carry a switch by which, used directly,
it manages other users without the password (AP KeyLife v1.3, Block 12; D26-A,
D45-A): `"manages_users": true` at its `POST` or with `PUT …/tokens/{id}`,
`false` turning it off; the list shows it as the key's `manages_users`,
absent for off.
So switched, the key adds users with a password,
sets other users' passwords and gives them roles beyond their own unasked,
the rows marked S in "The password asked again";
its user's rights and the rank rule still bound it as any caller.
The switch stays on through later changes of its user's role:
a user given a wider role, owner included, has a switched key that does more
until the switch is turned off or the key revoked.
Everything else stays the password's:
its own user's password and sign-in, a user enabled again, a later end,
identities, sign-in providers, roles and capabilities, integrations,
any key's list, switch, secret and life, and the server's backups.
A session made from the key is asked as any,
and a key the key makes does not take the switch.
Setting it asks for the password, at `POST` as at `PUT`, of every bearer;
a key without `allowed_from` takes no switch,
and a list removed while it is on is refused,
both `400` `key_switch_needs_from`, judged on the key as it is written.
Whoever controls an allowed address can use the key
to make a sign-in that works from anywhere:
a password set for a user it may manage, or a user it adds.
So give a script its own user with a narrow role,
such as one with `guests` alone, which manages nothing but guests,
rather than switching a key of an owner's.

**A key bound to its phone** (AP MobileApp v1.7, Block 22; D147-E, D150-F,
D151-D, D152-C, D156-C, D161-C; the feature `key_proof` of `GET /healthz`).
The phone app keeps a login with an API key, and gives the key a key pair of its
own in the phone's Keystore, EC P-256, whose private key never leaves the phone.
`"bind_key": "<SPKI>"` at `POST …/tokens`, the phone's public key as an SPKI
in base64url, binds the key to it; the server keeps that public key alone,
and the key's view shows `bound: true`.
A key that is bound, and a session made from it (`POST /api/v1/login/key`),
answer a request only with the phone's signature in a header:

```
X-Massimo-Key-Proof: t=<server time>, d=<correction>, w=<window>, s=<signature>
```

The phone signs by the server's clock, not its own (D161-C), which may be any
amount off: every answer of the server carries its `Date` header, the errors
and `clock_off` included, and the app keeps the difference between that and
its own clock, correcting its estimate of the server's time with each answer.
The app takes the `Date` of `https://` answers alone, since a plain one can be
forged: an `http://` address is read by what was learnt at the same server's
`https://` address, else by the phone's own clock, and no `clock_off` there is
corrected from its `Date` (docs/app.md, "The server's clock").
`t` is the Unix time in seconds of the server's clock as the phone estimates
it, and `d` the correction it applied, its own clock less the server's in
signed seconds (optional; the server only logs it, in the warning of a
refusal or at debug level, for diagnosis).
`t` and `d` are not signed and go fresh with every request.
`w` is the 30-second window the phone signs, the window of `t` less 30 s
(`floor((t - 30) / 30)`), and `s` the signature in base64url, ES256: ECDSA
over P-256 and SHA-256, the signature in DER, over the text

```
"massimo key proof v1\n" ‖ purpose ‖ "\n" ‖ window ‖ "\n" ‖ key id
```

with the window as decimal text, no line feed after the key id,
and the purpose `request` for every request, the key id that of the key,
a session's being its key's.
The time is not in the text, since one signature serves its whole window:
the app signs once per window and sends it with each request.
The server takes the windows `cur - 2` to `cur`, where `cur` is
`floor(now / 30)` of its own clock, so that a phone whose estimate is within
30 s of the server's time is taken at every moment of the window it reuses,
and a signature lives 90 s at most; it checks one signature per key
and window, keeping it in memory; an older window, a later one,
another key's signature or none is `401` `token_wrong`,
counted toward no lockout, and written on the key's row as `refused_from`
and `refused_at`, at most once a minute per key, with a warning in the log.
It tells a thief nothing about whether the key lives, and nothing depends on
the client's address.
The header is the proof of every request, with one exception: a ticket for
the event stream (`POST …/events/ticket`) is taken by a request that carries
it, and the ticket, single-use and good for a minute, opens the stream
without it, since the page's `EventSource` sends no header; the deprecated
`?token=` of a bound key or session is refused, for it carries none.
A header whose `t` is more than 30 s from the server's time is `401`
`clock_off`, naming the offset in seconds with its sign (`t` less the
server's time, so what is left after the phone's correction), before the
token is read, so for an unknown token too; it counts toward no lockout,
since no token was checked.
The app corrects its estimate from the `Date` of the refusal and retries
once; a second `clock_off` it shows its user.
`t`, `w` and the signature are digits and base64url alone, with no sign and no
leading zero; `d` alone may carry a minus sign.
A header that does not read counts as none.
Within its window a signature is taken again, by design: no nonce is kept.
`internal/server/testdata/keyproof_vector.json` holds a public key, the text
of a proof and a valid signature of it, with the edge seconds of a window,
which the server's and the app's tests both read.

The key is made with one proof of purpose `make`, in the body of the `POST`
that carries `bind_key`, as `"bind_proof": "t=…, d=…, w=…, s=…"` in the
header's form with the same text and window rule, its key id `0` since the
key has none yet.
The header `X-Massimo-Key-Proof` of that request stays the caller's own proof,
which a bound key or session that makes a bound key sends as on any request:
the two never share a field.
The `bind_proof`'s time is judged as a request's: more than 30 s off is `401`
`clock_off`, before the proof is checked, so that the app corrects itself from
the refusal's `Date` and tries again.
A `bind_key` that is no P-256 public key, or a `bind_proof` that is missing,
of another window or does not match it, is `400` `key_bind_bad`.
A bound key holds no list and no switch, and takes no new secret:
`bind_key` beside `allowed_from` or `manages_users`, whatever their value,
an empty list and `false` included (`null` is as absent),
or beside the list a bearer held to addresses would give the key,
is `400` `key_bind_list`; `PUT …/tokens/{id}` with `allowed_from` or
`manages_users`, and `POST …/tokens/{id}/rekey`, are `409` `key_bound`.
A bound key used itself makes no key: `POST /api/v1/users/{name}/tokens`
with it as bearer is `409` `key_bound`, whatever the body, so that a copy
of it and one signature make no bearer that needs no phone;
the app makes its keys with a session.
Its end date and its exclusion from the idle limit change as any key's.
The phone renews its key by keeping its login anew.
The key's view, in the list and in the answers of `POST`, adds `bound`,
and `refused_from` and `refused_at` once a request of the key or of its
session was refused, whether for a signature or for an address outside a list.
A server taken back to a version before migration 0200 takes a bound key as a
bearer until it is updated again.

`POST …/tokens/{id}/rekey`, with no body, gives a live API key a new secret
(AP KeyLife v1.0, Block 5; AP MobileApp, D76-A, D81-A),
the way back to a key whose secret is lost, since none is shown again,
and the way to refuse whatever holds the key's secret now without making another key.
The keys made with the key (its heirs, `made_by`) stay:
for a secret that may have leaked, Revoke ends a key and the keys made with it.
It answers `200` as `POST` answers `201`, the new secret shown once,
the command keeping the answer without `token`
and a retry with its `Idempotency-Key` answering without it and giving no other:

```json
{"token": "…", "id": 4, "kind": "api", "label": "Loxone", "created_at": "…"}
```

A new secret needs the second factor as a new key does
(`403` `2fa_needed_for_key`, above; D77-A),
the key itself among the callers.
The key then counts as having passed it where the token that asked had,
and no longer where it had not.

The key keeps its row: its id, label, making, last use, end date,
exclusion from the idle limit, maker and heirs stay.
The new secret counts as a use for the idle limit (AP KeyLife, D12-A, D16-A):
the idle clock starts again from it, and the list's `idle_ends_at`,
and that of `GET /api/v1/me` for the key, is the limit's days after it,
while its last use and that use's address stay what the key's uses were.
Its revoke code is the new secret's (`POST /api/v1/tokens/revoke`),
which ends the key and its heirs;
the old secret's code ends nothing (`204`), and the key lives on.
The old secret is answered `401` as a token that ended,
which counts toward no lockout (Authentication);
an event stream opened with it, or with a ticket taken with it,
ends at its next keep-alive,
and such a ticket redeemed after the new secret opens none (`401`),
and a request let in with it just before the new secret
makes no session (`POST /api/v1/login/key`) and no key (`POST …/tokens`) after it,
answered `401`;
every session of the key ends, with what it subscribed to push,
and so does what the key itself subscribed to push.
The key's user may, signed in or with another of its keys,
and so may who manages the user; a key kept from the idle limit,
who manages the user alone (`403`, `new_secret_kept`, D10-A),
since its user could else hand on a key that a manager chose to keep;
the bearer that very key, or a session made from it, with the password alone:
every new secret asks for it, of every bearer (Authentication,
"The password asked again"; AP KeyLife v1.3, D39-A).
A session is `400`;
the settings file's key `409`,
since the next start would not add the file's token back, its hash being taken;
an integration's key `403`:
the integration learns its key by its approval's code alone,
and registers again once it is revoked;
a key that has ended, by its end date or unused, `409`:
it takes one once it lives again (D6-A);
a key bound to its phone `409`, `key_bound`:
a new secret would go to someone without the phone's private key;
a token of another user, or one revoked, `404`.
It is audited as `token.rekey`, with a change line naming the key,
and logged, neither with a secret.
In the app, a key given a new secret elsewhere ends the login by fingerprint
at its next use, as a revoked one does (docs/app.md).

### Identities: /api/v1/users/{name}/identities

An account assigned or changed asks for the password ("The password asked again"),
but while the server has never had a way in; a removal never does.

`GET` and `POST /api/v1/users/{name}/identities`;
`DELETE /api/v1/users/{name}/identities/{id}`.
A user's identities at the OpenID Connect providers
("Sign-in through OpenID Connect" above),
with the rules of access of the users routes:
`users`, `guests` for a guest's it reaches,
or `integrations` for an integration's user's, to list and remove alone
("Acting for an integration's users", "No way in of its own");
a user lists its own, removes its own and links its own,
but assigns and changes none.

`GET` lists them by provider:
`[{"id": 3, "provider": "cloud", "email": "anna@example.com", "subject": "anna",
"bound": true, "created_at": …, "bound_at": …, "last_used_at": …}]`;
`subject` is the user id at the provider, empty until bound.
`POST` with `{"provider": "cloud", "email": "anna@example.com"}` assigns the e-mail,
a pre-link that the first sign-in with it binds, `201` with the identity;
with `{"provider": "cloud", "subject": "anna"}` instead it assigns the user id there,
bound at once, which needs no e-mail from the provider
(Nextcloud's user id is the login name;
Google's a number, which its sign-in shows nowhere);
an e-mail that already waits at the provider,
or a user id another identity there has, is `409`,
an unknown provider `404`, a bad e-mail or both or neither of the two `400`.
`GET` answers too what the provider said of the account at the last sign-in or link:
`name`, `username` (`preferred_username`) and `groups`.
`PUT …/identities/{id}` with `{"email": …}` or `{"subject": …}` changes one no
sign-in used, the e-mail making it a waiting one, the user id a bound one;
one a sign-in used is `409`: it is removed and assigned again.
`DELETE` removes one: no sign-in finds the user by it any more.
A user removing its own last way in,
a bound identity where it has no password and no other bound one, is `409`.
Where an address of the user was verified by that identity's provider,
it goes with the identity ("The e-mail address", above),
and the removal asks what a removal of the address asks:
one's own with the password
(`password_needed`, or `email_needs_password` for a user without one),
another's by a caller who may set it, asked as any change that gives;
a session that still owes its second factor makes neither.
A link confirmed in place of that identity asks the same.

A link of one's own that could give the account its first address
asks for the password itself, never a session's mark:
a confirmed link, an identity assigned to oneself or changed on one,
at a provider whose `email_counts` is true,
where the account has no address, waits for none and has removed none,
and the user has a password.
The next sign-in through that account would set the address.

`POST /api/v1/users/{name}/identities/link/{key}` with `{"redirect": …}`,
the user's own only (`403` for another's),
starts a sign-in at the provider as `POST /api/v1/login/oidc/{key}` does,
whose callback keeps the account as a pending link instead of signing in,
and sends the browser back with `#oidc-link-confirm=<code>`;
`#oidc-link-error=taken` where another user has the account,
`#oidc-link-error=group` where it is in none of the groups the provider admits,
`#oidc-link-error=failed` where the provider's answer did not do.
No session is made, and nothing counts against the address.

`GET /api/v1/users/{name}/identities/link/pending/{code}` shows the pending link
before anything is stored: `provider`, `provider_name`, the account's `subject`,
`email`, `name`, `username` and `groups`,
and `replaces`, the user's identities at the provider the link would replace.
`POST` on it stores the link, replacing those, and answers the identity,
and asks for the password once the server has had a password or a provider's
account (Authentication, "The password asked again"; AP KeyLife v1.3, D36-A);
`DELETE` drops it.
A pending link is the user's own (`403` for another's),
from the address that started it, for ten minutes and once;
an unknown, used or old code is `404`, and a restart drops it.

### Apartments: /api/v1/apartments

An apartment is a name and a short key, with the rooms that belong to it and the
users that stay in it (AP Apartments, Block 4; `docs/store.md`, migration 0402).
Every route needs `apartments`, which only `owner` has by default; it is in
no integration's ceiling.
`{id}` is the apartment's key or its `uid`.

`GET /api/v1/apartments` lists the apartments by key, each with its `rooms`,
`rooms_lost`, and the number of its `current_stays` and `coming_stays`.
Every answer, the list's and the single one's, also carries what a holder of
`apartments` without `read` could not ask elsewhere: each room's `name` on its
Cube (empty for a lost room and for a Cube that is not connected now),
its `time_zone`, the zone its stays' local dates are read in, and `time_zone_source`
(`apartment` or `server`); the page reads the rooms' names and the zone from them, and
asks neither the Cubes nor the system.
`POST` adds one (`key` needed: 1 to 32 of lower-case letters, digits, `_` and `-`,
starting with a letter, unique among the apartments not removed; `name` up to 100 bytes;
`time_zone` optional, see "The zone");
the key `events` is reserved (`400 apartment_key_reserved`, in `POST` and in a
`PUT` that changes a key to it; an apartment that has it already keeps it);
`GET …/{id}` answers one with its `stays`, past ones too, by their start;
`PUT …/{id}` changes `key`, `name` and `time_zone`, a field left out staying;
`DELETE …/{id}` removes it: a tombstone, its key free again,
its stays kept with their dates.

```json
{"uid": "0196…", "key": "casa", "name": "Casa",
 "rooms": [{"room_uid": "0196…", "name": "Kitchen", "cube": "KEQ0000000", "room_id": 1, "lost": false, "created_at": "…"},
           {"room_uid": "0196…", "name": "", "lost": true, "created_at": "…"}],
 "time_zone": "Europe/Zurich", "time_zone_source": "server",
 "rooms_lost": 1, "current_stays": 1, "coming_stays": 0,
 "stays": [{"id": "0196…", "apartment": "casa", "apartment_uid": "0196…", "user": "bob", "user_uid": "0196…",
            "user_lost": false, "starts_local": "2026-12-24T15:00", "ends_local": "2026-12-27T11:00",
            "state": "current", "created_at": "…"}]}
```

**Rooms.** `PUT …/{id}/rooms/{room_uid}` puts a room, by its `room_uid`,
into the apartment
(one in it is no change; a room that is none is `404 apartment_room_unknown`);
`DELETE` takes it out.
The rooms are held by uid, not by a reference, since a restore of the Cubes leaves them:
a room that no live room answers to any more (it or its Cube was removed,
or a restore left it out)
is `lost` in the answer, has no `cube` and no `room_id`,
and stays until `DELETE` takes it out;
the page says so on the apartment's card.

**The zone** (AP Apartments v1.4, Block 4, D51-E). An apartment's zone is its own
`time_zone` (a name Go loads, `Europe/Zurich`, or a fixed offset, `+01:00`; `""` or
`null` for none), else the server's setting `server.time_zone` ("GET and PUT
/api/v1/settings"), else the system's zone. The answers carry the zone in use as
`time_zone` and whose it is as `time_zone_source`: `apartment`, `server`, or `system`
where the setting is missing (the system's own zone applies then).
A zone that does not load is `400 apartment_zone_bad`.
A change of the zone, the apartment's or the server's, keeps every stay's local
times and so moves their real moments, on purpose.

The apartment's answer carries `time_zone_mismatch`,
`{"cube": "KEQ0000000", "rules": "CET/CEST"}`,
where the zone in use has another offset from UTC
than the stored time-zone rules of the apartment's Cube
at some instant of the coming 366 days
(checked at 00:00 and 12:00 UTC of each day,
and just before and after each switch of the Cube's rules).
The Cube is the one among the apartment's rooms with the lowest serial,
lost rooms counting;
the rules are the ones its last greeting gave
(`cubes.tz_rules`, "docs/store.md").
With no rules stored, or when they agree, the field is absent.
The page shows it as a warning on the apartment.

**Stays.** A stay is one row: a user in an apartment from `starts_local` to `ends_local`,
local date-times of the apartment's zone, `YYYY-MM-DDTHH:MM`, to the minute, with no
zone and no offset (`400 stay_local_bad`, `field` naming which, otherwise);
they are kept and answered as written. Each check turns them into instants by the
zone as it is at that moment and compares with the server's clock: a local time the
zone skips counts as the moment after the gap, one it repeats as its first occurrence.
The range is half-open, `starts_local <= t < ends_local`:

- both left out: always; `starts_local` only: an open end;
  `ends_local` only: from the row's creation, as local time, until then;
- both: `starts_local` must be before `ends_local`, else `400`;
  `ends_local` must be after now, else `400`: a stay is never made over;
- `state` is `current`, `coming` or `past` by that range, now.

The stays of one user in one apartment may not overlap: `409 stay_overlap`,
checked in the writing transaction by comparing the local texts;
a stay that begins where another ends does not overlap,
a deleted stay counts for nothing,
and an ended one counts until its new end.
A user may have any number of stays in one apartment, one after the other.
A stay is the user's by its uuid: where the user is removed the stay stays
with its dates, with `user_lost: true` and no `user`, and counts for nobody;
a holder of `apartments` removes it by the user's uid (below).
A removed apartment's stays keep their dates too.

`{name}` of the three stay routes is the user's login name or its `user_uid`,
as `{id}` takes a key or a uid; the uid stays when the user is renamed,
and is the only way to a removed user, whose stays are listed lost:
`DELETE` with it ends or, with `?purge=true`, removes such a stay
(a user that is no longer in the file at all is reached the same way);
`POST` and `PUT` need a live user.

- `POST …/{id}/users/{name}/stays` with `{"starts_local": …, "ends_local": …}` adds one (`201`).
- `PUT …/{id}/users/{name}/stays/{stay}` replaces both dates (a date left out is none);
  a stay that is over is `409 stay_past`.
- `DELETE …/{id}/users/{name}/stays/{stay}` ends one:
  a current stay gets `ends_local` = the apartment's local now, to the minute,
  and is answered as `stay`;
  a coming one is deleted; a past one is `409 stay_past`, unless `?purge=true`,
  which deletes it. The answer is `{"ok": true, "deleted": …, "id": …}`.
  A current stay that began at this very instant is deleted,
  since ending it would leave none.

**The password (AP Apartments, D58-A).**
A stay gives access,
so the stay routes ask for the password as giving access does elsewhere
("The password asked again"):
`POST` always, `PUT` only where the stay grows, and `DELETE` never.
A stay grows where its new range, by the apartment's zone as instants,
is not inside the old one:
an earlier start, a later end, an end removed,
or a start removed that makes it start earlier
(an end-only stay starts at its row's creation,
as the scoped maker's check reads it).
A stay that only shrinks or does not change asks nothing,
as `PUT /api/v1/users/{name}` asks only "an end later, or removed".
The ask comes after the capability
and the refusals of the request (`stay_outside_yours` among them),
and before anything is written;
the store's own refusals (`stay_overlap`, `stay_past`) come after it.

**The stays are enforced (AP Apartments v1.5, Block 12).** The guard of Block 4
(Q5-A), which answered the three stay routes `501` and wrote nothing, is gone:
a stay is a scope that every request keeps and a window of the log
("A scoped user", "The filtered routes"). The routes refuse
an owner (`400 owner_unscoped`: an owner is never scoped) and an integration's user
(`400 integration_user_unscoped`: it takes its linked user's scope;
give the stay to that user).

**A scoped maker's stays (Block 9, part 9e).** The three stay routes are
registered with `guests`, which a scoped maker holds,
and pass an unscoped holder of `apartments` as before
(a caller that is not scoped and holds neither is `403 capability_required` for `apartments`,
a scoped one without `guests` finds the route as `404`, the mux's own answer
("The route modes"); an unscoped holder of `guests` alone is `403` for `apartments`).
A scoped holder of `guests` gives, changes and ends stays
only for a user it made, in an apartment of its scope,
and within its own stay there:
the stay's stretch, an open end open,
must lie inside the stays the maker holds in that apartment
(joined where they touch;
where the maker is bound by its own maker, cut by that maker's stays too;
a maker whose own maker was removed has no window, the copy holding rooms and no times).
An end-only stay starts at its row's creation, which a change keeps.
Anything else is `400 stay_outside_yours`:
another apartment, a stay that begins before or ends after its own,
a user it did not make, and a name no user has, all alike.
An owner is still `400 owner_unscoped` and an integration's user
`400 integration_user_unscoped` for a user it made;
`purge=true` stays `apartments`' (`403 capability_required`).
Each write of the three routes nudges the streams,
so that the user's own stream looks at its scope again at once:
a stream whose stay is shortened or ended ends then, not at its keep-alive.

Each change is an audit row and a line of the log's configuration
(`apartment.add`, `apartment.update`, `apartment.remove`, `apartment.room_add`,
`apartment.room_remove`, `apartment.stay_add`, `apartment.stay_update`,
`apartment.stay_end`),
naming the apartment, the user, the zone and the local dates, and no secret.

### The apartment's view: /api/v1/apartments/{id}/rooms

AP Apartments v1.4, Block 7a.
The routes below show and drive the rooms an apartment holds, from the apartment,
whichever Cubes the rooms are on.
Each stands for the Cube route it is named after and runs its handler as it is:
the queue, the radio budget, the confirmations, `Idempotency-Key`, `If-Match`,
the answers and their codes are the Cube route's own.
Each needs `apartments` **beside** the capability of that route
(`read`, `setpoint`, `configure` or `lock`); a caller that lacks one of the two
is `403 capability_required` naming the missing capability, the route's own
first, then `apartments`.
A **scoped** user ("A scoped user") lacks `apartments` and needs only the
capability of the route, which its scope keeps (AP Apartments v1.4, Block 9,
part 9c):
- it reaches an apartment of its scope, one its stays make current
  (narrowed to its maker's rooms where a maker bounds it), and **only the
  rooms of its scope** in it;
  every other apartment is `404 apartment_unknown`,
  **exactly as an apartment that does not exist**
  (the same code, text and parameters, naming the ref as sent), never a
  `403`, which would tell that it exists;
- a room or a device outside its scope is answered as one the apartment does
  not hold: `404 apartment_room_absent` or `device_unknown`, as for a missing
  uid;
- `GET …/{id}/rooms` lists the rooms of the apartment that are in its scope;
- the capability of the route is still needed:
  a scoped user that lacks `setpoint` writes no setpoint;
- what shows the house is left out of what it reads:
  no device `serial` (the virtual wall thermostat's own stays),
  no `stored_name`, the name the Cube holds, and no `mismatches`,
  which name other rooms and devices, on a room or a device;
  the Cubes' keyed parts, the labels and the radio addresses of its own
  devices stay, as the page works from them;
- every route of `apartments` that manages apartments (`GET /api/v1/apartments`,
  `GET`, `PUT` and `DELETE …/apartments/{id}`, its rooms and labels) is
  `unscoped` (AP Apartments v1.5, Block 10, part 10e): a scoped user gets `404`,
  exactly as a path no route serves (the mux's own answer, with
  `Cache-Control: no-store`), whatever the ref and whatever its role holds;
  the stay routes are the maker's ("A scoped maker's stays").
`{id}` is the apartment's key or its `uid`, as everywhere above.

| Route | Stands for | Capability beside `apartments` |
|---|---|---|
| `GET …/{id}/rooms` | `GET /api/v1/cubes/{sn}/rooms`, over the apartment's rooms | `read` |
| `GET …/{id}/rooms/{room_uid}/config`, `…/program` | `GET …/cubes/{sn}/rooms/{id}/config`, `…/program` | `read` |
| `PUT …/{id}/rooms/{room_uid}/config`, `…/program` | `PUT …/cubes/{sn}/rooms/{id}/config`, `…/program` | `configure` |
| `PUT …/{id}/rooms/{room_uid}/setpoint` | `PUT …/cubes/{sn}/rooms/{id}/setpoint` | `setpoint` |
| `PUT …/{id}/devices/{device_uid}/setpoint` | `PUT …/cubes/{sn}/devices/{rf}/setpoint` | `setpoint` |
| `PUT …/{id}/devices/{device_uid}/lock` | `PUT …/cubes/{sn}/devices/{rf}/lock` | `lock` |

`{room_uid}` is the `room_uid` of a room the apartment holds;
`{device_uid}` is the `uid` of a device (a life's uuid, "Device lives")
that is in a room the apartment holds.

`GET …/{id}/rooms` answers the array of `GET /api/v1/cubes/{sn}/rooms`
(`?devices=` as there), over the rooms the apartment holds, in the order of
its Cubes' serial numbers and then of the room numbers.
Each room carries `cube`, the **keyed part** of its Cube: 12 hexadecimal digits,
the HMAC-SHA-256 of the Cube's serial under the server's current `tenant.id`
cut to 48 bits.
It is bits 66 to 113 of the `uid` of a device life made under that `tenant.id`
(a life kept from a box with another `tenant.id` carries the part it was made with),
not a stretch of the uid's text.
Where the server cannot read its `tenant.id` the answer is `500`, never a room
with an empty `cube`.
It names the Cube to the caller without its serial or its name;
the apartments' own answers ("Apartments", above) are the ones that give the serial.
Each room carries `connected` too, always, and nothing else of the Cube:
it is `false` while the connection to the room's Cube is lost,
the room's states then being the last ones read;
a reconnect on purpose does not show.
A room that is lost, a hidden room, and a room of a Cube the server does not serve
or has not read yet are not in the answer, which stays an array.
Names are resolved to the caller's language as the Cubes' views resolve them ("Labels").

```json
[{"id": 1, "name": "Kitchen", "stored_name": "Küche", "room_uid": "0196…", "cube": "ae27a85f9b7d", "connected": true, "ready": true,
  "devices": [{"rf_address": "0a0201", "uid": "73acf9b4-b9c6-80ac-ab89-ea17e6df4000", "type": "wall_thermostat", "…": "…"}], "…": "…"}]
```

The refusals, besides the Cube route's own:

| Status | Code | Where |
|---|---|---|
| `403` | `capability_required` | any route, without `apartments` (`capability` says which is missing); a scoped user does not meet it: it needs no `apartments`, and the management routes are `404` to it |
| `404` | `apartment_unknown` | no apartment of that key or uid |
| `404` | `apartment_room_absent` | a room route: the apartment holds no such room, the room is lost, hidden, or of a Cube that is not served or not read yet; `room` is the uid as sent |
| `404` | `device_unknown` | a device route: no live life of that uid (one ended or merged), a device in no room, in a room the apartment does not hold or that the Cube holds in another room, hidden, or of a Cube not read yet; `device` is the uid as sent |

A hidden or unreachable room or device is answered exactly as an unknown one,
in code, text and parameters, naming the uid as sent and no room number or radio
address, so that an apartment's caller cannot tell them apart.

The audit row and the command row of a write name what the Cube route's own name:
the room (`room:<n>`) or the device (`device:<serial>`) and its Cube,
with the action of the Cube route
(`setpoint`, `device.lock`, `room.config`, `room.program`),
so that the log and the notifications read alike; the row's `path` is the apartment's.
A request that the resolving refuses (an apartment that is none, a room or a
device that is absent or unknown) is a row of the request as it was typed,
its target `apartment:<ref>` with the ref as sent, in lower case, key or uid,
and no Cube, result `failed`; it writes a command row too, of the action,
without a Cube, in state `dropped`.
One that lacks `apartments` is a row with result `refused` and no command row.
A read is no row.

#### The apartment's stream: …/{id}/events

AP Apartments v1.4, Block 7b.
`POST /api/v1/apartments/{id}/events/ticket` gives a single-use ticket, as
`POST …/cubes/{sn}/events/ticket` does, and `GET /api/v1/apartments/{id}/events`
(`?ticket=`, or the token in a header, `?devices=`, `?lang=`,
`Last-Event-ID` or `?last_event_id=`, as the Cube's stream takes them) opens
**one stream of the apartment's rooms of every Cube** that holds some.
Both need `apartments` beside `read` (a scoped user needs `read` alone), and
answer `404 apartment_unknown` for an apartment that is none, or that a scoped
user's scope does not hold.
The ticket is bound to the apartment's uid, whichever of key and uid the path
named, and opens that apartment's stream alone: a Cube's ticket never opens an
apartment's, nor an apartment's a Cube's, nor one apartment's another's.
The Cube streams are as they were.

The stream carries the events of the apartment's rooms and of their devices
(`state`, `change`, `config`, `battery`, `unconfirmed`, `disagree`, `drift`,
`clock`, `wall_reset`, `error_reset`, `error_watch`, `command`,
`device_revived`, `device_forgotten`) that
**resolve to a room the apartment holds**:
the room an event is of, else the room of its virtual wall thermostat,
else the room the Cube's configuration has the device in.
It drops every other event, `mismatch`, `device_returned`, `device_replaces`
and `hold` among them (the first three name a second room or a predecessor
device, and belong to the Cube's own view; a `hold` is of no room):
the Cubes' own (`hello`, `connected`, `disconnected`, `metadata`, `slots`,
`cube_clock`, `restart`, `update`, `pairing_*`, `paired`, `backup`, `restore_*`,
`structure`, …), the server's, the
users' `notification`s (but for a scoped user's stream, below), one that resolves
to no room, and any kind not in the list above.
The replay drops exactly what the live stream does.
What the page shows for a Cube's own facts, its connection among them, it reads
from `GET …/{id}/rooms`.
Each event carries `cube`, the keyed part of its Cube ("The apartment's view",
above), and the Cube's own `cube` of a `cube_found` event is never among them.

A connection opens with the state of the devices of the held rooms of each
Cube, each Cube's events one after the other, and the last of each Cube's
carries an id.
**The id is the whole cursor**, on every event that has one:
`<part>:<epoch>-<seq>`, one item for each Cube read from, in the order of the
Cubes' serial numbers, joined by `,`; `<part>` is the Cube's keyed part and
`<epoch>-<seq>` the id the Cube's own stream gives ("GET …/events").
A client that reconnects sends the last id it read in `Last-Event-ID` or
`last_event_id`.
Each Cube is then resumed by its own item: the events after it that the stream
shows, no state burst.
A Cube the cursor has no item for, or has one the Cube cannot resume (another
epoch, a number not issued yet, a malformed item, a number the ring has
dropped), gets a `resync` event **for that Cube alone**, with its part in `cube`,
then the state of its held rooms' devices; the page reloads the apartment's
rooms.
The other Cubes go on from their items.
A first connection, with no cursor, has no `resync`.

The events replayed are merged by their times, each Cube's own order kept.
The live events come as they arrive.

**The stream promises no order between the events of two Cubes**, only within
one; a client that needs one order uses the events' `time`.

**A scoped user's stream** (Block 9, part 9c) carries the events
of the rooms of its scope alone:
the rooms of the apartment that its scope holds, the others resolving to none.
It **resumes nothing** (Block 11): the ring judges its events by today's rooms,
so that a cursor from an earlier stay would replay what happened between two
stays while the ring holds it.
It resyncs across stays instead, which sends less than a replay cut at the
scope's start would.
A reconnection with a cursor therefore gets a `resync` for every Cube
and the state of its rooms' devices, and no replayed event;
a first connection is as any, with none.
Its event ids are a count of the stream's own, not the cursor,
whose gaps would tell how much the other rooms do;
the client still sends the last one and is told to resync.
Its events come without `serial`, `cube_serial` and `error`, which name devices
of the house and its Cubes' addresses; `by`, `effective_user`, `real_user` and
`set_by` are told by the log's rule ("A scoped user"): the names of the reader
itself and the users it made alone,
`other` for any other user's or a proxy's change.
The rule is read again at each keep-alive and nudge, so that a user no longer
the reader's own loses its name; one made while the stream is open may read
`other` until then.
They come without `summary`, which names devices and the Cube's names,
but for a `battery` event's `level`.
A failure's `code` stays, and of its `params` the numbers, the room and the
device's radio address, as in the log.
The `state` of a device has no `serial` (a virtual wall thermostat's stays),
`stored_name` or `mismatches`.
At each keep-alive and at each nudge the stream asks again
for its caller's scope and ends where it is no longer the one it opened with,
as for a stay ended or begun by a write, or the clock moving it;
the client opens a new ticket's stream, resyncs and reads the rooms again.
An apartment written (a room put in or taken out, the apartment removed)
and a user removed nudge the stream as they do any.
The end by the clock is the stream's own timer (Block 11): it arms one on the
scope's `scope_until` and ends there, with no keep-alive sent.
An event whose `time` is at or after that instant is not sent, so that nothing
goes in the gap before the timer runs, and the replay drops the same;
an event from before it that is still queued when the timer runs may go unsent,
and the client resyncs.
A write that moves the `scope_until` and keeps the rooms (a stay shortened, the
apartment's or the server's zone changed) ends the stream too, at once for a
zone and at the keep-alive for a stay.
The keep-alive stays the check for what a write changes.

The stream carries the user's own `notification` events (Block 11), which the
Cube's stream, closed to a scoped user, carried: of the kinds `window_open`,
`battery_low`, `battery_weak`, `device_error`, `frost` and `device_stale`, for
a room the stream holds, the user's own account's `second_factor`,
once whichever Cubes are open, and `cube_offline` and `cube_online` (D63-B) of
a Cube that holds a room of the user's scope (its own rooms, never a Cube the
scope does not reach), so that a guest learns its heating is out of reach:
each comes once on the stream of an apartment that holds a room on that Cube,
and never on one that holds none there.
Every other kind (`paired`, `cube_found`,
`update`, `server_backup_failed`, and any added later) is not told to a scoped
user, as one of a room outside its scope is not.
The notification has no `cube` or `serial`, and the names of its device and
room are their labels in the caller's language, else the Cube's own name, as
the scoped view's `name`.
A `cube_offline` or `cube_online` that names no Cube is shown as the heating's
(the page's and the push's text: "Heating out of reach", "Heating back"),
not as a Cube's.
A user with two current apartments gets the rooms of the apartment the stream
is of; those of the other come by push.
An unscoped user's apartment stream carries none: its Cube's stream does.

The stream's room set is read again at each keep-alive and when a Cube's
`metadata` or `connected` event arrives: a room the Cube deleted drops out of
the set at its `metadata` event, before the keep-alive that ends the stream
for the apartment's changed rooms.
(A Cube that renumbers a room makes a new room, which the apartment does not
hold, and the old one is lost.)

**The stream ends at its next keep-alive** (every 30 seconds, or at once where
a change of a user's rights, or a write that puts a room into an apartment or
takes one out, or deletes an apartment, wakes the streams)
when its caller would not be let in, as the Cube stream's does,
and also when the apartment is gone, its Cubes or its rooms have changed
(a room added or taken out, lost or found again, a Cube
added, removed or replaced), or the caller no longer holds `apartments`.
The client takes a new ticket and resumes by its cursor; a Cube that is new to
the stream is a `resync` of its own.
A client that falls behind is ended as on the Cube's stream.

### Roles: /api/v1/roles and /api/v1/roles/{key}

**You can only add to a role the capabilities you currently have yourself**
(AP SecondFactor v1.13, D108-C): every capability of a new role, and every one
added to a role, one's own included, is one that the calling session or key
holds now, what a capability includes counted.
Else `403 capability_required`, or `403 capability_needs_2fa` where the
caller's second factor would give it ("Needing a second factor").
Taking capabilities away, a name, and capabilities left as they are need none
of this; `owner` has every capability.
The same holds for an integration ("Integrations").

**Switching on again gives too** (AP SecondFactor v1.14, D118):

- a role is switched on only by who has every capability it holds, with the
  same refusals;
- a capability is switched on only by an owner, or by whose role holds it
  (`403 capability_required`), and never by a limited session
  (`403 2fa_full_session`);
- an integration's user is enabled again, or given a later end, only by who
  has what its role gives it within the integration's maximum.

Switching off needs none of this.

A role added, a capability added to one and a role enabled again ask for the
password ("The password asked again");
a name, a capability taken away, disabling and a removal never do.

`GET` and `POST /api/v1/roles`; `PUT` and `DELETE /api/v1/roles/{key}`;
`PUT /api/v1/roles/{key}/disabled`.
A role is a set of capabilities (Authentication).
The six default roles keep their keys; each can be renamed (`name`)
and given another set,
except `owner`, which has every capability and cannot be changed,
disabled or removed.
The routes need `roles`, disabling `roles.disable`.

`GET /api/v1/roles` answers the roles, the default ones first,
and every capability with whether it is disabled, for a roles editor:

```json
{
  "roles": [
    {"key": "owner", "name": "Owner", "builtin": true, "disabled": false, "guest": false, "capabilities": ["read", "setpoint", …], "users": 1, "second_factor": false, "without_second_factor": 1, "created_at": "…", "updated_at": "…"},
    {"key": "operator", "name": "Operator", "builtin": true, "disabled": false, "capabilities": ["backup", "configure", "discover", "lock", "read", "setpoint", "units.control", "units.read"], "users": 2, …},
    {"key": "guest", "name": "Guest", "builtin": true, "disabled": false, "guest": true, "capabilities": ["read", "setpoint", "units.read"], "users": 0, …},
    {"key": "night", "name": "Night shift", "stored_name": "Night shift", "builtin": false, "disabled": false, "capabilities": ["read", "setpoint"], "users": 0, …}
  ],
  "capabilities": [{"key": "read", "disabled": false, "second_factor": false}, {"key": "pair", "disabled": true, "second_factor": false}, …],
  "guest_capabilities": ["guests", "lock", "notifications", "preferences", "read", "setpoint", "units.control", "units.read"]
}
```

`POST /api/v1/roles` with `{"key": "night", "name": "Night shift",
"capabilities": ["read", "setpoint"]}` creates a role:
the key is 1 to 32 of letters, digits, `_` and `-`,
starting with a letter, kept in lower case; `201` with the role,
`409` for a key in use, `400` for a bad key or an unknown capability.
`POST /api/v1/roles` takes `guest` too, `false` where left out.
`PUT /api/v1/roles/{key}` changes `name`, `capabilities` (the whole set) and
`guest`, the guest flag, each left as it is where absent.
A role that has the flag holds only `guest_capabilities`: any other is
`400 guest_capability`, naming it, answered before the password is asked;
the flag and the set of one request are judged together, on the role it
leaves, so that one request can take a capability away and set the flag, or
take the flag off and add one.
`owner` and `integration` take no flag (`403 role_immutable`).
The flag set only narrows its users, so it asks no password; taken away it
widens them, so it takes every capability the role holds, as switching a role
on does, and asks for the password.
Without the flag a user that has held a stay stays scoped (D56-A), and one
that has not reaches what the role allows, inside its maker's scope where it
is bound (P4); the running streams look again at once.
A restore never takes the limit away either: a user who would lose it because
the restored role carries no guest flag is flagged `scoped`
([store](store.md), "The sticky flag").
`DELETE /api/v1/roles/{key}` removes a created role that no user has
(`409` while one does, `403` for a default role).
A role's `name` is the one the caller reads (see "Labels"): its label in the
caller's language, else its label for no language, else `stored_name`, the name
the role holds itself, which `PUT` writes and a form edits (absent for none),
else, for a default role, the text of its key in the caller's language
(`Owner`, `Manager`, `Operator`, `Guest`, `Viewer`, `Integration`; English where the
language has none); a created role that has none has an empty `name`, and a client shows
its key.
`PUT /api/v1/roles/{key}/disabled` with `{"disabled": true}` disables a role:
its users keep their login and are refused every route, with the reason,
until it is enabled again.
Each role carries `second_factor`, whether its users need a second factor
because it holds a capability that does ("Needing a second factor"),
and `without_second_factor`,
how many of its users sign in by a password or through a provider and have no
factor.

### Labels: …/labels

A label is a name in one of the UI's languages (AP Apartments, Block 5;
`docs/store.md`, migration 0403).
A room, a device, an apartment and a role can each have one per language
(`de`, `en`, `fr`, `it`, `nl`, `pl`) and one for no language, which the API
spells `default`; a label goes with its target's row and is kept while the
target is removed, which no route shows.
A device's labels belong to its life: a new life of the same device (a move
answered "new", a re-pairing answered "new", the return of a device that was not replaced)
starts with a copy of the last life's labels; a device that was replaced returns without
labels, since its successor has them. A replacement's run gives the predecessor's whole
set to its successor ("Device lives"), whose own labels go; a revived life keeps its own
and takes what was set on the provisional life meanwhile.
A room that comes back after its number was deleted is a new room without labels.

| Target | Routes | Needs |
|--------|--------|-------|
| a room | `…/cubes/{sn}/rooms/{id}/labels`, `…/labels/{lang}` | `rename` |
| a device | `…/cubes/{sn}/devices/{rf}/labels`, `…/labels/{lang}` | `rename` |
| an apartment | `…/apartments/{id}/labels`, `…/labels/{lang}` | `apartments` |
| a role | `…/roles/{key}/labels`, `…/labels/{lang}` | `roles` |

A heating unit and its parts have labels of their own routes ("The owner's labels of a unit", under "Units").

- `GET …/labels` answers `{"labels": {"default": "Kitchen", "de": "Küche"}}`,
  the languages that have one; a view shows only the resolved name, so this is
  how a client reads what it edits.
- `PUT …/labels/{lang}` with `{"label": "Küche"}` sets one and answers
  `{"language": "de", "label": "Küche"}`. A label is trimmed, 1 to 64 bytes, with no
  control character (`400 label_bad`); `{lang}` is one of the six or `default`
  (`400 label_language_bad`),
  whatever the setting `labels.languages` lists
  (it limits the page's rows, not the route).
- `DELETE …/labels/{lang}` removes one and answers `{"ok": true}`,
  also where none was set.
- A device's labels are those of the life it has now. A room's virtual wall
  thermostat (`room-<id>`) has none of its own: its name is its room's, and its route is
  `404 device_unknown`, as a rename of it is. Every role has labels, the owner's
  and the integration's too. A target that is not there is the target's own `404`
  (`room_unknown`, `device_unknown`, `apartment_unknown`, `role_not_found`).
- Nothing is sent to the Cube: the label is a name the server keeps.
  A label route is an audit row (`room.label`, `device.label`, `apartment.label`,
  `role.label`, and `….label_remove`) with the change `label.<language>`.

**The name in an answer.** Wherever an answer holds a name, it is resolved for
the caller: the label in the caller's language; else the label for no language
(`default`); else the stored name (the Cube's own for a room or a device, which
`stored_name` gives beside `name` in the views of rooms, devices and apartments;
a form edits that one); else, for a default role, its text. This holds for the rooms
and devices of the Cube's views and of the stream's events (`state` events, and the
names of a `metadata` event's `list_changes` but a rename's and a move's room names),
the `data` of the log's rows read from the store
(the state's `name`, by the room or the life the row names,
and the same `list_changes`),
the apartments and their rooms, the roles and the role in `GET /api/v1/me`.
`GET …/log/alerts` with `lines=true` reads its lines the same way.
Push texts, the audit's details and a
server without a store's log stay as they were written: the name as it was.
A stream resolves each event as it writes it, for the caller's language as it
is then; a page open elsewhere shows a label changed up to its next poll.

**The caller's language** is the `lang` of its `ui` preference where that is one
of the six; else the first range of the request's `Accept-Language` header, by `q`,
whose primary subtag is one of the six; else none, and the default label stands.
The web UI sends the language it shows as `Accept-Language` on its requests, and as
`?lang=` on the stream, whose `EventSource` cannot set a header, so that a name reads
in the language of the page where the user's own setting is `auto`.

### Capabilities: /api/v1/capabilities

A capability enabled again asks for the password ("The password asked again");
disabling one never does.
Marking one as needing a second factor, and taking the mark away, both ask.

`GET /api/v1/capabilities`; `PUT /api/v1/capabilities/{key}`;
`PUT /api/v1/capabilities/{key}/second-factor`.
`GET` lists every capability in the order of the table under Authentication,
with whether it is disabled and whether it needs a second factor
(`second_factor`); `PUT …/{key}` with `{"disabled": true}` disables
one for every role but `owner`, whatever the roles' sets say
(for example `pair` while nobody should pair,
or `update` on a box the owner updates by hand), and `false` enables it again.
All need `capabilities`, which only `owner` has by default.

`PUT …/{key}/second-factor` with `{"required": true}` marks a capability as
needing a second factor ("Needing a second factor"), `false` takes the mark
away; `200` with the capability, `404 capability_unknown`.
It holds at once, for running sessions too:
those that gave no factor lose the capability.
Both ways take the password, and a limited session switches neither
(`403 2fa_full_session`; D107-A).

### Integrations: /api/v1/integrations

An approval, an installation accepted, a capability added to the maximum,
an integration made active again and its user linked to a Massimo user ask for
the password ("The password asked again"); a refusal, a narrower maximum,
disabling, an unlink and a removal never do.

An integration is given only capabilities that the caller currently has, as a
role is ("Roles"; AP SecondFactor v1.13, D108-C), with the same refusals:
the maximum it is approved with, all of the role `integration` by default, or
that of the integration it is attached to; the capabilities added to its
maximum; the whole maximum where it is made active again; and the whole
maximum where another installation id is accepted.

An integration, Home Assistant first,
is a program that acts for users of its own:
each of its calls can name the user it acts for and the level the user has for that call,
and Massimo allows only what every link of that chain allows ("Acting for an
integration's users", below).
On an open server, one without regular users (Authentication),
the key is not looked at:
every request from the local network is anyone's,
`GET /api/v1/me` says `"mode": "open"` without `integration`,
nothing is attributed to the integration or its users,
and a request from beyond the local network is `403`;
the integration's chain begins with the first owner (AP LooseEnds, D40-A).
An integration is registered by the owner, without a key typed anywhere:

1. The integration asks: `POST /api/v1/integrations/requests`, without a key,

   ```json
   {"kind": "homeassistant", "name": "Casa Esempio", "instance_id": "<32 hex>",
    "url": "http://homeassistant.local:8123", "version": "2026.11.1"}
   ```

   `instance_id` is the installation's id (Home Assistant's `core.uuid`).
   The answer is `201` with `{"id": "<uuid>", "code": "K7Q2PX", "expires_at": "…"}`;
   the integration shows the code.
   A request waits ten minutes; at most five wait at once,
   an address asks at most ten times in ten minutes (`429`),
   and the setting `integrations.requests` off refuses requests (`403`).
2. The owner compares the codes and approves (capability `integrations`):
   `POST /api/v1/integrations/{uuid}/approve` with `{"max_caps": [...]}`,
   the integration's maximum,
   within the role `integration` and all of it by default;
   `"attach": "<uuid>"` makes the request an integration of the same kind that
   was registered before, with its users, links and maximum,
   which `max_caps`, where given, replaces,
   as after a key lost or revoked,
   and gives it the request's installation id as an acceptance does (below);
   the approval revokes the integration's keys as `DELETE` does,
   with their sessions, the keys they made and their push subscriptions,
   so that the old key stops working, also where the integration was switched
   off (AP IntegrationLeftovers, D5-A),
   each key a row `token.revoke` of the audit ("GET /api/v1/audit").
   `"key_from_request": true` holds the key it collects to the address
   the request came from, as `allowed_from` holds a key ("Tokens";
   AP KeyLife v1.3, D25-A, D44-A), off by default;
   the integration then shows it as `key_from`, and a request
   whose address is not known is `400`.
   The key is refused from any other address, so an installation that moves
   registers again.
   An approval whose session or key ended before it was written approves nothing,
   `401`.
   `POST …/refuse` refuses it.
3. The integration collects its key:
   `GET /api/v1/integrations/requests/{id}?code=K7Q2PX`,
   `202` while the request waits,
   `200` with `{"key": "…", "integration": {…}}` once approved,
   `410` once refused, expired, or its key collected and used.
   An answer lost on the way is not lost: the same call answers a new key,
   the one before revoked,
   as long as that key was never used and ten minutes since the approval have not passed.
   Until then the approved integration carries `request_expires`,
   the end of those ten minutes; once they are over, Home Assistant
   registers again and the owner approves the new request.
   A request attached to an integration collects its key as a new one does,
   whether the old key was used or not: it went at the approval.

The key belongs to the integration's own user, named `<uuid>:`
after the integration's `uuid`, with the role `integration`;
the user `<uuid>:system` stands for its calls that no user started.
An integration's `name` is its own user's `display_name`,
the name the owner gives it,
and `reported_name` the one the integration reports,
when it asks and when a request is attached to it;
`name` follows `reported_name` as long as it is the name reported before,
so that a name the owner gave stays.
The chain each of its users is shown by begins with `name`
("Acting for an integration's users", below).
`GET /api/v1/integrations` lists the integrations and the requests waiting,
a request with its code and the address it came from;
`PUT /api/v1/integrations/{uuid}` changes `name`,
`max_caps`, `state` (`active`, `disabled`)
and `units_to_integrations`, off by default,
whether other integrations see the heating units this one provides
("Units", below; `GET` gives it too);
turning it on needs `units.read` beside `integrations`
and asks for the password, turning it off does neither:

```json
{"name": "Home"}
```

answers the integration with `"name": "Home"` and `reported_name` as it was;
`name` is 1 to 64 bytes, its spaces at either end dropped;
`DELETE` revokes it: its key revoked and the integration disabled,
its users, links and maximum kept for a request from the same installation;
revoking, and disabling by `PUT`, mark its units unavailable ("Units");
the audit has a row `token.revoke` for each key it revoked.
A call that came with another installation id than the accepted one is refused
and the id recorded as `pending_instance`,
which `POST …/accept-instance` accepts.
The installation accepted before then loses the event streams it opened for
the integration's users, each at its next keep-alive,
as its calls are refused (AP LinkedRemoval, D4-A),
also where an attach gave the integration another installation id;
the integration's own stream, without the header,
carries no installation id and is not held to one,
but ends at an attach, which revokes the key it was opened with.

**On the LAN.**
A server that announces itself (docs/admin/server.md,
"The announcement on the LAN") also looks for Home Assistant's zeroconf records,
`_home-assistant._tcp`,
at the start and every 30 minutes.
`GET /api/v1/integrations/found` answers what the last look saw,
`?refresh=1` looking now:
`{"found": [...], "at": "…", "looks": true}`,
each installation with `kind`, `name`, `instance_id`, `location`, `url`,
`version`, `address`, and `integration`, the uuid of the integration or
the request of that installation id, where there is one.
A server that does not look answers `"looks": false` and why, in `announce`:
the setting `announce` as `GET /api/v1/settings` shows it (`value`,
the stored one or `auto`; `in_effect`, `off`; `fixed_by`), and `why`,
the first that holds of `fixed` (`-announce`, `MASSIMO_ANNOUNCE`
or the app that carries the server decides, named in `fixed_by`),
`restart` (the stored setting announces from the next start: `on`,
or `auto` where the server does not listen on the loopback),
`off` (the setting is `off`) and `loopback` (the setting is `auto` and the
server listens on a loopback address),
so that a holder of `integrations` alone reads it too.
An integration or request whose installation id the last look saw is
marked `"seen": true`: a request's id confirmed by the LAN.
Home Assistant finds the server the same way:
the TXT record of `_massimo._tcp` carries `url`,
where the API is reached (docs/admin/server.md,
"The announcement on the LAN"), `loc`, the installation's name,
`reg=1` while requests are taken, and `api=1`,
`GET /healthz` listing the features.

### Acting for an integration's users

A registered integration's key with the header

```
X-MassimoHA-On-Behalf-Of: id=<the user's id, 32 hex>; level=control; name*=UTF-8''J%C3%BCrg; instance=<installation id, 32 hex>
```

acts for one of the integration's users, on a server with regular users:
on an open server the header is not read ("Integrations", above).

- **The header's parameters:**
  - `id` is the user's id at the integration (Home Assistant's `user.id`),
    or `system` for a call no user started (an automation);
  - `level` is the user's level for this call: `view`, `control` or `admin`;
  - `instance` is the installation id;
  - `name` (quoted or not) or `name*` (RFC 8187, for any character)
    is the user's name there,
    shown in the users list and updated when it changes;
  - `system_generated`, alone,
    marks one of the integration's own system users (Home Assistant's Supervisor, Cloud,
    …).
- **The user** is made at its first call,
  with the role `integration` and no password,
  named `<the integration's uuid>:<the id>`,
  its `display_name` its name there, which follows the name
  while it is the one reported before.
  It is shown by the chain `"<the integration's name> › <its display name>"`
  (`"Home › Anna"`), and where it is linked to a Massimo user,
  `", as <that user's login name>"` after it (`"Home › Anna, as anna"`):
  the page, `massimo user list` and the server's own log lines alike.
  Several of the integration's users may be linked to one Massimo user.
- **What the call may do** is what every link of the chain allows:
  1. the integration user's role, `integration` at first,
     narrowed by the owner where wanted;
  2. the role `integration`, the ceiling of every call through an integration;
  3. the Massimo user it is linked to, where it is;
  4. the integration's maximum, `max_caps`;
  5. the level: `view` reads, sees the heating units (`units.read`),
     keeps its settings and is notified,
     `control` also sets, locks, configures and controls the units
     (`units.control`),
     and `admin` adds nothing of its own.

  The include is taken on what they leave ("Authentication"):
  a call left with `update` or `reboot` passes `restart`'s checks too.
- **Its role:**
  of the roles the caller may give,
  the users routes offer such a user (`may.roles`) only those whose capabilities
  lie within the role `integration` and the integration's maximum,
  and `integration` itself, which a user moved off it is given back,
  by the rank rule as any role; never `owner`, which holds every capability.
  A role beyond them is taken all the same from a holder of `users`,
  and acts within them,
  and refused, `403`, to a holder of `integrations` (AP AccessEnds, D48-A);
  one stored so, or left beyond a maximum lowered later,
  is offered no more once another is given.
- **Who manages them:**
  an owner; a holder of `users`, by the rank rule; a holder of `integrations`,
  every integration's user but one stored as `owner`,
  which stays an owner's alone, giving a role it outranks within the maximum;
  and the integration's own calls, where their chain holds `guests`,
  its users stored as `guest`, by the rank rule.
  No other integration's key changes them,
  nor a holder of `guests` that comes through no integration,
  and no call through an integration changes or makes a regular user,
  nor has the rights of the own name of the user it is linked to: no key,
  password, record, identity, link, name or field of that user's (AP AccessEnds,
  D41-A4 and A5); that user changes them signed in itself.
  Disabling one stops its calls, a linked one's too.
  Removing one ends its link (AP AccessEnds, D54-A):
  its next call makes it anew, unlinked, with the role `integration`,
  also where a version before kept the link of one removed,
  without a migration (AP LinkedRemoval, D1-A).
  Removing the Massimo user it is linked to unlinks it:
  its next call acts as its own user again,
  with the role and the state the owner left it (D2-A).
  An event stream opened for one ends at its next keep-alive,
  once it is removed, disabled, unlinked or linked anew,
  its own or its linked user is removed, disabled or past its end,
  or another installation id than the one the stream came from is accepted
  or attached ("GET /api/v1/cubes/{sn}/events").
  A push subscription made through the integration for one goes at once,
  at its removal, an unlink or a link anew;
  it is passed over while a call of it would be refused,
  as its stream would end,
  and gets nothing while its chain lacks `notifications`,
  nor what its chain may not read;
  and the integration lists and removes only those made through it ("Notifications",
  below).
  Its own user and its system user are not removed ("Users", above).
- **Without the header** the key acts as the integration itself:
  its role and its maximum (an integration's own polls and stream),
  within the role `integration` as every call through it.
- **No way in of its own:**
  an integration's user acts through its integration alone,
  whatever role the owner gives it.
  The users' routes refuse it a key (`POST /api/v1/users/{name}/tokens`),
  a password, plain or by a record (`PUT /api/v1/users/{name}`,
  `POST /api/v1/users/{name}/register`),
  and an identity at a provider (`POST` and `PUT /api/v1/users/{name}/identities`,
  the link's start), with `403`, before any other change of the request;
  no sign-in makes it a session, the integration's key at
  `POST /api/v1/login/key` included.
  An empty `password` that removes one is taken.
  A key it was given before this version keeps working
  while its integration is active (else `403` with `integration_disabled`),
  within the role `integration` and the integration's maximum,
  as every call of such a user, whatever its role;
  `GET /api/v1/me` with it says what is left.
  A password or a provider's identity it holds signs in nowhere.
- **The audit and the log** name the user the call acted as, `effective_user`,
  and the integration's user, `real_user` (GET /api/v1/audit, "Who did it");
  the audit's `detail` adds `"via"`, the integration's uuid, and `"for"`,
  the integration's user (id, name, level).

A refusal says which link refused, in `code`:

| Status | `code` | Why |
|--------|--------|-----|
| 400 | `bad_header` | the header says something it may not |
| 403 | `not_integration` | the header with a key that is no registered integration's |
| 403 | `integration_disabled` | the integration is disabled or revoked |
| 403 | `instance_pending` | another installation id than the accepted one; recorded as `pending_instance` for the owner to accept |
| 403 | `user_disabled` | the integration's user, its linked user or one of their roles is disabled |
| 403 | `forbidden` | a capability the chain did not leave |

`GET /api/v1/me` answers, for an integration's key, `integration` (`uuid`,
`name`, `reported_name`, `state`, `instance_id`, null for any other key),
with the header `acts_for` (`id`, `name`, `level`, `linked`,
`system_generated`), and `capabilities`, what the chain leaves.
So an integration knows before naming a user whether its key is a registered
integration's, and a key typed by hand keeps working without the header.

**Links.**
`GET /api/v1/integrations/{uuid}` answers the integration with `users`,
its users, the system user first:
`id`, `name`, `display` (its chain), the `user` its calls act as,
its `own_user`, `linked`, `system_generated`, `last_level`, `last_used_at`,
and for one not linked a `proposal`, a Massimo user whose name or display
name is its name at the integration.
The owner confirms a link (capability `integrations`):
`PUT /api/v1/integrations/{uuid}/users/{id}` with `{"user": "anna"}`;
its calls then act as `anna`, within `anna`'s role (the chain's third link),
and `{"user": null}` unlinks it.
Several of an integration's users may be linked to one user.
The system user stays its own,
a user of an integration is no user to link to (`400`),
and the caller must outrank the user linked to (`403`).
`GET /api/v1/users` marks an integration's user with `integration` (`uuid`,
and for one of its users `id`, `name`,
`linked_to`) and lists under `links` the integrations' users linked to a user
(`integration`, its uuid, `id`, `name` and `display`, its chain).

### Providers: /api/v1/providers

A provider added or changed asks for the password ("The password asked again"),
but while the server has never had a way in;
switching one off (`{"enabled": false}` alone) and a removal never do.

`GET` and `POST /api/v1/providers`; `PUT` and `DELETE /api/v1/providers/{key}`.
The OpenID Connect providers users sign in through
("Sign-in through OpenID Connect" above).
They need `auth`, which only `owner` has by default.

```json
{"key": "cloud", "name": "Nextcloud", "issuer": "https://cloud.example.com",
 "client_id": "massimo", "client_secret": "…", "scopes": "openid email profile",
 "auto_create": false, "auto_role": "viewer", "auto_domains": [],
 "groups_claim": "groups", "allowed_groups": ["family"], "enabled": true,
 "email_counts": true}
```

`POST` adds one: `key`, `issuer` and `client_id` are needed.
The key is that of a role (lower-case letters, digits, `_` and `-`);
the issuer an `https` URL (`http` only on loopback),
whose discovery document is under `/.well-known/openid-configuration`;
the scopes include `openid`.
An enabled provider is saved,
by `POST` or by a `PUT` that changes its issuer or enables it,
only where that document is reached and names the issuer:
one that differs only by a trailing slash is kept in the document's form,
which the sign-in compares exactly; any other answer is `400`,
saying what the document names or why it was not reached.
A disabled provider is saved unchecked.
`auto_role`, the role of the users a sign-in creates where `auto_create` is true,
may not be `owner` nor hold an administrative capability (`guests`,
`users`, `passwords`, `roles`, `roles.disable`, `capabilities`, `cubes`,
`cubes.reboot`, `settings`, `update`, `restart`, `reboot`, `audit`, `auth`, `apartments`);
`viewer` where absent.
`auto_domains` limits it to e-mails of those domains, any where empty.
`allowed_groups` are the groups the provider admits,
read from the claim `groups_claim` (`groups` where empty) of the `id_token`
or the userinfo, a list of strings or one string:
an account in none of them neither signs in (`#oidc-error=group`) nor links
(`#oidc-link-error=group`); any where empty.
`email_counts`, true unless set false, lets a verified e-mail of the provider's
count as the user's confirmed address ("The e-mail address", above);
set to false, it takes away the addresses the provider's sign-ins confirmed,
as another `issuer` or `client_id` does.
`PUT` changes the fields given; the key stays,
`client_secret` left out stays and `""` clears it.
The answers never hold the secret:
`has_secret` says whether there is one,
`secret_lost` that one is set and sealed and the key derived from `identity.key` no longer opens it,
so that it is to be entered again,
and `callback` is the redirect URI's path under the page's address,
`api/v1/login/oidc/callback`, to register at the provider.
`DELETE` removes a provider and every identity at it.
A key in use is `409`, an unknown one `404`.

### Mail: /api/v1/mail and /api/v1/mail/test

Account mail goes through one smarthost account,
set up by the owner alone (capability `mail`; AP Mail).
A server without users refuses these routes (`403 mail_needs_users`),
one with an API token and no users included, once the token is checked,
a limited or scoped session and every integration are refused too.

`GET /api/v1/mail` answers the settings:
`on`, `host`, `port` (587), `mode` (`starttls`, `tls` or `plain`,
the last to this computer alone), `user`, `ca` (the smarthost's CA certificate
as PEM text, empty for the system's), `from_name`, `from`, `reply_to`,
`per_hour` (30), `per_day` (200, the server's own limits on mail),
`public_url` (the address mailed links go to, "Mailed links")
`security_notices`, `off_by_restore` and `waiting` (below),
`reset`, `reset_excluded` and `reset_roles` ("Password reset by mail"),
and `password`, `none`, `set` or `lost` (stored, and not opened by `opaque.key`
or not sealed for the server now stored).
The password is never answered.

`PUT /api/v1/mail` changes the fields given and leaves the others,
`"password": ""` removes the stored password,
and asks for the password ("The password asked again").
A change of `host`, `port`, `mode`, `user`, `ca`,
`from`, `from_name` or `reply_to`, a `password` field sent at all
(the stored password too, so that no guess of it is tried on a mark),
`per_hour` or `per_day` lowered, switching mail or the security notices off,
switching mail on over a restore's hold, and the reset turned on or widened
ask for the password itself or a proof of it, never a session's mark,
and a user without a password does none of them
(`403 mail_needs_password`).
**The wait.**
A password does not count for these changes for 24 hours
where it, or the account's right to make them, is new
(`403 mail_password_too_new`, `params.until` the time from which it does;
refused before any password or proof is looked at).
The wait is the account's, and starts when

- a user who had no password gets one, by any way
  (their own, another's, a one-time code, a reset by mail);
- another user sets or changes the account's password, typed or as a record;
- another user adds the account with a password;
- the account's role is raised to `owner`,
  the only role that may change these settings;
- a restore of users and sign-in through the running server
  changes the account, as below.

It never starts for

- one's own change of a password one has,
  which neither ends nor restarts a wait that runs;
- a password written on the box (`massimo user add`, `massimo user passwd`,
  `massimo user rename`), which also ends a wait that runs:
  who reaches the box is trusted with everything;
- anything written before the server has ever had a way in
  (a password, or an account at a sign-in provider),
  as the first owner's password on a new server.
  Removing passwords, `massimo new-key` or a restore never brings this back.

A restore judges each account against the one the server has
just before it, of the same identity (its uuid), not merely the same name;
who made or signed the backup plays no part.

- An account that the server has with the very same stored password,
  and that does not become an owner by the restore,
  keeps the later of its own wait and the backup's.
- Every other restored account that ends with a password, or as an owner,
  waits 24 hours from the restore:
  one the server does not have, or has removed,
  one whose password the restore changes,
  and one it makes an owner.
- No time from a backup shortens the server's own wait.
  One that cannot be read, or lies more than 24 hours after the restore,
  counts as 24 hours from the restore.

Two restores start no wait at all:

- **`massimo server restore` on the box, into the store itself**,
  with the server stopped: who reaches the box is trusted with everything.
  The same command through a running server is a restore over the API,
  and so is every route of the server: they wait.
- **a restore on a server that has never had a way in**,
  as that server is before anything of the backup is put in place.
  A backup brings no such state, and takes none away:
  after a restore that leaves a password or a provider's account,
  the server has had its way in.

Both keep a wait that runs, the server's or the backup's,
to the later of the two.

A restricted restore brings accounts back without a password
and changes none that exists.

**The other owners are told** (`notice_owner_wait`)
when somebody else's write through the API makes an account an owner,
or gives an owner a way in:

- an owner added, with a password, without one or with a one-time code;
- a role raised to `owner`;
- an owner's password set or changed;
- a one-time code made for an owner,
  in place of its password or beside it;
- an account at a sign-in provider linked to an owner,
  or a linked one not yet used changed.

The notice names the account and who did it.
Where a password is set and a wait runs, it names the time
from which the account may change the settings;
else it says that no wait runs,
and that a first password the account chooses will wait 24 hours.
It goes to every owner's confirmed addresses, the writer's too,
and not to the account itself, which has its own notices.
No bound of a day holds it back, and it goes whatever
`security_notices` says, as the notices of the mail settings do.
One request tells once.
Nothing is told of one's own hand, of a write on the box,
or before the server's first way in.

Of two waits the later end holds.
`massimo server mail off` on the box needs no password at all;
it keeps mail off, and no command switches it on.
A change of `host`, `port`, `mode`, `user` or `ca`
removes the stored password unless the same request sends one,
so a password is never sent to a server it was not entered for.
The password is stored sealed (`docs/store.md`)
and is in no audit row, log line or command row.
`ca` takes PEM `CERTIFICATE` blocks alone and is kept written anew;
any other block, a private key above all, is `400 mail_bad_value`,
and text around the blocks is left out.
Nothing may follow the JSON object.
The audit row `mail.update` holds the settings as stored, but for the CA
certificates, of which it holds the SHA-256 (`ca_sha256`),
and says of the password `set`, `kept`, `lost`, `cleared` or `none`.
`"on": false` switches mail off and keeps the settings,
as `massimo server mail off` does on the box.

`security_notices` (true by default) is a switch of its own.
False, no security notice is queued, every other mail goes as before,
and a restore brings no waiting notice over.
Switching it off first queues a last notice (`notice_notices_off`)
to every owner's confirmed addresses, saying who did it and from where,
switching it on again a matching one (`notice_notices_on`).
While it is off the log holds a `mail` warning of state `notices_off`,
which the switch alone settles.

**Switching mail off, or changing anything else of the settings**
(`host`, `port`, `mode`, `user`, the password, `ca`, `from_name`, `from`,
`reply_to`, `per_hour`, `per_day`), where a smarthost and a sender were set up,
is told every owner (`notice_mail_changed`),
and so is the notices' own switch in the same request.
These, the notices of the switch, `notice_owner_wait` (above)
and `invalidated` (below) go whatever `security_notices` says.
Where mail was switched on, or the request lifts a restore's hold,
these mails are sent by the settings of **before** the change,
and one that does not go then is queued;
where it was off, they are queued like any notice.
An address gets at most 6 a day of those of a change that asked
no password itself (the limits);
what cost the password is told however often it happens.
The log holds a `mail` warning of state `untold`, the owner's to settle,
where an owner was not told by the settings of before:
a send failed, the day's 6 were reached,
or mail was switched off on the box (`massimo server mail off`).
While security notices wait with mail off the log holds a `mail` warning
of state `notices_waiting`, which `notices_waiting_over` settles
once mail is on again or none waits.

**After a restore of the users** (the route, a new box's and
`massimo server restore`; not a plan), and after one of the settings
that brings another smarthost, port, mode, user or CA certificate,
another `from`, `from_name` or `reply_to`, mail switched off
where it was on, or another `security_notices`, mail is held off:
`on` is false, and where a smarthost and a sender are set up
`off_by_restore` true and `waiting` the number of mails that wait.
The hold is marked also where mail is not set up,
so that a later restore of the settings, or setting mail up, meets it.
Nothing is sent and no waiting mail ages
(neither the 24 hours of mail switched off nor the 72 hours count),
whatever a later restore of the settings brings.
The log holds a `mail` warning of state `restored`.
Two requests alone end the hold, each with the password itself or a proof
(`403 mail_needs_password` for a user without one,
`403 mail_password_too_new` while the wait above runs),
and the owners are told:
`PUT /api/v1/mail` with `"on": true` switches mail on again,
`POST /api/v1/mail/dismiss` (audit `mail.dismiss`) leaves it off
as any mail switched off; the owner's settle of the log's warning
does the same and asks the same.
Either way the 24 and 72 hours of the waiting mails run from that moment.
A mail with a link that waited is cancelled by the restore,
which removes its link,
and so is one that waits for an address at which its restored user
gets no security notices.

`POST /api/v1/mail/test`, `{"to": "user@example.org"}`,
sends one mail by the stored settings alone, switched on or off:
no request names a server.
It is written in the asking user's language,
by the `ui` preference's `lang`,
else by what the user's last sign-in asked for, else English;
the request's `Accept-Language` chooses nothing,
and a request with the server's token is sent in English.
It takes at most 5 sends in 10 minutes and 20 a day
(`mail_test_limit`, `mail_test_day`),
counted over every try, a failed one too,
and in the outbox, so that a restart forgets none.
It is refused (`mail_test_budget`) while the server's limit of the hour
or the day (`per_hour`, `per_day`) has no room for it
beside the mails sent and those due to go,
so that it neither goes past the limit nor takes a waiting mail's place.
A send ends within 60 seconds.
The answer is `{"ok": true}`, or `ok` false with the `stage` of the exchange
(`connect`, `greeting`, `EHLO`, `STARTTLS`, `TLS`, `AUTH`, `MAIL FROM`, `RCPT`, `DATA`),
and, where the smarthost answered with an SMTP reply,
its `code` and first `line`, addresses masked;
anything else it sent is in the server's log alone, at the debug level.
The audit holds the row `mail.test` without the recipient.
A test mail the smarthost took counts into the server's limits below.

Mail that the server itself sends waits in an outbox (docs/store.md,
`mail_outbox`), sent one at a time, at least once, with one Message-ID.
Nothing is queued or sent while mail is off or the server has no user,
but security notices, which are queued while mail is set up and off.
A temporary failure is tried again after 1, 5 and 30 minutes, 2 hours and
then every 6 hours, and given up after 24 hours, or at the mail's expiry
if sooner; a `5xx` to RCPT or DATA gives the mail up at once.
No mail waits longer than 72 hours, whatever stopped its 24.
A configuration fault (a `5xx` at the greeting, EHLO, STARTTLS, AUTH or MAIL
FROM, a TLS failure, a password that does not open) pauses the outbox:
it keeps its mails, tries the oldest again after 1, 5 and 30 minutes and
then hourly, and at once when the settings change.
A mail waits for the server's limits (`per_hour`, `per_day`; password
resets take at most a third of each, one at least), and the 24 hours run
neither then nor in a pause.
A mail is not queued while twice `per_day` mails already wait
(security notices: twice their 200).
Security notices are sent first and have limits of their own
(30 an hour, 200 a day), which no other mail counts against.
So have the requests to managers ("Asking a manager to reset the factor"):
30 an hour, 200 a day, and 5 a manager a day beside the one mail a day
that says that more asked;
they count against no other limit and no other mail against theirs.
A recipient gets at most 10 mails a day (20 security notices),
and 3 password resets;
an unverified address has a limit of its own ("The e-mail address", above).
The log's line of kind `mail` says that mail fails, that three recipients
in a row were refused for good, or that the outbox is paused, and another
that it goes out again ("The log", below).

The server queues a **security notice** to a user's confirmed address,
and for 7 days after a change or removal to the old one,
when the password, a one-time code, the second factor or its recovery codes,
an API key, a provider's account or the address changes,
a session is unlocked,
or a reset of the second factor is asked for;
also when the provider's account that confirmed an address
no longer vouches for it, the address removed or kept
(`notice_address_unvouched`, to the address itself too;
a restore and the start of the server tell it as well).
when the old address is dropped by its link
(`notice_address_released`, to the address in effect alone),
when the user is disabled or enabled, its end moves later or goes,
its `scoped` or `bound_by_maker` is cleared, its role or its role's rights change,
the second factor after a provider sign-in is switched,
a key is widened (`allowed_from`, `manages_users`, `idle_exempt`, `expires_at`),
a provider's issuer or client changes,
sessions are ended by another or all by the user,
or the users are restored from a backup
(at most 200 users told by one restore)
(the events are listed in docs/use/web-email.md, "Security notices").
After an invalidation for all, from the page or the command line,
every enabled user with a confirmed address gets one notice (`invalidated`),
whatever `security_notices` says (docs/server.md, "Invalidating for all").
An address that a change of the address or of a provider's account
takes from the account at once gets the notice of that change and no other:
the one mail the outbox takes to an address the account no longer holds,
read before the change.
No request asks for one or turns them off,
no answer changes where a notice cannot be queued or sent,
and a disabled user's go too, as do a removed user's:
those that waited, and one that says the account was deleted
(`notice_user_deleted`), to the addresses read before the removal.
They are queued while mail is set up and switched off.
The recipient's 20 count anew from the confirmation of the address.
At most 5 of one kind go to a user and address in a day.
The recipient's 20 a day leave out password set, changed and removed,
address changed and removed, factor turned off and reset,
a one-time code in place of the password, a linked account,
the user enabled again, its end later, a limit of it lifted,
more rights of its role,
no second factor after a provider sign-in, a key widened
a provider changed,
the old address dropped by its link
and a requested reset of the second factor,
which are also sent first and are queued however many wait.
Where a notice is dropped for a limit or a full queue,
a mail says that more changes followed: one a day to a recipient,
and, where one of those kinds was dropped,
again once an hour has passed since the last.
One user's notices take at most a third of the server's 30 an hour
and 200 a day.
The first of each of those kinds to a user and address in a day
is outside both numbers.
Those firsts have a reserve of their own, 60 an hour and 400 a day,
in which they wait for their turn and are not dropped;
they are sent before everything else,
and among equals the user with the fewest sent in a day goes first.
A restore of the users brings the backup's waiting notices over
(docs/store.md, "Restore by scope").

### Mailed links: /api/v1/mail-links

A mail that asks for an act holds one link,
`<public address>/#mail=<token>` (AP Mail).
The public address is `MASSIMO_PUBLIC_URL`,
else the one host the proxy's certificate names, over `https`,
and never a request's `Host` or a header of it.
Without an `https` address no link is made and no mail that needs one is queued;
`GET /api/v1/mail` answers `public_url` as `""`.
The token is 32 random bytes, of which the store holds the SHA-256 alone.
It stands in the fragment, which no server, proxy log or `Referer` holds;
the page removes it from the address at once.

A link is bound to what it does, its user
and the address it was mailed to, lives for a limited time
(24 hours to confirm an address, 30 minutes to reset a password,
7 days for an invitation and for dropping an old address, each at most),
and is used once.
No invitation is mailed yet: nothing makes a link of the kind `invite`,
for which the server and the page are prepared.
A newer link of the same kind replaces the older one,
but for reset links ("Password reset by mail").
It ends when its user is removed or disabled;
a reset link also when the password, the second factor or the role changes.
No restore brings a link back.

The three routes are public and take the token in the body:

- `POST /api/v1/mail-links/open`, `{"token"}`, answers
  `{"purpose", "user", "name", "sign_in"}` and consumes nothing;
  for a `verify` link also `address`, the one it confirms,
  and for a `release` link the old address it drops.
- `POST /api/v1/mail-links/register`, `{"token", "request"}`,
  answers `{"response", "ksf"}`, the first half of a password's registration
  with a reset link.
  It consumes nothing; after 5 the link is void,
  and an address makes 10 in 10 minutes, whatever the link.
- `POST /api/v1/mail-links/redeem`, `{"token", "purpose"}`,
  does what the link permits, once, and answers `204`.
  A `verify` and a `release` link take the user's own session
  from a sign-in, not one made from an API key
  (`403 mail_link_sign_in`; `403 2fa_full_session` for a session
  that has given no second factor
  where its user needs one or, whatever their role needs, has one).
  It signs nobody in.
  What the act refuses keeps the link.

An unknown, used, expired, replaced or wrong-kind token
is the one refusal `404 mail_link_gone`.
A refused token, and what the act refuses,
counts toward the lockout of the client's address,
an IPv6 client's by its /64; a registration that is answered does not.
A `reset` link is opened, registered and redeemed only while its user may
still be mailed one and the address is still the account's
("Password reset by mail"), else it is `404 mail_link_gone`.
Where the user has a second factor, `open` answers `code` true.
Its redeem takes, beside `token` and `purpose`,
exactly one of `record` with `ksf` (the second half of the registration)
and `password` (where the server takes a typed password),
and `code`, the factor's code or a recovery code,
where the user has one (`403 2fa_code_needed`, `403 2fa_code_wrong`).
A missing code counts for nothing.
A wrong one counts against the factor, which closes to codes as at a sign-in,
against the client's address and against the link,
which five wrong codes and registrations together void;
it never counts against the login name,
and a name locked out by wrong passwords can still redeem.
An address that is locked out is `429 address_locked_out`.

The routes take 30 requests of an address in 10 minutes,
and 600 refused tokens of all addresses together,
past which a refused token is answered `429 mail_link_limit`
and a usable link works as before.
Refused redeems are audited as one row per address and minute.
A server without a store answers `503 user_no_store`.

#### Password reset by mail

Off until the owner switches it on (`reset` of `PUT /api/v1/mail`,
which asks for the password; AP Mail, Block 10).
Turning it on, or taking a role out of `reset_excluded`,
asks for the password itself or a proof of it:
a session that gave it a moment ago is not enough,
and a user without a password, as one who signs in through a provider alone,
does neither (`403 mail_needs_password`),
nor one whose password does not count for it yet
(`403 mail_password_too_new`, "The wait" above).
Turning it off and leaving more roles out ask as any mail setting.
Turning it on or off, or changing the roles left out,
is told every owner (`notice_mail_changed`, a text of its own).
An unknown role is `400 mail_bad_value`;
the key of a role that is gone is dropped.
`reset_excluded` adds roles that are never mailed a reset link.
The owner, integrations and every role that holds a capability
an integration may not hold, the manager among them,
are left out whatever it says;
`reset_roles` of `GET /api/v1/mail` lists the roles as `{key, name, always}`.

- `GET /api/v1/password-reset`, public, answers `{"offered"}`:
  true where the reset is on, mail is on and set up
  with a password that opens, and the server has an `https` public address.
- `POST /api/v1/password-reset`, public, `{"name"}`,
  a login name or an address, answers `202 {"ok": true}`
  whatever the name and whether or not anything is mailed,
  and looks it up only after the answer.
  A malformed request is `400`, a locked-out address `429`.
  An address makes 3 requests an hour (an IPv6 one by its /64);
  past that the answer is the same and nothing is looked up.

The link goes to the confirmed address of the account of that login name,
and of every account whose address it is, each mail naming its login name.
An account is mailed only while it is enabled and not ended,
has a password, has no role left out, has a second factor where its role
needs one (judged by the role's own capabilities, also while the role
or a capability is switched off), and its address was confirmed at least 24 hours before,
the first one and one a provider confirmed too,
and one kept when its provider's account stopped vouching for it,
counted from the keeping.
An account is mailed 3 times an hour, a recipient 3 reset mails a day,
and nothing more while a link is less than 10 minutes old.
The link lasts 30 minutes and is used once.
A newer link leaves an older one usable; redeeming one voids the others.
A lookup waits a random moment, up to 200 ms, after its answer.

Redeeming it sets the password, ends every session and every API key
of the user (the settings file's excepted), signs nobody in,
leaves the second factor as it is and lifts the lockout of the login name.
It mails a notice (`notice_password_reset`, unless security notices are off)
that names the linked sign-in accounts, which stay linked.
A queued or open link is cancelled when its address changes, is removed
or is untied from its provider account,
the password is set or removed, a one-time code is given,
the factor is reset, the user is disabled, renamed or removed,
its role or the role's rights change, the role is left out,
the reset is switched off or the users are restored.
A restore of the settings never switches the reset on.

The audit holds `password_reset.request` (no target, no name),
`password_reset.mail` and `password_reset.redeem` (the user),
and the log a warning of kind `password_reset` for each reset,
which an owner settles.

### Preferences: /api/v1/me/preferences

`GET /api/v1/me/preferences`; `GET`,
`PUT`, `PATCH` and `DELETE /api/v1/me/preferences/{key}`;
`GET`, `PUT`, `PATCH` and `DELETE /api/v1/me/preferences/notify`.

The signed-in user's preferences (docs/store.md section 9 (c)):
a JSON document per key, which the web UI uses so that its settings follow
the user across browsers.
The page keeps these keys, and `notify` (below):

```json
{
  "ui": {"poll": 10, "expert": false, "clock": "browser", "lang": "auto", "theme": "system", "scheme": "custom:Mine", "order": ["KEQ0000001", "KEQ0000000"]},
  "schemes": {"format": "massimo-schemes/1", "schemes": [{"format": "massimo-scheme/1", "name": "Mine", "light": {…}, "dark": {…}}]},
  "log.seen": {"all": 4711, "lines": [4720]},
  "signins.hidden": {"all": 4730},
  "factor_resets.hidden": {"lines": [4780]}
}
```

`ui` holds the page's settings; `order` among them is the order of the
Cubes' cards on the home page, a list of Cube serials,
of which the page passes over those it does not serve.
The page of a user limited to apartments neither reads nor sends `order`.

`log.seen` is the user's marks of the log's alerts (`GET /api/v1/log/alerts`):
`all` marks every line up to that id seen, **Mark all as seen**,
and `lines` up to 500 lines marked one by one, **Mark seen**;
a document of another form is `400`.

`signins.hidden` is what the user hid in the page's notice of the failed sign-ins
on their name (**Hide**):
`all` takes every attempt up to that line of the log off their page alone.
The server keeps it and reads nothing of it;
the attempts stay open (`GET /api/v1/me`, `failed_sign_ins`).

`factor_resets.hidden` is what the user dismissed in the page's notice of the
resets of their second factor: `lines` the lines of the log (`factor_resets`
of `GET /api/v1/me`), the newest 20 kept, taken off their page alone.
The server keeps it and reads nothing of it: dismissing settles nothing
(AP SecondFactor v1.20, Block 32).

`GET /api/v1/me/preferences` is every key the user has, `{}` for none;
`GET …/{key}` the document, `404` when the key is not set.
`PUT …/{key}` with any JSON document of at most 64 KiB as the body replaces
the key's and answers how it was stored:

```json
{"key": "ui", "value": {"poll": 10, …}, "updated_at": "2026-11-06T18:46:40.233Z", "version": 3}
```

`version` counts the writes of the key;
between two writes of the whole document the later one wins.

`PATCH …/{key}` changes part of the document:
the body is a JSON merge patch ([RFC 7396](https://www.rfc-editor.org/rfc/rfc7396))
laid over the stored one, in one transaction,
so that of two changes at the same moment both hold.
Objects are merged field by field, `null` removes a field,
and anything else, a list included, replaces what was there;
a key that is not set starts empty.
The answer is the merged document,
and the 64 KiB limit and the checks of `notify` and `log.seen` apply to it
as well as the limit to the body.
The web UI writes `ui`, `schemes` and `notify` this way,
and sends only what was changed in that browser tab.
A server from before this route answers `405` and changes nothing.
The body is `application/merge-patch+json` or `application/json`;
the header is not checked.

A merge patch cannot reach into a list, so for `schemes` there is one rule more:
where the patch's `schemes` is an object, it is taken by name.
Each name's scheme replaces the one of that name whole, or is added,
and `null` removes it:

```json
{"schemes": {"Mine": {"format": "massimo-scheme/1", "name": "Mine", "light": {…}, "dark": {…}}, "Old": null}}
```

A scheme under another name than its own is `400`.
`DELETE …/{key}` removes it,
`{"ok": true, "key": "ui"}` also when it was not set.
A key is 1 to 32 of lower-case letters, digits, `_`, `.` and `-`,
starting with a letter; a bad key or a body that is not JSON is `400`,
a body over 64 KiB, or a merged document over it, `413`.

Reading needs a signed-in user only; writing needs `preferences`,
which manager, operator, viewer and the role integration have and guest not:
a guest's settings stay in its browser.
Writing `notify`, the rules of what notifies one (Notifications, below),
needs `notifications` in its place, which the same roles have:
being told and choosing what go together (AP IntegrationLeftovers, D14-A),
through routes of its own, `PUT`, `PATCH` and `DELETE …/me/preferences/notify`,
beside its `GET`, which reads it as for any key.
Without a signed-in user (an open server,
or the API token) the routes answer `409`, and without a store `503`;
the page then keeps its settings in the browser as before.
A write is an audit row (`preference.set` for a `PUT`,
`preference.change` for a `PATCH`, `preference.delete`,
the target `preference:<key>`) but no command, since nothing goes to a Cube,
and takes no `Idempotency-Key`.

### Notifications: /api/v1/me/push, GET /api/v1/push/vapid

`GET /api/v1/push/vapid`; `GET` and `POST /api/v1/me/push`;
`DELETE /api/v1/me/push/{id}`.

A scoped user may hold a subscription (`notifications` is kept).
Push is filtered by its scope at each send, by the scope as it is then, so that
a stay that ends between two sends takes the second: it is sent only the
notifications of the kinds the apartment's stream lists, of a room in its
scope, a Cube offline or back for a Cube that holds a room of its scope (by the
rooms the store has, so that a Cube not reached since the server started is
told too), and its own account's, and the message has no `cube` or `serial`,
and the labels of its device and room.

The server decides from the Cubes' events what to tell each user with a push subscription,
by the rules the user chose in the preference `notify`.
A subscription made with a limited session ("Needing a second factor")
gets nothing that needs a marked capability, until the session has given the
factor.
A notification is data, no text: its kind and values,
which the page or the app renders in the user's language.
Each one the user is told is written to the server's log as `notification`
(for a scoped user, only what its scope keeps, "A scoped user", below),
with the user, the kind, the Cube, the device, its S/N and its room,
pushed to the user's subscriptions by Web Push (see Delivery below),
and sent on the user's own event streams as a `notification` event,
on every Cube's, whichever Cube it is about.
A regular user is told only while she holds `notifications`,
wherever it goes (AP IntegrationLeftovers, D7-C, D9-A):
one whose role lacks it, or who is disabled, past her end date
or of a disabled role (D37-A),
is told nothing, neither in the log nor on her streams,
the replay of one that resumes included, nor by push,
so an open page shows her no toast;
a kind only the holders of a capability get needs that one beside it.
An integration's users are told as its chain has it (Delivery, below).

**The preference `notify`**, through its own routes above, for `notifications`,
a rule per kind; a kind left out, and a delay or threshold left out,
keep the default:

```json
{"cube_offline": {"on": true, "after_min": 10}, "window_open": {"on": true, "after_min": 30},
 "frost": {"on": true, "below_c": 8}, "battery_low": {"on": true}, "battery_weak": {"on": true}, "device_error": {"on": true},
 "device_stale": {"on": false}, "paired": {"on": false}, "cube_found": {"on": false}, "update": {"on": false},
 "server_backup_failed": {"on": true}, "second_factor": {"on": true}}
```

| Kind | Told when | Default |
|---|---|---|
| `cube_offline` | the Cube disconnected and is not back within `after_min` | on, 10 min |
| `cube_online` | the Cube is back after a `cube_offline` was told (the memory is per user, whatever its scope dropped: a scoped user whose stay began during the outage can be told `cube_online` without having been told `cube_offline`) | on |
| `window_open` | a window opened and is still open after `after_min` | on, 30 min |
| `battery_low` | a device's battery flag held for 15 minutes: change the batteries (its `battery` `low`) | on |
| `battery_weak` | a device's battery flag seen, as under the valve motor's load, and still weak after 15 minutes (its `battery` `weak`); once until a long valve move goes by without it | on |
| `device_error` | a device reports a communication error (its state's `error`) or a link error (`link_error`), when each of them is set, a second while the first stays set as well | on |
| `frost` | a device's measured temperature fell under `below_c`; again once it rose half a degree above | on, 8 °C |
| `device_stale` | a thermostat went past the stale threshold (`stale_after`, `stale_after_wall`) | off |
| `paired` | a device joined by pairing | off |
| `cube_found` | discovery found a Cube that is not configured | off |
| `update` | the server's own check, after its start and every six hours, or `GET /api/v1/update` saw a newer release; once per release | off |
| `server_backup_failed` | a backup of the server, or its copy to a target, still failed after its three retries ("Server backups"); told only to a user who holds `backup.retry` beside `notifications`, and never through an integration (Delivery, below) | on |
| `second_factor` | the user's second factor was turned on, off or reset, or its recovery codes renewed ("The second factor"); a wrong code was given after the user's right password (once per half hour), a recovery code of the user's was used, or 30 wrong codes in a row closed the factor to codes ("The second step"); told to that user alone | on |

Beside these, `push_renew` is sent once after a new key,
to the subscriptions there were, whatever the rules say ("The subscription").

`after_min` is 1 to 1440, `below_c` −10 to 20.
A `PUT` of a document the rules cannot read (an unknown kind,
a value out of bounds, `after_min` on a kind without a delay) is `400`.
One kind is told once per device per half hour,
a `device_error` once per flag,
so that the other flag's start is told while the first's half hour runs;
a delay ends when its condition does.
The rules keep their state in memory:
a restart costs at most one repeated notification.
A user without a subscription costs nothing.

**The notification:**

```json
{"kind": "window_open", "cube": "KEQ0000000", "device": "0a0102", "serial": "MEQ0000001",
 "device_name": "Window", "room": 3, "room_name": "Bath", "since": "2026-11-09T06:12:00Z",
 "values": {"minutes": 30}, "time": "2026-11-09T06:42:00Z", "url": "/"}
```

`since` is when the condition began,
for `cube_offline`, `cube_online` and `window_open`; `values` are the kind's:
`minutes` (the delay), `down_minutes` (`cube_online`),
`error` and `link_error` (`device_error`), `actual_c` and `below_c` (`frost`),
`type` (`paired`), `address` (`cube_found`, whose `cube` is the one found),
`version` (`update`), `step`, `target` and `backup` (`server_backup_failed`:
`make` or `copy`, the target's name, the backup's uuid),
`event` (`second_factor`: `wrong_code`, `recovery_used`, `codes_closed`,
`on`, `off`, `reset`, `renewed`, `code` or `unlocked`),
with `address`, the client's, for the first two and `unlocked`,
`left`, the recovery codes left, for `recovery_used`,
and `by`, the name of who reset it or made the code, for `reset` and `code`.
A `device_error` names the flags set then:
`error` the communication error, with `failed_radiogram`,
the type of the radiogram that failed, where the device gives it
(`{"code": 64, "name": "ControlMode"}`, as a device's state gives it),
and `link_error` the link error;
the web UI's text names the one set, or both, and the radiogram:

```json
{"kind": "device_error", "cube": "KEQ0000000", "device": "0a0103", "serial": "MEQ0000003",
 "device_name": "Radiator", "room": 3, "room_name": "Bath",
 "values": {"error": true, "link_error": false, "failed_radiogram": {"code": 64, "name": "ControlMode"}},
 "time": "2026-11-09T07:00:00Z", "url": "/"}
```

**Delivery.**
A notification goes to every subscription of its user that may be sent to,
while the user holds what it needs (above),
by Web Push (RFC 8030), which UnifiedPush takes as well:
the notification above as JSON, encrypted for the subscription (RFC 8291,
`aes128gcm`, one record), so that the push service reads none of it,
with a VAPID token (RFC 8292) signed by the server's key for the push service's origin,
valid for 12 hours, its subject the box's node, `urn:uuid:<node_id>`.
The request asks the push service to keep it a day (`TTL: 86400`),
says `Urgency: high` for `frost` and `cube_offline`, `normal` for the rest,
and `Topic: <kind>-<device or Cube>`
(`<kind>` alone for a scoped user's Cube offline or back, which names no Cube),
so that a newer one replaces one not delivered yet.
A `2xx` is delivered and sets the subscription's `last_ok_at`;
`404` and `410` remove the subscription;
a `429` or a `5xx` is tried again after 5, 15 and 40 seconds;
any other answer, or none, counts a failure,
and a subscription failing for seven days,
since its last delivery or its creation, is removed.
A removal is a line in the server's log, which names the push service's host,
never the endpoint's path.
The server follows no redirect:
an endpoint is not a way to send its requests elsewhere.
A subscription made with an integration's key
("Acting for an integration's users") is sent to only while a call of it
would be let in now,
by the check that ends its event stream at a keep-alive:
the key alive, the integration active and its maximum holding `read`,
the key's own user enabled, not past its end and of a role not disabled,
and for one made for one of its users,
the installation id of its call still the accepted one,
that user of the integration still acting as the subscription's user,
it and the Massimo user it is linked to enabled,
not past their end and of a role not disabled,
and the chain at the level of that user's last call holding `read`
(AP IntegrationLeftovers, Block 2).
Meanwhile it is passed over, a line of the server's log at Debug,
neither a failure nor removed,
and once such a call would be let in again it is sent to again.
It gets a notification only while its chain holds `notifications`
and what the kind needs beside it,
and so does an event stream through an integration,
which takes what its chain holds when it opens and again at each keep-alive:
`server_backup_failed` never goes through an integration (D4-A).
A notification for an integration's own user,
or for one of its users linked to nobody,
has its line in the server's log,
and an app that embeds the server takes it (below),
only while a call of that user could be told it,
but for the call's key and level (D33-A, D36-A):
the integration active,
its maximum and that user's role holding `read`,
which its event stream and its push need,
`notifications` and what the kind needs beside it,
and that user enabled, not past its end and of a role not disabled,
and for one of its users the integration's own user as well,
whose role bounds the call too;
so `server_backup_failed` never.
Its subscriptions and event streams follow the whole chain as above.
One an earlier version made through an integration for one of its users,
which names nobody, is never sent to (D1-A).
The user's own event streams get the same notification at once,
as a `notification` event (see GET /api/v1/cubes/{sn}/events),
so that an open page shows it without a push;
another user's streams never do.
Every Cube's stream of the user carries it, of another Cube and of none too,
so that a client hears of a Cube whose stream it does not follow;
`cube` says which Cube it is about.
A client that follows several Cubes' streams gets it once on each,
and takes those of one `kind`, `cube`, `device` and `time` as one.
An app that embeds the server can take every notification itself as well
(`internal/serve`, `Config.Deliverers`); for a scoped user it is given what
the user's scope keeps, as push sends it, without the Cube and the S/N
and with the apartment's names.

**The subscription.**
`GET /api/v1/push/vapid` is the server's VAPID public key (RFC 8292),
`{"key": "<base64url>"}`, which the page gives `pushManager.subscribe`
as `applicationServerKey`;
made at the first request and kept sealed in the store (docs/store.md section 5),
for `read`.
Where the store's key no longer opens it, a new pair is made,
and the page, finding its subscription made for another key, subscribes again.

**After a new key** (`massimo store new-key`, docs/server.md, "A stolen key")
the push key is new and every subscription is gone,
those made with an API key or through an integration among them.
At its next start the server sends each old subscription one last notification,
of the kind `push_renew`, with no `url`, signed with the old key:
"Open Massimo to keep getting notifications".
The old key and the old subscriptions leave the store before the first is sent,
so that it is sent at most once:
one that fails, or a server stopped half-way, is not tried again.
For each subscription that was a browser's own,
not one made through an integration,
`GET /api/v1/me/push/renewals` lists the caller's as
`[{"id": "<SHA-256 of the old endpoint, hex>", "label": "Firefox on the phone"}]`
(empty through an integration),
until a `POST /api/v1/me/push` with `"replaces": "<id>"` takes it.
The web page does that by itself once it is opened and signed in,
where the browser has notifications permitted and lets a page subscribe without a tap;
where it does not, the notifications card says to turn them on again.
An integration's subscriptions, and those made with an API key,
cannot subscribe again by themselves unless their client does:
they get the last notification and end.
`POST /api/v1/me/push` takes the browser's `PushSubscription.toJSON()` and a label:

```json
{"endpoint": "https://push.example.net/send/…", "expirationTime": null,
 "keys": {"p256dh": "<base64url>", "auth": "<base64url>"}, "label": "Firefox on the phone"}
```

and answers `201` with the row, or `200` when the endpoint was known,
whose row then belongs to the caller:

```json
{"id": 4, "endpoint": "https://push.example.net/send/…", "label": "Firefox on the phone",
 "created_at": "2026-11-09T06:00:00Z", "failures": 0, "current": true}
```

The endpoint is the push service's `http` or `https` URL
(a UnifiedPush distributor on the LAN may be plain HTTP),
`p256dh` an uncompressed P-256 point and `auth` 16 bytes, base64url;
a label left out is the request's `User-Agent`, at most 100 characters.
A subscription belongs to the user and to the session or API key that made it:
revoking that, or removing the user, removes the subscription,
and one whose session ended or whose user is disabled is not sent to,
nor one whose user's role, or whose integration's maximum,
lacks `notifications`: it is kept, sent to again once the capability is back,
and its user removes it (AP IntegrationLeftovers, D11-A, D7-E).
One made through an integration for one of its users
("Acting for an integration's users") belongs to the user the call acted as,
and names the integration's user it was made for and the installation id of the call:
it goes with that link, at the integration user's removal,
an unlink or a link to another user (AP IntegrationLeftovers, Block 1).
A link that ends while the call makes it refuses the subscription,
`403` with `push_link_ended`;
the next call acts as the link stands then.
A user keeps at most 16 subscriptions: a new endpoint past that is
refused, `409` with `push_subscriptions_full`;
a live known endpoint of the user's own still updates its row;
one of another user's, or of an ended session, counts as new.
Rows whose session ended do not count.
One an earlier version made so names nobody and is removed at the update:
the integration's next subscription of its endpoint makes it again.
`GET /api/v1/me/push` lists the caller's, without their keys,
`current` marking the one made with the caller's session or key;
`DELETE …/{id}` removes one of them, `404` for another's.
A call through an integration for one of its users lists and removes
only those made through that user (AP IntegrationLeftovers, D3-A),
and answers `404` for the others of the user it acts as,
those of her own browsers among them,
whose endpoints are not the integration's to know;
she lists and removes every one of hers.
`GET` and `POST` need `notifications`,
which manager, operator, viewer and the role integration have,
and `DELETE` needs it for any subscription but the caller's own:
a guest cannot subscribe,
and an integration can where its maximum holds `notifications`,
a call for one of its users at `view` and at `control` alike (D13-A).
Without it `DELETE` removes a subscription of the caller's own
by the `id` its `POST` answered (AP SubscriptionRemoval, D1-A):
one made with its session or key,
with the key its session was made from,
or with a session made from its key, an ended one among them,
and answers `404` for any other, as for another user's;
removing takes away only what the caller is sent.
So a user whose role no longer has `notifications`,
or an integration whose maximum no longer holds it,
removes each subscription it made with the session or key that made it;
another browser's goes at that browser's sign-out.
Without it a call through an integration for one of its users removes,
as with it, only one made through that user,
never one of the user's own browsers'.
Without a signed-in user they answer `409`, without a store `503`.
`POST` and `DELETE` are audit rows (`push.subscribe`, `push.unsubscribe`,
the target `push:<id>`), no command.

### GET /api/v1/audit?before=&limit=&user=

The audit (docs/store.md section 5): every request that changed something,
or tried to, newest first.
Needs `audit`, which only `owner` has by default; `503` without a store.

**Rows of heating units** (HeatSource.D38-A).
A caller through an integration (its key, also acting for a user,
or the key of a user it made) is listed a unit's row
only while it sees the unit ("Who sees a unit", under "Units"),
a deleted one that is still kept too,
and so none of a unit that is unknown, as a pruned one is.
A unit's row is one with the target `unit:…`,
or of a request below `/api/v1/units/`
(a write another site's page sent is refused before its target is known).
A row left out takes no place on a page,
so that a page is as long as without it.
Every other caller is listed every row,
and every other row is the same for all.

```json
[
  {
    "id": 42,
    "time": "2026-11-06T10:42:00.123Z",
    "user": "anna",
    "token_id": 3,
    "remote": "192.168.1.20",
    "action": "setpoint",
    "cube": "KEQ0000000",
    "target": "room:6",
    "detail": {"method": "PUT", "path": "/api/v1/cubes/KEQ0000000/rooms/6/setpoint", "status": 200, "ms": 812, "bytes": 15, "body": {"mode": "auto"}},
    "result": "ok"
  },
  {
    "id": 41,
    "time": "…",
    "remote": "192.168.1.20",
    "action": "login.failed",
    "target": "user:anna",
    "detail": {"method": "POST", "path": "/api/v1/login", "status": 401, "ms": 310, "bytes": 38, "body": {"user": "anna", "password": "…"}, "error": "wrong user or password"},
    "result": "refused"
  }
]
```

Every route but the `GET`s and the stream ticket leaves a row:
`action` names what was asked (`setpoint`, `device.lock`, `device.update`,
`room.rename`, `room.config`, `room.program`, `room.delete`, `update.answer`,
`update.no_backup` (an update started without its backup), `pairing.start`,
`restore.start`, `config.plan`, `config.run`, `config.abort`,
`cube.add`, `settings.update`, `login`, `login.failed`,
`logout`, `user.add`, `token.add`, `role.update`, `capability.disable`, …),
`cube` the Cube of the route, `target` the device, room, user, role,
token or Cube concerned,
`user` and `token_id` who asked (absent without authentication,
for a failed login, and for `massimo user` on the box, whose `remote` is `cli`),
`effective_user` and `real_user` the users of the row ("Who did it", below),
and `result` how it went: `ok` for a 2xx, `refused` for a `401`, `403` or `429`,
`failed` otherwise.
`detail` keeps the method, the path, the status, the milliseconds,
the body's size and, when it is JSON of at most 4 KB, the body with `password`,
`current_password`, `token`, `code`, `recovery` and every other field that
holds a secret replaced by `…`, wherever it sits in the body
(and on a route of their own the `pending` and `request` of the second step,
the `key` of `maintenance/enter`,
a push subscription's `endpoint`, `auth` and `p256dh`,
the mail routes' `ca` and `to`,
and the `email` and `drop_pending` of the routes of users and identities);
a name is matched in any letter case the server itself reads it in,
`Password` as `password`,
and the error of a failed answer.
A request refused for a known user (a capability it lacks,
a disabled user or role) is a row with who was refused, without its body.
Requests refused before anyone is known, without a token,
with a wrong one or from a locked-out address,
are one row per address and minute, written when the minute ends,
with their bodies never read:
the first request's action, target, method, path and status,
and in `detail` the `count` of requests within the minute,
the count of each status in `statuses`, and the time of the `last`:

```json
{"id": 43, "time": "…", "remote": "192.0.2.10", "action": "setpoint", "cube": "KEQ0000000", "target": "room:6",
 "detail": {"method": "PUT", "path": "/api/v1/cubes/KEQ0000000/rooms/6/setpoint", "status": 401, "count": 20, "statuses": {"401": 10, "429": 10}, "last": "…"},
 "result": "refused"}
```

The keys an approval with `attach` and an integration's `DELETE` revoke
("Integrations") are rows of their own (AP IntegrationLeftovers, D29-A),
`token.revoke` for each key, beside the request's row,
with its time, its user, its token and its `remote`, `result` `ok`,
`target` the key, and in `detail` no method or path but `cause`,
the request's action (`integration.approve`, `integration.revoke`),
`integration`, the integration's uuid,
`key`, the key's `id`, `uuid` and label as `name`,
and `heirs`, the keys revoked with it, `[]` for none;
an approval refused, its keys left alive, has none,
and a request answered with an error once its keys went has them all the same:

```json
{"id": 44, "time": "…", "user": "owner", "token_id": 1, "remote": "192.168.1.20", "action": "token.revoke", "target": "token:7",
 "detail": {"cause": "integration.approve", "integration": "<uuid>", "key": {"id": 7, "uuid": "…", "name": "integration Casa Esempio"}, "heirs": []},
 "result": "ok"}
```

Nothing in a row is a secret.

`before`
(RFC 3339) pages: the rows before that time, a time only, unlike the log's;
`limit` is 100 by default and at most 1000; `user` filters by login name,
the rows made with that user's rights or by it.
A row's `time` is when its request came,
and the row is written once the request is answered,
a row of refused requests once its minute has ended:
after rows of requests that came later, so that an `id` is no measure of time.
A page is therefore ordered by `time`, then by `id`, both newest first,
so that the next page, `before` the `time` of a page's last row,
goes on where it ended.
Rows of the same millisecond that a page's end divides stay divided:
the next page, before that time, has none of them.
A row written while a client pages, with a time on a page it has already read,
is on none of the later pages; a new read from the newest finds it.
The rows are append-only,
and kept for `audit.keep_days` (`GET`/`PUT /api/v1/settings`).

**Who did it.**
A row of the audit or the log names two users,
each as it is named now:
`effective_user`, whose rights the request had,
and `real_user`, who made it.
They are the same user but for a call of an integration's user
linked to a Massimo user ("Integrations", below):
its rights are that user's, `effective_user`,
and `real_user` is the integration's user.
Each carries `name`, `display_name`,
`integration` (an integration's user's) and `display`, how it is shown;
`real_user`'s says `", as <the effective user's login name>"` where the two differ:

```json
"user": "anna",
"effective_user": {"name": "anna", "display_name": "Anna", "display": "Anna"},
"real_user": {"name": "<uuid>:<id>", "display_name": "Anna", "integration": "<uuid>", "display": "Home › Anna, as anna"}
```

`user`, the effective user's login name, stays as before.

### Commands and Idempotency-Key: GET /api/v1/commands/{id}

Every request that changes something is a **command** in the store
(docs/store.md section 5; docs/server.md, "What version 1 prepares", item 7):
a row with who asked, the Cube,
the action and the target as the audit names them, the request, and a state;
and every protocol command the request puts on the Cube's queue is a **step** beneath it,
written by the queue as it goes.
The audit row of the request names the command in `command_id`.
A line a client of the LAN proxy passes on to the Cube is a command as well,
with no user and no audit row: its `action` is `proxy.radio` (an `s:`),
`proxy.delete` (a `t:`), `proxy.metadata` (an `m:`), … and its `request` the
client's address (`remote`) and the line's letter, for a setpoint also its
`mode`, `temp` where it has one, and `room`; it is `dropped` where the
Cube discarded it.
The log's lines of a command name it (`GET …/log?command=`).

The states are those of docs/design.md section 5:
`queued` while the request runs and nothing has gone to the Cube,
`sent` once a step went to the Cube, or the request was answered `202`
and its run goes on (a restore),
`acknowledged` when the request was answered `2xx` (a step:
the Cube accepted it),
`failed` for a `5xx` (a step: the send failed),
`dropped` for a `4xx` or `503`, nothing sent (a step: superseded by a newer
command with its key, discarded by the Cube, or the server stopped);
at a start of the server every command still `queued` or `sent` is `dropped`,
since the queue it was in is gone.
A restore's command is `sent` with its `202` and takes `acknowledged` or
`failed` from its run, with the run's id, state and counts as its result,
and the `202`'s answer under `answer`, which a replay of its key answers.
An update's `202` hands the work to the helper,
which reports in `GET /api/v1/update`:
its command is `acknowledged` with the answer.

`GET /api/v1/commands/{id}` is one command with its steps,
by its id or by its number,
as the log's `command` and the audit's `command_id` name it,
and for a caller with `audit` with its audit row under `audit`;
the command names a device by its serial number, as the audit does,
and a step by its radio address, the radio command's:

```json
{
  "id": "01a1b0c2-5a3e-7b1c-9d4e-0f1a2b3c4d5e",
  "action": "device.update",
  "target": "device:MEQ0000106",
  "cube": "KEQ0000000",
  "user": "anna",
  "state": "acknowledged",
  "status": 200,
  "request": {"method": "PUT", "path": "/api/v1/cubes/KEQ0000000/devices/0a010d", "query": "", "hash": "…"},
  "result": {"ok": true, "budget": {…}},
  "created_at": "…", "updated_at": "…", "finished_at": "…",
  "steps": [
    {"id": "…", "target": "device:0a010d", "state": "acknowledged", "request": {"key": "", "priority": 1, "lines": 2, "radio": 2, "wakeup": true, "room": 6, "reconnect": false}, "result": {"discarded": false, "budget": {…}}, "created_at": "…", "finished_at": "…"},
    {"id": "…", "target": "device:0a010d", "state": "acknowledged", "request": {…}, "result": {…}, "created_at": "…", "finished_at": "…"},
    {"id": "…", "state": "acknowledged", "request": {"key": "metadata", "priority": 2, "lines": 1, "radio": 0, …}, "result": {…}, "created_at": "…", "finished_at": "…"}
  ]
}
```

A step's `result` also gives `answers`,
the Cube's answer to each of its lines in order up to the first failure (`S:`
for a radio line, `A:` for `t:`), and `discarded_line`,
the line the Cube discarded, where it discarded one;
a step that failed has its `error`, with its `code` and `params` where it has
them ("Errors").

Needs `read`; a user without `audit` sees its own commands only,
and another's is `404`.
A scoped user sees its own commands of the rooms of its scope alone,
in a short form ("The filtered routes", under "A scoped user").

**A heating unit's command** (`unit.set`, `unit.action`;
"Commands to a unit", under "Units") has a rule of its own:

- its author reads it, also without `read`, holding `units.control` or `units.read`;
- so does a holder of `audit` who sees the unit ("Who sees a unit"),
  and, where the unit is unknown (none is kept under the id the command
  names), a holder of `audit`;
- a refused command is judged by the unit its `target` names, as a sent one;
- a caller through an integration, the author and a holder of `audit` among them,
  reads it only while it sees the unit, so never where the unit is unknown;
- a scoped user reads none.

Every other caller with `read` gets `404` `command_unknown`.
A caller without `read` gets one answer for every command it may not read,
a Cube's, a unit's and an id that no command has:
`403`, the refusal that names `read` as missing.
The command has no `cube` and no steps,
its `target` is `unit:<uuid>`,
and its `request` holds, beside the method, the path, the query and the hash,
the `item` (`field:<key>` or `action:<key>`) and the `value` or `params`.
It is `sent` with its `202` and ends `acknowledged`, `failed` or `dropped`,
keeping `status` `202`, with its `result`:
`{"ok": true}`, or `{"ok": false, "code": "unit_refused", "error": "…"}`
("Commands to a unit").
No `command` event is sent on any stream for it;
the log's line of its end names it in `command`.

**`Idempotency-Key`**:
a write route takes the header with a key of the client's choice,
at most 128 characters, kept per user for 24 hours.
A retry with the same key answers what the first request answered,
status and body, with the header `Idempotent-Replayed: true`,
and sends nothing to the Cube; the same key with another request (the method,
the path, the query or the body differ) is `422`,
and one whose request is still running `409`.
An accepted command to a heating unit is the exception:
a retry with its key answers its `202` again
for as long as the key is kept,
also while the command waits for the unit's source, and sends nothing;
a run of another action under that key is `422`.
A key whose request was running when the server stopped is `503`
with the row's `{"error": "server restarted", "code": "server_restarted"}`,
since it got no answer.
A page that lost the connection while a setpoint was on its way retries
with the key and learns the outcome without a second radio command.
A command keeps its answer without `password`, `current_password` and `token`,
so the replay of a new API key's creation answers without the key;
a refusal keeps its `code`, `params` and `error`.
The login, the logout, the stream ticket and the preferences take no key
and are no commands.
Nor do the writes of a unit's labels ("The owner's labels of a unit").

Finished commands are kept for `commands.keep_days` (`GET`/`PUT /api/v1/settings`),
0 for ever, the default;
the key is forgotten after 24 hours whatever the setting.
A command finished longer ago goes with its steps at the next write,
at most once an hour,
and a `PUT` of the setting removes the older ones within moments;
either removes them a few at a time, so that other requests go on meanwhile;
its audit row and its events stay, naming no command.

### GET /api/v1/demand

The heat-demand summary: the rooms of every Cube that call for heat.
It needs `read`, sends nothing to a Cube, and takes no parameter.

```json
{
  "count": 2,
  "stale_count": 1,
  "lowest_setpoint": 20,
  "highest_setpoint": 22,
  "rooms": [
    {"cube_serial": "KEQ0000100", "room_uid": "0190aaaa-0000-7000-8000-000000000001", "actual_temp": 21.4, "setpoint": 20},
    {"cube_serial": "KEQ0000100", "room_uid": "0190aaaa-0000-7000-8000-000000000002", "setpoint": 22, "stale": true}
  ]
}
```

A room calls when **a valve is open or its actual temperature is below its
target**.
The values are those of the room's virtual wall thermostat
("The virtual wall thermostat"):

- `setpoint` is the target, the room's setpoint.
- A valve is open when `valve_pct`, the highest of the room's radiator
  thermostats that have a state, is above 0; a wall thermostat has no valve.
- `actual_temp` is the room's wall thermostat's, else the radiator
  thermostats' median or mean (the room's `temp_method`), stale values left
  out while a fresh one exists.
  Below the target means lower than `setpoint`, not equal to it.
  A room with no actual temperature calls by an open valve alone, and has no
  `actual_temp`.
- A room without a thermostat that has a state does not call.

Hidden rooms and devices count for nothing.
The states are those `GET /api/v1/cubes/{sn}/rooms` shows.
A room judged by old values is listed and counted like any other,
and has `"stale": true` (absent otherwise):

- its Cube is not connected, so that every value is its last one;
- a device whose values the rule used is stale, as `stale` of a device in
  `GET /api/v1/cubes/{sn}/rooms` says (`stale_after`, `stale_after_wall`):
  a radiator thermostat that has a state, whose valve counts,
  or a thermostat the temperature or the setpoint is taken from,
  so also a stale `actual_temp` used where the room has no fresh one;
- such a device has a link error, its valve position being the last one.

A device the Cube holds no state for, one out of date among them,
gives no value and marks nothing.
`rooms` lists the Cubes in the server's order and each Cube's rooms in its
own; `count` is its length, and `stale_count` the number of them that are
stale.
`lowest_setpoint` and `highest_setpoint` are of all the listed rooms,
and absent where none calls (`count` 0, `rooms` `[]`).
`cube_serial` is absent for a scoped principal,
or before the Cube has reported it.
A scoped principal gets the rooms of its scope alone ("A scoped user").

### Units: /api/v1/units

A unit is a heat source that a registered integration bridges:
its fields, options and actions as the source describes them,
and the values it last reported.
Massimo knows no vocabulary of the source.

**Its source writes it**, with the integration's own key alone:
a call for one of its users (`X-MassimoHA-On-Behalf-Of`),
a key of a user the integration made and every other key
get `403` `unit_source_only`,
and so does every request on an open server, which looks at no key.
A unit belongs to the integration under the source's own key of it,
which the writing routes name, so that one integration never writes another's:
the same source key of another integration is another unit.

- `PUT /api/v1/units/{id}`, `{id}` the source's key, puts the whole description,
  as a new unit, available and with no values,
  or as the change of the one there is,
  which keeps its availability and the values that still fit.
  The same description again changes nothing.
  It is an audit row (`unit.describe`), without the request's body,
  and of a refused one with the error's `code` alone as its `error`,
  never its message;
  it writes no command,
  and a line of the unit's log where it changed something
  ("The log's lines of a unit", below).
- `PATCH /api/v1/units/{source_key}/state` takes
  `{"values": {"mode": "Standby"}, "available": true}`,
  the changed values only, either member left out where unchanged.
  A `null` for a field takes its value back:
  the unit then holds none, as a new unit holds none,
  and a `null` for a value it does not hold changes nothing.
  A value of no field, a `null` for one too,
  or one its field's type or options do not allow,
  refuses the whole patch.
  It writes no audit row and no command,
  and a line of the log only where the operating mode changed.
  A unit that was marked unavailable stays so until a patch says `true`.

- `DELETE /api/v1/units/{id}` removes the unit, so that a mistyped key
  does not count for ever; `404` `unit_unknown` for a key without one.
  The unit is in no answer any more, for anyone, and its place is free;
  the same key put again is a new unit, with a new id.
  It is an audit row (`unit.delete`), no command row,
  and a line of the unit's log;
  the unit's waiting commands end ("Commands to a unit", below).
  The store keeps the deleted unit's description, its state emptied,
  while a command or an open alert names it,
  and otherwise at most 32 deleted units of an integration,
  the newest, for their log lines.
  Command rows that named the unit stay, and go on naming it;
  so do log lines while the unit is kept,
  after which they fall to holders of `audit`.

- `GET /api/v1/unit-source-keys` lists the source's own keys of its units,
  `{"source_keys": ["boiler"]}`, the oldest first and no deleted one,
  so that a source that lost track of them can remove the ones it no longer has.
  It answers nothing else of a unit, and writes no audit row.

The writes of a description and a state answer
`{"id": "<uuid>", "source_key": "boiler", "available": true}`,
a delete `{"ok": true}`.

**After a reconnect or a re-enable** a source sends
its description (`PUT`, which changes nothing where it is the same)
and then its state with every value and `"available": true`.
Revoking or disabling marks the units unavailable,
and they stay so until a state patch says `true`:
neither the re-enable, nor a description, nor a patch of values alone does.
They end the units' waiting commands as well.
A unit put anew after a delete is a new unit,
and is available as any new unit is.

```json
{"kind": "heat_source", "lang": "de", "labels": {"de": "Pelletsheizung"},
 "groups": [{"key": "circuit", "labels": {"de": "Heizkreis"}}],
 "fields": [
   {"key": "mode", "role": "mode", "group": "circuit", "type": "enum", "writable": true,
    "labels": {"de": "Betriebswahl"},
    "options": [{"value": "Standby", "labels": {"de": "Standby"}}, {"value": "Heizbetrieb"}]},
   {"key": "holiday_until", "group": "circuit", "type": "date", "writable": true}],
 "actions": [
   {"key": "dhw_once", "labels": {"de": "Warmwasser einmal laden"}, "confirm": true,
    "params": [{"key": "temperature", "type": "number", "unit": "°C", "min": 10, "max": 75, "step": 0.5}]}]}
```

- **Roles:** `mode`, `activity`, `state`, `fault`, `fault_text`,
  `connection`, `outside_temp`, `room_temp`, `room_target`, `dhw_temp`,
  each at most once.
- **Types:** `enum`, `number`, `bool`, `text`, `date` (`YYYY-MM-DD`),
  for fields and parameters alike.
- **Bounds**, a `400` where none other is named:
  a body of 64 KiB at most, a larger one `413` `unit_body_too_large`;
  at most 32 units per integration, a new one beyond `409` `unit_limit`,
  while a write of one it has always passes;
  the source key and every key 1 to 128 bytes of `a`–`z`, `0`–`9`,
  `_`, `.`, `:` and `-`, but not `.` or `..`;
  no control or format character (but the zero-width joiner)
  in a label, a unit of measure or an option's value;
  200 fields, 50 options per field or parameter, 20 actions,
  10 parameters per action;
  256 bytes per label, unit of measure, option's value and text value.
- **Labels** are by language;
  one that is not a language of the web page is dropped.

**Reading** needs `units.read`:

- `GET /api/v1/units` lists the units the caller sees, the oldest first;
- `GET /api/v1/units/{id}` is one of them; `{id}` is the uuid.

```json
{"id": "<uuid>", "kind": "heat_source", "label": "Pelletsheizung", "available": true, "connected": true,
 "updated_at": "2026-12-25T10:00:00Z",
 "groups": [{"key": "circuit", "label": "Heizkreis"}],
 "fields": [{"key": "mode", "label": "Betriebswahl", "type": "enum", "role": "mode", "group": "circuit",
             "writable": true, "control": true,
             "options": [{"value": "Standby", "label": "Standby"}, {"value": "Heizbetrieb", "label": "Heizbetrieb"}]}],
 "actions": [],
 "values": {"mode": "Standby"}}
```

`available` is what the source last said of its unit,
and `connected` what the server sees of the source.
It is `true` while both hold:
a units stream of the source's own key is open
("GET /api/v1/units/events", below),
and the source has made a request with that key within the last 90 s.
Neither member changes the other,
so that a source that dies without saying so leaves `available` as it was
and `connected` `false`.

**A source sends a request at least every 60 s**,
for instance the state patch `{}`, which changes nothing and writes nothing.
Every request the server authenticates with the integration's own key counts,
also one it then refuses for a missing right:
opening the stream or taking its ticket, a description, a state patch,
a delete, a confirmation, the list of its keys.
Not one of a route that needs no key,
nor one refused with `401`, with `429` for a locked address
or with `503` in maintenance.
A call for one of its users (`X-MassimoHA-On-Behalf-Of`),
a request with a key of a user it made,
and an open stream by itself do not.
A source that crashes or is stopped closes its stream, and shows at once;
one that loses power or the network closes nothing,
and shows 90 s after its last request.
After 15 s more, commands to its units are refused.
After a server start every unit reads as not connected,
until its source has made a request and has its stream open.

A source that reads nothing on its stream, not even the comment line,
for 60 to 90 s opens it again.
The server cannot see a stream that died silently beside working requests.

Every `label` is the owner's in the caller's language
(the `ui` preference, else `Accept-Language`),
else the owner's for no language (`default`),
else the source's in the caller's language,
else the source's in the description's `lang` (its primary subtag, `de` of `de-CH`),
else the raw key or value (the source key, for the unit itself).
An action's parameters and their options have the source's names alone.
`control` says that the caller may set the field, or run the action:
it holds `units.control`, and the field is `writable`.

**Who sees a unit**, each rule after the one before:

1. the caller holds `units.read`;
2. it does not come through the unit's own source:
   the integration's key, the users it acts for, the users it made,
   and an integration of the same installation id see none of its units;
3. where it comes through another integration,
   the source's `units_to_integrations` is on;
4. it is not scoped:
   a scoped user reaches no unit route (`404`),
   a user bounded by its maker among them.

A unit that the caller does not see answers `404` `unit_unknown`,
as one that does not exist.
The units of a removed integration are in no answer.
A revoked or disabled integration's units stay, unavailable.

#### Commands to a unit

A caller with `units.control` sets a writable field of a unit it sees,
or runs an action:

- `POST /api/v1/units/{id}/set` with `{"field": "mode", "value": "Standby"}`;
- `POST /api/v1/units/{id}/actions/{key}` with `{"params": {"temperature": 55}}`;
  an action without parameters takes `{}` or no body.

Both answer `202` with the command, `{"id": "<uuid>", "state": "sent"}`,
and take an `Idempotency-Key` ("Commands and Idempotency-Key", above).
The answer says that the command waits for the unit's source,
not that anything was done.

**What is checked**, against the unit's description:

- the field is there and `writable`, or the action is there;
- the value is of the field's type: a `bool`, a `number`,
  a `text` of at most 256 bytes without control or format characters
  (but the zero-width joiner) and without line or paragraph separators,
  a `date` as `YYYY-MM-DD`, or one of an `enum`'s options;
- a number is within `min` and `max`, both included,
  and, where the field has a `step`, a whole number of steps from `min`,
  or from 0 without one (within a millionth of a step);
- every parameter of the action is given and no other,
  each checked as a value is.

The refusals, none of which repeats a value or a parameter sent:

| Status | `code` | When |
|--------|--------|------|
| 400 | `unit_value_invalid` | a value or parameter the description does not allow; `key` names the field or parameter, `reason` is `type`, `option`, `min`, `max`, `step`, `control` or `missing` |
| 400 | `unit_param_unknown` | a parameter the action does not have |
| 400 | – | a body that is not the one above, an unknown member among them |
| 404 | `unit_unknown` | no unit of that id, or one the caller does not see |
| 409 | `unit_unavailable` | the unit is not available |
| 409 | `unit_not_connected` | the unit's source has been not connected (no units stream open, or no request for 90 s) for longer than 15 s; after a server start, counted from it |
| 409 | `unit_command_limit` | 8 commands of the unit wait already (`max`) |
| 413 | `unit_body_too_large` | a body over 64 KiB |
| 422 | `unit_no_control` | no such field, a field that is not writable, or no such action |

A scoped user reaches neither route (`404`).
Each request is an audit row (`unit.set`, `unit.action`)
without its body and without the action's key,
and of a refused one with the error's `code` alone.

**The end.** A command waits 60 seconds for its source's confirmation,
and ends once, with one line of the unit's log:

| State | `result.code` | When |
|-------|---------------|------|
| `acknowledged` | – | the source confirmed it |
| `failed` | `unit_refused` | the source refused it; `result.error` is its text |
| `failed` | `unit_timeout` | the source was sent it and did not confirm it within 60 s |
| `dropped` | `unit_lost` | it did not reach the source within 60 s |
| `dropped` | `unit_deleted` | the unit was removed while it waited |
| `dropped` | `integration_disabled` | the integration was disabled or revoked while it waited |
| `dropped` | `server_restarted` | the server stopped while it waited; found at the next start |

#### A command at the unit's source

A source gets the commands to its units on the units' stream
("GET /api/v1/units/events", below), with its own key,
as `unit_command` events:

```
event: unit_command
data: {"command":"<uuid>","unit":"<uuid>","source_key":"boiler","item":"field:mode","value":"Standby","expires_in":60}
```

| Member | |
|--------|--|
| `command` | the command's id, which the confirmation names |
| `unit`, `source_key` | the unit, by its id and by the source's own key |
| `item` | `field:<key>` of a set, `action:<key>` of a run |
| `value` | of a set |
| `params` | of an action, `{}` for none |
| `expires_in` | the seconds left to confirm it |

The event goes to the source's own key alone,
on the newest stream that key has open,
and needs no `units.read`.
It has no id and is never replayed.
A command written to a stream once is never sent again,
also where the write failed or the stream was cut,
so that nothing runs twice.
One that no stream has been written yet,
made while the source was not connected,
goes to the next stream that connects, the oldest first,
while its time lasts.
Such a command is taken only within 15 s of the source ceasing to be connected
(or of the server's start):
after that it is refused with `409` `unit_not_connected`.
A client that repeats an `Idempotency-Key` gets the earlier answer again,
an earlier `unit_not_connected` or `unit_unavailable` too,
so a retry after the source is back takes a new key.

**The confirmation** is `POST /api/v1/units/{id}/commands/{cmd}`
with `{"ok": true}`, or `{"ok": false, "error": "…"}` (`error` optional,
and only with `false`),
and answers `200` `{"id": "<uuid>", "state": "…"}`, the state the command has.
The own key of the integration that provides the unit alone sends it:
every other caller, a call for one of its users among them,
is `403` `unit_source_only`.
A unit the key does not provide is `404` `unit_unknown`,
and a command that is not that unit's `404` `command_unknown`.
The server keeps the first 200 characters of `error`,
control and format characters as spaces.
The first confirmation ends the command.
A later one changes nothing and answers its state;
an `ok` that comes after a `unit_timeout` or `unit_lost`
is written to the log once (`unit_late`) and settles the alert.

A source acts on a command only within `expires_in`,
and confirms it as soon as it knows the outcome, a refusal included.

#### The log's lines of a unit

What happens to a unit is in the log (`GET /api/v1/log`, a Cube's log
and their streams) as lines of the server's own:

| `kind` | `level` | When |
|--------|---------|------|
| `unit_acknowledged` | info | a command was confirmed |
| `unit_refused` | info | the source refused a command |
| `unit_unanswered` | warn | a command got no confirmation in time (`result` `timeout`) or did not reach the source (`lost`); the only alert of a unit. It is at info, and no alert, where a command made later for the same field or action was confirmed before this one's time was up |
| `unit_late` | info | a success confirmed after that |
| `unit_cancelled` | info | the server ended a command: `reason` is `unit_deleted`, `integration_disabled` or `restart` |
| `unit_mode` | info | the value of the field with the role `mode` changed; a value taken back has no `to` |
| `unit_label`, `unit_label_remove` | info | an owner's label was set or removed |
| `unit_describe` | info | the source put a new or changed description |
| `unit_delete` | info | the source removed the unit |
| `unit_change` | info | any other change of a unit; no request writes one today |
| `unit_settled` | info | a person settled the unit's alert |

The `summary` has the `unit` (its id) and its `name`,
where the line is of one part `item` and `item_name`,
and, as the line has them, `value` or `params`, `from` and `to`,
`value_name`, `from_name` and `to_name` of an option,
`result`, `error` and `reason`;
a `unit_describe` of a new unit's first description has `new` `true`.
The names are those of now, in the reader's language;
a line of a unit that is no longer kept has the ones it was written with.
**The lines that a source alone can cause**, `unit_mode`, `unit_describe`
(the first one of a unit among them) and `unit_delete`, are bounded:
at most 5 of them in 10 minutes for one source key of an integration,
also where the unit was removed and made again under it,
and 64 for all of an integration's keys.
What is over is left out;
at the end of the 10 minutes the newest of it is written,
one of the unit (`unit_describe` or `unit_delete`) and one of its mode,
so that the last state is in the log,
and `left_out` says how many of its sort went unwritten before it.
A line written meanwhile says it instead.
The counts end with the server.

**Who sees a unit's line** is decided by the unit, not by `audit`:
whoever sees the unit ("Who sees a unit", above), a deleted one too,
and reads the log (`read`).
A line whose unit is unknown
(a deleted unit no longer kept, one a restore took away,
or one of a removed integration)
is for a holder of `audit` who does not come through an integration.
A scoped user, a guest of an apartment among them, never sees one,
on a page, a stream or among the alerts.

#### The owner's labels of a unit

The owner's names stand in front of the source's
(AP HeatSource, Block 7; `docs/store.md`, migration 0502).
They are for display alone: values and keys stay the source's.

- The unit itself: `GET /api/v1/units/{id}/labels`,
  `PUT` and `DELETE /api/v1/units/{id}/labels/{lang}`.
- A part of it: `GET /api/v1/units/{id}/items/{item}/labels`,
  `PUT` and `DELETE …/items/{item}/labels/{lang}`.
  `{item}` is `group:<key>`, `field:<key>`,
  `option:<field>:<value>` or `action:<key>`,
  as **one** path segment.
  The keys hold `a`–`z`, `0`–`9`, `_`, `.`, `:` and `-` alone and go as they are.
  An option's `<value>`, any text of the source's,
  goes **base64url** (RFC 4648, section 5, without padding) of its UTF-8 bytes,
  so that no reverse proxy finds a `/` or `..` in it:
  the value `Tag/Nacht` of the field `mode` is
  `…/items/option:mode:VGFnL05hY2h0/labels/de`.
  A browser encodes the UTF-8 bytes (`TextEncoder`), not the string by `btoa` alone:

  ```js
  btoa(String.fromCharCode(...new TextEncoder().encode(value)))
    .replaceAll('+', '-').replaceAll('/', '_').replaceAll('=', '')
  ```

  No other form is taken: a plain or padded value, or bytes that are no UTF-8,
  are `400` `unit_item_encoding`.
  Answers hold values as plain text;
  an error's `item` repeats the path's segment percent-decoded,
  cut after at most 64 bytes with `…`.

A `PUT` or `DELETE` that changes a label sends `unit`
on the units' stream ("GET /api/v1/units/events", below)
to each subscriber who sees the unit, named in its language;
one that changes nothing sends nothing.

All need `rename` and a unit the caller sees ("Who sees a unit"), not `units.control`;
any other unit, a deleted one among them, is `404` `unit_unknown`.
The bodies, answers and languages are those of the other labels ("Labels", below);
a label also holds no format character but the zero-width joiner.

- A `PUT` of an item that the unit's description does not have is `400` `unknown_item`,
  and so is one that two options share
  (a field's key may hold `:`: `a:b` with `c` and `a` with `b:c`).
- An item that leaves the description keeps its labels,
  which show again when it comes back;
  until then `GET` lists them and `DELETE` removes them.
  A `DELETE` of a label not set answers `{"ok": true}`,
  whatever the item of a valid form names.
- A body over 64 KiB is `413` `unit_body_too_large`.

Each write is an audit row (`unit.label`, `unit.label_remove`)
without the request's body, a refused one with the error's `code` alone;
one that changes a label is a line of the unit's log
(`unit_label`, `unit_label_remove`, with `changes.label` and `lang`);
none is a command, and none takes an `Idempotency-Key`.
The row's `path` names an item without an option's value
(`option:<field>:`, of a field's key that holds `:` its part before it),
and holds `…` for a text that is no item's form.
An item of `.` or `..` is no route: `404`, with no redirect.

### GET /api/v1/units/events

The units' stream, a `text/event-stream` of the whole server,
beside the Cubes' and the apartments' own (`units.read`).
It takes a token in a header,
or `?ticket=` of `POST /api/v1/units/events/ticket`
(`{"ticket": "…", "expires_at": "…"}`, single-use and good for a minute),
which opens this stream and no other;
`?lang=` names the language as on a Cube's stream.
A scoped user reaches neither route (`404`), as no unit route.
The own key of an integration opens the stream and takes a ticket
also without `units.read`,
and gets the commands to its units there as `unit_command`
("A command at the unit's source", above).

On connect, one `unit` event per unit the caller sees,
then an event for each change:

```
id: u1abc-7
event: unit_state
data: {"id":"<uuid>","label":"Pelletsheizung","available":true,…}

event: unit_gone
data: {"id":"<uuid>"}
```

| Event | Data | When |
|-------|------|------|
| `unit` | the unit, as `GET /api/v1/units/{id}` answers it | on connect; its description or labels changed; the caller sees it from now on |
| `unit_state` | the unit, likewise | its values or availability changed, or `connected` did |
| `unit_gone` | `{"id"}` | the source deleted it, or the caller sees it no more: the client takes it away |
| `unit_command` | a command ("A command at the unit's source") | to the unit's source alone, without an `id` |

`values` is always the whole of what the unit holds:
a client replaces the unit it shows,
and a field whose value the source took back is not in it.

A unit that becomes unavailable
(its integration was disabled or revoked, or its source says so)
is not gone:
it comes as `unit_state`, or as `unit` where its description changed too,
with `available` false.

A unit is filtered for each subscriber by the rules above, "Who sees a unit",
and named in that caller's language:
the source's own key and an integration from which the units are hidden
get no event of them.
Turning `units_to_integrations` on shows the units to other integrations
(`unit`), turning it off takes them away (`unit_gone`).
An integration enabled again changes nothing,
since its units stay unavailable until their source says otherwise.

Ids are `u<epoch>-<number>`;
of the events on connect only the last carries one, the newest.
A client that reconnects with the last id it read,
in `Last-Event-ID` or `last_event_id`, gets one event for each unit
that changed since, with the unit as it is now;
not every one of these carries an id;
an id the server no longer holds gets a `resync` event,
then the units it sees, and the client drops any other.
So does an id from before the first stream that the same key,
for the same user it acts for, opened:
a new key starts over.
The `resync` event carries an empty `id:`,
so that an `EventSource` forgets its last id;
a client that passes `last_event_id` itself drops it on `resync`,
and every unit it shows.
Cut off before the next id, it then starts over.
Where the server has forgotten the key,
the newest id itself may get `resync` once more.
A `unit_gone` comes only for a unit that the stream sent that key.
A replay may name one that the client does not show,
made and deleted again since its id; the client ignores it.
Another installation id accepted for an integration,
and a restore of a server backup, end every units stream,
and its client gets `resync`.
A comment line every 30 seconds keeps the stream alive,
and at each the caller is asked again whether it is let in,
for `units.read`, not `read`
(a source's own key needs neither).
A caller that has gained or lost `units.control` since the line before
is sent the units it sees again there, as `unit`,
so that their `control` marks are right;
these events carry no id.
A client that reconnects gets the same, before its replay,
where the key was sent events with the other marks
at the id it sends or later:
it may then get a unit it already shows as it is.
The server remembers this and the units it sent for 4096 keys;
past that it forgets those with no stream open, which get `resync`.
A client that falls behind is sent what is queued, then the stream ends;
it is sent none of what the server no longer holds.

### GET /api/v1/cubes

Every configured Cube,
then every Cube discovery found on the LAN that is not configured:

```json
[
  {
    "serial": "KEQ0000200",
    "name": "Ground floor",
    "address": "192.168.1.9",
    "configured": true,
    "source": "env",
    "file_differs": [
      {"field": "name", "variable": "MASSIMO_CUBE_KEQ0000200_NAME", "file": "Downstairs", "store": "Ground floor"}
    ],
    "backups": 10,
    "mac": "00:1a:22:0a:0b:0c",
    "last_seen": "2026-11-04T15:00:02+01:00",
    "connected": true,
    "link": {"state": "connected"},
    "firmware": "1.1.3",
    "rf_address": "0a0104",
    "budget": {"duty_cycle_pct": 4, "free_memory_slots": 50, "updated_at": "2026-11-04T15:28:11+01:00"},
    "pending_radiograms": 0,
    "updated": "2026-11-04T15:28:11+01:00",
    "rooms": 5,
    "devices": 16,
    "queued": 0,
    "cube_time": "2026-11-04 15:28",
    "cube_time_at": "2026-11-04T15:28:09+01:00"
  },
  {
    "serial": "KEQ0000000",
    "kind": "cube",
    "configured": false,
    "address": "192.168.1.23",
    "mac": "00:1a:22:01:02:03",
    "rf_address": "0a0b0c",
    "firmware": "1.1.3",
    "dhcp": true,
    "gateway": "192.168.1.1",
    "netmask": "255.255.255.0",
    "dns": ["192.168.1.1"],
    "proxies": ["192.168.1.40"],
    "host": {"name": "box-a", "url": "https://box-a.example:8443"},
    "backups": 2,
    "found_at": "2026-11-04T14:30:01+01:00",
    "last_seen": "2026-11-04T15:00:02+01:00"
  }
]
```

`configured` tells the two apart.
Both have `backups`, the number of backups the store keeps of the Cube's row
(0 without one, and without a store),
which `GET …/backups` lists also for a found Cube (see Backups);
the answer of a discovery has no such field.
A configured Cube has the fields below; `mac`,
`last_seen` (when it last answered discovery) and `found_address` only once
discovery has seen it: `found_address` is the host it answered from,
which differs from `address` where the server connects through a proxy or to a
fixed address the Cube has left.
`found_elsewhere` says the latter:
a Cube with a fixed address (`follow_discovery` false) that answered the latest
discovery at another address, and neither it nor a proxy at its own,
has `address` (where it answers, with the configured address's port,
ready for a `PUT` of `address`), `configured` and `since`;
it is absent otherwise, and goes at once with a `PUT` of that address or of
`"follow_discovery": true`:

```json
"found_elsewhere": {"address": "192.0.2.24:62910", "configured": "192.0.2.23:62910", "since": "2026-11-04T15:00:02+01:00"}
```

`other_network` is `true` where the address the server connects to lies in none
of this machine's networks, as its interfaces' addresses and netmasks give them,
and absent otherwise, as it is for a host name:
the server reaches it only through a router, if at all.
A Cube with DHCP on and no lease uses its fallback address,
192.168.0.222/16 from the factory (docs/cube-protocol.md),
and refuses a connection from another network;
`massimo cube network -sn <serial> -broadcast -static …` gives it a fixed address
(docs/admin/cli.md).
The networks are read again at most every 30 seconds.

`slots_low` says that the Cube's memory slots stay held:
a radiogram for a device that does not answer holds its slot until the device
answers or the Cube restarts, and one Cube held 49 of its 50 for months.
Each `S:` reply to a radio line and each greeting's `H` line is a reading of the
free slots;
a reading counts while nothing of the server's is in flight to the Cube,
no `s:` line (the server's own or a proxy client's) accepted in the 15 minutes before it,
since its radiogram may still wait for its device's wakeup (an `r:` holds no slot).
Two counting readings an hour apart with fewer than 5 free,
and none with 5 or more in between,
give the Cube's log event `slots` at `warn` (see the log, below)
and `slots_low` with `level` `warn`;
two with fewer than 2, and none with 2 or more in between,
give it at `error` and `level` `error`, once each in a run,
the error without the warning where both come due at one reading.
A reading with 2 or more ends the error,
which is logged as the step back to the warning;
one with 5 or more gives `slots` at `info` and drops `slots_low`.
`slots_low` has `since`, the first reading below 5,
`full_since`, the first below 2, for an error,
`free_slots` at the last reading, and `logged`, when its level was logged.
Below 5 free the server holds each radio command for a while before it sends
it all the same (the log's `hold` with `memory_slots`).
A reboot of the Cube (`POST …/reboot`, below) drops the radiograms it holds.
The server reads no budget of its own for it: the readings are those its writes,
its proxy's clients and its reconnects bring,
the periodic refresh (`server run -refresh`,
or `refresh_interval` in the settings) among them.

```json
"slots_low": {"level": "error", "since": "2026-11-14T07:10:00+01:00", "full_since": "2026-11-14T08:00:00+01:00",
  "free_slots": 1, "logged": "2026-11-14T09:02:00+01:00"}
```

`clock_off` says that the Cube's clock is off the server's (AP ClockWakeup v1.1,
Block 3):
a Cube that reaches its NTP servers is right again within minutes,
so a difference at a greeting says that it does not,
and a wrong Cube clock shifts every programme of the Cube.
At each greeting the server compares the `H` line's date and time,
the Cube's local time to the minute,
with its own clock in the Cube's time zone,
by the Cube's own rules (`config`'s `tz_winter` and `tz_summer`).
The Cube's clock lies somewhere in the `H` line's minute,
so it is off where that whole minute lies more than 5 minutes from the server's:
the Cube's log event `cube_clock` at `warn`, once in a run (see the log, below),
and `clock_off`, while the warning stands.
A later greeting within the 5 minutes gives `cube_clock` at `info`,
which settles the warning and drops `clock_off`.
`clock_off` has `offset_s`, how far the Cube's clock is ahead of the server's,
in seconds and negative behind, to about 30 s,
the `H` line's `cube_time` and the server's `server_time` in the Cube's time zone,
both at the newest greeting,
`since`, the first greeting of the run that found it off,
and `logged`, when the warning was logged.
After a restart a warning in the store stands, with its `since`,
and is not logged again.
`POST …/clock` (below) gives the Cube and its devices the server's time;
`clock_estimate_pct` is what it is expected to cost of the Cube's duty cycle,
in points: 1 per device the Cube holds a valid state for
(`clock_devices_answering`) and 3 per device it does not
(`clock_devices_silent`: no valid state, out of date, or a link error),
the two counts adding up to `devices`
(the server's virtual wall thermostats are not the Cube's devices
and are in neither; AP ClockWakeup v1.3, D19-D),
and `clock_room_pct` the room left below the queue's limit,
at which radio commands wait (95 %), in points,
by the `budget` the Cube last reported, 0 at the limit or above.
The request does not wait for that room (AP ClockWakeup v1.2, D16-A),
so a client shows the estimate next to it before it sends one.

```json
"clock_off": {"offset_s": 390, "cube_time": "2026-11-03 19:51", "server_time": "2026-11-03 19:45:00",
  "since": "2026-11-03T20:45:00+01:00", "logged": "2026-11-03T20:45:01+01:00"},
"clock_estimate_pct": 6, "clock_devices_answering": 6, "clock_devices_silent": 0, "clock_room_pct": 91
```

`problems` lists, where there are any,
the Cube's visible devices with a problem, as `GET …/devices` shows them,
each with its room's name (`room`): a communication or link error,
a battery level (`battery`) weak or low,
or the Cube's flag (`battery_low`) where the server keeps no level,
a window open (with its `window` times);
a client that shows every Cube's problems, such as the web UI's header,
needs no other request.
It is the server's last state, also while the Cube is not connected.
A found Cube has only the fields shown: `address` is the IP it answered from,
its own where a massimo proxy answers for it too (docs/proxy.md),
and `proxies` the other addresses that answered for its serial in the latest run;
`kind` is what answered: `cube`, a Cube (it answered the `N` or `c` request,
or has eQ-3's MAC), `proxy`,
a massimo proxy (it answered the identify request alone,
from a MAC that is not eQ-3's,
or from the address of a massimo server announced on the LAN), or `unknown`,
neither, as on the loopback; a proxy has `serves`,
the serial of the Cube with its radio address, served here or found,
where one is known.
A found Cube whose `address` lies in none of this machine's networks has `other_network`,
as a configured one has (above), in the `cube_found` event too;
a proxy never has it.
`host` names the massimo server that serves the entry:
for a proxy the one at its address, for a Cube the one a proxy of it runs on,
with its instance name (`name`) and the `url` its announcement gives (`_massimo._tcp`,
docs/admin/server.md); it is absent where no announced server matched.
The servers are asked by mDNS beside each run of discovery, for as long,
by multicast, or at the addresses of `-discover-target` where it is set;
the answer of a run that heard none keeps the last.
`found_at` when the server first saw it, `last_seen` its latest answer;
`mac` comes from the host's ARP cache and may be missing.
`gateway`, `netmask` and `dns` are the addresses the Cube uses,
from its answer to the `N` request of this server run's latest discovery that had one,
kept in memory only as `dhcp` is.
`dhcp` says whether the Cube takes its address by DHCP (`true`) or has a static
one (`false`):
discovery asks each Cube that answers for its network configuration (the `c` request,
a read), and the flag is that of its latest answer in this server run;
it is kept in memory only, so it is missing until the Cube has answered `c`,
after a restart too.
To use it, add it with `POST /api/v1/cubes` (below),
or configure it in the settings file (its address,
or its serial with `-sn` or a `_NAME`,
see docs/admin/configuration.md) and restart serve.
The answers of serve's own proxies (docs/proxy.md) are not listed.
A found Cube is listed while it answers:
from its first answer until a complete run of discovery does not hear it,
a search or the periodic one alike;
a run that fails, such as one without the discovery port, changes nothing.
Its row stays in the server's store with its first and latest sighting
(the latest is written once per server run, or when an answer changes the row),
so that a restart does not announce it again;
after a restart it is listed once a run has heard it.
A Cube that was removed (`DELETE`, below) gets no such row:
it is found in memory only, and after a restart once a run has heard it.
Its entry lists the removed rows of its serial, newest first,
as `removed`, each `{"uuid", "name", "removed_at"}`;
`POST /api/v1/cubes` adds it as new, or with `restore` one of them.

`link` says how the server stands with a configured Cube,
beyond `connected`,
with `since` and for a hold `until` where they apply:

- `connected`:
  a connection is up and its greeting read;
- `held`:
  the Cube is lost, its connection held open since the loss,
  until `until` at the latest,
  so that it resumes once the network is back (`server run -cube-hold`,
  docs/admin/server.md);
- `stale`:
  the Cube answers discovery from its address,
  but the server's connections time out, since `since`,
  after the server's side ended the last one;
  the Cube still holds that one, as after an outage of the server's network,
  and lets go after up to about 40 minutes;
  `POST /api/v1/cubes/{sn}/reboot` frees it at once (below);
- `busy`:
  the same signs, the server having left no connection behind;
  another client holds the Cube, such as the MAX! software,
  another server or an integration;
- `rebooting`:
  a reboot was sent (`POST /api/v1/cubes/{sn}/reboot`) since `since`,
  and the Cube has not greeted the server since, until `until` at the latest;
- `offline`:
  none of these, such as a Cube that answers nothing.

`source` says where a configured Cube's configuration comes from:
`env` (taken over from the settings file into the store),
`ui` (changed through the API), `flag` (`-addr` or `-sn`, for this run).
The store wins over the settings file;
`file_differs` lists the file's lines for the Cube whose values differ from the store's,
with the field as this object names it (`name`, `address`, `proxy_address`,
`proxy_serial`, `hidden`), the variable, and both values (lists for `hidden`);
it is absent when the file agrees or has no lines for the Cube.

The configuration the routes below change is in the object too:
`configured_address` (the stored address; empty when the Cube follows discovery,
while `address` is where it connects now),
`follow_discovery` (the address follows the Cube's discovery answers;
always true without an address),
`proxy_address` and `proxy_serial` as stored (empty: the default),
`proxy_listening` (the addresses its proxy listens on now),
`proxy_failing` (its proxy listeners that do not listen, absent where none),
`proxy_enabled` (the Cube's own proxy switch, below),
`proxy_stopped` and `proxy_fixed_by` (below)
and `hidden` (the radio addresses hidden besides room 255).

A Cube's proxy listener runs only where two switches are on:
the setting `proxy.enabled` (see "Settings") and the Cube's own `proxy_enabled`,
on by default and changed by `PUT /api/v1/cubes/{sn}` (below).
`proxy_stopped` says which one keeps the Cube's listener stopped:
`server` (the setting, also where both are off) or `cube` (this Cube's switch).
It is absent where the listener runs, where the Cube has none,
and where `-proxy` decides.
`proxy_fixed_by` is `-proxy` where serve's command line fixes the listeners.
The switches are then stored and stop nothing ([docs/proxy.md](proxy.md)).

A proxy listener that cannot listen,
on an address the host does not carry yet or a port in use,
is tried again until it does ([docs/proxy.md](proxy.md)):
after a second, the wait doubling up to 30 seconds.
Until then it is in `proxy_failing`, not in `proxy_listening`:

```json
"proxy_failing": [{"addr": "192.0.2.10:62910",
  "error": "listen tcp 192.0.2.10:62910: bind: address already in use",
  "error_code": "address_in_use",
  "error_params": {"address": "192.0.2.10:62910",
    "detail": "listen tcp 192.0.2.10:62910: bind: address already in use"},
  "since": "2026-11-13T08:00:00+01:00", "next_try": "2026-11-13T08:02:30+01:00", "tries": 9}]
```

`error` is the last try's, in English,
with `error_code` and `error_params`,
its cause's code and params (see "Errors"),
both absent for an error of no cause the server knows,
as of an address the host does not carry yet;
`since` is the first failure's time,
`next_try` when it is tried again, `tries` the tries so far.

`budget` is what the Cube last reported:
the share of the hourly radio budget already used,
and the free memory slots (each unacknowledged radiogram occupies one).
`max_memory_slots` is the most free slots the Cube has reported,
at least 50: its capacity as far as it is known.
`pending_radiograms` is the number of slots in use,
that is commands the Cube has sent and no device has acknowledged yet,
all 50 when no slot is free, and 0 until the Cube has reported its budget;
a setpoint shows in a device's state once that device has acknowledged it,
and the mode follows only with its next report,
so a non-zero value says the states may still change.
`queued` is the number of commands waiting in the server.
`observed_since` is when the server first heard from the Cube (see the
ages of device values below).
`cube_time` is the Cube's clock, in its own time zone and to the minute,
as its greeting told it at the last connect,
and `cube_time_at` when the server read it:
the clock moves on by the time since, and the two say how far it is off.

The Cube reports its budget only in the answer to a radio command and when a
connection starts,
so `budget` and `pending_radiograms` do not change on their own while devices acknowledge.
After radio writes through the API,
once the devices had two minutes and the re-reads below are done,
the server reconnects to the Cube for a fresh report if radiograms were still pending,
at most every 15 minutes and only while the periodic refresh (`server run -refresh`) is on;
the stream then sends `hello` and `connected`,
and `connected` is false for the moment of the reconnect.
Likewise the Cube changes a device's configuration only once the device has
acknowledged a write, which took one to four minutes on hardware:
after a configuration,
programme or room write the server reads the device's configuration again after 15 s,
30 s, 1, 2 and 2 minutes, until it changed,
a write that changes nothing once only ("Writes confirmed by the devices"),
and the stream sends a `config` event when it does.
Until then `GET …/devices/{rf}` and the room configuration show the old values.

### POST /api/v1/cubes, PUT and DELETE /api/v1/cubes/{sn}

The Cubes the server serves are rows of its store (docs/store.md), and
these routes change them while the server runs; each needs the store
and answers 503 without one.

`POST /api/v1/cubes` with `{"serial": "KEQ0000000"}` serves a Cube from now on:
one discovery found, or one given by serial.
Any field of `PUT` can come with it.
Without an address the Cube follows discovery,
starting at the address discovery saw last, else after the next search.
The answer is `201` with the Cube object; a Cube served already is `409`.
A Cube that was removed is added as new,
a row of its own without the removed rows' history,
unless `"restore": "<uuid>"` names one of the removed rows its found entry lists:
that row is served again with its settings, log, backups, rooms,
commands and audit, the body's other fields changing its settings
(StoreRaise.D11-A). A `restore` that names no removed row of the serial is
`404`, one for a serial with a row that is not removed `409`,
and in a `PUT` it is `400`.

`PUT /api/v1/cubes/{sn}` with any of

```json
{"name": "Ground floor", "address": "192.168.1.9", "follow_discovery": false,
 "proxy_address": "192.168.1.49", "proxy_serial": "LEQ0000000", "hidden": ["0abc12"]}
```

changes those fields and leaves the others; an unknown field is `400`,
so a typo is not taken for "no change".
`"proxy_virtual": true` makes the Cube's proxy show its clients the rooms'
virtual wall thermostats (docs/proxy.md, "Virtual wall thermostats"),
off by default;
the Cube object says it as `proxy_virtual`.
`"proxy_enabled": false` stops the Cube's proxy listener,
`true` starts it again,
at the address and with the discovery serial it had.
A listener the switch stopped is kept as it was,
not worked out again from the row.
The Cube object says it as `proxy_enabled`,
and `proxy_stopped` says why a listener is stopped.
Stopping frees the port at once and closes the clients connected through it.
The change is one `change` line of the audit, field `proxy_enabled`,
and needs `cubes`.
The row's `source` becomes `ui`, and the change applies at once:
a new address reconnects,
a new proxy address or serial restarts that Cube's proxy listener
(one that cannot listen yet answers with `proxy_failing`, and is tried again),
a new hidden list hides (or shows) the devices in the API, the UI and the proxy.
An empty `address` makes the Cube follow discovery.
An empty `proxy_address` means `:62910` when the Cube is the only one
and nothing else listens, otherwise no proxy.
With `-proxy` on serve's command line the listeners stay as given there,
and a changed proxy address applies at the next start without `-proxy`.
Taking the settings file's value of a `file_differs` entry is a `PUT` of that value.
The answer is the Cube object.

`DELETE /api/v1/cubes/{sn}` stops serving the Cube:
its connection and its proxy stop,
and its row is removed, kept in the store with its history.
Discovery lists the Cube as found while it answers, with that row in `removed`;
`POST` adds it again, as new or, with `restore`, as the removed row;
a line in the settings file does not bring it back by itself.

A Cube served by serial for this run only (`-sn` without a row)
is not in the store and answers `409` to `PUT` and `DELETE`; `server run -addr`
runs without a store, so these routes answer `503` there.

### GET and PUT /api/v1/settings

A change of `auth.key_idle_days`, and `auth.password_login` turned on,
ask for the password ("The password asked again"),
and are refused through an integration (`403 setting_not_integrations`).

The server's settings in the store:

```json
{
  "stale_after":       {"value": "50h", "default": "50h", "set": false, "in_effect": "50h", "applies": "now"},
  "stale_after_wall":  {"value": "24h", "default": "24h", "set": false, "in_effect": "24h", "applies": "now"},
  "poll_interval":     {"value": "10s", "default": "10s", "set": false, "in_effect": "10s", "applies": "restart"},
  "refresh_interval":  {"value": "6h",  "default": "6h",  "set": false, "in_effect": "6h",  "applies": "restart"},
  "discover_interval": {"value": "30m", "default": "30m", "set": false, "in_effect": "30m", "applies": "restart"},
  "duty_wait":         {"value": "10m", "default": "10m", "set": false, "in_effect": "10m", "applies": "restart"},
  "window_warn_after": {"value": "5m",  "default": "5m",  "set": false, "in_effect": "5m",  "applies": "now"},
  "window_alert_after": {"value": "10m", "default": "10m", "set": false, "in_effect": "10m", "applies": "now"},
  "clock_warn":        {"value": "15m", "default": "15m", "set": false, "in_effect": "15m", "applies": "now"},
  "clock_error":       {"value": "30m", "default": "30m", "set": false, "in_effect": "30m", "applies": "now"},
  "update.channel":    {"value": "alpha", "default": "alpha", "set": false, "in_effect": "alpha", "applies": "now"},
  "update.auto":       {"value": "off", "default": "off", "set": false, "in_effect": "off", "applies": "now"},
  "update.auto_window": {"value": "03:00-05:00", "default": "03:00-05:00", "set": false, "in_effect": "03:00-05:00", "applies": "now"},
  "serverbackup.time": {"value": "03:30", "default": "03:30", "set": false, "in_effect": "03:30", "applies": "now"},
  "server.time_zone":  {"value": "Europe/Zurich", "default": "Europe/Zurich", "set": true, "in_effect": "Europe/Zurich", "applies": "now"},
  "node.id":           {"value": "01a1ae5a-6bee-7ed4-bb4e-3baa2c43fe55", "set": true, "read_only": true},
  "tenant.id":         {"value": "01a1ae5a-6bee-7edb-b3d5-390730e9e1c5", "set": true, "read_only": true}
}
```

`value` is the store's, or the default when `set` is false;
`in_effect` is what this run uses, which a serve flag (`-poll`, `-refresh`,
`-discover-interval`, `-stale-after`) overrides for one run;
`fixed_by` then names the flag.
A `PUT` of a key a flag fixes is stored and answered as any other,
and leaves `in_effect` the flag's:
a start without the flag takes the stored value.
`applies` stays the setting's own, `now` for a stale threshold,
and `fixed_by` wins over it for the run.
`server run -poll 0` asks the Cubes for their device lists never,
`in_effect` `"0"` and `fixed_by` `-poll`, while the setting keeps its range.
`poll_interval` is how often the server asks each Cube for its device list,
10 seconds by default, which costs no radio time;
`refresh_interval` how often it connects to each Cube anew and reads everything
the Cube holds, 6 hours by default;
`discover_interval` how often it looks for Cubes on the LAN,
30 minutes by default;
`duty_wait` how long radio commands wait while a Cube's duty cycle is used up
before the server reads the Cube's budget again by a new connection,
which costs no radio time, 10 minutes by default:
the duty cycle falls within the hour (docs/cube-protocol.md),
so the server does not wait for the next full hour,
and holds again while it is still used up.
`stale_after` is when a radiator thermostat that has not changed counts as stale,
50 hours by default, since an idle one changes its entry once a day and not on
its decalcification day (docs/cube-protocol.md, "How devices report");
`stale_after_wall` the same for a wall thermostat, 24 hours by default;
both apply at once, the intervals at the next start.
`window_warn_after` and `window_alert_after` are how long a window may stay open
before it counts as open too long,
a warning and then an alert (5 and 10 minutes, 1m to 24h,
the alert not under the warning, at once; a device's `window`, above).
`clock_warn` and `clock_error` are how far off a device's clock may be
before it counts as a warning and then an error (15 and 30 minutes, 5m to 3h,
the error above the warning, at once; a device's `clock`, above):
a device's level follows a change at once, its log at its next switch point.
`commands.keep_days` is how many days finished commands are kept (see Commands),
a number, 0 for ever, the default, at most 3650, and applies at once:
a lower value removes the older finished commands within moments;
`log.keep_days` how many days the Cubes' events are kept (see `GET …/log`),
30 by default, 0 for ever, at most 3650, and applies at once:
a lower value removes the older events within moments;
`audit.keep_days` how many days the audit's rows are kept (see `GET /api/v1/audit`),
365 by default, 0 for ever, at most 3650, at once too,
an `audit_pruned` line in the log saying how many went;
setting it, a value or `null`, needs `audit` as well as `settings`,
so that no one who may not read the audit clears it by a low value:
without, the request is refused, `403` `capability_required_to_set`,
before any of its keys is written.
The backups' settings are whole numbers that apply at once (see Backups):
`backups.auto_min`,
the minutes without a change before the automatic backup (60, 1 to 10080),
`backups.auto_max`, the minutes after the first change at the latest (120,
1 to 10080),
a request that leaves `backups.auto_min` above `backups.auto_max` answering
`400` with nothing written; `backups.keep_days_auto`,
the days an automatic backup is kept (90), `backups.keep_days_manual`,
the days the others are kept (365), 0 for ever and at most 3650,
and `backups.keep_newest`,
how many of a Cube's newest backups are kept whatever their age (10, 0 to 1000);
a change of the last three prunes at once.
`auth.key_idle_days`, 0 by default for off, 0 to 3650,
is how many days an API key may stay unused before it ends, its session with it,
counted from its last use, its session's included, or its making (Tokens, above;
AP KeyLife, Block 3, D2-A); it applies at once,
so a key unused for longer ends at its next check,
and a key kept from it and the settings file's key never end by it.
A value other than the stored one asks for the password (Authentication,
"The password asked again"; AP KeyLife v1.3, D22-A),
and a call through an integration that changes it is `403`
`setting_not_integrations` (D34-A), since it keeps leaked keys alive.
`auth.password_login`, true by default, says whether `POST /api/v1/login`
takes a password, and applies at once:
off, it answers `403`, the start of a sign-in by OPAQUE says `"v1": false`,
and the users sign in by OPAQUE alone, so that no password crosses;
the API keys are not touched.
A user still of `auth_version` 1 cannot sign in then,
until someone with `users` sets a password for it.
`integrations.requests`, true by default,
says whether integrations may ask to be registered (`POST /api/v1/integrations/requests`),
and applies at once; the announcement's `reg` says it on the LAN.
`auth.keep_open`, false by default,
says that a server without regular users is kept open on purpose,
and applies at once: `GET /api/v1/me` then says `kept_open`,
and the web UI does not ask for the first owner.
The web UI sets it from the sign-in card once the page's own address is entered,
and System settings → Users turns it off again (docs/use/web-settings.md).
It changes nothing about who is let in:
the local network alone, as on any open server (Authentication).
It counts only while the server has no regular users:
the first regular user removes it, however it is made (the API,
`massimo user add`, `MASSIMO_API_TOKEN`, a sign-in through a provider),
and so do the server's start and a reload of the settings file where they find
regular users beside it; the log says `keep-open setting removed`.
An integration approved and its users leave it as it is.
With regular users, `in_effect` is `false`, and `true` is `409`;
`false` and `null` are taken.
`auth.user_names`, `any` by default (`email`, `email_mx`; "Users"),
says which form a new login name must have; it applies at once
(another value is `400 setting_choice_bad`).
`auth.reset_settle_by_other`, true by default, says that the finding of a reset
of a second factor that a user made is settled by an owner alone
("GET /api/v1/log/alerts"); it applies at once, and only a
user of the role owner writes it, a value or `null` (`403 setting_owner_only`);
each change is a row of the audit, as every settings write is.
`auth.password_reveal`, true by default,
says whether the web UI's password fields offer their eye,
a button at a field's end that shows the password as it is typed,
and applies at once (AP MobileApp, D84-A): off, no field shows one,
the browser's own eye hidden either way;
`GET /healthz` says it as `password_reveal`,
since the sign-in reads it before anyone signs in,
and System settings → Users has its switch (docs/use/web-settings.md).
`proxy.enabled`, true by default,
is the switch of every Cube proxy listener
and applies at once ([docs/proxy.md](proxy.md)).
Off stops every listener, frees its port,
closes the clients connected through it and takes it out of the discovery answers.
On starts again the listeners of the Cubes whose own `proxy_enabled` is on,
each at the address and with the discovery serial it had.
`in_effect` says whether the listeners are enabled.
Where serve's `-proxy` fixes them, `fixed_by` is `-proxy`:
the value is stored and stops nothing,
and the next start without `-proxy` takes it,
`in_effect` then saying whether a listener runs at all (`false` for `-proxy off`).
It needs `settings`, as the other switches do.
An integration that holds `settings` or `cubes` may stop the proxy too,
and with it Home Assistant's own `maxcube` integration,
which reads through it.
`page.cubes_loaded`, `auto` by default, says how many Cubes a page loads at once:
`all`, every Cube served, or `one`, one card open at a time,
whose rooms alone are read and followed (docs/use/web-rooms.md);
`auto` is `one` on a box of one processor core and an ARM processor,
a Raspberry Pi 1 or the first Pi Zero, else `all`.
It applies at once, `in_effect` saying `all` or `one`,
and `auto` saying what `auto` is on this server.
The server reads every Cube whatever it says.
`announce`, `auto` by default,
says whether the server announces itself on the LAN by mDNS (docs/admin/server.md,
"The announcement on the LAN"):
`on`, `off`, or `auto`, on unless it listens on a loopback address;
it applies at the next start, `in_effect` saying `on` or `off` for this run,
and where `-announce` or `MASSIMO_ANNOUNCE` decides instead,
`fixed_by` names it;
it is `the app` where an app carries the server
and gives the announcement by an option of its own (`docs/app.md`, "The core").
`update.channel` is the update channel (see `GET /api/v1/update`),
one of `devel`, `nightly`, `alpha`, `beta` and `stable`,
the build's flavour by default, and applies at once;
`MASSIMO_UPDATE_CHANNEL`, where set, is used instead, as `in_effect` shows.
`update.auto` says whether the box installs a release by itself:
`off`, the default, or `night`,
inside the window `update.auto_window`, `HH:MM-HH:MM` in the server's time,
`03:00-05:00` by default, at least 30 minutes, its end past midnight allowed
(`23:30-01:30`); both apply at once (see `GET /api/v1/update`, `auto`).
`serverbackup.time` is the daily time of the server's own backups, `HH:MM`
in the server's time, `03:30` by default; it applies at once ("Server backups").
`server.time_zone` is the server's time zone (AP Apartments v1.4, Block 4, D51-E):
a zone's name Go loads, such as `Europe/Zurich`,
or a fixed offset from UTC such as `+01:00`
(Go's zone database is part of the binary,
so any host loads any name, Windows included).
The apartments' stays are local date-times read in it
where an apartment names no zone of its own ("Apartments").
The server writes it once, at the first start that finds none
(a new store, or one upgraded), with the system's own zone:
its IANA name (from `TZ`, the link `/etc/localtime`, or on Windows the registry's zone
key mapped by CLDR's `windowsZones` table),
else its current fixed offset such as `+02:00`;
no later start overwrites it, and `null` in a `PUT` sets the system's zone again.
It applies at once. A value that does not load is `400 setting_zone_bad`.
`UTC`, a fixed offset, `GMT`, `Etc/*`
and a name that names no place (`CET`, `EST5EDT`)
name no place, so the server cannot know the place's rules, summer time among them:
the log gets a line `time_zone` at warn,
`{"zone": "UTC", "occasion": "created"}` (or `"changed"`),
once at the creation or at a change to such a value,
not at each start; a line the log lost while the zone is still not named
(a restore, or a crash before the log wrote it) is told again
at a start and by the minute check,
which also settles an open line, recorded or not, where the zone is named.
It is a log alert (`GET /api/v1/log/alerts`)
that a change to a named zone (an `Area/Location` name outside `Etc/`)
settles itself, by a line `time_zone_ok`,
and that a holder of `settings` may settle by hand
(`POST /api/v1/log/alerts/{id}/settle`;
anyone else is `403 alert_settle_forbidden`,
and the alert's `settle` is left out for them).
A warning settled by hand stays settled
until the setting changes to such a value again.
`labels.languages` lists the languages the web UI offers a label in
(AP Apartments v1.4, Block 6, D20-A; "Labels"): any of `de`, `en`, `fr`, `it`,
`nl` and `pl`, empty by default. `PUT` takes an array, `["de", "en"]`, or the same
as a comma-separated string, and `GET` answers it as one, `"de,en"` (`""` for none),
in that fixed order, a language given twice once; a code that is none of the six is
`400 setting_choice_bad`; `null` or an empty list is none.
It applies at once, and a narrowing deletes no label: the labels of a language no
longer listed stay in the store and still resolve; the page only shows no row for them.
`GET /api/v1/me` carries it as `label_languages` (absent for none) to a caller that holds
`rename`, `apartments` or `roles`, and so needs no `settings`; to no other.
`PUT` takes an object of keys and durations,
`{"stale_after": "36h", "refresh_interval": null}`,
with `null` for the default and `"0"` to switch the refresh or the periodic discovery off.
A number setting takes a JSON number, or the number as a string,
`auth.password_login`, `integrations.requests`, `auth.keep_open`,
`auth.password_reveal`, `auth.reset_settle_by_other`
and `proxy.enabled` `true` or `false`,
`auth.user_names` `any`, `email` or `email_mx`,
`announce` `auto`, `on` or `off`, `page.cubes_loaded` `auto`, `all` or `one`,
`update.channel` a name,
`update.auto` `off` or `night`, `update.auto_window` a window as above,
`serverbackup.time` a time `HH:MM`, `server.time_zone` a zone as above,
and `labels.languages` a list of languages as below.
The ranges: `stale_after` and `stale_after_wall` 1h to 720h,
`poll_interval` 10s to 1h, `refresh_interval` 10m to 168h,
`discover_interval` 1m to 24h, `duty_wait` 1m to 1h,
`window_warn_after` and `window_alert_after` 1m to 24h,
`clock_warn` and `clock_error` 5m to 3h.
Every value is checked before any is written.
The answer is that of `GET`.

### POST /api/v1/cubes/{sn}/reboot

Reboots the Cube: the server sends it `R` on UDP port 23272 (`docs/cube-protocol.md`,
"Cube UDP protocol"), from its discovery socket,
where the Cube's answer arrives.
The Cube is gone for about a minute and then takes a connection again;
one that still holds an old connection (`link` `stale`, above)
does so otherwise only after up to about 40 minutes.
A restart drops the radiograms the Cube has not delivered,
and its rooms refuse commands for a while after it,
until their devices have reported:
the server never reboots a Cube by itself,
and while radiograms are pending as the Cube last said (`pending_radiograms`),
the request names the count it accepts to drop:

```json
{"pending": 3}
```

A request without it, or with fewer, is `409`,
naming the count and when the Cube said it.
A Cube that another client holds (`link` `busy`) restarts too,
and that client may take it again before the server does.
The answer is `202`:

```json
{"sent": true, "answered": true, "status": 2}
```

`answered` says whether the Cube answered within a second,
`status` its answer's status, 2 for restarting (firmware 1.1.3),
null without one.
The client's `link` is `rebooting` until the Cube's greeting,
three minutes at most, and the server's log has no loss for it.
`409` also comes while the Cube's serial or address is not known yet,
`502` when `R` could not be sent.
`massimo cube network -reboot` sends the same request without the server
(docs/admin/cli.md).

### POST /api/v1/cubes/{sn}/refresh

Reads the Cube again at once,
as the periodic refresh does every `refresh_interval` (the settings, above):
the server ends its connection to the Cube and connects again,
and the Cube's greeting replaces what the server holds of it,
its rooms, its devices with their state and battery flags, and its budget.
The reconnect goes through the Cube's queue, after the commands before it,
so that it cuts none off;
it sends nothing by radio and takes no memory slot.
It needs no body, and the capability `restart`.
The request waits for the new greeting, a minute at most once its turn has come,
and answers `200`:

```json
{"ok": true, "budget": {"duty_cycle_pct": 5, "free_memory_slots": 49, "updated_at": "…"}}
```

`budget` is the one the new greeting brought.
The server's log says `snapshot refreshed` with `asked` and the user,
and the Cube's log has the request as a change, with who made it.
`409` comes while the Cube reboots (`link` `rebooting`),
whose greeting after the reboot reads it again,
while the Cube's serial or address is not known yet,
and when a newer refresh took the request's place before its turn;
`502` when the reconnect failed:
the Cube did not greet again within the minute, as when it is not reachable
or another client holds it (`link` `busy`),
or the server still holds a lost connection to it (`link` `held`).
The error names the reconnect's error and the `link` after it.

### POST /api/v1/cubes/{sn}/clock

Sets the Cube's clock to the server's time, with the capability `cubes`
(AP ClockWakeup v1.1, D2-A):
a wrong Cube clock shifts every programme of the Cube.
The server sends `v:<rules>,<time>`:
the Cube's own time-zone rules, as its `config` has them (`tz_winter`,
then `tz_summer`), in base64,
and the server's time as the line goes,
in seconds since 2000-01-01 00:00 UTC as 8 hex digits.
On the test Cube (firmware 1.1.3, docs/cube-protocol.md) the Cube answered `A:`,
its `H` line showed the time set,
and on its own it then used points of its duty cycle within a minute,
after which the wall thermostat showed the new time.
Seven readings (docs/cube-protocol.md, "The Cube's clock pushed to its devices")
put a device that answers at about 1 point and a silent one at 2½ to 3.
So the request is expected to cost 1 point per device the Cube holds
a valid state for and 3 per device it does not (no valid state,
out of date, or a link error), the server's virtual wall thermostats left out:
`estimate_pct`, the Cube's `clock_estimate_pct`, from the counts
`devices_answering` and `devices_silent` (AP ClockWakeup v1.3, D19-D).
The Cube's queue holds the line for its normal holds alone, as a radiogram:
while the duty cycle is at its limit of 95 % or above
(the log's `hold` with `reason` `duty_cycle`,
the budget read again after each wait, `duty_wait`),
and while too few memory slots are free;
it does not wait for room for the estimate (AP ClockWakeup v1.2, D16-A).
A client shows the estimate next to the room left (the Cube's `clock_room_pct`),
and the person decides:
where the push uses up the room left,
the queue then holds the other radio commands until the duty cycle falls again.
The line is built again as it is sent,
so that a hold does not make it carry an old time;
one still held when the request ends, after two minutes, is not sent.
A second request replaces one still waiting in the queue, which answers `409`.
It needs no body, and answers `200`:

```json
{"ok": true, "accepted": true, "line": "v:R01UAAAKAAMAAAAAQlNUAAADAAIAAA4Q,327cf7b8",
 "time": "2026-11-03T19:51:20Z", "devices": 6, "devices_answering": 6, "devices_silent": 0, "estimate_pct": 6,
 "budget": {"duty_cycle_pct": 4, "free_memory_slots": 50, "updated_at": "…"}}
```

`accepted` says whether the Cube answered the line with `A:`;
`time` is the server's time the line carries;
`budget` is the one the Cube last reported, an `A:` carrying none.
Once the Cube took the line,
the Cube's log has `clock_set` (see the log, below),
the push to its devices, which can change their clocks,
and the server reads the Cube again 15 s later, as `POST …/refresh` does:
its greeting's clock settles a `cube_clock` warning where it agrees.
The Cube's NTP, where it reaches its servers,
sets its clock again within minutes,
and that sends nothing to the devices (docs/cube-protocol.md).
`409` comes while the Cube reboots (`link` `rebooting`),
while its serial or address is not known yet,
and when a newer request took the request's place before its turn;
`503` `cube_not_connected_yet` before the Cube's greeting brought its rules;
`502` when the line could not be sent,
or the request ended while the line was held.
The audit row's action is `cube.clock`, and the log shows a **change** line.

### POST /api/v1/cubes/discover

Looks for Cubes on the LAN now (UDP discovery, about three seconds) and
answers with every Cube that answered, configured or not, once each,
at its own address where a proxy answered for it too, as the
objects of the found Cubes above.
After a run that went through,
the server dials every Cube it serves that is not connected,
whether that Cube answered the run or not:
at once rather than after the rest of its wait between two tries,
or after the dial already in flight
(the answer does not wait for the connections;
`GET /api/v1/cubes` shows them).
A connection the server holds open after a loss (`link.state` `held`)
is left as it is and not dialled anew.
The search counts there all the same:
a hold that does not resume ends once the Cube
has answered at the held address for a while (three minutes),
and an answer from another address moves a Cube that follows discovery
(one with a fixed address is listed as `found_elsewhere`).

```json
{
  "ran_at": "2026-11-04T15:00:00+01:00",
  "found": [
    {"serial": "KEQ0000200", "configured": true, "address": "192.168.1.9", "mac": "00:1a:22:0a:0b:0c",
     "rf_address": "0a0104", "firmware": "1.1.3", "found_at": "2026-11-04T14:30:01+01:00", "last_seen": "2026-11-04T15:00:02+01:00"},
    {"serial": "KEQ0000000", "configured": false, "address": "192.168.1.23", "mac": "00:1a:22:01:02:03",
     "rf_address": "0a0b0c", "firmware": "1.1.3", "dhcp": true, "found_at": "2026-11-04T14:30:01+01:00", "last_seen": "2026-11-04T15:00:02+01:00"}
  ]
}
```

The server's own proxies are never among them:
an answer from this host with a configured Cube's serial is left out,
and so is one from any address with the serial a proxy of this server answers
with (`proxy_serial`), unless a Cube gave it.

No body.
A call while a run is going waits for the run after it,
which starts as that one ends and which every call that came meanwhile shares,
the same `ran_at`: a run sends its requests as it starts,
so the answer is never that of a run begun before the call,
and such a call takes up to twice the wait, about six seconds.
While another program on the server's host searches for Cubes on UDP 23272,
such as the original software, a run waits for it,
up to 30 seconds (docs/proxy.md, "Discovery"),
and a run it interrupts lists only what it heard before.
`503` when the server cannot have the discovery port (UDP 23272,
the only one the Cubes answer to, or the address of `server run -discover-listen`),
for example because another program holds it.
`serve` also runs discovery at the start and every 30 minutes (`-discover-interval`,
`0` for on request only),
and every minute while a Cube configured by serial has no address yet.
A Cube whose connection is lost is searched for at the loss and every minute
until it is back, since it may have taken another address:
one following discovery always, one with a fixed address
where `-discover-interval` is not `0`,
which then logs that it answers from another address.
The first time a Cube that is not configured answers,
and again when it answers after a complete run without it,
every Cube's event stream sends `cube_found`; a Cube found before a restart
is not announced again after it:

```
event: cube_found
data: {"kind":"cube_found","cube":{"serial":"KEQ0000000","configured":false,"address":"192.168.1.23",…},"time":"…"}
```

A found Cube that does not answer a complete run leaves the list of `GET /api/v1/cubes`,
and serve's log says "cube gone from the LAN";
the stream sends nothing for it.

A configured Cube that answers from another address than configured is logged,
at Warn when that is new or the address it answers from changes,
at Debug for the runs that repeat it,
and shows as `found_elsewhere` (above);
one configured by serial only, without an address, follows discovery:
it keeps its address while that answers,
else takes the address of a proxy that answers for it
(a proxy answers only while its serve holds the Cube,
whose one LAN connection is then taken),
else the Cube's own, and reconnects when that changes, at most once a run.
An answer that is neither a Cube's nor a proxy's for sure
(no answer to `N` or `c` and no MAC, docs/admin/cli.md "Command line")
is taken only by a Cube without an address yet.

### GET /api/v1/cubes/{sn}

The same object with `config` (portal URL and flag, push button settings,
time zone rules) and `room_list`, the rooms as below.

### GET /api/v1/cubes/{sn}/rooms

Rooms with their devices and live states,
each with its `room_uid` and the devices the view (`devices=`, see
"The virtual wall thermostat") shows:

```json
[
  {
    "id": 5,
    "name": "Bad",
    "ready": true,
    "thermostat": "0a0102",
    "comfort_temp": 21,
    "eco_temp": 17,
    "min_setpoint": 4.5,
    "max_setpoint": 30.5,
    "devices": [
      {
        "rf_address": "0a0102",
        "type": "radiator_thermostat",
        "name": "Thermostat Bad",
        "room_id": 5,
        "serial": "JEQ0000502",
        "reported": true,
        "state": {"mode": "auto", "setpoint": 22, "valve_pct": 0, "battery_low": false, "error": false, "link_error": false},
        "comfort_temp": 21,
        "eco_temp": 17
      }
    ]
  }
]
```

Device types: `radiator_thermostat`, `radiator_thermostat_plus`,
`wall_thermostat`, `shutter_contact`, `eco_switch`.
Each device in a view of rooms or devices, and in the events' states,
carries its `uid` (AP Apartments v1.4, Block 7): the uuid of its live life,
which the apartment's device routes take ("The apartment's view");
a virtual wall thermostat has none, and neither has a device the server has
no life for.
`reported` says whether the Cube holds state for the device;
it is false for every device after a Cube restart until the device transmits
again (window contacts only do so on a window change),
and `state` is then absent.
It is false too for a device the Cube has not heard for some minutes,
whose entry the Cube marks out of date (a wall thermostat after about five
minutes of silence, docs/cube-protocol.md):
such a device has `out_of_date: true` and `last_known`,
the values of its last report, as `state` holds them,
with `received` and `last_seen` as old as they are.
`ready` on a room is true when all its devices have reported,
which is the condition for the Cube to accept a room command.
`thermostat` on a room is the radio address of the thermostat whose state is the room's,
the one its virtual wall thermostat takes its setpoint and until from
(the first of its `sources.setpoint`, below; RoomMajority.D9, D19-A):
one of those whose state more than half of the room's thermostats show,
else the one whose mode or setpoint changed last,
else the first of the room's one order,
its master where that is a thermostat of the room, else its wall thermostat,
else its first radiator thermostat;
during a boost the same over the thermostats that do not boost,
so that the room's tile and its virtual wall thermostat show one setpoint.
Where no thermostat of the room has a state,
it is the first of that order, as the room's commands name it;
absent for a room without a thermostat.
The web UI shows the room's set temperature and mode by it,
and between two reads of the rooms by its virtual wall thermostat's `sources.setpoint`,
which that one's `state` events bring;
the room's commands keep naming the first of the order,
the dead passed over, whichever thermostat `thermostat` names.
`comfort_temp` and `eco_temp` on a room are the room's comfort and eco temperatures,
as `GET …/rooms/{id}/config` gives them:
what more than half of its thermostats store, else the first of that order's;
the web UI marks the room's setpoint by them, and each device's by its own.
`min_setpoint` and `max_setpoint` on a room are the room's lowest and highest setpoint,
from the same configuration, absent for a room without a thermostat:
a client offers the room's setpoints within them,
4.5 being OFF and 30.5 ON there as in any setpoint.
`confirmation`, on a device and on a room,
is present while a write to it is not confirmed yet (see "Writes confirmed by
the devices"): its `state` (`pending`, `unconfirmed`),
`since` the Cube took the oldest write still open,
the `fields` not shown yet (the state's names, the configuration's,
and `program.<day>` for a day of the week programme),
and on a room the `devices` that do not show them;
a virtual wall thermostat has its room's.
Thermostats carry `mode` (`auto`, `manual`, `vacation`, `boost`), `setpoint`,
`actual_temp` once the device reported one (the last it reported, kept while
its entries carry none),
`valve_pct` for radiator thermostats, `until` for vacation mode;
shutter contacts carry `window_open`.
A radiator or wall thermostat in a boost has, beside `state`,
`mode_before_boost`, read-only:
the mode it had when the boost began, `auto`, `manual` or `vacation`.
As a device's mode lags, a mode sent to it
by the API, the web page or a client of the LAN proxy
is that mode where the boost begins while the device does not show it yet:
within the five minutes the write has to be shown,
until the device shows it,
and unless it reports a third mode meanwhile, one set elsewhere;
where the device had no mode when it was sent,
the first other one reported counts as the one from before.
A write the Cube refused or discarded is not used,
and the commands of restores, pairing and the room checks are not noted.
Where a boost is sent to a device that still reports an earlier one,
a mode sent since and not shown is named from then on;
the next read gives it, as no `state` event does.
A device the Cube marked out of date right before the boost
counts with its last report's mode.
It is absent outside a boost,
and where the server did not see the boost begin:
it had no state of the device right before it and no such mode sent,
or saw the boost first at a connect,
as a server started during a boost does,
or after a lost connection it held resumed.
It is dropped too where a connect or such a resumption finds a boost
more than 60 minutes, the longest boost, after the one seen began,
or after the last one sent while the device showed it.
The server keeps it in memory alone.
A change made at the device itself
and not reported before the boost cannot be known:
the mode from before the change is named then,
or the one sent, where the device has not shown that yet.
A later boost after a held connection resumed
can name a mode from before a change too,
where the first device list to arrive then was an old answer,
made before the change.
A virtual wall thermostat has none.
A radiator or wall thermostat's entry, beside `state`,
carries `comfort_temp` and `eco_temp`,
its comfort and eco temperatures from its configuration (its C line,
as `GET …/devices/{rf}` gives them under `thermostat` or `wall_thermostat`),
absent where the Cube sent none:
the web UI marks a device's setpoint that is one of them,
as the device's display does, and a room's by the room's (below).
`error` is the device's communication error,
as the original software's UI calls it ("Communication error!"):
the Cube's last radiogram to the device failed,
and the flag stays until it is reset (`r:`) or the Cube restarts,
whatever the device reports meanwhile;
`failed_radiogram`, present with it alone, is
the type of the Cube's last radiogram to the device that failed,
`{"code": 3, "name": "TimeInformation"}`:
the code is byte 4 of the device's entry,
the name the original software's (docs/cube-protocol.md, its `FrameType` list),
absent for a code the list lacks, such as `{"code": 246}`;
nearly always the Cube's own time push (`TimeInformation`),
also a client's radiograms, such as a removal's `RemoveLinkPartner`.
`link_error` is the device's link error, its own report,
in the original software's words
"The radio communication with another MAX! device in this room is disturbed";
it clears with a later report of the device.
The original software names it `transmitError`,
which this API's names do not follow:
they stay `error` and `link_error` (docs/cube-protocol.md,
"Lessons from the hardware days").
`panel_locked` (present when true) is the key lock on the device.
`battery_low` is the device's battery flag as the Cube shows it now;
`battery`, beside `state`, is the level the server keeps from its history:
`ok`; `weak` once the flag has been seen, as a radiator thermostat shows it for
a few minutes under the load of its valve motor days before it stays;
`low` once the flag has stayed for 15 minutes.
A weak device is `ok` again once a long valve move has gone by without the flag:
its next decalcification, a valve move of 50 points or more,
or for a device without a valve a day;
a low one an hour after the flag went, with new batteries.
A low or weak device is also `ok` at once when someone marks its new batteries
once its flag is off (`POST …/devices/{rf}/battery`, below).
The levels outlive a restart:
the server reads back from its log the levels it recorded, as they were,
and the flag's history (docs/cube-protocol.md, "How devices report").
Time the server did not see does not count:
while it was down, or the Cube was lost for over a minute,
a level stays as it was;
after it, a flag needs 15 minutes seen to make a device `low`,
a low one is `ok` after an hour seen without the flag,
and a weak one needs a long valve move or its decalcification after it.
A change of a device's level is a `battery` event in the log,
its `summary` the `level` and the one before (`from`); `low` at warn.
Where someone marked new batteries, its `summary` has `cause` `replaced` too,
and `by` names who marked them.

`clock`, beside `state`, is a radiator or wall thermostat's clock
as the server estimates it (AP ClockWakeup v1.1, Block 5);
no line of the Cube carries a device's time.
In auto mode, a device changes its setpoint from one period's temperature
to the next at the switch points of its week programme, by its own clock:
a change seen within 3 hours of such a switch point,
read by the server's clock in the Cube's time zone,
says how far the device's clock is off,
`offset_s`, ahead positive, behind negative, in whole minutes.
Two such offsets within 5 minutes of each other make it known.
The poll and a wall thermostat's 3 minutes between reports leave a few minutes of doubt,
so a smaller offset says nothing.
A change by hand to a temperature the programme does not switch between
says nothing either.
`level` is `ok`, or `warn` and `error` once the offset reaches
`clock_warn` and `clock_error` (15 and 30 minutes, see the settings);
`seen` is when the server saw the switch point that told it.
A clock not known is `unknown`, with `why`:
since an event that can change it, with its `since`,
new batteries marked or a low level `ok` again (`batteries`),
a wall thermostat back after 5 minutes or more without reports (`wall_return`),
the Cube's change of summer or winter time for a device that does not switch
by itself (`time_change`), a Cube restart (`cube_restart`),
the clocks set through the server (`clock_set`, `POST …/clock`);
else what gives no estimate yet:
no current report (`no_report`), not in auto mode (`not_auto`),
a programme of one temperature (`no_switch`),
or no two switch points that agree yet (`waiting`).
A clock not known alarms no one.
The server keeps the estimates in memory
and rebuilds them at a start from its log's last week.
At `warn` and `error` the device is among its Cube's `problems` (`GET /api/v1/cubes`),
and the web UI marks its row and tile;
the remedy is Set the clocks on the Cube's page (`POST …/clock`).
An offset that changes a device's level from its last `clock` event's
is a `clock` event in the log (below).
Absent for a virtual wall thermostat and a device that is no thermostat.

How old the values are: a device with state also has `received`,
the time per value of `state` (same names) at which the server saw its current
value appear, `last_seen`,
when the device's entry in the Cube's device list last changed in any way, and,
for radiator and wall thermostats,
`stale: true` once that is longer ago than the stale threshold of its kind
(`stale_after`, `stale_after_wall`, below);
a room with a stale device is `stale` too.
For example:

```json
"received": {"mode": "2026-11-05T08:12:40+01:00", "setpoint": "2026-11-05T08:12:40+01:00",
             "actual_temp": "2026-11-05T06:01:10+01:00", "valve_pct": "2026-11-05T09:40:02+01:00", …},
"last_seen": "2026-11-05T09:40:02+01:00"
```

The Cube keeps no times and repeats every value in each device list,
so these are the times the server saw a value change,
which is as close as a client gets to when the device sent it.
A device that reports the same value again does not move its time,
and the Cube changes a setpoint in the list after a set-temperature command
as each device acknowledges it, within seconds for a device that answers;
a device that does not answer keeps its old setpoint.
Values that were already there when the server first connected carry that time,
the Cube's `observed_since`, and may be older;
a reconnect keeps the times of values that did not change.
Radiator thermostats report the measured temperature once a day in manual mode,
at 12:00 with the default decalcification time (Saturday 12:00) and not on
the decalcification day, at the programme's switch points in auto,
and not at all on vacation, when those bytes carry the end:
the server keeps the last one until a new one comes,
and `received.actual_temp` says how old it is.
`stale` is a hint, after `stale_after` for a radiator thermostat (50 hours by
default) and `stale_after_wall` for a wall thermostat (24 hours):
a thermostat out of range or with a flat battery goes quiet,
but so may one whose valve stays shut outside the heating season.
Shutter contacts and eco buttons transmit only on events and are never stale.

**The Cube's lines against its room list.**
A device's room for the Cube is the room byte of its C line, not the room list's
(the metadata, `M`):
a previous owner's unlisted devices, their C lines in two rooms,
made the Cube discard those rooms' commands.
So at every complete greeting, every C line and every change of the room list,
when the Cube gains or loses a device's state,
when a structure change's lines are answered,
after each re-read of a written device's C line,
when a device put into a room has been given its settings
and when a pending programme or a structure change's hold runs out,
the server compares the two, which costs no radio time,
and gives a device, and each room a finding concerns, `mismatches`,
a list of what it found, absent where nothing:

| `finding` | what differs |
|-----------|--------------|
| `room` | the device's C line names another room (`cube_room`) than the room list (`list_room`) |
| `unlisted` | a C line in a room (`cube_room`) for a device the room list does not have, which can block the room's commands |
| `no_config` | a device the room list has in `list_room`, that the Cube has no C line for, whatever its device list says: one it no longer holds, as a Cube sends a C line for every device it has |
| `type` | the C line's type (`cube_type`) and the room list's (`list_type`) differ |
| `master` | the room's master in the room list, the address of its entry (`device`), is none at all, 000000 (`why` `none`, no `device`), no device of the Cube (`no_device`), a device of another room (`other_room`, that room in `cube_room`) or no thermostat (`not_thermostat`). A room with no radiator or wall thermostat, by its C lines and by the room list alike, the hidden devices counted, is held to 000000: any other master is a finding by the same reasons. A room whose C lines place no thermostat in it while the room list still has one there is not looked at: that device has its own finding (`room` or `no_config`) |
| `programme`, `temperatures` | a thermostat of the room, by its C line, with a day of its week programme, or a comfort, eco, maximum, minimum or window-open temperature, that differs from the room's, as the copy (`PUT …/devices/{rf}`) and the configuration's repair decide it (RoomMajority.D9): each day and the temperatures what more than half of the room's thermostats share, else what the first of the room's order has (the master where it is a thermostat of the room, else the wall thermostat, else the first radiator thermostat), one the Cube holds no valid state for passed over; so a thermostat fresh from its copy is none. While a thermostat of the room has not reported since the Cube's restart, its entry neither valid nor initialized (`reported` false and not `out_of_date`), every finding of the room's thermostats stays as it was, neither found nor cleared, so that a restart of the Cube clears nothing and warns of nothing again as they report one by one; then one the Cube marks out of date (`out_of_date`) is passed over and its finding stays as it was, as do those of a room with fewer than two thermostats with a valid state, which has no reference; the others are judged. The window-open minutes, which a wall thermostat does not keep, are not compared |

Each finding has its `device` (the device concerned, a room's master for
`master`) and its `name` in the room list, its `room` (the room list's where it
has the device) with `room_name`, the rooms of both sides with their names
(`cube_room_name`, `list_room_name`) where the room list has them,
and `since`, when the server first found it.
A device's `mismatches` are those of its `device`, a room's those of its `room`
or of either side.
Left out are the hidden devices and those parked in room 255,
and the rooms they alone make up; the device of a removal,
placement or move through the API, or of a repair, and the rooms it concerns,
from the change's start until the device's C line follows,
5 minutes at most after its end (the Cube changes a C line only once the device
acknowledged); and the whole Cube while a restore runs.

A room's thermostats are on their way while the server still follows a
configuration write to one of them (see the re-reads after writes, above),
a programme written to one is pending (10 minutes at most),
a structure change that concerns the room is left out as above,
or a device put into the room is being given the room's settings.
They are compared all the same,
but their `programme` and `temperatures` findings change only one way:
none is new,
and one is cleared as soon as the room's thermostats agree in that kind,
that is, where the room has two or more, every one of them was judged
and none differs.
A device that agrees by itself does not clear its finding
while another differs or is not judged,
since a write reaches the members one by one.
While a structure change's lines are still being sent,
nothing of its devices and rooms is found or cleared.
What the server still follows, pends and holds it does not keep over a restart:
a room half written then is judged as its thermostats' C lines stand.

```json
"mismatches": [{"finding": "room", "device": "0a010a", "name": "Living room radiator", "room": 1, "room_name": "Living room",
  "cube_room": 2, "cube_room_name": "Office", "list_room": 1, "list_room_name": "Living room", "since": "2026-11-15T08:00:00+01:00"}]
```

Each finding is the Cube's log event `mismatch` at `warn` (see the log, below),
once, until a check finds the two agree again:
then `mismatch` at `info`, which settles the warning.
A room master's warning is given again while it holds once someone has marked
the last one seen (`log.seen`), at most once a minute:
warned only while no unread warning for it exists.
After a restart the server takes the findings its log holds unsettled,
so that it does not warn of them again.

A device whose state says a window is open (`window_open: true`,
a shutter contact,
or a virtual wall thermostat of a room with one) also has `window`,
when the server saw it open and when it counts as open too long,
first as a warning, then as an alert,
by the settings `window_warn_after` and `window_alert_after` (5 and 10 minutes by default,
see `GET /api/v1/settings`):

```json
"window": {"open_since": "2026-11-05T09:40:02+01:00", "warn_at": "2026-11-05T09:45:02+01:00",
           "alert_at": "2026-11-05T09:50:02+01:00"}
```

A client tells the window's state from its clock, between two answers too;
the web UI shows it blue, then amber, then red.
`warn_at` and `alert_at` follow a change of the two settings at once,
with no `state` event of the device: a client reads the devices again
at the settings' `change` event to see it, as the web UI does.

### The virtual wall thermostat

Every visible room has a virtual wall thermostat:
a wall thermostat the server computes from the room's devices,
so that every client shows a room by the same numbers.
The original software allows one wall thermostat per room,
whose measured temperature the room's radiator thermostats regulate by;
a room's temperature is its virtual wall thermostat's `actual_temp`,
whichever client shows it.

```json
{"rf_address": "000005", "serial": "VWT0000005", "type": "wall_thermostat", "virtual": true,
 "name": "Bad", "room_id": 5, "room_uid": "0196…", "reported": true,
 "state": {"mode": "auto", "setpoint": 21, "actual_temp": 20.5, "valve_pct": 30,
           "window_open": false, "battery_low": false, "error": false, "link_error": false,
           "consistent": true},
 "received": {"actual_temp": "…", "mode": "…", …}, "last_seen": "…",
 "sources": {"actual_temp": ["0a0102", "0a0103"], "mode": ["0a0104"], "setpoint": ["0a0104"]}}
```

- It belongs to its room: its name is the room's,
  it comes with the room and goes with it (`device_forgotten`),
  and `room_uid` is the room's uid,
  which no later room of the same number takes.
  A room deleted and another made with its number while the server was not running
  cannot be told apart and keeps the uid.
- Its address is the room number (`000005` for room 5),
  unless a real device or the Cube has that one:
  then the first free one from `000100` to `0001ff`.
  Its serial is `VWT` and the room number in seven digits;
  no eQ-3 serial starts with V.
- `actual_temp` is the room's wall thermostat's (of two, set up by another tool,
  their median), else the median of the room's radiator thermostats',
  or their mean where the room's setting says so (`temp_method`);
  a median of two values is their mean, rounded to 0.1 °C.
  A stale value is left out while a fresh one exists;
  where all are stale they are used, and the virtual wall thermostat is `stale`.
  `received.actual_temp` is the oldest of the values used, so that the age never
  looks better than the data, and `sources.actual_temp` lists them.
- `mode` is `boost` while any thermostat of the room boosts;
  else the room's state by its one order (RoomMajority.D9, D19-A),
  over its thermostats with a state that do not boost, in the Cube's order:
  what more than half of them show
  (those in auto that each follow their own week programme counting as one state);
  else that of the one whose mode or setpoint changed last, by someone's hand,
  as the room checks' `newest` counts it (below);
  else that of the room's master,
  its wall thermostat, its first radiator thermostat,
  the first of them with a state.
  `setpoint` and `until` come from the same one,
  and `sources.setpoint` names those they came from, that one first:
  the thermostats that show its state, the one of the newest change,
  or the one of the order;
  `sources.mode` names the same.
  During a boost, `setpoint` and `until` are still those of that rule over the
  thermostats that do not boost (over those that boost, where every one does),
  which `sources.setpoint` names, and `sources.mode` names the boosting ones.
  It is the room checks' rule for the state they send again (below),
  where Massimo's own command and a state held from before a newcomer come first.
  `consistent` is false while the room's thermostats disagree on mode,
  setpoint or `until`.
- `valve_pct` is the highest of the radiator thermostats',
  `window_open` true while any shutter contact of the room is open;
  both are given so that a client need not compute them.
  `battery_low`, `error`, `failed_radiogram`, `link_error` and `panel_locked`
  are the real wall thermostat's; the radiator thermostats show their own.
- `reported` is true once a thermostat of the room has reported;
  a room without one has a virtual wall thermostat with `window_open` alone.
- It has a `state` event whenever its computed state changes,
  right after the event of the member that changed it,
  with the member's `command`.
  It is never in the device counts, the log, the notifications,
  a backup or a room's `ready`.

Which devices the lists show is the parameter `devices` of `GET …/rooms`,
`GET …/devices`, `GET /api/v1/cubes/{sn}` and `GET …/events`:

| `devices=` | real wall thermostats | virtual wall thermostats |
|------------|-----------------------|--------------------------|
| `default` (or none) | shown | in each room without a real one |
| `real` | shown | none: the answer before virtual wall thermostats |
| `virtual` | left out | in every room |
| `all` | shown | in every room |

Radiator thermostats, shutter contacts and eco switches are in every view.
In `default` and `virtual` every room has one wall thermostat,
in `virtual` always the same;
`default` only adds to what a client saw before.
Any other value is `400`.
Its commands are the device routes', under any of its names:

| Route | Does |
|-------|------|
| `PUT …/setpoint` | the room's setpoint (`PUT …/rooms/{id}/setpoint`) |
| `PUT …/program` | the room's programme (`PUT …/rooms/{id}/program`) |
| `PUT …/config` | `temp_method` and `rf_address` to its own settings; `temp_offset` and `display_actual` to the room's real wall thermostat, `400` without one; every other field to the room (`PUT …/rooms/{id}/config`) |
| `PUT …/lock` | the room's real wall thermostat's key lock; `409` without one, whose radiator thermostats are locked one by one |
| `PUT …/devices/{rf}`, `DELETE` | `409`: it is renamed with its room and goes with it |

A configuration of one part answers as that part's route does;
one of several answers each by name,
`{"ok": true, "room": {…}, "wall_thermostat": {…}, "settings": {…}}`.
`temp_method` is `median` or `mean` and needs `configure`,
as the room's settings do; `rf_address` is six hex digits,
or `""` for the room number, and one that a real device,
the Cube or another room's virtual wall thermostat has is `409`.
A change of its settings is a `config` event of it,
and a `state` event where its state changes.
Each command needs the capability of the route it goes to,
and the audit names the room as its target.

A room takes one wall thermostat, as in the original software:
moving or adding a second one into a room (`PUT …/devices/{rf}`) is `409`
before anything is sent.
A Cube that has two in a room, set up by another tool, is shown as it is.

`GET …/devices/{rf}` answers for a virtual wall thermostat whatever the view,
with the room's settings and week programme in a wall thermostat's shape
(`wall_thermostat`) and its own `settings`:
`{"temp_method": "median"}`, and `rf_address` where the owner set one.
The settings are the room's by its one order (RoomMajority.D9, D19-A),
as `GET …/rooms/{id}/config` decides them:
the five temperatures what more than half of the room's thermostats share,
else what the first of its order has,
the boost settings so among its radiator thermostats,
the wall thermostat's in a room without one,
a thermostat out of date passed over as there;
the week programme as `GET …/rooms/{id}/program` gives it,
under the `etag` beside it.
`temp_offset` is no room's but a device's own:
the room's real wall thermostat's, which a write of it reaches,
else that of the first of the room's order.
The proxy's virtual C line carries the same (docs/proxy.md,
"Virtual wall thermostats").

### The room checks

Every minute the server compares the thermostats of each room,
those whose C line names it, as the Cube goes by,
and writes what it finds to the Cube's log (`disagree` and `drift`, see the log,
below).
Left out are the hidden and parked devices, window contacts,
a thermostat in boost and one whose entry is out of date;
a room while one of its windows is open (its thermostats then hold their own
window-open temperature),
while a structure change of Massimo's concerns it (see "Structure changes read back"),
while a command to it waits or runs in the queue, and while a write to it
is pending or on its way:
a re-send
(see "Writes confirmed by the devices":
a room setpoint not confirmed is sent once more there),
or a LAN proxy client's setpoint,
from before it is sent until its confirmation starts
or the write has failed;
a difference not yet reported then starts again,
and one reported and not yet sent for waits its 10 minutes again after a write.
A write that is not confirmed does not leave the room out,
though its `confirmation` stays.
While a setpoint to a thermostat of the room is not confirmed,
the checks report the room and send nothing to it,
since that write may still be on its way and be newer than what they would send:
the 10 minutes before the state is sent start
once the write is shown or replaced.

- **Thermostats that disagree:**
  they differ in mode, setpoint or `until`,
  as the virtual wall thermostat's `consistent` says,
  but two in auto that each follow their own week programme agree,
  since a difference of their programmes is their configuration's.
  No person can mean a room's thermostats to differ:
  the original software and Massimo set them only together.
  Differing for 10 minutes, the room is a `disagree` warning;
  still differing 10 minutes later, its state is sent once more
  as one room command (`0x40`) through the queue at low priority,
  the first of these, which the log's line names (`from`;
  RadioHealth.D188 as RoomMajority.D3-A, D4-A, D7-C and D9 change it):
  1. `massimo`:
     Massimo's last setpoint to the room (`PUT …/rooms/{id}/setpoint`,
     a member's or the virtual wall thermostat's setpoint),
     where it was sent at most 15 minutes before they began to differ, or since,
     and a thermostat still shows it.
     Where it was auto, auto again: auto without a temperature,
     the week programme, takes the programme's value now;
     auto with a temperature, which lasts until the next switch point,
     is sent as it was while no switch point of a thermostat's programme has passed since,
     at the Cube's time, and else as auto on the programme,
     which a thermostat on its programme shows too;
  2. `majority`:
     else the state more than half of the compared thermostats show, their mode,
     setpoint and `until`, those on their own programmes counting as one state,
     auto on the programme; in its place,
     where the server holds one for the room,
     the state its thermostats showed before a structure change brought a device
     in (`before_change`: true, with the `from` of the rule that took it then):
     taken by this order (steps 1 to 5) over the room's thermostats,
     the device brought in left out where its C line names the room already,
     under the structure lock, before the device is linked,
     by `PUT …/devices/{rf}` that adds a thermostat to the room or moves one into it,
     whose copy gives it to the device too (RoomMajority.D8-A),
     though not with `"copy": false`, where the device keeps its own,
     and by the repair `…/devices/{rf}/repair/place` of a thermostat (RoomMajority.D15-A);
     held once the Cube accepted a radiogram of the change's link half,
     or one was sent whose answer did not come,
     or the request's time ran out while the link half was under way,
     since the room's thermostats may then take the newcomer's state;
     not held where the room has no state,
     nor where no radiogram of the link half went through,
     which leaves a hold of an earlier change as it was;
     nor where Massimo set the room another state since it was read;
     auto with a temperature as for `massimo`,
     auto on the programme once a switch point has passed since it was held;
     held until the room's first check after the change that finds its
     thermostats agreeing, on any state,
     two at least or every thermostat of the room;
     until a compared thermostat is changed by hand to another state after the
     first check that judged the room (one to the held state,
     as by its own room command, keeps it);
     until a newer setpoint of Massimo's to the room, but one of the held state;
     until a held holiday's end has passed at the Cube's time;
     for a day at most; and until a later change holds its own in its place,
     but one made before any check has judged the room keeps the earlier hold
     and its time;
  3. `newest`:
     else the state of the thermostat whose mode or setpoint changed last,
     by when the server saw each value change from an earlier one,
     as `received` dates it:
     a change by hand at a device is the newest wish (RoomMajority.D3-A).
     A value's first sighting has no time here, though `received` dates it:
     one there when the server first connected to the Cube, a new device's,
     an entry's that got its values late;
     nor has the mode with which a boost ends,
     nor its setpoint where it is the one from before the boost (a new one,
     turned at the wheel to end the boost, is a change);
     nor have the mode and setpoint with which a holiday ends at its end,
     read on the Cube's clock, which the device changes by itself.
     A thermostat's time is the later of its mode's and its setpoint's,
     but where one of them is in manual or on holiday, one that follows its week
     programme counts its mode's time alone,
     since a switch point changes nothing in manual or on holiday (D7-C).
     None where no thermostat has a time,
     or where thermostats that do not agree share the newest;
  4. else the state of the first of the room's order (RoomMajority.D9),
     its week programme where it follows it:
     `master`, the room's master in the Cube's list,
     where it is a thermostat of the room;
     `wall_thermostat`, its wall thermostat;
     `radiator_thermostat`, its first radiator thermostat, then each other one
     in the Cube's order;
  5. else nothing, the warning alone (`not_resent`, `no_state`),
     which a room that disagrees no longer reaches:
     `no_state` is found only in lines written before RoomMajority.

  A thermostat the Cube holds no valid state for,
  `reported` false or `out_of_date`, is passed over at every step,
  as the comparison leaves it out;
  the communication error and the link error do not make it so.
  The state is sent at most once a day per room,
  a day shared with the re-send of a room setpoint not confirmed (one lost room command,
  one extra write):
  a room sent its state once more by either is not by the other that day;
  but a held state's one re-send goes out whatever the day had,
  the one radiogram its structure change costs;
  the day's re-sends of both are read back from the log after a restart.
  It is never sent while the queue holds the radio for the duty cycle or the memory slots:
  it waits for a later check then.
  The checks' own command is dropped, when its turn in the queue comes,
  where since the check a setpoint has been asked for,
  through the API or by a LAN proxy client,
  to the room or one of its devices (`not_resent`, `superseded`);
  where it is auto with a temperature
  and a switch point of a thermostat's programme has passed,
  or is due within the minute the Cube's time may be behind (`switched`);
  or where a thermostat of the room shows something else
  than at the check and than the command sets,
  its programme's own change at a switch point aside (`changed`),
  as far as the server has read it from the Cube by then.
  The day stays free, and a difference that lasts is taken up 10 minutes later.
  Once they agree, an `agree` line settles the warning.
- **A thermostat off its week programme:**
  in a room in auto, one whose setpoint has not been its own programme's
  temperature at the Cube's time for 5 minutes,
  while every other thermostat of the room follows its own:
  a `drift` warning naming its clock or its programme as suspect,
  with the radiogram that failed where it has the communication error,
  and `hour_off` where its setpoint is the programme's an hour before or after,
  as a clock on the other side of a change of summer time would show it;
  its `auto_dst` says whether it switches summer time itself.
  Nothing is sent for it.
  A temperature the programme has within 5 minutes of the Cube's time counts,
  so that a switch point just past, or a clock a few minutes off, is no drift.
  The Cube's time is its last greeting's, moved on by this host's local clock.
  Following again, a `follows` line settles the warning;
  the next warning for the thermostat comes a day later at the earliest.
  Such a thermostat is left out of the comparison above.

### GET /api/v1/cubes/{sn}/devices

Every device the Cube knows, in the Cube's order,
then the virtual wall thermostats the view (`devices=`) shows.
Devices that are paired but not assigned to a room have `"unlisted": true` and no name;
they do not appear under rooms.

Hidden devices, those in room 255 and those listed in `MASSIMO_CUBE_<SN>_IGNORE`,
are invisible to the API unless the server runs with `-show-hidden`:
they are absent from every list and count, their addresses answer `404`,
their events are not streamed,
and a room that holds only such devices is absent as well,
including from room commands.
The use case is a device that is paired but never reports,
which blocks every room command for the room the Cube counts it in and which the
Cube never drops;
it is parked in room 255 on the Cube and hidden here (see
[cube-protocol.md](cube-protocol.md)).
A device that answers is removed from the Cube instead,
with `DELETE …/devices/{rf}` (below).

### GET /api/v1/cubes/{sn}/devices/{rf}

One device with its configuration: `firmware`,
and for thermostats `thermostat` or `wall_thermostat` with the preset temperatures,
valve or boost settings and the week program keyed by weekday (`monday` … `sunday`,
each a list of `{"temp": 17, "until": "07:00"}`).
A wall thermostat also reports `display_actual`.
With a store, `life` is the device's life (see "Device lives"):
`uuid`, `life` (its number on the Cube), `started_at`,
`provisional` while a re-pairing waits for an answer,
`revivable` with the ended life it may continue (`uuid`, `life`,
`name`, the last name the Cube held for it, and `ended_at`),
`replaces`, the uuid of the life of another device it replaces,
and `restorable`, whether a restore of the device's settings has a source:
true where it replaces another device or was revived (`GET`/`POST …/life/restore`),
false else, where the restore would be refused `409 life_restore_no_source`.

### Device lives

The store keeps one row per device life (docs/store.md, section 5):
a physical device on one Cube from its pairing to its removal,
or to a move answered "new".
A device the Cube forgets and that comes back, re-paired after a factory reset,
whose `device_key` has an ended life on the Cube,
gets a provisional life:
`GET …/devices/{rf}` shows it `provisional`, with the `revivable` life,
until someone answers with `POST …/devices/{rf}/life`.
No answer ever comes by itself, and none rewrites the log:
a log row keeps the `device_id` it was written with,
and a revived provisional row is marked `merged_into` the life it continues.
A read of the log follows `merged_into` one step (AP Apartments v1.5, Block 12):
the rows written under a provisional life that was revived are the continued
life's.
A life another device replaces is not offered for revival:
the device re-paired starts an answered life.

A device replaces another, its predecessor, with another serial;
the link ends the predecessor's life.
A device replaces only a device of its own type family:
the two radiator thermostats, `radiator_thermostat` and `radiator_thermostat_plus`,
are one family, and `wall_thermostat`, `shutter_contact` and `eco_switch` one each,
so that a radiator thermostat never replaces a wall thermostat, nor the other way round
(`409 replaces_other_type`).
A page offers a device the predecessors the server lists
(`GET …/devices/{rf}/predecessors`, below): the lives of every Cube the store keeps
that a link accepts, an ended or a hidden life of another device on another Cube too;
only the same device on another Cube and an active life on another Cube are refused.
The predecessor is in one of these states:

- **ended**: its life ended already; the link is all that is written.
- **hidden**: an open life that is not in its Cube's visible device list
  (`GET …/devices`: the hidden list `MASSIMO_CUBE_<SN>_IGNORE` and the hidden room
  left out), or one of a Cube the server does not serve,
  except `hidden_in_room` below;
  the link ends its life, and nothing is sent.
- **hidden_in_room**: a device of the hidden list of the replacing device's own Cube
  that the Cube's room and device list still names in a visible room
  (not room 0, not the hidden room 255), and that is still paired:
  it holds its place there, which the new device takes,
  so it is replaced as an active one is,
  by the replacement's route below and a choice (`room0` or `remove`),
  and not by `POST …/life` (`409 replaces_needs_preview`).
  This sets D24.6's hidden predecessor, replaced without asking, aside for this case only.
  A device of the hidden list in a visible room of another Cube stays `hidden`.
  The run does not change the hidden list.
- **active**: an open, answered life in the visible list of the device's own Cube;
  it is replaced only by the replacement's route below,
  which first takes it out of its room into room 0 or off the Cube.
- **unpaired**: an open life on the device's own Cube, not hidden,
  whose device the Cube no longer holds paired (no C line),
  whether its room and device list still names it or not:
  a removal by the replacement's route that stopped after its `t:`.
  Only that route's `remove` completes it.
- An active predecessor on another Cube is refused (`409 replaces_active_other_cube`):
  its writes would go to another Cube; take it out of its room or remove it there first.
  A re-pairing nobody has answered is refused (`409 replaces_unanswered`).

The state is read from the Cube's whole greeting:
where the server serves the predecessor's Cube,
`POST …/life` with `replaces` and the replacement's route are refused,
`503 cube_not_connected_yet`,
until the Cube's first greeting since the start is complete,
since an active device whose C line is still to come would read as unpaired or hidden.

Each link writes a `device_replaces` line at `info`
(`uuid`, the device's life; `replaces` and `replaces_serial`, the predecessor's
uuid and serial; and `predecessor`, how it was replaced:
`ended`, `hidden`, `room0` or `remove`).
An answer `{"new": true}` writes none: the audit records it.

A replaced device that was hidden, or kept paired in room 0,
and is seen again in the visible list, outside room 0,
starts a new answered life,
and a `device_returned` line at `warn` says so:
`uuid` (its new life), `replaced` (the life a replacement ended),
`successor` (the uuid of the life that replaced it),
`replaced_as` (`hidden` or `room0`),
and `room`, the predecessor's room when its life ended, the one its successor took,
with its `room_uid` (`null` for none).
It is an alert (`GET /api/v1/log/alerts`) until the device is put into a room other
than `room`, by a move or a placement (the `metadata` line's `device_moved` or
`device_added`), or leaves the Cube's list or the Cube (`device_left`,
`device_forgotten`), or a person settles it (`POST /api/v1/log/alerts/{id}/settle`).
A change into `room` itself does not settle it.
A device that was removed from the Cube and is re-paired is a new device:
an answered life, without the alert.

`POST /api/v1/cubes/{sn}/devices/{rf}/life` takes one of:

- `{"revive": <life>}`, which needs `pair`:
  the last ended life continues, `<life>` its number, as `revivable.life`;
  it takes the device's radio address, type, name and room,
  and the provisional row is marked `merged_into` it.
  A `device_revived` line says so (`uuid`, `life`, and `provisional`,
  the uuid of the row merged), at `info`.
- `{"new": true}`, which needs `pair` for a re-pairing: the provisional flag goes,
  and the life stays a new one.
  For an answered life it needs `structure` alone, and starts the new life of a move
  whose answer said `life_error` with the reason `store`
  ("PUT …/devices/{rf}", `life: "new"`): the server remembers that move, in memory,
  for that life, the rooms the life left (as the Cube had it before the move)
  and went into,
  until it restarts, the device moves again, or the life ends or is replaced.
  While the life is still in the room the move put it into,
  it ends in the room the move left and the next one starts in the room it went into,
  as a move answered `new` does, and the memory of the move goes.
  The room is judged by the Cube's list, not by the store's row, which lags where the
  same store failure stopped the sync: the life is "still in the room it went into" while
  the Cube lists the device there (`503 cube_not_connected_yet` before the Cube's list is read).
  The store's rows of the two rooms are looked up when the retry runs;
  where one is not known yet the retry is refused with `503 cube_not_connected_yet`
  and the move is kept, to be tried again.
  Where a move is remembered, the retry takes the Cube's structure lock, as a move does,
  so that a retry and a move or a replacement run one after the other;
  it is refused with `503 structure_change_running` where a run (a restore, a repair)
  holds the lock for longer than the request waits (2 minutes).
  The server forgets the move at a restart, a later move of the device
  (a request that keeps it in its room is none),
  the end or the replacement of its life, when the device replaces another life,
  and when the life it remembers is no longer
  the live one (checked at each sync), and on success.
  Otherwise, with no move remembered, after a restart, after a second move
  and for a second answer, it is refused as answered, at once
  (it does not wait for the structure lock)
  (`409 device_life_answered`) for a caller with `pair` or `structure`,
  as it was before the retry existed:
  the capability is decided by what the server remembers, so that a caller with `pair`
  alone is refused with `403` where a move is remembered, and with `409` where it is not;
  a caller with neither is refused with `403` (`pair` required).
- `{"replaces": "<uuid>"}`, which needs `structure`, `<uuid>` a device life's uuid
  (`400` for anything else):
  the device replaces the life of another device, its predecessor, ended or hidden,
  and a hidden one's life ends; a provisional life is answered as new with it,
  and a `device_replaces` line is written.
  An active, `hidden_in_room` or unpaired predecessor
  is refused with `409 replaces_needs_preview`,
  whose `route` names the replacement's route below;
  the predecessor's state is read again just before the link,
  so that one shown again meanwhile is refused so too.
  The answer's `offer` is what the predecessor had:
  `uuid`, `name` (the last the Cube held for it), `type`,
  `labels` (the predecessor's, each `{"language", "label"}`, `default` for none),
  its `room` (`cube`, `room_id`, `room_uid`)
  where the room is still there, else `null`,
  and `applied`, empty: nothing is written to the Cube,
  and a client offers them to the user, or runs the replacement's route,
  which applies the name, the labels and the room
  (a page uses that route for an ended or a hidden predecessor too).
  It refuses an unknown uuid (`404 replaces_unknown`),
  the device's own life (`replaces_self`),
  a life of its own `device_key` or serial on the same Cube
  (`replaces_same_device`: revive it instead),
  one on another Cube (`replaces_other_cube_same_device`),
  a predecessor whose chain of predecessors leads back to the device,
  by its life, its `device_key` or its serial (`replaces_loop`),
  one of another type family (`replaces_other_type`),
  one another device replaces already (`replaces_taken`),
  a re-pairing not yet answered (`replaces_unanswered`),
  and one active on another Cube (`replaces_active_other_cube`).
  A device that replaced another before replaces this one from then on;
  the life it replaced stays ended.

The body is one JSON object with exactly one of the three, and nothing after it (`400`).
It answers `{"ok": true, "life": {…}}`, the life as `GET …/devices/{rf}` shows it,
with `offer` for `replaces`;
`409 device_life_answered` for `revive` or `new` of a life that is not provisional,
`409 device_life_not_revivable` for another life than the last ended one,
and `409 device_life_unknown` where the store keeps no life of the device.

`GET /api/v1/cubes/{sn}/devices/{rf}/lives`, which needs `read`,
lists every life of the device across the Cubes the store keeps:
the rows of its `device_key` and of its serial, oldest first,
as `{"lives": [...]}`.
Each is `uuid`, `life` (its number), `cube` (the Cube's serial), `started_at`,
`ended_at` (absent for a live life), `room` (`cube`, `room_id`, `room_uid`,
as an offer gives it; `null` for none or a room that is gone),
`provisional` (absent unless true), `merged_into` (the uuid of the life a re-pairing's
provisional row was merged into), `replaces` (the uuid of the life it replaces),
`replaced_by` (the uuid of the life that replaced it) and `replaced_as`
(`ended`, `hidden`, `room0` or `remove`).
It answers `409 device_life_unknown` where the store keeps no life of the device.

`GET /api/v1/cubes/{sn}/devices/{rf}/predecessors`, which needs `structure`,
as replacing does, lists the lives the device may replace, as `{"predecessors": [...]}`:
exactly those a link accepts (the rules above), across the Cubes the store keeps:
a life of its own type family, not the device itself nor a life of the same device
(on any Cube), not the life the device replaces already, not one another device
replaces already, not a re-pairing nobody has answered, none that would make a loop,
and no life active on another Cube (`replaces_active_other_cube`).
An ended or a hidden life of another device on another Cube is listed.
Each is `uuid`, `cube` (the serial of the Cube it is of), `name` (the last the Cube held
for it), `type`, `room` (as above), `ended_at` (only for an ended life) and `state`,
the predecessor's state above:
`active`, `hidden_in_room` and `unpaired` need a choice of what happens to them,
in the replacement's route below;
`ended` and `hidden` have none, and that route replaces them too, its preview
showing the name and the room the run applies;
`POST …/life` with `replaces` links them without applying either.
They are listed `active`, `hidden_in_room`, `unpaired`, `hidden`, `ended`, each by name.
The state is read from the Cube's whole greeting:
`503 cube_not_connected_yet` until the device's own Cube's first greeting is complete;
a life of another Cube that has not greeted yet is left out of the list.

`GET /api/v1/cubes/{sn}/devices/{rf}/life/restore`
and `POST …/life/restore?plan=<hash>`, which need `configure`,
restore a revived or replacing thermostat's settings:
its predecessor's comfort, eco, maximum, minimum, window-open and offset
temperatures, its valve and boost settings and its week programme,
each radiogram only where it differs from the device's own,
built by the restore planner as POST …/restore builds them
and sent through the queue after a wakeup of the device's room.
The predecessor's settings are its C line where it is still a device of
a Cube the server serves;
else those of the newest stored backup of its Cube, taken before the predecessor
ended (for a revival, before the re-pairing), that holds a thermostat of its serial.
It is a radio write, so it is shown before it is sent, as a repair is:
the `GET` is the preview, the `POST` runs it,
with the same answers as the repairs ("Repairs": `steps` with their lines,
`radiograms`, `duty_cost_pct`, `plan`, `refused` where the duty cycle
or the memory slots would stop it halfway), its `action` `life_restore`,
and `details` saying where the settings came from:
`source` `cube` with `cube`, or `backup` with `backup_id` and `taken_at`,
`uuid` the life they are of, and `revived`.
A run without `plan` is `400`,
and one whose plan differs from the preview's is refused with `409 repair_changed`
and sends nothing.
Nothing to send is `409 life_restore_same`;
`life_restore_no_source`, `life_restore_no_settings` and
`life_restore_types_differ` say why there is nothing to restore,
`life_restore_unread` that the restore planner noted the device's own configuration
has not been read yet; any other note leaves `life_restore_same`
(the preview's `notes` carry what the restore planner noted of the device),
and a device in no room is `409 device_room_needed`.
A caller without `backup` gets `details` without `cube` and `backup_id`,
the source Cube's serial and the backup's id;
the restore and the replacement are `unscoped` routes (AP Apartments v1.5,
Block 10, part 10e): a scoped user finds them as `404`, as every route
under `/api/v1/cubes`.
The restore covers neither the mode nor the setpoint (D26).
A replacing device's predecessor that a replacement kept paired in room 0
is read from its C line, its life ended or not;
after a removal its settings come from the newest backup, as for any ended life.

`GET /api/v1/cubes/{sn}/devices/{rf}/life/replace?replaces=<uuid>&predecessor=room0|remove`
and `POST …/life/replace?replaces=<uuid>&predecessor=…&plan=<hash>`,
which need `structure`, replace the predecessor `<uuid>` by the device
as a repair is shown and run ("Repairs"): the `GET` is the preview,
the `POST` runs it, its `action` `replace`,
and a Cube changed since the preview is `409 repair_changed`.
`predecessor` is the choice for an active or a `hidden_in_room` predecessor
(`400 replaces_choice_needed` without it, `choices` the two);
an unpaired one takes `remove` alone (`400 replaces_choice_needed` for anything else,
`choices` `["remove"]`);
it is refused for any other (`400 replaces_choice_unused`, its `state`):

- `room0`: out of its room, kept paired:
  after a wakeup of its room, one `r:` for each other flagged member,
  `0x23` with the group its C line names, the `0x21`s that unlink it from every
  partner, on both sides (as a move's first half),
  and in the room and device list it is in room 0,
  named `<serial> <type word>`, as `KEQ0000000 thermostat`
  (the type word fixed English: `thermostat` for both radiator thermostats,
  `wall thermostat`, `window contact`, `eco button`;
  the Cube's names are read by every client).
  A predecessor of a type without such a word is refused,
  `409 replaces_unparkable`: remove it instead.
- `remove`: off the Cube, as `DELETE …/devices/{rf}` removes a device:
  after a wakeup of its room, one `0x21` with the room flag naming it,
  then `t:` with the force flag, and the room and device list without it.
  For an unpaired predecessor the list alone is written, without it.

Then, where the predecessor had a room on this Cube,
the device is moved into that room as `PUT …/devices/{rf}` with `room_id` moves
one (a second wall thermostat refused before anything is sent,
`409 room_wall_taken`),
and takes the predecessor's name; the room and device list is written once,
at the end, with both devices.
Where the predecessor has no room on this Cube (the hidden room, another Cube),
the device takes its name alone.
A room the views leave out because only hidden devices are in it,
as a hidden predecessor's room where it was alone, is a room on this Cube:
the device is moved into it.
The preview's `details` say `replaces`, `state` (`ended`, `hidden`,
`hidden_in_room`, `active` or `unpaired`),
`predecessor` (`ended`, `hidden`, `room0` or `remove`),
`parked_name` for `room0`, and `offer`, as `POST …/life` answers it,
with `applied` the parts the run applies: `name`,
`labels` where the predecessor has any, which the run copies onto the successor's life
(its own in other languages stay; store only), and `room` where there is one (D25;
the user renames or moves the device afterwards as any device).
For an active, `hidden_in_room` or unpaired predecessor it is `untested`, with a note:
the predecessor's step, the device's move after it into the same room,
and the one write of the list with the room's new master have not run on hardware yet.
The plan covers what the run writes to the store too:
the device's life, the predecessor, its state, the choice and how its life ends,
so that a plan runs only the replacement it was shown for,
also where nothing is sent.
Once every write went through, the link is written and the predecessor's life ends,
in one transaction, with a `device_replaces` line; its last step says so.
A run that fails part-way writes no link and answers the failing step
(`repair_stopped`) with `cube_changed` and `predecessor_left` ("Repairs"),
and the Cube's state is read again as after any repair.
The store's step refused after every write to the Cube went through is `502`
where the Cube took a line of the run (`cube_changed` `true`),
the store's refusal its `reason`;
where it took none, as for a replacement that sends nothing,
the answer keeps the store's own status.
The preview asked for again completes the replacement from where it stopped:
a predecessor in room 0 under its parked name already has no step,
and its life keeps the name and the room it had,
which the sync does not take from its parked entry,
while the device is still moved into that room and named;
an unpaired one has the list written without it.

### PUT /api/v1/cubes/{sn}/devices/{rf}/setpoint

Set mode and setpoint of one thermostat.
Body:

| mode       | fields                                   | effect                                        |
|------------|------------------------------------------|-----------------------------------------------|
| `manual`   | `temp` (4.5 … 30.5, steps of 0.5)        | hold `temp`                                   |
| `auto`     | optional `temp`                          | follow the week program (`temp` until the next switch point, at the latest midnight) |
| `vacation` | `temp`, `until` (`"YYYY-MM-DD HH:MM"`, half hours) | hold `temp` until `until`, then auto |
| `boost`    | none (`temp` is ignored by the devices)  | open the valves by the thermostats' boost settings (`boost_minutes`, `boost_valve_pct`) for their boost time, then back to the mode they had |

```json
{"mode": "manual", "temp": 21}
```

The request waits for the Cube's answer (up to two minutes when the
radio budget is exhausted) and returns

```json
{"ok": true, "discarded": false, "budget": {"duty_cycle_pct": 5, "free_memory_slots": 49, "updated_at": "…"},
 "confirmation": "pending"}
```

`ok` is the Cube's answer: it has taken the radiogram.
`confirmation` is `pending` until the device shows the setpoint and mode,
or `confirmed` where it shows them already (see "Writes confirmed by the devices").
A device that belongs to a room is addressed as its room,
because the Cube discards a direct command to a room member;
every thermostat of that room therefore takes the new setpoint,
which is how MAX! treats setpoints.
A device outside any room is addressed directly.
A boost is the set-temperature command with mode 3,
as a button at a device starts it;
the command carries the setpoint the device has, which the devices ignore.
Seen on hardware on 2026-11-13:
both thermostats of a room showed `boost` within a minute,
and returned by themselves to the mode they had after their boost time
(docs/cube-protocol.md).

### PUT /api/v1/cubes/{sn}/rooms/{id}/setpoint

Same body and answer, addressed to every device of the room, which is
what the original software does:
one set-temperature radiogram with the room flag, which every member takes.
It names one thermostat of the room,
the first of the room's order (RoomMajority.D9,
in place of DeviceUnPairingFix.D167):
the room's master from the Cube's metadata where that is one,
else the room's wall thermostat, else its first radiator thermostat,
each passed over while the Cube holds no valid state for it (`reported` false
or `out_of_date`) and another thermostat of the room is not,
never a device of another room,
which would take the command as well (docs/cube-protocol.md,
"Set temperature (0x40) addressing").
A room without a thermostat is refused with `409`, `room_no_thermostat`,
and so is its configuration and its week programme;
where the Cube's list has a thermostat in the room whose C line names another
room or none, `room_thermostat_unplaced` names it (see "Error codes").
Before the radiogram, every member of the room whose communication error
(`error`) is set gets one `r:`, the room taken from each device's C line,
as the Cube takes it, so that the Cube does not hold the command back
for a flagged member, as the original software does;
the link error alone (`link_error`) gets none.
A device's setpoint, a room command too, and a room's programme do the same.
Where the Cube discards the radiogram, the same members are reset once more
and it is sent once more.
`confirmation` is `pending` until every visible thermostat of the room shows
the setpoint and mode.

### Writes confirmed by the devices

The Cube answers a radio write once it has taken it;
a device's state takes the new values only when the device has acknowledged the radiogram,
at its next wakeup,
and a room's members take a room command each at its own (docs/cube-protocol.md).
So a setpoint, a key lock and a wall thermostat's display mode are confirmed
by the devices' states, at each of their reports and at a deadline five
minutes after the Cube's answer:

| Write | Confirmed by `state`'s | Devices |
|-------|------------------------|---------|
| setpoint `manual` | `mode`, `setpoint` | a room's visible thermostats, or the device |
| setpoint `vacation` | `mode`, `setpoint`, `until` | the same |
| setpoint `auto` with a `temp` | `mode`, `setpoint` | the same |
| setpoint `auto` without one, `boost` | `mode` | the same |
| key lock | `locked` (`panel_locked`) | the device |
| display | `display_actual` | the wall thermostat |

A temperature in `auto` lasts until the next switch point,
so a device may take it and then, at a switch point,
show its week programme's new one.
Its `mode` and `setpoint` count together:
a device in another mode at the temperature does not confirm it.
Until the deadline a device in `auto` shows the `setpoint` too
where its programme's temperature, at the Cube's time, differs between the write and now
and it shows the new one;
a device that took the new temperature at a switch point
cannot be told from one that took the write and then switched.
The Cube's time has whole minutes,
so a switch point in the minute after the write does not count.
Where the Cube's time is unknown, the temperature sent alone counts.
After the deadline the temperature sent alone confirms it,
and a device that is in `auto` at its programme's temperature
past a switch point is no longer waited for, without a line:
its `confirmation` goes, at the deadline too, after the warning has named it.

A configuration write is confirmed by each device's configuration instead,
which the Cube changes once the device took the write, and which the server
re-reads after it, about six minutes in all:
it compares what was written with what it reads, value by value.

| Write | Confirmed by the configuration's | Devices |
|-------|----------------------------------|---------|
| presets (0x11) | `comfort_temp`, `eco_temp`, `max_setpoint`, `min_setpoint`, `temp_offset`, `window_open_temp`, `window_open_minutes` | each device written |
| valve (0x12) | `boost_minutes`, `boost_valve_pct`, `decalc_day`, `decalc_hour`, `max_valve_pct`, `valve_offset_pct` | the same |
| programme (0x10) | the day, `program.<day>`; a long day's second radiogram `program.<day>.2` | the device, or each thermostat of the room |

A value the device already had is shown at once,
so only what the write changes stays open;
a wall thermostat is not compared by what it does not store (the window-open time,
descaling and valve limits).
Each device written is a write of its own:
not confirmed after the last re-read, its line names the device and the values
that differ.
A write that changes nothing is re-read once only:
one whose every radiogram is a configuration radiogram that decodes,
whose values the device's configuration held already before the write,
to a device no earlier write is still awaited from (a configuration write not shown yet,
before or after its last re-read,
a follow-up still running for a write that changed something or for another reason,
such as a pairing, a restore or a repair,
or a follow-up that ended without seeing the configuration change).
Every other write keeps all its re-reads,
a value changed and changed back before the device took the first change among them;
the reconnect for the budget waits as long as before.

The write's answer says `"confirmation": "pending"`,
or `confirmed` where each device shows it already.
While it is open, the devices that do not show it yet and their room have
`confirmation` with `state` `pending`;
after the deadline `unconfirmed`, until they show it or a newer write of the
same kind to them replaces it.
Past its deadline a write stays reported
and no longer stops the room checks' reports;
a setpoint still stops what they send ("The room checks").
A device whose entry is out of date (`out_of_date`) shows nothing until the
Cube hears it again.
A newer configuration write replaces the values it sets of an older one.
The copy of a room's settings, the repair that re-sends a configuration
and a restore are not reported here;
they replace an older write's value once the device shows theirs.
At the deadline the log has one `unconfirmed` line at `warn` for the write,
naming each device that does not show it, what it shows, and its `error`,
`link_error` and `out_of_date`;
a device that shows it later has a line at `info` then.
There is no notification.
The writes of the LAN proxy's clients are confirmed the same way where their
radiogram decodes (docs/proxy.md).
It costs no radio time: the states come with the server's poll of the Cube.
The confirmations are kept in memory: a restart forgets them.

**A room setpoint sent once more.**
A room's setpoint of the API's (`PUT …/rooms/{id}/setpoint`)
that a thermostat of the room does not show at the deadline is sent once more,
the same room command (`0x40`), through the queue at low priority,
behind its holds for the duty cycle and the memory slots,
the room's thermostats with a communication error reset first,
as before every room command.
Auto with a temperature is sent as auto on the week programme
where a switch point of a thermostat's programme has passed since,
or is due within the minute the Cube's time may be behind;
that re-send is shown by a thermostat in auto
at its own programme's temperature, not by the mode alone,
and its warning's `expected`, and each device's, name that temperature
(the warning's where the devices named share one).
While the re-send is open, the room's `confirmation` is `pending` again,
and the re-send is confirmed as the write was:
shown by every thermostat by its deadline,
a line at `info` says so and settles the write's warning;
else a warning names each thermostat that still does not show it,
and what it shows.
Nothing more is sent for it.
It is not sent where a newer setpoint to the room or to one of its devices
has been asked for since (`superseded`);
where a thermostat that showed it shows something else now,
or, when the queue's turn comes, any thermostat of the room shows
something else than at the deadline and than the write,
a person's change passed on in the room or its window open (`changed`;
auto at its programme's temperature after a switch point,
which ended a temperature sent in auto, is no change);
while a command of Massimo's to the room waits or runs in the queue (`busy`);
for a boost, which ends by itself (`boost`);
for a temperature in auto built before a switch point
whose turn in the queue comes after it,
where every thermostat that did not show it is in auto
and so follows its programme (`switched`;
with one in another mode it is sent as auto on the week programme instead);
and where the room was sent a state once more within the day,
by this or by the room checks (`today`, see "The room checks").
`superseded` and `changed` are asked again when the queue's turn comes,
and `switched` is asked then:
dropped then, nothing is sent and the room's day stays free.
A re-send dropped as `superseded` or `changed` leaves the late write open:
the room is then reported and not sent to
until that write is shown, replaced by a newer setpoint
or, for a temperature sent in auto, ended by a switch point
(see "The room checks").
A device's setpoint and a LAN proxy client's write are only reported,
as the proxy's clients' writes are left to them.
It costs one room command, about 3 % of the duty cycle and a memory slot
(docs/cube-protocol.md), once a day per room at most.

### DELETE /api/v1/cubes/{sn}/rooms/{id}

Removes an empty room by writing the metadata without it;
answers `{"ok": true, "rooms": 5}`.
A room that still has devices, hidden ones included, is refused with `409`,
and room 255 is not found.

### PUT /api/v1/cubes/{sn}/rooms/{id}

Rename a room: `{"name": "Bath"}`, up to 32 bytes.
A metadata write; answers `{"ok": true}`.

### PUT /api/v1/cubes/{sn}/devices/{rf}

Rename a device and/or move it to another room:
`{"name": "Radiator 1", "room_id": 2}`, either field alone is fine,
or `room_name` in place of `room_id`,
which makes a new room ("A new room", below).
A move takes `"life": "keep"` (the default) or `"new"`:
`keep` leaves the device's life as it is;
`new` ends it once the move went through, in the room it left,
and starts the device's next life in the new room ("Device lives"),
whose uuid the answer gives as `life`.
`life` without `room_id` or `room_name`,
and `new` with a `room_id` that is no room (`0`), are `400`;
`new` for a device in no room yet, or with the room it is in,
is `409 device_life_new_needs_move`,
for a provisional life, a re-pairing not yet answered, `409 device_life_unanswered`,
and without a store `503`.
Where the move went through but the new life could not be started
(its life ended meanwhile, say by another request),
the answer is still `200`, the radio write having happened,
without `life` and with `life_error`:
`{"code": "device_life_not_started", "error": "…", "params": {"device": "…", "reason": "…"}}`,
`reason` a token: `stayed`, `ended`, `unanswered` or `store` ("Errors").
A move is done as the original software moved one in its capture of 2026-11-04:
after a wakeup of the old room, and of the device itself (`z:1e,D,<rf>`)
where its C line names another room or none,
one `r:` for each other member whose error flag is set,
0x23 remove group naming the room the device's C line names,
left out where it names none,
one 0x21 remove link partner radiogram with the room flag naming the device,
which every member of the room takes,
addressed to the first of the room's order,
as a room command is (see `PUT …/rooms/{id}/setpoint`):
the room's master where it is a thermostat of the room,
else its wall thermostat, else its first radiator thermostat,
one the Cube holds no valid state for passed over,
one to each window contact among its partners,
and one to the device for each partner;
then, after a wakeup of the new room and of the device,
the same with 0x20 add link partner and 0x22 set group;
then the metadata is written,
with the masters of the room left and of the room entered set by the rule below.
The Cube takes a 0x23 only for the room the device's C line names,
and a room's wakeup reaches only the devices whose C line names the room
(seen on the test Cube on 2026-11-26, docs/cube-protocol.md):
so the device is woken itself before a half whose room's wakeup misses it,
and a device listed in no room whose C line names none leaves nothing.
`room_id` must name an existing room; 0 is refused,
a device outside every room would be a device that blocks no room but cannot be
addressed by one either.

A device that is paired but in no room yet (`"unlisted": true`,
such as one just paired, see Pairing) needs `room_id` or `room_name`;
`name` alone answers `409`.
It is added to the room as the original software adds a new device:
after a wakeup of the room (`z:1e,G,<room>`) and of the device,
which is in no room's group yet (`z:1e,D,<rf>`),
and one `r:` for each member whose error flag is set,
one 0x20 add link partner radiogram with the room flag naming the device,
addressed as in a move, which every member of the room takes,
one to each window contact among its partners,
and one to the new device for each partner
(two shutter contacts are not linked with each other), then 0x22 set group,
then the metadata with the device listed under its name in the room,
the room's master set by the rule below,
then a re-read of its C line.
Without `name` it is listed under the default a repair's listing gives
(RadioHealth.D200-A): `<room name> <type> <n>`,
such as `Bath radiator thermostat 2` beside `Bath radiator thermostat 1`,
and `<type> <n>` where that would pass 32 bytes ("A listed device's name",
under Repairs).
A device whose C line names another room (paired long ago and never listed) is
first unlinked from that room with 0x23 remove group and 0x21 remove link partner,
as in a move.

**A new room.**
`{"room_name": "Bad"}` makes a room and moves or adds the device into it
in one request; no room is made empty.
The name is taken trimmed, not empty and of at most 32 bytes,
as a room's rename takes it (`name_empty`, `name_too_long`).
The server picks the id:
the lowest from 1 to 254 that no room of the room list, hidden rooms included,
no device's entry in the list and no device's C line names,
hidden devices' among them,
so that the new room takes over no other room's device;
where none is left the request is refused with `409` `room_ids_full`.
`room_name` needs the capability `structure`, as `room_id` does,
and a body with both is refused with `400`.
The lines to the Cube are those of a move or an add into an empty room,
so the link half is 0x22 set group alone, after the wakeups,
and the metadata written lists the new room.
Its master is set by the rule below:
the device where it is a radiator or wall thermostat, else 000000.
Nothing is copied, the room having nothing to copy from:
`copy` is not read and `configure` is not needed.
The answer names the room:

```json
{"ok": true, "room_id": 7, "budget": {…}}
```

A room a move leaves empty stays in the list (`DELETE …/rooms/{id}` removes it).

The metadata is written after the links, as in any move or add.
Where that write fails,
the device's group is the new id while the list lacks the room:
once its C line is read again,
the `list` repair with `room_name` ("Repairs", below)
lists the room with the device,
or the same request again makes a room, under the next free id.

**The rooms' masters.**
A move, an add and a removal (`DELETE …/devices/{rf}`)
set the master of each room whose members they change,
by one rule (FakeGroup v1.1, Block 6):
a master that is still a radiator or wall thermostat of the room stays;
else the room's wall thermostat,
else its first radiator thermostat in the list's order,
never a window contact or an eco switch;
000000 where the room has neither left.
So a radiator or wall thermostat put into a room at 000000 becomes its master,
and a room left with its wall thermostat alone gets the wall thermostat,
where the original software writes 000000.
The other rooms keep their masters.

A thermostat put into a room that existed before, by an add or a move,
then gets the room's state and settings, in the order of the copy
the original software gives a device it pairs or moves (RoomMajority, Block 2):
0x40 with the room's state from before the change, to the device directly,
with an error reset first, and one more and a retry after a discard,
only where the device's flag is set:
its mode, setpoint and `until`, the state the room checks would send the room
again (RoomMajority.D8-A; "The room checks", below: Massimo's own setpoint,
what most of the room's thermostats show, the newest change,
the master's, the wall thermostat's, a radiator thermostat's),
read under the structure lock before the device is linked,
so that the new device's own state,
which may reach the room's thermostats first, does not count,
and held for the room checks;
where Massimo set the room another state since it was read,
as by `PUT …/rooms/{id}/setpoint` while the links were sent,
that setpoint, Massimo's own command coming first;
auto with temperature 0, the week programme, where the room's state is auto on
its programme, where it has none, or no other thermostat,
as the original software sends it always;
after a wakeup of the room,
0x11 to the device and to every thermostat of the room the Cube holds a valid state for,
with the room's comfort, eco, maximum, minimum and window-open temperatures
and window-open minutes, each keeping its own temperature offset:
one it holds none for, whose settings did not count, is not given the others';
after a wakeup,
0x12 with the room's boost, descaling and valve settings to the device;
after a wakeup, one 0x10 per day of the room's week programme that differs from
the device's own, then 0x11 to the device once more.
The room's settings are decided by the one rule that the report of members
that differ and the configuration's repair take too (RoomMajority.D9, D5-A),
each group on its own:
the temperatures, the valve settings and each day of the week programme
are what more than half of the room's other thermostats share,
else those of the first of the room's order that has them:
its master where it is a thermostat of the room, its wall thermostat,
its radiator thermostats in the Cube's order;
a thermostat the Cube holds no valid state for
(`reported` false or `out_of_date`) is passed over.
The window-open minutes and the valve settings,
which only radiator thermostats store in full, are decided among them;
without one, they are the wall thermostat's boost settings
and the original software's window-open minutes, descaling and valve limits.
The device keeps its own temperature offset and display mode.
The room's settings are those with the writes still on their way,
as for `PUT …/devices/{rf}/config`.
A hidden device is neither linked with the device nor given anything,
nor taken for the room's state or settings.
A room without another thermostat the Cube holds a valid state for
has no settings to copy, and the device gets 0x40 alone;
a shutter contact or an eco switch gets nothing.
With `"copy": false` the device keeps its own state and settings.
The copy needs the capability `configure` as well as `structure`,
since its 0x11 changes the room's other thermostats too:
without it the request is refused with `403` before anything is sent,
unless the body says `"copy": false`, which skips the copy;
`name` alone never starts it.
The copy costs radio budget,
0x11 and 0x12 about 3 % each and 0x10 about 8 % per day,
so a factory-fresh thermostat takes about 65 % of an hour's budget with every day sent;
the queue waits for the budget as for every write.

The answer is

```json
{"ok": true, "copied": {"state": {"mode": "manual", "setpoint": 5}, "temperatures": ["0a010a", "0a0b0c"], "valve": true, "days": 5}, "budget": {…}}
```

with `copied` where the copy ran, absent without it (`"copy": false`,
a device that is no thermostat, a rename): `state`, the state its 0x40 carried,
`mode` with `setpoint` (none for auto on the week programme) and `until` (a holiday's end,
as `PUT …/rooms/{id}/setpoint` takes it), and `state_from`,
`room` for the room's or Massimo's setpoint to it,
`default` where the room had none and the 0x40 carried auto on the programme;
`temperatures`, `valve` and `days`, what of the room's settings was sent,
`days` the days of the room's week programme that differed from the device's own
and were sent, 0 where none did;
`config_skipped` where none was and why: `no_other_thermostat`,
the room has no other thermostat, or `no_valid_state`,
the Cube holds no valid state for any other thermostat of it,
as after its restart until they report;
`"confirmation": "pending"` where the device went into a room (see "Structure
changes read back", below),
and `"mode_not_set": true` in `copied` when the Cube discarded the 0x40,
which leaves the device's mode as it was and ends nothing:
on 2026-11-04 the Cube discarded a direct 0x40 to a device in a room.
The room's state then goes once more as a room command,
to the room's addressee after the programme (RoomMajority.D16-A),
with `"room_mode": true` in `copied` where the Cube took it,
which counts as Massimo's own setpoint to the room ("The room checks");
its discard ends nothing either,
and nothing is sent where the room has no state.
Any other command of the copy that fails ends it with its error (`502`,
`409` when superseded), which says that the device is in the room:
what was sent until then stays sent,
and `PUT …/rooms/{id}/config` and `PUT …/rooms/{id}/program` complete it.
The links and the metadata of one change of rooms and devices at a time
are written per Cube (this route, `DELETE …/devices/{rf}`,
`DELETE …/rooms/{id}`, `PUT …/rooms/{id}`):
a second request waits for the first's metadata, up to its time limit,
and then answers `503`; the copies run side by side afterwards.

### DELETE /api/v1/cubes/{sn}/devices/{rf}

Removes a device from the Cube, with the capability `structure`,
as the original software removed one on 2026-11-15.
A device in a room, the metadata's or else its C line's,
is unlinked from that room first:
after a wakeup of the room (`z:1e,G,<room>`),
one `r:` for each other member of the room whose error flag is set
(the queue resets the device itself where it is flagged),
then one 0x21 remove link partner radiogram with the room flag naming the device,
which every member of the room takes,
addressed to the first of the room's order, as a room command is
(see `PUT …/rooms/{id}/setpoint`):
the room's master where it is a thermostat of the room,
else its wall thermostat, else its first radiator thermostat,
one the Cube holds no valid state for passed over;
where the room's other members are window contacts only, each gets its own 0x21.
No 0x23 and no 0x21 go to the device itself: `t:` resets it.
Hidden devices are no partners,
and a device whose C line names room 255 is not unlinked at all.
Then `t:01,1,<rf>`, delete with the force flag,
which the Cube answers `A:` and which makes it send the device a factory reset;
then, for a device the metadata lists, the metadata without it,
its room's master set as "The rooms' masters" under `PUT …/devices/{rf}` says.
The server's copy forgets the device at once:
it is gone from the devices, the rooms and the counts,
and the stream reports `metadata` (for a listed device) and `device_forgotten`.
The answer is `{"ok": true, "budget": {…}, "confirmation": "pending"}`.

**Structure changes read back.**
The Cube accepts a removal's, a placement's or a move's radiograms at once,
but the room's members take them at their next wakeup, about ten minutes on,
and the Cube holds a memory slot for each until then;
it reports its free slots only in `S:` replies and in the `H` line of a new connection.
So such a change answers `"confirmation": "pending"`,
and the server reads it back 2, 6 and 12 minutes after it:
done once a budget the Cube reported after the change shows the free slots back
at their count before it; at the last check, where the Cube reported none since,
the server reconnects once for a fresh `H` line (only with `RefreshInterval` set,
as the budget refresh after writes).
The outcome is the Cube's log event `structure` (see the log, below):
at `info` when done, at `warn` when not confirmed,
or when the change left a member of the rooms concerned with the error flag
or a link error it did not have before.

A device the metadata lists without a C line, a leftover,
loses its entry in the metadata, its room's master set as above,
and nothing is sent by radio.

The answer is `{"ok": true, "budget": {…}}`.
A hidden device and an unknown address are `404`, the Cube itself `400`,
a Cube that is not connected `503`;
a write that fails is `502` with the Cube's answer, and stops the removal there:
one that stops after the unlink leaves the device in its room,
without links or group, and a second `DELETE` finishes it.
The device is paired again like a new one (Pairing).

The Cube drops a device only when it answers the reset:
a device out of range or out of battery stays in the Cube's memory,
and comes back, unlisted, with the server's next full read of the Cube
(a reconnect or the periodic refresh);
the Cube's device lists in between do not bring it back.
Seen on hardware for devices that never report (cube-protocol.md);
that one which answers is dropped is expected, not yet seen.
Such a device is parked in room 255 instead, and hidden (above).

### PUT /api/v1/cubes/{sn}/devices/{rf}/config

Write a thermostat's settings.
Every field is optional and merged into the device's current configuration,
the writes still on their way to it (`confirmation` `pending`) counted as written;
one reported not confirmed no longer counts.
A Cube's configuration writes run one after the other:
a device's, a room's, a week programme, the copy of a room's settings,
the repair that re-sends a configuration
and the restore of a predecessor's settings (`life/restore`).
What a copy, that repair or that restore sent counts as written too,
until the device shows it, for ten minutes at most:

```json
{"comfort_temp": 21, "eco_temp": 17, "max_setpoint": 30.5, "min_setpoint": 4.5,
 "temp_offset": -0.5, "window_open_temp": 12, "window_open_minutes": 15,
 "boost_minutes": 5, "boost_valve_pct": 80, "decalc_day": "saturday", "decalc_hour": 12,
 "max_valve_pct": 100, "valve_offset_pct": 0, "display_actual": true}
```

Temperatures 4.5 to 30.5 in steps of 0.5, the offset −3.5 to 3.5,
window minutes 0 to 60 in steps of 5, boost 0 to 30 in steps of 5 or 60,
boost valve 0 to 100 in steps of 5, hours 0 to 23, valve percentages 0 to 100;
`display_actual` is for wall thermostats only.
The temperature fields go as radiogram 0x11, the boost,
descaling and valve fields as 0x12, the display as 0x82,
each directly to the device after a wakeup of its room.
Wall thermostats take the same radiograms;
the values they do not store are filled in from a radiator thermostat of the room.
Shutter contacts and eco switches answer `400`.
The answer is the same as for a setpoint;
afterwards the server re-reads the device's configuration from the Cube
for the temperature, boost, descaling and valve fields.
The answer's `confirmation` says whether the device's configuration shows
what was written (see "Writes confirmed by the devices").
The display mode is no part of the configuration the Cube reports:
it is confirmed by the wall thermostat's state, `display_actual`.

### GET /api/v1/cubes/{sn}/config

The settings and week programmes of all rooms and thermostats of a Cube
in one answer (capability `read`),
with the radio budget as the Cube last reported it:

```json
{"budget": {"duty_cycle_pct": 4, "free_memory_slots": 50, "updated_at": "…", "max_memory_slots": 50},
 "rooms": [{"id": 1, "name": "…", "program_etag": "p…",
   "value": {"source": "0a0101", "comfort_temp": 21, "eco_temp": 17, "…": "…", "program": {"monday": [], "…": []}},
   "devices": [{"rf_address": "0a0101", "name": "…", "type": "wall_thermostat", "silent": false, "out_of_date": false,
     "config": {"comfort_temp": 21, "…": "…", "display_actual": false, "locked": false},
     "program": {"monday": [], "…": []},
     "pending": ["comfort_temp"], "unconfirmed": []}]}]}
```

**One rule holds for every value**, a room's and a thermostat's:
a value on its way shows the new value,
and the thermostat names it in `pending`;
one past its write's deadline shows what the thermostat shows,
and the thermostat names it in `unconfirmed`
(see "Writes confirmed by the devices").
What a copy of settings or a repair sent is on its way too,
named in `pending` until the thermostat shows it, for ten minutes at most;
it is never named in `unconfirmed`.
`pending` and `unconfirmed` name the fields of `config`
and the days as `program.<day>`, `program.<day>.2`;
a setpoint or mode on its way is not listed.

`devices` are the room's thermostats, radiator thermostats first.
`display_actual` and `locked` are what the thermostat's state says,
or the value on its way,
and are left out where no write is bringing one
and the Cube holds no valid state for the thermostat: unknown.
A radiator thermostat has no `display_actual`;
a wall thermostat has no `window_open_minutes`, `decalc_day`, `decalc_hour`,
`max_valve_pct` or `valve_offset_pct`.
`silent` says that the Cube holds no valid state for the thermostat:
it has not reported since the Cube's restart, or is out of date.
`out_of_date` says that it is out of date,
the Cube not having heard it for some minutes; `silent` is then true too.

A room's `value` holds the fields of `GET …/rooms/{id}/config`
(`id`, `name` and `devices` aside)
and, as `program`, a week as `GET …/rooms/{id}/program` gives its days,
decided in the same way over the thermostats' values here.
Where nothing is on its way, the three answers agree.
A room without a radiator thermostat has no `window_open_minutes`,
`decalc_day`, `decalc_hour`, `max_valve_pct` or `valve_offset_pct`.
A room without a thermostat has no `value` and no `program_etag`,
and an empty `devices`.
`program_etag` is the tag to send as `If-Match`
with a write of the room's programme.

Not listed are a thermostat in no room,
and one whose C line names no room or another one
than the room list does (it is listed in the room its C line names, if any).
Hidden devices and rooms are left out.
A Cube that has not connected yet answers `503`
(`cube_not_connected_yet`).

The answer is read live from what the server holds, one value after
another: it is no atomic snapshot.
A client loads it once and follows the Cube's events (`GET …/events`)
for what changes, rather than asking again at each event.

### POST /api/v1/cubes/{sn}/config/plan

What a settings run would send, and what it would cost
(capability `configure`; a change with `locked` needs `lock` too).
Nothing is sent.

```json
{"changes": [{"room_id": 3, "set": {"eco_temp": 16, "program": {"monday": [{"temp": 16, "until": "24:00"}]}}},
             {"room_id": 3, "rf_address": "0a0101", "set": {"temp_offset": 0.5, "locked": true}}]}
```

A change without `rf_address` is for every radiator and wall thermostat
of the room; a later change of a field wins over an earlier one.
`set` takes the fields of `PUT …/devices/{rf}/config`,
`program` with the days to write, and `locked`.
`temp_offset` is per device only,
a wall thermostat takes no `decalc_day`, `decalc_hour`,
`max_valve_pct`, `valve_offset_pct` or window minutes,
and a radiator thermostat no `display_actual`:
such a setting answers `400 config_field_not_for_device` for a named device,
`400 config_field_not_for_room` for a room where no thermostat takes it
(and for `temp_offset`), and is left out for the others of the room.
An unknown field answers `400`.
Hidden devices and virtual wall thermostats are no targets.

```json
{"plan": "…", "cost_pct": 7, "duty_cycle_pct": 12, "ceiling_pct": 70,
 "rooms_now": 1, "backup": true,
 "rooms": [{"room_id": 3, "wakeups": 1, "radiograms": 3, "cost_pct": 7, "warnings": [],
   "devices": [{"rf_address": "0a0101", "changes": [{"field": "eco_temp", "old": 17, "new": 16}]}]}],
 "equal": [{"rf_address": "0a0102", "field": "eco_temp"}]}
```

Only what differs from what is written, values on their way included,
is sent; `equal` names what is left out.
A week day goes to the room in one radiogram
where no member of it, a window contact too, is silent
and every radiator and wall thermostat of it ends with that day,
else to each thermostat.
Every other setting goes to each thermostat.
`rooms_now` counts the rooms, in order,
that fit under the ceiling now;
the costs are estimates, a wakeup about 3 % and a radiogram 1.25 %.
`backup` says whether the run takes a backup first
(a Cube with a row in the store).
`stuck`, with `held_slots` and `max_slots`, is there
where the Cube may send nothing on of what it takes:
10 or more of its memory slots held at a duty cycle of 0 %
with nothing sent to it for 15 minutes, or the run it holds found so.
`POST …/reboot` frees it.
`warnings` holds `silent` for a room with a member the Cube holds no state for.
A request with nothing that differs answers `400 config_nothing_to_send`,
one that would put a minimum above the maximum `400 config_min_above_max`.

**Retry and Undo** of the run the Cube holds, once it is over,
take in place of `changes`:

```json
{"of": "<run id>", "action": "retry", "room_id": 3}
{"of": "<run id>", "action": "undo"}
```

- `retry` goes on with the same run: same id, kind and record of old and new values.
  It sends what is not `confirmed`, of one room with `room_id`, else of all.
  After a discarded send, a device that shows what it showed before it
  is sent the value, also where somebody set that again meanwhile.
- `undo` is a new run, `kind` `undo`, of the old values of what the run sent.
  A device that has a value something else set since is left alone.
  A field that was `sent`, `unconfirmed`, `partial` or `unknown`
  gets the old value even where the device still shows it.
  What a device showed before a send that was `confirmed`, `skipped`
  or `failed` is a later value like any other,
  and a day left in part is judged by the halves of the run's day too.
  Three limits, each shown by the plan's changes before the undo is started:
  - A device that shows what it showed before a send not seen to arrive,
    as an `unconfirmed` one, gets the old value of the plan,
    also where the send arrived and somebody set that value again.
  - A day left in part whose first seven points were kept
    while only a later one was changed is taken for that half and replaced.
  - A value found where the run wanted it after a restart, before it was sent,
    is covered by the undo, also where somebody else set that same value.

Both judge by what the devices show, the C line,
for the key lock and the display the list's entry,
not by values on their way.
A field cut off, or sent and not yet seen, is decided only once its device
has been read, after the run has started (`why` `reading`);
the plan counts it as to be sent.
The answer is a plan as above, `old` what the device shows,
with `changed`, like `equal`, naming what is left alone,
in an Undo also a field whose old value the Cube did not say.
Until the Cube has been read in full since the server started,
both answer `503 cube_not_connected_yet`.
An `of` that is not the Cube's run answers `404 config_run_unknown`,
a run that is still going `409 config_run_running`,
and `400 config_nothing_to_send` where nothing is left.
A run that changed key locks needs `lock` for both.

### POST /api/v1/cubes/{sn}/config/run

`POST …/config/run?plan=<hash>`, with the body of the plan,
starts the run (capability `configure`, `locked` also `lock`)
and answers `202` with `{"id": "…", "rooms": 2}`.
The plan is made again; another hash answers `409 config_plan_changed`.
A Cube has one run at a time (`409 config_run_running`),
and none during a restore (`409 restore_running`, also for a retry, an undo and `DELETE`);
a restore is refused while a run runs or waits.
A Cube with a row in the store is backed up first (`before_restore`,
note "settings run"; `503 config_backup_not_stored`).
A retry or an undo is started the same way, with its body and the plan's hash,
and answers with the same `202`; a retry's `id` is the run's own.
Who starts it is the run's starter from then on.

#### The settings lock

While a Cube's run is `running` or `waiting`, its settings are locked,
for everyone, the page, API keys and integrations alike:
these answer `409 config_locked` with the run's id in `params.run`:

- `PUT …/rooms/{id}/config` and `…/program`,
- `PUT …/devices/{rf}/config`, `…/program` and `…/lock`,
  those of a virtual wall thermostat included
  (its `temp_method` and `rf_address`, which the server alone holds, stay free),
- `POST …/devices/{rf}/repair/config`,
- `POST …/devices/{rf}/life/restore`,
- `PUT …/devices/{rf}` where it would copy a room's settings
  (a move into another room without `"copy": false`).

An apartment's room configuration, programme and device lock are refused alike.
A scoped user gets the code without `params`, and an `error` that names no run.
A run stops, as one whose starter may not send any more,
once its starter is limited to apartments.

The LAN proxy answers a client's radio commands for week programmes,
temperatures, valve, display and key lock with a discard.
Setpoints, modes, boost, holiday, the other repairs, names and pairing stay free.
A thermostat's own dial and buttons, and any tool that reaches the Cube
without this server, cannot be locked.
The lock holds from the first request after a restart,
and where the stored run cannot be read the writes are refused.

The run sends one room at a time, its commands one after another
through the queue at low priority.
All Cubes send on one frequency, so what sends settings takes turns:
the next room, of any Cube, begins once the last one sent is confirmed
or has failed, or 60 seconds after its last command without either.
Runs in line go by who asked first, and a run asks again for each room;
one that waits for anything else (`budget`, `cube`, …) holds nobody up.
A restore takes the turn for each step,
but does not wait for its own last one.
A single write of settings or of a week programme
(`PUT …/config`, `PUT …/program`, `POST …/repair/config`)
waits for what another Cube has on the air, before the runs in line,
and is answered once its Cube took it;
where its time limit ends first it answers `502 command_timed_out`
and nothing is sent.
Temperatures, modes, the boost and the key lock go at once;
the next turn of another Cube begins five seconds after them at the earliest.
Moving, pairing and removing devices take no turn.

A Cube can accept every command and send none of them on, until it is rebooted:
its memory slots stay held and its duty cycle at 0 %.
Where a run's Cube still says so at a greeting
two minutes or more after a room was sent, the run sends it no more
(`why` `stuck`) and goes on by itself once the slots are free.
At a room's turn its commands are built again:
a value the thermostat has by now is not sent,
one that is no longer the plan's `old` is skipped.
It waits while the Cube is not connected or does not answer
(a command left unanswered pauses the run for a minute),
while the next command would take the budget above 70 %
or the free memory slots are too few
(counting, by the estimate, what it has sent itself since the Cube's last greeting:
the replies to its sends can lag far behind the real duty cycle,
so the run reconnects for a fresh figure two minutes after its last send,
and then ever less often, at the latest every ten minutes),
and, up to an hour, while a member of the room fell silent after the run began
and the room would otherwise get a radiogram to all its members.
A room goes in parts where the free memory slots, read once more,
still do not take it whole,
and where the budget has held it for ten minutes and a part fits.
Only a command the Cube discarded fails a room.
A command the connection cut off is `unknown`
until its devices are read again, 30 seconds later at the earliest:
one that shows the new value is `confirmed`,
one that shows the old one, or what it showed before the send,
is sent again once
(a day of two radiograms of which some arrived is sent again whole),
any other is `skipped`.
It ends by itself where it has sent nothing for two hours, with its Cube,
and where the user who started it, or the API key, may no longer send it
(gone, disabled, or without `configure`, or `lock` for key locks);
of a call through an integration, the integration's own user, its link,
its installation and its approval are needed too.
The two hours leave out the wait after a start.
A restore of the server's users or integrations ends it as `starter` too
(a Cube's restore goes on),
as its user's and key's ids may be somebody else's afterwards.

A run of a Cube with a row in a writable store is kept there
and goes on after the server stops or is killed;
elsewhere it is held in memory and ends with the server.
After a start it waits (`why` `restart`)
until seven minutes after the Cube's first greeting,
reads the Cube again, waits for no member that is silent then,
and judges what was on its way (a day of two radiograms half by half):
a value the device shows is `confirmed`,
an old one is sent again, once after a restart at most
(then `unconfirmed`), any other is `skipped` `changed`.
It is not resumed where the server was away for more than a day,
or where both clocks still read more than ten minutes before the run's last time
once that wait is over;
both are judged again after the read that follows it.
A value sent in part is left (`skipped` `changed`)
where another value is on its way or set since.

While an automatic update is due, no room begins (`why` `update`)
for two minutes at a time, fifteen at most in one update window,
and none while an update is being started or runs.
"Sent" says that the Cube accepted a command;
only what the thermostat then shows confirms it.

### GET /api/v1/cubes/{sn}/config/run

The Cube's run (capability `read`), `{"state": "none"}` where there is none;
a stored run that cannot be read is an error, here and at `DELETE`.
A run that is over is held until the next one,
after a restart too where it is stored:

```json
{"id": "…", "kind": "send", "state": "waiting", "why": "budget", "by": "anna", "started": "…",
 "rooms": [{"room_id": 3, "state": "waiting", "why": "budget",
   "devices": [{"rf_address": "0a0101", "state": "waiting",
     "changes": [{"field": "eco_temp", "old": 17, "new": 16, "state": "waiting"}]}]}],
 "budget": {"duty_cycle_pct": 66, "free_memory_slots": 50, "updated_at": "…"}, "ceiling_pct": 70}
```

`kind` is `send` or `undo`;
`state` of the run is `running`, `waiting`, `done` (nothing left to send),
`aborted` or `interrupted`;
`why` is `cube`, `budget`, `queue` (other commands held the queue),
`reading` (a cut-off command waits for its device to be read), `silent`,
`restart`, `update`, `store` (the run could not be stored, so nothing is sent),
`turn` (another Cube has its turn; a run that waits
for its own last room to be confirmed stays `running`)
or `stuck` (the Cube sends nothing on of what it takes),
and of an interrupted run `idle`, `stopped`, `away` or `starter`.
The state of a room, a thermostat and a change is `waiting`, `sending`,
`sent`, `confirmed`, `unconfirmed`, `partial`, `failed`, `skipped`
(`why` `changed` or `gone`), `unsent` (the run ended first)
or `unknown` (cut off, and not settled by a later read).
A device that showed the new value before it was sent
confirms it only once it is read again.
A run that is over still turns `sent` into `confirmed` or `unconfirmed`,
and either into `skipped` `changed` once a later write is proven:
another value on its way,
or one shown that is neither the new one, the plan's `old`
nor what the device showed before the send.
Its command is acknowledged only where the run is `done`
and no room failed, was skipped, sent in part or cut off.

### DELETE /api/v1/cubes/{sn}/config/run

Aborts the run (capability `configure`) and answers as the `GET`:
a room not begun is not sent, a command being sent finishes,
the waiting ends at once.
The answer comes before the run has ended: it may still say `running` or `waiting`.
`404 config_run_none` where no run is running or waiting.
The abort is stored before it is answered,
so that a restart does not take the run up again.
Where the store does not take it, the answer is an error:
the run sends nothing more, its end is written again until it is stored,
and a second `DELETE` writes it too.

### GET /api/v1/cubes/{sn}/rooms/{id}/config

The room's settings as the UI edits them:
the common fields above (without `temp_offset` and `display_actual`),
decided over the thermostats whose C line names the room by the one order
(RoomMajority.D9, D19-A),
as the copy of `PUT …/devices/{rf}`, the configuration's repair
and the room's differences (`mismatches`, `temperatures`) decide them,
each group on its own:
the five temperatures what more than half of the thermostats share,
else what the first of the room's order has
(its master where that is a thermostat of the room, else its wall thermostat,
else its first radiator thermostat, then each other one).
The boost, descaling and valve settings are one group,
decided so among the radiator thermostats alone, which alone store it all,
as are the window-open minutes;
a wall thermostat's boost settings count only in a room of wall thermostats alone,
with the original software's defaults for the rest.
A thermostat the Cube marks out of date is passed over while another is not;
while one of the room's thermostats has not reported since the Cube's restart
(`reported` false and not `out_of_date`),
as the room's differences wait for them all,
and where every one is out of date,
they are decided over them all,
so that the room's settings stay as they were while its thermostats report one by one.
`source` names the first thermostat of that order that stores the room's temperatures,
else the first of the order.
A `devices` list gives each thermostat's `rf_address`, `type`, `name`,
`temp_offset` and, for wall thermostats, `display_actual`;
a room without a thermostat has no `source` and an empty list.

### PUT /api/v1/cubes/{sn}/rooms/{id}/config

The same body as for a device, without `temp_offset` and `display_actual`,
applied to every thermostat of the room after one wakeup:
temperatures to radiator and wall thermostats, boost to both,
descaling and valve limits to radiator thermostats only.
The answer lists every device:

```json
{"ok": true, "devices": [{"rf_address": "0a0102", "name": "…", "ok": true, "discarded": false}], "budget": {…},
 "confirmation": "pending"}
```

`ok` is true when every device took the write; `502` only when none did.
`confirmation` is `pending` until each device that took it shows it in its
configuration (see "Writes confirmed by the devices").

### GET /api/v1/cubes/{sn}/rooms/{id}/program

The room's week programme, keyed by weekday as in a backup,
each day decided on its own as the configuration's groups are (above):
what more than half of the room's thermostats have,
else the first of the room's order's,
a thermostat out of date passed over as there (RoomMajority.D9, D19-A);
a programme written and not yet in a thermostat's configuration counts as written.
Plus `source`, the first thermostat of that order whose whole week is the room's,
else the first of the order; its tag `etag` (also the `ETag` header),
`pending`, `program_consistent` and `differing_days`,
the days (`["monday", …]`, empty where none) on which the thermostats
the Cube holds a valid state for, by their C lines, have different programmes,
a written one counted as written, under the same tag;
`404` for a room without a thermostat (`room_no_thermostat`,
`room_thermostat_unplaced`).
`GET …/devices/{rf}/program` gives one thermostat's own the same way,
under its room's tag;
a virtual wall thermostat's is its room's.

A room's programme, a virtual wall thermostat's among them,
carries two read-only fields of the Cube's clock,
its local time without a time zone.
`cube_now` is that clock as the answer was made, `"2026-12-24 16:12:40"`:
a client tells `next_switch`, or a holiday's end, against it,
whatever its own clock and time zone are.
It is taken from the Cube's greeting, which gives the time to the minute,
so it runs up to a minute behind the Cube's own,
and is omitted where the Cube's time is unknown.
`next_switch` is
the room's next switch point, `"2026-12-24 17:00"`:
the next time the temperature changes that day,
else the midnight that ends the day, `"2026-12-25 00:00"`.
A switch point within a day between two equal temperatures is no change.
Midnight always counts, whether the temperature changes there or not,
since a temperature sent in `auto` ends there
([cube-protocol.md](cube-protocol.md),
"How devices report");
a programme that holds one temperature all week therefore names the next midnight.
It is omitted where the Cube's time,
or the programme's temperature at that time, is unknown.
Neither is part of the tag.

**The programme's tag.**
An editor that read a programme sends its tag back with its write,
in `If-Match` (quoted, `W/` taken, `*` for any),
and a programme changed since, in another client or at a device,
is refused with `412`, whose body and `ETag` carry the current tag,
instead of being overwritten unseen; nothing is sent then.
A write without `If-Match` is unconditional, as before.
The tag covers every thermostat's programme of the room,
since a write to the room or to one member changes the room:
it changes where a member's programme changes, though the room's stays,
and not where only who decides the room's programme changes
(a thermostat passed over or back, another master),
which no one made to a programme and which refuses no write.
A member's tag is its room's,
and `program_consistent` is false while the members' programmes differ.
A programme written and not yet in the devices' configurations,
which the server re-reads within minutes after a write,
counts as written: the GET shows it, `pending: true`, under its own tag,
so a write based on the copy from before it is `412` too.
It is pending until the configurations show it, or for ten minutes at most.
A write's answer carries the new tag, `"etag"`.
A device's `config` event says what its new configuration changed,
`"changed": ["program", "temps"]` (the presets, boost and valve settings),
and `etag` where the programme changed;
its room's virtual wall thermostat has the same `config` event,
and one with `"changed": ["settings"]` when its own settings change.

### PUT /api/v1/cubes/{sn}/rooms/{id}/program

Write the week programme of a whole room, any subset of days:

```json
{"monday": [{"temp": 17, "until": "07:00"}, {"temp": 21, "until": "20:30"}, {"temp": 17, "until": "24:00"}],
 "saturday": [{"temp": 19, "until": "24:00"}]}
```

Each day has 1 to 13 points with increasing times,
the last at 24:00 (`"0700"` and `"until_min": 420` are accepted as well).
One radiogram 0x10 per day (two for a day with more than 7 points) goes to the
room as a group command, which every thermostat of the room takes,
as the original software sends it.
`PUT …/devices/{rf}/program` writes the same body to one thermostat directly.
Both answer like a setpoint, with the programme's new `etag`,
after any write of the room's or a thermostat's configuration under way,
which they wait for, so that the two go one after the other;
`confirmation` is `pending` until each thermostat's configuration shows the days
(see "Writes confirmed by the devices").

### PUT /api/v1/cubes/{sn}/devices/{rf}/lock

Lock or unlock the buttons of one thermostat (the key lock,
"LoC" on the display, `panel_locked` in its state).
Body `{"locked": false}`; the answer is the same as for a setpoint,
its `confirmation` the device's `panel_locked` (see "Writes confirmed by the devices").
The command is radiogram 0x80,
which the original software lists but never sends;
it is sent directly to the device after a wakeup of its room and takes effect
immediately (both directions verified on radiator thermostats).
On the device itself the lock is toggled by pressing Auto/Manu and the second
button (Boost or the moon/sun key,
Mode/Menu and Boost/OK on a wall thermostat) together.

### POST /api/v1/cubes/{sn}/devices/{rf}/battery

Marks new batteries in a device:
a device whose `battery` is `weak` or `low` and whose flag is off,
`battery_low` as the Cube shows it now, is `ok` at once,
rather than when the server's rules say so,
a low one an hour after its flag went (see the devices' `battery` above).
The body is `{"replaced": true}` and nothing else;
the route needs the capability `configure`, and sends nothing to the Cube.
The answer is the level, the one before, and whether it changed:

```json
{"battery": "ok", "from": "low", "changed": true}
```

A device that is `ok` already answers `{"battery": "ok", "from": "ok", "changed": false}`.
The change is a `battery` event in the log, as every change of a level is,
its `summary` with `cause` `replaced`, and `by` naming who marked the batteries,
beside the request's `change` line;
the server reads it back at a start with the device's states,
so that the level stays `ok` across a restart.
Later reports follow the rules of an `ok` device:
the flag seen again makes it `weak`, held for 15 minutes `low`.
`409` while the device's flag is on, since the device has not reported its new
batteries yet, and while the Cube holds no current report of the device,
since the Cube's restart or for some minutes (`reported` false):
the error says to wait for the device's next report.
`404` for a device the Cube does not have;
`400` for another body, a virtual wall thermostat and the Cube itself,
which have no batteries.

### Factory reset: POST /api/v1/cubes/{sn}/factory-reset

Sets the Cube back to its factory state (`a:`):
its rooms, devices and programmes are lost,
so make a backup first. Needs `factory.reset`; no window is needed.

The request answers `{"accepted": true}` only where the Cube answered `A:`;
that the Cube answers so is assumed, not observed (docs/cube-protocol.md).
It is refused with `cube_not_connected` while the server is not connected
to the Cube, with `cube_reset_wrong_cube` where the Cube connected reports
another serial than this one, asked again when the `a:`'s turn comes,
with `cube_reset_running` while another `a:`,
a proxy client's among them, is under way,
with `restore_running` or `config_run_running`
while a restore or a settings run is going,
and as another change does where one holds the Cube's rooms and settings.
An `a:` that never left the server fails with `cube_reset_not_sent`.
One sent and not answered with `A:` fails with `cube_reset_not_confirmed`:
the Cube may or may not have been reset.
Either way, once it was sent the server reads the Cube again
ahead of what waits, and takes no other change of its rooms and settings,
restores and settings runs among them, until it has.
An accepted one closes an open window of the proxy.
At the `A:`, to this request or to a proxy client's `a:` passed in the window,
the server ends every room and device life it knows of that Cube,
whatever the Cube lists next:
no apartment holds a room made after,
and a Cube that lists its old rooms all the same
gets them as new rooms, which an owner puts back into their apartments.
Apartments and stays remain. Without an `A:` nothing ends.
The log says who did it
(a `change` with `action` `cube.factory_reset`,
or `cube.factory_reset.unanswered`).

### The proxy's factory reset window: POST, GET, DELETE /api/v1/cubes/{sn}/proxy/reset-window

A client of the LAN proxy that sends `a:`, the Cube's factory reset,
is not passed on and gets no reply (the log says `proxy_reset_refused`),
unless a window is open for that Cube.
`POST` opens it, or starts it anew, with `{"seconds": 30}`:
1 to 300, 60 where the body is empty.
`DELETE` closes it.
Both need `factory.reset`; `GET` needs `read`.
Each answers the window:

```json
{"open": true, "seconds": 60, "until": "2026-12-26T12:00:00Z"}
```

or `{"open": false}`,
either with `"sending": true` while an `a:` is on its way to the Cube,
which closing the window can no longer take back.

A client's `A:` is taken as `a:`.
An `a:` passes only while the Cube connected is the one of the listener,
no other `a:` is under way, and no restore, settings run or other change
of the Cube's rooms and settings is going.
The window, the client's connection and the Cube's serial are asked again
when its turn in the queue has come,
and it holds the Cube as the server's own reset does.
The window closes when the Cube answers a passed `a:` with `A:`;
one the Cube does not answer leaves it open until it ends.
While one `a:` is under way, however long its answer takes, another is refused.
The window is kept in memory, so that a restart of the server closes it.
The maintenance mode closes it too: switching the mode on closes every
window, the change line `cube.reset_window.close` with who switched it on
from the page, without a user for the command line or an app.
While the mode is on no client's `a:` passes,
and `POST` is `409` `reset_window_in_maintenance`
for the requests the mode lets in.
Opening and closing it are lines of the log with the user,
and so is what became of a passed `a:`
(a `change` with `action` `cube.reset_window.accepted` or `cube.reset_window.unanswered`,
the client's address in `remote` and the user who opened the window).

### Pairing: POST, GET, DELETE /api/v1/cubes/{sn}/pairing

`POST` with `{"seconds": 60}` (optional; 1 to 255,
default 60) puts the Cube into inclusion mode with `n:<seconds>`;
a device whose pairing button is pressed then joins.
255 seconds is the longest a Cube keeps the mode (docs/cube-protocol.md,
"Pairing a device, as the original software does it").
The Cube may end the mode earlier on its own.
The answer is the pairing state:

```json
{
  "active": true,
  "started": "2026-11-05T16:02:10+01:00",
  "until": "2026-11-05T16:03:10+01:00",
  "paired": []
}
```

`409` while pairing already runs, `503` while the Cube is not connected,
`400` for a bad `seconds`.
A `POST` or `DELETE` whose command to the Cube fails answers `502`,
with the code `cube_not_connected` where it met no connection.
`GET` returns the same state at any time; after the end `active` is false,
`ended` says when,
and `paired` keeps the devices of the last pairing until the next one starts:

```json
{
  "active": false,
  "started": "2026-11-05T16:02:10+01:00",
  "until": "2026-11-05T16:03:10+01:00",
  "ended": "2026-11-05T16:02:41+01:00",
  "paired": [{"type": "radiator_thermostat", "rf_address": "0a0b0c", "serial": "TEQ0000001"}]
}
```

`DELETE` ends pairing with `x:` (also when the server counts it as over already,
so that a Cube still in the mode stops) and returns the state.
Pairing ends when the Cube says so (an empty `N` line), on `DELETE`,
or ten seconds after `until`, whichever is first.

The event stream reports `pairing_started`,
then a `paired` event per device that joins,
with `"device": "<rf>"` and `"paired": {"type": …, "rf_address": …, "serial": …}`,
and `pairing_ended`.
A joined device is in the device list right after (`GET …/devices`,
with `"unlisted": true` and no name;
the server fetches its configuration with `c:`) but in no room and not under `rooms`.
Put it into a room with `PUT …/devices/{rf}` and `{"name": "…", "room_id": N}` (above),
which also gives it the room's settings.
A client pairing a device therefore: `POST …/pairing`,
waits for the `paired` event (or polls `GET …/pairing`),
asks the user for a room and a name, `PUT …/devices/{rf}`,
and `DELETE …/pairing` if more time is left and no further device is to come.
Pairing through the LAN proxy, as the original software does it,
uses the same mode (proxy.md).

### GET /api/v1/cubes/{sn}/backup?format=yaml|json

A backup file as `massimo cube backup` writes it: rooms,
devices with configuration and state, Cube settings, NTP servers,
plus the raw protocol lines.
YAML comes as an attachment named `massimo-backup-<serial>-<time>.yaml`.

### Backups

The server keeps a history of each Cube's backups in its store
(docs/store.md section 9 (e)), gzip, a few kilobytes each.
It takes one by itself after a change of the Cube's configuration (`auto`):
the rooms, names, device settings and week programmes,
not the live state and not the NTP servers,
compared with the newest backup's by a hash;
the backup follows once `backups.auto_min` minutes passed without a further change,
at the latest `backups.auto_max` minutes after the first,
and a Cube that has none gets one at once:
at its first connection, or once its last backup is deleted or pruned.
The windows hold across a start of the server, `changed` and `due` with them;
a clean stop takes the backup of a change pending before the Cubes close.
Changes made outside Massimo count as well, once the Cube reports them,
at the latest at the six-hourly refresh.
A restore keeps the Cube's configuration before its first step (`before_restore`)
and the file it was sent (`upload`);
a backup taken by hand is `manual`.
The settings of the section Settings decide how long they are kept:
a Cube's newest `backups.keep_newest` whatever their age,
of the others an automatic one for `backups.keep_days_auto` days and the rest for
`backups.keep_days_manual`.
A Cube without a row in the store (`server run -addr`) has no history:
these routes answer `503`, and `GET …/backup` works as before.

A Cube the store keeps a row of and no runtime serves keeps its backups in reach:
one taken out of the configuration, or one only found by discovery.
`GET …/backups` lists them, without `changed` and `due`;
`GET …/backups/{id}`, its `diff` and `DELETE` work as for a served Cube,
the comparison leaving out the devices its row hides.
It takes no backup and no restore:
`POST …/backups` and the restore's plan and restore answer `409`,
and `GET …/backup` stays `404`.
Such a backup goes onto another Cube as a file:
downloaded, then sent to that Cube's `POST …/restore/plan` and `POST …/restore`.
A serial with neither a runtime nor a row is `404`.
`GET /api/v1/backups/unserved` lists such Cubes (below),
also one that discovery does not hear;
`GET /api/v1/cubes` counts each Cube's backups kept,
served or found (`backups`).

#### GET /api/v1/cubes/{sn}/backups

The history, newest first, and,
while the configuration differs from the newest backup's,
when it last changed and when the automatic backup follows:

```json
{
  "backups": [
    {"id": 12, "taken_at": "2026-11-07T09:14:03.120Z", "reason": "manual", "format": "json",
     "tool": "v0.10.0", "size": 23994, "sha256": "4c1f…", "user": "owner", "note": "before the holidays"},
    {"id": 11, "taken_at": "2026-11-06T18:02:44.871Z", "reason": "auto", "format": "json",
     "tool": "v0.10.0", "size": 23990, "sha256": "9ab0…"}
  ],
  "changed": "2026-11-07T09:30:12Z",
  "due": "2026-11-07T10:30:12Z"
}
```

`size` is the file's, before the store compresses it; `user` is absent for the
server's own backups.
A Cube that is not served has no `changed` or `due` (above).
`id` names one backup for good:
the store never gives it to another, also once the backup is deleted or pruned.
Capability `backup`.

#### POST /api/v1/cubes/{sn}/backups

Take a backup now, as `GET …/backup` takes it,
and keep it as `manual` with the user and an optional note,
`{"note": "before the holidays"}` (at most 200 characters;
another field answers `400`).
`201` with the backup as the list shows it;
`503` while the Cube is not connected,
`409` for a Cube the store keeps a row of and no runtime serves.
Capability `backup`, audited as `backup.take`.

#### GET /api/v1/cubes/{sn}/backups/{id}?format=json|yaml

The backup's file as an attachment named `massimo-backup-<serial>-<time>.<format>`,
as it was stored, or converted to the format asked for.
`404` for an id the Cube does not have.
Capability `backup`.

#### DELETE /api/v1/cubes/{sn}/backups/{id}

Remove a backup from the history (`204`);
the store keeps a tombstone without the file until the retention removes it.
Deleting the newest makes the one now newest the reference of the automatic backup:
from the next look, within a minute,
`changed` and `due` show a configuration that differs from it.
Deleting the last has the server take a new one at once.
Capability `restore`, so that an operator cannot erase the history;
audited as `backup.delete`.

#### GET /api/v1/cubes/{sn}/backups/{id}/diff?against={id}

What differs between two stored backups, as the restore planner sees it:
the steps a restore of `{id}` would send to the Cube as `against` recorded it
(its raw lines and NTP servers), read-only:

```json
{
  "steps": [
    {"what": "write room and device names (room 6: \"Room 6\"→\"Bedroom\")", "radio": false},
    {"what": "0abcde \"Radiator 1\": temperatures comfort 21.5 eco 17.5 …, program saturday", "radio": true, "device": "0abcde", "room": 6}
  ],
  "notes": [],
  "radio_commands": 2
}
```

No steps when the two hold the same configuration.
The restore's options apply (`skip=clock`, `state`, `portal`),
and hidden devices are not compared.
`400` without `against`, `404` for an id the Cube does not have.
Capability `backup`.

#### GET /api/v1/backups/unserved

The Cubes the store keeps backups of and no runtime serves, by serial:
each row that is not removed and keeps at least one backup,
one taken out of the configuration or one only found by discovery,
also while discovery does not hear it and `GET /api/v1/cubes` does not list it:

```json
[
  {"serial": "KEQ0000000", "name": "Old hall", "backups": 3, "newest": "2026-11-09T10:00:00Z"}
]
```

`name` is the row's, absent where it has none;
`backups` counts the backups kept, `newest` is when the newest was taken.
Their backups are listed, downloaded, compared and deleted through
`GET …/backups` and its routes (above).
The served Cubes are not in it, and a server without a store lists none (`[]`).
Web UI: Maintenance → Cube backups draws a fold for each.
Capability `backup`.

### POST /api/v1/cubes/{sn}/restore/plan

What restoring a backup would send, the dry run of `massimo cube restore`.
The body is the backup file, which may be edited by hand:
JSON with `Content-Type: application/json`,
YAML with `application/yaml` or `text/yaml`;
a body that does not start with `{` is read as YAML whatever the header says.
At most 1 MB.
`backup=<id>` takes a stored backup (see Backups) in place of the body,
which is then left empty; `404` for an id the Cube does not have.
The options are query parameters, the flags of the command:
`portal` also restores the portal URL and whether the Cube polls it,
`state` also re-applies each thermostat's mode and setpoint from the backup,
both off unless given (`?portal`, `?portal=true`);
`skip=names,settings,programs,clock` leaves those groups alone.
Nothing is written.

```json
{
  "plan": "558237da9e11cf498b34896fa99b7a4ebe3d05ff163a197e37a76f19b79fd804",
  "steps": [
    {"what": "write room and device names (room 6: \"Bedroom\"→\"Guest room\")", "radio": false},
    {"what": "0a010d \"Radiator Bedroom\": temperatures comfort 21.5 eco 17.0 max 30.5 min 4.5 offset +0.0 window 12.0/15min",
     "radio": true, "device": "0a010d", "room": 6}
  ],
  "notes": ["device 123456 \"New\" (radiator_thermostat, MEQ0000000) is not paired with this cube; pair it and restore again"],
  "radio_commands": 1,
  "duty_cost_pct": 4.25,
  "budget": {"duty_cycle_pct": 4, "free_memory_slots": 50, "updated_at": "…"},
  "ceiling_pct": 70,
  "waits": false
}
```

`steps` are the commands in the order they would be sent,
each with `what` as the command prints it,
`radio` when it sends radio commands (which cost budget;
a step without is a Cube command such as names, NTP servers or time zone rules),
and the device it addresses and the room woken up before it where the command has them.
`notes` are the differences a restore cannot write:
devices in the backup that are not paired (pairing cannot be restored over the LAN),
devices on the Cube that are not in the backup (left alone),
a configuration the Cube has not sent yet.
`radio_commands` counts the radiograms of all steps and `duty_cost_pct` is about
what they and their wakeups will cost of the hourly radio budget,
1.25 % a radiogram and 3 % a wakeup:
an estimate that errs high and is not measured
(a move of a device to another room is several radiograms);
`budget` is what the Cube last reported,
so a client can show the cost against it.
A restore keeps under `ceiling_pct` of the hour's budget;
`waits` says that it would wait for budget or memory slots before its end.
`duty_cost_pct` counts the wakeups too.
`plan` is a SHA-256 over the step list (the texts and the command lines);
`POST …/restore` takes it and refuses to send when the plan it computes then differs,
so what is sent is what was shown.
An empty `steps` means the Cube matches the backup.
A configuration write still on its way counts too:
a device is listed where what it shows or what was written to it
differs from the backup.

The clock group reads the Cube's NTP servers first (an `f:` through the queue,
ahead of queued work); when that fails,
`notes` says so and the servers are not compared.
Hidden devices (room 255 and `MASSIMO_CUBE_<SN>_IGNORE`) are neither compared nor written,
and the names step keeps them, and the rooms they are in, as the Cube has them,
unless the server runs with `-show-hidden`.

`400` for a backup the server cannot read, one from another Cube or
without a serial (`cube.serial` must be this Cube's), a bad option or
an unknown `skip` group; `413` for a body over 1 MB; `503` while the
Cube is not connected;
`409` for a Cube the store keeps a row of and no runtime serves (see Backups).

### POST /api/v1/cubes/{sn}/restore?plan=<hash>

Run the plan: the same body and options as for the plan,
plus the hash it answered.
The server computes the plan again and, when the hash is the same,
answers `202` at once:

```json
{"id": "f0eb2372c18a88c5", "steps": 2}
```

A Cube with a row in the store first keeps a backup of its configuration
(`before_restore`; the restore is refused with `503` when it cannot be stored)
and the file of the body (`upload`), both with the user;
a stored backup restored by `backup=<id>` is not stored again.

The restore is a run of the Cube, like a settings run
(`POST …/config/run`): one at a time, kept in the store,
waiting for the budget and resumed after a restart.
Its steps go in this order:
the clock and the portal; the names, with the rooms to be made;
one step per device that moves to another room;
one step per device for its settings and week programme;
with `state`, one step per room (a room's setpoint reaches every member;
a device in no room has its own).
At each step's turn the plan is made again for that part:
nothing left is done, else what it gives is sent.
No step begins while an earlier one of the clock, names or moves is to be sent.

- A move sends the leave and the join as one step.
  It waits for its own cost only; once the leave is accepted
  the join is sent whatever the ceiling says, and an abort does not part them.
  A move that alone costs more than the ceiling starts once the Cube reports at most 5 %.
  A move cut off is judged by the device's C line alone, the links not being read:
  where it names the new room the move is through, else both halves are sent again.
- Where the members of a room differ in the backup, the majority holds,
  on a tie the room master's; a boost is not restored.
  A state somebody changed since the plan was made is left alone
  (`skipped` `changed`), a holiday that has ended too (`skipped` `ended`).
  A device the restore moved in that shows what its old or new room showed at the plan
  was changed by the move, not by somebody.
- A step the Cube discards is `failed`.
  A failed names step ends the restore; after a failed move
  that device's later steps are skipped (`move_failed`), the others go on.
  A step the Cube accepted and the device does not show is `unconfirmed`;
  it ends nothing.

The restore never ends for the budget, nor where its starter may no longer send:
a restore that stops half way leaves a mixed Cube.
It ends as interrupted where the Cube was not reachable for two hours,
the server was away for more than a day, or the Cube is removed.
No automatic backup is taken while it goes;
once every step is accepted the file restored is what the next one compares with.

Refused with `409 restore_running` while a restore goes on this Cube,
`409 config_run_running` while a settings run does,
`409 restore_plan_changed` when the plan has changed since it was made
(the message has both hashes, plan again);
`400` without `plan` and for everything the plan request refuses with `400`;
`409`, `413` and `503` as for the plan.

`POST …/restore?retry=<id>`, with no body, sends the steps not done
of the restore that is over, and answers with the same `202` and `id`.
`404 restore_none` where the Cube's run is not that restore,
`400 config_nothing_to_send` where nothing is left.
A move whose C line does not name its new room has its links sent again,
and leaves the room the C line then names.
`400 restore_backup_other_cube` where another Cube answers by then.

A restore, at the plan too, and a settings run are refused with
`409 cube_other_serial` where the Cube greets with another serial than the one configured
(letters' case does not count).
While a run goes, nothing is sent to another Cube: it waits for its own (`waiting: cube`).

#### Moves and names

A move is sent as a leave, a join with the devices then in the new room,
and the room list.
Cut off, the C line is read first.
Where it names the new room, the links are through and the room list alone is written;
else both halves are sent again, three times at most.
A move never ends parted without saying so:
where its links are not through at the end, the step is `unknown`
and the restore fails with `restore_move_failed`, naming the device;
a Retry sends it again.
The names, the clock and the portal are written again
after every restart that cut them off;
a move or a device's step is given up where it was on its way at a second one,
while a step that only waits stays waiting.
A names step that does not end done ends the restore.
A clock step whose NTP configuration the Cube does not answer three times fails,
and the restore goes on.

#### The structure lock

Until a restore's last names or move step is done, the Cube's structure is locked:
renaming a room, `PUT …/devices/{rf}`, removing a device, deleting a room,
`POST …/pairing` and every repair that changes rooms or links answer
`409 config_locked`, naming the restore in `params.run` and who started it in `params.by`.
The LAN proxy answers a client's metadata writes, deletions, link commands
and pairing without sending them.
Setpoints, modes, boost, holiday, error resets, wakeups and the clock stay free.
After those steps only the settings are locked,
as during a settings run ("The settings lock").

### GET /api/v1/cubes/{sn}/restore

The Cube's restore, going or over (capability `read`), `{"state": "none"}` where
its run is none: a later settings run takes its place.
A restore of a Cube with a row in the store is read back after a restart.

```json
{"id": "f0eb2372c18a88c5", "state": "running", "waiting": "budget", "plan": "…", "by": "anna",
 "started": "…",
 "steps": [{"what": "…", "radio": true, "device": "0a010d", "room": 6, "state": "waiting", "why": "budget"}],
 "sent": 1, "radio_commands": 4, "before_backup_id": 41,
 "budget": {"duty_cycle_pct": 66, "free_memory_slots": 50, "updated_at": "…"}, "ceiling_pct": 70}
```

`state` is `running`, `done` or `failed`;
`waiting`, while nothing is sent, is `cube`, `budget`, `queue`, `reading`, `restart`,
`update`, `store`, `turn` or `stuck`.
A failed restore has `error` and `code`:
`restore_aborted`, `restore_interrupted` or the first failed step's.
A step's `state` is `waiting`, `sending`, `sent`, `confirmed`, `unconfirmed`,
`failed`, `skipped`, `unsent` or `unknown`, with `why` where it has a reason
(`changed`, `gone`, `ended`, `silent`, `move_failed`, `slots`, `restart`),
and `result` once it ran.
`why`, where the restore was aborted or interrupted, is `aborted`
or the reason of the interruption (`stopped`, `idle`, `away`),
also where `code` names a parted move instead.
Each step has its `kind` (`clock`, `portal`, `names`, `move`, `device`, `state`),
and a move that ended with its device perhaps linked in neither room `no_room: true`.
`counted_pct`, while `waiting` is `budget`, is what the restore counts the budget at:
`duty_cycle_pct`, or the greeting's figure with what was sent since, where that is more.
`before_backup_id` is the backup taken before the restore, left out once it is deleted:
restoring it (`?backup=<id>`, with a plan like any restore) is the only undo;
it removes no room the restore made.

### DELETE /api/v1/cubes/{sn}/restore

Aborts the restore (capability `restore`) and answers as the `GET`:
the step being sent finishes, a move with both its halves,
and the rest is not sent.
Where a move is left to finish and the Cube is not reachable, the restore stays `running`,
`waiting: cube`, for up to five minutes, over a server's restart too;
then it ends, naming the device.
The five minutes hold too where the radio budget keeps the move's commands in the queue.
`404 restore_none` where none is running or waiting.

### Repairs: GET and POST …/repair/…

The repairs of a Cube's rooms and devices, with the capability `repair`
(the owner's and the manager's; AP RadioHealth, D163-A).
Each has a route whose `GET` is its preview and whose `POST ?plan=<hash>` runs it.
The preview sends nothing:
it answers the lines a run would send, command by command,
and what they cost:

```json
{
  "action": "relink",
  "plan": "7f3c…",
  "steps": [
    {"what": "link 0a010a with its partners in room 1", "device": "0a010a", "room": 1,
     "lines": ["s:…", "s:…", "s:…", "s:…", "s:…"]}
  ],
  "radiograms": 14, "duty_cost_pct": 26.5, "slots": 20, "held_slots": 6,
  "resets": 0, "wakeups": 3, "metadata": false,
  "budget": {"duty_cycle_pct": 4, "free_memory_slots": 50, "updated_at": "…"},
  "notes": []
}
```

`steps` are the commands in the order they would be sent:
each with the device it addresses,
whether the queue resets error flags first (`reset`,
the `r:` not among `lines`): the device's,
the flagged members its room-flagged lines reach,
the flagged devices its direct lines address,
as the queue's prelude does for every command (RadioHealth.D204-A),
the room woken up before it (`z:1e,G,<room>`, not among `lines`),
and its `lines` as they go to the Cube;
a move's halves wake the device itself as well where a room's wakeup
misses it (`z:1e,D,<rf>`, not among `lines` either, `PUT …/devices/{rf}`);
a metadata write is a step of its own.
`radiograms` counts the `s:` lines,
`duty_cost_pct` is about what they and the wakeups cost of the hourly radio budget,
1.25 % a radiogram and 3 % a wakeup,
an estimate that errs high and is not measured,
`slots` the memory slots they take, one each,
a radiogram with the room flag one per member of the room
(docs/cube-protocol.md, 2026-11-15), and `held_slots` those that stay taken
until the members' next wakeup, about ten minutes: a room radiogram's but its
addressee's. `resets` counts the `r:` lines, those the queue sends before each
step included, by the device list as it is now, which cost no radio time;
`wakeups` the wakeups, a room's and a device's own;
`metadata` a metadata write, no radio.
`budget` is what the Cube last reported.
`untested` marks a repair not yet run on hardware.
`refused` says why a run would be refused now:
the duty cycle with the repair's cost would reach the queue's hold (95 %),
that cost counted as 1.25 % a radiogram alone, without the wakeups,
so that it is less than `duty_cost_pct` where there are wakeups,
or its held slots would leave fewer free than the queue waits for (5);
either would stop it halfway.
`details` names what the repair concerns, per repair (below).
A repair with nothing to send now has a preview without `plan` and `steps`,
and `nothing` says why, as the table names it;
its run is refused with `409` and that message.
`code` and `params` are those of `nothing` or of `refused`, whichever is set,
as the run's refusal has them (see "Error codes").
A listing into a room the Cube's list does not have says so with
`details` `{"code": "room_name_needed", "room": 7}`, and its run's `409`
carries the same `code` and `room`.

The run takes the preview's `plan`:
the repair is built again from the Cube as it is then,
and a different one is refused with `409` (both hashes in the message;
preview it again), as is one that `refused` names.
The plan is a hash over what the steps send,
and over `details.unconfirmed` where the preview has it,
so that a warning it did not show refuses the run too.
Its answer:

```json
{"ok": true, "action": "relink", "confirmation": "pending",
 "steps": [{"what": "link 0a010a with its partners in room 1", "lines": 5, "accepted": 5}],
 "budget": {…}}
```

A run is judged by what the Cube shows: each step's lines `accepted`;
where it sent radiograms,
the structure read-back of `DELETE …/devices/{rf}` (`"confirmation": "pending"`,
the log's **device change** line once the Cube's free slots are back at their
count before it,
or naming the slots still held and the members it left with an error flag or a
link error they did not have); for resets,
the device list read about two seconds after them:
`still_flagged` names the devices whose flag it still shows.
A step the Cube discarded or that failed stops the run there:
`502` (`409` when superseded) with `error` naming the step and the same `steps`,
so that a client sees how far it got; its `code` is `repair_stopped`,
the refusal that stopped it its `reason`.
Every stop says `cube_changed`: `true` where the Cube took a line of the run,
`false` where it confirmed none (a write that timed out may still have changed it).
A repair that concerns a predecessor (the replacement, "Device lives")
says `predecessor_left` too, the state the stop left it in on the Cube:
`unchanged`, `unlinked` (out of its room's links, still listed in its room),
`unpaired` (no longer paired, still in the room and device list),
`parked` (in room 0 under its parked name, still paired) or `removed`.
For `remove`, an earlier run's unlink leaves no trace in the Cube's lines,
so a retry after one that stopped there says `unchanged`.
A step the store refuses after every write to the Cube went through is `502`
where the Cube took a line of the run (`cube_changed` `true`),
the store's refusal its `reason`;
where it took none, the answer keeps the store's own status.
Room repairs and placements run under the Cube's structure lock,
as moves, removals and restores do.
A room is its members by their C lines, the Cube's own idea of it.
`400` for a bad device or room, a virtual wall thermostat
(repair its room) and the Cube itself; `404` for a hidden or unknown one;
`503` while the Cube is not connected.

| Repair | What a run sends | Its cost |
|---|---|---|
| `…/cubes/{sn}/repair/reset` | one `r:01,<rf>` per device of the Cube whose error flag (byte 5's 0x08, the communication error) is set, the hidden ones left out; nothing where none is | none: `r:` is the Cube's bookkeeping |
| `…/cubes/{sn}/rooms/{id}/repair/reset` | the same for the devices whose C line names the room | none |
| `…/cubes/{sn}/rooms/{id}/repair/master` | the metadata, with the room's wall thermostat as its master, else its first radiator thermostat, one the Cube holds no valid state for passed over while another is not (the room's order without its master, RoomMajority.D9, in place of DeviceUnPairingFix.D167), where the metadata's master is no thermostat whose C line names the room; in a room with no radiator or wall thermostat, by its C lines and by the room list alike, the hidden devices counted, none (000000) where the master is another, as a move that empties a room writes it. Nothing where the master is a thermostat of the room, or where the room has no thermostat by its C lines and its master is 000000 already or the room list still has a radiator or wall thermostat there (place it first) | none: metadata only |
| `…/cubes/{sn}/rooms/{id}/repair/relink` | for each member that takes part in links (thermostats and window contacts), a command of its own after a wakeup of the room: one 0x20 add link partner radiogram with the room flag naming it, to the room's addressee (the first of the room's order, RoomMajority.D9: the master where it is a thermostat of the room and not the member, else its wall thermostat, else its first radiator thermostat, one the Cube holds no valid state for passed over), one to each window contact among its partners, one to the member for each partner, then 0x22, its group; the first resets the room's other flagged members. Nothing is unlinked. Nothing to send where the room's list and its C lines disagree (place or list the devices first) or fewer than two members take part in links | a few radiograms per member: a room of a radiator, a wall thermostat and a window contact is 14, about 26.5 % |
| `…/cubes/{sn}/rooms/{id}/repair/unlink-relink` | "unlink all and re-link" (RadioHealth.D163-B), with `structure` as well as `repair`, its preview too: for each member that takes part in links, a command of its own after a wakeup of the room, the 0x21 remove link partner radiograms of a move's unlink half without its 0x23 (one with the room flag naming it to the room's addressee, one to each window contact among its partners, one to the member for each partner), the room's flagged members reset in the first; then the re-link of every member, as above, whose 0x22 sets each group again. **Not yet run on hardware**: its preview says so (`untested`, a note), and a run that stops halfway, at a discarded radiogram or a lost connection, leaves the room's devices without their partners until it is run again. Nothing to send as the re-link | about twice a re-link's: 25 radiograms, about 49 %, for the room above; a room of five members far more, which the duty-cycle refusal may stop before it starts |
| `…/cubes/{sn}/devices/{rf}/repair/config` | after a wakeup of the room, the days of the room's week programme that differ from the device's (0x10), then 0x11 with the room's temperatures (comfort, eco, maximum, minimum, window open), the device's own offset and window-open minutes kept; its C line read again. In a room of one or of three or more thermostats by their C lines, the room's are those the report of members that differ names (`programme`, `temperatures`; RoomMajority.D9, the copy's one rule), by the C lines of every thermostat of the room, the device's included, with the writes still on their way: each day and the temperatures what more than half of them share, else what the first of the room's order has, one the Cube holds no valid state for passed over. In a room of exactly two, where the Cube holds a valid state for the other one, they are that one's, with the writes still on their way (AP SetpointModes, D6-B), whatever the room's order, and the preview names it (`details.source`). The run holds the lock of the configuration writes and is built again under it. In a room of exactly two, preview and run are refused (`repair_config_pending`) while a configuration write to one of them is still on its way (its C line followed after a write, or its programme pending) and the two differ, by their C lines or with the writes on their way: C lines lag one to four minutes, and both directions could be run and swap them. A thermostat that has not shown its last change by the follow-up's last re-read counts as its C line shows it, what a repair sent to it included, unless a newer write to it is followed; a repair's follow-up waits until the C line shows everything sent, and a C line that shows it only later takes the thermostat off the unconfirmed. An older write of another value to the device, one not confirmed included, does not end when a repair or a copy sends its own in its place, but once the C line shows what was sent ("Writes confirmed by the devices"); where the device takes neither, it stays as it was. What was sent is held for ten minutes: a C line that shows it only later may leave the older write reported. Nothing to send where the room has no other thermostat the Cube holds a valid state for (`nothing` says how many it passed over), the device has the room's configuration already, or the Cube and its list have it in different rooms | one or two radiograms per day, one 0x11 |
| `…/cubes/{sn}/devices/{rf}/repair/place` | where the device's C line names another room than the metadata, or none: a move into the metadata's room (`PUT …/devices/{rf}` with `room_id`, without the copy), from none the placement's link half alone; its C line read again. The metadata stays. A thermostat's run holds the room's state from before it for the room checks, as an add does (RoomMajority.D15-A; "The room checks"). Nothing to send where the list does not list the device, has it in no room or where the Cube has it, or the room has a wall thermostat already | about 8 % for a move |
| `…/cubes/{sn}/devices/{rf}/repair/list` | the metadata, the device's entry moved to the room its C line names, or one made for a device the list does not have, named by `name` (a query parameter) or by default (below); a room the list does not have is made with `room_name` (a query parameter), its master the room's wall thermostat, else its first radiator thermostat, as the repair of a room's master names it, and asked for (above) where it is not given. The room the entry leaves, where the device was its master, and a room it enters whose master is 000000 get their masters by the owner's rule (2026-12-08), as a move writes them: a master still a radiator or wall thermostat of the room by the list stays, else the room's wall thermostat, else its first radiator thermostat, 000000 where none is left; the other rooms' masters stay, as a master the list has elsewhere may still be in its room by its C line. Nothing to send where the Cube has the device in no room, or its list where the Cube has it | none: metadata only |

`details` holds, per repair:
`devices`, those reset;
`room`, `master` and `new_master`;
for the configuration `room`, `others` (the room's other thermostats
the Cube holds a valid state for), `thermostats` (those the room's
configuration was decided over, the device among them
where the Cube holds a valid state for it),
`temperatures_by` and `program_by` (how many of those share what is re-sent,
for the programme the fewest of any day),
`temperatures` and `days` (what is re-sent) and `agreed_temperatures`;
in a room of two thermostats, the other with a valid state, `source`,
its radio address (`thermostats` then counts it alone);
`unconfirmed`, where a thermostat of the room has not shown its last
configuration write by the last re-read of its C line,
those thermostats' radio addresses, since their settings may be old;
for a placement `from` and `to`;
for a listing `from`, `to`, `listed` and `new_room`,
and for a device the list lacks `name`, the name its entry gets,
`room_name`, the room's, and `type`, the device's,
so that a client can offer a name of its own words.

**A listed device's name**
(RadioHealth.D185): a device the list lacks gets the name the query's `name`
gives, checked as every name is (1 to 32 bytes, else `400`),
else the default `<room name> <type> <n>`: the room's name,
the one it is listed into or the new room's `room_name`;
the device type in English (`radiator thermostat`, `radiator thermostat plus`,
`wall thermostat`, `window contact`, `eco button`);
`n` the lowest number from 1 that no device the list has in that room takes in a
name of that form, whatever its case,
such as `Bath radiator thermostat 2` beside `Bath radiator thermostat 1`.
Where the whole would pass 32 bytes, nobody being there to shorten it,
the room's name is dropped (RadioHealth.D201):
`<type> <n>`, `n` the lowest free in that form,
such as `radiator thermostat 1` for a room `Wohnzimmer Süd`.
A device the list has keeps its name, `name` or not.
The web UI offers the same default with the type in the page's language,
one past 32 bytes whole, which its user shortens before it is sent.
The log's **device change** names a re-link `relink`, "unlink all and re-link"
`unlink_relink`, a re-sent configuration `config` and a placement `move`;
one of a room has no device and names its `rooms`.

### Wakeups: POST …/rooms/{id}/wakeup and …/devices/{rf}/wakeup

A wakeup on demand of a room or of one device,
with the capability `repair` (AP ClockWakeup, D1-A):
a wakeup keeps the devices it reaches listening for about a minute,
so that what follows reaches them at once,
for a diagnosis or before commands to a device that answers late.

- `POST …/rooms/{id}/wakeup` sends `z:1e,G,<room>`,
  the room's id in two hex digits:
  it reaches the devices whose C line names the room.
- `POST …/devices/{rf}/wakeup` sends `z:1e,D,<rf>`:
  the device, named by its radio address or its serial, in a room or in none.
  A virtual wall thermostat is no device of the Cube (wake its room),
  nor is the Cube itself: both `400`.

The value is always `1e` (ClockWakeup.D3-A):
measured on hardware, the devices listen for about a minute whatever it is,
and a wakeup ends with the Cube's LAN connection (docs/cube-protocol.md).
A room's costs about 3 % of the duty cycle, a device's 2 to 3 %.
The line goes through the Cube's queue as every radio command does,
held while the duty cycle is used up or fewer than 5 memory slots are free
(the log's `hold`);
a second wakeup of the same room or device replaces one still waiting there,
which answers `409`.
There is no preview and no plan: one line of a known cost.
An unknown room answers `404` `room_unknown`,
an unknown device `404` `device_unknown`,
a Cube not yet connected `503` `cube_not_connected_yet`.

```json
{"ok": true, "accepted": true, "line": "z:1e,G,06",
 "budget": {"duty_cycle_pct": 4, "free_memory_slots": 50, "updated_at": "…"}}
```

`accepted` says whether the Cube answered the line with `A:`,
which says nothing of which devices heard it;
`budget` is the one the Cube last reported, an `A:` carrying none.
The audit row's action is `room.wakeup` or `device.wakeup`,
and the log shows a **change** line for each.

### GET /api/v1/cubes/{sn}/log?after=&before=&since=&limit=&kind=&source=&level=&device=&user=&command=&setpoints=&room=

A page of the Cube's events, oldest first,
the same objects the event stream sends (`kind`, `device`, `state`, `error`,
`changes`, `time`, …), for a log view that starts with history and continues
with the stream:

```json
[
  {"id": 4711, "kind": "connected", "time": "2026-11-06T20:00:00.120345+01:00"},
  {"id": 4712, "kind": "state", "device": "0abcde", "state": {"rf_address": "0abcde", "name": "Radiator 1", …}, "time": "…"}
]
```

The server keeps the log in its store, `massimo.db`,
so it survives a restart and an update,
for the days `log.keep_days` says (`GET`/`PUT /api/v1/settings`, 30 by default,
0 for ever); an event is in it within a second of the stream sending it,
and a read writes what is pending first.
Each event carries `id`, its place in the log, which the stream's events do not.
The prune keeps the log's newest event, whatever its age,
until the first prune after a newer one is written,
so that no `id` is given out again after a prune.
Without parameters the answer is the newest 200 events; `limit` takes 1 to 1000,
`before` an event's `id` for the page before it (`?before=4711`),
or an RFC 3339 time for the events before that time;
`after` an event's `id` for the page after it (`?after=4711`),
the first `limit` events after that one, oldest first,
and `0` for the log's start;
`since` an RFC 3339 time for the events at or after it (`?since=2026-11-06T20:00:00Z`,
not after a `before` time),
so that a view of the last hour or of today is one request,
with `before` as the cursor within it; `since` is the start of a range,
not a cursor: its page is the newest `limit` events since the time,
a client that asks again since the newest time it has gets that millisecond's
events again,
and an event stamped before that time but kept after the client's last read in
no page at all; `kind` keeps one kind (`state`, `config`, `connected`,
…) and `device` one device, by its serial number or its radio address,
also one the Cube no longer has.
`source` keeps one source: `device` (a device's), `cube` (the Cube's own:
its connection, configuration, rooms, pairing, a Cube found on the LAN),
`system` (the server's own jobs), `config` (a change of the configuration),
`queue` (a command's steps on the radio, its holds), `server` (the
sign-ins) or `proxy` (the LAN proxy's clients).
`level` keeps that level and above, `debug`, `info`, `warn` or `error`;
`info` by default, so that a client asks for `level=debug` to see the
debug lines (the Cube's `hello`).
`user` keeps the events a user started, by the login name,
started with its rights or by it,
a removed user's too, under the name its removal gave it;
a name the server does not know answers an empty page.
The `state` rows of the RTs and WTs whose setpoint that user changed
are among them (`set_by`, below).
`command` keeps the events of one command,
by its id (`GET /api/v1/commands/{id}`): its attempt, a discard and a retry,
its outcome, unless that is a proxy client's failure counted with others
("GET /api/v1/cubes/{sn}/events").
An event of a command names it in `command`,
until `commands.keep_days` prunes the command.
`setpoints=all` keeps the setpoint changes alone,
the events with `set_by` (below);
`setpoints=no_program` those of them that are not the week programme's,
`program` and `linked` left out.
`room` keeps one room's events, by the room's uid
(`GET /api/v1/cubes/{sn}/rooms`):
a device's events are of the room it was in when the event was kept.
A deleted room's uid stays valid and finds its own events,
not those of a later room with its number.
A uid the server does not know, and on a Cube's log that of another Cube's room,
answers an empty page.
Both go with every other parameter;
`limit` counts the events that pass, so a page is short only where the log has no more,
and `before` and `after` take the `id`s of the page as before.
`room` without `setpoints` reads the Cube's log until the page is full:
for a room with few events, or a deleted one, that is the whole log;
combine it with `setpoints`, which reads the setpoint changes alone,
or expect that walk.
Events kept in memory (below) know a room's uid as the server held it then;
one without it is on no room's page.
The lines of a heating unit (`unit_…`) are on the pages of whoever sees the unit
("The log's lines of a unit", under "Units"), with or without `audit`.
The events only a user with `audit` sees,
sign-ins, lockouts and a failed sign-in's settle,
are on such a user's pages alone;
the log's alerts show a failed sign-in also to who may settle it
(`GET /api/v1/log/alerts`).
The page holds the server's own events too, kept once with no Cube,
in every Cube's log.
Each event says its `source` and its `level`, and `by` names who started it,
as the user is named now (`{"name": "anna", "display_name": "Anna"}`),
with `effective_user` and `real_user` as the audit names them (GET /api/v1/audit,
"Who did it"): absent for the Cube,
the server's own jobs and a server without users;
the bootstrap token is a key of the first owner, whom it names,
as the audit does.
An event with `user_lost: true` was started by a user
whom a restore removed before the line was written:
it has none of the three,
and is not the server's own act.
A scoped reader is not told of it.
A `state` event of an RT or WT whose mode, setpoint or holiday end changed
says who or what changed it, in `set_by`, on the stream too.
Three values are a request's:
`user`, a request of the API's, with `by`, `effective_user` and `real_user`
naming its user where the server has users;
`proxy`, a setpoint of a client of the LAN proxy, with its address in
`summary.remote`;
or `server`, the room check's own write.
`summary.via` says where the change came by another way than a setpoint:
`restore`, `placement` (a room's state given to a device put into it),
`link` (a device took its partner's state), or `programme` or `preset`
(a write of the week programme or the preset temperatures moved the setpoint:
claimed only where the setpoint stood at the old temperature when the write
was sent).
Its `command` is that request's; a row of the server's own write has none.
What a settings run sends counts as the request's that started it,
however much later it is sent;
after a restore of the server's store without a restart it is `user` alone.
The server decides it from what it sent in the last five minutes,
when it sees the change, and only for a value that was asked, once:
a value the device has shown is spent for every request that asked it,
and a mode reported after its setpoint takes the setpoint's source.
`auto` without a temperature asks the week programme's temperature at the
time it is sent: a setpoint of a later switch point is not the request's.
Where several asked the same, a setpoint comes before a link, a link before
a write of the programme or the presets, and else the newest.
A request never sent to the Cube claims nothing.
The other values are what nobody sent.
Such an event names no user, no address and no `command`.
The server takes the first that fits:

| `set_by` | The change | How sure |
|----------|------------|----------|
| `unseen` | the first state after the server could not watch the device differs from the last one known: after its start, a disconnect, a restart of the Cube that a user asked for, a time without a state, or while the device was hidden | that it changed: sure; how and when: not known |
| `end` | a boost or a holiday ran out; in auto, to the week programme's temperature now | good; a boost switched off early at the device without turning the wheel, back to the mode it began in, reads so too |
| `window` | a window contact of the room opened or closed within 5 minutes before: to the window-open temperature, or back from it, to the setpoint from before or, in auto, to the week programme's; the configuration and the Cube's room and device list name the same room for the RT or WT and for the contact | good with a contact; a turn up by hand from the window-open temperature just after a window closed looks the same |
| `program` | in auto, or in a boost that began in auto, the device's own week programme switched to the new temperature within 5 minutes, by the Cube's clock and the device's offset from it; in auto, midnight within those 5 minutes counts as such a switch to the temperature the programme holds there, whether it changes there or not, since a temporary temperature ends at it; each switch point once, a midnight once from midnight on, by the device's clock | good; a turn at the device to that temperature at that time looks the same |
| `linked` | the setpoint changed, not the mode, to what another RT or WT of the room holds, one the server watches, both in auto; each one's configuration and the Cube's room and device list name the same room. Either that one came to it by its own week programme, or by following another's, whose switch is at most 5 minutes ago, and this one was not turned away since (it follows); or this device's own programme switched it away from that setpoint at most 5 minutes ago, and the other held it all the time, as its own programme says (it is set back) | good; a turn by hand to exactly the setpoint of a device with another programme within those 5 minutes looks the same |
| `device` | none of the above, while the server watched | by elimination: the wheel or a button of this device or a linked one, or a cause the rules do not know |

A boost that began while a mode sent was not shown yet (`mode_before_boost`)
began in that mode or in the one the device showed,
since nothing tells whether it took the write:
for `end`, `program` and `linked`, either of the two counts.
Three window cases read `device`
where the week programme explains them no better:
an RT that finds an open window by itself,
without a contact, cannot be told;
after a move of the RT, the WT or the contact to another room,
the window's changes read so until the Cube's configuration names that room too;
and where a device's lower setpoint arrives before its contact's report,
the opening reads `device` and only the closing reads `window`.
Within 5 minutes of a switch point, or in auto of midnight,
`program` takes what goes to the temperature the programme holds there:
the return of an RT from an open window it found by itself,
and a hand's turn to that temperature while a contact is open.
Where the devices of a room hold different week programmes,
one takes the setpoint that another's switch point set, or is set back to it:
that mostly reads `linked`, and `summary.partner` is the radio address of the
other device, the wall thermostat's where more than one fits.
It reads `device` after an edit of the programme,
within 5 minutes after a start of the server,
after a move to another room until the Cube's configuration names that room too,
and where a device that only followed is set back,
or is set back after a loss of the connection.
Around midnight a change that would read `linked` or `device` here
reads `program`, with no partner,
where it goes to the temperature the device's own programme holds there,
such as after another device's switch at 23:55 or at 00:00.
A turn by hand shows at both devices, and each of their rows reads `device`,
but for the turn that looks the same.
The mode of a change can arrive after its setpoint:
a request's mode event has the request's `set_by`,
an `unseen` change's, within 6 minutes and unless it is a boost, `unseen`
(a Cube that restarted shows a wall thermostat in manual as auto for up to 5 minutes),
and any other is judged by itself.
A state that comes back as it was is no setpoint change and has no `set_by`,
and `changes` of the event that follows a time without a state
go from the last known mode, setpoint and holiday end.
`set_by` is absent on the first state of a device the server knows nothing of,
and on events from before the server recorded it.
The times of these rules were checked on real devices (December 2026);
a window, an eco switch and a preset's edit were not.

A scoped reader is told `set_by` by its own rule ("A scoped user", above),
with the value `other`,
and `summary.partner` of a `linked` change only where that radio address is,
as the server knows it now, a device of the line's own room on the line's
own Cube; else the line is `linked` without a partner.
A `linked` or a `window` row of a move, read by the room the device left,
is `other`, without a partner:
the other device or the window is of the room the device went to.
Its log has no `config_run` or `config_run_room` line,
nor a `restore_step` or `restore_done` line of a Cube's restore.
A client pages back with `before` set to the `id` of the oldest event it has,
until a page is empty: the events of a burst share a millisecond,
so a time does not page them without gaps or repeats.
A client follows the log with `after` set to the `id` of the newest event it has,
on a server with the feature `log_after` (`GET /healthz`;
an older server ignores `after` and answers the newest page):
each event comes once, in the order the log kept them,
also where a burst brings more than a page;
a full page means more may follow,
and an empty one leaves the cursor where it was.
`after` goes with every other parameter, `before` and `since` included,
as further bounds: `?after=4711&before=4800` is the events between the two.
A cursor beyond the log's newest event, one the log never gave out,
answers `409` with an error saying to reload the log;
the client then reads it again without `after`.
That is a store restored from an older copy;
a server without a store that restarted with its clock set back,
which answers `409` to a cursor from before the restart until the client reloads;
and the cursor of a Cube's events kept in memory once the Cube has its row (below).
The prune makes none, since it keeps the log's newest event.
A cursor older than what the log keeps,
by `log.keep_days` or the 500 kept in memory,
gets no sign: the page starts at the oldest event kept.
The stored copy of a `state` event leaves out `state.received`,
the per-value times the tiles' ages read (`GET …/devices/{rf}` has them);
the event's own `time` is the log's.
A Cube served for this run only, without a row in the store (`server run -addr`,
or `-sn` before discovery noted it), keeps its last 500 events in memory,
as before the store.
Each of them has an `id` too, from a counter of the server's
that starts at the server's start in microseconds,
and never below 2^50, from which a box whose clock is not set yet counts,
far above the store's ids,
so that the ids grow across a restart and `after` reads the new run from its start;
`before`, `after` and `since` work there as in the store.
Such a Cube that gains its row while it runs, as discovery notes it,
answers from the store from then on,
and the events it kept in memory leave the log.
A device hidden later keeps its events in the log until `log.keep_days` removes them.
A page before a time first looks up the newest event before it,
which reads the Cube's times up to there: an `id` is the quicker cursor.
A page since a time looks up the oldest event at or after it the same way.
`400` for a bad `after`, `before`, `limit`, `source`,
`level`, `device`, `command` or `setpoints`;
`409` for an `after` beyond the newest event:

```json
{"error": "after 4711 is beyond the log's newest line: reload the log"}
```

### GET /api/v1/log?after=&before=&since=&limit=&kind=&source=&level=&device=&user=&command=&setpoints=&room=

Every Cube's log at once, for a server with more than one Cube:
the same parameters and the same events as a Cube's log,
each Cube's event with the Cube's serial number in `cube_serial`,
and the server's own once, without it (`read`, as a Cube's log):

```json
[
  {"id": 4711, "kind": "connected", "cube_serial": "KEQ0000100", "time": "…"},
  {"id": 4712, "kind": "update", "source": "system", "time": "…"},
  {"id": 4713, "kind": "state", "cube_serial": "KEQ0000200", "device": "0abcde", "serial": "MEQ0000101", …}
]
```

Pages go back by `id` across the Cubes, and forward with `after`,
as in a Cube's log, `409` included.
A serial number as `device` names one device;
a radio address names the device of that address on every Cube,
since each Cube gives out its own.
A Cube without a row in the store yet adds nothing.
Without a store, each Cube's last 500 events, merged by `id`,
which every Cube's events take from the server's one counter,
in the order the server kept them;
the server's own events are kept by each Cube with an `id` of its own,
and come once, with the first Cube's.
A Cube's own log does not carry `cube_serial`.
A scoped principal gets the rows of its rooms inside its stays' windows and its
own account's lines ("The filtered routes", under "A scoped user").
For a scoped principal `setpoints` and `room` hold inside its stays' windows,
and a room outside them answers as one no Cube has.

### GET /api/v1/log/alerts?after=&before=&limit=&seen=&lines=

The log's warnings and errors that nothing has settled yet,
of every Cube and the server's own (`read`), newest first,
and the worst of them, for the web UI's log button
(for a scoped principal the failed sign-ins on its own name and the alerts of
its rooms inside its stays' windows,
"The filtered routes", under "A scoped user").
Whether one is open is kept with its line,
so that it stays in the list however much is logged after it:

```json
{
  "level": "error",
  "alerts": [
    {"id": 4720, "kind": "state", "level": "warn", "cube_serial": "KEQ0000100", "device": "0a0101", "serial": "MEQ0000101", "flag": "error",
     "failed_radiogram": {"code": 3, "name": "TimeInformation"}, "time": "…"},
    {"id": 4717, "kind": "proxy_discarded", "level": "warn", "cube_serial": "KEQ0000100", "settle": true, "time": "…"},
    {"id": 4715, "kind": "restart", "level": "error", "time": "…"}
  ]
}
```

A warning or an error is settled by a later event that says it is over,
of the same Cube, or of the server for the server's own:

| Kind | Settled by |
|------|------------|
| `disconnected`, also one the link held | the next `connected` |
| `command` retried, failed or dropped | the same command key acknowledged for the same device, for a command with no device also of the same room (below), or a person's settle; a LAN proxy client's (`asked` `proxy`) also by the next one of these clients for the same device and key (with no device, of the same room too), written or counting more, but not by the line that counts more of it (`like`), so that the newest and its count are the alert; the line for further devices and rooms (`rest`) by the next such line or a person's settle alone |
| `hold` | its end: the duty cycle's reset, or the wait for free slots |
| `backup`, `restore_done`, `update_result`, `log_rotated` failed | the next one of its kind below warn |
| `settings_read` with a value the next start would refuse, a file that does not parse or is there but cannot be read, or a note on the file | the next `settings_read`, also one at `warn`, whose line holds all that its read found, so that the newest is the alert; or `server_started` (a start's own notes follow it, as a `settings_read` of their own) |
| `proxy_refused` | the Cube's `connected`, or `proxy_connected` |
| `proxy_warning`, a pairing not stopped or not started | `pairing_ended`; `pairing_started` or `proxy_pairing` |
| `disagree`, a room's thermostats differing or its state not sent again | a `disagree` of the same `room` whose `outcome` is `agree` |
| `drift`, a thermostat off its week programme | a `drift` of the same device whose `outcome` is `follows` or `left_auto` |
| `login_failed`, a failed sign-in | a person's settle alone, of who may settle it (below); it leaves the log after `log.keep_days` all the same |
| `second_factor_reset`, a user's second factor reset (by a reset, the command line's `totp off`, or Key only where it takes a factor) | a person's settle, of a holder of `audit` alone (below); the user's setting a factor up settles nothing |
| `locked_out` | its end |
| `config_run`, a settings run that ended with a room failed, partial or unknown | its own time: it has ended as it is written, and is never among the alerts |
| `maintenance`, the maintenance mode switched on from the page or in a phone's app, or on at a start | the mode going off, or the next start's line |
| `restart`, `reboot`, `update` not started | `server_started`; for `update`, also an `update` started |
| `error_watch` `back` or `lasting` | the same device's `error_watch` `clear` of the same `flag` |
| `unit_unanswered`, a command to a heating unit without a confirmation | a `unit_acknowledged` or `unit_late` of the same `unit` and `item`, or a person's settle |
| `unconfirmed`, a write not confirmed, a room setpoint's re-send not confirmed or failed | an `unconfirmed` of the same `target` whose `outcome` is `resend_confirmed`, for a room's setpoint, or a person's settle |
| `battery`, a device's battery level `low` | a `battery` of the same device whose `level` is `ok`: new batteries marked, or the server's rules (see the devices' `battery`) |
| `cube_clock`, the Cube's clock more than 5 minutes off the server's at a greeting | the next `cube_clock`, at `info` with `state` `ok` once a greeting has the clock within 5 minutes |
| `clock`, a device's clock off by `clock_warn` or `clock_error` | the same device's next `clock`: at `info` with `level` `ok`, or at the other level, which is the alert then |
| `wall_reset`, a wall thermostat back on another mode | a `disagree` of the same `room` whose `outcome` is `agree`, which the room checks write only after a `disagree` warning, or a person's settle: a room put right within 10 minutes, or a line without a `room`, by the settle alone |
| `proxy_apartments`, a Cube proxy listening while an apartment has a user | the server's own `settled` line once either ends, or a holder of `settings` by hand (below, "The shared-LAN alert") |
| `mail`, account mail failing, refused or paused | the next `mail` whose `state` is `ok`, once a mail goes out again, or a person's settle |
| `device_returned`, a replaced device back with a new life | a `metadata` line that puts the same device into a room other than its `room` (`device_moved`, `device_added`) or takes it out of the list (`device_left`), a `device_forgotten` of the same device, or a person's settle ("Device lives") |

A command with no `device` is of the same room as another
where both lines name the same `room` in their `summary`,
except where the two are logged with different rooms,
as a new room is that took a deleted one's number.
Where one of them names none, as a user's command does
or a line from before the summary held it,
the room the two lines are logged with decides,
and a line logged with no room is of no named one.

Any other, such as `proxy_discarded`, `proxy_delete_refused`,
`proxy_reset_refused`, `proxy_command_refused`, `open_setup`
and `structure`, is settled by a person's settle, for everyone:
its alert carries `"settle": true`,
and `POST /api/v1/log/alerts/{id}/settle` (below) writes the `settled` line
that settles it.
So are a `command`, a `unit_unanswered`, an `unconfirmed`, a `wall_reset`
and a `device_returned`,
beside their counterpart, whichever comes first,
since a command may never be sent again,
a write other than a room's setpoint is not sent again,
a re-send may never come,
and a room put right within 10 minutes, or a line without a `room`,
has no agreement that settles it.

**The shared-LAN alert** (AP Apartments v1.4, Block 8): the proxy has no sign-in,
so a client on the LAN reads and sets every room through it, apartments' rooms too.
While a proxy listens and an apartment has a user the log has a line
`proxy_apartments` at warn,
`{"occasion": "start", "listeners": 1, "apartments": 1}`,
no room, Cube or apartment named.
`occasion` is `start` (found at the server's start),
`stay` (a stay made the first user of an apartment),
`switch` (a listener started), `restore` (found after a restore) or `clock`
(found by the regular check).
"A proxy listens" is any listener of a served Cube, bound or retrying,
those fixed by `-proxy` included;
no line is raised while the maintenance mode holds every listener closed,
and one already told stays as it is;
"an apartment has a user" is a live stay of a live user in a live apartment
that is not past, current or coming.
It is raised once, when the condition begins:
at the start, unless the box's record (`server.proxy_apartments_told`, docs/store.md)
says it was told already, when a stay makes the first user of any apartment
(also a change of an apartment's zone or of `server.time_zone`,
which moves the stays' dates),
and when a switch starts a listener, a Cube is added with one,
or a Cube's proxy address changes.
It is read again once a minute, since a stay's end passes with no write;
a line the log lost (a crash before the log wrote it, or a restore;
the prune spares an open one)
is raised again at the next read.
When either part ends, the last stay ended or past, the user or
the apartment removed, every listener stopped, the server settles the alert
with a `settled` line of its own (no user) that names it, and clears the record;
also an open line that no record speaks of, at the next read
(a restore brought it back).
A holder of `settings` may settle it by hand too
(`POST /api/v1/log/alerts/{id}/settle`; anyone else is `403 alert_settle_forbidden`,
and the alert's `settle` is left out for them);
it then stays quiet while the condition holds, across a restart too,
and a new line comes once the condition has ended and formed again.

An open alert that a person settles stays in the log past `log.keep_days`,
until somebody settles it, except
`login_failed`, `proxy_discarded`, `proxy_delete_refused`,
`proxy_reset_refused`, `proxy_command_refused`, `command`, `unconfirmed`
and `unit_unanswered`:
whoever reaches the server or its proxy can cause any number of them,
so that they leave the log by their age, settled or not.
Within that time a failed sign-in stays open until someone who may settles it:
a later sign-in of the same name does not,
since whoever signs in need not be who failed.
Who may settle it goes by the name in the line's `user`:
a holder of `users` any name's, one that is no user's among them;
a holder of `guests` one on the name of a guest it reaches ("Users", above);
and the user of that name, signed in and not through an integration,
one since the account was made.
It is an alert for a holder of `audit`, and, also without `audit`,
for whoever may settle it through `users` or `guests`;
it carries `"settle": true` for a caller who may settle it.
The ones on an unscoped user's own name, where none of these shows them,
are not among the user's alerts but in `GET /api/v1/me` (`failed_sign_ins`);
a scoped user's are its alerts ("The filtered routes", above).
A reset of a user's second factor (`second_factor_reset`) is the audit's line,
and a holder of `audit` alone has it among the alerts and settles it (AP
SecondFactor v1.20, Block 32, Dropdowns.D59-A): not `users` or `guests`
without `audit`, not the user of that name, and not the user's setting a
factor up.
Nor does the user the line names, whoever the caller is.
A reset that a user made (the line's own user) an owner alone settles,
their own among them, while `auth.reset_settle_by_other` is on,
as it is by default:
a holder of `audit` who is no owner settles none,
since whoever made a reset could else have it made or settled
by a user they made or know the password of.
If the only owner left is the user the finding names,
nobody settles it while the setting is on:
turn the setting off or make a second owner.
A reset on the server's command line (`via: "cli"`, no user) any holder of
`audit` settles, but the user it names.
With the setting off, whoever made the reset settles it too,
and any other holder of `audit`, with `audit` all the same.
Key only writes the same line and goes by the same rule.
A call through an integration, its key or a key of one of its users,
settles no such finding, whoever made the reset and whether
`auth.reset_settle_by_other` is on or off:
whoever made it could else settle it
with the key of an integration they approved.
A refused settle is `403 alert_settle_forbidden`.
It is listed to its user in `factor_resets` (`GET /api/v1/me`), where
dismissing it settles nothing.
A Cube removed (`DELETE /api/v1/cubes/{sn}`) takes its row,
and its alerts go with it, its disconnect among them.
The alerts the signed-in user marked seen are left out:
the preference `log.seen` (see "Preferences"),
which the web UI writes and opening the log does not;
a browser without a user keeps its marks itself and asks with `after`.
`seen=true` lists the marked ones too,
each alert with `"seen": true` or `false`,
so that a client counts both the unseen and the open alerts;
without it no alert has `seen`.
`lines=true` gives each alert its `line`,
its event exactly as `GET /api/v1/log` lists it,
so that a client draws the open alerts of every Cube from one answer,
however old their lines are.
`level` is the worst of all the caller's open alerts, `error`, `warn` or `""`,
listed in this answer or not, marked seen or not.
It is never `""` while an alert the caller may see is open:
a request looks through the newest 10,000 open lines of a kind at most
for one the caller may see that has not ended,
and where it found none and older ones follow, `level` is `warn`,
though none of them may be the caller's.
That takes more than 10,000 open failed sign-ins,
of a caller with `guests` and without `audit` or `users`,
or as many holds, lockouts or settings runs that have ended.

A scoped principal (AP Apartments v1.5, Block 12) has in `alerts`, `level`,
`more` and `next_before` its own alone:
the failed sign-ins on its name and, holding `guests`,
on those of the users it made, and the alerts of its rooms inside its stays'
windows with their devices' flags.
The failed sign-ins of all names cannot be told apart in the store,
so that each request reads the newest 1000 open ones before `before`;
older ones of the principal's are left out, without a word of them.
`level` of its rooms is read as above, over the lines of its windows alone.

The answer is a page:
the newest alerts, `limit` of the log's at most (1 to 1000, 1000 without it).
Where older ones follow, it has `"more": true`
and `next_before`, which the next request gives as `before`;
both are absent at the end.
The cursor is `next_before` alone, never an alert's `id`,
and a page may hold fewer than `limit`, or none, and still have `more`.
`after` and the marks apply before the page is cut.
A device's flag, set now, is no line of the list:
it comes with the page without `before`, beside its `limit`.

`"pending": true` says that the server is working the alerts out,
in the background after an update that brought the stored state,
and after a restore of the history:
`alerts` is empty then and `level` is `""`, and neither says that none is open.
A client keeps what it showed and asks again.
On a log of a million lines it takes minutes.

A device's battery is an alert by its level, not by the Cube's flag,
which flickers under the valve motor's load:
its `battery` event at warn once the level is `low` (the table above);
a `weak` level's event is at info, and no alert.
A device's communication error and link error are in the log at info,
in its state's changes:
each is an alert at warn while the device has it,
at the state line that set it (`flag`),
the `error` flag's with a `failed_radiogram`:
of the radiograms that failed while the flag stayed set,
those of the device's state lines from the one that set it on
and the one its state gives now,
the most severe, and of two as severe the oldest.
The severity is the original software's category of the radiogram's type
(docs/cube-protocol.md, "FrameType"), highest first:
Assignment and Remove (0x20 to 0x23, 0xF0), which change the system's structure;
Configuration (0x10 to 0x12, 0x82);
Control (0x40, 0x41, 0x43, 0x44, 0x80);
then the rest (the time push 0x03, the wakeup 0xF1, a code the list lacks).
So a flag set by the Cube's time push (0x03) at 10:00
and still set when a setpoint (0x40) fails at 14:00 names the setpoint's,
and a removal's link (0x21) failing after that names the link's.
`after` leaves out the alerts up to that id.
The audit's lines (`login_failed`,
`locked_out`) are there for a holder of `audit` only,
but for the failed sign-ins and the resets of a second factor
that a holder of `users` or `guests` may settle (above).
A Cube without a row in the store yet adds nothing;
without a store, there are none.
`400` for a bad `after`, `before`, `limit`, `seen` or `lines`;
`seen` and `lines` take `true` or `false`, `1` or `0`, or no value for `true`.

### POST /api/v1/log/alerts/{id}/settle

Settles the open alert of that line, for everyone (`read`),
where nothing else would or its counterpart may never come:
its kind is one that no later event and no end settles,
or a `command`, a `unit_unanswered`, an `unconfirmed`, a `wall_reset`
or a `device_returned`
(the table above;
`"settle": true` in `GET /api/v1/log/alerts`).
No body; it answers `{"ok": true}`.
The server writes a `settled` line at `info`, source `system`,
into the log the alert is in, the Cube's or the server's,
naming who settled it in `by`,
and in its `summary` the alert's `line` (its id) and `kind`:

```json
{"id": 4730, "kind": "settled", "source": "system", "level": "info", "cube_serial": "KEQ0000100",
 "summary": {"line": 4717, "kind": "proxy_discarded"}, "by": {"name": "anna", "display_name": "Anna"}, "time": "…"}
```

That line settles the alert in every user's alerts,
the marks of none changed.
A heating unit's alert is settled by a line of kind `unit_settled` instead,
with the `unit` and `item` in its `summary`,
which is read by who sees the unit, as the alert is.
A failed sign-in is settled by who may (above),
a user's own also where it is not among their alerts;
its `settled` line is the audit's, as its own line is,
and settles it for every reader, with `audit` or without.
A scoped principal settles its own failed sign-ins and, holding `guests`,
those of the users it made, alone.
The other alerts of its rooms (the warnings and errors of its stays' windows
and the flags of those rooms' devices) are listed to it without `settle`:
they are the house's to settle (AP Apartments v1.5, Block 12, D66-A).
`404` (`alert_unknown`) for an id that is no open alert of the caller's
and no open failed sign-in on their own name:
no line of that id, an alert settled already,
or an audit's line that the caller does not see;
`403` (`alert_settle_forbidden`) for a failed sign-in
among the caller's alerts that the caller may not settle,
or the time zone's warning or the shared-LAN alert for a caller without `settings`,
or, for a scoped principal, an alert of its rooms listed to it
that a person settles (the house's to settle);
`409` (`alert_settled_otherwise`) for an alert
whose kind only something else settles (the table above),
a disconnect by the next connect, a device's flag by its clearing:
it stays open until that happens;
`503` (`alerts_pending`) with `Retry-After`
while the server works the alerts out (`pending`, above);
`400` for an id that is not a number.
Sends nothing to a Cube; it is a command (see "Commands and Idempotency-Key"),
audited as `log.settle` with the target `line:<id>`.

### GET /api/v1/cubes/{sn}/events

A `text/event-stream`.
On connect, one `state` event per device with its current data,
the devices of the view `devices=` (see "The virtual wall thermostat"),
whose events alone the stream then carries;
afterwards an event whenever the Cube reports a change:

```
event: state
data: {"kind":"state","device":"0a0102","state":{…},"time":"2026-11-04T15:30:12+01:00"}

event: disconnected
data: {"kind":"disconnected","error":"read tcp …: i/o timeout","time":"…"}
```

A heating unit's lines of the log come on this stream too,
to who sees the unit ("The log's lines of a unit", under "Units").
Kinds: `connected`,
`disconnected` (once per loss: a connection that had its greeting ends,
or the first attempt fails after the start or after a reconnect;
the server retries by itself, without an event for each attempt,
and sends `connected` when the Cube is back),
`hello` (new budget or clock from the Cube),
`metadata` (rooms or names changed), `config` (a device configuration arrived),
`state`, `battery` (a device's battery level changed, see the devices above;
with `cause` `replaced` in its `summary` and who in `by` where someone marked
new batteries),
`wall_reset` (a wall thermostat came back after five minutes or more without a
state on another mode than it had, as after new batteries, at warn: its
`summary` has the `mode` and the `was_mode`, the setpoints, `silent_min`
and the thermostat's `room`, whose agreement settles it, see the alerts above),
`error_reset` (the server reset a device's communication error,
its `error` flag, with one `r:`, which costs no radio time,
because the device reported while flagged:
at most once a day per device,
never while a command to the device or its room waits or runs in the queue,
at info;
its `summary` has `automatic`: `true` and the `room` of the device's C line),
`error_watch` (a device's flags watched, its `summary`'s `what` saying which:
`back`, at warn, once a day per device, where its communication error is back
within a day of its automatic `error_reset`,
in an entry the Cube sent after it answered the reset,
at the device's report or set again after it was clear,
with `reset`, the reset's time, and `minutes` since;
`next_report` where it was the device's first report after it;
`false` where the server cannot tell, as for a reset sent before a restart;
`failed_radiogram`;
and `held`: `true`, the server resets the device by itself no more
until its flag has stayed clear for a day;
`lasting`, at error, once in each run of the flag,
where the communication error or the link error, its `flag`,
has been set for 24 hours without a break,
also for a device that sends no state (`silent`),
the start of the run read from the device's state lines after a restart,
with `since` and `hours`,
for the communication error also `failed_radiogram` and `held`;
`clear`, at info, where such a flag clears after a warning or an error of it,
or the communication error of a held device does
(`since` and `hours` where its start is known, `held`);
a warning or an error of it is an alert until its clear,
see GET /api/v1/log/alerts),
`pairing_started`, `paired` (with `paired`, the device that joined),
`pairing_ended` (see Pairing),
`device_forgotten` (a device deleted from the Cube, through the API or a client
of the proxy, left the server's copy;
its `state` is the device as the server knew it,
with its type, serial, name and room),
`device_revived` (a re-paired device continues its last ended life,
see "Device lives": `uuid`, `life`, `provisional`),
`device_replaces` (a device replaces another, see "Device lives":
`uuid`, `replaces`, `replaces_serial`, `predecessor`),
`device_returned` (a replaced device back with a new life, at `warn`,
see "Device lives": `uuid`, `replaced`, `successor`, `replaced_as`, `room`, `room_uid`),
`cube_found` (with `cube`,
a Cube that is not configured, see POST /cubes/discover),
`restore_step` and `restore_done` (with `restore`, the progress of a restore,
see POST /restore),
`config_run` (a settings run's state: `id`, `state`, `why`, `rooms`, `sent`,
`failed`, `skipped`, `unsent`, `unknown`, `duty_pct`, `free_slots`,
`ceiling_pct`;
`state` also `paused` at the server's stop and `resumed` after its start;
at `debug` where it begins or ends to wait for its `turn`;
of a restore's run `kind` and `steps` in place of `rooms`;
`warn` where a run ends with a room failed, partial or unknown,
which raises no alert) and `config_run_room`
(a room of it: `id`, `room`, `state`, `why`, `duty_pct`, `free_slots`),
`notification` (with `notification`, what the stream's user is told, on that
user's streams alone, while she holds `notifications`;
on every Cube's stream, whichever Cube it is about:
its `cube` says which, which need not be the stream's,
and is absent for one of no Cube; see Notifications).
The server's own lines, source `system`, each with its `summary` and,
where a request asked for it, `by`: `server_started` (`version`,
and `before` when it changed), `server_stopping` (`why`: `restart`, `reboot`,
`update` or `stop`), `settings_read` (the settings file read again: `why`,
the names of the variables `changed` and of those waiting `at_next_start`,
never their values;
at `warn` with its `error` where the next start would refuse a setting of the file,
such as a log level that does not parse or a `MASSIMO_TLS_HTTP` beside a
`MASSIMO_TLS` that is not `acme`, or the file itself,
one that does not parse or is there but cannot be read,
which then changed nothing,
and whose next read writes its `settings_read` even where nothing changed:
the start's own error after "the next start refuses: ", a secret's value,
the path of `MASSIMO_TLS_KEY`, named by its variable, and a line by its number,
never quoted; GET /api/v1/restart's `refused` says the same,
each with its settings,
and a read whose settings did not change writes its `settings_read` where that
differs from the last read's, as a DNS hook made or removed meanwhile makes it;
docs/admin/server.md, "Restart, reboot and reload",
says which settings it checks;
at `warn` too where the read found notes on the file, the lines it set aside,
which set nothing (a later line of a name given twice, a line without a name,
a `MASSIMO_ENV_FILE` line), after "the settings file: ",
each naming its lines by their numbers, never a value,
and after the refusals where both stand:
`the next start refuses: -hsts or MASSIMO_HSTS "-1": want a number of days, 0 or more; the settings file: MASSIMO_HSTS is given on lines 3 and 4; the first wins`, each list joined by "; ", one line holding all that its read found; a read whose settings did not change writes its `settings_read` where its notes differ from the last read's, and GET /api/v1/restart's `refused` never names a note; a start whose read found notes writes a `settings_read` of them, `why` `start`, after its `server_started`, which settles every earlier warning of the kind, so that a note that stands stays a warning across a restart), `restart`, `reboot`, `reboot_cancelled`, `update` (`from`, `to`, `channel`, and `auto` for one the server started itself at night, by nobody; `backup`, the uuid of the server's backup it took first, or `backup_skipped`, `asked` or `no_key`, where it took none; one whose backup failed at `error`, with its `error`, and not started), `update_result` (the helper's outcome after the restart, once: `state`, `from`, `to`; a failure at `warn` with its `error`), `update_postponed` (the night's window closed while the radio, or a settings file the next start refuses, held a due automatic update back: `version`, `why`, `window`), `backup` (`reason`, `id`, `bytes`; an automatic one that failed at `warn`), `backup_deleted` (`id`), `backups_pruned`, `log_pruned` and `audit_pruned` (`removed`), `mail` (account mail: `state` `failing`, `refusing` or `paused` at `warn`, with the `stage` of the exchange and its `code`, and `ok` at `info` once mail goes out again; no address), `log_rotated` (serve's `-log` file rotated: `why`, `size`, `format`, `sighup` or `reload`; `previous`, the name the old file has now; `kept` and `removed`, the rotated files kept and those deleted; at `warn` with its `error` where a step failed), `restore_started` (`id`, `steps`, `radio_commands`), `open_setup` at `warn`, what was set up before the first regular user and still works (Authentication): the `user` and its `role`, the lists of `open_setup` where it holds any, and `via` `cli` where `massimo user add` made the user; `key_file` at `warn` (`occasion`), `time_zone` at `warn` (`zone`, `occasion`) and `time_zone_ok` (`zone`), and `proxy_apartments` at `warn` (`occasion`, `listeners`, `apartments`; "The shared-LAN alert", above);
`settled`, an alert settled by a person (POST /api/v1/log/alerts/{id}/settle):
the `line` and its `kind`, with `by`, in the log of the alert's line,
a Cube's or the server's;
a failed sign-in's is for a user with `audit` alone, as its line is.
A Cube's own: `address_changed` (`from`, `to`,
for a Cube that follows discovery) and `cube_gone` (with `cube`,
a Cube found before that no longer answers).
`change`, source `config`: every request that changed something,
once it succeeded, with `by`:
its `summary` holds the audit's `action` and `target` (a device by its serial number),
what it `set` (the request's body, its secrets removed),
what `changes` from and to where the server knows both (a Cube's `name`,
`address`, proxy and hidden devices; a setting),
and the `subject` it concerns as it was then (a user's `id`, `uuid`, `name`,
`display_name` and `role`; a role's `id`, `key` and `name`; a key's `id`,
`uuid`, `name` and its user).
A change of a Cube is that Cube's line, one of a device carries its `serial`
and its radio address in `device`, every other is the server's;
it names its request's `command`.
The queue's, source `queue`:
`command`, a step of a command on the Cube's radio, with `command` naming the
request (`GET /api/v1/commands/{id}`) and its `summary` the `step`'s id, its
`key` and its `state`: `queued` and `sent` at `debug`, `acknowledged` at `info`
with the budget (`duty_pct`, `free_slots`), and at `warn` `retried` (the Cube
discarded it, the communication error of the devices it reaches was reset
and it was sent again),
`dropped` and `failed` with their `error`;
`hold` at `warn`, the radio commands waiting (`reason` `duty_cycle` with
`duty_pct` and `until`, or `memory_slots` with `free_slots` and `wait_s`).
`structure`, source `cube`, a removal,
placement or move read back (see "Structure changes read back"),
or a repair's radiograms ("Repairs"),
with the device in `device` and in its `summary` the `action` (`remove`, `add`,
`move`; a repair's `relink`, `unlink_relink`, `config`, `move`,
a room's without `device` and with its `rooms`),
the `outcome` (`done` at `info`, `not_confirmed` at `warn`),
the free slots `before` the change and now (`free_slots`),
the minutes since it (`minutes`), the slots still `held` or `no_reading`, and,
at `warn`, the devices the change left `flagged` or with a `link_error`;
it is settled only by a person (POST /api/v1/log/alerts/{id}/settle).
`slots`, source `cube`,
the Cube's memory slots held for an hour with nothing of the server's in flight
(see `slots_low` under `GET /api/v1/cubes`):
at `warn` with `state` `low` (fewer than 5 free),
at `error` with `state` `full` (fewer than 2), each once in a run,
a step between the two with the state it came `from`,
and at `info` with `state` `free` at the first reading with 5 or more;
each settles the one before it, so that the newest is the alert;
its `summary` has the `free_slots` of the reading,
the `since` of the first reading below 5 and, below 2,
the `full_since` of the first.
`cube_clock`, source `cube`,
the Cube's clock at a greeting against the server's
(see `clock_off` under `GET /api/v1/cubes`):
at `warn` with `state` `off`, more than 5 minutes apart, once in a run,
and at `info` with `state` `ok` at the first greeting within them,
which settles it, so that the newest is the alert;
its `summary` has the `offset_s` (the Cube's clock ahead, negative behind,
to about 30 s), the `H` line's `cube_time`,
the server's `server_time` in the Cube's time zone,
and the `since` of the first greeting found off.
`clock_set`, source `cube`, at `info`,
the Cube took the server's time (`POST …/clock`),
which it sends on to its devices by radio, and which can change their clocks;
with the request's user and `command`,
and in its `summary` the `line`, the `time` it carries,
the `devices`, how many of them answer (`devices_answering`) and how many
are silent (`devices_silent`), and the `estimate_pct` of the duty cycle,
and the `duty_pct` the Cube last reported before it,
against which the read-back's greeting shows what the push cost.
`clock`, source `device`, a device's clock at its switch points
(see the devices' `clock`), written when an offset changes the device's level
from its last `clock` event's, none counting as `ok`:
at `warn` for `warn` and `error`, an alert,
at `info` for `ok`, which settles it;
the same device's next `clock` settles it at any level,
so that the newest is the alert.
A clock not known writes nothing.
Its `summary` has the `level`, the one before (`from`),
the `offset_s` in whole minutes, ahead positive,
when the switch point was `seen`, and the switch point itself, `switch_at`,
`YYYY-MM-DD HH:MM` by the Cube's time.
`mismatch`, source `cube`, a C line and the room list, or the members of a room,
that differ (see "The Cube's lines against its room list" under the devices):
at `warn` with `state` `found`, once, a room master's again once read,
and at `info` with `state` `cleared` when they agree again, which settles it;
with the device in `device`,
and in its `summary` the finding as a device's `mismatches` has it.
The room checks', every minute (see "The room checks"): `disagree`,
source `cube`, a room whose thermostats differ,
with the `room` and the `outcome` in its `summary`:
`differ` at `warn` (the `members`, each with its `rf`, `mode`,
`setpoint` and `until`, what `differs`, the `minutes` so far),
`resent` (the room's state sent once more as a room command: `from` `massimo`,
`majority`, `newest`, `master`, `wall_thermostat` or `radiator_thermostat`,
`before_change` true for the state from before a structure change, its `mode`,
`setpoint` and `until`, the budget's `duty_pct` and `free_slots`),
`resend_failed` at `warn` with its `error`, `not_resent` (`why`: `today`,
once a day at most, `superseded`, a setpoint asked for before the command
was sent, `changed`, a thermostat of the room shows something else than
at the check, `switched`,
a switch point passed meanwhile,
or `no_state`, only in lines written before RoomMajority),
and `agree` once they agree again (`minutes`); `drift`, source `device`,
a thermostat in auto that does not follow its week programme while the room's
other thermostats follow theirs:
`not_following` at `warn` (its `setpoint` and the programme's `expected` at the
Cube's `cube_time`, the switch point `switch_at`, the `others`,
`hour_off` where its setpoint is the programme's an hour before or after,
its `auto_dst`, and the `failed_radiogram` of its communication error),
then `follows` (`minutes`) or `left_auto` (`mode`).
`unconfirmed`, source `device`,
a write its devices do not show in time (see "Writes confirmed by the devices"),
its `summary` the `write` (`setpoint`, `lock`, `display`, `config`, `program`),
its `target` (`room:<id>` or `device:<rf>`), the `room`,
its `source` (`api` or `proxy`), what it set (`expected`), and an `outcome`:
`not_confirmed` at `warn`, with the `minutes` since the Cube's answer,
how many devices showed it (`confirmed`), and the `devices` that do not,
each with its `rf_address`, `serial`, the `fields` it does not show,
what it `shows`, and its `error`, `link_error` and `out_of_date`;
or `confirmed_late` at `info`, one device's, with the `seconds` it took.
A room setpoint's re-send (see "A room setpoint sent once more") has these:
`resent` at `info` (the budget's `duty_pct` and `free_slots`,
and `program` where auto with a temperature went as auto on the week programme),
`not_resent` at `info` (`why`: `superseded`, `changed`, `busy`,
`boost` or `today`), `resend_failed` at `warn` with its `error`,
then `resend_confirmed` at `info` (`confirmed`,
the `seconds` it took) or `resend_not_confirmed` at `warn`,
with what `not_confirmed` has.
A device's write has the device in `device`,
and so has each device's of a configuration; a room's setpoint none.
A room setpoint's warning, its re-send's included, is settled by a later
`resend_confirmed` of the same room,
and every write's warning by a person's settle (POST /api/v1/log/alerts/{id}/settle).
The server's sign-ins, source `server`, only on the pages and streams of a
user with `audit`: `login` (`user`, `remote`, and `second` where a second step
was answered: how the factor passed, `code`, `recovery`, `setup` or `skip`),
`login_pending` (`user`, `remote`, `step`: what a sign-in that waits for its
second step asks, `code`, `setup_code`, `setup` or `password`; one line for the
sign-in, written when the step is held, none for a proof of the password and
none for the move from one step to the next; at `info`, no alert, and it counts
nothing toward the lockout), `login_failed` at `warn`,
and `locked_out` at `warn` (`remote`, `for`, `after`: `logins` or `tokens`);
`maintenance`, the maintenance mode:
at `warn` where an owner switches it on from the page
(`on` true, `by` with `remote`, `since`, `proxies_kept`)
and at each start while it is on (`on` true, `since`, `proxies_kept`),
at `info` where it goes off (`on` false, and `by` with `remote`, or `via`: `cli`);
and `second_factor_reset` at `warn`, a user's second factor reset,
by a reset, the command line's `totp off`, or Key only where it takes a factor
(`user`, and `by`, the name of who reset it, with `remote`,
or `via`: `cli`).
A `login_failed` has in `user` the name its sign-in gave, cut to 200 bytes,
which need be no user's:
the name typed, or, through a provider, the user's name,
else the account's e-mail or `<provider>:<subject>`,
and nothing where the sign-in failed before the provider named an account.
The LAN proxy's, source `proxy`, with the client's `remote`: `proxy_connected`,
`proxy_disconnected` (`why`: `cube_lost` where the proxy closed the client,
the Cube lost for two minutes),
`proxy_refused` at `warn` (`why`: `cube not connected`,
or `connections` where the client's address holds eight already),
`proxy_discarded` at `warn` (a radio command answered as discarded and not sent:
the duty cycle at `duty_pct`,
`why`: `rate`, more than 30 radio commands a minute,
or `why`: `locked` where the settings are locked for a settings run),
`proxy_deleted` (the `devices` a client deleted),
`proxy_delete_refused` at `warn` (`why`: `hidden`, with the `devices`,
or `not_understood`), `proxy_reset_refused` at `warn`
(a client's `a:`, the Cube's factory reset, not passed on:
no window is open, or `why`: `waiting`, another one is under way;
`busy`, a restore, a settings run or another change of the Cube is going;
`cube`, the Cube connected is not the listener's;
`offline`, the Cube is not connected;
`dropped`, it was not sent when its turn came),
`proxy_command_refused` at `warn` (a client's command, its letter in `line`,
that addresses radio address 000000 as a device, `why`: `zero_address`:
not sent to the Cube, without a reply and without a row of the commands),
`proxy_pairing` (`seconds`,
with `asked` where a client asked for more,
or `joined`) and `proxy_warning` at `warn` (`what`: `pairing_not_started`,
`pairing_not_stopped`, `metadata_multipart`,
`metadata_not_understood` or `metadata_not_encoded`).
Equal lines of the proxy's clients are not written one each:
two lines are equal where their `kind`, `error`, details
and client address without the port are.
The first is written at once;
the equal ones of the next five minutes are counted
and then written as one line of the same kind and level,
whose `summary` has the details, the `remote` without its port,
`more` (how many) and `like` (the `id` of the line written).
Of differing lines, ten a kind are written in those five minutes;
the further ones are counted in one line with `more` and `like`,
the `id` of the kind's first line of the five minutes, and no details.
`like` is absent where that line never reached the log,
and on the stream where the line had no `id` yet.
A count is written before the five minutes end
where a line settles it or is settled by it (see "Alerts"),
at the server's stop and at the Cube's removal.
A count line is a line of its kind: it settles and is settled as one.
The `failed` and `dropped` lines of the commands these clients pass on
(`command`, source `queue`, below) are counted in the same way, for each Cube:
two are equal where their `device`, their `key` and their room are,
a device's room being the one its line is logged with,
whatever the client's address, the `error`, the `state` and the `step`.
Such a line has `asked` `proxy` in its `summary`,
with `remote`, the client's address without its port.
A line of a proxy client's command that names no `device`,
as a room's command whose header has radio address 000000,
has `room`, the Cube's number of the room, at every level.
The first is written at once, with its `command`;
the count line has the first's `device`, `serial`, `key`, `room` and `state`,
`asked`, `more` and `like`,
`remote` where every line counted had the first's,
and no `step`, `error` or `command`.
Ten have lines of their own in five minutes:
a device in each room its lines are of,
each room of the commands with no device,
and those with neither;
the lines of the further ones are counted in one with `asked`, `rest` `true`,
`more` and `like`, and no `device` or `room`.
A command of the same `device` and `key`, with no device of the same `room` too,
acknowledged writes their count before its own line and ends their counting,
so that the next failure is written at once.
Such a line, written or counting, settles the older ones like it (see "Alerts").
A counted command has no line of its outcome in the log:
its row says it (`GET /api/v1/commands/{id}`).
The failed commands of users, of keys and of the server's own are written each.
A line a proxy client passes on to the Cube is a command
(`GET /api/v1/commands/{id}`) with no user, its `action` `proxy.radio`,
`proxy.delete`, `proxy.metadata`, … and its `request` the client's `remote`
and the line's letter, for a setpoint also its `mode`, `temp` where it has
one, and `room`; its step's lines name it.
A device's next `state` line after a command was sent to it, within two minutes,
names that command too.
Setpoints are changes too; a sign-in, a preference, a search, a restore's
plan and the requests whose own line is the server's (a backup, a restore,
a restart, …) write none.
`massimo user` writes the same lines, with `"via": "cli"`.
A `restart`, `reboot` or `update` the helper did not start is its kind's line
at `error` with the `error`;
any other failure the server reports is at `warn` with its `error`.
A comment line is sent every 30 seconds to keep the connection alive.

**Ids and resume.**
Every event the stream sends carries an `id:` line,
`<epoch>-<number>`: the number counts the Cube's events up,
the epoch changes when the server or the Cube's connection to it starts anew.
The connection's state events carry none,
but the last of them carries the newest id, where a reconnection resumes:
```
id: mh8k2q3x-41
event: state
data: {"kind":"state","device":"0a0102",…}
```
A client that reconnects names the last id it read,
in the header `Last-Event-ID` (the browser's own retry sends it)
or the parameter `last_event_id` (a client that opens a new stream, such as
one with a fresh ticket); the header wins where both are given.
Names in the stream's events are resolved for the caller ("Labels"); the parameter `lang`
stands in for `Accept-Language`, which a browser's `EventSource` cannot set.
The stream then sends the events since that id that the caller may see,
oldest first, and no state burst.
The server keeps a Cube's last 1024 events for that;
an id it no longer holds, one from before a restart, or one it never issued
gets a `resync` event first, then the state burst of a first connection:
what happened in between is lost, and the client reads what it needs again.
```
event: resync
data: {"kind":"resync","source":"system","level":"info","time":"…"}
```
A client that falls behind, its events piling up at the server,
gets what is queued for it and then the end of the stream,
rather than a stream with a gap it cannot see:
its reconnection resumes.

An event of a device carries its radio address as `device` and its serial number
as `serial`, also before the device has a state and after it is gone.
Every event says its `source` (`device`, `cube` for the Cube's own, its
configuration's `config` event under the Cube's serial; `system`, `config`)
and its `level` (`debug` for `hello`, `warn` for `disconnected`, else `info`),
as `GET …/log` does;
the server's own events, such as `cube_found`, come on every Cube's stream:

```
event: config
data: {"kind":"config","device":"0a0101","serial":"MEQ0000101","source":"device","level":"info","time":"…"}
```

A connection's greeting brings the Cube's `hello`, `metadata` and a `config`
for each device and the Cube itself every time, changed or not.
These lines come at `debug`, each with its `summary` (a hello's `firmware`,
`duty_cycle_pct` and `free_memory_slots`, a list's `rooms` and `devices`,
a configuration's main values).
`connected` comes at `info` with a `summary` of the connection:
`devices`, `rooms`, `firmware`, `duty_cycle_pct`, `free_memory_slots`,
`cause` (`start`, `loss`, or `reconnect` for one the server asked for,
which is at `debug`) and, after a loss, `down_for_s`.
What the greeting found changed, against what the server held before
(or after a start the newest backup), follows `connected` at `info`,
with `"while_disconnected": true`:
a `metadata` event with `list_changes`, a `config` event with `changes`.
Outside a greeting, `metadata` says its `list_changes` (`room_added`,
`room_renamed`, `room_deleted`, `device_added`, `device_renamed`,
`device_moved`, `device_left`, each with the room's or device's `name`, `from`,
`to`, and a device's `device` and `serial`),
a line of one device carrying that device's;
`config` says its `changes` by the configuration's names,
from and to (`comfort_temp`, `temp_offset`, `program_monday` without values, …),
and a device's first `config` says its `summary`;
one that changes nothing is at `debug`.

```
event: metadata
data: {"kind":"metadata","source":"cube","level":"info","list_changes":[{"what":"room_renamed","room":6,"name":"Bathroom","from":"Bath"}],"while_disconnected":true,"time":"…"}
```

A `state` event that follows an earlier one for the same device also says what changed,
whoever changed it, the server, another client or someone at the device:

```
event: state
data: {"kind":"state","device":"0a0102","state":{…},
       "changes":{"window_open":{"from":false,"to":true},"setpoint":{"from":18,"to":5}},"time":"…"}
```

`changes` has one entry per value of `state` that differs (the same names:
`mode`, `setpoint`, `actual_temp`, `valve_pct`, `window_open`, `until`,
`battery_low`, `error`, `failed_radiogram`, `link_error`, `panel_locked`),
with `from` and `to`;
a value the device did not have is `null`,
so a measured temperature the thermostat stopped reporting is
`{"from": 19.9, "to": null}`,
and the line that sets `error` has the radiogram that failed,
`"failed_radiogram": {"from": null, "to": {"code": 3, "name": "TimeInformation"}}`.
`reported` appears when the Cube gained or lost the device's state
(`{"from": false, "to": true}` for a device that reported for the first time
since the Cube's restart).
Every `state` event has at least one change except a device's first one since
the server started (the connect burst,
and the state events the stream sends a new client on connect),
which has no `changes`; a reconnect compares with the state before it.
`GET …/log` keeps `changes` as well.
A change shows when the Cube's device list has it:
when the Cube sends the list on its own, or at the server's next poll,
at most 10 seconds later by default (`server run -poll`);
a thermostat reports some values only later than others,
for example its window-open temperature after the contact.

With a token configured the stream needs `?ticket=<ticket>` (below) or the bearer header;
`?token=<token>` still works, deprecated.
At each keep-alive, every 30 seconds,
and at once after a change of a role, a capability or a session's second
factor,
the server asks whether the stream's caller would be let in now,
takes what the caller holds then, so that a limited session
("Needing a second factor") gets nothing that needs a marked capability,
and ends the stream when the caller would not be let in:
a key revoked or expired, a user or role disabled,
for a call through an integration for one of its users a chain that no longer lets it in,
that acts as another user now
or that came from another installation than the one accepted or attached
("Acting for an integration's users"),
a server that was open when the stream opened and has a user since,
or, without a store, another token.
The client's next ticket then asks it to sign in.

### POST /api/v1/cubes/{sn}/events/ticket

(The apartment's ticket, `POST /api/v1/apartments/{id}/events/ticket`, is the
same for the apartment's stream: "The apartment's view".)

A single-use ticket for that Cube's event stream, valid for a minute:

```json
{"ticket": "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822c", "expires_at": "2026-11-05T15:31:12+01:00"}
```

The stream's `?ticket=` asks first, as each keep-alive does,
whether the ticket's caller would still be let in:
a ticket whose key was revoked since it was issued,
or whose caller is no longer let in for another reason,
is refused `401` as a token that ended is, counting toward no lockout,
and the stream sends nothing.
Without a token configured the stream is open and the ticket not needed,
but the route answers all the same.

### GET /api/v1/events

The streams of every Cube the server serves, as one `text/event-stream`;
the per-Cube streams stay.
It carries every event of each Cube's stream,
of every kind, as described under
"GET /api/v1/cubes/{sn}/events",
with the same parameters (`devices`, `lang`, `last_event_id`,
`Last-Event-ID`), the same names in the caller's language,
the same rights, keep-alive and end of a caller no longer let in,
and the same end of a client that falls behind.
`POST /api/v1/events/ticket` answers as the ticket of a Cube's stream does;
its ticket opens this stream alone, and a Cube's ticket does not open it.
A server that serves no Cube answers both `404` `cube_none`.
A scoped user is refused both, `404` as a route that is not there,
and an open stream ends once its caller is limited to apartments;
an apartment's stream is its own ("The apartment's view").

What differs from a Cube's stream:

- Every event of a Cube and every `resync` names its Cube in `cube_serial`
  (`serial` is the device's, `cube` a found Cube's).
  A Cube whose serial the server has not learned yet
  (one served by its address that has not answered) has none:
  its events carry no `cube_serial`,
  and it is never resumed,
  so that a reconnection brings the state of its devices, if any,
  and no `resync` for it.
- What every Cube's stream carries a copy of,
  the server's own events (`cube_found` and `cube_gone` among them)
  and notifications, comes once, without `cube_serial`.
- On connect, the state of every Cube's devices.
  Each Cube's events keep their order;
  events of different Cubes have no order among them
  (those replayed are merged by their times).
- The stream ends when a Cube is added or removed,
  or the server learns a Cube's serial;
  the client opens a new one.

**Ids and resume.**
An event's `id` is a cursor over all the Cubes,
`<serial>:<epoch>-<number>` for each, joined by `,`,
with an item `*:<epoch>-<number>` for the copied events,
which a client passes back as it is:

```
id: KEQ0000100:mh8k2q3x-41,KEQ0000200:mh8k2q51-7,*:mh8k2p00-3
event: state
data: {"kind":"state","cube_serial":"KEQ0000200","device":"0a0102",…}
```

As on a Cube's stream, the last state event of each Cube carries one on connect,
and every event after it.
A resuming client gets what came since, and no state.
A Cube that cannot be resumed
(its item missing, too old, from before a restart, or one the server never
issued; a Cube added since) gets a `resync` event naming it,
then the state of its devices; the other Cubes resume,
and bring the copied events the client missed.
Items of Cubes the server does not serve are ignored,
and a cursor longer than 8192 bytes resumes nothing.

### GET /api/v1/app-link

The link that adds the server to the Android app (capability `read`,
a scoped user's too: "A scoped user"),
which System info and the app's Server info show
and `massimo server link` prints on the box:

```json
{
  "link": "https://app.massimo.metaworx.ch/add#v=1&n=01999999-0000-7000-8000-000000000001&ca=47DEQpj8HBSa-_TImW-5JCeuQeRkm5NMpJWZG3hSuFU&a=https://heating.example.invalid/&a=https://192.0.2.7:62910/&a=https://massimo-00000001.local:62910/&name=massimo",
  "qr": "data:image/png;base64,…",
  "addresses": ["https://heating.example.invalid/", "https://192.0.2.7:62910/", "https://massimo-00000001.local:62910/"],
  "lan": ["https://192.0.2.7:62910/", "https://massimo-00000001.local:62910/"],
  "proxy_lan": []
}
```

`qr` is the link's QR code at error correction level M, a PNG,
short enough for an answer the app reads whole.
`link` and `qr` are `""`, and `addresses` empty,
where the server has no address a phone could reach it at,
or runs without a store.
Where that is so because `MASSIMO_PUBLIC_URL` is not set and the proxy's
certificate files give no address, `why` says it:
`proxy_cert_several` for certificates that name several hosts,
`proxy_cert_wildcard` for ones that name a wildcard alone;
the field is absent otherwise.

`lan` are the `https://` addresses the box itself is reached at
in the home network, six at most:
those `MASSIMO_LAN_ADDRESSES` names,
at the port the server listens on where one names none;
else, unless the server listens on a loopback address alone,
the addresses and the announced name of "The link" below.
`MASSIMO_PUBLIC_URL` is none of them.
The app keeps them beside the server's saved addresses,
and the web page offers the first `https://` one that is not its own
while the server cannot be reached ("Open at home address"),
with its session's handover token
("A session taken to the home address").
`proxy_lan` is the reverse proxy's address in the home network,
as `MASSIMO_PROXY_LAN_ADDRESS` names it,
at port 443 where it names none, else empty.
The link does not hold it.
The app dials it under the public address's name,
where only the system's check for that name counts
(docs/app.md, "The way at home").
Both are empty without a store.

#### The link

Everything is in the fragment,
which a browser does not send to the page's host:

| Key | Value |
|---|---|
| `v` | the form's version, `1`; an app refuses a higher one |
| `n` | the server's node id, `node_id` of `/healthz` |
| `ca` | the SHA-256 of the key of the server's CA, unpadded base64 of the URL's alphabet: the "box CA key" of `massimo tls show` without `SHA256:`; absent without one |
| `a` | an `https://` address ending in `/`, once for each, six at most |
| `name` | the server's name, as it announces itself, 60 characters at most |

An app ignores a key it does not know.
The link of an invitation has two keys more, `invite` and `user`,
or `user` alone for a user that signs in already ("Invitations");
`v` stays 1, so that an older app adds the server and drops
them.
The app also takes the same data as the query of a `massimo:` address.

The app takes `ca` as the confirmation of the server's key,
and goes on only where one of the addresses proves it:
where the box's CA signed the certificate the address shows,
that CA's key must have this hash;
where the phone trusts the certificate itself,
the app asks the address for the signed answer,
and the CA key the answer carries must have it.
An address written as a number is not asked for the signed answer,
so only the box's CA proves the link there;
a plain address proves nothing.
Once the user has signed in, or added the server on the link's word alone,
the app pins the key and saves two `https://` addresses at most,
one in the home network and one public,
those that proved the link before the others
(docs/app.md, "The link that adds a server").

The addresses are the server's own, never a request's `Host`:
`MASSIMO_PUBLIC_URL`, over `https`,
or, where it is not set and the proxy's certificate files
(`MASSIMO_PROXY_CERTS`, "The signed answer") name exactly one host
in the DNS names of their Subject Alternative Names, no wildcard among them,
`https://` and that host as the host's root, on port 443,
read each time the link is, so that a renewed certificate is followed;
then, unless the server listens on a loopback address alone,
the host names of its public certificate at the port it listens on;
then the addresses `MASSIMO_LAN_ADDRESSES` names,
or without it, unless the server listens on a loopback address alone,
the addresses it listens on
(those of its interfaces where it listens on every address,
without the loopback, the link-local ones
and those of containers' and virtual machines' bridges,
IPv6 only where there is no IPv4);
and the name it announces itself by, `massimo-<id>.local`,
where it listens on every address.

`MASSIMO_LAN_ADDRESSES` is for a box whose addresses the server
does not see, in a container say:
host names or IP addresses, each with a port or none,
or `https://` URLs without a path, separated by commas.
`MASSIMO_PROXY_LAN_ADDRESS` takes the same forms.
The start refuses what is no usable address:
the loopback, the unspecified address, an IPv6 link-local address and `localhost`,
and a text that is no host name, IP address or `https://` URL of those forms.
It checks no more: a value is not checked to lie in the home network,
so that a public name or address, an IPv4 link-local address
and a multicast or broadcast value are taken as they are;
the app proves every address by the server's signed answer before it uses it.

A box behind a reverse proxy sets `MASSIMO_PUBLIC_URL`
for the link to carry that address,
or gives the proxy's certificate files, which name one host:
that address is the host's root on port 443, so that a proxy that serves
the server under a path prefix or on another port sets `MASSIMO_PUBLIC_URL`.
This changes the link alone, not the signed answer,
the announcement's `url` or the origins the server vouches for.
The address a proxied request names is never taken:
any signed-in user can set it through a proxy that passes its headers on.

### GET /api/v1/system

What ☰ → System info shows (capability `read`):
the version, the start and the certificate, as `/healthz` has them,
and what `/healthz` does not tell anyone:
how the server was installed, the computer it runs on, its clock
and whether that is synchronised, its full name, the interfaces it listens on,
the caller's address as the server sees it,
the client a trusted proxy names (`server run -trusted-proxies`),
that proxy, where the request came through one,
whether common passwords are refused,
how many processors it uses and how many password checks it runs at once
and lets wait (`cpus`, `password_slots`, `password_queue`),
and whether it runs under `GODEBUG=fips140=only` (`fips_only`).

```json
{
  "version": "v0.14.0-alpha.1 (go1.26.0, linux/arm64)",
  "started_at": "2026-11-13T08:00:00+01:00",
  "tls": {"source": "self-signed", "names": ["massimo.local"], "not_after": "2027-11-13T08:00:00+01:00", "fingerprint": "…", "self_signed": true},
  "install": "apt",
  "os": "linux",
  "os_name": "Debian GNU/Linux 13 (trixie)",
  "arch": "arm64",
  "cpus": 4,
  "hostname": "massimo",
  "client_ip": "192.168.1.20",
  "now": "2026-11-13T09:53:10.25+01:00",
  "time_zone": "Europe/Zurich",
  "clock_synced": true,
  "fqdn": "massimo.example.net",
  "interfaces": [
    {"name": "eth0", "mac": "02:00:00:00:00:01", "addresses": [{"ip": "192.168.1.8", "api": true}, {"ip": "192.168.1.31"}]}
  ],
  "api_port": 8099,
  "cube_proxies": [
    {"serial": "KEQ0000000", "discovery_serial": "LEQ0000000", "addr": "192.168.1.31:62910", "listening": true},
    {"serial": "KEQ0000001", "discovery_serial": "KEQ0000001", "addr": "192.0.2.10:62910", "listening": false,
     "error": "listen tcp 192.0.2.10:62910: bind: address already in use",
     "error_code": "address_in_use",
     "error_params": {"address": "192.0.2.10:62910",
       "detail": "listen tcp 192.0.2.10:62910: bind: address already in use"},
     "since": "2026-11-13T08:00:00+01:00", "next_try": "2026-11-13T09:53:30+01:00", "tries": 230}
  ],
  "proxy": {"proto": "https", "host": "massimo.example.net", "port": 443,
    "certificate": {"source": "proxy", "names": ["massimo.example.net"], "not_after": "2027-02-10T12:00:00Z", "fingerprint": "…",
      "self_signed": false, "issuer": "R11", "trusted": true, "checked_at": "2026-11-13T09:50:02+01:00"}},
  "ca": {"fingerprint": "SHA256:…", "key_fingerprint": "SHA256:…", "not_after": "2036-11-10T07:00:00Z",
    "names": ["massimo", ".local", "home.arpa", "localhost"], "not_below": [".massimo"],
    "addresses": ["10.0.0.0/8", "192.168.0.0/16", "127.0.0.0/8"], "download": true},
  "common_passwords": true,
  "password_slots": 4,
  "password_queue": 8
}
```

`install` is the package manager that owns the binary, `apt` or `brew`,
else what runs the server: `windows-service`, `systemd` or `launchd`,
the units of `massimo service install` or others;
`other` for a terminal, a container or a supervisor massimo does not know.
`os` and `arch` are as Go names them (`linux`, `darwin`, `windows`;
`amd64`, `arm64`, `arm`);
`os_name` is the distribution's name from `/etc/os-release`, absent elsewhere.
`cpus` is the processors the server uses, `runtime.GOMAXPROCS(0)`,
always present.
It is what Go's runtime takes, which since Go 1.25 honours the CPU limit of
a Linux container: the count the server really uses,
not necessarily the machine's.
`tls` is as `/healthz` has it: the certificate the connection showed,
absent over plain HTTP.
`ca` is the box's own certificate authority, also over plain HTTP,
and absent on a server that has none:
`fingerprint` is the SHA-256 of the CA certificate as browsers show it,
`key_fingerprint` that of its public key, as `ca_fingerprint` writes it,
`not_after` its end,
`names`, `not_below` and `addresses` its name limit
(`not_below` absent where empty),
and `download` whether `GET /ca.crt` answers this caller.
`common_passwords` is as `/healthz` has it:
`false` where the list of common passwords is turned off,
which System Info warns of.
`password_slots` is how many password checks the server runs at once,
one for each processor it uses, four at the most,
and `password_queue` how many callers beyond them may wait for one, eight:
the next is refused `503`, `password_busy` (`docs/store.md` section 6,
"The lockout").
Both are always present, and `0` on a server without a store,
which checks no password.
`fips_only` is `true` where the server runs under `GODEBUG=fips140=only`,
absent otherwise:
System Info then says that SHA-1 is used all the same, for what and why
([SHA-1 under `fips140=only`](admin/server.md#sha-1-under-fips140only)).
`now` is the server's clock with its offset, `time_zone` its zone's name:
`TZ` where set, else the zone `/etc/localtime` links to,
else the zone's abbreviation, as on Windows.
`clock_synced` says whether a time service, such as NTP,
keeps that clock synchronised, as the Linux kernel reports it (`adjtimex`);
it is absent on other systems, on Android (the filter an app runs under ends
a program that asks), and where the system refuses to say,
as a container may.
`fqdn` is the host's full name as `hostname -f` gives it, `/etc/hosts` first,
`hostname` where there is none.
`interfaces` are those the API or a Cube proxy listens on:
a listener on every address takes each interface that is up but the loopback,
one on an address that address's interface;
an interface comes with its MAC and its addresses but link-local ones,
`api` marking those the API listens on, at `api_port`.
`cube_proxies` are the Cubes' proxy listeners, listening or not,
by Cube serial and address,
the serial absent for the Cube of a plain `MASSIMO_CUBE_ADDRESS` until it reports one,
with `discovery_serial`, the serial a listener answers discovery with:
the Cube's proxy serial where one is set, else the Cube's own;
absent for a listener that answers no discovery (only one on the Cube port does,
docs/proxy.md);
one that does not listen has the fields of a Cube's `proxy_failing` (`GET /api/v1/cubes`),
and is tried again.
A listener a switch stopped is listed too, with `listening` false,
`stopped_by` (`server` or `cube`, as the Cube's `proxy_stopped`),
and the address and `discovery_serial` it starts again with.

`proxy` is there when the request came from a trusted proxy:
the scheme, host and port the proxy serves the server at.
The scheme is read from RFC 7239's `Forwarded` (`proto=`),
`X-Forwarded-Proto`, `X-Forwarded-Scheme`, `X-Forwarded-Protocol`,
`X-Url-Scheme` or `X-Scheme`, `X-Forwarded-Ssl: on`, `Front-End-Https: on`,
or Cloudflare's `CF-Visitor`, in that order, the first value of a list;
`proto` is absent where none says.
The host comes from `Forwarded` (`host=`), `X-Forwarded-Host`,
else the request's `Host`; the port from `X-Forwarded-Port`,
else the host's own, else 443 or 80 for the scheme said;
`port` is absent where neither a scheme nor a port is.
For `https`, `certificate` is the proxy's,
read through a TLS handshake with the proxy at the request's peer address and that port,
for that host, best effort, within five seconds:
at the first proxied request after the server's start, once a day after,
and again when the proxy's address changes.
It is absent until the first check has read it; `error` says why one failed,
in English, with `error_code` and `error_params`:
its cause's (see "Errors"), as `connection_refused` or `timed_out`,
or `proxy_no_certificate` where the proxy presented none;
both absent for an error of no cause the server knows.
`trusted` says whether it is valid for the host against the system's roots,
`issuer` names who issued it.

### GET /api/v1/update?refresh=1

Whether a newer signed release is out on the server's update channel:
`MASSIMO_UPDATE_CHANNEL`, else the setting `update.channel`,
else, on a box the Debian package installed, the suite of its apt source,
else the build's `flavour`, what it was released as.
`suite` is that apt source's suite, read at each check;
where `channel` differs from it,
the next update switches the source to the channel's suite.
A channel takes the releases of its own flavour and of every more stable one,
in the order `devel`, `nightly`, `alpha`, `beta`, `rc`, `stable`
([docs/releasing.md](releasing.md), "Versions and releases").
The server asks GitHub at most every ten minutes; `refresh` asks now.
It also checks by itself, whatever its settings say:
a minute after its start, then every six hours,
and ten minutes after a check that failed,
so that the notification `update` reaches people without an open page.
It does so only with a store and a valid channel;
a channel set later is checked within a minute.

```json
{
  "current": "v0.1.0-alpha.9",
  "flavour": "alpha",
  "channel": "alpha",
  "latest": "v0.1.0-alpha.10",
  "release_url": "https://github.com/metaworx/massimo/releases/tag/v0.1.0-alpha.10",
  "available": true,
  "checked_at": "2026-11-05T13:40:00+01:00",
  "can_update": true,
  "helper": {"state": "done", "from": "v0.1.0-alpha.8", "to": "v0.1.0-alpha.9", "channel": "alpha", "time": "…"},
  "auto": {"mode": "night", "window": "03:00-05:00", "next": "2026-11-06T03:00:00+01:00"},
  "backup": {"state": "ready"},
  "history": [
    {"at": "2026-11-05T12:01:00Z", "by": {"name": "anna", "display_name": "Anna"}, "from": "v0.1.0-alpha.8", "to": "v0.1.0-alpha.9", "channel": "alpha", "backup": "0193…", "reached": "v0.1.0-alpha.9", "reached_at": "2026-11-05T12:02:10Z"},
    {"at": "2026-10-30T07:15:00Z", "outside": true, "manager": "apt", "from": "v0.1.0-alpha.7", "channel": "alpha", "reached": "v0.1.0-alpha.8", "reached_at": "2026-10-30T07:15:00Z"}
  ]
}
```

`latest` is the version an update would install,
never newer than the newest release whose manifest verifies against the key
compiled into the server (see `internal/update`).
On a box `massimo service install` set up it is that release.
Where apt or brew owns the binary,
a release is offered only once the box's package source has it,
since GitHub's release is out before the apt index and the tap have it:
the server reads, without root, apt's index of the suite the next update uses
(the channel's, which the helper switches the source to,
`dists/<suite>/main/binary-<arch>/Packages.gz` of the source's `URIs`,
`armhf` for an ARM 32-bit box),
or the formula of brew's tap on GitHub, the file `brew update` fetches;
`latest` is then the newest version the source has,
and `released` the signed release where the source has it not yet.
The source is read with the release check,
where the release is newer than the running version.
`source_error` says why the source could not be read,
with `source_error_code` and `source_error_params` where the server knows its cause
("Errors"),
and nothing is available then: apt could not fetch it either.
After the helper's `up-to-date` ("apt has nothing newer yet")
for the version an update asked for,
`held` names that version, which is not available, nor can it be started,
until a check made after that answer finds it in the source,
or in the signed release on a box without one;
a newer version is not held.
The hold is kept in memory: a restart is followed by a check.
`check_error` says why a check failed,
with `check_error_code` and `check_error_params` where the server knows its cause.
GitHub is asked without credentials unless `MASSIMO_GITHUB_TOKEN` is set,
so that its `403` is then `http_status`, not `sign_in_refused`;
with a token the `403` of a rate limit is `http_status` too,
told by its `X-RateLimit-Remaining: 0` or `Retry-After`.
`manager` is the package manager that owns the binary, `apt`,
where the Debian package installed it, or `brew` under Homebrew's service;
absent on a box `massimo service install` set up.
`can_update` is true when POST would start an update;
otherwise `blocked` says why it cannot be started from here (a package
manager owning the binary without a helper of its own, which then upgrades it;
for apt, its source missing, `MASSIMO_UPDATE_CHANNEL` naming another channel
than its suite, or the package's helper turned off;
no API token; no update helper;
a Windows job object that would end the helper with the server (`update_job_object`);
on Windows and under brew, a listen address the helper cannot ask `/healthz` at,
port 0 or a service name, named by its setting,
`-listen or MASSIMO_LISTEN: the update helper cannot ask "127.0.0.1:0" for /healthz: bad port`,
on Windows as `update_no_health_url` with the address and why as its params,
under brew in brackets after the manager's text,
as `update_managed_brew`'s `reason`;
a development build).
A package manager's reason has a code of its own as `blocked_code` (`update_managed_by`,
`update_managed_brew`, `update_managed_apt_source`,
`update_managed_apt_channel`; "Error codes").
`helper` is the update helper's last run: `state` is one of `checking`,
`installing`, `restarting`, `done`, `up-to-date`, `failed`, `rolled-back`,
with `message` on failure.
`auto` is the automatic update,
as the settings `update.auto` and `update.auto_window` set it (`GET /api/v1/settings`):
`mode` `off` or `night`, its `window`,
and `next`, when the box will try, absent while no update is due:
the window's next opening, or now inside it before the night's try.
At night the server installs what `POST` would, itself and by nobody,
inside the window while the radio is quiet on every Cube:
no command with a radio line waiting for the Cube or on its way,
the proxy's clients' among them, no write waiting for its devices to show it,
no restore, no settings run and no pairing;
a page open in a browser holds nothing back,
nor do the Cube's own memory slots in use.
It also waits while the server's next start refuses the settings file
(`GET /api/v1/restart`, `refused`):
the update restarts the server, which would not come back,
the old version no more than the new.
Neither wait uses up the night's try, and each tick, once a minute, asks again,
so that a file fixed inside the window, which the server reads within seconds,
lets the update come that same night.
`waits` names what the next try waits for, where `next` is set:
`settings` while the next start refuses the settings file;
a busy radio sets none, since it passes within minutes.
It checks afresh at the window's opening and every half hour inside it,
so that a release built in the night is taken the same night,
and tries once a night, a start that failed included, across a restart too.
It tries nothing that `POST` would refuse:
a version held back, an update running, nothing newer,
a box that cannot start updates from here (`blocked`).
A window that closes while the radio,
or a settings file the next start refuses, held a due update back
writes `update_postponed` to the log, its `why` the last reason;
the next night tries again.
`ask` says that the page asks a holder of `update`:
Install now, Tonight or Skip this version,
automatic updates at night, an update that `POST` would start,
and no answer for it yet;
`answer` is the box's answer (`PUT /api/v1/update/answer`)
where it names the version offered or a newer one:
`version`, `answer` `tonight` or `skip`,
`by` (absent for the owner's key) and `at`.
A version skipped is not installed at night, and `next` is absent,
until a newer release is out; `Update` still installs it.
`history` is the last ten updates, newest first,
kept in the setting `update.history`:
an update started here names who started it (`by`, absent for the owner's key),
the version it ran (`from`), the one it asked for (`to`)
and the channel it asked on (`channel`);
one the server started itself at night has `auto` and no `by`;
the next start with another version adds `reached` and `reached_at`,
whichever version that is:
apt may install an older one than `to`, in between, or a newer one.
A new version that no entry waits for came from outside Massimo (`outside`):
apt, brew (`manager`) or a person on the box;
its `channel` is the one the box followed at the start that found it.
`result` is the helper's outcome where the box did not stay on a new version:
`failed` or `up-to-date`, without `reached`,
or `rolled-back`, after the version `reached` ran.
An outcome the helper reports while the server runs on,
`up-to-date` where apt has nothing newer yet or a failure before the restart,
is taken at the next read of this route or at the next update started;
one that comes with a restart, at that start.
An entry the helper reports no outcome for stays open.
`backup` is the uuid of the server's backup the update took first (`POST`),
`backup_skipped` why it took none:
`asked` (`no_backup`, Update without a backup) or `no_key`;
both are absent for an update from outside Massimo.
The log keeps an update's lines for a month only.
`backup`, outside the history, is the backup an update takes first,
absent without a store or with one opened read-only:
`state` `ready`, where it takes one;
`no_key`, where no key is set and an update goes on without one;
or `failed`, where the last update's backup failed,
and no update has started since, with its `error`, its `code` and `params`
where it has them, and `at`;
the code is the server's own where the error is (`update_no_local_target`,
a server backup's as in "Error codes"),
else its cause's;
the server keeps that in memory,
and after a restart the next update tries again.
`starting` is an update being started, until the helper is asked:
`step` `backup` while the server's backup runs,
the `version` it asks for and `since`; `can_update` is false meanwhile.
`start_error` is the last start that failed before the helper was asked,
its backup's among them,
with its `error`, its `code` and `params` where it has them, and `at`,
until an update starts:
`update_backup_failed` or `update_backup_no_local_target` for its backup,
and for a helper that could not be asked or started the code of the cause,
`update_job_object` among them.

### POST /api/v1/update

Asks the update helper to install the newest release on the channel:
the server writes the channel into its request file,
having stored it as `update.channel` first where the release is of another
flavour and neither the variable nor the setting names a channel,
so that a box on `beta` stays on it after installing a stable release;
and the helper (started by `massimo-update.path` as root on Linux,
by launchd's `ch.metaworx.massimo-update` on macOS,
by the server itself as a detached process on Windows;
see [docs/admin/updates.md](admin/updates.md)) downloads and verifies the release,
test-runs it, replaces the binary,
restarts the server and rolls back if the new version does not answer `/healthz`.
Where `manager` is `apt`,
the Debian package's helper runs apt for the massimo source instead,
having pointed the source at the channel's suite where it names another (and
back where apt cannot fetch that suite), the package restarts the server,
and nothing is rolled back:
the helper's last run names the way back (docs/install/debian.md,
"Debian package").
Where it is `brew`, the server starts a helper as its own user that runs
`brew upgrade` and restarts the job (docs/install/macos.md, "Homebrew").
The request names no version and no file,
so the most the API can do is install the newest signed release,
or what the box's package source has of it (`latest`).
Answers `202` with `{"ok":true,"requested":"v…", "channel":"…"}`;
follow the progress with GET.
Where the server takes a backup first, the `202` comes at once with `starting`,
GET's while the backup runs:
the backup and the request then run on a context of their own,
which a client that gives up does not end, within 30 minutes,
the wait for a backup job that runs included.

Before it asks the helper, the server takes a backup of itself (docs/store.md,
"Server backups"):
to its local targets alone, trigger `before-update`,
pinned for 30 days, as the server and with no backup capability,
after a scheduled backup that runs;
its uuid goes into the history's entry and the `update` line of the log.
The night's update and `PUT /api/v1/update/answer`'s `now` take it too.
Without a key the update goes on, and its line says `no_key`.
A backup that fails stops the update before the request:
an `update` line at `error`, GET's `backup` says `failed` and `start_error` why;
the night's try for that night is spent.
A new backup before an update takes the pin of an earlier one no update used,
made by the version that runs and named by no entry of the history,
so that tries in a row keep one pinned.
`{"no_backup": true}` (Update without a backup) starts it without one,
for any holder of `update`, audited as `update.no_backup`.

A server without users (see "Authentication") answers `403` (`update_open`)
even though its other routes are open:
nobody unauthenticated replaces the binary.
Once there are users, it needs the capability `update`;
a `MASSIMO_API_TOKEN` is then an owner's key and holds it.
A server without a store takes its one API token,
and answers `403` where it has none.
`403` also when no helper is configured (`server run -update-request`),
and with GET's `blocked` as the error wherever that names a reason;
`409` when already up to date,
when the channel has no release, while an update is running (on Windows also
in the moment between the start of the helper and its first status) or being started,
when the package source has the release not yet, or while it is held;
`500` when the helper could not be asked, its request not written,
or, on Windows and under brew, could not be started (the request is withdrawn),
with the cause's code where the server knows it,
where no backup ran first; after one, GET's `start_error` says it;
`502` when GitHub or the package source could not be asked,
why as the refusal's `reason`, with its cause's code where the server knows it.

### POST /api/v1/update/backup

The backup `POST /api/v1/update` takes first, alone, for a holder of `update`:
`massimo update` by hand asks a running server for it,
then installs the release itself.
`{"to": "v0.17.0"}` names the version the update installs,
another than the one that runs (`400` without one, `409` for the running one),
and a new backup takes the pin of an earlier one no update used,
as `POST /api/v1/update`'s does.
Answers `201` with the backup and its steps,
as `POST /api/v1/server-backups` does,
and `200` with `{"skipped": "no_key"}` where no key is set,
which lets the update go on;
a failure as `POST /api/v1/update`'s backup fails, `500` or `409`,
which stops it; `503` without a store or with one opened read-only.
Audited as `update.backup`; the job writes its own `server_backup` lines.

### PUT /api/v1/update/answer

The box's answer to the automatic update's question (`auto.ask` of GET),
for a holder of `update`:

```json
{"version": "v0.1.0-alpha.10", "answer": "tonight"}
```

`version` is the one asked about, `latest` of GET; another is `409`.
`now` starts the update at once, as `POST /api/v1/update` does,
with its answers, and keeps nothing.
`tonight` ends the question for the version, which the night installs
as it would unanswered;
`skip` holds the version back from the night, and the question with it,
until a newer release is out.
Both need automatic updates at night (`409` while `update.auto` is `off`),
are kept in the setting `update.answer`, one answer for the box,
and answer `200` with what GET answers.
Audited as `update.answer`, a change line in the log:
every page reads the versions again at it, so that the question goes everywhere.

### GET /api/v1/restart, POST /api/v1/restart

`GET` says whether this caller's `POST` would restart the server now,
and who starts it again:
`{"available": true, "by": "systemd"}`,
or `{"available": false, "blocked": "<why>"}`;
`pending`, where there is any,
names the settings of the settings file that changed since the start
and apply only at the next one,
such as `["MASSIMO_TLS", "MASSIMO_LISTEN"]`: names, never values;
`file` is the settings file `serve` reads and `read_at` when it last read it,
at the start or since,
also where the file did not parse, or was there but could not be read.
`refused`, where there is any,
is what that read found the next start refuses, in the start's order,
as the log's `settings_read` says it (POST /api/v1/reload):

```json
{"available": true, "by": "systemd", "pending": ["MASSIMO_HSTS"], "refused": [
  {"settings": ["MASSIMO_HSTS"], "error": "-hsts or MASSIMO_HSTS \"-1\": want a number of days, 0 or more",
   "code": "start_hsts_bad", "params": {"variable": "MASSIMO_HSTS", "value": "-1"}}
]}
```

each with `settings`, the settings that changed since the start
and that the refusing check reads, by name,
such as `MASSIMO_TLS`, changed from acme,
for the `MASSIMO_TLS_HTTP` the start took beside it,
also one that `pending` does not list,
`MASSIMO_REBOOT`, which applies at once,
or `MASSIMO_CUBE_SN`, which it never lists,
and `error`, the start's own text,
which may quote a value,
a secret's (the path of `MASSIMO_TLS_KEY`) named by its variable;
without `settings` for the file itself,
one that does not parse or is there but cannot be read,
its error naming the file and the line by its number, never the line,
and its `code`, where the file's text is refused,
`settings_file_not_key_value`,
`settings_file_encoding` or `settings_file_line_too_long`.
Where the server knows the refusal's kind,
`code` and `params` say it ("Error codes"),
and no secret's value is among the params either.
A read that finds nothing refused clears it,
and the start has none, since it would have refused it.
It blocks nothing: the restart is offered all the same,
and so are an update and a reboot.
A holder of `update` or of `reboot` reads it as one of `restart` does,
since each includes `restart` ("Authentication").
`by` is `systemd`, `launchd` (also Homebrew's job), `windows`
(the Windows service manager) or `exit` (`server run -restart exit`:
whatever runs the server, told by the exit status).

`POST` restarts the server.
It stops as on SIGTERM once this request is answered and its audit row written,
and exits with status 75,
which systemd, launchd and Homebrew answer with a start;
a Windows service runs `massimo restart` instead,
which stops and starts the service through the service manager.
Answers `202` with `{"ok": true, "by": "systemd"}`;
`GET /healthz` then reports a new `started_at` once the server is back.
Sends nothing to a Cube, and a retry with the same `Idempotency-Key`
is answered with the first `202` rather than restarting again.

An open server, with no users or without a token (see "Authentication"),
takes the `POST` only from the box itself:
a loopback peer with no `X-Forwarded-For`, `X-Real-IP` or `Forwarded` header,
so that nobody on the LAN, and no client of a reverse proxy on the box,
can restart it;
anyone else gets `403` with the reason.
A new box started from a backup restarts after its restore all the same ("Server backups",
"A new box from a backup"), since its users came with it.
`403` also without the capability `restart`;
`409` when no service manager would start the server again (`serve` in a terminal,
`-restart off`,
or on Windows a job object that would end `massimo service restart` with it),
while a restart is under way,
or while an update runs, which restarts the server itself;
`500` when the restart could not be started (on Windows, the helper).

### POST /api/v1/reload

Reads the settings file again at once, as SIGHUP does on Unix:
`MASSIMO_API_TOKEN` applies at once unless `-token` was given,
and so does the reboot's switch, `MASSIMO_REBOOT`,
unless `-allow-reboot` was given;
every other setting that changed applies at the next start;
the log file is rotated, where `serve` writes one (`-log`),
and the store is checkpointed, whatever the read finds.
`serve` also reads the file by itself within seconds of a change,
so this is for not waiting, and for systems without SIGHUP.
Needs the capability `restart`, and answers what it found:

```json
{"changed": ["MASSIMO_LISTEN"], "pending": ["MASSIMO_LISTEN"], "refused": [], "read_at": "2026-11-08T19:52:00Z"}
```

`changed` names the variables this read changed, `pending` those that now
differ from the start and wait for the next one; names, never values.
A setting the next start would refuse is not refused here:
`refused` says it, as GET /api/v1/restart does from then on,
each with its settings and the start's own text,
and its code and params where it has them, `[]` for none;
the log's `settings_read` (under GET /api/v1/cubes/{sn}/events) is then at `warn`,
its `error` those texts after "the next start refuses: ", joined by "; ",
and a reboot's switch the start would refuse is off.
A note on the file, a line the read set aside, is no refusal:
`refused` does not name it,
and the log's `settings_read` is at `warn` with it after "the settings file: ",
after the refusals where both stand.
It sends nothing to a Cube,
and is an audit row (`server.reload`) but no command, so a retry is harmless.
`409` when the server reads no settings file,
`500` `settings_reload_failed` when the file could not be read,
with the error, and as its `reason` that error
with its own code and params where it has them,
after the rotation and the checkpoint:
nothing is applied, and what waits for the next start stays as it was,
and the log's `settings_read` is at `warn`
with the start's own error after "the next start refuses: "
for a file that does not parse, or is there but cannot be read,
which GET /api/v1/restart's `refused` then says, without a setting;
a missing one, which an editor may be replacing,
is a warning on the process's log alone.

### GET /api/v1/reboot, POST /api/v1/reboot, DELETE /api/v1/reboot

The reboot of the computer the server runs on, for the capability `reboot`,
which no default role but `owner` has:
restarting the server is not rebooting a computer that may run other services.
It needs the owner's switch, `MASSIMO_REBOOT=on` in the settings file
or `server run -allow-reboot` (docs/admin/server.md,
"Restart, reboot and reload"),
and on Linux and macOS the root helper that `massimo service install -reboot-helper`
installs (docs/admin/updates.md, "Rebooting from the web UI");
the Windows service reboots by itself.
`serve` in a terminal, in Docker, as Homebrew's service
or on Linux without systemd does not reboot.

`GET` says whether this caller's `POST` would reboot the computer now,
and who does:
`{"available": true, "by": "systemd"}`,
or `{"available": false, "by": "systemd", "blocked": "<why>"}`;
`at`, while a reboot waits or has begun, is when it is asked for,
`begun` is `true` once the delay is over and the helper was asked,
and `error` says why the last one failed.
`by` is `systemd` or `launchd`, their root helper,
or `windows`, the service itself.
The reasons come in this order:
the server cannot reboot its computer at all,
the switch is off,
the helper is not installed,
a reboot has begun or waits,
a restart is under way,
an update is running.

`POST` with `{"delay": 60}` asks for the reboot after that many seconds,
0 to 3600, 60 when the body names none,
and answers `202` with `{"ok": true, "by": "systemd", "at": "2026-11-08T15:20:00Z"}`.
The server waits the delay itself:
a reboot that waits ends with the server, and `DELETE` takes it back.
Then on Linux and macOS it writes `/var/lib/massimo/reboot-request`,
which starts the root helper (`massimo-reboot.path`,
`ch.metaworx.massimo-reboot`);
the helper removes it and reboots,
and reads nothing the server's user can write.
A request the helper has not taken within 30 s is removed,
and `GET` reports it as the `error`;
so it does when the server still runs two minutes after the helper took it,
since the system stops the server within seconds of a reboot;
the next reboot may then be asked for.
The Windows service runs `shutdown.exe /r` instead.
The system stops the server as at every shutdown;
`GET /healthz` reports a new `started_at` once the computer is back.
It sends nothing to a Cube, and a retry with the same `Idempotency-Key`
is answered with the first `202`.
While a reboot waits the restart is refused,
and switching the reboot off takes it back.

`DELETE` takes back a reboot that waits: `200` with `{"ok": true}`,
`409` once it has begun or when none waits.

An open server takes the `POST` and the `DELETE` only from the box itself,
as the restart (above).
`400` for a delay outside 0 to 3600 seconds;
`403` without the capability `reboot`;
`409` with the reason `GET` gives.
Both are audit rows, `server.reboot` and `server.reboot.cancel`.

### GET /api/v1/store, GET /api/v1/config

What `massimo store info` and `massimo server settings` show, for the capability
`settings` (☰ → System info in the web UI).
`GET /api/v1/store` answers the store's file, its schema version, the
oldest that still reads it, the version this server is built for, the node
and tenant identities and the rows per table:

```json
{"file": "/var/lib/massimo/massimo.db", "schema": 7, "min_reader": 1, "binary": 7,
 "node": "…", "tenant": "…", "rows": {"audit": 412, "users": 5}}
```

`GET /api/v1/config` answers the version,
the settings file and whether it was found, the data directory,
the address `serve` listens on, its TLS mode,
the log level and every `MASSIMO_*` variable in effect with where it came from
(`environment` or the settings file,
with its lines where the file gives the name more than once:
`file, lines 3 and 4: the first wins`).
A key's, an IV's, a token's or a password's value never leaves the server:
such a variable has `"secret": true` and no `value`.
A name Massimo does not know has `"unknown": true`,
and `"secret": true` with no `value`,
since it may hold a secret under a name the rule misses,
such as `MASSIMO_API_TOKEN_OLD`.
`503` when the server has no store, or does not show its settings.

### Server backups

An upload, a pull, a restore and a backup key added or confirmed ask for the
password ("The password asked again"): each brings, or reads,
the users and their password records;
so does a retry that puts a failed copy on a local target again from another target,
none on a local target being there.

The server's own backups (docs/store.md, "Server backups"):
the whole store and the files beside it, encrypted for the owner's keys,
made once each night at `serverbackup.time` (`03:30` by default, the box's time;
`GET`/`PUT /api/v1/settings`) and copied to the targets that take them,
each target keeping them by its retention.
A backup is one file, the same on every target,
its copies the targets that hold it.
Nothing is made while no key is set.
Each update takes one first, to the local targets, pinned for 30 days,
under `update` and no backup capability (`POST /api/v1/update`).
`backup.server` makes, pushes and pulls; `backup.retry` sees the state and
retries what failed, and `backup.server` includes it.
The keys are the owner's alone.
Neither capability is an integration's, nor may a provider's role hold one.

`GET /api/v1/server-backups` (`backup.retry`) lists the backups, newest first,
each with its copies, and each target's state:

```json
{"backups": [{"uuid": "0193…", "time": "2026-11-27T02:30:00Z", "trigger": "scheduled",
  "state": "made", "size": 26717, "sha256": "8468…", "label": "", "version": "v0.18.0",
  "node": "SHA256:…", "this_box": true, "manifest": {"format": 1, …}, "pinned_until": null,
  "tries": 0, "next_try": null,
  "copies": [{"target": "0193…", "target_name": "local", "path": "massimo-20261127-023000-0193….zip",
    "full_path": "/var/lib/massimo/backups/massimo-20261127-023000-0193….zip",
    "state": "there", "pulled": false, "pushed_at": "…", "checked_at": null, "tries": 0, "next_try": null}]}],
 "targets": [{"uuid": "0193…", "name": "local", "kind": "local", "takes": "every", "enabled": true,
   "last_success": "…", "behind": false}],
 "keys": 1, "time": "03:30", "next_run": "2026-11-28T02:30:00Z"}
```

- A backup's `trigger` is `scheduled`, `manual`, `before-update`,
  `before-restore`, or `uploaded` for a file uploaded,
  whose manifest keeps the trigger it was made with.
  A backup that `failed` is a row too, with its `error`, `tries` and `next_try`.
  Its `error`, and a failed or missing copy's, have their `code` and `params`
  beside them where the server knows the error's kind ("Error codes"):
  one of its own,
  such as `server_backup_no_key` or `backup_copy_missing_at_scan`,
  or its cause's,
  such as `sign_in_refused` for a password a WebDAV server refuses,
  the English text its `detail`.
  One of no kind known has its text alone,
  as has one kept before schema 107.
- A copy is `there`, `failed` (a copy that did not go through, or that a check
  found changed) or `missing` (gone from the target at its scan).
  `pulled` is a copy put on the local target by hand, kept until it is deleted.
  `path` is the file's name on the target; a copy on a local target has its
  `full_path` on this box too, for a holder of `backup.server`,
  who sees the targets' fields, here and in a job's answer.
  To any other reader the `error` of the backup, of a local copy and of a
  job's step names no directory of the box, nor do its `params`:
  each absolute path in them is cut to its last element, `…/massimo-….zip`.
- A target is `behind` where its newest copy, or without one its creation,
  is older than two of its periods:
  a day where it takes `every` or `daily` backup, a week for `weekly`,
  a month for `monthly`.

`POST /api/v1/server-backups` makes one now, `{"label": "…", "target": "…"}`,
the label at most 100 characters in plain in the manifest,
the target a uuid or a name; without one it goes to every target that takes it,
or where none does to the local ones; `409` without a key.
Each answer of a job is
`{"backup": {…}, "steps": [{"step": "copy", "target": "local", "ok": true}, …]}`:
what it made, copied, pruned, scanned or checked.
A step that failed has its `error`,
and its `code` and `params` where it has them.
A copy that failed is in the backup's copies, and the answer is still `201`.

The schedule:

- A run missed while the server was down is made five minutes after its start.
- Each target takes every backup, or the first of each day,
  week (Monday to Sunday) or month of which it holds none, in the box's time.
- After each copy, the target keeps what its retention keeps,
  restic's forget policy:
  `{"last": N, "daily": D, "weekly": W, "monthly": M, "yearly": Y}`,
  the newest of each of the last D days that hold a copy, and so on;
  a pinned backup,
  a pulled copy and the target's newest are kept whatever it says,
  and a policy of zeros keeps everything.
  A new target keeps 7 days, 4 weeks and 6 months.
- A scheduled backup, or a copy of one,
  that fails is tried again after 5 minutes, 30 minutes and 2 hours,
  the backup in its row, a copy as the same file again.
  After the third retry it is a warning in the log,
  an alert there (`GET /api/v1/log/alerts`) until a later success on its target,
  and, once,
  a notification `server_backup_failed` to every user who holds `backup.retry`
  and `notifications`;
  then it waits for a retry by hand.
  A backup made by hand is not retried by itself: its failure is the answer,
  and a warning in the log.
  `POST …/server-backups/{id}/retry` (`backup.retry`) tries again at once
  what of a backup failed, as the schedule made it, and prunes no more than the
  schedule would; `409` where nothing of the backup failed,
  or for a backup made by hand that failed, which is made again by hand.
- A backup is a failed row until its first copy is there,
  so that a stop of the server in the middle of its copies leaves a backup to retry;
  `DELETE …/server-backups/{id}` removes one of which no target holds a copy.

The other routes of a backup, `backup.server`'s:

- `PUT …/server-backups/{id}/pin`, `{"pinned": true}`, keeps it from every
  retention until `{"pinned": false}`, or until `until`.
- `POST …/server-backups/{id}/check` reads each copy back whole,
  without the key: its size,
  the file's hash and the payload's against the signed manifest;
  `{"target": "…"}` checks one, `404` `backup_target_no_copy` where that
  target holds none.
  A copy not there is `missing`, its `error` "not on the target at its check".
- `GET …/server-backups/{id}/file` downloads it from a target that holds it,
  the local ones first, a `Range` answered;
  a request that may get the file's first byte reads the copy back first,
  its hash against the catalogue's,
  and answers `422` with its `backup_copy_*` code where it is not the file:
  all but a request of one byte range from an explicit byte above 0,
  `bytes=N-` or `bytes=N-M`, without `If-Range`:
  a download resumed, which is not checked again.
- `POST /api/v1/server-backups/key-file/settle` (`backup.server`) settles the
  warning that the key file, `identity.key`, is not in the server's backups,
  and answers `{"settled": true}` where one was open.
  The warning is the log's `key_file` line at warn,
  with an audit row `serverbackup.key_file_warning` of the system,
  raised once on each of four occasions (`first_start`, `first_config`,
  `option_gone`,
  `new_key`) of a server started without `-key-in-backups`
  (`MASSIMO_KEY_IN_BACKUPS=on`);
  a start with the option settles it as this route does,
  each writing the log's `key_file_ok` line;
  `POST /api/v1/log/alerts/{id}/settle` does not settle it.
  `GET /api/v1/server-backups` says in `key_file` whether this server was
  started with the option (`in_backups`) and whether the warning is open
  (`warning`, with its `occasion` and, as `note`,
  that any backup made before still holds the key file:
  the keys derived from it, the box's CA included,
  are known to whoever can open one,
  and a new key closes that (`massimo store new-key`);
  no `note` for a `new_key`).
- `POST /api/v1/server-backups/upload`, the file as the body (at most 8 GiB),
  takes a backup made elsewhere to the local target, pulled;
  `400` for a file that is no backup,
  `422` for one of a newer format or changed since it was made,
  and `422` `backup_copy_changed` for another file
  under the uuid of a backup the catalogue holds.
- `PUT …/server-backups/{id}/copies/{target}` pushes it to the target,
  a uuid or a name, from a copy that is there;
  `DELETE` removes the copy, the file included,
  and the backup goes from the catalogue with its last copy;
  `409` where the target keeps the file, such as an S3 bucket's object lock,
  the copy staying.
- `POST …/server-backups/{id}/copies/{target}/pull` fetches the target's copy
  to the local target, where it stays until it is deleted.

The targets, `backup.server`'s:
`GET /api/v1/server-backup-targets/kinds` names the kinds this server knows,
with the fields of each one's form,
the web UI's texts `serverbackup.field.<kind>.<key>`:

```json
[{"name": "local", "fields": [{"key": "path", "type": "path", "required": false, "default": "backups"}]}]
```

A field's `type` is `text`, `number`, `path` (a directory of this box,
relative to the data directory), `secret`, `bool` or `choice` (with `choices`);
`secret` names the kind's secret field, given apart and kept sealed,
and `makes_secret` marks a kind whose secret the server makes itself (`sftp`'s key).
A field's `warn`, where it has one,
is a pattern in the syntax RE2 and JavaScript share,
of the values the card warns of beside the field,
with the text `serverbackup.warn.<kind>.<key>`; it refuses nothing.
A field's `where`, where it has one,
says how it tells where the kind's secret goes: `url`, a URL by its scheme,
host and port (`https` and its port where it names none); `value`,
the value itself; `domain`, the `DOMAIN\` part of a user given as `DOMAIN\user`,
else the part after its last `@`, in lower case (`user@domain`).
WebDAV's `url` and Nextcloud's `server` have `url`,
SMB's `host`, `port` and `domain` have `value` and its `user` has `domain`.
The kind `webdav` takes `url`, `user` and the secret `password`,
its `url` warned of where it is plain `http:` (`^[Hh][Tt][Tt][Pp]:`),
since the password then travels in clear (docs/store.md, "WebDAV").
The kind `nextcloud` takes `server` (`https://cloud.example.com`), `user`,
`folder` (`Massimo` where left out) and the secret `password`, an app password,
its URL `<server>/remote.php/dav/files/<user>/<folder>/`,
its `server` warned of as WebDAV's `url` is (docs/store.md, "Nextcloud").
A WebDAV `url` or a Nextcloud `server` that makes no URL is refused as the target
is added or changed (`backup_target_settings_bad`, its reason with an example).
`POST /api/v1/server-backup-targets` adds one,
`{"name": "NAS", "kind": "local", "config": {"path": "/mnt/nas/massimo"},
"secret": "…", "takes": "daily", "retention": {"daily": 7, "weekly": 4},
"enabled": true}`,
a name unique without regard to case (`409`), and scans it at once:
`{"target": {…}, "found": 2, "skipped": ["notes.zip"]}`, the backups it holds
added to the catalogue by their manifests, read without the key,
a file of a backup whose hash the catalogue knows read whole
(not where it is that copy's file there already),
one that is not that file kept as no copy there
and one that does not read among `skipped`;
or `scan_error`, with `scan_error_code` and `scan_error_params`,
where it could not be scanned.
`PUT …/server-backup-targets/{uuid}` changes what it is given,
`secret` replaced, `""` removing it, left out kept;
a change to `config` that gives a field of a `where` another place
would send the secret elsewhere, so the secret comes again with it,
or the change is refused with `400` (`backup_target_secret_again`,
naming the fields);
another change keeps the secret where it goes,
and so does any change of an S3 target, whose secret key signs and is never sent
(docs/store.md, "The catalogue");
`DELETE` removes the target and its copies from the catalogue,
the files staying; `POST …/{uuid}/test` reaches and writes to it,
`{"ok": false, "error": "…", "code": "…", "params": {…}}` where not.
A target's list (`GET /api/v1/server-backup-targets`) shows its fields,
never its secret, but whether it has one (`has_secret`)
and whether that does not open (`secret_lost`), to be entered again.
Where no target exists, the first backup makes `local`,
`backups/` in the data directory.

An SFTP target, `sftp` (`host`, `port` 22, `user`, `path`, `host_key`),
takes no secret: the server makes its key, an Ed25519 pair, when it is added,
and `PUT` with `"secret": ""` makes a new one.
The target shows the key's public line as `public_key`,
`ssh-ed25519 AAAA… massimo-server-backup`,
for the user's `authorized_keys` on the host.
Until `host_key` is set, and while the host shows another key,
the server stops at the host's key, offering it nothing and writing nothing:
the add's scan and `POST …/{uuid}/test` answer `"host_key": "SHA256:…"`,
the host's, and `"pinned_host_key"`, the one confirmed,
where the host's changed.
The owner compares it with the host's own
(`ssh-keygen -lf /etc/ssh/ssh_host_ed25519_key.pub` there)
and confirms it with a `PUT` of the target's config, `host_key` set
to the fingerprint or to the host's key line.

The keys: `GET /api/v1/server-backup-keys` (`backup.server`) lists their public parts.
`POST /api/v1/server-backup-keys` (the owner's alone) takes
`{"label": "laptop", "recipient": "age1…"}`, a post-quantum `age1pq1…`,
a classic `age1…` or an `ssh-ed25519` line,
or `{"label": "safe", "make": "pq"}` (or `"classic"`), which makes a key and
answers it once, `{"key": {…, "pending": true, "expires_at": "…"},
"identity": "AGE-SECRET-KEY-…", "key_file": "# created: …"}`.
A label has at most 100 characters and no control character,
nor an invisible formatting one but the zero-width joiner of emoji (`400`,
`"code": "server_backup_key_label_bad"`).
An `ssh-ed25519` line pasted without a label is named by its comment,
a fingerprint among its words and the characters a label may not hold left out
(`SHA256:…`, `MD5:…`, or hex pairs such as `d6:e5:…:2f`),
which then stands in plain in every backup's manifest;
a comment of nothing else names nothing.
A key made encrypts nothing until `POST …/server-backup-keys/{uuid}/confirm`,
`{"last_six": "…"}`, gets the identity's last six characters,
without regard to case (`422` for others), within an hour, after which it goes.
It asks for the password as the add does ("The password asked again"),
since the key reads every later backup from then on.
The server keeps the public part and a hash of those six, never the identity,
and no audit row or command keeps either.
A box's keys are all post-quantum or all classic, as age requires:
another kind is `409` with `"code": "server_backup_key_mixed_kinds"`.
`PUT …/server-backup-keys/{uuid}` (the owner's alone), `{"label": "desk"}`,
names a key anew, pending or not, `""` for no label, and answers `{"key": {…}}`;
the backups made later carry the label in their manifests,
those made before the one they were made with,
and its change line says the label from and to.
`DELETE …/server-backup-keys/{uuid}` removes one;
backups made before stay encrypted for it.

The restore, the owner's alone, as the keys are (docs/store.md,
"Restore by scope"): each route takes the key in its body,
held in memory for the request alone, never written, and kept by no audit row,

```json
{"key_file": "# created: …\nAGE-SECRET-KEY-…", "scopes": ["users", "cube:KEQ0000000"],
 "take_identity": false, "env": false, "tls": false, "accounts_confirm": ""}
```

`accounts_confirm` is for a restricted backup alone, below.
`key_file` an age identity or an OpenSSH `ssh-ed25519` key without a passphrase;
`scopes` of `settings`, `users`, `integrations`, `units`,
`cubes` (every Cube of the backup), `cube:<serial>`, `apartments`, `history` and `all`;
`take_identity` the backup's node id and tenant id,
this box keeping its own without (the key file is no part of it:
it comes with `users`);
`identity_key` the text of `identity.key` of the box the backup is of,
for a backup that holds none, held in memory like `key_file`:
a restore of `users` takes the key file from the backup where it holds one,
from this box where its key file is the one the backup's record names,
else from `identity_key`,
and is `422` `server_restore_no_identity_key` without one;
the plan's `keys` says which,
the fingerprints of the box's keys before and after (`before`, `after`),
whether they `changes`, whether the key is another box's (`shared`,
decided by the keys' fingerprints: a key this box had before is not),
how many former keys of the backup's box the restore adds to this box's record
(`former_added`, only where the backup proves its record;
none that the record has already), and what that means (`effects`);
`env` the backup's env file where this server reads its own,
`tls` its TLS files where this server keeps its own,
each file replaced kept beside as `<name>.before-restore`,
but for the key of the server's own certificate, which is issued anew.
A key that does not open the backup is `422`,
and so is a backup whose store is newer than this server's: update first.

- `POST …/server-backups/{id}/restore/plan` answers what a restore would do
  and changes nothing, every scope where none is named: the backup (`uuid`,
  `time`, `trigger`, `label`, `version`, `schema`), its `identity` (`this_box`,
  `fingerprint`, its `node` id,
  and for another box's whether that box still `answers` on the network,
  `null` where not looked for),
  whether its store was `migrated` from an older schema,
  the `cubes` it holds (`serial`, `name`, `live` where this server has it),
  whether it holds an `env` file and how many `tls` files,
  and for each why this server could not put it in place,
  asked for or not (`env_refused`, `tls_refused`, empty where it could),
  the `files` the options would put in place (`role`, `to`),
  whether this server can `restart` itself (`available`, `by`, `blocked`),
  the `report` and, where the restore would be refused, why (`refused`),
  each of `refused`,
  `env_refused` and `tls_refused` with its `_code` and `_params`,
  and `restart.blocked` with `blocked_code` and `blocked_params`:
  what is missing,
  a place this server cannot write (the systemd unit keeps `/etc/massimo`
  read-only to it),
  or users and sign-in or the identity on a server that cannot restart itself.
- `POST …/server-backups/{id}/restore` writes the files beside their places,
  takes a pinned local backup, replaces the scopes whole in one transaction,
  renames the files into place,
  and restarts the server as `POST /api/v1/restart` does,
  also where a file failed after the commit: then `500`,
  with the answer and its `error`,
  `code` and `params` (`server_restore_files_failed`).
  What the server wrote between the backup taken first and the commit is in neither:
  the answer names both times, `before_backup_time` and `restored_at`.
  Users and sign-in, or the identity,
  are `409` on a server that cannot restart itself.
  The answer says so first,
  `{"restart": {"started": true, "by": "systemd"}, …}`,
  or why not (`blocked`, with `blocked_code` and `blocked_params`):
  the server is then to be restarted by hand,
  since it keeps `identity.key` and its node in memory.
  Where no restart follows a restore of TLS files,
  the server checks its own certificate before it answers,
  so that one of another box's CA is made again under its own;
  not where the restore took users and sign-in or the identity
  (a restart that did not start).
  It names the backup taken first (`before_backup`), the `report`, the `files`,
  and the `cubes` restored,
  each with the Cube backup the Cube restore could write onto it (`backup`;
  `POST /api/v1/cubes/{sn}/restore`, with its radio cost).
  `409` with `"code": "server_restore_missing"` where rows of other scopes the
  backup's rows name are missing here,
  `"server_restore_no_owner"` where users and sign-in would leave no owner,
  each with the `report`;
  and the codes of a restricted backup, below.
- `POST …/server-backups/{id}/check-key` opens the backup into a temporary
  directory and checks its store, `PRAGMA integrity_check`, changing nothing:
  `{"ok": true, "integrity": ["ok"], "this_box": true, "files": [{"name": "massimo.db", "role": "store"}, …], "backup": {…}}`.

The `report` gives, per scope and table, the rows `restored` from the backup,
of them those that `replaced` a live row,
the live rows the backup lacks (`removed`),
of them those `kept_removed` since a row outside the scopes names them;
the rows `missing`, each with its `table`, `uuid`,
`name` and the table that names it (`by`);
the references `cleared` and the rows `removed` with a row the restore removed;
and the sealed secrets that did not open (`secrets_lost`),
each to be entered again.

#### A backup older than an invalidation

Where this server removed every password or API key after the backup was made
(docs/store.md, "A backup older than an invalidation"),
the plan's and the answer's `report` hold `invalidated`,
with the time of each step whose credentials stay out:

```json
{"passwords": "2026-12-26T10:00:00Z", "keys": "2026-12-26T10:00:00Z",
 "addresses": "2026-12-26T10:00:00Z"}
```

`addresses` is there where every user was asked to confirm their address again
since: the backup's verified addresses come back to be confirmed
(of `users` alone, and of no restricted restore).

A password set on this server since the step stays
(docs/store.md, "A backup older than an invalidation").
Each member is absent where the backup's come back as ever,
and `invalidated` where all do.

#### A backup from before the box's key

A backup that names this box and is not signed with its current key,
as one made before `new-key`, is restored restricted
(docs/store.md, "A backup from before the box's key"):
nothing of it that lets someone in comes back.
Its plan says `restricted`, `identity_refused` (with `_code` and `_params`),
and the env file and the TLS files as refused (`env_refused`, `tls_refused`);
asked for, the three are `409` `server_restore_restricted`.
`users` adds the accounts and sign-in providers that are missing,
`integrations` the integrations that are missing,
both without anything to sign in with,
and `settings` changes only how long things are kept and when backups are made.
`units` is not restored: the box's units stay,
and each integration sends its own again;
asked for, the `report` names it in `left_out`
and the `scopes` of the plan and of the restore do not.
Asked for alone it is refused, `409` `server_restore_units_only`,
and nothing is changed.
The `report` then has `accounts_only`:

```json
{"accounts": [{"name": "bob", "display_name": "Bob", "role": "viewer", "role_name": "", "disabled": false}],
 "providers": [{"key": "example", "name": "Example", "issuer": "https://id.example.invalid", "client_id": "massimo",
                "scopes": "openid email profile", "auto_domains": [], "groups_claim": "groups", "allowed_groups": []}],
 "roles": [],
 "integrations": [{"name": "Home", "kind": "homeassistant", "url": "https://ha.example.invalid",
                   "instance_id": "0123456789abcdef", "app_version": "1.0", "users": ["Home"]}],
 "hash": "…"}
```

`role` and `role_name` are of the role the account gets on this server,
`new_role` one that comes with it, without capabilities.
A restore of `users` or `integrations` is `409` `server_restore_accounts_unconfirmed`
without `accounts_confirm`, the `hash` of the list its plan showed,
and `server_restore_accounts_changed` where the list is another now;
`server_restore_accounts_no_users` where the server has no user
and the accounts would be its only ones, without a password.
`server_restore_accounts_role` refuses `users`, in the plan too,
where a role the backup would add is one this server holds under another role key.

#### A new box from a backup

A new box starts from another box's backup while it is open,
before its first regular user ("Authentication"):
whoever may make that user may instead hand it a backup and its key,
and the server takes every scope of it and restarts, with the backup's users.
The routes of `/api/v1/setup/backup…` answer in that window alone,
every caller of the local network as every route of an open server;
once a regular user exists they are `401` without a session,
`403` for a user who is not the owner, and `409` for the owner,
who restores from the routes above.
The OpenAPI file gives them `x-capability: owner` for that.
Since no backup of the box is taken first,
they answer only while its store holds no configured Cube, room or integration,
and are `409` otherwise, naming what it holds:
a server kept open on purpose, or one whose only users are an integration's,
may hold them; `GET /api/v1/me` says `new_box` where they answer.

- `POST /api/v1/setup/backup`, the file as the body (at most 8 GiB),
  hands the server the backup, `400` for a file that is no backup,
  `422` for one of a newer format or changed since it was made.
  It waits in a temporary directory of the data directory, one at a time,
  for at most an hour:
  another backup handed replaces it, the restore removes it,
  and so do the first owner made, a later request of these routes
  once the hour has passed, and the server's next start;
  a second upload while one is received is `409`.
  The answer is its manifest, read without the key,
  `{"backup": {"uuid": "0193…", "time": "…", "trigger": "scheduled", "version": "v0.18.0", "schema": 100, "newer": false, "fingerprint": "SHA256:…", "size": 26717, "counts": {"users": 3, "cubes": 1, …}, "files": {"env": true, "tls": 2}, "recipients": [{"label": "laptop", "fingerprint": "…"}]}}`, `newer` where its store is of a newer schema than this server's, which takes it once updated.
- `POST /api/v1/setup/backup/list`,
  `{"kind": "webdav", "config": {"url": "https://…", "user": "…"}, "secret": "…"}`,
  lists the backups on that target,
  which is used for the request alone and stored nowhere:
  `{"backups": [{…, "name": "massimo-20261127-023000-0193….zip"}], "skipped": 1}`,
  found by their manifests, the newest first,
  `skipped` counting the files that are no backup.
  A kind whose `makes_secret` is set, `sftp`, is `400`:
  it signs in with the old box's key, which only that box's backup holds;
  download the backup from it and hand the file.
  The restore of the settings brings the old box's targets back.
- `POST /api/v1/setup/backup/fetch`, the same with `"name"`,
  a file the list names, fetches that backup and holds it as an upload;
  `404` for a name it does not list.
- `POST /api/v1/setup/backup/plan`,
  `{"backup": "0193…", "key_file": "…", "identity_key": "…", "take_identity": false, "env": false, "tls": false}`,
  answers as `POST …/server-backups/{id}/restore/plan` does, for every scope,
  its `keys` too, and changes nothing;
  `identity_key` is the text of the key file of a backup that holds none
  (as for the restore of a server that has users);
  `backup` is the uuid the upload or the fetch answered,
  so that the plan and the restore are of the backup planned:
  another handed since is `409`;
  `404` where no backup was handed or the one handed waited more than an hour.
  A backup without an enabled regular owner is refused (`refused`):
  its restore would leave the box open, to be restored and restarted again,
  or closed with nobody to sign in as its owner.
- `POST /api/v1/setup/backup/restore`, the same body,
  restores every scope without a backup first,
  since the box has nothing to keep, and restarts the server,
  answering as `POST …/server-backups/{id}/restore` does.
  The store counts its regular users, and what it holds, again in the restore's
  own transaction: a first owner made meanwhile by another request stays,
  and the restore is `409`; a backup without an enabled regular owner is `409`
  with `"code": "server_restore_no_owner"`, nothing changed and no restart.
  The restart, which the restore of users and sign-in needs,
  is started from the local network too,
  though an open server otherwise restarts only from the box itself
  (`POST /api/v1/restart`);
  a server that cannot restart itself is refused with `409` before anything is done:
  stop it and run `massimo server restore` on the box.

The key is held in memory for the request alone, never written,
and kept by no audit row, nor is a target's secret.
After the restart the server has the backup's users,
and a client signs in as on the old box: a password of version 2 too,
since the key file, `identity.key`, came with the users.

## The LAN proxy

Besides the API, `massimo serve` answers as a Cube on TCP port 62910 and UDP discovery,
so that programs speaking the Cube protocol share the one connection the Cube allows.
See [proxy.md](proxy.md).

## Not in version 1

Creating an empty room, and ownership per Cube.
A room is made only together with a device:
by `room_name` of `PUT …/devices/{rf}`,
or of the `list` repair (`…/devices/{rf}/repair/list`)
for a room a device's C line names and the list lacks;
`massimo cube restore` or `POST …/restore` from an edited backup covers the rest in bulk.
