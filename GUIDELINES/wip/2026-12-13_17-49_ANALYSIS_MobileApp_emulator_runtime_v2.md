# ANALYSIS: the runtime of the CI job "Android emulator"

Status: evaluated and acted on (section 9).
This revision, of 2026-12-13, changes section 9 alone:
Q4 is measured and decided.
It replaces the first revision, which stays until the owner removes it.
The owner took D197-B, D198-B and D199-A of AP MobileApp on 2026-12-12,
and the split is on main with #717.
Written 2026-12-12 against main at "merge(AppPages/Block-9):
Info shows its facts in the shared list (#695)".
Sources read: `.github/workflows/ci.yml` (jobs `emulator`, `android`,
`changes`, All tests passed), `tools/app-emulator/README.md`, `run.sh`,
`servers.sh`, `fingers.sh`, `pins.sh`, `packaging/app-gradle-cache.sh`,
the Kotlin tests in `app/android/app/src/androidTest/kotlin/ch/metaworx/massimo/`,
`docs/testing.md`, `GUIDELINES/project/CI.md`, and AP MobileApp.
CI data: five passing runs of 2026-12-12 whose artifact `app-emulator-results`
was still kept (JUnit XML and the device's log of every test),
and their job logs and step times.
Nothing was run on this host.

## 1. Summary

- The job takes 15 to 20 minutes, and 898 to 1101 s of that is one step.
  Of the step, the 46 tests are 82 per cent (about 740 s of tests
  and orchestrator gaps).
  The rest is fixed: 106 to 153 s of builds, 5 s of setup, the enrollment's
  31 s and a second Gradle start of 12 s.
- The suite is slow because it is serial on one emulator and each test costs
  16 s on average, not because of one bad test.
  Fixed waits written into the tests are 112 s of it (a 65 s sleep in one test,
  eleven 4 s "no prompt" waits).
  The job is also the longest job of a whole CI run (967 s against 766 s for the
  next, a UI test half),
  so it sets the wall-clock of every run that touches `app/`.
- Reducing alone cannot bring it under about 13 minutes.
  The best option is **splitting into 3 parallel jobs by test class**:
  about 8 minutes instead of 16, for about 8 more runner minutes per run.
  That equals the "Android app" job's 9 minutes, so the emulator would stop
  being the longest job of a run that changes only `app/`.
- Build-then-split is slower than plain splitting by about a minute,
  and saves only one or two runner minutes,
  because the boot already hides under the build.
  A cached AVD snapshot, a larger runner, and two emulators on one runner are
  not worth it (section 5).
- Cheap additions that stand beside the split are the 65 s sleep moved off the
  critical path (about 1 minute) and a re-ordering of `run.sh` (20 to 35 s,
  not measured).

## 2. The options at a glance

Wall-clock is the whole job, from the job's start to its end.
The base is 967 s (16 min), the median of the five runs;
runner minutes are wall-clock times the number of jobs.
The shard figures use the measured per-test times (section 3) and a fixed cost
of about 215 s per job (section 4); both are estimates for the legs,
not measurements of a built split.

| Option | Wall-clock | Runner min | Effort | Risk |
|---|---|---|---|---|
| Today | 16 min | 16 | none | none |
| A. Split by class, N=2 | about 10 min | about 20 | small | low |
| **B. Split by class, N=3** | **about 8 min** | **about 24** | small | low |
| C. Split, N=4 | about 7 min | about 28 | small | low; each leg pays 215 s |
| D. Split, N=6 to 8 | 5.3 to 6.4 min | 35 to 51 | small | the "Android app" job (9 min) is then the floor |
| E. Build-then-split, N=3 | about 9 min | about 22 | large | a new job, an artifact hand-over; slower than B |
| F. Reduce: 65 s sleep off the path | about 15 min | 15 | small to medium | a test's ordering or a server knob |
| G. Reduce: `run.sh` re-ordered (builds in parallel, enrollment while the Go build runs) | 15.5 min (20 to 35 s, not measured) | 15.5 | medium | load on the 4 cores while the emulator boots |
| H. Reduce: one Gradle run for enrollment and suite | 15.7 min (12 to 20 s) | 15.7 | medium | goes against a stated design reason |
| I. Reduce: shorter "no prompt" waits (4 s to 2 s) | 15.6 min (about 22 s) | 15.6 | small | a prompt that comes late is missed |
| J. Reduce: merge tests that repeat a setup | 15 min (about 40 s) | 15 | medium | a failure names less |
| K. AVD snapshot cache | 0 to 30 s | n/a | large | state not verified; the design says no |
| L. Larger runner | unknown | unknown | small | the README measured that more CPUs did not help |
| M. `numShards`/`shardIndex` | like B or worse | like B | small | unbalanced; the tally breaks (section 6) |
| N. Run the suite less often | n/a | less | small | goes against the owner's rule |

Recommended order: B, then F, then G, each its own decision.
A is the choice if runner minutes are dear.
Everything else is dropped or last.

## 3. Per-test findings

Source: the JUnit XML (`test-results/debug/flavors/foss/TEST-*.xml`) of five
passing runs of 2026-12-12 (five different branches and main), 46 tests each,
times in seconds,
the mean of five runs with the smallest and largest in brackets.
The XML time is the instrumentation's own,
from `TestRunner: started` to `finished`, which the device's log confirms.
The orchestrator adds a gap between two tests of 0.5 to 1.3 s, median 1.0,
which is 43 to 45 s in a run.
The sum of the tests is 692 to 743 s, and from the first test's start to the
last test's end 735 to 786 s.

### The slowest tests

| Seconds | Test | Where the time goes (from the code) |
|---|---|---|
| 87.6 (85.8 to 92.1) | `HeldTest.aSessionTheServerEndedIsNotLoggedOut` | a 65 s sleep (`REFUSALS_MS`), 1 s `Host.stamp`, two prompts, about 17 s of steps |
| 31.1 | `TapTest.aCoveredPageMadeAnewWhileHiddenStaysCoveredUntilTheFingerprint` | two `Prompt.none` of 4 s, one prompt passed, activity made anew twice |
| 28.1 | `ForgetAllTest.forgetAllAsksOnceForTwoServers` | two servers added, two logins kept, one prompt |
| 24.7 | `BoundTest.aPasswordsSignInAtTheCardBesideABoundLoginIsTradedAtTheNextTap` | login kept, prompts, a `Prompt.none` |
| 23.6 | `BoundTest.aLoginKeptBeforeBindingAsksThePasswordOnceAndIsReplacedByABoundOne` | same shape |
| 23.6 | `SessionsTest.turnOffWithASessionRevokesTheKeyWithItAndSignsItOut` | login kept, a session, a prompt cancelled, a `Prompt.none` |
| 23.5 | `TapTest.thePageIsCoveredAfterHomeUntilTheFingerprint` | several returns, prompts passed, a `Prompt.none` |
| 20.8 | `CodesTest.aKeyLeftWithItsCodeIsTakenAtTheProbeAndNoToastShows` | a `Prompt.none`, a probe |
| 19.9 | `TapTest.aTapAsksForTheFingerprintAndItsCancelOpensTheCard` | prompt shown and cancelled |
| 19.8 | `BoundTest.aRebindWithTheSwitchOff...ByItsCode` | login kept, rebind |

The fastest are `EnrollTest` (0.6 s, as the finger is enrolled already),
`ConnectPageTest.theConnectPageMayNotAskForAToken` (4.5),
`theBridgeAnswersTheConnectPage` (5.1) and four `ListTest` and `TapTest`
cases at 7 to 8 s.
So a test that only opens the list and checks one thing costs 7 s;
the floor of a test is about 4 s (the connect page's two cases, which
launch the activity and check the bridge).

### Per class (mean of five runs, tests only)

| Class | Tests | Seconds | Share |
|---|---|---|---|
| BoundTest | 9 | 161.7 | 22 % |
| TapTest | 8 | 135.3 | 18 % |
| HeldTest | 2 | 107.2 | 15 % |
| CodesTest | 7 | 105.8 | 14 % |
| ListTest | 10 | 100.5 | 14 % |
| SessionsTest | 3 | 53.3 | 7 % |
| ForgetAllTest | 1 | 28.1 | 4 % |
| KeepTest | 2 | 24.4 | 3 % |
| ConnectPageTest | 3 | 20.4 | 3 % |
| EnrollTest | 1 | 0.6 | 0 % |
| Sum | 46 | 737.2 | |

### Where a test's time goes

From the code and the device's log of the tests; the log has no step timers,
so the shares are estimates, the totals are measured.

- **Fixed waits written into the tests: about 112 s of the 737.**
  `HeldTest` sleeps 65 s so that the server's row of refused requests (its
  `refusalWindow` is one minute,
  a constant in `internal/server/audit.go`) is written,
  plus the 1 s of `Host.stamp`.
  `Prompt.none(4000)` is called 11 times (`KeepTest`, `SessionsTest`,
  `BoundTest` three times, `TapTest` twice, `ForgetAllTest`, `ListTest`,
  `CodesTest`, `HeldTest`): 44 s.
  `ListTest` waits 2 s for a toast that must not show.
  The README lists these as written by hand, since nothing ends the time a
  thing that must not come would take.
- **Fingerprint prompts: about 20 to 40 s.**
  `Prompt.pass` and `cancel` are called 21 times.
  Each waits 700 ms for the sensor to listen (`SETTLE_MS`), then the touch
  goes through the log, `fingers.sh` (a read of the log, two `adb emu`
  calls and a 0.3 s sleep) and back.
  The round trip's own time was not measured.
- **Start of each test: about 3 to 4 s.**
  `EmulatorTest.start` runs `Rig.quiet` (a wake-up, a look for the ANR dialog,
  `cmd uimode night no`: 0.5 s in the log), `Fingers.check`,
  launches the activity (the WebView loads,
  0.3 to 0.5 s to RESUMED) and waits for the list.
  The orchestrator's `pm clear` and the next instrumentation add 1 s between
  tests, 46 of them.
  In all, about 46 times 4.5 s = 200 s of the suite is the same start and gap,
  27 per cent.
  This is what merging or sharing a setup would save.
- **Server resets or restarts: none.**
  The two servers start once per run, and no test restarts one.
  "The server is down" is made in the app (`CodesTest.down` saves a closed
  address, `https://127.0.0.1:9/`),
  so there is no wait for an unreachable server beyond the probe's answer.
  Lockouts: none seen in the tests.
- **Re-installs between tests:**
  the app's data is cleared (`pm clear`) by the orchestrator,
  `clearPackageData=true`; the APK stays installed.
  Its cost is inside the 1 s gap and the 0.3 to 0.5 s of the next launch.
- **The rest, a test's own steps (adding a server, a probe, a sign-in,
  a kept login):**
  `add` plus `keepLogin` is the setup of many of the tests (I did not count
  them) and costs about 8 to 10 s each.
  That is the work of merging tests (option J); it is also what each test
  is there to check, so a merge loses the isolation of each failure.

## 4. The job's fixed costs

From the job log of run 48971335411 (a main-based branch), the 898 s run, the
other four runs agree within a few seconds; the 1101 s run had a slow build.

| Phase | Seconds | Note |
|---|---|---|
| Job start to `run.sh` | 39 | checkout, Gradle cache restore (3 s for 354 MB), Go, the UI bundle, KVM, JDK, SDK fetch (18 to 21 s) |
| `run.sh`: the builds, the emulator booting beside them | 106 (118, 118, 124, 153 in the other runs) | `servers_build` (`go run uibundle`, `go build massimo`), the `tally` build, then `gradlew assembleFossDebug assembleFossDebugAndroidTest`, one after the other |
| The boot itself | about 40 | device's "Boot completed" 38, 42 and 43 s after the emulator's start in three runs; hidden under the builds |
| First setup | 1 to 5 | the PIN, the lock screen, `adb reverse` |
| Enrollment run (`connectedFossDebugAndroidTest`, EnrollTest) | 31 (30, 37, 31, 32) | 12 s from Gradle's start to the `connected` task (JVM, configuration, 70 tasks up to date), 19 s in it |
| Second Gradle start | 12 | the same 12 s again before the suite |
| The suite | 740 to 899 | 12 min 29 s to 14 min 59 s in Gradle's own line |
| Results upload, cleanup | 5 to 10 | |

The step totals about 898 s: 2 + 106 + 5 + 31 + 12 + 740 + 2.
The job adds the 39 s before it (of which the SDK fetch is 18 to 21 s) and
about 10 s after it.
The Gradle cache's save is skipped on a hit (and only main saves);
its restore is 3 s.
Gradle's configuration cache would save a part of the 12 s twice,
but the cache directory is not kept between runs (`--no-daemon`, a new runner),
so it would help only if it were cached too; at most about 10 s,
not worth a cache entry.

### The "Android app" job

It takes 548 to 560 s (9 min) and does not build what the emulator needs.
Its steps: the debug build with unit tests and lint (161 to 226 s,
`assembleFossDebug` and the lints, no androidTest APK),
the release APK built twice and compared (129 to 186 s),
the AAB and nightly APK signed (95 to 136 s).
So the emulator job cannot take the APKs from it.
There is also no way for a job to wait for a step of another job: an artifact
is usable only once the whole job has ended (9 min).
Reusing the build would need a new, small job that builds the debug APK,
the test APK and the `massimo` binary and uploads them (option E).

## 5. The options

All the shard figures:
fixed cost F of about 215 s per job (39 + build 118 + setup 5 + enrollment 31 +
Gradle start 12 + end 8), plus the shard's tests and gaps.
Total tests and gaps: 782 s (737 s plus 1 s a test; `EnrollTest` is not counted,
as run.sh runs it first on every shard).

### Split (B, the recommended option)

N parallel jobs, one emulator each, each pays the build, the boot and the
enrollment again (F).
Best balances, by measured time with 1 s per test added:

| N | Balanced by class | Balanced by test | Job wall-clock (classes) | Runner min |
|---|---|---|---|---|
| 1 | 782 | 782 | 997 s (observed 921 to 1220) | 16.6 |
| 2 | 390 / 392 | 392 / 389 | 607 s, 10.1 min | 20.2 |
| 3 | 253 / 253 / 276 | 257 / 262 / 262 | 491 s, 8.2 min | 24.5 |
| 4 | 194 / 172 / 195 / 220 | 194 to 197 | 435 s, 7.2 min | 29 |
| 6 | max 171 | max 131 | 386 s, 6.4 min | 38.6 |
| 8 | max 171 | max 101 | 386 s, 6.4 min (class) or 316 s, 5.3 min (test) | 51 or 42 |

N=3 by class is:

- Shard 1: `BoundTest`, `SessionsTest`, `KeepTest` (253 s).
- Shard 2: `TapTest`, `HeldTest` (253 s).
- Shard 3: `CodesTest`, `ListTest`, `ForgetAllTest`, `ConnectPageTest` (276 s).

Why N=3 is the knee:

- Past N=3 each added job buys under 1 minute for another 5 runner minutes
  (the fixed cost F is paid by each leg).
- N=3's 8.2 minutes is about the length of the "Android app" job (9 min); and
  the UI test halves (12.8 min) and armv6 (8.5 min) are longer or equal.
  So after N=2 (10 min) the emulator no longer sets the run's wall-clock when
  UI tests run, and after N=3 not when only `app/` changes.
- By class with N up to 4 is balanced within about 10 per cent;
  `HeldTest` (107 s, two tests) and `BoundTest` (162 s) are the big items.
  Splitting by test (`class#method`) balances better from N=4 on, but a list
  of methods is something that rots as tests are added.

How it works in the workflow:

- `strategy.matrix` on the job `emulator`,
  as the UI test job already does (halves, `UI_TEST_HALF`,
  names "UI test (1100-en, 1/2)").
  The leg names become "Android emulator (1/3)".
- One id, `emulator`: All tests passed's `needs` list is unchanged and reads
  one result for the whole matrix (success only if every leg passed; skipped
  when `changes` skips it).
  `changes` and the `app=` and `app_done` rules, and the Tested record's `app=`,
  are untouched.
  No required check names a leg; the required checks are "All tests passed"
  and "Guidelines".
- Every leg runs `run.sh` with `APP_EMU_CLASS=<its classes>` (a comma list
  works: the instrumentation takes `class=A,B`,
  and `tally`'s narrowing takes "a comma-separated list",
  `tools/app-emulator/tally/main.go`).
  So `run.sh` needs no change; the workflow gives each leg its list.
- The artifact name must differ per leg (`app-emulator-results-1`, and so on),
  or the second upload fails; CI.md, the README and docs/testing.md name the
  artifact and its job and would be changed.
- The job's limits: step 32 and job 45 min would be cut to about 15 and 22 (the
  longest leg is 7 to 8 min on a good day, and a slow run, as the 1101 s one,
  ran 1.2 times the median).
  CI.md, section on time limits, says these are "about twice or three times
  the longest run"; the new numbers keep that rule.

Costs and risks:

- Runner minutes rise by 50 per cent (about 8 minutes a run).
  Whether the repository pays for them (public or private) and how many jobs
  may run at once could not be seen; the run already has about 20 jobs at
  once (UI tests 8, Go jobs, armv6, Android app), and three more may queue
  where the plan's limit is 20.
- A guard against a test class in no shard is needed (section 6).
- Each leg has its own chance of the rare stalls the README describes (one
  setup that never ended in 196 runs, SystemUI kill loops under load, an ANR).
  With three legs the chance that a run meets one is about three times higher
  (about 0.5 per cent a leg from that count), but the retry is one leg
  ("Re-run failed jobs"), about 8 minutes, not the whole 16.
- A shard sees fewer tests on its servers,
  with their audit rows and users of its own.
  Tests use `mark`/`since` and the stamp, so they should not depend on rows
  of earlier tests; this has not been run.
  The fix of a flaky test is one at its cause, never a retry (docs/testing.md,
  "A test that failed once..."), and splitting is not a retry.
- The flaky-test rules for parallel legs: nothing there forbids it.

### Build-then-split (E)

A job `emulator-build` builds `massimo` (with the UI bundle), the debug APK
and the test APK, uploads them (about 60 to 80 MB, not measured);
N shard jobs download them, boot, enroll and run.

- Critical path: build job about 140 s (job start 20 s, build about 100 s
  without the boot beside it, upload 10 s), then a shard: start and SDK 39 s,
  download 5 s, boot 40 s, setup 5 s, enrollment 31 s, Gradle start 12 s,
  end 8 s = 140 s, then its tests.
  In all 280 s plus the tests, against 215 s plus the tests for plain splitting:
  about 65 s slower.
- Why it is no better: the boot already overlaps the build in the plain
  split (40 s inside 106 to 153 s), so the building is hidden, and a shard
  that skips the build waits for the boot instead (40 s of the 106).
- Runner minutes: build 2.3 min plus N times (140 s plus tests).
  For N=3, about 22 min against 24.5: a saving of about 2 minutes (8 per cent).
- It adds a job, an artifact hand-over (retention, size), a second
  dependency in All tests passed, and a build that differs from the one the
  emulator job tests by where it was built.
  The only reason would be a very large N, which does not pay (section 5, N).
- Another variant, shards that start at once and fetch the artifact when the
  build job ends, is possible only by polling (a `needs` would wait for it):
  more complex still, not recommended.
- Using the "Android app" job's APKs: not possible, see section 4.

### Reduce

- **F.
  The 65 s sleep (about 1 minute).**
  The wait is for the server's one-minute window of refused requests.
  Two ways, both outside what the test checks:
  (1) start the stamp early and read the refusals in a later test or after the
  suite's other tests,
  so that the minute has passed meanwhile (the test ordering is then a part of
  the design, which the orchestrator does not promise);
  (2) a server setting for the window,
  used by the emulator servers only (`refusalWindow` is a `const`;
  a test-only knob in the server's code that the owner may not want).
  With the split, this test is a leg's biggest item (88 s of 253),
  so removing it also helps the balance: N=3 would be about 9 s shorter,
  which is not much; the saving is greater without the split (60 s of 16 min).
- **G.
  Order in `run.sh`.**
  The Go build (`servers_build`, uibundle and `massimo`) and Gradle's
  assemble run one after the other, 106 to 153 s together; the emulator has
  booted at about 40 s.
  Two things might overlap: the two builds with each other (from 40 s the
  cores are free of the boot), and the enrollment, which needs the test APK
  and the emulator but not the servers, with the Go build.
  I estimate 20 to 35 s.
  The split between the Go build and Gradle's was not measured (`gradlew -q`
  prints nothing); the README says a loaded host stalls the boot, so the
  overlap is to be tried on CI and measured, not decided on a guess.
- **H.
  One Gradle run for both.**
  Saves the second start (12 s) and a second APK install (a few seconds);
  needs `EnrollTest` to run first in the orchestrator and its failure to still
  stop the run.
  The README states the design reason: "a failed enrollment is one failure,
  not a wait in every test", the enrollment judged strictly in every run.
  Calling `adb shell am instrument` directly instead of Gradle saves about
  the same 12 s a run, but gives up Gradle's results XML, the orchestrator's
  set-up and the report that `judge.sh` and `tally` read.
  Not worth the cost.
- **I. 4 s to 2 s for the "no prompt" waits (about 22 s).**
  A prompt that comes later is then missed, which is the failure these
  waits exist to find; the late-prompt time in CI was not measured.
  The rule in docs/testing.md is that a wait is never lengthened or retried for
  a flake; a shortening on no measurement is the same kind of change.
- **J.
  Merging tests.**
  `add` plus `keepLogin` are repeated in many tests.
  Merging pairs of tests saves up to 8 to 10 s each; I would merge at most
  four pairs for about 40 s, and each merged failure reports one thing less.
  Not recommended.
- Gradle's configuration cache: see section 4, at most about 10 s.

### The others

- **AVD snapshot cache (K).**
  `run.sh` uses `-no-snapshot -wipe-data` on purpose ("every run starts from a
  phone just set up").
  A cached snapshot (the AVD data partition and a quick-boot state, over 1 GB)
  would replace the 5 s setup and the 31 s enrollment, but the boot is
  hidden under the build already, so the gain is the enrollment's 31 s minus
  the cache's restore (10 to 40 s for a GB-sized entry).
  Whether the enrolled finger,
  the PIN and the Keystore survive a restore was not tested, and I cannot say.
  The risks the README names (SystemUI's lock screen coming back after a
  restart, a clock that jumped) are more likely after a restore.
  Net gain 0 to 30 s; not recommended.
- **A larger runner (L).**
  I could not see whether the repository may have one (an organisation plan,
  billed).
  The README measured four emulator CPUs against two on a 16-core host: the
  boot was faster and the run four minutes slower; the tests wait on the
  UI and the prompts, not on the CPU.
  So more cores would help the builds (106 to 153 s) at most.
  Not recommended.
- **Two emulators on one runner.**
  The README measured two runs at once on 16 cores:
  boots of 165 s against 80 to 111 s,
  and ANR kill loops of SystemUI at high load; a hosted runner has four cores.
  Rejected.
- **`numShards`/`shardIndex` (M).**
  The AndroidJUnitRunner assigns each test to a shard by a hash, not by time,
  so the shards would be unbalanced (no control over where the 88 s test falls);
  and `tally`'s count of "tests the sources declare" would be short on every
  shard, so every strict shard would fail, until `tally` learned the shard.
  A class list (`APP_EMU_CLASS`) is balanced and already understood by `tally`.
- **Running the suite less often (N).**
  It is already gated by `changes` (app files only, "app_done"), and the
  owner's rules value it on every app change (AP MobileApp, D87-A: the
  contract names `make app-emulator-test` for a change under `app/`).
  Last resort; not recommended.

## 6. Constraints from the repo's rules

- **The README's reasons for one emulator** are the host's load:
  boot times grow and SystemUI is killed when the emulator waits for CPUs ("What
  it does", "The first boot's time").
  A leg on its own runner is not "two runs on a host":
  each has the four cores for itself, as today.
  The pinned emulator and image, KVM through the udev rule, `-no-snapshot`,
  two CPUs and the boot deadline of 420 s apply to every leg without change.
  The README says the first boot in CI is 47 to 72 s; here it is about 40 s
  (the AOSP image).
- **The time limits** are "about twice or three times the longest run" (CI.md):
  step 32, job 45 min today.
  With legs of 7 to 8 min the same rule gives a step of about 15 and a job of
  about 22 min; the change is the owner's, as is the text in CI.md and the
  README ("In CI").
- **Flaky tests** (docs/testing.md): fix at the cause,
  never a longer wait or a retry.
  Splitting changes none of that.
  Shortening a wait on a guess (option I) and moving the 65 s window (F) are
  changes of that kind and need a measured reason.
- **AP MobileApp.**
  D71-A put the emulator suite in CI; D87-A put `make app-emulator-test` into
  the test gate for a change under `app/`; D122-A moved to the AOSP image
  without Google Play services (the runs of 11 to 14 min the AP names are
  now 15 to 20 min, as the suite has grown to 46 tests since).
  The risks list says "the emulator job adds minutes to every run that changes
  `app/` ... a flaky case is fixed or taken out, not retried in a loop".
  None of the options asks for a retry loop.
  A split keeps the strict mode (a test skipped,
  or fewer run than the sources declare, fails the run).
- **Strict counting with shards.**
  `tally` expects "the tests the sources declare" narrowed by the class list.
  A class added later and listed in no shard is never run and never missed,
  silently.
  A guard is needed in the same change:
  a Go test in `tools/app-emulator/` (`scripts_test.go`'s kind) that reads the
  workflow's shard lists and the test classes of the sources and fails where a
  class is in no shard or in two;
  or a last shard that runs "all but the others".
- **Docs that name the job or the artifact** and would change with a split:
  `GUIDELINES/project/CI.md` (jobs table, limits), `docs/testing.md`,
  `tools/app-emulator/README.md` ("In CI", the timings), the comment above
  the job in `ci.yml`, and the artifact name.

## 7. Open questions

- **Q1.
  Split into how many jobs?**
  Recommended: 3 (about 8 min, +8 runner minutes), by class as in section 5.
  2 if runner minutes or the concurrent-job limit matter more (10 min).
- **Q2.
  Is a larger runner or paid minutes available?**
  Recommended: do not ask; none of the options needs one.
  I cannot see the plan or the repository's visibility from CI data, so the
  cost of the extra minutes and the 20-job limit are open.
- **Q3.
  Should the 65 s window be moved out of `HeldTest`, and how?**
  Recommended: the later-read variant (the stamp early,
  the read in a last step), after the split is measured,
  not a server knob in production code.
- **Q4.
  Should `run.sh` be re-ordered (builds in parallel,
  enrollment beside the Go build)?**
  Recommended: yes, as a separate change that logs the Go and Gradle build times
  first, since neither was measured.
- **Q5.
  Which guard for the shard lists?**
  Recommended: a Go test that fails where a test class is in no shard or in two,
  in the same change as the matrix.
- **Q6.
  Do the job's limits change with the legs?**
  Recommended: step about 15 min, job about 22 min after two weeks of leg times,
  and the README's and CI.md's timings changed with them.
- **Q7.
  Is a measuring step wanted first?**
  Recommended: yes, one pass of three legs on a branch (`gh workflow run
  ci.yml --ref <branch>` of a throwaway branch) to read the real leg times and
  the build's Go and Gradle halves before the numbers go into CI.md.

## 8. What could not be measured

- The split of the 106 to 153 s build between the Go build and Gradle's.
- The boot's exact length (three runs, 38 to 43 s, from the device's log
  against `run.sh`'s start line).
- The touch round trip of `fingers.sh`, and what a late prompt costs.
- A per-step timeline inside each test (the log of a test has no step timers
  beyond the start, the end and `MassimoEmu` lines), so the shares of
  section 3 are the code's, the totals are measured.
- Failed runs: the five runs read all passed;
  no failed run's artifact was looked at.
  Older runs' XML (the 63 and 17 runs the README counts) had expired.
- Whether the repository's minutes are billed, the concurrent-job limit, and
  whether a larger runner may be used.
- Whether a restored AVD snapshot keeps the enrolled finger.
- The leg times of a real split: the figures are from the per-test means plus
  a fixed cost, with no run to confirm them.

## 9. What was done

Added 2026-12-12, after #717 was merged; Q4 added 2026-12-13.

- D197-B (Q1, Q5): the job runs in three legs by test class,
  in one pull request (D199-A), #717.
  `tools/app-emulator/legs.txt` holds the legs,
  and `legs_test.go` checks them against the job's matrix.
- D198-B (Q3): `HeldTest` is unchanged, and its 65 s wait stays.
  A variant that merged the night mode's test into the test with the wait
  failed its CI trial:
  the night mode's test no longer started from a cleared app.
  It would have saved 9 to 15 s.
- The legs are not rebalanced, by the owner's word:
  new test classes will join some leg anyway,
  the one with the shortest recent job time.
- Q7: the pull request's own runs were the measurement.
  The passing run took 519, 444 and 559 s for legs 1 to 3,
  against a median of 967 s for the one job.
  The trial run's legs 2 and 3 took 589 and 464 s,
  so the spread between runs is larger than the gaps between the legs.
- Q2: no larger runner was asked for.
- Q4 (re-order `run.sh`'s builds), measured on 2026-12-13 as a trial:
  `run.sh` with the Go builds and Gradle's build side by side,
  against main's serial order,
  two manual runs of each (`only=android`;
  runs 49112221565 and 49113364129 on the branch,
  49112224314 and 49113367012 on main), six leg samples each, all green.
  The build phase (the emulator's start to the end of the later build)
  took 123 s on average (median 118, 91 to 158) side by side,
  139 s (median 139, 112 to 162) in turn;
  the whole job 496 s (395 to 575) against 532 s (480 to 587).
  The Go build took 12 to 21 s, the servers' start 0 to 2 s,
  Gradle's build 91 to 158 s, and Gradle was not slower beside them.
  The gain, about 16 s on the phase, is within the runs' spread
  (standard error about 13 s, 32 s on the whole job);
  the most it can be is the Go side's 15 s a leg, about 3 per cent.
- D151-F (Q4): the order of the builds stays as it was.
  `run.sh` logs the seconds of each part and sums them up in the job's summary
  (the Go build, the servers' start, Gradle's build, the build phase,
  the wait for the boot past the builds' end, the enrollment),
  which also serves Q6's two weeks of leg times.
  The enrollment beside the Go build is not possible:
  `EnrollTest` runs through Gradle's `connected` task, needs the test APK,
  and its arguments hold the servers' fingerprints.
- Still open:
  Q6 (the job's limits, after two weeks of leg times).
