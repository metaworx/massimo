// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"errors"
	"testing"
	"time"
)

// finish is FinishCodeSignIn of a session of an hour.
func finish(t *testing.T, s *Store, in CodeSignIn) (CodeSignedIn, error) {
	t.Helper()
	in.Label, in.Expires = "browser", time.Now().Add(time.Hour)
	return s.FinishCodeSignIn(t.Context(), in)
}

// sessionCount counts the user's sessions.
func sessionCount(t *testing.T, s *Store, userID int64) int {
	t.Helper()
	var n int
	if err := s.db.QueryRowContext(t.Context(), `SELECT count(*) FROM tokens WHERE user_id = ? AND kind = ? AND deleted_at IS NULL`, userID, TokenSession).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// The end of a sign-in spends the code it was opened with, once: it stores
// the factor, or makes the next code with the used one's flags, and makes
// the session.
func TestFinishCodeSignIn(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	anna, code, c := codeUser(t, s, "anna", SetupCodeUse{AtSignIn: true})
	done, err := finish(t, s, CodeSignIn{UserID: anna.ID, Code: c.UUID, Skip: true, Passed: true})
	if err != nil || done.Code == "" || done.Secret == "" || !done.Session.Factor || done.RecoveryCodes != nil {
		t.Fatalf("skip: %+v %v", done, err)
	}
	if !done.Next.AtSignIn || passes(t, s, anna.ID, code) || !passes(t, s, anna.ID, done.Code) {
		t.Errorf("the next code: %+v", done.Next)
	}
	for what, in := range map[string]CodeSignIn{
		"the spent code, skipped":    {UserID: anna.ID, Code: c.UUID, Skip: true},
		"the spent code, a factor":   {UserID: anna.ID, Code: c.UUID, Secret: testSecret},
		"no code, where one was had": {UserID: anna.ID, Skip: true},
	} {
		if _, err := finish(t, s, in); !errors.Is(err, ErrCodeSpent) {
			t.Errorf("%s: %v", what, err)
		}
	}
	if n := sessionCount(t, s, anna.ID); n != 1 {
		t.Errorf("%d sessions", n)
	}
	if _, has, _ := s.Factor(t.Context(), anna.ID); has || !passes(t, s, anna.ID, done.Code) {
		t.Error("a refused end changed something")
	}
	set, err := finish(t, s, CodeSignIn{UserID: anna.ID, Code: done.Next.UUID, Secret: testSecret, Step: 1, Passed: true})
	if err != nil || len(set.RecoveryCodes) != RecoveryCodeCount || set.Code != "" {
		t.Fatalf("a factor: %+v %v", set, err)
	}
	if _, has, _ := s.SetupCodeOf(t.Context(), anna.ID); has {
		t.Error("the code stayed with the factor")
	}
}

// An expired or void code ends no sign-in, and without a code only a user
// of whom none was ever made gets one.
func TestFinishCodeSignInRefused(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	now := time.Now()
	s := open(t, t.TempDir())
	s.now = func() time.Time { return now }
	anna, _, c := codeUser(t, s, "anna", SetupCodeUse{})
	now = now.Add(SetupCodeLife)
	if _, err := finish(t, s, CodeSignIn{UserID: anna.ID, Code: c.UUID, Skip: true}); !errors.Is(err, ErrCodeSpent) {
		t.Errorf("expired: %v", err)
	}
	_, c, err := s.MakeSetupCode(ctx, anna.ID, SetupCodeUse{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE setup_codes SET failures = ? WHERE uuid = ?`, FactorMaxFailures, c.UUID); err != nil {
		t.Fatal(err)
	}
	if _, err := finish(t, s, CodeSignIn{UserID: anna.ID, Code: c.UUID, Skip: true}); !errors.Is(err, ErrCodeSpent) {
		t.Errorf("void: %v", err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM setup_codes WHERE user_id = ?`, anna.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := finish(t, s, CodeSignIn{UserID: anna.ID, Secret: testSecret}); !errors.Is(err, ErrCodeSpent) {
		t.Errorf("no code, of a user who had one: %v", err)
	}
	bert, err := s.AddUser(ctx, User{Name: "bert", Role: RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	first, err := finish(t, s, CodeSignIn{UserID: bert.ID, Skip: true})
	if err != nil || first.Session.Factor || first.Next.AtSignIn || first.Next.ReplacesPassword {
		t.Fatalf("a first sign-in skipped: %+v %v", first, err)
	}
	if n := sessionCount(t, s, anna.ID); n != 0 {
		t.Errorf("%d sessions of anna", n)
	}
}
