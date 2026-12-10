#!/usr/bin/env bash
# Whether this machine runs 32-bit ARM programs as they are, for CI's job
# armv6 (AP SteadyTests, Block 27; GUIDELINES/project/CI.md, section 2).
# GitHub's ubuntu-24.04-arm gives some jobs a machine that runs none, on
# which every GOARM=6 test binary fails with "exec format error" (seen on
# 2026-12-10, with the image and the Go version of runs that passed).
# It builds a program that does nothing, static, for GOOS=linux GOARCH=arm
# GOARM=6, and runs it:
#   it runs              run=native: the tests run as they are
#   "exec format error"  run=qemu: the tests run under qemu-arm
#   anything else        the script fails, as it does where the build
#                        fails: that says nothing about the machine, and
#                        must not pick the slower run unnoticed
# The answer is the step's output run (GITHUB_OUTPUT), and a line in the
# log and in the summary (GITHUB_STEP_SUMMARY), with what lscpu says of
# the machine in the log.
# Run it before qemu-user is installed: with a binfmt_misc entry for
# 32-bit ARM the program would run through the emulator, and the answer
# would be native.
# usage: packaging/arm32-probe.sh, on Linux, in the checkout, after setup-go
set -euo pipefail
export LC_ALL=C # the error is told by its words

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
printf 'package main\n\nfunc main() {}\n' >"${tmp}/main.go"
GOOS=linux GOARCH=arm GOARM=6 CGO_ENABLED=0 go build -o "${tmp}/probe" "${tmp}/main.go"

status=0
said="$("${tmp}/probe" 2>&1)" || status=$?
if [ "$status" -eq 0 ]; then
	run=native
	what="This machine runs 32-bit ARM programs: the tests run on it as they are."
elif [ "$status" -eq 126 ] && grep -qi 'exec format error' <<<"$said"; then
	run=qemu
	what="This machine runs no 32-bit ARM programs (exec format error): the tests run under qemu-arm, several times slower."
else
	echo "::error::the probe for 32-bit ARM failed, and not with \"exec format error\" (exit ${status}): ${said}"
	exit 1
fi

lscpu 2>/dev/null | grep -E '^(Architecture|CPU op-mode\(s\)|Vendor ID|Model name):' || true
echo "$what"
echo "run=${run}" >>"${GITHUB_OUTPUT:?}"
printf '### 32-bit ARM\n\n%s\n\n' "$what" >>"${GITHUB_STEP_SUMMARY:-/dev/null}"
