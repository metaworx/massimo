// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// What rows from before, and writes of an older binary, leave of a user's
// address, and a provider that becomes another (AP Mail v1.0, Block 6).

import (
	"testing"
	"time"
)

// An address verified before the change time was stored changed when it was
// verified, and SettledAt is never zero for it.
func TestMailChangeTimeOfAnEarlierVerification(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	dir := t.TempDir()
	old, err := Open(dir, Options{Logger: quiet(), migrations: migrationsUpTo(t, 313), readerVersion: 313})
	if err != nil {
		t.Fatal(err)
	}
	ann := annUser(t, old)
	at := time.Date(2026, 11, 1, 8, 0, 0, 0, time.UTC)
	if _, err := old.db.ExecContext(ctx, `UPDATE users SET email = 'ann@example.org', email_verified_at = ? WHERE id = ?`, formatTime(at), ann.ID); err != nil {
		t.Fatal(err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	s := open(t, dir)
	e := addressNow(t, s, ann.ID)
	if !e.ChangedSince().Equal(at) || !e.SettledAt().Equal(at) {
		t.Errorf("changed %v, settled %v", e.ChangedSince(), e.SettledAt())
	}
	later := at.Add(time.Hour)
	if got := (UserEmail{VerifiedAt: later, ChangedAt: at}).SettledAt(); !got.Equal(later) {
		t.Errorf("a later verification: %v", got)
	}
}

// An identity unlinked by a write that knows no tie to the address, as an
// older binary's, takes the address at the next sweep.
func TestMailSweepDropsAnAddressLeftByAnOlderBinary(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	ann := annUser(t, s)
	if !vouch(t, s, ann.ID, "ann@example.org", 0) {
		t.Fatal("not taken")
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE user_identities SET deleted_at = ?`, s.nowText()); err != nil {
		t.Fatal(err)
	}
	if err := s.DropUnvouched(ctx); err != nil {
		t.Fatal(err)
	}
	if e := addressNow(t, s, ann.ID); e.Email != "" || e.Identity != 0 || e.Old != "ann@example.org" || e.OldIdentity != 0 || !e.Removed {
		t.Errorf("after the sweep: %+v", e)
	}
}

// A provider given another issuer or client id stops vouching for the
// addresses it verified, which the action may remove; any other change of it
// leaves them tied.
func TestMailProviderThatBecomesAnotherTakesItsAddresses(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	for what, c := range map[string]struct {
		change func(*AuthProvider)
		gone   bool
	}{
		"another name":   {func(p *AuthProvider) { p.Name = "Renamed" }, false},
		"another issuer": {func(p *AuthProvider) { p.Issuer = "https://other.example.org" }, true},
		"another client": {func(p *AuthProvider) { p.ClientID = "another" }, true},
	} {
		t.Run(what, func(t *testing.T) {
			t.Parallel()
			s := open(t, t.TempDir())
			ann := annUser(t, s)
			if !vouch(t, s, ann.ID, "ann@example.org", 0) {
				t.Fatal("not taken")
			}
			if _, err := s.UpdateProvider(ctx, "idp", func(p *AuthProvider) error { c.change(p); return nil }, 0, AddressRemove); err != nil {
				t.Fatal(err)
			}
			if e := addressNow(t, s, ann.ID); (e.Email == "") != c.gone || (e.Old != "") != c.gone {
				t.Errorf("after the change: %+v", e)
			}
		})
	}
}
