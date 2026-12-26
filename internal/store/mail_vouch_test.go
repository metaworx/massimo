// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Only the user's own live identity at a provider whose addresses count
// vouches (user_email.go, ProviderEmail; AP Mail v1.0, Block 6).

import "testing"

func TestMailProviderEmailTakesNothingUnvouched(t *testing.T) {
	t.Parallel()
	for what, spoil := range map[string]func(t *testing.T, s *Store, userID, identity int64) int64{
		"another user's identity": func(t *testing.T, s *Store, _, _ int64) int64 {
			return mailIdentityOf(t, s, emailUser(t, s, "ben").ID)
		},
		"a deleted identity": func(t *testing.T, s *Store, userID, identity int64) int64 {
			if err := s.DeleteIdentity(t.Context(), userID, identity); err != nil {
				t.Fatal(err)
			}
			return identity
		},
		"a provider whose addresses do not count": func(t *testing.T, s *Store, _, identity int64) int64 {
			if _, err := s.UpdateProvider(t.Context(), "idp", func(p *AuthProvider) error { p.EmailNotCounted = true; return nil }, 0); err != nil {
				t.Fatal(err)
			}
			return identity
		},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			s := open(t, t.TempDir())
			ann := annUser(t, s)
			identity := spoil(t, s, ann.ID, mailIdentityOf(t, s, ann.ID))
			ok, err := s.ProviderEmail(t.Context(), ann.ID, identity, "ann@example.org", s.Now())
			if ok || err != nil {
				t.Errorf("taken: %v %v", ok, err)
			}
			if e := addressNow(t, s, ann.ID); e.Email != "" {
				t.Errorf("%+v", e)
			}
		})
	}
}
