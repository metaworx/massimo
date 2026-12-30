// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"errors"
	"testing"
	"time"
)

// untold is the step that waits to be told, "" for none, and the version of
// its record, 0 for none.
func untold(t *testing.T, s *Store) (UntoldInvalidation, int64) {
	t.Helper()
	u, version, ok, err := s.InvalidationUntold(context.Background())
	if err != nil || ok != (version != 0) {
		t.Fatal(ok, version, err)
	}
	return u, version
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
	if u, version := untold(t, b.s); version != 0 {
		t.Fatalf("a plan wrote %+v", u)
	}
	if _, err := b.s.EndAllSessions(ctx); err != nil {
		t.Fatal(err)
	}
	if u, _ := untold(t, b.s); u.Step != StepSessions || u.At.IsZero() {
		t.Errorf("sessions: %+v", u)
	}
	if _, err := b.s.RemoveAllPasswords(ctx); err != nil {
		t.Fatal(err)
	}
	u, held := untold(t, b.s)
	if u.Step != StepPasswords {
		t.Errorf("passwords: %+v", u)
	}
	if _, err := b.s.EndAllSessions(ctx); err != nil {
		t.Fatal(err)
	}
	if u, version := untold(t, b.s); version != held {
		t.Errorf("a smaller step replaced it: %+v", u)
	}
	if _, err := b.s.EndAllKeys(ctx, theSettingsToken); err != nil {
		t.Fatal(err)
	}
	if u, _ := untold(t, b.s); u.Step != StepKeys {
		t.Errorf("keys: %+v", u)
	}
}

// The mails are queued and the setting cleared together: neither where the
// record was written again since, or is gone, and a refused mail keeps no
// other back.
func TestToldInvalidation(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newInvalidateBox(t)
	if _, err := b.s.EndAllSessions(ctx); err != nil {
		t.Fatal(err)
	}
	_, read := untold(t, b.s)
	// a step run after the read writes the record again
	if _, err := b.s.RemoveAllPasswords(ctx); err != nil {
		t.Fatal(err)
	}
	_, version := untold(t, b.s)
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

	refused, done, err := b.s.ToldInvalidation(ctx, read, []QueuedMail{mail(false)})
	if err != nil || done || len(refused) != 0 || queued() != 0 {
		t.Fatalf("written again: %v %v %v, %d rows", refused, done, err, queued())
	}
	refused, done, err = b.s.ToldInvalidation(ctx, version, []QueuedMail{mail(true), mail(false)})
	if err != nil || !done || len(refused) != 1 || refused[0] != 0 || queued() != 1 {
		t.Fatalf("told: %v %v %v, %d rows", refused, done, err, queued())
	}
	if u, left := untold(t, b.s); left != 0 {
		t.Errorf("left: %+v", u)
	}
	if _, done, err := b.s.ToldInvalidation(ctx, version, []QueuedMail{mail(false)}); err != nil || done || queued() != 1 {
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
	if u, version := untold(t, fresh); version != 0 {
		t.Errorf("brought: %+v", u)
	}
	_, held := untold(t, b.s)
	restoreScopes(t, b.s, without, ScopeSettings)
	if u, version := untold(t, b.s); version != held {
		t.Errorf("after a restore of a backup without: %+v, version %d, want %d", u, version, held)
	}
}
