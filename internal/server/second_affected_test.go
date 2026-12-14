// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A change that makes users need a second factor names them first (AP
// SecondFactor v1.12, Block 15).

import (
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

type affectedAnswer struct {
	Code      string         `json:"code"`
	Affected  []affectedUser `json:"affected"`
	Others    int            `json:"others"`
	SetupCode string         `json:"setup_code"`
}

// change sends a change and returns the answer, wanting status and code.
func (r secondRig) change(t *testing.T, what, method, path, bearer, body string, status int, code string) affectedAnswer {
	t.Helper()
	got, text := callAPI(t, r.ts, method, path, bearer, body)
	var a affectedAnswer
	testkit.DecodeInto(t, text, &a)
	if got != status || code != "" && a.Code != code {
		t.Fatalf("%s: %d %s, want %d %q", what, got, text, status, code)
	}
	return a
}

func (a affectedAnswer) names() []string {
	out := []string{}
	for _, u := range a.Affected {
		out = append(out, u.Name)
	}
	slices.Sort(out)
	return out
}

func (r secondRig) isMarked(t *testing.T, capability string) bool {
	t.Helper()
	list, err := r.st.SecondFactorCapabilities(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return slices.Contains(list, capability)
}

const (
	markSetpoint = "/api/v1/capabilities/setpoint/second-factor"
	required     = `{"required":true}`
)

// Switching a mark on names the users it affects and changes nothing until
// it is confirmed; those disabled, past their end, with a factor or with
// keys alone are left out.
func TestAMarkNamesWhomItAffects(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t, passwordNotAsked)
	r.withPassword(t, "bert", store.RoleOperator)
	r.withPassword(t, "vera", store.RoleViewer)
	r.withSecond(t, "fay", store.RoleOperator)
	for name, u := range map[string]store.User{
		"dora": {Role: store.RoleOperator, Disabled: true},
		"ed":   {Role: store.RoleOperator, ExpiresAt: time.Now().Add(-time.Hour)},
	} {
		u.Name = name
		if _, err := r.st.AddUser(t.Context(), u, secondPassword, 0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := r.st.AddUser(t.Context(), store.User{Name: "kai", Role: store.RoleOperator}, "", 0); err != nil {
		t.Fatal(err)
	}
	cody, _, _, err := r.st.AddCodeUser(t.Context(), store.User{Name: "cody", Role: store.RoleOperator}, 0)
	if err != nil {
		t.Fatal(err)
	}

	a := r.change(t, "unconfirmed", "PUT", markSetpoint, "secret", required, 409, "2fa_affects")
	if got := a.names(); !slices.Equal(got, []string{"bert", "cody"}) || a.Others != 0 {
		t.Fatalf("affected %v and %d others", got, a.Others)
	}
	for _, u := range a.Affected {
		if !u.NeverSignedIn || u.HasCode != (u.Name == cody.Name) {
			t.Errorf("%+v", u)
		}
	}
	if r.isMarked(t, "setpoint") {
		t.Fatal("changed unconfirmed")
	}
	r.change(t, "a value it does not know", "PUT", markSetpoint+"?second_factor=yes", "secret", required, 400, "")
	r.change(t, "confirmed", "PUT", markSetpoint+"?second_factor=confirmed", "secret", required, 200, "")
	if !r.isMarked(t, "setpoint") {
		t.Fatal("not changed")
	}
	testkit.Eventually(t, "the line saying how many", func() bool {
		lines := changeSummaries(t, r.rig, "capability.second_factor", "capability:setpoint")
		return len(lines) > 0 && lines[0]["affected"] == float64(2)
	})
	r.change(t, "nobody new", "PUT", markSetpoint, "secret", required, 200, "")
	r.change(t, "switching it off", "PUT", markSetpoint, "secret", `{"required":false}`, 200, "")
}

// The other four changes name them too.
func TestTheOtherChangesNameWhomTheyAffect(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t, passwordNotAsked)
	st := r.st
	if _, err := st.AddRole(t.Context(), store.Role{Key: "night", Capabilities: []string{"read"}}, 0); err != nil {
		t.Fatal(err)
	}
	r.withPassword(t, "nina", "night")
	r.withPassword(t, "vera", store.RoleViewer)
	requireFactor(t, st, "pair")
	named := func(what, method, path, body string, who ...string) {
		t.Helper()
		a := r.change(t, what, method, path, "secret", body, 409, "2fa_affects")
		if got := a.names(); !slices.Equal(got, who) {
			t.Fatalf("%s: affected %v, want %v", what, got, who)
		}
		r.change(t, what+", confirmed", method, path+"?second_factor=confirmed", "secret", body, 200, "")
	}
	// a role given a marked capability
	r.change(t, "a role given an unmarked one", "PUT", "/api/v1/roles/night", "secret", capsBody("read", "lock"), 200, "")
	named("a role given a marked one", "PUT", "/api/v1/roles/night", capsBody("read", "pair"), "nina")
	r.change(t, "keeping it", "PUT", "/api/v1/roles/night", "secret", capsBody("read", "pair"), 200, "")
	// a user given such a role
	named("a user given the role", "PUT", "/api/v1/users/vera", `{"role":"night"}`, "vera")
	r.change(t, "the same role again", "PUT", "/api/v1/users/vera", "secret", `{"role":"night"}`, 200, "")
	// the role enabled again
	r.change(t, "the role disabled", "PUT", "/api/v1/roles/night/disabled", "secret", `{"disabled":true}`, 200, "")
	named("the role enabled again", "PUT", "/api/v1/roles/night/disabled", `{"disabled":false}`, "nina", "vera")
	// the marked capability enabled again
	r.change(t, "the capability disabled", "PUT", "/api/v1/capabilities/pair", "secret", `{"disabled":true}`, 200, "")
	named("the capability enabled again", "PUT", "/api/v1/capabilities/pair", `{"disabled":false}`, "nina", "vera")
}

// A caller who is among them chooses first: with own_code=1 a one-time code
// comes with the change, and every session of theirs loses its mark.
func TestTheCallerChoosesFirst(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t, passwordNotAsked)
	olga := r.withPassword(t, "olga", store.RoleOwner)
	r.withPassword(t, "bert", store.RoleOperator)
	sess, other := r.session(t, olga, false), r.session(t, olga, true)
	r.change(t, "the caller among them", "PUT", markSetpoint, sess, required, 409, "2fa_choose_first")
	r.change(t, "confirmed all the same", "PUT", markSetpoint+"?second_factor=confirmed", sess, required, 409, "2fa_choose_first")
	r.change(t, "with a code, the others unconfirmed", "PUT", markSetpoint+"?own_code=1", sess, required, 409, "2fa_affects")
	if _, has, _ := r.st.SetupCodeOf(t.Context(), olga.ID); has || r.isMarked(t, "setpoint") || !r.marked(t, other) {
		t.Fatal("something made before the change")
	}
	r.change(t, "own_code by a key", "PUT", markSetpoint+"?own_code=1&second_factor=confirmed", "secret", required, 403, "2fa_code_not_own")
	a := r.change(t, "with a code", "PUT", markSetpoint+"?own_code=1&second_factor=confirmed", sess, required, 200, "")
	if a.SetupCode == "" || !r.codeIs(t, olga, a.SetupCode) || !r.isMarked(t, "setpoint") {
		t.Fatalf("the change and the code: %+v", a)
	}
	if r.marked(t, sess) || r.marked(t, other) || len(r.me(t, other).Withheld) == 0 {
		t.Error("a session of the caller kept its mark")
	}
	r.change(t, "own_code where nothing is to choose", "PUT", markSetpoint+"?own_code=1", other, `{"required":true}`, 403, "2fa_full_session")
}

// A caller with a factor, or with a good code, is not asked to choose; a
// key is not either; and the names are those the caller may see.
func TestWhoIsNotAskedToChoose(t *testing.T) {
	t.Parallel()
	r := newSecondRig(t, passwordNotAsked)
	fay, _ := r.withSecond(t, "fay", store.RoleOwner)
	cody := r.withPassword(t, "cody", store.RoleOwner)
	olga := r.withPassword(t, "olga", store.RoleOwner)
	r.codeFor(t, cody)
	// each is told of the other owners alone
	for what, bearer := range map[string]string{"with a factor": r.session(t, fay, true), "with a code": r.session(t, cody, false), "a key": userKeyOf(t, r.st, "olga")} {
		a := r.change(t, what, "PUT", markSetpoint, bearer, required, 409, "2fa_affects")
		if !slices.Contains(a.names(), olga.Name) && what != "a key" {
			t.Errorf("%s: %v", what, a.names())
		}
		r.change(t, what+", own_code", "PUT", markSetpoint+"?own_code=1", bearer, required, 403, "2fa_code_not_own")
	}
	r.role(t, "capper", "read", "capabilities")
	carl := r.withPassword(t, "carl", "capper")
	a := r.change(t, "a caller who sees no users", "PUT", markSetpoint, r.session(t, carl, false), required, 409, "2fa_affects")
	if len(a.Affected) != 0 || a.Others != 2 {
		t.Errorf("names to one who may not see them: %v, %d others", a.names(), a.Others)
	}
}
