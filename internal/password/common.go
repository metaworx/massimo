// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package password

// The list of common passwords (AP CommonPasswords): the 10,000 seen
// most often in Have I Been Pwned's Pwned Passwords, but those known to
// be shorter than MinLength, each the first bytes of its SHA-1, sorted
// (tools/pwnedtop; third_party/pwned-passwords/). A hash hides nothing
// here: it is the form Pwned Passwords gives, not a secret.

import (
	"bytes"
	"crypto/sha1"
	_ "embed" // the list
	"io"
	"sort"
	"sync"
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

// CommonOn reports whether Check refuses a common password: the list
// not turned off, and SHA-1, which it is looked up by, to be had.
func CommonOn() bool { return CommonWanted() && CommonUnavailable() == nil }

// CommonWanted reports whether the switch leaves the list on, whether or
// not this process can ask it (CommonUnavailable): what the server tells
// the page, whose own check needs nothing of the server's SHA-1.
func CommonWanted() bool { return !commonOff.Load() }

// CommonUnavailable returns why the list cannot be asked, as under
// GODEBUG=fips140=only, which refuses SHA-1; nil where it can. It is
// probed once.
func CommonUnavailable() error { return sha1Probe() }

// sha1Probe hashes once and keeps the answer.
var sha1Probe = sync.OnceValue(func() error {
	_, err := digest("probe")
	return err
})

// isCommon reports whether pw is on the list, as typed or lower-cased
// (D3-A). Where its SHA-1 cannot be had, it is not.
func isCommon(pw string) bool {
	for _, s := range []string{pw, fold(pw)} {
		sum, err := digest(s)
		if err != nil {
			return false
		}
		if listed(sum[:cut]) {
			return true
		}
	}
	return false
}

// digest is the SHA-1 of s's bytes. It writes to a hash of its own,
// whose error is returned, where sha1.Sum would panic.
func digest(s string) ([]byte, error) {
	h := sha1.New()
	if _, err := io.WriteString(h, s); err != nil {
		return nil, err
	}
	return h.Sum(nil), nil
}

// listed reports whether the list holds the entry e, of cut bytes.
func listed(e []byte) bool {
	n := len(common) / cut
	i := sort.Search(n, func(i int) bool { return bytes.Compare(common[i*cut:(i+1)*cut], e) >= 0 })
	return i < n && bytes.Equal(common[i*cut:(i+1)*cut], e)
}
