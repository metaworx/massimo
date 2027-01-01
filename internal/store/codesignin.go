// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The last step of a sign-in that sets a factor up or takes a code for
// later (docs/store.md section 6, "The second factor"; AP SecondFactor
// v1.12, Blocks 21 and 23; AP Apartments v1.6, Block 18): one transaction
// spends the one-time code the sign-in was opened with, stores the factor
// and the password chosen, or links the provider's account, or makes the
// next code, and makes the session, so that one code gives one session
// however many sign-ins were opened with it, and a sign-in that fails spends
// nothing.

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// ErrCodeSpent is a one-time code that no longer serves the sign-in it
// opened: spent, replaced, expired or void since it was judged; or, for a
// first sign-in that needed none, a code or a factor made since.
var ErrCodeSpent = errors.New("store: the one-time code no longer serves this sign-in")

// CodeSignIn is what the last step of a sign-in writes.
type CodeSignIn struct {
	UserID int64
	// Code is the uuid of the one-time code the sign-in was opened with
	// (JudgeSetupCode), "" for a first sign-in that needs none, which holds
	// only while no factor and no code was ever made for the user.
	Code string
	// Secret and Step are the factor to store, as SetFactor takes them;
	// nil where none is set up.
	Secret []byte
	Step   int64
	// Skip leaves the factor for later: a new code is made in the used
	// one's place, with its flags.
	Skip bool
	// Password is the one chosen at a sign-in with a code in its place, and
	// KeepCodes the choice to stay with codes instead: the new one then
	// stands in the password's place as the used one did. Identity is the
	// provider's account to link in place of both (AP Apartments v1.6,
	// Block 18). Such a code takes one of the three, and any other none.
	Password  *NewPassword
	KeepCodes bool
	Identity  *IdentityLink
	// Expect, where not nil, is the state of the user's password the
	// sign-in was begun with, none for one by a code in its place: nothing
	// is written once it is another (ErrPasswordChanged).
	Expect *PasswordState
	// Label, Expires and Passed are the session's, Passed the mark that it
	// has given a second factor.
	Label   string
	Expires time.Time
	Passed  bool
}

// CodeSignedIn is what a CodeSignIn made, each secret to be shown once.
type CodeSignedIn struct {
	Session Token
	Secret  string
	// RecoveryCodes are the new factor's, nil where none was set up.
	RecoveryCodes []string
	// Code is the next one-time code, "" where none was made.
	Code string
	Next SetupCode
	// Password is the state of the user's password as the step left it: the
	// new one, where the step stored one.
	Password PasswordState
	// Linked is the provider's account linked, where the step linked one.
	Linked Identity
}

// FinishCodeSignIn writes the last step of a sign-in in one transaction:
// ErrCodeSpent where the code no longer serves, ErrPasswordChanged where
// the password is not the one of in.Expect, ErrHasFactor where the user has
// a factor by now, ErrIdentityTaken where the account to link is another
// user's and ErrNoProvider where its provider is gone or switched off, and
// in each case nothing is written.
func (s *Store) FinishCodeSignIn(ctx context.Context, in CodeSignIn) (CodeSignedIn, error) {
	if err := s.writable(); err != nil {
		return CodeSignedIn{}, err
	}
	failed := func(err error) (CodeSignedIn, error) {
		return CodeSignedIn{}, fmt.Errorf("store: sign-in of user %d with a one-time code: %w", in.UserID, err)
	}
	var factor sealedFactor
	if in.Secret != nil {
		var err error
		if factor, err = s.sealFactor(in.Secret); err != nil {
			return failed(err)
		}
	}
	secret, err := NewSecret()
	if err != nil {
		return failed(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return failed(err)
	}
	defer tx.Rollback()
	var begun bool
	if err := tx.QueryRowContext(ctx, `SELECT factor_begun FROM users WHERE id = ? AND deleted_at IS NULL`, in.UserID).Scan(&begun); err != nil {
		return failed(err)
	}
	old, had, err := setupCodeIn(ctx, tx, in.UserID)
	if err != nil {
		return failed(err)
	}
	switch {
	case in.Code == "" && (had || begun):
		return CodeSignedIn{}, ErrCodeSpent
	case in.Code != "" && (!had || old.UUID != in.Code || !old.Good(s.now())):
		return CodeSignedIn{}, ErrCodeSpent
	}
	// The session is made while the password the sign-in was begun with is
	// still the user's, so that a change has ended it or ends its session.
	if in.Expect != nil {
		stands, err := passwordStands(ctx, tx, "id = ?", in.UserID, *in.Expect)
		if err != nil {
			return failed(err)
		}
		if !stands {
			return CodeSignedIn{}, fmt.Errorf("%w: user %d", ErrPasswordChanged, in.UserID)
		}
	}
	ends := 0
	for _, given := range []bool{in.Password != nil, in.KeepCodes, in.Identity != nil} {
		if given {
			ends++
		}
	}
	if ends > 1 || old.ReplacesPassword != (ends == 1) {
		return failed(errors.New("a code in place of the password takes a password, the next code or a provider's account, and no other code any of them"))
	}
	var out CodeSignedIn
	use := old.SetupCodeUse
	if in.Password != nil {
		if err := s.writePassword(ctx, tx, in.UserID, *in.Password, in.UserID); err != nil {
			return failed(err)
		}
		use.ReplacesPassword = false
	}
	if in.Identity != nil {
		if out.Linked, err = s.linkAtSignIn(ctx, tx, in.UserID, *in.Identity); err != nil {
			return failed(err)
		}
		use.ReplacesPassword = false
	}
	if in.Secret != nil {
		if out.RecoveryCodes, err = s.storeFactor(ctx, tx, in.UserID, factor, in.Step); err != nil {
			return CodeSignedIn{}, err
		}
		use.AtSignIn = false
	}
	// The code is spent, whatever follows it.
	if _, err := tx.ExecContext(ctx, `DELETE FROM setup_codes WHERE user_id = ?`, in.UserID); err != nil {
		return failed(err)
	}
	// One next code serves both: staying with codes, and setting the factor
	// up later.
	if in.Skip || in.KeepCodes {
		if out.Code, out.Next, err = s.makeSetupCode(ctx, tx, in.UserID, use); err != nil {
			return CodeSignedIn{}, err
		}
	}
	id, err := s.insertToken(ctx, tx, lifeRule{}, in.UserID, TokenSession, HashToken(secret), revokeHashOf(secret), in.Expires,
		KeyOptions{Label: in.Label, Factor: in.Passed}, false)
	if err != nil {
		return failed(err)
	}
	if out.Password, _, err = readPasswordState(ctx, tx, "id = ?", in.UserID); err != nil {
		return failed(err)
	}
	if err := tx.Commit(); err != nil {
		return failed(err)
	}
	out.Secret = secret
	t, ok, err := s.Token(ctx, id)
	if err != nil || !ok {
		return failed(fmt.Errorf("the session %d not read: %v", id, err))
	}
	out.Session = t
	return out, nil
}

// linkAtSignIn links the account a sign-in ends with, within its
// transaction, while the provider is still there and switched on.
func (s *Store) linkAtSignIn(ctx context.Context, tx *sql.Tx, userID int64, link IdentityLink) (Identity, error) {
	if err := noWayIn(ctx, tx, "id = ?", userID); err != nil {
		return Identity{}, err
	}
	if link.Subject == "" {
		return Identity{}, fmt.Errorf("%w: no subject", ErrBadProvider)
	}
	var on bool
	err := tx.QueryRowContext(ctx, `SELECT enabled FROM auth_providers WHERE id = ? AND deleted_at IS NULL`, link.ProviderID).Scan(&on)
	switch {
	case errors.Is(err, sql.ErrNoRows), err == nil && !on:
		return Identity{}, fmt.Errorf("%w: %d", ErrNoProvider, link.ProviderID)
	case err != nil:
		return Identity{}, err
	}
	return s.linkIdentity(ctx, tx, userID, link.ProviderID, link.Subject, link.Details)
}
