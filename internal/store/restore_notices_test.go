// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The backup's waiting security notices at a restore (restore_notices.go;
// AP Mail v1.0, Block 7, D27-C).

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"
)

// queueIn queues a mail of the box s about a user, its body as the server
// seals it; change edits the row.
func queueIn(t *testing.T, s *Store, userID int64, to, subject string, change ...func(*OutboxMail)) {
	t.Helper()
	now := s.Now()
	m := OutboxMail{MessageID: "<" + subject + "@example.org>", Kind: "notice_" + subject, Class: MailNotice, Recipient: to, UserID: userID,
		GiveUp: now.Add(MailGiveUp), NextTry: now, Created: now.Add(-time.Hour)}
	for _, c := range change {
		c(&m)
	}
	body, err := json.Marshal(MailContent{To: to, UserID: userID, Subject: subject, Body: "body of " + subject})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.NewMail(context.Background(), m, string(body), now, func([]OutboxMail) error { return nil }); err != nil {
		t.Fatal(err)
	}
}

// userWithAddress is the user name of s with a verified address.
func userWithAddress(t *testing.T, s *Store, name string) User {
	t.Helper()
	ctx := context.Background()
	u, ok, err := s.User(ctx, name)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		if u, err = s.AddUser(ctx, User{Name: name, Role: "heater"}, "", 0); err != nil {
			t.Fatal(err)
		}
	}
	if took, err := s.ProviderEmail(ctx, u.ID, name+"@example.org", s.Now()); err != nil || !took {
		t.Fatal(took, err)
	}
	return u
}

// subjectsOf opens the rows of s that wait and returns their subjects, each
// held to its row.
func subjectsOf(t *testing.T, s *Store) []string {
	t.Helper()
	rows, err := s.OutboxMails(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, m := range rows {
		if m.State != MailQueued {
			continue
		}
		plain, lost := s.OpenMailBody(m)
		var held MailContent
		if lost || json.Unmarshal([]byte(plain), &held) != nil || held.To != m.Recipient || held.UserID != m.UserID {
			t.Errorf("the row of %s does not open as its own: %v %+v", m.Kind, lost, held)
		}
		out = append(out, held.Subject)
	}
	slices.Sort(out)
	return out
}

// A restore of the users brings the backup's notices that are young enough,
// of the users it brings and to addresses they hold, and no other mail; with
// the backup's key or without it.
func TestRestoreBringsWaitingNotices(t *testing.T) {
	t.Parallel()
	for name, take := range map[string]bool{"this box's key": false, "the backup's key": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newRestoreBox(t)
			ctx := context.Background()
			bob := userWithAddress(t, b.s, "bob")
			cleo, dan := userWithAddress(t, b.s, "cleo"), userWithAddress(t, b.s, "dan")
			queueIn(t, b.s, bob.ID, "bob@example.org", "young")
			queueIn(t, b.s, bob.ID, "bob@example.org", "old", func(m *OutboxMail) { m.Created = m.Created.Add(-MailMaxAge) })
			queueIn(t, b.s, bob.ID, "bob@example.org", "link", func(m *OutboxMail) { m.Expires = m.Created.Add(24 * time.Hour) })
			queueIn(t, b.s, bob.ID, "bob@example.org", "reset", func(m *OutboxMail) { m.Class = MailReset })
			queueIn(t, b.s, bob.ID, "bob@example.org", "plain", func(m *OutboxMail) { m.Class = MailNormal })
			queueIn(t, b.s, bob.ID, "elsewhere@example.org", "elsewhere")
			queueIn(t, b.s, cleo.ID, "cleo@example.org", "removed")
			queueIn(t, b.s, dan.ID, "dan@example.org", "disabled")
			// gone in the backup, with their rows still queued
			if _, err := b.s.db.Exec(`UPDATE users SET deleted_at = ? WHERE id = ?`, b.s.nowText(), cleo.ID); err != nil {
				t.Fatal(err)
			}
			if _, err := b.s.db.Exec(`UPDATE users SET disabled = 1 WHERE id = ?`, dan.ID); err != nil {
				t.Fatal(err)
			}
			dir := backupDir(t, b.s)
			dst := open(t, t.TempDir())
			sel := RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir, TakeKey: take, DryRun: true}
			if _, err := dst.Restore(ctx, sel); err != nil {
				t.Fatal(err)
			}
			if got := rows(t, dst, "mail_outbox"); got != 0 {
				t.Fatalf("a dry run queued %d", got)
			}
			sel.DryRun = false
			if _, err := dst.Restore(ctx, sel); err != nil {
				t.Fatal(err)
			}
			if take {
				dst = reopen(t, dst, dir)
			}
			if got := subjectsOf(t, dst); !slices.Equal(got, []string{"young"}) {
				t.Errorf("brought %v", got)
			}
		})
	}
}

// The live rows stay as they are: a notice that the live queue holds, sent
// or waiting, is not queued again, and a restore of the settings brings
// none. A kind's bound of a day holds for what comes over.
func TestRestoreNoticesLeaveTheQueue(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	ctx := context.Background()
	bob := userWithAddress(t, b.s, "bob")
	queueIn(t, b.s, bob.ID, "bob@example.org", "sent")
	queueIn(t, b.s, bob.ID, "bob@example.org", "waiting")
	dir := backupDir(t, b.s)
	live, err := b.s.OutboxMails(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.s.MailDelivered(ctx, live[0].ID, b.s.Now()); err != nil {
		t.Fatal(err)
	}
	for _, scope := range []string{ScopeSettings, ScopeUsers} {
		if _, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{scope}, Source: dir}); err != nil {
			t.Fatal(err)
		}
		if n := rows(t, b.s, "mail_outbox"); n != 2 {
			t.Fatalf("after %s: %d rows", scope, n)
		}
	}
	if got := subjectsOf(t, b.s); !slices.Equal(got, []string{"waiting"}) {
		t.Errorf("waiting %v", got)
	}

	for range MailNoticesPerKind + 2 {
		queueIn(t, b.s, bob.ID, "bob@example.org", "many")
	}
	dir = backupDir(t, b.s)
	dst := open(t, t.TempDir())
	if _, err := dst.Restore(ctx, RestoreSelection{Scopes: []string{ScopeSettings}, Source: dir}); err != nil {
		t.Fatal(err)
	}
	if n := rows(t, dst, "mail_outbox"); n != 0 {
		t.Fatalf("the settings brought %d", n)
	}
	if _, err := dst.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir}); err != nil {
		t.Fatal(err)
	}
	if n := len(subjectsOf(t, dst)); n != MailNoticesPerKind+1 { // and "waiting"
		t.Errorf("%d brought", n)
	}
}
