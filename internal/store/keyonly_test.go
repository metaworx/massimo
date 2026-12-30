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
	got, err := s.SetKeyOnly(ctx, "Anna", 0, nil)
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
	if got, err := s.SetKeyOnly(ctx, "anna", 0, nil); err != nil || got.Factor || got.Code {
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
	got, err := s.SetKeyOnly(ctx, "plain", 0, nil)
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
	if got, err := s.SetKeyOnly(ctx, "coded", 0, nil); err != nil || got != (Pruned{Code: true}) {
		t.Errorf("a plain code: %+v %v", got, err)
	}
	other, _, _ := keyOnlyUser(t, s, "other")
	if _, err := s.SetKeyOnly(ctx, "nobody", 0, nil); !errors.Is(err, ErrNoUser) {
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
	if got, err := s.SetKeyOnly(ctx, "anna", 0, nil); err == nil || got != (Pruned{}) {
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

// The caller's rule is asked of the user as the transaction reads it, before
// anything is written: a role changed after the caller looked, here between
// the check made by hand and the call, refuses the removal and takes nothing
// (UpdateUser's closure has the same shape); a check that passes lets it
// through.
func TestSetKeyOnlyAsksTheCallersRuleOnTheRowWritten(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	anna, session, _ := keyOnlyUser(t, s, "anna")
	// the caller read anna as an operator, which it may remove
	errBeyond := errors.New("beyond the caller")
	may := func(c User) error {
		if c.Role != RoleOperator {
			return errBeyond
		}
		return nil
	}
	// then anna's role changed, as another request may have done meanwhile
	if _, err := s.UpdateUser(ctx, "anna", func(u *User) error { u.Role = RoleViewer; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	before, _, _ := s.User(ctx, "anna")
	if got, err := s.SetKeyOnly(ctx, "anna", 0, may); !errors.Is(err, errBeyond) || got != (Pruned{}) {
		t.Fatalf("SetKeyOnly of a user whose role changed: %+v %v", got, err)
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
	if _, ok, _ := s.SetupCodeOf(ctx, anna.ID); !ok {
		t.Error("the code went")
	}
	if _, ok, _ := s.TokenByHash(ctx, HashToken(session)); !ok {
		t.Error("the session ended")
	}
	// the role as it was: the check passes and all three go
	if _, err := s.UpdateUser(ctx, "anna", func(u *User) error { u.Role = RoleOperator; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	if got, err := s.SetKeyOnly(ctx, "anna", 0, may); err != nil || !got.Factor || !got.Code {
		t.Fatalf("SetKeyOnly of a user the check lets through: %+v %v", got, err)
	}
}

// Every removal of a password records that there was one (users.factor_begun),
// so that the user does not set a factor up as one of a provider alone; a
// user who had none is left as it was (ANALYSIS ReviewThree, M1).
func TestPasswordRemovedIsRecorded(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	for name, remove := range map[string]func(string) error{
		"set":    func(n string) error { return s.SetPassword(ctx, n, "", 0) },
		"keys":   func(n string) error { _, err := s.SetKeyOnly(ctx, n, 0, nil); return err },
		"rename": func(n string) error { _, err := s.RenameUser(ctx, n, n+"-b", "", 0); return err },
		// for everybody (massimo user remove-passwords and end-keys)
		"all":      func(string) error { _, err := s.RemoveAllPasswords(ctx); return err },
		"all-keys": func(string) error { _, err := s.EndAllKeys(ctx, ""); return err },
	} {
		for who, password := range map[string]string{name: "placeholder-pass-1", name + "-never": ""} {
			u, err := s.AddUser(ctx, User{Name: who, Role: RoleViewer}, password, 0)
			if err != nil {
				t.Fatal(err)
			}
			if err := remove(who); err != nil {
				t.Fatal(err)
			}
			if got, err := s.FactorBegun(ctx, u.ID); err != nil || got != (password != "") {
				t.Errorf("%s: recorded %v %v", who, got, err)
			}
		}
	}
}
