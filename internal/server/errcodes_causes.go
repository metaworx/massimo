// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The codes of the causes of an error from outside the server's own code
// (AP ErrorCauses, D1-A), which internal/cause classifies: each of
// cause.Codes is declared here with its params (TestCauseCodes), so that
// TestErrorCodes holds it to the page's tables and the documents as it
// holds every code. A cause is no refusal of its own: it stands beside
// the error it is the cause of, whose English text stays the error and
// is the param detail, as a result keeps it (causeFailure) or as the
// reason of a refusal that error stopped (causeReason).

import "go.metaworx.ch/massimo/internal/cause"

// The causes of the network: a name not resolved, a connection refused,
// a host unreachable, a time run out.
var (
	codeDNSUnresolved     = errorCode("dns_unresolved", "the name %s could not be resolved (%s)", "host", "detail")
	codeConnectionRefused = errorCode("connection_refused", "%s refused the connection (%s)", "address", "detail")
	codeHostUnreachable   = errorCode("host_unreachable", "%s cannot be reached (%s)", "address", "detail")
	codeTimedOut          = errorCode("timed_out", "no answer came in time (%s)", "detail")
)

// The causes of a TLS certificate and of an HTTP answer's status.
var (
	codeTLSUntrusted    = errorCode("tls_untrusted", "the certificate is not trusted (%s)", "detail")
	codeTLSNameMismatch = errorCode("tls_name_mismatch", "the certificate is not for the name %s (%s)", "host", "detail")
	codeTLSExpired      = errorCode("tls_expired", "the certificate has expired (%s)", "detail")
	codeTLSNotYetValid  = errorCode("tls_not_yet_valid", "the certificate is not valid yet (%s)", "detail")
	codeHTTPStatus      = errorCode("http_status", "the request was answered with HTTP status %d (%s)", "status", "detail")
	codeSignInRefused   = errorCode("sign_in_refused", "the sign-in was refused (%s)", "detail")
)

// The causes of the system: an address in use, not permitted, blocked or
// not available, a file or a directory not permitted or missing, a disk
// without space.
var (
	codeAddressInUse        = errorCode("address_in_use", "the address %s is in use already (%s)", "address", "detail")
	codeAddressNotPermitted = errorCode("address_not_permitted", "the server is not permitted to use the address %s (%s)", "address", "detail")
	codeAddressBlocked      = errorCode("address_blocked", "Windows does not let the server use the address %s: another program holds it, or Windows has reserved the port (%s)", "address", "detail")
	codeAddressNotAvailable = errorCode("address_not_available", "the address %s is not available (%s)", "address", "detail")
	codePermissionDenied    = errorCode("permission_denied", "the server is not permitted to access %s (%s)", "path", "detail")
	codeFileMissing         = errorCode("file_missing", "%s does not exist (%s)", "path", "detail")
	codeNoSpace             = errorCode("no_space", "no space is left on the disk (%s)", "detail")
)

// The causes of an address written wrong.
var (
	codeAddressPortMissing   = errorCode("address_port_missing", "the address %s names no port (%s)", "address", "detail")
	codeAddressTooManyColons = errorCode("address_too_many_colons", "the address %s has too many colons (%s)", "address", "detail")
)

// causeFailure is err, an error that may come from outside the server's
// own code, as a result keeps it (failure): its English text, and the
// code and params of a refusal of the server's own (codeOf), else of its
// cause (cause.Of), or neither for an error of no cause known; none of
// all for nil. Unlike asFailure it knows no kind of a command's error
// (commandCode): a deadline passed is timed_out here. A view whose
// field is a string takes the code and the params beside it from the
// result.
func causeFailure(err error) failure {
	if err == nil {
		return failure{}
	}
	f := failure{Error: err.Error()}
	if name, params := codeOf(err); name != "" {
		f.Code, f.Params = name, params
	} else if c, ok := cause.Of(err); ok {
		f.Code, f.Params = c.Code, c.Params
	}
	return f
}

// causeReason is err as the param reason of a refusal it stopped: an
// error answer's body, its English text and the code and params it has
// (causeFailure), which the page says in its language inside the
// refusal's text (refusalParams in app.js); nil for nil. Such a refusal
// words its English text itself (refuseSaying), the reason being no text
// its code's format could show.
func causeReason(err error) map[string]any {
	if err == nil {
		return nil
	}
	m := map[string]any{}
	causeFailure(err).set(m)
	return m
}
