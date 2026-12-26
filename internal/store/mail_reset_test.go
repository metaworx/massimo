// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"
	"time"
)

// resetBox is a box with the reset on and bob, who has a password and a
// confirmed address.
func resetBox(t *testing.T) (restoreBox, User) {
	t.Helper()
	b := newRestoreBox(t)
	mailOn(t, b.s, func(m *Mail) { m.Reset = true })
	return b, userWithAddress(t, b.s, "bob")
}

// queueReset queues bob's reset at at, as the server does.
func queueReset(s *Store, u User, hash string, at time.Time, may bool) error {
	m := OutboxMail{MessageID: "<" + hash + "@example.org>", Kind: KindResetMail, Class: MailReset, Recipient: u.Name + "@example.org", UserID: u.ID,
		Expires: at.Add(30 * time.Minute), GiveUp: at.Add(MailGiveUp), NextTry: at, Created: at}
	_, err := s.QueueReset(context.Background(), hash, m.Expires, m, "body", at.Add(-24*time.Hour),
		func(ResetFacts) bool { return may }, func([]OutboxMail) error { return nil })
	return err
}

// resetRows are the states of the reset mails, and how many reset links there
// are.
func resetRows(t *testing.T, s *Store) (states []string, links int) {
	t.Helper()
	rows, err := s.OutboxMails(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range rows {
		if m.Kind == KindResetMail {
			states = append(states, m.State)
		}
	}
	if err := s.db.QueryRow(`SELECT count(*) FROM mail_links WHERE kind = ?`, LinkReset).Scan(&links); err != nil {
		t.Fatal(err)
	}
	return states, links
}

// A reset's link and mail are written together, refused where the facts or
// the recipient refuse, and not again within ResetAgain.
func TestQueueReset(t *testing.T) {
	t.Parallel()
	b, bob := resetBox(t)
	at := b.s.Now()
	if err := queueReset(b.s, bob, "no", at, false); !errors.Is(err, ErrResetRefused) {
		t.Fatalf("refused facts: %v", err)
	}
	other := bob
	other.Name = "other"
	if err := queueReset(b.s, other, "other", at, true); !errors.Is(err, ErrResetRefused) {
		t.Fatalf("another address: %v", err)
	}
	if err := queueReset(b.s, bob, "one", at, true); err != nil {
		t.Fatal(err)
	}
	if err := queueReset(b.s, bob, "two", at.Add(ResetAgain-time.Second), true); !errors.Is(err, ErrResetRecent) {
		t.Fatalf("a moment later: %v", err)
	}
	if err := queueReset(b.s, bob, "three", at.Add(ResetAgain), true); err != nil {
		t.Fatal(err)
	}
	// the newer stands beside the older, whose mail still goes
	states, links := resetRows(t, b.s)
	if !slices.Equal(states, []string{MailQueued, MailQueued}) || links != 2 {
		t.Errorf("after the second: %v, %d links", states, links)
	}
}

// Every change that takes a reset's ground away removes the link and cancels
// the mail that waits.
func TestResetVoided(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for name, change := range map[string]func(t *testing.T, s *Store, bob User) error{
		"the reset off": func(t *testing.T, s *Store, _ User) error {
			_, _, err := s.SetMail(ctx, func(m *Mail) error { m.Reset = false; return nil }, nil, 0)
			return err
		},
		"mail off": func(t *testing.T, s *Store, _ User) error {
			_, _, err := s.SetMail(ctx, func(m *Mail) error { m.On = false; return nil }, nil, 0)
			return err
		},
		"ended": func(t *testing.T, s *Store, _ User) error {
			_, err := s.UpdateUser(ctx, "bob", func(u *User) error { u.ExpiresAt = s.Now().Add(-time.Hour); return nil }, 0)
			return err
		},
		"an end that passed, cleared": func(t *testing.T, s *Store, bob User) error {
			if _, err := s.db.Exec(`UPDATE users SET expires_at = ? WHERE id = ?`, formatTime(s.Now().Add(-time.Hour)), bob.ID); err != nil {
				return err
			}
			_, err := s.UpdateUser(ctx, "bob", func(u *User) error { u.ExpiresAt = time.Time{}; return nil }, 0)
			return err
		},
		"the role left out": func(t *testing.T, s *Store, _ User) error {
			_, _, err := s.SetMail(ctx, func(m *Mail) error { m.ResetExcluded = []string{"heater"}; return nil }, nil, 0)
			return err
		},
		"disabled": func(t *testing.T, s *Store, _ User) error {
			_, err := s.UpdateUser(ctx, "bob", func(u *User) error { u.Disabled = true; return nil }, 0)
			return err
		},
		"the role changed": func(t *testing.T, s *Store, _ User) error {
			_, err := s.UpdateUser(ctx, "bob", func(u *User) error { u.Role = RoleViewer; return nil }, 0)
			return err
		},
		"the role's capabilities": func(t *testing.T, s *Store, _ User) error {
			_, err := s.UpdateRole(ctx, "heater", func(r *Role) error { r.Capabilities = []string{"read", "users"}; return nil }, 0)
			return err
		},
		"the role disabled": func(t *testing.T, s *Store, _ User) error { return s.SetRoleDisabled(ctx, "heater", true, 0) },
		"the password set":  func(t *testing.T, s *Store, _ User) error { return s.SetPassword(ctx, "bob", "another secret 1", 0) },
		"a password written by a reset": func(t *testing.T, s *Store, bob User) error {
			p, err := s.TypedPassword(ctx, "another secret 1")
			if err != nil {
				return err
			}
			tx, err := s.db.BeginTx(ctx, nil)
			if err != nil {
				return err
			}
			defer tx.Rollback()
			if _, err := s.ResetPasswordIn(ctx, tx, bob.ID, p); err != nil {
				return err
			}
			return tx.Commit()
		},
		"the factor reset": func(t *testing.T, s *Store, bob User) error {
			_, _, err := s.ResetFactor(ctx, bob.ID)
			return err
		},
		"the address removed": func(t *testing.T, s *Store, bob User) error {
			_, err := s.SetEmail(ctx, bob.ID, "", s.Now(), 0)
			return err
		},
		"the address changed": func(t *testing.T, s *Store, bob User) error {
			if _, err := s.SetEmail(ctx, bob.ID, "new@example.org", s.Now(), 0); err != nil {
				return err
			}
			if err := s.NewMailLink(ctx, "verify-hash", LinkVerify, bob.ID, "new@example.org", s.Now().Add(time.Hour), s.Now()); err != nil {
				return err
			}
			_, _, err := s.RedeemMailLink(ctx, "verify-hash", LinkVerify, s.Now(), func(tx *sql.Tx, l MailLink) error {
				return s.VerifyEmail(ctx, tx, l, s.Now())
			})
			return err
		},
		"a one-time code given": func(t *testing.T, s *Store, bob User) error {
			_, _, err := s.GivePasswordCode(ctx, bob.ID, 0)
			return err
		},
		"the password removed": func(t *testing.T, s *Store, _ User) error {
			_, err := s.SetKeyOnly(ctx, "bob", 0, nil)
			return err
		},
		"untied, removed": func(t *testing.T, s *Store, bob User) error { return untie(s, bob, AddressRemove) },
		"untied, kept":    func(t *testing.T, s *Store, bob User) error { return untie(s, bob, AddressKeep) },
		"the old address released": func(t *testing.T, s *Store, bob User) error {
			// a link to the address in effect, voided by the release of the one before
			if _, err := s.db.Exec(`UPDATE users SET email_old = 'old@example.org', email_old_until = ? WHERE id = ?`,
				formatTime(s.Now().Add(24*time.Hour)), bob.ID); err != nil {
				return err
			}
			if err := s.NewMailLink(ctx, "release-hash", LinkRelease, bob.ID, "old@example.org", s.Now().Add(time.Hour), s.Now()); err != nil {
				return err
			}
			_, _, err := s.RedeemMailLink(ctx, "release-hash", LinkRelease, s.Now(), func(tx *sql.Tx, l MailLink) error {
				return s.ReleaseOldAddress(ctx, tx, l, s.Now())
			})
			return err
		},
		"removed": func(t *testing.T, s *Store, _ User) error { return s.DeleteUser(ctx, "bob", 0) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b, bob := resetBox(t)
			if err := queueReset(b.s, bob, "link", b.s.Now(), true); err != nil {
				t.Fatal(err)
			}
			if err := change(t, b.s, bob); err != nil {
				t.Fatal(err)
			}
			states, links := resetRows(t, b.s)
			if !slices.Equal(states, []string{MailCancelled}) || links != 0 {
				t.Errorf("mails %v, %d links", states, links)
			}
		})
	}
}

// A restore of the settings turns the reset on for nobody and takes no role
// back into it; one of the users cancels what waits.
func TestRestoreNeverTurnsResetOn(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	set := func(t *testing.T, s *Store, on bool, excluded ...string) {
		t.Helper()
		mailOn(t, s, func(m *Mail) { m.Reset, m.ResetExcluded = on, excluded })
	}
	read := func(t *testing.T, s *Store) Mail {
		t.Helper()
		m, _, err := s.Mail(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	for name, c := range map[string]struct{ backup, box, want bool }{
		"off, backup on": {backup: true, box: false, want: false},
		"on, backup off": {backup: false, box: true, want: false},
		"on, backup on":  {backup: true, box: true, want: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b, _ := resetBox(t)
			set(t, b.s, c.backup, "heater")
			dir := backupDir(t, b.s)
			set(t, b.s, c.box, "viewer")
			restoreScopes(t, b.s, dir, false, ScopeSettings)
			m := read(t, b.s)
			if m.Reset != c.want || !slices.Equal(m.ResetExcluded, []string{"heater", "viewer"}) {
				t.Errorf("reset %v, left out %v", m.Reset, m.ResetExcluded)
			}
		})
	}
	t.Run("the settings void what was mailed", func(t *testing.T) {
		t.Parallel()
		b, bob := resetBox(t)
		dir := backupDir(t, b.s)
		if err := queueReset(b.s, bob, "link", b.s.Now(), true); err != nil {
			t.Fatal(err)
		}
		restoreScopes(t, b.s, dir, false, ScopeSettings)
		if states, links := resetRows(t, b.s); !slices.Equal(states, []string{MailCancelled}) || links != 0 {
			t.Errorf("mails %v, %d links", states, links)
		}
	})
	t.Run("the users cancel what waits", func(t *testing.T) {
		t.Parallel()
		b, bob := resetBox(t)
		// the address by the user's own link, so that no untying of a
		// provider's cancels beside the restore's own
		if _, err := b.s.db.Exec(`UPDATE users SET email_identity = NULL WHERE id = ?`, bob.ID); err != nil {
			t.Fatal(err)
		}
		dir := backupDir(t, b.s)
		if err := queueReset(b.s, bob, "link", b.s.Now(), true); err != nil {
			t.Fatal(err)
		}
		restoreScopes(t, b.s, dir, false, ScopeUsers)
		if states, links := resetRows(t, b.s); !slices.Equal(states, []string{MailCancelled}) || links != 0 {
			t.Errorf("mails %v, %d links", states, links)
		}
	})
	// the links are all removed by it, so a mail with one goes nowhere
	t.Run("the integrations cancel what waits", func(t *testing.T) {
		t.Parallel()
		b, bob := resetBox(t)
		dir := backupDir(t, b.s)
		if err := queueReset(b.s, bob, "link", b.s.Now(), true); err != nil {
			t.Fatal(err)
		}
		restoreScopes(t, b.s, dir, false, ScopeIntegrations)
		if states, links := resetRows(t, b.s); !slices.Equal(states, []string{MailCancelled}) || links != 0 {
			t.Errorf("mails %v, %d links", states, links)
		}
	})
}

// A restore of the users takes the backup's address as it was, its
// confirmation's time too: no hold of its own begins.
func TestRestoreKeepsTheAddressesAge(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b, bob := resetBox(t)
	read := func() UserEmail {
		t.Helper()
		e, _, err := b.s.UserEmail(ctx, bob.ID)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	want := read()
	dir := backupDir(t, b.s)
	restoreScopes(t, b.s, dir, false, ScopeUsers)
	if got := read(); want.Verified() == "" || got.Verified() != want.Verified() || !got.SettledAt().Equal(want.SettledAt()) {
		t.Errorf("restored %+v, was %+v", got, want)
	}
}

// untie ties bob's address to the provider account and removes that.
func untie(s *Store, bob User, fate AddressFate) error {
	ids, err := s.Identities(context.Background(), bob.ID)
	if err != nil {
		return err
	}
	// userWithAddress took the tie away
	if _, err := s.db.Exec(`UPDATE users SET email_identity = ? WHERE id = ?`, ids[0].ID, bob.ID); err != nil {
		return err
	}
	return s.DeleteIdentity(context.Background(), bob.ID, ids[0].ID, fate)
}

// A removed role is left out of nothing, and a restore of the settings
// brings back no key of a role the box does not have.
func TestResetExcludedRoles(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b, _ := resetBox(t)
	read := func() []string {
		t.Helper()
		m, _, err := b.s.Mail(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return m.ResetExcluded
	}
	if _, err := b.s.AddRole(ctx, Role{Key: "night", Capabilities: []string{"read"}}, 0); err != nil {
		t.Fatal(err)
	}
	mailOn(t, b.s, func(m *Mail) { m.ResetExcluded = []string{"night", "viewer"} })
	dir := backupDir(t, b.s)
	if err := b.s.DeleteRole(ctx, "night", 0); err != nil {
		t.Fatal(err)
	}
	if got := read(); !slices.Equal(got, []string{"viewer"}) {
		t.Errorf("after the role's removal: %v", got)
	}
	restoreScopes(t, b.s, dir, false, ScopeSettings)
	if got := read(); !slices.Equal(got, []string{"viewer"}) {
		t.Errorf("after the restore: %v", got)
	}
}
