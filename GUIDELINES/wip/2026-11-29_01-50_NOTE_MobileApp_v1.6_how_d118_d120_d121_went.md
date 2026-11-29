# NOTE MobileApp v1.6: how D118, D120 and D121 went

The owner's `EXEC as recommended` of 2026-11-28 at the completion gate of
Blocks 21, 19 and 20 (`wip/2026-11-28_22-31_NOTE_MobileApp_v1.6_after_blocks_19_to_21.md`)
built D118-A, D120-A and D121-A, each in a pull request of its own from
`main`, each read by a reviewer before its push and merged once its CI was
green: #509, #511 and #512. D119-A built nothing.

## D118-A

Built on `claude/mobile-password-once`, one commit, merged as #509:
"fix(ui): A password mismatch is said once, under the repetition".

- newPasswordProblem answers a new `again`: the two differ and the repetition is
  typed, which the line under it says already (D98-A).
- Create the owner says nothing on `#setup-msg` for that case; its focus was on Again
  already.
- My profile's Save clears its line for that case and puts the focus in the repetition,
  through a new `againRef` of NewPassword (controlled fields had no ref for it).
- Every other failure goes to the form's line as before.

One case went otherwise than D118-A reads: a repetition left empty.
It has no line under it that says the mismatch, and only My profile can submit one,
the first owner's fields being required.
The form's line still says it there, once, and the focus stays where it was.
Saying it under an empty repetition would have needed a submit count in NewPassword,
more than the smallest change.

The tests: `mismatch_said_once` of `test_first_owner.py`, used by
`test_password_rule.py` and `test_password_suggest.py`, replaces the checks of the
form's line; My profile's empty repetition is checked on the form's line alone.
The first owner's test with the first password empty had passed on the line its first
case left: the browser refuses that submit, and it now checks Again's line.

## D120-A: no font provider of Google Play services

Branch `claude/mobile-no-font-provider`, from `main`,
commit "fix(app): The Android app takes no emoji font from Google Play services",
merged as #511.
It takes away one of two causes; the WebView's, found on the way, is left (below).

**What the merged manifest showed.**
The foss debug build's merged manifest held androidx.startup's
`InitializationProvider` with three initializers:
androidx.emoji2's `EmojiCompatInitializer`,
lifecycle-process's `ProcessLifecycleInitializer`
and profileinstaller's `ProfileInstallerInitializer`.
The merger's report names emoji2 1.3.0 for the first, which appcompat 1.8.0 brings
with emoji2-views-helper; startup-runtime 1.1.1 comes with the three libraries.
Nothing else asks for a downloadable font: the app has no `res/font`,
no `preloaded_fonts` and no `FontRequest`,
and the merged resources hold only the font attributes' definitions.
The CI artifact of run 46146474349 (its later attempt) bears the cause out:
a query for "Noto Color Emoji Compat" reached the font provider in
`com.google.android.gms.persistent` a few seconds after nearly every start of
the app, 29 queries to 31 process starts,
and in that log the same dying process ended four other apps
that held its account provider.

**What changed.**
The app's manifest names androidx.startup's provider with `tools:node="merge"`
and removes the emoji initializer's `meta-data` (`tools:node="remove"`);
the other two initializers stay.
Lint's `MissingClass` is ignored on that element:
lint sees the compile classpath, and androidx.startup reaches the app at run time alone.
Nothing in the app uses EmojiCompat:
its two native texts are plain `TextView`s made in code,
and appcompat's own views leave emoji alone while EmojiCompat is not configured.
`ManifestTest`, a JVM test, reads the merged manifest that
`unitTests.isIncludeAndroidResources` hands the JVM tests:
no `EmojiCompatInitializer`, no preloaded font,
and androidx.startup's provider kept with exactly `ProcessLifecycleInitializer`
and `ProfileInstallerInitializer`, so that one a library update adds is seen.
It fails on main's manifest and passes on the branch's.
`app/README.md`, `docs/app.md`, `tools/app-emulator/README.md` and a comment in
`run.sh`'s `deaths` name the cause; `deaths` lists kills and classifies none,
so its code is unchanged.

**Deviations.**
The NOTE dates both CI deaths 2026-11-28;
the job logs date them 2026-11-27 (`ConnectPageTest`) and 2026-11-28 (`CodesTest`),
and the documents say so.
`gh run view --job <id> --log` printed nothing for the two jobs;
the REST call for a job's log read them.
The WebView takes fonts from the same provider:
after every start of the app with the initializer removed, the provider's log has
`name=Google Sans&weight=400&besteffort=false`, the weights 500 and 700,
and `name=Noto Color Emoji Compat&weight=400&besteffort=false`,
the WebView 113's prefetch, 29 times each to 33 starts of the app's process.
A probe on the emulator (`dumpsys activity providers`, not committed) saw the app
hold a stable connection to the provider 7 and 9 s after the WebView's start,
an unstable one alone at 12 s, none at 17 s and 27 s,
and the app lived through `am crash` of `com.google.android.gms.persistent` then.
In the whole suite one test's app was ended so, 2 s after its WebView's fonts,
on a busy emulator whose `com.google.android.gms.persistent` died every 30 to 60 s
for "bg anr" or "timeout publishing content providers".
No setting of the app's turns the WebView's fetch off.
The documents and the bullet say that the WebView's remains;
the NOTE's "the app stops taking it" holds for the initializer alone.

**Tests.**
`ManifestTest` on main's manifest: exit 1; on the branch: exit 0.
`:app:testFossDebugUnitTest :app:lintFossDebug :app:assembleFossDebugAndroidTest`:
exit 0, 180 JVM tests, 0 failed, lint clean (also after the last manifest comment).
`make app-emulator-test`, first run: exit 2, stopped before the suite,
the first setup not done within `APP_EMU_BOOT_TIMEOUT` 420 s, at a load of 25.
Second run, `APP_EMU_BOOT_TIMEOUT=900`: exit 2, the suite 30 tests, 29 passed;
`CodesTest.signOutWhileTheServerIsDownIsEndedByItsCode` failed,
the app ended "depends on provider …FontsProvider in dying proc …persistent".
That test run again, with the probe: exit 0, 2 of 2 passed.
After the review (`ManifestTest`'s exact set of initializers): the Gradle tasks
exit 0, 180 JVM tests, 0 failed, lint clean.
`GUIDELINES/shared/tools/check` on the committed tree: exit 0.
No Go and no page changed, so `make ui`, `go test` and the UI tests were not run.

**Left for the owner.**
What the suite does about the WebView's hold: run a test ended so again once,
turn the WebView's font prefetch off on the emulator alone
(WebView's command-line file on a debuggable image, not tried),
or take an image without Google Play services.
On a phone that process rarely dies.

**For the owner's phone.**
The app starts and shows its pages as before; the page's emoji are the WebView's.
Google Play services restarting can still end the app in the WebView's first
seconds, no longer through the emoji font; the phone check sees that by chance alone.

## D121-A: no binder call of discovery on the main thread

Branch `claude/mobile-discovery-off-main`, from `main` (a later one than D120-A's,
`main` having moved meanwhile), not on D120-A's branch,
commit "fix(app): Discovery's calls into the system leave the main thread",
merged as #512 after a merge of `main` with D120-A.

**The calls found on the main thread.**
`Discovery.search()`, which the bridge calls on the main thread:
the NsdManager's first making (a binder call that connects to the system's service),
the multicast lock's acquire, `discoverServices`;
a search's stop, from a new search, its time running out or `onStop`:
`stopServiceDiscovery`, `unregisterServiceInfoCallback` and the lock's release;
each service found: `registerServiceInfoCallback` (Android 14) or `resolveService`;
and `MainActivity.onStart` and `onStop`: the network callback's register and unregister.
No other call of the app's into those services exists.
No ANR's stack was at hand: the four of AP SteadyTests' Block 16 were not kept,
so the fix takes every call above off the main thread
rather than the one that blocked.

**What changed.**
`Discovery` makes its calls behind `Lan`, which `NsdLan` makes of the app's
NsdManager and a multicast lock of each search's own,
on a worker, a one-thread scheduled executor (`Discovery.worker`)
whose cancelled timer leaves it at once.
`search` and `stop` hand the work over and return;
the found events and the end come back on the main thread.
One worker serves the activity: discovery and the network callback,
so a stop runs after its start, and the lock goes last in each stop.
`onDestroy` asks the stop again and shuts the worker down,
which runs what was asked before and then ends;
anything asked later, a late callback of NsdManager's among it, is dropped.
The NsdManager and the Wi-Fi manager come from the application's context,
no longer the activity's.
A search that cannot start, the lock refused or `NsdLan` not to be made,
or whose call into the system throws on the worker, ends with the error,
and `Bridge` fails the page's `discover` with it,
as the call on the main thread did through `onMessage`'s catch:
the page says `connect.searchFailed` again
(review; the first build ended such a search as "nothing found",
or left the page searching where the worker's executor swallowed the error).
A search the system refuses as it browses still finds nothing, as on main.
`DiscoveryTest` (nine JVM tests) checks the order and the threads over a fake `Lan`,
and a refused lock and a `NsdLan` not made ending with their error.
The found path has no JVM case: `NsdServiceInfo` is a stub of android.jar there,
which throws as it is made, and the app's tests have no mocking library.
`ConnectPageTest` has a third case: once the page's own 5 s search at its start
has ended (`EmulatorTest.LIST_READY` and `!conn.searching`),
a search of a minute, the page closed once its lock is held (`dumpsys wifi`),
the lock let go within 15 s, the app in no error state, the page opened again.
Before the review the case waited for the page alone,
so the lock it saw could be the 5 s search's, let go by its own timer.
With the close's stop taken out of `onStop` and `onDestroy`, the case fails:
"never true within 15 s: the search's multicast lock let go after the page closed".
The system's log of that case shows the order: the page's own search stopped,
its lock released, then the case's search took its lock; at the close it stopped
and released.
The new case is no proof against the old ANR: on an emulator not loaded the old
code would likely pass it too (not run); `DiscoveryTest`'s caller that goes on
while the lock still waits is.

**Deviations.**
None from the NOTE's three points.
Beyond them: the `onDestroy` stop, a failed start's error carried to the page,
and the application's context for the system services.
No Go and no page changed, so `make ui`, `go test` and the UI tests were not run.

**Tests.**
Before the review: the Gradle tasks below exit 0, 185 JVM tests;
`make app-emulator-test` (`APP_EMU_BOOT_TIMEOUT=900`): exit 0, 31 of 31 passed,
no ANR and no kill of the app in the device's log.
After it:
`:app:testFossDebugUnitTest :app:lintFossDebug :app:assembleFossDebugAndroidTest`:
exit 0, 187 JVM tests (`DiscoveryTest` 9), 0 failed, lint clean.
The new case with the close's stop taken out: exit 2, failed as above
(a first try ended before the suite, Gradle finding no compatible device: exit 2).
`APP_EMU_CLASS=ch.metaworx.massimo.ConnectPageTest` (`APP_EMU_BOOT_TIMEOUT=900`):
exit 0, 3 of 3 passed, no ANR and no kill of the app in the device's log.
`GUIDELINES/shared/tools/check` on the committed tree: exit 0.

**For the owner's phone.**
Discovery on the home LAN still finds the `serve` there, its servers in the list
as before; the emulator hears none, so this is the phone's to show.
