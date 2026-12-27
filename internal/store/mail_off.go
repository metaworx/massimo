// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// A restore switches mail off (AP Mail v1.0, Block 7; docs/store.md, "Mail
// off by a restore") where it brings users, whose accounts and addresses are
// those of the backup's time, or where the settings it brings send mail to
// another server or switch the security notices: a person looks before
// anything is mailed. The mail settings' switch goes off, and the
// box's own setting MailRestoreKey, which no restore replaces, says that a
// restore did it: until a holder of mail switches mail on again or dismisses
// the warning, nothing is sent, whatever a later restore of the settings
// brings, and no waiting mail ages.

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// MailRestoreKey is the setting that holds MailRestore.
const MailRestoreKey = "mail.off_by_restore"

// MailRestore is what a restore left of mail.
type MailRestore struct {
	// Off says that a restore switched mail off and nobody has answered it.
	Off   bool      `json:"off"`
	Since time.Time `json:"since,omitzero"` // the restore's time
	// Lifted is when mail was switched on or the warning dismissed: the
	// ages of the mails that waited run from then.
	Lifted time.Time `json:"lifted,omitzero"`
	// Logged says that the log has the warning's line, which the server
	// writes, since a restore may run without one.
	Logged bool `json:"logged,omitempty"`
}

// MailRestore returns the state; the zero one where no restore set it.
func (s *Store) MailRestore(ctx context.Context) (MailRestore, error) {
	raw, ok, err := s.Setting(ctx, MailRestoreKey)
	if err != nil || !ok {
		return MailRestore{}, err
	}
	var m MailRestore
	if err := json.Unmarshal(raw, &m); err != nil {
		return MailRestore{}, fmt.Errorf("store: %s: %w", MailRestoreKey, err)
	}
	return m, nil
}

// MailRestoreLogged says that the log has the warning's line.
func (s *Store) MailRestoreLogged(ctx context.Context) error {
	// read and written in one, so that a lift between is not undone
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("store: %s: %w", MailRestoreKey, err)
	}
	defer tx.Rollback()
	var m MailRestore
	if err := readSettingIn(ctx, tx, MailRestoreKey, &m); err != nil {
		return fmt.Errorf("store: %w", err)
	}
	if !m.Off || m.Logged {
		return nil
	}
	m.Logged = true
	if err := s.putMailRestore(ctx, tx, m, 0); err != nil {
		return fmt.Errorf("store: %s: %w", MailRestoreKey, err)
	}
	return tx.Commit()
}

// LiftMailRestore ends the state at at, and reports whether it was on: the
// mails that wait are due, and their 24 and 72 hours run from at.
func (s *Store) LiftMailRestore(ctx context.Context, at time.Time, by int64) (bool, error) {
	failed := func(err error) (bool, error) { return false, fmt.Errorf("store: %s: %w", MailRestoreKey, err) }
	if err := s.writable(); err != nil {
		return false, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	var m MailRestore
	if err := readSettingIn(ctx, tx, MailRestoreKey, &m); err != nil {
		return failed(err)
	}
	if !m.Off {
		return false, nil
	}
	m.Off, m.Lifted = false, at.UTC()
	if err := s.putMailRestore(ctx, tx, m, by); err != nil {
		return failed(err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE mail_outbox SET give_up_at = ?, held_since = NULL, next_try = ?, updated_at = ? WHERE state = ?`,
		formatTime(at.Add(MailGiveUp)), formatTime(at), s.nowText(), MailQueued); err != nil {
		return failed(err)
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return true, nil
}

func (s *Store) putMailRestore(ctx context.Context, tx *sql.Tx, m MailRestore, by int64) error {
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return s.writeSettingIn(ctx, tx, MailRestoreKey, string(raw), by)
}

// mailOff switches mail off after a restore and marks the hold, also where
// mail is not set up: a later restore of the settings, or a set-up, meets it.
// before is the mail settings as the box had them (resetSwitch): a restore of
// the settings alone holds mail only where it goes elsewhere or in another
// name now (Redirected), was switched off, or the notices' switch is another. After a restore of the users the
// mails that wait with a link are cancelled: it removed their links.
func (r *restorer) mailOff(ctx context.Context, before Mail) error {
	users := r.scopes[ScopeUsers]
	if !users && !r.scopes[ScopeSettings] {
		return nil
	}
	failed := func(err error) error { return fmt.Errorf("store: restore: mail off: %w", err) }
	m := DefaultMail()
	if err := readSettingIn(ctx, r.tx, MailKey, &m); err != nil {
		return failed(err)
	}
	if !users {
		// a hold that stands already holds these settings besides
		var held MailRestore
		if err := readSettingIn(ctx, r.tx, MailRestoreKey, &held); err != nil {
			return failed(err)
		}
		if held.Off || !m.Redirected(before) && before.NoticesOff == m.NoticesOff && !(before.On && !m.On) {
			return nil
		}
	}
	switched := m.On && m.Ready()
	// settings that came switched off stop the mail that was on, and say so
	stopped := !users && before.Enabled() && !m.On
	if switched {
		m.On = false
		raw, err := json.Marshal(m)
		if err != nil {
			return failed(err)
		}
		if err := r.s.writeSettingIn(ctx, r.tx, MailKey, string(raw), 0); err != nil {
			return failed(err)
		}
	}
	if err := r.s.putMailRestore(ctx, r.tx, MailRestore{Off: true, Since: r.s.now().UTC()}, 0); err != nil {
		return failed(err)
	}
	if users {
		if _, err := r.tx.ExecContext(ctx, `UPDATE main.mail_outbox SET state = ?, body = '', held_since = NULL, updated_at = ?
			WHERE state IN (?, ?) AND expires_at IS NOT NULL`, MailCancelled, r.s.nowText(), MailQueued, MailSending); err != nil {
			return failed(err)
		}
	}
	if switched || stopped {
		var off RestoreMailOff
		if err := r.tx.QueryRowContext(ctx, `SELECT count(*) FROM main.mail_outbox WHERE state IN (?, ?)`, MailQueued, MailSending).Scan(&off.Waiting); err != nil {
			return failed(err)
		}
		r.rep.MailOff = &off
	}
	return nil
}
