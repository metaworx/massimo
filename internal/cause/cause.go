// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package cause classifies an error from outside Massimo's own code, of
// the network, the system, TLS or an HTTP server, by its cause (AP
// ErrorCauses, D1-A): a code a page says in its language, and the values
// the code's text names, the error's English text always among them, as
// detail. An error of no cause the package knows has none, and keeps its
// text alone. The server declares each of Codes as an error code of its
// own (internal/server, errcodes_causes.go), and a test holds the two to
// each other. The package is not the server's, so that
// internal/serverbackup and cmd/massimo can classify their errors with
// it too.
package cause

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"slices"
	"strings"
	"syscall"
	"time"
)

// Cause is the cause of an error, as Of gives it.
type Cause struct {
	// Code names the cause: the Name of one of Codes.
	Code string
	// Params are the values the code's text names, by the names its Code
	// lists, detail always among them, the error's English text.
	Params map[string]any
}

// Code is a cause Of can give: its name, lower-case words joined by _,
// and the names of its params in the order its English text names them,
// detail last.
type Code struct {
	Name   string
	Params []string
}

// The codes Of gives. A code is never renamed once released.
const (
	// DNSUnresolved is a name, host, that no lookup resolved.
	DNSUnresolved = "dns_unresolved"
	// ConnectionRefused is a connection that address refused.
	ConnectionRefused = "connection_refused"
	// HostUnreachable is an address whose host or network is unreachable.
	HostUnreachable = "host_unreachable"
	// TimedOut is a time that ran out before the answer.
	TimedOut = "timed_out"
	// TLSUntrusted is a certificate of an authority not trusted.
	TLSUntrusted = "tls_untrusted"
	// TLSNameMismatch is a certificate that is not for the name asked,
	// host.
	TLSNameMismatch = "tls_name_mismatch"
	// TLSExpired is a certificate whose validity has ended.
	TLSExpired = "tls_expired"
	// TLSNotYetValid is a certificate whose validity has not begun.
	TLSNotYetValid = "tls_not_yet_valid"
	// UnexpectedStatus is an HTTP answer of a status, status, that the
	// client does not take (HTTPStatus), one of SignInRefused aside.
	UnexpectedStatus = "http_status"
	// SignInRefused is an HTTP answer of status 401 or 403 to a request
	// that carried credentials, and that no rate limit held back.
	SignInRefused = "sign_in_refused"
	// AddressInUse is an address something listens at already.
	AddressInUse = "address_in_use"
	// AddressNotPermitted is an address the system does not permit the
	// process to use, as a privileged port.
	AddressNotPermitted = "address_not_permitted"
	// AddressBlocked is an address Windows does not let the process
	// listen at: another program holds it for itself alone, or Windows
	// has reserved the port. It answers both alike (WSAEACCES).
	AddressBlocked = "address_blocked"
	// AddressNotAvailable is an address the system cannot assign, as one
	// a listener names that the host does not carry.
	AddressNotAvailable = "address_not_available"
	// PermissionDenied is a file or a directory, path, the system does
	// not permit the process to use.
	PermissionDenied = "permission_denied"
	// FileMissing is a file or a directory, path, that does not exist.
	FileMissing = "file_missing"
	// NoSpace is a disk with no space left.
	NoSpace = "no_space"
	// AddressPortMissing is an address written without its port.
	AddressPortMissing = "address_port_missing"
	// AddressTooManyColons is an address with more colons than a host and
	// a port take, as an IPv6 address without brackets.
	AddressTooManyColons = "address_too_many_colons"
)

// Codes lists every code Of can give, with the names of its params.
var Codes = []Code{
	{DNSUnresolved, []string{"host", "detail"}},
	{ConnectionRefused, []string{"address", "detail"}},
	{HostUnreachable, []string{"address", "detail"}},
	{TimedOut, []string{"detail"}},
	{TLSUntrusted, []string{"detail"}},
	{TLSNameMismatch, []string{"host", "detail"}},
	{TLSExpired, []string{"detail"}},
	{TLSNotYetValid, []string{"detail"}},
	{UnexpectedStatus, []string{"status", "detail"}},
	{SignInRefused, []string{"detail"}},
	{AddressInUse, []string{"address", "detail"}},
	{AddressNotPermitted, []string{"address", "detail"}},
	{AddressBlocked, []string{"address", "detail"}},
	{AddressNotAvailable, []string{"address", "detail"}},
	{PermissionDenied, []string{"path", "detail"}},
	{FileMissing, []string{"path", "detail"}},
	{NoSpace, []string{"detail"}},
	{AddressPortMissing, []string{"address", "detail"}},
	{AddressTooManyColons, []string{"address", "detail"}},
}

// HTTPStatus is the error of an HTTP answer whose status the client does
// not take. An HTTP client of Massimo's returns it, or wraps it in an
// error of its own, so that Of knows the status.
type HTTPStatus struct {
	// Code is the status code.
	Code int
	// Status is the status line as http.Response has it, "404 Not Found";
	// empty for the one net/http names for Code.
	Status string
	// Where is what was asked, as "GET https://example.org/index.json";
	// empty to say the status line alone.
	Where string
	// Anonymous says that the request carried no credentials, so that a
	// 401 or a 403 is no sign-in refused but the status alone: GitHub
	// answers 403 to a request without a token that its rate limit holds
	// back.
	Anonymous bool
	// RateLimited says that the answer is a rate limit's, so that a 403
	// to a request with credentials is no sign-in refused but the status
	// alone: GitHub answers 403 to a token whose requests are used up.
	RateLimited bool
}

// Error is Where, a colon and the status line, or the status line alone.
func (e *HTTPStatus) Error() string {
	status := e.Status
	if status == "" {
		status = strings.TrimSpace(fmt.Sprintf("%d %s", e.Code, http.StatusText(e.Code)))
	}
	if e.Where == "" {
		return status
	}
	return e.Where + ": " + status
}

// The errors of the system that a cause is: the ones every platform
// names, and the platform's own (cause_windows.go).
var (
	refusedErrs      = append([]error{syscall.ECONNREFUSED}, platformRefused...)
	unreachableErrs  = append([]error{syscall.EHOSTUNREACH, syscall.ENETUNREACH, syscall.EHOSTDOWN}, platformUnreachable...)
	inUseErrs        = append([]error{syscall.EADDRINUSE}, platformInUse...)
	notAvailableErrs = append([]error{syscall.EADDRNOTAVAIL}, platformNotAvailable...)
	noSpaceErrs      = append([]error{syscall.ENOSPC}, platformNoSpace...)
	timeoutErrs      = append([]error{os.ErrDeadlineExceeded, context.DeadlineExceeded}, platformTimeout...)
	permissionErrs   = append([]error{fs.ErrPermission}, platformPermission...)
)

// Of is the cause of err, false for nil, for an error of no cause the
// package knows, and for one that lacks a value its cause's text names,
// as a refused connection whose address no *net.OpError names. It reads
// err and what err wraps (errors.Is, errors.As); its param detail is
// err's own text.
func Of(err error) (Cause, bool) {
	if err == nil {
		return Cause{}, false
	}
	code, name, value := classify(err)
	if code == "" {
		return Cause{}, false
	}
	params := map[string]any{"detail": err.Error()}
	if name != "" {
		if value == "" {
			return Cause{}, false
		}
		params[name] = value
	}
	return Cause{Code: code, Params: params}, true
}

// classify is the code of err's cause, empty for none, and the name and
// the value of the param its text names beside detail, the name empty
// for a code that names none. The first cause that fits decides: an HTTP
// status, a certificate, a name not resolved, an address written wrong,
// a connection refused or unreachable, an address in use or not
// available, a time run out, and then a permission, a listen's address
// blocked among them, a file or a disk.
func classify(err error) (code, name string, value any) {
	var status *HTTPStatus
	if errors.As(err, &status) {
		if (status.Code == http.StatusUnauthorized || status.Code == http.StatusForbidden) && !status.Anonymous && !status.RateLimited {
			return SignInRefused, "", nil
		}
		return UnexpectedStatus, "status", status.Code
	}

	var hostname x509.HostnameError
	if errors.As(err, &hostname) {
		return TLSNameMismatch, "host", hostname.Host
	}
	var unknown x509.UnknownAuthorityError
	if errors.As(err, &unknown) {
		return TLSUntrusted, "", nil
	}
	var invalid x509.CertificateInvalidError
	if errors.As(err, &invalid) && invalid.Reason == x509.Expired {
		if notYetValid(invalid, presented(err)) {
			return TLSNotYetValid, "", nil
		}
		return TLSExpired, "", nil
	}

	// A lookup the caller gave up, canceled, says nothing of the name.
	var dns *net.DNSError
	if errors.As(err, &dns) && !errors.Is(err, context.Canceled) {
		if dns.IsTimeout {
			return TimedOut, "", nil
		}
		return DNSUnresolved, "host", dns.Name
	}

	var addr *net.AddrError
	if errors.As(err, &addr) {
		switch addr.Err {
		case "missing port in address":
			return AddressPortMissing, "address", addr.Addr
		case "too many colons in address":
			return AddressTooManyColons, "address", addr.Addr
		}
	}

	switch {
	case isAny(err, refusedErrs):
		return ConnectionRefused, "address", opAddress(err)
	case isAny(err, unreachableErrs):
		return HostUnreachable, "address", opAddress(err)
	case isAny(err, inUseErrs):
		return AddressInUse, "address", opAddress(err)
	case isAny(err, notAvailableErrs):
		return AddressNotAvailable, "address", opAddress(err)
	case isTimeout(err):
		return TimedOut, "", nil
	case isAny(err, permissionErrs):
		// A file's where a path is named, else an address's, as of a
		// listen at a privileged port.
		if path := pathOf(err); path != "" {
			return PermissionDenied, "path", path
		}
		if isAny(err, platformBlocked) && isListen(err) {
			return AddressBlocked, "address", opAddress(err)
		}
		return AddressNotPermitted, "address", opAddress(err)
	case errors.Is(err, fs.ErrNotExist):
		return FileMissing, "path", pathOf(err)
	case isAny(err, noSpaceErrs):
		return NoSpace, "", nil
	}
	return "", "", nil
}

// isAny reports whether err is any of targets (errors.Is).
func isAny(err error, targets []error) bool {
	for _, t := range targets {
		if errors.Is(err, t) {
			return true
		}
	}
	return false
}

// isTimeout reports whether err is a time run out: one of timeoutErrs,
// or an error whose Timeout says so, as a net.Error's does. EAGAIN, whose
// Timeout says so too, is none: a lock another holds gives it at once.
func isTimeout(err error) bool {
	if isAny(err, timeoutErrs) {
		return true
	}
	if errors.Is(err, syscall.EAGAIN) {
		return false
	}
	var t interface{ Timeout() bool }
	return errors.As(err, &t) && t.Timeout()
}

// isListen reports whether err is a listen's, as its *net.OpError says.
func isListen(err error) bool {
	var op *net.OpError
	return errors.As(err, &op) && op.Op == "listen"
}

// opAddress is the address the first *net.OpError in err that names one
// does, a dial's remote address or a listen's own; empty for none. One
// can wrap another that names it, as a dial to an HTTP proxy does.
func opAddress(err error) string {
	var op *net.OpError
	for errors.As(err, &op) {
		if op.Addr != nil {
			// A nil address of one of net's types prints as <nil>.
			if s := op.Addr.String(); s != "<nil>" {
				return s
			}
		}
		err = op.Err
	}
	return ""
}

// pathOf is the path a *fs.PathError in err names, or the old path of an
// *os.LinkError, as of a rename; empty for none.
func pathOf(err error) string {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Path
	}
	var le *os.LinkError
	if errors.As(err, &le) {
		return le.Old
	}
	return ""
}

// presented is the certificates the peer presented, which the error of a
// handshake that refused them carries; none for another error.
func presented(err error) []*x509.Certificate {
	var refused *tls.CertificateVerificationError
	if errors.As(err, &refused) {
		return refused.UnverifiedCertificates
	}
	return nil
}

// notYetValid reports whether e, the error of a certificate outside its
// validity, is of one not valid yet. crypto/x509 gives it the reason of
// an expired one, x509.Expired; its own verifier says which in Detail.
// The verifiers of Windows (no Detail) and macOS (the system's words) do
// not, and name the server's own certificate whichever of the chain is
// outside its validity, so that the times tell it there: of chain, the
// certificates presented, none past its end and one before its start, or
// else the start of the certificate named in the future.
func notYetValid(e x509.CertificateInvalidError, chain []*x509.Certificate) bool {
	switch {
	case strings.Contains(e.Detail, " is before "):
		return true
	case strings.Contains(e.Detail, " is after "):
		return false
	}
	now := time.Now()
	early := func(c *x509.Certificate) bool { return now.Before(c.NotBefore) }
	past := func(c *x509.Certificate) bool { return now.After(c.NotAfter) }
	if slices.ContainsFunc(chain, early) && !slices.ContainsFunc(chain, past) {
		return true
	}
	return e.Cert != nil && early(e.Cert)
}
