// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The one-time codes (AP SecondFactor v1.12, Block 14; docs/store.md
// section 6, "The second factor"): a user has one at most, a new one
// replacing it under a new uuid, which names that one code. A code is kept
// as its HMAC-SHA-256 under random bytes of its row's own, which are sealed
// under opaque.key, so that a copy of massimo.db cannot be searched. It
// passes once within its life, and is spent only by what it served
// (SpendSetupCode), which names the uuid judged: an attempt that fails, or
// a code replaced meanwhile, spends nothing. A code that expired, or that
// FactorMaxFailures wrong ones in a row made void, leaves its row, so that
// a sign-in stays as locked as it was until another is made.

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"
)

// SetupCodeLife is how long a one-time code is good for where no other life
// is asked; SetupCodeMinLife and SetupCodeMaxLife bound the life one may be
// asked (AP Apartments v1.6, D40-A).
const (
	SetupCodeLife    = 7 * 24 * time.Hour
	SetupCodeMinLife = time.Hour
	SetupCodeMaxLife = 30 * 24 * time.Hour
)

// SetupCodeUse says what a user's sign-in asks of its code. A new code
// keeps AtSignIn and ReplacesPassword of the one it replaces, never its
// life: each code has its own.
type SetupCodeUse struct {
	// AtSignIn: the sign-in asks the password and the code, as after a
	// reset of the factor.
	AtSignIn bool
	// ReplacesPassword: the code signs in in place of a password, as a new
	// user's or one given for a forgotten password.
	ReplacesPassword bool
	// Life is how long a new code is good for, SetupCodeLife where zero. A
	// code read from the store has none.
	Life time.Duration
}

// SetupCode is a user's one-time code, the code itself aside.
type SetupCode struct {
	SetupCodeUse
	UUID      string
	UserID    int64
	ExpiresAt time.Time
	// Failures counts the wrong codes in a row.
	Failures  int
	CreatedAt time.Time
}

// Good reports whether the code can still pass at now: it has neither
// expired nor been made void by wrong ones.
func (c SetupCode) Good(now time.Time) bool {
	return now.Before(c.ExpiresAt) && c.Failures < FactorMaxFailures
}

// MakeSetupCode makes a new one-time code for the user, in place of any it
// had, and returns it, shown once and never stored, as xxxxx-xxxxx. A user
// with a factor has a code only in place of a password: ErrHasFactor for
// any other. ErrNoUser for no user or a removed one, ErrIntegrationUser for
// an integration's, which signs in by neither.
func (s *Store) MakeSetupCode(ctx context.Context, userID int64, use SetupCodeUse) (string, SetupCode, error) {
	if err := s.writable(); err != nil {
		return "", SetupCode{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", SetupCode{}, fmt.Errorf("store: one-time code of user %d: %w", userID, err)
	}
	defer tx.Rollback()
	code, c, err := s.makeSetupCode(ctx, tx, userID, use)
	if err != nil {
		return "", SetupCode{}, err
	}
	if err := tx.Commit(); err != nil {
		return "", SetupCode{}, fmt.Errorf("store: one-time code of user %d: %w", userID, err)
	}
	return code, c, nil
}

// makeSetupCode is MakeSetupCode within tx.
func (s *Store) makeSetupCode(ctx context.Context, tx *sql.Tx, userID int64, use SetupCodeUse) (string, SetupCode, error) {
	failed := func(err error) (string, SetupCode, error) {
		return "", SetupCode{}, fmt.Errorf("store: one-time code of user %d: %w", userID, err)
	}
	var integration sql.NullInt64
	var hasFactor bool
	var accountEnds sql.NullString
	err := tx.QueryRowContext(ctx, `SELECT integration_id, EXISTS (SELECT 1 FROM user_factors f WHERE f.user_id = u.id), expires_at FROM users u WHERE u.id = ? AND u.deleted_at IS NULL`, userID).
		Scan(&integration, &hasFactor, &accountEnds)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return "", SetupCode{}, fmt.Errorf("%w: %d", ErrNoUser, userID)
	case err != nil:
		return failed(err)
	case integration.Valid:
		return "", SetupCode{}, ErrIntegrationUser
	}
	old, had, err := setupCodeIn(ctx, tx, userID)
	if err != nil {
		return failed(err)
	}
	if had {
		use.AtSignIn = use.AtSignIn || old.AtSignIn
		use.ReplacesPassword = use.ReplacesPassword || old.ReplacesPassword
	}
	if hasFactor && !use.ReplacesPassword {
		return "", SetupCode{}, ErrHasFactor
	}
	var b [recoveryCodeLen]byte
	rand.Read(b[:])
	for i, v := range b {
		// 32 divides 256, so each character is as likely as the others.
		b[i] = recoveryAlphabet[int(v)%len(recoveryAlphabet)]
	}
	code := string(b[:])
	key := make([]byte, recoveryKeySize)
	rand.Read(key)
	now := s.now()
	life := use.Life
	if life == 0 {
		life = SetupCodeLife
	}
	// The code ends with the account where that is sooner, however short
	// that makes it.
	expires := now.Add(life)
	if end := parseTime(accountEnds); !end.IsZero() && end.Before(expires) {
		expires = end
	}
	use.Life = 0
	c := SetupCode{SetupCodeUse: use, UUID: newUUID(), UserID: userID, CreatedAt: now, ExpiresAt: expires}
	sealed, err := s.sealSecret(c.UUID, string(key))
	if err != nil {
		return failed(err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM setup_codes WHERE user_id = ?`, userID); err != nil {
		return failed(err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO setup_codes (user_id, uuid, key, mac, expires_at, at_sign_in, replaces_password, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, c.UUID, sealed, recoveryMAC(key, code), formatTime(c.ExpiresAt), use.AtSignIn, use.ReplacesPassword, formatTime(now)); err != nil {
		return failed(err)
	}
	if err := s.beginFactor(ctx, tx, userID); err != nil {
		return failed(err)
	}
	return code[:recoveryCodeLen/2] + "-" + code[recoveryCodeLen/2:], c, nil
}

// setupCodeIn reads the user's code in q, the database or a transaction,
// and whether it has one.
func setupCodeIn(ctx context.Context, q queryer, userID int64) (SetupCode, bool, error) {
	c := SetupCode{UserID: userID}
	var expires, created sql.NullString
	err := q.QueryRowContext(ctx, `SELECT uuid, expires_at, failures, at_sign_in, replaces_password, created_at FROM setup_codes WHERE user_id = ?`, userID).
		Scan(&c.UUID, &expires, &c.Failures, &c.AtSignIn, &c.ReplacesPassword, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return SetupCode{}, false, nil
	}
	if err != nil {
		return SetupCode{}, false, err
	}
	c.ExpiresAt, c.CreatedAt = parseTime(expires), parseTime(created)
	return c, true, nil
}

// SetupCodeOf returns the user's one-time code, and whether it has one,
// good or not.
func (s *Store) SetupCodeOf(ctx context.Context, userID int64) (SetupCode, bool, error) {
	c, ok, err := setupCodeIn(ctx, s.db, userID)
	if err != nil {
		return SetupCode{}, false, fmt.Errorf("store: one-time code of user %d: %w", userID, err)
	}
	return c, ok, nil
}

// JudgeSetupCode reports whether code, however it was typed, is the user's
// good one, and returns that one, for SpendSetupCode to name. It spends
// nothing. With count, a wrong code counts against the one there is, and
// FactorMaxFailures in a row make that void; failures is the count with
// it, 0 where nothing was counted. A user without a code, an expired or
// void one and a key that does not open are all just not right; where there
// is no good code, a user ID of nobody included, the same is read, opened
// and compared as where there is one, so that the time an answer takes does
// not tell.
func (s *Store) JudgeSetupCode(ctx context.Context, userID int64, code string, count bool) (c SetupCode, ok bool, failures int, err error) {
	if err := s.writable(); err != nil {
		return SetupCode{}, false, 0, err
	}
	failed := func(err error) (SetupCode, bool, int, error) {
		return SetupCode{}, false, 0, fmt.Errorf("store: one-time code of user %d: %w", userID, err)
	}
	c, has, err := setupCodeIn(ctx, s.db, userID)
	if err != nil {
		return failed(err)
	}
	good := has && c.Good(s.now())
	if !good {
		c.UUID = decoyUUID // no row has it
	}
	var sealed, mac string
	err = s.db.QueryRowContext(ctx, `SELECT key, mac FROM setup_codes WHERE uuid = ?`, c.UUID).Scan(&sealed, &mac)
	if !good && (err == nil || errors.Is(err, sql.ErrNoRows)) {
		s.codeMatches(decoyUUID, s.decoyKey(), "", code)
		return SetupCode{}, false, 0, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return SetupCode{}, false, 0, nil // replaced meanwhile
	}
	if err != nil {
		return failed(err)
	}
	matches, opens := s.codeMatches(c.UUID, sealed, mac, code)
	if !opens {
		return SetupCode{}, false, 0, nil
	}
	if matches {
		return c, true, 0, nil
	}
	if !count {
		return SetupCode{}, false, 0, nil
	}
	err = s.db.QueryRowContext(ctx, `UPDATE setup_codes SET failures = failures + 1 WHERE uuid = ? RETURNING failures`, c.UUID).Scan(&failures)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return failed(err)
	}
	return SetupCode{}, false, failures, nil
}

// codeMatches opens the sealed key of the row uuid, which opens reports,
// and says whether code is the one mac was made of under it.
func (s *Store) codeMatches(uuid, sealed, mac, code string) (matches, opens bool) {
	s.codesJudged.Add(1)
	key, opens := s.openFactorBox(uuid, sealed)
	if !opens || len(key) != recoveryKeySize {
		return false, false
	}
	return hmac.Equal([]byte(recoveryMAC(key, code)), []byte(mac)), true
}

// decoyUUID names the row of a code that is none (decoyKey).
const decoyUUID = "decoy"

// decoyKey is a key sealed as a code's row has one, made once; "" where it
// cannot be sealed, as no code's could.
func (s *Store) decoyKey() string {
	s.decoyOnce.Do(func() {
		key := make([]byte, recoveryKeySize)
		rand.Read(key)
		s.decoy, _ = s.sealSecret(decoyUUID, string(key))
	})
	return s.decoy
}

// SpendSetupCode takes away the code of the uuid judged: true where it was
// still the user's, so that one code serves once however many requests
// bring it; false where it has been spent or replaced, nothing changed.
func (s *Store) SpendSetupCode(ctx context.Context, uuid string) (bool, error) {
	if err := s.writable(); err != nil {
		return false, err
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM setup_codes WHERE uuid = ?`, uuid)
	if err != nil {
		return false, fmt.Errorf("store: one-time code %s: %w", uuid, err)
	}
	n, _ := res.RowsAffected()
	return n == 1, nil
}

// ResetFactor takes the user's factor away as someone else's reset does,
// in one transaction: the factor and its recovery codes go, the sessions
// end, API keys stay, and the user gets a one-time code that the next
// sign-in asks beside the password, returned to be shown once.
// ErrNoFactor where the user has none, and nothing is done.
func (s *Store) ResetFactor(ctx context.Context, userID int64) (string, SetupCode, error) {
	if err := s.writable(); err != nil {
		return "", SetupCode{}, err
	}
	failed := func(err error) (string, SetupCode, error) {
		return "", SetupCode{}, fmt.Errorf("store: second factor of user %d: %w", userID, err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	had, err := dropFactor(ctx, tx, userID)
	if err != nil {
		return failed(err)
	}
	if !had {
		return "", SetupCode{}, ErrNoFactor
	}
	if err := s.revokeSessions(ctx, tx, userID); err != nil {
		return "", SetupCode{}, err
	}
	code, c, err := s.makeSetupCode(ctx, tx, userID, SetupCodeUse{AtSignIn: true})
	if err != nil {
		return "", SetupCode{}, err
	}
	if err := s.dropResetLinks(ctx, tx, userID); err != nil {
		return failed(err)
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return code, c, nil
}

// factorStored settles in tx the user's code once a factor is stored: it
// goes, unless it stands in place of the password, which a factor does not
// give; the sign-in then asks no code beside the password any more.
func factorStored(ctx context.Context, tx *sql.Tx, userID int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM setup_codes WHERE user_id = ? AND replaces_password = 0`, userID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE setup_codes SET at_sign_in = 0 WHERE user_id = ?`, userID)
	return err
}

// RevokeKeys revokes the user's API keys, each as RevokeToken revokes one,
// its sessions and heirs with it, in one transaction, the settings file's
// key excepted, and returns every key it ended, the heirs of other users
// among them, oldest first: what a reset of a second factor offers beside
// it (AP SecondFactor v1.12, Block 14, D99-A).
func (s *Store) RevokeKeys(ctx context.Context, userID int64) ([]Token, error) {
	if err := s.writable(); err != nil {
		return nil, err
	}
	failed := func(err error) ([]Token, error) {
		return nil, fmt.Errorf("store: keys of user %d: %w", userID, err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	ended, err := s.revokeKeysIn(ctx, tx, userID)
	if err != nil {
		return failed(err)
	}
	var out []Token
	for _, id := range ended {
		t := Token{ID: id, Kind: TokenAPI}
		if err := tx.QueryRowContext(ctx, `SELECT user_id, uuid, label FROM tokens WHERE id = ?`, id).Scan(&t.UserID, &t.UUID, &t.Label); err != nil {
			return failed(err)
		}
		out = append(out, t)
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return out, nil
}

// revokeKeysIn revokes within tx the API keys of a user but the settings
// file's, with the keys they made, and returns the ids it ended, ascending.
func (s *Store) revokeKeysIn(ctx context.Context, tx *sql.Tx, userID int64) ([]int64, error) {
	rows, err := tx.QueryContext(ctx, `SELECT id FROM tokens WHERE user_id = ? AND kind = ? AND deleted_at IS NULL AND hash <> ? ORDER BY id`,
		userID, TokenAPI, s.settingsHash())
	if err != nil {
		return nil, err
	}
	var own []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		own = append(own, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var ended []int64
	for _, id := range own {
		if slices.Contains(ended, id) {
			continue // an heir of an earlier one
		}
		heirs, err := s.revokeToken(ctx, tx, id)
		if err != nil {
			return nil, err
		}
		ended = append(append(ended, id), heirs...)
	}
	slices.Sort(ended)
	return ended, nil
}
