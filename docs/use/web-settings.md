# The server's settings in the web UI

System settings: the Cubes, the users and what the server does.

## System settings

☰ → **System settings** holds what is the server's,
each part for a role with its capability;
a role with none of them has no such entry in ☰:
the viewer's, a guest's, the operator's.
The Cubes' backups are on Maintenance (**Cube backups**),
so a role with `backup` and none of these, the operator's, has Maintenance
and no System settings.

The page is a card per part, as wide as the page:
Cubes first, then Users, Roles,
and **Capabilities for every role** last;
from 900 px Users, Roles and Capabilities flow in two columns,
none split, the break where their heights put it.
The page's row stays under the header while the page scrolls,
with **Sections** at its right end (a bulleted list):
it lists the cards the role sees, marks the one in view and brings the one
chosen into view, opened.
It opens at ArrowDown and Alt+ArrowDown too, the focus on its first card,
and the arrow keys move between them, as in ☰.
A card folds with the button in its heading,
which also says what it holds at a glance (**up to date**, **1 served**,
**2 users**, **all on**, **3 kept**), also while it is folded;
the browser keeps which cards are folded.
A settings form of Users, Roles, Sign-in providers, E-mail, Integrations and Apartments
(a user's, a role's, an identity's, a provider's,
an integration's name and its maximum, an apartment's key and name, a stay's dates)
keeps what is typed in it until it is saved or reset:
through a change saved in another panel, the list read again,
the panel closed and opened again and another page shown;
its **Save** says its state, with **Reset** beside it,
as Cube settings' does (AP UnsavedMarks).
While one is unsaved, the card's head shows a pill with the disk, amber,
or red after a save that failed, each of its items naming the form,
which opens it, its panel opened and the focus in it, from any page;
and ☰ carries the mark, the worse of it and the log's,
its **System settings** the disk; so do ☰ and its **Cube settings** for a Cube's
settings unsaved (UnsavedMarks D24), which also have their panel's pill and the
header's problem list.
An item opens its card first where the card is folded.
A switch saved at once (the password sign-in, a capability for every role,
whether integrations may ask, an integration's **Enabled**) shows the position
chosen while its request runs and stays where the focus is; a second change
meanwhile sends nothing; refused, it shows what is stored again.
A switch or a list saved at once whose stored value is read after it is drawn
(**Accept passwords sent to the server**, **Eye button on password fields**,
**Integrations may ask to be registered**, **Announce on the LAN**,
the Cube intervals, the rows of the **Limits** card)
is disabled until a read has given it,
so that nothing is changed from a position the server did not give;
where the read fails it stays disabled until the page is shown again,
and a line says why, beside the row or, in **Users** and **Integrations**,
at the card's foot, for every switch and row named here;
**Users** and **Integrations** read the settings even where their list cannot
be read, and then the list's line stays.
A form that adds an item, the switches saved at once and a restore are no
settings forms and have none of it.

- **Cubes**:
  the Cubes the server serves, kept in its store;
  above them, for a role with `cubes`,
  the button **Search for new Cubes…**, which searches the LAN
  (about two seconds; the server also looks every 30 minutes by itself),
  turning meanwhile, and says what it found
  in a message at the page's foot (AP HomePage, D4-B):
  the number of Cubes found and not set up,
  with **Show**, for a role that may add Cubes,
  which opens the found list and stays until closed;
  or that none was found;
  a failed search as an error, with the server's reason.
  Where the search went well and only the list cannot be read after it,
  the message says what was found all the same,
  then why the list cannot be loaded,
  with **Show** only where the list as it stood holds one of the Cubes found.
  the card's head counts them, at every poll whether a panel is open or not:
  how many are served, those not connected as their signs show them
  (red "not connected" for a cross, amber "connection held" or "rebooting"
  for a triangle), the proxies that do not listen,
  the Cubes found at another address and those found and not served.
  At the top of the card, for a holder of `settings` and of `cubes` or `pair`,
  which the card itself needs (hidden otherwise),
  the proxy's switch for the server, **Proxy of all Cubes**,
  the setting `proxy.enabled` saved at once,
  with a line under it that says the proxy has no sign-in;
  turning it off asks first, under the switch, that the clients
  connected through the proxy, such as Home Assistant's `maxcube`
  and the original software, are cut off and that it can be turned on again;
  turning it on asks nothing,
  and choosing it on again while the question is open takes the question back
  and sends nothing;
  a refused change says why in the switch's line,
  and the switch is back as stored.
  Where `-proxy` fixes the proxy (`fixed_by`) the switch is disabled
  and its line says that the flag wins over the switch and whether a proxy runs
  (`in_effect`).
  It is read, with its `fixed_by`, each time System settings is shown
  and again where a change event sets `proxy.enabled` or the stream resyncs.
  Each is in a panel whose head shows the cube, the Cube's name,
  the serial and the address without the port, the duty cycle,
  the free slots and the radiograms pending,
  a pill with every problem of the Cube (its proxy,
  its settings file and its devices with theirs, as the header's),
  at the right end of the box that holds the name, the serial and the budget,
  left of the menu **⋯** where the role has one, which stays at the head's
  top right whatever wraps, or, where it does not fit beside them,
  under ⋯ and ending where ⋯ does ([The head row](../ui-internals.md#the-head-row)),
  led by the Cube's network sign,
  which stands for the green check where nothing else is wrong;
  a click on it opens its list and not the panel,
  the Cube's link in words its first row, "connected" too,
  and under them where its settings come from,
  all of it following every poll in place, whether the panel is open or not,
  so that an open problem list stays open, and opens with a click:
  its own badges as its top line (its link where it is not connected,
  a proxy that does not listen, a settings file that differs,
  a Cube found elsewhere than its fixed address, the source),
  a table of its facts for everyone who sees the panel (serial, address, port,
  firmware, radio address, the Cube's clock, duty cycle, free slots,
  pending and queued, following every poll; the serial,
  the address and the radio address copy with a click on them or their copy icon),
  and above the facts a notice with since when where the server knows why it is
  not connected (`link` of `docs/api-v1.md`, "GET /api/v1/cubes"):
  its lost connection held open until a time,
  so that it carries on when the network is back,
  the Cube still holding the server's old connection (it lets go after up to
  about 40 minutes, or a reboot frees it), or the Cube busy with another client;
  for a Cube not connected whose address lies outside this machine's networks
  (`other_network`), a notice as on Rooms, with the `cube network` line;
  and where discovery finds a Cube with a fixed address at another one
  (`found_elsewhere`), a notice with both addresses and since when,
  and **Use the found address** and **Follow discovery**,
  which save either at once (a Cube of `-addr` or `-sn` has the notice alone);
  the card's badge counts such Cubes;
  where few of the Cube's memory slots stayed free for an hour with nothing of
  the server's on its way (`slots_low`), a badge,
  amber **few memory slots free** below 5, red **memory slots full** below 2,
  and a notice with the free slots and since when,
  that they hold radiograms for devices that do not answer and that radio
  commands wait for free slots, pointing to **Reboot the Cube** in the menu ⋯ above,
  the owner's, which drops them; the log has its **memory slots** line,
  a warning below 5, an error below 2, until the slots are free;
  where the Cube's clock was more than 5 minutes off the server's at a greeting
  (`clock_off`, AP ClockWakeup v1.1, Block 3), an amber badge **clock off**
  and a notice that it was about so many minutes ahead or behind,
  what the Cube and the server said, since when,
  and that its programmes switch early or late,
  pointing to **Set the clocks** in the menu ⋯ above;
  the log has its **Cube clock** line, a warning until a greeting has it right;
  where its settings came from (the settings file, changed here,
  or for this run only), and the fields **Name**, **Address** (empty:
  the address the Cube answers discovery from, shown in grey),
  **Follow the address the Cube answers discovery from**,
  **Proxy address** (the address of this server other programs connect to for this Cube;
  empty: :62910 when it is the only Cube),
  **Serial in discovery replies** and **Show proxy clients the virtual wall
  thermostat of every room** (docs/proxy.md, "Virtual wall thermostats").
  Under the proxy address the panel says where the proxy listens,
  and for a listener that does not, a notice with the error,
  in the page's language as System info says it, and since when,
  the next try when the pointer rests on it:
  the server tries it again until it listens, at most 30 s apart,
  so an address the host takes on later needs no restart (docs/proxy.md);
  the panel's head and the card's badge count such listeners.
  Above the form, in the same cell and outside the form's element,
  for a holder of `cubes`, the Cube's own proxy switch,
  **Proxy for this Cube** (`proxy_enabled`), saved at once,
  so that Enter on it does not submit **Save** of the form's changes;
  turning it off asks first, under the switch, naming the Cube,
  that the clients connected through its proxy, such as Home Assistant's
  `maxcube` and the original software, are cut off,
  and that it can be turned on again; turning it on asks nothing.
  A notice under it says when the listener is stopped,
  by this Cube's switch or by the server's (`proxy_stopped`).
  Where `-proxy` fixes the proxy (`proxy_fixed_by`) the switch is disabled
  and its line says that the flag wins and whether a listener runs.
  **Hidden devices** lists the devices hidden besides those of room 255,
  each with its name, serial number and radio address and **Show again**;
  **Hide** takes a radio address,
  with the Cube's devices to choose from.
  A field not touched follows a value stored meanwhile
  (by another browser or the settings file);
  a field being edited keeps what is typed and says under it that the stored value
  changed, with the new value and **Take theirs**.
  **Save**, off while nothing differs from the Cube's settings,
  sends the changes, which apply at once:
  a hidden device leaves the tiles, the API and the original software,
  and a room that holds only hidden devices goes with it.
  The panel's actions are the items of one menu **⋯** in its head
  (AP Dropdowns v1.3, Block 12, D28-B; v1.4, Block 15),
  the head's right-most item, right of the problems pill
  (at the top right, whatever wraps:
  a pill that does not fit beside the name goes under ⋯,
  [The head row](../ui-internals.md#the-head-row)),
  on Cube settings and in this list alike,
  so that it is there with the list's fold closed too:
  **Pair a device**, **Set the clocks**, **Refresh the Cube**,
  **Search again**, **Repair…**,
  a separator, **Reboot the Cube** and **Remove**,
  each for the roles that hold what it needs,
  the separator only between two groups that both show,
  and no ⋯ for a role that holds none of them.
  A click in its box or in a question folds nothing, and Escape,
  Cancel and the end of what an item opened give the focus back to ⋯.
  **Repair…**, for a role with `repair`,
  opens the Cube's repairs in a row under the panel's facts and settings
  ([Repairs](web-rooms.md#repairs)), marked as current in ⋯ while they are open,
  and closes them again; the reset of every communication error of the Cube.
  **Refresh the Cube**, for a role with `restart`,
  reads the Cube again at once (`POST /api/v1/cubes/{sn}/refresh`):
  the server connects to it anew and reads everything it holds,
  as the periodic refresh does, and nothing goes by radio, so it asks nothing;
  it turns, ⋯ with it, until the answer,
  and the message line says the Cube was read again, or the error.
  **Search again**, for a role with `discover` (which `cubes` includes),
  shows while the Cube is not connected:
  it searches the LAN (`POST /api/v1/cubes/discover`),
  after which the server dials the Cube,
  at once or after the dial already in flight;
  it turns, ⋯ with it, until the Cube is connected
  or about 12 seconds are over,
  and the message line says so:
  the Cube is connected;
  or it is still not found (it did not answer the search),
  answered it but is not connected,
  is found at another address than its fixed one,
  or its connection is held open and no new one is made,
  each with the server's reason where it has one.
  It says nothing where the Cube was removed meanwhile.
  **Set the clocks**, for a role with `cubes`,
  gives the Cube the server's time (`POST /api/v1/cubes/{sn}/clock`),
  which the Cube sends on to its devices by radio:
  it asks first, in a box under ⋯, saying that the Cube and its devices
  take the server's time and what that costs of the radio budget:
  the estimate in points of the duty cycle, and how many devices answer
  (1 point each) and how many do not (3 points each), by the Cube's own
  state of them (`clock_estimate_pct`, `clock_devices_answering` and
  `clock_devices_silent`; AP ClockWakeup v1.3, D19-D),
  next to the points the duty cycle leaves before radio commands wait
  (`clock_room_pct`),
  and, where the estimate uses up what is left,
  that other radio commands then wait until the duty cycle falls again:
  the command waits for the queue's normal holds alone, not for that room,
  so the person decides (AP ClockWakeup v1.2, D16-A);
  the message line then says the Cube took the time,
  with the estimate and the budget, or that it did not take it, or the error;
  the server reads the Cube again 15 s later, and its clock's notice goes once
  a greeting has it right.
  **Reboot the Cube**, for a role with `cubes.reboot`,
  restarts the Cube (`POST /api/v1/cubes/{sn}/reboot`),
  which frees one that still holds the server's old connection at once:
  it asks first, in a box under ⋯, naming the Cube's serial,
  that it is gone for about a minute and its rooms refuse commands for a while,
  the radiograms pending as the Cube last said and when,
  which the restart drops,
  and for a Cube busy with another client that the client may take it back;
  the head's badge then says rebooting until the Cube greets the server.
  When a line of the server's settings file says something else than the panel,
  a notice names the line and **Take the file's value** takes it.
  **Remove**, for a role with `cubes`, once asked, stops serving the Cube;
  its settings and history stay in the store with its removed row,
  and it is listed as found while discovery hears it;
  the focus goes to the ⋯ of the Cube next in the list, else the one before,
  and on Cube settings to the title row's Cube choice, else its sections menu.
  Under the panels, what discovery found and the server does not serve is one fold,
  **Found on the network, not set up**, closed at first:
  its head the found Cubes' sign and how many Cubes and Massimo proxies; open,
  each Cube with its address, DHCP flag and firmware,
  "via proxy at …" where a massimo proxy answers for it,
  in expert mode its radio and MAC address and the gateway it uses, and **Add**,
  which serves a found Cube at once; a Cube that was removed has **Add as new**,
  a row of its own without the old history,
  and a **Restore** with the date for each removed row of its serial,
  newest first, its name in the label and the tooltip,
  which serves that row again with its settings and history (`removed`,
  `restore`);
  under a Cube whose address lies outside this machine's networks (`other_network`),
  a notice as on Rooms, with the `cube network` line;
  each Massimo proxy with its address,
  the Cube it serves and the Massimo server serving it,
  its name a link to the address its announcement gives (`host` of `docs/api-v1.md`),
  without **Add**: it is another server's,
  listed so that its Cube is not added twice;
  a Cube a proxy of another server serves names that server too.
  Under them, **Lines for the settings file**, a fold of its own
  with one copy icon for all of them, serve the Cubes too
  (`/etc/massimo/env` for a server installed with `massimo service install`,
  otherwise `.env`):
  the server serves a Cube once its `MASSIMO_CUBE_<SERIAL>_ADDRESS`,
  or only a `_NAME`, is there and the server has been restarted;
  with a name alone it takes the address from discovery and follows it.
  With several Cubes each also needs a `_PROXY` address (docs/admin/configuration.md,
  "Every variable").
  A Cube served for this run only (`server run -addr` or `-sn`) cannot be changed here.

  A Cube's panel has two groups under its head: its facts,
  and its settings with **Hidden devices** and **Save**;
  under both, a row with the pairing's progress and the repairs' box,
  there only while one of them shows;
  from 760 px the facts and the settings are side by side.
  **Pair a device**, in ⋯, opens the panel (the list's fold too)
  and shows the pairing time (60 seconds, at most 255,
  the longest a Cube keeps), the focus in it, and **Start**,
  which puts the Cube into pairing mode;
  the item is off while that form or a run shows,
  and the focus goes back to ⋯ at **Cancel**, at **Stop** and where the run ends;
  then the device's pairing button is pressed, as its manual says.
  A time out of range outlines the field in red as it is typed,
  the range in amber before it, and **Start** goes back to the field instead.
  A countdown with **Stop** runs while the Cube pairs,
  and each device that joins is listed with its type and serial
  (in expert mode also its radio address) and a form:
  **Name**, **Room** (one of the Cube's rooms,
  or **New room…** with a field for its name,
  shown at once where the Cube has no room),
  the name offered as a repair's listing offers one ([Repairs](web-rooms.md#repairs);
  RadioHealth.D200-A), the room's name, the device's type in the page's language
  and the lowest free number ("Bath radiator thermostat 2"),
  following the room chosen until a name is typed;
  a name longer than the 32 bytes the Cube keeps, the one offered included,
  stays as it is, outlined in red with the limit in amber above it,
  and **Put into a room** goes back to the field until it is shortened
  (RadioHealth.D201); a new room's name is offered to the device as a chosen
  room's is, **Put into a room** is held until the new room has a name that
  fits, and there is nothing to copy into it;
  and for a thermostat **Copy the room's settings**, on by default,
  shown where the role has `configure`, which the copy needs.
  **Put into a room** links the device with the room's other devices and lists it there;
  with the copy it also gets the room's state,
  the mode and setpoint its thermostats showed before it came
  (a room in manual stays in manual), and the room's settings,
  setting by setting and day by day of the week programme:
  what most of the room's other thermostats share,
  else its master's, its wall thermostat's or its first radiator thermostat's,
  one the Cube has no state for passed over (RoomMajority, Block 2),
  which costs up to two thirds of an hour's radio budget for a new thermostat
  (the **?** says how);
  the room's other thermostats with a state get its temperatures too.
  Without the copy the device keeps its own state and settings.
  The line under the form says how it went:
  the state the device took, the room's, or Massimo's setpoint to the room
  where one came while the device was linked,
  or auto on the week programme where the room had none;
  or that the Cube did not take it and whether it went to the whole room instead;
  what of the week programme was sent:
  none of it where the device's already was the room's,
  the days that differed with the rest already matching,
  or the whole of it (AP CopiedDays);
  or why no settings were copied,
  the room having no other thermostat or none the Cube has a state for;
  and the end of pairing is said too.
  A role with the capability `pair` but not `cubes`, the manager's by default,
  sees the Cubes' panels with the pairing alone;
  putting a device into a room needs `structure`.
- **Users** (with `users`, `passwords`, `guests` for the regular guests alone,
  or `integrations` for an integration's users, AP AccessEnds, D46-A):
  a user changes only users whose role has no capability its own lacks,
  and a holder of `integrations` also changes an integration's user whatever its
  role but one stored as owner, giving it only a role it outranks (D47-A),
  so nobody but an owner changes an owner, whose panel says so,
  and with `passwords` alone (a manager's) a panel offers the password alone;
  a user's role choice offers the roles the server says may be given to it (`may.roles`,
  AP AccessEnds, D3), so no owner but to an owner,
  and a new user's no `integration`, which no new user is given.
  Every user in a panel whose head shows the display name,
  the login apart from it and, at the right end
  ([The head row](../ui-internals.md#the-head-row)),
  the badges: **you** first,
  the role, the state, **keys only**, and what the user has of a second factor
  (AP SecondFactor v1.14, Block 19), each saying it in its tooltip:
  **2FA**, green, with a factor;
  **OTP**, amber, with a one-time code that is still good,
  beside **2FA** where the code stands for the password;
  and the second factor's icon, in red,
  where the user needs a factor, or the sign-in asks for a one-time code,
  and the user has neither.
  A user who signs in through a provider alone (`has_provider`) shows the red
  icon where the user needs a factor and has none, and is not "keys only"
  (AP SecondFactor v1.18, Block 28);
  a user with API keys alone and an integration's user have none of them;
  where a user has a second factor, whoever may set its password (`users`,
  `passwords`, or `guests` for a guest) and outranks it,
  signed in with a session (not an API key), has
  **Reset 2FA…** in the menu ⋯ of its panel's head,
  which asks first, saying that the user's sessions end
  and that signing in again takes the one-time code shown
  next; it lists the user's API keys, which go on working, with the switch
  **Remove them too**, off at first; then the code is shown, once
  (AP SecondFactor v1.14, Block 20; who may, v1.20, Block 31);
  one's own is turned off in My profile.
  Signed in with a session, the menu ⋯ at the top right of a panel's head
  (AP Dropdowns v1.3, Block 13) holds, for who may, **Reset password…**
  (for another user whose password the signed-in user may set: never one's own,
  which My profile's Change password sets, never an integration's user's),
  **Prepare 2FA…** (for whoever may set the user's password, for a user
  without a factor),
  which makes a one-time code and shows it once, asking first where it
  replaces a code that is still good,
  **Reset 2FA…**, **Remove the password** of an integration's user and **Remove**.
  A panel holds the fold **E-mail address** (AP Mail v1.0, Block 6; `Email`,
  `shared/email.tsx`, as in My profile) for a user whose address the signed-in
  user may set (`may.email`: an unscoped user who may set that user's password,
  and the user itself): the address with its badge, **Send again** for one that
  waits, **Save** and **Remove address**,
  and **Drop the new address** and the question before a removal of two,
  as in My profile.
  Another user's takes no password in the form; the page's dialog asks for the
  signed-in user's own. Set here, the address is not confirmed:
  only the user confirms it, with the link mailed to it.
  For any other user the panel shows no address.
  **Reset password…** (AP Dropdowns v1.4, Block 17) opens a box that floats from
  ⋯, a form of the same kind as a key's **Change…** (D7-C), with **Cancel** and
  **Save**, the focus in its password; what is typed stays in it while the box
  is closed by Escape, a tap outside or another page, until Cancel, a save or a
  sign-out. **Signs in with** starts at **Password**, which shows the new password
  typed twice, one eye for both, the rule's line under the first, the dice
  beside it and the line that says the two differ under the repetition;
  **Save** is off until the pair is acceptable, then registers it by OPAQUE in
  the browser, never sent, sends it, ends the user's sessions and closes the box.
  **One-time code** takes the pair away and says in its hint that the user's
  password stops working (only where it has one), its sessions end and it signs
  in with the code shown next; **Save** is then on at once, takes the password
  away, ends the sessions and shows the code once.
  **Key only – removes the password** (AP Dropdowns v1.6, Block 17, D56-D) is
  offered for a user who has a password to a holder of `users` who outranks it,
  and to none else (the manager's `passwords` sets a password and does not
  remove one): its hint says that the password, the second factor and a pending
  one-time code of the user are removed, its sessions end and its API keys
  stay, and, where the user has an account at a sign-in provider, that a
  sign-in through a provider stays; **Save** asks first
  (AP Dropdowns v1.7, Block 21, D63-B): a warning floats from **Save** that names
  what the user has and loses, the password, the second factor and a pending
  one-time code where it has them, and says that its sessions end and its API
  keys stay; its **Remove the password** sends an empty password, with no
  password asked, and the server takes all three with it in one step, writing
  the `second_factor_reset` warning where it takes a factor (D64-A), and
  **Cancel** and **Escape** send nothing and give **Save** the focus back.
  When the box is opened again after
  Escape with the code or Key only chosen, the focus is in the choice, the
  password being hidden, and with **Password** chosen it is in the password.
  A password the server asks the signed-in user's own password for is asked in
  the page's dialog, once, and not again for five minutes.
  In the panel the display name, role,
  whether it is disabled and a guest's end, with **Save**,
  off while nothing differs from the user, and **Reset**;
  the form has no password (D41-D): where the signed-in user manages the user
  no more than its password, the panel has the menu alone; **Remove**,
  in the head's ⋯ with the items above, which asks first, under ⋯,
  and opens a closed panel to do so; the user's sessions and API keys,
  a row each as under My profile, **Revoke** in its ⋯,
  which asks first as under My profile,
  a key made by another key naming it,
  and a revoke's message the keys that went with it, as under My profile;
  read when the panel opens and after every change of the users while it is open;
  in one's own panel the session or key the page is signed in with says **this device**,
  the key that session was made from **its key**,
  and Revoke on this device signs out, as **Sign out** does;
  in the app the key the phone keeps for the server says **this device's key**
  in whichever user's panel it is listed, as under My profile:
  the phone may keep a login of another user than the one signed in,
  and an administrator looking at that user's panel sees the phone's key rightly;
  the settings file's key says it comes from there and has no ⋯,
  as under My profile;
  a key's line says its life under the idle limit and its end date,
  as under My profile, and for who manages the user (AP KeyLife,
  D7-A) a key's ⋯ has **Change…**, its form in a box under ⋯ as under My profile,
  whose switch **Keep while unused** keeps it from the limit or holds it to it again,
  and whose field **Ends** sets, moves or removes its end date (Block 4, D4-A),
  with **No end**, the only field on an integration's key's row,
  which a holder of `users` or `integrations` sees in the integration's user's panel,
  and in one's own panel for one who manages nobody; with **Save**,
  off until a field is changed, and **Cancel**,
  the focus on the form's first field as it opens and back on ⋯ once it is
  cancelled or saved,
  never on the settings file's key;
  the key the page is signed in with, or the key its session was made from,
  changed as any, the password asked as under My profile;
  where the page does not manage the user,
  no No end on a key with an end date, nor a date after it (D10-A);
  a live key's ⋯ has **New secret** for who manages the user and in one's own
  panel (AP KeyLife, Block 5), asked first, as under My profile,
  on a key kept while unused for who manages the user alone (D10-A),
  never on an integration's key, a key that ended, the settings file's key,
  the key the page is signed in with, the key its session was made from,
  nor in the app on the phone's key; and the fold **New API key**
  (AP Dropdowns v1.3, Block 9), the first thing under the title, closed at first,
  with **Create key**, the field **Purpose**,
  the same switch for who manages the user and the fields **Ends**,
  empty for no end date, and **Only from**, empty for anywhere,
  with the switch **Manages other users without the password** while it is filled,
  as under My profile, in it; **Create key** shows the new key once,
  above the fold and outside it, and closes the fold again:
  from the read that follows it until the next, in that panel alone,
  kept nowhere; a key's new secret is shown there the same way,
  under its own words; it copies with its copy icon, as under My profile;
  an integration's user has no **New API key**; the fold's state is kept for each
  user's panel, through a redraw, and goes at a sign-out;
  where a sign-in provider is enabled, the user's identities at the providers,
  each with its e-mail, or its user ID there,
  and whether it is bound or waits for its first sign-in,
  what the provider said of it at the last sign-in (name, user name,
  groups) and when,
  **Change** of the e-mail or user ID while no sign-in used it,
  a settings form of its own in a box under it, with **Cancel**,
  closed by a tap outside with what was typed kept, as a key's Change… is,
  and, as that one, left open while it saves, **Remove** off then,
  **Remove**, which asks first,
  and **Assign** to the user, at a provider,
  by an e-mail or by the user ID there.
  **Invite a guest…** (AP Apartments v1.6, Block 15), the second item of the
  card's ⋯, is offered to whoever `POST /api/v1/invitations` takes: a signed-in
  session, not limited for want of a second factor, of a holder of `guests` who
  is bounded by a stay or a maker, or holds `apartments` too.
  Its form takes the name (checked against the rule alone, since a guest may be
  invited again), display name, role (the roles of `me.guest_roles`; where there
  is none it says so), the account's end, how long the code is good for
  (1 day, 7 days, 30 days, and until the account ends where an end within
  30 days is set) and a row per apartment with a switch and the dates, at 15:00
  and 11:00, a group named after the apartment;
  a scoped maker is offered its own current apartments, the only one chosen.
  The zone is named where it is not the browser's.
  A refusal is said under the name, the field or the apartment it is about:
  an account end half typed, a departure not after the arrival or already past
  are refused by the page before anything is sent.
  The card that follows says whether the guest was made, given a new code (the
  old one no longer works) or signs in as always with no code, warns where the
  user is disabled or ended, a stay is over, the address is private or has the
  server's own certificate, and shows the links for app and browser with their
  QR code, each with its copy icon and **Send by mail**.
  **Link without the code** shows the links with the name alone, the code beside
  them with its own Copy, and no QR code; without any link it shows name and
  code. The card says until when the code is good.
  The code is in the page only while the card shows it: a new version of the
  server does not reload the page while a card is open, and a password reset or
  another code closes the card.
  A guest's panel has a badge **Code until** with the code's end, and in its ⋯
  **New one-time code…** (whoever may set its password, signed in with a session;
  it asks first, since the password is removed and the sessions end, and shows
  the same card), in place of **Prepare 2FA…** for a guest with neither a
  password nor an account at a provider,
  and, while its invitation was never used (no sign-in yet, a good code),
  **Revoke** in place of **Remove**, which asks first; a guest's question says
  how to end the access alone, to a holder of `apartments`.
  **Add a user…**, for a holder of `users` or `guests`,
  an item of the menu **⋯** in the card's head
  (AP Dropdowns v1.4, Block 18; no ⋯ for a holder of `passwords` or `integrations` alone),
  opens the card and the form for one, the focus in its first field;
  its name is checked 2 seconds after the last keystroke and when the field is left:
  the letters a to z, digits and `. _ - @ + '`, starting with a letter or a digit,
  at most 254 characters, capitals taken as lower case, and not a name in use;
  spaces alone are no name.
  What the setting **Login names of new users** asks besides is the server's
  to say, at Create: the refusal goes under the name.
  **Signs in with** (AP Dropdowns v1.4, Block 17, the part `CreatePassword`
  Reset password… shares) offers, signed in with a session, a **One-time code**,
  chosen at first, a **Password** and **Key only** (no password: the user acts
  through API keys only; it removes nothing, so a holder of `guests` has it too,
  D58-A); signed in with a key, the last two;
  with the code or Key only there is no password field, and after **Create** the
  code is shown, once (AP SecondFactor v1.14, Block 20).
  **Create** sends nothing while the name is wrong,
  nor while the rule refuses the password, typed twice with its line under it
  and one eye for both, the focus then in it, nor while the two differ, the
  focus then in the repetition, nor with both empty, said as missing; a user with
  keys only is made by choosing **Key only**;
  Create turns until the browser has registered the password and the server has
  added the user.
  With `settings`, **Accept passwords sent to the server** switches off the
  sign-in that sends a password to the server,
  which the page uses for users whose password the server still hashes;
  the line under it says how many those are,
  and they cannot sign in once it is off until a password is set for them here;
  it says too that off, passwords are checked only in the browser (OPAQUE) and
  never leave it.
  Under it, **Eye button on password fields**, on by default (`auth.password_reveal`,
  AP MobileApp D84-A), offers the eye at the end of every password field,
  on every device; off, no field has one,
  and this page's fields lose theirs at once, the others' at their next look
  at the server.
  Under it, **API keys end unused after** so many days (`auth.key_idle_days`,
  AP KeyLife, Block 3), 0 for never, the default (D2-A),
  saved as the field is left, the users' line saying so;
  emptied, it goes back to the value stored,
  and a value that is no whole number of 0 to 3650 is refused in the field,
  its limit saying so, and not sent.
  Its line says that a key unused for longer ends at once, its session with it,
  that a key kept while unused and the settings file's key never end so,
  and an integration's key always does.
  On a server without users (FirstOwner D14),
  an integration's beside it or not (AP LooseEnds, D42;
  its list taken back by AP LooseEnds, D46),
  the head says **No owner yet** in place of the count (AP AccessEnds,
  D8) and the section says so instead,
  once its users are read or their read failed, with **Create the owner…**,
  which opens the sign-in card with its form, and no password sign-in,
  no panels and no Add a user; an integration's users are listed there,
  each a row with the name it is shown by and its badges,
  nothing to open or press,
  since anyone on the local network may change them (D7);
  the line above them says that they act through their integration alone,
  and **Open Integrations** under them shows the card that manages them (D9);
  while the server is kept open (Keep it open… of the sign-in card),
  **Keep this server open without an owner** follows, on: turned off,
  it is saved at once and stays in sight, off, for that showing,
  with the line that the page asks for the owner again at its next load;
  who is in is read again then, by the one read that asks for nobody,
  so nothing more happens at once (FirstOwner D31, D44).
  It is shown only while the server is kept open:
  keeping it open is the card's confirmation alone (FirstOwner D32).
- **Sign-in providers** (with `auth`, the owner's alone by default),
  explained by the ⓘ in its head: the redirect URI to register at a provider,
  the page's address and `api/v1/login/oidc/callback`, with its copy icon;
  every OpenID Connect provider in a panel, its name and key,
  **disabled** and **creates users** as badges, with its name on the button,
  issuer, client ID, client secret (written only:
  the line under it says whether one is set, or that it no longer opens,
  `identity.key` lost, and is to be entered again), scopes,
  **Allowed groups** (comma-separated,
  any where empty) and the **Groups claim** they are read from (`groups` where empty),
  **Enabled**, **Its confirmed e-mail address counts as the user's**
  (`email_counts`, on for a new provider; AP Mail v1.0, Block 6),
  and **Create users who sign in** with their role,
  which holds no administrative capability, and their e-mail domains; **Save**,
  which for an enabled provider first reads its discovery document and says what
  is wrong where the issuer is not reached or named otherwise, **Reset**,
  and, in the menu **⋯** at the top right of its head (AP Dropdowns v1.3,
  Block 10), **Remove**, which asks first, under ⋯, and opens a closed panel to do so;
  where the provider confirmed e-mail addresses of users (AP Mail v1.0, Block 6),
  the question holds a switch, **Also remove the … addresses this provider confirmed**,
  off as it opens,
  with the same line about a kept address under it,
  and **Save** of a change after which the provider vouches for them no more
  (its e-mail no longer counting, another issuer or client id)
  asks first, under the button, with the same switch;
  a client secret typed stays in its field alone, in no draft;
  **Add a provider…**, an item of the menu **⋯** in the card's head
  (AP Dropdowns v1.4, Block 18),
  opens the card and the form for one, with its key.
- **Integrations** (with `integrations`,
  the owner's and the manager's by default; docs/api-v1.md, "Integrations"),
  explained by the ⓘ in its head: with `settings`,
  **Integrations may ask to be registered**;
  each request waiting in a panel whose head shows its code,
  to compare with the one the integration shows,
  and **seen on the LAN** or **not seen on the LAN**; in it where it came from,
  its installation id, address, version and until when it waits,
  a switch per capability of the role `integration`, all on, for its maximum,
  `restart` on and off with why where `update` or `reboot` is on,
  as in a role's set, **Registered before as**,
  where an integration of its kind is registered, the same installation chosen,
  the switches then showing the maximum of the integration chosen,
  and all on again for a new integration;
  switches left as they are follow that integration's maximum and are not sent,
  so that the attach keeps it as stored; where the request's address is known,
  the switch **Take its key only from …**, naming it, off by default,
  which holds the key Home Assistant collects to that address (AP KeyLife v1.3,
  Block 11, D44-A), its line saying that the key is refused from any other;
  **Refuse**, which asks first, and **Approve**.
  Approved, the integration's panel says until when Home Assistant may collect its key,
  and the page reads that integration again, every 3 s in the first minute,
  then every 15 s, until it has: then it says so; once that time has passed,
  **approval expired** as a badge, why, and **Register**.
  After every change here Users is read again where it may be managed,
  so that it lists an integration's users as approved, named and linked,
  with the roles its maximum leaves them, without System settings shown again
  (AP AccessEnds, D10);
  the change's outcome does not wait for that read,
  a sign-out before it starts leaves it unsent,
  and of reads that overlap, the newest asked for is the one shown.
  Every integration in a panel, its name, **disabled**,
  **new installation** and **approval expired** as badges:
  its **Name** with **Save the name**, off while the name is as stored,
  and **Reset**,
  the name its users are shown under (the integration's own user's display name);
  its **Name in Home Assistant** where Home Assistant reports another, its id,
  installation id, address, version,
  when its key was issued and whether the LAN saw it,
  and **Key only from** with the addresses its key is held to, where it is;
  for a call from another installation, **Accept the new installation**;
  **Enabled**, saved at once,
  **Heating units visible to other integrations**, saved at once, off at first
  (`units_to_integrations`; its line says that the integration itself
  never gets its units back;
  switching it on asks for the password),
  its maximum, `restart` held as in a request's,
  with **Save the maximum** and **Reset**,
  its users (read when the panel opens), the system user first,
  each with its id's first eight characters, its level and when it acted last,
  and **Acts as**: its own user or a Massimo user,
  the one of the same name proposed, with **Link**,
  the choice following what is stored until it is changed,
  without the marks of a settings form (UnsavedMarks D25):
  Link also takes a proposal the select already shows,
  so it cannot be off while nothing is changed, and it is a command;
  for a holder of `users`, `guests` or `passwords`,
  which reads the users to link to:
  a holder of `integrations` alone sees who each acts as,
  without Link (AP AccessEnds, D46-A, Users alone); and **Revoke**,
  in the menu **⋯** at the top right of its head (AP Dropdowns v1.3, Block 10),
  which asks first, under ⋯, and opens a closed panel, reading its users,
  to do so; a request has no ⋯, its **Refuse** stays beside **Approve**.
  A request's maximum, once changed, and what it was registered as before
  stay as chosen while the integrations are read again,
  until it is approved or refused.
  Under them the Home Assistant installations the server saw on the LAN,
  each with its address as a link, or as text where it announced none,
  either with a copy icon, and **registered** or **not registered**;
  one not registered has **Register**,
  which opens Home Assistant's page that adds the Massimo integration
  (`<address>/_my_redirect/config_flow_start?domain=massimo`),
  and where Home Assistant announced no address first asks for it,
  filled in with `http://<its IP address>:8123`; with **Look again**,
  an item of the menu **⋯** in the card's head where the server looks
  (AP Dropdowns v1.4, Block 18),
  which turns ⋯ while it asks the LAN again, its line staying here;
  where the server does not look, why,
  naming Announce on the LAN and what to change: Off, Automatic on the loopback,
  a change waiting for the restart, or `-announce` or `MASSIMO_ANNOUNCE`,
  which decides,
  or, on a server an app carries, that **Other devices may connect** is off
  in that app, in words of the page's language (`shared/fixedby.ts`);
  with `settings`, **Open Maintenance**,
  but where the flag, the variable or the app decides;
  nothing of the LAN until the server's answer of what it saw has come.
  Where System settings is shown again before its reads have answered,
  or a panel's integration is read again,
  the integrations, the users to act as, the LAN and the open panels
  show the answers of the newest reads asked for, in whatever order they come;
  a newer read that fails leaves them as they were until the next.
  In **Users**, an integration's user is shown by its chain,
  "<the integration's name> › <its display name>", with ",
  as <login name>" where it is linked (AP StoreRaise v1.2),
  without its login name,
  and carries **integration user** (the integration's own,
  shown by the integration's name, **integration**);
  a linked one **acts as** the user;
  a user that integration users act as counts them as a badge and names them,
  by their chains, at the top of its panel.
  An integration's user acts through its integration alone (AP LooseEnds, D1):
  its panel has no password field,
  no new key and no identity to assign or change,
  a line saying it has no sign-in of its own in their place,
  and **Remove the password**, in the head's ⋯, which asks first,
  where it holds one from before; its role,
  disabled, its display name and Remove stay,
  and a key it holds from before is listed with Revoke;
  the integration's own user and its system user offer no Remove:
  removing the integration in Integrations keeps them.
  Its role choice offers, of the roles the caller outranks,
  those within its integration's maximum, and **integration**,
  which it is given back by a caller that outranks it (AP AccessEnds, D3, D5,
  D47-A); a role stored beyond the maximum stays chosen and offered,
  with the line under it that the user acts within that maximum all the same,
  as the server says (`may.beyond`),
  never under a role within it the caller does not outrank,
  until another is saved,
  and so does a role chosen and not yet saved where the list read again no
  longer offers it (D4).
  A holder of `integrations` without `users` or `passwords`
  sees Users with every integration's user but one stored as owner, and itself,
  each in its panel as above, its controls as the server says (`may`):
  the display name, the roles it outranks within the maximum, disabled,
  the end, Remove, and Revoke and Remove of what it holds from before;
  not Remove the password, which needs `users` or `passwords`,
  and no Add a user (AP AccessEnds, D46-A, D47-A).
  My profile of one, in with such a key,
  says the same line in place of the password,
  and offers no new key and no Link.
  The log's lines, a command's detail and its audit row name who
  started them the same way ("…, by Home › Anna, as anna"), and the
  log's user filter lists the users so.
- **Apartments** (with `apartments`, which the owner holds by default and any role
  given it does, no role seeded with it, and no integration;
  docs/api-v1.md, "Apartments"; AP Apartments v1.4, Block 4),
  between Integrations and Roles, the capability's alone: its card is hidden
  from anyone without it, and nothing is read for them.
  The card's head counts the apartments, and its menu **⋯** holds **Add an apartment…**,
  which opens the card and a form with the focus in its **Key** (1 to 32 lower-case
  letters, digits, `_` and `-`, starting with a letter, sent in lower case)
  and **Name**, **Create** and **Cancel**; a key taken is said in the page's language.
  Each apartment is a panel: its head shows its name, its key and badges for
  its rooms, for lost rooms (a warning), and for the stays now and coming, and a
  menu **⋯** at its right end holding **Remove**, which asks first,
  a warning under ⋯ that names what goes (the rooms leave it, its users' stays keep
  their dates and are listed as "removed apartment"), and opens a closed panel to do so.
  In the body, read top down:
  a notice where a room is lost (its room or its Cube was removed, or a restore left
  it out), which stays until **Take out** has removed the lost room;
  the settings form, **Key**, **Name** and **Time zone**
  (optional: empty takes the server's zone,
  whose name shows as the field's placeholder and in its hint;
  a text field with the zone names the browser knows as its list,
  `Intl.supportedValuesOf`, and any text accepted,
  a name such as `Europe/Zurich` or an offset such as `+01:00`;
  the server says whether it loads, `apartment_zone_bad`;
  the form that adds an apartment has it too)
  with **Reset** and **Save**,
  kept by the apartment's uid like any settings form, so that the unsaved dialog lists it;
  under it a **warning** (a notice) where the apartment's answer carries
  `time_zone_mismatch`: the zone in use does not match the rules of the Cube
  (its name where the Cubes are read, else its serial) and its rule names,
  such as CET/CEST;
  **Rooms**, a row each (its name and, for a lost room, a **lost** badge, with ⋯
  at the end of that line, then its Cube, or for a lost room what is left to do;
  ⋯ holds **Take out**), and **Add a room…**, a picker over the rooms of every
  Cube the server reads now, each Cube a group under its name, the rooms
  the apartment holds left out, a room chosen put in at once;
  and **Stays**, each user's, a row each (the user, the state **now**, **coming** or
  **over**, ⋯ at the end of the line, then its local dates as the server keeps them,
  `2026-12-24 15:00`, no zone arithmetic in the page),
  and the form that adds one: **User** (the login name), **Arrives** and **Leaves**,
  each a date and a time, the times starting at 15:00 and 11:00 so that a changeover
  day has two guests, a date left empty meaning none, and the apartment's zone under them
  (`time_zone` of its answer; the date and the time typed are sent as one local text,
  `starts_local` and `ends_local`, `2026-12-24T15:00`,
  which the server reads in that zone;
  AP Apartments v1.4, Block 4, D51-E).
  A stay's ⋯ holds, top down, **Change dates…** (which fills the form) and
  **End now** for a current one, **Change dates…** and **Remove** for a coming one,
  **Remove from the list** (a purge) for one that is over; each asks first
  but **Change dates…**, a warning under ⋯.
  The stays work (AP Apartments v1.5, Block 12 lifted the guard of Block 4,
  which greyed every stay part): the form's fields, **Add stay** and each ⋯
  item are live, and a stay written ends the guest's open stream at once.
  Everything else works against the server's real routes.
- **Roles** (with `roles`):
  every role in a panel with its display name and its **Capabilities**,
  a fold (a `Foldable`, AP Dropdowns v1.3, Block 9) closed at first,
  its summary saying how many switches show on,
  the capabilities the role holds and those it holds through another
  (restart with update or reboot), following the draft,
  with a switch per capability inside it, the owner's all on and off
  and its fold closed as the others';
  the fold opens by itself where the role's set holds an unsaved change or
  differs from what the server stores meanwhile (its notice **changed
  meanwhile** is inside it), and where the unsaved dialog or a section's pill
  opens the role; **Reset** does not close it; its state is kept for each role,
  through a redraw, and goes at a sign-out;
  a new role's form keeps its grid unfolded,
  `restart` on and off with why where `update` or `reboot` is on,
  since each includes it (docs/api-v1.md, "Authentication"),
  in a new role's form too; what is held alone is not saved,
  `mail`, the owner's alone, has a switch in the owner's fold only,
  and beside the switches the switch **Guest role** (AP Apartments v1.6,
  Block 13), in the new role's form too, with a note that a guest role is
  always limited to its apartments, sees nothing until it is in one and holds
  only the guest capabilities (those outside them show off and cannot be
  changed, and saving takes them out of the set);
  below the switches, in a role's panel and in a new role's form,
  a role with `guests` that lacks a capability the built-in guest role holds
  (`units.read` for a role made since the units came)
  is told that its users cannot invite or manage users of that role,
  naming the capabilities it lacks, until they are switched on
  (D29-D, AP HeatSource; no refusal, and Save is not held back;
  not on the built-in guest's own panel, nor where it is no guest role);
  turning it on for a role with users asks first from **Save**, naming how
  many then see only their own apartments, and turning it off asks for the
  password
  (the server's ask),
  **Save**, off while nothing differs from the role, **Reset**,
  and **Add a role…**, an item of the menu **⋯** in the card's head
  (AP Dropdowns v1.4, Block 18); the owner cannot be changed.
  The menu **⋯** at the top right of the role's head
  (AP Dropdowns v1.3, Block 10) holds, in this order,
  **Disable** or **Enable** (with `roles.disable`),
  and **Remove**, which asks first, for a created role nobody has.
  **Disable** asks first, as a warning, where the role has users,
  **Enable** never;
  where the change would make users need a second factor,
  the question of who they are floats from ⋯.
  The owner role has no ⋯, and a role that offers nothing has none;
  a built-in role has none for a holder of `roles` without `roles.disable`;
  an item opens a closed panel to ask in it.
  A role that holds a capability that needs a second factor has the factor's
  icon as a badge in its head, and every such capability has it after its
  label, in a new role's form too (AP SecondFactor v1.14, Block 19);
  the icon is the one chosen under Appearance,
  its tooltip "Needs a second factor".
- **Capabilities for every role** (with `capabilities`):
  a capability a row (none for `mail`, the owner's alone),
  with a switch that switches it off for every role but the
  owner, the second factor's icon after the label of one that needs it,
  and in a column headed **needs 2FA** a switch that says so
  (AP SecondFactor v1.14, Block 20): such a capability is off for a session
  until it has given a second factor, and such a session changes no switch of
  the column.
  Each is saved at once, and off while its request runs;
  refused, it shows the capability as stored again and the roles' line says why.

### A change that makes users need a second factor

Marking a capability, a role's **Save** or **Enable**, enabling a capability
and a user's **Save** can make users need a second factor who have none
(AP SecondFactor v1.14, Block 20).
Where that is you too, a dialog first asks how:
**Set up now**, which sets your factor up there,
or **Later, with a code**, after which the code is shown once and your
sessions have what needs the factor off until you give it;
**Cancel** changes nothing.
Then, where it is others, a question floats from the control that asked,
naming them, with "has a code" or "sets it up at the first sign-in" where that
holds, and how many more you may not see;
**Require it** makes the change, **Cancel** leaves everything as it was.

### E-mail

How to set up mail, and what the server mails, is in
[web-email.md](web-email.md#e-mail).

The card **E-mail** (`#sys-mail`, a part, `ui/src/mail/`; AP Mail),
after Sign-in providers, shows to the owner alone,
and not on a server without users.
Its form has the switches **Send mail** and **Security notices** first
(under the second, while off, a standing line that nobody is told of changes),
then the smarthost, port,
connection, user name, password, CA certificate (PEM text),
sender name and address, reply-to address and the two limits, and **Save**,
which sends the changed fields and, as every change that gives access,
may ask for the password.
A change of where mail goes or in whose name, a password typed,
a limit per hour or day lowered, and switching **Send mail**
or **Security notices** off, ask for it every time,
and a user without a password is told to set one first
(`mail_needs_password`).
The switch **Password reset by mail** shows, while on, its warning
and the roles left out of it; turning it on, or taking a role back in,
by a user without a password is refused,
and the form's line says to set one first (`mail_needs_password`).
A password that is new, or an account newly an owner,
counts for all of these only 24 hours later
(docs/api-v1.md, "Mail", "The wait"):
until then the form's line says from when it does, as a date and time
(`mail_password_too_new`).
Once the server has had a way in, it is said beforehand:
to an owner without a password in **Set a password**,
and in another owner's **Reset password…**,
in **Add a user** with the role owner, other than Key only,
and in a user's form where the role is raised to owner.
The password's field is always empty: the line under it says none is stored,
one is set, or the stored one can no longer be read,
and, while the server's fields differ, that saving forgets it.
Below, **Send a test mail to** takes an address and says
whether the smarthost took the mail or at which step it stopped,
with its reply where it gave one,
or why the server sends none now
(five in ten minutes, twenty a day, or the server's limit used up);
it goes by the saved settings, and says so while the form has changes.
While the server has no `https` public address, a line above the form says
that no mail with a link is sent and names `MASSIMO_PUBLIC_URL`.
After a restore of the users, or of another mail server,
a block above the form says that mail is off
for that reason and how many mails wait, with **Dismiss**
(mail stays off; it asks for the password);
the switch **Send mail** reads off, and switching it on
and saving sends what waited.
The block says that after a restore through a server already in use
an owner whose password or role it changed does either only 24 hours later,
that a restore on the box with the server stopped starts no wait
(docs/api-v1.md, "Mail", "The wait"),
and that `massimo server mail off` on the box keeps mail off at once.

The **security notices** (AP Mail v1.0, Block 7; `internal/server/mail_notices.go`)
have no part in the page but the owner's switch above: a user cannot turn them off.
The server mails one to a user's confirmed address,
and for seven days after a change or removal to the old one too,
when the password is set, changed or removed, a one-time code is given,
the second factor is turned on or off, reset, its recovery codes renewed,
one of them used, the code entry closed or a session unlocked by a one-time code,
an API key is made or given a new secret,
a provider's account linked or removed (by removing the provider too),
the address changed or removed,
a provider's account no longer vouching for an address (kept or removed),
the user disabled or enabled, its end later, a limit of it lifted,
its role or its role's rights changed,
an owner added, or an account made an owner or given a way in,
by somebody else (told the other owners),
the second factor after a provider sign-in switched, a key widened,
a provider's issuer or client changed, sessions ended by another or all by the user,
the users restored from a backup,
or a reset of the second factor asked for at the sign-in (Block 8).
It also mails every enabled user one notice of an invalidation for all,
a command's too (`invalidated`; AP IncidentTools v1.3, Block 8;
docs/server.md, "Invalidating for all"),
which goes with the switch off too,
and names no one who acted and no client's address.
It names the account, the time in the server's zone, the client's address
and who acted (a login name, an API key of one, or a sign-in to the account),
in the recipient's language, and holds no secret, no link
and no text a key's maker chose.
A login name stands in quotation marks, with a space on each side
of each dot and `@`, so that no mail program makes a link of it;
a provider is named by its key.
A password's stored form renewed at a sign-in has a subject and intro of its own.
A disabled user is told too.
One wrong code sends none, and a mail that cannot go changes nothing
of what it reports.

### A link from a mail

A link from a mail opens the page with `#mail=<token>` (AP Mail, Block 5).
The page takes the token out of the address at once, in `<head>`
(`readMailLink`, `boot.js`), asks the server what the link does,
which consumes nothing, and shows it in a dialog (`signin/MailLink.tsx`)
with one button, which alone does it.
A link that confirms an address asks for the user's own sign-in first,
and the dialog names the address.
A link that drops an old address (Block 6) asks for that sign-in too
and names the old address alone;
there **Cancel** is the default button, beside **Drop the old address**.
