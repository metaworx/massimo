# Room settings

The page with every room's settings side by side,
and how to change several at once.
The week programmes have [a page of their own](web-programmes.md).

## The page

The page is for those who may set up a Cube.
A user who is limited to apartments does not have it,
whatever the role allows: neither ☰ nor a card offers it,
and its address shows the home page instead
([Apartments and guests](web-apartments.md)).
Open it under **☰** → **Room settings**,
or from a Cube card's **⋯** → **Room settings** on the home page,
which shows that Cube's rooms alone.
Its address is `#roomsettings`
(`#roomsettings?cube=<serial number>` shows one Cube).

There is a card for each setting:
comfort, eco and open-window temperature, open-window minutes,
maximum and minimum temperature, boost duration and valve opening,
the descaling run's day and hour, maximum valve opening, valve offset,
temperature offset, the display of a wall thermostat (WT), and the key lock.
A WT lacks some settings: the card says how many are left out.

A card's head has a badge for each value in use,
with the number of devices that will have it once sent,
and the change where that differs.
It carries a warning mark where a device's value is **on its way**,
**not confirmed**, **out of date** or **not read again since the send**;
its menu says how many.
One card is open at a time.
It lists each Cube, its rooms and, under a room, its thermostats,
each with its value once sent, or **mixed**.
A room is unfolded where its thermostats' values differ,
now or once sent, where one of them is unknown,
and where one is chosen;
what you fold or unfold yourself stays so.
The thermostat that **differs** is told by the values once sent:
the one without the room's most common value,
and each of them where no value is the most common.
A value is marked in words where it is **out of date**, **not reported**,
**on its way**, **not confirmed** or **unknown**.

The Cubes stand in the order of their cards on Home.
**Cube** and **Only differences** narrow what is shown;
the second leaves the settings with more than one value.
Where the page loads one Cube at a time
([One Cube at a time](web-rooms.md#one-cube-at-a-time)),
**Cube** has no **All Cubes**:
it shows the Cube seen last and chooses another,
which is then that one.
A change to one Cube at a time, with a Cube chosen here, shows that one.
A badge's menu closes when the Cubes shown change.
The **Week programmes** card leads to that page.

## Choosing and sending

Nothing on this page is sent at once.
What you choose is marked **not sent yet**,
and collects with the other choices, those of Week programmes included,
at the foot.
**Review…** shows what would be sent and what it costs of the radio budget,
and starts the run.
Where the page loads one Cube at a time,
a card and the foot name the other Cubes that have choices,
and **Reset** drops those too.

A value's badge in a card's head offers:

- **Filter** marks who will have the value once sent, in full or in part,
  and greys the others; **Show all** takes it away.
- **Set all … rooms to …** chooses it for every room shown.

The badge of a Cube, a room or a thermostat offers:

- **Reset to …** takes back what was chosen for it.
- **Set others like this** chooses its value for the room, the Cube
  or all Cubes shown.
- **Values in use** and **Other value**.

The temperature offset is each device's own:
it is set for one device at a time, never for a room or for all.
The key lock needs the capability `lock`;
without it the card shows the values and offers no choice.

A value outside its range is refused, and the menu says why;
so is a minimum above the maximum, also on **Reset**.

Cubes being sent to are left alone:
**Set all** and **Set others like this** take the other Cubes
and name those left out.
Where only such a Cube would change, the choice says why it cannot.
A Cube shown whose values are not read yet is named as left out too.
A key lock chosen is not sent once the capability `lock` is gone;
the foot says so and offers to remove the choice.
It counts for nothing in the values once sent,
and its entry offers **Reset to …** alone.

With the keyboard, a badge opens with Enter or the down arrow;
the arrow keys, Home and End move in its menu, Escape closes it.
