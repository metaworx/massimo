// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// A restore onto a store that numbers the identities otherwise: the ties of
// the provider's addresses follow (restore.go; AP Mail v1.0, Block 6).

import (
	"context"
	"testing"
)

func TestMailRestoreKeepsTheProvidersAddresses(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := open(t, t.TempDir())
	// ben's address stands on an identity, ann's is the one before and
	// stands on hers
	ben, benID := providerAddress(t, b, "ben")
	ann, annID := providerAddress(t, b, "ann")
	verifyBy(t, b, ann.ID, "new@example.org", b.Now())
	from := backupDir(t, b)

	// a new box whose identities' ids are taken, or are another's in the
	// backup: ben's there is cal's here
	s := open(t, t.TempDir())
	cal := emailUser(t, s, "cal")
	mailIdentityOf(t, s, cal.ID)
	for i := range 2 {
		dee := emailUser(t, s, []string{"dee", "eve"}[i])
		mailIdentityOf(t, s, dee.ID)
	}
	if rep, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: from, TakeKey: true}); err != nil {
		t.Fatalf("restore: %v %+v", err, rep)
	}
	restored := func(name string) (UserEmail, int64) {
		t.Helper()
		u, ok, err := s.User(ctx, name)
		if err != nil || !ok {
			t.Fatal(name, ok, err)
		}
		return addressNow(t, s, u.ID), mailIdentityOf(t, s, u.ID)
	}
	e, id := restored("ben")
	if id == benID {
		t.Fatalf("the ids did not shift: %d", id)
	}
	if e.Verified() != ben.Name+"@example.org" || e.Identity != id {
		t.Errorf("ben: %+v, identity %d", e, id)
	}
	e, id = restored("ann")
	if id == annID {
		t.Fatalf("the ids did not shift: %d", id)
	}
	if e.Verified() != "new@example.org" || e.Old != "ann@example.org" || e.OldIdentity != id {
		t.Errorf("ann: %+v, identity %d", e, id)
	}
}

// An address whose identity is not in the backup is removed by the restore,
// not counted as the user's own.
func TestMailRestoreRemovesAnAddressWithoutItsIdentity(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := open(t, t.TempDir())
	_, id := providerAddress(t, b, "ben")
	if _, err := b.db.ExecContext(ctx, `DELETE FROM user_identities WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, b)
	s := open(t, t.TempDir())
	if rep, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: from, TakeKey: true}); err != nil {
		t.Fatalf("restore: %v %+v", err, rep)
	}
	u, ok, err := s.User(ctx, "ben")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if e := addressNow(t, s, u.ID); e.Email != "" || e.Identity != 0 || e.Old != "ben@example.org" {
		t.Errorf("after: %+v", e)
	}
}
