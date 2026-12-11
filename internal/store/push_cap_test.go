// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// A user keeps MaxPushSubscriptionsPerUser subscriptions: the next new
// endpoint is refused and nothing is written, the user's own known
// endpoint still updates, another user's known endpoint does not move
// to a full user, and another user is not counted. Rows of an ended
// session, which are never sent to, do not count.
func TestPushSubscriptionsAreCappedPerUser(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	l := newPushLink(t, s)
	bob, err := s.AddUser(ctx, User{Name: "bob", Role: RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	add := func(userID int64, tokenID int64, name string) error {
		_, _, err := s.AddPushSubscription(ctx, PushSubscription{UserID: userID, TokenID: tokenID, Endpoint: endpoint(name), P256dh: "k", Auth: "a"})
		return err
	}
	for i := range MaxPushSubscriptionsPerUser {
		if err := add(l.anna.ID, l.annaKey.ID, fmt.Sprintf("full%d", i)); err != nil {
			t.Fatalf("subscription %d: %v", i, err)
		}
	}
	if err := add(l.anna.ID, l.annaKey.ID, "one-too-many"); !errors.Is(err, ErrTooManyPushSubscriptions) {
		t.Fatalf("the next new endpoint: %v, want ErrTooManyPushSubscriptions", err)
	}
	if err := add(l.anna.ID, l.annaKey.ID, "full3"); err != nil {
		t.Errorf("a known endpoint of her own: %v", err)
	}
	if err := add(bob.ID, l.annaKey.ID, "bobs"); err != nil {
		t.Errorf("another user: %v", err)
	}
	// Bob's endpoint does not move to anna, who is full, and stays his.
	if err := add(l.anna.ID, l.annaKey.ID, "bobs"); !errors.Is(err, ErrTooManyPushSubscriptions) {
		t.Errorf("another user's endpoint moved to a full user: %v", err)
	}
	if got, err := s.PushSubscriptions(ctx, bob.ID); err != nil || len(got) != 1 {
		t.Errorf("bob's subscriptions: %d %v", len(got), err)
	}
	if got, err := s.PushSubscriptions(ctx, l.anna.ID); err != nil || len(got) != MaxPushSubscriptionsPerUser {
		t.Errorf("anna's subscriptions: %d %v", len(got), err)
	}
	// Her session ends without being revoked: its rows are not sent to,
	// and do not count against the cap.
	if _, err := s.db.ExecContext(ctx, `UPDATE tokens SET expires_at = ? WHERE id = ?`, formatTime(time.Now().Add(-time.Minute)), l.annaKey.ID); err != nil {
		t.Fatal(err)
	}
	next, _, err := s.AddToken(ctx, l.anna.ID, TokenAPI, "anna's tablet", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if err := add(l.anna.ID, next.ID, "after-the-end"); err != nil {
		t.Errorf("a new endpoint once the old rows' session ended: %v", err)
	}
	if err := add(l.anna.ID, next.ID, "bobs"); err != nil {
		t.Errorf("another user's endpoint moved to a user with room: %v", err)
	}
	// With the live token she is full again; an ended row of hers
	// re-posted from it is not an update but a revival, and counts.
	for i := 2; i < MaxPushSubscriptionsPerUser; i++ {
		if err := add(l.anna.ID, next.ID, fmt.Sprintf("live%d", i)); err != nil {
			t.Fatalf("live subscription %d: %v", i, err)
		}
	}
	if err := add(l.anna.ID, next.ID, "full0"); !errors.Is(err, ErrTooManyPushSubscriptions) {
		t.Errorf("an ended row revived past the cap: %v", err)
	}
	if err := add(l.anna.ID, next.ID, "live5"); err != nil {
		t.Errorf("a live row of her own: %v", err)
	}
}
