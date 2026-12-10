// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package workdir holds the tests of workdir.sh (README.md), the POSIX sh
// library with which the UI suite (tools/ui-test/run.sh) and the emulator
// suite (tools/app-emulator/run.sh) make, sweep and keep their work
// directories, and with which they and the store fixture
// (tools/store-fixture/make.sh) start their programs and wait for them
// (workdir_start, workdir_until), each function run in sh against planted
// directories or a stand-in program. It has no code of its own.
package workdir
