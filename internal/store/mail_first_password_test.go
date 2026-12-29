// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// From when a password counts for the sensitive mail settings (migration
// 0611; AP Mail v1.0, Block 11): which writes start a wait, and which never
// do.

import (
	"context"
	"testing"
	"time"
)

// countsFrom is s.PasswordMailFrom of the user id.
func countsFrom(t *testing.T, s *Store, id int64) time.Time {
	t.Helper()
	at, err := s.PasswordMailFrom(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return at
}

// waitBox is a server that has had its way in: root, an owner with a
// password set on the box, and kay, an owner without one. Its clock is now.
type waitBox struct {
	s         *Store
	root, kay User
	now       time.Time
}

func startWait(t *testing.T) *waitBox {
	t.Helper()
	b := &waitBox{s: open(t, t.TempDir()), now: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	b.s.now = func() time.Time { return b.now }
	b.root = b.add(t, "root", RoleOwner, "a placeholder 0", FromBox)
	b.kay = b.add(t, "kay", RoleOwner, "", FromBox)
	return b
}

func (b *waitBox) add(t *testing.T, name, role, password string, by int64) User {
	t.Helper()
	u, err := b.s.AddUser(t.Context(), User{Name: name, Role: role}, password, by)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// day is the end of a wait that starts now, written out.
func (b *waitBox) day() time.Time { return b.now.Add(24 * time.Hour) }

func (b *waitBox) typed(t *testing.T, name, password string, by int64) {
	t.Helper()
	if err := b.s.SetPassword(t.Context(), name, password, by); err != nil {
		t.Fatal(err)
	}
}

func (b *waitBox) record(t *testing.T, name, password string, by int64) {
	t.Helper()
	if err := b.s.SetPasswordOpaque(t.Context(), name, password, by); err != nil {
		t.Fatal(err)
	}
}

func (b *waitBox) is(t *testing.T, what string, id int64, want time.Time) {
	t.Helper()
	if at := countsFrom(t, b.s, id); !at.Equal(want) {
		t.Errorf("%s: %v, want %v", what, at, want)
	}
}

// code gives the user a one-time code and signs in with it, choosing a
// password.
func (b *waitBox) code(t *testing.T, u User, by int64) {
	t.Helper()
	_, c, err := b.s.GivePasswordCode(t.Context(), u.ID, by)
	if err != nil {
		t.Fatal(err)
	}
	p, err := b.s.TypedPassword(t.Context(), "a placeholder 1")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := finish(t, b.s, CodeSignIn{UserID: u.ID, Code: c.UUID, Password: &p}); err != nil {
		t.Fatal(err)
	}
}

func (b *waitBox) reset(t *testing.T, id int64) {
	t.Helper()
	p, err := b.s.TypedPassword(t.Context(), "a placeholder 1")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := b.s.db.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := b.s.ResetPasswordIn(t.Context(), tx, id, p); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func (b *waitBox) role(t *testing.T, name, role string, by int64) {
	t.Helper()
	if _, err := b.s.UpdateUser(t.Context(), name, func(u *User) error { u.Role = role; return nil }, by); err != nil {
		t.Fatal(err)
	}
}

// A user who had no password waits for the one it gets, by every way of
// giving it; a change of its own neither ends nor restarts the wait; given
// anew after a removal, it waits anew.
func TestMailFirstPasswordTime(t *testing.T) {
	t.Parallel()
	for name, give := range map[string]func(t *testing.T, b *waitBox){
		"as typed":                          func(t *testing.T, b *waitBox) { b.typed(t, "kay", "a placeholder 1", b.kay.ID) },
		"as a record":                       func(t *testing.T, b *waitBox) { b.record(t, "kay", "a placeholder 1", b.kay.ID) },
		"at a sign-in with a one-time code": func(t *testing.T, b *waitBox) { b.code(t, b.kay, b.root.ID) },
		"by a reset":                        func(t *testing.T, b *waitBox) { b.reset(t, b.kay.ID) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startWait(t)
			b.is(t, "a user with no password", b.kay.ID, time.Time{})
			end := b.day()
			give(t, b)
			b.is(t, "the first password", b.kay.ID, end)
			b.now = b.now.Add(time.Hour)
			b.typed(t, "kay", "a placeholder 2", b.kay.ID)
			b.record(t, "kay", "a placeholder 3", b.kay.ID)
			b.is(t, "after its own change", b.kay.ID, end)
			b.typed(t, "kay", "", b.kay.ID)
			b.is(t, "after its removal", b.kay.ID, end)
			b.now = b.now.Add(time.Hour)
			give(t, b)
			b.is(t, "given again", b.kay.ID, b.day())
		})
	}
}

// Another's hand starts a wait, whatever the account had: a password set or
// changed, typed or as a record, an account added with one, an upgrade of a
// record, and a role raised to owner. Of two waits the later end stays.
func TestMailWaitByAnothersHand(t *testing.T) {
	t.Parallel()
	for name, write := range map[string]func(t *testing.T, b *waitBox) User{
		"a change, typed": func(t *testing.T, b *waitBox) User {
			b.typed(t, "root", "a placeholder 1", b.kay.ID)
			return b.root
		},
		"a change, as a record": func(t *testing.T, b *waitBox) User {
			b.record(t, "root", "a placeholder 1", b.kay.ID)
			return b.root
		},
		"a first password": func(t *testing.T, b *waitBox) User {
			b.typed(t, "kay", "a placeholder 1", b.root.ID)
			return b.kay
		},
		"nobody's write": func(t *testing.T, b *waitBox) User {
			b.typed(t, "root", "a placeholder 1", 0)
			return b.root
		},
		"added with a password": func(t *testing.T, b *waitBox) User {
			return b.add(t, "oda", RoleOwner, "a placeholder 1", b.root.ID)
		},
		"added with a record": func(t *testing.T, b *waitBox) User {
			record, err := b.s.opaqueRecordFor(t.Context(), "oda", "a placeholder 1")
			if err != nil {
				t.Fatal(err)
			}
			u, err := b.s.AddOpaqueUser(t.Context(), User{Name: "oda", Role: RoleOwner}, record, OpaqueKSF, b.root.ID)
			if err != nil {
				t.Fatal(err)
			}
			return u
		},
		"an upgrade by another": func(t *testing.T, b *waitBox) User {
			record, err := b.s.opaqueRecordFor(t.Context(), "root", "a placeholder 1")
			if err != nil {
				t.Fatal(err)
			}
			if err := b.s.UpgradeOpaqueRecord(t.Context(), "root", record, OpaqueKSF, b.kay.ID); err != nil {
				t.Fatal(err)
			}
			return b.root
		},
		"a role raised to owner": func(t *testing.T, b *waitBox) User {
			u := b.add(t, "val", RoleViewer, "a placeholder 1", FromBox)
			b.role(t, "val", RoleOwner, b.root.ID)
			return u
		},
		"a role raised by one's own hand": func(t *testing.T, b *waitBox) User {
			u := b.add(t, "val", RoleViewer, "a placeholder 1", FromBox)
			b.role(t, "val", RoleOwner, u.ID)
			return u
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startWait(t)
			end := b.day()
			mo := b.add(t, "mo", RoleOwner, "", FromBox)
			u := write(t, b)
			b.is(t, "after the write", u.ID, end)
			// the clock set back: the longer wait stays
			b.now = b.now.Add(-time.Hour)
			b.typed(t, u.Name, "a placeholder 2", mo.ID)
			b.is(t, "a shorter one", u.ID, end)
			b.now = b.now.Add(3 * time.Hour)
			b.typed(t, u.Name, "a placeholder 3", mo.ID)
			b.is(t, "a longer one", u.ID, b.day())
		})
	}
}

// What starts no wait: one's own change and record upgrade, a role that does
// not give the mail settings, and a change of an owner that leaves it one.
func TestMailNoWait(t *testing.T) {
	t.Parallel()
	b := startWait(t)
	b.typed(t, "root", "a placeholder 1", b.root.ID)
	record, err := b.s.opaqueRecordFor(t.Context(), "root", "a placeholder 1")
	if err != nil {
		t.Fatal(err)
	}
	if err := b.s.UpgradeOpaqueRecord(t.Context(), "root", record, OpaqueKSF, b.root.ID); err != nil {
		t.Fatal(err)
	}
	b.role(t, "root", RoleOwner, b.kay.ID)
	b.is(t, "one's own", b.root.ID, time.Time{})
	val := b.add(t, "val", RoleViewer, "", b.root.ID)
	b.role(t, "val", "operator", b.root.ID)
	b.is(t, "another role", val.ID, time.Time{})
}

// The command line writes on the box: nothing it writes waits, and it ends a
// wait that runs.
func TestMailNoWaitFromTheBox(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	b := startWait(t)
	added, _, err := b.s.AddCommandUser(ctx, User{Name: "oda", Role: RoleOwner}, "a placeholder 1", FromBox)
	if err != nil {
		t.Fatal(err)
	}
	b.is(t, "added", added.ID, time.Time{})
	b.record(t, "kay", "a placeholder 1", FromBox)
	b.is(t, "a first password", b.kay.ID, time.Time{})
	b.typed(t, "kay", "a placeholder 2", b.root.ID)
	b.typed(t, "kay", "a placeholder 3", FromBox)
	b.is(t, "over a wait, typed", b.kay.ID, time.Time{})
	b.typed(t, "kay", "a placeholder 4", b.root.ID)
	b.record(t, "kay", "a placeholder 5", FromBox)
	b.is(t, "over a wait, as a record", b.kay.ID, time.Time{})
	b.typed(t, "kay", "a placeholder 6", b.root.ID)
	if _, err := b.s.RenameUser(ctx, "kay", "kai", "a placeholder 7", FromBox); err != nil {
		t.Fatal(err)
	}
	b.is(t, "over a wait, a rename", b.kay.ID, time.Time{})
	b.typed(t, "kai", "a placeholder 8", b.kay.ID)
	b.is(t, "one's own change after", b.kay.ID, time.Time{})
}

// Before the server has ever had a way in nothing waits, and the write
// latches it; neither removing every password, nor a new key, nor a restore
// brings that back.
func TestMailNoWaitBeforeTheFirstWayIn(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	latched := func(t *testing.T, s *Store) bool {
		t.Helper()
		on, _, err := s.SettingBool(ctx, WayInKey)
		if err != nil {
			t.Fatal(err)
		}
		return on
	}
	// first gives a new server's owner its first password, by the write give
	first := func(t *testing.T, give func(s *Store)) (string, *Store) {
		t.Helper()
		dir := t.TempDir()
		s := open(t, dir)
		give(s)
		u, _, err := s.User(ctx, "root")
		if err != nil {
			t.Fatal(err)
		}
		if at := countsFrom(t, s, u.ID); !at.IsZero() || !latched(t, s) {
			t.Fatalf("the first way in: %v, latched %v", at, latched(t, s))
		}
		return dir, s
	}
	// next is a wait for the password given to a new owner without one
	next := func(t *testing.T, s *Store, what string) {
		t.Helper()
		u, ok, err := s.User(ctx, "root")
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		if err := s.SetPassword(ctx, "root", "", 0); err != nil {
			t.Fatal(err)
		}
		if err := s.SetPassword(ctx, "root", "a placeholder 2", u.ID); err != nil {
			t.Fatal(err)
		}
		if at := countsFrom(t, s, u.ID); at.IsZero() {
			t.Errorf("%s: no wait", what)
		}
	}
	owner := func(s *Store) {
		if _, err := s.AddFirstOwner(ctx, User{Name: "root"}, "a placeholder 1"); err != nil {
			t.Fatal(err)
		}
	}

	_, s := first(t, owner)
	next(t, s, "after every password is removed")

	// the owner of the token, which gets its password by the API
	_, s = first(t, func(s *Store) {
		u, err := s.AddUser(ctx, User{Name: "root", Role: RoleOwner}, "", 0)
		if err != nil {
			t.Fatal(err)
		}
		if err := s.SetPassword(ctx, "root", "a placeholder 1", u.ID); err != nil {
			t.Fatal(err)
		}
	})
	next(t, s, "after a first password given to the owner")

	dir, s := first(t, owner)
	from := backupDir(t, s)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := newKeyAt(t, dir, ""); err != nil {
		t.Fatal(err)
	}
	s = openFresh(t, dir)
	next(t, s, "after a new key")

	_, s = first(t, owner)
	if _, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeSettings}, Source: from}); err != nil {
		t.Fatal(err)
	}
	next(t, s, "after a restore")
}

// restoreUsers restores the users of the backup in dir into b's store, an
// hour on.
func (b *waitBox) restoreUsers(t *testing.T, dir string) {
	t.Helper()
	b.now = b.now.Add(time.Hour)
	if _, err := b.s.Restore(t.Context(), RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir}); err != nil {
		t.Fatal(err)
	}
}

// counts writes the time the user's password counts from, as none of the
// store's writes does.
func (b *waitBox) counts(t *testing.T, id int64, at string) {
	t.Helper()
	if _, err := b.s.db.ExecContext(t.Context(), `UPDATE users SET password_mail_from = ? WHERE id = ?`, at, id); err != nil {
		t.Fatal(err)
	}
}

// A restore judges each account against the live one it replaces: with the
// password it had and no new role owner it keeps the later wait, and every
// other one that has a password, or is an owner, waits from the restore,
// whatever the backup says of it.
func TestMailWaitAfterARestore(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	var (
		past  = "2000-01-01T00:00:00.000Z"
		later = "2026-12-01T20:00:00.000Z"
		at    = time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)
		far   = "2030-01-01T00:00:00.000Z"
	)
	// run restores a backup taken after of, into the store as since leaves
	// it; want is the user's time, zero with waits false
	for name, c := range map[string]struct {
		of, since func(t *testing.T, b *waitBox, u User)
		waits     bool
		want      time.Time
	}{
		"nothing changed": {},
		"nothing changed, a wait running": {
			of:   func(t *testing.T, b *waitBox, u User) { b.counts(t, u.ID, later) },
			want: at,
		},
		"a wait begun since the backup": {
			since: func(t *testing.T, b *waitBox, u User) { b.counts(t, u.ID, later) },
			want:  at,
		},
		"the backup's wait later than the live one": {
			of:    func(t *testing.T, b *waitBox, u User) { b.counts(t, u.ID, later) },
			since: func(t *testing.T, b *waitBox, u User) { b.counts(t, u.ID, past) },
			want:  at,
		},
		"an early time in the backup": {
			of:    func(t *testing.T, b *waitBox, u User) { b.counts(t, u.ID, past) },
			since: func(t *testing.T, b *waitBox, u User) { b.counts(t, u.ID, later) },
			want:  at,
		},
		// a time that cannot be read would refuse the account until the box
		// writes its password
		"an empty time in the backup": {
			of:    func(t *testing.T, b *waitBox, u User) { b.counts(t, u.ID, "") },
			since: func(t *testing.T, b *waitBox, u User) { b.counts(t, u.ID, past) },
			waits: true,
		},
		"no time in the backup": {
			of: func(t *testing.T, b *waitBox, u User) { b.counts(t, u.ID, "soon") },
			since: func(t *testing.T, b *waitBox, u User) {
				if _, err := b.s.db.ExecContext(ctx, `UPDATE users SET password_mail_from = NULL WHERE id = ?`, u.ID); err != nil {
					t.Fatal(err)
				}
			},
			waits: true,
		},
		// read as the store reads it, and compared as the store writes it
		"a time of another offset in the backup": {
			of:    func(t *testing.T, b *waitBox, u User) { b.counts(t, u.ID, "2026-12-01T21:00:00+02:00") },
			since: func(t *testing.T, b *waitBox, u User) { b.counts(t, u.ID, later) },
			want:  at,
		},
		// no write starts a wait that ends later than one begun now
		"a time in the backup further out than any wait": {
			of:    func(t *testing.T, b *waitBox, u User) { b.counts(t, u.ID, far) },
			since: func(t *testing.T, b *waitBox, u User) { b.counts(t, u.ID, past) },
			waits: true,
		},
		"a live time further out, as a clock set back leaves one": {
			of:    func(t *testing.T, b *waitBox, u User) { b.counts(t, u.ID, later) },
			since: func(t *testing.T, b *waitBox, u User) { b.counts(t, u.ID, far) },
			want:  time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC),
		},
		"another password": {
			of: func(t *testing.T, b *waitBox, u User) { b.counts(t, u.ID, past) },
			since: func(t *testing.T, b *waitBox, u User) {
				b.typed(t, u.Name, "a placeholder 2", FromBox)
			},
			waits: true,
		},
		"a password removed since": {
			since: func(t *testing.T, b *waitBox, u User) { b.typed(t, u.Name, "", 0) },
			waits: true,
		},
		"demoted since": {
			since: func(t *testing.T, b *waitBox, u User) { b.role(t, u.Name, RoleViewer, b.root.ID) },
			waits: true,
		},
		"removed since": {
			since: func(t *testing.T, b *waitBox, u User) {
				if err := b.s.DeleteUser(ctx, u.Name, 0); err != nil {
					t.Fatal(err)
				}
			},
			waits: true,
		},
		"the same name and password on another account": {
			since: func(t *testing.T, b *waitBox, u User) {
				if _, err := b.s.db.ExecContext(ctx, `UPDATE users SET uuid = ? WHERE id = ?`, newUUID(), u.ID); err != nil {
					t.Fatal(err)
				}
			},
			waits: true,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := startWait(t)
			u := b.add(t, "val", RoleOwner, "a placeholder 1", FromBox)
			if c.of != nil {
				c.of(t, b, u)
			}
			from := backupDir(t, b.s)
			if c.since != nil {
				c.since(t, b, u)
			}
			b.restoreUsers(t, from)
			back, ok, err := b.s.User(ctx, "val")
			if err != nil || !ok {
				t.Fatal(ok, err)
			}
			want := c.want
			if c.waits {
				want = b.day()
			}
			b.is(t, "restored", back.ID, want)
			// an owner the restore left as it was, with no password too
			b.is(t, "kay", b.kay.ID, time.Time{})
			b.is(t, "root", b.root.ID, time.Time{})
		})
	}
}

// Into a store that has none of its accounts, every one with a password and
// every owner waits, whatever time the backup gives; one that is neither
// has none.
func TestMailWaitAfterARestoreIntoAnotherStore(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	b := startWait(t)
	b.counts(t, b.root.ID, "2000-01-01T00:00:00.000Z")
	b.add(t, "vic", RoleViewer, "a placeholder 1", FromBox)
	b.add(t, "nil", RoleViewer, "", FromBox)
	from := backupDir(t, b.s)
	to := open(t, t.TempDir())
	to.now = func() time.Time { return b.now }
	if _, err := to.AddUser(ctx, User{Name: "amy", Role: RoleOwner}, "a placeholder 1", FromBox); err != nil {
		t.Fatal(err)
	}
	if _, err := to.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: from}); err != nil {
		t.Fatal(err)
	}
	for name, waits := range map[string]bool{"root": true, "kay": true, "vic": true, "nil": false} {
		u, ok, err := to.User(ctx, name)
		if err != nil || !ok {
			t.Fatal(name, ok, err)
		}
		want := time.Time{}
		if waits {
			want = b.day()
		}
		if at := countsFrom(t, to, u.ID); !at.Equal(want) {
			t.Errorf("%s: %v, want %v", name, at, want)
		}
	}
}

// The command's restore on the box starts no wait, and neither does one of a
// server that never had a way in; a wait that runs, live or in the backup,
// stays to the later end.
func TestMailNoWaitAfterAnExemptRestore(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	const soon, late, far = "2026-12-01T18:00:00.000Z", "2026-12-01T20:00:00.000Z", "2031-01-01T00:00:00.000Z"
	at := func(hour int) time.Time { return time.Date(2026, 12, 1, hour, 0, 0, 0, time.UTC) }
	// stands for a wait from the restore
	restored := time.Unix(1, 0)
	for name, c := range map[string]struct {
		backup, live string
		want         time.Time
	}{
		"none":                                   {},
		"the live one runs":                      {live: soon, want: at(18)},
		"the backup's runs":                      {backup: soon, want: at(18)},
		"the live is later":                      {backup: soon, live: late, want: at(20)},
		"the backup later":                       {backup: late, live: soon, want: at(20)},
		"an unreadable one":                      {backup: "soon", want: restored},
		"the backup's further out than any wait": {backup: far, live: soon, want: restored},
	} {
		t.Run("on the box, "+name, func(t *testing.T) {
			t.Parallel()
			b := startWait(t)
			u := b.add(t, "val", RoleViewer, "a placeholder 1", FromBox)
			// an owner in the backup, with a password of then
			b.role(t, u.Name, RoleOwner, FromBox)
			if c.backup != "" {
				b.counts(t, u.ID, c.backup)
			}
			from := backupDir(t, b.s)
			b.typed(t, u.Name, "a placeholder 2", FromBox)
			b.role(t, u.Name, RoleViewer, FromBox)
			if c.live != "" {
				b.counts(t, u.ID, c.live)
			}
			if _, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: from, OnBox: true}); err != nil {
				t.Fatal(err)
			}
			if c.want.Equal(restored) {
				c.want = b.day()
			}
			b.is(t, "restored", u.ID, c.want)
		})
	}

	// into is a server that never had a way in, at b's time
	into := func(t *testing.T, b *waitBox) *Store {
		to := open(t, t.TempDir())
		to.now = func() time.Time { return b.now }
		return to
	}
	latch := func(t *testing.T, s *Store) bool {
		t.Helper()
		on, _, err := s.SettingBool(t.Context(), WayInKey)
		if err != nil {
			t.Fatal(err)
		}
		return on
	}
	restore := func(t *testing.T, s *Store, from string) time.Time {
		t.Helper()
		if _, err := s.Restore(t.Context(), RestoreSelection{Scopes: []string{ScopeUsers, ScopeSettings}, Source: from}); err != nil {
			t.Fatal(err)
		}
		u, ok, err := s.User(t.Context(), "root")
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		return countsFrom(t, s, u.ID)
	}
	for name, latched := range map[string]string{"latched": "true", "latched false": "false", "without the latch": ""} {
		t.Run("a new server, a backup "+name, func(t *testing.T) {
			t.Parallel()
			b := startWait(t)
			b.typed(t, "root", "a placeholder 1", FromBox)
			b.latch(t, latched)
			first := backupDir(t, b.s)
			to := into(t, b)
			if got := restore(t, to, first); !got.IsZero() {
				t.Errorf("the first restore: %v", got)
			}
			if !latch(t, to) {
				t.Error("the restored server is not latched: its users have passwords")
			}
			// the server has had a way in now, whatever the next backup says
			b.typed(t, "root", "a placeholder 2", FromBox)
			b.latch(t, "false")
			if got := restore(t, to, backupDir(t, b.s)); !got.Equal(b.day()) {
				t.Errorf("the second restore: %v, want %v", got, b.day())
			}
			if !latch(t, to) {
				t.Error("a backup cleared the latch")
			}
		})
		t.Run("a server in use, a backup "+name, func(t *testing.T) {
			t.Parallel()
			b := startWait(t)
			b.latch(t, latched)
			from := backupDir(t, b.s)
			to := into(t, b)
			if err := to.NoteWayIn(ctx); err != nil {
				t.Fatal(err)
			}
			if got := restore(t, to, from); !got.Equal(b.day()) {
				t.Errorf("%v, want %v", got, b.day())
			}
			if !latch(t, to) {
				t.Error("a backup cleared the latch")
			}
		})
	}
}

// latch writes the store's latch of the first way in as a backup's maker may,
// none for "".
func (b *waitBox) latch(t *testing.T, value string) {
	t.Helper()
	if _, err := b.s.db.ExecContext(t.Context(), `DELETE FROM settings WHERE key = ?`, WayInKey); err != nil {
		t.Fatal(err)
	}
	if value != "" {
		on := value == "true"
		if err := b.s.SetSetting(t.Context(), WayInKey, on); err != nil {
			t.Fatal(err)
		}
	}
}

// A backup from before migration 0611, which has no column, restores: an
// account it leaves as it was has no wait.
func TestMailWaitRestoredFromBefore(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	old, err := Open(t.TempDir(), Options{Logger: quiet(), migrations: migrationsUpTo(t, 610), readerVersion: 610})
	if err != nil {
		t.Fatal(err)
	}
	// written as a binary of that schema writes: no column
	if _, err := old.db.ExecContext(ctx, `INSERT INTO users (uuid, name, role_id, created_at, updated_at, origin) SELECT ?, 'root', id, ?, ?, ? FROM roles WHERE key = ?`,
		newUUID(), old.nowText(), old.nowText(), old.nodeID, RoleOwner); err != nil {
		t.Fatal(err)
	}
	dir := old.Dir()
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}
	// migrated as a server's restore migrates its copy of an older backup
	migrated := openFresh(t, dir)
	from := backupDir(t, migrated)
	if _, err := migrated.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: from}); err != nil {
		t.Fatal(err)
	}
	u, ok, err := migrated.User(ctx, "root")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if at := countsFrom(t, migrated, u.ID); !at.IsZero() {
		t.Errorf("restored: %v", at)
	}
}

// A time that is stored and cannot be read is an error, never none.
func TestMailFirstPasswordTimeUnreadable(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	ann := annUser(t, s)
	for _, stored := range []string{"yesterday", ""} {
		if _, err := s.db.ExecContext(t.Context(), `UPDATE users SET password_mail_from = ? WHERE id = ?`, stored, ann.ID); err != nil {
			t.Fatal(err)
		}
		if at, err := s.PasswordMailFrom(t.Context(), ann.ID); err == nil {
			t.Errorf("%q: %v and no error", stored, at)
		}
	}
}

// A restricted restore brings an account back without credentials, over a
// removed row of its own too: with no time.
func TestMailFirstPasswordTimeRestricted(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := startWait(t)
	kay := b.add(t, "val", RoleOwner, "a placeholder 1", b.root.ID)
	from := backupDir(t, b.s)
	if err := b.s.DeleteUser(ctx, "val", 0); err != nil {
		t.Fatal(err)
	}
	sel := RestoreSelection{Scopes: []string{ScopeUsers}, Source: from, Restricted: true, DryRun: true}
	rep, err := b.s.Restore(ctx, sel)
	if err != nil {
		t.Fatal(err)
	}
	sel.DryRun, sel.AccountsConfirm = false, rep.AccountsOnly.Hash
	if _, err := b.s.Restore(ctx, sel); err != nil {
		t.Fatal(err)
	}
	back, ok, err := b.s.User(ctx, "val")
	if err != nil || !ok || back.ID != kay.ID || back.HasPassword {
		t.Fatal(back, ok, err)
	}
	b.is(t, "brought back", back.ID, time.Time{})
}

// The first owner the phone's own server makes is made on the box: its
// password waits for nothing, also on a store that has had a way in.
func TestMailNoWaitForTheFirstOwnerOfThePhone(t *testing.T) {
	t.Parallel()
	b := &waitBox{s: open(t, t.TempDir())}
	b.latch(t, "true")
	u, err := b.s.AddFirstCommandOwner(t.Context(), User{Name: "root"}, "a placeholder 0")
	if err != nil {
		t.Fatal(err)
	}
	b.is(t, "the phone's first owner", u.ID, time.Time{})
}

// A restore that keeps the backup's passwords out judges the waits on the
// records as it leaves them: an account it leaves without a password waits
// for none, and an owner waits all the same.
func TestMailWaitAfterARestoreThatWithholdsPasswords(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	b := startWait(t)
	b.add(t, "vic", RoleViewer, "a placeholder 1", FromBox)
	from := backupDir(t, b.s)
	to := open(t, t.TempDir())
	to.now = func() time.Time { return b.now }
	if _, err := to.AddUser(ctx, User{Name: "amy", Role: RoleOwner}, "a placeholder 1", FromBox); err != nil {
		t.Fatal(err)
	}
	if _, err := to.RemoveAllPasswords(ctx); err != nil {
		t.Fatal(err)
	}
	rep, err := to.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: from})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Invalidated == nil || rep.Invalidated.Passwords == nil {
		t.Fatalf("no password was kept out: %+v", rep.Invalidated)
	}
	for name, waits := range map[string]bool{"root": true, "kay": true, "vic": false} {
		u, ok, err := to.User(ctx, name)
		if err != nil || !ok {
			t.Fatal(name, ok, err)
		}
		if u.HasPassword {
			t.Errorf("%s has a password", name)
		}
		want := time.Time{}
		if waits {
			want = b.day()
		}
		if at := countsFrom(t, to, u.ID); !at.Equal(want) {
			t.Errorf("%s: %v, want %v", name, at, want)
		}
	}
}
