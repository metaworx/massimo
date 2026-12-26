// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"testing"
	"time"
)

const (
	usableCodes  = `SELECT count(*) FROM setup_codes WHERE expires_at > strftime('%Y-%m-%dT%H:%M:%SZ', 'now')`
	openRequests = `SELECT count(*) FROM integrations WHERE deleted_at IS NULL AND request_expires_at > strftime('%Y-%m-%dT%H:%M:%SZ', 'now')`
)

// restoreUsers restores users and sign-in, the integrations, the settings
// and the history from the directory, as a server restore does.
func restoreUsers(t *testing.T, s *Store, from string) RestoreReport {
	t.Helper()
	rep, err := s.Restore(context.Background(), RestoreSelection{Scopes: []string{ScopeSettings, ScopeUsers, ScopeIntegrations, ScopeHistory}, Source: from, TakeKey: true})
	if err != nil {
		t.Fatalf("restore: %v %+v", err, rep)
	}
	return rep
}

// hasKey says whether the secret is a live key of the store.
func hasKey(t *testing.T, s *Store, secret string) bool {
	t.Helper()
	_, ok, err := s.TokenByHash(context.Background(), HashToken(secret))
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

// A backup from before the passwords were removed for everybody brings the
// users without a password record or a usable one-time code, and all else
// of the scope; one from after brings the passwords as ever.
func TestRestoreBeforePasswordsRemoved(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	s := b.s
	if _, _, err := s.GivePasswordCode(ctx, b.users["mona"].ID, 0); err != nil {
		t.Fatal(err)
	}
	before := backupDir(t, s)
	stays, had := b.count(t, kept), b.count(t, passwords)
	if rep := restoreUsers(t, s, before); rep.Invalidated != nil || b.count(t, passwords) != had {
		t.Fatalf("a store that removed nothing: %+v, %d passwords", rep.Invalidated, b.count(t, passwords))
	}

	if _, err := s.RemoveAllPasswords(ctx); err != nil {
		t.Fatal(err)
	}
	dry, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: before, TakeKey: true, DryRun: true})
	if err != nil || dry.Invalidated == nil || dry.Invalidated.Passwords == nil || dry.Invalidated.Keys != nil {
		t.Fatalf("plan: %+v %v", dry.Invalidated, err)
	}
	rep := restoreUsers(t, s, before)
	if rep.Invalidated == nil || rep.Invalidated.Passwords == nil || rep.Invalidated.Keys != nil {
		t.Fatalf("report: %+v", rep.Invalidated)
	}
	if n := b.count(t, passwords); n != 0 {
		t.Errorf("%d passwords came back", n)
	}
	if n := b.count(t, usableCodes); n != 0 {
		t.Errorf("%d usable one-time codes", n)
	}
	if err := s.CheckPassword(ctx, "old", "old's secret"); err == nil {
		t.Error("old signs in with the password from before")
	}
	if b.count(t, kept) != stays || !hasKey(t, s, b.key) {
		t.Errorf("factors, links or keys: %d, want %d", b.count(t, kept), stays)
	}

	if err := s.SetPassword(ctx, "vera", "vera's new secret", 0); err != nil {
		t.Fatal(err)
	}
	after := backupDir(t, s)
	if rep := restoreUsers(t, s, after); rep.Invalidated != nil || b.count(t, passwords) != 1 {
		t.Errorf("from after: %+v, %d passwords", rep.Invalidated, b.count(t, passwords))
	}

	// A time that does not read, or another store's, is none.
	for _, other := range []any{"yesterday", time.Now().Add(24 * time.Hour).UTC()} {
		theirs := openFresh(t, backupDir(t, s))
		if err := theirs.SetSetting(ctx, AuthInvalidatedKey, other); err != nil {
			t.Fatal(err)
		}
		rep := restoreUsers(t, s, backupDir(t, theirs))
		if rep.Invalidated == nil || rep.Invalidated.Passwords == nil || b.count(t, passwords) != 0 {
			t.Errorf("%v: %+v, %d passwords", other, rep.Invalidated, b.count(t, passwords))
		}
		if err := s.SetPassword(ctx, "vera", "vera's new secret", 0); err != nil {
			t.Fatal(err)
		}
	}
}

// A backup from before the keys were ended brings no API key, a user's or
// an integration's, and no open request that could fetch one; the settings
// file's stays. A backup from after brings the keys made since.
func TestRestoreBeforeKeysEnded(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	s := b.s
	// history that names a key, which a restore without it must let go
	tok, ok, err := s.TokenByHash(ctx, HashToken(b.key))
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if _, err := s.Audit(ctx, AuditEntry{Action: "setpoint", TokenID: tok.ID, EffectiveUserID: b.users["vera"].ID}); err != nil {
		t.Fatal(err)
	}
	// a passwords' step before, so that the backup's passwords time is this store's
	if _, err := s.RemoveAllPasswords(ctx); err != nil {
		t.Fatal(err)
	}
	before := backupDir(t, s)
	if b.count(t, liveKeys) < 2 || b.count(t, openRequests) != 1 {
		t.Fatal("the box holds no key or request to lose")
	}
	if _, err := s.EndAllKeys(ctx, theSettingsToken); err != nil {
		t.Fatal(err)
	}
	rep := restoreUsers(t, s, before)
	if rep.Invalidated == nil || rep.Invalidated.Keys == nil {
		t.Fatalf("report: %+v", rep.Invalidated)
	}
	if b.count(t, liveKeys) != 1 || !hasKey(t, s, theSettingsToken) || hasKey(t, s, b.key) {
		t.Errorf("%d live keys; the settings file's %v, vera's %v", b.count(t, liveKeys), hasKey(t, s, theSettingsToken), hasKey(t, s, b.key))
	}
	if n := b.count(t, openRequests); n != 0 {
		t.Errorf("%d open requests", n)
	}
	if _, err := s.Bootstrap(ctx, theSettingsToken); err != nil || !hasKey(t, s, theSettingsToken) {
		t.Errorf("the next start: %v", err)
	}

	_, made, err := s.AddToken(ctx, b.users["vera"].ID, TokenAPI, "vera's new key", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	after := backupDir(t, s)
	if rep := restoreUsers(t, s, after); rep.Invalidated != nil || !hasKey(t, s, made) || !hasKey(t, s, theSettingsToken) {
		t.Errorf("from after: %+v", rep.Invalidated)
	}
}

// Where a restricted restore and the latches both apply, the stricter
// result holds, and no restore moves the latches.
func TestRestoreRestrictedAfterInvalidation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	from := backupDir(t, b.s)
	s := open(t, t.TempDir())
	if _, err := s.AddUser(ctx, User{Name: "olga", Role: RoleOwner}, "olga's secret", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.EndAllKeys(ctx, ""); err != nil {
		t.Fatal(err)
	}
	latch := func(key string) string {
		raw, _, err := s.Setting(ctx, key)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	passwordsAt, keysAt := latch(AuthInvalidatedKey), latch(KeysInvalidatedKey)
	sel := RestoreSelection{Scopes: []string{ScopeSettings, ScopeUsers, ScopeIntegrations}, Source: from, Restricted: true, DryRun: true}
	plan, err := s.Restore(ctx, sel)
	if err != nil || plan.AccountsOnly == nil {
		t.Fatal(err)
	}
	sel.DryRun, sel.AccountsConfirm = false, plan.AccountsOnly.Hash
	rep, err := s.Restore(ctx, sel)
	if err != nil || rep.Invalidated == nil || rep.Invalidated.Passwords == nil || rep.Invalidated.Keys == nil {
		t.Fatalf("%+v %v", rep.Invalidated, err)
	}
	c := invalidateBox{s: s}
	if c.count(t, passwords) != 0 || c.count(t, liveKeys) != 0 || c.count(t, usableCodes) > 1 {
		t.Errorf("%d passwords, %d keys, %d codes", c.count(t, passwords), c.count(t, liveKeys), c.count(t, usableCodes))
	}
	if latch(AuthInvalidatedKey) != passwordsAt || latch(KeysInvalidatedKey) != keysAt {
		t.Error("the restore moved a latch")
	}
}
