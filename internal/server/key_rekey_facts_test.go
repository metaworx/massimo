// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// The facts of a new secret in a user's own list of tokens (AP MobileApp
// v1.6, D143-A): secret_at for a key that took one, and who gave it and
// from which address, as the audit's token.rekey row has it, for the
// key's user and whoever manages it alone. A key that never took a new
// secret has none of them; one whose row is not left shows the date
// alone; another user's list is not shown.
func TestRekeyFacts(t *testing.T) {
	t.Parallel()
	r := startServer(t, quiet(), withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, st := r.ts, r.s.opts.Store
	ctx := t.Context()
	anna, err := st.AddUser(ctx, store.User{Name: "anna", Role: store.RoleOperator}, "placeholder-pass-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	gina, _ := st.AddUser(ctx, store.User{Name: "gina", Role: store.RoleGuest}, "", 0)
	byAnna, _, _ := st.AddKey(ctx, anna.ID, store.KeyOptions{Label: "phone"})
	byOwner, _, _ := st.AddKey(ctx, anna.ID, store.KeyOptions{Label: "tablet"})
	never, _, _ := st.AddKey(ctx, anna.ID, store.KeyOptions{Label: "never"})
	unaudited, _, _ := st.AddKey(ctx, anna.ID, store.KeyOptions{Label: "no row"})
	byManager, _, _ := st.AddKey(ctx, gina.ID, store.KeyOptions{Label: "guest's"})
	kept, _, _ := st.AddKey(ctx, anna.ID, store.KeyOptions{Label: "kept", IdleExempt: true})
	_, annaSession, _ := st.AddToken(ctx, anna.ID, store.TokenSession, "Firefox", time.Now().Add(SessionLifetime))
	manager := userToken(t, st, "mia", store.RoleManager) // guests and integrations, not users
	id := func(n int64) string { return strconv.FormatInt(n, 10) }
	rekey := func(what, bearer, user string, key int64) {
		t.Helper()
		if code, text := callAPI(t, ts, "POST", "/api/v1/users/"+user+"/tokens/"+id(key)+"/rekey", bearer, ""); code != 200 {
			t.Fatalf("%s: %d %s", what, code, text)
		}
	}
	list := func(bearer, user string) map[int64]tokenView {
		t.Helper()
		var views []tokenView
		if code := getJSON(t, ts, bearer, "/api/v1/users/"+user+"/tokens", &views); code != 200 {
			t.Fatalf("%s's tokens: %d", user, code)
		}
		m := map[int64]tokenView{}
		for _, v := range views {
			m[v.ID] = v
		}
		return m
	}

	rekey("anna, her own key", annaSession, "anna", byAnna.ID)
	rekey("the owner, anna's key", "secret", "anna", byOwner.ID)
	rekey("a manager, a guest's key", manager, "gina", byManager.ID)
	if _, _, err := st.RekeyToken(ctx, unaudited.ID, true, false); err != nil { // a new secret with no row of the audit
		t.Fatal(err)
	}

	got := list("secret", "anna")
	if k := got[byAnna.ID]; k.SecretAt == nil || k.SecretBy != "anna" || k.SecretFrom == "" {
		t.Errorf("a key anna gave a new secret, listed to the owner: %+v", k)
	}
	if k := got[byOwner.ID]; k.SecretAt == nil || k.SecretBy != store.BootstrapUser || k.SecretFrom == "" {
		t.Errorf("a key the owner gave a new secret: %+v", k)
	}
	if k := got[never.ID]; k.SecretAt != nil || k.SecretBy != "" || k.SecretFrom != "" {
		t.Errorf("a key that never took a new secret: %+v", k)
	}
	if k := got[unaudited.ID]; k.SecretAt == nil || k.SecretBy != "" || k.SecretFrom != "" {
		t.Errorf("a key whose row is not left shows the date alone: %+v", k)
	}
	if k := list(annaSession, "anna")[byOwner.ID]; k.SecretBy != store.BootstrapUser {
		t.Errorf("anna's own list shows who gave it: %+v", k)
	}
	if k := list(manager, "gina")[byManager.ID]; k.SecretBy != "mia" || k.SecretAt == nil {
		t.Errorf("a key a manager gave a new secret, listed to the manager: %+v", k)
	}

	// A refused new secret after a successful one leaves the facts of the successful one.
	rekey("the owner, anna's kept key", "secret", "anna", kept.ID)
	before := list("secret", "anna")[kept.ID]
	if code, text := callAPI(t, ts, "POST", "/api/v1/users/anna/tokens/"+id(kept.ID)+"/rekey", annaSession, ""); code != 403 {
		t.Fatalf("anna's new secret for a key kept from the idle limit: %d %s", code, text)
	}
	if after := list("secret", "anna")[kept.ID]; before.SecretAt == nil || after.SecretBy != store.BootstrapUser || !after.SecretAt.Equal(*before.SecretAt) || after.SecretFrom != before.SecretFrom {
		t.Errorf("a refused new secret changed the facts: before %+v, after %+v", before, after)
	}

	// Another user's list is not shown, so neither are its facts.
	gcode, text := callAPI(t, ts, "GET", "/api/v1/users/anna/tokens", manager, "")
	if gcode == 200 || strings.Contains(text, "secret_by") {
		t.Errorf("another user's list: %d %s", gcode, text)
	}
}
