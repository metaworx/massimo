// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

// The signed answer (AP ServerTrust v1.1, "The signed answer";
// docs/api-v1.md, "The signed answer"): at an address whose certificate
// the box's CA did not sign, a public or a proxied one, an app asks the
// server to sign what it can vouch for. The key of the box's own server
// certificate signs, and the answer carries that certificate, which the
// CA signed: the CA key itself signs no answer. Which text is signed, and
// for whom, is the server's to say (internal/server, proof.go).

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"strings"
)

// proofLabel is the first line of a signed answer's text. The same key
// signs TLS handshakes: TLS 1.3 signs 64 spaces and a label of its own,
// and TLS 1.2 starts with the client's random number, so a handshake's
// signature reads as this text only where the two random numbers do.
const proofLabel = "massimo server proof v1"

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
	// Certificate is the server certificate whose key signed, DER in
	// base64.
	Certificate string `json:"certificate"`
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
		return Proof{}, errors.New("tls: the server certificate's key is not ECDSA")
	}
	sum := sha256.Sum256([]byte(text))
	sig, err := ecdsa.SignASN1(rand.Reader, key, sum[:])
	if err != nil {
		return Proof{}, fmt.Errorf("tls: the signed answer: %w", err)
	}
	return Proof{Text: text, Signature: base64.StdEncoding.EncodeToString(sig),
		Certificate: base64.StdEncoding.EncodeToString(cert.Certificate[0])}, nil
}

// Prove signs text with the key of the box's server certificate as it is
// served now: the pair is taken once, so that a check that issues another
// one meanwhile changes neither half of the answer.
func (b *Box) Prove(text string) (Proof, error) {
	cert, err := b.GetCertificate(nil)
	if err != nil {
		return Proof{}, err
	}
	return SignProof(cert, text)
}

// ErrNoProofKey is a server whose own certificate no CA of its own
// signed (serve -addr without a key file), which signs no answer.
var ErrNoProofKey = errors.New("tls: the server has no certificate of a CA of its own to sign with")

// Prove signs text with the key of the box's own certificate (Box.Prove),
// never the public one's.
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
	var out []string
	for _, n := range b.public.Status().Names {
		if net.ParseIP(n) != nil {
			continue
		}
		if d, ok := dnsName(n); ok && !strings.HasPrefix(d, "*.") {
			out = append(out, d)
		}
	}
	return out
}
