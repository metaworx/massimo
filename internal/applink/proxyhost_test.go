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
		got, why := Public(c.set, c.host)
		if got != c.url || why != c.why {
			t.Errorf("%s: %q, %q, want %q, %q", c.what, got, why, c.url, c.why)
		}
	}
	read := false
	Public("https://own.example.invalid", func() (string, string) { read = true; return "", "" })
	if read {
		t.Error("the certificates are read where MASSIMO_PUBLIC_URL is set")
	}
	// the address of a certificate is the public URL of the addresses
	u, _ := Public("", host("heating.example.invalid", ""))
	got := Addresses(Reach{PublicURL: u, Listen: "127.0.0.1:8099"})
	if want := []string{"https://heating.example.invalid/"}; !slices.Equal(got, want) {
		t.Errorf("the addresses %q, want %q", got, want)
	}
}
