// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
)

// The settings of account mail (AP Mail v1.0, Block 2): MailKey is every
// one of them but the password, a JSON object (Mail); MailPasswordKey is the
// smarthost's password, sealed (sealedSettings).
const (
	MailKey         = "mail"
	MailPasswordKey = "mail.password"
)

// The server's limits of mail where the settings give none.
const (
	DefaultMailPerHour = 30
	DefaultMailPerDay  = 200
)

// Mail is how the server sends account mail: the smarthost and the sender.
type Mail struct {
	On   bool   `json:"on"` // the switch; off keeps the rest
	Host string `json:"host"`
	Port int    `json:"port"`
	Mode string `json:"mode"` // starttls, tls or plain (internal/mail)
	User string `json:"user"` // empty for no authentication
	CA   string `json:"ca"`   // PEM certificates added to the system's roots
	// FromName and From are the sender, ReplyTo where replies go.
	FromName string `json:"from_name"`
	From     string `json:"from"`
	ReplyTo  string `json:"reply_to"`
	PerHour  int    `json:"per_hour"`
	PerDay   int    `json:"per_day"`
}

// DefaultMail is the settings of a server that has none.
func DefaultMail() Mail {
	return Mail{Port: 587, Mode: "starttls", PerHour: DefaultMailPerHour, PerDay: DefaultMailPerDay}
}

// Ready reports whether there is a smarthost and a sender to send with.
func (m Mail) Ready() bool { return m.Host != "" && m.From != "" }

// Enabled reports whether mail is sent: switched on, and Ready.
func (m Mail) Enabled() bool { return m.On && m.Ready() }

// serverMark names the server, the account and the way it is verified that a
// password was entered for. It is sealed with the password, so that a
// settings row written past SetMail never takes the password elsewhere.
func (m Mail) serverMark() string {
	ca := sha256.Sum256([]byte(m.CA))
	raw, _ := json.Marshal([]any{m.Host, m.Port, m.Mode, m.User, hex.EncodeToString(ca[:])})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// mailPassword is what the sealed box of MailPasswordKey holds.
type mailPassword struct {
	Password string `json:"password"`
	Server   string `json:"server"` // serverMark
}

// sameServer reports whether o goes to the server, as the same account and
// verified the same way, that m does: what a stored password was entered for.
func (m Mail) sameServer(o Mail) bool {
	return m.Host == o.Host && m.Port == o.Port && m.Mode == o.Mode && m.User == o.User && m.CA == o.CA
}

// MailSecret is what the store holds of the smarthost's password.
type MailSecret struct {
	Set      bool   // one is stored
	Lost     bool   // it does not open, or was not sealed for the server stored
	Password string // the password; empty unless Set and not Lost
}

// Mail returns the mail settings, DefaultMail where none are stored, and the
// password, both read by one statement, so that a password is never read with
// settings it was not stored for.
func (s *Store) Mail(ctx context.Context) (Mail, MailSecret, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT key, value FROM settings WHERE key IN (?, ?) AND deleted_at IS NULL`, MailKey, MailPasswordKey)
	if err != nil {
		return Mail{}, MailSecret{}, fmt.Errorf("store: mail settings: %w", err)
	}
	defer rows.Close()
	return s.scanMail(rows)
}

// scanMail reads the two rows of Mail.
func (s *Store) scanMail(rows *sql.Rows) (Mail, MailSecret, error) {
	m, kept := DefaultMail(), sql.NullString{}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return Mail{}, MailSecret{}, fmt.Errorf("store: mail settings: %w", err)
		}
		if key == MailKey {
			if err := json.Unmarshal([]byte(value), &m); err != nil {
				return Mail{}, MailSecret{}, fmt.Errorf("store: setting %s: %w", key, err)
			}
			continue
		}
		kept = sql.NullString{String: value, Valid: true}
	}
	if err := rows.Err(); err != nil {
		return Mail{}, MailSecret{}, fmt.Errorf("store: mail settings: %w", err)
	}
	secret := MailSecret{}
	if kept.Valid {
		secret = s.openMailPassword(kept.String, m)
	}
	return m, secret, nil
}

// openMailPassword opens the stored row of MailPasswordKey for the settings
// m: a JSON string of a sealed box holding a mailPassword, lost where it was
// sealed for another server than m's.
func (s *Store) openMailPassword(value string, m Mail) MailSecret {
	var kept string
	var p mailPassword
	if json.Unmarshal([]byte(value), &kept) != nil {
		return MailSecret{Set: true, Lost: true}
	}
	plain, lost := s.openSecret(MailPasswordKey, kept)
	// one kept plain is no password this server wrote
	if lost || plain == kept || json.Unmarshal([]byte(plain), &p) != nil || p.Server != m.serverMark() {
		return MailSecret{Set: true, Lost: true}
	}
	return MailSecret{Set: true, Password: p.Password}
}

// SetMail changes the mail settings for the user by (0: the command line) in
// one transaction: change edits the settings stored, and may refuse with an
// error, which is returned as it is. A password that is not nil is stored
// sealed, an empty one removing it. Where it is nil and the host, port,
// mode, user or CA certificate changes, the stored password is removed: it
// never goes to a server it was not entered for.
func (s *Store) SetMail(ctx context.Context, change func(*Mail) error, password *string, by int64) (Mail, MailSecret, error) {
	fail := func(err error) (Mail, MailSecret, error) {
		return Mail{}, MailSecret{}, fmt.Errorf("store: mail settings: %w", err)
	}
	if err := s.writable(); err != nil {
		return Mail{}, MailSecret{}, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback()
	was := DefaultMail()
	if err := readSettingIn(ctx, tx, MailKey, &was); err != nil {
		return fail(err)
	}
	m := was
	if err := change(&m); err != nil {
		return Mail{}, MailSecret{}, err
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return fail(err)
	}
	if err := s.writeSettingIn(ctx, tx, MailKey, string(raw), by); err != nil {
		return fail(err)
	}
	switch {
	case password != nil && *password != "":
		plain, err := json.Marshal(mailPassword{Password: *password, Server: m.serverMark()})
		if err != nil {
			return fail(err)
		}
		sealed, err := s.sealSecret(MailPasswordKey, string(plain))
		if err != nil {
			return fail(err)
		}
		kept, err := json.Marshal(sealed)
		if err != nil {
			return fail(err)
		}
		if err := s.writeSettingIn(ctx, tx, MailPasswordKey, string(kept), by); err != nil {
			return fail(err)
		}
	case password != nil || !was.sameServer(m):
		now := s.nowText()
		if _, err := tx.ExecContext(ctx, `UPDATE settings SET deleted_at = ?, updated_at = ?, updated_by = ?, origin = ?, version = version + 1 WHERE key = ? AND deleted_at IS NULL`,
			now, now, nullID(by), s.nodeID, MailPasswordKey); err != nil {
			return fail(err)
		}
	}
	var stored sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ? AND deleted_at IS NULL`, MailPasswordKey).Scan(&stored)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fail(err)
	}
	if err := tx.Commit(); err != nil {
		return fail(err)
	}
	secret := MailSecret{}
	if stored.Valid {
		secret = s.openMailPassword(stored.String, m)
	}
	return m, secret, nil
}

// writeSettingIn is SetSettingBy within tx, its value already JSON.
func (s *Store) writeSettingIn(ctx context.Context, tx *sql.Tx, key, value string, by int64) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO settings (key, value, updated_at, updated_by, origin) VALUES (?, ?, ?, ?, ?)
		ON CONFLICT (key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at, updated_by = excluded.updated_by,
			origin = excluded.origin, version = settings.version + 1, deleted_at = NULL`, key, value, s.nowText(), nullID(by), s.nodeID)
	if err != nil {
		return fmt.Errorf("setting %s: %w", key, err)
	}
	return nil
}
