// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
)

// codeShown is an answer that shows a one-time code.
type codeShown struct {
	Code    string `json:"setup_code"`
	Revoked []struct {
		ID    int64  `json:"id"`
		Label string `json:"label"`
	} `json:"revoked"`
}

// codePath is where a one-time code is made for a user.
func codePath(name string) string { return factorPath(name) + "/code" }

// takesCode calls a route that answers with a one-time code, wants 200 and
// a code that is the user's, and returns the answer.
func (r secondRig) takesCode(t *testing.T, what, method, path, bearer string, u store.User) codeShown {
	t.Helper()
	status, text := callAPI(t, r.ts, method, path, bearer, "")
	var a codeShown
	json.Unmarshal([]byte(text), &a)
	if status != 200 || a.Code == "" {
		t.Fatalf("%s: %d %s", what, status, text)
	}
	if !r.codeIs(t, u, a.Code) {
		t.Errorf("%s: the code shown is not the user's", what)
	}
	return a
}

// codeIs reports whether code is the user's good one-time code.
func (r secondRig) codeIs(t *testing.T, u store.User, code string) bool {
	t.Helper()
	_, ok, _, err := r.st.JudgeSetupCode(t.Context(), u.ID, code, false)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

// A code is made for another user by a signed-in session, not limited,
// with users, which outranks the user; never for oneself, by an API key or
// for a user who has a factor.
func TestWhoMakesACode(t *testing.T) {
	t.Parallel()
	r := newMarksRig(t)
	r.role(t, "keeper", "read", "preferences", "users")
	r.role(t, "plain", "read")
	r.role(t, "locker", "read", "lock")
	kim := r.withPassword(t, "kim", "keeper")
	vera := r.withPassword(t, "vera", "plain")
	lou := r.withPassword(t, "lou", "locker")
	fay, _ := r.withSecond(t, "fay", "plain")
	manager := r.session(t, kim, false)
	owner := r.session(t, r.olga, true)

	first := r.takesCode(t, "a manager", "POST", codePath("vera"), manager, vera)
	second := r.takesCode(t, "again", "POST", codePath("vera"), manager, vera)
	if r.codeIs(t, vera, first.Code) {
		t.Error("the code before still passes")
	}
	refused := func(what, bearer, name string, status int, code string) {
		t.Helper()
		r.wantCode(t, what, "POST", codePath(name), bearer, "", status, code)
	}
	refused("an API key", "secret", "vera", 403, "2fa_reset_session")
	refused("one's own", manager, "kim", 403, "2fa_code_not_own")
	refused("an owner's own", owner, "olga", 403, "2fa_code_not_own")
	refused("a user beyond the caller's rank", manager, "lou", 403, "role_beyond_yours")
	refused("an owner's, by no owner", manager, "olga", 403, "user_owner_only")
	refused("a user without users", r.session(t, vera, false), "kim", 403, "capability_required")
	refused("a user with a factor", owner, "fay", 409, "2fa_exists")
	_, integKey := registerHA(t, r.st, []string{"read"})
	if status, text := callAPI(t, r.ts, "POST", codePath("vera"), integKey, ""); status != 403 {
		t.Errorf("an integration: %d %s", status, text)
	}
	requireFactor(t, r.st, "preferences")
	refused("a limited session", manager, "vera", 403, "2fa_full_session")
	if !r.codeIs(t, vera, second.Code) {
		t.Error("a refused call changed the code")
	}
	for _, u := range []store.User{kim, lou, fay, r.olga} {
		if _, ok, _ := r.st.SetupCodeOf(t.Context(), u.ID); ok {
			t.Errorf("%s was given a code", u.Name)
		}
	}

	// the users' view says that there is a code, never which
	status, text := callAPI(t, r.ts, "GET", "/api/v1/users/vera", owner, "")
	if status != 200 || !strings.Contains(text, `"setup_code_expires_at"`) || strings.Contains(text, second.Code) || strings.Contains(text, `"setup_code"`) {
		t.Errorf("vera's view: %d %s", status, text)
	}
	if _, text := callAPI(t, r.ts, "GET", "/api/v1/users/lou", owner, ""); strings.Contains(text, "setup_code") {
		t.Errorf("lou's view: %s", text)
	}
	if lines := changeSummaries(t, r.rig, "second_factor.code", "user:vera"); len(lines) != 2 {
		t.Errorf("%d change lines, want 2", len(lines))
	}
	// no row of the audit holds the code
	_, audit := callAPI(t, r.ts, "GET", "/api/v1/audit?limit=100", owner, "")
	for _, code := range []string{first.Code, second.Code} {
		if strings.Contains(audit, code) {
			t.Error("the audit holds a code")
		}
	}
}

// A code made for another asks for the password.
func TestACodeAsksForThePassword(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t)
	olga := r.withPassword(t, "olga", store.RoleOwner)
	vera := r.withPassword(t, "vera", store.RoleViewer)
	r.wantCode(t, "no password given", "POST", codePath("vera"), r.session(t, olga, false), "", 403, "password_needed")
	if _, ok, _ := r.st.SetupCodeOf(t.Context(), vera.ID); ok {
		t.Error("a code all the same")
	}
}

// A reset answers the code the user then needs; the user's keys stay unless
// the request asks for them to go, and each that goes is a row of the
// audit.
func TestResetGivesACode(t *testing.T) {
	t.Parallel()
	r := newMarksRig(t)
	owner := r.session(t, r.olga, true)
	anna, _ := r.withSecond(t, "anna", store.RoleOperator)
	_, key := keyOf(t, r.st, anna.ID, false)
	works := func() bool {
		status, _ := callAPI(t, r.ts, "GET", "/api/v1/me", key, "")
		return status == 200
	}
	a := r.takesCode(t, "a reset", "DELETE", factorPath("anna"), owner, anna)
	if len(a.Revoked) != 0 || !works() {
		t.Errorf("the keys went unasked: %+v", a.Revoked)
	}
	if c, ok, _ := r.st.SetupCodeOf(t.Context(), anna.ID); !ok || !c.AtSignIn {
		t.Errorf("the code does not lock the sign-in: %+v", c)
	}
	if _, err := r.st.SetFactor(t.Context(), anna.ID, secondSecret, 0); err != nil {
		t.Fatal(err)
	}
	r.wantCode(t, "neither 1 nor 0", "DELETE", factorPath("anna")+"?revoke_keys=yes", owner, "", 400, "")
	b := r.takesCode(t, "a reset with the keys", "DELETE", factorPath("anna")+"?revoke_keys=1", owner, anna)
	if len(b.Revoked) != 1 || works() {
		t.Fatalf("the keys stayed: %+v", b.Revoked)
	}
	_, audit := callAPI(t, r.ts, "GET", "/api/v1/audit?limit=100", owner, "")
	if want := `"token:` + strconv.FormatInt(b.Revoked[0].ID, 10) + `"`; !strings.Contains(audit, want) || !strings.Contains(audit, "token.revoke") {
		t.Errorf("no row of the key's revoke: %s", audit)
	}
	for _, code := range []string{a.Code, b.Code} {
		if strings.Contains(audit, code) {
			t.Error("the audit holds a code")
		}
	}
}

// Whoever may set a user's password may reset and prepare their second
// factor (AP SecondFactor v1.20, Block 31; Dropdowns.D57-C): a holder of
// passwords for a user it outranks, a holder of guests for a guest, each
// from a signed-in session that is not limited; one of neither, an API key
// and a user above the rank rule are refused as before. Key only stays
// users' alone: a holder of passwords may not remove the password of a user
// with a factor, which takes the factor away.
func TestWhoMayResetFollowsThePassword(t *testing.T) {
	t.Parallel()
	r := newMarksRig(t)
	r.role(t, "keeper", "read", "passwords")
	r.role(t, "host", append(slices.Clone(roleSets[store.RoleGuest]), "guests")...)
	r.role(t, "plain", "read")
	r.role(t, "boss", "read", "lock", "passwords")
	r.role(t, "lower", "read", "lock")
	pia := r.withPassword(t, "pia", "keeper")
	hal := r.withPassword(t, "hal", "host")
	r.withPassword(t, "vera", "plain")
	r.withPassword(t, "gus", store.RoleGuest)
	r.withSecond(t, "fay", "plain")
	r.withSecond(t, "gil", store.RoleGuest)
	r.withSecond(t, "gil2", store.RoleGuest)
	r.withSecond(t, "lou", "lower")
	r.withSecond(t, "bea", "boss")
	passwords := r.session(t, pia, false)
	host := r.session(t, hal, false)

	// prepare 2FA: the plain code, for a user without a factor
	for who, bearer := range map[string]string{"passwords": passwords, "guests (a guest)": host} {
		name := map[string]string{"passwords": "vera", "guests (a guest)": "gus"}[who]
		u, _, _ := r.st.User(t.Context(), name)
		r.takesCode(t, "a holder of "+who+" prepares", "POST", codePath(name), bearer, u)
	}
	r.wantCode(t, "guests, a regular user", "POST", codePath("vera"), host, "", 403, "capability_required")
	r.wantCode(t, "passwords, a user above its rank", "POST", codePath("bea"), passwords, "", 403, "")
	r.wantCode(t, "an API key", "POST", codePath("vera"), "secret", "", 403, "2fa_reset_session")
	r.wantCode(t, "a user with neither", "POST", codePath("vera"), r.session(t, r.withPassword(t, "pat", "plain"), false), "", 403, "capability_required")

	// reset 2FA
	r.wantCode(t, "passwords resets a user's factor", "DELETE", factorPath("fay"), passwords, "", 200, "")
	r.wantCode(t, "guests resets a guest's factor", "DELETE", factorPath("gil"), host, "", 200, "")
	r.wantCode(t, "passwords, a user above its rank", "DELETE", factorPath("bea"), passwords, "", 403, "")
	r.withSecond(t, "fay2", "plain")
	r.wantCode(t, "guests, a regular user", "DELETE", factorPath("fay2"), host, "", 403, "capability_required")
	r.wantCode(t, "an API key", "DELETE", factorPath("lou"), "secret", "", 403, "2fa_reset_session")
	requireFactor(t, r.st, "passwords")
	limited := r.session(t, pia, false)
	r.wantCode(t, "a limited session resets", "DELETE", factorPath("fay2"), limited, "", 403, "")
	r.wantCode(t, "a limited session prepares", "POST", codePath("vera"), limited, "", 403, "")

	// Key only stays users': a holder of passwords may not take the factor
	// away with the password
	full := r.session(t, pia, true)
	r.wantCode(t, "Key only by passwords", "PUT", "/api/v1/users/fay2", full, `{"password":""}`, 403, "capability_required")
	r.wantCode(t, "Key only by guests", "PUT", "/api/v1/users/gil2", r.session(t, hal, true), `{"password":""}`, 403, "capability_required")
	for _, name := range []string{"fay2", "gil2", "lou"} {
		if !hasFactor(t, r.st, name) {
			t.Errorf("%s lost its factor", name)
		}
	}
}
