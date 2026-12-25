// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The phone's signature (AP MobileApp v1.7, Block 22; D147-E, D151-D,
// D152-C, D161-C; docs/api-v1.md, "A key bound to its phone"). A kept login on a
// phone has a key pair of its own in the phone's Keystore, EC P-256, whose
// private key never leaves it; the server keeps the public key alone
// (tokens.bind_key, an SPKI in base64url) and holds no secret of the
// phone's. Every request of a bound key, or of a session made from it,
// carries
//
//	X-Massimo-Key-Proof: t=<server time>, d=<correction>, w=<window>, s=<signature>
//
// where t is the Unix time in seconds of the server's clock as the phone
// estimates it (D161-C: the phone keeps the difference between the Date
// of the server's answers and its own clock, and its own clock may be any
// amount off), d the correction it applied, its clock less the server's in
// signed seconds, optional and only logged, w the 30-second window it
// signs, the window of t less 30 s, and s the ES256 signature, DER in
// base64url, over the SHA-256 of the text keyProofText makes. Only w is
// signed, so that one signature serves its whole window: t and d are sent
// fresh with every request. The server takes its current window and the
// two before, so that a phone within 30 s of it is always taken, whatever
// moment of its reused window; a header whose t is more than 30 s off is
// refused 401 clock_off, naming the offset, before the token is read.
// Within its window a signature is taken again, by design (D152-C): no
// nonce and no record of the proofs used. Per key the server keeps the
// signature it last checked, so that a window costs one ECDSA check.
// The shared vector of internal/server/testdata/keyproof_vector.json holds
// this file's text and the app's to one signature.

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

const (
	// keyProofHeader carries the phone's signature.
	keyProofHeader = "X-Massimo-Key-Proof"
	// keyProofLabel opens the signed text; its version lets another text
	// follow beside it.
	keyProofLabel = "massimo key proof v1"
	// The purposes of a proof: request, with every request of a bound
	// key; make, the one proof sent with the key's making, so that a key
	// the server cannot check fails at once.
	keyProofRequest = "request"
	keyProofMake    = "make"
	// keyProofMakeID is the key id of a make proof: the key is not made
	// yet and has none, and no key has the id 0.
	keyProofMakeID = "0"
	// keyProofWindow is the length of a window in seconds, and
	// keyProofTolerance how far the phone's estimate of the server's time
	// may lie from the server's (D161-C, owner, 2026-12-09).
	keyProofWindow    = 30
	keyProofTolerance = 30
	// keyProofMaxLen bounds the header read.
	keyProofMaxLen = 512
	// keyRefusedEvery is how seldom a key's row is written for its
	// refusals.
	keyRefusedEvery = time.Minute
)

// keyProof is the header of a request, read.
type keyProof struct {
	t, w int64
	d    int64 // the phone's correction, signed; unsigned text, only logged
	hasD bool
	sig  []byte
}

// arrivedKey holds in a request's context when it arrived.
type arrivedKey struct{}

// proofTime is the time the request's signature is judged at: its arrival,
// so that the admission asked again once a slow body is read does not
// refuse the phone clock_off.
func (s *Server) proofTime(ctx context.Context) time.Time {
	if at, ok := ctx.Value(arrivedKey{}).(time.Time); ok {
		return at
	}
	return s.proofNow()
}

// proofNow is the time of the phone's signatures: Options.proofClock's,
// else the real one.
func (s *Server) proofNow() time.Time {
	if s.opts.proofClock != nil {
		return s.opts.proofClock()
	}
	return time.Now()
}

// readKeyProof reads the header of r: present says it is there, p nil
// where it does not read (more than once, or see parseKeyProof). A header
// that does not read is no proof and never a clock's offset.
func readKeyProof(r *http.Request) (p *keyProof, present bool) {
	vals := r.Header.Values(keyProofHeader)
	if len(vals) == 0 {
		return nil, false
	}
	if len(vals) > 1 {
		return nil, true
	}
	return parseKeyProof(vals[0]), true
}

// plainNumber reads a number as the phone writes it: digits alone, no
// sign, no leading zero, which a decimal text has one way to write.
func plainNumber(v string) (int64, error) {
	if v == "" || len(v) > 1 && v[0] == '0' || strings.Trim(v, "0123456789") != "" {
		return 0, strconv.ErrSyntax
	}
	return strconv.ParseInt(v, 10, 64)
}

// signedNumber is plainNumber with an optional minus sign, which the
// phone's correction d may carry; "-0" is no number.
func signedNumber(v string) (int64, error) {
	if neg := strings.HasPrefix(v, "-"); neg {
		n, err := plainNumber(v[1:])
		if err != nil || n == 0 {
			return 0, strconv.ErrSyntax
		}
		return -n, nil
	}
	return plainNumber(v)
}

// parseKeyProof reads a proof in the header's form, t=<time>, d=<correction>,
// w=<window>, s=<signature>, which the body's bind_proof takes too; d may
// be left out. nil where it does not read: too long, a field missing,
// repeated or unknown, a number with a plus sign or a leading zero (d alone
// may be negative), or a signature that is not base64url.
func parseKeyProof(value string) *keyProof {
	if len(value) > keyProofMaxLen {
		return nil
	}
	var got keyProof
	seen := map[string]bool{}
	for _, field := range strings.Split(value, ",") {
		name, value, ok := strings.Cut(strings.TrimSpace(field), "=")
		if !ok || seen[name] {
			return nil
		}
		seen[name] = true
		var err error
		switch name {
		case "t":
			got.t, err = plainNumber(value)
		case "w":
			got.w, err = plainNumber(value)
		case "d":
			got.d, err = signedNumber(value)
			got.hasD = true
		case "s":
			got.sig, err = base64.RawURLEncoding.DecodeString(strings.TrimRight(value, "="))
		default:
			return nil
		}
		if err != nil {
			return nil
		}
	}
	if !seen["t"] || !seen["w"] || !seen["s"] || len(got.sig) == 0 {
		return nil
	}
	return &got
}

// keyProofText is the text the phone signs: the label, the purpose, the
// window and the key's id, each followed by a line feed but the last
// (D151-D; the time is out of it since D161-C, for one signature serves
// its whole window).
func keyProofText(purpose string, window int64, keyID string) []byte {
	return []byte(keyProofLabel + "\n" + purpose + "\n" + strconv.FormatInt(window, 10) + "\n" + keyID)
}

// keyProofValid checks sig, a signature in DER, over the SHA-256 of the
// text of a proof of purpose for keyID.
func keyProofValid(pub *ecdsa.PublicKey, purpose string, p *keyProof, keyID string) bool {
	sum := sha256.Sum256(keyProofText(purpose, p.w, keyID))
	return ecdsa.VerifyASN1(pub, sum[:], p.sig)
}

// keyProofWindowOK says whether w is the server's window at now or one of
// the two before: a phone within the tolerance signs the window of its
// estimate less the tolerance, and reuses it for the length of a window, so
// a signature lives 90 s at most (D152-C, D161-C).
func keyProofWindowOK(w int64, now time.Time) bool {
	cur := now.Unix() / keyProofWindow
	return w >= cur-2 && w <= cur
}

// parseBindKey reads a bind_key, a public key as an SPKI in base64url,
// padded or not: P-256 alone. canonical is the key as the store keeps it,
// the SPKI the key marshals to, unpadded.
func parseBindKey(text string) (pub *ecdsa.PublicKey, canonical string, ok bool) {
	der, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(strings.TrimSpace(text), "="))
	if err != nil {
		return nil, "", false
	}
	k, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, "", false
	}
	pub, isEC := k.(*ecdsa.PublicKey)
	if !isEC || pub.Curve != elliptic.P256() {
		return nil, "", false
	}
	out, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return nil, "", false
	}
	return pub, base64.RawURLEncoding.EncodeToString(out), true
}

// checkedProof is what keyProofs keeps of a key: the public key as the row
// holds it, parsed, and the last proof that passed.
type checkedProof struct {
	bind string
	pub  *ecdsa.PublicKey
	w    int64
	sig  string
}

// keyProofs checks the requests of bound keys and keeps, per key, the
// window last checked and its signature in memory, at most maxTracked
// keys.
type keyProofs struct {
	mu   sync.Mutex
	last map[int64]checkedProof
	// verifies counts the signatures checked by ECDSA, which the tests
	// read to see that a window costs one.
	verifies atomic.Int64
}

// ok says whether p is a good proof of purpose request for the key keyID,
// whose public key the row holds as bind: of the server's current window
// or one of the two before at now, and signed by that key. A proof equal to the
// one last checked for the key is taken without another check.
func (c *keyProofs) ok(keyID int64, bind string, p *keyProof, now time.Time) bool {
	if p == nil || bind == "" || !keyProofWindowOK(p.w, now) {
		return false
	}
	sig := string(p.sig)
	c.mu.Lock()
	prev, had := c.last[keyID]
	c.mu.Unlock()
	if had && prev.bind == bind && prev.w == p.w && subtle.ConstantTimeCompare([]byte(prev.sig), []byte(sig)) == 1 {
		return true
	}
	pub := prev.pub
	if !had || prev.bind != bind {
		var good bool
		if pub, _, good = parseBindKey(bind); !good {
			return false
		}
	}
	c.verifies.Add(1)
	if !keyProofValid(pub, keyProofRequest, p, strconv.FormatInt(keyID, 10)) {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.last == nil {
		c.last = map[int64]checkedProof{}
	}
	if _, held := c.last[keyID]; !held && len(c.last) >= maxTracked {
		cur := now.Unix() / keyProofWindow
		for id, e := range c.last {
			if e.w < cur-2 {
				delete(c.last, id)
			}
		}
		if len(c.last) >= maxTracked {
			return true // good, but not kept
		}
	}
	c.last[keyID] = checkedProof{bind: bind, pub: pub, w: p.w, sig: sig}
	return true
}

// keyIDOf is the key a token's proof is of: its own for an API key, the
// key a session was made from for a session.
func keyIDOf(tok store.Token) int64 {
	if tok.ParentID != 0 {
		return tok.ParentID
	}
	return tok.ID
}

// proofClockOff is the refusal of a header whose time t lies more than 30 s from
// the server's now, 401 clock_off naming the offset in seconds, t less the
// server's time, so positive where the phone estimates the server's time
// ahead of it, and what is left after the phone's own correction; nil for
// one within; a header that did not read has no time to refuse. The times
// are compared without subtracting them, so that none can overflow (a time
// read has no sign).
func proofClockOff(p *keyProof, now time.Time) error {
	if p == nil {
		return nil
	}
	at := now.Unix()
	if p.t <= at+keyProofTolerance && p.t >= at-keyProofTolerance {
		return nil
	}
	return refuse(http.StatusUnauthorized, codeClockOff, p.t-at)
}

// keyRefusals throttles what a key's refusals write: at most one row and
// one Warn line per key and minute (keyRefusedEvery), the minute counted
// from a write that succeeded, and one write at a time per key.
type keyRefusals struct {
	mu   sync.Mutex
	at   map[int64]time.Time // the last write that succeeded
	busy map[int64]bool      // a write running
}

// due says whether the key's refusal at now is to be told (the Warn line
// and the row), and claims the write: done follows it.
func (k *keyRefusals) due(keyID int64, now time.Time) bool {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.busy[keyID] {
		return false
	}
	if last, ok := k.at[keyID]; ok && now.Sub(last) < keyRefusedEvery {
		return false
	}
	if k.at == nil {
		k.at, k.busy = map[int64]time.Time{}, map[int64]bool{}
	}
	if len(k.at) >= maxTracked {
		for id, t := range k.at {
			if now.Sub(t) >= keyRefusedEvery {
				delete(k.at, id)
			}
		}
	}
	k.busy[keyID] = true
	return true
}

// done ends the write due claimed: a write that succeeded starts the
// key's minute, one that failed leaves the next refusal to try again.
func (k *keyRefusals) done(keyID int64, now time.Time, ok bool) {
	k.mu.Lock()
	defer k.mu.Unlock()
	delete(k.busy, keyID)
	if ok && len(k.at) < maxTracked {
		k.at[keyID] = now
	}
}
