// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import (
	"errors"
	"net"
	"runtime"
	"syscall"
	"testing"
	"time"
)

// wsaeConnRefused is Windows' WSAECONNREFUSED, which package syscall does
// not name there.
const wsaeConnRefused = syscall.Errno(10061)

// refusal reports whether err is the refusal of a dial, by the system's
// errno: ECONNREFUSED, and on Windows WSAECONNREFUSED.
func refusal(err error) bool {
	if runtime.GOOS == "windows" {
		return errors.Is(err, wsaeConnRefused)
	}
	return errors.Is(err, syscall.ECONNREFUSED)
}

// looseBinds are the systems whose bind check lets a listener that sets
// SO_REUSEADDR, as Go's do, bind a port that a connected stream socket
// holds: it refuses a bind at a port a stream socket holds only where that
// socket has no foreign address, and RefusedAddr's socket has one on unix.
// The test does not ask a bind at the address to fail there. A bind to port
// 0 still never gives the port away, and nothing binds a port it was not
// given.
var looseBinds = map[string]bool{"darwin": true, "freebsd": true, "netbsd": true, "openbsd": true, "dragonfly": true}

// RefusedAddr's address is on the loopback, refuses a dial with the
// system's refusal, holds its port against a listener at the address
// while the test runs (but on the systems of looseBinds), differs from the
// next call's, and frees the port at the test's end.
func TestRefusedAddr(t *testing.T) {
	t.Parallel()
	var addr string
	t.Run("held", func(t *testing.T) {
		addr = RefusedAddr(t)
		host, port, err := net.SplitHostPort(addr)
		if err != nil || host != "127.0.0.1" || port == "0" {
			t.Fatalf("the address %q (host %q, port %q): %v, want 127.0.0.1 and a port", addr, host, port, err)
		}
		conn, err := net.DialTimeout("tcp", addr, Scale(10*time.Second))
		if err == nil {
			conn.Close()
			t.Fatalf("a dial to %s was answered", addr)
		}
		if !refusal(err) {
			t.Fatalf("a dial to %s failed, but not as refused: %v", addr, err)
		}
		if looseBinds[runtime.GOOS] {
			t.Logf("a bind at %s is not checked on %s: the system lets a listener that sets SO_REUSEADDR bind beside a connected socket; what holds is the system's choice of a port", addr, runtime.GOOS)
		} else if ln, err := net.Listen("tcp", addr); err == nil {
			ln.Close()
			t.Fatalf("a listener took %s while the test holds it", addr)
		}
		if other := RefusedAddr(t); other == addr {
			t.Fatalf("two calls gave one address, %s", addr)
		}
	})
	Eventually(t, "the port free again at the test's end", func() bool {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			return false
		}
		ln.Close()
		return true
	})
}
