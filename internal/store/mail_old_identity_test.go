// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// An address a provider verified keeps its identity as the address before,
// and goes with it there too (user_email_identity.go; AP Mail v1.0,
// Block 6).

import (
	"slices"
	"testing"
)

// The three ways a provider's address outlived its identity as the address
// before: removed by its user, with the provider's e-mail counting no more,
// and replaced by an address a link verified.
func TestMailOldAddressGoesWithItsIdentity(t *testing.T) {
	t.Parallel()
	const x, a = "x@example.org", "a@example.org"
	for what, c := range map[string]struct {
		leaves func(t *testing.T, s *Store, userID int64)
		gone   func(t *testing.T, s *Store, userID, identity int64)
		stays  string // the address in effect afterwards
	}{
		"removed, then unlinked": {
			leaves: func(t *testing.T, s *Store, userID int64) { setTo(t, s, userID, "") },
			gone: func(t *testing.T, s *Store, userID, identity int64) {
				if err := s.DeleteIdentity(t.Context(), userID, identity, AddressRemove); err != nil {
					t.Fatal(err)
				}
			},
		},
		"removed, then not counting": {
			leaves: func(t *testing.T, s *Store, userID int64) { setTo(t, s, userID, "") },
			gone: func(t *testing.T, s *Store, userID, identity int64) {
				if _, err := s.UpdateProvider(t.Context(), "idp", func(p *AuthProvider) error { p.EmailNotCounted = true; return nil }, 0, AddressRemove); err != nil {
					t.Fatal(err)
				}
			},
		},
		"replaced, then the provider removed": {
			leaves: func(t *testing.T, s *Store, userID int64) { verifyBy(t, s, userID, a, s.Now()) },
			gone: func(t *testing.T, s *Store, userID, identity int64) {
				if err := s.DeleteProvider(t.Context(), "idp", 0, AddressRemove); err != nil {
					t.Fatal(err)
				}
			},
			stays: a,
		},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			s := open(t, t.TempDir())
			id := annUser(t, s).ID
			if !vouch(t, s, id, x, 0) {
				t.Fatal("not taken")
			}
			identity := mailIdentityOf(t, s, id)
			c.leaves(t, s, id)
			before := addressNow(t, s, id)
			if before.Old != x || before.OldIdentity != identity {
				t.Fatalf("before: %+v", before)
			}
			if err := s.NewMailLink(t.Context(), "h", LinkRelease, id, x, before.OldUntil, s.Now()); err != nil {
				t.Fatal(err)
			}
			c.gone(t, s, id, identity)
			e := addressNow(t, s, id)
			if e.Old != "" || !e.OldUntil.IsZero() || e.OldIdentity != 0 || e.ReleaseDue || e.Verified() != c.stays || slices.Contains(e.Receives(s.Now()), x) {
				t.Errorf("after: %+v", e)
			}
			var links int
			if err := s.db.QueryRowContext(t.Context(), `SELECT count(*) FROM mail_links WHERE kind = ?`, LinkRelease).Scan(&links); err != nil || links != 0 {
				t.Errorf("release links: %d %v", links, err)
			}
		})
	}
}

// Kept, or met by the server's sweep where nobody is asked, the address
// before keeps its time and is the user's own.
func TestMailOldAddressKeptKeepsItsTime(t *testing.T) {
	t.Parallel()
	const x = "x@example.org"
	for what, gone := range map[string]func(t *testing.T, s *Store, userID, identity int64) error{
		"kept": func(t *testing.T, s *Store, userID, identity int64) error {
			return s.DeleteIdentity(t.Context(), userID, identity, AddressKeep)
		},
		"swept": func(t *testing.T, s *Store, _, identity int64) error {
			// as an older binary unlinks: the row alone
			if _, err := s.db.ExecContext(t.Context(), `UPDATE user_identities SET deleted_at = ? WHERE id = ?`, s.nowText(), identity); err != nil {
				return err
			}
			return s.DropUnvouched(t.Context())
		},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			s := open(t, t.TempDir())
			id := annUser(t, s).ID
			if !vouch(t, s, id, x, 0) {
				t.Fatal("not taken")
			}
			identity := mailIdentityOf(t, s, id)
			setTo(t, s, id, "")
			before := addressNow(t, s, id)
			if err := gone(t, s, id, identity); err != nil {
				t.Fatal(err)
			}
			e := addressNow(t, s, id)
			if e.Old != x || e.OldIdentity != 0 || !e.OldUntil.Equal(before.OldUntil) || !e.ChangedSince().Equal(before.ChangedSince()) {
				t.Errorf("after: %+v, before %+v", e, before)
			}
		})
	}
}
