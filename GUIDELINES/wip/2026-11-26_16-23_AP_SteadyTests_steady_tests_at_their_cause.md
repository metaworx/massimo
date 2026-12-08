# AP SteadyTests v1.17: Steady tests at their cause

## TL;DR

Flaky tests fixed at their cause, a pattern at a time:
each fix is a kit helper, documented, which every test with the pattern uses,
and a guard keeps the pattern closed
(`wip/2026-11-26_14-29_ANALYSIS_SteadyTests_steady_tests.md`,
`wip/2026-11-27_13-12_ANALYSIS_SteadyTests_eval_and_soak.md`).
v1.0's nine blocks carried AccessEnds' nine flakes;
v1.1 added five for what the run, the soak and other sessions found;
v1.2 added seven for the flakes of 2026-11-28 and the page defects behind them;
v1.3 added five for what v1.2's run found outside it;
v1.4 added a Windows test's child that outlived its window;
v1.5 added five for the load flakes of 2026-11-29 and AP ServerLimits' two;
v1.6 added eleven for the open points of v1.5's completion gate;
v1.7 added one: local test runs give way to the owner's normal work;
v1.8 added three for the open points of v1.7's completion gate;
v1.9 adds three for what the soak and another session found since;
v1.10 adds three for the open points of v1.9's completion gate;
v1.11 adds two for what v1.10 and its upward merge left;
v1.12 adds three: for the soak's two failures,
and for the re-reads after a write that changes nothing;
v1.13 adds two for the open points of v1.12's completion gate;
v1.14 adds two for those of v1.13's;
v1.15 adds one for the page's side of the log test's cause;
v1.16 adds one for that cause's root, in the sign-in;
v1.17 adds one for a flake and a missing test found before retiring.

- fixed windows → the fake's apply held, `UI_TEST_SCALE`, a write made due
  by the test, timed UI states held
- waits on the wrong moment → one wait for the page's reads, several boxes
  read at once, waits for the request itself
- the server's own traffic and earlier tests' leftovers → a known Cube and a
  server left as found, per test file; no poll in UI runs
- a pattern found → a helper in the kit, with its page in the tests' front page
- flakes → found by a nightly soak; Gradle's 429 → a cache
- a room check skipped → the rig waits for the server's own reasons
- the host's network change → the guard's, not the page's
- a refused change → taken back (settings, #498; schemes); two page races
- a product timer inside a slow test → set by the test; one change per field;
  `make test` without the checkout's `.env`; the emulator's first boot measured;
  a child process that lives until the test lets it go
- a wait at scale 1 on a loaded host → the kit's scale follows the load;
  a command still counted after its result → the queue clears it first;
  a fixed queue hold → a hold the test lets go; a page timer in a count → held
- the UI suite's scale → the load's, CI at 1; a copied helper → the kit's;
  a bound on the clock → between the test's own moments; a precondition a
  test does not set → set by it; a poll that hides a connection's end → ended
  with it; the emulator's loose ends measured first
- a local test run at the normal priority → at nice 10
- a lost fingerprint enrollment passed → fails every run;
  a literal UI wait → a scaled kit wait, the rest counted;
  `internal/push/pushtest/` leaves the shipped paths
- a 50 ms reply wait on a live connection → a kit value for it;
  the restore dialog's soak failures → their cause;
  a switch pressed before its setting is read → disabled until then
- a log test that takes another test's line → its own lines;
  a settings form drawn after a poll → investigated, then fixed;
  an unguarded test-only package and two unscaled test windows → guarded, scaled
- two outdated texts about the emulator's image, and a held write that the
  kit's cleanup cannot abort → corrected, the write's route kept
- two tests that the soak failed → fixed at their cause;
  a write that changes nothing → followed no longer than needed
- a re-read counted for a write that came during it → left to that write;
  lines the guidelines check warns of → broken anew
- a log test that failed once → its cause found, then fixed;
  a room checked while its change is still read back → left out until the end
- a log opened before who is in is known → its who choice comes once it is
- a sign-in card that closes before who is in is read → read first
- a held route answering after the test's cleanup → the kit lets it go

### Blocks

1. WrongWaits: items 4, 5 and 6 wait for what they check
2. HoldApply: the fake Cube holds its apply; items 1, 2, 3; three tests of the same race
3. UiScale: `UI_TEST_SCALE` in the kit's waits; the page's start (items 7, 8)
4. PageReads: one wait for a page whose reads all answered; the idioms' guard
5. KnownCube: the fake reset between test files; `serve -poll 0`; UI runs without the poll
6. StateGuard: no test file writes `state.<field>` outside a shrinking list
7. FakeCommands: the fake applies or names every command the server builds
8. NightlySoak: a nightly UI run, each test three times, shuffled
9. GradleCache: a Gradle cache in the Android and emulator jobs
10. FrontPage: one page for every suite; the authors' rule; the kit by pattern
11. ServerLeftovers: a test file leaves the server as it found it (the soak's A, B, D)
12. GoWindows: the Go tests' windows set by the test, the fake's silent lines
13. UiMoments: timed UI states held, several boxes read at once, waits for the request
14. AgedCell: a reading's age does not widen its cell; the test pins it
15. RoomChecksReady: the room checks' reasons to skip, one function the rig waits on
16. AppPageKit: `ConnectPageTest` takes `Page.kt`'s waits
17. DiscoveryReconnect: the moved Cube's wait can hold, as long as a loaded host needs
18. HostNoise: the guard tells the host's network change from the page's errors
19. RefusedSchemes: a refused colour scheme goes back, as a refused setting does
20. TicketSwitch: a Cube switch drops the ticket asked for the other Cube
21. LatePairingRead: a pairing read older than a join's event keeps the joined device
22. FollowUpWindow: a test that counts lines sets the follow-up's re-reads
23. OneChange: a field typed and committed once, through a kit helper
24. TestEnv: `make test` runs without the checkout's `.env`, as `make race` does
25. AppClock: the app's unit tests bound no wall-clock time
26. EmulatorBoot: the emulator's first boot measured, then fixed where it waits
27. HeldChild: a test's child process lives until the test lets it go
28. ScaleByLoad: the kit's scale follows the host's load where none is set
29. QueueDone: the queue stops counting a command before it hands out its result
30. HeldHold: a queue hold the test lets go, beside the fake's held apply
31. LoadFound: four tests that failed under load, investigated, then fixed by pattern
32. PageTimers: a page's own timers held while a test counts; a held request let go
33. LoadScaleUi: the UI suite's scale follows the load; CI's scales set to 1
34. ClientReady: one kit helper where four packages copy `ready()`
35. DeadlineBounds: a deadline checked between the test's own moments
36. ExpiryProof: a refused ticket cannot pass by having expired
37. OwnPreconditions: a test sets the window's times and the poll it depends on
38. KitCopies: local `let_go` copies become the kit's `released`; dead code goes
39. GuardGap: the fill-then-change guard sees a pair with statements between
40. FakeProtocol: the fake clears flags at `r:`; `c:` built; six builders tested
41. KitNotShipped: `internal/testkit` leaves the shipped paths
42. PollEndsWithConnection: a pending poll ends when its connection does
43. EmulatorLooseEnds: SystemUI's kills, the CPUs, the radio's log, two failures
44. NiceLocal: local test runs at nice 10; CI and the emulator at normal priority
45. EnrollStrict: a fingerprint enrollment that did not run fails every run
46. ScaledWaits: the UI tests' literal waits scaled by the kit; the rest counted
47. PushKitNotShipped: `internal/push/pushtest/` leaves the shipped paths
48. LiveReplies: a test connection that must stay up waits longer than 50 ms
49. RestorePlan: the restore dialog's test fails in the soak no more
50. SwitchesAfterValue: no switch can be pressed before its setting is read
51. LogOwnLine: the log's tests hold their own lines, not the server's newest
52. VwtDraws: the virtual WT settings test fails by a late drawing no more
53. GuardAndScale: `pushtest`'s imports guarded; two test windows scaled
54. EmulatorTexts: the emulator's two texts say which image their figures are of
55. HeldWriteKept: a held write's route is kept, so the cleanup aborts it
56. ReadBeforeFixed: a test waits for a setting's read, not for "disabled"
57. IconSigns: the icon choice's test fails by its cause no more
58. UnchangedWrite: a write that changes nothing is not re-read five times
59. NewerWrite: a write during its device's re-read keeps all its re-reads
60. LineBreaks: the lines the guidelines check warns of, broken anew
61. WhoChoice: the log's who choice test fails by its cause no more
62. WatchKept: a change stays on the read-back list while it is checked
63. LogWhoFollows: the log's who choice comes once who is in is known
64. SignInReadsFirst: the sign-in card closes once who is in is read
65. HoldLetsGo: the kit's held route lets a late request go

## Discussion

### What is decided

The owner, 2026-11-26, `PLAN++` on the TL;DR gate of the same day:

- **D1-A.** All nine blocks, the list's fixes first, then the guards.
- **D2-A.** The list of the session "UI refactor" was sorted by class
  before the plan; done.
- **D3-A.** Playwright's `expect` for new waits is settled in a later plan,
  which moves the regions onto `Reads` and `expect`; this plan adds guards.
- **D4-A.** The UI run goes without the server's 10 s poll;
  the tests that need a device list read ask for it.
  `serve -poll 0` means never, a product change with its fragment.
- **D5-A.** Two pull requests: Blocks 1, 2, 3 and 9, then Blocks 4 to 8.
  Block 7 waits for AP FakeGroup's pull request,
  and goes into the second one, or a third, whichever is open then.

The owner, 2026-11-27, `PLAN+` on the checkpoint gate of the same day,
every decision not answered taking its recommended option:

- **The authors' rule** (the owner's words): local individual fixes do not
  go on where there is a pattern; a test's author evaluates using a helper
  and documents it, so that other tests reuse it.
  Each block of v1.1 begins with a sweep for its pattern's other places;
  its fix is a kit helper, documented, which every place found takes;
  a local fix stays only where the sweep finds the pattern once,
  and its commit says so.
- **D6-A.** Block 10: `docs/testing.md` becomes the front page of every suite,
  and `docs/ui-testing.md` opens with its kit, the runner comparison moved
  to its end.
- **D7-A.** The findings outside v1.0's blocks become Blocks 10 to 14.
- **D8-A.** Block 11 goes into #473 before its merge,
  so that the soak's first night says something.
- **D9-A.** Blocks 12 to 14 go into `maint/0.17` and are merged upward:
  the release line runs the same tests, and Block 14 fixes a defect of 0.17.

Open, for the plan gate of v1.1:

- **D10.** Where the authors' rule is written:
  - **A (recommended).** A sentence in the contract's "Tests"
    (`GUIDELINES/project/_CONTRACT.md`, inlined into `AGENTS.md`),
    every agent's first reading, and the rule with the kit's helpers by
    pattern in `docs/testing.md`.
  - **B.** In `docs/testing.md` only.
- **D11.** What Block 11's check does with a file that leaves the server
  otherwise than it found it:
  - **A (recommended).** It fails that file, naming what it left,
    as Block 5's check of pending writes does;
    what no API can undo (log lines) is listed with its reason.
  - **B.** It warns in the log and fails nothing.

The owner, 2026-11-27 and 2026-11-28, recorded in the NOTEs
"NOTE SteadyTests v1.1: the gate's decisions" and
"NOTE SteadyTests v1.1: the refused change and block 7":
D10-A, D11-A, D14-A (#498, merged into `maint/0.17`), D15-A (Block 7 on #473),
and D16 for planning.

The owner, 2026-11-28, `PLAN++` for v1.2 with D19-B and D20-A,
D17 and D18 taking their recommended options:

- **D16-A.** The flakes from AP MobileApp's and AP ErrorCodes' runs go into
  v1.2 by pattern: Blocks 15 to 18. The emulator's slow first boot is
  recorded; the app's process killed with Google Play services' is a choice
  in the app for AP MobileApp.
- **D17-A.** The room checks' reasons to skip a room become one server
  function, which the room checks and the test rig both use,
  so that the rig cannot fall behind the code.
- **D18-A.** The discovery reconnect and the guard's host noise are
  Blocks 17 and 18.
- **D19-B.** #498 stays as it was; the same defect for colour schemes
  is Block 19.
- **D20-A.** The two page races found in passing, the ticket across a Cube
  switch and the pairing read handled after a join, are Blocks 20 and 21,
  in one product-fix pull request into `maint/0.17` after #498,
  with Block 19.

The owner, 2026-11-28, on v1.2's completion gate:

- **D21-A.** The app killed with Google Play services' process, which holds
  its font provider, is a fix in the app: handed to AP MobileApp's session
  with CI's evidence.
- **D22-A.** The ANR at the connect page's close, likely discovery's work on
  the app's main thread, goes the same way.
- **D23-A.** The smaller findings of v1.2's run become v1.3, a block per
  pattern, once #503 and #504 have merged; both have.

Open, for the plan gate of v1.3:

- **D24.** Where v1.3's blocks go:
  - **A (recommended).** One pull request against `main`:
    they are the tests' and the build's, and 0.17's line has its fixes.
  - **B.** Also into `maint/0.17` for Blocks 22 and 24,
    whose tests and target are on that line too.
- **D25.** How Block 26 sets the emulator's first boot:
  - **A (recommended).** First measured, on CI and on a loaded host:
    where the 420 s go; then the fix the measurement shows, recorded in a NOTE.
  - **B.** CI's `APP_EMU_BOOT_TIMEOUT` raised to 900 s.

The owner, 2026-11-29, `PLAN++` with every decision open taking A:

- **D24-A.** v1.3's and v1.4's blocks go in one pull request against `main`.
- **D25-A.** Block 26 measures the emulator's first boot first,
  and its fix is the one the measurement shows, recorded in a NOTE.
- **D26-A.** `TestWriteAtomicOverAnExitingImage`'s failure on CI's Windows
  runner of 2026-11-28 is Block 27, built with Blocks 22 to 26.

The owner, 2026-11-30, "all A" on the TL;DR gate of v1.5, as its `PLAN++`,
with AP ServerLimits' flagged tests added and the authors' rule repeated
("if you find a pattern, check for other tests using a similar pattern;
create helpers, so new tests can use them"):

- **D29-A.** `TestAutoResetWaitsForTheStoresRow`'s timeout, the rig's 5 s wait
  for the Cube's connect at scale 1 on a loaded host, is Block 28.
- **D30-A.** Block 29's fix of the queue goes into `maint/0.17`, whose queue
  has the same race, and is merged upward; Blocks 28 and 30 to 32 go against
  `main`.
- **D31-A.** The superseded test's 800 ms window becomes a hold the test lets
  go (Block 30), not a longer hold.
- **D32-A.** The four tests that failed under the investigation's load are
  Block 31, each investigated first.
- **AP ServerLimits' D23 and D24**, handed over at its retirement:
  D23 is the two confirmation tests (Blocks 29 and 30);
  D24 is `test_unsaved.py::test_vwt_settings_kept_and_the_disk_opens_them`
  (Block 32); and one more its run met,
  `test_limits.py::test_the_new_rows_send_their_steps` (Block 32).

The owner, 2026-12-04, `PLAN++ D35-B` on v1.5's completion gate,
the others as recommended in the message before it:

- **D33-A.** The test-kit points the runs left open become Blocks 33 to 40,
  a block per pattern.
- **D34-A.** `internal/testkit/` leaves `project.shipped` (Block 41).
- **D35-B.** The Cube client's poll that hides a connection's end is Block 42,
  not carried over.
- **D36-A.** The emulator's open points are Block 43, measured first.

The owner, 2026-12-04, asking whether tests could run at nice 19,
then `EXEC as recommended` on the evaluation's gate:

- **D37-A.** Local test runs at nice 10, not 19: the make test targets and
  the UI suite's `run.sh`, with a `TEST_NICE` setting that is 0 where CI is
  set, and the same rule for an agent's own `go test`; the emulator stays at
  normal priority. Block 44.
- **D38-A.** Block 43's run with planted busy loops finishes,
  and no further run loads the host so.

The owner, 2026-12-04, `EXEC as recommended` on v1.7's completion gate:

- **Blocks 33 to 44** are pushed as one pull request against `main`.
- **D39-A.** The two emulator failures whose causes are in the app
  went to AP MobileApp.
- **D40-A.** A lost enrollment fails an emulator run, strict or not (Block 45).
- **D41-A.** The UI waits left unscaled since v1.0 are Block 46.
- **D42-A.** The protocol lines built by hand and the unrecorded bare `f:` read
  went to the third revision of the analysis of left-open items.
- **D43-A.** `internal/push/pushtest/` leaves `project.shipped` (Block 47).

The owner, 2026-12-05, on the failed soak of the first pull request:
nothing is pushed until AP ChangeRaces' #541 is merged up into `main`;
then `main` is merged into that pull request's branch and pushed.
The same day, with #541 on `main`,
`PLAN++ as recommended` with D44-A to D47-A, and `EXEC clear`:

- **D44-A.** Blocks 45 to 47 go into a second pull request against `main`,
  once Blocks 33 to 44 have merged;
  Blocks 48 and 49 go with them.
- **D45-A.** The short waits on live connections that AP ChangeRaces
  reported are Block 48.
- **D46-A.** The restore dialog's test that the soak failed is Block 49.
- **D47-A.** The switches that can be pressed before their setting is read
  are fixed in the page, in `maint/0.17` in a pull request of its own,
  merged upward:
  a switch stays disabled until its setting is read, through one helper;
  the test waits for that;
  and the kit aborts a held write at cleanup.
  Block 50.

The owner, 2026-12-05, `EXEC D48-A`:

- **D48-A.** The emulator's refused logout
  (`HeldTest.aSessionTheServerEndedIsNotLoggedOut`, on `main`, 2026-12-05)
  went to AP MobileApp, which built it as its D126-A (#560).

The owner, 2026-12-06, on v1.9's completion gate:
`EXEC D49-A D50-A`, `EXEC clear` and `PLAN++`;
D51 and D52 were not named and are taken as recommended.

- **D49-A.** Block 49's fixes go into a pull request of their own
  against `main` now.
- **D50-A.** The log test's fix goes into that pull request, as Block 51.
- **D51-A.** The virtual WT settings test that the soak failed once is
  investigated and fixed (Block 52).
- **D52-A.** The findings of v1.9's run NOTE as proposed there:
  1 to 3 are Block 53;
  5 is settled where the commits are gathered;
  11 in the upward merge once Block 50 has merged;
  15 with 14, in Block 51;
  6, 7, 8, 10, 12 and 13 go to the fifth revision of the analysis of
  left-open items;
  4 and 9 are dropped.

The owner, 2026-12-06: "#544 merged", `EXEC merge up to main`
and `EXEC cleanup`:

- **D53** is moot and **D54-A** is what happened:
  #566 and #544 merged as they were.
- **D56-A.** #544 first, then the upward merge of `maint/0.17`,
  which is #567, with finding 11 (D52-A).

The owner, 2026-12-07:
`EXEC get Blocks 45–48, 52 and 53 ready to create their PR after merging main`,
"F3 as proposed", "F6 as proposed" and "D57A":

- **D55,** in part: finding 3 of v1.10's run NOTE is Block 54.
  Its findings 1, 2 and 4 were not named and stay open.
- **D57-A.** The held write that the cleanup cannot abort, found with #567,
  is Block 55, in the second pull request.

The owner, 2026-12-07, on v1.11's gates: "D58A";
separate decisions asked for the open findings, with `EXEC cleanup`;
then "59B in a separate PR", "60A", "61A" and `PLAN++`:

- **D58-A.** The two tests that the nightly soak of 2026-12-07 failed on `main`
  are Blocks 56 and 57, on the second pull request's branch,
  before the pull request is opened.
- **D55** is replaced by D59 and D60.
  Finding 4 of v1.10's run NOTE had no session to be told to:
  the owner was given a briefing in the chat.
- **D59-B.** The follow-up of a write that changes nothing ends early
  (finding 1 of v1.10's run NOTE): Block 58, product code,
  in a pull request of its own.
- **D60-A.** `test_the_start_reads_the_rooms_once` (its finding 2)
  goes to the analysis of left-open items.
- **D61-A.** The line layout that Block 54 left in the emulator's README
  is fixed with Blocks 56 and 57.

The owner, 2026-12-08, on v1.12's completion gate:
"62b", "63a", "64b", "65 should have run by now. check.",
"66a both branches and worktrees" and `EXEC`:

- **D62-B.** The re-read that a write can lose is fixed now: Block 59.
- **D63-A.** A device whose follow-up ended without a change seen
  keeps all its re-reads until one is seen: recorded, no action.
- **D64-B.** The warned lines are broken anew in one documentation commit:
  Block 60.
- **D65,** checked: the nightly soak of 2026-12-08, run 48045404659,
  passed on `main` with #568, #570 and #571.
- **D66-A.** The two builder worktrees and their branches are removed.

The owner merged #572 and #573 that day,
and answered v1.13's completion gate with
`EXEC D68A directly onto main`, `PLAN D69A find the cause`
and then `PLAN++ D67-A D69-A`:

- **D67-A.** `test_the_who_choice_follows_another_user_without_a_sign_out`,
  failed once in #572's first CI run: Block 61, the cause found first.
- **D68-A.** The warned line of the CI conventions is broken anew,
  committed straight onto `main`.
- **D69-A.** The structure change that leaves the read-back list
  while it is checked: Block 62.

The owner, 2026-12-08, on v1.14's completion gate: `PLAN++ D70-B`:

- **D70-B.** The log that is shown before who is in is known
  gets its who choice once it is: Block 63.

The owner, 2026-12-08, on v1.15's completion gate: `PLAN++ D71-A`:

- **D71-A.** The sign-in card closes only once who is in is read,
  the root of what Block 63's sweep found: Block 64.

The owner, 2026-12-08: `EXEC D72-A`, and then,
on the open points put before any retirement (D73 to D81),
"PLAN++ with Block 65 in the old plan
and the Carry checks in a v2 of the same plan once 65 is built,
dropping all existing blocks and restart numbering":

- **D72-A.** #583 reached `main` by a pull request into `main` (#585),
  as #567 had.
- **D73-A.** The kit's `hold()` lets a late request go: Block 65.
- **D74-A.** A test of the log reading nothing while nobody is known: Block 65.
- **D75 to D80, carried:** v2.0 of this plan holds them as its checks,
  written once Block 65 is built.
- **D81-A.** The small leftovers are dropped as open points:
  the unscaled 10 s of `eventsQuiet`,
  a newer write judged without its own expectation after 15 s,
  the two optional test guards,
  the causes shown only by a planted delay,
  and `hold()`'s `after`, which has no user.

### Decided in the writing

- **Builders:** Opus sub-agents, each on a branch of its own in an isolation
  worktree, their commits taken onto the pull request's branch.
  The first pull request has three: the UI blocks (1, 3), the Go block (2)
  and the CI block (9).
- **Branches:** `claude/steady-tests` for the first pull request,
  `claude/steady-kit` for the second.
- **A commit per fix,** each proven old against new
  with a planted delay or event, three runs each unless said;
  the touched Go packages and the touched UI files in the four cases locally;
  where `conftest.py` or `helpers.py` changes the whole UI suite once,
  in one case, on the committed tree; the whole suite is CI's.
- **The guards** of Blocks 4 and 6 are Go tests,
  as `tools/identifiers` is, so that `go test ./...` fails a new use.
  A file's listed count may fall and may not rise;
  a fall lowers the list in the same commit.
- **The retry's scale:** `run.sh` raises `UI_TEST_SCALE` for the retry,
  which runs with the trace; 3 unless Block 3's measurements say otherwise.
- **The soak gates nothing:** Block 8's run is a workflow of its own,
  red where a test failed once, read as a report;
  the nightly build does not wait for it.
- **v1.1's pull requests:** Block 11 onto `claude/steady-kit` (#473);
  Blocks 12, 13 and 14 in one pull request into `maint/0.17`,
  merged upward after it; Block 10 against `main` once #473 has merged,
  since it documents #473's kit too.
- **v1.1's plan commits** go onto `maint/0.17`, where Blocks 1 to 3 and 9
  shipped, and are merged upward (the owner's rule after the freeze).
- **v1.2's pull requests:** Blocks 15 to 18 in one against `main`
  (`claude/steady-flakes`): the tests they fix are on `main` only, or the kit
  is the same on both lines and `main` runs it first;
  Blocks 19 to 21 in one into `maint/0.17` (`claude/steady-page-races`),
  merged upward after it: they fix defects of 0.17.
  Builders: one for the Go and UI kit blocks (15, 17, 18),
  one for the app's (16), one for the page's (19 to 21).
- **v1.2's plan commit** goes onto `maint/0.17` and is merged upward,
  with #498.
- **v1.3's builders:** one for the Go and build blocks (22, 24, and 27 of v1.4),
  one for the UI block (23), one for the app's (25, 26);
  their commits taken onto one branch, `claude/steady-loose-ends`.
- **v1.3's plan commit** goes onto `maint/0.17`, where Blocks 19 to 21
  shipped, and is merged upward.
- **v1.5's builders:** one for Block 29 (`maint/0.17`), one for the Go kit
  blocks (28, 30), one for Block 31, one for Block 32 (the UI);
  Blocks 28, 30, 31 and 32 taken onto one branch against `main`.
  Locally, only the plant proofs of the touched tests, and what compiles
  or lints; CI runs the suites (the owner, 2026-11-28).
- **CI's scales (Block 33):** the workflow sets `MASSIMO_TEST_SCALE` and
  `UI_TEST_SCALE` to 1 where a step sets none: Block 28 meant CI's runners
  to stay at 1, and "Vet and test" never set it. `make race` (2) and armv6 (4)
  keep theirs, and the UI retry its factor.
- **Block 41** exempts `internal/testkit/` alone;
  `internal/push/pushtest/`, which the same comment of `config.ini` names,
  stays shipped unless the owner says otherwise.
- **Block 42** goes against `main`: a delay, not a wrong answer.
- **Block 43** reverses nothing of AP EmulatorRuns' D5-A;
  what its measurement says about it goes to the completion gate.
- **v1.6's builders:** Opus sub-agents, each on a local branch of its own:
  the Go kit and protocol (34, 35, 36, 40, 41), the UI and CI (33, 37, 38, 39),
  the client (42), the emulator (43).
- **Nothing is pushed and no pull request opened** under this `PLAN++`:
  the gate it answered stated no push (`GATE_WORKFLOW.md` §6).
  The plan's own commits go onto `maint/0.17` and upward, as the owner asked.
  The suites await CI, once the owner has the branches pushed.
- **v1.7** is built on the local branch of v1.6's blocks, not pushed.
- **v1.10's pull requests:** Blocks 49 and 51 in one against `main`
  (`claude/steady-restore`), which waits for neither of the others;
  Blocks 45 to 48, 52 and 53 in the second one,
  once Blocks 33 to 44 have merged.
- **v1.10's builders:** Opus sub-agents, each on a branch of its own:
  the pull request of Blocks 49 and 51, Block 52, Block 53.
- **v1.10's plan commit** goes onto `maint/0.17` and is merged upward.
- **v1.11's second pull request:** Blocks 45 to 48 and 52 to 55
  on one branch from `main`, made ready by an Opus sub-agent and pushed;
  the pull request is opened at the owner's word.
- **v1.11's plan commit** goes onto `maint/0.17` and is merged upward.
- **v1.12's pull requests:** Blocks 56 and 57 on the second one's branch,
  which is then opened, its CI watched and one UI soak started on it;
  Block 58 in one of its own against `main`,
  a change of behaviour that 0.17 does not take.
  An Opus sub-agent builds each.
  A fix that needs a product decision, or a cause not found,
  stops with a gate; nothing is merged or retired.
- **v1.12's plan commit** and the analysis' sixth revision go onto
  `maint/0.17` and are merged upward.
- **v1.13's pull requests,** two, built by one Opus sub-agent:
  Block 59 into `maint/0.17`, whose code has the race too,
  as a fix for 0.17 targets that branch, and is merged upward
  once the owner has merged it;
  Block 60 against `main`, where all its lines are.
  Their CI is watched; nothing is merged or retired.
- **v1.13's plan commit** goes onto `maint/0.17` and is merged upward.
- **v1.14's pull requests,** two, an Opus sub-agent each:
  Blocks 61 and 62, each into `maint/0.17`, whose code has both,
  and merged upward once the owner has merged it.
  Their CI is watched; nothing is merged or retired.
- **v1.14's plan commit** goes onto `maint/0.17` and is merged upward.
- **v1.15's pull request:** Block 63 into `maint/0.17`, whose page has it,
  by an Opus sub-agent, and merged upward once the owner has merged it.
  Its CI is watched; nothing is merged or retired.
- **v1.15's plan commit** goes onto `maint/0.17` and is merged upward.
- **v1.16's pull request:** Block 64 into `maint/0.17`,
  by an Opus sub-agent, from `maint/0.17` with Block 63 in it
  (#578, merged by the owner meanwhile).
  Its CI is watched; nothing is merged or retired.
- **v1.16's plan commit** goes onto `maint/0.17` and is merged upward.
- **v1.17's pull request:** Block 65 into `maint/0.17`, by an Opus sub-agent.
  Its CI is watched; the session merges no pull request, and retires nothing.
- **v1.17 folds the plan's NOTEs,** as AP NotesAndMerges v1.1
  of the shared guidelines asks, on the owner's word before its release.
  Their files go with this revision, but two,
  which two NOTEs of AP MobileApp on `main` name by file name.
- **v1.17's plan commit** goes onto `maint/0.17` and is merged upward.

## Analysis

The causes, the proofs and the sweep are in
`wip/2026-11-26_14-29_ANALYSIS_SteadyTests_steady_tests.md`,
the measures of the suite in
`wip/2026-11-26_13-26_ANALYSIS_SteadyTests_why_so_many_flaky_tests.md`.
What they do not hold, and what each block rests on:

### For Block 2: item 3 seen elsewhere

The session "AP TestInfrastructure" (AP StartConfiguration) met item 3
on its own, 2026-11-26: run alone under `-race`,
22 failures in 460 runs on its branch and 15 in 460 on the code before it;
a whole `-race` run of `internal/server` failed on it twice.
Recorded in its NOTE "how the run went", "Found outside the plan".
Its suggested fix is this plan's.

### For Block 5: who needs the poll

No test was counted yet that needs the 10 s poll.
The block's first step runs the suite with `-poll 0` and lists the tests
that fail; each asks for its read (a refresh through the API, or the fake's
control) instead.

### For Block 7: AP FakeGroup

AP FakeGroup, in another session, makes the fake apply 0x22.
Its handling is the first entry Block 7's test finds;
Block 7 starts once FakeGroup's pull request has merged,
so that the two do not both edit `fakecube/apply.go`.
Block 2's `HoldApply` touches the same file;
the first pull request merges `origin/main` before it is opened, as always.

### For Blocks 10 to 14: the patterns

`wip/2026-11-27_13-12_ANALYSIS_SteadyTests_eval_and_soak.md` holds the
causes and proofs of the owner's eight, the pairing test and the soak's
first run; the NOTE of v1.0's run lists the rest
("NOTE SteadyTests v1.0: how the run went",
"Found outside the plan").
Grouped by pattern, not by test:

- **A window the test should set** (Block 12, 13):
  a fixed product timer or a rig's window that a slow runner overruns.
  The resend window of `TestUnconfirmedRoomCommandNotResent`,
  the drift rig's poll overtaking `setRoom2`'s "pending",
  `TestConfigWriteConfirmed`'s apply, the 250 ms client timeout of
  `TestDownloadOutlastsTheClientTimeout`, the retries of
  `TestProxyRetriedUntilTheAddressIsThere`;
  in the UI, the 1400 ms "copied" fade.
  The kit already has `HoldApply` and the scales; the new helpers let a
  test make a write due (`dueNow`), wait for a try made after a change,
  and hold a timed UI state.
- **A wait on the wrong moment** (Block 13):
  two reads where one moment is checked (the pairing test's two boxes;
  `bounding_box()` is called in 16 test files),
  a check before the request it checks (`test_automatic_updates`;
  the two sign-in tests' settings sync, to be confirmed).
- **An earlier test's leftover on the server** (Block 11):
  the login warning four tests leave puts a mark on ☰ for every later page;
  `test_register_and_link` leaves a disabled integration its next run joins;
  `test_moving_inside_asks_nothing`'s 401 and
  `test_a_joined_device_keeps_what_is_typed`, to be confirmed.
  Block 5 resets the fake Cube per file; the server's users, integrations,
  settings and unseen warnings are not.
- **The fake doing less than a Cube** (Block 12):
  `TestPollSkipsABusyLine`: the fake records one line at a time,
  so an `f:` after a poll's `l:` is missed while it is silent.
- **Text whose length grows with the run** (Block 14):
  a reading's age reaches two digits in a run over 10 minutes,
  and the holiday tile overflows in German at 1100 px; a real server shows
  two-digit ages all day, so the page is wrong, not the test.

### For Blocks 15 to 21: the flakes of 2026-11-28

AP MobileApp's session sent four flakes from its run (#496, #497),
AP ErrorCodes' session two; Block 11's builder and the builders of #473's
CI fix and of #498 found the page defects. Each passed on a rerun.

- **A room check skipped** (Block 15): `TestRepairPlaceHoldsTheRoomsState`
  on armv6, "the re-send: []". `resendRoom` waits for the queue's answer,
  so a re-send made is recorded: none was made. `roomChecks` skips a room
  while a structure change is sent, the queue holds a command for it,
  a room confirmation is open or the room is watched;
  the rig's `settled()` waits for the last of these only.
  A first check that skips the room starts its ten minutes late,
  so `disagreeAndResend`'s third check comes too early.
  It passed 300 of 300 locally, on one CPU at scale 4; QEMU is slower.
  The rig's checks are called in 76 places
  (`drift_test.go`, `resend_test.go`, `config_api_test.go`).
- **A private copy of the kit's wait** (Block 16):
  `ConnectPageTest.theBridgeAnswersTheConnectPage` timed out on its own
  5 s `eval` while the WebView's first start stalled the main thread 4 s.
  `Page.kt`'s `waitFor` allows a slow `eval` per poll within 30 s and wraps
  the same `ActivityScenario`; `ConnectPageTest`'s are the only private copies.
- **A wait that may never hold** (Block 17):
  `TestCubeConfiguredBySerialFollowsItsAddress` timed out once after 5 s
  waiting for the moved Cube (`discovery_test.go:642`). Either the reconnect's
  backoff outlasts an unscaled 5 s on a loaded host, or
  `second.Connections() == 1` cannot hold once the client has connected twice.
- **The host's noise as the page's** (Block 18):
  `test_reboot_waits_and_is_taken_back[390-en]` failed on Chromium's
  `net::ERR_NETWORK_CHANGED`, a change of the host's network (another
  session's Docker network, for one); the guard fails a test on any console
  error.
- **A refused change kept by the browser** (Block 19):
  #498 takes a refused setting back; a refused colour scheme is still kept,
  and a sign-in hands it to a server without the user's schemes.
- **A late answer over a newer event** (Blocks 20, 21):
  `connectEvents` reads `state.serial` again once the ticket comes, so a Cube
  switch meanwhile opens one Cube's stream with the other's ticket
  (Block 11 planted it: a console 401);
  `cubes/flow.ts`' `apply()` lets a pairing read answered before a join,
  and handled after the join's event, replace the list and drop the device
  until the pairing ends (#473's CI fix found it).
- **Recorded only:** the emulator's first boot past `APP_EMU_BOOT_TIMEOUT`
  once in CI; the app's process killed when Google Play services' died,
  likely appcompat's emoji font from its font provider, unconfirmed,
  for AP MobileApp.

### For Blocks 22 to 26: what v1.2's run found

"NOTE SteadyTests v1.2: how the run went",
"Found outside the plan", holds them; by pattern:

- **A product timer inside a slow test** (Block 22):
  at a quarter CPU under QEMU the copy tests
  (`TestCopyKeepsTheRoomsManualSetpoint`, `TestCopyTakesANewerSetpoint`,
  `TestCopyReadsTheRoomBeforeTheLinks`,
  `TestCopyTakesTheRoomsConfigurationPerGroup`)
  run past 15 s, so `DefaultFollowUpDelays`' first re-read
  (`internal/server/followup.go`) adds a `c:0a0201` that `sameLines` counts.
  `confirm_test.go` and `etag_test.go` set `FollowUpDelays` already.
- **Two changes for one value** (Block 23):
  a UI test fills a field and dispatches `change`, and the field's blur
  sends a second; 11 such pairs in 4 test files.
  `test_sign_in_resend.py`'s dismissed test relies on the second push.
- **The checkout's real hardware in a test run** (Block 24):
  `make test` runs `go test ./...` without `MASSIMO_ENV_FILE=/dev/null`,
  which `make race` and `make test-armv6` set; the contract asks for it.
- **A wall-clock bound** (Block 25): `AddressesTest`, the app's JVM tests,
  asserts a pick under 2000 ms against a planted 3000 ms,
  and a 100 ms delay inside a 1000 ms grace.
- **A fixed window on the host's boot** (Block 26):
  the emulator's first setup missed `APP_EMU_BOOT_TIMEOUT` (420 s) once in CI
  and three times on jaguar at 420 and 900 s, at a load of 28 to 38,
  waiting for SystemUI's view of the SIM.
- **A child's fixed life** (Block 27, v1.4):
  `TestWriteAtomicOverAnExitingImage` (`internal/install/windows_exit_test.go`)
  failed once on CI's Windows runner (run 46192151791, 2026-11-28):
  "a rename over a running image: <nil>, want access denied".
  Its child says "up" and lives 500 ms; the test copies a 14 MB image,
  writes a file and renames it over the image within that time,
  which a loaded runner, likely scanning the new files, overran.
  `startChild` gives four tests a fixed life (500 ms, 300 ms, a minute twice).
  No earlier failure of it among CI's last 100 failed runs.

### For Blocks 28 to 32: the load flakes of 2026-11-29

An investigation reproduced the confirmation flakes under load, read the
server's events at each failure and confirmed each cause by a plant;
its findings, and AP OpenAlerts' and AP ServerLimits' reports:

- **A wait at scale 1 on a loaded host** (Block 28):
  `TestAutoResetWaitsForTheStoresRow` timed out at its start,
  "timed out after 5s waiting for the cube's connect" (`start_test.go:347`),
  in a whole-suite `go test ./...` from the root with `MASSIMO_TEST_SCALE`
  unset, beside other sessions' suites (load about 25 to 30); 10 of 10 alone.
  Every wait of the kit is exposed so in a local run.
- **A command still counted after its result** (Block 29):
  `engine.Queue.Run` sends a command's result before it clears it from
  in-flight; between the two, `Pending` and `Concerns` still see it.
  `TestNewerWriteReplaces` checks the write's deadline right after its PUT,
  `roomBusy` matches the PUT's own command, and the server decides
  `not_resent why=busy`, so the re-send's write the test waits for never
  comes (CI's Race job of #523, `confirm_test.go:229`).
  Under load 7 of 360 runs failed, none of 960 with the order swapped;
  a planted 100 ms between the two steps fails it 3 of 3.
  The same race is in `maint/0.17`'s queue.
  Four tests are exposed: `TestNewerWriteReplaces`,
  `TestUnconfirmedRoomCommandResentBehindTheHold`,
  `TestUnconfirmedRoomCommandResent`, `TestRoomChecksResendTakesTheDay`.
- **A fixed queue hold** (Block 30):
  `TestUnconfirmedRoomCommandNotResent/superseded_behind_the_hold` must make
  its newer PUT inside the queue's 800 ms hold for low free slots
  (`waitForBudget`, `SlotWait`), which nothing but time ends;
  under the package's own load it failed 10 of 12 runs, a hold the test lets
  go none. Block 22's follow-up change plays no part in either:
  runs at its parent and at its commit fail alike.
- **Four more under that load** (Block 31): `TestStreamEndsWithItsInstallation`
  (11 runs, `linked_removal_test.go:317`, keep-alives about 120 s),
  `TestServerBackupManualNotRetried` (5, `serverbackups_retry_test.go:208`,
  a check: "the loop retried a backup made by hand: 3 lines"),
  `TestUserRefusalCodes` (2, `errcodes_users_test.go:284`, a 404
  `identity_link_unknown`), `TestBackupWindowsWrittenOnlyAtAChange`
  (1, `backups_test.go:270`).
- **A page's timer in a count** (Block 32, AP ServerLimits' D24):
  `test_vwt_settings_kept_and_the_disk_opens_them` failed once in a whole
  1100-en run, "and then nothing: drawn {'vwt.formName': 3} in the second after
  the poll; 0 events on the stream meanwhile"; 6 of 6 again.
  Its guess, unconfirmed: the parts' minute tick
  (`setInterval(minuteTick, 60000)`, `shared/data.ts`) inside its counting
  window.
- **A held request let go late** (Block 32, AP ServerLimits):
  `test_limits.py::test_the_new_rows_send_their_steps[1100-de]` failed once on
  2026-11-29 in a run of four cases beside three `go vet` runs; by its
  builder's reading of the server's log, the PUT the test holds at its route
  reached the server only at the test's cleanup, not let go and answered
  within the test's wait. Unconfirmed; no failure line kept.

### For Blocks 33 to 43: the open points of v1.5's completion gate

The runs' NOTEs' "Found outside the plan", each checked still open on `main`,
2026-12-04:

- **The UI scale ignores the load** (33): `run.sh` takes `UI_TEST_SCALE` as 1
  where unset; CI's "Vet and test" runs without `MASSIMO_TEST_SCALE`,
  so Block 28's load rule applies on a runner it meant to keep at 1.
- **`ready()` copied** (34): `internal/cubelan`, `cubeio`, `proxy` and `backup`
  each define it.
- **A bound on the real clock** (35): `TestAHeldConnectionResumes`
  (`internal/cubelan/hold_test.go`) wants `HeldUntil()` within 10 s of the
  `time.Now()` at its check, after a hold whose start it waited for.
- **A refusal that expiry would also give** (36): a ticket lives a minute
  (`TicketLifetime`); `linked_removal_test.go`, `integrations_test.go` and
  `stream_admit_test.go` redeem a late one expecting 401.
- **A precondition a test does not set** (37): the fake's open window warns and
  alerts 5 and 10 minutes after the set starts, in whichever test runs then;
  a poll test of `test_login.py` depends on the server's poll being 10 or
  absent.
- **Local copies and dead code** (38): `let_go` in `test_sign_out_late.py`,
  `test_stream.py` and `test_log_updates.py`; the branch of
  `switch_saved_at_once` that no caller takes, and `open_main_menu` imported
  unused (`test_admin_updates.py`).
- **A guard's gap** (39): the idioms guard's fill-then-change count misses a
  pair with another statement between.
- **The fake and the protocol** (40): the fake answers `r:` without clearing
  the error flags (`acknowledgedOnly`); `internal/cubeio` builds `c:` by hand,
  against the contract; `CmdQuit`, `CmdGetNTP`, `CmdCancelInclusion`,
  `CmdSetPortalURL`, `CmdEncrypt` and `CmdDecrypt` have no byte-for-byte test.
- **The kit listed as shipped** (41): `project.shipped` keeps
  `internal/testkit/`, which only tests import and whose commits carry no
  fragment.
- **A poll that hides the connection's end** (42): the session loop sends its
  poll itself (`client.go`, `case <-poll`) and reads no `readErr` meanwhile,
  so a close or a `Reconnect` during a poll redials only after the reply
  timeout; the pending reply is closed by the session's end, which waits.
- **The emulator's loose ends** (43): on a starved host, with
  `hide_error_dialogs=1` (D5-A), the system kills SystemUI again and again;
  the AVD has 2 CPUs; the radio's log is not in the device log; a SIGSEGV in
  `ForgetAllTest.forgetAllAsksOnceForTwoServers` (run 46048316851) and a
  fingerprint prompt that stayed in `TapTest` (run 46069980986);
  the README's opening still says the first runs in CI will say how long a run
  takes.

### For Block 44: the priority of a local run

The host has 16 CPUs and runs several sessions' test suites beside the owner's
work, all at nice 0. The scheduler gives a nice-10 process about a tenth of a
core against each nice-0 one that competes, a nice-19 process about a
sixty-fifth, so that on a busy host its waits time out; the kit's scale by the
load cannot make that up. Tests that compete with each other alone are not
affected. Nice inside WSL does not reach Windows, which schedules the whole
virtual machine, nor a Docker container (`make lan-test`, the packages' tests);
CI's runners have nothing else to run. A starved emulator makes Android kill
SystemUI (Block 26), so the emulator stays at normal priority.

### For Blocks 45 to 47: the open points of v1.7's run

Counted on `claude/steady-v16`, the branch of Blocks 33 to 44:

- **A lost enrollment that passes** (45): `run.sh` judges the enrollment's
  results strictly only where `APP_EMU_STRICT` or `CI` says so; on a loaded
  host the enrollment can end with "No test results", which Gradle passes,
  and the suite then runs with no finger enrolled.
- **Literal waits** (46): `timeout=10000` in 162 lines of 36 UI test files,
  243 literal timeouts of 1000 ms or more in all, 21 hand-written loops on
  `time.time() +`, and `conftest.py`'s `api_call` at 5 s: none follows
  `UI_TEST_SCALE`, so none follows the load (Block 33).
- **A test-only package listed as shipped** (47): `internal/push/pushtest/`,
  which only tests import, stayed shipped beside Block 41's exemption.

### For Blocks 48 to 50: found after v1.7's run

- **Short waits on live connections** (48), from AP ChangeRaces' session,
  read on #541's head:
  `newLateGreeting` (`internal/cubelan/client_test.go`) waits
  `testkit.Scale(QuickReplyTimeout)`, 50 ms at scale 1;
  `TestOneMissedPollKeepsTheConnection`
  and `heldClient` (`internal/cubelan/hold_test.go`,
  for `TestAHeldConnectionResumes`)
  wait an unscaled 50 ms on connections that must stay up.
  None was seen to fail.
- **The restore dialog** (49):
  `test_server_restore.py::test_dialog_plans_the_restore` failed
  in the nightly soak on `main` twice:
  on 2026-12-01 at 390-en with one user's row more than the test wants
  (`54 of this server's go`, want 53),
  and on 2026-12-04 at 1100-en with a timeout,
  then HTTP 502 in the two repetitions after it.
  The soak of 2026-12-05 did not fail it.
- **Switches before their value** (50):
  `test_integrations_may_ask_keeps_the_focus` failed in the soaks
  of the first pull request's branch and of `main`.
  The "Integrations may ask" switch (`integrations/Integrations.tsx`,
  `integrations/store.ts`) is drawn off and enabled
  until its setting is read, whose default is on;
  the password sign-in switch (`admin/Users.tsx`) is drawn the same way,
  and the password reveal switch draws an unread value as on.
  A settings read delayed by a plant fails the unchanged test
  3 runs of 3 at 1100-en and at 390-de.
  A test that fails inside its held write lets that write through
  at cleanup, which stores the value on the test's server.
  The same code is on `maint/0.17`.

### The emulator's refused logout (D48)

CI run 47549918985 on `main`, 2026-12-05:
`HeldTest.aSessionTheServerEndedIsNotLoggedOut` found a refused logout
in the audit, 30 of 31 tests passing.

- The server's list checks the session it holds,
  and the app posts the revoke codes waiting for that server first
  (`Bridge.kt`, `session`), on a thread pool.
- A sign-out notes the session as left, with its code,
  before it asks the server to log it out
  (`Sessions.kt`, `signOutWith`);
  the replaced session's ending and `signOutAll` go in the same order.
- The server's log shows the test's setup sign-out's session
  revoked by its code, and no logout of it:
  the code post ended it first, and the logout was refused.
- The server writes the refused requests of an address as one row
  when their minute ends (`internal/server/audit.go`),
  and the test takes the rows by their ids after its mark,
  so the setup's refusal counts against the step under test.
- It was not reproduced, and the server logs no refused request.
  The code is on `main` alone.

### For Blocks 51 to 53: the open points of v1.9's completion gate

- **Another test's line** (51):
  `test_log.py::test_log_names_devices_once_the_rooms_come` takes the newest
  state line of the server's shared log,
  and `test_pairing.py::test_put_into_a_room_from_devices_without_a_room`
  leaves one that names a device it then removes.
  With the order of the soak of run 47560522937 it fails 3 runs of 3,
  on `main` too.
  `test_log_filters` expects only state or config lines for the first room's
  RT or WT, a weaker form of the same assumption.
- **A drawing after the poll** (52):
  the soak of run 47571812688, on the branch of Blocks 33 to 44,
  failed `test_unsaved.py::test_vwt_settings_kept_and_the_disk_opens_them`
  once of 3 at 1100-en, and the retry passed:
  the form's name was drawn twice and its method once in the second after the
  poll, with one `config` event of the server's on the stream meanwhile.
  Block 32 fixed this test's earlier failure, where no event had come.
  The cause is not investigated,
  and whether Blocks 33 to 44 have a part in it is not known.
- **A guard and two windows** (53):
  nothing guards that only test files import `internal/push/pushtest`,
  which Block 47 takes out of the shipped paths
  (`TestOnlyTestsImportTheKit` covers `internal/testkit` alone);
  `TestAStaleCubeAfterTheHold` (`internal/cubelan/link_linux_test.go`)
  uses an unscaled 200 ms hold, then waits for the held state and reads it again;
  `TestReachedAfterTheContextEnds` (`internal/server/config_api_test.go`)
  gives the queue an unscaled 50 ms context to write its line in.

The same soak failed `test_dialog_plans_the_restore` in all four cases,
a timeout and then HTTP 502, as Block 49 describes;
its branch does not carry Block 49's fix.

### For Blocks 54 and 55: left by v1.10 and its upward merge

- **Two texts** (54):
  under "The results" of `tools/app-emulator/README.md`,
  the "about 1.2 GB" that `KEEP=1` keeps does not say
  that it is the Google APIs image's;
  the Android emulator job's comment in `.github/workflows/ci.yml`
  (63 runs, 7 to 18 min) was measured on the image before.
- **A held write let through** (55):
  `test_update.py::test_update_asks_in_the_page` routes `**/api/v1/update*`,
  counts a POST, never answers it and does not keep the route;
  its later `page.unroute` lets the held POST through to the test server,
  and `unhold` has nothing to abort.
  Block 50's sweep did not take it.

### The soak of 2026-12-07 (D58)

The nightly soak of `main` after #567, run 47781487804,
failed two tests, and each passed the second time:

- `test_announce_setting.py::test_announce_fixed`, at 1100-de and at 390-de:
  it waits for the choice to be disabled and reads its line then.
  Since finding 11 the choice is disabled before the settings are read too,
  and the line read was the one from before the read.
  `test_limits.py`'s test of the thresholds that a flag decides has the same
  race, not yet seen to fail;
  `test_cube_intervals.py`'s waits for the line as well, and holds.
- `test_icon_choice.py::test_the_choice_in_my_settings`, at 390-de:
  the room's head showed the sign of the open window alone.
  The cause is not investigated.
  The analysis of left-open items names this test for an earlier failure,
  with this plan as its home once the soak shows it.

### For Block 58: a write that changes nothing

After a configuration write the server re-reads the device's C line
15, 45, 105, 225 and 345 s later (`internal/server/followup.go`).
Where the C line already holds every value written,
the confirmation is done at once (`beginConfirm`, `confirm.go`),
and the follow-up, which then waits for the line to change,
runs all five re-reads and sends a config event at each
(seen from Block 52).

Such a write cannot always be ended early.
A value changed and then changed back before the device has taken the first
change leaves the C line holding the value written back,
and the line still changes when the device takes the first.
A write that does not decode says nothing of what it changes.

### For Block 59: a re-read counted for a newer write

`followUpStep` lists the devices that are due, re-reads one after another,
and only then looks up the device's entry again to count the re-read.
A write that arrives in between has replaced the entry (`afterWrite`):
the new one is counted a re-read that it never waited for,
so it loses its first,
or, before its own expectation is registered,
it is ended by what the older write expected.
Older than Block 58; found by reading, not run.

### For Block 61: the log's who choice test

CI run 48064129182, job "UI test (390-en)", on #572, 2026-12-08:
`test_log_updates.py::test_the_who_choice_follows_another_user_without_a_sign_out`
waited 5 s for the answer of `GET /api/v1/users` and got none;
it passed on the job's second try, and the failed job on its re-run.
No earlier sighting was found.
The page reads the users when the log is opened,
once for each user signed in (`logLoadUsers`),
and the test opens the log inside its wait.
The cause is not known.

### For Block 62: a watch off the list while it is checked

`structureStep` takes a due watch off `f.watches`, works on it,
and puts it back with its next time.
The list also says which rooms the room checks leave out
(`structureRooms`, added the same day, 2026-11-15).
So a room looks settled while its change is checked:
a moment as a rule,
and at the last check as long as the budget's reconnect waits in the queue,
in which a room check can judge the room and send it its state again.
Reproduced with the fake Cube, the reconnect waiting behind a held re-read:
the room was not left out, 3 of 3.

### For Block 63: a log opened before who is in is known

Found with Block 61.
A sign-in of another user without a sign-out forgets the one before
and closes its card before it reads who is in.
A log opened in between asks for the users for nobody (`logLoadUsers`,
`internal/server/ui/src/log/store.ts`), records the empty list as read,
and nothing asks again when who is in arrives while the log is shown:
the who choice is missing until the log is opened again.

### For Block 64: the card closes before who is in is read

From Block 63's sweep and a reading of `login.js`, not run.
On a running page `finishSignIn` closes the sign-in card
and only then reads who is in (`afterLogin`),
except for the first owner, where it reads first.
In between nobody is known:
a "Mark seen" of the log's problems goes to the browser
instead of the user's record (`loadLogSeen`, `log/alerts.ts`),
My profile and Notifications shown then stay unread until shown again,
and pages gated by `can()` read as if it were allowed.

### For Block 65: a late request, and a case without a test

`main`'s CI run 48136428666 failed in "UI test (1100-de)"
on `test_limits.py::test_a_shorter_log_asks_first`
with "Route is already handled", and passed on the retry.
From the log and the code, not reproduced:
the handler of the kit's `hold()` lets another method's request through,
and can run after the test's cleanup has removed the route;
the kit's `safe_route` allows for that.

Block 63's case, the log shown while nobody is known,
lost its test with Block 64.
A failed read of who is in still leaves nobody known.

### Folded in from the NOTEs

What still binds, and is not said elsewhere here:

- **Upward merges:** `main`'s tree guards (`tools/ui-test/idioms`)
  run on the merged tree before the push; `maint/0.17` has none.
- **D14-A:** a settings change refused with a 401 and reported "not sent"
  is never sent later by the page; the user makes it again.
- **The retry's scale** is 4, where this plan elsewhere says 3
  unless measured otherwise.
- **The soak** also runs on a pull request
  that changes `ui-soak.yml` or `soak_summary.py`.
- **Block 11's rule changed:** a seen alert stays open,
  so `clear_preferences` also returns the newest alert's id,
  and the page fixture leaves out alerts up to it (`helpers.alerts_after`).
  A test's own alerts route answers first.
- **AP EmulatorRuns D5-A** is not revisited:
  SystemUI's kill loop follows the host's load, and the AVD keeps 2 CPUs.
- **D28-A:** a plan of their own about CI's speed, never written;
  carried to v2.0.

## Implementation Plan

Each block ends at its Verification; the blocks of a pull request are
taken onto its branch in their order.

### Block 1: WrongWaits

- **Goal:** items 4, 5 and 6 wait for what they check.
- **Changes:**
  - `tools/ui-test/test_maint_updates.py`:
    `test_system_info_reads_again_at_a_resync_while_shown_only` waits on the
    new start's own data (`#info-started .age`'s `data-at`);
    `test_an_event_keeps_a_question_and_takes_back_one_whose_reboot_waits`
    waits for the reboot read (`wait_reads`) before `answered`.
  - `tools/ui-test/test_sign_in_resend.py`:
    `test_stream_ticket_waits_for_the_sign_in` waits for the second ticket
    (`back(page, seen, before + 1)`).
- **Tests:** a planted late answer (an in-page `fetch` wrapper):
  the store's 600 ms (item 4), the settings' 600 ms (item 5),
  the restart's rooms read 1500 ms (item 6); old fails, new passes;
  the two files in the four cases.
- **CHANGELOG:** none: `tools/` is not shipped.
- **Commit:** `test(ui-test): Three tests wait for the moment they check`
- **Verification:** the plants' runs; the two files in the four cases.

### Block 2: HoldApply

- **Goal:** the Go tests of items 1, 2 and 3, and those of the same race,
  depend on no window.
- **Changes:**
  - `internal/cubelan/fakecube`: `Server.HoldApply() (release func())`:
    the commands acknowledged while held are applied at the release,
    as a sleeping device confirms after its wakeup; a test of its own.
  - `internal/server/etag_test.go`, `TestProgramTag`: hold, PUT,
    "pending", 412, release, then the confirmation;
    follow-ups that outlast the release.
  - `internal/server/sources_test.go`, `TestRoomProgramTagOfTheMembers`;
    `internal/server/confirm_test.go`, `TestLockAndDisplayConfirmed` and
    `TestRoomCommandConfirmed`: the same, where they race `ApplyAfter`.
  - `internal/store/events_test.go`, `TestEventSize`: its batch through
    `writeEvents` directly; it measures bytes per row, not the writer.
  - `internal/server/proxy_retry_test.go`, `TestProxyFailingInTheAPI`:
    `tries >= 1`.
  - The sweep's rest: each fixed in a line where `HoldApply` or the kit's
    scale does it; the others recorded in the block's NOTE.
- **Tests:** planted delays by overlay: 1 s before `setRoomProgram`'s answer
  (item 1), 6 ms per row in `writeEvents` (item 2),
  50 ms before `putCube`'s answer (item 3); old fails, new passes;
  `-race -count=5` of each changed test.
- **CHANGELOG:** a fragment for `HoldApply`, `internal/` being shipped,
  under the heading `CHANGELOG.d/`'s rules give it.
- **Commits:** a commit per fix, `test(server): …`, `test(store): …`,
  the fake's first.
- **Verification:** the plants; `go test` of the touched packages,
  `make race` for them; `gofmt -l .`; `go vet` for linux, windows and darwin.

### Block 3: UiScale

- **Goal:** the UI waits stretch on a slow runner and in the retry,
  and the page's start says which read it waited for.
- **Changes:**
  - `tools/ui-test/helpers.py`: `scaled(seconds)`, from `UI_TEST_SCALE`
    (a positive number, refused otherwise), inside `wait_until`, `settled`,
    `Stream.wait`, `wait_held`, `ApiReads.answered`'s ceiling,
    `wait_log_live`, `scroll_settled` and the fold helpers;
    never inside a window that waits for nothing to come.
  - `tools/ui-test/conftest.py`: the page fixture's default timeout,
    its `.room` and its stream wait scaled;
    the page's start one helper with `owner_page`, 30 s, naming on a timeout
    the API reads still open and the message line (item 7).
  - The test files' own loops (`wait_count`, `back`, `wait_reads`) scaled.
  - `tools/ui-test/test_header.py`, `test_the_address_names_the_page`:
    its checks right after a wait wait themselves (item 8).
  - `tools/ui-test/run.sh`: passes the scale on, raised for the retry.
  - `docs/ui-testing.md` section 9 and `tools/ui-test/README.md`: the scale.
- **Tests:** the first rooms read answered 11 s late: the old fixture fails,
  the new passes; a scale of `0` or `abc` refused;
  the touched files in the four cases;
  the whole UI suite once in one case.
- **CHANGELOG:** none: `tools/` is not shipped.
- **Commit:** `test(ui-test): The UI tests' waits take UI_TEST_SCALE`,
  and the page's start in a commit of its own.
- **Verification:** the plant; the four cases; the whole suite in one case.

### Block 4: PageReads

- **Goal:** one wait for a page whose reads all answered,
  and no new copy of the old idioms.
- **Changes:**
  - `tools/ui-test/helpers.py`: `ApiReads.answered` follows a read the page
    starts only after another answered (the burst reader, the page's start);
    the files' own copies that mean the same take it
    (`test_maint_updates.py`'s `answered`, and the others found);
    the helpers defined in several files as one thing move into
    `helpers.py`.
  - A Go test, as `tools/identifiers`: per test file the count of
    `wait_for_timeout`, of plain `page.route` and of local definitions of a
    kit helper's name; a count above its listed one fails.
  - `docs/ui-testing.md` section 9: the wait, the guard and its list.
- **Tests:** a planted chained read: the old `answered` returns before it,
  the new one after; the guard fails on a planted new use and on a count
  left above a fall; the touched files in the four cases;
  the whole UI suite once in one case.
- **CHANGELOG:** none: `tools/` is not shipped.
- **Commits:** the wait, then the moved helpers, then the guard.
- **Verification:** the plants; `go test ./tools/...`; the four cases;
  the whole suite in one case.

### Block 5: KnownCube

- **Goal:** a test file begins from the recorded Cube,
  and the server sends nothing on its own between a test's steps.
- **Changes:**
  - `internal/cubelan/fakecube`: the control's `POST /reset`:
    back to the greeting it started with (devices, rooms, M lines,
    no joined device), the connections dropped so that the server reads it.
  - `cmd/massimo/serve.go`, `internal/server`: `-poll 0` means never,
    as `watch -poll 0` does; the setting's range stays.
  - `tools/ui-test/run.sh`: the fake with `-control`, the servers with
    `-poll 0`; `conftest.py`: a reset before each test file,
    waiting until the server has read the Cube again.
  - The tests that need a device list read ask for it.
  - `README.md` (`serve -poll`), `docs/api-v1.md` where the settings'
    `fixed_by` is described, the fake's README part,
    `docs/ui-testing.md` section 9.
- **Tests:** a Go test that `-poll 0` sends no `l:` (`testkit.Never`);
  the reset's Go test; the suite run with `-poll 0` before the change of
  `run.sh`, its failures listed and fixed;
  the whole UI suite once in one case.
- **CHANGELOG:** a fragment for `-poll 0` and one for the fake's reset.
- **Commits:** the fake's reset; `-poll 0`; the UI run's use of both.
- **Verification:** `go test` of the touched packages, `make race` for
  them; `gofmt -l .`; `go vet` for linux, windows and darwin;
  the whole UI suite in one case.

### Block 6: StateGuard

- **Goal:** no new test puts its data into the page alone.
- **Changes:** Block 4's guard counts the writes of `state.<field>`
  in a test file's page scripts, against a list that only shrinks;
  its failure names `Reads` and `docs/ui-testing.md` section 9.
- **Tests:** the guard fails on a planted write and passes on main's files.
- **CHANGELOG:** none.
- **Commit:** `test(ui-test): No new test writes the page's state alone`
- **Verification:** `go test ./tools/...`.

### Block 7: FakeCommands

- **Goal:** a command the server builds that the fake does not handle
  fails a test.
- **Changes:** a Go test beside the fake that lists the commands of
  `internal/protocol/cube` and the fake's apply cases, and fails where a
  command is neither applied nor named as ignored, with its reason.
- **Tests:** the test fails with a planted builder, and passes on main
  after AP FakeGroup.
- **CHANGELOG:** none: only a test changes.
- **Commit:** `test(cubelan): The fake Cube handles or names every command`
- **Verification:** `go test ./internal/cubelan/... ./internal/protocol/...`.

### Block 8: NightlySoak

- **Goal:** flakes show on main overnight, not in a feature's PR.
- **Changes:**
  - `tools/ui-test/conftest.py`: `UI_TEST_REPEAT` runs each test so many
    times, `UI_TEST_SHUFFLE` orders them by a seed it prints;
    no new library.
  - `.github/workflows/ui-soak.yml`: nightly and by hand, the UI suite in
    the four cases, three times shuffled, the tests that failed once listed
    in the run's summary; it gates nothing.
  - `GUIDELINES/project/CI.md` and `tools/ui-test/README.md`: the soak.
- **Tests:** a repeat of 2 with a seed on one file runs it twice,
  in the printed order; `make actionlint`.
- **CHANGELOG:** a fragment, `.github/` being shipped.
- **Commit:** `ci(ui-soak): A nightly run repeats the UI tests in a shuffled order`
- **Verification:** `make actionlint`; one run by hand on the branch.

### Block 9: GradleCache

- **Goal:** the Android jobs read Gradle's downloads from a cache,
  not from Maven Central on every run.
- **Changes:** `.github/workflows/ci.yml`: the jobs Android app and
  Android emulator restore and save Gradle's caches and wrapper,
  keyed by the build's Gradle files, as the Go caches are.
- **Tests:** `make actionlint`; the pull request's run of both jobs,
  the second run reading the cache.
- **CHANGELOG:** a fragment, `.github/` being shipped.
- **Commit:** `ci(android): The Android jobs cache Gradle's downloads`
- **Verification:** `make actionlint`; the jobs' logs show the cache.

### Block 10: FrontPage

- **Goal:** one page says which suites exist, how each runs, how a steady
  test is written, and which helper serves which pattern.
- **Changes:**
  - `docs/testing.md`: the front page: the suites (Go, the UI suite, the
    soak, the LAN test, the emulator, the hardware plans) with their
    commands; the rules of a steady test; the authors' rule; the kit's
    helpers by pattern, Go and UI, each with when to use it and where it
    is described; the Go waits that are there today stay below it.
  - `docs/ui-testing.md`: opens with its kit (today's section 9 and the
    guard), the runner comparison moved to its end.
  - D10-A: the contract's "Tests" gets the authors' rule in a sentence,
    `AGENTS.md` and `GUIDELINES/README.md` regenerated from it.
  - `README.md`'s documents list names the front page.
- **Tests:** none: documents only; `GUIDELINES/shared/tools/check`.
- **CHANGELOG:** none: documents only.
- **Commits:** `docs(testing): …`; the contract's sentence in a commit of
  its own.
- **Verification:** `check`; every helper the page names exists
  (a grep in the commit's proof).

### Block 11: ServerLeftovers

- **Goal:** a UI test file leaves the server as it found it, and the soak's
  failures of causes A, B and D end.
- **Changes:**
  - The sweep: every test that leaves a user, an integration, a setting,
    a preference, a session or a warning behind, in a whole seeded run.
  - `tools/ui-test/conftest.py`: `clear_preferences` marks every warning
    present as seen; after each file's last test, beside Block 5's check of
    pending writes, a check that the server's users, integrations and
    settings are as at the file's start (D11-A), failing that file and
    naming what it left; what no API undoes is listed with its reason.
  - `helpers.py`: a helper for an id of a test's own per run
    (`test_register_and_link`'s installation and subject), and whatever the
    sweep finds that several files undo alike.
  - The tests the sweep names undo what they set; `test_update.py`'s
    automatic updates wait for the request (cause D), with the helper
    Block 13 makes if it fits, else the kit's request wait.
  - `test_moving_inside_asks_nothing` and
    `test_a_joined_device_keeps_what_is_typed`: their cause confirmed;
    each goes to the block of its pattern.
  - `tools/ui-test/soak_summary.py`: each failure names its worker,
    and the retry's outcome.
  - `docs/ui-testing.md` section 9.
- **Tests:** the soak's seed 45895569993 in 390-en, three repeats:
  the old tree fails 11, the new none; the check fails a planted file that
  leaves a user; the whole suite once in 1100-en, shuffled.
- **CHANGELOG:** none: `tools/` is not shipped.
- **Commits:** the warnings; the check; each pattern's helper with the tests
  that take it.
- **Verification:** the plants; the four cases of the touched files;
  the soak on #473 green, or each failure left named with its cause.

### Block 12: GoWindows

- **Goal:** a Go test sets the moments it checks instead of racing a window.
- **Changes:**
  - The sweep: the Go tests that wait out or race a rig's window or a
    product timer, from the NOTE's list and a grep.
  - The kit: a rig helper that makes a room's open writes due now
    (`dueNow`), for the resend and confirmation tests
    (`TestUnconfirmedRoomCommandNotResent`, `resend_test.go:170`, `:313`);
    a wait for a try made after a change, for the proxy's retries
    (`TestProxyRetriedUntilTheAddressIsThere`);
    `setRoom2` and `TestConfigWriteConfirmed` hold the fake's apply
    (`HoldApply`); client timeouts against a local fake scaled
    (`TestDownloadOutlastsTheClientTimeout`).
  - The fake Cube records the lines it reads while silent
    (`TestPollSkipsABusyLine`).
  - `docs/testing.md`: each helper.
- **Tests:** a planted delay per pattern: the old test fails, the new
  passes, three runs each; `-race` at scale 2, `-count=5`.
- **CHANGELOG:** a fragment where a non-test file of `internal/` changes.
- **Commits:** a commit per helper with the tests that take it.
- **Verification:** `go test` of the touched packages, `make race` for them;
  `gofmt`; `go vet` for linux, windows and darwin; Windows through interop for
  `internal/update`.

### Block 13: UiMoments

- **Goal:** a UI test reads one moment once, and holds what fades.
- **Changes:**
  - The sweep: the tests that read two boxes for one check
    (`bounding_box()` in 16 files), that check a request's effect before
    the request, or that race a timed state (fades, toasts, marks).
  - `helpers.py`: a read of several boxes at once; a hold of a timed state
    (the "copied" fade first); the request wait the sweep shows is needed.
  - The places found take them: `test_pairing.py`'s, `test_cubes.py`'s and
    `test_repair.py`'s two-box checks, `test_system_info`'s fade,
    the sign-in tests' settings sync once confirmed.
  - `docs/ui-testing.md` section 9; Block 4's guard counts a new
    two-box read, if the sweep shows it can be counted.
- **Tests:** a planted redraw between two reads, a planted 1.6 s before
  the fade's check, a planted late request: old fails, new passes;
  the touched files in the four cases; the whole suite once in 1100-en.
- **CHANGELOG:** none: `tools/` is not shipped.
- **Commits:** a commit per helper with the tests that take it.
- **Verification:** the plants; the four cases.

### Block 14: AgedCell

- **Goal:** a reading's age never widens its cell, and the tests do not
  depend on how long a run has lasted.
- **Changes:**
  - `internal/server/ui/style.css` (the aged cell's grid, around line 1448):
    the age's track does not widen the cell.
  - The sweep: the tests whose page shows a text that grows with the run
    (ages, durations); they pin it with the kit's `pause_clock` or a told
    time.
  - A UI test at 1100 px in German with a two-digit age.
- **Tests:** the old page overflows with "≥ 17 Min.", the new does not,
  in the four cases.
- **CHANGELOG:** a fragment under Fixed: the page is shipped.
- **Commit:** `fix(ui): A reading's age does not widen its cell`
- **Verification:** `make ui-check`; the four cases of the touched files;
  the screenshots at 1100 and 390 px.

### Block 15: RoomChecksReady

- **Goal:** the drift rig's checks run when the room checks would check
  the room, so that a test's ten minutes start when it says.
- **Changes:**
  - `internal/server/drift.go`: the reasons `roomChecks` skips a room
    (a structure change sent, the queue holding a command for the room,
    an open room confirmation, a watched room) become one function,
    which `roomChecks` uses (D17-A); no behaviour changes.
  - The rig (`drift_test.go`, `config_api_test.go`): before each check, a
    wait until no reason holds for the rooms the test checks, through that
    function; `settled` and `disagreeAndResend` take it.
  - The sweep: every test that calls the rig's checks or `roomChecks`
    itself takes the wait.
  - `docs/testing.md`: the helper.
- **Tests:** a command held for the room across the first check
  (`HoldApply`): the old `TestRepairPlaceHoldsTheRoomsState` fails with
  "the re-send: []", the new passes, three runs each;
  `-race` at scale 2, `-count=5`; `make test-armv6` where it runs.
- **CHANGELOG:** as the project does for a change of `internal/` without
  a change a user sees.
- **Commits:** the function; the wait with the tests that take it.
- **Verification:** `go test ./internal/server/...`, `make race` for it;
  `gofmt`; `go vet` for linux, windows and darwin.

### Block 16: AppPageKit

- **Goal:** `ConnectPageTest` waits as every app test does.
- **Changes:**
  - `app/android/app/src/androidTest/…/ConnectPageTest.kt`:
    `Page(sc).eval` and `waitFor` in place of its private copies.
  - The sweep: the app tests' other private waits (none found yet);
    the app kit's waits named where the app tests are documented.
- **Tests:** a main-thread stall of 6 s planted before the first `eval`:
  the old class fails, the new passes; `make app-emulator-test`.
- **CHANGELOG:** none: `androidTest` is not shipped.
- **Commit:** `test(app): …`
- **Verification:** the plant; `make app-emulator-test` once whole.

### Block 17: DiscoveryReconnect

- **Goal:** the moved Cube's wait holds once the Cube is there,
  however loaded the host.
- **Changes:**
  - First the cause: `Connections()` and the reconnect's tries at the
    timeout, with a planted second connect and a planted slow reconnect.
  - `internal/server/discovery_test.go`: the condition counts the
    connections since the move, or waits for the reconnect's own event,
    within the kit's scaled wait; the sweep: the discovery tests with the
    same wait take it.
- **Tests:** the plants: old fails, new passes, three runs each;
  `-race` at scale 2, `-count=5`.
- **CHANGELOG:** none where only tests change.
- **Commit:** `test(server): …`
- **Verification:** `go test ./internal/server/...`; `make race` for it.

### Block 18: HostNoise

- **Goal:** the UI guard fails a test on the page's errors,
  not on a change of the host's network.
- **Changes:**
  - First whether a Chromium launch option keeps it from seeing the host's
    network changes; else `tools/ui-test/conftest.py`'s guard lists
    `net::ERR_NETWORK_CHANGED` as the host's, with its reason.
  - The sweep: CI's and the soak's failures on console lines of the host
    rather than the page.
  - `docs/ui-testing.md` section 9.
- **Tests:** a planted `net::ERR_NETWORK_CHANGED` line: the old guard fails,
  the new passes; a planted other console error still fails.
- **CHANGELOG:** none: `tools/` is not shipped.
- **Commit:** `test(ui-test): …`
- **Verification:** the plants; the whole UI suite once in one case.

### Block 19: RefusedSchemes

- **Goal:** a colour scheme change whose save met a 401 goes back,
  as a setting's does since #498, and no sign-in sends it later (D19-B).
- **Changes:**
  - `internal/server/ui/login.js`, `theme.js`: the schemes that hold, kept
    beside the settings' (`prefsSync.held`); a refused schemes push taken
    back and drawn.
  - The kit: whether the server holds the user's schemes, beside
    `server_holds_settings`, one helper if it fits both.
  - `docs/ui.md`.
- **Tests:** a refused scheme with the server holding schemes and holding
  none: the old page sends it at the sign-in, the new does not.
- **CHANGELOG:** a fragment under Fixed.
- **Commit:** `fix(ui): …`
- **Verification:** the four cases of the touched files.

### Block 20: TicketSwitch

- **Goal:** a stream is opened only with a ticket asked for its own Cube.
- **Changes:** `internal/server/ui/app.js` `connectEvents`: the ticket is
  used for the Cube it was asked for; a switch meanwhile drops it and asks
  for the shown Cube's.
- **Tests:** a ticket held across a Cube switch: the old page's console
  shows the 401, the new opens the shown Cube's stream.
- **CHANGELOG:** a fragment under Fixed.
- **Commit:** `fix(ui): …`
- **Verification:** the four cases of the touched files.

### Block 21: LatePairingRead

- **Goal:** a pairing read older than a join's event does not drop the
  joined device.
- **Changes:** `internal/server/ui/src/cubes/flow.ts` `apply()`: an answer
  asked before the last pairing event does not replace what the event
  brought.
- **Tests:** a pairing read whose body the page reads after the join's
  event: the old page drops the device, the new keeps it.
- **CHANGELOG:** a fragment under Fixed.
- **Commit:** `fix(ui): …`
- **Verification:** `make ui-check`; the four cases of the touched files.

### Block 22: FollowUpWindow

- **Goal:** a test that counts the lines the fake Cube received is not
  overtaken by the follow-up's re-reads.
- **Changes:**
  - The sweep: the tests that compare the fake's lines exactly
    (`sameLines`, `radioSince` and the like) in a rig whose follow-up keeps
    `DefaultFollowUpDelays`.
  - The rig's options set `FollowUpDelays` where the test does not check a
    re-read, as `confirm_test.go` does; a test that checks one sets its own.
  - `docs/testing.md`, the window the test should set.
- **Tests:** the copy tests at a quarter CPU under QEMU, or a planted
  15 s past the copy: old fails with the extra `c:`, new passes, three runs each.
- **CHANGELOG:** none where only tests change.
- **Commit:** `test(server): …`
- **Verification:** `go test ./internal/server/...`; `-race` at scale 2.

### Block 23: OneChange

- **Goal:** a UI test that types a value commits it once,
  as a person's typing and leaving the field does.
- **Changes:**
  - `tools/ui-test/helpers.py`: a helper that fills a field and commits it
    with one change (the blur's, or the event's with the focus kept).
  - The 11 pairs take it; the dismissed sign-in test states the push it needs.
  - The idioms guard counts a fill followed by a synthetic `change`,
    its list at the counts left.
  - `docs/ui-testing.md` section 1, `docs/testing.md`.
- **Tests:** the touched tests count one push or one save where they
  counted the first; a planted second change fails the helper's check.
- **CHANGELOG:** none: `tools/` is not shipped.
- **Commit:** `test(ui-test): …`
- **Verification:** the touched files in the four cases; the whole suite
  once in one case.

### Block 24: TestEnv

- **Goal:** no make target runs the tests against the checkout's `.env`.
- **Changes:** `Makefile`: `test` sets `MASSIMO_ENV_FILE=/dev/null`
  as `race` and `test-armv6` do; the sweep: every target that runs `go test`
  or a server; `docs/testing.md`'s commands.
- **Tests:** a planted `.env` naming an unreachable Cube: `make test`
  reads it before, not after.
- **CHANGELOG:** a fragment: the `Makefile` is shipped.
- **Commit:** `build(make): …`
- **Verification:** `make test` once; `check`.

### Block 25: AppClock

- **Goal:** the app's unit tests check order and outcome, not elapsed time.
- **Changes:** `AddressesTest`: the pick's choice checked against the
  delays' order, through a clock or latch the test controls;
  the sweep: the app's JVM tests that bound wall-clock time.
- **Tests:** a planted 1.5 s stall of the test's thread: old fails,
  new passes, three runs each.
- **CHANGELOG:** none: the app's tests are not shipped.
- **Commit:** `test(app): …`
- **Verification:** the app's JVM tests (`./gradlew test`).

### Block 26: EmulatorBoot

- **Goal:** the emulator's first boot fails a run only where the emulator
  is broken, not where the host is slow.
- **Changes:**
  - First the measurement (D25-A): where the first setup's time goes, on CI
    and on a host at a load of 30, from `run.sh`'s log and the emulator's.
  - Then the fix it shows, in `tools/app-emulator/run.sh` and CI's job,
    recorded in a NOTE; `tools/app-emulator/README.md`.
- **Tests:** the measurement's runs; the emulator suite once whole on CI.
- **CHANGELOG:** a fragment where `.github/` changes.
- **Commit:** `ci(android): …` or `test(app-emulator): …`
- **Verification:** `make app-emulator-test`; `make actionlint`.

### Block 27: HeldChild

- **Goal:** a test that needs its child process running checks while it
  surely runs, and lets it exit when the test says.
- **Changes:**
  - `internal/install/windows_exit_test.go`: `startChild`'s child lives until
    the test lets it go (its stdin closed, or a line the test writes),
    with a ceiling for a test that never does;
    `TestWriteAtomicOverAnExitingImage` lets it go as `writeAtomic` starts,
    so that the write meets the image while it is still held.
  - The sweep: the other uses of `startChild` and every test that starts a
    child with a fixed life (the update's and the service's tests).
  - `docs/testing.md`, the window the test should set.
- **Tests:** a planted second before the rename check: the old test fails
  with "<nil>, want access denied", the new passes, three runs each;
  the Windows test binary through interop, cross-compiled.
- **CHANGELOG:** none where only tests change.
- **Commit:** `test(install): …`
- **Verification:** `GOOS=windows go vet ./...`; the package's tests on
  Windows through interop.

### Block 28: ScaleByLoad

- **Goal:** a local run on a loaded host waits as long as the load needs,
  without a test of its own saying so.
- **Changes:** `internal/testkit`: where `MASSIMO_TEST_SCALE` is not set,
  the scale follows the host's load per core (Block 26's rule for the
  emulator's boot), read once; an explicit value wins, CI's runners stay at 1;
  the scale used named in a wait's failure; `docs/testing.md`.
- **Tests:** a planted load (or a planted slow connect) fails the rig's start
  at scale 1 and passes with the load's scale; the kit's own tests.
- **CHANGELOG:** none: the kit is a test package.
- **Commit:** `test(testkit): …`
- **Verification:** `go vet` ×3; CI.

### Block 29: QueueDone

- **Goal:** whoever holds a command's result never finds it pending.
- **Changes:** `internal/engine/queue.go`: `Run` clears the in-flight entry
  under its lock before it sends the result; `TestQueueConcerns`' wait
  after `Wait` becomes a direct check; a test that `Pending` and `Concerns`
  are false at once after `Wait`. `dueNow`'s failure names the room's last
  unconfirmed outcome and its why.
- **Tests:** a planted 100 ms between the result and the clear: the old order
  fails the new engine test and `TestNewerWriteReplaces` 3 of 3, the new
  order passes.
- **CHANGELOG:** a fragment under Fixed.
- **Commit:** `fix(engine): …`
- **Verification:** `go vet` ×3; CI; into `maint/0.17`, merged upward.

### Block 30: HeldHold

- **Goal:** a test that acts during a queue hold holds it itself.
- **Changes:** an unexported option for the tests (`holdGate`) that the
  queue's `OnHold` calls after the hold's event; the kit's `r.holdQueue()`
  and `r.queueHeld()` beside `fc.HoldApply()`, the release a cleanup before
  the server's stop; the superseded test takes them; the sweep: other tests
  acting during a queue hold; `docs/testing.md`'s "The queue's hold" rewritten.
- **Tests:** a planted second before the newer PUT, and before `queueHeld`:
  the old test fails, the new passes, 3 runs each.
- **CHANGELOG:** a fragment where `server.go` or `runtimes.go` changes.
- **Commit:** `test(server): …`
- **Verification:** `go vet` ×3; CI.

### Block 31: LoadFound

- **Goal:** the four tests that failed under load fail for no reason but
  their own.
- **Changes:** each investigated first, its cause shown by a plant; a cause
  in the product is reported, not fixed here; each pattern's fix is the kit's,
  every place found takes it.
- **Tests:** each plant: old fails, new passes, 3 runs.
- **CHANGELOG:** where a shipped file changes.
- **Commit:** `test(…): …` per pattern.
- **Verification:** `go vet` ×3; CI.

### Block 32: PageTimers

- **Goal:** a UI test that counts what the page draws holds the page's own
  timers meanwhile.
- **Changes:** first the cause of the failure, the minute tick or another;
  the kit's `held_timers` (or a helper beside it) holds the parts' minute
  tick; the sweep: the tests that count draws or events within a window;
  `test_limits.py`'s held PUT investigated the same way, its pattern's fix
  the kit's (a held route's release waited for);
  `docs/ui-testing.md` section 1, `docs/testing.md`.
- **Tests:** a planted tick inside the window: the old test fails, the new
  passes, 3 runs.
- **CHANGELOG:** none: `tools/` is not shipped.
- **Commit:** `test(ui-test): …`
- **Verification:** the idioms guard; CI.

### Block 33: LoadScaleUi

- **Goal:** a UI run on a loaded host waits as long as the load needs,
  and CI's runners wait at 1.
- **Changes:** `tools/ui-test/run.sh`: where `UI_TEST_SCALE` is unset,
  the testkit's rule (load per core above 1, at most 8), printed in the run's
  header; `ci.yml`: both scales 1 for the workflow where a step sets none;
  `docs/testing.md`, `docs/ui-testing.md`, `GUIDELINES/project/CI.md`.
- **Tests:** a planted load gives the scale, an explicit value wins; a UI test
  that fails at scale 1 under a planted delay passes at the load's.
- **CHANGELOG:** a fragment: `.github/` is shipped.
- **Verification:** `make actionlint`; the idioms guard.

### Block 34: ClientReady

- **Goal:** one helper waits for a connected client.
- **Changes:** a kit helper (no import cycle for a package's internal tests);
  the four copies go; the sweep: other hand-written waits for the connect.
- **Tests:** the touched packages compile; one proof the helper fails as the
  copies did.
- **Verification:** `go vet` ×3.

### Block 35: DeadlineBounds

- **Goal:** a deadline set by the product is checked between the moments the
  test saw, not within a window of the clock.
- **Changes:** a kit helper; `TestAHeldConnectionResumes` takes it; the sweep:
  tests that compare a deadline or an age with `time.Now()` and a margin.
- **Tests:** a planted pause between the hold and the check: old fails,
  new passes, 3 runs.
- **Verification:** `go vet` ×3.

### Block 36: ExpiryProof

- **Goal:** a test that expects a ticket refused cannot pass by its age.
- **Changes:** the rig holds the tickets' clock, or the test checks the reason;
  the sweep: other refusals that a deadline would give too.
- **Tests:** a planted minute before the redeem: old passes though the
  revocation is broken, new fails it; with the revocation whole, it passes.
- **Verification:** `go vet` ×3.

### Block 37: OwnPreconditions

- **Goal:** no test meets a window's warning or the server's poll it did not set.
- **Changes:** the kit sets the window limits for every UI test file, or the
  window's times where a test needs them; the poll test sets the server's
  poll with `server_holds_settings`; the sweep for both.
- **Tests:** a planted window time in a test that counts: old fails,
  new passes; a planted server poll: old fails, new passes, 3 runs.
- **Verification:** the idioms guard; the touched tests' plants.

### Block 38: KitCopies

- **Goal:** one kit helper lets a held route go.
- **Changes:** the three `let_go` copies take `released`, or say why not;
  the dead branch and the unused import go.
- **Tests:** the touched tests' plants where behaviour could change.
- **Verification:** the idioms guard; `py_compile`.

### Block 39: GuardGap

- **Goal:** the guard counts a fill and a synthetic change of the same locator
  with statements between.
- **Changes:** `tools/ui-test/idioms/`: the count, its tests, its list.
- **Tests:** a planted pair with a statement between: old misses, new counts.
- **Verification:** `go test ./tools/ui-test/idioms/`.

### Block 40: FakeProtocol

- **Goal:** the fake does what the Cube does at `r:`, and every builder is
  tested byte for byte.
- **Changes:** the fake clears the listed devices' error flags at `r:` and
  leaves `acknowledgedOnly`; a `cube.CmdConfig` builder replaces the hand-built
  `c:`; byte-for-byte tests of the six builders, against captured lines where
  there are any, else the documented form, saying so.
- **Tests:** `TestFakeHandlesEveryCommand` checks `r:`'s effect; the protocol's
  tests.
- **CHANGELOG:** a fragment where shipped code changes.
- **Verification:** `go vet` ×3.

### Block 41: KitNotShipped

- **Goal:** the test kit asks for no CHANGELOG fragment.
- **Changes:** `GUIDELINES/config.ini`'s `project.shipped` and its comment;
  `AGENTS.md` and `GUIDELINES/README.md` regenerated.
- **Tests:** `changelog.sh check` on a kit-only commit passes.
- **Commit:** `chore(config): …`
- **Verification:** `check`.

### Block 42: PollEndsWithConnection

- **Goal:** a close or a `Reconnect` while a poll waits for its reply redials
  at once.
- **Changes:** `internal/cubelan/client.go`: a connection's end ends a pending
  reply, so that the poll returns and the loop reads it, with no double close;
  `awayWait` and `regreeted` (Block 31) say where they no longer need the
  reply timeout, and keep their meaning.
- **Tests:** the fake silent for a poll, then closed: the old client redials
  after the reply timeout, the new at once, 3 runs each; the same for
  `Reconnect`.
- **CHANGELOG:** a fragment under Fixed.
- **Verification:** `go vet` ×3; `-race` of the touched tests.

### Block 43: EmulatorLooseEnds

- **Goal:** the emulator's open points measured, and fixed where the
  measurement shows a fix.
- **Changes:** first the measurement: SystemUI's kills under load, with 2 and 4
  CPUs; the two CI failures from their logs and artifacts, where they remain;
  then the radio's log in the device log, the CPUs if they pay, the README's
  opening; a failure whose cause is not found is recorded.
- **Tests:** the measurement's runs.
- **CHANGELOG:** a fragment where `.github/` changes.
- **Verification:** `shellcheck`; `go test ./tools/app-emulator/...`.

### Block 44: NiceLocal

- **Goal:** a local test run gives way to the host's normal work.
- **Changes:** `Makefile`: the test targets that run on the host (`test`,
  `race`, `test-armv6`, `fuzz`) run at `nice -n $(TEST_NICE)`, 10, and 0
  where `CI` is set; `tools/ui-test/run.sh` takes the same niceness once for
  itself and its children and names it in its first line; neither
  `app-emulator-test` nor the Docker targets; the contract's "Tests": an
  agent's local `go test` outside `make` runs at `nice -n 10`;
  `docs/testing.md`, `tools/ui-test/README.md`.
- **Tests:** `make -n` shows the niceness locally and none with `CI=true`;
  `TEST_NICE` overrides it; the UI run's processes read their niceness.
- **CHANGELOG:** a fragment: the `Makefile` is shipped.
- **Commit:** `build(make): …`
- **Verification:** `check`.

### Block 45: EnrollStrict

- **Goal:** a run whose fingerprint enrollment did not run fails,
  whether strict or not.
- **Changes:** `tools/app-emulator/run.sh`: the enrollment's tally always
  strict; the suite's as before; `tools/app-emulator/README.md`.
- **Tests:** an enrollment planted without results: the old non-strict run
  goes on to the suite, the new one stops with the message; `shellcheck`.
- **CHANGELOG:** none: `tools/` is not shipped.
- **Commit:** `test(app-emulator): …`
- **Verification:** `go test ./tools/app-emulator/...`.

### Block 46: ScaledWaits

- **Goal:** a UI test's wait follows `UI_TEST_SCALE`.
- **Changes:** the kit's default timeout and the page's and expectations'
  waits scaled (a context default where it covers them), so that the literal
  `timeout=` values go; the hand-written loops take the kit's waits;
  `api_call`'s timeout scaled; the idioms guard counts a literal timeout of
  1000 ms or more and a `time.time() +` loop, its lists at what is left and
  why; `docs/ui-testing.md` section 1, `docs/testing.md`.
- **Tests:** a planted slow answer past 10 s at scale 2: old fails, new
  passes, 3 runs; the guard fails on a planted literal timeout.
- **CHANGELOG:** none: `tools/` is not shipped.
- **Commits:** `test(ui-test): …`, the guard with the kit's change.
- **Verification:** the idioms guard; the plants; CI runs the suite.

### Block 47: PushKitNotShipped

- **Goal:** `internal/push/pushtest/` asks for no CHANGELOG fragment.
- **Changes:** `GUIDELINES/config.ini`'s `project.shipped` and its comment;
  the contract's version, `AGENTS.md` and `GUIDELINES/README.md` regenerated.
- **Tests:** `changelog.sh check --staged --strict` on a change of the package
  alone asks for no bullet.
- **Commit:** `chore(config): …`
- **Verification:** `check`.

### Block 48: LiveReplies

- **Goal:** a test's connection that must stay up does not end
  for a reply later than 50 ms.
- **Changes:** `internal/testkit`: a reply wait for a connection that must
  stay up, a second or more and scaled;
  the three places AP ChangeRaces named and each other use of the short wait
  on a connection that must stay up take it;
  the short wait stays where a test waits out a silent fake;
  `docs/testing.md`.
- **Tests:** a reply planted late: the old wait ends the connection,
  the new one keeps it, 3 runs.
- **CHANGELOG:** none: the test kit and tests are not shipped.
- **Commit:** `test(cubelan): …`
- **Verification:** `go vet`; the plant; CI.

### Block 49: RestorePlan

- **Goal:** `test_dialog_plans_the_restore` passes in the soak.
- **Changes:** the cause of both failures found first,
  from the soaks' logs and the test's order among the others;
  the fix at the cause, a kit helper where it is a pattern,
  with each other test that has it.
- **Tests:** a plant that reproduces a failure:
  old fails, new passes, 3 runs.
- **CHANGELOG:** a fragment only where shipped code changes.
- **Commit:** `test(ui-test): …`, or `fix(…): …` where the cause is shipped.
- **Verification:** the plant; CI.
  A cause that needs a product decision stops the block, with a gate.

### Block 50: SwitchesAfterValue

- **Goal:** no switch can be pressed before its stored value is shown.
- **Changes:** into `maint/0.17`:
  one helper in the page for a switch whose value is read after it is drawn,
  disabled until then;
  the three switches above and each other switch with the pattern use it;
  `test_integrations_may_ask_keeps_the_focus` waits for the switch enabled;
  the kit's held writes are aborted at cleanup, not let through;
  the docs that describe the kit.
- **Tests:** the plant: the old test fails and the new one passes, 3 runs,
  at 1100-en and 390-de;
  a test that the switch is disabled until its setting is read.
- **CHANGELOG:** a fragment under Fixed.
- **Commit:** `fix(ui): …`, the kit's change with its test.
- **Verification:** the touched UI tests by name; CI.
  Its pull request goes against `maint/0.17`;
  once the owner has merged it, `maint/0.17` is merged upward into `main`
  and `main` into the first pull request's branch.

### Block 51: LogOwnLine

- **Goal:** the log's tests pass whatever lines earlier test files left
  in the server's log.
- **Changes:** `tools/ui-test/test_log.py`:
  the names test holds a state line of its own,
  with the kit's `StubLog`, `log_event` and `isolate_log`;
  `test_log_filters` no longer depends on which lines the server holds
  for the first room's RT or WT;
  each other test that takes the server's newest line alike.
- **Tests:** the other test's line planted, or the soak's order:
  the old tests fail and the new ones pass, 3 runs.
- **CHANGELOG:** none: `tools/` is not shipped.
- **Commit:** `test(ui-test): …`
- **Verification:** the plant; CI.
  It goes with Block 49 into a pull request against `main`.

### Block 52: VwtDraws

- **Goal:** `test_vwt_settings_kept_and_the_disk_opens_them` passes in the soak.
- **Changes:** the cause first, from the soak's log:
  where the `config` event after the poll comes from,
  and why the form draws on it;
  then the fix at the cause: a kit helper where it is a pattern,
  with each other test that has it.
- **Tests:** a plant that reproduces the failure:
  old fails, new passes, 3 runs.
- **CHANGELOG:** a fragment only where shipped code changes.
- **Commit:** `test(ui-test): …`, or `fix(ui): …` where the page draws
  without a cause.
- **Verification:** the plant; CI.
  A cause that needs a product decision stops the block, with a gate.
  Second pull request.

### Block 53: GuardAndScale

- **Goal:** only test files import `internal/push/pushtest`,
  and the two tests' windows follow the scale.
- **Changes:** the guard of the kit's imports covers `pushtest` too;
  `TestAStaleCubeAfterTheHold`'s hold is scaled,
  and its check made on the state its wait saw;
  `TestReachedAfterTheContextEnds`'s context and the fake's delay are scaled
  alike;
  each other test with an unscaled window of the same kind;
  `docs/testing.md`.
- **Tests:** for each a plant, old against new, 3 runs.
- **CHANGELOG:** none: the guard and tests are not shipped.
- **Commit:** `test(…): …`
- **Verification:** `go vet`; the plants; CI.
  Second pull request, on Block 47.

### Block 54: EmulatorTexts

- **Goal:** the emulator's texts say which image their figures are of.
- **Changes:** `tools/app-emulator/README.md`, "The results":
  the size that `KEEP=1` keeps, named by its image, or measured again;
  `.github/workflows/ci.yml`, the emulator job's comment:
  the durations of CI's runs on the present image, with their count.
- **Tests:** none: texts; the durations come from CI's list of runs.
- **CHANGELOG:** none.
- **Commit:** `docs(app-emulator): …`
- **Verification:** the guidelines check; CI.
  Second pull request.

### Block 55: HeldWriteKept

- **Goal:** no UI test's cleanup lets a write that it held through to the server.
- **Changes:** `test_update.py::test_update_asks_in_the_page` keeps the held
  POST's route and ends with the kit's `unhold`;
  each other test that holds a write without keeping its route;
  where it is a pattern, a helper of the kit or a guard,
  documented in `docs/ui-testing.md`.
- **Tests:** a plant: the held POST reaches the server before the fix
  and not after it, 3 runs.
- **CHANGELOG:** none: `tools/` is not shipped.
- **Commit:** `test(ui-test): …`
- **Verification:** the plant; the idioms guard; CI.
  Second pull request.

### Block 56: ReadBeforeFixed

- **Goal:** no UI test takes a control's "disabled"
  for the sign that its setting is read.
- **Changes:** `test_announce_setting.py::test_announce_fixed`,
  `test_limits.py`'s test of the thresholds that a flag decides
  and `test_cube_intervals.py`'s of the interval that a flag decides
  wait for what the read gives, through a helper of the kit,
  documented in `docs/ui-testing.md`;
  each other test that takes "disabled" for "read".
- **Tests:** a plant that holds the settings' read back past the first check:
  old fails, new passes, 3 runs.
- **CHANGELOG:** none: `tools/` is not shipped.
- **Commit:** `test(ui-test): …`
- **Verification:** the plant; the idioms guard; CI; the soak.
  Second pull request.

### Block 57: IconSigns

- **Goal:** `test_icon_choice.py::test_the_choice_in_my_settings`
  passes in the soak.
- **Changes:** the cause first, from the soak's log and a plant;
  then the fix at the cause, a helper of the kit where it is a pattern,
  with each other test that has it.
- **Tests:** a plant that reproduces the soak's failure:
  old fails, new passes, 3 runs.
- **CHANGELOG:** a fragment only where shipped code changes.
- **Commit:** `test(ui-test): …`, or `fix(ui): …` where the page is at fault.
- **Verification:** the plant; CI; the soak.
  A cause not found, or one that needs a product decision,
  stops the block, with a gate.
  Second pull request.

### Block 58: UnchangedWrite

- **Goal:** a configuration write that changes nothing is followed no longer
  than needed to see that;
  the follow-up of every other write stays as it is.
- **Changes:** `internal/server` (`followup.go`, `confirm_config.go`):
  where the C line already holds every value written,
  each of the write's radiograms decodes
  and no earlier change of the device is still awaited,
  the follow-up of the device ends at its first re-read;
  the comments and documents that describe the follow-up.
- **Tests:** with the fake Cube: an unchanged write is re-read once;
  a value changed and changed back before the device has taken the change,
  a write that does not decode and a write that changes a value
  are followed as before.
- **CHANGELOG:** a fragment under `Changed`.
- **Commit:** `fix(server): …`
- **Verification:** the tests by name, old against new; `go vet`; CI.
  A pull request of its own against `main`.

### Block 59: NewerWrite

- **Goal:** a re-read counts only for the follow-up that was due for it;
  a write that arrives meanwhile keeps all its re-reads.
- **Changes:** `internal/server/followup.go` (`followUpStep`):
  the entry that is due is remembered,
  one that has replaced it is neither counted nor ended,
  and the open writes are not judged as at their last re-read;
  `structureStep` and `confirmStep` checked for the same pattern,
  and what is found reported.
- **Tests:** with the fake Cube, a write that arrives while its device
  is re-read: old fails, new passes, 3 runs.
- **CHANGELOG:** a fragment under `Fixed`.
- **Commit:** `fix(server): …`
- **Verification:** the test by name; `go vet`; CI.
  A pull request of its own into `maint/0.17`.

### Block 60: LineBreaks

- **Goal:** the guidelines check warns no more of the lines
  that v1.12's run NOTE lists (findings 3 and 4).
- **Changes:** `docs/testing.md`, `docs/ui-testing.md`, `docs/api-v1.md`
  and `docs/proxy.md`: those lines broken anew, no word changed.
- **Tests:** none: texts; the guidelines check before and after.
- **CHANGELOG:** none.
- **Commit:** `docs: …`, one commit.
- **Verification:** the guidelines check; CI.
  A pull request of its own against `main`.

### Block 61: WhoChoice

- **Goal:** `test_the_who_choice_follows_another_user_without_a_sign_out`
  passes by its cause.
- **Changes:** the cause first, from the run's log and a plant;
  then the fix at the cause, a helper of the kit where it is a pattern,
  with each other test that has it.
- **Tests:** a plant that reproduces the failure: old fails, new passes, 3 runs.
- **CHANGELOG:** a fragment only where shipped code changes.
- **Commit:** `test(ui-test): …`, or `fix(ui): …` where the page is at fault.
- **Verification:** the plant; CI.
  A cause not found, or one that needs a product decision,
  stops the block, with a gate.
  A pull request of its own into `maint/0.17`.

### Block 62: WatchKept

- **Goal:** a room whose structure change is read back is left out of the room
  checks until the change is done or not confirmed,
  also while a check of it is under way.
- **Changes:** `internal/server/structure.go` (`structureStep`):
  a due watch stays on the list while it is checked,
  takes its next time there,
  and leaves it before the change's line is logged.
- **Tests:** with the fake Cube, a last check whose reconnect waits behind
  another command: old fails, new passes, 3 runs.
- **CHANGELOG:** a fragment under `Fixed`.
- **Commit:** `fix(server): …`
- **Verification:** the test by name; `go vet`; CI.
  A pull request of its own into `maint/0.17`.

### Block 63: LogWhoFollows

- **Goal:** a log shown before who is in is known
  shows its who choice once it is, for a user who may have it.
- **Changes:** `internal/server/ui/src/log/`:
  nothing is recorded as read while nobody is known,
  and the users are asked for when who is in arrives or changes
  while the log is shown;
  the page swept for other reads with the same pattern, and what is found
  reported.
- **Tests:** a UI test with the read of who is in held back,
  the log opened before it answers: old fails, new passes, 3 runs.
- **CHANGELOG:** a fragment under `Fixed`.
- **Commit:** `fix(ui): …`
- **Verification:** the test by name; `make ui-check`; CI.
  A pull request of its own into `maint/0.17`.

### Block 64: SignInReadsFirst

- **Goal:** the page shows no state in which a sign-in's card has closed
  and who is in is not known.
- **Changes:** `internal/server/ui/login.js` (`finishSignIn`, `afterLogin`):
  who is in is read before the card closes, as for the first owner;
  a read that fails ends the sign-in as it does now;
  the page's start, and each other way that closes the card,
  checked for the same order;
  the comments and documents that describe it.
- **Tests:** a UI test with the read of who is in held after a sign-in:
  the card stays until it answers; old fails, new passes, 3 runs.
  Block 63's behaviour stays covered, its test adapted.
- **CHANGELOG:** a fragment under `Fixed`.
- **Commit:** `fix(ui): …`
- **Verification:** the tests by name; `make ui-check`; CI.
  A pull request of its own into `maint/0.17`.

### Block 65: HoldLetsGo

- **Goal:** a request that reaches the kit's held route
  after the test's cleanup fails nothing,
  and the log's wait for who is in is tested.
- **Changes:** `tools/ui-test/helpers.py`
  (`hold`, and each handler the sweep finds with the same pattern);
  the kit's description in `docs/ui-testing.md`.
- **Tests:** the late request made to happen: old fails, new passes, 3 runs.
  The log with nobody known after a failed read of who is in:
  fails without Block 63's fix, passes with it.
- **CHANGELOG:** none, tests only.
- **Commit:** `test(ui-test): …`
- **Verification:** the tests by name in the four cases;
  `main`'s idiom guard on a trial merge; CI.
  A pull request of its own into `maint/0.17`,
  its text written and checked as its commit.

### Before each pull request

The branch merges `origin/main`;
`GUIDELINES/shared/tools/check` passes;
the pull request's text in commit form, a block's proofs in it.

## Proposed commit message

The plan: `chore(aps): +SteadyTests v1.0, +ANALYSIS SteadyTests`;
its revision: `chore(aps): +SteadyTests v1.1, +ANALYSIS SteadyTests eval_and_soak`,
onto `maint/0.17`, then `merge: maint/0.17 into main, with SteadyTests v1.1`;
v1.2: `chore(aps): +SteadyTests v1.2`, onto `maint/0.17`,
then `merge: maint/0.17 into main, with SteadyTests v1.2 and #498`;
v1.3: `chore(aps): +SteadyTests v1.3`, onto `maint/0.17`,
then `merge: maint/0.17 into main, with SteadyTests v1.3`;
v1.4: `chore(aps): +SteadyTests v1.4`, onto `maint/0.17`,
then `merge: maint/0.17 into main, with SteadyTests v1.4`;
v1.5: `chore(aps): +SteadyTests v1.5`, onto `maint/0.17`,
then `merge: maint/0.17 into main, with SteadyTests v1.5`;
v1.6: `chore(aps): +SteadyTests v1.6`, onto `maint/0.17`,
then `merge: maint/0.17 into main, with SteadyTests v1.6`;
v1.7: `chore(aps): +SteadyTests v1.7`, onto `maint/0.17`,
then `merge: maint/0.17 into main, with SteadyTests v1.7`;
v1.8 and v1.9: `chore(aps): +SteadyTests v1.8`
and `chore(aps): +SteadyTests v1.9`, onto `maint/0.17`,
then `merge: maint/0.17 into main, with SteadyTests v1.9`;
v1.10: `chore(aps): +SteadyTests v1.10`, onto `maint/0.17`,
then `merge: maint/0.17 into main, with SteadyTests v1.10`;
the analysis of left-open items: `chore(aps): +ANALYSIS LeftOpen`,
likewise;
v1.11: `chore(aps): +SteadyTests v1.11`, onto `maint/0.17`,
then `merge: maint/0.17 into main, with SteadyTests v1.11`;
v1.12: `chore(aps): +SteadyTests v1.12`
and `chore(aps): +ANALYSIS LeftOpen`, onto `maint/0.17`,
then `merge: maint/0.17 into main, with SteadyTests v1.12`;
v1.13: `chore(aps): +SteadyTests v1.13`, onto `maint/0.17`,
then `merge: maint/0.17 into main, with SteadyTests v1.13`;
v1.14: `chore(aps): +SteadyTests v1.14`, onto `maint/0.17`,
then `merge: maint/0.17 into main, with SteadyTests v1.14`;
v1.15: `chore(aps): +SteadyTests v1.15`, onto `maint/0.17`,
then `merge: maint/0.17 into main, with SteadyTests v1.15`;
v1.16: `chore(aps): +SteadyTests v1.16`, onto `maint/0.17`,
then `merge: maint/0.17 into main, with SteadyTests v1.16`;
v1.17: `chore(aps): +SteadyTests v1.17`, onto `maint/0.17`,
then `merge: maint/0.17 into main, with SteadyTests v1.17`.

Block 1:

```
test(ui-test): Three tests wait for the moment they check

For AP SteadyTests v1.0, Block 1 (D1-A): the resync test waits on the
new start's own data, which its old wait never compared as it meant
to; the event test waits for the reboot read queued behind the
settings read; the sign-in test waits for the stream the page's
restart opens, not the one it closes.

Key changes:
- tools/ui-test/test_maint_updates.py: two tests' waits.
- tools/ui-test/test_sign_in_resend.py: the second ticket.
- No CHANGELOG bullet: tools/ is not shipped.

Assisted-by: claude-code:claude-opus-5-5
```

## Change History

- v1.0 (2026-11-26): first revision, from the owner's `PLAN++`
  on the TL;DR gate of 2026-11-26: D1-A, D3-A, D4-A, D5-A; D6 open.
- v1.1 (2026-11-27): from the owner's `PLAN+` on the checkpoint gate of
  2026-11-27, with the authors' rule: Blocks 10 to 14, a pattern each,
  from the run's NOTE, the soak's first run and the owner's eight;
  D6-A, D7-A, D8-A, D9-A; D10 and D11 open; v1.0's PR shape after the freeze
  (#466, #467 into `maint/0.17`, #473 against `main`) recorded.
- v1.2 (2026-11-28): from the owner's `PLAN++` with D19-B and D20-A,
  D17-A and D18-A as recommended: Blocks 15 to 21 for the flakes of
  2026-11-28 (AP MobileApp's, AP ErrorCodes') and the page defects found by
  Block 11, #473's CI fix and #498; the NOTEs' D10-A, D11-A, D14-A, D15-A
  named; two pull requests, against `main` and into `maint/0.17`.
- v1.3 (2026-11-28): from the owner's D21-A, D22-A and D23-A on v1.2's
  completion gate: Blocks 22 to 26 for v1.2's findings outside the plan,
  the app's two to AP MobileApp; D24 and D25 open.
- v1.4 (2026-11-29): from the owner's `PLAN++` with D24-A, D25-A and D26-A:
  Block 27 for a Windows test's child that outlived its fixed life;
  Blocks 22 to 27 in one pull request against `main`.
- v1.5 (2026-11-30): from the owner's "all A" on v1.5's TL;DR gate:
  Blocks 28 to 32 for the load flakes of 2026-11-29 and AP ServerLimits'
  D23 and D24; Block 29 into `maint/0.17`, the rest against `main`.
- v1.6 (2026-12-04): from the owner's `PLAN++ D35-B` after v1.5's completion
  gate, the others as recommended: Blocks 33 to 43 for its open points,
  D33-A, D34-A, D35-B and D36-A; no push and no pull request, which the gate
  did not state.
- v1.7 (2026-12-04): from the owner's `EXEC as recommended` on the evaluation
  of running tests at nice: Block 44, D37-A, and D38-A for Block 43's load.
- v1.8 (2026-12-04): from the owner's `EXEC as recommended` on v1.7's
  completion gate: Blocks 45 to 47 for its open points, D39-A to D43-A;
  D44 open.
- v1.9 (2026-12-05): from the owner's `PLAN++ as recommended`
  with D44-A to D47-A on the soak's gate:
  Blocks 48 to 50 for AP ChangeRaces' short waits, the restore dialog's
  soak failures and the switches pressed before their value;
  D48, the emulator's refused logout, open.
- v1.10 (2026-12-06): from the owner's `EXEC D49-A D50-A`, `EXEC clear`
  and `PLAN++` on v1.9's completion gate:
  Blocks 51 to 53, D49-A and D50-A, D51-A and D52-A as recommended;
  D48-A recorded.
- v1.11 (2026-12-07): from the owner's `EXEC` to make the second pull request
  ready, "F3 as proposed", "F6 as proposed" and "D57A":
  Blocks 54 and 55; D54-A and D56-A recorded;
  D58, the soak's two failures, open.
- v1.12 (2026-12-07): from the owner's "D58A", "59B in a separate PR",
  "60A", "61A" and `PLAN++`: Blocks 56 to 58;
  D55 replaced by D59 and D60.
- v1.13 (2026-12-08): from the owner's "62b", "63a", "64b", "66a" and `EXEC`
  on v1.12's completion gate: Blocks 59 and 60;
  D63-A and D66-A recorded, D65's soak checked.
- v1.14 (2026-12-08): from the owner's `PLAN++ D67-A D69-A`:
  Blocks 61 and 62; D68-A recorded.
- v1.15 (2026-12-08): from the owner's `PLAN++ D70-B`: Block 63.
- v1.16 (2026-12-08): from the owner's `PLAN++ D71-A`: Block 64.
- v1.17 (2026-12-08): from the owner's `PLAN++` with Block 65:
  Block 65, D72 to D81 recorded, and the NOTEs folded in:
  - NOTE SteadyTests v1.0: how the run went;
  - NOTE SteadyTests v1.1: the gate's decisions;
  - NOTE SteadyTests v1.1: the refused change and block 7;
  - NOTE SteadyTests v1.2: how the run went;
  - NOTE SteadyTests v1.4: warnings left out of the page;
  - NOTE SteadyTests v1.4: how the run went;
  - NOTE SteadyTests v1.5: how the run went;
  - NOTE SteadyTests v1.7: how the run went;
  - NOTE SteadyTests v1.9: how the run went;
  - NOTE SteadyTests v1.10: how the run went;
  - NOTE SteadyTests v1.12: how the run went;
  - NOTE SteadyTests v1.13: how the run went;
  - NOTE SteadyTests v1.14: how the run went;
  - NOTE SteadyTests v1.15: how the run went;
  - NOTE SteadyTests v1.16: how the run went;
  - NOTE SteadyTests v1.16: the way to main (D72-A).
  The files of v1.2's and v1.7's runs stay
  while the NOTEs of AP MobileApp that name them do.
