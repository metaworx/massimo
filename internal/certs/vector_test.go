// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

// The known answers of what the box's CA key makes (AP ServerTrust v1.1,
// Block 4), in the one vector file of the key file's derivations
// (internal/store/identitykey_vector_test.go), which the app's tests read
// too: the CA's subject, key identifier and limit, a hand-over statement
// and the statement of a new key (AP ServerTrust v1.2, Block 12).
const vectorFile = "../store/testdata/identity_key_vector.json"

// certVector is the vector file's "certificates".
type certVector struct {
	Note         string   `json:"note"`
	CASubject    string   `json:"ca_subject"`
	SubjectKeyID string   `json:"ca_subject_key_id_hex"`
	ShortName    string   `json:"short_name"`
	AddedNames   []string `json:"added_names"`
	PermittedDNS []string `json:"permitted_dns"`
	ExcludedDNS  []string `json:"excluded_dns"`
	PermittedIPs []string `json:"permitted_ranges"`
	// NoNames is the one e-mail domain and URI host permitted.
	NoNames   string `json:"permitted_email_and_uri"`
	Statement struct {
		Kind   string `json:"kind"`
		NodeID string `json:"node_id"`
		Day    string `json:"day"`
		// Certificate is the self-signed certificate that signs, DER;
		// Text what it signs, base64 for its fingerprint in it.
		Certificate string `json:"certificate_der_base64"`
		Text        string `json:"text_base64"`
		Signature   string `json:"signature_base64"`
	} `json:"statement"`
	// NewKey is the statement of the kind "ca", which the CA key above
	// signs: it names a new CA key, whose private half is here for a test
	// that makes certificates under it.
	NewKey struct {
		NodeID     string `json:"node_id"`
		Day        string `json:"day"`
		PrivateHex string `json:"new_private_hex"`
		PublicSPKI string `json:"new_public_spki_der_base64"`
		Print      string `json:"new_fingerprint"`
		Text       string `json:"text_base64"`
		Signature  string `json:"signature_base64"`
	} `json:"new_key"`
}

// vectorCA is the CA key of the vector file.
type vectorCA struct {
	CA struct {
		PrivateHex string `json:"private_hex"`
		PublicSPKI string `json:"public_spki_der_base64"`
		Print      string `json:"fingerprint"`
	} `json:"ca"`
	Certificates certVector `json:"certificates"`
}

func readVector(t *testing.T) (vectorCA, *ecdsa.PrivateKey, []byte) {
	t.Helper()
	b, err := os.ReadFile(vectorFile)
	if err != nil {
		t.Fatal(err)
	}
	var v vectorCA
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	raw, err := hex.DecodeString(v.CA.PrivateHex)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), raw)
	if err != nil {
		t.Fatal(err)
	}
	spki, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil || base64.StdEncoding.EncodeToString(spki) != v.CA.PublicSPKI {
		t.Fatalf("the CA key of the vector: %v", err)
	}
	return v, key, spki
}

// writeVector makes the "certificates" of the vector file anew, its last
// entry; the certificate and the signature are random, so only a
// deliberate change needs it.
func writeVector(t *testing.T) {
	t.Helper()
	was, key, spki := readVector(t)
	var v certVector
	v.Note = "Made from the CA key above (docs/store.md, \"The box's certificate authority\"; docs/api-v1.md, \"Key statements\"): " +
		"the CA certificate's subject, subject key identifier and limit for the short name and the added names (server authentication the one purpose), " +
		"a hand-over statement signed by the key of the certificate given, and the statement of a new key, signed by the CA key, " +
		"which names a second CA key, made up for the tests."
	subject, err := caSubject(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	ski, err := subjectKeyID(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	v.CASubject, v.SubjectKeyID, v.ShortName = subject.CommonName, hex.EncodeToString(ski), "sample-box"
	v.AddedNames = []string{"massimo.example.invalid", "203.0.113.5", "co.uk"}
	limit := LocalLimit(v.ShortName, v.AddedNames)
	v.PermittedDNS, v.PermittedIPs = limit.Strings()
	v.ExcludedDNS, v.NoNames = limit.Excluded, noNames

	dir := t.TempDir()
	certPath, keyPath := SelfSignedPaths(dir)
	old := oldPair(t, certPath, keyPath)
	day := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	c, _, err := Load("self-signed", certPath, keyPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := signStatement(dir, testNode, spki, old, c.PrivateKey.(*ecdsa.PrivateKey), slog.New(slog.DiscardHandler), day); err != nil {
		t.Fatal(err)
	}
	list, err := Statements(dir)
	if err != nil || len(list) != 1 {
		t.Fatal(list, err)
	}
	s := &v.Statement
	s.Kind, s.NodeID, s.Day = StatementCertificate, testNode, "2026-12-14"
	s.Certificate, s.Signature = list[0].Certificate, list[0].Signature
	s.Text = base64.StdEncoding.EncodeToString([]byte(list[0].Text))

	// The hand-over statement stays as it is where there is one, since its
	// certificate is made at random.
	if was.Certificates.Statement.Text != "" {
		v.Statement = was.Certificates.Statement
	}
	fresh, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	newSPKI, err := x509.MarshalPKIXPublicKey(&fresh.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	private, err := fresh.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	of := t.TempDir()
	if err := SignNewKeyStatement(of, testNode, key, newSPKI, slog.New(slog.DiscardHandler), day); err != nil {
		t.Fatal(err)
	}
	signed, err := Statements(of)
	if err != nil || len(signed) != 1 {
		t.Fatal(signed, err)
	}
	n := &v.NewKey
	n.NodeID, n.Day = testNode, "2026-12-14"
	n.PrivateHex, n.PublicSPKI, n.Print = hex.EncodeToString(private), base64.StdEncoding.EncodeToString(newSPKI), KeyFingerprint(newSPKI)
	n.Signature, n.Text = signed[0].Signature, base64.StdEncoding.EncodeToString([]byte(signed[0].Text))

	section, err := json.MarshalIndent(v, "  ", "  ")
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(vectorFile)
	if err != nil {
		t.Fatal(err)
	}
	head, _, found := bytes.Cut(b, []byte(",\n  \"certificates\": "))
	if !found {
		head = []byte(strings.TrimSuffix(strings.TrimRight(string(b), "\n"), "\n}"))
	}
	out := append(append(head, ",\n  \"certificates\": "...), section...)
	if err := os.WriteFile(vectorFile, append(out, "\n}\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
}

// With MASSIMO_WRITE_IDENTITY_VECTOR=1 the entry is made again.
func TestServerTrustVector(t *testing.T) {
	if os.Getenv("MASSIMO_WRITE_IDENTITY_VECTOR") == "1" {
		writeVector(t)
	}
	file, key, spki := readVector(t)
	v := file.Certificates
	if subject, err := caSubject(&key.PublicKey); err != nil || subject.CommonName != v.CASubject {
		t.Errorf("subject %q, %v, vector %q", subject.CommonName, err, v.CASubject)
	}
	if got := KeyFingerprint(spki); got != file.CA.Print {
		t.Errorf("key fingerprint %q, vector %q", got, file.CA.Print)
	}
	limit := LocalLimit(v.ShortName, v.AddedNames)
	dns, ips := limit.Strings()
	if !reflect.DeepEqual(dns, v.PermittedDNS) || !reflect.DeepEqual(ips, v.PermittedIPs) || !reflect.DeepEqual(limit.Excluded, v.ExcludedDNS) || v.NoNames != noNames {
		t.Errorf("limit %q %q %q, vector %q %q %q", dns, limit.Excluded, ips, v.PermittedDNS, v.ExcludedDNS, v.PermittedIPs)
	}
	if ski, err := subjectKeyID(&key.PublicKey); err != nil || hex.EncodeToString(ski) != v.SubjectKeyID {
		t.Errorf("subject key id %x, %v, vector %s", ski, err, v.SubjectKeyID)
	}

	s := v.Statement
	der, err := base64.StdEncoding.DecodeString(s.Certificate)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	text, err := base64.StdEncoding.DecodeString(s.Text)
	if err != nil {
		t.Fatal(err)
	}
	if got := StatementText(s.Kind, s.NodeID, Fingerprint(der), spki, s.Day); got != string(text) {
		t.Errorf("statement text %q, vector %q", got, text)
	}
	// The format, spelled out, for who implements it again.
	want := []string{"massimo key statement v1", "certificate", testNode, Fingerprint(der), file.CA.PublicSPKI, "2026-12-14"}
	if string(text) != strings.Join(want, "\n") {
		t.Errorf("statement lines %q", strings.Split(string(text), "\n"))
	}
	sig, err := base64.StdEncoding.DecodeString(s.Signature)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(text)
	if pub, ok := cert.PublicKey.(*ecdsa.PublicKey); !ok || !ecdsa.VerifyASN1(pub, sum[:], sig) {
		t.Error("the vector's signature does not verify")
	}
}

// The vector's statement of a new key: the lines spelled out, the CA key's
// signature, and that a restore takes it.
func TestNewKeyStatementVector(t *testing.T) {
	t.Parallel()
	file, key, spki := readVector(t)
	n := file.Certificates.NewKey
	newSPKI, err := base64.StdEncoding.DecodeString(n.PublicSPKI)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := hex.DecodeString(n.PrivateHex)
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), raw)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := x509.MarshalPKIXPublicKey(&fresh.PublicKey); err != nil || !bytes.Equal(got, newSPKI) || KeyFingerprint(got) != n.Print {
		t.Errorf("the new CA key of the vector: %v", err)
	}
	text, err := base64.StdEncoding.DecodeString(n.Text)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"massimo key statement v1", "ca", testNode, file.CA.Print, n.PublicSPKI, n.Day}
	if string(text) != strings.Join(want, "\n") {
		t.Errorf("statement lines %q", strings.Split(string(text), "\n"))
	}
	sig, err := base64.StdEncoding.DecodeString(n.Signature)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(text)
	if !ecdsa.VerifyASN1(&key.PublicKey, sum[:], sig) {
		t.Error("the vector's signature does not verify with the CA key")
	}
	s := Statement{Text: string(text), Signature: n.Signature, Key: base64.StdEncoding.EncodeToString(spki)}
	if !holdsFor(s, testNode) || holdsFor(s, "another node") {
		t.Error("holdsFor")
	}
}
