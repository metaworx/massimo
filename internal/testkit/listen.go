// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"errors"
	"math/rand/v2"
	"net"
	"strconv"
	"sync"
	"syscall"
	"testing"
)

// Listen returns a TCP listener on the loopback, at a port the system
// chose, open until the test ends, for the test to hand on: to a fake
// Cube (fakecube's Serve), to a product's listen hook. The port is the
// test's while the listener is open, so that nothing else takes it, as
// another program can between a listener closed and one opened on its
// port. A product that closes the listener it was handed frees the port;
// the test's end closes it where it did not.
func Listen(t testing.TB) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("testkit: listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	return ln
}

// Closed reports whether the listener ln is closed: where a product was
// to stop listening, the check is on the listener it was handed or
// opened, not a dial of its port. A port a product has given up is
// nobody's, so another program can take it (as the next test's listener
// does), and a dial then connects, and says nothing of the product.
// Closed asks the listener's own socket, touches no deadline and
// accepts nothing, so that it can be asked while the listener is open
// and in use, and returns at once. It fails the test for a listener that
// does not give its socket (a TLS listener: ask the one it wraps). The
// listener of a kept port (Ports.Keep) is closed where the product
// closed it, though the port's socket stays the test's: it says so
// itself.
func Closed(t testing.TB, ln net.Listener) bool {
	t.Helper()
	if k, ok := ln.(interface{ isClosed() bool }); ok {
		return k.isClosed()
	}
	sc, ok := ln.(syscall.Conn)
	if !ok {
		t.Fatalf("testkit: %T gives no socket to ask whether it is closed", ln)
	}
	rc, err := sc.SyscallConn()
	if err != nil {
		t.Fatalf("testkit: socket of %T: %v", ln, err)
	}
	err = rc.Control(func(uintptr) {})
	if err != nil && !errors.Is(err, net.ErrClosed) {
		t.Fatalf("testkit: asking %T whether it is closed: %v", ln, err)
	}
	return err != nil
}

// ListenPacket returns a UDP socket on the loopback's IPv4 address, at a
// port the system chose, open until the test ends: an address that
// takes datagrams and answers none, held for the test, or a socket to
// hand on, as Listen's listener.
func ListenPacket(t testing.TB) net.PacketConn {
	t.Helper()
	pc, err := net.ListenPacket("udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("testkit: listen: %v", err)
	}
	t.Cleanup(func() { pc.Close() })
	return pc
}

// The ports FreeAddr chooses from.
const freeAddrFirst, freeAddrPorts = 20000, 10000

// FreeAddr returns an address of the loopback that was free a moment ago,
// for a product that takes an address alone, where the test can hand it
// no listener (Listen) and no listen hook (Ports): the built binary's
// -proxy, the Windows service's -listen. Its port lies below those the
// system chooses from for a listener at port 0 and for an outgoing
// connection (from 32768 on Linux, 49152 on macOS and Windows), so that
// neither the product's other listeners nor another test is given it
// before the product listens on it. A port from there, learnt from a
// listener closed, went to the product's own API listener at port 0. A
// program that asks for that very port can still take it.
func FreeAddr(t testing.TB) string {
	t.Helper()
	var err error
	for range 100 {
		var ln net.Listener
		port := strconv.Itoa(freeAddrFirst + rand.IntN(freeAddrPorts))
		if ln, err = net.Listen("tcp", net.JoinHostPort("127.0.0.1", port)); err != nil {
			continue
		}
		defer ln.Close()
		return ln.Addr().String()
	}
	t.Fatalf("testkit: no free port: %v", err)
	return ""
}

// udpHanded are the ports FreeUDPAddr has handed out in this process.
var (
	udpHandedMu sync.Mutex
	udpHanded   = map[int]bool{}
)

// FreeUDPAddr returns an address of the loopback where no UDP socket is,
// for a product that opens a socket there by the address alone and
// shares it with other programs (internal/sharedport): the server's
// discovery socket, Options.DiscoveryAddr. At port 0 such a socket can
// be given a port another one of the host holds: the system picks the
// port by chance, and two sockets that both set SO_REUSEADDR and
// SO_REUSEPORT never conflict, so that a datagram to the port, a Cube's
// answer, reaches one of the two by a hash of its sender, and one test's
// search lists another's Cubes. One pair in about 28,000 of such sockets
// open at once does it, and a run opens hundreds. The port here lies in
// FreeAddr's range, below those the system picks from for a socket at port
// 0, and none comes twice in the process, so that neither the system nor
// another test gives it away before the product opens it. A program that
// asks for that very port can still take it.
func FreeUDPAddr(t testing.TB) string {
	t.Helper()
	var err error
	for range 100 {
		port := freeAddrFirst + rand.IntN(freeAddrPorts)
		udpHandedMu.Lock()
		taken := udpHanded[port]
		udpHanded[port] = true
		udpHandedMu.Unlock()
		if taken {
			continue
		}
		var pc net.PacketConn
		if pc, err = net.ListenPacket("udp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(port))); err != nil {
			continue
		}
		addr := pc.LocalAddr().String()
		pc.Close()
		return addr
	}
	t.Fatalf("testkit: no free UDP port: %v", err)
	return ""
}

// BindOrSkip ends a test whose listen failed with err: it skips the test
// where the platform lacks the address, as macOS has 127.0.0.1 alone of
// the loopback's addresses, and fails it on any other error, such as a
// port another program holds, where the platform has what the test
// needs: a skip there would leave the run green with the test not run.
// A nil err ends nothing.
func BindOrSkip(t testing.TB, err error) {
	t.Helper()
	if err == nil {
		return
	}
	var errno syscall.Errno
	if errors.As(err, &errno) && (errno == syscall.EADDRNOTAVAIL || errno == wsaeAddrNotAvail) {
		t.Skipf("testkit: the platform lacks the address: %v", err)
	}
	t.Fatalf("testkit: listen: %v", err)
}

// wsaeAddrNotAvail is Windows' WSAEADDRNOTAVAIL, which package syscall
// does not name there.
const wsaeAddrNotAvail = syscall.Errno(10049)
