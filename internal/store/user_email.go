// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// A user's e-mail address (AP Mail v1.0, Block 6; docs/store.md section 6).
// The row of users holds three: the account's (email) with the time it was
// verified, one that waits for its verification (email_pending), and the
// one before (email_old), which receives security notices until
// email_old_until and never counts as the account's.
//
// An address becomes the verified one in two ways alone: VerifyEmail, in the
// transaction that consumes the user's verification link, and
// ProviderEmail, for an address a sign-in provider vouches for. Nothing
// else writes email_verified_at. Setting an address stores it as pending
// and leaves the verified one as it is; removing it keeps a verified one
// for emailOldLife, as the old address.
//
// The addresses are content columns: no query filters on one, they are
// read by the user's id and compared here.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// emailOldLife is how long an address that was replaced or removed still
// receives notices. The oldest address keeps that time through later changes
// and removals: one that was the account's between it and now goes at once.
const emailOldLife = 7 * 24 * time.Hour

// ErrEmailChanged is a verification of an address that is no longer the one
// the user waits to have verified.
var ErrEmailChanged = errors.New("store: the address is no longer the one to verify")

// UserEmail are the addresses of a user.
type UserEmail struct {
	// Email is the account's address, verified where VerifiedAt is set.
	Email      string
	VerifiedAt time.Time
	// Pending waits for its verification; "" for none.
	Pending string
	// Old is the address before, which receives notices until OldUntil.
	// With no end (OldUntil zero; OldOpen) it was set back to be confirmed
	// (unconfirm), and its days start at the account's next change of address
	// (moved).
	Old      string
	OldUntil time.Time
	// Removed says that the address was removed and none was set since: no
	// sign-in provider fills one in (ProviderEmail). With an address that
	// waits it says that no provider verifies that one either (unconfirm).
	Removed bool
	// ChangedAt is when the account's address last changed, its first
	// verification and its removal included; zero where it never did.
	ChangedAt time.Time
	// Identity is the user's identity through whose provider Email was
	// verified, 0 for a mailed link's: the address goes with it
	// (dropUnvouched).
	Identity int64
	// OldIdentity is the same of Old: kept with it, so that it goes with
	// that identity too.
	OldIdentity int64
	// ReleaseDue says that Old is still to be mailed the link that drops it.
	ReleaseDue bool
}

// keepOld keeps was, the verified address that goes at now, as
// the address before, unless an older one still lasts.
func (e *UserEmail) keepOld(was string, now time.Time) {
	e.expireOld(now)
	if e.Old == "" {
		e.Old, e.OldUntil, e.OldIdentity = was, now.Add(emailOldLife), e.Identity
	}
}

// changed records a change of the account's address at now; the time never
// moves back.
func (e *UserEmail) changed(now time.Time) {
	if now.After(e.ChangedAt) {
		e.ChangedAt = now
	}
}

// SettledAt is since when the address has stood: the later of the last
// change and the verification, never zero while an address is confirmed or
// the one before lasts. What holds an act back for a while after a change of
// the address counts from it (AP Mail v1.0, Block 10), not from ChangedSince
// alone, which a write that knew no change time may have left behind.
func (e UserEmail) SettledAt() time.Time {
	if e.VerifiedAt.After(e.ChangedAt) {
		return e.VerifiedAt
	}
	return e.ChangedAt
}

// Nothing writes Email without VerifiedAt: the branches for an address in
// effect that was never verified keep a row written by another way from
// counting as verified, and are not reached through the store's own writes.

// Verified is the verified address, "" for none.
func (e UserEmail) Verified() string {
	if e.VerifiedAt.IsZero() {
		return ""
	}
	return e.Email
}

// OldOpen reports whether the address before has no end yet.
func (e UserEmail) OldOpen() bool { return e.Old != "" && e.OldUntil.IsZero() }

// oldOver reports whether the time of the address before is over at now.
func (e UserEmail) oldOver(now time.Time) bool { return !e.OldOpen() && !now.Before(e.OldUntil) }

// OldAt is the address before while it lasts at now, "" for none.
func (e UserEmail) OldAt(now time.Time) string {
	if e.Old == "" || e.oldOver(now) {
		return ""
	}
	return e.Old
}

// WaitsAsBefore reports whether the address that waits is the address before
// too, and none is verified: one that was set back to be confirmed again
// (unconfirm). Its replacement and removal tell it, as those of a confirmed
// one do.
func (e UserEmail) WaitsAsBefore(now time.Time) bool {
	return e.Verified() == "" && e.Pending != "" && strings.EqualFold(e.Pending, e.OldAt(now))
}

// InEffect is the account's address at now, the one a reset goes to: the
// confirmed one, "" for none. The address before never is it, after a
// removal neither: it only receives security notices.
func (e UserEmail) InEffect(_ time.Time) string {
	return e.Verified()
}

// Receives are the addresses a security notice goes to at now: the
// account's and the one before, each once.
func (e UserEmail) Receives(now time.Time) []string {
	var out []string
	for _, a := range []string{e.InEffect(now), e.OldAt(now)} {
		if a != "" && (len(out) == 0 || !strings.EqualFold(out[0], a)) {
			out = append(out, a)
		}
	}
	return out
}

// Owns reports whether address is the account's: the confirmed one. It is
// who may be mailed as the account, a reset among it.
func (e UserEmail) Owns(address string) bool {
	return address != "" && strings.EqualFold(e.Verified(), address)
}

// Receiving reports whether address gets the account's security notices at
// now: the account's, or the one before while it lasts.
func (e UserEmail) Receiving(address string, now time.Time) bool {
	return e.Owns(address) || address != "" && strings.EqualFold(e.OldAt(now), address)
}

// ChangedSince is when the account's address last changed, as stored
// (ChangedAt); the zero time where it never did. A reset by mail waits
// from it (D25-A).
func (e UserEmail) ChangedSince() time.Time { return e.ChangedAt }

const emailColumns = `email, email_verified_at, email_pending, email_old, email_old_until, email_removed, email_changed_at, email_identity, email_release_due, email_old_identity`

func scanEmail(row scanner, more ...any) (UserEmail, error) {
	var e UserEmail
	var verified, until, changed sql.NullString
	var identity, oldIdentity sql.NullInt64
	if err := row.Scan(append([]any{&e.Email, &verified, &e.Pending, &e.Old, &until, &e.Removed, &changed, &identity, &e.ReleaseDue, &oldIdentity}, more...)...); err != nil {
		return UserEmail{}, err
	}
	e.VerifiedAt, e.OldUntil, e.ChangedAt = parseTime(verified), parseTime(until), parseTime(changed)
	e.Identity, e.OldIdentity = identity.Int64, oldIdentity.Int64
	return e, nil
}

// mailed are the addresses of e that a row of the outbox may keep.
func (e UserEmail) mailed() []string { return []string{e.Email, e.Pending, e.Old} }

// emailOf reads the addresses of a regular user that is not removed.
func emailOf(ctx context.Context, q queryer, userID int64) (UserEmail, error) {
	var integration sql.NullInt64
	e, err := scanEmail(q.QueryRowContext(ctx, `SELECT `+emailColumns+`, integration_id FROM users WHERE id = ? AND deleted_at IS NULL`, userID), &integration)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return UserEmail{}, fmt.Errorf("%w: %d", ErrNoUser, userID)
	case err != nil:
		return UserEmail{}, fmt.Errorf("store: address of user %d: %w", userID, err)
	case integration.Valid:
		return UserEmail{}, ErrIntegrationUser
	}
	return e, nil
}

// UserEmail returns the addresses of a user; false for no user, a removed
// one and an integration's, which has none.
func (s *Store) UserEmail(ctx context.Context, userID int64) (UserEmail, bool, error) {
	e, err := emailOf(ctx, s.db, userID)
	if errors.Is(err, ErrNoUser) || errors.Is(err, ErrIntegrationUser) {
		return UserEmail{}, false, nil
	}
	return e, err == nil, err
}

// UserEmails returns the addresses of every regular user that has one, by
// the user's id.
func (s *Store) UserEmails(ctx context.Context) (map[int64]UserEmail, error) {
	return userEmails(ctx, s.db)
}

// userEmails is UserEmails on q.
func userEmails(ctx context.Context, q interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}) (map[int64]UserEmail, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+emailColumns+`, id FROM users WHERE `+regularUser)
	if err != nil {
		return nil, fmt.Errorf("store: addresses: %w", err)
	}
	defer rows.Close()
	out := map[int64]UserEmail{}
	for rows.Next() {
		var id int64
		e, err := scanEmail(rows, &id)
		if err != nil {
			return nil, fmt.Errorf("store: addresses: %w", err)
		}
		if e != (UserEmail{}) {
			out[id] = e
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: addresses: %w", err)
	}
	return out, nil
}

// writeEmail writes the addresses of a user as a change of its row.
func (s *Store) writeEmail(ctx context.Context, tx *sql.Tx, userID int64, e UserEmail, by int64) error {
	_, err := tx.ExecContext(ctx, `UPDATE users SET email = ?, email_verified_at = ?, email_pending = ?, email_old = ?, email_old_until = ?, email_removed = ?, email_changed_at = ?, email_identity = ?, email_release_due = ?, email_old_identity = ?,
		updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE id = ?`,
		e.Email, nullTime(e.VerifiedAt), e.Pending, e.Old, nullTime(e.OldUntil), e.Removed, nullTime(e.ChangedAt), nullID(e.Identity), e.ReleaseDue, nullID(e.OldIdentity), s.nowText(), nullID(by), s.nodeID, userID)
	return err
}

// cancelVerifyMail cancels the verification mails of a user that wait: the
// address they go to is no longer the one to verify.
func (s *Store) cancelVerifyMail(ctx context.Context, tx *sql.Tx, userID int64) error {
	return s.cancelLinkMail(ctx, tx, userID, LinkVerify)
}

// cancelLinkMail cancels the mails of a kind of a user that wait.
func (s *Store) cancelLinkMail(ctx context.Context, tx *sql.Tx, userID int64, kind string) error {
	_, err := tx.ExecContext(ctx, `UPDATE mail_outbox SET state = ?, body = '', held_since = NULL, updated_at = ? WHERE user_id = ? AND kind = ? AND state IN (?, ?)`,
		MailCancelled, s.nowText(), userID, kind, MailQueued, MailSending)
	return err
}

// dropVerifyLinks removes the verification links of a user.
func dropVerifyLinks(ctx context.Context, tx *sql.Tx, userID int64) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM mail_links WHERE user_id = ? AND kind = ?`, userID, LinkVerify)
	return err
}

// dropVerifyLinksElsewhere drops, in tx, the user's verification links mailed
// to another address than address. The addresses are compared in Go: no
// query filters on a content column.
func dropVerifyLinksElsewhere(ctx context.Context, tx *sql.Tx, userID int64, address string) error {
	rows, err := tx.QueryContext(ctx, `SELECT id, address FROM mail_links WHERE user_id = ? AND kind = ?`, userID, LinkVerify)
	if err != nil {
		return err
	}
	defer rows.Close()
	var gone []int64
	for rows.Next() {
		var id int64
		var to string
		if err := rows.Scan(&id, &to); err != nil {
			return err
		}
		if !strings.EqualFold(to, address) {
			gone = append(gone, id)
		}
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	for _, id := range gone {
		if _, err := tx.ExecContext(ctx, `DELETE FROM mail_links WHERE id = ?`, id); err != nil {
			return err
		}
	}
	return nil
}

// dropOld forgets the address before.
func (e *UserEmail) dropOld() {
	e.Old, e.OldUntil, e.OldIdentity = "", time.Time{}, 0
}

// expireOld forgets an address before whose time is over at now.
func (e *UserEmail) expireOld(now time.Time) {
	if e.Old != "" && e.oldOver(now) {
		e.dropOld()
	}
}

// SetEmail sets the address a user waits to have verified, or with ""
// removes the user's address, in one transaction, and returns the
// addresses as written.
//
// An address set is stored as pending: the verified one stays the account's
// until the pending one is verified, and one that was never verified goes.
// The address already verified, set
// again, leaves no pending one. A removal takes the pending one at once and
// keeps a verified one as the address before for seven days; where an
// older address before still lasts, that one stays and the removed one goes.
//
// Either way the user's verification links go and its verification mails
// that wait are cancelled; a removal of the verified address drops every
// link of the user, which were mailed to it. ErrBadEmail for an address
// that is none, ErrNoUser for no user, ErrIntegrationUser for an
// integration's, which has no address.
//
// A removal that leaves no address is remembered (UserEmail.Removed) until
// an address is set again.
func (s *Store) SetEmail(ctx context.Context, userID int64, address string, now time.Time, by int64) (UserEmail, error) {
	return s.SetEmailIf(ctx, userID, address, now, by, nil)
}

// SetEmailIf is SetEmail that, with expect, writes only while the user's
// password is still it (ErrPasswordChanged), as SetPasswordIf.
func (s *Store) SetEmailIf(ctx context.Context, userID int64, address string, now time.Time, by int64, expect *PasswordState) (UserEmail, error) {
	return s.setEmail(ctx, userID, address, "", now, by, expect)
}

// DropPendingEmail gives up the address that waits, pending, and leaves the
// one in effect: ErrEmailChanged where another waits by now, or none. Where
// no address is confirmed, it is a removal. expect is SetEmailIf's.
func (s *Store) DropPendingEmail(ctx context.Context, userID int64, pending string, now time.Time, by int64, expect *PasswordState) (UserEmail, error) {
	if pending == "" {
		return UserEmail{}, ErrEmailChanged
	}
	return s.setEmail(ctx, userID, "", pending, now, by, expect)
}

// setEmail is SetEmailIf, or with drop DropPendingEmail.
func (s *Store) setEmail(ctx context.Context, userID int64, address, drop string, now time.Time, by int64, expect *PasswordState) (UserEmail, error) {
	if err := s.writable(); err != nil {
		return UserEmail{}, err
	}
	if address != "" {
		a, err := normalEmail(address)
		if err != nil {
			return UserEmail{}, err
		}
		address = a
	}
	failed := func(err error) (UserEmail, error) {
		return UserEmail{}, fmt.Errorf("store: address of user %d: %w", userID, err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	e, err := emailOf(ctx, tx, userID)
	if err != nil {
		return UserEmail{}, err
	}
	if expect != nil {
		stands, err := passwordStands(ctx, tx, "id = ?", userID, *expect)
		if err != nil {
			return failed(err)
		}
		if !stands {
			return UserEmail{}, ErrPasswordChanged
		}
	}
	e.expireOld(now)
	verified := e.Verified()
	setBack := e.WaitsAsBefore(now)
	if drop != "" {
		if !strings.EqualFold(e.Pending, drop) {
			return UserEmail{}, ErrEmailChanged
		}
		address = verified // nothing waits, or with none confirmed nothing is left
	}
	// the address that waits set again is a mail sent again: its link and
	// mail stay until another is queued (QueueVerification)
	again := drop == "" && address != "" && strings.EqualFold(address, e.Pending)
	if verified == "" {
		// never verified: simply replaced, or removed
		e.Email, e.VerifiedAt, e.Identity = "", time.Time{}, 0
	}
	// A removal that leaves no address is remembered, and any address set
	// again forgets it. Nothing to remove marks nothing. The address that
	// waits set again changes nothing of it: beside one it says that the
	// link alone confirms it (unconfirm).
	switch {
	case again:
	case address != "":
		e.Removed = false
	case e.Email != "" || e.Pending != "":
		e.Removed = true
	}
	switch {
	case address == "":
		e.Pending = ""
		if verified != "" {
			e.keepOld(verified, now)
			if err := s.moved(ctx, tx, userID, &e, now); err != nil {
				return failed(err)
			}
			e.Email, e.VerifiedAt, e.Identity = "", time.Time{}, 0
			if err := s.dropMailLinks(ctx, tx, userID); err != nil {
				return failed(err)
			}
		} else if setBack || e.OldOpen() {
			if err := s.moved(ctx, tx, userID, &e, now); err != nil {
				return failed(err)
			}
		}
	case strings.EqualFold(address, verified):
		e.Pending = ""
		// A provider's address set again by the user waits for its link: the
		// password is no proof of the mailbox. It stays in effect meanwhile,
		// and goes with its identity until the link is redeemed.
		if by == userID && drop == "" && e.Identity != 0 {
			e.Pending = address
		}
	default:
		e.Pending = address
	}
	if !again {
		if err := dropVerifyLinks(ctx, tx, userID); err != nil {
			return failed(err)
		}
		if err := s.cancelVerifyMail(ctx, tx, userID); err != nil {
			return failed(err)
		}
	}
	if err := s.writeEmail(ctx, tx, userID, e, by); err != nil {
		return failed(err)
	}
	if err := s.forgetRecipients(ctx, tx, userID, e.mailed()...); err != nil {
		return failed(err)
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return e, nil
}

// takeEffect makes address the verified one in effect at now: the verified
// one before it moves to the address before, for seven days, unless an
// older one still lasts (keepOld) that is not address itself, and every
// link of the user goes, in tx.
func (s *Store) takeEffect(ctx context.Context, tx *sql.Tx, userID int64, e UserEmail, address string, identity int64, now time.Time) error {
	e.expireOld(now)
	// the address before, back in effect, leaves its place to the one it
	// replaces, which gets its seven days
	if strings.EqualFold(e.Old, address) {
		e.dropOld()
	}
	if was := e.Verified(); was != "" && !strings.EqualFold(was, address) {
		e.keepOld(was, now)
	}
	e.Email, e.VerifiedAt, e.Pending, e.Identity, e.Removed = address, now, "", identity, false
	if err := s.moved(ctx, tx, userID, &e, now); err != nil {
		return err
	}
	// its confirmation starts the address's counting anew, for every account
	if err := s.countAnew(ctx, tx, address, now); err != nil {
		return err
	}
	if err := s.dropMailLinks(ctx, tx, userID); err != nil {
		return err
	}
	if err := s.cancelVerifyMail(ctx, tx, userID); err != nil {
		return err
	}
	if err := s.writeEmail(ctx, tx, userID, e, userID); err != nil {
		return err
	}
	return s.forgetRecipients(ctx, tx, userID, e.mailed()...)
}

// VerifyEmail makes the address of a verification link the user's verified
// one, in tx, the transaction that consumes the link (RedeemMailLink): the
// link's address must still be the one the user waits to have verified,
// else ErrEmailChanged and nothing is written. The address in effect before
// it becomes the address before, and every other link of the user goes.
func (s *Store) VerifyEmail(ctx context.Context, tx *sql.Tx, l MailLink, now time.Time) error {
	if l.Kind != LinkVerify {
		return fmt.Errorf("store: verify address: a link of kind %q", l.Kind)
	}
	e, err := emailOf(ctx, tx, l.UserID)
	if err != nil {
		return err
	}
	if l.Address == "" || !strings.EqualFold(e.Pending, l.Address) {
		return ErrEmailChanged
	}
	if err := s.takeEffect(ctx, tx, l.UserID, e, e.Pending, 0, now); err != nil {
		return fmt.Errorf("store: verify address of user %d: %w", l.UserID, err)
	}
	return nil
}

// ProviderEmail takes an address that a sign-in provider vouches for as
// the user's own, at the user's sign-in through it by identity, which is
// recorded with it: nothing is taken where that identity vouches no longer
// (vouches). It fills an address
// that is empty, and verifies the same address where that waits or is in
// effect unverified. It never replaces an address the user set, verified
// or waiting, fills and verifies nothing for a user whose address was
// removed and not set again, verifies none that waits for its link alone
// (unconfirm), and writes nothing for an integration's user. It reports
// whether the address took effect.
func (s *Store) ProviderEmail(ctx context.Context, userID, identity int64, address string, now time.Time) (bool, error) {
	if err := s.writable(); err != nil {
		return false, err
	}
	address, err := normalEmail(address)
	if err != nil {
		return false, nil
	}
	failed := func(err error) (bool, error) {
		return false, fmt.Errorf("store: provider's address of user %d: %w", userID, err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	e, err := emailOf(ctx, tx, userID)
	if errors.Is(err, ErrIntegrationUser) || errors.Is(err, ErrNoUser) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	ok, err := vouches(ctx, tx, userID, identity)
	if err != nil {
		return failed(err)
	}
	if !ok {
		return false, nil
	}
	var takes bool
	switch {
	case e.Pending != "":
		// the one that waits, and no other; but not a provider's address its
		// user set again, which waits for the link alone
		takes = strings.EqualFold(e.Pending, address) && !(e.Identity != 0 && strings.EqualFold(e.Pending, e.Email)) && !e.Removed
	case e.Removed:
		takes = false // removed: only an address set again counts
	case e.Email == "":
		takes = true // empty
	case e.Verified() == "":
		takes = strings.EqualFold(e.Email, address)
	}
	if !takes {
		return false, nil
	}
	if err := s.takeEffect(ctx, tx, userID, e, address, identity, now); err != nil {
		return failed(err)
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return true, nil
}

// PruneEmailOld forgets every address before whose time is over at now, in
// the outbox's rows too.
func (s *Store) PruneEmailOld(ctx context.Context, now time.Time) error {
	if err := s.writable(); err != nil {
		return err
	}
	failed := func(err error) error { return fmt.Errorf("store: old addresses: %w", err) }
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT `+emailColumns+`, id FROM users WHERE email_old_until IS NOT NULL AND email_old_until <= ?`, formatTime(now))
	if err != nil {
		return failed(err)
	}
	defer rows.Close()
	over := map[int64]UserEmail{}
	for rows.Next() {
		var id int64
		e, err := scanEmail(rows, &id)
		if err != nil {
			return failed(err)
		}
		over[id] = e
	}
	if err := rows.Err(); err != nil {
		return failed(err)
	}
	for id, e := range over {
		if _, err := tx.ExecContext(ctx, `UPDATE users SET email_old = '', email_old_until = NULL, email_old_identity = NULL, email_release_due = 0 WHERE id = ?`, id); err != nil {
			return failed(err)
		}
		if err := s.forgetRecipients(ctx, tx, id, e.Email, e.Pending); err != nil {
			return failed(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return nil
}

// QueueVerification queues the verification mail m of the address that m's
// user waits to have verified, with its link, in one transaction: nothing
// is written where the address that waits is another by now
// (ErrEmailChanged), or where admit, as NewMail's, refuses the mail, so
// that the link before stays. Else the user's verification mails that wait
// are cancelled, the link of linkHash, which lives until linkExpires,
// stands beside those mailed to the same address before, and the mail is
// queued.
func (s *Store) QueueVerification(ctx context.Context, linkHash string, linkExpires time.Time, m OutboxMail, body string, since time.Time,
	admit func([]OutboxMail) error) (string, error) {
	failed := func(err error) (string, error) { return "", fmt.Errorf("store: verification mail: %w", err) }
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
	e, err := emailOf(ctx, tx, m.UserID)
	if err != nil {
		return "", err
	}
	if !strings.EqualFold(e.Pending, m.Recipient) {
		return "", ErrEmailChanged
	}
	recent, err := s.recentMail(ctx, tx, since)
	if err != nil {
		return "", err
	}
	// those about to be cancelled never went and count for nothing; one
	// being sent goes, and counts
	recent = slices.DeleteFunc(recent, func(r OutboxMail) bool {
		return r.UserID == m.UserID && r.Kind == LinkVerify && r.State == MailQueued
	})
	if err := admit(recent); err != nil {
		return "", err
	}
	if err := s.cancelVerifyMail(ctx, tx, m.UserID); err != nil {
		return failed(err)
	}
	// the links mailed to this address before stay, so that asking again
	// takes none away from its owner; using one removes the others
	if err := dropVerifyLinksElsewhere(ctx, tx, m.UserID, m.Recipient); err != nil {
		return failed(err)
	}
	if err := addMailLink(ctx, tx, linkHash, LinkVerify, m.UserID, m.Recipient, linkExpires, m.Created); err != nil {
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
