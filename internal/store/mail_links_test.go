// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The rows of the mailed links (mail_links.go; AP Mail v1.0, Block 5): what
// drops them and that no restore brings one back.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"
)

// linkOf makes a link of kind for the user and returns its hash.
func linkOf(t *testing.T, s *Store, kind string, userID int64) string {
	t.Helper()
	hash := LinkHash(kind + " token of " + t.Name() + time.Now().String())
	now := s.Now()
	if err := s.NewMailLink(context.Background(), hash, kind, userID, "user@example.org", now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	return hash
}

// linkKinds are the kinds of the user's links that the store holds.
func linkKindsOf(t *testing.T, s *Store, userID int64) string {
	t.Helper()
	var kinds sql.NullString
	if err := s.db.QueryRow(`SELECT group_concat(kind, ' ') FROM (SELECT kind FROM mail_links WHERE user_id = ? ORDER BY kind)`, userID).Scan(&kinds); err != nil {
		t.Fatal(err)
	}
	return kinds.String
}

// A newer link of a kind replaces the older one of the same user alone; a
// removed or disabled user gets none.
func TestNewMailLinkReplaces(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	ann, err := s.AddUser(ctx, User{Name: "ann", Role: "viewer"}, "ann's secret", 0)
	if err != nil {
		t.Fatal(err)
	}
	bob, err := s.AddUser(ctx, User{Name: "bob", Role: "viewer"}, "bob's secret", 0)
	if err != nil {
		t.Fatal(err)
	}
	first := linkOf(t, s, LinkReset, ann.ID)
	linkOf(t, s, LinkVerify, ann.ID)
	linkOf(t, s, LinkReset, bob.ID)
	second := linkOf(t, s, LinkReset, ann.ID)
	if got := linkKindsOf(t, s, ann.ID); got != "reset verify" {
		t.Errorf("ann's links: %s", got)
	}
	if got := linkKindsOf(t, s, bob.ID); got != "reset" {
		t.Errorf("bob's links: %s", got)
	}
	for hash, want := range map[string]bool{first: false, second: true} {
		if _, ok, err := s.MailLink(ctx, hash, s.Now()); err != nil || ok != want {
			t.Errorf("link %s: %v %v, want %v", hash[:8], ok, err, want)
		}
	}
	if _, err := s.UpdateUser(ctx, "bob", func(u *User) error { u.Disabled = true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	if err := s.NewMailLink(ctx, LinkHash("x"), LinkReset, bob.ID, "", s.Now().Add(time.Hour), s.Now()); !errors.Is(err, ErrNoUser) {
		t.Errorf("a disabled user's link: %v", err)
	}
}

// What ends a link, each in the transaction of the change: a removal and a
// disabling every link, a password, a one-time code, a factor reset, a role
// change and a rename the reset links.
func TestMailLinksDropped(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	all := "invite reset verify"
	kept := "invite verify"
	for _, c := range []struct {
		name string
		do   func(t *testing.T, s *Store, u User) error
		want string
	}{
		{"removed", func(t *testing.T, s *Store, u User) error { return s.DeleteUser(ctx, u.Name, 0) }, ""},
		{"disabled", func(t *testing.T, s *Store, u User) error {
			_, err := s.UpdateUser(ctx, u.Name, func(u *User) error { u.Disabled = true; return nil }, 0)
			return err
		}, ""},
		{"display name", func(t *testing.T, s *Store, u User) error {
			_, err := s.UpdateUser(ctx, u.Name, func(u *User) error { u.DisplayName = "Ann"; return nil }, 0)
			return err
		}, all},
		{"role", func(t *testing.T, s *Store, u User) error {
			_, err := s.UpdateUser(ctx, u.Name, func(u *User) error { u.Role = "operator"; return nil }, 0)
			return err
		}, kept},
		{"password set", func(t *testing.T, s *Store, u User) error { return s.SetPassword(ctx, u.Name, "another secret", 0) }, kept},
		{"password removed", func(t *testing.T, s *Store, u User) error { return s.SetPassword(ctx, u.Name, "", 0) }, kept},
		{"a one-time code", func(t *testing.T, s *Store, u User) error { _, _, err := s.GivePasswordCode(ctx, u.ID, 0); return err }, kept},
		{"a factor reset", func(t *testing.T, s *Store, u User) error {
			if _, err := s.db.ExecContext(ctx, `INSERT INTO recovery_codes (user_id, mac) VALUES (?, 'x')`, u.ID); err != nil {
				return err
			}
			if _, err := s.db.ExecContext(ctx, `INSERT INTO user_factors (uuid, user_id, kind, secret, recovery_key, created_at) VALUES ('x', ?, 'totp', 'x', 'x', ?)`, u.ID, s.nowText()); err != nil {
				return err
			}
			_, _, err := s.ResetFactor(ctx, u.ID)
			return err
		}, kept},
		{"keys only", func(t *testing.T, s *Store, u User) error {
			_, err := s.SetKeyOnly(ctx, u.Name, 0, nil)
			return err
		}, kept},
		{"renamed", func(t *testing.T, s *Store, u User) error {
			_, err := s.RenameUser(ctx, u.Name, "anne", "anne's secret", 0)
			return err
		}, kept},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			s := open(t, t.TempDir())
			u, err := s.AddUser(ctx, User{Name: "ann", Role: "viewer"}, "ann's secret", 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, kind := range []string{LinkInvite, LinkReset, LinkVerify} {
				linkOf(t, s, kind, u.ID)
			}
			if err := c.do(t, s, u); err != nil {
				t.Fatal(err)
			}
			if got := linkKindsOf(t, s, u.ID); got != c.want {
				t.Errorf("links left %q, want %q", got, c.want)
			}
		})
	}
}

// A reset link is bound to the password it was made for, whatever changed it.
func TestResetLinkFollowsPassword(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	u, err := s.AddUser(ctx, User{Name: "ann", Role: "viewer"}, "ann's secret", 0)
	if err != nil {
		t.Fatal(err)
	}
	reset, verify := linkOf(t, s, LinkReset, u.ID), linkOf(t, s, LinkVerify, u.ID)
	if _, err := s.db.ExecContext(ctx, `UPDATE users SET password_changed_at = '2001-01-01T00:00:00Z' WHERE id = ?`, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := s.MailLink(ctx, reset, s.Now()); err != nil || ok {
		t.Errorf("the reset link: %v %v", ok, err)
	}
	if _, ok, err := s.MailLink(ctx, verify, s.Now()); err != nil || !ok {
		t.Errorf("the verify link: %v %v", ok, err)
	}
}

// No restore makes a link: a backup's links are not restored, and a restore
// of the users drops those of the store, a used one's account among them.
func TestRestoreBringsNoLink(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newRestoreBox(t)
	bob, ok, err := b.s.User(ctx, "bob")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	used := linkOf(t, b.s, LinkVerify, bob.ID)
	held := linkOf(t, b.s, LinkInvite, bob.ID)
	dir := backupDir(t, b.s) // holds both
	if _, ok, err := b.s.RedeemMailLink(ctx, used, LinkVerify, b.s.Now(), nil); err != nil || !ok {
		t.Fatal(ok, err)
	}
	other := open(t, t.TempDir())
	if _, err := other.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir, SourceKey: b.s.IdentityKeyBytes()}); err != nil {
		t.Fatal(err)
	}
	for name, s := range map[string]*Store{"the other box": other, "the box itself": b.s} {
		if s == b.s {
			if _, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir}); err != nil {
				t.Fatal(err)
			}
		}
		for _, hash := range []string{used, held} {
			if _, ok, err := s.MailLink(ctx, hash, s.Now()); err != nil || ok {
				t.Errorf("%s: a link after the restore: %v %v", name, ok, err)
			}
		}
		var n int
		if err := s.db.QueryRow(`SELECT count(*) FROM mail_links`).Scan(&n); err != nil || n != 0 {
			t.Errorf("%s: %d rows, %v", name, n, err)
		}
	}
}

// Expired rows go with the prune.
func TestPruneMailLinks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	u, err := s.AddUser(ctx, User{Name: "ann", Role: "viewer"}, "ann's secret", 0)
	if err != nil {
		t.Fatal(err)
	}
	linkOf(t, s, LinkReset, u.ID)
	if err := s.PruneMailLinks(ctx, s.Now()); err != nil {
		t.Fatal(err)
	}
	if got := linkKindsOf(t, s, u.ID); got != "reset" {
		t.Errorf("a live link pruned: %q", got)
	}
	if err := s.PruneMailLinks(ctx, s.Now().Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if got := linkKindsOf(t, s, u.ID); got != "" {
		t.Errorf("an expired link left: %q", got)
	}
}
