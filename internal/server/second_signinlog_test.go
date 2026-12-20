// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The log's lines of a sign-in that waits for its second step, and of how
// its factor passed (AP SecondFactor v1.23, Block 33, D130-A).

import (
	"encoding/json"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// signInLine is a line of the log of a sign-in: its kind and level, and
// what its summary says.
type signInLine struct {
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
				out = append(out, signInLine{Kind: ev.Kind, Level: ev.Level, Summary: d.Summary})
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

// No line of the sign-in carries what was sent: the password, a code, a
// recovery code, a secret or the pending token.
func TestSignInLogKeepsNoSecret(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.requiring(t, "bob", store.RoleOperator)
	_, codes := r.withSecond(t, "anna", store.RoleOperator)
	step := pendingFor(t, r.ts, "anna", "")
	wrong := r.wrongCode()
	answerSecond(t, r.ts, step.Pending, "code", wrong)
	right := r.code(0)
	a := answerSecond(t, r.ts, step.Pending, "code", codes[0])
	setup := setupFor(t, r.ts, "bob")
	first := r.codeFrom(t, setup.Secret, 0)
	b := answerSecond(t, r.ts, setup.Pending, "code", first)
	if a.status != 200 || b.status != 200 {
		t.Fatalf("the sign-ins: %d %d", a.status, b.status)
	}
	var text string
	for _, kind := range []string{"login_pending", "login", "login_failed"} {
		for _, ev := range storekit.Events(t, r.st, store.EventQuery{Server: true, Kind: kind, Audit: true, Limit: 100}) {
			text += string(ev.Data) + "\n"
		}
	}
	if !strings.Contains(text, "login_pending") && !strings.Contains(text, `"step"`) {
		t.Fatalf("no lines read: %q", text)
	}
	for what, secret := range map[string]string{
		"the password": secondPassword, "a wrong code": wrong, "a code": right, "a recovery code": codes[0],
		"the pending token": step.Pending, "the setup's token": setup.Pending, "the secret": setup.Secret,
		"the first code": first, "the session": a.Token, "the new session": b.Token,
	} {
		if secret != "" && strings.Contains(text, secret) {
			t.Errorf("%s is in a line", what)
		}
	}
}

// login_pending is audit-only, at info, and no alert whatever the reader
// holds; settleRules and the alerts have no rule for it.
func TestSignInLogPendingIsNoAlert(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withSecond(t, "anna", store.RoleOperator)
	pendingFor(t, r.ts, "anna", "")
	evs := storekit.Events(t, r.st, store.EventQuery{Server: true, Kind: "login_pending", Limit: 10})
	if len(evs) != 0 {
		t.Errorf("%d lines of the read visibility", len(evs))
	}
	evs = storekit.Events(t, r.st, store.EventQuery{Server: true, Kind: "login_pending", Audit: true, Limit: 10})
	if len(evs) != 1 || evs[0].Level != store.LevelInfo || evs[0].Visibility != store.VisibilityAudit {
		t.Fatalf("the lines %+v, want one audit-only line at info", evs)
	}
	var alerts logAlertsView
	if code := getJSON(t, r.ts, "secret", "/api/v1/log/alerts", &alerts); code != 200 {
		t.Fatalf("GET /api/v1/log/alerts: %d", code)
	}
	for _, a := range alerts.Alerts {
		if a.Kind == "login_pending" {
			t.Errorf("an alert of login_pending: %+v", a)
		}
	}
	if _, ok := settleRules["login_pending"]; ok {
		t.Error("settleRules has login_pending")
	}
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
