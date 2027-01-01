// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// Migration 0203 adds users.password_changed_at, additively (AP UiCleanup
// v1.0, Block 1): a binary for 202 opens the file, the down part takes it
// back to the schema of 202 with every row kept, and this binary reads the
// date.
func TestPasswordChangedAtMigration(t *testing.T) {
	t.Parallel()
	const at = "2026-12-14T08:00:00.000Z"
	dir := additiveMigration(t, 202, 203, "0203_password_changed_at", func(ctx context.Context, db *sql.DB) {
		if _, err := db.ExecContext(ctx, `INSERT INTO users (uuid, name, password_hash, password_changed_at, role_id, created_at, updated_at) VALUES ('u', 'anna', 'x', ?, (SELECT id FROM roles WHERE key = 'operator'), ?, ?)`,
			at, at, at); err != nil {
			t.Fatal(err)
		}
	}, nil)
	s := open(t, dir)
	u, ok, err := s.User(t.Context(), "anna")
	if err != nil || !ok || formatTime(u.PasswordChangedAt) != at {
		t.Fatalf("%+v %v %v", u, ok, err)
	}
}

// users.password_changed_at for every path that writes a user (AP
// UiCleanup v1.0, Block 1; the plan's table "The password's date"): a
// password set stamps the moment of the set, one removed empties it, and
// neither the rehash of an old hash at a sign-in nor the move of a
// version-1 user to version 2 moves it. Each case has a store of its own,
// whose clock stands at made while the user is set up and at changed while
// the case's own write runs.
func TestPasswordChangedAt(t *testing.T) {
	t.Parallel()
	const first, second = "pw-first-001", "pw-second-002"
	made := time.Date(2026, 12, 14, 8, 0, 0, 0, time.UTC)
	changed := made.Add(48 * time.Hour)
	var none time.Time

	// must fails the test on a setup's error.
	must := func(t *testing.T, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	anna := User{Name: "anna", Role: RoleOperator}
	// hashed is anna with a password of version 1, opaqued with one of
	// version 2.
	hashed := func(t *testing.T, s *Store) {
		_, err := s.AddUser(t.Context(), anna, first, 0)
		must(t, err)
	}
	opaqued := func(t *testing.T, s *Store) {
		_, err := s.AddUserOpaque(t.Context(), anna, first, 0)
		must(t, err)
	}
	record := func(t *testing.T, s *Store, name, password string) []byte {
		return newTestClient(t).register(s, name, password)
	}
	// keys is anna with keys only.
	keys := func(t *testing.T, s *Store) {
		_, err := s.AddUser(t.Context(), anna, "", 0)
		must(t, err)
	}

	for name, c := range map[string]struct {
		before func(t *testing.T, s *Store)
		// do is the write of the case; it names the user whose date is
		// looked at, "anna" where it returns "".
		do   func(t *testing.T, s *Store) string
		want time.Time
	}{
		"a new user with a password": {do: func(t *testing.T, s *Store) string { hashed(t, s); return "" }, want: changed},
		"a new user with a record": {do: func(t *testing.T, s *Store) string {
			_, err := s.AddOpaqueUser(t.Context(), anna, record(t, s, "anna", first), OpaqueKSF, 0)
			must(t, err)
			return ""
		}, want: changed},
		"a new user with a record made here": {do: func(t *testing.T, s *Store) string { opaqued(t, s); return "" }, want: changed},
		"the first owner with a password": {do: func(t *testing.T, s *Store) string {
			_, err := s.AddFirstOwner(t.Context(), User{Name: "anna"}, first)
			must(t, err)
			return ""
		}, want: changed},
		"the first owner with a record": {do: func(t *testing.T, s *Store) string {
			_, err := s.AddFirstOpaqueOwner(t.Context(), User{Name: "anna"}, record(t, s, "anna", first), OpaqueKSF)
			must(t, err)
			return ""
		}, want: changed},
		"a user added on the command line": {do: func(t *testing.T, s *Store) string {
			_, _, err := s.AddCommandUser(t.Context(), anna, first, 0)
			must(t, err)
			return ""
		}, want: changed},

		"a new user with keys only": {do: func(t *testing.T, s *Store) string { keys(t, s); return "" }, want: none},
		"a new user with a one-time code": {do: func(t *testing.T, s *Store) string {
			_, _, _, err := s.AddCodeUser(t.Context(), anna, 0)
			must(t, err)
			return ""
		}, want: none},
		"a user with a code added on the command line": {do: func(t *testing.T, s *Store) string {
			_, _, _, _, err := s.AddCommandCodeUser(t.Context(), anna)
			must(t, err)
			return ""
		}, want: none},
		"the owner of the server's token": {do: func(t *testing.T, s *Store) string {
			_, err := s.Bootstrap(t.Context(), "secret-one")
			must(t, err)
			return BootstrapUser
		}, want: none},
		"a provider's user": {do: func(t *testing.T, s *Store) string {
			p, err := s.AddProvider(t.Context(), AuthProvider{Key: "cloud", Issuer: "https://cloud.example.com", ClientID: "massimo", Enabled: true}, 0)
			must(t, err)
			_, _, err = s.AddIdentityUser(t.Context(), anna, p.ID, "sub-anna", "")
			must(t, err)
			return ""
		}, want: none},
		"an integration's user": {do: func(t *testing.T, s *Store) string {
			req, err := s.AddIntegrationRequest(t.Context(), haRequest(instanceA), "K7Q2PX")
			must(t, err)
			i, err := s.ApproveIntegration(t.Context(), req.UUID, []string{"read"}, "", 0)
			must(t, err)
			return i.UUID + ":"
		}, want: none},

		"a password set": {before: keys, do: func(t *testing.T, s *Store) string {
			must(t, s.SetPassword(t.Context(), "anna", second, 0))
			return ""
		}, want: changed},
		"a password changed": {before: hashed, do: func(t *testing.T, s *Store) string {
			must(t, s.SetPassword(t.Context(), "anna", second, 0))
			return ""
		}, want: changed},
		"a record set": {before: opaqued, do: func(t *testing.T, s *Store) string {
			must(t, s.SetOpaqueRecord(t.Context(), "anna", record(t, s, "anna", second), OpaqueKSF, 0))
			return ""
		}, want: changed},
		"a password set on the command line": {before: hashed, do: func(t *testing.T, s *Store) string {
			must(t, s.SetPasswordOpaque(t.Context(), "anna", second, 0))
			return ""
		}, want: changed},
		"a password chosen at a one-time code's sign-in": {
			before: func(t *testing.T, s *Store) {
				_, _, _, err := s.AddCodeUser(t.Context(), anna, 0)
				must(t, err)
			},
			do: func(t *testing.T, s *Store) string {
				u, _, err := s.User(t.Context(), "anna")
				must(t, err)
				c, ok, err := s.SetupCodeOf(t.Context(), u.ID)
				if must(t, err); !ok {
					t.Fatal("no one-time code")
				}
				p, err := s.TypedPassword(t.Context(), second)
				must(t, err)
				_, err = finish(t, s, CodeSignIn{UserID: u.ID, Code: c.UUID, Password: &p, Passed: true})
				must(t, err)
				return ""
			}, want: changed},

		"a rename with a password": {before: hashed, do: func(t *testing.T, s *Store) string {
			_, err := s.RenameUser(t.Context(), "anna", "annette", second, 0)
			must(t, err)
			return "annette"
		}, want: changed},
		"a rename without one": {before: hashed, do: func(t *testing.T, s *Store) string {
			_, err := s.RenameUser(t.Context(), "anna", "annette", "", 0)
			must(t, err)
			return "annette"
		}, want: none},

		"a password removed": {before: opaqued, do: func(t *testing.T, s *Store) string {
			must(t, s.SetPassword(t.Context(), "anna", "", 0))
			return ""
		}, want: none},
		"keys only": {before: opaqued, do: func(t *testing.T, s *Store) string {
			_, err := s.SetKeyOnly(t.Context(), "anna", 0, nil)
			must(t, err)
			return ""
		}, want: none},
		"a one-time code in the password's place": {before: opaqued, do: func(t *testing.T, s *Store) string {
			u, _, err := s.User(t.Context(), "anna")
			must(t, err)
			_, _, err = s.GivePasswordCode(t.Context(), u.ID, 0)
			must(t, err)
			return ""
		}, want: none},

		"a stale hash made again at a sign-in": {
			before: func(t *testing.T, s *Store) {
				hashed(t, s)
				old, err := hashWith(first, 1, argonMemory, argonThreads)
				must(t, err)
				_, err = s.db.ExecContext(context.Background(), `UPDATE users SET password_hash = ? WHERE name = 'anna'`, old)
				must(t, err)
			},
			do: func(t *testing.T, s *Store) string {
				must(t, s.CheckPassword(t.Context(), "anna", first))
				var hash string
				must(t, s.db.QueryRowContext(t.Context(), `SELECT password_hash FROM users WHERE name = 'anna'`).Scan(&hash))
				if stale(hash) {
					t.Fatal("the stale hash was not made again")
				}
				return ""
			}, want: made},
		"the move to version 2 at a sign-in": {before: hashed, do: func(t *testing.T, s *Store) string {
			must(t, s.UpgradeOpaqueRecord(t.Context(), "anna", record(t, s, "anna", first), OpaqueKSF, 0))
			u, _, err := s.User(t.Context(), "anna")
			if must(t, err); u.AuthVersion != 2 {
				t.Fatalf("auth_version %d after the move", u.AuthVersion)
			}
			return ""
		}, want: made},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s := open(t, t.TempDir())
			now := made
			s.now = func() time.Time { return now }
			if c.before != nil {
				c.before(t, s)
			}
			now = changed
			who := c.do(t, s)
			if who == "" {
				who = "anna"
			}
			u, ok, err := s.User(t.Context(), who)
			if err != nil || !ok {
				t.Fatalf("%s: %v %v", who, ok, err)
			}
			if !u.PasswordChangedAt.Equal(c.want) {
				t.Errorf("password_changed_at %v, want %v", u.PasswordChangedAt, c.want)
			}
		})
	}
}
