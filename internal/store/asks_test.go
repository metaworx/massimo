// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The request to a manager in the store (asks.go; AP Mail v1.0, Block 8).

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// Of many claims at once one takes the day; a day later, after a time that
// lies ahead, and after a release it is taken again; a removed user takes
// none, nor does a read-only store.
func TestClaimFactorAsk(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dir := t.TempDir()
	s := open(t, dir)
	u, err := s.AddUser(ctx, User{Name: "ann", Role: RoleViewer}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	claim := func(at time.Time, want bool) {
		t.Helper()
		if got, err := s.ClaimFactorAsk(ctx, u.ID, at, 24*time.Hour); err != nil || got != want {
			t.Errorf("at %v: %v %v, want %v", at, got, err, want)
		}
	}
	var wg sync.WaitGroup
	var taken atomic.Int32
	for range 16 {
		wg.Go(func() {
			got, err := s.ClaimFactorAsk(ctx, u.ID, now, 24*time.Hour)
			if err != nil {
				t.Error(err)
			}
			if got {
				taken.Add(1)
			}
		})
	}
	wg.Wait()
	if taken.Load() != 1 {
		t.Errorf("%d of 16 claims took the day", taken.Load())
	}
	claim(now.Add(23*time.Hour), false)
	claim(now.Add(24*time.Hour), true)
	// the clock was once a month ahead
	claim(now.Add(30*24*time.Hour), true)
	claim(now.Add(25*time.Hour), true)
	// a release of another claim's time takes nothing back
	if err := s.ReleaseFactorAsk(ctx, u.ID, now); err != nil {
		t.Fatal(err)
	}
	claim(now.Add(26*time.Hour), false)
	if err := s.ReleaseFactorAsk(ctx, u.ID, now.Add(25*time.Hour)); err != nil {
		t.Fatal(err)
	}
	claim(now.Add(26*time.Hour), true)

	ro, err := OpenReadOnly(dir, Options{Logger: quiet()})
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	if got, err := ro.ClaimFactorAsk(ctx, u.ID, now.Add(72*time.Hour), 24*time.Hour); err == nil || got {
		t.Errorf("read-only: %v %v", got, err)
	}
	if _, err := s.db.Exec(`UPDATE users SET deleted_at = ? WHERE id = ?`, s.nowText(), u.ID); err != nil {
		t.Fatal(err)
	}
	claim(now.Add(72*time.Hour), false)
}

// The notice of a requested reset is bound by its kind's limit alone.
func TestNoticeFactorAskedIsReserved(t *testing.T) {
	t.Parallel()
	if !NoticeReserved(NoticeFactorAsked) {
		t.Error("the notice of a requested reset counts against the recipient's limit")
	}
}

// A restore of the users cancels the requests to managers that wait: they
// were judged against the accounts it replaces.
func TestRestoreCancelsAsks(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	ctx := context.Background()
	bob := userWithAddress(t, b.s, "bob")
	dir := backupDir(t, b.s)
	queueIn(t, b.s, bob.ID, "bob@example.org", "ask", func(m *OutboxMail) { m.Kind, m.Class = "factor_ask", MailAsk })
	queueIn(t, b.s, bob.ID, "bob@example.org", "plain", func(m *OutboxMail) { m.Kind, m.Class = "test", MailNormal })
	if _, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir}); err != nil {
		t.Fatal(err)
	}
	mails, err := b.s.OutboxMails(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range mails {
		want := MailQueued
		if m.Class == MailAsk {
			want = MailCancelled
		}
		if m.State != want {
			t.Errorf("%s: %s, want %s", m.Kind, m.State, want)
		}
	}
	if len(mails) != 2 {
		t.Errorf("%d rows", len(mails))
	}
}
