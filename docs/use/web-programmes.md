# Week programmes

The page with every room's week programme side by side,
and how to change several at once.

## The page

The page is for those who may set up a Cube.
A user who is limited to apartments does not have it,
whatever the role allows: neither ☰ nor a card offers it,
and its address shows the home page instead
([Apartments and guests](web-apartments.md)).
For anyone else it shows the Cubes' rooms, never an apartment's card,
also where the header has an apartment chosen.
Open it under **☰** → **Week programmes**,
or from a Cube card's **⋯** → **Week programmes** on the home page,
which shows that Cube's rooms alone.
Its address is `#programmes`
(`#programmes?cube=<serial number>` shows one Cube).

Each room with a thermostat has a row, each day a column,
under a line for each Cube.
A day is a bar with its temperatures,
and a screen reader is told its switch points in words.
Rooms with the same week carry the same letter and name each other;
**What the letters mean** lists each letter's week.
A thermostat whose week differs from its room's has a row of its own.
A week is marked in words where it is **out of date**, **not reported**,
**on its way** or **not confirmed**.

**Cube** and **Only rooms with a differing thermostat** narrow what is shown;
the second leaves the rooms where a thermostat's week is not its room's,
and those with a choice not sent yet.
It does not compare the rooms with each other: their letters do.
Where the page loads one Cube at a time
([One Cube at a time](web-rooms.md#one-cube-at-a-time)),
**Cube** has no **All Cubes**:
it shows the Cube seen last and chooses another,
which is then that one.
A change to one Cube at a time, with a Cube chosen here, shows that one.
When the Cubes shown change, **Set for all** closes,
and under one Cube at a time **Copy to…** as well;
the week editor stays, and its edit is chosen for the room it was opened on.
In a narrow window each room is a card,
which shows **One day** or the **Whole week**.

## Choosing and sending

Nothing on this page is sent at once.
What you choose is marked **not sent yet**,
and collects with the other choices at the foot.
A choice the thermostat turns out to have already is dropped.
**Review…** shows what would be sent and what it costs of the radio budget,
and starts the run; the foot follows it.
**Reset** drops the choices.
Where the page loads one Cube at a time,
the foot names the other Cubes that have choices,
and **Reset** drops those too.

- A room's name, or one of its days, opens the week editor.
  The days you change are chosen for every thermostat of the room.
  They stay the room's coming week when you take one of them back:
  **Take the room's** then chooses that week for it.
  What you chose with **Take the room's** is for that thermostat alone.
- On a thermostat's own row, **Take the room's** chooses the week
  the room will have for it, **Give it to the room** chooses its week for the others,
  and **Take back** drops that thermostat's choices.
  **Take back** on the room's row drops all of the room's.
- **Copy to…**, in a room's ⋯, copies the days you tick
  to the rooms you tick.
- **Set for all … rooms…** chooses a week that some room has, or a new one,
  for every room shown.
  A new week that was not edited is added on a second press.
- Both say how many thermostats lose a week of their own,
  and so does **Review…**, except for one you chose **Take the room's** on.

After a send, a room is marked **not read again since the send**
until its values have been read again.
In a narrow window, while something is chosen,
a finished result is one line with **Result**,
which says when the run did not end well;
**Undo** and **Dismiss** are in its dialog.

A result begins with **Finished** only once every room is confirmed.
It begins with **Sent** while a room is not confirmed yet,
which the thermostat may still do,
and with **Ended** where a room failed or was left out.
A **Finished** result leaves by itself after 10 minutes;
its **Dismiss** shows the time left.
Any other stays until you dismiss it.

While a Cube is being sent to, its rooms cannot be changed;
pressing one says so.

With the keyboard, Tab reaches the table once;
the arrow keys move in it, Home and End go to the start and end of a row,
with Ctrl to the first and last room.
