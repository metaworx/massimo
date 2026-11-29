# AP RadioHealth v1.4: Communication errors, checks and repair

## TL;DR

Massimo finds, resets and repairs what goes wrong between the Cube and its
devices; a command counts by its results, the original software is a baseline.
Built by sub-agents on 2026-11-15 and 16: Blocks 1–7 and 9–12 merged,
the run's decisions with them; left open are Block 8, Block 14 and,
after the spare-Cube run, Block 13.
Every NOTE on the plan is folded in (v1.4): the decisions into the Discussion,
how the blocks and the run went under the blocks and in "How the run went".

- **Errors:**
  byte 4 → the failed radiogram; 0x08 "communication error", 0x40 "link error"
- **Resets:**
  a command's flagged devices first, its room's and those it addresses;
  a flagged device that reports, once a day
- **Watched:**
  slots (< 5 free a Warn, < 2 an Error), flags back or lasting,
  C lines against the list, disagreeing rooms, drift
- **Repair:**
  the `repair` capability; each repair previewed, then run; "unlink all" apart
- **Next:**
  Block 8 → an unconfirmed room command re-sent once,
  one re-send a day per room with Block 9's (D199-A);
  Block 14 → the run's follow-ups;
  Block 13 → after the spare-Cube and hardware runs of Block 11's re-link
  and Block 12 (not run: nothing was sent to a Cube)
- **RoomMajority:**
  AP RoomMajority (#410) changed D188's order,
  the configuration repair and Block 7's third tier:
  built as the Discussion's last section says

### Blocks

1. Byte 4: the failed radiogram, decoded and logged (merged, #309)
2. Room commands reset their flagged members first, for 0x08 only (merged, #311)
3. "Communication error": the names in the UI, the log and the docs (merged,
   #309)
4. A flagged device that reports is reset, once a day at most (merged, #311)
5. A Cube whose slots stay full is warned of (merged, #317)
6. A flag that keeps coming back is reported (merged, #315)
7. C lines and room masters checked against the metadata, and each room (merged,
   #317)
8. An unconfirmed room command is re-sent once (open: builds on AP RoomConfirm)
9. Disagreeing members and programme drift are reported (merged, #313)
10. The `repair` capability (merged, #312)
11. Repair actions: resets, configuration, links, rooms (merged, #312;
    item 4's spare-Cube run to come)
12. "Unlink all and re-link", behind its own warning (merged, #312;
    its spare-Cube run to come)
13. A room whose link error lasts is re-linked, where it is safe (open:
    waits for the spare-Cube and hardware runs)
14. The run's follow-ups: pairing's default name, a name too long,
    each flag notified, the preview's resets (open)

## Discussion

The D102 work (2026-11-14 and 15) asked whether Massimo should reset a device's
transmit error itself.
The tests are done, D115 the last;
the analyses this plan rests on are
`wip/2026-11-14_19-15_ANALYSIS_RadioHealth_transmit_error_d102.md`,
`wip/2026-11-14_20-30_ANALYSIS_RadioHealth_transmit_error_d102_v2.md`
and `wip/2026-11-15_11-44_ANALYSIS_RadioHealth_transmit_error_d102_v3.md`.
Where they and this plan differ, this plan holds.
The decision numbers are this plan's own.

The owner, 2026-11-15: "D 153 A, 154 A,
156 A … PLAN+ RadioHealth + DeviceUnPairingFix"; then, on what the plan is for:
"we cannot know for sure,
that what the legacy app sends as commands to the cube work reliably in all
circumstances … take the legacy protocol as a baseline but be vigilant to
logical errors also there … One of the most important things would be to focus
on how to reliably recover from erroneous situations";
and "We don't need to know the internals of the radio signals.
We need to know the working commands we need to send to the CUBE in order to get
reliable results."
Then "D 162 A, 163 A … with B as a separate repair step with a special warning
and confirmation", and "PLAN+ both".
To the gate of v1.1: "102 B -
with a warning if it comes back with the next report?", "157 EVAL B -
as long as we know all devices have reported recently … only once,
reporting as warning,
marked seen if the auto-repair clears it. an error if it stays for more than
24hrs? what would mark a 'clear'?", and "does D102 need a 'job queue'?"
To the run of v1.2: "EXEC RadioHealth 1-2", "the entire AP is due",
"Use sub agents if you can split the work onto multiple sessions";
and to its last gate "D203 A, PLAN++".

**Settled:**

- **D112-A** (2026-11-14): byte 4 decoded, logged with the flag and shown
  in the device's details.
- **D116-A:**
  one plan, after the tests; its link repair is D157.
- **D153-A:**
  the analyses rest here.
- **D154-A:**
  byte 5's 0x08 is called "communication error",
  as the original's UI calls it ("Communication error!",
  "Kommunikationsstörung!"); "link error" stays for byte 6's 0x40,
  which the original names `transmitError` and explains as "The radio
  communication with another MAX! device in this room is disturbed."
  The API fields keep their names.
- **D156-A:**
  removal and moves are AP DeviceUnPairingFix's.
- **D162-A:**
  checks in three tiers,
  corrections only where no person's intent can be behind the difference:
  Massimo's own room commands confirmed per member and re-sent once;
  members of a room that disagree reported, then the room's state re-sent once;
  programme and clock drift reported only.
  Each correction rate-limited and behind the duty hold.
- **D163-A, with B apart:**
  owner-and-manager repair actions, each with its cost shown first:
  reset the communication errors of a room or a Cube,
  re-send a device's configuration, re-link a room adding only;
  "unlink all and re-link" is a step of its own,
  behind a warning and a second confirmation.
- **D113:**
  moot (#283, #287).
- **D102-B, with a warning:**
  one `r:` when a flagged device reports, at most once a day;
  its flag back by its next report, or later that day,
  a Warn and no more automatic resets for it until it stays clear a day;
  still flagged after 24 hours, an Error.
  The flag is set only by a failed radiogram of the Cube,
  so a flag back so soon means the Cube failed again.
- **D110-A:**
  one `r:01` per flagged member of the numbered room before a room command;
  T135 showed the room number deciding every member.
- **D111-A:**
  0x08 only; 0x40 is the devices' own report.
- **D164-A:**
  detection, reset and repair in this plan; AP LegacyLogs kept its Block 15,
  which became AP RoomConfirm, on which Block 8 builds.
- **D165-A:**
  C lines and room masters against the metadata at every greeting,
  C line and metadata write, at no radio cost.
- **D166-A:**
  a new `repair` capability, the owner's and `manager`'s by a migration,
  in the integration role's ceiling;
  "unlink all and re-link" needs `repair` and `structure`.
- **No job queue** for D102 (the owner's question): see the Analysis.

**Settled in the run** (2026-11-15 and 16; the questions as asked,
with the owner's words,
are in "The run's questions and the owner's answers" below,
from the four decision NOTEs of v1.2 folded in;
how the run went is "How the run went"):

- **D180-B:**
  the `device_error` notification names the communication error or the link
  error, with the radiogram that failed (#318).
- **D181:**
  the flag alert names, of the radiograms that failed while the flag stayed set,
  the most severe, then the oldest;
  severity by the original software's categories: Assignment and Remove,
  then Configuration, then Control, then the rest (#318).
- **D182-A:**
  a line sent directly to a flagged device that is not the command's Target gets
  an `r:` first too (#318).
- **D183-B:**
  a command of `r:` lines alone passes the duty and free-slot holds;
  an `r:` takes no air time and no slot (#318).
- **D184-A:**
  a repair's preview counts 1.25 % per radiogram until the spare-Cube run
  measures it.
- **D185-A:**
  a device the list lacks is listed under the name given,
  else "<room> <type> <n>" (#318); a room the list lacks is named by the user.
  D201 changes the long name.
- **D186:**
  moot.
- **D187-B:**
  a wall thermostat back from new batteries is taken as it is; the owner:
  "if someone changes the batteries,
  they can also verify if it's on auto or manu or whatever."
- **D188-A, refined:**
  a disagreeing room's re-send takes Massimo's setpoint within the 15 minutes
  (auto again where a switch point passed since),
  else what most of its thermostats show, else the wall thermostat's state,
  else only the report (#318); as AP RoomMajority changed it,
  see "Rules changed by room majority" below.
- **D189-A:**
  the clear's Info settles the Warn and the Error.
- **D190-A:**
  the kind "error watch".
- **D191-A:**
  a device without a valid state since the Cube's restart starts its 24 hours
  again at a `serve` restart.
- **D192-A, with thresholds:**
  no reconnect of its own (the refresh interval is in Maintenance);
  fewer than 5 free slots at two readings an hour apart a Warn,
  fewer than 2 an Error (#317).
- **D193-B:**
  the original software's room-list writes through the proxy get no quiet
  minutes; "such a user probably knows what they do."
- **D194-A:**
  the UI fixture's window contact has its C line; the full suite is CI's (#317).
- **D199-A:**
  one lost room command, one extra write:
  Block 9 leaves a room alone while it has an open or unconfirmed confirmation,
  and Block 8's re-send and Block 9's share one re-send a day per room (Block
  8).
- **D200-A:**
  pairing prefills "<room> <type> <n>" as well (Block 14).
- **D201, the owner's own:**
  "leave it too long with the warning mechanism of a too long value before
  saving (similar to the limit used in the paring time) so the user needs to
  correct the value but they know what it is.
  In case of no user interaction, drop the room name."
  (Block 14).
- **D202-A:**
  each flag's start is notified, within the half-hour limit (Block 14).
- **D203-A:**
  Massimo's setpoint is re-sent only while a thermostat of the room still shows
  it, so that people's later changes are not undone.
- **D204-A:**
  a repair's preview counts the queue's resets too (Block 14).

**The run's questions and the owner's answers** (from the four decision NOTEs of
v1.2: NOTE RadioHealth v1.2: open decisions of the run,
owner decisions of the run, decisions of blocks 5 and 7,
owner decisions of blocks 5 to 7).
The run raised D180 to D188 on 2026-11-15,
under the owner's `EXEC RadioHealth` and "the entire AP is due",
each written as recommended; the owner answered the same day,
and Blocks 5 to 7 raised D189 to D194.
The blocks were built by sub-agents and were in pull requests #309 (Blocks 1
and 3), #311 (Blocks 2 and 4),
#312 (Blocks 10 to 12) and #313 (Block 9) when the questions were asked.

- **D180.
  The `device_error` notification said "reports an error" for both flags**
  (Block 3).
  A (recommended): leave it, decide separately.
  B: name "communication error" and "link error".
  **Answer: B.**
- **D181.
  The flag alert's `failed_radiogram`**
  (Block 1) was the device's current one,
  not that of the line that set the flag.
  A (recommended): keep the current one.
  B: the one of the line that set the flag.
  Asked again with an example:
  the device's byte 4 can change while the flag stays set (at 10:00 the Cube's
  time push 0x03 fails and sets the flag; at 14:00 a setpoint 0x40 fails too,
  the flag still set, byte 4 now 0x40);
  the alert of `GET /api/v1/log/alerts` points at the log line that set the flag
  and stays until settled;
  A as built names the radiogram that failed last (ControlMode, 0x40),
  B the one that set the flag (TimeInformation, 0x03);
  either way the log keeps both lines.
  **Answer, a third way:** the owner: "the most severe one,
  then the oldest one".
  The alert names, of the radiograms that failed while the flag stayed set,
  the most severe, and of two as severe the oldest;
  severity highest first by the original software's categories
  (`docs/cube-protocol.md`, "FrameType"): Assignment and Remove (0x20 to 0x23,
  0xF0), which change the system's structure; then Configuration (0x10 to 0x12,
  0x82); then Control (0x40, 0x41, 0x43, 0x44, 0x80);
  then the rest (the time push 0x03, the wakeup 0xF1, codes the list lacks).
- **D182.
  A radio line sent directly to a flagged device that is not the command's
  Target** (the room configuration write's per-device lines,
  the copy steps) got no `r:` first (Block 2);
  the original resets every flagged device in a command's scope.
  A (recommended): reset it too, a small follow-up of Block 2.
  B: leave it, `docs/testing-writes.md` keeping it as a known limit.
  **Answer: A.**
- **D183.
  A command of `r:` lines only waited behind the free-slot hold**
  (Block 4), although an `r:` takes no slot:
  below 5 free slots an automatic reset waited 5 minutes.
  A (recommended): leave it, at most once a day per device.
  B: let `r:`-only commands pass the slot hold.
  **Answer: B.**
- **D184.
  The duty cost of a repair's preview**
  (Block 11) is 1.25 % per radiogram;
  `docs/cube-protocol.md` records more for some (0x10 one day +8 %, 0x11 +3 %).
  A (recommended): keep 1.25 % until the spare-Cube run measures it.
  B: per-command costs now.
  **Answer: A.**
- **D185.
  Listing a device into a room the list lacks**
  (Block 11) needed a name from the user.
  A (recommended): keep that.
  B: make one up, such as "Room N".
  **Answer, A with a default:** the owner: "legacy uses '<type>
  <n>' as default. I would use '<room_name> <type> <n>' as default". Read
  as: a room the list lacks is still named by the user; a device the list
  lacks gets "<room name> <type> <n>", n the next number free among that
  room's devices of the type, which the user may change.
- **D186.
  Merging #312 before the spare-Cube run** of the re-link (Block 11 item 4)
  and "unlink all and re-link" (Block 12).
  A (recommended): merge;
  nothing in it runs by itself and the docs say the two are untested on
  hardware.
  B: hold #312.
  **Moot, #312 was merged.**
- **D187.
  A wall thermostat back from new batteries**
  (Block 9) comes back in auto (`wall_reset`) while the radiator thermostats
  keep a manual setpoint;
  the room's re-send then took the wall thermostat's state,
  which puts the room back on its programme.
  A (recommended): do not take a wall thermostat's state for the re-send when it
  had a `wall_reset` during the disagreement, only report it.
  B: keep it as built.
  **Answer: B**, the owner: "if someone changes the batteries,
  they can also verify if it's on auto or manu or whatever."
- **D188.
  How long a setpoint of Massimo's counts as the room's intended state**
  (Block 9): 15 minutes before the disagreement began,
  so that a person's later wheel turn is never overridden.
  A (recommended): keep 15 minutes.
  B: longer, which catches more battery cases but can override a person's
  change.
  **Answer: A, refined**, the owner:
  "15' unless there it was on auto then and the programme changed in those 15
  minutes. then it would be the programme's new value. or use the room's
  majority."
  Read as the room checks' re-send, in this order:
  (1) Massimo's setpoint to the room within 15 minutes before the disagreement
  began, or during it, where that was auto mode auto again,
  which takes the programme's value now,
  also past a switch point within those 15 minutes;
  (2) else the state most of the room's thermostats show (more than half);
  (3) else the wall thermostat's state; (4) else only the report.
- **D189.
  The clear's Info settles the Warn and the Error**
  (Block 6).
  A (recommended): yes, as built, as "marked seen if … it clears" (D157);
  a person can still mark them.
  B: only a person's mark.
  **Answer: A.**
- **D190.
  The kind's name in the log, "error watch".**
  A (recommended): keep it; it covers both flags and the three lines.
  B: another name.
  **Answer: A.**
- **D191.
  A device without a valid state since the Cube's restart keeps its 24 hours
  across a `serve` restart.**
  A (recommended): not for now;
  it needs its flag kept in the log in another form.
  B: keep them, with that record.
  **Answer: A** (it starts again at a `serve` restart).
- **D192.
  A reconnect for Block 5's second reading.**
  A Cube's free slots are read from S replies and from the H line of each
  greeting;
  the second reading an hour after the first can come only with the periodic
  refresh (6 hours by default), so the warning can come that late.
  A (recommended): no reconnect of its own; the slots stayed held for months,
  so a warning hours late is acceptable.
  B: reconnect once, an hour after the first full reading (no radio time).
  **Answer: A, with new thresholds:** the owner:
  "not required. user can set this now in maintenance settings" (the refresh
  interval).
  "I would make the threshold of empty slots to be <5 for 1hr for a warning,
  <2 an error."
  Read as: free slots below 5 at two readings an hour apart, a Warn;
  below 2 at two readings an hour apart, an Error; each once,
  and an Info once they are back at 5 or more.
- **D193.
  The original software's room-list writes through the proxy** get no quiet
  minutes in Block 7, as Massimo's own structure changes do:
  a move made with the original software warns, then clears within minutes.
  A (recommended): the same quiet minutes, keyed on the proxy's `m:` writes,
  a small follow-up.
  B: leave it.
  **Answer: B**, the owner: "such a user probably knows what they do."
- **D194.
  The UI test fixture's window contact has an L entry and no C line,** so Block
  7 reported a listed device without a C line only where the Cube has no L entry
  for it either (on hardware, a device the Cube reports always has its C line).
  A (recommended): give the fixture its C line,
  in a change of its own run against the full suite,
  and the check the plan's wording.
  B: keep the narrower rule.
  **Answer: A**; the full suite runs in CI.
- **D199 to D204** were asked at the end of the run (below,
  in "How the run went") and answered A, except D201 and D204 as settled above;
  their questions: D199, one lost room command, two re-sends:
  Block 8 re-sends an unconfirmed room command at about 5 minutes,
  Block 9 a disagreeing room's state at about 20 (A:
  Block 9 leaves a room alone while it has an open or unconfirmed confirmation
  and the two share one re-send a day per room; B:
  Block 8 uses Block 9's re-send and limit).
  D200, pairing's default name, now an empty name (A:
  the same "<room> <type> <n>", prefilled; B: leave it).
  D201, a default name past 32 bytes ("Wohnzimmer Heizkörperthermostat 1" is 34)
  (A: cut the room's name, as built; B: "<type> <n>" alone; C:
  shorter type words); **the owner's own answer stands as settled.**
  D202, a second flag set while the first stays set is not notified (A:
  each flag's start notified within the half-hour limit; B: one notification,
  as built).
  D203, D188's first step keeps "while a thermostat still shows it" (A: keep it,
  so that a setpoint nobody shows any more does not override later changes; B:
  drop it).
  D204, a repair's preview counts only its own resets, not the queue's,
  though an `r:` costs nothing (A: count them too,
  the engine giving the prelude's list, a small follow-up; B: leave it).

**Rules changed by room majority**
(NOTE RadioHealth v1.3: rules changed by room majority).
AP RoomMajority (merged with #410,
retired on 2026-11-24) changed three of this plan's rules;
the code and `docs/api-v1.md` follow the rules below,
and where this plan's text states the old ones, these hold.
Wherever one thermostat stands for its room,
one order decides it (`internal/roomorder`, RoomMajority.D9):

1. a thermostat the Cube holds no valid state for is passed over at every step;
2. what more than half of the room's thermostats share;
3. the room's master, where it is a thermostat of the room;
4. the room's wall thermostat;
5. its first radiator thermostat, then each other one, in the Cube's order.

- **D188, the room checks' re-send** now runs:
  (1) Massimo's own room command from the last 15 minutes, as before;
  (2) the state the room's thermostats showed before a structure change brought
  a newcomer into it,
  held for the room (taken by `PUT …/devices/{rf}` and the repair's Place),
  otherwise what more than half of the thermostats show; (3) on a tie,
  the state of the thermostat whose mode or setpoint someone changed last,
  a switch point counting only against thermostats in auto,
  and a first sighting,
  a boost's end or a holiday's end at its until being no one's change;
  (4) the master's, the wall thermostat's, the radiator thermostats' state,
  the first with one; (5) none.
  The hold is dropped when the thermostats agree,
  at a later change by hand to another state,
  at a newer room command of Massimo's other than the held state,
  after 24 hours, and once a held holiday has ended.
  Its one re-send is exempt from the once-a-day limit.
  `from` gains `newest`, `master` and `radiator_thermostat`,
  and `before_change: true` marks a held state.
- **D163-A, the configuration's repair** re-sends what the report names:
  the room's configuration over its thermostats, the device's own included,
  not over "the others".
  Each group (the temperatures,
  the valve settings) and each day of the programme is what more than half
  share, else the first of the order's.
  It refuses only a room without another thermostat with a valid state,
  and re-sends only the days that differ.
- **Block 7's report of members that differ (D162-A, third tier)** takes
  the same room-level configuration and compares the programme day by day.
  While a thermostat of the room has not reported since the Cube's restart,
  every finding of the room's thermostats stays as it was,
  neither found nor cleared.
  A thermostat the Cube marks out of date is passed over and keeps its finding,
  as do those of a room with fewer than two thermostats with a valid state.

**Open, written here as recommended:**

- **D157.
  An automatic re-link when a member's 0x40 lasts**
  - **B, with conditions (recommended).**
    Block 13:
    - only when every thermostat of the room reported within 15 minutes
      and no member has 0x08; window contacts left out of the condition,
      and a silent partner reported as such, which a re-link cannot fix;
    - no wakeup to probe: it makes devices listen, not report;
    - once per room and day, a Warn when it acts, marked seen when it clears;
    - cleared: the Cube's free slots back at their count before it,
      then every member that had 0x40 without it at two reports in a row,
      and no new 0x08;
    - an Error when 0x40 lasts 24 hours, repaired or not;
    - only after Block 11's manual re-link passed on the spare Cube and on
      hardware; its setting off until then.
  - **A.**
    None automatic: Block 6 names a lasting 0x40,
    Block 11's re-link is the owner's.

## Analysis

What is known (the analyses; `docs/cube-protocol.md`,
"Lessons from the hardware days", the byte at offset 4,
"Set temperature (0x40) addressing";
AP LegacyLogs' analyses of T134 and T135 on `main`):

- **The flag** (0x08): the Cube's last radiogram to the device failed;
  byte 4 names it and keeps its value after an `r:`,
  so it is read only with the flag.
  Nearly always the Cube's own time push (0x03),
  also a client's radiograms (0x21, 2026-11-15).
- **Clearing it:**
  `r:` (no radio time, no slot) or a Cube restart, never the device's reports.
  A reset device stayed clear for days.
- **Room commands:**
  a room-flagged 0x40 sets every member of the numbered room,
  whichever member its header names, one slot and 3 % each (T135);
  a device of another room named in the header takes it too.
  The devices do not pass a Cube's command on among themselves;
  they do pass on a wheel turn.
  To an all-flagged room,
  room commands were accepted and lost (2026-11-13 and 14).
- **The original software** resets every flagged device in a command's scope
  before it, whatever byte 4 (its category rule never applies:
  `FrameType`'s map is emptied at start-up); never on its own, never for 0x40.
- **Slots:**
  a radiogram for a device that does not answer holds its slot until the device
  answers or the Cube restarts; one Cube held 49 of 50 for months,
  shown only in its greetings.
  Room-flagged link radiograms took a slot per member,
  the addressed member's at once, the others' at the next wakeup (T134).
- **Names:**
  the original reads 0x08 as its radio error and names 0x40 `transmitError`
  (parameter `unreachable`).
- **Time:**
  no job queue is needed.
  Each Cube is polled every 10 s, and a changed entry is an event:
  D102's reset and its warning are checked at the device's report.
  "Still flagged after 24 hours" is a timer keyed by the device,
  set when the flag shows and cancelled when it clears,
  as the notify engine's `delay` and `cancel` work (`internal/notify/rules.go`);
  its periodic `scan` covers a device gone silent.
  The times (flagged since,
  last reset) are kept per device and seeded at `serve`'s start from the store's
  log of flag changes, so a restart does not set them back.
- **C lines and metadata:**
  a device's room for the Cube is its C line's room byte, not the metadata's;
  the previous owner's unlisted devices, their C lines in rooms 4 and 5,
  blocked those rooms' commands.
  The Cube changes a C line only once the device acknowledged,
  1 to 4 minutes later.
- **Confirmations**
  (AP RoomConfirm, on main since #316): a setpoint,
  key lock or display write opens a confirmation per device,
  a room's write one per visible thermostat of the room by its C line;
  5 minutes after the Cube's answer,
  the devices that do not show it are `unconfirmed` (an event at warn naming
  each, with what it shows and its flags),
  and a device that shows it later is `confirmed_late`.
  Tested on hardware 2026-11-15:
  a room of three radiator thermostats confirmed manual and auto in 20 to 25 s.

The code:

- `internal/protocol/cube`:
  `radiogram.go`, the radiogram types and their categories;
  `DeviceState.FailedRadiogram`.
- `internal/engine/queue.go`:
  the prelude's resets (the Target, a room's flagged members,
  the devices a command addresses directly),
  the holds an `r:`-only command passes; `Queue.Concerns`, `Pending`, `Holding`.
- `internal/server`:
  `autoreset.go` (Block 4), `errorwatch.go` (6), `slots.go` (5),
  `congruence.go` (7), `drift.go` (9, its re-send and daily limit),
  `repair_api.go` (10 to 12), `logalerts.go`; and AP RoomConfirm's `confirm.go`,
  `rt.roomConfirmation(room)` a room's open confirmation, nil for none,
  and `setpoint()` running `rt.intend(…)` before `rt.setpointConfirm(…)`.
- `internal/cubeio/rooms.go`, `move.go`: AP DeviceUnPairingFix's link half,
  which Block 11's re-link uses.
- `internal/roomorder`:
  AP RoomMajority's one order of the thermostat that stands for its room (see
  the Discussion).

## Implementation Plan

Every block brings its `CHANGELOG.d/` fragment and its docs; the UI's
texts in all six languages (FR, IT, NL, PL machine-translated, marked).

### Block 1: Byte 4, the failed radiogram

**Done** (#309); how it went in the NOTE of the run.

1. `internal/protocol/cube`:
   the radiogram types (codes and names of the original's jar) as a Go type;
   `DeviceState.FailedRadiogram`, set from byte 4 only with 0x08;
   the decoder's comment for offset 4.
2. The device state's `failed_radiogram` in the API (omitted without the flag),
   the OpenAPI file, `docs/api-v1.md`.
3. The log's flag change names the type.
4. Tests: captured entries with 0x03, 0x21, 0xF1, and 0x09 without the flag;
   an unknown code kept as a number.

**How it went.**
The types are `cube.RadiogramType` (`radiogram.go`),
tested against the list in `docs/cube-protocol.md`;
the `RF*` constants are typed from it.
`failed_radiogram` also reaches the virtual wall thermostat's state,
the state's times, the process log,
the flag alert and `massimo status` and `watch`.
The proxy's virtual entries never set byte 4; a test holds them byte for byte.
D181 followed (#318): the flag alert ranks the radiograms by the original
software's categories.


- **Verification:**
  `MASSIMO_ENV_FILE=/dev/null go test ./...`, `TestOpenAPICoversRoutes`,
  `gofmt -l .`, `go vet` on three platforms, `GUIDELINES/shared/tools/check`.

### Block 2: Room commands reset their flagged members first

**Done** (#311), with D182-A's direct lines (#318).

1. `internal/engine/queue.go`:
   before a room command's radio lines,
   one `r:01,<address>` per device whose C line names the room and whose 0x08 is
   set; after a discard, the same once more and one retry.
2. `deviceInError` reads 0x08 only (D111-A).
3. Each reset at Info, with the device and the room.
4. Tests against the fake Cube, exact lines: two flagged members, a
   member with 0x40 alone, a device command with 0x40 alone.

**How it went.**
A command's rooms are found from its room-flagged `s:` lines;
`cube.ParseResetError` skips the devices its own `r:` lines reset.
A device setpoint, addressed as its room,
resets the room's flagged members too (D110-A).
A discarded line with nothing reset is not retried.
D182-A (#318) covers the copy's 0x40 step too.


- **Verification:**
  the Go gate, `make race`, `make cross`, the lint commands,
  `GUIDELINES/shared/tools/check`.

### Block 3: "Communication error"

**Done** (#309), with D180-B's notification (#318).

1. The badge for 0x08 reads "communication error",
   its title the failed radiogram;
   "link error" for 0x40 with the original's sentence; the log the same.
2. `docs/ui.md`, `docs/api-v1.md` (the fields' meaning), `README.md`.
3. `tools/ui-test/`:
   the badge and its title at 1100 and 390 px.

**How it went.**
The badge's key is `badge.communicationError`;
the 0x08 badge's title is a sentence of Massimo's, then the failed radiogram;
problem badges carry titles.
The dated findings of `docs/cube-protocol.md` keep "transmit error".
D180-B notifies once, at the first flag (D202-A, Block 14,
asks for each flag's start).


- **Verification:**
  `make ui-test`, the Go gate, `GUIDELINES/shared/tools/check`.

### Block 4: A flagged device that reports is reset (D102-B)

**Done** (#311), with D183-B (#318).

1. `serve`, at each changed entry of a device whose 0x08 is set (a new valid
   entry, its values changed): one `r:01`,
   unless its last automatic reset is less than a day old or Block 6 holds it;
   at Info; not while a command of Massimo to its room is in flight.
2. The device's last reset kept, and seeded at start from the store's log.
3. Tests against the fake Cube: a report, one `r:`; another the same day,
   none.

**How it went.**
A report is a change of a value the device sends itself;
a reset counts once the Cube took it; the new kind `error_reset`;
`Queue.Concerns` leaves a device alone while a command to it or its room waits
or runs.
The review found one bug:
an automatic reset was sent before the store's log of earlier resets was read,
after a restart; fixed before the pull request, with a test.
D183-B (#318) lets an `r:`-only command pass the duty hold as well as the slot
hold (the owner accepted it).


- **Verification:**
  the Go gate, `make race`, `GUIDELINES/shared/tools/check`.

### Block 5: A Cube whose slots stay full

**Done** (#317), with D192-A's thresholds: fewer than 5 free a Warn,
fewer than 2 an Error, each at two readings an hour apart.

1. Free slots at 1 or 0 at two readings an hour apart,
   nothing of Massimo in flight: a Warn and an alert, once; back above, Info.
2. The Cube's panel says so and points to its Reboot (owner-only),
   which drops them.
3. Tests with a greeting of 1 free, read twice.

**How it went.**
As built (D192-A): free slots below 5 at two readings an hour apart a Warn,
below 2 an Error, and an Info when back at 5 or more, not the plan's 1 or 0.
A reading counts when no `s:` line was accepted in the 15 minutes before it;
S replies are read through a wrapper of the queue's gateway;
no reconnect of its own,
so the second reading can come only with the periodic refresh (6 hours by
default); the API's `slots_low`; each `slots` event settles the one before it.


- **Verification:**
  the Go gate, `make ui-test`, `GUIDELINES/shared/tools/check`.

### Block 6: A flag that keeps coming back (D102-B)

**Done** (#315).

1. A device whose 0x08 is back by its next report after a reset,
   or later that day: a Warn, once a day, with the failed radiogram;
   Block 4 leaves it alone until it stays clear for a day.
2. A device flagged for 24 hours: an Error, through a timer keyed by the
   device (the notify engine's `delay`, cancelled when the flag clears);
   the flag's start seeded from the store's log at start.
3. A 0x40 that lasts 24 hours: an Error the same way;
   Block 13 may act before it.
4. Tests with the fake Cube and the notify engine's clock.

**How it went.**
One kind, `error_watch`, with `what` back, lasting or clear (D190-A).
"Back" is an entry read after the Cube answered the reset;
the timers follow the notify engine's pattern, not its code;
no Error while the Cube is offline;
the clear settles the Warn and the Error (D189-A).
A device without a valid state since the Cube's restart starts its 24 hours
again at a `serve` restart (D191-A).


- **Verification:**
  the Go gate, `GUIDELINES/shared/tools/check`.

### Block 7: C lines against the metadata (D165-A)

**Done** (#317), with D194-A.

1. At every greeting, every C line, and every metadata write, without radio:
   a device whose C line's room differs from the metadata's;
   a C line in a room with no metadata entry (it blocks that room);
   a metadata entry the Cube has no C line for; a type that differs;
   a room whose master in the metadata (the room's address in the M line) is no
   device of the Cube, a device of another room, or no thermostat,
   warned only while no unread warning for it exists.
   Hidden and parked devices,
   and the minutes after Massimo's own structure change (until the C line
   follows, 5 minutes at most), are left out.
2. Each finding a Warn once and a mark on the device and its room, with
   the two rooms named; cleared at Info when it agrees again.
3. Within a room: members whose week programme or temperatures differ (D162-A,
   third tier), reported the same way.
4. Tests: fake Cube greetings with each case, a room master among them.

**How it went.**
The kind `mismatch` and the field `mismatches`;
a room master is checked only in a room with a thermostat;
"unread" is no user's `log.seen` over the newest warning;
also left out of the checks: a restore,
and a room whose member's configuration write is still followed.
D194-A: the UI fixture's window contact got its C line.
D193-B: the original software's proxy room-list writes get no quiet minutes.
The third tier was changed by AP RoomMajority (see the Discussion).


- **Verification:**
  the Go gate, `make ui-test`, `GUIDELINES/shared/tools/check`.

### Block 8: An unconfirmed room command is re-sent once (D162-A, D199-A)

On AP RoomConfirm's confirmations (`internal/server/confirm.go`).

1. A room write of Massimo's own whose confirmation is `unconfirmed` (the
   `unconfirmed` event, 5 minutes after the Cube's answer):
   the same write re-sent once as a room command,
   at low priority and behind the duty hold;
   the queue resets the room's flagged members first (Block 2).
   Still not shown by every member 5 minutes after the re-send: a Warn
   naming the members and what each shows.
2. Not re-sent: a write a newer write to the room superseded;
   a LAN proxy client's write,
   only reported (as D193-B leaves a proxy client's room-list writes to it);
   a room with a command of Massimo's waiting or running.
3. One re-send a day per room, shared with Block 9's (D199-A):
   a room re-sent by either is not re-sent by the other that day,
   and Block 9 leaves a room alone while `rt.roomConfirmation(room)` is open
   or unconfirmed.
   The day's re-sends seeded from the store's log at start.
4. Tests against the fake Cube with a member that ignores the write:
   the re-send's exact lines with a flagged member's `r:`,
   no second re-send that day,
   Block 9 quiet while the confirmation is open and after Block 8's re-send,
   a superseded write not re-sent, the Warn.

- **Verification:**
  the Go gate, `make race`, the touched UI test files,
  `GUIDELINES/shared/tools/check`.

### Block 9: Disagreeing members and programme drift (D162-A)

**Done** (#313), with D188-A refined and D203-A (#318).

1. Members of a room whose mode or setpoint differ for more than
   10 minutes (the view's `Consistent`): reported; at a second check, the
   room's state as Massimo last set it, or else its wall thermostat's,
   re-sent once.
2. In auto mode, a member that does not follow a switch point of the room's
   programme within minutes: reported, its clock or programme suspect,
   with its failed radiogram where flagged; never corrected.
3. Tests with the fake Cube's members set apart.

**How it went.**
The re-send at the check 10 minutes after the report;
Massimo's last setpoint kept in memory; a `not_resent` line;
members each on their own programme agree (their C lines are Block 7's);
a drifting member is never corrected; a room with an open window is left out;
`Queue.Pending` and `Queue.Holding`; the day's limits seeded from the log.
D188-A and D203-A (#318):
the re-send takes Massimo's setpoint only while a thermostat of the room still
shows it,
then the majority and the wall thermostat's state (item 1's "or else its wall
thermostat's"); AP RoomMajority later changed the order (see the Discussion).
The merges found one interplay:
this block's drift test read Block 4's automatic reset of its flagged member,
an `r:`, as a correction; the test now looks for `s:` lines only.


- **Verification:**
  the Go gate, `GUIDELINES/shared/tools/check`.

### Block 10: The `repair` capability (D166-A)

**Done** (#312).

1. `internal/server/auth.go`:
   `repair` in `capabilities` and in the integration role's ceiling;
   a migration seeding it for `manager`.
2. `docs/store.md` section 6, `docs/api-v1.md`, the UI's capability names.
3. Tests: the seed, a role without it refused.

**How it went.**
Migration 0022 gives `repair` to `integration` too, its ceiling,
as the plan says.


- **Verification:**
  the Go gate, `GUIDELINES/shared/tools/check`.

### Block 11: Repair actions (D163-A)

**Done** (#312), with D185-A (#318); item 4's spare-Cube run is still to come,
under a gate of its own.

Each a route under `repair`, each showing its cost before it runs, each
judged afterwards by what the Cube shows (lines accepted, slots back,
no flag), in the Cube's, the room's and the device's panels:

1. Reset the communication errors of a room or of a Cube:
   one `r:01` per flagged device, free.
2. Re-send a device's configuration (temperatures, week programme) from
   its room's agreeing members: Block 7's third case.
3. Place a device in the room the metadata lists, or list it where its
   C line has it (metadata only, no radio): Block 7's first case.
   Name a thermostat of the room as its master, its wall thermostat,
   else its first radiator thermostat (D167 of AP DeviceUnPairingFix,
   metadata only): Block 7's master case.
4. Re-link a room, adding only: each member's group and links again,
   with AP DeviceUnPairingFix's link half; first on the spare Cube.
5. Tests: the exact lines of each against the fake Cube.

**How it went.**
Each repair has a preview (`GET`) and a run (`POST ?plan=<hash>`);
a run is refused when its cost would reach the duty hold or leave fewer than 5
free slots; the re-link takes the linkable members only;
the preview counts 1.25 % per radiogram (D184-A) and,
with Block 14 item 4 (D204-A), will count the queue's resets too.
A device the list lacks is listed under the name given,
else "<room> <type> <n>", the lowest free n,
the room's name cut past 32 bytes (D185-A, #318;
Block 14 item 2 replaces the cut).
The configuration's repair and the master case follow AP RoomMajority's rules
(see the Discussion).
Nothing was sent to a Cube: the spare-Cube run of item 4 is still to come.


- **Verification:**
  the Go gate, `make ui-test`, `GUIDELINES/shared/tools/check`;
  item 4 on the spare Cube, under a gate of its own.

### Block 12: "Unlink all and re-link" (D163-B, apart)

**Done** (#312); its spare-Cube run is still to come.

1. A route needing `repair` and `structure`: every link of a room removed,
   then built again with the link half;
   the UI's warning names the cost and the risk of a run that stops halfway,
   and a second confirmation follows.
2. Tried first on the spare Cube, under a gate of its own, judged by the
   room's setpoints and wheel turns reaching every member.

**How it went.**
"Unlink all" sends no 0x23.
Nothing was sent to a Cube; the docs say it is untested on hardware,
and its spare-Cube run is still to come.


- **Verification:**
  the Go gate, `make ui-test`, the spare Cube's run.

### Block 13: An automatic re-link where it is safe (D157-B)

Only once Block 11's re-link has passed on the spare Cube and on hardware.

1. A member whose 0x40 lasts an hour,
   every thermostat of its room reported within 15 minutes, no member with 0x08:
   the room re-linked once (Block 11's re-link, adding only), a Warn naming it;
   once per room and day, behind the duty hold.
2. Cleared: the slots back at their count,
   then no 0x40 at two reports in a row of each member that had it,
   and no new 0x08: the Warn marked seen.
   Not cleared within the day: Block 6's Error.
3. A setting in System settings → Maintenance,
   off by default until the hardware run; six languages.
4. Tests against the fake Cube: the conditions met and not met.

- **Verification:**
  the Go gate, `make ui-test`, `GUIDELINES/shared/tools/check`.

### Block 14: The run's follow-ups (D200-A, D201, D202-A, D204-A)

One commit each.

1. **Pairing's default name (D200-A):**
   the pairing form's name field and "Put into a room…" prefilled with "<room>
   <type> <n>" in the page's language, as the repair "list" does;
   the server applies the same default where a placement gives no name.
2. **A default name too long (D201):**
   a default name past the Cube's 32 bytes stays in the field as it is,
   with a warning on the field, and cannot be saved until the user shortens it,
   as the pairing time's limit works;
   where no user is there (the API without a name), the room's name is dropped:
   "<type> <n>".
   This replaces the cut of the room's name of D185 (#318).
3. **Each flag notified (D202-A):**
   the `device_error` notification for each flag's start,
   the communication error's and the link error's,
   within the notification's half-hour limit.
4. **The preview's resets (D204-A):**
   the engine gives the resets its prelude would send for a command (the Target,
   a room's flagged members, the flagged devices it addresses directly),
   and a repair's preview counts its resets from them.
5. Tests for each, the exact lines and names against the fake Cube; the
   texts in six languages.

- **Verification:**
  the Go gate, `make race`, the touched UI test files,
  `GUIDELINES/shared/tools/check`.

## How the run went

From NOTE RadioHealth v1.2: how the run went.
The plan was carried out on 2026-11-15 and 16,
under the owner's `EXEC RadioHealth 1-2`,
"the entire AP is due" and "Use sub agents".

- **Sub-agents** built the blocks in worktrees of their own,
  a common brief binding them (no hardware, placeholders only,
  signed commits gated on the checks' exit codes,
  only the touched UI test files locally); the session reviewed each branch,
  merged main into it, ran the checks again and opened the pull requests:
  #309 (Blocks 1, 3), #311 (2, 4), #312 (10 to 12), #313 (9), #315 (6), #317 (5,
  7), all merged, and #318 (the owner's decisions of the run: D180-B, D181,
  D182-A, D183-B, D185, D188).
- **Not built:**
  Block 8, which builds on AP RoomConfirm's Block 1 (#316 was open then;
  on main since); Block 13,
  which waits for Block 11's re-link on the spare Cube and on hardware.
  Nothing was sent to a Cube in this run;
  the spare-Cube runs of Block 11 item 4 and Block 12 are still to come,
  under a gate of their own.
- **Decision numbers:**
  D175 to D179 and D195 to D198 were taken by other plans while this run named
  its own; its numbers were renumbered to D180 and up.
- **The review** found one bug (Block 4, above); **the merges** found one
  interplay (Block 9, above).
- **Flakes seen under `-race` at a load of about 10**, each passing on a rerun:
  `TestVirtualWallThermostatEvents` once;
  one whole-package run of `internal/server` whose failing test was
  not recorded.
- **The decisions' follow-ups (#318):**
  D182-A covers the copy's 0x40 step too;
  D183-B lets an `r:`-only command pass the duty hold as well;
  D180-B notifies once, at the first flag;
  D181 ranks the radiograms by the original software's categories;
  D185 takes the lowest free n and cuts the room's name past 32 bytes;
  D188 keeps "a thermostat still shows it" for Massimo's setpoint.
- **Open decisions at its end:**
  D199 to D204, answered afterwards (D199-A, D200-A, D201 the owner's own,
  D202-A, D203-A, D204-A; their questions in the Discussion),
  the first four as Blocks 8 and 14's items.

## Proposed commit message

For Block 8:

```
feat(serve/confirm): An unconfirmed room command is re-sent once, its flagged members reset first

A room write of Massimo's that its members do not show 5 minutes after the Cube's answer is re-sent once, the room's flagged members reset first, and a Warn names the members that still do not show it; the re-send and the room checks' share one a day per room (AP RadioHealth v1.3, Block 8).

Key changes:
- internal/server: the re-send of an unconfirmed room write, its daily limit shared with drift.go
- docs/api-v1.md, the log's texts in six languages, the tests against the fake Cube

Assisted-by: claude-code:claude-opus-5-5
```

For Block 14, one commit each: `feat(ui/pairing): …` (item 1),
`fix(api/names): …` (item 2), `feat(notify/errors): …` (item 3),
`fix(api/repair): …` (item 4).

## Change History

- v1.0 (2026-11-15): first revision; D112-A, D116-A, D153-A, D154-A,
  D156-A settled; D102, D110, D111, D157 open.
- v1.1 (2026-11-15): the original as a baseline,
  a command judged by its results; T134 and T135 in the analysis;
  D162-A and D163-A (B apart) settled; D164, D165, D166 added,
  D165 with the owner's room-master check; Blocks 7–12 (checks and repair);
  Block 2 takes the room's members by their C lines.
- v1.2 (2026-11-15): folds NOTE RadioHealth v1.1: owner decisions;
  D102-B with its warning and Error, D110-A, D111-A, D164-A, D165-A,
  D166-A settled; no job queue for D102; D157-B with conditions, Block 13;
  the room master named in D167's order.
- v1.3 (2026-11-16): Blocks 1–7 and 9–12 done (#309, #311, #312, #313, #315,
  #317) and the run's decisions in #318; the decisions of NOTE RadioHealth v1.2:
  open decisions of the run, owner decisions of the run,
  decisions of blocks 5 and 7,
  and owner decisions of blocks 5 to 7 taken into the Discussion (the four stay
  beside the plan, since NOTE RadioHealth v1.2: how the run went cites them);
  D199-A to D204-A settled, D201 as the owner's own;
  Block 8 on AP RoomConfirm with D199-A; Block 14 added;
  the Analysis and the code list as built.
- v1.4 (2026-11-29): every NOTE folded in at the owner's word before the
  retirement: NOTE RadioHealth v1.2: open decisions of the run;
  NOTE RadioHealth v1.2: owner decisions of the run; NOTE RadioHealth v1.2:
  decisions of blocks 5 and 7; NOTE RadioHealth v1.2:
  owner decisions of blocks 5 to 7; NOTE RadioHealth v1.2: how the run went;
  NOTE RadioHealth v1.3: rules changed by room majority.
