# AP SetpointModes v1.6: A temperature keeps the mode

## TL;DR

Changing a temperature keeps the room's mode,
and two thermostats that differ can be made to match again.

- stepper, SET list: always manu → auto stays auto, manu stays manu
- boost: stepper returns to the mode before it
- boost before the thermostats show a new mode → the sent mode is kept
- repair of two thermostats: one direction → both
- week programme tab: **Make them match**
- warning: held 5 minutes and more → gone once the devices agree
- Eco, Comfort: Hold switch → sub-float: **Permanently**, or one **Until**
  (holiday's end in a holiday, else next switch point)
- House ECO, COMFORT: "Until auto"
- House: rooms on holiday are named before a send ends their holiday
- next switch point: a temperature change → midnight too, always
- log, auto: back to the programme's temperature at midnight
  → `program`, not `device`

Blocks 1 to 4 go into maint/0.18,
block 5 into maint/0.20 since its cut,
block 6 into main (0.21) since 0.20's freeze (D20-A),
blocks 7 and 8, fixes, into maint/0.20 and upward,
block 9 into main alone, which only has `set_by`.
One pull request each, none merged by the run.
Real devices: tries of 2026-12-28 and 29 (D21, D26, D27).

### Blocks

1. Stepper and SET list keep the mode, the server confirms the temperature too
2. The mode before a boost is remembered and used by the stepper
3. Two-way repair, Make them match, the badge that opens it
4. A warning goes once the devices agree
5. Eco and Comfort sub-floats, one Until entry, no Hold
6. House ECO and COMFORT until the next switch point
7. A mode sent and not yet shown is the mode before a boost
8. Midnight counts as a switch point
9. A change at midnight reads as the week programme's

## Discussion

Decisions taken in the EVALs and gates of 2026-12-24 and 2026-12-25:

| Id | Taken |
|----|-------|
| D1-B | The stepper in a holiday sends manual, which ends the holiday. |
| D2-C | The server keeps the mode before a boost; the stepper returns to it. |
| D3 | The Hold switch goes; the stepper keeps auto whatever it says. |
| D4-A | House ECO and COMFORT get "until auto", with the time shown. |
| D5-A | Thermostats in different modes all take the room thermostat's. |
| D6-B | The two-way repair, and a notice with **Make them match**. |
| D7-A | The programme fix goes into maint/0.18. |
| D8-A | A warning goes as soon as the devices agree. |
| D9-A | "Own week programme" in the problem list opens the notice. |
| D10 | "Until auto" goes into main after 0.19's freeze: 0.20. |
| D11-A | A holiday kept by Eco or Comfort is said in a toast. |
| D12-E | Eco, Comfort each open a sub-float (its entries: Block 5). |
| D13-C | Only its "Until {date}" keeps the holiday; the tile's AUTO, MANU end it. |
| D14-A | House: one time where the rooms share it, else a range. |
| D15-A | The new menu goes into 0.20. |
| D17-D | Both "Until" entries read "Until {time or date} (then Auto)", told apart by a clock or a suitcase icon; no "Holiday" or "Manu" word. |
| D18-D | "don't produce the second entry": the sub-float never offers two "Until" entries. |
| D18-E | In a holiday only the holiday's "Until" (suitcase), else only the next switch point's (clock); "Permanently" stays in both. |

D18-E replaces the sub-float of D12-E and D13 with both "Until" entries,
and D17-D's rule for both ending at the same moment.

The owner's 24-hour rule:
an end within the next 24 hours by the Cube's clock shows the time alone,
else the date;
in the new menu, its toast and the House tile's entry (Block 6).

D19, asked on 2026-12-25 at the review of Block 6:
what does the House tile do with a room on holiday,
whose holiday every `auto` or `manual` send ends?

| Id | Option |
|----|--------|
| D19-A | Keep the room's holiday. |
| **D19-B** | **Taken**: "end it, warn: send as now, and name those rooms in the panel before you send". |
| D19-C | Leave rooms on holiday out of the send. |

The owner extended it the same day:
"show the warning for AUTO, MANU and Permanently too".
So the line stands wherever the panel sends `auto` or `manual`,
and not where it sends a holiday (**Until** a date, **Holiday**).

D20, asked on 2026-12-26, with 0.20 frozen and v0.20.0-alpha.2 out:
which line does Block 6 go into?

| Id | Option |
|----|--------|
| **D20-A** | **Taken**: Block 6 goes into `main` (0.21). |
| D20-B | Block 6 goes into `maint/0.20`. |

It replaces D10's 0.20 for the House tile; Block 5 stays in 0.20.
0.20 therefore lacks Block 6:
its House tile has no **Until {time} (then Auto)** for Eco and Comfort,
and names no holiday that a send ends.

The manu end of a boost that began in a holiday follows from D1-B.

Taken during the run and after it:

| Id | Taken |
|----|-------|
| D16-C | "send auto unless all where in manu": in a boost, Block 2. |
| D21 | The owner had the check run on real devices on 2026-12-28. |
| D22-C | The LAN proxy's writes outside the lock: dropped from this plan; the owner wants the proxy's handling decided as an open item (roadmap item 33). |
| D23-A | The owner first dropped the three small limits, then, after the boost one was explained, took building that one (Block 7). |
| D24-A | The load flake of `TestConfigRunAndTheServersStop` went to the session "Fix flaky tests". |
| D25-B | A countdown of a boost, in the room's head too: roadmap item 34, not this plan. |
| D26 | Answered by the owner's own try on real devices: setting a temperature ends a boost straight away. |
| D27-A | Taken on 2026-12-29: "count midnight as a switch, into maint/0.20; nothing else changes" (Block 8). |
| D28-A | Taken on 2026-12-30: in auto, a setpoint change to the programme's own temperature at midnight reads `program` (Block 9). |

D28-A: within 5 minutes of midnight,
by the Cube's clock and the device's offset, as the other switch points,
a midnight once from midnight on, by the device's clock:
one still ahead is not marked used,
so before 00:00 a hand's turns to that temperature each read `program`,
as before any switch point.
The same change at another time of day, a change to another temperature,
manual mode, a change the window rule takes
and the end of a boost or a holiday read as before.
It widens the `program` rule of AP SetpointHistory,
which counts a switch point only where the programme's temperature changes.

Two side effects of it, kept:

- In a room whose devices hold different week programmes,
  a change that read `linked` can read `program`, with no partner,
  around midnight, where the device's own programme holds the new temperature:
  where the other device's programme switches at 00:00,
  and where it switched at 23:55 and this one follows at 23:57.
- A window case the window rule does not take reads `program`, not `device`:
  the return of an RT to the programme's temperature
  from an open window it found by itself,
  and a hand's turn to that temperature while a contact is open.

D23-A's other limit that still holds stays dropped:
a thermostat that never takes a repair leaves both directions open
once the follow-up has given up, the preview's warning the only guard.
Its third, a week programme that never changes its temperature
and so gave the "Until" entries no time, ends with D27-A.
The owner's words for D23-A on the boost limit:
"can we not store what was last selected
(mode pending or when a change comes from the server)?"

What the tries of 2026-12-28 showed is in `docs/cube-protocol.md`:
`auto` with a temperature keeps auto,
and a setpoint write ends a boost at once.
The tries of 2026-12-28 and 29 showed there too
that a temporary temperature ended at midnight,
although the week programme held 17 °C on both sides of it.
Two adjacent periods of one temperature within a day were not observed,
so within a day a switch point is still one
where the temperature changes.

## Analysis

**Setpoint.** `flushSetpoint` (`internal/server/ui/rooms.js`)
always sends `{"mode": "manual"}`,
from the stepper and from SET's list (`chooseSetpoint`).
So since "web UI: room tiles with stepper, House tile, device list, expert mode".
The command builder is right: `auto` with a temperature
holds it to the next switch point (`docs/api-v1.md`).
But an `auto` write is confirmed by the mode alone
(`setpointWant`, `internal/server/confirm.go`),
so it would count as confirmed at once in a room already in auto.

**Boost.** The snapshot already keeps the setpoint from before a boost
(`StateTimes.boostFrom`, `internal/cubelan/times.go`), not the mode.

**Mode before a boost.** Block 2 takes it from the device's last report.
A device's mode lags:
change the mode and press boost before the thermostats report the new one,
and the old mode is kept,
so a temperature then set in the boost goes in the mode just left.
The server tracks what it sent (`confirmWrite`, `confirm.go`),
but the boost write replaces the older write's open mode
before a device may have shown either.

**Repair.** `ResendCommands` takes the room's configuration
over every thermostat, the repaired one included (`RoomAgreement`),
since "fix(copy): A thermostat put into a room takes the room's state and
configuration".
With two thermostats the tie goes to one of them,
and its repair has nothing to send.
The week programme tab sends changed days alone.

**Warning.** A configuration repair runs as a structure change,
so `leftOut` (`internal/server/congruence.go`) holds the device's warnings,
against raising and clearing, for `mismatchSettle` (5 minutes)
after its lines are answered;
a config repair moves no device, so the hold cannot end early.
The room is also followed (`followedRooms`) until the follow-up ends,
about six minutes, and a followed room's members are not judged:
were the hold lifted alone,
its member warnings would clear although nothing agrees,
since they are in neither the findings nor the kept keys.
That path exists today for any followed room without a hold.
Read from the code; on a fake Cube the programmes agreed within 30 seconds
and the warning went after about six minutes.

**Next switch.** Nothing computes it.
`roomorder.ProgramDay` and `ProgramTemp` read the programme,
`snap.CubeClock` gives the Cube's time,
and `programOfRoom` the room's programme.
Block 5 built `roomorder.NextSwitch`, which counts midnight
only where the temperature changes there,
so "Until {time}" named 06:00 for an end that came at 00:00.

**Source of a change.** `set_by` is `program`
where `switchNear` (`internal/server/setby.go`) finds a switch point,
and `devclock.Switches` lists one only where the temperature changes,
so a temporary temperature that ends at midnight,
between two equal temperatures, read `device`.
`switched`, which calls it, has three callers:
the `program` rule itself, and in the linked rule
the device's own switch (a turn back by hand is no follow)
and `programBrings` (a partner whose row is still to come).
All three are to count the midnight, as they do every switch point.
`devclock.Switches` also serves the estimate of the devices' clocks
(`Match`, `HasSwitch`), which is to stay as it is.

**Release lines.** A staged fragment must sit on the branch's line
(`GUIDELINES/shared/COMMIT.md` §5.6).
0.20 has been cut to `maint/0.20`, which holds Blocks 1 to 3,
and completions for it target that branch (`AGENTS.md`,
"Branches and pull requests").
So block 5 goes into `maint/0.20`
and writes its fragment under `CHANGELOG.d/0.20/`.
Block 6 goes into `main` instead (D20-A),
its fragment under `CHANGELOG.d/0.21/`.
Blocks 7 and 8 are fixes:
0.20 is the lowest line that still releases and has the fault,
so they go into `maint/0.20` and are merged upward.
On `main`, `runtime.ended` (`setby.go`) takes a boost that ends
in another mode than `ModeBeforeBoost` as set by hand;
a device that never took the sent mode would read so at the upward merge,
which checks it.

## Implementation Plan

For every block:

- A worktree of its own; commits signed,
  naming `AP SetpointModes` with the revision current when the block ran
  and `Block <n>`,
  `Assisted-by:` last, no `Co-Authored-By`.
- Pull request titled `merge(SetpointModes/Block-<n>): <headline>`,
  its body in commit form, its lines checked; never merged by the run.
- Texts in all six languages of `internal/server/ui/i18n/`.
- Tests by the kit (`docs/testing.md`, "Which helper do I need?"
  and "The kit by pattern"; `docs/ui-testing.md`, section 1).
- Before the push: `make ui`, `make ui-check`, `gofmt -l .`,
  `go vet` for linux, windows and darwin,
  the focused tests below at `nice -n 10` with `MASSIMO_ENV_FILE=/dev/null`,
  `go test -count=1 ./tools/helpers/... ./tools/ui-test/idioms`,
  and `GUIDELINES/shared/tools/check`.
  The whole suites are CI's.
- The touched UI test files run in all four cases, on ports of their own.
- Nothing is sent to a real Cube.

The plan is committed alone, first, on Block 1's branch.
Blocks 1, 3 and 4 are all cut from that commit,
since `commit-msg.py` refuses a message naming a plan
the branch's index does not hold;
the same plan commit therefore appears in those pull requests,
and Blocks 2, 5 and 6 have it through the branch they stand on.

### Block 1: Stepper and SET list keep the mode

Branch `claude/setpointmodes-b1-stepper-keeps-mode`, base `maint/0.18`.

1. `rooms.js`: one function builds the stepper's body.
   The mode comes first from the tile's own latest write the Cube took
   (`ui.awaiting.mode`, set by `awaitMembers`), and only then from the room
   thermostat's state (D5-A), since a device's mode lags its setpoint
   (`docs/cube-protocol.md`, 0x40).
   auto → `{"mode": "auto", "temp"}`; anything else, a holiday included,
   → manual (D1-B; a boost until Block 2).
   A boost the Cube took ends an earlier wanted mode,
   though it starts no wait of its own.
   The Hold switch is ignored (D3).
   `flushSetpoint` sends it.
   Limit: another tab does not see the wanted mode,
   nor does this one once the wait has ended (`AWAIT_MS`).
2. `chooseSetpoint` sends nothing where every thermostat already shows
   that body's mode and temperature with no write open.
3. The result line and `dropPendingSetpoints` name what is sent:
   in auto, `label.presetAuto` with the temperature.
   The comment at the MANU button (`Tile.tsx`) is corrected.
4. `confirm.go`: `auto` with a temperature wants mode and setpoint.
   At the deadline and at each report before it, a member also meets the
   setpoint where its `ProgramTemp` differs between the write and now
   and its setpoint equals `ProgramTemp` now, without `Grace`.
   No exception where the Cube's clock is unknown.
   A late confirmation (`confirmed_late`) needs a real mode and setpoint
   match, without the exception.
   `auto` without a temperature and `boost` stay mode alone.
   Limit: a member that took the programme's new temperature at a switch
   point cannot be told from one that took the write and then switched.
5. `resend.go`: `changedSince` does not read a switch point as someone's
   change (it and `resendState` may keep `switchedSince`).
   A re-send on the programme (`resendState`, `auto` without a temperature)
   is confirmed only where each member shows its own programme's temperature
   now, never at once by the mode alone.
6. `proxyConfirm` calls `setpointWant` already,
   so a proxy client's `auto` with a temperature follows 4;
   only its test is new.
   `roomIntent.shownBy` (`drift.go`) already allows the switch point.
7. The seam for the tests: `confirm.go` and `resendState` read `time.Now()`,
   which the drift clock (`roomNow`) does not reach.
   Pass the Cube's time now, and the write's, into `missingOf`;
   a test sets `w.at` back under `rt.confirms.mu`
   and writes a programme with a switch point between the two.

Docs: `docs/ui.md` "Rooms" (stepper, SET);
`docs/api-v1.md` "Writes confirmed by the devices".
Fragment: `CHANGELOG.d/0.18/Fixed/claude-setpointmodes-b1-stepper-keeps-mode.md`.

Tests: `internal/server/confirm_test.go`:
`TestSetpointWant`, its `auto` 19 case changed;
a write pending, then confirmed by the setpoint;
an `auto` 19 lost at 05:58 with 17 → 21 at 06:00, the member still on 17,
and a lost write across midnight with an unchanged temperature:
both pending, then unconfirmed;
no `confirmed_late` by the programme alone;
no `resend_confirmed` for a programme re-send while the fake holds its apply.
As run, the lost write across midnight still logs its warning,
but the thermostat's confirmation then goes,
as it shows its week programme past a switch point.
A proxy case (new).
`tools/ui-test/test_room_marks.py` (the stepper's and SET's bodies in auto,
manu, holiday, mixed; nothing sent for the value held;
MANU answered with the state still auto, then a step → manual;
AUTO answered with the state still manu, then a step → auto),
`test_room_more.py`, `test_send.py` (its "the stepper sends manual"),
`test_confirm.py`.

**Verification:** on the fake Cube, holding its apply (`fc.HoldApply`),
an `auto` write with a new temperature is `pending`,
then confirmed; in the page the mode stays AUTO.

### Block 2: The mode before a boost

Branch `claude/setpointmodes-b2-mode-before-boost`, base Block 1's branch
(stacked).

1. `cubelan/times.go`: beside `boostFrom`, keep the mode the device had
   when its boost began, taken from `before["mode"]` and never from
   `old.Mode` (an invalid entry reads as auto there).
   Unknown where no earlier valid state was seen,
   and for a boost first seen in a greeting.
   `Snapshot.Times` builds its copy field by field: copy it there too.
2. `view.Device` gets `mode_before_boost` (read-only, omitted outside a boost
   and where unknown); no virtual wall thermostat has it.
   OpenAPI description and `make api-types`.
3. The stepper's body in a boost (D16-C): `auto` where any boosting
   thermostat of the room was in auto before it, else `manual`
   (all in manual or on holiday, or none's boost seen to begin).
   It is not the room thermostat's mode alone.
   The write ends the boost, as today.
4. The field is held in memory only; a server started during a boost
   does not know it.
   Limit: MANU and then a boost before the device reported manu
   can be remembered as auto (Block 7 closes it for a mode the server sent).

Docs: `docs/api-v1.md` (the device's fields), `docs/ui.md` "Rooms".
Fragment: `CHANGELOG.d/0.18/Fixed/claude-setpointmodes-b2-mode-before-boost.md`.

Tests: `internal/cubelan/times_test.go`
(auto, manu, holiday; a boost seen first, and first seen in a greeting;
boost → invalid entry → boost: unknown; a second boost keeps the first),
the device view's test, `test_room_marks.py` (stepper in a boost).

**Verification:** on the fake Cube, a boost from auto then the stepper
leaves the room in auto; from manu, in manu.

### Block 3: Two-way repair and Make them match

Branch `claude/setpointmodes-b3-two-way-repair`, base `maint/0.18`.

1. `cubeio.ResendCommands`: where the room has exactly one other thermostat
   with a valid state, and it differs, take that one's configuration
   (`RoomConfig` with the repaired device left out).
   With two or more others, as today.
   The report of members that differ stays as it is.
   The comments of `RoomAgreement` and `buildResend` are rewritten.
2. In that case of one other thermostat, refuse the repair, preview and run,
   while a member of the room is followed or has a programme pending
   (`followedRooms`, `programs.set`), with an error code of its own
   (`repair_config_pending`): C lines lag one to four minutes,
   so both directions could be run and the two would swap.
   As built, it is refused also while a configuration write to the room
   is on its way and the two differ;
   programme writes and settings copies take the lock of the configuration
   writes, so a second programme write on the old tag answers 412.
   Text in six languages; `docs/api-v1.md`'s error table.
3. The preview names the device it copies from: details key `source`
   (`from` is taken, a room's id), added to the list in `docs/api-v1.md`.
   The preview shows no details today, so this line of `shared/repair.tsx`
   is new.
   The preview also names the thermostats
   that have not confirmed their last change.
   `repair.configHelp` and `err.repair_config_same` are reworded,
   in six languages.
4. `Config.tsx`, week programme tab: where the loaded programme says
   `program_consistent: false`, a notice with **Make them match**.
   It reads each thermostat's programme, and writes to the room the days
   on which one differs from the programme shown, with the tag (`If-Match`).
   After a success it loads the programme again (`reloadProgram`).
   The button is off while the editor has unsaved edits
   (Send them or reset them first) and while a write runs.
   Temperatures are not part of it.
5. `facts.ts`: the programme finding of a room's problem list gets an
   action that opens the week programme tab (`openForm`),
   for a user who may configure.
   The temperatures finding stays plain.

Docs: `docs/ui.md` (problem list, week programme tab, "Repairs");
`docs/api-v1.md` (the repair's table row).
Fragment: `CHANGELOG.d/0.18/Fixed/claude-setpointmodes-b3-two-way-repair.md`.

Tests: `internal/cubeio` (two-way, three unchanged, a dead other),
`internal/server/repair_api_test.go`:
B's preview straight after A's run is refused,
and A's while a room write is pending;
`errcodes_rooms_test.go` (the new code;
`repair_config_same` only where they agree),
`tools/ui-test/test_repair.py`, `test_problem_list.py`,
`test_rooms.py` (the notice and the badge).

**Verification:** on the fake Cube with two thermostats that differ,
the repair works from either; **Make them match** leaves
equal programmes in the C lines after the follow-up,
not only `program_consistent: true`, which counts pending writes.

### Block 4: A warning goes once the devices agree

Branch `claude/setpointmodes-b4-warning-clears`, base `maint/0.18`.

1. `findMismatches`: a followed room's members are compared too,
   and it returns, per room and kind, "judged and agreeing" explicitly:
   the whole room was judged and no member differs in that kind.
   Absence from the findings and the kept keys is not agreement
   (fewer than two members gives neither).
2. In a followed room, or one a structure change holds (`leftOut`),
   a programme or temperatures finding clears only on "judged and agreeing";
   no new member finding is raised for it.
   So one member that agrees does not clear while another still differs.
   While a structure change's lines are being sent (not yet `ended`)
   nothing of its is raised or cleared, as today.
   Room master and C line findings stay held as today.
3. The check also runs when a structure change's lines are answered,
   and after each follow-up re-read,
   once `followUpStep` has taken the device out of `f.devices`.
   It now runs from more than the event pump:
   one mutex around the whole check, its events' emits included.
   As built, it also runs when a pending programme or a hold runs out
   and after a settings copy,
   and a room is held while a device put into it is given its settings.

Docs: `docs/api-v1.md` and `docs/ui.md`, where the findings are described.
Fragment: `CHANGELOG.d/0.18/Fixed/claude-setpointmodes-b4-warning-clears.md`.

Tests: `internal/server/congruence_test.go`
(`TestMismatchMembers`, `TestMismatchLeftOut` extended:
a followed room that still differs keeps its warning;
a half-written one does too;
agreement clears within the hold; nothing new within it;
three members A=x B=y C=y, a write of x reaching B first clears nothing),
a repair case in `repair_api_test.go`.
Waits by the check's count (`cong.checks`, `waitChecks` on maint/0.18),
which the extra checks raise.
The upward merge is expected to conflict at `c.checks++`,
where main counts differently.

**Verification:** on the fake Cube, after a repair the warning is gone
long before the follow-up ends,
and a follow-up of a room that still differs keeps it.

### Block 5: Eco and Comfort sub-floats

Branch `claude/setpointmodes-b5-preset-subfloats`,
base `maint/0.20`. **Draft** (D10).

1. `roomorder.NextSwitch`: the next time a programme's temperature changes
   after a time of the Cube's clock, looking a week ahead.
2. `GET …/rooms/{id}/program` gets two read-only fields of the Cube's clock:
   `next_switch`, `"YYYY-MM-DD HH:MM"`, omitted where the Cube's time is
   unknown or the programme never changes;
   and `cube_now`, `"YYYY-MM-DD HH:MM:SS"`, that clock at the answer,
   so that the page needs neither its own clock nor its time zone.
3. More keeps two entries, Eco and Comfort, each with its temperature.
   Pressing one opens a sub-float (`shared/float.tsx`)
   with **Permanently (Manu)** (`manual`)
   and one **Until {time or date} (then Auto)** (D18-E):
   - in a holiday, with the suitcase: `vacation` with the holiday's end,
     then a toast that holiday mode is still on until then;
   - else, with the clock: `auto` with the temperature.
   A holiday whose end the page does not know counts as none.
4. An end within the next 24 hours is written as its time alone,
   else with its date; where the Cube's clock is unknown, with its date.
   A switch point unknown: "Until the next switch point (then Auto)".
5. That clock runs up to a minute behind the Cube's own,
   so from a minute before an end it has come:
   the holiday counts as over and the next switch point's entry shows,
   and a switch point is not named until a read gives the following one.
   A press that finds the holiday's end has come sends nothing.
6. A press of the switch point's entry reads the programme again
   and sends nothing where the entry would name another time or has gone.
   For half a second after the box's entry is another or comes to mean
   another time, a press in the box does nothing;
   an entry that goes leaves the focus on Eco or Comfort.
   A press whose read is out is dropped when the box closes
   or the tile goes.
7. The Hold switch goes: its part, `ui.hold`, its branch in `presetBody`,
   `room.hold`, its tests.
8. What More needs for it: Eco and Comfort are `keepOpen`;
   `MenuItem` takes `buttonRef` and `box`, so that `popup.ts` keeps the outer
   box open and `Float` has its button's ref;
   the list of More does not scroll, so that the box reaches past it.
9. Keys and touch: arrows in the sub-float, Escape back to its entry.
10. The programme is read when More opens, every minute while it stays open,
    a minute before the switch point and the holiday's end,
    and a second after the switch point;
    where the read fails, the text without a time.

Docs: `docs/ui.md` "Rooms" (More); `docs/api-v1.md` (the programme).
Fragment: `CHANGELOG.d/0.20/Changed/claude-setpointmodes-b5-preset-subfloats.md`.

Tests: `internal/roomorder/state_test.go`
(midnight, equal neighbours, a constant week),
a server test of the programme's answer,
`tools/ui-test/test_room_more.py`, `test_room_marks.py`.

**Verification:** in the page each entry sends its body;
the box has one Until entry, in a holiday the holiday's,
which raises the toast.

A device also leaves a temporary temperature at midnight
where the temperature does not change there:
Block 8 replaces step 1's "temperature changes"
and step 2's "or the programme never changes".

### Block 6: House until auto

Branch `claude/setpointmodes-b6-house-until-auto`,
base `main` (D20-A);
it stands on Block 5, which reaches `main` with `maint/0.20`.

1. `House.tsx`: ECO and COMFORT get a third duration beside
   "Permanently" and "Until"; MANU and Holiday keep theirs.
   The default stays "Permanently".
   `durationOf` falls back to permanent where the mode lacks the chosen
   duration; the type in `store.ts` is widened.
2. Its label is "Until {time} (then Auto)": the ticked rooms'
   `next_switch`, one time where they share it, else "{first}–{last}";
   none known: "Until the next switch point (then Auto)".
   It follows the ticks.
   It is read when the panel opens, and again once a time passed;
   a read that fails leaves the text without a time.
3. It sends `auto` with each room's eco or comfort temperature;
   each result line names that room's time, as read at the send.
4. A switch point is not named from a minute before it, as in Block 5;
   where one of a ticked room has come, or its programme cannot be read,
   the label names no time.
5. D19-B: wherever the panel sends `auto` or `manual`,
   a line names every ticked room on holiday, with the holiday's end,
   one thermostat on holiday enough.
   A holiday over by the one-minute rule is not named,
   one with no known end is.
   The line is told to screen readers.
   Where a room's programme, which carries the Cube's clock, cannot be read,
   the room is named all the same
   and the line says that it could not be checked.
6. With such a choice **Send** reads the rooms and programmes again,
   and judges the rooms drawn as the answers are in.
   Where other rooms would be on holiday, the rooms ticked would be others,
   or the chosen label would read otherwise,
   the panel follows, nothing is sent and the result line says so.
   A press is dropped where the user changes the panel, mode, duration,
   ticks or the temperature, where the mode takes it,
   while the reads are out, and by a sign-out;
   it does nothing for half a second after the label or the line's rooms
   change by themselves.
7. Every room's programme is read while ECO or COMFORT is chosen,
   else those of the rooms on holiday, for `auto` and `manual` alone.
8. All of it goes by the Cube whose rooms are drawn
   (AP HomePage v1.1, Block 1):
   programmes and Send's re-read by each room's `roomPath`,
   what is kept of a room by `roomKey`,
   each Cube by its own clock.
   A Send pressed while another Cube is chosen
   and these rooms are still drawn reads and writes the drawn one.
   A Cube chosen while its reads are out does not drop the press:
   it goes on to the Cube of the tile it was made on,
   with the rooms, mode, duration and temperature of the press.
   Where the panel has gone with the other Cube's rooms,
   that Cube is read once more.
   Where its reads differ or fail, nothing is sent,
   and the message line says so with the Cube's name.
9. A send whose panel is closed as it ends
   says its result on the message line.

Docs: `docs/ui.md` (the House tile).
Fragment: `CHANGELOG.d/0.21/Added/claude-setpointmodes-b6-house-until-auto.md`.

Tests: `tools/ui-test/test_send.py` (the panel's bodies; a mode changed
from ECO with "until auto" to MANU sends permanently;
the line for each choice, the send's re-read, a read that fails),
`test_room_cube.py` (two Cubes with the same room numbers),
`test_room_marks.py` and `test_room_updates.py` where they test the tile.

**Verification:** with two rooms of different programmes the panel shows
a range, sends `auto` to both and names each time;
with a room on holiday it names that room before an `auto` or `manual` send.

### Block 7: The sent mode is the mode before a boost

Branch `claude/setpointmodes-b7-boost-sent-mode`, base `maint/0.20`,
merged upward into `main` (D23-A).

1. Where a boost begins and the server sent the device a mode
   (auto, manual or vacation) that the Cube accepted,
   that the device has not shown yet,
   and whose confirmation window is not over,
   the mode before the boost is the sent one.
2. The snapshot keeps it (`Snapshot.NoteSentMode`,
   `internal/cubelan/times.go`), told where a write starts to be confirmed
   (`beginConfirm`, `confirm.go`): the API's, the web page's
   and the LAN proxy's clients', a re-send's too,
   each thermostat of a room write.
   It does not depend on the open write,
   which a boost write replaces.
3. A report whose mode changes to one the device neither reported
   nor was sent before is a change made elsewhere and ends it;
   one that changes to the sent mode ends it too, the mode shown.
   A write the Cube refused or discarded never gets there.
4. A boost sent to a device that still reports an earlier one
   takes the noted mode at once, since no entry will show it begin.
5. The rules of Block 2 stay: a boost first seen in a greeting or after
   a held connection resumed, and the 60 minutes rule. In memory only.
   The room checks' commands, a restore's and a pairing's
   have no confirmation window and are not noted.

Docs: `docs/api-v1.md` (`mode_before_boost`) and its OpenAPI description,
`docs/ui.md` "Rooms".
Fragment: `CHANGELOG.d/0.20/Fixed/claude-setpointmodes-b7-boost-sent-mode.md`.

Tests: `internal/cubelan/times_test.go` (`TestModeBeforeBoostSent`),
`internal/server/confirm_test.go`
(a boost through the server and at the devices, a proxy client's write,
a write past its deadline).

**Verification:** on the fake Cube, holding its apply,
a room sent manual and then boosted says `manual` before the boost.

`docs/cube-protocol.md` gets what the tries of 2026-12-28 showed (D21, D26).

### Block 8: Midnight counts as a switch point

Branch `claude/setpointmodes-b8-midnight-switch`, base `maint/0.20`,
merged upward into `main` (D27-A).

1. `roomorder.NextSwitch`: the first switch point left in the day
   at which the temperature changes, else the midnight that ends the day,
   by the calendar, whether the temperature changes there or not.
   None only where the temperature at the time asked is unknown,
   so `next_switch` is omitted only where the Cube's time
   or that temperature is unknown,
   a week of one temperature naming the next midnight.
2. Nothing else changes: the server's confirmations, re-sends and room checks,
   and the page's parts, stay as they are.
3. The descriptions that said otherwise are corrected:
   `docs/api-v1.md`, the OpenAPI description and the generated types,
   `docs/ui.md` "Rooms", and the Go and TSX comments.

Fragment: none.
No release has the "Until {time}" entry or `next_switch`,
and `CHANGELOG.d/0.20/Changed/claude-setpointmodes-b5-preset-subfloats.md`
("until the next switch point") stays true.

Tests: `internal/roomorder/state_test.go`
(midnight at an unchanged temperature, a week of one temperature,
the programme of the tries asked at 22:12),
`internal/server/config_api_test.go` (the programme's answer).

**Verification:** on the fake Cube,
a week of one temperature answers the next midnight as `next_switch`.

At the upward merge, `main` also has Block 6's House tile,
whose documents and comments say that a programme that never changes
has no switch point: they are corrected there.

### Block 9: A change at midnight reads as the week programme's

Branch `claude/setpointmodes-midnight-setby`, base `main` (D28-A).

1. `switchNear` takes a midnight as a switch point too
   where the programme holds the new temperature at it,
   whether the temperature changes there or not,
   within `switchWithin` by the Cube's clock and the device's offset,
   a midnight once from midnight on, by the device's clock.
2. Only where the device is in auto:
   not during a boost that began in auto,
   since the end of a temporary temperature at midnight was seen in auto alone.
3. The linked rule counts it too, both its calls:
   a partner that follows a change at midnight reads `linked`,
   and a hand's turn back to what midnight brought does not.
   A setpoint that another device's programme takes back
   within 5 minutes of it reads `linked`, as after any switch point.
4. `devclock.Switches` and `roomorder.NextSwitch` stay as they are.
5. The comment on `roomProgram.next` (`etag.go`)
   says what `NextSwitch` gives since Block 8.

Docs: `docs/api-v1.md` (the `program` row of `set_by`).
Fragment: none. `set_by` is in no release,
and the fragments of AP SetpointHistory on it stay true.

Tests: `internal/server/setby_unasked_test.go`
(`TestSetByMidnight`, `TestSetByMidnightsTime`,
`TestSetByMidnightWithAWindowOpen`, `TestSetByAPartnerAtMidnight`,
the midnight cases of `TestSetBySwitchNear`).

**Verification:** on the fake Cube at 00:01,
a device in auto that goes from 6 °C back to the 17 °C its programme holds
on both sides of midnight reads `program`.

## Proposed commit message

    fix(server): A setpoint change back at midnight reads as the week programme's

    A temporary temperature ends at midnight also where the week programme holds one temperature on both sides of it, and the log said of the change back that it was made at the device (`set_by` `device`). In auto it now reads `program` (AP SetpointModes v1.6, Block 9, D28-A).

    Key changes:
    - A midnight within 5 minutes, by the Cube's clock and the device's offset, counts as a switch point to the temperature the week programme holds there, in auto, a midnight once from midnight on, by the device's clock.
    - The linked rule counts it too: a partner that follows a change at midnight reads `linked`, and a hand's turn back to what midnight brought does not.
    - `devclock.Switches` and `roomorder.NextSwitch` are unchanged, and so is the estimate of the devices' clocks.
    - docs/api-v1.md says it in the `program` row and under the `set_by` table, and the comment on a room programme's `next` says what `NextSwitch` gives.
    - AP SetpointModes v1.6 records D28-A and adds Block 9, which widens the `program` rule of AP SetpointHistory.
    - No CHANGELOG fragment: `set_by` is in no release yet, and the fragments on it stay true.

    Midnight does not count during a boost that began in auto, since the end of a temporary temperature there was seen in auto alone. Since the change at midnight is now the programme's, a setpoint that another device's programme takes back within 5 minutes of it reads `linked`, as after any switch point. A midnight still ahead is not used up, so before 00:00 a hand's turns to that temperature each read `program`, as before any switch point.

    Two side effects are kept. In a room whose devices hold different week programmes, a change that read `linked` can read `program` with no partner around midnight, where the device's own programme holds the new temperature: where the other device's programme switches at 00:00, and where it switched at 23:55 and this one follows at 23:57. And a window case the window rule does not take reads `program` instead of `device`: the return of an RT from an open window it found by itself, and a hand's turn to the programme's temperature while a contact is open.

    File-revision-v1: GUIDELINES/wip/2026-12-24_23-09_AP_SetpointModes_temperature_change_keeps_the_mode.md::v1.6::2026-12-30::TL;DR, Discussion, Analysis, Implementation Plan, Block 9, Change History::D28-A taken, a change at midnight reads program
    Assisted-by: claude-code:claude-sonnet-5-6

## Change History

- **v1.0** (2026-12-24): first revision, after the EVALs and gates of the day.
- **v1.1** (2026-12-25): D17-D, D18-D, D18-E and the owner's 24-hour rule;
  Block 5 as built, with `cube_now`, the one-minute rule and the press guard;
  blocks 5 and 6 into `maint/0.20` since its cut.
- **v1.2** (2026-12-25): D19-B and the owner's extension
  to AUTO, MANU and Permanently;
  Block 6 as built, with the send's re-read.
- **v1.3** (2026-12-26): D20-A, Block 6 into `main` (0.21).
- **v1.4** (2026-12-28): D21, D22-C, D23-A, D24-A, D25-B and D26;
  Block 7, the sent mode kept for a boost;
  folds in NOTE SetpointModes v1.3: run as built.
- **v1.5** (2026-12-29): D27-A;
  Block 8, midnight counts as a switch point.
- **v1.6** (2026-12-30): D28-A;
  Block 9, a change at midnight reads as the week programme's.
