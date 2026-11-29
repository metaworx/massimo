# NOTE ServerLimits v1.1: how the run went

The run of AP ServerLimits v1.1's Blocks 3 to 6, from the owner's "PLAN++" of
2026-11-29, which took D10-A, D11-C, D12-B and D13-A to D18-A.

## The run

- Each block was built by a builder of its own, Blocks 3, 5 and 6 in worktrees
  of their own, side by side with Block 4 in the session's;
  each was read by a second reader (Block 4 by two, the shared elements and
  the Maintenance side), reworked on the reading and read again,
  then committed, signed, here.
- Each branch merged main before its pull request:
  Block 3 is #523, Block 4 #526, Block 5 #525, and Block 6 #528, on Block 4's
  branch, in two commits, the store's fix first.
  Block 3's README met main's in one conflict, resolved with both sides'
  helpers; the others merged without one.
- Block 6 was built on Block 4 before Block 4's last rounds and was moved
  onto Block 4's final commit before its pull request;
  its two screenshots were taken anew there.
- The owner merges; #526 comes before #528.

## Where it went differently from the plan

- **Block 3: ☰ and the sections menu.**
  The plan's Analysis said `menuArrows` served every menu;
  ☰ and the sections menu never went through it, and had no arrow keys even
  while open.
  They now take them, open and closed.
- **Block 3: what the arrow keys reach.**
  The list's own buttons only, so that the version row's copy text and icon
  are reached by Tab alone, on the connect page's ☰ too;
  in an open menu a list, a text field or a radio button keeps its own arrow
  keys, items that cannot take the focus are passed over,
  and a menu with nothing on scrolls nothing.
  ArrowUp alone opens nothing (D16-A names ArrowDown and Alt+ArrowDown).
  A room's ⋯, the problem lists and the sign-in card's ☰ keep their keys.
- **Block 3: the kit.**
  `press_watched` records the focus's trail and settles from the test's side,
  so that it returns under a paused clock; `open_by_key` and `click_aside`.
- **Block 4: the label rule.**
  The owner's rule (D13-A), and two additions of the block's own:
  seconds under a minute, for the poll's steps,
  and every lower unit with zero parts left out, for a value no step has,
  where D13-A said the next unit down.
- **Block 4: the saved line.**
  It names the choice as the list shows it ("Saved: Default (5 min).").
  An empty line is reserved under each row, 4 px below its hint, in place of
  the field's margin and the row's bottom padding, so that no row moves at a
  save or at the fade; a refusal of two lines at 390 px still moves the rows
  below it by one.
- **Block 4: beyond the rows.**
  The Cube intervals now say a failed read;
  Announce's own failure stays through one, and its hint is its list's
  description;
  the window rule's refusal names its times by the label rule.
- **Block 5: a whole poll.**
  Rooms shown from another page polls (`poll(true)`) and restarts the poll,
  where the plan's step read the rooms alone:
  a restart that reads only the rooms would put off the header's,
  the version's and the log's reads by a whole interval each time.
  The page's own moves to Rooms (a room's form opened from another page,
  a page the role may no longer open) poll too.
- **Block 5: the test.**
  The room changes in the page's rooms read, not on the fake Cube:
  a change on the fake Cube comes through the stream on every page,
  so the plan's test would pass without the change.
  `onView` tells its listener the page left; the kit's `held_poll` gains
  `again()`; `docs/ui-testing.md` takes it.
- **Block 6: the prune.**
  A `PUT` of `commands.keep_days` hands the prune to the events' writer and
  answers at once, where the plan said before the answer;
  the writer prunes in chunks of 100, as the audit's prune does:
  one statement had held the store's only connection 14.8 s for 90,910
  commands, chunks keep a concurrent write's wait under 130 ms.
  A write's own hourly prune takes one chunk at most and hands the rest on.
  A failed or stopped prune leaves the next write to prune.
- **Block 6: the audit's row.**
  The page offers it only to who holds `audit` as well;
  the API still takes `audit.keep_days` from any holder of `settings`.
  A row the page stops showing takes its question with it.
- **The commit and pull request texts.**
  The owner, at the end of the run: the texts must give a short summary,
  then Key changes, then everything else.
  The four pull requests' texts and Block 6's commits were rewritten so;
  the block commits of #523, #525 and #526, already pushed, keep prose before
  their Key changes.

## Found on the way

- **CI of #523:** `TestNewerWriteReplaces` timed out under race once,
  and a local race run of `internal/server` met
  `TestUnconfirmedRoomCommandNotResent` the same way, on Go code equal to
  main's: a flake of the confirmation tests under load, passed on the re-run;
  offered as a task of its own.
- **The Restart row** says "No restart from here: the server cannot be
  restarted from here: …", its reason twice; offered as a task of its own.
- **A flake** of `test_unsaved.py::test_vwt_settings_kept_and_the_disk_opens_them`,
  once in a whole suite, passed on its retry; it never leaves Rooms.
- **`AddCommand`** stores its prune's time before its Idempotency-Key check,
  so a refused key counts as the hour's prune; older than this plan.

## What is open

- #523, #525, #526 and #528, for the owner to merge, #526 before #528.
- Whether the server should refuse `audit.keep_days` from a holder of
  `settings` without `audit`, as the page hides its row.
- The plan's retirement, at the owner's word, with roadmap item 6 pruned.
