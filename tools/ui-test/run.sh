#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# The web UI smoke test (make ui-test): builds massimo, starts a server
# set for each of UI_TEST_WORKERS pytest-xdist workers (default 4), and
# runs the pytest suite next to this script (conftest.py, test_*.py) in
# them, each worker against a set of its own and a file's tests together
# in one worker (--dist loadfile); UI_TEST_WORKERS=1 runs it in one
# process against one set. The arguments after "smoke" go to pytest, as
# do those in PYTEST_ADDOPTS (PYTEST_ADDOPTS='-k cubes' make ui-test).
# Of a failed test it keeps the screenshot under tools/ui-test/results/,
# and of a run whose tests failed each set's serve.log and fakecube.log
# under results/logs/set<n>/, which CI uploads with the screenshots, so
# that a failure shows what the servers did meanwhile (AP ServerTraffic,
# D4-A). A suite's run empties results/ at its start, so that what it
# holds is always the last run's, and a run that passes leaves it empty
# (AP CleanRuns, D3-A).
# The first pass records no trace, whose DOM snapshots make every step
# slower, and no video, which lengthens every test's tear-down (AP
# TestSpeed, D8-A); when tests fail, they run once more with both, the
# screenshot, the video and the trace of one that fails again under
# results/retry/, and the run fails either way. The first pass ends
# with its 20 slowest phases, each a test's set-up, call or tear-down
# (--durations=20, before PYTEST_ADDOPTS, which can ask for more), so
# that a run shows where its time went (AP TestSpeed, Block 3); the
# retry, whose few tests carry the video and the trace, lists none of
# its own.
# UI_TEST_SCALE stretches every wait of the suite (helpers.py, scaled;
# AP SteadyTests, Block 3): a positive number, passed on to pytest; a
# value that is not one stops the run. Where it is not set, it is the
# host's load per core, by the Go kit's rule (AP SteadyTests, Block 33):
# the one-minute load average over the CPUs where that is above 1, to
# the hundredth and at most 8, and 1 otherwise or where the load cannot
# be read; the run's first line names the scale and where it came from,
# and CI sets 1 (.github/workflows/ci.yml, ui-soak.yml). The retry
# runs at four times it, since the trace slows the page as well: a
# test's set-up, which loads the page, took up to 3.8 times as long with
# the trace and the video as without them (2026-11-26).
# UI_TEST_REPEAT and UI_TEST_SHUFFLE are conftest.py's: each test so
# many times, and the tests in a seed's order; under a seed the workers
# are handed the files in the order it gives them
# (--no-loadscope-reorder), not the largest first. UI_TEST_JUNIT names a
# file for the first pass's JUnit XML report (--junitxml), from the
# caller's directory, which the UI soak reads for its summary
# (.github/workflows/ui-soak.yml, AP SteadyTests, Block 8); the retry
# writes its own beside it, the name's .xml turned into .retry.xml, so
# that the summary says what the retry did with each failure (Block 11).
# `run.sh screenshots` (make ui-screenshots) starts one set and runs
# screenshots.py instead, which takes the screenshot set into
# docs/screenshots/.
# Without Playwright (and, for the suite, pytest and pytest-playwright)
# it says so and exits 0, so `make ui-test` never fails on a machine that
# cannot run it; UI_TEST_REQUIRED=1, as CI sets it, makes that exit 1.
# Without pytest-xdist the suite runs in one process against one set,
# and with UI_TEST_REQUIRED=1 and more than one worker it exits 1.
#
# A set is the fake Cube with the greeting next to this script and the
# server against it, both on loopback ports of their own and in an empty
# directory (no .env, no MASSIMO_* variables but a test API token, so the
# page goes through the token and the stream tickets, and the fake Cube's
# address and name, which serve seeds into its store, massimo.db in that
# directory), and a second server. The suite gets set 0's page address
# in UI_TEST_URL, the token in UI_TEST_TOKEN and the server's log in
# UI_TEST_SERVE_LOG; worker gw<n> takes set n's from UI_TEST_URL_<n>,
# UI_TEST_DOWN_URL_<n> and UI_TEST_SERVE_LOG_<n> (conftest.py). A set has
# started when each of its programs says it listens on its own port and
# the server is connected to its fake Cube, each waited for as long as
# the program runs, for two minutes at most, and one that has exited
# fails the run at once (workdir_until, AP SteadyTests v2.8, Block 25);
# every program started must still run then, since a server of another
# run on one of the ports would answer the same token. For the suite, each set's Cube then gets a
# backup taken by hand, so that its server takes no automatic one while
# the tests run (backed_up).
#
# Both servers run without their poll of the Cube (-poll 0, AP
# SteadyTests, Block 5, D4-A), so that a server sends its fake Cube no
# line of its own between a test's steps; a test that needs the server to
# read what the fake holds asks for it (POST …/refresh). The fake Cube
# has its control on a loopback port of its own (-control), whose POST
# /reset puts it back to the greeting before each test file
# (conftest.py, known_cube); the suite gets set 0's in
# UI_TEST_CONTROL_URL, worker gw<n> set n's in UI_TEST_CONTROL_URL_<n>.
#
# The fake Cube has a device that joins pairing mode two seconds after
# n:, a copy of the radiator thermostat 0a010d as 0abcde (TEQ0000001),
# and joins again after a t: deleted it, so that every case can pair it.
# It has every memory slot free (-free-slots 50), so that its S replies
# say no radiogram pending: by default they say one, and the server then
# reconnects to read its budget two minutes after every write, whose
# burst of events and reads would fall into whichever test runs then
# (AP ServerTraffic, D1-A). A test that wants a reconnect plants one
# (POST …/refresh).
#
# The fake Cube also answers UDP discovery, as a Cube that is not
# configured (KEQ0000000), on a loopback port the server asks instead of
# broadcasting; the server's own discovery socket is on a free loopback
# port (-discover-listen 127.0.0.1:0), so that no set needs UDP 23272,
# which another program may hold.
#
# The servers make no server backup for the night's run they missed
# (-backup-catch-up=false): a fresh store has missed every one, and the
# backup made five minutes after the start would come into the server
# backups' list in the middle of a test, moving what its clicks aim at
# (AP ServerBackup, Block 13).
#
# The second server, for the page of a Cube that is not connected, serves
# a Cube at a closed loopback port (127.0.0.1:9), Cellar Cube
# (KEQ0000200), from a directory of its own, with the same token; the
# suite gets its address in UI_TEST_DOWN_URL.
#
# The sets, the binary and their logs are in the run's work directory,
# massimo-ui-test.XXXXXX under TMPDIR (default /tmp), which holds the
# run's PID and goes at its end. A run that was killed, whose cleanup
# could not run, leaves its own; a later run removes those whose run is
# gone and that are older than a day, and never one in use, another
# user's or one that KEEP=1 kept: KEEP=1 keeps the run's, with a file
# kept in it from the start, and prints its path (AP CleanRuns, D3-A,
# D4-A). The helper the emulator suite shares, tools/workdir/workdir.sh,
# makes, sweeps and keeps it (AP EmulatorRuns, D3-B).
#
# Environment: UI_TEST_PYTHON (default tools/ui-test/.venv/bin/python
# when present, else python3), UI_TEST_REQUIRED, UI_TEST_WORKERS (4),
# UI_TEST_CASES (the cases to run, such as 390-en,390-de; all four),
# UI_TEST_HALF (1 or 2, half of the tests, as each of CI's two jobs of a
# case runs; all of them),
# UI_TEST_SCALE (the host's load's; the retry four times it), UI_TEST_REPEAT,
# UI_TEST_SHUFFLE, UI_TEST_JUNIT, TEST_NICE (the run's niceness: 10, 0 where
# CI is set), and
# set 0's ports: UI_TEST_CUBE_PORT (62919), UI_TEST_API_PORT (8119),
# UI_TEST_DISCOVERY_PORT (23919), UI_TEST_CONTROL_PORT (the fake Cube's
# control, UI_TEST_CUBE_PORT + 100), UI_TEST_DOWN_PORT (the second
# server's, UI_TEST_API_PORT + 1); set n takes the fake Cube's three
# ports + n and the servers' two + 2n; KEEP (1 keeps the work directory).
set -eu

# The run gives way to the host's normal work (AP SteadyTests, Block 44,
# D37-A): it runs at the niceness TEST_NICE gives, 10 where it is not set
# and 0 where CI is set, and so do the servers, the fake Cubes, pytest and
# Chromium it starts. It starts itself again under nice once, where it
# runs below that niceness, so that make ui-test, which passes its
# TEST_NICE, adds none of its own, and a run under a higher niceness
# keeps it; the run's first line names it.
if [ -n "${TEST_NICE:-}" ]; then
	nice_want=$TEST_NICE
	nice_said="from TEST_NICE"
elif [ -n "${CI:-}" ]; then
	nice_want=0
	nice_said="TEST_NICE unset, CI set"
else
	nice_want=10
	nice_said="TEST_NICE unset"
fi
case "$nice_want" in
	[0-9] | 1[0-9]) ;;
	*) echo "ui-test: TEST_NICE is a niceness from 0 to 19, not '$nice_want'" >&2; exit 2 ;;
esac
nice_now=$(ps -o nice= -p $$ 2>/dev/null | tr -d ' ') || nice_now=
case "$nice_now" in
	'' | *[!0-9-]*) nice_now=0 ;;
esac
if [ "$nice_now" -lt "$nice_want" ] && [ -z "${UI_TEST_RENICED:-}" ]; then
	UI_TEST_RENICED=1
	export UI_TEST_RENICED
	exec nice -n "$((nice_want - nice_now))" "$0" "$@"
fi
if [ "$nice_now" -gt "$nice_want" ]; then nice_said="the caller's, above $nice_want"; fi

mode=${1:-smoke}
[ $# -gt 0 ] && shift
case "$mode" in
	smoke) needs='import playwright.sync_api, pytest, pytest_playwright'; what="pytest, pytest-playwright and Playwright" ;;
	screenshots) needs='import playwright.sync_api'; what="Playwright" ;;
	*) echo "usage: run.sh [smoke [pytest arguments…]|screenshots]" >&2; exit 2 ;;
esac
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
# shellcheck source=../workdir/workdir.sh
. "$here/../workdir/workdir.sh"
py=${UI_TEST_PYTHON:-}
if [ -z "$py" ]; then
	if [ -x "$here/.venv/bin/python" ]; then py="$here/.venv/bin/python"; else py=python3; fi
fi
if ! "$py" -c "$needs" 2>/dev/null; then
	if [ "${UI_TEST_REQUIRED:-}" = 1 ]; then
		echo "ui-test: $mode cannot run, not installed for $py: $what for Python (see tools/ui-test/README.md)" >&2
		exit 1
	fi
	echo "ui-test: $mode skipped, not installed for $py: $what for Python (see tools/ui-test/README.md)"
	exit 0
fi

workers=${UI_TEST_WORKERS:-4}
case "$workers" in
	'' | *[!0-9]* | 0*) echo "ui-test: UI_TEST_WORKERS is a number from 1, not '$workers'" >&2; exit 2 ;;
esac
# load_scale prints the scale of the host's load and, after a tab, where
# it came from, by the Go kit's rule (internal/testkit, loadScale; AP
# SteadyTests, Block 33): the one-minute load average of $loadavg over
# the CPUs, where that is above 1, to the hundredth and at most 8; 1
# otherwise, and where the load cannot be read.
loadavg=/proc/loadavg
load_scale() {
	cpus=$(nproc 2>/dev/null || getconf _NPROCESSORS_ONLN 2>/dev/null || echo 0)
	avg=$(cut -d ' ' -f 1 "$loadavg" 2>/dev/null || true)
	awk -v avg="$avg" -v cpus="$cpus" 'BEGIN {
		if (avg !~ /^[0-9]+([.][0-9]*)?$/ || cpus !~ /^[0-9]+$/ || cpus < 1) {
			printf "1\t: UI_TEST_SCALE unset, the host\047s load not read\n"; exit
		}
		per = avg / cpus
		if (per <= 1) { printf "1\t: UI_TEST_SCALE unset, the host\047s load per core %.2f\n", per; exit }
		if (per >= 8) { printf "8\t from the host\047s load per core, %.2f, at its ceiling\n", per; exit }
		s = sprintf("%.2f", per); sub(/0+$/, "", s); sub(/[.]$/, "", s)
		printf "%s\t from the host\047s load per core\n", s
	}'
}
# the scale of every wait, as helpers.py takes it: a positive number,
# such as 2 or 1.5, or where it is not set the host's load's; the
# retry's, four times it
if [ -n "${UI_TEST_SCALE:-}" ]; then
	scale=$UI_TEST_SCALE
	scale_said=" from UI_TEST_SCALE"
else
	scale_load=$(load_scale)
	scale=${scale_load%%"$(printf '\t')"*}
	scale_said=${scale_load#*"$(printf '\t')"}
fi
if ! awk -v s="$scale" 'BEGIN { exit !(s ~ /^([0-9]+[.]?[0-9]*|[.][0-9]+)$/ && s + 0 > 0) }'; then
	echo "ui-test: UI_TEST_SCALE is a positive number, such as 2 or 1.5, not '$scale'" >&2
	exit 2
fi
retry_scale=$(awk -v s="$scale" 'BEGIN { print s * 4 }')
export UI_TEST_SCALE="$scale"
echo "ui-test: scale $scale$scale_said; a retry's, $retry_scale; niceness $nice_now ($nice_said)"
# the first pass's JUnit report, from the caller's directory
junit=${UI_TEST_JUNIT:-}
case "$junit" in
	'' | /*) ;;
	*) junit="$PWD/$junit" ;;
esac
if [ "$mode" = screenshots ]; then
	workers=1
elif [ "$workers" -gt 1 ] && ! "$py" -c 'import xdist' 2>/dev/null; then
	if [ "${UI_TEST_REQUIRED:-}" = 1 ]; then
		echo "ui-test: $workers workers need pytest-xdist, not installed for $py (see tools/ui-test/README.md)" >&2
		exit 1
	fi
	echo "ui-test: pytest-xdist is not installed for $py, so the suite runs in one process (see tools/ui-test/README.md)"
	workers=1
fi

cube_port=${UI_TEST_CUBE_PORT:-62919}
api_port=${UI_TEST_API_PORT:-8119}
discovery_port=${UI_TEST_DISCOVERY_PORT:-23919}
control_port=${UI_TEST_CONTROL_PORT:-$((cube_port + 100))}
down_port=${UI_TEST_DOWN_PORT:-$((api_port + 1))}
token=ui-test-token

if [ "$mode" = smoke ]; then rm -rf "$here/results"; fi
# the earlier runs' that are gone swept first, the run's PID in it and,
# under KEEP=1, kept from the start (workdir.sh)
work=$(workdir_make massimo-ui-test)
pids=""
# The trap below runs cleanup, which shellcheck takes for unreachable.
# shellcheck disable=SC2317
cleanup() {
	for p in $pids; do kill "$p" 2>/dev/null || true; done
	workdir_done "$work" ui-test
}
trap cleanup EXIT INT TERM

# The page's parts first (make ui): the server embeds the bundle.
(cd "$root" && go -C tools/uibundle run . && go build -o "$work/massimo" ./cmd/massimo)

# start_set n: set n's fake Cube and its two servers, in $work/set<n>,
# the second server's directory its down/, each program's log and PID
# kept in $work/set<n> (workdir_start of workdir.sh).
start_set() {
	d="$work/set$1"
	cube="127.0.0.1:$((cube_port + $1))"
	disc="127.0.0.1:$((discovery_port + $1))"
	mkdir -p "$d/down"
	workdir_start "$d" "$d/fakecube.log" "$work/massimo" fakecube -greeting "$here/greeting.txt" \
		-listen "$cube" -discovery "$disc" -control "127.0.0.1:$((control_port + $1))" -free-slots 50 -clock \
		-pair 0a010d,0abcde,TEQ0000001
	pids="$pids $!"
	echo "$!" > "$d/fakecube.pid"
	workdir_start "$d" "$d/serve.log" MASSIMO_API_TOKEN="$token" \
		MASSIMO_CUBE_KEQ0000100_ADDRESS="$cube" MASSIMO_CUBE_KEQ0000100_NAME="Fake Cube" \
		"$work/massimo" serve -proxy off -poll 0 \
		-listen "127.0.0.1:$((api_port + 2 * $1))" -update-status "$d/no-update-status.json" \
		-discover-target "$disc" -discover-listen 127.0.0.1:0 -discover-interval 0 -backup-catch-up=false
	pids="$pids $!"
	echo "$!" > "$d/serve.pid"
	workdir_start "$d/down" "$d/serve-down.log" MASSIMO_API_TOKEN="$token" \
		MASSIMO_CUBE_KEQ0000200_ADDRESS="127.0.0.1:9" MASSIMO_CUBE_KEQ0000200_NAME="Cellar Cube" \
		"$work/massimo" serve -proxy off -poll 0 \
		-listen "127.0.0.1:$((down_port + 2 * $1))" -update-status "$d/no-update-status.json" \
		-discover-target "127.0.0.1:9" -discover-listen 127.0.0.1:0 -discover-interval 0 -backup-catch-up=false
	pids="$pids $!"
	echo "$!" > "$d/serve-down.pid"
}

# START_SECONDS is how long a program of a set may take to start while it
# runs: two minutes, since a busy runner took more than 20 s to migrate a
# server's new store (AP SteadyTests v2.8, Block 25).
START_SECONDS=120

# started rc what log: says why the program what did not start, from
# workdir_until's code rc (1: it has exited, 2: the limit), shows its log
# and stops the run.
started() {
	if [ "$1" -eq 1 ]; then
		echo "ui-test: $2 did not start: it has exited (its port in use?); its log:" >&2
	else
		echo "ui-test: $2 did not start within $START_SECONDS s; its log:" >&2
	fi
	cat "$3" >&2
	exit 1
}

# listening log line what pidfile: waits for the line in which a program
# says it listens on its own port as long as it runs, its PID in pidfile,
# for START_SECONDS at most (workdir_until of workdir.sh): one that has
# exited stops the run at once.
listening() {
	rc=0
	workdir_until "$(cat "$4")" "$START_SECONDS" grep -qF "$2" "$1" || rc=$?
	if [ $rc -ne 0 ]; then started $rc "$3" "$1"; fi
}

# connected api: whether the server at api is connected to its fake Cube.
# workdir_until runs it, which shellcheck takes for unreachable.
# shellcheck disable=SC2317
connected() {
	curl -sf -H "Authorization: Bearer $token" "http://$1/api/v1/cubes" 2>/dev/null | grep -q '"connected": *true'
}

# ready_set n: set n's programs listen on their own ports, and its server
# is connected to its fake Cube, waited for as long as each runs.
ready_set() {
	d="$work/set$1"
	api="127.0.0.1:$((api_port + 2 * $1))"
	listening "$d/fakecube.log" "fake cube listening on 127.0.0.1:$((cube_port + $1)) " "the fake Cube of set $1" "$d/fakecube.pid"
	listening "$d/fakecube.log" "answering discovery on 127.0.0.1:$((discovery_port + $1)) " "the fake Cube's discovery of set $1" "$d/fakecube.pid"
	listening "$d/fakecube.log" "control listening on 127.0.0.1:$((control_port + $1))" "the fake Cube's control of set $1" "$d/fakecube.pid"
	listening "$d/serve.log" "msg=\"api listening\" source=system addr=$api " "the server of set $1" "$d/serve.pid"
	listening "$d/serve-down.log" "msg=\"api listening\" source=system addr=127.0.0.1:$((down_port + 2 * $1)) " "the second server of set $1" "$d/serve-down.pid"
	rc=0
	workdir_until "$(cat "$d/serve.pid")" "$START_SECONDS" connected "$api" || rc=$?
	if [ $rc -ne 0 ]; then started $rc "the server of set $1 (its connection to its fake Cube)" "$d/serve.log"; fi
}

n=0
while [ $n -lt "$workers" ]; do start_set $n; n=$((n + 1)); done
n=0
while [ $n -lt "$workers" ]; do ready_set $n; n=$((n + 1)); done
for p in $pids; do
	if ! kill -0 "$p" 2>/dev/null; then
		echo "ui-test: a fake Cube or a server this run started has stopped; the logs' ends:" >&2
		tail -n 5 "$work"/set*/*.log >&2
		exit 1
	fi
done

# The owner's password on both servers of every set, OWNER_PASSWORD of
# helpers.py, with which the suite answers the server's asks for it (AP
# KeyLife v1.3, D41-A): set through the API, a password of version 1,
# which POST /api/v1/login takes, before the users below, while the store
# has had no way in and the first password is not asked (D23-A).
owner_password() {
	if ! curl -sf -X PUT -H "Authorization: Bearer $token" -H "Content-Type: application/json" \
		-d '{"password": "bolted-gate-1"}' "http://$1/api/v1/users/owner" >/dev/null; then
		echo "ui-test: the owner's password not set on $1; its log:" >&2
		cat "$2" >&2
		exit 1
	fi
}

# The owner is a user of the token, which has no password until the one set
# above: a first password, which the mail settings take only 24 hours later
# (AP Mail v1.0, Block 11). The suite changes them from its start, so the
# time of it goes from the store of the server whose directory is $1, as if
# the password had been set long ago.
settled_password() {
	"$py" -c 'import sqlite3, sys
db = sqlite3.connect(sys.argv[1], timeout=30)
with db:
    db.execute("UPDATE users SET password_first_set_at = NULL WHERE name = ?", ("owner",))
db.close()' "$1/massimo.db"
}

# An operator and a guest with passwords in every set, for the sign-in
# and the preferences tests, and viewer1, a viewer with a password, the
# user whose /me helpers.py's stub_me answers, so that the personal page
# of a test that stubs a capability set reads a user the store holds (AP
# IntegrationLeftovers, D23-A, D38-A): user add opens the store beside the
# running server.
n=0
while [ $n -lt "$workers" ]; do
	d="$work/set$n"
	owner_password "127.0.0.1:$((api_port + 2 * n))" "$d/serve.log"
	owner_password "127.0.0.1:$((down_port + 2 * n))" "$d/serve-down.log"
	settled_password "$d"
	settled_password "$d/down"
	cd "$d"
	printf 'op-password\n' | env -i PATH="$PATH" HOME="$HOME" "$work/massimo" -data "$d" user add operator -role operator -password-stdin >/dev/null 2>>serve.log
	printf 'visit-pass\n' | env -i PATH="$PATH" HOME="$HOME" "$work/massimo" -data "$d" user add guest1 -role guest -password-stdin >/dev/null 2>>serve.log
	printf 'still-pane-3\n' | env -i PATH="$PATH" HOME="$HOME" "$work/massimo" -data "$d" user add viewer1 -role viewer -password-stdin >/dev/null 2>>serve.log
	n=$((n + 1))
done

if [ "$mode" = screenshots ]; then
	"$py" "$here/screenshots.py" "http://127.0.0.1:$api_port/" "$token"
	exit
fi

# backed_up n: set n's Cube has a backup taken by hand, so that its
# server takes none by itself during the run. A Cube without a backup
# gets one a minute after the start, which no setting turns off
# (internal/server/backups.go); with one, the Cube is clean, and an
# automatic backup waits for a change of its configuration and then
# backups.auto_min, 60 minutes, longer than a run. The server answers
# 503 until it has the Cube's greeting, so it is asked again for up to
# 10 s.
backed_up() {
	api="127.0.0.1:$((api_port + 2 * $1))"
	i=0
	until curl -sf -X POST -H "Authorization: Bearer $token" -H "Content-Type: application/json" -d '{}' \
		"http://$api/api/v1/cubes/KEQ0000100/backups" >/dev/null 2>&1; do
		i=$((i + 1))
		if [ $i -gt 50 ]; then
			echo "ui-test: the server of set $1 took no backup of its Cube; its log:" >&2
			cat "$work/set$1/serve.log" >&2
			exit 1
		fi
		sleep 0.2
	done
}

n=0
while [ $n -lt "$workers" ]; do backed_up $n; n=$((n + 1)); done
cd "$here"
n=0
while [ $n -lt "$workers" ]; do
	export "UI_TEST_URL_$n=http://127.0.0.1:$((api_port + 2 * n))/" \
		"UI_TEST_DOWN_URL_$n=http://127.0.0.1:$((down_port + 2 * n))/" \
		"UI_TEST_SERVE_LOG_$n=$work/set$n/serve.log" \
		"UI_TEST_CONTROL_URL_$n=http://127.0.0.1:$((control_port + n))/"
	n=$((n + 1))
done
if [ "$workers" -gt 1 ]; then
	if [ -n "${UI_TEST_SHUFFLE:-}" ]; then set -- --no-loadscope-reorder "$@"; fi
	set -- -n "$workers" --dist loadfile "$@"
fi
export UI_TEST_URL="http://127.0.0.1:$api_port/" UI_TEST_DOWN_URL="http://127.0.0.1:$down_port/" UI_TEST_TOKEN="$token" \
	UI_TEST_SERVE_LOG="$work/set0/serve.log" UI_TEST_CONTROL_URL="http://127.0.0.1:$control_port/"

# keep_logs: each set's serve.log and fakecube.log copied into
# results/logs/set<n>/, for a run whose tests failed, after the retry, so
# that they hold both passes, and before the cleanup removes them with
# the work directory (KEEP=1 keeps them there too).
keep_logs() {
	n=0
	while [ $n -lt "$workers" ]; do
		mkdir -p "$here/results/logs/set$n"
		cp "$work/set$n/serve.log" "$work/set$n/fakecube.log" "$here/results/logs/set$n/" || true
		n=$((n + 1))
	done
	echo "ui-test: the servers' logs are in tools/ui-test/results/logs/" >&2
}

rc=0
PYTEST_ADDOPTS="--durations=20 ${PYTEST_ADDOPTS:-}" "$py" -m pytest --output "$here/results" ${junit:+"--junitxml=$junit"} "$@" || rc=$?
# Only failed tests (exit 1) run again: not an interrupted or empty run.
[ $rc -eq 1 ] || exit $rc
echo "ui-test: tests failed; they run once more, with the video and the trace (tools/ui-test/results/retry/), at UI_TEST_SCALE=$retry_scale" >&2
if UI_TEST_SCALE="$retry_scale" "$py" -m pytest --last-failed --last-failed-no-failures none --video retain-on-failure --tracing retain-on-failure \
	--output "$here/results/retry" ${junit:+"--junitxml=${junit%.xml}.retry.xml"} "$@"; then
	echo "ui-test: the failed tests passed the second time, and the run fails all the same: they are flaky" >&2
else
	echo "ui-test: tests failed again; their videos and traces are in tools/ui-test/results/retry/" >&2
fi
keep_logs
exit 1
