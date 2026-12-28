// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Command linkcontrol links the core as linkcore does and, beside it, what
// the test looks for: a program started, a process looked up by its id and
// the clock asked of the kernel. The test finds those symbols in this
// binary, so that it knows their names, in this Go, and does not pass
// for want of them in linkcore.
package main

import (
	"os"
	"os/exec"

	"golang.org/x/sys/unix"

	"go.metaworx.ch/massimo/app/core"
)

func main() {
	core.SetEvents(nil)
	println(core.Status())
	if err := exec.Command(os.Args[0]).Run(); err != nil {
		println(err.Error())
	}
	if p, err := os.FindProcess(os.Getpid()); err == nil {
		p.Release()
	}
	var tx unix.Timex
	if _, err := unix.Adjtimex(&tx); err != nil {
		println(err.Error())
	}
}
