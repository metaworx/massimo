#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# Prints the path of the pinned XcodeGen (xcodegen.pin), building it from its
# source first where it is not built yet: the tarball is downloaded, refused
# where its SHA-256 is not the pinned one, and built with SwiftPM, the
# versions of its own dependencies as its Package.resolved names them.
# Everything goes under APP_IOS_TOOLS (default: dist/app-ios-tools), SwiftPM's
# caches too. macOS with Xcode alone; POSIX sh.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
# shellcheck source=tools/app-ios/xcodegen.pin
. "$here/xcodegen.pin"

fail() {
	echo "app-ios: $1" >&2
	exit 1
}

[ "$(uname -s)" = Darwin ] || fail "XcodeGen is built on macOS with Xcode; this is $(uname -s)"

tools=${APP_IOS_TOOLS:-$root/dist/app-ios-tools}
mkdir -p "$tools"
tools=$(cd "$tools" && pwd)
dir=$tools/xcodegen-$XCODEGEN_VERSION
bin=$dir/bin/xcodegen

# the stamp names the tarball the binary was built from
if [ -x "$bin" ] && [ "$(cat "$dir/bin/sha256" 2>/dev/null)" = "$XCODEGEN_SHA256" ]; then
	echo "$bin"
	exit 0
fi

command -v swift >/dev/null 2>&1 || fail "no swift: install Xcode and select it (xcode-select -s <Xcode.app>/Contents/Developer)"

mkdir -p "$dir"
tarball=$dir/XcodeGen-$XCODEGEN_VERSION.tar.gz
if [ ! -f "$tarball" ]; then
	curl -sSfL -o "$tarball.part" \
		"https://github.com/yonaskolb/XcodeGen/archive/refs/tags/$XCODEGEN_VERSION.tar.gz" ||
		fail "the download of XcodeGen $XCODEGEN_VERSION failed"
	mv "$tarball.part" "$tarball"
fi
sum=$(shasum -a 256 "$tarball" | cut -d ' ' -f 1)
if [ "$sum" != "$XCODEGEN_SHA256" ]; then
	rm -f "$tarball"
	fail "XcodeGen $XCODEGEN_VERSION: the tarball's SHA-256 is $sum, not the pinned $XCODEGEN_SHA256; nothing is built"
fi

# unpacked anew, into an empty directory of its own
rm -rf "${dir:?}/src" "${dir:?}/bin"
mkdir -p "$dir/src"
tar -xzf "$tarball" -C "$dir/src"
src=$dir/src/XcodeGen-$XCODEGEN_VERSION

spm() {
	swift build --package-path "$src" -c release \
		--scratch-path "$dir/build" --cache-path "$dir/swiftpm-cache" \
		--config-path "$dir/swiftpm-config" --security-path "$dir/swiftpm-security" \
		--only-use-versions-from-resolved-file "$@"
}
echo "app-ios: building XcodeGen $XCODEGEN_VERSION, which takes some minutes" >&2
spm --product xcodegen >&2
built=$(spm --show-bin-path)

# XcodeGen looks for its setting presets beside the binary
# what an interrupted run left, into which the presets would be nested
rm -rf "${dir:?}/bin.part"
mkdir -p "$dir/bin.part"
cp "$built/xcodegen" "$dir/bin.part/xcodegen"
cp -R "$src/SettingPresets" "$dir/bin.part/SettingPresets"
echo "$XCODEGEN_SHA256" >"$dir/bin.part/sha256"
rm -rf "${dir:?}/bin"
mv "$dir/bin.part" "$dir/bin"
echo "$bin"
