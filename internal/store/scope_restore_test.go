// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"strings"
	"testing"
)

// user_bounds is in restore scope users: a restore of the users brings the
// makers' copies and the users' flags with them, and a restore of the
// apartments leaves them. The rooms the copies name are held by uuid, so
// they are the Cubes' scope's, and a copy of a room gone is read as none.
func TestRestoreUsersTakesTheBounds(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	b.stay(t, "casa", "bob", lh(-1), lh(30))
	b.make(t, "dave", RoleManager, "bob")
	if err := b.s.DeleteUser(ctx, "bob", 0); err != nil {
		t.Fatal(err)
	}
	wantRooms(t, b.scopeBox(), "dave before", b.scope(t, "dave"), "{1}")
	from := backupDir(t, b.s)

	// changed since: the copy is gone, and the flag
	if _, err := b.s.db.ExecContext(ctx, `DELETE FROM user_bounds`); err != nil {
		t.Fatal(err)
	}
	wantRooms(t, b.scopeBox(), "dave without its copy", b.scope(t, "dave"), "{}")
	// a restore of the apartments leaves the copies as they are
	if rep, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeApartments}, Source: from}); err != nil {
		t.Fatalf("apartments: %v %+v", err, rep)
	}
	if n := rows(t, b.s, "user_bounds"); n != 0 {
		t.Fatalf("a restore of the apartments brought %d copies", n)
	}
	rep, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: from})
	if err != nil {
		t.Fatalf("users: %v %+v", err, rep)
	}
	var tables []string
	for _, tb := range rep.Tables {
		if tb.Table == "user_bounds" && tb.Scope == ScopeUsers && tb.Restored == 1 {
			tables = append(tables, tb.Table)
		}
	}
	if len(tables) != 1 {
		t.Errorf("the report does not list the copies: %+v", rep.Tables)
	}
	if n := rows(t, b.s, "user_bounds"); n != 1 {
		t.Fatalf("%d copies after a restore of the users", n)
	}
	dave := b.user(t, "dave")
	if !dave.BoundByMaker {
		t.Errorf("dave is no longer bound: %+v", dave)
	}
	wantRooms(t, b.scopeBox(), "dave after the restore", b.scope(t, "dave"), "{1}")
	var fk int
	if err := b.s.db.QueryRow(`SELECT count(*) FROM pragma_foreign_key_check`).Scan(&fk); err != nil || fk != 0 {
		t.Errorf("%d references to missing rows %v", fk, err)
	}

	// into a new box, all scopes: the copy follows dave to the new id
	s := open(t, t.TempDir())
	if rep, err := s.Restore(ctx, RestoreSelection{Scopes: RestoreScopes, Source: from, TakeKey: true}); err != nil {
		t.Fatalf("restore: %v %+v", err, rep)
	}
	s = reopen(t, s, from)
	u, ok, err := s.User(ctx, "dave")
	if err != nil || !ok {
		t.Fatalf("dave: %v %v", ok, err)
	}
	sc, err := s.ScopeOf(ctx, u, b.s.Now())
	if err != nil || sc == nil || len(sc.Rooms) != 1 || sc.Rooms[0] != b.rooms[0].UUID {
		t.Errorf("dave's scope in the new box: %+v %v", sc, err)
	}
}

// scopeBox is the box itself, for the helpers that take one.
func (b scopeBox) scopeBox() scopeBox { return b }

// D56-A against the two scopes a stay row and its flag belong to: a restore
// never lowers users.scoped, and raises it for every user a restored stay
// row names, so none is unscoped by a restore of either scope alone.
func TestRestoreKeepsUsersScoped(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	older := backupDir(t, b.s) // mia has no stay, and no flag
	b.stay(t, "casa", "mia", lh(-1), "")
	withRow := backupDir(t, b.s) // the stay, and the flag
	scoped := func(name string) bool { return b.user(t, name).Scoped }

	// the users of the older backup, the stay row gone by a purge: the flag
	// the backup brings is 0, and the live one stays
	if _, err := b.s.db.ExecContext(ctx, `DELETE FROM apartment_users`); err != nil {
		t.Fatal(err)
	}
	if rep, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: older}); err != nil {
		t.Fatalf("users: %v %+v", err, rep)
	}
	if !scoped("mia") {
		t.Error("a restore of the users from an older backup lowered the flag")
	}
	if sc := b.scope(t, "mia"); sc == nil {
		t.Error("mia is unscoped after a restore of the users")
	}

	// the stay rows of an older backup, which has none: the rows go, the flag stays
	if _, err := b.s.AddStay(ctx, "casa", "mia", lh(-1), "", 0); err != nil {
		t.Fatal(err)
	}
	if rep, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeApartments}, Source: older}); err != nil {
		t.Fatalf("apartments: %v %+v", err, rep)
	}
	if n := rows(t, b.s, "apartment_users"); n != 0 {
		t.Fatalf("%d stay rows after a restore of an older backup", n)
	}
	if sc := b.scope(t, "mia"); sc == nil || len(sc.Rooms) != 0 {
		t.Errorf("mia after the rows went by a restore: %+v", sc)
	}

	// the flag cleared, then the stay rows restored: the flag comes back
	if _, err := b.s.ClearScoped(ctx, "mia", 0, nil); err != nil {
		t.Fatal(err)
	}
	if sc := b.scope(t, "mia"); sc != nil {
		t.Fatalf("mia, the flag cleared and no row: %+v", sc)
	}
	if rep, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeApartments}, Source: withRow}); err != nil {
		t.Fatalf("apartments: %v %+v", err, rep)
	}
	if !scoped("mia") {
		t.Error("a restore of the stay rows left the user unflagged")
	}
	// a user that was not flagged and a row of the backup names: raised, by uuid
	if _, err := b.s.db.ExecContext(ctx, `UPDATE users SET scoped = 0 WHERE name = 'mia'`); err != nil {
		t.Fatal(err)
	}
	if rep, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeApartments}, Source: withRow}); err != nil {
		t.Fatalf("apartments: %v %+v", err, rep)
	}
	if !scoped("mia") {
		t.Error("the flag is not raised for a restored row")
	}
}

// A restricted restore of the users brings an account with its scope flags
// and a missing role with its guest flag: none comes back unscoped. A bound
// account has no maker (invited_by is cleared), so it has the empty set.
func TestRestrictedRestoreKeepsTheScope(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	b.stay(t, "casa", "bob", lh(-1), "")
	if _, err := b.s.AddUser(ctx, User{Name: "nina", Role: RoleManager}, "", 0); err != nil {
		t.Fatal(err)
	}
	b.stay(t, "casa", "nina", lh(-1), lh(2))
	b.make(t, "dave", RoleManager, "bob")
	if _, err := b.s.AddRole(ctx, Role{Key: "visitor", Guest: true, Capabilities: []string{"read"}}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.AddUser(ctx, User{Name: "vera", Role: "visitor"}, "", 0); err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, b.s)

	c := newScopeBox(t)
	sel := RestoreSelection{Scopes: []string{ScopeUsers}, Source: from, Restricted: true, DryRun: true}
	rep, err := c.s.Restore(ctx, sel)
	if err != nil {
		t.Fatalf("dry: %v", err)
	}
	sel.DryRun, sel.AccountsConfirm = false, rep.AccountsOnly.Hash
	if _, err := c.s.Restore(ctx, sel); err != nil {
		t.Fatalf("restore: %v", err)
	}
	for name, want := range map[string]struct{ bound, scoped, guest bool }{
		"dave": {true, false, false}, "nina": {false, true, false}, "vera": {false, false, true},
	} {
		u := c.user(t, name)
		if u.BoundByMaker != want.bound || u.Scoped != want.scoped || u.GuestRole != want.guest {
			t.Errorf("%s: bound %v scoped %v guest role %v, want %+v", name, u.BoundByMaker, u.Scoped, u.GuestRole, want)
		}
		sc := c.scope(t, name)
		if sc == nil || len(sc.Rooms) != 0 {
			t.Errorf("%s after a restricted restore: %+v, want the empty set", name, sc)
		}
	}
}

// A role's guest flag limits its users without theirs: a restore that brings
// the role without it, or a user a role that has none, flags the user scoped,
// so that no restore widens it (D56-A).
func TestRestoreKeepsGuestRoleUsersScoped(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	flag := func(t *testing.T, s *Store, on bool) {
		t.Helper()
		if _, err := s.UpdateRole(ctx, "tenant", func(r *Role) error { r.Guest = on; return nil }, 0); err != nil {
			t.Fatal(err)
		}
	}
	tenantBox := func(t *testing.T) scopeBox {
		t.Helper()
		b := newScopeBox(t)
		if _, err := b.s.AddRole(ctx, Role{Key: "tenant", Capabilities: []string{"read"}}, 0); err != nil {
			t.Fatal(err)
		}
		return b
	}
	add := func(t *testing.T, b scopeBox, name, role string) {
		t.Helper()
		if _, err := b.s.AddUser(ctx, User{Name: name, Role: role}, "", 0); err != nil {
			t.Fatal(err)
		}
	}
	limited := func(t *testing.T, b scopeBox, name string, want bool) {
		t.Helper()
		if u := b.user(t, name); u.Scoped != want {
			t.Errorf("%s (%s): scoped %v, want %v", name, u.Role, u.Scoped, want)
		}
	}

	t.Run("the flag set since the backup", func(t *testing.T) {
		t.Parallel()
		b := tenantBox(t)
		add(t, b, "tom", "tenant")
		add(t, b, "vera", RoleViewer)
		older := backupDir(t, b.s)
		flag(t, b.s, true)
		if rep, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: older}); err != nil {
			t.Fatalf("restore: %v %+v", err, rep)
		}
		limited(t, b, "tom", true)
		limited(t, b, "vera", false)
	})

	t.Run("a guest that was a manager", func(t *testing.T) {
		t.Parallel()
		b := tenantBox(t)
		add(t, b, "tom", RoleManager)
		flag(t, b.s, true)
		older := backupDir(t, b.s)
		if _, err := b.s.UpdateUser(ctx, "tom", func(u *User) error { u.Role = "tenant"; return nil }, 0); err != nil {
			t.Fatal(err)
		}
		if rep, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: older}); err != nil {
			t.Fatalf("restore: %v %+v", err, rep)
		}
		if u := b.user(t, "tom"); u.Role != RoleManager {
			t.Fatalf("tom comes back as %s", u.Role)
		}
		limited(t, b, "tom", true)
	})

	// who was here is judged by the role it had: one that saw the whole house
	// before the restore and sees it in the backup stays unlimited, whatever
	// became of the role it comes back into
	t.Run("here and unlimited before and in the backup", func(t *testing.T) {
		t.Parallel()
		b := tenantBox(t)
		add(t, b, "tom", "tenant")
		add(t, b, "gone", "tenant")
		older := backupDir(t, b.s)
		if _, err := b.s.UpdateUser(ctx, "tom", func(u *User) error { u.Role = RoleViewer; return nil }, 0); err != nil {
			t.Fatal(err)
		}
		if err := b.s.DeleteUser(ctx, "gone", 0); err != nil {
			t.Fatal(err)
		}
		flag(t, b.s, true)
		if rep, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: older}); err != nil {
			t.Fatalf("restore: %v %+v", err, rep)
		}
		limited(t, b, "tom", false)
		// only the backup has it, in a role that is a guest role here
		limited(t, b, "gone", true)
	})

	t.Run("an integration's user, the integrations alone", func(t *testing.T) {
		t.Parallel()
		b := tenantBox(t)
		req, err := b.s.AddIntegrationRequest(ctx, haRequest(instanceA), "K7Q2PX")
		if err != nil {
			t.Fatal(err)
		}
		i, err := b.s.ApproveIntegration(ctx, req.UUID, []string{"read"}, "", 0)
		if err != nil {
			t.Fatal(err)
		}
		older := backupDir(t, b.s)
		if _, err := b.s.UpdateUser(ctx, i.UUID+":", func(u *User) error { u.Role = RoleGuest; return nil }, 0); err != nil {
			t.Fatal(err)
		}
		if rep, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeIntegrations}, Source: older}); err != nil {
			t.Fatalf("restore: %v %+v", err, rep)
		}
		limited(t, b, i.UUID+":", true)
	})

	// the integrations bring no stay rows and none of the regular users: one
	// whose flag an administrator cleared keeps it cleared
	t.Run("a regular user, the integrations alone", func(t *testing.T) {
		t.Parallel()
		b := tenantBox(t)
		b.stay(t, "villa", "mia", lh(-1), lh(30))
		if u, err := b.s.ClearScoped(ctx, "mia", 0, nil); err != nil || u.Scoped {
			t.Fatalf("clear: %v, scoped %v", err, u.Scoped)
		}
		if rep, err := b.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeIntegrations}, Source: backupDir(t, b.s)}); err != nil {
			t.Fatalf("restore: %v %+v", err, rep)
		}
		if b.user(t, "mia").Scoped {
			t.Error("a restore of the integrations flagged a regular user")
		}
	})

	t.Run("restricted, the flag in the backup alone", func(t *testing.T) {
		t.Parallel()
		from := tenantBox(t)
		add(t, from, "tom", "tenant")
		flag(t, from.s, true)
		source := backupDir(t, from.s)
		b := tenantBox(t)
		const said = "stay limited to their apartments"
		sel := RestoreSelection{Scopes: []string{ScopeUsers}, Source: source, Restricted: true, DryRun: true}
		rep, err := b.s.Restore(ctx, sel)
		if err != nil {
			t.Fatalf("dry: %v", err)
		}
		if strings.Contains(b.log.String(), said) {
			t.Errorf("a dry run logs what it did not do: %s", b.log)
		}
		sel.DryRun, sel.AccountsConfirm = false, rep.AccountsOnly.Hash
		if rep, err := b.s.Restore(ctx, sel); err != nil {
			t.Fatalf("restore: %v %+v", err, rep)
		}
		if !strings.Contains(b.log.String(), said) {
			t.Errorf("the restore does not log the users it limited: %s", b.log)
		}
		limited(t, b, "tom", true)
	})
}
