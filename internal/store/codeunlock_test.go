// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"errors"
	"testing"
	"time"
)

// A code unlocks the session it was judged for once: a spent, replaced or
// expired one changes nothing, nor does a session that has ended.
func TestUnlockWithCode(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	anna, _, c := codeUser(t, s, "anna", SetupCodeUse{})
	session := func() Token {
		t.Helper()
		tok, _, err := s.AddSession(t.Context(), anna.ID, "browser", time.Now().Add(time.Hour), false)
		if err != nil {
			t.Fatal(err)
		}
		return tok
	}
	marked := func(id int64) bool {
		t.Helper()
		var m bool
		if err := s.db.QueryRowContext(t.Context(), `SELECT factor FROM tokens WHERE id = ?`, id).Scan(&m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	first, second := session(), session()
	code, next, err := s.UnlockWithCode(t.Context(), anna.ID, first.ID, c.UUID)
	if err != nil || !marked(first.ID) || !passes(t, s, anna.ID, code) {
		t.Fatal(code, next, err)
	}
	if _, _, err := s.UnlockWithCode(t.Context(), anna.ID, second.ID, c.UUID); !errors.Is(err, ErrCodeSpent) {
		t.Errorf("the spent code: %v", err)
	}
	if _, _, err := s.UnlockWithCode(t.Context(), anna.ID, second.ID+100, next.UUID); !errors.Is(err, ErrNoToken) {
		t.Errorf("a session that is not: %v", err)
	}
	if marked(second.ID) || !passes(t, s, anna.ID, code) {
		t.Error("a refused unlock changed something")
	}
	if _, err := s.db.ExecContext(t.Context(), `UPDATE setup_codes SET expires_at = ? WHERE user_id = ?`, formatTime(time.Now().Add(-time.Minute)), anna.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.UnlockWithCode(t.Context(), anna.ID, second.ID, next.UUID); !errors.Is(err, ErrCodeSpent) || marked(second.ID) {
		t.Errorf("an expired code: %v", err)
	}
}

// A factor set up with a code is stored only while that code serves.
func TestSetFactorWithCode(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	anna, _, old := codeUser(t, s, "anna", SetupCodeUse{})
	_, c, err := s.MakeSetupCode(t.Context(), anna.ID, SetupCodeUse{})
	if err != nil {
		t.Fatal(err)
	}
	has := func() bool {
		t.Helper()
		_, has, err := s.Factor(t.Context(), anna.ID)
		if err != nil {
			t.Fatal(err)
		}
		return has
	}
	if _, err := s.SetFactorWithCode(t.Context(), anna.ID, testSecret, 1, old.UUID); !errors.Is(err, ErrCodeSpent) || has() {
		t.Errorf("a replaced code: %v", err)
	}
	if _, err := s.db.ExecContext(t.Context(), `UPDATE setup_codes SET expires_at = ? WHERE user_id = ?`, formatTime(time.Now().Add(-time.Minute)), anna.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetFactorWithCode(t.Context(), anna.ID, testSecret, 1, c.UUID); !errors.Is(err, ErrCodeSpent) || has() {
		t.Errorf("an expired code: %v", err)
	}
	_, c, err = s.MakeSetupCode(t.Context(), anna.ID, SetupCodeUse{})
	if err != nil {
		t.Fatal(err)
	}
	codes, err := s.SetFactorWithCode(t.Context(), anna.ID, testSecret, 1, c.UUID)
	if err != nil || len(codes) != RecoveryCodeCount || !has() {
		t.Fatal(codes, err)
	}
	if _, had, _ := s.SetupCodeOf(t.Context(), anna.ID); had {
		t.Error("the code stayed")
	}
}
