// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A code in a running session, and the one-time code a setup takes (AP
// SecondFactor v1.12, Block 22).

import (
	"context"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

const unlockPath = "/api/v1/me/second-factor"

// unlock sends code to the unlock of bearer's session.
func (r secondRig) unlock(t *testing.T, bearer, code string) factorAnswer {
	t.Helper()
	return factorCall(t, r, "POST", unlockPath, bearer, `{"code":"`+code+`"}`, "")
}

// marked reports whether the session bearer has passed a second factor.
func (r secondRig) marked(t *testing.T, bearer string) bool {
	t.Helper()
	return sessionToken(t, r.st, bearer).Factor
}

// codeFor makes a one-time code for u.
func (r secondRig) codeFor(t *testing.T, u store.User) string {
	t.Helper()
	code, _, err := r.st.MakeSetupCode(t.Context(), u.ID, store.SetupCodeUse{})
	if err != nil {
		t.Fatal(err)
	}
	return code
}

// limitedRig is a rig whose marked capability is setpoint, which an
// operator holds.
func limitedRig(t *testing.T, mods ...func(*Options)) secondRig {
	t.Helper()
	r := newSecondRig(t, append(mods, passwordNotAsked)...)
	requireFactor(t, r.st, "setpoint")
	return r
}

// The app's code and a recovery code each unlock a limited session of a
// user with a factor.
func TestUnlockWithTheFactor(t *testing.T) {
	t.Parallel()
	r := limitedRig(t)
	u, recovery := r.withSecond(t, "anna", store.RoleOperator)
	for what, code := range map[string]string{"the app's code": r.code(0), "a recovery code": strings.ToUpper(recovery[0])} {
		sess := r.session(t, u, false)
		if me := r.me(t, sess); len(me.Withheld) == 0 {
			t.Fatal("the session is not limited")
		}
		a := r.unlock(t, sess, code)
		a.want(t, what, 200, "")
		if a.SetupCode != "" {
			t.Errorf("%s: a one-time code beside it: %s", what, a.text)
		}
		if me := r.me(t, sess); len(me.Withheld) != 0 || !r.marked(t, sess) {
			t.Errorf("%s: still limited: %v", what, me.Withheld)
		}
	}
}

// A wrong code unlocks nothing, counts against the factor and in the log;
// a factor closed to codes takes a recovery code alone, and a lost one
// nothing.
func TestUnlockRefusals(t *testing.T) {
	t.Parallel()
	r := limitedRig(t, func(o *Options) { o.AuthFailures = 100 })
	u, recovery := r.withSecond(t, "anna", store.RoleOperator)
	sess := r.session(t, u, false)
	r.unlock(t, sess, r.wrongCode()).want(t, "a wrong code", 403, "2fa_code_wrong")
	r.unlock(t, sess, "aaaaa-aaaaa").want(t, "a wrong recovery code", 403, "2fa_code_wrong")
	factorCall(t, r, "POST", unlockPath, sess, `{}`, "").want(t, "no code", 400, "")
	f, _, _ := r.st.Factor(t.Context(), u.ID)
	if f.Failures != 2 {
		t.Errorf("%d failures counted, want 2", f.Failures)
	}
	testkit.Eventually(t, "the log's line", func() bool {
		_, text := callAPI(t, r.ts, "GET", "/api/v1/log?kind=login_failed", "secret", "")
		return strings.Contains(strings.Join(strings.Fields(text), ""), `"step":"code"`)
	})
	for range store.FactorMaxFailures - f.Failures {
		if _, err := r.st.FactorFailed(t.Context(), f.UUID); err != nil {
			t.Fatal(err)
		}
	}
	r.unlock(t, sess, r.code(0)).want(t, "an app's code of a closed factor", 403, "2fa_codes_closed")
	if r.marked(t, sess) {
		t.Fatal("unlocked")
	}
	r.unlock(t, sess, recovery[0]).want(t, "a recovery code of a closed factor", 200, "")

	other := r.session(t, u, false)
	if _, err := storekit.Raw(t, r.st).Exec(`UPDATE user_factors SET secret = 'lost', recovery_key = 'lost' WHERE user_id = ?`, u.ID); err != nil {
		t.Fatal(err)
	}
	r.unlock(t, other, recovery[1]).want(t, "a lost factor", 403, "2fa_factor_lost")
	if r.marked(t, other) {
		t.Error("unlocked")
	}
}

// The lockout holds the unlock, a factor's code and a one-time code alike:
// once locked out, the right one is refused. The user's is the one that
// counts here, a good token lifting the address's.
func TestUnlockLocksOut(t *testing.T) {
	t.Parallel()
	r := limitedRig(t, func(o *Options) { o.AuthFailures = 3 })
	anna, _ := r.withSecond(t, "anna", store.RoleOperator)
	sess := r.session(t, anna, false)
	for range 3 {
		r.unlock(t, sess, r.wrongCode()).want(t, "a wrong code", 403, "2fa_code_wrong")
	}
	r.unlock(t, sess, r.code(0)).want(t, "the right one, locked out", 429, "user_locked_out")

	bert := r.withPassword(t, "bert", store.RoleOperator)
	code := r.codeFor(t, bert)
	berts := r.session(t, bert, false)
	for range 3 {
		r.unlock(t, berts, "aaaaa-aaaaa").want(t, "a wrong one-time code", 403, "2fa_setup_code_wrong")
	}
	r.unlock(t, berts, code).want(t, "the right one-time code, locked out", 429, "user_locked_out")
	if r.marked(t, sess) || r.marked(t, berts) {
		t.Error("unlocked")
	}
}

// A one-time code unlocks one session of a user without a factor, and the
// answer holds the next one, which unlocks the next.
func TestUnlockWithAOneTimeCode(t *testing.T) {
	t.Parallel()
	r := limitedRig(t)
	anna := r.withPassword(t, "anna", store.RoleOperator)
	code := r.codeFor(t, anna)
	first, second := r.session(t, anna, false), r.session(t, anna, false)
	r.unlock(t, first, "aaaaa-aaaaa").want(t, "a wrong code", 403, "2fa_setup_code_wrong")
	if c, _, _ := r.st.SetupCodeOf(t.Context(), anna.ID); c.Failures != 1 {
		t.Errorf("%d failures counted against the code", c.Failures)
	}
	a := r.unlock(t, first, code)
	a.want(t, "the code", 200, "")
	if a.SetupCode == "" || a.SetupCode == code || !r.codeIs(t, anna, a.SetupCode) || !strings.Contains(a.text, "setup_code_expires_at") {
		t.Fatalf("the next code: %s", a.text)
	}
	if !r.marked(t, first) || len(r.me(t, first).Withheld) != 0 || r.marked(t, second) {
		t.Error("want the first session unlocked and no other")
	}
	r.unlock(t, second, code).want(t, "the used code", 403, "2fa_setup_code_wrong")
	r.unlock(t, second, a.SetupCode).want(t, "the next one", 200, "")
	if !r.marked(t, second) {
		t.Error("the second session not unlocked")
	}
}

// Of several requests with one code at once one unlocks its session.
func TestUnlockOnceAtOnce(t *testing.T) {
	t.Parallel()
	r := limitedRig(t, func(o *Options) { o.AuthFailures = 100 })
	anna := r.withPassword(t, "anna", store.RoleOperator)
	code := r.codeFor(t, anna)
	var sessions []string
	for range 6 {
		sessions = append(sessions, r.session(t, anna, false))
	}
	atOnce(len(sessions), func(i int) secondAnswer {
		resp, text, err := testkit.TryRequest(r.ts.URL, "POST", unlockPath, sessions[i], `{"code":"`+code+`"}`)
		if err != nil {
			t.Error(err)
			return secondAnswer{}
		}
		return secondAnswer{status: resp.StatusCode, text: text}
	})
	n := 0
	for _, s := range sessions {
		if r.marked(t, s) {
			n++
		}
	}
	if n != 1 {
		t.Errorf("one code unlocked %d sessions", n)
	}
}

// A user with a factor unlocks with the factor alone, a code in place of
// the password not; and an API key unlocks nothing.
func TestWhoUnlocks(t *testing.T) {
	t.Parallel()
	r := limitedRig(t)
	fay, _ := r.withSecond(t, "fay", store.RoleOperator)
	code, _, err := r.st.GivePasswordCode(t.Context(), fay.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	sess := r.session(t, fay, false)
	r.unlock(t, sess, code).want(t, "a one-time code, with a factor", 403, "2fa_code_wrong")
	if r.marked(t, sess) || !r.codeIs(t, fay, code) {
		t.Error("unlocked, or the code spent")
	}
	anna := r.withPassword(t, "anna", store.RoleOperator)
	annas := r.codeFor(t, anna)
	r.unlock(t, userKeyOf(t, r.st, "anna"), annas).want(t, "an API key", 403, "2fa_own_session")
	if !r.codeIs(t, anna, annas) {
		t.Error("the code spent")
	}
}

// Setting a factor up takes the one-time code where the user needs a factor
// or has a code: from a limited session and from a key, marked or not. The
// code is spent where the factor is stored.
func TestSetupTakesTheCode(t *testing.T) {
	t.Parallel()
	r := limitedRig(t, func(o *Options) { o.AuthFailures = 100 })
	anna := r.withPassword(t, "anna", store.RoleOperator)
	path := factorPath("anna")
	sess := r.session(t, anna, false)
	key := userKeyOf(t, r.st, "anna")
	_, passedKey, err := r.st.AddKey(t.Context(), anna.ID, store.KeyOptions{Label: "marked", Factor: true})
	if err != nil {
		t.Fatal(err)
	}
	keys := readSecond(callAPI(t, r.ts, "POST", "/api/v1/login/key", passedKey, ""))
	if keys.Token == "" || !r.marked(t, keys.Token) {
		t.Fatalf("the session of a marked key: %s", keys.text)
	}
	refused := map[string]string{"a limited session": sess, "an API key": key, "a marked API key": passedKey, "a marked key's session": keys.Token}
	for what, bearer := range refused {
		factorCall(t, r, "POST", path, bearer, "", "").want(t, what+" without a code, none made", 403, "2fa_setup_code_needed")
	}
	code := r.codeFor(t, anna)
	for what, bearer := range refused {
		factorCall(t, r, "POST", path, bearer, "", "").want(t, what+" without the code", 403, "2fa_setup_code_needed")
	}
	factorCall(t, r, "POST", path, sess, `{"code":"aaaaa-aaaaa"}`, "").want(t, "a wrong code", 403, "2fa_setup_code_wrong")
	if c, _, _ := r.st.SetupCodeOf(t.Context(), anna.ID); c.Failures != 1 {
		t.Errorf("%d failures counted against the code", c.Failures)
	}
	start := factorCall(t, r, "POST", path, sess, `{"code":"`+code+`"}`, "")
	start.want(t, "the code", 200, "")
	if !r.codeIs(t, anna, code) {
		t.Fatal("spent by the start")
	}
	// replaced while the secret waits
	next := r.codeFor(t, anna)
	put := func(secret string) factorAnswer {
		return factorCall(t, r, "PUT", path, sess, `{"code":"`+r.codeFrom(t, secret, 0)+`"}`, "")
	}
	put(start.Secret).want(t, "the code replaced meanwhile", 403, "2fa_setup_code_wrong")
	if hasFactor(t, r.st, "anna") || !r.codeIs(t, anna, next) {
		t.Fatal("stored, or the new code spent")
	}
	start = factorCall(t, r, "POST", path, sess, `{"code":"`+next+`"}`, "")
	start.want(t, "the new code", 200, "")
	put(start.Secret).want(t, "the first code of the secret", 200, "")
	if _, has, _ := r.st.SetupCodeOf(t.Context(), anna.ID); has || !hasFactor(t, r.st, "anna") || !r.marked(t, sess) {
		t.Error("want the factor, the session marked and the code spent")
	}
}

// A marked session of a sign-in sets a factor up without a code; a user who
// needs none takes one only where a code was made for them.
func TestSetupWithoutTheCode(t *testing.T) {
	t.Parallel()
	r := limitedRig(t)
	anna := r.withPassword(t, "anna", store.RoleOperator)
	r.codeFor(t, anna)
	factorCall(t, r, "POST", factorPath("anna"), r.session(t, anna, true), "", "").want(t, "a marked session", 200, "")
	vera := r.withPassword(t, "vera", store.RoleViewer)
	sess := r.session(t, vera, false)
	factorCall(t, r, "POST", factorPath("vera"), sess, "", "").want(t, "a user who needs none", 200, "")
	r.codeFor(t, vera)
	factorCall(t, r, "POST", factorPath("vera"), sess, "", "").want(t, "with a code made for them", 403, "2fa_setup_code_needed")
}

// A user who signs in only through a provider sets a factor up without a
// code, in any session, as long as none was ever made for them (D110-C),
// and makes none of their own.
func TestProviderUserSetsUpWithoutACode(t *testing.T) {
	t.Parallel()
	r := limitedRig(t)
	p, err := r.st.AddProvider(t.Context(), store.AuthProvider{Key: "cloud", Issuer: "https://cloud.example.com", ClientID: "massimo", Enabled: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	add := func(name string) store.User {
		u, err := r.st.AddUser(t.Context(), store.User{Name: name, Role: store.RoleOperator}, "", 0)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := r.st.LinkIdentity(t.Context(), u.ID, p.ID, "sub-"+name, store.IdentityDetails{}); err != nil {
			t.Fatal(err)
		}
		return u
	}
	pia := add("pia")
	first, later := r.session(t, pia, false), r.session(t, pia, false)
	for what, sess := range map[string]string{"a first session": first, "a later one": later} {
		if !r.me(t, sess).SetupWithoutCode {
			t.Errorf("%s: me does not say so", what)
		}
		factorCall(t, r, "POST", factorPath("pia"), sess, "", "").want(t, what, 200, "")
	}
	start := factorCall(t, r, "POST", factorPath("pia"), later, "", "")
	r.wantCode(t, "a code of their own", "POST", codePath("pia"), later, "", 403, "2fa_code_not_own")
	// a code made while the secret waits holds it up
	r.codeFor(t, pia)
	factorCall(t, r, "PUT", factorPath("pia"), later, `{"code":"`+r.codeFrom(t, start.Secret, 0)+`"}`, "").want(t, "a code made meanwhile", 403, "2fa_setup_code_needed")
	if hasFactor(t, r.st, "pia") {
		t.Fatal("stored")
	}
	if r.me(t, later).SetupWithoutCode {
		t.Error("me still says so")
	}
	factorCall(t, r, "POST", factorPath("pia"), later, "", "").want(t, "once a code was made", 403, "2fa_setup_code_needed")
	// also after its row went
	if _, err := storekit.Raw(t, r.st).Exec(`DELETE FROM setup_codes WHERE user_id = ?`, pia.ID); err != nil {
		t.Fatal(err)
	}
	factorCall(t, r, "POST", factorPath("pia"), later, "", "").want(t, "after its row went", 403, "2fa_setup_code_needed")

	// a user with a password too signs in not only through the provider
	pat := r.withPassword(t, "pat", store.RoleOperator)
	if _, err := r.st.LinkIdentity(t.Context(), pat.ID, p.ID, "sub-pat", store.IdentityDetails{}); err != nil {
		t.Fatal(err)
	}
	factorCall(t, r, "POST", factorPath("pat"), r.session(t, pat, false), "", "").want(t, "a user with a password and a provider", 403, "2fa_setup_code_needed")

	// a user with keys alone signs in through no provider
	kai := r.withPassword(t, "kai", store.RoleOperator)
	if err := r.st.SetPassword(t.Context(), "kai", "", 0); err != nil {
		t.Fatal(err)
	}
	factorCall(t, r, "POST", factorPath("kai"), r.session(t, kai, false), "", "").want(t, "a user without a password or a provider", 403, "2fa_setup_code_needed")
}

// A user who had a password does not become one of a provider alone by
// removing it: with the password, a thief could else remove it and set a
// factor up without the code, on a linked account or on their own, linked
// before or after (ANALYSIS ReviewThree, M1).
func TestPasswordRemovedStillTakesTheCode(t *testing.T) {
	t.Parallel()
	r := limitedRig(t)
	p, err := r.st.AddProvider(t.Context(), store.AuthProvider{Key: "cloud", Issuer: "https://cloud.example.com", ClientID: "massimo", Enabled: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	link := func(u store.User) {
		t.Helper()
		if _, err := r.st.LinkIdentity(t.Context(), u.ID, p.ID, "sub-"+u.Name, store.IdentityDetails{}); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct {
		name       string
		linkBefore bool
	}{{"pat", true}, {"lee", false}} {
		u := r.withPassword(t, c.name, store.RoleOperator)
		if c.linkBefore {
			link(u)
		}
		sess := r.session(t, u, false)
		factorCall(t, r, "POST", factorPath(c.name), sess, "", "").want(t, c.name+": with the password", 403, "2fa_setup_code_needed")
		r.wantCode(t, c.name+": the password removed", "PUT", "/api/v1/users/"+c.name, sess, `{"password":"","current_password":"`+secondPassword+`"}`, 200, "")
		if !c.linkBefore {
			link(u)
		}
		if r.me(t, sess).SetupWithoutCode {
			t.Errorf("%s: me says a code is not needed", c.name)
		}
		factorCall(t, r, "POST", factorPath(c.name), sess, "", "").want(t, c.name+": once it is removed", 403, "2fa_setup_code_needed")
	}
}

// Nor does one whose password was removed for everybody (massimo user
// remove-passwords and end-keys), in a session made since (ANALYSIS
// ReviewThree, M1).
func TestPasswordsRemovedForAllStillTakeTheCode(t *testing.T) {
	t.Parallel()
	for name, remove := range map[string]func(context.Context, *store.Store) error{
		"passwords": func(ctx context.Context, st *store.Store) error { _, err := st.RemoveAllPasswords(ctx); return err },
		"keys":      func(ctx context.Context, st *store.Store) error { _, err := st.EndAllKeys(ctx, ""); return err },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := limitedRig(t)
			p, err := r.st.AddProvider(t.Context(), store.AuthProvider{Key: "cloud", Issuer: "https://cloud.example.com", ClientID: "massimo", Enabled: true}, 0)
			if err != nil {
				t.Fatal(err)
			}
			u := r.withPassword(t, "pat", store.RoleOperator)
			if _, err := r.st.LinkIdentity(t.Context(), u.ID, p.ID, "sub-pat", store.IdentityDetails{}); err != nil {
				t.Fatal(err)
			}
			if err := remove(t.Context(), r.st); err != nil {
				t.Fatal(err)
			}
			sess := r.session(t, u, false)
			if r.me(t, sess).SetupWithoutCode {
				t.Error("me says a code is not needed")
			}
			factorCall(t, r, "POST", factorPath("pat"), sess, "", "").want(t, "once it is removed", 403, "2fa_setup_code_needed")
		})
	}
}

// A proof of the password given with the factor's code marks the session
// that redeems it; one without a code marks nothing.
func TestAProofWithTheCodeMarks(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	requireFactor(t, r.st, "setpoint")
	olga, recovery := r.withSecond(t, "olga", store.RoleOwner)
	proof := func(code string) string {
		t.Helper()
		step := pendingFor(t, r.ts, "olga", `,"purpose":"proof"`)
		a := answerSecond(t, r.ts, step.Pending, "code", code)
		if a.Proof == "" {
			t.Fatalf("the proof: %d %s", a.status, a.text)
		}
		return a.Proof
	}
	// in the header, as every asked change takes it
	sess := r.session(t, olga, false)
	factorCall(t, r, "PUT", "/api/v1/users/olga", sess, `{"password":"`+chosenPassword+`"}`, proof(recovery[0])).want(t, "the password changed", 200, "")
	if !r.marked(t, sess) {
		t.Error("the session that redeemed the proof is not marked")
	}
}

// A proof given without a code marks nothing: a user who has a factor by
// now gave none for it.
func TestAProofWithoutACodeMarksNothing(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	anna := r.withPassword(t, "anna", store.RoleViewer)
	sess := r.session(t, anna, false)
	proof := proofFor(t, r.s, anna.ID)
	if _, err := r.st.SetFactor(t.Context(), anna.ID, secondSecret, 0); err != nil {
		t.Fatal(err)
	}
	factorCall(t, r, "PUT", "/api/v1/users/anna", sess, `{"password":"`+chosenPassword+`"}`, proof).want(t, "the password changed", 200, "")
	if r.marked(t, sess) {
		t.Error("marked by a proof without a code")
	}
}

// A limited session is shown no address, its own among them; the user's API
// key, which is no limited session, reads them.
func TestLimitedSessionReadsNoAddress(t *testing.T) {
	t.Parallel()
	r := limitedRig(t)
	u, _ := r.withSecond(t, "anna", store.RoleOperator)
	if _, err := r.st.SetEmail(t.Context(), u.ID, "anna@example.org", time.Now(), 0); err != nil {
		t.Fatal(err)
	}
	_, key, err := r.st.AddToken(t.Context(), u.ID, store.TokenAPI, "script", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	// and a linked account, on which an address stands
	if _, err := r.st.AddProvider(t.Context(), store.AuthProvider{Key: "cloud", Name: "Cloud", Issuer: "https://idp.example.com", ClientID: "massimo"}, 0); err != nil {
		t.Fatal(err)
	}
	linked, err := r.st.AddIdentity(t.Context(), u.ID, "cloud", "linked.anna@example.org", 0)
	if err != nil {
		t.Fatal(err)
	}
	if took, err := r.st.ProviderEmail(t.Context(), u.ID, linked.ID, "anna@example.org", time.Now()); err != nil {
		t.Fatal(took, err)
	}
	sess := r.session(t, u, false)
	for _, path := range []string{"/api/v1/me/profile/identities", "/api/v1/users/anna/identities"} {
		code, text := callAPI(t, r.ts, "GET", path, sess, "")
		if code != 200 || strings.Contains(text, "anna@example.org") {
			t.Errorf("%s of a limited session: %d %s", path, code, text)
		}
		if code, text := callAPI(t, r.ts, "GET", path, key, ""); code != 200 || !strings.Contains(text, "linked.anna@example.org") || !strings.Contains(squeezed(text), `"addresses":["anna@example.org"]`) {
			t.Errorf("%s with the user's key: %d %s", path, code, text)
		}
	}
	for _, path := range []string{"/api/v1/me/profile", "/api/v1/users/anna"} {
		code, text := callAPI(t, r.ts, "GET", path, sess, "")
		if code != 200 || strings.Contains(text, "anna@example.org") || strings.Contains(text, `"email":true`) {
			t.Errorf("%s of a limited session: %d %s", path, code, text)
		}
		if code, text := callAPI(t, r.ts, "GET", path, key, ""); code != 200 || !strings.Contains(text, "anna@example.org") {
			t.Errorf("%s with the user's key: %d %s", path, code, text)
		}
	}
}
