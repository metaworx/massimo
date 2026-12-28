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

// A time that is stored and cannot be read is an error, never none.
func TestMailFirstPasswordTimeUnreadable(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ann := annUser(t, s)
	for _, stored := range []string{"yesterday", ""} {
		if _, err := s.db.ExecContext(t.Context(), `UPDATE users SET password_first_set_at = ? WHERE id = ?`, stored, ann.ID); err != nil {
			t.Fatal(err)
		}
		if at, err := s.PasswordFirstSetAt(t.Context(), ann.ID); err == nil {
			t.Errorf("%q: %v and no error", stored, at)
		}
	}
}

// The upgrade of a record leaves the time, and a one-time code given in the
// place of a password makes the next one wait.
func TestMailFirstPasswordTimeUpgradeAndCode(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return now }
	ann := annUser(t, s)
	upgrade := func() {
		t.Helper()
		record, err := s.opaqueRecordFor(ctx, "ann", "ann's secret")
		if err != nil {
			t.Fatal(err)
		}
		if err := s.UpgradeOpaqueRecord(ctx, "ann", record, OpaqueKSF, 0); err != nil {
			t.Fatal(err)
		}
	}
	upgrade()
	if at := firstSet(t, s, ann.ID); !at.IsZero() {
		t.Fatalf("after an upgrade: %v", at)
	}
	now = now.Add(time.Hour)
	_, c, err := s.GivePasswordCode(ctx, ann.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.TypedPassword(ctx, "a placeholder 1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := finish(t, s, CodeSignIn{UserID: ann.ID, Code: c.UUID, Password: &p}); err != nil {
		t.Fatal(err)
	}
	if at := firstSet(t, s, ann.ID); !at.Equal(now) {
		t.Errorf("after a code: %v, want %v", at, now)
	}
}

// massimo new-key takes every password, so the next one given waits.
func TestMailFirstPasswordTimeAfterANewKey(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dir := t.TempDir()
	s := open(t, dir)
	ann := annUser(t, s)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := newKeyAt(t, dir, ""); err != nil {
		t.Fatal(err)
	}
	s = openFresh(t, dir)
	if err := s.SetPassword(ctx, "ann", "a placeholder 1", 0); err != nil {
		t.Fatal(err)
	}
	if at := firstSet(t, s, ann.ID); at.IsZero() {
		t.Error("no time after a new key")
	}
}

// A backup from before migration 0320, which has no column, restores, its
// users with no time.
func TestMailFirstPasswordTimeRestoredFromBefore(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	old, err := Open(t.TempDir(), Options{Logger: quiet(), migrations: migrationsUpTo(t, 319), readerVersion: 319})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.AddUser(ctx, User{Name: "root", Role: RoleOwner}, "a placeholder 1", 0); err != nil {
		t.Fatal(err)
	}
	dir := old.Dir()
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	// migrated as a server's restore migrates its copy of an older backup
	migrated := openFresh(t, dir)
	to := open(t, t.TempDir())
	if _, err := to.AddUser(ctx, User{Name: "here", Role: RoleOwner}, "", 0); err != nil {
		t.Fatal(err)
	}
	restoreScopes(t, to, backupDir(t, migrated), false, ScopeUsers)
	restored, ok, err := to.User(ctx, "root")
	if err != nil || !ok || !restored.HasPassword {
		t.Fatal(restored, ok, err)
	}
	if at := firstSet(t, to, restored.ID); !at.IsZero() {
		t.Errorf("restored: %v", at)
	}
}

// A restricted restore brings an account back without credentials, over a
// removed row of its own too: with no time.
func TestMailFirstPasswordTimeRestricted(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	if _, err := s.AddUser(ctx, User{Name: "root", Role: RoleOwner}, "", 0); err != nil {
		t.Fatal(err)
	}
	kay, err := s.AddUser(ctx, User{Name: "kay", Role: RoleViewer}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetPassword(ctx, "kay", "a placeholder 1", 0); err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, s)
	if err := s.DeleteUser(ctx, "kay", 0); err != nil {
		t.Fatal(err)
	}
	sel := RestoreSelection{Scopes: []string{ScopeUsers}, Source: from, Restricted: true, DryRun: true}
	rep, err := s.Restore(ctx, sel)
	if err != nil {
		t.Fatal(err)
	}
	sel.DryRun, sel.AccountsConfirm = false, rep.AccountsOnly.Hash
	if _, err := s.Restore(ctx, sel); err != nil {
		t.Fatal(err)
	}
	back, ok, err := s.User(ctx, "kay")
	if err != nil || !ok || back.ID != kay.ID || back.HasPassword {
		t.Fatal(back, ok, err)
	}
	if at := firstSet(t, s, back.ID); !at.IsZero() {
		t.Errorf("brought back: %v", at)
	}
}
