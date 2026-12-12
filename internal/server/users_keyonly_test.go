// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"testing"

	"go.metaworx.ch/massimo/internal/store"
)

// keyOnlyRig is a server over a store with the roles and users the removal
// of another's password (Key only, AP Dropdowns v1.6, Block 17) is tried with:
// the keeper, a role with users; the greeter, a role with guests alone, which
// outranks a guest; and a manager, who holds passwords and guests.
type keyOnlyRig struct {
	*rig
	keeper, manager, greeter string // their API keys
}

func newKeyOnlyRig(t *testing.T) keyOnlyRig {
	t.Helper()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	st := r.st
	for _, role := range []store.Role{
		{Key: "keeper", Capabilities: []string{"read", "preferences", "notifications", "users"}},
		{Key: "greeter", Capabilities: []string{"read", "setpoint", "configure", "guests"}},
	} {
		if _, err := st.AddRole(t.Context(), role, 0); err != nil {
			t.Fatal(err)
		}
	}
	return keyOnlyRig{rig: r, keeper: userToken(t, st, "keeper1", "keeper"), manager: userToken(t, st, "manager1", store.RoleManager),
		greeter: userToken(t, st, "greeter1", "greeter")}
}

// target adds a user with a password, a second factor and a session, and
// returns its API key and its session.
func (r keyOnlyRig) target(t *testing.T, name, role string) (key, session string) {
	t.Helper()
	key, u := keyWithPassword(t, r.st, name, role, "pw-"+name+"-1")
	if _, err := r.st.SetFactor(t.Context(), u.ID, secondSecret, 0); err != nil {
		t.Fatal(err)
	}
	return key, signedIn(t, r.st, name)
}

// is says whether the user has a password and a second factor, read from the
// store.
func (r keyOnlyRig) is(t *testing.T, name string) (password, factor bool) {
	t.Helper()
	u, ok, err := r.st.User(t.Context(), name)
	if err != nil || !ok {
		t.Fatalf("user %s: %v %v", name, ok, err)
	}
	return u.HasPassword, u.HasFactor
}

// Another user's password removed by a holder of users takes the second
// factor with its recovery codes, and a pending one-time code, in the same
// request; the user's sessions end and its API keys stay; the request is the
// user's change line, saying what it took.
func TestKeyOnlyByUsersTakesAllThree(t *testing.T) {
	t.Parallel()
	r := newKeyOnlyRig(t)
	ts, st := r.ts, r.st
	key, session := r.target(t, "viewer1", store.RoleViewer)
	if code, text := callAPI(t, ts, "GET", "/api/v1/me", session, ""); code != 200 {
		t.Fatalf("the session before: %d %s", code, text)
	}
	code, text := callAPI(t, ts, "PUT", "/api/v1/users/viewer1", r.keeper, `{"display_name":"Vera","password":""}`)
	if u := decodeUserView(text); code != 200 || u.HasPassword || u.SecondFactor || u.DisplayName != "Vera" {
		t.Fatalf("PUT, the password removed by users: %d %s", code, text)
	}
	if password, factor := r.is(t, "viewer1"); password || factor {
		t.Errorf("after: password %v, factor %v", password, factor)
	}
	if code, _ := callAPI(t, ts, "GET", "/api/v1/me", session, ""); code != 401 {
		t.Errorf("the session after: %d, want 401", code)
	}
	if code, text := callAPI(t, ts, "GET", "/api/v1/me", key, ""); code != 200 {
		t.Errorf("the key after: %d %s", code, text)
	}
	lines := changeSummaries(t, r.rig, "user.update", "user:viewer1")
	if len(lines) != 1 {
		t.Fatalf("%d change lines of the user: %v", len(lines), lines)
	}
	changes, _ := lines[0]["changes"].(map[string]any)
	factor, _ := changes["second_factor"].(map[string]any)
	if factor["from"] != true || factor["to"] != false || changes["setup_code"] != nil {
		t.Errorf("the change line: %v", changes)
	}

	// a pending code, a user with no factor: it goes, and the line says so
	cora, err := st.AddUser(t.Context(), store.User{Name: "cora", Role: store.RoleViewer}, "pw-cora-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := st.MakeSetupCode(t.Context(), cora.ID, store.SetupCodeUse{}); err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, ts, "GET", "/api/v1/users/cora", r.keeper, ""); code != 200 || decodeUserView(text).SetupCodeExpiresAt == nil {
		t.Fatalf("cora's code before: %d %s", code, text)
	}
	code, text = callAPI(t, ts, "PUT", "/api/v1/users/cora", r.keeper, `{"password":""}`)
	if u := decodeUserView(text); code != 200 || u.HasPassword || u.SetupCodeExpiresAt != nil {
		t.Fatalf("PUT, a pending code: %d %s", code, text)
	}
	if _, ok, _ := st.SetupCodeOf(t.Context(), cora.ID); ok {
		t.Error("the code stayed")
	}
	lines = changeSummaries(t, r.rig, "user.update", "user:cora")
	if len(lines) != 1 {
		t.Fatalf("%d change lines of cora: %v", len(lines), lines)
	}
	changes, _ = lines[0]["changes"].(map[string]any)
	code2, _ := changes["setup_code"].(map[string]any)
	if code2["from"] != true || code2["to"] != false || changes["second_factor"] != nil {
		t.Errorf("cora's change line: %v", changes)
	}

	// the server's own key holds users with no rank to keep: it removes too
	r.target(t, "viewer2", store.RoleViewer)
	if code, text := callAPI(t, ts, "PUT", "/api/v1/users/viewer2", "secret", `{"password":""}`); code != 200 {
		t.Errorf("the settings file's key: %d %s", code, text)
	}
	if password, factor := r.is(t, "viewer2"); password || factor {
		t.Errorf("viewer2 after: password %v, factor %v", password, factor)
	}
}

// Another user's password is removed by users alone, and by users that
// outrank it: a holder of passwords, the manager's, which sets one, and a
// holder of guests, which reaches a guest, are 403 capability_required naming
// users; a user beyond the caller's rank and an owner are the rank rule's;
// and what is refused writes nothing, a display name of the same request
// included.
func TestKeyOnlyRefusals(t *testing.T) {
	t.Parallel()
	r := newKeyOnlyRig(t)
	ts := r.ts
	r.target(t, "operator1", store.RoleOperator)
	r.target(t, "guest1", store.RoleGuest)
	keyWithPassword(t, r.st, "boss", store.RoleOwner, "pw-boss-1")
	for _, c := range []struct {
		what, key, path string
		code            int
		err, errCode    string
	}{
		{"passwords", r.manager, "operator1", 403, `capability "users" required`, "capability_required"},
		{"guests, a guest", r.greeter, "guest1", 403, `capability "users" required`, "capability_required"},
		{"passwords and guests, a guest", r.manager, "guest1", 403, `capability "users" required`, "capability_required"},
		{"users, an operator", r.keeper, "operator1", 403, "the role operator has capabilities yours lacks", "role_beyond_yours"},
		{"users, an owner", r.keeper, "boss", 403, "only an owner changes an owner", "user_owner_only"},
	} {
		code, text := callAPI(t, ts, "PUT", "/api/v1/users/"+c.path, c.key, `{"display_name":"Changed","password":""}`)
		if code != c.code || errorOf(text) != c.err || answerCode(text) != c.errCode {
			t.Errorf("%s: %d %s, want %d %q %s", c.what, code, text, c.code, c.err, c.errCode)
		}
		if _, ok, _ := r.st.User(t.Context(), c.path); !ok {
			t.Fatalf("%s: no user", c.what)
		}
		if u, _, _ := r.st.User(t.Context(), c.path); u.DisplayName == "Changed" || c.path != "boss" && (!u.HasPassword || !u.HasFactor) {
			t.Errorf("%s: the refused request wrote: %+v", c.what, u)
		}
	}
	// a holder of passwords still sets one, the removal's rule not touching it
	if code, text := callAPI(t, ts, "PUT", "/api/v1/users/operator1", r.manager, `{"password":"o-pass-2"}`); code != 200 {
		t.Errorf("passwords sets a password: %d %s", code, text)
	}
	if password, factor := r.is(t, "operator1"); !password || !factor {
		t.Errorf("operator1 after a password set: password %v, factor %v", password, factor)
	}
}

// A user removing its own password prunes nothing: the second factor and a
// pending code stay, as does the session's end that a password set by someone
// else brings (open point 14 of the plan); an integration's user is the
// existing rule's (TestWhoManagesAnIntegrationsUsers).
func TestKeyOnlyOwnRemovalPrunesNothing(t *testing.T) {
	t.Parallel()
	r := newKeyOnlyRig(t)
	key, session := r.target(t, "keeper2", "keeper")
	u, _, _ := r.st.User(t.Context(), "keeper2")
	if _, _, err := r.st.MakeSetupCode(t.Context(), u.ID, store.SetupCodeUse{ReplacesPassword: true}); err != nil {
		t.Fatal(err)
	}
	code, text := callAPI(t, r.ts, "PUT", "/api/v1/users/keeper2", key, `{"password":""}`)
	if v := decodeUserView(text); code != 200 || v.HasPassword || !v.SecondFactor {
		t.Fatalf("PUT, one's own removal: %d %s", code, text)
	}
	if password, factor := r.is(t, "keeper2"); password || !factor {
		t.Errorf("after: password %v, factor %v", password, factor)
	}
	if _, ok, _ := r.st.SetupCodeOf(t.Context(), u.ID); !ok {
		t.Error("the pending code went")
	}
	if code, text := callAPI(t, r.ts, "GET", "/api/v1/me", session, ""); code != 200 {
		t.Errorf("the session after one's own removal: %d %s", code, text)
	}
}
