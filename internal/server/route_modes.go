package server

import (
	"net/http"
	"strings"

	"go.metaworx.ch/massimo/internal/store"
)

// The scope modes of the routes (AP Apartments v1.5, Block 10, part 10e).
// Each /api route is registered with one, and authorize applies it to a
// scoped principal alone: an unscoped one meets none of it.
//
//	public     no principal (capability none); nothing to check
//	self       the route as for anyone, its capability still asked
//	maker      404 without guests; 404 user_unknown on its own name under
//	           /users/{name}; the handlers narrow the rest; but for
//	           ownKeyRoutes on the own name, which run as their twins
//	apartment  the resolver's (apartment_scope.go) decides
//	filtered   the handler narrows its answer by the scope
//	unscoped   404, as a path no route serves (the default of api)
type routeMode uint8

const (
	routeUnscoped routeMode = iota
	routePublic
	routeSelf
	routeMaker
	routeApartment
	routeFiltered
)

// String is the mode's name as the OpenAPI file's x-mode and the docs have it.
func (m routeMode) String() string {
	switch m {
	case routeUnscoped:
		return "unscoped"
	case routePublic:
		return "public"
	case routeSelf:
		return "self"
	case routeMaker:
		return "maker"
	case routeApartment:
		return "apartment"
	case routeFiltered:
		return "filtered"
	}
	return "unknown"
}

// ownKeyRoutes are the routes under /api/v1/users/{name} that a scoped user
// reaches on its own name as their twins under /api/v1/me/profile, with or
// without guests (AP Apartments v1.6, Block 16, part 16c, D69-A): the key
// calls of the app, which an installed one makes under the own name. Without
// them its revoke of a key made before its user was scoped would answer 404,
// which it takes for revoked already. No other route belongs here.
var ownKeyRoutes = map[string]bool{
	"GET /api/v1/users/{name}/tokens":         true,
	"POST /api/v1/users/{name}/tokens":        true,
	"DELETE /api/v1/users/{name}/tokens/{id}": true,
}

// routeInfo is a route as register recorded it.
type routeInfo struct {
	Method, Path, Pattern, Capability string
	Mode                              routeMode
}

// routeInfos is the recorded routes, a copy, for the tests.
func (s *Server) routeInfos() []routeInfo { return append([]routeInfo(nil), s.routeTable...) }

// refuseByMode applies the mode of a route to a scoped principal and says
// whether it answered (404). It runs before the capability, so that the
// answer is the same whatever the principal holds, and after the principal
// is known, so that the audit names who was refused.
func (s *Server) refuseByMode(w http.ResponseWriter, r *http.Request, p *principal, mode routeMode) bool {
	switch mode {
	case routeUnscoped:
		notFound(w, r)
		return true
	case routeMaker:
		// The own keys come first, guests held or not: the own name, compared
		// as below, and never through an integration (selfOf). The name is set
		// as profileName sets a twin's, so that the capability, the handler and
		// the audit row are the twin's.
		if ownKeyRoutes[r.Pattern] && selfOf(p, p.user.Name) &&
			store.NormalName(r.PathValue("name")) == store.NormalName(p.user.Name) {
			r.SetPathValue("name", p.user.Name)
			return false
		}
		// A limited maker whose guests waits for its second factor holds it
		// here: its handler answers capability_needs_2fa as it does now.
		if !p.has("guests") && p.needsSecondFor("guests") == "" {
			notFound(w, r)
			return true
		}
		// The own account is /me/profile's: under /users/{name} a maker's own
		// name is no user's (but for ownKeyRoutes), with the body of a name no
		// user has. The names are compared as the store looks a user up
		// (store.NormalName: trimmed, lower case), so that " mia" is the own
		// name too. The stay routes keep their 400 stay_outside_yours.
		if strings.HasPrefix(r.Pattern[strings.Index(r.Pattern, " ")+1:], "/api/v1/users/{name}") &&
			store.NormalName(r.PathValue("name")) == store.NormalName(p.user.Name) {
			writeRefusal(w, refuse(http.StatusNotFound, codeUserUnknown, r.PathValue("name")))
			return true
		}
	case routeSelf, routeApartment, routeFiltered:
		// the route's own capability and handler decide
		return false
	case routePublic:
		return false // no principal is read for it
	default:
		// a mode that is not handled here is closed until it is
		notFound(w, r)
		return true
	}
	return false
}

// notFound answers as the mux does for a path no route serves: its status,
// headers and body, whatever the Go version. The deprecated stream token's
// header goes, so that the answer differs from the mux's by Cache-Control
// alone.
func notFound(w http.ResponseWriter, r *http.Request) {
	w.Header().Del("Deprecation")
	http.NotFoundHandler().ServeHTTP(w, r)
}
