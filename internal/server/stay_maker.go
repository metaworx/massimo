// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A scoped maker's stays (AP Apartments v1.4, Block 9, part 9e; the plan's
// Block 9 item 5, D36-A, survey gap 5): a scoped holder of guests gives a
// stay to a user it made, in an apartment of its scope, and within its own
// stay there; anything else is 400 stay_outside_yours, and a user it did not
// make, or one that does not exist, is not told apart from it. An unscoped
// holder of apartments gives stays as Block 4 has it. The stay routes' guard (Q5-A)
// is lifted by AP Apartments v1.5, Block 12.

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// stayWindow is a stretch [lo, hi) of an apartment's local time, as the
// texts Stay.Range gives, which compare as the times do.
type stayWindow struct{ lo, hi string }

// mergeWindows sorts windows and joins those that overlap or touch.
func mergeWindows(ws []stayWindow) []stayWindow {
	slices.SortFunc(ws, func(a, b stayWindow) int { return strings.Compare(a.lo, b.lo) })
	var out []stayWindow
	for _, w := range ws {
		if w.lo >= w.hi {
			continue
		}
		if n := len(out); n > 0 && w.lo <= out[n-1].hi {
			if w.hi > out[n-1].hi {
				out[n-1].hi = w.hi
			}
			continue
		}
		out = append(out, w)
	}
	return out
}

// intersectWindows is the stretches that both lists hold.
func intersectWindows(a, b []stayWindow) []stayWindow {
	var out []stayWindow
	for _, x := range mergeWindows(a) {
		for _, y := range mergeWindows(b) {
			lo, hi := max(x.lo, y.lo), min(x.hi, y.hi)
			if lo < hi {
				out = append(out, stayWindow{lo, hi})
			}
		}
	}
	return mergeWindows(out)
}

// covers says that one window of ws holds the stretch [lo, hi).
func covers(ws []stayWindow, lo, hi string) bool {
	for _, w := range mergeWindows(slices.Clone(ws)) {
		if w.lo <= lo && hi <= w.hi {
			return true
		}
	}
	return false
}

// windowsOf is when the scope of user u holds in the apartment aptUUID, as
// stretches of its local time: the user's own stays there where its own
// scope applies (a row of any date, the sticky flag or a guest role), cut by
// its maker's windows where it is bound by its maker (P4). A maker that is
// removed leaves a copy of rooms, which has no times, and so does a chain
// beyond store.MaxScopeDepth or one that cannot be followed: none. A user
// that is scoped by neither has none either, so that the answer fails
// closed.
func windowsOf(ctx context.Context, st *store.Store, u store.User, aptUUID string, depth int) ([]stayWindow, error) {
	rows, err := st.StaysOf(ctx, u.UUID)
	if err != nil {
		return nil, err
	}
	var own []stayWindow
	for _, row := range rows {
		if row.ApartmentUUID == aptUUID && !row.ApartmentRemoved {
			lo, hi := row.Range()
			own = append(own, stayWindow{lo, hi})
		}
	}
	ownApplies := len(rows) > 0 || u.Scoped || u.GuestRole
	switch {
	case !u.BoundByMaker && ownApplies:
		return mergeWindows(own), nil
	case !u.BoundByMaker:
		return nil, nil
	case depth >= store.MaxScopeDepth || u.InvitedBy == 0:
		return nil, nil
	}
	maker, ok, err := st.UserByID(ctx, u.InvitedBy)
	if err != nil || !ok {
		return nil, err
	}
	// a removed maker: the name's user is another, or none
	if live, ok, err := st.User(ctx, maker.Name); err != nil || !ok || live.ID != maker.ID {
		return nil, err
	}
	up, err := windowsOf(ctx, st, maker, aptUUID, depth+1)
	if err != nil {
		return nil, err
	}
	if !ownApplies {
		return up, nil
	}
	return intersectWindows(own, up), nil
}

// makerStay is what a scoped maker's stay request reaches: the user, whom
// the maker made, and the apartment, one of its scope.
type makerStay struct {
	user store.User
	apt  store.ScopeApartment
}

// outsideYours is the answer to a stay that lies outside what a scoped
// maker may give.
func outsideYours() error {
	return refuse(http.StatusBadRequest, codeStayOutsideYours)
}

// stayCapability is what a stay route asks of the principal before the
// guard does: an unscoped caller holds apartments, a scoped one guests (the
// route is registered with guests, and allowed lets an unscoped holder of
// apartments through; a holder of guests alone is no keeper of the stays).
func stayCapability(p *principal) error {
	if p.scoped() {
		if !p.has("guests") {
			return refuseCapability(p, "guests", refuse(http.StatusForbidden, codeCapabilityRequired, "guests"))
		}
		return nil
	}
	if !p.has("apartments") {
		return refuseCapability(p, "apartments", refuse(http.StatusForbidden, codeCapabilityRequired, "apartments"))
	}
	return nil
}

// stayMaker reads who the stay is for and where, as a scoped maker may give
// it: nil for a caller that is not scoped, which holds apartments as Block 4
// has it. Anything the maker may not reach is stay_outside_yours, a user that
// is missing or not its own and an apartment that is not its scope's alike
// (apartment key or uid).
func (s *Server) stayMaker(r *http.Request, st *store.Store, ref string) (*makerStay, error) {
	p := principalOf(r)
	if !p.scoped() {
		return nil, nil
	}
	name := r.PathValue("name")
	u, ok, err := st.User(r.Context(), name)
	if err == nil && !ok && uuidShape.MatchString(strings.ToLower(name)) {
		u, ok, err = st.UserByUID(r.Context(), name)
	}
	if err != nil {
		return nil, userFail(err)
	}
	a := s.accessOf(r.Context(), p, u.Name)
	if !ok || !a.made(u) || !a.mayManage(u) {
		return nil, outsideYours()
	}
	ref = strings.ToLower(strings.TrimSpace(ref))
	for _, apt := range p.scope.Apartments {
		if strings.ToLower(apt.UUID) == ref || apt.Key == ref {
			return &makerStay{user: u, apt: apt}, nil
		}
	}
	return nil, outsideYours()
}

// within refuses (stay_outside_yours) a stay whose dates are not inside the
// maker's own stay in the apartment: the stretch it covers, an open end
// open, must lie in the maker's windows, which a maker bound by its own
// maker has cut by that maker's.
func (m *makerStay) within(ctx context.Context, st *store.Store, p *principal, starts, ends string, created time.Time) error {
	ws, err := windowsOf(ctx, st, p.user, m.apt.UUID, 0)
	if err != nil {
		return userFail(err)
	}
	// the stretch as a stay of the apartment would have it, an end-only one
	// from its row's creation: now for a new stay, the row's own for a change
	probe := store.Stay{StartsLocal: starts, EndsLocal: ends, CreatedAt: created, Zone: m.apt.Zone}
	lo, hi := probe.Range()
	if !covers(ws, lo, hi) {
		return outsideYours()
	}
	return nil
}
