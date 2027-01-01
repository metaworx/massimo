// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Reset by mail after all passwords were removed (AP IncidentTools v1.4,
// Block 13; D11-A, Mail.D48-H). The passwords' and the keys' step mark every
// account whose password they take, in their own transaction, and void the
// mails and links that were open. The mark's two columns say when, and the
// cut-off before which the address in effect must have been confirmed for the
// account to be reset by mail while it has no password. It goes with every new
// password, with a removal of that one user's password on purpose, with a
// rename and with a new key (newkey.go); a one-time code leaves it. A trigger
// of the store ends it with every password written, whoever writes the file.
// No backup brings or removes it.
//
// The same steps set back to be confirmed again every address, whoever's,
// that was set or confirmed at or after the cut-off (D30-A), and hold the
// cut-off (AddressesSetBackKey), so that a restore of an older backup sets
// them back again.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
)

// The kinds of the requests to a manager, and of the word that more asked
// than a manager is mailed about (server's second_ask.go).
const (
	KindFactorAsk     = "factor_ask"
	KindFactorAskMore = "factor_ask_more"
)

// ResetCutOff is how long before a removal the address must have been
// confirmed, where the owner gives no other date.
const ResetCutOff = 30 * 24 * time.Hour

// ResetChoice is what the owner chose for reset by mail after a removal. The
// zero choice is the cut-off of ResetCutOff before the removal.
type ResetChoice struct {
	// Before is the cut-off given, zero for the usual one.
	Before time.Time
	// Off leaves reset by mail off for the accounts the removal marks.
	Off bool
}

// cutOff is the cut-off of a removal at; zero for off.
func (c ResetChoice) cutOff(at time.Time) time.Time {
	switch {
	case c.Off:
		return time.Time{}
	case !c.Before.IsZero():
		return c.Before.UTC()
	}
	return at.Add(-ResetCutOff)
}

// setBackFrom is the time from which a removal at sets addresses back: the
// cut-off, and the usual one also where reset by mail is left off.
func (c ResetChoice) setBackFrom(at time.Time) time.Time {
	c.Off = false
	return c.cutOff(at)
}

// AddressesSetBackKey is the setting that holds, of the removals of all
// passwords, the time of each and from when it set addresses back ([]setBack).
// No API takes it, and no restore brings or removes it (scopeTables); a store
// that holds none takes the backup's.
const AddressesSetBackKey = "auth.addresses_set_back"

// setBack is one removal's entry of AddressesSetBackKey.
type setBack struct {
	At   time.Time `json:"at"`
	From time.Time `json:"from"`
}

// settledSince is the condition on a user's columns that the address in effect
// was set or confirmed at or after the time given twice (UserEmail.SettledAt).
const settledSince = `(email_verified_at >= ? OR email_changed_at >= ?)`

// setAddressesBack sets back in tx every verified address settled since from,
// as "confirm your address again" does, and ends the mails that wait for it
// but the security notices. It returns the users, the removed ones aside.
func (s *Store) setAddressesBack(ctx context.Context, tx *sql.Tx, from time.Time) (int, error) {
	failed := func(err error) (int, error) { return 0, fmt.Errorf("addresses to be confirmed again: %w", err) }
	text := formatTime(from)
	users, err := s.unconfirmAddresses(ctx, tx, settledSince, text, text)
	if err != nil {
		return failed(err)
	}
	n := 0
	for _, u := range users {
		if !u.removed {
			n++
		}
		if err := s.endMailToUnconfirmed(ctx, tx, u, true); err != nil {
			return failed(err)
		}
	}
	return n, nil
}

// keepSetBack adds in tx the removal at, which set back from from, to
// AddressesSetBackKey. An earlier entry that sets back no more than this one
// is dropped: a backup that does not know it does not know this one either.
func (s *Store) keepSetBack(ctx context.Context, tx *sql.Tx, at, from time.Time) error {
	var held []setBack
	if err := readSettingIn(ctx, tx, AddressesSetBackKey, &held); err != nil {
		return err
	}
	held = slices.DeleteFunc(held, func(e setBack) bool { return !e.From.Before(from) })
	return s.putSetting(ctx, tx, AddressesSetBackKey, append(held, setBack{At: at, From: from.UTC()}))
}

// setBackSince is from when the addresses of the backup attached as bk are to
// be set back: the earliest of the removals this store holds that the backup
// does not know, or of all where that tells none. ok is false where this store
// holds none.
func setBackSince(ctx context.Context, tx *sql.Tx) (from time.Time, ok bool, err error) {
	var held []setBack
	if err := readSettingIn(ctx, tx, AddressesSetBackKey, &held); err != nil || len(held) == 0 {
		return from, false, err
	}
	// the last removal the backup knows; none, or one that does not read, is
	// the zero time
	var raw string
	var known time.Time
	err = tx.QueryRowContext(ctx, `SELECT value FROM bk.settings WHERE key = ? AND deleted_at IS NULL`, AuthInvalidatedKey).Scan(&raw)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return from, false, err
	}
	if err == nil && json.Unmarshal([]byte(raw), &known) != nil {
		known = time.Time{}
	}
	unknown := slices.DeleteFunc(slices.Clone(held), func(e setBack) bool { return !e.At.After(known) })
	if len(unknown) == 0 {
		unknown = held
	}
	from = unknown[0].From
	for _, e := range unknown[1:] {
		if e.From.Before(from) {
			from = e.From
		}
	}
	return from, true, nil
}

// markResetByMail marks in tx every account but spared whose password the removal
// at takes, and marks anew, by the stricter choice, every one still without a
// password that a removal marked before. cut is the cut-off, zero for no
// reset by mail. It runs before the passwords go.
func (s *Store) markResetByMail(ctx context.Context, tx *sql.Tx, at, cut time.Time, spared int64) error {
	column := nullTime(cut)
	const has = `(password_hash <> '' OR opaque_record IS NOT NULL)`
	if _, err := tx.ExecContext(ctx, `UPDATE users SET reset_before = CASE
			WHEN reset_removed_at IS NULL OR `+has+` THEN ?
			WHEN reset_before IS NULL OR ? IS NULL THEN NULL
			ELSE min(reset_before, ?) END,
		reset_removed_at = ?, origin = ?, version = version + 1
		WHERE id <> ? AND deleted_at IS NULL AND (`+has+` OR reset_removed_at IS NOT NULL)`,
		column, column, column, formatTime(at), s.nodeID, spared); err != nil {
		return fmt.Errorf("reset by mail after the removal: %w", err)
	}
	return nil
}

// voidRemovedMail ends in tx every mail link there is and the mails that wait
// with one, the reset mails and the requests to a manager among them. A link
// that drops an address before is not mailed again.
func (s *Store) voidRemovedMail(ctx context.Context, tx *sql.Tx) error {
	failed := func(err error) error { return fmt.Errorf("mails of before the removal: %w", err) }
	if _, err := tx.ExecContext(ctx, `DELETE FROM mail_links`); err != nil {
		return failed(err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE mail_outbox SET state = ?, body = '', held_since = NULL, updated_at = ?
		WHERE kind IN (?, ?, ?, ?, ?) AND state IN (?, ?)`,
		MailCancelled, s.nowText(), LinkVerify, KindResetMail, LinkRelease, KindFactorAsk, KindFactorAskMore, MailQueued, MailSending); err != nil {
		return failed(err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE users SET email_release_due = 0 WHERE email_release_due = 1`); err != nil {
		return failed(err)
	}
	return nil
}

// endResetMark takes in tx the mark of the users matching where: their
// password is written, or removed on purpose.
func endResetMark(ctx context.Context, tx *sql.Tx, where string, args ...any) error {
	if _, err := tx.ExecContext(ctx, `UPDATE users SET reset_removed_at = NULL, reset_before = NULL
		WHERE (reset_removed_at IS NOT NULL OR reset_before IS NOT NULL) AND `+where, args...); err != nil {
		return fmt.Errorf("the mark of a removal: %w", err)
	}
	return nil
}

// markedResets reads in tx what reset by mail judges of every account that is
// marked and without a password, and whether reset by mail is on at all.
func (s *Store) markedResets(ctx context.Context, tx *sql.Tx) (out []ResetFacts, on bool, err error) {
	f := ResetFacts{Mail: DefaultMail()}
	if err := readSettingIn(ctx, tx, MailKey, &f.Mail); err != nil {
		return nil, false, err
	}
	var restored MailRestore
	if err := readSettingIn(ctx, tx, MailRestoreKey, &restored); err != nil {
		return nil, false, err
	}
	f.Restored = restored.Off
	rows, err := tx.QueryContext(ctx, `SELECT id FROM users WHERE reset_removed_at IS NOT NULL AND password_hash = '' AND opaque_record IS NULL AND deleted_at IS NULL ORDER BY id`)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, false, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	rows.Close()
	for _, id := range ids {
		u, ok, err := s.ResetFactsIn(ctx, tx, id)
		if err != nil {
			return nil, false, err
		}
		if ok {
			out = append(out, u)
		}
	}
	return out, f.On(), nil
}
