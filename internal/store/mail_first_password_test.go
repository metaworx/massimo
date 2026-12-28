// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// When a user who had no password got one (migration 0320; AP Mail v1.0,
// Block 11), which the mail settings wait for.

import (
	"testing"
	"time"
)

// firstSet is s.PasswordFirstSetAt of the user id.
func firstSet(t *testing.T, s *Store, id int64) time.Time {
	t.Helper()
	at, err := s.PasswordFirstSetAt(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

// Every write that gives a user without a password one keeps the time of it;
// a change of the password leaves it, a removal too, and the next one given
// sets it anew. A user added with a password has none.
func TestMailFirstPasswordTime(t *testing.T) {
	t.Parallel()
	for name, give := range map[string]func(t *testing.T, s *Store, u User){
		"as typed": func(t *testing.T, s *Store, u User) {
			if err := s.SetPassword(t.Context(), u.Name, "a placeholder 1", 0); err != nil {
				t.Fatal(err)
			}
		},
		"as a record": func(t *testing.T, s *Store, u User) {
			if err := s.SetPasswordOpaque(t.Context(), u.Name, "a placeholder 1", 0); err != nil {
				t.Fatal(err)
			}
		},
		"at a sign-in with a one-time code": func(t *testing.T, s *Store, u User) {
			_, c, err := s.GivePasswordCode(t.Context(), u.ID, 0)
			if err != nil {
				t.Fatal(err)
			}
			p, err := s.TypedPassword(t.Context(), "a placeholder 1")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := finish(t, s, CodeSignIn{UserID: u.ID, Code: c.UUID, Password: &p}); err != nil {
				t.Fatal(err)
			}
		},
		"by a reset": func(t *testing.T, s *Store, u User) {
			p, err := s.TypedPassword(t.Context(), "a placeholder 1")
			if err != nil {
				t.Fatal(err)
			}
			tx, err := s.db.BeginTx(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			if _, err := s.ResetPasswordIn(t.Context(), tx, u.ID, p); err != nil {
				t.Fatal(err)
			}
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
		},
		"by a rename": func(t *testing.T, s *Store, u User) {
			// the new name, then the old one again, the password kept
			for _, names := range [][2]string{{u.Name, "renamed"}, {"renamed", u.Name}} {
				if _, err := s.RenameUser(t.Context(), names[0], names[1], "a placeholder 1", 0); err != nil {
					t.Fatal(err)
				}
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := open(t, t.TempDir())
			now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
			s.now = func() time.Time { return now }
			u, err := s.AddUser(t.Context(), User{Name: "kay", Role: RoleOwner}, "", 0)
			if err != nil {
				t.Fatal(err)
			}
			if at := firstSet(t, s, u.ID); !at.IsZero() {
				t.Fatalf("a user with no password: %v", at)
			}
			given := now
			give(t, s, u)
			if at := firstSet(t, s, u.ID); !at.Equal(given) {
				t.Fatalf("the first password: %v, want %v", at, given)
			}
			now = now.Add(time.Hour)
			if err := s.SetPassword(t.Context(), u.Name, "a placeholder 2", 0); err != nil {
				t.Fatal(err)
			}
			if err := s.SetPasswordOpaque(t.Context(), u.Name, "a placeholder 3", 0); err != nil {
				t.Fatal(err)
			}
			if at := firstSet(t, s, u.ID); !at.Equal(given) {
				t.Fatalf("after a change: %v, want %v", at, given)
			}
			now = now.Add(time.Hour)
			if err := s.SetPassword(t.Context(), u.Name, "", 0); err != nil {
				t.Fatal(err)
			}
			if at := firstSet(t, s, u.ID); !at.Equal(given) {
				t.Fatalf("after its removal: %v, want %v", at, given)
			}
			now = now.Add(time.Hour)
			give(t, s, u)
			if at := firstSet(t, s, u.ID); !at.Equal(now) {
				t.Fatalf("given again: %v, want %v", at, now)
			}
		})
	}
}

// A user added with its password, the first owner of a new server among
// them, never had none to get one after.
func TestMailFirstPasswordTimeOfAUserAddedWithOne(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	owner, err := s.AddFirstOwner(ctx, User{Name: "root"}, "a placeholder 1")
	if err != nil {
		t.Fatal(err)
	}
	ann := annUser(t, s)
	for _, u := range []User{owner, ann} {
		if err := s.SetPassword(ctx, u.Name, "a placeholder 2", 0); err != nil {
			t.Fatal(err)
		}
		if at := firstSet(t, s, u.ID); !at.IsZero() {
			t.Errorf("%s: %v", u.Name, at)
		}
	}
}

// The time travels with a backup, so that a restore does not end the wait.
func TestMailFirstPasswordTimeRestored(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	from := open(t, t.TempDir())
	u, err := from.AddUser(ctx, User{Name: "root", Role: RoleOwner}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := from.SetPassword(ctx, u.Name, "a placeholder 1", 0); err != nil {
		t.Fatal(err)
	}
	given := firstSet(t, from, u.ID)
	to := open(t, t.TempDir())
	if _, err := to.AddUser(ctx, User{Name: "here", Role: RoleOwner}, "", 0); err != nil {
		t.Fatal(err)
	}
	restoreScopes(t, to, backupDir(t, from), false, ScopeUsers)
	restored, ok, err := to.User(ctx, "root")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if at := firstSet(t, to, restored.ID); given.IsZero() || !at.Equal(given) {
		t.Errorf("restored %v, want %v", at, given)
	}
}
