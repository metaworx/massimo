// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Removing every password (AP IncidentTools v1.0, Block 4) over an
// invitation (AP Apartments v1.6, Blocks 15 and 18): its code is a one-time
// code, and ends with the others, the sign-in under way with it.

import "testing"

func TestRemovePasswordsEndsAnOpenInvitation(t *testing.T) {
	t.Parallel()
	r := newProviderRig(t)
	code := r.invite1(t, "anna", 201, nil).SetupCode
	byPassword := r.passwordStepWith(t, "anna", code)
	byProvider := r.passwordStepWith(t, "anna", code)
	confirm := r.held(t, byProvider, map[string]any{"sub": "a1"})
	if _, err := r.st.RemoveAllPasswords(t.Context()); err != nil {
		t.Fatal(err)
	}
	for what, a := range map[string]secondAnswer{
		"the step under way, a password": r.choose(t, byPassword, typed),
		"the step under way, a provider": r.link(t, byProvider, confirm),
		"the code again":                 r.loginWithCode(t, "anna", code),
	} {
		if a.status == 200 || a.Token != "" {
			t.Errorf("%s: let in: %d %s", what, a.status, a.text)
		}
	}
	if u := r.user(t, "anna"); u.HasPassword || !u.LastLoginAt.IsZero() || r.linked(t, "anna") != "" {
		t.Errorf("after: %+v, linked %q", u, r.linked(t, "anna"))
	}
	// the stays are no way in, and stay
	if n := r.staysOf(t, "anna"); n != 1 {
		t.Errorf("%d stays", n)
	}
}
