// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A request's body may come long after the request was let in: the
// caller is asked again once it has been read, so that one that may no
// longer do what it asks for does nothing.

import (
	"net/http"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// chunked sends a body without saying its length.
func chunked(r *http.Request) { r.ContentLength = -1 }

// thiefOwner is a new owner with a password of the sender's.
const thiefOwner = `{"name":"mallory","role":"owner","password":"thief-password-3"}`

// untouched checks that nothing of a refused request is written: no user
// mallory, bert a viewer without a password, no key of owner2.
func (g bearerRig) untouched(t *testing.T) {
	t.Helper()
	if _, ok, err := g.st.User(t.Context(), "mallory"); err != nil || ok {
		t.Errorf("mallory made: %v %v", ok, err)
	}
	bert, _, err := g.st.User(t.Context(), "bert")
	if err != nil || bert.Role != store.RoleViewer || bert.HasPassword {
		t.Errorf("bert after it: role %s, password %v, %v", bert.Role, bert.HasPassword, err)
	}
	other, _, err := g.st.User(t.Context(), "owner2")
	if err != nil {
		t.Fatal(err)
	}
	if keys, err := g.st.Tokens(t.Context(), other.ID); err != nil || len(keys) != 0 {
		t.Errorf("owner2's keys: %d %v", len(keys), err)
	}
}

// A caller revoked, disabled, past its end or demoted while its body is on
// the way is refused as it would be now.
func TestHeldBodyOfACallerThatMayNoLonger(t *testing.T) {
	t.Parallel()
	anna := func(t *testing.T, g bearerRig, change func(*store.User)) error {
		_, err := g.st.UpdateUser(t.Context(), "anna", func(u *store.User) error { change(u); return nil }, 0)
		return err
	}
	for _, w := range []struct {
		what   string
		status int
		end    func(t *testing.T, g bearerRig) error
	}{
		{"revoked", 401, func(t *testing.T, g bearerRig) error { return g.st.RevokeSessions(t.Context(), g.anna.ID) }},
		{"disabled", 403, func(t *testing.T, g bearerRig) error {
			return anna(t, g, func(u *store.User) { u.Disabled = true })
		}},
		{"past its end", 403, func(t *testing.T, g bearerRig) error {
			return anna(t, g, func(u *store.User) { u.ExpiresAt = time.Now().Add(-time.Hour) })
		}},
		{"demoted", 403, func(t *testing.T, g bearerRig) error {
			return anna(t, g, func(u *store.User) { u.Role = store.RoleViewer })
		}},
	} {
		for _, q := range []struct{ what, method, path, body string }{
			{"a new owner", "POST", "/api/v1/users", thiefOwner},
			{"another's password", "PUT", "/api/v1/users/bert", `{"password":"thief-password-3"}`},
			{"another's role", "PUT", "/api/v1/users/bert", `{"role":"owner"}`},
			{"another owner's key", "POST", "/api/v1/users/owner2/tokens", `{"label":"kept"}`},
		} {
			t.Run(w.what+", "+q.what, func(t *testing.T) {
				t.Parallel()
				g := newBearerRig(t)
				if _, err := g.st.AddUser(t.Context(), store.User{Name: "owner2", Role: store.RoleOwner}, "", 0); err != nil {
					t.Fatal(err)
				}
				_, secret := g.token(t, store.TokenSession)
				status, body := sendLate(t, g.ts, q.method, q.path, secret, q.body, func() {
					if err := w.end(t, g); err != nil {
						t.Error(err)
					}
				})
				if status != w.status {
					t.Errorf("the request: %d %s, want %d", status, body, w.status)
				}
				g.untouched(t)
			})
		}
	}
}

// The same for a body that says no length, for an empty one on a route
// that reads none, and for a route that writes no line of the audit.
func TestHeldBodyWithoutALengthOrAnAuditLine(t *testing.T) {
	t.Parallel()
	revoked := func(t *testing.T, g bearerRig) (string, func()) {
		tok, secret := g.token(t, store.TokenSession)
		return secret, func() {
			if _, err := g.st.RevokeToken(t.Context(), tok.ID); err != nil {
				t.Error(err)
			}
		}
	}
	t.Run("a chunked body", func(t *testing.T) {
		t.Parallel()
		g := newBearerRig(t)
		if _, err := g.st.AddUser(t.Context(), store.User{Name: "owner2", Role: store.RoleOwner}, "", 0); err != nil {
			t.Fatal(err)
		}
		secret, end := revoked(t, g)
		if status, body := sendLate(t, g.ts, "POST", "/api/v1/users", secret, thiefOwner, end, chunked); status != 401 {
			t.Errorf("the request: %d %s", status, body)
		}
		g.untouched(t)
	})
	t.Run("an empty chunked body", func(t *testing.T) {
		t.Parallel()
		g := newBearerRig(t)
		req, err := g.st.AddIntegrationRequest(t.Context(), store.IntegrationRequest{Kind: store.KindHomeAssistant, Name: "Casa Leone", InstanceID: haInstance}, "ABCDEF")
		if err != nil {
			t.Fatal(err)
		}
		secret, end := revoked(t, g)
		if status, body := sendLate(t, g.ts, "POST", "/api/v1/integrations/"+req.UUID+"/refuse", secret, "", end, chunked); status != 401 {
			t.Errorf("the refusal of a request: %d %s", status, body)
		}
		if i, _, err := g.st.IntegrationByUUID(t.Context(), req.UUID); err != nil || i.State != store.IntegrationPending {
			t.Errorf("the request after it: %s %v", i.State, err)
		}
	})
	t.Run("a route without a line", func(t *testing.T) {
		t.Parallel()
		g := newBearerRig(t)
		secret, end := revoked(t, g)
		if status, body := sendLate(t, g.ts, "POST", "/api/v1/users/bert/register", secret, `{"request":""}`, end); status != 401 {
			t.Errorf("the registration: %d %s", status, body)
		}
	})
}

// A request let in while the server asks for no key is asked for one once
// the first owner was made while its body was on the way.
func TestHeldBodyOfAnOpenServerThatNoLongerIs(t *testing.T) {
	t.Parallel()
	for _, q := range []struct{ what, method, path, body string }{
		{"the owner's key", "POST", "/api/v1/users/anna/tokens", `{"label":"kept"}`},
		{"the owner's password", "PUT", "/api/v1/users/anna", `{"password":"thief-password-3"}`},
	} {
		t.Run(q.what, func(t *testing.T) {
			t.Parallel()
			opts := storeOptions(t, t.TempDir(), "")
			r := startServer(t, quiet(), withOptions(opts))
			st := opts.Store
			status, body := sendLate(t, r.ts, q.method, q.path, "", q.body, func() {
				if _, err := st.AddUser(t.Context(), store.User{Name: "anna", Role: store.RoleOwner}, "", 0); err != nil {
					t.Error(err)
				}
			})
			if status != 401 {
				t.Errorf("the request: %d %s", status, body)
			}
			anna, _, err := st.User(t.Context(), "anna")
			if err != nil || anna.HasPassword {
				t.Errorf("anna's password set: %v %v", anna.HasPassword, err)
			}
			if keys, err := st.Tokens(t.Context(), anna.ID); err != nil || len(keys) != 0 {
				t.Errorf("anna's keys: %d %v", len(keys), err)
			}
		})
	}
}

// A caller demoted, while its body is on the way, to a role that still
// holds the route's capability is judged by the new one: the handler has
// the caller of the second admission.
func TestHeldBodyOfACallerDemotedWithinTheRoute(t *testing.T) {
	t.Parallel()
	g := newBearerRig(t)
	role := store.Role{Key: "admin", Name: "Admin", Capabilities: []string{"read", "users"}}
	if _, err := g.st.AddRole(t.Context(), role, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := g.st.AddUser(t.Context(), store.User{Name: "owner2", Role: store.RoleOwner}, "", 0); err != nil {
		t.Fatal(err)
	}
	_, secret := g.token(t, store.TokenSession)
	status, body := sendLate(t, g.ts, "POST", "/api/v1/users", secret, thiefOwner, func() {
		if _, err := g.st.UpdateUser(t.Context(), "anna", func(u *store.User) error { u.Role = role.Key; return nil }, 0); err != nil {
			t.Error(err)
		}
	})
	if status != 403 {
		t.Errorf("a new owner: %d %s", status, body)
	}
	if _, ok, err := g.st.User(t.Context(), "mallory"); err != nil || ok {
		t.Errorf("mallory made: %v %v", ok, err)
	}
}

// A server without a store asks again too: the one token changed while the
// body was on the way, the request sends nothing to the Cube.
func TestHeldBodyOfAChangedToken(t *testing.T) {
	t.Parallel()
	r := startServer(t, quiet(), withOptions(Options{Token: "secret"}))
	lines := cubewatch.Lines(r.fc)
	m := lines.Mark()
	status, body := sendLate(t, r.ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/0a010d/setpoint", "secret", `{"mode":"manual","temp":21.5}`, func() {
		if err := r.s.SetToken(t.Context(), "other"); err != nil {
			t.Error(err)
		}
	})
	if status != 401 {
		t.Errorf("the setpoint: %d %s", status, body)
	}
	if sent := lines.Since(m, cubewatch.Type('s')); len(sent) != 0 {
		t.Errorf("sent to the Cube: %v", sent)
	}
}

// The same for a server backup's upload, whose handler reads the body itself.
func TestHeldBodyOfAnUpload(t *testing.T) {
	t.Parallel()
	g := newBearerRig(t)
	tok, secret := g.token(t, store.TokenSession)
	status, body := sendLate(t, g.ts, "POST", "/api/v1/server-backups/upload", secret, "not a backup", func() {
		if _, err := g.st.RevokeToken(t.Context(), tok.ID); err != nil {
			t.Error(err)
		}
	})
	if status != 401 {
		t.Errorf("the upload: %d %s", status, body)
	}
}
