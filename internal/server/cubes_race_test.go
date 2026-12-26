// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"net"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/testkit"
)

// Two POSTs for one serial at the same time: one 201, one 409, and one
// runtime for the Cube.
func TestConcurrentAddCube(t *testing.T) {
	r := startServer(t, stored())
	ts, s, st := r.ts, r.s, r.st
	before, _, _ := st.Cube(context.Background(), "KEQ0000100")
	if code, _ := do(t, ts, "DELETE", "/api/v1/cubes/KEQ0000100", ""); code != 200 {
		t.Fatal(code)
	}
	body := `{"serial":"KEQ0000100","address":"` + before.Address + `"}`
	replies := make([]reply, 2)
	var wg sync.WaitGroup
	for i := range replies {
		wg.Add(1)
		go func() { defer wg.Done(); replies[i] = tryDo(ts, "POST", "/api/v1/cubes", body) }()
	}
	wg.Wait()
	var codes []int
	for _, a := range replies {
		if a.err != nil {
			t.Fatal(a.err)
		}
		codes = append(codes, a.code)
	}
	sort.Ints(codes)
	if codes[0] != 201 || codes[1] != 409 {
		t.Fatalf("codes %v", codes)
	}
	n := 0
	for _, rt := range s.runtimes() {
		if rt.cubeSerial() == "KEQ0000100" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d runtimes for the Cube", n)
	}
}

// A proxy address whose port is taken starts nothing: it is not listed
// as listening, and the server goes on.
func TestProxyPortInUse(t *testing.T) {
	t.Parallel()
	ports := &testkit.Ports{}
	ts := startServer(t, stored(), listenOn(ports)).ts
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()
	code, out := do(t, ts, "PUT", "/api/v1/cubes/KEQ0000100", `{"proxy_address":"`+taken.Addr().String()+`"}`)
	if code != 200 || out["proxy_listening"] != nil {
		t.Fatalf("put %d %v", code, out)
	}
	free := ports.Hold(t)
	if code, out := do(t, ts, "PUT", "/api/v1/cubes/KEQ0000100", `{"proxy_address":"`+free+`"}`); code != 200 || len(out["proxy_listening"].([]any)) != 1 {
		t.Fatalf("put %d %v", code, out)
	}
	greetingAt(t, free)
}

// Once Run's context is done, nothing new starts.
func TestNothingStartsAfterRun(t *testing.T) {
	t.Parallel()
	s := New(Options{})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.Run(ctx); close(done) }()
	testkit.Eventually(t, "Run's start", func() bool { return s.track() != nil })
	s.wg.Done() // the probe above was counted
	cancel()
	<-done
	if s.track() != nil {
		t.Fatal("a goroutine was counted after the end of Run")
	}
	if s.startProxy(ProxyListener{Addr: "127.0.0.1:0"}) {
		t.Fatal("a proxy started after the end of Run")
	}
}

// A runtime is started once. addCube starts a Cube added while Run is
// starting, and Run's loop then meets it among the runtimes and starts it
// too: a second start would run a second client, queue and pump on one
// runtime, replace what stopRuntime stops, and let the two pumps write
// the log reference's maps together ("concurrent map writes"). The test
// makes the two starts one after the other: Run's own loop may start the
// runtime between them, which only shows the same.
func TestRuntimeStartsOnce(t *testing.T) {
	t.Parallel()
	r := startServer(t, withCubes())
	s := r.s
	testkit.Eventually(t, "Run's context", func() bool {
		s.mu.RLock()
		defer s.mu.RUnlock()
		return s.ctx != nil
	})
	rt := s.newRuntime(secondCube, secondCube.Addr) // nothing listens on it
	if err := s.register(rt); err != nil {
		t.Fatal(err)
	}
	doneOf := func() chan struct{} {
		rt.runMu.Lock()
		defer rt.runMu.Unlock()
		return rt.done
	}
	s.startRuntime(rt)
	first := doneOf()
	if first == nil {
		t.Fatal("the runtime was not started, though Run's context is set")
	}
	s.startRuntime(rt)
	if again := doneOf(); again != first {
		t.Fatal("the runtime was started a second time: its stop channel is another one")
	}
	stopped := make(chan struct{})
	go func() { s.stopRuntime(rt); close(stopped) }()
	closed := func(ch chan struct{}) func() bool {
		return func() bool {
			select {
			case <-ch:
				return true
			default:
				return false
			}
		}
	}
	testkit.Eventually(t, "the runtime's stop", closed(stopped))
	if !closed(first)() {
		t.Fatal("the runtime's goroutines did not end with its stop")
	}
	// Run ends only once every goroutine the server counted is done,
	// the second start's refused one included (stop fails the test where
	// Run does not end).
	r.stop()
}

// A Cube served by its address alone learns its serial when it connects,
// while a handler reads the serial (go test -race).
func TestSerialLearnedWhileRead(t *testing.T) {
	t.Parallel()
	// The Cube comes up only once the handlers read: its port is held,
	// and the client's first dial waits for the greeting.
	held, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	addr := held.Addr().String()
	fc := &fakecube.Server{Greeting: recorded(t)}
	defer fc.Close()
	ts := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")), withCubes(CubeConfig{Addr: addr})).ts
	stop := make(chan struct{})
	var wg sync.WaitGroup
	var answered [4]atomic.Int64 // each handler goroutine's answered PUTs
	for i := range answered {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				if _, _, err := testkit.TryRequest(ts.URL, "PUT", "/api/v1/cubes/"+addr, "secret", "{}", testkit.WithoutContentType()); err == nil {
					answered[i].Add(1)
				}
			}
		}()
	}
	defer func() { close(stop); wg.Wait() }()
	// The Cube comes up once all four are in their loop, each with a few
	// answers: the serial is then written while the handlers read it.
	testkit.Eventually(t, "the four PUT loops to run", func() bool {
		for i := range answered {
			if answered[i].Load() < 5 {
				return false
			}
		}
		return true
	})
	fc.Serve(held)
	testkit.Eventually(t, "the serial learned", func() bool {
		var cubes []cubeView
		getJSON(t, ts, "secret", "/api/v1/cubes", &cubes)
		for _, c := range cubes {
			if c.Serial == "KEQ0000100" && c.Connected {
				return true
			}
		}
		return false
	})
}

// A Cube served by its address that reports a serial another runtime
// serves already, one added by serial through the API meanwhile, does
// not take that runtime's place: it stops, as register refuses a second
// runtime for a serial, and the one added keeps the serial.
func TestLearnedSerialServedAlready(t *testing.T) {
	t.Parallel()
	// The Cube comes up only once the serial was added: its port is
	// held, and the client's first dial waits for the greeting.
	held, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer held.Close()
	addr := held.Addr().String()
	fc := &fakecube.Server{Greeting: recorded(t)}
	defer fc.Close()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")), withCubes(CubeConfig{Addr: addr}))
	ts, s := r.ts, r.s
	lookup := func(key string) *runtime {
		s.mu.RLock()
		defer s.mu.RUnlock()
		return s.cubes[key]
	}
	byAddr := lookup(strings.ToLower(addr))
	if code, text := callAPI(t, ts, "POST", "/api/v1/cubes", "secret", `{"serial":"KEQ0000100","address":"`+addr+`"}`); code != 201 {
		t.Fatalf("add: %d %s", code, text)
	}
	bySerial := lookup("keq0000100")
	if byAddr == nil || bySerial == nil || bySerial == byAddr {
		t.Fatalf("runtimes %p %p", byAddr, bySerial)
	}
	fc.Serve(held)
	testkit.Eventually(t, "the runtime by address stopped once it learned the serial", func() bool {
		return byAddr.cubeSerial() != "" && lookup(strings.ToLower(addr)) == nil
	})
	if got := lookup("keq0000100"); got != bySerial {
		t.Fatalf("the serial's runtime is the one by address (%p), not the one added (%p)", got, bySerial)
	}
	if lookup(strings.ToLower(addr)) != nil {
		t.Fatal("the runtime by address still served")
	}
}

// A listener whose start found its runtime before removeCube took that
// runtime out does not start on it: the check and the listener's place
// in s.proxies are under proxyMu, where removeCube marks the runtime,
// so that no proxy listens for a Cube no longer served.
func TestProxyNotStartedOnRemovedCube(t *testing.T) {
	t.Parallel()
	ports := &testkit.Ports{}
	r := startServer(t, listenOn(ports))
	pl := ProxyListener{Serial: "KEQ0000100", Addr: ports.Hold(t)}
	rt, err := r.s.proxyRuntime(pl) // the start's lookup, before the removal
	if err != nil || rt != r.rt {
		t.Fatalf("lookup: %p %v", rt, err)
	}
	r.s.removeCube(rt)
	if r.s.startProxyOn(rt, pl) {
		t.Fatal("a proxy started on a removed cube")
	}
	if st := r.s.proxyStatuses(); len(st) != 0 {
		t.Fatalf("listeners after the removal: %+v", st)
	}
}

// Run starts the proxy listeners before the Cubes' connections: the
// pump removes a runtime only once it has connected, so it finds that
// runtime's listeners to stop (plainServedAlready), where a listener
// started after the removal would fail its lookup. The listens and the
// dials are taken in their order through the server's hooks.
func TestRunListensBeforeDialing(t *testing.T) {
	t.Parallel()
	ports := &testkit.Ports{}
	addr := ports.Hold(t)
	var mu sync.Mutex
	var order []string
	note := func(what string) {
		mu.Lock()
		defer mu.Unlock()
		order = append(order, what)
	}
	startServer(t, withOptions(Options{Proxy: []ProxyListener{{Addr: addr}}}), editOptions(func(o *Options) {
		o.ProxyListen = func(a string) (net.Listener, error) { note("listen " + a); return ports.Listen(a) }
		o.cubeOptions = func(c *cubelan.Options) {
			c.Dialer = func(ctx context.Context, a string) (net.Conn, error) {
				note("dial")
				var d net.Dialer
				return d.DialContext(ctx, "tcp", a)
			}
		}
	}))
	mu.Lock()
	defer mu.Unlock()
	if len(order) < 2 || order[0] != "listen "+addr || order[1] != "dial" {
		t.Fatalf("listens and dials: %q", order)
	}
}
