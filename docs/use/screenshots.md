# The web UI in brief, and screenshots

What the web UI served by `massimo serve` shows, and pictures of it.

## The web UI in brief

The web UI's settings and colour schemes follow a signed-in user with the
capability `preferences` to every browser (`/api/v1/me/preferences`),
each with a switch to keep it on one device; a guest's stay in its browser.
A web UI, plain HTML and JavaScript embedded in the binary,
is served at http://127.0.0.1:8099/ :
one tile per room with the measured and the set temperature with a thermometer
and a gauge icon, up/down chevrons that send two seconds after the last click,
AUTO,
MANU and a MORE menu (Eco, Comfort, Holiday…)
plus an info and a cog button for the device list and the configuration,
a House tile whose ECO, AUTO,
COMFORT, MANU and HOLIDAY open a one-screen panel
with mode, duration and room selection,
vacation per room inline, the device list with coloured mode badges,
offsets and locks, live updates plus polling with **Refresh now**,
the Cube clock in the browser's or the Cube's time zone,
an Expert mode switch for the technical details in My settings,
a Rooms button (a house) and ☰ at the right of the header,
☰ holding the log, Cube settings, System settings, Maintenance,
System info and Personal settings,
a per-room configuration area (name, temperatures, boost and descaling,
device names and offsets, moves,
the week programme with a day editor that edits the days sharing a programme together,
copy of rooms' settings to other rooms), a help button next to every setting,
and a log view of the Cube's events.
The page speaks English, German, French, Italian,
Dutch and Polish (from the browser, or chosen in the settings),
from the translation files in `internal/server/ui/i18n/`, one per language.
[docs/ui.md](../ui.md) describes how to use it.
It is meant for the LAN.

## Screenshots

The web UI against the fake Cube, light and dark,
and a room's tile with its week programme:

![The Rooms page, light](../screenshots/rooms-1100-light-en.png)

![The Rooms page, dark](../screenshots/rooms-1100-dark-en.png)

![A room's tile with its week programme](../screenshots/config-week-1100-light-en.png)

The whole set is in [docs/screenshots/](../screenshots/),
taken by `make ui-screenshots` (tools/ui-test/README.md),
and as a slideshow:

![The web UI, page by page](../screenshots/slideshow.gif)
