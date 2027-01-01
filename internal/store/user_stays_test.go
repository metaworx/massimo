// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"testing"
)

// StaysOf lists a user's own stays of any date, a removed apartment's
// among them marked, by their start, and nobody else's.
func TestStaysOf(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	b := newScopeBox(t)
	bob, carol := b.user(t, "bob"), b.user(t, "carol")
	if got, err := b.s.StaysOf(ctx, bob.UUID); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("a user without stays: %v %v", got, err)
	}
	b.stay(t, "villa", "bob", "2026-12-20T10:00", "2026-12-22T10:00")
	b.stay(t, "casa", "bob", "2026-12-01T10:00", "2026-12-03T10:00")
	b.stay(t, "casa", "carol", "2026-12-05T10:00", "2026-12-06T10:00")
	got, err := b.s.StaysOf(ctx, bob.UUID)
	if err != nil || len(got) != 2 {
		t.Fatalf("bob's stays: %v %v", got, err)
	}
	if got[0].ApartmentKey != "casa" || got[1].ApartmentKey != "villa" || got[0].ApartmentRemoved {
		t.Errorf("by start: %+v", got)
	}
	if lo, hi := got[0].LocalRange(); lo != "2026-12-01T10:00" || hi != "2026-12-03T10:00" {
		t.Errorf("the local range %q %q", lo, hi)
	}
	// a removed apartment keeps the row, marked
	if _, err := b.s.DeleteApartment(ctx, "villa", 0); err != nil {
		t.Fatal(err)
	}
	if got, _ = b.s.StaysOf(ctx, bob.UUID); len(got) != 2 || got[0].ApartmentRemoved || !got[1].ApartmentRemoved {
		t.Errorf("a removed apartment: %+v", got)
	}
	// a coming stay that a write ends is deleted and no longer listed
	coming := b.stay(t, "casa", "carol", "2026-12-10T10:00", "2026-12-11T10:00")
	if got, _ = b.s.StaysOf(ctx, carol.UUID); len(got) != 2 {
		t.Fatalf("carol's before: %+v", got)
	}
	if _, deleted, err := b.s.EndStay(ctx, "casa", "carol", coming.ID, false, 0); err != nil || !deleted {
		t.Fatalf("EndStay: %v %v", deleted, err)
	}
	if got, _ = b.s.StaysOf(ctx, carol.UUID); len(got) != 1 || got[0].ID == coming.ID {
		t.Errorf("after the end: %+v", got)
	}
	if got, _ = b.s.StaysOf(ctx, carol.UUID); len(got) != 1 || got[0].UserUUID != carol.UUID {
		t.Errorf("carol's: %+v", got)
	}
}

// A stay with neither end has no local start or end and no instants; one with
// an end alone starts at its creation.
func TestStayLocalRangeOpenEnds(t *testing.T) {
	t.Parallel()
	if lo, hi := (Stay{}).LocalRange(); lo != "" || hi != "" {
		t.Errorf("neither end: %q %q", lo, hi)
	}
	if from, to := (Stay{}).Instants(); !from.IsZero() || !to.IsZero() {
		t.Errorf("neither end: %v %v", from, to)
	}
	st := Stay{EndsLocal: "2026-12-03T10:00", CreatedAt: apartmentDay}
	if lo, hi := st.LocalRange(); lo == "" || hi != "2026-12-03T10:00" {
		t.Errorf("an end alone: %q %q", lo, hi)
	}
}
