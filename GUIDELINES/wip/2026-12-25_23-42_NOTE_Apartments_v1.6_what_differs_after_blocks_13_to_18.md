# NOTE Apartments v1.6: what differs after Blocks 13 to 18

Where Blocks 13 to 18 and items 1 and 2 of Block 19 went differently from the plan's text,
and what they leave open.

## Decisions the text does not have

D69-A, D70-A and D71-A were taken on 2026-12-25 as recommended, D72-A the same day,
D73-A and D74-A on 2026-12-26, D75-A on 2027-01-01.

- **D70-A holds for a link with `invite` alone** (Block 16).
  A link with `user=` and no code is a guest's that has a password:
  a server new to the app asks for it on the app's own sheet, as any link does.
- **D72-A replaces item 6 of Block 18, and the address in its item 3.**
  The step's id does not come back in the fragment.
  The tab that started keeps it in `sessionStorage`,
  and the way back is `#invite-back=<confirm code>` or `#invite-back-error=<reason>`:
  who follows a leaked address of the provider has no step.
  A guest that closes the tab on the way starts again with the code, which is not spent.
- **D73-A: items 3 and 4 of Block 19 are not built here.**
  AP HomePage Block 9 builds the apartments' cards and AP HouseSettings Block 10 the settings of all rooms,
  each in its own pull request once Apartments is in main.
  Block 19 ends with item 2.
  Until then who is limited to apartments keeps the apartment view as it is,
  and has no page for the settings of all rooms.
- **D74-A: the lines beside a setpoint change stay in a guest's log,**
  though they can tell a person from a program ("What main brought", below).
  They never say who, and a guest still reads that a command in its own room failed.
  The API document and the manual say so.
- **D75-A: a Cube's time zone rules are shown and can be corrected,**
  an addition to the zone check of Block 4.
  One of the owner's Cubes has its summer time begin at hour 0 in place of 2.
  The apartment said only that the zone does not match the rules,
  and nothing in Massimo showed or changed them.
  The Cube's page now shows the rules,
  and says how far, when and how long its clock is off,
  with a button that gives it the rules of the server's zone;
  the apartment's warning says the same and leads there.
  The rules are the original software's:
  for every zone March, Sunday, 2 and October, Sunday, 3.
  Massimo makes them for zones with Europe's summer time or none,
  and has none for the others.
  A Cube that holds them is right, in London or Helsinki too,
  where the zone check warned before.
  Open: whether the Cube sends its devices anything for it,
  and the first use on a real Cube.

## Deviations

- **The migrations are 0400 to 0405,** `min_reader` 405, not 05xx (Block 19 item 1):
  v0.21 has 03xx, and `0300_log_setpoints` brings `log.room_id` and its index.
  A development store that ran our old 0300 to 0305 does not open any more
  ("table devices already exists"), and a downgrade does not help:
  it is made anew, or replaced by a copy from before them. No release had them.
  The same holds for a store this branch made before it had main's `0303_log_settled`
  and `0304_config_run_steps`, though it opens:
  the store skips every number below the one the file is at.
  Without 0303 no line of the log can be written;
  without 0304 no restore of a Cube can be kept, and a rename of a room can answer `500`.
  A store of main at 0304 is raised as it should be.
- **A restore can limit a user** (Block 13):
  one whose role was a guest role before the restore, or in the backup, and is none after it,
  comes back with `users.scoped` set, owners excepted (as D56-A).
  Turning it off is one setting of the user.
- **No lookup for a user a provider creates** (Block 14, `email_mx`; items 3 and 4 leave it open):
  the provider has verified the address, and a DNS that fails would refuse the sign-in.
- **In the Android app the provider choice is not offered** (Block 18 item 9):
  Android opens the provider in its own browser, which cannot hand the way back to the WebView.
  The card says to use a browser. An app link for it would be a plan's work of its own.
- **No NOTE on AP HeatSource** (Block 17 item 8): its v1.3 has the rule in its own block.

## What main brought, for a scoped user

- **`set_by` has a value of its own for a scoped reader, `other`** (item 2):
  any user D64-A does not let it name, and a proxy.
  Such a line has no name, no command id, no params and no code, and `command=` does not find it.
  An integration that acts for the reader reads `user`, as the reader does.
- **The lines beside it can still tell a person from a program:**
  a write through the API leaves a `change` line, and `command` lines that name no device,
  a proxy's leaves `command` lines that name one.
  Another user's `command` and `unconfirmed` lines in a shared room carry a command id. No line says who.
- **The short list "Setpoint changes" stands in an apartment's view too** (item 2),
  in the ⋯ of a room, an RT and a WT, read from the apartment's log,
  for every role that reads it.
- **`partner` of a `linked` change is told only for a device of the line's own room,**
  as the server knows it when the line is read. Main no longer writes another room's device,
  but lines from before that and a device that moved later can still name one.
- **A Cube's accepted factory reset ends its rooms and devices in the store.**
  Where the Cube lists them again all the same, they come back in no apartment,
  and an owner puts them back: a guest never reads a new tenant's room by an old number.
- **The maintenance mode covers apartments, guests and open invitations.**
  `massimo maintenance on` makes no key for a user limited to apartments.
  An open invitation, or a provider's step, outlives the mode with the page's own reload,
  but not the sign-in with the maintenance key.
- **A guest's alerts come from the open rows of AP AlertsStored,**
  each read filtered by its rooms and stays in the store: the list, its level and its next page
  speak of its own alerts alone.
  Of the failed sign-ins the newest 1000 open ones of all names are read,
  so that a flood on other names can hide an older one of its own.
  The rooms of a Cube that is not served list no alerts, as for an owner.
- **An alert of a device's flag goes with the device:**
  a guest no longer reads it once the device is in another apartment's room.
- **The shared-LAN and the time zone alert settle once their cause is gone, recorded or not:**
  a restore can bring an open line back without the box's record of it.
- **The panel for all rooms offers "until the next switch" in an apartment's view too,**
  by the programme of each of the apartment's rooms, for a guest with `setpoint` as well.
- `user added -since` lists `apartment.update`, `apartment.room_add`,
  `apartment.stay_add` and `apartment.stay_update` too: each can widen what a user reaches.
- **A settings run stops where its starter is limited to apartments meanwhile,**
  as where it loses the right to configure.
- The lines of a settings run are not in a scoped log (AP HouseSettings Block 10: a resident sees its rooms' progress).
- `room_name`, a new room made by a device's move, answers `404`:
  a new room is in no apartment, and no plan says which it would join.
- **A restore of a Cube is a run of steps, and every room keeps its apartment through it,**
  aborted, resumed after a restart or retried: it removes no room, and matches them by number.
  Where the number has become another room's since the backup, the restore gives that room
  the old name and moves the devices into it, so that its apartment's guests see them.
  The plan shows the new name and does not warn. That was so before the runs.
- **A move of a restore asks the store before the device leaves its room,**
  and one that has begun waits for a store that fails, until it answers or the run is aborted.
  Main asks nothing there: with apartments, a list not written would leave the device
  with the guest of the room it left.
- **While a run holds a Cube's settings, a guest's writes of configuration, programme and lock
  answer `409 config_locked`** without the run and without who started it;
  temperature and mode stay free. The steps and the end of a restore are not in a scoped log.
- **The page holds the rooms of every Cube, for who reads Cubes,** and follows one stream of them all,
  the apartment's own beside it where one is shown.
  Where the user becomes limited to apartments while the page is open,
  all of it goes, and an answer that comes later is dropped.
  An apartment's rooms are held only while it is chosen:
  leaving it closes what is open on its tiles,
  and a value waiting or a write running still goes to it.
- **The home page of cards (AP HomePage, Blocks 6b and 6c) shows an apartment chosen as one card,**
  its own, in place of the Cubes' cards: always open, with the modes for the whole apartment
  in its head and nothing of a Cube.
  The title reads "Apartments" there, and always for someone limited to apartments.
  Cards of apartments beside the Cubes', the switch between them
  and one stream of all apartments stay with AP HomePage, Block 9.
- **"Cubes loaded at once" changes nothing for someone limited to apartments:**
  no route of a Cube is asked under any of its values.
- **The home page's row (AP HomePage, Block 7) is the title alone**
  where an apartment is shown and for someone limited to apartments:
  no Cube in it, no list of the cards, and it is not kept at the top.
- **The order of the cards is a list of Cube serials,**
  so the page of someone limited to apartments neither reads, shows nor sends it,
  and takes it from no answer of the server and from no other tab.
  Main's page sends only the settings that changed, so the server's order stays as it is,
  and is read again once the limit ends.
  A card moved in the same second in which the limit comes goes back to its place.
  A sign-out, or another user in the same browser,
  takes the order out of it with the other settings.
- **The header chooses no Cube any more (AP HomePage, Block 8),
  and keeps a choice of apartments alone** until Block 9 of that plan:
  **Cubes** first, for who reads Cubes, which leads back to the Cubes' cards,
  then the apartments.
  It is not drawn without an apartment,
  nor for someone limited to one apartment that is shown.
  Where it is drawn, the header takes a second row on a screen of 340 px or less,
  as it did with the Cube choice at 320 px.
  A problem chosen, or a room of a Cube opened from the log or a message,
  leaves the apartment.
  A Cube looked at on Cube settings, in the log, on Week programmes
  or on Room settings does not.
- **A factory reset is offered with an apartment shown too,** for who reads Cubes:
  Cube settings and System maintenance have a Cube choice of their own.
  Nobody limited to apartments is offered one.
- **Repeated failed commands that the proxy passes on are counted for each room**
  and settle the alerts of their own room alone.
  AP AlertsStored, Block 4, counts a room command of any room as one,
  as it names no device.
  A line that counts more of them is in no scoped log, alert list or stream:
  its first line stands for it.
  Where a stay begins within the five minutes of a count,
  its guest reads none of these failures until they are over,
  nor does a guest read those beyond the tenth different one in them.
  The rules' version is 3,
  so that a store of any earlier one is settled once more.
- **An apartment's room says whether its Cube is connected** (`connected`),
  for the flame and for the modes that cannot be sent: `false` only while the Cube is lost,
  so that a guest does not see a reconnect made on purpose. It is new to a guest that a short loss shows at once.
- **The pages Week programmes and Room settings and a room's reviewed Copy
  are not for who is limited to apartments,** whatever its role allows,
  and neither the menu ☰ nor a card offers them:
  `#programmes` and `#roomsettings` show the rooms, and the page asks for no run and no overview
  (D73-A: AP HouseSettings Block 10 builds the settings of all rooms for a resident).
  Who becomes limited while one of them is open loses it at once,
  with its choices, reviews and runs, the tab's stored choices among them.
- **In an apartment's view a run holds the settings of the tiles of its own Cube alone,**
  for who reads Cubes. A guest reads no run: its page learns of one by the refusal.
- **Midnight counts as a switch point for a guest too:**
  a week of one temperature has a `next_switch`, so "until the next switch" names a time there,
  and a change back at midnight reads as the week programme's in a guest's log.
- **A row of a move tells the guest of the room the device left no window either:**
  since main takes a contact of the device's new room alone, `window` reads `other` there, as `linked` does.
- **The texts for users that the plan puts into `docs/ui.md` and `docs/user-manual.md`
  are in `docs/use/`:** main split both. Ours are in `web-apartments.md` and `web-devices.md`,
  and in the page each other section moved to; what says how the page is built is in `docs/ui-internals.md`.
- A room the server makes takes over no deleted room's row, and so none of its apartments.
  A number that another program deletes and uses again before the server reads the list
  keeps its row: the list holds the number, the name and the master address alone,
  so that this cannot be told from a rename.

## Open

- **For the owner, on a phone:** the privacy text of the app host's `/add`;
  the page's button in Chrome, Firefox and Samsung Internet, the app running and not;
  no code in the device's log on Android 8 to 12; the camera's scan;
  "Open in the browser" on an iPhone, its certificate warning included.
- **D50-D's hardware test** waits for the owner's word.
- **`test_cube_save_after_the_sign_in`** (`tools/ui-test/test_sign_in_resend.py`)
  can fail on a host under heavy load, on main too:
  the page's own refresh, on its way as the session ends, meets a `401`
  that `watch.expected` does not list.
