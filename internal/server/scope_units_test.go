// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"testing"

	"go.metaworx.ch/massimo/internal/store"
)

// A unit put into an apartment or taken out of it is another scope, so that
// what was opened with the old one is let go.
func TestSameScopeComparesUnits(t *testing.T) {
	t.Parallel()
	of := func(units ...string) *store.Scope {
		return &store.Scope{Rooms: []string{"r"}, Apartments: []store.ScopeApartment{{UUID: "a", Rooms: []string{"r"}, Units: units}}}
	}
	if !sameScope(of("u"), of("u")) {
		t.Error("the same units read as another scope")
	}
	if sameScope(of("u"), of()) || sameScope(of("u"), of("v")) {
		t.Error("another unit reads as the same scope")
	}
}
