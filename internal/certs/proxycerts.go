// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package certs

// The certificate files of the reverse proxy in front of the server (AP
// ServerTrust v1.1, D9-A; MASSIMO_PROXY_CERTS), which the signed answer
// names through a trusted proxy. Only the certificate is read of a file:
// its first CERTIFICATE block, the leaf of a chain; a key in it is passed
// over, and a file that begins with a certificate authority's is refused.
// A proxy changes its certificate at a renewal, not at one moment with its
// file, so each file's certificate before the last change is kept beside
// the one it holds, for proxyCertKept and in memory: a restart forgets it.
// A file that is gone, or gives no certificate, is such a change. One that
// then gives another certificate is logged as renewed, since a file written
// in place may be read half written.

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	// maxProxyCertFile bounds what is read of one certificate file.
	maxProxyCertFile = 1 << 20
	// proxyCertKept is how long the certificate before a change is still
	// named, from when the change was read: long enough for a proxy to
	// take up the new one, and no longer, for one that was replaced
	// because its key got out.
	proxyCertKept = 7 * 24 * time.Hour
)

// ParseProxyCerts reads the paths of MASSIMO_PROXY_CERTS, separated by
// commas; off, like an empty entry, names none.
func ParseProxyCerts(v string) []string {
	var out []string
	for _, p := range strings.Split(v, ",") {
		if p = strings.TrimSpace(p); p != "" && !strings.EqualFold(p, "off") {
			out = append(out, p)
		}
	}
	return out
}

// ProxyCerts are the proxy's certificate files.
type ProxyCerts struct {
	log   *slog.Logger
	mu    sync.Mutex
	files []*proxyFile
	now   func() time.Time // time.Now; a test's
}

// proxyFile is one file: the fingerprint of the certificate it holds and
// of the one it held before, "" for none, and when it was replaced.
type proxyFile struct {
	path              string
	info              fileInfo
	current, previous string
	replaced          time.Time
	warned            bool // the file does not read; said once
}

// NewProxyCerts reads the files of paths, so that a certificate that is
// renewed before the first question is still the one before; a file that
// does not read is logged and tried again when asked. nil for no path.
func NewProxyCerts(paths []string, log *slog.Logger) *ProxyCerts {
	if len(paths) == 0 {
		return nil
	}
	if log == nil {
		log = slog.Default()
	}
	p := &ProxyCerts{log: log, now: time.Now}
	for _, path := range paths {
		p.files = append(p.files, &proxyFile{path: path})
	}
	p.Fingerprints()
	return p
}

// Fingerprints are the SHA-256 of each file's certificate and of the one
// before it (Fingerprint), in the files' order, each once; a file is read
// again when its size or time changed. None where no file gives a
// certificate and none did within proxyCertKept.
func (p *ProxyCerts) Fingerprints() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	var out []string
	now := p.now()
	for _, f := range p.files {
		// Before the file is read, so that no change is logged as
		// naming a certificate that is kept no longer.
		if f.previous != "" && now.Sub(f.replaced) >= proxyCertKept {
			f.previous = ""
		}
		p.reload(f, now)
		for _, print := range []string{f.current, f.previous} {
			if print != "" && !slices.Contains(out, print) {
				out = append(out, print)
			}
		}
	}
	return out
}

// Watch reads the files every interval until ctx is done, so that a
// change is noted, and proxyCertKept counted, from about when it was
// made, also where nothing asks.
func (p *ProxyCerts) Watch(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			p.Fingerprints()
		}
	}
}

// reload reads f again when it changed.
func (p *ProxyCerts) reload(f *proxyFile, now time.Time) {
	fi, err := os.Stat(f.path)
	if err == nil && !fi.Mode().IsRegular() {
		err = errors.New("not a regular file")
	}
	if err != nil {
		p.lost(f, now, err)
		return
	}
	info := fileInfo{size: fi.Size(), mod: fi.ModTime()}
	if info == f.info {
		return
	}
	print, err := certFingerprint(f.path)
	if err != nil {
		p.lost(f, now, err)
		return
	}
	f.info, f.warned = info, false
	switch {
	case print == f.current:
		return
	case f.current != "":
		f.previous, f.replaced = f.current, now
		p.changed(f, print, now)
	case print == f.previous:
		f.previous = "" // back again
	case f.previous != "": // the file did not read in between
		p.changed(f, print, now)
	}
	f.current = print
}

// changed logs that f gives the certificate print in place of the one
// before, which is named for what is left of proxyCertKept.
func (p *ProxyCerts) changed(f *proxyFile, print string, now time.Time) {
	left := proxyCertKept - now.Sub(f.replaced)
	p.log.Info("tls: the proxy's certificate changed; the one before stays vouched for", "cert", f.path, "fingerprint", print, "before", f.previous, "for", left.Round(time.Second))
}

// lost is a file that gives no certificate: the one it held is the one
// before from now on. It is not noted as seen, so that a file that only
// the permissions kept is read once they allow it.
func (p *ProxyCerts) lost(f *proxyFile, now time.Time, err error) {
	f.info = fileInfo{}
	if f.current != "" {
		f.previous, f.replaced, f.current = f.current, now, ""
	}
	p.warnOnce(f, err)
}

func (p *ProxyCerts) warnOnce(f *proxyFile, err error) {
	if f.warned {
		return
	}
	f.warned = true
	p.log.Warn("tls: a certificate file of the proxy does not read", "cert", f.path, "error", err)
}

// certFingerprint is the fingerprint of the first certificate of the PEM
// file at path.
func certFingerprint(path string) (string, error) {
	cert, err := leafCert(path)
	if err != nil {
		return "", err
	}
	return Fingerprint(cert.Raw), nil
}

// leafCert is the first certificate of the PEM file at path, the leaf of a
// chain.
func leafCert(path string) (*x509.Certificate, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	b, err := io.ReadAll(io.LimitReader(file, maxProxyCertFile+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxProxyCertFile {
		return nil, fmt.Errorf("%s is larger than a certificate file", path)
	}
	for {
		var block *pem.Block
		block, b = pem.Decode(b)
		if block == nil {
			return nil, fmt.Errorf("%s holds no certificate", path)
		}
		if block.Type != "CERTIFICATE" {
			continue
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		// A chain's file begins with the authority that signed the
		// certificate, which every server it signed could be taken for.
		if cert.IsCA && !issuedByItself(cert) {
			return nil, fmt.Errorf("%s: its first certificate is a certificate authority's, not a server's: name the file of the proxy's own certificate, not of the chain", path)
		}
		return cert, nil
	}
}

// issuedByItself reports whether cert signs itself; a signature of an
// algorithm that is no longer verified counts, since the names decide
// then.
func issuedByItself(cert *x509.Certificate) bool {
	if !bytes.Equal(cert.RawIssuer, cert.RawSubject) {
		return false
	}
	err := cert.CheckSignature(cert.SignatureAlgorithm, cert.RawTBSCertificate, cert.Signature)
	var old x509.InsecureAlgorithmError
	return err == nil || errors.As(err, &old)
}
