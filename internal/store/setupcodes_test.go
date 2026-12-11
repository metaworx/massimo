// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"
)

// codeUser is a new user without a factor, and a code of use for it.
func codeUser(t *testing.T, s *Store, name string, use SetupCodeUse) (User, string, SetupCode) {
	t.Helper()
	u, err := s.AddUser(t.Context(), User{Name: name, Role: RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	code, c, err := s.MakeSetupCode(t.Context(), u.ID, use)
	if err != nil {
		t.Fatal(err)
	}
	return u, code, c
}

// passes reports whether code is the user's good one, counting nothing.
func passes(t *testing.T, s *Store, userID int64, code string) bool {
	t.Helper()
	_, ok, _, err := s.JudgeSetupCode(t.Context(), userID, code, false)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

// A one-time code passes however it is typed, is kept so that the file
// does not give it away, and is spent once, by the uuid judged.
func TestSetupCode(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	anna, code, c := codeUser(t, s, "anna", SetupCodeUse{})
	if !regexp.MustCompile(`^[a-z2-7]{5}-[a-z2-7]{5}$`).MatchString(code) {
		t.Fatalf("code %q", code)
	}
	if d := c.ExpiresAt.Sub(c.CreatedAt); d != 7*24*time.Hour {
		t.Errorf("good for %v", d)
	}
	var key, mac string
	if err := s.db.QueryRowContext(ctx, `SELECT key, mac FROM setup_codes WHERE user_id = ?`, anna.ID).Scan(&key, &mac); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(key, sealedPrefix) || strings.Contains(mac, strings.ReplaceAll(code, "-", "")) {
		t.Errorf("kept as key %q, mac %q", key, mac)
	}
	typed := " " + strings.ToUpper(strings.ReplaceAll(code, "-", " ")) + " "
	for what, c := range map[string]string{"as shown": code, "typed otherwise": typed} {
		if !passes(t, s, anna.ID, c) {
			t.Errorf("%s: refused", what)
		}
	}
	if passes(t, s, anna.ID, "aaaaa-aaaaa") {
		t.Error("a wrong code passes")
	}
	judged, ok, _, err := s.JudgeSetupCode(ctx, anna.ID, code, true)
	if err != nil || !ok || judged.UUID != c.UUID {
		t.Fatalf("judged %v %v %v", judged, ok, err)
	}
	// judging spends nothing; spending does, once
	if !passes(t, s, anna.ID, code) {
		t.Error("spent by being judged")
	}
	for i, want := range []bool{true, false} {
		if spent, err := s.SpendSetupCode(ctx, judged.UUID); err != nil || spent != want {
			t.Errorf("spend %d: %v %v, want %v", i+1, spent, err, want)
		}
	}
	if passes(t, s, anna.ID, code) {
		t.Error("a spent code passes")
	}
}

// Where there is no good code to judge, a code is opened and compared all
// the same, once, so that the time an answer takes does not say whether a
// name has one.
func TestSetupCodeJudgedWhereThereIsNone(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	anna, code, c := codeUser(t, s, "anna", SetupCodeUse{})
	bert, err := s.AddUser(ctx, User{Name: "bert", Role: RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	judged := func(what string, userID int64) {
		t.Helper()
		before := s.codesJudged.Load()
		if passes(t, s, userID, "aaaaa-aaaaa") {
			t.Errorf("%s: a wrong code passes", what)
		}
		if n := s.codesJudged.Load() - before; n != 1 {
			t.Errorf("%s: %d codes compared, want 1", what, n)
		}
	}
	judged("a code", anna.ID)
	judged("a user without one", bert.ID)
	judged("nobody", 0)
	if spent, err := s.SpendSetupCode(ctx, c.UUID); err != nil || !spent {
		t.Fatal(spent, err)
	}
	judged("a code spent", anna.ID)
	if passes(t, s, anna.ID, code) {
		t.Error("a spent code passes")
	}
	if _, opens := s.codeMatches(decoyUUID, s.decoyKey(), "", code); !opens {
		t.Error("the decoy does not open")
	}
}

// A new code replaces the one there is, keeping what the sign-in asks of
// it; a spend that names the replaced one changes nothing.
func TestSetupCodeReplaced(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	anna, first, c := codeUser(t, s, "anna", SetupCodeUse{AtSignIn: true})
	second, next, err := s.MakeSetupCode(ctx, anna.ID, SetupCodeUse{ReplacesPassword: true})
	if err != nil {
		t.Fatal(err)
	}
	if !next.AtSignIn || !next.ReplacesPassword || next.UUID == c.UUID {
		t.Errorf("the next one: %+v", next)
	}
	if passes(t, s, anna.ID, first) || !passes(t, s, anna.ID, second) {
		t.Error("the replaced one still passes, or the new one does not")
	}
	if spent, err := s.SpendSetupCode(ctx, c.UUID); err != nil || spent || !passes(t, s, anna.ID, second) {
		t.Errorf("a spend of the replaced one: %v %v", spent, err)
	}
	var begun int
	if err := s.db.QueryRowContext(ctx, `SELECT factor_begun FROM users WHERE id = ?`, anna.ID).Scan(&begun); err != nil || begun != 1 {
		t.Errorf("factor_begun %d %v", begun, err)
	}
}

// A code ends after seven days, and after thirty wrong ones in a row; its
// row stays, so that the sign-in stays as locked as it was.
func TestSetupCodeEnds(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	now := fixedClock()()
	s, err := Open(copied(t), Options{Logger: quiet(), Now: func() time.Time { return now }})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	anna, code, _ := codeUser(t, s, "anna", SetupCodeUse{AtSignIn: true})
	now = now.Add(SetupCodeLife - time.Second)
	if !passes(t, s, anna.ID, code) {
		t.Error("refused within its time")
	}
	now = now.Add(time.Second)
	if passes(t, s, anna.ID, code) {
		t.Error("an expired code passes")
	}
	if c, ok, err := s.SetupCodeOf(ctx, anna.ID); err != nil || !ok || !c.AtSignIn || c.Good(now) {
		t.Errorf("the expired code's row: %+v %v %v", c, ok, err)
	}

	bert, code, _ := codeUser(t, s, "bert", SetupCodeUse{})
	// what is not counted voids nothing
	for range FactorMaxFailures + 1 {
		passes(t, s, bert.ID, "aaaaa-aaaaa")
	}
	for i := 1; i <= FactorMaxFailures; i++ {
		if !passes(t, s, bert.ID, code) {
			t.Fatalf("void after %d wrong ones", i-1)
		}
		_, ok, failures, err := s.JudgeSetupCode(ctx, bert.ID, "aaaaa-aaaaa", true)
		if err != nil || ok || failures != i {
			t.Fatalf("wrong one %d: %v %d %v", i, ok, failures, err)
		}
	}
	if passes(t, s, bert.ID, code) {
		t.Error("a void code passes")
	}
	if _, ok, _ := s.SetupCodeOf(ctx, bert.ID); !ok {
		t.Error("the void code's row is gone")
	}
}

// Under another opaque.key a code does not open, and does not pass.
func TestSetupCodeSealed(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	anna, code, _ := codeUser(t, s, "anna", SetupCodeUse{})
	other, err := sealBox(make([]byte, 32), "elsewhere", "x")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE setup_codes SET key = ?`, sealedPrefix+other); err != nil {
		t.Fatal(err)
	}
	if passes(t, s, anna.ID, code) {
		t.Error("passes without its key")
	}
}

// A reset drops the factor, ends the sessions, keeps the keys and gives a
// code the sign-in asks; a factor stored again takes it away, one in place
// of a password staying.
func TestResetFactorGivesACode(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	anna, _ := withFactor(t, s, "anna", 0)
	_, session, err := s.AddSession(ctx, anna.ID, "browser", time.Now().Add(time.Hour), true)
	if err != nil {
		t.Fatal(err)
	}
	_, key, err := s.AddKey(ctx, anna.ID, KeyOptions{Label: "key"})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.MakeSetupCode(ctx, anna.ID, SetupCodeUse{AtSignIn: true}); !errors.Is(err, ErrHasFactor) {
		t.Errorf("a code for a user with a factor: %v", err)
	}
	code, c, err := s.ResetFactor(ctx, anna.ID)
	if err != nil || !c.AtSignIn || c.ReplacesPassword || !passes(t, s, anna.ID, code) {
		t.Fatalf("reset: %q %+v %v", code, c, err)
	}
	if _, has, _ := s.Factor(ctx, anna.ID); has {
		t.Error("the factor stayed")
	}
	if _, ok, _ := s.TokenByHash(ctx, HashToken(session)); ok && mustToken(t, s, session).DeletedAt.IsZero() {
		t.Error("the session stayed")
	}
	if !mustToken(t, s, key).DeletedAt.IsZero() {
		t.Error("the key went")
	}
	if _, _, err := s.ResetFactor(ctx, anna.ID); !errors.Is(err, ErrNoFactor) || !passes(t, s, anna.ID, code) {
		t.Errorf("a second reset: %v", err)
	}
	if _, err := s.SetFactor(ctx, anna.ID, testSecret, 0); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s.SetupCodeOf(ctx, anna.ID); ok {
		t.Error("the code stayed beside the factor")
	}
	// one that stands for the password stays, asked beside nothing
	code, _, err = s.MakeSetupCode(ctx, anna.ID, SetupCodeUse{ReplacesPassword: true, AtSignIn: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DropFactor(ctx, anna.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetFactor(ctx, anna.ID, testSecret, 0); err != nil {
		t.Fatal(err)
	}
	if c, ok, _ := s.SetupCodeOf(ctx, anna.ID); !ok || !c.ReplacesPassword || c.AtSignIn || !passes(t, s, anna.ID, code) {
		t.Errorf("the code in place of the password: %+v %v", c, ok)
	}
}

// A user removed takes its code along.
func TestSetupCodeGoesWithItsUser(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	codeUser(t, s, "anna", SetupCodeUse{})
	if err := s.DeleteUser(t.Context(), "anna", 0); err != nil {
		t.Fatal(err)
	}
	if n := rows(t, s, "setup_codes"); n != 0 {
		t.Errorf("%d codes left", n)
	}
}

// RevokeKeys ends the user's keys and what they made, another user's key
// among that, and neither the sessions of a sign-in nor anyone else's keys.
func TestRevokeKeys(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	anna, err := s.AddUser(ctx, User{Name: "anna", Role: RoleOwner}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	bert, err := s.AddUser(ctx, User{Name: "bert", Role: RoleOwner}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	key := func(o KeyOptions, user int64) (Token, string) {
		t.Helper()
		tok, secret, err := s.AddKey(ctx, user, o)
		if err != nil {
			t.Fatal(err)
		}
		return tok, secret
	}
	first, firstSecret := key(KeyOptions{Label: "first"}, anna.ID)
	_, made := key(KeyOptions{Label: "made by it", MadeBy: first.ID}, bert.ID)
	_, other := key(KeyOptions{Label: "bert's own"}, bert.ID)
	_, session, err := s.AddSession(ctx, anna.ID, "browser", time.Now().Add(time.Hour), false)
	if err != nil {
		t.Fatal(err)
	}
	ended, err := s.RevokeKeys(ctx, anna.ID)
	if err != nil {
		t.Fatal(err)
	}
	var labels []string
	for _, k := range ended {
		labels = append(labels, k.Label)
	}
	if got := strings.Join(labels, ", "); got != "first, made by it" {
		t.Errorf("ended %q", got)
	}
	for secret, want := range map[string]bool{firstSecret: false, made: false, other: true, session: true} {
		tok, ok, err := s.TokenByHash(ctx, HashToken(secret))
		if err != nil {
			t.Fatal(err)
		}
		if live := ok && tok.DeletedAt.IsZero(); live != want {
			t.Errorf("%s: live %v, want %v", tok.Label, live, want)
		}
	}
}
