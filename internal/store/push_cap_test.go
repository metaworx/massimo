// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

// A user keeps MaxPushSubscriptionsPerUser subscriptions: the next new
// endpoint is refused and nothing is written, a known endpoint still
// updates, and another user is not counted.
func TestPushSubscriptionsAreCappedPerUser(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	l := newPushLink(t, s)
	bob, err := s.AddUser(ctx, User{Name: "bob", Role: RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	add := func(userID int64, name string) error {
		_, _, err := s.AddPushSubscription(ctx, PushSubscription{UserID: userID, TokenID: l.annaKey.ID, Endpoint: endpoint(name), P256dh: "k", Auth: "a"})
		return err
	}
	for i := range MaxPushSubscriptionsPerUser {
		if err := add(l.anna.ID, fmt.Sprintf("full%d", i)); err != nil {
			t.Fatalf("subscription %d: %v", i, err)
		}
	}
	if err := add(l.anna.ID, "one-too-many"); !errors.Is(err, ErrTooManyPushSubscriptions) {
		t.Fatalf("the next new endpoint: %v, want ErrTooManyPushSubscriptions", err)
	}
	if err := add(l.anna.ID, "full3"); err != nil {
		t.Errorf("a known endpoint: %v", err)
	}
	if err := add(bob.ID, "bobs"); err != nil {
		t.Errorf("another user: %v", err)
	}
	if got, err := s.PushSubscriptions(ctx, l.anna.ID); err != nil || len(got) != MaxPushSubscriptionsPerUser {
		t.Errorf("anna's subscriptions: %d %v", len(got), err)
	}
}
