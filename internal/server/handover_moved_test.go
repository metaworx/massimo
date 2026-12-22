// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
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

// guessesToLock sends requests from one address until it is locked out,
// 429, and says how many it took, none counted after 40. sent makes the
// i-th request and answers its status and body; the first 429 ends it.
func guessesToLock(t *testing.T, sent func(i int) (int, string)) int {
	t.Helper()
	for i := 1; i <= 40; i++ {
		if code, text := sent(i); code == http.StatusTooManyRequests {
			if answerCode(text) != "address_locked_out" {
				t.Fatalf("request %d: 429 %s", i, text)
			}
			return i
		}
	}
	t.Fatal("the address is never locked out")
	return 0
}

// A moved token counts nothing, lifts nothing and resets nothing: guesses
// with it between them lock the address out at the same guess as guesses
// alone, and a locked address answers it 429, as it answers any token.
func TestSessionMovedAndTheLockout(t *testing.T) {
	t.Parallel()
	alone := newHandoverServer(t)
	base := guessesToLock(t, func(i int) (int, string) {
		return callAPI(t, alone.ts, "GET", "/api/v1/me", "guess-"+strconv.Itoa(i), "")
	})

	h := newHandoverServer(t)
	taken(t, h.exchange(h.token(t, h.session), homePeer, homeURL, nil))
	guesses := 0
	guessesToLock(t, func(i int) (int, string) {
		// a moved token before each guess
		if code, text := callAPI(t, h.ts, "GET", "/api/v1/me", h.session, ""); code == http.StatusTooManyRequests {
			return code, text
		} else if code != 401 || answerCode(text) != "session_moved" {
			t.Fatalf("the moved token, before guess %d: %d %s", i, code, text)
		}
		guesses++
		return callAPI(t, h.ts, "GET", "/api/v1/me", "guess-"+strconv.Itoa(i), "")
	})
	// the request that finds the address locked is no guess: base-1 were
	if guesses != base-1 {
		t.Errorf("locked after %d guesses with a moved token between them, %d alone", guesses, base-1)
	}
	// locked: the moved token is answered as every token is
	if code, text := callAPI(t, h.ts, "GET", "/api/v1/me", h.session, ""); code != http.StatusTooManyRequests || answerCode(text) != "address_locked_out" {
		t.Errorf("the moved token from a locked address: %d %s", code, text)
	}
}

// A moved Bearer token beside a guess on the event stream, a wrong ticket
// or a guessed ?token=, is token_wrong, and counts as the guess it is.
func TestSessionMovedBesideAStreamGuess(t *testing.T) {
	t.Parallel()
	alone := newHandoverServer(t)
	base := guessesToLock(t, func(i int) (int, string) {
		return callAPI(t, alone.ts, "GET", "/api/v1/me", "guess-"+strconv.Itoa(i), "")
	})
	for name, query := range map[string]string{"ticket": "ticket=wrong-", "token": "token=guess-"} {
		h := newHandoverServer(t)
		taken(t, h.exchange(h.token(t, h.session), homePeer, homeURL, nil))
		first := true
		n := guessesToLock(t, func(i int) (int, string) {
			code, text := callAPI(t, h.ts, "GET", "/api/v1/cubes/NEQ0000001/events?"+query+strconv.Itoa(i), h.session, "")
			if first && (code != 401 || answerCode(text) != "token_wrong") {
				t.Errorf("%s: %d %s", name, code, text)
			}
			first = false
			return code, text
		})
		if n != base {
			t.Errorf("%s: locked after %d requests, %d guesses alone", name, n, base)
		}
	}
}

// A moved token coming back is logged at info with the address and the
// session's id, never a token; a token that merely ended, and a guess, are
// not.
func TestSessionMovedIsLogged(t *testing.T) {
	t.Parallel()
	h := newHandoverServer(t)
	old, ok, err := h.st.TokenByHash(t.Context(), store.HashToken(h.session))
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	made := taken(t, h.exchange(h.token(t, h.session), homePeer, homeURL, nil))
	const line = "api: a session taken over at the home address is used again"
	mark := h.log.Mark()
	callAPI(t, h.ts, "GET", "/api/v1/me", "guess-1", "")
	callAPI(t, h.ts, "POST", "/api/v1/logout", made, "")
	callAPI(t, h.ts, "GET", "/api/v1/me", made, "") // ended, not moved
	if n := h.log.Count(mark, func(r testkit.Record) bool { return r.Msg == line }); n != 0 {
		t.Errorf("%d lines for tokens that are not moved", n)
	}
	for range 2 {
		callAPI(t, h.ts, "GET", "/api/v1/me", h.session, "")
	}
	if n := h.log.Count(mark, func(r testkit.Record) bool { return r.Msg == line }); n != 2 {
		t.Fatalf("%d lines, want 2", n)
	}
	for _, r := range h.log.Since(mark, nil) {
		if r.Msg != line {
			continue
		}
		if r.Level != slog.LevelInfo || !strings.Contains(r.Line, "token="+strconv.FormatInt(old.ID, 10)) || !strings.Contains(r.Line, "remote=") {
			t.Errorf("the line: %s", r.Line)
		}
		for _, secret := range []string{h.session, made} {
			if strings.Contains(r.Line, secret) {
				t.Errorf("the line holds a token: %s", r.Line)
			}
		}
	}
}
