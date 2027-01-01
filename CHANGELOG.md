# Changelog

All notable changes to Massimo are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions
below 1.0.0 are pre-releases, tagged `vX.Y.Z-alpha.N` by
`make release-alpha` (`README.md`, "Versions"). A new feature starts
the next minor, a fix counts the suffix up.

## [Unreleased]

## [0.21.0-alpha.1] - 2027-01-01

### Added

- `GET /api/v1/cubes/{sn}/config`: the settings and week programmes of
  all rooms of a Cube in one answer.

- A settings run: `…/config/plan` and `…/config/run` send changes to
  many rooms of a Cube, one at a time under the radio budget, waiting
  by themselves; `DELETE` aborts.

- A settings run goes on after a restart or a crash of the server, ends
  where its starter may no longer send, and gives an automatic update
  its turn.

- A setpoint change of an RT or WT in the log now says who asked for
  it, and the user choice of the log finds it.

- API: one event stream for all Cubes, `GET /api/v1/events`.

- A settings run locks the settings of its Cube, and can be retried and
  undone, also after a restart.

- The log also says when a setpoint was changed by the week programme,
  a window, a boost or holiday that ran out, or at the device,
  and names the linked device whose week programme it follows.

- The log's API filters for setpoint changes (`setpoints=all` or
  `no_program`) and for one room (`room=<uid>`), a deleted room's too.

- The log has a view of the setpoint changes of one room or device,
  each with from, to and who or what made it.

- "Setpoint changes" in the ⋯ of a room, an RT and a WT lists the last
  changes with who or what made them, and "More …" opens them all.

- Maintenance mode: `massimo maintenance on|off|status` shuts the
  API and keeps the Cubes; a maintenance key and, from the box itself,
  the settings file's key still get in.

- Maintenance mode closes the Cube proxies and discovery
  (`-proxies keep` leaves them) and ends the event streams but a
  maintenance key's; the Cubes stay connected.

- The page shows maintenance mode on one card that takes the
  maintenance key, with a banner and a switch-off for its session.

- `massimo user end-sessions|remove-passwords|end-keys -all` ends
  everybody's sessions, passwords and keys, with one-time codes for
  the owners; `user added -since` lists what was added.

- A restore from a backup made before all passwords or API keys were
  removed brings none back and keeps those set since; it says so.

- The House tile's ECO and COMFORT can be kept until each room's next
  switch point, then Auto; the panel names the rooms on holiday before
  a send ends their holiday.

- The app's connect page says that a server is in maintenance mode, and
  after all passwords were removed, the server backups' card warns that
  a backup made before restores none.

- An owner switches maintenance mode on from the page, with the password,
  optionally keeping the Cube proxies open; the maintenance key is
  shown once, with a button that enters with it.

- Maintenance can factory-reset a Cube: choose it, type its serial, and
  the page says whether the Cube accepted it (capability factory.reset).

- A restore of a Cube waits for the radio budget, goes on after a restart
  and can be aborted and retried. The page shows its progress to whoever
  may see it, and offers the backup from before.

- "Cubes loaded at once" on the Maintenance page: a page may read and
  follow one Cube at a time, one card open, which saves work on a small
  box such as a Raspberry Pi 1. Automatic picks that there, else all.

- The server on a phone gets maintenance mode, switched on and off
  on the app's card of it in App settings.

- ⌂ has a row with a button for each Cube's card and a list of all, and
  the cards can be put in your own order, on a card or in My settings.

- A page Week programmes (in ☰ and a Cube's ⋯) shows every room's week,
  and chooses days for one or many rooms, sent together after review.

- A page Room settings (in ☰ and a Cube's ⋯) shows all rooms' settings,
  and chooses values for one or many rooms, sent together after review.

### Changed

- The log in the store keeps the room of each line.

- The log keeps if a warning is settled. One a person settles stays past
  `log.keep_days`, but no failed sign-in, failed or unconfirmed command
  or proxy refusal. An older massimo needs `massimo store downgrade`.

- Badges in the head of a Cube, a device or a panel that do not fit
  beside the name go under ⋯ and end where it does.

- Mode (on the sign-in card too), Reading speed and "Shown in full"
  are sliding switches instead of lists: every option visible, one tap
  to choose.

- "Search again" in a lost Cube's ⋯ searches and connects at once.
  Whoever may add Cubes may also search for them; System settings → Cubes
  has the button.

- The web UI's types refuse a draft for a password field.

- More source comments name the plan of the toast, repair and clock
  decisions they cite.

- The install steps have pages of their own under docs/install/, one per
  platform, and the home page of the site links them there.

- The README is a short front page: the server, command line, settings
  and release pages are under docs/, and the settings texts name them.

- The LAN proxy limits each client address (radio up to 80 % duty cycle
  and 30 commands a minute, other lines delayed past a burst, at most 8
  connections), and Massimo sends its own radio commands no faster.

- A client of the LAN proxy can no longer factory-reset a Cube with a:
  unless a holder of the new factory.reset allows it for a short time,
  which the maintenance mode ends.

- Dependencies updated: age 1.4.0, x/crypto 0.62.0, sqlite 1.64.0,
  TypeScript 7.1.2, Biome 2.6.12, pages artifact 5.0.1, Gradle 9.9.4,
  biometric 1.4.0, core 1.20.0, fragment 1.9.2 and json 20261213.

- A guest no longer changes week programmes or settings, nor marks new
  batteries: the role `guest` loses `configure` if its set is unchanged.
  Who should keep it needs the role `operator` or one of your own.

- `massimo cube restore` restores through the server running on this
  computer and watches it. Without one, or for a Cube it does not manage,
  it needs `-direct`; `-dry-run` works without.

- Installing, the Debian package and updating have their own pages under
  `docs/`; `packaging/README.md` is now the maintainer's document.

- Messages of the web UI and of `install` and `update` that named
  `packaging/README.md` now name the page under `docs/` with the text.

- `massimo status`, `watch`, `backup`, `restore` and `netconfig` are now
  `massimo cube …` (`netconfig`: `cube network`), with `cube send`; the
  old names say so on standard error and are removed in 0.23.

- The command line page groups its commands and has flag tables made
  from the program; `-h` names every flag's value and shows `-addr` as
  optional.

- A Cube's card opened shows the rooms the page holds at once, and
  another Cube's problems are known at once too.

- ⌂ shows a card per Cube, with a line per room while closed, its mode
  and its own commands.

- A room's **Copy** shows a review with the radio cost first, then the
  server sends it: progress, Abort, Retry and Undo. While a Cube is sent
  to, its settings are locked in the page.

- Every documentation page of the site has a header and the documents
  beside or after its text; the new landing page says that eco buttons
  are shown and kept, not operated.

- The home page of the site says what Massimo is, in the README's words,
  and links each platform's install page; its old anchors still answer.

- A LAN proxy client's repeated failed commands are counted in one line
  of the log. The proxy itself now refuses its commands to radio address
  000000, which never reached the Cube, and logs that in its own line.

- Settings sent to several Cubes go one room at a time over all Cubes,
  so that the Cubes no longer disturb each other on the air.

- A Cube's card shows the disk of unsaved changes on the corner of the
  cube, where it takes no room.

### Removed

- The header chooses no Cube any more: Cube settings and the log choose
  their own, and everything else names the Cube of its card.

### Fixed

- An open alert stays in the list however much is logged after it, and a
  settled one leaves it: neither is looked for in the newest thousand
  lines any more. The list pages (`limit`, `before`, `more`) (API)

- A sign-in step begun before maintenance mode and answered from a
  maintenance session is refused before it sets a password
  or spends a code.

- `-h`, `--help` and `massimo help <command>` print each command's and
  subcommand's own usage on standard output and end with 0, `version -h`,
  `tls -h` and `maintenance off -h` among them.

- A setting or colour scheme changed in one tab of a browser shows in its
  other tabs of the same user at once, without loading them anew.

- The page behind an open dialog no longer scrolls.

### Security

- A password removed for everybody, or left out by a restore, no longer
  lets its user set a second factor up without the one-time code.

## [0.20.0-alpha.2] - 2026-12-26

### Added

- The move form and the put form offer "New room…" with a name, so a
  Cube with no rooms can take its first device.

### Changed

- The test plans and their reports stay in the repository and are no
  longer listed in the README or on the site.

### Fixed

- The app no longer offers the server on the phone to be added again,
  and **Open this phone's server** opens an entry of it saved under its
  network address before, which it could not.

- A stream, ticket or push refused because the store cannot be read is
  now logged as an error, as is a log line of an unknown level.

- The room checks report a room again once a setpoint is past its
  deadline, send nothing to it until that setpoint is shown or replaced,
  and drop their own command when the API is asked for a newer setpoint.

- On a box that starts before its clock is set, the ids of the log lines
  kept in memory no longer overlap the stored ones.

- A repair's and a restore's preview count 3 % of the radio budget for
  each wakeup, beside 1.25 % a radiogram.

- The log says an error came back "at the device's next report" only
  where it was that report, also with a busy server or after a restart.

- A Cube added or restored is recorded as changed by the user who did
  it, not by nobody or by whoever removed it.

- The hint on the Cubes found names the settings file of Windows and the
  Debian package, `install` claims no log rotation any more, and the
  app's page for a browser says the app is for Android.

- The help of `serve -announce` and the settings template name
  ☰ → Maintenance, where these settings are.

- `install -no-start` on Windows names `sc.exe`, which PowerShell runs;
  the settings file Homebrew installs no longer names a user or commands
  that a Mac with Homebrew does not have.

- `-purge`'s help and the package's hint say which data goes, errors and
  logs name `identity.key`, and the update units' comments the user
  `_massimo` and that apt follows the requested channel.

- **Older events** no longer moves the log's view where new lines came in
  while it was fetching.

- The line that a hiding of the failed sign-ins failed goes once a later
  one works.

- A proxy certificate's reading from before a sign-out no longer disturbs
  the next user's **System info**.

- A release's notes name the apt repository and the Homebrew formula.

- The API description names the budget's `max_memory_slots`.

- One thermostat that never takes a change of its settings, week
  programme or key lock no longer ends the checks that keep its room's
  thermostats on one setpoint.

- A server started before its network is up announces itself on the LAN
  once there is one, instead of not until its next start.

## [0.20.0-alpha.1] - 2026-12-25

### Added

- `app/core`, the server as a library for the apps, bound by gomobile
  into an `.aar` and an XCFramework (`make app-core-android`,
  `make app-core-ios`; `docs/app.md`).

- The server can run on an Android phone, off by default, in a second
  app, "Massimo Server", while the app is open or always; the app makes
  its owner (`docs/app.md`, "The server on the phone").

- Releases, devel and nightly builds publish Massimo Server for arm64
  (`massimo-server-android.apk`), and the F-Droid repositories and the
  site offer it beside the app (`packaging/README.md`).

- By the API, a device can be moved or added into a new room:
  `room_name` in `PUT …/devices/{rf}` makes the room with that name.

- The page and the app's connect page warn when the browser or
  WebView is too old for them, and name what is missing.

### Changed

- In the app, a new server is added over plain HTTP only where you type
  http:// in front of its address, and after a question.

- In the app, a server reached over plain HTTP has the badge "http" in
  place of "not private", also while it does not answer.

- In the app, a server found on the network shows its address on a line
  of its own, with Add at the right of the row.

- In the Android app, your password confirms a new server with its own
  CA, else its pasted link or fingerprint; a link adds one only where it
  proves which one is yours.

### Fixed

- A server started before its network is up announces itself on the LAN
  once there is one, instead of not until its next start.

- The app's connect page: an open question stays open and the focus
  stays put when the page draws itself again, unless its row moves.

- The warning that the store already serves the Cube at the plain
  address now names the stored Cube's address too.

- An update that cannot remove its old temporary file now says so,
  instead of "file exists".

- Two thermostats that differ can be made to match: the repair copies
  the other's settings, the week programme tab has **Make them match**.

- A temperature set on a room in a boost ends it in the mode from before
  the boost, where the server saw the boost begin: a room that was in
  Auto is back in Auto, not in Manual.

- A temperature set on a room in Auto keeps Auto, until the next switch
  point, not Manual; a write in Auto is confirmed by its temperature too.

- Restoring a backup no longer leaves out a setting that a change still
  on its way was about to alter, and a settings change made soon after a
  restore no longer puts the old values back.

- A settings change "not confirmed" no longer stays reported, with the
  room checks paused, after a repair or copy of other values the device
  took, nor a long day's rest after a shorter day replaced it.

## [0.19.0-alpha.2] - 2026-12-25

### Fixed

- The warning of a thermostat that differs from its room goes once the
  room's thermostats agree, after a repair too, and not while the room is
  only half written.

- Bringing a device into a room, or re-sending its configuration, no
  longer puts back a settings change still on its way, nor does a change
  made right after it undo what was sent.

## [0.19.0-alpha.1] - 2026-12-25

### Added

- System info shows how many processors the server uses and how many
  password checks it runs at once and lets wait (`cpus`,
  `password_slots`, `password_queue` of `/api/v1/system`).

- The Android app binds a kept login to a key of the phone's Keystore,
  holds that key's sessions, not the password's, and signs each request
  by the server's clock; a copy is refused off the phone (AP MobileApp).

- A room or a device can be woken up on demand, from the room's menu or
  the device's repairs, with the capability repair: its devices then
  listen for about a minute, so that what follows reaches them at once.

- A thermostat's clock is estimated at its programme's switch points: one
  off by clock_warn or clock_error is a warning in the log, on its row
  and tile and among its Cube's problems, with Set the clocks as remedy.

- A Cube's clock more than 5 minutes off the server's is a warning in the
  log and on its page; Set the clocks, with the capability cubes, gives
  the Cube and its devices the server's time, its radio cost shown first.

- Resetting a second factor gives a one-time code, good once for 7 days,
  which signs in beside the password and unlocks a running session
  (`massimo user totp <name> off|code`).

- A capability can need a second factor: what is marked stays off, and no
  API key is made, until a session has given one; Users shows who has or
  needs one, and whoever needs one is led to set it up or unlock.

- The binary includes `rsc.io/qr`'s QR encoder (BSD-3-Clause), for the
  second factor; System info's credits list it.

- A second factor: My profile turns it on with a QR code, a sign-in asks
  for its code or a recovery code, through a provider too if wished, and
  off takes password and code (`massimo user totp <name> off`).

- A new user, or one whose password is reset, can be given a one-time
  code in place of a password (`massimo user add|passwd <name> -code`);
  what needs a second factor stays off until the next code or a factor.

- `/api/v1/system` says whether the server's clock is synchronised
  (`clock_synced`, Linux).

- A server's settings in the app show its version and id in a tab Info,
  was Certificate; another server answering at its addresses is named as
  such, and taken on once its id is typed.

- Under `GODEBUG=fips140=only`, System info says that SHA-1 is used all
  the same, for authenticator codes and to look passwords up in the list
  of common ones (if enabled).

- The app's Store login asks in the server's own password dialog, eye and
  second factor's code included, and warns when the phone's clock differs
  from the server's by more than 30 seconds.

- The app copies a server's certificate fingerprint from its Info tab
  and from the sheet that asks whether to trust it, by a tap or an icon.

- A warning says that the key file is not in the server's backups, and
  that older backups hold it; -key-in-backups or a holder of
  backup.server settles it.

- A backup without a key file is restored with `-identity-key`, or with
  the key file a new box asks for; the plan says what the box's keys
  become.

- `massimo tls ca` writes the CA certificate; a browser that has it
  installed warns no more, also after a renewal. The CA signs server
  certificates for local names and the names you add only.

- My profile and the API's users (`password_changed_at`, store migration
  0203) say when the password was last changed; one set before this
  release has no date.

- `MASSIMO_LOCAL_NAMES` (`-local-names`) names what the box's own
  certificate holds in every `-tls` mode; `massimo tls ca -renew` narrows
  the CA to the current settings.

- The server signs an answer binding it to an address, for a later app
  (`POST /api/v1/server-proof`), under a certificate with no box names;
  `MASSIMO_PROXY_CERTS` puts a reverse proxy's certificate in the answer.

- The app trusts a server by its box's CA at every address: a new
  certificate asks nothing, and it is never reached with less; one with
  no CA reached over plain HTTP is marked "not private".

- Whoever may set a user's password may reset and prepare their second
  factor; the user is told, and a holder of audit alone settles the
  reset.

- A link, and its QR code, adds a server to the Android app with no
  fingerprint to compare, after asking: in System info, Server info and
  `massimo link`; behind a proxy, set `MASSIMO_PUBLIC_URL`.

- `massimo store new-key` gives the box a new key after a theft: new CA
  and push key, no passwords; apps and browsers follow; older backups
  add only what is missing, without passwords or keys, once confirmed.

- System info shows the box's CA and offers its certificate, `/ca.crt`,
  where browsers apply its name limit; [docs/ca.md](docs/ca.md) has the
  steps and what an installed CA can do.

- `MASSIMO_LAN_ADDRESSES` and `MASSIMO_PROXY_LAN_ADDRESS` name the
  box's and the proxy's addresses at home; the start refuses a value
  no other computer reaches (AP ServerTrust).

- While the server cannot be reached, the page in a browser offers to
  open the box at its home address, in a new tab (AP ServerTrust).

- The Android app keeps one page of a server with a public address and a
  pinned CA, at home and away, connecting to the box directly at home; a
  change sent again on the way runs once.

- My settings: Messages stay until closed, and Reading speed.

- The Android app reaches a server at the address of its reverse proxy at
  home, under the public name and certificate, where the server names it;
  also one whose key was only taken on trust (AP ServerTrust).

- "Open at home address" takes a browser's sign-in along: the page at
  home asks "Continue as <name>?" and the box moves the session there,
  ending the one it came from.

- The app's host, `app.massimo.metaworx.ch`, has its pages in
  `packaging/app-host/`: a home, the link's page, a privacy note and the
  file that lets Android open the link in the app.

- Every icon-only button shows a tooltip naming it, on hover, on
  keyboard focus and on a long press.

- Messages show as previews over a pile that counts them by kind and
  opens to show all; a swipe closes one, Clear all asks which kinds, and
  a "?" explains them.

- The app link takes its public address from the proxy's certificate
  files (`MASSIMO_PROXY_CERTS`) where they name one host and
  `MASSIMO_PUBLIC_URL` is not set; System info says why else.

- The app's list: a signed-in server's ⋯ offers the server's pages (Log,
  Cube settings, System settings, Maintenance, System info, Personal
  settings), each opening the server at that page.

- The app's list and a server's page in the app say "Update the app"
  where the server needs a newer app than the one in use.

- A second F-Droid repository, for testing, holds the nightly app,
  Massimo nightly, of every devel and nightly build; its address,
  `…/fdroid/rolling/repo`, is typed in full, and `/fdroid/` has its link.

- The log shows a sign-in that waits for its second step, and says how
  a sign-in's second factor passed.

- The Android app, once signed in at a server found on the LAN with no
  public address, asks whether to use the one public address its link
  lists when away from home; No is remembered (AP ServerTrust).

- A link's `ca` confirms the server's key: the app asks the public
  address for its signed answer, refuses another key, and pins this one
  with the link's other addresses (AP ServerTrust).

- A session taken over at the home address answers `401` `session_moved`,
  not `token_wrong`; its old page says so once on the sign-in card, with
  how to end the other sessions.

- A user's own password change can end the user's other sessions and
  API keys (`end_others`; a box, ticked, in My profile).

- In the app, the warning that the server cannot be reached offers the
  way back to the server list.

- The API's start of a sign-in carries `node_id` and `check`, by which an
  app can check the server with the password before it trusts it.

- A link that "Open at home address" made and the server refuses, such as
  one through a proxy with no ALPN, says why at once, and each refused
  handover leaves a line in the server's log.

### Changed

- A key held to addresses, or its session, used from another address
  is refused `401` `token_wrong` as an ended token is, no longer `403`
  `key_address_refused`; the key's view names the address (AP MobileApp).

- A binary from before this release opens the store only after
  `massimo store downgrade`, which drops the second factors.

- New API key and each role's Capabilities are folds, closed at first:
  the key just made still shows above the fold, and a role's changed
  set opens its fold by itself.

- Section titles in a card (Sessions and keys, Linked accounts, the
  notification groups, Appearance, the groups of the server backups) are
  one heading; Change password and Second factor (2FA) share one fold.

- The ⋯ menu button is filled with the grey of the section heads and
  outlined, so it reads as a button on a row, a card and a head.

- Building the Android app now needs Go: Gradle builds the parts of the
  web UI that the app bundles.

- A session's or key's row reads top down; its actions and a Cube
  backup's are in a ⋯ menu at the row's right end.

- A confirmation that warns or fails shows it by an amber or red mark,
  which a screen reader says too, and Enter now presses the action, which
  has the focus where Cancel had it.

- Confirmations float under the button that asked, which stays in place.
  Revoke, Forget key and removing a linked account, a colour scheme or an
  integration user's password now ask first.

- Menus and tips open below their button, and the page scrolls to show
  them whole; none opens upward any more.

- Add a user, Add a role, Add a provider and Look again are in a ⋯ menu
  in their card's head, where the ? was, which moves left of it; a form
  they open has the focus in its first field and gives it back to ⋯.

- A user's password is reset in a box of their ⋯ menu: the password, a
  code or Key only, which asks first and takes the second factor and any
  code too; Add a user offers it.

- A password field's eye and dice sit beside its input, the dice shows
  the password as the eye does, and the password box leads with "This
  change requires your authorization."

- A Cube restore's plan asks before it sends: its Send opens a warning
  that the Cube's settings become the backup's or the file's, and the
  commands go only once you answer it.

- A user's, a server backup target's and key's actions and the buttons of
  a device's row are in a ⋯ menu; a removed row or panel leaves the focus
  on a neighbour's ⋯.

- A Cube's actions, such as Pair a device, Reboot and Remove, are in a ⋯
  menu at the right end of its panel's head; its problems wrap under its
  name where they do not fit beside it.

- A linked account's, a notification device's and Appearance's buttons
  are in a ⋯ menu, Appearance's at its title row's end, in the "only on
  this device" column; a removed row's focus goes to the next ⋯ or title.

- Remove of a sign-in provider, Disable, Enable and Remove of a role and
  Revoke of an integration are in a ⋯ menu at the top right of its
  panel's head; Disabling a role that has users asks first.

- A room without a radiator or wall thermostat greys what needs one, on
  its card and in its settings, and a tap says why.

- In the app, the list's ☰ is the server page's menu; every ☰'s version
  row copies, the sign-in card's too.

- In the app, a server row shows its address under its name and ends in
  a ⋯ menu: Open as, Sign in another way…, Sign out, Forget login…, the
  settings at a tab and Remove server…, no longer in the settings.

- In the app, Servers, Add server and Settings are page links in the
  list's head and leave the ☰, and Back on Add server or Settings shows
  the first page: Servers once a server is saved, else Add server.

- A new password's repetition field hides while the eye shows the
  password, and comes back empty when the eye hides it again.

- In the app, a server's settings use the web page's fields and tabs;
  a field you changed says when what the app keeps of it changed
  meanwhile, with Take theirs.

- In the app, Sign out of all and Forget login… (formerly Turn off) ask
  first, and the list's questions float under the button that asked;
  Back closes them.

- A development build's version names the line it is built for
  (`0.19.0-0.dev-<n>-g<commit>`, not `0.18.0-alpha.2-<n>-g<commit>`),
  so that a development box is not offered an older line's alpha.

- Backups are signed by a key derived from identity.key; those signed
  by node.key before are still recognised as this box's.

- A restore that changes the box's key keeps every key file it replaces;
  one without a known key file is refused where sealed secrets come.

- One key file, identity.key, copied from opaque.key at the first start;
  node.key is no longer made, and a store with users and no key file
  refuses to start.

- Upgrade: backups hold no key file without -key-in-backups, but for the
  one taken before a restore changes the key; a restore of users on
  another box then needs -identity-key.

- With `-tls self-signed` the box's own CA signs the certificate, so in
  `/healthz` `self_signed` is `false` and `ca_fingerprint` is set.
  Browsers ask about it once more.

- The "Confirm with your password" dialog is modal without the browser's
  top layer, so that a password manager's icon and entries work in it;
  the page behind it stays blocked.

- After a rollback to an older release, an app that saved the server
  with `https://` and the box's certificate cannot reach one set to
  `-tls off`.

- A certificate of `-tls files` or `acme` is presented for its names
  alone; a connection by address gets the box's own, also where yours
  names it, so an app that pinned yours there asks again.

- Plain HTTP only from the box, MASSIMO_TRUSTED_PROXIES (name your
  proxy) and `-plain-http` callers; others get TLS on the same port.
  A plain `http://` address saved in the app needs `https://`.

- Result lines and the errors of dialogs and forms each have a ×: a
  success goes by itself after the time it takes to read it, an error
  stays until closed, in the error colour.

- `massimo install` keeps `MASSIMO_TLS_NAMES` with `-tls off` and
  `self-signed`, and moves its names into `MASSIMO_LOCAL_NAMES` with
  `files` and `acme`.

- The password asked again for a change that gives access stays good
  while you keep using it: 5 minutes idle, 30 at most from the password
  (AP SecondFactor v1.20, Block 30).

- A user's event streams carry the notifications of every Cube, so an
  open page shows those of a Cube it is not showing.

- A message stays as long as reading it takes, an error and a question
  until closed, a "Cube offline" until the Cube is back, and messages
  stack, each in its kind's colour.

- The "Confirm with your password" dialog keeps a wrong password, hidden
  and selected, so that it can be typed over or edited.

- In the app, Back on a server's page closes its open ☰, question or
  dialog first, and a Back that would leave the server asks for a second
  one (a toast)

- Titles look and read the same on every page: a card, a group and a
  small title each have one heading level, so a screen reader's list
  of headings is in order.

### Fixed

- The page itself refuses an empty current password and a new user's name
  of spaces, before anything is sent.

- Under `GODEBUG=fips140=only`, the secrets the store seals, such as a
  sign-in provider's client secret, are saved instead of refused.

- `massimo tls show` in the sign-in card and the app's trust sheet is
  drawn as code and copies itself (AP MobileApp v1.7, D194-D).

- A session's name taken from a long User-Agent is cut at a word and
  ends in "…"; the app's password sign-ins name theirs by its own label
  (AP MobileApp v1.7, D190-B).

- The app's provider sign-in names its session by the app's own label
  (AP MobileApp v1.7, D195-A).

- A request whose client has gone is logged at debug, not as an error
  (AP MobileApp v1.7, D189-A).

- In the app, with App settings or a server's settings and the ☰ open,
  Back closes the ☰, then the settings, and no longer leaves the app.

- An alert in the log is settled by a line logged after it, also when the
  server's clock was set back in between.

- A failed save of the settings or of the log's marks no longer stays
  on the message line once a later save of the same thing works.

- A sign-in that moves a stored password to the newer format no longer
  has the other sessions ask for the password again.

- The log no longer leaves out, in a page read in the first moments
  after the server starts, the events that came just before or at the
  start.

- A configuration change made while an earlier one is still on its way
  to the device no longer puts the earlier one's old values back.

- A setpoint, key lock, configuration or week programme answered as
  timed out is no longer sent minutes later: it is withdrawn
  (`docs/api-v1.md`, "Errors").

### Security

- You can only add to a role, or give an integration, capabilities you
  have yourself; before, `roles` was enough to add any of them.

- A disabled role, capability or integration's user is switched on again
  only by whoever has what that gives.

- A new password among the commonest, by Have I Been Pwned's Pwned
  Passwords, is refused; where the page cannot check, it asks first.
  serve's -common-passwords=off turns the list off, as System info says.

- A backup holds the `-tls self-signed` key only with `-key-in-backups`.
  Backups made before hold the old certificate's key:
  delete or re-encrypt them.

- A request through a reverse proxy no longer gets the box's certificate,
  with the names it holds, in `/healthz`.

## [0.18.1-alpha.1] - 2026-12-24

### Fixed

- The password box gives its field the focus as it is drawn, not a
  frame later, so a click elsewhere in the box keeps the focus.

- The F-Droid repository's address shows a page when a browser opens it,
  with a pointer to the repository's page, /fdroid/, and no longer a 404.

- In the app, a failed Save, Remove, Sign out, Turn off or Store login
  whose settings were closed or left meanwhile is said in a toast that
  names the server.

- In the app, the red line in a server's settings that says a Sign out,
  Turn off or Store login failed goes once a later success makes it
  untrue.

- A change of a user or a role made while another changes the same one,
  or the user's role, no longer stops the server from reading its store
  until the caller gives up.

- A server backup taken just after a change holds that change's line of
  the log.

- After a restore, one line of the log that names a command or a user
  the restore removed no longer takes the lines written with it away.

- The "?" of the Cube's Backup and restore and of Cube backups show one
  explanation; after one was pressed, the first press on the other did
  nothing visible.

- In the app, a slow Save or Remove no longer closes another server's
  settings opened meanwhile.

- In the app, a second tap on Sign out no longer signs a server out
  again while the first runs, and Sign out of all and a server's
  sign-out no longer overlap.

- In the app, the list of servers found no longer leaves rows behind,
  and a row's Add adds the server it shows, by the name last heard.

### Security

- A password entered before the password was changed no longer spares a
  session the next ask, so that such a session can neither make a key nor
  write over the new password unasked.

- A new API key, an integration's approval, or a key's new secret or
  life, whose session or key is revoked or ends before it is written is
  now refused.

- Confirming a server-backup key the server made now asks for the
  password, as adding one does; a script that confirms with an API key
  alone must now send a password proof.

- A sign-in begun with a password that is since changed or removed makes
  no session, and after a change its proofs and one's own password
  change begun with it are refused.

- A request whose body arrives late is checked again before it changes
  anything: a sign-in revoked, disabled or demoted meanwhile no longer
  adds users, sets passwords or gives roles.

## [0.18.0-alpha.4] - 2026-12-18

### Added

- The Android app installs and updates through F-Droid's app, from the
  project's own repository, https://massimo.metaworx.ch/fdroid/repo
  (`packaging/README.md`).

### Fixed

- On Windows, an update asked for twice in the same moment no longer
  fails with "The process cannot access the file".

### Security

- The address a reverse proxy serves the server at, which the
  announcement names, is taken only from a caller who holds `settings`:
  a proxy that passes a client's `Forwarded` header on no longer lets
  a viewer set it.

## [0.18.0-alpha.3] - 2026-12-14

### Added

- A database that stalls a sign-in is now logged: once at first, then
  once every 30 seconds with the number of sign-ins told to try again.

### Fixed

- A room's week programme that could not be read is no longer shown
  as a flat 17 °C week: it is not offered to Copy or sent, and the
  read's error is shown.

- The web UI no longer flashes the top bar's logo before the sign-in:
  it shows the Massimo mark until the session is known, and an error
  with Retry when the server does not answer.

- A stalled database no longer holds every sign-in: a sign-in that
  waits half a second for it is told to try again, so the others go on.

- A Raspberry Pi 1 uses far less memory after repeated wrong
  passwords: the server frees the memory of finished password
  checks before it starts the next ones.

- At 1100 px, in fonts with wider digits such as DejaVu Sans, a device
  row's values stay inside the tile and a holiday's label wraps, so
  the tile's tools stay level with AUTO.

- A setting of a thermostat saved while the page was still reading the
  device could afterwards be shown with its old value, such as the
  offset in the device list.

- A settings change made just before a session ended is no longer lost:
  the same user's next sign-in sends it unless it was changed since or
  is over 12 hours old, and a notice names what was not saved.

- A Cube restore no longer overwrites a rename, move or removal of a
  room or device made while it runs: it waits for one in progress, and
  such a change waits for the restore.

- A restore that moves a device to another room now sets the masters of
  the rooms it changes: no room keeps a master that is not in it, and a
  room with no radiator or wall thermostat gets none.

- A restore of users and sign-in from a backup without opaque.key is now
  refused before anything changes; it resealed every secret on the box
  with a key that was then lost.

- Android app: Store login asks for the password where the server asks
  for it first, then keeps the login; Cancel keeps nothing and says so
  in plain words, never the server's raw text.

- The repair that lists a device in its room no longer keeps it as the
  master of the room it leaves, and gives a room it enters without a
  master one; the other rooms' masters stay.

- A held connection to a Cube now lasts its whole hold: the read's
  timeout no longer ends it about half a minute after the loss.

- A room whose devices are all hidden keeps its `room_uid` and its
  virtual wall thermostat's settings: hiding it, or a start without
  `-show-hidden`, no longer gives it a new uid when it is shown again.

- The help text of `massimo` and of `-sn` no longer tells users to set
  MASSIMO_CUBE_KEY, _IV and <SN>_KEY, which are not read any more.

- The check of the Cube against its room list now also looks at a room
  with no radiator or wall thermostat: any master but none is warned
  of there, and the room's master repair sets none.

- CI: a failed GitHub listing in the rolling publish, the Homebrew
  job and the site build now fails the step, not read as "nothing".

### Security

- A restore by scope no longer brings back an API key revoked or rotated
  since the backup, nor a server backup key deleted since, and keeps the
  backup keys added since.

- A user keeps at most 16 push subscriptions: a new endpoint past that
  is refused (409, `push_subscriptions_full`), so that dead endpoints
  no longer hold the delivery slots.

- The first owner is now also told of server-backup keys and targets
  added while the server was open: later backups would be encrypted for,
  and sent to, whoever added them.

- `golang.org/x/net` v0.64.0 closes GO-2026-7051: excessive CPU use in
  the processing of internationalized domain names.

- A line without a newline, sent by a proxy client or by a host that
  answers as a Cube, no longer grows the server's memory without
  limit: lines over 64 KiB close the connection.

- An open server answers only its own addresses and names, behind a
  proxy too, so a web page cannot reach it by DNS rebinding; other
  names go into the new `MASSIMO_ALLOWED_HOSTS`.

- The sign-in and password-registration requests of the OPAQUE routes
  are refused past 8 KiB without being read, so that a body of
  gigabytes cannot exhaust the box's memory.

- A server backup's copy is checked against the catalogue before it is
  restored, downloaded, copied on, pulled or found by a scan, and an
  upload of a known backup with other content is refused.

- The Android app sends no session check or revoke code by itself over
  `http://`, and makes and sends no key there: the fingerprint login and
  Store login need an `https://` address, the home network too.

- The app takes an address discovery found for a saved server only at a
  tap, unless its pinned certificate proves it, never https to http;
  Add changes no listed server's address or pinned certificate.

## [0.18.0-alpha.2] - 2026-12-09

### Fixed

- A release run that was re-run many times no longer fails the apt,
  Homebrew and Android publish jobs with an HTTP 502 while they wait
  for the signing job.

## [0.18.0-alpha.1] - 2026-12-09

### Added

- `massimo fakecube -control`: `POST /reset` puts the fake back as it
  started and drops its clients, which read it anew, so that each UI
  test file starts from the recorded Cube (AP SteadyTests).

- A nightly CI run, UI soak, runs every web UI test three times in a
  shuffled order and lists the tests that failed once; it gates nothing
  (`GUIDELINES/project/CI.md`, section 2; AP SteadyTests).

- `massimo store keygen`, `inspect` and `decrypt` make a key for the
  server's backups, encrypted zips with a signed manifest, read one
  without the key and open one with it, saying which box made it.

- The server backs itself up each night, encrypted, onto its targets,
  each with its own retention, retries and alerts; `massimo store
  backups`, `backup`, `push` and `pull` reach them.

- An API key ends when unused for the days the owner sets under
  System settings → Users, off by default; a key may be kept from it,
  an integration's never, with the password.

- The server's backups go to a WebDAV folder too, such as Nextcloud's,
  each copy put by a temporary name and moved, plain http warned of.

- An SFTP target for the server's backups: the server makes its key,
  shown in the card to copy, and pins the host's key once the owner
  trusts its fingerprint there.

- The server's backups go to an SMB share too, on a NAS or a Windows
  computer, signed in with a user and password, with no share mounted
  on the box.

- `make target-test` tests the server backup's targets against Samba
  and MinIO in Docker, and CI runs it for a change to a target, a test
  skipped failing it (`tools/target-test/README.md`).

- The server's backups also go to an S3 bucket, of AWS, MinIO, B2, R2
  or another S3-compatible store, a copy that the bucket's lock refuses
  to delete kept rather than failed.

- Maintenance's new card Server backups lists the backups with their
  copies, deleting one no target holds, the targets and the owner's
  keys, a key made shown only once (docs/ui.md, "Maintenance").

- The owner restores a server backup by scope from its card, the API or
  `massimo store restore`, each scope replaced whole after a pinned
  backup, the key held in memory only while needed, and checks a backup.

- An API key may take an end date, at Create key or later on its row,
  an integration's key too; only who manages its user moves it later
  or removes it, and the key itself changes it with the password.

- API: `POST /api/v1/log/alerts/{id}/settle` settles, for everyone, a
  failed command, an unconfirmed write, a wall thermostat's mode reset
  and an alert nothing else settles; the alerts list seen ones and lines.

- New secret on an API key's row gives it a new secret, shown once, its
  id kept and its idle clock started again; what held the old one is
  refused; a kept key takes one only from who manages its user.

- Every update first takes a backup of the server, kept 30 days, and
  stops where it fails, unless started without one, which Software
  update offers then and `massimo update -no-backup` does.

- A new box starts from another box's backup in the first-owner card
  or by `massimo store restore`, the file uploaded or fetched from a
  target, the key held in memory alone; every scope, then a restart.

- The log shows its open alerts, ☰ counts the unseen and open ones in
  its one badge, 99+ above 99, Mark shown as seen marks the alerts
  shown, and Settle settles one that nothing else does.

- `POST /api/v1/tokens/revoke` ends a token by its revoke code, without
  the token, for an app that forgot it while its server did not answer
  (`docs/api-v1.md`); the store keeps each code's hash (migration 0100).

- The Android app ends a token it forgot while its server did not answer
  by its revoke code at the next contact, a removed server's wherever its
  node answers, for 90 days at most; the list says so (`docs/app.md`).

- The app's list has its ☰ in the header, with the app's version and
  Exit, Store login in a server's settings, pull down and Back, its
  servers by name across the page's width (docs/app.md, docs/ui.md).

- The Maintenance page's Limits card sets the stale thresholds, the
  window limits and the days the log, the audit and the finished
  commands are kept; a shorter time asks first.

- The server's backups go to a folder in a Nextcloud user's files too,
  given by the server's address, the user, the folder and an app
  password, its WebDAV URL made from them.

- `massimo serve -backup-catch-up=false` leaves a night's server backup
  missed while it was down to the next night, as the UI tests do.

- The web UI's clock, its minute and an open window's next time, can be
  held by the UI tests while they count what the page draws
  (`MassimoParts.clock`; AP SteadyTests).

- The page tells a person about failed sign-ins on their name,
  to confirm, hide or answer with a new password.

- An API key may be held to a list of addresses, which its sessions and
  the keys it makes keep; an integration's key to its request's address,
  where its approval says so.

- A key held to addresses may manage other users without the password:
  add them, set their passwords and give them roles.

- The audit names each key that attaching a new installation to an
  integration, or revoking the integration, revokes, in a row of its own.

- A user's list of keys shows when a key last took a new secret and, to
  the user and who manages it, who gave it and from which address.

- The owner renames a server backup key in its row, a pasted SSH line
  named by its comment where no label is typed, and Make a key offers
  only the kind the box's keys take (docs/ui.md, "Maintenance").

- A server backup's row shows its SHA-256 and holds its actions in a
  menu, each target a button in its copy's state whose menu shows the
  copy's file and SHA-256 and verifies that copy alone.

- A server backup target asks for its password again only where it
  would go to another server or domain, its Test, off until a change
  is saved, clears an old error, and its head says active when on.

### Changed

- `serve -poll 0` asks the Cubes for their device lists never, as
  `watch -poll 0` does, where it meant the default of 10 s; the setting
  `poll_interval` keeps its range of 10 s to 1 h (AP SteadyTests).

- `massimo fakecube` takes set group and remove group as the Cube does:
  a device put into a room names it in its C line, and a 0x23 naming
  another room flags the device (README.md).

- "Copied" stays inside the window at its edges, shows below what was
  copied at the window's top, over the header, and goes at a scroll.

- Maintenance's Cube backups replace System settings' Backup and restore,
  so the operator's role, which holds `backup`, no longer has System
  settings (docs/ui.md, "Maintenance").

- Every refusal and failed run the API answers or stores is said in the
  page's language by its `code` and `params`, its cause named where one
  is known, the restart's and the update's too (docs/api-v1.md).

- In the app a server's settings are in three sections, Connection,
  Login and Certificate, the certificate shown in place of its dialog,
  Save and Cancel off until a change (docs/app.md, docs/ui.md).

- The room checks read why they leave a room out in one place, which
  the tests wait on before a check, so that a test's ten minutes
  start when it says (AP SteadyTests).

- In the app a server's ☰ has App settings, This server's settings and
  Select server after Personal settings, without "…", between two
  rules; Sign out shows the app's list (docs/ui.md, docs/app.md).

- ☰'s version copies by its icon too, closes ☰ and says "Copied" at the
  window's foot, as the app's list does (docs/ui.md).

- My profile says a change that failed in the toast too, in red, as well
  as on the card's line (docs/ui.md).

- A new password typed twice has one eye for both fields; while the two
  differ, the second turns red and says so under it, and the form's own
  line no longer does (docs/ui.md).

- The sign-in card names its server above the title, each fact of its ⓘ
  with a copy icon; the first owner's card has `massimo user add` on a
  line of its own to copy (docs/ui.md).

- `make test` runs the tests with `MASSIMO_ENV_FILE=/dev/null`, as
  `make race` and `make test-armv6` do: no settings file of the
  checkout's is read (AP SteadyTests, docs/testing.md).

- The app's choice of a server's address tells its tests which answer it
  took first, so that they order the answers instead of timing them,
  which a loaded host overran (AP SteadyTests).

- The Rooms page, shown from another page, reads the rooms again, so that
  its tiles are fresh after time spent elsewhere.

- The Maintenance page's lists say the value they saved, and the line
  goes after a few seconds; their times read alike, and the Cube
  intervals offer their default first.

- Notifications need a capability of their own, `notifications`, which
  the update gives every role and integration that had `preferences`.

- The server's tests can hold a Cube queue's hold of its radio commands
  until they let it go, so that a test acts within it for as long as it
  needs (AP SteadyTests).

- An event stream's keep-alive question can be asked of every stream at
  once, which the tests of a stream's end do after their change rather
  than counting keep-alives every 30 ms (AP SteadyTests).

- `make ui-test` waits longer on a loaded host, as `go test` does, and
  says by how much in its first line; CI runs every wait of the tests at
  its own length.

- Local test runs (`make test`, `race`, `test-armv6`, `fuzz`, `ui-test`)
  run at nice 10, giving way to the machine's other work; `TEST_NICE`
  sets the level, 0 none, and CI runs them at normal priority.

- The emulator test's device log holds the radio's lines in every run,
  and its CI job's notes give the run times measured
  (`tools/app-emulator/README.md`).

- A configuration write that changes nothing is read back from the Cube
  once, no longer five times over six minutes (docs/api-v1.md).

- The update removes the push subscriptions an integration made for its
  users before it, and the integration's next subscription makes them
  anew.

### Fixed

- On Windows, `massimo store downgrade` of a kept binary whose run link
  cannot be removed names that link, where it said only "file exists".

- A move, a placement repair and a restore remove the group the
  device's C line names, and an add or a move wakes the device itself
  where its room's wakeup misses it (docs/cube-protocol.md).

- The API key shown once after Create key copies with a click, Enter
  or its copy icon, as every copyable text of the page does.

- An end date of 0001-01-01T00:00:00Z for a user is refused as a passed
  date, where it made the user without an end.

- A request the client gave up on is audited as a client that went away,
  not as "too many password checks at once", but on the password routes.

- The Android app keeps its sessions across dark mode and language, ends
  a session it held when its process ended, and sends no logout for a
  session the server ended itself, also after a restart (`docs/app.md`).

- In the app a server's page that fails to load shows the list, which
  says the server does not answer, and Show in My profile checks the
  server first (docs/app.md).

- With `-stale-after` given, a stale threshold set through the API
  no longer changes the value in effect: the flag decides, as the
  settings say.

- Android app: it loads no emoji font from Google Play services at its
  start, one of two ways Android ended it with that app's persistent
  process; the WebView's own fonts are the other (`app/README.md`).

- Android app: closing the list while it searches the LAN no longer holds
  the app up until Android ends it as not responding: the search's calls
  into the system are made off the main thread (`app/README.md`).

- The header's Cube choice, ☰, the sections menu, a room's MORE and the
  app's list's ☰ open at the arrow keys; in ☰ and the sections menu the
  arrow keys move between the entries.

- A shorter `commands.keep_days` removes the older finished commands at
  once, where it waited for the next command, up to an hour.

- A Cube that closes the connection, or a reconnect, while the server
  waits for its device list is dialled again at once rather than after
  the reply timeout of 10 s; commands waiting then fail at once.

- The app asks for the fingerprint at a return once it is resumed with
  the window's focus, no longer while the launcher is still on top,
  where it was dropped and left drawn, where touches reached nothing.

- The Android app no longer revokes by a check a session whose logout,
  its own or that of a sign-in replacing it, is on its way, which the
  server then refused; one whose logout failed goes at the next check.

- The Android app keeps the cover of a page asked at each return when
  the system's theme, language or font size changes while the app is
  hidden, and asks for the fingerprint at the return.

- The Android app no longer crashes when the list calls the app after
  opening a server: the channel is added once for each WebView.

- A notification for a user who may not be told it, an integration's
  user whose integration or maximum refuses it or a user past their end
  date, is no longer logged or handed to an app that embeds the server.

- The Android app's check of a session a sign-in replaced meanwhile no
  longer revokes keys with its token, says "signed out", wipes the new
  session's record or lists the old session's user for the new one.

- The app's Turn off no longer says a key was revoked where the server
  refused it, and asks at the next sign-in before it revokes a key that
  still works.

- A move, an add or a removal now leaves each room it touches with a
  master: the one it had if still a radiator or wall thermostat there,
  else its wall thermostat, else a radiator thermostat, else none.

- `massimo fakecube` clears the communication error of the devices an
  `r:` lists, as a Cube does, and keeps the failed radiogram's type.

### Security

- Revoking an API key also revokes the keys it made, and theirs, but
  never the settings file's key.

- A push subscription made through an integration for a Massimo user
  ends with that link, where it was still sent to after an unlink, a
  new link or the integration user's removal.

- Attaching a new installation to an integration revokes the old
  installation's keys, so that the new one collects its key.

- On the page, a request approved as an integration registered before
  keeps that integration's maximum instead of every capability.

- A push subscription made through an integration gets nothing while
  the integration's calls for that user would be refused.

- Setting the days the audit keeps needs the capability audit too,
  so that a holder of settings alone cannot clear the audit.

- A failed sign-in stays open until someone settles it by hand:
  a user admin, a guest manager for a guest, or the person named;
  a sign-in no longer clears it.

- A change that gives access, or to an API key, the idle limit or one's
  own sign-in, asks for the password 5 minutes after it was last given
  and at each change made with a pasted key; taking access away never.

## [0.17.1-alpha.1] - 2026-12-24

### Fixed

- In the app, a slow Save or Remove no longer closes another server's
  settings opened meanwhile, and their Open at start switch shows what
  was saved.

- In the app, the list of servers found no longer leaves rows behind,
  and a row's Add adds the server it shows, by the name last heard.

- In the app, a second tap on Sign out no longer signs a server out
  again while the first runs, and Sign out of all and a server's
  sign-out no longer overlap.

- In the app, a failed Save, Remove, Sign out or Turn off whose settings
  were closed meanwhile is said in a toast that names the server.

- In the app, the red line in a server's settings that says a Sign out or
  Turn off failed goes once the same action works for that server.

- A change of a user made while another changes that user's role no
  longer stops the server from reading its store until the caller
  gives up.

- The "?" of the Cube's Backup and restore and of Cube backups show one
  explanation; after one was pressed, the first press on the other did
  nothing visible.

### Security

- `golang.org/x/net` v0.64.0 closes GO-2026-7051: excessive CPU use in
  the processing of internationalized domain names.

- A sign-in begun with a password that is since changed or removed makes
  no session, and after a change its proofs and one's own password
  change begun with it are refused.

- A request for an API key, or an integration's approval, whose session
  or key is revoked or ends before it is written is now refused.

- A request whose body arrives late is checked again before it changes
  anything: a sign-in revoked, disabled or demoted meanwhile no longer
  adds users, sets passwords or gives roles.

## [0.17.0-alpha.1] - 2026-12-09

### Added

- A device's error flag names the radiogram that failed:
  `failed_radiogram` in its state, in the log and in the alert, the most
  severe while the flag stays set (docs/api-v1.md).

- A capability `repair`, the owner's and the manager's, for the repairs
  of a Cube's rooms and devices, and the role integration's with its
  ceiling (migration 0022).

- A device that reports while its communication error is set gets one
  reset from the server, once a day at most, shown in the log as
  "communication error reset".

- Repairs of a Cube, a room or a device, each showing its lines and radio
  cost before it runs: resets, a re-sent configuration, a placement or a
  listing, a room's master, and a re-link that adds only.

- "Unlink all and re-link" of a room, a repair that needs `structure` as
  well and has not yet run on hardware, warns of its cost and of a run
  that stops halfway, and asks twice.

- A room whose thermostats disagree for ten minutes is warned of in the
  log and sent its intended state once more, at most daily; a thermostat
  off its week programme is a warning too (docs/api-v1.md).

- A Cube whose memory slots stay held for an hour with nothing of the
  server's in flight is warned of below 5 free, an error below 2, in the
  log and its panel, which points to its Reboot (`slots_low`).

- The log warns of a communication error back within a day of its reset,
  after which the server leaves the device alone until it stays clear a
  day, and a flag set for 24 hours is an error, both as "error watch".

- A setpoint, key lock or display mode is confirmed by the devices'
  states: pending until each shows it, after five minutes "not
  confirmed" in the API and the log, the LAN proxy's writes too.

- The Cube's C lines, a listed device's missing one too, are checked
  against its room list and a room's members against each other, each
  difference warned of in the log and marked (`mismatches`).

- A room tile and a device's row mark a device that has not shown a
  write by its deadline, amber, its tooltip what it shows; the log's
  "not confirmed" line names the devices and their values.

- `massimo store downgrade -to <N>` takes the store back for an older
  binary by the migrations' down parts; `massimo update`'s rollback does
  it where the store is too new for the binary it puts back.

- Integrations: Seen on the LAN shows Home Assistant's address as a link
  to copy, with **Register**; after **Approve** the panel follows until
  the key is collected, or says the approval expired.

- A device put into a room is offered the name "<room name> <type> <n>",
  marked while over 32 bytes; given none, the server lists it so, without
  the room's name if too long (docs/ui.md).

- A room setpoint a thermostat does not show in five minutes is sent
  once more, at most once a day per room with the room checks' re-send,
  and a warning names the thermostats that still do not show it.

- The Android app (`app/android`): the web UI in a shell with a server
  list, its sessions and settings, mDNS discovery and a pinned
  certificate (`app/README.md`, `docs/app.md`).

- Cubes: a removed Cube found again can be added as new, or restored
  with its settings and history (`removed` on a found Cube, `restore`
  in `POST /api/v1/cubes`).

- Cube settings keep what is typed until **Save** or **Reset**; Save
  says whether it is unsaved, failed or saved, and the Cube's problem
  lists show a disk that opens the settings.

- A room's virtual thermostat settings keep what is typed until **Save**
  or **Reset**; Save says how they stand, and the device's row, the tile
  and the Cube's problem lists show a disk that opens them.

- Leaving the page with settings not saved asks first: the browser's
  prompt on closing or reloading, then a list of those settings, each
  opening them, where you stay; Sign out asks with the same list.

- A release carries the Android app, signed, as an APK and an AAB for
  Google Play, the nightly build a "Massimo nightly" APK; `SHA256SUMS`
  names them and has a signature, `SHA256SUMS.sig`.

- `POST /api/v1/login/key` makes a session from an API key; a session
  names the key that made it, and revoking the key ends it
  (`docs/api-v1.md`).

- Dependabot proposes the updates of the Android app monthly, its
  libraries in one pull request and the Gradle wrapper and plugins in
  another (`GUIDELINES/project/CI.md`, "Dependabot").

- The Android app logs in by fingerprint with a key it keeps, asked at a
  tap in the list as the user chooses, a sign-in icon for the card; Turn
  off and Remove revoke the key (docs/app.md, docs/user-manual.md).

- A room's configuration keeps what is typed in its four settings forms
  until sent, reset or cancelled, also when it closes; Send says whether
  it is unsaved, the pills show the disk to open it. Copy is a command.

- The log pages forward from a line: `after=<id>` on both log routes
  reads each line once, a burst longer than a page too; the log kept
  without a store numbers its lines, and `/healthz` says `log_after`.

- My profile and Users show each session's and key's id, "this device"
  and "its key", in the app "this device's key" (docs/ui.md); the app's
  first owner's form can keep the login by fingerprint.

- System settings say where settings are unsaved: a section's head shows
  the disk, which opens the form, ☰ the worse of it and the log's mark,
  its System settings and Cube settings the disk, and Reset is by Save.

- My profile opened at `#profile?key=<id>` marks that API key's row and
  brings it into view, for the app to show a key it could not revoke
  (docs/ui.md).

- Personal settings say where settings are unsaved: My profile's head
  shows the disk, which opens the form, ☰ and its Personal settings the
  mark, and the display name and the password have Reset by Save.

- A server without users asks for its owner at each load and offers it in
  the banner, ☰ and Users; it can be skipped, the banner hidden, or the
  server kept open by `auth.keep_open` (`kept_open` in `/api/v1/me`).

- `POST /api/v1/cubes/{sn}/refresh` reads a Cube again at once by a new
  connection, as the periodic refresh does, nothing sent by radio; for
  managers and owners (`restart`).

- Maintenance's Refresh now reads every Cube again at once, each Cube's
  result under the row, and a Cube's panel has Refresh beside Reboot;
  for managers and owners (`restart`), nothing sent by radio.

- `POST /api/v1/cubes/{sn}/devices/{rf}/battery` marks new batteries:
  a weak or low device whose flag is off is ok at once, the log says
  who, and a restart keeps it ok; for operators and guests too.

- A device's row offers New batteries while its battery is weak or low
  and its flag is off, for operators and guests too:
  its level is ok at once, and the log says who marked them.

- Maintenance names what the next start would refuse of the settings
  file, its head too, and the restart, reboot and update questions warn;
  the API answers it as `refused`.

- `DELETE /api/v1/me/token` revokes the token that calls, a session, or
  an API key with its sessions, without the user's name or the token's
  id (`docs/api-v1.md`).

- Every password field has an eye that shows the password as typed; the
  setting `auth.password_reveal` turns it off, `/healthz` saying it
  (docs/ui.md, `docs/api-v1.md`).

- 4.5 °C reads OFF, as the thermostats show it; a moon, a sun or both
  mark a setpoint at eco or comfort; a tile names its thermostats'
  setpoints while they differ; entries carry comfort_temp and eco_temp.

- `make app-emulator-test` runs the Android app's flows on an emulator,
  the fingerprint simulated, and CI runs it beside the app's build, a
  test skipped or not run failing it (`tools/app-emulator/README.md`).

- Every six hours the server checks for a release apt or brew has; set
  so, it installs at night, the radio quiet, once the next start takes
  the settings file, asking Install now, Tonight or Skip (docs/ui.md).

- Backup and restore says under a clean Cube's list that nothing changed
  since the newest backup, and that the server takes one after a change
  (docs/ui.md, "Backup and restore").

- The backups of a Cube no longer served, also one off the network, are
  listed, downloaded, compared and deleted, in a fold of their own
  (docs/api-v1.md, "Backups"; docs/ui.md, "Backup and restore").

- A line the settings file sets aside is a warning on stderr at each
  command's start, in `massimo config`, and in the log at the start and
  at a reload, where the next start's refusals keep their own text.

- System info lists the credits and licences of everything the server
  includes, the OPAQUE client's crates among them, each Go module at the
  version the server was built with, and `massimo credits` prints them.

- A dice beside a new password's field suggests a password, five words
  and twenty characters by turns, shown whole under the field, where a
  tap copies it.

- `massimo fakecube -free-slots N` reports N free memory slots in its S
  replies and in its greeting's H line (README.md, "Command line").

- A room's entry gives its lowest and highest setpoint, `min_setpoint`
  and `max_setpoint`, from its configuration as `comfort_temp` and
  `eco_temp` are (docs/api-v1.md).

- Web UI: a chevron under a room tile's SET opens a list from OFF to the
  room's highest setpoint and a field for 21,5 or 21.5; a choice is sent
  at once, but not the value set already; one outside the list refused.

- `make cross-check` builds every platform `make cross` builds and keeps
  no binary; the test gate and CI's Vet and test run it
  (`GUIDELINES/project/_CONTRACT.md`).

- `make clean-tests` removes what the test suites leave in a checkout,
  and `make distclean` that and what make installed into it
  (`README.md`, "From source").

- Web UI: the House tile's form takes Holiday, OFF until a week ahead,
  hides the date while Permanently, and shows the house's lowest and
  highest measured and set temperatures under its modes.

- `massimo install` refuses a `-settings` value or a `-tls` option the
  next start would refuse, each one named, before it writes anything, and
  warns of them in a kept file; `-tls-http` names itself in its error.

- The first regular user is told what was set up before them and still
  works, in the page, by `massimo user add` and in the log.

- `make freeze <x.y>` cuts the maintenance branch `maint/<x.y>` at
  `origin/main` for the line's fixes and releases, and names where
  `main`'s next store migration starts (README.md, "Versions").

- The fake Cube's `HoldApply` keeps the commands it acknowledges from
  taking effect until the test releases them, so that a test sees a
  write on its way for as long as it needs (AP SteadyTests).

- A holder of integrations sees Users and changes an integration's users
  there one by one.

- `make credits` writes the list of what the server includes, with the
  licences, into `internal/credits/`, and `go test` fails while it is
  not current (`README.md`).

### Changed

- A build from source, the Homebrew formula's too, runs `make ui` before
  `go build` (or `make`): the web UI's parts are bundled into `parts.js`,
  which is embedded and not committed (AP UiParts).

- CI builds the web UI's bundle before every job compiles Go, and checks
  the parts by `make ui-check`, whose tools are installed once for all
  checkouts (`tools/ui-check/README.md`).

- The web UI and the docs call a device's error flag the communication
  error, as the original software does, its tooltip naming the radiogram
  that failed; the link error's tooltip says what it means.

- A configuration or programme write is compared with the device's C
  line value by value, not only for a change: what it does not show
  after the last re-read is "not confirmed", the values named.

- A device's communication error and link error are each notified, once
  per half hour, naming the flag and the radiogram that failed
  (docs/api-v1.md, "Notifications").

- The store's schema 24 is the first that earlier releases cannot open:
  they refuse a migrated store until `massimo store downgrade -to <N>`,
  run with this release or later, takes it back, a Cube's rows all kept.

- An integration's users are shown under its name, set on its panel:
  "Home › Anna, as anna", on the page, in `massimo user list` and in the
  server's log lines (docs/api-v1.md, "Integrations", "Who did it").

- The web UI's header: the logo, then the pile led by the server's sign,
  with Refresh now and the reads' times, the Cube choice and ↑ ⌂ ☰; it
  folds where it is short; the version in ☰ (docs/ui.md, "Header").

- A room tile's notices are entries of its problem list, a finding with
  since when; the tile keeps one line, with Show, only while its room's
  commands are discarded (docs/ui.md, "Rooms").

- The web UI names a Cube with the cube before its name and its network
  sign after it, or leading its panel's pill, the header's cube in its
  link's colour; the House tile takes the Cube's name (docs/ui.md).

- `make race` and `make test-armv6` cover more, run every time with
  longer limits and `MASSIMO_TEST_SCALE` (docs/testing.md).

- CI is faster and says more: caches, a UI job per case, fewer platform
  runs, and reports of re-runs, skips and slow tests
  (`GUIDELINES/project/CI.md`).

- The sign-in card, centred, without the header; the version at its foot
  and in its ☰; "Password | API key ☰", no keyboard until a tap on a
  phone; in the app fingerprint first, Select server… (docs/ui.md).

- Every menu of the web UI has a stronger border and a shadow, in dark
  mode a faint light glow (docs/ui.md).

- The web UI is rebuilt as type-checked Preact parts drawn from the
  page's data, vendored under `third_party/preact/`; `make api-types`
  writes the API's types (docs/ui.md, "How the page is built").

- The battery levels say what to do: "Batteries weak, replace soon" and
  "Batteries low, replace now", in six languages; the log calls the
  device's flag its battery warning; the API's codes stay as they are.

- A room's configuration and programme, its tile's set temperature, mark
  and More's presets and its virtual wall thermostat follow the room's
  one order; room entries carry thermostat, comfort_temp and eco_temp.

- Software update's last updates show the date first, then each
  version with its channel (docs/ui.md, docs/api-v1.md).

- The sign-in card empties its password and key fields once it has
  closed on a sign-in or a new owner.

- Web UI: a room tile's IS and SET have short labels in every language,
  IST and SOLL, ACT. and CONS.; a tap on the icon or the label shows the
  full term in a tip, closed by Escape or a tap outside it.

- The `update` and `reboot` capabilities include `restart`: their
  holders restart the server, reload its settings and refresh a Cube, the
  roles' stored sets unchanged (docs/api-v1.md, "Authentication").

- The table of capabilities in docs/api-v1.md names every route the
  server guards, each as `METHOD path`, and a test keeps it so;
  docs/store.md points to it.

- The store's migrations may jump to the next multiple of 100, leaving a
  fix line of releases the numbers between (docs/store.md, "Two lines of
  releases"); any other gap, and a number twice, are refused.

- `make release` also cuts a release on a maintenance branch
  `maint/<x.y>`, of that line alone, which CI tests as it tests `main`;
  devel, nightly and the site stay `main`'s (README.md, "Versions").

- Time the server did not see, while it was down or its Cube lost for
  over a minute, no longer counts towards a device's battery level.

- An integration's users are renamed, in the API and `massimo user list`
  too: `<key>`, `<key>.system` and `<key>.<id>` become `<uuid>:`,
  `<uuid>:system` and `<uuid>:<id>`, the integration's `key` its uuid.

### Fixed

- Notifications: a delay or threshold out of bounds is marked on its
  field until corrected, which a save no longer undoes, and turning this
  browser on or off keeps its outcome after the lists are read again.

- A room command resets the communication error of every flagged member
  of the room first, as the original software does, and the link error
  alone no longer calls for a reset.

- Every flagged device a command sends a radiogram to directly, such as
  each thermostat of a room's configuration write, has its communication
  error reset first, not the first device alone.

- Web UI: an eco button is named in every language and shown with its
  leaf; the page looked for the type `eco_button`, where the API says
  `eco_switch`.

- The pending commands and the audit's filter by user are read by their
  indexes, no longer by every command a request made or every audit row,
  and a change of a Cube, a setting or a room keeps who made it.

- TLS by DNS-01: the hook's clear also follows a set that failed or ran
  out of its two minutes, so a TXT record the set made before is no
  longer left behind.

- A Cube's problem list stays open through a poll, its panel closed or
  open; Reboot's question names the radiograms pending now, and a file
  difference that comes while the panel is shown gets its row.

- Event stream: the view `devices=virtual` also leaves out a real wall
  thermostat's other events, such as its battery level's, not only its
  state (docs/api-v1.md, "GET …/events").

- The header's problem list, open, follows a poll and stays open, where
  it showed what it had when opened; the Cube choice, open, also shows a
  Cube's new name and problems, the focus where it was.

- A room tile keeps its menus and problem list open, the focus, a click,
  a selection, a failed write's result and the holiday form's typing
  when a device reports or the rooms load again, where it was rebuilt.

- The devices without a room keep the form that puts one into a room,
  with what is typed and the focus, when the rooms load again or the
  device reports, where every row was rebuilt.

- The House panel keeps the focus on a room's checkbox when the rooms
  load again, where its checkboxes were rebuilt.

- An update on Windows waits up to five seconds for a file another
  process holds, such as a virus scanner reading the new `massimo.exe`,
  where it failed at once (`docs/update-windows.md`).

- A room's configuration is no longer built again around the user: what
  is typed, the focus, an explanation shown and a click stay when a
  device reports or the rooms load again, with the focus in it or not.

- The web UI forgets a session the server refused at once, so that its
  reads and its stream no longer lock the address out after a session or
  its key is revoked (docs/ui.md).

- The pairing of a Cube keeps what is typed: the time, and a joined
  device's name and room, the focus with them, stay through the
  countdown, a device that joins, a pairing event and a reload.

- Web UI: the log of every Cube no longer repeats or skips lines while it
  follows: its poll reads on after the newest line's id; it, and Older,
  load the log again where the server's log now ends before that line.

- Users, Roles and Sign-in providers keep what is typed in a panel when
  another panel saves, the list is read again or the panel closes; a key
  made, a password and a client secret typed are kept nowhere else.

- Integrations show the newest reads, keep what is typed and chosen: an
  integration's name and maximum, which say when unsaved, and a request's
  choice stay when another change is saved or the list is read again.

- Backup and restore keeps a deletion's question, its focus, and the
  format chosen when the list is read again, and a running restore stays
  in sight: no other plan replaces it, and a plan goes with its backup.

- Software update follows the server while shown: an update asked for
  elsewhere is followed, a restart brings the new versions, a line
  selected stays, and the channel keeps the focus while it saves.

- Maintenance follows the server while shown: a setting or a reboot
  changed elsewhere and what waits after a restart show at once, and the
  settings keep the focus while they save.

- System info follows the server while shown, after a restart, a
  settings file read again or a Cube changed, and keeps a text selected
  and a copy's "Copied" as it is read again.

- My profile keeps a display name and a password being typed when the
  personal page is shown again, and forgets them at a sign-out, which
  also drops an answer still on its way for the user who was.

- My settings keep a poll being typed, and the focus, when your settings
  arrive from the server at a sign-in.

- The scheme editor keeps a name and a colour being typed when your
  settings arrive from the server, says where an edit is unsaved, and is
  closed at a sign-out, with nothing of it left for the next user.

- Notifications keep a delay or threshold being written, and the name of
  this device, when the personal page is shown again.

- A notification rule changed just before signing out is saved first and
  no longer goes to the next person's account.

- A settings page's sections menu stays open, the focus where it was,
  when who is signed in is read again or the language is changed.

- A section opened from a settings page's menu no longer slips under
  the page's row after a change of page.

- The log keeps a command's open detail, the focus, a selection of text
  and an open choice while the page reads the log, its problems and the
  rooms again.

- The log's who choice follows another user who signs in without a
  sign-out before, as with a key pasted.

- A sign-out forgets the log's lines, its search and its users, also
  those of an answer still on its way.

- A Cube's log shown reads on from its newest line when the stream
  starts over, so the lines the stream missed show without a reload.

- The web UI forgets everything of the user who signs out before it
  loads the signed-out language, where the rooms and the stream stayed.

- Two requests that create the first owner at the same moment no longer
  make two owners: the second is answered `409`.

- Web UI: the log's warning sign no longer goes quiet after the server
  was off longer than the log keeps its lines: the prune keeps the
  newest line, so a new warning is not taken for one already seen.

- serve: what the next start would refuse, such as `MASSIMO_HSTS=-1`, a
  missing TLS key file or a line that does not parse, is a warning in the
  log once the settings file is read again, before a restart fails on it.

- A sign-out forgets the devices a Cube's panel had read for its user.

- `massimo config` and the web UI's Settings in effect no longer call
  `MASSIMO_RESTART` and `MASSIMO_SIGHUP` unknown, and a change of either
  in the settings file is listed as waiting for the next restart.

- A token the server issued and that has ended, revoked, logged out or
  expired, is refused without counting toward the address's lockout
  (`docs/api-v1.md`, "Authentication").

- The web UI opens no second sign-in card for a request sent before a
  sign-in, sending a read again with the new session, and ends the
  session a new sign-in replaces at the server (docs/ui.md).

- The web UI gives up on a request the server does not answer within
  about 20 seconds, longer where a route waits by design, so that no
  button turns for good over a link that stalls (docs/ui.md).

- A room radiogram no longer names a thermostat the Cube holds no state
  for, where another of the room's thermostats has one.

- A thermostat put into a room takes the room's state from before it,
  such as manual 5 °C, not auto, and its configuration per group and
  day by the room's one order.

- An update apt had nothing for, or one started again, no longer stays
  "under way" or "not reached" in the last updates; the version apt
  chose completes it, and a rollback says so.

- Backups: a change's automatic backup keeps its time across a restart
  of the server, which takes a pending one as it stops; every start made
  it wait an hour again (docs/store.md, section 9 (e)).

- Backup and restore shows each Cube's list after a load onto System
  settings, as after an update, where v0.16.0-alpha.1 drew the card
  empty, and onto Cube settings (docs/ui.md, "Backup and restore").

- `GET /api/v1/audit`, paged with `before`, no longer skips or repeats
  rows written after newer ones, as a slow request's or a minute's
  refused requests' are: a page is ordered by time, then by id.

- The settings file's `MASSIMO_API_TOKEN` is no longer revoked, under a
  user's tokens or with its user's removal, which the next start could
  not undo: `409`, and the web UI's row says to change it in the file.

- The sign-in card says a wrong password in the page's language.

- A server whose only users are an integration's is open to its local
  network until its owner is made, in the page or by `massimo user add`;
  Users lists them under No owner yet; the log says so at each start.

- The settings file, at a start, a reload and in `massimo install`: a
  name given twice takes its first line, a UTF-8 byte order mark is
  skipped, UTF-16 refused, a nameless or `MASSIMO_ENV_FILE` line ignored.

- The page polls the Cubes only once the sign-in card of its start has
  closed.

- The settings file's token that an older start gave to an integration's
  user moves to the owner at the next start, and is the owner's again.

- serve: **Reload now** and `POST /api/v1/reload` rotate the log file and
  checkpoint the store where the settings file does not parse or cannot
  be read too, as SIGHUP does; before, only a good read did.

- serve: a start that cannot listen or open its log file or data
  directory names the setting to fix, as `-listen or MASSIMO_LISTEN: …`
  does, where it named no variable before.

- serve on Windows: a listen on port 0 or a service name no longer stops
  the start but blocks updates from the API, as under brew; the reason
  names `-listen or MASSIMO_LISTEN` on both.

- Windows: a Cube's variable is named as the settings file writes it,
  `MASSIMO_CUBE_keq…`; a name given twice in two cases takes its first
  line, with a note, and a reload no longer lists it as changed.

- serve: the plain `MASSIMO_CUBE_ADDRESS` and `MASSIMO_CUBE_PROXY` beside
  a Cube of the web UI no longer stop the start; at that Cube's address,
  by name or IP, the plain lines are that Cube's, compared with its row.

- serve: an edit of the settings file made while serve starts, before
  it first looks for changes, is read again, where it was missed until
  the next edit.

- After a copy on a page served over plain HTTP, the focus stays where
  it was.

- The sign-in card says when an API key is refused, where it turned
  back to the password without a word.

- Web UI: a room tile on holiday keeps its ⓘ and ⚙ level with AUTO,
  not centred on its two lines of modes, and a device row's Set and
  Actual end at the row's right edge in a phone's and a desktop's tiles.

- serve: a device's configuration read again after a configuration
  write, or for a LAN client's `c:` of a new device, is one `config`
  event, one log line and one store row, where it was two of each.

- serve: a line the server mirrors into its copy itself, as after a
  write of the rooms and names, is never taken for the reply of another
  command that waits for the Cube's answer.

- Web UI: a room's setpoint row fits its tile at every width and in every
  language: the chevrons at its right edge, the labels shown, cut where
  too long, on a phone, the eco or comfort mark right after SET's value.

- `massimo install -settings` refuses before any write a path not there,
  also over a kept settings file, and a file `serve` cannot read, naming
  the line, where it went on, failed late or its service did not start.

- `massimo fakecube`: a device joined through `-pair` stays in a new
  connection's greeting until a `t:` deletes it, and an `m:` it can read
  is the room and device list of every later greeting (README.md).

- A way of the sign-in card that answers once another has signed in
  changes nothing: its session is ended, and no provider's page opens.

- Users offers an integration's user only the roles within its
  integration's maximum, and the role integration again.

- The Debian package no longer starts the service at an upgrade on a
  settings file still the template's but saved with a UTF-8 byte order
  mark, or as UTF-16 without one, before the box has an owner.

- The fake Cube no longer panics when it is closed before it served,
  paused or not.

- The log's lines of a Cube given by its address alone (the plain
  `MASSIMO_CUBE_ADDRESS`, `-addr`) carry the serial it reports, where
  they carried no `cube=`.

- Windows: a setting named in another case, which the start applies, is
  seen by a reload, `massimo config` and `install`; elsewhere it is
  ignored with a note, a Cube's line too, which serve used to read.

- `massimo install` over a kept settings file it cannot read keeps the
  https health check and the right to bind port 80, with a warning, where
  it set them back as if TLS were off; `-tls` there is refused.

- Web UI: the default end of a temporary setting in the House tile and
  of a room's holiday is tomorrow at 06:00 also when the clocks change;
  around the change it was two days on, or the same day.

- A TLS pair that does not match, or a key that is not one, is refused
  by the start with "tls: " once, where it said "tls: tls: ".

- `massimo install -acme-dns-hook` refuses a relative path and asks for
  the absolute one, where it checked the hook where install ran, and
  the service, which runs elsewhere, could not find it.

- The Debian package's upgrade over a UTF-16 settings file no longer
  writes "binary file matches" into apt's output.

- The fake Cube records every line a client writes while it is silent,
  not only the first, so that a test sees a command sent behind a poll
  the silence holds (AP SteadyTests).

- A value's age in a room's device list no longer widens its cell once
  it has two digits, which pushed the right column's values out of a
  narrow tile.

- API: a Cube's `problems` take a device by its battery level, weak or
  low, as its rows and tiles do, and by the Cube's flag only where the
  server keeps no level; a weak device whose flag is off is listed.

- A refused setpoint, mode or room setting is said in the page's
  language; the API's errors carry a `code` and its `params`
  (docs/api-v1.md, "Error codes").

- Log: the kind choice lists `battery`, a device's battery level
  changed, so that the log can show those events alone.

- Log alerts: a battery is an alert by its level, its event at `low`,
  settled at `ok`, one alert, not two; the Cube's flag, which flickers
  under load, makes none, so no alert has `flag` `battery_low` now.

- An integration's user whose linked Massimo user was removed acts as
  itself again, where its calls failed.

- Log: the kind choice lists `wall_reset`, now named "wall thermostat
  mode reset", and the open log shows such a line as it comes.

- Log alerts: a wall thermostat's mode reset (`wall_reset`) also settles
  once its room's thermostats agree again; its line names the room.

- Web UI: another Cube chosen while the live updates reconnect opens its
  own stream at once, no longer refused first with the other Cube's
  ticket.

- Web UI: a device that joins while its Cube pairs stays listed, with
  what you typed into its form, where an older answer of the pairing
  comes after it; it was gone until the pairing ended.

- Put into a room says what the copy sent of the week programme: none
  where the device's already was the room's, the days that differed, or
  all of it, where "for 0 of 7 days" read as the programme not sent.

- A C line a Cube sends for radio address 000000 is logged as no
  device's, where serve said a Cube's configuration came short
  (207 bytes, need 238).

- serve warns of a Cube's lines at radio address 000000 once, and at
  debug while later greetings repeat them, where it warned at every
  greeting, every re-read of the Cube.

- The proxy greets a new client only while the server is connected to
  the Cube, and closes its clients once the Cube has been lost two
  minutes, where they read a Cube lost long before (docs/proxy.md).

- The session or key that made a push subscription removes it without the
  capability preferences, where a caller whose role or integration's
  maximum lacked it was refused while the subscription was still sent to.

- A refresh asked for as the Cube greets waits for its own greeting; as
  a connection ends or breaks, no greeting makes a lost Cube look online,
  and commands, room and name changes and pairing fail as not connected.

- Password sign-in, Integrations may ask, the LAN announcement and the
  Cube intervals cannot be changed before the page has read their stored
  value.

- A configuration write sent while the device was being read back for an
  earlier one keeps its whole follow-up, no longer shortened by that
  read-back.

- A restart keeps a device's low battery level while its battery flag
  comes and goes, instead of making it weak, which sent the low
  notification a second time.

- After a sign-in the page no longer shows a moment in which nobody is
  signed in: a problem marked seen then is kept for your user, and pages
  your role may not open stay closed.

### Security

- A wrong Bearer token counts toward the address's lockout beside any
  token on the event stream, and a wrong ticket beside a disabled user's,
  guest's or role's token, though answered 403 (`docs/api-v1.md`).

- An integration's user gets no key, password or provider's sign-in of
  its own, and Users offers none; a key it holds acts within its
  integration's maximum, and it is not counted as the last owner.

- A new password has 8 to 64 characters and neither the user's nor the
  server's name, said while typing; older ones stay valid, but
  `massimo user rename` asks anew for one under 8.

- `GET /api/v1/config` and `massimo config` hide a secret's value
  whatever the case of its name, and the value of a name Massimo does
  not know: `MASSIMO_API_Token` and `MASSIMO_API_TOKEN_OLD` showed it.

- An integration's users are changed by holders of users or integrations
  and by their own integration alone.

- A call through an integration no longer changes regular guests, nor
  makes a key for or sets the password of the user it is linked to.

- Removing an integration's user that acts as a Massimo user ends that
  link, where its calls went on as that user.

- A stream ticket no longer opens a stream for a caller that is no
  longer let in, such as a revoked key.

- Accepting an integration's new installation ends an event stream that
  the old one still held open.

- The web UI drops what a Cube, a room or the search for Cubes answers
  after a sign-out, where it reached the next user's page.

- Web UI: a setpoint, a save or anything else you did after your session
  expired is no longer sent once someone signs in; it says it was not
  sent, and another user who signs in sees and gets nothing of yours.

- The next user no longer sees, for a moment, the rooms, the Cubes or a
  tile's line of the user before, where a read or a write of theirs is
  answered after the sign-out.

## [0.16.0-alpha.1] - 2026-11-15

### Added

- Every room has a virtual wall thermostat, the room's temperature for
  every client; `?devices=default|real|virtual|all` chooses the lists'
  wall thermostats, and rooms carry a `room_uid`.

- A virtual wall thermostat takes a real one's commands, sending them to
  its room or the room's wall thermostat; a room refuses a second wall
  thermostat, as the original software does.

- Week programmes carry a tag over the room's thermostats: a write with
  If-Match is refused with 412 where the programme changed since or a
  write is still on its way; config events say what changed.

- The web UI's programme editor refuses to overwrite a programme changed
  elsewhere since it was loaded, and offers the current one instead.

- Boost over the air: `{"mode": "boost"}` on the setpoint routes, and
  Boost in a room's ⋯ menu; the thermostats return to their mode by
  themselves after their boost time.

- A Cube's proxy can show its clients the virtual wall thermostat of
  every room (`proxy_virtual`, off by default), keeping them off the
  Cube: commands go to the room or its real wall thermostat.

- System Info shows the server's ticking clock, its full host name, its
  interfaces with their MAC and addresses, and behind a trusted proxy
  "(proxied)" with the proxy's address and certificate, trusted or not.

- `/healthz` names what the running server can do, each feature with
  its version (`"features": {"vwt": "1.0", …}`), for clients of builds
  without a release version.

- Users link their own accounts at the sign-in providers in My profile,
  managers change a link not used yet, and both see what the provider
  says of the account: its name, user name, groups and last sign-in.

- A sign-in provider may admit only the accounts in some of its groups,
  read from a claim of the provider's choosing, `groups` by default.

- `make ui-brand` writes the web UI's logo, favicon and app icons into
  `internal/server/ui/brand/`, from the brand tool's new `ui` scope
  (`tools/brand/README.md`).

- A link of an account at a sign-in provider is shown in My profile
  before it is stored, with the link it replaces, so that a wrong account
  signed in at the provider is never linked by mistake.

- My profile explains its controls: an ⓘ behind the display name, the
  password, the sessions and keys and the linked accounts opens what
  their buttons do.

- `GET /api/v1/log` reads every Cube's log at once, each Cube's line
  with its Cube's serial number in `cube_serial`, the server's own once.

- The log has a Cubes choice where there is more than one Cube: all
  Cubes shows every Cube's lines at once, each naming its Cube, and asks
  for new ones every 10 seconds.

- GET /api/v1/cubes names a Cube's proxy listener that does not listen
  as proxy_failing, with the error and the next try, and GET
  /api/v1/system lists every Cube proxy as cube_proxies.

- System settings show a Cube proxy that does not listen: a notice
  with the error under the Cube's proxy address, a line in System
  Info, and a warning badge on both cards.

- `GET /api/v1/cubes` says when the Cube's clock was read
  (`cube_time_at`), so that a client can move the clock on.

- massimo fakecube -single-client serves one client at a time, as the
  Cube does, and holds a session that ended while it was silent for
  -hold-dead, until POST /release or an R frees it (README.md).

- GET /api/v1/cubes says in link whether a Cube's lost connection is
  held, or the Cube refuses serve while it holds serve's old connection
  (stale) or another client's (busy); the UI says so in words.

- Reboot the Cube in System settings → Cubes, POST
  /api/v1/cubes/{sn}/reboot and massimo netconfig -reboot restart a Cube
  (capability cubes.reboot), naming the radiograms the restart drops.

- Integrations ask to be registered without a key and get one once the
  owner approves them with the code both sides show, their maximum set;
  `/api/v1/integrations` lists, changes and revokes them.

- A registered integration acts for its users: `X-MassimoHA-On-Behalf-Of`
  names the user and the call's level, and the call may do what its role,
  its link, the integration's maximum and the level all allow.

- An integration's users are linked to Massimo users by the owner, a
  link proposed by name; the users list marks them (AP IntegrationUsers).

- The announcement on the LAN tells integrations where the API is and
  whether they may register; the server lists Home Assistant
  installations it sees there (AP IntegrationUsers).

- Behind a trusted reverse proxy, the announcement's url is the address
  the proxy serves the server at; System Info leaves out the scheme's
  own port (AP IntegrationUsers, D12-A).

- Each page of the web UI comes back at the place it was left, Rooms
  where it was scrolled to while System settings was open.

- System settings → Integrations approves an integration's request by
  its code, sets its maximum and links its users; the users list marks
  integration users and their links (AP IntegrationUsers).

- A warning's triangle and a failure's cross blink, so that they are
  not missed; My settings → "Blinking signs" chooses as the system, on,
  at first (5 s) or off.

- A test fails when two scripts of the same web UI page declare the
  same top-level name, which in their shared scope silently replaced a
  function (the found Cubes under the header) or stopped a script.

- An open window turns from blue to amber after 5 minutes and to red
  after 10 in the web UI, by the settings `window_warn_after` and
  `window_alert_after`; the API gives each open window these times.

- The web UI's header shows the server's sign before the time of the
  last update: connected, an update out, a new version (a click
  reloads, in place of the reload button) or gone, blinking.

- `GET /api/v1/cubes` gives each Cube the address discovery last found
  it at (`found_address`), beside the one the server connects to.

- `GET /api/v1/cubes` lists each Cube's devices with a problem, a radio
  fault, a low battery or a window open, with their rooms' names.

- The web UI's header shows each Cube's link as a network sign in the
  Cube choice, and beside it every Cube's problems in one list, the
  settings that need a look last.

- An open Cube's form in System settings keeps what is being typed while
  its values change on the server: a field not touched follows, an
  edited one says so under it, with "Take theirs".

- The announcement on the LAN is the setting announce (auto, on, off),
  applied at the next start; -announce and MASSIMO_ANNOUNCE still win
  (AP AnnounceSetting).

- System settings → Maintenance chooses the announcement on the LAN:
  automatic, on or off, at the next restart (AP AnnounceSetting).

- A Cube with a fixed address that answers discovery at another one is
  `found_elsewhere` in the API, and logged at Warn once rather than at
  every run (AP AddressCheck).

- System settings → Cubes and the header's problems show a Cube that
  discovery finds at another address than its fixed one, with "Use the
  found address" and "Follow discovery" (AP AddressCheck).

- The web UI copies a fact with a click, or with the copy icon beside it,
  also over plain HTTP: the server's version, whole, and System Info's
  Cube proxies; Store and Settings in effect moved to System Info.

- A room tile's Holiday button becomes More: Eco and Comfort set the
  room's eco or comfort temperature in its mode, Hold (Manual) while it
  is in Auto, and Holiday… (AP RoomTile).

- A room on holiday says until when on its More button and in its
  problem pill, with a suitcase, and its devices' end in the same form
  (AP RoomTile).

- ☰ (its mark on a disc) and its Log entry turn amber or red while a log
  warning or error is not settled or seen; a line has Mark seen, the log
  Mark all as seen (`GET /api/v1/log/alerts`, the preference `log.seen`).

- My settings → Appearance chooses the window icon (the opening sash or
  the paned window) and the radio icon (the Wi-Fi fan or the tower),
  for the person or this device (AP IconChoice).

- The found Cubes in the API say whether each is a Cube or a Massimo
  proxy (`kind`), the Cube a proxy serves (`serves`) and the Massimo
  server serving it (`host`), from the servers' announcements.

- Software update lists the last three updates: the version, when, and
  who started it, or "outside Massimo" with apt or brew; the server keeps
  ten, in `GET /api/v1/update`.

- `GET /api/v1/system` names the serial each Cube proxy answers
  discovery with (`discovery_serial`); System Info shows it beside the
  Cube's, both copyable.

- System settings → Maintenance sets how often the server polls,
  refreshes and looks for the Cubes, each with a line on what it does,
  applied at the next restart and counted in the card's head till then.

- Cube settings in ☰: the chosen Cube's panel on a page of its own,
  open, under the page's row with its sections menu, following the Cube
  choice.

- Each settings page's row holds the settings pages' buttons in its
  title's place, in one order, the page shown filled and as wide on every
  page, the others icons alone below 900 px; one page alone: its title.

- The Cube choice's list shows each Cube's problems as icons after its
  name, as the pill beside it does.

- A device's battery level, ok, weak or low, kept from its battery flag's
  history (`battery` in the API, amber or red on the tile), with the
  notification `battery_weak`, on by default.

- A wall thermostat back from a silence on another mode, as after new
  batteries, is a warning in the log (`wall_reset`, docs/api-v1.md).

- A move, a removal or a device put into a room answers pending, and the
  log says when the Cube's free memory slots show it done, or warns where
  they do not within about 15 minutes.

- A Cube outside this machine's networks, as one without a DHCP lease on
  192.168.0.222, says so with the `netconfig` line that gives it an
  address here (`other_network`, docs/api-v1.md).

### Changed

- A thermostat keeps its last measured temperature and its time while
  its reports carry none, on vacation too, instead of losing it.

- A room tile's temperature is its virtual wall thermostat's, the wall
  thermostat's else the radiator thermostats' median; expert mode lists
  the virtual wall thermostat with its settings.

- The site's documentation pages name their channel, version and
  source right under the header, no longer at the end of the page.

- The sign-in providers' client secrets are sealed with a key derived
  from `opaque.key`, so that a copy of `massimo.db` alone does not hold
  them; those kept plain are sealed at the next start.

- A change to the site's own pages under `packaging/site/` alone runs
  Guidelines and Site and deploys the site, as one to `docs/` does; they
  are no longer shipped (`GUIDELINES/project/CI.md`, section 2).

- The Web Push key is kept sealed in the store, as the sign-in
  providers' client secrets are.

- The web UI's favicon and the installable app's icons are Massimo's
  mark: an SVG favicon in the browser's light or dark, `/favicon.ico`,
  and a full-square icon for Android's and Apple's home screens.

- The web UI shows Massimo's logo in the header, the sign-in, the first
  owner's form and the connect page, the mark alone on a narrow screen;
  the word stays in view until the drawing has come.

- A search for Cubes that comes while one is going gets the run after
  it, so that it hears a Cube plugged in or moved just before the call;
  the calls that came meanwhile share that run (`docs/api-v1.md`).

- System Info shows the server's start to the second in its zone with
  the uptime, both times in the browser's zone on hover, each interface
  named, and behind a proxy without a scheme header the page's own.

- A Cube whose connection is lost is searched for on the LAN at once
  and every minute until it is back, so that one that took another
  address is followed without waiting for the periodic search.

- The log names a device by its room and name, "Kitchen › Window", and
  one without a name by its room and type; its serial number is the
  tooltip and shows, with the radio address, in expert mode.

- The web UI draws Massimo's logo and mark without a margin, from the
  M's top to the letters' baseline; the brand tool also writes each
  drawing so (`-tight.svg`).

- The header's logo, version and time of the last update stand on one
  baseline, the M as tall as the page buttons; the time and ↻ are one
  button, and the Cube's clock moved from the header to its facts.

- System settings lists its sections in ☰ alone, without the row of
  buttons under its title; System Info's "This browser's address" is
  "Browser address".

- 👤 opens the personal settings, one page like System settings: My
  profile, My settings and Notifications as its cards, with Sign out and
  its sections menu at its top; the 👤 menu is gone.

- A room tile's head shows what is wrong as icons that list the devices
  (radio, battery, open window, mixed modes); a device's head shows its
  type's icon and its own problems so.

- serve holds a Cube's lost connection open for 45 minutes (-cube-hold),
  so that it resumes after a short outage of serve's network instead of
  meeting a Cube that refuses it while it keeps the old session.

- **Breaking** for stores of 0.15.0-alpha*: identities name a sign-in
  provider or an integration, and those releases cannot open a migrated
  store again; the role integration is fixed (its keys keep theirs).

- The web UI's amber comes in two strengths, a brighter one for icons
  and a deeper one for text, and its red is darker in light mode and
  stronger in dark mode, so that amber and red are told apart better.

- A state in the web UI is a colour and a mark: a warning's badge is
  bold and led by a triangle, a failure's by a cross; the radio is drawn
  as a Wi-Fi fan and the window as a paned window, each with its mark.

- A problem list of the web UI has one entry format at every level: the
  icon in a column of its own, the badges under the name, the entries
  under an entry indented to its name with a line from its icon.

- System settings → Cubes shows each Cube's network sign before its
  name and every problem in one pill, whose click opens its list; an
  open Cube's own badges are its top line, without "connected".

- CI's All tests passed names each test job with its result, a job
  no runner took told apart, and on a pull request keeps one comment
  saying which jobs did not pass.

- A Cube's panel in System settings shows its facts, with the serial, the
  address and the radio address to copy, beside its settings, and its
  actions in one row last: Pair a device, Reboot the Cube, Remove.

- An open window is drawn as the opening sash again, its mark inside
  its frame; the paned window and the radio's tower stay as drawings to
  choose (AP IconChoice).

- CI runs the web UI's suite in a job per width, "UI test (1100 px,
  screenshots)" and "UI test (390 px)", each with both languages, so a
  run takes about half the time and a failure names its width.

- The Cubes found on the network have a sign of their own in the header's
  problem pill, and a group last in its list, for the line under the
  header; System settings lists them in one fold, proxies apart.

- CI's What to test shows its answers in the run's summary, as a table of
  what each means for the run, with the reasons it found for them.

- A Cube's problem pill stays top-right in its head, the source badge a
  line under it; a green check takes a pill's place where nothing is
  wrong, in a Cube's head and beside the header's Cube choice.

- System settings: the sign-in redirect URI copies by its icon, Sign-in
  providers and Integrations explain themselves in their heads, and
  Maintenance reads Announce, Settings file, Restart, Reboot.

- `serve` polls each Cube every 10 s instead of every minute, as the
  original software does; a lost Cube is marked within 30 s, and the
  settings name the flag that decides an interval (`fixed_by`).

- CI's LAN test runs on a pull request that changes the server's
  own Go files, where discovery's runs are decided.

- ☰, at every width, holds Log, Cube settings, System settings, System
  info, Personal settings and Sign out, in the accent, each for the roles
  that may open it; the header keeps Rooms and ☰; pages `#cube`, `#info`.

- System info is a page of its own in ☰, for every role with `read`,
  a viewer's too.

- Back to top on every page, filled in the accent's blue, a screen down,
  and in the compacted header left of ☰.

- The protocol and API docs say a setpoint shows once each device has
  acknowledged it, and that idle radiator thermostats report once a
  day; the protocol docs describe the Cube's H line.

- The merge of a pull request whose changes cannot reach discovery no
  longer runs LAN against avahi on `main`; a pull request changing the
  shared UDP port or the Go module now runs it.

- What to test's summary says for the UI test and LAN jobs whether they
  run, and if not, why.

- The pairing time outlines a time out of range in red as it is typed,
  the range in amber before it, and Start goes back to the field instead
  of the browser's message, which came in the browser's language.

- Software update and Maintenance are a page of their own, ☰ →
  Maintenance at `#maintenance`; System settings starts with Cubes.

- Backup and restore per Cube: the chosen Cube's on Cube settings, and
  in System settings a fold for each Cube with how many are kept.

- The header shows how long ago the chosen Cube was last heard from,
  "8 sec", counting on; its tooltip says the time, click to reload.

- `massimo decode` names the L flags as the original software reads them:
  `auto_dst` for `dst`, `flag_04` for the inverted `is_answer`; the H
  line adds `state_cube_time` and `ntp_counter`.

- At a used-up duty cycle, radio commands wait 10 minutes, then the
  Cube's budget is read again, not until the next full hour; the wait is
  `duty_wait`, in System settings → Maintenance (docs/api-v1.md).

- A radiator thermostat counts as stale after 50 h, not 24 h, as it
  reports once a day and not on its decalcification day; wall
  thermostats keep 24 h, settable apart as `stale_after_wall`.

- An open window drawn as the paned window (My settings, Window icon)
  has no middle bar: its frame is one opening beside the swung-out sash
  (AP IconChoice).

- `battery_low` is notified once the flag has stayed 15 minutes, not at
  every flicker of it under a valve motor's load.

- A device the Cube has not heard for some minutes keeps its last values,
  as `last_known` with `out_of_date` in the API and greyed on its tile,
  in place of none.

- The Integrations card says why the server does not look for Home
  Assistant on the LAN, naming Announce on the LAN and what to change,
  with Open Maintenance; GET /api/v1/integrations/found gives the reason.

- The Cube search's outcome shows in a toast at the page's foot, with
  Show for the Cubes found, instead of a line beside the Cube choice; a
  failed search in red.

### Removed

- The portal commands, `massimo portal` and `portal-crypto`, and the Cube
  keys and IVs they read are gone, kept on the branch `archive/portal`;
  a key line left in `.env` is named as ignored.

### Fixed

- A setpoint or programme write sent while the Cube answered the
  minute's poll waits for that reply instead of failing with a 502
  ("another command is waiting for its reply").

- A sign-in through an OpenID Connect provider reads its userinfo for the
  e-mail Nextcloud leaves out, a user ID may be assigned instead, the
  issuer is checked at saving, and a refusal says why.

- The web UI's sign-in page no longer flickers: the header's buttons stay
  hidden until the server has said who is signed in.

- The log names its devices again after a reload on the log or a
  switch of Cube there, where it showed their serial numbers until
  another page was opened and closed.

- A Cube's proxy listener that cannot listen, on an address the host
  does not carry yet or a port in use, is tried again every 30 s at
  most, instead of staying down until serve restarts.

- A wall thermostat that has not measured yet, as after new batteries,
  no longer gives its room 0.0 °C: its 0 counts as not reported.

- A device's values show their age under the value's name and their time
  under the value, so each stands under its own value; the virtual
  thermostat names its temperature's sources by serial.

- An apt box switches to `devel` or `nightly` from the web UI: the
  update helper upgrades `massimo-archive-keyring` with `massimo`, first
  from the current suite where the rolling key is missing.

- The LAN proxy no longer pushes an `L` line to its clients after every
  change: the original software took it for the reply to its next
  command ("S: expected"); a change shows at the client's next `l:`.

- The original MAX! software on a PC running serve binds the discovery
  port again and finds serve's proxies: serve shares UDP 23272, and
  answers a search from its own host by broadcast too.

- The web UI's refresh icon stands on the digits' middle, the logo's
  round letters are no longer cut at the baseline, and a narrow header
  moves the version and the update time under the logo together.

- The proxy and backups keep a C line the Cube sends that `serve`
  cannot read, so the original software gets the greeting as sent.

- An entry a Cube lists at radio address 000000 is no device: the web
  UI and the API no longer show it, and nothing is sent to it, so its
  Remove can no longer make the Cube send a factory reset to 000000.

- The original MAX! software on a PC running serve finds the Cubes:
  serve's discovery socket is dual-stack, so the software gets their
  answers; serve waits for its search, and warns of an answer it missed.

- System settings → Cubes' badges follow every poll, also while a Cube's
  panel is open, and count a held connection or a reboot in amber, a
  lost Cube in red, as the Cubes' signs show them.

- A click in a room's configuration, such as Reset all, is no longer lost
  when the rooms are reloaded in the middle of it: the tile with the
  focus stays, as for a state event, and is drawn once the focus leaves.

- Discovery keeps hearing a served Cube on the server's own host, such as
  the fake Cube: only an answer to the identify request alone from there
  is the server's own proxy's, so the Cube is found again once removed.

- A change to documents alone on code that failed no longer passes CI:
  the job Code result carries the verdict of the last run that tested
  the code, so the nightly build cannot release it.

- The web UI's menus open inside the window on a phone too, no higher
  than the room below them, and scroll in themselves, not the page; a
  long badge in a problem list wraps instead of running out of it.

- System Info follows a proxy's certificate the server is still reading,
  "being read…", until it is read or "could not be read"; the address
  the proxy serves is a link, and copies by its icon.

- The header's version is no longer cut away beside the Cube choice or
  on a narrow phone: it takes a row of its own where needed; the time of
  the last update stays in the compacted header.

- A SIGHUP while `serve` starts no longer ends it, which systemd took
  for a clean stop and did not restart: with `-sighup reload` it is
  logged as a warning and ignored until `serve` is ready.

- Pairing lasts the time asked for, at most 255 seconds: a Cube reads
  only its low byte, so 300 s paired for 44. The API refuses more, the
  proxy caps a client's longer time, the web UI's field ends at 255.

- A jump down the page, to a control scrolled into view, no longer moves
  back by the header's height on a phone as the header compacts: the
  browser's scroll anchoring is off then, as it was meant to be.

- A change to documents alone after a merge whose run on `main` was
  replaced while it waited no longer fails CI: Code result takes the
  pull request's green Tested record for the same code.

- A day of more than 7 switch points is written as the original
  software writes it: the second telegram marked 0x10 and padded to 6
  points, as verified on a Cube (docs/cube-protocol.md).

- Moving a device out of a room, or removing it, sends 0x23 (remove
  group) before the 0x21s that unlink it, as the original software does.

- A room's setpoint and week programme name a thermostat of the room:
  the metadata's master where it is one, else the wall thermostat, else
  a radiator thermostat; a room without one gets 409 (docs/api-v1.md).

- A metadata write of more than ten blocks numbers its `m:` lines in
  decimal, as the original software does (docs/cube-protocol.md).

- `pending_radiograms` reads 50, not 0, when the Cube has no memory slot
  left, as a Cube whose radiograms wait for silent devices can have.

- Removing a device from its room resets the room's flagged members and
  sends one unlink radiogram to the room as a group, as the original
  software did; a step's result names the line the Cube discarded.

- Moving or placing a device sends one link radiogram to the room, one to
  each window contact and one to the device per partner, as the original
  software does, room commands naming the same member.

- A change to documents alone, pushed after a merge whose own run never
  started, tests the merged code instead of failing on a verdict no run
  gave.

## [0.15.0-alpha.1] - 2026-11-13

### Added

- `GET …/log?command=<id>` keeps the events of one command, and each
  event of a command names it in `command`.

- The log shows a command's steps on the radio under its command, the
  queue's holds for the duty cycle and the memory slots, and to a user
  with `audit` alone the sign-ins, failed ones and lockouts.

- A line a client of the LAN proxy passes on to the Cube is a command of
  the store, found in the log with its step; the proxy's clients and its
  warnings are lines of the log, source `proxy`.

- The web UI's log opens a command under its line, with its steps and,
  for those who may see the audit, its audit row; its source choice knows
  the queue, the server and the proxy.

- `massimo user rename <current> <new>` renames a user, asking for the
  password under the new name; its API keys and settings stay.

- System settings → Software chooses the update channel, for a holder of
  `settings`; where apt, brew or `MASSIMO_UPDATE_CHANNEL` decides it, the
  channel is shown fixed with the way to change it.

- The sign-in card's ☰ menu sets the language and the appearance (light,
  dark or as the system) before anyone signs in.

- The apt repository has the rolling suites `devel` and `nightly`, signed
  with a key of their own that the keyring package carries beside the
  numbered suites' key; each rolling build signs its suite.

- The store keeps OpenID Connect providers and each user's identities
  at them, an e-mail assigned bound at its first sign-in (migration
  0016, `docs/store.md` section 6).

- Users sign in through an OpenID Connect provider such as Nextcloud,
  Google or Microsoft, found by subject or an e-mail assigned to them
  (`docs/api-v1.md`, "Sign-in through OpenID Connect").

- The capability `auth` manages the OpenID Connect providers, owner's
  alone by default, and a user's identities are assigned by e-mail
  (`docs/api-v1.md`, "Providers" and "Identities").

- The web UI signs in with a provider's button on the sign-in card, and
  System settings manages the sign-in providers and assigns users'
  identities at them by e-mail.

- `make release <flavour>` cuts an `alpha`, `beta`, `rc` or `stable`
  release, with `BUMP=minor`, `patch` or `major`; `rc`, release
  candidates, ranks between `beta` and `stable` as an update channel.

- On a box apt updates, the update channel chosen in the web UI switches
  apt's suite at the next update, the source put back where apt cannot
  fetch the new one; nothing is downgraded.

- The rolling channels have Homebrew formulae, `massimo-devel` and
  `massimo-nightly` in the tap `metaworx/massimo-rolling`, pushed by each
  rolling build, or following a newer numbered release.

- `massimo fakecube` carries out what it acknowledges (setpoints, boosts,
  programmes, locks), serves a built-in house (`-fixture rooms`), takes
  a test's control (`-control`); `serve -stale-after` for tests.

- System settings → System Info shows the server's version, start and
  certificate, how it was installed, the computer it runs on and the
  browser's address as the server sees it, from `GET /api/v1/system`.

### Changed

- `serve -log` writes JSON lines, made 0640 in `/var/log/massimo`, now
  `_massimo:adm` 2750; stderr and the journal stay plain; `-log-format`,
  `-log-file-format` and `-log-process-format` choose (`README.md`).

- A release asks for the owner's approval once: the apt repository and
  the Homebrew formula start beside the signing and wait for it
  (`GUIDELINES/project/CI.md`, section 6).

- `serve` rotates its `-log` file itself, on every platform: at 10M, at a
  change of its format and on a reload; logrotate's file is gone, and the
  Mac's plist passes `-log`, stderr to `serve.stderr.log`.

- Every line of `serve`'s log names its `source` (`system`, `server`,
  `cube`, `queue`, `proxy`, `store`, `tls`, `announce`, `push`), and
  `cube=` where it concerns one; `serving cube` says `from=`.

- Homebrew's service passes `-log`, so `serve` writes and rotates
  `var/log/massimo/serve.log` in brew's prefix; `var/log/massimo.log`
  keeps only what it prints before its log.

- The store's `events` are its `log` (migration 0014), whose rows may
  name their command and be for an auditor's eyes alone; older releases
  read and write it through a view `events`, so a rollback still works.

- Every event of the web UI's log is one line of serve's log, written
  from the same record (`kind=`, `command=`, `by=`), and the separate
  lines that said the same again (`device state`, `backup taken`, …) go.

- The site's landing page follows the channels: each channel's docs
  index shows its own build's install routes, and the root shows the
  most stable channel's, with the selector (`packaging/README.md`).

- A removed user's row is renamed `<name>-del-<date>`, so a new user
  under the name starts with a row of its own rather than the old one's
  history.

- The workflows are linted by actionlint, pinned in a module of its own
  that Dependabot updates, in `make actionlint` and in CI's job
  "actionlint" (`tools/actionlint/README.md`).

- An apt suite and a Homebrew formula take every more stable channel's
  releases too, as `massimo update` does: `alpha` is offered a newer
  `beta` or `stable` release, and a rolling suite the numbered releases.

- The build of a release is `make build-release`; `make release` stops
  and names it, since it is to cut a release.

- Each channel's page on the site names its own apt suite, and for
  `devel` and `nightly` the rolling key's file; the root keeps the most
  stable channel's.

- `make release` dumps the store the release writes into
  `internal/store/testdata/releases/` before the release commit, and
  the release refuses a tag without it.

- A change to the site's documents alone, `docs/` among them, runs
  Guidelines and Site, and pushed to `main` it deploys the site without
  the tests and the devel build (`GUIDELINES/project/CI.md`, section 2).

- The web UI counts the Cubes found on the LAN on one line under the
  header, a link to System settings → Cubes, which lists them with Add
  and their settings file lines; a found Cube in the choice opens it.

- Each Cube's panel in System settings → Cubes shows its duty cycle, free
  slots and pending radiograms in its head, and opens to a table of its
  address, port, firmware, radio address, clock and radio budget.

- In expert mode the web UI's header shows the chosen Cube's name, duty
  cycle, free slots and pending radiograms on one line, also scrolled;
  the server's facts are in System Info, the Cube's in its panel.

### Fixed

- The nightly build no longer deploys the site at a release commit,
  whose own deploy GitHub Pages then ignored: apt did not offer
  v0.14.0-alpha.1.

- The queue's lines (`room woken up`, `proxy client's command sent`, the
  duty cycle's waits) reach `serve`'s log, its file and `-log-level`,
  rather than Go's default logger on stderr.

- A DNS-01 hook on a box without `curl` or `jq` says which one is
  missing, where it said that no zone was found; the Debian package
  suggests both (`packaging/README.md`).

- A pruned command's id is never given to a later one: `commands` has
  `AUTOINCREMENT` (migration 0014), as the backups have since 0013.

- The audit is pruned, as docs/store.md said it was: `audit.keep_days`
  keeps a year by default, 0 keeps every row.

- `massimo user` no longer creates a store of its own in the current
  directory: it asks for `-data` or names the service's command, says
  which store it wrote, and warns of one that is not the service's.

- Only a version tag of the full shape, `vX.Y.Z` or `vX.Y.Z-<label>.N`,
  counts as a release: a tag such as `v1.2` or `v1..2-alpha.1` no longer
  sets the build's version, the apt pool, the site's index or a flavour.

- Signed out, the web UI shows only its name, its version and the
  sign-in, where Sign out left the last user's rooms, Cube and clock
  drawn behind it.

- The sign-in is a card in the page instead of a modal dialog, with one
  password field, so that password managers such as KeePassXC fill it.

- A server no longer lists its own proxies as Cubes found on the LAN when
  their Cube was added or changed after its start, or when their answer
  comes from another address, as through NAT.

- The web UI's page scrolls down from the top in small steps again with
  expert mode on or the found Cubes open: the browser took it back to
  the top each time the header compacted, and the header flickered.

### Security

- The Homebrew tap's deploy key is held by the `signing` environment,
  as the release keys are, no longer by any run of the repository.

## [0.14.0-alpha.1] - 2026-11-11

### Added

- A found Cube lists the proxies that answer for it and the addresses it
  uses, gateway, netmask and DNS; the web UI shows "via proxy at …"
  (`docs/api-v1.md`, "GET /api/v1/cubes").

- The files massimo writes go through `internal/safefile`: whole, synced
  and renamed into place, keeping the replaced file's link, owner, mode
  and attributes, or in place where only the file is writable.

### Changed

- CI builds a release beside the tests and signs it once they have
  passed, about five minutes sooner; the nightly build has a workflow of
  its own (`GUIDELINES/project/CI.md`, section 2).

- A request to the API without a token, ticket or `?token=` is still
  refused with 401 but no longer counts toward the address's lockout:
  only wrong tokens, tickets and passwords do (`docs/api-v1.md`).

- serve's search asks each Cube for the addresses it uses as well, and
  massimo discover asks all Cubes at once; a proxy is told by its MAC or
  by its silence to N and c (`README.md`, "Command line").

- A change to the plans, the guidelines' documents or the changelog
  alone runs the Guidelines checks and no tests, and makes no devel
  build (`GUIDELINES/project/CI.md`, section 2).

- CI does not test again code that has passed: a branch's retirement
  after its green run, and its merge into `main`, run only what had not
  run (`GUIDELINES/project/CI.md`, section 2).

### Fixed

- A package built between two releases sorts after the one it follows,
  `0.13.0~alpha.2+3.gabc1234`, so that apt no longer takes it back to
  that release (`packaging/README.md`, "Debian package").

- The Debian packages are named as GitHub names their assets, the `~`
  and `+` of the version written as dots: `sha256sum -c SHA256SUMS`
  checks them, and the `devel` and `nightly` builds keep theirs.

- A release fails where GitHub renames a file it uploads, before a
  `devel` or `nightly` build moves its tag and deletes the files it does
  not name (`packaging/release-assets.sh`).

- A Cube heard from its own address and from a proxy is one found Cube,
  and serve following it by discovery stays at one of them: it moved to
  each answer in turn, every run (`docs/api-v1.md`).

- The settings file watch's test writes each content whole, renamed into
  place: a busy runner paused between truncating the file and writing it,
  and the watch saw two changes where the test made one.

- A `massimo backup` file and a store copy cut short by a kill or a full
  disk no longer replace a good backup or leave a partial database under
  the copy's name (`docs/store.md`).

- A pruned backup's id is never given to a later backup, so a list
  loaded before the prune can no longer delete or download another
  backup by its id (migration 0013; `docs/store.md` section 9).

### Security

- `massimo install` hands the files it wrote to the service user with
  `chown -h`: a link the service put in their place no longer has root
  give it the link's target.

## [0.13.0-alpha.2] - 2026-11-10

### Fixed

- `massimo install` over a running Windows service waits until the
  service's process has exited before it replaces `massimo.exe`, in
  place of failing now and then with "Access is denied".

- `make release-alpha` fetches the version tags alone, so a rolling
  tag that CI moved since the checkout last fetched it no longer
  stops it ("would clobber existing tag").

- A release commit is tested once, by its tag's run: CI's run of `main`
  skips it and makes no `devel` build under the release's own version.

- CI's macOS job no longer fails now and then with exit code 141: a pipe
  into `grep` reads to the end, so no writer is cut off.

## [0.13.0-alpha.1] - 2026-11-10

### Added

- Every release carries its build record, `massimo-build.txt`, listed in
  the signed manifest, and GitHub's build provenance of every file it
  publishes (`README.md`, "Installing").

- The site is deployed by `.github/workflows/site.yml` at every run of
  the release workflow, so that a push to `main` updates its docs; CI's
  `Site` job builds the docs of every pull request.

- `packaging/site/build.sh` builds the site without a key: the apt
  repository from a release's index asset, the pages, and the docs of
  every channel under `/docs/`, linked from the home; `make site`.

- A release has a flavour, and a box takes its channel's releases and
  every more stable flavour's; the rolling `devel` and `nightly` builds
  verify with a key of their own (`README.md`, "Versions").

- The setting `update.channel` chooses the channel a box follows, its
  build's flavour by default, and an update to another flavour keeps it
  (`docs/api-v1.md`, "GET /api/v1/update").

- Every push to `main` whose tests pass is published as the `devel`
  build, one release replaced in place (`GUIDELINES/project/CI.md`,
  "Releases").

- A `nightly` build, once a day, of the newest commit of `main` whose
  tests passed, if newer than the last one (`GUIDELINES/project/CI.md`,
  "Releases").

- A release carries its signed apt index, `massimo-apt-index.tar.gz`, for
  a site rebuilt without the key (`packaging/README.md`, "The apt
  repository").

- The event stream gives every event an id and resumes after the last
  one a client read, or says `resync`; the web UI resumes with it
  (`docs/api-v1.md`, "GET …/events").

- `massimo -no-env` reads no settings file, as `-env /dev/null` did,
  also on Windows (`README.md`, "Cube variables").

- `packaging/acme-dns-hooks/cloudflare.sh` is the DNS-01 hook of
  `serve -acme-dns-hook` for a zone at Cloudflare, with its token in
  `/etc/massimo/cloudflare.token` (`packaging/README.md`).

- The Debian package installs the DNS-01 hooks for Infomaniak and
  Cloudflare as `/usr/share/massimo/acme-dns-hooks/*.sh`
  (`packaging/README.md`, "Debian package").

- `massimo install -acme-directory <url>` sets the CA's directory for
  `-tls acme`, such as Let's Encrypt's staging one for a first try
  (`packaging/README.md`, "Install with `massimo install`").

- `internal/store/migrations/store.sql` is the store's complete schema,
  made from the migrations beside it and checked by `go test`
  (`docs/store.md`, "Migrations").

- The store's tests migrate a store written by each release since
  v0.7.0-alpha.1, kept as text dumps that `tools/store-fixture` makes
  (`docs/store.md`, "Migrations").

- The log keeps the server's own events beside the Cube's, each with
  its source, its level and the user who started it; the store's
  migration 0009 rebuilds its events table once (`docs/store.md`).

- The store's migration 0011 indexes the log's warnings and errors,
  so that a page of them reads those rows only, not the whole log:
  11 s at 90,000 events on a Raspberry Pi 1 before (`docs/store.md`).

- Benchmarks of the log's writer and pages in `internal/store`, also on
  a copy of a box's store, and `make store-bench` builds them for the
  Raspberry Pis (`docs/store.md`, "Measuring on a box").

- The log shows the server's start, stop, restart, reload, reboot,
  update, backups and prunes, and a Cube's new address or its leaving
  the LAN (`docs/ui.md`, "Log").

- Every change made through the API or `massimo user` is in the log,
  with who made it: a Cube named, a setting, a user, a role, a key
  (`docs/ui.md`, "Log").

- The log chooses a source, System, Configuration, the Cube or one
  device, a level and who made a change, kept in the address after
  `#log` (`docs/ui.md`, "Log").

- `serve` announces itself on the LAN by mDNS as `_massimo._tcp`
  (`-announce`, `MASSIMO_ANNOUNCE`); `massimo discover` lists the servers
  and marks a proxy among the Cubes (`README.md`, "Server").

- `ui/connect.html`, the apps' page: the servers, discovery, the
  fingerprint of a self-signed certificate, the biometric and
  notification switches; a browser sees it as the app's (`docs/app.md`).

- The web UI's Update works on a box the Debian package installed: its
  helper, enabled, upgrades massimo through apt from the massimo source
  alone (`packaging/README.md`, "Debian package").

- The web UI's Update works under Homebrew's service too: it runs
  `brew upgrade` as the service's user and restarts the job
  (`packaging/README.md`, "Homebrew").

- `serve -discover-listen <addr>` puts the discovery socket on another
  address than UDP 23272, for tests with a fake Cube (`README.md`).

- Notification rules on the Cubes' events, per user in the `notify`
  preference, and push subscriptions under `/api/v1/me/push` with the
  server's VAPID key at `GET /api/v1/push/vapid` (`docs/api-v1.md`).

- A notification is pushed by Web Push (RFC 8291, 8292) to the user's
  browsers and devices, UnifiedPush's too, and sent on the event stream
  as `notification` (`docs/api-v1.md`, "Notifications").

- 👤 → Notifications chooses which events notify and turns them on for
  this browser, and the page installs as an app, with a manifest and a
  service worker (`docs/ui.md`, "Notifications").

- The log says when Let's Encrypt issued or renewed a certificate by
  TLS-ALPN-01 or HTTP-01, as it does for DNS-01; `-tls-http` redirects
  to port 443, the one a router forwards (`README.md`, "Server").

- CI runs the tests on 32-bit ARM under QEMU, as the Raspberry Pi 1's
  core, and `make test-armv6` does the same where `qemu-arm` is
  installed (`GUIDELINES/project/CI.md`).

- `make deb-systemd-test` checks the package under a real systemd, the
  upgrade from v0.12.0-alpha.1 with the service running among its cases,
  and CI runs it on trixie and bookworm (`GUIDELINES/project/CI.md`).

- CI's macOS job installs on the template's settings first, the owner
  line run as printed, a loaded job restarted and a booted-out one left
  stopped (`packaging/launchd/template-test.sh`).

### Changed

- A release waits for CI's whole suite on its tag and takes its flavour
  from the tag's label, `stable` without one; the `channel:` line is no
  longer read (`GUIDELINES/project/CI.md`, "Releases").

- The release branch is `release/alpha`, moved by CI once the release is
  out; `make release-alpha` pushes only `main` and the tag (`README.md`,
  "Versions").

- The session handover and the 2026-11-05 review left `docs/` for
  `GUIDELINES/wip/`, its coding standard for the contract; the write
  test's plan is `docs/testing-writes.md`, its reports `docs/reports/`.

- The web UI's week programme editor is an element of its own,
  `<massimo-week-program>`, for a Home Assistant card to use too; it
  works as before (`docs/ui.md`).

- The role `integration` may configure: week programmes, temperatures,
  device settings; migration 0012 adds it where the role is still the
  seeded one (`docs/store.md` section 6).

- The Homebrew caveats and the settings template ask for nothing to fill
  in and name the first owner; `brew services restart` follows
  `brew upgrade` (`packaging/README.md`, "Homebrew").

- `massimo install` restarts a running service also on the template's
  settings and leaves a box that never ran for its owner, naming the web
  UI and a `massimo user add` line that runs anywhere (`README.md`).

- `MASSIMO_REBOOT` and `-allow-reboot` take on, true, yes, 1 or enabled,
  and their opposites, in any case, as `serve -help`, the settings
  file's template and the READMEs say (`README.md`, "Server").

- `massimo discover -json` prints an object with `cubes` and `servers`,
  no longer a list of Cubes; a serial heard from a Cube and from its
  proxy is listed twice (`docs/proxy.md`).

- `serve`'s wiring is the package `internal/serve`, which a program
  embedding the server calls as the command does; nothing changes for
  `massimo serve` itself.

- CI runs all four cases of the web UI suite on a pull request too, in
  four workers (`GUIDELINES/project/CI.md`, section 2).

- The log's metadata and config lines say what changed, and a reconnect
  is one line with the Cube's devices, rooms, firmware and duty cycle;
  the greeting's own lines are kept at debug (`docs/ui.md`, "Log").

- The apt repository's address is `https://massimo.metaworx.ch/apt`,
  under the project's site: the install routes, building from source,
  the first settings and the privacy policy (`packaging/README.md`).

- `make lan-test` checks discovery, the mDNS announcement and
  `discover` in Docker, against avahi, with a Cube's cable pulled and a
  second server's proxy (`tools/lan-test/README.md`).

- CI checks the announcement beside mDNSResponder and Windows' mDNS,
  and runs discovery's tests on Windows as well
  (`GUIDELINES/project/CI.md`).

- serve takes a silent Cube for lost and reconnects: after about 30 s
  without traffic, or two polls in a row unanswered; it waited three
  polls and 30 s (`README.md`, "Server").

### Fixed

- A client of the proxy that asks for the pairing state as soon as the
  Cube's end of pairing is relayed sees pairing ended, not still active
  (`docs/proxy.md`, "Pairing").

- The Debian package restarts a running service on an upgrade, also on
  the template's settings, and leaves a box that never ran stopped, even
  when a release changed the template's comments (`packaging/README.md`).

- A device list or a configuration the Cube client asked for is in its
  state when the command returns, so that a read right after sees it;
  a race test found the other order now and then.

- System settings' ↑ takes the page all the way to the top, where it
  could stop a few pixels short as the header grew back (`docs/ui.md`,
  "System settings").

- A Cube removed under System settings → Cubes is listed as found and
  not configured, no longer as a configured Cube that is disconnected,
  once discovery had heard it or serve had restarted since its add.

- A search, and the periodic discovery, list only the Cubes that
  answered it: one that no longer answers leaves the Cube choice and
  System settings → Cubes (`docs/api-v1.md`, "GET /api/v1/cubes").

- The log names a device by its S/N, with the radio address in expert
  mode, and a removed one by its type, S/N and name as it was; device
  routes take the S/N too (`docs/api-v1.md`, "Identifiers").

- A build from a release tag's checkout follows the tag's update
  channel, such as `alpha`, no longer `HEAD`, which has no releases
  (`README.md`, "From source").

- A self-signed certificate is valid 825 days in all, as Apple requires
  of one it trusts; the hour it is dated back made it 825 days and an
  hour (`README.md`, "Server").

- `massimo user` and `massimo store` print their help, or refuse wrong
  arguments, without creating a store in the data directory first.

- As the service user, without `-env`, the commands read
  `/etc/massimo/env` and the store in `/var/lib/massimo` from any
  directory, not a home's `.env` (`README.md`, "Cube variables").

- serve's proxy no longer answers discovery for a Cube it has lost,
  so other servers and the original software see the Cube go; serve
  stays findable by mDNS (`docs/proxy.md`, "Discovery").

- A device that joins during pairing is in the server's pairing state
  before a proxy client receives its N line; a race test found the
  other order now and then.

- The queue's observer test holds its first command until the next two
  are queued, as it assumed; under QEMU the armv6 job found the queue
  starting it first.

- `make fuzz` no longer fails a target on Go 1.26's own `-fuzztime`
  deadline, "context deadline exceeded" with no input written
  (golang/go#75804; `GUIDELINES/project/CI.md`, section 3).

- A finished restore no longer gets an automatic backup of the state it
  restored, which a backup check could take before the restored file
  became the reference; under QEMU the armv6 job found it.

- A Cube's loss and return are logged before their events, the loss
  also before the client reports the Cube lost, as `docs/proxy.md` says;
  under QEMU the armv6 job found the other order.

### Security

- The release build and the job holding the apt key restore no Actions
  cache, so that nothing another run wrote reaches a release
  (`GUIDELINES/project/CI.md`, "Releases").

- On Linux the service runs as `_massimo`, as on macOS: the package and
  `massimo install` rename their own `massimo`, spare a person's, and
  name the `chown` after an older takeover (`packaging/README.md`).

- `/var/lib/massimo`, the store, stays 0750 when the service starts;
  systemd made it 0755 at every start, so that every user of the box saw
  the names of its files (`packaging/README.md`).

- The web UI shows no self-signed certificate's fingerprint, which a man
  in the middle passes along; its notice, also in the sign-in dialog,
  asks to compare the browser's with `massimo tls show` (`docs/ui.md`).

- `serve -allow-reboot off` no longer allows the reboot: `serve` refuses
  an argument it does not take, and a switch takes its value after `=`,
  as `-allow-reboot=off` (`README.md`, "Server").

## [0.12.0-alpha.1] - 2026-11-08

### Added

- System settings → Maintenance reboots the computer, after a delay
  of 60 s or the one given, and takes the reboot back meanwhile
  (`docs/ui.md`, "System settings").

- `massimo install -reboot-helper` installs the root helper that
  reboots the computer; the Debian package ships it disabled
  (`packaging/README.md`, "Rebooting from the web UI").

- `serve -allow-reboot`, or `MASSIMO_REBOOT=on` in the settings file,
  lets the owner reboot the computer: under systemd and launchd through
  a root helper, as the Windows service by itself (README, "serve").

- `GET`/`POST`/`DELETE /api/v1/reboot` reboot the computer after a
  delay, for the capability `reboot`, which only the owner holds
  (`docs/api-v1.md`, "GET /api/v1/reboot, …").

- A user with keys only sets its first password in My profile, without
  a current one (`docs/ui.md`, "My profile").

- `GET /api/v1/store` and `GET /api/v1/config` show what `store info`
  and `config` print, secrets left out; System settings → Maintenance
  shows them (`docs/api-v1.md`, "GET /api/v1/store, GET /api/v1/config").

- `POST /api/v1/reload` reads the settings file again at once, as SIGHUP
  does; System settings → Maintenance holds it and the restart
  (`docs/api-v1.md`, "POST /api/v1/reload").

- Fuzz targets for the parsers of untrusted bytes, their seeds run by
  `go test`; `make fuzz` and a Fuzz job on pushes to `main` run them
  (`GUIDELINES/project/CI.md`, section 2).

- The log's range, kind and device are in the address after `#log`, so
  that a reload, a bookmark or a link opens the log with them
  (`docs/ui.md`, "Log").

### Changed

- My settings keeps "only on this device" in a column of its own at
  the right end of the settings' rows (`docs/ui.md`, "My settings").

- Expert mode shows a device's serial number beside its radio address,
  "S/N … · RF …", in the rooms, a room's configuration, pairing and the
  hidden devices (`docs/ui.md`, "Rooms").

- The Cube choice is a menu: closed the Cube's name and its connection
  as a plug, open each Cube's serial and address; the "connected" label
  is gone (`docs/ui.md`, "Header").

- The 👤 and ☰ menus show an icon per item, and the 👤 button's tooltip
  names who is signed in (`docs/ui.md`, "Header").

- The header stays at the top while the page scrolls, compacted, and
  System settings' title stays under it with a menu of its sections
  (`docs/ui.md`, "Header").

- System settings is a card per part at full width, Software update
  first, with a row of section buttons, cards that fold and stay folded,
  and ↑ (`docs/ui.md`, "System settings").

- The tests' fixtures and the recorded greeting carry placeholder radio
  addresses too, and `tools/identifiers` fails `go test` on a real
  serial, MAC or radio address in the tree (`AGENTS.md`).

- CI runs the race detector on `internal/server`, `store`, `cubelan` and
  `proxy` in a Race job beside Vet and test; `make race` runs it
  locally (`GUIDELINES/project/CI.md`, section 2).

- The workflows pin their actions by commit SHA; Dependabot proposes
  their updates and the Go modules' monthly, its commit messages left
  unchecked (`GUIDELINES/project/CI.md`, "Dependabot").

- Dependencies updated: actions/checkout v7.0.1, setup-go v7.0.0,
  upload-artifact v7.0.2, download-artifact v8.0.2,
  upload-pages-artifact v5.0.0 and deploy-pages v5.0.1.

- The update check and an update's download try again twice, after 2
  and 5 seconds, when GitHub answers 502, 503 or 504, gives no answer
  within 10 seconds or the connection fails before an answer.

- With `MASSIMO_GITHUB_TOKEN` set, a release's manifest, signature and
  binary come through GitHub's API as its list does, not from
  github.com's download pages (`packaging/README.md`, "Updating").

### Fixed

- A user's or role's head in System settings shows the name and the
  login or key apart, and the badges at the right edge, `you` first
  (`docs/ui.md`, "System settings").

- The backup list no longer shows a pending change next to the backup
  that has just covered it (`docs/api-v1.md`, "GET …/backups").

- Deleting a Cube's newest backup makes the one now newest the
  reference of its automatic backup, and deleting its last one takes a
  new one at once, without a restart of `serve`.

- A prune that removes a Cube's newest backup, as `backups.keep_newest`
  0 allows, does the same.

- A metadata block without bytes after its device list, as a LAN client
  may send it, gets none added when the server or the proxy writes it
  back (`internal/protocol/cube`).

- A stored password hash of another argon2 version, or with a salt under
  8 bytes, is refused as malformed, as one over the ceiling is
  (`docs/store.md` section 6).

- A Cube's duty cycle or free memory slots over `ffff` are refused
  rather than read as negative on a 32-bit system, as code scanning
  warned; the sign-in's key stretching reads its lanes at 8 bits too.

### Security

- A user changes only users whose role has no capability its own lacks,
  so nobody but an owner changes an owner; a manager sets other users'
  passwords with `passwords` (`docs/api-v1.md`, "Authentication").

## [0.11.0-alpha.1] - 2026-11-08

### Added

- The web UI's log has a choice of how far back: the last 20 events by
  default, 10 minutes, an hour, today, this week, this month or all
  (`docs/ui.md`, "Log").

- The store keeps each Cube's backups, gzip, pruned by reason and age
  as the `backups.*` settings say (migration 0005; `docs/store.md`
  section 9).

- The server backs a Cube up after a change, by hand and before every
  restore, and `…/backups` lists, downloads, compares and deletes the
  backups, which a restore takes by id (`docs/api-v1.md`, "Backups").

- System settings → Backup and restore in the web UI: the download, the
  server's backups with compare, restore and delete, and a restore from
  a file that shows its plan first (`docs/ui.md`, "System settings").

- The web UI warns under its header while the server is open, and says
  what closes it (`docs/ui.md`).

- `POST /api/v1/restart` restarts the server for the capability
  `restart` of owner and manager (migration 0006), an open server only
  from the box itself (`docs/api-v1.md`, "POST /api/v1/restart").

- System settings → Software restarts the server, follows it until it
  is back, and lists the settings that wait for a restart (`docs/ui.md`).

- `serve` reads its settings file again when it changes and on SIGHUP
  (`-sighup`), so `MASSIMO_API_TOKEN` applies without a restart
  (`README.md`, "Server").

- `serve -restart` (`MASSIMO_RESTART`) says when the server restarts
  for the API, stopping and exiting 75 for its service manager; `massimo
  restart` restarts the installed server (`README.md`, "Server").

- The web UI's header has a 👤 menu: who is signed in, My profile, My
  settings and Sign out (`docs/ui.md`, "Header").

- The web UI's settings are three pages: My profile with the own name,
  password and keys, My settings, and System settings behind ⚙
  (`docs/ui.md`, "My profile", "My settings", "System settings").

- The web UI keeps the page shown in the address, so that a reload opens
  it again and back and forward move between pages (`docs/ui.md`,
  "Header").

- The web UI's header reads the time with ↻, then the Cube choice, then
  the pages; below 600 px ☰ holds Log and System settings (`docs/ui.md`,
  "Header").

- The web UI's Rooms page says when the Cube is not connected or none is
  configured: the address tried, the last data and what to check
  (`docs/ui.md`, "Rooms").

- A sign-in by OPAQUE (RFC 9807) that sends no password, and the
  registration that sets one: `POST /api/v1/login/start` and `…/finish`
  (migration 0007, `opaque.key`; `docs/api-v1.md`).

- The web UI signs in by OPAQUE, the password kept in the browser, with
  `@serenity-kit/opaque` 1.1.0 in `ui/vendor/`; a user of version 1 is
  signed in with the password after it (`docs/ui.md`).

- `auth.password_login` in `/api/v1/settings`, a switch in System
  settings → Users: off, `POST /api/v1/login` is `403` and users sign
  in by OPAQUE alone (`docs/api-v1.md`, "GET and PUT /api/v1/settings").

- `GET /api/v1/cubes/{sn}/log` takes `since`, an RFC 3339 time, for the
  events at or after it (`docs/api-v1.md`, "GET /api/v1/cubes/{sn}/log").

- `-log-level debug|info|warn|error` or `MASSIMO_LOG_LEVEL` sets the
  level the commands log at, `info` by default; a change in `serve`'s
  settings file waits for its restart (`README.md`, "Server").

### Changed

- Passwords are hashed with argon2id at 19 MiB and two passes, about
  55 % of the time and 30 % of the memory of the 64 MiB before; an old
  hash is replaced at the next sign-in (`docs/store.md` section 6).

- A user add of a taken name or an unknown role, and a password set for
  a user that is not there, answer at once rather than after a hash
  (`docs/store.md` section 6).

- Every password the web UI or `massimo user add` and `user passwd` set
  is registered by OPAQUE, `auth_version` 2, and never sent: the server
  keeps a record and no hash (`docs/store.md` section 6, README.md).

- A user of `auth_version` 1 who signs in in the web UI is moved to 2 at
  once: the password crosses that once more and the hash goes
  (`docs/store.md` section 6).

- The web UI's log reads newest first, new events coming in on top and
  Older events at the bottom (`docs/ui.md`, "Log").

- The recorded greeting that the tests and CI's fake Cube load, and its
  UI-test copy, carry placeholder serials
  (`internal/protocol/cube/testdata/`, `tools/ui-test/`).

- CI runs the web UI's suite on a pull request only when it changes the
  UI, the suite or `ci.yml`, and then on two of its four cases; a push to
  `main` runs all of it (`GUIDELINES/project/CI.md`, section 2).

- The web UI's Log button shows a sheet, since three lines alone read as
  a menu (`docs/ui.md`, "Header").

### Fixed

- The web UI's Clear in the log sets the filter, the kind and the device
  back to all, in place of emptying the view (`docs/ui.md`, "Log").

- The web UI keeps a button that sends off, with a spinner, until the
  answer, and a Send off while nothing changed, so a second click sends
  nothing (`docs/ui.md`, "Rooms", "How the page is built").

- The web UI checks a new user's name while it is typed, and the users
  and roles routes refuse without the store's `store: ` prefix
  (`docs/ui.md`, "System settings").

- A request still being answered when `serve` stops is finished, and
  its audit row written, before the store closes (`cmd/massimo`).

- A stop of `serve` brings `massimo.db-wal` into `massimo.db`, also
  while another program has it open, and logs `store closed`
  (`docs/store.md` section 3).

- A lost Cube is logged and stored as `disconnected` once, not at
  every retry, and its return logged with how long it was down
  (`docs/api-v1.md`, "GET /api/v1/cubes/{sn}/events").

### Security

- A server that asks for no key answers only its local network, a
  reverse proxy's clients only with `-trusted-proxies`
  (`docs/api-v1.md`, "Authentication").

- An event stream ends within 30 s once its caller would not be let in
  any more, such as a revoked key or an open server's first user
  (`docs/api-v1.md`, "GET /api/v1/cubes/{sn}/events").

- The server refuses a write that another site's page sent, which an
  open server served: such a page could create the first owner
  (`docs/api-v1.md`, "Authentication").

- Password hashes run at most one a core at once, four at the most, and
  eight wait; a sign-in, user add or password change beyond them is
  `503` with `Retry-After` (`docs/store.md` section 6, "The lockout").

- An address signs in once at a time: a login while its previous one
  is checked is `429` with `Retry-After: 1`, and the web UI's dialog
  sends one sign-in at a time (`docs/api-v1.md`, "POST /api/v1/login").

## [0.10.0-alpha.1] - 2026-11-07

### Added

- The store keeps the Cubes' events (migration 0004), written in
  batches and pruned daily by `log.keep_days` in `/api/v1/settings`
  (30 days; 0 keeps them), so that the log survives a restart.

- The web UI's log pages back with "Older events" and shows one kind
  of event or one device, from the server's log, which reaches back
  across restarts (`docs/ui.md`, "Log").

- The web UI pairs a device in Settings → Cubes and puts it into a room
  with the room's settings; Devices without a room and the Devices tab
  remove one from the Cube (`docs/ui.md`).

- `massimo fakecube -pair <template rf>,<rf>,<serial>`: a device that
  joins pairing mode, and again after it was removed (README.md).

- `DELETE /api/v1/cubes/{sn}/devices/{rf}` removes a device from the Cube
  as the original software does, under `structure`; a client's `t:`
  through the proxy drops the devices from the server's copy too.

### Changed

- `GET …/log` pages back with `before` (an event's `id` or a time) and
  filters by `kind` and `device`, from the store; a `limit` above 1000
  answers 400, and `state` events lack `received` (`docs/api-v1.md`).

- `PUT …/devices/{rf}` gives a thermostat put into a room or moved the
  room's settings, as the original software does, with `configure`;
  `"copy": false` skips it (docs/api-v1.md).

### Fixed

- A stop of `serve` just after the Cube of the plain
  `MASSIMO_CUBE_ADDRESS` reported its serial no longer leaves the next
  start refusing "several cubes configured".

- A second update started on Windows while the helper reads the first
  answers 409, no longer 500 from the request file the helper holds.

- Two updates started at once, as from two tabs, write one request and
  answer 202 and 409, no longer 500 when both wrote the request file.

- A Debian package built between two tags holds the version its file
  name shows (`make packages`).

- The apt repository's keyring package is versioned by the time of the
  publish, so that its version only goes up, whatever the key's dates.

- The apt snippet's Signed-By names the keyring package's key, installed
  first, so that an extended key reaches the boxes (packaging/README.md).

- The release workflow pushes the Homebrew formula to the tap itself:
  the release it creates never started publish.yml (CI.md, section 6).

- The apt repository's setup names the `github-pages` environment's rule
  for the tags `v*`, without which every deploy is refused.

- Settings → Users shows a key just created, lists each token once, and
  one click on Create key makes one key.

- A redraw of Settings → Cubes no longer reloads an open Cube's pairing,
  which took the focus out of the pairing form being typed in.

- Hide and Show again in a Cube's panel keep what is typed in its form.

- A sign-in as the page starts, or after Log out, starts the page once,
  with one event stream instead of two.

- Log out takes the user's settings and colour schemes out of the
  browser, so that the next user neither sees nor inherits them.

- A colour scheme deleted in one browser no longer comes back from
  another that still had it (docs/ui.md, "Settings").

- A room's state arriving while its configuration is typed in no longer
  draws the tile again under the typing; it shows once the focus leaves.

- A switch point's time can be typed in full from the keyboard in the
  week programme; the editor no longer redraws after its first part.

- The log keeps the live events that come while it loads a page.

- Saving a user with an end date no longer sends the end date again,
  cut to the minute, when it did not change.

- A double click on Yes of a removal sends one request, and the page
  says it worked instead of reporting the second as failed.

- A language load that a newer choice has superseded no longer shows
  its error on the page in the newer language.

- An event that makes the page load again no longer leaves a failed
  load as an uncaught error in the browser's console.

- A new API key is no longer kept in its command's result, nor given
  out again by a replay of its `Idempotency-Key` (docs/api-v1.md).

- Behind a trusted proxy, a client's `X-Real-IP` no longer wins over an
  `X-Forwarded-For` entry that is not an address, nor a second
  `X-Forwarded-For` line over the proxy's (docs/reverse-proxy.md).

- Requests refused before anyone is known are one audit row per address
  and minute, with their count, and their bodies are not read
  (docs/api-v1.md, "GET /api/v1/audit").

- A user added under a removed user's name no longer inherits that
  user's settings and colour schemes (docs/api-v1.md).

- The Infomaniak hook hands its token to curl on standard input, not on
  the command line, and gives each call 30 seconds (packaging/README.md).

- A DNS-01 hook whose child keeps its output open no longer holds the
  order past the hook's two minutes; the child ends with the hook.

- `massimo install -no-update-helper` on Linux disables and removes the
  update helper an earlier install put there (packaging/README.md).

- An owner with an end date no longer counts as the owner left, so the
  last one without an end date keeps the box reachable (docs/api-v1.md).

- A DNS-01 order that ran out of time still clears its TXT record, and
  a clear that fails is always logged.

- An authenticated request writes the store's lockout only where its
  address or user name had failed checks, no longer on every request.

- `-tls acme` serves the first name's certificate to a client that names
  no host, so the update helper's health check no longer rolls back.

- `-tls acme`'s hourly check orders the ECDSA certificate browsers get,
  no longer a second RSA one, and the status shows the one served.

- `massimo install` with another `-tls` mode removes the variables of
  the one before, so serve no longer refuses to start after a switch.

- The update helper's health check over TLS on one of the box's own
  addresses (a specific `-listen`) no longer fails on its certificate.

- `massimo serve` stops on SIGTERM as on Ctrl-C, so a stop by systemd or
  launchd writes the pending log events and closes the store.

- A stop of the Windows service, as by an update or a reboot, waits for
  `serve` to write the pending log events and close the store.

- The update helper reports "failed" for every error after it took the
  request, so the web UI no longer shows the previous run's result.

- `massimo serve` takes the plain `MASSIMO_CUBE_ADDRESS` for the one Cube
  `MASSIMO_CUBE_SN` names, also beside a variable of its own (README.md).

- A serial in lower case in a variable's name, such as
  `MASSIMO_CUBE_keq0000000_ADDRESS`, is that Cube's again on Linux.

- The self-signed certificate's renewal keeps a name added with
  `massimo tls self-signed -names` (README.md, "Server").

- `massimo update -check` and the web UI say that a channel has no
  signed release, no longer that an old release has no manifest.

- `massimo update` downloads a binary for as long as a slow line needs,
  no longer cut off after two minutes; a stall ends it after one.

- An update check fetches no manifest of another channel's release, so
  a build from `main` no longer verifies thirty alpha releases each time.

- `massimo tls show` prints what `massimo config` prints of the TLS,
  the HSTS days and the names given included.

- `massimo user tokens <name>` lists a user's sessions and keys with the
  ids `user revoke` takes, so one key can be revoked alone (README.md).

- The TLS variables are named once for `massimo install`, `serve` and
  `massimo config`, which can no longer read different names.

- A command's step in `GET /api/v1/commands/{id}` no longer stays
  `queued` when the queue ran it at once (docs/api-v1.md).

- A radio command no longer waits for the store to record its step,
  which a busy SD card could delay by up to five seconds.

- A retry with the `Idempotency-Key` of a request the server's restart
  cut off answers 503, not a closed connection (docs/api-v1.md).

- A replay of a restore's `Idempotency-Key` answers the first `202`, no
  longer the run's outcome (docs/api-v1.md).

- `POST /api/v1/update`'s command is acknowledged with its 202, no
  longer `sent` until a restart, and its key replays (docs/api-v1.md).

- A Cube served by its address alone learns its serial without a data
  race with the handlers and discovery that read it.

- A Cube served by its address that reports the serial of a Cube added
  meanwhile stops, instead of taking its place beside it.

- A `t:` deleting several devices waits for the Cube's `A:` of each, so
  the next command no longer takes a late one as its reply
  (docs/proxy.md).

- A Cube's new address from discovery is dialled at once, with one
  connection, no longer after the minute of backoff the old address
  built up.

- A device whose greeting C line answered a re-read sent during the
  greeting no longer drops out of the server's copy.

- A pairing given up while its `n:` still waits in the queue is taken
  out of it, so the Cube no longer starts an inclusion nobody watches.

- The re-read after a configuration write is a step of its command in
  `GET /api/v1/commands/{id}`, so a failed one shows there.

- `massimo fakecube -pair`: the device no longer joins after `x:` or
  twice after two `n:`, nor once the connection is closed.

- A write no longer scans the commands table for its `Idempotency-Key`
  and for the retention: the key's index serves it, the prune is hourly.

- What counts as a thermostat is decided in one place, so the copy of a
  room's settings, the stale rule and the log can no longer disagree.

## [0.9.0-alpha.1] - 2026-11-06

### Added

- Store stage (c), the settings per user (`docs/store.md` section 9):
  kept per user and key for a role with the capability `preferences`
  (migration 0003), through `/api/v1/me/preferences` (`docs/api-v1.md`).

- The web UI's settings and colour schemes follow the signed-in user to
  every browser, each with a switch to keep it on this device only
  (`docs/ui.md`, "Settings").

- `massimo serve -tls files -tls-cert … -tls-key …`: TLS from certificate
  files, re-read when they change, with HSTS for a year (`-hsts <days>`);
  `massimo install -tls-cert … -tls-key …` installs them (README.md).

- `massimo serve -tls self-signed`: a certificate the server makes for
  the box's names, renewed 30 days before it expires; `massimo tls show`
  and the web UI's header show its fingerprint (README.md, "Server").

- `massimo serve -tls acme -tls-names <name>`: a Let's Encrypt
  certificate by TLS-ALPN-01, renewed by itself (`-tls-http :80` adds
  HTTP-01 and the redirect); the UI warns two weeks before an expiry.

- `massimo serve -tls acme -acme-dns-hook <script>`: the certificate by
  DNS-01 through a hook that sets the TXT record, wildcards included,
  no open port; `packaging/acme-dns-hooks/infomaniak.sh` for Infomaniak.

- `massimo serve -trusted-proxies <addresses or CIDRs>`: the client's
  address from `X-Forwarded-For` behind a reverse proxy, the stream
  unbuffered, the UI under a path prefix (docs/reverse-proxy.md).

- A Debian package per release (amd64, arm64, armhf for a 32-bit Pi OS),
  installed with apt, which then owns the binary: `massimo update` and
  the web UI show what is out (packaging/README.md, "Debian package").

- An apt repository on the project's GitHub Pages, one suite per update
  channel, signed with the repository key, with the keyring package;
  `apt upgrade` then follows the channel (packaging/README.md).

- A Homebrew tap, `brew install metaworx/massimo/massimo-alpha`, built
  from source and run with `brew services`; brew then owns the binary,
  as apt does (packaging/README.md, "Homebrew").

### Changed

- CI runs once per commit (a push to `main` or a pull request), and the
  Screenshots job runs in the Playwright image, without apt.

- The web UI's tests are a pytest suite (tools/ui-test/); CI's
  Screenshots job fails when they cannot run instead of skipping them,
  and keeps a failed test's trace, screenshot and video as an artifact.

### Fixed

- CI's Windows job sends the second `POST /api/v1/update`, which must
  be refused, on the first's connection: a second curl could start
  after the helper had stopped the service (GUIDELINES/project/CI.md).

## [0.8.0-alpha.1] - 2026-11-06

### Added

- Store stage (b) in `internal/store` (`docs/store.md` section 9):
  migration 0002 (`commands`, `users.auth_version`, `audit.command_id`),
  users with argon2id passwords, roles, tokens, the bootstrap, the audit,
  the lockout counters and the commands with their steps.

- `massimo serve` authenticates users: a bearer token names a user whose
  role grants what a route needs (`403` without), `MASSIMO_API_TOKEN`
  becomes the owner's key, the lockout survives a restart
  (`docs/api-v1.md`, "Authentication").

- `POST /api/v1/login`, `POST /api/v1/logout` and `GET /api/v1/me`: a
  session for a name and a password, 30 days from its last use, and who
  the caller is with the effective capabilities (`docs/api-v1.md`).

- The users, tokens, roles and capabilities routes: create, change and
  remove users and their API keys, reshape roles, disable a role or a
  capability, the first owner from the local network (`docs/api-v1.md`).

- The audit: every request that changes something, or tries to, is a row
  with who, from where, what and how it went, read with
  `GET /api/v1/audit` (`docs/api-v1.md`).

- Commands: every write request is a row with its steps on the Cube's
  queue, `Idempotency-Key` answers a retry without a second radio
  command, `GET /api/v1/commands/{id}` shows one (`docs/api-v1.md`).

- The web UI signs in with a name and a password or an API key, hides
  what the role may not do, creates the first owner from the local
  network, and manages users and roles in Settings (`docs/ui.md`).

- `massimo user add|list|passwd|disable|enable|token|revoke`: the users
  of the store from the box, beside a running `serve` (`README.md`,
  "Cube variables").

- CI runs the guidelines' checks on every push and pull request
  (generated documents, languages, revision records, headings, line
  breaks, the changelog against its tags, commit messages on a PR).

- `make ui-screenshots` takes the web UI's screenshot set; CI's
  Screenshots job runs the UI smoke test and uploads the set.

- A Cube found by the server's discovery shows whether it takes its
  address by DHCP, in the web UI and as `dhcp` in the API
  (docs/api-v1.md).

### Changed

- The colour-scheme editor takes typed or pasted hex values next to each
  colour, and its contrast badges stand before the colours, which now
  line up (docs/ui.md, "Appearance").

- The web UI loads the texts of the chosen language only
  (`ui/i18n/<lang>.json`), and the browser revalidates the UI's files
  by their ETag instead of downloading them again.

- The web UI's settings and room configuration share one row layout:
  the label at the left and the control at the right, a text field or
  a long choice on a line of its own (docs/screenshots).

- The web UI asks in the page, translated, before it removes a Cube or
  installs an update, instead of in a browser dialog; Settings → Cubes
  lists a found Cube with its firmware and age, as the header does.

- The release workflow reads the update channel from the tag's name
  (`v0.7.0-alpha.1` is on `alpha`) before the tag message's `channel:`
  line, so a message rewritten with the changelog keeps its channel.

- `make release-alpha` cuts the changelog's `[Unreleased]` into the
  release's section on `main` and tags with that section; `DRY=1`
  shows what it would cut, tag and push (README.md, "Versions").

- A GitHub release's notes are its tag's changelog section, then the
  sentence on the channel and how to install and verify a download.

### Fixed

- Writes from LAN proxy clients, such as the original software, get
  the server's follow-up re-reads and budget reconnect, instead of a
  stale copy of the device until the six-hourly refresh.

## [0.7.0-alpha.1] - 2026-11-06

### Added

- The store: `massimo serve` keeps the Cubes and its settings in
  `massimo.db` (SQLite) in the data directory (`-data`,
  `MASSIMO_DATA`), created at the first start, migrated with a
  `min_reader` rule that keeps a rollback of the binary safe, seeded
  from the settings file, with the Cubes found by discovery surviving
  a restart and a node identity (`node.id`, an Ed25519 key).

- `POST`, `PUT` and `DELETE /api/v1/cubes`, `GET` and
  `PUT /api/v1/settings`, and Settings → Cubes in the web UI: add,
  change and remove Cubes and the server's settings while it runs;
  a changed address reconnects, a changed proxy address restarts that
  listener, a hidden device applies at once.

- `massimo store backup|migrate|info` for the store, and
  `massimo config` says which values come from the store.

- `massimo netconfig` reads and writes a Cube's network configuration
  over UDP (static address or DHCP), with a broadcast recovery for a
  Cube on a wrong address; the protocol is confirmed on hardware.

- `massimo discover` shows whether a Cube takes its address by DHCP.

- `-direct` and `-no-direct` on every command: skip the configured
  proxy, or refuse the fallback to the Cube when the proxy does not
  answer; the fallback warns that it takes the Cube's only connection.

- Updates from the web UI on Windows: the service starts the update
  helper itself as a detached process; the CI Windows job exercises
  the API path and a rollback.

- `massimo legacy` shows the original software's Cube search lines.

- The designs of the store (`docs/store.md`), of what comes after it
  (`docs/server.md`) and of the Windows update path.

### Changed

- The first device list of a connection carries the greeting's time
  as `observed_since`.

- `serve -addr` runs without a store; the Cube and settings routes
  answer 503 then.

- The stale threshold is a server setting (`stale_after`) rather than
  a constant.

- A discovery answer no longer rewrites a configured Cube's row; only
  the discovery columns change, and only when they differ.

- `.gitattributes` keeps the embedded unit files, plists and scripts
  LF on every checkout; the protocol fixture keeps its CRLF.

- `update` removes `massimo.exe.failed` once a newer binary is in
  place, and a rollback tolerates a missing target.

- `massimo config` knows the update variables as names.

## [0.6.0-alpha.1] - 2026-11-05

### Added

- Colour schemes in the web UI: light, dark or system mode, three
  built-in schemes, a custom scheme with a contrast check, export and
  import as `massimo-scheme/1`.

- A restore API: a plan from an uploaded backup, the send checked
  against the plan's hash, progress on the event stream, guard rails
  for the duty cycle and the Cube's serial.

- An "Installing" section in the README per operating system, with
  the SmartScreen dialog as the Windows test saw it.

- The report of the Windows service tested on a real PC.

### Changed

- Both buttons of Settings → Software are greyed out while an update
  runs, also after a reload of the page.

- `.env.*` copies and `*.log` files are ignored by git.

## [0.5.0-alpha.1] - 2026-11-05

### Added

- State events say what changed and who changed it (the server,
  another program, someone at the device); the log view shows it as
  "window opened", "set 18.0 → 21.0", "reports again".

- `started_at` on `/healthz`; the web UI shows it in expert mode.

### Changed

- The web UI's Cube search uses the server's discovery API.

- Blue is the accent colour, red only for alerts.

- Device type and radio address show in expert mode only.

## [0.4.0-alpha.1] - 2026-11-05

### Added

- Discovery from `serve`: at the start, every 30 minutes and on
  `POST /api/v1/cubes/discover`; unconfigured Cubes in
  `GET /api/v1/cubes`, `cube_found` events, Cubes configured by serial
  follow their discovered address; "Search for new Cubes…" in the UI.

- Pairing: `POST`, `GET` and `DELETE …/pairing`, `paired` events,
  adding a paired device to a room, pairing through the proxy,
  inclusion mode in the fake Cube.

- After a write the server re-reads the device's configuration and
  reconnects once for a fresh budget when radiograms were pending;
  accepted commands and wakeups in the log.

- macOS LaunchDaemons for `install` and `update`, tested on a Mac and
  in CI; `MASSIMO_GITHUB_TOKEN` for the release check.

- Ages and stale warnings in the UI, the "Open" window badge on the
  tile, the event stream opened with tickets.

### Fixed

- The window contact's move and its link error, confirmed in the
  write test's step 7.

## [0.3.0-alpha.1] - 2026-11-05

### Added

- Timestamps per value: `received`, `last_seen`, `stale` and
  `observed_since` in the API; ages and greyed values in the UI.

- A lockout after ten wrong tokens a minute, and single-use tickets
  for the event stream (`?token=` on the stream deprecated).

- French, Italian, Dutch and Polish in the web UI, machine-translated
  and marked; `docs/ui.md`, using the web UI.

- `serve -refresh`: every Cube's snapshot re-read in full every six
  hours.

- `make ui-test`, a Playwright smoke test of the web UI.

- The Windows service: `massimo install` and `massimo update` on
  Windows, tested on a CI runner; govulncheck in CI.

- `internal/view`, `internal/cubeio` and `internal/env`: one read
  model, one place for writes that keep the snapshot in step, one
  reader of the command line's configuration.

### Changed

- "Hidden devices" is the one term; `-listen` names the listener on
  every command (the old flags are kept); the proxy refuses to delete
  hidden devices.

- `connected` means the greeting is in, and goes false on a loss.

### Fixed

- A reconnect right after `Ready` waits for the new greeting.

- A single Cube without a serial gets its proxy again.

## [0.2.0-alpha.1] - 2026-11-05

### Changed

- `install -listen` moves the API and web UI and is kept across
  installs.

- Releases: a new feature starts the next minor, a fix counts the
  suffix up.

## [0.1.0-alpha.12] - 2026-11-05

### Changed

- Development happens on `main`; `make release-alpha` promotes it to
  the branch `alpha`, the update channel of the alpha releases.

- Pre-releases are numbered past `alpha.9`.

## [0.1.0-alpha.11] - 2026-11-05

### Fixed

- `update` runs its smoke test in an empty directory.

## [0.1.0-alpha.10] - 2026-11-05

### Added

- `massimo install` sets `serve` up as a systemd service, with a root
  update helper; `massimo update` installs signed releases, with a
  health check and a rollback; an Update button in Settings.

- CI tests every push and publishes signed releases from `v*` tags;
  macOS and `linux-armv6` targets; the update channel; `make release`.

- Documentation for preparing a Raspberry Pi 1, per-Cube proxy
  addresses, moving networks, and measured resource use.

## [0.1.0-alpha.9] - 2026-11-05

### Changed

- MANU needs a known setpoint; pending radiograms count against the
  Cube's observed capacity.

- One state constructor and one metadata mirror for the API, `status`
  and backups.

- A constant-time token check and security headers on the web UI; a
  test that the OpenAPI description covers every route.

## [0.1.0-alpha.8] - 2026-11-05

### Added

- The design proposal, the background evaluation, the code review
  with the coding standard, and the session handover.

## [0.1.0-alpha.7] - 2026-11-04

### Changed

- The web UI: coloured badges, IS and SET icons, the info and cog
  buttons on the tile, icon pages in the header, accessibility.

- `massimo config` redacts the API token like the keys and IVs.

## [0.1.0-alpha.6] - 2026-11-04

### Added

- The room configuration area and the log view in the web UI; Cube
  names from `MASSIMO_CUBE_<SN>_NAME`; `GET …/log` with the last
  events.

## [0.1.0-alpha.5] - 2026-11-04

### Added

- Room and device configuration in the API: names, moves, device and
  room configuration, week programmes.

- IS and SET tiles with a chevron stepper, HOLIDAY, a refresh button.

## [0.1.0-alpha.4] - 2026-11-04

### Added

- The first web UI at `/`: room tiles with a stepper, the House tile,
  the device list, expert mode, settings with polling and the clock
  zone, a reload on a new server version.

- `serve -log` appends the log to a file.

- Documentation of the firmware extraction over JTAG.

## [0.1.0-alpha.3] - 2026-11-04

### Added

- Room 255 as the ghost room, `-show-ghosts` and `-no-ignore`,
  `DELETE …/rooms/{id}`, hidden parking rooms; the proxy hides ignored
  devices from clients and puts them back into metadata writes.

- `status` and the API count the radiograms the Cube still waits for.

- `serve -sn` serves one Cube; the proxy settings come from `.env`;
  the commands try the proxy first; `make tag`.

## [0.1.0-alpha.2] - 2026-11-04

### Added

- The server: one connection and one command queue per Cube, the JSON
  API, server-sent events, and the legacy launcher with the LAN lines
  derived from the original software's gateway calls.

- The LAN proxy: `serve` answers as a Cube on port 62910 with UDP
  discovery, so other programs and the original software connect to
  the server.

- The ignore list, the key lock (`PUT …/devices/{rf}/lock`), the
  `status` command with reported and ready flags.

- Backups record each device's live state; `restore -state` re-applies
  mode and setpoint; week programmes by weekday with HH:MM times; wall
  thermostats' display mode, offset, window-open and boost.

- Cube discovery, per-Cube variables (`MASSIMO_CUBE_<SN>_KEY`), the
  IV exchange over the LAN, `massimo config`, and the portal's probe
  mode.

- Documentation of the portal protocol, the PC software's portal
  client and the Cube's UDP protocol.

## [0.1.0-alpha.1] - 2026-11-03

### Added

- The Cube LAN protocol package, `massimo decode`, the portal crypto
  package with `portal-crypto`, the fake portal server and a LAN
  client command.

- Secrets from a `.env` file, `--version`, a Makefile with cross
  builds.

[Unreleased]: https://github.com/metaworx/massimo/compare/v0.7.0-alpha.1...HEAD
[0.7.0-alpha.1]: https://github.com/metaworx/massimo/compare/v0.6.0-alpha.1...v0.7.0-alpha.1
[0.6.0-alpha.1]: https://github.com/metaworx/massimo/compare/v0.5.0-alpha.1...v0.6.0-alpha.1
[0.5.0-alpha.1]: https://github.com/metaworx/massimo/compare/v0.4.0-alpha.1...v0.5.0-alpha.1
[0.4.0-alpha.1]: https://github.com/metaworx/massimo/compare/v0.3.0-alpha.1...v0.4.0-alpha.1
[0.3.0-alpha.1]: https://github.com/metaworx/massimo/compare/v0.2.0-alpha.1...v0.3.0-alpha.1
[0.2.0-alpha.1]: https://github.com/metaworx/massimo/compare/v0.1.0-alpha.12...v0.2.0-alpha.1
[0.1.0-alpha.12]: https://github.com/metaworx/massimo/compare/v0.1.0-alpha.11...v0.1.0-alpha.12
[0.1.0-alpha.11]: https://github.com/metaworx/massimo/compare/v0.1.0-alpha.10...v0.1.0-alpha.11
[0.1.0-alpha.10]: https://github.com/metaworx/massimo/compare/v0.1.0-alpha.9...v0.1.0-alpha.10
[0.1.0-alpha.9]: https://github.com/metaworx/massimo/compare/v0.1.0-alpha.8...v0.1.0-alpha.9
[0.1.0-alpha.8]: https://github.com/metaworx/massimo/compare/v0.1.0-alpha.7...v0.1.0-alpha.8
[0.1.0-alpha.7]: https://github.com/metaworx/massimo/compare/v0.1.0-alpha.6...v0.1.0-alpha.7
[0.1.0-alpha.6]: https://github.com/metaworx/massimo/compare/v0.1.0-alpha.5...v0.1.0-alpha.6
[0.1.0-alpha.5]: https://github.com/metaworx/massimo/compare/v0.1.0-alpha.4...v0.1.0-alpha.5
[0.1.0-alpha.4]: https://github.com/metaworx/massimo/compare/v0.1.0-alpha.3...v0.1.0-alpha.4
[0.1.0-alpha.3]: https://github.com/metaworx/massimo/compare/v0.1.0-alpha.2...v0.1.0-alpha.3
[0.1.0-alpha.2]: https://github.com/metaworx/massimo/compare/v0.1.0-alpha.1...v0.1.0-alpha.2
[0.1.0-alpha.1]: https://github.com/metaworx/massimo/releases/tag/v0.1.0-alpha.1
