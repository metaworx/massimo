// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package proxy

import (
	"net"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// A Massimo queue whose Cube is a Massimo proxy keeps to the proxy's
// rate, so that none of its radio commands is discarded. The commands
// past the burst wait two seconds each.
func TestQueueBehindTheProxyIsNotCutOff(t *testing.T) {
	t.Parallel()
	_, p, _, ctx := setup(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go p.ServeTCP(ctx, ln)
	c := cubelan.New(cubelan.Options{Addr: ln.Addr().String()})
	go c.Run(ctx)
	testkit.Ready(t, c)
	q := engine.NewQueue(c, engine.Options{Gap: time.Millisecond})
	go q.Run(ctx)
	m, err := cube.CmdSetTemperature(cube.Target{RFAddress: 0x0a0202, RoomID: 2, Room: true}, 18, cube.ModeManual, cube.Until{})
	if err != nil {
		t.Fatal(err)
	}
	for i := range engine.RadioBurst + 3 {
		if res := q.Enqueue(engine.Command{Target: 0x0a0202, Lines: []cube.Message{m}}).Wait(ctx); res.Err != nil || res.Retried {
			t.Fatalf("command %d: %+v", i+1, res)
		}
	}
}

// A command refused because the settings are locked takes nothing of its
// address's rate: the setpoint after a minute's worth of them passes.
func TestLockedDiscardsTakeNoRate(t *testing.T) {
	t.Parallel()
	_, p, _, ctx := setup(t)
	p.opts.Locked = func() bool { return true }
	l := limitedProxy(t, p, ctx)
	conn, r := greetedClient(t, p, l.ln)
	lock := cube.CmdLockControls(cube.Target{RFAddress: 0x0a0202}, true)
	for range engine.RadioBurst {
		sendLine(t, conn, r, lock)
	}
	setpoint, err := cube.CmdSetTemperature(cube.Target{RFAddress: 0x0a0202, RoomID: 2, Room: true}, 18, cube.ModeManual, cube.Until{})
	if err != nil {
		t.Fatal(err)
	}
	got := sendLine(t, conn, r, setpoint)
	res, err := cube.ParseSendResult(got.Data)
	if err != nil || res.Discarded {
		t.Fatalf("the setpoint: %v %v", got, err)
	}
}

// While the rooms are locked a client's metadata write and deletion are
// answered as taken, its link radiogram as discarded and its pairing is
// not started, nothing of them sent; a setpoint passes.
func TestStructureLockedSendsNothing(t *testing.T) {
	t.Parallel()
	fc, p, _, ctx := setup(t)
	p.opts.StructureLocked = func() bool { return true }
	l := limitedProxy(t, p, ctx)
	conn, r := greetedClient(t, p, l.ln)
	lines := cubewatch.Lines(fc)
	if got := sendLine(t, conn, r, cube.Message{Type: 'm', Data: "00,VgIAAAE="}); got.Type != 'A' {
		t.Errorf("m: answered %v", got)
	}
	if got := sendLine(t, conn, r, cube.CmdDeleteDevices(true, 0x0a0202)); got.Type != 'A' {
		t.Errorf("t: answered %v", got)
	}
	link := cube.CmdLinkPartner(cube.Target{RFAddress: 0x0a0202}, true, 0x0a0203, cube.DeviceRadiatorThermostat)
	got := sendLine(t, conn, r, link)
	if res, err := cube.ParseSendResult(got.Data); err != nil || !res.Discarded {
		t.Errorf("the link: %v %v", got, err)
	}
	// An unlink and the group links too; pairing has no answer to wait for.
	for name, m := range map[string]cube.Message{
		"unlink":  cube.CmdLinkPartner(cube.Target{RFAddress: 0x0a0202}, false, 0x0a0203, cube.DeviceRadiatorThermostat),
		"group":   cube.CmdSetGroup(0x0a0202, 2, false),
		"ungroup": cube.CmdSetGroup(0x0a0202, 2, true),
	} {
		got := sendLine(t, conn, r, m)
		if res, err := cube.ParseSendResult(got.Data); err != nil || !res.Discarded {
			t.Errorf("the %s: %v %v", name, got, err)
		}
	}
	if _, err := conn.Write([]byte(cube.CmdInclusion(time.Minute).String() + "\r\n")); err != nil {
		t.Fatal(err)
	}
	setpoint, err := cube.CmdSetTemperature(cube.Target{RFAddress: 0x0a0202, RoomID: 2, Room: true}, 18, cube.ModeManual, cube.Until{})
	if err != nil {
		t.Fatal(err)
	}
	got = sendLine(t, conn, r, setpoint)
	if res, err := cube.ParseSendResult(got.Data); err != nil || res.Discarded {
		t.Errorf("the setpoint: %v %v", got, err)
	}
	// The clock and portal lines pass.
	for _, m := range []cube.Message{cube.CmdSetPortalURL("http://portal.example"), {Type: 'v', Data: "Q0VUAAAKAAMAAA4QQ0VTVAADAAIAABwg"}} {
		if _, err := conn.Write([]byte(m.String() + "\r\n")); err != nil {
			t.Fatal(err)
		}
		lines.Await(t, 0, "the "+string(m.Type)+": line", cubewatch.Type(m.Type))
	}
	for _, x := range lines.Since(0, cubewatch.Type('m', 't', 's', 'n')) {
		if x.Data != setpoint.Data {
			t.Errorf("sent to the cube: %v", x)
		}
	}
}
