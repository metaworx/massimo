// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"maps"
	"net/http/httptest"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
)

// A failed sign-in says whose name was typed by the user's uuid, by
// either way to sign in with a password, and null for a name that is no
// user's: the answer is the same for both.
func TestFailedSignInNamesUser(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	ts, st := r.ts, r.st
	anna, err := st.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleViewer}, "anna-pass", 0)
	if err != nil {
		t.Fatal(err)
	}
	owner := userToken(t, st, "olga", store.RoleOwner)
	answers := map[string]bool{}
	for _, c := range []struct {
		name string
		want any
	}{{"anna", anna.UUID}, {" Anna", anna.UUID}, {"nobody", nil}} {
		for way, signIn := range map[string]func() (int, string){
			"password": func() (int, string) {
				return callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"`+c.name+`","password":"wrong"}`)
			},
			"OPAQUE": func() (int, string) {
				_, code, text := opaqueSignIn(t, ts, c.name, "wrong", "")
				return code, text
			},
		} {
			code, text := signIn()
			if code != 401 {
				t.Fatalf("%q by %s: %d %s", c.name, way, code, text)
			}
			answers[text] = true
			var lines []event
			if code := getJSON(t, ts, owner, "/api/v1/log?kind=login_failed&limit=1", &lines); code != 200 || len(lines) != 1 {
				t.Fatalf("the log: %d %+v", code, lines)
			}
			if got, has := lines[0].Summary["user_uuid"]; !has || got != c.want {
				t.Errorf("%q by %s: user_uuid %v (there: %v), want %v", c.name, way, got, has, c.want)
			}
		}
	}
	if len(answers) != 1 {
		t.Errorf("the answers tell a user's name from nobody's: %v", answers)
	}
}

// A failed sign-in stays its user's when the user gets another login name,
// and is not that of a user who gets the name afterwards, though their
// account is older than it: to be told of in GET /api/v1/me, to settle, and
// for a holder of guests to see.
func TestFailedSignInAfterRename(t *testing.T) {
	t.Parallel()
	r := startServer(t, stored())
	ts, st := r.ts, r.st
	gina := userToken(t, st, "gina", store.RoleGuest)
	hans := userToken(t, st, "hans", store.RoleViewer)
	mona := userToken(t, st, "mona", store.RoleManager) // guests, without audit
	owner := userToken(t, st, "olga", store.RoleOwner)
	fail := func(name string) int64 {
		t.Helper()
		if code, text := callAPI(t, ts, "POST", "/api/v1/login", "", `{"user":"`+name+`","password":"wrong"}`); code != 401 {
			t.Fatalf("a wrong password of %s: %d %s", name, code, text)
		}
		var lines []event
		if code := getJSON(t, ts, owner, "/api/v1/log?kind=login_failed&limit=1", &lines); code != 200 || len(lines) != 1 {
			t.Fatalf("the log: %d %+v", code, lines)
		}
		return lines[0].ID
	}
	ginas := fail("gina")
	nobodys := fail("nora")
	for _, names := range [][2]string{{"gina", "georgina"}, {"hans", "gina"}} {
		if _, err := st.RenameUser(t.Context(), names[0], names[1], "", 0); err != nil {
			t.Fatal(err)
		}
	}
	if got := ownFailedSignIns(t, ts, gina); !maps.Equal(got, map[int64]bool{ginas: true}) {
		t.Errorf("the renamed user's own failed sign-ins: %v, want %d", got, ginas)
	}
	if got := ownFailedSignIns(t, ts, hans); len(got) != 0 {
		t.Errorf("the own failed sign-ins of who has the name now: %v, want none", got)
	}
	if got := signInAlerts(t, ts, mona); !maps.Equal(got, map[int64]bool{ginas: true}) {
		t.Errorf("the alerts of who manages guests: %v, want the guest's, %d, to settle", got, ginas)
	}
	// a name that was nobody's as it was typed stays nobody's
	if _, err := st.RenameUser(t.Context(), "gina", "nora", "", 0); err != nil {
		t.Fatal(err)
	}
	if got := ownFailedSignIns(t, ts, hans); len(got) != 0 {
		t.Errorf("the own failed sign-ins of who has nobody's name now: %v, want none", got)
	}
	for _, line := range []int64{ginas, nobodys} {
		if status, code := settleAlert(t, ts, hans, line); status != 404 || code != "alert_unknown" {
			t.Errorf("who has the name now settles line %d: %d %s, want 404 alert_unknown", line, status, code)
		}
	}
	if status, code := settleAlert(t, ts, gina, ginas); status != 200 {
		t.Errorf("the renamed user settles their own: %d %s", status, code)
	}
}

// ownFailedSignIns are the lines GET /api/v1/me lists token's user as
// their own failed sign-ins.
func ownFailedSignIns(t *testing.T, ts *httptest.Server, token string) map[int64]bool {
	t.Helper()
	var me struct {
		FailedSignIns []failedSignIn `json:"failed_sign_ins"`
	}
	if code := getJSON(t, ts, token, "/api/v1/me", &me); code != 200 {
		t.Fatalf("GET /api/v1/me: %d", code)
	}
	out := map[int64]bool{}
	for _, f := range me.FailedSignIns {
		out[f.ID] = true
	}
	return out
}
