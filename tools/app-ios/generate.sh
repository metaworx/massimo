#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# generate.sh [<directory>]: writes Massimo.xcodeproj from project.yml with
# the pinned XcodeGen, in <directory> (default: the tree's app/ios). macOS
# alone; POSIX sh.
set -eu

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
dir=${1:-$root/app/ios}

xcodegen=$(sh "$here/xcodegen.sh")
cd "$dir"
"$xcodegen" generate --spec project.yml
