// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

// The session an exchange ended is marked handed_over 2 in the exchange's
// transaction, and TokenEnding tells it from every other end (AP
// ServerTrust, Block 17, D63-A): Moved for it alone, Ended for a logout, a
// time-out, the session an exchange made and then ended, and NotEnded for a
// live token and a hash no token has. The mark lets nothing in: the old
// token stays unusable, no handover token may be set on it and none
// exchanged again, and the row is never deleted.
func TestTokenEndingMoved(t *testing.T) {
	t.Parallel()
	b := newHandoverBox(t)
	ctx := t.Context()
	ending := func(what, secret string, want TokenEnd) {
		t.Helper()
		got, err := b.s.TokenEnding(ctx, HashToken(secret), b.now)
		if err != nil || got != want {
			t.Errorf("%s: %v %v, want %v", what, got, err, want)
		}
		if ended, err := b.s.TokenEnded(ctx, HashToken(secret), b.now); err != nil || ended != (want != NotEnded) {
			t.Errorf("%s: TokenEnded %v %v", what, ended, err)
		}
	}
	column := func(id int64) int {
		t.Helper()
		var n int
		if err := b.s.db.QueryRowContext(ctx, `SELECT handed_over FROM tokens WHERE id = ?`, id).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	count := func() int {
		t.Helper()
		var n int
		if err := b.s.db.QueryRowContext(ctx, `SELECT count(*) FROM tokens`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// the other ends, made before the exchange
	loggedOut, loggedOutSecret, err := b.s.AddSession(ctx, b.user.ID, "gone", b.now.Add(time.Hour), false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.RevokeToken(ctx, loggedOut.ID); err != nil {
		t.Fatal(err)
	}
	_, shortSecret, err := b.s.AddSession(ctx, b.user.ID, "short", b.now.Add(time.Minute), false)
	if err != nil {
		t.Fatal(err)
	}
	_, keySecret, err := b.s.AddToken(ctx, b.user.ID, TokenAPI, "script", time.Time{})
	if err != nil {
		t.Fatal(err)
	}

	ending("the session before the exchange", b.bearer, NotEnded)
	rows := count()
	got, err := b.exchange(b.secret)
	if err != nil {
		t.Fatal(err)
	}
	if count() != rows+1 {
		t.Errorf("rows %d, want %d: one is made, none deleted", count(), rows+1)
	}

	if column(b.session.ID) != HandedOverMoved || column(got.To.ID) != HandedOverMade {
		t.Errorf("handed_over: old %d, new %d", column(b.session.ID), column(got.To.ID))
	}
	ending("the session an exchange ended", b.bearer, Moved)
	ending("the session an exchange made", got.Secret, NotEnded)
	ending("a hash no token has", "nothing", NotEnded)
	ending("a session logged out", loggedOutSecret, Ended)
	ending("a live API key", keySecret, NotEnded)
	ending("the handover token itself", b.secret, NotEnded) // it is no token: nobody's hash

	// the mark is no key: the old token is not live, by any road
	if _, ok, err := b.s.TokenByHash(ctx, HashToken(b.bearer)); err != nil || ok {
		t.Errorf("TokenByHash: %v %v", ok, err)
	}
	if _, ok, err := b.s.TokenAlive(ctx, b.session.ID); err != nil || ok {
		t.Errorf("TokenAlive: %v %v", ok, err)
	}
	if toks, err := b.s.Tokens(ctx, b.user.ID); err != nil {
		t.Fatal(err)
	} else {
		for _, tk := range toks {
			if tk.ID == b.session.ID {
				t.Errorf("the moved session is listed: %+v", tk)
			}
		}
	}
	if _, _, err := b.s.SetHandover(ctx, b.session.ID); !errors.Is(err, ErrNoToken) {
		t.Errorf("a handover token for the moved session: %v", err)
	}
	if _, err := b.exchange(b.secret); !errors.Is(err, ErrHandoverEnded) {
		t.Errorf("the used token again: %v", err)
	}
	if column(b.session.ID) != HandedOverMoved {
		t.Error("the mark changed")
	}

	// a later end of the new session is an end like any other, and what
	// changes a password or the clock moves no mark to another row
	if _, err := b.s.RevokeToken(ctx, got.To.ID); err != nil {
		t.Fatal(err)
	}
	ending("the session an exchange made, then logged out", got.Secret, Ended)
	b.now = b.now.Add(2 * time.Minute)
	ending("a session past its end", shortSecret, Ended)
	if err := b.s.SetPassword(ctx, "anna", "pw-second-002", b.user.ID); err != nil {
		t.Fatal(err)
	}
	ending("the moved session after a password change", b.bearer, Moved)
	ending("a session logged out after a password change", loggedOutSecret, Ended)
	if column(b.session.ID) != HandedOverMoved || column(loggedOut.ID) != 0 {
		t.Errorf("the marks: %d, %d", column(b.session.ID), column(loggedOut.ID))
	}
}

// A refused exchange, a user the check turns away, marks nothing: the
// session lives, and a logout of it is an ordinary end.
func TestHandoverRefusedMarksNothing(t *testing.T) {
	t.Parallel()
	b := newHandoverBox(t)
	ctx := t.Context()
	refused := errors.New("refused")
	if _, err := b.s.ExchangeHandover(ctx, b.secret, b.now.Add(time.Hour), func(s string) string { return s }, func(User) error { return refused }); !errors.Is(err, refused) {
		t.Fatal(err)
	}
	if got, err := b.s.TokenEnding(ctx, HashToken(b.bearer), b.now); err != nil || got != NotEnded {
		t.Errorf("after a refused exchange: %v %v", got, err)
	}
	if _, err := b.s.RevokeToken(ctx, b.session.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := b.s.TokenEnding(context.Background(), HashToken(b.bearer), b.now); err != nil || got != Ended {
		t.Errorf("after a logout: %v %v", got, err)
	}
	if _, err := b.exchange(b.secret); !errors.Is(err, ErrHandoverEnded) {
		t.Errorf("an exchange of a session logged out: %v", err)
	}
	if got, _ := b.s.TokenEnding(ctx, HashToken(b.bearer), b.now); got != Ended {
		t.Errorf("an exchange tried after the end marks it: %v", got)
	}
}
