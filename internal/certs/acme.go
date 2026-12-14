// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/acme"
	"golang.org/x/crypto/acme/autocert"
)

// A Let's Encrypt certificate through autocert: the order is validated
// by TLS-ALPN-01 on the TLS listener itself, so the public port must be
// 443 (the router may forward it to any port of the box), or by HTTP-01
// on a plain helper listener once HTTPHandler is served on port 80. The
// account key and the certificates live in <data>/tls/acme/ and survive
// updates and installs; autocert renews 30 days before the end on its
// own, and the hourly watch (Check) gets the certificate of every name
// at the start, so the log says at once whether the order worked, and
// warns under ACMEWarnBefore. autocert logs nothing itself: its errors
// reach only GetCertificate, which logs each name's once in a while, and
// the cache logs each certificate autocert stores (logCache).
const (
	// ACMEDir is the cache directory under the data directory.
	ACMEDir = "tls/acme"
	// WarnBefore is how long before the end a certificate the server
	// does not renew itself (files, ACME) is warned about.
	WarnBefore = 14 * 24 * time.Hour
	// acmeErrorEvery is how often one name's failing order is logged.
	acmeErrorEvery = 10 * time.Minute
)

// ACMEPaths are the cache directory of the account and the certificates
// under the data directory, and the cached certificate of a name.
func ACMEPaths(dataDir, name string) (dir, certPath string) {
	dir = filepath.Join(dataDir, filepath.FromSlash(ACMEDir))
	return dir, filepath.Join(dir, name)
}

// ACME serves certificates from Let's Encrypt, or another ACME directory,
// for a fixed list of DNS names.
type ACME struct {
	m     *autocert.Manager
	names []string
	log   *slog.Logger

	mu     sync.Mutex
	status Status
	errAt  map[string]time.Time // when each name's failure was last logged
	// loaded is the certificate there is of each name, ordering the names
	// an Order is under way for, changed what OnChange set, now the clock
	// (time.Now; a test's).
	loaded   map[string]loadedCert
	ordering map[string]bool
	changed  func()
	now      func() time.Time
}

// loadedCert is what ACME keeps of a certificate it has of a name.
type loadedCert struct {
	fingerprint string
	notAfter    time.Time
}

// OpenACME prepares the manager for the names (DNS names, no address
// and no wildcard: those need DNS-01), with the account's contact
// address and the directory URL ("" is Let's Encrypt's), the cache in
// dataDir's tls/acme/. Nothing is ordered here: the first connection, or
// Check, does that. A certificate cached by an earlier run is taken as
// loaded at once (Covers).
func OpenACME(dataDir string, names []string, email, directory string, log *slog.Logger) (*ACME, error) {
	if log == nil {
		log = slog.Default()
	}
	if err := CheckACMENames(names); err != nil {
		return nil, err
	}
	dir, _ := ACMEPaths(dataDir, "")
	a := &ACME{names: names, log: log, errAt: map[string]time.Time{}, loaded: map[string]loadedCert{}, ordering: map[string]bool{}, now: time.Now,
		status: Status{Source: "acme", Names: names, Warning: "no certificate yet: ordered at the start and at the first connection to " + names[0]}}
	m := &autocert.Manager{
		Prompt:     autocert.AcceptTOS,
		Cache:      logCache{Cache: autocert.DirCache(dir), log: log, stored: a.has},
		HostPolicy: autocert.HostWhitelist(names...),
		Email:      email,
		Client:     &acme.Client{DirectoryURL: directory, HTTPClient: &http.Client{Timeout: 30 * time.Second}},
	}
	if directory == "" {
		m.Client.DirectoryURL = acme.LetsEncryptURL
	}
	a.m = m
	for _, n := range names {
		if st, err := LoadACMECache(dataDir, hostName(n)); err == nil && coversName(st.Names, n) {
			a.loaded[hostName(n)] = loadedCert{st.Fingerprint, st.NotAfter}
		}
	}
	return a, nil
}

// hostName is a server name as the maps of ACME keep it.
func hostName(name string) string { return strings.TrimSuffix(strings.ToLower(name), ".") }

// CheckACMENames is what OpenACME refuses of its names: none, an
// address, a wildcard, which needs the DNS-01 challenge, and a name
// without a dot. It reads and writes nothing, so that serve can ask at a
// reload what its next start would refuse.
func CheckACMENames(names []string) error {
	if len(names) == 0 {
		return ErrNoNames
	}
	for _, n := range names {
		switch {
		case net.ParseIP(n) != nil:
			return nameError(n, ErrNameAddress, "tls: Let's Encrypt issues no certificate for an address (%s); use a DNS name")
		case strings.Contains(n, "*"):
			return nameError(n, ErrNameWildcard, "tls: a wildcard (%s) needs the DNS-01 challenge (-acme-dns-hook)")
		case !strings.Contains(n, "."):
			return nameError(n, ErrNameNotPublic, "tls: %q is not a public DNS name")
		}
	}
	return nil
}

// Has reports whether name is one of the names the certificates are
// ordered for.
func (a *ACME) Has(name string) bool { return coversName(a.names, name) }

// Covers reports whether name is one of those names and there is a
// certificate of it that is not past its end.
func (a *ACME) Covers(name string) bool {
	if !a.Has(name) {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	c, ok := a.loaded[hostName(name)]
	return ok && a.now().Before(c.notAfter)
}

// OnChange has fn called after the certificate of a name is loaded or
// changed; fn must neither block nor call a.
func (a *ACME) OnChange(fn func()) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.changed = fn
}

// has records that there is a certificate of name, the one with the
// fingerprint, which ends at notAfter, and calls what OnChange set where it
// is a new one. It is told of ECDSA certificates alone: an RSA one beside
// it, for a client that takes no other, is no change of the name's.
func (a *ACME) has(name, fingerprint string, notAfter time.Time) {
	if !a.Has(name) {
		return
	}
	a.mu.Lock()
	n := hostName(name)
	old := a.loaded[n]
	a.loaded[n] = loadedCert{fingerprint, notAfter}
	changed := a.changed
	a.mu.Unlock()
	if old.fingerprint != fingerprint && changed != nil {
		changed()
	}
}

// Order gets the certificate of name beside the caller, as a browser's
// handshake would, one order at a time for a name. autocert itself holds
// a failed order back for a minute.
func (a *ACME) Order(name string) {
	n := hostName(name)
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.ordering[n] {
		return
	}
	a.ordering[n] = true
	go func() {
		a.get(browserHello(n), time.Now())
		a.mu.Lock()
		defer a.mu.Unlock()
		delete(a.ordering, n)
	}()
}

// get asks autocert for the certificate of the hello's name, ordering or
// renewing it where it is due, and keeps what came of it.
func (a *ACME) get(hello *tls.ClientHelloInfo, now time.Time) (*tls.Certificate, error) {
	cert, err := a.m.GetCertificate(hello)
	if err != nil {
		a.logError(hello.ServerName, err)
		return nil, err
	}
	// A challenge's certificate is none of the server's.
	if len(hello.SupportedProtos) != 1 || hello.SupportedProtos[0] != acme.ALPNProto {
		a.remember(cert, now)
		if leaf := ecdsaLeaf(cert); leaf != nil {
			a.has(hello.ServerName, Fingerprint(leaf.Raw), leaf.NotAfter)
		}
	}
	return cert, nil
}

// NextProtos is the ALPN protocol of the TLS-ALPN-01 challenge, which
// Config adds to the listener's.
func (a *ACME) NextProtos() []string { return []string{acme.ALPNProto} }

// GetCertificate serves the name's certificate, ordering or renewing it
// when needed, and answers the TLS-ALPN-01 challenge. A handshake
// without a server name gets the first name's: a copy of the hello names
// it, since autocert refuses a hello without one. Behind ByName, as the
// server's port has it, such a hello gets the box's certificate and does
// not come here.
func (a *ACME) GetCertificate(hello *tls.ClientHelloInfo) (*tls.Certificate, error) {
	if hello.ServerName == "" {
		named := *hello
		named.ServerName = a.names[0]
		hello = &named
	}
	return a.get(hello, time.Now())
}

// Status describes the certificate last served, or why there is none.
func (a *ACME) Status() Status {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.status
}

// HTTPHandler answers the HTTP-01 challenge and redirects everything
// else to https://, for the plain helper listener on port 80; serving it
// is what makes the manager use HTTP-01 beside TLS-ALPN-01.
func (a *ACME) HTTPHandler() http.Handler { return a.m.HTTPHandler(nil) }

// browserHello is the hello Check asks autocert with: what a modern
// browser sends, so that the certificate ordered and renewed is the
// ECDSA one browsers get, and not a second, RSA one for a hello that
// names nothing else.
func browserHello(name string) *tls.ClientHelloInfo {
	return &tls.ClientHelloInfo{
		ServerName:        name,
		CipherSuites:      []uint16{tls.TLS_AES_128_GCM_SHA256, tls.TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256, tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256},
		SignatureSchemes:  []tls.SignatureScheme{tls.ECDSAWithP256AndSHA256, tls.PSSWithSHA256, tls.PKCS1WithSHA256},
		SupportedCurves:   []tls.CurveID{tls.X25519, tls.CurveP256},
		SupportedVersions: []uint16{tls.VersionTLS13, tls.VersionTLS12},
	}
}

// Check gets the certificate of every name, as a browser does (which
// orders or renews it when due), and warns under WarnBefore.
func (a *ACME) Check(now time.Time) {
	for _, n := range a.names {
		a.get(browserHello(n), now)
	}
	if st := a.Status(); st.Warning != "" && !st.NotAfter.IsZero() {
		a.log.Warn("tls: "+st.Warning, "names", st.Names, "expires", st.NotAfter)
	}
}

// logCache is autocert's cache with a line in the log for every
// certificate autocert stores, which is a new one: the first order's or
// a renewal's. A certificate an earlier run left in the cache is only
// read (Get), so the line never repeats an old one.
type logCache struct {
	autocert.Cache
	log *slog.Logger
	// stored is told the name and the fingerprint of each certificate
	// stored; nil for none.
	stored func(name, fingerprint string, notAfter time.Time)
}

// Put stores the data and, for a certificate, logs it as the DNS-01
// source logs its own: the key is the name ("<name>+rsa" for an RSA
// one); the account key (acme_account+key), an HTTP-01 token
// (<token>+http-01) and a TLS-ALPN-01 challenge's certificate
// (<name>+token) are no certificate of the server's. The data is the
// key's PEM followed by the chain's, the leaf first.
func (c logCache) Put(ctx context.Context, key string, data []byte) error {
	if err := c.Cache.Put(ctx, key, data); err != nil {
		return err
	}
	name := strings.TrimSuffix(key, "+rsa")
	if strings.Contains(name, "+") {
		return nil
	}
	for rest := data; ; {
		var b *pem.Block
		if b, rest = pem.Decode(rest); b == nil {
			break
		}
		if b.Type != "CERTIFICATE" {
			continue
		}
		if leaf, err := x509.ParseCertificate(b.Bytes); err == nil {
			c.log.Info("tls: certificate issued by the ACME directory", "name", name, "expires", leaf.NotAfter, "fingerprint", Fingerprint(b.Bytes))
			// The RSA one of a name beside the ECDSA one is not what is
			// asked for first, so it changes nothing.
			if c.stored != nil && name == key {
				c.stored(name, Fingerprint(b.Bytes), leaf.NotAfter)
			}
			return nil
		}
		break
	}
	c.log.Info("tls: certificate issued by the ACME directory", "name", name)
	return nil
}

// ecdsaLeaf is the leaf of cert where its key is an ECDSA one, else nil.
func ecdsaLeaf(cert *tls.Certificate) *x509.Certificate {
	if len(cert.Certificate) == 0 {
		return nil
	}
	leaf, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil || leaf.PublicKeyAlgorithm != x509.ECDSA {
		return nil
	}
	return leaf
}

// remember keeps the certificate served as the status.
func (a *ACME) remember(cert *tls.Certificate, now time.Time) {
	st, err := Describe("acme", cert)
	if err != nil {
		return
	}
	st.Names = a.names
	st.Warning = expiryWarning(st.NotAfter, now)
	a.mu.Lock()
	a.status = st
	a.mu.Unlock()
}

// logError logs a name's failing order, once per acmeErrorEvery; the
// names it is not for share one turn, so that a caller's names are not
// kept.
func (a *ACME) logError(name string, err error) {
	key := ""
	if a.Has(name) {
		key = hostName(name)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if last, ok := a.errAt[key]; ok && time.Since(last) < acmeErrorEvery {
		return
	}
	a.errAt[key] = time.Now()
	a.log.Error("tls: no certificate from the ACME directory", "name", name, "error", err)
}

// expiryWarning is the warning for a certificate that ends within
// WarnBefore of now, "" otherwise.
func expiryWarning(notAfter, now time.Time) string {
	if notAfter.IsZero() {
		return ""
	}
	left := notAfter.Sub(now)
	switch {
	case left <= 0:
		return "the certificate has expired"
	case left < WarnBefore:
		return fmt.Sprintf("the certificate expires in %d days", int(left.Hours()/24))
	}
	return ""
}

// LoadACMECache reads the certificate autocert cached for a name under
// the data directory, for massimo tls show and config.
func LoadACMECache(dataDir, name string) (Status, error) {
	_, path := ACMEPaths(dataDir, name)
	b, err := os.ReadFile(path)
	if err != nil {
		return Status{}, err
	}
	var keyPEM, certPEM []byte
	for {
		var block *pem.Block
		if block, b = pem.Decode(b); block == nil {
			break
		}
		if strings.HasSuffix(block.Type, "PRIVATE KEY") {
			keyPEM = append(keyPEM, pem.EncodeToMemory(block)...)
		} else {
			certPEM = append(certPEM, pem.EncodeToMemory(block)...)
		}
	}
	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return Status{}, fmt.Errorf("tls: %s: %w", path, err)
	}
	return Describe("acme", &cert)
}
