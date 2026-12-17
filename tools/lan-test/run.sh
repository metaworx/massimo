#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# run.sh - discovery, serve's mDNS announcement and massimo discover on a
# LAN in Docker, against avahi
#
# make lan-test (README.md): builds massimo, brings up the hosts of
# compose.yaml on a bridge network of their own, a fake Cube with a MAC
# of eQ-3's prefix, a searcher, a serve with no Cube, and a client with
# avahi, and checks with no proxy on the LAN
#   1. that a search of the searcher's finds the Cube, its address, its
#      MAC, not configured, and logs it found;
#   2. that, the Cube's cable pulled, the next search lists nothing and
#      logs it gone;
#   3. that, the cable back, a search finds it again and logs it found;
# then brings up the box, a serve beside avahi-daemon whose proxy answers
# discovery for the Cube and which polls it every 5 s, and checks
#   4. that, while the box's proxy answers for the Cube too, a search
#      lists the Cube once, at its own address, the box among its proxies,
#      a Cube served by the box's server, as its announcement names it;
#   5. that serve announces itself beside avahi, UDP 5353 shared;
#   6. that avahi-browse resolves the service, its node, version, TLS
#      and fingerprint, on the box and on the client, to the box;
#   7. that massimo discover on the client lists the server, and the two
#      answers of the Cube's serial: the box's marked proxy, the Cube's not;
#   8. that, the Cube's cable pulled again, the box's serve loses it and
#      its proxy stops answering for it: a search lists the serial from
#      nowhere;
#   9. that the server's goodbye takes it out of the client's avahi;
# then, the cable back, brings up the follower, a serve with the Cube by
# its serial alone, which polls it every 5 s, and checks
#  10. that, the Cube moved to another address, the follower loses it,
#      searches, and connects to it at the new address;
# then brings up a second Cube that serves one client at a time, as a
# Cube does, and the holder, a serve that holds a lost connection for
# 20 s and polls every 2 s, and checks, its own link taken down as an
# outage of its network,
#  11. that a short outage resumes on the held connection: one
#      connection, the loss and its return held=true in the log;
#  12. that after a loss longer than the hold, the Cube keeping the
#      session the holder closed, the Cube refuses the holder, whose link
#      is stale;
#  13. that a reboot through the holder's API frees the Cube, which
#      answers it, and the holder connects again;
# then brings the box up again, its proxy not fixed by -proxy, and checks
#  14. that the setting proxy.enabled off takes the box's address out of
#      the Cube's proxies in a search and out of the client's discover,
#      and on brings it back on the same address.
# The hosts are taken down whatever happened, their logs printed first
# when a check failed, and the work directory that they mount,
# massimo-lan-test.XXXXXX under TMPDIR with the binary and the
# greetings, goes with them; KEEP=1 keeps it and prints its path (AP
# CleanRuns, D4-A). Needs Docker with Compose v2; exit 1 on a failed
# check, 2 without Docker.
set -euo pipefail
readonly VERSION=1.8.0
readonly SERIAL=KEQ0000100
readonly CUBE_MAC=00:1a:22:00:00:01
readonly BUILD=v0.0.0-lan-test

case "${1:-}" in
	-h | --help)
		sed -n '4,55p' "$0" | sed 's/^# \{0,1\}//'
		exit 0
		;;
	--version)
		echo "run.sh $VERSION"
		exit 0
		;;
	"") ;;
	*)
		echo "run.sh: no arguments, see --help" >&2
		exit 2
		;;
esac

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/../.." && pwd)"
if ! docker compose version >/dev/null 2>&1; then
	echo "lan-test: needs Docker with Compose v2 (tools/lan-test/README.md)" >&2
	exit 2
fi

work="$(mktemp -d "${TMPDIR:-/tmp}/massimo-lan-test.XXXXXX")"
export LAN_TEST_WORK="$work"
export COMPOSE_PROJECT_NAME="massimo-lan-$$"
compose() { docker compose -f "$here/compose.yaml" "$@"; }

finish() {
	local rc=$?
	if [ "$rc" != 0 ]; then
		for s in cube searcher box client follower cube2 holder; do
			echo "--- $s" >&2
			compose logs --no-color "$s" >&2 2>&1 || true
		done
	fi
	compose down --volumes --remove-orphans --timeout 2 >/dev/null 2>&1 || true
	if [ "${KEEP:-}" = 1 ]; then
		echo "lan-test: KEEP=1, the work directory is kept: $work" >&2
	else
		rm -rf -- "${work:?}"
	fi
	exit "$rc"
}
trap finish EXIT

ok() { echo "ok    $*"; }
fail() {
	echo "FAIL  $*" >&2
	exit 1
}
# within tries a check until it passes, for up to $1 seconds
within() {
	local end=$((SECONDS + $1))
	shift
	until "$@"; do
		[ "$SECONDS" -lt "$end" ] || return 1
		sleep 0.5
	done
}

# The page's parts first (make ui): the server embeds the bundle.
(cd "$root" && go -C tools/uibundle run . && CGO_ENABLED=0 go build -ldflags "-X main.version=$BUILD" -o "$work/massimo" ./cmd/massimo)
cp "$root/tools/ui-test/greeting.txt" "$work/"
# The second Cube's greeting: the same house, the serial KEQ0000101.
sed 's/^H:KEQ0000100,/H:KEQ0000101,/' "$root/tools/ui-test/greeting.txt" >"$work/greeting2.txt"
compose build --quiet box >/dev/null 2>&1 || compose build box
# The box comes up at check 4: until then no proxy answers for the Cube.
compose up --detach --quiet-pull cube searcher client >/dev/null 2>&1 || compose up --detach cube searcher client
ip_of() { docker inspect -f '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}' "$(compose ps -q "$1")"; }
cube_ip="$(ip_of cube)"

# search runs one search of the searcher's, through its API, and sets
# answers to one line per found Cube: the serial, the address, the MAC,
# whether it is configured, its proxies, its kind, and the name and url
# of the server serving it (- for none).
answers=""
search() {
	answers="$(compose exec -T searcher curl -sf -X POST http://127.0.0.1:8099/api/v1/cubes/discover | python3 -I -c '
import json, sys
for f in json.load(sys.stdin).get("found") or []:
    host = f.get("host") or {}
    print(f.get("serial"), f.get("address"), (f.get("mac") or "-").lower(), str(f.get("configured")).lower(), ",".join(f.get("proxies") or []) or "-",
          f.get("kind") or "-", host.get("name") or "-", host.get("url") or "-")
' 2>/dev/null)"
}
cube_listed() { grep -q "^$SERIAL $cube_ip $CUBE_MAC false " <<<"$answers"; }
finds_cube() { search && cube_listed; }
# has reports whether its input holds a line matching the pattern. It
# reads all of it: grep -q stops at the first match, and the log still
# being written into the pipe then dies of SIGPIPE, which pipefail makes
# the pipe's failure although the line was there.
has() { grep -- "$1" >/dev/null; }
searcher_log() { compose logs --no-color --no-log-prefix searcher 2>&1; }
gone_lines() { searcher_log | grep -c -- "msg=\"cube gone from the LAN\" source=cube kind=cube_gone serial=$SERIAL ip=$cube_ip " || true; }
found_lines() { searcher_log | grep -c -- "msg=\"cube found on the LAN\" source=cube kind=cube_found serial=$SERIAL ip=$cube_ip mac=$CUBE_MAC" || true; }
logged_found() { [ "$(found_lines)" -ge "$1" ]; }

# 1. A search finds the Cube, with no proxy on the LAN.
within 30 finds_cube || fail "the searcher's search does not find $SERIAL at $cube_ip ($CUBE_MAC), not configured: ${answers:-nothing}"
within 5 logged_found 1 || fail "the searcher does not log $SERIAL found at $cube_ip"
ok "a search finds $SERIAL at $cube_ip, its MAC $CUBE_MAC, not configured, and the searcher logs it found"

# 2. The cable pulled: the next search lists nothing.
compose exec -T cube ip link set eth0 down
search || fail "the searcher's search failed"
if grep -q "^$SERIAL " <<<"$answers"; then
	fail "the first search after the Cube's cable was pulled still lists it: $answers"
fi
gone_logged() { [ "$(gone_lines)" -ge 1 ]; }
within 5 gone_logged || fail "the searcher does not log $SERIAL gone"
ok "the Cube's cable pulled, the next search lists nothing, and the searcher logs it gone"

# 3. The cable back: found again.
compose exec -T cube ip link set eth0 up
within 30 finds_cube || fail "the searcher's search does not find $SERIAL again: ${answers:-nothing}"
within 5 logged_found 2 || fail "the searcher does not log $SERIAL found again"
ok "the cable back, a search finds $SERIAL again, and the searcher logs it found once more"

# 4. The box's proxy answers too: one serial from two addresses, which
# the searcher lists as one Cube at its own address, the box among its
# proxies. The client's massimo discover shows the box's answer first.
compose up --detach box >/dev/null 2>&1 || compose up --detach box
box_ip="$(ip_of box)"
box_answers() { compose exec -T client /m/massimo discover -json -wait 2s 2>/dev/null | grep -q "\"ip\": \"$box_ip\""; }
within 30 box_answers || fail "the box's proxy does not answer the client's discover for $SERIAL"
once() { search && cube_listed && [ "$(grep -c "^$SERIAL " <<<"$answers")" -eq 1 ] && grep -qE "^$SERIAL $cube_ip [^ ]+ false ([^ ]*,)?$box_ip(,| )" <<<"$answers"; }
within 10 once || fail "the searcher's search does not list $SERIAL once, at $cube_ip, with the box's $box_ip among its proxies: ${answers:-nothing}"
ok "with the box's proxy up, a search lists $SERIAL once, at the Cube's $cube_ip, with the box's $box_ip among its proxies"
# The servers are asked beside the search: the Cube is a Cube, served by
# the box's server, its name and the url its announcement gives.
hosted() { search && grep -qE "^$SERIAL $cube_ip [^ ]+ false [^ ]+ cube [^ -][^ ]* https://[^ ]+:8099$" <<<"$answers"; }
within 10 hosted || fail "the searcher's search does not name the box's server as serving $SERIAL: ${answers:-nothing}"
ok "and names the Cube a Cube, served by the box's server: $(grep "^$SERIAL " <<<"$answers" | cut -d' ' -f7-)"

# 5. serve announces itself beside avahi-daemon.
box_log() { compose logs --no-color box 2>&1; }
announced() { box_log | has 'msg="announced on the LAN"'; }
within 30 announced || fail "the box's serve did not announce itself"
if box_log | has 'not announced'; then
	fail "the box's log: $(box_log | grep 'not announced')"
fi
node="$(box_log | sed -n 's/.*msg="api listening".* node=\([0-9a-f-]*\).*/\1/p' | head -n1)"
[ -n "$node" ] || fail "no node in the box's log"
ok "serve announces itself beside avahi-daemon on the box, UDP 5353 shared (node $node)"

# 6. avahi-browse resolves it, on the box and on the client.
resolved() { compose exec -T "$1" avahi-browse -rpt _massimo._tcp 2>/dev/null | grep '^=' | grep ';IPv4;' | head -n1; }
seen() { [ -n "$(resolved "$1")" ]; }
for host in box client; do
	within 30 seen "$host" || fail "avahi-browse on the $host does not resolve _massimo._tcp"
	line="$(resolved "$host")"
	for want in "\"node=$node\"" "\"v=$BUILD\"" '"tls=1"' '"fp='; do
		case "$line" in *"$want"*) ;; *) fail "avahi-browse on the $host: no $want in $line" ;; esac
	done
	case "$line" in *";$box_ip;8099;"*) ;; *) fail "avahi-browse on the $host: not $box_ip:8099 in $line" ;; esac
	ok "avahi-browse on the $host resolves the server at $box_ip:8099 with its node, version, TLS and fingerprint"
done

# 7. massimo discover on the client: the server, and the proxy marked.
json="$(compose exec -T client /m/massimo discover -json -wait 4s 2>/dev/null)"
python3 -I - "$json" "$node" "$box_ip" "$cube_ip" "$SERIAL" "$CUBE_MAC" <<'EOF' || fail "massimo discover on the client: $json"
import json, sys
text, node, box, cube, serial, mac = sys.argv[1:7]
d = json.loads(text[text.index("{"):])
if not any(s.get("node") == node for s in d.get("servers") or []):
    sys.exit(f"no server of node {node}")
answers = {c.get("ip"): c for c in d.get("cubes") or [] if c.get("serial") == serial}
if answers.get(box, {}).get("proxy") is not True:
    sys.exit(f"the box's answer at {box} is not marked proxy: {answers}")
c = answers.get(cube, {})
if c.get("proxy") is not False or (c.get("mac") or "").lower() != mac:
    sys.exit(f"the Cube's answer at {cube} is marked proxy, or not of MAC {mac}: {answers}")
EOF
ok "massimo discover on the client lists the server, the box's answer marked proxy and the Cube's ($CUBE_MAC) not"

# 8. The cable pulled with the box up: the box's serve takes the Cube
# for lost after two unanswered polls, 5 s apart, and 10 s, and its
# proxy answers no search for it.
compose exec -T cube ip link set eth0 down
unlisted() { search && ! grep -q "^$SERIAL " <<<"$answers"; }
within 45 unlisted || fail "the Cube's cable pulled, a search still lists $SERIAL: $answers"
box_log | has 'msg="cube connection lost"' || fail "the box's serve does not log the Cube lost"
ok "the Cube's cable pulled again, the box's serve loses it, and a search no longer lists $SERIAL from its proxy"

# 9. The goodbye takes the server out of the client's avahi.
compose exec -T box pkill -TERM -f '/m/massimo -data' || fail "serve not stopped on the box"
gone() { [ -z "$(resolved client)" ]; }
within 30 gone || fail "the client's avahi still lists the server after its goodbye"
ok "the server's goodbye takes it out of the client's avahi"

# 10. The follower, a serve with the Cube by its serial alone, finds it,
# and follows it to another address on the bridge: it takes the Cube for
# lost by its polls, searches at the loss, and connects at the new one.
compose exec -T cube ip link set eth0 up
compose up --detach follower >/dev/null 2>&1 || compose up --detach follower
# follower_at prints the follower's Cube: its address and whether it is
# connected.
follower_at() {
	compose exec -T follower curl -sf http://127.0.0.1:8099/api/v1/cubes 2>/dev/null | python3 -I -c '
import json, sys
for c in json.load(sys.stdin) or []:
    if c.get("configured"):
        print(c.get("address"), str(c.get("connected")).lower())
' 2>/dev/null
}
connected_at() { [ "$(follower_at)" = "$1:62910 true" ]; }
within 30 connected_at "$cube_ip" || fail "the follower is not connected to $SERIAL at $cube_ip: $(follower_at)"
# Another address in the bridge's subnet, its last but one.
subnet="$(docker network inspect -f '{{range .IPAM.Config}}{{.Subnet}}{{end}}' "${COMPOSE_PROJECT_NAME}_lan")"
moved_ip="$(python3 -I -c 'import ipaddress, sys; print(ipaddress.ip_network(sys.argv[1]).broadcast_address - 1)' "$subnet")"
compose exec -T cube sh -c "ip addr flush dev eth0 && ip addr add $moved_ip/${subnet#*/} brd + dev eth0"
within 90 connected_at "$moved_ip" || fail "the follower did not follow $SERIAL to $moved_ip: $(follower_at)"
follower_log() { compose logs --no-color --no-log-prefix follower 2>&1; }
follower_log | has 'msg="cube connection lost"' || fail "the follower does not log the Cube lost"
follower_log | has "msg=\"cube address from discovery\".* from=$cube_ip to=$moved_ip" || fail "the follower does not log the Cube's new address"
ok "the Cube moved to $moved_ip, the follower loses it, searches, and connects at the new address"

# 11. The holder, a serve with the second Cube by its serial alone,
# which serves one client at a time: its own link down for 30 s, an
# outage of its network, longer than two missed polls (2 s apart, 10 s
# for each answer) and shorter than its hold of 20 s after them; the
# session resumes on the held connection once the link is back.
SERIAL2=KEQ0000101
compose up --detach cube2 >/dev/null 2>&1 || compose up --detach cube2
# The holder's search at its start must hear the Cube: it comes up once
# the searcher's does.
finds_cube2() { search && grep -q "^$SERIAL2 " <<<"$answers"; }
within 30 finds_cube2 || fail "the searcher's search does not find the second Cube $SERIAL2: ${answers:-nothing}"
compose up --detach holder >/dev/null 2>&1 || compose up --detach holder
# holder_link prints the holder's Cube: its link state and whether it is
# connected.
holder_link() {
	compose exec -T holder curl -sf http://127.0.0.1:8099/api/v1/cubes 2>/dev/null | python3 -I -c '
import json, sys
for c in json.load(sys.stdin) or []:
    if c.get("configured"):
        print((c.get("link") or {}).get("state"), str(c.get("connected")).lower())
' 2>/dev/null
}
link_is() { [ "$(holder_link)" = "$1" ]; }
# cube2_connections prints the second Cube's connections so far.
cube2_connections() {
	compose exec -T cube2 curl -sf http://127.0.0.1:62911/connections 2>/dev/null | python3 -I -c 'import json, sys; print(json.load(sys.stdin)["total"])' 2>/dev/null
}
holder_log() { compose logs --no-color --no-log-prefix holder 2>&1; }
within 30 link_is "connected true" || fail "the holder is not connected to $SERIAL2: $(holder_link)"
[ "$(cube2_connections)" = 1 ] || fail "the second Cube counts $(cube2_connections) connections before the outage, want 1"
compose exec -T holder ip link set eth0 down
within 40 link_is "held false" || { compose exec -T holder ip link set eth0 up; fail "the holder does not hold its lost connection: $(holder_link)"; }
sleep 5
compose exec -T holder ip link set eth0 up
within 90 link_is "connected true" || fail "the holder's session does not resume after the outage: $(holder_link)"
[ "$(cube2_connections)" = 1 ] || fail "the second Cube counts $(cube2_connections) connections after a short outage, want the held one alone"
holder_log | has 'msg="cube connection lost".*held_until=' || fail "the holder does not log the loss with the hold's end"
holder_log | has 'msg="cube connected".* cause=loss.* held=true' || fail "the holder does not log the held connection's return"
ok "a short outage of the holder's network resumes on the held connection: one connection, the loss and its return logged"

# 12. The Cube keeps a session whose end it never saw: the second Cube
# goes silent, as one whose network is cut, so the holder loses it,
# holds the connection for 20 s, and closes it; the fake takes that
# close as lost in the outage and keeps the session (fakecube's
# -single-client). Back on the network, it refuses the holder's dials,
# while discovery hears it: the link is stale, not offline. (A real
# outage of the holder's network leaves the same refusal once it
# outlasts the kernel's limit, 55 s after the first unanswered poll
# here; back within it, the kernel's FIN frees the Cube, so which one a
# check would see depends on the kernel's timers.)
control() { compose exec -T cube2 curl -sf -X "$1" "http://127.0.0.1:62911/$2" >/dev/null; }
control POST silent || fail "the second Cube's control does not answer"
within 40 link_is "held false" || { control DELETE silent; fail "the holder does not hold its lost connection: $(holder_link)"; }
gave_up() { holder_log | has 'msg="cube held connection ended"'; }
within 40 gave_up || { control DELETE silent; fail "the holder does not give up the held connection after its hold"; }
dead() { compose exec -T cube2 curl -sf http://127.0.0.1:62911/connections 2>/dev/null | grep -q '"dead":true'; }
within 10 dead || { control DELETE silent; fail "the second Cube does not keep the session the holder closed while it was silent"; }
control DELETE silent
within 180 link_is "stale false" || fail "the second Cube refusing the holder after the outage is not stale: $(holder_link)"
holder_log | has "msg=\"cube holds serve's old connection\"" || fail "the holder does not log the Cube holding its old connection"
ok "after a loss longer than the hold, the Cube keeps the session the holder closed and refuses the holder, whose link is stale"

# 13. A reboot through the holder's API: R to the Cube, which answers it
# and restarts, ending the old connection; the holder connects again.
answer="$(compose exec -T holder curl -sf -X POST -H 'Content-Type: application/json' -d '{}' \
	http://127.0.0.1:8099/api/v1/cubes/$SERIAL2/reboot 2>/dev/null)" || fail "the holder's reboot of $SERIAL2 failed"
python3 -I -c 'import json, sys; a = json.loads(sys.argv[1]); sys.exit(0 if a == {"sent": True, "answered": True, "status": 2} else 1)' "$answer" ||
	fail "the reboot's answer: $answer"
within 120 link_is "connected true" || fail "the holder does not connect again after the reboot: $(holder_link)"
holder_log | has 'msg="cube rebooting"' || fail "the holder does not log the reboot"
ok "a reboot through the holder's API frees the Cube, which answered it, and the holder connects again"

# 14. The proxy's switch (docs/proxy.md): the box's proxy is not fixed
# (no -proxy) and answers discovery. It comes back up on the Cube's own
# address, the Cube having moved in check 10, and with the setting
# proxy.enabled off its address leaves the Cube's proxies in a search
# and the client's discover; on again, it is back on the same address.
compose exec -T cube sh -c "ip addr flush dev eth0 && ip addr add $cube_ip/${subnet#*/} brd + dev eth0"
compose up --detach box >/dev/null 2>&1 || compose up --detach box
box_ip="$(ip_of box)"
# box_api asks the box's own API, through its loopback.
box_api() { compose exec -T box curl -sfk "$@"; }
box_set() { box_api -X PUT -H 'Content-Type: application/json' -d "$1" https://127.0.0.1:8099/api/v1/settings >/dev/null; }
# box_listening prints the addresses the box's proxy of the Cube listens on, and why it does not.
box_listening() {
	box_api https://127.0.0.1:8099/api/v1/cubes 2>/dev/null | python3 -I -c '
import json, sys
for c in json.load(sys.stdin) or []:
    if c.get("serial") == sys.argv[1]:
        print(",".join(sorted(c.get("proxy_listening") or [])) or "-", c.get("proxy_stopped") or "-")
' "$SERIAL" 2>/dev/null
}
# proxies_of prints the proxies of the Cube's line in the last search.
proxies_of() { awk -v s="$SERIAL" '$1 == s { print $5 }' <<<"$answers"; }
# client_proxy says whether the client's discover lists an answer of the Cube's serial from the box: exit 0 where it does, 1 where it
# lists none, 2 where discover fails or prints no JSON.
client_proxy() {
	local out
	out="$(compose exec -T client /m/massimo discover -json -wait 2s 2>/dev/null)" || return 2
	python3 -I -c '
import json, sys
try:
    text = sys.argv[3]
    d = json.loads(text[text.index("{"):])
except ValueError:
    sys.exit(2)
sys.exit(0 if any(c.get("ip") == sys.argv[1] and c.get("serial") == sys.argv[2] and c.get("proxy") for c in d.get("cubes") or []) else 1)
' "$box_ip" "$SERIAL" "$out"
}
# client_proxy_gone says that discover ran and lists no answer from the box (exit 1 of client_proxy alone, not an error's 2).
client_proxy_gone() {
	local rc=0
	client_proxy || rc=$?
	[ "$rc" -eq 1 ]
}
proxy_listed() { search && cube_listed && [[ ",$(proxies_of)," == *",$box_ip,"* ]]; }
proxy_unlisted() { search && cube_listed && [[ ",$(proxies_of)," != *",$box_ip,"* ]]; }
# box_proxy_known says that the box lists the Cube with its proxy state: listening, or stopped by a switch (not "- -").
box_proxy_known() { [ -n "$(box_listening)" ] && [ "$(box_listening)" != "- -" ]; }
within 60 box_proxy_known || fail "the box does not list $SERIAL with its proxy again: $(box_listening)"
within 30 proxy_listed || fail "a search does not list the box's $box_ip among the proxies of $SERIAL: ${answers:-nothing}"
within 30 client_proxy || fail "the client's discover does not list the box's answer for $SERIAL"
listening_was="$(box_listening)"
box_set '{"proxy.enabled": false}' || fail "the box does not take the setting proxy.enabled off"
within 30 proxy_unlisted || fail "with the proxy switched off, a search still lists the box's $box_ip among the proxies of $SERIAL: ${answers:-nothing}"
within 30 client_proxy_gone || fail "with the proxy switched off, the client's discover still lists the box's answer for $SERIAL"
case "$(box_listening)" in "- server") ;; *) fail "with the proxy switched off, the Cube says $(box_listening), want nothing listening and proxy_stopped server" ;; esac
ok "with the setting proxy.enabled off, the box's $box_ip leaves the proxies of $SERIAL in a search and the client's discover"
box_set '{"proxy.enabled": true}' || fail "the box does not take the setting proxy.enabled on"
within 30 proxy_listed || fail "with the proxy switched on again, a search does not list the box's $box_ip: ${answers:-nothing}"
within 30 client_proxy || fail "with the proxy switched on again, the client's discover does not list the box's answer"
[ "$(box_listening)" = "$listening_was" ] || fail "the proxy came back on $(box_listening), not on $listening_was"
ok "switched on again, the proxy is back on the same address (${listening_was% *}), in a search and in the client's discover"
