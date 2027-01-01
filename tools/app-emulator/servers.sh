# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# The emulator suite's two servers on the host (tools/app-emulator/README.md,
# "The servers"), sourced by run.sh: massimo serve built from this tree,
# each in a temporary directory of its own (its store, its CA and its
# certificate there, nothing of the checkout's .env: MASSIMO_ENV_FILE is
# /dev/null), against a fake Cube of its own with the UI suite's greeting
# (tools/ui-test/greeting.txt, the serial KEQ0000100), over HTTPS with the
# certificate its CA signs at its start, on a loopback port that the emulator
# reaches through adb reverse; no proxy, no announcement, no search for
# Cubes but at the fake one. The owner's key is the run's own, the
# servers' MASSIMO_API_TOKEN, and the user signs in with a password.
#
# A library: it sets no shell option. Its functions read the caller's
# work (a temporary directory), out (the results' directory), root (the
# checkout), key, user and password, and each server's ports as
# api_<s>, cube_<s> and disc_<s>, s being a or b; they add each program
# they start to the caller's array pids, which shellcheck cannot see
# assigned here.
# shellcheck shell=bash disable=SC2154

# servers_build builds massimo from the checkout into work, the web UI's
# parts first, as make ui bundles them (the server embeds them).
servers_build() {
	(cd "$root" && go -C tools/uibundle run . && go build -o "$work/massimo" ./cmd/massimo)
}

# servers_new_key s gives server s a new key before its start, as
# "massimo store new-key" does after a theft (docs/store.md, "A new key"):
# its store and its CA made first, the old CA's public key kept in the
# server's directory as old-ca (SubjectPublicKeyInfo in base64, the form
# the app keeps a CA key in), then the new key, which leaves the statement
# that leads from that CA to the new one. What the commands say goes to
# new-key-s.log.
servers_new_key() {
	local s=$1 d="$work/$1" api old log="$out/new-key-$1.log"
	api=$(servers_port api "$s")
	mkdir -p "$d"
	if ! servers_offline "$d" "$api" store migrate >"$log" 2>&1 ||
		! servers_offline "$d" "$api" tls self-signed >>"$log" 2>&1 ||
		! old=$(openssl x509 -in "$d/tls/ca.pem" -noout -pubkey 2>>"$log" | openssl pkey -pubin -outform DER 2>>"$log" | openssl base64 -A) ||
		[ -z "$old" ] ||
		! servers_offline "$d" "$api" store new-key -yes >>"$log" 2>&1; then
		echo "app-emulator: server $s did not take a new key; its log: $log" >&2
		return 1
	fi
	printf '%s\n' "$old" >"$d/old-ca"
}

# servers_offline dir port arg… runs massimo on the data directory dir of
# a server that does not run, with the settings its serve has.
servers_offline() {
	local d=$1 api=$2
	shift 2
	(cd "$d" && env -i PATH="$PATH" HOME="$HOME" MASSIMO_ENV_FILE=/dev/null MASSIMO_TLS=self-signed \
		MASSIMO_LOCAL_NAMES=10.0.2.2 MASSIMO_LISTEN="127.0.0.1:$api" "$work/massimo" -data "$d" "$@")
}

# servers_start s starts server s and its fake Cube, in the server's
# directory (workdir_start of tools/workdir/workdir.sh, which run.sh
# sources); their logs go to out.
servers_start() {
	local s=$1 d="$work/$1" api cube disc
	api=$(servers_port api "$s")
	cube=$(servers_port cube "$s")
	disc=$(servers_port disc "$s")
	mkdir -p "$d"
	workdir_start "$d" "$out/fakecube-$s.log" "$work/massimo" dev fakecube -greeting "$root/tools/ui-test/greeting.txt" \
		-listen "127.0.0.1:$cube" -discovery "127.0.0.1:$disc"
	pids+=("$!")
	printf -v "pid_fakecube_$s" '%s' "$!"
	# 10.0.2.2, the emulator's name for this host's loopback, is in the certificate too: a link holds no loopback address
	# (AddLinkTest)
	workdir_start "$d" "$out/serve-$s.log" MASSIMO_ENV_FILE=/dev/null MASSIMO_API_TOKEN="$key" MASSIMO_LOCAL_NAMES=10.0.2.2 \
		MASSIMO_CUBE_KEQ0000100_ADDRESS="127.0.0.1:$cube" MASSIMO_CUBE_KEQ0000100_NAME="Fake Cube" \
		"$work/massimo" -data "$d" serve -proxy off -announce=off -tls self-signed -listen "127.0.0.1:$api" \
		-update-status "$d/no-update-status.json" -discover-target "127.0.0.1:$disc" -discover-listen 127.0.0.1:0 \
		-discover-interval 0
	pids+=("$!")
	printf -v "pid_serve_$s" '%s' "$!"
}

# servers_ready s waits until server s and its fake Cube listen on their
# own ports and the server is connected to its Cube, then adds the user;
# every program started must still run then, since a server of another
# run on the port would answer the same way. Each is waited for as long
# as its program runs, for servers_start_seconds at most (AP SteadyTests
# v2.8, Block 25). It prints the server certificate's fingerprint, which
# the server's log names as it makes it (after servers_new_key the
# certificate's file): the one the app pins, the CA's own being another
# line of the log.
servers_ready() {
	local s=$1 api cube fp seen fake serve rc=0
	api=$(servers_port api "$s")
	cube=$(servers_port cube "$s")
	# called as $(servers_ready s) || …, where errexit is off: each failure returns
	fake=$(servers_port pid_fakecube "$s")
	serve=$(servers_port pid_serve "$s")
	servers_listening "$out/fakecube-$s.log" "fake cube listening on 127.0.0.1:$cube " "the fake Cube of server $s" "$fake" || return 1
	servers_listening "$out/serve-$s.log" "msg=\"api listening\" source=system addr=127.0.0.1:$api " "server $s" "$serve" || return 1
	workdir_until "$serve" "$servers_start_seconds" servers_connected "$api" || rc=$?
	if [ "$rc" -ne 0 ]; then
		servers_failed "$rc" "server $s (its connection to its fake Cube)" "$out/serve-$s.log"
		return 1
	fi
	for p in "${pids[@]}"; do
		if ! kill -0 "$p" 2>/dev/null; then
			echo "app-emulator: a fake Cube or a server this run started has stopped (a port in use?); the logs are in $out" >&2
			return 1
		fi
	done
	if ! printf '%s\n' "$password" | env -i PATH="$PATH" HOME="$HOME" MASSIMO_ENV_FILE=/dev/null \
		"$work/massimo" -data "$work/$s" user add "$user" -role operator -password-stdin >/dev/null 2>>"$out/serve-$s.log"; then
		echo "app-emulator: the user was not added at server $s; its log: $out/serve-$s.log" >&2
		return 1
	fi
	# and a user of its own for the test of the second factor, which turns one on (PasswordConfirmsTest)
	if ! printf '%s\n' "$password" | env -i PATH="$PATH" HOME="$HOME" MASSIMO_ENV_FILE=/dev/null \
		"$work/massimo" -data "$work/$s" user add "$user-factor" -role operator -password-stdin >/dev/null 2>>"$out/serve-$s.log"; then
		echo "app-emulator: the user was not added at server $s; its log: $out/serve-$s.log" >&2
		return 1
	fi
	# and the maker of invitations (InvitationTest): the API makes no user with a password for the settings key, which has
	# none to give, so the command line does
	if ! printf '%s\n' "$password" | env -i PATH="$PATH" HOME="$HOME" MASSIMO_ENV_FILE=/dev/null \
		"$work/massimo" -data "$work/$s" user add "$user-maker" -role owner -password-stdin >/dev/null 2>>"$out/serve-$s.log"; then
		echo "app-emulator: the user was not added at server $s; its log: $out/serve-$s.log" >&2
		return 1
	fi
	if [ -f "$work/$s/old-ca" ]; then
		# after servers_new_key the command made the certificate, and the
		# start makes none
		fp=$(openssl x509 -in "$work/$s/tls/box.pem" -noout -fingerprint -sha256 2>/dev/null) || fp=""
		fp="SHA256:${fp#*=}"
	else
		fp=$(sed -n '/msg="tls: server certificate made"/{s/.* fingerprint=\(SHA256:[0-9A-F:]*\).*/\1/p;q;}' "$out/serve-$s.log")
	fi
	if [ "${#fp}" -ne 102 ]; then
		echo "app-emulator: server $s's log names no certificate it made; its log: $out/serve-$s.log" >&2
		return 1
	fi
	# the certificate that answers is the one the log names
	seen=$(openssl s_client -connect "127.0.0.1:$api" </dev/null 2>/dev/null | openssl x509 -noout -fingerprint -sha256 2>/dev/null) || seen=""
	if [ "SHA256:${seen#*=}" != "$fp" ]; then
		echo "app-emulator: server $s answers with another certificate than its log names; another program on port $api?" >&2
		return 1
	fi
	echo "$fp"
}

# servers_port kind s prints server s's port of kind api, cube or disc.
servers_port() {
	local v="${1}_${2}"
	echo "${!v}"
}

# servers_start_seconds is how long a program may take to start while it
# runs: two minutes, since a busy runner took more than 20 s to migrate a
# server's new store (AP SteadyTests v2.8, Block 25).
servers_start_seconds=120

# servers_listening log text what pid waits for the line in which a
# program says it listens on its own port as long as it runs (pid), for
# servers_start_seconds at most (workdir_until of tools/workdir/workdir.sh,
# which run.sh sources): one that has exited fails at once.
servers_listening() {
	local rc=0
	workdir_until "$4" "$servers_start_seconds" grep -qF "$2" "$1" || rc=$?
	if [ "$rc" -ne 0 ]; then
		servers_failed "$rc" "$3" "$1"
		return 1
	fi
}

# servers_failed rc what log says why the program what did not start,
# from workdir_until's code rc (1: it has exited, 2: the limit), and names
# its log, which the run's results keep.
servers_failed() {
	if [ "$1" -eq 1 ]; then
		echo "app-emulator: $2 did not start: it has exited (its port in use?); its log: $3" >&2
	else
		echo "app-emulator: $2 did not start within $servers_start_seconds s; its log: $3" >&2
	fi
}

# servers_connected port: whether the server on port is connected to its
# fake Cube; a loopback server this run made, its certificate checked
# afterwards by its fingerprint (servers_ready).
servers_connected() {
	local body
	body=$(curl -sfk -H "Authorization: Bearer $key" "https://127.0.0.1:$1/api/v1/cubes" 2>/dev/null) || body=""
	grep -qE '"connected": *true' <<<"$body"
}
