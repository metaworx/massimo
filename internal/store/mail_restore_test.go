// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"testing"
	"time"
)

// A restore that removes or disables a user cancels its waiting mails and
// erases their bodies, before their user_id would be cleared and the mail
// still sent; the others' wait on, the outbox never restored.
func TestRestoreCancelsMailOfGoneUsers(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	ctx := context.Background()
	dir := backupDir(t, b.s)
	later, err := b.s.AddUser(ctx, User{Name: "cleo", Role: "heater"}, "cleo's secret", 0)
	if err != nil {
		t.Fatal(err)
	}
	bob, ok, err := b.s.User(ctx, "bob")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	now := b.s.Now()
	for _, user := range []int64{later.ID, bob.ID} {
		if _, err := b.s.NewMail(ctx, OutboxMail{MessageID: "<a@example.org>", Kind: "test", Recipient: "user@example.org", UserID: user,
			GiveUp: now.Add(time.Hour), NextTry: now, Created: now}, "body", now, func([]OutboxMail) error { return nil }); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir}); err != nil {
		t.Fatal(err)
	}
	mails, err := b.s.OutboxMails(ctx)
	if err != nil || len(mails) != 2 {
		t.Fatal(mails, err)
	}
	if mails[0].State != MailCancelled || mails[0].Body != "" {
		t.Errorf("the removed user's mail: %+v", mails[0])
	}
	if mails[1].State != MailQueued || mails[1].Body == "" || mails[1].UserID != bob.ID {
		t.Errorf("the kept user's mail: %+v", mails[1])
	}
}
