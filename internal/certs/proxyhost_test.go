// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

import (
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// proxyCertFile writes a certificate of the proxy, made now, with the DNS
// names, the addresses and the Common Name given, and returns its path.
func proxyCertFile(t *testing.T, dir, name, cn string, dns []string, ips ...string) string {
	t.Helper()
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: cn}, DNSNames: dns,
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature}
	for _, ip := range ips {
		tmpl.IPAddresses = append(tmpl.IPAddresses, net.ParseIP(ip))
	}
	key := newKey(t)
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// The host name the link takes from the proxy's certificate files: the DNS
// names of their Subject Alternative Names, no wildcard among them, no
// address, no Common Name, when they are exactly one name in all; else
// none, and why where that is the certificates' doing.
func TestProxyHost(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	one := proxyCertFile(t, dir, "one.pem", "", []string{"heating.example.invalid"})
	again := proxyCertFile(t, dir, "again.pem", "", []string{"Heating.Example.Invalid"})
	other := proxyCertFile(t, dir, "other.pem", "", []string{"other.example.invalid"})
	two := proxyCertFile(t, dir, "two.pem", "", []string{"heating.example.invalid", "www.example.invalid"})
	repeated := proxyCertFile(t, dir, "repeated.pem", "", []string{"heating.example.invalid", "HEATING.example.invalid"})
	wild := proxyCertFile(t, dir, "wild.pem", "", []string{"*.example.invalid"})
	oneWild := proxyCertFile(t, dir, "onewild.pem", "", []string{"*.example.invalid", "heating.example.invalid"})
	twoWild := proxyCertFile(t, dir, "twowild.pem", "", []string{"*.example.invalid", "a.example.invalid", "b.example.invalid"})
	ipOnly := proxyCertFile(t, dir, "ip.pem", "", nil, "192.0.2.7")
	ipAndName := proxyCertFile(t, dir, "ipname.pem", "", []string{"heating.example.invalid"}, "192.0.2.7")
	ipDNS := proxyCertFile(t, dir, "ipdns.pem", "", []string{"192.0.2.7"})
	none := proxyCertFile(t, dir, "none.pem", "", nil)
	cnOnly := proxyCertFile(t, dir, "cn.pem", "cn.example.invalid", nil)
	cnAndName := proxyCertFile(t, dir, "cnname.pem", "cn.example.invalid", []string{"heating.example.invalid"})
	oddName := proxyCertFile(t, dir, "odd.pem", "", []string{"a/b.example.invalid"})
	missing := filepath.Join(dir, "missing.pem")
	text := filepath.Join(dir, "text.pem")
	if err := os.WriteFile(text, []byte("no PEM at all"), 0o600); err != nil {
		t.Fatal(err)
	}
	const name = "heating.example.invalid"
	for _, c := range []struct {
		what  string
		paths []string
		host  string
		why   string
	}{
		{"one name", []string{one}, name, ""},
		{"a name in capitals is the same name", []string{again}, name, ""},
		{"two files with one name", []string{one, again}, name, ""},
		{"a name twice in a file", []string{repeated}, name, ""},
		{"an address and a name", []string{ipAndName}, name, ""},
		{"a Common Name and a name: the name", []string{cnAndName}, name, ""},
		{"one name and a wildcard", []string{oneWild}, name, ""},
		{"a wildcard file and a file with one name", []string{wild, one}, name, ""},
		{"an unreadable file beside one with a name", []string{missing, one}, name, ""},
		{"two names", []string{two}, "", ProxyHostSeveral},
		{"two files with a name each", []string{one, other}, "", ProxyHostSeveral},
		{"two names and a wildcard", []string{twoWild}, "", ProxyHostSeveral},
		{"a wildcard only", []string{wild}, "", ProxyHostWildcard},
		{"two files of a wildcard", []string{wild, wild}, "", ProxyHostWildcard},
		{"an address only", []string{ipOnly}, "", ""},
		{"an address written as a DNS name", []string{ipDNS}, "", ""},
		{"no DNS name", []string{none}, "", ""},
		{"a Common Name only", []string{cnOnly}, "", ""},
		{"a name no host has", []string{oddName}, "", ""},
		{"an unreadable file", []string{missing}, "", ""},
		{"a file of no certificate", []string{text}, "", ""},
		{"a directory", []string{dir}, "", ""},
		{"no file", nil, "", ""},
	} {
		host, why := ProxyHost(c.paths)
		if host != c.host || why != c.why {
			t.Errorf("%s: %q, %q, want %q, %q", c.what, host, why, c.host, c.why)
		}
	}
	// a certificate renewed in its file is read at the time it is asked
	renewed := filepath.Join(dir, "renewed.pem")
	b, err := os.ReadFile(one)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(renewed, b, 0o600); err != nil {
		t.Fatal(err)
	}
	p := NewProxyCerts([]string{renewed}, nil)
	if host, _ := p.Host(); host != name {
		t.Fatalf("before the renewal: %q", host)
	}
	if b, err = os.ReadFile(other); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(renewed, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if host, _ := p.Host(); host != "other.example.invalid" {
		t.Errorf("after the renewal: %q", host)
	}
	if host, why := (*ProxyCerts)(nil).Host(); host != "" || why != "" {
		t.Errorf("no files: %q, %q", host, why)
	}
}
