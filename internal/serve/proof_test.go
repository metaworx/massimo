// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serve

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// The signed answer over the server's port (docs/api-v1.md, "The signed
// answer"): the box's signing key signs, never a key of a served
// certificate, and the answer names the certificate the connection showed,
// the public one or the box's, in a resumed session too; through a trusted
// proxy the origin, and nothing in plain HTTP from this computer.
func TestPortServerProof(t *testing.T) {
	t.Parallel()
	st := storekit.Open(t, "")
	p := servePortOf(t, server.Options{
		Store:          st,
		Token:          "secret", // an open server answers its local network alone
		PublicURL:      "https://massimo.example.invalid",
		TrustedProxies: []netip.Prefix{netip.MustParsePrefix("192.0.2.1/32")},
	}, boxIdentity{key: st.CAKey(), node: st.NodeID()})
	nonce := base64.StdEncoding.EncodeToString(make([]byte, 32))
	body := `{"purpose":"address","nonce":"` + nonce + `","origin":"https://massimo.example.invalid"}`

	// ask sends the request, its last two lines checked against the
	// signature of the signing certificate of the box's CA.
	ask := func(client *http.Client, scheme, forwarded string) (kind, value string, resp *http.Response) {
		t.Helper()
		// Built by hand, not through testkit.Request: it goes through the client it is given (the port's own, or over),
		// whose TLS configuration and redirect handling the test sets, which http.DefaultClient has not.
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, scheme+"://"+p.addr+"/api/v1/server-proof", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if forwarded != "" {
			req.Header.Set("X-Forwarded-For", forwarded)
		}
		resp, err = client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			b, _ := io.ReadAll(resp.Body)
			return "", string(b), resp
		}
		var proof certs.Proof
		if err := json.NewDecoder(resp.Body).Decode(&proof); err != nil {
			t.Fatal(err)
		}
		der, err := base64.StdEncoding.DecodeString(proof.Certificate)
		if err != nil {
			t.Fatal(err)
		}
		leaf, err := x509.ParseCertificate(der)
		if err != nil {
			t.Fatal(err)
		}
		if got := certs.Fingerprint(der); got == p.box || got == p.public || leaf.Subject.CommonName != certs.ProofCommonName || len(leaf.DNSNames)+len(leaf.IPAddresses) != 0 {
			t.Errorf("the answer's certificate %s %q %v %v, want the signing one", got, leaf.Subject.CommonName, leaf.DNSNames, leaf.IPAddresses)
		}
		spki, err := x509.MarshalPKIXPublicKey(&st.CAKey().PublicKey)
		if err != nil {
			t.Fatal(err)
		}
		if proof.CAKey != base64.StdEncoding.EncodeToString(spki) {
			t.Errorf("the answer's CA key %q, want the box's", proof.CAKey)
		}
		ca := &x509.Certificate{PublicKey: &st.CAKey().PublicKey, PublicKeyAlgorithm: x509.ECDSA, KeyUsage: x509.KeyUsageCertSign, IsCA: true, BasicConstraintsValid: true, Version: 3}
		if err := ca.CheckSignature(leaf.SignatureAlgorithm, leaf.RawTBSCertificate, leaf.Signature); err != nil {
			t.Errorf("the answer's certificate is not the CA's: %v", err)
		}
		sig, err := base64.StdEncoding.DecodeString(proof.Signature)
		if err != nil {
			t.Fatal(err)
		}
		if err := leaf.CheckSignature(x509.ECDSAWithSHA256, []byte(proof.Text), sig); err != nil {
			t.Errorf("the signature: %v", err)
		}
		lines := strings.Split(proof.Text, "\n")
		if len(lines) != 6 || lines[2] != nonce || lines[3] != st.NodeID() {
			t.Fatalf("the text %q", proof.Text)
		}
		return lines[4], lines[5], resp
	}
	seen := func(resp *http.Response) string { return certs.Fingerprint(resp.TLS.PeerCertificates[0].Raw) }

	sessions := &anySession{}
	for _, c := range []struct{ name, fingerprint string }{{"localhost", p.public}, {"massimo.example.invalid", p.box}} {
		for _, what := range []string{"a session", "a resumed one"} {
			kind, value, resp := ask(p.client(c.name, sessions), "https", "")
			if kind != "cert" || value != c.fingerprint || seen(resp) != c.fingerprint {
				t.Errorf("%s, %s: %s %s, want cert %s", c.name, what, kind, value, c.fingerprint)
			}
			if resumed := what == "a resumed one"; resp.TLS.DidResume != resumed {
				t.Errorf("%s, %s: resumed %v", c.name, what, resp.TLS.DidResume)
			}
		}
	}

	plain := p.client("", nil)
	if _, said, resp := ask(plain, "http", ""); resp.StatusCode != http.StatusForbidden || !strings.Contains(said, `"server_proof_unvouched"`) {
		t.Errorf("plain from this computer: %d %s", resp.StatusCode, said)
	}
	p.ln.from.Store(&net.TCPAddr{IP: net.ParseIP("192.0.2.1"), Port: 40000})
	over := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: "localhost"}, DisableKeepAlives: true}, Timeout: plain.Timeout}
	for what, c := range map[string]struct {
		scheme string
		client *http.Client
	}{"plain": {"http", plain}, "TLS": {"https", over}} {
		if kind, value, _ := ask(c.client, c.scheme, "198.51.100.7"); kind != "origin" || value != "https://massimo.example.invalid" {
			t.Errorf("a trusted proxy, %s: %s %s", what, kind, value)
		}
	}
}
