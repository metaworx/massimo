# NOTE SetpointHistory v1.3: block 1 measured

Measured on 2026-12-28 on one of the owner's Cubes, the owner at the devices,
and from the store of the five Cubes on the same host
(2026-11-15 to 12-28, 1633 changes, read only).
Nothing was sent by radio.
The findings are in `docs/cube-protocol.md`, "How devices report".

## Results of the block's items

| Item | Result |
|---|---|
| 1, a turn of an RT and a WT | shown 5 to 7 s later, at both in the same reading: which one was turned cannot be told. Turned in the order WT, RT, RT |
| 2, a window | **not measured**: the contacts are in rooms of their own. The rules keep 5 minutes |
| 3, an eco switch | **not measured**: none is paired. Its press reads `device` |
| 4, a boost's end | 30 to 33 minutes after it showed, a room's devices up to 2 minutes apart; `end` is told by the device's own time |
| 5, a switch point | a room's devices up to 3 minutes apart |
| 5, a restart of the Cube | a WT in manual shows as auto, and as manual 140 to 290 s later |
| 6, a week programme | moves the setpoint at once, away from a switch point (seen once in the store); the rule stays |
| 6, a preset | **not measured**; the rule stays |

## The constants

| Constant | Was | Is | Why |
|---|---|---|---|
| a request is kept after its send | 5 minutes | the same | a sent setpoint showed mostly within 10 s |
| distance to a switch point | 5 minutes | the same | 3 minutes at most between a room's devices |
| a contact's change counts | 5 minutes | the same | not measured |
| the mode's row completes an unseen change's | 2 minutes | **6 minutes** | 290 s at most |
| rows fold into one entry | 5 minutes | the same | a room's devices within 3 minutes |

## Deviation

- The mode's late row completes any unseen change, not only a setpoint's.
  After a restart of the Cube the first row of a WT in manual is its mode's alone
  (manual to auto), which the rule did not wait for:
  the second row (auto to manual) read `device`, a hand nobody had there.
  A setpoint's row in between, or another loss of the connection,
  does not end the wait; a restart of the server does.

## Findings left open

- Where the devices of a room hold different week programmes,
  one takes the setpoint of the other, and reads `device`.
  The plan names this ("a switch point that a linked partner passes on");
  it is now seen on a real Cube.
- After a restart of the Cube each WT in manual still gets two entries,
  its mode to auto and back, both `unseen`.

The register's next decision is D13.
