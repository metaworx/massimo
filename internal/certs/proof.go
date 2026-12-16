// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

// The signed answer (AP ServerTrust v1.1, "The signed answer", D36-B;
// docs/api-v1.md, "The signed answer"): at an address whose certificate
// the box's CA did not sign, a public or a proxied one, an app asks the
// server to sign what it can vouch for. A key of the answer's own signs,
// made in memory at each start, and the answer carries its certificate,
// which the CA signed: it names nothing of the box, so that a stranger who
// asks reads none of the box's names or addresses, and ProofCommonName
// marks it, so that no server certificate's signature passes for it.
// Neither the CA key nor a server certificate's key signs an answer. Which
// text is signed, and for whom, is the server's to say (internal/server,
// proof.go). The answer also carries the CA's public key, by which an app
// that has nothing pinned of the server learns it at an address the
// system's authorities vouch for (D37-A); never the CA certificate, whose
// name limit names the box's hosts.

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

// proofLabel is the first line of a signed answer's text.
const proofLabel = "massimo server proof v1"

// ProofCommonName is the subject common name of the signing certificate,
// its mark as signing-only, which the app requires. Its spaces are in no
// DNS name (dnsName), so the box's CA signs no server certificate of this
// name, and the self-signed pair does not take it either (generatePair).
const ProofCommonName = "massimo server proof"

// oidDocumentSigning is the one extended key usage of the signing
// certificate (id-kp-documentSigning, RFC 9336): without any, a
// certificate is good for every purpose, a server's among them.
var oidDocumentSigning = asn1.ObjectIdentifier{1, 3, 6, 1, 5, 5, 7, 3, 36}

// The kinds of what an answer's value names.
const (
	// ProofCert is the SHA-256 of a certificate, or of several, joined by
	// commas (Fingerprint).
	ProofCert = "cert"
	// ProofOrigin is an origin of the server's own.
	ProofOrigin = "origin"
)

// Proof is a signed answer.
type Proof struct {
	// Text is what is signed: the label, the purpose, the asker's random
	// number, the node id, the kind and the value, each a line, the last
	// without a newline.
	Text string `json:"text"`
	// Signature is the ECDSA signature of Text's SHA-256, ASN.1 DER, in
	// base64.
	Signature string `json:"signature"`
	// Certificate is the signing certificate, whose key signed, DER in
	// base64.
	Certificate string `json:"certificate"`
	// CAKey is the public key of the CA that signed Certificate,
	// SubjectPublicKeyInfo DER in base64 (Box.Prove). It is not signed:
	// an app pins it only as far as it trusts the address that sent it.
	CAKey string `json:"ca_key"`
}

// ProofText is the text a signed answer signs. No part may hold a newline,
// which the caller sees to.
func ProofText(purpose, nonce, nodeID, kind, value string) string {
	return strings.Join([]string{proofLabel, purpose, nonce, nodeID, kind, value}, "\n")
}

// SignProof signs text with the key of cert and gives the answer with
// that certificate, so that signature and certificate are of one issue.
func SignProof(cert *tls.Certificate, text string) (Proof, error) {
	if cert == nil || len(cert.Certificate) == 0 {
		return Proof{}, errors.New("tls: no certificate to sign with")
	}
	key, ok := cert.PrivateKey.(*ecdsa.PrivateKey)
	if !ok {
		return Proof{}, errors.New("tls: the signing certificate's key is not ECDSA")
	}
	sum := sha256.Sum256([]byte(text))
	sig, err := ecdsa.SignASN1(rand.Reader, key, sum[:])
	if err != nil {
		return Proof{}, fmt.Errorf("tls: the signed answer: %w", err)
	}
	return Proof{Text: text, Signature: base64.StdEncoding.EncodeToString(sig),
		Certificate: base64.StdEncoding.EncodeToString(cert.Certificate[0])}, nil
}

// newProofSigner makes the signing key and its certificate under the CA
// certificate ca with the CA's key caKey: ProofCommonName and no other
// name of any kind, for signing data alone. It is valid for
// SelfSignedValidity, never past the CA certificate, from a midnight UTC
// one to two days before now: a start to the second would tell whoever
// asks when the box started. The key is in the returned value alone.
func newProofSigner(ca *x509.Certificate, caKey *ecdsa.PrivateKey, now time.Time) (*tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	serial, err := newSerial()
	if err != nil {
		return nil, err
	}
	notBefore := now.Add(-24 * time.Hour).Truncate(24 * time.Hour)
	notAfter := notBefore.Add(SelfSignedValidity)
	if ca.NotAfter.Before(notAfter) {
		notAfter = ca.NotAfter
	}
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: ProofCommonName},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		UnknownExtKeyUsage:    []asn1.ObjectIdentifier{oidDocumentSigning},
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca, &key.PublicKey, caKey)
	if err != nil {
		return nil, fmt.Errorf("tls: the signing certificate: %w", err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, fmt.Errorf("tls: the signing certificate: %w", err)
	}
	return &tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}, nil
}

// renewSigner makes the signing key and certificate where there is none
// yet, where fewer than RenewBefore remain of it, and where now is before
// its start: an app refuses a certificate that is not valid yet, as one is
// that was made while the box's clock ran ahead. The CA certificate that
// signs it is the one held in memory, so that it reads no file and waits
// for no lock of the files.
func (b *Box) renewSigner(now time.Time) error {
	b.signerMu.Lock()
	defer b.signerMu.Unlock()
	old := b.signer.Load()
	reason := ""
	switch {
	case old == nil:
	case now.Add(RenewBefore).After(old.Leaf.NotAfter):
		reason = "expires " + old.Leaf.NotAfter.Format("2006-01-02")
	case now.Before(old.Leaf.NotBefore):
		reason = "not valid before " + old.Leaf.NotBefore.Format(time.RFC3339) + ", the clock was set back"
	default:
		return nil
	}
	made, err := newProofSigner(b.ca.Load(), b.o.Key, now)
	if err != nil {
		return err
	}
	b.signer.Store(made)
	if old != nil {
		b.o.Log.Info("tls: signing certificate of the signed answer made", "reason", reason, "expires", made.Leaf.NotAfter)
	}
	return nil
}

// Prove signs text with the signing key and gives the answer with its
// certificate and the CA's public key: the pair is taken once, so that a check that makes another
// one meanwhile changes neither half of the answer. A certificate outside
// its dates, which an app refuses, is made again first, without waiting
// for the hourly check: a box without a clock of its own starts in the
// past and learns the time later.
func (b *Box) Prove(text string) (Proof, error) {
	cert := b.signer.Load()
	if now := b.o.Now(); now.Before(cert.Leaf.NotBefore) || now.After(cert.Leaf.NotAfter) {
		if err := b.renewSigner(now); err != nil {
			return Proof{}, err
		}
		cert = b.signer.Load()
	}
	p, err := SignProof(cert, text)
	if err != nil {
		return Proof{}, err
	}
	p.CAKey = b.caKey
	return p, nil
}

// ErrNoProofKey is a server that has no CA of its own (serve -addr
// without a key file), which signs no answer.
var ErrNoProofKey = errors.New("tls: the server has no certificate of a CA of its own to sign with")

// Prove signs text with the box's signing key (Box.Prove), never with the
// key of a certificate that is served.
func (b *ByName) Prove(text string) (Proof, error) {
	box, ok := b.box.(interface{ Prove(string) (Proof, error) })
	if !ok {
		return Proof{}, ErrNoProofKey
	}
	return box.Prove(text)
}

// PublicHosts are the host names of the public certificate, in lower
// case, none where there is no public certificate. A wildcard names no
// host, and an address by number is not a name.
func (b *ByName) PublicHosts() []string {
	if b.public == nil {
		return nil
	}
	return HostNames(b.public.Status().Names)
}

// HostNames are the host names among a certificate's names: no address,
// and no wildcard.
func HostNames(names []string) []string {
	var out []string
	for _, n := range names {
		if net.ParseIP(n) != nil {
			continue
		}
		if d, ok := dnsName(n); ok && !strings.HasPrefix(d, "*.") {
			out = append(out, d)
		}
	}
	return out
}
