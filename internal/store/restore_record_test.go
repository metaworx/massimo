// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import "testing"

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
