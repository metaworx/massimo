// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// A scoped user's three key calls under its own name (AP Apartments v1.6,
// Block 16, part 16c, D69-A): the paths the app uses (ServerApi.kt: tokens,
// createKey, revoke), which run as their twins under /api/v1/me/profile.

// The server's exception is the three routes of ownKeyTable, each a route of
// a maker with a twin.
func TestOwnKeyRoutes(t *testing.T) {
	t.Parallel()
	got := slices.Sorted(maps.Keys(ownKeyRoutes))
	want := slices.Sorted(slices.Values(ownKeyTable))
	if !slices.Equal(got, want) {
		t.Errorf("ownKeyRoutes %v, want %v", got, want)
	}
	rows, _ := modeRows(modeTable)
	for _, p := range want {
		twin := strings.Replace(p, "/api/v1/users/{name}", profilePath, 1)
		if rows[p] != routeMaker || rows[twin] != routeSelf {
			t.Errorf("%s is %s, its twin %s", p, rows[p], rows[twin])
		}
	}
}

// madeKey is a key the app made: its secret and id.
type madeKey struct {
	Token string
	ID    int64
}

// makeKey is the app's createKey, asked with bearer for the user name.
func (g modeRig) makeKey(t *testing.T, bearer, name, label string) madeKey {
	t.Helper()
	code, text := callAPI(t, g.ts, "POST", "/api/v1/users/"+name+"/tokens", bearer, `{"label":"`+label+`"}`)
	var k madeKey
	if err := json.Unmarshal([]byte(text), &k); err != nil || code != 201 || k.Token == "" {
		t.Fatalf("a key of %s: %d %s", name, code, text)
	}
	return k
}

// listed reports whether the app's list of name's tokens, asked with bearer,
// holds the id as one that has not ended.
func (g modeRig) listed(t *testing.T, bearer, name string, id int64) bool {
	t.Helper()
	code, text := callAPI(t, g.ts, "GET", "/api/v1/users/"+name+"/tokens", bearer, "")
	var list []struct {
		ID    int64
		Ended string
	}
	if err := json.Unmarshal([]byte(text), &list); err != nil || code != 200 {
		t.Fatalf("the tokens of %s: %d %s", name, code, text)
	}
	for _, k := range list {
		if k.ID == id {
			return k.Ended == ""
		}
	}
	return false
}

// revokeAndRefused is the app's revoke, after which the key signs nothing in.
func (g modeRig) revokeAndRefused(t *testing.T, bearer, name string, k madeKey) {
	t.Helper()
	if code, text := callAPI(t, g.ts, "DELETE", fmt.Sprintf("/api/v1/users/%s/tokens/%d", name, k.ID), bearer, ""); code != 200 {
		t.Fatalf("the revoke of %s's key: %d %s", name, code, text)
	}
	if code, text := callAPI(t, g.ts, "GET", "/api/v1/me", k.Token, ""); code != 401 {
		t.Errorf("the revoked key: %d %s, want 401", code, text)
	}
	if g.listed(t, bearer, name, k.ID) {
		t.Errorf("the revoked key is still listed as live")
	}
}

// A guest without guests, and a scoped maker with it, make a key, list it and
// revoke it, with the audit rows of the twins.
func TestScopedUserOwnKeys(t *testing.T) {
	t.Parallel()
	g := startModeRig(t)
	gus := g.r().user(t, "gus", store.RoleGuest, 0)
	g.r().stay(t, "casa", gus.Name, -1, fh(10))
	for _, u := range []store.User{gus, g.mia} {
		bearer := g.r().session(t, u)
		if !g.r().principal(t, bearer).scoped() {
			t.Fatalf("%s is not scoped", u.Name)
		}
		k := g.makeKey(t, bearer, u.Name, "phone")
		if !g.listed(t, bearer, u.Name, k.ID) {
			t.Errorf("%s's new key is not listed", u.Name)
		}
		g.revokeAndRefused(t, bearer, u.Name, k)
		// the own name as the store looks it up, as the mode compares it
		for _, name := range []string{strings.ToUpper(u.Name), "%20" + u.Name} {
			g.revokeAndRefused(t, bearer, u.Name, g.makeKey(t, bearer, name, "again"))
		}
		rows := map[string]auditView{}
		for _, row := range auditRows(t, g.ts, "secret", "?user="+u.Name) {
			rows[row.Action] = row
		}
		for _, action := range []string{"token.add", "token.revoke"} {
			row := rows[action]
			if row.User != u.Name || row.Result != store.ResultOK || !strings.HasPrefix(row.Target, "token:") {
				t.Errorf("%s, %s: the row %+v", u.Name, action, row)
			}
		}
	}
}

// A key made before its user was scoped is revoked by the app as it was made,
// and then refused: until then the app took the 404 for "revoked already".
func TestKeyFromBeforeScopeIsRevoked(t *testing.T) {
	t.Parallel()
	g := startModeRig(t)
	viv := g.r().user(t, "viv", store.RoleViewer, 0)
	k := g.makeKey(t, g.r().session(t, viv), "viv", "phone")
	g.r().stay(t, "casa", viv.Name, -1, fh(10))
	bearer := g.r().session(t, viv)
	if !g.r().principal(t, bearer).scoped() {
		t.Fatal("viv is not scoped")
	}
	if !g.listed(t, bearer, "viv", k.ID) {
		t.Fatal("the key from before is not listed")
	}
	g.revokeAndRefused(t, bearer, "viv", k)
}

// A session that has not given the second factor its user has makes no key,
// refused as on the twin.
func TestScopedLimitedSessionMakesNoKey(t *testing.T) {
	t.Parallel()
	g := startModeRig(t)
	st := g.s.opts.Store
	requireFactor(t, st, "read")
	if _, err := st.SetFactor(t.Context(), g.gil.ID, secondSecret, 0); err != nil {
		t.Fatal(err)
	}
	_, limited, err := st.AddSession(t.Context(), g.gil.ID, "browser", time.Now().Add(SessionLifetime), false)
	if err != nil {
		t.Fatal(err)
	}
	before, _ := st.Tokens(t.Context(), g.gil.ID)
	for _, path := range []string{"/api/v1/users/gil/tokens", "/api/v1/me/profile/tokens"} {
		if code, text := callAPI(t, g.ts, "POST", path, limited, `{"label":"x"}`); code != 403 || answerCode(text) != "2fa_needed_for_key" {
			t.Errorf("%s: %d %s, want 403 2fa_needed_for_key", path, code, text)
		}
	}
	if after, _ := st.Tokens(t.Context(), g.gil.ID); len(after) != len(before) {
		t.Errorf("a key was made: %d tokens, %d before", len(after), len(before))
	}
}

// The exception tells a scoped user nothing of another name and widens nothing
// else: another user's name answers the three calls byte for byte as a name
// nobody has, another's key is unknown under the own name, a new secret and a
// change keep the mode's 404, and a call through an integration keeps it too.
func TestOwnKeysReachNothingElse(t *testing.T) {
	t.Parallel()
	g := startModeRig(t)
	who := g.who()
	guest, maker, integration := who[0], who[2], who[3]
	zeds := g.r().key(t, g.zed)
	zedKey := sessionToken(t, g.s.opts.Store, zeds).ID
	for _, w := range []modeWho{guest, maker} {
		for _, c := range []struct{ method, rest, body string }{
			{"GET", "/tokens", ""},
			{"POST", "/tokens", `{"label":"x"}`},
			{"DELETE", fmt.Sprintf("/tokens/%d", zedKey), ""},
		} {
			other := g.call(t, w, c.method, "/api/v1/users/zed"+c.rest, c.body)
			none := g.call(t, w, c.method, "/api/v1/users/nob"+c.rest, c.body)
			other.header.Del("Date")
			none.header.Del("Date")
			// the two names are of one length, so that Content-Length agrees
			if other.code != 404 || other.code != none.code || strings.ReplaceAll(other.body, "zed", "nob") != none.body ||
				!maps.EqualFunc(other.header, none.header, slices.Equal[[]string]) {
				t.Errorf("%s: %s zed%s: %d %q %v, a name nobody has %d %q %v", w.name, c.method, c.rest, other.code, other.body, other.header, none.code, none.body, none.header)
			}
		}
		// another's key is no key of the own name
		a := g.call(t, w, "DELETE", fmt.Sprintf("/api/v1/users/%s/tokens/%d", w.own, zedKey), "")
		if a.code != 404 || answerCode(a.body) != "token_unknown" {
			t.Errorf("%s: another's key under the own name: %d %s", w.name, a.code, a.body)
		}
	}
	if code, _ := callAPI(t, g.ts, "GET", "/api/v1/me", zeds, ""); code != 200 {
		t.Errorf("zed's key after the calls: %d", code)
	}

	// a change and a new secret, of a key that exists
	for _, w := range []modeWho{guest, maker} {
		k := g.makeKey(t, w.token, w.own, "mine")
		for _, c := range []struct{ method, rest, body string }{
			{"PUT", "", `{"idle_exempt":false}`},
			{"POST", "/rekey", `{}`},
		} {
			a := g.call(t, w, c.method, fmt.Sprintf("/api/v1/users/%s/tokens/%d%s", w.own, k.ID, c.rest), c.body)
			if w.guests {
				if a.code != 404 || answerCode(a.body) != "user_unknown" {
					t.Errorf("%s: %s %s: %d %s, want 404 user_unknown", w.name, c.method, c.rest, a.code, a.body)
				}
			} else if why := sameButCache(a, g.muxAnswer(t, c.method)); why != "" {
				t.Errorf("%s: %s %s: %s", w.name, c.method, c.rest, why)
			}
		}
		if code, _ := callAPI(t, g.ts, "GET", "/api/v1/me", k.Token, ""); code != 200 {
			t.Errorf("%s: the key after the refused new secret: %d", w.name, code)
		}
	}

	// through an integration, the acting user's own name stays as it was
	for _, c := range []struct{ method, rest, body string }{
		{"GET", "/tokens", ""},
		{"POST", "/tokens", `{"label":"x"}`},
		{"DELETE", "/tokens/999999", ""},
	} {
		a := g.call(t, integration, c.method, "/api/v1/users/rae"+c.rest, c.body)
		if a.code != 404 || answerCode(a.body) != "user_unknown" {
			t.Errorf("through an integration: %s %s: %d %s, want 404 user_unknown", c.method, c.rest, a.code, a.body)
		}
	}
	// and for a linked user without guests it keeps the mux's 404
	all, err := g.s.opts.Store.Integrations(t.Context())
	if err != nil || len(all) != 1 {
		t.Fatalf("the integrations: %v %v", all, err)
	}
	if code, text := callAPI(t, g.ts, "PUT", "/api/v1/integrations/"+all[0].UUID+"/users/"+haAnna, "secret", `{"user":"gil"}`); code != 200 {
		t.Fatalf("the link: %d %s", code, text)
	}
	integration.own = "gil"
	for _, c := range []struct{ method, rest, body string }{
		{"GET", "/tokens", ""},
		{"POST", "/tokens", `{"label":"x"}`},
		{"DELETE", "/tokens/999999", ""},
	} {
		a := g.call(t, integration, c.method, "/api/v1/users/gil"+c.rest, c.body)
		if why := sameButCache(a, g.muxAnswer(t, c.method)); why != "" {
			t.Errorf("through an integration for a guest: %s %s: %s", c.method, c.rest, why)
		}
	}
}

// The key calls ask a scoped user for its password as the twins do.
func TestScopedOwnKeyAsks(t *testing.T) {
	t.Parallel()
	g := startModeRig(t)
	g.s.opts.asksOff = false
	bearer := g.r().session(t, g.gil)
	for _, path := range []string{"/api/v1/users/gil/tokens", "/api/v1/me/profile/tokens"} {
		if code, text := callAPI(t, g.ts, "POST", path, bearer, `{"label":"x"}`); code != 403 || answerCode(text) != "password_needed" {
			t.Errorf("%s: %d %s, want 403 password_needed", path, code, text)
		}
	}
}

// An integration's own user, scoped, that calls with a key of its own keeps
// the mode's 404: the rights of an own name are a regular user's (selfOf).
// The store makes such a user no key, so one is written past it.
func TestIntegrationUsersOwnKeyKeepsThe404(t *testing.T) {
	t.Parallel()
	g := startModeRig(t)
	st := g.s.opts.Store
	all, err := st.Integrations(t.Context())
	if err != nil || len(all) != 1 {
		t.Fatalf("the integrations: %v %v", all, err)
	}
	// unlinked, so that the integration's own user for haAnna is the one scoped
	own := ownUserOf(t, st, all[0], haAnna)
	// a guest, without guests: past selfOf it would be told it lacks users
	if _, err := st.UpdateUser(t.Context(), own.Name, func(u *store.User) error { u.Role = store.RoleGuest; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	g.r().stay(t, "casa", own.Name, -1, fh(10))
	const secret = "placeholder-integration-users-key"
	if _, err := storekit.Raw(t, st).ExecContext(t.Context(), `INSERT INTO tokens (uuid, user_id, kind, hash, label, created_at, origin) VALUES ('planted', ?, 'api', ?, 'planted', ?, '')`,
		own.ID, store.HashToken(secret), time.Now().UTC().Format(time.RFC3339Nano)); err != nil {
		t.Fatal(err)
	}
	if !g.r().principal(t, secret).scoped() {
		t.Fatalf("%s is not scoped", own.Name)
	}
	for _, c := range []struct{ method, rest, body string }{
		{"GET", "/tokens", ""},
		{"POST", "/tokens", `{"label":"x"}`},
		{"DELETE", "/tokens/999999", ""},
	} {
		a := g.call(t, modeWho{name: own.Name, token: secret}, c.method, "/api/v1/users/"+own.Name+c.rest, c.body)
		if why := sameButCache(a, g.muxAnswer(t, c.method)); why != "" {
			t.Errorf("%s %s: %s", c.method, c.rest, why)
		}
	}
}
