// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import "testing"

// The server's first way in (AP KeyLife v1.3, Block 9, D36-A): a store
// whose users have keys alone has none; a password or an account at a
// sign-in provider makes one, and so does a removed user's password; the
// first one found is latched in auth.way_in, which NoteWayIn writes too.
func TestWayIn(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	ever := func(s *Store) bool {
		t.Helper()
		on, err := s.WayInEver(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return on
	}
	latched := func(s *Store) bool {
		t.Helper()
		on, ok, err := s.SettingBool(ctx, WayInKey)
		return err == nil && ok && on
	}

	// keys alone, then an account at a provider
	s := open(t, t.TempDir())
	bert, err := s.AddUser(ctx, User{Name: "bert", Role: RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if ever(s) || latched(s) {
		t.Fatal("a way in with keys alone")
	}
	if _, err := s.AddProvider(ctx, AuthProvider{Key: "cloud", Issuer: "https://id.example.com", ClientID: "massimo-test", Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	if ever(s) {
		t.Fatal("a provider without an account is a way in")
	}
	if _, err := s.AddSubjectIdentity(ctx, bert.ID, "cloud", "sub-1", 0); err != nil {
		t.Fatal(err)
	}
	if !ever(s) || !latched(s) {
		t.Fatal("an account at a provider is no way in, or not latched")
	}

	// a password, kept after its user is removed
	s = open(t, t.TempDir())
	if _, err := s.AddUser(ctx, User{Name: "anna", Role: RoleOperator}, "placeholder-pass-1", 0); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteUser(ctx, "anna", 0); err != nil {
		t.Fatal(err)
	}
	if !ever(s) || !latched(s) {
		t.Fatal("a removed user's password is no way in")
	}

	// the latch alone
	s = open(t, t.TempDir())
	if err := s.NoteWayIn(ctx); err != nil {
		t.Fatal(err)
	}
	if !ever(s) {
		t.Fatal("the latch is not read")
	}
}
