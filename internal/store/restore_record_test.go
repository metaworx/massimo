// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"testing"
)

// A restore of an older backup does not lower users.factor_begun, or the
// user would again set a factor up as one of a provider alone: it stays
// where it was set here, and is set where the restore empties a password.
// A user who keeps their password is not marked, a user new from the
// backup has its value, and a dry run writes nothing (ANALYSIS
// ReviewThree, M1).
func TestRestoreKeepsPasswordRecord(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s := open(t, t.TempDir())
	if _, err := s.AddUser(ctx, User{Name: "root", Role: RoleOwner}, "", 0); err != nil {
		t.Fatal(err)
	}
	ids := map[string]int64{}
	add := func(name, password string) {
		t.Helper()
		u, err := s.AddUser(ctx, User{Name: name, Role: RoleViewer}, password, 0)
		if err != nil {
			t.Fatal(err)
		}
		ids[name] = u.ID
	}
	password := func(name, password string) {
		t.Helper()
		if err := s.SetPassword(ctx, name, password, 0); err != nil {
			t.Fatal(err)
		}
	}
	code := func(name string) {
		t.Helper()
		if _, _, err := s.GivePasswordCode(ctx, ids[name], 0); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"removed", "coded", "emptied", "plain", "before"} {
		add(name, "")
	}
	add("keeps", "placeholder-pass-1")
	code("before")
	dir := backupDir(t, s)

	password("removed", "placeholder-pass-1")
	password("removed", "")
	code("coded")
	password("emptied", "placeholder-pass-1")

	recorded := func(st *Store, what string, want map[string]bool) {
		t.Helper()
		for name, w := range want {
			u, ok, err := st.User(ctx, name)
			if err != nil || !ok {
				t.Fatalf("%s: user %s: %v %v", what, name, ok, err)
			}
			if got, err := st.FactorBegun(ctx, u.ID); err != nil || got != w {
				t.Errorf("%s: %s recorded %v %v, want %v", what, name, got, err, w)
			}
		}
	}
	sel := RestoreSelection{Scopes: []string{ScopeUsers}, Source: dir, DryRun: true}
	if _, err := s.Restore(ctx, sel); err != nil {
		t.Fatal(err)
	}
	recorded(s, "a dry run", map[string]bool{"removed": true, "coded": true, "emptied": false, "plain": false, "keeps": false, "before": true})
	sel.DryRun = false
	if _, err := s.Restore(ctx, sel); err != nil {
		t.Fatal(err)
	}
	s = reopen(t, s, "")
	recorded(s, "the restore", map[string]bool{"removed": true, "coded": true, "emptied": true, "plain": false, "keeps": false, "before": true})

	// a store that has none of these users takes the backup's value
	to := open(t, t.TempDir())
	if _, err := to.Restore(ctx, sel); err != nil {
		t.Fatal(err)
	}
	to = reopen(t, to, "")
	recorded(to, "new from the backup", map[string]bool{"removed": false, "coded": false, "emptied": false, "plain": false, "keeps": false, "before": true})
}

// An account a restricted restore brings back comes without its password,
// which is recorded as removed, also where it was removed here; one that
// never had a password is left as it is (ANALYSIS ReviewThree, M1).
func TestRestoreRestrictedRecordsPasswordLeftOut(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	old := open(t, t.TempDir())
	for name, password := range map[string]string{"anna": "anna's secret", "never": "", "rita": ""} {
		if _, err := old.AddUser(ctx, User{Name: name, Role: RoleViewer}, password, 0); err != nil {
			t.Fatal(err)
		}
	}
	// removed before the backup: the backup's record says it
	if _, err := old.AddUser(ctx, User{Name: "gail", Role: RoleViewer}, "gail's secret", 0); err != nil {
		t.Fatal(err)
	}
	if err := old.SetPassword(ctx, "gail", "", 0); err != nil {
		t.Fatal(err)
	}
	// here, rita had a password and was removed
	s := openFresh(t, backupDir(t, old))
	if _, err := s.db.ExecContext(ctx, `DELETE FROM users WHERE name <> 'rita'`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddUser(ctx, User{Name: "olga", Role: RoleOwner}, "olga's secret", 0); err != nil {
		t.Fatal(err)
	}
	if err := s.SetPassword(ctx, "rita", "rita's secret", 0); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteUser(ctx, "rita", 0); err != nil {
		t.Fatal(err)
	}
	sel := RestoreSelection{Scopes: []string{ScopeUsers}, Source: backupDir(t, old), Restricted: true, DryRun: true}
	plan, err := s.Restore(ctx, sel)
	if err != nil || plan.AccountsOnly == nil {
		t.Fatal(err)
	}
	sel.DryRun, sel.AccountsConfirm = false, plan.AccountsOnly.Hash
	if _, err := s.Restore(ctx, sel); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"anna": true, "gail": true, "rita": true, "never": false} {
		u, ok, err := s.User(ctx, name)
		if err != nil || !ok || u.HasPassword {
			t.Fatal(name, ok, err, u.HasPassword)
		}
		if got, err := s.FactorBegun(ctx, u.ID); err != nil || got != want {
			t.Errorf("%s: recorded %v %v, want %v", name, got, err, want)
		}
	}
}
