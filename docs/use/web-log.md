# The web UI's log

The log page and what its lines and notices say.

## Log

Shows the Cube's last 20 events, newest first,
and new ones on top as they arrive: device states,
configuration and name changes, connections to the Cube, pairing,
restores and errors.
A lost connection is one line, however often the server tries again
until the Cube is back.
A connection to the Cube is one line, "connected: 12 devices in 5 rooms,
firmware 1.1.3, duty cycle 3 %, 180 slots free",
after a loss with how long the Cube was lost; what changed meanwhile,
while disconnected or while the server was down, follows it,
a line each ("Room “Bath” renamed “Bathroom” (while disconnected)").
A list or configuration line says what changed: "MEQ0000101 “Window” moved
from Bath to Kitchen", "comfort 21.0 → 21.5", "Monday's program changed".
The server's own lines are there too: its start with its version,
its stop and why,
the settings file read again with the names of what changed (a warning,
in the start's own words, where the next start would refuse a setting,
or the file, one that does not parse or is there but cannot be read,
and a warning of the lines it set aside, after "the settings file: ",
which the start's own line says after its start too:
"settings file read at the start: the settings file:
MASSIMO_HSTS is given on lines 3 and 4; the first wins"), a restart,
a reboot or an update asked for and its outcome,
an automatic update asked for at night ("update v… → v… asked for
automatically") or postponed because the radio stayed busy,
or the next start refused the settings file, until its window closed,
the backups, their prune and the log's, a restore started, and,
at the server's first regular user, what was set up before it and still works,
a warning until a person settles it ("First owner anna;
still in effect from before this user: 1 integration: Kitchen;
roles added or changed: Viewer", "First user bob, Viewer, by the command line;
…" where `massimo user add` made the user);
and a Cube's new address or its leaving the LAN.
A line someone asked for says by whom ("backup 12 taken (by hand), by Anna").
Every change made through the web UI,
the API or `massimo user` is a line of its own, with who made it:
"Cube changed KEQ0000000: name – → Upstairs, by Anna", "setpoint Window:
mode manual, temperature 21.5, by Anna", "user added Zed, by the command line";
a change of a device shows under the device too,
and the Cube's answer follows as its own line.
A command's steps on the radio are lines of the queue ("command acknowledged by the Cube;
duty cycle 3 %, 49 free memory slots"), queued and sent at debug, a discard,
a retry and a failure as warnings,
and so are the queue's holds for the duty cycle and the memory slots.
The room checks (`docs/api-v1.md`, "The room checks") have lines of their own:
**room disagrees**, a room whose thermostats differ for ten minutes,
each named with its setting ("Bedroom:
its thermostats differ in setpoint for 11 min: Window: manual set 21.0, Door:
manual set 18.0"),
then the room's state sent again to them and from where ("as Massimo last set it",
"as most of its thermostats have it", "as the thermostat changed last has it",
"as its master has it", "as its wall thermostat has it",
"as its first radiator thermostat with a state has it"),
or that it is the room's state from before a device was put into it,
with what took it then ("what most of its thermostats showed"), or why not,
and their agreeing again; **programme drift**,
a thermostat that does not follow its week programme while the room's others
follow theirs ("does not follow its week programme:
12.0 instead of 21.0 since the switch point at 18:20, …;
its clock or its programme is suspect"),
with "it shows the programme an hour off" where it does and the radiogram that failed,
and its following again.
A write its devices do not show by its deadline is a **not confirmed** line,
a warning that names the write,
the room and each device with what it shows ("setpoint to Bedroom:
not confirmed after 5 min: Window (mode auto, setpoint 20.0)");
a device that shows it later has a line of its own ("setpoint:
confirmed after 70 s").
A room's setpoint is sent once more then (`docs/api-v1.md`,
"A room setpoint sent once more"), with lines of the same kind:
"setpoint to Bedroom: sent once more to its thermostats",
or why not ("not sent once more: once a day at most, and it was today"),
then "sent once more, confirmed by every thermostat after 25 s",
which settles the warning, or a warning "sent once more,
still not confirmed after 5 min: Window (mode auto, setpoint 20.0)".
The LAN proxy's clients have lines of their own: a client connected or gone,
turned away, its deletes, a command of it refused,
a pairing for it and the proxy's warnings;
a line a client passes on to the Cube is a command like the web UI's.
Account mail that fails, is refused for one recipient after another or is
paused is a warning line, **mail**,
with the step of the exchange and the reply's code and no address,
and an alert until a line says it goes out again,
or a person settles it ("System settings" sets it up).
The sign-ins, failed ones and lockouts are lines for those who may see the audit alone;
a sign-in that waits for its second step is a **sign-in waiting** line
("anna signed in from 192.0.2.7, waiting for the app's code"), and the line
of one that ends says how its factor passed ("…, with a recovery code"),
which a sign-in without a second step does not;
a sign-in waiting is no alert;
a failed sign-in is also an open alert of a holder of `users` or `guests`
who may settle it (below).
Heating units have lines of their own,
for those who may see the unit, with or without the audit:
how a command ended, with the unit, the field or action,
the value or parameters and who asked ("Boiler, Mode = Standby: done",
"…: refused by its source: …", "…: no answer in time",
"…: not delivered, or the answer was lost", "…: confirmed late, it was done",
"…: ended without an answer, the unit was removed",
"its integration was switched off" or "the server restarted");
a command without an answer is no alert
where a later one for the same field or action was confirmed meanwhile;
a change of the unit's operating mode (old → new;
of a source that flaps, the changes of its mode and description
and its removals together are written at most 5 times in 10 minutes,
the newest of the rest when they end,
and that line says how many changes were not logged);
a name of the unit or of a part of it set or removed;
the unit added, its description changed or its removal by its source;
and its alert settled.
A scoped user, a guest of an apartment among them, sees none of them.
A line of a command has a button, **command 42**,
which opens the command under the line: what was asked and its state, by whom,
its steps with what the Cube made of them,
and for those who may see the audit its audit row;
the button says whether it is open and closes it again.
A device's state line that follows a command sent to it names that command too.
The level choice "debug and above" also shows the debug lines,
such as the greeting's hello, room and device list and configurations,
each with its summary, which the log leaves out at "info and above",
the default; "warnings and above" keeps the lost connections and the failures;
"open alerts", the last, shows the open alerts alone (below).
A line names its device by its room and name ("Kitchen › Window"),
one without a name by its room and type ("Kitchen › Radiator thermostat");
until the rooms are loaded, by the name a state line kept,
else its type or serial number.
The serial number is the name's tooltip and, with the radio address after it,
shows in expert mode only; the Cube's own configuration reads "Cube KEQ0000000".
Expert mode shows each line's id too, such as "#4711",
once the line was read from the log: a line that just came in has none.
A line that counts a proxy client's repeated ones reads
"3 more events like #4711" (`docs/api-v1.md`, "GET /api/v1/cubes/{sn}/events"),
and one that counts such clients' failed commands
"3 more failed commands of proxy clients like #4711",
or "7 more failed commands of proxy clients, for other devices or rooms".
A removed device reads "Removed radiator thermostat MEQ0000101 (Window)",
with its name as it was.
A device's state line says what changed ("window opened", "set 18.0 → 21.0",
"mode: manual", "reports again"), whoever changed it, also at the device;
its first line since the server started shows the whole state.
A setpoint of 4.5 °C reads as the devices show it, with its temperature,
"set 18.0 → OFF (4.5 °C)", in every line that writes a setpoint.
A view scrolled down keeps its place when a new line comes in on top.
A new line, the lines drawn again (the rooms came, another language),
the log loaded again and its problems read again leave what the user holds where it was:
a command's detail open, the focus on a line's button,
a selection of text in a line, an open choice and what is typed in the search;
a line that came live keeps its place on the page when a load brings the same event.
A view scrolled down also stays where it is when the lines are drawn again,
which put it back at the top before.
After a line's **Mark seen** the focus goes to the next problem's Mark seen below it,
else to the one above, and after the last to the search.
The choice of how far back, beside the kind and the device,
shows the **last 20 events** (the default), the **last 10 minutes**,
the **last hour**, **today**, **this week** (from Monday), **this month**
or **all events**; it rolls with the time:
the last 20 keep the newest 20 as events come in,
and a time range drops a line once it falls out, checked each minute.
A line of another day shows its date.
For a time range and for all events,
**Older events** under the lines loads the 200 before the oldest shown,
within the range, the view staying where it was,
until the server has nothing older ("No older events").
Older first asks the server for what follows the newest line shown,
by its id (`after=`, `docs/api-v1.md`, "GET /api/v1/cubes/{sn}/log");
where the server's log ends before that line, the log loads again
in place of the page before the oldest:
so for a Cube served for this run whose lines the server kept in memory,
once it gains its row in the store and those lines leave its log,
for a store restored from an older copy,
and for a server without a store restarted with its clock set back.
A line the prune took is not noticed: the prune keeps the log's newest.
The pages fetched stay while new events come in, with room for 2000 more lines;
past that the oldest lines go, and Older fetches them again.
Only a log left open until every fetched line has gone pages on by the time of
the oldest line, where an event of that same millisecond can be missed.
A page that cannot load says so in the log, whatever is chosen;
an answer that comes after **Clear**, another choice or another Cube is dropped,
and another Cube chosen starts the log over with every device.
A sign-out, and another user's sign-in after an expired session,
forget the log of whoever was in but its choices, which are its address:
its lines, the search typed, the users of the who choice, the commands' details,
every Cube's rooms and the open alerts;
the who choice is also asked again where another user comes in without a sign-out,
by a key pasted or as the first owner made on an open server;
an answer still on its way lands nowhere,
and the same user signed in again finds the log as it was.
A Cube's log shown reads on from its newest line when the stream starts over (a `resync`:
after the server's restart, or a gap the server no longer holds),
as every Cube's poll does,
so that the lines the stream missed come in on top without a reload, the lines,
the place and what is open kept; where it holds no line of the server's log,
as after a load that failed while the server was down, or one that found none,
it loads again;
a resync that comes while a page or Older of the user's is on its way waits for it to end,
and where the server's log ends before the newest line, or past ten pages,
the log loads again.

A warning or an error of any Cube's log, or of the server's,
is an open alert until a later line settles it (`docs/api-v1.md`,
"GET /api/v1/log/alerts"):
a lost connection until the next one,
a failed command until the same one is acknowledged,
a failed backup until the next, a hold until it ends,
a setting the next start would refuse, or a note on the settings file,
until the file is read again without it or the server starts without one,
the newest read's line standing for the ones before it,
a room whose thermostats disagree until they agree again,
a thermostat off its week programme until it follows it again,
a room's setpoint not confirmed until every thermostat shows its re-send,
a wall thermostat reset until its room's thermostats agree again,
a heating unit's command without an answer
until a later command of the same unit and field or action is done,
or it is confirmed late
(a command the source refused is no alert);
a device's batteries low, at the line of its level,
until its level is ok again, by new batteries marked or the server's rules;
a device's communication error and link error while the device has them,
at the line that set them;
a communication error's line names the radiogram that failed,
"communication error: TimeInformation (0x03)", as the badge's tooltip does.
One that no later line settles,
a command of a client of the LAN proxy discarded or refused, a delete refused,
a structure change not confirmed,
or what was set up before the server's first regular user,
has **Settle** on its line, for anyone who may read the log,
and so have a failed command, a heating unit's command without an answer,
a write not confirmed and a wall thermostat's mode reset,
whose later line may never come:
the server writes a **settled** line,
"the alert of line 4717 (proxy command discarded), by Anna",
and that settles it for everyone;
a lost connection,
a device's flags and every other kind a later line settles have none,
and a refusal is said on the message line.
Unsettled, a failed command, a heating unit's command without an answer,
a write not confirmed,
a failed sign-in and a refusal of the proxy still leave the log
after the days it is kept.
After a **Settle** the focus goes to the next line's Settle below it,
else to the one above, and after the last to the search.
A failed sign-in stays open until someone settles it by hand:
no later sign-in of its name does,
since whoever signs in need not be who failed.
It has **Settle** for who may:
a holder of `users`, a holder of `guests` on a guest's name,
and the user of the name (`docs/api-v1.md`, "GET /api/v1/log/alerts").
It is among the open alerts of those who may see the audit,
and also, without the audit,
of a holder of `users` or `guests` who may settle it;
a user's own are not among their open alerts for being their own:
the page tells them of those in a notice (below,
"Failed sign-ins on one's own name").
An open alert not yet seen is highlighted, a bar and its mark in amber or red,
with **Mark seen**; a seen one is drawn plain and stays open.
**Mark shown as seen** beside **Clear** marks the unseen alerts among the lines shown,
one by one, and no other.
While no unseen alert is shown and the log does not show every open alert,
the button reads **Show all alerts**: it chooses "open alerts" and all Cubes,
and clears the kind, the source or device, who and the filter.
Opening the log marks nothing.
The marks follow a signed-in user with `preferences` (the preference `log.seen`);
anyone else's stay in the browser.
☰ and its Log entry count the open alerts:
"2/5" while 2 of the 5 are unseen, "5" once all are seen,
nothing once none is open,
in the worst open alert's colour, amber or red, seen or not,
so that the sign stays until every alert is settled;
a screen reader hears "Log: 2 unseen of 5 open alerts", or "Log: 5 open alerts".
The page reads the newest 1000; where older ones follow, the number has a "+",
"1000+", said "more than 1000",
the unseen are counted among those read,
and the colour is still the worst of them all.
Where the server found none to list as far as it reads at once
and older ones follow, the count is "0+", in the warning's colour,
said "Log: older alerts may be open".
On ☰ the count stands in its badge, straight after the sign,
a number above 99 as "99+";
at the Log entry, after its label, whole.
The page asks at every poll.
The level choice's "open alerts" shows the open alerts' lines alone,
however old, newest first,
through the Cubes, the kind, the source or device, who and the filter,
the unseen highlighted with **Mark seen**, the seen plain;
the range choice is hidden, and no line comes in live:
the list follows the alerts, at every poll and after a mark or a settle.
Older is hidden too, but where older open alerts follow those read:
it is **And older ones** then, and reads the next 1000 beside them,
until the log shows the open alerts no more.
After an update that brought the stored state, and after a restore of the history,
the server works the open alerts out first, for minutes on a large log:
meanwhile ☰'s sign and count stay as they were,
and "open alerts" says that they are being worked out.
Under one Cube it shows that Cube's alone;
while the other Cubes or the server have open alerts that the other choices show,
the Cubes choice is amber and its all Cubes says how many, "all Cubes (3 more)",
and where that Cube has none to show,
the lines give way to "Check all Cubes for more alerts" with **Show all Cubes**.
With one Cube, and so no Cubes choice, the server's are shown with the Cube's.
**Clear** goes back to "info and above".
A device's battery level, the server's, has a line of its own at each change,
in the badge's words with the level before in a short word:
"Batteries low, replace now (before: weak)";
the device's own flag, `battery_low`,
is the **battery warning** of its state's line, at info like the line,
and no problem of its own: it flickers under the valve motor's load.
A device that reports while its communication error is set is reset by the server,
once a day at most: the log's **communication error reset** line.
Where the error is back within that day,
at the device's next report or later,
the log's **error watch** line says so at warn, once a day,
with the radiogram that failed,
and the server leaves the device alone until the error has stayed away a day;
a communication error or a link error set for 24 hours
is an **error watch** line at error,
also for a device that sends nothing any more;
each stays a problem until the same flag clears,
an **error watch** line at info.
The server keeps its log in its store across restarts and updates,
for the days `log.keep_days` says (30 by default; docs/api-v1.md,
"GET and PUT /api/v1/settings").
With more than one Cube, a **Cubes** choice comes first in the head:
the Cubes by name, in the order of their cards, the Cube seen last chosen,
each with the server's own lines (a choice marks that Cube seen),
or **all Cubes**,
every Cube's lines with the server's own once (`GET /api/v1/log`).
A user who is limited to apartments has no **Cubes** choice.
Under all Cubes a line names its Cube first ("Upstairs › Kitchen › Window"),
a Cube's own line, such as its connection, the Cube alone,
and the server's own lines no Cube;
the device choice lists every Cube's devices, a group for each Cube,
and a radio address there names that address on every Cube.
The names are those of the rooms the page holds of each Cube
([The stream](../ui-internals.md#the-stream));
it reads those of a Cube it holds none of yet once,
and asks for the new lines every 10 seconds while the log is shown,
in place of the stream's lines,
which are those of the Cube seen last and the server's:
those after the newest line it has, by its id (`after=`),
page after page while a page is full, ten at most,
so that each line comes once, also where a burst brought more than a page,
and none is missed that the server stamped before the newest but kept after it;
past ten pages, as after a computer's sleep with the log open,
and where the server's log ends before that line (as Older finds it, above),
the log loads again.
Another Cube seen leaves the log as it is.
The choices in the head show one kind of event (all kinds by default,
grouped by their source), one source or one device (all by default: System,
Configuration, the Cube, Devices, the queue, the server, the proxy,
then each device by name and serial number),
the level and above (info by default) and, for those who may see the users,
who made a change (everyone by default); the server answers what matches,
and the new lines follow the choices too.
The filter matches any part of a line (time, kind, the device's room, name,
serial number and radio address, text).
**Clear** sets the filter, the Cubes, the kind, the source or device, the level
and who back to their defaults and loads the log again, the range staying;
it is off while none of them is set.
The choices are in the address after `#log`,
each left out at its default:
`cubes=all`, `range=` one of `10m`, `1h`, `today`, `week`, `month` and `all`,
`kind=` an event's kind, `source=` one of `system`, `config`, `cube`, `device`,
`queue`, `server` and `proxy`,
`device=` a device's serial number
(a link's radio address takes the serial once the devices are loaded),
`level=` `debug`, `warn` or `open`, and `user=` a login name,
so that a reload, a bookmark or a link opens the log with them,
and the log's button opens it with the choices it had.
A choice changes the address in place, so back still leaves the log.
A value the page does not know is dropped from the address,
and so is a device the Cube does not have, once its devices are loaded.
The filter's text is not in the address.

### Setpoint changes

The log has a second view, of the setpoint changes of one room
or one device, of the Cube seen last,
which with several Cubes a choice in the view's head changes
(a user limited to apartments has no such choice),
shown in the log's place at its own address:
`#log?setpoints=all&room=<room uid>` or `…&device=<serial number>`,
`setpoints=no_program` without the week programme's changes,
its own and those a linked device passes on,
and `range=` as the log's, so that a reload and back show the same view.
Where an apartment is shown it lists the changes of the apartment's rooms,
of every Cube that holds some, read room by room, with the apartment's stream
bringing the new ones;
a user limited to an apartment gets it too.
A change it may not name, another user's or a proxy client's,
reads **Someone else**.
Its room or device that is not in the apartment says that it is not there.
Another apartment chosen ends the view, as another Cube does.
The title names the room or the device.
An entry is one line, newest first:
the time, from → to (the setpoint alone where it did not change),
the mode where it changed, and who or what changed it:

| Source | Reads |
|--------|-------|
| a request of a user | their name; **By Massimo** where it names nobody, as in a house without users |
| a client of the LAN proxy | **Proxy** and its address |
| another user's request, or a proxy client, to a user limited to an apartment | **Someone else** |
| the room check | **Room check** |
| a boost or holiday that ran out | **Boost or holiday ended** |
| a window contact | **Window** |
| the week programme | **Week programme** |
| another device's week programme, followed or set back to | **Follows** and that device, as **Follows WT Window**; **Follows a linked device** where the page does not know it; of an entry of several rows, the one that the first row follows |
| nothing above | **At the device** with the device seen first, "(RT Window)", or WT, and a help tip: found by elimination, and often it cannot be told whether it was the RT or the WT |
| a change nobody watched | **Changed while the server was not watching** |

Where the request went another way than a setpoint, it follows in brackets:
restore, placed in the room, linked device, week programme edit, preset edit.

Rows are folded into one entry
where they are of one room, one source, one asker and one new setpoint
and lie at most five minutes before the newest of them,
where none of their devices changed to another setpoint in between.
A second change of a device's mode or holiday's end,
or another one than the entry's, starts an entry of its own,
and a boost, which asks for no setpoint, is never one with a setpoint change.
An accepted limit: a setpoint,
then **Auto** at the same setpoint by the same person within five minutes,
is one entry.
So it is one entry for
a command to a room, a switch of the week programme,
devices that follow a turn at one of them,
and a device's mode that arrives after its setpoint.
The head has how far back, as the log's, and the switch **Week programme**,
on by default; kind, source, level, who, Cubes and the text filter
are not offered.
**Last 20 events** shows 20 entries, not rows:
the page asks on, a page of 200 rows at a time,
until 20 are complete or the log ends;
an entry that an older row could still join is neither shown nor counted.
A time range and all events have **Older events**.
New changes come in on top as they happen.
A holiday's end set says **holiday until** and the time.
A live line folds with the room its device was in as it came.
A room or device without a change says **No setpoint changes**,
one that is not on that Cube (or not in the apartment shown),
or is no uid or serial number at all,
says that it is not there; a deleted room's lines still show.
A load that fails says so as the log does, live lines still coming in,
and at the stream's resync the view reads on from its newest line,
as the log does, what Older fetched kept.
**Whole log** goes back to the log with its own choices,
as does opening the log from another page;
another Cube seen, or another apartment chosen, ends the view too.

### A reset of one's second factor

The page tells a signed-in user that their second factor was reset
(`factor_resets` of `GET /api/v1/me`; AP SecondFactor v1.8, D94-C):
a notice at the top of every page, above the failed sign-ins' and built as it
is, **Your second factor was reset**,
with each reset's date and time and who did it
("on the server's command line" where nobody signed in did),
and under them "If you did not ask for it, tell whoever manages the users."
**Dismiss**, each reset's own, hides it from this page and settles nothing
(AP SecondFactor v1.20, Block 32): the hiding is kept as the preference
`factor_resets.hidden`, or in the browser where the user has no preferences,
and the focus goes on as with **That was me**.
There is no Hide.
The notice goes once the user sets a new second factor up, which settles no
finding either: only a holder of `audit` settles it, among the log's open
alerts, never the user it names, and, while the switch below is on, only an
owner where a user made the reset.

My profile keeps a line under the second factor's notice, "2FA reset on
<time> by <name>" ("by an administrator on the server" for the command line),
from `last_factor_reset` of `GET /api/v1/me`, for as long as the last reset
stands, until the finding is settled, even where a factor has
been set up since; it cannot be dismissed, so that the real user sees it where
someone else closed the notice or set the factor up (D123-A, D129-A).

System settings → Users has the switch **Only an owner settles a second
factor's reset made by a user** (`auth.reset_settle_by_other`,
on by default), which only an owner can use; others see it greyed.

Below it, for a holder of `settings`, the choice **Login names of new users**
(`auth.user_names`): **Any name**, **An e-mail address** or
**An e-mail address whose domain takes mail**, saved at once, with a line that
says when it is checked and that existing names stay.
A user's panel whose name the setting would refuse today carries the badge
**no e-mail address**, for every holder of `users`; nothing is looked up.

### The second factor's warning and its dialog

A notice at the top of every page warns while there is something to do about
your second factor (AP SecondFactor v1.14, Block 18), and the header's pill
with it; it has no Hide:

- the session has capabilities off and you have a factor:
  "Some of what you may do is off until you give your second factor."
  with **Enter code**;
- the session has them off and you have no factor, as after a sign-in with a
  one-time code in place of the password (D113-C):
  "Some of what you may do is off until you enter your one-time code or set up
  a second factor." with **Enter code or set up**;
- you need a factor, have none and no code is asked, signed in through a
  provider too: "You need a second factor, and have none yet."
  with **Set it up**.

Each opens one dialog:

- With a factor it takes the app's code or a recovery code, with **Unlock**.
- Without one, in a session that has capabilities off, it takes your one-time
  code, then **Set up 2FA** (what Enter does), which shows the setup in the
  dialog, or **Only this time**, which shows your next code.
  Where you sign in with codes alone and entered none in the last five minutes,
  **Set up 2FA** takes the code in the password's place too,
  shows your next one, and goes on to the setup.
- Where no code is needed, in a session that has nothing off, or as a user of a
  provider alone who was never given one:
  **Set up now**, or **Later**, which closes the dialog.

A change refused for want of the second factor opens the same dialog by itself,
and is sent again once the session has it.
A code the dialog shows stays until **I have kept it**:
what else would open the dialog waits for that,
and a sign-out leaves the code on the screen, as the password's dialog does,
since it may be the only way back in.
A page signed in with an API key has no session to unlock:
its **Set it up** opens My profile's setup (`#profile?factor`).

### Failed sign-ins on one's own name

The page tells a signed-in user of the failed sign-ins on their own name
that nobody has settled yet (`failed_sign_ins` of `GET /api/v1/me`,
`docs/api-v1.md`; AP FailedSignIns v1.0, D7-A):
a notice at the top of every page, edged as the open server's warning is,
**Failed sign-ins on your name**,
with each attempt's date and time and the address it came from, newest first.
The newest five are listed;
the older ones are counted, "and 2 older",
and listed as those above are settled.
It is read with who is in, after a sign-in and at every load of the page;
an attempt made while the page runs shows at the next.

- **That was me**, each attempt's own (D12-A), settles it for everyone,
  as the log's **Settle** does;
  the page takes it off the notice and reads the log's alerts again.
  The focus goes to the attempt that takes its place,
  else to the one above, and after the last to ☰.
  A refusal is said on the message line;
  an attempt settled elsewhere meanwhile leaves the notice too.
- **Hide** takes the attempts off this person's page, the counted ones too,
  the focus going to ☰:
  they stay open for the admins,
  and a newer one brings the notice back without them (D8-A).
  It is kept as the log's marks are:
  with `preferences` as the preference `signins.hidden`, `{"all": <id>}`,
  which hides every attempt up to that line of the log,
  else in the browser's storage for that user's name.
  No attempt is shown before this has been read,
  so that a hidden one does not flash.
  A save the server does not take is said on the message line,
  and a later one that works takes the line back;
  the page keeps the attempts hidden.
- **Change password** (**Set a password** for a user with keys only), a link,
  opens Personal settings at My profile with that form open (`#profile?password`).
