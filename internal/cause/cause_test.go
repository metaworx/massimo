// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cause_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"syscall"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cause"
	"go.metaworx.ch/massimo/internal/testkit"
)

// Of gives each error its cause's code and params, detail the error's
// text, and none to an error of no cause it knows; every code of Codes
// is given to one of them. The errors are made as the server meets them,
// of the loopback, of crypto/x509 and of a temporary directory, and the
// ones no test can bring about are built of the same types.
func TestOf(t *testing.T) {
	t.Parallel()

	refusedAddr, refused := refusedDial(t)
	web := &http.Client{Transport: &http.Transport{}, Timeout: testkit.Scale(10 * time.Second)}
	_, refusedGet := web.Get("http://" + refusedAddr)

	held := testkit.Listen(t).Addr().String()
	second, inUse := net.Listen("tcp", held)
	if inUse == nil {
		second.Close()
		t.Fatalf("a second listen at %s", held)
	}

	past, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
	defer cancel()
	_, lateDial := (&net.Dialer{}).DialContext(past, "tcp", held)
	conn, err := net.DialTimeout("tcp", testkit.Listen(t).Addr().String(), testkit.Scale(10*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetReadDeadline(time.Unix(1, 0))
	_, lateRead := conn.Read(make([]byte, 1))

	_, _, noPort := net.SplitHostPort("backup.example.com")
	_, colons := net.Dial("tcp", "2001:db8::1:80")

	now := time.Now()
	ca := newAuthority(t, now.Add(-1000*time.Hour), now.Add(1000*time.Hour))
	oldCA := newAuthority(t, now.Add(-1000*time.Hour), now.Add(-time.Hour))
	good := ca.leaf(t, now.Add(-time.Hour), now.Add(time.Hour))
	expired := ca.leaf(t, now.Add(-48*time.Hour), now.Add(-24*time.Hour))
	early := ca.leaf(t, now.Add(24*time.Hour), now.Add(48*time.Hour))
	earlyCA := newAuthority(t, now.Add(24*time.Hour), now.Add(48*time.Hour))
	const name = "backup.example.com"
	untrusted := verify(t, good, x509.NewCertPool(), name)
	// refusedChain is the error of a handshake that refused chain with
	// err; bySystem the one of the system's verifier, which names the
	// first certificate and says no more than the reason.
	refusedChain := func(err error, chain ...*x509.Certificate) error {
		return &tls.CertificateVerificationError{UnverifiedCertificates: chain, Err: err}
	}
	bySystem := func(chain ...*x509.Certificate) error {
		return refusedChain(x509.CertificateInvalidError{Cert: chain[0], Reason: x509.Expired}, chain...)
	}

	web.Transport = &http.Transport{TLSClientConfig: &tls.Config{RootCAs: x509.NewCertPool()}}
	ts := httptest.NewUnstartedServer(http.NotFoundHandler())
	ts.Config.ErrorLog = log.New(io.Discard, "", 0)
	ts.StartTLS()
	defer ts.Close()
	_, handshake := web.Get(ts.URL)

	dir := t.TempDir()
	missing := filepath.Join(dir, "missing")
	_, noFile := os.ReadFile(missing)
	noRename := os.Rename(missing, filepath.Join(dir, "renamed"))
	file := filepath.Join(dir, "backup")

	remote := &net.TCPAddr{IP: net.IPv4(192, 0, 2, 1), Port: 80}
	proxy := &net.TCPAddr{IP: net.IPv4(192, 0, 2, 2), Port: 3128}
	low := &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 80}
	lookup := &net.DNSError{Err: "no such host", Name: "backup.example.invalid", IsNotFound: true}

	cases := []struct {
		what   string
		err    error
		code   string // empty for no cause
		params map[string]any
	}{
		{"a dial refused", refused, cause.ConnectionRefused, map[string]any{"address": refusedAddr}},
		{"an HTTP request refused", refusedGet, cause.ConnectionRefused, map[string]any{"address": refusedAddr}},
		{"a refusal wrapped", fmt.Errorf("serverbackup: sftp: %w", refused), cause.ConnectionRefused, map[string]any{"address": refusedAddr}},
		{"a refusal through a proxy's dial", &net.OpError{Op: "proxyconnect", Net: "tcp", Err: dialError(proxy, syscall.ECONNREFUSED)},
			cause.ConnectionRefused, map[string]any{"address": "192.0.2.2:3128"}},
		{"a host unreachable", dialError(remote, syscall.EHOSTUNREACH), cause.HostUnreachable, map[string]any{"address": "192.0.2.1:80"}},
		{"a network unreachable", dialError(remote, syscall.ENETUNREACH), cause.HostUnreachable, map[string]any{"address": "192.0.2.1:80"}},
		{"a host down", dialError(remote, syscall.EHOSTDOWN), cause.HostUnreachable, map[string]any{"address": "192.0.2.1:80"}},
		{"a port in use", inUse, cause.AddressInUse, map[string]any{"address": held}},
		{"a port not permitted", &net.OpError{Op: "listen", Net: "tcp", Addr: low, Err: os.NewSyscallError("bind", syscall.EACCES)},
			cause.AddressNotPermitted, map[string]any{"address": "127.0.0.1:80"}},
		{"an address not available", &net.OpError{Op: "listen", Net: "tcp", Addr: remote, Err: os.NewSyscallError("bind", syscall.EADDRNOTAVAIL)},
			cause.AddressNotAvailable, map[string]any{"address": "192.0.2.1:80"}},

		{"a dial past its deadline", lateDial, cause.TimedOut, nil},
		{"a read past its deadline", lateRead, cause.TimedOut, nil},
		{"a context's deadline", fmt.Errorf("release check: %w", context.DeadlineExceeded), cause.TimedOut, nil},
		{"a connection timed out", dialError(remote, syscall.ETIMEDOUT), cause.TimedOut, nil},
		{"a lookup timed out", &net.DNSError{Err: "i/o timeout", Name: "backup.example.invalid", IsTimeout: true}, cause.TimedOut, nil},

		{"a name not found", &net.OpError{Op: "dial", Net: "tcp", Err: lookup}, cause.DNSUnresolved, map[string]any{"host": "backup.example.invalid"}},
		{"an address without a port", noPort, cause.AddressPortMissing, map[string]any{"address": "backup.example.com"}},
		{"an address with too many colons", colons, cause.AddressTooManyColons, map[string]any{"address": "2001:db8::1:80"}},

		{"an HTTP status", fmt.Errorf("release check: %w", &cause.HTTPStatus{Code: 404, Where: "GET https://example.org/index.json"}),
			cause.UnexpectedStatus, map[string]any{"status": 404}},
		{"an HTTP sign-in refused", &cause.HTTPStatus{Code: 401}, cause.SignInRefused, nil},
		{"an HTTP request forbidden", &cause.HTTPStatus{Code: 403}, cause.SignInRefused, nil},
		{"an HTTP request without credentials not authorized", &cause.HTTPStatus{Code: 401, Anonymous: true},
			cause.UnexpectedStatus, map[string]any{"status": 401}},
		{"an HTTP request without credentials forbidden", &cause.HTTPStatus{Code: 403, Anonymous: true},
			cause.UnexpectedStatus, map[string]any{"status": 403}},
		{"an HTTP request a rate limit forbids", &cause.HTTPStatus{Code: 403, RateLimited: true},
			cause.UnexpectedStatus, map[string]any{"status": 403}},

		{"an authority not trusted", untrusted, cause.TLSUntrusted, nil},
		{"a handshake with an authority not trusted", handshake, cause.TLSUntrusted, nil},
		{"another name's certificate", verify(t, good, ca.pool, "other.example.com"), cause.TLSNameMismatch, map[string]any{"host": "other.example.com"}},
		{"a certificate expired", verify(t, expired, ca.pool, name), cause.TLSExpired, nil},
		{"a certificate not valid yet", verify(t, early, ca.pool, name), cause.TLSNotYetValid, nil},
		{"an authority expired", verify(t, oldCA.leaf(t, now.Add(-time.Hour), now.Add(time.Hour)), oldCA.pool, name), cause.TLSExpired, nil},
		// The verifiers of Windows and macOS say no more than the reason:
		// the certificate's start tells.
		{"a certificate expired, by the system", x509.CertificateInvalidError{Cert: expired, Reason: x509.Expired}, cause.TLSExpired, nil},
		{"a certificate not valid yet, by the system", x509.CertificateInvalidError{Cert: early, Reason: x509.Expired}, cause.TLSNotYetValid, nil},
		// The system's name the server's own certificate: the chain tells.
		{"an authority not valid yet, by the system", bySystem(good, earlyCA.cert), cause.TLSNotYetValid, nil},
		{"an authority expired, by the system", bySystem(good, oldCA.cert), cause.TLSExpired, nil},
		{"one authority expired and one not valid yet, by the system", bySystem(good, oldCA.cert, earlyCA.cert), cause.TLSExpired, nil},
		{"a chain within its validity, by the system", bySystem(good, ca.cert), cause.TLSExpired, nil},
		{"a certificate not valid yet under an expired authority, by the system", bySystem(early, oldCA.cert), cause.TLSNotYetValid, nil},
		{"a certificate expired before an authority not valid yet", refusedChain(verify(t, expired, ca.pool, name), expired, earlyCA.cert), cause.TLSExpired, nil},

		{"a file missing", noFile, cause.FileMissing, map[string]any{"path": missing}},
		{"a rename of a file missing", noRename, cause.FileMissing, map[string]any{"path": missing}},
		{"a file not permitted", &fs.PathError{Op: "open", Path: file, Err: fs.ErrPermission}, cause.PermissionDenied, map[string]any{"path": file}},
		{"a disk full", &fs.PathError{Op: "write", Path: file, Err: syscall.ENOSPC}, cause.NoSpace, nil},

		{"no error", nil, "", nil},
		{"an error of no cause", errors.New("something else"), "", nil},
		{"a refusal that names no address", syscall.ECONNREFUSED, "", nil},
		{"a permission that names nothing", fs.ErrPermission, "", nil},
		{"a lock another holds", &fs.PathError{Op: "lock", Path: file, Err: syscall.EAGAIN}, "", nil},
		{"a lookup given up", &net.DNSError{Err: "operation was canceled", Name: "backup.example.invalid", UnwrapErr: context.Canceled}, "", nil},
		{"a request given up", context.Canceled, "", nil},
		{"another fault of an address", &net.AddrError{Err: "no suitable address found", Addr: "2001:db8::1"}, "", nil},
		{"another fault of a certificate", x509.CertificateInvalidError{Cert: good, Reason: x509.IncompatibleUsage}, "", nil},
	}
	given := map[string]bool{}
	for _, tc := range cases {
		given[tc.code] = true
		t.Run(tc.what, func(t *testing.T) {
			check(t, tc.err, tc.code, tc.params)
		})
	}
	for _, c := range cause.Codes {
		// address_blocked is Windows' alone (TestOfWindowsCodes).
		if !given[c.Name] && c.Name != cause.AddressBlocked {
			t.Errorf("no case of %s", c.Name)
		}
	}
}

// A listen at an address the host does not carry, one of RFC 5737's for
// documentation, is address_not_available. A system that binds such an
// address, or answers with another error, is skipped.
func TestOfListenNotAvailable(t *testing.T) {
	t.Parallel()
	const addr = "192.0.2.1:0"
	ln, err := net.Listen("tcp", addr)
	if err == nil {
		ln.Close()
		t.Skip("the system binds an address the host does not carry, as Linux with ip_nonlocal_bind does")
	}
	notAvailable := syscall.EADDRNOTAVAIL
	if runtime.GOOS == "windows" {
		notAvailable = syscall.Errno(10049) // WSAEADDRNOTAVAIL, which package syscall does not name
	}
	var errno syscall.Errno
	if !errors.As(err, &errno) || errno != notAvailable {
		t.Skipf("the system answers a listen at an address the host does not carry otherwise: %v", err)
	}
	check(t, err, cause.AddressNotAvailable, map[string]any{"address": addr})
}

// A file whose mode keeps the process out is permission_denied.
func TestOfFileNotPermitted(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("a file's mode keeps out neither Windows' owner nor root")
	}
	locked := filepath.Join(t.TempDir(), "locked")
	if err := os.WriteFile(locked, nil, 0); err != nil {
		t.Fatal(err)
	}
	_, err := os.ReadFile(locked)
	if err == nil {
		t.Fatal("read a file of mode 0")
	}
	check(t, err, cause.PermissionDenied, map[string]any{"path": locked})
}

// HTTPStatus says what was asked and the status line, or the status
// line alone, net/http's own where none is given.
func TestHTTPStatusText(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		status cause.HTTPStatus
		want   string
	}{
		{cause.HTTPStatus{Code: 404}, "404 Not Found"},
		{cause.HTTPStatus{Code: 599}, "599"},
		{cause.HTTPStatus{Code: 404, Status: "404 Nothing Here", Where: "GET https://example.org/x"}, "GET https://example.org/x: 404 Nothing Here"},
		{cause.HTTPStatus{Code: 503, Where: "discovery"}, "discovery: 503 Service Unavailable"},
	} {
		if got := tc.status.Error(); got != tc.want {
			t.Errorf("%+v: %q, want %q", tc.status, got, tc.want)
		}
	}
}

// check checks that Of gives err the code, with params beside detail,
// err's text, under the names Codes lists for it, or no cause where code
// is empty.
func check(t *testing.T, err error, code string, params map[string]any) {
	t.Helper()
	got, ok := cause.Of(err)
	if code == "" {
		if ok {
			t.Errorf("Of(%v) = %+v, want no cause", err, got)
		}
		return
	}
	if err == nil {
		t.Fatalf("no error to be %s", code)
	}
	want := map[string]any{"detail": err.Error()}
	maps.Copy(want, params)
	if !ok || got.Code != code || !reflect.DeepEqual(got.Params, want) {
		t.Fatalf("Of(%v) = %+v, %v; want %s %v", err, got, ok, code, want)
	}
	i := slices.IndexFunc(cause.Codes, func(c cause.Code) bool { return c.Name == code })
	if i < 0 {
		t.Fatalf("Codes does not list %s", code)
	}
	if have := slices.Sorted(maps.Keys(got.Params)); !slices.Equal(have, slices.Sorted(slices.Values(cause.Codes[i].Params))) {
		t.Errorf("%s: the params %v, Codes lists %v", code, have, cause.Codes[i].Params)
	}
}

// dialError is the error of a dial to addr that the system answered with
// errno, as package net makes it.
func dialError(addr net.Addr, errno syscall.Errno) error {
	return &net.OpError{Op: "dial", Net: "tcp", Addr: addr, Err: os.NewSyscallError("connect", errno)}
}

// refusedDial is the error of a dial to an address of the loopback that
// nothing listens at, a listener's just closed, and that address.
func refusedDial(t *testing.T) (string, error) {
	t.Helper()
	ln := testkit.Listen(t)
	addr := ln.Addr().String()
	ln.Close()
	conn, err := net.DialTimeout("tcp", addr, testkit.Scale(10*time.Second))
	if err == nil {
		conn.Close()
		t.Fatalf("something listens at %s", addr)
	}
	return addr, err
}

// authority is a certificate authority made for a test, and the pool
// that trusts it alone.
type authority struct {
	cert *x509.Certificate
	key  *ecdsa.PrivateKey
	pool *x509.CertPool
}

// newAuthority makes an authority valid from notBefore to notAfter.
func newAuthority(t *testing.T, notBefore, notAfter time.Time) authority {
	t.Helper()
	cert, key := issue(t, &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Test authority"},
		NotBefore: notBefore, NotAfter: notAfter,
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}, nil, nil)
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	return authority{cert: cert, key: key, pool: pool}
}

// leaf makes a server's certificate of a for backup.example.com, valid
// from notBefore to notAfter.
func (a authority) leaf(t *testing.T, notBefore, notAfter time.Time) *x509.Certificate {
	t.Helper()
	cert, _ := issue(t, &x509.Certificate{
		SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "backup.example.com"},
		DNSNames: []string{"backup.example.com"}, NotBefore: notBefore, NotAfter: notAfter,
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}, a.cert, a.key)
	return cert
}

// issue makes the certificate of tmpl with a key of its own, signed by
// parent's key signer, or by itself where parent is nil.
func issue(t *testing.T, tmpl, parent *x509.Certificate, signer *ecdsa.PrivateKey) (*x509.Certificate, *ecdsa.PrivateKey) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if parent == nil {
		parent, signer = tmpl, key
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, parent, &key.PublicKey, signer)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return cert, key
}

// verify is the error of the verification of cert for name against
// roots, which must fail: Go's own verifier's on every platform, roots
// being no system's pool.
func verify(t *testing.T, cert *x509.Certificate, roots *x509.CertPool, name string) error {
	t.Helper()
	_, err := cert.Verify(x509.VerifyOptions{Roots: roots, DNSName: name})
	if err == nil {
		t.Fatalf("the certificate verifies for %s", name)
	}
	return err
}
