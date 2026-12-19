// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/testkit"
)

// getCA asks for /ca.crt without a sign-in, with the headers given (pairs
// of a name and a value), through testkit.Request with Raw: no
// Authorization and no content type, only the headers given.
func getCA(t *testing.T, ts *httptest.Server, header ...string) (*http.Response, []byte) {
	t.Helper()
	headers := map[string]string{}
	for i := 0; i+1 < len(header); i += 2 {
		headers[header[i]] = header[i+1]
	}
	resp, body := testkit.Request(t, ts.URL, http.MethodGet, "/ca.crt", "", "", testkit.Raw(), testkit.WithHeaders(headers))
	return resp, []byte(body)
}

// caFile is the box's CA certificate as its data directory holds it.
func caFile(t *testing.T, o certs.BoxOptions) []byte {
	t.Helper()
	b, err := os.ReadFile(certs.CAPath(o.DataDir))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// GET /ca.crt gives the box's CA certificate to anyone, its bytes those of
// the file, under the type a browser installs and as no attachment; one
// narrowed beside the running server is served from then on, and never
// another key's. GET /api/v1/system says what it is.
func TestCACertificate(t *testing.T) {
	t.Parallel()
	key := newECKey(t)
	box, o := boxOf(t, key, time.Now(), "nas.example.invalid")
	ts := startServer(t, withOptions(Options{Token: "secret", TLS: box})).ts

	served := func() *x509.Certificate {
		t.Helper()
		resp, body := getCA(t, ts)
		h := resp.Header
		if resp.StatusCode != 200 || h.Get("Content-Type") != "application/x-x509-ca-cert" || h.Get("Content-Disposition") != "" ||
			h.Get("Cache-Control") != "no-store" || h.Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("GET /ca.crt: %d %v", resp.StatusCode, h)
		}
		blk, rest := pem.Decode(body)
		if blk == nil || blk.Type != "CERTIFICATE" || len(rest) != 0 {
			t.Fatalf("not one certificate: %q", body)
		}
		c, err := x509.ParseCertificate(blk.Bytes)
		if err != nil || !c.IsCA || !key.PublicKey.Equal(c.PublicKey) {
			t.Fatalf("not the box's CA certificate: %v", err)
		}
		return c
	}
	before := served()
	if _, body := getCA(t, ts); string(body) != string(caFile(t, o)) {
		t.Error("the bytes are not those of the CA certificate's file")
	}
	var v systemView
	if code := getJSON(t, ts, "secret", "/api/v1/system", &v); code != 200 || v.CA == nil {
		t.Fatalf("%d, CA %v", code, v.CA)
	}
	spki := before.RawSubjectPublicKeyInfo
	if v.CA.Fingerprint != certs.Fingerprint(before.Raw) || v.CA.KeyFingerprint != certs.KeyFingerprint(spki) || !v.CA.NotAfter.Equal(before.NotAfter) ||
		!slices.Equal(v.CA.Names, before.PermittedDNSDomains) || !slices.Equal(v.CA.NotBelow, before.ExcludedDNSDomains) ||
		len(v.CA.Addresses) != len(before.PermittedIPRanges) || !slices.Contains(v.CA.Addresses, "192.168.0.0/16") || !v.CA.Download {
		t.Errorf("the CA as System info has it: %+v", v.CA)
	}
	if !slices.Contains(v.CA.Names, "nas.example.invalid") {
		t.Fatalf("the added name is not in the limit: %v", v.CA.Names)
	}

	// massimo tls ca -renew beside the running server, the name gone
	narrowed := o
	narrowed.Local = nil
	if _, _, err := certs.RenewCA(narrowed); err != nil {
		t.Fatal(err)
	}
	if c := served(); slices.Contains(c.PermittedDNSDomains, "nas.example.invalid") {
		t.Errorf("the wider certificate is served after -renew: %v", c.PermittedDNSDomains)
	}

	// a file that is not of this box's CA is not served
	_, other := boxOf(t, newECKey(t), time.Now())
	if err := os.WriteFile(certs.CAPath(o.DataDir), caFile(t, other), 0o644); err != nil {
		t.Fatal(err)
	}
	served()
}

// A request through a reverse proxy gets no CA certificate, which names the
// box, whether the proxy is trusted by its address or says that it is one;
// System info says that there is no download.
func TestCACertificateNotThroughAProxy(t *testing.T) {
	t.Parallel()
	box, _ := boxOf(t, newECKey(t), time.Now())
	ts := startServer(t, withOptions(Options{Token: "secret", TLS: box})).ts
	for _, h := range [][2]string{{"X-Forwarded-For", "192.0.2.10"}, {"Forwarded", "for=192.0.2.10"}, {"X-Forwarded-Proto", "https"},
		{"X-Forwarded-Host", "massimo.example.invalid"}} {
		if resp, body := getCA(t, ts, h[0], h[1]); resp.StatusCode != 404 {
			t.Errorf("%s: %d %q", h[0], resp.StatusCode, body)
		}
	}
	_, text := testkit.Request(t, ts.URL, http.MethodGet, "/api/v1/system", "secret", "", testkit.WithoutContentType(),
		testkit.WithHeaders(map[string]string{"X-Forwarded-Proto": "https"}))
	var v systemView
	if err := json.NewDecoder(strings.NewReader(text)).Decode(&v); err != nil || v.CA == nil || v.CA.Download {
		t.Errorf("behind a proxy: %v %+v", err, v.CA)
	}

	trusted, err := ParseTrustedProxies("127.0.0.1,::1")
	if err != nil {
		t.Fatal(err)
	}
	ts = startServer(t, withOptions(Options{Token: "secret", TLS: box, TrustedProxies: trusted})).ts
	if resp, _ := getCA(t, ts); resp.StatusCode != 404 {
		t.Errorf("from a trusted proxy's address: %d", resp.StatusCode)
	}
}

// A server whose certificates no CA of the box signs has none to give.
func TestCACertificateNone(t *testing.T) {
	t.Parallel()
	for name, o := range map[string]Options{"no TLS": {Token: "secret"}, "owner's files": {Token: "secret", TLS: fakeSource{certs.Status{Source: "files"}}}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ts := startServer(t, withOptions(o)).ts
			if resp, _ := getCA(t, ts); resp.StatusCode != 404 {
				t.Errorf("GET /ca.crt: %d", resp.StatusCode)
			}
			var v map[string]any
			if code := getJSON(t, ts, "secret", "/api/v1/system", &v); code != 200 || v["ca"] != nil {
				t.Errorf("%d, ca %v", code, v["ca"])
			}
		})
	}
}
