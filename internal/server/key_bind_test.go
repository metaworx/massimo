// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// A key is made bound to its phone by POST …/tokens with bind_key and the
// phone's proof of purpose make in bind_proof, apart from the header (AP
// MobileApp v1.7, Block 22; D147-E, D151-D, D156-C, D161-C): the answer and
// the list say bound, the key answers with the phone's signature and
// refuses without; a key that is no P-256 public key, a proof missing, of
// the wrong purpose, of another phone or of a window older than the two the
// server takes behind its current one is 400 key_bind_bad; one beside
// allowed_from or manages_users, whatever their value, or beside the list a
// bearer held to addresses gives, 400 key_bind_list; a phone's clock more
// than 30 s off is 401 clock_off before any of it; a session of a bound key
// makes a bound key with its own signature in the header and the new
// phone's proof in the body.
func TestKeyBindMake(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	withProofClock(&opts)
	r := startServer(t, quiet(), withOptions(opts))
	ts, st := r.ts, opts.Store
	ctx := t.Context()
	anna, err := st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleOperator}, "pw", 0)
	if err != nil {
		t.Fatal(err)
	}
	tokens := "/api/v1/users/anna/tokens"
	ph, other := newTestPhone(t), newTestPhone(t)
	now := proofAt
	// withProof puts the phone's proof h into the body's bind_proof, none
	// for "".
	withProof := func(body, h string) string {
		if h == "" {
			return body
		}
		return strings.TrimSuffix(body, "}") + `,"bind_proof":"` + h + `"}`
	}
	postAs := func(bearer, body, h string, headers map[string]string) (int, string) {
		t.Helper()
		resp, text := callWith(t, ts, "POST", tokens, bearer, withProof(body, h), headers)
		return resp.StatusCode, text
	}
	post := func(body string, h string) (int, string) {
		t.Helper()
		return postAs("secret", body, h, nil)
	}
	bad := func(what, body, h string, want int, wantCode string) {
		t.Helper()
		code, text := post(body, h)
		if code != want || answerCode(text) != wantCode {
			t.Errorf("%s: %d %s, want %d %s", what, code, text, want, wantCode)
		}
		if keys, _ := st.Tokens(ctx, anna.ID); len(keys) != 0 {
			t.Errorf("%s: %d keys made, want none", what, len(keys))
		}
	}
	body := func(key string, more string) string {
		return `{"label":"phone","bind_key":"` + key + `"` + more + `}`
	}
	madeProof := ph.header(keyProofMake, keyProofMakeID, now, -1)

	bad("no proof", body(ph.spki, ""), "", 400, "key_bind_bad")
	bad("a request's proof", body(ph.spki, ""), ph.header(keyProofRequest, keyProofMakeID, now, -1), 400, "key_bind_bad")
	bad("a proof with a key id", body(ph.spki, ""), ph.header(keyProofMake, "7", now, -1), 400, "key_bind_bad")
	bad("another phone's proof", body(ph.spki, ""), other.header(keyProofMake, keyProofMakeID, now, -1), 400, "key_bind_bad")
	bad("a proof of an old window", body(ph.spki, ""), ph.header(keyProofMake, keyProofMakeID, now, now.Unix()/keyProofWindow-3), 400, "key_bind_bad")
	bad("a proof that does not read", body(ph.spki, ""), "t=1, w=2", 400, "key_bind_bad")
	bad("a key that is no key", body("not-a-key", ""), madeProof, 400, "key_bind_bad")
	p384, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, _ := x509.MarshalPKIXPublicKey(&p384.PublicKey)
	bad("a P-384 key", body(base64.RawURLEncoding.EncodeToString(der), ""), madeProof, 400, "key_bind_bad")
	bad("a phone's clock 3 minutes off", body(ph.spki, ""), ph.header(keyProofMake, keyProofMakeID, now.Add(3*time.Minute), -1), 401, "clock_off")

	// A bound key holds no list and no switch: either named is refused,
	// whatever its value, as PUT …/tokens/{id} refuses it.
	bad("beside allowed_from", body(ph.spki, `,"allowed_from":["192.0.2.1"]`), madeProof, 400, "key_bind_list")
	bad("beside an empty allowed_from", body(ph.spki, `,"allowed_from":[]`), madeProof, 400, "key_bind_list")
	bad("beside manages_users", body(ph.spki, `,"manages_users":true`), madeProof, 400, "key_bind_list")
	bad("beside manages_users false", body(ph.spki, `,"manages_users":false`), madeProof, 400, "key_bind_list")
	bad("beside both", body(ph.spki, `,"allowed_from":["192.0.2.1"],"manages_users":true`), madeProof, 400, "key_bind_list")
	_, held := heldKey(t, st, anna.ID, "held", "127.0.0.1")
	if code, text := postAs(held, body(ph.spki, ""), madeProof, nil); code != 400 || answerCode(text) != "key_bind_list" {
		t.Errorf("made by a key held to addresses, which would give it its list: %d %s", code, text)
	}
	if keys, _ := st.Tokens(ctx, anna.ID); len(keys) != 1 {
		t.Errorf("%d keys after the refusals, want the held one", len(keys))
	}

	// Made with neither; null is as absent.
	code, text := post(body(ph.spki, `,"allowed_from":null,"manages_users":null`), madeProof)
	var made struct {
		Token string `json:"token"`
		ID    int64  `json:"id"`
		Bound bool   `json:"bound"`
	}
	json.Unmarshal([]byte(text), &made)
	if code != 201 || made.Token == "" || !made.Bound {
		t.Fatalf("a bound key made: %d %s", code, text)
	}
	row, ok, err := st.Token(ctx, made.ID)
	if err != nil || !ok || row.BindKey != ph.spki || row.RefusedFrom != "" {
		t.Fatalf("the key's row: %+v %v %v, want bind_key %s", row, ok, err, ph.spki)
	}
	me := func(h string) int {
		t.Helper()
		var headers map[string]string
		if h != "" {
			headers = proofHeaders(h)
		}
		resp, _ := callWith(t, ts, "GET", "/api/v1/me", made.Token, "", headers)
		return resp.StatusCode
	}
	if got := me(ph.request(made.ID, now)); got != 200 {
		t.Errorf("the new key with the phone's signature: %d", got)
	}
	if got := me(""); got != 401 {
		t.Errorf("the new key without it: %d", got)
	}
	if got := me(madeProof); got != 401 {
		t.Errorf("the new key with the make proof, which is no request's: %d", got)
	}
	// The make proof in the header is nothing the caller signed.
	if code, text := postAs("secret", body(other.spki, ""), "", proofHeaders(other.header(keyProofMake, keyProofMakeID, now, -1))); code != 400 || answerCode(text) != "key_bind_bad" {
		t.Errorf("a make proof in the header only: %d %s", code, text)
	}

	// A session of the bound key, which answers with the phone's
	// signature in the header, makes a bound key for another phone, whose
	// proof is in the body.
	session := keySession(t, st, made.ID)
	headers := proofHeaders(ph.request(made.ID, now))
	if code, text := postAs(session, body(other.spki, ""), "", headers); code != 400 || answerCode(text) != "key_bind_bad" {
		t.Errorf("a bound session making a bound key without the proof: %d %s", code, text)
	}
	code, text = postAs(session, body(other.spki, ""), other.header(keyProofMake, keyProofMakeID, now, -1), headers)
	var second struct {
		Token string `json:"token"`
		ID    int64  `json:"id"`
		Bound bool   `json:"bound"`
	}
	json.Unmarshal([]byte(text), &second)
	if code != 201 || second.Token == "" || !second.Bound {
		t.Fatalf("a bound session making a bound key: %d %s", code, text)
	}
	if resp, _ := callWith(t, ts, "GET", "/api/v1/me", second.Token, "", proofHeaders(other.request(second.ID, now))); resp.StatusCode != 200 {
		t.Errorf("the key the session made, with the new phone's signature: %d", resp.StatusCode)
	}
	if code, text := postAs(session, body(other.spki, ""), other.header(keyProofMake, keyProofMakeID, now, -1), nil); code != 401 || answerCode(text) != "token_wrong" {
		t.Errorf("the bound session without its own signature: %d %s", code, text)
	}

	// The list says bound for the key, not for a session; a key without
	// bind_key says nothing; the refusals above are on the row.
	if _, _, err := st.AddKey(ctx, anna.ID, store.KeyOptions{Label: "script"}); err != nil {
		t.Fatal(err)
	}
	keySession(t, st, made.ID)
	keyRefusalRow(t, st, made.ID) // written off the request
	code, text = callAPI(t, ts, "GET", tokens, "secret", "")
	var list []tokenView
	json.Unmarshal([]byte(text), &list)
	if code != 200 {
		t.Fatalf("the list: %d %s", code, text)
	}
	seen := map[string]int{}
	for _, v := range list {
		switch {
		case v.ID == made.ID:
			seen["bound"]++
			if !v.Bound || v.RefusedFrom != "127.0.0.1" || v.RefusedAt == nil {
				t.Errorf("the bound key in the list: %+v, want bound and the refusal of its request without a signature", v)
			}
		case v.KeyID == made.ID:
			seen["session"]++
			if v.Bound || v.RefusedFrom != "" {
				t.Errorf("the key's session in the list: %+v, want neither", v)
			}
		case v.Kind == store.TokenAPI && v.Label == "script":
			seen["plain"]++
			if v.Bound || v.RefusedFrom != "" || v.RefusedAt != nil {
				t.Errorf("a key without bind_key in the list: %+v", v)
			}
		}
	}
	if seen["bound"] != 1 || seen["session"] != 1 || seen["plain"] != 1 {
		t.Errorf("the list holds %v of the bound key, its session and the plain key", seen)
	}
}

// A bound key takes no list, no switch and no new secret (AP MobileApp
// v1.7, Block 22, D156-C): PUT …/tokens/{id} with allowed_from or
// manages_users, whatever their value, and POST …/tokens/{id}/rekey are 409
// key_bound, the key unchanged; its end date and the rest of its life
// change as any key's, and a key without bind_key takes all of it as before.
func TestKeyBoundRefusals(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	withProofClock(&opts)
	r := startServer(t, quiet(), withOptions(opts))
	ts, st := r.ts, opts.Store
	ctx := t.Context()
	anna, err := st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleOperator}, "pw", 0)
	if err != nil {
		t.Fatal(err)
	}
	ph := newTestPhone(t)
	key, secret := boundKey(t, st, anna.ID, "phone", ph)
	plain, _, err := st.AddKey(ctx, anna.ID, store.KeyOptions{Label: "script"})
	if err != nil {
		t.Fatal(err)
	}
	path := func(id int64) string { return "/api/v1/users/anna/tokens/" + strconv.FormatInt(id, 10) }

	for what, body := range map[string]string{
		"a list":                   `{"allowed_from":["192.0.2.1"]}`,
		"an empty list":            `{"allowed_from":[]}`,
		"the switch on":            `{"manages_users":true}`,
		"the switch off":           `{"manages_users":false}`,
		"a list with an end date":  `{"allowed_from":["192.0.2.1"],"expires_at":"2099-01-01T00:00:00Z"}`,
		"the switch with the list": `{"allowed_from":["192.0.2.1"],"manages_users":true}`,
	} {
		code, text := callAPI(t, ts, "PUT", path(key.ID), "secret", body)
		want := `{"key":` + strconv.FormatInt(key.ID, 10) + `}`
		if got := answerRefusal(text); code != 409 || got.Code != "key_bound" || string(got.Params) != want {
			t.Errorf("PUT %s on a bound key: %d %s, want 409 key_bound %s", what, code, text, want)
		}
	}
	if row, _, err := st.Token(t.Context(), key.ID); err != nil || len(row.AllowedFrom) != 0 || row.ManagesUsers || !row.ExpiresAt.IsZero() {
		t.Errorf("the bound key after the refusals: %+v %v", row, err)
	}
	code, text := callAPI(t, ts, "PUT", path(key.ID), "secret", `{"expires_at":"2099-01-01T00:00:00Z"}`)
	var view tokenView
	json.Unmarshal([]byte(text), &view)
	if code != 200 || view.ExpiresAt == nil || !view.Bound {
		t.Errorf("PUT an end date on a bound key: %d %s", code, text)
	}

	if code, text := callAPI(t, ts, "POST", path(key.ID)+"/rekey", "secret", ""); code != 409 || answerCode(text) != "key_bound" {
		t.Errorf("a new secret for a bound key: %d %s", code, text)
	}
	if resp, _ := callWith(t, ts, "GET", "/api/v1/me", secret, "", proofHeaders(ph.request(key.ID, proofAt))); resp.StatusCode != 200 {
		t.Errorf("the bound key after the refused new secret: %d, want its secret to hold", resp.StatusCode)
	}

	// The bound key used itself, with the phone's signature, makes no key:
	// neither one without bind_key nor one bound to another key pair.
	thief := newTestPhone(t)
	for what, body := range map[string]string{
		"a key":                  `{"label":"copy"}`,
		"a key bound to another": `{"label":"copy","bind_key":"` + thief.spki + `"}`,
	} {
		resp, text := callWith(t, ts, "POST", "/api/v1/users/anna/tokens", secret, body, proofHeaders(ph.request(key.ID, proofAt)))
		want := `{"key":` + strconv.FormatInt(key.ID, 10) + `}`
		if got := answerRefusal(text); resp.StatusCode != 409 || got.Code != "key_bound" || string(got.Params) != want {
			t.Errorf("the bound key makes %s: %d %s, want 409 key_bound %s", what, resp.StatusCode, text, want)
		}
	}
	if keys, err := st.Tokens(ctx, anna.ID); err != nil || len(keys) != 2 {
		t.Errorf("anna's tokens after the refused makes: %d %v, want the bound key and the plain one", len(keys), err)
	}

	// A key without bind_key takes the list, the switch and a new secret.
	if code, text := callAPI(t, ts, "PUT", path(plain.ID), "secret", `{"allowed_from":["127.0.0.1"],"manages_users":true}`); code != 200 {
		t.Errorf("a list and the switch on a key without bind_key: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "POST", path(plain.ID)+"/rekey", "secret", ""); code != 200 {
		t.Errorf("a new secret for a key without bind_key: %d %s", code, text)
	}
}
