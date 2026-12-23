// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A change is judged on the row read and again where the row written is
// another: the second judging asks, outside the store's transaction, which
// holds the store's one connection.

import (
	"net/netip"
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// overtakenRig is a server that asks, whose owner has a password, with the
// write another makes between a change's judging and its write.
type overtakenRig struct {
	r     *rig
	st    *store.Store
	owner store.User
	m     *meanwhile
}

func newOvertakenRig(t *testing.T) overtakenRig {
	t.Helper()
	m := &meanwhile{}
	opts := askingOptions(t, t.TempDir(), "secret")
	opts.writeJudged = func() { m.run("") }
	r := startServer(t, quiet(), withOptions(opts))
	st := opts.Store
	if err := st.SetPassword(t.Context(), store.BootstrapUser, "placeholder-pass-0", 0); err != nil {
		t.Fatal(err)
	}
	owner, _, err := st.User(t.Context(), store.BootstrapUser)
	if err != nil {
		t.Fatal(err)
	}
	return overtakenRig{r: r, st: st, owner: owner, m: m}
}

// answered is askedWith for a request that could wait for the store it
// holds itself: without an answer in time the test fails, and the
// connections are closed, which ends the request.
func (o overtakenRig) answered(t *testing.T, method, path, bearer, body, proof string) (int, string) {
	t.Helper()
	type answer struct {
		status int
		text   string
		err    error
	}
	done := make(chan answer, 1)
	h := map[string]string{}
	if proof != "" {
		h[ProofHeader] = proof
	}
	ts := o.r.ts
	go func() {
		resp, text, err := testkit.TryRequest(ts.URL, method, path, bearer, body, testkit.WithHeaders(h))
		a := answer{text: text, err: err}
		if resp != nil {
			a.status = resp.StatusCode
		}
		done <- a
	}()
	select {
	case a := <-done:
		if a.err != nil {
			t.Fatal(a.err)
		}
		return a.status, answerCode(a.text)
	case <-time.After(testkit.Scale(5 * time.Second)):
		ts.CloseClientConnections()
		t.Fatalf("%s %s: no answer: the request waits for the store", method, path)
		return 0, ""
	}
}

// change writes a user as another would.
func (o overtakenRig) change(t *testing.T, name string, change func(*store.User)) {
	t.Helper()
	if _, err := o.st.UpdateUser(t.Context(), name, func(u *store.User) error { change(u); return nil }, 0); err != nil {
		t.Error(err)
	}
}

func (o overtakenRig) user(t *testing.T, name string) store.User {
	t.Helper()
	u, _, err := o.st.User(t.Context(), name)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func (o overtakenRig) add(t *testing.T, name, role string) {
	t.Helper()
	if _, err := o.st.AddUser(t.Context(), store.User{Name: name, Role: role}, "", 0); err != nil {
		t.Fatal(err)
	}
}

// overtakenProofs are a change sent without a proof of the password and
// with one.
var overtakenProofs = []struct {
	what  string
	proof bool
}{{"without a proof", false}, {"with a proof", true}}

func (o overtakenRig) proof(t *testing.T, with bool) string {
	t.Helper()
	if !with {
		return ""
	}
	return proofFor(t, o.r.s, o.owner.ID)
}

// A user disabled by another between the read and the write: enabling it
// again gives access, and is asked.
func TestOvertakenUserChangeAsks(t *testing.T) {
	t.Parallel()
	for _, w := range overtakenProofs {
		t.Run(w.what, func(t *testing.T) {
			t.Parallel()
			o := newOvertakenRig(t)
			o.add(t, "anna", store.RoleViewer)
			proof := o.proof(t, w.proof)
			o.m.set(func() { o.change(t, "anna", func(u *store.User) { u.Disabled = true }) })
			status, code := o.answered(t, "PUT", "/api/v1/users/anna", "secret", `{"disabled":false}`, proof)
			if w.proof {
				wantAsk(t, "the change", status, code, 200, "")
			} else {
				wantAsk(t, "the change", status, code, 403, "password_needed")
			}
			if u := o.user(t, "anna"); u.Disabled == w.proof {
				t.Errorf("disabled %v after it", u.Disabled)
			}
		})
	}
}

// A row that changes again while its change is judged anew is not written:
// nothing slips through on the judging of another row.
func TestTwiceOvertakenUserChangeIsRefused(t *testing.T) {
	t.Parallel()
	o := newOvertakenRig(t)
	o.add(t, "anna", store.RoleViewer)
	o.m.set(func() {
		o.change(t, "anna", func(u *store.User) { u.Disabled = true })
		o.m.set(func() { o.change(t, "anna", func(u *store.User) { u.ExpiresAt = time.Now().Add(time.Hour) }) })
	})
	status, code := o.answered(t, "PUT", "/api/v1/users/anna", "secret",
		`{"disabled":false,"display_name":"Anna A."}`, o.proof(t, true))
	wantAsk(t, "the change", status, code, 409, "")
	if u := o.user(t, "anna"); !u.Disabled || u.DisplayName == "Anna A." {
		t.Errorf("written all the same: disabled %v, %q", u.Disabled, u.DisplayName)
	}
}

// A key switched to manage users gives another a role unasked; where the
// row written asks for more, enabling a user disabled meanwhile, it is
// asked as any key is.
func TestOvertakenSwitchedKeyIsAsked(t *testing.T) {
	t.Parallel()
	o := newOvertakenRig(t)
	o.add(t, "anna", store.RoleViewer)
	_, key, err := o.st.AddKey(t.Context(), o.owner.ID, store.KeyOptions{Label: "manager",
		AllowedFrom: []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")}, ManagesUsers: true})
	if err != nil {
		t.Fatal(err)
	}
	o.m.set(func() { o.change(t, "anna", func(u *store.User) { u.Disabled = true }) })
	status, code := o.answered(t, "PUT", "/api/v1/users/anna", key, `{"role":"operator","disabled":false}`, "")
	wantAsk(t, "the change", status, code, 403, "password_needed")
	if u := o.user(t, "anna"); !u.Disabled || u.Role != store.RoleViewer {
		t.Errorf("written all the same: disabled %v, role %s", u.Disabled, u.Role)
	}
}

// The rank is judged on the row written too: a user given a role beyond
// the caller's meanwhile is not the caller's to disable.
func TestOvertakenRankIsJudged(t *testing.T) {
	t.Parallel()
	o := newOvertakenRig(t)
	if _, err := o.st.AddRole(t.Context(), store.Role{Key: "admin", Name: "Admin",
		Capabilities: append([]string{"users"}, roleSets[store.RoleOperator]...)}, 0); err != nil {
		t.Fatal(err)
	}
	admin := userToken(t, o.st, "ada", "admin")
	o.add(t, "anna", store.RoleViewer)
	o.m.set(func() { o.change(t, "anna", func(u *store.User) { u.Role = store.RoleManager }) })
	status, code := o.answered(t, "PUT", "/api/v1/users/anna", admin, `{"disabled":true}`, "")
	wantAsk(t, "the change", status, code, 403, "role_beyond_yours")
	if u := o.user(t, "anna"); u.Disabled {
		t.Error("written all the same")
	}
}

// A capability taken from a role by another between the read and the write:
// a change that would give it back adds it, and is asked.
func TestOvertakenRoleChangeAsks(t *testing.T) {
	t.Parallel()
	for _, w := range overtakenProofs {
		t.Run(w.what, func(t *testing.T) {
			t.Parallel()
			o := newOvertakenRig(t)
			if _, err := o.st.AddRole(t.Context(), store.Role{Key: "day", Name: "Day",
				Capabilities: []string{"read", "setpoint"}}, 0); err != nil {
				t.Fatal(err)
			}
			proof := o.proof(t, w.proof)
			o.m.set(func() {
				if _, err := o.st.UpdateRole(t.Context(), "day", func(ro *store.Role) error {
					ro.Capabilities = []string{"read"}
					return nil
				}, 0); err != nil {
					t.Error(err)
				}
			})
			status, code := o.answered(t, "PUT", "/api/v1/roles/day", "secret", `{"capabilities":["read","setpoint"]}`, proof)
			want := []string{"read"}
			if w.proof {
				wantAsk(t, "the change", status, code, 200, "")
				want = []string{"read", "setpoint"}
			} else {
				wantAsk(t, "the change", status, code, 403, "password_needed")
			}
			ro, _, err := o.st.Role(t.Context(), "day")
			if err != nil || !slices.Equal(ro.Capabilities, want) {
				t.Errorf("the role after it: %v %v, want %v", ro.Capabilities, err, want)
			}
		})
	}
}

// The same for an integration's maximum.
func TestOvertakenIntegrationChangeAsks(t *testing.T) {
	t.Parallel()
	for _, w := range overtakenProofs {
		t.Run(w.what, func(t *testing.T) {
			t.Parallel()
			o := newOvertakenRig(t)
			i, _ := registerHA(t, o.st, []string{"read", "setpoint"})
			proof := o.proof(t, w.proof)
			o.m.set(func() {
				if _, err := o.st.SetIntegration(t.Context(), i.UUID, func(i *store.Integration) error {
					i.MaxCaps = []string{"read"}
					return nil
				}, 0); err != nil {
					t.Error(err)
				}
			})
			status, code := o.answered(t, "PUT", "/api/v1/integrations/"+i.UUID, "secret", `{"max_caps":["read","setpoint"]}`, proof)
			want := 1
			if w.proof {
				wantAsk(t, "the change", status, code, 200, "")
				want = 2
			} else {
				wantAsk(t, "the change", status, code, 403, "password_needed")
			}
			now, _, err := o.st.IntegrationByUUID(t.Context(), i.UUID)
			if err != nil || len(now.MaxCaps) != want {
				t.Errorf("the maximum after it: %v %v", now.MaxCaps, err)
			}
		})
	}
}
