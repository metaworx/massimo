// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"errors"
	"net/netip"
	"testing"
	"time"
)

// Migration 0109 is additive (AP KeyLife v1.3, Block 12): a key written
// as a binary for 108 writes one, without the column, has no switch, one
// switched reads so, binaries for 26 and 108 open the file, and the down
// part takes the schema back to the one of 108.
func TestTokenManagesMigration(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	clock := fixedClock()
	at := formatTime(clock())
	dir := additiveMigration(t, 108, 109, "0109_token_manages", func(ctx context.Context, db *sql.DB) {
		exec := func(q string, args ...any) {
			t.Helper()
			if _, err := db.ExecContext(ctx, q, args...); err != nil {
				t.Fatal(err)
			}
		}
		exec(`INSERT INTO users (uuid, name, role_id, created_at, updated_at) SELECT ?, 'anna', id, ?, ? FROM roles WHERE key = ?`, newUUID(), at, at, RoleOperator)
		exec(`INSERT INTO tokens (uuid, user_id, kind, hash, label, created_at, origin, allowed_from) SELECT ?, id, 'api', ?, ?, ?, '', ? FROM users WHERE name = 'anna'`,
			newUUID(), HashToken("placeholder-old-binary"), "written as 108 writes it", at, "192.0.2.0/24")
		exec(`INSERT INTO tokens (uuid, user_id, kind, hash, label, created_at, origin, allowed_from, manages_users) SELECT ?, id, 'api', ?, ?, ?, '', ?, 1 FROM users WHERE name = 'anna'`,
			newUUID(), HashToken("placeholder-switched"), "switched", at, "192.0.2.0/24")
	}, nil, 26)
	s, err := Open(dir, Options{Logger: quiet(), Now: clock})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got, ok, err := s.TokenByHash(ctx, HashToken("placeholder-old-binary")); err != nil || !ok || got.ManagesUsers {
		t.Fatalf("a key written as 108 writes it: %+v %v %v", got, ok, err)
	}
	if got, ok, err := s.TokenByHash(ctx, HashToken("placeholder-switched")); err != nil || !ok || !got.ManagesUsers {
		t.Fatalf("a switched key: %+v %v %v", got, ok, err)
	}
}

// A key's switch to manage users (AP KeyLife v1.3, Block 12; D26-A,
// D45-A): kept as made on a key held to addresses, refused on one
// without (ErrSwitchNeedsFrom), at AddKey and at SetTokenLife, and a
// list removed while it is on refused, judged on the row as it is
// written, the row unchanged; the switch off and the list removed at
// once pass; a session made from a switched key has no switch.
func TestKeyManages(t *testing.T) {
	t.Parallel()
	t0 := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	s, err := Open(copied(t), Options{Logger: quiet(), Now: func() time.Time { return t0 }})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	anna, _ := s.AddUser(ctx, User{Name: "anna", Role: RoleOperator}, "pw", 0)
	list := []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}
	if _, _, err := s.AddKey(ctx, anna.ID, KeyOptions{Label: "bare", ManagesUsers: true}); !errors.Is(err, ErrSwitchNeedsFrom) {
		t.Fatalf("a switched key without a list: %v, want ErrSwitchNeedsFrom", err)
	}
	key, secret, err := s.AddKey(ctx, anna.ID, KeyOptions{Label: "script", AllowedFrom: list, ManagesUsers: true})
	if err != nil || !key.ManagesUsers {
		t.Fatalf("a switched key held to addresses: %+v %v", key, err)
	}
	if got, ok, err := s.TokenByHash(ctx, HashToken(secret)); err != nil || !ok || !got.ManagesUsers {
		t.Fatalf("the switched key read: %+v %v %v", got, ok, err)
	}
	_, sessionSecret, err := s.AddKeySession(ctx, key.ID, "script", t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if got, ok, err := s.TokenByHash(ctx, HashToken(sessionSecret)); err != nil || !ok || got.ManagesUsers {
		t.Errorf("its session: %v %v %v, want no switch", got.ManagesUsers, ok, err)
	}

	none := []netip.Prefix{}
	if _, err := s.SetTokenLife(ctx, key.ID, TokenLife{AllowedFrom: &none}); !errors.Is(err, ErrSwitchNeedsFrom) {
		t.Errorf("the list removed while the switch is on: %v, want ErrSwitchNeedsFrom", err)
	}
	if got, _, _ := s.Token(ctx, key.ID); len(got.AllowedFrom) != 1 || !got.ManagesUsers {
		t.Errorf("the refusal changed the row: %+v", got)
	}
	off := false
	if got, err := s.SetTokenLife(ctx, key.ID, TokenLife{AllowedFrom: &none, ManagesUsers: &off}); err != nil || got.ManagesUsers || got.AllowedFrom != nil {
		t.Errorf("the switch off and the list removed at once: %+v %v", got, err)
	}
	on := true
	if _, err := s.SetTokenLife(ctx, key.ID, TokenLife{ManagesUsers: &on}); !errors.Is(err, ErrSwitchNeedsFrom) {
		t.Errorf("the switch on a key without a list: %v, want ErrSwitchNeedsFrom", err)
	}
	if got, err := s.SetTokenLife(ctx, key.ID, TokenLife{AllowedFrom: &list, ManagesUsers: &on}); err != nil || !got.ManagesUsers {
		t.Errorf("the switch on with a list at once: %+v %v", got, err)
	}
	if _, err := s.SetTokenLife(ctx, 999999, TokenLife{ManagesUsers: &on}); !errors.Is(err, ErrNoToken) {
		t.Errorf("no such key: %v, want ErrNoToken", err)
	}
}
