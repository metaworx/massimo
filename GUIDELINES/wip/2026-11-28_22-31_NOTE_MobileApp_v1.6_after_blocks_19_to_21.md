# NOTE MobileApp v1.6: after Blocks 19 to 21

The owner's answer at the completion gate of Blocks 21, 19 and 20,
on 2026-11-28, was `EXEC as recommended`.
Two of the four decisions come from Block 20's review
(`wip/2026-11-28_17-16_NOTE_MobileApp_v1.6_how_block_20_went.md`,
"For the owner at the completion gate").
The other two come from AP SteadyTests' run, handed to this plan at the
owner's word (SteadyTests.D21-A, D22-A;
`wip/2026-11-28_16-20_NOTE_SteadyTests_v1.2_how_the_run_went.md`,
"Found outside the plan").
Three of them are each built in a small pull request of their own,
from `main`, for 0.18.

## D118-A: a mismatch said once

When the new password and its repetition differ, Submit says so once:
under the repetition, the line D98-A draws.
Submit puts the focus on the repetition and leaves the form's message line
empty for that case, on the first owner's form and under My profile alike.
Branch `claude/mobile-password-once`.

## D119-A: My profile's toast as built

Every failure My profile's line says also shows in the page's toast, as
Block 20 built D104-A.
That includes a check that sends nothing, such as a key without a label,
and a failed read of My profile, as well as a refused request.
They are as easily out of view as a refused request, which was F45's point.
Nothing is built.

## D120-A: no font provider of Google Play services

Android kills the app when Google Play services' persistent process dies.
CI saw it twice on 2026-11-28, in `CodesTest` and `ConnectPageTest`.
The device's log says:
"depends on provider com.google.android.gms/.fonts.provider.FontsProvider
in dying proc com.google.android.gms.persistent".
The likely cause is not yet confirmed.
appcompat brings androidx.emoji2, whose start-up initializer
(`EmojiCompatInitializer`, through androidx.startup's `InitializationProvider`)
loads the emoji font from that provider.

- First, the merged manifest of a built APK confirms where the provider comes
  from.
- Then the app stops taking it: the initializer is removed in the manifest
  (`tools:node="remove"`), or whatever the merged manifest shows instead.
- `tools/app-emulator/README.md` and `run.sh`'s reading of a death name the
  cause.

Bundling the emoji font was not taken: it adds several MB.
Branch `claude/mobile-no-font-provider`.

## D121-A: no binder call of discovery on the main thread

An ANR when the connect page closes, on a loaded emulator,
seen four times in AP SteadyTests' Block 16 runs.
The main thread stays blocked for 5 to 6 s after the multicast lock and
discovery started.
MainActivity's pause then times out, and the system kills the app for an
input-dispatch ANR.
The likely place is not yet confirmed: `Discovery.start()` and `stop()`, and
`onStop`, which make NSD, multicast-lock and ConnectivityManager calls on the
main thread.

- These move off the main thread, so that a pause never waits for them.
- Their order is kept: a stop after a start, and the lock released last.
- An emulator case closes the page while discovery runs.

Branch `claude/mobile-discovery-off-main`.
