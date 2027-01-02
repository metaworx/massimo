// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A one-time code as the answer to the password question, of a user who has
// no password (AP SecondFactor v1.15, D119-A).

import (
	"encoding/json"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// proofByCode asks the unlock of bearer's session for a proof too, with the
// one-time code and, where factorCode is not "", a code of the factor.
func (r secondRig) proofByCode(t *testing.T, bearer, code, factorCode string) factorAnswer {
	t.Helper()
	body := map[string]any{"code": code, "proof": true}
	if factorCode != "" {
		body["factor_code"] = factorCode
	}
	b, _ := json.Marshal(body)
	return factorCall(t, r, "POST", unlockPath, bearer, string(b), "")
}

// codeOnlyUser is a user who signs in with one-time codes alone, with its
// current code and a session.
func codeOnlyUser(t *testing.T, r secondRig, name, role string) (store.User, string, string) {
	t.Helper()
	u := r.withPassword(t, name, role)
	code, _, err := r.st.GivePasswordCode(t.Context(), u.ID, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	u = r.user(t, name)
	return u, code, r.session(t, u, false)
}

// proofOf is the proof an answer holds.
func proofOf(a factorAnswer) string {
	var p struct {
		Proof string `json:"proof"`
	}
	json.Unmarshal([]byte(a.text), &p)
	return p.Proof
}

// A user without a password who signs in with one-time codes is told to
// answer the question with one, which gives a proof and the next code.
func TestAOneTimeCodeAnswersThePasswordQuestion(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	if err := r.st.NoteWayIn(t.Context()); err != nil {
		t.Fatal(err)
	}
	anna, code, sess := codeOnlyUser(t, r, "anna", store.RoleOwner)
	keys := "/api/v1/users/anna/tokens"
	asked := factorCall(t, r, "POST", keys, sess, `{"label":"a key"}`, "")
	asked.want(t, "before", 403, "password_needed")
	if !strings.Contains(asked.text, `"way": "code"`) {
		t.Fatalf("the way: %s", asked.text)
	}
	r.proofByCode(t, sess, "aaaaa-aaaaa", "").want(t, "a wrong code", 403, "2fa_setup_code_wrong")
	a := r.proofByCode(t, sess, code, "")
	a.want(t, "the code", 200, "")
	if proofOf(a) == "" || a.SetupCode == "" || a.SetupCode == code || !r.codeIs(t, anna, a.SetupCode) {
		t.Fatalf("want a proof and the next code: %s", a.text)
	}
	factorCall(t, r, "POST", keys, sess, `{"label":"a key"}`, proofOf(a)).want(t, "with the proof", 201, "")
}

// A user with a factor gives its code beside the one-time code, as one with
// a password does; without it nothing is spent.
func TestAOneTimeCodeProofTakesTheFactorToo(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	anna, _ := r.withSecond(t, "anna", store.RoleViewer)
	code, _, err := r.st.GivePasswordCode(t.Context(), anna.ID, anna.ID)
	if err != nil {
		t.Fatal(err)
	}
	anna = r.user(t, "anna")
	sess := r.session(t, anna, false)
	r.proofByCode(t, sess, code, "").want(t, "without the factor's code", 403, "2fa_code_needed")
	r.proofByCode(t, sess, code, r.wrongCode()).want(t, "a wrong one", 403, "2fa_code_wrong")
	if !r.codeIs(t, anna, code) {
		t.Fatal("the one-time code was spent")
	}
	a := r.proofByCode(t, sess, code, r.code(0))
	a.want(t, "both", 200, "")
	if proofOf(a) == "" {
		t.Errorf("no proof: %s", a.text)
	}
}

// The code of the factor beside the one-time code is kept nowhere (ANALYSIS
// ReviewThree, M2): neither where the one-time code was mistyped, which
// leaves a recovery code good, nor after the proof.
func TestTheFactorCodeOfAProofIsKeptNowhere(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	anna, recovery := r.withSecond(t, "anna", store.RoleViewer)
	code, _, err := r.st.GivePasswordCode(t.Context(), anna.ID, anna.ID)
	if err != nil {
		t.Fatal(err)
	}
	sess := r.session(t, r.user(t, "anna"), false)
	r.proofByCode(t, sess, "aaaaa-aaaaa", recovery[0]).want(t, "a mistyped one-time code", 403, "2fa_setup_code_wrong")
	// The server takes the fields' names in other letter case as well.
	spelt := func(code string) factorAnswer {
		t.Helper()
		return factorCall(t, r, "POST", unlockPath, sess, `{"Code":"`+code+`","Factor_Code":"`+recovery[0]+`","proof":true}`, "")
	}
	spelt("aaaaa-aaaaa").want(t, "the same in other letter case", 403, "2fa_setup_code_wrong")
	spelt(code).want(t, "both, the recovery code still good", 200, "")
	testkit.Eventually(t, "the audit's rows", func() bool {
		_, text := callAPI(t, r.ts, "GET", "/api/v1/audit?limit=100", "secret", "")
		return strings.Count(strings.ToLower(text), "factor_code") >= 3
	})
	if err := r.st.FlushEvents(t.Context()); err != nil {
		t.Fatal(err)
	}
	_, audit := callAPI(t, r.ts, "GET", "/api/v1/audit?limit=100", "secret", "")
	_, log := callAPI(t, r.ts, "GET", "/api/v1/log?limit=200", "secret", "")
	everything := audit + log + storeText(t, r.st)
	for _, form := range []string{recovery[0], strings.ReplaceAll(recovery[0], "-", "")} {
		for where, text := range map[string]string{"the audit": audit, "the log": log, "the store": everything} {
			if form == "" || strings.Contains(text, form) {
				t.Errorf("the recovery code %q is in %s", form, where)
			}
		}
	}
}

// A one-time code is no proof for a user who has a password.
func TestNoProofByCodeBesideAPassword(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	anna := r.withPassword(t, "anna", store.RoleViewer)
	code := r.codeFor(t, anna)
	sess := r.session(t, anna, false)
	a := r.proofByCode(t, sess, code, "")
	a.want(t, "a password user", 403, "2fa_setup_code_wrong")
	if !r.codeIs(t, anna, code) {
		t.Error("the code was spent")
	}
}
