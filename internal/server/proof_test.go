// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/testkit"
)

// proofSource is a certificate source that signs with a certificate of the
// test's and names public hosts, as certs.ByName does.
type proofSource struct {
	fakeSource
	cert  *tls.Certificate
	hosts []string
}

func (s proofSource) Prove(text string) (certs.Proof, error) { return certs.SignProof(s.cert, text) }
func (s proofSource) PublicHosts() []string                  { return s.hosts }

// testCA is a CA key and its certificate, made for a test.
type testCA struct {
	key  *ecdsa.PrivateKey
	cert *x509.Certificate
}

func newTestCA(t *testing.T) testCA {
	t.Helper()
	key := newECKey(t)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "test CA"},
		NotBefore: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), NotAfter: time.Date(2126, 1, 1, 0, 0, 0, 0, time.UTC),
		KeyUsage: x509.KeyUsageCertSign, IsCA: true, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return testCA{key, cert}
}

func newECKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// parseRawKey is the P-256 key of the hex number raw.
func parseRawKey(t *testing.T, raw string) *ecdsa.PrivateKey {
	t.Helper()
	b, err := hex.DecodeString(raw)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), b)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

// leaf is a server certificate the CA signs, good until notAfter.
func (ca testCA) leaf(t *testing.T, notAfter time.Time) *tls.Certificate {
	t.Helper()
	key := newECKey(t)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "box.example.invalid"},
		DNSNames: []string{"box.example.invalid"}, NotBefore: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), NotAfter: notAfter,
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca.cert, &key.PublicKey, ca.key)
	if err != nil {
		t.Fatal(err)
	}
	return &tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

var farAway = time.Date(2125, 1, 1, 0, 0, 0, 0, time.UTC)

// testNonce is an asker's random number, b as each of its 32 bytes.
func testNonce(b byte) string {
	return base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{b}, proofNonceLen))
}

// proofAsk is one request for a signed answer.
type proofAsk struct {
	peer    string // the TCP peer, "" for one far away
	tls     bool   // over the server's own TLS
	shown   string // the fingerprint of the certificate the connection showed
	host    string // the Host
	headers []string
	body    any // a string is sent as it is
}

func askProof(t *testing.T, s *Server, a proofAsk) (*httptest.ResponseRecorder, certs.Proof) {
	t.Helper()
	body, ok := a.body.(string)
	if !ok {
		b, err := json.Marshal(a.body)
		if err != nil {
			t.Fatal(err)
		}
		body = string(b)
	}
	host := a.host
	if host == "" {
		host = "massimo.example.invalid:8099"
	}
	req := httptest.NewRequest(http.MethodPost, "http://"+host+"/api/v1/server-proof", strings.NewReader(body))
	peer := a.peer
	if peer == "" {
		peer = "203.0.113.9"
	}
	req.RemoteAddr = net.JoinHostPort(peer, "40000")
	if a.tls {
		req.TLS = &tls.ConnectionState{}
		rec := &certs.Record{}
		if a.shown != "" {
			rec.Set(certs.Shown{Status: certs.Status{Fingerprint: a.shown}})
		}
		req = req.WithContext(certs.WithRecord(req.Context(), rec))
	}
	for i := 0; i+1 < len(a.headers); i += 2 {
		req.Header.Set(a.headers[i], a.headers[i+1])
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	var p certs.Proof
	if rec.Code == http.StatusOK {
		if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
			t.Fatal(err)
		}
	}
	return rec, p
}

// kindAndValue are an answer's last two lines, the others checked.
func kindAndValue(t *testing.T, s *Server, p certs.Proof, nonce string) [2]string {
	t.Helper()
	lines := strings.Split(p.Text, "\n")
	if len(lines) != 6 || lines[0] != "massimo server proof v1" || lines[1] != "address" || lines[2] != nonce || lines[3] != s.opts.Store.NodeID() {
		t.Fatalf("the text %q", p.Text)
	}
	return [2]string{lines[4], lines[5]}
}

func proofServer(t *testing.T, o Options, src certs.Source, edits ...func(*Options)) *Server {
	t.Helper()
	so := storeOptions(t, t.TempDir(), "secret")
	so.TLS, so.TrustedProxies, so.PublicURL, so.ProxyCerts, so.PlainHTTP, so.Logger = src, o.TrustedProxies, o.PublicURL, o.ProxyCerts, o.PlainHTTP, o.Logger
	for _, e := range edits {
		e(&so)
	}
	return startServer(t, quiet(), withOptions(so)).s
}

func proofBody(nonce, origin string) map[string]string {
	return map[string]string{"purpose": "address", "nonce": nonce, "origin": origin}
}

// Each row of the plan's table (AP ServerTrust, "The signed answer").
func TestServerProofRows(t *testing.T) {
	t.Parallel()
	ca := newTestCA(t)
	src := proofSource{fakeSource{certs.Status{Source: "self-signed"}}, ca.leaf(t, farAway), []string{"files.example.invalid", "192.0.2.7", "2001:db8::7"}}
	proxies, err := ParseTrustedProxies("192.0.2.1")
	if err != nil {
		t.Fatal(err)
	}
	logger, logs := testkit.FailureLog(t, slog.LevelWarn)
	o := Options{TrustedProxies: proxies, PublicURL: "https://Massimo.Example.invalid:443/heating",
		PlainHTTP: PlainHTTP{All: true}, Logger: logger}
	certPath, _, der := testkit.CertPair(t, t.TempDir())
	withCerts := o
	withCerts.ProxyCerts = []string{certPath}
	unread := o
	unread.ProxyCerts = []string{filepath.Join(t.TempDir(), "none.pem")}
	byName, byCerts, byNothing := proofServer(t, o, src), proofServer(t, withCerts, src), proofServer(t, unread, src)
	address, dot := o, o
	address.PublicURL, dot.PublicURL = "https://192.0.2.20", "https://massimo.example.invalid./"
	byAddress, byDot := proofServer(t, address, src), proofServer(t, dot, src)

	nonce, own := testNonce(1), "https://massimo.example.invalid"
	xff := []string{"X-Forwarded-For", "198.51.100.7"}
	for _, c := range []struct {
		what        string
		s           *Server
		a           proofAsk
		kind, value string
		status      int
		code        string
	}{
		{"own TLS", byName, proofAsk{tls: true, shown: "SHA256:AA"}, "cert", "SHA256:AA", 200, ""},
		// The origin is not what a cert answer rests on.
		{"own TLS, a foreign origin", byName, proofAsk{tls: true, shown: "SHA256:AA", body: proofBody(nonce, "https://other.example.invalid")}, "cert", "SHA256:AA", 200, ""},
		{"own TLS, headers of no trusted proxy", byName, proofAsk{tls: true, shown: "SHA256:AA", headers: xff}, "cert", "SHA256:AA", 200, ""},
		{"own TLS from the proxy's address, no header", byName, proofAsk{peer: "192.0.2.1", tls: true, shown: "SHA256:AA"}, "cert", "SHA256:AA", 200, ""},
		{"a trusted proxy with its files", byCerts, proofAsk{peer: "192.0.2.1", headers: xff}, "cert", certs.Fingerprint(der), 200, ""},
		{"a trusted proxy over TLS with its files", byCerts, proofAsk{peer: "192.0.2.1", tls: true, shown: "SHA256:AA", headers: xff}, "cert", certs.Fingerprint(der), 200, ""},
		{"a trusted proxy without files", byName, proofAsk{peer: "192.0.2.1", headers: xff}, "origin", own, 200, ""},
		{"a trusted proxy over TLS without files", byName, proofAsk{peer: "192.0.2.1", tls: true, shown: "SHA256:AA", headers: []string{"X-Forwarded-Proto", "https"}}, "origin", own, 200, ""},
		{"a name of the public certificate", byName, proofAsk{peer: "192.0.2.1", headers: xff, body: proofBody(nonce, "https://files.example.invalid")}, "origin", "https://files.example.invalid", 200, ""},
		// An address by number is never signed (Analysis, 4.2).
		{"an IPv4 address of the public certificate", byName, proofAsk{peer: "192.0.2.1", headers: xff, body: proofBody(nonce, "https://192.0.2.7")}, "", "", 403, "server_proof_origin_foreign"},
		{"an IPv6 address of the public certificate", byName, proofAsk{peer: "192.0.2.1", headers: xff, body: proofBody(nonce, "https://[2001:db8::7]")}, "", "", 403, "server_proof_origin_foreign"},
		{"a public URL that is an address", byAddress, proofAsk{peer: "192.0.2.1", headers: xff, body: proofBody(nonce, "https://192.0.2.20")}, "", "", 403, "server_proof_origin_foreign"},
		{"a public URL with the full name's dot", byDot, proofAsk{peer: "192.0.2.1", headers: xff}, "origin", own, 200, ""},
		{"files that do not read", byNothing, proofAsk{peer: "192.0.2.1", headers: xff}, "", "", 503, "server_proof_no_proxy_certificate"},
		{"plain from this computer", byName, proofAsk{peer: "127.0.0.1"}, "", "", 403, "server_proof_unvouched"},
		{"plain from a caller of plain HTTP with a header", byName, proofAsk{headers: xff}, "", "", 403, "server_proof_unvouched"},
		{"plain from the proxy's address, no header", byName, proofAsk{peer: "192.0.2.1"}, "", "", 403, "server_proof_unvouched"},
		{"TLS with no certificate noted", byName, proofAsk{tls: true}, "", "", 403, "server_proof_unvouched"},
	} {
		if c.a.body == nil {
			c.a.body = proofBody(nonce, own)
		}
		rec, p := askProof(t, c.s, c.a)
		if rec.Code != c.status || c.code != "" && !strings.Contains(rec.Body.String(), `"`+c.code+`"`) {
			t.Errorf("%s: %d %s", c.what, rec.Code, rec.Body)
			continue
		}
		if c.status != 200 {
			continue
		}
		if got := kindAndValue(t, c.s, p, nonce); got != [2]string{c.kind, c.value} {
			t.Errorf("%s: %q, want %q %q", c.what, got, c.kind, c.value)
		}
		if rec.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("%s: cached", c.what)
		}
	}
	logs.Has(t, 0, "the files that do not read", func(r testkit.Record) bool {
		return r.Msg == "api: signed answer refused" && strings.Contains(r.Line, "server_proof_no_proxy_certificate")
	})

	// A foreign origin, also one that only looks like an own one.
	for i, origin := range []string{"https://other.example.invalid", "http://massimo.example.invalid", "https://massimo.example.invalid:8443",
		"https://massimo.example.invalid/", "https://massimo.example.invalid.", "https://MASSIMO.example.invalid", "massimo.example.invalid", ""} {
		rec, _ := askProof(t, byName, proofAsk{peer: "192.0.2.1", headers: []string{"X-Forwarded-For", "198.51.100." + strconv.Itoa(20+i)}, body: proofBody(nonce, origin)})
		if rec.Code != 403 || !strings.Contains(rec.Body.String(), `"server_proof_origin_foreign"`) {
			t.Errorf("origin %q: %d %s", origin, rec.Code, rec.Body)
		}
	}
}

// Nothing a request says in Host or in a forwarding header is signed: not
// an address it names, and the answer's text stays what it was.
func TestServerProofSignsNoHeader(t *testing.T) {
	t.Parallel()
	ca := newTestCA(t)
	src := proofSource{fakeSource{certs.Status{Source: "self-signed"}}, ca.leaf(t, farAway), nil}
	proxies, err := ParseTrustedProxies("192.0.2.1")
	if err != nil {
		t.Fatal(err)
	}
	s := proofServer(t, Options{TrustedProxies: proxies, PublicURL: "https://massimo.example.invalid"}, src)
	nonce := testNonce(2)
	foreign := []string{"X-Forwarded-For", "198.51.100.7", "X-Forwarded-Host", "other.example.invalid", "X-Forwarded-Proto", "https",
		"X-Forwarded-Port", "8443", "Forwarded", "for=198.51.100.7;host=other.example.invalid;proto=https"}
	for what, a := range map[string]proofAsk{
		"a proxy": {peer: "192.0.2.1", headers: []string{"X-Forwarded-For", "198.51.100.7"}},
		"TLS":     {tls: true, shown: "SHA256:AA"},
	} {
		a.body = proofBody(nonce, "https://massimo.example.invalid")
		_, plain := askProof(t, s, a)
		a.host, a.headers = "other.example.invalid", foreign
		rec, said := askProof(t, s, a)
		if rec.Code != 200 || plain.Text == "" || said.Text != plain.Text || strings.Contains(said.Text, "other.example.invalid") {
			t.Errorf("%s: %d %q, without the headers %q", what, rec.Code, said.Text, plain.Text)
		}
	}
	// What the headers name is no origin of the server's.
	rec, _ := askProof(t, s, proofAsk{peer: "192.0.2.1", host: "other.example.invalid", headers: foreign,
		body: proofBody(nonce, "https://other.example.invalid")})
	if rec.Code != 403 || !strings.Contains(rec.Body.String(), `"server_proof_origin_foreign"`) {
		t.Errorf("the forwarded host: %d %s", rec.Code, rec.Body)
	}
}

// What is read of a request and how many of one address are answered; a
// server with no certificate of a CA of its own, or no store, signs none.
func TestServerProofRequests(t *testing.T) {
	t.Parallel()
	ca := newTestCA(t)
	src := proofSource{fakeSource{certs.Status{Source: "self-signed"}}, ca.leaf(t, farAway), nil}
	s := proofServer(t, Options{}, src)
	nonce := testNonce(3)
	// Each from its own address, to stay within the bound of one.
	n := 0
	ask := func(s *Server, body any) (int, string) {
		t.Helper()
		n++
		rec, _ := askProof(t, s, proofAsk{peer: "203.0.113." + strconv.Itoa(n), tls: true, shown: "SHA256:AA", body: body})
		return rec.Code, rec.Body.String()
	}
	for what, body := range map[string]any{
		"not JSON":              "nonce",
		"no purpose":            map[string]string{"nonce": nonce},
		"another purpose":       map[string]string{"nonce": nonce, "purpose": "session"},
		"two lines as purpose":  map[string]string{"nonce": nonce, "purpose": "address\ncert"},
		"no nonce":              map[string]string{"purpose": "address"},
		"a short nonce":         proofBody(base64.StdEncoding.EncodeToString(make([]byte, 31)), ""),
		"a long nonce":          proofBody(base64.StdEncoding.EncodeToString(make([]byte, 33)), ""),
		"a newline in it":       proofBody(nonce[:10]+"\n"+nonce[10:], ""),
		"no padding":            proofBody(strings.TrimRight(nonce, "="), ""),
		"other bits in the end": proofBody(nonce[:len(nonce)-2]+string(nonce[len(nonce)-2]+1)+"=", ""),
		"too large":             proofBody(nonce, strings.Repeat("a", maxProofBody)),
	} {
		if code, said := ask(s, body); code != 400 {
			t.Errorf("%s: %d %s", what, code, said)
		}
	}
	for i := range proofBurst {
		if rec, _ := askProof(t, s, proofAsk{peer: "198.51.100.1", tls: true, shown: "SHA256:AA", body: proofBody(nonce, "")}); rec.Code != 200 {
			t.Fatalf("request %d: %d %s", i+1, rec.Code, rec.Body)
		}
	}
	rec, _ := askProof(t, s, proofAsk{peer: "198.51.100.1", tls: true, shown: "SHA256:AA", body: proofBody(nonce, "")})
	if rec.Code != 429 || !strings.Contains(rec.Body.String(), `"server_proof_too_many"`) || rec.Header().Get("Retry-After") != "60" {
		t.Errorf("over the bound: %d %s %q", rec.Code, rec.Body, rec.Header().Get("Retry-After"))
	}
	if code, said := ask(s, proofBody(nonce, "")); code != 200 {
		t.Errorf("another address: %d %s", code, said)
	}

	noCA := proofServer(t, Options{}, src, func(o *Options) { o.TLS = fakeSource{certs.Status{Source: "files"}} })
	if code, said := ask(noCA, proofBody(nonce, "")); code != 403 || !strings.Contains(said, `"server_proof_unvouched"`) {
		t.Errorf("no CA: %d %s", code, said)
	}
	noStore := startServer(t, quiet(), withOptions(Options{Token: "secret", TLS: src})).s
	if code, said := ask(noStore, proofBody(nonce, "")); code != 403 || !strings.Contains(said, `"server_proof_unvouched"`) {
		t.Errorf("no store: %d %s", code, said)
	}
}

// A certificate the proxy shows that is in none of its files is logged
// when the system information reads it.
func TestServerProofProxyMismatchLogged(t *testing.T) {
	t.Parallel()
	certPath, _, _ := testkit.CertPair(t, t.TempDir())
	logger, logs := testkit.FailureLog(t, slog.LevelWarn)
	proxy := httptest.NewTLSServer(http.NotFoundHandler())
	t.Cleanup(proxy.Close)
	s := proofServer(t, Options{ProxyCerts: []string{certPath}, Logger: logger}, proofSource{})
	s.checkProxy(proxy.Listener.Addr().String(), "example.com")
	logs.Has(t, 0, "the mismatch", func(r testkit.Record) bool {
		return r.Msg == "the proxy's certificate is none of the files'" && strings.Contains(r.Line, certs.Fingerprint(proxy.Certificate().Raw))
	})
}

func TestOriginOf(t *testing.T) {
	t.Parallel()
	for address, want := range map[string]string{
		"https://Massimo.Example.INVALID/heating?x=1": "https://massimo.example.invalid",
		"https://massimo.example.invalid:443":         "https://massimo.example.invalid",
		"HTTPS://massimo.example.invalid:8443/":       "https://massimo.example.invalid:8443",
		"https://heizung-büro.example.invalid":        "https://xn--heizung-bro-1hb.example.invalid",
		"https://massimo.example.invalid.":            "https://massimo.example.invalid",
		"https://massimo.example.invalid.:8443/x":     "https://massimo.example.invalid:8443",
		"https://box2.example.invalid":                "https://box2.example.invalid",
		"https://0x.example.invalid":                  "https://0x.example.invalid",
		"https://[2001:DB8:0::7]:8443":                "",
		"https://[fe80::1%25eth0]":                    "",
		"https://192.0.2.7":                           "",
		"https://192.0.2.7.":                          "",
		"https://192.0.2.7:8443":                      "",
		"https://127.1":                               "",
		"https://2130706433":                          "",
		"https://0x7f000001":                          "",
		"https://１９２.0.2.7":                           "",
		"https://.":                                   "",
		"https://massimo.example.invalid:0":           "",
		"https://massimo.example.invalid:70000":       "",
		"http://massimo.example.invalid":              "",
		"massimo.example.invalid":                     "",
		"":                                            "",
	} {
		if got := originOf(address); got != want {
			t.Errorf("%q: %q, want %q", address, got, want)
		}
	}
}

// One bound for one host: an IPv6 caller's is that of its /64.
func TestServerProofBoundPerNet(t *testing.T) {
	t.Parallel()
	ca := newTestCA(t)
	s := proofServer(t, Options{}, proofSource{fakeSource{certs.Status{Source: "self-signed"}}, ca.leaf(t, farAway), nil})
	ask := func(peer string) int {
		t.Helper()
		rec, _ := askProof(t, s, proofAsk{peer: peer, tls: true, shown: "SHA256:AA", body: proofBody(testNonce(4), "")})
		return rec.Code
	}
	for i := range proofBurst {
		if code := ask("2001:db8:1:2::" + strconv.FormatInt(int64(i+1), 16)); code != 200 {
			t.Fatalf("request %d: %d", i+1, code)
		}
	}
	for peer, want := range map[string]int{
		"2001:db8:1:2:ffff:ffff:ffff:ffff": 429,
		"2001:db8:1:3::1":                  200,
		"203.0.113.50":                     200,
	} {
		if code := ask(peer); code != want {
			t.Errorf("%s: %d, want %d", peer, code, want)
		}
	}
}

// The proxy's certificate files are read beside the requests, so that a
// change is noted when it is made.
func TestServerProofReadsProxyCerts(t *testing.T) {
	t.Parallel()
	certPath, _, _ := testkit.CertPair(t, t.TempDir())
	other, _, der := testkit.CertPair(t, t.TempDir())
	renewed, err := os.ReadFile(other)
	if err != nil {
		t.Fatal(err)
	}
	logger, logs := testkit.FailureLog(t, slog.LevelInfo)
	proofServer(t, Options{ProxyCerts: []string{certPath}, Logger: logger}, proofSource{},
		func(o *Options) { o.proxyCertsEvery = 10 * time.Millisecond })
	if err := os.WriteFile(certPath, renewed, 0o600); err != nil {
		t.Fatal(err)
	}
	// The time of its own, which a coarse clock of the file system would
	// not give.
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(certPath, later, later); err != nil {
		t.Fatal(err)
	}
	logs.Await(t, 0, "the change, with no request", func(r testkit.Record) bool {
		return strings.Contains(r.Line, "the proxy's certificate changed") && strings.Contains(r.Line, certs.Fingerprint(der))
	})
}

// The registration's limit keeps the addresses bounded.
func TestRequestLimitBounded(t *testing.T) {
	t.Parallel()
	l := requestLimit{burst: 1, window: time.Minute}
	now := time.Now()
	for i := range maxTracked + 50 {
		if !l.allow(strconv.Itoa(i), now) {
			t.Fatalf("address %d refused", i)
		}
	}
	if len(l.seen) > maxTracked {
		t.Errorf("%d addresses kept", len(l.seen))
	}
	if !l.allow("later", now.Add(2*time.Minute)) || len(l.seen) != 1 {
		t.Errorf("past requests not dropped: %d", len(l.seen))
	}
}

// proofVector is testdata/server_proof_vector.json: answers the server
// gave, or a key of its box signed, with what the app asked and saw, and
// whether it is to take each (docs/api-v1.md, "The signed answer"). The
// app's tests read it too. The CA key is the fake one of the key file's
// vector (internal/store/testdata/identity_key_vector.json); no private
// key is in the file.
type proofVector struct {
	Note string `json:"note"`
	// CAPublic is the pinned CA's public key, SubjectPublicKeyInfo.
	CAPublic string `json:"ca_public_spki_der_base64"`
	NodeID   string `json:"node_id"`
	// At is the time the app checks at.
	At    time.Time         `json:"at"`
	Cases []proofVectorCase `json:"cases"`
}

type proofVectorCase struct {
	Name  string `json:"name"`
	Taken bool   `json:"taken"`
	// RefusedFor is the one rule a case that is not taken fails.
	RefusedFor string `json:"refused_for,omitempty"`
	// Asked is what the app sent, Seen the certificate its own connection
	// saw, DER, whose fingerprint the app forms itself.
	Asked struct {
		Purpose string `json:"purpose"`
		Nonce   string `json:"nonce"`
		Origin  string `json:"origin"`
	} `json:"asked"`
	Seen   string      `json:"seen_certificate_der_base64"`
	Answer certs.Proof `json:"answer"`
}

const proofVectorFile = "testdata/server_proof_vector.json"

// appRefuses is the app's rule, written from docs/api-v1.md alone, a
// second implementation of what the server signs: "" where the app takes
// the answer, else the first rule it fails.
func appRefuses(t *testing.T, v proofVector, c proofVectorCase) string {
	t.Helper()
	decode := func(s string) []byte {
		b, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	pinned, err := x509.ParsePKIXPublicKey(decode(v.CAPublic))
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(decode(c.Answer.Certificate))
	if err != nil {
		t.Fatal(err)
	}
	ca := &x509.Certificate{PublicKey: pinned, PublicKeyAlgorithm: x509.ECDSA, KeyUsage: x509.KeyUsageCertSign, IsCA: true, BasicConstraintsValid: true, Version: 3}
	if ca.CheckSignature(leaf.SignatureAlgorithm, leaf.RawTBSCertificate, leaf.Signature) != nil {
		return "ca"
	}
	if v.At.Before(leaf.NotBefore) || v.At.After(leaf.NotAfter) {
		return "dates"
	}
	if leaf.Subject.CommonName != "massimo server proof" {
		return "name"
	}
	if leaf.CheckSignature(x509.ECDSAWithSHA256, []byte(c.Answer.Text), decode(c.Answer.Signature)) != nil {
		return "signature"
	}
	lines := strings.Split(c.Answer.Text, "\n")
	switch {
	case len(lines) != 6 || lines[0] != "massimo server proof v1":
		return "label"
	case lines[1] != c.Asked.Purpose:
		return "purpose"
	case lines[2] != c.Asked.Nonce:
		return "nonce"
	case lines[3] != v.NodeID:
		return "node"
	}
	// The fingerprint as docs/api-v1.md writes it.
	var pairs []string
	for _, b := range sha256.Sum256(decode(c.Seen)) {
		pairs = append(pairs, fmt.Sprintf("%02X", b))
	}
	seen := "SHA256:" + strings.Join(pairs, ":")
	if lines[4] == "cert" && slices.Contains(strings.Split(lines[5], ","), seen) || lines[4] == "origin" && lines[5] == c.Asked.Origin {
		return ""
	}
	return "value"
}

// selfSigned is a proxy's own certificate, good for the vector's time, as
// PEM and DER.
func selfSigned(t *testing.T) (pemBytes, der []byte) {
	t.Helper()
	key := newECKey(t)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(3), Subject: pkix.Name{CommonName: "massimo.example.invalid"},
		DNSNames: []string{"massimo.example.invalid"}, NotBefore: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), NotAfter: farAway,
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), der
}

// proofBox is the certificate source of a box of its own data directory
// under the CA key ca, as a server has it, its certificates made at the
// time at: what it signs is what the product signs.
func proofBox(t *testing.T, ca *ecdsa.PrivateKey, at time.Time) *certs.ByName {
	t.Helper()
	box, _ := boxOf(t, ca, at)
	return box
}

// boxOf is proofBox with the options its box was made by, whose data
// directory holds its files, for a test that changes them.
func boxOf(t *testing.T, ca *ecdsa.PrivateKey, at time.Time, local ...string) (*certs.ByName, certs.BoxOptions) {
	t.Helper()
	o := certs.BoxOptions{DataDir: t.TempDir(), Key: ca, Hostname: "sample-box", Local: local,
		Names: []string{"sample-box", "localhost", "127.0.0.1"}, Log: slog.New(slog.DiscardHandler), Now: func() time.Time { return at }}
	box, err := certs.OpenBox(o)
	if err != nil {
		t.Fatal(err)
	}
	return certs.NewByName(box, nil), o
}

// writeProofVector makes the vector file anew from answers of the server.
// Signatures and certificates are random, so only a deliberate change
// needs it.
func writeProofVector(t *testing.T) {
	t.Helper()
	var keys struct {
		CA struct {
			Private string `json:"private_hex"`
		} `json:"ca"`
	}
	b, err := os.ReadFile("../store/testdata/identity_key_vector.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &keys); err != nil {
		t.Fatal(err)
	}
	ca := parseRawKey(t, keys.CA.Private)
	spki, err := x509.MarshalPKIXPublicKey(&ca.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	v := proofVector{Note: "Signed answers of the server (docs/api-v1.md, \"The signed answer\"), with what the app asked and saw, and whether an app that pins the CA key takes each at the time given. " +
		"The CA key is the fake one of internal/store/testdata/identity_key_vector.json; certificates and signatures are test data of no box.",
		CAPublic: base64.StdEncoding.EncodeToString(spki), At: time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)}

	made := v.At.Add(-24 * time.Hour)
	good := proofBox(t, ca, made)
	otherCA := proofBox(t, newECKey(t), made)
	expired := proofBox(t, ca, time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC))
	early := proofBox(t, ca, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC))

	dir := t.TempDir()
	files := make([]string, 2)
	proxyCerts := make([][]byte, 2)
	for i := range files {
		pemBytes, der := selfSigned(t)
		files[i], proxyCerts[i] = filepath.Join(dir, strconv.Itoa(i)+".pem"), der
		if err := os.WriteFile(files[i], pemBytes, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	proxies, err := ParseTrustedProxies("192.0.2.1")
	if err != nil {
		t.Fatal(err)
	}
	// One store for all, so that the node id is one.
	so := storeOptions(t, t.TempDir(), "secret")
	v.NodeID = so.Store.NodeID()
	server := func(src certs.Source, files []string) *Server {
		so := so
		so.TLS, so.TrustedProxies, so.PublicURL, so.ProxyCerts = src, proxies, "https://massimo.example.invalid", files
		return startServer(t, quiet(), withOptions(so)).s
	}
	direct, byFiles := server(good, nil), server(good, files)
	served, err := good.GetCertificate(&tls.ClientHelloInfo{})
	if err != nil {
		t.Fatal(err)
	}
	leaf := served.Certificate[0]
	seen := certs.Fingerprint(leaf)
	origin := "https://massimo.example.invalid"

	add := func(name, refusedFor string, s *Server, over proofAsk, sawCert []byte, edit func(*proofVectorCase)) {
		c := proofVectorCase{Name: name, Taken: refusedFor == "", RefusedFor: refusedFor, Seen: base64.StdEncoding.EncodeToString(sawCert)}
		c.Asked.Purpose, c.Asked.Nonce, c.Asked.Origin = "address", testNonce(byte(len(v.Cases)+1)), origin
		over.body = proofBody(c.Asked.Nonce, c.Asked.Origin)
		rec, p := askProof(t, s, over)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", name, rec.Code, rec.Body)
		}
		c.Answer = p
		if edit != nil {
			edit(&c)
		}
		v.Cases = append(v.Cases, c)
	}
	// signed replaces the answer by one the box's signing key signs over
	// another text, one the server does not form.
	signed := func(old, new string) func(*proofVectorCase) {
		return func(c *proofVectorCase) {
			p, err := good.Prove(strings.Replace(c.Answer.Text, old, new, 1))
			if err != nil {
				t.Fatal(err)
			}
			c.Answer = p
		}
	}
	overTLS := proofAsk{tls: true, shown: seen}
	proxied := proofAsk{peer: "192.0.2.1", headers: []string{"X-Forwarded-For", "198.51.100.7"}}
	add("the certificate of the connection", "", direct, overTLS, leaf, nil)
	add("the first of the proxy's certificates", "", byFiles, proxied, proxyCerts[0], nil)
	add("the second of the proxy's certificates", "", byFiles, proxied, proxyCerts[1], nil)
	add("the origin used", "", direct, proxied, proxyCerts[0], nil)
	add("another certificate than the one seen", "value", direct, overTLS, proxyCerts[0], nil)
	add("a certificate none of the proxy's", "value", byFiles, proxied, leaf, nil)
	add("another origin than the one used", "value", direct, proxied, proxyCerts[0], func(c *proofVectorCase) { c.Asked.Origin = "https://other.example.invalid" })
	add("another random number", "nonce", direct, overTLS, leaf, func(c *proofVectorCase) { c.Asked.Nonce = testNonce(0xff) })
	add("another node id", "node", direct, overTLS, leaf, signed(v.NodeID, "00000000-0000-7000-8000-000000000002"))
	add("another purpose", "purpose", direct, overTLS, leaf, signed("\naddress\n", "\nsession\n"))
	add("another label", "label", direct, overTLS, leaf, signed("massimo server proof v1", "massimo server proof v2"))
	add("a text changed after the signature", "signature", direct, overTLS, proxyCerts[0], func(c *proofVectorCase) {
		c.Answer.Text = strings.Replace(c.Answer.Text, seen, certs.Fingerprint(proxyCerts[0]), 1)
	})
	// The right text, signed by the key of the box's server certificate,
	// which the CA signed too and which carries no mark.
	add("signed by the box's server certificate", "name", direct, overTLS, leaf, func(c *proofVectorCase) {
		p, err := certs.SignProof(served, c.Answer.Text)
		if err != nil {
			t.Fatal(err)
		}
		p.CAKey = c.Answer.CAKey
		c.Answer = p
	})
	add("signed under another CA", "ca", server(otherCA, nil), overTLS, leaf, nil)
	add("an expired certificate", "dates", server(expired, nil), overTLS, leaf, nil)
	add("a certificate not yet valid", "dates", server(early, nil), overTLS, leaf, nil)

	out, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(proofVectorFile, append(out, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The vector of the signed answer, for the app's tests; with
// MASSIMO_WRITE_PROOF_VECTOR=1 it is made again.
func TestServerProofVector(t *testing.T) {
	t.Parallel()
	if os.Getenv("MASSIMO_WRITE_PROOF_VECTOR") == "1" {
		writeProofVector(t)
	}
	b, err := os.ReadFile(proofVectorFile)
	if err != nil {
		t.Fatal(err)
	}
	var v proofVector
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "PRIVATE") {
		t.Error("the vector holds a private key")
	}
	kinds, refused := map[string]bool{}, map[string]int{}
	early := false
	certificate := func(name, der string) *x509.Certificate {
		b, err := base64.StdEncoding.DecodeString(der)
		if err != nil {
			t.Fatal(name, err)
		}
		c, err := x509.ParseCertificate(b)
		if err != nil {
			t.Fatal(name, err)
		}
		return c
	}
	for _, c := range v.Cases {
		early = early || certificate(c.Name, c.Answer.Certificate).NotBefore.After(v.At)
		// What the app saw is a certificate good at the time it checks.
		if seen := certificate(c.Name, c.Seen); v.At.Before(seen.NotBefore) || v.At.After(seen.NotAfter) {
			t.Errorf("%s: the certificate seen is outside its dates", c.Name)
		}
		if got := appRefuses(t, v, c); got != c.RefusedFor || c.Taken != (got == "") {
			t.Errorf("%s: refused for %q, the vector says %q, taken %v", c.Name, got, c.RefusedFor, c.Taken)
		}
		// Each answer carries the key that signed its certificate, the
		// pinned one except where another CA's box answered (D37-A).
		own := v
		own.CAPublic = c.Answer.CAKey
		if got := appRefuses(t, own, c); got == "ca" {
			t.Errorf("%s: the certificate is not signed by the key the answer carries", c.Name)
		}
		if (c.Answer.CAKey == v.CAPublic) != (c.RefusedFor != "ca") {
			t.Errorf("%s: the key the answer carries, pinned %v", c.Name, c.Answer.CAKey == v.CAPublic)
		}
		if n, err := base64.StdEncoding.DecodeString(c.Asked.Nonce); err != nil || len(n) != proofNonceLen {
			t.Errorf("%s: a number of %d bytes, %v", c.Name, len(n), err)
		}
		if !c.Taken {
			refused[c.RefusedFor]++
			continue
		}
		// A stranger who asks reads no name and no address of the box.
		if signer := certificate(c.Name, c.Answer.Certificate); len(signer.DNSNames)+len(signer.IPAddresses) != 0 {
			t.Errorf("%s: the answer's certificate names %v %v", c.Name, signer.DNSNames, signer.IPAddresses)
		}
		lines := strings.Split(c.Answer.Text, "\n")
		kinds[lines[4]] = true
		// The server forms the text as the vector holds it.
		if want := certs.ProofText(c.Asked.Purpose, c.Asked.Nonce, v.NodeID, lines[4], lines[5]); want != c.Answer.Text {
			t.Errorf("%s: the text %q, the server's %q", c.Name, c.Answer.Text, want)
		}
	}
	for _, rule := range []string{"ca", "dates", "name", "signature", "label", "purpose", "nonce", "node", "value"} {
		if refused[rule] == 0 {
			t.Errorf("no case fails the rule %q", rule)
		}
	}
	if !early {
		t.Error("no case of a certificate not yet valid")
	}
	if !kinds["cert"] || !kinds["origin"] {
		t.Errorf("the vector's kinds: %v", kinds)
	}
}
