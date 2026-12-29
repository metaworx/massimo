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

// An unlink removes the address its identity vouched for, unless the action
// keeps it: removed, it is the address before and the provider fills none in;
// kept, it is the user's own.
func TestMailUnlinkRemovesOrKeepsTheAddress(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	const address = "ann@example.org"
	for what, c := range map[string]struct {
		choice []AddressFate
		kept   bool
	}{"not said": {nil, false}, "remove": {[]AddressFate{AddressRemove}, false}, "keep": {[]AddressFate{AddressKeep}, true}} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			s := open(t, t.TempDir())
			ann, id := providerAddress(t, s, "ann")
			before := addressNow(t, s, ann.ID)
			waiting := mailTo(t, s, ann.ID, address)
			if err := s.NewMailLink(ctx, LinkHash("reset"), LinkReset, ann.ID, address, s.Now().Add(time.Hour), s.Now()); err != nil {
				t.Fatal(err)
			}
			if err := s.DeleteIdentity(ctx, ann.ID, id, c.choice...); err != nil {
				t.Fatal(err)
			}
			e := addressNow(t, s, ann.ID)
			var state string
			var links int
			if err := s.db.QueryRow(`SELECT state, (SELECT count(*) FROM mail_links WHERE user_id = ?) FROM mail_outbox WHERE id = ?`, ann.ID, waiting).
				Scan(&state, &links); err != nil || state != string(MailQueued) {
				t.Errorf("the waiting mail %s: %v", state, err)
			}
			// the reset link goes with the tie, kept or removed; the mail
			// that waits, which is no reset's, stays
			if c.kept {
				if e.Verified() != address || e.Identity != 0 || e.Old != "" || e.Removed || e.ReleaseDue || !e.ChangedSince().Equal(before.ChangedSince()) || links != 0 {
					t.Errorf("kept, with no new wait: %+v, %d links", e, links)
				}
				// the user's own: a later sweep leaves it
				if err := s.DropUnvouched(ctx); err != nil {
					t.Fatal(err)
				}
				if e := addressNow(t, s, ann.ID); e.Verified() != address {
					t.Errorf("after a sweep: %+v", e)
				}
				return
			}
			if e.Email != "" || e.Old != address || e.OldIdentity != 0 || e.Identity != 0 || !e.Removed || !e.ReleaseDue || !e.OldUntil.After(s.Now()) ||
				!slices.Equal(e.Receives(s.Now()), []string{address}) || links != 0 {
				t.Errorf("removed: %+v, %d links", e, links)
			}
			mailIdentityOf(t, s, ann.ID)
			if vouch(t, s, ann.ID, address, 0) {
				t.Error("filled again after the removal")
			}
		})
	}
}

// A provider that stops vouching keeps the addresses as the users' own,
// unless the action removes them; ProviderAddresses counts
// the account's.
func TestMailProviderActionKeepsOrRemovesAddresses(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	actions := map[string]func(s *Store, choice ...AddressFate) error{
		"not counting": func(s *Store, choice ...AddressFate) error {
			_, err := s.UpdateProvider(ctx, "idp", func(p *AuthProvider) error { p.EmailNotCounted = true; return nil }, 0, choice...)
			return err
		},
		"removed": func(s *Store, choice ...AddressFate) error { return s.DeleteProvider(ctx, "idp", 0, choice...) },
	}
	for name, act := range actions {
		for _, remove := range []bool{false, true} {
			t.Run(fmt.Sprint(name, ", remove ", remove), func(t *testing.T) {
				t.Parallel()
				s := open(t, t.TempDir())
				ann, _ := providerAddress(t, s, "ann")
				ben, _ := providerAddress(t, s, "ben")
				// ben's provider address is the one before, beside a new one
				verifyBy(t, s, ben.ID, "new@example.org", s.Now())
				p, _, err := s.Provider(ctx, "idp")
				if err != nil {
					t.Fatal(err)
				}
				if n, err := s.ProviderAddresses(ctx); err != nil || n[p.ID] != 1 {
					t.Fatalf("counted: %v %v", n, err)
				}
				var choice []AddressFate
				if remove {
					choice = []AddressFate{AddressRemove}
				}
				if err := act(s, choice...); err != nil {
					t.Fatal(err)
				}
				a, b := addressNow(t, s, ann.ID), addressNow(t, s, ben.ID)
				if remove {
					if a.Email != "" || a.Old != "ann@example.org" || !a.Removed || !a.ReleaseDue || a.OldIdentity != 0 {
						t.Errorf("the account's removed: %+v", a)
					}
					if b.Verified() != "new@example.org" || b.Old != "ben@example.org" || b.OldIdentity != 0 {
						t.Errorf("the one before stays: %+v", b)
					}
				} else {
					if a.Verified() != "ann@example.org" || a.Identity != 0 {
						t.Errorf("the account's kept: %+v", a)
					}
					if b.Old != "ben@example.org" || b.OldIdentity != 0 {
						t.Errorf("the one before kept: %+v", b)
					}
				}
				if n, err := s.ProviderAddresses(ctx); err != nil || n[p.ID] != 0 {
					t.Errorf("counted after: %v %v", n, err)
				}
			})
		}
	}
}

// A link makes a provider's address the user's, which the user's own set of
// it does not: it stays when the identity goes; an older address before
// stays beside it, the user's own then.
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
	if e := addressNow(t, s, ann.ID); e.Verified() != "new@example.org" || e.Old != "ann@example.org" || e.OldIdentity != 0 {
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

// An integration's identities stand at no provider and are not counted: the
// providers' list reads beside them.
func TestMailProviderAddressesBesideAnIntegration(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	integrationOnly(t, s)
	ann, _ := providerAddress(t, s, "ann")
	p, _, err := s.Provider(t.Context(), "idp")
	if err != nil {
		t.Fatal(err)
	}
	if n, err := s.ProviderAddresses(t.Context()); err != nil || n[p.ID] != 1 {
		t.Errorf("counted beside %s: %v %v", ann.Name, n, err)
	}
}

// A sign-in with a one-time code that links another account at the provider
// takes the address the replaced identity vouched for, as a link of the
// user's own does.
func TestMailCodeSignInReplacingAnIdentityRemovesItsAddress(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	ann, _ := providerAddress(t, s, "ann")
	p, ok, err := s.Provider(ctx, "idp")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	_, c, err := s.GivePasswordCode(ctx, ann.ID, FromBox)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := finish(t, s, CodeSignIn{UserID: ann.ID, Code: c.UUID, Identity: &IdentityLink{ProviderID: p.ID, Subject: "another"}}); err != nil {
		t.Fatal(err)
	}
	if e := addressNow(t, s, ann.ID); e.Email != "" || e.Old != "ann@example.org" || !e.Removed || e.Identity != 0 || e.OldIdentity != 0 {
		t.Errorf("after the link: %+v", e)
	}
}
