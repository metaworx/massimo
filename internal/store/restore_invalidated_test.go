// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"bytes"
	"context"
	"errors"
	"slices"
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
		if err := theirs.SetPassword(ctx, "vera", "their secret", 0); err != nil {
			t.Fatal(err)
		}
		at := latchText(t, s, AuthInvalidatedKey)
		rep := restoreUsers(t, s, backupDir(t, theirs))
		if rep.Invalidated == nil || rep.Invalidated.Passwords == nil || b.count(t, passwords) != 1 {
			t.Errorf("%v: %+v, %d passwords", other, rep.Invalidated, b.count(t, passwords))
		}
		if err := s.CheckPassword(ctx, "vera", "vera's new secret"); err != nil {
			t.Errorf("%v: the password set here: %v", other, err)
		}
		if latchText(t, s, AuthInvalidatedKey) != at {
			t.Errorf("%v: the time held here was replaced", other)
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
	latch := func(key string) string { return latchText(t, s, key) }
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

// A password a restore leaves out is recorded as removed
// (users.factor_begun): one of the backup's, and one set here that the
// restore cannot keep; not for a user who keeps one or never had one, and
// a dry run records nothing (ANALYSIS ReviewThree, M1).
func TestRestoreRecordsPasswordLeftOut(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	add := func(name, password string) {
		t.Helper()
		if _, err := s.AddUser(ctx, User{Name: name, Role: RoleViewer}, password, 0); err != nil {
			t.Fatal(err)
		}
	}
	add("gone", "gone's secret")
	add("kept", "kept's secret")
	add("late", "")
	add("never", "")
	add("fresh", "")
	before := backupDir(t, s)
	if _, err := s.RemoveAllPasswords(ctx); err != nil {
		t.Fatal(err)
	}
	// set since the step: a hash stays, an OPAQUE record does not outlast
	// another key
	if err := s.SetPassword(ctx, "kept", "kept's new secret", 0); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPasswordOpaque(ctx, "late", "late's new secret", 0); err != nil {
		t.Fatal(err)
	}
	// none in the backup, one since the step, which stays: the restore
	// leaves them with it, so nothing is recorded
	if err := s.SetPassword(ctx, "fresh", "fresh's new secret", 0); err != nil {
		t.Fatal(err)
	}
	execIn(t, s, `UPDATE users SET factor_begun = 0`)
	c := invalidateBox{s: s}
	const begun = `SELECT count(*) FROM users WHERE factor_begun = 1`
	sel := RestoreSelection{Scopes: []string{ScopeUsers}, Source: before, TakeKey: true, SourceKey: bytes.Repeat([]byte{7}, IdentityKeyLen), DryRun: true}
	if _, err := s.Restore(ctx, sel); err != nil {
		t.Fatal(err)
	}
	if n := c.count(t, begun); n != 0 {
		t.Fatalf("a dry run recorded %d", n)
	}
	sel.DryRun = false
	if _, err := s.Restore(ctx, sel); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"gone": true, "late": true, "kept": false, "never": false, "fresh": false} {
		u, ok, err := s.User(ctx, name)
		if err != nil || !ok {
			t.Fatal(name, ok, err)
		}
		if got, err := s.FactorBegun(ctx, u.ID); err != nil || got != want {
			t.Errorf("%s: recorded %v %v, want %v", name, got, err, want)
		}
	}
}

// An account a restricted restore brings back comes without its password,
// which is recorded as removed, also where it was removed here; one that
// never had a password is left as it is (ANALYSIS ReviewThree, M1).
func TestRestoreRestrictedRecordsPasswordLeftOut(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	old := open(t, t.TempDir())
	for name, password := range map[string]string{"anna": "anna's secret", "never": "", "rita": ""} {
		if _, err := old.AddUser(ctx, User{Name: name, Role: RoleViewer}, password, 0); err != nil {
			t.Fatal(err)
		}
	}
	// removed before the backup: the backup's record says it
	if _, err := old.AddUser(ctx, User{Name: "gail", Role: RoleViewer}, "gail's secret", 0); err != nil {
		t.Fatal(err)
	}
	if err := old.SetPassword(ctx, "gail", "", 0); err != nil {
		t.Fatal(err)
	}
	// here, rita had a password and was removed
	s := openFresh(t, backupDir(t, old))
	execIn(t, s, `DELETE FROM users WHERE name <> 'rita'`)
	if _, err := s.AddUser(ctx, User{Name: "olga", Role: RoleOwner}, "olga's secret", 0); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPassword(ctx, "rita", "rita's secret", 0); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteUser(ctx, "rita", 0); err != nil {
		t.Fatal(err)
	}
	sel := RestoreSelection{Scopes: []string{ScopeUsers}, Source: backupDir(t, old), Restricted: true, DryRun: true}
	plan, err := s.Restore(ctx, sel)
	if err != nil || plan.AccountsOnly == nil {
		t.Fatal(err)
	}
	sel.DryRun, sel.AccountsConfirm = false, plan.AccountsOnly.Hash
	if _, err := s.Restore(ctx, sel); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"anna": true, "gail": true, "rita": true, "never": false} {
		u, ok, err := s.User(ctx, name)
		if err != nil || !ok || u.HasPassword {
			t.Fatal(name, ok, err, u.HasPassword)
		}
		if got, err := s.FactorBegun(ctx, u.ID); err != nil || got != want {
			t.Errorf("%s: recorded %v %v, want %v", name, got, err, want)
		}
	}
}

// latchText is the setting of a step's time as the store holds it, "" for
// none.
func latchText(t *testing.T, s *Store, key string) string {
	t.Helper()
	raw, _, err := s.Setting(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// execIn runs a statement on the store, for what no method does.
func execIn(t *testing.T, s *Store, query string, args ...any) {
	t.Helper()
	if _, err := s.db.ExecContext(context.Background(), query, args...); err != nil {
		t.Fatal(err)
	}
}

// restoreScopes restores the scopes from the directory, taking its key.
func restoreScopes(t *testing.T, s *Store, from string, scopes ...string) RestoreReport {
	t.Helper()
	rep, err := s.Restore(context.Background(), RestoreSelection{Scopes: scopes, Source: from, TakeKey: slices.Contains(scopes, ScopeUsers)})
	if err != nil {
		t.Fatalf("restore %v: %v %+v", scopes, err, rep)
	}
	return rep
}

// A password set since every password was removed outlasts an older
// restore; the backup's never comes back, not to a user removed here or
// one only the backup has.
func TestRestoreKeepsPasswordSetSinceRemoval(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	s := b.s
	if _, err := s.AddUser(ctx, User{Name: "gus", Role: RoleViewer}, "gus's secret", 0); err != nil {
		t.Fatal(err)
	}
	before := backupDir(t, s)
	if _, err := s.RemoveAllPasswords(ctx); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"anna", "old", "mona"} {
		if err := s.SetPassword(ctx, name, name+"'s new secret", 0); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.DeleteUser(ctx, "mona", 0); err != nil {
		t.Fatal(err)
	}
	execIn(t, s, `DELETE FROM users WHERE name = 'gus'`)
	restoreScopes(t, s, before, ScopeUsers)
	for _, name := range []string{"anna", "old"} {
		if err := s.CheckPassword(ctx, name, name+"'s new secret"); err != nil {
			t.Errorf("%s with the password set since: %v", name, err)
		}
		if err := s.CheckPassword(ctx, name, name+"'s secret"); err == nil {
			t.Errorf("%s signs in with the password from before", name)
		}
	}
	// anna and old alone: vera's stays empty, mona and gus come without one
	if n := b.count(t, passwords); n != 2 {
		t.Errorf("%d passwords, want 2", n)
	}
	if n := b.count(t, `SELECT count(*) FROM users WHERE name IN ('gus', 'mona', 'vera') AND deleted_at IS NULL`); n != 3 {
		t.Errorf("%d of the three users are back", n)
	}
}

// An OPAQUE password is bound to the name and the key file: a restore that
// changes either brings the user without one, and a password hash stays.
func TestRestoreRemovalNameOrKeyChanged(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for _, change := range []string{"name", "key"} {
		b := newInvalidateBox(t)
		s := b.s
		before := backupDir(t, s)
		if _, err := s.RemoveAllPasswords(ctx); err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"anna", "old"} {
			if err := s.SetPassword(ctx, name, name+"'s new secret", 0); err != nil {
				t.Fatal(err)
			}
		}
		execIn(t, s, `UPDATE users SET password_hash = (SELECT password_hash FROM users WHERE name = 'old'), opaque_record = NULL, auth_version = 1 WHERE name = 'old'`)
		sel := RestoreSelection{Scopes: []string{ScopeUsers}, Source: before, TakeKey: true}
		if change == "name" {
			theirs := openFresh(t, before)
			execIn(t, theirs, `UPDATE users SET name = 'annette' WHERE name = 'anna'`)
			sel.Source = backupDir(t, theirs)
		} else {
			sel.SourceKey = bytes.Repeat([]byte{7}, IdentityKeyLen)
		}
		if _, err := s.Restore(ctx, sel); err != nil {
			t.Fatal(change, err)
		}
		if n := b.count(t, `SELECT count(*) FROM users WHERE opaque_record IS NOT NULL`); n != 0 {
			t.Errorf("%s: %d OPAQUE records", change, n)
		}
		if n := b.count(t, `SELECT count(*) FROM users WHERE name = 'old' AND password_hash <> ''`); n != 1 {
			t.Errorf("%s: the password hash went", change)
		}
	}
}

// A restore that withholds a password leaves the server one that has had a
// way in, also where neither store says so.
func TestRestoreRemovalLatchesWayIn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	if _, err := s.AddUser(ctx, User{Name: "anna", Role: RoleOwner}, "anna's secret", 0); err != nil {
		t.Fatal(err)
	}
	execIn(t, s, `DELETE FROM settings WHERE key = ?`, WayInKey)
	before := backupDir(t, s)
	if _, err := s.RemoveAllPasswords(ctx); err != nil {
		t.Fatal(err)
	}
	execIn(t, s, `DELETE FROM settings WHERE key = ?`, WayInKey)
	restoreScopes(t, s, before, ScopeUsers)
	if on, ok, err := s.SettingBool(ctx, WayInKey); err != nil || !ok || !on {
		t.Errorf("the way in: %v %v %v", on, ok, err)
	}
}

// A store that holds no time of a step takes the backup's, a new box among
// them, and then tells an older backup; a dry run gives it none.
func TestRestoreAdoptsStepTimes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	before := backupDir(t, b.s)
	if _, err := b.s.EndAllKeys(ctx, theSettingsToken); err != nil {
		t.Fatal(err)
	}
	after := backupDir(t, b.s)

	s := open(t, t.TempDir())
	if _, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: after, TakeKey: true, DryRun: true}); err != nil {
		t.Fatal(err)
	}
	if latchText(t, s, AuthInvalidatedKey)+latchText(t, s, KeysInvalidatedKey) != "" {
		t.Fatal("a dry run wrote a time")
	}
	restoreScopes(t, s, after, ScopeUsers, ScopeSettings)
	for _, key := range []string{AuthInvalidatedKey, KeysInvalidatedKey} {
		if got := latchText(t, s, key); got == "" || got != latchText(t, b.s, key) {
			t.Errorf("%s: %q", key, got)
		}
	}
	s = reopen(t, s, after)
	rep := restoreScopes(t, s, before, ScopeUsers)
	c := invalidateBox{s: s}
	if rep.Invalidated == nil || c.count(t, passwords) != 0 || hasKey(t, s, b.key) {
		t.Errorf("%+v, %d passwords", rep.Invalidated, c.count(t, passwords))
	}
}

// The integrations alone are held to both times, the users alone to the
// keys'; the settings and the identity leave the times as they are.
func TestRestoreScopesAfterInvalidation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	s := b.s
	i := integrationOnly(t, s)
	if _, _, err := s.CollectIntegrationKey(ctx, i.UUID, "K7Q2PX"); err != nil {
		t.Fatal(err)
	}
	execIn(t, s, `UPDATE users SET password_hash = 'x' WHERE integration_id IS NOT NULL`)
	const theirPasswords = `SELECT count(*) FROM users WHERE integration_id IS NOT NULL AND password_hash <> ''`
	const theirKeys = `SELECT count(*) FROM tokens WHERE kind = 'api' AND deleted_at IS NULL AND user_id IN (SELECT id FROM users WHERE integration_id IS NOT NULL)`
	if b.count(t, theirPasswords) == 0 || b.count(t, theirKeys) == 0 {
		t.Fatal("the box holds no integration's password or key to lose")
	}
	before := backupDir(t, s)
	if _, err := s.EndAllKeys(ctx, theSettingsToken); err != nil {
		t.Fatal(err)
	}
	times := func() string { return latchText(t, s, AuthInvalidatedKey) + latchText(t, s, KeysInvalidatedKey) }
	held := times()
	for _, scope := range []string{ScopeSettings, ScopeIdentity} {
		if restoreScopes(t, s, before, scope); times() != held {
			t.Errorf("%s moved a time", scope)
		}
	}
	rep := restoreScopes(t, s, before, ScopeIntegrations)
	if inv := rep.Invalidated; inv == nil || inv.Passwords == nil || inv.Keys == nil {
		t.Fatalf("integrations: %+v", inv)
	}
	if b.count(t, theirPasswords) != 0 || b.count(t, theirKeys) != 0 {
		t.Errorf("integrations: %d passwords, %d keys", b.count(t, theirPasswords), b.count(t, theirKeys))
	}
	if rep := restoreScopes(t, s, before, ScopeUsers); rep.Invalidated == nil || rep.Invalidated.Keys == nil || hasKey(t, s, b.key) {
		t.Errorf("users: %+v", rep.Invalidated)
	}
}

// History that names a key left out lets it go only where the restore
// would else have brought the key; else it is refused as ever.
func TestRestoreHistoryNamesLeftOutKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	s := b.s
	tok, ok, err := s.TokenByHash(ctx, HashToken(b.key))
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if _, err := s.Audit(ctx, AuditEntry{Action: "setpoint", TokenID: tok.ID, EffectiveUserID: b.users["vera"].ID}); err != nil {
		t.Fatal(err)
	}
	before := backupDir(t, s)
	if _, err := s.EndAllKeys(ctx, theSettingsToken); err != nil {
		t.Fatal(err)
	}
	execIn(t, s, `DELETE FROM audit`)
	execIn(t, s, `DELETE FROM tokens WHERE hash = ?`, HashToken(b.key))
	_, err = s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeIntegrations, ScopeHistory}, Source: before})
	if !errors.Is(err, ErrRestoreMissing) {
		t.Errorf("without the users: %v", err)
	}
	rep := restoreScopes(t, s, before, ScopeUsers, ScopeHistory)
	if !slices.ContainsFunc(rep.Cleared, func(c RestoreCount) bool { return c.Table == "audit" && c.Column == "token_id" && c.Rows > 0 }) {
		t.Errorf("cleared: %+v", rep.Cleared)
	}
}
