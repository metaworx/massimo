// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package testkit

import "testing"

// RefusedAddr returns an address of the loopback ("127.0.0.1:port") where
// a dial is refused, as at an address where nothing listens, and stays
// refused until the test ends: a Cube that is not there, a proxy that does
// not answer, a server that is down. The test dials it, or hands it to
// the product to dial; nothing ever answers.
//
// A TCP socket holds the port, so that the system gives it to no other
// socket that asks for any port (a bind to port 0, as another package's
// test makes for its listener) while the test runs. A listener closed to
// leave its port behind does not hold that: another package's test,
// running beside this one, can take the port and answer where the test
// expects a refusal, as a test server whose old port was taken answered
// 404. A bind at the address itself fails on Linux and Windows; on macOS
// and the BSDs it can succeed, where the holder is a connected stream
// socket (their bind check lets one share its address with a listener that
// sets SO_REUSEADDR, as Go's do). Nothing in the project binds a port it
// was not given, so the address stays refused. The socket is closed at the
// test's end (t.Cleanup), and the port is free again.
//
// How the socket holds the port differs by system, because a bound socket
// is not refused alike. On unix it is bound and connected to a second
// socket the helper holds: macOS and the BSDs drop a SYN at a port that a
// socket only binds, so that a dial times out, and answer a SYN at a
// connected socket's port with a reset, as Linux does at either. On
// Windows it is bound and never connects or listens: Windows answers a SYN
// at a bound port with a reset (after some retries, a second or two).
// Where the platform is neither unix nor Windows the address is that of a
// listener closed at once, which holds nothing.
func RefusedAddr(t testing.TB) string {
	t.Helper()
	addr, release, err := holdRefused()
	if err != nil {
		t.Fatalf("testkit: refused address: %v", err)
	}
	t.Cleanup(release)
	return addr
}
