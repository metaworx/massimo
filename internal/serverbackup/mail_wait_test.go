// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

import (
	"context"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// The users of another box's backup wait for the sensitive mail settings
// from the restore; those of this box's own backup keep what it says (AP
// Mail v1.0, Block 11).
func TestRestoreMailWait(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	countsFrom := func(t *testing.T, c *Catalogue) time.Time {
		t.Helper()
		u, ok, err := c.Store.User(ctx, "olga")
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		at, err := c.Store.PasswordMailFrom(ctx, u.ID)
		if err != nil {
			t.Fatal(err)
		}
		return at
	}

	t.Run("another box", func(t *testing.T) {
		t.Parallel()
		_, path, key := oldBox(t)
		c := newRestoreSide(t).c
		before := time.Now()
		if _, err := c.Restore(ctx, RestoreOptions{File: path, Key: key, Scopes: []string{ScopeUsers}}); err != nil {
			t.Fatal(err)
		}
		if at := countsFrom(t, c); at.Before(before.Add(24*time.Hour-time.Second)) || at.After(time.Now().Add(24*time.Hour)) {
			t.Errorf("counts from %v, restored at %v", at, before)
		}
	})

	t.Run("this box", func(t *testing.T) {
		t.Parallel()
		c := newRestoreSide(t).c
		if _, err := c.Store.AddUser(ctx, store.User{Name: "olga", Role: store.RoleOwner}, "olga's secret", store.FromBox); err != nil {
			t.Fatal(err)
		}
		k, _ := GenerateKey(KindX25519)
		k.Recipient.Label = "safe"
		path, _ := write(t, c.Store, Inputs{}, k.Recipient)
		if _, err := c.Restore(ctx, RestoreOptions{File: path, Key: k.File(time.Now()), Scopes: []string{ScopeUsers}}); err != nil {
			t.Fatal(err)
		}
		if at := countsFrom(t, c); !at.IsZero() {
			t.Errorf("counts from %v, want at once", at)
		}
	})
}
