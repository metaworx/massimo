// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"log/slog"
	"math/big"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/applink"
	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/serve"
	"go.metaworx.ch/massimo/internal/store"
)

// massimo link prints the link of the data directory's server, its
// addresses from the settings, or, while serve runs, from where it
// listens, and its QR code on a terminal.
func TestLinkCommand(t *testing.T) {
	data := t.TempDir()
	t.Setenv(env.DataVar, data)
	for _, v := range []string{tlsVar, tlsCertVar, tlsKeyVar, tlsNamesVar, acmeDNSHookVar, env.PublicURL, "MASSIMO_LISTEN"} {
		t.Setenv(v, "")
	}
	saved := linkInterfaces
	t.Cleanup(func() { linkInterfaces = saved })
	linkInterfaces = func() []applink.Interface {
		return []applink.Interface{{Name: "eth0", Up: true, IPs: []net.IP{net.ParseIP("192.0.2.7")}}}
	}
	run := func(code bool, args ...string) (string, error) {
		var out strings.Builder
		err := linkCommand(args, &out, code)
		return out.String(), err
	}
	if _, err := run(false); err == nil || !strings.Contains(err.Error(), "no store") {
		t.Fatalf("without a store: %v", err)
	}
	st, err := store.Open(data, store.Options{Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	node := st.NodeID()
	// the address a proxied request named, which any signed-in user can set: no part of a link
	if err := st.SetSetting(context.Background(), store.ProxiedURLKey, "https://foreign.example.invalid"); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	// the default listener is the loopback's: no phone reaches it, and the proxied address is not taken
	if _, err := run(false); err == nil || !strings.Contains(err.Error(), env.PublicURL) {
		t.Fatalf("on the loopback: %v", err)
	}
	t.Setenv(env.PublicURL, "https://heating.example.invalid")
	out, err := run(false)
	if err != nil || !strings.HasPrefix(out, "https://app.massimo.metaworx.ch/add#v=1&n="+node+"&a=https://heating.example.invalid/&name=") || strings.Count(out, "\n") != 1 {
		t.Fatalf("the public URL: %v %q", err, out)
	}
	t.Setenv("MASSIMO_LISTEN", ":62910")
	if out, err = run(false); err != nil || !strings.Contains(out, "&a=https://192.0.2.7:62910/&") {
		t.Fatalf("on the network: %v %q", err, out)
	}
	// a running serve says where it listens, whatever the settings say
	file := `{"url":"https://127.0.0.1:1234","node":"` + node + `","pid":1,"listen":"192.0.2.8:1234"}`
	if err := os.WriteFile(serve.APIFilePath(data), []byte(file), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, err = run(false); err != nil || !strings.Contains(out, "&a=https://192.0.2.8:1234/&") {
		t.Fatalf("serve's listener: %v %q", err, out)
	}
	with, err := run(true)
	if err != nil || !strings.HasSuffix(with, "\n\n"+out) || !strings.Contains(with, "█") {
		t.Fatalf("with its code: %v %q", err, with)
	}
	if got, err := run(true, "-no-qr"); err != nil || got != out {
		t.Fatalf("-no-qr: %v %q", err, got)
	}
	if _, err := run(false, "more"); err == nil {
		t.Error("an argument was taken")
	}
}

// linkAddresses are the addresses of a link as the app reads them, the "a" of
// its fragment, in order. The "name" of a link is the machine's host name and
// its "n" a random node id, which a test cannot know and which can hold any
// digits or word: a test that says what a link does not hold looks at the
// addresses, never at the text of the whole link.
func linkAddresses(t *testing.T, link string) []string {
	t.Helper()
	u, err := url.Parse(strings.TrimSuffix(link, "\n"))
	if err != nil {
		t.Fatalf("the link %q: %v", link, err)
	}
	q, err := url.ParseQuery(u.EscapedFragment())
	if err != nil {
		t.Fatalf("the fragment of the link %q: %v", link, err)
	}
	return q["a"]
}

// The addresses of a link are those of its "a" alone: a host name that holds a
// port or a word of an address does not make it one of them.
func TestLinkAddressesLeaveTheHostName(t *testing.T) {
	t.Parallel()
	const link = "https://app.massimo.metaworx.ch/add#v=1&n=0191-8443-heating&a=https://set.example.invalid/&a=https://%5B2001:db8::7%5D:62910/&name=runner-8443-heating-7f3a\n"
	if got, want := linkAddresses(t, link), []string{"https://set.example.invalid/", "https://[2001:db8::7]:62910/"}; !slices.Equal(got, want) {
		t.Errorf("addresses %q, want %q", got, want)
	}
	if linkAddresses(t, "https://app.massimo.metaworx.ch/add#v=1&n=x&name=heating-8443\n") != nil {
		t.Error("an address in a link that has none")
	}
}

// proxyCertFile writes a proxy's certificate naming the hosts, made now, to
// a file of dir.
func proxyCertFile(t *testing.T, dir, name string, hosts ...string) string {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "proxy"}, DNSNames: hosts,
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature}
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

// Where MASSIMO_PUBLIC_URL is not set and MASSIMO_PROXY_CERTS names files
// of exactly one host, massimo link carries https:// that host (D55-A);
// MASSIMO_PUBLIC_URL wins; where the certificates name several hosts or a
// wildcard alone, it says why there is no address.
func TestLinkCommandProxyCertHost(t *testing.T) {
	data, dir := t.TempDir(), t.TempDir()
	t.Setenv(env.DataVar, data)
	for _, v := range []string{tlsVar, tlsCertVar, tlsKeyVar, tlsNamesVar, acmeDNSHookVar, env.PublicURL, "MASSIMO_LISTEN"} {
		t.Setenv(v, "")
	}
	saved := linkInterfaces
	t.Cleanup(func() { linkInterfaces = saved })
	linkInterfaces = func() []applink.Interface { return nil }
	st, err := store.Open(data, store.Options{Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	node := st.NodeID()
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	run := func() (string, error) {
		var out strings.Builder
		err := linkCommand(nil, &out, false)
		return out.String(), err
	}
	one := proxyCertFile(t, dir, "one.pem", "heating.example.invalid")
	t.Setenv(env.ProxyCerts, one)
	out, err := run()
	if want := "https://app.massimo.metaworx.ch/add#v=1&n=" + node + "&a=https://heating.example.invalid/&name="; err != nil || !strings.HasPrefix(out, want) {
		t.Fatalf("one host: %v %q", err, out)
	}
	// the address a proxied request names is no part of the link, its port neither
	proxied := func(u string) {
		t.Helper()
		st, err := store.Open(data, store.Options{Logger: slog.New(slog.DiscardHandler)})
		if err != nil {
			t.Fatal(err)
		}
		defer st.Close()
		if err := st.SetSetting(context.Background(), store.ProxiedURLKey, u); err != nil {
			t.Fatal(err)
		}
	}
	// the link's name is the machine's host name, which can hold any four digits or word: the addresses are judged, never the whole text
	addressWith := func(out, part string) bool {
		return slices.ContainsFunc(linkAddresses(t, out), func(a string) bool { return strings.Contains(a, part) })
	}
	for _, seen := range []string{"https://heating.example.invalid:8443", "https://foreign.example.invalid:8443"} {
		proxied(seen)
		if out, err = run(); err != nil || !strings.Contains(out, "&a=https://heating.example.invalid/&") || addressWith(out, "8443") {
			t.Fatalf("a proxied request at %s: %v %q", seen, err, out)
		}
	}
	t.Setenv(env.PublicURL, "https://set.example.invalid")
	if out, err = run(); err != nil || !strings.Contains(out, "&a=https://set.example.invalid/&") || addressWith(out, "heating") {
		t.Fatalf("MASSIMO_PUBLIC_URL wins: %v %q", err, out)
	}
	t.Setenv(env.PublicURL, "")
	t.Setenv(env.ProxyCerts, one+", "+proxyCertFile(t, dir, "two.pem", "www.example.invalid"))
	if _, err = run(); err == nil || !strings.Contains(err.Error(), "the proxy's certificate names several hosts") || !strings.Contains(err.Error(), env.PublicURL) {
		t.Errorf("several hosts: %v", err)
	}
	t.Setenv(env.ProxyCerts, proxyCertFile(t, dir, "wild.pem", "*.example.invalid"))
	if _, err = run(); err == nil || !strings.Contains(err.Error(), "the proxy's certificate has only a wildcard name") || !strings.Contains(err.Error(), env.PublicURL) {
		t.Errorf("a wildcard alone: %v", err)
	}
	t.Setenv(env.ProxyCerts, filepath.Join(dir, "missing.pem"))
	if _, err = run(); err == nil || strings.Contains(err.Error(), "proxy's certificate") || !strings.Contains(err.Error(), env.PublicURL) {
		t.Errorf("a file that does not read: %v", err)
	}
	t.Setenv(env.ProxyCerts, "off")
	if _, err = run(); err == nil || strings.Contains(err.Error(), "proxy's certificate") {
		t.Errorf("off: %v", err)
	}
}

// The address from the proxy's certificate and the box's addresses of
// MASSIMO_LAN_ADDRESSES are both in the link: the host first, as the public
// address, then the box's own, at the port the server listens on.
func TestLinkCommandProxyCertHostAndLAN(t *testing.T) {
	data, dir := t.TempDir(), t.TempDir()
	t.Setenv(env.DataVar, data)
	for _, v := range []string{tlsVar, tlsCertVar, tlsKeyVar, tlsNamesVar, acmeDNSHookVar, env.PublicURL, "MASSIMO_LISTEN"} {
		t.Setenv(v, "")
	}
	saved := linkInterfaces
	t.Cleanup(func() { linkInterfaces = saved })
	linkInterfaces = func() []applink.Interface { return nil }
	st, err := store.Open(data, store.Options{Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	node := st.NodeID()
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	t.Setenv(env.ProxyCerts, proxyCertFile(t, dir, "one.pem", "heating.example.invalid"))
	t.Setenv(env.LANAddresses, "192.0.2.9")
	var out strings.Builder
	if err := linkCommand(nil, &out, false); err != nil {
		t.Fatal(err)
	}
	if want := "https://app.massimo.metaworx.ch/add#v=1&n=" + node + "&a=https://heating.example.invalid/&a=https://192.0.2.9:8099/&name="; !strings.HasPrefix(out.String(), want) {
		t.Errorf("the link %q, want it to begin %q", out.String(), want)
	}
}
