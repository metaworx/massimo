// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A guest takes its session to the home address as anyone does (AP
// Apartments v1.5, D67-C): it reads the app link, which says where the box
// is at home, is given a handover token, and the session made at home is
// bounded as the one it came from.

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// guestHandover is the apartments' rig as a box at home (atHomeOf), with a
// guest signed in by its password during a stay in "casa".
type guestHandover struct {
	*handoverServer
	v       viewRig
	guest   store.User
	stay    store.Stay
	session string
}

func newGuestHandover(t *testing.T) guestHandover {
	t.Helper()
	v := startViewRigWith(t, nil, func(o *Options) {
		atHomeOf(t, o)
	})
	g := guestHandover{handoverServer: &handoverServer{rig: v.rig, st: v.st}, v: v}
	var err error
	if g.guest, err = v.st.AddUser(t.Context(), store.User{Name: "gina", Role: store.RoleGuest}, "placeholder-pass-1", 0); err != nil {
		t.Fatal(err)
	}
	// no start and an end two days on, so that no zone's clock matters
	if g.stay, err = v.st.AddStay(t.Context(), "casa", "gina", "", time.Now().AddDate(0, 0, 2).Format(store.LocalLayout), 0); err != nil {
		t.Fatal(err)
	}
	g.session = g.signIn(t)
	return g
}

func (g guestHandover) signIn(t *testing.T) string {
	t.Helper()
	return passwordSignIn(t, g.ts, "gina", "placeholder-pass-1")
}

// The guest reads the app link, its token passes the check at home, and the
// exchange gives a session with the same scope and capabilities, which
// reaches its apartment and no Cube; the old one ends as taken over.
func TestHandoverOfAGuest(t *testing.T) {
	t.Parallel()
	g := newGuestHandover(t)
	before := g.v.me(t, g.session)
	if keys := before.scopeKeys(); !slices.Equal(keys, []string{"casa"}) || len(before.Scope.Apartments[0].Rooms) == 0 || string(before.raw["scope_until"]) == "null" {
		t.Fatalf("the guest's scope %v %s %s", keys, before.raw["scope"], before.raw["scope_until"])
	}
	var link appLinkView
	if code := getJSON(t, g.ts, g.session, "/api/v1/app-link", &link); code != 200 || !slices.Equal(link.LAN, []string{"https://" + homeName + "/"}) {
		t.Errorf("the app link: %d %+v", code, link)
	}
	token := g.token(t, g.session)
	if rec := g.exchange(token, homePeer, checkURL, nil); rec.Code != 204 {
		t.Errorf("the check: %d %s", rec.Code, rec.Body.String())
	}
	made := takenBy(t, g.exchange(token, homePeer, homeURL, nil), "gina")

	after := g.v.me(t, made)
	for _, field := range []string{"scope", "scope_until", "capabilities"} {
		if string(after.raw[field]) != string(before.raw[field]) {
			t.Errorf("%s after the exchange: %s, before %s", field, after.raw[field], before.raw[field])
		}
	}
	for path, want := range map[string]int{"/api/v1/cubes": 404, "/api/v1/system": 404, "/api/v1/apartments/casa/rooms": 200} {
		if code, text := callAPI(t, g.ts, http.MethodGet, path, made, ""); code != want {
			t.Errorf("the new session's %s: %d %s, want %d", path, code, text, want)
		}
	}
	if code, text := callAPI(t, g.ts, "GET", "/api/v1/me", g.session, ""); code != 401 || answerCode(text) != "session_moved" {
		t.Errorf("the old session: %d %s", code, text)
	}
	// the session handed over gets no token of its own
	if code, text := callAPI(t, g.ts, "POST", "/api/v1/me/handover", made, ""); code != 403 || answerCode(text) != "handover_refused" {
		t.Errorf("a handover for it: %d %s", code, text)
	}
}

// The scope is read at each request, not carried by the token: a stay ended
// between the token and the exchange leaves the new session none.
func TestHandoverOfAGuestWhoseStayEnded(t *testing.T) {
	t.Parallel()
	g := newGuestHandover(t)
	token := g.token(t, g.session)
	if _, _, err := g.st.EndStay(t.Context(), "casa", "gina", g.stay.ID, true, 0); err != nil {
		t.Fatal(err)
	}
	made := takenBy(t, g.exchange(token, homePeer, homeURL, nil), "gina")
	me := g.v.me(t, made)
	if me.Scope == nil || len(me.Scope.Apartments) != 0 {
		t.Errorf("the scope %s", me.raw["scope"])
	}
	if code, _ := callAPI(t, g.ts, "GET", "/api/v1/apartments/casa/rooms", made, ""); code != 404 {
		t.Errorf("the apartment after the stay: %d", code)
	}
}

// A guest disabled after its token was given is refused, and an integration
// that acts for a guest, the guest's API key and a session made from it are
// given none; those three still read the app link.
func TestHandoverOfAGuestRefused(t *testing.T) {
	t.Parallel()
	g := newGuestHandover(t)
	refused := func(what, bearer string, headers map[string]string) {
		t.Helper()
		resp, text := callWith(t, g.ts, "POST", "/api/v1/me/handover", bearer, "", headers)
		if resp.StatusCode != 403 || answerCode(text) != "handover_refused" {
			t.Errorf("%s: %d %s", what, resp.StatusCode, text)
		}
		if resp, text := callWith(t, g.ts, "GET", "/api/v1/app-link", bearer, "", headers); resp.StatusCode != 200 {
			t.Errorf("%s reads the app link: %d %s", what, resp.StatusCode, text)
		}
	}
	_, key, err := g.st.AddKey(t.Context(), g.guest.ID, store.KeyOptions{Label: "phone"})
	if err != nil {
		t.Fatal(err)
	}
	refused("an API key", key, nil)
	code, text := callAPI(t, g.ts, "POST", "/api/v1/login/key", key, "")
	var fromKey struct {
		Token string `json:"token"`
	}
	if json.Unmarshal([]byte(text), &fromKey); code != 200 {
		t.Fatalf("login by key: %d %s", code, text)
	}
	refused("a session from a key", fromKey.Token, nil)
	i, haKey := registerHA(t, g.st, []string{"read"})
	actsAs(t, g.s, haKey, haAnna, LevelView)
	if code, text := callAPI(t, g.ts, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+haAnna, "secret", `{"user":"gina"}`); code != 200 {
		t.Fatalf("the link: %d %s", code, text)
	}
	refused("an integration's call for the guest", haKey, as(haAnna, LevelView))

	token := g.token(t, g.session)
	if _, err := g.st.UpdateUser(t.Context(), "gina", func(u *store.User) error { u.Disabled = true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	rec := g.exchange(token, homePeer, homeURL, nil)
	if rec.Code != 403 || answerCode(rec.Body.String()) != "user_account_disabled" {
		t.Errorf("a disabled guest: %d %s", rec.Code, rec.Body.String())
	}
}
