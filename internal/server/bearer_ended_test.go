// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A request let in with a token that ends before the request has written
// makes no key: the token it presented is checked again in the
// transaction that writes it.

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// lateBody is a request's body with something to run before the client
// reads it.
type lateBody struct {
	once   sync.Once
	before func()
	body   *strings.Reader
}

func (b *lateBody) Read(p []byte) (int, error) {
	b.once.Do(b.before)
	return b.body.Read(p)
}

// sendLate sends body and runs before once the server has admitted the
// request and before it has the body: the client holds the body back
// (Expect: 100-continue) until the server asks for it, which it does at
// the first read. before is called from the client's own goroutine.
// bearer "" sends none.
func sendLate(t *testing.T, ts *httptest.Server, method, path, bearer, body string, before func(), edits ...func(*http.Request)) (int, string) {
	t.Helper()
	var asked atomic.Bool
	ctx := httptrace.WithClientTrace(t.Context(), &httptrace.ClientTrace{Got100Continue: func() { asked.Store(true) }})
	// Built by hand, not through testkit.Request: the body is held back until the server asks for it.
	req, err := http.NewRequestWithContext(ctx, method, ts.URL+path, &lateBody{before: before, body: strings.NewReader(body)})
	if err != nil {
		t.Fatal(err)
	}
	req.ContentLength = int64(len(body))
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Expect", "100-continue")
	for _, edit := range edits {
		edit(req)
	}
	tr := &http.Transport{ExpectContinueTimeout: testkit.Scale(time.Minute)}
	defer tr.CloseIdleConnections()
	resp, err := (&http.Client{Transport: tr, Timeout: testkit.Scale(30 * time.Second)}).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if !asked.Load() {
		t.Fatalf("the server never asked for the body: %d %s", resp.StatusCode, b)
	}
	return resp.StatusCode, string(b)
}

// bearerRig is a server with the owners owner and anna and the viewer
// bert.
type bearerRig struct {
	ts   *httptest.Server
	st   *store.Store
	anna store.User
	bert store.User
}

func newBearerRig(t *testing.T, with ...func(*Options)) bearerRig {
	t.Helper()
	opts := storeOptions(t, t.TempDir(), "secret")
	for _, f := range with {
		f(&opts)
	}
	r := startServer(t, quiet(), withOptions(opts))
	g := bearerRig{ts: r.ts, st: opts.Store}
	var err error
	if g.anna, err = g.st.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleOwner}, "", 0); err != nil {
		t.Fatal(err)
	}
	if g.bert, err = g.st.AddUser(t.Context(), store.User{Name: "bert", Role: store.RoleViewer}, "", 0); err != nil {
		t.Fatal(err)
	}
	return g
}

// bearer is a token of anna's a request presents, with what ends it.
type bearer struct {
	secret string
	end    func() error
}

// token is a new token of anna's of kind, a session or an API key.
func (g bearerRig) token(t *testing.T, kind string) (store.Token, string) {
	t.Helper()
	var end time.Time
	if kind == store.TokenSession {
		end = time.Now().Add(time.Hour)
	}
	tok, secret, err := g.st.AddToken(t.Context(), g.anna.ID, kind, "anna's", end)
	if err != nil {
		t.Fatal(err)
	}
	return tok, secret
}

// bearerEnds are the ways the token a request was let in with ends, each
// for another user's key where the way ends anna herself.
func bearerEnds() []struct {
	what, user string
	make       func(t *testing.T, g bearerRig) bearer
} {
	revoked := func(kind string) func(t *testing.T, g bearerRig) bearer {
		return func(t *testing.T, g bearerRig) bearer {
			tok, secret := g.token(t, kind)
			return bearer{secret, func() error { _, err := g.st.RevokeToken(t.Context(), tok.ID); return err }}
		}
	}
	return []struct {
		what, user string
		make       func(t *testing.T, g bearerRig) bearer
	}{
		{"a session revoked", "anna", revoked(store.TokenSession)},
		{"an API key revoked", "anna", revoked(store.TokenAPI)},
		{"an API key given a new secret", "anna", func(t *testing.T, g bearerRig) bearer {
			key, secret := g.token(t, store.TokenAPI)
			return bearer{secret, func() error { _, _, err := g.st.RekeyToken(t.Context(), key.ID, true, false); return err }}
		}},
		{"the sessions ended by a password set", "anna", func(t *testing.T, g bearerRig) bearer {
			_, secret := g.token(t, store.TokenSession)
			return bearer{secret, func() error { return g.st.RevokeSessions(t.Context(), g.anna.ID) }}
		}},
		{"a session past its end", "anna", func(t *testing.T, g bearerRig) bearer {
			tok, secret := g.token(t, store.TokenSession)
			return bearer{secret, func() error {
				return g.st.TouchToken(t.Context(), tok.ID, "127.0.0.1", time.Now().Add(-time.Minute), "")
			}}
		}},
		{"a key's session, the key revoked", "anna", func(t *testing.T, g bearerRig) bearer {
			key, _ := g.token(t, store.TokenAPI)
			_, secret, err := g.st.AddKeySession(t.Context(), key.ID, "a phone", time.Now().Add(time.Hour))
			if err != nil {
				t.Fatal(err)
			}
			return bearer{secret, func() error { _, err := g.st.RevokeToken(t.Context(), key.ID); return err }}
		}},
		{"its user removed", "bert", func(t *testing.T, g bearerRig) bearer {
			_, secret := g.token(t, store.TokenSession)
			return bearer{secret, func() error { return g.st.DeleteUser(t.Context(), "anna", 0) }}
		}},
	}
}

// A request for a key let in before its token ended makes none, and is
// refused as the same request would be now.
func TestNoKeyForAnEndedBearer(t *testing.T) {
	t.Parallel()
	made := func(t *testing.T, g bearerRig, user string) int {
		t.Helper()
		id := g.anna.ID
		if user == "bert" {
			id = g.bert.ID
		}
		tokens, err := g.st.Tokens(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, tok := range tokens {
			if tok.Label == "kept" {
				n++
			}
		}
		return n
	}
	for _, w := range bearerEnds() {
		t.Run(w.what, func(t *testing.T) {
			t.Parallel()
			g := newBearerRig(t)
			b := w.make(t, g)
			status, body := sendLate(t, g.ts, "POST", "/api/v1/users/"+w.user+"/tokens", b.secret, `{"label":"kept"}`, func() {
				if err := b.end(); err != nil {
					t.Error(err)
				}
			})
			if status != 401 || !strings.Contains(body, errBadToken.Error()) {
				t.Errorf("the key asked for: %d %s", status, body)
			}
			if n := made(t, g, w.user); n != 0 {
				t.Errorf("keys made: %d", n)
			}
		})
	}
	// The same request with a token that lives on makes the key.
	for _, kind := range []string{store.TokenSession, store.TokenAPI} {
		t.Run("a "+kind+" that lives", func(t *testing.T) {
			t.Parallel()
			g := newBearerRig(t)
			_, secret := g.token(t, kind)
			status, body := sendLate(t, g.ts, "POST", "/api/v1/users/anna/tokens", secret, `{"label":"kept"}`, func() {})
			if status != 201 || made(t, g, "anna") != 1 {
				t.Errorf("the key asked for: %d %s", status, body)
			}
		})
	}
}

// An approval let in before its token ended approves nothing: the
// integration would collect a key of it.
func TestNoApprovalForAnEndedBearer(t *testing.T) {
	t.Parallel()
	request := func(t *testing.T, g bearerRig) store.Integration {
		t.Helper()
		req, err := g.st.AddIntegrationRequest(t.Context(), store.IntegrationRequest{Kind: store.KindHomeAssistant, Name: "Casa Leone", InstanceID: haInstance}, "ABCDEF")
		if err != nil {
			t.Fatal(err)
		}
		return req
	}
	for _, w := range bearerEnds() {
		t.Run(w.what, func(t *testing.T) {
			t.Parallel()
			g := newBearerRig(t)
			b := w.make(t, g)
			req := request(t, g)
			status, body := sendLate(t, g.ts, "POST", "/api/v1/integrations/"+req.UUID+"/approve", b.secret, `{}`, func() {
				if err := b.end(); err != nil {
					t.Error(err)
				}
			})
			if status != 401 || !strings.Contains(body, errBadToken.Error()) {
				t.Errorf("the approval: %d %s", status, body)
			}
			if _, _, err := g.st.CollectIntegrationKey(t.Context(), req.UUID, "ABCDEF"); err != store.ErrRequestPending {
				t.Errorf("the key collected after it: %v", err)
			}
		})
	}
	t.Run("a session that lives", func(t *testing.T) {
		t.Parallel()
		g := newBearerRig(t)
		_, secret := g.token(t, store.TokenSession)
		req := request(t, g)
		if status, body := sendLate(t, g.ts, "POST", "/api/v1/integrations/"+req.UUID+"/approve", secret, `{}`, func() {}); status != 200 {
			t.Errorf("the approval: %d %s", status, body)
		}
	})
}
