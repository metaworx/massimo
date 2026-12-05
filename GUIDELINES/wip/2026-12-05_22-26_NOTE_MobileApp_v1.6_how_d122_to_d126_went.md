# NOTE MobileApp v1.6: how D122 to D126 went

The owner's "D122A D123A D124A D125A D126A" with
`EXEC using sonnet-5-5 builders and opus-5-5 reviewers` of 2026-12-05
(`wip/2026-12-05_21-06_NOTE_MobileApp_v1.6_after_the_fixes_d118_to_d121.md`).
Sonnet builders built each fix on a branch of its own; an Opus reviewer read
each before its push.
No test ran locally, only what compiles or lints; CI's run was the test.

- D122-A merged as #559, D125-A as #561, D126-A as #560, each once its CI was
  green; D123-A built nothing.
- D124-A is built but held, not pushed: its review found that it does not stop
  the crash (below), which D128 asks how to fix.
- CI found two faults, each fixed by a commit on its pull request:
  D122-A's first run had `TestSDKCheck` (armv6) expect the old wording of the
  image warning; D126-A's first run had a JVM test expect one logout where the
  JDK's client asks a dropped POST again.
  D122-A's first run already passed the emulator suite on the new image.

## D122-A

- The emulator suite pins `system-images;android-34;default;x86_64`, revision 4:
  no Google Play services, so no font provider for the WebView to hold.
- Confirmed in `sdkmanager --list` (rev 4); archive, size 720747116 and SHA-1
  from Google's sys-img/android/sys-img2-3.xml.
- Its repository directory is `android`, so TestPinsHoldTogether maps the tag.
- Not confirmed without a run: the WebView version of the AOSP image
  (`com.android.webview`; the old image had Chrome 113), and the fingerprint
  and SIM waits on it. CI's run is the test.

## D125-A: built

The prompt at a return is asked once the activity is resumed with the window's focus.

- Before: MainActivity.onStart called unlock() where the page was covered.
- Now: ReturnAsk arms at onStart and fires when it is armed, resumed and focused,
  whichever of the last two comes last; onStop disarms it.
- "Resumed" is onTopResumedActivityChanged from API 29 (the focused app),
  onResume and onPause below. The window can take focus before the resume, and
  SystemUI evicts a prompt while another task is on top, so focus alone is not enough.
- Once per return: firing disarms, so the focus the prompt's dialog or a system
  sheet gives back asks nothing; only the next onStart arms again.
- Cold start: no page is covered, and the page's own login asks, as before.
- No re-ask on error 10: Biometric.finish(null) cannot tell a user's cancel from
  an eviction, and a re-ask could loop against a real cancel; the cover's
  Unlock button asks again.
- Compiled and linted only; the JVM tests and TapTest are left to CI.

Found by the review, not in this branch: `covered` is not saved across the
activity's recreation. A dark-theme, locale or font-scale change recreates it and
shows the page without the fingerprint. It predates D125-A and is the owner's decision.

## D126-A

Built in two commits: the app with its JVM tests, then the emulator kit.
No test was run; the Gradle compile, the lint and the checks were.

- `Leaving` is a set of codes, not session ids: `Codes` sees codes only.
  It lives in `Checks`, so the activity's `Codes` and `Sessions` share it.
- `Codes.post` skips a code in the set. `removing` and `postGone` are for
  removed servers and are not changed.
- Host.stamp reads the server's `Date` header (seconds), since the audit's
  times are the server's; the phone's clock is not used.
- `HeldTest` was the only reader of refused rows; `revokedByCode` reads
  rows of nobody's that are not refusals, and stays by id.
- Not reproduced: the race itself is the likely cause, not shown.

Review round, applied:
- The mark comes before `leave`, in all three paths, and `Leaving` is a count.
- Remove's `removing` and `postGone` honour it; the bridge runs each Ending in a
  `finally`; `signOutAll` unmarks codes whose task never started.
- `Host.stamp()` waits a second; `refusedSince` fails on a row that straddles
  the stamp (its `detail.last`) and on a time that does not parse.
- Found by the review, not built (outside D126-A): in `Bridge.setToken` and
  `openKept`, `put` notes the replaced session, then `look` revokes it by id
  before the Ending's logout, so that logout is refused for a same-user replace
  with different keys. It goes to the owner as a decision.

## D124-A: no answer through a channel gone stale, as built

- `Channels` (new) keeps a generation; `MainActivity.channel()` takes a new one at
  each registration of the web message listener, which ends the earlier one.
- The reply the listener hands the bridge is wrapped by `Channels.guard`: it posts
  through the proxy only while its generation is current, else it is dropped and
  logged at debug, with no content.
- Every answer, and the events to the connect page, reach the proxy through that
  reply, on the main thread (`Bridge.Answer.post`, `Bridge.event`).
- `onDestroy` closes the channel before `web.destroy()`, so a late answer is dropped.
- `ChannelsTest` checks the rule on the JVM; compiled, not run (CI runs it).
- Not shown: that this was the cause of the crash in `ForgetAllTest`; it is the
  suspected one.

## The D124 crash, corrected

The review of D124-A read the CI run's artifact and WebView 113's source:

- the crash came 327 ms after the test's **tap** on a server's row, not after
  the fingerprint's touch, as this plan's NOTE of 2026-12-05 and AP SteadyTests'
  NOTE of 2026-12-04 have it;
- the tap swaps the bridge's web message listener for the server's origin while
  the list's page is live; the page's next message then reaches a native object
  never wired, and the **current** listener gets a reply proxy that crashes at
  its first post;
- a guard on stale channels lets that post through; Chromium keeps the pointer
  unguarded up to at least 147, so phones are exposed too;
- the fix on the app's side is never to add or swap the listener while a page it
  matches is live: D128, open with the owner.

## Found by the reviews, open with the owner

- **D127**: a new sign-in as the same user, with another key or a password,
  revokes the replaced session by its id in `look` before that session's own
  logout, which is then refused every time (F41's kind, which D100-A left).
- **D129**: `covered` is not kept across a recreated activity, so a change of
  dark theme, language or font scale shows the page without the fingerprint;
  older than these fixes.
