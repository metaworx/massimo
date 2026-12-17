// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"testing"
	"time"
)

// The count of apartments with a user (ApartmentsWithUsers), which the
// server's shared-LAN alert reads, and its time rule (stayMakesAUser, D52-A
// of AP Apartments v1.4: a live stay not past at now). The cases of the time
// rule sit together in timeRuleCases: where D52 is ever changed, these rows
// are what changes (B: any live row counts, C: only a current stay does),
// with stayMakesAUser.
func TestApartmentsWithUsers(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newApartmentBox(t)
	count := func() int {
		t.Helper()
		n, err := b.s.ApartmentsWithUsers(ctx, b.s.Now())
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(); n != 0 {
		t.Fatalf("no stay: %d", n)
	}

	// The time rule, per kind of stay at the store's clock, then 6 hours on.
	timeRuleCases := []struct {
		name         string
		starts, ends string
		now, later   bool // counts now, counts 6 hours later
	}{
		{"current, open end", lh(-1), "", true, true},
		{"current, ends in 5 hours", lh(-1), lh(5), true, false},
		{"coming", lh(2), lh(30), true, true},
		{"coming, ends within 6 hours", lh(2), lh(4), true, false},
		{"always", "", "", true, true},
	}
	for i, c := range timeRuleCases {
		key := "case" + string(rune('a'+i))
		if _, err := b.s.AddApartment(ctx, Apartment{Key: key}, 0); err != nil {
			t.Fatal(err)
		}
		_, err := b.s.AddStay(ctx, key, "bob", c.starts, c.ends, 0)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		want := func(w bool) int {
			if w {
				return 1
			}
			return 0
		}
		if n := count(); n != want(c.now) {
			t.Errorf("%s: %d at now, want %d", c.name, n, want(c.now))
		}
		later, err := b.s.ApartmentsWithUsers(ctx, b.s.Now().Add(6*time.Hour))
		if err != nil || later != want(c.later) {
			t.Errorf("%s: %d 6 hours on (%v), want %d", c.name, later, err, want(c.later))
		}
		if _, err := b.s.DeleteApartment(ctx, key, 0); err != nil {
			t.Fatal(err)
		}
	}

	// A stay that is past at the clock does not count, and stays as a row.
	if _, err := b.s.AddStay(ctx, "casa", "carol", lh(-1), lh(3), 0); err != nil {
		t.Fatal(err)
	}
	if count() != 1 {
		t.Fatal("a current stay does not count")
	}
	b.clock.Add(4 * time.Hour)
	if n := count(); n != 0 {
		t.Errorf("a past stay counts: %d", n)
	}
	if a, _, _ := b.s.Apartment(ctx, "casa"); len(a.Stays) != 1 {
		t.Errorf("the past stay is no row: %+v", a.Stays)
	}

	// What else makes it end: the user removed, the apartment removed; and
	// two stays of two apartments count two.
	b.clock.Add(-4 * time.Hour)
	if count() != 1 {
		t.Fatal("the stay is back")
	}
	if _, err := b.s.AddApartment(ctx, Apartment{Key: "villa"}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.AddStay(ctx, "villa", "bob", lh(1), "", 0); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 2 {
		t.Errorf("two apartments: %d", n)
	}
	if _, err := b.s.AddStay(ctx, "villa", "carol", lh(1), "", 0); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 2 {
		t.Errorf("two users of one apartment count once: %d", n)
	}
	if _, err := b.s.DeleteApartment(ctx, "villa", 0); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 1 {
		t.Errorf("an apartment removed: %d", n)
	}
	if err := b.s.DeleteUser(ctx, "carol", 0); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 0 {
		t.Errorf("the user removed: %d", n)
	}
}

// The shared-LAN alert's record is the box's own: a restore of the settings
// neither takes it from a backup nor clears it.
func TestProxyApartmentsToldStaysThroughARestore(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	a := newRestoreBox(t)
	if err := a.s.SetSetting(ctx, ProxyApartmentsToldKey, true); err != nil {
		t.Fatal(err)
	}
	from := backupDir(t, a.s) // a backup that holds the record true
	s := open(t, t.TempDir())
	if err := s.SetSetting(ctx, ProxyApartmentsToldKey, false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Restore(ctx, RestoreSelection{Scopes: []string{ScopeSettings}, Source: from}); err != nil {
		t.Fatal(err)
	}
	if v, ok, err := s.SettingBool(ctx, ProxyApartmentsToldKey); err != nil || !ok || v {
		t.Errorf("the record after a restore: %v %v %v", v, ok, err)
	}
	// and a box with none gets none
	s2 := open(t, t.TempDir())
	if _, err := s2.Restore(ctx, RestoreSelection{Scopes: []string{ScopeSettings}, Source: from}); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s2.Setting(ctx, ProxyApartmentsToldKey); ok {
		t.Error("a restore brought the record")
	}
}
