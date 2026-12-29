// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// What register recorded is a sound list (AP Apartments v1.5, Block 10, part
// 10e): a route once, public where its capability is none and nowhere else,
// an apartment's where it has a resolver, and no mode but the six.
func TestRouteTableIsRecorded(t *testing.T) {
	t.Parallel()
	s := New(Options{})
	seen := map[string]bool{}
	for _, ri := range s.routeInfos() {
		if seen[ri.Pattern] {
			t.Errorf("route %s is recorded twice", ri.Pattern)
		}
		seen[ri.Pattern] = true
		if ri.Pattern != ri.Method+" "+ri.Path {
			t.Errorf("route %s is recorded as %s %s", ri.Pattern, ri.Method, ri.Path)
		}
		if (ri.Capability == capNone) != (ri.Mode == routePublic) {
			t.Errorf("route %s: mode %s with capability %q: public is the capability none's and nothing else's", ri.Pattern, ri.Mode, ri.Capability)
		}
		if ri.Mode.String() == "unknown" {
			t.Errorf("route %s has a mode that has no name: %d", ri.Pattern, ri.Mode)
		}
	}
	if len(seen) == 0 {
		t.Fatal("no route recorded")
	}
	// the list is a copy: a caller that changes it does not change the server's
	got := s.routeInfos()
	got[0].Mode = routeMaker + 1
	if s.routeInfos()[0].Mode == got[0].Mode {
		t.Error("routeInfos returned the server's own slice")
	}
}

// A route registered straight on the mux would be in no list and in no test,
// as the source's regex was blind to it: every /api route goes through
// register, whose own call (the pattern it is given) is the only one that
// takes a pattern that is no literal.
func TestApiRoutesGoThroughRegister(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	direct, viaRegister := 0, 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || (sel.Sel.Name != "HandleFunc" && sel.Sel.Name != "Handle") {
				return true
			}
			switch a := call.Args[0].(type) {
			case *ast.BasicLit:
				direct++
				v, _ := strconv.Unquote(a.Value)
				if strings.Contains(v, "/api/") {
					t.Errorf("%s: %s is registered on the mux; an /api route goes through register (api, apiSelf, apiMaker, apiFiltered or apiApt)", fset.Position(a.Pos()), v)
				}
			case *ast.Ident:
				if a.Name != "pattern" || name != "server.go" {
					t.Errorf("%s: a route's pattern %s is registered on the mux outside register", fset.Position(a.Pos()), a.Name)
				}
				viaRegister++
			default:
				t.Errorf("%s: a pattern that is no literal is registered on the mux", fset.Position(call.Pos()))
			}
			return true
		})
	}
	if direct == 0 || viaRegister != 1 {
		t.Errorf("found %d literal registrations and %d through register; the guard reads the wrong thing", direct, viaRegister)
	}
}

// The switch that turns the modes off is the tests' alone: no file of the
// package outside the tests sets it, and a server New builds has it off.
func TestModesOffIsTestOnly(t *testing.T) {
	t.Parallel()
	if New(Options{}).modesOff.Load() {
		t.Error("New builds a server with the scope modes off")
	}
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	reads := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		// every use is the receiver of an immediate .Load() call: no Store, Swap
		// or CompareAndSwap, and no address taken or copy kept to set it by
		var stack []ast.Node
		ast.Inspect(f, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			stack = append(stack, n)
			sel, ok := n.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "modesOff" {
				return true
			}
			reads++
			loaded := false
			if len(stack) >= 3 {
				outer, ok1 := stack[len(stack)-2].(*ast.SelectorExpr)
				call, ok2 := stack[len(stack)-3].(*ast.CallExpr)
				loaded = ok1 && ok2 && outer.X == n && outer.Sel.Name == "Load" && call.Fun == outer
			}
			if !loaded {
				t.Errorf("%s: modesOff is used other than as modesOff.Load(); it is the tests' switch", fset.Position(sel.Pos()))
			}
			return true
		})
	}
	if reads == 0 {
		t.Fatal("no use of modesOff found; the guard reads the wrong thing")
	}
}

// A mode that refuseByMode does not know is closed, not open: the mux's 404
// for a scoped principal, until the mode is handled.
func TestUnknownRouteModeIsClosed(t *testing.T) {
	t.Parallel()
	s := New(Options{})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/api/v1/whatever", nil)
	if !s.refuseByMode(rec, req, &principal{}, routeFiltered+1) || !muxNotFound(rec.Code, rec.Body.String()) {
		t.Errorf("an unknown mode: %d %q", rec.Code, rec.Body.String())
	}
}

// muxNotFound says that an answer is the mux's own for a path no route
// serves: 404 and its plain text (a handler's 404 is JSON).
func muxNotFound(code int, body string) bool {
	return code == http.StatusNotFound && body == "404 page not found\n"
}

// modeRows is the table as a map of pattern to mode, the rows twice found
// listed in the problems.
func modeRows(table []struct {
	mode     routeMode
	patterns []string
}) (map[string]routeMode, []string) {
	rows := map[string]routeMode{}
	var problems []string
	for _, g := range table {
		for _, p := range g.patterns {
			if prev, ok := rows[p]; ok {
				problems = append(problems, fmt.Sprintf("modeTable lists %s twice (%s and %s)", p, prev, g.mode))
			}
			rows[p] = g.mode
		}
	}
	return rows, problems
}

// modeProblems is what is wrong with the routes against the table: a route
// with no row, a row with no route, a mode that differs, a row twice and a
// path value the filler lacks. Each says what to add or fix.
func modeProblems(table []struct {
	mode     routeMode
	patterns []string
}, routes []route, fill func(string) string) []string {
	rows, problems := modeRows(table)
	seen := map[string]bool{}
	for _, r := range routes {
		pattern := r.method + " " + r.path
		seen[pattern] = true
		want, ok := rows[pattern]
		switch {
		case !ok:
			problems = append(problems, fmt.Sprintf("route %s has no row in modeTable: give it its mode", pattern))
		case want != r.mode:
			problems = append(problems, fmt.Sprintf("route %s is registered %s, modeTable says %s", pattern, r.mode, want))
		}
		if left := fill(r.path); strings.Contains(left, "{") {
			problems = append(problems, fmt.Sprintf("route %s: no value for %s in fillRoute", pattern, left[strings.Index(left, "{"):]))
		}
	}
	for pattern := range rows {
		if !seen[pattern] {
			problems = append(problems, fmt.Sprintf("modeTable row %s has no route", pattern))
		}
	}
	slices.Sort(problems)
	return problems
}

// Every route has its row in modeTable, which the plan's table wrote apart
// from the registration, with the mode it is registered under, and every row
// has its route and a path the walk can fill.
func TestRouteModesTable(t *testing.T) {
	t.Parallel()
	for _, p := range modeProblems(modeTable, registeredRoutes(t), fillRoute) {
		t.Error(p)
	}
}

// The table's check fails where it must: on a route with no row, a row with no
// route, a mode that differs, a row twice and a path value it cannot fill.
func TestRouteModesTableFails(t *testing.T) {
	t.Parallel()
	type tbl = []struct {
		mode     routeMode
		patterns []string
	}
	routes := []route{
		{method: "GET", path: "/api/v1/a", mode: routeSelf},
		{method: "GET", path: "/api/v1/b/{id}", mode: routeMaker},
		{method: "GET", path: "/api/v1/c/{widget}", mode: routeUnscoped},
		{method: "GET", path: "/api/v1/d", mode: routeUnscoped},
	}
	table := tbl{
		{routeSelf, []string{"GET /api/v1/a"}},
		{routeSelf, []string{"GET /api/v1/b/{id}"}},                       // the route is a maker's
		{routeUnscoped, []string{"GET /api/v1/c/{widget}"}},               // a path it cannot fill
		{routeUnscoped, []string{"GET /api/v1/gone", "GET /api/v1/gone"}}, // no route, twice
	}
	got := strings.Join(modeProblems(table, routes, fillRoute), "\n")
	for _, want := range []string{
		"route GET /api/v1/d has no row in modeTable",
		"modeTable row GET /api/v1/gone has no route",
		"route GET /api/v1/b/{id} is registered maker, modeTable says self",
		"route GET /api/v1/c/{widget}: no value for {widget}",
		"modeTable lists GET /api/v1/gone twice",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the check lacks %q in:\n%s", want, got)
		}
	}
	if clean := modeProblems(table[:1], routes[:1], fillRoute); len(clean) != 0 {
		t.Errorf("a matching table has problems: %v", clean)
	}
}

// The walk of the route modes (AP Apartments v1.5, Block 10, part 10e): every
// route called by each principal of the plan's Verification, the answer judged
// by the route's row in modeTable and never by the registration.

// modeRig is the maker rig with the principals of the walk.
type modeRig struct {
	makerRig
	rae, gil, raeMade, viaMade store.User
	raeKey, gilKey             string
	via                        map[string]string // the headers of a call for rae through an integration
	viaKey                     string
	owner                      string // an owner's key of its own, which the walk may end
}

// modeWho is one principal of the walk.
type modeWho struct {
	name    string
	token   string
	headers map[string]string
	scoped  bool
	guests  bool   // holds guests here: a maker's routes reach its handler
	own     string // the name of the user the call is made as
	made    string // a user it made, "" for none
	via     bool   // through an integration
}

// startModeRig builds the rig: rae, a resident of a role that holds every
// capability but mail, the owner's alone, with a current stay in casa and a user it made; gil, a guest
// with no stay; mia, the maker rig's host; an integration's user linked to
// rae; and an owner.
func startModeRig(t *testing.T) modeRig {
	t.Helper()
	m := startMaker(t)
	st := m.s.opts.Store
	if _, err := st.AddRole(t.Context(), store.Role{Key: "every", Capabilities: slices.DeleteFunc(slices.Clone(capabilities), func(c string) bool { return c == capMail })}, 0); err != nil {
		t.Fatal(err)
	}
	g := modeRig{makerRig: m}
	g.rae = m.r().user(t, "rae", "every", 0)
	m.r().stay(t, "casa", g.rae.Name, -1, fh(10))
	g.raeMade = m.r().user(t, "raemade", store.RoleGuest, g.rae.ID)
	// the integration acts as rae and has a made user of its own: the resident's
	// walk removes raemade before the integration's
	g.viaMade = m.r().user(t, "viamade", store.RoleGuest, g.rae.ID)
	g.gil = m.r().user(t, "gil", store.RoleGuest, 0)
	g.raeKey, g.gilKey = m.r().key(t, g.rae), m.r().key(t, g.gil)
	i, key := registerHA(t, st, []string{"read", "setpoint", "preferences", "notifications", "guests"})
	actsAs(t, m.s, key, haAnna, LevelAdmin)
	if code, text := callAPI(t, m.ts, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+haAnna, "secret", `{"user":"rae"}`); code != 200 {
		t.Fatalf("the link: %d %s", code, text)
	}
	g.viaKey, g.via = key, as(haAnna, LevelAdmin)
	g.owner = userToken(t, st, "walker", store.RoleOwner)
	return g
}

// who lists the principals in the order of the walk: the owner last, since it
// reaches every handler.
func (g modeRig) who() []modeWho {
	return []modeWho{
		{name: "guest", token: g.gilKey, scoped: true, own: "gil"},
		{name: "resident", token: g.raeKey, scoped: true, guests: true, own: "rae", made: "raemade"},
		{name: "maker", token: g.miaKey, scoped: true, guests: true, own: "mia", made: "dave"},
		{name: "integration", token: g.viaKey, headers: g.via, scoped: true, guests: true, own: "rae", made: "viamade", via: true},
		{name: "owner", token: g.owner, own: "walker"},
	}
}

// modeAnswer is an answer of the walk.
type modeAnswer struct {
	code   int
	header http.Header
	body   string
}

var noRedirect = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// call sends the request as the principal ("" token: nobody); an event stream
// that opens is not read to its end.
func (g modeRig) call(t *testing.T, w modeWho, method, path, body string) modeAnswer {
	t.Helper()
	// Built by hand, not through testkit.Request: its client must not follow a redirect, which the table reads as the answer
	req, _ := http.NewRequest(method, g.ts.URL+path, strings.NewReader(body))
	if w.token != "" {
		req.Header.Set("Authorization", "Bearer "+w.token)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range w.headers {
		req.Header.Set(k, v)
	}
	resp, err := noRedirect.Do(req)
	if err != nil {
		t.Fatalf("%s %s as %s: %v", method, path, w.name, err)
	}
	defer resp.Body.Close()
	if resp.Header.Get("Content-Type") == "text/event-stream" {
		return modeAnswer{resp.StatusCode, resp.Header, ""}
	}
	b, _ := io.ReadAll(resp.Body)
	return modeAnswer{resp.StatusCode, resp.Header, string(b)}
}

// muxAnswer is what the mux says to a path no route serves, as the walk
// reads it, for the method: the reference of every mode's 404.
func (g modeRig) muxAnswer(t *testing.T, method string) modeAnswer {
	t.Helper()
	return g.call(t, modeWho{name: "nobody"}, method, "/api/v1/no-such-route", "")
}

// sameButCache says that a mode's 404 is the mux's byte for byte, headers
// and body, but for Date and Cache-Control, which the mode's carries as no-store.
func sameButCache(got, mux modeAnswer) string {
	strip := func(h http.Header) http.Header {
		c := h.Clone()
		c.Del("Date")
		c.Del("Cache-Control")
		return c
	}
	switch {
	case got.code != mux.code || got.body != mux.body:
		return fmt.Sprintf("%d %q, the mux's %d %q", got.code, got.body, mux.code, mux.body)
	case !maps.EqualFunc(strip(got.header), strip(mux.header), slices.Equal[[]string]):
		return fmt.Sprintf("headers %v, the mux's %v", strip(got.header), strip(mux.header))
	case got.header.Get("Cache-Control") != "no-store":
		return fmt.Sprintf("Cache-Control %q, want no-store", got.header.Get("Cache-Control"))
	}
	return ""
}

// walkPath is the path of a route filled for a principal: fillRoute's values,
// with the ids that name the own account's sessions, keys and subscriptions
// none that exist, so that the walk never ends its own (the maker's own name
// is the variant's).
func walkPath(r route, name string) string {
	path := r.path
	for _, p := range []string{"/tokens/{id}", "/identities/{id}", "/me/push/{id}", "/log/alerts/{id}"} {
		if strings.Contains(path, p) {
			path = strings.Replace(path, "{id}", "999999", 1)
		}
	}
	if strings.Contains(path, "/commands/{id}") {
		path = strings.Replace(path, "{id}", "none", 1)
	}
	if name != "" {
		path = strings.Replace(path, "{name}", url.PathEscape(name), 1)
	}
	return fillRoute(path)
}

// rankOf puts what ends the caller's session or removes what the others use
// last, as TestRolesAgainstRoutes does.
func rankOf(r route) int {
	switch {
	case r.method == "DELETE" && (r.path == "/api/v1/cubes/{sn}" || r.path == "/api/v1/users/{name}"):
		return 1
	case r.method == "POST" && r.path == "/api/v1/logout":
		return 2
	case r.method == "DELETE" && r.path == "/api/v1/me/token":
		return 3
	}
	return 0
}

// A route of the principal's own account or of a user: the name in the path.
func underUsers(r route) bool { return strings.Contains(r.path, "/api/v1/users/{name}") }
func isStayPath(r route) bool { return strings.Contains(r.path, "/users/{name}/stays") }

// walkBody is what a request sends: a body that reaches a handler, and for the
// stay routes one that reaches its refusal.
func (g modeRig) walkBody(r route) string {
	switch {
	case isStayPath(r):
		return `{"starts_local":"` + g.local(1) + `","ends_local":"` + g.local(5) + `"}`
	case r.method == "PUT" || r.method == "POST":
		return "{}"
	}
	return ""
}

// Every route, called as each principal, answers by its mode: a scoped one
// gets the mux's 404 on an unscoped route, whatever its capabilities, and no
// answer of it is kept; an owner meets none of it.
func TestRouteModes(t *testing.T) {
	t.Parallel()
	g := startModeRig(t)
	rows, _ := modeRows(modeTable)
	routes := registeredRoutes(t)
	sort.SliceStable(routes, func(i, j int) bool { return rankOf(routes[i]) < rankOf(routes[j]) })
	seen := map[string]int{}
	mux := map[string]modeAnswer{}
	for _, m := range []string{"GET", "POST", "PUT", "PATCH", "DELETE"} {
		mux[m] = g.muxAnswer(t, m)
		if !muxNotFound(mux[m].code, mux[m].body) {
			t.Fatalf("the mux's answer to %s no route: %d %q", m, mux[m].code, mux[m].body)
		}
	}
	for _, w := range g.who() {
		for _, r := range routes {
			mode, ok := rows[r.method+" "+r.path]
			if !ok {
				continue // TestRouteModesTable fails it
			}
			names := []string{""}
			switch {
			case w.scoped && w.guests && (underUsers(r) || isStayPath(r)):
				names = []string{w.own, "zed", "nobody"}
				if w.made != "" {
					names = append(names, w.made)
				}
			case w.scoped && underUsers(r) && !isStayPath(r):
				names = []string{w.own, "zed", "nobody"}
			case isStayPath(r) || underUsers(r):
				names = []string{"zed"}
			}
			answers := map[string]modeAnswer{}
			for _, name := range names {
				path := walkPath(r, name)
				a := g.call(t, w, r.method, path, g.walkBody(r))
				answers[name] = a
				if w.name == "owner" && ownerInert[r.method+" "+r.path] && a.code < 400 {
					// the rig has no restart, reboot or update to start, so each is refused
					// (409, 403 or 400) where the owner calls it; one that is not inert is
					// to be left out of the owner's row, with the reason, and covered otherwise
					t.Errorf("%s %s did something on the rig: %d %s", r.method, r.path, a.code, a.body)
				}
				seen[w.name+" "+mode.String()]++
				what := fmt.Sprintf("%s: %s %s", w.name, r.method, path)
				g.judge(t, w, r, mode, what, name, a, mux[r.method])
			}
			if len(names) > 1 && underUsers(r) && !isStayPath(r) && r.path != "/api/v1/users/{name}/register" {
				// the own name and a user it did not make answer as a name nobody has
				none := answers["nobody"]
				others := []string{w.own, "zed"}
				if g.ownKey(w, r, w.own) {
					others = others[1:] // the own name's keys are its own (D69-A)
				}
				for _, name := range others {
					got := answers[name]
					if got.code != none.code || strings.ReplaceAll(got.body, name, "nobody") != none.body {
						t.Errorf("%s: %s %s: %q answers %d %s, a name nobody has %d %s", w.name, r.method, r.path, name, got.code, got.body, none.code, none.body)
					}
				}
			}
		}
	}
	// the walk reached every mode with every principal that has routes of it
	for _, w := range g.who() {
		for _, mode := range []routeMode{routePublic, routeSelf, routeMaker, routeApartment, routeFiltered, routeUnscoped} {
			if seen[w.name+" "+mode.String()] == 0 {
				t.Errorf("the walk called no route of mode %s as %s", mode, w.name)
			}
		}
	}
}

// judge checks one answer of the walk against the route's mode.
func (g modeRig) judge(t *testing.T, w modeWho, r route, mode routeMode, what, name string, a, mux modeAnswer) {
	t.Helper()
	isMux := muxNotFound(a.code, a.body)
	noStore := a.header.Get("Cache-Control") == "no-store"
	switch {
	case mode == routePublic:
		// no principal is read: the answer is the handler's, with no no-store of
		// the mode's making (a handler that sets it does so for everyone)
		if isMux {
			t.Errorf("%s: a public route answered the mux's 404", what)
		}
		return
	case !w.scoped:
		if isMux {
			t.Errorf("%s: the owner met the mux's 404 (mode %s)", what, mode)
		}
		if noStore {
			t.Errorf("%s: an unscoped principal's answer carries no-store (%d)", what, a.code)
		}
		return
	}
	// a scoped principal: nothing it is answered is kept, but a 401 after its own session ended
	if !noStore && !(a.code == 401 && r.method == "DELETE" && r.path == "/api/v1/me/token") {
		t.Errorf("%s: %d %s carries Cache-Control %q, want no-store", what, a.code, strings.TrimSpace(a.body), a.header.Get("Cache-Control"))
	}
	switch mode {
	case routeUnscoped:
		if why := sameButCache(a, mux); why != "" {
			t.Errorf("%s: an unscoped route is not the mux's 404: %s", what, why)
		}
	case routeMaker:
		if g.ownKey(w, r, name) {
			if isMux || answerCode(a.body) == "user_unknown" {
				t.Errorf("%s: a key route on the own name: %d %s, want the twin's answer", what, a.code, a.body)
			}
			return
		}
		if !w.guests {
			if why := sameButCache(a, mux); why != "" {
				t.Errorf("%s: a maker's route without guests is not the mux's 404: %s", what, why)
			}
			return
		}
		switch {
		case isStayPath(r):
			if name != w.made && (a.code != 400 || answerCode(a.body) != "stay_outside_yours") {
				t.Errorf("%s: a stay for a user it did not make: %d %s, want 400 stay_outside_yours", what, a.code, a.body)
			}
			if name == w.made && isMux {
				t.Errorf("%s: a stay for a user it made answered the mux's 404", what)
			}
		case underUsers(r) && name == w.made && r.method == "GET" && r.path == "/api/v1/users/{name}" && !w.via:
			// (through an integration allowed asks users, which its ceiling lacks: the
			// handler's refusal, not the mode's)
			if a.code != 200 {
				t.Errorf("%s: a user it made: %d %s, want 200", what, a.code, a.body)
			}
		case underUsers(r) && name == w.own:
			if a.code != 404 || answerCode(a.body) != "user_unknown" {
				t.Errorf("%s: its own name under /users: %d %s, want 404 user_unknown", what, a.code, a.body)
			}
		case isMux:
			t.Errorf("%s: a maker's route answered the mux's 404 to a holder of guests", what)
		}
	case routeSelf:
		if isMux {
			t.Errorf("%s: a route of the own account answered the mux's 404", what)
		}
		if w.via && (r.path == "/api/v1/me/stays" || profileTwin(r.method+" "+r.path)) && a.code != 403 {
			t.Errorf("%s: through an integration: %d %s, want 403", what, a.code, a.body)
		}
	default: // apartment, filtered
		if isMux {
			t.Errorf("%s: a route of mode %s answered the mux's 404", what, mode)
		}
	}
}

// ownKey says that the call is one of the exception's: a key route on the own
// name of a scoped principal that comes through no integration (D69-A).
func (g modeRig) ownKey(w modeWho, r route, name string) bool {
	return w.scoped && !w.via && name == w.own && slices.Contains(ownKeyTable, r.method+" "+r.path)
}

var ownerInert = map[string]bool{"POST /api/v1/restart": true, "POST /api/v1/reboot": true, "POST /api/v1/update": true, "POST /api/v1/reload": true, "PUT /api/v1/update/answer": true, "POST /api/v1/update/backup": true, "DELETE /api/v1/reboot": true}

// The refusal of an unscoped route is the mux's own 404 for a path no route
// serves, whatever the principal holds: a route whose capability the scope
// drops (D4-A) and an owner's route answer as one the server has not, a
// resident that holds every capability as a guest that holds none, and an
// existing target outside the scope as one that does not exist.
func TestScopedRefusalIsTheMuxs404(t *testing.T) {
	t.Parallel()
	g := startModeRig(t)
	mux := map[string]modeAnswer{"PUT": g.muxAnswer(t, "PUT"), "POST": g.muxAnswer(t, "POST"), "GET": g.muxAnswer(t, "GET")}
	who := g.who()
	for _, c := range []struct{ what, method, path, body string }{
		{"a capability the scope drops", "PUT", "/api/v1/settings", `{}`},
		{"an owner's route", "POST", "/api/v1/server-backup-keys", `{}`},
		{"a read of the Cubes", "GET", "/api/v1/cubes", ""},
	} {
		var first modeAnswer
		for i, w := range who[:2] { // the guest, which holds nothing of it, and the resident, which holds every capability
			a := g.call(t, w, c.method, c.path, c.body)
			if why := sameButCache(a, mux[c.method]); why != "" {
				t.Errorf("%s, %s %s as %s: %s", c.what, c.method, c.path, w.name, why)
			}
			if i == 0 {
				first = a
			} else if a.code != first.code || a.body != first.body || a.header.Get("Cache-Control") != first.header.Get("Cache-Control") {
				t.Errorf("%s: the resident's answer differs from the guest's: %d %q, %d %q", c.what, a.code, a.body, first.code, first.body)
			}
		}
	}
	// a target outside the scope is as one that is not there
	inside := g.call(t, who[1], "PUT", "/api/v1/cubes/KEQ0000100/rooms/1", "{}")
	outside := g.call(t, who[1], "PUT", "/api/v1/cubes/NOPE/rooms/1", "{}")
	if inside.code != 404 || inside.body != outside.body || inside.code != outside.code {
		t.Errorf("an existing Cube %d %q, an unknown one %d %q", inside.code, inside.body, outside.code, outside.body)
	}
}

// A write that a mode refuses is an audit row, refused, which names the
// principal and the route's action, and no command; the refusal of a missing
// capability is the same as it was.
func TestScopedWriteRefusedIsAnAuditRow(t *testing.T) {
	t.Parallel()
	g := startModeRig(t)
	who := g.who()
	resident := who[1]
	const action = "cube.remove"
	if a := g.call(t, resident, "DELETE", "/api/v1/cubes/KEQ0000100", ""); !muxNotFound(a.code, a.body) {
		t.Fatalf("the resident removes a Cube: %d %s", a.code, a.body)
	}
	rows := auditRows(t, g.ts, "secret", "?user=rae")
	var found []auditView
	for _, row := range rows {
		if row.Action == action {
			found = append(found, row)
		}
	}
	if len(found) != 1 {
		t.Fatalf("the audit rows of %s by rae: %+v", action, rows)
	}
	row := found[0]
	if row.User != "rae" || row.Result != store.ResultRefused || row.Target != "cube:KEQ0000100" || row.CommandID != 0 {
		t.Errorf("the refused write's row: %+v, want user rae, result refused, a Cube's target, no command", row)
	}
	if d := detailOf(t, row); d["status"] != float64(404) {
		t.Errorf("the row's detail: %v", d)
	}
	if code, _ := callAPI(t, g.ts, "GET", "/api/v1/cubes/KEQ0000100", "secret", ""); code != 200 {
		t.Errorf("the Cube is gone: %d", code)
	}
	// a write of an unscoped user refused for a missing capability: refused, by its 403
	viewer := userToken(t, g.s.opts.Store, "vera", store.RoleViewer)
	if code, _ := callAPI(t, g.ts, "DELETE", "/api/v1/cubes/KEQ0000100", viewer, ""); code != 403 {
		t.Fatalf("a viewer removes a Cube: %d", code)
	}
	for _, row := range auditRows(t, g.ts, "secret", "?user=vera") {
		if row.Action == action && (row.Result != store.ResultRefused || row.CommandID != 0) {
			t.Errorf("the viewer's refused write: %+v", row)
		}
	}
}

// No answer to a scoped principal is kept: the 200, a 4xx, the mode's 404 and
// the apartment's stream carry no-store; nothing is added for an unscoped one.
func TestScopedAnswersAreNoStore(t *testing.T) {
	t.Parallel()
	g := startModeRig(t)
	who := g.who()
	stream := func(token, apt string) http.Header {
		t.Helper()
		resp, _ := testkit.Request(t, g.ts.URL, "GET", "/api/v1/apartments/"+apt+"/events", token, "", testkit.WithoutContentType(), testkit.HeadersOnly())
		if resp.StatusCode != 200 {
			t.Fatalf("the apartment's stream: %d", resp.StatusCode)
		}
		return resp.Header
	}
	for _, c := range []struct {
		what, method, path string
		code               int
	}{
		{"a 200", "GET", "/api/v1/me", 200},
		{"a 4xx of a handler", "GET", "/api/v1/apartments/nothere/rooms", 404},
		{"a write the handler refuses", "PUT", "/api/v1/me/preferences/x", 0}, // 400: not 2xx
		{"the mode's 404", "GET", "/api/v1/cubes", 404},
	} {
		for _, w := range who[:4] {
			a := g.call(t, w, c.method, c.path, "{}")
			if a.header.Get("Cache-Control") != "no-store" || c.code != 0 && a.code != c.code && !(w.name == "guest" && c.code == 404) {
				t.Errorf("%s as %s: %d, Cache-Control %q, want %d and no-store", c.what, w.name, a.code, a.header.Get("Cache-Control"), c.code)
			}
		}
		// nothing added for an unscoped principal
		if a := g.call(t, who[4], c.method, c.path, "{}"); a.header.Get("Cache-Control") != "" {
			t.Errorf("%s as the owner: Cache-Control %q", c.what, a.header.Get("Cache-Control"))
		}
	}
	// the capability's own 403 (a guest holds no configure) is kept no more than the rest
	if a := g.call(t, who[0], "PUT", "/api/v1/apartments/casa/rooms/"+fillRoute("{room_uid}")+"/config", "{}"); a.code != 403 || answerCode(a.body) != "capability_required" || a.header.Get("Cache-Control") != "no-store" {
		t.Errorf("a guest's configure: %d %s, Cache-Control %q", a.code, a.body, a.header.Get("Cache-Control"))
	}
	if got := stream(g.raeKey, "casa").Get("Cache-Control"); got != "no-store" {
		t.Errorf("the apartment's stream of a scoped principal: Cache-Control %q", got)
	}
	if got := stream(g.owner, "casa").Get("Cache-Control"); got != "no-cache" {
		t.Errorf("the apartment's stream of an unscoped one: Cache-Control %q, want no-cache as it was", got)
	}
}

// A ticket of a Cube's stream taken before its user was scoped is spent at
// its redeem and answered by the route's mode: the mux's 404, no-store, and
// no second use (the plan's 401 at the redeem is this part's generic check;
// AP Apartments v1.5, Block 10, part 10e).
func TestCubeTicketBeforeScope(t *testing.T) {
	t.Parallel()
	g := startModeRig(t)
	st := g.s.opts.Store
	viv := g.r().user(t, "viv", store.RoleViewer, 0)
	key := g.r().key(t, viv)
	ticket := ticketFor(t, g.ts, key, "KEQ0000100")
	g.r().stay(t, "casa", viv.Name, -1, fh(1)) // viv is scoped from now on
	if _, ok, _ := st.User(t.Context(), "viv"); !ok {
		t.Fatal("viv is gone")
	}
	redeem := g.call(t, modeWho{name: "ticket"}, "GET", "/api/v1/cubes/KEQ0000100/events?ticket="+ticket, "")
	if why := sameButCache(redeem, g.muxAnswer(t, "GET")); why != "" {
		t.Errorf("a ticket redeemed after its user was scoped: %s", why)
	}
	if again := g.call(t, modeWho{name: "ticket"}, "GET", "/api/v1/cubes/KEQ0000100/events?ticket="+ticket, ""); again.code != 401 {
		t.Errorf("the ticket a second time: %d %s, want 401, it is spent", again.code, again.body)
	}
	// and a new ticket is refused to it by the mode
	if a := g.call(t, modeWho{name: "viv", token: key}, "POST", "/api/v1/cubes/KEQ0000100/events/ticket", ""); a.code != 404 || a.header.Get("Cache-Control") != "no-store" {
		t.Errorf("a ticket for a Cube's stream of a scoped user: %d %s", a.code, a.body)
	}
}

// The maker's refusals: without guests the mux's 404, on its own name under
// /users/{name} (whatever its case; the own keys apart, D69-A) 404
// user_unknown with the body of a name nobody has, on the stay routes 400
// stay_outside_yours for its own name too; a limited session whose guests
// waits for its second factor is told so, not 404; the deprecated ?token=
// stream path carries no Deprecation header on the mode's 404.
func TestScopedMakerRefusals(t *testing.T) {
	t.Parallel()
	g := startModeRig(t)
	st := g.s.opts.Store
	mia := modeWho{name: "mia", token: g.miaKey, scoped: true, guests: true, own: "mia"}
	// the own name as the store looks a user up (trimmed, lower case): a name
	// with a space, a tab, a no-break space or a dotted capital I is the same
	// user, and answers as a name nobody has, byte for byte but for the name
	esc := func(n string) string {
		b, _ := json.Marshal(n)
		return strings.Trim(string(b), `"`)
	}
	for _, c := range []struct{ own, other string }{
		{"mia", "nia"}, {"MIA", "NIA"}, {"Mia", "Nia"}, {" mia", " nia"}, {"mia ", "nia "}, {"\tmia", "\tnia"}, {"\u00a0mia", "\u00a0nia"}, {"m\u0130a", "n\u0130a"},
	} {
		for _, rt := range []string{"", "/tokens", "/second-factor", "/identities"} {
			for _, method := range []string{"GET", "PUT", "DELETE"} {
				if method != "GET" && rt != "" {
					continue
				}
				body := ""
				if method == "PUT" {
					body = "{}"
				}
				own := g.call(t, mia, method, "/api/v1/users/"+url.PathEscape(c.own)+rt, body)
				other := g.call(t, mia, method, "/api/v1/users/"+url.PathEscape(c.other)+rt, body)
				if method == "GET" && rt == "/tokens" {
					// the own keys are the own name's however it is written (D69-A)
					if own.code != 200 || own.header.Get("Cache-Control") != "no-store" || other.code != 404 || answerCode(other.body) != "user_unknown" {
						t.Errorf("GET /users/%q/tokens: %d %s, a name nobody has: %d %s", c.own, own.code, own.body, other.code, other.body)
					}
					continue
				}
				if own.code != 404 || answerCode(own.body) != "user_unknown" || own.header.Get("Cache-Control") != "no-store" ||
					other.code != 404 || strings.NewReplacer(esc(strconv.Quote(c.other)), esc(strconv.Quote(c.own)), esc(c.other), esc(c.own)).Replace(other.body) != own.body {
					t.Errorf("%s /users/%q%s: %d %s, a name nobody has: %d %s", method, c.own, rt, own.code, own.body, other.code, other.body)
				}
			}
		}
	}
	stay := `{"starts_local":"` + g.local(1) + `","ends_local":"` + g.local(5) + `"}`
	if a := g.call(t, mia, "POST", "/api/v1/apartments/casa/users/mia/stays", stay); a.code != 400 || answerCode(a.body) != "stay_outside_yours" {
		t.Errorf("a stay for its own name: %d %s", a.code, a.body)
	}
	// a scoped user whose role lacks guests: the mux's 404
	if _, err := st.AddRole(t.Context(), store.Role{Key: "nog", Capabilities: []string{"read", "preferences"}}, 0); err != nil {
		t.Fatal(err)
	}
	nog := g.r().user(t, "nog", "nog", 0)
	g.r().stay(t, "casa", nog.Name, -1, fh(1))
	w := modeWho{name: "nog", token: g.r().key(t, nog), scoped: true}
	for _, c := range []struct{ method, path, body string }{
		{"GET", "/api/v1/users", ""}, {"GET", "/api/v1/users/zed", ""}, {"POST", "/api/v1/apartments/casa/users/zed/stays", stay},
	} {
		a := g.call(t, w, c.method, c.path, c.body)
		if why := sameButCache(a, g.muxAnswer(t, c.method)); why != "" {
			t.Errorf("%s %s without guests: %s", c.method, c.path, why)
		}
	}
	// a limited session of a maker whose guests waits for the second factor (OC2): the
	// handler's answer, not the mux's
	requireFactor(t, st, "guests")
	if _, err := st.SetFactor(t.Context(), g.mia.ID, secondSecret, 0); err != nil {
		t.Fatal(err)
	}
	limited := modeWho{name: "limited maker", token: g.r().session(t, g.mia), scoped: true}
	a := g.call(t, limited, "GET", "/api/v1/users", "")
	if a.code != 403 || answerCode(a.body) != "capability_needs_2fa" || a.header.Get("Cache-Control") != "no-store" {
		t.Errorf("a limited maker's list of users: %d %s, want 403 capability_needs_2fa", a.code, a.body)
	}
	// the deprecated stream token: the mode's 404 carries no Deprecation header
	dep := g.call(t, modeWho{name: "token"}, "GET", "/api/v1/cubes/KEQ0000100/events?token="+g.raeKey, "")
	if why := sameButCache(dep, g.muxAnswer(t, "GET")); why != "" || dep.header.Get("Deprecation") != "" {
		t.Errorf("a scoped principal's ?token= stream: %s, Deprecation %q", why, dep.header.Get("Deprecation"))
	}
	if own := g.call(t, modeWho{name: "token"}, "GET", "/api/v1/cubes/KEQ0000100/events?token="+g.owner, ""); own.header.Get("Deprecation") == "" {
		t.Error("the owner's ?token= stream lost its Deprecation header")
	}
}
