// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// A user's addresses (user_email.go; AP Mail v1.0, Block 6): what makes one
// the verified one, what a change and a removal keep, and what a restore
// brings back.

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"
	"time"
)

var emailStart = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

// emailUser adds a viewer of name.
func emailUser(t *testing.T, s *Store, name string) User {
	t.Helper()
	u, err := s.AddUser(context.Background(), User{Name: name, Role: "viewer"}, name+"'s secret", 0)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// emailNow reads the addresses of a user.
func emailNow(t *testing.T, s *Store, id int64) UserEmail {
	t.Helper()
	e, ok, err := s.UserEmail(context.Background(), id)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	return e
}

// verifyBy sets address for the user and redeems a verification link of it
// at now, as the server's redeem does.
func verifyBy(t *testing.T, s *Store, id int64, address string, now time.Time) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.SetEmail(ctx, id, address, now, id); err != nil {
		t.Fatal(err)
	}
	hash := LinkHash("verify " + address + t.Name())
	if err := s.NewMailLink(ctx, hash, LinkVerify, id, address, now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := s.RedeemMailLink(ctx, hash, LinkVerify, now, func(tx *sql.Tx, l MailLink) error {
		return s.VerifyEmail(ctx, tx, l, now)
	}); err != nil || !ok {
		t.Fatal(ok, err)
	}
}

// An address set waits; the verified one stays the account's until the link of
// the new one is redeemed, then is the address before for seven days.
func TestEmailSetVerifyChange(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	ann := emailUser(t, s, "ann")
	now := emailStart
	e, err := s.SetEmail(ctx, ann.ID, "  Ann@Example.org ", now, ann.ID)
	if err != nil || e.Pending != "ann@example.org" || e.Email != "" || e.Verified() != "" || e.InEffect(now) != "" {
		t.Fatalf("set: %+v %v", e, err)
	}
	if e.Receiving("ann@example.org", now) {
		t.Error("a pending address counts as verified")
	}
	verifyBy(t, s, ann.ID, "ann@example.org", now)
	e = emailNow(t, s, ann.ID)
	if e.Verified() != "ann@example.org" || e.Pending != "" || !e.VerifiedAt.Equal(now) || e.Old != "" || !e.ChangedSince().Equal(now) {
		t.Fatalf("verified: %+v", e)
	}
	if !e.Owns("ANN@example.org") {
		t.Error("the verified address is not held, compared without case")
	}

	// a new one waits: the verified one stays
	later := now.Add(time.Hour)
	if e, err = s.SetEmail(ctx, ann.ID, "new@example.org", later, ann.ID); err != nil || e.Verified() != "ann@example.org" || e.Pending != "new@example.org" {
		t.Fatalf("changed: %+v %v", e, err)
	}
	if got := e.Receives(later); !slices.Equal(got, []string{"ann@example.org"}) {
		t.Errorf("notices go to %v", got)
	}
	verifyBy(t, s, ann.ID, "new@example.org", later)
	e = emailNow(t, s, ann.ID)
	if e.Owns("ann@example.org") || !e.Receiving("ann@example.org", later) {
		t.Errorf("the address before is the account's, or gets no notice: %+v", e)
	}
	if e.Verified() != "new@example.org" || e.Old != "ann@example.org" || !e.OldUntil.Equal(later.Add(7*24*time.Hour)) || !e.ChangedSince().Equal(later) {
		t.Fatalf("the new one verified: %+v", e)
	}
	if got := e.Receives(later.Add(6 * 24 * time.Hour)); !slices.Equal(got, []string{"new@example.org", "ann@example.org"}) {
		t.Errorf("within seven days notices go to %v", got)
	}
	after := later.Add(7 * 24 * time.Hour)
	if got := e.Receives(after); !slices.Equal(got, []string{"new@example.org"}) || e.Receiving("ann@example.org", after) || !e.ChangedSince().Equal(later) {
		t.Errorf("after seven days notices go to %v", got)
	}
	if err := s.PruneEmailOld(ctx, after); err != nil {
		t.Fatal(err)
	}
	if e = emailNow(t, s, ann.ID); e.Old != "" || !e.OldUntil.IsZero() || e.Verified() != "new@example.org" {
		t.Errorf("pruned: %+v", e)
	}

	// the verified address set again leaves nothing waiting
	if _, err := s.SetEmail(ctx, ann.ID, "other@example.org", after, ann.ID); err != nil {
		t.Fatal(err)
	}
	if e, err = s.SetEmail(ctx, ann.ID, "NEW@example.org", after, ann.ID); err != nil || e.Pending != "" || e.Verified() != "new@example.org" {
		t.Errorf("the verified one set again: %+v %v", e, err)
	}
}

// A removal takes the pending address at once and keeps the verified one as
// the address before, for seven days: notices go to it, and the account has
// no address.
func TestEmailRemove(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	ann := emailUser(t, s, "ann")
	now := emailStart
	if _, err := s.SetEmail(ctx, ann.ID, "ann@example.org", now, ann.ID); err != nil {
		t.Fatal(err)
	}
	if e, err := s.SetEmail(ctx, ann.ID, "", now, ann.ID); err != nil || e != (UserEmail{Removed: true}) {
		t.Fatalf("a pending one removed: %+v %v", e, err)
	}
	verifyBy(t, s, ann.ID, "ann@example.org", now)
	if _, err := s.SetEmail(ctx, ann.ID, "next@example.org", now, ann.ID); err != nil {
		t.Fatal(err)
	}
	linkOf(t, s, LinkReset, ann.ID)
	e, err := s.SetEmail(ctx, ann.ID, "", now, ann.ID)
	if err != nil || e.Email != "" || e.Pending != "" || e.Old != "ann@example.org" || e.InEffect(now) != "" || e.Owns("ann@example.org") {
		t.Fatalf("removed: %+v %v", e, err)
	}
	if got := linkKindsOf(t, s, ann.ID); got != "" {
		t.Errorf("links left after the removal: %s", got)
	}
	week := now.Add(7 * 24 * time.Hour)
	if !slices.Equal(e.Receives(week.Add(-time.Second)), []string{"ann@example.org"}) || e.InEffect(week.Add(-time.Second)) != "" || len(e.Receives(week)) != 0 {
		t.Errorf("the seven days: %+v", e)
	}
}

// Setting and removing drop the verification link of the address before and
// cancel its mail that waits, in the same transaction; a reset link, mailed
// to the account's address, stays while that stays.
func TestEmailChangeDropsVerifyLinks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	ann := emailUser(t, s, "ann")
	now := emailStart
	verifyBy(t, s, ann.ID, "ann@example.org", now)
	if _, err := s.SetEmail(ctx, ann.ID, "one@example.org", now, ann.ID); err != nil {
		t.Fatal(err)
	}
	first := LinkHash("first")
	if err := s.NewMailLink(ctx, first, LinkVerify, ann.ID, "one@example.org", now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	linkOf(t, s, LinkReset, ann.ID)
	if _, err := s.NewMail(ctx, OutboxMail{MessageID: "<v@example.org>", Kind: LinkVerify, Recipient: "one@example.org", UserID: ann.ID,
		GiveUp: now.Add(time.Hour), NextTry: now, Created: now}, "body", now, func([]OutboxMail) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetEmail(ctx, ann.ID, "two@example.org", now, ann.ID); err != nil {
		t.Fatal(err)
	}
	if got := linkKindsOf(t, s, ann.ID); got != "reset" {
		t.Errorf("links after a new pending address: %q", got)
	}
	mails, err := s.OutboxMails(ctx)
	if err != nil || len(mails) != 1 || mails[0].State != MailCancelled || mails[0].Body != "" {
		t.Errorf("the mail of the address before: %+v %v", mails, err)
	}
	// the old link's address is no longer the one that waits
	if err := s.NewMailLink(ctx, first, LinkVerify, ann.ID, "one@example.org", now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	_, ok, err := s.RedeemMailLink(ctx, first, LinkVerify, now, func(tx *sql.Tx, l MailLink) error { return s.VerifyEmail(ctx, tx, l, now) })
	if ok || !errors.Is(err, ErrEmailChanged) {
		t.Errorf("a link of another address: %v %v", ok, err)
	}
	if e := emailNow(t, s, ann.ID); e.Verified() != "ann@example.org" || e.Pending != "two@example.org" {
		t.Errorf("after the refused link: %+v", e)
	}
	// the refused redeem kept the link, which a verification then drops with every other
	verifyBy(t, s, ann.ID, "two@example.org", now)
	if got := linkKindsOf(t, s, ann.ID); got != "" {
		t.Errorf("links after the verification: %q", got)
	}
}

// Only a verification link verifies: one of another kind does not, and an
// address is refused that is none; an integration's user has no address.
func TestEmailRefusals(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	ann := emailUser(t, s, "ann")
	now := emailStart
	if _, err := s.SetEmail(ctx, ann.ID, "no address", now, 0); !errors.Is(err, ErrBadEmail) {
		t.Errorf("a bad address: %v", err)
	}
	if _, err := s.SetEmail(ctx, ann.ID+100, "a@example.org", now, 0); !errors.Is(err, ErrNoUser) {
		t.Errorf("no user: %v", err)
	}
	if _, err := s.SetEmail(ctx, ann.ID, "ann@example.org", now, 0); err != nil {
		t.Fatal(err)
	}
	hash := LinkHash("reset")
	if err := s.NewMailLink(ctx, hash, LinkReset, ann.ID, "ann@example.org", now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.RedeemMailLink(ctx, hash, LinkReset, now, func(tx *sql.Tx, l MailLink) error { return s.VerifyEmail(ctx, tx, l, now) }); err == nil {
		t.Error("a reset link verifies an address")
	}
	if e := emailNow(t, s, ann.ID); e.Verified() != "" {
		t.Errorf("verified by a reset link: %+v", e)
	}
	if err := s.DeleteUser(ctx, "ann", 0); err != nil {
		t.Fatal(err)
	}
	var left string
	if err := s.db.QueryRow(`SELECT email || email_pending || email_old FROM users WHERE id = ?`, ann.ID).Scan(&left); err != nil || left != "" {
		t.Errorf("a removed user keeps %q %v", left, err)
	}
	if _, ok, err := s.UserEmail(ctx, ann.ID); ok || err != nil {
		t.Errorf("a removed user's address: %v %v", ok, err)
	}
}

// A provider's address fills an empty one and verifies the same one that
// waits; it never replaces an address the user set.
func TestProviderEmail(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	now := emailStart
	for _, c := range []struct {
		name, verified, pending, provider string
		takes                             bool
		want                              string
	}{
		{"empty", "", "", "Empty@Example.org", true, "empty@example.org"},
		{"same", "", "same@example.org", "same@example.org", true, "same@example.org"},
		{"other", "", "other@example.org", "mine@example.org", false, ""},
		{"set", "set@example.org", "", "mine@example.org", false, "set@example.org"},
		{"moves", "old@example.org", "moves@example.org", "moves@example.org", true, "moves@example.org"},
		{"bad", "", "", "no address", false, ""},
	} {
		u := emailUser(t, s, c.name)
		if c.verified != "" {
			verifyBy(t, s, u.ID, c.verified, now)
		}
		if c.pending != "" {
			if _, err := s.SetEmail(ctx, u.ID, c.pending, now, u.ID); err != nil {
				t.Fatal(err)
			}
		}
		took, err := s.ProviderEmail(ctx, u.ID, mailIdentityOf(t, s, u.ID), c.provider, now)
		if err != nil || took != c.takes {
			t.Errorf("%s: took %v %v, want %v", c.name, took, err, c.takes)
		}
		e := emailNow(t, s, u.ID)
		if e.Verified() != c.want || c.takes && e.Pending != "" || !c.takes && e.Pending != c.pending {
			t.Errorf("%s: %+v", c.name, e)
		}
		if c.name == "moves" && e.Old != "old@example.org" {
			t.Errorf("moves: the address before is %q", e.Old)
		}
	}
	emails, err := s.UserEmails(ctx)
	if err != nil || len(emails) != 5 {
		t.Errorf("the addresses of all: %d %v", len(emails), err)
	}
}

// A restore of users and sign-in brings the addresses back as the backup
// held them, and no link: a pending address is there to be mailed again.
func TestRestoreBringsTheAddressBack(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	ctx := context.Background()
	bob, ok, err := b.s.User(ctx, "bob")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	now := b.s.Now()
	verifyBy(t, b.s, bob.ID, "bob@example.org", now)
	if _, err := b.s.SetEmail(ctx, bob.ID, "next@example.org", now, bob.ID); err != nil {
		t.Fatal(err)
	}
	linkOf(t, b.s, LinkVerify, bob.ID)
	dir := backupDir(t, b.s)
	if _, err := b.s.SetEmail(ctx, bob.ID, "", now, bob.ID); err != nil {
		t.Fatal(err)
	}
	linkOf(t, b.s, LinkVerify, bob.ID)
	if _, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir}); err != nil {
		t.Fatal(err)
	}
	bob, ok, err = b.s.User(ctx, "bob")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if e := emailNow(t, b.s, bob.ID); e.Verified() != "bob@example.org" || e.Pending != "next@example.org" {
		t.Errorf("restored: %+v", e)
	}
	if got := linkKindsOf(t, b.s, bob.ID); got != "" {
		t.Errorf("links after the restore: %q", got)
	}
}
