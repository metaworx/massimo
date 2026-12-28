// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/testkit"
)

// A Cube's listeners share the limits of a client's address, and the
// proxy's duty cycle is its own, not the queue's.
func TestProxyListenersOfACubeShareTheLimits(t *testing.T) {
	t.Parallel()
	ports := &testkit.Ports{}
	first, second := ports.Hold(t), ports.Hold(t)
	rg := startServer(t, withOptions(Options{Queue: engine.Options{Gap: time.Millisecond, MaxDutyPct: 50},
		Proxy: []ProxyListener{{Addr: first}, {Addr: second}}}), listenOn(ports))
	rg.fc.SetDuty(60)
	a, ar := proxyClient(t, first)
	b, br := proxyClient(t, second)
	discarded := func(s string) bool { return strings.Split(s, ",")[1] == "1" }
	send := func(c interface{ Write([]byte) (int, error) }, read func() (string, error)) string {
		t.Helper()
		if _, err := c.Write([]byte("s:AARAAAAACgENBgA=\r\n")); err != nil {
			t.Fatal(err)
		}
		s, err := read()
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	fromA := func() (string, error) { m, err := ar.Read(); return m.Data, err }
	fromB := func() (string, error) { m, err := br.Read(); return m.Data, err }
	for i := range 30 {
		// The first 30 go at 60 %, above the queue's limit of 50 %.
		if s := send(a, fromA); discarded(s) {
			t.Fatalf("command %d discarded: %s", i+1, s)
		}
	}
	if s := send(b, fromB); !discarded(s) {
		t.Fatalf("the 31st command, on the other listener, was taken: %s", s)
	}
}
