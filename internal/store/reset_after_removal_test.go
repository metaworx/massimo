// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// The mark of a removal of all passwords for a reset by mail
// (reset_after_removal.go; AP IncidentTools v1.4, Block 13).

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/testkit"
)

// markOf is the mark of the user as its row holds it: the removal's time and
// the cut-off, "" for none.
func markOf(t *testing.T, s *Store, name string) (removed, before string) {
	t.Helper()
	var r, b sql.NullString
	if err := s.db.QueryRowContext(context.Background(), `SELECT reset_removed_at, reset_before FROM users WHERE name = ?`, name).Scan(&r, &b); err != nil {
		t.Fatal(err)
	}
	return r.String, b.String
}

// marked are the names of the users that hold a mark.
func marked(t *testing.T, s *Store) []string {
	t.Helper()
	rows, err := s.db.QueryContext(context.Background(), `SELECT name FROM users WHERE reset_removed_at IS NOT NULL ORDER BY name`)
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

// newResetStore is a store on a clock of the test's with the users of names,
// each a viewer with a password.
func newResetStore(t *testing.T, names ...string) (*Store, *testkit.Clock) {
	t.Helper()
	clock := testkit.NewClock(time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC))
	s := openClockedAt(t, clock.Now)
	for _, name := range names {
		if _, err := s.AddUser(context.Background(), User{Name: name, Role: RoleViewer}, name+"'s secret", 0); err != nil {
			t.Fatal(err)
		}
	}
	return s, clock
}

// The passwords' step marks every user whose password it takes and no other,
// with the removal's time and the cut-off of 30 days before it; the sessions'
// step marks nobody, a plan writes nothing, and the spared user has none.
func TestRemovalMarksForReset(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, clock := newResetStore(t, "ann", "bob")
	if _, err := s.AddUser(ctx, User{Name: "none", Role: RoleViewer}, "", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.EndAllSessions(ctx); err != nil {
		t.Fatal(err)
	}
	plan, err := s.InvalidationPlan(ctx, StepPasswords, "")
	if err != nil || len(plan.Reset) != 2 || plan.ResetOn {
		t.Fatalf("plan: %d %v %v", len(plan.Reset), plan.ResetOn, err)
	}
	if got := marked(t, s); len(got) != 0 {
		t.Fatalf("a plan or the sessions' step marked %v", got)
	}
	done, err := s.RemoveAllPasswords(ctx)
	if err != nil {
		t.Fatal(err)
	}
	at := clock.Now()
	if got := marked(t, s); !slices.Equal(got, []string{"ann", "bob"}) {
		t.Errorf("marked %v", got)
	}
	if removed, before := markOf(t, s, "ann"); removed != formatTime(at) || before != formatTime(at.Add(-ResetCutOff)) {
		t.Errorf("mark %q %q", removed, before)
	}
	if !done.ResetBefore.Equal(at.Add(-ResetCutOff)) || len(done.Reset) != 2 || !done.Reset[0].ResetBefore.Equal(done.ResetBefore) {
		t.Errorf("done: %v %d", done.ResetBefore, len(done.Reset))
	}

	s2, _ := newResetStore(t, "ann", "bob")
	bob, _, err := s2.User(ctx, "bob")
	if err != nil {
		t.Fatal(err)
	}
	pw, err := s2.TypedPassword(ctx, "a new secret 1")
	if err != nil {
		t.Fatal(err)
	}
	// only an owner is spared
	if _, err := s2.UpdateUser(ctx, "bob", func(u *User) error { u.Role = RoleOwner; return nil }, 0); err != nil {
		t.Fatal(err)
	}
	session, _, err := s2.AddToken(ctx, bob.ID, TokenSession, "bob's browser", time.Now().Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s2.RemoveAllPasswordsSparing(ctx, Spare{Session: session.ID, User: bob.ID, Password: &pw, Reset: ResetChoice{Off: true}}); err != nil {
		t.Fatal(err)
	}
	if got := marked(t, s2); !slices.Equal(got, []string{"ann"}) {
		t.Errorf("with bob spared: marked %v", got)
	}
	if _, before := markOf(t, s2, "ann"); before != "" {
		t.Errorf("off: cut-off %q", before)
	}
}

// A user marked before and still without a password is marked anew by the
// stricter choice: off over a date, an earlier date over a later one.
func TestRemovalStricterChoiceHolds(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	day := func(n int) time.Time { return time.Date(2026, 11, n, 0, 0, 0, 0, time.UTC) }
	for i, c := range []struct {
		first, second ResetChoice
		want          time.Time // zero for off
	}{
		{ResetChoice{Before: day(10)}, ResetChoice{Before: day(20)}, day(10)},
		{ResetChoice{Before: day(20)}, ResetChoice{Before: day(10)}, day(10)},
		{ResetChoice{Before: day(10)}, ResetChoice{Off: true}, time.Time{}},
		{ResetChoice{Off: true}, ResetChoice{Before: day(10)}, time.Time{}},
		{ResetChoice{Off: true}, ResetChoice{}, time.Time{}},
	} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			s, clock := newResetStore(t, "ann", "bob")
			if _, err := s.RemoveAllPasswordsChoosing(ctx, c.first); err != nil {
				t.Fatal(err)
			}
			// bob has a password again: the second removal's choice is his
			if err := s.SetPassword(ctx, "bob", "another secret", 0); err != nil {
				t.Fatal(err)
			}
			clock.Add(time.Hour)
			if _, err := s.EndAllKeysChoosing(ctx, "", c.second); err != nil {
				t.Fatal(err)
			}
			want := ""
			if !c.want.IsZero() {
				want = formatTime(c.want)
			}
			if removed, before := markOf(t, s, "ann"); removed != formatTime(clock.Now()) || before != want {
				t.Errorf("ann: %q %q, want %q", removed, before, want)
			}
			bobs := ""
			if cut := c.second.cutOff(clock.Now()); !cut.IsZero() {
				bobs = formatTime(cut)
			}
			if _, before := markOf(t, s, "bob"); before != bobs {
				t.Errorf("bob: %q, want %q", before, bobs)
			}
		})
	}
}

// The mark goes with every new password and with a removal of that one user's
// password on purpose; a one-time code leaves it.
func TestResetMarkGoes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	id := func(t *testing.T, s *Store) int64 {
		t.Helper()
		u, _, err := s.User(ctx, "ann")
		if err != nil {
			t.Fatal(err)
		}
		return u.ID
	}
	for name, c := range map[string]struct {
		act   func(t *testing.T, s *Store) error
		stays bool
	}{
		"a typed password": {func(t *testing.T, s *Store) error { return s.SetPassword(ctx, "ann", "another secret", 0) }, false},
		"a record": {func(t *testing.T, s *Store) error {
			record, err := s.opaqueRecordFor(ctx, "ann", "another secret")
			if err != nil {
				return err
			}
			return s.SetOpaqueRecord(ctx, "ann", record, OpaqueKSF, 0)
		}, false},
		"removed on purpose": {func(t *testing.T, s *Store) error { return s.SetPassword(ctx, "ann", "", 0) }, false},
		"made key only":      {func(t *testing.T, s *Store) error { _, err := s.SetKeyOnly(ctx, "ann", 0, nil); return err }, false},
		"a reset": {func(t *testing.T, s *Store) error {
			pw, err := s.TypedPassword(ctx, "another secret")
			if err != nil {
				return err
			}
			ann := id(t, s) // read before: the transaction holds the one connection
			tx, err := s.db.BeginTx(ctx, nil)
			if err != nil {
				return err
			}
			defer tx.Rollback()
			if _, err := s.ResetPasswordIn(ctx, tx, ann, pw); err != nil {
				return err
			}
			return tx.Commit()
		}, false},
		"a rename with a password": {func(t *testing.T, s *Store) error {
			_, err := s.RenameUser(ctx, "ann", "ann2", "another secret", 0)
			return err
		}, false},
		"a rename without":   {func(t *testing.T, s *Store) error { _, err := s.RenameUser(ctx, "ann", "ann2", "", 0); return err }, false},
		"a one-time code":    {func(t *testing.T, s *Store) error { _, _, err := s.GivePasswordCode(ctx, id(t, s), 0); return err }, true},
		"another's password": {func(t *testing.T, s *Store) error { return s.SetPassword(ctx, "bob", "another secret", 0) }, true},
		"the sessions' step": {func(t *testing.T, s *Store) error { _, err := s.EndAllSessions(ctx); return err }, true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, _ := newResetStore(t, "ann", "bob")
			if _, err := s.RemoveAllPasswords(ctx); err != nil {
				t.Fatal(err)
			}
			_, was := markOf(t, s, "ann")
			if err := c.act(t, s); err != nil {
				t.Fatal(err)
			}
			now := "ann"
			if _, ok, _ := s.User(ctx, "ann2"); ok {
				now = "ann2"
			}
			want := ""
			if c.stays {
				want = was
			}
			if removed, before := markOf(t, s, now); before != want || (removed != "") != c.stays {
				t.Errorf("mark %q %q, stays %v", removed, before, c.stays)
			}
		})
	}
}

// The removal voids every mailed link and the mails that wait with one, and
// the requests to a manager; a release link is not mailed again. The
// sessions' step leaves them, and any other mail waits on.
func TestRemovalVoidsMailedLinks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, clock := newResetStore(t, "ann")
	ann, _, err := s.User(ctx, "ann")
	if err != nil {
		t.Fatal(err)
	}
	now := clock.Now()
	for _, kind := range []string{LinkVerify, LinkReset, LinkRelease, LinkInvite} {
		if err := s.NewMailLink(ctx, LinkHash(kind), kind, ann.ID, "ann@example.org", now.Add(time.Hour), now); err != nil {
			t.Fatal(err)
		}
	}
	kinds := []string{LinkVerify, KindResetMail, LinkRelease, KindFactorAsk, KindFactorAskMore, "notice"}
	for _, kind := range kinds {
		id := mailTo(t, s, ann.ID, "ann@example.org")
		if _, err := s.db.ExecContext(ctx, `UPDATE mail_outbox SET kind = ? WHERE id = ?`, kind, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE users SET email_release_due = 1`); err != nil {
		t.Fatal(err)
	}
	count := func(query string, args ...any) (n int) {
		t.Helper()
		if err := s.db.QueryRowContext(ctx, query, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	const waiting = `SELECT count(*) FROM mail_outbox WHERE state = ?`
	if _, err := s.EndAllSessions(ctx); err != nil {
		t.Fatal(err)
	}
	if count(`SELECT count(*) FROM mail_links`) != 4 || count(waiting, MailQueued) != len(kinds) {
		t.Fatal("the sessions' step voided mail")
	}
	if _, err := s.RemoveAllPasswords(ctx); err != nil {
		t.Fatal(err)
	}
	if n := count(`SELECT count(*) FROM mail_links`); n != 0 {
		t.Errorf("%d links left", n)
	}
	if n := count(waiting+` AND kind = 'notice'`, MailQueued); n != 1 || count(waiting, MailQueued) != 1 {
		t.Errorf("waiting: %d of them the notice, %d in all", n, count(waiting, MailQueued))
	}
	if count(`SELECT count(*) FROM mail_outbox WHERE state = ? AND body = ''`, MailCancelled) != len(kinds)-1 {
		t.Error("a cancelled mail keeps its body")
	}
	if count(`SELECT count(*) FROM users WHERE email_release_due = 1`) != 0 {
		t.Error("a release link is still due")
	}
}

// No backup brings or removes the mark: a user live before the restore keeps
// its own, unless the restore gives it a password, and one from the backup
// alone has none.
func TestRestoreKeepsResetMarks(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newResetStore(t, "ann", "bob", "gone")
	before := backupDir(t, s) // passwords, no mark
	if _, err := s.RemoveAllPasswords(ctx); err != nil {
		t.Fatal(err)
	}
	removed, cut := markOf(t, s, "ann")
	after := backupDir(t, s) // marks, no password
	// gone: marked in the backups taken now, and no longer here
	if err := s.DeleteUser(ctx, "gone", 0); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPassword(ctx, "bob", "another secret", 0); err != nil {
		t.Fatal(err)
	}
	for name, from := range map[string]string{"from before": before, "from after": after} {
		restoreUsers(t, s, from)
		if r, b := markOf(t, s, "ann"); r != removed || b != cut {
			t.Errorf("%s: ann's mark %q %q, want %q %q", name, r, b, removed, cut)
		}
		if r, b := markOf(t, s, "bob"); r != "" || b != "" {
			t.Errorf("%s: bob, who has a password, got a mark %q %q", name, r, b)
		}
		if got := marked(t, s); !slices.Equal(got, []string{"ann"}) {
			t.Errorf("%s: marked %v", name, got)
		}
	}
}

// A restricted restore, which adds the accounts of the backup that are not
// here, gives none a mark.
func TestRestrictedRestoreBringsNoResetMark(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _ := newResetStore(t, "ann", "gone")
	if _, err := s.RemoveAllPasswords(ctx); err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, s)
	if err := s.DeleteUser(ctx, "gone", 0); err != nil {
		t.Fatal(err)
	}
	sel := RestoreSelection{Scopes: []string{ScopeUsers}, Source: from, Restricted: true, DryRun: true}
	plan, err := s.Restore(ctx, sel)
	if err != nil || plan.AccountsOnly == nil {
		t.Fatal(err)
	}
	sel.DryRun, sel.AccountsConfirm = false, plan.AccountsOnly.Hash
	if _, err := s.Restore(ctx, sel); err != nil {
		t.Fatal(err)
	}
	if u, ok, err := s.User(ctx, "gone"); err != nil || !ok || u.HasPassword {
		t.Fatalf("gone came back? %v %v %v", ok, u.HasPassword, err)
	}
	if r, b := markOf(t, s, "gone"); r != "" || b != "" {
		t.Errorf("gone, from the backup alone: %q %q", r, b)
	}
	if r, _ := markOf(t, s, "ann"); r == "" {
		t.Error("ann lost the mark")
	}
}

// A password written by a binary that knows nothing of the mark ends it all
// the same: it does not admit again once that password goes.
func TestResetMarkEndsWithAnyPasswordWritten(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	for name, column := range map[string]string{"a hash": "password_hash = 'h'", "a record": "opaque_record = x'01'"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, _ := newResetStore(t, "ann")
			if _, err := s.RemoveAllPasswords(ctx); err != nil {
				t.Fatal(err)
			}
			for _, q := range []string{column + `, password_changed_at = '2026-12-02T00:00:00.000Z'`, `password_hash = '', opaque_record = NULL, password_changed_at = NULL`} {
				if _, err := s.db.ExecContext(ctx, `UPDATE users SET `+q+` WHERE name = 'ann'`); err != nil {
					t.Fatal(err)
				}
			}
			if r, b := markOf(t, s, "ann"); r != "" || b != "" {
				t.Errorf("mark %q %q", r, b)
			}
		})
	}
}
