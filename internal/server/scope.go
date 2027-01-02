// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The scope on a principal (AP Apartments v1.4, Block 9, part 9b; Design
// summary "Scope", D4-A, D53-B, D54-A; docs/store.md section 6, "The scope
// of a user"): the rooms a user may reach, as the store reads them
// (store.ScopeOf) at the call's own now, never kept from a request before.
//
//   - principalFor and actingFor compute it, the second for the user the
//     call acts as (the linked user, else the integration's own), and drop
//     the capabilities D4-A takes from a scoped user, before limit takes
//     those that need a second factor, so that a limited and scoped
//     session is told it lacks only what its scope leaves it.
//   - admittedNow, stillActsFor and admitPush keep it by calling those two
//     at their own now; a stream's ticket takes the scope of its redeem
//     (auth.go), and each keep-alive of a stream asks again.
//   - "scoped" is "the scope is not nil"; no check reads len(Rooms).
//   - a scope that cannot be read refuses the request, never unscoped.
//
// Nothing here narrows a route: the route's scope mode does, in authorize
// (route_modes.go; AP Apartments v1.5, Block 10, part 10e).

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// scopeKept is what D4-A leaves of a scoped user's capabilities, and
// D54-A: everything else is dropped from its set, whatever its role holds.
// `read` is narrowed to the scope's rooms by the routes (Blocks 9c and
// 10). `units.read` and `units.control` are kept (AP HeatSource): the unit
// routes that read and command give the units of the apartments. Nothing in includes has a holder
// in this list, so a kept capability never brings a dropped one back
// (TestScopeKeptIncludesNothingDropped).
//
// It is the guest set (store.GuestCapabilities, the one list: what a guest
// role may hold, D59-A, D60-B) and `configure`, which a scoped resident
// whose role is not a guest role keeps: it sets its room's temperatures
// and week programme through its apartment.
var scopeKept = append(store.GuestCapabilities(), "configure")

// scoped reports whether the principal is limited to a scope.
func (p *principal) scoped() bool { return p != nil && p.scope != nil }

// keepScoped is set with the capabilities a scoped user keeps (scopeKept)
// left: set itself is not changed.
func keepScoped(set map[string]bool) map[string]bool {
	return intersect(set, scopeKept)
}

// keepScopedFor is keepScoped for a user that is scoped, where the users
// are those whose role the call takes its capabilities from: a user whose
// role is a guest role (roles.guest, D42-A) keeps no more than the guest set
// (store.GuestCapabilities), whatever the role's rows hold, since a row
// written around the store (a hand edit, an old dev store) may hold what the
// store refuses (D59-A, D60-B). A role that cannot be read is a guest role:
// it fails closed.
func (s *Server) keepScopedFor(ctx context.Context, set map[string]bool, users ...store.User) (map[string]bool, error) {
	set = keepScoped(set)
	for _, u := range users {
		r, ok, err := s.opts.Store.Role(ctx, u.Role)
		if err != nil {
			return nil, err
		}
		if !ok || r.Guest {
			set = intersect(set, store.GuestCapabilities())
		}
	}
	return set, nil
}

// scopeOf reads the scope of the user the principal acts as at now: nil
// for none, and an error that refuses, ErrNoUser as a user that is gone.
func (s *Server) scopeOf(ctx context.Context, u store.User, now time.Time) (*store.Scope, error) {
	if s.opts.scopeRead != nil {
		return s.opts.scopeRead(ctx, u, now)
	}
	return s.opts.Store.ScopeOf(ctx, u, now)
}

// applyScope sets the scope of u, the user p acts as, on p, and drops what
// D4-A takes from the capabilities of a scoped one. It returns the store's
// error as it is, for its caller to refuse with.
func (s *Server) applyScope(ctx context.Context, p *principal, u store.User, now time.Time) error {
	sc, err := s.scopeOf(ctx, u, now)
	if err != nil {
		return err
	}
	p.scope = sc
	if sc != nil {
		if p.caps, err = s.keepScopedFor(ctx, p.caps, u); err != nil {
			return err
		}
	}
	return nil
}

// actingScope is the scope of a call through an integration: the
// intersection (store.NarrowScopes) of the scopes of the user it acts as,
// the integration's own user for the identity (own) where that is another,
// and the key's (p.scope), nil only where none is scoped. D8-A leaves an
// integration without a scope of its own; a user of the chain whose role is
// a guest role is scoped all the same (D42-A), and the call with it.
func (s *Server) actingScope(ctx context.Context, p *principal, own, acting store.User, now time.Time) (*store.Scope, *onBehalfRefusal) {
	sc, err := s.scopeOf(ctx, acting, now)
	if err != nil {
		return nil, scopeRefusal(err, acting.ID != own.ID)
	}
	if acting.ID != own.ID {
		os, err := s.scopeOf(ctx, own, now)
		if err != nil {
			return nil, scopeRefusal(err, false)
		}
		sc = store.NarrowScopes(sc, os)
	}
	return store.NarrowScopes(sc, p.scope), nil
}

// scopeRefusal is a scope that cannot be read as a refusal of a call
// through an integration: 500, and where the user of the key is gone 401
// with the token's refusal, as everywhere. A linked user that is gone is
// 500, as the link that is missing is (actingFor).
func scopeRefusal(err error, linked bool) *onBehalfRefusal {
	if errors.Is(err, store.ErrNoUser) && !linked {
		return &onBehalfRefusal{http.StatusUnauthorized, codeTokenWrong, "missing or wrong token"}
	}
	return &onBehalfRefusal{http.StatusInternalServerError, nil, "the scope is not read: " + err.Error()}
}

// sameScope reports whether two scopes are the same limit: both nil, or
// both held with the same rooms and the same apartments, each with the same
// units. The scope's until is not compared: a zone changed moves the
// instants and no room.
func sameScope(a, b *store.Scope) bool {
	if a == nil || b == nil {
		return a == b
	}
	return slices.Equal(a.Rooms, b.Rooms) &&
		slices.EqualFunc(a.Apartments, b.Apartments, func(x, y store.ScopeApartment) bool {
			return x.UUID == y.UUID && slices.Equal(x.Rooms, y.Rooms) && slices.Equal(x.Units, y.Units)
		})
}

// scopeFailure is a scope that cannot be read as the refusal of a request
// (never as an unscoped one): 401 where the user is gone, else 500.
func scopeFailure(err error) error {
	if errors.Is(err, store.ErrNoUser) {
		return refuse(http.StatusUnauthorized, codeTokenWrong)
	}
	return fail(http.StatusInternalServerError, "the scope is not read: %v", err)
}
