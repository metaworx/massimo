// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/base32"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/push"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
	"go.metaworx.ch/massimo/internal/totp"
)

// factorPath is the route of a user's second factor.
func factorPath(name string) string { return "/api/v1/users/" + name + "/second-factor" }

// factorAnswer is any answer of the second factor's routes.
type factorAnswer struct {
	status int
	text   string

	Enabled       bool       `json:"enabled"`
	Kind          string     `json:"kind"`
	Since         *time.Time `json:"since"`
	RecoveryLeft  *int       `json:"recovery_left"`
	SecretLost    bool       `json:"secret_lost"`
	CodesClosed   bool       `json:"codes_closed"`
	Secret        string     `json:"secret"`
	URI           string     `json:"uri"`
	QR            string     `json:"qr"`
	ExpiresAt     time.Time  `json:"expires_at"`
	RecoveryCodes []string   `json:"recovery_codes"`
	Ended         []int64    `json:"ended"`
	Code          string     `json:"code"`
}

// factorCall calls a route of the second factor; proof, where not "", goes
// in the password's header.
func factorCall(t *testing.T, r secondRig, method, path, bearer, body, proof string) factorAnswer {
	t.Helper()
	status, text := 0, ""
	if proof == "" {
		status, text = callAPI(t, r.ts, method, path, bearer, body)
	} else {
		resp, got := callWith(t, r.ts, method, path, bearer, body, map[string]string{ProofHeader: proof})
		status, text = resp.StatusCode, got
	}
	a := factorAnswer{status: status, text: text}
	json.Unmarshal([]byte(text), &a)
	return a
}

// want fails the test unless a has the status and, for a refusal, the code.
func (a factorAnswer) want(t *testing.T, what string, status int, code string) {
	t.Helper()
	if a.status != status || code != "" && a.Code != code {
		t.Errorf("%s: %d %s, want %d %q", what, a.status, a.text, status, code)
	}
}

// codeFrom is the code of the secret as an enrolment shows it, offset time
// steps from the rig's now.
func (r secondRig) codeFrom(t *testing.T, groups string, offset int64) string {
	t.Helper()
	secret, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ReplaceAll(groups, " ", ""))
	if err != nil || len(secret) != 20 {
		t.Fatalf("the secret %q: %d bytes, %v", groups, len(secret), err)
	}
	return totp.Code(secret, totp.Step(r.clock.now())+offset)
}

// withPassword adds a user of version 1 without a factor.
func (r secondRig) withPassword(t *testing.T, name, role string) store.User {
	t.Helper()
	u, err := r.st.AddUser(t.Context(), store.User{Name: name, Role: role}, secondPassword, 0)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// signedInSession signs a user without a factor in: a session with the
// password just entered on it.
func signedInSession(t *testing.T, r secondRig, name string) string {
	t.Helper()
	a := signInAs(t, r.ts, name, "")
	if a.status != 200 || a.Token == "" {
		t.Fatalf("the sign-in of %s: %d %s", name, a.status, a.text)
	}
	return a.Token
}

// passedSession signs a user with a factor of secondSecret in through both
// steps, with one of its recovery codes.
func passedSession(t *testing.T, r secondRig, name, recovery string) string {
	t.Helper()
	step := pendingFor(t, r.ts, name, "")
	a := answerSecond(t, r.ts, step.Pending, "recovery", recovery)
	if a.status != 200 || a.Token == "" {
		t.Fatalf("the second step of %s: %d %s", name, a.status, a.text)
	}
	return a.Token
}

func hasFactor(t *testing.T, st *store.Store, name string) bool {
	t.Helper()
	u, ok, err := st.User(t.Context(), name)
	if err != nil || !ok {
		t.Fatalf("user %s: %v %v", name, ok, err)
	}
	return u.HasFactor
}

// A user turns a second factor on: a secret, then its first code, which
// stores it, answers ten recovery codes once and marks the session; the
// next sign-in asks for a code.
func TestEnrolSecondFactor(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u := r.withPassword(t, "anna", store.RoleOperator)
	sess := signedInSession(t, r, "anna")
	path := factorPath("anna")

	got := factorCall(t, r, "GET", path, sess, "", "")
	if got.status != 200 || got.Enabled || got.RecoveryLeft != nil {
		t.Errorf("before: %d %s", got.status, got.text)
	}
	factorCall(t, r, "PUT", path, sess, `{"code":"123456"}`, "").want(t, "a code before a secret", 409, "second_enrol_not_started")

	start := factorCall(t, r, "POST", path, sess, "", "")
	if start.status != 200 || !strings.HasPrefix(start.URI, "otpauth://totp/Massimo:anna") || !strings.HasPrefix(start.QR, "data:image/svg+xml") ||
		!start.ExpiresAt.Equal(r.clock.now().Add(10*time.Minute)) {
		t.Fatalf("a secret: %d %s", start.status, start.text)
	}
	if hasFactor(t, r.st, "anna") {
		t.Fatal("a factor before its first code")
	}
	wrong := "000000"
	for _, o := range []int64{-1, 0, 1} {
		if r.codeFrom(t, start.Secret, o) == wrong {
			wrong = "111111"
		}
	}
	factorCall(t, r, "PUT", path, sess, `{"code":"`+wrong+`"}`, "").want(t, "a wrong first code", 403, "second_code_wrong")
	factorCall(t, r, "PUT", path, sess, `{}`, "").want(t, "no code", 400, "")
	if hasFactor(t, r.st, "anna") {
		t.Fatal("a factor after a wrong code")
	}
	other := signedInSession(t, r, "anna")
	code := r.codeFrom(t, start.Secret, 0)
	factorCall(t, r, "PUT", path, other, `{"code":"`+code+`"}`, "").want(t, "another session's code", 409, "second_enrol_not_started")

	on := factorCall(t, r, "PUT", path, sess, `{"code":"`+code+`"}`, "")
	if on.status != 200 || len(on.RecoveryCodes) != store.RecoveryCodeCount || on.Ended != nil {
		t.Fatalf("the first code: %d %s", on.status, on.text)
	}
	if !sessionToken(t, r.st, sess).Factor {
		t.Error("the enrolling session is not marked")
	}
	if sessionToken(t, r.st, other).Factor {
		t.Error("another session is marked")
	}
	factorCall(t, r, "PUT", path, sess, `{"code":"`+code+`"}`, "").want(t, "the first code again", 409, "second_enrol_not_started")
	factorCall(t, r, "POST", path, sess, "", "").want(t, "a second factor", 409, "second_exists")

	got = factorCall(t, r, "GET", path, sess, "", "")
	if got.status != 200 || !got.Enabled || got.Kind != "totp" || got.Since == nil || got.RecoveryLeft == nil || *got.RecoveryLeft != 10 ||
		got.Secret != "" || got.RecoveryCodes != nil || strings.Contains(got.text, "otpauth") {
		t.Errorf("after: %d %s", got.status, got.text)
	}
	var me meView
	if status := getJSON(t, r.ts, sess, "/api/v1/me", &me); status != 200 || me.User == nil || !me.User.SecondFactor {
		t.Errorf("/me: %d %+v", status, me.User)
	}
	var seen userView
	if status := getJSON(t, r.ts, "secret", "/api/v1/users/anna", &seen); status != 200 || !seen.SecondFactor {
		t.Errorf("the user's view: %d %+v", status, seen)
	}
	// the code of the enrolment is used, and the password asks for one now
	step := pendingFor(t, r.ts, "anna", "")
	wantRefused(t, "the enrolment's code again", answerSecond(t, r.ts, step.Pending, "code", code), 401, "second_wrong")
	r.clock.step(30 * time.Second)
	if a := answerSecond(t, r.ts, step.Pending, "code", r.codeFrom(t, start.Secret, 0)); a.status != 200 {
		t.Errorf("the next code: %d %s", a.status, a.text)
	}
	if n := sessionsOf(t, r.st, u.ID); n != 3 {
		t.Errorf("%d sessions, want the two from before and the new one", n)
	}
}

// A secret waits ten minutes for its code.
func TestEnrolSecretExpires(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withPassword(t, "anna", store.RoleOperator)
	sess := signedInSession(t, r, "anna")
	start := factorCall(t, r, "POST", factorPath("anna"), sess, "", "")
	r.clock.step(10 * time.Minute)
	factorCall(t, r, "PUT", factorPath("anna"), sess, `{"code":"`+r.codeFrom(t, start.Secret, 0)+`"}`, "").
		want(t, "a code after ten minutes", 409, "second_enrol_not_started")
	if hasFactor(t, r.st, "anna") {
		t.Error("a factor after ten minutes")
	}
}

// Turning the factor on asks for the password (D78-B): not of a session a
// password was entered on within 5 minutes, of an older one, and of an API
// key used directly, one switched to manage users too.
func TestEnrolAsksPassword(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u := r.withPassword(t, "anna", store.RoleManager)
	path := factorPath("anna")
	sess := signedInSession(t, r, "anna")
	r.clock.step(4 * time.Minute)
	factorCall(t, r, "POST", path, sess, "", "").want(t, "a session within 5 minutes", 200, "")
	r.clock.step(time.Minute)
	factorCall(t, r, "POST", path, sess, "", "").want(t, "a session past them", 403, "password_needed")
	factorCall(t, r, "POST", path, signedIn(t, r.st, "anna"), "", "").want(t, "a session never asked", 403, "password_needed")
	factorCall(t, r, "POST", path, sess, "", "made-up").want(t, "a made-up proof", 403, "password_proof_wrong")
	proof := signInAs(t, r.ts, "anna", `,"purpose":"proof"`).Proof
	factorCall(t, r, "POST", path, sess, "", proof).want(t, "a session with a proof", 200, "")

	_, key, err := r.st.AddKey(t.Context(), u.ID, store.KeyOptions{Label: "script", ManagesUsers: true,
		AllowedFrom: []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}})
	if err != nil {
		t.Fatal(err)
	}
	factorCall(t, r, "POST", path, key, "", "").want(t, "a switched key", 403, "password_needed")
	start := factorCall(t, r, "POST", path, key, "", proofFor(t, r.s, u.ID))
	start.want(t, "a key with a proof", 200, "")
	on := factorCall(t, r, "PUT", path, key, `{"code":"`+r.codeFrom(t, start.Secret, 0)+`"}`, "")
	on.want(t, "the key's first code", 200, "")
	if sessionToken(t, r.st, key).Factor {
		t.Error("an API key used directly is marked: only a session is")
	}
}

// With end_others every other session and key of the user ends, the
// calling one stays.
func TestEnrolEndsOthers(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withPassword(t, "anna", store.RoleOperator)
	other := signedInSession(t, r, "anna")
	key := userKeyOf(t, r.st, "anna")
	sess := signedInSession(t, r, "anna")
	start := factorCall(t, r, "POST", factorPath("anna"), sess, "", "")
	on := factorCall(t, r, "PUT", factorPath("anna"), sess, `{"code":"`+r.codeFrom(t, start.Secret, 0)+`","end_others":true}`, "")
	if on.status != 200 || len(on.Ended) != 2 {
		t.Fatalf("ending the others: %d %s", on.status, on.text)
	}
	for what, c := range map[string]struct {
		token string
		want  int
	}{"the calling session": {sess, 200}, "another session": {other, 401}, "a key": {key, 401}} {
		if status, _ := callAPI(t, r.ts, "GET", "/api/v1/me", c.token, ""); status != c.want {
			t.Errorf("%s: %d, want %d", what, status, c.want)
		}
	}
}

// userKeyOf makes an API key of a user in the store.
func userKeyOf(t *testing.T, st *store.Store, name string) string {
	t.Helper()
	u, ok, err := st.User(t.Context(), name)
	if err != nil || !ok {
		t.Fatalf("user %s: %v %v", name, ok, err)
	}
	_, secret, err := st.AddKey(t.Context(), u.ID, store.KeyOptions{Label: "script"})
	if err != nil {
		t.Fatal(err)
	}
	return secret
}

// What a password alone gave before the enrolment is gone with it (D86-A):
// a proof of the password, and the password noted on another session.
func TestEnrolDropsEarlierProofs(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withPassword(t, "anna", store.RoleOwner)
	r.withPassword(t, "bert", store.RoleOwner)
	proof := signInAs(t, r.ts, "anna", `,"purpose":"proof"`).Proof
	berts := signInAs(t, r.ts, "bert", `,"purpose":"proof"`).Proof
	other := signedInSession(t, r, "anna")
	sess := signedInSession(t, r, "anna")
	start := factorCall(t, r, "POST", factorPath("anna"), sess, "", "")
	factorCall(t, r, "PUT", factorPath("anna"), sess, `{"code":"`+r.codeFrom(t, start.Secret, 0)+`"}`, "").want(t, "enrolment", 200, "")

	role := `{"key":"night","name":"Night","capabilities":["read"]}`
	code, text := askedWith(t, r.ts, "POST", "/api/v1/roles", signedIn(t, r.st, "anna"), role, proof)
	wantAsk(t, "a proof from before the enrolment", code, text, 403, "password_proof_wrong")
	code, text = askedWith(t, r.ts, "POST", "/api/v1/roles", other, role, "")
	wantAsk(t, "another session, its password entered before the enrolment", code, text, 403, "password_needed")
	code, text = askedWith(t, r.ts, "POST", "/api/v1/roles", signedIn(t, r.st, "bert"), role, berts)
	wantAsk(t, "another user's proof stays", code, text, 201, "")
}

// A sign-in that read the user just before its enrolment, and ends after
// it, gets neither a session nor a proof, but the pending step.
func TestSignInOvertakenByEnrolment(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	before := r.withPassword(t, "anna", store.RoleOperator)
	if _, err := r.st.SetFactor(t.Context(), before.ID, secondSecret, 0); err != nil {
		t.Fatal(err)
	}
	for _, purpose := range []string{"", purposeProof} {
		in := signIn{by: byPassword, attempt: &pendingLogin{name: "anna", addrKey: store.LockoutAddr("192.0.2.1"), userKey: store.LockoutUser("anna"), purpose: purpose}}
		w := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/api/v1/login", nil)
		var err error
		if purpose == purposeProof {
			err = r.s.givePasswordProof(w, req, before, in)
		} else {
			err = r.s.openSessionFrom(w, req, before, in)
		}
		if err != nil {
			t.Fatalf("purpose %q: %v", purpose, err)
		}
		wantPending(t, "purpose "+purpose, readSecond(w.Code, w.Body.String()))
	}
	if n := sessionsOf(t, r.st, before.ID); n != 0 {
		t.Errorf("%d sessions", n)
	}
}

// Setting a factor up and renewing its recovery codes are the user's own
// alone: no other caller, whatever it holds.
func TestEnrolOwnOnly(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withSecond(t, "anna", store.RoleOperator)
	r.withPassword(t, "olga", store.RoleOwner)
	r.withPassword(t, "vera", store.RoleViewer)
	_, integKey := registerHA(t, r.st, []string{"read", "guests"})
	f := factorPath("anna")
	for _, c := range []struct {
		who, bearer, code string
	}{
		{"an owner's session", signedInSession(t, r, "olga"), "second_own_only"},
		{"an owner's key", "secret", "second_own_only"},
		{"a viewer", signedInSession(t, r, "vera"), "capability_required"},
		{"an integration", integKey, "capability_required"},
	} {
		for _, call := range [][3]string{{"POST", f, ""}, {"PUT", f, `{"code":"123456"}`}, {"POST", f + "/recovery", `{"code":"123456"}`}} {
			factorCall(t, r, call[0], call[1], c.bearer, call[2], "").want(t, c.who+": "+call[0]+" "+call[1], 403, c.code)
		}
	}
	// who sees the user sees what it has, and nobody else does
	for _, c := range []struct {
		who, bearer string
		status      int
	}{{"an owner's key", "secret", 200}, {"a viewer", signedInSession(t, r, "vera"), 403}, {"an integration", integKey, 403}} {
		factorCall(t, r, "GET", f, c.bearer, "", "").want(t, c.who+" reads", c.status, "")
	}
	factorCall(t, r, "GET", factorPath("nobody"), "secret", "", "").want(t, "no such user", 404, "user_unknown")
}

// An open server has no user of its own to set a factor up for, and resets
// none.
func TestSecondFactorOpenServer(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t, func(o *Options) { o.Token = "" })
	if r.s.AuthMode() != "open" {
		t.Fatalf("mode %s", r.s.AuthMode())
	}
	registerHA(t, r.st, []string{"read"}) // its users do not close the server
	users, err := r.st.Users(t.Context())
	if err != nil || len(users) == 0 {
		t.Fatalf("users: %d %v", len(users), err)
	}
	f := factorPath(users[0].Name)
	factorCall(t, r, "POST", f, "", "", "").want(t, "a secret on an open server", 403, "second_own_only")
	factorCall(t, r, "PUT", f, "", `{"code":"123456"}`, "").want(t, "a code on an open server", 403, "second_own_only")
	factorCall(t, r, "POST", f+"/recovery", "", `{"code":"123456"}`, "").want(t, "new codes on an open server", 403, "second_own_only")
	factorCall(t, r, "DELETE", f, "", "", "").want(t, "a reset on an open server", 403, "second_reset_session")
}

// One's own factor is turned off with its code or a recovery code, and
// with nothing else: not the password, which is no code.
func TestTurnSecondFactorOff(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u, codes := r.withSecond(t, "anna", store.RoleOwner)
	sess := passedSession(t, r, "anna", codes[0])
	f := factorPath("anna")
	factorCall(t, r, "DELETE", f, sess, "", "").want(t, "no code, an owner's marked session", 400, "")
	factorCall(t, r, "DELETE", f, sess, `{}`, "").want(t, "an empty body", 400, "")
	factorCall(t, r, "DELETE", f, sess, `{"code":"1","recovery":"2"}`, "").want(t, "both", 400, "")
	factorCall(t, r, "DELETE", f, sess, `{"code":"`+r.wrongCode()+`"}`, "").want(t, "a wrong code", 403, "second_code_wrong")
	factorCall(t, r, "DELETE", f, sess, `{"recovery":"`+codes[0]+`"}`, "").want(t, "a used recovery code", 403, "second_code_wrong")
	if got, _, _ := r.st.Factor(t.Context(), u.ID); got.Failures != 2 {
		t.Errorf("%d wrong codes counted, want 2", got.Failures)
	}
	testkit.Eventually(t, "the wrong code in the log", func() bool {
		_, text := callAPI(t, r.ts, "GET", "/api/v1/log?kind=login_failed", "secret", "")
		return strings.Contains(strings.Join(strings.Fields(text), ""), `"step":"code"`)
	})
	factorCall(t, r, "DELETE", f, sess, `{"code":"`+r.code(0)+`"}`, "").want(t, "the code", 200, "")
	if hasFactor(t, r.st, "anna") {
		t.Fatal("the factor is still there")
	}
	if status, _ := callAPI(t, r.ts, "GET", "/api/v1/me", sess, ""); status != 200 {
		t.Errorf("the session after turning off: %d", status)
	}
	factorCall(t, r, "DELETE", f, sess, `{"code":"123456"}`, "").want(t, "none left", 404, "second_none")

	// a recovery code does it too
	_, codes = r.withSecond(t, "bert", store.RoleViewer)
	factorCall(t, r, "DELETE", factorPath("bert"), passedSession(t, r, "bert", codes[0]), `{"recovery":"`+codes[3]+`"}`, "").want(t, "a recovery code", 200, "")
	if hasFactor(t, r.st, "bert") {
		t.Error("bert's factor is still there")
	}
}

// The codes closed after 30 wrong ones turn off by a recovery code alone,
// and the lockout holds the codes of these routes too.
func TestTurnSecondFactorOffClosedAndLockedOut(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u, codes := r.withSecond(t, "anna", store.RoleViewer)
	sess := passedSession(t, r, "anna", codes[0])
	got, _, _ := r.st.Factor(t.Context(), u.ID)
	for range store.FactorMaxFailures {
		if _, err := r.st.FactorFailed(t.Context(), got.UUID); err != nil {
			t.Fatal(err)
		}
	}
	f := factorPath("anna")
	if a := factorCall(t, r, "GET", f, sess, "", ""); !a.CodesClosed {
		t.Errorf("closed: %s", a.text)
	}
	factorCall(t, r, "DELETE", f, sess, `{"code":"`+r.code(0)+`"}`, "").want(t, "a code, closed", 403, "second_codes_closed")
	factorCall(t, r, "POST", f+"/recovery", sess, `{"code":"`+r.code(0)+`"}`, "").want(t, "new codes, closed", 403, "second_codes_closed")
	factorCall(t, r, "DELETE", f, sess, `{"recovery":"`+codes[1]+`"}`, "").want(t, "a recovery code, closed", 200, "")

	locked := newSecondRig(t, func(o *Options) { o.AuthFailures = 3 })
	_, codes = locked.withSecond(t, "anna", store.RoleViewer)
	sess = passedSession(t, locked, "anna", codes[0])
	for range 3 {
		factorCall(t, locked, "DELETE", f, sess, `{"code":"`+locked.wrongCode()+`"}`, "").want(t, "a wrong code", 403, "second_code_wrong")
	}
	if a := factorCall(t, locked, "DELETE", f, sess, `{"code":"`+locked.code(0)+`"}`, ""); a.status != 429 {
		t.Errorf("the right code, locked out: %d %s", a.status, a.text)
	}
	if !hasFactor(t, locked.st, "anna") {
		t.Error("turned off while locked out")
	}
}

// New recovery codes take the code, once, and end the old ones.
func TestRenewRecoveryCodes(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	_, codes := r.withSecond(t, "anna", store.RoleViewer)
	sess := passedSession(t, r, "anna", codes[0])
	f := factorPath("anna") + "/recovery"
	factorCall(t, r, "POST", f, sess, `{}`, "").want(t, "no code", 400, "")
	factorCall(t, r, "POST", f, sess, `{"recovery":"`+codes[1]+`"}`, "").want(t, "a recovery code", 400, "")
	factorCall(t, r, "POST", f, sess, `{"code":"`+r.wrongCode()+`"}`, "").want(t, "a wrong code", 403, "second_code_wrong")
	code := r.code(0)
	a := factorCall(t, r, "POST", f, sess, `{"code":"`+code+`"}`, "")
	if a.status != 200 || len(a.RecoveryCodes) != store.RecoveryCodeCount || slices.Contains(a.RecoveryCodes, codes[1]) {
		t.Fatalf("new codes: %d %s", a.status, a.text)
	}
	factorCall(t, r, "POST", f, sess, `{"code":"`+code+`"}`, "").want(t, "the same code again", 403, "second_code_used")
	step := pendingFor(t, r.ts, "anna", "")
	wantRefused(t, "an old recovery code", answerSecond(t, r.ts, step.Pending, "recovery", codes[1]), 401, "second_wrong")
	if got := answerSecond(t, r.ts, step.Pending, "recovery", a.RecoveryCodes[0]); got.status != 200 {
		t.Errorf("a new one: %d %s", got.status, got.text)
	}
}

// A user's factor is turned off, and its recovery codes renewed, from a
// session whose password was just entered, and nothing of a code is judged
// or counted before that (D90-A): else any key of the user's that leaked
// could send wrong codes until 30 closed them, without the password.
func TestOwnSecondFactorNeedsPasswordSession(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t, func(o *Options) { o.AuthFailures = 3 })
	u, codes := r.withSecond(t, "anna", store.RoleOwner)
	f := factorPath("anna")
	key := userKeyOf(t, r.st, "anna")
	stale := passedSession(t, r, "anna", codes[0])
	r.clock.step(passwordFresh + time.Second)
	never := signedIn(t, r.st, "anna")
	untouched := func(what string) {
		t.Helper()
		got, ok, err := r.st.Factor(t.Context(), u.ID)
		if err != nil || !ok || got.Failures != 0 {
			t.Fatalf("%s: the factor %v, %d wrong codes counted, %v", what, ok, got.Failures, err)
		}
		if left, err := r.st.RecoveryLeft(t.Context(), u.ID); err != nil || left != store.RecoveryCodeCount-1 {
			t.Fatalf("%s: %d recovery codes left, %v", what, left, err)
		}
	}
	// more tries than the lockout takes, each way, none counted
	for range 4 {
		for _, c := range []struct{ method, path, body string }{
			{"DELETE", f, `{"code":"` + r.wrongCode() + `"}`},
			{"DELETE", f, `{"recovery":"aaaaa-aaaaa"}`},
			{"DELETE", f, `{"recovery":"` + codes[1] + `"}`},
			{"POST", f + "/recovery", `{"code":"` + r.wrongCode() + `"}`},
		} {
			factorCall(t, r, c.method, c.path, key, c.body, "").want(t, "a key "+c.body, 403, "second_own_session")
			factorCall(t, r, c.method, c.path, stale, c.body, "").want(t, "a session past 5 minutes "+c.body, 403, "password_needed")
			factorCall(t, r, c.method, c.path, never, c.body, "").want(t, "a session without a password "+c.body, 403, "password_needed")
		}
	}
	// a key with a proof of the password is a key still
	proof := proofFor(t, r.s, u.ID)
	factorCall(t, r, "DELETE", f, key, `{"recovery":"`+codes[1]+`"}`, proof).want(t, "a key with a proof", 403, "second_own_session")
	untouched("after the refusals")

	// the password dialog takes a code, which the change then cannot take:
	// said so, not counted, and the next one does it
	r.clock.step(time.Minute)
	step := pendingFor(t, r.ts, "anna", `,"purpose":"proof"`)
	given := r.code(0)
	a := answerSecond(t, r.ts, step.Pending, "code", given)
	if a.status != 200 || a.Proof == "" {
		t.Fatalf("the dialog: %d %s", a.status, a.text)
	}
	factorCall(t, r, "DELETE", f, stale, `{"code":"`+given+`"}`, a.Proof).want(t, "the dialog's code", 403, "second_code_used")
	// the proof marked the session
	factorCall(t, r, "DELETE", f, stale, `{"code":"`+given+`"}`, "").want(t, "the dialog's code again", 403, "second_code_used")
	untouched("after the used code")
	r.clock.step(30 * time.Second)
	factorCall(t, r, "DELETE", f, stale, `{"code":"`+r.code(0)+`"}`, "").want(t, "the next code", 200, "")
	if hasFactor(t, r.st, "anna") {
		t.Error("the factor is still there")
	}
}

// A factor whose secret does not open is neither turned off nor given new
// codes by its user; a manager resets it.
func TestSecondFactorLostIsResetOnly(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u, codes := r.withSecond(t, "anna", store.RoleViewer)
	sess := passedSession(t, r, "anna", codes[0])
	if _, err := storekit.Raw(t, r.st).Exec(`UPDATE user_factors SET secret = 'lost', recovery_key = 'lost' WHERE user_id = ?`, u.ID); err != nil {
		t.Fatal(err)
	}
	f := factorPath("anna")
	if a := factorCall(t, r, "GET", f, sess, "", ""); !a.SecretLost {
		t.Errorf("lost: %s", a.text)
	}
	factorCall(t, r, "DELETE", f, sess, `{"recovery":"`+codes[1]+`"}`, "").want(t, "turned off", 403, "second_factor_lost")
	factorCall(t, r, "POST", f+"/recovery", sess, `{"code":"123456"}`, "").want(t, "new codes", 403, "second_factor_lost")
	r.withPassword(t, "olga", store.RoleOwner)
	factorCall(t, r, "DELETE", f, signedInSession(t, r, "olga"), "", "").want(t, "a reset", 200, "")
}

// Another's factor is reset by a signed-in holder of users who outranks
// the user and gives the password (D79-A): it ends the user's sessions,
// keeps its keys, and the user is told.
func TestResetSecondFactor(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var told []string
	r := newSecondRig(t, func(o *Options) {
		o.Deliverers = []push.Deliverer{push.Local(func(user int64, n notify.Notification) {
			mu.Lock()
			defer mu.Unlock()
			told = append(told, n.Kind+" "+jsonOf(n.Values))
		})}
	})
	_, codes := r.withSecond(t, "anna", store.RoleOperator)
	sess := passedSession(t, r, "anna", codes[0])
	key := userKeyOf(t, r.st, "anna")
	// a key's subscription to push outlives the reset, a session's does not
	subscribePush(t, r, "anna", key)
	mona := r.withKeeper(t, "mona")
	manager := signedInSession(t, r, "mona")
	f := factorPath("anna")
	factorCall(t, r, "DELETE", f, manager, "", "").want(t, "a manager's fresh session", 200, "")
	if hasFactor(t, r.st, "anna") {
		t.Fatal("the factor is still there")
	}
	if status, _ := callAPI(t, r.ts, "GET", "/api/v1/me", sess, ""); status != 401 {
		t.Errorf("anna's session after the reset: %d", status)
	}
	if status, _ := callAPI(t, r.ts, "GET", "/api/v1/me", key, ""); status != 200 {
		t.Errorf("anna's key after the reset: %d", status)
	}
	testkit.Eventually(t, "the reset told", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return slices.Contains(told, `second_factor {"by":"mona","event":"reset"}`)
	})
	testkit.Eventually(t, "the log's line", func() bool {
		lines := changeSummaries(t, r.rig, "second_factor.reset", "user:anna")
		return len(lines) == 1
	})
	factorCall(t, r, "DELETE", f, manager, "", "").want(t, "none to reset", 404, "second_none")

	// past the 5 minutes the password is asked
	u, ok, _ := r.st.User(t.Context(), "anna")
	if !ok {
		t.Fatal("no anna")
	}
	if _, err := r.st.SetFactor(t.Context(), u.ID, secondSecret, 0); err != nil {
		t.Fatal(err)
	}
	r.clock.step(passwordFresh)
	factorCall(t, r, "DELETE", f, manager, "", "").want(t, "a session past 5 minutes", 403, "password_needed")
	if !hasFactor(t, r.st, "anna") {
		t.Fatal("reset without the password")
	}
	factorCall(t, r, "DELETE", f, manager, "", proofFor(t, r.s, mona.ID)).want(t, "with a proof", 200, "")
}

// withKeeper adds a user who holds users, with what an operator holds
// besides, so that it outranks an operator and no manager.
func (r secondRig) withKeeper(t *testing.T, name string) store.User {
	t.Helper()
	caps := append(slices.Clone(roleSets[store.RoleOperator]), "users")
	if _, err := r.st.AddRole(t.Context(), store.Role{Key: "keeper", Capabilities: caps}, 0); err != nil {
		t.Fatal(err)
	}
	return r.withPassword(t, name, "keeper")
}

// subscribePush subscribes the user of bearer to push, so that the rules of
// the notifications follow it.
func subscribePush(t *testing.T, r secondRig, name, bearer string) {
	t.Helper()
	svc := pushService(t, r.ts)
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/me/push", bearer, svc.Subscription("/send/"+name, "phone")); code != 201 {
		t.Fatalf("%s subscribes: %d %s", name, code, text)
	}
}

// A reset is pushed to what the user's sessions subscribed, which it ends
// with them: they are read before it, and told once it has happened (AP
// SecondFactor, D88-A). A user who turned the notification off is told
// nothing there either: asked of what the reset reads before it, since a
// push that is not sent cannot be waited for.
func TestResetSecondFactorTellsTheSessions(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withKeeper(t, "mona")
	manager := signedInSession(t, r, "mona")
	svc := pushService(t, r.ts)
	// signed in with a subscription to push, at the path of the name
	subscribed := func(name string) string {
		_, codes := r.withSecond(t, name, store.RoleOperator)
		sess := passedSession(t, r, name, codes[0])
		if code, text := callAPI(t, r.ts, "POST", "/api/v1/me/push", sess, svc.Subscription("/send/"+name, "phone")); code != 201 {
			t.Fatalf("%s subscribes: %d %s", name, code, text)
		}
		return sess
	}
	resets := func(name string) (n int) {
		for _, got := range svc.Received() {
			if got.Path == "/send/"+name && strings.Contains(string(got.Message), `"event":"reset"`) {
				n++
			}
		}
		return n
	}
	// parting counts the subscriptions a reset of name would be pushed to
	parting := func(name string) int {
		u, ok, err := r.st.User(t.Context(), name)
		if err != nil || !ok {
			t.Fatal("no user "+name, err)
		}
		return len(r.s.partingSubscriptions(t.Context(), u.ID, notify.Notification{Kind: notify.KindSecondFactor}))
	}
	quiet := subscribed("bert")
	if n := parting("bert"); n != 1 {
		t.Fatalf("bert's reset would be pushed to %d subscriptions, want 1", n)
	}
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/me/preferences/notify", quiet, `{"second_factor":{"on":false}}`); code != 200 {
		t.Fatalf("bert's preference: %d %s", code, text)
	}
	if n := parting("bert"); n != 0 {
		t.Errorf("bert, who turned it off, would be pushed to %d", n)
	}
	subscribed("anna")
	if n := parting("anna"); n != 1 {
		t.Fatalf("anna's reset would be pushed to %d subscriptions, want 1", n)
	}
	// no values beside the event
	bert, _, _ := r.st.User(t.Context(), "bert")
	r.s.partingPush(t.Context(), bert.ID, factorReset, nil)()
	factorCall(t, r, "DELETE", factorPath("anna"), manager, "", "").want(t, "anna's reset", 200, "")
	testkit.Eventually(t, "the reset pushed to anna's session", func() bool { return resets("anna") == 1 })
	u, ok, err := r.st.User(t.Context(), "anna")
	if err != nil || !ok {
		t.Fatal("no anna", err)
	}
	if subs, err := r.st.PushSubscriptions(t.Context(), u.ID); err != nil || len(subs) != 0 {
		t.Errorf("her sessions' subscriptions after the reset: %v %v", subs, err)
	}
}

// Nobody else resets a factor: no API key used directly, one switched to
// manage users neither, no lower role, no holder of passwords or guests,
// no integration, and not the user itself without a code.
func TestResetSecondFactorRefused(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	ctx := t.Context()
	_, annas := r.withSecond(t, "anna", store.RoleOperator)
	_, olgas := r.withSecond(t, "olga", store.RoleOwner)
	r.withSecond(t, "gina", store.RoleGuest)
	r.withSecond(t, "max", store.RoleManager)
	mona := r.withKeeper(t, "mona")
	for key, caps := range map[string][]string{"helpdesk": {"read", "preferences", "passwords"}, "host": {"read", "preferences", "guests"}} {
		if _, err := r.st.AddRole(ctx, store.Role{Key: key, Capabilities: caps}, 0); err != nil {
			t.Fatal(err)
		}
		r.withPassword(t, key, key)
	}
	r.withPassword(t, "vera", store.RoleViewer)
	_, switchKey, err := r.st.AddKey(ctx, mona.ID, store.KeyOptions{Label: "switched", ManagesUsers: true, Factor: true,
		AllowedFrom: []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}})
	if err != nil {
		t.Fatal(err)
	}
	plain := userKeyOf(t, r.st, "mona")
	_, integKey := registerHA(t, r.st, []string{"read", "guests"})
	anna := factorPath("anna")
	for _, c := range []struct {
		who, path, bearer, proofOf string
		status                     int
		code                       string
	}{
		{"an owner's key", anna, "secret", "", 403, "second_reset_session"},
		{"a manager's key", anna, plain, "", 403, "second_reset_session"},
		{"a manager's key with a proof", anna, plain, "mona", 403, "second_reset_session"},
		{"a key that manages users", anna, switchKey, "", 403, "second_reset_session"},
		{"a holder of users, of an owner", factorPath("olga"), signedInSession(t, r, "mona"), "", 403, "user_owner_only"},
		{"a holder of users, of a role beyond its own", factorPath("max"), signedInSession(t, r, "mona"), "", 403, "role_beyond_yours"},
		{"a holder of passwords", anna, signedInSession(t, r, "helpdesk"), "", 403, "capability_required"},
		{"a holder of guests, of a guest", factorPath("gina"), signedInSession(t, r, "host"), "", 403, "capability_required"},
		{"a viewer", anna, signedInSession(t, r, "vera"), "", 403, "capability_required"},
		{"an integration", anna, integKey, "", 403, "capability_required"},
		{"the user itself", anna, passedSession(t, r, "anna", annas[0]), "", 400, ""},
		{"an owner itself, with a proof", factorPath("olga"), passedSession(t, r, "olga", olgas[0]), "olga", 400, ""},
	} {
		proof := ""
		if c.proofOf != "" {
			u, _, _ := r.st.User(ctx, c.proofOf)
			proof = proofFor(t, r.s, u.ID)
		}
		factorCall(t, r, "DELETE", c.path, c.bearer, "", proof).want(t, c.who, c.status, c.code)
	}
	for _, name := range []string{"anna", "olga", "gina", "max"} {
		if !hasFactor(t, r.st, name) {
			t.Errorf("%s's factor is gone", name)
		}
	}
	// a session made from a key is a session: asked, then let through
	fromKey := keySession(t, r.st, sessionToken(t, r.st, switchKey).ID)
	factorCall(t, r, "DELETE", anna, fromKey, "", "").want(t, "a key's session", 403, "password_needed")
	factorCall(t, r, "DELETE", anna, fromKey, "", proofFor(t, r.s, mona.ID)).want(t, "a key's session with a proof", 200, "")
}

func jsonOf(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// The user is told of a factor turned on, its codes renewed and turned off,
// each a line of the log; neither the audit nor the log keeps a secret or a
// code, and no command row either.
func TestSecondFactorChangesTold(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var told []string
	r := newSecondRig(t, func(o *Options) {
		o.Deliverers = []push.Deliverer{push.Local(func(user int64, n notify.Notification) {
			mu.Lock()
			defer mu.Unlock()
			told = append(told, jsonOf(n.Values))
		})}
	})
	r.withPassword(t, "anna", store.RoleOwner)
	sess := signedInSession(t, r, "anna")
	subscribePush(t, r, "anna", sess)
	f := factorPath("anna")
	idem := func(key, method, path, body string) factorAnswer {
		resp, text := callWith(t, r.ts, method, path, sess, body, map[string]string{"Idempotency-Key": key})
		a := factorAnswer{status: resp.StatusCode, text: text}
		json.Unmarshal([]byte(text), &a)
		return a
	}
	start := idem("one", "POST", f, "")
	code := r.codeFrom(t, start.Secret, 0)
	on := idem("two", "PUT", f, `{"code":"`+code+`"}`)
	r.clock.step(30 * time.Second)
	renewed := idem("three", "POST", f+"/recovery", `{"code":"`+r.codeFrom(t, start.Secret, 0)+`"}`)
	r.clock.step(30 * time.Second)
	last := r.codeFrom(t, start.Secret, 0)
	off := idem("four", "DELETE", f, `{"code":"`+last+`"}`)
	for what, a := range map[string]factorAnswer{"a secret": start, "on": on, "renewed": renewed, "off": off} {
		if a.status != 200 {
			t.Fatalf("%s: %d %s", what, a.status, a.text)
		}
	}
	for _, event := range []string{"on", "renewed", "off"} {
		testkit.Eventually(t, "told "+event, func() bool {
			mu.Lock()
			defer mu.Unlock()
			return slices.Contains(told, `{"event":"`+event+`"}`)
		})
	}
	for _, action := range []string{"second_factor.on", "second_factor.renew", "second_factor.off"} {
		testkit.Eventually(t, "the line of "+action, func() bool { return len(changeSummaries(t, r.rig, action, "user:anna")) == 1 })
	}
	kept := ""
	for _, path := range []string{"/api/v1/audit?limit=1000", "/api/v1/log?limit=1000"} {
		status, text := callAPI(t, r.ts, "GET", path, "secret", "")
		if status != http.StatusOK {
			t.Fatalf("%s: %d %s", path, status, text)
		}
		kept += text
	}
	for _, key := range []string{"one", "two", "three", "four"} {
		// no command row: a retry runs the request again and replays nothing
		if resp, _ := callWith(t, r.ts, "POST", f+"/recovery", sess, `{"code":"000000"}`, map[string]string{"Idempotency-Key": key}); resp.Header.Get("Idempotent-Replayed") != "" {
			t.Errorf("the answer of %s is kept for a replay", key)
		}
	}
	secrets := append([]string{start.Secret, strings.ReplaceAll(start.Secret, " ", ""), code, last}, on.RecoveryCodes...)
	for _, secret := range append(secrets, renewed.RecoveryCodes...) {
		if strings.Contains(kept, secret) {
			t.Errorf("the audit or the log keeps %q", secret)
		}
	}
}
