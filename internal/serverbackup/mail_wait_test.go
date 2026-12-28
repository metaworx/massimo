// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package serverbackup

import (
	"context"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// olgaCounts is from when olga's password counts for the sensitive mail
// settings on the box of c.
func olgaCounts(t *testing.T, c *Catalogue) time.Time {
	t.Helper()
	u, ok, err := c.Store.User(context.Background(), "olga")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	at, err := c.Store.PasswordMailFrom(context.Background(), u.ID)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

// waits fails unless olga waits a day from a time since before.
func waits(t *testing.T, what string, c *Catalogue, before time.Time) {
	t.Helper()
	if at := olgaCounts(t, c); at.Before(before.Add(24*time.Hour-time.Second)) || at.After(time.Now().Add(24*time.Hour)) {
		t.Errorf("%s: counts from %v, restored at %v", what, at, before)
	}
}

// inUse is a box to restore on that has had its way in.
func inUse(t *testing.T) restoreSide {
	t.Helper()
	side := newRestoreSide(t)
	if _, err := side.c.Store.AddUser(context.Background(), store.User{Name: "amy", Role: store.RoleOwner}, "amy's secret", store.FromBox); err != nil {
		t.Fatal(err)
	}
	return side
}

// The accounts a restore changes wait for the sensitive mail settings, and a
// second backup of the same maker, which the box's keys then verify, ends
// no wait (AP Mail v1.0, Block 11).
func TestRestoreMailWait(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	t.Run("two restores of another box's backups", func(t *testing.T) {
		t.Parallel()
		old, path, key := oldBox(t)
		side := inUse(t)
		before := time.Now()
		if _, err := side.c.Restore(ctx, RestoreOptions{File: path, Key: key, Scopes: []string{ScopeUsers}}); err != nil {
			t.Fatal(err)
		}
		waits(t, "the first restore", side.c, before)
		side.c.Store = reopenSide(t, side)

		// the maker's next backup, with a password it chooses
		if err := old.SetPassword(ctx, "olga", "the maker's password 1", store.FromBox); err != nil {
			t.Fatal(err)
		}
		k, _ := GenerateKey(KindX25519)
		k.Recipient.Label = "safe"
		second, _ := write(t, old, Inputs{KeyInBackups: true}, k.Recipient)
		before = time.Now()
		if _, err := side.c.Restore(ctx, RestoreOptions{File: second, Key: k.File(time.Now()), Scopes: []string{ScopeUsers}}); err != nil {
			t.Fatal(err)
		}
		waits(t, "the second restore", side.c, before)
	})

	// the command's restore on the box starts none; the same backup
	// restored as a route does starts one
	for name, onBox := range map[string]bool{"by the command on the box": true, "by a route": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			_, path, key := oldBox(t)
			side := inUse(t)
			before := time.Now()
			if _, err := side.c.Restore(ctx, RestoreOptions{File: path, Key: key, Scopes: []string{ScopeUsers}, OnBox: onBox}); err != nil {
				t.Fatal(err)
			}
			if !onBox {
				waits(t, name, side.c, before)
			} else if at := olgaCounts(t, side.c); !at.IsZero() {
				t.Errorf("counts from %v, want at once", at)
			}
		})
	}

	t.Run("this box's own, nothing changed", func(t *testing.T) {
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
		if at := olgaCounts(t, c); !at.IsZero() {
			t.Errorf("counts from %v, want at once", at)
		}
	})
}
