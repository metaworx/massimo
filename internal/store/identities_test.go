// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import "testing"

// HasIdentity tells a user with an account at a provider from one without,
// and does not count one that was deleted.
func TestHasIdentity(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	anna, err := s.AddUser(ctx, User{Name: "anna", Role: RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	bert, err := s.AddUser(ctx, User{Name: "bert", Role: RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.AddProvider(ctx, AuthProvider{Key: "cloud", Issuer: "https://cloud.example.com", ClientID: "massimo", Enabled: true}, 0)
	if err != nil {
		t.Fatal(err)
	}
	i, err := s.LinkIdentity(ctx, anna.ID, p.ID, "sub-anna", IdentityDetails{})
	if err != nil {
		t.Fatal(err)
	}
	has := func(what string, id int64, want bool) {
		t.Helper()
		if got, err := s.HasIdentity(ctx, id); err != nil || got != want {
			t.Errorf("%s: %v %v, want %v", what, got, err, want)
		}
	}
	has("a user with an account", anna.ID, true)
	has("a user without", bert.ID, false)
	if err := s.DeleteIdentity(ctx, anna.ID, i.ID); err != nil {
		t.Fatal(err)
	}
	has("the account deleted", anna.ID, false)
}
