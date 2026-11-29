// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cubelan

import (
	"context"
	"encoding/base64"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// zeroEntry is the L entry one of the owner's Cubes listed at radio
// address 000000 (firmware 1.1.3, docs/cube-protocol.md): no flags.
var zeroEntry = []byte{0x0b, 0x00, 0x00, 0x00, 0x09, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}

// zeroConfig is the C line the same Cube sent for 000000, byte for byte
// (internal/protocol/cube's zeroRecord): 207 bytes, all zero but its
// length byte 0xce and the last three, no configuration.
func zeroConfig(t *testing.T) cube.Message {
	t.Helper()
	lines, err := fakecube.LoadGreeting("../protocol/cube/testdata/cube-fw0113-zero-record.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 1 || lines[0].Type != 'C' {
		t.Fatalf("the record at 000000: want one C line, got %v", lines)
	}
	return lines[0]
}

// zeroGreeting is the fixture's greeting with the C line and the L entry
// at 000000, as that Cube sends them.
func zeroGreeting(t *testing.T) []cube.Message {
	t.Helper()
	g, err := fakecube.LoadGreeting(fixture)
	if err != nil {
		t.Fatal(err)
	}
	var out []cube.Message
	for _, m := range g {
		if m.Type == 'L' {
			raw, err := base64.StdEncoding.DecodeString(m.Data)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, zeroConfig(t))
			m = cube.Message{Type: 'L', Data: base64.StdEncoding.EncodeToString(append(raw, zeroEntry...))}
		}
		out = append(out, m)
	}
	return out
}

// The entry at 000000 is no device, and the snapshot gives the greeting
// back as the Cube sent it: the C line it cannot read and the L entry,
// byte for byte, for the proxy and a backup; a backup's lines read back,
// and a later greeting without them forgets the kept line.
func TestZeroEntryIsKeptAndNoDevice(t *testing.T) {
	t.Parallel()
	greeting, err := fakecube.LoadGreeting(fixture)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := SnapshotOf(greeting, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	s, err := SnapshotOf(zeroGreeting(t), time.Now())
	if err != nil {
		t.Fatalf("a greeting with the entry at 000000 reads: %v", err)
	}
	for _, rf := range s.Devices() {
		if rf == cube.ZeroAddress {
			t.Fatalf("000000 among the devices: %v", s.Devices())
		}
	}
	if len(s.Devices()) != len(plain.Devices()) {
		t.Fatalf("devices %v, without the entry %v", s.Devices(), plain.Devices())
	}
	var cLine, lLine string
	for _, m := range s.Lines() {
		if m.Type == 'C' && strings.HasPrefix(m.Data, "000000,") {
			cLine = m.String()
		}
		if m.Type == 'L' {
			lLine = m.Data
		}
	}
	if want := zeroConfig(t).String(); cLine != want {
		t.Fatalf("the C line at 000000 not repeated as received:\n got %q\nwant %q", cLine, want)
	}
	raw, _ := base64.StdEncoding.DecodeString(lLine)
	if !strings.HasSuffix(string(raw), string(zeroEntry)) {
		t.Fatalf("the L line without the entry at 000000: % x", raw)
	}
	again, err := SnapshotOf(s.Lines(), time.Now())
	if err != nil {
		t.Fatalf("the lines read back: %v", err)
	}
	if a, b := len(s.Lines()), len(again.Lines()); a != b {
		t.Fatalf("%d lines, read back %d", a, b)
	}
	s.beginGreeting()
	for _, m := range greeting {
		if err := s.Apply(m, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	for _, m := range s.Lines() {
		if strings.HasPrefix(m.Data, "000000,") {
			t.Fatalf("the kept line outlives a greeting without it: %s", m)
		}
	}
}

// A greeting with the entry at 000000 is logged once, at Warn: the line
// that cannot be read, kept, and the entry, not shown.
func TestClientWarnsOfZeroEntry(t *testing.T) {
	t.Parallel()
	srv := &fakecube.Server{Greeting: zeroGreeting(t)}
	addr, err := srv.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { srv.Close() })
	logger, logs := testkit.LogWatch(slog.LevelDebug)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, Logger: logger})
	go c.Run(ctx)
	kept := testkit.MsgAt(slog.LevelWarn, "cube: a line it sent cannot be read; kept as received for the proxy and backups")
	entry := testkit.MsgAt(slog.LevelWarn, "cube: its device list has an entry at radio address 000000; it is no device, not shown and sent nothing")
	// Within, not Await: where the entry's warning does not come, the
	// check below shows both warnings as they are.
	testkit.Within(testkit.Wait, logs.Seen(0, entry))
	if k, e := logs.Since(0, kept), logs.Since(0, entry); len(k) != 1 || len(e) != 1 {
		t.Fatalf("warnings: kept %q, entry %q", k, e)
	}
	for _, rf := range c.Snapshot().Devices() {
		if rf == cube.ZeroAddress {
			t.Fatal("000000 among the client's devices")
		}
	}
}

// The two warnings of the lines at 000000 come once while greetings
// repeat them, and at Debug after, so that a Cube re-read every 30
// minutes does not warn of the same lines 96 times a day; a greeting
// without them forgets them, and the next with them warns again.
func TestClientWarnsOfZeroEntryOnce(t *testing.T) {
	t.Parallel()
	plain, err := fakecube.LoadGreeting(fixture)
	if err != nil {
		t.Fatal(err)
	}
	zero := zeroGreeting(t)
	srv := &fakecube.Server{Greeting: zero}
	addr, err := srv.Start("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { srv.Close() })
	logger, logs := testkit.LogWatch(slog.LevelDebug)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, Logger: logger})
	go c.Run(ctx)
	select {
	case <-c.Ready():
	case <-time.After(testkit.Wait):
		t.Fatal("no first greeting")
	}
	// counts gives how many of the two warnings were logged from the
	// cursor on, at Warn and at Debug: fold logs them before a
	// greeting's end lets Ready or Reconnect return.
	counts := func(from testkit.Cursor) (warn, debug int) {
		for _, msg := range []string{
			"cube: a line it sent cannot be read; kept as received for the proxy and backups",
			"cube: its device list has an entry at radio address 000000; it is no device, not shown and sent nothing",
		} {
			warn += logs.Count(from, testkit.MsgAt(slog.LevelWarn, msg))
			debug += logs.Count(from, testkit.MsgAt(slog.LevelDebug, msg))
		}
		return warn, debug
	}
	if w, d := counts(0); w != 2 || d != 0 {
		t.Fatalf("first greeting: %d at Warn, %d at Debug; want 2 and 0", w, d)
	}
	for _, step := range []struct {
		name        string
		greeting    []cube.Message
		warn, debug int
	}{
		{"the same greeting again", zero, 0, 2},
		{"a greeting without them", plain, 0, 0},
		{"a greeting with them again", zero, 2, 0},
	} {
		srv.SetGreeting(step.greeting)
		from := logs.Mark()
		if err := c.Reconnect(ctx); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if w, d := counts(from); w != step.warn || d != step.debug {
			t.Fatalf("%s: %d at Warn, %d at Debug; want %d and %d", step.name, w, d, step.warn, step.debug)
		}
	}
}

// The client sends nothing to 000000 as a device, whoever asks: the
// deletion that would make the Cube send a factory reset there is
// refused before it is written.
func TestClientRefusesZero(t *testing.T) {
	t.Parallel()
	srv, addr := startFake(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr})
	go c.Run(ctx)
	testkit.Eventually(t, "first greeting", c.isConnected)
	if _, err := c.Send(ctx, cube.CmdDeleteDevices(true, cube.ZeroAddress)); !errors.Is(err, cube.ErrZeroAddress) {
		t.Fatalf("t: to 000000: %v, want ErrZeroAddress", err)
	}
	// The f: sent after it is the end: a line written before it on the
	// connection reached the Cube before the f: was answered.
	if _, err := c.Send(ctx, cube.CmdGetNTP); err != nil {
		t.Fatal(err)
	}
	cubewatch.Lines(srv).HasNot(t, 0, "a t: line", cubewatch.Type('t'))
}
