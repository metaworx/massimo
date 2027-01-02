// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/view"
)

// selectedSN is the Cube chosen with -sn (or MASSIMO_CUBE_SN), or the
// serial reported by the Cube that -addr pointed to; the per-Cube
// variables of internal/env are read for it. snExplicit says whether it
// came from -sn.
var (
	selectedSN string
	snExplicit bool
	// showHidden (-show-hidden; -no-ignore and -show-ghosts are older
	// names) shows the hidden devices for this run, so a backup or
	// restore can touch them.
	showHidden bool
	// proxyMode is env.ProxySkip with -direct (the Cube itself, never
	// the proxy) and env.ProxyRequired with -no-direct (no fallback to
	// the Cube when the proxy does not answer).
	proxyMode env.ProxyMode
	// envGiven and noEnv record -env and -no-env, which exclude each
	// other; -no-env reads no settings file.
	envGiven, noEnv bool
)

// noLeftover refuses what the flags of fs leave over, for a command
// that takes none: the flag package stops at the first argument that is
// no flag, so that the flags after it would be left unread.
func noLeftover(fs *flag.FlagSet) error {
	if fs.NArg() > 0 {
		return unexpectedArgument(fs.Name(), fs.Arg(0))
	}
	return nil
}

// useDeviceSerial switches to the Cube that answered on the LAN. When a
// different Cube was selected with -sn, the device wins and a warning is
// printed.
func useDeviceSerial(serial string) {
	if serial == "" {
		return
	}
	if snExplicit && !strings.EqualFold(selectedSN, serial) {
		fmt.Fprintf(os.Stderr, "warning: -sn %s given, but the cube at that address is %s; using %s\n", selectedSN, serial, serial)
	}
	selectedSN = serial
}

// globalOption is one option before the command, as the command line's
// page lists it; TestCommandReference holds the table to globalOptions'
// cases.
type globalOption struct {
	name, value string
	aliases     []string // older names, which do the same
	def, help   string   // the default, "" for none, and the meaning
}

// globalOptionList are the options globalOptions takes.
func globalOptionList() []globalOption {
	return []globalOption{
		{name: "env", value: "file", def: "`MASSIMO_ENV_FILE`, else `.env` in the current directory; the service user's `/etc/massimo/env`", help: "read the settings from this file"},
		{name: "no-env", help: "read no settings file"},
		{name: "data", value: "dir", def: "`MASSIMO_DATA`, else the service user's `/var/lib/massimo`, else the current directory", help: "the data directory, where the store is"},
		{name: "sn", value: "serial", def: "`MASSIMO_CUBE_SN`", help: "the Cube to use, by its serial number"},
		{name: "log-level", value: "level", def: "`MASSIMO_LOG_LEVEL`, else `info`", help: "the level the commands log at: debug, info, warn or error"},
		{name: "show-hidden", aliases: []string{"show-ghosts", "no-ignore"}, help: "show and touch the hidden devices for this run"},
		{name: "direct", help: "connect to the Cube itself, not to a running serve's proxy"},
		{name: "no-direct", help: "fail where the proxy does not answer, instead of connecting to the Cube"},
	}
}

// globalOptions parses options that precede the command name:
// -env <file> or -no-env, -data <dir>, -sn <serial>, -log-level <level>,
// -show-hidden, and -direct or -no-direct. It returns the remaining
// arguments.
func globalOptions(args []string) ([]string, error) {
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		name, value, hasValue := strings.Cut(strings.TrimLeft(args[0], "-"), "=")
		switch name {
		case "env", "data", "sn", "log-level":
		case "show-hidden", "no-ignore", "show-ghosts":
			showHidden = true
			args = args[1:]
			continue
		case "no-env":
			if envGiven {
				return nil, errEnvAndNoEnv
			}
			// os.DevNull, /dev/null or NUL, is a settings file that is
			// always there and always empty.
			noEnv = true
			os.Setenv(env.FileVar, os.DevNull)
			args = args[1:]
			continue
		case "direct", "no-direct":
			mode := env.ProxySkip
			if name == "no-direct" {
				mode = env.ProxyRequired
			}
			if proxyMode != env.ProxyFallback && proxyMode != mode {
				return nil, fmt.Errorf("-direct and -no-direct exclude each other")
			}
			proxyMode = mode
			args = args[1:]
			continue
		default:
			return args, nil // a command alias such as --version
		}
		args = args[1:]
		if !hasValue {
			if len(args) == 0 {
				return nil, fmt.Errorf("-%s needs a value", name)
			}
			value, args = args[0], args[1:]
		}
		switch name {
		case "env":
			if noEnv {
				return nil, errEnvAndNoEnv
			}
			envGiven = true
			os.Setenv(env.FileVar, value)
		case "data":
			os.Setenv(env.DataVar, value)
		case "sn":
			selectedSN, snExplicit = value, true
		case "log-level":
			if err := setLogLevelVar(value); err != nil {
				return nil, fmt.Errorf("-log-level: %w", err)
			}
		}
	}
	return args, nil
}

// errEnvAndNoEnv refuses -env with -no-env, in either order.
var errEnvAndNoEnv = errors.New("-env and -no-env exclude each other")

// dataDir is the data directory, where serve keeps massimo.db: -data,
// else MASSIMO_DATA (also from the settings file), else the current
// directory; a Windows service started without either (a binary updated
// by hand before install wrote -data) uses %ProgramData%\Massimo, since a
// service runs in System32, and the service user without -env the
// service's (useServiceDefaults).
func dataDir() string {
	if d := os.Getenv(env.DataVar); d != "" {
		return d
	}
	if d := serviceDataDir(); d != "" {
		return d
	}
	if serviceDefaults {
		return serviceStateDir
	}
	return "."
}

// snFlag registers -sn on a command's flag set, so that both
// "massimo -sn X cube" and "massimo cube -sn X" work.
func snFlag(fs *flag.FlagSet) {
	fs.Func("sn", "`serial` number of the Cube to use (default "+env.SN+")", func(v string) error {
		selectedSN, snExplicit = v, true
		return nil
	})
}

// cubeEnv returns the value of a Cube variable for the selected Cube.
func cubeEnv(name string) string { return env.Get(name, selectedSN) }

// defaultAddr fills an empty -addr for the selected Cube, see
// env.ResolveAddr.
func defaultAddr(addr *string, cmd string) error {
	if *addr != "" {
		return nil
	}
	a, err := env.ResolveAddr(cmd, selectedSN, proxyMode, os.Stderr)
	if err != nil {
		return err
	}
	*addr = a
	return nil
}

// hiddenDevices returns the hidden list of the selected Cube, or nothing
// with -show-hidden.
func hiddenDevices() ([]cube.RFAddress, error) {
	if showHidden {
		return nil, nil
	}
	return env.HiddenList(selectedSN)
}

// hiddenSet is the set of devices to leave out for the selected Cube.
func hiddenSet(snap *cubelan.Snapshot) (view.Hidden, error) {
	return env.HiddenSet(selectedSN, snap.Metadata(), showHidden)
}
