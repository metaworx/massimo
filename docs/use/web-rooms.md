# The home page of the web UI

The Cubes' cards, their rooms' tiles, what they show and set, and repairs.


## The home page

⌂ shows a card for each of your Cubes.
With one Cube the card is open; with several they are closed,
and the browser remembers which you opened.
An apartment chosen in the header has one card of its own instead
([Apartments and guests](web-apartments.md)).
A closed card has a line per room: a flame, filled while the room is heating,
the temperature measured, the temperature set, and the room's name.
Open a card with its name to see its rooms in full
and to change them.

With several Cubes a row at the top holds a button for each card that fits,
and the list button at its right end holds all of them;
on a phone the list button alone.
Press one to open that card and bring it into view.
The filled button is the card you are looking at.
Where that card's button does not fit in the row,
the list button is filled instead.

You can put the cards in your own order:
**⋯** on a card has **Move up** and **Move down**,
and **☰** → **Personal settings** → **My settings** lists them under
**Order of the cards**.
The order follows you to your other browsers where your settings do;
switch on **only on this device** there to keep this browser's own.

With several Cubes on a small box, the page may load one Cube at a time:
one card is open, opening another closes it,
and a closed card shows no room lines and no mode.
What you have typed stays for when you open the card again.
The switch is under **☰** → **Maintenance**, **Cubes loaded at once**:
**Automatic** picks one at a time on a Raspberry Pi 1 or the first Pi Zero.

At the top of each card is the mode the house is in: **AUTO**, **MANU**,
**HOLIDAY**, or **Mixed** where the rooms differ
(on a wide screen, a button for each).
This is where you set the whole house or some rooms:
press the mode and choose, or press its button, ECO and COMFORT among them.
Nothing changes until you press **Send**.
A click beside the panel closes it while you have changed nothing in it;
after that, **Send** what you chose, or give it up with **Cancel** or Escape.
The signs beside a card's name tell of an open window, a weak battery
or a device that is not reached by radio.

A card drawn in grey belongs to a Cube the server cannot reach at the moment.
Its mode and temperatures are the last ones known.
Its **⋯** offers **Search again**, if you may use it.

After the Cubes' cards stands the card **Heating**, where the server holds a
heating unit that an integration provides and you may see units.
It has a block per unit: its name, its values, and those the unit groups
under a caption each.
A unit is drawn in grey, with a line that says which, while it is unavailable
(with when it last changed)
or while its source has not been connected for 15 seconds.
Its last values stay readable.
If you may control a unit, a value it lets you set has a control with a
**Save** of its own, and its actions are buttons;
an action with parameters opens a small form, and one the source marks so
asks before it is sent.
A command goes to the unit's source:
the page shows **Waiting for the unit's source…** until the source has
answered, then **Done**, or why it was not.
These lines show on the page where you pressed, and go as it is reloaded.
While a unit is drawn in grey its controls are off.

Who may rename has **⋯** → **Names** on the card.
It shows, in place of the units, a fold for each with the unit, its groups,
its values, their choices and its actions, each with **Edit**:
**Name** is the name everybody sees, and the globe under it holds one for each
label language.
A name emptied and saved gives back the source's.
An action's parameters and their choices keep the source's names.
The card is not shown in an apartment's view,
nor to a user limited to apartments.

## Rooms

The page at ⌂ (**Home**), titled **Cubes**, shows a card per Cube.
A single card starts open, several start closed;
the browser keeps what was left (`massimo.cards`),
and a Cube added later starts closed without closing the others.
Without a Cube, a notice says that none is configured,
with a button to System settings → Cubes for a role with `cubes`.

**The row** under the header holds the page's title and, with several Cubes,
an entry for each card with the cube and the Cube's name,
and at its right end the list's button (a bulleted list, called **Cubes**),
whose menu holds every card.
It stays at the top while the page scrolls, as the settings pages' rows do.
The entries are those that fit on one line, the first ones in the order of the
cards; the others are hidden, from the Tab key and a screen reader too,
and are reached through the list.
On a screen up to 600 px wide the row has the title and the list's button alone.
An entry, of the row or of the menu,
opens its card, brings it under the row and gives its name the focus
(under `page.cubes_loaded` `one` the other card closes).
The entry of the card in view is filled: the last card whose top has passed
under the row, the first before any has, as the settings pages' lists mark;
and a card asked for stays marked while it is in sight,
until you scroll, press a key or press elsewhere.
Where that card's entry does not fit in the row, the list's button is filled instead;
on a phone it stays plain, and the list marks the card.
Marking scrolls nothing.
With one Cube the row is the title alone and does not stay at the top.

**The order of the cards** is yours.
A card's **⋯** holds **Move up** and **Move down**
(the first card has no Move up, the last no Move down),
and My settings lists the cards with the same two buttons
(see [My settings](web-account.md#my-settings)).
The row, the menu, the cards and every choice of a Cube go by it.
Cubes it does not name, such as one just added, come last,
as the server lists them;
a Cube that is gone keeps its place for when it is back.
A card that moves is not drawn anew: what is typed, ticked or open on it,
and a Send under way, stay, the focus stays with it,
and a screen reader is told its new place.
The order is the setting `order` of the `ui` preference
([Preferences](../api-v1.md)), kept as every setting is.

Where an apartment is shown, and for a user limited to apartments,
the row is the title **Apartments** alone:
no entry and no list, and it does not stay at the top.
The page then shows that apartment's card alone,
and for a user limited to apartments never a Cube's
([Looking at an apartment's rooms](web-apartments.md#looking-at-an-apartments-rooms)).

**A card's head** has the button that opens and closes it,
with the cube and the Cube's name, then the Cube's signs,
the **mode in effect**, and **⋯**, on the shared head row (below).
The signs are the Cube's own and those of the problems of its devices,
as the pile draws them, and an open window from the moment it opens.
The disk of unsaved changes is not among them:
while a form of the Cube's settings or of its rooms' is unsaved,
a small disk lies on the lower right corner of the cube,
amber, red after a failed save.
It takes no room, so that nothing on the page moves when it comes or goes.
Where the head is narrow, the signs and the mode take a second line,
the signs under the name.
A long name takes a second line and is not cut.

The mode in effect is that of the Cube's rooms with an RT or WT,
a boost counted as MANU.
Below 900 px it is a badge, **AUTO**, **MANU** or **HOLIDAY** where all rooms agree,
else **Mixed**, dashed, whose menu offers ECO, AUTO, COMFORT, MANU and Holiday
and marks the mode in effect.
From 900 px it is those five as buttons:
AUTO, MANU and Holiday are filled where in effect and dashed where rooms differ;
ECO and COMFORT never fill.
Where no RT or WT has reported a mode, the badge says **Mode** and no button is marked.
The badge or a button is the only way to the commands for the whole Cube:
a choice opens the Cube's panel (below) as a floating box under the mode in the head;
nothing is sent before **Send**.
While the Cube is not connected, they show the last mode read, greyed,
and say "Not connected" where pressed.
For a user who may not set temperatures the mode is a plain sign.

**⋯** says when the Cube was last read, to everyone,
and holds **Cube settings** (of this Cube, for `cubes` or `pair`),
while the Cube is not connected, **Search again** (for `discover`),
which searches the LAN and connects at once,
for `configure`, once the Cube has a serial number,
[**Week programmes**](web-programmes.md)
and [**Room settings**](web-roomsettings.md),
the pages of those names at this Cube's rooms alone
(their address with `?cube=<serial number>`),
and, with several Cubes, **Move up** and **Move down**.
Where Search again goes while it has the focus, ⋯ takes it.

**Closed**, a card has a line per room:
the flame, the measured and the set temperature, and the name.
The flame is filled where an RT whose values are current reports an open valve,
an outline where none does,
and a dash where that is not known:
the Cube not connected, every RT stale, or no RT.

**Open**, a card has, in this order:
for a Cube that is not connected, the notice below;
the note of radio commands not yet acknowledged;
in expert mode the duty cycle, free slots, commands pending and queued;
the summary of the Cube (below) with the flame and "Heating in 2 of 6 rooms",
every room with an RT counted;
a tile per room, each with its flame, edge to edge on a phone;
and the devices without a room.
An open card's tiles stay drawn while it is closed,
so that what is typed, ticked or open is kept.

While a card's rooms are missing for more than 2 s, or their last read failed,
a line on the card, open or closed, says so, muted while they are only missing,
in the error colour with the error of a failed read.
The page opens the event stream before it reads the rooms,
so that what changes after a read is told;
where the stream has not opened within 1 s, it reads them without it,
and again once the stream opens;
after such a wait in vain it does not wait again until a stream has opened.
Where a card goes with the focus in it (its Cube no longer served),
the focus goes to the next card's name, else to the page's title.

The card of a Cube that is not connected is greyed, its values the last the server had,
and its closed card says so with the time of the last read.
Open, it has a notice inside, naming the Cube by its name
and giving its serial: first why,
where the server knows (its connection held open,
or the Cube refusing the server, as in System settings → Cubes),
the address the server tries,
when the Cube last sent data (or last answered discovery), and what to check,
a Cube serving one client at a time, or,
for a Cube whose address lies outside this machine's networks (`other_network`
of `docs/api-v1.md`), that the server reaches it only through a router,
that a Cube without a DHCP lease uses 192.168.0.222,
and the `massimo cube network` line with its serial that gives it a fixed address,
which copies.
For a role with `cubes` its button opens System settings → Cubes.

A look at a Cube, its card opened or worked in,
makes it the one seen last
([The Cube seen last](web-basics.md#the-cube-seen-last));
it empties nothing on any card.

Where the page loads one Cube at a time
([One Cube at a time](#one-cube-at-a-time)),
one card is open at a time.

**A write goes to the Cube of the card it was made on**,
whichever Cube was looked at since:
a value stepped, a form opened before the choice,
a panel's Send to its last room,
and a Copy to the Cube it was chosen on.
A room number and a radio address repeat across Cubes,
so what a tile keeps and a panel's unticked rooms are kept by Cube and room.
An apartment's card keeps them by the apartment.
Leaving an apartment, for another or for the Cubes' cards,
closes what is open on its tiles and its panel,
and keeps a value waiting to be sent, a write under way
and a wait for the thermostats,
each still going to the apartment it was made in.
The Cubes' cards keep what is open on them while an apartment is shown,
but for a panel, which closes unless its **Send** is under way.
Where a tile's setpoint, mode or lock, **Wake up**, **Delete room**, **New batteries**,
a device's **Lock**, **Remove** or **Put into a room** without a room,
or **Make them match**
is answered for a Cube whose card is closed,
the page's message line says how it went,
with the Cube's name and, where there is one, the room's
(for **New batteries** the device's),
as they were at the tap.
The latest five failures stay, a line each,
until another message takes the line, its × or a sign-out;
a success goes after its time and takes no failure away.
A panel's Send says it there
where its panel is closed as the last room is answered, by **Cancel** as well,
naming the rooms that failed, or, where none did, every room.
A failed read of the rooms is said below them and taken back once a read works.
A form's **Save** is not said there: the header's problem list names it.

Every room has a tile:

- **The setpoint row** under the room's name holds IS, SET and the chevrons:
  IS at the tile's left edge, the chevrons at its right edge, SET between them.
  Each temperature has its icon with its short label under it, then its value:
  IS, IST, ACT., ATT., IS or RZ. and SET, SOLL, CONS., IMP., DOEL or ZAD.
  in English, German, French, Italian, Dutch and Polish;
  the values are as large as the tile's width allows,
  smaller in a narrow tile, such as one of three columns,
  so that the row fits its tile in every language, the labels whole;
  a label too long for the space would be cut, its icon kept.
  Nothing of the row leaves the tile or lies over another part of it.
- **The full term** of IS and of SET shows in a tip under its icon
  at a tap or a click on the icon with its label, or Enter or Space there,
  "Measured temperature" for IS and "Set temperature" for SET.
  The icon with its label is a button, shown at every width,
  also where the chevrons wait for a hover;
  a screen reader names it by its label and then the full term,
  "IS measured temperature".
  The same again or Escape closes it, the focus staying on the button,
  and Escape closes the tip alone: an open holiday form stays.
  A tap outside the tip closes it too, the focus going where the tap went,
  and so does a change of page.
  One tip is open at a time, and one with the page's menus:
  opening a tip closes an open menu, and a menu that opens closes the tip.
- **IS** is the room's temperature,
  its virtual wall thermostat's (docs/api-v1.md, "The virtual wall thermostat"),
  which every client shows: the wall thermostat's,
  else the median of the radiator thermostats',
  or their mean where the room's setting says so.
  Under it is how long ago the server received it ("12 min", "5 h", "3 days");
  the tooltip has the exact time.
  "≥" means the value was already there when the server connected to the Cube,
  so it may be older.
  Radiator thermostats send the measured temperature only now and then,
  mostly after the valve moved.
- **Icons in the tile's head** say what is wrong in the room, each in its colour
  and with its mark (see
  [Signs, texts and buttons](../ui-internals.md#signs-texts-and-buttons)):
  the radio, a Wi-Fi fan or a tower as you choose (My settings),
  a device that lost its link (amber, a triangle, the badge **link error**,
  its tooltip the original software's sentence:
  "The radio communication with another MAX! device in this room is disturbed."),
  or the Cube could not reach (red, a cross, the badge **communication error**,
  its tooltip the radiogram that failed, where the server gives it,
  by its technical name and code:
  "Last radiogram that failed: TimeInformation (0x03)");
  a battery, by the level the server keeps, in words that say what to do:
  "Batteries weak, replace soon" in amber, "Batteries low, replace now" in red
  (their kind in the problems' tooltip: "batteries to replace");
  an alarm clock, a thermostat whose clock is off by the server's estimate
  at the switch points of its week programme (`clock` of a device,
  AP ClockWakeup v1.1, Block 5): **clock 20 min behind** or **ahead**,
  amber from 15 minutes, red from 30
  (the server's settings `clock_warn` and `clock_error`),
  its tooltip that the programme switches early or late and that
  **Set the clocks** on the Cube's page gives the Cube and its devices the server's time,
  its age when the switch point that told it was seen (its kind in the problems' tooltip:
  "clock off");
  a clock not known, as after new batteries or before two switch points agree,
  shows nothing;
  an open window, the opening sash or the paned window as you choose,
  a window contact reporting it:
  blue for its first 5 minutes, then amber with a triangle,
  red with a cross after 10
  (the server's settings `window_warn_after` and `window_alert_after`,
  Maintenance → **Limits**, see [Maintenance](web-maintenance.md#maintenance)),
  and at a change of them, from this page or another, the sign follows at once;
  an hourglass, amber, a device that has not shown a write by its deadline
  (`docs/api-v1.md`, "Writes confirmed by the devices"):
  five minutes after a setpoint, a key lock or a display mode,
  about six after a setting or a week programme;
  its badge **not confirmed**, its tooltip what the device does not show and
  what it shows, "mode (shows auto), setpoint (shows 20.0 °C)";
  nothing while the write is pending, and it goes once the device shows it
  or a newer write replaces it;
  crossed arrows, the room's thermostats in different modes;
  a pause sign, amber, a room whose commands are discarded until every device
  has reported since the Cube started, its devices that have not with the badge
  **not reported**, or **out of date** with its age as the device's row says it;
  the clock, amber, values not seen for long (below);
  the sliders, amber, where the Cube and its room list differ (below);
  a suitcase, a room on holiday, which is no problem but is listed there.
  A tap on them lists the devices concerned, each once with its serial,
  its badges under its name, led by the same icons, a warning's and a failure's
  by its mark, and how long ago each came,
  for different modes each thermostat's mode,
  and for a holiday its end, "holiday until 24.12., 18:00";
  what concerns the room itself, its commands discarded and a finding that names
  no device of the room in its whole sentence, under the room's own name first;
  Escape or a click outside closes the list.
  An icon goes as soon as its problem does.
  The room's virtual wall thermostat is not listed:
  its flags are the wall thermostat's.
- **One line under the tile's head** while the room's commands are refused:
  "Room commands are discarded until every device has reported",
  as that is why a change does nothing;
  **Show** opens the list of the tile's icons,
  which names the devices that have not.
  The tile's other notices are in that list alone.
- **Values may be old**:
  a thermostat of the room has reported nothing new for longer than its time,
  50 hours for a radiator thermostat and 24 for a wall thermostat by default
  (Maintenance → **Limits**),
  and its entry says how long, "Not seen for 30 hours".
  It may be out of range or its batteries flat,
  but a thermostat whose valve stays shut outside the heating season can be quiet as well.
  Its values are greyed.
- **Where the Cube and its room list differ** (`mismatches` of `docs/api-v1.md`,
  "The Cube's lines against its room list"), a badge each in the device's entry,
  with since when, "in Office for the Cube since 16.11., 00:41",
  its tooltip the whole sentence naming the device and both rooms: "Radiator:
  in Office by its configuration on the Cube, in Living room in the room list";
  a device the room list does not have whose configuration puts it in the room,
  which can block the room's commands;
  a device the room list has and the Cube does not; another type on each side;
  the room's master in the room list that is missing,
  no device of the Cube, in another room, or no thermostat;
  and a thermostat whose week programme or temperatures differ from the rest of the room.
  These last two go as soon as the room's thermostats agree,
  within minutes of a write or a repair that reached them all,
  and stay while one of them still differs or is silent;
  while a write to the room is on its way, no new one appears.
  The device's row in the device list has a badge for each,
  "in Office for the Cube", "own week programme",
  the whole sentence its tooltip;
  for a role with `configure`, the problem list's "own week programme"
  opens the room's Week programme tab, which offers **Make them match**;
  the log has its **room list** line, a warning until the two agree again.
- **SET** is the set temperature, the room thermostat's:
  the one whose setpoint the room's virtual wall thermostat shows,
  the first of its `sources.setpoint`,
  which its state events keep current between two reads of the rooms,
  else the one the room's entry names (`thermostat`) (RoomMajority.D19-A):
  what most of its thermostats show, else the newest change,
  else the first of its one order, its master, its wall thermostat,
  its radiator thermostats;
  during a boost the same over those that do not boost;
  from a server before them, its wall thermostat,
  else its first radiator thermostat. 4.5 °C reads **OFF**,
  as the devices' displays show it (there is no ON for 30.5 °C),
  here and wherever a setpoint is written: the device list,
  More's Eco and Comfort, the tile's and a panel's result,
  what a device not confirming a write shows,
  the week programme's bar and the members' line below;
  the log adds the temperature, "OFF (4.5 °C)".
  The fields that take a temperature keep 4.5: the holiday form,
  a panel's, the programme's switch points, the configuration.
  Right after the value, a small superscript in the accent colour of SET's icon,
  a mark says where it is one of the room's presets, as a display does:
  a crescent moon at its eco temperature,
  a sun with rays at its comfort temperature,
  the two side by side where comfort and eco are the same;
  its tooltip names it in the configuration's words ("Eco temperature"),
  and so does a screen reader.
  The value's box keeps the mark's room and is as wide as "30.5°" with it,
  whatever it shows,
  so that neither the value nor the chevrons move as a step passes a preset,
  and the tiles line up.
  The presets are the room's, its entry's `eco_temp` and `comfort_temp`,
  what most of its thermostats store, else the first of its order's,
  as the room's configuration shows them:
  a setpoint at a wall thermostat's own eco temperature,
  where most of the room's thermostats store another, is not marked;
  from a server before them, the room thermostat's own.
  The page reads the rooms again
  when a thermostat's `config` event says its presets changed (`changed` names `temps`),
  and when the Cube gains or loses a thermostat's state,
  which may make another the room thermostat;
  one read runs at a time and one more waits behind it for every call meanwhile,
  so that a burst, as a reconnect brings one per thermostat,
  reads the rooms twice at most, the last time after the last event.
  The up and down chevrons at the tile's right edge, under its ⋯,
  change it in steps of 0.5 °C,
  the value stepped marked as it goes;
  the value is sent 2 seconds after the last click, or at once with **Save**;
  **Cancel** drops it.
  A temperature set this way keeps the room's mode:
  a room in Auto stays in Auto,
  holding it until the next switch point of its week programme,
  at the latest midnight,
  and the result line says "until the next switch point";
  any other room gets it in Manual,
  which ends a holiday.
  In a boost the temperature ends the boost
  and goes in Auto where any thermostat of the room in the boost
  was in Auto before it,
  else in Manual:
  where they were in Manual or on holiday,
  and where the server saw none's boost begin,
  as a server started during the boost did not.
  In Auto before it counts a mode sent to a thermostat
  that it did not show yet when the boost began
  (`mode_before_boost`, [api-v1.md](../api-v1.md)).
  The mode is that of the tile's latest write the Cube took
  while the room's thermostats do not all show it yet, for five minutes at most,
  else the room thermostat's,
  as a thermostat may show a new temperature before its new mode.
  The write no longer counts once every thermostat shows one mode
  that is neither its own nor one from before it, as another was set since;
  a change back to a mode from before it cannot be told from a late report.
  Another tab does not see the write that waits.
- **SET's list** opens under SET's value
  at a tap or a click on the small chevron under it, or Enter or Space there;
  the chevron stands exactly under the value's ° (under the last letter of OFF).
  On top a field holds the value shown, "21,5" in German;
  it takes a temperature typed with a point or a comma alike, or OFF,
  and Enter sends it.
  Under it are OFF and every half degree from the room's lowest setpoint
  to its highest (`min_setpoint` and `max_setpoint` of the room's entry),
  from 5.0 °C, as 4.5 °C is OFF, to 30.0 °C at most, without ON:
  5.0 to 30.0 °C from a server before them,
  OFF alone where the room's lowest is above its highest.
  OFF is there whatever the room's lowest, as the chevrons go down to it.
  Each entry carries its eco or comfort mark;
  the value shown is marked, and the list scrolls to it within itself,
  the page staying where it is.
  A typed value is rounded to the half degree, 4.5 °C being OFF;
  one the list has not got is marked on the field ("only OFF or 5.0 to 23.0 °C")
  and not sent.
  A choice or a typed value is sent at once,
  as **Save** sends the chevrons' value, with **Save** turning until the answer;
  the value every thermostat of the room shows already,
  in the mode it would be sent in, is not sent again,
  sparing the radio's duty cycle,
  and a stepped value waiting is dropped then;
  but it is on holiday or in a boost, while the thermostats differ,
  and while a write of a mode or a setpoint to them is open,
  pending or not confirmed after its deadline.
  The chevron and the entries do nothing while a write of the tile runs,
  keeping the focus, but for the chevron closing an open list;
  they are hidden for a user who may not set a temperature.
  The arrow keys move in the list, up from OFF to the field,
  Home and End to its ends, and Enter or Space chooses;
  Escape closes the list alone, the focus back on the chevron;
  a tap outside it closes it, the focus going where the tap went,
  and so do Tab out of it, a change of page and a sign-out.
  The list lies under the value, the page scrolled to make room for it
  ([Menus and tips](web-basics.md#menus-and-tips));
  in a window too low for all of it, fewer of its entries are seen at a time,
  160 px of them at least.
  One list is open at a time, and one with the page's menus and tips;
  what is typed stays while it is open, whatever data comes in.
- **While the room's thermostats show different setpoints**,
  a line under SET names each with its setpoint and its own mark,
  " · " between them: "Thermostats differ:
  Radiator 21.0 °C · Wall thermostat OFF",
  the sun after the radiator's where 21 °C is its comfort temperature.
  It stays away while they may differ for a while for a reason of their own,
  as a room command reaches the devices one by one:
  while a write of the tile to the room's setpoint runs;
  from the answer of the tile's or a panel's write the Cube took until
  every thermostat shows it, five minutes at most,
  the server's confirmation's time (a write without a temperature, such as AUTO,
  or one that replaces a waiting write of another mode,
  until they show its mode and agreeing setpoints taken since the write,
  which another report, a valve's or a window contact's, does not end);
  while a thermostat shows a write of its mode or setpoint not confirmed yet (pending),
  another client's or one from before the page was loaded too;
  and while a window of the room is open,
  its radiator thermostats then at their window-open temperature,
  an out-of-date contact by its last report, as the room checks count it.
  A boost waits for nothing and ends an earlier wait,
  and a write that failed or that the Cube discarded leaves an earlier wait as it was.
  The line goes once they agree,
  and comes at once where one is changed at the device after that.
- **AUTO** follows the week programme.
  **MANU** keeps the current temperature.
  **MORE** opens a menu, at ArrowDown and Alt+ArrowDown too,
  the focus then on its first item;
  the arrow keys move in it, Escape closes it:
  - **Eco** and **Comfort**, the room's eco or comfort temperature,
    its presets as SET's mark has them,
    shown under each (OFF for 4.5 °C).
    A click or a tap on one, or Enter or Space there,
    opens a box under it that says how long the temperature is to stay,
    the menu staying open:
    - **Permanently (Manu)** puts the room into Manual, holding it;
    - **Until {time or date} (then Auto)**, one entry:
      what ends it depends on the room.

    Outside a holiday that entry carries a clock and sends the temperature in Auto,
    held until the next switch point of the room's week programme,
    read as MORE opens, every minute while it stays open
    and right after that time.
    Midnight always counts as a switch point,
    also where the temperature does not change there,
    so a programme that holds one temperature all week names midnight;
    within a day only a change of temperature counts.
    It says "Until the next switch point (then Auto)" where that is not known,
    as where the Cube's time is unknown.
    A press reads the switch point once more,
    and where the entry would then name another time,
    it follows and nothing is sent.
    While the room is on holiday the entry carries a suitcase,
    as a holiday does elsewhere on the page, names the holiday's end
    and sends the temperature until then, holiday mode kept;
    once the Cube took it, a message under the room's name says
    "Holiday mode is still on until …".
    The next switch point is not offered then.
    Permanently, and **AUTO** and **MANU**, end the holiday.
    A holiday whose end the page does not know is offered none,
    and the box is as outside a holiday.

    Both ends are told by the Cube's clock,
    whatever the browser's clock and time zone are.
    Since that clock as the page knows it runs up to a minute behind,
    an end counts as come from a minute before it:
    the holiday then counts as over, and its entry gives way to the clock's,
    and a switch point is no longer named,
    "Until the next switch point (then Auto)" in its place
    until the following one is read.
    An end within the next 24 hours is written as its time of day alone,
    in the entry and in that message,
    tomorrow's 06:00 seen at 20:00 among them;
    a later one with its date, and every one with its date
    where the Cube's time is unknown.
    For half a second after the box's entry is another
    or comes to mean another time,
    a press in it does nothing,
    and an entry that goes leaves the focus on Eco or Comfort,
    so that a second press sends nothing that was not read.
    Permanently and Until the next switch point write the whole room,
    so they end a holiday also where only another of its thermostats is on one,
    for which the box has no entry to keep it.
    A choice closes the menu and sends it.
    Whether the room is on holiday is taken as the chevrons' value takes the mode:
    by the tile's latest write the Cube took while the thermostats do not all show it,
    else by the room thermostat;
    a boost has ended a holiday.
    The arrow keys move between the box's entries, round at its ends,
    Escape closes the box alone, the focus back on Eco or Comfort,
    and a click or a tap outside it, or Tab out of it, closes it too.
  - **Holiday…** opens the holiday form:
    a temperature kept until a date and time, then back to Auto.
  A room on holiday has MORE pressed, saying until when:
  "Holiday until 24.12., 18:00", the year added where it is not this one.
  The tile's **i** and cog stand at the right end of the modes' row, at its top:
  where MORE wraps under AUTO and MANU, as a holiday's does in a narrow tile,
  they stay level with AUTO;
  MORE's text wraps onto a second line where it is wider than the modes,
  rather than pushing the tools onto a line of their own (AP SteadyTests v2.3, Block 12).
- With the room's thermostats in different modes, for example after another
  program set one of them, the modes in use are outlined,
  and the head's crossed arrows list each thermostat's mode.
- **A room without an RT or WT**, one with no device
  (the virtual wall thermostat is not one) or with devices such as a window contact alone,
  keeps its card: IS – and SET –,
  with the chevrons, SET's list, **AUTO**, **MANU** and **MORE** greyed.
  A click or a tap on any of them, or Enter or Space there, sends nothing and
  opens a tip that says why:
  "This room has no device yet.
  Add one to set its temperatures and programme.",
  or "This room has no thermostat.
  Add one to set its temperatures and programme."
  MORE's menu does not open, by a tap or by the arrow keys.
  The same again or Escape closes the tip, the focus staying on the button,
  and a tap outside it does too;
  one tip is open at a time, and one with the page's menus.
  An open tip moves with its button, and goes once the room can be set again.
  Where a room loses its last RT or WT, SET's list, MORE's menu and
  the holiday form close, and a stepped value that waits is dropped.
  The **⋯** menu is as for any other room.
  Its configuration greys the tabs it cannot use, below.
- The **⋯** menu starts a **Boost** (the valves open by the thermostats' boost
  settings for their boost time, then the room returns to its mode),
  locks or unlocks the buttons on the room's thermostats,
  deletes a room that has no devices,
  with **Wake up** wakes the room's devices up (Repairs, below),
  and with **Repair…** opens the room's repairs under the tile (Repairs, below);
  a room with devices but no RT or WT has no menu,
  except while its master is warned of:
  then the menu shows **Wake up** and **Repair…** alone.
  The arrow keys move between its items,
  and ⋯ turns while a choice of it is sent.
- **Setpoint changes**, in the ⋯ menu of a room with an RT or WT
  and of an RT's or WT's row, for every role (`read`),
  opens a box under the item, the menu staying open:
  the last 3 changes, and every change of the last hour,
  as the log's view of them writes them ([Setpoint changes](web-log.md#setpoint-changes)),
  the week programme's among them.
  They are read from the server's log at each opening,
  of the Cube that the tile is of,
  or in an apartment's view of the apartment (never of a Cube),
  as the log's view reads them there,
  so an offline Cube's stored ones show,
  and the box does not follow new ones while it is open.
  It says **Loading…**, **No setpoint changes**,
  or that the log cannot be loaded, with **Try again**.
  **More …** opens the log's view of the room or the device,
  the focus on its title;
  where another Cube was seen, or another apartment chosen, meanwhile,
  the tile's own is chosen again.
  The focus is on **More …** as the box opens,
  the arrow keys move between the box's buttons,
  and Escape closes the box alone.
  A virtual WT, a window contact and an eco button have no such item,
  nor a room without a uid.
  In an apartment's view everyone who reads its log has the item,
  a user limited to apartments too,
  who sees the changes of the time of its stays
  and reads "Someone else" for another user's.
  A role that may not lock, restructure or repair, a viewer or a guest,
  has this item in a room's or device's menu all the same:
  a viewer sees it alone.
- The room name or the **i** button opens the device list:
  every device with its type's icon before its name (a radiator,
  a wall thermostat, a window, a leaf for the eco button),
  its values (valve and offset on the left,
  set and measured temperature on the right, ending at the row's right edge,
  or under them where the row is too narrow for both, as in a window of 320 px),
  its problems as icons that list them, the set temperature OFF at 4.5 °C,
  without a unit, and with the moon,
  the sun or both in the place of its gauge where it is the device's own eco
  or comfort temperature, so that the values stay where they are,
  as in the tile's head, a write not confirmed among them, and badges for lock,
  window and mode.
  A device whose battery is weak or low and whose battery flag is off offers
  **New batteries**, first item of the row's **⋯** menu, for a role with `configure`:
  it tells the server that the device has new batteries,
  and its level is ok at once (`POST …/devices/{rf}/battery`, `docs/api-v1.md`).
  The line under the row says that they are noted,
  or the server's error, as for a device that still reports its batteries low;
  the battery's badge and the item go with the level's `battery` event,
  or with the next device list, not with the answer.
  The menu ⋯ is at the top right of the row's first line, at 390 px too
  (AP Dropdowns v1.3, Block 13): New batteries where offered,
  **Lock** or **Unlock** for a thermostat (with `lock`), **Repair…**
  (with `repair`, marked while its box is open),
  **Replaces…** (with `structure`), **Restore settings** (with `configure`)
  and **Life history** (every role), the last three marked while their boxes are open
  (AP Apartments v1.4, Block 3, D48-A):
  each of the three is greyed, with its reason in a tip,
  where it needs what is not there
  (no life of its own type family that the server offers it to replace;
  no settings to restore for a device that is no thermostat,
  whose life waits for an answer, or whose life has no source: `restorable` false;
  for all three, a device the store keeps no life of, as one in no room:
  the detail has none),
  and none needs `repair`;
  the row reads what greys them, the device's detail and the lives it may replace,
  only as its ⋯ opens, and nothing for a row whose menu stays shut;
  a row with no item has no ⋯, a role without a capability does not see its item.
  A room's ⋯ in an apartment's view holds Boost, Lock, Unlock
  and Setpoint changes alone, each for its role,
  and is there where the room has an RT or WT.
  The log's line of the level says so, and who marked them:
  "Batteries ok (new batteries, before: low), by Anna".
  A device the Cube has not heard for some minutes keeps the values of its last report,
  greyed, with the badge "out of date" and its age in place of "not reported".
  Expert mode adds each device's type, serial number and radio address,
  as "S/N MEQ0000103 · RF 0a0103": the serial is printed on the device,
  the radio address is not.
  A device without a name is shown by its serial number, here and on every page,
  and the page asks the server for a device by its serial.
  Valve, measured temperature, window and a low battery show how old they are,
  a value's age on the line under its name;
  in expert mode also the exact time, under the value on the same line,
  and when the device was last heard from.
  An age never widens its value's cell, however long it has grown ("≥ 17 min",
  "≥ 999 days"): it takes the width the value's line gives it.
  In expert mode, beside the exact time, it takes the width of the value's name
  and wraps between its words where it is longer;
  the exact time itself wraps between date and time in a row too narrow for it.
  Expert mode lists the room's virtual wall thermostat after the devices,
  a house with a thermometer its icon,
  with the devices its temperature comes from, by serial, and its two settings:
  how a room without a wall thermostat takes its temperature (**Median**
  or **Mean** of its radiator thermostats) and its radio address,
  which matters only to clients of the LAN proxy whose device numbers collide;
  **Save** writes them.
  What is typed there stays until it is saved or reset:
  when the device list closes and opens, when the rooms load again,
  when a device reports and when another Cube is chosen, each with its Cube.
  It is forgotten at a sign-out, when its Cube is no longer served,
  and when a load of the rooms from the Cube, connected,
  no longer gives the room or its virtual wall thermostat: deleted,
  or hidden in Cube settings; a Cube not connected forgets nothing.
  Opened again, the settings show what was typed at once;
  opened for the first time, they are off until they have come from the server,
  or say in their result line that they could not be read.
  After a save the settings show what the server has,
  or what was sent where they cannot be read again.
  **Save** and **Reset** say how they stand, as in Cube settings:
  off and plain while nothing is changed,
  in the accent colour once something is,
  with the warning mark once the focus has left them,
  the list was closed or a minute has passed,
  with the cross after a save that failed,
  and the check after one that went through.
  While they are unsaved, or a save failed,
  the virtual wall thermostat's problem list in its row,
  the tile's problem list in its head and the Cube's problem lists,
  in the header's list of every Cube and in its panel's head,
  show the disk with the corner mark, "Living room, virtual thermostat:
  not saved", amber, red after a failed save, outside expert mode too,
  where the virtual wall thermostat's row then shows as long as its settings have changes,
  and goes again once they are saved or reset.
  A click on it, from any page, chooses the Cube where another is chosen,
  shows the rooms,
  opens the room's device list and puts the focus into the settings.
  A thermostat that has not been heard from for longer than the stale threshold
  of its kind has a "Not seen for …" badge.
- The cog button opens the room's configuration.
  In a room with no device,
  **Temperatures**, **Devices**, **Week programme** and **Copy** are greyed,
  and in a room with devices but no RT or WT,
  **Temperatures**, **Week programme** and **Copy**:
  a click or a tap on a greyed tab, or Enter or Space there,
  opens a tip that says why, as on the card, and picks nothing.
  A tab that holds changes not saved stays available, so that they can be reset;
  its **Send** is off meanwhile.
  The configuration opens on the first tab available,
  also where the tab it was left on no longer is,
  and the tab shown gives way to it where it no longer is while the configuration is open,
  the result line of an earlier write going with it,
  not that of the write that did it, as the removal of the room's last device.
  Where no tab is available,
  in a room with no device for a role without `rename`,
  the reason stands in the tabs' place.
  - **Room**:
    the name, a `NameField` (the Cube's own name, `stored_name`) with its translations
    where languages are listed (AP Apartments v1.4, Block 6): Send writes the name
    first, then each changed translation, off while a translation is emptied.
  - **Temperatures**:
    comfort, eco, open window and its duration, maximum and minimum,
    and which thermostat the values come from.
  - **Devices**:
    for a room with radiator thermostats first their settings
    (also where they have left it and changes of them are not saved),
    Boost and its valve, descaling, maximum valve and valve offset,
    with a **Send** of their own;
    then per device its name, room, temperature offset,
    and for a wall thermostat whether its display shows the measured temperature.
    A device that has not shown a write by its deadline says which values first,
    "Not confirmed by the device: eco, Monday's program".
    A device moved to another room gets that room's settings,
    as when it is put into a room (System settings → Cubes, **Pair a device**),
    where the role has the capability `configure`.
    The **Room** choice ends with **New room…**,
    which shows a field for the new room's name, at most 32 bytes,
    under it;
    **Send** is held while the name is empty or too long,
    and then makes the room and moves the device into it,
    with nothing to copy.
    A **Send** that moves a device asks first, naming a new room by its name;
    Cancel leaves the room chosen as it is, and **Reset** takes it back.
    **Remove from the Cube**, in the menu ⋯ at the right end of the device's head,
    asks first, under ⋯,
    then deletes the device from the Cube:
    the Cube resets it to its factory settings,
    and it has to be paired again to be used again.
    A device out of range or out of battery stays in the Cube's memory
    and comes back under the devices without a room.
    After a move, a removal or a device put into a room,
    the message adds that the room's devices take it at their next wakeup
    and that the log says when it is done:
    the log's **device change** line, within about 15 minutes,
    a warning where the Cube still holds memory slots for it
    or a device of the room was left with a communication error or a link error.
  - **Week programme**:
    one bar per day, a segment at 4.5 °C reading OFF,
    its switch point's field 4.5.
    - A click on a day selects it together with every day that has the same programme.
    - With **Only {day}** on, changes apply to that day alone.
      Off, they apply to all selected days.
    - **Copy {day} to …** copies the day to the days you choose.
    - A switch point's time is typed in full, hours and minutes;
      the rows take the order of their times at the next change or at **Send**.
    - **Reset day** and **Reset all** go back to what the Cube has.
    - **Send** writes only the days that changed,
      naming the programme it was loaded as (its tag, `If-Match`).
      Where the programme was changed elsewhere since,
      or a write to it is still on its way, nothing is sent:
      the edits stay, and **Load the current programme** replaces them
      with the programme as it is now.
    - Where the programme names days on which the room's thermostats differ
      (`differing_days`, one that has not reported not counted),
      a notice above the editor offers **Make them match**:
      it writes those days of the programme shown to the room, with its tag,
      then reads the days that differ again, as a **Send** does,
      the programme shown staying the one sent.
      The problem list's "own week programme" loads the programme again
      where the configuration is open already.
      The temperatures are no part of it.
      The button is off while the editor has unsaved changes
      (**Send** or reset them first) and while a write runs.
  - **Copy**:
    copies this room's stored settings (temperatures, week programme,
    radiator settings) to other rooms of its Cube.
    It copies what is stored, not changes that haven't been sent yet,
    and the week programme as the last **Send** of the Week programme tab left it.
    What the room's stored settings lack is left out,
    as is what a room without a radiator thermostat does not take.
    It is a command, as a Cube's panel is, and no settings form:
    what is chosen stays while the configuration is open and when it closes,
    marks nothing unsaved, and a run started clears the rooms chosen,
    what is copied staying as it was set.
    **Review…** opens the review (below, **Sending to many rooms**).
  - **Send** is off while nothing differs from what the Cube has,
    or on the Copy tab, whose button is **Review…**, while no room is ticked.
    While one of the configuration's writes runs, its **Send** turns
    and every other **Send** of the configuration is off.
  - A field that shows what is stored keeps what is typed,
    where the stored value changed meanwhile,
    as another client renames the room, it says so under the field,
    with **Take theirs**.
  - Room, Temperatures and Week programme are settings forms, each of its own,
    and on the Devices tab the radiator settings and each device:
    what is typed stays until it is sent, reset or cancelled,
    from one tab to another and when the configuration closes; opened again,
    the configuration shows the tab it was on where it is still available,
    with what was typed,
    and the week programme's edits, its days marked changed.
    It is forgotten as the virtual thermostat's settings are,
    a device's form also when the device has left the room.
    **Send** and **Reset** say how a form stands, as in Cube settings:
    off and plain while nothing is changed,
    in the accent colour once something is,
    with the warning mark once the focus has left the form,
    its tab or the configuration was closed or a minute has passed since the last change,
    a key typed or a change of the week programme making it changed again,
    with the cross after a write that failed,
    the Cube discarded or a device did not take, the form then still changed,
    and the check after one that went through;
    **Cancel** resets the form and closes the configuration.
    The week programme keeps its own **Reset day** and **Reset all**.
    While a form is unsaved, or its write failed,
    the room's entry in the tile's problem list,
    and the Cube's problem lists, in the header and in its panel's head,
    show the disk, "Living room, Temperatures: not saved",
    "Living room, Devices: Radiator: not saved" for a device;
    a click on it, from any page, chooses the Cube where another is chosen,
    shows the rooms, opens the configuration on the form's tab
    and puts the focus into the form.
- Each setting has a **?** button that explains it,
  with the factory values from the eQ-3 manuals;
  an explanation shown stays shown when its tab is drawn again.

**A Cube's panel** sets several of its rooms at once in one form,
a floating box opened by a choice of the card's head:
ECO, AUTO, COMFORT, MANU, or **Holiday**.
While nothing in it was changed since it opened,
it closes as every floating box does, on Escape, a click outside and a change of page.
Once something was changed, only **Cancel** and Escape close it
(and the app's Back, which is Escape, and a sign-out);
after a **Send** that reached every room it closes as before,
unless something was changed while it was sent.
Escape closes it on the Cubes page alone:
left for another page, it is there as it was on the way back.
A click outside and a change of page never close it while it sends,
and a choice in the card's head on a changed panel takes that choice alone,
what was typed staying.
The menus of the cards' heads open above it.
Whatever closes it forgets what was chosen in it,
the temperature, the duration, the end and the rooms ticked alike,
one closed while it sends as soon as the send has ended.
Opened again before that, it starts anew all the same,
and the send under way goes on with what it was started with.
The focus goes back to the control that opened it,
to the one in its place where the window has crossed 900 px meanwhile,
else to the card's name.
The form's choice of the five sets what it offers and its defaults:

| Choice | Temperature | Duration |
|--------|-------------|----------|
| ECO, COMFORT | none: each room's own preset, as its tile's More has them | Permanently, until a date, or until the next switch point |
| AUTO | none | none |
| MANU | a field, the first room's setpoint | Permanently or until a date |
| Holiday | a field, OFF (4.5) | until a date alone, a week ahead at 06:00 |

**Permanently** is the duration chosen at first.
ECO and COMFORT's third, **Until {time} (then Auto)**,
sends each room ticked `auto` with its eco or comfort temperature,
which holds it until that room's next switch point,
midnight counted as one, as in MORE;
the room is in Auto again from then on,
and a holiday of the room ends at the send.
{time} is the ticked rooms' next switch point by the Cube's clock:
one time where they share it, else the first and the last,
as "17:00–22:00".
A time within the next 24 hours, exactly 24 hours among them,
is written as its time of day alone, midnight seen at 20:00 as "00:00",
a later one with its date,
and every one with its date where the Cube's time is unknown,
in the choice and in the result line,
whatever the browser's clock and time zone are.
A programme that holds one temperature all week names midnight.
A room whose read names no switch point,
as where the Cube's time is unknown, is passed over there,
and where none of the ticked rooms' reads names one, the choice reads
**Until the next switch point (then Auto)**.
As in MORE, a switch point is no longer named from a minute before it
by the Cube's clock: where that of a ticked room has come,
or a ticked room's programme cannot be read,
the choice reads so too, rather than name the other rooms' times alone.
It follows the rooms ticked.
The week programmes are read while the form is open,
each of the room's own Cube:
every room's with ECO or COMFORT chosen,
for the switch points,
and with AUTO or MANU those of the ticked rooms on holiday alone,
as it opens, every minute,
a minute before a switch point or a holiday's end and right after a switch point.
Each room's line of the result names its own time as just read,
or "until the next switch point" where that is unknown or has come.
A long send can cross a switch point:
a room reached after it holds the temperature until its next one.

**Send ends a room's holiday** wherever it sends `auto` or `manual`:
for AUTO, for MANU, ECO and COMFORT permanently
and until the next switch point.
With such a choice a line above **Send**
names each ticked room that is on holiday,
one thermostat on holiday enough, with the holiday's end,
and says that sending ends it:
"Sending ends the holiday in: Kitchen (until 17:00), Office."
A holiday that counts as over, from a minute before its end
by the Cube's clock, is not named;
one whose end is unknown is named without it.
The Cube's clock comes with a room's week programme:
where that cannot be read, the room is named all the same,
and the line adds that it could not check
whether the holiday is still on there.
A screen reader is told of the line.
A choice with an end, **Until** a date or **Holiday**,
sends a holiday, which takes the place of the room's, and names none.

With every choice **Send** reads the rooms once more,
and the week programmes it goes by,
those of its own Cube,
and judges them by that Cube's clock.
Where other rooms would then be on holiday, of those the line names,
where the rooms ticked would be others,
or where the choice until the next switch point, chosen, would read otherwise,
as after a holiday or a programme changed elsewhere
or in a tab that slept,
the panel follows, nothing is sent and the result line says so.
Where the rooms cannot be read, nothing is sent either.
Another Cube looked at meanwhile drops nothing:
the rooms of the card's Cube are written to, as **Send** was pressed.
A panel of an apartment's card does the same, for a guest too:
the programmes and the rooms are read, and the rooms written,
by the apartment's routes,
and what is said of an apartment names it where a Cube's name stands.
Where the apartment is no longer the user's (`lostView`),
nothing more is read or written for it and nothing is said of it.
A press is dropped where the form is closed,
or the mode, the duration, the end, the rooms ticked
or the temperature, where the mode takes it, are changed,
while those reads are out, and by a sign-out;
and for half a second after that line's rooms,
or the chosen switch point, change by themselves,
a press does nothing.

A holiday can still end unnamed:
that of a thermostat that has reported no state;
one set elsewhere in a room
whose last write from this page is still waited for,
which may not show;
and one set elsewhere while the rooms are being written.

Where another choice does not offer the duration chosen,
**Permanently** is what it shows and sends,
and ECO or COMFORT chosen again have their third back.

Another choice in the form gives its defaults
to a temperature and an end the user has not changed,
and keeps those the user typed or stepped;
the date and time are shown only with **Until**,
never while **Permanently** is chosen,
and a field hidden is no part of what is sent.
An end that has passed is refused at **Send**, the field marked and saying why,
and so is one that passes while the rooms are read;
one the user typed that has passed by the next open is forgotten there,
the choice's default instead.
Holiday sends each room ticked its holiday,
one room command after another,
each room's outcome in the result line, as the other choices do.
Its **Send** is off while no room is ticked,
the rooms a choice of checkboxes with **All rooms** first.
What its form holds stays while the rooms load again.

In an open card's summary, two rows give the house's lowest and highest:
the thermometer with **IS**, the lowest and the highest measured temperature,
and the gauge with **SET**, the lowest and the highest setpoint,
OFF where it is,
each short label a tip with its full term, as on a room's tile.
They are taken from the rooms' virtual wall thermostats,
a room without a value passed over, and name no room;
a stale measured temperature is left out while any room has a fresh one,
as the server leaves a stale thermostat out within a room,
and with only stale ones they are shown, greyed as a tile greys them;
a row without any value shows "–".
On a phone the two rows stand one under the other,
the lowest under the lowest and the highest under the highest;
where there is room, on one line.
A tap on a value does nothing.

**Devices without a room** are listed at the end:
a device just paired, or one the original software paired through the proxy
and never put into a room.
Each row's menu ⋯ holds **Put into a room…**, **Remove from the Cube**, **Repair…**,
**Replaces…**, **Restore settings** and **Life history**
(the device's lives, as in a room's device list;
greyed, with their reason, where the store keeps no life of the device,
as for one the Cube's list does not name yet).
**Put into a room…** opens the form of System settings → Cubes' pairing under the row,
with name (offered as there), room (or **New room…**, as there)
and **Copy the room's settings**,
and takes Put and Remove out of the menu while it is open,
Cancel giving the focus back to ⋯;
**Remove from the Cube** asks first, under ⋯, then deletes it from the Cube.

Every change goes to the Cube as a radio command.
While it is sent, the tile's buttons that send are off,
the one clicked turning, so that a second click sends nothing;
a value of the chevrons stays shown, with **Save** turning, until the answer.
The tile shows the result when it is done: "ok", or what failed.
While radio commands wait for the devices' acknowledgement,
the Cube's card says how many are pending.

A tile is drawn once and follows the data in place:
a menu open, the focus, a click under way, a text selected, the result line,
the holiday form and what is typed in it stay
when a device reports or the rooms are loaded again.
So does the configuration, with the focus in it or not:
its tab, what is typed, an explanation shown, the week programme's edits
and a click on its buttons.

### One Cube at a time

The setting `page.cubes_loaded` says how many Cubes a page loads at once
(System settings → Maintenance; `GET /healthz` `cubes_loaded`,
read at the page's start and at each poll; missing, as `all`).
The page's start waits 2 s for that answer at most,
loads as `all` without it, and moves over as it comes.
Under `one` the page shows every card all the same, one open at a time:
opening one closes the other,
a single card starts open and stays so as a Cube is added,
and only the open card's rooms are read and only its Cube is followed;
the log, Cube settings, Week programmes and Room settings
read the rooms of the Cube seen last as well.
A closed card shows the name, the signs, **⋯** and, for a Cube not connected,
that it is and when it was last read, as `GET /api/v1/cubes` says, at each poll;
no room lines, no flame and no mode.
Nothing typed, ticked or chosen is dropped by closing a card:
it shows again as it was once the card is opened and the Cube read anew,
never with what was read before.
A write under way on a card that is closed ends on its own Cube,
and the message line says how it went.
The browser keeps whether the one card is open (`massimo.card.one`),
the choices for several cards (`massimo.cards`) stay as they are.
With every card closed the stream of the Cube seen last stays,
for the server's events and the notifications.
A change of the setting is taken while the page is open, with no reload:
to `one`, the card of the Cube seen last stays open, else the first open one's.
On a page other than Cubes the Cube seen last stays it,
since what is shown is its own, and another Cube's open card closes.

### Repairs

For a role with `repair` (the owner's and the manager's),
**Repair…** opens a box of repairs:
in a room tile's **⋯** menu, under the tile;
in a device's row of the device list and of the devices without a room,
under the row;
in a Cube's panel (Cube settings, System settings → Cubes), under the whole row of
its actions, which stays as it is.
Each repair is named and says what it does;
the box asks the server what each would send now, sending nothing,
and shows its cost under it:
the radiograms, about how much of the hourly radio budget they take,
the memory slots, those held until the devices' next wakeup, and the wakeups;
or that it costs no radio time, a reset or a list write.
Expert mode adds the lines themselves.
A repair with nothing to do says why, as the server words it,
and one the Cube's budget would stop halfway says that it cannot run now.
**Run…** asks first, naming the cost again;
**Run now** sends exactly what was shown,
and the box says how many lines the Cube accepted,
that the devices take radiograms at their next wakeup and the log says when
it is done (its **device change** line),
or for resets whether the Cube's device list still shows the error.
**Close** closes the box.
**Wake up** (AP ClockWakeup, Block 2), in a room tile's **⋯** menu
and last in a device's box, has no preview and asks nothing:
it sends the room's or the device's wakeup at once, which costs about 3 % of
the hourly radio budget, the item turning until the Cube answers;
the tile's line, or the box under the item,
then says that the room's devices, or the device, listen for about a minute,
with the duty cycle and the free memory slots,
so that what is sent to them next reaches them at once.
A room without devices offers none.
A box follows the data in place: while the tile, the device's row or the panel
follows a device's report, a reload of the rooms or a poll,
a rename of the device or the Cube among them,
it stays open, and a name typed in it, a question open and the focus stay.
A question never outlives the preview it asked about:
where a repair's preview is read again,
after a run in the same box or a name given,
its question is gone and **Run…** asks again.
At a sign-out, and when another user signs in after an expired session,
every box is closed and forgotten with what it held.

- In a room: **Reset the communication errors** of its devices, free;
  **Name the room's master**,
  where the Cube's list names no thermostat of the room, the wall thermostat,
  else the first radiator thermostat, one the Cube has no state for passed over,
  and none (000000) in a room with no radiator or wall thermostat,
  by the Cube and by its list,
  in the list only; **Re-link the room**,
  each device's links and room sent again, adding only;
  **Unlink all and re-link**, with `structure` as well,
  every link of the room removed and then built again: its **Run…** first warns,
  naming the cost, that it has not yet run on real hardware,
  and that a run that stops halfway leaves the room's devices without their
  partners until it is run again; **Continue** asks once more, in the same box,
  and only that question's **Unlink all and re-link now** sends it.
- At a device: **Re-send the configuration**, for a thermostat,
  the room's temperatures and each day of its week programme,
  where its own differ. In a room of two thermostats, the other one's,
  so that the two can be made to match from either side;
  the preview says which it copies from.
  In a room of two, the repair waits while a change
  to one of them is still on its way and the two differ.
  The preview names a thermostat that has not confirmed the last change,
  whose settings may be old; a **Run…** previewed before that warning
  is refused, and the preview read again shows it.
  In a larger room, what most of the room's thermostats share,
  its own included, as the room's differences name them, else its master's,
  its wall thermostat's or its first radiator thermostat's,
  one the Cube has no state for passed over (RoomMajority.D9);
  **Place in its listed room**, by radio,
  where the Cube has it in another room or none; **List where the Cube has it**,
  in the list only, asking first for the name of a room the list does not have;
  a device the list does not have is listed under the name its field offers,
  which can be changed before Run…: the room's name,
  the device's type in the page's language,
  and the lowest number from 1 that no device of the room takes in a name of
  that form ("Bath radiator thermostat 2") (RadioHealth.D185).
  One longer than the 32 bytes the Cube keeps
  ("Wohnzimmer Heizkörperthermostat 1" is 34) stays in its field as it is,
  outlined in red with the limit in amber above it, as it is typed too,
  and the listing shows no cost and no **Run…** until it is shortened
  (RadioHealth.D201). **Show what it sends** reads the preview again with a name
  changed; **Wake up**, sent at once, as above.
- In a Cube's panel: **Reset the communication errors** of every device.

### Copying a room's settings to other rooms

Open a room's configuration (the cog) and its **Copy** tab,
tick the rooms and what to copy, and press **Review…**.
The review shows, before anything is sent,
each value that would change and the old one,
devices that lose a value of their own,
devices that have not reported,
and how much of the hour's radio budget it takes.
**Send** starts it.
An apartment's view has no **Copy** tab,
and neither has a user who is limited to apartments
([Looking at an apartment's rooms](web-apartments.md#looking-at-an-apartments-rooms)).

The server sends the rooms one after another and goes on
when you close the page.
It sends one room at a time, also where several Cubes are being sent to,
because the Cubes disturb each other on the air:
the next room follows once the last one is confirmed or has failed,
or after a minute.
It uses at most 70 % of the budget of an hour;
beyond that it waits and goes on by itself.
The progress shows each room.
*Confirmed* means that the device's configuration shows the new value;
a room that is *not confirmed* may still have taken the change.
**Abort** stops before the next room,
**Retry** sends one room again, or all that are not confirmed at once,
and **Undo** sends the old values back.
The Copy tab opens the progress or the result again.

While a Cube is being sent to, its settings cannot be changed.
Temperature and mode stay free.

### Sending to many rooms

The rooms' **Copy** sends through a run of the server
(`POST …/config/plan`, `POST …/config/run`, `docs/api-v1.md`),
in one dialog (`ui/src/house/`).

The **review**, per Cube: its radio budget and the cost
(the server's plan; the page estimates nothing),
each device that loses a value of its own, nobody chose it, to a write to its room,
the changes by room (a device's name above its own where the room has several):
a setting as old → new, days with the same old and new week programme joined,
their times as "17 °C until 06:30", present and new on lines of their own;
what is left out as already equal,
silent and out-of-date devices, the backup and the cost of an Undo,
and that past the run's ceiling it waits.
**Send** starts it; a plan that changed meanwhile is made and shown again.
**Cancel** and **Send** stay in view over a long list.
A request past what the server reads (64 KB) says to send less at once;
a value chosen alike for every thermostat of a room is written once, for the room.

The **progress**, per Cube: the budget, how many rooms are confirmed,
each room with its state,
**Abort**, which asks first and says what stays,
and once it is over **Retry** per room, above it what its plan sends
(under each device where they differ, folded past four lines),
**Retry** for all of the Cube's rooms not confirmed where there are several
(not while one of them has a newer choice not sent yet),
and **Undo**, each with its cost.
Neither shows where the server plans nothing to send.
Undo is asked for every ended run of **Send**:
a room not sent after an aborted **Retry** may have got the first send.
A plan that cannot be made says why, with **Ask again**.
A room not confirmed is never said to have failed or to have been sent.
Closed, the run goes on;
the Copy tab opens it again (**Show progress**, then **Result**)
while the server holds it.
A run that ends out of sight with rooms in trouble
says so on the page's message line, naming the Cube.

The **lock**: while a Cube's run or restore goes,
the configuration's Sends of its rooms
(**Make them match** and **Review…** among them)
are dimmed (`aria-disabled`);
pressing one says which Cube is being sent to, that temperature and mode stay free,
and offers **Show progress**.
A settings run leaves names free, a restore does not.
A thermostat's key lock and the repair **Re-send the configuration**
are held the same way.
A virtual thermostat's temperature method and radio address stay free;
its other settings and the other repairs are not marked:
the server refuses them.
