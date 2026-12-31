#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-or-later
# Copyright (C) 2026 The Massimo Authors
#
# The Xcode build's script phase that puts the web UI into the app, under
# ui/, as Android's makeUi and BundleUi do (app/android/app/build.gradle.kts):
# the bundler runs at every build, what make ui runs, so that no build carries
# a bundle older than its sources; the server's own page and parts are left
# out. Go is taken from GO, else from the PATH, else from where its installer
# puts it: Xcode's own PATH has none. POSIX sh.
set -eu

root=$(cd "$SRCROOT/../.." && pwd)
ui=$root/internal/server/ui
out=$TARGET_BUILD_DIR/$UNLOCALIZED_RESOURCES_FOLDER_PATH/ui

go=${GO:-}
if [ -z "$go" ]; then
	go=$(command -v go || true)
fi
for d in /usr/local/go/bin /opt/homebrew/bin "$HOME/go/bin"; do
	[ -n "$go" ] || { [ -x "$d/go" ] && go=$d/go; } || true
done
if [ -z "$go" ]; then
	echo "error: the app's build runs the web UI's bundler, which needs Go (tools/uibundle/go.mod): put go on the PATH, or set the build setting GO to it" >&2
	exit 1
fi

# make ui's command: the bundler runs on the build machine, whatever the
# build's environment says of the target
GOOS='' GOARCH='' GOARM='' CGO_ENABLED=0 SDKROOT='' "$go" -C "$root/tools/uibundle" run .

[ -f "$ui/connect-parts.js" ] || {
	echo "error: $ui/connect-parts.js is missing after the bundler ran" >&2
	exit 1
}
rm -rf "$out"
mkdir -p "$out"
rsync -a --exclude /index.html --exclude /partials/ --exclude /src/ --exclude /parts.js \
	--exclude /vendor/README.md --exclude .DS_Store "$ui/" "$out/"
