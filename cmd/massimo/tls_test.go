// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package main

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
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
)

func TestTLSCommand(t *testing.T) {
	data := t.TempDir()
	t.Setenv(env.DataVar, data)
	t.Setenv(tlsVar, "")
	t.Setenv(tlsCertVar, "")
	t.Setenv(tlsKeyVar, "")
	t.Setenv(tlsNamesVar, "")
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
	if show.String() != config.String() || strings.Contains(show.String(), "hsts") || !strings.Contains(show.String(), "plain http:") || !strings.Contains(show.String(), "names given: nas.lan") {
		t.Fatalf("tls show:\n%s\nconfig:\n%s", show.String(), config.String())
	}
}
