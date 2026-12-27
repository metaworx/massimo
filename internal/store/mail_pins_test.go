// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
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

// An address kept when its provider goes was proved by no mailed link: it
// stands as confirmed from the keeping, its change time and release as they
// were, and a restore brings it back as stored.
func TestKeptAddressWaitsAnew(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b, bob := resetBox(t)
	then := b.s.Now().Add(-48 * time.Hour)
	identity := mailIdentityOf(t, b.s, bob.ID)
	if _, err := b.s.db.Exec(`UPDATE users SET email_identity = ?, email_verified_at = ?, email_changed_at = ? WHERE id = ?`,
		identity, formatTime(then), formatTime(then), bob.ID); err != nil {
		t.Fatal(err)
	}
	before := b.s.Now()
	if err := b.s.DeleteIdentity(ctx, bob.ID, identity, AddressKeep); err != nil {
		t.Fatal(err)
	}
	kept, _, err := b.s.UserEmail(ctx, bob.ID)
	if err != nil {
		t.Fatal(err)
	}
	if kept.SettledAt().Before(before.Truncate(time.Second)) || !kept.ChangedAt.Equal(parseTime(sql.NullString{String: formatTime(then), Valid: true})) || kept.ReleaseDue || kept.Identity != 0 {
		t.Errorf("kept %+v", kept)
	}
	restoreScopes(t, b.s, backupDir(t, b.s), false, ScopeUsers)
	got, _, err := b.s.UserEmail(ctx, bob.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.VerifiedAt.Equal(kept.VerifiedAt) || !got.ChangedAt.Equal(kept.ChangedAt) {
		t.Errorf("restored %+v, kept %+v", got, kept)
	}
}

// A change of the account's address takes the release link mailed before it.
// Its callers delete links of their own besides, so moved is asked alone.
func TestMovedDropsTheReleaseLinkBefore(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b, bob := resetBox(t)
	if err := b.s.NewMailLink(ctx, "release-before", LinkRelease, bob.ID, "old@example.org", b.s.Now().Add(time.Hour), b.s.Now()); err != nil {
		t.Fatal(err)
	}
	tx, err := b.s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := b.s.moved(ctx, tx, bob.ID, &UserEmail{}, b.s.Now()); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if n := releaseLinks(t, b.s); n != 0 {
		t.Errorf("%d release links", n)
	}
}
