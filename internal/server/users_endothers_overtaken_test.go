// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// overtakeRig is an endRig whose next sign-in past its check of the
// password meets what the test sets (Options' signInChecked).
func overtakeRig(t *testing.T) (secondRig, *meanwhile) {
	t.Helper()
	m := &meanwhile{}
	return endRig(t, func(o *Options) { o.signInChecked = m.run }), m
}

// endingChange is name's own new password with end_others, by its API key,
// proved by a proof of the password it has now: made here, sent when the
// returned function is called, from whichever goroutine that is.
func (r secondRig) endingChange(t *testing.T, name string) (change func()) {
	t.Helper()
	u, ok, err := r.st.User(t.Context(), name)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	key := userKeyOf(t, r.st, name)
	body := `{"password":"` + endNewPassword + `","proof":"` + proofFor(t, r.s, u.ID) + `","end_others":true}`
	return func() {
		resp, text, err := testkit.TryRequest(r.ts.URL, http.MethodPut, "/api/v1/users/"+name, key, body)
		if err != nil || resp.StatusCode != 200 {
			t.Errorf("the change with end_others: %v %v %s", resp, err, text)
		}
	}
}

// A sign-in that a new password with end_others overtakes leaves no session:
// neither one the ending saw nor one made after it, whether the user has a
// second factor, sets one up, or signs in with a code in place of the
// password, and at whichever step the change comes.
func TestOwnPasswordEndsASignInInFlight(t *testing.T) {
	t.Parallel()
	const name = "anna"
	for _, c := range []struct {
		what string
		// begin takes the sign-in to where the change overtakes it, and
		// returns what finishes it.
		begin func(t *testing.T, r secondRig) (finish func() secondAnswer)
		// atSession says that the change comes where the sign-in has passed
		// its checks, and before finish otherwise.
		atSession bool
		status    int
		code      string
	}{
		{"the password alone", func(t *testing.T, r secondRig) func() secondAnswer {
			r.withPassword(t, name, store.RoleOperator)
			return func() secondAnswer { return signInAs(t, r.ts, name, "") }
		}, true, 401, "login_wrong"},
		{"before the second factor's step", func(t *testing.T, r secondRig) func() secondAnswer {
			r.withSecond(t, name, store.RoleOperator)
			step := pendingFor(t, r.ts, name, "")
			return func() secondAnswer { return answerSecond(t, r.ts, step.Pending, "code", r.code(0)) }
		}, false, 401, "2fa_not_started"},
		{"at the second factor's step", func(t *testing.T, r secondRig) func() secondAnswer {
			r.withSecond(t, name, store.RoleOperator)
			step := pendingFor(t, r.ts, name, "")
			return func() secondAnswer { return answerSecond(t, r.ts, step.Pending, "code", r.code(0)) }
		}, true, 401, "login_wrong"},
		{"a factor set up at the first sign-in", func(t *testing.T, r secondRig) func() secondAnswer {
			r.requiring(t, name, store.RoleOperator)
			step := setupFor(t, r.ts, name)
			return func() secondAnswer {
				return answerSecond(t, r.ts, step.Pending, "code", r.codeFrom(t, step.Secret, 0))
			}
		}, true, 401, "2fa_not_started"},
		{"a factor set up after a reset", func(t *testing.T, r secondRig) func() secondAnswer {
			_, code := r.resetUser(t, name, store.RoleOperator)
			step := setupWith(t, r.ts, name, code)
			return func() secondAnswer {
				return answerSecond(t, r.ts, step.Pending, "code", r.codeFrom(t, step.Secret, 0))
			}
		}, true, 401, "2fa_not_started"},
		{"a code in place of the password", func(t *testing.T, r secondRig) func() secondAnswer {
			u := r.withPassword(t, name, store.RoleOperator)
			code, _, err := r.st.GivePasswordCode(t.Context(), u.ID, 0)
			if err != nil {
				t.Fatal(err)
			}
			step := readSecond(callAPI(t, r.ts, "POST", "/api/v1/login/code", "", `{"user":"`+name+`","code":"`+code+`"}`))
			if step.Second != "password" {
				t.Fatalf("the sign-in with a code: %d %s", step.status, step.text)
			}
			return func() secondAnswer { return answerSecond(t, r.ts, step.Pending, "password", "placeholder-pass-7") }
		}, true, 403, "2fa_setup_code_wrong"},
		// the code stays for its asking after the password is set, so that
		// the password alone ends this sign-in
		{"a code in place of the password after a reset", func(t *testing.T, r secondRig) func() secondAnswer {
			u, _ := r.resetUser(t, name, store.RoleOperator)
			code, _, err := r.st.GivePasswordCode(t.Context(), u.ID, 0)
			if err != nil {
				t.Fatal(err)
			}
			step := readSecond(callAPI(t, r.ts, "POST", "/api/v1/login/code", "", `{"user":"`+name+`","code":"`+code+`"}`))
			setup := answerSecond(t, r.ts, step.Pending, "password", "placeholder-pass-7")
			wantSetup(t, "the password's step", setup)
			return func() secondAnswer {
				return answerSecond(t, r.ts, setup.Pending, "code", r.codeFrom(t, setup.Secret, 0))
			}
		}, true, 401, "2fa_not_started"},
	} {
		t.Run(c.what, func(t *testing.T) {
			t.Parallel()
			r, m := overtakeRig(t)
			finish := c.begin(t, r)
			change := r.endingChange(t, name)
			ran := false
			if c.atSession {
				m.set(func() { ran = true; change() })
			} else {
				change()
			}
			a := finish()
			if c.atSession && !ran {
				t.Fatal("the sign-in never came to its session")
			}
			wantRefused(t, "the overtaken sign-in", a, c.status, c.code)
			u, _, err := r.st.User(t.Context(), name)
			if err != nil {
				t.Fatal(err)
			}
			if n := sessionsOf(t, r.st, u.ID); n != 0 {
				t.Errorf("%d sessions", n)
			}
			if err := r.st.CheckPassword(t.Context(), name, endNewPassword); err != nil {
				t.Errorf("the new password: %v", err)
			}
		})
	}
}

// A change of one's own password refused because another password was
// stored meanwhile forgets what it had entered on its session, the code
// given beside the password too, and ends nothing.
func TestOvertakenOwnChangeForgetsMarksAndEndsNothing(t *testing.T) {
	t.Parallel()
	m := &meanwhile{}
	r := endRig(t, func(o *Options) { o.passwordChecked = m.run })
	u, _ := r.withSecond(t, "anna", store.RoleOperator)
	e := endTokensOf(t, r, "anna")
	ids := e.ids(t, r)
	m.set(func() {
		if err := r.st.SetPassword(t.Context(), "anna", "placeholder-pass-7", 0); err != nil {
			t.Error(err)
		}
	})
	code, text := callAPI(t, r.ts, "PUT", endOwnPath, e.caller, endOwn(`,"end_others":true,"code":"`+r.code(0)+`"`))
	if code != 403 {
		t.Fatalf("the overtaken change: %d %s", code, text)
	}
	now := r.s.askNow()
	if _, _, ok := r.s.marks.until(ids.caller, now); ok {
		t.Error("the session keeps the mark of a password that is gone")
	}
	if _, _, ok := r.s.codeMarks.until(ids.caller, now); ok {
		t.Error("the session keeps the mark of the code given beside it")
	}
	if other, key, caller := e.alive(t, r); !other || !key || !caller {
		t.Errorf("a refused change ended: other session %v, key %v, calling session %v", other, key, caller)
	}
	if n := sessionsOf(t, r.st, u.ID); n != 2 {
		t.Errorf("%d sessions, want the two there were", n)
	}
}

// The write that upgrades a password of version 1 is held to the password
// its proof was of, as any other write of one's own.
func TestOvertakenUpgradeKeepsThePassword(t *testing.T) {
	t.Parallel()
	m := &meanwhile{}
	c := newChangeRig(t, func(o *Options) { o.passwordChecked = m.run })
	if err := c.st.SetPassword(t.Context(), "anna", changeOld, 0); err != nil {
		t.Fatal(err)
	}
	token := c.session(t)
	code, body := c.signInByPassword(t)
	var in struct{ Upgrade string }
	json.Unmarshal([]byte(body), &in)
	if code != 200 || in.Upgrade == "" {
		t.Fatalf("the sign-in of version 1: %d %s", code, body)
	}
	rec := opaqueRecord(t, c.ts, token, "anna", changeOld)
	m.set(c.ownerSets(t))
	code, body = callAPI(t, c.ts, "PUT", "/api/v1/users/anna", token, `{"record":"`+rec+`","ksf":"`+store.OpaqueKSF+`","proof":"`+in.Upgrade+`"}`)
	if code != 403 {
		t.Errorf("the overtaken upgrade: %d %s", code, body)
	}
	c.ownersHolds(t)
}

// A client that goes away once its own password is stored, before the other
// fields are written, stops neither them nor end_others: the password is
// written first for a user without users, and what follows it cannot be left
// undone.
func TestOwnPasswordEndsOthersWithTheClientGone(t *testing.T) {
	t.Parallel()
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	c := newChangeRig(t, asking, func(o *Options) { o.writeJudged = leave })
	other, caller := c.session(t), c.session(t)
	body := `{"password":"` + changeNew + `","display_name":"Anna S.","end_others":true,"proof":"` + c.proof(t, changeOld) + `"}`
	req := httptest.NewRequest("PUT", "/api/v1/users/anna", strings.NewReader(body)).WithContext(ctx)
	req.Header.Set("Authorization", "Bearer "+caller)
	rec := httptest.NewRecorder()
	c.ts.Config.Handler.ServeHTTP(rec, req)
	if ctx.Err() == nil {
		t.Fatal("the client never left: the fields' write was not reached")
	}
	if rec.Code != 200 {
		t.Errorf("the change: %d %s", rec.Code, rec.Body)
	}
	if err := c.st.CheckPassword(t.Context(), "anna", changeNew); err != nil {
		t.Errorf("the new password: %v", err)
	}
	if u, _, err := c.st.User(t.Context(), "anna"); err != nil || u.DisplayName != "Anna S." {
		t.Errorf("the display name: %q, %v", u.DisplayName, err)
	}
	if code, _ := callAPI(t, c.ts, "GET", "/api/v1/me", other, ""); code != 401 {
		t.Errorf("the other session is not ended: %d", code)
	}
	if code, _ := callAPI(t, c.ts, "GET", "/api/v1/me", caller, ""); code != 200 {
		t.Errorf("the calling session: %d", code)
	}
}
