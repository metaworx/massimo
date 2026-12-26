// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// A removed address holds against the sign-in providers (user_email.go,
// UserEmail.Removed; AP Mail v1.0, Block 6).

import (
	"context"
	"slices"
	"testing"
	"time"
)

// addressNow is what the store holds of the user's address.
func addressNow(t *testing.T, s *Store, userID int64) UserEmail {
	t.Helper()
	e, ok, err := s.UserEmail(context.Background(), userID)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	return e
}

// setTo sets or, with "", removes the user's address.
func setTo(t *testing.T, s *Store, userID int64, address string) {
	t.Helper()
	if _, err := s.SetEmail(context.Background(), userID, address, s.Now(), 0); err != nil {
		t.Fatal(err)
	}
}

// vouch is a provider's sign-in of the user, and whether its address took
// effect, days later.
func vouch(t *testing.T, s *Store, userID int64, address string, days int) bool {
	t.Helper()
	took, err := s.ProviderEmail(context.Background(), userID, mailIdentityOf(t, s, userID), address, s.Now().Add(time.Duration(days)*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	return took
}

func TestMailRemovalHoldsAgainstProviders(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ann := annUser(t, s)

	// nothing to remove marks nothing: the first address is still filled
	setTo(t, s, ann.ID, "")
	if e := addressNow(t, s, ann.ID); e.Removed {
		t.Errorf("never set: %+v", e)
	}
	if !vouch(t, s, ann.ID, "one@example.org", 0) {
		t.Fatal("the first address is not filled")
	}

	// the confirmed one removed: kept for seven days, and nothing filled
	setTo(t, s, ann.ID, "")
	e := addressNow(t, s, ann.ID)
	if !e.Removed || e.Old != "one@example.org" || e.InEffect(s.Now()) != "" || !slices.Equal(e.Receives(s.Now()), []string{"one@example.org"}) {
		t.Errorf("removed: %+v", e)
	}
	for _, days := range []int{0, 8} {
		if vouch(t, s, ann.ID, "one@example.org", days) || vouch(t, s, ann.ID, "other@example.org", days) {
			t.Errorf("filled %d days after the removal: %+v", days, addressNow(t, s, ann.ID))
		}
	}
	setTo(t, s, ann.ID, "") // again: it stays
	if e := addressNow(t, s, ann.ID); !e.Removed || e.Verified() != "" || e.Pending != "" {
		t.Errorf("removed twice: %+v", e)
	}

	// set again, the pending one is enough: the provider verifies that one
	setTo(t, s, ann.ID, "one@example.org")
	if e := addressNow(t, s, ann.ID); e.Removed {
		t.Errorf("set again: %+v", e)
	}
	if vouch(t, s, ann.ID, "other@example.org", 8) || !vouch(t, s, ann.ID, "one@example.org", 8) {
		t.Errorf("after the set: %+v", addressNow(t, s, ann.ID))
	}

	// a waiting address dropped beside a confirmed one marks nothing
	setTo(t, s, ann.ID, "two@example.org")
	setTo(t, s, ann.ID, "one@example.org")
	if e := addressNow(t, s, ann.ID); e.Removed || e.Pending != "" {
		t.Errorf("the waiting one dropped: %+v", e)
	}
}

// The removal of a waiting address that was the only one is one too.
func TestMailRemovalOfAWaitingAddressHolds(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ann := annUser(t, s)
	setTo(t, s, ann.ID, "one@example.org")
	setTo(t, s, ann.ID, "")
	if e := addressNow(t, s, ann.ID); !e.Removed || vouch(t, s, ann.ID, "one@example.org", 0) {
		t.Errorf("a waiting one removed: %+v", e)
	}
	// a removed user keeps no mark
	if err := s.DeleteUser(context.Background(), "ann", 0); err != nil {
		t.Fatal(err)
	}
	var removed int
	if err := s.db.QueryRow(`SELECT email_removed FROM users WHERE id = ?`, ann.ID).Scan(&removed); err != nil || removed != 0 {
		t.Errorf("after the user's removal: %d %v", removed, err)
	}
}

// A restore brings a removal back with the user.
func TestRestoreBringsTheRemovedAddressMark(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	ctx := context.Background()
	bob, ok, err := b.s.User(ctx, "bob")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	setTo(t, b.s, bob.ID, "one@example.org")
	setTo(t, b.s, bob.ID, "")
	dir := backupDir(t, b.s)
	setTo(t, b.s, bob.ID, "two@example.org")
	if _, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir}); err != nil {
		t.Fatal(err)
	}
	if e := addressNow(t, b.s, bob.ID); !e.Removed || e.Pending != "" || vouch(t, b.s, bob.ID, "one@example.org", 0) {
		t.Errorf("restored: %+v", e)
	}
}

// A restore mails no release link: what was due is not any more.
func TestRestoreBringsNoReleaseDue(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	ctx := context.Background()
	bob, ok, err := b.s.User(ctx, "bob")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	verifyBy(t, b.s, bob.ID, "one@example.org", b.s.Now())
	verifyBy(t, b.s, bob.ID, "two@example.org", b.s.Now())
	if due, err := b.s.ReleaseDue(ctx); err != nil || len(due) != 1 {
		t.Fatalf("due: %v %v", due, err)
	}
	dir := backupDir(t, b.s)
	if _, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir}); err != nil {
		t.Fatal(err)
	}
	due, err := b.s.ReleaseDue(ctx)
	if e := addressNow(t, b.s, bob.ID); err != nil || len(due) != 0 || e.Old != "one@example.org" {
		t.Errorf("restored: %v %v %+v", due, err, e)
	}
}
