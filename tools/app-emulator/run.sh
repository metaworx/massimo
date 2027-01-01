#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# The Android app's flows on an emulator (make app-emulator-test;
# tools/app-emulator/README.md): the app's instrumented tests
# (app/android/app/src/androidTest/) on an emulator of the pinned system
# image (pins.sh), with the add-on "Massimo Server" (app/android/server)
# installed beside the app, against two servers on the host built from this tree
# (servers.sh), which the emulator reaches at 127.0.0.1 through adb
# reverse, as the phone rig reaches one; the fingerprint simulated, each
# touch a test asks for in the log answered by the helper (fingers.sh).
#
# In order: the SDK's adb, emulator and image (sdk.sh check) and KVM,
# which the emulator needs, each said where it is missing before anything
# starts; the checkout's lock and the run's slot, which gives it its
# ports (below); the AVD massimo-test, made at each run in the run's
# work directory, its settings written from the pins; the emulator,
# without a window, audio or snapshots, its data wiped, so that every
# run starts as a new phone, the device's log kept from the moment adb
# sees it; while it boots, the servers, the app's two APKs and the add-on's
# built, and the add-on signed once more with a key made for this run, which
# is not the app's (LocalAddonTest); once
# it has booted, SELinux enforcing (it was started permissive, README.md,
# "The core and Android's seccomp filter"), its error dialogs, animations
# and autofill off and the screen kept on; once its first setup has ended,
# as the system and SystemUI see it, the captive-portal check off and Wi-Fi
# off and on, then the PIN set, which a fingerprint needs, the lock screen
# away before and after it;
# adb reverse for both servers' ports, the owner's key written to a file
# on the emulator, the add-on's two APKs pushed there and the one signed
# as the app is installed, the helper started; a guard that keeps the lock
# screen away while Gradle runs (keyguard.log); the finger enrolled by
# EnrollTest alone, the run stopped where that did not run and pass
# (judge.sh);
# then Gradle's :app:connectedFossDebugAndroidTest on that one emulator
# (ANDROID_SERIAL), the servers, the user, the PIN, the key's file and the
# add-on's two APKs as the instrumentation's arguments; after each of the two Gradle runs, what
# it ran, counted from its JUnit results against the tests the sources
# declare (tally/), and where it failed or ran short, what the device's
# log says of how the app's processes ended (deaths); where the suite
# passed, a warning for the system's remove-task timer in that log, which
# kills a test as it starts (Rig.removeTasks in the app's androidTest);
# then everything stopped, and what the run leaves kept in results/ next
# to this script (the emulator's log with the kernel's, the device's with
# its radio's, its crash buffer, the helper's, the servers', the screen of a failed
# test, Gradle's report and results).
#
# Gradle passes a run whose tests were skipped, or that ran fewer than
# declared, or that gave no results: strict (APP_EMU_STRICT=1, or CI=true
# as GitHub sets it), the run fails there too. The enrollment is judged
# strictly in every run (AP SteadyTests, D40-A).
#
# A run stopped by a signal (INT, TERM), as a CI runner stops a step at
# its time limit, keeps them too: Gradle is waited for in the background,
# so that the trap runs at once and not once Gradle ends, and the cleanup
# takes the screens and the report home before it stops the emulator.
#
# Every adb command names the emulator by its serial, emulator-<port>:
# no command goes to another device, and a phone adb knows is left alone.
#
# The run holds a slot, the first of eight, 0 to 7, whose lock it can
# take, whose emulator adb does not list and none of whose ports listens
# (slots.sh; AP EmulatorRuns, D2-A): slot k gives the console port
# 5584 - 2k, counting down because adb finds an emulator by itself, after
# its server restarts, on 5554 to 5584 alone; the servers' 9443 + 2k and
# 9444 + 2k, their fake Cubes' 62941 + 2k and 62942 + 2k and the fake
# Cubes' discovery ports 23941 + 2k and 23942 + 2k, so that runs of two
# checkouts at once need no setting. A run also locks this directory, so
# that a second run of the same checkout, whose results/ and
# app/android's build would be this one's, stops at once. The locks are
# taken after adb devices has started adb's server and handed to one
# holder outside the run's children, which ignores INT, TERM, HUP and
# QUIT and keeps them until the run has ended and been reaped, however
# it ends, a signal to its whole process group and its cleanup included,
# and lets them go within about a second: nothing else the run starts
# holds them. Two runs at once share the host: on a 16-core host they
# booted in about 165 s each at a load average near 2 and 335 s near 20,
# against 80 to 111 s for one alone. On a host that busy SystemUI can
# see the first setup's end a minute or two after the system does, and
# can stop answering: the PIN waits for SystemUI, since a PIN set before
# brings the lock screen back under the enrollment, and the error dialogs
# are off, so that the system starts a SystemUI that stops answering
# again rather than leave it behind its "isn't responding" dialog
# (AP EmulatorRuns, D5-A; README.md, "The ports"). The lock screen then
# stays away while that SystemUI runs: one started again after the PIN,
# after its ANR or a restart of the system, shows it at its start and at
# its first SIM events, and an enrollment or a prompt going on ends with
# it, which the guard's PIN does not bring back; in the runs SystemUI's
# ANRs came within 75 s of its start alone, mostly before the setup's end.
#
# Where the boot's time goes (AP SteadyTests, D25-A; README.md, "The
# first boot's time"): in CI the emulator has booted and its first setup
# has ended, the SIM with it, before the builds do, and the one setup
# that never ended there waited for a SIM that the emulator's modem never
# gave; at the deadline, a SIM the system itself does not have is no
# longer waited for, since SystemUI then has no SIM events to bring the
# lock screen back with; the device's log holds the radio's. On a loaded host
# the emulator waits for the host's CPUs, and the system kills a SystemUI
# that misses its own fixed limits, for its keyguard's start (an ANR) or
# its content providers' (10 s), and starts it again; so the deadline,
# where APP_EMU_BOOT_TIMEOUT gives none, grows with the host's load, and
# a run that misses it says how often SystemUI was started and the load.
#
# The seconds of the run's parts (AP SteadyTests, D151-F; Q4 of the
# analysis of the emulator job's runtime): took logs how long each part took,
# "app-emulator: <part> took <n> s", and where GITHUB_STEP_SUMMARY is set
# writes the same as one row of a table in the job's summary: the Go build,
# the servers' start, Gradle's build, the build phase, the wait for the boot
# past the builds' end and the enrollment. The builds run one after the
# other; the seconds are run.sh's own clock.
#
# The AVD, the servers' stores and the binaries are in the run's work
# directory, massimo-app-emulator.XXXXXX under TMPDIR (default /tmp),
# made, swept and kept by tools/workdir/workdir.sh, which the UI suite
# shares (AP EmulatorRuns, D3-B): the AVD is the run's own, which no other
# checkout's run starts or rewrites, made at each run, since -wipe-data
# remakes its images anyway, and it goes with the directory at the run's
# end (D1-A). The directory holds the run's PID and the emulator's; a
# run that was killed, whose cleanup could not run, leaves its own, which
# a later run removes once neither runs and it is older than a day.
#
# Environment: ANDROID_HOME (the SDK; adb from its platform-tools);
# APP_EMU_SDK (the SDK holding the emulator and the image, default
# ANDROID_HOME); APP_EMU_PORT (the emulator's console port, even, 5554
# to 5584, the ports adb finds by itself after its server restarts, any
# other refused before anything starts; default the slot's, 5584 - 2k;
# AP EmulatorRuns, D6-B); APP_EMU_BOOT_TIMEOUT (seconds
# the boot and the first setup's end may take once the builds are done,
# 420 in CI; where it is not given, 420 times the host's load per core
# where that is above 1, the highest one-minute load average since the
# builds' end);
# APP_EMU_CORES (the emulator's CPUs, hw.cpu.ncore, default 2: 4 paid
# neither on a quiet host nor on a loaded one, README.md, "The first
# boot's time"); APP_EMU_STRICT (1: a test of the suite skipped or not
# run fails the run, as under CI=true; 0 or empty: it is said only; the
# enrollment's fails every run); APP_EMU_CLASS (a test class, or
# a class#method, as the instrumentation's -e class takes it);
# APP_EMU_API_PORT_A and _B (the servers' ports, default the slot's,
# 9443 + 2k and 9444 + 2k), APP_EMU_CUBE_PORT_A and _B (their fake
# Cubes', 62941 + 2k and 62942 + 2k) and APP_EMU_DISCOVERY_PORT_A and _B
# (23941 + 2k and 23942 + 2k), each given replacing that port alone;
# APP_EMU_LOCK_DIR (the slots' lock files, default /tmp, not TMPDIR, so
# that runs with other TMPDIRs see them); KEEP (1 keeps the work
# directory, the AVD in it, about 1.2 GB after a run on the Google APIs
# image, with a file kept in
# it from the start, which a later run leaves alone, and prints its path;
# AP CleanRuns, D4-A, and the file kept, AP EmulatorRuns, D3-B).
# JAVA_HOME as Gradle wants it (app/README.md).
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
# shellcheck source=pins.sh
. "$here/pins.sh"
# shellcheck source=servers.sh
. "$here/servers.sh"
# shellcheck source=slots.sh
. "$here/slots.sh"
# shellcheck source=judge.sh
. "$here/judge.sh"
# shellcheck source=../workdir/workdir.sh
. "$here/../workdir/workdir.sh"

die() {
	echo "app-emulator: $*" >&2
	exit 1
}

if [ $# -ne 0 ]; then
	echo "usage: run.sh (its settings are environment variables: tools/app-emulator/README.md)" >&2
	exit 2
fi

out="$here/results"
# The ports, serial among them, come from the slot (slot_take, below).
# the seconds the boot and the first setup may take after the builds'
# end: the ones given, or 420 grown with the host's load (budget)
boot_given=${APP_EMU_BOOT_TIMEOUT:+1}
boot_s=${APP_EMU_BOOT_TIMEOUT:-420}
cores=$(nproc 2>/dev/null || echo 1)
# the emulator's CPUs (hw.cpu.ncore; AP SteadyTests, D36-A)
emu_cores=${APP_EMU_CORES:-2}
peak=0
avd=massimo-test
user=tester
# not the user's name in it, which a new password may not hold
password=quiet-harbour-0000
pin=1111
# on the emulator: the screens of failed tests (Rig.SHOTS in the app's
# androidTest), and the owner's key (Rig.auditKey)
shots=/data/local/tmp/massimo-emu
key_file=/data/local/tmp/massimo-emu-key
# and the add-on's APK as built, and signed with a key that is not the
# app's (Rig.serverApk, Rig.serverOtherApk)
server_apk=/data/local/tmp/massimo-server.apk
other_apk=/data/local/tmp/massimo-server-other.apk
build="$root/app/android/app/build"
addon_apk="$root/app/android/server/build/outputs/apk/foss/debug/server-foss-debug.apk"
# in the device's log: the app's package, and the system's timer that
# kills every process of the app a second after the orchestrator's clear
# removed a task of it whose activity was still closing
# (tools/app-emulator/README.md, "The results")
app_re='ch\.metaworx\.massimo'
timer_re='Destroy timeout of remove-task, attempt to kill Task\{[^}]* A=[0-9]+:ch\.metaworx\.massimo\}'

# a console port given is one adb finds by itself (slots.sh), said before
# anything starts
slot_port_given || exit 1
if ! [[ $boot_s =~ ^[0-9]+$ ]]; then
	die "APP_EMU_BOOT_TIMEOUT is a number of seconds, not '$boot_s'"
fi
if ! [[ $emu_cores =~ ^[1-9][0-9]*$ ]]; then
	die "APP_EMU_CORES is a number of CPUs, not '$emu_cores'"
fi
case "${APP_EMU_STRICT:-}" in
1) strict=1 ;;
0) strict=0 ;;
"") strict=0; [ "${CI:-}" != true ] || strict=1 ;;
*) die "APP_EMU_STRICT is 1 or 0, not '$APP_EMU_STRICT'" ;;
esac

# --- what the run needs, said before anything starts ---------------------

[ -n "${ANDROID_HOME:-}" ] || die "ANDROID_HOME names no Android SDK (app/README.md, \"The toolchain in WSL\")"
adb="$ANDROID_HOME/platform-tools/adb"
[ -x "$adb" ] || die "the SDK has no adb ($adb): sdkmanager platform-tools"
"$here/sdk.sh" check
# apksigner of the newest build-tools, which signs the add-on with a key
# that is not the app's (other_signed)
apksigner=$(printf '%s\n' "$ANDROID_HOME"/build-tools/*/apksigner | sort -V | tail -n 1)
[ -x "$apksigner" ] || die "the SDK has no apksigner ($ANDROID_HOME/build-tools): sdkmanager 'build-tools;36.0.0'"
[ -z "${JAVA_HOME:-}" ] || PATH="$JAVA_HOME/bin:$PATH"
sdk=${APP_EMU_SDK:-$ANDROID_HOME}
emulator="$sdk/emulator/emulator"
if [ ! -e /dev/kvm ]; then
	die "no KVM here: /dev/kvm is missing, and the emulator runs an x86_64 image with hardware acceleration alone (tools/app-emulator/README.md, \"What it needs\"); nothing was started"
fi
if [ ! -r /dev/kvm ] || [ ! -w /dev/kvm ]; then
	die "KVM is not accessible: /dev/kvm is $(stat -c '%U:%G, mode %a' /dev/kvm), which this user may not open; it needs the group $(stat -c %G /dev/kvm), or a rule of its own for the device (tools/app-emulator/README.md, \"What it needs\"); nothing was started"
fi
if ! accel=$("$emulator" -accel-check 2>&1); then
	die "the emulator can use no acceleration: $(tr '\n' ' ' <<<"$accel")"
fi
for c in go curl openssl java keytool; do
	command -v "$c" >/dev/null || die "$c is not on the PATH"
done
command -v flock >/dev/null || die "flock is not on the PATH (util-linux), which takes the run's locks"
command -v ss >/dev/null || die "ss is not on the PATH (iproute2), which finds the ports in use"
tail --pid=1 -n 0 /dev/null >/dev/null 2>&1 || die "tail takes no --pid, which GNU coreutils' does: it holds the run's locks"
# adb's server started here, before any lock, which it would otherwise
# hold as long as it runs
devices=$("$adb" devices </dev/null 2>/dev/null) || devices=""
# the checkout's lock first: a second run of it would take this one's
# results/ and app/android's build
slot_checkout "$here" || exit 1
if [ -n "${APP_EMU_PORT:-}" ] && grep -q "^emulator-${APP_EMU_PORT}[[:space:]]" <<<"$devices"; then
	die "emulator-$APP_EMU_PORT runs already, another run's emulator or one on its port: APP_EMU_PORT takes another, or left out, the slot's"
fi
slot_take || die "the run took none of the eight slots (above); nothing was started"
# both locks to the holder: nothing the run starts from here on holds
# them, the emulator, an adb server started again or a loop that a
# kill -9 of the run leaves running among it
slot_hold
echo "app-emulator: slot $slot: console port $port; server a on $api_a, its fake Cube on $cube_a and $disc_a; server b on $api_b, $cube_b and $disc_b"

# --- the run ------------------------------------------------------------------

rm -rf "$out"
mkdir -p "$out"
# an earlier run's report is not this one's
rm -rf "$build/reports/androidTests/connected" "$build/outputs/androidTest-results/connected"
# the earlier runs' that are gone swept first, the run's PID in it and,
# under KEEP=1, kept from the start (workdir.sh)
work=$(workdir_make massimo-app-emulator)
# the run's own AVD, which the emulator alone is told of
avd_home="$work/avd"
key=$(od -An -N16 -tx1 /dev/urandom | tr -d ' \n')
pids=()
emu_pid=""
step_pid=""

# reports dir moves the report and the results of Gradle's last connected
# run into dir.
reports() {
	mkdir -p "$1"
	[ ! -d "$build/reports/androidTests/connected" ] || mv "$build/reports/androidTests/connected" "$1/report"
	[ ! -d "$build/outputs/androidTest-results/connected" ] || mv "$build/outputs/androidTest-results/connected" "$1/test-results"
}

# The traps below run cleanup, which shellcheck takes for unreachable.
# shellcheck disable=SC2317
cleanup() {
	set +e
	# a second signal, which a runner sends seconds after its first, does
	# not cut it short; each step is bounded instead
	trap '' INT TERM
	[ -z "$step_pid" ] || kill "$step_pid" 2>/dev/null
	for p in "${pids[@]}"; do kill "$p" 2>/dev/null; done
	if [ -n "$emu_pid" ] && kill -0 "$emu_pid" 2>/dev/null; then
		timeout 10 "$adb" -s "$serial" pull "$shots" "$out/shots" </dev/null >/dev/null 2>&1
		# the crash buffer, each crash's stack whole, a Java or a native one
		timeout 10 "$adb" -s "$serial" logcat -d -b crash </dev/null >"$out/crash.txt" 2>/dev/null
	fi
	reports "$out"
	if [ -n "$emu_pid" ] && kill -0 "$emu_pid" 2>/dev/null; then
		timeout 10 "$adb" -s "$serial" emu kill </dev/null >/dev/null 2>&1
		for _ in $(seq 30); do
			kill -0 "$emu_pid" 2>/dev/null || break
			sleep 1
		done
	fi
	# the run's own children, whose numbers no other process takes before
	# they are waited for
	for p in "$emu_pid" "$step_pid" "${pids[@]}"; do [ -z "$p" ] || kill -9 "$p" 2>/dev/null; done
	wait 2>/dev/null
	workdir_done "$work" app-emulator
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

# adbs runs adb on the run's emulator alone.
adbs() {
	"$adb" -s "$serial" "$@" </dev/null
}

# booted prints the emulator's sys.boot_completed, "" while adb cannot
# ask it; an adb that hangs is given 10 s.
booted() {
	timeout 10 "$adb" -s "$serial" shell getprop sys.boot_completed </dev/null 2>/dev/null | tr -d '\r' || true
}

# budget sets boot_s, where APP_EMU_BOOT_TIMEOUT gives none, to 420 s
# times the host's load per core where that is above 1, from the highest
# one-minute load average seen since the builds' end (peak, in
# hundredths): the emulator's CPUs get the share of the host's that the
# load leaves them, and at a load of 37 on 16 cores they spent three
# quarters of their time waiting for it (README.md, "The first boot's
# time"). The deadline only grows. The Go tests' scale takes the same
# rule where MASSIMO_TEST_SCALE gives none (internal/testkit, loadScale).
budget() {
	local l
	[ -z "$boot_given" ] || return 0
	l=$(cut -d ' ' -f 1 /proc/loadavg 2>/dev/null | tr -d .)
	l=$((10#${l:-0}))
	[ "$l" -le "$peak" ] || peak=$l
	boot_s=$((420 * peak / (cores * 100)))
	[ "$boot_s" -ge 420 ] || boot_s=420
}

# budget_said prints where boot_s comes from.
budget_said() {
	if [ -n "$boot_given" ]; then
		echo "APP_EMU_BOOT_TIMEOUT"
	else
		printf '420 s, or more on a loaded host: the load at most %d.%02d on %d cores' $((peak / 100)) $((peak % 100)) "$cores"
	fi
}

# sim_had says whether the emulator's system has its SIM, ready or loaded
# (gsm.sim.state), as the radio gives it; an adb that hangs is given 10 s.
sim_had() {
	case "$(timeout 10 "$adb" -s "$serial" shell getprop gsm.sim.state </dev/null 2>/dev/null | tr -d '\r')" in
	*READY* | *LOADED*) return 0 ;;
	esac
	return 1
}

# systemui_said prints how often the device's log has SystemUI started
# and why the system killed it, for a setup that did not end.
systemui_said() {
	local starts kills
	starts=$(grep -c -E 'ActivityManager: Start proc [0-9]+:com\.android\.systemui/' "$out/logcat.txt" 2>/dev/null || true)
	kills=$(grep -o -E 'ActivityManager: Killing [0-9]+:com\.android\.systemui/[^:]*: .*' "$out/logcat.txt" 2>/dev/null | sed 's/.*): //' | sort | uniq -c | sed 's/^ *\([0-9]*\) \(.*\)/\2 (\1)/' | paste -s -d ';' - | sed 's/;/; /g' || true)
	echo "SystemUI started ${starts:-0} times${kills:+, killed for: $kills}"
}

# setup_ended says whether the emulator's first setup has ended, as the
# system and SystemUI see it, and sets setup_wait to the step it waits
# for and setup_said to what adb last said of it: user_setup_complete
# (secure) and device_provisioned (global) are 1, which the setup's app
# sets as it ends; SystemUI's DeviceProvisionedController has the device
# provisioned and the user's setup complete; and its
# KeyguardUpdateMonitor has the SIM ready (state 5), which comes with the
# radio's start. A busy SystemUI can see the last two a minute or two
# after the settings, and a PIN set before then brings the lock screen
# back as it does (AP EmulatorRuns, D5-A). The three texts are Android
# 14 SystemUI's dump wording (README.md, "Pins"). Each adb that hangs is
# given 15 s. A dump that SystemUI's main thread did not write within the
# system's 5 s says so ("Failure while dumping the service: ...").
setup_ended() {
	local s
	setup_wait="user_setup_complete and device_provisioned"
	s=$(timeout 15 "$adb" -s "$serial" shell 'settings get secure user_setup_complete; settings get global device_provisioned' </dev/null 2>/dev/null | tr -d '\r' | tr '\n' ' ' || true)
	setup_said=${s% }
	[ "$s" = "1 1 " ] || return 1
	setup_wait="SystemUI's view of the setup"
	s=$(timeout 15 "$adb" -s "$serial" shell dumpsys activity service com.android.systemui/.SystemUIService DeviceProvisionedControllerImpl </dev/null 2>/dev/null | tr -d '\r' || true)
	setup_said=$(grep -E 'Device provisioned|User setup complete' <<<"$s" | sed 's/^ *//' | paste -s -d ';' - | sed 's/;/; /g' || true)
	[ -n "$setup_said" ] || setup_said=$(grep -o -m 1 'Failure while dumping the service: .*' <<<"$s" || true)
	grep -q -F 'Device provisioned: true' <<<"$s" && grep -q -F 'User setup complete: {0=true}' <<<"$s" || return 1
	setup_wait="SystemUI's view of the SIM"
	s=$(timeout 15 "$adb" -s "$serial" shell dumpsys activity service com.android.systemui/.SystemUIService KeyguardUpdateMonitor </dev/null 2>/dev/null | tr -d '\r' || true)
	setup_said=$(grep -o -E 'SimData\{[^}]*\}' <<<"$s" | paste -s -d ';' - | sed 's/;/; /g' || true)
	[ -n "$setup_said" ] || setup_said=$(grep -o -m 1 'Failure while dumping the service: .*' <<<"$s" || true)
	grep -q -F 'SimData{state=5,' <<<"$s"
}

# wifi_says pattern seconds waits until a line of the emulator's cmd wifi
# status matches the pattern, and fails where none did in time; an adb
# that hangs is given 10 s.
wifi_says() {
	local until=$((SECONDS + $2)) s
	while :; do
		s=$(timeout 10 "$adb" -s "$serial" shell cmd wifi status </dev/null 2>/dev/null | tr -d '\r' || true)
		! grep -q -e "$1" <<<"$s" || return 0
		[ "$SECONDS" -lt "$until" ] || return 1
		sleep 1
	done
}

# keyguard prints whether the emulator's lock screen shows, true or
# false, "" while adb cannot say: true where the window manager's policy
# (isKeyguardShowing) or the activities' (KeyguardController,
# mKeyguardShowing) says it shows; an adb that hangs is given 10 s. The
# policy is read alone: dumpsys window's whole dump starts with the last
# ANR's, a copy of the state then, which a busy boot has.
keyguard() {
	local s
	s=$( { timeout 10 "$adb" -s "$serial" shell dumpsys window policy </dev/null 2>/dev/null; timeout 10 "$adb" -s "$serial" shell dumpsys activity activities </dev/null 2>/dev/null; } | tr -d '\r' | grep -o -E '(isKeyguardShowing|mKeyguardShowing)=[a-z]+' || true)
	case "$s" in
	*=true*) echo true ;;
	*=false*) echo false ;;
	esac
}

# wakefulness prints the emulator's power state (Awake, Asleep, Dozing,
# Dreaming), "" while adb cannot say.
wakefulness() {
	timeout 10 "$adb" -s "$serial" shell dumpsys power </dev/null 2>/dev/null | tr -d '\r' | sed -n 's/.*mWakefulness=\([A-Za-z]*\).*/\1/p' | head -n 1 || true
}

# sysui prints SystemUI's pid on the emulator, "" while adb cannot say;
# an adb that hangs is given 10 s.
sysui() {
	timeout 10 "$adb" -s "$serial" shell pidof com.android.systemui </dev/null 2>/dev/null | tr -d '\r' || true
}

# other_signed signs a copy of the add-on's APK $1 into $2 with a key made
# here and gone with the work directory, which is not the app's: the app
# must never bind an add-on so signed (LocalAddonTest). The key's password
# is in the environment alone, on no command line.
other_signed() (
	umask 077
	OTHER_PASS=$(od -An -N16 -tx1 /dev/urandom | tr -d ' \n')
	export OTHER_PASS
	keytool -genkeypair -keystore "$work/other.p12" -storetype PKCS12 -storepass:env OTHER_PASS \
		-keyalg RSA -keysize 2048 -validity 2 -alias other -dname "CN=Not Massimo" >"$out/other-key.log" 2>&1
	"$apksigner" sign --ks "$work/other.p12" --ks-type PKCS12 --ks-pass env:OTHER_PASS --ks-key-alias other --out "$2" "$1" >>"$out/other-key.log" 2>&1
)

# guard keeps the lock screen away while the Gradle runs run, looking
# every 5 s, and says each change of what it sees (the power state,
# whether the lock screen shows, SystemUI's pid, which a SystemUI started
# again changes) with the time, for keyguard.log. With the PIN set once
# the first setup has ended, as SystemUI sees it, the lock screen stays
# away while that SystemUI runs. One started again after the PIN, after
# its ANR or a restart of the system, shows the lock screen at its start
# and again at its first SIM events; the guard types the PIN, which
# clears the screen, but an enrollment or a prompt going on has ended
# with the old SystemUI (Settings stopped, Fingers.enroll waiting out its
# 240 s).
guard() {
	local seen="" now k
	trap 'exit 0' TERM
	while :; do
		k=$(keyguard)
		now="$(wakefulness) $k SystemUI $(sysui)"
		if [ "$now" != "$seen" ]; then
			echo "$(date +%T) $now"
			seen=$now
		fi
		case "$k" in
		true) unlocked pin || echo "$(date +%T) the lock screen stays" ;;
		esac
		sleep 5
	done
}

# unlocked takes the lock screen away where it shows, and fails where it
# still shows after 120 s: woken and dismissed every few seconds, and with
# pin as its argument the PIN typed after a dismiss, three times at most.
# On a busy host SystemUI can take the dismiss late, so it is sent again;
# a SystemUI that has stopped answering is killed and started again by
# the system (hide_error_dialogs, after the boot), and its new lock
# screen takes the PIN. Settings' enrollment run under a lock screen
# finds nothing of Settings with UiAutomator, and the run waits out its
# four minutes.
unlocked() {
	local until=$((SECONDS + 120)) typed=0 said=""
	while [ "$(keyguard)" = true ]; do
		[ "$SECONDS" -lt "$until" ] || return 1
		[ -n "$said" ] || echo "app-emulator: the lock screen shows${1:+ (the PIN set)}; taking it away"
		said=1
		adbs shell input keyevent KEYCODE_WAKEUP >/dev/null 2>&1 || true
		adbs shell wm dismiss-keyguard >/dev/null 2>&1 || true
		# the PIN's field takes some seconds to show on a busy emulator
		sleep 5
		if [ "${1:-}" = pin ] && [ "$typed" -lt 3 ] && [ "$(keyguard)" = true ]; then
			typed=$((typed + 1))
			adbs shell input text "$pin" >/dev/null 2>&1 || true
			adbs shell input keyevent KEYCODE_ENTER >/dev/null 2>&1 || true
			sleep 3
		fi
	done
}

# step runs a long step of the run, Gradle's, in the background and waits
# for it: a shell runs its trap only once its foreground command has
# ended, while wait gives way to a signal at once. The command is the
# step's process itself (env -C, which execs it), so that cleanup stops it.
step() {
	"$@" &
	step_pid=$!
	local rc=0
	wait "$step_pid" || rc=$?
	step_pid=""
	return "$rc"
}

# took what seconds [note] says how long a part of the run took, in the
# log and, where GITHUB_STEP_SUMMARY is set, as a row of the table of
# seconds in the job's summary, whose heading the first row that is written
# opens (AP SteadyTests, D151-F). A summary that cannot be written fails
# nothing.
took_rows=0
took() {
	local what=${1//|/\\|} note=${3:-}
	note=${note//|/\\|}
	echo "app-emulator: $1 took $2 s${3:+ ($3)}"
	[ -n "${GITHUB_STEP_SUMMARY:-}" ] || return 0
	{
		if [ "$took_rows" -eq 0 ]; then
			printf '%s\n\n%s\n\n' "### Android emulator run: seconds" "The seconds of the run's parts, one row each, as run.sh's own clock measured them (AP SteadyTests, D151-F)."
			printf '| What | Seconds | Note |\n|------|--------:|------|\n'
		fi
		printf '| %s | %s | %s |\n' "$what" "$2" "$note"
	} 2>/dev/null >>"$GITHUB_STEP_SUMMARY" || return 0
	took_rows=$((took_rows + 1))
}

# devlog prints the device's log from the moment adb sees the emulator,
# its boot included, the radio's buffer with logcat's own three (main,
# system, crash), so that how the modem and the SIM came up is there in
# every run; a logcat that ends while adb still sees the emulator
# is started again, the lines it had given repeated. Stopped, it stops its
# adb too.
devlog() {
	local c=""
	trap '[ -z "$c" ] || kill "$c" 2>/dev/null; exit 0' TERM
	"$adb" -s "$serial" wait-for-device </dev/null &
	c=$!
	wait "$c" || return 0
	while :; do
		"$adb" -s "$serial" logcat -b main,system,crash,radio -v threadtime </dev/null &
		c=$!
		wait "$c" || true
		[ "$(timeout 10 "$adb" -s "$serial" get-state </dev/null 2>/dev/null)" = device ] || return 0
		echo "app-emulator: the device's log ended while the emulator runs; it is read again from its start"
		sleep 1
	done
}

echo "app-emulator: the AVD $avd in $avd_home"
mkdir -p "$avd_home/$avd.avd"
cat >"$avd_home/$avd.ini" <<EOF
avd.ini.encoding=UTF-8
path=$avd_home/$avd.avd
target=android-$APP_EMU_API
EOF
cat >"$avd_home/$avd.avd/config.ini" <<EOF
avd.ini.encoding=UTF-8
AvdId=$avd
avd.ini.displayname=Massimo test
PlayStore.enabled=no
abi.type=$APP_EMU_ABI
hw.cpu.arch=$APP_EMU_ABI
hw.cpu.ncore=$emu_cores
hw.ramSize=2G
vm.heapSize=228M
disk.dataPartition.size=4G
hw.lcd.width=1080
hw.lcd.height=2400
hw.lcd.density=420
hw.initialOrientation=portrait
hw.keyboard=yes
hw.mainKeys=no
hw.gpu.enabled=yes
hw.gpu.mode=swiftshader_indirect
hw.audioInput=no
hw.audioOutput=no
hw.camera.back=none
hw.camera.front=none
hw.gps=no
hw.sdCard=no
showDeviceFrame=no
fastboot.forceColdBoot=yes
image.sysdir.1=system-images/android-$APP_EMU_API/$APP_EMU_TAG/$APP_EMU_ABI/
tag.id=$APP_EMU_TAG
tag.display=$APP_EMU_TAG_DISPLAY
target=android-$APP_EMU_API
EOF

echo "app-emulator: the emulator $serial, its CPUs $emu_cores"
ANDROID_HOME="$sdk" ANDROID_SDK_ROOT="$sdk" ANDROID_AVD_HOME="$avd_home" "$emulator" -avd "$avd" -port "$port" \
	-no-window -no-audio -no-snapshot -no-boot-anim -no-metrics -wipe-data -accel on -gpu swiftshader_indirect \
	-camera-back none -camera-front none -skip-adb-auth -selinux permissive -show-kernel </dev/null >"$out/emulator.log" 2>&1 &
emu_pid=$!
# an emulator that outlives a killed run keeps its AVD from the sweep
workdir_pid "$work" "$emu_pid"
started=$SECONDS
devlog >"$out/logcat.txt" 2>&1 &
pids+=("$!")

echo "app-emulator: the servers and the app, while it boots"
go_from=$SECONDS
servers_build
go -C "$root" build -o "$work/tally" ./tools/app-emulator/tally
took "the Go build" $((SECONDS - go_from)) "the web UI's bundle, massimo and tally"
start_from=$SECONDS
# server b took a new key before it serves, for the app that pinned its
# old CA (ServerCaTest)
servers_new_key b || exit 1
servers_start a
servers_start b
fp_a=$(servers_ready a) || exit 1
fp_b=$(servers_ready b) || exit 1
old_ca_b=$(<"$work/b/old-ca")
took "the servers' start" $((SECONDS - start_from)) "both servers and their fake Cubes, started and ready"
gradle_from=$SECONDS
step env -C "$root/app/android" ./gradlew --no-daemon --console=plain -q :app:assembleFossDebug :app:assembleFossDebugAndroidTest :server:assembleFossDebug
took "the Gradle build" $((SECONDS - gradle_from)) "assembleFossDebug and assembleFossDebugAndroidTest of the app, assembleFossDebug of the add-on"
other_signed "$addon_apk" "$work/server-other.apk" || die "the add-on could not be signed with another key; see $out/other-key.log"

# the boot's time counted from here, so that a slow first build, which
# fetches Gradle's libraries, takes none of it
built=$SECONDS
budget
echo "app-emulator: built $((built - started)) s after the emulator's start; its boot and its first setup may take $boot_s s more ($(budget_said))"
took "the build phase" $((built - started)) "from the emulator's start to the end of the builds"
until [ "$(booted)" = 1 ]; do
	kill -0 "$emu_pid" 2>/dev/null || die "the emulator stopped as it booted; its log: $out/emulator.log, the device's: $out/logcat.txt"
	budget
	[ $((SECONDS - built)) -lt "$boot_s" ] || die "the emulator did not boot within $boot_s s of the builds' end ($(budget_said)), $((SECONDS - started)) s after its start; its log: $out/emulator.log, the device's: $out/logcat.txt"
	sleep 3
done
until [ -n "$(timeout 10 "$adb" -s "$serial" shell pm path android </dev/null 2>/dev/null | tr -d '\r' || true)" ]; do
	budget
	[ $((SECONDS - built)) -lt "$boot_s" ] || die "the emulator's package manager did not start within $boot_s s of the builds' end ($(budget_said)); the device's log: $out/logcat.txt"
	sleep 2
done
echo "app-emulator: booted $((SECONDS - started)) s after its start"
booted_at=$SECONDS

# SELinux enforcing again, now that the system has started: the emulator was started permissive so that zygote, which
# reads the mode once at its own start, installs no seccomp filter in the apps it forks (Android's x86_64 filter kills the
# core of AP MobileApp v2.0, Block 7, with SIGSYS at its first lstat; README.md, "The core and Android's seccomp filter"),
# and enforcing it is as a phone has it, so that every other denial still shows. The apps forked from now on have no
# filter and SELinux judges them.
adbs shell su 0 setenforce 1 >/dev/null || die "SELinux could not be set to enforcing (su 0 setenforce 1), which the emulator's start left permissive; the image has no su?"
[ "$(adbs shell getenforce | tr -d '\r')" = Enforcing ] || die "SELinux is not enforcing after su 0 setenforce 1"
took "the wait for the boot past the builds' end" $((booted_at - built)) "from the builds' end; a few seconds where the emulator had booted by then"

# no "isn't responding" dialog, and first, since SystemUI's ANR at its
# start came about half a minute after the boot: the system kills the
# app it would show one for, and SystemUI, which is persistent, it starts
# again, its lock screen with it once the PIN is set, rather than leave
# it running behind the dialog. The app in front that stops answering is killed with its
# instrumentation ("Test instrumentation process crashed"), which deaths
# shows, and Settings so ends the enrollment; deaths reads the app's
# lines alone, so Settings', SystemUI's and the other apps' ANRs are in
# the device's log only. Rig.quiet's Wait, at a test's start, now matters
# only where the setting is refused.
adbs shell settings put global hide_error_dialogs 1 || echo "app-emulator: warning: the error dialogs stay on, so a SystemUI that stops answering stays behind one" >&2
for s in window_animation_scale transition_animation_scale animator_duration_scale; do
	adbs shell settings put global "$s" 0 || echo "app-emulator: warning: the animations stay on ($s)" >&2
done
adbs shell settings put system screen_off_timeout 2147483647 || echo "app-emulator: warning: the screen's timeout stays" >&2
adbs shell svc power stayon true || echo "app-emulator: warning: the screen may turn off" >&2
adbs shell settings put secure autofill_service null || echo "app-emulator: warning: autofill stays on" >&2
adbs shell input keyevent KEYCODE_WAKEUP || true
adbs shell wm dismiss-keyguard || true
# the PIN once the first setup has ended, as SystemUI sees it too: a PIN
# set before brings the lock screen back as SystemUI catches up, which on
# a busy host is under the enrollment. It has ended where two looks in a
# row, 3 s apart, say so: SystemUI posts the lock screen's return a moment
# after it has the SIM, and one killed just after it answered starts
# again without it. At the deadline, where SystemUI waits for a SIM that
# the system itself does not have, as a modem that never answered leaves
# it (once in CI), there are no SIM events to bring the lock screen back,
# and the run goes on without them, the radio's log in the device's.
setup_wait="" setup_said="" ended=0 ended_at="" no_sim=""
while :; do
	if setup_ended; then
		ended=$((ended + 1))
		[ -n "$ended_at" ] || ended_at=$SECONDS
	else
		ended=0 ended_at=""
	fi
	[ "$ended" -lt 2 ] || break
	kill -0 "$emu_pid" 2>/dev/null || die "the emulator stopped before its first setup ended; its log: $out/emulator.log, the device's: $out/logcat.txt"
	budget
	# a first look that passed has its second one
	if [ "$ended" -ne 1 ] && [ $((SECONDS - built)) -ge "$boot_s" ]; then
		if [ "$setup_wait" = "SystemUI's view of the SIM" ] && ! sim_had; then
			no_sim=1
			break
		fi
		die "the emulator's first setup did not end within $boot_s s of the builds' end ($(budget_said)), $((SECONDS - booted_at)) s after its boot: it waited for $setup_wait (adb said '$setup_said'); $(systemui_said); the device's log: $out/logcat.txt"
	fi
	sleep 3
done
if [ -n "$no_sim" ]; then
	echo "app-emulator: warning: the emulator's system has no SIM $((SECONDS - booted_at)) s after its boot (gsm.sim.state is '$(timeout 10 "$adb" -s "$serial" shell getprop gsm.sim.state </dev/null 2>/dev/null | tr -d '\r' || true)'), so its modem gave none, and SystemUI has no SIM events to come; the run goes on without them, the radio's log in $out/logcat.txt" >&2
else
	echo "app-emulator: its first setup ended $((ended_at - booted_at)) s after its boot, as the system and SystemUI see it, and the second look agreed $((SECONDS - ended_at)) s later"
fi
# no captive-portal check: the emulator's Wi-Fi at times never got its
# internet validation, and Android then kept the mobile data as the
# default network, where RouteTest.onePageAtHomeAndAway's Wi-Fi off and
# on changes nothing (AP MobileApp, D214-C). At 0 (ignore) Android counts
# a network as validated without a probe. Here, once the first setup has
# ended, so that it does not overlap the setup's own Wi-Fi connection.
# Put and read back three times at most; one that does not stick is a
# warning, since that one test alone needs it.
mode=""
for try in 1 2 3; do
	adbs shell settings put global captive_portal_mode 0 || true
	mode=$(timeout 10 "$adb" -s "$serial" shell settings get global captive_portal_mode </dev/null 2>/dev/null | tr -d '\r' || true)
	[ "$mode" != 0 ] || break
	[ "$try" -eq 3 ] || sleep 3
done
# Android reads the setting as a network comes up, so Wi-Fi goes off and
# on after it. svc wifi returns 0 whatever happened, so each step is
# waited for in cmd wifi status, by its lines "Wifi is disabled" and
# "Wifi is connected to <SSID>" (WifiShellCommand's texts on Android 14's
# branch; not verified on the pinned image). A step not seen in time is a
# warning: Wifi.settled fails with the networks' state.
if [ "$mode" = 0 ]; then
	adbs shell svc wifi disable || true
	wifi_says '^Wifi is disabled' 30 || echo "app-emulator: warning: Wi-Fi was not seen off within 30 s, so it may stay not validated" >&2
	adbs shell svc wifi enable || true
	wifi_says '^Wifi is connected to ' 60 || echo "app-emulator: warning: Wi-Fi was not seen connected again within 60 s" >&2
else
	echo "app-emulator: warning: the captive-portal check stays on (captive_portal_mode is '$mode', not 0), so the Wi-Fi may stay not validated" >&2
fi
# the lock screen away before the PIN, and again after it
unlocked || die "the emulator's lock screen stays 120 s, before its PIN is set; the device's log: $out/logcat.txt"
adbs shell locksettings set-pin "$pin" >/dev/null || die "the emulator's PIN was not set"
adbs shell locksettings verify --old "$pin" >/dev/null || die "the emulator's PIN does not verify"
unlocked pin || die "the emulator's lock screen stays after its PIN was set; the device's log: $out/logcat.txt"
adbs reverse "tcp:$api_a" "tcp:$api_a" >/dev/null || die "adb reverse failed for port $api_a"
adbs reverse "tcp:$api_b" "tcp:$api_b" >/dev/null || die "adb reverse failed for port $api_b"
# the owner's key as a file on the emulator, which the tests read
# (Rig.auditKey), so that it is on no command line
(umask 077 && printf '%s\n' "$key" >"$work/audit-key")
adbs push "$work/audit-key" "$key_file" >/dev/null || die "the owner's key was not written to the emulator ($key_file)"
# the add-on beside the app, as a user has it, and both its APKs for the
# tests that take it away or put the other in its place
adbs push "$addon_apk" "$server_apk" >/dev/null || die "the add-on's APK was not written to the emulator ($server_apk)"
adbs push "$work/server-other.apk" "$other_apk" >/dev/null || die "the add-on signed with another key was not written to the emulator ($other_apk)"
adbs shell pm install -r "$server_apk" >"$out/addon-install.log" 2>&1 || die "the add-on did not install; see $out/addon-install.log"
ADB="$adb" "$here/fingers.sh" "$serial" >"$out/fingers.log" 2>&1 &
pids+=("$!")

arg=-Pandroid.testInstrumentationRunnerArguments
given=(
	"$arg.massimoUrlA=https://127.0.0.1:$api_a/" "$arg.massimoFpA=$fp_a"
	"$arg.massimoUrlB=https://127.0.0.1:$api_b/" "$arg.massimoFpB=$fp_b" "$arg.massimoOldCaB=$old_ca_b"
	"$arg.massimoUser=$user" "$arg.massimoPassword=$password" "$arg.massimoPin=$pin" "$arg.massimoAuditKeyFile=$key_file"
	"$arg.massimoServerApk=$server_apk" "$arg.massimoServerOtherApk=$other_apk"
)

# connected arg... runs Gradle's connected tests on the run's emulator
# alone, with the suite's arguments and those given.
connected() {
	step env -C "$root/app/android" ANDROID_SERIAL="$serial" ./gradlew --no-daemon --console=plain :app:connectedFossDebugAndroidTest "${given[@]}" "$@"
}

# deaths says what the device's log holds on how the app's processes
# ended, beyond the orchestrator's own end of each test (finished inst,
# clear data) and the uninstall after a Gradle run (deletePackageX): a
# kill by the system with its reason, the remove-task timer before one, a
# process that never attached, a crash (its stack in crash.txt), an ANR,
# the low-memory killer. Gradle's logcat of a test whose instrumentation
# was killed before the test began holds none of it. A kill that "depends
# on provider ... in dying proc ..." went with the process of a provider
# the app held: Google Play services' font provider, which the WebView
# held some 10 s as it started, and androidx.emoji2 did before AP
# MobileApp's D120-A; the image has no such provider since AP MobileApp's
# D122-A (tools/app-emulator/README.md, "The results").
deaths() {
	local lines=()
	mapfile -t lines < <(grep -E "ActivityManager: Killing [0-9]+:$app_re(\.test)?/|$timer_re|$app_re(\.test)?/u0a[0-9]+\} failed to attach|AndroidRuntime: Process: $app_re|Fatal signal .*massimo|ANR in $app_re|lowmemorykiller: Kill '$app_re" "$out/logcat.txt" 2>/dev/null |
		grep -v -E 'due to (finished inst|clear data|deletePackageX)$' | head -n 40 || true)
	if [ "${#lines[@]}" -eq 0 ]; then
		echo "app-emulator: the device's log holds no kill, crash or failed start of the app's processes ($out/logcat.txt)"
		return 0
	fi
	echo "app-emulator: the device's log on the app's processes, beyond the orchestrator's own ends ($out/logcat.txt; a crash's stack in $out/crash.txt):"
	printf 'app-emulator:   device: %s\n' "${lines[@]}"
}

# The finger once, before the suite: a finger not enrolled is this one
# failure, and not a wait in each case.
echo "app-emulator: the finger, enrolled by EnrollTest alone"
unlocked pin || die "the emulator's lock screen stays before the enrollment; the device's log: $out/logcat.txt"
guard >"$out/keyguard.log" 2>&1 &
pids+=("$!")
enroll_from=$SECONDS
enrollment
took "the enrollment" $((SECONDS - enroll_from)) "EnrollTest alone, Gradle's start included"

echo "app-emulator: the suite"
unlocked pin || die "the emulator's lock screen stays before the suite; the device's log: $out/logcat.txt"
suite=()
[ -z "${APP_EMU_CLASS:-}" ] || suite+=("$arg.class=$APP_EMU_CLASS")
rc=0
connected "${suite[@]}" || rc=$?
reports "$out"
counted=0
tally "the suite" "$out/test-results" "${APP_EMU_CLASS:-}" "$strict" || counted=$?
if [ "$rc" -ne 0 ] || [ "$counted" -ne 0 ]; then
	deaths
fi
if [ "$rc" -ne 0 ]; then
	echo "app-emulator: the suite failed; its report, the logs and the screens of failed tests are kept in $out" >&2
	exit "$rc"
fi
if [ "$counted" -ne 0 ]; then
	die "Gradle passed the suite, but not every test the sources declare ran and passed (above): a test skipped, left out, or whose instrumentation was killed before it began passes there"
fi
# the timer Rig.removeTasks keeps away, said where this run's tests
# survived it
timers=()
mapfile -t timers < <(grep -E "$timer_re" "$out/logcat.txt" 2>/dev/null || true)
if [ "${#timers[@]}" -ne 0 ]; then
	echo "app-emulator: warning: the device removed a task of the app whose activity was still closing, and a second later killed the app's processes, which takes the next test's instrumentation where it lands as that starts (tools/app-emulator/README.md, \"The results\"); this run's tests all ran:" >&2
	printf 'app-emulator:   device: %s\n' "${timers[@]}" >&2
fi
echo "app-emulator: the suite passed"
