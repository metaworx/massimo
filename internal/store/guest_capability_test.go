// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"
)

// guestSet is the capabilities a guest role may hold (D59-A, D60-B; the
// heating units' two, AP HeatSource).
var guestSet = []string{"guests", "lock", "notifications", "preferences", "read", "setpoint", "units.control", "units.read"}

// guestSet405 is the guest set as migration 0405 names it, frozen there.
var guestSet405 = guestSet[:6:6]

func capsOf(t *testing.T, s *Store, key string) []string {
	t.Helper()
	r, ok, err := s.Role(context.Background(), key)
	if err != nil || !ok {
		t.Fatalf("role %s: %v %v", key, ok, err)
	}
	return r.Capabilities
}

func wantGuestCap(t *testing.T, what string, err error, capability string) {
	t.Helper()
	var ge *GuestCapabilityError
	if !errors.Is(err, ErrGuestCapability) || !errors.As(err, &ge) || ge.Capability != capability {
		t.Errorf("%s: %v, want ErrGuestCapability naming %s", what, err, capability)
	}
}

// A guest-flagged role holds the guest set and nothing else: AddRole and
// UpdateRole refuse any other capability, naming it, and the flag on a role
// that holds one.
func TestGuestRoleHoldsOnlyTheGuestSet(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s := open(t, t.TempDir())
	if got := GuestCapabilities(); !slices.Equal(sortedCopy(got), guestSet) {
		t.Fatalf("the guest set %v", got)
	}
	// the set is accepted
	if r, err := s.AddRole(ctx, Role{Key: "visitor", Guest: true, Capabilities: guestSet}, 0); err != nil || !r.Guest || !slices.Equal(r.Capabilities, guestSet) {
		t.Fatalf("the guest set on a guest role: %+v %v", r, err)
	}
	// configure, and what a scope drops, are refused, the first of the sorted set named
	_, err := s.AddRole(ctx, Role{Key: "hand", Guest: true, Capabilities: []string{"read", "configure"}}, 0)
	wantGuestCap(t, "AddRole with configure", err, "configure")
	_, err = s.AddRole(ctx, Role{Key: "hand", Guest: true, Capabilities: []string{"read", "rename", "configure"}}, 0)
	wantGuestCap(t, "AddRole with rename and configure", err, "configure")
	// a capability that includes another (update includes restart) is refused as itself
	_, err = s.AddRole(ctx, Role{Key: "hand", Guest: true, Capabilities: []string{"update"}}, 0)
	wantGuestCap(t, "AddRole with update", err, "update")
	if _, ok, _ := s.Role(ctx, "hand"); ok {
		t.Error("a refused role was added")
	}
	// UpdateRole: the built-in guest, and a created guest role
	_, err = s.UpdateRole(ctx, RoleGuest, func(r *Role) error { r.Capabilities = append(r.Capabilities, "configure"); return nil }, 0)
	wantGuestCap(t, "UpdateRole of guest with configure", err, "configure")
	_, err = s.UpdateRole(ctx, "visitor", func(r *Role) error { r.Capabilities = []string{"restart"}; return nil }, 0)
	wantGuestCap(t, "UpdateRole of visitor with restart", err, "restart")
	if got := capsOf(t, s, "visitor"); !slices.Equal(got, guestSet) {
		t.Errorf("a refused update changed the set: %v", got)
	}
	if got := capsOf(t, s, RoleGuest); !slices.Equal(got, []string{"read", "setpoint", "units.read"}) {
		t.Errorf("the built-in guest %v", got)
	}
	// the guest set is taken by the built-in guest
	if _, err := s.UpdateRole(ctx, RoleGuest, func(r *Role) error { r.Capabilities = guestSet; return nil }, 0); err != nil {
		t.Errorf("the guest set on the built-in guest: %v", err)
	}
	// the flag on a role that holds configure is refused; on one that holds none it is not
	if _, err := s.AddRole(ctx, Role{Key: "plain", Capabilities: []string{"read", "configure"}}, 0); err != nil {
		t.Fatal(err)
	}
	_, err = s.UpdateRole(ctx, "plain", func(r *Role) error { r.Guest = true; return nil }, 0)
	wantGuestCap(t, "the flag on a role holding configure", err, "configure")
	if r, _, _ := s.Role(ctx, "plain"); r.Guest {
		t.Error("the flag was set")
	}
	if _, err := s.UpdateRole(ctx, "plain", func(r *Role) error { r.Guest = true; r.Capabilities = []string{"read"}; return nil }, 0); err != nil {
		t.Errorf("the flag with the set cut: %v", err)
	}
	// a role that is no guest role keeps configure
	if _, err := s.UpdateRole(ctx, RoleViewer, func(r *Role) error { r.Capabilities = []string{"read", "configure"}; return nil }, 0); err != nil {
		t.Errorf("configure on viewer: %v", err)
	}
}

func sortedCopy(l []string) []string {
	l = slices.Clone(l)
	slices.Sort(l)
	return l
}

// Migration 0405 takes every capability outside the guest set from every
// guest role: the built-in guest loses configure, the others' sets are not
// touched, and the down part still takes the file to 404 (it does not give
// the capability back).
func TestScopeBoundMigrationStripsGuestRoles(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	clock := fixedClock()
	at304 := t.TempDir()
	migrateOnly(t, at304, migrationsUpTo(t, 404), clock)
	dir := copyStore(t, at304)
	before := map[string][]string{}
	{
		s := newStore(dir, Options{Logger: quiet(), Now: clock, migrations: migrationsUpTo(t, 404), readerVersion: 404})
		if err := s.open(false); err != nil {
			t.Fatal(err)
		}
		// 0302 has taken configure from the guest of a set nobody changed;
		// this one is an owner's own, which only 0405 strips
		if _, err := s.db.ExecContext(ctx, `INSERT INTO role_capabilities (role_id, capability) SELECT id, 'configure' FROM roles WHERE key = 'guest'`); err != nil {
			t.Fatal(err)
		}
		for _, k := range []string{RoleOwner, RoleManager, RoleOperator, RoleGuest, RoleViewer, RoleIntegration} {
			rows, err := s.db.QueryContext(ctx, `SELECT c.capability FROM role_capabilities c JOIN roles r ON r.id = c.role_id WHERE r.key = ? ORDER BY 1`, k)
			if err != nil {
				t.Fatal(err)
			}
			before[k] = []string{}
			for rows.Next() {
				var c string
				rows.Scan(&c)
				before[k] = append(before[k], c)
			}
			rows.Close()
		}
		s.Close()
	}
	if !slices.Contains(before[RoleGuest], "configure") {
		t.Fatalf("the guest of 404 holds %v", before[RoleGuest])
	}
	up := Options{Logger: quiet(), Now: clock, migrations: migrationsUpTo(t, 405)}
	s, err := Open(dir, up)
	if err != nil {
		t.Fatal(err)
	}
	for k, was := range before {
		want := was
		if k == RoleGuest {
			want = slices.DeleteFunc(slices.Clone(was), func(c string) bool { return c == "configure" })
		}
		if got := capsOf(t, s, k); !slices.Equal(got, want) {
			t.Errorf("role %s holds %v after 0405, want %v", k, got, want)
		}
	}
	if r, _, _ := s.Role(ctx, RoleGuest); !r.Guest || r.Version != 1 {
		t.Errorf("the built-in guest: guest %v version %d", r.Guest, r.Version)
	}
	// a custom guest role holds more by a write around the store (a file made
	// before the rule): the statement of the migration strips it too, and
	// leaves a role that is no guest role alone
	if _, err := s.AddRole(ctx, Role{Key: "visitor", Capabilities: append(slices.Clone(guestSet405), "configure", "update")}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE roles SET guest = 1 WHERE key = 'visitor'`); err != nil {
		t.Fatal(err)
	}
	sql, err := fs.ReadFile(embeddedMigrations(), "0405_scope_bound.sql")
	if err != nil {
		t.Fatal(err)
	}
	stmt := string(sql)
	stmt = stmt[strings.Index(stmt, "DELETE FROM role_capabilities"):]
	stmt = stmt[:strings.Index(stmt, ";")+1]
	if _, err := s.db.ExecContext(ctx, stmt); err != nil {
		t.Fatal(err)
	}
	if got := capsOf(t, s, "visitor"); !slices.Equal(got, guestSet405) {
		t.Errorf("a custom guest role after the strip: %v", got)
	}
	if got := capsOf(t, s, RoleOperator); !slices.Equal(got, before[RoleOperator]) {
		t.Errorf("operator after the strip: %v", got)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM roles WHERE key = 'visitor'`); err != nil {
		// the role holds no user: its rows go with it
		t.Fatal(err)
	}
	s.Close()
	if d, err := Downgrade(dir, 404, up); err != nil || d.To != 404 {
		t.Fatalf("downgrade %+v %v", d, err)
	}
	old, err := Open(dir, Options{Logger: quiet(), migrations: migrationsUpTo(t, 404), readerVersion: 404})
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	var got string
	if err := old.db.QueryRowContext(ctx, `SELECT group_concat(c.capability) FROM (SELECT c.capability FROM role_capabilities c JOIN roles r ON r.id = c.role_id WHERE r.key = 'guest' ORDER BY 1) c`).Scan(&got); err != nil || got != "read,setpoint" {
		t.Errorf("the guest after the down part: %q %v", got, err)
	}
}

// A restore strips what a guest role may not hold from the roles it brings,
// logs it and does not fail; a restricted restore adds a missing guest role
// without capabilities.
func TestRestoreStripsGuestRoles(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	// a backup of a build before the rule: raw rows
	if _, err := b.s.AddRole(ctx, Role{Key: "visitor", Capabilities: []string{"read", "lock"}}, 0); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`UPDATE roles SET guest = 1 WHERE key = 'visitor'`,
		`INSERT INTO role_capabilities (role_id, capability) SELECT id, 'configure' FROM roles WHERE key IN ('guest', 'visitor')`,
		`INSERT INTO role_capabilities (role_id, capability) SELECT id, 'update' FROM roles WHERE key = 'visitor'`,
	} {
		if _, err := b.s.db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := b.s.AddUser(ctx, User{Name: "vera", Role: "visitor"}, "", 0); err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, b.s)

	c := newScopeBox(t)
	if rep, err := c.s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeUsers}, Source: from}); err != nil {
		t.Fatalf("restore: %v %+v", err, rep)
	}
	if got := capsOf(t, c.s, RoleGuest); !slices.Equal(got, []string{"read", "setpoint", "units.read"}) {
		t.Errorf("the restored guest holds %v", got)
	}
	if got := capsOf(t, c.s, "visitor"); !slices.Equal(got, []string{"lock", "read"}) {
		t.Errorf("the restored custom guest role holds %v", got)
	}
	if got := capsOf(t, c.s, RoleOperator); !slices.Contains(got, "configure") {
		t.Errorf("operator lost configure: %v", got)
	}
	if n := strings.Count(c.log.String(), "may not hold"); n != 1 {
		t.Errorf("%d log lines about it:\n%s", n, c.log.String())
	}

	// a restricted restore into a box that lacks the role: no capability at all
	d := newScopeBox(t)
	sel := RestoreSelection{Scopes: []string{ScopeUsers}, Source: from, Restricted: true, DryRun: true}
	rep, err := d.s.Restore(ctx, sel)
	if err != nil {
		t.Fatalf("dry: %v", err)
	}
	sel.DryRun, sel.AccountsConfirm = false, rep.AccountsOnly.Hash
	if _, err := d.s.Restore(ctx, sel); err != nil {
		t.Fatalf("restricted: %v", err)
	}
	r, ok, err := d.s.Role(ctx, "visitor")
	if err != nil || !ok || !r.Guest || len(r.Capabilities) != 0 {
		t.Errorf("the role a restricted restore added: %+v %v %v", r, ok, err)
	}
}
