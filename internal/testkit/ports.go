// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"net"
	"sync"
	"testing"
	"time"
)

// Ports hands a product's listen hook (Listen; the server's
// Options.ProxyListen) listeners the test holds, so that no other
// program takes a port between the test's choice of it and the
// product's listen, as one can where the test closes a listener for its
// port and the product opens another.
//
// A port held with Hold goes to the first listen at its address, and is
// the product's from then on. One held with Taken only once the test
// gives it, the listens before failing as at a port another program
// holds, since the test holds it. One held with Keep stays the test's to
// its end: each listen while no listener of it is open gets it, and the
// product's close hands it back for the next listen, so that a test can
// stop a server and start another on the same port. Any other address
// listens as net.Listen does. The listens at each address are counted
// (Listens), so that a test can see that a product tries no more, and
// the listener a listen got is asked whether the product closed it
// (Closed), which a dial of the freed port cannot say: another program
// can take it.
//
// The zero Ports is ready to use, from any goroutine.
type Ports struct {
	mu    sync.Mutex
	held  map[string]*heldPort
	gave  map[string]net.Listener // the listener of each address's last listen the test handed out
	tries map[string]int
}

// heldPort is a listener a test holds for a product: whether the test
// gave it yet, whether it is kept (Keep), and the last listener a listen
// got of it, while the port is kept.
type heldPort struct {
	ln    net.Listener
	given bool
	kept  bool
	last  *keptListener
}

// Hold holds a port of the loopback for the product's first listen at
// it, and returns its address.
func (p *Ports) Hold(t testing.TB) string {
	t.Helper()
	addr, give := p.Taken(t)
	give()
	return addr
}

// Taken holds a port of the loopback that the product's listen gets once
// give is called, and returns its address.
func (p *Ports) Taken(t testing.TB) (addr string, give func()) {
	t.Helper()
	h := &heldPort{ln: Listen(t)}
	addr = p.add(h)
	return addr, func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		h.given = true
	}
}

// Keep holds a port of the loopback for the test's whole run, and
// returns its address: each listen at it gets it while no listener of it
// is open, and the product's close hands it back to the test. A client
// that dials the port while no listener of it is open waits in the
// port's queue for the next listen, where at a port nothing holds its
// dial would be refused.
func (p *Ports) Keep(t testing.TB) string {
	t.Helper()
	ln := Listen(t)
	if _, ok := ln.(*net.TCPListener); !ok {
		t.Fatalf("testkit: a kept port needs a TCP listener, got %T", ln)
	}
	return p.add(&heldPort{ln: ln, given: true, kept: true})
}

// add records a held port, and returns its address.
func (p *Ports) add(h *heldPort) string {
	addr := h.ln.Addr().String()
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.held == nil {
		p.held = map[string]*heldPort{}
	}
	p.held[addr] = h
	return addr
}

// Listens is how many listens came at addr so far.
func (p *Ports) Listens(addr string) int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.tries[addr]
}

// Listen is the product's listen hook: the listener held at addr once it
// is given (a Hold's once, a Keep's while none of it is open), and
// net.Listen's otherwise, which fails where the test or the product
// holds the port.
func (p *Ports) Listen(addr string) (net.Listener, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.tries == nil {
		p.tries = map[string]int{}
	}
	p.tries[addr]++
	h := p.held[addr]
	switch {
	case h == nil || !h.given:
		return net.Listen("tcp", addr) // where the test holds the port, it fails
	case !h.kept:
		delete(p.held, addr)
		p.handed(addr, h.ln)
		return h.ln, nil
	}
	if h.last != nil {
		if !h.last.isClosed() {
			return net.Listen("tcp", addr) // it fails: the port is the product's
		}
		// The last listener's accept, woken by its close, ends before
		// the port takes a new one.
		h.last.accepting.Wait()
	}
	tl := h.ln.(*net.TCPListener)
	if err := tl.SetDeadline(time.Time{}); err != nil {
		return nil, err
	}
	h.last = &keptListener{TCPListener: tl}
	p.handed(addr, h.last)
	return h.last, nil
}

// handed records the listener a listen at addr got from the test, for
// Closed; the caller holds p.mu.
func (p *Ports) handed(addr string, ln net.Listener) {
	if p.gave == nil {
		p.gave = map[string]net.Listener{}
	}
	p.gave[addr] = ln
}

// Closed reports whether the listener the product's last listen got at
// addr from the test is closed: the check that a product stopped
// listening, where a dial of the port would not show it, since the
// product's close frees a held port for any program. At a kept port the
// listener is the one the last listen got, closed where the product
// closed it, though the port stays the test's (Keep). It fails the test,
// naming addr, where no listen got a listener of the test at addr yet:
// a port not held, one not given, one a Keep's listen has not met, or
// one whose listen failed.
func (p *Ports) Closed(t testing.TB, addr string) bool {
	t.Helper()
	p.mu.Lock()
	ln := p.gave[addr]
	p.mu.Unlock()
	if ln == nil {
		t.Fatalf("testkit: no listener of the test was handed out at %s", addr)
	}
	return Closed(t, ln)
}

// keptListener is a kept port's listener as a product gets it: its close
// wakes its accept and hands the port back, the port's socket staying
// open.
type keptListener struct {
	*net.TCPListener
	mu        sync.Mutex
	closed    bool
	inAccept  int // the calls inside Accept, past the closed check
	accepting sync.WaitGroup
}

// isClosed reports whether the product closed the listener.
func (k *keptListener) isClosed() bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	return k.closed
}

// Accept accepts on the port until the listener's close, then fails as
// a closed listener's does; a client accepted as it closes is closed.
func (k *keptListener) Accept() (net.Conn, error) {
	k.mu.Lock()
	if k.closed {
		k.mu.Unlock()
		return nil, k.closedErr()
	}
	k.accepting.Add(1)
	k.inAccept++
	k.mu.Unlock()
	defer func() {
		k.mu.Lock()
		k.inAccept--
		k.mu.Unlock()
		k.accepting.Done()
	}()
	c, err := k.TCPListener.Accept()
	if k.isClosed() {
		if c != nil {
			c.Close()
		}
		return nil, k.closedErr()
	}
	return c, err
}

// Close wakes the listener's accept and hands the port back; the port's
// socket stays open, the test's.
func (k *keptListener) Close() error {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.closed {
		return k.closedErr()
	}
	k.closed = true
	return k.TCPListener.SetDeadline(time.Unix(1, 0))
}

// closedErr is the error of a closed listener, as net's.
func (k *keptListener) closedErr() error {
	return &net.OpError{Op: "accept", Net: "tcp", Addr: k.Addr(), Err: net.ErrClosed}
}
