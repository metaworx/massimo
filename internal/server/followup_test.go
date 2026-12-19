// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/base64"
	"fmt"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// withEco returns rf's C line from the greeting with another eco
// temperature, as the Cube reports it once the device took the write.
func withEco(t *testing.T, greeting []cube.Message, rf cube.RFAddress, eco float64) cube.Message {
	t.Helper()
	for _, g := range greeting {
		if g.Type == 'C' && strings.HasPrefix(g.Data, rf.String()+",") {
			raw, err := base64.StdEncoding.DecodeString(g.Data[7:])
			if err != nil {
				t.Fatal(err)
			}
			raw[0x13] = byte(eco * 2)
			return cube.Message{Type: 'C', Data: rf.String() + "," + base64.StdEncoding.EncodeToString(raw)}
		}
	}
	t.Fatalf("no C line for %s", rf)
	return cube.Message{}
}

// takeConfig gives fc the C line changed, as the device took it: the
// fake answers c: with it, and greets a later connection with greeting,
// the one it started with, with changed in place of the device's line,
// as the Cube's greeting carries what its devices took. A greeting that
// still had the old line would undo it at the follow-up's budget
// reconnect.
func takeConfig(t *testing.T, fc *fakecube.Server, greeting []cube.Message, changed cube.Message) {
	t.Helper()
	rf, _, _ := strings.Cut(changed.Data, ",")
	g := slices.Clone(greeting)
	for i, m := range g {
		if m.Type == 'C' && strings.HasPrefix(m.Data, rf+",") {
			g[i] = changed
		}
	}
	fc.SetGreeting(g)
	fc.SetConfig(changed)
}

func TestFollowUpAfterAWrite(t *testing.T) {
	t.Parallel()
	// The start has the greeting through the pump: its configuration is
	// what the new one's config line is measured against.
	r := startServer(t, withOptions(Options{RefreshInterval: time.Hour,
		FollowUpDelays:       []time.Duration{40 * time.Millisecond, 40 * time.Millisecond, 40 * time.Millisecond, 40 * time.Millisecond, 40 * time.Millisecond},
		FollowUpReconnectGap: time.Millisecond}))
	fc, ts, s := r.fc, r.ts, r.s
	const base = "/api/v1/cubes/KEQ0000100"
	eco := func() any {
		_, d := do(t, ts, "GET", base+"/devices/0a010a", "")
		th, _ := d["thermostat"].(map[string]any)
		return th["eco_temp"]
	}
	if e := eco(); e != float64(15) {
		t.Fatalf("eco before %v", e)
	}
	if code, out := do(t, ts, "PUT", base+"/devices/0a010a/config", `{"eco_temp":17}`); code != 200 {
		t.Fatalf("write %d %v", code, out)
	}
	// The immediate re-read still sees the old line; the Cube changes it
	// a little later, and the follow-up picks that up.
	if e := eco(); e != float64(15) {
		t.Fatalf("eco right after the write %v", e)
	}
	lines := cubewatch.Lines(fc)
	takeConfig(t, fc, recorded(t), withEco(t, recorded(t), 0x0a010a, 17))
	testkit.Eventually(t, "the new eco temperature", func() bool { return eco() == float64(17) })
	// The re-read that brought the new line has its answer: any c: for
	// 0a010a from now on is one more.
	changed := lines.Mark()
	// The fake's S reply left one radiogram pending (49 of 50 slots
	// free), so the follow-up reconnects for a fresh H line, once it
	// follows no device any more.
	testkit.Eventually(t, "the budget reconnect", func() bool { return fc.Connections() == 2 })
	pumpSync(t, s) // the new configuration's line, which the API showed before
	var evs []event
	getJSON(t, ts, "", base+"/log", &evs)
	config := false
	for _, e := range evs {
		config = config || (e.Kind == "config" && e.Device == "0a010a")
	}
	if !config {
		t.Fatal("no config event for the device")
	}
	// The re-reads stop once the line changed: no c: for 0a010a after it,
	// up to the reconnect, which ends the follow-up.
	lines.HasNot(t, changed, "a re-read of 0a010a after its new line", lineIs("c:0a010a"))
}

func TestFollowUpGivesUpAndRespectsTheRefreshSwitch(t *testing.T) {
	t.Parallel()
	// No RefreshInterval: no reconnects for the budget.
	r := startServer(t, withLog(nil), withOptions(Options{FollowUpDelays: []time.Duration{20 * time.Millisecond, 20 * time.Millisecond}, FollowUpReconnectGap: time.Millisecond}))
	fc, ts, rt, lines, logs := r.fc, r.ts, r.rt, r.lines, r.log
	if code, _ := do(t, ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/0a010a/config", `{"eco_temp":17}`); code != 200 {
		t.Fatal(code)
	}
	// One re-read right after the write, then one per follow-up delay,
	// the last of which gives the device up: the write is unconfirmed.
	logs.Await(t, 0, "the follow-up given up", testkit.Msg("write not shown by its devices in time", "kind", "unconfirmed", "device", "0a010a"))
	if cs := lines.Count(0, lineIs("c:0a010a")); cs != 3 {
		t.Fatalf("%d re-reads, want 3", cs)
	}
	// No reconnect for the budget with the refresh switched off. The
	// follow-up runs its steps one after the other, and the step that
	// gave up would reconnect before it ends, waiting for the new
	// greeting: the re-read of a write followed after it comes later.
	next := lines.Mark()
	rt.afterWrite(0x0a010a)
	lines.Await(t, next, "the next follow-up's re-read", lineIs("c:0a010a"))
	if n := fc.Connections(); n != 1 {
		t.Fatalf("%d connections, want 1: a reconnect for the budget", n)
	}
}

// proxyClient connects to a proxy and reads its greeting.
func proxyClient(t *testing.T, addr string) (net.Conn, *cube.Reader) {
	t.Helper()
	var conn net.Conn
	testkit.Eventually(t, "the proxy", func() bool {
		var err error
		conn, err = net.DialTimeout("tcp", addr, time.Second)
		return err == nil
	})
	t.Cleanup(func() { conn.Close() })
	conn.SetDeadline(time.Now().Add(testkit.Scale(10 * time.Second)))
	r := cube.NewReader(conn)
	for {
		m, err := r.Read()
		if err != nil {
			t.Fatal(err)
		}
		if m.Type == 'L' {
			return conn, r
		}
	}
}

// proxyWrite sends one s: line through a proxy client and reads the S
// reply.
func proxyWrite(t *testing.T, conn net.Conn, r *cube.Reader, data string) {
	t.Helper()
	conn.Write([]byte("s:" + data + "\r\n"))
	// The reply is the next line: the original software reads it so,
	// and anything the proxy sent unasked would be taken for it.
	if m, err := r.Read(); err != nil || m.Type != 'S' {
		t.Fatalf("s:%s answered %v %v", data, m, err)
	}
}

// A write that a client of the LAN proxy sends is followed up as the
// API's own: a configuration write has the device's C line re-read until
// it shows what was written, then the budget reconnect; a setpoint gets
// the budget reconnect only.
func TestFollowUpAfterAProxyClientsWrite(t *testing.T) {
	t.Parallel()
	ports := &testkit.Ports{}
	proxyAddr := ports.Hold(t)
	rg := startServer(t, withLog(nil), withOptions(Options{RefreshInterval: time.Hour,
		FollowUpDelays:       []time.Duration{40 * time.Millisecond, 40 * time.Millisecond, 40 * time.Millisecond, 40 * time.Millisecond, 40 * time.Millisecond},
		FollowUpReconnectGap: time.Millisecond, Proxy: []ProxyListener{{Addr: proxyAddr}}}), listenOn(ports))
	fc, ts, logs := rg.fc, rg.ts, rg.log
	received := cubewatch.Lines(fc)
	sent := func() (rereads, others int) {
		return received.Count(0, lineIs("c:0a010a")), received.Count(0, func(m cube.Message) bool { return m.Type == 'c' && m.String() != "c:0a010a" })
	}

	// A 0x11 (preset temperatures) to 0a010a, as the original software
	// sends it, with eco 17 and the device's other presets.
	changed := withEco(t, recorded(t), 0x0a010a, 17)
	cfg, err := cube.ParseConfig(changed.Data)
	if err != nil {
		t.Fatal(err)
	}
	th := cfg.Thermostat
	m, err := cube.CmdSetTemperatures(cube.Target{RFAddress: 0x0a010a}, cube.TemperatureSettings{Comfort: th.ComfortTemp, Eco: th.EcoTemp,
		Max: th.MaxSetpoint, Min: th.MinSetpoint, Offset: th.TempOffset, WindowOpen: th.WindowOpenTemp, WindowOpenMinutes: th.WindowOpenMins})
	if err != nil {
		t.Fatal(err)
	}
	conn, r := proxyClient(t, proxyAddr)
	proxyWrite(t, conn, r, m.Data)
	received.Await(t, 0, "a re-read", lineIs("c:0a010a"))
	took := logs.Mark()
	takeConfig(t, fc, recorded(t), changed)
	logs.Await(t, took, "the device's new configuration", testkit.Msg("device configuration taken over by the device"))
	_, d := do(t, ts, "GET", "/api/v1/cubes/KEQ0000100/devices/0a010a", "")
	if th, _ := d["thermostat"].(map[string]any); th["eco_temp"] != float64(17) {
		t.Fatalf("eco after the follow-up %v", th["eco_temp"])
	}
	// The fake's S reply left one radiogram pending.
	testkit.Eventually(t, "the budget reconnect", func() bool { return fc.Connections() == 2 })
	logs.Await(t, 0, "the budget refresh logged", testkit.Msg("budget refreshed after writes"))
	// The follow-up ended with the budget refresh: no line is re-read from
	// here to the second budget reconnect, which the setpoint's write brings.
	from := received.Mark()
	before, others := sent()
	if before > 5 || others != 0 {
		t.Fatalf("%d re-reads of the device, %d of others", before, others)
	}

	// A room setpoint re-reads nothing, but wants the budget again.
	conn, r = proxyClient(t, proxyAddr)
	proxyWrite(t, conn, r, "AARAAAAACgENBgA=")
	received.Never(t, from, "a re-read between the budget refresh and the second budget reconnect", cubewatch.Type('c'),
		func() bool { return fc.Connections() == 3 })
	if after, others := sent(); after != before || others != 0 {
		t.Fatalf("a setpoint re-read: %d re-reads of the device (%d before), %d of others", after, before, others)
	}
}

// A write that arrives while its device's C line is re-read for an older
// write keeps all its own re-reads: the re-read on its way counts for the
// older write alone, and the newer write's expectation is not judged as
// at the older write's last re-read (AP SteadyTests v1.13, Block 59,
// D62-B). The fake's silence holds the re-read's answer; the newer write
// is a 0x11 a client of the LAN proxy sent, followed as the proxy follows
// it (proxyWrote). The fake never takes it, so its follow-up ends
// unconfirmed after its own re-reads, each of them, and only then.
func TestFollowUpOfAWriteDuringAReread(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 2} {
		t.Run(fmt.Sprintf("%d re-reads", n), func(t *testing.T) {
			t.Parallel()
			r := startServer(t, withLog(nil), withOptions(Options{FollowUpDelays: slices.Repeat([]time.Duration{20 * time.Millisecond}, n),
				FollowUpReconnectGap: time.Millisecond}))
			fc, rt, lines, logs := r.fc, r.rt, r.lines, r.log
			changed := withEco(t, recorded(t), 0x0a010a, 17)
			cfg, err := cube.ParseConfig(changed.Data)
			if err != nil {
				t.Fatal(err)
			}
			th := cfg.Thermostat
			m, err := cube.CmdSetTemperatures(cube.Target{RFAddress: 0x0a010a}, cube.TemperatureSettings{Comfort: th.ComfortTemp, Eco: th.EcoTemp,
				Max: th.MaxSetpoint, Min: th.MinSetpoint, Offset: th.TempOffset, WindowOpen: th.WindowOpenTemp, WindowOpenMinutes: th.WindowOpenMins})
			if err != nil {
				t.Fatal(err)
			}
			newer, err := cube.ParseRadioCommand(m.Data)
			if err != nil {
				t.Fatal(err)
			}

			// The older write, one whose C line is followed until it
			// changes; its first re-read is held.
			from := lines.Mark()
			fc.SetSilent(true)
			rt.afterWrite(0x0a010a)
			lines.Await(t, from, "the older write's re-read", lineIs("c:0a010a"))
			rt.proxyWrote(newer)
			held := lines.Mark()
			fc.SetSilent(false)

			logs.Await(t, 0, "the newer write not confirmed", testkit.Msg("write not shown by its devices in time", "kind", "unconfirmed", "device", "0a010a"))
			if got := lines.Count(held, lineIs("c:0a010a")); got != n {
				t.Fatalf("the newer write not confirmed after %d re-reads of its own, want %d", got, n)
			}
		})
	}
}
