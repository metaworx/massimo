// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package proxy

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"log/slog"
	"net"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

func setup(t *testing.T) (*fakecube.Server, *Proxy, *cubelan.Client, context.Context) {
	t.Helper()
	return setupWith(t, nil)
}

// setupWith is setup with the fake Cube changed by mod before it starts.
func setupWith(t *testing.T, mod func(*fakecube.Server)) (*fakecube.Server, *Proxy, *cubelan.Client, context.Context) {
	t.Helper()
	fc, addr := cubewatch.Start(t, func(fc *fakecube.Server) { fc.Duty = 0x19 }, mod)
	ctx, cancel := context.WithCancel(context.Background())
	// A short backoff: a client that lost the fake (Pause) connects
	// again soon after its Resume.
	c := cubelan.New(cubelan.Options{Addr: addr, Backoff: 10 * time.Millisecond})
	go c.Run(ctx)
	testkit.Ready(t, c)
	q := engine.NewQueue(c, engine.Options{Gap: time.Millisecond})
	go q.Run(ctx)
	p := New(Options{Client: c, Queue: q, ReplyTimeout: testkit.Scale(5 * time.Second)})
	t.Cleanup(cancel)
	return fc, p, c, ctx
}

// proxyEvents is the watch of what p tells OnEvent, which it sets.
func proxyEvents(p *Proxy) *testkit.Watch[Event] {
	evs := testkit.NewWatch(func(e Event) string { return e.Kind + " " + e.Remote })
	p.opts.OnEvent = func(e Event) { evs.Add(e) }
	return evs
}

// ofKind returns a match for an event of kind k.
func ofKind(k string) func(Event) bool {
	return func(e Event) bool { return e.Kind == k }
}

// greetedClient dials the proxy listening on ln, reads its greeting
// through L, and waits until p holds the client among its connected
// ones: a client closed with them (watchLost) is one of them by then.
func greetedClient(t *testing.T, p *Proxy, ln net.Listener) (net.Conn, *cube.Reader) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", ln.Addr().String(), testkit.Scale(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	conn.SetDeadline(time.Now().Add(testkit.Scale(testkit.Wait)))
	r := cube.NewReader(conn)
	for readLine(t, r).Type != 'L' {
	}
	testkit.Eventually(t, "the client among the proxy's", func() bool {
		p.mu.Lock()
		defer p.mu.Unlock()
		for s := range p.conns {
			if s.conn.RemoteAddr().String() == conn.LocalAddr().String() {
				return true
			}
		}
		return false
	})
	return conn, r
}

// closedByProxy reads from a client whose connection the proxy is to
// close, and fails the test where a line comes or the read times out:
// the read ends with the close, and one that times out found the
// connection open. The connection's deadline is the caller's.
func closedByProxy(t *testing.T, r *cube.Reader, what string) {
	t.Helper()
	var ne net.Error
	if m, err := r.Read(); err == nil || errors.As(err, &ne) && ne.Timeout() {
		t.Fatalf("%s read %v %v, want its connection closed", what, m, err)
	}
}

func readLine(t *testing.T, r *cube.Reader) cube.Message {
	t.Helper()
	m, err := r.Read()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return m
}

// passedOn sends an f: through the proxy and reads its F:: the end of a
// check that a line did not reach the Cube. The proxy passes a client's
// lines on one at a time, in their order, through the queue and the
// Cube client, so a line it passed on before the f: reached the Cube
// before the F: came back.
func passedOn(t *testing.T, conn net.Conn, r *cube.Reader) {
	t.Helper()
	if f := sendLine(t, conn, r, cube.CmdGetNTP); f.Type != 'F' {
		t.Fatalf("f: answered %s", f)
	}
}

func TestProxyGreetingReadsAndPassthrough(t *testing.T) {
	fc, p, c, ctx := setup(t)
	lines := cubewatch.Lines(fc)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go p.ServeTCP(ctx, ln)

	before := time.Now() // before the greeting, which takes its date
	conn, err := net.DialTimeout("tcp", ln.Addr().String(), testkit.Scale(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(testkit.Scale(10 * time.Second)))
	r := cube.NewReader(conn)

	// Greeting: H with our fields, M, the C lines, then L.
	h := readLine(t, r)
	if h.Type != 'H' {
		t.Fatalf("first line %s", h)
	}
	hello, err := cube.ParseHello(h.Data)
	if err != nil {
		t.Fatal(err)
	}
	real := c.Snapshot().Hello()
	if hello.Serial != real.Serial || hello.RFAddress != real.RFAddress || hello.Firmware != real.Firmware {
		t.Fatalf("hello %+v, want serial %s", hello, real.Serial)
	}
	if hello.ConnectionID == real.ConnectionID || len(hello.ConnectionID) != 8 {
		t.Fatalf("connection id %q not fresh", hello.ConnectionID)
	}
	testkit.DayBetween(t, "the cube date", hello.CubeDate, before, time.Now())
	var seen []byte
	var last cube.Message
	for last.Type != 'L' {
		last = readLine(t, r)
		seen = append(seen, last.Type)
	}
	if s := string(seen); !strings.HasPrefix(s, "M") || !strings.Contains(s, "C") || !strings.HasSuffix(s, "L") {
		t.Fatalf("greeting order %s", s)
	}
	greetingL := last

	// l: is answered locally.
	polls := lines.Mark()
	conn.Write([]byte("l:\r\n"))
	if l := readLine(t, r); l.Type != 'L' || l.Data != greetingL.Data {
		t.Fatalf("l: answered %s", l)
	}

	// c: for a known device is answered locally.
	conn.Write([]byte("c:0a010d\r\n"))
	if cl := readLine(t, r); cl.Type != 'C' || !strings.HasPrefix(cl.Data, "0a010d,") {
		t.Fatalf("c: answered %s", cl)
	}

	// s: goes through and the S reply comes back; it is the end of the
	// checks that l: and c: did not reach the Cube (passedOn).
	conn.Write([]byte("s:AARAAAAACgENBgA=\r\n"))
	if s := readLine(t, r); s.Type != 'S' || s.Data != "19,0,31" {
		t.Fatalf("s: answered %s", s)
	}
	if n := lines.Count(0, cubewatch.Type('s')); n != 1 {
		t.Fatalf("cube received %d s commands", n)
	}
	lines.HasNot(t, polls, "the l: at the cube", cubewatch.Type('l'))
	lines.HasNot(t, 0, "the c: at the cube", cubewatch.Type('c'))

	// m: goes through, is answered A: and updates the snapshot.
	md := *c.Snapshot().Metadata()
	md.Rooms = append([]cube.RoomMeta(nil), md.Rooms...)
	md.Rooms[0].Name = "Renamed"
	cmds, err := cube.WriteMetadataCommands(&md)
	if err != nil || len(cmds) != 1 {
		t.Fatalf("metadata commands %v %v", cmds, err)
	}
	conn.Write([]byte(cmds[0].Wire()))
	if a := readLine(t, r); a.Type != 'A' {
		t.Fatalf("m: answered %s", a)
	}
	if lines.Count(0, cubewatch.Type('m')) != 1 {
		t.Fatal("m: did not reach the cube")
	}
	if got := c.Snapshot().Metadata().Rooms[0].Name; got != "Renamed" {
		t.Fatalf("snapshot room name %q after m:", got)
	}

	// q: closes: the read ends with the close, and one that times out
	// found the connection open.
	conn.Write([]byte("q:\r\n"))
	var ne net.Error
	if _, err := r.Read(); err == nil || errors.As(err, &ne) && ne.Timeout() {
		t.Fatalf("connection still open after q:: %v", err)
	}
}

func TestProxyDiscardsWhenBudgetExhausted(t *testing.T) {
	fc, p, _, ctx := setup(t)
	lines := cubewatch.Lines(fc)
	fc.Duty = 0x61 // 97 %
	// A command through the queue teaches the client the budget.
	p.opts.Queue.Enqueue(engine.Command{Passthrough: true, Lines: []cube.Message{{Type: 's', Data: "AARAAAAACgENBgA="}}}).Wait(ctx)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go p.ServeTCP(ctx, ln)
	conn, err := net.DialTimeout("tcp", ln.Addr().String(), testkit.Scale(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(testkit.Scale(10 * time.Second)))
	r := cube.NewReader(conn)
	for m := readLine(t, r); m.Type != 'L'; m = readLine(t, r) {
	}
	sent := lines.Mark()
	conn.Write([]byte("s:AARAAAAACgENBgA=\r\n"))
	if s := readLine(t, r); s.Type != 'S' || !strings.HasPrefix(s.Data, "61,1,") {
		t.Fatalf("answered %s", s)
	}
	passedOn(t, conn, r)
	lines.HasNot(t, sent, "a radio command at the cube with the duty cycle exhausted", cubewatch.Type('s'))
}

func TestProxyDiscovery(t *testing.T) {
	_, p, c, ctx := setup(t)
	p.opts.DiscoverySerial = "XEQ0000100"
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	resp := NewResponder(nil)
	if err := resp.Add(p, nil); err != nil {
		t.Fatal(err)
	}
	go resp.Serve(ctx, pc)
	client, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	req := append([]byte("eQ3Max*\x00**********"), 'I')
	if _, err := client.WriteTo(req, pc.LocalAddr()); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 256)
	client.SetReadDeadline(time.Now().Add(testkit.Scale(5 * time.Second)))
	n, _, err := client.ReadFrom(buf)
	if err != nil {
		t.Fatal(err)
	}
	reply := buf[:n]
	if string(reply[:8]) != "eQ3MaxAp" || string(reply[8:18]) != "XEQ0000100" || reply[18] != '>' || reply[19] != 'I' || len(reply) != 26 {
		t.Fatalf("reply %q", reply)
	}
	h := c.Snapshot().Hello()
	if cube.RFAddress(binary.BigEndian.Uint32(reply[20:24])) != h.RFAddress || binary.BigEndian.Uint16(reply[24:26]) != 0x0113 {
		t.Fatalf("reply data % x", reply[20:])
	}
	// A request for another serial is ignored, one for the real serial answered.
	client.WriteTo(append([]byte("eQ3Max*\x00ZZZ0000000"), 'I'), pc.LocalAddr())
	client.WriteTo(append([]byte("eQ3Max*\x00"+h.Serial), 'I'), pc.LocalAddr())
	n, _, err = client.ReadFrom(buf)
	if err != nil || string(buf[8:18]) != "XEQ0000100" {
		t.Fatalf("second reply %q %v", buf[:n], err)
	}
}

// While serve has lost its Cube, the proxy answers no discovery, so that
// the LAN sees the Cube go; once the Cube is back, it answers again.
func TestProxyDiscoverySilentWhileCubeLost(t *testing.T) {
	fc, addr := cubewatch.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	c := cubelan.New(cubelan.Options{Addr: addr, Backoff: 10 * time.Millisecond})
	go c.Run(ctx)
	testkit.Ready(t, c)
	logger, logs := testkit.LogWatch(slog.LevelDebug)
	p := New(Options{Client: c, Logger: logger})
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	resp := NewResponder(nil)
	if err := resp.Add(p, nil); err != nil {
		t.Fatal(err)
	}
	go resp.Serve(ctx, pc)
	client, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	ask := func() {
		t.Helper()
		if _, err := client.WriteTo(append([]byte("eQ3Max*\x00**********"), 'I'), pc.LocalAddr()); err != nil {
			t.Fatal(err)
		}
	}
	read := func(wait time.Duration) bool {
		buf := make([]byte, 256)
		client.SetReadDeadline(time.Now().Add(wait))
		n, _, err := client.ReadFrom(buf)
		return err == nil && n > 0
	}
	answered := func(wait time.Duration) bool {
		t.Helper()
		ask()
		return read(wait)
	}
	if !answered(testkit.Scale(5 * time.Second)) {
		t.Fatal("not answered while the cube is connected")
	}
	fc.Pause()
	testkit.Eventually(t, "the loss", c.Lost)
	// The proxy logs that it did not answer, which ends the check: nothing
	// is sent after that line, and an answer sent before it would be in the
	// socket by now, so a short read finds none (it can only prove less).
	asked := logs.Mark()
	ask()
	logs.Await(t, asked, "the refusal of the request while the cube is lost", testkit.Msg("proxy: discovery request not answered, the cube is lost"))
	if read(5 * time.Millisecond) {
		t.Fatal("answered while the cube is lost")
	}
	if err := fc.Resume(); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "the greeting after the loss", c.Connected)
	if !answered(testkit.Scale(5 * time.Second)) {
		t.Fatal("not answered once the cube is back")
	}
}

// While the server has lost the Cube, a new client is refused: its
// connection ends without a line once the wait for the Cube's
// connection is over, and the refusal is noted; once the Cube is back,
// a new client gets a greeting of its own again (AP ProxyOffline v1.0,
// Block 2, D1-A).
func TestProxyRefusesAClientWhileTheCubeIsLost(t *testing.T) {
	fc, p, c, ctx := setup(t)
	evs := proxyEvents(p)
	// A window waited out in full, the Cube staying lost: not scaled.
	p.opts.ConnectWait = 300 * time.Millisecond
	ln := testkit.Listen(t)
	go p.ServeTCP(ctx, ln)

	fc.Pause()
	testkit.Eventually(t, "the loss", c.Lost)
	start := time.Now()
	conn, err := net.DialTimeout("tcp", ln.Addr().String(), testkit.Scale(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(testkit.Scale(testkit.Wait)))
	closedByProxy(t, cube.NewReader(conn), "a client while the cube is lost")
	if took := time.Since(start); took < p.opts.ConnectWait {
		t.Errorf("refused after %v, before the wait of %v", took, p.opts.ConnectWait)
	}
	// The proxy notes the refusal before it closes the connection, and a
	// client's connection before its greeting.
	if e, _ := evs.Has(t, 0, "the refusal", ofKind(EventRefused)); e.Summary["why"] != "cube not connected" {
		t.Errorf("the refusal's summary %v", e.Summary)
	}
	evs.HasNot(t, 0, "a client connected while the cube is lost", ofKind(EventConnected))

	if err := fc.Resume(); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "the greeting after the loss", c.Connected)
	conn2, err := net.DialTimeout("tcp", ln.Addr().String(), testkit.Scale(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer conn2.Close()
	conn2.SetDeadline(time.Now().Add(testkit.Scale(testkit.Wait)))
	r := cube.NewReader(conn2)
	h := readLine(t, r)
	if h.Type != 'H' {
		t.Fatalf("first line once the cube is back %s", h)
	}
	hello, err := cube.ParseHello(h.Data)
	if err != nil {
		t.Fatal(err)
	}
	if real := c.Snapshot().Hello(); hello.Serial != real.Serial || hello.ConnectionID == real.ConnectionID {
		t.Fatalf("hello %+v, want serial %s and a fresh connection id", hello, real.Serial)
	}
	for m := h; m.Type != 'L'; m = readLine(t, r) {
	}
	evs.Has(t, 0, "the client connected once the cube is back", ofKind(EventConnected))
}

// A client that comes before the server's first greeting from the Cube
// waits for it, and is greeted once it comes within the wait. The Cube
// client has no address until the client is connected to the proxy, so
// that the Cube's greeting comes after the client.
func TestProxyGreetsAClientOnceTheCubeIsConnected(t *testing.T) {
	_, addr := cubewatch.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	c := cubelan.New(cubelan.Options{})
	go c.Run(ctx)
	// A deadline for a greeting that comes: scaled.
	p := New(Options{Client: c, ConnectWait: testkit.Scale(testkit.Wait)})
	evs := proxyEvents(p)
	ln := testkit.Listen(t)
	go p.ServeTCP(ctx, ln)

	conn, err := net.DialTimeout("tcp", ln.Addr().String(), testkit.Scale(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	c.SetAddress(addr)
	conn.SetDeadline(time.Now().Add(testkit.Scale(2 * testkit.Wait)))
	r := cube.NewReader(conn)
	h := readLine(t, r)
	if h.Type != 'H' || !strings.HasPrefix(h.Data, "KEQ0000100,") {
		t.Fatalf("first line %s", h)
	}
	for m := h; m.Type != 'L'; m = readLine(t, r) {
	}
	evs.Has(t, 0, "the client connected", ofKind(EventConnected))
	evs.HasNot(t, 0, "a refusal", ofKind(EventRefused))
}

// A client connected when the Cube is lost is closed once the Cube has
// been lost for LostGrace, not before, and its proxy_disconnected says
// why, cube_lost; the proxy's line says how many it closed (AP
// ProxyOffline v1.0, Block 3, D2-A).
func TestProxyClosesClientsOnceTheCubeIsLostForTheGrace(t *testing.T) {
	fc, p, c, ctx := setup(t)
	evs := proxyEvents(p)
	logger, logs := testkit.LogWatch(nil)
	p.log = logger
	// A window waited out in full, the Cube staying lost: not scaled.
	p.opts.LostGrace = 300 * time.Millisecond
	ln := testkit.Listen(t)
	go p.ServeTCP(ctx, ln)
	conn, r := greetedClient(t, p, ln)

	start := time.Now() // Lost comes after the Pause, and the close a grace after Lost
	fc.Pause()
	conn.SetDeadline(time.Now().Add(testkit.Scale(testkit.Wait)))
	closedByProxy(t, r, "a client of a lost cube")
	if took := time.Since(start); took < p.opts.LostGrace {
		t.Errorf("closed %v after the pause, within the grace of %v", took, p.opts.LostGrace)
	}
	if !c.Lost() {
		t.Error("closed, and the cube not lost")
	}
	// serve notes the disconnect once its read has seen the close.
	if e, _ := evs.Await(t, 0, "the client's disconnect", ofKind(EventDisconnected)); e.Summary["why"] != "cube_lost" {
		t.Errorf("the disconnect's summary %v, want why cube_lost", e.Summary)
	}
	logs.Await(t, 0, "the proxy's line of the close", testkit.Msg("proxy: cube lost, closing clients", "clients", "1"))
}

// The grace counts from each loss (AP ChangeRaces v1.0, Block 1, D1-A).
// The watch reads the first loss and arms the grace; then, held before a
// later read (beforeWatchRead), it sees nothing of what follows: the
// Cube comes back, a client is greeted, and the Cube is lost again, so
// that its next read finds the Cube lost, as its read before did. The
// client greeted between the losses is closed a grace after the second
// loss, not before, and its proxy_disconnected says why, cube_lost. The
// first loss's grace has run out by then, in the hold or before it. A
// watch that took the second loss for the first would close the client
// at once in the first case, and in the second, where that grace ran
// out with no client to close, never.
func TestProxyGraceCountsFromEachLoss(t *testing.T) {
	t.Run("the first grace runs out in the hold", func(t *testing.T) { graceFromEachLoss(t, false) })
	t.Run("the first grace ran out before the hold", func(t *testing.T) { graceFromEachLoss(t, true) })
}

// graceFromEachLoss is TestProxyGraceCountsFromEachLoss, with the watch
// held at the greeting after the first loss, where the first loss's grace
// still runs, or, where spent, at the end of that grace.
func graceFromEachLoss(t *testing.T, spent bool) {
	fc, p, c, ctx := setup(t)
	evs := proxyEvents(p)
	logger, logs := testkit.LogWatch(nil)
	p.log = logger
	// A window waited out in full, the Cube staying lost: not scaled.
	p.opts.LostGrace = 300 * time.Millisecond
	// read is closed once the watch has read the first loss, or is about
	// to with nothing to change the state before the test goes on.
	read, release := make(chan struct{}), make(chan struct{})
	releaseWatch := sync.OnceFunc(func() { close(release) })
	t.Cleanup(releaseWatch) // a test that fails below leaves the watch held otherwise

	// The hook's state is the watch's goroutine's alone.
	sawLoss, holding := false, false
	p.beforeWatchRead = func() {
		since := c.LostSince()
		switch {
		case holding:
		case spent:
			// The watch's first call once the Cube has been lost a grace:
			// the call after the grace ran out, which comes without a
			// change, so that the watch has read the loss when the test
			// learns of it.
			if !since.IsZero() && time.Since(since) >= p.opts.LostGrace {
				holding = true
				close(read)
				<-release
			}
		case sawLoss:
			// The call after the one that found the Cube lost: at the
			// greeting that the test's Resume brings, or at the end of the
			// grace where that comes first.
			holding = true
			<-release
		case !since.IsZero():
			// The read after this call finds the loss, and arms the grace
			// where it is not armed yet; nothing changes the state until
			// the test goes on.
			sawLoss = true
			close(read)
		}
	}
	ln := testkit.Listen(t)
	go p.ServeTCP(ctx, ln)

	fc.Pause()
	select {
	case <-read:
	case <-time.After(testkit.Scale(testkit.Wait)):
		t.Fatal("the watch did not read the first loss")
	}
	readAt := time.Now()
	if err := fc.Resume(); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "the greeting after the first loss", func() bool { return c.Connected() && !c.Lost() })
	conn, r := greetedClient(t, p, ln)
	// Built by hand, not through Scale: the first loss's grace, armed by the
	// read the test learnt of, runs out before the second loss, a pace against
	// the watch's timer that is not scaled (docs/testing.md, "The scale");
	// where spent, it has run out already.
	<-time.After(time.Until(readAt.Add(p.opts.LostGrace)))

	start := time.Now() // the second loss comes after the Pause, and the close a grace after the loss
	fc.Pause()
	testkit.Eventually(t, "the second loss", c.Lost)
	// Where spent, the watch is held since the test learnt of its read;
	// otherwise since the greeting, unless its read of the first loss came
	// only after the greeting, which the test cannot see: it then saw the
	// Cube back, is held at the second loss or not at all, and reads that
	// loss as a new one either way. So the release waits for no hold.
	releaseWatch()
	conn.SetDeadline(time.Now().Add(testkit.Scale(testkit.Wait)))
	closedByProxy(t, r, "a client greeted between the losses")
	if took := time.Since(start); took < p.opts.LostGrace {
		t.Errorf("closed %v after the second pause, within the grace of %v", took, p.opts.LostGrace)
	}
	if e, _ := evs.Await(t, 0, "the client's disconnect", ofKind(EventDisconnected)); e.Summary["why"] != "cube_lost" {
		t.Errorf("the disconnect's summary %v, want why cube_lost", e.Summary)
	}
	logs.Await(t, 0, "the proxy's line of the close", testkit.Msg("proxy: cube lost, closing clients", "clients", "1"))
}

// A client stays connected through a reconnect of the server's own,
// which is no loss: Lost stays false, nothing arms the grace, and the
// client's l: is answered after it.
func TestProxyKeepsClientsThroughAReconnect(t *testing.T) {
	_, p, c, ctx := setup(t)
	evs := proxyEvents(p)
	p.opts.LostGrace = 100 * time.Millisecond
	ln := testkit.Listen(t)
	go p.ServeTCP(ctx, ln)
	conn, r := greetedClient(t, p, ln)

	rctx, cancel := context.WithTimeout(ctx, testkit.Scale(testkit.Wait))
	defer cancel()
	if err := c.Reconnect(rctx); err != nil {
		t.Fatal(err)
	}
	// The end is a fixed time here, where Never's end is otherwise an
	// event: nothing is to come at all. A grace the reconnect armed would
	// have run out and closed the client well before it; a slow runner
	// can only leave such a close unseen, never fail the test.
	after := time.Now().Add(3 * p.opts.LostGrace)
	testkit.Never(t, "a client gone through a reconnect", evs.Seen(0, ofKind(EventDisconnected)), func() bool { return time.Now().After(after) })
	conn.SetDeadline(time.Now().Add(testkit.Scale(testkit.Wait)))
	if l := sendLine(t, conn, r, cube.CmdList); l.Type != 'L' {
		t.Fatalf("l: after the reconnect answered %s", l)
	}
}

// A client stays connected through a hold that resumes within the
// grace: the Cube is lost while the fake is silent, and back on the held
// connection once it speaks again, before the grace has run out.
func TestProxyKeepsClientsThroughAResumedHold(t *testing.T) {
	fc, addr := cubewatch.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	// Short polls and the reply timeout of a connection that must stay up,
	// as the held one must once the fake speaks again, so that two missed
	// polls begin a hold and no late answer does, as the Cube client's
	// heldClient has them.
	c := cubelan.New(cubelan.Options{Addr: addr, PollInterval: testkit.QuickPollInterval, ReplyTimeout: testkit.LiveReplyTimeout(),
		Hold: time.Minute, Backoff: 10 * time.Millisecond})
	go c.Run(ctx)
	testkit.Ready(t, c)
	// A deadline for the resumption, which comes: scaled.
	p := New(Options{Client: c, LostGrace: testkit.Scale(time.Second)})
	evs := proxyEvents(p)
	ln := testkit.Listen(t)
	go p.ServeTCP(ctx, ln)
	conn, r := greetedClient(t, p, ln)

	fc.SetSilent(true)
	testkit.Eventually(t, "the loss", c.Lost)
	lostAt := time.Now()
	fc.SetSilent(false)
	testkit.Eventually(t, "the resumption", func() bool { return c.Connected() && !c.Lost() })
	// The end is a fixed time here: a grace that the resumption did not
	// stop would have run out by then and closed the client; a slow
	// runner can only leave that unseen.
	after := lostAt.Add(p.opts.LostGrace + p.opts.LostGrace/2)
	testkit.Never(t, "a client gone through a resumed hold", evs.Seen(0, ofKind(EventDisconnected)), func() bool { return time.Now().After(after) })
	conn.SetDeadline(time.Now().Add(testkit.Scale(testkit.Wait)))
	if l := sendLine(t, conn, r, cube.CmdList); l.Type != 'L' {
		t.Fatalf("l: after the resumption answered %s", l)
	}
	if n := fc.Connections(); n != 1 {
		t.Errorf("%d connections to the fake, want the held one only", n)
	}
}

func TestProxyHidesHiddenDevices(t *testing.T) {
	fc, p, c, ctx := setup(t)
	lines := cubewatch.Lines(fc)
	hidden := cube.RFAddress(0x0a010d) // in room 6 of the fixture
	p.opts.Hidden = []cube.RFAddress{hidden}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go p.ServeTCP(ctx, ln)
	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	r := cube.NewReader(conn)
	var md *cube.Metadata
	seenC, lDevices := 0, 0
	for {
		m := readLine(t, r)
		switch m.Type {
		case 'M':
			_, rest, _ := strings.Cut(m.Data, ",")
			_, data, _ := strings.Cut(rest, ",")
			raw, _ := base64.StdEncoding.DecodeString(data)
			md, err = cube.DecodeMetadata(raw)
			if err != nil {
				t.Fatal(err)
			}
		case 'C':
			if strings.HasPrefix(m.Data, hidden.String()+",") {
				t.Fatal("C line of the hidden device sent")
			}
			seenC++
		case 'L':
			states, err := cube.ParseDeviceList(m.Data, nil)
			if err != nil {
				t.Fatal(err)
			}
			lDevices = len(states)
			for _, st := range states {
				if st.RFAddress == hidden {
					t.Fatal("hidden device in the L line")
				}
			}
		}
		if m.Type == 'L' {
			break
		}
	}
	for _, d := range md.Devices {
		if d.RFAddress == hidden {
			t.Fatal("hidden device in the metadata")
		}
	}
	if len(md.Rooms) != 6 || lDevices != 5 || seenC == 0 {
		t.Fatalf("rooms %d, devices in L %d, C lines %d", len(md.Rooms), lDevices, seenC)
	}
	// The client renames a room and writes the metadata it saw, without
	// the hidden device; the Cube receives it with the device put back.
	md.Rooms[0].Name = "Renamed"
	cmds, _ := cube.WriteMetadataCommands(md)
	conn.Write([]byte(cmds[0].Wire()))
	if a := readLine(t, r); a.Type != 'A' {
		t.Fatalf("m: answered %s", a)
	}
	var sent *cube.Metadata
	for _, m := range lines.Since(0, cubewatch.Type('m')) {
		_, data, _ := strings.Cut(m.Data, ",")
		raw, _ := base64.StdEncoding.DecodeString(data)
		sent, _ = cube.DecodeMetadata(raw)
	}
	found := false
	for _, d := range sent.Devices {
		if d.RFAddress == hidden && d.RoomID == 6 {
			found = true
		}
	}
	if !found || sent.Rooms[0].Name != "Renamed" {
		t.Fatalf("cube received metadata without the hidden device or the rename: %+v", sent)
	}
	if got := c.Snapshot().Metadata(); len(got.Devices) != 6 || got.Rooms[0].Name != "Renamed" {
		t.Fatalf("snapshot after m: %d devices, room %q", len(got.Devices), got.Rooms[0].Name)
	}

	// Parked in a room with a high id, the room disappears as well.
	cur := *c.Snapshot().Metadata()
	cur.Rooms = append(append([]cube.RoomMeta(nil), cur.Rooms...), cube.RoomMeta{ID: 255, Name: "parked"})
	cur.Devices = append([]cube.DeviceMeta(nil), cur.Devices...)
	for i := range cur.Devices {
		if cur.Devices[i].RFAddress == hidden {
			cur.Devices[i].RoomID = 255
		}
	}
	cmds, _ = cube.WriteMetadataCommands(&cur)
	_, data, _ := strings.Cut(cmds[0].Data, ",")
	c.ApplyLocal(cube.Message{Type: 'M', Data: "00,01," + data})
	conn2, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn2.Close()
	r2 := cube.NewReader(conn2)
	for {
		m := readLine(t, r2)
		if m.Type == 'M' {
			_, rest, _ := strings.Cut(m.Data, ",")
			_, data, _ := strings.Cut(rest, ",")
			raw, _ := base64.StdEncoding.DecodeString(data)
			md, _ = cube.DecodeMetadata(raw)
		}
		if m.Type == 'L' {
			break
		}
	}
	for _, r := range md.Rooms {
		if r.ID == 255 {
			t.Fatal("parking room 255 visible")
		}
	}
	if len(md.Rooms) != 6 {
		t.Fatalf("%d rooms", len(md.Rooms))
	}
	// A write without it gets the room and the device back.
	md.Rooms[0].Name = "Again"
	cmds, _ = cube.WriteMetadataCommands(md)
	conn2.Write([]byte(cmds[0].Wire()))
	if a := readLine(t, r2); a.Type != 'A' {
		t.Fatalf("m: answered %s", a)
	}
	got := c.Snapshot().Metadata()
	room255, dev := false, false
	for _, r := range got.Rooms {
		room255 = room255 || r.ID == 255
	}
	for _, d := range got.Devices {
		dev = dev || (d.RFAddress == hidden && d.RoomID == 255)
	}
	if !room255 || !dev || got.Rooms[0].Name != "Again" {
		t.Fatalf("metadata after write: %+v", got)
	}
}

func TestProxyRefusesToDeleteHiddenDevices(t *testing.T) {
	fc, p, c, ctx := setup(t)
	lines := cubewatch.Lines(fc)
	hidden := cube.RFAddress(0x0a010d) // in room 6 of the fixture
	other := cube.RFAddress(0x0a010a)
	p.opts.Hidden = []cube.RFAddress{hidden}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go p.ServeTCP(ctx, ln)
	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	r := cube.NewReader(conn)
	for readLine(t, r).Type != 'L' {
	}
	// Only the hidden device: answered locally, nothing reaches the Cube.
	conn.Write([]byte(cube.CmdDeleteDevices(true, hidden).Wire()))
	if a := readLine(t, r); a.Type != 'A' {
		t.Fatalf("t: answered %s", a)
	}
	if n := lines.Count(0, cubewatch.Type('t')); n != 0 {
		t.Fatalf("%d t: reached the cube", n)
	}
	if c.Snapshot().Config(hidden) == nil {
		t.Fatal("the hidden device left the server's copy")
	}
	// A visible and a hidden device: only the visible one is deleted,
	// and the server's copy drops it once the Cube answered.
	conn.Write([]byte(cube.CmdDeleteDevices(true, other, hidden).Wire()))
	for i := 0; i < 2; i++ { // an A line for each device the client named
		if a := readLine(t, r); a.Type != 'A' {
			t.Fatalf("t: answered %s", a)
		}
	}
	if got := lines.Since(0, cubewatch.Type('t')); len(got) != 1 || got[0].String() != cube.CmdDeleteDevices(true, other).String() {
		t.Fatalf("cube received %v", got)
	}
	if c.Snapshot().Config(other) != nil || c.Snapshot().Config(hidden) == nil {
		t.Fatal("the server's copy after the client's t:")
	}
	for _, d := range c.Snapshot().Devices() {
		if d == other {
			t.Fatal("the deleted device is still among the server's devices")
		}
	}
	// With the hidden devices shown, the command goes through unchanged.
	p.opts.ShowHidden = true
	conn.Write([]byte(cube.CmdDeleteDevices(false, hidden).Wire()))
	if a := readLine(t, r); a.Type != 'A' {
		t.Fatalf("t: answered %s", a)
	}
	if n := lines.Count(0, cubewatch.Type('t')); n != 2 {
		t.Fatalf("%d t: reached the cube, want 2", n)
	}
}

func TestProxyPairing(t *testing.T) {
	greeting := cubewatch.Greeting(t)
	const newDevice cube.RFAddress = 0x0a0b0c
	pair, err := fakecube.PairingFrom(greeting, 0x0a010d, newDevice, "TEQ0000001", 100*time.Millisecond)
	if err != nil {
		t.Fatal(err)
	}
	fc, addr := cubewatch.Start(t, cubewatch.WithGreeting(greeting), func(fc *fakecube.Server) { fc.Pair = pair })
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	lines := cubewatch.Lines(fc)
	c := cubelan.New(cubelan.Options{Addr: addr})
	go c.Run(ctx)
	testkit.Ready(t, c)
	q := engine.NewQueue(c, engine.Options{Gap: time.Millisecond})
	go q.Run(ctx)
	p := New(Options{Client: c, Queue: q, ReplyTimeout: testkit.Scale(5 * time.Second)})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go p.ServeTCP(ctx, ln)
	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(testkit.Scale(10 * time.Second)))
	r := cube.NewReader(conn)
	for readLine(t, r).Type != 'L' {
	}

	// n: from the client starts pairing through the server; the N line
	// that comes later is relayed to the client.
	conn.Write([]byte("n:001e\r\n"))
	m := readLine(t, r)
	if want := fakecube.NewDeviceLine(pair.Device); m.String() != want.String() {
		t.Fatalf("relayed %s, want %s", m, want)
	}
	if st := c.Inclusion(); !st.Active || len(st.Paired) != 1 || st.Paired[0].RFAddress != newDevice {
		t.Fatalf("server's pairing state %+v", st)
	}
	// The client fetches the new device's configuration, as the
	// original software does; the server's copy learns it too.
	conn.Write([]byte("c:0a0b0c\r\n"))
	if m := readLine(t, r); m.Type != 'C' || !strings.HasPrefix(m.Data, "0a0b0c,") {
		t.Fatalf("c: answered %s", m)
	}
	if cfg := c.Snapshot().Config(newDevice); cfg == nil || cfg.Serial != "TEQ0000001" {
		t.Fatalf("server's copy %+v", cfg)
	}
	// x: ends it; the Cube's empty N line is relayed.
	conn.Write([]byte("x:\r\n"))
	if m := readLine(t, r); m.Type != 'N' || m.Data != "" {
		t.Fatalf("end of pairing relayed as %s", m)
	}
	if c.Inclusion().Active {
		t.Fatal("pairing still active")
	}
	if got := cubewatch.Strings(lines.Since(0, cubewatch.Except('l'))); strings.Join(got, " ") != "n:001e c:0a0b0c x:" {
		t.Fatalf("cube received %v", got)
	}
}

// A client's c: for a device the server does not know yet, such as one
// just paired, goes to the Cube, and its C line is one config event of
// the device, which the server's copy then holds: the Cube client's Send
// applies it, and the proxy does not apply it again (AP RereadOnce v1.0,
// Block 1).
func TestProxyConfigOfAnUnknownDeviceIsOneEvent(t *testing.T) {
	greeting := cubewatch.Greeting(t)
	const newDevice cube.RFAddress = 0x0a0b0c
	pair, err := fakecube.PairingFrom(greeting, 0x0a010d, newDevice, "TEQ0000001", 0)
	if err != nil {
		t.Fatal(err)
	}
	// The fake answers the device's c:, and its greeting leaves it out.
	fc, p, c, ctx := setupWith(t, func(fc *fakecube.Server) { fc.SetConfig(pair.Config) })
	lines := cubewatch.Lines(fc)
	if c.Snapshot().Config(newDevice) != nil {
		t.Fatalf("the server knows %s before its c:", newDevice)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go p.ServeTCP(ctx, ln)
	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(testkit.Scale(10 * time.Second)))
	r := cube.NewReader(conn)
	for readLine(t, r).Type != 'L' {
	}
	evs := testkit.ChanWatch(t, c.Events(), func(e cubelan.Event) string { return e.Kind.String() + " " + e.Device.String() })
	_, before := c.EventCounts()
	from := lines.Mark()
	if m := sendLine(t, conn, r, cube.Message{Type: 'c', Data: newDevice.String()}); m.Type != 'C' || !strings.HasPrefix(m.Data, "0a0b0c,") {
		t.Fatalf("c: answered %s", m)
	}
	lines.Has(t, from, "the c: at the Cube", cubewatch.Type('c'))
	// The proxy answers once the command is done: every event of it is
	// out, up to the client's last, which the watch is to hold before it
	// is counted.
	_, sent := c.EventCounts()
	evs.Await(t, 0, "the client's last event", func(e cubelan.Event) bool { return e.Seq() >= sent })
	got := evs.Since(0, func(e cubelan.Event) bool {
		return e.Seq() > before && e.Kind == cubelan.EventConfig && e.Device == newDevice
	})
	if len(got) != 1 {
		t.Fatalf("one c: through the proxy gave %d config events of %s, want 1", len(got), newDevice)
	}
	if cfg := c.Snapshot().Config(newDevice); cfg == nil || cfg.Serial != "TEQ0000001" {
		t.Fatalf("server's copy %+v", cfg)
	}
}

// A client's n: for longer than a Cube keeps the mode (300 s, which the
// Cube would read as 44) reaches the Cube as n:00ff, its event names the
// time asked; a second n: while it runs joins it, reported as joined
// alone.
func TestProxyPairingCapped(t *testing.T) {
	fc, p, c, ctx := setup(t)
	lines := cubewatch.Lines(fc)
	var mu sync.Mutex
	var events []Event
	p.opts.OnEvent = func(e Event) {
		if e.Kind == EventPairing {
			mu.Lock()
			events = append(events, e)
			mu.Unlock()
		}
	}
	noted := func() []Event {
		mu.Lock()
		defer mu.Unlock()
		return append([]Event(nil), events...)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go p.ServeTCP(ctx, ln)
	conn, err := net.DialTimeout("tcp", ln.Addr().String(), testkit.Scale(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(testkit.Scale(10 * time.Second)))
	r := cube.NewReader(conn)
	for readLine(t, r).Type != 'L' {
	}

	from := lines.Mark()
	conn.Write([]byte("n:012c\r\n"))
	testkit.Eventually(t, "the pairing's event", func() bool { return len(noted()) == 1 })
	lines.Await(t, from, "the n: at the Cube", cubewatch.Type('n'))
	if got := lines.Since(0, cubewatch.Except('l')); len(got) != 1 || got[0].String() != "n:00ff" {
		t.Fatalf("cube received %v", got)
	}
	if st := c.Inclusion(); !st.Active || st.Until.Sub(st.Started) != 255*time.Second {
		t.Fatalf("server's pairing state %+v", st)
	}
	if s := noted()[0].Summary; len(s) != 2 || s["asked"] != 300 || s["seconds"] != 255 {
		t.Fatalf("event %v", s)
	}
	conn.Write([]byte("n:003c\r\n"))
	testkit.Eventually(t, "the join's event", func() bool { return len(noted()) >= 2 })
	beforeX := lines.Mark()
	conn.Write([]byte("x:\r\n"))
	if m := readLine(t, r); m.Type != 'N' || m.Data != "" {
		t.Fatalf("end of pairing relayed as %s", m)
	}
	// The proxy reads a client's lines in turn: by the x: at the Cube,
	// the join had noted all its events.
	testkit.Never(t, "a third pairing event", func() bool { return len(noted()) > 2 }, lines.Seen(beforeX, cubewatch.Type('x')))
	if ev := noted(); len(ev) != 2 || len(ev[1].Summary) != 1 || ev[1].Summary["joined"] != true {
		t.Fatalf("events %+v", ev)
	}
	if got := cubewatch.Strings(lines.Since(0, cubewatch.Except('l'))); strings.Join(got, " ") != "n:00ff x:" {
		t.Fatalf("cube received %v", got)
	}
}

// A client's radio write that the Cube took is reported to OnWrite with
// the device and the radio command; a read and a write the Cube
// discarded are not.
func TestProxyReportsWrites(t *testing.T) {
	for _, discard := range []bool{false, true} {
		fc, p, _, ctx := setupWith(t, func(fc *fakecube.Server) { fc.Discard = discard })
		lines := cubewatch.Lines(fc)
		var mu sync.Mutex
		var got []cube.RadioCommand
		p.opts.OnWrite = func(c cube.RadioCommand) {
			mu.Lock()
			got = append(got, c)
			mu.Unlock()
		}
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		go p.ServeTCP(ctx, ln)
		conn, err := net.DialTimeout("tcp", ln.Addr().String(), testkit.Scale(5*time.Second))
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(testkit.Scale(10 * time.Second)))
		r := cube.NewReader(conn)
		for readLine(t, r).Type != 'L' {
		}
		reported := func() []cube.RadioCommand {
			mu.Lock()
			defer mu.Unlock()
			return append([]cube.RadioCommand(nil), got...)
		}

		conn.Write([]byte("f:\r\n"))
		if m := readLine(t, r); m.Type != 'F' {
			t.Fatalf("f: answered %s", m)
		}
		if lines.Count(0, cubewatch.Type('f')) != 1 || len(reported()) != 0 {
			t.Fatalf("a read reported as a write: %v", reported())
		}
		// The preset temperatures of one device, then a room setpoint.
		for _, l := range []string{"s:AAARAAAACgEKACwePQkDCgM=\r\n", "s:AARAAAAACgENBgA=\r\n"} {
			conn.Write([]byte(l))
			if m := readLine(t, r); m.Type != 'S' {
				t.Fatalf("s: answered %s", m)
			}
		}
		if n := lines.Count(0, cubewatch.Type('s')); n != 2 {
			t.Fatalf("cube received %d s commands", n)
		}
		want := []cube.RadioCommand{
			{Command: cube.RFSetTemperatures, Target: cube.Target{RFAddress: 0x0a010a}, Payload: []byte{0x2c, 0x1e, 0x3d, 0x09, 0x03, 0x0a, 0x03}},
			{Command: cube.RFSetTemperature, Target: cube.Target{RFAddress: 0x0a010d, RoomID: 6, Room: true}, Payload: []byte{0x00}},
		}
		if discard {
			want = nil
		}
		if g := reported(); (len(g) > 0 || len(want) > 0) && !reflect.DeepEqual(g, want) {
			t.Fatalf("discard %v: reported %+v, want %+v", discard, g, want)
		}
	}
}

// A client's t: for three devices gets the Cube's three A lines, and the
// command after it its own answer.
func TestProxyDeleteOfSeveralDevices(t *testing.T) {
	fc, p, _, ctx := setupWith(t, func(fc *fakecube.Server) { fc.ReplyGap = 100 * time.Millisecond })
	lines := cubewatch.Lines(fc)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go p.ServeTCP(ctx, ln)
	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	r := cube.NewReader(conn)
	for readLine(t, r).Type != 'L' {
	}
	conn.SetReadDeadline(time.Now().Add(testkit.Scale(3 * time.Second)))
	conn.Write([]byte(cube.CmdDeleteDevices(true, 0x0a0108, 0x0a0109, 0x0a010b).Wire()))
	for i := 0; i < 3; i++ {
		if a := readLine(t, r); a.Type != 'A' {
			t.Fatalf("A %d of the t: is %s", i+1, a)
		}
	}
	// The next command is sent after the Cube's last A, and answered.
	conn.Write([]byte("z:1e,G,03\r\n"))
	if a := readLine(t, r); a.Type != 'A' {
		t.Fatalf("z: answered %s", a)
	}
	var order []byte
	for _, m := range lines.Since(0, cubewatch.Type('t', 'z')) {
		order = append(order, m.Type)
	}
	if string(order) != "tz" {
		t.Fatalf("the Cube received %q", order)
	}
}

// BeforeWrite is called for a client's radio write that is queued, and
// the function it returns once, after OnWrite, however the write ends: a
// count of writes under way is empty again. A write answered without the
// Cube is not counted.
func TestProxyBeforeWriteEndsWithEveryWrite(t *testing.T) {
	line := cubewatch.SetTemperature(t, cube.Target{RFAddress: 0x0a0204, RoomID: 2, Room: true}, 21, cube.ModeManual, cube.Until{})
	m, err := cube.ParseLine(strings.TrimSpace(line))
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string]struct {
		fake  func(fc *fakecube.Server)
		setup func(p *Proxy, fc *fakecube.Server, ctx context.Context) context.Context // the write's context
		calls string
		bare  bool // BeforeWrite returns no function
	}{
		"nothing to call at the end": {bare: true, calls: "before write"},
		"taken":                      {calls: "before write done"},
		"discarded":                  {fake: func(fc *fakecube.Server) { fc.Discard = true }, calls: "before done"},
		"the Cube away": {setup: func(p *Proxy, fc *fakecube.Server, ctx context.Context) context.Context {
			fc.Pause()
			p.opts.ReplyTimeout = 100 * time.Millisecond
			return ctx
		}, calls: "before done"},
		"a queue that runs nothing": {setup: func(p *Proxy, _ *fakecube.Server, ctx context.Context) context.Context {
			p.opts.Queue = engine.NewQueue(p.opts.Client, engine.Options{})
			p.opts.ReplyTimeout = 100 * time.Millisecond
			return ctx
		}, calls: "before done"},
		// The Cube is away as well: a write the queue ends before the wait
		// sees the context's end (the wait takes one of two ready ends by
		// chance) is then a failed one, and OnWrite is never called.
		"a cancelled context": {setup: func(_ *Proxy, fc *fakecube.Server, ctx context.Context) context.Context {
			fc.Pause()
			ctx, cancel := context.WithCancel(ctx)
			cancel()
			return ctx
		}, calls: "before done"},
	} {
		t.Run(name, func(t *testing.T) {
			fc, p, _, ctx := setupWith(t, c.fake)
			var calls []string // passthrough calls them all on this goroutine
			p.opts.BeforeWrite = func(cube.RadioCommand) func() {
				calls = append(calls, "before")
				if c.bare {
					return nil
				}
				return func() { calls = append(calls, "done") }
			}
			p.opts.OnWrite = func(cube.RadioCommand) { calls = append(calls, "write") }
			if c.setup != nil {
				ctx = c.setup(p, fc, ctx)
			}
			p.passthrough(ctx, m, "test")
			if got := strings.Join(calls, " "); got != c.calls {
				t.Fatalf("called %q, want %q", got, c.calls)
			}
		})
	}
}

// A client that goes while its write waits in the queue changes nothing:
// the write runs in the listener's context, is followed up as taken, and
// its end is called.
func TestProxyBeforeWriteEndsForAClientGone(t *testing.T) {
	fc, p, _, ctx := setup(t)
	lines := cubewatch.Lines(fc)
	var calls []string // on the client's goroutine, read after ended
	ended := make(chan struct{})
	p.opts.BeforeWrite = func(cube.RadioCommand) func() {
		calls = append(calls, "before")
		return func() {
			calls = append(calls, "done")
			close(ended)
		}
	}
	p.opts.OnWrite = func(cube.RadioCommand) { calls = append(calls, "write") }
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go p.ServeTCP(ctx, ln)
	conn, _ := greetedClient(t, p, ln)
	release := make(chan struct{})
	free := sync.OnceFunc(func() { close(release) })
	t.Cleanup(free)
	p.opts.Queue.Enqueue(engine.Command{Priority: engine.PriorityHigh, Wanted: func() bool {
		<-release
		return false
	}})
	line := cubewatch.SetTemperature(t, cube.Target{RFAddress: 0x0a0204, RoomID: 2, Room: true}, 21, cube.ModeManual, cube.Until{})
	if _, err := conn.Write([]byte(strings.TrimSpace(line) + "\r\n")); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "the client's write in the queue", func() bool {
		return p.opts.Queue.Pending(func(c engine.Command) bool { return c.Passthrough })
	})
	conn.Close()
	free()
	testkit.Eventually(t, "the write's end", func() bool {
		select {
		case <-ended:
			return true
		default:
			return false
		}
	})
	if got := strings.Join(calls, " "); got != "before write done" {
		t.Fatalf("called %q", got)
	}
	if got := cubewatch.Strings(lines.Since(0, cubewatch.Type('s'))); len(got) != 1 {
		t.Fatalf("the Cube received %v", got)
	}
}

// A client accepted as the listener stops is not greeted, the Cube being
// connected all the same.
func TestProxyGreetsNoClientOfAStoppedListener(t *testing.T) {
	_, p, _, ctx := setup(t)
	stopped, stop := context.WithCancel(ctx)
	stop()
	client, served := net.Pipe()
	t.Cleanup(func() { client.Close() })
	go p.serve(stopped, served)
	client.SetDeadline(time.Now().Add(testkit.Scale(testkit.Wait)))
	closedByProxy(t, cube.NewReader(client), "a client accepted at the stop")
}

// A client's line that waits behind the greeting as the listener stops
// does not reach the Cube.
func TestProxyStopWhileGreetingPassesNothingOn(t *testing.T) {
	fc, p, _, ctx := setup(t)
	lines := cubewatch.Lines(fc)
	evs := proxyEvents(p)
	var greeting testkit.Gate
	release := greeting.Hold()
	t.Cleanup(release)
	p.opts.HiddenList = func() []cube.RFAddress { greeting.Pass(); return nil }
	lctx, stop := context.WithCancel(ctx)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go p.ServeTCP(lctx, ln)
	conn, err := net.DialTimeout("tcp", ln.Addr().String(), testkit.Scale(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	conn.SetDeadline(time.Now().Add(testkit.Scale(testkit.Wait)))
	line := cubewatch.SetTemperature(t, cube.Target{RFAddress: 0x0a0204, RoomID: 2, Room: true}, 21, cube.ModeManual, cube.Until{})
	if _, err := conn.Write([]byte(strings.TrimSpace(line) + "\r\n")); err != nil {
		t.Fatal(err)
	}
	greeting.Held(t, "the client in its greeting")
	stop()
	release()
	r := cube.NewReader(conn)
	for {
		_, err := r.Read()
		if err == nil {
			continue
		}
		var ne net.Error
		if errors.As(err, &ne) && ne.Timeout() {
			t.Fatal("the client was not closed")
		}
		break
	}
	evs.Await(t, 0, "the client gone", ofKind(EventDisconnected))
	lines.HasNot(t, 0, "a command at the Cube", cubewatch.Type('s', 'n'))
}

// Of the lines a client sent at once, the one under way as the listener
// stops is the last: it is waited for and followed up with the Cube's
// answer, and no other reaches the Cube.
func TestProxyStopPassesNoFurtherLineOn(t *testing.T) {
	fc, p, _, ctx := setup(t)
	lines := cubewatch.Lines(fc)
	var answer testkit.Gate
	release := answer.Hold()
	t.Cleanup(release)
	fc.OnReceive(func(m cube.Message) {
		if m.Type == 's' {
			answer.Pass()
		}
	})
	evs := proxyEvents(p)
	results := testkit.NewWatch[engine.Result](nil)
	p.opts.Command = func(string, cube.Message, cube.RFAddress) (string, any, func(engine.Result)) {
		return "", nil, func(res engine.Result) { results.Add(res) }
	}
	written := testkit.NewWatch[cube.RadioCommand](nil)
	p.opts.OnWrite = func(c cube.RadioCommand) { written.Add(c) }
	lctx, stop := context.WithCancel(ctx)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go p.ServeTCP(lctx, ln)
	conn, r := greetedClient(t, p, ln)
	line := strings.TrimSpace(cubewatch.SetTemperature(t, cube.Target{RFAddress: 0x0a0204, RoomID: 2, Room: true}, 21, cube.ModeManual, cube.Until{}))
	if _, err := conn.Write([]byte(strings.Repeat(line+"\r\n", 20))); err != nil {
		t.Fatal(err)
	}
	answer.Held(t, "the first write at the Cube")
	stop()
	closedByProxy(t, r, "the client of a stopped listener")
	// The Cube has not answered: the write's outcome is not known yet.
	if testkit.Within(100*time.Millisecond, func() bool { return results.Count(0, nil) > 0 }) {
		t.Fatalf("the write under way ended before the Cube's answer: %+v", results.Since(0, nil))
	}
	release()
	evs.Await(t, 0, "the client gone", ofKind(EventDisconnected))
	if got := results.Since(0, nil); len(got) != 1 || got[0].Err != nil || len(got[0].Replies) != 1 {
		t.Errorf("results %+v, want the Cube's answer to the one write", got)
	}
	if n := written.Count(0, nil); n != 1 {
		t.Errorf("%d writes followed up, want 1", n)
	}
	if n := lines.Count(0, cubewatch.Type('s')); n != 1 {
		t.Errorf("the Cube received %d s: lines, want the one under way", n)
	}
}
