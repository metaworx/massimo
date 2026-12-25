// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// A browser takes its session to the home address (AP ServerTrust, Block
// 14, D46-B, D52-A; docs/store.md section 6). A session of a sign-in may
// hold one handover token: a secret good once, for HandoverLifetime, of
// which the store keeps the hash alone, on the session's row. Its exchange
// ends that session and opens another of the same user in one
// transaction, which gets no handover token of its own (handed_over). The
// ended row keeps the hash, so that a token tried again is known, and
// is marked handed_over 2 (HandedOverMoved), so that the session's own
// token, sent again by the page that held it, is told from one that
// expired (TokenEnding; AP ServerTrust, Block 17, D63-A).
// Every function that sets or removes a password empties the user's
// hashes (endHandovers); a sign-in's rehash and upgrade of a stored record
// change no password and leave them.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// The values of tokens.handed_over (migration 0204): 0 for a session of
// a sign-in, which may hold a handover token; HandedOverMade, 1, for a
// session an exchange made, which holds none; HandedOverMoved, 2, for the
// session an exchange ended, whose row is revoked in the same
// transaction. Every reader tests = 0 on a row that lives (SetHandover,
// ExchangeHandover), so a 2 is never read as a session that may hold a
// handover token, and no migration is needed: the column is an INTEGER
// that has no CHECK.
const (
	HandedOverMade  = 1
	HandedOverMoved = 2
)

// HandoverLifetime is how long a handover token may be exchanged.
const HandoverLifetime = 4 * time.Hour

// ErrNoHandover is the error of a handover token the store does not hold:
// never made, replaced by a newer one, discarded, or emptied by a password
// change.
var ErrNoHandover = errors.New("store: no such handover token")

// ErrHandoverEnded is the error of a handover token the store holds that
// may no longer be exchanged: past its end, or its session ended, as an
// exchange ends it.
var ErrHandoverEnded = errors.New("store: the handover token has ended")

// HandedOver is what the exchange of a handover token did: the session it
// ended (From), the one it made (To), their user, and the new session's
// secret, shown once.
type HandedOver struct {
	From, To Token
	User     User
	Secret   string
}

// SetHandover gives the session a new handover token in place of any it
// holds, and returns its secret, shown once, and its end. ErrNoToken for
// anything but a session of a sign-in that is not revoked: an API key, a
// session made from a key, and one an exchange made. Whether the session
// lives otherwise is the caller's question, which let its request in.
func (s *Store) SetHandover(ctx context.Context, sessionID int64) (string, time.Time, error) {
	if err := s.writable(); err != nil {
		return "", time.Time{}, err
	}
	secret, err := NewSecret()
	if err != nil {
		return "", time.Time{}, err
	}
	failed := func(err error) (string, time.Time, error) {
		return "", time.Time{}, fmt.Errorf("store: handover of token %d: %w", sessionID, err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	// taken while the transaction holds the store's one connection: of two
	// tokens the one that ends later is the one the row holds
	until := s.now().Add(HandoverLifetime)
	res, err := tx.ExecContext(ctx, `UPDATE tokens SET handover_hash = ?, handover_expires_at = ?
		WHERE id = ? AND kind = ? AND parent_id IS NULL AND handed_over = 0 AND deleted_at IS NULL`,
		HashToken(secret), formatTime(until), sessionID, TokenSession)
	if err != nil {
		return failed(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return "", time.Time{}, fmt.Errorf("%w: %d is no session of a sign-in", ErrNoToken, sessionID)
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return secret, until, nil
}

// DiscardHandover empties the handover token secret of a session that
// lives, which stays as it is. A token the store does not hold is no
// error, and an ended session keeps its hash, so that a token tried again
// is still known.
func (s *Store) DiscardHandover(ctx context.Context, secret string) error {
	if err := s.writable(); err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE tokens SET handover_hash = NULL, handover_expires_at = NULL
		WHERE handover_hash = ? AND deleted_at IS NULL`, HashToken(secret)); err != nil {
		return fmt.Errorf("store: handover discarded: %w", err)
	}
	return nil
}

// handoverHeld is the session that holds the handover token secret, live at r,
// and its user, as tx sees them, or why the token is not exchanged: the one
// answer of CheckHandover and ExchangeHandover.
func handoverHeld(ctx context.Context, tx *sql.Tx, r lifeRule, secret string, check func(User) error) (Token, User, error) {
	failed := func(err error) (Token, User, error) {
		return Token{}, User{}, fmt.Errorf("store: handover: %w", err)
	}
	hash := HashToken(secret)
	old, err := scanToken(tx.QueryRowContext(ctx, `SELECT `+liveTokenColumns+tokenJoins+`
		WHERE t.handover_hash = ? AND t.handover_expires_at > ? AND t.kind = ? AND t.parent_id IS NULL AND t.handed_over = 0 AND `+alive,
		append([]any{hash, formatTime(r.now), TokenSession}, r.args()...)...))
	if errors.Is(err, sql.ErrNoRows) {
		var held bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM tokens WHERE handover_hash = ?)`, hash).Scan(&held); err != nil {
			return failed(err)
		}
		if held {
			return Token{}, User{}, ErrHandoverEnded
		}
		return Token{}, User{}, ErrNoHandover
	}
	if err != nil {
		return failed(err)
	}
	u, err := scanUser(tx.QueryRowContext(ctx, `SELECT `+userColumns+userFrom+`WHERE u.id = ?`, old.UserID))
	if err != nil {
		return failed(err)
	}
	if err := check(u); err != nil {
		return Token{}, User{}, err
	}
	return old, u, nil
}

// CheckHandover says whether ExchangeHandover would take the token secret
// now, refusing it as that does, and changes nothing: the session that holds
// it, which the exchange would end, and its user. check is
// ExchangeHandover's.
func (s *Store) CheckHandover(ctx context.Context, secret string, check func(User) error) (Token, User, error) {
	failed := func(err error) (Token, User, error) {
		return Token{}, User{}, fmt.Errorf("store: handover: %w", err)
	}
	if err := s.writable(); err != nil {
		return Token{}, User{}, err
	}
	r, err := s.rule(ctx, s.now()) // before the transaction, which holds the store's one connection
	if err != nil {
		return failed(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	return handoverHeld(ctx, tx, r, secret, check)
}

// ExchangeHandover exchanges the handover token secret, in one
// transaction, so that of two exchanges at once one succeeds: the session
// that held it ends as a revoke ends it, its row keeping the hash, and a new
// session of the same user is made, which ends at expires, with the
// second factor's mark of the old one, the label label makes of the old
// one's, and no handover token of its own. check refuses a user that may
// not be signed in at now; it must not call the store. ErrNoHandover for a
// token the store does not hold, ErrHandoverEnded for one it holds whose
// end has passed or whose session has ended.
func (s *Store) ExchangeHandover(ctx context.Context, secret string, expires time.Time, label func(old string) string, check func(User) error) (HandedOver, error) {
	if err := s.writable(); err != nil {
		return HandedOver{}, err
	}
	failed := func(err error) (HandedOver, error) {
		return HandedOver{}, fmt.Errorf("store: handover: %w", err)
	}
	newSecret, err := NewSecret()
	if err != nil {
		return failed(err)
	}
	r, err := s.rule(ctx, s.now()) // before the transaction, which holds the store's one connection
	if err != nil {
		return failed(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	old, u, err := handoverHeld(ctx, tx, r, secret, check)
	if err != nil {
		return HandedOver{}, err
	}
	if _, err := s.revokeToken(ctx, tx, old.ID); err != nil {
		return failed(err)
	}
	// the revoke has raised the row's version; the mark rides with it
	if _, err := tx.ExecContext(ctx, `UPDATE tokens SET handed_over = ? WHERE id = ?`, HandedOverMoved, old.ID); err != nil {
		return failed(err)
	}
	id, err := s.insertToken(ctx, tx, r, u.ID, TokenSession, HashToken(newSecret), revokeHashOf(newSecret), expires,
		KeyOptions{Label: label(old.Label), Factor: old.Factor}, false)
	if err != nil {
		return failed(err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE tokens SET handed_over = ? WHERE id = ?`, HandedOverMade, id); err != nil {
		return failed(err)
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	made, _, err := s.Token(ctx, id)
	if err != nil {
		return failed(err)
	}
	return HandedOver{From: old, To: made, User: u, Secret: newSecret}, nil
}

// endHandovers empties the handover tokens of the sessions of a user, in q,
// the database or a transaction, as every change of their password does.
func endHandovers(ctx context.Context, q execer, userID int64) error {
	if _, err := q.ExecContext(ctx, `UPDATE tokens SET handover_hash = NULL, handover_expires_at = NULL WHERE user_id = ? AND handover_hash IS NOT NULL`, userID); err != nil {
		return fmt.Errorf("store: handovers of user %d: %w", userID, err)
	}
	return nil
}

// endAllHandovers is endHandovers for every user, as a new key, which
// clears every password, and a restore, which takes the backup's, do.
func endAllHandovers(ctx context.Context, q execer) error {
	if _, err := q.ExecContext(ctx, `UPDATE tokens SET handover_hash = NULL, handover_expires_at = NULL WHERE handover_hash IS NOT NULL`); err != nil {
		return fmt.Errorf("store: handovers: %w", err)
	}
	return nil
}
