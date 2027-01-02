# NOTE HeatSource v1.3: decisions after the revision

The owner's decisions from 2026-12-25 on, taken after v1.3 of
[AP HeatSource](2026-12-03_12-10_AP_HeatSource_external_heating_unit.md) was written.

- **D6-C, confirmed.**
  Units of a removed integration stay in the table,
  and no list or read shows them.
  It replaces D6-A's reason, which was wrong:
  rule 2 of `unitVisible` hides a unit only from its source.
  What the plan calls proposed is taken.
- **D15-A.**
  A restore of a backup from before the box's key never takes `units`:
  the box's own units stay, the integration sends its units again,
  and they get new ids.
  Rejected: B, leave it refused and document it.
- **D16-A (Block 8).**
  The heat-demand answer counts a room judged by old values and marks it `stale`,
  with `stale_count`.
  Rejected: B, count it unmarked; C, leave it out.
- **D17-A (Block 2).**
  The capability migration also copies the switch-offs and the second-factor
  marks from `read` to `units.read` and from `setpoint` to `units.control`.
  Rejected: B, the switch-offs only; C, neither.
- **AP UnitExport**, the Home Assistant side,
  is written by a fresh session in `massimo-homeassistant`,
  offered once Blocks 3 to 5 are merged into the feature branch.
- **Migration blocks** (the release session, 2026-12-25):
  0.21 takes 03xx, Apartments 04xx, this plan's release 05xx.
  On the branch the plan numbers on, and is renumbered at the merge.
  Since the merge of Apartments, which holds 0400 to 0405
  (main holds 0300 to 0304),
  this plan's migrations are `0500_units`, `0501_units_capabilities`
  and `0502_unit_labels`.
  The plan's text still names the numbers of its writing.
  A development store at the old numbers is made anew.
  The same holds for a store made on this line before main's
  `0304_config_run_steps` arrived, though it opens without an error or a warning:
  it is at 502, and the store skips every number below the one the file is at,
  so it never gets 0304.
  It then fails at the first use of a Cube's restore run
  and never prunes Cube backups.
- **D18-A (Block 3).**
  Turning `units_to_integrations` on asks for the password and needs `units.read`,
  because it gives access, as adding to `max_caps` does.
  Turning it off asks nothing.
  Rejected: B, leave it without a question.
- **D19-A (Block 3).**
  A body over 64 KiB on the unit routes answers `413` with a code,
  which is what the API does elsewhere.
  Rejected: B, `400` as the plan says.
- **D20-A (Block 3).**
  An integration has at most 32 units, so that it cannot grow the store without end.
  Rejected: B, a higher cap; C, no cap.
- The delete route of a source's own unit came with D20-A,
  so that a mistyped key does not count for ever.
- **D21-A (Block 3).**
  A re-enabled integration's units stay unavailable until its state says available,
  since only the source knows that it reaches the unit again.
  Rejected: B, available at once.
- The plan's "a foreign source key refused" is met this way:
  keys are per integration, so a `PATCH` of a key the caller does not hold answers `404`,
  and a `PUT` makes the caller's own unit.
- **D22-D (Block 3).**
  A deleted unit's row is kept and marked as gone, its description kept and its state emptied,
  and it is pruned once no history names it:
  history lines keep their unit, so the visibility rule still decides who sees them
  and can still name the unit, and the stream can name the unit that went.
  Rejected: A, the same with the description emptied;
  B, the row removed and the history shown to holders of `audit` alone;
  C, the row removed and the history shown to every holder of `read`.
- **Conditions for Block 5**, whose gate decides how to meet them:
  - A line whose unit is unknown
    (pruned, after a restore, from an older binary,
    or of a removed integration, for which the history lookup returns none)
    must not reach holders of `read`.
    Today such a line is stored with no unit and the visibility `read`.
  - A description `PUT` that writes a log line naming the unit
    would let a loop of puts and deletes keep deleted rows of up to 64 KiB each
    for the log's keep time, outside the cap of 32.
    Block 5 must bound that:
    bound the kept deleted rows per integration, or write no line for the put.
- **The units stream as built (Block 4),** where it differs from the Design:
  - `unit` and `unit_state` both carry the whole unit,
    as a read answers it, not the values alone,
    so that every name is in the subscriber's language.
  - A replay shows each unit as it is now,
    collapsed to one event per unit,
    so that nothing a caller has since lost is sent again
    and a reconnect does not repeat one unit for every change.
    Not every replayed event carries an id.
  - An id is resumed only from a key's first stream on,
    and `unit_gone` goes only for a unit sent to that key,
    so that a made-up id gives away no unit's uuid.
    A replay also sends `unit_gone` for a unit made and deleted since the id
    where the key was sent it,
    since a client may have read it and been cut off.
  - `resync` carries an empty `id:`,
    so that a client cut off within what follows starts over.
- **D23-A**, taken by the owner on 2026-12-26:
  a unit that becomes unavailable is sent on the units' stream
  as `unit_state`, or as `unit` where its description changed too,
  whole, with `available` false.
  `unit_gone` is only for a unit that was removed
  or that the caller sees no more, and carries no reason.
  This supersedes the Design's "`unit_gone`: unavailable".
- **D24-B**, taken by the owner on 2026-12-26:
  a caller that gains or loses `units.control` while its stream is open
  is sent its visible units again, as `unit` with no id,
  at the keep-alive that notices it,
  and before the replay of a resume
  from an id no newer than one at which the key was sent the other marks.
- **A condition for Block 9:**
  event ids count the changes of hidden units too,
  so their gaps tell how much those change.
  A scoped caller must get ids as the apartment stream's `scopedIDs` gives them,
  a count of its own.
- **D25-A (Block 7)**, taken by the owner on 2026-12-26:
  two options whose stored items collide, because keys may hold `:`,
  take no label: `400` `unknown_item`.
- **D26-A (Block 7)**, taken by the owner on 2026-12-26:
  `GET` and `DELETE` reach the labels of an item that left the description,
  `PUT` refuses it.
- **D27-A (Block 7)**, taken by the owner on 2026-12-26:
  an action's parameters and their options are not labelled for now,
  looked at again at Block 6's gate.
- **D28-A (Block 7)**, taken by the owner on 2026-12-26:
  an option's value travels in a label's path
  as base64url without padding of its UTF-8 bytes,
  so that no proxy on the way finds a `/` or `..` to decode or resolve.
  It is the one wire form:
  the plain form, padding and bytes that are no UTF-8 are
  `400` `unit_item_encoding`.
  Stored items and answers stay plain.
- **For Block 5:**
  the label routes write an audit row and no log line.
  `unit.label`, `unit.label_remove`, `unit.describe` and `unit.delete`
  become change lines with `unit_id` under Block 5's filter.
  Whether label writes become commands is looked at there.
- **D29-D (Block 2)**, taken by the owner on 2026-12-28:
  a role made after the upgrade that holds `guests` without `units.read`
  cannot invite or manage built-in guests;
  the rule stays, the refusal names the capability
  and the role editor hints at it.
  Rejected: A, keep it as it was;
  B, leave `units.read` out of the comparison for guest roles;
  C, `read` includes `units.read`.
- **D30-D (Block 2)**, taken by the owner on 2026-12-29.
  Asked: the refusal of D29-D told a caller without `roles`
  what a role holds that it may not read; which refusals name capabilities?
  Taken: those over a guest role, and those to a caller that holds `roles`;
  else the sentence without them, as for a role that is not there.
  Rejected: B, name them for the built-in guest role alone
  (custom guest roles would stay unexplained);
  C, name them for every role, as first built,
  with the API docs saying what the refusal reveals.
  A, naming them for the roles in `guest_roles` alone, was withdrawn:
  that list holds only roles the caller outranks,
  so no refusal would have named one.
- **D31-A (Block 5)**, taken by the owner on 2026-12-29.
  Asked: how is a unit's log line kept from those who may not see the unit?
  Taken: stored with the visibility `audit` and its unit,
  shown to who may see the unit.
  Rejected: B, the visibility `read`, the server hiding the unit kinds.
- **D32-A (Block 5)**, taken by the owner on 2026-12-29.
  Asked: what does a caller through an integration need to read a unit's command?
  Taken: sight of the unit too.
  Rejected: B, being its author or holding `audit` alone.
- **D33-A (Block 5)**, taken by the owner on 2026-12-29.
  Asked: how are the deleted units bounded that log lines keep?
  Taken: at most 32 deleted units without commands kept per integration.
  A deleted unit that an open alert names is kept outside the 32 too.
  Rejected: B, a description put writes no line;
  C, the description emptied at the delete;
  D, the names written into each line.
- **D34-A (Block 5)**, taken by the owner on 2026-12-29.
  Asked: are the label and describe writes commands?
  Taken: no; they get log lines.
  This drops the sentence of the plan's Block 5 item 2
  that the description `PUT` leaves `noCommand`.
  Rejected: B, labels as commands; C, the describe too.
- **D35-D (Block 5)**, taken by the owner on 2026-12-29.
  Asked: when is a command sent to the source again?
  Taken: only if it was never written to a source's stream.
  Rejected: B, refuse with `409` where the source has no stream;
  C, send once; E, send a set again but an action at most once.
  A, send again at every reconnect, was the first recommendation
  and withdrawn after review,
  because a restarted source would run an action twice.
- **D36-C (Block 5)**, taken by the owner on 2026-12-29.
  Asked: which ends of a unit's command raise an alert?
  Taken: a timeout or a lost delivery alone; a refusal is an info line,
  and a later or late success settles the alert.
  Rejected: B, info lines only.
  A, an alert for every failure, was the first recommendation
  and withdrawn after review.
- **D37-A (Block 5)**, taken by the owner on 2026-12-29.
  Asked: does the author of a unit's command need `read` to read it?
  Taken: no.
  Rejected: B, `read` stays required.
- **Fixed by the build of Block 5, without a decision:**
  a unit's log lines have kinds of their own;
  Block 5 set `settleVersion` to 3,
  and the merge of main made it 4 on this line;
  main holds 4 with other rules,
  so the next merge of main sets 5;
  a unit has 8 open commands at most;
  an accepted unit command replays its `202`;
  the lines a source alone can cause, of its unit's mode, description and delete,
  are at most 5 in 10 minutes for one source key of an integration
  and 64 for all of its keys,
  and the newest left out, one of the unit and one of its mode,
  is written when the 10 minutes end.
- **D38-A (Block 5)**, taken by the owner on 2026-12-30.
  Asked: who sees a unit's rows of the audit?
  Taken: a caller through an integration only where it sees the unit,
  so none of a unit that is unknown, as a pruned one is;
  every other holder of `audit` sees every row.
  Rejected: B, the unit's rule for every reader of the audit,
  since the list would no longer be a complete record for an administrator;
  C, the list left complete and the fact only documented,
  since an integration would still learn what was done to a unit it may not see.
- **D39-A (Block 5)**, taken by the owner on 2026-12-30.
  Found, as D40 and D41 were,
  by the Home Assistant side while it planned AP UnitExport.
  Asked: how does a source take a value back?
  Taken: a `null` for the field in the state patch removes the stored value;
  a `null` for no field refuses the patch.
  Rejected: B, leave it,
  since the unit would go on showing the last value
  after the source has none.
- **D40-A (Block 5)**, taken by the owner on 2026-12-30.
  Asked: how does a reader learn of a source that dies without saying so?
  Taken: a unit reads as `connected` only while a units stream
  of its source's own key is open, `available` staying the source's word,
  and a command to a unit whose source is away beyond a grace is refused.
  Rejected: B, the server sets `available` false after a time,
  since the source would have to say true after each reconnect;
  C, leave it,
  since the unit would read as available and take commands that are lost.
  It narrows D35-D to the grace:
  D35-D's rejected B, a refusal where the source has no stream,
  now holds once the source has had none for longer than it.
- **D41-A (Block 5)**, taken by the owner on 2026-12-30.
  Asked: what does a source do that lost track of its units?
  Taken: its own key lists the source keys of its units, and nothing more.
  Rejected: B, a user who manages integrations may remove a unit,
  since that needs a place in the UI;
  C, both, which needs that place too;
  D, leave it,
  since a forgotten unit would count against the 32 for ever.
- **Fixed by the build of D40-A, without a decision:**
  the grace is 15 seconds,
  counted from the end of the source's last stream or from the server's start.
  A source that loses power or the network without closing its stream
  is not seen by the stream,
  since the keep-alive's write into the kernel's buffer succeeds:
  by D40-A alone its units read as connected
  until the operating system gives the connection up,
  about 15 minutes on Linux defaults,
  and behind a reverse proxy for as long as the proxy holds its side.
  D42-B closes this for a source that is lost as a whole.
  A stream that dies silently while the source's requests still arrive
  remains unseen:
  the unit reads as connected, and commands are written into that stream,
  until the source opens it again, which the API asks of it,
  or a write fails.
- **D42-B (Block 5)**, taken by the owner on 2026-12-30.
  Asked: how is a source noticed that is lost without closing its stream?
  Taken: a sign of life;
  a unit is connected only while its source's stream is open
  and the source has made a request with its own key within 90 seconds,
  the 15-second grace of a command counting
  from whichever cause ends the connection.
  Rejected: A, a timeout of about 60 s on the source's connection
  (`TCP_USER_TIMEOUT`), since it is Linux only
  and no help behind a reverse proxy,
  where the server's connection ends at the proxy;
  C, both, which keeps A's limits for little gain;
  D, leave it and name the 15 minutes,
  since commands would go on being accepted and lost for that long.
- **D13-B (Block 9)**, asked and taken by the owner on 2027-01-01,
  in place of D13-A:
  the store was built stricter than D13-A, and the owner kept it as built.
  Asked: which units does a user bounded by its maker see?
  Taken: a unit only where its maker holds it too;
  a user bounded by a maker that was removed,
  or is limited to apartments no longer, holds none.
  Rejected: A, every unit of a live apartment
  that also shares a room with the maker.
- **D27-A (Block 6)**, taken by the owner on 2027-01-01.
  Asked again at Block 6's gate: are an action's parameters and their options labelled?
  Taken: no, they keep the source's labels;
  the owner names units, groups, fields, options and actions.
  Rejected: B, the owner labels parameters and their options too.
- **D43-A (Block 6)**, taken by the owner on 2027-01-01.
  Asked: who sees that a command waits or failed?
  Taken: the one who pressed, on that page.
  Rejected: B, a `command` event to the author's devices and to holders of `audit`;
  C, "a change is under way" shown to all.
- **D44-A (Block 6)**, taken by the owner on 2027-01-01.
  Asked: how is a unit shown that is unavailable, or whose source is not connected?
  Taken: both greyed, with a line saying which;
  not connected only after 15 seconds;
  the values stay readable and the controls are off.
  Rejected: B, grey only an unavailable unit; C, hide the controls.
- **D45-A (Block 6)**, taken by the owner on 2027-01-01.
  Asked: how are writable values saved?
  Taken: a Save for each writable field, and a refusal shown at that field.
  Rejected: B, one Save for a unit; C, choices and switches sent at once.
- **D46-A (Block 6)**, taken by the owner on 2027-01-01.
  Asked: where does the owner name a unit and its parts?
  Taken: "Names" in the heating card's menu.
  Rejected: B, a page of its own;
  C, System settings → Integrations.
- **D47-A (Block 9)**, asked on 2026-12-31,
  taken by the owner on 2027-01-01.
  Asked: which log lines and alerts of units
  does a user limited to apartments get?
  Taken: none; this narrows D31-A.
  Rejected: B, those of its apartments' units within its stays;
  C, those of its own commands alone.
- **D48-A (Block 9)**, asked on 2026-12-31,
  taken by the owner on 2027-01-01.
  Asked: what does a guest get of an apartment that has units and no room?
  Taken: nothing: it is not shown,
  and there is no reading, no command and no stream from it.
  Rejected: B, it is shown with its units.
- **D49-A (Block 9)**, asked on 2026-12-31,
  taken by the owner on 2027-01-01.
  Asked: what may an apartment's users do with its unit?
  Taken: what their role allows, and the picker warns at every assignment.
  Rejected: B, each assignment says "see only" or "see and control".
- **D50-A (Block 9)**, asked and taken by the owner on 2027-01-01.
  Asked: what does the limit on a guest's waiting commands protect?
  Taken: the places of the users who are not limited to apartments:
  3 per user, and all users limited to apartments together
  hold at most 6 of a unit's 8 places.
  Rejected: B, a guest and the users it made count as one;
  C, as first built, one user's limit only.
  Built: a command of a scoped user to a unit
  of which 6 commands of scoped users wait already is refused
  with `409` `unit_group_command_limit`,
  after the caller's own limit;
  a command's author counts as it was limited when the command was taken,
  so its removal or a change of it frees no place while the command waits.
- **The card as built (Block 6)**, where it differs from the plan:
  the units are data of their own part of the page, not of `state`;
  how a command ends is asked of `GET /api/v1/commands/{id}`,
  since the stream has no event for it;
  it is shown at its field or action, with no toast;
  a group stands under a caption;
  the card stands after the Cubes' cards, outside their order;
  the header's summary of a heat source comes in a pull request of its own.
- The next free decision number is D52.
