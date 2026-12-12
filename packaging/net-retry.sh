#!/usr/bin/env bash
# Runs a command again where the network cut it (AP SteadyTests, D141-E;
# GUIDELINES/project/CI.md, section 3).
#
#   packaging/net-retry.sh [-n tries] [-w seconds] -- <command> [argument...]
#
# The command runs with its output shown as it comes, and kept. Where it
# passes, so does this script. Where it fails, the output of that try is
# read for a network fault (below): none, and the script ends at once with
# the command's own exit status, so that a compile error or a test that
# fails is never run three times; one, and, while tries remain (-n, 3),
# the script waits -w seconds (20) and runs the command again. When the
# tries run out, it ends with the status of the last try. Each retry is
# said where nobody can miss it: a ::warning:: that names the try and the
# line that decided, and a line in the step's summary (GITHUB_STEP_SUMMARY),
# "retried N× after a network fault": a retry that passed is no secret
# either.
#
# Why: Go never runs a download again (cmd/go has no retry in web or
# modfetch), and a module proxy or the checksum database now and then
# cuts a stream. Of 400 runs of ci.yml (2026-12-09 to 2026-12-12) exactly
# two jobs failed on the network, both Debian package jobs: `go run nfpm`
# verifying nfpm's modules against sum.golang.org (stream error: stream ID
# 117; INTERNAL_ERROR), and `make linux` downloading golang.org/x/net from
# proxy.golang.org (stream ID 1; INTERNAL_ERROR). Both passed when run
# again. The cache the job now keeps (packaging/go-cache.sh) makes the
# downloads fewer, not none: a new week, Go, go.sum or nfpm starts cold.
#
# What a network fault is: a line of the output that
#   - begins with a non-blank (a test's log and a tool's continuation
#     lines are indented), and, where it begins with a Go source position
#     (file.go:12:3: ), goes on with a module and its version
#     (golang.org/x/net@v0.64.0: ), which is how go build names a package
#     it could not fetch: any other compile error is none, whatever it
#     quotes, and
#   - names a remote address: an http:// or https:// URL whose host is no
#     loopback address, no private network's (10/8, 172.16/12, 192.168/16,
#     169.254/16), no name of one label and no .local, .localhost, .test,
#     .invalid, .example or .internal name (so a test's server at
#     127.0.0.1 never counts), or it begins with curl's own "curl: (N) ",
#     and
#   - holds one of the transport faults below.
# All three are one line: a build that fails with an error of its own, one
# that reads "connection reset by peer" as data, a test's log and a
# checksum mismatch (SECURITY ERROR, which a retry must never hide) are
# not network faults. A 404 or a 410 is not one either: the module is not
# there, and will not be.
#
# The transport faults, one extended regular expression each, ORed (the
# only place the list is kept); each is a text Go, curl, apt or the C
# library's resolver print, none a text of this project's own:
FAULTS=(
	# HTTP/2: the server reset the stream (both faults of 2026-12-11 and 12).
	'stream error: stream ID [0-9]+; INTERNAL_ERROR'
	# The TLS or TCP connection did not come up, or was cut.
	'TLS handshake timeout'
	'[Cc]onnection reset by peer'
	'i/o timeout'
	'[Cc]onnection timed out'
	# The body ended before its length (a zip, a tile).
	'unexpected EOF'
	# No answer from the resolver (Go's cgo resolver, curl, git, apt).
	'Temporary failure (in name resolution|resolving)'
	'Could not resolve host'
	# The server or the proxy in front of it answered with its own fault: Go
	# writes the status as net/http names it ("504 Gateway Timeout"), nginx
	# and others as "504 Gateway Time-out".
	'50[234] (Bad Gateway|Service Unavailable|Gateway Time-?out)'
)
# Go's module fetch errors come under these as they are: `read
# "https://proxy.golang.org/...": <fault>` (the proxy), `reading
# https://sum.golang.org/...: <fault>` (the checksum database), and a
# `Get "https://...": <fault>`; the URL is on the line, and so is the fault.
#
# What it does not cover: a command that fails for a network fault whose
# line names no remote URL (a bare `dial tcp 1.2.3.4:443: i/o timeout`) or
# prints it indented; a fault the list does not hold (an HTTP/2 GOAWAY, a
# bare EOF, "server misbehaving", "network is unreachable", a refused
# connection, a 500: the list grows with what the logs show, never with
# what could happen); a command that is not safe
# to run again; and a test run, whose own output may print such a line as
# data (a test's unindented line with a remote URL and a fault would count)
# and whose failures are the point: wrap builds and downloads only.
# Where unsure the script does not run again.
#
# POSIX-safe: the command is run as given, its words never split, joined
# or interpreted again (no eval, no sh -c).
set -euo pipefail

tries=3
pause=20

usage() {
	echo "usage: net-retry.sh [-n tries] [-w seconds] -- <command> [argument...]" >&2
	exit 2
}

while [ $# -gt 0 ]; do
	case "$1" in
	-n)
		[ $# -ge 2 ] || usage
		tries="$2"
		shift 2
		;;
	-w)
		[ $# -ge 2 ] || usage
		pause="$2"
		shift 2
		;;
	--)
		shift
		break
		;;
	*) usage ;;
	esac
done
[ $# -gt 0 ] || usage
case "$tries" in '' | *[!0-9]* | 0) usage ;; esac
case "$pause" in '' | *[!0-9]*) usage ;; esac

# fault_line prints the first line of the file that is a network fault,
# and nothing where there is none, and where awk fails: no doubt retries.
fault_line() { # <file>
	local re
	re="$(printf '(%s)|' "${FAULTS[@]}")"
	re="${re%|}"
	awk -v fault="$re" '
	function remote(s,    u) {
		while (match(s, "https?://[^/[:space:]\"<>)\047]+")) {
			u = substr(s, RSTART, RLENGTH)
			s = substr(s, RSTART + RLENGTH)
			sub(/^https?:\/\//, "", u)
			sub(/^[^@\/]*@/, "", u)
			sub(/:[0-9]+$/, "", u)
			sub(/[.,;:]+$/, "", u)
			if (u !~ "^(localhost|[[]?::1[]]?|0[.]0[.]0[.]0|127[.][0-9.]+|10[.][0-9.]+|192[.]168[.][0-9.]+|172[.](1[6-9]|2[0-9]|3[01])[.][0-9.]+|169[.]254[.][0-9.]+|[^.]+|.*[.](local|localhost|test|invalid|example|internal))$") return 1
		}
		return 0
	}
	# A line that begins with a Go source position is a compile error
	# but for the one that names a module (module@version: ...), which is
	# how go build reports a package it could not fetch.
	{ s = $0; if (sub(/^[^ ]+[.]go:[0-9]+:[0-9]+: /, "", s) && s !~ /^[^ ]+@v[0-9][^ ]*: /) next }
	/^[^[:space:]]/ && $0 ~ fault && (remote($0) || /^curl: [(][0-9]+[)] /) { print; exit }
	' "$1" 2>/dev/null || true
}

# One line for a message: no carriage return, no backtick, and where it is
# longer than 400 characters its last 400, since a wrapped error ends with
# the fault.
one_line() { # <line>
	local s="${1//$'\r'/}"
	s="${s//\`/\'}"
	if [ "${#s}" -gt 400 ]; then
		s="…${s: -400}"
	fi
	printf '%s' "$s"
}

log="$(mktemp "${TMPDIR:-/tmp}/net-retry.XXXXXX")"
trap 'rm -f "$log"' EXIT
summary="${GITHUB_STEP_SUMMARY:-/dev/null}"
cmd="$(printf '%q ' "$@")"
cmd="${cmd% }"

try=1
while :; do
	rc=0
	"$@" 2>&1 | tee -- "$log" || rc="${PIPESTATUS[0]}"
	[ "$rc" -ne 0 ] || exit 0
	line="$(one_line "$(fault_line "$log")")"
	if [ -z "$line" ]; then
		echo "net-retry: ${cmd} failed (exit ${rc}) with no network fault in its output: not run again"
		exit "$rc"
	fi
	if [ "$try" -ge "$tries" ]; then
		echo "::error::net-retry: ${cmd} failed on a network fault in each of ${tries} tries (exit ${rc}): ${line}"
		printf -- '- gave up after %s tries on a network fault: %s (%s)\n' "$tries" "$line" "$cmd" >>"$summary"
		exit "$rc"
	fi
	echo "::warning::net-retry: try ${try} of ${tries} of ${cmd} failed on a network fault (exit ${rc}), run again in ${pause} s: ${line}"
	printf -- '- retried %s× after a network fault: %s (%s)\n' "$try" "$line" "$cmd" >>"$summary"
	[ "$pause" -eq 0 ] || sleep "$pause"
	try=$((try + 1))
done
