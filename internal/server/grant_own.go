// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Only capabilities one has are added to a role, or given to an integration
// (AP SecondFactor v1.13, Block 25, D108-C): else whoever may edit roles
// could give a role, their own included, what they do not have themselves.

import (
	"net/http"
	"slices"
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
