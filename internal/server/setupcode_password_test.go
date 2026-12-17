// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A one-time code in place of a password (AP SecondFactor v1.12, Block 23).

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// chosenPassword is the password a sign-in by a code chooses.
const chosenPassword = "placeholder-pass-2"

// codeRig is a server whose owner, olga, is signed in, with the password
// not asked again.
type codeRig struct {
	marksRig
	owner string
}

func newCodeRig(t *testing.T, mods ...func(*Options)) codeRig {
	t.Helper()
	r := newSecondRig(t, append(mods, passwordNotAsked)...)
	olga, _ := r.withSecond(t, "olga", store.RoleOwner)
	m := marksRig{secondRig: r, olga: olga}
	return codeRig{marksRig: m, owner: m.session(t, olga, true)}
}

// user is the user of name.
func (r secondRig) user(t *testing.T, name string) store.User {
	t.Helper()
	u, ok, err := r.st.User(t.Context(), name)
	if err != nil || !ok {
		t.Fatalf("user %s: %v %v", name, ok, err)
	}
	return u
}

// newCodeUser adds a user with a one-time code in place of a password, as
// the owner, and returns the code.
func (r codeRig) newCodeUser(t *testing.T, name, role string) (store.User, string) {
	t.Helper()
	status, text := callAPI(t, r.ts, "POST", "/api/v1/users", r.owner, `{"name":"`+name+`","role":"`+role+`","one_time_code":true}`)
	var a struct {
		Code    string `json:"setup_code"`
		Ends    string `json:"setup_code_expires_at"`
		HasPass bool   `json:"has_password"`
	}
	json.Unmarshal([]byte(text), &a)
	if status != 201 || a.Code == "" || a.Ends == "" || a.HasPass {
		t.Fatalf("the new user %s: %d %s", name, status, text)
	}
	return r.user(t, name), a.Code
}

// passwordCode gives name a code in place of its password, as bearer.
func (r secondRig) passwordCode(t *testing.T, bearer, name string) string {
	t.Helper()
	a := factorCall(t, r, "POST", codePath(name), bearer, `{"replaces_password":true}`, "")
	if a.status != 200 || a.SetupCode == "" {
		t.Fatalf("a code in place of the password of %s: %d %s", name, a.status, a.text)
	}
	return a.SetupCode
}

// loginWithCode is POST /api/v1/login/code.
func (r secondRig) loginWithCode(t *testing.T, name, code string) secondAnswer {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"user": name, "code": code})
	return readSecond(callAPI(t, r.ts, "POST", "/api/v1/login/code", "", string(b)))
}

// atStep fails the test unless a is a pending step asking for second, and
// no session.
func atStep(t *testing.T, what string, a secondAnswer, second string) secondAnswer {
	t.Helper()
	if a.status != 200 || a.Second != second || a.Pending == "" || a.Token != "" || a.SetupCode != "" || a.RecoveryCodes != nil {
		t.Fatalf("%s: want the step %q, got %d %s", what, second, a.status, a.text)
	}
	return a
}

// passwordStepWith signs name in with code, which must ask a new password.
func (r secondRig) passwordStepWith(t *testing.T, name, code string) secondAnswer {
	t.Helper()
	return atStep(t, "the code of "+name, r.loginWithCode(t, name, code), "password")
}

// choose answers a pending step with the fields.
func (r secondRig) choose(t *testing.T, step secondAnswer, fields map[string]any) secondAnswer {
	t.Helper()
	b := map[string]any{"pending": step.Pending}
	for k, v := range fields {
		b[k] = v
	}
	text, _ := json.Marshal(b)
	return readSecond(callAPI(t, r.ts, "POST", "/api/v1/login/second", "", string(text)))
}

var (
	typed  = map[string]any{"password": chosenPassword}
	stay   = map[string]any{"new_code": true}
	skipIt = map[string]any{"skip": true}
)

// wantSession fails the test unless a is a session, marked or not.
func (r secondRig) wantSession(t *testing.T, what string, a secondAnswer, marked bool) {
	t.Helper()
	if a.status != 200 || a.Token == "" {
		t.Fatalf("%s: want a session, got %d %s", what, a.status, a.text)
	}
	if got := sessionToken(t, r.st, a.Token).Factor; got != marked {
		t.Errorf("%s: marked %v, want %v", what, got, marked)
	}
}

// passwordWorks reports whether password signs name in far enough to be
// the right one: a session or a further step.
func (r secondRig) passwordWorks(t *testing.T, name, password string) bool {
	t.Helper()
	status, text := callAPI(t, r.ts, "POST", "/api/v1/login", "", `{"user":"`+name+`","password":"`+password+`"}`)
	if status != 200 && status != 401 {
		t.Fatalf("the password of %s: %d %s", name, status, text)
	}
	return status == 200
}

// A new user has no password and a code: it signs in with the code, asks
// to register a password, and chooses it by the record the browser makes;
// nothing is spent before, and the session is not marked (D113-C).
func TestNewUserSignsInWithACode(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t)
	nina, code := r.newCodeUser(t, "nina", store.RoleViewer)
	if r.passwordWorks(t, "nina", chosenPassword) {
		t.Fatal("a password that was never set")
	}
	step := r.passwordStepWith(t, "nina", strings.ToUpper(code))
	c := opaqueClient(t)
	req, err := c.RegistrationInit([]byte(chosenPassword))
	if err != nil {
		t.Fatal(err)
	}
	asked := r.choose(t, step, map[string]any{"request": opaqueB64.EncodeToString(req.Serialize())})
	var out struct{ Response, KSF string }
	if err := json.Unmarshal([]byte(asked.text), &out); err != nil || asked.status != 200 || out.Response == "" || out.KSF != store.OpaqueKSF || asked.Token != "" {
		t.Fatalf("the registration: %d %s", asked.status, asked.text)
	}
	if !r.codeIs(t, nina, code) || r.user(t, "nina").HasPassword {
		t.Fatal("the request spent or stored something")
	}
	b, _ := opaqueB64.DecodeString(out.Response)
	resp, err := c.Deserialize.RegistrationResponse(b)
	if err != nil {
		t.Fatal(err)
	}
	rec, _, err := c.RegistrationFinalize(resp, nil, nil, opaqueOptions(t))
	if err != nil {
		t.Fatal(err)
	}
	a := r.choose(t, step, map[string]any{"record": opaqueB64.EncodeToString(rec.Serialize()), "ksf": out.KSF})
	r.wantSession(t, "the record", a, false)
	if u := r.user(t, "nina"); !u.HasPassword || u.AuthVersion != 2 {
		t.Errorf("the user after: %+v", u)
	}
	if _, has, _ := r.st.SetupCodeOf(t.Context(), nina.ID); has {
		t.Error("a code stayed")
	}
	if _, status, body := opaqueSignIn(t, r.ts, "nina", chosenPassword, ""); status != 200 {
		t.Errorf("the sign-in with the password chosen: %d %s", status, body)
	}
	wantRefused(t, "the used code", r.loginWithCode(t, "nina", code), 403, "2fa_setup_code_wrong")
}

// A password given as it is is checked as every new one: a common one is
// refused, and the code stays good.
func TestCodeThenTypedPassword(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t)
	anna := r.withPassword(t, "anna", store.RoleViewer)
	old := r.session(t, anna, false)
	key := userKeyOf(t, r.st, "anna")
	code := r.passwordCode(t, r.owner, "anna")
	if status, _ := callAPI(t, r.ts, "GET", "/api/v1/me", old, ""); status != 401 {
		t.Errorf("her session after the reset: %d", status)
	}
	if status, _ := callAPI(t, r.ts, "GET", "/api/v1/me", key, ""); status != 200 {
		t.Errorf("her key after the reset: %d", status)
	}
	if r.passwordWorks(t, "anna", secondPassword) || r.user(t, "anna").HasPassword {
		t.Fatal("the old password still there")
	}
	step := r.passwordStepWith(t, "anna", code)
	for _, bad := range []string{"password1", "short", "anna-anna-anna"} {
		if a := r.choose(t, step, map[string]any{"password": bad}); a.status != 400 || a.Token != "" {
			t.Errorf("%q: %d %s", bad, a.status, a.text)
		}
	}
	if !r.codeIs(t, anna, code) || r.user(t, "anna").HasPassword {
		t.Fatal("a refused password spent or stored something")
	}
	r.wantSession(t, "a good password", r.choose(t, step, typed), false)
	if !r.passwordWorks(t, "anna", chosenPassword) {
		t.Error("the password chosen does not sign in")
	}
}

// Instead of a password the user takes a new code, which stands in its
// place as the one before did.
func TestStayingWithCodes(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t)
	nina, code := r.newCodeUser(t, "nina", store.RoleViewer)
	a := r.choose(t, r.passwordStepWith(t, "nina", code), stay)
	r.wantSession(t, "a new code", a, false)
	if a.SetupCode == "" || !r.codeIs(t, nina, a.SetupCode) || r.user(t, "nina").HasPassword {
		t.Fatalf("the next code: %s", a.text)
	}
	wantRefused(t, "the used code", r.loginWithCode(t, "nina", code), 403, "2fa_setup_code_wrong")
	r.passwordStepWith(t, "nina", a.SetupCode)
}

// Where the user needs a factor the step that sets one up follows: set up
// there, or skipped with one code for later.
func TestCodeThenFactor(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t)
	requireFactor(t, r.st, "setpoint")

	_, code := r.newCodeUser(t, "set", store.RoleOperator)
	setup := r.choose(t, r.passwordStepWith(t, "set", code), typed)
	wantSetup(t, "after the password", setup)
	if setup.Reset != nil || r.user(t, "set").HasPassword {
		t.Fatalf("before the factor: %s", setup.text)
	}
	a := r.choose(t, setup, map[string]any{"code": r.codeFrom(t, setup.Secret, 0)})
	r.wantSession(t, "the factor", a, true)
	if len(a.RecoveryCodes) != store.RecoveryCodeCount || a.SetupCode != "" || !hasFactor(t, r.st, "set") || !r.passwordWorks(t, "set", chosenPassword) {
		t.Errorf("the factor set up: %s", a.text)
	}

	// after a password, skip makes a code for later, asked at no sign-in
	later, code := r.newCodeUser(t, "later", store.RoleOperator)
	a = r.choose(t, r.choose(t, r.passwordStepWith(t, "later", code), typed), skipIt)
	r.wantSession(t, "skip", a, false)
	if c, has, _ := r.st.SetupCodeOf(t.Context(), later.ID); !has || c.AtSignIn || c.ReplacesPassword || !r.codeIs(t, later, a.SetupCode) {
		t.Errorf("the code for later: %+v", c)
	}
	status, text := callAPI(t, r.ts, "POST", "/api/v1/login", "", `{"user":"later","password":"`+chosenPassword+`"}`)
	r.wantSession(t, "the next sign-in", readSecond(status, text), false)

	// after new_code, skip makes no further one
	both, code := r.newCodeUser(t, "both", store.RoleOperator)
	setup = r.choose(t, r.passwordStepWith(t, "both", code), stay)
	wantSetup(t, "after new_code", setup)
	a = r.choose(t, setup, skipIt)
	r.wantSession(t, "skip", a, false)
	if c, has, _ := r.st.SetupCodeOf(t.Context(), both.ID); !has || !c.ReplacesPassword || !r.codeIs(t, both, a.SetupCode) {
		t.Errorf("the one code: %+v %s", c, a.text)
	}

	// new_code and a factor: recovery codes and the next code
	all, code := r.newCodeUser(t, "all", store.RoleOperator)
	setup = r.choose(t, r.passwordStepWith(t, "all", code), stay)
	a = r.choose(t, setup, map[string]any{"code": r.codeFrom(t, setup.Secret, 0)})
	r.wantSession(t, "new_code and a factor", a, true)
	if len(a.RecoveryCodes) != store.RecoveryCodeCount || !r.codeIs(t, all, a.SetupCode) {
		t.Errorf("both shown: %s", a.text)
	}
}

// A user with a factor is asked its code first (D112-A); the one-time code
// is spent only at the end.
func TestCodeInPlaceOfThePasswordAsksTheFactor(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t)
	fay, recovery := r.withSecond(t, "fay", store.RoleViewer)
	code := r.passwordCode(t, r.owner, "fay")
	step := atStep(t, "the code", r.loginWithCode(t, "fay", code), "code")
	for what, f := range map[string]map[string]any{"new_code": stay, "a password": typed, "skip": skipIt} {
		if a := r.choose(t, step, f); a.status != 400 || a.Token != "" {
			t.Errorf("%s before the factor: %d %s", what, a.status, a.text)
		}
	}
	wantRefused(t, "a wrong app code", r.choose(t, step, map[string]any{"code": r.wrongCode()}), 401, "2fa_wrong")
	if !r.codeIs(t, fay, code) {
		t.Fatal("the code spent by a wrong app code")
	}
	next := atStep(t, "a recovery code", r.choose(t, step, map[string]any{"code": recovery[0]}), "password")
	if next.Pending != step.Pending || !r.codeIs(t, fay, code) {
		t.Fatalf("after the factor: %s", next.text)
	}
	if a := r.choose(t, next, map[string]any{"code": r.code(0)}); a.status != 400 {
		t.Errorf("a code at the password's step: %d %s", a.status, a.text)
	}
	r.wantSession(t, "the password", r.choose(t, next, typed), true)
	if !hasFactor(t, r.st, "fay") {
		t.Error("the factor went")
	}
	status, text := callAPI(t, r.ts, "POST", "/api/v1/login", "", `{"user":"fay","password":"`+chosenPassword+`"}`)
	wantPending(t, "the next sign-in", readSecond(status, text))
}

// With the factor reset too, the one code signs in alone, and the factor
// is set up again or put off; the code for later is then asked beside the
// password (D103-A).
func TestPasswordAndFactorReset(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t)
	r.withSecond(t, "anna", store.RoleViewer)
	first := r.passwordCode(t, r.owner, "anna")
	code := r.resetBy(t, r.owner, "anna")
	wantRefused(t, "the code before the reset", r.loginWithCode(t, "anna", first), 403, "2fa_setup_code_wrong")
	setup := r.choose(t, r.passwordStepWith(t, "anna", code), typed)
	wantSetup(t, "after the password", setup)
	if setup.Reset == nil || setup.Reset.By != "olga" {
		t.Errorf("the reset shown: %s", setup.text)
	}
	a := r.choose(t, setup, skipIt)
	r.wantSession(t, "skip", a, false)
	status, text := callAPI(t, r.ts, "POST", "/api/v1/login", "", `{"user":"anna","password":"`+chosenPassword+`"}`)
	wantCodeStep(t, "the next sign-in", readSecond(status, text))
}

// POST /api/v1/login/code judges only a code that stands for a password;
// every other case is one refusal, which counts in the lockout and never
// against the code.
func TestLoginCodeRefusesAllElseAlike(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t, func(o *Options) { o.AuthFailures = 100 })
	nina, code := r.newCodeUser(t, "nina", store.RoleViewer)
	_, resets := r.resetUser(t, "reset", store.RoleViewer)
	setupUser := r.withPassword(t, "setup", store.RoleViewer)
	setups, _, err := r.st.MakeSetupCode(t.Context(), setupUser.ID, store.SetupCodeUse{})
	if err != nil {
		t.Fatal(err)
	}
	_, expired := r.newCodeUser(t, "old", store.RoleViewer)
	if _, err := storekit.Raw(t, r.st).Exec(`UPDATE setup_codes SET expires_at = '2000-01-01T00:00:00Z' WHERE user_id = ?`, r.user(t, "old").ID); err != nil {
		t.Fatal(err)
	}
	r.withPassword(t, "none", store.RoleViewer)
	bodies := map[string]bool{}
	for what, c := range map[string][2]string{
		"a reset's code":       {"reset", resets},
		"a setup code":         {"setup", setups},
		"no code":              {"none", code},
		"another's code":       {"reset", code},
		"a wrong code":         {"nina", "aaaaa-aaaaa"},
		"an expired code":      {"old", expired},
		"no such user":         {"nobody", code},
		"the password":         {"none", secondPassword},
		"a user with a factor": {"olga", "aaaaa-aaaaa"},
	} {
		a := r.loginWithCode(t, c[0], c[1])
		wantRefused(t, what, a, 403, "2fa_setup_code_wrong")
		bodies[a.text] = true
	}
	if len(bodies) != 1 {
		t.Errorf("%d different refusals", len(bodies))
	}
	for range 40 {
		r.loginWithCode(t, "nina", "aaaaa-aaaaa")
	}
	if c, _, _ := r.st.SetupCodeOf(t.Context(), nina.ID); c.Failures != 0 {
		t.Errorf("%d failures counted against the code", c.Failures)
	}
	r.passwordStepWith(t, "nina", code)
	testkit.Eventually(t, "the failed sign-in's line", func() bool {
		_, text := callAPI(t, r.ts, "GET", "/api/v1/log?kind=login_failed&limit=5", "secret", "")
		return strings.Contains(text, "nina")
	})
}

// The lockout holds the route: once locked out, the right code is refused.
func TestLoginCodeLocksOut(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t, func(o *Options) { o.AuthFailures = 3 })
	_, code := r.newCodeUser(t, "nina", store.RoleViewer)
	for range 3 {
		wantRefused(t, "a wrong code", r.loginWithCode(t, "nina", "aaaaa-aaaaa"), 403, "2fa_setup_code_wrong")
	}
	if a := r.loginWithCode(t, "nina", code); a.status != http.StatusTooManyRequests || a.Pending != "" {
		t.Errorf("the right code when locked out: %d %s", a.status, a.text)
	}
}

// Of several sign-ins opened with one code the first to end gets a
// session, and its password is the user's.
func TestOneCodeOnePassword(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t)
	nina, code := r.newCodeUser(t, "nina", store.RoleViewer)
	var steps []secondAnswer
	for range 4 {
		steps = append(steps, r.passwordStepWith(t, "nina", code))
	}
	list := atOnce(len(steps), func(i int) secondAnswer {
		return r.postSecond(t, map[string]any{"pending": steps[i].Pending, "new_code": true})
	})
	if n := passedOf(list); n != 1 || sessionsOf(t, r.st, nina.ID) != 1 {
		t.Errorf("one code: %d answers with a session, %d sessions", n, sessionsOf(t, r.st, nina.ID))
	}
}

// A password a manager sets takes the code away (D111-B), and ends a
// sign-in that waits; after a reset the code stays for beside the password.
func TestAPasswordTakesTheCodeAway(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t)
	nina, code := r.newCodeUser(t, "nina", store.RoleViewer)
	step := r.passwordStepWith(t, "nina", code)
	if status, text := callAPI(t, r.ts, "PUT", "/api/v1/users/nina", r.owner, `{"password":"`+secondPassword+`"}`); status != 200 {
		t.Fatalf("the password: %d %s", status, text)
	}
	wantRefused(t, "the code", r.loginWithCode(t, "nina", code), 403, "2fa_setup_code_wrong")
	wantRefused(t, "the waiting step", r.choose(t, step, typed), 401, "2fa_not_started")
	if _, has, _ := r.st.SetupCodeOf(t.Context(), nina.ID); has || !r.passwordWorks(t, "nina", secondPassword) {
		t.Error("the code stayed, or the password does not work")
	}

	anna, _ := r.withSecond(t, "anna", store.RoleViewer)
	r.passwordCode(t, r.owner, "anna")
	code = r.resetBy(t, r.owner, "anna")
	if err := r.st.SetPasswordOpaque(t.Context(), "anna", secondPassword, 0); err != nil {
		t.Fatal(err)
	}
	wantRefused(t, "the code in place of the password", r.loginWithCode(t, "anna", code), 403, "2fa_setup_code_wrong")
	if c, has, _ := r.st.SetupCodeOf(t.Context(), anna.ID); !has || !c.AtSignIn || c.ReplacesPassword {
		t.Errorf("the reset's code: %v %+v", has, c)
	}
}

// A code in place of a password is made by whoever may set that password,
// by a signed-in session that is not limited, and never for oneself.
func TestWhoGivesAPasswordCode(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t)
	r.role(t, "helper", "read", "preferences", "passwords")
	r.role(t, "plain", "read")
	r.role(t, "locker", "read", "lock")
	r.role(t, "keeper", "read", "preferences", "users")
	hal := r.session(t, r.withPassword(t, "hal", "helper"), false)
	kim := r.session(t, r.withPassword(t, "kim", "keeper"), false)
	vera := r.withPassword(t, "vera", "plain")
	r.withPassword(t, "lou", "locker")
	refused := func(what, bearer, name string, status int, code string) {
		t.Helper()
		r.wantCode(t, what, "POST", codePath(name), bearer, `{"replaces_password":true}`, status, code)
	}
	refused("an API key", "secret", "vera", 403, "2fa_reset_session")
	refused("one's own", hal, "hal", 403, "2fa_code_not_own")
	refused("an owner's own", r.owner, "olga", 403, "2fa_code_not_own")
	refused("a user beyond the caller's rank", hal, "lou", 403, "role_beyond_yours")
	refused("a user without passwords", r.session(t, vera, false), "hal", 403, "")
	_, integKey := registerHA(t, r.st, []string{"read"})
	refused("an integration", integKey, "vera", 403, "")
	if !r.user(t, "vera").HasPassword {
		t.Fatal("a refused request removed the password")
	}
	r.passwordCode(t, hal, "vera")
	r.passwordCode(t, kim, "vera")
	// a code for setting a factor up follows the password too (AP
	// SecondFactor v1.20, Block 31)
	r.wantCode(t, "a setup code by a holder of passwords", "POST", codePath("vera"), hal, "", 200, "")

	r.wantCode(t, "a new user by an API key", "POST", "/api/v1/users", "secret", `{"name":"n1","one_time_code":true}`, 403, "2fa_reset_session")
	r.wantCode(t, "a code and a password", "POST", "/api/v1/users", r.owner, `{"name":"n1","one_time_code":true,"password":"`+chosenPassword+`"}`, 400, "")
	r.wantCode(t, "on a change", "PUT", "/api/v1/users/vera", r.owner, `{"one_time_code":true}`, 400, "")
	if _, ok, _ := r.st.User(t.Context(), "n1"); ok {
		t.Error("a refused request made the user")
	}
	requireFactor(t, r.st, "preferences")
	refused("a limited session", kim, "vera", 403, "2fa_full_session")
	r.wantCode(t, "a new user by a limited session", "POST", "/api/v1/users", kim, `{"name":"n1","role":"plain","one_time_code":true}`, 403, "2fa_full_session")
}

// It is asked for the password, as setting one is.
func TestAPasswordCodeAsks(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withKeeper(t, "mona")
	r.withPassword(t, "vera", store.RoleViewer)
	manager := signedInSession(t, r, "mona")
	r.clock.step(passwordFresh)
	factorCall(t, r, "POST", codePath("vera"), manager, `{"replaces_password":true}`, "").want(t, "a code", 403, "password_needed")
	factorCall(t, r, "POST", "/api/v1/users", manager, `{"name":"nina","one_time_code":true}`, "").want(t, "a new user", 403, "password_needed")
	if !r.user(t, "vera").HasPassword {
		t.Error("removed without the password asked")
	}
}

// The code signs in where the password sign-in is off, as it sends none.
func TestLoginCodeWithThePasswordSignInOff(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t)
	_, code := r.newCodeUser(t, "nina", store.RoleViewer)
	if status, text := callAPI(t, r.ts, "PUT", "/api/v1/settings", "secret", `{"auth.password_login":false}`); status != 200 {
		t.Fatalf("the setting: %d %s", status, text)
	}
	step := r.passwordStepWith(t, "nina", code)
	wantRefused(t, "a password as it is", r.choose(t, step, typed), 403, "login_password_off")
	r.wantSession(t, "the sign-in", r.choose(t, step, stay), false)
}

// Neither a code nor the password chosen is kept anywhere.
func TestPasswordCodesAreKeptNowhere(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t)
	_, first := r.newCodeUser(t, "nina", store.RoleViewer)
	a := r.choose(t, r.passwordStepWith(t, "nina", first), stay)
	r.wantSession(t, "a new code", a, false)
	second := r.passwordCode(t, r.owner, "nina")
	r.loginWithCode(t, "nina", "zzzzz-zzzzz")
	r.wantSession(t, "a password", r.choose(t, r.passwordStepWith(t, "nina", second), typed), false)
	testkit.Eventually(t, "the audit's rows", func() bool {
		_, text := callAPI(t, r.ts, "GET", "/api/v1/audit?limit=100", "secret", "")
		return strings.Count(text, "/api/v1/login/second") >= 2
	})
	if err := r.st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	_, audit := callAPI(t, r.ts, "GET", "/api/v1/audit?limit=100", "secret", "")
	_, log := callAPI(t, r.ts, "GET", "/api/v1/log?limit=200", "secret", "")
	everything := audit + log + storeText(t, r.st)
	for _, secret := range []string{first, a.SetupCode, second, "zzzzz-zzzzz", chosenPassword} {
		for _, form := range []string{secret, strings.ReplaceAll(secret, "-", "")} {
			if secret == "" || strings.Contains(everything, form) {
				t.Errorf("%q is kept", form)
			}
		}
	}
}

// A sign-in whose code stood for the password leaves the marked
// capabilities off (D113-C): the code it showed unlocks the session, which
// then shows the next, and a factor set up does too.
func TestACodeSignInIsLimitedUntilTheNextCode(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t)
	requireFactor(t, r.st, "setpoint")
	_, code := r.newCodeUser(t, "nina", store.RoleOperator)
	a := r.choose(t, r.choose(t, r.passwordStepWith(t, "nina", code), stay), skipIt)
	r.wantSession(t, "skipped", a, false)
	status, text := callAPI(t, r.ts, "GET", "/api/v1/me", a.Token, "")
	if status != 200 || !strings.Contains(text, `"withheld"`) {
		t.Fatalf("not limited: %d %s", status, text)
	}
	status, text = callAPI(t, r.ts, "POST", unlockPath, a.Token, `{"code":"`+a.SetupCode+`"}`)
	if status != 200 || !strings.Contains(text, `"setup_code"`) {
		t.Fatalf("the unlock by the code shown: %d %s", status, text)
	}
	r.wantSession(t, "unlocked", a, true)
}

// The users routes say which user has an account at a provider, so that a
// user who signs in through one is told from one with keys alone (AP
// SecondFactor v1.18, Block 28).
func TestUsersSayWhoHasAProvider(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t)
	ctx := t.Context()
	anna, _ := r.newCodeUser(t, "anna", store.RoleOperator)
	r.newCodeUser(t, "bert", store.RoleOperator)
	p, err := r.st.AddProvider(ctx, store.AuthProvider{Key: "cloud", Issuer: "https://cloud.example.com", ClientID: "massimo", Enabled: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.LinkIdentity(ctx, anna.ID, p.ID, "sub-anna", store.IdentityDetails{}); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"anna": true, "bert": false} {
		status, text := callAPI(t, r.ts, "GET", "/api/v1/users/"+name, r.owner, "")
		var v struct {
			HasProvider bool `json:"has_provider"`
		}
		if json.Unmarshal([]byte(text), &v) != nil || status != 200 || v.HasProvider != want {
			t.Errorf("%s: %d %s, want has_provider %v", name, status, text, want)
		}
	}
}
