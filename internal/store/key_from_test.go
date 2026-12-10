// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"errors"
	"net/netip"
	"slices"
	"testing"
	"time"
)

// Migration 0108 is additive (AP KeyLife v1.3, Block 11): a key written
// as a binary for 107 writes one, without the column, is let in from
// anywhere, one held to addresses reads its list, an integration without
// key_from reads none, binaries for 26 and 107 open the file, and the
// down part takes the schema back to the one of 107.
func TestTokenFromMigration(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	clock := fixedClock()
	at := formatTime(clock())
	dir := additiveMigration(t, 107, 108, "0108_token_from", func(ctx context.Context, db *sql.DB) {
		exec := func(q string, args ...any) {
			t.Helper()
			if _, err := db.ExecContext(ctx, q, args...); err != nil {
				t.Fatal(err)
			}
		}
		exec(`INSERT INTO users (uuid, name, role_id, created_at, updated_at) SELECT ?, 'anna', id, ?, ? FROM roles WHERE key = ?`, newUUID(), at, at, RoleOperator)
		exec(`INSERT INTO tokens (uuid, user_id, kind, hash, label, created_at, origin) SELECT ?, id, 'api', ?, ?, ?, '' FROM users WHERE name = 'anna'`,
			newUUID(), HashToken("placeholder-old-binary"), "written as 107 writes it", at)
		exec(`INSERT INTO tokens (uuid, user_id, kind, hash, label, created_at, origin, allowed_from) SELECT ?, id, 'api', ?, ?, ?, '', ? FROM users WHERE name = 'anna'`,
			newUUID(), HashToken("placeholder-held"), "held to addresses", at, "192.0.2.0/24,2001:db8::/32")
	}, nil, 26)
	s, err := Open(dir, Options{Logger: quiet(), Now: clock})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got, ok, err := s.TokenByHash(ctx, HashToken("placeholder-old-binary")); err != nil || !ok || got.AllowedFrom != nil {
		t.Fatalf("a key written as 107 writes it: %+v %v %v", got, ok, err)
	}
	want := []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("2001:db8::/32")}
	if got, ok, err := s.TokenByHash(ctx, HashToken("placeholder-held")); err != nil || !ok || !slices.Equal(got.AllowedFrom, want) {
		t.Fatalf("a key held to addresses: %+v %v %v", got.AllowedFrom, ok, err)
	}
}

// A key's list of addresses (AP KeyLife v1.3, Block 11; D25-A, D44-A):
// kept as made; a session made from the key reads its key's, and a list
// narrowed or cleared holds for the session at once; a key the key made
// keeps its own; an entry that does not read fails closed; Tokens lists
// it; and an integration's key_from is the list of the key it collects.
func TestKeyFrom(t *testing.T) {
	t.Parallel()
	t0 := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	s, err := Open(copied(t), Options{Logger: quiet(), Now: func() time.Time { return t0 }})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	anna, _ := s.AddUser(ctx, User{Name: "anna", Role: RoleOperator}, "pw", 0)
	list := []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("2001:db8::1/128")}
	key, keySecret, err := s.AddKey(ctx, anna.ID, KeyOptions{Label: "held", AllowedFrom: list})
	if err != nil || !slices.Equal(key.AllowedFrom, list) {
		t.Fatalf("a key held to addresses: %+v %v", key.AllowedFrom, err)
	}
	read := func(what, secret string, want []netip.Prefix) {
		t.Helper()
		got, ok, err := s.TokenByHash(ctx, HashToken(secret))
		if err != nil || !ok || !slices.Equal(got.AllowedFrom, want) {
			t.Errorf("%s: %v %v %v, want %v", what, got.AllowedFrom, ok, err, want)
		}
	}
	read("the key", keySecret, list)
	_, sessionSecret, err := s.AddKeySession(ctx, key.ID, "held", t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	read("its session", sessionSecret, list)
	heirList := []netip.Prefix{netip.MustParsePrefix("192.0.2.7/32")}
	_, heirSecret, err := s.AddKey(ctx, anna.ID, KeyOptions{Label: "heir", MadeBy: key.ID, AllowedFrom: heirList})
	if err != nil {
		t.Fatal(err)
	}

	narrowed := []netip.Prefix{netip.MustParsePrefix("192.0.2.1/32")}
	if got, err := s.SetTokenLife(ctx, key.ID, TokenLife{AllowedFrom: &narrowed}); err != nil || !slices.Equal(got.AllowedFrom, narrowed) {
		t.Fatalf("the list narrowed: %+v %v", got.AllowedFrom, err)
	}
	read("the key narrowed", keySecret, narrowed)
	read("its session, at once", sessionSecret, narrowed)
	read("the key it made, its own kept", heirSecret, heirList)

	if got, err := s.SetTokenLife(ctx, key.ID, TokenLife{IdleExempt: new(true)}); err != nil || !slices.Equal(got.AllowedFrom, narrowed) {
		t.Fatalf("a change of the key's life that leaves the list out: %+v %v", got.AllowedFrom, err)
	}
	tokens, err := s.Tokens(ctx, anna.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, tk := range tokens {
		if tk.ID == key.ID && !slices.Equal(tk.AllowedFrom, narrowed) {
			t.Errorf("Tokens: %+v", tk.AllowedFrom)
		}
	}
	cleared := []netip.Prefix{}
	if got, err := s.SetTokenLife(ctx, key.ID, TokenLife{AllowedFrom: &cleared}); err != nil || got.AllowedFrom != nil {
		t.Fatalf("the list cleared: %+v %v", got.AllowedFrom, err)
	}
	read("the key cleared", keySecret, nil)
	read("its session cleared", sessionSecret, nil)

	// An entry that does not read lets no address in; the others hold.
	if _, err := s.db.ExecContext(ctx, `UPDATE tokens SET allowed_from = '192.0.2.1/32,not an address' WHERE id = ?`, key.ID); err != nil {
		t.Fatal(err)
	}
	got, _, _ := s.TokenByHash(ctx, HashToken(keySecret))
	for _, p := range got.AllowedFrom {
		if p.Contains(netip.MustParseAddr("192.0.2.2")) {
			t.Errorf("an unreadable entry let an address in: %v", got.AllowedFrom)
		}
	}
	if len(got.AllowedFrom) != 2 {
		t.Errorf("an unreadable entry dropped from the list: %v", got.AllowedFrom)
	}

	// An integration's approval holds the key it collects to the address
	// its request came from, read from the request's row; where that does
	// not read, it is refused and nothing is approved.
	asked := haRequest(instanceA)
	asked.Remote = "192.0.2.50"
	req, err := s.AddIntegrationRequest(ctx, asked, "K7Q2PX")
	if err != nil {
		t.Fatal(err)
	}
	from := []netip.Prefix{netip.MustParsePrefix("192.0.2.50/32")}
	approved, _, err := s.ApproveIntegrationFrom(ctx, req.UUID, []string{"read"}, "", anna.ID, true)
	if err != nil || !slices.Equal(approved.KeyFrom, from) {
		t.Fatalf("an approval held to an address: %+v %v", approved.KeyFrom, err)
	}
	unknown := haRequest(instanceB)
	unknown.Remote = ""
	other, err := s.AddIntegrationRequest(ctx, unknown, "M3R8TW")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.ApproveIntegrationFrom(ctx, other.UUID, []string{"read"}, "", anna.ID, true); !errors.Is(err, ErrRequestFromUnknown) {
		t.Errorf("an approval held to a request's unknown address: %v, want ErrRequestFromUnknown", err)
	}
	if still, ok, err := s.IntegrationByUUID(ctx, other.UUID); err != nil || !ok || still.State != IntegrationPending {
		t.Errorf("the request refused so: %+v %v %v, want still pending", still.State, ok, err)
	}
	secret, _, err := s.CollectIntegrationKey(ctx, req.UUID, "K7Q2PX")
	if err != nil {
		t.Fatal(err)
	}
	read("the integration's key", secret, from)
}
