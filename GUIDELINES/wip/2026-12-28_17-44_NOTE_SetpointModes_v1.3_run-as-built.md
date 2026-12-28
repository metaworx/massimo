# NOTE SetpointModes v1.3: run as built

## Deviations

- Block 1: a lost write across midnight still logs its warning,
  but the thermostat's confirmation then goes,
  as it shows its week programme past a switch point;
  the plan's test had it end unconfirmed.
- Block 2 (D16-C, "send auto unless all where in manu"):
  a temperature set in a boost goes in `auto`
  where any boosting thermostat of the room was in auto before it,
  else in manual.
  It is not the room thermostat's mode alone.
- Block 3: in a room of two, the repair is refused
  while a configuration write to the room is on its way and the two differ,
  not only while a thermostat is followed or has a programme pending.
  Programme writes and settings copies take the lock of the configuration
  writes, so a second programme write on the old tag answers 412.
  The preview also names the thermostats
  that have not confirmed their last change.
- Block 4: the check also runs when a pending programme or a hold runs out
  and after a settings copy,
  and a room is held while a device put into it is given its settings.
- Block 6: a House send whose panel is closed as it ends
  says its result on the message line.

## Findings left open

- The LAN proxy's clients' radio writes do not take the lock
  of the configuration writes.
- A thermostat that never takes a repair leaves both directions open
  once the follow-up has given up; the preview's warning is the only guard.
- A boost right after a change of mode,
  or after a held connection resumed,
  can keep the mode from before that change.
- A room whose week programme never changes its temperature
  has no time in the House tile's "Until" label, and is sent `auto` all the same.
- Nothing was tried on a real device:
  that a temperature sent in `auto` holds to the next switch point,
  and whether a device leaves it at a switch point
  of the same temperature, such as midnight.
