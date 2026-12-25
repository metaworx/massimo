// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

// The server certificate the box's CA signs (AP ServerTrust v1.1, D2-D):
// tls/box.pem, the certificate with the CA certificate after it, and
// tls/box.key in the data directory, a new key at each issue, renewed
// RenewBefore its end. It holds the box's names that the CA's name limit
// permits and no other, and no DNS name the public certificate loaded
// covers: it is issued again where such an overlap appears or goes, and
// tls/box.withheld keeps the names left out for it. Its names come from
// the box, the settings of now and those added by hand (tls/box.byhand),
// never from the certificate before: a name the settings gave up
// (tls/box.settings says which came from them) leaves at the next start.
// A new address alone issues none, but a new IPv4 one of a server that
// asks for it (BoxOptions.RenewFor), as the one on a phone does, at a
// start and while it runs.
// It takes the place of the self-signed pair (selfsigned.go), whose key
// signs the hand-over statement first (handover.go). A server without a
// key file (serve -addr on a data directory that has none) serves the
// self-signed pair as before.

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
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
	"sync/atomic"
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
	// boxWithheldFile keeps the box's names that the server certificate
	// leaves to the public certificate, one a line, so that they are taken
	// again once it gives them up, also across a restart.
	boxWithheldFile = "box.withheld"
	// boxByHandFile keeps the names of "massimo tls self-signed -names",
	// boxSettingsFile those of the server certificate's names that the
	// settings gave it, one a line each.
	boxByHandFile   = "box.byhand"
	boxSettingsFile = "box.settings"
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
	// Names are the names and addresses of the box (Names), those of the
	// settings among them.
	Names []string
	// Current, where set, gives Names anew at a check of a running server,
	// so that what it issues then holds the host name and the addresses of
	// then, not of its start.
	Current func() []string
	// Local are the names and addresses of MASSIMO_LOCAL_NAMES, TLSNames
	// those of MASSIMO_TLS_NAMES where they are the box's (off,
	// self-signed): the name limit permits both.
	Local, TLSNames []string
	// Supplied is the public certificate, nil where there is none; Files
	// says that it is the admin's certificate files, which the warning of a
	// public name names.
	Supplied Supplied
	Files    bool
	// Warn takes the warning of a public name the CA newly may sign; nil
	// logs it.
	Warn func(string)
	// RenewFor, where set, lists the addresses whose absence from the
	// server certificate renews it, at a start and at each check of a
	// running server (Check, CheckAddresses), read anew each time: each
	// IPv4 one that the CA may sign and that Names holds, at a check the
	// Names of Current. An IPv6 one renews nothing, since a LAN may give a
	// phone temporary ones that change, which the listing does not mark.
	// Where the new certificate is not made, the one there stays. The
	// server on a phone gives those of its LAN (LANAddresses), where no
	// command makes a certificate; nil renews for no address, as serve on
	// a box does.
	RenewFor func() []string
	// Hostname is the box's host name; "" takes os.Hostname.
	Hostname string
	// Log takes the notices; nil is slog.Default().
	Log *slog.Logger
	// Now is the clock; nil is time.Now. For tests.
	Now func() time.Time
	// write writes the server certificate's two files at an issue; nil is
	// writeAtomic. For tests.
	write func(path string, b []byte) error
	// hold keeps the pair from being read while it is written (Files.hold);
	// nil where nothing serves it yet.
	hold func() (release func())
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
	return boxCA{dataDir: o.DataDir, key: o.Key, short: ShortName(o.Hostname), local: o.Local, tlsNames: o.TLSNames, supplied: o.Supplied, files: o.Files,
		warn: o.Warn}
}

// addName is what to do about a name the CA may not sign.
func addName(what string) string { return "add " + what + " to MASSIMO_LOCAL_NAMES" }

// own are the box's names the server certificate is to list: all but
// those the public certificate covers.
func (o BoxOptions) own() []string { return Uncovered(o.Supplied, o.Names) }

// Box serves the box certificate and renews it (Check).
type Box struct {
	*Files
	o          BoxOptions
	statements []Statement
	mu         sync.Mutex // one Check at a time
	// failed are the addresses lacking when a check's failure was last
	// logged (logFailed), "" since a check or a look met none; mu guards
	// it.
	failed string
	// caKey is the CA's public key, SubjectPublicKeyInfo in base64, which
	// a signed answer carries.
	caKey string
	// signer is the key and certificate of the signed answer (proof.go),
	// held in memory alone, and ca the CA certificate as last read or
	// made, which signs the next one; signerMu orders those who make it.
	signer   atomic.Pointer[tls.Certificate]
	ca       atomic.Pointer[x509.Certificate]
	signerMu sync.Mutex
}

// OpenBox serves the box certificate of o.DataDir. It first signs the
// hand-over statement with the key of a self-signed pair that is still
// there, and deletes that key (HandOver); then it makes the CA
// certificate where needed, and the server certificate where it is
// missing, unreadable, near its end, not signed by this CA, lists a name
// the CA may not sign, or lists one the public certificate covers or
// lacks one it gave up, or lacks an address of RenewFor; where such an
// address is the only reason and the new one is not made, it serves the
// one there. A name of the box that an existing certificate lacks is
// logged, as with the self-signed pair.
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
	ca, err := o.ca().ensure(o.Log, o.Now())
	if err != nil {
		return nil, err
	}
	issued, err := ensureLeaf(o, ca, true)
	var kept *keptError
	if err != nil && !errors.As(err, &kept) {
		return nil, err
	}
	certPath, keyPath := BoxPaths(o.DataDir)
	f, err := openFiles("self-signed", certPath, keyPath, o.Log)
	if err != nil {
		return nil, err
	}
	b := &Box{Files: f, o: o, caKey: base64.StdEncoding.EncodeToString(spki)}
	b.o.hold = f.hold
	b.ca.Store(ca)
	if kept != nil {
		b.logFailed(b.lacking(), keptMessage, kept)
	}
	if err := b.renewSigner(o.Now()); err != nil {
		return nil, err
	}
	if b.statements, err = Statements(o.DataDir); err != nil {
		o.Log.Error("tls: the hand-over statements are not served", "error", err)
	}
	o.ca().notTaken(ca, o.Log)
	o.ca().logBeyond(ca, o.Log)
	limit := LimitOf(ca)
	if left := outside(limit, o.own()); len(left) > 0 {
		o.Log.Warn("tls: left out of the certificate, outside the names the box's CA may sign; "+addName("them"), "names", left)
	}
	if !issued {
		if missing := Missing(f.Status().Names, inside(limit, o.own())); len(missing) > 0 {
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

// CACertificate is the box's CA certificate, to install in a browser: the
// one of the data directory now, so that one that "massimo tls ca -renew"
// narrowed beside a running server is what is served from then on; the one
// the server last read or made where the file does not read or is not of
// this CA's key.
func (b *Box) CACertificate() *x509.Certificate {
	if c, err := ReadCA(b.o.DataDir); err == nil && b.o.ca().ours(c) {
		return c
	}
	return b.ca.Load()
}

// Check makes the CA certificate and the server certificate again where
// they need it, what the public certificate covers by now and an address of
// RenewFor the certificate lacks among the reasons, and serves them from
// the next handshake. The signing certificate of the signed answer is
// renewed first (renewSigner), which neither the files nor their lock can
// keep from it.
func (b *Box) Check(now time.Time) {
	if err := b.renewSigner(now); err != nil {
		b.o.Log.Error("tls: the signing certificate of the signed answer not renewed", "error", err)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	addresses := b.lacking()
	if what, err := b.renew(now); err != nil {
		b.logFailed(addresses, what, err)
		return
	}
	b.failed = ""
}

// renew is Check's work over the files; what words what failed of it. b.mu
// is held.
func (b *Box) renew(now time.Time) (what string, err error) {
	o := b.o
	o.Now = func() time.Time { return now }
	if o.Current != nil {
		o.Names = o.Current()
	}
	unlock, err := lockBox(o.DataDir)
	if err != nil {
		return "tls: the server certificate not checked", err
	}
	defer unlock()
	ca, err := o.ca().ensure(o.Log, now)
	if err != nil {
		return "tls: the box's CA certificate not renewed", err
	}
	b.ca.Store(ca)
	_, err = ensureLeaf(o, ca, false)
	var kept *keptError
	if err != nil && !errors.As(err, &kept) {
		return "tls: the server certificate not renewed", err
	}
	b.Reload()
	if kept != nil {
		return keptMessage, kept
	}
	return "", nil
}

// logFailed logs what a check failed with. Where the certificate lacks
// addresses, it says so once for as long as they are the same ones, so
// that a failure that persists does not fill the log at every look for
// them. b.mu is held, or b not shared yet.
func (b *Box) logFailed(addresses []string, what string, err error) {
	key := strings.Join(slices.Sorted(slices.Values(addresses)), " ")
	if key != "" && key == b.failed {
		return
	}
	b.failed = key
	b.o.Log.Error(what, "error", err)
}

// lacking are the addresses of RenewFor that the certificate served does
// not list and a new one would. It reads no file and takes no lock of the
// files.
func (b *Box) lacking() []string {
	if b.o.RenewFor == nil {
		return nil
	}
	names := b.o.Names
	if b.o.Current != nil {
		names = b.o.Current()
	}
	return newAddresses(b.o.RenewFor(), names, LimitOf(b.ca.Load()), b.loadedNames())
}

// newAddresses are those of renewFor for which a certificate that lists
// listed is made again for the names, under the limit. Only what the new
// one would list: an address it leaves out would renew it at every look.
// And IPv4 alone: temporary IPv6 addresses would renew it over and over.
func newAddresses(renewFor, names []string, limit NameLimit, listed []string) []string {
	listable := inside(limit, normalNames(names))
	var out []string
	for _, a := range normalNames(renewFor) {
		if net.ParseIP(a).To4() != nil && slices.Contains(listable, a) && !slices.Contains(listed, a) {
			out = append(out, a)
		}
	}
	return out
}

// RenewsForAddresses says whether the certificate is renewed for new
// addresses (BoxOptions.RenewFor).
func (b *Box) RenewsForAddresses() bool { return b.o.RenewFor != nil }

// CheckAddresses runs Check where the certificate served lacks an address
// of RenewFor that a new one would list. Where it lacks none it reads no
// file and takes no lock of the files, so that it may run often.
func (b *Box) CheckAddresses(now time.Time) {
	if len(b.lacking()) > 0 {
		b.Check(now)
		return
	}
	// What failed for an address that has gone is said again if it
	// comes back.
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failed = ""
}

// IssueBox makes a new server certificate under the box's CA, as
// "massimo tls self-signed" does, the CA certificate first made where it
// is missing or lacks a name. required are names asked for by hand, each
// of which the CA must be able to sign and the public certificate must
// not cover; they take the place of those added by hand before and are
// kept for later issues, an empty list taking those out, nil leaving
// them. left are the box's names that stay out because the CA cannot sign
// them.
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
	if held := Missing(Uncovered(o.Supplied, required), required); len(held) > 0 {
		return Status{}, nil, fmt.Errorf("tls: the public certificate is for %s, which the box's certificate never lists", strings.Join(held, ", "))
	}
	ca, err := o.ca().ensure(o.Log, o.Now())
	if err != nil {
		return Status{}, nil, err
	}
	limit := LimitOf(ca)
	if out := outside(limit, required); len(out) > 0 {
		return Status{}, nil, fmt.Errorf("tls: the box's CA may not sign %s; %s", strings.Join(out, ", "), addName("what it is to sign"))
	}
	if required != nil {
		keepNames(o, boxByHandFile, normalNames(required))
	}
	st, err = issueLeaf(o, ca, o.leafNames(listed(o.DataDir)))
	return st, outside(limit, o.own()), err
}

// RenewCA makes the box's CA certificate again from the settings of o
// alone, as "massimo tls ca -renew" does, narrowed to them, and the
// server certificate again where it lists what the new one may not sign.
// had says that there was a certificate of this CA before, which devices
// may have installed.
func RenewCA(o BoxOptions) (ca *x509.Certificate, had bool, err error) {
	o = o.withDefaults()
	if o.Key == nil {
		return nil, false, errors.New("tls: no CA key")
	}
	unlock, err := lockBox(o.DataDir)
	if err != nil {
		return nil, false, err
	}
	defer unlock()
	if ca, had, err = o.ca().renew(o.Log, o.Now()); err != nil {
		return nil, had, err
	}
	_, err = ensureLeaf(o, ca, false)
	return ca, had, err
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

// Uncovered are the names of names that the public certificate s does not
// cover, addresses among them, which are the box's alone to certify; all
// of them where s is nil.
func Uncovered(s Supplied, names []string) []string {
	var out []string
	for _, n := range names {
		if !covered(s, n) {
			out = append(out, n)
		}
	}
	return out
}

// covered reports whether n is a DNS name the public certificate s covers.
func covered(s Supplied, n string) bool {
	if s == nil || net.ParseIP(n) != nil {
		return false
	}
	d, ok := dnsName(n)
	return ok && s.Covers(d)
}

// readNames are the names a record of the box's names holds.
func readNames(dataDir, file string) []string {
	b, err := os.ReadFile(filepath.Join(dataDir, SelfSignedDir, file))
	if err != nil {
		return nil
	}
	return strings.Fields(string(b))
}

// keepNames writes names to the record file where it holds others, and
// removes it for none.
func keepNames(o BoxOptions, file string, names []string) {
	slices.Sort(names)
	names = slices.Compact(names)
	if slices.Equal(names, readNames(o.DataDir, file)) {
		return
	}
	p := filepath.Join(o.DataDir, SelfSignedDir, file)
	var err error
	if len(names) == 0 {
		err = os.Remove(p)
	} else {
		if err = mkdirData(filepath.Dir(p)); err == nil {
			err = writeAtomic(p, []byte(strings.Join(names, "\n")+"\n"))
		}
	}
	if err != nil {
		o.Log.Warn("tls: a record of the server certificate's names is not kept", "file", p, "names", names, "error", err)
	}
}

// normalNames are names as a certificate lists them, those that are
// neither a DNS name nor an address dropped.
func normalNames(names []string) []string {
	out := []string{}
	for _, n := range names {
		if ip := net.ParseIP(n); ip != nil {
			out = append(out, ip.String())
		} else if d, ok := dnsName(n); ok {
			out = append(out, d)
		}
	}
	return out
}

// listed are the names of the server certificate there is.
func listed(dataDir string) []string {
	certPath, keyPath := BoxPaths(dataDir)
	_, st, err := Load("self-signed", certPath, keyPath)
	if err != nil {
		return nil
	}
	return st.Names
}

// moving are the names of the server certificate that the settings gave
// it and the public certificate is for by now: the box's certificate
// keeps them, and answers for them, until that one is loaded.
func (o BoxOptions) moving(listed []string) []string {
	var out []string
	for _, n := range readNames(o.DataDir, boxSettingsFile) {
		if o.Supplied != nil && net.ParseIP(n) == nil && slices.Contains(listed, n) && o.Supplied.Has(n) {
			out = append(out, n)
		}
	}
	return out
}

// leafNames are the names the server certificate is issued for, before
// the limit and the public certificate take theirs out: the box's and the
// settings', those added by hand, and those moving to the public
// certificate from the one there is, which lists listed.
func (o BoxOptions) leafNames(listed []string) []string {
	names := slices.Clone(o.Names)
	names = append(names, Missing(names, readNames(o.DataDir, boxByHandFile))...)
	return append(names, Missing(names, o.moving(listed))...)
}

// keepRecords keeps what a server certificate that lists listed, made
// for names, leaves to the public certificate, and which of its names the
// settings gave it. A name of those that the box has of itself by now is
// the settings' no more, so that a later change of the host name or the
// address alone issues nothing.
func (o BoxOptions) keepRecords(listed, names []string) {
	held, _ := o.split(names)
	keepNames(o, boxWithheldFile, held)
	settings := normalNames(slices.Concat(o.Local, o.TLSNames))
	own := normalNames(o.Names)
	before := readNames(o.DataDir, boxSettingsFile)
	var from []string
	for _, n := range listed {
		if slices.Contains(settings, n) || slices.Contains(before, n) && !slices.Contains(own, n) {
			from = append(from, n)
		}
	}
	keepNames(o, boxSettingsFile, from)
}

// split are the DNS names of names in two: held, those the public
// certificate covers, and free, the others.
func (o BoxOptions) split(names []string) (held, free []string) {
	for _, n := range names {
		d, ok := dnsName(n)
		switch {
		case !ok || net.ParseIP(n) != nil:
		case covered(o.Supplied, d):
			held = append(held, d)
		default:
			free = append(free, d)
		}
	}
	return held, free
}

// Held are the box's DNS names its certificate leaves to the public one.
func (b *Box) Held() []string {
	held, _ := b.o.split(b.o.leafNames(nil))
	return held
}

// ensureLeaf makes the server certificate where it is missing or needs
// it, an address of RenewFor that it lacks among the needs, and writes the
// current CA certificate behind one that stays. At a start, atStart, a
// name the settings gave it and give it no more is such a need too; while
// the server runs it is not, since its settings are those of its start and
// a command may have issued with later ones. It reports whether it issued
// one. Where such an address is the only reason and the issue fails, the
// certificate there stays and the error is a *keptError.
func ensureLeaf(o BoxOptions, ca *x509.Certificate, atStart bool) (bool, error) {
	certPath, keyPath := BoxPaths(o.DataDir)
	cert, st, err := Load("self-signed", certPath, keyPath)
	var leaf *x509.Certificate
	if err == nil {
		leaf, err = x509.ParseCertificate(cert.Certificate[0])
	}
	names := o.leafNames(st.Names)
	// back are the names left to the public certificate before, which it
	// covers no more and the server certificate lacks; gone those the
	// settings gave the server certificate and give it no more; lacking
	// the addresses of RenewFor it is made again for.
	_, free := o.split(names)
	var back, gone, lacking []string
	if leaf != nil && err == nil {
		limit := LimitOf(ca)
		for _, n := range readNames(o.DataDir, boxWithheldFile) {
			if slices.Contains(free, n) && !slices.Contains(leaf.DNSNames, n) && limit.Allows(n) {
				back = append(back, n)
			}
		}
		if atStart {
			for _, n := range readNames(o.DataDir, boxSettingsFile) {
				if slices.Contains(st.Names, n) && !slices.Contains(normalNames(names), n) {
					gone = append(gone, n)
				}
			}
		}
		if o.RenewFor != nil {
			lacking = newAddresses(o.RenewFor(), names, limit, st.Names)
		}
	}
	// spared says that a certificate that serves stays where the new one
	// is not made: a new address is the only reason for it.
	reason, spared := "", false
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
		} else if i := slices.IndexFunc(leaf.DNSNames, func(n string) bool { return covered(o.Supplied, n) }); i >= 0 {
			reason = "the public certificate covers " + leaf.DNSNames[i]
		} else if len(gone) > 0 {
			reason = gone[0] + " is in the settings no more"
		} else if len(back) > 0 {
			reason = "the public certificate covers " + back[0] + " no more"
		} else if len(lacking) > 0 {
			reason, spared = "it lacks the address "+lacking[0], true
		}
	}
	var kept error
	if reason != "" {
		made, err := issueLeaf(o, ca, names)
		if err == nil {
			o.Log.Info("tls: server certificate made", "reason", reason, "cert", certPath, "names", made.Names, "expires", made.NotAfter, "fingerprint", made.Fingerprint)
			return true, nil
		}
		if !spared {
			return false, err
		}
		kept = &keptError{reason, err}
	}
	o.keepRecords(st.Names, names)
	if len(cert.Certificate) != 2 || !bytes.Equal(cert.Certificate[1], ca.Raw) {
		if err := writeAtomic(certPath, chainPEM(leaf.Raw, ca.Raw)); err != nil {
			return false, fmt.Errorf("tls: %w", err)
		}
	}
	return false, kept
}

// keptMessage is what the log says of a keptError.
const keptMessage = "tls: no new server certificate, the old one stays"

// keptError is an issue for a new address alone that failed: the
// certificate there stays and serves.
type keptError struct {
	reason string
	err    error
}

func (e *keptError) Error() string { return e.reason + ": " + e.err.Error() }

func (e *keptError) Unwrap() error { return e.err }

// chainPEM is the certificates as PEM, the server's first.
func chainPEM(ders ...[]byte) []byte {
	var out []byte
	for _, der := range ders {
		out = append(out, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})...)
	}
	return out
}

// issueLeaf writes a new ECDSA P-256 server certificate and key, signed
// by the CA, for those of names it may sign and the public certificate
// does not cover, valid from an hour before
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
	for _, n := range inside(limit, Uncovered(o.Supplied, names)) {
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
	before := listed(o.DataDir)
	write := o.write
	if write == nil {
		write = writeAtomic
	}
	// The key of the certificate there, put back where the new certificate
	// is not written, so that the two files stay a pair.
	oldKey, noOldKey := os.ReadFile(keyPath)
	if o.hold != nil {
		defer o.hold()()
	}
	if err := write(keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})); err != nil {
		return Status{}, fmt.Errorf("tls: %w", err)
	}
	if err := write(certPath, chainPEM(der, ca.Raw)); err != nil {
		if noOldKey == nil {
			err = errors.Join(err, write(keyPath, oldKey))
		}
		return Status{}, fmt.Errorf("tls: %w", err)
	}
	_, st, err := Load("self-signed", certPath, keyPath)
	if err != nil {
		return st, err
	}
	o.keepRecords(st.Names, names)
	if dropped := Missing(st.Names, before); len(dropped) > 0 {
		o.Log.Info("tls: the server certificate no longer lists", "names", dropped)
	}
	return st, nil
}
