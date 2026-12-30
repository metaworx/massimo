// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

// untold is the step that waits to be told, "" for none, and the setting's
// value.
func untold(t *testing.T, s *Store) (UntoldInvalidation, string) {
	t.Helper()
	u, value, ok, err := s.InvalidationUntold(context.Background())
	if err != nil || ok != (value != "") {
		t.Fatal(ok, value, err)
	}
	return u, value
}

// Each step writes what is to be told, the larger one staying, and a plan
// writes nothing.
func TestInvalidationUntoldSteps(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	if _, err := b.s.InvalidationPlan(ctx, StepKeys, theSettingsToken); err != nil {
		t.Fatal(err)
	}
	if _, value := untold(t, b.s); value != "" {
		t.Fatalf("a plan wrote %s", value)
	}
	if _, err := b.s.EndAllSessions(ctx); err != nil {
		t.Fatal(err)
	}
	if u, _ := untold(t, b.s); u.Step != StepSessions || u.At.IsZero() || u.By != 0 {
		t.Errorf("sessions: %+v", u)
	}
	by := b.users["anna"].ID
	if _, err := b.s.RemoveAllPasswords(ctx, func(Invalidation) (AuditEntry, []Event) {
		return AuditEntry{Action: "auth.remove_passwords", EffectiveUserID: by}, nil
	}); err != nil {
		t.Fatal(err)
	}
	u, held := untold(t, b.s)
	if u.Step != StepPasswords || u.By != by {
		t.Errorf("passwords: %+v", u)
	}
	if _, err := b.s.EndAllSessions(ctx); err != nil {
		t.Fatal(err)
	}
	if _, value := untold(t, b.s); value != held {
		t.Errorf("a smaller step replaced it: %s", value)
	}
	if _, err := b.s.EndAllKeys(ctx, theSettingsToken); err != nil {
		t.Fatal(err)
	}
	if u, _ := untold(t, b.s); u.Step != StepKeys {
		t.Errorf("keys: %+v", u)
	}
}

// The mails are queued and the setting cleared together: neither where the
// setting is another by now, and a refused mail keeps no other back.
func TestToldInvalidation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	if _, err := b.s.EndAllSessions(ctx); err != nil {
		t.Fatal(err)
	}
	_, value := untold(t, b.s)
	now := time.Now()
	mail := func(refuse bool) QueuedMail {
		return QueuedMail{Mail: OutboxMail{MessageID: "<one@example.org>", Kind: NoticeInvalidated, Class: MailNotice, Recipient: "vera@example.org",
			UserID: b.users["vera"].ID, GiveUp: now.Add(time.Hour), NextTry: now, Created: now}, Body: "{}", Since: now.Add(-time.Hour),
			Admit: func([]OutboxMail) error {
				if refuse {
					return errors.New("refused")
				}
				return nil
			}}
	}
	queued := func() int { return b.count(t, `SELECT count(*) FROM mail_outbox`) }

	refused, done, err := b.s.ToldInvalidation(ctx, value+" ", []QueuedMail{mail(false)})
	if err != nil || done || len(refused) != 0 || queued() != 0 {
		t.Fatalf("another value: %v %v %v, %d rows", refused, done, err, queued())
	}
	refused, done, err = b.s.ToldInvalidation(ctx, value, []QueuedMail{mail(true), mail(false)})
	if err != nil || !done || len(refused) != 1 || refused[0] != 0 || queued() != 1 {
		t.Fatalf("told: %v %v %v, %d rows", refused, done, err, queued())
	}
	if _, left := untold(t, b.s); left != "" {
		t.Errorf("left: %s", left)
	}
	if _, done, err := b.s.ToldInvalidation(ctx, value, []QueuedMail{mail(false)}); err != nil || done || queued() != 1 {
		t.Errorf("twice: %v %v, %d rows", done, err, queued())
	}
}

// No restore brings a step to be told, and none takes one away.
func TestRestoreLeavesUntoldInvalidation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	without := backupDir(t, b.s)
	if _, err := b.s.EndAllSessions(ctx); err != nil {
		t.Fatal(err)
	}
	with := backupDir(t, b.s)

	fresh := open(t, t.TempDir())
	restoreScopes(t, fresh, with, ScopeUsers, ScopeSettings)
	if _, value := untold(t, fresh); value != "" {
		t.Errorf("brought: %s", value)
	}
	_, held := untold(t, b.s)
	restoreScopes(t, b.s, without, ScopeSettings)
	if _, value := untold(t, b.s); value != held {
		t.Errorf("after a restore of a backup without: %q, want %q", value, held)
	}
}
