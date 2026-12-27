// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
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
	// NoticesOff is the switch of the security notices, off: none is queued.
	NoticesOff bool `json:"notices_off,omitempty"`
	// Reset is the switch of the password reset by mail (Block 10), and
	// ResetExcluded the roles it leaves out besides those it always does.
	Reset         bool     `json:"reset,omitempty"`
	ResetExcluded []string `json:"reset_excluded,omitempty"`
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
// verified the same way, that m does: what a stored password was entered for
// (serverMark).
func (m Mail) sameServer(o Mail) bool { return m.serverMark() == o.serverMark() }

// Redirected reports whether m sends mail elsewhere or in another name than
// old does: the server, the account, the certificate's authorities, or the
// sender and where replies go.
func (m Mail) Redirected(old Mail) bool {
	return m.Host != old.Host || m.Port != old.Port || m.Mode != old.Mode || m.User != old.User || m.CA != old.CA ||
		m.From != old.From || m.FromName != old.FromName || m.ReplyTo != old.ReplyTo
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
	// mail or the reset turned off, or a role left out of it, voids what was
	// mailed: no link comes back when it is turned on again
	if !m.On || !m.Reset {
		if err := s.voidResets(ctx, tx, ""); err != nil {
			return fail(err)
		}
	}
	for _, key := range m.ResetExcluded {
		if err := s.voidResets(ctx, tx, `r.key = ?`, key); err != nil {
			return fail(err)
		}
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

// The bounds of the security notices (AP Mail v1.0, Block 7): a day's, of
// all and of one recipient, and of one kind about one user to one recipient.
const (
	MailNoticesPerDay       = 200
	MailNoticesPerRecipient = 20
	MailNoticesPerKind      = 5
	// MailMoreAgain is how soon the notice that says that more were dropped
	// goes to a recipient again, where one of a reserved kind was dropped.
	MailMoreAgain = time.Hour
)

// How long a mail waits: given up after MailGiveUp, which stands still while
// it waits for a limit or a paused outbox, and at the latest MailMaxAge after
// it was queued.
const (
	MailGiveUp = 24 * time.Hour
	MailMaxAge = 72 * time.Hour
	mailDay    = 24 * time.Hour // the window of a day's bounds
)

// MailContent is what the sealed body of a row holds: the recipient and the
// user too, so that a row whose columns were edited is not sent.
type MailContent struct {
	To      string `json:"to"`
	UserID  int64  `json:"user_id,omitempty"`
	ToName  string `json:"to_name,omitempty"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

// The outbox of account mail (AP Mail v1.0, Block 3): the rows of
// mail_outbox. The server's worker decides when a mail is sent or given
// up; the store keeps the rows, seals each body with the row's uuid as its
// additional data, and erases it once the mail is sent or given up. The
// recipient is a content column: it is compared in Go and no query filters
// on it. Every time is the caller's, of the worker's clock.

// MailClass is a mail's place in the outbox: its limits and its turn.
type MailClass int

// The classes. The server sends security notices first and resets last.
const (
	MailNotice MailClass = iota // a security notice, with a budget of its own
	MailNormal                  // any other mail
	MailReset                   // a password reset, sent after the others
	// MailAsk is a request to a manager (AP Mail v1.0, Block 8): limits of
	// its own, which no other class counts against, nor it against theirs.
	MailAsk
)

// The states of a mail of the outbox.
const (
	MailQueued    = "queued"
	MailSending   = "sending"
	MailSent      = "sent"
	MailFailed    = "failed"
	MailCancelled = "cancelled"
)

// OutboxMail is a row of the outbox.
type OutboxMail struct {
	ID        int64
	UUID      string
	MessageID string
	Kind      string
	Class     MailClass
	Recipient string
	UserID    int64  // 0 for none
	Body      string // sealed; OpenMailBody
	State     string
	Tries     int
	ReplyCode int
	Expires   time.Time // zero for none
	GiveUp    time.Time
	HeldSince time.Time // zero when not held
	NextTry   time.Time
	SentAt    time.Time
	Created   time.Time
	// Reset says that the recipient was confirmed since the mail was
	// queued: it counts no more into the unverified share of the address
	// (NewMail's admit).
	Reset bool
}

const outboxColumns = `id, uuid, message_id, kind, class, recipient, user_id, body, state, tries, reply_code, expires_at, give_up_at, held_since, next_try, sent_at, created_at`

// outboxMeta is outboxColumns with every body left unread: what counting and
// choosing a mail need (MailBody reads the one that is sent).
var outboxMeta = strings.Replace(outboxColumns, " body,", " '',", 1)

func scanOutbox(rows *sql.Rows) ([]OutboxMail, error) {
	defer rows.Close()
	var out []OutboxMail
	for rows.Next() {
		var m OutboxMail
		var user sql.NullInt64
		var expires, giveUp, held, next, sent, created sql.NullString
		if err := rows.Scan(&m.ID, &m.UUID, &m.MessageID, &m.Kind, &m.Class, &m.Recipient, &user, &m.Body, &m.State, &m.Tries,
			&m.ReplyCode, &expires, &giveUp, &held, &next, &sent, &created); err != nil {
			return nil, err
		}
		m.UserID = user.Int64
		m.Expires, m.GiveUp, m.HeldSince = parseTime(expires), parseTime(giveUp), parseTime(held)
		m.NextTry, m.SentAt, m.Created = parseTime(next), parseTime(sent), parseTime(created)
		out = append(out, m)
	}
	return out, rows.Err()
}

// outbox reads the rows where selects, without their bodies.
func (s *Store) outbox(ctx context.Context, q querier, where string, args ...any) ([]OutboxMail, error) {
	return s.outboxOf(ctx, q, outboxMeta, where, args...)
}

func (s *Store) outboxOf(ctx context.Context, q querier, columns, where string, args ...any) ([]OutboxMail, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+columns+` FROM mail_outbox WHERE `+where+` ORDER BY id`, args...)
	if err != nil {
		return nil, fmt.Errorf("store: mail outbox: %w", err)
	}
	out, err := scanOutbox(rows)
	if err != nil {
		return nil, fmt.Errorf("store: mail outbox: %w", err)
	}
	return out, nil
}

// querier is a database or a transaction.
type querier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

// NewMail is a mail to queue: m's message ID, kind, class, recipient, user,
// expiry, first try and give-up time, its Created the time now, and body,
// which is stored sealed. admit is given the mails queued since since, the
// cancelled ones left out, and every mail that waits, however old, all
// without their bodies, and refuses with an error, which is returned as
// it is; counting and adding are one transaction.
func (s *Store) NewMail(ctx context.Context, m OutboxMail, body string, since time.Time, admit func([]OutboxMail) error) (string, error) {
	fail := func(err error) (string, error) { return "", fmt.Errorf("store: mail outbox: %w", err) }
	if err := s.writable(); err != nil {
		return "", err
	}
	uuid := newUUID()
	sealed, err := s.sealMail(uuid, body)
	if err != nil {
		return fail(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback()
	recent, err := s.recentMail(ctx, tx, since)
	if err != nil {
		return "", err
	}
	if err := admit(recent); err != nil {
		return "", err
	}
	if err := insertMail(ctx, tx, uuid, sealed, m); err != nil {
		return fail(err)
	}
	if err := tx.Commit(); err != nil {
		return fail(err)
	}
	return uuid, nil
}

// insertMail adds the queued row of m, its body sealed already.
func insertMail(ctx context.Context, tx *sql.Tx, uuid, sealed string, m OutboxMail) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO mail_outbox (uuid, message_id, kind, class, recipient, user_id, body, state, expires_at, give_up_at, next_try, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, uuid, m.MessageID, m.Kind, m.Class, m.Recipient, nullID(m.UserID), sealed, MailQueued,
		nullTime(m.Expires), formatTime(m.GiveUp), formatTime(m.NextTry), formatTime(m.Created), formatTime(m.Created))
	return err
}

// recentMail are the rows NewMail's admit is given.
func (s *Store) recentMail(ctx context.Context, tx *sql.Tx, since time.Time) ([]OutboxMail, error) {
	mails, err := s.outbox(ctx, tx, `(created_at > ? AND state != ?) OR state IN (?, ?)`, formatTime(since), MailCancelled, MailQueued, MailSending)
	if err != nil {
		return nil, err
	}
	return mails, s.markReset(ctx, tx, mails)
}

// SentMailTo records a mail that was sent outside the outbox, to recipient
// about the user of userID, 0 for none, so that it counts into the server's
// limit, and a notice for its recipient too: no body.
func (s *Store) SentMailTo(ctx context.Context, messageID, kind string, class MailClass, userID int64, recipient string, at time.Time) error {
	if err := s.writable(); err != nil {
		return err
	}
	now := formatTime(at)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO mail_outbox (uuid, message_id, kind, class, recipient, user_id, state, give_up_at, next_try, sent_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, newUUID(), messageID, kind, class, recipient, nullID(userID), MailSent, now, now, now, now, now); err != nil {
		return fmt.Errorf("store: mail outbox: %w", err)
	}
	return nil
}

// MailSentAhead records a mail that is about to be sent outside the outbox,
// the test mail, as sent at at: it counts into the server's limits from now
// on, also where the server ends during the send. MailNotSent takes that
// back where the send fails.
func (s *Store) MailSentAhead(ctx context.Context, messageID, kind string, class MailClass, at time.Time) (int64, error) {
	if err := s.writable(); err != nil {
		return 0, err
	}
	now := formatTime(at)
	res, err := s.db.ExecContext(ctx, `INSERT INTO mail_outbox (uuid, message_id, kind, class, state, give_up_at, next_try, sent_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, newUUID(), messageID, kind, class, MailSent, now, now, now, now, now)
	if err != nil {
		return 0, fmt.Errorf("store: mail outbox: %w", err)
	}
	return res.LastInsertId()
}

// MailNotSent marks a mail of MailSentAhead as failed: it counts into no
// limit of mails sent, its row staying.
func (s *Store) MailNotSent(ctx context.Context, id int64, at time.Time) error {
	_, err := s.execMail(ctx, `UPDATE mail_outbox SET state = ?, sent_at = NULL, updated_at = ? WHERE id = ?`, MailFailed, formatTime(at), id)
	return err
}

// MailOfKindSince returns the mails of kind queued after since, whatever
// became of them, the oldest first, without their bodies.
func (s *Store) MailOfKindSince(ctx context.Context, kind string, since time.Time) ([]OutboxMail, error) {
	return s.outbox(ctx, s.db, `kind = ? AND created_at > ?`, kind, formatTime(since))
}

// MailDue returns the mails that are to go at at and were never tried,
// without their bodies.
func (s *Store) MailDue(ctx context.Context, at time.Time) ([]OutboxMail, error) {
	return s.outbox(ctx, s.db, `state IN (?, ?) AND tries = 0 AND next_try <= ?`, MailQueued, MailSending, formatTime(at))
}

// QueuedMail returns the mails that wait, the oldest first, without their
// bodies.
func (s *Store) QueuedMail(ctx context.Context) ([]OutboxMail, error) {
	return s.outbox(ctx, s.db, `state = ?`, MailQueued)
}

// OutboxMails returns every row of the outbox, the oldest first, with the
// sealed bodies.
func (s *Store) OutboxMails(ctx context.Context) ([]OutboxMail, error) {
	return s.outboxOf(ctx, s.db, outboxColumns, `1`)
}

// MailBody returns the sealed body of the mail id.
func (s *Store) MailBody(ctx context.Context, id int64) (string, error) {
	var body string
	if err := s.db.QueryRowContext(ctx, `SELECT body FROM mail_outbox WHERE id = ?`, id).Scan(&body); err != nil {
		return "", fmt.Errorf("store: mail outbox: %w", err)
	}
	return body, nil
}

// SentMailSince returns the mails sent after since, the oldest first,
// without their bodies.
func (s *Store) SentMailSince(ctx context.Context, since time.Time) ([]OutboxMail, error) {
	return s.outbox(ctx, s.db, `sent_at > ?`, formatTime(since))
}

// OpenMailBody opens the body of m; lost where it does not open.
func (s *Store) OpenMailBody(m OutboxMail) (body string, lost bool) {
	plain, lost := s.openSecret(m.UUID, m.Body)
	// one kept plain is no body this server wrote
	if lost || plain == m.Body {
		return "", true
	}
	return plain, false
}

// MailUserGone reports whether the user of a mail is removed or disabled.
func (s *Store) MailUserGone(ctx context.Context, userID int64) (bool, error) {
	var gone bool
	err := s.db.QueryRowContext(ctx, `SELECT deleted_at IS NOT NULL OR disabled FROM users WHERE id = ?`, userID).Scan(&gone)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return true, nil
	case err != nil:
		return false, fmt.Errorf("store: mail outbox: %w", err)
	}
	return gone, nil
}

// forgottenPrefix marks a recipient that forgetRecipients replaced.
const forgottenPrefix = "forgotten:"

// recipientMark is what stands for address in a row whose recipient is
// forgotten: a hash under a key of its own, derived from the key file, which
// nobody without that file can guess the address from, and by which the
// address's limits still count the row (SentTo). "" where the store has no
// key: only a read-only one has none, which writes no row and compares none.
func (s *Store) recipientMark(address string) string {
	key := s.markKey()
	if key == nil {
		return ""
	}
	h := hmac.New(sha256.New, key)
	h.Write([]byte("mail recipient\n" + strings.ToLower(address)))
	return forgottenPrefix + hex.EncodeToString(h.Sum(nil))
}

// SentTo reports whether the row m is a mail to address, its recipient
// kept or forgotten.
func (s *Store) SentTo(m OutboxMail, address string) bool {
	if strings.EqualFold(m.Recipient, address) {
		return true
	}
	mark := s.recipientMark(address)
	return mark != "" && m.Recipient == mark
}

// endMail runs a write that ends the row id and, in the same transaction,
// forgets its recipient where that is no address of its user any more: one
// removed or replaced while the mail was on its way.
func (s *Store) endMail(ctx context.Context, id int64, query string, args ...any) error {
	if err := s.writable(); err != nil {
		return err
	}
	failed := func(err error) error { return fmt.Errorf("store: mail outbox: %w", err) }
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, query, args...); err != nil {
		return failed(err)
	}
	var user sql.NullInt64
	err = tx.QueryRowContext(ctx, `SELECT user_id FROM mail_outbox WHERE id = ?`, id).Scan(&user)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return failed(err)
	}
	if user.Valid {
		if err := s.forgetGone(ctx, tx, user.Int64); err != nil {
			return failed(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	return nil
}

// forgetGone is forgetRecipients keeping the addresses the user's row holds
// in tx: none for a removed user, or one that is not there.
func (s *Store) forgetGone(ctx context.Context, tx *sql.Tx, userID int64) error {
	e, err := scanEmail(tx.QueryRowContext(ctx, `SELECT `+emailColumns+` FROM users WHERE id = ? AND deleted_at IS NULL`, userID))
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("mail recipients of user %d: %w", userID, err)
	}
	return s.forgetRecipients(ctx, tx, userID, e.mailed()...)
}

// forgetRecipients replaces, in the rows of a user that no longer wait,
// every recipient but those of keep by its mark, in tx: an address that is
// removed, or its user's with the user, stays in no row. A row that waits
// is cancelled first by whoever means it to go.
func (s *Store) forgetRecipients(ctx context.Context, tx *sql.Tx, userID int64, keep ...string) error {
	rows, err := s.outbox(ctx, tx, `user_id = ? AND state NOT IN (?, ?)`, userID, MailQueued, MailSending)
	if err != nil {
		return err
	}
	for _, m := range rows {
		if m.Recipient == "" || strings.HasPrefix(m.Recipient, forgottenPrefix) ||
			slices.ContainsFunc(keep, func(a string) bool { return strings.EqualFold(a, m.Recipient) }) {
			continue
		}
		if _, err := tx.ExecContext(ctx, `UPDATE mail_outbox SET recipient = ? WHERE id = ?`, s.recipientMark(m.Recipient), m.ID); err != nil {
			return fmt.Errorf("mail recipients of user %d: %w", userID, err)
		}
	}
	return nil
}

// execMail runs a write of the outbox.
func (s *Store) execMail(ctx context.Context, query string, args ...any) (int64, error) {
	if err := s.writable(); err != nil {
		return 0, err
	}
	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("store: mail outbox: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("store: mail outbox: %w", err)
	}
	return n, nil
}

// ClaimMail marks a queued mail as being sent; false where it is not queued
// any more, cancelled meanwhile.
func (s *Store) ClaimMail(ctx context.Context, id int64, at time.Time) (bool, error) {
	n, err := s.execMail(ctx, `UPDATE mail_outbox SET state = ?, updated_at = ? WHERE id = ? AND state = ?`, MailSending, formatTime(at), id, MailQueued)
	return n == 1, err
}

// RequeueSending puts back the mails a server that ended left as being sent:
// they are sent again, with the same Message-ID.
func (s *Store) RequeueSending(ctx context.Context, at time.Time) (int64, error) {
	return s.execMail(ctx, `UPDATE mail_outbox SET state = ?, updated_at = ? WHERE state = ?`, MailQueued, formatTime(at), MailSending)
}

// MailDelivered marks a mail as sent and erases its body.
func (s *Store) MailDelivered(ctx context.Context, id int64, at time.Time) error {
	now := formatTime(at)
	return s.endMail(ctx, id, `UPDATE mail_outbox SET state = ?, body = '', reply_code = 250, held_since = NULL, sent_at = ?, updated_at = ? WHERE id = ?`, MailSent, now, now, id)
}

// MailRetry puts a claimed mail back into the queue: with its tries, the
// code of the reply and its next try.
func (s *Store) MailRetry(ctx context.Context, id int64, tries, code int, next, at time.Time) error {
	_, err := s.execMail(ctx, `UPDATE mail_outbox SET state = ?, tries = ?, reply_code = ?, next_try = ?, updated_at = ? WHERE id = ? AND state = ?`,
		MailQueued, tries, code, formatTime(next), formatTime(at), id, MailSending)
	return err
}

// EndMail ends a mail that waits or is being sent, as MailFailed or
// MailCancelled, and erases its body.
func (s *Store) EndMail(ctx context.Context, id int64, state string, tries, code int, at time.Time) error {
	return s.endMail(ctx, id, `UPDATE mail_outbox SET state = ?, body = '', tries = ?, reply_code = ?, held_since = NULL, updated_at = ? WHERE id = ? AND state IN (?, ?)`,
		state, tries, code, formatTime(at), id, MailQueued, MailSending)
}

// HoldMail marks a queued mail, or with id 0 every one, as waiting for a
// limit or a paused outbox since at, which its 24 h do not run; one held
// keeps the time it was held.
func (s *Store) HoldMail(ctx context.Context, id int64, at time.Time) error {
	now := formatTime(at)
	_, err := s.execMail(ctx, `UPDATE mail_outbox SET held_since = ?, updated_at = ? WHERE state = ? AND held_since IS NULL AND (? = 0 OR id = ?)`,
		now, now, MailQueued, id, id)
	return err
}

// ReleaseMail ends the wait of a queued mail, or with id 0 of every one:
// its give-up time is put off by how long it waited.
func (s *Store) ReleaseMail(ctx context.Context, id int64, at time.Time) error {
	if err := s.writable(); err != nil {
		return err
	}
	held, err := s.outbox(ctx, s.db, `state = ? AND held_since IS NOT NULL AND (? = 0 OR id = ?)`, MailQueued, id, id)
	if err != nil {
		return err
	}
	for _, m := range held {
		giveUp := m.GiveUp.Add(max(at.Sub(m.HeldSince), 0))
		if _, err := s.execMail(ctx, `UPDATE mail_outbox SET give_up_at = ?, held_since = NULL, updated_at = ? WHERE id = ?`,
			formatTime(giveUp), formatTime(at), m.ID); err != nil {
			return err
		}
	}
	return nil
}

// PruneMail deletes the rows of mails sent or given up before before.
func (s *Store) PruneMail(ctx context.Context, before time.Time) error {
	_, err := s.execMail(ctx, `DELETE FROM mail_outbox WHERE state IN (?, ?, ?) AND updated_at < ?`, MailSent, MailFailed, MailCancelled, formatTime(before))
	return err
}

// cancelUserMail cancels the queued mails of a user removed or disabled, but
// no security notice: whoever may disable or remove a user could silence the
// news of a change with it.
func (s *Store) cancelUserMail(ctx context.Context, tx *sql.Tx, userID int64) error {
	_, err := tx.ExecContext(ctx, `UPDATE mail_outbox SET state = ?, body = '', held_since = NULL, updated_at = ?
		WHERE user_id = ? AND state IN (?, ?) AND class != ?`,
		MailCancelled, s.nowText(), userID, MailQueued, MailSending, MailNotice)
	return err
}
