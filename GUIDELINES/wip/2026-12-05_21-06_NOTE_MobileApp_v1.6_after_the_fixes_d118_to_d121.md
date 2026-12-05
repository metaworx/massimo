# NOTE MobileApp v1.6: after the fixes D118 to D121

The owner's answer at the completion gate of D118-A, D120-A and D121-A,
on 2026-12-05, was "D122A D123A D124A D125A D126A", with
`EXEC using sonnet-5-5 builders and opus-5-5 reviewers`.
The last three decisions come from AP SteadyTests,
handed to this plan at the owner's word:
D124 and D125 by SteadyTests.D39-A
(`wip/2026-12-04_19-55_NOTE_SteadyTests_v1.7_how_the_run_went.md`,
"Found outside the plan"), and D126 by SteadyTests.D48-A.
D122-A, D124-A, D125-A and D126-A are each built in a small pull request
of their own, from `main`, for 0.18.
Each builder runs no test locally, only what compiles or lints;
CI's run is the test.

## D122-A: the emulator suite without Google Play services

The WebView fetches Google Sans and the emoji font from Google Play services'
font provider at every start, so the app is still killed when that process
dies; D120-A took away only the app's own initializer.

- The emulator suite runs on a system image without Google Play services,
  locally and in CI, so there is no provider to die.
- That is also how the F-Droid build runs.

Branch `claude/mobile-emulator-without-gms`.

## D123-A: an empty repetition as built

In My profile, a submit whose repetition is empty is still said on the form's
line, since there is no line under an empty field.
Nothing is built.

## D124-A: no answer through a channel gone stale

A native crash inside the WebView (`libmonochrome_64.so`), seen once in
`ForgetAllTest` in CI 330 ms after the fingerprint's touch, on the path
`Bridge$Answer.post`, `MainActivity.channel`'s listener,
`JavaScriptReplyProxyImpl.postMessage`.
It is suspected, not shown, that an answer was posted through a reply proxy
whose listener had been replaced.

- The bridge drops an answer whose channel is no longer the current one.

Branch `claude/mobile-stale-channel`.

## D125-A: the fingerprint prompt once the window has focus

The app asked for the prompt in `onResume`, while the launcher's task was
still on top.
SystemUI evicted the request 97 ms later but went on drawing the dialog,
so the touches reached nothing.

- The app asks for the prompt once its window has focus.
- An emulator case covers a return from Home.

Branch `claude/mobile-prompt-at-focus`.

## D126-A: a sign-out and its own revoke code

`HeldTest.aSessionTheServerEndedIsNotLoggedOut` failed on `main`'s CI after a
merge of `maint/0.17`, with a refused logout in the audit.
The server's log shows the setup's session revoked by its code, with no
logout after it.

- Sign out notes the session with its code (`leave`), then sends the logout.
- A code post from the list's check, on another thread, can come between
  them: it ends the session first, so the logout is refused.
- The same order holds in Sign out of all and where a sign-in replaces a
  session.
- The server writes an address's refused requests as one row when their
  minute ends, so the row's id is later than the step that caused it.

Decided:

- In the app, a code post leaves out a session whose sign-out is running in
  this process; its code waits until the logout has answered.
- In the tests, a documented helper of the emulator kit judges a row of
  refused requests by its time, the first refused request's, not by its id,
  and every test that reads refused rows takes it.

Branch `claude/mobile-signout-code-race`.
