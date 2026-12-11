// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A reset of a user's second factor as an open alert, which the user is
// told of as of a failed sign-in (AP SecondFactor v1.8, Block 11: D88-C,
// D94-C).

import (
	"encoding/json"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
)

// resetsOf are the resets an answer of GET /api/v1/me, or of a sign-in,
// lists.
func resetsOf(t *testing.T, body string) []factorResetNotice {
	t.Helper()
	var out struct {
		FactorResets []factorResetNotice `json:"factor_resets"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatalf("%v: %s", err, body)
	}
	return out.FactorResets
}

// myResets are the resets GET /api/v1/me lists to token.
func myResets(t *testing.T, r secondRig, token string) []factorResetNotice {
	t.Helper()
	status, body := callAPI(t, r.ts, "GET", "/api/v1/me", token, "")
	if status != 200 {
		t.Fatalf("me: %d %s", status, body)
	}
	return resetsOf(t, body)
}

// resetAlerts are the open alerts of resets that token's user has, by
// their lines' ids: whether each has settle.
func resetAlerts(t *testing.T, r secondRig, token string) map[int64]bool {
	t.Helper()
	alerts, _ := alertsOf(t, r.ts, token, "")
	out := map[int64]bool{}
	for _, a := range alerts {
		if a.Kind == kindFactorReset {
			out[a.ID] = a.Settle != nil && *a.Settle
		}
	}
	return out
}

// A reset stays an open alert: its user is told at the next sign-in and by
// GET /api/v1/me, by whom and when; whoever manages the user sees it, and
// nobody else; the user's settle settles it for everyone.
func TestResetSecondFactorIsAnAlert(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withSecond(t, "anna", store.RoleOperator)
	r.withKeeper(t, "mona") // users, without audit
	r.withPassword(t, "vera", store.RoleViewer)
	manager, other := signedInSession(t, r, "mona"), signedInSession(t, r, "vera")
	factorCall(t, r, "DELETE", factorPath("anna"), manager, "", "").want(t, "the reset", 200, "")

	signIn := signInAs(t, r.ts, "anna", "")
	told := resetsOf(t, signIn.text)
	if signIn.status != 200 || len(told) != 1 || told[0].By != "mona" || told[0].Time.IsZero() {
		t.Fatalf("the sign-in after the reset: %d %s", signIn.status, signIn.text)
	}
	id := told[0].ID
	if got := myResets(t, r, signIn.Token); len(got) != 1 || got[0].ID != id {
		t.Errorf("me: %+v, want the reset of line %d", got, id)
	}
	for who, token := range map[string]string{"a holder of users": manager, "the owner's key": "secret"} {
		if got := resetAlerts(t, r, token); len(got) != 1 || !got[id] {
			t.Errorf("the alerts of %s: %v, want line %d to settle", who, got, id)
		}
	}
	if got := resetAlerts(t, r, other); len(got) != 0 {
		t.Errorf("the alerts of another user: %v", got)
	}
	if got := myResets(t, r, other); len(got) != 0 {
		t.Errorf("another user is told: %+v", got)
	}
	if status, code := settleAlert(t, r.ts, other, id); status != 404 || code != "alert_unknown" {
		t.Errorf("another user settles it: %d %q", status, code)
	}
	if status, code := settleAlert(t, r.ts, signIn.Token, id); status != 200 {
		t.Fatalf("the user's own settle: %d %q", status, code)
	}
	if got := myResets(t, r, signIn.Token); len(got) != 0 {
		t.Errorf("me after the settle: %+v", got)
	}
	if got := resetAlerts(t, r, manager); len(got) != 0 {
		t.Errorf("the manager's alerts after the user's settle: %v", got)
	}
}

// Setting a new factor up settles the user's open resets, in My profile
// and at a sign-in that a role requires it of.
func TestNewSecondFactorSettlesReset(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	r.withKeeper(t, "mona")
	manager := signedInSession(t, r, "mona")
	reset := func(name string) {
		t.Helper()
		factorCall(t, r, "DELETE", factorPath(name), manager, "", "").want(t, "the reset of "+name, 200, "")
	}

	r.withSecond(t, "anna", store.RoleViewer)
	r.withSecond(t, "bert", store.RoleViewer)
	reset("anna")
	reset("bert")
	sess := signedInSession(t, r, "anna")
	start := factorCall(t, r, "POST", factorPath("anna"), sess, "", "")
	factorCall(t, r, "PUT", factorPath("anna"), sess, `{"code":"`+r.codeFrom(t, start.Secret, 0)+`"}`, "").want(t, "a new factor", 200, "")
	if got := myResets(t, r, sess); len(got) != 0 {
		t.Errorf("anna with a new factor: %+v", got)
	}
	if got := resetAlerts(t, r, manager); len(got) != 1 {
		t.Errorf("the manager's alerts: %v, want bert's alone", got)
	}

	if status, text := callAPI(t, r.ts, "PUT", "/api/v1/roles/operator/second-factor", "secret", `{"required":true}`); status != 200 {
		t.Fatalf("the role: %d %s", status, text)
	}
	r.withSecond(t, "carl", store.RoleOperator)
	reset("carl")
	step := signInAs(t, r.ts, "carl", "")
	var setup struct {
		Pending string `json:"pending"`
		Secret  string `json:"secret"`
	}
	if err := json.Unmarshal([]byte(step.text), &setup); err != nil || setup.Secret == "" {
		t.Fatalf("the setup: %v %s", err, step.text)
	}
	done := answerSecond(t, r.ts, setup.Pending, "code", r.codeFrom(t, setup.Secret, 0))
	if done.status != 200 || len(resetsOf(t, done.text)) != 0 {
		t.Fatalf("the sign-in that set it up: %d %s", done.status, done.text)
	}
	if got := resetAlerts(t, r, manager); len(got) != 1 {
		t.Errorf("the manager's alerts: %v, want bert's alone", got)
	}
}
