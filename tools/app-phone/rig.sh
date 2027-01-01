#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# The phone rig (tools/app-phone/README.md): up to four servers built from
# this tree, each with a store of its own that stays between runs, and a
# fake Cube for the first, on the loopback of this host, for the Android
# app on a real phone to try through adb reverse; the audit that checks
# each step; a server held still or stopped when an audit row appears; and
# the watcher that keeps adb connected to the phone and the ports reversed
# (AP MobileApp, D196-A).
#
# Usage: rig.sh [-dir <rig directory>] <command> [<argument>...]
#   build                         massimo from this tree into the rig
#   start [a|b|c|d ...] [-binary <path>]
#                                 servers (none given: all four) and, with a, the fake Cube;
#                                 -binary is the build c runs
#   stop [a|b|c|d|cube|adb ...]   by pid file (none given: everything)
#   status                        what runs, on which port
#   freeze <s>, thaw <s>          SIGSTOP and SIGCONT
#   on <s> <action> <delay-s> [stop|freeze]
#                                 the audit's row, then the delay, then the signal
#   audit <s> [from-id]           the audit's rows after an id
#   adb <phone-address>           the watcher, detached
#   apk                           the FOSS debug app, built and copied into the rig
# The directory is -dir or MASSIMO_PHONE_RIG, kept outside any git worktree.
# MASSIMO_PHONE_BASE_PORT (9443), MASSIMO_PHONE_CUBE_PORT (62719) and
# MASSIMO_PHONE_DISC_PORT (23719) move the ports; the first start keeps them
# in <dir>/ports, and a later call with other ones is an error.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/../.." && pwd)"
base=""
cube_port=""
disc_port=""
dir=""

# The start-and-wait helpers of the suites' scripts (workdir_until).
# shellcheck source=../workdir/workdir.sh
. "$here/../workdir/workdir.sh"

die() {
	echo "app-phone: $*" >&2
	exit 1
}

# resolve_ports settles the ports: the rig's own file ports, written at its
# first start, holds them (base, Cube, discovery), so that a later call
# without the environment's variables finds the same ones; a variable that
# is set and differs from the file's is an error, never a quiet choice; with
# no file, the variables or the defaults 9443, 62719 and 23719.
resolve_ports() {
	local want_base="${MASSIMO_PHONE_BASE_PORT:-}" want_cube="${MASSIMO_PHONE_CUBE_PORT:-}" want_disc="${MASSIMO_PHONE_DISC_PORT:-}"
	local f="$dir/ports"
	if [ -f "$f" ]; then
		read -r base cube_port disc_port <"$f" || true
		[[ "$base $cube_port $disc_port" =~ ^[0-9]+\ [0-9]+\ [0-9]+$ ]] || die "$f is not three ports"
		if { [ -n "$want_base" ] && [ "$want_base" != "$base" ]; } ||
			{ [ -n "$want_cube" ] && [ "$want_cube" != "$cube_port" ]; } ||
			{ [ -n "$want_disc" ] && [ "$want_disc" != "$disc_port" ]; }; then
			die "the rig holds the ports $base (servers), $cube_port (fake Cube) and $disc_port (discovery) in $f; the environment names others: stop the rig and remove the file to change them"
		fi
	else
		base="${want_base:-9443}"
		cube_port="${want_cube:-62719}"
		disc_port="${want_disc:-23719}"
	fi
	check_port MASSIMO_PHONE_BASE_PORT "$base" 65532
	check_port MASSIMO_PHONE_CUBE_PORT "$cube_port" 65535
	check_port MASSIMO_PHONE_DISC_PORT "$disc_port" 65532
}

# check_port name value max dies unless value is a port from 1024 to max.
check_port() {
	if ! [[ "$2" =~ ^[0-9]+$ ]] || [ "$2" -lt 1024 ] || [ "$2" -gt "$3" ]; then
		die "$1: a port from 1024 to $3, not \"$2\""
	fi
}

# save_ports keeps the ports in the rig's directory at its first start.
save_ports() {
	[ -f "$dir/ports" ] || echo "$base $cube_port $disc_port" >"$dir/ports"
}

# port_of s prints server s's port; unused_of s prints a port nothing
# answers on, for the server's -discover-target where it has no Cube.
port_of() {
	case "$1" in
	a) echo "$base" ;;
	b) echo $((base + 1)) ;;
	c) echo $((base + 2)) ;;
	d) echo $((base + 3)) ;;
	esac
}
unused_of() {
	case "$1" in
	b) echo $((disc_port + 1)) ;;
	c) echo $((disc_port + 2)) ;;
	d) echo $((disc_port + 3)) ;;
	esac
}

# server s: dies unless s is one of a to d, and prints it in lower case.
server() {
	local s
	s=$(printf '%s' "$1" | tr '[:upper:]' '[:lower:]')
	case "$s" in
	a | b | c | d) echo "$s" ;;
	*) die "no server $1 (a, b, c or d)" ;;
	esac
}

# is_ours name args: whether args, a command line, is the program this rig
# started as name, so that a pid file of an earlier boot, or a program of
# another rig or suite that took the PID, never gets this rig's signal.
is_ours() {
	case "$1" in
	cube) [[ "$2" == *"$dir/massimo dev fakecube "* && "$2" == *"-listen 127.0.0.1:$cube_port "* ]] ;;
	adb) [[ "$2" == *"-dir $dir _adb-loop "* ]] ;;
	*) [[ "$2" == *"-data $dir/$1 "* ]] ;;
	esac
}

# pid_of name prints the PID of name's program where its pid file names one
# that runs and is ours, and fails where not. The whole command line is
# read (-ww), whatever COLUMNS says.
pid_of() {
	local f="$dir/$1.pid" pid args
	[ -s "$f" ] || return 1
	pid=$(<"$f")
	args=$(ps -ww -p "$pid" -o args= 2>/dev/null) || return 1
	is_ours "$1" "$args" || return 1
	echo "$pid"
}

# spawn name workdir log program [argument...] starts the program detached
# (a session of its own, no standard input), so that it is no child of the
# caller: a program started as a harness's background task is reaped when
# it is frozen, and the rig's programs outlive the command that started
# them. The shell writes its own PID into name's pid file and is the
# program, which exec takes its place.
#
# It is not workdir_start (tools/workdir/workdir.sh), which the suites'
# scripts use: that one starts the program as a child of the caller's shell
# (a background job, $! its PID) for a run that ends with its caller and
# stops what it started; a detached program with its PID in a file, found
# again by later commands of other shells, is the opposite, and setsid is
# no part of that library (POSIX sh, run on macOS too). The wait for the
# program (workdir_until) is shared.
spawn() {
	local name=$1 wd=$2 log=$3 i
	shift 3
	rm -f "$dir/$name.pid"
	# shellcheck disable=SC2016 # $$ and "$@" are the inner shell's
	setsid -f bash -c 'echo $$ > "$1"; cd "$2" && shift 2 && exec "$@"' _ "$dir/$name.pid" "$wd" "$@" </dev/null >>"$log" 2>&1
	for ((i = 0; i < 50; i++)); do
		[ -s "$dir/$name.pid" ] && return 0
		sleep 0.1
	done
	die "$name did not start"
}

# line_after log offset text: whether log holds text after its first offset
# bytes, the lines of the program's present start.
line_after() {
	grep -qF -- "$3" < <(tail -c +$(($2 + 1)) "$1" 2>/dev/null)
}

# wait_line pid log offset text what waits for text in log after its first
# offset bytes, as long as pid runs, for a minute at most.
wait_line() {
	local rc=0
	workdir_until "$1" 60 line_after "$2" "$3" "$4" || rc=$?
	case "$rc" in
	0) ;;
	1) die "$5 stopped at its start (its port in use?); its log: $2" ;;
	*) die "$5 did not say it listens within a minute; its log: $2" ;;
	esac
}

size_of() {
	if [ -f "$1" ]; then wc -c <"$1" | tr -d ' '; else echo 0; fi
}

cmd_build() {
	[ $# -eq 0 ] || die "build takes no argument"
	mkdir -p "$dir"
	# make ui first (GOOS, GOARCH and GOARM cleared, the web UI's parts the
	# server embeds), then the Makefile's own go build with its LDFLAGS, the
	# version of the nearest tag and the flavour, so that the app shows the
	# server's true version; a rule of this call alone writes it to the rig
	# instead of the checkout's ./massimo
	make -s -C "$root" -f Makefile -f - rig-build RIG_OUT="$dir/massimo" <<'EOF'
rig-build: ui
	go build -ldflags "$(LDFLAGS)" -o $(RIG_OUT) $(PKG)
EOF
	echo "built $dir/massimo"
}

start_cube() {
	local log="$dir/cube.log" off pid
	if pid=$(pid_of cube); then
		return 0
	fi
	[ -x "$dir/massimo" ] || die "no $dir/massimo: run build first"
	off=$(size_of "$log")
	spawn cube "$dir" "$log" env -i PATH="$PATH" HOME="$HOME" MASSIMO_ENV_FILE=/dev/null \
		"$dir/massimo" dev fakecube -greeting "$root/tools/ui-test/greeting.txt" \
		-listen "127.0.0.1:$cube_port" -discovery "127.0.0.1:$disc_port" -pair 0a010d,0abcde,TEQ0000001
	pid=$(<"$dir/cube.pid")
	wait_line "$pid" "$log" "$off" "fake cube listening on 127.0.0.1:$cube_port " "the fake Cube"
	echo "cube started, pid $pid, 127.0.0.1:$cube_port, log $log"
}

# start_server s binary starts server s from binary, its store, certificate
# and node key in $dir/s, so that a restart keeps the phone's pin.
start_server() {
	local s=$1 binary=$2 data="$dir/$1" port log off pid target
	local -a envs=()
	port=$(port_of "$s")
	log="$dir/$s.log"
	if pid=$(pid_of "$s"); then
		echo "$s already runs, pid $pid, port $port"
		return 0
	fi
	[ -x "$binary" ] || die "no $binary: run build first"
	mkdir -p "$data"
	if [ "$s" = a ]; then
		start_cube
		# a page whose session died goes on asking, and each refused request
		# counts as a failed sign-in: left in the store, the lockout would
		# hold the phone out of a restarted server
		if [ -f "$data/massimo.db" ]; then
			sqlite3 "$data/massimo.db" "delete from auth_failures;"
		fi
		envs=("MASSIMO_CUBE_KEQ0000100_ADDRESS=127.0.0.1:$cube_port" "MASSIMO_CUBE_KEQ0000100_NAME=Fake Cube")
		target="127.0.0.1:$disc_port"
	else
		target="127.0.0.1:$(unused_of "$s")"
	fi
	off=$(size_of "$log")
	spawn "$s" "$data" "$log" env -i PATH="$PATH" HOME="$HOME" MASSIMO_ENV_FILE=/dev/null "${envs[@]}" \
		"$binary" -data "$data" serve -proxy off -tls self-signed -listen "127.0.0.1:$port" \
		-update-status "$dir/no-update-status.json" -discover-target "$target" \
		-discover-listen 127.0.0.1:0 -discover-interval 0
	pid=$(<"$dir/$s.pid")
	wait_line "$pid" "$log" "$off" "addr=127.0.0.1:$port " "server $s"
	echo "$s started, pid $pid, https://127.0.0.1:$port/, log $log"
}

cmd_start() {
	local binary="" a s
	local -a names=()
	while [ $# -gt 0 ]; do
		a=$1
		shift
		case "$a" in
		-binary)
			[ $# -gt 0 ] || die "-binary needs a path"
			[ -f "$1" ] || die "-binary: no file $1"
			# absolute: the server starts in its own directory
			binary="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
			shift
			;;
		*) names+=("$(server "$a")") ;;
		esac
	done
	[ ${#names[@]} -gt 0 ] || names=(a b c d)
	if [ -n "$binary" ]; then
		[[ " ${names[*]} " == *" c "* ]] || die "-binary is the build of server c, which is not started"
	fi
	command -v sqlite3 >/dev/null || die "sqlite3 is not installed (the audit and the lockout need it)"
	mkdir -p "$dir"
	save_ports
	for s in "${names[@]}"; do
		if [ "$s" = c ]; then
			start_server c "${binary:-$dir/massimo}"
		else
			start_server "$s" "$dir/massimo"
		fi
	done
}

# stop_one name stops one program by SIGTERM, a frozen one too, and waits
# for it for twenty seconds, more than the server's own grace for its
# connections at a stop (internal/serve).
stop_one() {
	local name=$1 pid i
	if ! pid=$(pid_of "$name"); then
		echo "$name is not running"
		rm -f "$dir/$name.pid"
		return 0
	fi
	kill -TERM "$pid"
	kill -CONT "$pid" 2>/dev/null || true
	for ((i = 0; i < 200; i++)); do
		pid_of "$name" >/dev/null || break
		sleep 0.1
	done
	if pid_of "$name" >/dev/null; then
		echo "$name (pid $pid) did not stop within 20 s" >&2
		return 1
	fi
	rm -f "$dir/$name.pid"
	echo "$name stopped (pid $pid)"
}

cmd_stop() {
	local n rc=0
	local -a names=()
	for n in "$@"; do
		case "$n" in
		cube | adb) names+=("$n") ;;
		*) names+=("$(server "$n")") ;;
		esac
	done
	[ ${#names[@]} -gt 0 ] || names=(a b c d cube adb)
	for n in "${names[@]}"; do
		stop_one "$n" || rc=1
	done
	return "$rc"
}

cmd_status() {
	local n pid st port what
	for n in a b c d cube adb; do
		if pid=$(pid_of "$n"); then
			st=$(ps -p "$pid" -o stat= | tr -d ' ')
			case "$n" in
			cube) what="127.0.0.1:$cube_port" ;;
			adb) what="the watcher" ;;
			*) port=$(port_of "$n") && what="port $port" ;;
			esac
			case "$st" in
			T*) st=" (frozen)" ;;
			*) st="" ;;
			esac
			echo "$n running, pid $pid, $what$st"
		else
			echo "$n not running"
		fi
	done
}

cmd_signal() {
	local sig=$1 verb=$2 s pid
	shift 2
	[ $# -eq 1 ] || die "usage: <freeze|thaw> <s>"
	s=$(server "$1")
	pid=$(pid_of "$s") || die "$s is not running"
	kill -"$sig" "$pid"
	echo "$s $verb (pid $pid)"
}

# db s prints server s's store, which must exist, and sqlite3 must run.
db() {
	command -v sqlite3 >/dev/null || die "sqlite3 is not installed"
	[ -f "$dir/$1/massimo.db" ] || die "server $1 has no store ($dir/$1/massimo.db)"
	echo "$dir/$1/massimo.db"
}

cmd_audit() {
	local s from=${2:-0} cols store
	if [ $# -lt 1 ] || [ $# -gt 2 ]; then die "usage: audit <s> [from-id]"; fi
	s=$(server "$1")
	[[ "$from" =~ ^[0-9]+$ ]] || die "from-id is a number"
	store=$(db "$s")
	# the columns that name no secret; detail has its secrets removed by the
	# server, and is cut short here
	cols=$(sqlite3 -readonly "$store" "select group_concat(name) from pragma_table_info('audit') where name in ('id','time','effective_user_id','real_user_id','user_id','token_id','remote','action','cube_id','target','result','command_id')")
	sqlite3 -readonly -header -column "$store" "select $cols, substr(detail, 1, 160) as detail from audit where id > $from order by id"
}

cmd_on() {
	local s action delay mode=${4:-stop} from sig n store pid
	if [ $# -lt 3 ] || [ $# -gt 4 ]; then die "usage: on <s> <action> <delay-s> [stop|freeze]"; fi
	s=$(server "$1")
	action=$2
	delay=$3
	[[ "$action" =~ ^[A-Za-z0-9._-]+$ ]] || die "action: letters, digits, . _ - only"
	[[ "$delay" =~ ^[0-9]+([.][0-9]+)?$ ]] || die "delay-s is a number of seconds"
	case "$mode" in
	stop) sig=TERM ;;
	freeze) sig=STOP ;;
	*) die "the last argument is stop or freeze" ;;
	esac
	store=$(db "$s")
	from=$(sqlite3 -readonly "$store" "select coalesce(max(id), 0) from audit")
	echo "$(date +%T) armed: $s, $action ok after audit id $from, then $delay s, then $mode"
	while :; do
		n=$(sqlite3 -readonly "$store" "select coalesce(min(id), 0) from audit where id > $from and action = '$action' and result = 'ok'" 2>/dev/null) || n=0
		[ "${n:-0}" -gt 0 ] && break
		pid_of "$s" >/dev/null || die "$s is not running"
		sleep 0.5
	done
	echo "$(date +%T) $action seen on $s, audit id $n"
	sleep "$delay"
	pid=$(pid_of "$s") || die "$s is not running"
	kill -"$sig" "$pid"
	echo "$(date +%T) $s sent $sig (pid $pid)"
}

adb_path() {
	if [ -n "${ANDROID_HOME:-}" ] && [ -x "$ANDROID_HOME/platform-tools/adb" ]; then
		echo "$ANDROID_HOME/platform-tools/adb"
	elif command -v adb >/dev/null; then
		command -v adb
	else
		die "no adb: set ANDROID_HOME (platform-tools) or put adb on the PATH"
	fi
}

check_phone() {
	[[ "$1" =~ ^[A-Za-z0-9.-]+$ ]] || die "the phone's address is a host name or IP address, without a port"
}

cmd_adb() {
	local addr pid
	[ $# -eq 1 ] || die "usage: adb <phone-address>"
	addr=$1
	check_phone "$addr"
	adb_path >/dev/null
	if pid=$(pid_of adb); then
		echo "the watcher already runs, pid $pid"
		return 0
	fi
	spawn adb "$dir" "$dir/adb.log" bash "$here/rig.sh" -dir "$dir" _adb-loop "$addr"
	echo "the watcher started, pid $(<"$dir/adb.pid"), log $dir/adb.log"
}

# adb_loop addr is the watcher: it follows the phone's wireless-debugging
# port at addr, which changes when the phone sleeps, reconnects where the
# phone is gone, and keeps adb reverse tcp:p tcp:p for each running
# server's port p.
adb_loop() {
	local addr=$1 adb phone last="" s p
	adb=$(adb_path)
	echo "$(date +%T) watcher started, following any port of $addr"
	while true; do
		phone=$("$adb" devices 2>/dev/null | awk -v p="$addr:" 'index($1, p) == 1 && $2 == "device" {print $1; exit}') || phone=""
		if [ -z "$phone" ]; then
			if [ -n "$last" ]; then timeout 10 "$adb" connect "$last" 2>&1 || true; fi
		else
			if [ "$phone" != "$last" ]; then echo "$(date +%T) phone at $phone"; fi
			last=$phone
			for s in a b c d; do
				pid_of "$s" >/dev/null || continue
				p=$(port_of "$s")
				if ! grep -q "tcp:$p " < <(timeout 10 "$adb" -s "$phone" reverse --list 2>/dev/null); then
					if timeout 10 "$adb" -s "$phone" reverse "tcp:$p" "tcp:$p" >/dev/null 2>&1; then
						echo "$(date +%T) reverse $p restored on $phone"
					fi
				fi
			done
		fi
		sleep 10
	done
}

cmd_apk() {
	local apk="$root/app/android/app/build/outputs/apk/foss/debug/app-foss-debug.apk"
	[ $# -eq 0 ] || die "apk takes no argument"
	mkdir -p "$dir"
	(cd "$root/app/android" && ./gradlew :app:assembleFossDebug)
	[ -f "$apk" ] || die "the build left no $apk"
	cp "$apk" "$dir/app-foss-debug.apk"
	echo "$dir/app-foss-debug.apk"
}

usage() {
	sed -n '/^# Usage:/,/^# in <dir>\/ports/p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

main() {
	local cmd
	if [ "${1:-}" = -dir ]; then
		[ $# -ge 2 ] || die "-dir needs a path"
		dir=$2
		shift 2
	else
		dir="${MASSIMO_PHONE_RIG:-}"
	fi
	if [ $# -eq 0 ] || [ "$1" = -h ] || [ "$1" = --help ] || [ "$1" = help ]; then
		usage
		return 0
	fi
	[ -n "$dir" ] || die "the rig's directory: -dir <path> or MASSIMO_PHONE_RIG"
	mkdir -p "$dir"
	dir="$(cd "$dir" && pwd)"
	resolve_ports
	cmd=$1
	shift
	case "$cmd" in
	build) cmd_build "$@" ;;
	start) cmd_start "$@" ;;
	stop) cmd_stop "$@" ;;
	status) cmd_status ;;
	freeze) cmd_signal STOP frozen "$@" ;;
	thaw) cmd_signal CONT thawed "$@" ;;
	audit) cmd_audit "$@" ;;
	on) cmd_on "$@" ;;
	adb) cmd_adb "$@" ;;
	_adb-loop) check_phone "${1:-}" && adb_loop "$1" ;;
	apk) cmd_apk "$@" ;;
	*) die "no command $cmd (rig.sh help)" ;;
	esac
}

main "$@"
