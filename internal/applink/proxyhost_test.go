// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package applink

import (
	"slices"
	"testing"
)

// The public address is MASSIMO_PUBLIC_URL where it is set, whatever the
// proxy's certificates name and without reading them; else, where they
// name one host, https:// that host; else none, and why where it is theirs.
func TestPublic(t *testing.T) {
	t.Parallel()
	host := func(h, why string) func() (string, string) {
		return func() (string, string) { return h, why }
	}
	for _, c := range []struct {
		what, set string
		host      func() (string, string)
		url, why  string
	}{
		{"one host", "", host("heating.example.invalid", ""), "https://heating.example.invalid", ""},
		{"set wins", "https://own.example.invalid/x", host("heating.example.invalid", ""), "https://own.example.invalid/x", ""},
		{"set only blank", "  ", host("heating.example.invalid", ""), "https://heating.example.invalid", ""},
		{"several", "", host("", "proxy_cert_several"), "", "proxy_cert_several"},
		{"wildcard", "", host("", "proxy_cert_wildcard"), "", "proxy_cert_wildcard"},
		{"none", "", host("", ""), "", ""},
		{"set, and no reason", "https://own.example.invalid", host("", "proxy_cert_several"), "https://own.example.invalid", ""},
		{"no files", "", nil, "", ""},
	} {
		got, why := Public(c.set, "", c.host)
		if got != c.url || why != c.why {
			t.Errorf("%s: %q, %q, want %q, %q", c.what, got, why, c.url, c.why)
		}
	}
	read := false
	Public("https://own.example.invalid", "", func() (string, string) { read = true; return "", "" })
	if read {
		t.Error("the certificates are read where MASSIMO_PUBLIC_URL is set")
	}
	// the address of a certificate is the public URL of the addresses
	u, _ := Public("", "", host("heating.example.invalid", ""))
	got := Addresses(Reach{PublicURL: u, Listen: "127.0.0.1:8099"})
	if want := []string{"https://heating.example.invalid/"}; !slices.Equal(got, want) {
		t.Errorf("the addresses %q, want %q", got, want)
	}
}

// The port of a proxy that serves the server on another than 443 is the one
// the address a trusted proxy was seen at names, where that is https and its
// host is the certificate's: the port alone, never a prefix, nor a host the
// certificate does not name.
func TestPublicPort(t *testing.T) {
	t.Parallel()
	host := func() (string, string) { return "heating.example.invalid", "" }
	for _, c := range []struct{ what, set, proxied, want string }{
		{"another port", "", "https://heating.example.invalid:8443", "https://heating.example.invalid:8443"},
		{"the host in capitals", "", "https://Heating.Example.Invalid:8443", "https://heating.example.invalid:8443"},
		{"the default port", "", "https://heating.example.invalid", "https://heating.example.invalid"},
		{"443 written", "", "https://heating.example.invalid:443", "https://heating.example.invalid"},
		{"another host", "", "https://other.example.invalid:8443", "https://heating.example.invalid"},
		{"a host that only starts alike", "", "https://heating.example.invalid.evil.example.invalid:8443", "https://heating.example.invalid"},
		{"plain http", "", "http://heating.example.invalid:8080", "https://heating.example.invalid"},
		{"a prefix is never taken", "", "https://heating.example.invalid:8443/massimo/", "https://heating.example.invalid:8443"},
		{"a port out of range", "", "https://heating.example.invalid:99999", "https://heating.example.invalid"},
		{"not an address", "", "%zz", "https://heating.example.invalid"},
		{"none seen", "", "", "https://heating.example.invalid"},
		{"set wins", "https://own.example.invalid", "https://own.example.invalid:8443", "https://own.example.invalid"},
		{"set wins over the seen port", "https://own.example.invalid", "https://heating.example.invalid:8443", "https://own.example.invalid"},
	} {
		if got, _ := Public(c.set, c.proxied, host); got != c.want {
			t.Errorf("%s: %q, want %q", c.what, got, c.want)
		}
	}
}
