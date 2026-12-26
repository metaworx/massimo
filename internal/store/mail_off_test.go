// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"
)

// mailOn sets up mail, switched on.
func mailOn(t *testing.T, s *Store, change ...func(*Mail)) {
	t.Helper()
	if _, _, err := s.SetMail(context.Background(), func(m *Mail) error {
		m.On, m.Host, m.From = true, "smtp.example.org", "massimo@example.org"
		for _, c := range change {
			c(m)
		}
		return nil
	}, nil, 0); err != nil {
		t.Fatal(err)
	}
}

func restoreScopes(t *testing.T, s *Store, dir string, dry bool, scopes ...string) {
	t.Helper()
	if _, err := s.Restore(context.Background(), RestoreSelection{Scopes: scopes, Source: dir, DryRun: dry}); err != nil {
		t.Fatal(err)
	}
}

func mailState(t *testing.T, s *Store) (on, off bool) {
	t.Helper()
	m, _, err := s.Mail(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	r, err := s.MailRestore(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return m.On, r.Off
}

// A restore of the users switches mail off, whatever the restored settings
// say, until it is lifted; no later restore of the settings removes that.
// The mails that wait with a link go, their links removed by the restore.
func TestRestoreSwitchesMailOff(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newRestoreBox(t)
	bob := userWithAddress(t, b.s, "bob")
	without := backupDir(t, b.s) // mail not set up
	mailOn(t, b.s)
	queueIn(t, b.s, bob.ID, "bob@example.org", "notice")
	queueIn(t, b.s, bob.ID, "bob@example.org", "link", func(m *OutboxMail) {
		m.Kind, m.Class, m.Expires = LinkVerify, MailNormal, b.s.Now().Add(time.Hour)
	})
	dir := backupDir(t, b.s)

	restoreScopes(t, b.s, dir, true, ScopeUsers, ScopeSettings)
	if on, off := mailState(t, b.s); !on || off {
		t.Fatalf("a dry run: on %v, off by it %v", on, off)
	}
	restoreScopes(t, b.s, dir, false, ScopeSettings)
	if on, off := mailState(t, b.s); !on || off {
		t.Fatalf("a restore without the users: on %v, off by it %v", on, off)
	}
	restoreScopes(t, b.s, dir, false, ScopeUsers, ScopeSettings)
	if on, off := mailState(t, b.s); on || !off {
		t.Fatalf("after the restore: on %v, off by it %v", on, off)
	}
	if got := subjectsOf(t, b.s); len(got) != 1 || got[0] != "notice" {
		t.Errorf("waiting %v", got)
	}
	restoreScopes(t, b.s, dir, false, ScopeSettings)
	if _, off := mailState(t, b.s); !off {
		t.Error("a later restore of the settings lifted it")
	}

	at := b.s.Now().Add(100 * time.Hour)
	if lifted, err := b.s.LiftMailRestore(ctx, at, 0); err != nil || !lifted {
		t.Fatal(lifted, err)
	}
	rows, err := b.s.QueuedMail(ctx)
	if err != nil || len(rows) != 1 || rows[0].GiveUp.Sub(at.Add(MailGiveUp)).Abs() > time.Second {
		t.Errorf("after the lift: %+v %v", rows, err)
	}
	if lifted, err := b.s.LiftMailRestore(ctx, at, 0); err != nil || lifted {
		t.Error("lifted twice", lifted, err)
	}

	// no smarthost and sender: nothing to switch, and the hold is marked
	// all the same, for mail that is set up later
	dst := open(t, t.TempDir())
	restoreScopes(t, dst, without, false, ScopeUsers)
	if _, off := mailState(t, dst); !off {
		t.Error("no mark with mail not set up")
	}
}

// Users and then the settings restored from one backup, in two restores:
// the settings bring mail on, and the mark of the first holds.
func TestRestoreUsersThenSettingsKeepsMailHeld(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	mailOn(t, b.s)
	dir := backupDir(t, b.s)
	dst := open(t, t.TempDir())
	restoreScopes(t, dst, dir, false, ScopeUsers)
	restoreScopes(t, dst, dir, false, ScopeSettings)
	if on, off := mailState(t, dst); !on || !off {
		t.Errorf("after the two restores: on %v, held %v", on, off)
	}
}

// A restore cancels what waits for an address its restored user does not get
// security notices at: one confirmed after the backup would get it when mail
// is switched on.
func TestRestoreCancelsMailToAnAddressNoLongerTheirs(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	mailOn(t, b.s)
	bob := userWithAddress(t, b.s, "bob")
	dir := backupDir(t, b.s)
	if _, err := b.s.db.Exec(`UPDATE users SET email = 'attacker@example.org' WHERE id = ?`, bob.ID); err != nil {
		t.Fatal(err)
	}
	queueIn(t, b.s, bob.ID, "attacker@example.org", "to the other")
	queueIn(t, b.s, bob.ID, "bob@example.org", "to bob")
	restoreScopes(t, b.s, dir, false, ScopeUsers)
	if got := subjectsOf(t, b.s); !slices.Equal(got, []string{"to bob"}) {
		t.Errorf("waiting %v", got)
	}
}

// With the security notices switched off, a restore brings none over and
// says how many it left.
func TestRestoreNoticesSwitchedOff(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	bob := userWithAddress(t, b.s, "bob")
	queueIn(t, b.s, bob.ID, "bob@example.org", "waiting")
	dir := backupDir(t, b.s)
	var logged strings.Builder
	dst := open(t, t.TempDir())
	dst.log = slog.New(slog.NewTextHandler(&logged, nil))
	mailOn(t, dst, func(m *Mail) { m.NoticesOff = true })
	restoreScopes(t, dst, dir, false, ScopeUsers)
	if n := rows(t, dst, "mail_outbox"); n != 0 {
		t.Errorf("%d brought", n)
	}
	if got := logged.String(); !strings.Contains(got, "queued=0 left=1") {
		t.Errorf("the log: %s", got)
	}
}
