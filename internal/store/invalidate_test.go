// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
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

// The keys' step spares the one key that is the settings file's token,
// whatever the labels say, and says where the token is no live key.
func TestEndAllKeysSparesTheTokenAlone(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for _, token := range []string{"", "another token"} {
		b := newInvalidateBox(t)
		plan, err := b.s.InvalidationPlan(ctx, StepKeys, token)
		if err != nil || plan.SettingsKey || plan.SettingsKeyUnmatched != (token != "") {
			t.Fatalf("%q: plan %+v %v", token, plan, err)
		}
		if done, err := b.s.EndAllKeys(ctx, token); err != nil || done.SettingsKey || b.count(t, liveKeys) != 0 {
			t.Errorf("%q: %+v %v", token, done, err)
		}
	}
	b := newInvalidateBox(t)
	// a key somebody gave the settings file's label, and one that is the
	// file's token under another
	if _, _, err := b.s.AddToken(ctx, b.users["vera"].ID, TokenAPI, BootstrapLabel, time.Time{}); err != nil {
		t.Fatal(err)
	}
	_, other, err := b.s.AddToken(ctx, b.users["vera"].ID, TokenAPI, "a label of its own", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	done, err := b.s.EndAllKeys(ctx, other)
	if err != nil || !done.SettingsKey || done.SettingsKeyUnmatched || b.count(t, liveKeys) != 1 {
		t.Fatalf("%+v %v", done, err)
	}
	if _, ok, err := b.s.TokenByHash(ctx, HashToken(other)); err != nil || !ok {
		t.Errorf("the token's key: %v %v", ok, err)
	}
	// an open server has nobody to lose anything
	if done, err := open(t, t.TempDir()).RemoveAllPasswords(ctx); err != nil || done.Passwords != 0 || len(done.Owners) != 0 {
		t.Errorf("open server: %+v %v", done, err)
	}
}

// What the settings file's key made goes with every other key: a key it
// made and a session made from it.
func TestEndAllKeysEndsWhatTheSettingsKeyMade(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	key, ok, err := b.s.TokenByHash(ctx, HashToken(theSettingsToken))
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	_, child, err := b.s.AddKey(ctx, key.UserID, KeyOptions{Label: "made by the file's", Maker: key})
	if err != nil {
		t.Fatal(err)
	}
	_, session, err := b.s.AddKeySessionAs(ctx, key, "from the file's", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.EndAllKeys(ctx, theSettingsToken); err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{child, session} {
		if _, ok, _ := b.s.TokenByHash(ctx, HashToken(secret)); ok {
			t.Error("a descendant of the settings file's key lives")
		}
	}
}

// The sessions' step empties the handovers and removes the sessions' push
// subscriptions.
func TestEndAllSessionsEndsHandoversAndPush(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	session, _, err := b.s.AddToken(ctx, b.users["vera"].ID, TokenSession, "another", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.s.SetHandover(ctx, session.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.s.AddPushSubscription(ctx, PushSubscription{UserID: b.users["vera"].ID, TokenID: session.ID, Endpoint: "https://push.example.invalid/one", P256dh: "k", Auth: "a"}); err != nil {
		t.Fatal(err)
	}
	const handovers = `SELECT count(*) FROM tokens WHERE handover_hash IS NOT NULL`
	const subscriptions = `SELECT count(*) FROM push_subscriptions`
	if b.count(t, handovers) != 1 || b.count(t, subscriptions) != 1 {
		t.Fatal("nothing to end")
	}
	if done, err := b.s.EndAllSessions(ctx); err != nil || done.Subscriptions != 1 || b.count(t, handovers) != 0 || b.count(t, subscriptions) != 0 {
		t.Errorf("%+v %v", done, err)
	}
}

// A request approved and not collected yields no key after the keys' step.
func TestEndAllKeysClosesAnApprovedRequest(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	req, err := b.s.AddIntegrationRequest(ctx, haRequest(instanceB), "M4N7QZ")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.ApproveIntegration(ctx, req.UUID, []string{"read"}, "", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.EndAllKeys(ctx, theSettingsToken); err != nil {
		t.Fatal(err)
	}
	if key, _, err := b.s.CollectIntegrationKey(ctx, req.UUID, "M4N7QZ"); !errors.Is(err, ErrRequestGone) || key != "" {
		t.Errorf("the collection: %v", err)
	}
}

// The row and the lines of a step are written in its transaction: where
// one cannot be, nothing of the step is, and no row of it stays.
func TestStepRecordInItsTransaction(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	const rows = `SELECT count(*) FROM audit WHERE action = 'auth.test'`
	const lines = `SELECT count(*) FROM log WHERE kind = 'test_step'`
	sessions, had, keys := b.count(t, liveSessions), b.count(t, passwords), b.count(t, liveKeys)
	line := Event{Kind: "test_step", Source: "server", Level: LevelWarn, Data: []byte(`{}`)}
	broken := line
	broken.EffectiveUserID = 1 << 40 // no such user
	for what, rec := range map[string]StepRecord{
		"the audit row": func(Invalidation) (AuditEntry, []Event) {
			return AuditEntry{Action: "auth.test", Result: "bogus"}, []Event{line}
		},
		"a log line": func(Invalidation) (AuditEntry, []Event) {
			return AuditEntry{Action: "auth.test"}, []Event{line, broken}
		},
	} {
		if _, err := b.s.EndAllKeys(ctx, theSettingsToken, rec); err == nil {
			t.Fatalf("%s not written, and no error", what)
		}
		if b.count(t, liveSessions) != sessions || b.count(t, passwords) != had || b.count(t, liveKeys) != keys || b.count(t, rows)+b.count(t, lines) != 0 {
			t.Fatalf("%s not written: something changed", what)
		}
		if _, ok, _ := b.s.Setting(ctx, AuthInvalidatedKey); ok {
			t.Fatalf("%s not written: the step's time stayed", what)
		}
	}
	rec := func(done Invalidation) (AuditEntry, []Event) {
		return AuditEntry{Action: "auth.test"}, []Event{line}
	}
	if _, err := b.s.InvalidationPlan(ctx, StepKeys, theSettingsToken); err != nil || b.count(t, rows) != 0 {
		t.Fatal("a plan wrote a row", err)
	}
	if _, err := b.s.EndAllSessions(ctx, rec); err != nil || b.count(t, rows) != 1 || b.count(t, lines) != 1 {
		t.Errorf("the step's row and line: %d %d %v", b.count(t, rows), b.count(t, lines), err)
	}
}

// The times of the steps only go forward, by a second at least: within
// one second, and with a clock that went backwards.
func TestInvalidationTimesGoForward(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	now := time.Date(2026, 12, 26, 12, 0, 0, 500, time.UTC)
	s.now = func() time.Time { return now }
	at := func(key string) (v time.Time) {
		t.Helper()
		raw, ok, err := s.Setting(ctx, key)
		if err != nil || !ok {
			t.Fatal(key, ok, err)
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	var last [2]time.Time
	for i, clock := range []time.Time{now, now, now.Add(-24 * time.Hour), now.Add(time.Hour)} {
		now = clock
		if _, err := s.EndAllKeys(ctx, ""); err != nil {
			t.Fatal(err)
		}
		for n, key := range []string{AuthInvalidatedKey, KeysInvalidatedKey} {
			got := at(key)
			if i > 0 && !got.After(last[n]) {
				t.Errorf("run %d, %s: %v after %v", i, key, got, last[n])
			}
			last[n] = got
		}
	}
	if want := now.Truncate(time.Second); !last[0].Equal(want) {
		t.Errorf("a clock ahead again: %v, want %v", last[0], want)
	}
}

// A step is no change of a user's: who was changed since is still whom
// somebody changed.
func TestStepLeavesUsersUnchanged(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	now := time.Now().Add(time.Hour)
	b.s.now = func() time.Time { return now }
	since := now.Add(-time.Minute)
	if _, err := b.s.UpdateUser(ctx, "vera", func(u *User) error { u.Role = RoleManager; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Minute)
	if _, err := b.s.EndAllKeys(ctx, theSettingsToken); err != nil {
		t.Fatal(err)
	}
	rows, _, err := b.s.AddedSince(ctx, since)
	if err != nil {
		t.Fatal(err)
	}
	var users []string
	for _, a := range rows {
		if a.What == "user" {
			users = append(users, a.User)
		}
	}
	if len(users) != 1 || users[0] != "vera" {
		t.Errorf("users changed since: %v", users)
	}
}

// No restore, of any scope, takes the times of the steps away or replaces
// them; a store that holds none takes the backup's.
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
		}{{with, false}, {with, true}, {without, true}, {without, false}} {
			s := open(t, t.TempDir())
			// a store that holds no time takes the backup's
			want := ""
			if c.from == with {
				want = time.Unix(1000, 0).UTC().Format(time.RFC3339)
			}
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
	more := append([]string{"capability.disable", "capability.second_factor", "maintenance.enter", "maintenance.off", "pairing.start", "pairing.stop"}, AuditedActions...)
	// a test mail and a request for a reset change neither an account nor
	// the mail settings
	for _, a := range []string{"mail.test", "password_reset.request"} {
		if _, err := b.s.Audit(ctx, AuditEntry{Action: a, Target: "server"}); err != nil {
			t.Fatal(err)
		}
	}
	for _, a := range more {
		if _, err := b.s.Audit(ctx, AuditEntry{Action: a, Target: "server"}); err != nil {
			t.Fatal(err)
		}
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
	var actions []string
	for _, e := range audit {
		actions = append(actions, e.Action)
	}
	if want := append([]string{"role.add"}, more...); !slices.Equal(actions, want) {
		t.Errorf("audit: %+v", audit)
	}
	for _, a := range []string{"mail.update", "mail.dismiss", "mail_link.redeem", "password_reset.redeem", "auth.confirm_addresses"} {
		if !slices.Contains(actions, a) {
			t.Errorf("%s is not listed", a)
		}
	}
	if rows, audit, err = b.s.AddedSince(ctx, time.Now().Add(time.Hour)); err != nil || len(rows)+len(audit) != 0 {
		t.Errorf("after all: %v %v %v", rows, audit, err)
	}
}

// The page's two steps spare who presses (AP IncidentTools v1.3, Block 7):
// the session stays, and at the passwords' step its user signs in with the
// new password written in the step, and with no other; the owners' codes,
// the counts and the ways back leave that user out.
func TestInvalidateStepsSparing(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	s := b.s
	anna := b.users["anna"]
	if _, err := s.AddUserOpaque(ctx, User{Name: "olga", Role: RoleOwner}, "olga's secret", 0); err != nil {
		t.Fatal(err)
	}
	add := func(label string) (Token, string) {
		tok, secret, err := s.AddToken(ctx, anna.ID, TokenSession, label, time.Now().Add(time.Hour))
		if err != nil {
			t.Fatal(err)
		}
		return tok, secret
	}
	mine, secret := add("presses")
	_, other := add("elsewhere")
	if _, _, err := s.AddPushSubscription(ctx, PushSubscription{UserID: anna.ID, TokenID: mine.ID, Endpoint: "https://push.example.invalid/mine", P256dh: "k", Auth: "a"}); err != nil {
		t.Fatal(err)
	}
	// a code of one's own that stands in place of the password: the new
	// password ends it as a change of it does
	if _, _, err := s.MakeSetupCode(ctx, anna.ID, SetupCodeUse{ReplacesPassword: true}); err != nil {
		t.Fatal(err)
	}
	alive := func(secret string) bool {
		_, ok, err := s.TokenByHash(ctx, HashToken(secret))
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	spare := Spare{Session: mine.ID, User: anna.ID}

	plan, err := s.InvalidationPlanSparing(ctx, StepPasswords, spare)
	// seven with a password but anna; vera's session and anna's other one
	if err != nil || plan.Sessions != 2 || plan.Passwords != 6 || plan.Codes != 0 || plan.Subscriptions != 0 {
		t.Fatalf("plan: %+v %v", plan, err)
	}
	if w := plan.Ways; w != (WaysBack{Users: 6, Provider: 1, Code: 4, Box: 1}) {
		t.Errorf("ways: %+v", w)
	}

	done, err := s.EndAllSessionsSparing(ctx, spare)
	if err != nil || done.Sessions != 2 || done.Subscriptions != 0 || !alive(secret) || alive(other) || alive(b.session) || b.count(t, `SELECT count(*) FROM push_subscriptions`) != 1 {
		t.Fatalf("sessions: %+v %v", done, err)
	}

	pw, err := s.RecordPassword(newTestClient(t).register(s, "anna", "a new secret of anna's"), OpaqueKSF)
	if err != nil {
		t.Fatal(err)
	}
	// nothing without a password, with a password that changed meanwhile,
	// or for a session that is gone
	had := b.count(t, passwords)
	if _, err := s.RemoveAllPasswordsSparing(ctx, spare); err == nil {
		t.Error("a user spared with no new password")
	}
	spare.Password = &pw
	stale := spare
	stale.Expect = &PasswordState{}
	if _, err := s.RemoveAllPasswordsSparing(ctx, stale); !errors.Is(err, ErrPasswordChanged) {
		t.Errorf("a password changed meanwhile: %v", err)
	}
	gone := spare
	gone.Session = mine.ID + 1
	if _, err := s.RemoveAllPasswordsSparing(ctx, gone); !errors.Is(err, ErrSpareGone) {
		t.Errorf("a session that ended: %v", err)
	}
	// who is no owner is spared nothing
	other2 := spare
	other2.User = b.users["mona"].ID
	if _, err := s.RemoveAllPasswordsSparing(ctx, other2); !errors.Is(err, ErrSpareGone) {
		t.Errorf("a user who is no owner: %v", err)
	}
	if b.count(t, passwords) != had || !signsIn(t, s, "anna", "anna's secret") || !alive(secret) || b.count(t, liveSessions) != 1 {
		t.Fatal("a refused step changed something")
	}

	done, err = s.RemoveAllPasswordsSparing(ctx, spare)
	if err != nil || done.Passwords != 6 || b.count(t, passwords) != 1 || !alive(secret) {
		t.Fatalf("passwords: %+v %v", done, err)
	}
	if len(done.Owners) != 1 || done.Owners[0].Name != "olga" {
		t.Fatalf("owner codes: %+v", done.Owners)
	}
	if !signsIn(t, s, "anna", "a new secret of anna's") || signsIn(t, s, "anna", "anna's secret") || signsIn(t, s, "olga", "olga's secret") || signsIn(t, s, "mona", "mona's secret") {
		t.Error("who signs in with what after the step")
	}
	if c, ok, err := s.SetupCodeOf(ctx, anna.ID); err != nil || (ok && c.ExpiresAt.After(time.Now())) {
		t.Errorf("one's own code stands beside the new password: %+v %v", c, err)
	}
	// one who had a password waits for nothing before changing the mail
	// settings
	if from, err := s.PasswordMailFrom(ctx, anna.ID); err != nil || !from.IsZero() {
		t.Errorf("a wait after one's own change: %v %v", from, err)
	}
	if _, err := s.InvalidationPlanSparing(ctx, StepKeys, spare); err == nil {
		t.Error("the keys' step sparing")
	}
}
