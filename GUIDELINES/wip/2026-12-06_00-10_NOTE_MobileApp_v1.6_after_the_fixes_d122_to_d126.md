# NOTE MobileApp v1.6: after the fixes D122 to D126

The owner's answer at the completion gate of D122-A, D125-A and D126-A,
on 2026-12-06, was `EXEC as recommended`.
The three decisions come from the run's reviews
(`wip/2026-12-05_22-26_NOTE_MobileApp_v1.6_how_d122_to_d126_went.md`,
"Found by the reviews, open with the owner").
Each is built in a small pull request of its own, from `main`, for 0.18,
by a Sonnet builder with an Opus review.
Each builder runs no test locally, only what compiles or lints;
CI's run is the test.

## D127-A: a replaced session's logout before the check

When a sign-in as the same user, with another key or a password,
replaces a session, `Sessions.put` notes the old one as left.
The check of the new session (`Sessions.look`) then revokes the left
sessions by their ids, the old one among them, before its Ending sends the
logout; that logout is refused every time.
It is F41's kind of fault, in a case D100-A left out.

- In `Bridge.setToken` and in `openKept`, the Ending runs before `look`.
- A logout that fails leaves the old session on the left list,
  and `look` ends it there, as today.
- D68-A's "after the answer" no longer holds for these two paths:
  the answer waits for the logout as well as the check.
- A JVM test covers a replacement by another key: one logout, accepted,
  and no revoke of the old session's id.

Branch `claude/mobile-logout-before-look`.

## D128-A: the bridge's listener once, for every origin

The crash D124 was about (`wip/2026-12-05_22-26_…`, "The D124 crash,
corrected") comes from adding or removing a web message listener while a
page it matches is live: Chromium hands the current listener a reply proxy
it can no longer post through.
WebView up to at least version 147 does this, so phones are exposed too.
D124-A's guard on stale channels could not stop it.

- `MainActivity` adds the bridge's listener once, at its start,
  with the origin rule `"*"`, and never removes or adds it again.
- `channel()` keeps only the server's document-start script.
- The bridge goes on refusing every caller other than the app's list and
  the opened server's main frame (`Origins.caller`, `Origins.allowed`).
- The cost: every page in the app, a sign-in provider's among them,
  sees an object named `massimoChannel`; what it posts is refused.
- An emulator case: the list calls the bridge right after it opens a
  server, before the server's page has committed.
- `docs/app.md` and the fragment say it.
- D124-A's held branch, `claude/mobile-stale-channel`, is dropped.

Branch `claude/mobile-listener-once`.

## D129-A: the cover kept when the screen is made anew

A change of the system's dark theme, its language or its font size makes
the activity anew; `covered` is not saved, so the page shows without the
fingerprint.

- `onSaveInstanceState` saves `covered`; `onCreate` restores it where the
  server opened still covers, with the cover shown.
- `onStop` covers nothing while the activity is only being made anew
  (`isChangingConfigurations`), so the app's own Appearance switch asks for
  no fingerprint.
- An emulator case: a covered page made anew stays covered.

Branch `claude/mobile-cover-kept`.
