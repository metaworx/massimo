// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"errors"
	"net"
	"strings"
	"testing"
	"time"
)

// acceptsOn dials addr and fails the test unless ln accepts the client.
func acceptsOn(t *testing.T, ln net.Listener, addr string) {
	t.Helper()
	got := make(chan error, 1)
	go func() {
		c, err := ln.Accept()
		if c != nil {
			c.Close()
		}
		got <- err
	}()
	c, err := net.DialTimeout("tcp", addr, Scale(time.Second))
	if err != nil {
		t.Fatalf("dial %s: %v", addr, err)
	}
	defer c.Close()
	select {
	case err := <-got:
		if err != nil {
			t.Fatalf("accept at %s: %v", addr, err)
		}
	case <-time.After(Scale(5 * time.Second)):
		t.Fatalf("no accept at %s", addr)
	}
}

// A held port goes to the first listen at it, a taken one only once it is
// given, and any other address listens as net.Listen does; the listens
// are counted. The test holds its three ports before the first close.
func TestPortsHoldAndTaken(t *testing.T) {
	t.Parallel()
	var p Ports
	held := p.Hold(t)
	addr, give := p.Taken(t)
	other := Listen(t).Addr().String() // a port the test holds outside Ports
	ln, err := p.Listen(held)
	if err != nil || ln.Addr().String() != held {
		t.Fatalf("the held port: %v %v", ln, err)
	}
	acceptsOn(t, ln, held)
	if second, err := p.Listen(held); err == nil {
		second.Close()
		t.Fatal("a second listen at a held port the product has")
	}
	if ln, err := p.Listen(addr); err == nil {
		ln.Close()
		t.Fatal("a listen at a taken port before it is given")
	}
	give()
	if ln, err := p.Listen(addr); err != nil || ln.Addr().String() != addr {
		t.Fatalf("the taken port once given: %v %v", ln, err)
	} else {
		ln.Close()
	}
	if p.Listens(held) != 2 || p.Listens(addr) != 2 {
		t.Fatalf("listens: %d at the held port, %d at the taken one", p.Listens(held), p.Listens(addr))
	}
	if ln, err := p.Listen(other); err == nil {
		ln.Close()
		t.Fatal("a listen at a port the test holds outside Ports")
	}
}

// A kept port goes to each listen while none of its listeners is open:
// the product's close wakes its accept, which fails as a closed
// listener's, and hands the port back for the next listen, whose
// listener accepts on the same port.
func TestPortsKeep(t *testing.T) {
	t.Parallel()
	var p Ports
	addr := p.Keep(t)
	for i := range 3 {
		ln, err := p.Listen(addr)
		if err != nil || ln.Addr().String() != addr {
			t.Fatalf("listen %d: %v %v", i, ln, err)
		}
		if second, err := p.Listen(addr); err == nil {
			second.Close()
			t.Fatalf("listen %d: a second listen while the first is open", i)
		}
		acceptsOn(t, ln, addr)
		woken := make(chan error, 1)
		go func() { _, err := ln.Accept(); woken <- err }()
		// Built by hand, not through Eventually: nothing shows that the accept
		// goroutine is blocked, and an Accept counter in the kit's keptListener
		// would show it.
		time.Sleep(10 * time.Millisecond)
		if err := ln.Close(); err != nil {
			t.Fatalf("close %d: %v", i, err)
		}
		select {
		case err := <-woken:
			if !errors.Is(err, net.ErrClosed) {
				t.Fatalf("the accept after close %d: %v", i, err)
			}
		case <-time.After(Scale(5 * time.Second)):
			t.Fatalf("the accept not woken by close %d", i)
		}
		if _, err := ln.Accept(); !errors.Is(err, net.ErrClosed) {
			t.Fatalf("an accept after close %d: %v", i, err)
		}
	}
	if n := p.Listens(addr); n != 6 {
		t.Fatalf("listens: %d", n)
	}
}

// Closed says whether the product closed the listener the last listen
// at an address got: a held port's, a kept port's, whose port stays the
// test's after the close, and again for the listener of the next listen;
// an address where no listen got a listener of the test fails the test
// and names it. The test holds every port it needs before the first
// close: the system can give the port of a listener closed to the next
// listener that asks for any port (as Windows has done), and Closed
// answers by address, so that a port got so would still have the listener
// of its earlier use handed out at it.
func TestPortsClosed(t *testing.T) {
	t.Parallel()
	var p Ports
	noListener := func(addr string) {
		t.Helper()
		failed := FailureOf(t, func(tb testing.TB) { p.Closed(tb, addr) })
		if !strings.Contains(failed, addr) || !strings.Contains(failed, "no listener of the test was handed out") {
			t.Errorf("failure %q, want one that names %s and that no listener was handed out there", failed, addr)
		}
	}

	// All four open at once, so that no two are the same port.
	held := p.Hold(t)
	taken, give := p.Taken(t)
	outside := Listen(t).Addr().String() // a port the test holds outside Ports
	kept := p.Keep(t)

	noListener(held) // held, not yet listened at
	ln, err := p.Listen(held)
	if err != nil {
		t.Fatal(err)
	}
	if p.Closed(t, held) {
		t.Error("a held port's listener is closed while the product has it")
	}
	ln.Close()
	if !p.Closed(t, held) {
		t.Error("a held port's listener is open after the product's close")
	}

	if ln, err := p.Listen(taken); err == nil {
		ln.Close()
		t.Fatal("a listen at a taken port before it is given")
	}
	noListener(taken) // the listen failed: the test still holds the port
	give()
	if ln, err = p.Listen(taken); err != nil {
		t.Fatal(err)
	}
	if p.Closed(t, taken) {
		t.Error("a taken port's listener is closed while the product has it")
	}
	ln.Close()
	if !p.Closed(t, taken) {
		t.Error("a taken port's listener is open after the product's close")
	}

	noListener(outside) // a port the test holds outside Ports
	noListener(kept)    // kept, not yet listened at
	for i := range 2 {
		ln, err := p.Listen(kept)
		if err != nil {
			t.Fatalf("listen %d at the kept port: %v", i, err)
		}
		if p.Closed(t, kept) {
			t.Errorf("listen %d: the kept port's listener is closed while the product has it", i)
		}
		ln.Close()
		if !p.Closed(t, kept) {
			t.Errorf("listen %d: the kept port's listener is open after the product's close", i)
		}
		// The port stays the test's after the close: no other listener
		// takes it, and Closed's answer is the listener's, not the port's.
		if other, err := net.Listen("tcp", kept); err == nil {
			other.Close()
			t.Fatalf("listen %d: another listener took the kept port after the close", i)
		}
	}
}
