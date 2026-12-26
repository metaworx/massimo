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
// A notice comes over where it is younger than MailMaxAge, its user is
// brought by the restore and is neither removed nor disabled after it, the
// user holds the address it goes to after it (UserEmail.Holds), no live row
// is the same mail (by its uuid: one sent, cancelled or still waiting is not
// queued again), and the bounds of the notices leave room, as for any other
// notice. It is written as a new try of the same mail, with its Message-ID
// and its age, sealed with the key the store keeps after the restore. A
// restricted restore brings no user (restore_accounts.go), and so no mail.

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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
	brought := 0
	for _, m := range waiting {
		ok, err := r.bringNotice(ctx, m)
		if err != nil {
			return err
		}
		if ok {
			brought++
		}
	}
	if brought > 0 && !r.sel.DryRun {
		r.s.log.Info("store: restore: the backup's waiting security notices are queued", "count", brought)
	}
	return nil
}

// bringNotice queues the backup's row m, where it may still go.
func (r *restorer) bringNotice(ctx context.Context, m OutboxMail) (bool, error) {
	failed := func(err error) (bool, error) { return false, fmt.Errorf("store: restore: a waiting notice: %w", err) }
	now := r.s.now()
	var user int64
	err := r.tx.QueryRowContext(ctx, `SELECT u.id FROM temp.restore_map p JOIN main.users u ON u.id = p.new
		WHERE p.tbl = 'users' AND p.old = ? AND p.mine = 1 AND u.deleted_at IS NULL AND u.disabled = 0`, m.UserID).Scan(&user)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return false, nil
	case err != nil:
		return failed(err)
	}
	same, err := r.count(ctx, `SELECT count(*) FROM main.mail_outbox WHERE uuid = ?`, m.UUID)
	if err != nil || same > 0 {
		return false, err
	}
	e, err := emailOf(ctx, r.tx, user)
	switch {
	case errors.Is(err, ErrNoUser) || errors.Is(err, ErrIntegrationUser):
		return false, nil
	case err != nil:
		return failed(err)
	case !e.Holds(m.Recipient, now):
		return false, nil
	}
	recent, err := r.s.recentMail(ctx, r.tx, now.Add(-mailDay))
	if err != nil {
		return failed(err)
	}
	waiting, toRecipient, ofKind := 0, 0, 0
	for _, o := range recent {
		if o.Class != MailNotice {
			continue
		}
		if o.State == MailQueued || o.State == MailSending {
			waiting++
		}
		if o.State != MailCancelled && o.Created.After(now.Add(-mailDay)) && r.s.SentTo(o, m.Recipient) {
			toRecipient++
			if o.Kind == m.Kind && o.UserID == user {
				ofKind++
			}
		}
	}
	if waiting >= 2*MailNoticesPerDay || toRecipient >= MailNoticesPerRecipient || ofKind >= MailNoticesPerKind {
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
	if err != nil || json.Unmarshal([]byte(plain), &held) != nil || held.To != m.Recipient || held.UserID != m.UserID {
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
	if err := insertMail(ctx, r.tx, m.UUID, sealedPrefix+body, m); err != nil {
		return failed(err)
	}
	return true, nil
}
