// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"slices"
	"strconv"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
)

// A key held to addresses switched to manage users (AP KeyLife v1.3,
// Block 12; D26-A, D45-A): setting the switch asks, at POST as at PUT; a
// key without a list takes none, and a list removed while it is on is
// refused, both 400 key_switch_needs_from; the switched key, used
// directly, adds a user with a password, sets another's password and
// OPAQUE record and gives a role beyond the user's unasked, the rank rule
// and the owner's role still refusing; its own user's password, a user
// enabled, an identity and a key's list are asked; its session is asked;
// a key it makes has no switch; a key held to addresses without the
// switch is asked as any; and a new secret keeps the list and the switch.
func TestKeySwitch(t *testing.T) {
	t.Parallel()
	c := newAskClock()
	r, opts := askedServer(t, "secret", c)
	ts, st := r.ts, opts.Store
	ctx := t.Context()
	// maria's role manages users with fewer capabilities than its own, so
	// that the rank rule has a role to refuse (operator's).
	if _, err := st.AddRole(ctx, store.Role{Key: "keeper", Capabilities: []string{"read", "preferences", "notifications", "users", "passwords", "units.read"}}, 0); err != nil {
		t.Fatal(err)
	}
	maria, err := st.AddUser(ctx, store.User{Name: "maria", Role: "keeper"}, "placeholder-pass-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleViewer}, "placeholder-pass-2", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddUser(ctx, store.User{Name: "vera", Role: store.RoleViewer, Disabled: true}, "", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddProvider(ctx, store.AuthProvider{Key: "cloud", Name: "Cloud", Issuer: "https://idp.example.com", ClientID: "massimo"}, 0); err != nil {
		t.Fatal(err)
	}
	tokens := "/api/v1/users/maria/tokens"
	session := signedIn(t, st, "maria")

	// The switch is set with the password, on a key held to addresses alone.
	switchOn := `{"label":"script","allowed_from":["127.0.0.1"],"manages_users":true}`
	code, answer := askedWith(t, ts, "POST", tokens, session, switchOn, "")
	wantAsk(t, "a switched key made, without a proof", code, answer, 403, "password_needed")
	code, answer = askedWith(t, ts, "POST", tokens, session, `{"label":"bare","manages_users":true}`, proofFor(t, r.s, maria.ID))
	wantAsk(t, "a switched key without a list", code, answer, 400, "key_switch_needs_from")
	resp, text := callWith(t, ts, "POST", tokens, session, switchOn, map[string]string{ProofHeader: proofFor(t, r.s, maria.ID)})
	var made struct {
		Token        string `json:"token"`
		ID           int64  `json:"id"`
		ManagesUsers bool   `json:"manages_users"`
	}
	if json.Unmarshal([]byte(text), &made); resp.StatusCode != 201 || !made.ManagesUsers || made.Token == "" {
		t.Fatalf("a switched key made with a proof: %d %s", resp.StatusCode, text)
	}
	sw := made.Token
	swPath := tokens + "/" + strconv.FormatInt(made.ID, 10)

	// What the switch lets pass, unasked.
	for _, k := range []struct{ what, method, path, body string }{
		{"a user added with a password", "POST", "/api/v1/users", `{"name":"neo","role":"viewer","password":"copper-lane-2"}`},
		{"another's password", "PUT", "/api/v1/users/anna", `{"password":"copper-lane-3"}`},
		{"a role beyond the user's", "PUT", "/api/v1/users/anna", `{"role":"keeper"}`},
	} {
		code, answer := askedWith(t, ts, k.method, k.path, sw, k.body, "")
		if code >= 300 {
			t.Errorf("%s by the switched key: %d %q, want it done unasked", k.what, code, answer)
		}
	}
	rec := opaqueRecord(t, ts, sw, "anna", "copper-lane-8")
	if code, answer := askedWith(t, ts, "PUT", "/api/v1/users/anna", sw, `{"record":"`+rec+`","ksf":"`+store.OpaqueKSF+`"}`, ""); code >= 300 {
		t.Errorf("another's OPAQUE record by the switched key: %d %q, want it done unasked", code, answer)
	}
	code, answer = askedWith(t, ts, "PUT", "/api/v1/users/neo", sw, `{"role":"operator"}`, "")
	wantAsk(t, "a role beyond the key's user's by the switched key", code, answer, 403, "role_beyond_yours")
	code, answer = askedWith(t, ts, "PUT", "/api/v1/users/neo", sw, `{"role":"owner"}`, "")
	wantAsk(t, "the role owner by the switched key", code, answer, 403, "role_owner_only")

	// What stays the password's.
	for _, k := range []struct{ what, method, path, body string }{
		{"its own user's password", "PUT", "/api/v1/users/maria", `{"password":"copper-lane-4"}`},
		{"a user enabled", "PUT", "/api/v1/users/vera", `{"disabled":false}`},
		{"a role beyond the user's with the user enabled", "PUT", "/api/v1/users/vera", `{"role":"keeper","disabled":false}`},
		{"an identity", "POST", "/api/v1/users/neo/identities", `{"provider":"cloud","email":"neo@example.com"}`},
		{"its own list", "PUT", swPath, `{"allowed_from":["127.0.0.1","192.0.2.1"]}`},
		{"a switched key it makes", "POST", tokens, `{"label":"heir","manages_users":true}`},
	} {
		code, answer := askedWith(t, ts, k.method, k.path, sw, k.body, "")
		wantAsk(t, k.what+" by the switched key", code, answer, 403, "password_needed")
	}
	code, answer = askedWith(t, ts, "PUT", "/api/v1/users/anna", keySession(t, st, made.ID), `{"password":"copper-lane-5"}`, "")
	wantAsk(t, "another's password by the switched key's session", code, answer, 403, "password_needed")

	// A key it makes does not take the switch.
	resp, text = callWith(t, ts, "POST", tokens, sw, `{"label":"heir"}`, nil)
	var heir struct {
		ID           int64 `json:"id"`
		ManagesUsers bool  `json:"manages_users"`
	}
	if json.Unmarshal([]byte(text), &heir); resp.StatusCode != 201 || heir.ManagesUsers {
		t.Errorf("a key made by the switched key: %d %s, want no switch", resp.StatusCode, text)
	}
	if row, _, err := st.Token(ctx, heir.ID); err != nil || row.ManagesUsers {
		t.Errorf("the heir stored with a switch: %v %v", row.ManagesUsers, err)
	}

	// A list removed while the switch is on, and the switch on a key without one.
	code, answer = askedWith(t, ts, "PUT", swPath, session, `{"allowed_from":[]}`, proofFor(t, r.s, maria.ID))
	wantAsk(t, "the list removed while the switch is on", code, answer, 400, "key_switch_needs_from")
	plain, _, err := st.AddKey(ctx, maria.ID, store.KeyOptions{Label: "plain"})
	if err != nil {
		t.Fatal(err)
	}
	plainPath := tokens + "/" + strconv.FormatInt(plain.ID, 10)
	code, answer = askedWith(t, ts, "PUT", plainPath, session, `{"manages_users":true}`, proofFor(t, r.s, maria.ID))
	wantAsk(t, "the switch on a key without a list", code, answer, 400, "key_switch_needs_from")
	code, answer = askedWith(t, ts, "PUT", swPath, session, `{"allowed_from":[],"manages_users":false}`, proofFor(t, r.s, maria.ID))
	wantAsk(t, "the switch off and the list removed at once", code, answer, 200, "")

	// A key held to addresses without the switch is asked as any; set by PUT, the switch asks.
	held, heldSecret, err := st.AddKey(ctx, maria.ID, store.KeyOptions{Label: "held", AllowedFrom: prefixes(t, "127.0.0.1")})
	if err != nil {
		t.Fatal(err)
	}
	code, answer = askedWith(t, ts, "PUT", "/api/v1/users/anna", heldSecret, `{"password":"copper-lane-6"}`, "")
	wantAsk(t, "another's password by a key held to addresses, not switched", code, answer, 403, "password_needed")
	heldPath := tokens + "/" + strconv.FormatInt(held.ID, 10)
	// The proofs above marked the session; their mark runs out first.
	c.step(passwordFresh)
	code, answer = askedWith(t, ts, "PUT", heldPath, session, `{"manages_users":true}`, "")
	wantAsk(t, "the switch set by PUT, without a proof", code, answer, 403, "password_needed")
	resp, text = callWith(t, ts, "PUT", heldPath, session, `{"manages_users":true}`, map[string]string{ProofHeader: proofFor(t, r.s, maria.ID)})
	var view tokenView
	if json.Unmarshal([]byte(text), &view); resp.StatusCode != 200 || !view.ManagesUsers {
		t.Errorf("the switch set by PUT with a proof: %d %s", resp.StatusCode, text)
	}
	code, answer = askedWith(t, ts, "PUT", "/api/v1/users/anna", heldSecret, `{"password":"copper-lane-6"}`, "")
	wantAsk(t, "another's password by the key once switched", code, answer, 200, "")

	// A new secret keeps the list and the switch.
	resp, text = callWith(t, ts, "POST", heldPath+"/rekey", session, "", map[string]string{ProofHeader: proofFor(t, r.s, maria.ID)})
	var rekeyed struct {
		Token        string   `json:"token"`
		AllowedFrom  []string `json:"allowed_from"`
		ManagesUsers bool     `json:"manages_users"`
	}
	if json.Unmarshal([]byte(text), &rekeyed); resp.StatusCode != 200 || !rekeyed.ManagesUsers || !slices.Equal(rekeyed.AllowedFrom, []string{"127.0.0.1/32"}) {
		t.Fatalf("a new secret of the switched key: %d %s, want its list and switch", resp.StatusCode, text)
	}
	code, answer = askedWith(t, ts, "PUT", "/api/v1/users/anna", rekeyed.Token, `{"password":"copper-lane-9"}`, "")
	wantAsk(t, "another's password by the new secret", code, answer, 200, "")
}
