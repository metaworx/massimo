# NOTE MobileApp v1.6: how D127 to D129 went

The owner's `EXEC as recommended` of 2026-12-06 on D127-A, D128-A and D129-A
(`wip/2026-12-06_00-10_NOTE_MobileApp_v1.6_after_the_fixes_d122_to_d126.md`).
Sonnet builders built each fix on a branch of its own; an Opus review read each
before its push.
No test ran locally; CI's run was the test.
Each is a small pull request from `main`, for 0.18.

- D127-A merged as #563, D129-A as #564 and D128-A as #565,
  each once its CI was green.
- Each review found one MUST, and each is fixed (below).
- D124-A's held branch, `claude/mobile-stale-channel`, is dropped.
- One new decision is open with the owner: D130.
- One incident: a reviewer stopped every Gradle daemon (below).

## D127-A: a replaced session's logout before the check (#563)

- `Sessions.replace` runs `put` and its Ending at once, once, on every path.
  `Bridge.setToken` and `openKept` call it, then `look`, so the order holds by
  construction and the answer waits for both.
- A failed logout leaves the note in `unended`,
  and `look` revokes the session there;
  after a good logout nothing is left to revoke.
- The review's MUST: the first branch's three JVM tests passed on `main` unchanged.
  The test helper ran the Ending before `look` itself,
  so Bridge could drift back unseen.
  The fix above is the answer: the helper calls `replace`.
- Also taken from the review:
  - the stale "after the answer" wording;
  - the UI tests' fake bridge ends the replaced session before its check;
  - docs/app.md: the card does not wait for `setToken`; Store login's prompt and
    My profile's key list do;
  - "a session not made from the new one's key";
  - the CHANGELOG wording and the test names.

## D129-A: the covered page stays covered when the activity is made anew (#564)

- Saved: `covered || hides()`, and whether the app's own prompt is asking.
- Restored in `onCreate` only where the WebView's state was restored,
  never over the list;
  after a renderer crash and `recreate()` the list loads uncovered.
- One rule, `hides()`, serves `onStop` and the save:
  not changing configurations, no prompt of the app's own, no file chooser,
  the page covered by its server.
- The review's MUST: on Android 8.0 and 8.1 (minSdk 26) the state is saved before
  `onStop`, so `covered` was saved as false and the fault stayed.
  One rule for both is the fix.
- Also taken:
  - a prompt showing during the rebuild is not asked twice: androidx.biometric
    1.1.0 keeps it, checked in the bytecode, not run;
  - the rationale is corrected: the app's Appearance switch is only on the list,
    which is never covered;
    the guard is for the quick-settings dark theme while a page is shown,
    and for `recreate()` after a renderer crash while shown;
  - the emulator case also checks a change made in front: no cover, no prompt;
  - `Rig.quiet()` resets night mode;
  - the kit's `activity()` and `anew()` moved to `EmulatorTest`.
- CI's emulator runs API 34 only: the Android 8.x path is fixed by reading,
  not tested.
- The new case passed in CI:
  `TapTest.aCoveredPageMadeAnewWhileHiddenStaysCoveredUntilTheFingerprint`.

## D128-A: the listener is added once (#565)

- `MainActivity.listen()` adds the listener once for each WebView,
  right after the activity makes it in `onCreate`, with "*";
  nothing removes or re-adds it.
  `channel()` became `serverScriptFor()`.
- The review's MUST: the first emulator case would have passed on the old code.
  `bridge.js` posts synchronously, so its calls left in the open's own task, on
  the old pipe, and were answered.
  What crashes is a post in a later task,
  after the renderer has the new listener and before the server's page commits.
  Rewritten as `TapTest.theListsCallsAfterItOpensAServerDoNotCrashTheApp`:
  the list calls `about` in tasks 0 to 200 ms after the open's answer,
  reads nothing back, and the server's card is the check.
- Red first, then green:
  - The test commit was pushed alone, on `main`'s old code.
    In CI that case alone failed: the app crashed natively,
    SIGSEGV with fault address 0,
    on the main thread inside the WebView (the AOSP image's WebView 113).
    Every other case passed.
  - The backtrace has a single native frame on that image,
    so the match with the crash D124 was about rests on the case,
    the fault address and the red-to-green turn.
  - With the fix, the same case passed and the run was green.
- Then `main` was merged into the branch,
  since D129-A had changed `onCreate` beside it.
  The listener is added right after the WebView is made;
  D129-A's restore order is kept.
  The merged branch had its own green run.
- From the review:
  - the crash range is WebView up to at least 160; Chromium 161 guards it;
    from 147 on the crash comes at the page's own post;
  - document-start scripts add and remove without touching the message hosts,
    read in Chromium 113 and current sources;
  - nothing in the app relied on the listener's origin rule: `Origins.caller`
    refuses other origins, non-main frames and opaque origins.
- Not taken, as optional hardening:
  checking the caller before the bridge parses a message,
  and a size cap on messages.

## Found by the reviews, open with the owner

- **D130**, from D127-A's review:
  a list check running at the same moment as a replacement's logout can still
  revoke the old session by its id, and that logout is then refused.
  It happens when a probe, a network event,
  the pull-down or the reload button runs a `session` check with the new token
  while the logout is in flight, or when two sign-ins overlap.
  `KeysLeft.revoke` does not read D126-A's `Leaving` marks.

## The run

- Head: the owner's `EXEC as recommended`; Sonnet builders,
  an Opus review of each branch, no local tests.
- All three merged on a green CI.
- Incident: a reviewer ran `./gradlew --stop` at its end.
  That stops every Gradle daemon of the user, so a build another session had
  running could have been cut off.
  Builders and reviewers are now told never to run it.
