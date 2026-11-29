// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"
)

// A subscription is kept per endpoint: the same endpoint again updates
// its row, which then belongs to whoever subscribed last; each user
// lists and removes only their own.
func TestPushSubscriptions(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	clock := time.Date(2026, 11, 9, 6, 0, 0, 0, time.UTC)
	s, err := Open(copied(t), Options{Logger: quiet(), Now: func() time.Time { return clock }})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	anna, _ := s.AddUser(ctx, User{Name: "anna", Role: RoleOperator}, "pw", 0)
	bob, _ := s.AddUser(ctx, User{Name: "bob", Role: RoleViewer}, "pw", 0)
	annaTok, _, _ := s.AddToken(ctx, anna.ID, TokenSession, "phone", clock.Add(24*time.Hour))
	bobTok, _, _ := s.AddToken(ctx, bob.ID, TokenSession, "laptop", clock.Add(24*time.Hour))

	sub := PushSubscription{UserID: anna.ID, TokenID: annaTok.ID, Endpoint: "https://push.example.net/a", P256dh: "key-a", Auth: "auth-a", Label: "Firefox"}
	p, created, err := s.AddPushSubscription(ctx, sub)
	if err != nil || !created || p.ID == 0 || p.UUID == "" || p.UserID != anna.ID || p.Label != "Firefox" || !p.CreatedAt.Equal(clock) || !p.LastOKAt.IsZero() {
		t.Fatalf("added %+v %v %v", p, created, err)
	}
	if err := s.NotePushResult(ctx, p.ID, false); err != nil {
		t.Fatal(err)
	}
	if err := s.NotePushResult(ctx, p.ID, false); err != nil {
		t.Fatal(err)
	}
	if got, _, _ := s.PushSubscription(ctx, p.ID); got.Failures != 2 {
		t.Fatalf("failures %d", got.Failures)
	}
	clock = clock.Add(time.Minute)
	if err := s.NotePushResult(ctx, p.ID, true); err != nil {
		t.Fatal(err)
	}
	if got, _, _ := s.PushSubscription(ctx, p.ID); got.Failures != 0 || !got.LastOKAt.Equal(clock) {
		t.Fatalf("after a delivery %+v", got)
	}

	// The same endpoint from Bob: his now, the keys new, the record clear.
	again, created, err := s.AddPushSubscription(ctx, PushSubscription{UserID: bob.ID, TokenID: bobTok.ID, Endpoint: sub.Endpoint, P256dh: "key-b", Auth: "auth-b", Label: "Chrome"})
	if err != nil || created || again.ID != p.ID || again.UserID != bob.ID || again.TokenID != bobTok.ID || again.P256dh != "key-b" || again.Label != "Chrome" || !again.LastOKAt.IsZero() {
		t.Fatalf("again %+v %v %v", again, created, err)
	}
	if list, _ := s.PushSubscriptions(ctx, anna.ID); len(list) != 0 {
		t.Fatalf("Anna's after Bob's: %+v", list)
	}
	if err := s.DeletePushSubscription(ctx, anna.ID, 0, p.ID); !errors.Is(err, ErrNoPushSubscription) {
		t.Fatalf("Anna removed Bob's: %v", err)
	}
	if err := s.DeletePushSubscription(ctx, bob.ID, 0, p.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.PushSubscriptions(ctx, 0); len(list) != 0 {
		t.Fatalf("after the removal: %+v", list)
	}
}

// A subscription of one's own is removed by the session or key that
// made it and by the other token of its key's line, the key a session
// was made from or the session made from a key, one that has ended
// among them, one at a time; not one of the user's other keys or
// sessions, nor another user's made with the same key, as a call
// through an integration makes one for the user it acts as (AP
// SubscriptionRemoval, D1-A).
func TestDeleteOwnPushSubscription(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, err := Open(copied(t), Options{Logger: quiet()})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	anna, _ := s.AddUser(ctx, User{Name: "anna", Role: RoleViewer}, "pw", 0)
	bob, _ := s.AddUser(ctx, User{Name: "bob", Role: RoleViewer}, "pw", 0)
	end := time.Now().Add(time.Hour)
	key, _, err := s.AddToken(ctx, anna.ID, TokenAPI, "phone", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	session, _, err := s.AddKeySession(ctx, key.ID, "phone", end)
	if err != nil {
		t.Fatal(err)
	}
	second, _, _ := s.AddToken(ctx, anna.ID, TokenAPI, "laptop", time.Time{})
	signIn, _, _ := s.AddToken(ctx, anna.ID, TokenSession, "browser", end)
	tablet, _, _ := s.AddToken(ctx, anna.ID, TokenAPI, "tablet", time.Time{})
	ended, _, err := s.AddKeySession(ctx, tablet.ID, "tablet", time.Now().Add(-time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	add := func(userID, tokenID int64) int64 {
		t.Helper()
		n++
		p, _, err := s.AddPushSubscription(ctx, PushSubscription{UserID: userID, TokenID: tokenID, Endpoint: fmt.Sprintf("https://push.example.net/%d", n), P256dh: "k", Auth: "a"})
		if err != nil {
			t.Fatal(err)
		}
		return p.ID
	}
	byKey, byKeyToo := add(anna.ID, key.ID), add(anna.ID, key.ID)
	bySession, bySessionToo := add(anna.ID, session.ID), add(anna.ID, session.ID)
	bySecond, bySignIn, bobsByKey := add(anna.ID, second.ID), add(anna.ID, signIn.ID), add(bob.ID, key.ID)
	byEnded := add(anna.ID, ended.ID)
	if live, _ := s.PushSubscriptions(ctx, 0); slices.ContainsFunc(live, func(p PushSubscription) bool { return p.ID == byEnded }) {
		t.Fatal("the ended session's subscription is sent to")
	}
	// left counts every row, those not sent to among them.
	left := func() int {
		t.Helper()
		n := 0
		for _, u := range []int64{anna.ID, bob.ID} {
			list, err := s.PushSubscriptions(ctx, u)
			if err != nil {
				t.Fatal(err)
			}
			n += len(list)
		}
		return n
	}
	type removal struct {
		what            string
		user, token, id int64
	}
	for _, c := range []removal{
		{"the key, the second key's", anna.ID, key.ID, bySecond},
		{"the key, the sign-in's", anna.ID, key.ID, bySignIn},
		{"the key, bob's made with it", anna.ID, key.ID, bobsByKey},
		{"the session, the second key's", anna.ID, session.ID, bySecond},
		{"the session, the sign-in's", anna.ID, session.ID, bySignIn},
		{"the session, bob's made with its key", anna.ID, session.ID, bobsByKey},
		{"the second key, the key's", anna.ID, second.ID, byKey},
		{"the second key, the session's", anna.ID, second.ID, bySession},
		{"the sign-in, the key's", anna.ID, signIn.ID, byKey},
		{"the sign-in, the session's", anna.ID, signIn.ID, bySession},
		{"bob with the key, anna's made with it", bob.ID, key.ID, byKey},
		{"bob with the key, anna's made with its session", bob.ID, key.ID, bySession},
		{"the key, the tablet's ended session's", anna.ID, key.ID, byEnded},
		{"the tablet, the key's", anna.ID, tablet.ID, byKey},
		{"the key, none of that id", anna.ID, key.ID, 9999},
	} {
		if err := s.DeleteOwnPushSubscription(ctx, c.user, c.token, c.id); !errors.Is(err, ErrNoPushSubscription) {
			t.Errorf("%s: %v", c.what, err)
		}
	}
	if got := left(); got != 8 {
		t.Fatalf("%d subscriptions after the refusals, want the 8 kept", got)
	}
	for i, c := range []removal{
		{"the key, its own", anna.ID, key.ID, byKey},
		{"the key, its session's", anna.ID, key.ID, bySession},
		{"the session, its own", anna.ID, session.ID, bySessionToo},
		{"the session, its key's", anna.ID, session.ID, byKeyToo},
		{"bob with the key, his made with it", bob.ID, key.ID, bobsByKey},
		{"the second key, its own", anna.ID, second.ID, bySecond},
		{"the sign-in, its own", anna.ID, signIn.ID, bySignIn},
		{"the tablet, its ended session's", anna.ID, tablet.ID, byEnded},
	} {
		if err := s.DeleteOwnPushSubscription(ctx, c.user, c.token, c.id); err != nil {
			t.Errorf("%s: %v", c.what, err)
		}
		if got, want := left(), 7-i; got != want {
			t.Fatalf("%s: %d subscriptions left, want %d", c.what, got, want)
		}
	}
}

// Every subscription that may be sent to: not one whose token was
// revoked (which removes it) or has expired, nor one whose user was
// disabled or removed (which removes it).
func TestPushSubscriptionsThatMayBeSentTo(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	clock := time.Date(2026, 11, 9, 6, 0, 0, 0, time.UTC)
	s, err := Open(copied(t), Options{Logger: quiet(), Now: func() time.Time { return clock }})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	add := func(name string) (User, Token) {
		u, err := s.AddUser(ctx, User{Name: name, Role: RoleOperator}, "pw", 0)
		if err != nil {
			t.Fatal(err)
		}
		tok, _, _ := s.AddToken(ctx, u.ID, TokenSession, name, clock.Add(time.Hour))
		if _, _, err := s.AddPushSubscription(ctx, PushSubscription{UserID: u.ID, TokenID: tok.ID, Endpoint: "https://push.example.net/" + name, P256dh: "k", Auth: "a"}); err != nil {
			t.Fatal(err)
		}
		return u, tok
	}
	users := func() map[string]bool {
		list, err := s.PushSubscriptions(ctx, 0)
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]bool{}
		for _, p := range list {
			u, _, _ := s.UserByID(ctx, p.UserID)
			out[u.Name] = true
		}
		return out
	}
	_, revoked := add("revoked")
	sessions, _ := add("sessions")
	add("disabled")
	removed, _ := add("removed")
	add("kept")
	if got := users(); len(got) != 5 {
		t.Fatalf("all five: %v", got)
	}
	if _, err := s.RevokeToken(ctx, revoked.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.RevokeSessions(ctx, sessions.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpdateUser(ctx, "disabled", func(u *User) error { u.Disabled = true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteUser(ctx, "removed", 0); err != nil {
		t.Fatal(err)
	}
	if got := users(); len(got) != 1 || !got["kept"] {
		t.Fatalf("after the revocations: %v", got)
	}
	for _, id := range []int64{revoked.UserID, sessions.ID, removed.ID} {
		if list, _ := s.PushSubscriptions(ctx, id); len(list) != 0 {
			t.Errorf("user %d's subscription kept: %+v", id, list)
		}
	}
	clock = clock.Add(2 * time.Hour) // the sessions' end
	if got := users(); len(got) != 0 {
		t.Fatalf("after the sessions' end: %v", got)
	}
}
