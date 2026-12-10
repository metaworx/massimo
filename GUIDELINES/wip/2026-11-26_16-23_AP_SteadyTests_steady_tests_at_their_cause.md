# AP SteadyTests v2.14: The last two tests

## TL;DR

v1 fixed flaky tests at their cause, in 65 blocks (v1.0 to v1.17).
v2 replaces it: a check for each point v1 left to look into,
the flakes seen since,
and the changes the owner chose from what the checks and the builds found.

Left to build: Block 31,
the two tests Block 29's fix lacks:
a device removed, and a virtual WT's settings saved,
while the page is reading the device.
The plan retires with that block's pull request.

Of Block 5's three server changes one was seen on a real Cube;
the other two are recorded as not observed.

Done:
the soak's failure read and two test races mended (Blocks 1, 14, 15),
a kept settings change, how long it lasts, and the DejaVu row (Blocks 11, 18, 12),
the proxy tests' ports and a kept colour scheme's test (Blocks 16, 17),
the checks (Blocks 2, 3, 4, 6, 7, 13), the stop flake (Block 8),
the wait that throws (Block 9), the soak's trace off again (Block 20),
a search test's 50 ms (Block 21),
faster CI: the UI cases in two halves and armv6 on an ARM runner
(Blocks 22, 23, 19),
a notice read too early, a server's start and a proxy search's wait
(Blocks 24 to 26),
the three server changes looked for on a real Cube (Block 5),
two CI failures of 2026-12-10: the armv6 tests on an ARM machine
that runs no 32-bit programs, and the roles read twice (Blocks 27, 28),
the three other places that could ask the server twice (Block 29),
and a test of the app's signature that failed
where a 30-second window ended while it ran (Block 30).

### Blocks

1. SoakRead: the soak with Blocks 59 to 65 of v1
2. SeenOnce: the two failures seen once
3. CardReopens: the card after a dismissal
4. DejaVuRow: the device row at 1100 px
5. RealCube: v1's Blocks 58, 59 and 62 on a real Cube
6. ExpectWaits: waits on Playwright's `expect`
7. CiSpeed: where CI's time goes
8. StopInFlight: `TestServeAnswersRequestInFlightAtStop` on macOS
9. ThrowingWaits: a wait whose expression throws waits on
10. SoakFirstTrace: the soak's first pass keeps a trace
11. HeldChangeKept: the change the sign-in card holds survives leaving the page
12. RowFitsAnyFont: the device row and the holiday label in DejaVu
13. QueueOverlap: why CI jobs queue on overlapping pushes
14. HeldTestWaits: the race of `TestHeldRequest`
15. LogCountHeld: `test_log_filters` counts with the server's events held
16. ProxyPortHeld: the proxy tests of `serve` hold their ports
17. SchemeKeptTest: a colour scheme kept across leaving the page
18. KeptChangeAges: a kept change gives way to age and to a newer one
19. ArmJobName: the armv6 job is named `armv6 (QEMU)`
20. SoakTraceOff: the soak's first pass records no trace again
21. LateCubeWaits: the search test's 50 ms
22. UiHalves: each UI case in two jobs
23. ArmFaster: the armv6 job on an ARM machine, or in two
24. KeptNoticeAwaited: the notice's test waits for the notice
25. ServerStartWaits: a test server gets longer to start
26. ProxySearchScaled: the proxy search test's wait scales
27. ArmFallback: the armv6 tests on a machine without 32-bit
28. RolesReadOnce: System settings reads the roles once
29. LastDoubleReads: a device's details, a time zone, the sign-in providers
30. ProofWindowHeld: a window of the app's signature ends inside a test
31. LateWriteTests: a removal and a virtual WT's save, while the device is read

## Discussion

### What is decided

The owner, 2026-12-08:
"PLAN++ with Block 65 in the old plan
and the Carry checks in a v2 of the same plan once 65 is built,
dropping all existing blocks and restart numbering".

- v1.17's D75 to D80, carried, are Blocks 2 to 7 here.
- v1.17's D81-A holds: its small leftovers stay dropped.

The owner, 2026-12-09, through the release session:
the macOS test `TestServeAnswersRequestInFlightAtStop`
failed once on `main` after the v0.17.0-alpha.1 merge.
Then "PLAN++ D85-A": Block 8, built now,
in a pull request into `maint/0.18`.

The owner, 2026-12-09, on v2.1's gate:
"EXEC D82-A": Blocks 2, 3, 4, 6 and 7 run, as checks;
Blocks 1 and 5 not.
And "D86 as recommended": D86-A, the 100 ms sleep
that `TestServiceStopClosesTheStore` keeps after `fc.Close()` is carried,
as a block for a second sighting of a stop-test flake.

The owner, 2026-12-09, on v2.2's gate: "D90-B D91-B D92-C PLAN++ rest A".

- D87-A: Block 1 runs now, read-only.
- D88-A: a wait treats an evaluate error as "not yet": Block 9.
- D89-A: the soak's first pass keeps a trace of a failure: Block 10,
  in the same pull request as Block 9.
- D90-B: the change dropped on leaving the page is fixed: Block 11.
- D91-B: the DejaVu row is fixed: Block 12.
- D92-C: the overlap queue is evaluated first, read-only: Block 13.
  Sharding is not decided.

The owner, 2026-12-09, on Blocks 1 and 13 and a race found meanwhile:
"D94-A but can we use an existing helper? EXEC as recommended".

- D93-A: `TestHeldRequest` is fixed now, in a pull request into `maint/0.18`: Block 14.
- D94-A: `test_log_filters` is fixed in the same pull request: Block 15.
  Both take a helper the kit has already:
  `Eventually` (Go) and `held_stream` (UI).
- D95-A: the overlap queue is left as it is.

The owner, 2026-12-09, on a third flaky test and on what Block 11 keeps:
"D96-A+B D97-A
D98: EVAL C drop after 12 hrs or if the settings have been changed meanwhile.
Print a message after login (similar to a failed login attempt)
saying that the change had been dropped or superseded with a summary of the change."
And, on its evaluation: "EXEC D98-C".

- D96-A+B: the proxy test's failure shows the server's log,
  and the port it can lose to another program is held: Block 16.
- D97-A: a test for a colour scheme kept across leaving the page: Block 17.
- D98-C: a kept change is dropped after 12 hours,
  or when the setting was changed meanwhile,
  and the page says so after the sign-in: Block 18.

The owner, 2026-12-09, with "EXEC D98-C":
"EVAL: should the CI test "Test (armv6, QEMU)" not be moved under `platforms.yml`
and/or renamed to "armv6 (QEMU)"?"
Then, on its evaluation and on the soak's slowness:
"EXEC D99-B D100-A two commits, one PR".

- D99-B: the job is renamed, and stays in `ci.yml`: Block 19.
- D100-A: the soak's trace comes off again: Block 20.
  A lighter trace may be tried later, measured by a soak run before it is turned on;
  it is no block yet.

The owner, 2026-12-09: "armv6/QEMU test and UI tests are 11+ minutes.
is there a way to speed them up?"
Then, on the options and on a test AP CommonPasswords found: "EXEC as recommended".

- D101-A: the search test is rewritten now: Block 21.
- D102-A: each UI case is split across two jobs: Block 22.
- D103-A: GitHub's ARM runners are tried for the armv6 job,
  and where they cannot run it, the job is split: Block 23.

The owner, 2026-12-10, on a second test with a narrow margin
and on two jobs that had failed: "EXEC as recommended".

- D104-C: the proxy search test's wait scales,
  in one pull request with the two below: Block 26.
  (D104-A would have added it to #611, which merged first.)
- D105-A: the test of the notice waits for it: Block 24.
- D106-A: a test server gets longer to start: Block 25.

The owner, 2026-12-10, on the sign-in helpers the tests have several of,
and on what the plan left open:
"D110-A in a chip session, D111-B, D112: leave it. e.g. Swiss German this is fine.
D113-A, EXEC++".

- D110-A: the helpers get a plan of their own, written in a session of its own
  (its choices, this plan's D107 to D109, are that plan's to ask).
- D111-B: Block 5 runs.
- D112: left as it is: the notice of the changes not saved writes "6.5 °C"
  in German too, as Swiss German does.
- D113-A: no lighter trace for the soak; the idea is dropped.

The owner, 2026-12-10, on whether to send one write for Block 5
(D114: a device the comfort temperature it holds already):
"Yes, pick a room", and then
"why are you not using the test cube at http://localhost:8099/".

- D114-A: the write, on the owner's test Cube.
  The other two changes are recorded as not observed.

The owner, 2026-12-10, on two CI failures the session of AP TestHelpers reported
(D116: the armv6 job; D117: a page test): "Yes, build both".

- D116-A: the armv6 job tries the machine first
  and emulates only where it must: Block 27.
  Not taken: emulating on every machine (B),
  and running a failed job again by hand (C).
- D117-A: the user list takes the roles' read that is under way: Block 28.
  Not taken: a test that allows one read or two (B), and leaving it (C).

The owner, 2026-12-10, once Blocks 27 and 28 were merged,
on what was left before the plan retires (D118): "Fix the three".

- D118-B: the three places Block 28's sweep left alone are fixed: Block 29.
  The tests the plan was watching for go to the analysis of left-open items
  when it retires.
  Not taken: all of it to that analysis (A).

The owner, 2026-12-10,
on a test of `main` that failed in CI (D119): "Yes, fix it".

- D119-A: the test is fixed: Block 30.
  Not taken: putting it on the list of what is left open (B).

The owner, 2026-12-10,
on how Block 29 gets into `main` (D120): "Yes, push it".

- D120-A: its upward merge is pushed straight to `main`.
  The merge commit of #628 on `maint/0.18` has a summary over 108 characters,
  so any pull request that carries it fails Guidelines.
  Not taken: opening Block 30's pull request with that check red (B).

The owner, 2026-12-10,
on two writes that Block 29's fix covers and no test does
(D121: a device removed, and a virtual WT's settings saved,
while the page is reading the device):
"D121-B", and then "EXEC retire as the last commit on that branch".

- D121-B: the two tests are added first: Block 31.
  Not taken: putting the two on the list of what is left open (A).
- The plan retires in Block 31's pull request, as its last commit.

### Decided in the writing

- **Block 1 joins the six carried points:**
  v1's last gate said the soak is read before any retirement.
- **A check ends in a finding,** not in a change:
  a change it proposes is the owner's to choose, as a block of a later revision.
  Block 8 is the exception: the owner chose its fix with D85-A.
- **No block runs without the owner's go:**
  the `PLAN++` of 2026-12-08 covered writing v2.0,
  D85-A Block 8, D82-A the checks 2, 3, 4, 6 and 7,
  v2.3's `PLAN++` covers Blocks 1 and 9 to 13,
  the `EXEC` of v2.4 Blocks 14 and 15,
  "EXEC D98-C" Blocks 16 to 18,
  "EXEC D99-B D100-A" Blocks 19 and 20,
  "EXEC as recommended" on D101 to D103 Blocks 21 to 23,
  on D104 to D106 Blocks 24 to 26,
  "EXEC++" with D111-B Block 5,
  its one write with D114-A,
  "Yes, build both" on D116 and D117 Blocks 27 and 28,
  "Fix the three" on D118 Block 29,
  "Yes, fix it" on D119 Block 30,
  and "D121-B" Block 31.
- **Nothing is sent to a real Cube** without the owner's go for that write.
- **Block 8 changes tests, not the product.**
  If its proof shows the product slow, that is a finding and a decision for the owner.
- **Two pull requests into `maint/0.18`:**
  Blocks 9 and 10 (tests and the soak, no CHANGELOG bullet),
  and Blocks 11 and 12 (fixes of the product, a CHANGELOG bullet each).
  The gate named no branch for 11 and 12:
  they are fixes, so they go where 0.18's fixes go.
- **Block 11 sends what was held, and nothing else:**
  for the same user only, the held values only,
  and never a change the server refused and the page called "not sent"
  (what v1 leaves in force).
  Nothing secret goes into the browser's storage.
- **Block 12 keeps the 16 px between the columns** that style.css asks for:
  narrowing that gap, the check's lever C, is not taken.
- **Block 18 judges each change on its own:**
  each setting, each colour scheme and each notification rule,
  so that one superseded does not take the others with it.
  The 12 hours count from when the change was made,
  and hold too where the page was never left.
- **Block 18 needs no server change:**
  the browser keeps the value a change replaced and compares it with the server's.
  The server's time of a preference covers all settings together,
  and it does not send it.
- **Another user gets no message** of a change dropped:
  it would show them the settings of the one who left.
- **Two pull requests into `maint/0.18`:**
  Blocks 16 and 17, and Block 18.
  A third for Blocks 19 and 20, a commit each, as the owner asked.
  Two more: Block 21, and Blocks 22 and 23, a commit each.
  And two for Blocks 27 and 28, one each:
  Block 27 holds up every other pull request, so it does not wait for 28.
  One more for Block 29,
  one into `main` for Block 30, whose test `main` alone has,
  and one for Block 31, which carries the plan's retirement as well.
- **The Pi 1's processor stays checked:**
  where the armv6 tests leave QEMU for a real ARM machine,
  a short run under QEMU as the Pi 1's core stays,
  so that an instruction the Pi 1 lacks still fails.
- **This revision's commit** goes into `maint/0.18` with Block 31.
  Its text starts from v2.13, which only `main` has,
  so the file on `maint/0.18` goes from v2.12 to v2.14.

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
  At the retirement they go back to that analysis with a home of their own,
  as does what else the plan leaves open (D118-B).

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
The run of 2026-12-09 (48293918600, 11:41 UTC, `main` with Blocks 59 to 65) failed.

**Finding (2026-12-09, D87-A):** one failure in four jobs, a fault of the test.

- The case 1100-de: 1 failed, 3011 passed; the other three cases passed.
  `test_log.py::test_log_filters`, in the first of its three repeats,
  at "all again"; its retry passed.
  None of the eight tests named above failed.
- The cause, proven: the log reads pages of 200 lines
  and adds the live events on top, and a reload brings the newest 200 only.
  The test counted 201 lines, a page and one live line,
  set the filter back and expected as many again.
  The live line was the structure check's "structure change done",
  logged two minutes after `test_pairing.py`'s pairings,
  in whichever test runs then.
- Planted (the Cube's log filled over a page, one write after the load),
  the test failed 3 of 3 with the soak's message;
  with its counted part inside `held_stream` it passed 3 of 3.
- The page is right: no defect of the product.
- `test_log_clear_sets_the_filter_back` compares counts the same way
  and is safe by reading, its range of 20 cutting the count;
  no other test compares the log's counts.

### For Block 2: two failures seen once

- `test_login.py::test_the_card_empties_its_secrets_after_a_sign_in[390-de]`,
  in the soak 46239115339 of 2026-11-29: "the card opened again",
  not within 5 s; the retry passed.
  v1's Block 64 has changed the test since, so the cause may be gone.
  The artifact `ui-soak-results-390-de` expires on 2026-12-13.
- `test_sign_in_updates.py::test_a_desktop_keeps_the_focus_and_no_move`
  in the case 1100-de-app: "page errors at load",
  in a local run during v1's Block 4; the retry passed, and no log was kept.

**Finding (2026-12-09, D82-A):** neither failure is reproduced.

- The soak's artifact was still there.
  It holds the first try's screenshot and four server and fake Cube logs,
  no trace and no video:
  a soak's first pass records none, and the retry, which would have, passed.
- `test_the_card_empties_its_secrets_after_a_sign_in[390-de]` failed
  at the wait for "the card opened again",
  after the second sign-in had closed the card, while a read of `/me` was held.
  The screenshot shows the card closed, the header drawn and "no Cube set up":
  the page drawn while nobody was known and nothing was loaded.
  In the code of that day `askLogin` opens nothing while `loginPromise` is set,
  and the promise stays set if the code inside it throws before `dlg.show()`.
  Without a trace, which of these happened is not shown.
  v1's Block 64 (the card closes only once who is in is read)
  removed the state of the screenshot,
  and the test holds the settings read now, not `/me`.
  Repeated by name on `main`: 30 runs, 30 passed (114 s, nice 10, one worker).
- `test_a_desktop_keeps_the_focus_and_no_move[1100-de-app]`:
  30 runs, 30 passed.
  The text "page errors at load" is not in today's code (the guard says `page error: …`);
  the app case counts uncaught exceptions and unhandled rejections, not the console.
  No source was observed.
  Plausible: an uncaught error at load beside `fake_bridge.js`,
  or a bridge call that is not awaited and fails.
- No pattern is proven, so no helper is proposed.
  Calling `askLogin()` by script while a read is held
  appears about 27 times in 8 test files; the idiom lists do not name it.
- A change, if wanted: SoakFirstTrace.
  The soak's first pass keeps a trace of a failure,
  so a failure the retry passes leaves more than a screenshot.
  Size S (the soak's workflow and its summary); low risk: the soak gates nothing.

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

**Finding (2026-12-09, D82-A):** no user can reach the card that reopens.
It was tried in a browser (390 and 1100 px, English, against the fake Cube,
by a throwaway probe kept out of the repo)
and on an emulator (the debug app on a `google_apis` image, not the pinned `default` one).

- The card opens with `show()`, so it is not modal, and `dlg.onclose` is `dismiss`.
  The only code that calls `dlg.close()` is `done()`, which clears `onclose` first.
  The dialog has no `method=dialog` form and no `closedby` attribute.
- Skip for now, Escape and Keep it open call `resumePushes`,
  but belong to the first owner's card: `toSignIn` switches them off for a plain card.
  The app's Cancel and Select server unload the page;
  the browser's back and forward change only the view behind the card;
  Android's Back goes to `web.goBack()` and then leaves the app.
  None of these resumes the pushes.
- In the browser, Escape, a click outside, a dispatched `cancel` event
  and the browser's back left the card open, its push held, no PUT sent.
  Only `dlg.requestClose()`, a call by script, brought the loop:
  card closed, push sent, 401, card open again, the setting taken back,
  "not sent, since you were signed out" behind the card.
  The existing test closes by script and so stands for no control a user has.
- What a user can meet instead:
  leaving the page with the card open
  (a reload, closing the tab, Android's Back, the app's Cancel)
  drops the waiting change without a word.
  On 390-en, where the server held the user's settings already,
  the field and the server both showed the old value after the next sign-in;
  on 1100-en, where the server held none, the browser's value was kept.
  On the emulator the first Back took the WebView to the list of servers
  and the held push went with the page; the second Back left the app.
  The window is narrow:
  the session must end within the one-second push delay after a settings change.
  Waiting notification rules go the same way (read from code, not run).
- Not tried: Chrome's back gesture on an Android phone, a German run,
  the app's Cancel by running (code only).
- Changes proposed:
  the reopen loop is left, unless a dismissable card is ever added
  (a dismissal would then take the held change back and say "not sent" once:
  `login.js` about 10 lines and a test);
  the silent drop on leaving: on `pagehide` with pushes held, a mark in `localStorage`,
  and the same user's next sign-in pushes the browser's value or says "not sent":
  `login.js` 20 to 30 lines, a UI test, a docs line;
  risk medium-low, since it changes which value wins at `loadPreferences` (v1's D14-A rules).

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

**Finding (2026-12-09, D82-A):** reproduced, the numbers confirmed,
and a second cause found.

- DejaVu Sans is installed here; `fc-match sans-serif` gives Noto Sans.
  `FONTCONFIG_FILE` exported to `run.sh` reaches Chromium through pytest's environment;
  conftest needs nothing.
  CI runs the suite in `mcr.microsoft.com/playwright/python:v1.64.1-noble`,
  and the repo sets no font.
  The tile's computed font is `system-ui, -apple-system, "Segoe UI", Roboto, sans-serif`.
- Under DejaVu, in 1100-de and 1100-en, 3 runs each:
  12 of 12 failed, and the retry at scale 4 failed all 12.
  Under Noto, the same cases once: 4 of 4 passed.
- Measured at 1100 px: the right column's values end 3.5 px past the row's edge at every age,
  6.7 px in German expert mode (the exact time causes it, already at "jetzt"),
  3.5 px in English expert mode.
  390 px, and Noto at any width: 0.
- Cause 1, the device row:
  the aged left cell is a grid of four tracks;
  the fourth is empty for a valve and still costs an 8 px gap;
  DejaVu's digits are wider (44.8 px for the value, Noto's 40.3).
- Cause 2, not named before: only the holiday test at 1100-en fails on it.
  "Holiday until 12/24, 18:00" is 239.1 px wide in DejaVu,
  the mode group has 231.3 px,
  so the group grows and the tile's tools wrap onto their own line, 83.4 px below AUTO.
  German ("Urlaub bis 24.12., 18:00", 224.8 px) and 390 px stay level.
- Lever A, the one named above (drop the empty track):
  plain mode is fixed in both languages, expert mode not (German 6.7 px, English 2.9 px);
  the tests still failed 3 of 4.
  It does not fix both.
- Lever C (the row's column gap from 16 to 8 px):
  the row fits everywhere under both fonts and the age test passes in both languages;
  the holiday test still fails at 1100-en (cause 2).
  Cost: in a tight row the columns can come 8 px apart,
  against style.css's rule of at least 16 px.
- Not tried: letting More's label wrap or shrink (cause 2);
  a smaller or wrapping exact time.
- Can a user meet it?
  Windows (Segoe UI), macOS (SF) and Android (Roboto) do not use DejaVu for `system-ui`
  (general knowledge, not measured).
  A Linux desktop that falls back to DejaVu Sans does:
  a few px of the value under the tile's edge at 1100 px,
  and in English holiday mode the tools on their own line.
  Phones are not affected.
  CI cannot see it, its fonts fit; the CI container's fonts were not looked at.
- A change, if wanted: RowFitsAnyFont, `style.css` only, size S:
  lever A with a narrower gap in tight rows or a smaller exact time,
  a separate fix for the holiday label, the pictures taken again.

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

**Finding (2026-12-09, D82-A):** a migration to `expect` is not worth it;
one small change to `wait_until` is.

- Counted again on `main`: `wait_for_timeout` 83 in 28 files;
  writes of the page's state 41 in 13; plain `.route(` 2, in `test_tls.py`;
  `expect(` 0; 42 files use `Reads` (29 take the `reads` fixture in a test's signature);
  `wait_until` 1470 calls in 83 test files,
  1448 asserted at the call, 1397 of those with a message.
- What the calls look at (regex counts, approximate):
  about 852 (58 %) have one simple form that a locator assertion could state
  (text, disabled, class, visible, count);
  230 read the app's own state and cannot move
  (Python Playwright 1.64.1 has no `expect.poll`,
  and the page's CSP rules out `wait_for_function` with a string);
  220 are compound, 7 measure geometry, 161 are not classified.
- The one real gap: `wait_until` does not retry when `page.evaluate` throws,
  which `settled` already does.
  647 calls in 66 files read an element without a guard
  and fail at once when it is not there yet;
  one fixed flake was exactly this (`test_password_suggest::test_copy`).
- Of about 35 UI flakes fixed in v1 and before:
  none came from `wait_until`'s polling itself, one from its not retrying a throw,
  about ten from a wait on the wrong condition or moment (`expect` would not choose it better),
  about five from unscaled or missing waits (`expect` needs the same scaling),
  the rest from data, traffic, timers, routes and product defects.
- The region with the most simple-form waits is backup, restore and update
  (9 files, 181 of its 192 waits);
  the regions with the most flakes, rooms and settings, are those `expect` covers least.
- Recommended: drop the migration plan
  (two idioms in one suite, about 850 rewrites, a review risk at each,
  no class of flake ended).
  A change, if wanted: ThrowingWaits.
  `wait_until` treats an evaluate error as "not yet"
  and at its timeout raises with the last JS error;
  about 15 lines in `helpers.py` and a paragraph in `docs/ui-testing.md`,
  no call site changed; low risk.
  Proof: an element planted 1 s late; the old wait fails, the new one passes,
  3 runs at 1100-de.
  Carried: showing the last value seen in a wait's failure;
  `expect` allowed in new tests only.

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

**Finding (2026-12-09, D82-A):** a full run takes 17 min at the median;
the caches are in; only sharding moves the wall time;
queueing is the new factor.

- Measured: 50 runs (40 on `main`, 7 on `maint/0.18`, #595's run 48342116028,
  run 48137305205 and the first evaluation's 46192151791).
  Medians are over runs where the whole suite ran (the UI cases and the emulator both).
  - `main`, the 10 latest full runs:
    17.1 min (13.9 to 20.9) to "All tests passed", 15.2 without the queue,
    125.5 runner minutes (115 to 139).
  - `maint/0.18`, its 3 full runs:
    20.2 min (18.4 to 23.4), 15.5 without the queue, 118 runner minutes.
  - #595's run (UI and emulator not needed): 8.0 min, armv6 last; 32 runner minutes.
- Jobs, median: the UI cases 11.4 to 13.6; the emulator 12.9 (15.9 on 11-28, the cause not shown);
  armv6 7.8; the Android app 6.8; Race 5.2; the Debian jobs 4.9 and 4.4;
  the build job 4.5 (3.9 on 11-28).
- Critical path: every test job waits only for "What to test",
  so the longest job decides.
  In 17 full runs the last job was a UI case 9 times, the emulator 5, macOS 3.
- Queueing: when `main` and `maint/0.18` are pushed within minutes,
  as upward merges do, jobs queue 4 to 12 min:
  1.9 min added to the median wall time, up to 8 in the worst run.
  A run alone queues under a minute.
  The repo is public, so runner minutes are not billed;
  the account's concurrency limit could not be read.
- The advice of 11-28 against today's numbers:
  - the Go modules' and esbuild's caches in the UI and emulator jobs:
    in effect already (setup-go's cache is restored in both;
    the UI bundle takes 4 s against 21 s on 11-28): drop, done;
  - building once: the tests would wait about 4.5 min for the build,
    5 to 6 runner minutes saved at most: drop, as before;
  - the Debian jobs installing the build job's packages:
    the wall time is unchanged, about 4 runner minutes saved on `main` only,
    and the build job does not run on pull requests or on `maint`,
    so two paths are needed: carry, for "test what ships", not for speed;
  - shards for the UI cases and the emulator's suite,
    the only lever that moves the wall time much:
    both together (the four UI cases twice, the emulator twice) take about 6 to 7 min off,
    either alone at most 1; armv6 then leads.
    Costs: about 6 % more runner minutes, 5 more jobs a run
    (more queueing on overlapping pushes), a second emulator boot,
    and changes to `ci.yml` and both `run.sh` files.
    The figures are arithmetic on measured step times; no run measured a shard.
- Wall time or runner minutes, the question left open then, is not decided here:
  - for the wall time, sharding both is the one big cut,
    and the overlap queue (2 min at the median) is worth a look first, since sharding deepens it;
  - for runner minutes, a run uses about 125, which cost nothing on a public repo,
    the Tested record already skips jobs that passed for the same code,
    and no lever left saves more than about 5 %.
- Re-running a failed job costs its own minutes:
  macOS 4 to 9 runner minutes; armv6 together with macOS 26.6; 6 to 19 min of wall time each.
  A whole re-run would cost 120 to 130 runner minutes and about 17 min.
  3 of the last 30 completed CI runs were re-run, all as failed jobs only:
  48200866947 (`main`, macOS), 48333249275 (`maint/0.18`, macOS)
  and the tag run of v0.18.0-alpha.1, 48332053039, with 6 attempts.
- Found on the way, not this plan's:
  the macOS job is in 3 of the 4 re-runs;
  it was cancelled at 15.2 and 17.0 min in 48333249275 and 48321613591
  (probably its timeout; the logs were not read)
  and queued 10 to 12 min in 3 of the last 12 full `main` runs.
  The tag run's last attempt failed three Release jobs:
  the apt repository, the Android app's publishing and the Homebrew formula;
  that is the release session's.

### For Block 8: the stop flake

`TestServeAnswersRequestInFlightAtStop` (`cmd/massimo/serve_stop_test.go`)
failed in the job "Platforms / macOS LaunchDaemon" of the CI run 48200866947
(`main`, the merge of v0.17.0-alpha.1; job 147952673242, attempt 1):
`no answer to the request in flight at the stop: unexpected EOF`, after 8.45 s.
The owner's rerun of the job passed.
In the macOS jobs of the last 120 CI runs (21, each as its last attempt)
18 passed, 2 were cancelled without running a test and 1 was still running;
the one failure is that first attempt, whose rerun passed.

What the test does:
it starts the built `massimo serve`, sends a `PUT /api/v1/settings` with its header and 8 bytes of its body,
sleeps 300 ms, sends SIGTERM, sleeps 500 ms, sends the rest of the body,
and reads an answer for up to 10 s (scaled).
The server is to answer, write the setting and its audit row, and exit.
`serveHTTP` (`internal/serve/tls.go`) shuts the HTTP server down
with a grace of 5 s, which a request still being answered may use.

What the failed run's log shows:
"server started" at 01:00:47.324, "server stopping" at 47.623
(the test's 300 ms), "store closed" at 55.690, 8.07 s later;
no "setting changed" line.
The 5 s grace and the other stop steps fit those 8 s only if the connection stayed active throughout.
`http.ReadResponse` returns "unexpected EOF" when the connection closed before any byte:
here, when the process exited.
So for the whole stop no answer was written.

Two causes fit, and the log tells them apart in neither direction:

- **The test's times are wall-clock guesses.**
  On a loaded runner the server may not have read the header after 300 ms,
  or may not have been stopping when the body came 500 ms after the signal:
  a connection not yet accepted when the listener closes is dropped,
  and a request whose body comes late is not a request in flight.
- **The handler was slow:**
  a write to the store (SQLite's sync on macOS) or the audit row took longer than the grace.
  That would be a defect of the product's stop on a slow disk, not of the test.

`serve_stop_windows_test.go` holds the same test for the Windows service,
with the same two sleeps (300 and 500 ms).
The other built-serve tests sleep only to wait for a log or a file (100 ms steps).

A candidate for a sign that the server holds the request,
in place of the first sleep: a request with `Expect: 100-continue`,
which Go's server answers with `100 Continue` when the handler first reads the body.
For the second sleep, the log's "server stopping", through the kit's `Watch.Await`.

### For Block 13: the overlap queue

From Block 7's finding:
when `main` and `maint/0.18` are pushed within minutes, as upward merges do,
jobs queue 4 to 12 min, 1.9 min at the median of the wall time and up to 8;
the macOS job queued 10 to 12 min in 3 of the last 12 full `main` runs.
A run alone queues under a minute.
The account's limit on jobs at once was not read.

**Finding (2026-12-09, D92-C):** the runs meet the free plan's 20 jobs at once.

- GitHub's page <https://docs.github.com/en/actions/reference/limits>
  gives an organization on the Free plan 20 jobs at once, 5 of them macOS at most;
  the Team plan 60.
- Over 1708 jobs, from 12-08 14:00 to 12-09 18:07:
  never more than 20 at once, 27 minutes at exactly 20, macOS never more than 2.
  Of 227 jobs that waited over 2 min, 207 had 18 to 20 jobs running as they started.
  That the limit holds them is inferred: GitHub gives no reason for a wait.
- In the seven overlapping runs of 12-09 between 14:15 and 15:30
  the queue added 3.0 to 7.9 min a run, 3.7 at the median.
- No free remedy is worth its cost:
  cancelling superseded runs of `main` and `maint` leaves commits untested
  and does nothing for a pair of them;
  an upward merge's tree is new, so the Tested record cannot skip it;
  trimming macOS changes nothing, its limit being never reached;
  pushing the branches apart by hand turns both green later;
  merging short jobs saves under a minute.
  Sharding would lengthen the queue.

### For Block 14: the race in the kit's test

`TestHeldRequest` (`internal/testkit/held_test.go`, new with #595)
failed on the armv6 job twice on 2026-12-09,
in the runs 48375711538 (`maint/0.18`, the merge of #595) and 48377784737 (#598):
"held before the handler read the body".
Go's server writes the `100 Continue` before the handler's first read returns,
so the client can see it before the handler has closed the channel,
which the test checks without waiting.
With 100 ms planted before that close the test fails 3 of 3;
waiting for the channel, it passes.
The helper is right, and its test is wrong.
The Go tests' other non-blocking checks of a channel
follow a call that returns only after the thing happened:
the pattern occurs once.

### For Block 16: the proxy that did not listen

`TestServePlainCubeNotReachedThenAdded` (`internal/serve/setup_test.go`)
failed in the Race job of the run 48381214137 (#598):
after 40 s the plain proxy was still not listening.
The test takes its proxy's port with `freeAddr`,
which closes the listener it found the port with;
another program can then take it,
and the server tries again after 1, 2, 4 s, doubling to 30 s.
That is the likely cause and it is not shown:
the server logs why it cannot listen, and the test discards the log.
The `server` package's own tests hold their ports (`ports_test.go`)
through `Options.proxyListen`, which `serve`'s tests cannot reach.

### For Block 19: the armv6 job's place

The job runs every package's tests, built for armv6, under QEMU on an Ubuntu runner,
on every change of the code.
`platforms.yml` holds the Windows and macOS jobs:
a pull request may pass without one that no runner took,
a test of `packaging` asks that of every job in that file,
and on a pull request they run only when their platform's code changes.
Moved there, the armv6 job would lose both its certainties.
No required check and no script reads its name.

### For Block 20: the trace's cost

The soak run of #599 (48381721363), with the trace on its first pass:
390-en took 79 min, where the tests of the night before took 27;
390-de 63 min, against 40;
1100-en and 1100-de were cancelled at the job's limit of 90 min,
at 68 % and 57 % of their first pass,
with 7 and 15 failed runs that no summary names,
and their traces were lost with them.
The local measurement, 39 % more on one file, did not show it.
`main` has the trace since the upward merge of 2026-12-09.

### For Block 21: the 50 ms

`TestSearchWaitsForALateAnswer` (`internal/cubelan/search_test.go`),
found by reading, by AP CommonPasswords in its sweep for #605, and not seen failing.
Its fake Cube answers `I` after `wait - 50 ms`, `wait` being 300 ms and not scaled,
so a goroutine 50 ms late misses the search.

### For Blocks 22 and 23: where the long jobs' time goes

Measured on the run 48403250069 (#607).
A UI case takes 12 to 14 min, 11 of them pytest
(665 s at 1100-en: 1051 tests in 4 workers, evenly spread);
`test_parts_guard.py` has 19 of the 20 slowest tests, 356 s of them.
The armv6 job takes 8 min, 7.4 of them `make test-armv6`,
where `internal/server` alone takes 6.6 and `internal/store`, beside it, 2.6.
The Android emulator takes 11.5 min, which a run that has it keeps.
The account runs 20 jobs at once (Block 13).
Whether GitHub's ARM runners run 32-bit programs, no document read says.

### For Blocks 24 to 26: after Block 23

**The notice.**
`test_a_kept_change_gives_way` (`tools/ui-test/test_sign_in_resend.py`, Block 18)
failed three times on 2026-12-09, each in a `same-page` case with "the notice: []":
#611's run 48418841943 (390-en), #609's run 48419851081 (1100-de)
and `main`'s run 48418728969 (1100-en), which it turned red.
By reading, not shown by a run:
the test takes the notice's lines as soon as `signed_in_again` returns,
which waits for `state.eventsOpen`,
and the page draws the notice only once `loadPreferences` has read the settings.

**A server's start.**
The Android emulator job of `maint/0.18`'s run 48416868418 failed
with "server a did not start (its port in use?)".
`servers_listening` (`tools/app-emulator/servers.sh`) gives a server 20 s;
the server's log shows it still migrating its new database when it was stopped.
`listening` in `tools/ui-test/run.sh` waits the same way, for 10 s.

**The proxy search.**
`TestDiscoverCutShortByAnotherProgramsSearch` (`internal/proxy/responder_test.go`)
sends another program's search about 100 ms into a wait of 600 ms that is not scaled.
Block 21's sweep found it; it has not been seen failing.

### For Block 5: the log, 2026-12-10

Read on the owner's server with five Cubes, reading only, nothing written.
It runs a build of `main` of 2026-12-09 that holds all three changes
(the first since 2026-12-08 03:01, the other two since 2026-12-09 03:01).
Since those times its log has no line of a device configuration's follow-up
and no line of a structure change,
so none of the three had an occasion to show.
The page sends nothing where a form is saved unchanged,
so the first change needs a write of its own through the API;
the second needs two writes timed into a re-read,
and the third a device removed, placed or moved.

### For Block 5: the write, 2026-12-10

On the owner's test Cube, behind a build of `main` of 2026-12-10
that holds all three changes,
the one WT of room 7 was sent, through the API,
the comfort temperature it held already.
The answer was `confirmed`.
15 s later the server's log had
"device configuration unchanged by the write, its follow-up ended":
the first change, observed.
What went over the air is not known.

### For Block 27: the machine without 32-bit

On 2026-12-10 `make test-armv6` failed five times,
each with "exec format error" for every test binary:
twice on #616 (run 48454226223)
and three times in a row on #624 (runs 48537186358 and 48539491422),
with the image and the Go version of the runs that passed.
The step after it, which runs under `qemu-arm`, passed.
Others report GitHub ARM machines whose processor runs no 32-bit programs
(posit-dev/commons issue 574, halide/Halide issue 9752).
That this is the cause here is inferred from the errors, not shown.

### For Block 28: the roles read twice

`test_pages_read_at_each_showing_what_they_read` failed once,
in #624's run 48537186358 (390-en), and passed its retry:
System settings read `roles` twice.
By reading, not shown by a run:
showing System settings starts the roles card's load (`loadRoles`)
and the user list's (`loadUsers`).
The user list reads the users, then the login providers,
then the roles for its role choice unless the page holds them
(`loadRolesForUsers`).
Where the card's read has not answered by then,
the roles are asked for again.

### For Block 29: what Block 28's sweep left alone

By reading, not shown by a run:

- `deviceDetail` (`app.js`) keeps a device's configuration once it has come;
  asked again before that, it asks the server again.
  A write empties what is kept,
  so a read begun before a write must not be taken after it.
- `loadTimeZone` (`app.js`) is meant to read a Cube's daylight-saving rules once.
  It notes `false` for a Cube without any, and for a read that failed,
  and the poll reads again whenever it finds that.
- My profile (`profile/send.ts`) reads the sign-in providers where it holds none,
  without looking whether another load is reading them.
  No ordinary way for two to overlap was found.

### For Block 30: a window that ends inside a test

`test_a_clock_off_asks_the_app_to_learn_the_clock_and_sends_once_more`
(`test_key_proof.py`, on `main` only)
failed in CI on #616 (run 48527356476, 390-en):
a request failed with no status and no code, where `401 clock_off` was expected.

The app on the phone signs for one window of 30 seconds,
and the page asks it again once that window has passed.
The test replaces the fake phone's answers with two whose window it works out once.
Where a window ends before its last request, the page refuses the old signature
("the app could not sign the request").
The page is right; the test is at fault.

Shown on 2026-12-10: with the page's clock moved on by 30 s before the second request,
the test fails with CI's message.

### For Block 31: two writes no test covers

By reading: after a write that changes a device,
the page forgets what it holds of it (`forgetDetails`, `app.js`),
so that a read begun before the write is neither kept nor shown.
Block 29's test, `test_a_configuration_read_before_a_write_is_not_kept`
(`test_shell_updates.py`), saves an offset in the room's configuration.
Two other writes have no test:

- a device's removal (`removeFromCube`, `src/rooms/send.ts`),
- the save of a virtual WT's settings
  (`VirtualSettings`, `src/rooms/Devices.tsx`).

## Implementation Plan

### Block 1: SoakRead

- **Status:** run 2026-12-09 (D87-A); the finding is in its Analysis,
  its fix is Block 15.
- **Goal:**
  each failure of a nightly soak on `main` that holds v1's Blocks 59 to 65 has a cause,
  or the soak passed.
- **Steps:**
  read the run's summary and artifacts;
  note which of the eight tests above it shows.
- **Result:**
  a finding; a fix is proposed as a block.

### Block 2: SeenOnce

- **Status:** run 2026-12-09 (D82-A); the finding is in its Analysis.
- **Goal:**
  each of the two failures has a cause, or is recorded as not reproduced.
- **Steps:**
  read the soak's artifact before it expires; read the test and the page;
  repeat the tests by name.
- **Result:**
  a finding; a fix is proposed as a block.

### Block 3: CardReopens

- **Status:** run 2026-12-09 (D82-A); the finding is in its Analysis.
- **Goal:**
  known whether a user can meet it.
- **Steps:**
  against the fake Cube, a settings change waiting and the session ended:
  try each way a card closes, the app's back gesture on the emulator included.
- **Result:**
  a finding, and fix or leave.

### Block 4: DejaVuRow

- **Status:** run 2026-12-09 (D82-A); the finding is in its Analysis.
- **Goal:**
  the case reproduced today and measured, with pictures.
- **Steps:**
  the two tests under the font configuration above, at 1100 px.
- **Result:**
  a finding, and fix or leave.

### Block 5: RealCube

- **Status:** done 2026-12-10 (D111-B, D114-A):
  v1's Block 58 observed on the owner's test Cube,
  its Blocks 59 and 62 not observed.
- **Goal:**
  the three changes observed on a real Cube, or recorded as not observed.
- **Steps:**
  search a running server's log first, which writes nothing; for a write,
  name the room and the Cube and ask the owner's go.
- **Result:**
  a finding.
  Nothing is said of what went over the air.

### Block 6: ExpectWaits

- **Status:** run 2026-12-09 (D82-A); the finding is in its Analysis.
- **Goal:**
  what moving the waits to `expect` would change and cost, region by region.
- **Result:**
  an analysis with a recommendation: a plan of its own, or not.

### Block 7: CiSpeed

- **Status:** run 2026-12-09 (D82-A); the finding is in its Analysis.
- **Goal:**
  the evaluation's numbers measured again,
  and what of its advice is worth doing.
- **Result:**
  an analysis with a recommendation.

### Block 8: StopInFlight

- **Status:** done: built 2026-12-09, #595, merged into `maint/0.18` the same day.
  The proof, 1200 runs before and 1200 after under load, saw no failure either way,
  so the cause of the macOS failure is not shown;
  the change stands on the race read from the code,
  and its logged times will show on the next failure where the time went.
  D86-A: the 100 ms sleep `TestServiceStopClosesTheStore` keeps is carried.
- **Goal:**
  `TestServeAnswersRequestInFlightAtStop` and its Windows twin
  leave no cause but the product's,
  and a failure of either says where the time went.
- **Steps:**
  1. Time first: the test logs, as it goes,
     when the header went, when the server held the request,
     when it signalled, when "server stopping" appeared,
     when the rest of the body went, when the answer or the EOF came.
     A failure prints them.
  2. Wait, do not sleep:
     the signal only once the server holds the request
     (the candidate above, or another sign the builder finds and checks),
     the rest of the body only once "server stopping" is in the log.
  3. One helper for the test and its Windows twin, in the kit,
     documented where the kit is, as the owner's rule asks.
     Read the other tests that wait for a state of the server by a fixed time;
     one that does gets the helper too.
  4. Prove it under load, at nice 10, bounded, the jobs stopped at the end:
     the test at least 200 times before the change and after it,
     with the times logged.
     Before, a failure shows the cause; none is said so.
     After, none fails.
     Where it does not fail before, the change stands on the race read from the code,
     and the times are for the next failure.
  5. A run that shows the answer coming after the 5 s grace is a finding:
     the grace or the handler is proposed as a decision, not changed here.
- **Result:**
  a pull request into `maint/0.18`, for the owner to merge,
  with the finding in its text; no CHANGELOG bullet (tests only).

### Block 9: ThrowingWaits

- **Status:** done: merged 2026-12-09, #599 into `maint/0.18`;
  its CI was red by Block 14's race alone, which its branch did not have yet.
  An element planted 1 s late: the old wait failed 3 of 3, the new one passed 3 of 3.
- **Goal:**
  a wait whose expression throws, because its element is not there yet,
  waits on, and says the last error when it gives up.
- **Steps:**
  1. `wait_until` treats an error of `page.evaluate` as "not yet", as `settled` does.
     Where the time runs out and the last try threw, it fails with that error;
     where the last try returned false, it returns false, as now.
  2. The kit's other waits that evaluate in a loop get the same
     (the owner's rule on patterns);
     a test that relies on a throw failing at once is found and named.
  3. Proof: an element planted 1 s late, where the old wait fails and the new passes,
     3 runs at 1100-de; a wait that never succeeds fails with the JavaScript error.
  4. `docs/ui-testing.md` says it.
- **Result:**
  one commit, tests only, no CHANGELOG bullet; with Block 10 in one pull request.

### Block 10: SoakFirstTrace

- **Status:** merged 2026-12-09, #599, and taken off again by Block 20 (D100-A):
  it keeps the trace, as a planted failure showed,
  and makes the soak about three times slower (Analysis, "For Block 20").
- **Goal:**
  a test that fails in the soak's first pass leaves a trace,
  though its retry passes.
- **Steps:**
  1. The first pass records a trace and keeps it for a failed test only;
     the artifacts hold it.
  2. The CI of a pull request stays as it is.
  3. Proof: a planted failure, run as the soak runs it, leaves its trace;
     a soak run of the pull request shows the artifacts still come.
- **Result:**
  one commit, no CHANGELOG bullet, in Block 9's pull request.

### Block 11: HeldChangeKept

- **Status:** done: merged 2026-12-09, #601 into `maint/0.18`, CI green.
  It also mends the sign-in on the same page,
  where the server's value won over the held one;
  and at another user's sign-in the browser forgets the settings of the one who left.
  The storage holds settings, colour schemes, notification rules and the user's name,
  nothing secret.
  Block 18 changes what is kept and for how long.
- **Goal:**
  a settings change the sign-in card holds is not lost
  when the user leaves the page: a reload, a closed tab,
  Android's Back, the app's Cancel.
- **Steps:**
  1. Reproduce it first in a UI test: reload with the card open,
     on a server that holds the user's settings;
     today the old value shows after the sign-in.
  2. Leaving the page with changes held keeps them in the browser's storage,
     with whose they are.
     The same user's next sign-in sends them, as a sign-in on the same page does;
     another user's sign-in drops them; once taken, they are gone from the storage.
  3. Waiting notification rules are held the same way:
     they are kept the same way,
     or, where that would put a secret into the storage or cannot be done safely,
     the page says they were not sent.
  4. A change the server refused and the page called "not sent" is never sent later.
  5. The documents that describe the card's holding say it;
     a CHANGELOG bullet under Fixed.
- **Result:**
  one commit in the product's pull request.

### Block 12: RowFitsAnyFont

- **Status:** done: merged 2026-12-09, #601.
  In DejaVu the two tests failed 4 of 4 before and passed 12 of 12 after,
  and 8 of 8 in Noto; no screenshot of the documents changes.
- **Goal:**
  at 1100 px the device row and the holiday label fit in DejaVu as in Noto.
- **Steps:**
  1. An aged cell without an icon gets no fourth track (the check's lever A).
  2. In expert mode the exact time sets the cell's width:
     in a tight row it wraps or gets smaller.
     The 16 px between the columns stay.
  3. The holiday label may wrap or shrink inside the mode group,
     so the tile's tools stay level with AUTO.
  4. Proof: the two tests under the DejaVu `FONTCONFIG_FILE`, 1100-de and 1100-en,
     3 runs each, pass; they pass in Noto at 390 and 1100;
     pictures before and after.
  5. A screenshot of the documents that shows a changed row is taken again.
- **Result:**
  one commit in the product's pull request, a CHANGELOG bullet under Fixed.

### Block 13: QueueOverlap

- **Status:** run 2026-12-09 (D92-C); the finding is in its Analysis.
  D95-A: the queue is left as it is.
- **Goal:**
  known why jobs queue when two branches are pushed together,
  and what would end it, at what cost.
- **Steps:**
  read `ci.yml`'s jobs, runners and concurrency settings;
  measure the runs that queued, job by job;
  read GitHub's documented limits on jobs at once;
  weigh each remedy with its saving and its risk.
  Read-only: nothing in CI changes.
- **Result:**
  an analysis with a recommendation.

### Block 14: HeldTestWaits

- **Status:** done: merged 2026-12-09, #600, CI green, the armv6 job included.
  With the 100 ms planted the old test failed 3 of 3 and the new one passed 3 of 3.
- **Goal:**
  `TestHeldRequest` passes however late the handler's goroutine runs.
- **Steps:**
  wait for the handler's read with the kit's `Eventually`,
  in place of the check that does not wait.
  Proof: 100 ms planted before the handler closes its channel;
  the old test fails, the new one passes, 3 runs each.
- **Result:**
  one commit, tests only, no CHANGELOG bullet;
  with Block 15 in one pull request into `maint/0.18`.

### Block 15: LogCountHeld

- **Status:** done: merged 2026-12-09, #600.
  With the plant the old test failed 3 of 3 and the new one passed 3 of 3,
  and the test passed in each of the four cases.
- **Goal:**
  `test_log_filters` does not fail when the server sends a line of its own
  while the test counts.
- **Steps:**
  the counted part runs inside `held_stream(page)`, the kit's helper for this.
  The helper's documents name the second source they lack:
  the structure check's line, two minutes after a pairing or a removal,
  and a list of a full page, which a live line lifts.
  Proof: the plant of Block 1's finding, old against new, 3 runs at 1100-de;
  the test in the four cases.
- **Result:**
  one commit, tests and documents, no CHANGELOG bullet, in Block 14's pull request.

### Block 16: ProxyPortHeld

- **Status:** done: merged 2026-12-09, #604, CI green.
  With another listener planted on the port the old test failed 6 of 6 and said nothing,
  the new one passed 6 of 6. The holder is `testkit.Ports`, the log `testkit.FailureLog`.
- **Goal:**
  no proxy test of `serve` can lose its port to another program,
  and a wait on the server that fails says what the server logged.
- **Steps:**
  1. A failure shows the server's log: the tests' shared start of a server
     keeps it with the kit's `LogWatch`, or what the kit has for it,
     and prints it when the test fails (D96-A).
  2. The holder of ports in the `server` package's `ports_test.go`
     moves into the kit, documented where the kit is, as the owner's rule asks;
     `server.Options` takes the proxies' listen from outside the package (D96-B).
  3. Every test of `internal/serve` that picks its proxy's port with `freeAddr`
     holds it instead; one that cannot, because the server it starts
     takes no such option, says why.
  4. Proof: another listener planted on the port between its choice and the
     proxy's listen; the old test fails and prints nothing of why,
     the new one passes, 3 runs each.
- **Result:**
  commits of tests and of the one option, no CHANGELOG bullet;
  with Block 17 in one pull request into `maint/0.18`.

### Block 17: SchemeKeptTest

- **Status:** done: merged 2026-12-09, #604.
  With the kept schemes dropped by a plant it failed 3 of 3, on the tree it passed.
- **Goal:**
  a colour scheme changed just before the page is left is shown to be sent.
- **Steps:**
  a test beside Block 11's in `test_sign_in_resend.py`:
  a scheme changed with the sign-in card holding it, the page reloaded,
  the same user signed in, and the server then holds the changed scheme.
  It asserts what the server and the page show,
  not the form of what the browser keeps, which Block 18 changes.
  Proof: it fails where the kept schemes are not taken, planted, and passes,
  3 runs at 1100-de; once in each of the four cases.
- **Result:**
  one commit, tests only, no CHANGELOG bullet, in Block 16's pull request.

### Block 18: KeptChangeAges

- **Status:** done: merged 2026-12-09, #606, CI green.
  Its new test failed 12 of 12 on the page before.
  The notice's texts are in all six languages;
  in German its numbers keep a decimal point.
- **Goal:**
  what the sign-in card holds never overwrites a value set after it,
  nor is sent more than 12 hours after it was made,
  and the user is told of each change not applied.
- **Steps:**
  1. With each held change the page keeps the value it replaced
     and the time it was made: each setting, each colour scheme,
     each notification rule.
  2. At the same user's next sign-in, on the same page or a new one:
     a change more than 12 hours old is dropped;
     one whose setting the server holds neither with the replaced value
     nor with the new one is superseded;
     the others are sent, and a change the server holds already is passed over.
     Of the notification rules only the changed ones go over the server's,
     not the whole set.
  3. A notice at the top of every page, like the failed sign-ins'
     (`signin/FailedSignIns.tsx`), lists each change not applied:
     what it was, and whether it was superseded
     or dropped as more than 12 hours old.
     It stays until its Hide, a reload included, and goes at a sign-out.
     Its texts are in English and German.
  4. Another user's sign-in drops the changes without a notice.
     Nothing secret goes into the browser's storage.
  5. Tests of each way, with the page's clock moved for the 12 hours;
     `docs/ui.md`; a CHANGELOG bullet under Fixed.
- **Result:**
  one `fix(ui…)` commit in a pull request of its own into `maint/0.18`,
  with pictures of the notice.

### Block 19: ArmJobName

- **Status:** done: merged 2026-12-09, #607; Block 23 renamed the job again.
- **Goal:**
  CI's job on 32-bit ARM is named `armv6 (QEMU)`.
- **Steps:**
  the job's `name:` in `ci.yml`, and every document and comment that names it.
  Its id, its cache and where it runs stay.
- **Result:**
  one `ci(…)` commit, no CHANGELOG bullet;
  with Block 20 in one pull request into `maint/0.18`.

### Block 20: SoakTraceOff

- **Status:** done: merged 2026-12-09, #607;
  its soak run passed in all four cases.
- **Goal:**
  the soak is as fast as before Block 10.
- **Steps:**
  take Block 10's commit back: the flag in `ui-soak.yml` and what its comments
  and documents say of it. A versioned document goes forward, not back.
  Block 9, the other commit of #599, stays.
  Proof: the pull request's own soak run, whose four jobs end within their limit.
- **Result:**
  one commit, no CHANGELOG bullet, in Block 19's pull request.
  The session then merges `maint/0.18` up into `main`,
  where the nightly soak runs.

### Block 21: LateCubeWaits

- **Status:** done: merged 2026-12-09, #610, CI green.
  With 100 ms planted the old test failed 3 of 3 and the new one passed;
  with the search's extra second taken out the new one fails.
  The sweep found no other test like it; the nearest is Block 26's.
- **Goal:**
  `TestSearchWaitsForALateAnswer` passes however late its fake Cube runs,
  and still shows that what comes after the wait is had.
- **Steps:**
  the fake Cube's timing leaves the search no margin of 50 ms;
  a sweep for other tests that sleep to just before a window ends,
  and a helper in the kit where there is more than one.
  Proof: 100 ms planted before the answer;
  the old test fails, the new one passes, 3 runs each.
- **Result:**
  one `test(…)` commit, no CHANGELOG bullet,
  in a pull request of its own into `maint/0.18`.

### Block 22: UiHalves

- **Status:** done: merged 2026-12-09, #611.
  A case's two jobs took 5.6 to 8.2 min each (before, 10 to 14),
  and `test_halves.py` holds every test in exactly one half.
  A pull request's run has 33 jobs, 4 more than before.
- **Goal:**
  a UI case's job takes about half as long.
- **Steps:**
  1. Each of the four cases runs as two jobs, each with half of the tests,
     split so that both take about as long.
  2. Every test runs in exactly one half, which a test holds.
  3. What knows the jobs by name or number follows:
     "All tests passed", the record of what passed for the same code,
     the artifacts' names. `make ui-test` runs everything, as now.
  4. Proof: the pull request's run, with as many tests in the two halves together
     as a case had, and the jobs' times.
- **Result:**
  one `ci(…)` commit, no CHANGELOG bullet; with Block 23 in one pull request.

### Block 23: ArmFaster

- **Status:** done: merged 2026-12-09, #611.
  GitHub's ARM runners run the tests as they are: 2.5 min (before, 8 to 10).
  A short run under `qemu-arm -cpu arm1176` stays,
  of `internal/certs`, `internal/testkit/storekit` and `internal/protocol/cube`.
  The job is named `armv6 (ARM runner)`.
- **Goal:**
  the armv6 job takes half as long, or less.
- **Steps:**
  1. A trial on `ubuntu-24.04-arm`: the tests built for `GOARM=6`
     and run without QEMU.
  2. Where that works and is faster, the job moves there,
     keeping a short run under `qemu-arm -cpu arm1176`.
  3. Where it does not, two jobs:
     `internal/server` in one, every other package in the other.
- **Result:**
  one `ci(…)` commit with the trial's finding in its text,
  no CHANGELOG bullet, in Block 22's pull request.

### Block 24: KeptNoticeAwaited

- **Status:** done: merged 2026-12-10, #613, CI green.
  The cause shown: with the settings' read held back,
  the old test failed 3 of 3 in both same-page cases with "the notice: []".
  The wait is `started_again` of the kit.
- **Goal:**
  `test_a_kept_change_gives_way` reads the notice once the page has drawn it,
  however late that is.
- **Steps:**
  1. The cause shown first:
     with the settings' read after the sign-in held back,
     the test fails with "the notice: []" as in CI.
     Where the page itself is at fault, the block stops and says so.
  2. A sweep for other tests that read, right after a sign-in,
     what only the sign-in's reads bring;
     where there is more than one, the wait is a helper they all take.
  3. Proof: the read held back, the old test fails and the new one passes,
     3 runs each.
- **Result:**
  one `test(ui-test)` commit, no CHANGELOG bullet.

### Block 25: ServerStartWaits

- **Status:** done: merged 2026-12-10, #613.
  `workdir_until` waits as long as the program runs, 120 s at most,
  in the UI suite's, the emulator suite's and the store fixture's scripts.
  The last, `tools/store-fixture/make.sh`, was run on 2026-12-10
  into a scratch directory: exit 0.
- **Goal:**
  a test server that is slow to start does not fail the run,
  and one that has died fails it at once.
- **Steps:**
  1. `servers_listening` and `listening` wait as long as the program runs,
     up to two minutes, fail at once where it has exited,
     and show its log as now.
  2. A sweep for other scripts that wait so; one helper where they can share it.
  3. Proof with a stand-in program: one that is late by more than the old wait
     passes, one that exits fails at once,
     and one that stays silent fails at the limit.
- **Result:**
  one `test(…)` commit, no CHANGELOG bullet.

### Block 26: ProxySearchScaled

- **Status:** done: merged 2026-12-10, #613.
- **Goal:**
  `TestDiscoverCutShortByAnotherProgramsSearch` has more time on a slow runner.
- **Steps:**
  its search waits `testkit.Scale(600*time.Millisecond)`;
  the test run by name, 3 times, at scale 1 and 4.
- **Result:**
  one `test(proxy)` commit, no CHANGELOG bullet.

### Block 27: ArmFallback

- **Status:** done: merged 2026-12-10, #625.
  `packaging/arm32-probe.sh` tries the machine.
  With the emulation forced once in CI the job passed in 8 min 10 s,
  against 1 min 57 s on the machine itself.
  No machine that really runs no 32-bit programs has taken the job since.
- **Goal:**
  the armv6 job passes on a machine that runs no 32-bit programs,
  and is as fast as now on one that does.
- **Steps:**
  1. Before the tests, the job tries a small program built for `GOARM=6`.
  2. Where it runs, the tests run as now.
     Where it does not, they all run under `qemu-arm`,
     with the longer waits `make test-armv6` gives an emulated run.
     The job says which of the two it did.
  3. A sweep for other jobs that run 32-bit ARM programs on an ARM machine;
     where there is more than one, they take the same check.
  4. Proof: a run of the job with the emulation forced, green, its time recorded.
- **Result:**
  one `ci(…)` commit, no CHANGELOG bullet,
  in a pull request of its own into `maint/0.18`.

### Block 28: RolesReadOnce

- **Status:** done: merged 2026-12-10, #626.
  The cause shown: the new tests failed 16 of 16 on the page before.
  The kinds of server backup target and a Cube's devices had the same fault;
  they take the same helper, `sharedReader` (`shared/burst.ts`).
- **Goal:**
  showing System settings reads the roles once,
  whichever of its reads is answered first.
- **Steps:**
  1. The cause shown first:
     with the roles' read held back until the user list's reads are answered,
     the page reads the roles twice.
     Where it does not, the block stops and says so.
  2. The user list takes the roles' read that is under way.
  3. A sweep of the page for other loads that ask for what another is reading;
     where there is more than one, they share a helper.
  4. A test with the read held back: it fails before and passes after.
- **Result:**
  one `fix(ui)` commit, no CHANGELOG bullet,
  as nothing a user sees changes,
  in a pull request of its own into `maint/0.18`.

### Block 29: LastDoubleReads

- **Status:** done: merged 2026-12-10, #628.
  All three could be made to ask twice,
  and a configuration read before a write was shown after it.
- **Goal:**
  the page asks once for a device's configuration, a Cube's time zone
  and the sign-in providers, however its loads overlap,
  and never shows a configuration read before a write.
- **Steps:**
  1. Each shown first by a test with the read held back.
     One that cannot be made to ask twice is left as it is,
     and the block says so.
  2. They take `sharedReader`; where it lacks something,
     such as forgetting the read under way at a write, it is extended.
  3. A Cube without daylight-saving rules is asked for them once,
     not at every poll; a read that failed is made again.
  4. The tests extend Block 28's and take the kit's helpers.
- **Result:**
  one `fix(ui)` commit, in a pull request of its own into `maint/0.18`;
  a CHANGELOG bullet only where a user can see the difference.

### Block 30: ProofWindowHeld

- **Status:** done: merged 2026-12-10, #635, into `main`.
  With the page's clock moved on by 30 s,
  the old test failed with CI's message and the new one passes.
- **Goal:**
  no end of a 30-second window can fail the test.
- **Steps:**
  1. The cause shown first: the page's clock moved on past a window's end
     fails the test with CI's message.
  2. The fake phone takes new answers while the page runs,
     so that a test need not write its own in the fake's place;
     it works their window out at each call, as it does already.
  3. The kit gets a helper for that,
     and one that holds the page's clock inside a window.
  4. A sweep for other tests with a window of their own:
     each takes the helpers.
  5. The move of the clock of step 1 then passes.
- **Result:**
  one `test(ui-test)` commit, no CHANGELOG bullet,
  in a pull request into `main`.

### Block 31: LateWriteTests

- **Status:** not built.
- **Goal:**
  a test fails where either write keeps what was read before it.
- **Steps:**
  1. Block 29's test gets the two writes as further cases:
     the read held back, the write made,
     the old answer given before the new one or after it.
  2. Proof for each: with its `forgetDetails` call taken out the test fails,
     with it back it passes.
  3. Where a test shows the page wrong, the page is fixed.
- **Result:**
  one `test(ui-test)` commit, no CHANGELOG bullet,
  in a pull request into `maint/0.18` that ends with the plan's retirement.

## Proposed commit message

This revision: `chore(aps): +SteadyTests v2.14`, into `maint/0.18` with Block 31.

## Change History

- v2.14 (2026-12-10): adds Block 31 on the owner's "D121-B",
  with the plan's retirement in its pull request
  ("EXEC retire as the last commit on that branch"),
  records Block 30 as merged (#635),
  and says how `tools/store-fixture/make.sh` of Block 25 was run.

- v2.13 (2026-12-10): adds Block 30 on the owner's "Yes, fix it" (D119-A),
  records Block 29 as merged (#628)
  and its upward merge as pushed straight to `main` (D120-A).

- v2.12 (2026-12-10): adds Block 29 on the owner's "Fix the three" (D118-B)
  and records Blocks 27 and 28 as merged (#625, #626).

- v2.11 (2026-12-10): adds Blocks 27 and 28 on the owner's "Yes, build both"
  (D116-A, D117-A),
  and records the store fixture's script of Block 25 as run.

- v2.10 (2026-12-10): records D114-A and Block 5 as done:
  one write on the owner's test Cube showed the first of its three changes.

- v2.9 (2026-12-10): records D110-A, D111-B, D112 and D113-A on the owner's
  "EXEC++", Blocks 24 to 26 as merged (#613),
  and Block 5 as far as the log shows it.
  The stop test's pause (D86-A) goes to ANALYSIS LeftOpen v8.

- v2.8 (2026-12-10): adds Blocks 24 to 26 on the owner's "EXEC as recommended"
  (D104-C, D105-A, D106-A),
  and records Blocks 19 to 23 as merged (#607, #610, #611).

- v2.7 (2026-12-09): adds Blocks 21 to 23 on the owner's "EXEC as recommended"
  (D101-A, D102-A, D103-A),
  and records Blocks 16 to 18 as merged (#604, #606) and 19 and 20 as open (#607).

- v2.6 (2026-12-09): adds Blocks 19 and 20 on the owner's
  "EXEC D99-B D100-A two commits, one PR",
  and records Block 9 as done and what Block 10's trace costs.

- v2.5 (2026-12-09): adds Blocks 16 to 18 on the owner's
  "D96-A+B D97-A D98: EVAL C …" and "EXEC D98-C"
  (D96-A+B, D97-A, D98-C),
  and records Blocks 9 to 12, 14 and 15 as merged (#599, #600, #601).

- v2.4 (2026-12-09): adds Blocks 14 and 15
  on the owner's "D94-A but can we use an existing helper? EXEC as recommended"
  (D93-A, D94-A, D95-A);
  records the findings of Block 1 (a test's fault) and Block 13 (the queue, left).

- v2.3 (2026-12-09): adds Blocks 9 to 13 on the owner's
  "D90-B D91-B D92-C PLAN++ rest A":
  Blocks 9 and 10 (D88-A, D89-A), Block 11 (D90-B), Block 12 (D91-B),
  Block 13 (D92-C), and runs Block 1 (D87-A).
  Block 8 is marked done, merged as #595.

- v2.2 (2026-12-09): records the findings of Blocks 2, 3, 4, 6 and 7,
  run on the owner's "EXEC D82-A" by three sub-agents from `origin/main`:
  nothing committed, nothing pushed, no load planted, nothing sent to a Cube.
  It records D86-A ("D86 as recommended"),
  and Block 8's status (#595 open, CI green).
  Blocks 1 and 5 are marked not run.
  The changes the findings propose are not blocks yet.

- v2.1 (2026-12-09): adds Block 8, StopInFlight, on the owner's "PLAN++ D85-A":
  the macOS flake `TestServeAnswersRequestInFlightAtStop`, to be built now.
  It drops "Open from v1", done: v1's Block 65 is merged,
  into `maint/0.17` (#589) and up into `main` (#591).
  It moves this revision's home from `maint/0.17` to `maint/0.18`,
  where 0.18's fixes go since its freeze.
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
