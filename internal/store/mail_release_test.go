// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The corners of the change time, of the release link of the address before
// and of a confirmation's count (user_email_release.go, mail_resets.go; AP
// Mail v1.0, Block 6).

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// releaseLinks counts the release links of the store.
func releaseLinks(t *testing.T, s *Store) int {
	t.Helper()
	var n int
	if err := s.db.QueryRowContext(t.Context(), `SELECT count(*) FROM mail_links WHERE kind = ?`, LinkRelease).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// plantRelease makes a release link of the user's to address.
func plantRelease(t *testing.T, s *Store, userID int64, address string) {
	t.Helper()
	if err := s.NewMailLink(t.Context(), LinkHash("release "+address), LinkRelease, userID, address, s.Now().Add(time.Hour), s.Now()); err != nil {
		t.Fatal(err)
	}
}

// openClock is a store whose clock stands still but where the test moves it.
func openClock(t *testing.T) (*Store, *time.Time) {
	t.Helper()
	at := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	s, err := Open(t.TempDir(), Options{Logger: quiet(), Now: func() time.Time { return at }})
	if err != nil {
		t.Fatal(err)
	}
	testkit.Cleanup(t, func() { s.Close() })
	return s, &at
}

// The change time never moves back, a change at an earlier clock included.
func TestMailChangeTimeNeverMovesBack(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ann := annUser(t, s)
	verifyBy(t, s, ann.ID, "a@example.org", s.Now())
	was := addressNow(t, s, ann.ID).ChangedSince()
	if _, err := s.SetEmail(t.Context(), ann.ID, "", was.Add(-time.Hour), 0); err != nil {
		t.Fatal(err)
	}
	if e := addressNow(t, s, ann.ID); !e.ChangedSince().Equal(was) {
		t.Errorf("changed %v, was %v", e.ChangedSince(), was)
	}
}

// A change voids the release link of the change before also on the way back
// to the address before: the one replaced is the address before then, and a
// link is due for it.
func TestMailChangeBackVoidsTheReleaseLink(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ann := annUser(t, s)
	verifyBy(t, s, ann.ID, "a@example.org", s.Now())
	verifyBy(t, s, ann.ID, "b@example.org", s.Now())
	plantRelease(t, s, ann.ID, "a@example.org")
	verifyBy(t, s, ann.ID, "a@example.org", s.Now())
	if e := addressNow(t, s, ann.ID); e.Old != "b@example.org" || !e.ReleaseDue {
		t.Fatalf("back: %+v", e)
	}
	if n := releaseLinks(t, s); n != 0 {
		t.Errorf("%d release links", n)
	}
}

// A provider's address that goes with its identity is a change: the time
// moves, the release link of before is void, and one is due for the address
// before, which gets the notices alone.
func TestMailUnlinkIsAChange(t *testing.T) {
	t.Parallel()
	s, at := openClock(t)
	ann := annUser(t, s)
	verifyBy(t, s, ann.ID, "a@example.org", s.Now())
	setTo(t, s, ann.ID, "x@example.org")
	if !vouch(t, s, ann.ID, "x@example.org", -1) {
		t.Fatal("not taken")
	}
	identity := mailIdentityOf(t, s, ann.ID)
	before := addressNow(t, s, ann.ID).ChangedSince()
	if err := s.ReleaseHandled(t.Context(), ann.ID, before); err != nil {
		t.Fatal(err)
	}
	plantRelease(t, s, ann.ID, "a@example.org")
	*at = at.Add(time.Minute)
	if err := s.DeleteIdentity(t.Context(), ann.ID, identity); err != nil {
		t.Fatal(err)
	}
	e := addressNow(t, s, ann.ID)
	if !e.ChangedSince().After(before) || !e.ReleaseDue || e.InEffect(s.Now()) != "" || !slices.Equal(e.Receives(s.Now()), []string{"a@example.org"}) {
		t.Errorf("after the unlink: %+v, changed before %v", e, before)
	}
	if n := releaseLinks(t, s); n != 0 {
		t.Errorf("%d release links", n)
	}
}

// Another link at the provider takes the address of the one it replaces.
func TestMailReplacedLinkTakesItsAddress(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ann := annUser(t, s)
	if !vouch(t, s, ann.ID, "x@example.org", 0) {
		t.Fatal("not taken")
	}
	p, ok, err := s.Provider(t.Context(), "idp")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if _, err := s.LinkIdentity(t.Context(), ann.ID, p.ID, "another", IdentityDetails{}); err != nil {
		t.Fatal(err)
	}
	if e := addressNow(t, s, ann.ID); e.Email != "" {
		t.Errorf("after the link: %+v", e)
	}
}

// The due of a release link ends for its own change alone, and with the
// address before.
func TestMailReleaseDueEnds(t *testing.T) {
	t.Parallel()
	s, at := openClock(t)
	ann := annUser(t, s)
	verifyBy(t, s, ann.ID, "a@example.org", s.Now())
	verifyBy(t, s, ann.ID, "b@example.org", s.Now())
	first := addressNow(t, s, ann.ID).ChangedSince()
	*at = at.Add(time.Minute)
	verifyBy(t, s, ann.ID, "c@example.org", s.Now())
	if err := s.ReleaseHandled(t.Context(), ann.ID, first); err != nil {
		t.Fatal(err)
	}
	if e := addressNow(t, s, ann.ID); !e.ReleaseDue {
		t.Fatalf("an earlier change's end took the later one's due: %+v", e)
	}
	if err := s.PruneEmailOld(t.Context(), s.Now().Add(emailOldLife+time.Minute)); err != nil {
		t.Fatal(err)
	}
	if e := addressNow(t, s, ann.ID); e.Old != "" || e.ReleaseDue {
		t.Errorf("past the end: %+v", e)
	}
}

// The release link's act and its mail look at the address before again: one
// that is another, or over, is refused.
func TestMailReleaseChecksTheOldAddressAgain(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ctx := t.Context()
	ann := annUser(t, s)
	verifyBy(t, s, ann.ID, "v@example.org", s.Now())
	verifyBy(t, s, ann.ID, "a@example.org", s.Now())
	release := func(address string, at time.Time) error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback()
		return s.ReleaseOldAddress(ctx, tx, MailLink{Kind: LinkRelease, UserID: ann.ID, Address: address}, at)
	}
	for what, err := range map[string]error{
		"another address": release("w@example.org", s.Now()),
		"past its end":    release("v@example.org", s.Now().Add(emailOldLife+time.Minute)),
	} {
		if !errors.Is(err, ErrEmailChanged) {
			t.Errorf("%s: %v", what, err)
		}
	}
	queue := func(address string) error {
		now := s.Now()
		_, err := s.QueueRelease(ctx, LinkHash(address), now.Add(time.Hour), OutboxMail{MessageID: "<r@example.org>", Kind: LinkRelease, Class: MailNormal,
			Recipient: address, UserID: ann.ID, GiveUp: now.Add(time.Hour), NextTry: now, Created: now}, "body", now.Add(-24*time.Hour),
			func([]OutboxMail) error { return context.Canceled })
		return err
	}
	if err := queue("w@example.org"); !errors.Is(err, ErrEmailChanged) {
		t.Errorf("a mail to another address: %v", err)
	}
	if err := queue("v@example.org"); errors.Is(err, ErrEmailChanged) {
		t.Errorf("a mail to the address before: %v", err)
	}
}

// A mail queued in the very instant of a confirmation counts still.
func TestMailOfTheConfirmationsInstantCounts(t *testing.T) {
	t.Parallel()
	s, at := openClock(t)
	ann, ben := emailUser(t, s, "ann"), emailUser(t, s, "ben")
	sentTo(t, s, ann.ID, "x@example.org")
	verifyBy(t, s, ben.ID, "x@example.org", *at)
	if got := recentResets(t, s); len(got) != 1 || got[0] {
		t.Errorf("reset: %v", got)
	}
}

// A restore drops the address of an identity that does not vouch for it,
// and brings no confirmation's mark back.
func TestRestoreDropsUnvouchedAndKeepsNoConfirmation(t *testing.T) {
	t.Parallel()
	b := newRestoreBox(t)
	ctx := t.Context()
	bob, ok, err := b.s.User(ctx, "bob")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if !vouch(t, b.s, bob.ID, "bob@example.org", 0) {
		t.Fatal("not taken")
	}
	// the backup of a file whose identity an older binary unlinked
	if _, err := b.s.db.ExecContext(ctx, `UPDATE user_identities SET deleted_at = ? WHERE effective_user_id = ?`, b.s.nowText(), bob.ID); err != nil {
		t.Fatal(err)
	}
	dir := backupDir(t, b.s)
	if err := b.s.PruneMailResets(ctx, b.s.Now().Add(2*mailResetLife)); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir}); err != nil {
		t.Fatal(err)
	}
	if e := addressNow(t, b.s, bob.ID); e.Email != "" || e.Identity != 0 {
		t.Errorf("restored: %+v", e)
	}
	var n int
	if err := b.s.db.QueryRowContext(ctx, `SELECT count(*) FROM mail_address_resets`).Scan(&n); err != nil && !errors.Is(err, sql.ErrNoRows) || n != 0 {
		t.Errorf("%d confirmations came back: %v", n, err)
	}
}

// A restore that removes the links sends none of the mails that carry one:
// one of the integrations alone too.
func TestRestoreCancelsEveryMailWithALink(t *testing.T) {
	t.Parallel()
	for _, scope := range []string{ScopeUsers, ScopeIntegrations} {
		t.Run(scope, func(t *testing.T) {
			t.Parallel()
			b, bob := resetBox(t)
			dir := backupDir(t, b.s)
			queueReleaseTo(t, b.s, bob)
			restoreScopes(t, b.s, dir, false, scope)
			var waiting, links int
			if err := b.s.db.QueryRow(`SELECT count(*) FROM mail_outbox WHERE kind = ? AND state = ?`, LinkRelease, MailQueued).Scan(&waiting); err != nil {
				t.Fatal(err)
			}
			if err := b.s.db.QueryRow(`SELECT count(*) FROM mail_links`).Scan(&links); err != nil {
				t.Fatal(err)
			}
			if waiting != 0 || links != 0 {
				t.Errorf("%d release mails wait, %d links", waiting, links)
			}
		})
	}
}

// A release mail queued after a restore that took another key is sealed with
// that key, so that the next start opens it.
func TestQueueReleaseSealsForTheRestoredKey(t *testing.T) {
	t.Parallel()
	b, bob := resetBox(t)
	next := bytes.Repeat([]byte{7}, len(b.s.sealKey()))
	b.s.secretMu.Lock()
	b.s.replaced = next
	b.s.secretMu.Unlock()
	queueReleaseTo(t, b.s, bob)
	// as the next start holds it
	b.s.secretMu.Lock()
	b.s.secret, b.s.replaced = next, nil
	b.s.secretMu.Unlock()
	rows, err := b.s.QueuedMail(context.Background())
	if err != nil || len(rows) != 1 {
		t.Fatal(rows, err)
	}
	body, err := b.s.MailBody(context.Background(), rows[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	rows[0].Body = body
	if got, lost := b.s.OpenMailBody(rows[0]); lost || got != "body" {
		t.Errorf("the body %q, lost %v", got, lost)
	}
}

// queueReleaseTo queues a release mail of u's to an address before.
func queueReleaseTo(t *testing.T, s *Store, u User) {
	t.Helper()
	now := s.Now()
	if _, err := s.db.Exec(`UPDATE users SET email_old = 'old@example.org', email_old_until = ? WHERE id = ?`, formatTime(now.Add(24*time.Hour)), u.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.QueueRelease(context.Background(), LinkHash("release"), now.Add(time.Hour), OutboxMail{MessageID: "<r@example.org>", Kind: LinkRelease,
		Class: MailNormal, Recipient: "old@example.org", UserID: u.ID, GiveUp: now.Add(time.Hour), NextTry: now, Created: now}, "body", now.Add(-24*time.Hour),
		func([]OutboxMail) error { return nil }); err != nil {
		t.Fatal(err)
	}
}
