// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package appphone holds the tests of the phone rig's script (rig.sh,
// README.md): the rig for the Android app on a real phone, with servers
// built from this tree, each with a store of its own that stays between
// runs, a fake Cube, the audit that checks each step, a server held still
// or stopped on an audit row, and the adb watcher that keeps the phone's
// ports reversed. The tests run the script against a stand-in for massimo
// and a fake adb, on a port the test holds. It has no code of its own.
package appphone
