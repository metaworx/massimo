// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// testPhone is a phone for a test: a key pair made for the test alone, in
// memory, the way the app's Keystore makes one, and what it signs.
type testPhone struct {
	t    *testing.T
	priv *ecdsa.PrivateKey
	spki string // the public key as bind_key carries it
}

func newTestPhone(t *testing.T) *testPhone {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	return &testPhone{t: t, priv: priv, spki: base64.RawURLEncoding.EncodeToString(der)}
}

// header is the phone's X-Massimo-Key-Proof for a proof of purpose for
// the key id keyID, sent at the time at, which is the phone's estimate of the
// server's (D161-C), in the window w: the phone's own, the one of that time
// less 30 s, where w is negative. d is the correction it names, 0 here.
func (p *testPhone) header(purpose, keyID string, at time.Time, w int64) string {
	p.t.Helper()
	t := at.Unix()
	if w < 0 {
		w = (t - keyProofTolerance) / keyProofWindow
	}
	sum := sha256.Sum256(keyProofText(purpose, w, keyID))
	sig, err := ecdsa.SignASN1(rand.Reader, p.priv, sum[:])
	if err != nil {
		p.t.Fatal(err)
	}
	return "t=" + strconv.FormatInt(t, 10) + ", d=0, w=" + strconv.FormatInt(w, 10) + ", s=" + base64.RawURLEncoding.EncodeToString(sig)
}

// now is the proof of a request at the phone's time at, in its own window.
func (p *testPhone) request(keyID int64, at time.Time) string {
	return p.header(keyProofRequest, strconv.FormatInt(keyID, 10), at, -1)
}

// proofHeaders is the headers of a request that carries a proof.
func proofHeaders(h string) map[string]string { return map[string]string{keyProofHeader: h} }

// boundKey makes an API key of the user id bound to the phone, and
// returns it with its secret.
func boundKey(t *testing.T, st *store.Store, userID int64, label string, ph *testPhone) (store.Token, string) {
	t.Helper()
	_, canonical, ok := parseBindKey(ph.spki)
	if !ok {
		t.Fatal("the test phone's key does not read")
	}
	tok, secret, err := st.AddKey(t.Context(), userID, store.KeyOptions{Label: label, BindKey: canonical})
	if err != nil {
		t.Fatal(err)
	}
	return tok, secret
}

// keyProofVector is testdata/keyproof_vector.json, read by this test and
// by the app's KeyProofTest.
type keyProofVector struct {
	PublicKey string `json:"public_key"`
	Cases     []struct {
		Purpose   string `json:"purpose"`
		Window    int64  `json:"window"`
		Time      int64  `json:"time"`
		Offset    int64  `json:"correction"`
		KeyID     string `json:"key_id"`
		Text      string `json:"text"`
		TextHex   string `json:"text_hex"`
		Signature string `json:"signature"`
		Header    string `json:"header"`
	} `json:"cases"`
}

// The shared vector (AP MobileApp v1.7, Block 22, D151-D): a public key,
// the exact bytes of the text each proof signs and one valid signature of
// each, no private key. The text is the one keyProofText makes, the
// header reads, the signature checks against the key, a change of the
// purpose, the key id or the window fails it, and a change of the time or
// the correction, which the signature does not cover, does not (D161-C).
func TestKeyProofVector(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile("testdata/keyproof_vector.json")
	if err != nil {
		t.Fatal(err)
	}
	var v keyProofVector
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	pub, canonical, ok := parseBindKey(v.PublicKey)
	if !ok || canonical != v.PublicKey {
		t.Fatalf("the vector's public key: ok %v, canonical %q, want %q", ok, canonical, v.PublicKey)
	}
	if len(v.Cases) < 2 {
		t.Fatalf("the vector holds %d cases, want one of each purpose", len(v.Cases))
	}
	purposes := map[string]bool{}
	for _, c := range v.Cases {
		purposes[c.Purpose] = true
		text := keyProofText(c.Purpose, c.Window, c.KeyID)
		if string(text) != c.Text || hex.EncodeToString(text) != c.TextHex {
			t.Errorf("%s: the text is %q, the vector's %q", c.Purpose, text, c.Text)
		}
		if c.Window != (c.Time-keyProofTolerance)/keyProofWindow {
			t.Errorf("%s: window %d is not the time less 30 s over 30", c.Purpose, c.Window)
		}
		h := http.Header{keyProofHeader: {c.Header}}
		got, present := readKeyProof(&http.Request{Header: h})
		if !present || got == nil || got.t != c.Time || !got.hasD || got.d != c.Offset || got.w != c.Window || base64.RawURLEncoding.EncodeToString(got.sig) != c.Signature {
			t.Fatalf("%s: the header %q reads as %+v", c.Purpose, c.Header, got)
		}
		if !keyProofValid(pub, c.Purpose, got, c.KeyID) {
			t.Errorf("%s: the vector's signature does not check", c.Purpose)
		}
		for what, bad := range map[string]func(*keyProof, string, string) (*keyProof, string, string){
			"another purpose": func(p *keyProof, purpose, id string) (*keyProof, string, string) {
				return p, map[string]string{keyProofRequest: keyProofMake, keyProofMake: keyProofRequest}[purpose], id
			},
			"another key id": func(p *keyProof, purpose, id string) (*keyProof, string, string) { return p, purpose, id + "1" },
			"another window": func(p *keyProof, purpose, id string) (*keyProof, string, string) {
				q := *p
				q.w++
				return &q, purpose, id
			},
		} {
			p, purpose, id := bad(got, c.Purpose, c.KeyID)
			if keyProofValid(pub, purpose, p, id) {
				t.Errorf("%s with %s: the signature checks", c.Purpose, what)
			}
		}
	}
	edges := map[int64]bool{}
	for _, c := range v.Cases {
		edges[(c.Time-keyProofTolerance)%keyProofWindow] = true
		// The time and the correction are not signed.
		q := keyProof{t: c.Time + 7, d: c.Offset - 3, w: c.Window, sig: mustDecode(t, c.Signature)}
		if !keyProofValid(pub, c.Purpose, &q, c.KeyID) {
			t.Errorf("%s: the signature depends on the time or the correction", c.Purpose)
		}
	}
	if !edges[0] || !edges[keyProofWindow-1] {
		t.Errorf("the vector's times lie at %v in their windows, want the first and the last second (0 and 29)", edges)
	}
	if !purposes[keyProofRequest] || !purposes[keyProofMake] {
		t.Errorf("the vector's purposes %v, want request and make", purposes)
	}
	if strings.Contains(string(b), "PRIVATE") || strings.Contains(string(b), "\"d\"") {
		t.Error("the vector holds a private key")
	}
}

// mustDecode reads a signature of the vector.
func mustDecode(t *testing.T, s string) []byte {
	t.Helper()
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// The header reads only as t, w and s, and d if it is there, each once; anything else is no
// proof, and a header that is not there is absent.
func TestKeyProofHeader(t *testing.T) {
	t.Parallel()
	sig := base64.RawURLEncoding.EncodeToString([]byte("a signature"))
	read := func(values ...string) (*keyProof, bool) {
		r := httptest.NewRequest("GET", "/", nil)
		for _, v := range values {
			r.Header.Add(keyProofHeader, v)
		}
		return readKeyProof(r)
	}
	if p, present := read(); p != nil || present {
		t.Errorf("no header: %+v %v, want absent", p, present)
	}
	good := "t=1797000000, d=-4, w=59899999, s=" + sig
	if p, present := read(good); !present || p == nil || p.t != 1797000000 || p.w != 59899999 || p.d != -4 || string(p.sig) != "a signature" {
		t.Errorf("a good header: %+v %v", p, present)
	}
	if p, present := read("s=" + sig + ",w=59899999,t=1797000000"); !present || p == nil || p.hasD {
		t.Errorf("fields in another order, without spaces, no correction: %+v %v", p, present)
	}
	for d, want := range map[string]int64{"0": 0, "-3": -3, "12": 12, "-86400": -86400} {
		if p, _ := read("t=1797000000, d=" + d + ", w=59899999, s=" + sig); p == nil || !p.hasD || p.d != want {
			t.Errorf("the correction %s: %+v", d, p)
		}
	}
	for what, h := range map[string][]string{
		"a field missing":                   {"t=1797000000, s=" + sig},
		"a field twice":                     {"t=1, t=2, w=3, s=" + sig},
		"an unknown field":                  {"t=1, w=3, s=" + sig + ", x=1"},
		"no equals sign":                    {"t=1, w=3, " + sig},
		"a time that is not":                {"t=now, w=3, s=" + sig},
		"a signature that is not base64url": {"t=1, w=3, s=***"},
		"an empty signature":                {"t=1, w=3, s="},
		"a signed time":                     {"t=+1, w=3, s=" + sig},
		"a negative time":                   {"t=-1, w=3, s=" + sig},
		"a time with a leading zero":        {"t=01, w=3, s=" + sig},
		"a window with a leading zero":      {"t=1, w=03, s=" + sig},
		"a time of too many digits":         {"t=99999999999999999999, w=3, s=" + sig},
		"a correction with a plus sign":     {"t=1, d=+1, w=3, s=" + sig},
		"a correction with a leading zero":  {"t=1, d=01, w=3, s=" + sig},
		"a correction of minus zero":        {"t=1, d=-0, w=3, s=" + sig},
		"a correction that is not":          {"t=1, d=x, w=3, s=" + sig},
		"a correction twice":                {"t=1, d=1, d=2, w=3, s=" + sig},
		"two header lines":                  {good, good},
		"a header too long":                 {"t=1, w=3, s=" + strings.Repeat("A", keyProofMaxLen)},
	} {
		if p, present := read(h...); p != nil || !present {
			t.Errorf("%s: %+v %v, want present and not read", what, p, present)
		}
	}
}

// A bind_key is an EC P-256 public key as an SPKI in base64url and
// nothing else.
func TestParseBindKey(t *testing.T) {
	t.Parallel()
	ph := newTestPhone(t)
	if _, canonical, ok := parseBindKey(ph.spki); !ok || canonical != ph.spki {
		t.Errorf("a P-256 key: %q %v", canonical, ok)
	}
	if _, canonical, ok := parseBindKey(ph.spki + "=="); !ok || canonical != ph.spki {
		t.Errorf("the same padded: %q %v", canonical, ok)
	}
	p384, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, _ := x509.MarshalPKIXPublicKey(&p384.PublicKey)
	for what, text := range map[string]string{
		"empty":            "",
		"not base64url":    "***",
		"not an SPKI":      base64.RawURLEncoding.EncodeToString([]byte("not a key")),
		"P-384":            base64.RawURLEncoding.EncodeToString(der),
		"trailing garbage": ph.spki + "AAAA",
	} {
		if _, _, ok := parseBindKey(text); ok {
			t.Errorf("%s read as a bind_key", what)
		}
	}
}

// The windows (D152-C, D161-C): the server's current one and the two
// before are taken, an older and a later one refused; a phone whose
// estimate of the server's time is within 30 s of it, signing the window of
// the estimate less 30 s and reusing the signature the whole of that
// window, is taken at every moment; one 31 s off never; another key's
// signature is refused; and the key's last signature is kept, so that a
// window costs one ECDSA check.
func TestKeyProofWindows(t *testing.T) {
	t.Parallel()
	ph := newTestPhone(t)
	_, bind, _ := parseBindKey(ph.spki)
	const id = 7
	server := time.Unix(1797000010, 0)
	cur := server.Unix() / keyProofWindow
	read := func(h string) *keyProof {
		p, _ := readKeyProof(&http.Request{Header: http.Header{keyProofHeader: {h}}})
		if p == nil {
			t.Fatalf("the header %q does not read", h)
		}
		return p
	}
	var c keyProofs
	for _, w := range []struct {
		what string
		at   int64
		ok   bool
	}{
		{"the current window", cur, true},
		{"the window before", cur - 1, true},
		{"two windows before", cur - 2, true},
		{"an older window", cur - 3, false},
		{"a later window", cur + 1, false},
	} {
		if got := c.ok(id, bind, read(ph.header(keyProofRequest, strconv.Itoa(id), server, w.at)), server); got != w.ok {
			t.Errorf("%s: %v, want %v", w.what, got, w.ok)
		}
	}
	if c.ok(id, bind, nil, server) {
		t.Error("no header taken")
	}
	// The same signature for another key id, or the make purpose, fails.
	if c.ok(id, bind, read(ph.header(keyProofRequest, "8", server, -1)), server) {
		t.Error("a signature of another key id taken")
	}
	if c.ok(id, bind, read(ph.header(keyProofMake, strconv.Itoa(id), server, -1)), server) {
		t.Error("a signature of the make purpose taken for a request")
	}
	// Another phone's signature.
	other := newTestPhone(t)
	if c.ok(id, bind, read(other.header(keyProofRequest, strconv.Itoa(id), server, -1)), server) {
		t.Error("another key's signature taken")
	}

	// A phone within 30 s of the server is always taken, whatever the
	// server's second in its window: its window is that of its estimate
	// less 30 s, and every moment a signature is reused is a server
	// second with some offset in [-30, 30] to the estimate. One 31 s off
	// is a clock's offset, and at the worst moment a window's too.
	worst := map[int64]bool{}
	for base := int64(1797000000); base < 1797000000+3*keyProofWindow; base++ {
		now := time.Unix(base, 0)
		for off := int64(-keyProofTolerance); off <= keyProofTolerance; off++ {
			p := read(ph.request(id, now.Add(time.Duration(off)*time.Second)))
			if !keyProofWindowOK(p.w, now) {
				t.Fatalf("a phone %d s off the server at %d: window %d refused", off, base, p.w)
			}
			if err := proofClockOff(p, now); err != nil {
				t.Fatalf("a phone %d s off the server: %v", off, err)
			}
		}
		for _, off := range []int64{-keyProofTolerance - 1, keyProofTolerance + 1, 180, -180} {
			p := read(ph.request(id, now.Add(time.Duration(off)*time.Second)))
			if err := proofClockOff(p, now); err == nil {
				t.Fatalf("a phone %d s off the server taken", off)
			}
			if !keyProofWindowOK(p.w, now) {
				worst[off] = true
			}
		}
	}
	for _, off := range []int64{-keyProofTolerance - 1, keyProofTolerance + 1} {
		if !worst[off] {
			t.Errorf("a phone %d s off the server: its window never refused, though at some moment it must be", off)
		}
	}

	// The cache: one check per key and window, a repeat costs none.
	var k keyProofs
	h := read(ph.request(id, server))
	for range 5 {
		if !k.ok(id, bind, h, server) {
			t.Fatal("a good proof refused")
		}
	}
	if n := k.verifies.Load(); n != 1 {
		t.Errorf("five requests in a window: %d ECDSA checks, want 1", n)
	}
	// Taken from the cache only for the windows the server still takes.
	if !k.ok(id, bind, h, server.Add(keyProofWindow*time.Second)) {
		t.Error("a cached proof refused a window later")
	}
	if k.ok(id, bind, h, server.Add(2*keyProofWindow*time.Second)) {
		t.Error("a cached proof taken two windows later")
	}
	// A signature made again is another signature: checked, and kept in turn.
	later := read(ph.request(id, server.Add(2*time.Second)))
	if !k.ok(id, bind, later, server) || k.verifies.Load() != 2 {
		t.Errorf("a signature made again: %d checks, want 2", k.verifies.Load())
	}
	// A cached signature for a row that holds another public key is no
	// answer: the key was made again under the id.
	if k.ok(id, other.spki, later, server) {
		t.Error("a cached proof taken for another public key")
	}
	// A cached key does not stand in for another key's id.
	if k.ok(id+1, bind, later, server) {
		t.Error("a proof of one key taken for another")
	}
}

// proofAt is the time of the server's clock in the tests that sign (Options.
// proofClock): the 10th second of a 30-s window, so that no test depends
// on the wall clock, nor on a window ticking over.
var proofAt = time.Date(2026, 12, 10, 12, 0, 10, 0, time.UTC)

// withProofClock stands the server's proof clock at proofAt.
func withProofClock(o *Options) { o.proofClock = func() time.Time { return proofAt } }

// keyRefusalRow waits for the row of the key to carry a refusal, which the
// server writes off the request, and returns the row.
func keyRefusalRow(t *testing.T, st *store.Store, id int64) store.Token {
	t.Helper()
	var row store.Token
	testkit.Eventually(t, "the key's row takes the refusal", func() bool {
		var err error
		row, _, err = st.Token(t.Context(), id)
		return err == nil && row.RefusedFrom != ""
	})
	return row
}

// A key's row and Warn line are written for a refusal at most once a
// minute, the minute counted from a write that succeeded, one write at a
// time.
func TestKeyRefusalsThrottle(t *testing.T) {
	t.Parallel()
	var k keyRefusals
	t0 := time.Unix(1797000000, 0)
	if !k.due(1, t0) {
		t.Fatal("key 1: the first refusal not told")
	}
	if k.due(1, t0) {
		t.Error("key 1: a second refusal told while the write runs")
	}
	k.done(1, t0, false)
	if !k.due(1, t0.Add(time.Second)) {
		t.Error("key 1: a refusal after a write that failed not told")
	}
	k.done(1, t0.Add(time.Second), true)
	if k.due(1, t0.Add(59*time.Second)) {
		t.Error("key 1: told within the minute of a write")
	}
	if !k.due(1, t0.Add(time.Second+time.Minute)) {
		t.Error("key 1: not told at the minute's end")
	}
	if !k.due(2, t0.Add(10*time.Second)) {
		t.Error("another key's first refusal not told")
	}
}

// A bound key, and the session made from it, answer only with the phone's
// signature (AP MobileApp v1.7, Block 22; D147-E, D150-F, D152-C): without
// the header, with another phone's, of an older or a later window, they
// are 401 token_wrong, counted toward no lockout, and the key's row takes
// the address and the time; a header whose time is more than 30 s off is
// 401 clock_off, naming the signed offset, for a bound key, a key that is
// none and a token nobody holds alike, counted toward no lockout; a key
// without bind_key goes on as before, a header or none; and one signature
// per window costs one check. The server's clock stands (proofAt).
func TestKeyProofRequests(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	opts.AuthFailures = 3
	withProofClock(&opts)
	r := startServer(t, quiet(), withOptions(opts))
	ts, st := r.ts, opts.Store
	ctx := t.Context()
	anna, err := st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleOperator}, "pw", 0)
	if err != nil {
		t.Fatal(err)
	}
	ph, thief := newTestPhone(t), newTestPhone(t)
	key, secret := boundKey(t, st, anna.ID, "phone", ph)
	_, plain, err := st.AddKey(ctx, anna.ID, store.KeyOptions{Label: "script"})
	if err != nil {
		t.Fatal(err)
	}
	now := proofAt
	me := func(what, bearer string, h string, want int, wantCode string) {
		t.Helper()
		var headers map[string]string
		if h != "" {
			headers = proofHeaders(h)
		}
		resp, text := callWith(t, ts, "GET", "/api/v1/me", bearer, "", headers)
		if resp.StatusCode != want || answerCode(text) != wantCode {
			t.Errorf("%s: %d %s, want %d %q", what, resp.StatusCode, text, want, wantCode)
		}
	}
	id := strconv.FormatInt(key.ID, 10)

	me("the key with the phone's signature", secret, ph.request(key.ID, now), 200, "")
	checks := r.s.keyProofs.verifies.Load()
	// A signature made afresh is checked each time; the one signature a
	// window repeated is checked once.
	for range 4 {
		me("the key with a signature made afresh", secret, ph.request(key.ID, now), 200, "")
	}
	same := ph.request(key.ID, now)
	for range 4 {
		me("the key with one signature, repeated", secret, same, 200, "")
	}
	if got := r.s.keyProofs.verifies.Load() - checks; got != 4+1 {
		t.Errorf("ECDSA checks over eight requests: %d, want 5", got)
	}
	if row, _, err := st.Token(ctx, key.ID); err != nil || row.RefusedFrom != "" || !row.RefusedAt.IsZero() {
		t.Errorf("the key's row after only good requests: %+v %v", row, err)
	}

	// Refused without a good signature: 401 token_wrong, uncounted (the
	// limit is 3), the key's row written.
	for range 5 {
		me("no header", secret, "", 401, "token_wrong")
	}
	if row := keyRefusalRow(t, st, key.ID); row.RefusedFrom != "127.0.0.1" || row.RefusedAt.IsZero() {
		t.Errorf("the key's row after a refusal: from %q at %v, want 127.0.0.1 and a time", row.RefusedFrom, row.RefusedAt)
	}
	me("the thief's signature", secret, thief.request(key.ID, now), 401, "token_wrong")
	me("the signature of another key id", secret, ph.request(key.ID+1, now), 401, "token_wrong")
	me("the make proof as a request's", secret, ph.header(keyProofMake, id, now, -1), 401, "token_wrong")
	cur := now.Unix() / keyProofWindow
	me("the window before", secret, ph.header(keyProofRequest, id, now, cur-1), 200, "")
	me("two windows before", secret, ph.header(keyProofRequest, id, now, cur-2), 200, "")
	me("an older window", secret, ph.header(keyProofRequest, id, now, cur-3), 401, "token_wrong")
	me("a later window", secret, ph.header(keyProofRequest, id, now, cur+1), 401, "token_wrong")
	me("a header that does not read", secret, "t=1, w=2", 401, "token_wrong")
	me("the key after all of it: none counted as a guess", secret, ph.request(key.ID, now), 200, "")

	// Its session is bound to the same key.
	session := keySession(t, st, key.ID)
	me("the session without the header", session, "", 401, "token_wrong")
	me("the session with the thief's signature", session, thief.request(key.ID, now), 401, "token_wrong")
	me("the session with the phone's signature", session, ph.request(key.ID, now), 200, "")

	// POST /api/v1/login/key from the bound key is the same check.
	headers := func(h string) map[string]string {
		if h == "" {
			return nil
		}
		return proofHeaders(h)
	}
	if resp, text := callWith(t, ts, "POST", "/api/v1/login/key", secret, "", headers("")); resp.StatusCode != 401 || answerCode(text) != "token_wrong" {
		t.Errorf("the login with the key without the header: %d %s", resp.StatusCode, text)
	}
	resp, text := callWith(t, ts, "POST", "/api/v1/login/key", secret, "", headers(ph.request(key.ID, now)))
	var made struct {
		Token string `json:"token"`
	}
	json.Unmarshal([]byte(text), &made)
	if resp.StatusCode != 200 || made.Token == "" {
		t.Fatalf("the login with the key and the phone's signature: %d %s", resp.StatusCode, text)
	}
	me("the new session without the header", made.Token, "", 401, "token_wrong")
	me("the new session with it", made.Token, ph.request(key.ID, now), 200, "")

	// The clock: more than 30 s off is 401 clock_off, the offset named
	// with its sign, before the token is read.
	ahead := now.Add(3 * time.Minute)
	for what, bearer := range map[string]string{"the bound key": secret, "a key that is none": plain, "a token nobody holds": "0123456789abcdef", "a settings key": "secret"} {
		for range 4 {
			resp, text := callWith(t, ts, "GET", "/api/v1/me", bearer, "", proofHeaders(ph.request(key.ID, ahead)))
			ans := answerRefusal(text)
			if resp.StatusCode != 401 || ans.Code != "clock_off" || string(ans.Params) != `{"offset":180}` {
				t.Errorf("%s with a phone 3 minutes ahead: %d %s, want 401 clock_off naming 180", what, resp.StatusCode, text)
			}
		}
	}
	resp, text = callWith(t, ts, "GET", "/api/v1/me", secret, "", proofHeaders(ph.request(key.ID, now.Add(-time.Hour))))
	if got := answerRefusal(text); resp.StatusCode != 401 || got.Code != "clock_off" || string(got.Params) != `{"offset":-3600}` {
		t.Errorf("a phone an hour behind: %d %s, want 401 clock_off naming -3600", resp.StatusCode, text)
	}
	// 30 s off is within, 31 s is not.
	me("a phone 30 s ahead", secret, ph.request(key.ID, now.Add(30*time.Second)), 200, "")
	me("a phone 30 s behind", secret, ph.request(key.ID, now.Add(-30*time.Second)), 200, "")
	me("a phone 31 s ahead", secret, ph.request(key.ID, now.Add(31*time.Second)), 401, "clock_off")
	me("a phone 31 s behind", secret, ph.request(key.ID, now.Add(-31*time.Second)), 401, "clock_off")
	me("the settings key after the clock's refusals: none counted as a guess", "secret", "", 200, "")
	me("the bound key after them", secret, ph.request(key.ID, now), 200, "")

	// A key that is no phone's goes on as before, a header or none.
	me("a key without bind_key", plain, "", 200, "")
	me("a key without bind_key, a header that fits no key", plain, ph.request(key.ID, now), 200, "")
	me("a key without bind_key, a header that does not read", plain, "garbage", 200, "")
	// An unknown token is a guess, with or without a header in time.
	me("an unknown token", "0123456789abcdef", ph.request(key.ID, now), 401, "token_wrong")
}

// A stream of a bound key (AP MobileApp v1.7, Block 22; D147-E): the ticket
// is taken by a request that carries the phone's signature, and without it
// the request is 401; the ticket, single-use and good for a minute, opens
// the stream without any header, as the page opens it, and a second
// redeem is refused; the deprecated ?token= of a bound key, which sends no
// header, is refused.
func TestKeyProofStream(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	withProofClock(&opts)
	r := startServer(t, quiet(), withOptions(opts))
	ts, st := r.ts, opts.Store
	anna, err := st.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleOperator}, "pw", 0)
	if err != nil {
		t.Fatal(err)
	}
	ph := newTestPhone(t)
	key, secret := boundKey(t, st, anna.ID, "phone", ph)
	session := keySession(t, st, key.ID)
	ticketPath := "/api/v1/cubes/KEQ0000100/events/ticket"
	redeem := map[string]string{"Authorization": ""}
	for what, bearer := range map[string]string{"the key": secret, "its session": session} {
		if resp, text := callWith(t, ts, "POST", ticketPath, bearer, "", nil); resp.StatusCode != 401 || answerCode(text) != "token_wrong" {
			t.Errorf("a ticket of %s without the header: %d %s", what, resp.StatusCode, text)
		}
		ticket := ticketForWith(t, ts, bearer, "KEQ0000100", proofHeaders(ph.request(key.ID, proofAt)))
		openTicketStream(t, ts, ticket)
		if resp, _ := callWith(t, ts, "GET", "/api/v1/cubes/KEQ0000100/events?ticket="+ticket, "", "", redeem); resp.StatusCode != 401 {
			t.Errorf("the ticket of %s redeemed twice: %d, want 401", what, resp.StatusCode)
		}
	}
	for what, token := range map[string]string{"the key": secret, "its session": session} {
		if resp, text := callWith(t, ts, "GET", "/api/v1/cubes/KEQ0000100/events?token="+token, "", "", redeem); resp.StatusCode != 401 || answerCode(text) != "token_wrong" {
			t.Errorf("?token= of %s without the header: %d %s", what, resp.StatusCode, text)
		}
	}
}

// Every answer carries the server's Date, the refusals included, since the
// phone keeps the difference between it and its own clock and signs the
// window of the server's time (D161-C): the 401s of a bound key, clock_off
// among them, and a good answer, each with a Date that reads and lies near
// the real time.
func TestKeyProofDate(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	withProofClock(&opts)
	r := startServer(t, quiet(), withOptions(opts))
	ts, st := r.ts, opts.Store
	anna, err := st.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleOperator}, "pw", 0)
	if err != nil {
		t.Fatal(err)
	}
	ph := newTestPhone(t)
	key, secret := boundKey(t, st, anna.ID, "phone", ph)
	for what, c := range map[string]struct {
		h    map[string]string
		want int
		code string
	}{
		"token_wrong": {nil, 401, "token_wrong"},
		"clock_off":   {proofHeaders(ph.request(key.ID, proofAt.Add(time.Hour))), 401, "clock_off"},
		"good":        {proofHeaders(ph.request(key.ID, proofAt)), 200, ""},
	} {
		before := time.Now().Add(-2 * time.Second)
		resp, text := callWith(t, ts, "GET", "/api/v1/me", secret, "", c.h)
		if resp.StatusCode != c.want || answerCode(text) != c.code {
			t.Errorf("%s: %d %s, want %d %q", what, resp.StatusCode, text, c.want, c.code)
		}
		date, err := http.ParseTime(resp.Header.Get("Date"))
		if err != nil {
			t.Errorf("%s: Date %q does not read: %v", what, resp.Header.Get("Date"), err)
			continue
		}
		if date.Before(before) || date.After(time.Now().Add(2*time.Second)) {
			t.Errorf("%s: Date %v is not the server's time", what, date)
		}
	}
}
