// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// Migration 0106 is additive (AP KeyLife v1.2, Block 8): a key written
// as a binary for 105 writes one, without the column, has no time of a
// new secret, one that took a new secret reads it, binaries for 26 and
// 105 open the file, and the down part takes the schema back to the one
// of 105, losing when each key last took a new secret and only that.
func TestTokenSecretAtMigration(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	clock := fixedClock()
	at := formatTime(clock())
	secretAt := clock().Add(-time.Hour).Truncate(time.Millisecond)
	dir := additiveMigration(t, 105, 106, "0106_token_secret_at", func(ctx context.Context, db *sql.DB) {
		exec := func(q string, args ...any) {
			t.Helper()
			if _, err := db.ExecContext(ctx, q, args...); err != nil {
				t.Fatal(err)
			}
		}
		exec(`INSERT INTO users (uuid, name, role_id, created_at, updated_at) SELECT ?, 'anna', id, ?, ? FROM roles WHERE key = ?`, newUUID(), at, at, RoleOperator)
		exec(`INSERT INTO tokens (uuid, user_id, kind, hash, label, created_at, origin) SELECT ?, id, 'api', ?, ?, ?, '' FROM users WHERE name = 'anna'`,
			newUUID(), HashToken("placeholder-old-binary"), "written as 105 writes it", at)
		exec(`INSERT INTO tokens (uuid, user_id, kind, hash, label, created_at, origin, secret_at) SELECT ?, id, 'api', ?, ?, ?, '', ? FROM users WHERE name = 'anna'`,
			newUUID(), HashToken("placeholder-new-secret"), "given a new secret", at, formatTime(secretAt))
	}, nil, 26)
	s, err := Open(dir, Options{Logger: quiet(), Now: clock})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got, ok, err := s.TokenByHash(ctx, HashToken("placeholder-old-binary")); err != nil || !ok || !got.SecretAt.IsZero() {
		t.Fatalf("a key written as 105 writes it: %+v %v %v", got, ok, err)
	}
	if got, ok, err := s.TokenByHash(ctx, HashToken("placeholder-new-secret")); err != nil || !ok || !got.SecretAt.Equal(secretAt) {
		t.Fatalf("a key given a new secret: %+v %v %v, want secret_at %v", got, ok, err, secretAt)
	}
}

// A new secret counts as a use for the idle limit (AP KeyLife v1.2,
// Block 8, D12-A, D16-A): a key near its idle end, and its session, given
// a new secret, lives a whole limit after it, a session made from it
// after the new secret too; the key's last use and its address stay what
// its uses were; the limit's days after the new secret, it and that
// session have ended unused.
func TestRekeyCountsAsUse(t *testing.T) {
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
	limit := 7 * day
	if err := s.SetSetting(ctx, KeyIdleDaysKey, 7); err != nil {
		t.Fatal(err)
	}
	anna, _ := s.AddUser(ctx, User{Name: "anna", Role: RoleOperator}, "pw", 0)
	key, oldSecret, err := s.AddKey(ctx, anna.ID, KeyOptions{Label: "Loxone"})
	if err != nil {
		t.Fatal(err)
	}
	used := t0.Add(day)
	clock = used
	if err := s.TouchToken(ctx, key.ID, "192.0.2.10", zeroTime, ""); err != nil {
		t.Fatal(err)
	}
	_, sessionSecret, err := s.AddKeySession(ctx, key.ID, "phone", used.Add(30*day))
	if err != nil {
		t.Fatal(err)
	}
	alive := func(what, secret string, want bool) {
		t.Helper()
		if _, ok, err := s.TokenByHash(ctx, HashToken(secret)); err != nil || ok != want {
			t.Errorf("%s at %v: alive %v %v, want %v", what, clock, ok, err, want)
		}
	}

	// An hour before its idle end, the key and its session live.
	clock = used.Add(limit - time.Hour)
	alive("the key near its idle end", oldSecret, true)
	alive("its session near the key's idle end", sessionSecret, true)

	rekeyed := clock
	got, newSecret, err := s.RekeyToken(ctx, key.ID, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if !got.SecretAt.Equal(rekeyed) || !got.IdleEndsAt.Equal(rekeyed.Add(limit)) || !got.LastUsedAt.Equal(used) || got.LastUsedFrom != "192.0.2.10" {
		t.Fatalf("the key as RekeyToken answers it: secret_at %v, idle end %v, last use %v from %q; want %v, %v, %v from 192.0.2.10",
			got.SecretAt, got.IdleEndsAt, got.LastUsedAt, got.LastUsedFrom, rekeyed, rekeyed.Add(limit), used)
	}
	row, ok, err := s.Token(ctx, key.ID)
	if err != nil || !ok || !row.SecretAt.Equal(rekeyed) || !row.LastUsedAt.Equal(used) || row.LastUsedFrom != "192.0.2.10" {
		t.Fatalf("the key's row: %+v %v %v", row, ok, err)
	}
	alive("the old session after the new secret", sessionSecret, false) // Block 7: every session of the key ends
	_, againSecret, err := s.AddKeySession(ctx, key.ID, "phone", rekeyed.Add(30*day))
	if err != nil {
		t.Fatal(err)
	}

	// Past the idle end the key had before, a minute short of the
	// limit's days after the new secret: both live, the list says when
	// the key ends unused.
	clock = rekeyed.Add(limit - time.Minute)
	alive("the key a minute short of the limit after its new secret", newSecret, true)
	alive("its session made after the new secret", againSecret, true)
	list, err := s.Tokens(ctx, anna.ID)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, tk := range list {
		if tk.ID == key.ID {
			found = true
			if !tk.IdleEndsAt.Equal(rekeyed.Add(limit)) || tk.Ended != "" || !tk.LastUsedAt.Equal(used) {
				t.Errorf("the key as listed: idle end %v, ended %q, last use %v; want %v, live, %v", tk.IdleEndsAt, tk.Ended, tk.LastUsedAt, rekeyed.Add(limit), used)
			}
		}
	}
	if !found {
		t.Fatalf("the key is not listed: %+v", list)
	}

	// The limit's days after the new secret, unused since: both have
	// ended unused.
	clock = rekeyed.Add(limit)
	alive("the key the limit's days after its new secret", newSecret, false)
	alive("its session then", againSecret, false)
	if ended, err := s.TokenEnded(ctx, HashToken(newSecret), clock); err != nil || !ended {
		t.Errorf("the key the limit's days after its new secret: ended %v %v, want true", ended, err)
	}
}
