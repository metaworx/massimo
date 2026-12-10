// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package totp computes the codes of a second factor, as authenticator
// apps do: time-based one-time passwords (RFC 6238) over HMAC-SHA-1, six
// digits, a new one every 30 seconds, under a secret of 160 bits (AP
// SecondFactor, D68). It writes what sets such an app up: the secret as
// text, the otpauth link and its QR code. It keeps nothing; which step a
// user's code was last taken for is the store's (store.UseStep).
//
// SHA-1 is used also under GODEBUG=fips140=only (mac).
package totp

import (
	"crypto/fips140"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"
)

const (
	// secretSize is a secret's length in bytes: the 160 bits RFC 4226
	// recommends.
	secretSize = 20
	// period is how many seconds a code's time step lasts.
	period = 30
	// digits is how many digits a code has.
	digits = 6
	// issuer is the name an authenticator app shows the factor under.
	issuer = "Massimo"
)

// encoding writes a secret as authenticator apps read it: base32 without
// padding.
var encoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// NewSecret returns a new random secret.
func NewSecret() []byte {
	secret := make([]byte, secretSize)
	// Read never returns an error: it ends the program where the system
	// gives no randomness.
	_, _ = rand.Read(secret)
	return secret
}

// Step returns the time step t falls in: the number of whole periods since
// the Unix epoch.
func Step(t time.Time) int64 { return t.Unix() / period }

// Code returns the code of secret for a time step, six digits.
func Code(secret []byte, step int64) string { return code(secret, step, digits) }

// code is Code with n digits, at most nine (RFC 4226, 5.3; RFC 6238's test
// values have eight).
func code(secret []byte, step int64, n int) string {
	var counter [8]byte
	binary.BigEndian.PutUint64(counter[:], uint64(step))
	sum := mac(secret, counter[:])
	// RFC 4226's truncation: 31 bits from where the last four bits say.
	at := sum[len(sum)-1] & 0x0f
	value := binary.BigEndian.Uint32(sum[at:]) & 0x7fffffff
	limit := uint32(1)
	for range n {
		limit *= 10
	}
	return fmt.Sprintf("%0*d", n, value%limit)
}

// mac is the HMAC-SHA-1 of message under secret, for a code alone.
//
// For a security reviewer: this is a deliberate exception to Go's strict
// FIPS 140-3 mode (GODEBUG=fips140=only), which refuses SHA-1 (AP
// SecondFactor, D76-A). A code of a second factor must be the one the
// user's authenticator app computes, and those apps compute HMAC-SHA-1,
// RFC 6238's default; many pass over a request for another hash and show
// codes that are never right. The attacks known on SHA-1 are collisions,
// which HMAC does not rest on. The function given to
// fips140.WithoutEnforcement holds the HMAC and nothing else.
func mac(secret, message []byte) []byte {
	var sum []byte
	fips140.WithoutEnforcement(func() {
		h := hmac.New(sha1.New, secret)
		h.Write(message)
		sum = h.Sum(nil)
	})
	return sum
}

// Check judges an entered code at now: six digits, with any spaces, tabs
// and line ends left out, since apps show a code in two halves. It is taken
// where it is the code of the time step of now, of the one before or of the
// one after, for clocks that differ a little, and that step is newer than
// last, the newest one a code was taken for. It returns the step the code matched, which the
// caller keeps (store.UseStep), so that no code is taken twice.
func Check(secret []byte, entered string, now time.Time, last int64) (int64, bool) {
	entered = strings.Join(strings.Fields(entered), "")
	if len(entered) != digits || strings.Trim(entered, "0123456789") != "" {
		return 0, false
	}
	current := Step(now)
	for step := current - 1; step <= current+1; step++ {
		if step > last && subtle.ConstantTimeCompare([]byte(Code(secret, step)), []byte(entered)) == 1 {
			return step, true
		}
	}
	return 0, false
}

// Groups returns the secret as a user types it into an app: in base32, in
// groups of four with a space between them.
func Groups(secret []byte) string {
	text := encoding.EncodeToString(secret)
	var groups []string
	for len(text) > 4 {
		groups = append(groups, text[:4])
		text = text[4:]
	}
	return strings.Join(append(groups, text), " ")
}

// URI returns the otpauth link that gives an authenticator app the secret
// of the user name on the server host (D68): the app shows it as Massimo,
// name@host, so that two servers stand apart there. A port of the host is
// left out, and so is an empty host.
func URI(secret []byte, name, host string) string {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]") // an IPv6 address without a port
	account := name
	if host != "" {
		account += "@" + host
	}
	// A colon ends the issuer in the label, so the account's are escaped,
	// those of an IPv6 address; PathEscape leaves them as they are.
	label := strings.ReplaceAll(url.PathEscape(account), ":", "%3A")
	return "otpauth://totp/" + issuer + ":" + label +
		"?secret=" + encoding.EncodeToString(secret) + "&issuer=" + issuer
}
