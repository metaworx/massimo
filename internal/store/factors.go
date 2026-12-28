// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The second factor (docs/store.md section 6, "The second factor"; AP
// SecondFactor v1.1, Block 1): a user's TOTP factor, one at most, and its
// recovery codes. The secret of the codes is sealed (secret.go), and so
// is a key of the factor's own, 32 random bytes, under which each
// recovery code is kept as its HMAC-SHA-256 (D65-B): a copy of
// massimo.db alone holds neither the secret nor anything a recovery code,
// of about 50 bits, could be searched against. The store computes no
// TOTP code: the caller checks one against Factor.Secret and then takes
// its time step (UseStep), which the store gives once. What judges or
// counts a code names the factor the caller read, by its uuid: a factor
// reset and set again since is another, which a code of the old secret
// neither passes nor counts against.

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// FactorTOTP is the kind of a factor of time-based codes (RFC 6238), the
// one kind there is.
const FactorTOTP = "totp"

// FactorMaxFailures is the number of wrong codes in a row at which a
// factor takes recovery codes alone, until a right one or a reset (AP
// SecondFactor, D75-C).
const FactorMaxFailures = 30

// RecoveryCodeCount is the number of recovery codes a factor is given.
const RecoveryCodeCount = 10

// minFactorSecret is the least a factor's secret holds, in bytes: the 128
// bits RFC 4226 requires.
const minFactorSecret = 16

// recoveryKeySize is the size of the key of a factor's recovery codes.
const recoveryKeySize = 32

// A recovery code is recoveryCodeLen characters of recoveryAlphabet,
// five bits each, shown in two halves.
const (
	recoveryAlphabet = "abcdefghijklmnopqrstuvwxyz234567"
	recoveryCodeLen  = 10
)

// Errors of the second factor.
var (
	ErrNoFactor  = errors.New("store: no such second factor")
	ErrHasFactor = errors.New("store: the user has a second factor already")
	// ErrFactorLost is a factor whose sealed key does not open: opaque.key
	// lost, or another store's. Its codes cannot be judged; the factor is
	// to be reset (DropFactor).
	ErrFactorLost = errors.New("store: the second factor's key does not open with this identity.key")
)

// Factor is a user's second factor.
type Factor struct {
	ID     int64
	UUID   string
	UserID int64
	Kind   string // FactorTOTP
	// Secret is the secret of the codes, nil where SecretLost. It is
	// never logged and leaves the server only at the enrolment.
	Secret []byte
	// SecretLost says that the sealed secret does not open: no code can
	// be checked.
	SecretLost bool
	// LastStep is the newest time step a code was taken for; UseStep
	// takes only a newer one.
	LastStep int64
	// Failures counts the wrong codes in a row.
	Failures  int
	CreatedAt time.Time
	Version   int64
}

// CodesClosed reports whether the factor takes recovery codes alone,
// FactorMaxFailures wrong codes having come in a row.
func (f Factor) CodesClosed() bool { return f.Failures >= FactorMaxFailures }

// openFactorBox opens a sealed column of a factor, whose additional data
// is the row's uuid. Only a sealed value is taken: no factor was ever
// written plain, so a plain one was put there past the store.
func (s *Store) openFactorBox(uuid, kept string) ([]byte, bool) {
	if !strings.HasPrefix(kept, sealedPrefix) {
		return nil, false
	}
	plain, lost := s.openSecret(uuid, kept)
	if lost {
		return nil, false
	}
	return []byte(plain), true
}

// Factor returns the factor of a user, and whether it has one.
func (s *Store) Factor(ctx context.Context, userID int64) (Factor, bool, error) {
	var f Factor
	var secret string
	var created sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT id, uuid, user_id, kind, secret, last_step, failures, created_at, version FROM user_factors WHERE user_id = ?`, userID).
		Scan(&f.ID, &f.UUID, &f.UserID, &f.Kind, &secret, &f.LastStep, &f.Failures, &created, &f.Version)
	if errors.Is(err, sql.ErrNoRows) {
		return Factor{}, false, nil
	}
	if err != nil {
		return Factor{}, false, fmt.Errorf("store: second factor of user %d: %w", userID, err)
	}
	f.CreatedAt = parseTime(created)
	plain, ok := s.openFactorBox(f.UUID, secret)
	f.Secret, f.SecretLost = plain, !ok
	return f, true, nil
}

// SetFactor gives a user a TOTP factor of secret, at least 16 bytes, with
// new recovery codes, which it returns: they are shown once and never
// stored. step is the time step of the code that proved the secret, which
// is thereby used (UseStep refuses it); 0 for none. A user that has a
// factor keeps it, ErrHasFactor: a new one follows a DropFactor. ErrNoUser
// for no user or a removed one, ErrIntegrationUser for an integration's,
// which signs in by no password. The user's tokens are left as they are
// (MarkTokenFactor, RevokeOtherTokens).
func (s *Store) SetFactor(ctx context.Context, userID int64, secret []byte, step int64) ([]string, error) {
	if err := s.writable(); err != nil {
		return nil, err
	}
	f, err := s.sealFactor(secret)
	if err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("store: second factor of user %d: %w", userID, err)
	}
	defer tx.Rollback()
	codes, err := s.storeFactor(ctx, tx, userID, f, step)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("store: second factor of user %d: %w", userID, err)
	}
	return codes, nil
}

// sealedFactor is a new factor ready to be stored: its uuid, its secret
// and the key of its recovery codes, sealed, and that key in clear.
type sealedFactor struct {
	uuid, secret, recoveryKey string
	key                       []byte
}

// sealFactor makes the sealed columns of a factor of secret, at least 16
// bytes.
func (s *Store) sealFactor(secret []byte) (sealedFactor, error) {
	if len(secret) < minFactorSecret {
		return sealedFactor{}, fmt.Errorf("store: second factor: a secret of %d bytes, at least %d", len(secret), minFactorSecret)
	}
	f := sealedFactor{uuid: newUUID(), key: make([]byte, recoveryKeySize)}
	rand.Read(f.key)
	var err error
	if f.secret, err = s.sealSecret(f.uuid, string(secret)); err != nil {
		return sealedFactor{}, err
	}
	if f.recoveryKey, err = s.sealSecret(f.uuid, string(f.key)); err != nil {
		return sealedFactor{}, err
	}
	return f, nil
}

// storeFactor is SetFactor within tx, with the factor sealed already.
func (s *Store) storeFactor(ctx context.Context, tx *sql.Tx, userID int64, f sealedFactor, step int64) ([]string, error) {
	failed := func(err error) ([]string, error) {
		return nil, fmt.Errorf("store: second factor of user %d: %w", userID, err)
	}
	var integration sql.NullInt64
	var has bool
	err := tx.QueryRowContext(ctx, `SELECT integration_id, EXISTS (SELECT 1 FROM user_factors f WHERE f.user_id = u.id) FROM users u WHERE u.id = ? AND u.deleted_at IS NULL`, userID).
		Scan(&integration, &has)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, fmt.Errorf("%w: %d", ErrNoUser, userID)
	case err != nil:
		return failed(err)
	case integration.Valid:
		return nil, ErrIntegrationUser
	case has:
		return nil, ErrHasFactor
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO user_factors (uuid, user_id, kind, secret, recovery_key, last_step, created_at, origin) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		f.uuid, userID, FactorTOTP, f.secret, f.recoveryKey, step, s.nowText(), s.nodeID); err != nil {
		return failed(err)
	}
	if err := s.beginFactor(ctx, tx, userID); err != nil {
		return failed(err)
	}
	if err := factorStored(ctx, tx, userID); err != nil {
		return failed(err)
	}
	codes, err := newRecoveryCodes(ctx, tx, userID, f.key)
	if err != nil {
		return failed(err)
	}
	return codes, nil
}

// beginFactor records in tx that a factor or a one-time code has been made
// for the user (users.factor_begun), which nothing takes back: only a user
// of whom it is not recorded sets a first factor up without a code (AP
// SecondFactor v1.12, Block 22).
func (s *Store) beginFactor(ctx context.Context, tx *sql.Tx, userID int64) error {
	_, err := tx.ExecContext(ctx, `UPDATE users SET factor_begun = 1, origin = ?, version = version + 1 WHERE id = ? AND factor_begun = 0`, s.nodeID, userID)
	return err
}

// passwordRemoved records in tx, before the password of the user that where
// finds is removed, that there was one: users.factor_begun is set as
// beginFactor sets it. A user who had a password does not sign in only
// through a provider, or whoever holds the password could remove it and set
// a factor up without the one-time code. A user without one is left as it
// is. The caller's UPDATE, which removes the password, raises the version.
func passwordRemoved(ctx context.Context, tx *sql.Tx, where string, arg any) error {
	_, err := tx.ExecContext(ctx, `UPDATE users SET factor_begun = 1 WHERE `+where+` AND deleted_at IS NULL AND (password_hash <> '' OR opaque_record IS NOT NULL)`, arg)
	return err
}

// FactorBegun reports whether a factor or a one-time code has been made for
// the user at some time (beginFactor), or a password of theirs removed
// (passwordRemoved).
func (s *Store) FactorBegun(ctx context.Context, userID int64) (bool, error) {
	var begun bool
	if err := s.db.QueryRowContext(ctx, `SELECT factor_begun FROM users WHERE id = ?`, userID).Scan(&begun); err != nil {
		return false, fmt.Errorf("store: second factor of user %d: %w", userID, err)
	}
	return begun, nil
}

// newRecoveryCodes replaces the user's recovery codes in tx with new
// ones, kept under key, and returns them.
func newRecoveryCodes(ctx context.Context, tx *sql.Tx, userID int64, key []byte) ([]string, error) {
	if _, err := tx.ExecContext(ctx, `DELETE FROM recovery_codes WHERE user_id = ?`, userID); err != nil {
		return nil, err
	}
	codes := make([]string, 0, RecoveryCodeCount)
	for range RecoveryCodeCount {
		var b [recoveryCodeLen]byte
		rand.Read(b[:])
		for i, v := range b {
			// 32 divides 256, so each character is as likely as the others.
			b[i] = recoveryAlphabet[int(v)%len(recoveryAlphabet)]
		}
		code := string(b[:])
		if _, err := tx.ExecContext(ctx, `INSERT INTO recovery_codes (user_id, mac) VALUES (?, ?)`, userID, recoveryMAC(key, code)); err != nil {
			return nil, err
		}
		codes = append(codes, code[:recoveryCodeLen/2]+"-"+code[recoveryCodeLen/2:])
	}
	return codes, nil
}

// recoveryMAC is a recovery code as the store keeps it: the HMAC-SHA-256
// under the factor's key of the code as normalRecovery writes it, in hex.
func recoveryMAC(key []byte, code string) string {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(normalRecovery(code)))
	return hex.EncodeToString(h.Sum(nil))
}

// RecoveryForm reports whether what was typed has the form of a recovery
// code, which is a one-time code's too: ten characters of base32, however
// they are written. Six digits, an authenticator app's code, have not.
func RecoveryForm(typed string) bool {
	code := normalRecovery(typed)
	if len(code) != recoveryCodeLen {
		return false
	}
	return strings.Trim(code, recoveryAlphabet) == ""
}

// normalRecovery is a recovery code however it was typed: lower case,
// without spaces and hyphens.
func normalRecovery(code string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.ReplaceAll(code, "-", " ")), ""))
}

// UseStep takes the time step of a right code of the factor of the uuid
// factor (Factor.UUID), in one statement: true
// where step is newer than the last one taken and the factor is open to
// codes (CodesClosed), the count of wrong codes then back at 0; false for
// a step used already or older, so that a code passes once however many
// requests bring it, and for a closed factor. ErrNoFactor where there is
// no factor of that uuid, one reset since it was read among them.
func (s *Store) UseStep(ctx context.Context, factor string, step int64) (bool, error) {
	if err := s.writable(); err != nil {
		return false, err
	}
	res, err := s.db.ExecContext(ctx, `UPDATE user_factors SET last_step = ?, failures = 0, origin = ?, version = version + 1
		WHERE uuid = ? AND last_step < ? AND failures < ?`, step, s.nodeID, factor, step, FactorMaxFailures)
	if err != nil {
		return false, fmt.Errorf("store: second factor %s: %w", factor, err)
	}
	if n, _ := res.RowsAffected(); n == 1 {
		return true, nil
	}
	var there bool
	if err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM user_factors WHERE uuid = ?)`, factor).Scan(&there); err != nil {
		return false, fmt.Errorf("store: second factor %s: %w", factor, err)
	}
	if !there {
		return false, ErrNoFactor
	}
	return false, nil
}

// FactorFailed counts a wrong code against the factor of the uuid factor
// and returns the wrong codes in a row, this one among them: at
// FactorMaxFailures the factor is closed to codes. ErrNoFactor as UseStep
// answers it, nothing counted. A wrong recovery code is counted by
// UseRecovery itself.
func (s *Store) FactorFailed(ctx context.Context, factor string) (int, error) {
	if err := s.writable(); err != nil {
		return 0, err
	}
	return s.factorFailed(ctx, s.db, factor)
}

// factorFailed is FactorFailed in q, the database or a transaction.
func (s *Store) factorFailed(ctx context.Context, q queryer, factor string) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `UPDATE user_factors SET failures = failures + 1, origin = ?, version = version + 1 WHERE uuid = ? RETURNING failures`,
		s.nodeID, factor).Scan(&n)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNoFactor
	}
	if err != nil {
		return 0, fmt.Errorf("store: second factor %s: %w", factor, err)
	}
	return n, nil
}

// recoveryKey reads and opens, in tx, the key of the recovery codes of
// the factor whose column, uuid or user_id, is value, and returns it with
// the factor's user: ErrNoFactor where there is none, ErrFactorLost where
// the key does not open.
func (s *Store) recoveryKey(ctx context.Context, tx *sql.Tx, column string, value any) (int64, []byte, error) {
	var userID int64
	var uuid, kept string
	err := tx.QueryRowContext(ctx, `SELECT user_id, uuid, recovery_key FROM user_factors WHERE `+column+` = ?`, value).Scan(&userID, &uuid, &kept)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil, ErrNoFactor
	}
	if err != nil {
		return 0, nil, fmt.Errorf("store: second factor with %s %v: %w", column, value, err)
	}
	key, ok := s.openFactorBox(uuid, kept)
	if !ok || len(key) != recoveryKeySize {
		return 0, nil, ErrFactorLost
	}
	return userID, key, nil
}

// UseRecovery takes a recovery code of the factor of the uuid factor, in
// one transaction. A code of the factor's not used yet passes, once: ok,
// the code used and the count of wrong codes back at 0, a factor closed
// to codes open again. Any other is counted as a wrong code, as
// FactorFailed counts one, and failures is the count with it; the caller
// counts it no second time. ErrNoFactor as UseStep answers it;
// ErrFactorLost where its key does not open, which counts nothing.
func (s *Store) UseRecovery(ctx context.Context, factor, code string) (ok bool, failures int, err error) {
	if err := s.writable(); err != nil {
		return false, 0, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, 0, fmt.Errorf("store: second factor %s: %w", factor, err)
	}
	defer tx.Rollback()
	userID, key, err := s.recoveryKey(ctx, tx, "uuid", factor)
	if err != nil {
		return false, 0, err
	}
	res, err := tx.ExecContext(ctx, `UPDATE recovery_codes SET used_at = ? WHERE user_id = ? AND mac = ? AND used_at IS NULL`,
		s.nowText(), userID, recoveryMAC(key, code))
	if err != nil {
		return false, 0, fmt.Errorf("store: second factor %s: %w", factor, err)
	}
	n, _ := res.RowsAffected()
	if n == 1 {
		if _, err := tx.ExecContext(ctx, `UPDATE user_factors SET failures = 0, origin = ?, version = version + 1 WHERE uuid = ?`, s.nodeID, factor); err != nil {
			return false, 0, fmt.Errorf("store: second factor %s: %w", factor, err)
		}
	} else if failures, err = s.factorFailed(ctx, tx, factor); err != nil {
		return false, 0, err
	}
	if err := tx.Commit(); err != nil {
		return false, 0, fmt.Errorf("store: second factor %s: %w", factor, err)
	}
	return n == 1, failures, nil
}

// RenewRecovery replaces the user's recovery codes, used or not, with new
// ones, and returns them, shown once. ErrNoFactor where the user has no
// factor, ErrFactorLost as UseRecovery answers it.
func (s *Store) RenewRecovery(ctx context.Context, userID int64) ([]string, error) {
	if err := s.writable(); err != nil {
		return nil, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("store: second factor of user %d: %w", userID, err)
	}
	defer tx.Rollback()
	_, key, err := s.recoveryKey(ctx, tx, "user_id", userID)
	if err != nil {
		return nil, err
	}
	codes, err := newRecoveryCodes(ctx, tx, userID, key)
	if err != nil {
		return nil, fmt.Errorf("store: second factor of user %d: %w", userID, err)
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("store: second factor of user %d: %w", userID, err)
	}
	return codes, nil
}

// RecoveryLeft counts the user's recovery codes not used yet, 0 for a
// user without a factor.
func (s *Store) RecoveryLeft(ctx context.Context, userID int64) (int, error) {
	var n int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM recovery_codes WHERE user_id = ? AND used_at IS NULL`, userID).Scan(&n); err != nil {
		return 0, fmt.Errorf("store: second factor of user %d: %w", userID, err)
	}
	return n, nil
}

// DropFactor removes the user's factor and its recovery codes, and with
// endSessions the user's sessions, as a reset by someone else does, in one
// transaction; API keys stay. Without endSessions, a user's turning their
// own off, every session loses its mark, the calling one too (AP
// SecondFactor v1.12, Block 13); keys keep theirs (D84-A). ErrNoFactor
// where the user has none, and nothing is ended.
func (s *Store) DropFactor(ctx context.Context, userID int64, endSessions bool) error {
	if err := s.writable(); err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: second factor of user %d: %w", userID, err)
	}
	defer tx.Rollback()
	had, err := dropFactor(ctx, tx, userID)
	if err != nil {
		return fmt.Errorf("store: second factor of user %d: %w", userID, err)
	}
	if !had {
		return ErrNoFactor
	}
	if endSessions {
		if err := s.revokeSessions(ctx, tx, userID); err != nil {
			return err
		}
	} else {
		if err := s.unmarkSessions(ctx, tx, userID); err != nil {
			return err
		}
		// The user turns the factor off: nothing is left to ask at a
		// provider's sign-in.
		if _, err := tx.ExecContext(ctx, `UPDATE users SET provider_2fa = 0 WHERE id = ?`, userID); err != nil {
			return fmt.Errorf("store: second factor of user %d: %w", userID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("store: second factor of user %d: %w", userID, err)
	}
	return nil
}

// unmarkSessions takes the mark from every session of the user in tx that
// is not revoked.
func (s *Store) unmarkSessions(ctx context.Context, tx *sql.Tx, userID int64) error {
	if _, err := tx.ExecContext(ctx, `UPDATE tokens SET factor = 0, origin = ?, version = version + 1 WHERE user_id = ? AND kind = ? AND factor <> 0 AND deleted_at IS NULL`,
		s.nodeID, userID, TokenSession); err != nil {
		return fmt.Errorf("store: second factor of user %d: %w", userID, err)
	}
	return nil
}

// dropFactor removes the user's factor and recovery codes in tx, and
// reports whether there was a factor.
func dropFactor(ctx context.Context, tx *sql.Tx, userID int64) (bool, error) {
	if _, err := tx.ExecContext(ctx, `DELETE FROM recovery_codes WHERE user_id = ?`, userID); err != nil {
		return false, err
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM user_factors WHERE user_id = ?`, userID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}
