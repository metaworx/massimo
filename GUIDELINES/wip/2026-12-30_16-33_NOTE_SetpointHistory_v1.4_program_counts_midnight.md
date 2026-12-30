# NOTE SetpointHistory v1.4: program counts midnight

The owner decided on 2026-12-30
that in auto a change at midnight reads as the week programme's.
It widens `program` in "The source" and Block 4, item 4,
which count a switch point only where the programme's temperature changes.

- In auto, midnight is a switch point
  to the temperature the device's own week programme holds there,
  whether it changes there or not,
  since a temporary temperature ends at it
  (`docs/cube-protocol.md`, "How devices report").
- It counts as the other switch points do:
  within 5 minutes by the Cube's clock and the device's offset,
  and once, a midnight once from midnight on, by the device's clock.
- Only in auto, not in a boost that began in auto:
  the end of a temporary temperature at midnight was seen in auto alone.
- `linked` counts it too:
  a partner that follows a change at midnight reads `linked`,
  and a hand's turn back to what midnight brought is no follow.

What this reads as `program` that read otherwise before
is said with the values of `set_by` in `docs/api-v1.md`.
