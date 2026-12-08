# AP SteadyTests v2.0: The checks carried from v1

## TL;DR

v1 fixed flaky tests at their cause, in 65 blocks (v1.0 to v1.17).
v2 replaces it and holds what v1 left to look into:
one check for each point,
ending in a finding and, where one is due, a proposed change.

- the nightly soak with v1's last blocks → read, each failure given its cause
- two failures seen once → looked into
- the sign-in card that reopens after a dismissal → tried in a browser
- the device row in the DejaVu font → measured
- three server changes → observed on a real Cube
- UI waits on Playwright's `expect` → evaluated
- CI's speed → evaluated

### Blocks

1. SoakRead: the soak with Blocks 59 to 65 of v1
2. SeenOnce: the two failures seen once
3. CardReopens: the card after a dismissal
4. DejaVuRow: the device row at 1100 px
5. RealCube: v1's Blocks 58, 59 and 62 on a real Cube
6. ExpectWaits: waits on Playwright's `expect`
7. CiSpeed: where CI's time goes

## Discussion

### What is decided

The owner, 2026-12-08:
"PLAN++ with Block 65 in the old plan
and the Carry checks in a v2 of the same plan once 65 is built,
dropping all existing blocks and restart numbering".

- v1.17's D75 to D80, carried, are Blocks 2 to 7 here.
- v1.17's D81-A holds: its small leftovers stay dropped.

### Decided in the writing

- **Block 1 joins the six carried points:**
  v1's last gate said the soak is read before any retirement.
- **A check ends in a finding,** not in a change:
  a change it proposes is the owner's to choose, as a block of a later revision.
- **No block runs without the owner's go:**
  the `PLAN++` covered writing this revision.
- **Nothing is sent to a real Cube** without the owner's go for that write.
- **This revision's commit** goes onto `maint/0.17` and is merged upward.

### Open from v1

v1's Block 65 is built,
in a pull request into `maint/0.17` that the owner merges (#589).
Its upward merge conflicts with `main`'s tests and goes as a pull request into `main`,
as v1.17's D72-A did;
there `tools/ui-test/idioms/page_route.txt` keeps only `test_tls.py 2`.

### What v1 leaves in force

- AP EmulatorRuns' D5-A is not revisited:
  SystemUI's kill loop follows the host's load, and the AVD keeps 2 CPUs.
- A pattern found in one test is looked for in the others,
  and its fix is a documented helper of the kit.
- `main`'s tree guards (`tools/ui-test/idioms`)
  run on a merged tree before an upward merge is pushed.
- A settings change refused with a 401 and reported "not sent"
  is never sent later by the page.
- The analysis of left-open items names this plan as the home of eight tests,
  taken when the soak shows one again: `test_the_choice_in_my_settings`,
  `test_the_session_end_forgets_system_info`,
  `test_leaving_with_a_changed_form_asks`,
  `test_users_on_an_open_server_list_an_integrations_users`,
  `test_search_held_then_answered`, `test_revoke_ends_after_the_limit`,
  `test_leaving_dialog_shows_a_failed_form_and_closes_itself`
  and `test_the_start_reads_the_rooms_once`.

## Analysis

### For Block 1: the soak

`.github/workflows/ui-soak.yml` runs on `main` at 00:20 UTC,
which GitHub has often started hours late; by hand on any ref;
and on a pull request that changes `ui-soak.yml` or `soak_summary.py`.
`maint/0.17` has no such workflow.
It repeats the UI suite alone: four cases, each test three times,
shuffled by the run's id, the retry at four times the scale.
A job is red where a test failed once, even when its retry passed;
its artifacts last 14 days, and it gates nothing.
The run of 2026-12-08 that passed (48045404659) is older than v1's Block 59.

### For Block 2: two failures seen once

- `test_login.py::test_the_card_empties_its_secrets_after_a_sign_in[390-de]`,
  in the soak 46239115339 of 2026-11-29: "the card opened again",
  not within 5 s; the retry passed.
  v1's Block 64 has changed the test since, so the cause may be gone.
  The artifact `ui-soak-results-390-de` expires on 2026-12-13.
- `test_sign_in_updates.py::test_a_desktop_keeps_the_focus_and_no_move`
  in the case 1100-de-app: "page errors at load",
  in a local run during v1's Block 4; the retry passed, and no log was kept.

### For Block 3: the card that reopens

Read from the code, not run.
Opening the card takes the waiting pushes (`holdPushes`, `login.js`),
a dismissal sends them on (`resumePushes`),
the push then meets a 401, and `notSent` (`app.js`) opens the card again;
the change is taken back and said "not sent".
Waiting notification rules go the same way.
No control of a browser was found that dismisses a plain sign-in card:
Skip for now, Escape and Keep it open belong to the first owner's card,
and the app's Cancel leaves for the list of servers.
Whether Android's back gesture closes it is not known.
`test_sign_in_resend.py::test_dismissed_then_a_later_sign_in`
closes the dialog by script and holds the push's timer, to keep clear of this.

### For Block 4: the device row in DejaVu

As the builder of v1's Block 14 measured it, not since:
at 1100 px the device row is 3.5 px too narrow at any age of a reading,
6.7 px in German in expert mode (the exact time); 390 px passes.
The holiday test fails at 1100 px there too,
the check "the tools level with AUTO" included.
CI's Noto font fits.
Its suggested lever: the 8 px gap of the empty icon column in the aged left cell.
The tests: `test_rooms.py::test_an_age_does_not_widen_its_cell`
and `test_room_more.py::test_a_holiday_keeps_the_tools_up_and_the_values_at_the_edge`.
The page's font is `system-ui, sans-serif`;
a `FONTCONFIG_FILE` that includes `/etc/fonts/fonts.conf` and puts "DejaVu Sans"
first for `sans-serif`, `system-ui` and `sans` brings the case up.

### For Block 5: three server changes

- **v1's Block 58** (`main` alone; `followup.go`, `confirm_config.go`):
  a write of values the device holds already is re-read once, not five times.
  Seen at: the answer `confirmed`, one `config` event about 15 s later,
  and the log line "device configuration unchanged by the write,
  its follow-up ended".
  A running server's log can be searched for that line without writing.
- **v1's Block 59** (`followUpStep`):
  a write that arrives while its device is re-read keeps all its re-reads:
  15, 45, 105, 225 and 345 s.
  It needs two writes timed into a re-read: hard to bring about.
- **v1's Block 62** (`structure.go`, `drift.go`):
  while its structure change is checked (2, 6 and 12 min),
  a room stays out of the room checks.
  Seen at a real remove, place or move:
  nothing is sent again to the room before the `structure` line,
  "done" or "not_confirmed".

### For Block 6: waits on `expect`

v1's D3-A and its analysis of 2026-11-26 on steady tests:
move each region of the UI tests onto `Reads` and helpers of the region built on `expect`,
in a plan of its own once the guards stand.
The lists under `tools/ui-test/idioms/` on `main` hold 83 `wait_for_timeout`
calls in 28 files and 41 writes of the page's state in 13;
their plain `.route(` calls fall to two once v1's Block 65 is merged up.
No test calls `expect(`; about 31 of 85 test files use `Reads`,
and `wait_until` is called some 1466 times.

### For Block 7: CI's speed

v1's D28-A asked for a plan about CI's speed, never written.
An evaluation of 2026-11-28 asked
whether building the binaries once would make the tests faster;
its file is not tracked, so its findings stand here.

- Measured on run 46192151791 (`main`, 27 jobs):
  19 min to "All tests passed".
  The emulator 15.9 min; the UI cases 10.2 to 14.2,
  about 1 min of each building; armv6 8.4, macOS 6.5, the Android app 6.4,
  Race 5.2, the Debian jobs 4.0 and 4.9, the build job 3.9.
- The Go test jobs compile test binaries,
  so a built `massimo` cannot stand in for them.
- Building once: the wall time the same or a minute longer,
  5 to 8 of some 130 runner minutes saved;
  one failing build stops all that follows, artifacts are carried about,
  and the emulator needs debug APKs.
  It advised against restructuring for speed.
- It advised restoring the Go modules' and esbuild's caches
  in the UI and emulator jobs (30 to 50 s a job).
- To consider: the Debian jobs install the build job's packages,
  so that what ships is tested;
  and shards for the 1100 px UI cases and for the emulator's suite,
  the one change that moves the wall time much.
- Open then: whether the wall time or the runner minutes matter more.

On 2026-12-08 (run 48137305205): 14.4 min,
the UI cases 11.0 to 13.7, the emulator 12.6, armv6 11.6,
the Debian jobs 4.6 and 5.0; nothing is sharded,
and the Debian jobs build their own packages.

## Implementation Plan

### Block 1: SoakRead

- **Goal:**
  each failure of a nightly soak on `main` that holds v1's Blocks 59 to 65 has a cause,
  or the soak passed.
- **Steps:**
  read the run's summary and artifacts;
  note which of the eight tests above it shows.
- **Result:**
  a finding; a fix is proposed as a block.

### Block 2: SeenOnce

- **Goal:**
  each of the two failures has a cause, or is recorded as not reproduced.
- **Steps:**
  read the soak's artifact before it expires; read the test and the page;
  repeat the tests by name.
- **Result:**
  a finding; a fix is proposed as a block.

### Block 3: CardReopens

- **Goal:**
  known whether a user can meet it.
- **Steps:**
  against the fake Cube, a settings change waiting and the session ended:
  try each way a card closes, the app's back gesture on the emulator included.
- **Result:**
  a finding, and fix or leave.

### Block 4: DejaVuRow

- **Goal:**
  the case reproduced today and measured, with pictures.
- **Steps:**
  the two tests under the font configuration above, at 1100 px.
- **Result:**
  a finding, and fix or leave.

### Block 5: RealCube

- **Goal:**
  the three changes observed on a real Cube, or recorded as not observed.
- **Steps:**
  search a running server's log first, which writes nothing; for a write,
  name the room and the Cube and ask the owner's go.
- **Result:**
  a finding.
  Nothing is said of what went over the air.

### Block 6: ExpectWaits

- **Goal:**
  what moving the waits to `expect` would change and cost, region by region.
- **Result:**
  an analysis with a recommendation: a plan of its own, or not.

### Block 7: CiSpeed

- **Goal:**
  the evaluation's numbers measured again,
  and what of its advice is worth doing.
- **Result:**
  an analysis with a recommendation.

## Proposed commit message

This revision: `chore(aps): +SteadyTests v2.0`, onto `maint/0.17`,
then `merge: maint/0.17 into main, with SteadyTests v2.0`.
A block commits its finding on its own, with its message under its go.

## Change History

- v2.0 (2026-12-08): replaces v1.17 in its own file, on the owner's word
  ("PLAN++ with Block 65 in the old plan
  and the Carry checks in a v2 of the same plan once 65 is built,
  dropping all existing blocks and restart numbering").
  It carries over v1.17's D75 to D80 as Blocks 2 to 7,
  the reading of the soak as Block 1, and what v1 leaves in force.
  v1's Blocks 1 to 65 and its history are in git.
  It folds "NOTE SteadyTests v1.2: how the run went" and "NOTE SteadyTests v1.7:
  how the run went", whose files v1.17 had kept:
  two NOTEs of AP MobileApp that named them by file now name them by title.
