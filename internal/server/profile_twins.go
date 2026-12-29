// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"net/http"
	"strings"
)

// The /api/v1/me/profile twins (AP Apartments v1.5, Block 10, part 10b;
// D46-A; docs/api-v1.md "Your own profile"): every route under
// /api/v1/users/{name}/ but the user's DELETE, for the caller's own account.
// With the route modes (part 10e) a scoped guest finds /users/{name}/… closed
// on its own name, the key calls of ownKeyRoutes apart (route_modes.go), and
// needs these to change its password, set up a second factor, link a provider
// or end a session.
//
// A twin is registered with the capability any and the handler of its
// original, so that every narrowing the handler does still applies: a guest
// cannot change its own role or end date through it. register (server.go)
// sets the name from the principal between authorize and the audit row, so
// that the row's target and the command row are the original's; the prefix
// is what marks a twin, so that a route added under it is wrapped too.

// profilePath is the path every twin starts with.
const profilePath = "/api/v1/me/profile"

// profileTwin reports whether a route's pattern is a twin's.
func profileTwin(pattern string) bool {
	_, path, ok := strings.Cut(pattern, " ")
	if !ok {
		return false
	}
	rest, ok := strings.CutPrefix(path, profilePath)
	return ok && (rest == "" || rest[0] == '/')
}

// profileName sets the name of a twin's request from the principal and
// reports whether the request may go on: a principal with no user, or a call
// through an integration, is refused as selfOf refuses it (D46-A), by
// refuseSelf. The name is set before the refusal as well, for the audit row
// of the refused call, which names the user as the original's does (the
// handler never runs). It is never the request's: the path has no name, and
// the original's handler reads the one set here.
func profileName(w http.ResponseWriter, r *http.Request, p *principal) bool {
	if p.named() {
		r.SetPathValue("name", p.user.Name)
	}
	if !selfOf(p, p.user.Name) {
		refuseSelf(w, p)
		return false
	}
	return true
}
