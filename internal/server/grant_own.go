// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Only capabilities one has are added to a role, or given to an integration
// (AP SecondFactor v1.13, Block 25, D108-C): else whoever may edit roles
// could give a role, their own included, what they do not have themselves.
// Switching a role, a capability or an integration's user on again gives as
// well, and is held the same (AP SecondFactor v1.14, D118).

import (
	"context"
	"maps"
	"net/http"
	"slices"

	"go.metaworx.ch/massimo/internal/store"
)

// addedCaps lists what the set now gives that the set was did not, what
// each capability includes counted: a capability may include a marked one.
func addedCaps(was, now []string) []string {
	had := setOf(heldCaps(setOf(was), nil))
	return slices.DeleteFunc(heldCaps(setOf(now), nil), func(c string) bool { return had[c] })
}

// mayAdd refuses to give a capability the caller does not have now: what a
// limited session lacks for want of the second factor, it does not give.
func mayAdd(p *principal, caps []string) error {
	for _, c := range caps {
		if !p.has(c) {
			return refuseCapability(p, c, refuse(http.StatusForbidden, codeCapabilityRequired, c))
		}
	}
	return nil
}

// mayEnableRole refuses to switch a role on to who does not have every
// capability it holds.
func mayEnableRole(p *principal) func(store.Role) error {
	return func(r store.Role) error { return mayAdd(p, addedCaps(nil, r.Capabilities)) }
}

// mayEnableCapability refuses to switch the capability on to a limited
// session, and to who is no owner and whose role does not hold it. The
// role's stored set says that: nobody but an owner has a capability that is
// switched off.
func mayEnableCapability(ctx context.Context, st *store.Store, p *principal, capability string) error {
	if !p.named() {
		return nil
	}
	if p.limited {
		return refuse(http.StatusForbidden, code2FAFullSession)
	}
	if p.user.Role == store.RoleOwner {
		return nil
	}
	r, _, err := st.Role(ctx, p.user.Role)
	if err != nil {
		return userFail(err)
	}
	if !slices.Contains(heldCaps(setOf(r.Capabilities), nil), capability) {
		return refuseCapability(p, capability, refuse(http.StatusForbidden, codeCapabilityRequired, capability))
	}
	return nil
}

// mayEnableUser refuses to switch an integration's user on again with the
// role role to who does not have what that gives it, its role within the
// integration's maximum maxCaps: integrations reaches such a user whatever
// its rank.
func mayEnableUser(p *principal, role store.Role, maxCaps []string) error {
	gives := intersect(within(role.Capabilities), maxCaps)
	return mayAdd(p, addedCaps(nil, slices.Collect(maps.Keys(gives))))
}
