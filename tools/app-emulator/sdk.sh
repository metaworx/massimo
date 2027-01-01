#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# The pinned emulator and system image of the emulator suite (pins.sh;
# tools/app-emulator/README.md, "Pins") in the Android SDK that
# APP_EMU_SDK names, else ANDROID_HOME:
#
#   sdk.sh check  says what the SDK holds against the pins, and exits 1
#                 where the emulator or the image is missing, with the
#                 sdkmanager line that installs it; a revision that is
#                 not the pin's is a warning, and the run goes on with it
#   sdk.sh fetch  installs the pinned emulator and image where the SDK
#                 holds another revision or none, from Google's SDK
#                 repository, each archive held to the size and SHA-1 the
#                 repository gives, as CI's job Android emulator does it:
#                 sdkmanager installs the newest revision alone. A download
#                 that is cut or stalls is tried again where it was cut, up
#                 to APP_EMU_FETCH_TRIES times (5), APP_EMU_FETCH_DELAY
#                 seconds apart (5; below, "download"). Its
#                 licence is the SDK's, which it needs accepted in
#                 ANDROID_HOME/licenses/ (sdkmanager --licenses) and never
#                 accepts itself. Where APP_EMU_SDK is not ANDROID_HOME,
#                 the SDK's platform-tools, platforms and licences are
#                 linked into it, as the emulator looks for them there.
set -euo pipefail

usage() {
	echo "usage: sdk.sh check | fetch" >&2
	exit 2
}

here=$(cd "$(dirname "$0")" && pwd)
# shellcheck source=pins.sh
. "$here/pins.sh"

sdk=${APP_EMU_SDK:-${ANDROID_HOME:-}}
if [ -z "$sdk" ]; then
	echo "app-emulator: neither APP_EMU_SDK nor ANDROID_HOME names the Android SDK (app/README.md, \"The toolchain in WSL\")" >&2
	exit 1
fi
image_pkg="system-images;android-${APP_EMU_API};${APP_EMU_TAG};${APP_EMU_ABI}"
image_dir="$sdk/system-images/android-${APP_EMU_API}/${APP_EMU_TAG}/${APP_EMU_ABI}"

# revision dir prints the revision of the package in dir, as its
# source.properties says it, "" for none.
revision() {
	[ -f "$1/source.properties" ] || return 0
	sed -n '/^Pkg\.Revision=/{s///;s/\r$//;p;q;}' "$1/source.properties"
}

check() {
	local missing=0 e i
	e=$(revision "$sdk/emulator")
	i=$(revision "$image_dir")
	if [ ! -x "$sdk/emulator/emulator" ]; then
		echo "app-emulator: the SDK has no emulator ($sdk/emulator): sdkmanager emulator, or tools/app-emulator/sdk.sh fetch" >&2
		missing=1
	elif [ "$e" != "$APP_EMU_EMULATOR_REVISION" ]; then
		echo "app-emulator: warning: the emulator is ${e:-of no known revision}, the pin $APP_EMU_EMULATOR_REVISION (tools/app-emulator/pins.sh)" >&2
	fi
	if [ ! -f "$image_dir/system.img" ]; then
		echo "app-emulator: the SDK has no system image $image_pkg ($image_dir): sdkmanager \"$image_pkg\", or tools/app-emulator/sdk.sh fetch" >&2
		missing=1
	elif [ "$i" != "$APP_EMU_IMAGE_PROPS_REVISION" ]; then
		echo "app-emulator: warning: the system image says revision ${i:-unknown}, the pin is the repository's revision $APP_EMU_IMAGE_REVISION, which says $APP_EMU_IMAGE_PROPS_REVISION (tools/app-emulator/pins.sh)" >&2
	fi
	[ "$missing" = 0 ] || exit 1
	echo "app-emulator: the emulator $e and $image_pkg revision $i, in $sdk"
}

# getting is the directory a fetch unpacks into, removed at the exit
# whatever ends it: a failed download or unzip, a signal.
getting=""
trap '[ -z "$getting" ] || rm -rf "$getting"' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

# download url file saves url into file in at most $tries tries, $delay
# seconds apart, and fails with the last try's curl status where none
# passes. Each try is a curl of its own, with -C -: it starts at the size
# the file has by then, so what a cut try wrote is kept and the next asks
# for the rest. curl's own --retry would not do that: it runs again only a
# timeout or a 5xx (not a cut stream, curl 92 of HTTP/2's INTERNAL_ERROR
# among them), and with --retry-all-errors it first removes what the failed
# try wrote to the file, so that each try starts at byte 0 (curl's manual,
# --retry and --retry-all-errors). A try that connects in no 30 s, or that
# runs below 10 KiB/s for 60 s, ends and is tried again, not waited for until
# the job's time is out (a runner gets tens of MiB/s). A server that keeps
# no ranges ends the try with curl's 33, "cannot resume": the file goes and
# the next try starts at byte 0. The file is the work directory's, which the
# exit removes where the last try fails.
download() {
	local try=1 rc n
	while :; do
		rc=0
		curl -fsSL --connect-timeout 30 --speed-limit 10240 --speed-time 60 -C - -o "$2" "$1" || rc=$?
		[ "$rc" -ne 0 ] || return 0
		[ "$try" -lt "$tries" ] || return "$rc"
		n=$(stat -c %s "$2" 2>/dev/null || echo 0)
		echo "app-emulator: $1: curl says $rc after $n bytes, try $try of $tries; again in $delay s" >&2
		[ "$rc" -ne 33 ] || rm -f "$2"
		sleep "$delay"
		try=$((try + 1))
	done
}

# get url size sha1 dest unpacks the archive at url, held to its size
# and SHA-1, into dest, the one directory it holds becoming dest.
get() {
	local work n
	work=$(mktemp -d "$sdk/.app-emulator.XXXXXX")
	getting=$work
	echo "app-emulator: fetching $1 ($(($2 / 1048576)) MiB)"
	if ! download "$1" "$work/a.zip"; then
		echo "app-emulator: $1 was not fetched" >&2
		exit 1
	fi
	n=$(stat -c %s "$work/a.zip")
	if [ "$n" != "$2" ]; then
		echo "app-emulator: $1 is $n bytes, not the $2 of the pin (tools/app-emulator/pins.sh)" >&2
		exit 1
	fi
	if ! sha1sum -c --quiet - <<<"$3  $work/a.zip"; then
		echo "app-emulator: $1 is not the archive pinned (its SHA-1; tools/app-emulator/pins.sh)" >&2
		exit 1
	fi
	mkdir "$work/x"
	unzip -q "$work/a.zip" -d "$work/x"
	rm -f "$work/a.zip"
	set -- "$1" "$2" "$3" "$4" "$work"/x/*
	if [ $# -ne 5 ] || [ ! -d "$5" ]; then
		echo "app-emulator: $1 does not hold one directory" >&2
		exit 1
	fi
	rm -rf "$4"
	mkdir -p "$(dirname "$4")"
	mv "$5" "$4"
	rm -rf "$work"
	getting=""
}

fetch() {
	local licences="${ANDROID_HOME:-$sdk}/licenses"
	tries=${APP_EMU_FETCH_TRIES:-5}
	delay=${APP_EMU_FETCH_DELAY:-5}
	case $tries in '' | *[!0-9]* | 0)
		echo "app-emulator: APP_EMU_FETCH_TRIES is a number from 1, not '$tries'" >&2
		exit 2
		;;
	esac
	case $delay in '' | *[!0-9]*)
		echo "app-emulator: APP_EMU_FETCH_DELAY is a number of seconds, not '$delay'" >&2
		exit 2
		;;
	esac
	if [ ! -f "$licences/android-sdk-license" ]; then
		echo "app-emulator: the Android SDK's licence is not accepted ($licences/android-sdk-license): sdkmanager --licenses asks for it; fetch accepts none" >&2
		exit 1
	fi
	mkdir -p "$sdk"
	if [ "$(revision "$sdk/emulator")" != "$APP_EMU_EMULATOR_REVISION" ]; then
		get "$APP_EMU_EMULATOR_URL" "$APP_EMU_EMULATOR_SIZE" "$APP_EMU_EMULATOR_SHA1" "$sdk/emulator"
	fi
	if [ "$(revision "$image_dir")" != "$APP_EMU_IMAGE_PROPS_REVISION" ]; then
		get "$APP_EMU_IMAGE_URL" "$APP_EMU_IMAGE_SIZE" "$APP_EMU_IMAGE_SHA1" "$image_dir"
	fi
	if [ -n "${ANDROID_HOME:-}" ] && [ "$sdk" != "$ANDROID_HOME" ]; then
		for d in platform-tools platforms licenses; do
			[ -e "$sdk/$d" ] || [ ! -e "$ANDROID_HOME/$d" ] || ln -s "$ANDROID_HOME/$d" "$sdk/$d"
		done
	fi
	check
}

[ $# -eq 1 ] || usage
case "$1" in
check) check ;;
fetch) fetch ;;
*) usage ;;
esac
