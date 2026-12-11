// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The second factor at a sign-in through a provider (AP SecondFactor
// v1.12, Block 24).

import (
	"encoding/json"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
)

func providerFactorPath(name string) string { return factorPath(name) + "/provider" }

// viaProvider links u to the fake provider and returns a function that
// signs in there and returns Massimo's answer.
func viaProvider(t *testing.T, r secondRig, u store.User) func() secondAnswer {
	t.Helper()
	f := newFakeIdP(t)
	if _, err := r.st.AddProvider(t.Context(), store.AuthProvider{Key: "cloud", Issuer: f.srv.URL, ClientID: fakeClientID, ClientSecret: f.secret, Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.AddSubjectIdentity(t.Context(), u.ID, "cloud", "sub-1", 0); err != nil {
		t.Fatal(err)
	}
	return func() secondAnswer {
		t.Helper()
		status, out := finish(t, r.ts, f.signIn(t, r.ts, "cloud", nil))
		text, err := json.Marshal(out)
		if err != nil {
			t.Fatal(err)
		}
		return readSecond(status, string(text))
	}
}

// providerAsked reports whether the user's choice is on.
func providerAsked(t *testing.T, r secondRig, u store.User) bool {
	t.Helper()
	on, err := r.st.ProviderFactor(t.Context(), u.ID)
	if err != nil {
		t.Fatal(err)
	}
	return on
}

// Off, a provider's sign-in goes through as before; on, it asks the
// factor's code, and the session it gives is marked. A key's sign-in is not
// touched.
func TestProviderSignInAsksTheFactor(t *testing.T) {
	t.Parallel()
	r := limitedRig(t, func(o *Options) { o.AuthFailures = 100 })
	anna, recovery := r.withSecond(t, "anna", store.RoleOperator)
	signIn := viaProvider(t, r, anna)
	a := signIn()
	if a.status != 200 || a.Token == "" || r.marked(t, a.Token) || len(r.me(t, a.Token).Withheld) == 0 {
		t.Fatalf("off: %d %s", a.status, a.text)
	}
	sess := a.Token
	factorCall(t, r, "PUT", providerFactorPath("anna"), sess, `{"required":true,"code":"`+recovery[0]+`"}`, "").want(t, "switched on", 200, "")
	if !providerAsked(t, r, anna) || !r.marked(t, sess) {
		t.Fatal("want it on, and the session marked by the code")
	}
	var view userView
	getJSON(t, r.ts, "secret", "/api/v1/users/anna", &view)
	if !view.Provider2FA || !r.me(t, sess).User.Provider2FA {
		t.Error("the user's view and me do not say so")
	}

	step := signIn()
	if step.status != 200 || step.Token != "" || step.Second != "totp" || step.Pending == "" {
		t.Fatalf("on: %d %s", step.status, step.text)
	}
	wrong := answerSecond(t, r.ts, step.Pending, "code", r.wrongCode())
	if wrong.status != 401 || wrong.Token != "" {
		t.Fatalf("a wrong code: %d %s", wrong.status, wrong.text)
	}
	done := answerSecond(t, r.ts, step.Pending, "code", r.code(0))
	if done.status != 200 || done.Token == "" || !r.marked(t, done.Token) {
		t.Fatalf("the code: %d %s", done.status, done.text)
	}
	if !strings.Contains(strings.Join(strings.Fields(done.text), ""), `"provider":"cloud"`) {
		t.Errorf("the answer does not name the provider: %s", done.text)
	}
	// where the password sign-in is off too
	if err := r.st.SetSetting(t.Context(), store.PasswordLoginKey, false); err != nil {
		t.Fatal(err)
	}
	step = signIn()
	if a := answerSecond(t, r.ts, step.Pending, "code", recovery[1]); a.status != 200 || a.Token == "" {
		t.Errorf("with the password sign-in off: %d %s", a.status, a.text)
	}
	key := readSecond(callAPI(t, r.ts, "POST", "/api/v1/login/key", userKeyOf(t, r.st, "anna"), ""))
	if key.status != 200 || key.Token == "" {
		t.Errorf("a key's sign-in: %d %s", key.status, key.text)
	}
}

// After a reset the choice stays, and the provider's sign-in asks the
// one-time code, then a new factor or skip.
func TestProviderSignInAfterAReset(t *testing.T) {
	t.Parallel()
	r := limitedRig(t, func(o *Options) { o.AuthFailures = 100 })
	anna, _ := r.withSecond(t, "anna", store.RoleOperator)
	signIn := viaProvider(t, r, anna)
	if err := r.st.SetProviderFactor(t.Context(), anna.ID, true); err != nil {
		t.Fatal(err)
	}
	code, _, err := r.st.ResetFactor(t.Context(), anna.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !providerAsked(t, r, anna) {
		t.Fatal("the reset switched it off")
	}
	step := signIn()
	if step.status != 200 || step.Token != "" || step.Second != "setup_code" {
		t.Fatalf("after the reset: %d %s", step.status, step.text)
	}
	if a := answerSecond(t, r.ts, step.Pending, "code", "aaaaa-aaaaa"); a.status != 403 || a.Token != "" {
		t.Fatalf("a wrong code: %d %s", a.status, a.text)
	}
	setup := answerSecond(t, r.ts, step.Pending, "code", code)
	if setup.status != 200 || setup.Second != "enrol" || setup.Token != "" {
		t.Fatalf("the code: %d %s", setup.status, setup.text)
	}
	done := r.postSecond(t, map[string]any{"pending": step.Pending, "skip": true})
	if done.status != 200 || done.Token == "" || done.SetupCode == "" || !r.marked(t, done.Token) {
		t.Fatalf("skip: %d %s", done.status, done.text)
	}
	if again := signIn(); again.Second != "setup_code" {
		t.Errorf("the next sign-in: %s", again.text)
	}
}

// A password reset after the reset of the factor leaves the provider's
// sign-in asking the code, and then the password's step.
func TestProviderSignInWithACodeForThePassword(t *testing.T) {
	t.Parallel()
	r := limitedRig(t)
	anna, _ := r.withSecond(t, "anna", store.RoleOperator)
	signIn := viaProvider(t, r, anna)
	if err := r.st.SetProviderFactor(t.Context(), anna.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, _, err := r.st.ResetFactor(t.Context(), anna.ID); err != nil {
		t.Fatal(err)
	}
	code, _, err := r.st.GivePasswordCode(t.Context(), anna.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	step := signIn()
	if step.Second != "setup_code" || step.Token != "" {
		t.Fatalf("the sign-in: %d %s", step.status, step.text)
	}
	pw := answerSecond(t, r.ts, step.Pending, "code", code)
	if pw.Second != "password" || pw.Token != "" {
		t.Fatalf("the code: %d %s", pw.status, pw.text)
	}
	setup := r.postSecond(t, map[string]any{"pending": step.Pending, "new_code": true})
	if setup.Second != "enrol" {
		t.Fatalf("staying with codes: %d %s", setup.status, setup.text)
	}
	done := r.postSecond(t, map[string]any{"pending": step.Pending, "skip": true})
	if done.status != 200 || done.Token == "" || done.SetupCode == "" {
		t.Fatalf("skip: %d %s", done.status, done.text)
	}
}

// Switching it on takes the factor and a code of it; nothing is switched
// and nothing marked without. It is the user's own, of a signed-in
// session, and turning the factor off switches it off.
func TestSwitchingTheProviderFactor(t *testing.T) {
	t.Parallel()
	r := limitedRig(t, func(o *Options) { o.AuthFailures = 100 })
	vera := r.withPassword(t, "vera", store.RoleOperator)
	r.withPassword(t, "olga", store.RoleOwner)
	vs := r.session(t, vera, false)
	factorCall(t, r, "PUT", providerFactorPath("vera"), vs, `{"required":true,"code":"123456"}`, "").want(t, "without a factor", 404, "2fa_none")

	anna, recovery := r.withSecond(t, "anna", store.RoleOperator)
	path := providerFactorPath("anna")
	sess := r.session(t, anna, false)
	factorCall(t, r, "PUT", path, sess, `{"required":true}`, "").want(t, "without a code", 403, "2fa_code_needed")
	factorCall(t, r, "PUT", path, sess, `{"required":true,"code":"`+r.wrongCode()+`"}`, "").want(t, "a wrong code", 403, "2fa_code_wrong")
	factorCall(t, r, "PUT", path, userKeyOf(t, r.st, "anna"), `{"required":true,"code":"`+recovery[0]+`"}`, "").want(t, "an API key", 403, "2fa_own_session")
	factorCall(t, r, "PUT", path, "secret", `{"required":true,"code":"`+recovery[0]+`"}`, "").want(t, "another user", 403, "2fa_own_only")
	if providerAsked(t, r, anna) || r.marked(t, sess) {
		t.Fatal("switched or marked by a refused request")
	}
	factorCall(t, r, "PUT", path, sess, `{"required":true,"code":"`+recovery[0]+`"}`, "").want(t, "on", 200, "")
	factorCall(t, r, "PUT", path, sess, `{"required":false}`, "").want(t, "off", 200, "")
	if providerAsked(t, r, anna) {
		t.Fatal("still on")
	}
	factorCall(t, r, "PUT", path, sess, `{"required":true,"code":"`+recovery[1]+`"}`, "").want(t, "on again", 200, "")
	factorCall(t, r, "DELETE", factorPath("anna"), sess, "", "").want(t, "the factor off", 200, "")
	if providerAsked(t, r, anna) {
		t.Error("turning the factor off left it on")
	}
}

// Switching it, either way, asks the password.
func TestSwitchingTheProviderFactorAsksThePassword(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	anna, recovery := r.withSecond(t, "anna", store.RoleViewer)
	sess := r.session(t, anna, false)
	path := providerFactorPath("anna")
	factorCall(t, r, "PUT", path, sess, `{"required":true,"code":"`+recovery[0]+`"}`, "").want(t, "on", 403, "password_needed")
	factorCall(t, r, "PUT", path, sess, `{"required":false}`, "").want(t, "off", 403, "password_needed")
	if providerAsked(t, r, anna) || r.marked(t, sess) {
		t.Error("switched or marked")
	}
}
