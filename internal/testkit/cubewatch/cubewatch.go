// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package cubewatch is the test kit's watch of the lines a fake Cube
// receives, with the filters the tests compare them by. It is a package
// of its own because it needs the fake Cube, whose tests import the kit.
// It does not import the Cube client, so that the client's tests can
// use it; their client's events are a testkit.ChanWatch.
//
// Only test files import the package (testkit's
// TestOnlyTestsImportTheKit). docs/testing.md says how a test waits.
package cubewatch

import (
	"bytes"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
)

// Lines returns the watch of every line fc receives, from its first on:
// the watch holds what fc.Received holds, in the same order, so that a
// cursor is an index into it too. The lines show as the Cube received
// them ("s:…").
func Lines(fc *fakecube.Server) *testkit.Watch[cube.Message] {
	w := testkit.NewWatch(cube.Message.String)
	fc.OnReceive(func(m cube.Message) { w.Add(m) })
	return w
}

// Type returns a match for a line of one of the types given: Type('s')
// for the radio commands.
func Type(types ...byte) func(cube.Message) bool {
	return func(m cube.Message) bool { return bytes.IndexByte(types, m.Type) >= 0 }
}

// Except returns a match for a line of none of the types given:
// Except('l') leaves the polls out, Except('l', 'f') the NTP reads too.
func Except(types ...byte) func(cube.Message) bool {
	return func(m cube.Message) bool { return bytes.IndexByte(types, m.Type) < 0 }
}

// greetingFile is the recorded greeting of a Cube on firmware 1.1.3, so
// that no test passes a path. It is found from this source file; where
// that file is not there (a test binary built elsewhere and run in a copy
// of the tree, as on Windows, or built with -trimpath), from the
// directory with go.mod above the working directory.
func greetingFile() (string, error) {
	rel := filepath.Join("internal", "protocol", "cube", "testdata", "cube-fw0113-greeting.txt")
	if _, file, _, ok := runtime.Caller(0); ok {
		p := filepath.Join(filepath.Dir(file), "..", "..", "protocol", "cube", "testdata", "cube-fw0113-greeting.txt")
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return filepath.Join(dir, rel), nil
		}
		up := filepath.Dir(dir)
		if up == dir {
			return "", errors.New("cubewatch: no go.mod above the working directory, so no greeting file")
		}
		dir = up
	}
}

// recorded reads the greeting once for the test binary.
var recorded = sync.OnceValues(func() ([]cube.Message, error) {
	p, err := greetingFile()
	if err != nil {
		return nil, err
	}
	return fakecube.LoadGreeting(p)
})

// Greeting returns the recorded greeting, a copy the test may change.
// The file is read once for the test binary.
func Greeting(t testing.TB) []cube.Message {
	t.Helper()
	g, err := recorded()
	if err != nil {
		t.Fatal(err)
	}
	return slices.Clone(g)
}

// Start starts a fake Cube on a loopback port, after the options changed
// it (a nil option does nothing), and closes it at the test's end. It has
// the recorded greeting unless an option gave it lines of its own; the
// file is read only then. It returns the fake and its address.
func Start(t testing.TB, opts ...func(*fakecube.Server)) (*fakecube.Server, string) {
	t.Helper()
	fc := &fakecube.Server{}
	for _, o := range opts {
		if o != nil {
			o(fc)
		}
	}
	if fc.Greeting == nil {
		fc.Greeting = Greeting(t)
	}
	addr, err := fc.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	// Not t.Cleanup: a finished test keeps the closures it ran, and with
	// them the fake Cube and the lines it received (testkit.Cleanup).
	testkit.Cleanup(t, func() { fc.Close() })
	return fc, addr
}

// Address is Start for a test that needs the fake's address only.
func Address(t testing.TB, opts ...func(*fakecube.Server)) string {
	t.Helper()
	_, addr := Start(t, opts...)
	return addr
}

// WithGreeting is the option that gives the fake the lines given in place
// of the recorded greeting.
func WithGreeting(lines []cube.Message) func(*fakecube.Server) {
	return func(fc *fakecube.Server) { fc.Greeting = lines }
}

// SingleClient is the option that makes the fake serve one client at a
// time, and hold the connection it lost for hold (a Cube that refuses a
// second client until the first one's link has died).
func SingleClient(hold time.Duration) func(*fakecube.Server) {
	return func(fc *fakecube.Server) { fc.SingleClient, fc.HoldDead = true, hold }
}

// Strings returns the lines as the Cube received them, nil for none.
func Strings(lines []cube.Message) []string {
	var out []string
	for _, m := range lines {
		out = append(out, m.String())
	}
	return out
}

// SetTemperature returns the line of a 0x40 to the target, as the Cube
// receives it, failing the test where the line cannot be built.
func SetTemperature(t testing.TB, to cube.Target, temp float64, mode cube.Mode, until cube.Until) string {
	t.Helper()
	m, err := cube.CmdSetTemperature(to, temp, mode, until)
	if err != nil {
		t.Fatal(err)
	}
	return m.String()
}

// WithFlags returns lines with the state byte of rf's entry in each L
// line changed by change (the Cube's valid bit is 0x10, its initialized
// bit 0x02), a copy that leaves lines as they were.
func WithFlags(t testing.TB, lines []cube.Message, rf cube.RFAddress, change func(flags byte) byte) []cube.Message {
	t.Helper()
	out := append([]cube.Message(nil), lines...)
	for i, m := range out {
		if m.Type != 'L' {
			continue
		}
		raw, err := base64.StdEncoding.DecodeString(m.Data)
		if err != nil {
			t.Fatal(err)
		}
		for j := 0; j < len(raw); j += int(raw[j]) + 1 {
			if cube.RFAddressFromBytes(raw[j+1:j+4]) == rf {
				raw[j+5] = change(raw[j+5])
			}
		}
		out[i].Data = base64.StdEncoding.EncodeToString(raw)
	}
	return out
}
