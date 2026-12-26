// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The backup's waiting security notices at a restore (restore_notices.go;
// AP Mail v1.0, Block 7, D27-C).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"
)

// queueIn queues a mail of the box s about a user, its body as the server
// seals it; change edits the row.
func queueIn(t *testing.T, s *Store, userID int64, to, subject string, change ...func(*OutboxMail)) {
	t.Helper()
	now := s.Now()
	m := OutboxMail{MessageID: "<" + subject + "@example.org>", Kind: NoticeKeyMade, Class: MailNotice, Recipient: to, UserID: userID,
		GiveUp: now.Add(MailGiveUp), NextTry: now, Created: now.Add(-time.Hour)}
	for _, c := range change {
		c(&m)
	}
	body, err := json.Marshal(MailContent{To: to, UserID: userID, Subject: subject, Body: "body of " + subject + "\n" + NoticeClosings()[0]})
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
	if took, err := s.ProviderEmail(ctx, u.ID, mailIdentityOf(t, s, u.ID), name+"@example.org", s.Now()); err != nil || !took {
		t.Fatal(took, err)
	}
	// as one confirmed by its link: a restore of the users alone takes a
	// provider's address away
	if _, err := s.db.Exec(`UPDATE users SET email_identity = NULL WHERE id = ?`, u.ID); err != nil {
		t.Fatal(err)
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
			// a disabled user is told too
			if got := subjectsOf(t, dst); !slices.Equal(got, []string{"disabled", "young"}) {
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
	queueIn(t, b.s, bob.ID, "bob@example.org", "cancelled")
	dir := backupDir(t, b.s)
	live, err := b.s.OutboxMails(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.s.MailDelivered(ctx, live[0].ID, b.s.Now()); err != nil {
		t.Fatal(err)
	}
	if err := b.s.EndMail(ctx, live[2].ID, MailCancelled, 0, 0, b.s.Now()); err != nil {
		t.Fatal(err)
	}
	for _, scope := range []string{ScopeSettings, ScopeUsers} {
		if _, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{scope}, Source: dir}); err != nil {
			t.Fatal(err)
		}
		if n := rows(t, b.s, "mail_outbox"); n != 3 {
			t.Fatalf("after %s: %d rows", scope, n)
		}
	}
	// the cancelled one waits again, as the backup has it; the sent one not
	if got := subjectsOf(t, b.s); !slices.Equal(got, []string{"cancelled", "waiting"}) {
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
	// "waiting", "cancelled" and the others are of one kind
	if n := len(subjectsOf(t, dst)); n != MailNoticesPerKind {
		t.Errorf("%d brought", n)
	}
}

// Rows older than a day count against the limits they come over under, a
// kind the server does not name and a body larger than a notice's do not
// come over, and one restore brings at most maxBrought.
func TestRestoreNoticesAreBounded(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	ctx := context.Background()
	bob := userWithAddress(t, b.s, "bob")
	aged := func(m *OutboxMail) { m.Created = m.Created.Add(-30 * time.Hour) }
	for range 12 {
		queueIn(t, b.s, bob.ID, "bob@example.org", "old", aged)
	}
	queueIn(t, b.s, bob.ID, "bob@example.org", "unknown", func(m *OutboxMail) { m.Kind = "anything_at_all" })
	queueIn(t, b.s, bob.ID, "bob@example.org", strings.Repeat("s", maxBroughtSubject+1), func(m *OutboxMail) { m.Kind = NoticeUnlocked })
	var logged strings.Builder
	restored := func() []string {
		dir := backupDir(t, b.s)
		dst := open(t, t.TempDir())
		logged.Reset()
		dst.log = slog.New(slog.NewTextHandler(&logged, nil))
		if _, err := dst.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir}); err != nil {
			t.Fatal(err)
		}
		return subjectsOf(t, dst)
	}
	if got := restored(); len(got) != MailNoticesPerKind {
		t.Errorf("brought %d: %v", len(got), got)
	}
	// what was left is counted in the log
	if !strings.Contains(logged.String(), "queued=5 left=9") {
		t.Errorf("no count: %s", logged.String())
	}
	// more users than one restore's bound holds, five each
	for i := range maxBrought/MailNoticesPerKind + 1 {
		u := userWithAddress(t, b.s, fmt.Sprintf("u%d", i))
		for range MailNoticesPerKind {
			queueIn(t, b.s, u.ID, u.Name+"@example.org", "many")
		}
	}
	if got := restored(); len(got) != maxBrought {
		t.Errorf("brought %d", len(got))
	}
}

// A restore keeps a disabled user's waiting notice and cancels its other
// mail; a kind has room beside a full one; the recipient's bound of a day
// holds over kinds; and a sealed box larger than a notice's, or a body that
// does not end as a notice does, does not come over.
func TestRestoreNoticesBoundsAndDisabled(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	ctx := context.Background()
	bob := userWithAddress(t, b.s, "bob")
	into := func(dir string) *Store {
		t.Helper()
		dst := open(t, t.TempDir())
		if _, err := dst.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir}); err != nil {
			t.Fatal(err)
		}
		return dst
	}
	kind := func(k string) func(*OutboxMail) { return func(m *OutboxMail) { m.Kind = k } }
	for range MailNoticesPerKind + 1 {
		queueIn(t, b.s, bob.ID, "bob@example.org", "many")
	}
	queueIn(t, b.s, bob.ID, "bob@example.org", "other", kind(NoticeUnlocked))
	if got := subjectsOf(t, into(backupDir(t, b.s))); len(got) != MailNoticesPerKind+1 || !slices.Contains(got, "other") {
		t.Errorf("a kind beside a full one: %v", got)
	}

	for _, k := range []string{NoticeKeyRekeyed, NoticeFactorOn, NoticeFactorRenewed, NoticeRecoveryUsed} {
		for range MailNoticesPerKind {
			queueIn(t, b.s, bob.ID, "bob@example.org", "n", kind(k))
		}
	}
	if got := subjectsOf(t, into(backupDir(t, b.s))); len(got) != MailNoticesPerRecipient {
		t.Errorf("the recipient's day: %d", len(got))
	}

	cleo := userWithAddress(t, b.s, "cleo")
	queueContent(t, b.s, MailContent{To: "cleo@example.org", UserID: cleo.ID, ToName: strings.Repeat("n", maxBroughtBox), Subject: "box", Body: NoticeClosings()[0]})
	queueContent(t, b.s, MailContent{To: "cleo@example.org", UserID: cleo.ID, Subject: "open", Body: "no closing line"})
	queueContent(t, b.s, MailContent{To: "cleo@example.org", UserID: cleo.ID, Subject: "german", Body: "x\n" + NoticeClosings()[1]})
	got := subjectsOf(t, into(backupDir(t, b.s)))
	if slices.Contains(got, "box") || slices.Contains(got, "open") || !slices.Contains(got, "german") {
		t.Errorf("by size and closing line: %v", got)
	}

	// the live queue's own: a disabled user's notice stays, its link goes
	dan := userWithAddress(t, b.s, "dan")
	dir := backupDir(t, b.s)
	live := open(t, t.TempDir())
	if _, err := live.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir}); err != nil {
		t.Fatal(err)
	}
	here, ok, err := live.User(ctx, "dan")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	queueIn(t, live, here.ID, "dan@example.org", "notice")
	queueIn(t, live, here.ID, "dan@example.org", "link", func(m *OutboxMail) { m.Class = MailNormal })
	if _, err := b.s.db.Exec(`UPDATE users SET disabled = 1 WHERE id = ?`, dan.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := live.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: backupDir(t, b.s)}); err != nil {
		t.Fatal(err)
	}
	if u, _, err := live.User(ctx, "dan"); err != nil || !u.Disabled {
		t.Fatal(u.Disabled, err)
	}
	waiting := subjectsOf(t, live)
	if !slices.Contains(waiting, "notice") || slices.Contains(waiting, "link") {
		t.Errorf("a disabled user's: %v", waiting)
	}
}

// queueContent queues a waiting notice of c.
func queueContent(t *testing.T, s *Store, c MailContent) {
	t.Helper()
	now := s.Now()
	body, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.NewMail(context.Background(), OutboxMail{MessageID: "<" + c.Subject + "@example.org>", Kind: NoticeUnlocked, Class: MailNotice,
		Recipient: c.To, UserID: c.UserID, GiveUp: now.Add(MailGiveUp), NextTry: now, Created: now}, string(body), now,
		func([]OutboxMail) error { return nil }); err != nil {
		t.Fatal(err)
	}
}

// A full queue of notices keeps the backup's ordinary notice out, and not
// one that tells of a takeover.
func TestRestoreNoticesIntoAFullQueue(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	ctx := context.Background()
	bob := userWithAddress(t, b.s, "bob")
	queueIn(t, b.s, bob.ID, "bob@example.org", "ordinary")
	queueIn(t, b.s, bob.ID, "bob@example.org", "takeover", func(m *OutboxMail) { m.Kind = NoticePasswordChanged })
	dir := backupDir(t, b.s)
	dst := open(t, t.TempDir())
	for range 2 * MailNoticesPerDay {
		queueIn(t, dst, 0, "other@example.org", "waits")
	}
	if _, err := dst.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir}); err != nil {
		t.Fatal(err)
	}
	got := subjectsOf(t, dst)
	if !slices.Contains(got, "takeover") || slices.Contains(got, "ordinary") {
		t.Errorf("brought %v", slices.Compact(got))
	}
}

// Once a restore gave the store another key, another is refused until the
// next start, with or without taking a key.
func TestRestoreAfterAnotherKeyWaitsForTheStart(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	ctx := context.Background()
	userWithAddress(t, b.s, "bob")
	dir := backupDir(t, b.s)
	dst := open(t, t.TempDir())
	sel := RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir, TakeKey: true}
	if _, err := dst.Restore(ctx, sel); err != nil {
		t.Fatal(err)
	}
	for name, again := range map[string]RestoreSelection{
		"without the key": {Scopes: []string{ScopeSettings}, Source: dir},
		"with it":         sel,
		"a dry run":       {Scopes: []string{ScopeUsers}, Source: dir, DryRun: true},
	} {
		if _, err := dst.Restore(ctx, again); !errors.Is(err, ErrRestoreKeyHeld) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := reopen(t, dst, dir).Restore(ctx, RestoreSelection{Scopes: []string{ScopeSettings}, Source: dir}); err != nil {
		t.Errorf("after a start: %v", err)
	}
}

// A restore brings a waiting notice of each of the further events.
func TestRestoreNoticesOfTheFurtherKinds(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	bob := userWithAddress(t, b.s, "bob")
	kinds := []string{NoticeUserDisabled, NoticeUserEnabled, NoticeRoleRaised, NoticeRoleLowered, NoticeProviderFactorOff,
		NoticeProviderFactorOn, NoticeKeyWidened, NoticeProviderChanged, NoticeSessionsEnded, NoticeRestored,
		NoticeUserEndLater, NoticeScopeCleared, NoticeBoundCleared, NoticeAddressReleased,
		NoticeNoticesOff, NoticeNoticesOn}
	for _, kind := range kinds {
		queueIn(t, b.s, bob.ID, "bob@example.org", kind, func(m *OutboxMail) { m.Kind = kind })
	}
	// the mail with the link to the old address is no notice
	queueIn(t, b.s, bob.ID, "bob@example.org", "release", func(m *OutboxMail) { m.Kind, m.Class = LinkRelease, MailNormal })
	dst := open(t, t.TempDir())
	if _, err := dst.Restore(context.Background(), RestoreSelection{Scopes: []string{ScopeUsers}, Source: backupDir(t, b.s)}); err != nil {
		t.Fatal(err)
	}
	got := subjectsOf(t, dst)
	slices.Sort(got)
	slices.Sort(kinds)
	if !slices.Equal(got, kinds) {
		t.Errorf("brought %v, want %v", got, kinds)
	}
}

// A restore that leaves an address without its provider's account says so in
// its report, for the notices: the addresses before and after.
func TestRestoreReportsUntiedAddresses(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	ctx := context.Background()
	bob, _, err := b.s.User(ctx, "bob")
	if err != nil {
		t.Fatal(err)
	}
	if bob.ID == 0 {
		if bob, err = b.s.AddUser(ctx, User{Name: "bob", Role: "heater"}, "", 0); err != nil {
			t.Fatal(err)
		}
	}
	if took, err := b.s.ProviderEmail(ctx, bob.ID, mailIdentityOf(t, b.s, bob.ID), "bob@example.org", b.s.Now()); err != nil || !took {
		t.Fatal(took, err)
	}
	// the identity unlinked as an older binary does it, the row alone: the
	// backup has the address and no account that vouches for it
	if _, err := b.s.db.Exec(`UPDATE user_identities SET deleted_at = '2026-01-01T00:00:00Z' WHERE id = ?`, mailIdentityOf(t, b.s, bob.ID)); err != nil {
		t.Fatal(err)
	}
	dst := open(t, t.TempDir())
	report, err := dst.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: backupDir(t, b.s)})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Untied) != 1 {
		t.Fatalf("untied: %+v", report.Untied)
	}
	u := report.Untied[0]
	if u.Was.Verified() != "bob@example.org" || u.Was.Identity == 0 || u.Is.Verified() != "" || u.Is.OldAt(dst.Now()) != "bob@example.org" {
		t.Errorf("was %+v, is %+v", u.Was, u.Is)
	}
}
