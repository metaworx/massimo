// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

import (
	"crypto/tls"
	"testing"
	"time"
)

// The listener's configuration offers h2 and http/1.1, so that a client that
// offers either negotiates it and one that offers no ALPN negotiates none:
// the handover's refusal of a handshake with no ALPN (internal/server,
// atHome) reads exactly that, and a browser, which offers both, must pass.
func TestConfigNegotiatesALPN(t *testing.T) {
	t.Parallel()
	mem, err := NewMemory([]string{"home.example.invalid"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	ln, err := tls.Listen("tcp", "127.0.0.1:0", Config(mem))
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	got := make(chan string, 1)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				tc := c.(*tls.Conn)
				if tc.Handshake() == nil {
					got <- tc.ConnectionState().NegotiatedProtocol
				}
			}()
		}
	}()
	for name, c := range map[string]struct {
		offer []string
		want  string
	}{
		"no ALPN":             {offer: nil, want: ""},
		"http/1.1":            {offer: []string{"http/1.1"}, want: "http/1.1"},
		"h2 and http/1.1":     {offer: []string{"h2", "http/1.1"}, want: "h2"},
		"http/1.1 before h2":  {offer: []string{"http/1.1", "h2"}, want: "h2"},
		"h2 alone":            {offer: []string{"h2"}, want: "h2"},
		"an address, no SNI":  {offer: []string{"h2", "http/1.1"}, want: "h2"},
		"a name, with an SNI": {offer: []string{"h2", "http/1.1"}, want: "h2"},
	} {
		cfg := &tls.Config{InsecureSkipVerify: true, NextProtos: c.offer}
		if name == "a name, with an SNI" {
			cfg.ServerName = "home.example.invalid"
		}
		conn, err := tls.Dial("tcp", ln.Addr().String(), cfg)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		conn.Close()
		if seen := <-got; seen != c.want {
			t.Errorf("%s: the server negotiated %q, want %q", name, seen, c.want)
		}
	}
}
