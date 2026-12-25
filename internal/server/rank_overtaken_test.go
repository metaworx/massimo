// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A change of a user is judged by the rank rule on the row read and again
// where the row written is another: outside the store's transaction,
// which holds the store's one connection, since the rule reads the role
// it has not read yet from the store.

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// rankRig is a server with the user anna, whose writes another can
// overtake, and two callers who are no owners: admin, who manages users,
// and host, who manages guests.
type rankRig struct {
	ts    *httptest.Server
	st    *store.Store
	m     *meanwhile
	token map[string]string
}

func newRankRig(t *testing.T, annas string) rankRig {
	t.Helper()
	m := &meanwhile{}
	opts := storeOptions(t, t.TempDir(), "secret")
	opts.writeJudged = func() { m.run("") }
	r := startServer(t, quiet(), withOptions(opts))
	st := opts.Store
	g := rankRig{ts: r.ts, st: st, m: m, token: map[string]string{}}
	for key, caps := range map[string][]string{
		"admin": append([]string{"users"}, roleSets[store.RoleOperator]...),
		"host":  append([]string{"guests"}, roleSets[store.RoleGuest]...),
	} {
		if _, err := st.AddRole(t.Context(), store.Role{Key: key, Name: key, Capabilities: caps}, 0); err != nil {
			t.Fatal(err)
		}
		g.token[key] = userToken(t, st, "a-"+key, key)
	}
	if _, err := st.AddUser(t.Context(), store.User{Name: "anna", Role: annas}, "", 0); err != nil {
		t.Fatal(err)
	}
	return g
}

// promote writes anna's role as another would.
func (g rankRig) promote(t *testing.T, role string) {
	t.Helper()
	if _, err := g.st.UpdateUser(t.Context(), "anna", func(u *store.User) error { u.Role = role; return nil }, 0); err != nil {
		t.Error(err)
	}
}

// disable asks, as the caller, to disable anna and to rename her. The
// request could wait for the store it holds itself: without an answer in
// time it is given up, which ends it, and the test fails.
func (g rankRig) disable(t *testing.T, caller string) (int, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), testkit.Scale(5*time.Second))
	defer cancel()
	// Built by hand, not through testkit.Request: the request carries a deadline of its own.
	req, err := http.NewRequestWithContext(ctx, "PUT", g.ts.URL+"/api/v1/users/anna", strings.NewReader(`{"disabled":true,"display_name":"Anna A."}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+g.token[caller])
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("no answer: the request waits for the store")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(b)
}

// written checks what of the change is in anna's row, and her role.
func (g rankRig) written(t *testing.T, changed bool, role string) {
	t.Helper()
	u, _, err := g.st.User(t.Context(), "anna")
	if err != nil {
		t.Fatal(err)
	}
	if u.Disabled != changed || (u.DisplayName == "Anna A.") != changed || u.Role != role {
		t.Errorf("anna after it: disabled %v, %q, role %s; written %v, role %s wanted", u.Disabled, u.DisplayName, u.Role, changed, role)
	}
}

// A user given another role by another between the read and the write is
// judged by the new one: the change is refused where the role is beyond
// the caller's, and written where it is not.
func TestRankChangedBeforeTheWrite(t *testing.T) {
	t.Parallel()
	for _, w := range []struct {
		what, caller, from, to string
		status                 int
		says                   string
	}{
		{"beyond the caller's", "admin", store.RoleViewer, store.RoleManager, 403, "the role manager has capabilities yours lacks"},
		{"made an owner", "admin", store.RoleViewer, store.RoleOwner, 403, "only an owner changes an owner"},
		{"within the caller's", "admin", store.RoleViewer, store.RoleOperator, 200, ""},
		{"a guest no longer", "host", store.RoleGuest, store.RoleManager, 403, "the role manager has capabilities yours lacks"},
	} {
		t.Run(w.what, func(t *testing.T) {
			t.Parallel()
			g := newRankRig(t, w.from)
			g.m.set(func() { g.promote(t, w.to) })
			status, body := g.disable(t, w.caller)
			if status != w.status || !strings.Contains(body, w.says) {
				t.Errorf("the change: %d %s, want %d %q", status, body, w.status, w.says)
			}
			g.written(t, w.status == 200, w.to)
		})
	}
}

// A row that changes again while its change is judged anew is not
// written: nothing slips through on the judging of another row.
func TestRankChangedTwiceIsRefused(t *testing.T) {
	t.Parallel()
	g := newRankRig(t, store.RoleViewer)
	g.m.set(func() {
		g.promote(t, store.RoleOperator)
		g.m.set(func() { g.promote(t, store.RoleGuest) })
	})
	if status, body := g.disable(t, "admin"); status != 409 {
		t.Errorf("the change: %d %s, want 409", status, body)
	}
	g.written(t, false, store.RoleGuest)
}
