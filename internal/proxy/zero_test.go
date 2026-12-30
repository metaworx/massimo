// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package proxy

import (
	"net"
	"slices"
	"testing"

	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// A client's line that addresses radio address 000000 as a device is
// refused before a command is made of it (AP AlertsStored, D16-B): the
// client gets no reply to it, as before, and its next line's comes next;
// nothing reaches the Cube; the event names the line's letter and no
// device, whatever device it was for, so that the lines of it count as
// one. A room's command that carries 000000 passes.
func TestProxyRefusesTheZeroAddress(t *testing.T) {
	fc, p, _, ctx := setup(t)
	lines, events := cubewatch.Lines(fc), proxyEvents(p)
	var commands []string // on the client's goroutine, read after its F:
	p.opts.Command = func(_ string, m cube.Message, _ cube.RFAddress) (string, any, func(engine.Result)) {
		commands = append(commands, m.String())
		return "", nil, nil
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go p.ServeTCP(ctx, ln)
	conn, r := greetedClient(t, p, ln)
	const device, unknown = cube.RFAddress(0x0a010a), cube.RFAddress(0x0b0001)
	set := func(to cube.Target) cube.Message {
		m, err := cube.CmdSetTemperature(to, 21, cube.ModeManual, cube.Until{})
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	link := func(rf cube.RFAddress, add bool) cube.Message {
		return cube.CmdLinkPartner(cube.Target{RFAddress: rf}, add, cube.ZeroAddress, cube.DeviceWallThermostat)
	}
	for _, c := range []struct {
		name string
		line cube.Message
	}{
		{"a radio command to it", set(cube.Target{RFAddress: cube.ZeroAddress})},
		{"a link of a device to it", link(device, true)},
		{"an unlink of a device from it", link(device, false)},
		{"a link of an address the Cube does not know", link(unknown, true)},
		{"a delete", cube.CmdDeleteDevices(true, device, cube.ZeroAddress)},
		{"an error reset", cube.CmdResetError(device, cube.ZeroAddress)},
		{"a wakeup", cube.CmdWakeup(30, cube.WakeupDevice, cube.ZeroAddress.String())},
	} {
		if cube.CheckZero(c.line) == nil {
			t.Fatalf("%s: CheckZero lets %s pass", c.name, c.line)
		}
		sent, noted := lines.Mark(), events.Mark()
		commands = nil
		if _, err := conn.Write([]byte(c.line.Wire())); err != nil {
			t.Fatal(err)
		}
		passedOn(t, conn, r) // its F: is the next line the client reads
		if got := lines.Since(sent, cubewatch.Except('f', 'l')); len(got) != 0 {
			t.Errorf("%s: the Cube received %v", c.name, got)
		}
		if want := []string{cube.CmdGetNTP.String()}; !slices.Equal(commands, want) {
			t.Errorf("%s: the commands made %q, want %q alone", c.name, commands, want)
		}
		got := events.Since(noted, nil)
		if len(got) != 1 || got[0].Kind != EventCommandRefused || got[0].Remote != conn.LocalAddr().String() ||
			len(got[0].Summary) != 2 || got[0].Summary["line"] != string(c.line.Type) || got[0].Summary["why"] != "zero_address" {
			t.Errorf("%s: the events %+v, want one refusal of %c", c.name, got, c.line.Type)
		}
	}
	room := set(cube.Target{RFAddress: cube.ZeroAddress, RoomID: 2, Room: true})
	mark := lines.Mark()
	if s := sendLine(t, conn, r, room); s.Type != 'S' {
		t.Fatalf("the room's command answered %s", s)
	}
	if got := lines.Since(mark, cubewatch.Type('s')); len(got) != 1 || got[0].String() != room.String() {
		t.Errorf("the room's command: the Cube received %v", got)
	}
}
