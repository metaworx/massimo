// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// An invitation (AP Apartments v1.6, Block 15): a guest user made by the
// maker, or one that has not signed in yet, with a one-time code in place
// of a password, and its stays, all in one transaction. A user that signs
// in already gets the stays alone. There is no table of invitations: it is
// the user, the code (setupcodes.go) and the stays (apartments.go).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

var (
	// ErrNotGuest is an invitation of a user whose role carries no guest
	// flag: a stay would limit it to its apartments for good.
	ErrNotGuest = errors.New("store: the user's role is no guest role")
	// ErrStayGone is an invitation's entry that its caller took for a stay
	// the user has, which is none any more.
	ErrStayGone = errors.New("store: the stay the invitation named is gone")
)

// What an invitation found of its user.
const (
	// InviteMade: no user had the name, and one was made.
	InviteMade = "made"
	// InviteRenewed: a user that had not signed in got a new code.
	InviteRenewed = "renewed"
	// InviteExisting: a user that signs in already got the stays alone.
	InviteExisting = "existing"
)

// InviteStay is one apartment of an invitation, with the stay's local
// dates, "" for an open end.
type InviteStay struct {
	// Apartment is the apartment's key or uid.
	Apartment              string
	StartsLocal, EndsLocal string
	// Had says that the caller found the user to have this very stay, and
	// judged the entry on that: it is then never written anew (ErrStayGone).
	Had bool
}

// InviteError is what one entry of an invitation was refused for: Index is
// the entry's, Apartment the apartment's key.
type InviteError struct {
	Index     int
	Apartment string
	Err       error
}

func (e *InviteError) Error() string { return e.Err.Error() }

// Unwrap gives the store's error of the entry.
func (e *InviteError) Unwrap() error { return e.Err }

// Invitation is what Invite is asked.
type Invitation struct {
	// User is the user to make, where Expect is nil: Name, DisplayName,
	// Role and ExpiresAt.
	User User
	// Expect is the user of that name as the caller judged it, nil where
	// there was none. A row that is another now is ErrUserExists: the
	// caller's rule on it no longer holds.
	Expect *User
	Stays  []InviteStay
	// Life is the code's (SetupCodeUse.Life).
	Life time.Duration
	// By is the maker.
	By int64
	// DryRun rolls everything back: it says what Invite would refuse.
	DryRun bool
}

// Invited is what an invitation did: nothing but State where it was a dry
// run.
type Invited struct {
	State string
	User  User
	// Stays are the entries' stays, in the entries' order.
	Stays []Stay
	// Code and Setup are the new one-time code, none for InviteExisting.
	Code  string
	Setup SetupCode
}

var errDryRun = errors.New("store: dry run")

// invitedStay is a stay of the invitation to be read after the commit.
type invitedStay struct {
	apartment int64
	id        string
}

// Invite makes the invitation in one transaction, all or nothing: the user
// where there is none, else the new code where it has never signed in, and
// the stays. An entry equal to a stay the user has is that stay.
func (s *Store) Invite(ctx context.Context, in Invitation) (Invited, error) {
	var none, out Invited
	if err := s.writable(); err != nil {
		return none, err
	}
	var stays []invitedStay
	var userUUID, name string
	// finish gives the user of id its code and its stays within tx.
	finish := func(tx *sql.Tx, u User) error {
		var err error
		if out.State != InviteExisting {
			if out.Code, out.Setup, err = s.makeSetupCode(ctx, tx, u.ID, SetupCodeUse{ReplacesPassword: true, Life: in.Life}); err != nil {
				return err
			}
		}
		userUUID, name = u.UUID, u.Name
		if stays, err = s.inviteStays(ctx, tx, u.UUID, in.Stays, in.By); err != nil {
			return err
		}
		return nil
	}
	if in.Expect == nil {
		u, err := s.newUser(in.User)
		if err != nil {
			return none, err
		}
		out.State = InviteMade
		_, err = s.addUser(ctx, u, credential{}, in.By, false, func(tx *sql.Tx, id int64) error {
			made, err := scanUser(tx.QueryRowContext(ctx, `SELECT `+userColumns+userFrom+`WHERE u.id = ?`, id))
			if err != nil {
				return fmt.Errorf("store: user %s: %w", u.Name, err)
			}
			if !made.GuestRole {
				return ErrNotGuest
			}
			if err := finish(tx, made); err != nil {
				return err
			}
			if in.DryRun {
				return errDryRun
			}
			return nil
		})
		switch {
		case errors.Is(err, errDryRun):
			return Invited{State: out.State}, nil
		case err != nil:
			return none, err
		}
	} else {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return none, fmt.Errorf("store: invitation of %s: %w", in.Expect.Name, err)
		}
		defer tx.Rollback()
		u, ok, err := s.user(ctx, tx, in.Expect.Name)
		if err != nil {
			return none, err
		}
		if !ok || u.ID != in.Expect.ID || u.Role != in.Expect.Role || u.IntegrationID != in.Expect.IntegrationID {
			return none, fmt.Errorf("%w: %s", ErrUserExists, NormalName(in.Expect.Name))
		}
		if !u.GuestRole {
			return none, ErrNotGuest
		}
		if u.IntegrationID != 0 {
			return none, ErrIntegrationUser
		}
		// judged here, on the row the write is for: a user that signed in a
		// moment ago keeps its password
		var provider bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1`+identityFrom+`WHERE i.effective_user_id = ? AND i.deleted_at IS NULL AND p.deleted_at IS NULL)`, u.ID).Scan(&provider); err != nil {
			return none, fmt.Errorf("store: invitation of %s: %w", u.Name, err)
		}
		// A sign-in makes its session in its own transaction, and
		// last_login_at only after it: a guest that stays with codes has
		// nothing else until then. No session's row is ever deleted, an
		// ended session is only marked; a restore brings none back, and
		// last_login_at covers that.
		var session bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM tokens WHERE user_id = ? AND kind = ?)`, u.ID, TokenSession).Scan(&session); err != nil {
			return none, fmt.Errorf("store: invitation of %s: %w", u.Name, err)
		}
		out.State = InviteRenewed
		if u.HasPassword || u.HasFactor || provider || session || !u.LastLoginAt.IsZero() {
			out.State = InviteExisting
		}
		if err := finish(tx, u); err != nil {
			return none, err
		}
		if in.DryRun {
			return Invited{State: out.State}, nil
		}
		if err := tx.Commit(); err != nil {
			return none, fmt.Errorf("store: invitation of %s: %w", u.Name, err)
		}
	}
	u, ok, err := s.User(ctx, name)
	if err != nil {
		return none, err
	}
	if !ok {
		return none, fmt.Errorf("%w: %s", ErrNoUser, name)
	}
	out.User = u
	for _, row := range stays {
		st, err := s.readStay(ctx, row.apartment, userUUID, row.id)
		if err != nil {
			return none, err
		}
		out.Stays = append(out.Stays, st)
	}
	return out, nil
}

// inviteStays writes the stays of an invitation of the user userUUID within
// tx, and returns each entry's: an entry equal to a stay the user has in the
// apartment, by both its dates, is that stay and nothing is written.
func (s *Store) inviteStays(ctx context.Context, tx *sql.Tx, userUUID string, entries []InviteStay, by int64) ([]invitedStay, error) {
	now := s.now()
	created := now.UTC().Truncate(time.Millisecond)
	out := make([]invitedStay, 0, len(entries))
	for i, e := range entries {
		a, ok, err := s.apartment(ctx, tx, e.Apartment)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, &InviteError{Index: i, Apartment: e.Apartment, Err: fmt.Errorf("%w: %s", ErrNoApartment, e.Apartment)}
		}
		refused := func(err error) ([]invitedStay, error) {
			return nil, &InviteError{Index: i, Apartment: a.Key, Err: err}
		}
		d, err := readStayDates(e.StartsLocal, e.EndsLocal)
		if err != nil {
			return refused(err)
		}
		var id string
		err = tx.QueryRowContext(ctx, `SELECT uuid FROM apartment_users WHERE deleted_at IS NULL AND apartment_id = ? AND user_uuid = ? AND starts_local IS ? AND ends_local IS ? LIMIT 1`,
			a.ID, userUUID, nullText(d.starts), nullText(d.ends)).Scan(&id)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			if e.Had {
				return refused(ErrStayGone)
			}
			if err := d.check(a.Zone, now); err != nil {
				return refused(err)
			}
			if id, err = s.addStayIn(ctx, tx, a, userUUID, d, created, by); err != nil {
				return refused(err)
			}
		case err != nil:
			return nil, fmt.Errorf("store: invitation: %w", err)
		}
		out = append(out, invitedStay{apartment: a.ID, id: id})
	}
	return out, nil
}
