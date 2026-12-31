#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# The drift guard: generates the Xcode project anew from a copy of app/ios and
# compares its project.pbxproj with the committed one, byte for byte. Exits 1
# where they differ. It writes nothing in the tree. macOS alone; POSIX sh.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
project=Massimo.xcodeproj/project.pbxproj

tmp=$(mktemp -d "${TMPDIR:-/tmp}/massimo-app-ios.XXXXXX")
trap 'rm -rf "$tmp"' EXIT

# The copy keeps the directory's name, which the project names its package by.
# The committed project is left out, so that XcodeGen writes it from nothing.
mkdir -p "$tmp/app"
# The source has no trailing slash, so rsync's names begin with ios/.
rsync -a --exclude /ios/Massimo.xcodeproj --exclude /ios/.build --exclude /ios/.swiftpm --exclude /ios/DerivedData \
	"$root/app/ios" "$tmp/app/"
sh "$here/generate.sh" "$tmp/app/ios" >/dev/null
if [ ! -f "$tmp/app/ios/$project" ]; then
	echo "app-ios: XcodeGen wrote no $project, so there is nothing to compare with" >&2
	exit 1
fi

if ! cmp -s "$root/app/ios/$project" "$tmp/app/ios/$project"; then
	echo "app-ios: app/ios/$project is not what app/ios/project.yml generates:" >&2
	diff "$root/app/ios/$project" "$tmp/app/ios/$project" | head -40 >&2 || true
	echo "app-ios: run make app-ios-project and commit the result; change the project in project.yml, never in Xcode" >&2
	exit 1
fi
echo "app-ios: app/ios/$project matches app/ios/project.yml"
