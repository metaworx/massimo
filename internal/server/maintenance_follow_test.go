// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// quickMaintenance is the tests' tick of the maintenance mode.
const quickMaintenance = 10 * time.Millisecond

// wantDropped reads a proxy client to the end the proxy makes of it.
func wantDropped(t *testing.T, r *cube.Reader) {
	t.Helper()
	for {
		if _, err := r.Read(); err != nil {
			if errors.Is(err, os.ErrDeadlineExceeded) {
				t.Fatal("the proxy client was not dropped")
			}
			return
		}
	}
}

// discoveryAnswers counts the answers to a search sent to addr.
func discoveryAnswers(t *testing.T, addr string) int {
	t.Helper()
	to, err := net.ResolveUDPAddr("udp4", addr)
	if err != nil {
		t.Fatal(err)
	}
	found, err := cubelan.Search(t.Context(), testkit.ListenPacket(t), cubelan.SearchOptions{Targets: []*net.UDPAddr{to},
		Wait: testkit.Scale(200 * time.Millisecond), LateWait: time.Millisecond, MAC: func(net.IP) string { return "" }})
	if err != nil {
		t.Fatal(err)
	}
	return len(found)
}

// discoverySilent asks several times whether nothing answers at addr, so
// that one answer lost does not pass for silence.
func discoverySilent(t *testing.T, addr string) bool {
	t.Helper()
	for range 5 {
		if discoveryAnswers(t, addr) != 0 {
			return false
		}
	}
	return true
}

// proxiesShutNow reads proxiesShut under its lock.
func proxiesShutNow(s *Server) bool {
	s.proxyMu.Lock()
	defer s.proxyMu.Unlock()
	return s.proxiesShut
}

// maintenanceEnds ends the mode as the command line does.
func maintenanceEnds(t *testing.T, st *store.Store) {
	t.Helper()
	if _, _, err := st.ClearMaintenance(t.Context()); err != nil {
		t.Fatal(err)
	}
}

// The mode drops the proxies' clients, closes their ports and their
// discovery replies, and leaves the server's own connection to the Cube,
// which goes on polling; all of it is back once the mode is off.
func TestMaintenanceClosesTheProxies(t *testing.T) {
	t.Parallel()
	ports := &testkit.Ports{}
	addr := ports.Keep(t)
	discovery := testkit.FreeUDPAddr(t)
	r := startServer(t, stored(), withOptions(Options{maintenanceEvery: quickMaintenance, PollInterval: 20 * time.Millisecond,
		DiscoveryAddr: discovery, DiscoveryTargets: []string{testkit.ListenPacket(t).LocalAddr().String()},
		Proxy: []ProxyListener{{Addr: addr, Discovery: true}}}), listenOn(ports))
	_, dropped := proxyClient(t, addr)
	testkit.Eventually(t, "a discovery answer", func() bool { return discoveryAnswers(t, discovery) == 1 })
	mark, conns := r.lines.Mark(), r.fc.Connections()

	maintenanceOn(t, r.st, "")
	wantDropped(t, dropped)
	testkit.Eventually(t, "the listener closed", func() bool { return ports.Closed(t, addr) })
	testkit.Eventually(t, "discovery silent", func() bool { return discoverySilent(t, discovery) })
	if l := cubeListening(t, r.s); len(l) != 0 {
		t.Errorf("listening while on: %v", l)
	}
	after := r.lines.Mark()
	r.lines.AwaitN(t, after, "polls while the mode is on", 2, cubewatch.Type('l'))

	maintenanceEnds(t, r.st)
	testkit.Eventually(t, "the proxy back", func() bool { return len(cubeListening(t, r.s)) == 1 })
	proxyClient(t, addr)
	testkit.Eventually(t, "discovery back", func() bool { return discoveryAnswers(t, discovery) == 1 })
	r.lines.HasNot(t, mark, "a q: to the Cube", cubewatch.Type('q'))
	if n := r.fc.Connections(); n != conns {
		t.Errorf("connections to the Cube: %d, then %d: the server reconnected", conns, n)
	}
}

// The event streams end at the switch but for a maintenance key's
// session's, which opens with a ticket too; with -proxies keep the proxies
// and their clients stay.
func TestMaintenanceStreamsAndKeptProxies(t *testing.T) {
	t.Parallel()
	ports := &testkit.Ports{}
	addr := ports.Keep(t)
	o := storeOptions(t, t.TempDir(), "")
	o.maintenanceEvery, o.Proxy = quickMaintenance, []ProxyListener{{Addr: addr}}
	r := startServer(t, withOptions(o), listenOn(ports))
	ts, st := r.ts, r.s.opts.Store
	key := userToken(t, st, "anna", store.RoleOwner)
	r.keepAliveByTest() // no stream ends at a keep-alive of its own
	client, lines := proxyClient(t, addr)
	before := openStream(t, ts, key)
	byTicket := openTicketStream(t, ts, ticketFor(t, ts, key, "KEQ0000100"))
	resp, all := testkit.Request(t, ts.URL, "GET", "/api/v1/events", key, "", testkit.OpenBody())
	if resp.StatusCode != 200 {
		t.Fatalf("the stream of all Cubes: %d %s", resp.StatusCode, all)
	}
	allStream := testkit.StreamWatch(t, resp.Body)
	early := ticketFor(t, ts, key, "KEQ0000100")

	anna, _, err := st.User(t.Context(), "anna")
	if err != nil {
		t.Fatal(err)
	}
	mode := store.Maintenance{Since: time.Now(), By: store.RemoteCLI, KeepProxies: true, User: anna.UUID, KeyHash: store.HashToken(theMaintenanceKey)}
	if _, err := st.SetMaintenance(t.Context(), mode); err != nil {
		t.Fatal(err)
	}
	for what, w := range map[string]eventStream{"by key": before, "by ticket": byTicket, "of all Cubes": allStream} {
		testkit.Eventually(t, "the end of the stream "+what, w.Ended)
	}
	for _, path := range []string{"/api/v1/cubes/KEQ0000100/events?ticket=" + early, "/api/v1/events"} {
		status, body := callAPI(t, ts, "GET", path, "", "")
		wantShut(t, path, status, body)
	}

	_, session, _ := enterMaintenance(t, ts, theMaintenanceKey)
	held := openStream(t, ts, session)
	ticketed := openTicketStream(t, ts, ticketFor(t, ts, session, "KEQ0000100"))
	r.keepAlive("in the mode", []eventStream{held, ticketed}, nil)

	// -proxies keep: the tick that ended the streams left the proxy
	if ports.Closed(t, addr) {
		t.Error("a kept proxy was closed")
	}
	client.Write([]byte("l:\r\n"))
	if m, err := lines.Read(); err != nil || m.Type != 'L' {
		t.Errorf("the client of a kept proxy: %v %v", m, err)
	}

	// on again, with a new key: the sessions of the one before end
	mode.KeyHash = store.HashToken("another-maintenance-key")
	if _, err := st.SetMaintenance(t.Context(), mode); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "the end of the former key's stream", func() bool { return held.Ended() && ticketed.Ended() })
}

// A server started while the mode is on opens no proxy, and a Cube added
// or re-addressed while it is on gets none, until the mode is off.
func TestMaintenanceStartsNoProxy(t *testing.T) {
	t.Parallel()
	ports := &testkit.Ports{}
	flag, moved, added, removed := ports.Keep(t), ports.Keep(t), ports.Keep(t), ports.Keep(t)
	_, second := cubewatch.Start(t, cubewatch.WithGreeting(recorded(t)))
	_, third := cubewatch.Start(t, cubewatch.WithGreeting(recorded(t)))
	r := startServer(t, stored(), withOptions(Options{maintenanceEvery: quickMaintenance, Proxy: []ProxyListener{{Addr: flag}}}), listenOn(ports),
		beforeRun(func(s *Server) { maintenanceOn(t, s.opts.Store, "") }))
	if n := ports.Listens(flag); n != 0 {
		t.Fatalf("%d listens at the start with the mode on", n)
	}
	// The settings file's key would do this from the box; the handlers'
	// own steps are what the API runs for it.
	rt := r.s.runtimes()[0]
	rt.setConfig(func(c *CubeConfig) { c.ProxyAddress = moved })
	r.s.stopProxies(rt)
	r.s.startCubeProxy(rt)
	if _, err := r.s.addCube(store.Cube{Serial: "KEQ0000200", Address: second, ProxyAddress: added}); err != nil {
		t.Fatal(err)
	}
	gone, err := r.s.addCube(store.Cube{Serial: "KEQ0000300", Address: third, ProxyAddress: removed})
	if err != nil {
		t.Fatal(err)
	}
	r.s.removeCube(gone)
	if n := ports.Listens(moved) + ports.Listens(added) + ports.Listens(removed); n != 0 {
		t.Fatalf("%d listens of an address change or an added Cube with the mode on", n)
	}

	maintenanceEnds(t, r.st)
	for _, addr := range []string{moved, added} {
		greetingAt(t, addr)
	}
	if n := ports.Listens(flag); n != 0 {
		t.Errorf("the address before the change: %d listens", n)
	}
	// The tick that opened the two has passed over the removed one.
	if n := ports.Listens(removed); n != 0 {
		t.Errorf("a Cube removed in the mode: %d listens", n)
	}
}

// A listener of -proxy opens once a server started in the mode leaves it;
// -proxy off leaves none to open, whatever address a Cube is given.
func TestMaintenanceOffAndTheProxyFlag(t *testing.T) {
	t.Parallel()
	ports := &testkit.Ports{}
	flag := ports.Keep(t)
	for _, proxies := range [][]ProxyListener{{{Addr: flag}}, nil} {
		r := startServer(t, stored(), withOptions(Options{maintenanceEvery: quickMaintenance, ProxyFixed: true, Proxy: proxies}), listenOn(ports),
			beforeRun(func(s *Server) { maintenanceOn(t, s.opts.Store, "") }))
		moved := ports.Keep(t)
		readdress := func() {
			rt := r.s.runtimes()[0]
			rt.setConfig(func(c *CubeConfig) { c.ProxyAddress = moved })
			r.s.stopProxies(rt)
			r.s.startCubeProxy(rt)
		}
		if proxies == nil {
			readdress()
		}
		maintenanceEnds(t, r.st)
		if proxies != nil {
			greetingAt(t, flag)
		} else {
			testkit.Eventually(t, "the tick to see the mode off", func() bool { return !proxiesShutNow(r.s) })
			readdress()
			if n := ports.Listens(moved); n != 0 {
				t.Errorf("-proxy off: %d listens of an address change", n)
			}
			r.s.proxyMu.Lock()
			if len(r.s.proxies) != 0 {
				t.Errorf("-proxy off: %d listeners", len(r.s.proxies))
			}
			r.s.proxyMu.Unlock()
		}
		r.stop()
	}
}

// A setting that cannot be read changes nothing at a tick; one that is no
// mode closes the proxies, as the mode counts as on.
func TestMaintenanceFollowsAnUnreadableSetting(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	seen := maintenanceSeen{}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	r.s.followMaintenance(ctx, &seen)
	if shut := proxiesShutNow(r.s); !seen.unread || shut {
		t.Errorf("a read that failed: %+v, shut %v", seen, shut)
	}
	if err := r.st.SetSetting(t.Context(), store.MaintenanceKey, "no mode"); err != nil {
		t.Fatal(err)
	}
	r.s.followMaintenance(t.Context(), &seen)
	r.s.proxyMu.Lock()
	defer r.s.proxyMu.Unlock()
	if !seen.on || !r.s.proxiesShut {
		t.Errorf("a value that is no mode: %+v, shut %v", seen, r.s.proxiesShut)
	}
}

// A store that cannot be read at the start keeps the proxies shut, and
// the log says once that the mode is not read, not that it is on.
func TestMaintenanceUnreadAtTheStart(t *testing.T) {
	t.Parallel()
	log, logs := testkit.LogWatch(slog.LevelDebug)
	r := startServer(t, stored(), withOptions(Options{Logger: log}))
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	mark := logs.Mark()
	seen := r.s.startMaintenance(ctx)
	if r.s.startProxy(ProxyListener{Serial: "KEQ0000100", Addr: "127.0.0.1:0"}) {
		t.Fatal("a listener started with the mode not read")
	}
	r.s.followMaintenance(ctx, &seen)
	said := func(msg string) int {
		return logs.Count(mark, func(rec testkit.Record) bool { return rec.Msg == msg })
	}
	if n := said("maintenance mode not read; the proxies stay shut until it can be"); n != 1 {
		t.Errorf("%d lines at the start", n)
	}
	if n := said("maintenance mode not read; the proxies stay as they are"); n != 0 {
		t.Errorf("%d lines of the ticks after", n)
	}
	if said("proxy listener not started: maintenance mode not read") != 1 || said("proxy listener not started: maintenance mode") != 0 {
		t.Error("the listener's line does not say that the mode is not read")
	}
}

// A write a proxy client began before the switch is recorded with the
// Cube's answer, not as dropped.
func TestMaintenanceRecordsTheWriteUnderWay(t *testing.T) {
	t.Parallel()
	ports := &testkit.Ports{}
	addr := ports.Keep(t)
	r := startServer(t, stored(), withOptions(Options{maintenanceEvery: quickMaintenance, Proxy: []ProxyListener{{Addr: addr}}}), listenOn(ports))
	var answer testkit.Gate
	release := answer.Hold()
	t.Cleanup(release)
	r.fc.OnReceive(func(m cube.Message) {
		if m.Type == 's' {
			answer.Pass()
		}
	})
	conn, lines := proxyClient(t, addr)
	m, err := cube.CmdSetTemperature(cube.Target{RFAddress: 0x0a010d}, 21, cube.ModeManual, cube.Until{})
	if err != nil {
		t.Fatal(err)
	}
	sent := logMark(t, r.ts)
	if _, err := conn.Write([]byte(m.Wire())); err != nil {
		t.Fatal(err)
	}
	answer.Held(t, "the write at the Cube")
	maintenanceOn(t, r.st, "")
	wantDropped(t, lines)
	testkit.Eventually(t, "the listener closed", func() bool { return ports.Closed(t, addr) })
	release()
	maintenanceEnds(t, r.st)
	testkit.Eventually(t, "the server out of the mode", func() bool { return !proxiesShutNow(r.s) })
	step, _ := logAfter(t, sent, "the write's step", func(e event) bool {
		return e.Source == "queue" && logLine("command", "")(e) && e.Summary["state"] == store.StateAcknowledged
	})
	var c store.Command
	testkit.Eventually(t, "the command finished", func() bool {
		c, _, _ = r.st.Command(t.Context(), step.Command)
		return store.Final(c.State)
	})
	if c.Action != "proxy.radio" || c.State != store.StateAcknowledged {
		t.Errorf("the write under way at the switch: %s %s %s", c.Action, c.State, c.Result)
	}
}
