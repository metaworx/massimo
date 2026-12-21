// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/applink"
	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/store"
)

// proxyCertWith writes a proxy's certificate naming the hosts into path.
func proxyCertWith(t *testing.T, path string, hosts ...string) {
	t.Helper()
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(5), Subject: pkix.Name{CommonName: "proxy"}, DNSNames: hosts,
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature}
	key := newECKey(t)
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Behind a proxy that ends TLS, where MASSIMO_PUBLIC_URL is not set and the
// proxy's certificate files name exactly one host, the link carries
// https:// that host as its address (D55-A); the files are read as the link
// is, so a renewed certificate is followed. MASSIMO_PUBLIC_URL wins.
// Where the certificates name several hosts, or a wildcard alone, there is
// no address, and the answer says why. Nothing else changes: the signed
// answer and the address the proxied request names are the same.
func TestAppLinkProxyCertHost(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	one, two := filepath.Join(dir, "one.pem"), filepath.Join(dir, "two.pem")
	proxyCertWith(t, one, "heating.example.invalid")
	r := startServer(t, stored(), withCubes(), withOptions(Options{Token: "secret", ProxyCerts: []string{one, two}}))
	get := func() appLinkView {
		t.Helper()
		var v appLinkView
		if code := getJSON(t, r.ts, "secret", "/api/v1/app-link", &v); code != 200 {
			t.Fatalf("%d", code)
		}
		return v
	}
	if v := get(); !slices.Equal(v.Addresses, []string{"https://heating.example.invalid/"}) || v.Link == "" || v.Why != "" {
		t.Errorf("one host, the other file missing: %+v", v)
	}
	// the server vouches for no origin of the certificate's: the link alone takes it
	if got := r.s.ownOrigins(); len(got) != 0 {
		t.Errorf("the server's own origins %q", got)
	}
	proxyCertWith(t, two, "www.example.invalid")
	if v := get(); v.Link != "" || v.QR != "" || len(v.Addresses) != 0 || v.Why != certs.ProxyHostSeveral {
		t.Errorf("two hosts: %+v", v)
	}
	proxyCertWith(t, two, "heating.example.invalid")
	if v := get(); len(v.Addresses) != 1 || v.Why != "" {
		t.Errorf("both files name the one host: %+v", v)
	}
	// a renewal is followed at once
	proxyCertWith(t, one, "renewed.example.invalid")
	proxyCertWith(t, two, "renewed.example.invalid")
	if v := get(); !slices.Equal(v.Addresses, []string{"https://renewed.example.invalid/"}) {
		t.Errorf("after the renewal: %+v", v)
	}
	proxyCertWith(t, one, "*.example.invalid")
	proxyCertWith(t, two, "*.example.invalid")
	if v := get(); v.Link != "" || v.Why != certs.ProxyHostWildcard {
		t.Errorf("a wildcard alone: %+v", v)
	}
	// the signed answer names the certificates as before, and vouches for
	// no origin of theirs
	if got := r.s.proxyCerts.Fingerprints(); len(got) == 0 {
		t.Error("the proxy's certificates are no longer read for the signed answer")
	}
	if got := r.s.ownOrigins(); len(got) != 0 {
		t.Errorf("the server's own origins at the end %q", got)
	}
}

func TestAppLinkPublicURLWinsOverProxyCert(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "proxy.pem")
	proxyCertWith(t, path, "cert.example.invalid")
	r := startServer(t, stored(), withCubes(), withOptions(Options{Token: "secret", ProxyCerts: []string{path}, PublicURL: "https://set.example.invalid"}))
	var v appLinkView
	if code := getJSON(t, r.ts, "secret", "/api/v1/app-link", &v); code != 200 || !slices.Equal(v.Addresses, []string{"https://set.example.invalid/"}) || v.Why != "" {
		t.Errorf("%d %+v", code, v)
	}
	// and the origin the server vouches for is MASSIMO_PUBLIC_URL's, not the certificate's
	if got := r.s.ownOrigins(); !slices.Equal(got, []string{"https://set.example.invalid"}) {
		t.Errorf("the server's own origins %q", got)
	}
}

// The reason is the certificates' only where they are why there is no
// address: a server that listens on the network has one, and a server
// without a certificate file or without a store says nothing of them.
func TestAppLinkProxyCertWhyOnlyWithoutAddress(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "proxy.pem")
	proxyCertWith(t, path, "a.example.invalid", "b.example.invalid")
	r := startServer(t, stored(), withCubes(), withOptions(Options{Token: "secret", ProxyCerts: []string{path}}))
	r.s.SetAPIAddr(&net.TCPAddr{IP: net.ParseIP("192.0.2.7"), Port: 62910})
	var v appLinkView
	if code := getJSON(t, r.ts, "secret", "/api/v1/app-link", &v); code != 200 || v.Link == "" || v.Why != "" {
		t.Errorf("a listener beside several hosts: %d %+v", code, v)
	}
	noStore := startServer(t, withCubes(), withOptions(Options{Token: "secret", ProxyCerts: []string{path}}))
	if code := getJSON(t, noStore.ts, "secret", "/api/v1/app-link", &v); code != 200 || v.Link != "" || v.Why != "" {
		t.Errorf("no store: %d %+v", code, v)
	}
	plain := startServer(t, stored(), withCubes(), withOptions(Options{Token: "secret"}))
	if code := getJSON(t, plain.ts, "secret", "/api/v1/app-link", &v); code != 200 || v.Link != "" || v.Why != "" {
		t.Errorf("no certificate files: %d %+v", code, v)
	}
}

// The address a trusted proxy was seen at, its port among it, is no part of
// the link: the certificate's host is the host's root on port 443, and a
// proxy on another port or under a prefix sets MASSIMO_PUBLIC_URL.
func TestAppLinkProxyCertIgnoresProxiedAddress(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "proxy.pem")
	proxyCertWith(t, path, "heating.example.invalid")
	for name, seen := range map[string]string{
		"its port":     "https://heating.example.invalid:8443",
		"another host": "https://foreign.example.invalid:8443",
		"plain http":   "http://heating.example.invalid:8080",
		"none seen":    "",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, stored(), withCubes(), withOptions(Options{Token: "secret", ProxyCerts: []string{path}}))
			if seen != "" {
				if err := r.st.SetSetting(t.Context(), store.ProxiedURLKey, seen); err != nil {
					t.Fatal(err)
				}
			}
			var v appLinkView
			if code := getJSON(t, r.ts, "secret", "/api/v1/app-link", &v); code != 200 || !slices.Equal(v.Addresses, []string{"https://heating.example.invalid/"}) {
				t.Errorf("%d %+v", code, v)
			}
			if got := r.s.ownOrigins(); len(got) != 0 {
				t.Errorf("the server's own origins %q", got)
			}
		})
	}
}

// The certificate's host and the box's addresses of MASSIMO_LAN_ADDRESSES
// are both in the answer: the host is the link's public address and none of
// lan, and lan holds the box's addresses beside it.
func TestAppLinkProxyCertHostAndLAN(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "proxy.pem")
	proxyCertWith(t, path, "heating.example.invalid")
	lan, err := applink.ParseHosts("192.0.2.9")
	if err != nil {
		t.Fatal(err)
	}
	proxy, err := applink.ParseHosts("192.0.2.3")
	if err != nil {
		t.Fatal(err)
	}
	r := startServer(t, stored(), withCubes(), withOptions(Options{Token: "secret", ProxyCerts: []string{path}, LAN: lan, ProxyLAN: proxy}))
	r.s.SetAPIAddr(&net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: 8099})
	var v appLinkView
	if code := getJSON(t, r.ts, "secret", "/api/v1/app-link", &v); code != 200 {
		t.Fatalf("%d", code)
	}
	if want := []string{"https://heating.example.invalid/", "https://192.0.2.9:8099/"}; !slices.Equal(v.Addresses, want) || v.Link == "" || v.Why != "" {
		t.Errorf("addresses %q, link %q, why %q, want %q", v.Addresses, v.Link, v.Why, want)
	}
	if want := []string{"https://192.0.2.9:8099/"}; !slices.Equal(v.LAN, want) {
		t.Errorf("lan %q, want %q", v.LAN, want)
	}
	if want := []string{"https://192.0.2.3/"}; !slices.Equal(v.ProxyLAN, want) {
		t.Errorf("proxy_lan %q, want %q", v.ProxyLAN, want)
	}
}
