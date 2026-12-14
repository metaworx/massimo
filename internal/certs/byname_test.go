// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

import (
	"context"
	"crypto/tls"
	"slices"
	"testing"
	"time"
)

// publicNamed is a public certificate's source for the names, as ACME's
// and DNS-01's are.
type publicNamed struct {
	*Memory
	names []string
}

func (p publicNamed) Covers(name string) bool { return coversName(p.names, name) }
func (p publicNamed) Has(name string) bool    { return p.Covers(name) }
func (p publicNamed) OnChange(func())         {}

// The names of the public certificate get that one, a wildcard covering
// one label; every other name, an address, even one the public source
// says it covers, and no name get the box's own. What was shown is
// recorded on the connection's record.
func TestByName(t *testing.T) {
	t.Parallel()
	box, err := NewMemory([]string{"box.example.invalid"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	own, err := NewMemory([]string{"massimo.example.net"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	b := NewByName(box, publicNamed{own, []string{"massimo.example.net", "*.home.example.net", "192.0.2.7"}})
	for name, public := range map[string]bool{
		"massimo.example.net": true, "MASSIMO.Example.Net": true, "a.home.example.net": true,
		"home.example.net": false, "a.b.home.example.net": false, "box.example.invalid": false,
		"192.0.2.7": false, "": false,
	} {
		rec := &Record{}
		cert, err := b.ConnConfig(Config(b), rec).GetCertificate(&tls.ClientHelloInfo{ServerName: name})
		if err != nil {
			t.Fatal(name, err)
		}
		want := box.cert
		if public {
			want = own.cert
		}
		shown, ok := ShownFrom(WithRecord(context.Background(), rec))
		if cert != want || !ok || shown.Public != public || shown.Status.Fingerprint != Fingerprint(want.Certificate[0]) {
			t.Errorf("%q: public %v recorded %v %+v", name, cert == own.cert, ok, shown)
		}
	}
	if names := b.Names(); !slices.Equal(names, []string{"box.example.invalid", "massimo.example.net"}) {
		t.Errorf("names of both: %v", names)
	}
	if _, ok := ShownFrom(context.Background()); ok {
		t.Error("a certificate shown on a plain connection")
	}
}
