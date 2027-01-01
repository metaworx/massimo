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

// bindPlaceholder is a public key as bind_key holds it, for a test that
// never checks a signature: the store keeps the text the server has
// checked and reads none.
const bindPlaceholder = "MFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEplaceholderplaceholderplaceholderplaceholderplaceholderplaceholder"

// Migration 0200 is additive (AP MobileApp v1.7, Block 22): a key written
// as a binary for 109 writes one, without the columns, is no phone's and
// has no refusal; one written with them reads so; binaries for 26, 108
// and 109 open the file, and the down part takes the schema back to the
// one of 109.
func TestTokenBindMigration(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	clock := fixedClock()
	at := formatTime(clock())
	dir := additiveMigration(t, 109, 200, "0200_token_bind", func(ctx context.Context, db *sql.DB) {
		exec := func(q string, args ...any) {
			t.Helper()
			if _, err := db.ExecContext(ctx, q, args...); err != nil {
				t.Fatal(err)
			}
		}
		exec(`INSERT INTO users (uuid, name, role_id, created_at, updated_at) SELECT ?, 'anna', id, ?, ? FROM roles WHERE key = ?`, newUUID(), at, at, RoleOperator)
		exec(`INSERT INTO tokens (uuid, user_id, kind, hash, label, created_at, origin) SELECT ?, id, 'api', ?, ?, ?, '' FROM users WHERE name = 'anna'`,
			newUUID(), HashToken("placeholder-old-binary"), "written as 109 writes it", at)
		exec(`INSERT INTO tokens (uuid, user_id, kind, hash, label, created_at, origin, bind_key, refused_from, refused_at) SELECT ?, id, 'api', ?, ?, ?, '', ?, ?, ? FROM users WHERE name = 'anna'`,
			newUUID(), HashToken("placeholder-bound"), "bound", at, bindPlaceholder, "192.0.2.9", at)
	}, nil, 26, 108)
	s, err := Open(dir, Options{Logger: quiet(), Now: clock})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got, ok, err := s.TokenByHash(ctx, HashToken("placeholder-old-binary")); err != nil || !ok || got.BindKey != "" || got.RefusedFrom != "" || !got.RefusedAt.IsZero() {
		t.Fatalf("a key written as 109 writes it: %+v %v %v", got, ok, err)
	}
	got, ok, err := s.TokenByHash(ctx, HashToken("placeholder-bound"))
	if err != nil || !ok || got.BindKey != bindPlaceholder || got.RefusedFrom != "192.0.2.9" || got.RefusedAt.IsZero() {
		t.Fatalf("a bound key: %+v %v %v", got, ok, err)
	}
}

// A key bound to its phone (AP MobileApp v1.7, Block 22; D147-E, D156-C):
// its public key is kept as given and read back with the key and with a
// session made from it, never with a session of its own; it holds no list
// and no switch (ErrBindWithList); a session made bound has none; a refusal
// is written on the key's row, and only a key's.
func TestKeyBind(t *testing.T) {
	t.Parallel()
	t0 := time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)
	s, err := Open(copied(t), Options{Logger: quiet(), Now: func() time.Time { return t0 }})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ctx := context.Background()
	anna, _ := s.AddUser(ctx, User{Name: "anna", Role: RoleOperator}, "pw", 0)
	list := []netip.Prefix{netip.MustParsePrefix("192.0.2.0/24")}
	if _, _, err := s.AddKey(ctx, anna.ID, KeyOptions{Label: "listed", BindKey: bindPlaceholder, AllowedFrom: list}); !errors.Is(err, ErrBindWithList) {
		t.Fatalf("a bound key with a list: %v, want ErrBindWithList", err)
	}
	if _, _, err := s.AddKey(ctx, anna.ID, KeyOptions{Label: "switched", BindKey: bindPlaceholder, AllowedFrom: list, ManagesUsers: true}); !errors.Is(err, ErrBindWithList) {
		t.Fatalf("a bound key with a list and the switch: %v, want ErrBindWithList", err)
	}
	if keys, _ := s.Tokens(ctx, anna.ID); len(keys) != 0 {
		t.Fatalf("%d keys after the refusals, want none", len(keys))
	}
	key, secret, err := s.AddKey(ctx, anna.ID, KeyOptions{Label: "phone", BindKey: bindPlaceholder})
	if err != nil || key.BindKey != bindPlaceholder {
		t.Fatalf("a bound key: %+v %v", key, err)
	}
	plain, _, err := s.AddKey(ctx, anna.ID, KeyOptions{Label: "script"})
	if err != nil || plain.BindKey != "" {
		t.Fatalf("a key without bind_key: %+v %v", plain, err)
	}
	if got, ok, err := s.TokenByHash(ctx, HashToken(secret)); err != nil || !ok || got.BindKey != bindPlaceholder {
		t.Fatalf("the bound key found by its hash: %+v %v %v", got, ok, err)
	}
	session, sessionSecret, err := s.AddKeySession(ctx, key.ID, "phone", t0.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if session.BindKey != "" {
		t.Errorf("a session's own row holds bind_key %q", session.BindKey)
	}
	if got, ok, err := s.TokenByHash(ctx, HashToken(sessionSecret)); err != nil || !ok || got.BindKey != bindPlaceholder || got.ParentID != key.ID {
		t.Fatalf("the session found by its hash: %+v %v %v, want its key's public key", got, ok, err)
	}
	if got, ok, err := s.TokenAlive(ctx, session.ID); err != nil || !ok || got.BindKey != bindPlaceholder {
		t.Fatalf("the session alive: %+v %v %v", got, ok, err)
	}
	if got, ok, err := s.Token(ctx, session.ID); err != nil || !ok || got.BindKey != "" {
		t.Fatalf("the session's row: %+v %v %v, want none", got, ok, err)
	}
	if keys, err := s.Tokens(ctx, anna.ID); err != nil {
		t.Fatal(err)
	} else {
		for _, k := range keys {
			if want := k.ID == key.ID; (k.BindKey != "") != want {
				t.Errorf("token %d in the list holds bind_key %q", k.ID, k.BindKey)
			}
		}
	}
	// A session of a sign-in, or any token that is no key, takes none.
	signIn, _, err := s.addToken(ctx, anna.ID, TokenSession, "browser", t0.Add(time.Hour), false)
	if err != nil || signIn.BindKey != "" {
		t.Fatalf("a sign-in's session: %+v %v", signIn, err)
	}

	// A refusal is written on the key's row; a session's id writes nothing.
	if err := s.NoteRefusal(ctx, key.ID, "198.51.100.7"); err != nil {
		t.Fatal(err)
	}
	if err := s.NoteRefusal(ctx, session.ID, "198.51.100.8"); err != nil {
		t.Fatal(err)
	}
	if got, _, err := s.Token(ctx, key.ID); err != nil || got.RefusedFrom != "198.51.100.7" || !got.RefusedAt.Equal(t0) {
		t.Errorf("the key's row after a refusal: from %q at %v %v", got.RefusedFrom, got.RefusedAt, err)
	}
	if got, _, err := s.Token(ctx, session.ID); err != nil || got.RefusedFrom != "" || !got.RefusedAt.IsZero() {
		t.Errorf("the session's row after a refusal named for it: from %q at %v %v, want none", got.RefusedFrom, got.RefusedAt, err)
	}
	if got, _, err := s.Token(ctx, plain.ID); err != nil || got.RefusedFrom != "" {
		t.Errorf("another key's row: %+v %v", got, err)
	}
	// The refusal and the key's life are two things: the key lives on, its
	// refusal read with it, and a session made from it reads the key's row.
	if got, ok, err := s.TokenByHash(ctx, HashToken(secret)); err != nil || !ok || got.RefusedFrom != "198.51.100.7" {
		t.Errorf("the key after a refusal: %+v %v %v", got, ok, err)
	}
}
