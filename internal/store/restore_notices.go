// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The backup's waiting security notices (AP Mail v1.0, Block 7, D27-C;
// docs/store.md, "Restore by scope"): the outbox is never restored, but a
// restore of users and sign-in brings over the notices that were still
// waiting in the backup, since they tell of changes to accounts that are now
// the server's again, and no question is asked. A notice is a mail of the
// class MailNotice with no expiry, as every mail that carries a link has one;
// no other mail comes over, and the live rows stay as they are.
//
// A notice comes over where it is of a kind the server names
// (NoticeKinds), no larger than a notice is and ends as one does
// (NoticeClosings), younger than MailMaxAge, its
// user is brought by the restore and is not removed after it, and the user
// holds the address it goes to after it (UserEmail.Holds). A live row of the
// same mail (by its uuid) stays as it is, but a cancelled one, which is
// queued again. The bounds of the notices hold over every row that waits,
// however old, and one restore brings at most maxBrought. It is written as a
// new try of the same mail, with its Message-ID and its age, sealed with the
// key the store keeps after the restore. A restricted restore brings no user
// (restore_accounts.go), and so no mail.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// The bounds of what a restore brings: of notices, and of one's sealed box,
// subject and body in bytes, far above what the server writes.
const (
	maxBrought        = 100
	maxBroughtBox     = 16 << 10
	maxBroughtSubject = 500
	maxBroughtBody    = 8 << 10
)

// bringNotices queues the backup's waiting notices that may still go.
func (r *restorer) bringNotices(ctx context.Context) error {
	if !r.scopes[ScopeUsers] || r.bkKey == nil || r.newKey == nil {
		return nil
	}
	now := r.s.now()
	rows, err := r.tx.QueryContext(ctx, `SELECT `+outboxColumns+` FROM bk.mail_outbox
		WHERE class = ? AND state IN (?, ?) AND expires_at IS NULL AND user_id IS NOT NULL AND created_at > ? ORDER BY id`,
		MailNotice, MailQueued, MailSending, formatTime(now.Add(-MailMaxAge)))
	if err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	waiting, err := scanOutbox(rows)
	if err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	// with the security notices switched off, as restored, none comes over
	settings := DefaultMail()
	if err := readSettingIn(ctx, r.tx, MailKey, &settings); err != nil {
		return fmt.Errorf("store: restore: %w", err)
	}
	brought, left := 0, 0
	if settings.NoticesOff {
		waiting, left = nil, len(waiting)
	}
	for _, m := range waiting {
		if brought >= maxBrought {
			left++
			continue
		}
		ok, err := r.bringNotice(ctx, m)
		if err != nil {
			return err
		}
		if ok {
			brought++
		} else {
			left++
		}
	}
	if (brought > 0 || left > 0) && !r.sel.DryRun {
		r.s.log.Info("store: restore: the backup's waiting security notices", "queued", brought, "left", left)
	}
	return nil
}

// bringNotice queues the backup's row m, where it may still go.
func (r *restorer) bringNotice(ctx context.Context, m OutboxMail) (bool, error) {
	failed := func(err error) (bool, error) { return false, fmt.Errorf("store: restore: a waiting notice: %w", err) }
	now := r.s.now()
	if !noticeKind(m.Kind) || len(m.Body) > maxBroughtBox {
		return false, nil
	}
	var user int64
	err := r.tx.QueryRowContext(ctx, `SELECT u.id FROM temp.restore_map p JOIN main.users u ON u.id = p.new
		WHERE p.tbl = 'users' AND p.old = ? AND p.mine = 1 AND u.deleted_at IS NULL`, m.UserID).Scan(&user)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return false, nil
	case err != nil:
		return failed(err)
	}
	var live int64
	var state string
	err = r.tx.QueryRowContext(ctx, `SELECT id, state FROM main.mail_outbox WHERE uuid = ?`, m.UUID).Scan(&live, &state)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		live = 0
	case err != nil:
		return failed(err)
	case state != MailCancelled:
		return false, nil
	}
	e, err := emailOf(ctx, r.tx, user)
	switch {
	case errors.Is(err, ErrNoUser) || errors.Is(err, ErrIntegrationUser):
		return false, nil
	case err != nil:
		return failed(err)
	case !e.Receiving(m.Recipient, now):
		return false, nil
	}
	recent, err := r.s.recentMail(ctx, r.tx, now.Add(-mailDay))
	if err != nil {
		return failed(err)
	}
	// every row that waits counts, however old, as one of the day
	waiting, ofKind := 0, 0
	for i, o := range recent {
		if o.Class != MailNotice {
			continue
		}
		if o.State == MailQueued || o.State == MailSending {
			waiting++
			recent[i].Created = now
		}
		if o.State != MailCancelled && recent[i].Created.After(now.Add(-mailDay)) && o.Kind == m.Kind && o.UserID == user && r.s.SentTo(o, m.Recipient) {
			ofKind++
		}
	}
	if waiting >= 2*MailNoticesPerDay && !NoticeReserved(m.Kind) || ofKind >= MailNoticesPerKind || r.s.NoticeFull(recent, now.Add(-mailDay), m.Kind, m.Recipient) {
		return false, nil
	}
	// the sealed body, checked as the worker checks it, and written anew for
	// the user's id here and the key the store keeps
	box, sealed := strings.CutPrefix(m.Body, sealedPrefix)
	if !sealed {
		return false, nil
	}
	plain, err := openBox(r.bkKey, m.UUID, box)
	var held MailContent
	if err != nil || json.Unmarshal([]byte(plain), &held) != nil || held.To != m.Recipient || held.UserID != m.UserID ||
		len(held.Subject) > maxBroughtSubject || len(held.Body) > maxBroughtBody || !closed(held.Body) {
		return false, nil
	}
	held.UserID = user
	raw, err := json.Marshal(held)
	if err != nil {
		return failed(err)
	}
	body, err := sealBox(r.newKey, m.UUID, string(raw))
	if err != nil {
		return failed(err)
	}
	m.UserID, m.NextTry, m.GiveUp = user, now, now.Add(MailGiveUp)
	if live != 0 {
		_, err = r.tx.ExecContext(ctx, `UPDATE main.mail_outbox SET state = ?, body = ?, recipient = ?, user_id = ?, tries = 0, reply_code = 0,
			held_since = NULL, next_try = ?, give_up_at = ?, updated_at = ? WHERE id = ?`,
			MailQueued, sealedPrefix+body, m.Recipient, user, formatTime(m.NextTry), formatTime(m.GiveUp), formatTime(now), live)
	} else {
		err = insertMail(ctx, r.tx, m.UUID, sealedPrefix+body, m)
	}
	if err != nil {
		return failed(err)
	}
	return true, nil
}
