// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The oldest address keeps its seven days, and the time of the last change
// is stored (user_email.go; AP Mail v1.0, Block 6).

import (
	"context"
	"slices"
	"testing"
	"time"
)

func TestMailOldestAddressKeepsItsTime(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	ann := emailUser(t, s, "ann")
	at := func(d time.Duration) time.Time { return emailStart.Add(d) }
	const week = 7 * 24 * time.Hour
	const v, a, b, c = "v@example.org", "a@example.org", "b@example.org", "c@example.org"
	check := func(what string, now time.Time, effect string, receives []string, until, changed time.Time) {
		t.Helper()
		e := addressNow(t, s, ann.ID)
		if got := e.InEffect(now); got != effect {
			t.Errorf("%s: in effect %q, want %q", what, got, effect)
		}
		if got := e.Receives(now); !slices.Equal(got, receives) {
			t.Errorf("%s: receives %v, want %v", what, got, receives)
		}
		if !e.OldUntil.Equal(until) || !e.ChangedSince().Equal(changed) {
			t.Errorf("%s: until %v changed %v, want %v and %v", what, e.OldUntil, e.ChangedSince(), until, changed)
		}
	}
	verifyBy(t, s, ann.ID, v, at(0))
	check("first", at(0), v, []string{v}, time.Time{}, at(0))

	// V to A to B
	verifyBy(t, s, ann.ID, a, at(time.Minute))
	end := at(time.Minute + week)
	wantMailed := sentTo(t, s, ann.ID, a)
	verifyBy(t, s, ann.ID, b, at(2*time.Minute))
	check("V, A, B", at(2*time.Minute), b, []string{b, v}, end, at(2*time.Minute))
	if e := addressNow(t, s, ann.ID); e.Receiving(a, at(2*time.Minute)) || !e.Receiving(v, at(2*time.Minute)) || e.Owns(v) {
		t.Errorf("who receives: %+v", e)
	}
	wantRecipient(t, s, "the one in between", wantMailed, a, false)

	// and removed: notices to V alone until its own end, the account no
	// address, the change kept
	if _, err := s.SetEmail(ctx, ann.ID, "", at(3*time.Minute), ann.ID); err != nil {
		t.Fatal(err)
	}
	check("removed", at(3*time.Minute), "", []string{v}, end, at(3*time.Minute))
	// set and removed again: nothing forgets or moves the change
	for _, address := range []string{c, ""} {
		if _, err := s.SetEmail(ctx, ann.ID, address, at(4*time.Minute), ann.ID); err != nil {
			t.Fatal(err)
		}
		check("set and removed", at(4*time.Minute), "", []string{v}, end, at(3*time.Minute))
	}

	// after V's days a change starts new ones for the address replaced
	verifyBy(t, s, ann.ID, b, end.Add(time.Minute))
	verifyBy(t, s, ann.ID, c, end.Add(2*time.Minute))
	check("after V's days", end.Add(2*time.Minute), c, []string{c, b}, end.Add(2*time.Minute+week), end.Add(2*time.Minute))

	// back to the address before: it is the account's, the one it replaces
	// is the address before, with seven days of its own
	verifyBy(t, s, ann.ID, b, end.Add(3*time.Minute))
	check("back to the oldest", end.Add(3*time.Minute), b, []string{b, c}, end.Add(3*time.Minute+week), end.Add(3*time.Minute))
}
