// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The single-use links of account mail (AP Mail v1.0, Block 5): the rows of
// mail_links. A link's token is random and kept nowhere: the store has its
// SHA-256 alone. A row is there as long as its link can be used and goes
// when it is used, expired, replaced or its user removed or disabled. The
// table is never restored.

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// The kinds of link whose rows the store treats apart.
const (
	LinkVerify = "verify" // confirms an address (Block 6)
	LinkReset  = "reset"  // sets a new password (Block 10)
	// LinkRelease drops the address before at once (Block 6).
	LinkRelease = "release"
	LinkInvite  = "invite" // accepts an invitation (Block 9)
)

// MailLink is a row of mail_links.
type MailLink struct {
	ID            int64
	Kind          string
	UserID        int64
	Address       string // "" for a kind with none
	Expires       time.Time
	Registrations int
	// UserName and DisplayName are the user's, as the lookup read them.
	UserName    string
	DisplayName string
}

// LinkHash is the form a link's token is stored in.
func LinkHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// NewMailLink stores the link of kind for a user with the hash of its token,
// in place of any older one of the same kind and user. ErrNoUser where the
// user is removed or disabled, so that none is made that outlives the
// removal.
func (s *Store) NewMailLink(ctx context.Context, hash, kind string, userID int64, address string, expires, now time.Time) error {
	if err := s.writable(); err != nil {
		return err
	}
	failed := func(err error) error { return fmt.Errorf("store: mail link: %w", err) }
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	if err := replaceMailLink(ctx, tx, hash, kind, userID, address, expires, now); err != nil {
		if errors.Is(err, ErrNoUser) {
			return err
		}
		return failed(err)
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return nil
}

// replaceMailLink is NewMailLink within tx.
func replaceMailLink(ctx context.Context, tx *sql.Tx, hash, kind string, userID int64, address string, expires, now time.Time) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM mail_links WHERE user_id = ? AND kind = ?`, userID, kind); err != nil {
		return err
	}
	return addMailLink(ctx, tx, hash, kind, userID, address, expires, now)
}

// addMailLink writes a link beside whatever the user has, and removes the
// expired ones, in tx. A reset's links are added so: a newer one leaves the
// older usable until it expires or one of them is redeemed, so that a
// stranger's request takes no link away from its owner.
func addMailLink(ctx context.Context, tx *sql.Tx, hash, kind string, userID int64, address string, expires, now time.Time) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM mail_links WHERE expires_at <= ?`, formatTime(now)); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO mail_links (kind, user_id, address, hash, expires_at, password_changed_at, created_at)
		SELECT ?, id, ?, ?, ?, coalesce(password_changed_at, ''), ? FROM users WHERE id = ? AND deleted_at IS NULL AND disabled = 0`,
		kind, address, hash, formatTime(expires), formatTime(now), userID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return fmt.Errorf("%w: user %d", ErrNoUser, userID)
	}
	return nil
}

// findMailLink is the usable link whose token has hash, false for none. The
// row is looked up by the hash (the hash of a random 256-bit token tells
// nothing by its timing) and compared again in constant time. A link is usable while it
// has not expired, its user is there, enabled and not ended, and, for a
// reset, the password is still the one it was made for.
func findMailLink(ctx context.Context, q querier, hash string, now time.Time) (MailLink, bool, error) {
	rows, err := q.QueryContext(ctx, `SELECT l.id, l.kind, l.user_id, l.address, l.hash, l.expires_at, l.registrations, l.password_changed_at,
		u.name, u.display_name, u.disabled, u.deleted_at, u.expires_at, coalesce(u.password_changed_at, '')
		FROM mail_links l JOIN users u ON u.id = l.user_id WHERE l.hash = ?`, hash)
	if err != nil {
		return MailLink{}, false, fmt.Errorf("store: mail link: %w", err)
	}
	defer rows.Close()
	var found MailLink
	ok := false
	for rows.Next() {
		var l MailLink
		var stored, expires, madeFor, password string
		var disabled bool
		var deleted, ends sql.NullString
		if err := rows.Scan(&l.ID, &l.Kind, &l.UserID, &l.Address, &stored, &expires, &l.Registrations, &madeFor,
			&l.UserName, &l.DisplayName, &disabled, &deleted, &ends, &password); err != nil {
			return MailLink{}, false, fmt.Errorf("store: mail link: %w", err)
		}
		same := subtle.ConstantTimeCompare([]byte(stored), []byte(hash)) == 1
		l.Expires = parseTime(sql.NullString{String: expires, Valid: true})
		end := parseTime(ends)
		usable := now.Before(l.Expires) && !disabled && !deleted.Valid && (end.IsZero() || now.Before(end)) &&
			(l.Kind != LinkReset || madeFor == password)
		if same && usable {
			found, ok = l, true
		}
	}
	if err := rows.Err(); err != nil {
		return MailLink{}, false, fmt.Errorf("store: mail link: %w", err)
	}
	return found, ok, nil
}

// MailLink is the usable link whose token has hash; it consumes nothing.
func (s *Store) MailLink(ctx context.Context, hash string, now time.Time) (MailLink, bool, error) {
	return findMailLink(ctx, s.db, hash, now)
}

// RegisterMailLink counts one password registration begun with the link of
// kind: false where there is no usable one, or where it has had most
// already, which voids it.
func (s *Store) RegisterMailLink(ctx context.Context, hash, kind string, most int, now time.Time) (MailLink, bool, error) {
	var out MailLink
	ok, err := s.linkTx(ctx, hash, kind, now, func(tx *sql.Tx, l MailLink) (bool, error) {
		if l.Registrations >= most {
			_, err := tx.ExecContext(ctx, `DELETE FROM mail_links WHERE id = ?`, l.ID)
			return false, err
		}
		out = l
		_, err := tx.ExecContext(ctx, `UPDATE mail_links SET registrations = registrations + 1 WHERE id = ?`, l.ID)
		return true, err
	})
	return out, ok, err
}

// RedeemMailLink consumes the usable link of kind whose token has hash: act,
// which does what the link permits, runs in the transaction that removes
// it, and an error of act keeps the link and undoes what act wrote. False
// where there is no such link, and act does not run. Act must use tx alone:
// the store has one connection.
func (s *Store) RedeemMailLink(ctx context.Context, hash, kind string, now time.Time, act func(*sql.Tx, MailLink) error) (MailLink, bool, error) {
	var out MailLink
	ok, err := s.linkTx(ctx, hash, kind, now, func(tx *sql.Tx, l MailLink) (bool, error) {
		out = l
		// removed first: act may remove the user's other links, this one too
		res, err := tx.ExecContext(ctx, `DELETE FROM mail_links WHERE id = ?`, l.ID)
		if err != nil {
			return false, err
		}
		// act runs for the one that removed the row, and no other
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return false, err
		}
		if act != nil {
			return true, act(tx, l)
		}
		return true, nil
	})
	if err != nil || !ok {
		return MailLink{}, false, err
	}
	return out, true, nil
}

// linkTx runs do with the usable link of kind in one transaction, which is
// committed where do fails not; false where there is no such link or do says
// so.
func (s *Store) linkTx(ctx context.Context, hash, kind string, now time.Time, do func(*sql.Tx, MailLink) (bool, error)) (bool, error) {
	if err := s.writable(); err != nil {
		return false, err
	}
	failed := func(err error) (bool, error) { return false, fmt.Errorf("store: mail link: %w", err) }
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	l, ok, err := findMailLink(ctx, tx, hash, now)
	if err != nil || !ok || l.Kind != kind {
		return false, err
	}
	ok, err = do(tx, l)
	if err != nil {
		return failed(err)
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return ok, nil
}

// PruneMailLinks removes the links that have expired by now.
func (s *Store) PruneMailLinks(ctx context.Context, now time.Time) error {
	_, err := s.execMail(ctx, `DELETE FROM mail_links WHERE expires_at <= ?`, formatTime(now))
	return err
}

// dropMailLinks removes every link of a user, removed or disabled or of
// another address, and cancels the reset mails that wait.
func (s *Store) dropMailLinks(ctx context.Context, tx *sql.Tx, userID int64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM mail_links WHERE user_id = ?`, userID); err != nil {
		return fmt.Errorf("mail links of user %d: %w", userID, err)
	}
	return s.dropResetLinks(ctx, tx, userID)
}

// dropResetLinks removes the reset links of a user whose password, factor or
// role changed, and cancels its reset mails that wait.
func (s *Store) dropResetLinks(ctx context.Context, tx *sql.Tx, userID int64) error {
	if err := s.voidResets(ctx, tx, `u.id = ?`, userID); err != nil {
		return fmt.Errorf("user %d: %w", userID, err)
	}
	return nil
}

// passwordReplaced is dropResetLinks for a write of another password, or of
// none: what the user asked a manager for with the one before is cancelled
// besides.
func (s *Store) passwordReplaced(ctx context.Context, tx *sql.Tx, userID int64) error {
	if err := s.dropResetLinks(ctx, tx, userID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE mail_outbox SET state = ?, body = '', held_since = NULL, updated_at = ?
		WHERE asked_factor IN (SELECT uuid FROM user_factors WHERE user_id = ?) AND state IN (?, ?)`,
		MailCancelled, s.nowText(), userID, MailQueued, MailSending); err != nil {
		return fmt.Errorf("user %d: requests to a manager: %w", userID, err)
	}
	return nil
}
