// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"errors"
	"testing"
	"time"
)

// keyOnlyUser adds a user with a password, a second factor with its recovery
// codes, one-time code that stands in the password's place, a session and an
// API key: the three things Key only takes beside the password, made by hand,
// which the server's routes never let coexist.
func keyOnlyUser(t *testing.T, s *Store, name string) (u User, session, key string) {
	t.Helper()
	ctx := t.Context()
	u, err := s.AddUser(ctx, User{Name: name, Role: RoleOperator}, "pass-"+name+"-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetFactor(ctx, u.ID, testSecret, 0); err != nil {
		t.Fatal(err)
	}
	if err := s.SetProviderFactor(ctx, u.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.MakeSetupCode(ctx, u.ID, SetupCodeUse{ReplacesPassword: true}); err != nil {
		t.Fatal(err)
	}
	if _, session, err = s.AddSession(ctx, u.ID, "browser", time.Now().Add(time.Hour), true); err != nil {
		t.Fatal(err)
	}
	if _, key, err = s.AddKey(ctx, u.ID, KeyOptions{Label: "key"}); err != nil {
		t.Fatal(err)
	}
	return u, session, key
}

// SetKeyOnly takes the password, the second factor with its recovery codes
// (and what asks it at a provider's sign-in) and a pending one-time code, ends
// the sessions and keeps the API keys; another user's are not touched.
func TestSetKeyOnlyTakesAllThree(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	anna, session, key := keyOnlyUser(t, s, "anna")
	bert, bertSession, _ := keyOnlyUser(t, s, "bert")
	got, err := s.SetKeyOnly(ctx, "Anna", 0)
	if err != nil || !got.Factor || !got.Code {
		t.Fatalf("SetKeyOnly: %+v %v", got, err)
	}
	u, ok, err := s.User(ctx, "anna")
	if err != nil || !ok || u.HasPassword || u.HasFactor || u.AuthVersion != 1 || u.Version <= anna.Version {
		t.Errorf("the user after: %+v %v %v", u, ok, err)
	}
	if err := s.CheckPassword(ctx, "anna", "pass-anna-1"); !errors.Is(err, ErrBadPassword) {
		t.Errorf("the old password: %v", err)
	}
	if left, _ := s.RecoveryLeft(ctx, anna.ID); left != 0 {
		t.Errorf("%d recovery codes left", left)
	}
	if on, _ := s.ProviderFactor(ctx, anna.ID); on {
		t.Error("a sign-in through a provider still asks the factor")
	}
	if _, ok, _ := s.SetupCodeOf(ctx, anna.ID); ok {
		t.Error("the pending code stayed")
	}
	if _, ok, _ := s.TokenByHash(ctx, HashToken(session)); ok && mustToken(t, s, session).DeletedAt.IsZero() {
		t.Error("the session stayed")
	}
	if !mustToken(t, s, key).DeletedAt.IsZero() {
		t.Error("the API key went")
	}
	// the other user is as it was
	b, _, _ := s.User(ctx, "bert")
	if !b.HasPassword || !b.HasFactor {
		t.Errorf("bert: %+v", b)
	}
	if _, ok, _ := s.SetupCodeOf(ctx, bert.ID); !ok {
		t.Error("bert's code went")
	}
	if _, ok, _ := s.TokenByHash(ctx, HashToken(bertSession)); !ok {
		t.Error("bert's session ended")
	}
	// the second time takes nothing but is no error
	if got, err := s.SetKeyOnly(ctx, "anna", 0); err != nil || got.Factor || got.Code {
		t.Errorf("a second time: %+v %v", got, err)
	}
}

// A user with a password alone loses nothing else, and no user is
// ErrNoUser, with another user's factor and code untouched.
func TestSetKeyOnlyTakesWhatThereIs(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	plain, err := s.AddUser(ctx, User{Name: "plain", Role: RoleViewer}, "pass-plain-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.SetKeyOnly(ctx, "plain", 0)
	if err != nil || got != (Pruned{}) {
		t.Fatalf("a password alone: %+v %v", got, err)
	}
	if u, _, _ := s.User(ctx, "plain"); u.HasPassword || u.ID != plain.ID {
		t.Errorf("the password stayed: %+v", u)
	}
	// a plain setup code, with no factor: taken, and nothing else
	coded, err := s.AddUser(ctx, User{Name: "coded", Role: RoleViewer}, "pass-coded-1", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.MakeSetupCode(ctx, coded.ID, SetupCodeUse{}); err != nil {
		t.Fatal(err)
	}
	if got, err := s.SetKeyOnly(ctx, "coded", 0); err != nil || got != (Pruned{Code: true}) {
		t.Errorf("a plain code: %+v %v", got, err)
	}
	other, _, _ := keyOnlyUser(t, s, "other")
	if _, err := s.SetKeyOnly(ctx, "nobody", 0); !errors.Is(err, ErrNoUser) {
		t.Errorf("no user: %v", err)
	}
	if u, _, _ := s.User(ctx, "other"); !u.HasFactor || !u.HasPassword {
		t.Errorf("another user's: %+v", u)
	}
	if _, ok, _ := s.SetupCodeOf(ctx, other.ID); !ok {
		t.Error("another user's code went")
	}
}

// Nothing is pruned where a later statement fails: a trigger that aborts the
// code's deletion leaves the password, the factor, its codes, the code and the
// sessions as they were.
func TestSetKeyOnlyIsOneTransaction(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	anna, session, _ := keyOnlyUser(t, s, "anna")
	before, _, _ := s.User(ctx, "anna")
	if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER code_refused BEFORE DELETE ON setup_codes BEGIN SELECT RAISE(ABORT, 'refused'); END`); err != nil {
		t.Fatal(err)
	}
	if got, err := s.SetKeyOnly(ctx, "anna", 0); err == nil || got != (Pruned{}) {
		t.Fatalf("SetKeyOnly with the code's deletion refused: %+v %v", got, err)
	}
	u, _, _ := s.User(ctx, "anna")
	if !u.HasPassword || !u.HasFactor || u.Version != before.Version {
		t.Errorf("the user changed: %+v, was %+v", u, before)
	}
	if err := s.CheckPassword(ctx, "anna", "pass-anna-1"); err != nil {
		t.Errorf("the password: %v", err)
	}
	if left, _ := s.RecoveryLeft(ctx, anna.ID); left == 0 {
		t.Error("the recovery codes went")
	}
	if on, _ := s.ProviderFactor(ctx, anna.ID); !on {
		t.Error("what asks the factor at a provider went")
	}
	if _, ok, _ := s.SetupCodeOf(ctx, anna.ID); !ok {
		t.Error("the code went")
	}
	if _, ok, _ := s.TokenByHash(ctx, HashToken(session)); !ok {
		t.Error("the session ended")
	}
}
