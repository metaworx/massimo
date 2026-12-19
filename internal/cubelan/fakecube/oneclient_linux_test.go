// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package fakecube

import (
	"errors"
	"net"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// On Linux a refused client's dial times out, as against a Cube that
// holds another session (docs/cube-protocol.md, 2026-11-13), and a dial
// that waits while the slot frees connects within its timeout.
func TestSingleClientDialTimesOutOnLinux(t *testing.T) {
	t.Parallel()
	_, addr := startSingle(t, 0)
	first := dial(t, addr)
	start := time.Now()
	_, err := net.DialTimeout("tcp", addr, 400*time.Millisecond)
	var ne net.Error
	if !errors.As(err, &ne) || !ne.Timeout() {
		t.Fatalf("second dial: %v after %v, want a timeout", err, time.Since(start))
	}

	go func() {
		// Built by hand, not through Scale: a pace against the kernel's SYN
		// retransmit, which does not stretch with the scale; the slot is
		// meant to be free before the first one, at a second.
		time.Sleep(300 * time.Millisecond)
		first.conn.Close()
	}()
	// The kernel sends the SYN again after a second, a third and a seventh;
	// the slot is free by the first, and a late closer is met by one of the
	// others, which the dial's time must outlast.
	conn, err := net.DialTimeout("tcp", addr, testkit.Scale(8*time.Second))
	if err != nil {
		t.Fatalf("dial while the slot frees: %v", err)
	}
	conn.Close()
}
