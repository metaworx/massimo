// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The recipients the outbox forgets (mail.go, forgetRecipients; AP Mail
// v1.0, Block 6): no row that no longer waits keeps an address that is none
// of its user's.

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"strings"
	"testing"
	"time"
)

// mailTo queues a mail to address for the user and returns its row's id.
func mailTo(t *testing.T, s *Store, userID int64, address string) int64 {
	t.Helper()
	now := s.Now()
	if _, err := s.NewMail(context.Background(), OutboxMail{MessageID: "<a@example.org>", Kind: "notice", Recipient: address, UserID: userID,
		GiveUp: now.Add(time.Hour), NextTry: now, Created: now}, "body", now, func([]OutboxMail) error { return nil }); err != nil {
		t.Fatal(err)
	}
	var id int64
	if err := s.db.QueryRow(`SELECT max(id) FROM mail_outbox`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

// sentTo is mailTo for a mail that went out.
func sentTo(t *testing.T, s *Store, userID int64, address string) int64 {
	t.Helper()
	id := mailTo(t, s, userID, address)
	if err := s.MailDelivered(context.Background(), id, s.Now()); err != nil {
		t.Fatal(err)
	}
	return id
}

// wantRecipient checks what a row keeps of address: it, or its mark.
func wantRecipient(t *testing.T, s *Store, what string, id int64, address string, clear bool) {
	t.Helper()
	var got string
	if err := s.db.QueryRow(`SELECT recipient FROM mail_outbox WHERE id = ?`, id).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if clear && got != address || !clear && (got == address || !strings.HasPrefix(got, forgottenPrefix) || !s.SentTo(OutboxMail{Recipient: got}, address)) {
		t.Errorf("%s: the row to %s keeps %q", what, address, got)
	}
}

// annUser adds a user for the addresses' tests.
func annUser(t *testing.T, s *Store) User {
	t.Helper()
	u, err := s.AddUser(context.Background(), User{Name: "ann", Role: "viewer"}, "ann's secret", 0)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// verified makes address the user's verified one as its link does.
func verified(t *testing.T, s *Store, userID int64, address string) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.SetEmail(ctx, userID, address, s.Now(), 0); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := s.VerifyEmail(ctx, tx, MailLink{Kind: LinkVerify, UserID: userID, Address: address}, s.Now()); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

// A mail that ends after its address was removed or replaced keeps none, by
// whichever way it ends; one to an address the user still has keeps it.
func TestMailEndedForgetsAGoneRecipient(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	ann := annUser(t, s)
	verified(t, s, ann.ID, "ann@example.org")
	delivered, failed, kept := mailTo(t, s, ann.ID, "gone@example.org"), mailTo(t, s, ann.ID, "gone2@example.org"), mailTo(t, s, ann.ID, "ann@example.org")
	wantRecipient(t, s, "waiting", delivered, "gone@example.org", true)
	if err := s.MailDelivered(ctx, delivered, s.Now()); err != nil {
		t.Fatal(err)
	}
	if err := s.EndMail(ctx, failed, MailFailed, 1, 550, s.Now()); err != nil {
		t.Fatal(err)
	}
	if err := s.MailDelivered(ctx, kept, s.Now()); err != nil {
		t.Fatal(err)
	}
	wantRecipient(t, s, "delivered", delivered, "gone@example.org", false)
	wantRecipient(t, s, "failed", failed, "gone2@example.org", false)
	wantRecipient(t, s, "kept", kept, "ann@example.org", true)
}

// An address confirmed by its link, or by a provider, takes the earlier ones
// that are no longer the user's out of the outbox's rows.
func TestMailVerifyForgetsEarlierRecipients(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	ann := annUser(t, s)
	verified(t, s, ann.ID, "one@example.org")
	first := sentTo(t, s, ann.ID, "one@example.org")
	verified(t, s, ann.ID, "two@example.org") // one@ is the one before
	wantRecipient(t, s, "the one before", first, "one@example.org", true)
	second := sentTo(t, s, ann.ID, "two@example.org")
	verified(t, s, ann.ID, "three@example.org") // one@ stays, two@ goes
	wantRecipient(t, s, "a link's, the oldest", first, "one@example.org", true)
	wantRecipient(t, s, "a link's, the one between", second, "two@example.org", false)

	// removed while one@ lasts: three@ goes at once
	third := sentTo(t, s, ann.ID, "three@example.org")
	if _, err := s.SetEmail(ctx, ann.ID, "", s.Now(), 0); err != nil {
		t.Fatal(err)
	}
	wantRecipient(t, s, "removed, one between", third, "three@example.org", false)

	// another set; one@'s time over and not yet pruned: a provider verifies
	// the one that waits
	if _, err := s.SetEmail(ctx, ann.ID, "four@example.org", s.Now(), 0); err != nil {
		t.Fatal(err)
	}
	if took, err := s.ProviderEmail(ctx, ann.ID, mailIdentityOf(t, s, ann.ID), "four@example.org", s.Now().Add(emailOldLife+time.Hour)); err != nil || !took {
		t.Fatal(took, err)
	}
	wantRecipient(t, s, "a provider's", first, "one@example.org", false)
}

// The address before is forgotten in the outbox too once its time is over.
func TestMailPruneForgetsTheAddressBefore(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ann := annUser(t, s)
	verified(t, s, ann.ID, "one@example.org")
	first := sentTo(t, s, ann.ID, "one@example.org")
	verified(t, s, ann.ID, "two@example.org")
	if err := s.PruneEmailOld(context.Background(), s.Now().Add(emailOldLife+time.Hour)); err != nil {
		t.Fatal(err)
	}
	wantRecipient(t, s, "pruned", first, "one@example.org", false)
}

// A restore cancels nothing of the users it keeps, and leaves no recipient
// that is not an address of a user as restored: of one it removes, and one
// it replaces.
func TestRestoreForgetsRecipients(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	ctx := context.Background()
	bob, ok, err := b.s.User(ctx, "bob")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	verified(t, b.s, bob.ID, "before@example.org")
	dir := backupDir(t, b.s)
	later, err := b.s.AddUser(ctx, User{Name: "cleo", Role: "heater"}, "cleo's secret", 0)
	if err != nil {
		t.Fatal(err)
	}
	verified(t, b.s, later.ID, "cleo@example.org")
	removed := sentTo(t, b.s, later.ID, "cleo@example.org")
	verified(t, b.s, bob.ID, "after@example.org")
	replaced := sentTo(t, b.s, bob.ID, "after@example.org")
	if _, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir}); err != nil {
		t.Fatal(err)
	}
	wantRecipient(t, b.s, "a removed user's", removed, "cleo@example.org", false)
	wantRecipient(t, b.s, "a replaced address", replaced, "after@example.org", false)
}

// The mark of a forgotten recipient is made with a key of its own, not the
// one that seals.
func TestRecipientMarkKeyIsItsOwn(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	h := hmac.New(sha256.New, s.sealKey())
	h.Write([]byte("mail recipient\nann@example.org"))
	got := s.recipientMark("Ann@example.org")
	if got == "" || got == forgottenPrefix+hex.EncodeToString(h.Sum(nil)) || got != s.recipientMark("ann@example.org") {
		t.Errorf("the mark: %q", got)
	}
}
