// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serve

import (
	"crypto/tls"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

func TestTLSSource(t *testing.T) {
	t.Parallel()
	certPath, keyPath, _ := testkit.CertPair(t, t.TempDir())
	// Without a public certificate the port presents the box's own alone,
	// held in memory where there is no key file and self-signed is not
	// asked for: nothing is written.
	for _, o := range []TLS{{}, {Mode: "off", Cert: certPath, Key: keyPath}} {
		data := t.TempDir()
		src, err := sourceFor(o, "192.0.2.10:8443", data, boxIdentity{})
		if err != nil || src.Public() != nil || src.Status().Source != "self-signed" || !slices.Contains(src.Status().Names, "192.0.2.10") {
			t.Fatalf("%+v: %v", o, err)
		}
		if left, _ := os.ReadDir(data); len(left) != 0 {
			t.Fatalf("%+v wrote %v", o, left)
		}
	}
	if src, err := sourceFor(TLS{Cert: certPath, Key: keyPath}, "", t.TempDir(), boxIdentity{}); err != nil || src.Public() == nil || src.Status().Source != "files" {
		t.Fatalf("files implied: %v", err)
	}
	data := t.TempDir()
	src, err := sourceFor(TLS{Mode: "self-signed", Names: "massimo.example.net"}, "192.0.2.10:8443", data, boxIdentity{})
	if err != nil || src.Public() != nil {
		t.Fatalf("self-signed: %v", err)
	}
	if st := src.Status(); st.Source != "self-signed" || !st.SelfSigned || !slices.Contains(st.Names, "192.0.2.10") || !slices.Contains(st.Names, "massimo.example.net") || !slices.Contains(st.Names, "localhost") {
		t.Fatalf("self-signed status %+v", st)
	}
	if _, err := os.Stat(filepath.Join(data, "tls", "self-signed.key")); err != nil {
		t.Fatal("no pair in the data directory")
	}
	acme, err := sourceFor(TLS{Mode: "acme", Names: "massimo.example.net", ACMEDirectory: "http://127.0.0.1:1/directory", ACMEEmail: "owner@example.net"}, "", t.TempDir(), boxIdentity{})
	if err != nil || acme.Status().Source != "acme" || !strings.Contains(acme.Status().Warning, "no certificate yet") {
		t.Fatalf("acme: %v %+v", err, acme)
	}
	// The public certificate's names are Let's Encrypt's to certify, none
	// of the box's own certificate's.
	if names := acme.Box().Status().Names; slices.Contains(names, "massimo.example.net") {
		t.Errorf("the box's certificate takes the public name: %v", names)
	}
	hook := filepath.Join(t.TempDir(), "hook.sh")
	os.WriteFile(hook, []byte("#!/bin/sh\n"), 0o755)
	dns, err := sourceFor(TLS{Mode: "acme", Names: "*.example.net,example.net", ACMEDirectory: "http://127.0.0.1:1/directory", DNSHook: hook}, "", t.TempDir(), boxIdentity{})
	if err != nil || dns.Status().Source != "acme" || !strings.Contains(dns.Status().Warning, "DNS-01") {
		t.Fatalf("acme by DNS-01: %v %+v", err, dns)
	}
	for _, c := range []struct {
		o       TLS
		dataDir string
	}{{o: TLS{Mode: "files"}}, {o: TLS{Mode: "files", Cert: certPath}}, {o: TLS{Cert: certPath}}, {o: TLS{Mode: "acme"}}, {o: TLS{Mode: "acme", Names: "192.0.2.10"}}, {o: TLS{Mode: "yes"}}, {o: TLS{Mode: "files", Cert: certPath, Key: filepath.Join(t.TempDir(), "none.pem")}}, {o: TLS{Mode: "files", Cert: certPath, Key: keyPath, HTTP: ":0"}},
		{o: TLS{Mode: "files", Cert: certPath, Key: keyPath, DNSHook: hook}}, {o: TLS{Mode: "acme", Names: "a.example.net", DNSHook: hook, HTTP: ":80"}}, {o: TLS{Mode: "acme", Names: "*.example.net"}, dataDir: t.TempDir()}} {
		if _, err := publicSource(c.o, c.dataDir, quietLog()); err == nil {
			t.Errorf("%+v accepted", c)
		}
	}
	if ListenHost(":8099") != "" || ListenHost("192.0.2.1:80") != "192.0.2.1" || ListenHost("[::1]:80") != "::1" {
		t.Fatal("ListenHost")
	}
}

// sourceFor is the source of the server's port for o, as Open makes it.
func sourceFor(o TLS, listen, dataDir string, box boxIdentity) (*certs.ByName, error) {
	public, err := publicSource(o, dataDir, quietLog())
	if err != nil {
		return nil, err
	}
	return tlsSource(public, o, listen, dataDir, box, quietLog())
}

// CheckTLS refuses what publicSource refuses before it makes a source, in
// the words publicSource gives after "serve: ", and passes the rest. It
// takes no data directory, and writes nothing beside the hook it reads.
func TestCheckTLS(t *testing.T) {
	t.Parallel()
	certPath, keyPath, _ := testkit.CertPair(t, t.TempDir())
	dir := t.TempDir()
	hook := filepath.Join(dir, "hook.sh")
	os.WriteFile(hook, []byte("#!/bin/sh\n"), 0o755)
	missingKey := filepath.Join(dir, "none.pem")
	_, keyErr := os.Stat(missingKey)
	_, pairErr := tls.LoadX509KeyPair(keyPath, keyPath) // the key where the certificate goes
	for _, c := range []struct {
		o    TLS
		want string
	}{
		{TLS{Mode: "files", Cert: certPath, Key: keyPath, HTTP: ":80"}, "-tls-http goes with -tls acme"},
		{TLS{HTTP: ":80"}, "-tls-http goes with -tls acme"},
		{TLS{Mode: "self-signed", DNSHook: hook}, "-acme-dns-hook goes with -tls acme"},
		{TLS{Mode: "acme", Names: "a.example.net", DNSHook: hook, HTTP: ":80"}, "-tls-http is for the HTTP-01 challenge; with -acme-dns-hook the DNS-01 challenge needs no port"},
		{TLS{Mode: "files", Cert: certPath}, "-tls files needs -tls-cert and -tls-key (MASSIMO_TLS_CERT and MASSIMO_TLS_KEY)"},
		{TLS{Cert: certPath, Key: missingKey}, "tls: " + keyErr.Error()},
		{TLS{Mode: "files", Cert: keyPath, Key: keyPath}, pairErr.Error()}, // crypto/tls says "tls: " itself
		{TLS{Mode: "acme"}, "tls: -tls acme needs the names of -tls-names"},
		{TLS{Mode: "acme", Names: "*.example.net"}, "tls: a wildcard (*.example.net) needs the DNS-01 challenge (-acme-dns-hook)"},
		{TLS{Mode: "acme", Names: "192.0.2.10", DNSHook: hook}, "tls: no certificate for an address (192.0.2.10); use a DNS name"},
		{TLS{Mode: "yes"}, `-tls or MASSIMO_TLS "yes": want off, files, self-signed or acme`},
	} {
		if err := CheckTLS(c.o); err == nil || err.Error() != c.want {
			t.Errorf("%+v: %v, want %s", c.o, err, c.want)
		}
		if _, err := publicSource(c.o, t.TempDir(), quietLog()); err == nil || err.Error() != "serve: "+c.want {
			t.Errorf("publicSource %+v: %v, want serve: %s", c.o, err, c.want)
		}
	}
	for _, o := range []TLS{{}, {Mode: "off", Cert: certPath}, {Cert: certPath, Key: keyPath}, {Mode: "self-signed", Names: "massimo.example.net"},
		{Mode: "acme", Names: "massimo.example.net", HTTP: ":80"}, {Mode: "acme", Names: "*.example.net,example.net", DNSHook: hook}} {
		if err := CheckTLS(o); err != nil {
			t.Errorf("%+v: %v", o, err)
		}
	}
	if left, _ := os.ReadDir(dir); len(left) != 1 {
		t.Fatalf("the check wrote: %v", left)
	}
}

// CheckTLS's error of files that do not load is a certs.PairError, and
// certs.ErrKeyMismatch for a key that is not the certificate's, by which
// a reload says each by a code (cmd/massimo).
func TestCheckTLSPair(t *testing.T) {
	t.Parallel()
	certPath, keyPath, _ := testkit.CertPair(t, t.TempDir())
	_, otherKey, _ := testkit.CertPair(t, t.TempDir())
	bad := filepath.Join(t.TempDir(), "bad.pem")
	if err := os.WriteFile(bad, []byte("no PEM\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		what, cert, key string
		mismatch        bool
	}{
		{"a key that is not the certificate's", certPath, otherKey, true},
		{"a bad PEM as the certificate", bad, keyPath, false},
		{"a bad PEM as the key", certPath, bad, false},
	} {
		err := CheckTLS(TLS{Mode: "files", Cert: c.cert, Key: c.key})
		var pair *certs.PairError
		if !errors.As(err, &pair) || errors.Is(err, certs.ErrKeyMismatch) != c.mismatch {
			t.Errorf("%s: %v; want a certs.PairError, a mismatch %v", c.what, err, c.mismatch)
		}
	}
}

// With the box's key the self-signed source is the box's CA's
// certificate, and the pair of the build before signs a statement.
func TestTLSSourceBox(t *testing.T) {
	t.Parallel()
	data := t.TempDir()
	oldCert, oldKey := certs.SelfSignedPaths(data)
	if _, err := certs.Generate(oldCert, oldKey, []string{"localhost"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	keys, err := store.DeriveKeys(store.NewIdentityKey())
	if err != nil {
		t.Fatal(err)
	}
	const node = "01900000-0000-7000-8000-00000000abcd"
	src, err := sourceFor(TLS{Mode: "self-signed"}, "192.168.1.10:8443", data, boxIdentity{key: keys.CA, node: node})
	if err != nil {
		t.Fatal(err)
	}
	der, err := keys.CAPublicDER()
	if err != nil {
		t.Fatal(err)
	}
	if st := src.Status(); st.Source != "self-signed" || st.SelfSigned || st.CAFingerprint != store.Fingerprint(der) || !slices.Contains(st.Names, "192.168.1.10") {
		t.Fatalf("status %+v", st)
	}
	// The announced url= names the box by this, without a public URL.
	if names := src.Status().Names; !slices.Contains(names, "massimo-0000abcd.local") {
		t.Errorf("the announced name is not in the certificate: %v", names)
	}
	if got := BoxAdded(TLS{Mode: "acme", Names: "massimo.example.net"}); got != nil {
		t.Errorf("the public names added to the box's under acme: %v", got)
	}
	box, ok := src.Box().(*certs.Box)
	if !ok || len(box.Statements()) != 1 || len(src.Statements()) != 1 {
		t.Fatalf("source %T", src.Box())
	}
	if _, err := os.Stat(oldKey); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the old key: %v", err)
	}
}
