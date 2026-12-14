// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

// The server certificate the box's CA signs (AP ServerTrust v1.1, D2-D):
// tls/box.pem, the certificate with the CA certificate after it, and
// tls/box.key in the data directory, a new key at each issue, renewed
// RenewBefore its end. It holds the box's names that the CA's name limit
// permits and no other. It takes the place of the self-signed pair
// (selfsigned.go), whose key signs the hand-over statement first
// (handover.go). A server without a key file (serve -addr on a data
// directory that has none) serves the self-signed pair as before.

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/safefile"
)

const (
	boxCertFile = "box.pem"
	boxKeyFile  = "box.key"
	// boxLockFile orders the writers of the CA and server certificate:
	// the server's start and checks and "massimo tls self-signed" beside
	// it. Without it a key and a certificate of two issues can meet.
	boxLockFile = ".box.lock"
	// boxLockWait is how long one waits for another's issue.
	boxLockWait = 30 * time.Second
)

// lockBox takes the lock of the certificate files of the data directory.
func lockBox(dataDir string) (func(), error) {
	dir := filepath.Join(dataDir, SelfSignedDir)
	if err := mkdirData(dir); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), boxLockWait)
	defer cancel()
	unlock, err := safefile.Lock(ctx, filepath.Join(dir, boxLockFile), 0o644)
	if err != nil {
		return nil, fmt.Errorf("tls: %w", err)
	}
	return unlock, nil
}

// BoxPaths are the files of the box certificate under the data
// directory.
func BoxPaths(dataDir string) (certPath, keyPath string) {
	dir := filepath.Join(dataDir, SelfSignedDir)
	return filepath.Join(dir, boxCertFile), filepath.Join(dir, boxKeyFile)
}

// BoxOptions say what the box certificate is made of.
type BoxOptions struct {
	// DataDir is the data directory, whose tls/ holds the files.
	DataDir string
	// Key is the CA's private key, derived from the box's key file.
	Key *ecdsa.PrivateKey
	// NodeID is the box's node id, which the hand-over statement names;
	// "" signs none (a server without a store).
	NodeID string
	// Names are the names and addresses of the box (Names), Added those
	// the admin added (MASSIMO_TLS_NAMES), which the name limit permits.
	Names, Added []string
	// NamesArePublic says that MASSIMO_TLS_NAMES names the public
	// certificate (acme), so that no name can be added to what the CA
	// signs, and the notices do not say to add one there.
	NamesArePublic bool
	// Hostname is the box's host name; "" takes os.Hostname.
	Hostname string
	// Log takes the notices; nil is slog.Default().
	Log *slog.Logger
	// Now is the clock; nil is time.Now. For tests.
	Now func() time.Time
}

func (o BoxOptions) withDefaults() BoxOptions {
	if o.Log == nil {
		o.Log = slog.Default()
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Hostname == "" {
		o.Hostname, _ = os.Hostname()
	}
	return o
}

func (o BoxOptions) ca() boxCA {
	return boxCA{dataDir: o.DataDir, key: o.Key, short: ShortName(o.Hostname), added: o.Added}
}

// addName is what to do about a name the CA may not sign.
func (o BoxOptions) addName(what string) string {
	if o.NamesArePublic {
		return "with acme MASSIMO_TLS_NAMES names the public certificate, so no name can be added to what the box's CA signs"
	}
	return "add " + what + " to MASSIMO_TLS_NAMES"
}

// Box serves the box certificate and renews it (Check).
type Box struct {
	*Files
	o          BoxOptions
	statements []Statement
	mu         sync.Mutex // one Check at a time
}

// OpenBox serves the box certificate of o.DataDir. It first signs the
// hand-over statement with the key of a self-signed pair that is still
// there, and deletes that key (HandOver); then it makes the CA
// certificate where needed, and the server certificate where it is
// missing, unreadable, near its end, not signed by this CA or lists a
// name the CA may not sign. A name of the box that an existing
// certificate lacks is logged, as with the self-signed pair.
func OpenBox(o BoxOptions) (*Box, error) {
	o = o.withDefaults()
	if o.Key == nil {
		return nil, errors.New("tls: no CA key")
	}
	spki, err := x509.MarshalPKIXPublicKey(&o.Key.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("tls: the CA key: %w", err)
	}
	unlock, err := lockBox(o.DataDir)
	if err != nil {
		return nil, err
	}
	defer unlock()
	if o.NodeID != "" {
		if err := HandOver(o.DataDir, o.NodeID, spki, o.Log, o.Now()); err != nil {
			return nil, err
		}
	}
	ca, err := o.ca().ensure(true, o.Log, o.Now())
	if err != nil {
		return nil, err
	}
	issued, err := ensureLeaf(o, ca)
	if err != nil {
		return nil, err
	}
	certPath, keyPath := BoxPaths(o.DataDir)
	f, err := openFiles("self-signed", certPath, keyPath, o.Log)
	if err != nil {
		return nil, err
	}
	b := &Box{Files: f, o: o}
	if b.statements, err = Statements(o.DataDir); err != nil {
		o.Log.Error("tls: the hand-over statements are not served", "error", err)
	}
	o.ca().notTaken(ca, o.Log)
	limit := LimitOf(ca)
	if left := outside(limit, o.Names); len(left) > 0 {
		o.Log.Warn("tls: left out of the certificate, outside the names the box's CA may sign; "+o.addName("them"), "names", left)
	}
	if !issued {
		if missing := Missing(f.Status().Names, inside(limit, o.Names)); len(missing) > 0 {
			o.Log.Warn("tls: not in the server certificate; a new one asks every browser again, or the box's new CA certificate where it may sign more, so make it yourself with: "+RegenerateCommand, "missing", missing)
		}
	}
	return b, nil
}

// Status describes the certificate served, with the fingerprint of the
// key of the CA that signed it.
func (b *Box) Status() Status {
	st := b.Files.Status()
	if spki, err := x509.MarshalPKIXPublicKey(&b.o.Key.PublicKey); err == nil {
		st.CAFingerprint = KeyFingerprint(spki)
	}
	return st
}

// Statements are the hand-over statements the server serves.
func (b *Box) Statements() []Statement { return slices.Clone(b.statements) }

// Check makes the CA certificate and the server certificate again where
// they need it, and serves them from the next handshake.
func (b *Box) Check(now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	o := b.o
	o.Now = func() time.Time { return now }
	unlock, err := lockBox(o.DataDir)
	if err != nil {
		o.Log.Error("tls: the server certificate not checked", "error", err)
		return
	}
	defer unlock()
	ca, err := o.ca().ensure(false, o.Log, now)
	if err != nil {
		o.Log.Error("tls: the box's CA certificate not renewed", "error", err)
		return
	}
	if _, err := ensureLeaf(o, ca); err != nil {
		o.Log.Error("tls: the server certificate not renewed", "error", err)
		return
	}
	b.Reload()
}

// IssueBox makes a new server certificate under the box's CA, as
// "massimo tls self-signed" does, the CA certificate first made where it
// is missing or lacks a name. required are names asked for by hand, each
// of which the CA must be able to sign; left are the box's names that
// stay out because it cannot.
func IssueBox(o BoxOptions, required []string) (st Status, left []string, err error) {
	o = o.withDefaults()
	if o.Key == nil {
		return Status{}, nil, errors.New("tls: no CA key")
	}
	unlock, err := lockBox(o.DataDir)
	if err != nil {
		return Status{}, nil, err
	}
	defer unlock()
	ca, err := o.ca().ensure(false, o.Log, o.Now())
	if err != nil {
		return Status{}, nil, err
	}
	limit := LimitOf(ca)
	if out := outside(limit, required); len(out) > 0 {
		return Status{}, nil, fmt.Errorf("tls: the box's CA may not sign %s; %s", strings.Join(out, ", "), o.addName("what it is to sign"))
	}
	st, err = issueLeaf(o, ca, o.Names)
	return st, outside(limit, o.Names), err
}

// inside are the names the limit permits, outside the others, each once
// and in their order.
func inside(l NameLimit, names []string) []string  { return sift(l, names, true) }
func outside(l NameLimit, names []string) []string { return sift(l, names, false) }

func sift(l NameLimit, names []string, want bool) []string {
	var out []string
	for _, n := range names {
		if l.Allows(n) == want && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// signedBy reports why c is not a server certificate the CA signed with
// every one of its names permitted, nil where it is. The dates are not
// part of it: the caller renews before the end, and a clock behind must
// not make the certificate anew.
func signedBy(c, ca *x509.Certificate) error {
	roots := x509.NewCertPool()
	roots.AddCert(ca)
	at := c.NotBefore
	if ca.NotBefore.After(at) {
		at = ca.NotBefore
	}
	_, err := c.Verify(x509.VerifyOptions{Roots: roots, CurrentTime: at, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}})
	return err
}

// ensureLeaf makes the server certificate where it is missing or needs
// it, and writes the current CA certificate behind one that stays. It
// reports whether it issued one.
func ensureLeaf(o BoxOptions, ca *x509.Certificate) (bool, error) {
	certPath, keyPath := BoxPaths(o.DataDir)
	cert, st, err := Load("self-signed", certPath, keyPath)
	var leaf *x509.Certificate
	if err == nil {
		leaf, err = x509.ParseCertificate(cert.Certificate[0])
	}
	reason := ""
	switch {
	case errors.Is(err, fs.ErrNotExist):
		reason = "no certificate yet"
	case err != nil:
		reason = err.Error()
	case o.Now().Add(RenewBefore).After(st.NotAfter):
		reason = "expires " + st.NotAfter.Format("2006-01-02")
	default:
		if verr := signedBy(leaf, ca); verr != nil {
			reason = verr.Error()
		}
	}
	if reason == "" {
		if len(cert.Certificate) == 2 && bytes.Equal(cert.Certificate[1], ca.Raw) {
			return false, nil
		}
		if err := writeAtomic(certPath, chainPEM(leaf.Raw, ca.Raw)); err != nil {
			return false, fmt.Errorf("tls: %w", err)
		}
		return false, nil
	}
	names := slices.Clone(o.Names)
	if st.Names != nil {
		// A name added by hand with "massimo tls self-signed -names" stays.
		names = append(names, Missing(o.Names, st.Names)...)
	}
	st, err = issueLeaf(o, ca, names)
	if err != nil {
		return false, err
	}
	o.Log.Info("tls: server certificate made", "reason", reason, "cert", certPath, "names", st.Names, "expires", st.NotAfter, "fingerprint", st.Fingerprint)
	return true, nil
}

// chainPEM is the certificates as PEM, the server's first.
func chainPEM(ders ...[]byte) []byte {
	var out []byte
	for _, der := range ders {
		out = append(out, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})...)
	}
	return out
}

// issueLeaf writes a new ECDSA P-256 server certificate and key, signed
// by the CA, for those of names it may sign, valid from an hour before
// now for SelfSignedValidity in all and never past the CA certificate.
func issueLeaf(o BoxOptions, ca *x509.Certificate, names []string) (Status, error) {
	limit := LimitOf(ca)
	now := o.Now()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return Status{}, err
	}
	serial, err := newSerial()
	if err != nil {
		return Status{}, err
	}
	notBefore := now.Add(-time.Hour)
	notAfter := notBefore.Add(SelfSignedValidity)
	if ca.NotAfter.Before(notAfter) {
		notAfter = ca.NotAfter
	}
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
	}
	for _, n := range inside(limit, names) {
		if ip := net.ParseIP(n); ip != nil {
			if !slices.ContainsFunc(tmpl.IPAddresses, ip.Equal) {
				tmpl.IPAddresses = append(tmpl.IPAddresses, ip)
			}
		} else if d, ok := dnsName(n); ok && !slices.Contains(tmpl.DNSNames, d) {
			tmpl.DNSNames = append(tmpl.DNSNames, d)
		}
	}
	if len(tmpl.DNSNames) == 0 && len(tmpl.IPAddresses) == 0 {
		return Status{}, errors.New("tls: no name of this box that its CA may sign")
	}
	if len(tmpl.DNSNames) > 0 && len(tmpl.DNSNames[0]) <= 64 {
		tmpl.Subject = pkix.Name{CommonName: tmpl.DNSNames[0]}
	} else {
		tmpl.Subject = pkix.Name{CommonName: "massimo"}
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, ca, &key.PublicKey, o.Key)
	if err != nil {
		return Status{}, fmt.Errorf("tls: the server certificate: %w", err)
	}
	made, err := x509.ParseCertificate(der)
	if err == nil {
		err = signedBy(made, ca)
	}
	if err != nil {
		return Status{}, fmt.Errorf("tls: the server certificate does not verify under the box's CA: %w", err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return Status{}, err
	}
	certPath, keyPath := BoxPaths(o.DataDir)
	if err := mkdirData(filepath.Dir(certPath)); err != nil {
		return Status{}, err
	}
	if err := writeAtomic(keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})); err != nil {
		return Status{}, fmt.Errorf("tls: %w", err)
	}
	if err := writeAtomic(certPath, chainPEM(der, ca.Raw)); err != nil {
		return Status{}, fmt.Errorf("tls: %w", err)
	}
	_, st, err := Load("self-signed", certPath, keyPath)
	return st, err
}
