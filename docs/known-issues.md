# Known issues

What a release is known to do wrong and its own line has not fixed.
Each entry names the lines that show the fault and the line that fixes it.
What a release fixed is in [CHANGELOG.md](../CHANGELOG.md), under that release.

A fix lands on the lowest line that takes it and is merged upward,
so every line from there on has it, and the lines below do not.
An entry leaves this file once no line that is still released shows the fault.

## A failed save's line stays after a later save worked

Seen in 0.17 and 0.18.
Fixed in 0.19.

For a user who is signed in, the page keeps some things on the server:
the web UI's settings, its colour schemes,
and the marks that say which of the log's problems the user has seen.
When saving one of them fails, the page says so on its message line,
near the top of the page:
"Settings not kept on the server: *error*" for the settings and the schemes,
"The mark was not kept: *error*" for the marks.
A later save of the same thing that works does not take that line back,
so it goes on saying that the save failed after the server has the change.

Nothing is lost where the later save worked.
Each save sends all the settings, schemes or marks as they are then,
so the later save carries what the failed one carried.

What takes the line away, in 0.17 and 0.18 alike:

- Another message on the message line, which replaces its text.
- The page reading the Cubes and the rooms afresh, and that working:
  when the page starts, after a sign-in, when another Cube is chosen,
  when a Cube connects, and when the event stream sends a resync.
  The regular poll does not.
- Loading the page again.

A failed save's line has no close control and no timer in these lines.

Fixed in 0.19:
the line has a × to close it,
and a later save of the same thing that works takes its line back,
and no other message the line has been given since.
