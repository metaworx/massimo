# NOTE ChangeRaces v1.3: the answers on the left points

The owner's answers on D11 to D13, 2026-12-04,
the hand-over D12 asked for,
and the assessment D13's question asked for.

## The answers

At the completion gate of Block 5, first without a signal, so an `EVAL`:
D12 'send it to "Fix flaky tests" session';
on D13 the question below,
and "keep the items in the run's note and drop them with it's retirement".
Then "PLAN++ D11-B".
The decisions are in the plan, v1.3.

## The hand-over

Sent to the session "Fix flaky tests" on 2026-12-04, and delivered:
the late-greeting setup's reply timeout grows only where the test scale is above 1;
`TestOneMissedPollKeepsTheConnection`,
and the Send after the resumption in `TestAHeldConnectionResumes`,
keep an unscaled 50 ms on live connections;
none seen to fail;
the shared values come with #541.

## The half-written line

The owner asked whether a write that times out, leaving half a line on the
connection, "is that dangerous, as in data corruption. or just an unexpected
error in this circumstances".
Read from the code; not tested, and not tried on hardware.

- **If it happened,** the client's next line would be appended to the half one,
  and the Cube would get one garbled line.
  The next command would most likely be lost and time out.
  Not ruled out: the Cube acting on part of the line,
  or its reply being taken for the next command's, which would then look
  confirmed.
  What the firmware does, only hardware would show.
- **What it takes:** the system's send buffer, normally 16 KB or more,
  full for the write's 5 s.
  One command at a time waits for its reply, and Massimo's own lines are under
  2 KB.
  With polling on, the default, a Cube that goes silent has its connection
  ended or held within about a minute, and a held one takes no new commands.
  A proxy client's line is passed on at the length the client wrote it.
  No way to get there with Massimo's own lines was seen.
- Ending the connection where a write stops partway would remove it;
  not done (D13-A).

## What else was found

`main` answers the metadata write, pairing's start and stop,
and the 503 refusals before anything is sent, with codes since
"feat(api): Codes for the errors passed through and those stored";
`maint/0.17` does not have it.
Block 6 (D11-B) is therefore for 0.17 alone.
