// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

// invalidateBox is a store with one user of each kind the steps touch.
type invalidateBox struct {
	s *Store
	// ids by name
	users                  map[string]User
	session, key, settings string // secrets
	codes                  []string
}

const theSettingsToken = "the-settings-token-of-a-test"

func newInvalidateBox(t *testing.T) invalidateBox {
	t.Helper()
	ctx := context.Background()
	b := invalidateBox{s: open(t, t.TempDir()), users: map[string]User{}}
	s := b.s
	for _, u := range []struct{ name, role string }{{"anna", RoleOwner}, {"mona", RoleManager}, {"vera", RoleViewer}, {"dan", RoleViewer}, {"rita", RoleViewer}, {"pia", RoleViewer}} {
		got, err := s.AddUserOpaque(ctx, User{Name: u.name, Role: u.role}, u.name+"'s secret", 0)
		if err != nil {
			t.Fatal(err)
		}
		b.users[u.name] = got
	}
	// a hash of version 1
	if _, err := s.AddUser(ctx, User{Name: "old", Role: RoleViewer}, "old's secret", 0); err != nil {
		t.Fatal(err)
	}
	b.users["finn"], b.codes = withFactor(t, s, "finn", 1)
	if _, err := s.Bootstrap(ctx, theSettingsToken); err != nil {
		t.Fatal(err)
	}
	var err error
	if _, b.key, err = s.AddToken(ctx, b.users["vera"].ID, TokenAPI, "vera's key", time.Time{}); err != nil {
		t.Fatal(err)
	}
	if _, b.session, err = s.AddToken(ctx, b.users["vera"].ID, TokenSession, "vera's browser", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AddProvider(ctx, AuthProvider{Key: "cloud", Name: "Cloud", Issuer: "https://cloud.example.com", ClientID: "massimo", Enabled: true}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err = s.AddIdentity(ctx, b.users["pia"].ID, "cloud", "pia@example.com", 0); err != nil {
		t.Fatal(err)
	}
	integrationOnly(t, s)
	if _, err = s.UpdateUser(ctx, "dan", func(u *User) error { u.Disabled = true; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteUser(ctx, "rita", 0); err != nil {
		t.Fatal(err)
	}
	return b
}

// count is the number a query answers.
func (b invalidateBox) count(t *testing.T, query string) (n int) {
	t.Helper()
	if err := b.s.db.QueryRowContext(context.Background(), query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

const (
	liveSessions = `SELECT count(*) FROM tokens WHERE kind = 'session' AND deleted_at IS NULL`
	liveKeys     = `SELECT count(*) FROM tokens WHERE kind = 'api' AND deleted_at IS NULL`
	passwords    = `SELECT count(*) FROM users WHERE password_hash <> '' OR opaque_record IS NOT NULL`
	kept         = `SELECT (SELECT count(*) FROM user_factors) * 10000 + (SELECT count(*) FROM recovery_codes) * 100 + (SELECT count(*) FROM user_identities WHERE deleted_at IS NULL)`
)

func TestInvalidateSteps(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	s := b.s
	keys, stays := b.count(t, liveKeys), b.count(t, kept)
	before := b.count(t, passwords)

	plan, err := s.InvalidationPlan(ctx, StepKeys, theSettingsToken)
	if err != nil || plan.Sessions != 1 || plan.Passwords != 6 || plan.Keys != keys-1 || !plan.SettingsKey || len(plan.Owners) != 0 {
		t.Fatalf("plan: %+v %v", plan, err)
	}
	// anna, finn, mona, old, pia, vera and nobody disabled or removed
	if w := plan.Ways; w != (WaysBack{Users: 6, Provider: 1, Code: 4, Box: 1}) {
		t.Errorf("ways: %+v", w)
	}
	if b.count(t, liveSessions) != 1 || b.count(t, passwords) != before || b.count(t, liveKeys) != keys {
		t.Fatal("a plan changed something")
	}
	if _, ok, _ := s.Setting(ctx, AuthInvalidatedKey); ok {
		t.Fatal("a plan wrote a setting")
	}

	done, err := s.EndAllSessions(ctx)
	if err != nil || done.Sessions != 1 || b.count(t, liveSessions) != 0 || b.count(t, passwords) != before || b.count(t, liveKeys) != keys {
		t.Fatalf("sessions: %+v %v", done, err)
	}

	done, err = s.RemoveAllPasswords(ctx)
	if err != nil || done.Passwords != 6 || b.count(t, passwords) != 0 || b.count(t, liveKeys) != keys || b.count(t, kept) != stays {
		t.Fatalf("passwords: %+v %v", done, err)
	}
	if len(done.Owners) != 1 || done.Owners[0].Name != "anna" {
		t.Fatalf("owner codes: %+v", done.Owners)
	}
	if _, right, _, err := s.JudgeSetupCode(ctx, b.users["anna"].ID, done.Owners[0].Code, false); err != nil || !right {
		t.Errorf("the owner's code does not stand: %v %v", right, err)
	}
	if _, ok, _ := s.Setting(ctx, AuthInvalidatedKey); !ok {
		t.Error("no time of the passwords' step")
	}
	if _, ok, _ := s.Setting(ctx, KeysInvalidatedKey); ok {
		t.Error("a time of the keys' step before it")
	}
	if had, err := s.WayInEver(ctx); err != nil || !had {
		t.Errorf("the server forgot that it had a way in: %v %v", had, err)
	}
	// a second run ends the codes of the first, and makes new ones
	if again, err := s.RemoveAllPasswords(ctx); err != nil || again.Codes != 1 || again.Passwords != 0 || len(again.Owners) != 1 {
		t.Errorf("again: %+v %v", again, err)
	}

	done, err = s.EndAllKeys(ctx, theSettingsToken)
	if err != nil || done.Keys != keys-1 || !done.SettingsKey || done.Requests != 1 || b.count(t, liveKeys) != 1 || b.count(t, kept) != stays {
		t.Fatalf("keys: %+v %v", done, err)
	}
	if _, ok, err := s.TokenByHash(ctx, HashToken(theSettingsToken)); err != nil || !ok {
		t.Errorf("the settings file's key: %v %v", ok, err)
	}
	if _, ok, _ := s.TokenByHash(ctx, HashToken(b.key)); ok {
		t.Error("vera's key lives")
	}
	if _, ok, _ := s.Setting(ctx, KeysInvalidatedKey); !ok {
		t.Error("no time of the keys' step")
	}
}

// The keys' step refuses, and changes nothing, where it cannot tell the
// settings file's key; a server with none ends every key.
func TestEndAllKeysWantsTheSettingsKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	keys := b.count(t, liveKeys)
	for _, token := range []string{"", "another token"} {
		if _, err := b.s.EndAllKeys(ctx, token); !errors.Is(err, ErrSettingsKeyUnread) {
			t.Errorf("%q: %v", token, err)
		}
		if b.count(t, liveKeys) != keys || b.count(t, passwords) == 0 || b.count(t, liveSessions) != 1 {
			t.Fatalf("%q: something changed", token)
		}
	}
	s := open(t, t.TempDir())
	anna, err := s.AddUser(ctx, User{Name: "anna", Role: RoleOwner}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.AddToken(ctx, anna.ID, TokenAPI, "a key", time.Time{}); err != nil {
		t.Fatal(err)
	}
	if done, err := s.EndAllKeys(ctx, ""); err != nil || done.Keys != 1 || done.SettingsKey {
		t.Errorf("no settings key: %+v %v", done, err)
	}
	// an open server has nobody to lose anything
	if done, err := open(t, t.TempDir()).RemoveAllPasswords(ctx); err != nil || done.Passwords != 0 || len(done.Owners) != 0 {
		t.Errorf("open server: %+v %v", done, err)
	}
}

// No restore, of any scope, takes the times of the steps away or brings
// another box's.
func TestRestoreLeavesInvalidation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	without := backupDir(t, a.s)
	if err := a.s.SetSetting(ctx, AuthInvalidatedKey, time.Unix(1000, 0).UTC()); err != nil {
		t.Fatal(err)
	}
	if err := a.s.SetSetting(ctx, KeysInvalidatedKey, time.Unix(1000, 0).UTC()); err != nil {
		t.Fatal(err)
	}
	with := backupDir(t, a.s)
	at := func(s *Store, key string) string {
		raw, ok, err := s.Setting(ctx, key)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			return ""
		}
		var v time.Time
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Fatal(err)
		}
		return v.Format(time.RFC3339)
	}
	own := time.Unix(2000, 0).UTC()
	all := []string{ScopeSettings, ScopeUsers, ScopeIntegrations, ScopeCubes, ScopeHistory, ScopeIdentity}
	// every scope, alone or with those its rows name
	for _, scopes := range [][]string{{ScopeSettings}, {ScopeUsers}, {ScopeUsers, ScopeIntegrations}, {ScopeIdentity}, all} {
		for _, c := range []struct {
			from string
			mine bool
		}{{with, false}, {with, true}, {without, true}} {
			s := open(t, t.TempDir())
			want := ""
			if c.mine {
				for _, key := range []string{AuthInvalidatedKey, KeysInvalidatedKey} {
					if err := s.SetSetting(ctx, key, own); err != nil {
						t.Fatal(err)
					}
				}
				want = own.Format(time.RFC3339)
			}
			if _, err := s.Restore(ctx, RestoreSelection{Scopes: scopes, Source: c.from}); err != nil {
				t.Fatalf("%v: %v", scopes, err)
			}
			for _, key := range []string{AuthInvalidatedKey, KeysInvalidatedKey} {
				if got := at(s, key); got != want {
					t.Errorf("%v, mine %v, %s: %q, want %q", scopes, c.mine, key, got, want)
				}
			}
		}
	}
}

// AddedSince lists what came after the time and nothing before it.
func TestAddedSince(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	if _, err := b.s.Audit(ctx, AuditEntry{Action: "role.add", Target: "role:x"}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.Audit(ctx, AuditEntry{Action: "setpoint", Target: "room:1"}); err != nil {
		t.Fatal(err)
	}
	rows, audit, err := b.s.AddedSince(ctx, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, a := range rows {
		got[a.What]++
	}
	if got["user"] == 0 || got["key"] < 2 || got["provider link"] != 1 || got["integration link"] == 0 || got["second factor"] != 1 {
		t.Errorf("rows: %v", got)
	}
	if len(audit) != 1 || audit[0].Action != "role.add" {
		t.Errorf("audit: %+v", audit)
	}
	if rows, audit, err = b.s.AddedSince(ctx, time.Now().Add(time.Hour)); err != nil || len(rows)+len(audit) != 0 {
		t.Errorf("after all: %v %v %v", rows, audit, err)
	}
}
