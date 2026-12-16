// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The box's CA for browsers (AP ServerTrust, Block 9): GET /ca.crt gives
// its certificate without a sign-in, to install it, and GET
// /api/v1/system says what it is (caView), which System info shows. Where
// the installation is offered is the page's to say (D34-C).

import (
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"time"

	"go.metaworx.ch/massimo/internal/certs"
)

// caView is the box's CA as GET /api/v1/system gives it.
type caView struct {
	// Fingerprint is the SHA-256 of the CA certificate as browsers show it
	// (certs.Fingerprint), which is compared at an installation.
	Fingerprint string `json:"fingerprint"`
	// KeyFingerprint is that of the CA's public key (certs.KeyFingerprint),
	// which the app pins and which stays when the certificate is made again.
	KeyFingerprint string    `json:"key_fingerprint"`
	NotAfter       time.Time `json:"not_after"`
	// Names, NotBelow and Addresses are the certificate's name limit: the
	// DNS names it may sign for, those below which it may not, and the
	// address ranges.
	Names     []string `json:"names"`
	NotBelow  []string `json:"not_below,omitempty"`
	Addresses []string `json:"addresses"`
	// Download says whether GET /ca.crt answers this caller: not one behind
	// a reverse proxy (behindProxy).
	Download bool `json:"download"`
}

// boxCA is the box's CA certificate, false on a server whose certificates
// no CA of the box signs: without TLS, or without a key file.
func (s *Server) boxCA() (*x509.Certificate, bool) {
	src := s.opts.TLS
	if b, ok := src.(interface{ Box() certs.Source }); ok {
		src = b.Box() // beside a public certificate
	}
	b, ok := src.(interface{ CACertificate() *x509.Certificate })
	if !ok {
		return nil, false
	}
	c := b.CACertificate()
	return c, c != nil
}

// behindProxy reports whether r came through a reverse proxy: from a
// trusted one's address, or with what a proxy adds (proxied).
func (s *Server) behindProxy(r *http.Request) bool {
	return proxied(r) || s.trustedProxy(peerIP(r.RemoteAddr))
}

// caOf is the box's CA as System info shows it to r's caller, nil where
// there is none.
func (s *Server) caOf(r *http.Request) *caView {
	c, ok := s.boxCA()
	if !ok {
		return nil
	}
	limit := certs.LimitOf(c)
	names, addresses := limit.Strings()
	return &caView{Fingerprint: certs.Fingerprint(c.Raw), KeyFingerprint: certs.KeyFingerprint(c.RawSubjectPublicKeyInfo),
		NotAfter: c.NotAfter, Names: names, NotBelow: limit.Excluded, Addresses: addresses, Download: !s.behindProxy(r)}
}

// getCACertificate handles GET /ca.crt, without a sign-in: the CA
// certificate in PEM, as "massimo tls ca" writes it, under the type a
// browser takes for one to install, and without Content-Disposition,
// with which iOS did not install it. A request through a reverse proxy
// gets none: its browser sees the proxy's certificate and has no use for
// the box's CA, and the CA certificate names the box, which the box tells
// no stranger behind a public proxy (D36-B).
func (s *Server) getCACertificate(w http.ResponseWriter, r *http.Request) {
	securityHeaders(w)
	w.Header().Set("Cache-Control", "no-store")
	c, ok := s.boxCA()
	if !ok || s.behindProxy(r) {
		http.Error(w, "no CA certificate here: open the server at its own address, or run massimo tls ca on it", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/x-x509-ca-cert")
	_, _ = w.Write(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c.Raw}))
}
