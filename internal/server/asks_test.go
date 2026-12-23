// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// askClock is a server's ask clock (Options.askClock) a test moves on.
type askClock struct {
	mu sync.Mutex
	at time.Time
}

func newAskClock() *askClock { return &askClock{at: time.Now()} }

func (c *askClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.at
}

func (c *askClock) step(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.at = c.at.Add(d)
}

// askedServer starts a server with the password's asks on and the ask
// clock c.
func askedServer(t *testing.T, token string, c *askClock) (*rig, Options) {
	t.Helper()
	opts := askingOptions(t, t.TempDir(), token)
	opts.askClock = c.now
	return startServer(t, quiet(), withOptions(opts)), opts
}

// passwordSignIn signs user in with its password and returns the session.
func passwordSignIn(t *testing.T, ts *httptest.Server, user, password string) string {
	t.Helper()
	code, text := callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"`+user+`","password":"`+password+`"}`)
	var out struct {
		Token string `json:"token"`
	}
	if json.Unmarshal([]byte(text), &out); code != 200 || out.Token == "" {
		t.Fatalf("sign-in of %s: %d %s", user, code, text)
	}
	return out.Token
}

// askedWith sends a request with a proof in ProofHeader, none where
// proof is empty, and returns the status and the refusal's code.
func askedWith(t *testing.T, ts *httptest.Server, method, path, bearer, body, proof string) (int, string) {
	t.Helper()
	h := map[string]string{}
	if proof != "" {
		h[ProofHeader] = proof
	}
	resp, text := callWith(t, ts, method, path, bearer, body, h)
	return resp.StatusCode, answerCode(text)
}

// wantAsk fails the test unless the call answered status and code.
func wantAsk(t *testing.T, what string, status int, code string, wantStatus int, wantCode string) {
	t.Helper()
	if status != wantStatus || code != wantCode {
		t.Errorf("%s: %d %q, want %d %q", what, status, code, wantStatus, wantCode)
	}
}

// A password entered on a session marks it for 5 minutes (AP KeyLife
// v1.3, Block 9; D17-A, D29-A): a password's or a provider's sign-in
// changes a key unasked and is asked once the 5 minutes have passed; a
// session made from a key is asked at once; a proof in the header passes
// and marks the session, a used one, another user's and a made-up one
// are wrong; DELETE /api/v1/me/password-mark forgets, and so does a new
// server on the same store; GET /api/v1/me says until when.
func TestPasswordMark(t *testing.T) {
	t.Parallel()
	f := newFakeIdP(t)
	c := newAskClock()
	r, opts := askedServer(t, "secret", c)
	ts, st := r.ts, opts.Store
	ctx := t.Context()
	anna, err := st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleOperator}, "placeholder-pass-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	bert, err := st.AddUser(ctx, store.User{Name: "bert", Role: store.RoleOperator}, "placeholder-pass-2", 0)
	if err != nil {
		t.Fatal(err)
	}
	newKey := func(ts *httptest.Server, bearer, proof string) (int, string) {
		t.Helper()
		return askedWith(t, ts, "POST", "/api/v1/users/anna/tokens", bearer, `{"label":"x"}`, proof)
	}
	until := func(bearer string) *time.Time {
		t.Helper()
		var me meView
		if code := getJSON(t, ts, bearer, "/api/v1/me", &me); code != 200 {
			t.Fatalf("me: %d", code)
		}
		return me.PasswordUntil
	}

	sess := passwordSignIn(t, ts, "anna", "placeholder-pass-1")
	code, answer := newKey(ts, sess, "")
	wantAsk(t, "a password's session", code, answer, 201, "")
	if u := until(sess); u == nil || !u.Equal(c.now().Add(passwordFresh)) {
		t.Errorf("password_until: %v, want %v", u, c.now().Add(passwordFresh))
	}
	c.step(passwordFresh)
	code, answer = newKey(ts, sess, "")
	wantAsk(t, "5 minutes later", code, answer, 403, "password_needed")
	if u := until(sess); u != nil {
		t.Errorf("password_until after 5 minutes: %v", u)
	}

	// a proof passes and marks the session; a used one, another user's and
	// a made-up one do not stand
	proof := proofFor(t, r.s, anna.ID)
	code, answer = newKey(ts, sess, proof)
	wantAsk(t, "with a proof", code, answer, 201, "")
	code, answer = newKey(ts, sess, "")
	wantAsk(t, "marked by the proof", code, answer, 201, "")
	c.step(passwordFresh)
	for what, p := range map[string]string{"a used proof": proof, "another user's proof": proofFor(t, r.s, bert.ID), "a made-up proof": "0123456789abcdef"} {
		code, answer = newKey(ts, sess, p)
		wantAsk(t, what, code, answer, 403, "password_proof_wrong")
	}

	// the mark forgotten
	code, answer = newKey(ts, sess, proofFor(t, r.s, anna.ID))
	wantAsk(t, "with a proof again", code, answer, 201, "")
	if code, text := callAPI(t, ts, "DELETE", "/api/v1/me/password-mark", sess, ""); code != 204 {
		t.Fatalf("forget: %d %s", code, text)
	}
	code, answer = newKey(ts, sess, "")
	wantAsk(t, "forgotten", code, answer, 403, "password_needed")
	if u := until(sess); u != nil {
		t.Errorf("password_until when forgotten: %v", u)
	}
	key, keySecret, err := st.AddKey(ctx, anna.ID, store.KeyOptions{Label: "phone"})
	if err != nil {
		t.Fatal(err)
	}
	if code, _ := callAPI(t, ts, "DELETE", "/api/v1/me/password-mark", keySecret, ""); code != 204 {
		t.Errorf("forget with a key: %d", code)
	}

	// a session made from a key is asked at once
	code, text := callAPI(t, ts, "POST", "/api/v1/login/key", keySecret, "")
	var made struct {
		Token string `json:"token"`
	}
	if json.Unmarshal([]byte(text), &made); code != 200 || made.Token == "" {
		t.Fatalf("login by key %d: %d %s", key.ID, code, text)
	}
	code, answer = newKey(ts, made.Token, "")
	wantAsk(t, "a session made from a key", code, answer, 403, "password_needed")

	// a provider's sign-in marks its session too
	if _, err := st.AddProvider(ctx, store.AuthProvider{Key: "cloud", Issuer: f.srv.URL, ClientID: fakeClientID, ClientSecret: f.secret, Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddSubjectIdentity(ctx, anna.ID, "cloud", "sub-1", 0); err != nil {
		t.Fatal(err)
	}
	fc, out := finish(t, ts, f.signIn(t, ts, "cloud", nil))
	provided, _ := out["token"].(string)
	if fc != 200 || provided == "" {
		t.Fatalf("the provider's sign-in: %d %v", fc, out)
	}
	code, answer = newKey(ts, provided, "")
	wantAsk(t, "a provider's session", code, answer, 201, "")

	// a new server on the same store has no mark
	again1 := passwordSignIn(t, ts, "anna", "placeholder-pass-1")
	r.stop()
	r2 := startServer(t, quiet(), withOptions(opts), again(r))
	code, answer = newKey(r2.ts, again1, "")
	wantAsk(t, "after a restart", code, answer, 403, "password_needed")
}

// An API key used directly (AP KeyLife v1.3, Block 9; D18-C, D21-A)
// makes a key unasked and is asked at every change of one, a change of a
// key's end, a new secret and a key kept from the idle limit, each done
// with a proof; a session not marked is asked at Create key too. The key
// itself and D10-A's refusals with a proof are key_codes_test.go's.
func TestKeyAsks(t *testing.T) {
	t.Parallel()
	c := newAskClock()
	r, opts := askedServer(t, "secret", c)
	ts, st := r.ts, opts.Store
	ctx := t.Context()
	anna, err := st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleOperator}, "placeholder-pass-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	owner, _, err := st.User(ctx, store.BootstrapUser)
	if err != nil {
		t.Fatal(err)
	}
	_, annaSecret, _ := st.AddKey(ctx, anna.ID, store.KeyOptions{Label: "Loxone"})
	other, _, _ := st.AddKey(ctx, anna.ID, store.KeyOptions{Label: "phone"})
	tokens := "/api/v1/users/anna/tokens"
	one := tokens + "/" + strconv.FormatInt(other.ID, 10)
	later := c.now().Add(48 * time.Hour).UTC().Truncate(time.Second).Format(time.RFC3339)

	code, answer := askedWith(t, ts, "POST", tokens, annaSecret, `{"label":"made"}`, "")
	wantAsk(t, "a key makes a key", code, answer, 201, "")
	code, answer = askedWith(t, ts, "POST", tokens, signedIn(t, st, "anna"), `{"label":"made"}`, "")
	wantAsk(t, "a session not marked makes a key", code, answer, 403, "password_needed")
	for _, k := range []struct {
		what, method, path, bearer, body string
		user                             int64
		done                             int
	}{
		{"an end", "PUT", one, annaSecret, `{"expires_at":"` + later + `"}`, anna.ID, 200},
		{"a new secret", "POST", one + "/rekey", annaSecret, "", anna.ID, 200},
		{"a kept key made", "POST", tokens, "secret", `{"label":"kept","idle_exempt":true}`, owner.ID, 201},
		{"a key kept", "PUT", one, "secret", `{"idle_exempt":true}`, owner.ID, 200},
	} {
		code, answer := askedWith(t, ts, k.method, k.path, k.bearer, k.body, "")
		wantAsk(t, k.what+", without a proof", code, answer, 403, "password_needed")
		code, answer = askedWith(t, ts, k.method, k.path, k.bearer, k.body, proofFor(t, r.s, k.user))
		wantAsk(t, k.what+", with a proof", code, answer, k.done, "")
	}
}

// One's own password asks (AP KeyLife v1.3, Block 9; D23-A, D35-A,
// D36-A), whatever the caller holds: the first password of a server
// that has never had a way in is set unasked; then a holder of users is
// asked, and passes with its current password, the body's proof or the
// header's; a user with keys alone is asked too. The refusal's way is
// first, password, none and provider in turn; one's own password
// removed is not asked.
func TestOwnPasswordAsks(t *testing.T) {
	t.Parallel()
	f := newFakeIdP(t)
	c := newAskClock()
	r, opts := askedServer(t, "secret", c)
	ts, st := r.ts, opts.Store
	ctx := t.Context()
	owner, _, err := st.User(ctx, store.BootstrapUser)
	if err != nil {
		t.Fatal(err)
	}
	asked := func(what, method, path, bearer, body, user, way string) {
		t.Helper()
		code, text := callAPI(t, ts, method, path, bearer, body)
		got := answerRefusal(text)
		if code != 403 || got.Code != "password_needed" || string(got.Params) != fmt.Sprintf(`{"user":%q,"way":%q}`, user, way) {
			t.Errorf("%s: %d %s, want password_needed for %s, way %s", what, code, text, user, way)
		}
	}
	own := "/api/v1/users/" + store.BootstrapUser
	asked("a kept key before any way in", "POST", own+"/tokens", "secret", `{"label":"kept","idle_exempt":true}`, store.BootstrapUser, "first")
	if code, text := callAPI(t, ts, "PUT", own, "secret", `{"password":"pw-first-0001"}`); code != 200 {
		t.Fatalf("the first password: %d %s", code, text)
	}
	asked("the second password", "PUT", own, "secret", `{"password":"pw-second-0002"}`, store.BootstrapUser, "password")
	// the proof is made when its turn comes: a password stored voids the
	// proofs of the one before (AP ServerTrust, Block 18)
	for _, b := range []struct {
		what string
		body func() string
	}{
		{"with the current password", func() string { return `{"password":"pw-second-0002","current_password":"pw-first-0001"}` }},
		{"with the body's proof", func() string { return `{"password":"pw-third-0003","proof":"` + proofFor(t, r.s, owner.ID) + `"}` }},
	} {
		if code, text := callAPI(t, ts, "PUT", own, "secret", b.body()); code != 200 {
			t.Errorf("%s: %d %s", b.what, code, text)
		}
	}
	code, answer := askedWith(t, ts, "PUT", own, "secret", `{"password":"pw-fourth-0004"}`, proofFor(t, r.s, owner.ID))
	wantAsk(t, "with the header's proof", code, answer, 200, "")

	// keys alone: asked, way none; an account at a provider: way provider
	bert := userToken(t, st, "bert", store.RoleOperator)
	asked("a user with keys alone", "PUT", "/api/v1/users/bert", bert, `{"password":"pw-keys-0005"}`, "bert", "none")
	carl := userToken(t, st, "carl", store.RoleOperator)
	if _, err := st.AddProvider(ctx, store.AuthProvider{Key: "cloud", Issuer: f.srv.URL, ClientID: fakeClientID, ClientSecret: f.secret, Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	c3, _, _ := st.User(ctx, "carl")
	if _, err := st.AddSubjectIdentity(ctx, c3.ID, "cloud", "carl-sub", 0); err != nil {
		t.Fatal(err)
	}
	asked("a user with a provider's account", "PUT", "/api/v1/users/carl", carl, `{"password":"pw-keys-0006"}`, "carl", "provider")

	// one's own password removed is not asked
	if code, text := callAPI(t, ts, "PUT", own, "secret", `{"password":""}`); code != 200 {
		t.Errorf("one's own password removed: %d %s", code, text)
	}
}

// The first way in (AP KeyLife v1.3, Block 9; D23-A, D36-A): the owner's
// first password is set with the settings file's key unasked, the next
// is asked; a password of a user removed since keeps the first closed,
// and a store with a way in is latched as the server starts.
func TestFirstPassword(t *testing.T) {
	t.Parallel()
	c := newAskClock()
	own := "/api/v1/users/" + store.BootstrapUser
	r, _ := askedServer(t, "secret", c)
	if code, text := callAPI(t, r.ts, "PUT", own, "secret", `{"password":"pw-first-0001"}`); code != 200 {
		t.Fatalf("the first password: %d %s", code, text)
	}
	code, answer := askedWith(t, r.ts, "PUT", own, "secret", `{"password":"pw-second-0002"}`, "")
	wantAsk(t, "the second password", code, answer, 403, "password_needed")

	// a removed user's password
	r, opts := askedServer(t, "secret", c)
	st := opts.Store
	if _, err := st.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleOperator}, "placeholder-pass-1", 0); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteUser(t.Context(), "anna", 0); err != nil {
		t.Fatal(err)
	}
	code, answer = askedWith(t, r.ts, "PUT", own, "secret", `{"password":"pw-first-0001"}`, "")
	wantAsk(t, "after a removed user's password", code, answer, 403, "password_needed")

	// latched at the start
	opts = askingOptions(t, t.TempDir(), "secret")
	if _, err := opts.Store.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleOperator}, "placeholder-pass-1", 0); err != nil {
		t.Fatal(err)
	}
	startServer(t, quiet(), withOptions(opts))
	if on, ok, err := opts.Store.SettingBool(t.Context(), store.WayInKey); err != nil || !ok || !on {
		t.Errorf("not latched at the start: %v %v %v", on, ok, err)
	}
}

// A link to a provider's account confirmed asks (AP KeyLife v1.3, Block 9;
// D36-A): the first way in of a server of keys alone is confirmed
// unasked; the next is asked, its way provider, and done with a proof.
func TestLinkConfirmAsks(t *testing.T) {
	t.Parallel()
	f := newFakeIdP(t)
	c := newAskClock()
	r, opts := askedServer(t, "secret", c)
	ts, st := r.ts, opts.Store
	ctx := t.Context()
	if _, err := st.AddProvider(ctx, store.AuthProvider{Key: "cloud", Issuer: f.srv.URL, ClientID: fakeClientID, ClientSecret: f.secret, Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	anna := userToken(t, st, "anna", store.RoleOperator)
	annaUser, _, _ := st.User(ctx, "anna")
	pending := func(sub string) string {
		t.Helper()
		code, text := callAPI(t, ts, "POST", "/api/v1/users/anna/identities/link/cloud", anna, `{"redirect": "`+ts.URL+`/"}`)
		if code != 200 {
			t.Fatalf("link start: %d %s", code, text)
		}
		run := f.grant(t, ts, text, map[string]any{"sub": sub})
		pc, ok := strings.CutPrefix(run.fragment, "oidc-link-confirm=")
		if !ok {
			t.Fatalf("no confirmation: %+v", run)
		}
		return "/api/v1/users/anna/identities/link/pending/" + pc
	}
	code, answer := askedWith(t, ts, "POST", pending("a1"), anna, "", "")
	wantAsk(t, "the first way in", code, answer, 200, "")
	path := pending("a2")
	code, text := callAPI(t, ts, "POST", path, anna, "")
	if got := answerRefusal(text); code != 403 || got.Code != "password_needed" || string(got.Params) != `{"user":"anna","way":"provider"}` {
		t.Errorf("the second link: %d %s", code, text)
	}
	code, answer = askedWith(t, ts, "POST", path, anna, "", proofFor(t, r.s, annaUser.ID))
	wantAsk(t, "the second link with a proof", code, answer, 200, "")
}

// The idle limit of API keys asks when it changes (AP KeyLife v1.3,
// Block 9; D34-A): the same value is not asked, another is, a proof
// passes; an integration's call is refused setting_not_integrations; an
// open server is never asked.
func TestIdleSettingAsks(t *testing.T) {
	t.Parallel()
	c := newAskClock()
	r, opts := askedServer(t, "secret", c)
	ts, st := r.ts, opts.Store
	owner, _, err := st.User(t.Context(), store.BootstrapUser)
	if err != nil {
		t.Fatal(err)
	}
	code, answer := askedWith(t, ts, "PUT", "/api/v1/settings", "secret", `{"auth.key_idle_days": 0}`, "")
	wantAsk(t, "the same value", code, answer, 200, "")
	code, answer = askedWith(t, ts, "PUT", "/api/v1/settings", "secret", `{"auth.key_idle_days": 7}`, "")
	wantAsk(t, "another value", code, answer, 403, "password_needed")
	code, answer = askedWith(t, ts, "PUT", "/api/v1/settings", "secret", `{"auth.key_idle_days": 7}`, proofFor(t, r.s, owner.ID))
	wantAsk(t, "another value with a proof", code, answer, 200, "")
	_, integ := registerHA(t, st, []string{"read", "settings"})
	code, text := callAPI(t, ts, "PUT", "/api/v1/settings", integ, `{"auth.key_idle_days": 30}`)
	if got := answerRefusal(text); code != 403 || got.Code != "setting_not_integrations" || string(got.Params) != `{"setting":"`+store.KeyIdleDaysKey+`"}` {
		t.Errorf("through an integration: %d %s", code, text)
	}

	open := startServer(t, quiet(), withOptions(askingOptions(t, t.TempDir(), "")))
	if code, text := callAPI(t, open.ts, "PUT", "/api/v1/settings", "", `{"auth.key_idle_days": 7}`); code != 200 {
		t.Errorf("an open server: %d %s", code, text)
	}
}

// One's own password is guarded as a sign-in is (AP KeyLife v1.3, Block
// 9; D35-A): a wrong current password counts towards the lockout, so
// that a holder of users' bearer cannot guess it past the limit, the
// right one then refused 429 too; a proof in ProofHeader stands for the
// current password of a user without users; a proof marks a session
// from when it was issued, not from its use.
func TestOwnPasswordGuards(t *testing.T) {
	t.Parallel()
	c := newAskClock()
	opts := askingOptions(t, t.TempDir(), "secret")
	opts.askClock, opts.AuthFailures = c.now, 3
	r := startServer(t, quiet(), withOptions(opts))
	ts := r.ts
	own := "/api/v1/users/" + store.BootstrapUser
	if code, text := callAPI(t, ts, "PUT", own, "secret", `{"password":"pw-first-0001"}`); code != 200 {
		t.Fatalf("the first password: %d %s", code, text)
	}
	for n := range 3 {
		code, answer := askedWith(t, ts, "PUT", own, "secret", `{"password":"pw-guess-0002","current_password":"pw-wrong-000`+strconv.Itoa(n)+`"}`, "")
		wantAsk(t, "a wrong current password", code, answer, 403, "password_current_wrong")
	}
	if code, text := callAPI(t, ts, "PUT", own, "secret", `{"password":"pw-guess-0002","current_password":"pw-first-0001"}`); code != 429 {
		t.Errorf("the right one after the limit: %d %s", code, text)
	}

	// a user without users: the header's proof for the current password
	c2 := newAskClock()
	r2, opts2 := askedServer(t, "secret", c2)
	anna, err := opts2.Store.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleOperator}, "placeholder-pass-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	sess := passwordSignIn(t, r2.ts, "anna", "placeholder-pass-1")
	code, answer := askedWith(t, r2.ts, "PUT", "/api/v1/users/anna", sess, `{"password":"placeholder-pass-2"}`, proofFor(t, r2.s, anna.ID))
	wantAsk(t, "one's own password with the header's proof", code, answer, 200, "")

	// the mark runs from the proof's issue
	c2.step(passwordFresh)
	proof := proofFor(t, r2.s, anna.ID)
	c2.step(passwordFresh - time.Minute)
	newKey := func(proof string) (int, string) {
		t.Helper()
		return askedWith(t, r2.ts, "POST", "/api/v1/users/anna/tokens", sess, `{"label":"x"}`, proof)
	}
	code, answer = newKey(proof)
	wantAsk(t, "a proof 4 minutes old", code, answer, 201, "")
	c2.step(2 * time.Minute)
	code, answer = newKey("")
	wantAsk(t, "6 minutes after the proof's issue", code, answer, 403, "password_needed")
}

// The window slides (AP SecondFactor v1.20, Block 30; AP Dropdowns
// D49-A, D124-A): an ask that passes renews it for 5 minutes, it ends 5
// minutes after the last one, and never later than 30 minutes after the
// password was entered, however often it was renewed; a refused ask
// renews nothing; a password entered again restarts the cap; GET
// /api/v1/me says where the window ends now.
func TestPasswordWindowSlides(t *testing.T) {
	t.Parallel()
	c := newAskClock()
	r, opts := askedServer(t, "secret", c)
	ts := r.ts
	anna, err := opts.Store.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleOperator}, "placeholder-pass-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	sess := passwordSignIn(t, ts, "anna", "placeholder-pass-1")
	ask := func(proof string) (int, string) {
		t.Helper()
		return askedWith(t, ts, "POST", "/api/v1/users/anna/tokens", sess, `{"label":"x"}`, proof)
	}
	until := func() *time.Time {
		t.Helper()
		var me meView
		if code := getJSON(t, ts, sess, "/api/v1/me", &me); code != 200 {
			t.Fatalf("me: %d", code)
		}
		return me.PasswordUntil
	}
	entered := c.now()

	// four minutes in, an ask passes and moves the end on
	c.step(4 * time.Minute)
	code, answer := ask("")
	wantAsk(t, "4 minutes in", code, answer, 201, "")
	if u := until(); u == nil || !u.Equal(c.now().Add(passwordFresh)) {
		t.Errorf("password_until after a passed ask: %v, want %v", u, c.now().Add(passwordFresh))
	}
	// 4 minutes on: past the first 5 minutes, still within the renewed one
	c.step(4 * time.Minute)
	code, answer = ask("")
	wantAsk(t, "8 minutes in, after a renewal", code, answer, 201, "")

	// kept up every 4 minutes, it ends at the cap and not before
	for c.now().Add(4 * time.Minute).Before(entered.Add(passwordCap)) {
		c.step(4 * time.Minute)
		code, answer = ask("")
		wantAsk(t, "kept up at "+c.now().Sub(entered).String(), code, answer, 201, "")
	}
	if u := until(); u == nil || !u.Equal(entered.Add(passwordCap)) {
		t.Errorf("password_until near the cap: %v, want %v", u, entered.Add(passwordCap))
	}
	c.step(entered.Add(passwordCap).Sub(c.now()))
	code, answer = ask("")
	wantAsk(t, "at the cap", code, answer, 403, "password_needed")

	// a refused ask renews nothing, and the password entered again
	// restarts the cap
	code, answer = ask(proofFor(t, r.s, anna.ID))
	wantAsk(t, "a proof at the cap", code, answer, 201, "")
	again := c.now()
	c.step(passwordFresh - time.Second)
	code, answer = ask("")
	wantAsk(t, "just within the window", code, answer, 201, "")
	c.step(passwordFresh)
	code, answer = ask("")
	wantAsk(t, "5 minutes after the last ask", code, answer, 403, "password_needed")
	if !c.now().After(again.Add(passwordFresh)) {
		t.Fatal("the clock did not pass the window")
	}
}

// A mark never renewed ends passwordFresh after the entry: the code's
// marks (codeMarks) stay fixed, whatever asks pass (Block 30).
func TestMarksNeverRenewedStayFixed(t *testing.T) {
	t.Parallel()
	var m passwordMarks
	t0 := time.Now()
	m.mark(1, t0, store.PasswordState{})
	end, _, ok := m.until(1, t0.Add(passwordFresh-time.Second))
	if !ok || !end.Equal(t0.Add(passwordFresh)) {
		t.Fatalf("until: %v %v", end, ok)
	}
	if _, _, ok := m.until(1, t0.Add(passwordFresh)); ok {
		t.Error("a mark not renewed stands past passwordFresh")
	}
	m.mark(2, t0, store.PasswordState{})
	m.renew(2, t0.Add(4*time.Minute))
	if end, _, ok := m.until(2, t0.Add(8*time.Minute)); !ok || !end.Equal(t0.Add(9*time.Minute)) {
		t.Errorf("renewed: %v %v", end, ok)
	}
	m.renew(2, t0.Add(passwordCap+time.Minute)) // ended: not brought back
	if _, _, ok := m.until(2, t0.Add(passwordCap+time.Minute)); ok {
		t.Error("a mark past its cap was brought back")
	}
}

// Confirming a key the server made asks for the password as adding one
// does: from then on it reads every later backup. A session whose
// password was entered before the password was changed is refused and the
// key stays pending; a key made and confirmed within the 5 minutes is
// asked no second time; an API key used directly is asked, and passes
// with a proof.
func TestBackupKeyConfirmAsks(t *testing.T) {
	t.Parallel()
	c := newAskClock()
	r, opts := askedServer(t, "secret", c)
	ts, st := r.ts, opts.Store
	ctx := t.Context()
	if code, text := callAPI(t, ts, "PUT", "/api/v1/users/"+store.BootstrapUser, "secret", `{"password":"bolted-gate-1"}`); code != 200 {
		t.Fatalf("the owner's first password: %d %s", code, text)
	}
	owner, _, err := st.User(ctx, store.BootstrapUser)
	if err != nil {
		t.Fatal(err)
	}
	// makeKey makes a key, pending, and returns the path and the body that
	// confirm it, and whether it is pending still.
	makeKey := func(bearer, proof string) (path, body string, pending func() bool) {
		t.Helper()
		resp, text := callWith(t, ts, "POST", "/api/v1/server-backup-keys", bearer, `{"make":"classic"}`, map[string]string{ProofHeader: proof})
		var out struct {
			Key      keyView `json:"key"`
			Identity string  `json:"identity"`
		}
		if err := json.Unmarshal([]byte(text), &out); err != nil || resp.StatusCode != 201 || len(out.Identity) < 6 {
			t.Fatalf("a key made: %d %v", resp.StatusCode, err)
		}
		return "/api/v1/server-backup-keys/" + out.Key.UUID + "/confirm", `{"last_six":"` + out.Identity[len(out.Identity)-6:] + `"}`, func() bool {
			t.Helper()
			keys, err := st.ServerBackupKeys(ctx)
			if err != nil {
				t.Fatal(err)
			}
			for _, k := range keys {
				if k.UUID == out.Key.UUID {
					return k.Pending
				}
			}
			t.Fatal("the key made is gone")
			return false
		}
	}

	// made before the password was changed, confirmed after it
	sess := passwordSignIn(t, ts, store.BootstrapUser, "bolted-gate-1")
	path, body, pending := makeKey(sess, "")
	if err := st.SetPassword(ctx, store.BootstrapUser, "bolted-gate-2", 0); err != nil {
		t.Fatal(err)
	}
	code, answer := askedWith(t, ts, "POST", path, sess, body, "")
	wantAsk(t, "a confirmation, the password changed since the session entered it", code, answer, 403, "password_needed")
	if !pending() {
		t.Error("refused, the key is no longer pending")
	}

	// made and confirmed within the 5 minutes: no second ask
	sess = passwordSignIn(t, ts, store.BootstrapUser, "bolted-gate-2")
	path, body, pending = makeKey(sess, "")
	c.step(passwordFresh - time.Second)
	code, answer = askedWith(t, ts, "POST", path, sess, body, "")
	wantAsk(t, "a confirmation within the 5 minutes", code, answer, 200, "")
	if pending() {
		t.Error("confirmed, the key is still pending")
	}

	// an API key used directly
	path, body, pending = makeKey("secret", proofFor(t, r.s, owner.ID))
	code, answer = askedWith(t, ts, "POST", path, "secret", body, "")
	wantAsk(t, "a confirmation, an API key without a proof", code, answer, 403, "password_needed")
	if !pending() {
		t.Error("refused, the key is no longer pending")
	}
	code, answer = askedWith(t, ts, "POST", path, "secret", body, proofFor(t, r.s, owner.ID))
	wantAsk(t, "a confirmation, an API key with a proof", code, answer, 200, "")
	if pending() {
		t.Error("confirmed, the key is still pending")
	}
}
