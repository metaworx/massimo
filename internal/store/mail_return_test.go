// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The way back to the address before (user_email.go; AP Mail v1.0, Block 6).

import (
	"slices"
	"testing"
	"time"
)

// An address before that comes back into effect does not take the one it
// replaces out of the account's mail at once: that one was the account's
// address until then, and keeps its seven days as the address before.
func TestMailAddressBeforeComingBackKeepsTheOneReplaced(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ann := annUser(t, s)
	const v, a = "v@example.org", "a@example.org"
	at := func(d time.Duration) time.Time { return emailStart.Add(d) }
	verifyBy(t, s, ann.ID, v, at(0))
	verifyBy(t, s, ann.ID, a, at(time.Minute))
	verifyBy(t, s, ann.ID, v, at(2*time.Minute))
	e := addressNow(t, s, ann.ID)
	if e.Verified() != v || e.Old != a || !e.OldUntil.Equal(at(2*time.Minute+7*24*time.Hour)) {
		t.Errorf("back: %+v", e)
	}
	if got := e.Receives(at(3 * time.Minute)); !slices.Equal(got, []string{v, a}) {
		t.Errorf("receives %v", got)
	}
}
