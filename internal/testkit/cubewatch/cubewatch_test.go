// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cubewatch

import (
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
)

// client is a raw connection to a fake Cube that has read its greeting.
type client struct {
	t    *testing.T
	conn net.Conn
	r    *cube.Reader
}

// dial connects to the fake at addr and reads its greeting.
func dial(t *testing.T, addr string) *client {
	t.Helper()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	conn.SetDeadline(time.Now().Add(testkit.Scale(testkit.Wait)))
	c := &client{t: t, conn: conn, r: cube.NewReader(conn)}
	for m := c.read(); m.Type != 'L'; m = c.read() {
	}
	return c
}

func (c *client) read() cube.Message {
	c.t.Helper()
	m, err := c.r.Read()
	if err != nil {
		c.t.Fatal(err)
	}
	return m
}

// send writes m and reads the fake's answer.
func (c *client) send(m cube.Message) cube.Message {
	c.t.Helper()
	if _, err := c.conn.Write([]byte(m.Wire())); err != nil {
		c.t.Fatal(err)
	}
	return c.read()
}

// The watch holds the lines received before it was made and each after,
// as Received does, so that its cursor is an index into Received too;
// the filters pick the lines by type.
func TestLines(t *testing.T) {
	fc, addr := Start(t)
	c := dial(t, addr)
	c.send(cube.CmdList)
	w := Lines(fc)
	m := w.Mark()
	if m != 1 {
		t.Fatalf("mark %d after one line", m)
	}
	c.send(cube.Message{Type: 'c', Data: "0a0101"})
	c.send(cube.CmdList)
	c.send(cube.Message{Type: 'f'})
	set, err := cube.CmdSetTemperature(cube.Target{RFAddress: 0x0a0101, RoomID: 1, Room: true}, 21, cube.ModeManual, cube.Until{})
	if err != nil {
		t.Fatal(err)
	}
	c.send(set)
	if got, next := w.Await(t, m, "the s: line", Type('s')); got.String() != set.String() || next != 5 {
		t.Fatalf("got %s, next %d", got, next)
	}
	if got := Strings(w.Since(0, nil)); !slices.Equal(got, Strings(fc.Received())) {
		t.Fatalf("the watch %q, Received %q", got, Strings(fc.Received()))
	}
	if got := Strings(w.Since(m, Except('l'))); !slices.Equal(got, []string{"c:0a0101", "f:", set.String()}) {
		t.Errorf("without the polls: %q", got)
	}
	if got := Strings(w.Since(m, Except('l', 'f'))); !slices.Equal(got, []string{"c:0a0101", set.String()}) {
		t.Errorf("without the polls and NTP reads: %q", got)
	}
	if n := w.Count(0, Type('l', 'f')); n != 3 {
		t.Errorf("%d polls and NTP reads, want 3", n)
	}
	// Two watches of one fake both get every line.
	w2 := Lines(fc)
	c.send(cube.CmdList)
	w.Await(t, 5, "the last poll", Type('l'))
	w2.Await(t, 5, "the last poll", Type('l'))
}

// A failure shows the lines as the Cube received them.
func TestLinesFailureShowsTheLines(t *testing.T) {
	fc, addr := Start(t)
	w := Lines(fc)
	c := dial(t, addr)
	c.send(cube.CmdList)
	w.Await(t, 0, "the poll", Type('l'))
	failed := testkit.FailureOf(t, func(tb testing.TB) {
		w.Await(tb, 0, "an s: line", Type('s'), testkit.For(time.Millisecond))
	})
	if !strings.HasSuffix(failed, "waiting for an s: line; 1 since the mark:\n\t1 l:") {
		t.Errorf("failure %q", failed)
	}
}

// Start serves the recorded greeting at the address it returns, Strings
// words lines as the Cube received them, and WithFlags changes the state
// byte of one device's entry and leaves the lines it was given.
func TestStartAndHelpers(t *testing.T) {
	t.Parallel()
	g := Greeting(t)
	fc, addr := Start(t, SingleClient(time.Minute))
	if !fc.SingleClient || dial(t, addr) == nil {
		t.Fatal("no single-client fake")
	}
	if got := Strings(nil); got != nil {
		t.Fatalf("strings of no lines: %#v", got)
	}
	changed := WithFlags(t, g, 0x0a010d, func(b byte) byte { return b ^ 0xff })
	if len(changed) != len(g) || slices.Equal(Strings(changed), Strings(g)) {
		t.Fatal("WithFlags changed nothing, or the lines' count")
	}
	if !slices.Equal(Strings(g), Strings(Greeting(t))) {
		t.Fatal("WithFlags changed the lines it was given")
	}
}
