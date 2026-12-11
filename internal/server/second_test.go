// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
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

// secondSecret is a placeholder TOTP secret of 20 bytes.
var secondSecret = []byte("placeholder-secret-0")

// secondPassword is the placeholder password of the users with a factor.
const secondPassword = "placeholder-pass-1"

// secondRig is a server whose ask clock, which times the pending steps
// and judges the codes, a test moves on.
type secondRig struct {
	*rig
	opts  Options
	st    *store.Store
	clock *askClock
}

// newSecondRig starts a server with the password's asks on. The lockout
// is out of the way unless mod sets it.
func newSecondRig(t *testing.T, mod ...func(*Options)) secondRig {
	t.Helper()
	c := newAskClock()
	opts := askingOptions(t, t.TempDir(), "secret")
	opts.askClock = c.now
	opts.AuthFailures = 1000
	for _, m := range mod {
		m(&opts)
	}
	return secondRig{rig: startServer(t, quiet(), withOptions(opts)), opts: opts, st: opts.Store, clock: c}
}

// code is the code of secondSecret offset time steps from the rig's now.
func (r secondRig) code(offset int64) string {
	return totp.Code(secondSecret, totp.Step(r.clock.now())+offset)
}

// wrongCode is a code that is none of the three the server takes now.
func (r secondRig) wrongCode() string {
	for i := 0; ; i++ {
		c := fmt.Sprintf("%06d", i)
		if c != r.code(-1) && c != r.code(0) && c != r.code(1) {
			return c
		}
	}
}

// withSecond adds a user of version 1 with a factor, and returns it with
// its recovery codes.
func (r secondRig) withSecond(t *testing.T, name, role string) (store.User, []string) {
	t.Helper()
	u, err := r.st.AddUser(t.Context(), store.User{Name: name, Role: role}, secondPassword, 0)
	if err != nil {
		t.Fatal(err)
	}
	codes, err := r.st.SetFactor(t.Context(), u.ID, secondSecret, 0)
	if err != nil {
		t.Fatal(err)
	}
	return u, codes
}

// secondAnswer is any answer of a sign-in: the pending step, a session,
// a proof or a refusal.
type secondAnswer struct {
	status int
	text   string

	Second       string    `json:"second"`
	Pending      string    `json:"pending"`
	ExpiresAt    time.Time `json:"expires_at"`
	RecoveryLeft int       `json:"recovery_left"`
	Token        string    `json:"token"`
	Proof        string    `json:"proof"`
	Upgrade      string    `json:"upgrade"`
	Code         string    `json:"code"`
	// What a sign-in that sets a factor up shows, and gives once.
	Secret        string   `json:"secret"`
	URI           string   `json:"uri"`
	QR            string   `json:"qr"`
	RecoveryCodes []string `json:"recovery_codes"`
	Ended         []int64  `json:"ended"`
	Params        struct {
		Tries int `json:"tries"`
	} `json:"params"`
}

func readSecond(status int, text string) secondAnswer {
	a := secondAnswer{status: status, text: text}
	json.Unmarshal([]byte(text), &a)
	return a
}

// signInAs sends POST /api/v1/login for a user with secondPassword;
// more is further fields of the body.
func signInAs(t *testing.T, ts *httptest.Server, name, more string) secondAnswer {
	t.Helper()
	return readSecond(callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"`+name+`","password":"`+secondPassword+`"`+more+`}`))
}

// pendingFor is signInAs that must answer the pending step.
func pendingFor(t *testing.T, ts *httptest.Server, name, more string) secondAnswer {
	t.Helper()
	a := signInAs(t, ts, name, more)
	wantPending(t, "the sign-in of "+name, a)
	return a
}

// wantPending fails the test unless a is a pending step and nothing
// beside: no session, no proof.
func wantPending(t *testing.T, what string, a secondAnswer) {
	t.Helper()
	if a.status != 200 || a.Second != "totp" || a.Pending == "" || a.ExpiresAt.IsZero() ||
		a.Token != "" || a.Proof != "" || a.Upgrade != "" || strings.Contains(a.text, "capabilities") {
		t.Fatalf("%s: want the pending step alone, got %d %s", what, a.status, a.text)
	}
}

// answerSecond sends POST /api/v1/login/second with field, code or
// recovery.
func answerSecond(t *testing.T, ts *httptest.Server, pending, field, value string) secondAnswer {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"pending": pending, field: value})
	return readSecond(callAPI(t, ts, "POST", "/api/v1/login/second", "", string(b)))
}

// wantRefused fails the test unless a is the refusal of status and code,
// with no session and no proof.
func wantRefused(t *testing.T, what string, a secondAnswer, status int, code string) {
	t.Helper()
	if a.status != status || a.Code != code || a.Token != "" || a.Proof != "" {
		t.Errorf("%s: %d %s, want %d %q", what, a.status, a.text, status, code)
	}
}

// sessionsOf counts the sessions of a user in the store.
func sessionsOf(t *testing.T, st *store.Store, userID int64) int {
	t.Helper()
	tokens, err := st.Tokens(t.Context(), userID)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, tok := range tokens {
		if tok.Kind == store.TokenSession {
			n++
		}
	}
	return n
}

// sessionToken is the row of a session's secret.
func sessionToken(t *testing.T, st *store.Store, secret string) store.Token {
	t.Helper()
	tok, ok, err := st.TokenByHash(t.Context(), store.HashToken(secret))
	if err != nil || !ok {
		t.Fatalf("the session: %v %v", ok, err)
	}
	return tok
}

// A user without a factor signs in as before, its session unmarked.
func TestNoSecondStepWithoutFactor(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	if _, err := r.st.AddUser(t.Context(), store.User{Name: "bert", Role: store.RoleOperator}, secondPassword, 0); err != nil {
		t.Fatal(err)
	}
	a := signInAs(t, r.ts, "bert", "")
	if a.status != 200 || a.Token == "" || a.Second != "" || a.Pending != "" {
		t.Fatalf("sign-in without a factor: %d %s", a.status, a.text)
	}
	if sessionToken(t, r.st, a.Token).Factor {
		t.Error("a session without a factor is marked")
	}
}

// The password of version 1 gives the pending step and no session; the
// code gives the session, marked as having passed the factor and as
// having had a password entered; the pending step is spent by it.
func TestSecondStep(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u, _ := r.withSecond(t, "anna", store.RoleOperator)
	step := pendingFor(t, r.ts, "anna", "")
	if step.RecoveryLeft != store.RecoveryCodeCount || !step.ExpiresAt.Equal(r.clock.now().Add(5*time.Minute)) {
		t.Errorf("the pending step: %s", step.text)
	}
	if n := sessionsOf(t, r.st, u.ID); n != 0 {
		t.Fatalf("%d sessions before the code", n)
	}
	// the pending token is no bearer
	if code, _ := callAPI(t, r.ts, "GET", "/api/v1/me", step.Pending, ""); code != 401 {
		t.Errorf("the pending token as a bearer: %d", code)
	}
	a := answerSecond(t, r.ts, step.Pending, "code", r.code(0))
	if a.status != 200 || a.Token == "" || !strings.Contains(a.text, `"capabilities"`) {
		t.Fatalf("the right code: %d %s", a.status, a.text)
	}
	if !sessionToken(t, r.st, a.Token).Factor {
		t.Error("the session of the second step is not marked")
	}
	var me meView
	if code := getJSON(t, r.ts, a.Token, "/api/v1/me", &me); code != 200 || me.PasswordUntil == nil {
		t.Errorf("no password noted on the session: %d %+v", code, me.PasswordUntil)
	}
	wantRefused(t, "the pending step again", answerSecond(t, r.ts, step.Pending, "code", r.code(1)), 401, "second_not_started")
	if n := sessionsOf(t, r.st, u.ID); n != 1 {
		t.Errorf("%d sessions, want 1", n)
	}
	wantRefused(t, "a made-up pending step", answerSecond(t, r.ts, "made-up", "code", r.code(1)), 401, "second_not_started")
}

// The sign-in by OPAQUE ends in the same step.
func TestSecondStepOpaque(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	rec := opaqueRecord(t, r.ts, "secret", "anna", secondPassword)
	if code, body := callAPI(t, r.ts, "POST", "/api/v1/users", "secret", `{"name":"anna","role":"operator","record":"`+rec+`","ksf":"`+store.OpaqueKSF+`"}`); code != 201 {
		t.Fatalf("add: %d %s", code, body)
	}
	u, _, _ := r.st.User(t.Context(), "anna")
	if _, err := r.st.SetFactor(t.Context(), u.ID, secondSecret, 0); err != nil {
		t.Fatal(err)
	}
	_, status, body := opaqueSignIn(t, r.ts, "anna", secondPassword, "")
	step := readSecond(status, body)
	wantPending(t, "the finish", step)
	if n := sessionsOf(t, r.st, u.ID); n != 0 {
		t.Fatalf("%d sessions before the code", n)
	}
	a := answerSecond(t, r.ts, step.Pending, "code", r.code(0))
	if a.status != 200 || a.Token == "" || a.Upgrade != "" {
		t.Fatalf("the right code: %d %s", a.status, a.text)
	}
	if !sessionToken(t, r.st, a.Token).Factor {
		t.Error("the session is not marked")
	}
}

// A code is taken one time step either side of now and no further, and
// once: the same code again, and an older one, are wrong.
func TestSecondStepWindow(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withSecond(t, "anna", store.RoleOperator)
	for _, offset := range []int64{-2, 2} {
		step := pendingFor(t, r.ts, "anna", "")
		wantRefused(t, fmt.Sprintf("step %+d", offset), answerSecond(t, r.ts, step.Pending, "code", r.code(offset)), 401, "second_wrong")
	}
	for _, offset := range []int64{-1, 0, 1} {
		step := pendingFor(t, r.ts, "anna", "")
		if a := answerSecond(t, r.ts, step.Pending, "code", r.code(offset)); a.status != 200 || a.Token == "" {
			t.Fatalf("step %+d: %d %s", offset, a.status, a.text)
		}
		step = pendingFor(t, r.ts, "anna", "")
		wantRefused(t, fmt.Sprintf("step %+d twice", offset), answerSecond(t, r.ts, step.Pending, "code", r.code(offset)), 401, "second_wrong")
	}
	step := pendingFor(t, r.ts, "anna", "")
	wantRefused(t, "an older step", answerSecond(t, r.ts, step.Pending, "code", r.code(0)), 401, "second_wrong")
}

// A pending step takes three codes: the third wrong one spends it.
func TestSecondStepThreeTries(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u, _ := r.withSecond(t, "anna", store.RoleOperator)
	step := pendingFor(t, r.ts, "anna", "")
	for _, left := range []int{2, 1, 0} {
		a := answerSecond(t, r.ts, step.Pending, "code", r.wrongCode())
		wantRefused(t, "a wrong code", a, 401, "second_wrong")
		if a.Params.Tries != left {
			t.Errorf("tries left %d, want %d", a.Params.Tries, left)
		}
	}
	wantRefused(t, "the right code after three wrong", answerSecond(t, r.ts, step.Pending, "code", r.code(0)), 401, "second_not_started")
	if f, _, _ := r.st.Factor(t.Context(), u.ID); f.Failures != 3 {
		t.Errorf("%d failures counted, want 3", f.Failures)
	}
	// two wrong, then the right one
	step = pendingFor(t, r.ts, "anna", "")
	answerSecond(t, r.ts, step.Pending, "code", r.wrongCode())
	answerSecond(t, r.ts, step.Pending, "recovery", "aaaaa-aaaaa")
	if a := answerSecond(t, r.ts, step.Pending, "code", r.code(0)); a.status != 200 || a.Token == "" {
		t.Fatalf("the third try: %d %s", a.status, a.text)
	}
}

// A body without a code or a recovery code, or with both, is 400 and
// spends no try.
func TestSecondStepBadBody(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u, codes := r.withSecond(t, "anna", store.RoleOperator)
	step := pendingFor(t, r.ts, "anna", "")
	for _, body := range []string{``, `{}`, `{"pending":"` + step.Pending + `"}`, `{"code":"123456"}`,
		`{"pending":"` + step.Pending + `","code":"` + r.code(0) + `","recovery":"` + codes[0] + `"}`} {
		if code, text := callAPI(t, r.ts, "POST", "/api/v1/login/second", "", body); code != 400 {
			t.Errorf("%q: %d %s", body, code, text)
		}
	}
	if f, _, _ := r.st.Factor(t.Context(), u.ID); f.Failures != 0 {
		t.Errorf("%d failures counted", f.Failures)
	}
	if a := answerSecond(t, r.ts, step.Pending, "code", r.code(0)); a.status != 200 {
		t.Errorf("after the bad bodies: %d %s", a.status, a.text)
	}
}

// A pending step is held to the address of the password, and lasts five
// minutes.
func TestSecondStepAddressAndTime(t *testing.T) {
	t.Parallel()
	proxies, err := ParseTrustedProxies("127.0.0.1")
	if err != nil {
		t.Fatal(err)
	}
	r := newSecondRig(t, func(o *Options) { o.TrustedProxies = proxies })
	u, _ := r.withSecond(t, "anna", store.RoleOperator)
	step := pendingFor(t, r.ts, "anna", "")
	resp, text := callWith(t, r.ts, "POST", "/api/v1/login/second", "", `{"pending":"`+step.Pending+`","code":"`+r.code(0)+`"}`,
		map[string]string{"X-Forwarded-For": "192.0.2.7"})
	wantRefused(t, "from another address", readSecond(resp.StatusCode, text), 401, "second_not_started")
	if n := sessionsOf(t, r.st, u.ID); n != 0 {
		t.Fatalf("%d sessions", n)
	}
	r.clock.step(5*time.Minute - time.Second)
	if a := answerSecond(t, r.ts, step.Pending, "code", r.code(0)); a.status != 200 {
		t.Fatalf("within five minutes: %d %s", a.status, a.text)
	}
	step = pendingFor(t, r.ts, "anna", "")
	r.clock.step(5 * time.Minute)
	wantRefused(t, "five minutes later", answerSecond(t, r.ts, step.Pending, "code", r.code(0)), 401, "second_not_started")
}

// A recovery code passes the step once, however it is typed.
func TestSecondStepRecovery(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	_, codes := r.withSecond(t, "anna", store.RoleOperator)
	step := pendingFor(t, r.ts, "anna", "")
	a := answerSecond(t, r.ts, step.Pending, "recovery", " "+strings.ToUpper(codes[0])+" ")
	if a.status != 200 || a.Token == "" {
		t.Fatalf("a recovery code: %d %s", a.status, a.text)
	}
	if !sessionToken(t, r.st, a.Token).Factor {
		t.Error("the session of a recovery code is not marked")
	}
	step = pendingFor(t, r.ts, "anna", "")
	if step.RecoveryLeft != store.RecoveryCodeCount-1 {
		t.Errorf("recovery_left %d", step.RecoveryLeft)
	}
	wantRefused(t, "the code again", answerSecond(t, r.ts, step.Pending, "recovery", codes[0]), 401, "second_wrong")
}

// A factor whose secret does not open is reset only: the sign-in is
// refused, for a session and for a proof, and a step already waiting
// takes no recovery code.
func TestSecondStepLostSecret(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u, codes := r.withSecond(t, "anna", store.RoleOperator)
	step := pendingFor(t, r.ts, "anna", "")
	if _, err := storekit.Raw(t, r.st).Exec(`UPDATE user_factors SET secret = 'lost', recovery_key = 'lost' WHERE user_id = ?`, u.ID); err != nil {
		t.Fatal(err)
	}
	wantRefused(t, "a recovery code of a lost factor", answerSecond(t, r.ts, step.Pending, "recovery", codes[0]), 403, "second_factor_lost")
	wantRefused(t, "the sign-in", signInAs(t, r.ts, "anna", ""), 403, "second_factor_lost")
	wantRefused(t, "the proof", signInAs(t, r.ts, "anna", `,"purpose":"proof"`), 403, "second_factor_lost")
	code, text := callAPI(t, r.ts, "PUT", "/api/v1/users/anna", signedIn(t, r.st, "anna"), `{"password":"placeholder-pass-9","current_password":"`+secondPassword+`","code":"`+r.code(0)+`"}`)
	wantRefused(t, "the password change", readSecond(code, text), 403, "second_factor_lost")
	if n := sessionsOf(t, r.st, u.ID); n != 1 { // signedIn's
		t.Errorf("%d sessions", n)
	}
}

// What changed since the password ends the step: the factor reset, the
// password set anew, the user disabled or removed, the password sign-in
// switched off.
func TestSecondStepOvertaken(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		change func(t *testing.T, r secondRig, u store.User)
		status int
		code   string
	}{
		"factor reset": {func(t *testing.T, r secondRig, u store.User) {
			if err := r.st.DropFactor(t.Context(), u.ID, true); err != nil {
				t.Fatal(err)
			}
		}, 401, "second_not_started"},
		"password set": {func(t *testing.T, r secondRig, u store.User) {
			if err := r.st.SetPassword(t.Context(), u.Name, "placeholder-pass-9", 0); err != nil {
				t.Fatal(err)
			}
		}, 401, "second_not_started"},
		"disabled": {func(t *testing.T, r secondRig, u store.User) {
			if _, err := r.st.UpdateUser(t.Context(), u.Name, func(c *store.User) error { c.Disabled = true; return nil }, 0); err != nil {
				t.Fatal(err)
			}
		}, 401, "second_not_started"},
		"removed": {func(t *testing.T, r secondRig, u store.User) {
			if code, text := callAPI(t, r.ts, "DELETE", "/api/v1/users/"+u.Name, "secret", ""); code != 200 {
				t.Fatalf("remove: %d %s", code, text)
			}
		}, 401, "second_not_started"},
		"password sign-in off": {func(t *testing.T, r secondRig, u store.User) {
			if err := r.st.SetSetting(t.Context(), store.PasswordLoginKey, false); err != nil {
				t.Fatal(err)
			}
		}, 403, "login_password_off"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newSecondRig(t)
			u, _ := r.withSecond(t, "anna", store.RoleOperator)
			step := pendingFor(t, r.ts, "anna", "")
			c.change(t, r, u)
			wantRefused(t, name, answerSecond(t, r.ts, step.Pending, "code", r.code(0)), c.status, c.code)
		})
	}
}

// A user who may not sign in is told so at the password, and gets no
// pending step.
func TestSecondStepNotForDisabled(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withSecond(t, "anna", store.RoleOperator)
	if _, err := r.st.UpdateUser(t.Context(), "anna", func(c *store.User) error { c.Disabled = true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	a := signInAs(t, r.ts, "anna", "")
	if a.status != 403 || a.Pending != "" {
		t.Errorf("a disabled user: %d %s", a.status, a.text)
	}
}

// A right password clears no count while the second step waits (D62-A):
// each counts once, as a wrong code does, so that the passwords between
// them wipe nothing; the code's success clears them.
func TestSecondStepLockout(t *testing.T) {
	t.Parallel()
	t.Run("passwords count", func(t *testing.T) {
		t.Parallel()
		r := newSecondRig(t, func(o *Options) { o.AuthFailures = 3 })
		r.withSecond(t, "anna", store.RoleOperator)
		for range 3 {
			pendingFor(t, r.ts, "anna", "")
		}
		wantRefused(t, "the fourth password", signInAs(t, r.ts, "anna", ""), 429, "address_locked_out")
	})
	t.Run("wrong codes count", func(t *testing.T) {
		t.Parallel()
		r := newSecondRig(t, func(o *Options) { o.AuthFailures = 4 })
		r.withSecond(t, "anna", store.RoleOperator)
		first := pendingFor(t, r.ts, "anna", "")                                                                         // 1
		wantRefused(t, "a wrong code", answerSecond(t, r.ts, first.Pending, "code", r.wrongCode()), 401, "second_wrong") // 2
		second := pendingFor(t, r.ts, "anna", "")                                                                        // 3
		wantRefused(t, "the fourth failure", answerSecond(t, r.ts, second.Pending, "code", r.wrongCode()), 401, "second_wrong")
		wantRefused(t, "the right code when locked", answerSecond(t, r.ts, second.Pending, "code", r.code(0)), 429, "address_locked_out")
		wantRefused(t, "an earlier step when locked", answerSecond(t, r.ts, first.Pending, "code", r.code(0)), 429, "address_locked_out")
		wantRefused(t, "the password when locked", signInAs(t, r.ts, "anna", ""), 429, "address_locked_out")
	})
	t.Run("success clears", func(t *testing.T) {
		t.Parallel()
		r := newSecondRig(t, func(o *Options) { o.AuthFailures = 3 })
		r.withSecond(t, "anna", store.RoleOperator)
		for i := range 4 {
			step := pendingFor(t, r.ts, "anna", "")
			r.clock.step(time.Minute)
			if a := answerSecond(t, r.ts, step.Pending, "code", r.code(0)); a.status != 200 {
				t.Fatalf("sign-in %d: %d %s", i, a.status, a.text)
			}
		}
	})
	// The password that is the last failure the lockout allows locks the
	// keys, and its own step is taken all the same, as its sign-in was
	// before; a right code lifts that lockout.
	t.Run("the password's own lockout", func(t *testing.T) {
		t.Parallel()
		r := newSecondRig(t, func(o *Options) { o.AuthFailures = 1 })
		r.withSecond(t, "anna", store.RoleOperator)
		step := pendingFor(t, r.ts, "anna", "")
		if a := answerSecond(t, r.ts, step.Pending, "code", r.code(0)); a.status != 200 {
			t.Fatalf("the code: %d %s", a.status, a.text)
		}
		pendingFor(t, r.ts, "anna", "")
	})
	t.Run("opaque start's own lockout", func(t *testing.T) {
		t.Parallel()
		r := newSecondRig(t, func(o *Options) { o.AuthFailures = 1 })
		u, _ := r.withSecond(t, "anna", store.RoleOperator)
		if err := r.st.SetPasswordOpaque(t.Context(), u.Name, secondPassword, 0); err != nil {
			t.Fatal(err)
		}
		_, status, body := opaqueSignIn(t, r.ts, "anna", secondPassword, "")
		step := readSecond(status, body)
		wantPending(t, "the finish", step)
		if a := answerSecond(t, r.ts, step.Pending, "code", r.code(0)); a.status != 200 {
			t.Fatalf("the code: %d %s", a.status, a.text)
		}
	})
}

// A proof of the password is given only after the code, by login with the
// purpose proof and by OPAQUE's, and passes an asked change only then.
func TestSecondStepProof(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u, _ := r.withSecond(t, "anna", store.RoleOperator)
	// a session that passed the factor, so that it may make a key, and
	// whose password is not fresh
	sess := signedIn(t, r.st, "anna")
	if err := r.st.MarkTokenFactor(t.Context(), sessionToken(t, r.st, sess).ID); err != nil {
		t.Fatal(err)
	}
	rekey := func(bearer, proof string) (int, string) {
		t.Helper()
		return askedWith(t, r.ts, "POST", "/api/v1/users/anna/tokens", bearer, `{"label":"x"}`, proof)
	}
	check := func(what string, step secondAnswer) {
		t.Helper()
		wantPending(t, what, step)
		status, code := rekey(sess, step.Pending)
		wantAsk(t, what+": the pending token as a proof", status, code, 403, "password_proof_wrong")
		status, code = rekey(sess, "")
		wantAsk(t, what+": before the code", status, code, 403, "password_needed")
		r.clock.step(time.Minute)
		a := answerSecond(t, r.ts, step.Pending, "code", r.code(0))
		if a.status != 200 || a.Proof == "" || a.Token != "" || a.ExpiresAt.IsZero() {
			t.Fatalf("%s: the code: %d %s", what, a.status, a.text)
		}
		status, code = rekey(sess, a.Proof)
		wantAsk(t, what+": with the proof", status, code, 201, "")
		r.clock.step(passwordFresh)
	}
	check("login", signInAs(t, r.ts, "anna", `,"purpose":"proof"`))
	if n := sessionsOf(t, r.st, u.ID); n != 1 {
		t.Errorf("%d sessions after a proof", n)
	}
	if err := r.st.SetPasswordOpaque(t.Context(), u.Name, secondPassword, 0); err != nil {
		t.Fatal(err)
	}
	_, status, body := opaqueSignIn(t, r.ts, "anna", secondPassword, purposeProof)
	check("opaque", readSecond(status, body))
}

// A user of version 1 whose OPAQUE start the password sign-in takes over
// gets the proof to upgrade with only with the session of the second step
// (D66-A).
func TestSecondStepUpgrade(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withSecond(t, "anna", store.RoleOperator)
	c := opaqueClient(t)
	ke1, err := c.GenerateKE1([]byte(secondPassword))
	if err != nil {
		t.Fatal(err)
	}
	code, body := callAPI(t, r.ts, "POST", "/api/v1/login/start", "", `{"user":"anna","ke1":"`+opaqueB64.EncodeToString(ke1.Serialize())+`"}`)
	var s loginStarted
	if json.Unmarshal([]byte(body), &s); code != 200 {
		t.Fatalf("start: %d %s", code, body)
	}
	step := pendingFor(t, r.ts, "anna", `,"login":"`+s.Login+`"`)
	a := answerSecond(t, r.ts, step.Pending, "code", r.code(0))
	if a.status != 200 || a.Token == "" || a.Upgrade == "" {
		t.Fatalf("the code: %d %s", a.status, a.text)
	}
}

// A password sign-in that takes over a start gives after the code what it
// asked for itself, whatever the start's purpose was.
func TestSecondStepTakeoverPurpose(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withSecond(t, "anna", store.RoleOperator)
	for _, c := range []struct{ start, login string }{{"", purposeProof}, {purposeProof, ""}} {
		cl := opaqueClient(t)
		ke1, err := cl.GenerateKE1([]byte(secondPassword))
		if err != nil {
			t.Fatal(err)
		}
		code, body := callAPI(t, r.ts, "POST", "/api/v1/login/start", "", `{"user":"anna","ke1":"`+opaqueB64.EncodeToString(ke1.Serialize())+`","purpose":"`+c.start+`"}`)
		var s loginStarted
		if json.Unmarshal([]byte(body), &s); code != 200 {
			t.Fatalf("start: %d %s", code, body)
		}
		step := pendingFor(t, r.ts, "anna", `,"login":"`+s.Login+`","purpose":"`+c.login+`"`)
		r.clock.step(time.Minute)
		a := answerSecond(t, r.ts, step.Pending, "code", r.code(0))
		if proof := c.login == purposeProof; a.status != 200 || (a.Proof != "") != proof || (a.Token != "") == proof {
			t.Errorf("start %q, login %q: %d %s", c.start, c.login, a.status, a.text)
		}
	}
}

// One's own password change by current_password takes the code beside
// it; without it, or with a wrong one, nothing changes, and the session is
// not taken as having entered a password.
func TestSecondFactorCurrentPassword(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u, _ := r.withSecond(t, "anna", store.RoleOperator)
	sess := signedIn(t, r.st, "anna")
	change := func(more string) secondAnswer {
		t.Helper()
		return readSecond(callAPI(t, r.ts, "PUT", "/api/v1/users/anna", sess, `{"password":"placeholder-pass-9","current_password":"`+secondPassword+`"`+more+`}`))
	}
	wantRefused(t, "without a code", change(""), 403, "second_code_needed")
	wantRefused(t, "with a wrong code", change(`,"code":"`+r.wrongCode()+`"`), 403, "second_code_wrong")
	wantRefused(t, "with a code of two steps ago", change(`,"code":"`+r.code(-2)+`"`), 403, "second_code_wrong")
	if err := r.st.CheckPassword(t.Context(), "anna", secondPassword); err != nil {
		t.Fatalf("the password changed: %v", err)
	}
	var me meView
	if getJSON(t, r.ts, sess, "/api/v1/me", &me); me.PasswordUntil != nil {
		t.Error("the session is marked without a code")
	}
	if f, _, _ := r.st.Factor(t.Context(), u.ID); f.Failures != 2 {
		t.Errorf("%d failures, want 2", f.Failures)
	}
	if a := change(`,"code":"` + r.code(0) + `"`); a.status != 200 {
		t.Fatalf("with the code: %d %s", a.status, a.text)
	}
	// the code is used: no sign-in with it
	if err := r.st.SetPassword(t.Context(), "anna", secondPassword, 0); err != nil {
		t.Fatal(err)
	}
	step := pendingFor(t, r.ts, "anna", "")
	wantRefused(t, "the code again at the sign-in", answerSecond(t, r.ts, step.Pending, "code", r.code(0)), 401, "second_wrong")
}

// Wrong codes beside current_password count toward the lockout.
func TestSecondFactorCurrentPasswordLockout(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t, func(o *Options) { o.AuthFailures = 3 })
	r.withSecond(t, "anna", store.RoleOperator)
	sess := signedIn(t, r.st, "anna")
	change := func(code string) secondAnswer {
		t.Helper()
		return readSecond(callAPI(t, r.ts, "PUT", "/api/v1/users/anna", sess, `{"password":"placeholder-pass-9","current_password":"`+secondPassword+`","code":"`+code+`"}`))
	}
	for range 3 {
		wantRefused(t, "a wrong code", change(r.wrongCode()), 403, "second_code_wrong")
	}
	// the name's lockout: the session's own requests clear the address's
	wantRefused(t, "locked", change(r.code(0)), 429, "user_locked_out")
}

// providerSession adds the fake provider, links the user userID to it and
// signs in through it.
func providerSession(t *testing.T, r secondRig, f *fakeIdP, userID int64) string {
	t.Helper()
	if _, err := r.st.AddProvider(t.Context(), store.AuthProvider{Key: "cloud", Issuer: f.srv.URL, ClientID: fakeClientID, ClientSecret: f.secret, Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.AddSubjectIdentity(t.Context(), userID, "cloud", "sub-1", 0); err != nil {
		t.Fatal(err)
	}
	status, out := finish(t, r.ts, f.signIn(t, r.ts, "cloud", nil))
	token, _ := out["token"].(string)
	if status != 200 || token == "" {
		t.Fatalf("the provider's sign-in: %d %v", status, out)
	}
	return token
}

// A sign-in through a provider and by a key ask for no code; the
// provider's session is marked, a key's takes its key's mark (D61-A).
func TestSecondStepNotForProviderAndKey(t *testing.T) {
	t.Parallel()
	f := newFakeIdP(t)
	r := newSecondRig(t)
	u, _ := r.withSecond(t, "anna", store.RoleOperator)
	provided := providerSession(t, r, f, u.ID)
	if !sessionToken(t, r.st, provided).Factor {
		t.Error("the provider's session is not marked")
	}
	for _, marked := range []bool{false, true} {
		_, key, err := r.st.AddKey(t.Context(), u.ID, store.KeyOptions{Label: "phone", Factor: marked})
		if err != nil {
			t.Fatal(err)
		}
		a := readSecond(callAPI(t, r.ts, "POST", "/api/v1/login/key", key, ""))
		if a.status != 200 || a.Token == "" || a.Second != "" {
			t.Fatalf("by a key: %d %s", a.status, a.text)
		}
		if got := sessionToken(t, r.st, a.Token).Factor; got != marked {
			t.Errorf("a key's session: marked %v, its key %v", got, marked)
		}
	}
}

// After 30 wrong codes in a row the factor takes a recovery code alone
// (D75-C), which opens it to codes again.
func TestSecondStepCodesClosed(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u, codes := r.withSecond(t, "anna", store.RoleOperator)
	f, _, _ := r.st.Factor(t.Context(), u.ID)
	for range store.FactorMaxFailures - 1 {
		if _, err := r.st.FactorFailed(t.Context(), f.UUID); err != nil {
			t.Fatal(err)
		}
	}
	step := pendingFor(t, r.ts, "anna", "")
	wantRefused(t, "the thirtieth wrong code", answerSecond(t, r.ts, step.Pending, "code", r.wrongCode()), 401, "second_wrong")
	for range 4 { // refused without being judged, so it spends no try
		wantRefused(t, "a right code once closed", answerSecond(t, r.ts, step.Pending, "code", r.code(0)), 403, "second_codes_closed")
	}
	change := readSecond(callAPI(t, r.ts, "PUT", "/api/v1/users/anna", signedIn(t, r.st, "anna"), `{"password":"placeholder-pass-9","current_password":"`+secondPassword+`","code":"`+r.code(0)+`"}`))
	wantRefused(t, "current_password once closed", change, 403, "second_codes_closed")
	if a := answerSecond(t, r.ts, step.Pending, "recovery", codes[0]); a.status != 200 || a.Token == "" {
		t.Fatalf("a recovery code once closed: %d %s", a.status, a.text)
	}
	step = pendingFor(t, r.ts, "anna", "")
	if a := answerSecond(t, r.ts, step.Pending, "code", r.code(0)); a.status != 200 {
		t.Errorf("a code after the recovery code: %d %s", a.status, a.text)
	}
}

// Requests at once give one session for one pending step and one for one
// code, and judge no more than three wrong codes of a step.
func TestSecondStepAtOnce(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u, codes := r.withSecond(t, "anna", store.RoleOperator)
	atOnce := func(n int, send func(i int) secondAnswer) []secondAnswer {
		out := make([]secondAnswer, n)
		var wg sync.WaitGroup
		for i := range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				out[i] = send(i)
			}()
		}
		wg.Wait()
		return out
	}
	// postSecond is answerSecond without t, for a goroutine of its own.
	postSecond := func(pending, field, value string) secondAnswer {
		b, _ := json.Marshal(map[string]string{"pending": pending, field: value})
		resp, err := http.Post(r.ts.URL+"/api/v1/login/second", "application/json", strings.NewReader(string(b)))
		if err != nil {
			t.Error(err)
			return secondAnswer{}
		}
		defer resp.Body.Close()
		var a secondAnswer
		json.NewDecoder(resp.Body).Decode(&a)
		a.status = resp.StatusCode
		return a
	}
	passed := func(list []secondAnswer) (n int) {
		for _, a := range list {
			if a.Token != "" {
				n++
			}
		}
		return n
	}

	step := pendingFor(t, r.ts, "anna", "")
	list := atOnce(8, func(i int) secondAnswer { return postSecond(step.Pending, "recovery", codes[i]) })
	if n := passed(list); n != 1 {
		t.Errorf("one pending step, %d sessions", n)
	}

	var steps []secondAnswer
	for range 8 {
		steps = append(steps, pendingFor(t, r.ts, "anna", ""))
	}
	code := r.code(0)
	list = atOnce(8, func(i int) secondAnswer { return postSecond(steps[i].Pending, "code", code) })
	if n := passed(list); n != 1 {
		t.Errorf("one code, %d sessions", n)
	}
	if n := sessionsOf(t, r.st, u.ID); n != 2 {
		t.Errorf("%d sessions, want 2", n)
	}

	step = pendingFor(t, r.ts, "anna", "")
	before, _, _ := r.st.Factor(t.Context(), u.ID)
	wrong := r.wrongCode()
	atOnce(10, func(int) secondAnswer { return postSecond(step.Pending, "code", wrong) })
	after, _, _ := r.st.Factor(t.Context(), u.ID)
	if n := after.Failures - before.Failures; n != 3 {
		t.Errorf("%d wrong codes judged for one step, want 3", n)
	}
}

// The user is told of a wrong code after the right password, of a
// recovery code used and of the codes closed (D72-A), and nobody else is;
// the log has the failed sign-in with its step.
func TestSecondFactorTold(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var told []string
	var annaID int64
	r := newSecondRig(t, func(o *Options) {
		o.Deliverers = []push.Deliverer{push.Local(func(user int64, n notify.Notification) {
			mu.Lock()
			defer mu.Unlock()
			told = append(told, fmt.Sprintf("%d %s %v", user, n.Kind, n.Values["event"]))
		})}
	})
	u, codes := r.withSecond(t, "anna", store.RoleOperator)
	annaID = u.ID
	svc := pushService(t, r.ts)
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/me/push", signedIn(t, r.st, "anna"), svc.Subscription("/send/anna", "phone")); code != 201 {
		t.Fatalf("anna subscribes: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/me/push", "secret", svc.Subscription("/send/owner", "phone")); code != 201 {
		t.Fatalf("the owner subscribes: %d %s", code, text)
	}
	got := func(event string) bool {
		mu.Lock()
		defer mu.Unlock()
		for _, line := range told {
			if line == fmt.Sprintf("%d second_factor %s", annaID, event) {
				return true
			}
		}
		return false
	}
	step := pendingFor(t, r.ts, "anna", "")
	answerSecond(t, r.ts, step.Pending, "code", r.wrongCode())
	testkit.Eventually(t, "the wrong code told", func() bool { return got("wrong_code") })
	if a := answerSecond(t, r.ts, step.Pending, "recovery", codes[0]); a.status != 200 {
		t.Fatalf("a recovery code: %d %s", a.status, a.text)
	}
	testkit.Eventually(t, "the recovery code told", func() bool { return got("recovery_used") })
	f, _, _ := r.st.Factor(t.Context(), u.ID)
	for range store.FactorMaxFailures - 1 {
		if _, err := r.st.FactorFailed(t.Context(), f.UUID); err != nil {
			t.Fatal(err)
		}
	}
	step = pendingFor(t, r.ts, "anna", "")
	answerSecond(t, r.ts, step.Pending, "code", r.wrongCode())
	testkit.Eventually(t, "the codes closed told", func() bool { return got("codes_closed") })
	mu.Lock()
	for _, line := range told {
		if !strings.HasPrefix(line, fmt.Sprintf("%d ", annaID)) {
			t.Errorf("told to another user: %s", line)
		}
	}
	mu.Unlock()
	testkit.Eventually(t, "the log's line", func() bool {
		_, text := callAPI(t, r.ts, "GET", "/api/v1/log?kind=login_failed", "secret", "")
		text = strings.Join(strings.Fields(text), "")
		return strings.Contains(text, `"step":"code"`) && strings.Contains(text, `"level":"warn"`)
	})
}

// The audit keeps neither the pending step, the code, the recovery code
// nor anything they gave.
func TestSecondStepAudit(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	_, codes := r.withSecond(t, "anna", store.RoleOperator)
	step := pendingFor(t, r.ts, "anna", "")
	wrong := r.wrongCode()
	answerSecond(t, r.ts, step.Pending, "code", wrong)
	a := answerSecond(t, r.ts, step.Pending, "recovery", codes[0])
	if a.status != 200 {
		t.Fatalf("a recovery code: %d %s", a.status, a.text)
	}
	var text string
	testkit.Eventually(t, "the audit's rows", func() bool {
		_, text = callAPI(t, r.ts, "GET", "/api/v1/audit?limit=100", "secret", "")
		return strings.Contains(text, "/api/v1/login/second") && strings.Contains(text, "login.failed")
	})
	_, log := callAPI(t, r.ts, "GET", "/api/v1/log?limit=200", "secret", "")
	for what, secret := range map[string]string{"the pending step": step.Pending, "the recovery code": codes[0], "the session": a.Token, "the wrong code": `"` + wrong + `"`} {
		if strings.Contains(text, secret) || strings.Contains(log, secret) {
			t.Errorf("%s is kept", what)
		}
	}
}

// requiring adds a user of version 1 without a factor whose role requires
// one.
func (r secondRig) requiring(t *testing.T, name, role string) store.User {
	t.Helper()
	u := r.withPassword(t, name, role)
	if err := r.st.SetRoleSecondFactor(t.Context(), role, true, 0); err != nil {
		t.Fatal(err)
	}
	return u
}

// wantSetup fails the test unless a is the pending step that sets a factor
// up: the secret three ways, and neither a session nor a proof.
func wantSetup(t *testing.T, what string, a secondAnswer) {
	t.Helper()
	if a.status != 200 || a.Second != "enrol" || a.Pending == "" || a.ExpiresAt.IsZero() || a.Secret == "" ||
		!strings.HasPrefix(a.URI, "otpauth://totp/Massimo:") || !strings.HasPrefix(a.QR, "data:image/svg+xml") ||
		a.Token != "" || a.Proof != "" || a.Upgrade != "" || a.RecoveryCodes != nil || strings.Contains(a.text, "capabilities") {
		t.Fatalf("%s: want the setup step alone, got %d %s", what, a.status, a.text)
	}
}

// setupFor is signInAs that must answer the setup step.
func setupFor(t *testing.T, ts *httptest.Server, name string) secondAnswer {
	t.Helper()
	a := signInAs(t, ts, name, "")
	wantSetup(t, "the sign-in of "+name, a)
	return a
}

// A password sign-in by a user whose role requires a factor, and who has
// none, sets one up before it gets a session (D26-B): the secret, then its
// first code, which stores the factor and answers the session, marked,
// with the ten recovery codes. A wrong first code stores nothing.
func TestSetUpAtSignIn(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u := r.requiring(t, "anna", store.RoleOperator)
	step := setupFor(t, r.ts, "anna")
	if !step.ExpiresAt.Equal(r.clock.now().Add(5 * time.Minute)) {
		t.Errorf("the step ends %v", step.ExpiresAt)
	}
	if n := sessionsOf(t, r.st, u.ID); n != 0 {
		t.Fatalf("%d sessions before the code", n)
	}
	if code, _ := callAPI(t, r.ts, "GET", "/api/v1/me", step.Pending, ""); code != 401 {
		t.Errorf("the pending token as a bearer: %d", code)
	}
	wrong := "000000"
	for _, o := range []int64{-1, 0, 1} {
		if r.codeFrom(t, step.Secret, o) == wrong {
			wrong = "111111"
		}
	}
	// more wrong ones than a code step takes: there is nothing to guess
	for range secondTries + 1 {
		wantRefused(t, "a wrong first code", answerSecond(t, r.ts, step.Pending, "code", wrong), 403, "second_code_wrong")
	}
	if a := answerSecond(t, r.ts, step.Pending, "recovery", "abcde-fghij"); a.status != 400 {
		t.Errorf("a recovery code, where there is none yet: %d %s", a.status, a.text)
	}
	if hasFactor(t, r.st, "anna") || sessionsOf(t, r.st, u.ID) != 0 {
		t.Fatal("a factor or a session after wrong codes")
	}

	code := r.codeFrom(t, step.Secret, 0)
	a := answerSecond(t, r.ts, step.Pending, "code", code)
	if a.status != 200 || a.Token == "" || len(a.RecoveryCodes) != store.RecoveryCodeCount || a.Ended != nil || !strings.Contains(a.text, `"capabilities"`) {
		t.Fatalf("the first code: %d %s", a.status, a.text)
	}
	if !hasFactor(t, r.st, "anna") || !sessionToken(t, r.st, a.Token).Factor || sessionsOf(t, r.st, u.ID) != 1 {
		t.Error("want the factor and one session, marked")
	}
	var me meView
	if status := getJSON(t, r.ts, a.Token, "/api/v1/me", &me); status != 200 || me.PasswordUntil == nil || me.Role == nil || !me.Role.SecondFactor {
		t.Errorf("/me: %d %+v %+v", status, me.PasswordUntil, me.Role)
	}
	wantRefused(t, "the step again", answerSecond(t, r.ts, step.Pending, "code", r.codeFrom(t, step.Secret, 1)), 401, "second_not_started")

	// the next sign-in asks for a code, and the first one is used
	next := pendingFor(t, r.ts, "anna", "")
	wantRefused(t, "the setup's code again", answerSecond(t, r.ts, next.Pending, "code", code), 401, "second_wrong")
	r.clock.step(30 * time.Second)
	if a := answerSecond(t, r.ts, next.Pending, "code", r.codeFrom(t, step.Secret, 0)); a.status != 200 || a.RecoveryCodes != nil {
		t.Errorf("the next code: %d %s", a.status, a.text)
	}
}

// The setup step waits five minutes, as a code's does.
func TestSetUpAtSignInExpires(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.requiring(t, "anna", store.RoleOperator)
	step := setupFor(t, r.ts, "anna")
	r.clock.step(secondTTL)
	wantRefused(t, "after five minutes", answerSecond(t, r.ts, step.Pending, "code", r.codeFrom(t, step.Secret, 0)), 401, "second_not_started")
	if hasFactor(t, r.st, "anna") {
		t.Error("a factor from a step that ended")
	}
}

// With end_others the sessions and keys the user had end as the factor is
// stored, the new session not among them (D23-A); without it they stay,
// and stay unmarked.
func TestSetUpAtSignInEndsOthers(t *testing.T) {
	t.Parallel()
	for _, end := range []bool{false, true} {
		t.Run(fmt.Sprint(end), func(t *testing.T) {
			t.Parallel()
			r := newSecondRig(t)
			u := r.withPassword(t, "anna", store.RoleOperator)
			old := signedInSession(t, r, "anna")
			key := userKeyOf(t, r.st, "anna")
			if err := r.st.SetRoleSecondFactor(t.Context(), store.RoleOperator, true, 0); err != nil {
				t.Fatal(err)
			}
			// the running session stays (D69-A)
			if code, text := callAPI(t, r.ts, "GET", "/api/v1/me", old, ""); code != 200 {
				t.Fatalf("a running session: %d %s", code, text)
			}
			step := setupFor(t, r.ts, "anna")
			body, _ := json.Marshal(map[string]any{"pending": step.Pending, "code": r.codeFrom(t, step.Secret, 0), "end_others": end})
			a := readSecond(callAPI(t, r.ts, "POST", "/api/v1/login/second", "", string(body)))
			if a.status != 200 || a.Token == "" {
				t.Fatalf("the code: %d %s", a.status, a.text)
			}
			want, left := 200, 2
			if end {
				want, left = 401, 1
			}
			for what, bearer := range map[string]string{"session": old, "key": key} {
				if code, _ := callAPI(t, r.ts, "GET", "/api/v1/me", bearer, ""); code != want {
					t.Errorf("the old %s: %d, want %d", what, code, want)
				}
			}
			if n := sessionsOf(t, r.st, u.ID); n != left {
				t.Errorf("%d sessions, want %d", n, left)
			}
			if end != (len(a.Ended) == 2) {
				t.Errorf("ended: %v", a.Ended)
			}
			if !end {
				var me meView
				if getJSON(t, r.ts, old, "/api/v1/me", &me); me.PasswordUntil != nil {
					t.Error("the old session still has its password noted")
				}
			}
		})
	}
}

// The sign-in by OPAQUE ends in the same step; a password of version 1
// taken over from a start comes with the proof to upgrade it with.
func TestSetUpAtSignInOpaqueAndUpgrade(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	rec := opaqueRecord(t, r.ts, "secret", "anna", secondPassword)
	if code, body := callAPI(t, r.ts, "POST", "/api/v1/users", "secret", `{"name":"anna","role":"operator","record":"`+rec+`","ksf":"`+store.OpaqueKSF+`"}`); code != 201 {
		t.Fatalf("add: %d %s", code, body)
	}
	r.requiring(t, "bert", store.RoleOperator)
	_, status, body := opaqueSignIn(t, r.ts, "anna", secondPassword, "")
	wantSetup(t, "the finish", readSecond(status, body))

	c := opaqueClient(t)
	ke1, err := c.GenerateKE1([]byte(secondPassword))
	if err != nil {
		t.Fatal(err)
	}
	code, text := callAPI(t, r.ts, "POST", "/api/v1/login/start", "", `{"user":"bert","ke1":"`+opaqueB64.EncodeToString(ke1.Serialize())+`"}`)
	var s loginStarted
	if json.Unmarshal([]byte(text), &s); code != 200 {
		t.Fatalf("start: %d %s", code, text)
	}
	step := signInAs(t, r.ts, "bert", `,"login":"`+s.Login+`"`)
	wantSetup(t, "the takeover", step)
	a := answerSecond(t, r.ts, step.Pending, "code", r.codeFrom(t, step.Secret, 0))
	if a.status != 200 || a.Token == "" || a.Upgrade == "" || len(a.RecoveryCodes) == 0 {
		t.Fatalf("the code: %d %s", a.status, a.text)
	}
}

// A setup step is overtaken as a code step is: a factor stored meanwhile,
// by another sign-in, or the password set anew, ends it.
func TestSetUpAtSignInOvertaken(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.requiring(t, "anna", store.RoleOperator)
	first, second := setupFor(t, r.ts, "anna"), setupFor(t, r.ts, "anna")
	if a := answerSecond(t, r.ts, first.Pending, "code", r.codeFrom(t, first.Secret, 0)); a.status != 200 {
		t.Fatalf("the first: %d %s", a.status, a.text)
	}
	wantRefused(t, "the other step", answerSecond(t, r.ts, second.Pending, "code", r.codeFrom(t, second.Secret, 0)), 401, "second_not_started")

	r.withPassword(t, "bert", store.RoleOperator)
	step := setupFor(t, r.ts, "bert")
	if err := r.st.SetPassword(t.Context(), "bert", "placeholder-pass-9", 0); err != nil {
		t.Fatal(err)
	}
	wantRefused(t, "after a new password", answerSecond(t, r.ts, step.Pending, "code", r.codeFrom(t, step.Secret, 0)), 401, "second_not_started")
	if hasFactor(t, r.st, "bert") {
		t.Error("a factor from a step overtaken")
	}
}

// The password asked again on a running session sets nothing up: it gives
// its proof as before (D92-A). A provider's sign-in and a key's are not
// asked either (D23-A).
func TestSetUpOnlyAtASignIn(t *testing.T) {
	t.Parallel()
	f := newFakeIdP(t)
	r := newSecondRig(t)
	u := r.requiring(t, "anna", store.RoleOperator)
	a := signInAs(t, r.ts, "anna", `,"purpose":"proof"`)
	if a.status != 200 || a.Proof == "" || a.Second != "" {
		t.Errorf("the proof: %d %s", a.status, a.text)
	}
	if _, err := r.st.AddProvider(t.Context(), store.AuthProvider{Key: "cloud", Issuer: f.srv.URL, ClientID: fakeClientID, ClientSecret: f.secret, Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.AddSubjectIdentity(t.Context(), u.ID, "cloud", "sub-1", 0); err != nil {
		t.Fatal(err)
	}
	if status, out := finish(t, r.ts, f.signIn(t, r.ts, "cloud", nil)); status != 200 || out["token"] == nil {
		t.Errorf("the provider's sign-in: %d %v", status, out)
	}
	if got := readSecond(callAPI(t, r.ts, "POST", "/api/v1/login/key", userKeyOf(t, r.st, "anna"), "")); got.status != 200 || got.Token == "" {
		t.Errorf("by a key: %d %s", got.status, got.text)
	}
}

// A user who may no longer sign in when the first code comes, here a
// guest whose time ran out since the password, gets no factor: its
// recovery codes would be seen by nobody.
func TestSetUpAtSignInUserEnded(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.requiring(t, "gina", store.RoleGuest)
	end := func(u *store.User) error { u.ExpiresAt = time.Now().Add(time.Minute); return nil }
	if _, err := r.st.UpdateUser(t.Context(), "gina", end, 0); err != nil {
		t.Fatal(err)
	}
	step := setupFor(t, r.ts, "gina")
	r.clock.step(2 * time.Minute)
	wantRefused(t, "after the guest's end", answerSecond(t, r.ts, step.Pending, "code", r.codeFrom(t, step.Secret, 0)), 403, "user_account_expired")
	if hasFactor(t, r.st, "gina") {
		t.Error("a factor for a user that may not sign in")
	}
}

// Where no session can be made once the factor is stored, the answer says
// that the factor is on, and the next sign-in asks for its code.
func TestSetUpAtSignInNoSession(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.requiring(t, "anna", store.RoleOperator)
	step := setupFor(t, r.ts, "anna")
	db := storekit.Raw(t, r.st)
	if _, err := db.Exec(`CREATE TRIGGER no_session BEFORE INSERT ON tokens BEGIN SELECT RAISE(ABORT, 'no session in this test'); END`); err != nil {
		t.Fatal(err)
	}
	wantRefused(t, "the code", answerSecond(t, r.ts, step.Pending, "code", r.codeFrom(t, step.Secret, 0)), 500, "second_on_no_session")
	if !hasFactor(t, r.st, "anna") {
		t.Fatal("the answer says the factor is on, and it is not")
	}
	if _, err := db.Exec(`DROP TRIGGER no_session`); err != nil {
		t.Fatal(err)
	}
	if a := signInAs(t, r.ts, "anna", ""); a.status != 200 || a.Second != "totp" {
		t.Errorf("the next sign-in: %d %s", a.status, a.text)
	}
}

// The factor set up at a sign-in is in the log and told, as one turned on
// in My profile is.
func TestSetUpAtSignInAudit(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.requiring(t, "anna", store.RoleOperator)
	step := setupFor(t, r.ts, "anna")
	code := r.codeFrom(t, step.Secret, 0)
	a := answerSecond(t, r.ts, step.Pending, "code", code)
	if a.status != 200 {
		t.Fatalf("the code: %d %s", a.status, a.text)
	}
	lines := changeSummaries(t, r.rig, "second_factor.on", "user:anna")
	if len(lines) != 1 {
		t.Fatalf("%d change lines", len(lines))
	}
	// The sign-in keeps its row, and the factor has one beside it, by the user.
	testkit.Eventually(t, "one row of the sign-in and one of the factor", func() bool {
		signIn, on := 0, 0
		for _, row := range auditRows(t, r.ts, "secret", "?limit=100") {
			switch {
			case row.Action == "login" && row.Result == store.ResultOK && detailOf(t, row)["path"] == "/api/v1/login/second":
				signIn++
			case row.Action == "second_factor.on" && row.Target == "user:anna" && row.EffectiveUser != nil && row.EffectiveUser.Name == "anna":
				on++
			}
		}
		return signIn == 1 && on == 1
	})
	got := jsonOf(lines[0])
	for _, secret := range []string{step.Pending, code, strings.ReplaceAll(step.Secret, " ", ""), a.RecoveryCodes[0]} {
		if strings.Contains(got, secret) {
			t.Errorf("a secret in the line: %s", got)
		}
	}
}

// A role's requirement is set by whoever holds roles, the owner's by an
// owner alone, the integration's by nobody; turning it off asks for the
// password and turning it on does not. The roles, a user's view and /me
// say it.
func TestRoleSecondFactor(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	ctx := t.Context()
	if _, err := r.st.AddRole(ctx, store.Role{Key: "keeper", Capabilities: []string{"read", "roles", "users"}}, 0); err != nil {
		t.Fatal(err)
	}
	r.withPassword(t, "olga", store.RoleOwner)
	r.withPassword(t, "karl", "keeper")
	r.withPassword(t, "opal", store.RoleOperator)
	r.withPassword(t, "otto", store.RoleOperator)
	r.withSecond(t, "fred", store.RoleOperator)
	if _, err := r.st.AddUser(ctx, store.User{Name: "keys", Role: store.RoleOperator}, "", 0); err != nil {
		t.Fatal(err)
	}
	owner, keeper, plain := signedInSession(t, r, "olga"), signedInSession(t, r, "karl"), signedInSession(t, r, "opal")
	r.clock.step(passwordFresh)

	set := func(what, bearer, key, body string, status int, code string) {
		t.Helper()
		got, text := callAPI(t, r.ts, "PUT", "/api/v1/roles/"+key+"/second-factor", bearer, body)
		if got != status || code != "" && answerCode(text) != code {
			t.Errorf("%s: %d %s, want %d %q", what, got, text, status, code)
		}
	}
	required := func(key string) bool {
		t.Helper()
		role, ok, err := r.st.Role(ctx, key)
		if err != nil || !ok {
			t.Fatalf("role %s: %v %v", key, ok, err)
		}
		return role.SecondFactor
	}

	set("without roles", plain, "operator", `{"required":true}`, 403, "")
	set("no body", keeper, "operator", `{}`, 400, "")
	set("no such role", keeper, "nobody", `{"required":true}`, 404, "role_not_found")
	set("the integration's", owner, "integration", `{"required":true}`, 403, "role_immutable")
	set("the owner's, by another", keeper, "owner", `{"required":true}`, 403, "role_second_owner_only")
	set("the owner's off, by another", keeper, "owner", `{"required":false}`, 403, "role_second_owner_only")
	if required("owner") || required("integration") || required("operator") {
		t.Fatal("a refused change was made")
	}
	set("on, unasked", keeper, "operator", `{"required":true}`, 200, "")
	set("the owner's, by an owner", owner, "owner", `{"required":true}`, 200, "")
	if !required("operator") || !required("owner") {
		t.Fatal("not stored")
	}

	var list struct {
		Roles []roleView `json:"roles"`
	}
	getJSON(t, r.ts, "secret", "/api/v1/roles", &list)
	for _, ro := range list.Roles {
		switch ro.Key {
		case "operator":
			// opal and otto; fred has one, keys signs in by no password
			if !ro.SecondFactor || ro.WithoutSecondFactor != 2 {
				t.Errorf("operator: %+v", ro)
			}
		case "keeper":
			if ro.SecondFactor || ro.WithoutSecondFactor != 1 {
				t.Errorf("keeper: %+v", ro)
			}
		}
	}
	var seen userView
	if getJSON(t, r.ts, "secret", "/api/v1/users/otto", &seen); !seen.SecondFactorRequired || seen.SecondFactor {
		t.Errorf("otto: %+v", seen)
	}
	var me meView
	if getJSON(t, r.ts, plain, "/api/v1/me", &me); me.Role == nil || !me.Role.SecondFactor || !me.User.SecondFactorRequired {
		t.Errorf("/me: %+v %+v", me.Role, me.User)
	}

	set("off, a session past 5 minutes", keeper, "operator", `{"required":false}`, 403, "password_needed")
	if !required("operator") {
		t.Fatal("turned off unasked")
	}
	// the password entered again, as the dialog's proof
	proof := signInAs(t, r.ts, "karl", `,"purpose":"proof"`).Proof
	resp, text := callWith(t, r.ts, "PUT", "/api/v1/roles/operator/second-factor", keeper, `{"required":false}`, map[string]string{ProofHeader: proof})
	if resp.StatusCode != 200 || !strings.Contains(text, `"second_factor": false`) || required("operator") {
		t.Errorf("off with the password: %d %s", resp.StatusCode, text)
	}
	if lines := changeSummaries(t, r.rig, "role.second_factor", "role:operator"); len(lines) == 0 {
		t.Error("no change line")
	}
}
