// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// A scoped maker (AP Apartments v1.4, Block 9, part 9e; D36-A, D55-A): a
// scoped holder of guests manages the users it made alone, gives them
// codes, resets and stays, and everyone else is no user to it. The stays are
// given through the stay routes (their guard of Block 4 was lifted by Block 12).

// makerRig is a scope rig with mia, a scoped host holding guests (a stay in
// casa from an hour ago until ten hours ahead), the guests dave and erin she
// made, the guest zed whom nobody made, and hostess, an unscoped holder of
// guests.
type makerRig struct {
	*scopeRig
	mia, dave, erin, zed, hostess store.User
	miaKey, miaSession            string
}

// host is a role a maker has: what a guest keeps, with guests.
var hostCaps = []string{"read", "setpoint", "configure", "preferences", "guests", "units.read"}

func startMaker(t *testing.T) makerRig {
	t.Helper()
	r := startScope(t)
	st := r.s.opts.Store
	for key, caps := range map[string][]string{"host": hostCaps, "hostess": {"read", "guests"}} {
		if _, err := st.AddRole(t.Context(), store.Role{Key: key, Capabilities: caps}, 0); err != nil {
			t.Fatal(err)
		}
	}
	m := makerRig{scopeRig: r}
	m.mia = r.user(t, "mia", "host", 0)
	r.stay(t, "casa", "mia", -1, fh(10))
	m.dave = r.user(t, "dave", store.RoleGuest, m.mia.ID)
	m.erin = r.user(t, "erin", store.RoleGuest, m.mia.ID)
	m.zed = r.user(t, "zed", store.RoleGuest, 0)
	m.hostess = r.user(t, "hostess", "hostess", 0)
	m.miaKey, m.miaSession = r.key(t, m.mia), r.session(t, m.mia)
	return m
}

// names lists the names of GET /api/v1/users as the token sees them.
func (m makerRig) names(t *testing.T, token string) []string {
	t.Helper()
	code, text := callAPI(t, m.ts, "GET", "/api/v1/users", token, "")
	var us []userView
	if code != 200 || json.Unmarshal([]byte(text), &us) != nil {
		t.Fatalf("the list: %d %s", code, text)
	}
	out := []string{}
	for _, u := range us {
		out = append(out, u.Name)
	}
	slices.Sort(out)
	return out
}

// A scoped maker lists, reads, changes and removes the users it made alone;
// every other user is answered as one that does not exist, to the byte.
func TestScopedMakerReachesOnlyTheUsersItMade(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	if got := m.names(t, m.miaKey); !slices.Equal(got, []string{"dave", "erin"}) {
		t.Errorf("the maker's list: %v", got)
	}
	// unscoped, it is every guest, as before
	if got := m.names(t, m.r().key(t, m.hostess)); !slices.Equal(got, []string{"dave", "erin", "hostess", "zed"}) {
		t.Errorf("an unscoped holder of guests no longer lists every guest: %v", got)
	}
	if code, text := callAPI(t, m.ts, "GET", "/api/v1/users/dave", m.miaKey, ""); code != 200 {
		t.Errorf("dave: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "PUT", "/api/v1/users/dave", m.miaKey, `{"display_name":"Dave D"}`); code != 200 || !strings.Contains(text, "Dave D") {
		t.Errorf("a made user changed: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "GET", "/api/v1/users/dave/tokens", m.miaKey, ""); code != 200 {
		t.Errorf("a made user's keys: %d %s", code, text)
	}

	// what a user that is not there answers, and what zed answers, name aside
	routes := []struct{ method, path, body string }{
		{"GET", "/api/v1/users/%s", ""},
		{"PUT", "/api/v1/users/%s", `{"display_name":"x"}`},
		{"PUT", "/api/v1/users/%s", `{"password":"a-long-password-9"}`},
		{"DELETE", "/api/v1/users/%s", ""},
		{"GET", "/api/v1/users/%s/tokens", ""},
		{"POST", "/api/v1/users/%s/tokens", `{"label":"k"}`},
		{"DELETE", "/api/v1/users/%s/tokens/1", ""},
		{"GET", "/api/v1/users/%s/second-factor", ""},
		{"DELETE", "/api/v1/users/%s/second-factor", ""},
		{"POST", "/api/v1/users/%s/second-factor/code", `{}`},
		{"POST", "/api/v1/users/%s/second-factor/code", `{"replaces_password":true}`},
		{"GET", "/api/v1/users/%s/identities", ""},
		{"POST", "/api/v1/users/%s/register", `{"request":"AAAA"}`},
	}
	for _, rt := range routes {
		call := func(name string) (int, string) {
			path := strings.Replace(rt.path, "%s", name, 1)
			token := m.miaSession // a session: the reset and the code need one
			code, text := callAPI(t, m.ts, rt.method, path, token, rt.body)
			return code, strings.ReplaceAll(text, name, "NAME")
		}
		wantCode, want := call("ghost")
		if rt.path == "/api/v1/users/%s/register" {
			// a name it may add is answered as one that is not there, which is no 404
			zc, zt := call("zed")
			if zc != wantCode || zt != want {
				t.Errorf("%s %s: zed %d %s, a name nobody has %d %s", rt.method, rt.path, zc, zt, wantCode, want)
			}
			continue
		}
		if wantCode != 404 {
			t.Fatalf("%s %s: a missing user: %d %s", rt.method, rt.path, wantCode, want)
		}
		if code, text := call("zed"); code != wantCode || text != want {
			t.Errorf("%s %s: zed %d %s, a missing user %d %s", rt.method, rt.path, code, text, wantCode, want)
		}
		// nothing happened to zed
		if u := m.get(t, "zed"); u.Name != "zed" || u.DisplayName != "" {
			t.Errorf("%s %s changed zed: %+v", rt.method, rt.path, u)
		}
	}
	if m.get(t, "zed").Name == "" {
		t.Fatal("zed is gone")
	}

	// its own name is no user it made, and is no user's under /users: the body
	// of a name nobody has (the route modes, AP Apartments v1.5, Block 10, part
	// 10e); its own account is /me/profile's
	ownCode, own := callAPI(t, m.ts, "GET", "/api/v1/users/mia", m.miaKey, "")
	noneCode, none := callAPI(t, m.ts, "GET", "/api/v1/users/nobody", m.miaKey, "")
	if ownCode != 404 || answerCode(own) != "user_unknown" || noneCode != 404 || strings.ReplaceAll(none, "nobody", "mia") != own {
		t.Errorf("its own name: %d %s, a name nobody has: %d %s", ownCode, own, noneCode, none)
	}
	if code, text := callAPI(t, m.ts, "GET", "/api/v1/me/profile", m.miaKey, ""); code != 200 || !strings.Contains(text, `"mia"`) {
		t.Errorf("its own account: %d %s", code, text)
	}
	// it removes a user it made, and no other
	if code, text := callAPI(t, m.ts, "DELETE", "/api/v1/users/erin", m.miaKey, ""); code != 200 {
		t.Errorf("a made user removed: %d %s", code, text)
	}
	if _, ok, _ := m.s.opts.Store.User(t.Context(), "erin"); ok {
		t.Error("erin is still there")
	}
}

// get is the user of the name.
func (m makerRig) get(t *testing.T, name string) store.User {
	t.Helper()
	u, ok, err := m.s.opts.Store.User(t.Context(), name)
	if err != nil || !ok {
		t.Fatalf("user %s: %v %v", name, ok, err)
	}
	return u
}

// boundsOf are the room uuids of the copy of a maker's scope that user holds.
func boundsOf(t *testing.T, st *store.Store, name string) []string {
	t.Helper()
	u, ok, err := st.User(t.Context(), name)
	if err != nil || !ok {
		t.Fatalf("user %s: %v %v", name, ok, err)
	}
	rows, err := storekit.Raw(t, st).QueryContext(t.Context(), `SELECT room_uuid FROM user_bounds WHERE user_id = ? ORDER BY room_uuid`, u.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

// r is the scope rig, for the helpers that take one.
func (m makerRig) r() *scopeRig { return m.scopeRig }

// A code and a reset reach a made user, and not another: the rank rule, the
// session and the factor's own rules stay.
func TestScopedMakerGivesCodesAndResetsToItsOwnUsers(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	st := m.s.opts.Store
	if _, err := st.SetFactor(t.Context(), m.dave.ID, secondSecret, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetFactor(t.Context(), m.zed.ID, secondSecret, 0); err != nil {
		t.Fatal(err)
	}
	// a code, for a user that has none of a second factor to reset
	if code, text := callAPI(t, m.ts, "POST", "/api/v1/users/erin/second-factor/code", m.miaSession, `{}`); code != 200 || !strings.Contains(text, "setup_code") {
		t.Errorf("a code for a user it made: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "POST", "/api/v1/users/zed/second-factor/code", m.miaSession, `{}`); code != 404 {
		t.Errorf("a code for another's user: %d %s", code, text)
	}
	if _, ok, _ := st.SetupCodeOf(t.Context(), m.zed.ID); ok {
		t.Error("zed was given a code")
	}
	// a reset: a session, not a key
	if code, text := callAPI(t, m.ts, "DELETE", "/api/v1/users/dave/second-factor", m.miaKey, ""); code != 403 || answerCode(text) != "2fa_reset_session" {
		t.Errorf("a reset by a key: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "DELETE", "/api/v1/users/zed/second-factor", m.miaSession, ""); code != 404 {
		t.Errorf("a reset of another's user: %d %s", code, text)
	}
	if u := m.get(t, "zed"); !u.HasFactor {
		t.Error("zed's factor went")
	}
	if code, text := callAPI(t, m.ts, "DELETE", "/api/v1/users/dave/second-factor", m.miaSession, ""); code != 200 {
		t.Errorf("a reset of a user it made: %d %s", code, text)
	}
	if u := m.get(t, "dave"); u.HasFactor {
		t.Error("dave's factor stays")
	}
	// the rank rule stays: a made user whose role was raised beyond the maker's
	if _, err := st.UpdateUser(t.Context(), "erin", func(u *store.User) error { u.Role = "wide"; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, m.ts, "POST", "/api/v1/users/erin/second-factor/code", m.miaSession, `{}`); code != 403 {
		t.Errorf("a code for a user beyond its rank: %d %s", code, text)
	}
}

// A maker makes a guest bound by it; a maker whose chain of makers is as long
// as a scope follows makes none; a maker that is gone makes none.
func TestScopedMakerMakesUsersAndTheChainIsCapped(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	st := m.s.opts.Store
	code, text := callAPI(t, m.ts, "POST", "/api/v1/users", m.miaKey, `{"name":"fay","role":"guest"}`)
	if code != 201 {
		t.Fatalf("a made guest: %d %s", code, text)
	}
	var v userView
	json.Unmarshal([]byte(text), &v)
	if !v.BoundByMaker || v.InvitedBy != "mia" {
		t.Errorf("a user made by a scoped maker: %+v", v)
	}
	if code, text := callAPI(t, m.ts, "POST", "/api/v1/users", m.miaKey, `{"name":"owen","role":"owner"}`); code != 403 || answerCode(text) != "role_owner_only" {
		t.Errorf("an owner made: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "POST", "/api/v1/users", m.miaKey, `{"name":"wil","role":"wide"}`); code != 403 {
		t.Errorf("a role beyond a maker's: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "POST", "/api/v1/users", "secret", `{"name":"hal","role":"guest","bound_by_maker":true}`); code != 400 || answerCode(text) != "user_flags_clear_only" {
		t.Errorf("a flag at creation: %d %s", code, text)
	}

	// the chain: u1 is made by mia, u2 by u1, ... u8 has 8 links above it
	prev, chain := m.mia, []store.User{}
	for i := 1; i <= 8; i++ {
		u := m.user(t, "u"+string(rune('0'+i)), "host", prev.ID)
		chain = append(chain, u)
		prev = u
	}
	for i, u := range chain[6:] { // u7 (7 links) makes one, u8 (8 links) does not
		key := m.r().key(t, u)
		code, text := callAPI(t, m.ts, "POST", "/api/v1/users", key, `{"name":"kid`+string(rune('0'+i))+`","role":"guest"}`)
		if i == 0 && code != 201 {
			t.Errorf("a maker 7 links down: %d %s", code, text)
		}
		if i == 1 {
			if code != 400 || answerCode(text) != "scope_chain_too_deep" {
				t.Errorf("a maker 8 links down: %d %s", code, text)
			}
			if _, ok, _ := st.User(t.Context(), "kid1"); ok {
				t.Error("the user was made")
			}
		}
	}

	// a maker that is gone since the request was let in makes none
	gone := m.user(t, "gone", "host", 0)
	m.stay(t, "casa", "gone", -1, fh(3))
	p := m.r().principal(t, m.r().key(t, gone))
	if !p.scoped() {
		t.Fatal("gone is not scoped")
	}
	if err := st.DeleteUser(t.Context(), "gone", 0); err != nil {
		t.Fatal(err)
	}
	req := withPrincipal(httptest.NewRequest("POST", "/api/v1/users", strings.NewReader(`{"name":"ghost1","role":"guest"}`)), p)
	rec := httptest.NewRecorder()
	err := m.s.postUser(rec, req)
	var he *httpError
	if !errors.As(err, &he) || he.status != http.StatusUnauthorized {
		t.Errorf("a maker that is gone: %v", err)
	}
	if _, ok, _ := st.User(t.Context(), "ghost1"); ok {
		t.Error("a user was made by a maker that is gone")
	}
}

// An integration acting for a scoped maker reaches no user it made: the
// users it made are regular, which a call through an integration does not
// manage (D41-A4), and the acting user's made narrowing agrees.
func TestScopedMakerThroughAnIntegration(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	st := m.s.opts.Store
	i, key := registerHA(t, st, []string{"read", "setpoint", "guests"})
	actsAs(t, m.s, key, haAnna, LevelAdmin)
	if rec := sendFrom(m.s, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+haAnna, lan, "secret", `{"user":"mia"}`); rec.Code != 200 {
		t.Fatalf("the link: %d %s", rec.Code, rec.Body.String())
	}
	call := func(method, path, body string) (int, string) {
		rec := sendFromWith(m.s, method, path, lan, key, body, as(haAnna, LevelAdmin))
		return rec.Code, rec.Body.String()
	}
	if code, text := call("GET", "/api/v1/me", ""); code != 200 || !strings.Contains(text, `"mia"`) {
		t.Fatalf("me through the integration: %d %s", code, text)
	}
	code, text := call("GET", "/api/v1/users", "")
	var us []userView
	if code != 200 || json.Unmarshal([]byte(text), &us) != nil {
		t.Fatalf("the list: %d %s", code, text)
	}
	for _, u := range us {
		if u.Name == "dave" || u.Name == "erin" || u.Name == "zed" {
			t.Errorf("an integration acting for a maker lists %s", u.Name)
		}
	}
	// a user it made is a regular one, which an integration does not manage
	// (403); any other is no user at all for the acting maker (404)
	if code, text := call("GET", "/api/v1/users/dave", ""); code != 403 {
		t.Errorf("dave through the integration: %d %s", code, text)
	}
	if code, text := call("GET", "/api/v1/users/zed", ""); code != 404 {
		t.Errorf("zed through the integration: %d %s", code, text)
	}
}

// The stay routes for a scoped maker, with the guard lifted: a user it made,
// an apartment of its scope, within its own stay; anything else is
// stay_outside_yours. An owner and an integration's user stay refused.
func TestScopedMakerGivesStaysWithinItsOwn(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	st := m.s.opts.Store
	stays := func(apt, name string) string { return "/api/v1/apartments/" + apt + "/users/" + name + "/stays" }
	body := func(from, to float64) string {
		return `{"starts_local":"` + m.local(from) + `","ends_local":"` + m.local(to) + `"}`
	}
	post := func(apt, name string, from, to float64) (int, string) {
		return callAPI(t, m.ts, "POST", stays(apt, name), m.miaKey, body(from, to))
	}
	nudged := func(what string, wake <-chan struct{}) {
		t.Helper()
		select {
		case <-wake:
		default:
			t.Errorf("%s: the streams were not nudged", what)
		}
	}
	// inside its stay (from 1 hour ago to 10 hours ahead)
	wake := m.s.streamNudge.wait()
	code, text := post("casa", "dave", 1, 5)
	nudged("a stay given", wake)
	if code != 201 {
		t.Fatalf("a stay inside its own: %d %s", code, text)
	}
	var sv stayView
	json.Unmarshal([]byte(text), &sv)
	if code, text := post("casa", "dave", 5, 10); code != 201 { // back to back, up to its end
		t.Errorf("a stay up to its own end: %d %s", code, text)
	}
	outside := func(what string, code int, text string) {
		t.Helper()
		if code != 400 || answerCode(text) != "stay_outside_yours" {
			t.Errorf("%s: %d %s", what, code, text)
		}
	}
	c, x := post("casa", "erin", -3, 2)
	outside("a stay that begins before its own", c, x)
	c, x = post("casa", "erin", 1, 11)
	outside("a stay that ends after its own", c, x)
	c, x = callAPI(t, m.ts, "POST", stays("casa", "erin"), m.miaKey, `{"starts_local":"`+m.local(1)+`"}`)
	outside("a stay with an open end", c, x)
	c, x = callAPI(t, m.ts, "POST", stays("casa", "erin"), m.miaKey, `{}`)
	outside("a stay for always", c, x)
	c, x = post("villa", "erin", 1, 5)
	outside("another apartment", c, x)
	c, x = post("nowhere", "erin", 1, 5)
	outside("an apartment there is not", c, x)
	c, x = post("casa", "zed", 1, 5)
	outside("a user it did not make", c, x)
	c, x = post("casa", "ghost", 1, 5)
	outside("a user there is not", c, x)
	if rows, err := st.StaysOf(t.Context(), m.zed.UUID); err != nil || len(rows) != 0 {
		t.Errorf("zed has stays: %v %v", rows, err)
	}

	// changing and ending, by the same rule
	one := stays("casa", "dave") + "/" + sv.ID
	wake = m.s.streamNudge.wait()
	if code, text := callAPI(t, m.ts, "PUT", one, m.miaKey, body(2, 4)); code != 200 {
		t.Errorf("a change inside: %d %s", code, text)
	}
	nudged("a stay changed", wake)
	c, x = callAPI(t, m.ts, "PUT", one, m.miaKey, body(2, 12))
	outside("a change beyond", c, x)
	c, x = callAPI(t, m.ts, "DELETE", stays("casa", "zed")+"/"+sv.ID, m.miaKey, "")
	outside("the end of another's", c, x)
	if code, text := callAPI(t, m.ts, "DELETE", one+"?purge=true", m.miaKey, ""); code != 403 || answerCode(text) != "capability_required" {
		t.Errorf("a purge: %d %s", code, text)
	}
	wake = m.s.streamNudge.wait()
	if code, text := callAPI(t, m.ts, "DELETE", one, m.miaKey, ""); code != 200 {
		t.Errorf("the end of a coming stay: %d %s", code, text)
	}
	nudged("a stay ended", wake)

	// an unscoped holder of apartments gives any user a stay, as it did
	if code, text := callAPI(t, m.ts, "POST", stays("villa", "zed"), "secret", body(1, 5)); code != 201 {
		t.Errorf("the owner's stay: %d %s", code, text)
	}
	// an unscoped holder of guests alone does not give stays
	if code, text := callAPI(t, m.ts, "POST", stays("casa", "dave"), m.r().key(t, m.hostess), body(1, 5)); code != 403 || answerCode(text) != "capability_required" {
		t.Errorf("an unscoped holder of guests: %d %s", code, text)
	}
}

// owner_unscoped and an integration's user stay refused to a scoped maker for
// a user it made, and to an unscoped holder as they were.
func TestStayRefusalsStayForMakers(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	st := m.s.opts.Store
	body := `{"starts_local":"` + m.local(1) + `","ends_local":"` + m.local(5) + `"}`
	stays := func(name string) string { return "/api/v1/apartments/casa/users/" + url.PathEscape(name) + "/stays" }
	// a user it made that is an owner now
	if _, err := st.UpdateUser(t.Context(), "erin", func(u *store.User) error { u.Role = store.RoleOwner; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	// owner_unscoped: an unscoped holder
	if code, text := callAPI(t, m.ts, "POST", stays("erin"), "secret", body); code != 400 || answerCode(text) != "owner_unscoped" {
		t.Errorf("an owner, by the owner: %d %s", code, text)
	}
	// the maker no longer reaches it as a guest (its role is no guest's now)
	if code, text := callAPI(t, m.ts, "POST", stays("erin"), m.miaKey, body); code != 400 {
		t.Errorf("an owner, by the maker: %d %s", code, text)
	}
	// an integration's user
	_, key := registerHA(t, st, []string{"read"})
	actsAs(t, m.s, key, haAnna, LevelAdmin)
	ids, err := st.Integrations(t.Context())
	if err != nil || len(ids) == 0 {
		t.Fatalf("integrations: %v %v", ids, err)
	}
	users, err := st.Users(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var theirs string
	for _, u := range users {
		if u.IntegrationID != 0 {
			theirs = u.Name
		}
	}
	if theirs == "" {
		t.Fatal("no integration's user")
	}
	if code, text := callAPI(t, m.ts, "POST", stays(theirs), "secret", body); code != 400 || answerCode(text) != "integration_user_unscoped" {
		t.Errorf("an integration's user: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "POST", stays(theirs), m.miaKey, body); code != 400 || answerCode(text) != "stay_outside_yours" {
		t.Errorf("an integration's user, by a maker: %d %s", code, text)
	}
}

// A maker that is itself bound by its maker is held to that maker's stay
// too, not only its own.
func TestStayWindowIsCutByTheMakersOfTheMaker(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	sub := m.user(t, "sub", "host", m.mia.ID) // bound by mia, with no stay of its own
	kid := m.user(t, "kid", store.RoleGuest, sub.ID)
	_ = kid
	key := m.r().key(t, sub)
	post := func(from, to float64) (int, string) {
		return callAPI(t, m.ts, "POST", "/api/v1/apartments/casa/users/kid/stays", key,
			`{"starts_local":"`+m.local(from)+`","ends_local":"`+m.local(to)+`"}`)
	}
	if code, text := post(1, 5); code != 201 {
		t.Errorf("inside mia's stay: %d %s", code, text)
	}
	if code, text := post(1, 11); code != 400 || answerCode(text) != "stay_outside_yours" {
		t.Errorf("beyond mia's stay: %d %s", code, text)
	}
	// a sub-maker with a stay of its own, which cuts mia's
	m.stay(t, "casa", "sub", -0.5, fh(6))
	if code, text := post(3, 9); code != 400 || answerCode(text) != "stay_outside_yours" {
		t.Errorf("beyond its own, within its maker's: %d %s", code, text)
	}
	if code, text := post(5, 6); code != 201 {
		t.Errorf("inside both: %d %s", code, text)
	}
	// its own stay reaches further than its maker's: the maker's is the bound
	m.stay(t, "casa", "sub", 6, fh(20))
	if code, text := post(8, 12); code != 400 || answerCode(text) != "stay_outside_yours" {
		t.Errorf("within its own, beyond its maker's: %d %s", code, text)
	}
	if code, text := post(8, 9); code != 201 {
		t.Errorf("inside both, later: %d %s", code, text)
	}
}

// Clearing bound_by_maker and scoped: an unscoped holder of users alone, by
// false alone.
func TestClearingTheBoundAndTheFlag(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	st := m.s.opts.Store
	if _, err := st.AddStay(t.Context(), "casa", m.dave.UUID, m.local(1), m.local(2), 0); err != nil {
		t.Fatal(err)
	}
	if u := m.get(t, "dave"); !u.BoundByMaker || !u.Scoped {
		t.Fatalf("dave: bound %v, scoped %v", u.BoundByMaker, u.Scoped)
	}
	put := func(token, body string) (int, string) {
		return callAPI(t, m.ts, "PUT", "/api/v1/users/dave", token, body)
	}
	// refused: a scoped maker, an unscoped holder of guests, a role without users
	for _, c := range []struct{ who, token string }{{"the maker", m.miaKey}, {"an unscoped holder of guests", m.r().key(t, m.hostess)}} {
		for _, b := range []string{`{"bound_by_maker":false}`, `{"scoped":false}`, `{"bound_by_maker":false,"scoped":false}`} {
			if code, text := put(c.token, b); code != 403 {
				t.Errorf("%s, %s: %d %s", c.who, b, code, text)
			}
		}
	}
	if u := m.get(t, "dave"); !u.BoundByMaker || !u.Scoped {
		t.Fatalf("a refused change cleared: %+v", u)
	}
	// true is refused to the one who may
	for _, b := range []string{`{"bound_by_maker":true}`, `{"scoped":true}`, `{"bound_by_maker":false,"scoped":true}`} {
		if code, text := put("secret", b); code != 400 || answerCode(text) != "user_flags_clear_only" {
			t.Errorf("%s: %d %s", b, code, text)
		}
	}
	if u := m.get(t, "dave"); !u.BoundByMaker || !u.Scoped {
		t.Fatalf("a refused change cleared: %+v", u)
	}
	// cleared one at a time, by the owner; each is a nudge of the streams
	wake := m.s.streamNudge.wait()
	code, text := put("secret", `{"bound_by_maker":false}`)
	var v userView
	json.Unmarshal([]byte(text), &v)
	if code != 200 || v.BoundByMaker || !v.Scoped {
		t.Fatalf("bound_by_maker cleared: %d %s", code, text)
	}
	select {
	case <-wake:
	default:
		t.Error("the streams were not nudged")
	}
	if u := m.get(t, "dave"); u.BoundByMaker || !u.Scoped {
		t.Errorf("dave: %+v", u)
	}
	code, text = put("secret", `{"scoped":false}`)
	json.Unmarshal([]byte(text), &v)
	if code != 200 || v.Scoped {
		t.Fatalf("scoped cleared: %d %s", code, text)
	}
	// the audit's change line names what changed
	for _, field := range []string{"bound_by_maker", "scoped"} {
		found := false
		for _, sum := range changeSummaries(t, m.rig, "user.update", "user:dave") {
			if ch, _ := sum["changes"].(map[string]any); ch[field] != nil {
				found = true
			}
		}
		if !found {
			t.Errorf("no change line names %s", field)
		}
	}
	// the view carries both, for a user that has neither
	if code, text := callAPI(t, m.ts, "GET", "/api/v1/users/zed", "secret", ""); code != 200 || !strings.Contains(text, `"bound_by_maker": false`) && !strings.Contains(text, `"bound_by_maker":false`) {
		t.Errorf("zed's view: %d %s", code, text)
	}
}

// A maker out of its last row stays scoped by its flag, and the users it made
// follow it to the empty set; the flag cleared through PUT ends its scope and
// writes the copy (here the empty set, since no stay holds), and the made
// user, a manager with no stay of its own, has no more than that.
func TestClearingTheFlagOfAMakerCopiesItsScope(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	st := m.s.opts.Store
	nia := m.user(t, "nia", "host", 0)
	m.stay(t, "casa", "nia", 0, nil) // begun this minute: ending it deletes it
	kid := m.user(t, "kid", "host", nia.ID)
	if sc, err := st.ScopeOf(t.Context(), kid, m.clock.Now()); err != nil || sc == nil || len(sc.Rooms) != 1 {
		t.Fatalf("kid, bound by nia: %+v %v", sc, err)
	}
	rows, err := st.StaysOf(t.Context(), nia.UUID)
	if err != nil || len(rows) != 1 {
		t.Fatalf("nia's stays: %v %v", rows, err)
	}
	if _, deleted, err := st.EndStay(t.Context(), "casa", nia.UUID, rows[0].ID, false, 0); err != nil || !deleted {
		t.Fatalf("the end: %v %v", deleted, err)
	}
	if !m.get(t, "nia").Scoped {
		t.Fatal("nia lost the flag")
	}
	if sc, _ := st.ScopeOf(t.Context(), kid, m.clock.Now()); sc == nil || len(sc.Rooms) != 0 {
		t.Fatalf("kid follows nia to the empty set: %+v", sc)
	}
	if code, text := callAPI(t, m.ts, "PUT", "/api/v1/users/nia", "secret", `{"scoped":false}`); code != 200 {
		t.Fatalf("clear: %d %s", code, text)
	}
	if sc, err := st.ScopeOf(t.Context(), m.get(t, "nia"), m.clock.Now()); err != nil || sc != nil {
		t.Errorf("nia, the flag cleared: %+v %v", sc, err)
	}
	if got := boundsOf(t, st, "kid"); len(got) != 0 {
		t.Errorf("kid's copy of an empty scope: %v", got)
	}
	if sc, _ := st.ScopeOf(t.Context(), kid, m.clock.Now()); sc == nil || len(sc.Rooms) != 0 {
		t.Errorf("kid, the maker unscoped: %+v", sc)
	}
}

// DELETE /api/v1/users/{maker} writes the copy of the maker's scope for the
// users it made, and the streams are nudged.
func TestRemovingAMakerCopiesItsScopeThroughTheHandler(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	st := m.s.opts.Store
	m.user(t, "kid", "host", m.mia.ID) // a manager with no stay: its scope is its maker's
	read := func(name string) []string { return boundsOf(t, st, name) }
	if got := read("kid"); len(got) != 0 {
		t.Fatalf("a copy while mia is scoped: %v", got)
	}
	wake := m.s.streamNudge.wait()
	if code, text := callAPI(t, m.ts, "DELETE", "/api/v1/users/mia", "secret", ""); code != 200 {
		t.Fatalf("the removal: %d %s", code, text)
	}
	if got, want := read("kid"), []string{m.rooms[0].UUID}; !slices.Equal(got, want) {
		t.Errorf("kid's copy: %v, want %v", got, want)
	}
	select {
	case <-wake:
	default:
		t.Error("the streams were not nudged")
	}
	// the made user follows the copy: casa's room
	sc, err := st.ScopeOf(t.Context(), m.get(t, "kid"), m.clock.Now())
	if err != nil || sc == nil || !slices.Equal(sc.Rooms, []string{m.rooms[0].UUID}) {
		t.Errorf("kid's scope: %+v %v", sc, err)
	}
}

// A maker out of its maker: the maker is removed, and the copy it left holds
// rooms and no times, so the maker it made has no window to give a stay in.
func TestStayOfAMakerWhoseMakerIsRemoved(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	sub := m.user(t, "sub", "host", m.mia.ID)
	m.user(t, "kid", store.RoleGuest, sub.ID)
	key := m.key(t, sub)
	post := func() (int, string) {
		return callAPI(t, m.ts, "POST", "/api/v1/apartments/casa/users/kid/stays", key,
			`{"starts_local":"`+m.local(1)+`","ends_local":"`+m.local(2)+`"}`)
	}
	if code, text := post(); code != 201 {
		t.Fatalf("while mia is there: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "DELETE", "/api/v1/users/mia", "secret", ""); code != 200 {
		t.Fatalf("the removal: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "POST", "/api/v1/apartments/casa/users/kid/stays", key,
		`{"starts_local":"`+m.local(3)+`","ends_local":"`+m.local(4)+`"}`); code != 400 || answerCode(text) != "stay_outside_yours" {
		t.Errorf("after the removal: %d %s", code, text)
	}
}

// A maker's own stays that touch are one window.
func TestStayWindowsThatTouchAreOne(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	joan := m.user(t, "joan", "host", 0)
	m.stay(t, "casa", "joan", -1, fh(3))
	m.stay(t, "casa", "joan", 3, fh(10))
	m.user(t, "kid", store.RoleGuest, joan.ID)
	code, text := callAPI(t, m.ts, "POST", "/api/v1/apartments/casa/users/kid/stays", m.key(t, joan),
		`{"starts_local":"`+m.local(2)+`","ends_local":"`+m.local(5)+`"}`)
	if code != 201 {
		t.Errorf("across two stays that touch: %d %s", code, text)
	}
	code, text = callAPI(t, m.ts, "POST", "/api/v1/apartments/casa/users/kid/stays", m.key(t, joan),
		`{"starts_local":"`+m.local(6)+`","ends_local":"`+m.local(11)+`"}`)
	if code != 400 {
		t.Errorf("past the last: %d %s", code, text)
	}
}

// An end-only stay starts at its row's creation, which a change keeps: the
// maker's check reads that start, not the moment of the change.
func TestEndOnlyStayChangeKeepsItsStart(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	mona := m.user(t, "mona", "host", 0)
	m.stay(t, "casa", "mona", 1, fh(10)) // begins an hour from now
	dee := m.user(t, "dee", store.RoleGuest, mona.ID)
	// given by the owner at once, with an end only: it starts now
	code, text := callAPI(t, m.ts, "POST", "/api/v1/apartments/casa/users/dee/stays", "secret", `{"ends_local":"`+m.local(3)+`"}`)
	if code != 201 {
		t.Fatalf("the stay: %d %s", code, text)
	}
	var sv stayView
	json.Unmarshal([]byte(text), &sv)
	m.clock.Add(2 * 3600 * 1e9) // mona's stay has begun, dee's began before it
	_ = dee
	code, text = callAPI(t, m.ts, "PUT", "/api/v1/apartments/casa/users/dee/stays/"+sv.ID, m.key(t, mona), `{"ends_local":"`+m.local(3)+`"}`)
	if code != 400 || answerCode(text) != "stay_outside_yours" {
		t.Errorf("a change that keeps a start before the maker's own: %d %s", code, text)
	}
}

// What an unscoped caller without the stays' capability is told (403 naming
// it), and a scoped one without guests (the mux's 404).
func TestStayCapabilityNamed(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	st := m.s.opts.Store
	if _, err := st.AddRole(t.Context(), store.Role{Key: "bare", Capabilities: []string{"read", "preferences"}}, 0); err != nil {
		t.Fatal(err)
	}
	bare := m.user(t, "bare", "bare", 0)
	scopedBare := m.user(t, "sbare", "bare", 0)
	m.stay(t, "casa", "sbare", -1, fh(3))
	body := `{"starts_local":"` + m.local(1) + `","ends_local":"` + m.local(2) + `"}`
	for _, c := range []struct {
		who, token, want string
	}{{"unscoped without either", m.key(t, bare), "apartments"}} {
		code, text := callAPI(t, m.ts, "POST", "/api/v1/apartments/casa/users/dave/stays", c.token, body)
		var e struct {
			Code   string         `json:"code"`
			Params map[string]any `json:"params"`
		}
		json.Unmarshal([]byte(text), &e)
		if code != 403 || e.Code != "capability_required" || e.Params["capability"] != c.want {
			t.Errorf("%s: %d %s, want %s", c.who, code, text, c.want)
		}
	}
	// a scoped one without guests: the route is a maker's, and no route of its
	// own to one without guests (the mux's 404, before the capability)
	if code, text := callAPI(t, m.ts, "POST", "/api/v1/apartments/casa/users/dave/stays", m.key(t, scopedBare), body); !muxNotFound(code, text) {
		t.Errorf("scoped without guests: %d %s, want the mux's 404", code, text)
	}
}

// Clearing needs users: an unscoped holder of guests that outranks the user
// and reaches it is refused all the same.
func TestClearingNeedsUsersNotJustRank(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	if _, err := m.s.opts.Store.AddRole(t.Context(), store.Role{Key: "big", Capabilities: []string{"read", "setpoint", "configure", "guests", "units.read"}}, 0); err != nil {
		t.Fatal(err)
	}
	boss := m.user(t, "boss", "big", 0)
	if code, text := callAPI(t, m.ts, "PUT", "/api/v1/users/dave", m.key(t, boss), `{"display_name":"ok"}`); code != 200 {
		t.Fatalf("it manages dave: %d %s", code, text)
	}
	if code, text := callAPI(t, m.ts, "PUT", "/api/v1/users/dave", m.key(t, boss), `{"bound_by_maker":false}`); code != 403 {
		t.Errorf("clearing without users: %d %s", code, text)
	}
	if !m.get(t, "dave").BoundByMaker {
		t.Error("the bound was cleared")
	}
}

// A clear of a flag the user does not have is no change: it asks no
// password, writes no change line and wakes no stream; a real clear asks.
func TestClearingWhatIsNotSetIsNoChange(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	m.s.opts.asksOff = false
	wake := m.s.streamNudge.wait()
	for _, b := range []string{`{"scoped":false}`, `{"bound_by_maker":false}`} {
		if code, text := callAPI(t, m.ts, "PUT", "/api/v1/users/zed", "secret", b); code != 200 {
			t.Errorf("%s on zed: %d %s", b, code, text)
		}
	}
	select {
	case <-wake:
		t.Error("a no-op clear woke the streams")
	default:
	}
	for _, sum := range changeSummaries(t, m.rig, "user.update", "user:zed") {
		if ch, _ := sum["changes"].(map[string]any); ch["scoped"] != nil || ch["bound_by_maker"] != nil {
			t.Errorf("a no-op clear was audited: %v", sum)
		}
	}
	if code, text := callAPI(t, m.ts, "PUT", "/api/v1/users/dave", "secret", `{"bound_by_maker":false}`); code == 200 {
		t.Errorf("a real clear asked for nothing: %d %s", code, text)
	}
	if !m.get(t, "dave").BoundByMaker {
		t.Error("dave was freed unasked")
	}
}

// Clearing a bound that ends a maker's scope copies it for the users that
// maker bounds, through the handler.
func TestClearingTheBoundCopiesThroughTheHandler(t *testing.T) {
	t.Parallel()
	m := startMaker(t)
	st := m.s.opts.Store
	m.user(t, "xman", "host", m.mia.ID)
	m.user(t, "yman", "host", m.get(t, "xman").ID)
	if code, text := callAPI(t, m.ts, "PUT", "/api/v1/users/xman", "secret", `{"bound_by_maker":false}`); code != 200 {
		t.Fatalf("clear: %d %s", code, text)
	}
	if got, want := boundsOf(t, st, "yman"), []string{m.rooms[0].UUID}; !slices.Equal(got, want) {
		t.Errorf("yman's copy: %v, want %v", got, want)
	}
	sc, err := st.ScopeOf(t.Context(), m.get(t, "yman"), m.clock.Now())
	if err != nil || sc == nil || len(sc.Rooms) != 1 {
		t.Errorf("yman's scope: %+v %v", sc, err)
	}
}
