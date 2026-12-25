// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Command linkcore links the core and nothing else, for the test that reads
// the symbols the linker kept (seccomp_test.go): it calls what the app calls,
// the core's four functions.
package main

import "go.metaworx.ch/massimo/app/core"

func main() {
	core.SetEvents(nil)
	if err := core.Start("", "", ""); err != nil {
		println(err.Error())
	}
	println(core.Status())
	if err := core.Stop(); err != nil {
		println(err.Error())
	}
}
