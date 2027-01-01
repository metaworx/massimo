#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# The Xcode build's script phase that gives the built app the version of
# app/version.json, which make release writes: CFBundleVersion its
# versionCode, CFBundleShortVersionString its version without the suffix (the
# App Store takes numbers alone), and MassimoVersion, what about() answers,
# the whole version, with -dev in a Debug build as on Android. POSIX sh.
set -eu

json=$SRCROOT/../version.json
plist=$TARGET_BUILD_DIR/$INFOPLIST_PATH

version=$(plutil -extract version raw -o - "$json")
code=$(plutil -extract versionCode raw -o - "$json")
name=$version
[ "$CONFIGURATION" != Debug ] || name=$version-dev

plutil -replace CFBundleShortVersionString -string "${version%%-*}" "$plist"
plutil -replace CFBundleVersion -string "$code" "$plist"
plutil -replace MassimoVersion -string "$name" "$plist"
