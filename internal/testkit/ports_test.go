// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"errors"
	"net"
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
// are counted.
func TestPortsHoldAndTaken(t *testing.T) {
	t.Parallel()
	var p Ports
	held := p.Hold(t)
	ln, err := p.Listen(held)
	if err != nil || ln.Addr().String() != held {
		t.Fatalf("the held port: %v %v", ln, err)
	}
	acceptsOn(t, ln, held)
	if second, err := p.Listen(held); err == nil {
		second.Close()
		t.Fatal("a second listen at a held port the product has")
	}
	addr, give := p.Taken(t)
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
	other := Listen(t).Addr().String()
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
