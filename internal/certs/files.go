// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

// Files serves a certificate from two PEM files, the certificate with
// its chain after it (as every ACME client writes it) and the key,
// re-read when either changes: a stat of both per handshake, which is
// microseconds, so that a renewal by certbot, acme.sh or win-acme is
// served at the next handshake with no signal and no restart. A changed
// pair that does not load is logged once and the loaded one kept. A pair
// loaded again is logged where its certificates differ from those served,
// or it did not load in between.
type Files struct {
	source            string
	certPath, keyPath string
	log               *slog.Logger

	mu                sync.Mutex
	cert              *tls.Certificate
	status            Status
	certInfo, keyInfo fileInfo
	warned            bool   // the files changed and do not load, or cannot be read; said once
	broken            bool   // warned since the pair was loaded: the next one loaded is logged
	held              bool   // the pair is being written here (hold): the files are not read
	changed           func() // called after a changed pair is loaded (OnChange)
}

// fileInfo is what a change of a file shows in a stat.
type fileInfo struct {
	size int64
	mod  time.Time
}

// PairError is the error of a certificate and a key that do not load
// (Load, OpenFiles): a file that cannot be read, which Err wraps as the
// system's *fs.PathError, PEM that is none or is the other file's, or a
// certificate and a key that do not parse or do not belong together,
// which errors.Is tells by ErrKeyMismatch (AP ErrorCauses, D6-A).
type PairError struct {
	Err error
}

// Error is Err's text, unchanged.
func (e *PairError) Error() string { return e.Err.Error() }

// Unwrap is Err.
func (e *PairError) Unwrap() error { return e.Err }

// ErrKeyMismatch is a PairError whose private key is not the
// certificate's (PairError.Is); no error's own text is it.
var ErrKeyMismatch = errors.New("the private key does not match the certificate")

// Is reports ErrKeyMismatch where crypto/tls says that the private key
// does not match the certificate's public key, or is of another type.
// crypto/tls gives no typed errors, so its texts tell it, which a test
// holds to the real ones.
func (e *PairError) Is(target error) bool {
	if target != ErrKeyMismatch {
		return false
	}
	switch e.Err.Error() {
	case "tls: private key does not match public key", "tls: private key type does not match public key type":
		return true
	}
	return false
}

// OpenFiles loads the pair. A file that is missing or does not load is
// an error, a *PairError: a server without a certificate cannot start.
func OpenFiles(certPath, keyPath string, log *slog.Logger) (*Files, error) {
	return openFiles("files", certPath, keyPath, log)
}

func openFiles(source, certPath, keyPath string, log *slog.Logger) (*Files, error) {
	if log == nil {
		log = slog.Default()
	}
	f := &Files{source: source, certPath: certPath, keyPath: keyPath, log: log}
	ci, ki, err := f.stat()
	if err != nil {
		return nil, &PairError{fmt.Errorf("tls: %w", err)}
	}
	cert, st, err := Load(source, certPath, keyPath)
	if err != nil {
		return nil, err
	}
	f.cert, f.status, f.certInfo, f.keyInfo = cert, st, ci, ki
	return f, nil
}

// Load reads a certificate and key pair from PEM files and describes it.
// Its error is a *PairError and says "tls: " once (tlsOnce).
func Load(source, certPath, keyPath string) (*tls.Certificate, Status, error) {
	cert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		return nil, Status{}, &PairError{tlsOnce(err)}
	}
	st, err := Describe(source, &cert)
	if err != nil {
		return nil, Status{}, &PairError{fmt.Errorf("tls: %s: %w", certPath, err)}
	}
	return &cert, st, nil
}

// tlsOnce is err, an error of crypto/tls's LoadX509KeyPair, said with
// "tls: " once: crypto/tls's own errors, such as "tls: private key does
// not match public key", say it already and are returned as they are;
// a path error, which does not, is wrapped in it under %w, so that
// unwrapPath still finds it.
func tlsOnce(err error) error {
	if strings.HasPrefix(err.Error(), "tls: ") {
		return err
	}
	return fmt.Errorf("tls: %w", err)
}

// Paths are the files served.
func (f *Files) Paths() (certPath, keyPath string) { return f.certPath, f.keyPath }

func (f *Files) stat() (ci, ki fileInfo, err error) {
	for _, s := range []struct {
		path string
		info *fileInfo
	}{{f.certPath, &ci}, {f.keyPath, &ki}} {
		fi, err := os.Stat(s.path)
		if err != nil {
			return ci, ki, err
		}
		*s.info = fileInfo{size: fi.Size(), mod: fi.ModTime()}
	}
	return ci, ki, nil
}

// GetCertificate serves the pair, re-read when the files changed.
func (f *Files) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reloadLocked()
	return f.cert, nil
}

// Check warns under WarnBefore of the end, in the status and the log,
// for a pair someone else renews.
func (f *Files) Check(now time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reloadLocked()
	f.status.Warning = expiryWarning(f.status.NotAfter, now)
	if f.status.Warning != "" {
		f.log.Warn("tls: "+f.status.Warning, "cert", f.certPath, "expires", f.status.NotAfter)
	}
}

// Reload re-reads the files now, for a pair just written.
func (f *Files) Reload() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reloadLocked()
}

// hold keeps the files from being read until release is called, while the
// pair is written here, so that no handshake meets the one file new and the
// other old; the pair loaded serves meanwhile.
func (f *Files) hold() (release func()) {
	set := func(held bool) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.held = held
	}
	set(true)
	return func() { set(false) }
}

// holds reports whether the certificate loaded is for name and not past
// its end, without looking at the files.
func (f *Files) holds(name string, now time.Time) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	leaf := f.leafLocked()
	return leaf != nil && now.Before(leaf.NotAfter) && leaf.VerifyHostname(name) == nil
}

// leafLocked is the leaf of the certificate loaded, nil where it does not
// read.
func (f *Files) leafLocked() *x509.Certificate {
	if f.cert.Leaf != nil {
		return f.cert.Leaf
	}
	leaf, err := x509.ParseCertificate(f.cert.Certificate[0])
	if err != nil {
		return nil
	}
	return leaf
}

// Has is Covers: the pair's names are those of the certificate loaded.
func (f *Files) Has(name string) bool { return f.Covers(name) }

// OnChange has fn called after a changed pair is loaded; fn must neither
// block nor call f.
func (f *Files) OnChange(fn func()) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.changed = fn
}

// Covers reports whether the certificate served is for name, as its
// subject alternative names say.
func (f *Files) Covers(name string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reloadLocked()
	leaf := f.leafLocked()
	return leaf != nil && leaf.VerifyHostname(name) == nil
}

// loadedNames are the names of the certificate loaded, without looking at
// the files.
func (f *Files) loadedNames() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.status.Names
}

// Status describes the pair served.
func (f *Files) Status() Status {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reloadLocked()
	return f.status
}

// reloadLocked re-reads the files when their size or time changed.
func (f *Files) reloadLocked() {
	if f.held {
		return
	}
	ci, ki, err := f.stat()
	if err != nil {
		f.warnOnce("tls: certificate files cannot be read; keeping the loaded certificate", err)
		return
	}
	if ci == f.certInfo && ki == f.keyInfo {
		f.warned = false
		return
	}
	f.certInfo, f.keyInfo = ci, ki
	cert, st, err := Load(f.source, f.certPath, f.keyPath)
	if err != nil {
		f.warnOnce("tls: certificate files changed but do not load; keeping the loaded certificate", err)
		return
	}
	f.warned = false
	st.Warning = f.status.Warning
	// Files written again with the certificates they held, as a renewal
	// that was not made leaves them, are no news.
	news := f.broken || !slices.EqualFunc(cert.Certificate, f.cert.Certificate, bytes.Equal)
	f.broken = false
	f.cert, f.status = cert, st
	if news {
		f.log.Info("tls: certificate reloaded", "names", st.Names, "expires", st.NotAfter, "fingerprint", st.Fingerprint)
	}
	if f.changed != nil {
		f.changed()
	}
}

func (f *Files) warnOnce(msg string, err error) {
	f.broken = true
	if f.warned {
		return
	}
	f.warned = true
	f.log.Warn(msg, "cert", f.certPath, "key", f.keyPath, "error", err)
}
