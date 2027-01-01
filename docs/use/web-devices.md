# Devices that move, return or are replaced

What Massimo keeps of a device when it is moved to another room,
paired again, or replaced by another, and how to say which of these happened.

## A device's lives

Massimo remembers each device by its serial, from the day it is paired.
Its **life** is the time between its pairing and its removal from a Cube,
or until you move it and say that a new one starts.
The log and the history belong to the life they were written in,
so that a device that left a room does not take that room's past along,
and a device that was factory-reset and paired again can pick up where it was.
The exact rules are in [api-v1.md](../api-v1.md), "Device lives".

## Moving a device

On a room's **Devices** tab, once you choose another room for a device,
**Its life** appears under the room.
**Keep its life** is chosen: the device stays the same one and its history goes with it.
**Start a new life in the new room** ends its life in the room it leaves
and starts a new one in the new room; what was logged before stays with the old room.
The question you answer before Send names the choice.
If the move went through but the new life did not start,
the result line says why and the device's form offers **Start the new life**,
which starts it without a second move.
The server remembers the failed move only until it restarts or the device moves again;
after that the offer answers that it no longer knows the move,
and the way to a new life is to move the device back with **Keep its life**
and then again with **Start a new life in the new room**.

## A device that was here before

When a device you pair again was a device of this Cube before,
the pairing's card asks whether it was here before:
**Continue its life** takes up its old life,
**It is a new device** keeps it as a new one.
It does not matter until you answer; nothing is lost either way.

## A device that replaces another

A new device that takes the place of one that is broken or gone is told so,
either by **It replaces a device…** on its pairing card,
or later by **Replaces…** in its ⋯ menu.
A device replaces only a device of its own kind on the same Cube:
the two radiator thermostats count as one kind,
and wall thermostats, window contacts and eco buttons are each a kind of their own,
so that a radiator thermostat never replaces a wall thermostat.
The page asks Massimo which devices this one may replace and lists them with their state:
**active** ones, still in the Cube's list,
**hidden** ones (one on the hidden list that is still in its room is listed
as **hidden, still in its room** and treated as an active one),
**ended** ones that left the Cube or whose life ended,
and **no longer paired** ones, whose removal stopped halfway.
One that another device replaces already is not listed.
Both entries need the capability to change the house's structure;
neither needs the repairs'.
For an active device, or a hidden one still in its room,
choose what happens to it:
**Take it out of its room**, where it stays paired in room 0,
or **Remove it from the Cube**.
Neither is chosen for you.
Massimo then shows what it would send and what that costs,
the name the new device takes and the room it moves into,
and asks a warning question before it does any of it:
both choices end the replaced device's life.
Change the choice and the preview is read again and the question asked again.
A device that is no longer paired can only be removed from the Cube,
which completes its removal.
For an ended or a hidden device there is nothing to choose:
Massimo shows at once what it would send, the name the new device takes
and the room it moves into where the replaced device had one on this Cube,
and asks before it does it, as for an active one;
a hidden device's life ends with the replacement, so that question is a warning,
while an ended device's is a normal question.
The devices offered are those of the same kind:
the two radiator thermostats count as one kind,
and the wall thermostat, the window contact and the eco button one each.
They include ended and hidden devices of other Cubes that Massimo keeps,
but not one that is still active on another Cube,
and not the device the new one replaces already.

**Restore settings**, in the same menu and for a role that may configure,
copies the settings of the device whose life it continues or replaces
(its temperatures, valve settings and week programme) to the new one,
after the same kind of preview.
It stays greyed, with its reason, for a device that is no thermostat,
for one whose life still waits for your answer
(see [A device that was here before](#a-device-that-was-here-before)),
and for one that neither replaces another device nor continues an earlier life,
since there is no source to restore from.

**Life history**, in the same menu for every role, lists the device's lives
on every Cube Massimo keeps, the oldest first:
the life's number, its Cube, when it started and ended, its room,
and whether it replaces another device,
was replaced by another and how,
or is a re-pairing that an earlier life continued or that still waits for your answer.

## A replaced device that came back

A device that a replacement took out of its room, or that was hidden,
may be seen again.
It starts a new life, and the log raises the alert **replaced device back**,
which says how it was replaced and the room its successor took.
**Move it…** on the alert opens the device's move form in its room;
put the device into a room other than that one, or settle the alert by hand.
