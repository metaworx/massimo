// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/announce"
	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/env"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

func TestTLSCommand(t *testing.T) {
	data := t.TempDir()
	t.Setenv(env.DataVar, data)
	t.Setenv(tlsVar, "")
	t.Setenv(tlsCertVar, "")
	t.Setenv(tlsKeyVar, "")
	t.Setenv(tlsNamesVar, "")
	t.Setenv(localNamesVar, "")
	t.Setenv("MASSIMO_LISTEN", "")
	var out strings.Builder
	if err := tlsCommand([]string{"show"}, &out); err != nil || !strings.Contains(out.String(), "tls:           off (no public certificate; "+filepath.Join(data, "tls")) {
		t.Fatalf("show off: %v %q", err, out.String())
	}
	t.Setenv(tlsVar, "self-signed")
	out.Reset()
	if err := tlsCommand([]string{"show"}, &out); err != nil || !strings.Contains(out.String(), "no certificate in "+filepath.Join(data, "tls")+" yet") {
		t.Fatalf("show before: %v %q", err, out.String())
	}
	// No key file yet, so no CA to sign with.
	for _, args := range [][]string{{"self-signed"}, {"ca"}} {
		if err := tlsCommand(args, &out); err == nil || !strings.Contains(err.Error(), "yet: serve makes it") {
			t.Fatalf("%q before the key file: %v", args, err)
		}
	}
	// A box of the build before: its pair is shown until serve replaces it.
	oldCert, oldKey := certs.SelfSignedPaths(data)
	old, err := certs.Generate(oldCert, oldKey, []string{"massimo.local"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := tlsCommand([]string{"show"}, &out); err != nil || !strings.Contains(out.String(), old.Fingerprint) || !strings.Contains(out.String(), "serve replaces it at its next start") {
		t.Fatalf("show of the pair before: %v %q", err, out.String())
	}
	if err := os.WriteFile(store.IdentityKeyPath(data), store.EncodeIdentityKey(store.NewIdentityKey()), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv(tlsNamesVar, "massimo.example.net")
	out.Reset()
	if err := tlsCommand([]string{"self-signed"}, &out); err != nil {
		t.Fatal(err)
	}
	certPath, keyPath := certs.BoxPaths(data)
	if _, err := os.Stat(keyPath); err != nil {
		t.Fatal("no pair written")
	}
	_, st, err := certs.Load("self-signed", certPath, keyPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "wrote "+certPath) || !strings.Contains(out.String(), st.Fingerprint) || !strings.Contains(out.String(), "massimo.example.net") {
		t.Fatalf("self-signed: %q", out.String())
	}
	// The old pair is serve's to hand over; the command leaves it.
	if _, err := os.Stat(oldKey); err != nil {
		t.Fatalf("the old pair's key: %v", err)
	}
	ca, err := certs.ReadCA(data)
	if err != nil {
		t.Fatal(err)
	}
	key, err := store.ReadCAKey(data)
	if err != nil {
		t.Fatal(err)
	}
	spki, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := tlsCommand([]string{"show"}, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"tls:           self-signed", st.Fingerprint, "browser warns once", "box CA key:    " + store.Fingerprint(spki),
		certs.Fingerprint(ca.Raw), "may sign server certificates for the names ", "massimo.example.net", "10.0.0.0/8"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("show: no %q in %q", want, out.String())
		}
	}
	// config prints the same (TestTLSShowIsConfigsView).
	out.Reset()
	printTLS(&out)
	if !strings.Contains(out.String(), "tls:           self-signed ("+filepath.Join(data, "tls")) || !strings.Contains(out.String(), st.Fingerprint) {
		t.Fatalf("config: %q", out.String())
	}
	// The CA certificate, printed and written to a file.
	out.Reset()
	if err := tlsCommand([]string{"ca"}, &out); err != nil {
		t.Fatal(err)
	}
	blk, _ := pem.Decode([]byte(out.String()))
	if blk == nil || blk.Type != "CERTIFICATE" || !bytes.Equal(blk.Bytes, ca.Raw) {
		t.Fatalf("ca: %q", out.String())
	}
	file := filepath.Join(t.TempDir(), "ca.crt")
	out.Reset()
	if err := tlsCommand([]string{"ca", file}, &out); err != nil || !strings.Contains(out.String(), "wrote "+file) {
		t.Fatalf("ca %s: %v %q", file, err, out.String())
	}
	b, err := os.ReadFile(file)
	if err != nil || bytes.Contains(b, []byte("PRIVATE")) {
		t.Fatalf("the CA file: %v %q", err, b)
	}
	// A name asked for by hand that the CA may not sign is refused.
	err = tlsCommand([]string{"self-signed", "-names", "other.example.org"}, &out)
	if err == nil || !strings.Contains(err.Error(), "may not sign other.example.org") {
		t.Fatalf("a name outside the limit: %v", err)
	}
	if err := tlsCommand([]string{"ca", "a", "b"}, &out); err == nil {
		t.Error("tls ca with two files accepted")
	}
	t.Setenv(tlsVar, "acme")
	t.Setenv(tlsNamesVar, "massimo.example.net")
	out.Reset()
	if err := tlsCommand([]string{"show"}, &out); err != nil || !strings.Contains(out.String(), "source:        acme") || !strings.Contains(out.String(), "massimo.example.net: no certificate yet") {
		t.Fatalf("show acme: %v %q", err, out.String())
	}
	out.Reset()
	printTLS(&out)
	if !strings.Contains(out.String(), "tls:           acme") || !strings.Contains(out.String(), "no certificate yet") {
		t.Fatalf("config acme: %q", out.String())
	}
	t.Setenv(acmeDNSHookVar, "/usr/local/bin/acme-dns-hook")
	out.Reset()
	if err := tlsCommand([]string{"show"}, &out); err != nil || !strings.Contains(out.String(), "acme by DNS-01") || !strings.Contains(out.String(), "no certificate yet") {
		t.Fatalf("show acme by DNS-01: %v %q", err, out.String())
	}
	t.Setenv(acmeDNSHookVar, "")
	t.Setenv(tlsVar, "self-signed")
	t.Setenv(tlsNamesVar, "")
	for _, bad := range [][]string{nil, {"what"}, {"self-signed", "-x"}} {
		if err := tlsCommand(bad, &out); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

// The certificate made by hand holds the name serve announces, as the
// one serve makes.
func TestTLSSelfSignedAnnouncedName(t *testing.T) {
	data := t.TempDir()
	t.Setenv(env.DataVar, data)
	for _, v := range []string{tlsVar, tlsCertVar, tlsKeyVar, tlsNamesVar, acmeDNSHookVar, "MASSIMO_LISTEN"} {
		t.Setenv(v, "")
	}
	st, err := store.Open(data, store.Options{Logger: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	want := announce.HostName(st.NodeID())
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if err := tlsCommand([]string{"self-signed"}, &out); err != nil || !strings.Contains(out.String(), want) || strings.Contains(out.String(), "note:") {
		t.Fatalf("self-signed: %v %q, want %s", err, out.String(), want)
	}
}

// The public names of MASSIMO_LOCAL_NAMES: tls self-signed warns of one
// when it makes the CA certificate for it, a name taken out stays in the
// CA certificate, and tls ca -renew takes it out; a name the files cover
// is left to them.
func TestTLSLocalNamesCommands(t *testing.T) {
	data := t.TempDir()
	t.Setenv(env.DataVar, data)
	for _, v := range []string{tlsVar, tlsCertVar, tlsKeyVar, tlsNamesVar, "MASSIMO_LISTEN"} {
		t.Setenv(v, "")
	}
	t.Setenv(localNamesVar, "box.example.com,nas.lan")
	if err := os.WriteFile(store.IdentityKeyPath(data), store.EncodeIdentityKey(store.NewIdentityKey()), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) string {
		t.Helper()
		var out strings.Builder
		if err := tlsCommand(args, &out); err != nil {
			t.Fatalf("%q: %v\n%s", args, err, out.String())
		}
		return out.String()
	}
	ca := func() *x509.Certificate {
		t.Helper()
		c, err := certs.ReadCA(data)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	const warning = "warning:       box.example.com is a public name: get it a Let's Encrypt certificate (MASSIMO_TLS=acme, the name in MASSIMO_TLS_NAMES), then remove it from MASSIMO_LOCAL_NAMES."
	if out := run("self-signed"); !strings.Contains(out, warning) {
		t.Fatalf("the first: %q", out)
	}
	if out := run("self-signed"); strings.Contains(out, "warning:") {
		t.Fatalf("warned again: %q", out)
	}
	wide := ca()

	t.Setenv(localNamesVar, "nas.lan")
	if out := run("self-signed"); strings.Contains(out, "box.example.com") || !bytes.Equal(ca().Raw, wide.Raw) {
		t.Fatalf("a name taken out: %q, the CA the same %v", out, bytes.Equal(ca().Raw, wide.Raw))
	}
	file := filepath.Join(t.TempDir(), "ca.pem")
	out := run("ca", "-renew", file)
	for _, want := range []string{"made the box's CA certificate again", "devices that installed the old one keep the wider limit until they install the new one", "wrote " + file} {
		if !strings.Contains(out, want) {
			t.Errorf("ca -renew: no %q in %q", want, out)
		}
	}
	narrow := ca()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if blk, _ := pem.Decode(b); blk == nil || !bytes.Equal(blk.Bytes, narrow.Raw) || certs.LimitOf(narrow).Allows("box.example.com") || !certs.LimitOf(narrow).Allows("nas.lan") {
		t.Errorf("the certificate written permits %v", narrow.PermittedDNSDomains)
	}
	if out := run("ca", "-renew"); strings.Contains(out, "BEGIN CERTIFICATE") || !strings.Contains(out, "massimo tls ca <file>") {
		t.Errorf("-renew alone: %q", out)
	}
	if err := tlsCommand([]string{"ca", "a", "b"}, io.Discard); err == nil {
		t.Error("two files taken")
	}
	after := filepath.Join(t.TempDir(), "after.pem")
	if out := run("ca", after, "-renew"); !strings.Contains(out, "made the box's CA certificate again") || !strings.Contains(out, "wrote "+after) {
		t.Errorf("the file before -renew: %q", out)
	}

	// A name given by hand stays, until -names is given again.
	if out := run("self-signed", "-names", "hand.local"); !strings.Contains(out, "hand.local") {
		t.Errorf("-names: %q", out)
	}
	if out := run("self-signed"); !strings.Contains(out, "hand.local") {
		t.Errorf("without -names: %q", out)
	}
	if out := run("self-signed", "-names", ""); strings.Contains(out, "hand.local") {
		t.Errorf("-names \"\": %q", out)
	}

	certPath, keyPath, _ := testkit.CertPair(t, t.TempDir())
	t.Setenv(tlsCertVar, certPath)
	t.Setenv(tlsKeyVar, keyPath)
	if out := run("self-signed"); !strings.Contains(out, "(the public certificate is for them)") || !strings.Contains(out, "localhost") {
		t.Errorf("a name the files cover: %q", out)
	}
	if err := tlsCommand([]string{"self-signed", "-names", "localhost"}, io.Discard); err == nil || !strings.Contains(err.Error(), "the public certificate is for localhost") {
		t.Errorf("a covered name asked for: %v", err)
	}
	t.Setenv(localNamesVar, "nas.lan,other.example.com")
	if out := run("self-signed"); !strings.Contains(out, "other.example.com is a public name: get it a certificate of a public CA, in your certificate files or with MASSIMO_TLS=acme") {
		t.Errorf("the warning with files: %q", out)
	}
}

// tls show prints what massimo config prints of the TLS: the names given
// and whom plain HTTP is for among it, and no HSTS days, which the box's
// own certificate never sends.
func TestTLSShowIsConfigsView(t *testing.T) {
	data := t.TempDir()
	t.Setenv(env.DataVar, data)
	t.Setenv(tlsVar, "self-signed")
	t.Setenv(tlsCertVar, "")
	t.Setenv(tlsKeyVar, "")
	t.Setenv(tlsNamesVar, "nas.lan")
	t.Setenv(localNamesVar, "cube.lan")
	t.Setenv(hstsVar, "30")
	t.Setenv("MASSIMO_LISTEN", "")
	certPath, keyPath := certs.SelfSignedPaths(data)
	if _, err := certs.Generate(certPath, keyPath, []string{"pi", "nas.lan"}, time.Now()); err != nil {
		t.Fatal(err)
	}
	var show, config strings.Builder
	if err := tlsCommand([]string{"show"}, &show); err != nil {
		t.Fatal(err)
	}
	printTLS(&config)
	if show.String() != config.String() || strings.Contains(show.String(), "hsts") || !strings.Contains(show.String(), "plain http:") || !strings.Contains(show.String(), "names given: cube.lan, nas.lan") {
		t.Fatalf("tls show:\n%s\nconfig:\n%s", show.String(), config.String())
	}
}
