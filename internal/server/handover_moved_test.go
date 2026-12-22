// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// The session an exchange of its handover token ended answers 401
// session_moved to the request that presents its own token, on every route
// that asks for a token, in place of token_wrong; the status is the same
// and nothing is counted against the address (AP ServerTrust, Block 17,
// D63-A). It names no user, address or session.
func TestSessionMovedAnswer(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t)
	made := taken(t, h.exchange(h.token(t, h.session), homePeer, homeURL, nil))

	for _, c := range []struct{ method, path, body string }{
		{"GET", "/api/v1/me", ""},
		{"GET", "/api/v1/cubes", ""},
		{"POST", "/api/v1/me/handover", ""},
		{"POST", "/api/v1/logout", ""},
		{"POST", "/api/v1/users/anna/tokens", `{"label":"x"}`},
	} {
		code, text := callAPI(t, h.ts, c.method, c.path, h.session, c.body)
		r := answerRefusal(text)
		if code != http.StatusUnauthorized || r.Code != "session_moved" || r.Error != codeSessionMoved.format {
			t.Errorf("%s %s: %d %s", c.method, c.path, code, text)
		}
		for _, leak := range []string{"anna", homeName, "10.0.0.5", h.session, made} {
			if strings.Contains(text, leak) {
				t.Errorf("%s %s says %q: %s", c.method, c.path, leak, text)
			}
		}
	}
	// the same request again and again, many times over what the lockout
	// takes of guesses: each says the same, none counts
	for i := range 60 {
		if code, text := callAPI(t, h.ts, "GET", "/api/v1/me", h.session, ""); code != 401 || answerCode(text) != "session_moved" {
			t.Fatalf("again, %d: %d %s", i, code, text)
		}
	}
	// the address is not locked: a session of the user is let in, and a
	// first wrong token is a plain token_wrong
	if code, _ := callAPI(t, h.ts, "GET", "/api/v1/me", made, ""); code != 200 {
		t.Errorf("the new session: %d", code)
	}
	if code, text := callAPI(t, h.ts, "GET", "/api/v1/me", "wrong-token-1", ""); code != 401 || answerCode(text) != "token_wrong" {
		t.Errorf("a wrong token: %d %s", code, text)
	}
	// the stream's token in the query is the same token
	if code, text := callAPI(t, h.ts, "GET", "/api/v1/cubes/NEQ0000001/events?token="+h.session, "", ""); code != 401 || answerCode(text) != "session_moved" {
		t.Errorf("the token in the query: %d %s", code, text)
	}
	// the mark is no key: the moved token never lets anyone in
	for _, path := range []string{"/api/v1/me", "/api/v1/cubes"} {
		if code, _ := callAPI(t, h.ts, "GET", path, h.session, ""); code == 200 {
			t.Errorf("%s: the moved token is let in", path)
		}
	}
}

// Every other end stays token_wrong, and so does a token that never was a
// session: the code is told of the moved token alone.
func TestSessionMovedNotForOtherEnds(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t)
	ctx := t.Context()
	wrong := func(what, bearer string) {
		t.Helper()
		if code, text := callAPI(t, h.ts, "GET", "/api/v1/me", bearer, ""); code != 401 || answerCode(text) != "token_wrong" {
			t.Errorf("%s: %d %s", what, code, text)
		}
	}

	loggedOut := passwordSignIn(t, h.ts, "anna", "placeholder-pass-1")
	if code, text := callAPI(t, h.ts, "POST", "/api/v1/logout", loggedOut, ""); code != 200 {
		t.Fatalf("logout: %d %s", code, text)
	}
	wrong("a session logged out", loggedOut)
	_, expired, err := h.st.AddSession(ctx, h.anna.ID, "old", time.Now().Add(-time.Minute), false)
	if err != nil {
		t.Fatal(err)
	}
	wrong("a session past its end", expired)
	key, keySecret, err := h.st.AddToken(ctx, h.anna.ID, store.TokenAPI, "script", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.st.RevokeToken(ctx, key.ID); err != nil {
		t.Fatal(err)
	}
	wrong("a key revoked", keySecret)
	wrong("a token nobody holds", "never-issued-token")
	wrong("the handover token as a bearer", h.token(t, h.session))
	wrong("no token", "")

	// the session an exchange made is an ordinary one when it ends
	made := taken(t, h.exchange(h.token(t, h.session), homePeer, homeURL, nil))
	if code, text := callAPI(t, h.ts, "GET", "/api/v1/me", h.session, ""); code != 401 || answerCode(text) != "session_moved" {
		t.Errorf("the moved one: %d %s", code, text)
	}
	if code, text := callAPI(t, h.ts, "POST", "/api/v1/logout", made, ""); code != 200 {
		t.Fatalf("logout of the new one: %d %s", code, text)
	}
	wrong("the session an exchange made, logged out", made)
	// a moved session's hash, mangled, is nobody's
	wrong("the moved token with a letter more", h.session+"a")
	wrong("the moved token's hash as a bearer", store.HashToken(h.session))
}

// A refused exchange or a discard moves nothing: the session answers as
// before; and a password changed after an exchange leaves a moved token as
// it was, and ends the new session as any other.
func TestSessionMovedOnlyAfterAnExchange(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t)
	token := h.token(t, h.session)
	// not from home: refused, the token not used, the session lives
	if rec := h.exchange(token, "203.0.113.7:40000", homeURL, nil); rec.Code != 403 {
		t.Fatalf("not home: %d %s", rec.Code, rec.Body.String())
	}
	if code, _ := callAPI(t, h.ts, "GET", "/api/v1/me", h.session, ""); code != 200 {
		t.Errorf("the session after a refused exchange: %d", code)
	}
	// a discard ends the token and the session lives
	if rec := h.exchange(token, homePeer, discardURL, nil); rec.Code != 204 {
		t.Fatalf("discard: %d", rec.Code)
	}
	if code, _ := callAPI(t, h.ts, "GET", "/api/v1/me", h.session, ""); code != 200 {
		t.Errorf("the session after a discard: %d", code)
	}
	// the exchange, then the user's password changed: the moved token still says it
	made := taken(t, h.exchange(h.token(t, h.session), homePeer, homeURL, nil))
	if err := h.st.SetPassword(t.Context(), "anna", "placeholder-pass-2", 0); err != nil {
		t.Fatal(err)
	}
	if err := h.st.RevokeSessions(t.Context(), h.anna.ID); err != nil { // the caller's, as the route does
		t.Fatal(err)
	}
	if code, text := callAPI(t, h.ts, "GET", "/api/v1/me", h.session, ""); code != 401 || answerCode(text) != "session_moved" {
		t.Errorf("the moved token after a password change: %d %s", code, text)
	}
	// a password change ends the new session too, as an ordinary end
	if code, text := callAPI(t, h.ts, "GET", "/api/v1/me", made, ""); code != 401 || answerCode(text) != "token_wrong" {
		t.Errorf("the new session after a password change: %d %s", code, text)
	}
}
