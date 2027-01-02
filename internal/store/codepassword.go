// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The one-time code in place of a password (docs/store.md section 6, "The
// second factor"; AP SecondFactor v1.12, Block 23): a new user, or one
// whose password a manager resets, has no password and a code whose
// replaces_password is set. Its sign-in ends in FinishCodeSignIn, which
// stores the password the user chose, or the next such code. A password set
// by anyone else takes the code away.

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"time"
)

// NewPassword is a password chosen and not stored yet: a registration
// record of version 2, or the hash of version 1, never the password
// itself, so that a sign-in can keep it until its last step.
type NewPassword struct{ c credential }

// RecordPassword is the password of a client's registration record.
func (s *Store) RecordPassword(record []byte, ksf string) (NewPassword, error) {
	if err := s.checkRecord(record, ksf); err != nil {
		return NewPassword{}, err
	}
	return NewPassword{credential{record: record, ksf: ksf}}, nil
}

// TypedPassword is a password given as it is, hashed as SetPassword hashes
// it, in a slot of the store's gate (ErrBusy).
func (s *Store) TypedPassword(ctx context.Context, password string) (NewPassword, error) {
	if password == "" {
		return NewPassword{}, fmt.Errorf("%w: an empty password", ErrBadMessage)
	}
	hash, err := s.hashPassword(ctx, password)
	if err != nil {
		return NewPassword{}, err
	}
	return NewPassword{credential{hash: hash}}, nil
}

// MailPasswordHold is how long a password that starts a wait counts for
// none of the sensitive mail settings (AP Mail v1.0, Block 11).
const MailPasswordHold = 24 * time.Hour

// FromBox, as the by of a write of a password or a user, says that the
// command line makes it, on the box: who reaches the box's files is
// trusted with everything, so such a password waits for nothing, and a wait
// running ends. No user has this id; the write is nobody's.
const FromBox int64 = -1

// changesMail says whether a user of the role may change the sensitive mail
// settings: that takes the capability of account mail, which the role owner
// holds and no other can (CapabilityMail, ErrOwnerCapability).
func changesMail(role string) bool { return role == RoleOwner }

// mailWaitEnd is the end of a wait that starts now.
func (s *Store) mailWaitEnd() string { return formatTime(s.now().Add(MailPasswordHold)) }

// noteMailWait notes within tx what a write of a password by by does to the
// wait of the user that where names; hadWayIn is wayInOf before anything of
// the write. It runs on the row as it was before the password, or on one
// just added. A wait starts where the user had no password, or another
// writes it: the longer of it and one running is kept. A write on the box
// ends the wait. Before the server has ever had a way in nothing waits, and
// that write latches it (WayInKey), in the same transaction.
func (s *Store) noteMailWait(ctx context.Context, tx *sql.Tx, hadWayIn bool, by int64, where string, arg any) error {
	var err error
	switch {
	case by == FromBox:
		_, err = tx.ExecContext(ctx, `UPDATE users SET password_mail_from = NULL WHERE `+where, arg)
	case hadWayIn:
		_, err = tx.ExecContext(ctx, `UPDATE users SET password_mail_from = max(coalesce(password_mail_from, ''), ?) WHERE `+where+`
			AND ((password_hash = '' AND opaque_record IS NULL) OR id <> ?)`, s.mailWaitEnd(), arg, by)
	}
	if err == nil && !hadWayIn {
		err = s.putSetting(ctx, tx, WayInKey, true)
	}
	if err != nil {
		return fmt.Errorf("the password's wait for the mail settings: %w", err)
	}
	return nil
}

// PasswordMailFrom is from when the password of the user id counts for the
// sensitive mail settings, zero where nothing waits. A time that is stored
// and cannot be read is an error, never zero: what waits for it stays
// refused.
func (s *Store) PasswordMailFrom(ctx context.Context, id int64) (time.Time, error) {
	var at sql.NullString
	if err := s.db.QueryRowContext(ctx, `SELECT password_mail_from FROM users WHERE id = ?`, id).Scan(&at); err != nil {
		return time.Time{}, fmt.Errorf("store: password of user %d: %w", id, err)
	}
	t := parseTime(at)
	if at.Valid && t.IsZero() {
		return time.Time{}, fmt.Errorf("store: password of user %d: from when it counts cannot be read", id)
	}
	return t, nil
}

// writePassword stores p as the user's password within tx, set by the user
// by now.
func (s *Store) writePassword(ctx context.Context, tx *sql.Tx, userID int64, p NewPassword, by int64) error {
	now := s.nowText()
	if p.c.changedAt(now) != nil {
		had, err := wayInOf(ctx, tx)
		if err != nil {
			return err
		}
		if err := s.noteMailWait(ctx, tx, had, by, "id = ? AND deleted_at IS NULL", userID); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = ?, opaque_record = ?, opaque_ksf = ?, auth_version = ?, password_changed_at = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1
		WHERE id = ? AND deleted_at IS NULL`, p.c.hash, p.c.record, p.c.ksf, p.c.authVersion(), p.c.changedAt(now), now, nullID(by), s.nodeID, userID)
	if err != nil {
		return err
	}
	if err := s.passwordReplaced(ctx, tx, userID); err != nil {
		return err
	}
	return endHandovers(ctx, tx, userID)
}

// AddCodeUser adds a user without a password, with a one-time code in its
// place, in one transaction, and returns the code, to be shown once. life,
// one at most, is how long the code is good for (SetupCodeUse.Life).
func (s *Store) AddCodeUser(ctx context.Context, u User, by int64, life ...time.Duration) (User, string, SetupCode, error) {
	if err := s.writable(); err != nil {
		return User{}, "", SetupCode{}, err
	}
	u, err := s.newUser(u)
	if err != nil {
		return User{}, "", SetupCode{}, err
	}
	var code string
	var c SetupCode
	u, err = s.addUser(ctx, u, credential{}, by, false, func(tx *sql.Tx, id int64) error {
		var err error
		code, c, err = s.makeSetupCode(ctx, tx, id, SetupCodeUse{ReplacesPassword: true, Life: lifeOf(life)})
		return err
	})
	if err != nil {
		return User{}, "", SetupCode{}, err
	}
	return u, code, c, nil
}

// AddCommandCodeUser is AddCodeUser as the command line adds a user: it
// reports besides whether the user is the store's first regular one.
func (s *Store) AddCommandCodeUser(ctx context.Context, u User) (created User, first bool, code string, c SetupCode, err error) {
	if err := s.writable(); err != nil {
		return User{}, false, "", SetupCode{}, err
	}
	if u, err = s.newUser(u); err != nil {
		return User{}, false, "", SetupCode{}, err
	}
	created, first, err = s.addCommandUser(ctx, u, credential{}, 0, func(tx *sql.Tx, id int64) error {
		var err error
		code, c, err = s.makeSetupCode(ctx, tx, id, SetupCodeUse{ReplacesPassword: true})
		return err
	})
	if err != nil {
		return User{}, false, "", SetupCode{}, err
	}
	return created, first, code, c, nil
}

// GivePasswordCode puts a one-time code in the place of the user's
// password, in one transaction: the password goes, the sessions end, API
// keys stay, and the code is returned, to be shown once. A user with a
// factor keeps it. ErrNoUser for no user, ErrIntegrationUser for an
// integration's.
func (s *Store) GivePasswordCode(ctx context.Context, userID, by int64, life ...time.Duration) (string, SetupCode, error) {
	if err := s.writable(); err != nil {
		return "", SetupCode{}, err
	}
	failed := func(err error) (string, SetupCode, error) {
		return "", SetupCode{}, fmt.Errorf("store: one-time code of user %d: %w", userID, err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	// First, as it refuses a user that is not there or an integration's.
	code, c, err := s.makeSetupCode(ctx, tx, userID, SetupCodeUse{ReplacesPassword: true, Life: lifeOf(life)})
	if err != nil {
		return "", SetupCode{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET password_hash = '', opaque_record = NULL, opaque_ksf = '', auth_version = 1, password_changed_at = NULL, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`,
		s.nowText(), nullID(by), s.nodeID, userID); err != nil {
		return failed(err)
	}
	if err := s.revokeSessions(ctx, tx, userID); err != nil {
		return "", SetupCode{}, err
	}
	if err := endHandovers(ctx, tx, userID); err != nil {
		return failed(err)
	}
	if err := s.passwordReplaced(ctx, tx, userID); err != nil {
		return failed(err)
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return code, c, nil
}

// passwordSet settles in tx the code that stood in the place of the
// password of the user named, once a password is set: it goes, unless the
// sign-in asks it beside the password as after a reset, where it stays for
// that alone.
func passwordSet(ctx context.Context, tx *sql.Tx, name string) error {
	const whose = `user_id = (SELECT id FROM users WHERE name = ? AND deleted_at IS NULL) AND replaces_password = 1`
	if _, err := tx.ExecContext(ctx, `DELETE FROM setup_codes WHERE `+whose+` AND at_sign_in = 0`, NormalName(name)); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `UPDATE setup_codes SET replaces_password = 0 WHERE `+whose, NormalName(name))
	return err
}

// SessionsEnd asks a password write to end the user's sessions with it.
type SessionsEnd bool

// EndSessions, given to a password write, ends the user's sessions in the
// write's transaction, as a password set by someone else does: the password
// is not stored unless they are ended with it. API keys stay.
const EndSessions SessionsEnd = true

// setCredential runs the one UPDATE of a user's password and, where it sets
// one, takes the code that stood in its place away, in one transaction.
// changes says that the password changes, which empties the user's handover
// tokens; the upgrade of a stored record changes none. With expect, the
// row's password is compared first, in the same transaction: it holds the
// file's one write lock from its start (_txlock immediate), so that nobody,
// another process neither, writes between the two. ErrPasswordChanged where
// it is another. With EndSessions among end, the user's sessions end in the
// same transaction. It returns the state of the password as it left it.
func (s *Store) setCredential(ctx context.Context, name string, expect *PasswordState, sets, changes bool, by int64, end []SessionsEnd, update string, args ...any) (PasswordState, error) {
	var none PasswordState
	failed := func(err error) (PasswordState, error) { return none, fmt.Errorf("store: user %s: %w", name, err) }
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	if expect != nil {
		stands, err := passwordStands(ctx, tx, "name = ?", NormalName(name), *expect)
		if err != nil {
			return none, err
		}
		if !stands {
			return none, fmt.Errorf("%w: %s", ErrPasswordChanged, NormalName(name))
		}
	}
	if sets {
		had, err := wayInOf(ctx, tx)
		if err != nil {
			return failed(err)
		}
		if err := s.noteMailWait(ctx, tx, had, by, "name = ? AND deleted_at IS NULL", NormalName(name)); err != nil {
			return failed(err)
		}
	}
	if !sets {
		if err := passwordRemoved(ctx, tx, "name = ?", NormalName(name)); err != nil {
			return failed(err)
		}
	}
	res, err := tx.ExecContext(ctx, update, args...)
	if err != nil {
		return failed(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return none, fmt.Errorf("%w: %s", ErrNoUser, NormalName(name))
	}
	if sets {
		if err := passwordSet(ctx, tx, name); err != nil {
			return failed(err)
		}
	}
	ends := slices.Contains(end, EndSessions)
	if changes || ends {
		var id int64
		if err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE name = ? AND deleted_at IS NULL`, NormalName(name)).Scan(&id); err != nil {
			return failed(err)
		}
		if changes {
			if err := endHandovers(ctx, tx, id); err != nil {
				return failed(err)
			}
			if err := s.passwordReplaced(ctx, tx, id); err != nil {
				return failed(err)
			}
		}
		if ends {
			if err := s.revokeSessions(ctx, tx, id); err != nil {
				return none, err
			}
		}
	}
	written, _, err := readPasswordState(ctx, tx, "name = ?", NormalName(name))
	if err != nil {
		return none, err
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return written, nil
}

// lifeOf is the life given to a new code, zero for none.
func lifeOf(life []time.Duration) time.Duration {
	if len(life) == 0 {
		return 0
	}
	return life[0]
}
