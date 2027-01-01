// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"slices"
	"strings"
	"testing"
)

// unitScopes is the scope box (casa with room 1, villa with room 2) with an
// integration and its units "boiler" and "pump".
type unitScopes struct {
	scopeBox
	integration  Integration
	boiler, pump Unit
}

func newUnitScopes(t *testing.T) unitScopes {
	t.Helper()
	b := unitScopes{scopeBox: newScopeBox(t)}
	b.integration = integrationOnly(t, b.s)
	for key, u := range map[string]*Unit{"boiler": &b.boiler, "pump": &b.pump} {
		put, _, err := b.s.PutUnit(context.Background(), b.integration.ID, key, []byte(boilerDescription), b.integration.UserID)
		if err != nil {
			t.Fatal(err)
		}
		*u = put
	}
	return b
}

func (b unitScopes) put(t *testing.T, apt string, u Unit) {
	t.Helper()
	if _, _, err := b.s.AddApartmentUnit(context.Background(), apt, u.UUID, 0); err != nil {
		t.Fatal(err)
	}
}

// units are a scope's apartments with the units of each, as
// "casa:boiler,pump villa:".
func (b unitScopes) units(sc *Scope) string {
	var out []string
	for _, a := range sc.Apartments {
		var names []string
		for _, u := range a.Units {
			names = append(names, map[string]string{b.boiler.UUID: "boiler", b.pump.UUID: "pump"}[u])
		}
		slices.Sort(names)
		out = append(out, a.Key+":"+strings.Join(names, ","))
	}
	return strings.Join(out, " ")
}

func (b unitScopes) wantUnits(t *testing.T, who string, sc *Scope, want string) {
	t.Helper()
	if got := b.units(sc); got != want {
		t.Errorf("%s: units %q, want %q", who, got, want)
	}
}

// A scope holds the units of each of its apartments, the lost ones left out,
// and an apartment without rooms has its units all the same.
func TestScopeApartmentUnits(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newUnitScopes(t)
	if _, err := b.s.AddApartment(ctx, Apartment{Key: "empty"}, 0); err != nil {
		t.Fatal(err)
	}
	b.put(t, "casa", b.boiler)
	b.put(t, "casa", b.pump)
	b.put(t, "empty", b.pump)
	b.stay(t, "casa", "bob", lh(-1), "")
	b.stay(t, "empty", "bob", lh(-1), "")
	sc := b.scope(t, "bob")
	b.wantUnits(t, "bob", sc, "casa:boiler,pump empty:pump")
	casa := sc.Apartments[0]
	if !casa.HoldsUnit(b.boiler.UUID) || sc.Apartments[1].HoldsUnit(b.boiler.UUID) {
		t.Errorf("who holds the boiler: %+v", sc.Apartments)
	}
	// a command names the pump, so that its row stays, marked deleted
	unitCommand(t, b.s, b.pump)
	if _, err := b.s.DeleteUnit(ctx, b.integration.ID, "pump", 0, nil); err != nil {
		t.Fatal(err)
	}
	sc = b.scope(t, "bob")
	b.wantUnits(t, "with the pump deleted", sc, "casa:boiler empty:")
	if sc.Apartments[0].HoldsUnit(b.pump.UUID) {
		t.Errorf("casa holds the deleted pump: %+v", sc.Apartments[0])
	}
}

// Of two scopes at once a unit stays only where both hold it, by its uuid,
// whichever apartment the second scope has it in; a unit of an apartment of
// the second that shares no room does not count.
func TestNarrowScopesIntersectsUnits(t *testing.T) {
	t.Parallel()
	apt := func(key string, room string, units ...string) ScopeApartment {
		a := ScopeApartment{UUID: key, Key: key, Rooms: []string{}, Units: units}
		if room != "" {
			a.Rooms = []string{room}
		}
		return a
	}
	scope := func(apts ...ScopeApartment) *Scope {
		sc := &Scope{Rooms: []string{}, Apartments: apts}
		for _, a := range apts {
			sc.Rooms = append(sc.Rooms, a.Rooms...)
		}
		sortScope(sc)
		return sc
	}
	user := scope(apt("a", "r1", "u", "v"))
	for name, c := range map[string]struct {
		bound *Scope
		want  []string
	}{
		"the same apartment without u":   {scope(apt("a", "r1", "v")), []string{"v"}},
		"no units":                       {scope(apt("a", "r1")), []string{}},
		"u in another apartment":         {scope(apt("a", "r1"), apt("b", "r1", "u")), []string{"u"}},
		"u and v in two apartments":      {scope(apt("a", "r1", "v"), apt("b", "r1", "u")), []string{"u", "v"}},
		"u in an apartment of no shared": {scope(apt("a", "r1"), apt("b", "r2", "u")), []string{}},
		"u in an apartment of no rooms":  {scope(apt("a", "r1"), apt("b", "", "u")), []string{}},
	} {
		got := NarrowScopes(user, c.bound)
		if len(got.Apartments) != 1 || !slices.Equal(got.Apartments[0].Units, c.want) {
			t.Errorf("%s: %+v, want units %v", name, got.Apartments, c.want)
		}
	}
	// the scopes given are left as they were
	if !slices.Equal(user.Apartments[0].Units, []string{"u", "v"}) {
		t.Errorf("the user's scope was changed: %+v", user.Apartments)
	}
}

// A user bounded by its maker holds a unit only where the maker does, and of
// the apartments left after the bound; bounded by a copy, which holds rooms
// alone, none.
func TestScopeBoundUnits(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newUnitScopes(t)
	// casa shares room 1 with loft, which the maker stays in
	if _, err := b.s.AddApartment(ctx, Apartment{Key: "loft"}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.AddApartment(ctx, Apartment{Key: "shed"}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := b.s.AddApartmentRoom(ctx, "loft", b.rooms[0].UUID, 0); err != nil {
		t.Fatal(err)
	}
	b.put(t, "casa", b.boiler)
	b.put(t, "casa", b.pump)
	b.put(t, "loft", b.pump)
	b.put(t, "shed", b.boiler)
	b.stay(t, "loft", "mia", lh(-1), "")
	b.stay(t, "shed", "mia", lh(-1), "")
	b.make(t, "gus", RoleGuest, "mia")
	b.make(t, "hal", RoleManager, "mia")
	b.stay(t, "casa", "gus", lh(-1), "")

	// own and bound: casa stays for the shared room, without the boiler,
	// which mia holds in an apartment of no room alone
	b.wantUnits(t, "gus", b.scope(t, "gus"), "casa:pump")
	// bound alone: the shed, which holds no room, is not listed
	b.wantUnits(t, "hal", b.scope(t, "hal"), "loft:pump")
	// the maker itself is not bounded
	b.wantUnits(t, "mia", b.scope(t, "mia"), "loft:pump shed:boiler")

	// the maker loses the unit, and with its removal the copy of its scope
	// gives none back, whatever the apartments of its rooms hold
	if _, err := b.s.RemoveApartmentUnit(ctx, "loft", b.pump.UUID, 0); err != nil {
		t.Fatal(err)
	}
	b.wantUnits(t, "gus after the removal", b.scope(t, "gus"), "casa:")
	b.put(t, "loft", b.pump)
	b.wantUnits(t, "gus with the unit back", b.scope(t, "gus"), "casa:pump")
	if _, err := b.s.RemoveApartmentUnit(ctx, "loft", b.pump.UUID, 0); err != nil {
		t.Fatal(err)
	}
	b.wantUnits(t, "gus while the maker lives", b.scope(t, "gus"), "casa:")
	if err := b.s.DeleteUser(ctx, "mia", 0); err != nil {
		t.Fatal(err)
	}
	b.wantUnits(t, "gus of the copy", b.scope(t, "gus"), "casa:")
	b.wantUnits(t, "hal of the copy", b.scope(t, "hal"), "casa: loft:")
}
