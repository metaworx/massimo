// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package proxy

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// heldLimits are limits on the kit's clock, which stands, so that no
// bucket refills of itself; a delay is told to asked and ends at a send
// on due.
type heldLimits struct {
	*Limits
	clock *testkit.Clock
	asked chan time.Duration
	due   chan time.Time
}

func holdLimits() *heldLimits {
	h := &heldLimits{Limits: NewLimits(), clock: testkit.NewClock(time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)),
		asked: make(chan time.Duration, 16), due: make(chan time.Time)}
	h.now = h.clock.Now
	h.after = func(d time.Duration) (<-chan time.Time, func()) {
		h.asked <- d
		return h.due, func() {}
	}
	return h
}

// delayed waits for the next delay and checks its length.
func (h *heldLimits) delayed(t *testing.T, want time.Duration) {
	t.Helper()
	select {
	case d := <-h.asked:
		if d != want {
			t.Fatalf("delayed %v, want %v", d, want)
		}
	case <-time.After(testkit.Scale(testkit.Wait)):
		t.Fatal("no delay")
	}
}

func (h *heldLimits) undelayed(t *testing.T) {
	t.Helper()
	select {
	case d := <-h.asked:
		t.Fatalf("delayed %v", d)
	default:
	}
}

// release ends the delay the proxy waits in.
func (h *heldLimits) release(t *testing.T) {
	t.Helper()
	select {
	case h.due <- h.clock.Now():
	case <-time.After(testkit.Scale(testkit.Wait)):
		t.Fatal("nothing waits for the delay")
	}
}

func TestLimitsOfRadioCommands(t *testing.T) {
	h := holdLimits()
	for i := range 30 {
		if !h.radio("a") {
			t.Fatalf("command %d refused", i+1)
		}
	}
	if h.radio("a") {
		t.Fatal("the 31st command in a minute passed")
	}
	if !h.radio("b") {
		t.Fatal("another address is held by the first's commands")
	}
	h.clock.Add(2*time.Second - time.Millisecond)
	if h.radio("a") {
		t.Fatal("passed before a command came back")
	}
	h.clock.Add(time.Millisecond)
	if !h.radio("a") || h.radio("a") {
		t.Fatal("want one command back after 2 s")
	}
}

func TestLimitsOfDelayedLines(t *testing.T) {
	for _, c := range []struct {
		name  string
		kind  byte
		n     int
		burst int
		wait  time.Duration
	}{{"writes", 'm', 1, 20, time.Second}, {"device list", 'l', 1, 60, time.Second / 2},
		{"configurations", 'c', 1, 60, time.Second / 2}, {"greetings", 'H', 10, 6, 5 * time.Second}} {
		t.Run(c.name, func(t *testing.T) {
			h := holdLimits()
			ctx := context.Background()
			for i := range c.burst {
				if !h.delay(ctx, "a", c.kind, c.n) {
					t.Fatalf("line %d not passed", i+1)
				}
			}
			h.undelayed(t)
			done := make(chan bool)
			go func() { done <- h.delay(ctx, "a", c.kind, c.n) }()
			h.delayed(t, c.wait)
			// the next one waits behind it
			go func() { done <- h.delay(ctx, "a", c.kind, c.n) }()
			h.delayed(t, 2*c.wait)
			h.release(t)
			h.release(t)
			if !<-done || !<-done {
				t.Fatal("a delayed line was not passed on")
			}
			if !h.delay(ctx, "b", c.kind, c.n) {
				t.Fatal("another address not passed")
			}
			h.undelayed(t)
		})
	}
}

func TestLimitsForgetIdleAddresses(t *testing.T) {
	h := holdLimits()
	if !h.open("a") {
		t.Fatal("refused")
	}
	h.radio("b")
	h.radio("c")
	h.clock.Add(2 * time.Second)
	h.radio("d")
	if _, ok := h.hosts["a"]; !ok {
		t.Error("an address with a connection was forgotten")
	}
	if _, ok := h.hosts["b"]; ok {
		t.Error("an idle address is still held")
	}
}

// limited is a proxy on the fake Cube with held limits, listening, and its
// events; from, where set, gives the accepted connections their address.
type limited struct {
	*heldLimits
	p    *Proxy
	ln   net.Listener
	evs  *testkit.Watch[Event]
	ctx  context.Context
	stop context.CancelFunc
}

func limitedProxy(t *testing.T, p *Proxy, ctx context.Context, from ...string) *limited {
	t.Helper()
	l := &limited{heldLimits: holdLimits(), p: p}
	p.opts.Limits = l.Limits
	l.evs = proxyEvents(p)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if from != nil {
		ln = &addressed{Listener: ln, from: from}
	}
	l.ln = ln
	l.ctx, l.stop = context.WithCancel(ctx)
	t.Cleanup(l.stop)
	go p.ServeTCP(l.ctx, ln)
	return l
}

// addressed gives the connections it accepts the addresses in from, in
// their order.
type addressed struct {
	net.Listener
	from []string
}

func (a *addressed) Accept() (net.Conn, error) {
	c, err := a.Listener.Accept()
	if err != nil {
		return nil, err
	}
	ip := a.from[0]
	a.from = a.from[1:]
	return addressedConn{Conn: c, from: &net.TCPAddr{IP: net.ParseIP(ip), Port: 1000}}, nil
}

type addressedConn struct {
	net.Conn
	from net.Addr
}

func (c addressedConn) RemoteAddr() net.Addr { return c.from }

// spend takes all of the writes' bucket of addr but left.
func (l *limited) spend(addr string, left int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.host(addr).write.take(l.clock.Now(), writeBurst-left)
}

func TestProxyDiscardsFromItsOwnDutyCycle(t *testing.T) {
	for _, c := range []struct {
		duty    int
		discard bool
	}{{79, false}, {80, true}, {85, true}} {
		fc, p, cl, ctx := setup(t)
		lines := cubewatch.Lines(fc)
		fc.SetDuty(c.duty)
		// A first command teaches the client the budget; the server's own,
		// which the queue holds back at its limit, then goes all the same.
		teach(t, ctx, p, cl, c.duty)
		octx, done := context.WithTimeout(ctx, testkit.Scale(testkit.Wait))
		defer done()
		own := p.opts.Queue.Enqueue(engine.Command{Lines: []cube.Message{{Type: 's', Data: "AARAAAAACgENBgA="}}}).Wait(octx)
		if own.Err != nil || own.Discarded {
			t.Fatalf("duty %d: the server's own command: %+v", c.duty, own)
		}
		l := limitedProxy(t, p, ctx)
		conn, r := greetedClient(t, p, l.ln)
		sent := lines.Mark()
		s := sendLine(t, conn, r, cube.Message{Type: 's', Data: "AARAAAAACgENBgA="})
		if got := strings.Split(s.Data, ",")[1] == "1"; got != c.discard {
			t.Fatalf("duty %d: answered %s", c.duty, s)
		}
		if c.discard {
			passedOn(t, conn, r)
			lines.HasNot(t, sent, "a radio command at the cube from the proxy's limit on", cubewatch.Type('s'))
		}
	}
}

func TestProxyDiscardsRadioCommandsOverTheRate(t *testing.T) {
	fc, p, _, ctx := setup(t)
	lines := cubewatch.Lines(fc)
	l := limitedProxy(t, p, ctx)
	conn, r := greetedClient(t, p, l.ln)
	cmd := cube.Message{Type: 's', Data: "AARAAAAACgENBgA="}
	for i := range 30 {
		if s := sendLine(t, conn, r, cmd); s.Type != 'S' || strings.Split(s.Data, ",")[1] != "0" {
			t.Fatalf("command %d answered %s", i+1, s)
		}
	}
	sent := lines.Mark()
	for _, m := range []cube.Message{cmd, {Type: 'r', Data: "01,0a0101"}} {
		if s := sendLine(t, conn, r, m); s.Type != 'S' || strings.Split(s.Data, ",")[1] != "1" {
			t.Fatalf("%c over the rate answered %s", m.Type, s)
		}
	}
	passedOn(t, conn, r)
	lines.HasNot(t, sent, "a radio command over the rate at the cube", func(m cube.Message) bool { return m.Type == 's' || m.Type == 'r' })
	l.undelayed(t)
	ev, _ := l.evs.Await(t, testkit.Cursor(0), "the discard", ofKind(EventDiscarded))
	if ev.Summary["why"] != "rate" || ev.Summary["line"] != "s" {
		t.Fatalf("the discard says %v", ev.Summary)
	}
}

func TestProxyRefusesTheNinthConnection(t *testing.T) {
	_, p, _, ctx := setup(t)
	l := limitedProxy(t, p, ctx)
	// The greetings' delays are not what is looked at here.
	l.after = func(time.Duration) (<-chan time.Time, func()) {
		due := make(chan time.Time)
		close(due)
		return due, func() {}
	}
	var first net.Conn
	for i := range 8 {
		conn, _ := greetedClient(t, p, l.ln)
		if i == 0 {
			first = conn
		}
	}
	conn, err := net.DialTimeout("tcp", l.ln.Addr().String(), testkit.Scale(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(testkit.Scale(testkit.Wait)))
	closedByProxy(t, cube.NewReader(conn), "the ninth connection")
	ev, _ := l.evs.Await(t, testkit.Cursor(0), "the refusal", ofKind(EventRefused))
	if ev.Summary["why"] != "connections" {
		t.Fatalf("the refusal says %v", ev.Summary)
	}
	from := l.evs.Mark()
	first.Close()
	l.evs.Await(t, from, "the first client gone", ofKind(EventDisconnected))
	greetedClient(t, p, l.ln)
}

// greet dials the proxy listening on ln and reads its greeting through L.
func greet(t *testing.T, ln net.Listener) (net.Conn, *cube.Reader) {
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
	return conn, r
}

func TestProxyDelaysLinesOverTheLimitInTheirOrder(t *testing.T) {
	_, p, _, ctx := setup(t)
	l := limitedProxy(t, p, ctx, "192.0.2.1", "192.0.2.2")
	conn, r := greet(t, l.ln)
	l.spend("192.0.2.1", 0)
	// f: is delayed; l: behind it, a read within its limit, waits for it.
	send(t, conn, cube.CmdGetNTP)
	send(t, conn, cube.Message{Type: 'l'})
	l.delayed(t, time.Second)
	other, o := greet(t, l.ln)
	passedOn(t, other, o)
	l.undelayed(t)
	l.release(t)
	if f, lm := readLine(t, r), readLine(t, r); f.Type != 'F' || lm.Type != 'L' {
		t.Fatalf("answered %c, then %c", f.Type, lm.Type)
	}
}

func TestProxyEndsADelayWithTheConnection(t *testing.T) {
	for _, by := range []string{"the client", "the proxy's stop"} {
		t.Run(by, func(t *testing.T) {
			fc, p, _, ctx := setup(t)
			lines := cubewatch.Lines(fc)
			l := limitedProxy(t, p, ctx, "192.0.2.1")
			conn, _ := greet(t, l.ln)
			l.spend("192.0.2.1", 0)
			sent, from := lines.Mark(), l.evs.Mark()
			send(t, conn, cube.CmdGetNTP)
			l.delayed(t, time.Second)
			if by == "the client" {
				conn.Close()
			} else {
				l.stop()
			}
			l.evs.Await(t, from, "the client gone while its line waited", ofKind(EventDisconnected))
			lines.HasNot(t, sent, "the line of a connection ended", cubewatch.Type('f'))
		})
	}
}

// send writes one line to the proxy.
func send(t *testing.T, conn net.Conn, m cube.Message) {
	t.Helper()
	if _, err := conn.Write([]byte(m.Wire())); err != nil {
		t.Fatal(err)
	}
}

// teach sends a command that goes past the queue's holds, and checks that
// the client's budget then says duty.
func teach(t *testing.T, ctx context.Context, p *Proxy, c *cubelan.Client, duty int) {
	t.Helper()
	res := p.opts.Queue.Enqueue(engine.Command{Passthrough: true, Lines: []cube.Message{{Type: 's', Data: "AARAAAAACgENBgA="}}}).Wait(ctx)
	if res.Err != nil || c.Budget().DutyCyclePct != duty {
		t.Fatalf("the budget says %d %%, want %d: %v", c.Budget().DutyCyclePct, duty, res.Err)
	}
}

// Lines that wait and whose connection ends give their tokens back:
// however many come and go, the next one waits no longer for them.
func TestLimitsGiveBackWhatAnEndedLineTook(t *testing.T) {
	h := holdLimits()
	ctx := context.Background()
	for range 6 {
		h.delay(ctx, "a", 'H', 10)
	}
	after := h.after
	h.after = func(time.Duration) (<-chan time.Time, func()) { return nil, func() {} }
	ended, end := context.WithCancel(ctx)
	end()
	for range 300 {
		if !h.open("a") {
			t.Fatal("refused")
		}
		if h.delay(ended, "a", 'H', 10) {
			t.Fatal("passed on after its connection ended")
		}
		h.close("a")
	}
	h.after = after
	done := make(chan bool)
	go func() { done <- h.delay(ctx, "a", 'H', 10) }()
	h.delayed(t, 5*time.Second)
	h.release(t)
	<-done
}

// What waits is bounded by what the connections of an address can have
// waiting.
func TestLimitsCapTheDebt(t *testing.T) {
	h := holdLimits()
	var longest time.Duration
	h.after = func(d time.Duration) (<-chan time.Time, func()) {
		longest = max(longest, d)
		due := make(chan time.Time)
		close(due)
		return due, func() {}
	}
	for _, c := range []struct {
		kind byte
		n    int
		most time.Duration
	}{{'H', 10, 40 * time.Second}, {'m', 1, 8 * time.Second}} {
		longest = 0
		for range 300 {
			h.delay(context.Background(), "a", c.kind, c.n)
		}
		if longest != c.most {
			t.Errorf("%c: waited %v at the longest, want %v", c.kind, longest, c.most)
		}
	}
}

// A discard for the duty cycle has the budget read again where it is old,
// so that the proxy does not discard on after the duty cycle has fallen.
func TestProxyReadsTheBudgetAgainAfterADiscard(t *testing.T) {
	for _, c := range []struct {
		name string
		wait time.Duration
		read bool
	}{{"an old budget", time.Millisecond, true}, {"a fresh one", time.Hour, false}} {
		t.Run(c.name, func(t *testing.T) {
			fc, p, cl, ctx := setup(t)
			p.opts.Queue = engine.NewQueue(cl, engine.Options{Gap: time.Millisecond, DutyWait: c.wait})
			go p.opts.Queue.Run(ctx)
			fc.SetDuty(85)
			teach(t, ctx, p, cl, 85)
			testkit.Eventually(t, "the budget a moment old", func() bool { return time.Since(cl.Budget().UpdatedAt) > time.Millisecond })
			l := limitedProxy(t, p, ctx)
			conn, r := greetedClient(t, p, l.ln)
			fc.SetDuty(10) // what the next greeting says
			cmd := cube.Message{Type: 's', Data: "AARAAAAACgENBgA="}
			if s := sendLine(t, conn, r, cmd); strings.Split(s.Data, ",")[1] != "1" {
				t.Fatalf("answered %s", s)
			}
			if !c.read {
				p.opts.Queue.Enqueue(engine.Command{Priority: engine.PriorityLow, Passthrough: true, Lines: []cube.Message{cube.CmdGetNTP}}).Wait(ctx)
				if n := fc.Connections(); n != 1 || cl.Budget().DutyCyclePct != 85 {
					t.Fatalf("%d connections, duty %d %%", n, cl.Budget().DutyCyclePct)
				}
				return
			}
			testkit.Eventually(t, "the budget read again", func() bool { return cl.Budget().DutyCyclePct == 10 })
			if s := sendLine(t, conn, r, cmd); strings.Split(s.Data, ",")[1] != "0" {
				t.Fatalf("answered %s once the duty cycle had fallen", s)
			}
		})
	}
}

// A client that leaves while the Cube is down frees its connection at
// once, not when the wait for the Cube runs out.
func TestProxyFreesTheSlotOfAClientGoneWhileTheCubeIsDown(t *testing.T) {
	fc, p, cl, ctx := setup(t)
	p.opts.ConnectWait = time.Hour
	l := limitedProxy(t, p, ctx)
	fc.Pause()
	testkit.Eventually(t, "the loss", func() bool { return !cl.Connected() })
	from := l.evs.Mark()
	for range 8 {
		conn, err := net.DialTimeout("tcp", l.ln.Addr().String(), testkit.Scale(5*time.Second))
		if err != nil {
			t.Fatal(err)
		}
		conn.Close()
	}
	l.evs.AwaitN(t, from, "the clients gone", 8, ofKind(EventDisconnected))
	l.evs.HasNot(t, from, "a client turned away", ofKind(EventRefused))
}
