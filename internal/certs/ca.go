// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

// The box's own certificate authority (AP ServerTrust v1.1, D2-D,
// D11-A, D17-A): its key derives from the box's key file (internal/store,
// DeriveCAKey) and is never written anywhere else. Its certificate,
// tls/ca.pem in the data directory, carries the limit of namelimit.go,
// server certificates for local names alone, and is written once: it is
// made again, with the same key, subject and key identifier, where the
// server certificate needs a name it may not sign or it nears its end, so
// that what was signed under it stays valid. Such a remake keeps what the
// certificate before permitted; "massimo tls ca -renew" alone narrows it.
// The app pins the key, not the certificate.

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// The CA certificate's file and life.
const (
	caCertFile = "ca.pem"
	// CAValidity is ten years. The certificate is made again where less
	// than a server certificate's life is left of it, so that no server
	// certificate outlives it.
	CAValidity = 3650 * 24 * time.Hour
)

// CAPath is the file of the box's CA certificate under the data
// directory.
func CAPath(dataDir string) string { return filepath.Join(dataDir, SelfSignedDir, caCertFile) }

// KeyFingerprint is the fingerprint of a public key in DER form
// (SubjectPublicKeyInfo): "SHA256:" and unpadded base64, the form
// internal/store's Fingerprint gives.
func KeyFingerprint(spki []byte) string {
	sum := sha256.Sum256(spki)
	return "SHA256:" + base64.RawStdEncoding.EncodeToString(sum[:])
}

// ReadCA reads the box's CA certificate from the data directory.
func ReadCA(dataDir string) (*x509.Certificate, error) {
	p := CAPath(dataDir)
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, fmt.Errorf("tls: %w", err)
	}
	blk, _ := pem.Decode(b)
	if blk == nil || blk.Type != "CERTIFICATE" {
		return nil, fmt.Errorf("tls: %s: not a PEM certificate", p)
	}
	c, err := x509.ParseCertificate(blk.Bytes)
	if err != nil {
		return nil, fmt.Errorf("tls: %s: %w", p, err)
	}
	return c, nil
}

// caSubject names the CA after its key, so that two boxes' certificates
// are told apart in a browser's list and a certificate made again keeps
// the name.
func caSubject(key *ecdsa.PublicKey) (pkix.Name, error) {
	spki, err := x509.MarshalPKIXPublicKey(key)
	if err != nil {
		return pkix.Name{}, fmt.Errorf("tls: the CA key: %w", err)
	}
	sum := sha256.Sum256(spki)
	return pkix.Name{CommonName: "Massimo box CA " + hex.EncodeToString(sum[:4])}, nil
}

// subjectKeyID is the CA's subject key identifier, the first 160 bits of
// the SHA-256 of its public key (RFC 7093), set here so that every Go
// version makes a CA certificate again with the same one.
func subjectKeyID(key *ecdsa.PublicKey) ([]byte, error) {
	point, err := key.Bytes()
	if err != nil {
		return nil, fmt.Errorf("tls: the CA key: %w", err)
	}
	sum := sha256.Sum256(point)
	return sum[:20], nil
}

// newSerial is a random serial number.
func newSerial() (*big.Int, error) {
	return rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
}

// makeCA makes a CA certificate of key with the name limit: no path
// beyond itself, its key for signing certificates.
func makeCA(key *ecdsa.PrivateKey, limit NameLimit, now time.Time) ([]byte, error) {
	subject, err := caSubject(&key.PublicKey)
	if err != nil {
		return nil, err
	}
	ski, err := subjectKeyID(&key.PublicKey)
	if err != nil {
		return nil, err
	}
	serial, err := newSerial()
	if err != nil {
		return nil, err
	}
	notBefore := now.Add(-time.Hour)
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               subject,
		SubjectKeyId:          ski,
		NotBefore:             notBefore,
		NotAfter:              notBefore.Add(CAValidity),
		KeyUsage:              x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            0,
		MaxPathLenZero:        true,
	}
	limit.write(tmpl)
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return nil, fmt.Errorf("tls: the CA certificate: %w", err)
	}
	return der, nil
}

// boxCA is what a CA certificate is made for.
type boxCA struct {
	dataDir string
	key     *ecdsa.PrivateKey
	// short is the box's short name now; local are the names of
	// MASSIMO_LOCAL_NAMES, tlsNames those of MASSIMO_TLS_NAMES where they
	// are the box's (off, self-signed).
	short           string
	local, tlsNames []string
	// supplied is the public certificate, nil where there is none; what it
	// covers is not the box's to certify.
	supplied Supplied
	// files says that the public certificate is the admin's files.
	files bool
	// warn takes the warning of a public name the CA newly may sign; nil
	// logs it.
	warn func(string)
}

// ours reports whether c is a CA certificate of this key, as makeCA
// makes one.
func (a boxCA) ours(c *x509.Certificate) bool {
	pub, ok := c.PublicKey.(*ecdsa.PublicKey)
	if !ok || !pub.Equal(&a.key.PublicKey) {
		return false
	}
	subject, err := caSubject(&a.key.PublicKey)
	return err == nil && c.IsCA && c.MaxPathLen == 0 && c.MaxPathLenZero && c.Subject.CommonName == subject.CommonName &&
		c.CheckSignatureFrom(c) == nil
}

// added are the names of the settings that the box's certificate is to
// list: all but those the public certificate covers.
func (a boxCA) added() []string {
	return Uncovered(a.supplied, slices.Concat(a.local, a.tlsNames))
}

// ensure returns the box's CA certificate, made where it is missing, of
// another key or near its end, or where it may not sign a name the
// server certificate needs. It is never narrowed here: one of this box's
// CA made again keeps what it permitted, and keeps the short name,
// whatever the host name is now: a new short name enters through
// MASSIMO_LOCAL_NAMES alone, since the host name may be the network's to
// set, and a CA certificate made again for it would have every browser
// that installed the old one refuse the next server certificate.
func (a boxCA) ensure(log *slog.Logger, now time.Time) (*x509.Certificate, error) {
	old, err := ReadCA(a.dataDir)
	reason := ""
	short, keep := a.short, NameLimit{}
	switch {
	case errors.Is(err, fs.ErrNotExist):
		reason = "no CA certificate yet"
	case err != nil:
		reason = err.Error()
	case !a.ours(old):
		reason = "not a certificate of the CA of this box's key file"
	default:
		short, keep = shortOf(old), LimitOf(old)
		ski, err := subjectKeyID(&a.key.PublicKey)
		if err != nil {
			return nil, err
		}
		switch {
		case now.Add(SelfSignedValidity).After(old.NotAfter):
			reason = "expires " + old.NotAfter.Format("2006-01-02")
		case !closed(old), !bytes.Equal(old.SubjectKeyId, ski),
			old.PermittedDNSDomainsCritical != limitCritical, len(old.ExcludedIPRanges) > 0:
			reason = "not of the form this version writes"
		}
	}
	// The union, not the settings' limit alone, is what would be written:
	// a public suffix left out of it for a name below must not count as
	// lacking.
	limit := LocalLimit(short, a.added()).union(keep)
	if reason == "" {
		if keep.covers(limit) {
			return old, nil
		}
		reason = "the names it may sign changed"
	}
	return a.write(old, limit, reason, log, now)
}

// renew makes the CA certificate again from the current settings alone,
// so that what no setting asks for any more goes out of it. It keeps the
// short name, as ensure does, since the host name may be the network's to
// set. had says that there was one of this CA
// before, which devices may have installed.
func (a boxCA) renew(log *slog.Logger, now time.Time) (c *x509.Certificate, had bool, err error) {
	old, err := ReadCA(a.dataDir)
	had = err == nil && a.ours(old)
	short := a.short
	if had {
		short = shortOf(old)
	}
	c, err = a.write(old, LocalLimit(short, a.added()), "made again on request", log, now)
	return c, had, err
}

// write makes a CA certificate with limit in the place of old, nil where
// there was none that reads, and warns of the public names it newly
// permits.
func (a boxCA) write(old *x509.Certificate, limit NameLimit, reason string, log *slog.Logger, now time.Time) (*x509.Certificate, error) {
	der, err := makeCA(a.key, limit, now)
	if err != nil {
		return nil, err
	}
	c, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, fmt.Errorf("tls: the CA certificate: %w", err)
	}
	p := CAPath(a.dataDir)
	if err := mkdirData(filepath.Dir(p)); err != nil {
		return nil, err
	}
	if err := writeAtomic(p, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})); err != nil {
		return nil, fmt.Errorf("tls: %w", err)
	}
	dns, ips := limit.Strings()
	log.Info("tls: the box's CA certificate made", "reason", reason, "cert", p, "names", dns, "not_below", limit.Excluded, "addresses", ips,
		"expires", c.NotAfter, "fingerprint", Fingerprint(der), "key", KeyFingerprint(c.RawSubjectPublicKeyInfo))
	a.warnPublic(old, limit, log)
	return c, nil
}

// The warnings of a public name in what the box's CA may sign, by the
// setting that named it.
// With certificate files, Let's Encrypt would take their place, so the
// advice names both.
const (
	publicLocalName      = "%s is a public name: get it a Let's Encrypt certificate (MASSIMO_TLS=acme, the name in MASSIMO_TLS_NAMES), then remove it from MASSIMO_LOCAL_NAMES."
	publicLocalNameFiles = "%s is a public name: get it a certificate of a public CA, in your certificate files or with MASSIMO_TLS=acme, then remove it from MASSIMO_LOCAL_NAMES."
	publicTLSName        = "%s is a public name: get it a Let's Encrypt certificate (MASSIMO_TLS=acme)."
)

// warnPublic warns of each public name of the settings that limit permits
// and old, the CA certificate before, did not: once, since the next
// certificate is compared with this one. A name the public certificate is
// for is none to warn of.
func (a boxCA) warnPublic(old *x509.Certificate, limit NameLimit, log *slog.Logger) {
	var before NameLimit
	if old != nil {
		before = LimitOf(old)
	}
	var said []string
	localAdvice := publicLocalName
	if a.files {
		localAdvice = publicLocalNameFiles
	}
	for _, s := range []struct {
		names  []string
		advice string
	}{{a.local, localAdvice}, {a.tlsNames, publicTLSName}} {
		for _, name := range s.names {
			n, ok := dnsName(name)
			if !ok || slices.Contains(said, n) || !publicName(n) || before.Allows(n) || !limit.Allows(n) ||
				a.supplied != nil && a.supplied.Has(n) {
				continue
			}
			said = append(said, n)
			if msg := fmt.Sprintf(s.advice, n); a.warn != nil {
				a.warn(msg)
			} else {
				log.Warn("tls: "+msg, "name", n)
			}
		}
	}
}

// logBeyond logs what the CA certificate c may still sign that no setting
// names: a name or an address taken out of the settings stays in it.
func (a boxCA) logBeyond(c *x509.Certificate, log *slog.Logger) {
	// The short name is the certificate's, which stays through -renew.
	dns, ips := LimitOf(c).beyond(LocalLimit(shortOf(c), slices.Concat(a.local, a.tlsNames)))
	if len(dns)+len(ips) > 0 {
		log.Info("tls: the box's CA may still sign what no setting names; to narrow it: massimo tls ca -renew", "names", dns, "addresses", ips)
	}
}

// notTaken logs what the limit of the CA certificate c leaves out of the
// box's short name and the admin's names.
func (a boxCA) notTaken(c *x509.Certificate, log *slog.Logger) {
	short := shortOf(c)
	if short == "" {
		short = a.short
	}
	l := LocalLimit(short, a.added())
	if len(l.Refused) > 0 {
		log.Warn("tls: refused, a wildcard of a public suffix would permit names anyone can register", "names", l.Refused)
	}
	if len(l.Left) > 0 {
		log.Warn("tls: a public suffix is left out of what the box's CA may sign, since a name below it is permitted", "names", l.Left)
	}
}
