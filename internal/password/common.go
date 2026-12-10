// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package password

// The list of common passwords (AP CommonPasswords): the 10,000 seen
// most often in Have I Been Pwned's Pwned Passwords, but those known to
// be shorter than MinLength, each the first bytes of its SHA-1, sorted
// (tools/pwnedtop; third_party/pwned-passwords/). A hash hides nothing
// here: it is the form Pwned Passwords gives, not a secret. SHA-1 is
// used for this lookup also under GODEBUG=fips140=only (digest).

import (
	"bytes"
	"crypto/fips140"
	"crypto/sha1"
	_ "embed" // the list
	"sort"
	"sync/atomic"
)

// common is the list: entries of cut bytes each, strictly ascending.
//
//go:embed common.bin
var common []byte

// cut is how many bytes of a password's SHA-1 the list holds (D4-A).
const cut = 5

// commonOff says that the start turned the list off.
var commonOff atomic.Bool

// Common returns the list of common passwords as the server serves it to
// the page: the first 5 bytes of each one's SHA-1, sorted, with nothing
// between them. The caller must not change it.
func Common() []byte { return common }

// UseCommon turns the refusal of common passwords on or off for every
// check that follows. The program sets it once at its start, from
// serve's -common-passwords and MASSIMO_COMMON_PASSWORDS; it is on
// where nothing sets it.
func UseCommon(on bool) { commonOff.Store(!on) }

// CommonOn reports whether Check refuses a common password: whether the
// switch (UseCommon) leaves the list on.
func CommonOn() bool { return !commonOff.Load() }

// isCommon reports whether pw is on the list, as typed or lower-cased
// (D3-A).
func isCommon(pw string) bool {
	for _, s := range []string{pw, fold(pw)} {
		if listed(digest(s)[:cut]) {
			return true
		}
	}
	return false
}

// digest is the SHA-1 of s's bytes, for the lookup in the list alone.
//
// For a security reviewer: this is a deliberate exception to Go's strict
// FIPS 140-3 mode (GODEBUG=fips140=only), which refuses SHA-1 (AP
// SecondFactor, D80-A). The hash only matches a new password against a
// public list of common ones, built from the SHA-1 edition of Pwned
// Passwords: it holds no passwords, so it can be matched by SHA-1 alone
// (the NTLM edition is no FIPS hash either). It is no security function:
// nothing is protected, signed, derived or stored with it, and the result
// is compared and dropped. Without it the server would accept common
// passwords in that mode. The function given to fips140.WithoutEnforcement
// holds the hash call and nothing else.
func digest(s string) []byte {
	b := []byte(s)
	var sum [sha1.Size]byte
	fips140.WithoutEnforcement(func() { sum = sha1.Sum(b) })
	return sum[:]
}

// listed reports whether the list holds the entry e, of cut bytes.
func listed(e []byte) bool {
	n := len(common) / cut
	i := sort.Search(n, func(i int) bool { return bytes.Compare(common[i*cut:(i+1)*cut], e) >= 0 })
	return i < n && bytes.Equal(common[i*cut:(i+1)*cut], e)
}
