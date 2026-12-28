// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A password that another sets, and an account that is made an owner, change
// no sensitive mail setting for a day (mail_api.go asksItself; AP Mail v1.0,
// Block 11).

import "testing"

// refusedOwner sends a change of the mail server as the user id, signed in
// by name with a proof of its password, which is refused for the wait.
func (r *firstRig) refusedOwner(t *testing.T, name string, id int64) {
	t.Helper()
	got := r.call(t, "PUT", mailRoute, signedIn(t, r.st, name), `{"host":"other.example.org"}`, proofFor(t, r.s, id))
	if got.status != 403 || got.code != "mail_password_too_new" {
		t.Errorf("%s: %d %s, want 403 mail_password_too_new", name, got.status, got.text)
	}
	if m, _, err := r.st.Mail(t.Context()); err != nil || m.Host == "other.example.org" {
		t.Errorf("the settings: %+v %v", m, err)
	}
}

// An owner added with a password waits.
func TestMailWaitOfAnOwnerAddedWithAPassword(t *testing.T) {
	t.Parallel()
	r := startFirstPassword(t)
	r.ok(t, 201, "POST", "/api/v1/users", r.session, `{"name":"oda","role":"owner","password":"third placeholder 1"}`, "")
	u, ok, err := r.st.User(t.Context(), "oda")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	r.refusedOwner(t, "oda", u.ID)
}

// Another owner's password set by one waits, after a reset of its second
// factor too.
func TestMailWaitOfAPasswordAnotherSets(t *testing.T) {
	t.Parallel()
	for name, factor := range map[string]bool{"changed": false, "after a factor reset": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startFirstPassword(t)
			if factor {
				if _, err := r.st.SetFactor(t.Context(), r.olga.ID, secondSecret, 0); err != nil {
					t.Fatal(err)
				}
				r.ok(t, 200, "DELETE", "/api/v1/users/olga/second-factor", r.session, "", "")
			}
			r.ok(t, 200, "PUT", "/api/v1/users/olga", r.session, `{"password":"second placeholder 2"}`, "")
			r.refusedOwner(t, "olga", r.olga.ID)
		})
	}
}

// An account with an old password made an owner waits.
func TestMailWaitOfARoleRaisedToOwner(t *testing.T) {
	t.Parallel()
	r := startFirstPassword(t)
	r.ok(t, 200, "PUT", "/api/v1/users/ann", r.session, `{"role":"owner"}`, "")
	r.refusedOwner(t, "ann", r.ann.ID)
}
