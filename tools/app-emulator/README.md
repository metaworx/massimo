# App emulator test

`make app-emulator-test` runs `run.sh`:
the Android app's instrumented tests (`app/android/app/src/androidTest/`) on an emulator,
with the add-on "Massimo Server" (`app/android/server`), a second APK,
installed beside the app,
against two servers on the host built from this tree,
the fingerprint simulated (AP MobileApp, D71-A).
An emulator runs the WebView, the bridge, the Keystore and the system's
biometric prompt as a phone does;
the JVM tests of `app/android/app/src/test/` reach none of them,
and the UI suite (`tools/ui-test/`) puts a fake bridge in the app's place.

It needs Linux with KVM,
the Android SDK with the pinned emulator and system image, JDK 17, Go,
`curl` and `openssl` (and `unzip` and `sha1sum` for `sdk.sh fetch`),
and says which is missing before it starts anything.
In CI a run takes about 6 to 17 minutes, 12 in the middle,
from the emulator's start to the suite's end
(63 passing runs from 2026-11-28 to 2026-12-04, the job about 7 to 18 minutes,
on the Google APIs image, before AP MobileApp's D122-A):
about 2 to 4 minutes of builds, while which the emulator boots and sets up,
the enrollment's 35 to 60 s, and the suite's 4 to 12 minutes;
a host with its cores busy takes longer (below, "The first boot's time").
On the present image, without Google Play services,
the 17 passing runs of 2026-12-05 and 2026-12-06 took 11 to 14 minutes the job,
12 in the middle, and 10 to 14 its step that runs `make ui` and `run.sh`;
how those minutes divide was not measured on it.
These are the times of the one job that ran every test class;
since AP MobileApp's D197-B it runs in three legs,
each a part of the suite (below, "In CI"), and the legs' times are not measured yet.
The first run on a machine also fetches the test libraries.

## What it needs

- **KVM**, readable and writable by the user:
  the image is x86_64, which the emulator runs with hardware acceleration
  alone (`-accel on`), never in software.
  WSL 2 has `/dev/kvm` through Windows 11's nested virtualisation.
  Where it is `root:kvm` and mode `660`, the user joins the group `kvm`
  (`sudo usermod -aG kvm "$USER"`),
  then logs in again:
  the machine owner's step, which the target does not take;
  it says that KVM is not accessible, and stops.
  Until that new login, `sg kvm -c 'make app-emulator-test'`
  runs the target with the group, from a shell that predates it.
  CI's runners give the runner's user the device with a udev rule (below,
  "In CI").
- **The SDK** at `ANDROID_HOME`,
  as `app/README.md` sets it up ("The toolchain in WSL"), with `platform-tools`,
  and the emulator and the image that `pins.sh` names:

  ```bash
  sdkmanager emulator "system-images;android-34;default;x86_64"
  ```

  `sdkmanager` installs the newest revision of each,
  which may be newer than the pins: `sdk.sh check` says so,
  and the run goes on with it.
  `tools/app-emulator/sdk.sh fetch` installs the pinned revisions themselves,
  from Google's SDK repository,
  each archive held to the size and the SHA-1 the repository gives;
  a download that is cut, or that runs below 10 KiB/s for a minute,
  is tried again where it was cut (`curl -C -`),
  up to five times, five seconds apart,
  as `APP_EMU_FETCH_TRIES` and `APP_EMU_FETCH_DELAY` set them;
  it needs the SDK's licence accepted (`sdkmanager --licenses`) and accepts none itself.
  The two downloads are about 350 MB and 720 MB,
  some 3 GB once unpacked.
- **JDK 17** for Gradle, `JAVA_HOME=/usr/lib/jvm/java-17-openjdk-amd64`
  where another is the default.
- **Room in `TMPDIR`** (`/tmp` where it is not set) for the run's AVD,
  about 1.2 GB after a run on the Google APIs image,
  before AP MobileApp's D122-A, and not measured on the present one,
  its data partition able to grow to 4 GB:
  where `/tmp` is a tmpfs, that is memory, and `TMPDIR` names another place.
- **The host's tools**:
  Go, `curl` and `openssl` for the servers;
  `keytool` and `java` of the JDK, and `apksigner` of the SDK's newest
  `build-tools`, which sign the add-on a second time, with a key of the run's;
  `unzip` and `sha1sum` for `sdk.sh fetch`; GNU coreutils' `timeout`,
  `env -C` and `tail --pid` for the run; `flock` (util-linux),
  which takes the run's locks, and `ss` (iproute2),
  which finds the ports in use (below, "The ports").

## What it does

1. The checks above, then the checkout's lock and the run's slot,
   which gives it its ports (below, "The ports"), then the AVD `massimo-test`,
   made at each run in the run's work directory (below, "The results"),
   its settings written from the pins:
   the run's own, which no other checkout's run starts or rewrites,
   and made anew at no cost, since `-wipe-data` remakes its images anyway.
   `ANDROID_AVD_HOME` is not read; the run sets it for the emulator alone.
2. The emulator, without a window, audio or snapshots
   (`-no-window -no-audio -no-snapshot`), its data wiped (`-wipe-data`),
   so that every run starts from a phone just set up,
   with two CPUs, or as many as `APP_EMU_CORES` gives (below,
   "The first boot's time", on why not four),
   on the slot's console port, 5584 in slot 0,
   or on the one `APP_EMU_PORT` gives, an even port from 5554 to 5584,
   its serial `emulator-<port>` (below, "The ports");
   the kernel's messages in its log (`-show-kernel`),
   and the device's log kept from the moment `adb` sees it,
   so that a boot that stalls leaves both;
   SELinux is permissive (`-selinux permissive`) until the boot has ended,
   which `su 0 setenforce 1` then ends
   (below, "The core and Android's seccomp filter").
3. While it boots, the two servers, the app's debug and test APKs and the
   add-on's debug APK built,
   the Go builds, the servers' start and Gradle's build one after the other,
   and a copy of the add-on's APK signed with a key made for the run,
   which is not the app's, its password on no command line.
   The run logs how long each part took (`app-emulator: <part> took <n> s`:
   the Go build, the servers' start, Gradle's build, the build phase,
   the wait for the boot past the builds' end, the enrollment), and where
   `GITHUB_STEP_SUMMARY` is set, as CI sets it,
   writes the same into the job's summary as a table (AP SteadyTests, D151-F).
4. Once it has booted (within `APP_EMU_BOOT_TIMEOUT`,
   counted from the builds' end, so that a slow first build takes none of it;
   420 s as CI sets it, and where it is not given,
   420 s grown with the host's load, below, "The first boot's time"):
   the error dialogs off first (`hide_error_dialogs`, below, "The ports"),
   its animations and autofill off, the screen kept on;
   then, within the same time, the end of its first setup awaited,
   as the system and SystemUI see it, on two looks in a row at least 3 s apart:
   `user_setup_complete` and `device_provisioned` are 1,
   which the emulator's setup app sets as it ends,
   SystemUI's own dump has the device provisioned and the setup complete,
   and its keyguard has the SIM ready;
   where that does not come, the run stops,
   saying the step it waited for, what `adb` last said of it,
   how often SystemUI was started and why the system killed it,
   and the host's load;
   only a SIM that the system itself does not have by then
   (`gsm.sim.state` neither `READY` nor `LOADED`),
   as a modem that never answered leaves it,
   is not waited for: SystemUI then has no SIM events to come,
   which would bring the lock screen back,
   so the run goes on with a warning,
   the radio's log in the device's (below, "The results");
   then its captive-portal check off (`settings put global captive_portal_mode 0`),
   the value read back, three tries,
   and Wi-Fi off and on, since Android reads the setting as a network comes up,
   each step waited for in `cmd wifi status` (off within 30 s,
   connected again within 60 s):
   the emulator's Wi-Fi at times never got its internet validation,
   and the mobile data then stayed the default network,
   which `RouteTest.onePageAtHomeAndAway` cannot run on (AP MobileApp, D214-C);
   a setting that does not stick, or a step not seen in time, is a warning;
   then the PIN `1111` set (`adb shell locksettings set-pin`),
   which a fingerprint needs,
   the lock screen taken away before it and, with the PIN, after it;
   `adb reverse` for both servers' ports,
   the owner's key written to a file on the emulator,
   both the add-on's APKs pushed there, the one signed as the app installed,
   the helper started (below).
5. A guard started that keeps the lock screen away while Gradle runs,
   looking every five seconds, the PIN typed where it shows:
   a SystemUI that stopped answering and was started again shows it anew,
   and an enrollment run under it finds nothing of Settings;
   `keyguard.log` says each change it saw,
   SystemUI's pid among them, so that a SystemUI started again shows there.
   It reads the window manager's policy and the activities' keyguard state alone,
   since `dumpsys window`'s whole dump opens with the last ANR's copy of the state.
6. The finger enrolled by `EnrollTest` alone (below, "The fingerprint");
   where that did not run and pass, strict or not, the run stops there.
7. `:app:connectedFossDebugAndroidTest` on that emulator alone (`ANDROID_SERIAL`),
   given the servers' addresses and fingerprints, the user,
   the PIN, the name of the key's file and the add-on's two APKs
   as the instrumentation's arguments;
   `APP_EMU_CLASS` runs one class, or one `class#method`, or a comma-separated
   list of them (CI's legs, below, "In CI").
   After it, and after the enrollment's run,
   what the run ran (below, "The results").
8. Everything stopped, the emulator by its console,
   and what the run leaves in `results/`,
   also where a signal (`INT`, `TERM`) stops it:
   Gradle runs in the background and is waited for,
   so that the trap runs at once,
   and the cleanup takes the screens and the report home first,
   each step of it bounded.

Every `adb` command names the emulator by its serial: a phone that `adb` knows,
over USB or wireless debugging, is never sent anything.
The orchestrator runs each test in an instrumentation of its own,
the app's data cleared before it (`clearPackageData`),
its Keystore keys with it,
so that every test starts from the app installed anew.
The orchestrator clears the app's data alone:
a test of the server on the phone clears the add-on's too,
and takes it off the battery list (`Local.fresh`),
and installs it again where a test before took it away or put the
other-signed one in its place (`Local.restore`).

## The servers

`servers.sh` builds `massimo` from the checkout, the page's parts first,
and starts two servers on the slot's ports,
in slot 0 `a` on `127.0.0.1:9443` and `b` on `127.0.0.1:9444` (`APP_EMU_API_PORT_A`, `_B`;
below, "The ports"), each in a temporary directory of its own with its store,
`MASSIMO_ENV_FILE=/dev/null`, so that nothing of the checkout's `.env` is read,
over HTTPS with the certificate the server's own CA signs at its start,
which names `10.0.2.2` too, the emulator's name for the host's loopback,
for `AddLinkTest`'s links, since a link holds no loopback address,
against a fake Cube of its own with the UI suite's greeting (`tools/ui-test/greeting.txt`,
the serial `KEQ0000100`), with no proxy,
no announcement and no search but at its fake Cube.
The owner's key, the servers' `MASSIMO_API_TOKEN`, is made for the run;
the user `tester` (role operator) signs in with a password.
`tester-maker` (role owner) is the maker of `InvitationTest`'s invitations,
added by the command line:
the settings key has no password, so the API makes it none.
Server `b` takes a new key before it starts (`massimo store new-key`),
its old CA's public key handed to the tests as `massimoOldCaB`:
`ServerCaTest` follows it from that CA to the new one by the statement the old
key signed.
The fingerprint each server's log names as it makes its certificate
(for `b` the certificate's file) is checked
against the one it answers with, and handed to the tests,
which compare it with the one the app pinned and pin it to read the audit.
The directories go at the end of the run.

## The ports

A run holds a slot, which gives it seven ports of its own,
so that runs from two checkouts at once need no setting (`slots.sh`;
AP EmulatorRuns, D2-A).
Slot `k`, from 0 to 7, gives the console port of slot 0 - 2k,
and each other port of slot 0 + 2k:

| Port | Slot 0 | Slot `k` | Setting |
|---|---|---|---|
| the emulator's console, its serial `emulator-<port>` | 5584 | 5584 - 2k | `APP_EMU_PORT`, even, 5554 to 5584 |
| server `a`, server `b` | 9443, 9444 | 9443 + 2k, 9444 + 2k | `APP_EMU_API_PORT_A`, `_B` |
| their fake Cubes | 62941, 62942 | 62941 + 2k, 62942 + 2k | `APP_EMU_CUBE_PORT_A`, `_B` |
| the fake Cubes' discovery | 23941, 23942 | 23941 + 2k, 23942 + 2k | `APP_EMU_DISCOVERY_PORT_A`, `_B` |

The console ports count down, from 5584 to 5570,
because `adb` finds an emulator by itself, after its server restarts,
on the console ports 5554 to 5584 alone (it looks at 5555 to 5585).
An emulator on another port is known only to the server it told at its start,
and a later `adb` call loses it where that server was started again,
by `adb kill-server`, a crash, or a client of another version.
So `APP_EMU_PORT` takes an even port from 5554 to 5584 alone,
and any other stops the run before it starts anything (AP EmulatorRuns, D6-B).
A setting given replaces that port alone, in every slot.
The run takes the first slot whose lock it can take,
whose emulator `adb` does not list (one left by a killed run,
which holds no lock) and none of whose ports listens,
the console's pair (its port + 1, adb's) among them;
`ss -Hltun` reads the listening sockets without connecting to them,
since a connection to another program's server would put an error in its log.
It says each slot it passed over and why,
then the slot and its ports;
where none of the eight is free, it stops before it starts anything.

A slot's lock is a `flock` of the file `massimo-app-emulator-slot.<k>.lock` in
`APP_EMU_LOCK_DIR`, `/tmp` where it is not set, not `TMPDIR`,
so that runs with other `TMPDIR`s see one another's;
the file is made where missing, readable by everyone, opened for reading,
so that one another user made serves too, and it stays;
a lock path that is a link or no regular file, a FIFO among them,
is passed over.
A run also locks this directory, `tools/app-emulator/`:
a second run of the same checkout would take the first one's `results/`
and the build and the reports in `app/android/`,
so it stops at once and says that a run of this checkout is going;
it waits for that, or runs from another checkout.

The locks are taken after `adb devices`, which starts `adb`'s server,
then handed to one holder, `tail --pid` of the run,
which a subshell starts and leaves, so that it is none of the run's children,
and which ignores `INT`, `TERM`, `HUP` and `QUIT`:
it keeps them until `run.sh` has ended and been reaped, however it ends,
a signal to its whole process group (Ctrl-C,
`timeout`) and a `kill -9` among it,
so also while the cleanup still writes `results/`,
and lets them go within about a second.
Nothing else the run starts holds them,
neither an `adb` server that a later `adb` call starts again
nor a loop of the run's that a `kill -9` leaves running.

Two runs at once share the host.
On a 16-core host, two runs started together booted their emulators
in about 165 s each at a light load (a load average of about 2)
and in about 335 s each with the host's load near 20,
against 80 to 111 s for one alone.
A busy host also slows SystemUI, which draws the lock screen.
It can see the end of the first setup and the SIM up to two minutes after the system,
about 4 to 116 s after the settings in the runs,
the longest in a SystemUI started again,
and where the PIN was set before then,
the lock screen comes back as it does, under the enrollment.
It can also stop answering for long enough to be declared not responding;
with the error dialogs on and no lock screen showing just then,
the system leaves it running behind its "isn't responding" dialog,
no PIN typed reaches the lock screen,
and Settings' enrollment ends under it.
Before D5-A, four of eight runs failed so,
three of them started two at once,
each while other programs' tests kept the load average at 10 or more.
So the run sets the PIN only once SystemUI too has seen the setup end,
as "What it does" says above,
after which the lock screen does not come back by itself while that SystemUI runs,
and turns the error dialogs off (`settings put global hide_error_dialogs 1`):
the system then kills a SystemUI that stops answering and starts it again.
During the wait for the setup, in each run of two at once,
SystemUI was killed twice: for its ANR,
then, started again, for its content providers' timeout,
which the setting plays no part in;
the wait went on with the new SystemUI.
After the PIN it costs more.
A SystemUI started again, after its ANR or a restart of the system,
shows the lock screen at its start and again at its first SIM events,
and an enrollment or a prompt going on ends with the old one:
Settings is stopped, and `Fingers.enroll` waits out its 240 s;
the guard's PIN then only clears the screen.
In the runs, SystemUI's ANRs came within 75 s of its start alone,
mostly before the setup's end.
An app in front that stops answering is killed so too.
The app was, four times in AP SteadyTests' runs of 2026-11-28,
at the connect page's close:
discovery's calls into the system held its main thread 5 to 6 s,
and the activity's pause timed out;
they are made off the main thread since (AP MobileApp, D121-A).
The app goes with its instrumentation ("Test instrumentation process crashed"),
which the run names after a failure (below, "The results"),
and Settings so ends the enrollment;
the run names the app's lines alone,
so Settings', SystemUI's and the other apps' ANRs are in `logcat.txt` only.
`Rig.quiet` presses the dialog's Wait at a test's start alone,
so it never offered Wait to an ANR in the middle of a test,
and it now matters only where the setting was refused.
`APP_EMU_BOOT_TIMEOUT` counts the wait for the setup too,
which "The first boot's time" measures (below);
two runs at once want a host with cores to spare.

## The first boot's time

`APP_EMU_BOOT_TIMEOUT` counts from the builds' end
until the boot and the first setup have ended, as step 4 waits for them.
Where its time goes was measured for AP SteadyTests (D25-A, 2026-11-29),
on the Google APIs image, before AP MobileApp's D122-A:
in CI from `run.sh`'s lines in the 196 runs of the job since 2026-11-25
and from the device's log of 13 passing runs and the failed one;
on a 16-core workstation at a load of 25 to 54,
from 24 runs of `make app-emulator-test` and the device's log of seven.
The times are in seconds after the emulator's start, the setup's after the boot.

| Where | Builds' end | Boot (`sys.boot_completed`) | SystemUI's SIM | Setup's end seen |
|---|---|---|---|---|
| CI, passing | 102 to 251 | 47 to 72 | 46 to 81 | within 4 s of the first look, in all 106 runs that waited for it |
| CI, run 46098407458 | 150 | 54 | never | missed 420 s |
| Workstation, passing | 23 to 164 | 71 to 320 (`run.sh`'s "booted") | up to 548 after the boot | 25 to 595 after the boot |
| Workstation, failing | 72 to 130 | 274 to 391 | - | missed 420 s (three) and 900 s (two) |

- **In CI the deadline is a margin:**
  the emulator has booted, and its first setup has ended with the SIM,
  before the builds end, in every run.
  The one setup that did not end waited for a SIM the emulator's modem never gave:
  the radio's daemon answered once, 44 s after the start, and then nothing,
  and the system broadcast no SIM state in nine minutes.
  No longer deadline would have helped;
  a SIM the system does not have is no longer waited for at the deadline (step 4),
  and the device's log, `logcat.txt`, holds the radio's for the cause.
- **On a loaded host the emulator waits for the host's CPUs:**
  at a load of 37 its two CPUs spent three quarters of their time waiting
  (`top`'s host share on the emulator),
  and the system kills a SystemUI that misses its own fixed limits:
  for an ANR at its keyguard's start (the error dialogs are off, "The ports"),
  and, started again, for not publishing its content providers within 10 s.
  In one run SystemUI was started nine times (killed three times for its ANR,
  five for its providers) before one started in time, 548 s after the boot,
  while the system had had its SIM since 67 s;
  SystemUI's dumps meanwhile timed out (the system's 5 s),
  "Failure while dumping the service: java.io.IOException: Timeout",
  which the run's message now says.
  That setup ended 773 s after the builds' end,
  and in the suite that followed, at a load of 36 to 54,
  SystemUI was started again five more times,
  each time with its lock screen, and 20 of the 31 tests failed under it.
- **So the deadline grows with the load where it is not given:**
  420 s times the host's load per core where that is above 1,
  from the highest one-minute load average since the builds' end,
  1050 s at a load of 40 on 16 cores;
  `APP_EMU_BOOT_TIMEOUT` given, as CI gives 420, is the deadline as it is.
  Where SystemUI's restarts do not end, no deadline helps:
  the run's message says how often SystemUI was started,
  why the system killed it and the host's load,
  and such a host wants cores to spare before the suite can run.

What two more CPUs would do, and what the radio's log costs,
was measured for AP SteadyTests (D36-A, 2026-12-04),
on the Google APIs image too,
on the same 16-core workstation,
one run each, `APP_EMU_CORES` 2 and 4,
the host quiet but for other sessions' Go tests (a load of 3 to 30),
then with 24 busy loops more (a load of 31 to 49).
The emulator's share is its process' CPU time on the host
(its CPUs and SwiftShader's drawing),
the steal the guest's own count of the time its CPUs waited for the host's.

| Run | Booted | Setup's end after the boot | SystemUI started (killed) | Emulator's share, steal | Run |
|---|---|---|---|---|---|
| 2 CPUs, quiet | 146 s | 77 s | 3 (ANR 1, providers 1) | 362 %, 3 % | 31 of 31 passed, 21 min |
| 4 CPUs, quiet | 88 s | 31 s | 1 | 472 %, 1 % | 31 of 31 passed, 25 min |
| 2 CPUs, loaded | 335 s | 501 s | 1 (none; an ANR) | 113 %, 55 % | the enrollment gave no results, stopped |
| 4 CPUs, loaded | 512 s | 449 s | 9 (ANR 7, providers 1, a broadcast 1) | 161 %, 74 % | no finger within 240 s |

- **Four CPUs do not pay:**
  on the quiet host they booted sooner,
  but the run took four minutes more,
  the host's load up to 30 by then against 18;
  on the loaded host the boot took longer,
  the CPUs waited for the host's three quarters of their time,
  and SystemUI went round its kill loop, killed seven times for its ANRs.
  More CPUs to wait for buy nothing where the host has none to give;
  CI's runners, four cores for the emulator, the builds and the servers,
  would only share the same four more ways.
  So the AVD keeps two (`hw.cpu.ncore=2`),
  and `APP_EMU_CORES` is there for a host that wants to measure it again.
- **SystemUI's kill loop** comes with the load and not with the CPUs:
  in the five passing runs of CI whose device's logs were still kept,
  of 2026-11-28 and 29,
  SystemUI was started once and never killed,
  and the ANRs there were Google Play services' alone.
  The error dialogs stay off (AP EmulatorRuns, D5-A):
  a SystemUI that misses its limits is killed for its ANR and started again,
  where with them on it would stay behind its dialog;
  its content providers' 10 s kill it whatever the setting.
- **The radio's lines** (`RILJ`, `RIL`, `Telephony` and the like),
  some 1,000 to 2,600 a run,
  are 1 to 3 per cent of the device's log of 80,000 to 140,000 lines.

## The core and Android's seccomp filter

The add-on "Massimo Server" carries the server as a native library, the core,
which runs inside the add-on's own process
(AP MobileApp v2.0, Block 7; `docs/app.md`, "The server on the phone").
On the emulator's x86_64 image the first start of the core killed the process that loaded it
(the app's, when the app carried the core):
`Fatal signal 31 (SIGSYS), code 1 (SYS_SECCOMP), syscall 6`,
in the thread that called `Start`.
System call 6 on x86_64 is `lstat`.
Android's seccomp filter for apps does not allow it,
and the core's SQLite (`modernc.org/libc`, `Xlstat` in `libc_linux_amd64.go`)
calls it directly on linux/amd64,
where Go's own `os.Lstat` uses `fstatat`.
On arm64, the phones' architecture,
the same function calls `fstatat`, which bionic uses itself:
that is read from the source and has not been seen on a phone.

Zygote installs the filter in every app it forks,
unless SELinux is permissive when zygote itself starts
(its log then says `seccomp disabled by setenforce 0`),
and it reads the mode once.
`setenforce 0` on a running emulator changes nothing for the filter,
and a zygote started again costs a restart of the whole system.
So the run starts the emulator permissive (`-selinux permissive`)
and sets SELinux to enforcing as soon as the system has booted
(`su 0 setenforce 1`, which the image allows, as `RouteTest` relies on):
the apps forked from then on have no seccomp filter,
and SELinux judges them as it does on a phone.
The run stops where `getenforce` does not say Enforcing then.
What the emulator cannot show of the core is Android's seccomp filter on a phone.

The tests of the server on the phone (`LocalModesTest`, `LocalServiceTest`,
`LocalAddonTest`, `LocalOwnerTest`) are skipped by an assumption
where the add-on was built without the core
(`app/android/core/core.aar`, `make app-core-android`; `docs/app.md`, "The build"),
or where the suite was given no add-on,
and a strict run, as CI's is, fails a test that was skipped:
the job that runs them builds the core first.

## The fingerprint

A test inside the emulator cannot reach the emulator's console,
which alone touches its fingerprint sensor (`adb emu finger touch`).
So a test asks for each touch with a line in the log,
`touch <n>` under the tag `MassimoEmu`,
`n` rising across the suite (`Rig.touch`), once the prompt it waits for shows,
and `fingers.sh` reads the log (`adb logcat -v raw -s MassimoEmu:I`) and answers
each such line once, with `finger touch 1` and `finger remove`,
a touch and its lift.
It refuses a serial that is not an emulator's before it calls `adb`.
A prompt still shown after a touch is touched again, three times at most.
A test that cancels a prompt presses its Cancel through UiAutomator,
and where the prompt has none, as from Android 11 on,
where it takes the PIN and shows "Use PIN" instead, presses Back,
as a user does.

A touch the console refuses is said in `fingers.log`, and the helper goes on;
a log that ends while `adb` still sees the emulator is read again,
the asks answered before skipped.

The finger is enrolled once per emulator, before the suite,
by `EnrollTest` alone, which `run.sh` runs first:
the system's Settings, from `android.settings.FINGERPRINT_ENROLL`,
driven by UiAutomator, the PIN typed where it asks for it,
its More and I agree pressed,
each touch of the sensor asked of the helper as above,
until the phone has a strong biometric (`Fingers.enroll`).
Where it fails, the run stops with Settings' screen kept,
and the suite does not start.
So it does where Gradle passes without it:
on a loaded host the enrollment can end with "No test results",
which Gradle passes,
and the suite would then run with no finger enrolled,
so its results are judged strictly in every run,
whatever `APP_EMU_STRICT` says (`judge.sh`; AP SteadyTests, D40-A).
Each case only checks that a finger is enrolled (`Fingers.check`),
so that a failed enrollment is one failure, not a wait in every case.
In the suite's own run `EnrollTest` passes at once.

## The cases

| Test | What it checks | Block |
|---|---|---|
| `KeepTest.aServerIsAddedAndItsCertificateConfirmedByThePassword` | a server added by its address, confirmed by the password: its certificate and its box CA pinned | 2 |
| `KeepTest.theLoginIsKeptAfterAPasswordSignInWithOnePrompt` | the login kept after a password's sign-in, one prompt, the key made at the server (its audit) | 8, 17 |
| `TapTest.aTapAsksForTheFingerprintAndItsCancelOpensTheCard` | a tap with no session held asks for the fingerprint and opens the page signed in; cancelled, at its card with the fingerprint button | 15 |
| `TapTest.aServerAskedAtEachReturnAsksAtEveryTap` | a server asked at each return, opened twice from the list, asks twice | 15 |
| `TapTest.thePageIsCoveredAfterHomeUntilTheFingerprint` | the cover after Home, taken away by the prompt, one prompt per return (D125-A) | 15 |
| `TapTest.aCoveredPageMadeAnewWhileHiddenStaysCoveredUntilTheFingerprint` | a covered page made anew by a night mode set while the app is hidden stays covered and asks once; the switch back, made in front, covers nothing (D129-A) | 15 |
| `TapTest.backFromTheListLeavesTheAppAndTheServersPageShowsItsCard` | the list forgets the pages before it, Back from it leaves the app, and the server's page reached again without a tap shows its card | 15 |
| `TapTest.theCardNamesItsServerAndTheMenuOpensItsSettingsAndTheApps` | the card's server line and its ⓘ, ☰'s This server's settings and App settings | 15 |
| `TapTest.signOutOnAServersPageShowsTheList` | Sign out on a server's page ends the session at the server (`GET /api/v1/me` refused) and shows the list, the app holding no session there | 20 |
| `TapTest.theListsCallsAfterItOpensAServerDoNotCrashTheApp` | the list calls the bridge in the tasks after the open's answer, before the server's page commits: the server's card shows and the app lives (D128-A) | 15 |
| `ForgetAllTest.forgetAllAsksOnceForTwoServers` | Forget all over two servers without a session, one prompt, each key revoking itself (both audits) | 17 |
| `SessionsTest.turnOffWithASessionRevokesTheKeyWithItAndSignsItOut` | Turn off with a password's session held beside the kept login, signed in at the card of a tap whose prompt is cancelled (the keeping holds its key's session since D165-A): no prompt, the key revoked with the session, which is signed out after (the audit) | 16 |
| `SessionsTest.turnOffWithoutASessionRevokesTheKeyWithItselfAfterThePrompt` | Turn off without a session: the prompt, the key revoking itself (the audit) | 16 |
| `SessionsTest.removeSignsTheSessionOutFirst` | Remove of a server without a kept login signs its session out, which the server then refuses | 16 |
| `ListTest.exitLeavesTheRecentAppsAndItsSessionIsEndedAtTheNextStart` | Exit from the list's ☰ ends the app's task with nothing sent, and the session it dropped is ended by its code at the next start (the audit) | 19 |
| `ListTest.backClosesTheMenuThenTheSettingsThenLeavesTheApp` | Back closes ☰, then a server's settings, and leaves the app from the bare list | 19 |
| `ListTest.storeLoginKeepsTheLoginWithOnePrompt` | Store login keeps the login of the session held with one prompt, its key made at the server | 19 |
| `ListTest.thePullDownChecksEveryServer` | the list pulled down checks every server again | 19 |
| `ListTest.aPageThatFailsToLoadReturnsToTheList` | a server's page that fails to load gives way to the list, which says the server does not answer | 19 |
| `ListTest.aCertificateThatChangedKeepsItsDialogAndSaysNothingOfAnAnswer` | a certificate that changed keeps its dialog, and the list says nothing of a server that does not answer | 19 |
| `HeldTest.theNightModeKeepsTheSessionHeld` | the phone's night mode, which makes the activity anew, keeps the session held in memory | 21 |
| `HeldTest.aSessionTheServerEndedIsNotLoggedOut` | a session the server ended itself, replaced by its key's next one or revoked with its key, is not logged out: no refused logout in the audit | 21 |
| `CodesTest.aSessionTheProcessForgotIsEndedByItsCode` | a session the process forgot is ended by its revoke code at the next start (the audit's `token.revoke_code`) | 21 |
| `CodesTest.turnOffWhileTheServerIsDownLeavesCodesTheNextContactTakes` | Turn off while the server does not answer leaves the key and the session, which the next contact ends by their codes | 21 |
| `CodesTest.signOutWhileTheServerIsDownIsEndedByItsCode` | Sign out while the server does not answer leaves the session, which the next contact ends by its code | 21 |
| `CodesTest.removeWhileTheServerIsDownEndsItsSessionWhereItIsFoundAgain` | Remove while the server does not answer keeps the session's code in `gone.json`, posted where the server is found again at its node | 21 |
| `CodesTest.aKeyLeftWithoutItsCodeIsRevokedAtTheSignInAndSaidSo` | a key left from a login kept before version 6, without a code, is revoked at the next sign-in, and My profile's toast says so | 21 |
| `CodesTest.aKeyLeftWithItsCodeIsTakenAtTheProbeAndNoToastShows` | a key left with its code is taken at the probe, and no toast shows | 21 |
| `CodesTest.aServerAddedAgainWithItsNodeTakesItsCodesBack` | Remove while the server does not answer, then the server added again with its node: `save`'s answer shows the session left waiting, `gone.json` holds it no more, and the next contact ends it by its code (D117-A) | 20 |
| `ConnectPageTest` (two tests) | the connect page and the bridge at contract version 9, a server's call refused | 3, 19 |
| `ConnectPageTest.theConnectPageClosedWhileItSearchesLetsTheLockGoAndTheAppAnswers` | the connect page closed while a search of a minute runs, the page's own search at its start ended first: Wi-Fi's multicast lock let go within 15 s (`dumpsys wifi`), the app in no error state, and the page opened again (D121-A) | 21 |
| `PasswordConfirmsTest` (four tests) | the password confirms a new server: added, pinned and signed in at, with a second factor of a user of its own (`<user>-factor` at both servers); a relay with a CA of its own gets no sign-in; a drop and the page loaded anew end one (AP AppPages v2.2, Block 31) | 31 |
| `InvitationTest.aNewServerJoinsByTheCodeAndTheGuestsKeyIsMadeAndRevoked` | an invitation's link with the code at a new server: the last question and no password sheet, the sign-in card filled, a password chosen, the guest's apartment shown, the code not in the app's log or files, and not in the activity's saved state; then the guest's key made and revoked by Remove (AP Apartments v1.6, Blocks 15, 16) | Apartments 16 |
| `InvitationTest.aSavedServerAsksFirstAndTheNameAloneAsksForThePassword` | the same link at a saved server asks first and opens nothing before the tap; the name alone brings the password sheet, the name filled in; the empty code asks for the code on the page. The name alone starts the app cold (`onCreate`); a cold start by a link with `invite` is not tested, the app dropping such an intent's data, by which `ActivityScenario` follows the activity | Apartments 16 |
| `LocalModesTest.offIsTheDefaultAndNothingRuns` | the app and the add-on installed anew: mode `off`, nothing listens at 8099, no service, the core's library not loaded into the add-on's process, which the app has bound, and the page's calls for servers still answer | v2.0, 7 |
| `LocalModesTest.whileTheAppIsOpenServesInFrontAndFreesThePortInTheBackground` | mode `foreground`: with the app in front `GET /healthz` answers at the loopback, no service; after Home the port is closed (the Cube is freed), and open again when the app returns | v2.0, 7 |
| `LocalModesTest.whileTheAppIsOpenFreesThePortWhenTheScreenGoesOff` | the same with the screen going off: the port closes, and opens again with the app | v2.0, 7 |
| `LocalModesTest.otherDevicesConnectInTlsOnlyWhereSwitchedOn` | the switch for other devices: off, nothing listens at the phone's own address; on, the server listens there too, answers TLS by the box's own certificate authority, and redirects a plain request from another address (added to the loopback as root) to `https://`; its certificate and its link name the phone's address, and the core's log says it was announced on the LAN; off again, the address is closed | v2.0, 7 |
| `LocalServiceTest.alwaysRunsInTheBackgroundAndTheNotificationSwitchesItOff` | mode `permanent`: the add-on's `CoreService` a foreground service of the type `connectedDevice`, its notification and Wi-Fi lock, the server answering with the app in the background; the notification's Switch off ends the port, the service, the notification and the lock, the mode kept off | v2.0, 7 |
| `LocalServiceTest.aSecondSwitchOffToAStoppedServiceLeavesNothingRunning` | a double tap on Switch off: after the first the service, the notification and the Wi-Fi lock are gone; the second command, sent to the service as the button sends it (as root, since the service is the add-on's alone), starts a new one that stops itself and holds nothing (3 s without a service, a notification or a lock), the mode stays off and Always can be chosen again | v2.0, 7 |
| `LocalServiceTest.alwaysGivesWayToWhileTheAppIsOpenAndToOffThroughTheBridge` | `permanent` to `foreground` ends the service, the notification and the lock and leaves the server up while the app is in front, which then follows the app; `off` ends everything | v2.0, 7 |
| `LocalServiceTest.alwaysOpensTheBatteryListAndTheAppIsBackAfterBack` | `permanent` with the notification permission given opens the add-on's screen and the system's battery list (Settings), the server runs under it, and Back brings the app back with Settings gone | v2.0, 7 |
| `LocalServiceTest.alwaysAskedForTheNotificationsAndRefusedStillRuns` | `permanent` asks for the notification permission in the system's dialog once, for the add-on; refused, the service and the server run, no notification is posted, and the status says so | v2.0, 7 |
| `LocalAddonTest.removedWhileBoundTheCardOffersItAndTheAppGoesOn` | the add-on uninstalled while the app has it bound and the server runs: the port closes, the card says that it is absent and offers it (its download page, which the test takes and does not open), the calls that change the server are refused, and installed again it is taken in without a reload | v2.0, 7 |
| `LocalAddonTest.absentAtTheStartTheCardIsOnlyWhereTheAddOnCanBeHad` | no add-on at the start: status `absent`, and the card offering it only where the add-on can be had (`arm64-v8a`), else no card, as on the emulator's x86_64 | v2.0, 7 |
| `LocalAddonTest.anAddOnSignedWithAnotherKeyIsNeverBound` | an add-on signed with another key: status `untrusted`, the card saying so with neither modes nor offer, its process never started and its services not bound | v2.0, 7 |
| `LocalAddonTest.anAppThatIsNotTheAddOnsOwnIsRefused` | another app, the test APK, signed with the very key, binds the add-on's service (`StrangerActivity`) and makes each call of the link: every one is refused with `SecurityException`, and nothing changes | v2.0, 7 |
| `LocalAddonTest.stoppedWhileBoundTheAppStaysAndBindsItAnew` | the add-on force-stopped while bound: the app goes on, the card says that it does not answer, the next status binds it anew and the server runs again; so too after its process is killed | v2.0, 7 |
| `LocalOwnerTest.theOwnerMadeInTheAppSignsInAndANewPasswordReplacesTheOld` | a mode is refused before there is an owner; the owner made through `massimo.core.createOwner` signs in at the server's own page; a password set again through `core.setPassword`, with the server running and with it off, replaces the one before, ends the sessions of before and leaves `core.users()` naming the owner | v2.0, 7 |
| `EnrollTest.aFingerIsEnrolled` | the finger enrolled through Settings, run alone before the others | 18 |

A step on the list or a server's page is a script in the WebView (`Page`),
as a tap would reach the page; the prompt is the system's, found by its title,
the app's text.
What the server did is read from its audit (`GET /api/v1/audit?user=tester`,
with the owner's key) and from `GET /api/v1/me`.

## How a test waits

A test waits for the thing it checks, never for a fixed time,
as `docs/testing.md` says ("A steady test").
It waits through the suite's kit, never with a loop or a latch of its own:

| Call | What it does |
|---|---|
| `page.waitFor(js, what)` | evaluates `js` in the page every 250 ms until it is true, and returns its value; each try waits 5 s for the page's answer, and a try not answered in time is asked again, not failed; fails after 30 s: "never true within 30 s: *what*", with the page's address |
| `page.waitConnectPage(what, and)` | waits as `waitFor` does until the connect page is loaded, and `and` with it is true: the first wait after a launch, since the blank document shown before the page is complete too and has the app's channel, and a script run in it is lost when the page replaces it |
| `page.run(body, what)` | runs `body`, the body of an async function, in the page and waits for its promise as `waitFor` does: what it resolves, as JSON, or the failure of `what` with the error it rejects with, or with the page replaced while it ran |
| `page.eval(js, what)` | one script and its answer within 15 s: a step, not a wait |
| `page.touch(selector)` | taps an element with a finger, as a user does, once it has stood still for 12 frames in a row (a box that opens is placed a frame after it, the page scrolled for it, and a finger put where it was read is lost); `page.click` clicks in the page, with no user activation |
| `Wait.until(what) { cond }` | checks `cond` every 250 ms until it holds; fails after 30 s, naming `what`: a thing outside the page, such as the activity made anew |
| `Wait.within { cond }` | the same, failing nothing, and says whether it held, for a caller whose failure says what it saw: the app's tasks gone, the audit's revoke by code (`Host.revokedByCode`) |
| `Wifi.settled(ms)` and `Wifi.cycle(ms)` | a test that changes the phone's network by Wi-Fi off and on (`RouteTest`): the app hears of the default network alone, so `settled` waits until that is a Wi-Fi network, and a Wi-Fi not yet checked, or not connected, leaves it to the mobile data, where turning Wi-Fi off changes nothing; `cycle` takes it, turns Wi-Fi off, waits until the default network is another or none, turns it on and waits until it is Wi-Fi's again, and turns it on again where a step failed, so that the next test has its network; each wait is `Wait.within` with the length the caller gives, and a failure names the default network, each network's transports and whether it was checked, and the framework's word on Wi-Fi (`Wifi.state`) |
| `Host.stamp()` and `Host.refusedSince(stamp)` | not a wait but a window: the server's clock before a step, and the rows of refused requests that began after it, judged by their time (`stamp` waits a second so that the setup's refusals are before it, and a row that began before the stamp and ended after it fails the test naming it; a row names only its first request's action); the server writes an address's refused requests as one row when their minute ends, so its id comes after later steps and `since(mark)` would blame a refusal of the setup on the step (AP MobileApp, D126-A); every test that reads refused rows takes it, after a sleep past the minute (`HeldTest`) |
| `Rig.device.wait(Until…, ms)` | UiAutomator's own, for the system's window: the prompt (`Prompt`), a dialog |

`page` is `Page(sc)`, over the test's `ActivityScenario`:
`EmulatorTest` makes it at each launch,
and a test that launches its own activity makes it too,
as `ConnectPageTest` does.
`what` names the step as the failure reads,
never the script, which may hold the password.
A page navigating meanwhile may never answer a try,
and the main thread held up answers it late:
the WebView's first start held it 4 s once,
and `ConnectPageTest`'s own copies of the waits,
a 5 s latch that failed at once, failed it there (AP SteadyTests, Block 16).

Still written by hand:

- **A sleep before "nothing came"**,
  where nothing ends the time the thing would take:
  `ListTest`'s 2 s for a toast that must not show,
  `Local.NOTHING_MS`, 3 s, for a core that must not start, a service that must not run,
  an add-on that must not be bound, and a server that must stay up
  (`LocalModesTest`, `LocalServiceTest`, `LocalAddonTest`),
  `HeldTest`'s 65 s for the audit's row of refused requests,
  written once its minute is over;
  and `Prompt.none`'s 4 s for a prompt that must not come.
- **The prompt's 700 ms before its first touch**,
  since the sensor listens only once the prompt has come up,
  and **the enrollment's 1.5 s** between Settings' steps.

## What it does not cover

What the owner's phone check keeps:
a real fingerprint sensor, the phone maker's autofill and password manager,
and the look.
Nor does it cover what discovery finds (an emulator hears no `serve` on the host's LAN,
though a case starts and stops a search),
push, a server over plain HTTP outside the home network, or Android 8 to 10,
whose prompt takes no PIN.

What the tests of the server on the phone do not cover:
the start with the phone (a `BOOT_COMPLETED` is the system's to send),
what a phone maker does to a foreground service and to the Wi-Fi lock with the screen off,
another device's connection over a real network,
what another device hears of the server's mDNS announcement,
and the card's two dialogs
for the owner and a forgotten password on the phone (the UI tests hold them,
with a fake bridge),
a forgotten password with the second factor turned off (the Go tests of `app/core` hold it),
the card offering the add-on at the start of a page on a phone without it
(the emulator lists no `arm64-v8a`, which the app asks for before it offers one;
the card is checked as it stands once the add-on goes, `LocalAddonTest`),
an add-on or an app of another protocol version (`AddonClientTest` holds them),
the nightly and Play builds,
Android's seccomp filter on a phone (above), and arm64.

## The results

The AVD, the servers' stores,
their `massimo` and `tally` are in the run's work directory,
`massimo-app-emulator.XXXXXX` under `TMPDIR` (`/tmp` where it is not set),
the AVD in its `avd/`; the directory goes at the end of the run,
and `KEEP=1 make app-emulator-test` keeps it, the AVD with it,
about 1.2 GB after a run on the Google APIs image (before AP MobileApp's D122-A;
not measured on the present image),
and prints its path (AP CleanRuns, D4-A).
The directory holds the run's PID and the emulator's in `pid`.
A run that was killed, whose cleanup could not run, leaves its own;
a later run removes it once neither runs and it is older than a day,
as the UI suite does with its own (`tools/workdir/README.md`; AP EmulatorRuns,
D1-A, D3-B).

`results/`, emptied at each run and not kept by git:
`emulator.log` with the kernel's messages,
the device's `logcat.txt` from the boot on,
its main, system, crash and radio buffers (the suite's steps under `MassimoEmu`,
and for a failed test the window's hierarchy and the page's text;
the radio's lines, `RILJ` and the like, say how the modem and the SIM came up,
the more so where the run went on without a SIM, above, step 4),
its crash buffer `crash.txt` (each crash's stack whole),
`fingers.log`, `keyguard.log`, each server's and fake Cube's log,
`shots/` with the screen of each failed test,
Gradle's `report/` and `test-results/` (its JUnit results, `TEST-*.xml`),
and `enroll/`, the enrollment's report and results where it passed.

After each of the two Gradle runs,
`tally/` reads its JUnit results and says what ran,
one line for the run and one for each test with how it went:

```text
app-emulator: the suite: 14 tests, 0 skipped, 0 failed; 0 of the 14 the sources declare not run
app-emulator:   passed   KeepTest.aServerIsAddedAndItsCertificateConfirmedByThePassword
```

The tests it expects are those the sources declare,
each `@Test` of `app/src/androidTest/kotlin/`,
narrowed by the run's class (`APP_EMU_CLASS`,
or `EnrollTest` for the enrollment),
so that a new test is expected as soon as it is written.
Gradle passes a run whose tests were skipped (an `assume`),
that ran fewer than that or that gave no results;
strict, under CI (`CI=true`) or with `APP_EMU_STRICT=1`,
the run fails there too, and says which.
The enrollment's run is strict in every run (above, "The fingerprint");
where the suite's is not, it only says so.

A failed test has the first lines of its failure under it.
Where the instrumentation ended before every test had run,
by a crash or a kill,
Gradle passes the run all the same,
and its results hold a case of their own, `android-test.testRunFailed`,
the run's record, not a test:
the tally names it so, with the orchestrator's text under it,
and the test it lost is among those not run.
A run that failed or ran short is then followed by what the device's log
says of how the app's processes ended,
beyond the orchestrator's own end of each test (`finished inst`,
`clear data`) and the uninstall after the run:
a kill by the system with its reason, a process that never attached,
a crash (its stack in `crash.txt`), an ANR, the low-memory killer.
Gradle's own logcat of a test killed before it began holds none of it.

```text
app-emulator:   failed   android-test.testRunFailed (the instrumentation ended before the run did: a crash or a kill, the device's lines below)
app-emulator:            Test instrumentation process crashed. Check ch.metaworx.massimo.KeepTest#aServerIsAddedAndItsCertificateConfirmedByThePassword.txt for details
app-emulator:   not run  KeepTest.aServerIsAddedAndItsCertificateConfirmedByThePassword
app-emulator:   device: … ActivityTaskManager: Destroy timeout of remove-task, attempt to kill Task{… #15 type=standard A=10196:ch.metaworx.massimo}
app-emulator:   device: … ActivityManager: Killing 7793:ch.metaworx.massimo/u0a196 (adj -10000): remove task
```

Those two lines are a race of the system's,
which the tests keep away (`Rig.removeTasks`).
Between two tests the orchestrator clears the app's data (`pm clear`),
and Android 14 removes with it every task of the app still in recents
and kills the app's processes;
where the last test's activity is still closing,
it waits a second first (`KILL_TASK_PROCESSES_TIMEOUT_MS`),
and by then the next test's instrumentation may have started:
not yet attached, it is killed with the rest,
and that test does not run, through no fault of its own.
Three of the suite's first runs in CI, on 2026-11-24, lost a test so.
Each test therefore takes the app's tasks out of recents once it has closed its activity,
which leaves the clear no task to wait for.
Where a passing run's log still shows the app's "Destroy timeout of remove-task",
`run.sh` says so in a warning, with the lines, and the run passes.

A kill whose reason is "depends on provider … in dying proc …"
ended the app with another app's process whose content provider it held.
CI saw it on 2026-11-27 and 2026-11-28, in `ConnectPageTest` and `CodesTest`,
and on the 0.17 line on 2026-12-31, in `ConnectPageTest`:
"depends on provider com.google.android.gms/.fonts.provider.FontsProvider
in dying proc com.google.android.gms.persistent",
Google Play services' font provider.
Two parts of the app took fonts from it as it started:
androidx.emoji2, which appcompat brings, the emoji font,
and the WebView, Google Sans in three weights and the emoji font.
The manifest removes emoji2's initializer (AP MobileApp, D120-A),
and `ManifestTest`, a JVM test, checks the merged manifest;
no setting of the app's turns the WebView's off.
The suite's image has no Google Play services (AP MobileApp, D122-A),
so there is no such provider on the emulator,
and the WebView's fetch finds none to hold:
this kill cannot come from it there.
On a phone with Play services it remains, which the app cannot prevent.
Another provider in such a line is found in the merged manifest
(`app/build/outputs/logs/manifest-merger-*-report.txt` names each entry's library)
or in the providing process's log.

The suite logs no key, token or password:
the owner's key reaches the tests as a file on the emulator,
not as an argument,
and a step that fails names the script it ran, never its text.

## Pins

`pins.sh` pins the image,
Android 14 without Google Play services (the `default` tag, AOSP) on x86_64,
by its revision, and the emulator by its version,
each with its archive's address,
size and SHA-1 as Google's SDK repository lists them (`repository2-3.xml`,
`sys-img/android/sys-img2-3.xml`).
The repository lists the image as revision 4,
but the archive's own `source.properties` says 2,
which `sdk.sh` compares (`APP_EMU_IMAGE_PROPS_REVISION`).
A pin moves by a decision, its values together;
`TestPinsHoldTogether` (`scripts_test.go`) checks that they fit.
A move of the image also rechecks the three texts that `setup_ended` looks for,
in `run.sh`:
they are Android 14 SystemUI's dump wording (above, "What it does", step 4).

The image's WebView is the one it was built with, and it never updates,
as the image has no Play Store:
the AOSP build, `com.android.webview`.
It is most likely Chromium 113.0.5672.136,
as in the Google APIs image's revision 14:
the image's `build.prop` names build UE1A.230829.036.A1,
of the `android14-release` branch, which held that version.
The device log's `cr_WVCFactoryProvider: Loaded version=` line,
in `results/logcat.txt`, confirms it.
Page code that needs a newer Chrome fails here first,
where a phone's updated WebView passes it.

## In CI

The job "Android emulator" (`.github/workflows/ci.yml`;
`GUIDELINES/project/CI.md`, section 2) runs beside "Android app",
where What to test answers `app`,
in three legs ("Android emulator (1/3)" to "(3/3)", AP MobileApp, D197-B),
each on a runner of its own, with its own emulator:
KVM given to the runner's user by a udev rule,
the pinned emulator and image fetched into a directory of the run's (`APP_EMU_SDK`,
`sdk.sh fetch`), then `make app-emulator-test`'s two steps,
`make ui` and `run.sh`, in a step with a time limit of its own (32 minutes,
inside the job's 45), `run.sh` in the shell's place (`exec`),
so that the runner's signal at that limit reaches it and its cleanup keeps the results;
`results/` is the artifact `app-emulator-results-<leg>`
(`app-emulator-results-1` to `-3`),
on a failure or a cancellation, and on a pass too, kept seven days,
so that a passing run can be read; the run is strict there (`CI=true`).
The three legs keep the job's id, `emulator`:
All tests passed reads them as one result, passed where all three did,
and skipped where the job is, and the Tested record's `app=` counts it
with Android app's as before.

Every leg builds, boots, enrolls the finger with `EnrollTest` as one run does,
and runs its own test classes: `legs.sh <leg>` reads them from `legs.txt`
and prints them as the comma-separated `APP_EMU_CLASS` that `run.sh` takes,
so that `tally` counts, strictly, the tests of those classes alone.
The classes are balanced by the means of five passing runs of 2026-12-12:

| Leg | Classes | Estimate, tests and gaps |
|---|---|---|
| 1 | `BoundTest`, `HeldTest`, `ServerBackTest`, `RouteTest` | about 280 s of the first two |
| 2 | `TapTest`, `CodesTest`, `AddLinkTest` | about 256 s of the first two |
| 3 | `ListTest`, `SessionsTest`, `ForgetAllTest`, `KeepTest`, `ConnectPageTest`, `ServerCaTest`, `InvitationTest`, `LocalServiceTest`, `LocalAddonTest`, `LocalModesTest` | about 245 s of the first five, without `InvitationTest`, not yet measured |

The classes of the server on the phone (`Local…Test`) are in the third,
placed by the times of a run of the whole suite on 2026-12-24 (`legs.txt`).
Each leg's job adds about 215 s of builds, boot and enrollment,
so a leg should take about 8 to 9 minutes where the one job took about 16
(967 s, the median of five passing runs of 2026-12-12; the 11 to 14 minutes
above are the runs of 2026-12-05 and 2026-12-06, before the suite grew).
These are estimates, not measured times:
the legs' real times replace them once CI has run them.
The job's limits (32 and 45 minutes) are those of the one job,
until two weeks of the legs' times show how far they may be tightened.
Each leg's log and the step's summary say how long each part of its run took
(step 3 of "What it does"), which those two weeks can be read from.

A test class added to the suite goes into one line of `legs.txt`,
the leg with the shortest recent job time, in the same change:
`TestLegsHoldEveryClass` (`legs_test.go`) fails until it is placed,
and also where a class is in two legs or a listed class does not exist,
and `TestLegsAreTheJobsMatrix` where the job's matrix and its name
are not the file's legs.
`EnrollTest` is in no leg, as every leg runs it first.
To run one leg's classes by hand:
`APP_EMU_CLASS="$(tools/app-emulator/legs.sh 2)" tools/app-emulator/run.sh`.

## Files

| File | What |
|---|---|
| `run.sh` | the run, as above; its work directory from `../workdir/workdir.sh`, which it sources, the UI suite's helper too (`tools/workdir/README.md`) |
| `servers.sh` | the two servers, sourced by `run.sh` |
| `slots.sh` | the checkout's lock, the slot and its ports, and the holder of both locks, sourced by `run.sh` |
| `judge.sh` | a Gradle run's tally, strict or not, and the enrollment, which stops the run where it did not run and pass, sourced by `run.sh` |
| `fingers.sh` | the helper that answers each touch a test asks for |
| `sdk.sh` | `check` and `fetch` of the pinned emulator and image |
| `pins.sh` | the pins |
| `legs.txt`, `legs.sh` | the legs of CI's job: the test classes of each, the one place the job and the guard read, and the script that prints a leg's as `APP_EMU_CLASS` |
| `tally/` | the command that says what a Gradle run ran, against the tests the sources declare, with its Go tests |
| `scripts_test.go`, `legs_test.go`, `doc.go` | the Go tests of the helper, of the slots, of the enrollment's judging, of `sdk.sh` and of the pins, and the guard that holds every test class in one leg (`legs_test.go`), a part of `go test ./...` |
