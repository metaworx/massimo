// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

// TokenLife.NoLater judges the end the row holds as it is written (AP
// KeyLife v1.2, Block 7, D10-A): a caller that read a key without an end,
// and so may set any, is refused a later end or none once a manager has
// set one meanwhile, and nothing changes; an end at or before the row's,
// and any end on a key without one, are taken; without NoLater a later
// end and none are taken; a revoked key is ErrNoToken, not ErrEndLater.
func TestTokenLifeNoLater(t *testing.T) {
	t.Parallel()
	t0 := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	clock := t0
	s, err := Open(copied(t), Options{Logger: quiet(), Now: func() time.Time { return clock }})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	day := 24 * time.Hour
	anna, _ := s.AddUser(ctx, User{Name: "anna", Role: RoleOperator}, "pw", 0)
	key, _, err := s.AddKey(ctx, anna.ID, KeyOptions{Label: "Loxone"})
	if err != nil {
		t.Fatal(err)
	}
	// What anna's request read: no end, so any end would be no later.
	read, _, _ := s.Token(ctx, key.ID)
	if !read.ExpiresAt.IsZero() {
		t.Fatalf("the key as read: %+v", read)
	}
	// Meanwhile a manager sets an end in ten days.
	set := t0.Add(10 * day)
	if _, err := s.SetTokenLife(ctx, key.ID, TokenLife{Expires: &set}); err != nil {
		t.Fatal(err)
	}
	unchanged := func(what string) {
		t.Helper()
		if row, _, _ := s.Token(ctx, key.ID); !row.ExpiresAt.Equal(set) {
			t.Errorf("%s: the end %v, want %v kept", what, row.ExpiresAt, set)
		}
	}
	later, none := t0.Add(20*day), time.Time{}
	if _, err := s.SetTokenLife(ctx, key.ID, TokenLife{Expires: &later, NoLater: true}); !errors.Is(err, ErrEndLater) {
		t.Errorf("a later end over the one set meanwhile: %v, want ErrEndLater", err)
	}
	unchanged("a later end refused")
	if _, err := s.SetTokenLife(ctx, key.ID, TokenLife{Expires: &none, NoLater: true}); !errors.Is(err, ErrEndLater) {
		t.Errorf("no end over the one set meanwhile: %v, want ErrEndLater", err)
	}
	unchanged("no end refused")
	yes := true
	if _, err := s.SetTokenLife(ctx, key.ID, TokenLife{IdleExempt: &yes, Expires: &later, NoLater: true}); !errors.Is(err, ErrEndLater) {
		t.Errorf("a later end with the exclusion: %v, want ErrEndLater", err)
	}
	if row, _, _ := s.Token(ctx, key.ID); row.IdleExempt {
		t.Error("a refused change kept the key from the idle limit")
	}
	if got, err := s.SetTokenLife(ctx, key.ID, TokenLife{Expires: &set, NoLater: true}); err != nil || !got.ExpiresAt.Equal(set) {
		t.Errorf("the same end: %+v %v", got, err)
	}
	sooner := t0.Add(5 * day)
	if got, err := s.SetTokenLife(ctx, key.ID, TokenLife{Expires: &sooner, NoLater: true}); err != nil || !got.ExpiresAt.Equal(sooner) {
		t.Errorf("an earlier end: %+v %v", got, err)
	}
	if got, err := s.SetTokenLife(ctx, key.ID, TokenLife{Expires: &none}); err != nil || !got.ExpiresAt.IsZero() {
		t.Errorf("no end, without NoLater: %+v %v", got, err)
	}
	if got, err := s.SetTokenLife(ctx, key.ID, TokenLife{Expires: &later, NoLater: true}); err != nil || !got.ExpiresAt.Equal(later) {
		t.Errorf("an end on a key without one: %+v %v", got, err)
	}
	if _, err := s.RevokeToken(ctx, key.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetTokenLife(ctx, key.ID, TokenLife{Expires: &none, NoLater: true}); !errors.Is(err, ErrNoToken) {
		t.Errorf("a revoked key: %v, want ErrNoToken", err)
	}
}

// RekeyToken with kept false judges the exclusion on the row it writes
// (AP KeyLife v1.2, Block 7, D10-A): a key read as held to the idle limit
// and kept meanwhile is refused, ErrKeyKept, and keeps its secret; with
// kept true it takes one.
func TestRekeyKeptOnTheRow(t *testing.T) {
	t.Parallel()
	s, err := Open(copied(t), Options{Logger: quiet()})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	anna, _ := s.AddUser(ctx, User{Name: "anna", Role: RoleOperator}, "pw", 0)
	key, secret, err := s.AddKey(ctx, anna.ID, KeyOptions{Label: "Loxone"})
	if err != nil {
		t.Fatal(err)
	}
	if read, _, _ := s.Token(ctx, key.ID); read.IdleExempt {
		t.Fatalf("the key as read: %+v", read)
	}
	yes := true
	if _, err := s.SetTokenLife(ctx, key.ID, TokenLife{IdleExempt: &yes}); err != nil {
		t.Fatal(err)
	}
	if _, got, err := s.RekeyToken(ctx, key.ID, false, false); !errors.Is(err, ErrKeyKept) || got != "" {
		t.Fatalf("a key kept meanwhile, kept false: %q %v, want ErrKeyKept", got, err)
	}
	if _, ok, err := s.TokenByHash(ctx, HashToken(secret)); err != nil || !ok {
		t.Fatalf("the refused key's secret: %v %v, want it to live", ok, err)
	}
	if _, got, err := s.RekeyToken(ctx, key.ID, true, false); err != nil || got == "" {
		t.Fatalf("the kept key, kept true: %q %v", got, err)
	}
}
