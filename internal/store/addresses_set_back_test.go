// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The addresses a removal of all passwords sets back to be confirmed again
// (reset_after_removal.go; AP IncidentTools v1.4, Block 13; D30-A).

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"
)

// confirmedSince gives the user the address, set and confirmed at at.
func confirmedSince(t *testing.T, s *Store, name, address string, at time.Time) {
	t.Helper()
	ctx := context.Background()
	u, _, err := s.User(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetEmail(ctx, u.ID, address, at, 0); err != nil {
		t.Fatal(err)
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if err := s.VerifyEmail(ctx, tx, MailLink{Kind: LinkVerify, UserID: u.ID, Address: address}, at); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

// verifiedOf are the names of the users with a verified address.
func verifiedOf(t *testing.T, s *Store) []string {
	t.Helper()
	rows, err := s.db.QueryContext(context.Background(), `SELECT name FROM users WHERE email_verified_at IS NOT NULL ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatal(err)
		}
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// newSetBackStore is newResetStore with a verified address each: long ago's 31
// days old, edge's as old as the usual cut-off, late's 2 days old, and that of
// none, who never had a password, 2 days old too.
func newSetBackStore(t *testing.T) (*Store, time.Time) {
	t.Helper()
	s, clock := newResetStore(t, "long", "edge", "late")
	if _, err := s.AddUser(context.Background(), User{Name: "none", Role: RoleViewer}, "", 0); err != nil {
		t.Fatal(err)
	}
	now := clock.Now()
	for name, at := range map[string]time.Time{"long": now.Add(-31 * 24 * time.Hour), "edge": now.Add(-ResetCutOff),
		"late": now.Add(-48 * time.Hour), "none": now.Add(-48 * time.Hour)} {
		confirmedSince(t, s, name, name+"@example.org", at)
	}
	return s, now
}

// The passwords' and the keys' step set back every address settled at or after
// the cut-off, the usual one also with reset by mail off, whoever's it is; the
// sessions' step and a plan change nothing, and a second removal finds none.
func TestRemovalSetsAddressesBack(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	type step func(s *Store, c ResetChoice) (Invalidation, error)
	passwords := func(s *Store, c ResetChoice) (Invalidation, error) { return s.RemoveAllPasswordsChoosing(ctx, c) }
	keys := func(s *Store, c ResetChoice) (Invalidation, error) { return s.EndAllKeysChoosing(ctx, "", c) }
	day := 24 * time.Hour
	for name, c := range map[string]struct {
		step   step
		choice func(now time.Time) ResetChoice
		kept   []string
	}{
		"the usual cut-off": {passwords, func(time.Time) ResetChoice { return ResetChoice{} }, []string{"long"}},
		"the keys' step":    {keys, func(time.Time) ResetChoice { return ResetChoice{} }, []string{"long"}},
		"no reset by mail":  {passwords, func(time.Time) ResetChoice { return ResetChoice{Off: true} }, []string{"long"}},
		"an older date":     {passwords, func(now time.Time) ResetChoice { return ResetChoice{Before: now.Add(-40 * day)} }, nil},
		"a later date":      {passwords, func(now time.Time) ResetChoice { return ResetChoice{Before: now.Add(-day)} }, []string{"edge", "late", "long", "none"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, now := newSetBackStore(t)
			all := verifiedOf(t, s)
			if _, err := s.EndAllSessions(ctx); err != nil {
				t.Fatal(err)
			}
			plan, err := s.InvalidationPlanChoosing(ctx, StepPasswords, "", c.choice(now))
			if err != nil || plan.AddressesSetBack != len(all)-len(c.kept) || !slices.Equal(verifiedOf(t, s), all) {
				t.Fatalf("plan: %d %v, verified %v", plan.AddressesSetBack, err, verifiedOf(t, s))
			}
			done, err := c.step(s, c.choice(now))
			if err != nil || done.AddressesSetBack != len(all)-len(c.kept) {
				t.Fatalf("done: %d %v", done.AddressesSetBack, err)
			}
			if got := verifiedOf(t, s); !slices.Equal(got, c.kept) {
				t.Errorf("verified %v, want %v", got, c.kept)
			}
			// an account whose address is set back is not admitted
			for _, f := range done.Reset {
				if !slices.Contains(c.kept, f.User.Name) && f.Email.Verified() != "" {
					t.Errorf("%s is judged with %+v", f.User.Name, f.Email)
				}
			}
			// the address stays the one before, with no end, and receives
			u, _, err := s.User(ctx, "none")
			if err != nil {
				t.Fatal(err)
			}
			e, _, err := s.UserEmail(ctx, u.ID)
			if !slices.Contains(c.kept, "none") && (err != nil || e.Pending != "none@example.org" || !e.OldOpen() || !slices.Equal(e.Receives(now), []string{"none@example.org"})) {
				t.Errorf("none: %+v %v", e, err)
			}
			again, err := c.step(s, c.choice(now))
			if err != nil || again.AddressesSetBack != 0 {
				t.Errorf("again: %d %v", again.AddressesSetBack, err)
			}
		})
	}
}

// The owner who presses has their own address set back too.
func TestRemovalSetsThePressersAddressBack(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, now := newSetBackStore(t)
	if _, err := s.UpdateUser(ctx, "late", func(u *User) error { u.Role = RoleOwner; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	u, _, err := s.User(ctx, "late")
	if err != nil {
		t.Fatal(err)
	}
	pw, err := s.TypedPassword(ctx, "a new secret 1")
	if err != nil {
		t.Fatal(err)
	}
	session, _, err := s.AddToken(ctx, u.ID, TokenSession, "a browser", now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	done, err := s.RemoveAllPasswordsSparing(ctx, Spare{Session: session.ID, User: u.ID, Password: &pw})
	if err != nil || done.AddressesSetBack != 3 || !slices.Equal(verifiedOf(t, s), []string{"long"}) {
		t.Errorf("%d %v %v", done.AddressesSetBack, verifiedOf(t, s), err)
	}
}

// A restore of users from before a removal brings no address back as confirmed
// that the removal set back, and one confirmed since the cut-off of none of
// the removals the backup knows nothing of; a store without a time takes the
// backup's.
func TestRestoreBeforeRemovalSetsAddressesBack(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newSetBackStore(t)
	before := backupDir(t, s)
	if _, err := s.RemoveAllPasswords(ctx); err != nil {
		t.Fatal(err)
	}
	after := backupDir(t, s)
	held := latchText(t, s, AddressesSetBackKey)
	restoreUsers(t, s, before)
	if got := verifiedOf(t, s); !slices.Equal(got, []string{"long"}) {
		t.Errorf("from before: verified %v", got)
	}
	if got := latchText(t, s, AddressesSetBackKey); got != held {
		t.Errorf("the restore changed the entries: %q, was %q", got, held)
	}
	// confirmed since the removal, then a backup of after: it stays
	confirmedSince(t, s, "late", "late@example.org", time.Date(2026, 12, 1, 11, 0, 0, 0, time.UTC))
	restoreUsers(t, s, backupDir(t, s))
	if got := verifiedOf(t, s); !slices.Equal(got, []string{"late", "long"}) {
		t.Errorf("from after: verified %v", got)
	}

	fresh := open(t, t.TempDir())
	restoreScopes(t, fresh, after, ScopeUsers)
	if got := latchText(t, fresh, AddressesSetBackKey); got == "" {
		t.Fatal("a new store takes no entry")
	}
	fresh = reopen(t, fresh, after)
	restoreScopes(t, fresh, before, ScopeUsers)
	if got := verifiedOf(t, fresh); !slices.Equal(got, []string{"long"}) {
		t.Errorf("then an older one: verified %v", got)
	}
}

// Of two removals, a backup that knows neither is judged by the earlier
// cut-off, also where the later removal's is the later one.
func TestRestoreBeforeTwoRemovals(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, now := newSetBackStore(t)
	before := backupDir(t, s)
	for _, cut := range []time.Duration{40 * 24 * time.Hour, 24 * time.Hour} {
		if _, err := s.RemoveAllPasswordsChoosing(ctx, ResetChoice{Before: now.Add(-cut)}); err != nil {
			t.Fatal(err)
		}
	}
	restoreUsers(t, s, before)
	if got := verifiedOf(t, s); len(got) != 0 {
		t.Errorf("verified %v", got)
	}
}

// A removal that left no entry, as an earlier build's, counts with the usual
// cut-off before its time: alone, and beside a later removal that left one.
func TestRestoreBeforeARemovalWithoutAnEntry(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for name, later := range map[string]bool{"alone": false, "before one with an entry": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, now := newSetBackStore(t)
			before := backupDir(t, s)
			if _, err := s.RemoveAllPasswords(ctx); err != nil {
				t.Fatal(err)
			}
			execIn(t, s, `DELETE FROM settings WHERE key = ?`, AddressesSetBackKey)
			if later {
				if _, err := s.RemoveAllPasswordsChoosing(ctx, ResetChoice{Before: now.Add(-24 * time.Hour)}); err != nil {
					t.Fatal(err)
				}
			}
			restoreUsers(t, s, before)
			if got := verifiedOf(t, s); !slices.Equal(got, []string{"long"}) {
				t.Errorf("verified %v", got)
			}
		})
	}
}

// Entries that do not read count as none: the removal and the restore go
// through, and the removal replaces them.
func TestSetBackEntriesThatDoNotRead(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newSetBackStore(t)
	before := backupDir(t, s)
	if _, err := s.RemoveAllPasswords(ctx); err != nil {
		t.Fatal(err)
	}
	spoil := func() { execIn(t, s, `UPDATE settings SET value = '"x"' WHERE key = ?`, AddressesSetBackKey) }
	spoil()
	restoreUsers(t, s, before)
	if got := verifiedOf(t, s); !slices.Equal(got, []string{"long"}) {
		t.Errorf("verified %v", got)
	}
	spoil()
	if _, err := s.RemoveAllPasswords(ctx); err != nil {
		t.Fatal(err)
	}
	if got := latchText(t, s, AddressesSetBackKey); !strings.Contains(got, `"from"`) {
		t.Errorf("not replaced: %s", got)
	}
}

// A security notice that waits for an address the removal sets back goes only
// where that address still receives it: not where an older one before lasts.
func TestRemovalEndsNoticesToAnAddressThatOnlyWaits(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for name, older := range map[string]bool{"the address before": false, "an older one lasts": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, clock := newResetStore(t, "ann")
			now := clock.Now()
			if older {
				confirmedSince(t, s, "ann", "first@example.org", now.Add(-72*time.Hour))
			}
			confirmedSince(t, s, "ann", "ann@example.org", now.Add(-48*time.Hour))
			u, _, err := s.User(ctx, "ann")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := s.NewMail(ctx, OutboxMail{UserID: u.ID, Kind: "a_notice", Class: MailNotice, Recipient: "ann@example.org",
				Expires: now.Add(time.Hour), GiveUp: now.Add(time.Hour), NextTry: now}, "body", now, func([]OutboxMail) error { return nil }); err != nil {
				t.Fatal(err)
			}
			if _, err := s.RemoveAllPasswords(ctx); err != nil {
				t.Fatal(err)
			}
			var state string
			if err := s.db.QueryRowContext(ctx, `SELECT state FROM mail_outbox WHERE kind = 'a_notice'`).Scan(&state); err != nil {
				t.Fatal(err)
			}
			if (state == MailCancelled) != older {
				t.Errorf("state %s", state)
			}
		})
	}
}
