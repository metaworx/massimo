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
// The port is held by a TCP socket that is bound and never listens, so
// that no other program takes it. A listener closed to leave its port
// behind does not hold that: another package's test, running beside this
// one, can take the port and answer where the test expects a refusal, as
// a test server whose old port was taken answered 404. The socket is
// closed at the test's end (t.Cleanup), and the port is free again.
//
// Where the platform has no such socket (neither unix nor Windows) the
// address is that of a listener closed at once, which holds nothing.
func RefusedAddr(t testing.TB) string {
	t.Helper()
	addr, release, err := holdRefused()
	if err != nil {
		t.Fatalf("testkit: refused address: %v", err)
	}
	t.Cleanup(release)
	return addr
}
