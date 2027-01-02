// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Command massimo is the command-line entry point.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"go.metaworx.ch/massimo/internal/env"
)

func main() {
	args, err := globalOptions(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(2)
	}
	if len(args) < 1 {
		usage(os.Stderr)
		os.Exit(2)
	}
	// helpErr refuses what "help <command>" leaves over.
	args, helpErr := helpForm(args)
	useServiceDefaults()
	startStamp = stampOf(env.File())
	if startNotes, err = env.LoadFile(env.File()); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if selectedSN == "" {
		selectedSN = os.Getenv(env.SN)
	}
	cmd, rest, old, known := resolve(args)
	if !known || (cmd.name != "version" && cmd.name != "help") {
		// Every run announces its version on stderr, so logs and bug
		// reports say which build produced them, and the notes on the
		// settings file it read. stdout stays data-only.
		fmt.Fprintln(os.Stderr, versionString())
		warnNotes(os.Stderr, env.File(), startNotes)
	}
	if !known {
		fmt.Fprintf(os.Stderr, "unknown command %q\n", args[0])
		usage(os.Stderr)
		os.Exit(2)
	}
	if old != "" {
		fmt.Fprintln(os.Stderr, oldNameNote(old, cmd.name))
	}
	if err = helpErr; err == nil {
		err = cmd.run(rest)
	}
	// -h has printed the usage and ran nothing.
	if errors.Is(err, flag.ErrHelp) {
		err = nil
	}
	if err != nil && !errors.Is(err, errRestart) {
		fmt.Fprintln(os.Stderr, "error:", err)
	}
	// A Windows service that its manager stopped reports that before the
	// process ends.
	serviceEnd()
	// A serve that stopped for a restart exits with exitRestart, which its
	// service manager answers with a start (restart.go).
	if code := exitCode(err); code != 0 {
		os.Exit(code)
	}
}

// startNotes are the notes on the settings file as the start read it
// (env.LoadFile): the lines it set aside, which set nothing. Every
// command but version and help says them on stderr at its start
// (warnNotes), config after the settings, and serve in its log after its
// server_started (AP StartConfiguration, D3-B, D33-A).
var startNotes []env.Note

// startStamp is the settings file's size and time just before the start
// read it, where serve's watch begins (watchSettings): an edit made
// while serve starts, before its watch looks for the first time, is
// read again, not taken as the file the start read.
var startStamp fileStamp

// warnNotes says each note on the settings file on w, a line each:
// "warning: <file>: <note>".
func warnNotes(w io.Writer, file string, notes []env.Note) {
	for _, n := range notes {
		fmt.Fprintf(w, "warning: %s: %s\n", file, n.Text)
	}
}

// noteTexts are the notes' texts, in their order; nil for none.
func noteTexts(notes []env.Note) []string {
	var out []string
	for _, n := range notes {
		out = append(out, n.Text)
	}
	return out
}
