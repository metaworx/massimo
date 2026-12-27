// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The log's lines of a sign-in that waits for its second step, and of how
// its factor passed (AP SecondFactor v1.23, Block 33, D130-A).

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// signInLine is a line of the log of a sign-in: its kind and level, and
// what its summary says.
type signInLine struct {
	ID      int64
	Kind    string
	Level   int
	Summary map[string]any
}

// line reads the field of the line's summary as text, "" for none.
func (l signInLine) line(key string) string {
	s, _ := l.Summary[key].(string)
	return s
}

// signInLines returns the audit's lines of the kinds the log keeps of
// user's sign-ins, oldest first.
func signInLines(t *testing.T, st *store.Store, user string) []signInLine {
	t.Helper()
	var out []signInLine
	for _, kind := range []string{"login_pending", "login", "login_failed"} {
		for _, ev := range storekit.Events(t, st, store.EventQuery{Server: true, Kind: kind, Audit: true, Limit: 100, Forward: true}) {
			var d struct {
				Summary map[string]any `json:"summary"`
			}
			if err := json.Unmarshal(ev.Data, &d); err != nil {
				t.Fatalf("the data of %s: %v", ev.Kind, err)
			}
			if d.Summary["user"] == user {
				out = append(out, signInLine{ID: ev.ID, Kind: ev.Kind, Level: ev.Level, Summary: d.Summary})
			}
		}
	}
	return out
}

// wantLines fails the test unless the user's sign-in lines are exactly
// want, as "kind", "kind step=x" or "kind second=y", pending ones first
// of each sign-in: the lines of each kind are in order.
func wantLines(t *testing.T, what string, st *store.Store, user string, want ...string) {
	t.Helper()
	var got []string
	for _, kind := range []string{"login_pending", "login", "login_failed"} {
		for _, l := range signInLines(t, st, user) {
			if l.Kind != kind {
				continue
			}
			s := l.Kind
			if v := l.line("step"); v != "" {
				s += " step=" + v
			}
			if v := l.line("second"); v != "" {
				s += " second=" + v
			}
			if l.line("remote") == "" {
				s += " (no remote)"
			}
			got = append(got, s)
		}
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("%s: the lines are %q, want %q", what, got, want)
	}
	// the kinds are read apart: a sign-in's login_pending is written before
	// its login, so the nth of one has a lower id than the nth of the other
	var pending, login []signInLine
	for _, l := range signInLines(t, st, user) {
		switch l.Kind {
		case "login_pending":
			pending = append(pending, l)
		case "login":
			login = append(login, l)
		}
	}
	if len(pending) > 0 && len(login) > 0 {
		for i := range min(len(pending), len(login)) {
			if pending[i].ID >= login[i].ID {
				t.Errorf("%s: the login_pending line %d (id %d) is not before its login line (id %d)", what, i, pending[i].ID, login[i].ID)
			}
		}
	}
}

// A password then a right code writes login_pending with the step code,
// then login with second code; a recovery code gives second recovery; a
// sign-in with no second step has no second.
func TestSignInLogSecondFactor(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	_, codes := r.withSecond(t, "anna", store.RoleOperator)
	step := pendingFor(t, r.ts, "anna", "")
	wantLines(t, "the step", r.st, "anna", "login_pending step=code")
	if a := answerSecond(t, r.ts, step.Pending, "code", r.code(0)); a.status != 200 || a.Token == "" {
		t.Fatalf("the code: %d %s", a.status, a.text)
	}
	wantLines(t, "the code", r.st, "anna", "login_pending step=code", "login second=code")
	lines := signInLines(t, r.st, "anna")
	if lines[0].Level != store.LevelInfo || lines[1].Level != store.LevelInfo {
		t.Errorf("the levels %d %d, want info", lines[0].Level, lines[1].Level)
	}

	step = pendingFor(t, r.ts, "anna", "")
	if a := answerSecond(t, r.ts, step.Pending, "code", codes[0]); a.status != 200 || a.Token == "" {
		t.Fatalf("the recovery code: %d %s", a.status, a.text)
	}
	wantLines(t, "the recovery code", r.st, "anna",
		"login_pending step=code", "login_pending step=code", "login second=code", "login second=recovery")

	// no second step: no second
	r.withPassword(t, "bob", store.RoleOperator)
	if a := signInAs(t, r.ts, "bob", ""); a.status != 200 || a.Token == "" {
		t.Fatalf("a sign-in without a factor: %d %s", a.status, a.text)
	}
	wantLines(t, "no factor", r.st, "bob", "login")
}

// A wrong code stays a login_failed with its step and writes nothing
// more, and the lockout counts as it did: a pending step counts only the
// password.
func TestSignInLogWrongCode(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t, func(o *Options) { o.AuthFailures = 4 })
	r.withSecond(t, "anna", store.RoleOperator)
	first := pendingFor(t, r.ts, "anna", "")                                                                      // 1
	wantRefused(t, "a wrong code", answerSecond(t, r.ts, first.Pending, "code", r.wrongCode()), 401, "2fa_wrong") // 2
	second := pendingFor(t, r.ts, "anna", "")                                                                     // 3
	wantRefused(t, "the fourth failure", answerSecond(t, r.ts, second.Pending, "code", r.wrongCode()), 401, "2fa_wrong")
	wantRefused(t, "locked", signInAs(t, r.ts, "anna", ""), 429, "address_locked_out")
	wantLines(t, "wrong codes", r.st, "anna", "login_pending step=code", "login_pending step=code", "login_failed step=code", "login_failed step=code")
}

// A first sign-in that sets a factor up writes the step setup and then
// second setup; a skip gives second skip.
func TestSignInLogSetupAndSkip(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.requiring(t, "anna", store.RoleOperator)
	step := setupFor(t, r.ts, "anna")
	wantLines(t, "the step", r.st, "anna", "login_pending step=setup")
	// a wrong first code is no line of the sign-in
	wantRefused(t, "a wrong first code", answerSecond(t, r.ts, step.Pending, "code", "000000x"), 403, "2fa_code_wrong")
	wantLines(t, "the wrong first code", r.st, "anna", "login_pending step=setup")
	if a := answerSecond(t, r.ts, step.Pending, "code", r.codeFrom(t, step.Secret, 0)); a.status != 200 || a.Token == "" {
		t.Fatalf("the first code: %d %s", a.status, a.text)
	}
	wantLines(t, "the first code", r.st, "anna", "login_pending step=setup", "login second=setup")

	r.requiring(t, "bob", store.RoleOperator)
	skip := skipStep(t, r.ts, setupFor(t, r.ts, "bob").Pending)
	if skip.status != 200 || skip.Token == "" {
		t.Fatalf("skip: %d %s", skip.status, skip.text)
	}
	wantLines(t, "skip", r.st, "bob", "login_pending step=setup", "login second=skip")
}

// After a reset the password asks the one-time code (step setup_code); the
// move to the step that sets a factor up writes no second pending line,
// and the end says setup or skip.
func TestSignInLogAfterReset(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	requireFactor(t, r.st, "setpoint")
	_, code := r.resetUser(t, "anna", store.RoleOperator)
	setup := setupWith(t, r.ts, "anna", code)
	wantLines(t, "the one-time code", r.st, "anna", "login_pending step=setup_code")
	if a := answerSecond(t, r.ts, setup.Pending, "code", r.codeFrom(t, setup.Secret, 0)); a.status != 200 || a.Token == "" {
		t.Fatalf("the first code: %d %s", a.status, a.text)
	}
	wantLines(t, "the factor", r.st, "anna", "login_pending step=setup_code", "login second=setup")

	_, code = r.resetUser(t, "bob", store.RoleOperator)
	if a := skipStep(t, r.ts, setupWith(t, r.ts, "bob", code).Pending); a.status != 200 || a.Token == "" {
		t.Fatalf("skip: %d %s", a.status, a.text)
	}
	wantLines(t, "skip", r.st, "bob", "login_pending step=setup_code", "login second=skip")
}

// A sign-in with a one-time code in place of the password asks a password
// (step password), or the factor's code first (step code, then no second
// line); its end says how the factor passed, and says none where there is
// no factor.
func TestSignInLogOneTimeCodeInPlaceOfPassword(t *testing.T) {
	t.Parallel()
	r := newCodeRig(t)
	_, code := r.newCodeUser(t, "set", store.RoleViewer)
	step := r.passwordStepWith(t, "set", code)
	wantLines(t, "the code", r.st, "set", "login_pending step=password")
	r.wantSession(t, "the password", r.choose(t, step, typed), false)
	wantLines(t, "no factor", r.st, "set", "login_pending step=password", "login")

	_, recovery := r.withSecond(t, "fay", store.RoleViewer)
	code = r.passwordCode(t, r.owner, "fay")
	step = atStep(t, "the code", r.loginWithCode(t, "fay", code), "code")
	wantLines(t, "the factor's step", r.st, "fay", "login_pending step=code")
	next := atStep(t, "a recovery code", r.choose(t, step, map[string]any{"code": recovery[0]}), "password")
	wantLines(t, "the step after", r.st, "fay", "login_pending step=code")
	r.wantSession(t, "the password", r.choose(t, next, typed), true)
	wantLines(t, "the end", r.st, "fay", "login_pending step=code", "login second=recovery")
}

// A proof of the password is no sign-in: with a second step or without,
// it writes no sign-in line.
func TestSignInLogProofWritesNone(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withSecond(t, "anna", store.RoleOperator)
	r.withPassword(t, "bob", store.RoleOperator)
	step := signInAs(t, r.ts, "anna", `,"purpose":"proof"`)
	wantPending(t, "the proof's step", step)
	if a := answerSecond(t, r.ts, step.Pending, "code", r.code(0)); a.status != 200 || a.Proof == "" {
		t.Fatalf("the code: %d %s", a.status, a.text)
	}
	if a := signInAs(t, r.ts, "bob", `,"purpose":"proof"`); a.status != 200 || a.Proof == "" {
		t.Fatalf("a proof without a step: %d %s", a.status, a.text)
	}
	wantLines(t, "a proof with a step", r.st, "anna")
	wantLines(t, "a proof without", r.st, "bob")
}

// No line the sign-ins wrote carries what was sent: the password, a wrong
// code, the right app code, a recovery code, a secret, a first code or a
// pending token. Every line of the log is read, whatever its kind (the
// factor's own lines, the changes), and the audit's rows. A one-time code
// is looked for where its digits stand alone (testkit.HoldsSecret): the same
// six digits are in the fraction of a time now and then, and are no leak.
func TestSignInLogKeepsNoSecret(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.requiring(t, "bob", store.RoleOperator)
	_, codes := r.withSecond(t, "anna", store.RoleOperator)
	// the app's code after a wrong one, in one flow
	step := pendingFor(t, r.ts, "anna", "")
	wrong := r.wrongCode()
	answerSecond(t, r.ts, step.Pending, "code", wrong)
	right := r.code(0)
	a := answerSecond(t, r.ts, step.Pending, "code", right)
	// a recovery code, in another
	step2 := pendingFor(t, r.ts, "anna", "")
	b := answerSecond(t, r.ts, step2.Pending, "code", codes[0])
	// a first sign-in that sets a factor up
	setup := setupFor(t, r.ts, "bob")
	first := r.codeFrom(t, setup.Secret, 0)
	c := answerSecond(t, r.ts, setup.Pending, "code", first)
	for what, got := range map[string]secondAnswer{"the app's code": a, "the recovery code": b, "the first code": c} {
		if got.status != 200 || got.Token == "" {
			t.Fatalf("%s: %d %s", what, got.status, got.text)
		}
	}
	var text string
	var kinds []string
	for _, ev := range storekit.Events(t, r.st, store.EventQuery{Server: true, Audit: true, Limit: store.MaxEventsPage}) {
		text += string(ev.Data) + "\n"
		kinds = append(kinds, ev.Kind)
	}
	for _, kind := range []string{"login_pending", "login", "login_failed", "change"} {
		if !slices.Contains(kinds, kind) {
			t.Fatalf("no line of the kind %s was read: %v", kind, kinds)
		}
	}
	if !strings.Contains(text, `"step"`) || !strings.Contains(text, `"second"`) {
		t.Fatalf("the sign-in lines' fields were not read: %q", text)
	}
	_, audit := callAPI(t, r.ts, "GET", "/api/v1/audit?limit=200", "secret", "")
	if !strings.Contains(audit, "/api/v1/login/second") {
		t.Fatalf("the audit's rows were not read: %q", audit)
	}
	text += audit
	for what, secret := range map[string]string{
		"the password": secondPassword, "a wrong code": wrong, "the app's code": right, "a recovery code": codes[0],
		"a pending token": step.Pending, "the recovery step's token": step2.Pending, "the setup's token": setup.Pending,
		"the secret": setup.Secret, "the first code": first,
		"a session": a.Token, "the second session": b.Token, "the third session": c.Token,
	} {
		if secret == "" {
			t.Fatalf("%s was not given", what)
		}
		if testkit.HoldsSecret(text, secret) {
			t.Errorf("%s is in a line or a row", what)
		}
	}
}

// login_pending is audit-only, at info, and no alert whatever the reader
// holds: a holder of audit, of users or guests without it, an owner, a
// plain user; settleRules has no rule for it. A failed sign-in beside it is
// an alert the readers who may see it do see, so that the lists are read.
func TestSignInLogPendingIsNoAlert(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withSecond(t, "anna", store.RoleOperator)
	step := pendingFor(t, r.ts, "anna", "")
	answerSecond(t, r.ts, step.Pending, "code", r.wrongCode())
	evs := storekit.Events(t, r.st, store.EventQuery{Server: true, Kind: "login_pending", Limit: 10})
	if len(evs) != 0 {
		t.Errorf("%d lines of the read visibility", len(evs))
	}
	evs = storekit.Events(t, r.st, store.EventQuery{Server: true, Kind: "login_pending", Audit: true, Limit: 10})
	if len(evs) != 1 || evs[0].Level != store.LevelInfo || evs[0].Visibility != store.VisibilityAudit {
		t.Fatalf("the lines %+v, want one audit-only line at info", evs)
	}
	base := slices.Clone(roleSets[store.RoleOperator])
	for key, caps := range map[string][]string{"auditor": {"audit"}, "keeper": {"users"}, "guestkeeper": {"guests"}} {
		if _, err := r.st.AddRole(t.Context(), store.Role{Key: key, Capabilities: append(slices.Clone(base), caps...)}, 0); err != nil {
			t.Fatal(err)
		}
	}
	readers := map[string]string{"the key": "secret"}
	for name, role := range map[string]string{"auditor": "auditor", "keeper": "keeper", "guestkeeper": "guestkeeper",
		"olga": store.RoleOwner, "vera": store.RoleViewer, "otto": store.RoleOperator} {
		readers[name] = userToken(t, r.st, name, role)
	}
	failedSeen := 0
	for who, token := range readers {
		var alerts logAlertsView
		if code := getJSON(t, r.ts, token, "/api/v1/log/alerts", &alerts); code != 200 {
			t.Fatalf("GET /api/v1/log/alerts as %s: %d", who, code)
		}
		for _, a := range alerts.Alerts {
			switch a.Kind {
			case "login_pending":
				t.Errorf("%s: an alert of login_pending: %+v", who, a)
			case "login_failed":
				failedSeen++
			}
		}
	}
	if failedSeen == 0 {
		t.Error("no reader saw the failed sign-in's alert: the lists were not read as they should be")
	}
	if _, ok := settleRules["login_pending"]; ok {
		t.Error("settleRules has login_pending")
	}
}

// A provider's sign-in held for the factor is one login_pending line, step
// code, and after the code a login line, second code; after a reset it is
// one with step setup_code and a skip gives second skip; with a one-time
// code in place of the password, the step after the code (password, then
// setup) writes no second line.
func TestSignInLogProvider(t *testing.T) {
	t.Parallel()
	t.Run("the factor", func(t *testing.T) {
		t.Parallel()
		r := limitedRig(t, func(o *Options) { o.AuthFailures = 100 })
		anna, _ := r.withSecond(t, "anna", store.RoleOperator)
		signIn := viaProvider(t, r, anna)
		if err := r.st.SetProviderFactor(t.Context(), anna.ID, true); err != nil {
			t.Fatal(err)
		}
		step := signIn()
		if step.Second != "totp" || step.Pending == "" {
			t.Fatalf("the provider's step: %d %s", step.status, step.text)
		}
		wantLines(t, "the step", r.st, "anna", "login_pending step=code")
		if a := answerSecond(t, r.ts, step.Pending, "code", r.code(0)); a.status != 200 || a.Token == "" {
			t.Fatalf("the code: %d %s", a.status, a.text)
		}
		wantLines(t, "the code", r.st, "anna", "login_pending step=code", "login second=code")
	})
	t.Run("after a reset", func(t *testing.T) {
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
		step := signIn()
		wantLines(t, "the step", r.st, "anna", "login_pending step=setup_code")
		if a := answerSecond(t, r.ts, step.Pending, "code", code); a.Second != "enrol" {
			t.Fatalf("the one-time code: %d %s", a.status, a.text)
		}
		if a := r.postSecond(t, map[string]any{"pending": step.Pending, "skip": true}); a.status != 200 || a.Token == "" {
			t.Fatalf("skip: %d %s", a.status, a.text)
		}
		wantLines(t, "skip", r.st, "anna", "login_pending step=setup_code", "login second=skip")
	})
	t.Run("a code in place of the password", func(t *testing.T) {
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
		if a := answerSecond(t, r.ts, step.Pending, "code", code); a.Second != "password" {
			t.Fatalf("the code: %d %s", a.status, a.text)
		}
		if a := r.postSecond(t, map[string]any{"pending": step.Pending, "new_code": true}); a.Second != "enrol" {
			t.Fatalf("staying with codes: %d %s", a.status, a.text)
		}
		if a := r.postSecond(t, map[string]any{"pending": step.Pending, "skip": true}); a.status != 200 || a.Token == "" {
			t.Fatalf("skip: %d %s", a.status, a.text)
		}
		wantLines(t, "the end", r.st, "anna", "login_pending step=setup_code", "login second=skip")
	})
}

// A sign-in by OPAQUE (its start counted as a failure, as the password's
// is) writes the same lines: one pending step, and the login with how the
// code passed.
func TestSignInLogOpaque(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	u, _ := r.withSecond(t, "anna", store.RoleOperator)
	if err := r.st.SetPasswordOpaque(t.Context(), u.Name, secondPassword, 0); err != nil {
		t.Fatal(err)
	}
	_, status, body := opaqueSignIn(t, r.ts, "anna", secondPassword, "")
	step := readSecond(status, body)
	wantPending(t, "the finish", step)
	wantLines(t, "the step", r.st, "anna", "login_pending step=code")
	if a := answerSecond(t, r.ts, step.Pending, "code", r.code(0)); a.status != 200 || a.Token == "" {
		t.Fatalf("the code: %d %s", a.status, a.text)
	}
	wantLines(t, "the code", r.st, "anna", "login_pending step=code", "login second=code")
}

// A pending step counts nothing in the lockout, with the line or without:
// three passwords at a limit of three lock the fourth, as before.
func TestSignInLogPendingCountsNothing(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t, func(o *Options) { o.AuthFailures = 3 })
	r.withSecond(t, "anna", store.RoleOperator)
	for range 3 {
		pendingFor(t, r.ts, "anna", "")
	}
	wantRefused(t, "the fourth password", signInAs(t, r.ts, "anna", ""), 429, "address_locked_out")
	wantLines(t, "the lines", r.st, "anna", "login_pending step=code", "login_pending step=code", "login_pending step=code")
}
