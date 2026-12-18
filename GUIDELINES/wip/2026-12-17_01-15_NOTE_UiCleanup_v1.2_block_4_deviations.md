# NOTE UiCleanup v1.2: block 4 deviations

What Block 4 does that the plan does not say, or says otherwise,
and what it leaves for the next revision.

## Decided in the run

Open point 20 is answered **B** (the owner's, 2026-12-16),
and built in Block 4:
the server sends a user's notification of any Cube
on every event stream that user has open.
The plan's "Open points" still lists it.

## Where the work went differently

- A notification about a Cube that is not shown names that Cube in its title,
  where its text does not and the user has more than one Cube.
  Open point 20-B brings such notifications to the page.
  Web Push texts are unchanged.
- A "Cube offline" message also goes
  when a read of the Cubes no longer lists its Cube among the served ones,
  so that a removed Cube leaves no message for ever.
  A failed read leaves it.
- Removing a server says **info**
  where the app ends what is left by itself and nothing is refused or listed,
  although its answer also lists the waiting keys and sessions.
  The plan's two rules for that outcome overlap.
- "Messages stay until closed" holds messages, not result lines;
  its help says so.
- A failure of My profile takes its message back
  when a later change succeeds.
- Result lines and messages share their countdown
  in `src/shared/countdown.ts`, a part the plan does not name.

## Left for the next revision

`push_renew`, new on `main` since v1.2 was written,
has no row under "Kinds":
it shows as info, by the rule for a kind the page does not know.
