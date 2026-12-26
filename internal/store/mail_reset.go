// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The password reset by mail (AP Mail v1.0, Block 10): what the server
// judges a reset by, the link and its mail written in one transaction, and
// the voiding of both where a change takes the reset's ground away. Who may
// be reset is the server's rule (internal/server, mail_reset.go), which
// reads the capabilities; the store reads the facts in the transaction that
// acts on the answer.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"
)

// KindResetMail is the kind of the mail with a reset's link.
const KindResetMail = "password_reset"

// ResetAgain is how long a request for a password reset queues nothing
// while the user's link is younger.
const ResetAgain = 10 * time.Minute

var (
	// ErrResetRefused says that the user may not be reset, or no longer
	// by the address mailed.
	ErrResetRefused = errors.New("store: no password reset for this user")
	// ErrResetRecent says that the user's link is younger than ResetAgain.
	ErrResetRecent = errors.New("store: a reset link was made a moment ago")
)

// ResetFacts is what a password reset of a user is judged by, as one
// transaction reads it.
type ResetFacts struct {
	Mail Mail
	// Restored says that a restore switched mail off and nobody has
	// answered it.
	Restored bool
	User     User
	Role     Role
	// Off are the disabled capabilities, Marked those that need a second
	// factor.
	Off, Marked []string
	Email       UserEmail
}

// ResetFactsIn reads the facts of a regular user within tx; false for no
// user, a removed one and an integration's.
func (s *Store) ResetFactsIn(ctx context.Context, tx *sql.Tx, userID int64) (ResetFacts, bool, error) {
	failed := func(err error) (ResetFacts, bool, error) {
		return ResetFacts{}, false, fmt.Errorf("store: password reset of user %d: %w", userID, err)
	}
	f := ResetFacts{Mail: DefaultMail()}
	var err error
	f.Email, err = emailOf(ctx, tx, userID)
	switch {
	case errors.Is(err, ErrNoUser), errors.Is(err, ErrIntegrationUser):
		return ResetFacts{}, false, nil
	case err != nil:
		return failed(err)
	}
	if f.User, err = scanUser(tx.QueryRowContext(ctx, `SELECT `+userColumns+userFrom+`WHERE u.id = ? AND u.deleted_at IS NULL`, userID)); err != nil {
		return failed(err)
	}
	role, ok, err := s.role(ctx, tx, f.User.Role)
	if err != nil || !ok {
		return ResetFacts{}, false, err
	}
	f.Role = role
	if err := readSettingIn(ctx, tx, MailKey, &f.Mail); err != nil {
		return failed(err)
	}
	var restored MailRestore
	if err := readSettingIn(ctx, tx, MailRestoreKey, &restored); err != nil {
		return failed(err)
	}
	f.Restored = restored.Off
	for _, l := range []struct {
		into  *[]string
		query string
	}{
		{&f.Off, `SELECT capability FROM capabilities_disabled`},
		{&f.Marked, `SELECT capability FROM capabilities_second_factor`},
	} {
		if *l.into, err = strings1(ctx, tx, l.query); err != nil {
			return failed(err)
		}
	}
	return f, true, nil
}

// strings1 reads the one text column of a query.
func strings1(ctx context.Context, tx *sql.Tx, query string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// ResetFacts is ResetFactsIn in a transaction of its own.
func (s *Store) ResetFacts(ctx context.Context, userID int64) (ResetFacts, bool, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ResetFacts{}, false, fmt.Errorf("store: password reset of user %d: %w", userID, err)
	}
	defer tx.Rollback()
	return s.ResetFactsIn(ctx, tx, userID)
}

// QueueReset writes a password reset's link (hash, expires) and its mail in
// one transaction, in place of the user's link and mail that wait. It is
// ErrResetRefused where may refuses the facts as the transaction reads them
// or m's recipient is not the user's confirmed address, ErrResetRecent where
// the user's link is younger than ResetAgain, and admit's error where it
// refuses; nothing is written then.
func (s *Store) QueueReset(ctx context.Context, linkHash string, expires time.Time, m OutboxMail, body string, since time.Time,
	may func(ResetFacts) bool, admit func([]OutboxMail) error) (string, error) {
	failed := func(err error) (string, error) { return "", fmt.Errorf("store: password reset mail: %w", err) }
	if err := s.writable(); err != nil {
		return "", err
	}
	uuid := newUUID()
	sealed, err := s.sealMail(uuid, body)
	if err != nil {
		return failed(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	f, ok, err := s.ResetFactsIn(ctx, tx, m.UserID)
	if err != nil {
		return "", err
	}
	if !ok || !f.Email.Owns(m.Recipient) || !may(f) {
		return "", ErrResetRefused
	}
	var made sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT max(created_at) FROM mail_links WHERE user_id = ? AND kind = ? AND expires_at > ?`,
		m.UserID, LinkReset, formatTime(m.Created)).Scan(&made); err != nil {
		return failed(err)
	}
	if at := parseTime(made); !at.IsZero() && m.Created.Sub(at) < ResetAgain {
		return "", ErrResetRecent
	}
	recent, err := s.recentMail(ctx, tx, since)
	if err != nil {
		return "", err
	}
	// those about to be cancelled never went and count for nothing
	recent = slices.DeleteFunc(recent, func(r OutboxMail) bool {
		return r.UserID == m.UserID && r.Kind == KindResetMail && r.State == MailQueued
	})
	if err := admit(recent); err != nil {
		return "", err
	}
	if err := s.cancelLinkMail(ctx, tx, m.UserID, KindResetMail); err != nil {
		return failed(err)
	}
	if err := replaceMailLink(ctx, tx, linkHash, LinkReset, m.UserID, m.Recipient, expires, m.Created); err != nil {
		return failed(err)
	}
	if err := insertMail(ctx, tx, uuid, sealed, m); err != nil {
		return failed(err)
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return uuid, nil
}

// voidResets removes the reset links, and cancels the reset mails that
// wait, of the users that match where, a condition on users u and roles r;
// all of them where it is empty.
func (s *Store) voidResets(ctx context.Context, tx *sql.Tx, where string, args ...any) error {
	users := `SELECT u.id FROM users u JOIN roles r ON r.id = u.role_id`
	if where != "" {
		users += ` WHERE ` + where
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM mail_links WHERE kind = ? AND user_id IN (`+users+`)`,
		append([]any{LinkReset}, args...)...); err != nil {
		return fmt.Errorf("reset links: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE mail_outbox SET state = ?, body = '', held_since = NULL, updated_at = ?
		WHERE kind = ? AND state IN (?, ?) AND user_id IN (`+users+`)`,
		append([]any{MailCancelled, s.nowText(), KindResetMail, MailQueued, MailSending}, args...)...); err != nil {
		return fmt.Errorf("reset mails: %w", err)
	}
	return nil
}

// ResetPasswordIn writes within tx the password a reset link sets, by the
// user, and ends every session and API key of the user, the settings file's
// key excepted, with the keys those keys made. It returns the ids of the
// tokens it ended. It touches no second factor and no one-time code.
func (s *Store) ResetPasswordIn(ctx context.Context, tx *sql.Tx, userID int64, p NewPassword) ([]int64, error) {
	failed := func(err error) ([]int64, error) {
		return nil, fmt.Errorf("store: password reset of user %d: %w", userID, err)
	}
	if err := s.writePassword(ctx, tx, userID, p, userID); err != nil {
		return failed(err)
	}
	var ended []int64
	rows, err := tx.QueryContext(ctx, `SELECT id FROM tokens WHERE user_id = ? AND kind = ? AND deleted_at IS NULL`, userID, TokenSession)
	if err != nil {
		return failed(err)
	}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return failed(err)
		}
		ended = append(ended, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return failed(err)
	}
	if err := s.revokeSessions(ctx, tx, userID); err != nil {
		return failed(err)
	}
	keys, err := s.revokeKeysIn(ctx, tx, userID)
	if err != nil {
		return failed(err)
	}
	ended = append(ended, keys...)
	slices.Sort(ended)
	return slices.Compact(ended), nil
}
