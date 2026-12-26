// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"testing"
	"time"
)

// An address a provider's identity verified, where that identity does not
// come with the restore, is not kept as the user's own.
func TestRestoreDropsAnAddressWhoseIdentityDidNotCome(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newRestoreBox(t)
	bob, ok, err := b.s.User(ctx, "bob")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if took, err := b.s.ProviderEmail(ctx, bob.ID, mailIdentityOf(t, b.s, bob.ID), "bob@example.org", b.s.Now()); err != nil || !took {
		t.Fatal(took, err)
	}
	if _, err := b.s.db.Exec(`DELETE FROM user_identities WHERE effective_user_id = ?`, bob.ID); err != nil {
		t.Fatal(err)
	}
	dir := backupDir(t, b.s)
	restoreScopes(t, b.s, dir, false, ScopeUsers)
	e, _, err := b.s.UserEmail(ctx, bob.ID)
	if err != nil {
		t.Fatal(err)
	}
	if e.Verified() != "" {
		t.Errorf("kept %+v", e)
	}
}

// A new key takes every password, and with them every reset link.
func TestNewKeyDropsResetLinks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	k := makeKeyed(t)
	s := openFresh(t, k.dir)
	now := s.Now()
	err := s.NewMailLink(ctx, LinkHash("reset"), LinkReset, k.olga.ID, "olga@example.org", now.Add(time.Hour), now)
	s.Close()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := newKeyAt(t, k.dir, ""); err != nil {
		t.Fatal(err)
	}
	s = openFresh(t, k.dir)
	defer s.Close()
	var links int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM mail_links`).Scan(&links); err != nil {
		t.Fatal(err)
	}
	if links != 0 {
		t.Errorf("%d links", links)
	}
}

// Removing an untied address cancels what waits for it, also where an older
// address before keeps its place and the one removed goes at once.
func TestUntieCancelsMailToTheAddressRemoved(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b, bob := resetBox(t)
	if _, err := b.s.db.Exec(`UPDATE users SET email_identity = ?, email_old = 'older@example.org', email_old_until = ? WHERE id = ?`,
		mailIdentityOf(t, b.s, bob.ID), formatTime(b.s.Now().Add(24*time.Hour)), bob.ID); err != nil {
		t.Fatal(err)
	}
	now := b.s.Now()
	if _, err := b.s.NewMail(ctx, OutboxMail{MessageID: "<n@example.org>", Kind: "notice", Class: MailNotice, Recipient: "bob@example.org", UserID: bob.ID,
		GiveUp: now.Add(time.Hour), NextTry: now, Created: now}, "body", now.Add(-24*time.Hour), func([]OutboxMail) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := untie(b.s, bob, AddressRemove); err != nil {
		t.Fatal(err)
	}
	rows, err := b.s.OutboxMails(ctx)
	if err != nil || len(rows) != 1 || rows[0].State != MailCancelled {
		t.Errorf("%+v %v", rows, err)
	}
}
