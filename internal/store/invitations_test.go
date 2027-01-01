// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"errors"
	"testing"
	"time"
)

// inviteStore is a store at a clock the test moves, with the apartment a1.
func inviteStore(t *testing.T) (*Store, *time.Time) {
	t.Helper()
	now := time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC)
	s := open(t, t.TempDir())
	s.now = func() time.Time { return now }
	if _, err := s.AddApartment(t.Context(), Apartment{Key: "a1", Name: "Flat", TimeZone: "UTC"}, 0); err != nil {
		t.Fatal(err)
	}
	return s, &now
}

func guestInvitation(name string, life time.Duration, stays ...InviteStay) Invitation {
	return Invitation{User: User{Name: name, Role: RoleGuest}, Life: life, Stays: stays}
}

// A code has its own life, 7 days where none is asked, and ends with its
// account where that is sooner.
func TestSetupCodeLife(t *testing.T) {
	t.Parallel()
	s, now := inviteStore(t)
	ctx := t.Context()
	long, err := s.Invite(ctx, guestInvitation("anna", SetupCodeMaxLife, InviteStay{Apartment: "a1"}))
	if err != nil {
		t.Fatal(err)
	}
	*now = now.Add(8 * 24 * time.Hour)
	if !passes(t, s, long.User.ID, long.Code) {
		t.Error("a code of 30 days fails after 8")
	}
	_, c, err := s.MakeSetupCode(ctx, long.User.ID, SetupCodeUse{})
	if err != nil || !c.ExpiresAt.Equal(now.Add(SetupCodeLife)) || !c.ReplacesPassword {
		t.Errorf("a new code takes no life of the old one: %+v %v", c, err)
	}
	short := guestInvitation("bea", time.Hour, InviteStay{Apartment: "a1"})
	short.User.ExpiresAt = now.Add(10 * time.Minute)
	got, err := s.Invite(ctx, short)
	if err != nil || !got.Setup.ExpiresAt.Equal(short.User.ExpiresAt) {
		t.Errorf("cut at the account's end: %v %v", got.Setup.ExpiresAt, err)
	}
}

// An invitation is all or nothing, takes a stay the user has for that stay,
// and judges the row it writes.
func TestInviteInOneTransaction(t *testing.T) {
	t.Parallel()
	s, now := inviteStore(t)
	ctx := t.Context()
	day := func(d int) string { return now.AddDate(0, 0, d).Format(LocalLayout) }
	stay := InviteStay{Apartment: "a1", StartsLocal: day(1), EndsLocal: day(3)}
	over := InviteStay{Apartment: "a1", StartsLocal: day(2), EndsLocal: day(4)}

	_, err := s.Invite(ctx, guestInvitation("anna", 0, stay, over))
	var entry *InviteError
	if !errors.As(err, &entry) || entry.Index != 1 || entry.Apartment != "a1" || !errors.Is(err, ErrStayOverlap) {
		t.Fatalf("an overlap: %v", err)
	}
	if _, ok, _ := s.User(ctx, "anna"); ok {
		t.Fatal("the user stayed")
	}
	dry := guestInvitation("anna", 0, stay)
	dry.DryRun = true
	if got, err := s.Invite(ctx, dry); err != nil || got.State != InviteMade || got.Code != "" {
		t.Fatalf("a dry run: %+v %v", got, err)
	}
	if _, ok, _ := s.User(ctx, "anna"); ok {
		t.Fatal("a dry run wrote")
	}
	made, err := s.Invite(ctx, guestInvitation("anna", 0, stay, stay))
	if err != nil || len(made.Stays) != 2 || made.Stays[0].ID != made.Stays[1].ID {
		t.Fatalf("made: %+v %v", made.Stays, err)
	}

	again := Invitation{Expect: &made.User, Stays: []InviteStay{stay, {Apartment: "a1", StartsLocal: day(9), EndsLocal: day(10), Had: true}}}
	if _, err := s.Invite(ctx, again); !errors.Is(err, ErrStayGone) {
		t.Errorf("a stay that is none: %v", err)
	}
	if !passes(t, s, made.User.ID, made.Code) {
		t.Error("a refused invitation replaced the code")
	}
	// the user signed in since it was judged: no new code
	if err := s.NoteLogin(ctx, made.User.ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.Invite(ctx, Invitation{Expect: &made.User, Stays: []InviteStay{stay}})
	if err != nil || got.State != InviteExisting || got.Code != "" {
		t.Errorf("signed in meanwhile: %+v %v", got, err)
	}
	// its role changed since it was judged
	if _, err := s.UpdateUser(ctx, "anna", func(u *User) error { u.Role = RoleViewer; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Invite(ctx, Invitation{Expect: &made.User, Stays: []InviteStay{stay}}); !errors.Is(err, ErrUserExists) {
		t.Errorf("another row than judged: %v", err)
	}
	viewer, _, err := s.User(ctx, "anna")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Invite(ctx, Invitation{Expect: &viewer, Stays: []InviteStay{stay}}); !errors.Is(err, ErrNotGuest) {
		t.Errorf("no guest: %v", err)
	}
}

// A guest that stays with codes has a session and nothing else until its
// last_login_at is written: it signs in already, ended session or not.
func TestInviteAfterSignIn(t *testing.T) {
	t.Parallel()
	s, _ := inviteStore(t)
	ctx := t.Context()
	stay := InviteStay{Apartment: "a1"}
	made, err := s.Invite(ctx, guestInvitation("anna", 0, stay))
	if err != nil {
		t.Fatal(err)
	}
	in, err := finish(t, s, CodeSignIn{UserID: made.User.ID, Code: made.Setup.UUID, KeepCodes: true})
	if err != nil || in.Code == "" {
		t.Fatalf("the sign-in: %v", err)
	}
	after := func(what string) {
		t.Helper()
		got, err := s.Invite(ctx, Invitation{Expect: &made.User, Stays: []InviteStay{stay}})
		if err != nil || got.State != InviteExisting || got.Code != "" {
			t.Errorf("%s: %s %v", what, got.State, err)
		}
		if !passes(t, s, made.User.ID, in.Code) {
			t.Errorf("%s: the guest's next code fails", what)
		}
	}
	after("a session")
	if _, err := s.db.ExecContext(ctx, `UPDATE tokens SET deleted_at = created_at WHERE user_id = ?`, made.User.ID); err != nil {
		t.Fatal(err)
	}
	after("an ended session")
}
