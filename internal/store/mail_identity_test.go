// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// An address a provider verified goes with the identity it came through
// (user_email_identity.go; AP Mail v1.0, Block 6).

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"
)

// mailIdentityOf is the user's identity at the provider "idp", both made where
// missing.
func mailIdentityOf(t *testing.T, s *Store, userID int64) int64 {
	t.Helper()
	ctx := context.Background()
	all, err := s.Identities(ctx, userID)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) > 0 {
		return all[0].ID
	}
	if _, ok, err := s.Provider(ctx, "idp"); err != nil {
		t.Fatal(err)
	} else if !ok {
		if _, err := s.AddProvider(ctx, AuthProvider{Key: "idp", Issuer: "https://idp.example.org", ClientID: "massimo", ClientSecret: "s3cret", Enabled: true}, 0); err != nil {
			t.Fatal(err)
		}
	}
	i, err := s.AddSubjectIdentity(ctx, userID, "idp", fmt.Sprint("sub-", userID), 0)
	if err != nil {
		t.Fatal(err)
	}
	return i.ID
}

// providerAddress is a user whose address the provider filled.
func providerAddress(t *testing.T, s *Store, name string) (User, int64) {
	t.Helper()
	u := emailUser(t, s, name)
	id := mailIdentityOf(t, s, u.ID)
	if !vouch(t, s, u.ID, name+"@example.org", 0) {
		t.Fatal("not filled")
	}
	if e := addressNow(t, s, u.ID); e.Identity != id || e.ChangedSince().IsZero() {
		t.Fatalf("filled, with its identity and its time: %+v", e)
	}
	return u, id
}

func TestMailProviderAddressGoesWithItsIdentity(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	switchProvider := func(counts bool) {
		t.Helper()
		if _, err := s.UpdateProvider(ctx, "idp", func(p *AuthProvider) error { p.EmailNotCounted = !counts; return nil }, 0); err != nil {
			t.Fatal(err)
		}
	}
	gone := func(what string, userID int64) {
		t.Helper()
		e := addressNow(t, s, userID)
		if e.Email != "" || e.Old != "" || e.Removed || e.Identity != 0 || e.ChangedSince().IsZero() {
			t.Errorf("%s: %+v", what, e)
		}
	}

	ann, id := providerAddress(t, s, "ann")
	sent := sentTo(t, s, ann.ID, "ann@example.org")
	waiting := mailTo(t, s, ann.ID, "ann@example.org")
	if err := s.NewMailLink(ctx, LinkHash("reset"), LinkReset, ann.ID, "ann@example.org", s.Now().Add(time.Hour), s.Now()); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteIdentity(ctx, ann.ID, id); err != nil {
		t.Fatal(err)
	}
	gone("unlinked", ann.ID)
	wantRecipient(t, s, "unlinked, sent", sent, "ann@example.org", false)
	wantRecipient(t, s, "unlinked, waiting", waiting, "ann@example.org", false)
	var state string
	var links int
	if err := s.db.QueryRow(`SELECT state, (SELECT count(*) FROM mail_links WHERE user_id = ?) FROM mail_outbox WHERE id = ?`, ann.ID, waiting).
		Scan(&state, &links); err != nil || state != string(MailCancelled) || links != 0 {
		t.Errorf("the waiting mail %s and %d links: %v", state, links, err)
	}
	if ok, err := s.ProviderEmail(ctx, ann.ID, id, "ann@example.org", s.Now()); err != nil || ok {
		t.Errorf("an unlinked identity vouches: %v %v", ok, err)
	}
	// no mark: another link fills it again
	mailIdentityOf(t, s, ann.ID)
	if !vouch(t, s, ann.ID, "ann@example.org", 0) {
		t.Error("not filled again after the unlink")
	}

	ben, _ := providerAddress(t, s, "ben")
	switchProvider(false)
	gone("switched off", ben.ID)
	gone("switched off", ann.ID)
	if vouch(t, s, ben.ID, "ben@example.org", 0) {
		t.Error("vouched for with the switch off")
	}
	switchProvider(true)

	cora, _ := providerAddress(t, s, "cora")
	if err := s.DeleteProvider(ctx, "idp", 0); err != nil {
		t.Fatal(err)
	}
	gone("the provider removed", cora.ID)
}

// A link makes a provider's address the user's, which the user's own set of
// it does not: it stays when the identity goes; an older address before
// stays beside one that goes.
func TestMailAddressOfTheUsersOwnStays(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	later := s.Now()

	ann, id := providerAddress(t, s, "ann")
	verifyBy(t, s, ann.ID, "new@example.org", later)
	if err := s.DeleteIdentity(ctx, ann.ID, id); err != nil {
		t.Fatal(err)
	}
	if e := addressNow(t, s, ann.ID); e.Verified() != "new@example.org" || e.Old != "" {
		t.Errorf("confirmed by a link: %+v", e)
	}

	ben, id := providerAddress(t, s, "ben")
	if _, err := s.SetEmail(ctx, ben.ID, "ben@example.org", later, 0); err != nil {
		t.Fatal(err)
	}
	if e := addressNow(t, s, ben.ID); e.Identity != id {
		t.Errorf("set again by a manager: %+v", e)
	}
	// what waits dropped, the address stays the provider's, and the link of
	// the wait is void
	if _, err := s.SetEmail(ctx, ben.ID, "ben@example.org", later, ben.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.NewMailLink(ctx, LinkHash("ben's"), LinkVerify, ben.ID, "ben@example.org", later.Add(time.Hour), later); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DropPendingEmail(ctx, ben.ID, "ben@example.org", later, ben.ID, nil); err != nil {
		t.Fatal(err)
	}
	var links int
	if err := s.db.QueryRowContext(ctx, `SELECT count(*) FROM mail_links WHERE user_id = ?`, ben.ID).Scan(&links); err != nil || links != 0 {
		t.Errorf("links after the drop: %d %v", links, err)
	}
	if e := addressNow(t, s, ben.ID); e.Verified() != "ben@example.org" || e.Pending != "" || e.Identity != id || e.Removed {
		t.Errorf("dropped: %+v", e)
	}

	// set again by the user: it waits for its link, and
	// a sign-in at the provider does not take that wait away
	if _, err := s.SetEmail(ctx, ben.ID, "ben@example.org", later, ben.ID); err != nil {
		t.Fatal(err)
	}
	if vouch(t, s, ben.ID, "ben@example.org", 0) {
		t.Error("the provider confirmed what waits for its link")
	}
	if e := addressNow(t, s, ben.ID); e.Verified() != "ben@example.org" || e.Pending != "ben@example.org" || e.Identity != id {
		t.Errorf("set again by the user: %+v", e)
	}
	if err := s.DeleteIdentity(ctx, ben.ID, id); err != nil {
		t.Fatal(err)
	}
	if e := addressNow(t, s, ben.ID); e.InEffect(later) != "" || e.Pending != "ben@example.org" {
		t.Errorf("unlinked before the link: %+v", e)
	}

	dan, id := providerAddress(t, s, "dan")
	verifyBy(t, s, dan.ID, "dan@example.org", later)
	if err := s.DeleteIdentity(ctx, dan.ID, id); err != nil {
		t.Fatal(err)
	}
	if e := addressNow(t, s, dan.ID); e.Verified() != "dan@example.org" || e.Identity != 0 || e.Pending != "" {
		t.Errorf("unlinked after the link: %+v", e)
	}

	// v, then a provider's verification of the one set after it
	cora := emailUser(t, s, "cora")
	id = mailIdentityOf(t, s, cora.ID)
	verifyBy(t, s, cora.ID, "v@example.org", later)
	if _, err := s.SetEmail(ctx, cora.ID, "a@example.org", later, cora.ID); err != nil {
		t.Fatal(err)
	}
	if !vouch(t, s, cora.ID, "a@example.org", 0) {
		t.Fatal("not vouched for")
	}
	if _, err := s.SetEmail(ctx, cora.ID, "w@example.org", later, cora.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteIdentity(ctx, cora.ID, id); err != nil {
		t.Fatal(err)
	}
	e := addressNow(t, s, cora.ID)
	if e.Email != "" || e.Old != "v@example.org" || e.InEffect(s.Now()) != "" || !slices.Equal(e.Receives(s.Now()), []string{"v@example.org"}) || e.Pending != "w@example.org" || e.Removed {
		t.Errorf("an older one before: %+v", e)
	}
}
